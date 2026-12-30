//go:build !arm64 && !amd64

package p42

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p41"
	"unsafe"
)

func Fn1081(m *base.Module, l0 int32) int32 {
	a := m.M
	var nj, b, ff, fg, nk, dC, nl, bh, fh, fi, nm, nn, no, fj, Z, np int32
	var nq, dD, dE, fk, fl, fm, fn, bi, aB, fo, fp, fq, d, fr, fs, ft int32
	var fu, an, cr, c, f, g, h, e, nr, ns, nt, nu, fv, fw, fx, as int32
	var fy, nv, dF, nw, bj, fz, fA, nx, ny, nz, fB, at, fC, fD, fE, fF int32
	var fG, fH, fI, fJ, nA, dG, nB, bk, fK, fL, nC, nD, nE, fM, fN, fO int32
	var nF, nG, Q, fP, fQ, nH, nI, nJ, nK, fR, fS, fT, fU, fV, fW, fX int32
	var A, nL, dH, au, nM, fY, dI, fZ, dJ, f0, nN, cs, B, C, f1, nO int32
	var dK, nP, bl, f2, f3, nQ, nR, nS, f4, aa, nT, nU, dL, dM, f5, f6 int32
	var f7, f8, aC, bm, f9, ga, nV, nW, k, gb, gc, gd, ge, gf, nX, nY int32
	var gg, gh, ct, gi, nZ, gj, dN, gk, gl, bn, n0, n1, n2, n3, gm, gn int32
	var n4, n5, n6, cu, gp, dO, gq, dP, gr, gs, bo, bp, gt, gu, J, gv int32
	var gw, n7, dQ, ab, av, n8, n9, gx, gy, gz, gA, gB, R, y, gC, gD int32
	var gE, gF, ao, gG, cv, ap, oa, gH, ob, gI, oc, od, D, gJ, gK, oe int32
	var bq, of, og, dR, oh, oi, oj, ac, ok, ol, om, on, oo, dS, gL, gM int32
	var gN, op, br, gO, gP, oq, gQ, or, gR, os, ot, l, aD, gS, ou, dT int32
	var ov, bs, gT, gU, ow, ox, oy, gV, ad, oz, gW, oA, gX, oB, oC, ae int32
	var gY, gZ, oD, oE, dU, dV, g0, g1, g2, g3, g4, bt, aE, g5, oF, oG int32
	var S, g6, g7, g8, g9, ha, oH, oI, hb, cw, hc, oJ, hd, oK, oL, oM int32
	var he, cx, hf, hg, hh, hi, hj, hk, hl, hm, cy, aq, oN, hn, oO, ho int32
	var oP, oQ, E, hp, hq, oR, bu, oS, oT, dW, oU, oV, oW, af, oX, oY int32
	var oZ, o0, o1, dX, hr, hs, ht, o2, bv, hu, hv, hw, o3, dY, o4, bw int32
	var hx, hy, o5, o6, o7, hz, T, bx, o8, o9, dZ, d0, hA, hB, hC, hD int32
	var hE, aF, by, hF, pa, pb, aG, hG, hH, hI, hJ, hK, hL, hM, hN, pc int32
	var hO, hP, hQ, pd, pe, hR, cz, hS, pf, hT, pg, ph, pi, d1, cA, hU int32
	var hV, hW, cB, hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, cC int32
	var cD, h9, ia, ib, ic, id, ie, ig, ih, d2, aw, ax, ay, bz, bA, bB int32
	var bC, ii, ij, ik, il, im, in, io, ip, pj, iq, ir, pk, pl, pm, is int32
	var bD, it, iu, iv, iw, ix, iy, iz, ar, iA, bE, iB, bF, iC, U, j int32
	var iD, pn, d3, po, bG, iE, iF, pp, pq, pr, iG, n, ps, pt, pu, pv int32
	var iH, pw, iI, d4, iJ, d5, d6, iK, iL, d7, iM, px, bH, iN, d8, d9 int32
	var iO, py, iP, ea, aH, pz, pA, pB, cE, eb, iQ, ec, iR, pC, iS, ed int32
	var iT, pD, iU, bI, ee, pE, cF, iV, iW, pF, pG, cG, iX, iY, iZ, i0 int32
	var i1, i2, F, i3, ef, i4, i5, i6, i7, bJ, i8, bK, i9, i, N, ja int32
	var pH, eg, pI, bL, jb, jc, pJ, pK, pL, jd, ag, pM, je, pN, jf, pO int32
	var pP, o, jg, jh, pQ, pR, pS, pT, ji, pU, jj, eh, jk, ei, ej, jl int32
	var jm, ek, jn, pV, bM, jo, el, em, jp, pW, jq, en, aI, pX, pY, pZ int32
	var cH, eo, jr, ep, js, p0, jt, eq, ju, p1, jv, bN, er, p2, cI, jw int32
	var jx, p3, p4, cJ, jy, jz, jA, jB, jC, jD, bO, cK, jE, jF, jG, jH int32
	var jI, jJ, jK, jL, V, jM, cL, jN, jO, jP, jQ, jR, jS, bP, jT, p5 int32
	var es, p6, bQ, jU, jV, p7, p8, p9, jW, ah, qa, qb, et, eu, jX, jY int32
	var jZ, j0, j1, bR, aJ, j2, qc, qd, aK, j3, j4, j5, j6, O, j7, j8 int32
	var qe, qf, K, W, j9, ka, kb, ev, kc, kd, qg, qh, qi, cM, ke, kf int32
	var kg, kh, qj, qk, ql, ki, kj, kk, kl, km, kn, ko, qm, ew, qn, bS int32
	var kp, kq, qo, qp, qq, kr, ai, qr, ks, qs, kt, qt, qu, aj, ex, ku int32
	var kv, qv, qw, ey, ez, kw, kx, ky, kz, kA, bT, aL, kB, X, kC, kD int32
	var kE, kF, qx, qy, qz, qA, kG, kH, eA, kI, kJ, kK, kL, kM, qB, qC int32
	var aM, kN, kO, P, kP, kQ, kR, qD, qE, bU, cN, kS, kT, eB, kU, kV int32
	var qF, qG, qH, cO, kW, kX, kY, kZ, qI, qJ, qK, k0, k1, k2, k3, k4 int32
	var k5, eC, G, H, k6, qL, eD, qM, bV, k7, k8, qN, qO, qP, k9, ak int32
	var qQ, qR, eE, eF, la, lb, lc, ld, bW, le, aN, lf, qS, qT, I, lg int32
	var lh, li, lj, lk, ll, lm, qU, eG, qV, bX, ln, lo, qW, qX, qY, lp int32
	var al, qZ, q0, eH, eI, lq, lr, ls, lt, bY, aO, lu, lv, cP, lw, lx int32
	var ly, lz, lA, lB, q1, q2, lC, cQ, lD, q3, q4, q5, q6, lE, cR, lF int32
	var lG, q7, q8, cS, lH, lI, lJ, cT, cU, cV, cW, cX, cY, eJ, eK, eL int32
	var eM, eN, eO, eP, eQ, lK, cZ, lL, lM, lN, lO, lP, lQ, eR, eS, eT int32
	var eU, eV, eW, eX, eY, eZ, e0, am, q9, ra, e1, e2, lR, lS, lT, lU int32
	var bZ, lV, aP, lW, q, lX, lY, lZ, l1, l2, rb, rc, l3, l4, c0, l5 int32
	var rd, l6, e3, l7, l8, b0, re, rf, rg, rh, e4, l9, ma, mb, ri, rj int32
	var rk, c1, mc, e5, md, e6, me, mf, b1, b2, mg, mh, L, mi, mj, rl int32
	var e7, az, b3, mk, rm, rn, ml, mm, mn, mo, mp, Y, z, mq, mr, ms int32
	var mt, ro, rp, mu, c2, mv, rq, rr, rs, rt, mw, c3, mx, my, mz, mA int32
	var mB, mC, ru, mD, mE, rv, rw, rx, mF, e8, e9, mG, mH, mI, mJ, mK int32
	var mL, mM, mN, mO, mP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, mQ int32
	var mR, a0, a1, a2, a3, a4, a5, a6, a7, a8, b4, b5, b6, b7, b8, b9 int32
	var ca, cb, cc, mS, mT, a9, ba, bb, bc, bd, be, bf, bg, c4, c5, c6 int32
	var c7, c8, c9, da, db, dc, dd, de, mU, mV, cd, ce, cf, cg, ch, ci int32
	var cj, ck, cl, cm, df, dg, dh, di, dj, dk, dl, dm, dn, do, mW, mX int32
	var dp, dq, dr, aA, ds, dt, du, dv, dw, mY, mZ, r, s, p, t, u int32
	var v, w, x, m0, ry, fa, m1, m2, m3, fb, m4, m5, m6, m7, m8, fc int32
	var fd, fe, cn, co, cp, cq, m9, na, nb, nc, nd, ne, nf, ng, dx, dy int32
	var dz, nh, ni, dA, dB int32
	_, _, _, _, _, _, _, _, _, _ = n3, n6, pm, pG, p4, ql, qK, rh, rk, rx
	nj = m.G0
	b = nj - 144
	m.G0 = b
	ff = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ff {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ff + 1
cx:
	fg = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[0])))
	dC = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[1])))
	nl = *(*int32)(unsafe.Add(a, uint32(dC)+12))
	bh = m.Env.X_PyDict_GetItem_KnownHash(m, nk, dC, nl)
	a = m.M
	if bh == 0 {
		goto cy
	}
	fh = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fh {
		Z = bh
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = fh + 1
	Z = bh
aF:
	np = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	nq = m.G32
	if np == nq {
		goto cz
	}
	bi = Z
	aB = 0
	fo = b + 136
	fp = -2147483648
cA:
	fq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fq
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aB
	d = Fn772(m, bi, fo, fp)
	a = m.M
	if aB == fq {
		goto J
	}
	fr = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fr {
		goto J
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fs
	if fs != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
J:
	ft = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ft {
		goto aG
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fu
	if fu != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
aG:
	if d == 0 {
		goto K
	}
	an = b + 136
	cr = 0
	c = l0
	f = cr
	g = cr
	h = cr
	e = cr
b:
	nr = m.G26
	if c == nr {
		goto aH
	}
	ns = m.G14
	if c == ns {
		goto aH
	}
	nt = m.G5
	if c != nt {
		goto cB
	}
aH:
	nu = m.G26
	fw = base.B2i32(c == nu)
cC:
	if fw == 0 {
		goto cD
	}
	fx = 0
	as = Fn948(m, c, fx, fx)
	a = m.M
	if as != 0 {
		goto cE
	}
	r = b
	s = c
	p = d
	t = f
	u = g
	v = h
	w = e
	x = 1154
a:
	m0 = m.G1
	Fn780(m, m0+76785, x, m0+2244)
	a = m.M
	ry = *(*int32)(unsafe.Add(a, uint32(p)))
	fa = ry
	m1 = r
	m2 = 0
	m3 = s
	fb = p
	m4 = t
	m5 = u
	m6 = v
	m7 = w
cF:
	if 1073741823 < fa {
		goto aI
	}
	m8 = fa + -1
	*(*int32)(unsafe.Add(a, uint32(fb))) = m8
	if m8 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, fb)
	a = m.M
aI:
	fc = m3
	fd = m1
	fe = m2
	cn = m4
	co = m5
	cp = m6
	cq = m7
cG:
	if cq == 0 {
		goto L
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < m9 {
		goto L
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = na
	if na != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
L:
	if cp == 0 {
		goto M
	}
	nb = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < nb {
		goto M
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = nc
	if nc != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
M:
	if co == 0 {
		goto N
	}
	nd = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < nd {
		goto N
	}
	ne = nd + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = ne
	if ne != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
N:
	if cn == 0 {
		goto O
	}
	nf = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < nf {
		goto O
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = ng
	if ng != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
O:
	if fc == 0 {
		dA = fd
		dB = fe
		goto P
	}
	dx = fc
	dy = fd
	dz = fe
cH:
	nh = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < nh {
		dA = dy
		dB = dz
		goto P
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = ni
	if ni != 0 {
		dA = dy
		dB = dz
		goto P
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
	dA = dy
	dB = dz
P:
	m.G0 = dA + 144
	return dB
r:
	if aA == 0 {
		goto Q
	}
	mY = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < mY {
		goto Q
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = mZ
	if mZ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
Q:
	r = dp
	s = dq
	p = dr
	t = ds
	u = dt
	v = dw
	w = du
	x = dv
	goto a
aJ:
	mW = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < mW {
		dp = df
		dq = dg
		dr = dh
		aA = di
		ds = dj
		dt = dk
		du = dl
		dv = dm
		dw = dn
		goto r
	}
	mX = mW + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = mX
	if mX != 0 {
		dp = df
		dq = dg
		dr = dh
		aA = di
		ds = dj
		dt = dk
		du = dl
		dv = dm
		dw = dn
		goto r
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
	dp = df
	dq = dg
	dr = dh
	aA = di
	ds = dj
	dt = dk
	du = dl
	dv = dm
	dw = dn
	goto r
s:
	if cm == 0 {
		dp = cd
		dq = ce
		dr = cf
		aA = cg
		ds = ch
		dt = ci
		du = cj
		dv = ck
		dw = cl
		goto r
	}
	df = cd
	dg = ce
	dh = cf
	di = cg
	dj = ch
	dk = ci
	dl = cj
	dm = ck
	dn = cl
	do = cm
	goto aJ
aK:
	mU = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < mU {
		cd = c4
		ce = c6
		cf = c7
		cg = c8
		ch = c9
		ci = da
		cj = db
		ck = dc
		cl = dd
		cm = de
		goto s
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = mV
	if mV != 0 {
		cd = c4
		ce = c6
		cf = c7
		cg = c8
		ch = c9
		ci = da
		cj = db
		ck = dc
		cl = dd
		cm = de
		goto s
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
	cd = c4
	ce = c6
	cf = c7
	cg = c8
	ch = c9
	ci = da
	cj = db
	ck = dc
	cl = dd
	cm = de
	goto s
g:
	if a9 == 0 {
		cd = b
		ce = ba
		cf = d
		cg = bb
		ch = f
		ci = bc
		cj = bd
		ck = be
		cl = bf
		cm = bg
		goto s
	}
	c4 = b
	c5 = a9
	c6 = ba
	c7 = d
	c8 = bb
	c9 = f
	da = bc
	db = bd
	dc = be
	dd = bf
	de = bg
	goto aK
R:
	mS = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < mS {
		a9 = b4
		ba = b5
		bb = b6
		bc = b8
		bd = b9
		be = ca
		bf = cb
		bg = cc
		goto g
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = mT
	if mT != 0 {
		a9 = b4
		ba = b5
		bb = b6
		bc = b8
		bd = b9
		be = ca
		bf = cb
		bg = cc
		goto g
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
	a9 = b4
	ba = b5
	bb = b6
	bc = b8
	bd = b9
	be = ca
	bf = cb
	bg = cc
	goto g
h:
	if a3 == 0 {
		a9 = a0
		ba = a1
		bb = a2
		bc = a4
		bd = a5
		be = a6
		bf = a7
		bg = a8
		goto g
	}
	b4 = a0
	b5 = a1
	b6 = a2
	b7 = a3
	b8 = a4
	b9 = a5
	ca = a6
	cb = a7
	cc = a8
	goto R
t:
	mQ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < mQ {
		a0 = aR
		a1 = aS
		a2 = aT
		a3 = aU
		a4 = aV
		a5 = aW
		a6 = aX
		a7 = aY
		a8 = aZ
		goto h
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = mR
	if mR != 0 {
		a0 = aR
		a1 = aS
		a2 = aT
		a3 = aU
		a4 = aV
		a5 = aW
		a6 = aX
		a7 = aY
		a8 = aZ
		goto h
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	a0 = aR
	a1 = aS
	a2 = aT
	a3 = aU
	a4 = aV
	a5 = aW
	a6 = aX
	a7 = aY
	a8 = aZ
	goto h
aL:
	mP = 0
	aQ = mJ
	aR = mP
	aS = c
	aT = mK
	aU = mL
	aV = mM
	aW = e
	aX = mN
	aY = mO
	aZ = mP
	goto t
aM:
	mI = 0
	mJ = mG
	mK = mI
	mL = mI
	mM = g
	mN = mH
	mO = h
	goto aL
aN:
	mG = as
	mH = 1154
	goto aM
S:
	c4 = b
	c5 = q
	c6 = c
	c7 = d
	c8 = e8
	c9 = f
	da = g
	db = e
	dc = e9
	dd = h
	de = 0
	goto aK
aO:
	mB = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < mB {
		goto aP
	}
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = mC
	if mC != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aP:
	ru = Fn1035(m)
	a = m.M
	if ru != 0 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = mA
	mD = m.G1
	if az != 0 {
		goto cJ
	}
	mE = 29040
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = mD + mE
	rv = m.G34
	rw = *(*int32)(unsafe.Add(a, uint32(rv)))
	rx = m.Env.PyErr_Format(m, rw, mD+55209, b+32)
	a = m.M
cI:
	mF = 0
	a0 = mF
	a1 = c
	a2 = 0
	a3 = az
	a4 = g
	a5 = e
	a6 = 1155
	a7 = h
	a8 = mF
	goto h
aQ:
	r = b
	s = Y
	p = d
	t = f
	u = g
	v = h
	w = z
	x = 1156
	goto a
K:
	mz = m.G1
	Fn780(m, mz+76785, 1152, mz+2244)
	a = m.M
	dx = l0
	dy = b
	dz = 0
	goto cH
cy:
	fi = m.Env.PyErr_Occurred(m)
	a = m.M
	if fi == 0 {
		goto cL
	}
	nm = m.G20
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	no = m.Env.PyErr_GivenExceptionMatches(m, fi, nn)
	a = m.M
	if no == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cL:
	fj = Fn783(m, dC)
	a = m.M
	if fj == 0 {
		goto K
	}
	Z = fj
	goto aF
cz:
	dD = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	dE = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	fk = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < fk {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(dE))) = fk + 1
cM:
	fl = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < fl {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = fl + 1
cN:
	fm = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fm {
		goto aR
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fn
	if fn != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aR:
	bi = dD
	aB = dE
	fo = b + 132
	fp = 1
	goto cA
cB:
	fv = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= fv {
		fw = fv
		goto cC
	}
	r = b
	s = c
	p = d
	t = f
	u = g
	v = h
	w = e
	x = 1153
	goto a
T:
	q9 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	ra = m.G32
	if q9 == ra {
		goto cO
	}
	bZ = am
	lV = -2147483647
	aP = 0
	lW = an
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aP
	q = Fn772(m, bZ, lW, lV)
	a = m.M
	if aP == 0 {
		goto U
	}
	lX = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < lX {
		goto U
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = lY
	if lY != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
U:
	lZ = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < lZ {
		goto aS
	}
	l1 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = l1
	if l1 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
aS:
	if q != 0 {
		goto cQ
	}
	r = b
	s = c
	p = d
	t = f
	u = g
	v = h
	w = e
	x = 1155
	goto a
aT:
	fW = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fW {
		goto aU
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fX
	if fX != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aU:
	if fV != 0 {
		goto cR
	}
	bP = 1
u:
	jT = m.G1
	p5 = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[0])))
	es = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[2])))
	p6 = *(*int32)(unsafe.Add(a, uint32(es)+12))
	bQ = m.Env.X_PyDict_GetItem_KnownHash(m, p5, es, p6)
	a = m.M
	if bQ == 0 {
		goto cS
	}
	jU = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < jU {
		ah = bQ
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = jU + 1
	ah = bQ
aV:
	qa = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	qb = m.G32
	if qa == qb {
		goto cT
	}
	j1 = -2147483646
	bR = ah
	aJ = 0
	j2 = an
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aJ
	qc = m.G1
	qd = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = qd
	aK = Fn772(m, bR, j2, j1)
	a = m.M
	if aJ == 0 {
		goto V
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < j3 {
		goto V
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = j4
	if j4 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
V:
	j5 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < j5 {
		goto aW
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = j6
	if j6 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
aW:
	if aK == 0 {
		goto i
	}
	O = m.Env.PyObject_GetIter(m, aK)
	a = m.M
	if O != 0 {
		goto cV
	}
	mG = aK
	mH = 1181
	goto aM
cD:
	fT = *(*int32)(unsafe.Add(a, uint32(d)))
	if fT <= 1073741823 {
		goto cW
	}
	fc = c
	fd = b
	fe = d
	cn = f
	co = g
	cp = h
	cq = e
	goto cG
cE:
	fy = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[0])))
	dF = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[4])))
	nw = *(*int32)(unsafe.Add(a, uint32(dF)+12))
	bj = m.Env.X_PyDict_GetItem_KnownHash(m, nv, dF, nw)
	a = m.M
	if bj == 0 {
		goto cX
	}
	fz = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fz {
		at = bj
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = fz + 1
	at = bj
aX:
	fC = 0
	fD = m.Env.PySequence_Contains(m, at, as)
	a = m.M
	if fC <= fD {
		goto cY
	}
	fE = 0
	aQ = as
	aR = at
	aS = c
	aT = fC
	aU = fE
	aV = g
	aW = e
	aX = 1154
	aY = h
	aZ = fE
	goto t
cX:
	fA = m.Env.PyErr_Occurred(m)
	a = m.M
	if fA == 0 {
		goto cZ
	}
	nx = m.G20
	ny = *(*int32)(unsafe.Add(a, uint32(nx)))
	nz = m.Env.PyErr_GivenExceptionMatches(m, fA, ny)
	a = m.M
	if nz == 0 {
		goto aN
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cZ:
	fB = Fn783(m, dF)
	a = m.M
	if fB == 0 {
		goto aN
	}
	at = fB
	goto aX
cY:
	fF = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fF {
		goto aY
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fG
	if fG != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aY:
	fH = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fH {
		goto aZ
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fI
	if fI != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aZ:
	if fD != 1 {
		goto c0
	}
	fJ = m.G1
	nA = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[0])))
	dG = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[5])))
	nB = *(*int32)(unsafe.Add(a, uint32(dG)+12))
	bk = m.Env.X_PyDict_GetItem_KnownHash(m, nA, dG, nB)
	a = m.M
	if bk == 0 {
		goto c1
	}
	fK = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fK {
		am = bk
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = fK + 1
	am = bk
	goto T
c0:
	fN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fN {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fN + 1
c2:
	fO = m.G1
	nF = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = nF
	nG = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c
	Q = m.Env.PyObject_VectorcallMethod(m, nG, b+132, int32(-2147483646), int32(0))
	a = m.M
	fP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fP {
		goto a0
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fQ
	if fQ != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a0:
	if Q != 0 {
		goto c3
	}
	r = b
	s = c
	p = d
	t = f
	u = g
	v = h
	w = e
	x = 1159
	goto a
c1:
	fL = m.Env.PyErr_Occurred(m)
	a = m.M
	if fL == 0 {
		goto a1
	}
	nC = m.G20
	nD = *(*int32)(unsafe.Add(a, uint32(nC)))
	nE = m.Env.PyErr_GivenExceptionMatches(m, fL, nD)
	a = m.M
	if nE != 0 {
		goto c4
	}
	r = b
	s = c
	p = d
	t = f
	u = g
	v = h
	w = e
	x = 1155
	goto a
a1:
	fM = Fn783(m, dG)
	a = m.M
	if fM != 0 {
		am = fM
		goto T
	}
	r = b
	s = c
	p = d
	t = f
	u = g
	v = h
	w = e
	x = 1155
	goto a
c4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a1
c3:
	nH = m.G26
	if Q == nH {
		goto a2
	}
	nI = m.G14
	if Q == nI {
		goto a2
	}
	nJ = m.G5
	if Q != nJ {
		goto c5
	}
a2:
	nK = m.G26
	fV = base.B2i32(Q == nK)
	goto aT
c5:
	fR = 0
	fS = m.Env.PyObject_IsTrue(m, Q)
	a = m.M
	if fR <= fS {
		fV = fS
		goto aT
	}
	a9 = Q
	ba = c
	bb = 0
	bc = g
	bd = e
	be = 1159
	bf = h
	bg = fR
	goto g
cW:
	fU = fT + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = fU
	fa = fU
	m1 = b
	m2 = d
	m3 = c
	fb = d
	m4 = f
	m5 = g
	m6 = h
	m7 = e
	goto cF
a3:
	if eR == 0 {
		a0 = eS
		a1 = eT
		a2 = eU
		a3 = eV
		a4 = eW
		a5 = eX
		a6 = eY
		a7 = eZ
		a8 = e0
		goto h
	}
	aQ = eR
	aR = eS
	aS = eT
	aT = eU
	aU = eV
	aV = eW
	aW = eX
	aX = eY
	aY = eZ
	aZ = e0
	goto t
W:
	lK = *(*int32)(unsafe.Add(a, uint32(A)+92))
	cZ = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(lK))) = cs
	if cZ == 0 {
		goto X
	}
	lL = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < lL {
		goto X
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = lM
	if lM != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
X:
	if B == 0 {
		goto Y
	}
	lN = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < lN {
		goto Y
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = lO
	if lO != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
Y:
	if C == 0 {
		goto Z
	}
	lP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < lP {
		goto Z
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = lQ
	if lQ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
Z:
	eR = eP
	eS = eJ
	eT = eK
	eU = eL
	eV = eM
	eW = g
	eX = eQ
	eY = eN
	eZ = h
	e0 = eO
	goto a3
v:
	eJ = cT
	eK = c
	eL = cU
	eM = cV
	eN = cW
	eO = cX
	eP = cY
	eQ = e
	goto W
a4:
	lJ = 0
	cT = lJ
	cU = ar
	cV = U
	cW = 1162
	cX = lJ
	cY = j
	goto v
cR:
	A = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	nL = *(*int32)(unsafe.Add(a, uint32(A)+92))
	dH = nL
c6:
	au = *(*int32)(unsafe.Add(a, uint32(dH)))
	if au == 0 {
		goto c7
	}
	nM = m.G5
	if au != nM {
		goto c8
	}
c7:
	fY = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	if fY != 0 {
		dH = fY
		goto c6
	}
	dI = 0
	cs = dI
	B = dI
	C = dI
c9:
	f1 = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[0])))
	dK = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[8])))
	nP = *(*int32)(unsafe.Add(a, uint32(dK)+12))
	bl = m.Env.X_PyDict_GetItem_KnownHash(m, nO, dK, nP)
	a = m.M
	if bl == 0 {
		goto da
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < f2 {
		aa = bl
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = f2 + 1
	aa = bl
a5:
	nT = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	nU = m.G32
	if nT == nU {
		goto db
	}
	aC = 0
	bm = aa
	f9 = -2147483646
	ga = an
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aC
	nV = m.G1
	nW = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = nW
	k = Fn772(m, bm, ga, f9)
	a = m.M
	if aC == 0 {
		goto aa
	}
	gb = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gb {
		goto aa
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = gc
	if gc != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aa:
	gd = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gd {
		goto a6
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = ge
	if ge != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
a6:
	if k == 0 {
		goto c
	}
	gf = *(*int32)(unsafe.Add(a, uint32(k)+4))
	nX = m.G13
	if gf == nX {
		goto dd
	}
	nY = m.G11
	if gf != nY {
		goto de
	}
	gg = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if gg != 2 {
		bn = gg
		goto a7
	}
	gh = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(gh)))
	gi = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < gi {
		gj = gh
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = gi + 1
	nZ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	gj = nZ
df:
	dN = *(*int32)(unsafe.Add(a, uint32(gj)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(dN)))
	if gk <= 1073741823 {
		dP = dN
		gr = gk
		gs = ct
		goto a8
	}
	bo = dN
	bp = ct
a9:
	gt = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gt {
		R = bo
		y = bp
		goto w
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gu
	if gu == 0 {
		gz = bo
		gA = k
		gB = bp
		goto ba
	}
	R = bo
	y = bp
w:
	if e == 0 {
		goto ab
	}
	gC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gC {
		goto ab
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gD
	if gD != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ab:
	gE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gE {
		goto bb
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gF
	if gF != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bb:
	ao = 0
	gG = m.Env.PyObject_Size(m, d)
	a = m.M
	if gG != -1 {
		goto dg
	}
	aw = 0
	ax = ao
	ay = 1170
e:
	bz = aw
	bA = ax
	bB = ay
	bC = 0
x:
	ii = bz
	ij = bA
	ik = bB
	il = 0
	im = bC
dh:
	eJ = 0
	eK = R
	eL = ii
	eM = ij
	eN = ik
	eO = il
	eP = im
	eQ = y
	goto W
c8:
	fZ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fZ {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = fZ + 1
di:
	dJ = *(*int32)(unsafe.Add(a, uint32(au)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < f0 {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = f0 + 1
dj:
	nN = m.Env.PyException_GetTraceback(m, au)
	a = m.M
	cs = au
	B = dJ
	C = nN
	goto c9
c:
	ar = *(*int32)(unsafe.Add(a, uint32(A)+88))
	*(*int32)(unsafe.Add(a, uint32(A)+88)) = 0
	if ar != 0 {
		goto dk
	}
	iA = 0
	U = iA
	j = iA
ac:
	iD = m.G1
	pn = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[0])))
	d3 = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[10])))
	po = *(*int32)(unsafe.Add(a, uint32(d3)+12))
	bG = m.Env.X_PyDict_GetItem_KnownHash(m, pn, d3, po)
	a = m.M
	if bG == 0 {
		goto dl
	}
	iE = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < iE {
		n = bG
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = iE + 1
	n = bG
bc:
	if j == n {
		cF = 1
		goto ad
	}
	ps = *(*int32)(unsafe.Add(a, uint32(j)+4))
	pt = *(*int32)(unsafe.Add(a, uint32(ps)+84))
	if -1 < pt {
		goto ae
	}
	pu = int32(*(*uint8)(unsafe.Add(a, uint32(j)+87)))
	if pu&64 == 0 {
		goto ae
	}
	pv = *(*int32)(unsafe.Add(a, uint32(n)+4))
	iH = *(*int32)(unsafe.Add(a, uint32(pv)+84))
	if -1 < iH {
		goto bd
	}
	pw = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if pw&64 == 0 {
		goto bd
	}
	iI = 1
	if j == n {
		bH = iI
		goto j
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(j)+172))
	if d4 == 0 {
		goto dm
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(d4)+8))
	if 1 <= iJ {
		goto dn
	}
	iN = 0
do:
	cF = iN
ad:
	iV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < iV {
		goto be
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = iW
	if iW != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
be:
	if ar == 0 {
		goto bf
	}
	pF = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	if pF == U {
		goto bf
	}
	pG = m.Env.PyException_SetTraceback(m, ar, U)
	a = m.M
bf:
	cG = *(*int32)(unsafe.Add(a, uint32(A)+88))
	*(*int32)(unsafe.Add(a, uint32(A)+88)) = ar
	if cG == 0 {
		goto af
	}
	iX = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < iX {
		goto af
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = iY
	if iY != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
af:
	if j == 0 {
		goto ag
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < iZ {
		goto ag
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = i0
	if i0 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ag:
	if U == 0 {
		goto ah
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < i1 {
		goto ah
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = i2
	if i2 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ah:
	F = *(*int32)(unsafe.Add(a, uint32(A)+88))
	i3 = 0
	*(*int32)(unsafe.Add(a, uint32(A)+88)) = i3
	if cF == i3 {
		goto dp
	}
	ef = 0
	if F == ef {
		V = ef
		goto f
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < i4 {
		V = ef
		goto f
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = i5
	i6 = 0
	if i5 != 0 {
		V = i6
		goto f
	}
	jK = F
	jL = i6
dq:
	m.Env.X_Py_Dealloc(m, jK)
	a = m.M
	V = jL
f:
	jM = *(*int32)(unsafe.Add(a, uint32(A)+92))
	cL = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jM))) = cs
	if cL == 0 {
		goto ai
	}
	jN = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < jN {
		goto ai
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = jO
	if jO != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
ai:
	if B == 0 {
		goto aj
	}
	jP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < jP {
		goto aj
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = jQ
	if jQ != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aj:
	if C == 0 {
		bP = V
		goto u
	}
	jR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < jR {
		bP = V
		goto u
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = jS
	if jS != 0 {
		bP = V
		goto u
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	bP = V
	goto u
da:
	f3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f3 == 0 {
		goto dr
	}
	nQ = m.G20
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	nS = m.Env.PyErr_GivenExceptionMatches(m, f3, nR)
	a = m.M
	if nS == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dr:
	f4 = Fn783(m, dK)
	a = m.M
	if f4 == 0 {
		goto c
	}
	aa = f4
	goto a5
db:
	dL = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	dM = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	f5 = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < f5 {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = f5 + 1
ds:
	f6 = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < f6 {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(dL))) = f6 + 1
dt:
	f7 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < f7 {
		goto bg
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = f8
	if f8 != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bg:
	aC = dM
	bm = dL
	f9 = 3
	ga = b + 132
	goto dc
bh:
	m.Env.X_Py_Dealloc(m, iz)
	a = m.M
	goto c
y:
	ix = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ix {
		goto c
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = iy
	if iy != 0 {
		goto c
	}
	iz = k
	goto bh
bi:
	it = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < it {
		goto bj
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = iu
	if iu != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bj:
	if bD == 0 {
		goto c
	}
	iv = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < iv {
		goto c
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = iw
	if iw != 0 {
		goto c
	}
	iz = bD
	goto bh
bk:
	io = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < io {
		goto bl
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ip
	if ip != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bl:
	pj = Fn1035(m)
	a = m.M
	if pj != 0 {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = in
	iq = m.G1
	if ab != 0 {
		goto dv
	}
	ir = 29040
dw:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = iq + ir
	pk = m.G34
	pl = *(*int32)(unsafe.Add(a, uint32(pk)))
	pm = m.Env.PyErr_Format(m, pl, iq+55209, b+112)
	a = m.M
du:
	is = 0
	if ab == is {
		goto c
	}
	bD = is
	goto bi
ak:
	aw = 0
	ax = ao
	ay = d2
	goto e
bm:
	eJ = ic
	eK = R
	eL = id
	eM = ie
	eN = ig
	eO = 0
	eP = ih
	eQ = y
	goto W
bn:
	ib = 0
	ic = h9
	id = ib
	ie = ao
	ig = ia
	ih = ib
	goto bm
z:
	bz = 0
	bA = ao
	bB = cC
	bC = cD
	goto x
bo:
	bz = h6
	bA = 0
	bB = h7
	bC = h8
	goto x
bp:
	aw = 0
	ax = ao
	ay = 1177
	goto e
bq:
	aw = h5
	ax = 0
	ay = 1179
	goto e
dx:
	h3 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < h3 {
		goto br
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = h4
	if h4 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
br:
	bD = J
	goto bi
ba:
	m.Env.X_Py_Dealloc(m, gA)
	a = m.M
	R = gz
	y = gB
	goto w
de:
	J = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if J == 0 {
		goto y
	}
	gv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gv {
		goto bs
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gw
	if gw != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bs:
	n7 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(n7)+112))
	ab = m.T0[dQ].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	if ab != 0 {
		goto dy
	}
	in = 0
	goto bk
a8:
	*(*int32)(unsafe.Add(a, uint32(dP))) = gr + 1
	bo = dP
	bp = gs
	goto a9
dz:
	cu = *(*int32)(unsafe.Add(a, uint32(k)+16))
	gp = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < gp {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = gp + 1
dA:
	dO = *(*int32)(unsafe.Add(a, uint32(k)+20))
	gq = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741824 <= gq {
		bo = dO
		bp = cu
		goto a9
	}
	dP = dO
	gr = gq
	gs = cu
	goto a8
a7:
	if bn < 3 {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	n0 = m.G1
	n1 = m.G34
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)))
	n3 = m.Env.PyErr_Format(m, n2, n0+106128, b+80)
	a = m.M
	goto y
dd:
	gl = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if gl == 2 {
		goto dz
	}
	bn = gl
	goto a7
dB:
	if bn < 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bn
	gm = m.G1
	if bn == 1 {
		goto dC
	}
	gn = 29040
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gm + gn
	n4 = m.G34
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	n6 = m.Env.PyErr_Format(m, n5, gm+55209, b+96)
	a = m.M
	goto y
dC:
	gn = 106664
	goto dD
dy:
	av = m.T0[dQ].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	if av == 0 {
		in = 1
		goto bk
	}
	n8 = m.T0[dQ].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	n9 = Fn1038(m, n8, 2)
	a = m.M
	if n9 < 0 {
		goto dx
	}
	gx = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gx {
		R = av
		y = ab
		goto w
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gy
	if gy != 0 {
		R = av
		y = ab
		goto w
	}
	gz = av
	gA = J
	gB = ab
	goto ba
dg:
	if gG < 1 {
		goto bt
	}
	cv = 1171
	ap = Fn948(m, d, -1, 1)
	a = m.M
	if ap == 0 {
		d2 = cv
		goto ak
	}
	oa = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[11])))
	ob = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(ob)+72))
	if gI == 0 {
		goto dE
	}
	oc = m.T0[gI].(func(*base.Module, int32, int32) int32)(m, ap, gH)
	a = m.M
	D = oc
dF:
	if D == 0 {
		h9 = ap
		ia = cv
		goto bn
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gJ {
		goto bu
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gK
	if gK != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bu:
	oe = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[12])))
	of = m.G5
	if bq != of {
		goto dG
	}
	og = m.G5
	if D != og {
		goto A
	}
	br = 0
B:
	gO = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gO {
		goto bv
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gP
	if gP != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bv:
	if br == 0 {
		goto bt
	}
	oq = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[13])))
	or = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(or)+72))
	if gR == 0 {
		goto dH
	}
	os = m.T0[gR].(func(*base.Module, int32, int32) int32)(m, d, gQ)
	a = m.M
	l = os
dI:
	aD = 1172
	if l == 0 {
		d2 = aD
		goto ak
	}
	gS = m.G1
	ou = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[0])))
	dT = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[14])))
	ov = *(*int32)(unsafe.Add(a, uint32(dT)+12))
	bs = m.Env.X_PyDict_GetItem_KnownHash(m, ou, dT, ov)
	a = m.M
	if bs == 0 {
		goto dJ
	}
	gT = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gT {
		ad = bs
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = gT + 1
	ad = bs
bw:
	oz = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[15])))
	oA = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	gX = *(*int32)(unsafe.Add(a, uint32(oA)+72))
	if gX == 0 {
		goto dK
	}
	oB = m.T0[gX].(func(*base.Module, int32, int32) int32)(m, ad, gW)
	a = m.M
	ae = oB
dL:
	if ae != 0 {
		goto dM
	}
	ii = 0
	ij = ao
	ik = aD
	il = ad
	im = l
	goto dh
d:
	pd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	pe = m.G11
	if pd != pe {
		goto dN
	}
	hR = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cz = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if hR <= cz {
		goto bx
	}
	if cz <= hR>>1 {
		goto bx
	}
	hS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hS {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = hS + 1
dO:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cz + 1
	pf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(pf+cz<<2))) = y
C:
	hW = *(*int32)(unsafe.Add(a, uint32(A)+92))
	cB = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = cs
	if cB == 0 {
		goto al
	}
	hX = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < hX {
		goto al
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = hY
	if hY != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
al:
	if B == 0 {
		goto am
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hZ {
		goto am
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = h0
	if h0 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
am:
	if C == 0 {
		c = R
		e = y
		goto b
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < h1 {
		c = R
		e = y
		goto b
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = h2
	if h2 != 0 {
		c = R
		e = y
		goto b
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	c = R
	e = y
	goto b
by:
	m.Env.X_Py_Dealloc(m, hQ)
	a = m.M
	goto d
bt:
	hm = m.Env.PyObject_Size(m, d)
	a = m.M
	if hm != -1 {
		goto dP
	}
	aw = 0
	ax = ao
	ay = 1175
	goto e
dE:
	od = m.Env.PyObject_GetAttr(m, ap, gH)
	a = m.M
	D = od
	goto dF
dQ:
	op = m.Env.PyUnicode_Equal(m, D, bq)
	a = m.M
	br = base.B2i32(op == 0)
	goto B
A:
	ac = m.Env.PyObject_RichCompare(m, D, bq, int32(3))
	a = m.M
	if ac == 0 {
		cC = cv
		cD = D
		goto z
	}
	ok = m.G26
	if ac == ok {
		goto bz
	}
	ol = m.G14
	if ac == ol {
		goto bz
	}
	om = m.G5
	if ac != om {
		goto dR
	}
bz:
	on = m.G26
	dS = base.B2i32(ac == on)
dS:
	gL = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gL {
		goto bA
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gM
	if gM != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bA:
	gN = 0
	if gN <= dS {
		br = dS
		goto B
	}
	h6 = gN
	h7 = cv
	h8 = D
	goto bo
dG:
	dR = *(*int32)(unsafe.Add(a, uint32(D)+4))
	oh = m.G25
	if dR == oh {
		goto A
	}
	oi = m.G27
	if dR != oi {
		goto dT
	}
	if D != bq {
		goto A
	}
	br = 0
	goto B
dT:
	oj = m.G33
	if dR != oj {
		goto A
	}
	if D != bq {
		goto dQ
	}
	br = 0
	goto B
dR:
	oo = m.Env.PyObject_IsTrue(m, ac)
	a = m.M
	dS = oo
	goto dS
dH:
	ot = m.Env.PyObject_GetAttr(m, d, gQ)
	a = m.M
	l = ot
	goto dI
dJ:
	gU = m.Env.PyErr_Occurred(m)
	a = m.M
	if gU == 0 {
		goto dU
	}
	ow = m.G20
	ox = *(*int32)(unsafe.Add(a, uint32(ow)))
	oy = m.Env.PyErr_GivenExceptionMatches(m, gU, ox)
	a = m.M
	if oy == 0 {
		cC = aD
		cD = l
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dU:
	gV = Fn783(m, dT)
	a = m.M
	if gV == 0 {
		cC = aD
		cD = l
		goto z
	}
	ad = gV
	goto bw
dK:
	oC = m.Env.PyObject_GetAttr(m, ad, gW)
	a = m.M
	ae = oC
	goto dL
dM:
	gY = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gY {
		goto bB
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gZ
	if gZ != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bB:
	oD = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	oE = m.G32
	if oD == oE {
		goto dV
	}
	g4 = -2147483647
	bt = ae
	aE = 0
	g5 = an
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aE
	oF = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = oG
	S = Fn772(m, bt, g5, g4)
	a = m.M
	if aE == 0 {
		goto an
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < g6 {
		goto an
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = g7
	if g7 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
an:
	g8 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < g8 {
		goto bC
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = g9
	if g9 != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
bC:
	if S != 0 {
		goto dX
	}
	ha = 0
	bz = ha
	bA = ha
	bB = aD
	bC = l
	goto x
dV:
	dU = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	dV = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	g0 = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < g0 {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(dV))) = g0 + 1
dY:
	g1 = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < g1 {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = g1 + 1
dZ:
	g2 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < g2 {
		goto bD
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = g3
	if g3 != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bD:
	g4 = 2
	bt = dU
	aE = dV
	g5 = b + 132
	goto dW
dX:
	oH = *(*int32)(unsafe.Add(a, uint32(l)+4))
	oI = m.G11
	if oH != oI {
		goto d0
	}
	hb = *(*int32)(unsafe.Add(a, uint32(l)+16))
	cw = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if hb <= cw {
		goto bE
	}
	if cw <= hb>>1 {
		goto bE
	}
	hc = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hc {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = hc + 1
d1:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = cw + 1
	oJ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(oJ+cw<<2))) = S
D:
	hi = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < hi {
		goto bF
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hj
	if hj != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bF:
	hk = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hk {
		goto d
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = hl
	if hl == 0 {
		hQ = S
		goto by
	}
	goto d
d2:
	hg = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < hg {
		goto D
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = hh
	if hh != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
	goto D
bG:
	ic = S
	id = hf
	ie = 0
	ig = aD
	ih = l
	goto bm
d0:
	oL = m.G1
	oM = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l
	he = 0
	cx = m.Env.PyObject_VectorcallMethod(m, oM, b+132, int32(-2147483646), he)
	a = m.M
	if cx != 0 {
		goto d2
	}
	hf = he
	goto bG
bE:
	hd = 0
	oK = m.Env.PyList_Append(m, l, S)
	a = m.M
	if oK < hd {
		hf = hd
		goto bG
	}
	goto D
dP:
	if hm < 2 {
		goto d
	}
	cy = 1176
	aq = Fn948(m, d, -2, 1)
	a = m.M
	if aq == 0 {
		d2 = cy
		goto ak
	}
	oN = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[11])))
	oO = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	ho = *(*int32)(unsafe.Add(a, uint32(oO)+72))
	if ho == 0 {
		goto d3
	}
	oP = m.T0[ho].(func(*base.Module, int32, int32) int32)(m, aq, hn)
	a = m.M
	E = oP
d4:
	if E == 0 {
		h9 = aq
		ia = cy
		goto bn
	}
	hp = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hp {
		goto bH
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hq
	if hq != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bH:
	oR = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[18])))
	oS = m.G5
	if bu != oS {
		goto d5
	}
	oT = m.G5
	if E != oT {
		goto E
	}
	bv = 1
F:
	hu = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hu {
		goto bI
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = hv
	if hv != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bI:
	if bv == 0 {
		goto d
	}
	hw = m.G1
	o3 = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[0])))
	dY = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[19])))
	o4 = *(*int32)(unsafe.Add(a, uint32(dY)+12))
	bw = m.Env.X_PyDict_GetItem_KnownHash(m, o3, dY, o4)
	a = m.M
	if bw == 0 {
		goto d6
	}
	hx = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < hx {
		T = bw
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = hx + 1
	T = bw
bJ:
	bx = Fn948(m, d, -1, 1)
	a = m.M
	if bx != 0 {
		goto d7
	}
	aw = T
	ax = ao
	ay = 1178
	goto e
d3:
	oQ = m.Env.PyObject_GetAttr(m, aq, hn)
	a = m.M
	E = oQ
	goto d4
d8:
	o2 = m.Env.PyUnicode_Equal(m, E, bu)
	a = m.M
	bv = base.B2i32(o2 != 0)
	goto F
E:
	af = m.Env.PyObject_RichCompare(m, E, bu, int32(2))
	a = m.M
	if af == 0 {
		cC = cy
		cD = E
		goto z
	}
	oX = m.G26
	if af == oX {
		goto bK
	}
	oY = m.G14
	if af == oY {
		goto bK
	}
	oZ = m.G5
	if af != oZ {
		goto d9
	}
bK:
	o0 = m.G26
	dX = base.B2i32(af == o0)
ea:
	hr = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hr {
		goto bL
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = hs
	if hs != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bL:
	ht = 0
	if dX < ht {
		h6 = ht
		h7 = cy
		h8 = E
		goto bo
	}
	bv = dX
	goto F
d5:
	dW = *(*int32)(unsafe.Add(a, uint32(E)+4))
	oU = m.G25
	if dW == oU {
		goto E
	}
	oV = m.G27
	if dW != oV {
		goto eb
	}
	if E != bu {
		goto E
	}
	bv = 1
	goto F
eb:
	oW = m.G33
	if dW != oW {
		goto E
	}
	if E != bu {
		goto d8
	}
	bv = 1
	goto F
d9:
	o1 = m.Env.PyObject_IsTrue(m, af)
	a = m.M
	dX = o1
	goto ea
d6:
	hy = m.Env.PyErr_Occurred(m)
	a = m.M
	if hy == 0 {
		goto ec
	}
	o5 = m.G20
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)))
	o7 = m.Env.PyErr_GivenExceptionMatches(m, hy, o6)
	a = m.M
	if o7 == 0 {
		goto bp
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ec:
	hz = Fn783(m, dY)
	a = m.M
	if hz == 0 {
		goto bp
	}
	T = hz
	goto bJ
d7:
	o8 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	o9 = m.G32
	if o8 == o9 {
		goto ed
	}
	hE = -2147483646
	aF = 0
	by = T
	hF = an
ee:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aF
	pa = m.G1
	pb = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = pb
	aG = Fn772(m, by, hF, hE)
	a = m.M
	if aF == 0 {
		goto ao
	}
	hG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < hG {
		goto ao
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = hH
	if hH != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
ao:
	hI = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hI {
		goto bM
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = hJ
	if hJ != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
bM:
	hK = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < hK {
		goto bN
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = hL
	if hL != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
bN:
	hM = 1177
	hN = 0
	if aG != 0 {
		goto ef
	}
	aw = hN
	ax = 0
	ay = hM
	goto e
ed:
	dZ = *(*int32)(unsafe.Add(a, uint32(T)+8))
	d0 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	hA = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < hA {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(d0))) = hA + 1
eg:
	hB = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < hB {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(dZ))) = hB + 1
eh:
	hC = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < hC {
		goto bO
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = hD
	if hD != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bO:
	hE = 3
	aF = d0
	by = dZ
	hF = b + 132
	goto ee
ef:
	pc = Fn1016(m, d, -1, aG, 1)
	a = m.M
	if !(0 <= pc) {
		bz = hN
		bA = 0
		bB = hM
		bC = aG
		goto x
	}
	hO = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < hO {
		goto d
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = hP
	if hP != 0 {
		goto d
	}
	hQ = aG
	goto by
dN:
	ph = m.G1
	pi = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d
	d1 = 0
	cA = m.Env.PyObject_VectorcallMethod(m, pi, b+132, int32(-2147483646), d1)
	a = m.M
	if cA == d1 {
		h5 = d1
		goto bq
	}
	hU = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < hU {
		goto C
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = hV
	if hV != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
	goto C
bx:
	hT = 0
	pg = m.Env.PyList_Append(m, d, y)
	a = m.M
	if hT <= pg {
		goto C
	}
	h5 = hT
	goto bq
dv:
	ir = 106664
	goto dw
dk:
	bE = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	iB = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < iB {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = iB + 1
ei:
	bF = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	if bF == 0 {
		U = 0
		j = bE
		goto ac
	}
	iC = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < iC {
		U = bF
		j = bE
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = iC + 1
	U = bF
	j = bE
	goto ac
dl:
	iF = m.Env.PyErr_Occurred(m)
	a = m.M
	if iF == 0 {
		goto ej
	}
	pp = m.G20
	pq = *(*int32)(unsafe.Add(a, uint32(pp)))
	pr = m.Env.PyErr_GivenExceptionMatches(m, iF, pq)
	a = m.M
	if pr == 0 {
		goto a4
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ej:
	iG = Fn783(m, d3)
	a = m.M
	if iG == 0 {
		goto a4
	}
	n = iG
	goto bc
ae:
	pE = m.Env.PyErr_GivenExceptionMatches(m, j, n)
	a = m.M
	cF = pE
	goto ad
bd:
	if iH&67108864 == 0 {
		goto ae
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if 1 <= d8 {
		goto ek
	}
	ee = 0
bP:
	cF = ee
	goto ad
j:
	iN = bH
	goto do
dm:
	d7 = j
el:
	if d7 == 0 {
		goto em
	}
	iM = *(*int32)(unsafe.Add(a, uint32(d7)+128))
	if iM != n {
		d7 = iM
		goto el
	}
	bH = iI
	goto j
dn:
	d5 = d4 + 16
	d6 = iJ + -1
en:
	iK = *(*int32)(unsafe.Add(a, uint32(d5)))
	iL = base.B2i32(iK == n)
	if iK == n {
		bH = iL
		goto j
	}
	if d6 != 0 {
		d5 = d5 + 4
		d6 = d6 + -1
		goto en
	}
	bH = iL
	goto j
em:
	px = m.G23
	bH = base.B2i32(n == px)
	goto j
ek:
	d9 = n + 16
	iO = d8
eo:
	py = *(*int32)(unsafe.Add(a, uint32(d9)))
	if j == py {
		goto ep
	}
	iP = iO + -1
	if iP != 0 {
		d9 = d9 + 4
		iO = iP
		goto eo
	}
	ea = 0
eq:
	aH = *(*int32)(unsafe.Add(a, uint32(n+16+ea<<2)))
	pz = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	pA = *(*int32)(unsafe.Add(a, uint32(pz)+84))
	if -1 < pA {
		goto k
	}
	pB = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+87)))
	if pB&64 == 0 {
		goto k
	}
	cE = 1
	if j == aH {
		bI = cE
		goto l
	}
	eb = *(*int32)(unsafe.Add(a, uint32(j)+172))
	if eb == 0 {
		goto er
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(eb)+8))
	if iQ < 1 {
		goto k
	}
	ec = eb + 16
	iR = iQ
es:
	pC = *(*int32)(unsafe.Add(a, uint32(ec)))
	if pC == aH {
		bI = cE
		goto l
	}
	iS = iR + -1
	if iS == 0 {
		goto k
	}
	ec = ec + 4
	iR = iS
	goto es
ep:
	ee = 1
	goto bP
l:
	ee = bI
	goto bP
et:
	bI = 0
	goto l
k:
	iU = ea + 1
	if iU != d8 {
		ea = iU
		goto eq
	}
	goto et
er:
	ed = j
eu:
	if ed == 0 {
		goto ev
	}
	iT = *(*int32)(unsafe.Add(a, uint32(ed)+128))
	if iT != aH {
		ed = iT
		goto eu
	}
	bI = cE
	goto l
ev:
	pD = m.G23
	if aH == pD {
		bI = cE
		goto l
	}
	goto k
dp:
	if F != 0 {
		goto ew
	}
	i7 = 0
	i = i7
	N = i7
ap:
	ja = m.G1
	pH = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[0])))
	eg = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[14])))
	pI = *(*int32)(unsafe.Add(a, uint32(eg)+12))
	bL = m.Env.X_PyDict_GetItem_KnownHash(m, pH, eg, pI)
	a = m.M
	if bL == 0 {
		goto ex
	}
	jb = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < jb {
		ag = bL
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = jb + 1
	ag = bL
bQ:
	pM = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[20])))
	pN = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	jf = *(*int32)(unsafe.Add(a, uint32(pN)+72))
	if jf == 0 {
		goto ey
	}
	pO = m.T0[jf].(func(*base.Module, int32, int32) int32)(m, ag, je)
	a = m.M
	o = pO
ez:
	if o != 0 {
		goto eA
	}
	cT = ag
	cU = F
	cV = i
	cW = 1164
	cX = 0
	cY = N
	goto v
ew:
	bJ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	i8 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < i8 {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = i8 + 1
eB:
	bK = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if bK == 0 {
		i = bJ
		N = 0
		goto ap
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < i9 {
		i = bJ
		N = bK
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = i9 + 1
	i = bJ
	N = bK
	goto ap
bR:
	jJ = 0
	cT = jJ
	cU = F
	cV = i
	cW = 1164
	cX = jJ
	cY = N
	goto v
ex:
	jc = m.Env.PyErr_Occurred(m)
	a = m.M
	if jc == 0 {
		goto eC
	}
	pJ = m.G20
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)))
	pL = m.Env.PyErr_GivenExceptionMatches(m, jc, pK)
	a = m.M
	if pL == 0 {
		goto bR
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eC:
	jd = Fn783(m, eg)
	a = m.M
	if jd == 0 {
		goto bR
	}
	ag = jd
	goto bQ
ey:
	pP = m.Env.PyObject_GetAttr(m, ag, je)
	a = m.M
	o = pP
	goto ez
eA:
	jg = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < jg {
		goto bS
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = jh
	if jh != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bS:
	if i == o {
		cI = 1
		goto aq
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)+84))
	if -1 < pR {
		goto ar
	}
	pS = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if pS&64 == 0 {
		goto ar
	}
	pT = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ji = *(*int32)(unsafe.Add(a, uint32(pT)+84))
	if -1 < ji {
		goto bT
	}
	pU = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if pU&64 == 0 {
		goto bT
	}
	jj = 1
	if i == o {
		bM = jj
		goto m
	}
	eh = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if eh == 0 {
		goto eD
	}
	jk = *(*int32)(unsafe.Add(a, uint32(eh)+8))
	if 1 <= jk {
		goto eE
	}
	jo = 0
eF:
	cI = jo
aq:
	jw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < jw {
		goto bU
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = jx
	if jx != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bU:
	if F == 0 {
		goto bV
	}
	p3 = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if p3 == N {
		goto bV
	}
	p4 = m.Env.PyException_SetTraceback(m, F, N)
	a = m.M
bV:
	cJ = *(*int32)(unsafe.Add(a, uint32(A)+88))
	*(*int32)(unsafe.Add(a, uint32(A)+88)) = F
	if cJ == 0 {
		goto as
	}
	jy = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < jy {
		goto as
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = jz
	if jz != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
as:
	if i == 0 {
		goto at
	}
	jA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < jA {
		goto at
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = jB
	if jB != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
at:
	if N == 0 {
		goto au
	}
	jC = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < jC {
		goto au
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = jD
	if jD != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
au:
	if cI != 0 {
		goto eG
	}
	bO = 0
	cT = bO
	cU = bO
	cV = bO
	cW = 1161
	cX = bO
	cY = bO
	goto v
ar:
	p2 = m.Env.PyErr_GivenExceptionMatches(m, i, o)
	a = m.M
	cI = p2
	goto aq
bT:
	if ji&67108864 == 0 {
		goto ar
	}
	el = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if 1 <= el {
		goto eH
	}
	er = 0
bW:
	cI = er
	goto aq
m:
	jo = bM
	goto eF
eD:
	ek = i
eI:
	if ek == 0 {
		goto eJ
	}
	jn = *(*int32)(unsafe.Add(a, uint32(ek)+128))
	if jn != o {
		ek = jn
		goto eI
	}
	bM = jj
	goto m
eE:
	ei = eh + 16
	ej = jk + -1
eK:
	jl = *(*int32)(unsafe.Add(a, uint32(ei)))
	jm = base.B2i32(jl == o)
	if jl == o {
		bM = jm
		goto m
	}
	if ej != 0 {
		ei = ei + 4
		ej = ej + -1
		goto eK
	}
	bM = jm
	goto m
eJ:
	pV = m.G23
	bM = base.B2i32(o == pV)
	goto m
eH:
	em = o + 16
	jp = el
eL:
	pW = *(*int32)(unsafe.Add(a, uint32(em)))
	if i == pW {
		goto eM
	}
	jq = jp + -1
	if jq != 0 {
		em = em + 4
		jp = jq
		goto eL
	}
	en = 0
eN:
	aI = *(*int32)(unsafe.Add(a, uint32(o+16+en<<2)))
	pX = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	pY = *(*int32)(unsafe.Add(a, uint32(pX)+84))
	if -1 < pY {
		goto n
	}
	pZ = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+87)))
	if pZ&64 == 0 {
		goto n
	}
	cH = 1
	if i == aI {
		bN = cH
		goto o
	}
	eo = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if eo == 0 {
		goto eO
	}
	jr = *(*int32)(unsafe.Add(a, uint32(eo)+8))
	if jr < 1 {
		goto n
	}
	ep = eo + 16
	js = jr
eP:
	p0 = *(*int32)(unsafe.Add(a, uint32(ep)))
	if p0 == aI {
		bN = cH
		goto o
	}
	jt = js + -1
	if jt == 0 {
		goto n
	}
	ep = ep + 4
	js = jt
	goto eP
eM:
	er = 1
	goto bW
o:
	er = bN
	goto bW
eQ:
	bN = 0
	goto o
n:
	jv = en + 1
	if jv != el {
		en = jv
		goto eN
	}
	goto eQ
eO:
	eq = i
eR:
	if eq == 0 {
		goto eS
	}
	ju = *(*int32)(unsafe.Add(a, uint32(eq)+128))
	if ju != aI {
		eq = ju
		goto eR
	}
	bN = cH
	goto o
eS:
	p1 = m.G23
	if aI == p1 {
		bN = cH
		goto o
	}
	goto n
eG:
	cK = *(*int32)(unsafe.Add(a, uint32(A)+88))
	jE = 0
	*(*int32)(unsafe.Add(a, uint32(A)+88)) = jE
	jF = 1
	if cK == jE {
		V = jF
		goto f
	}
	jG = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < jG {
		V = jF
		goto f
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = jH
	jI = 1
	if jH == 0 {
		jK = cK
		jL = jI
		goto dq
	}
	V = jI
	goto f
eT:
	ki = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ki {
		goto bX
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = kj
	if kj != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bX:
	if h == 0 {
		goto av
	}
	kk = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < kk {
		goto av
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = kl
	if kl != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
av:
	if g == 0 {
		goto aw
	}
	km = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < km {
		goto aw
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = kn
	if kn != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aw:
	if bP == 0 {
		goto bY
	}
	ko = m.G1
	qm = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[0])))
	ew = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[21])))
	qn = *(*int32)(unsafe.Add(a, uint32(ew)+12))
	bS = m.Env.X_PyDict_GetItem_KnownHash(m, qm, ew, qn)
	a = m.M
	if bS == 0 {
		goto eU
	}
	kp = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < kp {
		ai = bS
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = kp + 1
	ai = bS
bZ:
	qr = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[22])))
	qs = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	kt = *(*int32)(unsafe.Add(a, uint32(qs)+72))
	if kt == 0 {
		goto eV
	}
	qt = m.T0[kt].(func(*base.Module, int32, int32) int32)(m, ai, ks)
	a = m.M
	aj = qt
eW:
	if aj != 0 {
		goto eX
	}
	ex = 0
	b4 = ex
	b5 = c
	b6 = ex
	b7 = ai
	b8 = W
	b9 = e
	ca = 1188
	cb = K
	cc = ex
	goto R
i:
	r = b
	s = c
	p = d
	t = f
	u = g
	v = h
	w = e
	x = 1181
	goto a
cS:
	jV = m.Env.PyErr_Occurred(m)
	a = m.M
	if jV == 0 {
		goto eY
	}
	p7 = m.G20
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)))
	p9 = m.Env.PyErr_GivenExceptionMatches(m, jV, p8)
	a = m.M
	if p9 == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eY:
	jW = Fn783(m, es)
	a = m.M
	if jW == 0 {
		goto i
	}
	ah = jW
	goto aV
cT:
	et = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	eu = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	jX = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < jX {
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(eu))) = jX + 1
eZ:
	jY = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < jY {
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(et))) = jY + 1
e0:
	jZ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < jZ {
		goto b0
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = j0
	if j0 != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
b0:
	j1 = 3
	bR = et
	aJ = eu
	j2 = b + 132
	goto cU
cV:
	j7 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < j7 {
		goto b1
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = j8
	if j8 != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
b1:
	qe = *(*int32)(unsafe.Add(a, uint32(O)+4))
	qf = *(*int32)(unsafe.Add(a, uint32(qe)+112))
	K = m.T0[qf].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	if K == 0 {
		goto e1
	}
	W = m.Env.PySequence_List(m, O)
	a = m.M
	if W != 0 {
		goto eT
	}
	j9 = 0
	b4 = j9
	b5 = c
	b6 = O
	b7 = K
	b8 = g
	b9 = e
	ca = 1181
	cb = h
	cc = j9
	goto R
e1:
	ka = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ka {
		goto b2
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = kb
	if kb != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
b2:
	ev = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	kc = *(*int32)(unsafe.Add(a, uint32(ev)+88))
	if kc == 0 {
		goto p
	}
	kd = *(*int32)(unsafe.Add(a, uint32(kc)+4))
	if kd == 0 {
		goto p
	}
	qg = m.G15
	qh = *(*int32)(unsafe.Add(a, uint32(qg)))
	qi = Fn804(m, kd, qh)
	a = m.M
	if qi == 0 {
		goto i
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ev)+88))
	ke = 0
	*(*int32)(unsafe.Add(a, uint32(ev)+88)) = ke
	if cM == ke {
		goto p
	}
	kf = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < kf {
		goto p
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = kg
	if kg != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	kh = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kh + 29040
	qj = m.G34
	qk = *(*int32)(unsafe.Add(a, uint32(qj)))
	ql = m.Env.PyErr_Format(m, qk, kh+55209, b+48)
	a = m.M
	goto i
G:
	k6 = m.G1
	qL = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[0])))
	eD = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[23])))
	qM = *(*int32)(unsafe.Add(a, uint32(eD)+12))
	bV = m.Env.X_PyDict_GetItem_KnownHash(m, qL, eD, qM)
	a = m.M
	if bV == 0 {
		goto e2
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < k7 {
		ak = bV
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = k7 + 1
	ak = bV
b3:
	qQ = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	qR = m.G32
	if qQ == qR {
		goto e3
	}
	bW = ak
	le = -2147483646
	aN = 0
	lf = an
e4:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aN
	qS = m.G1
	qT = *(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = qT
	I = Fn772(m, bW, lf, le)
	a = m.M
	if aN == 0 {
		goto ax
	}
	lg = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < lg {
		goto ax
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = lh
	if lh != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
ax:
	li = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < li {
		goto b4
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = lj
	if lj != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
b4:
	if I != 0 {
		goto e5
	}
	r = b
	s = c
	p = d
	t = f
	u = G
	v = H
	w = e
	x = 1190
	goto a
bY:
	G = W
	H = K
	goto G
ay:
	r = b
	s = c
	p = d
	t = f
	u = W
	v = K
	w = e
	x = eC
	goto a
az:
	eC = 1188
	goto ay
eU:
	kq = m.Env.PyErr_Occurred(m)
	a = m.M
	if kq == 0 {
		goto e6
	}
	qo = m.G20
	qp = *(*int32)(unsafe.Add(a, uint32(qo)))
	qq = m.Env.PyErr_GivenExceptionMatches(m, kq, qp)
	a = m.M
	if qq == 0 {
		goto az
	}
	m.Env.PyErr_Clear(m)
	a = m.M
e6:
	kr = Fn783(m, ew)
	a = m.M
	if kr == 0 {
		goto az
	}
	ai = kr
	goto bZ
eV:
	qu = m.Env.PyObject_GetAttr(m, ai, ks)
	a = m.M
	aj = qu
	goto eW
eX:
	ku = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ku {
		goto b5
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = kv
	if kv != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
b5:
	qv = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	qw = m.G32
	if qv == qw {
		goto e7
	}
	kA = -2147483647
	bT = aj
	aL = 0
	kB = an
e8:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aL
	X = Fn772(m, bT, kB, kA)
	a = m.M
	if aL == 0 {
		goto aA
	}
	kC = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < kC {
		goto aA
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = kD
	if kD != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aA:
	kE = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < kE {
		goto b6
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = kF
	if kF != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
b6:
	if X == 0 {
		goto az
	}
	qx = m.G26
	if X == qx {
		goto b7
	}
	qy = m.G14
	if X == qy {
		goto b7
	}
	qz = m.G5
	if X != qz {
		goto e9
	}
b7:
	qA = m.G26
	kI = base.B2i32(X == qA)
fa:
	kJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < kJ {
		goto b8
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = kK
	if kK != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
b8:
	if kI == 0 {
		goto bY
	}
	kL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < kL {
		goto fb
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = kL + 1
fb:
	kM = m.G1
	qB = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = qB
	qC = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c
	aM = m.Env.PyObject_VectorcallMethod(m, qC, b+132, int32(-2147483646), int32(0))
	a = m.M
	kN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < kN {
		goto b9
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = kO
	if kO != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b9:
	if aM == 0 {
		goto ca
	}
	P = m.Env.PyObject_GetIter(m, aM)
	a = m.M
	if P != 0 {
		goto fc
	}
	kP = 0
	mJ = aM
	mK = kP
	mL = kP
	mM = W
	mN = 1189
	mO = K
	goto aL
e7:
	ey = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	ez = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	kw = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < kw {
		goto fd
	}
	*(*int32)(unsafe.Add(a, uint32(ez))) = kw + 1
fd:
	kx = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < kx {
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(ey))) = kx + 1
fe:
	ky = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ky {
		goto cb
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = kz
	if kz != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
cb:
	kA = 2
	bT = ey
	aL = ez
	kB = b + 132
	goto e8
e9:
	kG = 0
	kH = m.Env.PyObject_IsTrue(m, X)
	a = m.M
	if kG <= kH {
		kI = kH
		goto fa
	}
	eA = 0
	eR = X
	eS = eA
	eT = c
	eU = kG
	eV = eA
	eW = W
	eX = e
	eY = 1188
	eZ = K
	e0 = eA
	goto a3
ca:
	eC = 1189
	goto ay
fc:
	kQ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < kQ {
		goto cc
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = kR
	if kR != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
cc:
	qD = *(*int32)(unsafe.Add(a, uint32(P)+4))
	qE = *(*int32)(unsafe.Add(a, uint32(qD)+112))
	bU = m.T0[qE].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	if bU == 0 {
		goto ff
	}
	cN = m.Env.PySequence_List(m, P)
	a = m.M
	if cN == 0 {
		df = b
		dg = c
		dh = d
		di = bU
		dj = f
		dk = W
		dl = e
		dm = 1189
		dn = K
		do = P
		goto aJ
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < k0 {
		goto cd
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = k1
	if k1 != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
cd:
	k2 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < k2 {
		goto ce
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = k3
	if k3 != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ce:
	k4 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < k4 {
		G = cN
		H = bU
		goto G
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = k5
	if k5 != 0 {
		G = cN
		H = bU
		goto G
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	G = cN
	H = bU
	goto G
ff:
	kS = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < kS {
		goto cf
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = kT
	if kT != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
cf:
	eB = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	kU = *(*int32)(unsafe.Add(a, uint32(eB)+88))
	if kU == 0 {
		goto q
	}
	kV = *(*int32)(unsafe.Add(a, uint32(kU)+4))
	if kV == 0 {
		goto q
	}
	qF = m.G15
	qG = *(*int32)(unsafe.Add(a, uint32(qF)))
	qH = Fn804(m, kV, qG)
	a = m.M
	if qH == 0 {
		goto ca
	}
	cO = *(*int32)(unsafe.Add(a, uint32(eB)+88))
	kW = 0
	*(*int32)(unsafe.Add(a, uint32(eB)+88)) = kW
	if cO == kW {
		goto q
	}
	kX = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < kX {
		goto q
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = kY
	if kY != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	kZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kZ + 29040
	qI = m.G34
	qJ = *(*int32)(unsafe.Add(a, uint32(qI)))
	qK = m.Env.PyErr_Format(m, qJ, kZ+55209, b+64)
	a = m.M
	eC = 1189
	goto ay
e2:
	k8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k8 == 0 {
		goto cg
	}
	qN = m.G20
	qO = *(*int32)(unsafe.Add(a, uint32(qN)))
	qP = m.Env.PyErr_GivenExceptionMatches(m, k8, qO)
	a = m.M
	if qP != 0 {
		goto fg
	}
	r = b
	s = c
	p = d
	t = f
	u = G
	v = H
	w = e
	x = 1190
	goto a
cg:
	k9 = Fn783(m, eD)
	a = m.M
	if k9 != 0 {
		ak = k9
		goto b3
	}
	r = b
	s = c
	p = d
	t = f
	u = G
	v = H
	w = e
	x = 1190
	goto a
fg:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cg
e3:
	eE = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	eF = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	la = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < la {
		goto fh
	}
	*(*int32)(unsafe.Add(a, uint32(eF))) = la + 1
fh:
	lb = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < lb {
		goto fi
	}
	*(*int32)(unsafe.Add(a, uint32(eE))) = lb + 1
fi:
	lc = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < lc {
		goto ch
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ld
	if ld != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ch:
	bW = eE
	le = 3
	aN = eF
	lf = b + 132
	goto e4
e5:
	if f == 0 {
		goto aB
	}
	lk = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < lk {
		goto aB
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ll
	if ll != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aB:
	lm = m.G1
	qU = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[0])))
	eG = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[25])))
	qV = *(*int32)(unsafe.Add(a, uint32(eG)+12))
	bX = m.Env.X_PyDict_GetItem_KnownHash(m, qU, eG, qV)
	a = m.M
	if bX == 0 {
		goto fj
	}
	ln = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ln {
		al = bX
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = ln + 1
	al = bX
ci:
	qZ = *(*int32)(unsafe.Add(a, uint32(al)+4))
	q0 = m.G32
	if qZ == q0 {
		goto fk
	}
	bY = al
	aO = 0
	lu = -2147483647
	lv = an
fl:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aO
	cP = Fn772(m, bY, lv, lu)
	a = m.M
	if aO == 0 {
		goto aC
	}
	lw = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < lw {
		goto aC
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = lx
	if lx != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aC:
	ly = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < ly {
		goto cj
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = lz
	if lz != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
cj:
	if cP == 0 {
		goto aD
	}
	lA = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < lA {
		goto ck
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = lB
	if lB != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
ck:
	q1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	q2 = m.G11
	if q1 != q2 {
		goto fm
	}
	lC = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if lC <= cQ {
		goto cl
	}
	if cQ <= lC>>1 {
		goto cl
	}
	lD = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < lD {
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = lD + 1
fn:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cQ + 1
	q3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(q3+cQ<<2))) = I
H:
	q7 = m.G1
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)+uint32(_consts[26])))
	cS = m.Env.PyUnicode_Join(m, q8, G)
	a = m.M
	if cS != 0 {
		goto fo
	}
	r = b
	s = c
	p = d
	t = I
	u = G
	v = H
	w = e
	x = 1193
	goto a
aD:
	r = b
	s = c
	p = d
	t = I
	u = G
	v = H
	w = e
	x = 1191
	goto a
fj:
	lo = m.Env.PyErr_Occurred(m)
	a = m.M
	if lo == 0 {
		goto fp
	}
	qW = m.G20
	qX = *(*int32)(unsafe.Add(a, uint32(qW)))
	qY = m.Env.PyErr_GivenExceptionMatches(m, lo, qX)
	a = m.M
	if qY == 0 {
		goto aD
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fp:
	lp = Fn783(m, eG)
	a = m.M
	if lp == 0 {
		goto aD
	}
	al = lp
	goto ci
fk:
	eH = *(*int32)(unsafe.Add(a, uint32(al)+8))
	eI = *(*int32)(unsafe.Add(a, uint32(al)+12))
	lq = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < lq {
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(eI))) = lq + 1
fq:
	lr = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < lr {
		goto fr
	}
	*(*int32)(unsafe.Add(a, uint32(eH))) = lr + 1
fr:
	ls = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ls {
		goto cm
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = lt
	if lt != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
cm:
	bY = eH
	aO = eI
	lu = 2
	lv = b + 132
	goto fl
cn:
	r = b
	s = c
	p = d
	t = I
	u = G
	v = H
	w = e
	x = 1192
	goto a
fm:
	q5 = m.G1
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d
	lE = 0
	cR = m.Env.PyObject_VectorcallMethod(m, q6, b+132, int32(-2147483646), lE)
	a = m.M
	if cR == lE {
		goto cn
	}
	lF = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < lF {
		goto H
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = lG
	if lG != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
	goto H
cl:
	q4 = m.Env.PyList_Append(m, d, I)
	a = m.M
	if 0 <= q4 {
		goto H
	}
	goto cn
fo:
	lH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < lH {
		c = cS
		f = I
		g = G
		h = H
		goto b
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = lI
	if lI != 0 {
		c = cS
		f = I
		g = G
		h = H
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	c = cS
	f = I
	g = G
	h = H
	goto b
cO:
	e1 = *(*int32)(unsafe.Add(a, uint32(am)+8))
	e2 = *(*int32)(unsafe.Add(a, uint32(am)+12))
	lR = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < lR {
		goto fs
	}
	*(*int32)(unsafe.Add(a, uint32(e2))) = lR + 1
fs:
	lS = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < lS {
		goto ft
	}
	*(*int32)(unsafe.Add(a, uint32(e1))) = lS + 1
ft:
	lT = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < lT {
		goto co
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = lU
	if lU != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
co:
	bZ = e1
	lV = 2
	aP = e2
	lW = b + 132
	goto cP
cQ:
	l2 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	rb = m.G13
	if l2 == rb {
		goto fu
	}
	rc = m.G11
	if l2 != rc {
		goto fv
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if l3 != 2 {
		b0 = l3
		goto cp
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(l4)))
	l5 = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < l5 {
		l6 = l4
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = l5 + 1
	rd = *(*int32)(unsafe.Add(a, uint32(q)+12))
	l6 = rd
fw:
	e3 = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	l7 = *(*int32)(unsafe.Add(a, uint32(e3)))
	if l7 <= 1073741823 {
		e6 = e3
		me = l7
		mf = c0
		goto cq
	}
	b1 = e3
	b2 = c0
cr:
	mg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < mg {
		Y = b1
		z = b2
		goto I
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = mh
	if mh == 0 {
		mn = b1
		mo = q
		mp = b2
		goto cs
	}
	Y = b1
	z = b2
I:
	if e == 0 {
		goto aE
	}
	mq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < mq {
		goto aE
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = mr
	if mr != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aE:
	ms = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ms {
		goto ct
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = mt
	if mt != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ct:
	ro = *(*int32)(unsafe.Add(a, uint32(d)+4))
	rp = m.G11
	if ro != rp {
		goto fx
	}
	mu = *(*int32)(unsafe.Add(a, uint32(d)+16))
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if mu <= c2 {
		goto cu
	}
	if c2 <= mu>>1 {
		goto cu
	}
	mv = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < mv {
		goto fy
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = mv + 1
fy:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c2 + 1
	rq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(rq+c2<<2))) = z
	c = Y
	e = z
	goto b
cs:
	m.Env.X_Py_Dealloc(m, mo)
	a = m.M
	Y = mn
	z = mp
	goto I
fz:
	mi = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < mi {
		goto cv
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = mj
	if mj != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
cv:
	rl = *(*int32)(unsafe.Add(a, uint32(L)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(rl)+112))
	az = m.T0[e7].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	if az != 0 {
		goto fA
	}
	mA = 0
	goto aO
cw:
	e8 = 0
	e9 = 1155
	goto S
fv:
	L = m.Env.PyObject_GetIter(m, q)
	a = m.M
	if L != 0 {
		goto fz
	}
	goto cw
cq:
	*(*int32)(unsafe.Add(a, uint32(e6))) = me + 1
	b1 = e6
	b2 = mf
	goto cr
fB:
	c1 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	mc = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < mc {
		goto fC
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = mc + 1
fC:
	e5 = *(*int32)(unsafe.Add(a, uint32(q)+20))
	md = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741824 <= md {
		b1 = e5
		b2 = c1
		goto cr
	}
	e6 = e5
	me = md
	mf = c1
	goto cq
cp:
	if b0 < 3 {
		goto fD
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	re = m.G1
	rf = m.G34
	rg = *(*int32)(unsafe.Add(a, uint32(rf)))
	rh = m.Env.PyErr_Format(m, rg, re+106128, b)
	a = m.M
	goto cw
fu:
	l8 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if l8 == 2 {
		goto fB
	}
	b0 = l8
	goto cp
fD:
	e4 = 0
	l9 = 1155
	if b0 < e4 {
		e8 = e4
		e9 = l9
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b0
	ma = m.G1
	if b0 == 1 {
		goto fE
	}
	mb = 29040
fF:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ma + mb
	ri = m.G34
	rj = *(*int32)(unsafe.Add(a, uint32(ri)))
	rk = m.Env.PyErr_Format(m, rj, ma+55209, b+16)
	a = m.M
	e8 = e4
	e9 = l9
	goto S
fE:
	mb = 106664
	goto fF
fA:
	b3 = m.T0[e7].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	if b3 == 0 {
		mA = 1
		goto aO
	}
	mk = 0
	rm = m.T0[e7].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	rn = Fn1038(m, rm, 2)
	a = m.M
	if !(mk <= rn) {
		aQ = b3
		aR = 0
		aS = c
		aT = mk
		aU = az
		aV = g
		aW = e
		aX = 1155
		aY = h
		aZ = L
		goto t
	}
	ml = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ml {
		Y = b3
		z = az
		goto I
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = mm
	if mm != 0 {
		Y = b3
		z = az
		goto I
	}
	mn = b3
	mo = L
	mp = az
	goto cs
fx:
	rs = m.G1
	rt = *(*int32)(unsafe.Add(a, uint32(rs)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d
	mw = 0
	c3 = m.Env.PyObject_VectorcallMethod(m, rt, b+132, int32(-2147483646), mw)
	a = m.M
	if c3 == mw {
		goto aQ
	}
	mx = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < mx {
		c = Y
		e = z
		goto b
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = my
	if my != 0 {
		c = Y
		e = z
		goto b
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
	c = Y
	e = z
	goto b
cu:
	rr = m.Env.PyList_Append(m, d, z)
	a = m.M
	if 0 <= rr {
		c = Y
		e = z
		goto b
	}
	goto aQ
cJ:
	mE = 106664
	goto cK
}
func Fn2639(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn4297(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, ih, b, c, ii, ij, b2, c0, ik, il, im, c1, c2, in, b3, io int32
	var aO, c3, c4, ip, iq, ir, c5, b4, c6, d, e, f, c7, af, is, it int32
	var iu, c8, c9, iv, b5, iw, aP, da, db, ix, iy, iz, dc, r, iA, iB int32
	var bf, b6, dd, de, df, dg, dh, ag, di, dj, iC, iD, aQ, dk, iE, bg int32
	var dl, dm, b7, dn, do, dp, dq, t, iF, dr, ds, H, iG, dt, du, b8 int32
	var bh, dv, iH, dw, dx, I, dy, dz, dA, bi, iI, J, dB, iJ, bj, bk int32
	var dC, dD, dE, dF, aR, ah, dG, dH, dI, bl, dJ, dK, dL, dM, dN, dO int32
	var dP, dQ, dR, iK, b9, u, iL, dS, aS, dT, bm, dU, iM, ca, dV, cb int32
	var dW, iN, cc, iO, aT, dX, dY, iP, iQ, iR, dZ, cd, d0, d1, d2, d3 int32
	var d4, iS, iT, iU, iV, iW, d5, d6, d7, bn, d8, bo, iX, iY, v, iZ int32
	var i0, ce, cf, d9, ea, eb, ec, ed, bp, ee, ai, i1, i2, w, ef, K int32
	var eg, eh, ei, ej, ek, el, i3, i4, L, cg, i5, i6, x, i7, i8, ch int32
	var ci, em, en, eo, ep, cj, aU, eq, er, es, bq, et, eu, ev, ew, ex int32
	var ey, aV, i9, ja, y, jb, ez, jc, eA, jd, je, l, eB, eC, eD, eE int32
	var jf, eF, ck, jg, eG, jh, ji, z, eH, jj, aj, eI, jk, jl, A, jm int32
	var eJ, jn, jo, ak, eK, eL, eM, eN, eO, eP, eQ, eR, eS, br, eT, eU int32
	var eV, eW, jp, jq, jr, js, jt, ju, al, cl, jv, cm, cn, jw, co, jx int32
	var jy, jz, eX, eY, o, s, am, an, ao, jA, jB, jC, jD, eZ, e0, e1 int32
	var e2, e3, cp, bs, e4, e5, e6, bt, e7, e8, e9, bu, fa, fb, fc, jE int32
	var fd, jF, fe, jG, jH, jI, ff, jJ, jK, jL, jM, ap, fg, fh, fi, fj int32
	var fk, fl, fm, jN, jO, fn, fo, fp, fq, cq, cr, cs, ct, cu, fr, aq int32
	var ar, as, N, O, P, at, jP, aW, jQ, jR, fs, cv, cw, cx, aX, bv int32
	var p, ft, fu, fv, fw, jS, jT, jU, jV, jW, cy, fx, fy, fz, jX, cz int32
	var jY, jZ, j0, cA, j1, j2, j3, bw, Q, R, j4, j5, j6, j7, j8, aY int32
	var cB, fA, fB, fC, bx, fD, fE, fF, by, fG, fH, fI, bz, fJ, fK, fL int32
	var bA, fM, fN, fO, fP, fQ, fR, fS, fT, S, T, U, V, W, X, n int32
	var aZ, j9, ka, kb, cC, fU, fV, Y, kc, kd, ke, kf, kg, kh, fW, B int32
	var ki, fX, kj, fY, kk, kl, k, bB, fZ, f0, f1, km, f2, cD, kn, f3 int32
	var ko, kp, C, cE, kq, kr, D, f4, ks, kt, au, f5, f6, f7, f8, f9 int32
	var ga, gb, gc, bC, gd, ge, gf, gg, cF, gh, gi, a0, bD, bE, bF, gj int32
	var gk, gl, bG, gm, gn, gp, bH, gq, gr, gs, Z, ku, gt, kv, gu, kw int32
	var kx, ky, kz, gv, kA, kB, kC, kD, aa, gw, gx, cG, gy, gz, a1, a2 int32
	var a3, a4, a5, ab, ac, a6, a7, a8, bI, gA, bJ, gB, gC, gD, gE, gF int32
	var gG, bK, gH, gI, gJ, gK, gL, gM, cH, cI, cJ, av, bL, q, gN, gO int32
	var gP, gQ, gR, kE, kF, kG, kH, kI, cK, gS, gT, gU, kJ, cL, kK, kL int32
	var kM, cM, kN, kO, kP, aw, ax, ay, gV, gW, gX, gY, gZ, g0, g1, g2 int32
	var g3, kQ, az, aA, aB, aC, ad, aD, aE, cN, aF, aG, g4, bM, g5, g6 int32
	var g7, g8, g9, ha, E, kR, kS, bN, bO, hb, hc, hd, he, hf, aH, a9 int32
	var hg, kT, kU, cO, hh, hi, hj, hk, hl, cP, hm, kV, cQ, kW, ba, hn int32
	var ho, kX, kY, kZ, hp, cR, F, k0, hq, cS, k1, hr, k2, k3, aI, hs int32
	var k4, k5, bP, bQ, ht, hu, hv, hw, aJ, bb, hx, hy, aK, hz, hA, hB int32
	var hC, hD, hE, cT, hF, hG, hH, hI, bR, hJ, hK, k6, bS, k7, cU, ae int32
	var k8, hL, cV, hM, cW, hN, k9, la, hO, bT, hP, hQ, hR, lb, aL, bU int32
	var hS, hT, lc, hU, hV, hW, hX, ld, le, hY, cX, hZ, h0, g, h, i int32
	var bV, h1, h2, bc, G, bd, bW, h3, h4, bX, h5, h6, h7, h8, bY, h9 int32
	var ia, bZ, ib, ic, b0, id, ie, lf, ig, be, lg, b1, aM, aN int32
	var cY, cZ int64
	j = 0
	ih = m.G0
	b = ih - 80
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	ii = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ii {
	case 0:
		goto bh
	case 1:
		goto bi
	case 2:
		goto bj
	case 3:
		goto bk
	case 4:
		goto bl
	default:
		aM = b
		aN = j
	}
f:
	m.G0 = aM + 80
	return aN
ac:
	*(*int32)(unsafe.Add(a, uint32(b1)+8)) = aL
	m.Env.PyObject_GC_Track(m, b1)
	a = m.M
	aM = b
	aN = b1
	goto f
i:
	lg = *(*int32)(unsafe.Add(a, uint32(be)+76))
	aM = be
	aN = lg
	goto f
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4178(m, l0)
	a = m.M
	be = b
	goto i
g:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bW == 0 {
		goto m
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < h3 {
		goto m
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = h4
	if h4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
m:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bX == 0 {
		goto n
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < h5 {
		goto n
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = h6
	if h6 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
n:
	if G == 0 {
		goto o
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < h7 {
		goto o
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = h8
	if h8 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
o:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bY == 0 {
		goto p
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < h9 {
		goto p
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = ia
	if ia != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
p:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bZ == 0 {
		goto q
	}
	ib = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < ib {
		goto q
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ic
	if ic != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
q:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if b0 == 0 {
		goto r
	}
	id = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < id {
		goto r
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = ie
	if ie != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
r:
	lf = *(*int32)(unsafe.Add(a, uint32(bc)+88))
	if lf == 0 {
		goto j
	}
	ig = m.G1
	Fn4311(m)
	a = m.M
	Fn4167(m, ig+52121, bd, ig+843)
	a = m.M
	goto j
a:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bV == 0 {
		bc = g
		G = h
		bd = i
		goto g
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < h1 {
		bc = g
		G = h
		bd = i
		goto g
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = h2
	if h2 != 0 {
		bc = g
		G = h
		bd = i
		goto g
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	bc = g
	G = h
	bd = i
	goto g
s:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	k7 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	cU = k7
bm:
	ae = *(*int32)(unsafe.Add(a, uint32(cU)))
	if ae == 0 {
		goto bn
	}
	k8 = m.G5
	if ae != k8 {
		goto bo
	}
bn:
	hL = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	if hL != 0 {
		cU = hL
		goto bm
	}
	cV = 0
	hO = cV
	bT = bS
	hP = cV
	hQ = cV
bp:
	hR = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < hR {
		aL = bT
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = hR + 1
	lb = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aL = lb
bq:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = hO
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = hQ
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = hP
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aL
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bU == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	hS = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < hS {
		goto t
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = hT
	if hT != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	lc = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[27])))
	if hU == 0 {
		goto br
	}
	hV = m.G1
	hW = hU + -1
	*(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[27]))) = hW
	hX = *(*int32)(unsafe.Add(a, uint32(hV+938484+hW<<2+712)))
	m.Env.X_Py_NewReference(m, hX)
	a = m.M
	b1 = hX
	goto ac
ad:
	k0 = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[28])))
	cS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k1 = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	hr = *(*int32)(unsafe.Add(a, uint32(k1)+72))
	if hr == 0 {
		goto bs
	}
	k2 = m.T0[hr].(func(*base.Module, int32, int32) int32)(m, cS, hq)
	a = m.M
	aI = k2
bt:
	hs = 45
	if aI != 0 {
		goto bu
	}
	g = l1
	h = 0
	i = hs
	goto a
ae:
	g = l1
	h = 0
	i = 45
	goto a
af:
	kR = *(*int32)(unsafe.Add(a, uint32(E)+4))
	kS = m.G32
	if kR == kS {
		goto bv
	}
	hf = b + 4
	aH = 0
	a9 = E
	hg = -2147483647
bw:
	*(*int32)(unsafe.Add(a, uint32(b))) = aH
	kT = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = kU
	cO = Fn4163(m, a9, hf, hg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cO
	if aH == 0 {
		goto u
	}
	hh = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < hh {
		goto u
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = hi
	if hi != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
u:
	hj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hj
	hk = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < hk {
		goto ag
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = hl
	if hl != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	if cO != 0 {
		goto bx
	}
	g = l1
	h = hj
	i = 42
	goto a
v:
	g4 = *(*int32)(unsafe.Add(a, uint32(ad)+92))
	bM = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = cN
	if bM == 0 {
		goto w
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < g5 {
		goto w
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = g6
	if g6 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
w:
	if aF == 0 {
		goto x
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < g7 {
		goto x
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = g8
	if g8 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
x:
	if aG == 0 {
		g = ad
		h = aD
		i = aE
		goto a
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < g9 {
		g = ad
		h = aD
		i = aE
		goto a
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ha
	if ha != 0 {
		g = ad
		h = aD
		i = aE
		goto a
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	g = ad
	h = aD
	i = aE
	goto a
d:
	ad = l1
	aD = az
	aE = 58
	cN = aA
	aF = aB
	aG = aC
	goto v
y:
	az = 0
	aA = d
	aB = e
	aC = f
	goto d
b:
	g2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	if 1073741823 < g3 {
		goto j
	}
	kQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(kQ))) = g3 + 1
	goto j
ah:
	m.Env.X_Py_Dealloc(m, g1)
	a = m.M
	goto b
z:
	if ax == 0 {
		goto A
	}
	gV = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gV {
		goto A
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gW
	if gW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
A:
	if aw == 0 {
		goto B
	}
	gX = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < gX {
		goto B
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = gY
	if gY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
B:
	if ay == 0 {
		goto b
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gZ {
		goto b
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = g0
	if g0 != 0 {
		goto b
	}
	g1 = ay
	goto ah
k:
	gA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gA
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bJ == gA {
		goto C
	}
	gB = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < gB {
		goto C
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = gC
	if gC != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
C:
	gD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gD
	if ac == gD {
		goto D
	}
	gE = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gE {
		goto D
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gF
	if gF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
D:
	gG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gG
	bK = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bK == gG {
		goto E
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < gH {
		goto E
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = gI
	if gI != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
E:
	gJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gJ
	if ab == gJ {
		goto F
	}
	gK = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gK {
		goto F
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gL
	if gL != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
F:
	gM = m.G1
	Fn4167(m, gM+52101, bI, gM+843)
	a = m.M
	Fn4304(m, l1, b+72, b+64, b+44)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b))) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cJ
	av = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = av
	if av == 0 {
		goto G
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b)+60))
	q = Fn4204(m, bL, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	gN = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < gN {
		goto ai
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = gO
	if gO != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	gP = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gP {
		goto aj
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = gQ
	if gQ != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aj:
	gR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gR
	if q == gR {
		goto G
	}
	kE = m.G26
	if q == kE {
		goto ak
	}
	kF = m.G14
	if q == kF {
		goto ak
	}
	kG = m.G5
	if q != kG {
		goto by
	}
ak:
	kH = m.G26
	cK = base.B2i32(q == kH)
bz:
	gS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gS {
		goto al
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gT
	if gT != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
al:
	gU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gU
	if cK < gU {
		goto G
	}
	if cK != 0 {
		goto bA
	}
	kJ = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn4196(m, kJ, cH, cI, cJ)
	a = m.M
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cL
G:
	kK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	kL = *(*int32)(unsafe.Add(a, uint32(b)+52))
	kM = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn4309(m, l1, kK, kL, kM)
	a = m.M
	az = 0
	aA = a6
	aB = a7
	aC = a8
	goto d
h:
	ab = 0
	ac = a1
	a6 = a2
	a7 = a3
	a8 = a4
	bI = a5
	goto k
H:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aa
	gw = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gw {
		goto am
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gx
	if gx != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
am:
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cG
	if aa == cG {
		az = cG
		aA = bD
		aB = bE
		aC = bF
		goto d
	}
	gy = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gy {
		goto an
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gz
	if gz != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aw = bD
	ax = bE
	ay = bF
	goto z
bB:
	ky = m.G1
	kz = m.Env.Py_EnterRecursiveCall(m, ky+14034)
	a = m.M
	if kz != 0 {
		goto ao
	}
	gv = m.T0[gu].(func(*base.Module, int32, int32, int32) int32)(m, Z, gt, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if gv != 0 {
		aa = gv
		goto H
	}
	kA = m.Env.PyErr_Occurred(m)
	a = m.M
	if kA != 0 {
		goto ao
	}
	kB = m.G1
	kC = m.G24
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	m.Env.PyErr_SetString(m, kD, kB+52899)
	a = m.M
ao:
	aa = 0
	goto H
bC:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cb
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dV
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ca
	kx = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = kx
	Fn4189(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	be = b
	goto i
ap:
	if a0 == 0 {
		goto I
	}
	gj = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gj {
		goto I
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gk
	if gk != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
I:
	gl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gl
	bG = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bG == gl {
		goto J
	}
	gm = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < gm {
		goto J
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = gn
	if gn != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
J:
	gp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gp
	bH = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bH == gp {
		goto K
	}
	gq = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gq {
		goto K
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = gr
	if gr != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
K:
	gs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gs
	Z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Z == gs {
		aw = bD
		ax = bE
		ay = bF
		goto z
	}
	ku = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[30])))
	kv = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	gu = *(*int32)(unsafe.Add(a, uint32(kv)+64))
	if gu != 0 {
		goto bB
	}
	kw = m.Env.PyObject_Call(m, Z, gt, int32(0))
	a = m.M
	aa = kw
	goto H
aq:
	ki = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[31])))
	kj = *(*int32)(unsafe.Add(a, uint32(B)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(kj)+72))
	if fY == 0 {
		goto bD
	}
	kk = m.T0[fY].(func(*base.Module, int32, int32) int32)(m, B, fX)
	a = m.M
	k = kk
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	bB = 59
	if k == 0 {
		a1 = B
		a2 = d
		a3 = e
		a4 = f
		a5 = bB
		goto h
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fZ {
		goto ar
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = f0
	if f0 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ar:
	f1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < f1 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = f1 + 1
bF:
	km = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[32])))
	cD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	kn = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	f3 = *(*int32)(unsafe.Add(a, uint32(kn)+72))
	if f3 == 0 {
		goto bG
	}
	ko = m.T0[f3].(func(*base.Module, int32, int32) int32)(m, cD, f2)
	a = m.M
	C = ko
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	if C != 0 {
		goto bI
	}
	ab = k
	ac = 0
	a6 = d
	a7 = e
	a8 = f
	bI = 60
	goto k
l:
	fW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fW
	az = fW
	aA = d
	aB = e
	aC = f
	goto d
c:
	n = 0
	aZ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	Fn4151(m, S)
	a = m.M
	j9 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn4151(m, j9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	ka = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn4151(m, ka)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	Fn4151(m, n)
	a = m.M
	kb = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn4151(m, kb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	Fn4151(m, U)
	a = m.M
	Fn4310(m, aZ, b+48, b+40, b+28)
	a = m.M
	Fn4304(m, aZ, b+60, b+56, b+52)
	a = m.M
	cC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fU = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < fU {
		goto as
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = fV
	if fV != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
as:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Y
	kc = *(*int32)(unsafe.Add(a, uint32(b)+48))
	kd = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ke = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn4309(m, aZ, kc, kd, ke)
	a = m.M
	kf = *(*int32)(unsafe.Add(a, uint32(b)+60))
	kg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	kh = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn4196(m, aZ, kf, kg, kh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Y
	ad = aZ
	aD = n
	aE = T
	cN = V
	aF = W
	aG = X
	goto v
at:
	fT = 0
	S = fT
	T = bo
	U = fT
	V = d
	W = e
	X = f
	goto c
L:
	j4 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if j4 != 0 {
		goto bJ
	}
	j5 = m.Env.PyThreadState_Get(m)
	a = m.M
	j6 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	j8 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn4196(m, j5, j6, j7, j8)
	a = m.M
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aY
	S = aY
	T = 56
	U = aY
	V = bw
	W = Q
	X = R
	goto c
e:
	Fn4151(m, aq)
	a = m.M
	jP = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn4151(m, jP)
	a = m.M
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aW
	jQ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn4151(m, jQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aW
	Fn4151(m, at)
	a = m.M
	jR = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn4151(m, jR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aW
	Fn4151(m, as)
	a = m.M
	fs = m.G1
	Fn4167(m, fs+52101, ar, fs+843)
	a = m.M
	Fn4304(m, l1, b+68, b+36, b+32)
	a = m.M
	cv = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b))) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cx
	aX = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	if aX == aW {
		goto M
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+60))
	p = Fn4204(m, bv, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	ft = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ft {
		goto au
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = fu
	if fu != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	fv = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fv {
		goto av
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fw
	if fw != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
av:
	if p == 0 {
		goto M
	}
	jS = m.G26
	if p == jS {
		goto aw
	}
	jT = m.G14
	if p == jT {
		goto aw
	}
	jU = m.G5
	if p != jU {
		goto bK
	}
aw:
	jV = m.G26
	cy = base.B2i32(p == jV)
bL:
	fx = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fx {
		goto ax
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fy
	if fy != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ax:
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fz
	if cy < fz {
		goto M
	}
	if cy != 0 {
		goto bM
	}
	jX = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn4196(m, jX, cv, cw, cx)
	a = m.M
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cz
M:
	jY = *(*int32)(unsafe.Add(a, uint32(b)+48))
	jZ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	j0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn4309(m, l1, jY, jZ, j0)
	a = m.M
	S = aW
	T = 49
	U = 0
	V = N
	W = O
	X = P
	goto c
N:
	fr = 0
	aq = fr
	ar = cq
	as = fr
	N = cr
	O = cs
	P = ct
	at = cu
	goto e
ay:
	cq = 51
	cr = fn
	cs = fo
	ct = fp
	cu = fq
	goto N
bN:
	jN = m.G4
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	m.Env.PyErr_SetObject(m, jO, ds)
	a = m.M
	goto l
az:
	fl = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fl {
		goto aA
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fm
	if fm != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aA:
	S = 0
	T = bo
	U = 0
	V = d
	W = e
	X = f
	goto c
O:
	jA = m.G26
	if o == jA {
		goto aB
	}
	jB = m.G14
	if o == jB {
		goto aB
	}
	jC = m.G5
	if o != jC {
		goto bO
	}
aB:
	jD = m.G26
	e1 = base.B2i32(o == jD)
bP:
	e2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < e2 {
		goto aC
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = e3
	if e3 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aC:
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cp
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = base.B2i32(e1 != cp)
	bs = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bs == cp {
		goto P
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < e4 {
		goto P
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = e5
	if e5 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
P:
	e6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e6
	bt = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bt == e6 {
		goto Q
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < e7 {
		goto Q
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = e8
	if e8 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
Q:
	e9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e9
	bu = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bu == e9 {
		goto R
	}
	fa = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < fa {
		goto R
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = fb
	if fb != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
R:
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fc
	if s == fc {
		bw = am
		Q = an
		R = ao
		goto L
	}
	jE = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[30])))
	jF = *(*int32)(unsafe.Add(a, uint32(s)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(jF)+64))
	if fe != 0 {
		goto bQ
	}
	jG = m.Env.PyObject_Call(m, s, fd, int32(0))
	a = m.M
	ap = jG
aD:
	fg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fg {
		goto aE
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fh
	if fh != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aE:
	fi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fi
	if ap != 0 {
		goto bR
	}
	S = fi
	T = 49
	U = 0
	V = am
	W = an
	X = ao
	goto c
bS:
	eY = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eY
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	o = eY
	s = L
	am = d
	an = e
	ao = f
	goto O
bl:
	ju = *(*int32)(unsafe.Add(a, uint32(c)+28))
	al = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = al
	cl = *(*int32)(unsafe.Add(a, uint32(c)+36))
	jv = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cZ = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cZ
	cm = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cZ
	jw = *(*int32)(unsafe.Add(a, uint32(c)+52))
	co = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = cZ
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ju
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jv
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jw
	jx = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jx
	jy = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jy
	jz = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = jz
	if l2 == al {
		fn = cn
		fo = cl
		fp = cm
		fq = al
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l2
	eX = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < eX {
		o = l2
		s = co
		am = cn
		an = cl
		ao = cm
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = eX + 1
	o = l2
	s = co
	am = cn
	an = cl
	ao = cm
	goto O
bT:
	d7 = m.G1
	Fn4167(m, d7+52101, 47, d7+843)
	a = m.M
	Fn4304(m, l1, b+44, b+64, b+72)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(b)+64))
	d8 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < d8 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = d8 + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bn
	bo = 49
	iX = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[33])))
	v = Fn4162(m, iY)
	a = m.M
	if v == 0 {
		goto at
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	i0 = m.G32
	if iZ == i0 {
		goto bV
	}
	ed = b + 4
	bp = 0
	ee = -2147483648
	ai = v
bW:
	i1 = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i1
	*(*int32)(unsafe.Add(a, uint32(b))) = bp
	i2 = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w
	if w != 0 {
		goto bX
	}
	S = ai
	T = bo
	U = bp
	V = d
	W = e
	X = f
	goto c
S:
	d5 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < d5 {
		goto l
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = d6
	if d6 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	goto l
bY:
	iV = m.G4
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	m.Env.PyErr_SetObject(m, iW, dx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto S
bk:
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cY = 0
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = cY
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	iS = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cY
	iT = *(*int32)(unsafe.Add(a, uint32(c)+52))
	iU = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = cY
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = iS
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d4
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iU
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iT
	if l2 != 0 {
		a0 = d4
		bD = d0
		bE = d1
		bF = d2
		goto ap
	}
	a1 = d3
	a2 = d0
	a3 = d1
	a4 = d2
	a5 = 59
	goto h
bj:
	d = *(*int32)(unsafe.Add(a, uint32(c)+32))
	e = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(c)+36))
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = c7
	if l2 != 0 {
		goto bZ
	}
	af = 0
	Fn4151(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	Fn4151(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	Fn4151(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = af
	is = m.G64
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	iu = Fn4303(m, l1, it)
	a = m.M
	if iu != 0 {
		goto bT
	}
	ad = l1
	aD = c7
	aE = 47
	cN = d
	aF = e
	aG = f
	goto v
bi:
	if l2 == 0 {
		goto ae
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < c6 {
		bS = l2
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = c6 + 1
	bS = l2
	goto s
bh:
	ij = m.G5
	if l2 == ij {
		goto b0
	}
	b2 = 0
	c0 = 32
	if l2 == b2 {
		g = l1
		h = b2
		i = c0
		goto a
	}
	ik = m.G1
	il = m.G16
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	m.Env.PyErr_SetString(m, im, ik+38789)
	a = m.M
	g = l1
	h = b2
	i = c0
	goto a
b0:
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c1
	c2 = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[35])))
	b3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[36])))
	io = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, in, b3, io)
	a = m.M
	if aO == c1 {
		goto b1
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < c3 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = c3 + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aO
	E = aO
	goto af
b1:
	c4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c4 == 0 {
		goto aF
	}
	ip = m.G20
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ir = m.Env.PyErr_GivenExceptionMatches(m, c4, iq)
	a = m.M
	if ir != 0 {
		goto b3
	}
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c5
	g = l1
	h = c5
	i = 42
	goto a
aF:
	b4 = Fn4170(m, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b4
	if b4 != 0 {
		E = b4
		goto af
	}
	g = l1
	h = 0
	i = 42
	goto a
b3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aF
bZ:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c8
	c9 = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[35])))
	b5 = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[33])))
	iw = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, iv, b5, iw)
	a = m.M
	if aP == c8 {
		goto b4
	}
	da = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < da {
		r = aP
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = da + 1
	r = aP
aG:
	iA = *(*int32)(unsafe.Add(a, uint32(r)+4))
	iB = m.G32
	if iA == iB {
		goto b5
	}
	dh = b + 4
	ag = r
	di = -2147483648
	dj = 0
b6:
	iC = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iC
	*(*int32)(unsafe.Add(a, uint32(b))) = dj
	iD = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aQ
	if aQ == 0 {
		az = ag
		aA = d
		aB = e
		aC = f
		goto d
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dk {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dk + 1
b7:
	iE = m.Env.PyObject_Vectorcall(m, ag, dh, di, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = iE
	bg = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bg == 0 {
		goto T
	}
	dl = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < dl {
		goto T
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = dm
	if dm != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	dn = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < dn {
		goto aH
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = do
	if do != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	dp = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dp {
		goto aI
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dq
	if dq != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aI:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t != 0 {
		goto b8
	}
	az = 0
	aA = d
	aB = e
	aC = f
	goto d
b4:
	db = m.Env.PyErr_Occurred(m)
	a = m.M
	if db == 0 {
		goto b9
	}
	ix = m.G20
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	iz = m.Env.PyErr_GivenExceptionMatches(m, db, iy)
	a = m.M
	if iz == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b9:
	dc = Fn4170(m, b5)
	a = m.M
	if dc == 0 {
		goto y
	}
	r = dc
	goto aG
b5:
	bf = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bf
	b6 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < dd {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = dd + 1
ca:
	de = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < de {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = de + 1
cb:
	df = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < df {
		goto aJ
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dg
	if dg != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aJ:
	dh = b
	ag = b6
	di = 1
	dj = bf
	goto b6
b8:
	iF = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[32])))
	H = m.Env.X_PyType_Lookup(m, dr, ds)
	a = m.M
	if H == 0 {
		goto bN
	}
	iG = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(iG)+136))
	if dt != 0 {
		goto cc
	}
	du = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < du {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = du + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	bh = H
ce:
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dv
	iH = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[28])))
	I = m.Env.X_PyType_Lookup(m, dw, dx)
	a = m.M
	if I == dv {
		goto bY
	}
	dy = *(*int32)(unsafe.Add(a, uint32(I)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+136))
	if dz != 0 {
		goto cf
	}
	dA = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dA {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = dA + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	J = I
	dB = dy
ch:
	iJ = m.G32
	if dB == iJ {
		goto ci
	}
	aR = J
	ah = 0
	dG = b + 4
	dH = -2147483648
cj:
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dI
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	bl = Fn4163(m, aR, dG, dH)
	a = m.M
	if ah == dI {
		goto U
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dJ {
		goto U
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dK
	if dK != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	dL = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dL {
		goto aK
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = dM
	if dM != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aK:
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dN
	if bl == dN {
		goto S
	}
	dO = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < dO {
		goto aL
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = dP
	if dP != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aL:
	dQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dQ {
		goto aM
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dR
	if dR != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	iK = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	b9 = iK
ck:
	u = *(*int32)(unsafe.Add(a, uint32(b9)))
	if u == 0 {
		goto cl
	}
	iL = m.G5
	if u != iL {
		goto cm
	}
cl:
	dS = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	if dS != 0 {
		b9 = dS
		goto ck
	}
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aS
	ca = aS
	dV = aS
	cb = aS
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cb
	dW = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[35])))
	cc = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[37])))
	iO = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	aT = m.Env.X_PyDict_GetItem_KnownHash(m, iN, cc, iO)
	a = m.M
	if aT == 0 {
		goto co
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dX {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = dX + 1
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aT
	B = aT
	goto aq
cc:
	b8 = m.T0[dt].(func(*base.Module, int32, int32, int32) int32)(m, H, t, dr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b8
	if b8 == 0 {
		goto y
	}
	bh = b8
	goto ce
cf:
	bi = m.T0[dz].(func(*base.Module, int32, int32, int32) int32)(m, I, t, dw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bi
	if bi == 0 {
		goto S
	}
	iI = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	J = bi
	dB = iI
	goto ch
ci:
	bj = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(J)+8))
	dC = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < dC {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = dC + 1
cq:
	dD = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < dD {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = dD + 1
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bk
	dE = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dE {
		goto aN
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dF
	if dF != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aN:
	aR = bk
	ah = bj
	dG = b
	dH = 1
	goto cj
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	dT = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dT {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = dT + 1
cs:
	bm = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bm
	dU = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < dU {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = dU + 1
ct:
	iM = m.Env.PyException_GetTraceback(m, u)
	a = m.M
	ca = bm
	dV = u
	cb = iM
	goto cn
co:
	dY = m.Env.PyErr_Occurred(m)
	a = m.M
	if dY == 0 {
		goto aO
	}
	iP = m.G20
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	iR = m.Env.PyErr_GivenExceptionMatches(m, dY, iQ)
	a = m.M
	if iR != 0 {
		goto cu
	}
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dZ
	a1 = dZ
	a2 = d
	a3 = e
	a4 = f
	a5 = 59
	goto h
aO:
	cd = Fn4170(m, cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cd
	if cd != 0 {
		B = cd
		goto aq
	}
	a1 = 0
	a2 = d
	a3 = e
	a4 = f
	a5 = 59
	goto h
cu:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aO
bV:
	ce = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(v)+12))
	d9 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < d9 {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = d9 + 1
cv:
	ea = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < ea {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = ea + 1
cw:
	eb = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eb {
		goto aP
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ec
	if ec != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aP:
	ed = b
	bp = cf
	ee = 1
	ai = ce
	goto bW
bX:
	ef = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ef {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ef + 1
cx:
	K = m.Env.PyObject_Vectorcall(m, ai, ed, ee, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	Fn4151(m, bp)
	a = m.M
	eg = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eg {
		goto aQ
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eh
	if eh != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aQ:
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ej {
		goto aR
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ek
	if ek != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aR:
	el = 0
	if K == el {
		S = ei
		T = bo
		U = el
		V = d
		W = e
		X = f
		goto c
	}
	i3 = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[32])))
	L = Fn4305(m, K, i4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	if L == 0 {
		goto at
	}
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cg
	i5 = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[28])))
	x = Fn4305(m, K, i6)
	a = m.M
	if x == cg {
		goto az
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	i8 = m.G32
	if i7 == i8 {
		goto cy
	}
	cj = cg
	aU = x
	eq = b + 4
	er = -2147483648
cz:
	es = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = es
	*(*int32)(unsafe.Add(a, uint32(b))) = cj
	bq = Fn4163(m, aU, eq, er)
	a = m.M
	Fn4151(m, cj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = es
	et = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < et {
		goto aS
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eu
	if eu != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aS:
	if bq == 0 {
		goto az
	}
	ev = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ev {
		goto aT
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = ew
	if ew != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
aT:
	ex = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ex {
		goto aU
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ey
	if ey != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	Fn4306(m, l1, b+48, b+52, b+56)
	a = m.M
	aV = 51
	i9 = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[37])))
	y = Fn4162(m, ja)
	a = m.M
	if y != 0 {
		goto cA
	}
	cq = aV
	cr = d
	cs = e
	ct = f
	cu = 0
	goto N
cy:
	ch = *(*int32)(unsafe.Add(a, uint32(x)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(x)+12))
	em = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < em {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = em + 1
cB:
	en = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < en {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = en + 1
cC:
	eo = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eo {
		goto aV
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ep
	if ep != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aV:
	cj = ci
	aU = ch
	eq = b
	er = 1
	goto cz
cA:
	jb = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[31])))
	jc = *(*int32)(unsafe.Add(a, uint32(y)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(jc)+72))
	if eA == 0 {
		goto cD
	}
	jd = m.T0[eA].(func(*base.Module, int32, int32) int32)(m, y, ez)
	a = m.M
	l = jd
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	if l != 0 {
		goto cF
	}
	eB = 0
	aq = eB
	ar = aV
	as = y
	N = d
	O = e
	P = f
	at = eB
	goto e
cD:
	je = m.Env.PyObject_GetAttr(m, y, ez)
	a = m.M
	l = je
	goto cE
cF:
	eC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eC {
		goto aW
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eD
	if eD != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aW:
	eE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eE {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = eE + 1
cG:
	jf = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[32])))
	ck = *(*int32)(unsafe.Add(a, uint32(c)+8))
	jg = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(jg)+72))
	if eG == 0 {
		goto cH
	}
	jh = m.T0[eG].(func(*base.Module, int32, int32) int32)(m, ck, eF)
	a = m.M
	z = jh
cI:
	if z != 0 {
		goto cJ
	}
	eH = 0
	aq = l
	ar = 52
	as = eH
	N = d
	O = e
	P = f
	at = eH
	goto e
cH:
	ji = m.Env.PyObject_GetAttr(m, ck, eF)
	a = m.M
	z = ji
	goto cI
cJ:
	jj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aj = Fn4307(m, jj)
	a = m.M
	if aj == 0 {
		aq = l
		ar = 52
		as = z
		N = d
		O = e
		P = f
		at = 0
		goto e
	}
	eI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eI
	jk = *(*int32)(unsafe.Add(a, uint32(eI)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jk
	jl = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A
	jm = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = jm
	if A == 0 {
		aq = l
		ar = aV
		as = z
		N = d
		O = e
		P = f
		at = aj
		goto e
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eJ {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = eJ + 1
cK:
	jn = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[39])))
	ak = m.Env.PyObject_VectorcallMethod(m, jo, b, int32(-2147483643), A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak
	Fn4151(m, l)
	a = m.M
	eK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eK {
		goto aX
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eL
	if eL != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aX:
	eM = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eM {
		goto aY
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eN
	if eN != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aY:
	eO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eO {
		goto aZ
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eP
	if eP != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aZ:
	eQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eR {
		goto a0
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eS
	if eS != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
a0:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = br
	if ak == br {
		aq = br
		ar = aV
		as = br
		N = d
		O = e
		P = f
		at = eQ
		goto e
	}
	eT = Fn4308(m, l0, ak, b+76)
	a = m.M
	eU = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eU {
		goto a1
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eV
	if eV != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
a1:
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eW
	if eT == 1 {
		goto cL
	}
	if eT == 0 {
		goto bS
	}
	cq = aV
	cr = d
	cs = e
	ct = f
	cu = eW
	goto N
cL:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bn
	jp = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = jp
	jq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = jq
	jr = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = jr
	js = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = js
	jt = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = jt
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	be = b
	goto i
bO:
	eZ = 0
	e0 = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if e0 < eZ {
		fn = am
		fo = an
		fp = ao
		fq = eZ
		goto ay
	}
	e1 = e0
	goto bP
bQ:
	jH = m.G1
	jI = m.Env.Py_EnterRecursiveCall(m, jH+14034)
	a = m.M
	if jI != 0 {
		goto a2
	}
	ff = m.T0[fe].(func(*base.Module, int32, int32, int32) int32)(m, s, fd, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ff != 0 {
		ap = ff
		goto aD
	}
	jJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if jJ != 0 {
		goto a2
	}
	jK = m.G1
	jL = m.G24
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	m.Env.PyErr_SetString(m, jM, jK+52899)
	a = m.M
a2:
	ap = 0
	goto aD
bR:
	fj = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fj {
		goto a3
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fk
	if fk != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	bw = am
	Q = an
	R = ao
	goto L
bM:
	Fn4151(m, cv)
	a = m.M
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cA
	Fn4151(m, cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cA
	Fn4151(m, cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cA
	j1 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	j3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn4309(m, l1, j1, j2, j3)
	a = m.M
	bw = N
	Q = O
	R = P
	goto L
bK:
	jW = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	cy = jW
	goto bL
bJ:
	cB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fA = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < fA {
		goto a4
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = fB
	if fB != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
a4:
	fC = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = fC
	bx = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bx == fC {
		goto V
	}
	fD = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < fD {
		goto V
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = fE
	if fE != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
V:
	fF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fF
	by = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if by == fF {
		goto W
	}
	fG = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < fG {
		goto W
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = fH
	if fH != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
W:
	fI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fI
	bz = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bz == fI {
		goto X
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < fJ {
		goto X
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = fK
	if fK != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
X:
	fL = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bA = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = bw
	fM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fM
	if bA == fM {
		goto Y
	}
	fN = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < fN {
		goto Y
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = fO
	if fO != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
Y:
	if Q == 0 {
		goto Z
	}
	fP = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fP {
		goto Z
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fQ
	if fQ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
Z:
	if R == 0 {
		goto b
	}
	fR = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fR {
		goto b
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fS
	if fS == 0 {
		g1 = R
		goto ah
	}
	goto b
bD:
	kl = m.Env.PyObject_GetAttr(m, B, fX)
	a = m.M
	k = kl
	goto bE
bG:
	kp = m.Env.PyObject_GetAttr(m, cD, f2)
	a = m.M
	C = kp
	goto bH
bI:
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	kq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = kq
	kr = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D
	if D == 0 {
		ab = k
		ac = C
		a6 = d
		a7 = e
		a8 = f
		bI = bB
		goto k
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < f4 {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = f4 + 1
cM:
	ks = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[39])))
	au = m.Env.PyObject_VectorcallMethod(m, kt, b, int32(-2147483643), D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = au
	f5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < f5 {
		goto a5
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = f6
	if f6 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
a5:
	f7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < f7 {
		goto a6
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = f8
	if f8 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	f9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < f9 {
		goto a7
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ga
	if ga != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	gb = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gb {
		goto a8
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gc
	if gc != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
a8:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bC
	if au == bC {
		ab = bC
		ac = bC
		a6 = d
		a7 = e
		a8 = f
		bI = bB
		goto k
	}
	gd = Fn4308(m, l0, au, b+76)
	a = m.M
	ge = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ge {
		goto a9
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gf
	if gf != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
a9:
	gg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gg
	if gd == 1 {
		goto bC
	}
	if gd != 0 {
		a1 = gg
		a2 = d
		a3 = e
		a4 = f
		a5 = bB
		goto h
	}
	cF = *(*int32)(unsafe.Add(a, uint32(b)+76))
	gh = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < gh {
		goto ba
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = gi
	if gi != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	a0 = ca
	bD = d
	bE = e
	bF = f
	goto ap
bA:
	Fn4151(m, cH)
	a = m.M
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cM
	Fn4151(m, cI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cM
	Fn4151(m, cJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cM
	kN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	kO = *(*int32)(unsafe.Add(a, uint32(b)+52))
	kP = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn4309(m, l1, kN, kO, kP)
	a = m.M
	aw = a6
	ax = a7
	ay = a8
	goto z
by:
	kI = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	cK = kI
	goto bz
bv:
	bN = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(E)+8))
	hb = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < hb {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = hb + 1
cN:
	hc = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hc {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = hc + 1
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bO
	hd = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hd {
		goto bb
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = he
	if he != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bb:
	hf = b
	aH = bN
	a9 = bO
	hg = 2
	goto bw
bx:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cO
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cP
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cP
	hm = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[35])))
	cQ = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[40])))
	kW = *(*int32)(unsafe.Add(a, uint32(cQ)+12))
	ba = m.Env.X_PyDict_GetItem_KnownHash(m, kV, cQ, kW)
	a = m.M
	if ba == cP {
		goto cP
	}
	hn = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < hn {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = hn + 1
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	F = ba
	goto ad
cP:
	ho = m.Env.PyErr_Occurred(m)
	a = m.M
	if ho == 0 {
		goto bc
	}
	kX = m.G20
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	kZ = m.Env.PyErr_GivenExceptionMatches(m, ho, kY)
	a = m.M
	if kZ != 0 {
		goto cR
	}
	hp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hp
	g = l1
	h = hp
	i = 45
	goto a
bc:
	cR = Fn4170(m, cQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cR
	if cR != 0 {
		F = cR
		goto ad
	}
	goto ae
cR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bc
bs:
	k3 = m.Env.PyObject_GetAttr(m, cS, hq)
	a = m.M
	aI = k3
	goto bt
bu:
	k4 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	k5 = m.G32
	if k4 == k5 {
		goto cS
	}
	aJ = 0
	bb = F
	hx = b + 4
	hy = -2147483647
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ
	aK = Fn4163(m, bb, hx, hy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aK
	if aJ == 0 {
		goto aa
	}
	hz = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < hz {
		goto aa
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = hA
	if hA != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	hB = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < hB {
		goto bd
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = hC
	if hC != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bd:
	hD = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < hD {
		goto be
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = hE
	if hE != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
be:
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cT
	if aK == cT {
		g = l1
		h = cT
		i = hs
		goto a
	}
	hF = Fn4308(m, l0, aK, b+76)
	a = m.M
	hG = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < hG {
		goto bf
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = hH
	if hH != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bf:
	hI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hI
	if hF == 1 {
		goto cU
	}
	if hF == 0 {
		goto cV
	}
	bc = l1
	G = hI
	bd = 45
	goto g
cS:
	bP = *(*int32)(unsafe.Add(a, uint32(F)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(F)+8))
	ht = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < ht {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = ht + 1
cW:
	hu = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < hu {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = hu + 1
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bQ
	hv = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hv {
		goto bg
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hw
	if hw != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bg:
	aJ = bP
	bb = bQ
	hx = b
	hy = 2
	goto cT
cV:
	k6 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	bS = k6
	goto s
cU:
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bR == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	hJ = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < hJ {
		goto ab
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = hK
	if hK != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	be = b
	goto i
bo:
	hM = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hM {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = hM + 1
cY:
	cW = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	hN = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < hN {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = hN + 1
cZ:
	k9 = m.Env.PyException_GetTraceback(m, ae)
	a = m.M
	la = *(*int32)(unsafe.Add(a, uint32(c)+24))
	hO = k9
	bT = la
	hP = cW
	hQ = ae
	goto bp
br:
	ld = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[41])))
	hY = m.Env.X_PyObject_GC_New(m, le)
	a = m.M
	if hY != 0 {
		b1 = hY
		goto ac
	}
	cX = 0
	hZ = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < hZ {
		aM = b
		aN = cX
		goto f
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = h0
	if h0 != 0 {
		aM = b
		aN = cX
		goto f
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	aM = b
	aN = cX
	goto f
}
func Fn10128(m *base.Module, l0 int32, l1 int32) int32 {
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
	dD = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[42])))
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
	Fn9992(m, ki+49693, ae, ki+1036)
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
	pv = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[43])))
	ac = Fn9973(m, pv)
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
	px = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[44])))
	t = Fn9973(m, px)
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
	pL = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pL
	pM = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = pM
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aE
	pN = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	jQ = pN + 32
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = jQ
	jR = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	jS = jR<<25>>31 + int32(uint32(jR)>>2)&7
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = jS
	bV = Fn10096(m, b+64, 3, jQ, jS)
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
	a1 = Fn9976(m, aF, cq, cr, jZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a1
	Fn9959(m, bW)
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
	Fn10029(m, a1, a2, a2, a2)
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
	pt = Fn10020(m, jD, ps)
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
	kT = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[47])))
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
	lb = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[48])))
	cO = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[49])))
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
	eB = Fn10129(m, d, bs)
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
	lg = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[48])))
	cR = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[50])))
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
	iY = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[51])))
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
	aC = Fn9976(m, bQ, i5, i4, i6)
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
	jd = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[52])))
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
	pf = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[53])))
	jg = Fn10122(m, aD, pf)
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
	pg = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = pg
	cn = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[55])))
	ds = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	ph = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[56])))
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
	dK = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[57])))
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
	kL = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[48])))
	cx = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[44])))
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
	aH = Fn9976(m, kQ, b+68, -2147483647, bl)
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
	cy = Fn9995(m, cx)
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
	pm = Fn9996(m)
	a = m.M
	if pm != 0 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dw
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dv
	pn = m.G1
	po = m.G34
	pp = *(*int32)(unsafe.Add(a, uint32(po)))
	pq = m.Env.PyErr_Format(m, pp, pn+55209, b+48)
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
	dv = k5 + 29040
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
	k1 = m.Env.PyErr_Format(m, k0, kY+106128, b+16)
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
	ec = 29040
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eb + ec
	k2 = m.G34
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	k4 = m.Env.PyErr_Format(m, k3, eb+55209, b+32)
	a = m.M
	bS = cK
	goto i
ca:
	ec = 106664
	goto cb
b5:
	el = m.T0[b2].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = el
	k7 = m.G1
	if el == 0 {
		dv = k7 + 106664
		dw = 1
		goto M
	}
	em = m.T0[b2].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = em
	k8 = m.G1
	if em == 0 {
		dv = k8 + 29040
		dw = 2
		goto M
	}
	en = 0
	k9 = m.T0[b2].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	la = Fn10091(m, k9, 3)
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
	eM = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[58])))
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
	eR = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[59])))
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
	lu = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[60])))
	ao = m.Env.PyObject_VectorcallMethod(m, lu, b+64, int32(-2147483647), bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ao
	Fn9959(m, e)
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
	eX = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[61])))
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
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[62])))
	e5 = Fn10130(m, c, lA)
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
	lC = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[63])))
	e7 = Fn10130(m, ap, lC)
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
	lE = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lE
	b5 = 0
	lF = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[65])))
	J = m.Env.PyObject_VectorcallMethod(m, lF, b+64, int32(-2147483646), b5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = J
	Fn9959(m, cV)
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
	fr = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[66])))
	fs = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[67])))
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
	cQ = Fn9995(m, cO)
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
	cT = Fn9995(m, cR)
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
	fW = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[42])))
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
	f0 = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[68])))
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
	f5 = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[52])))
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
	mi = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[53])))
	f9 = Fn10122(m, as, mi)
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
	gd = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[42])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = gf + 21148
	mo = m.G4
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	mq = m.Env.PyErr_Format(m, mp, gf+106304, b)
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
	lV = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[69])))
	O = Fn9973(m, lV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = O
	bz = 372
	if O == 0 {
		bB = b4
		bC = bz
		goto j
	}
	lW = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[51])))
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
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[70])))
	fh = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[67])))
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
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[71])))
	V = Fn9973(m, lR)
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
	aO = Fn9976(m, aq, b7, b6, fB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aO
	Fn9959(m, by)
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
	Fn10029(m, aO, aP, aP, aP)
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
	W = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[72])))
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
	Fn9959(m, b9)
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
	gE = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[42])))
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
	ms = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[73])))
	Y = Fn9974(m, X, ms, b+84, b+104)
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
	Fn9959(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Y
	gi = 377
	gj = *(*int32)(unsafe.Add(a, uint32(b)+84))
	gk = *(*int32)(unsafe.Add(a, uint32(b)+104))
	mt = Fn9975(m, Y, gj, b+108, b+112, b+116, gk)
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
	Fn9959(m, bD)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn9959(m, bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bD
	mu = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[74])))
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
	mw = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mw
	mx = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bE
	gm = b + 64 | 4
	bF = Fn9976(m, mx, gm, -2147483645, cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bF
	Fn9959(m, cc)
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
	my = Fn9975(m, Y, gj, b+108, b+112, b+116, gk)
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
	Fn9959(m, bJ)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn9959(m, bI)
	a = m.M
	da = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = da
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = da
	mz = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[74])))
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
	mB = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mB
	mC = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bK
	bL = Fn9976(m, mC, gm, -2147483645, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bL
	Fn9959(m, ce)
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
	mH = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mH
	db = 0
	mI = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[77])))
	i = m.Env.PyObject_VectorcallMethod(m, mI, b+64, int32(-2147483646), db)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = i
	Fn9959(m, L)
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
	mO = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[78])))
	aS = m.Env.PyObject_VectorcallMethod(m, mO, b+64, int32(-2147483647), bM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aS
	Fn9959(m, i)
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
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[79])))
	gS = Fn10130(m, aS, mQ)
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
	gW = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[79])))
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
	na = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[80])))
	aw = m.Env.PyObject_VectorcallMethod(m, na, b+64, int32(-2147483647), bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aw
	Fn9959(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bN
	g9 = 389
	if aw == bN {
		E = bN
		F = g9
		goto d
	}
	nb = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[81])))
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
	hh = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[82])))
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
	g4 = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[79])))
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
	g0 = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[83])))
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
	hk = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[42])))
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
	np = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = np
	dd = 0
	nq = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[77])))
	h = m.Env.PyObject_VectorcallMethod(m, nq, b+64, int32(-2147483646), dd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h
	Fn9959(m, N)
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
	hv = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[79])))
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
	Fn9987(m, bO, b+100, b+96, b+92)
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
	hI = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[82])))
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
	hN = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[82])))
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
	nU = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[53])))
	hQ = Fn10124(m, ay, nU)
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
	hU = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[82])))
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
	Fn9991(m, bO, od, oe, of)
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
	on = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[85])))
	aT = Fn9973(m, on)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aT
	cf = 407
	if aT == 0 {
		cg = cf
		goto m
	}
	h3 = 0
	h4 = Fn10106(m, d, aT)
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
	op = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[86])))
	aU = Fn9973(m, op)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aU
	if aU == 0 {
		j = h7
		k = cf
		goto b
	}
	h8 = 0
	h9 = Fn10106(m, d, aU)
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
	or = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[87])))
	id = Fn10131(m, or, d)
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
	ot = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[88])))
	ig = Fn10124(m, d, ot)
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
	Fn9959(m, og)
	a = m.M
	h2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h2
	oh = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn9959(m, oh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h2
	oi = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn9959(m, oi)
	a = m.M
	oj = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ok = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ol = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn9991(m, bO, oj, ok, ol)
	a = m.M
	goto R
a5:
	az = 0
	Fn9959(m, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = az
	Fn9959(m, az)
	a = m.M
	Fn9959(m, hX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = az
	n4 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn9959(m, n4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = az
	n5 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn9959(m, n5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = az
	Fn9959(m, az)
	a = m.M
	n6 = m.G34
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	hY = Fn9990(m, bO, n7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hY
	if hY != 0 {
		goto dA
	}
	bP = 397
	goto n
a2:
	nF = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[82])))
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
	Fn9959(m, n1)
	a = m.M
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = df
	n2 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn9959(m, n2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = df
	n3 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn9959(m, n3)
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
	Fn9992(m, dg+49693, 397, dg+1036)
	a = m.M
	Fn10094(m, bO, b+120, b+116, b+124)
	a = m.M
	hZ = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[82])))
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
	iw = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[81])))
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
	iE = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[79])))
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
	iM = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[82])))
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
	ir = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[53])))
	is = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[82])))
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
	ii = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[89])))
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
	oz = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[90])))
	im = Fn10130(m, aA, oz)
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
	iQ = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[81])))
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
	pI = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[91])))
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
func Fn12398(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var bV, kt, b, dZ, n, ku, d0, kv, d1, kw, kx, o, d2, ky, kz, d3 int32
	var cD, kA, d4, d5, kB, kC, kD, kE, kF, kG, kH, kI, d6, d7, kJ, l int32
	var ab, cE, bW, kK, kL, kM, d8, aw, i, j, f, S, q, ac, ad, am int32
	var d9, kN, kO, aU, bn, ea, eb, cF, cG, ec, ed, bX, bY, an, ax, e int32
	var ee, ef, eg, eh, ei, ej, ek, kP, kQ, kR, ae, kS, el, kT, kU, bZ int32
	var cH, em, en, eo, ep, cI, bo, eq, er, kV, kW, aV, es, et, cJ, kX int32
	var eu, ev, ew, kY, ex, ey, kZ, k0, c, ez, eA, eB, eC, eD, eE, eF int32
	var k1, k2, F, eG, eH, I, ao, eI, k3, k4, eJ, eK, bp, eL, k5, eM int32
	var cK, eN, eO, bq, k6, k7, k8, k9, cL, eP, eQ, la, lb, lc, br, eR int32
	var cM, eS, cN, eT, eU, bs, bt, eV, J, eW, eX, cO, ld, cP, aW, bu int32
	var eY, eZ, e0, cQ, le, e1, e2, lf, lg, lh, e3, li, lj, e4, e5, e6 int32
	var e7, e8, e9, fa, fb, fc, d, k, bv, fd, fe, ff, fg, fh, fi, lk int32
	var ll, lm, ln, fj, fk, fl, fm, b0, fn, lo, lp, lq, fo, lr, ls, lt int32
	var lu, bw, cR, fp, fq, lv, fr, lw, lx, ly, lz, lA, fs, lB, ft, lC int32
	var bx, fu, lD, fv, lE, fw, lF, lG, lH, by, cS, fx, fy, lI, fz, lJ int32
	var lK, lL, lM, lN, fA, lO, fB, lP, bz, fC, lQ, fD, lR, lS, lT, b1 int32
	var lU, cT, ay, lV, fE, cU, fF, cV, fG, lW, aX, aY, aZ, fH, fI, fJ int32
	var fK, lX, lY, lZ, l5, g, bA, l6, l7, l8, l9, ma, fL, fM, fN, fO int32
	var fP, fQ, fR, fS, fT, mb, fU, mc, md, me, mf, bB, cW, fV, fW, mg int32
	var cX, bC, mh, ap, mi, mj, cY, cZ, fX, fY, fZ, f0, bD, c0, f1, f2 int32
	var mk, ml, bE, f3, f4, mm, f5, f6, a0, f7, mn, mo, mp, mq, mr, f8 int32
	var ms, f9, mt, bF, ga, mu, gb, az, mv, c1, aA, mw, gc, c2, gd, c3 int32
	var ge, mx, af, ag, ah, gf, gg, gh, gi, my, mz, mA, mB, aq, ai, mC int32
	var mD, mE, mF, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, mG, mH, a1 int32
	var c4, gu, c5, b2, gv, c6, mI, mJ, a2, gw, gx, mK, mL, gy, mM, mN int32
	var mO, mP, mQ, mR, ar, mS, mT, c7, c8, gz, gA, gB, gC, bG, c9, gD int32
	var gE, bH, gF, gG, b3, gH, gI, b4, gJ, gK, mU, mV, mW, mX, mY, mZ int32
	var m0, m1, gL, gM, m2, aB, bI, gN, gO, gP, gQ, gR, m3, da, m4, bJ int32
	var gS, gT, m5, m6, m7, gU, db, as, m8, m9, b5, b6, gV, gW, gX, gY int32
	var bK, gZ, g0, a3, r, g1, g2, g3, g4, dc, g5, g6, g7, na, nb, a4 int32
	var dd, g8, g9, ha, nc, nd, ne, nf, ng, nh, ni, nj, hb, hc, nk, aC int32
	var h, hd, he, de, df, nl, nm, hf, aD, nn, no, hg, hh, np, nq, a5 int32
	var dg, hi, hj, hk, nr, ns, nt, nu, nv, nw, nx, ny, hl, hm, nz, aE int32
	var bL, hn, dh, nA, nB, bM, nC, T, ho, hp, hq, hr, nD, bN, nE, nF int32
	var nG, nH, nI, nJ, nK, hs, di, nL, nM, nN, aj, nO, nP, nQ, nR, nS int32
	var dj, ht, hu, nT, bO, hv, hw, hx, hy, hz, nU, dk, nV, bP, hA, hB int32
	var nW, nX, nY, hC, dl, aF, hD, nZ, n0, a6, dm, hE, hF, hG, n1, n2 int32
	var n3, n4, n5, n6, n7, n8, hH, hI, n9, a7, a8, oa, ob, oc, od, a9 int32
	var ba, hJ, hK, dn, do, hL, hM, aG, b7, at, b8, G, hN, hO, hP, hQ int32
	var hR, hS, dp, hT, hU, dq, hV, oe, of, hW, au, og, oh, hX, hY, oi int32
	var oj, hZ, dr, ok, h0, h1, ol, om, on, oo, op, oq, or, os, h2, h3 int32
	var ot, s, bQ, ou, ov, ow, h4, ds, dt, h5, h6, h7, h8, h9, bR, ox int32
	var oy, oz, oA, oB, oC, oD, bb, oE, ia, du, ib, ic, oF, oG, id, dv int32
	var oH, ie, ig, oI, oJ, oK, oL, oM, oN, oO, oP, ih, ii, oQ, av, H int32
	var dw, ij, ik, dx, il, im, in, oR, oS, bc, dy, io, ip, iq, oT, oU int32
	var oV, oW, oX, oY, oZ, o0, ir, is, o1, aH, b9, it, iu, iv, iw, ix int32
	var o2, o3, bd, dz, iy, iz, iA, o4, o5, o6, o7, o8, o9, pa, pb, iB int32
	var iC, pc, aI, iD, iE, iF, be, bf, iG, iH, iI, dA, iJ, iK, U, bg int32
	var bh, pd, pe, iL, pf, pg, ph, ca, pi, bS, iM, iN, iO, iP, iQ, iR int32
	var iS, iT, iU, dB, dC, dD, dE, dF, bi, bj, V, bk, dG, iV, cb, iW int32
	var pj, bT, dH, dI, dJ, iX, iY, iZ, pk, cc, i0, cd, pl, pm, ak, i1 int32
	var i2, pn, po, i3, pp, pq, pr, ps, dK, pt, pu, al, ce, pv, pw, bl int32
	var px, py, cf, dL, i4, i5, i6, i7, dM, i8, bU, i9, bm, ja, jb, jc int32
	var jd, je, jf, jg, jh, ji, cg, jj, jk, dN, jl, jm, jn, jo, jp, jq int32
	var pz, dO, dP, dQ, dR, dS, dT, ch, pA, ci, cj, pB, pC, dU, jr, ck int32
	var js, jt, dV, dW, K, L, N, O, P, Q, R, ju, jv, W, X, Y int32
	var Z, jw, jx, jy, jz, jA, jB, aa, t, p, u, E, v, w, x, y int32
	var z, A, B, C, D, cl, jC, jD, cm, jE, jF, jG, jH, cn, jI, jJ int32
	var jK, dX, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, jL int32
	var jM, aJ, cB, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, cC, jN, jO int32
	var jP, jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3, j4 int32
	var j5, j6, j7, j8 int32
	var pD, pE, j9, ka, pF, pG, kb, kc, pH, pI, kd, ke, pJ, pK, kf, kg int64
	var pL, pM, kh, ki, pN, pO, kj, kk, pP, pQ, kl, km, dY, pR, pS, kn int64
	var ko, pT, pU, kp, kq, pV, pW, kr, ks int64
	var pX, pY, pZ, p0, p1, p2, p3, p4, p5 float64
	_, _, _, _, _, _ = k9, lc, lh, mP, nK, ps
	bV = 0
	kt = m.G0
	b = kt - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bV
	dZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < dZ {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = dZ + 1
bA:
	n = m.Env.PyList_New(m, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = n
	if n != 0 {
		goto bB
	}
	jB = 80
bC:
	aa = 0
	t = l1
	p = bV
	u = aa
	E = jB
	v = aa
	w = aa
	x = aa
	y = aa
	z = aa
	A = aa
	B = aa
	C = aa
	D = aa
a:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if cl == 0 {
		goto z
	}
	jC = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < jC {
		goto z
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = jD
	if jD != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
z:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if cm == 0 {
		goto A
	}
	jE = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < jE {
		goto A
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = jF
	if jF != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
A:
	if p == 0 {
		goto B
	}
	jG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < jG {
		goto B
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = jH
	if jH != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
B:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cn == 0 {
		goto C
	}
	jI = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < jI {
		goto C
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = jJ
	if jJ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
C:
	jK = m.G1
	Fn12309(m, jK+57706, E, jK+2383)
	a = m.M
	dX = 0
	if n == dX {
		aJ = t
		cB = b
		aK = u
		aL = v
		aM = w
		aN = x
		aO = y
		aP = z
		aQ = A
		aR = B
		aS = C
		aT = D
		cC = dX
		goto D
	}
	co = t
	cp = b
	cq = u
	cr = v
	cs = w
	ct = x
	cu = y
	cv = z
	cw = A
	cx = B
	cy = C
	cz = D
	cA = dX
bD:
	jL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < jL {
		aJ = co
		cB = cp
		aK = cq
		aL = cr
		aM = cs
		aN = ct
		aO = cu
		aP = cv
		aQ = cw
		aR = cx
		aS = cy
		aT = cz
		cC = cA
		goto D
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = jM
	if jM != 0 {
		aJ = co
		cB = cp
		aK = cq
		aL = cr
		aM = cs
		aN = ct
		aO = cu
		aP = cv
		aQ = cw
		aR = cx
		aS = cy
		aT = cz
		cC = cA
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	aJ = co
	cB = cp
	aK = cq
	aL = cr
	aM = cs
	aN = ct
	aO = cu
	aP = cv
	aQ = cw
	aR = cx
	aS = cy
	aT = cz
	cC = cA
D:
	if aM == 0 {
		goto E
	}
	jN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < jN {
		goto E
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = jO
	if jO != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
E:
	if aO == 0 {
		goto F
	}
	jP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < jP {
		goto F
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = jQ
	if jQ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
F:
	if aK == 0 {
		goto G
	}
	jR = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < jR {
		goto G
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = jS
	if jS != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
G:
	if aN == 0 {
		goto H
	}
	jT = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < jT {
		goto H
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = jU
	if jU != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
H:
	if aL == 0 {
		goto I
	}
	jV = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < jV {
		goto I
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = jW
	if jW != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
I:
	if aT == 0 {
		goto J
	}
	jX = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < jX {
		goto J
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = jY
	if jY != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
J:
	if aS == 0 {
		goto K
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < jZ {
		goto K
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = j0
	if j0 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
K:
	if aR == 0 {
		goto L
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < j1 {
		goto L
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = j2
	if j2 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
L:
	if aQ == 0 {
		goto M
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < j3 {
		goto M
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = j4
	if j4 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
M:
	if aP == 0 {
		goto N
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < j5 {
		goto N
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = j6
	if j6 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
N:
	if aJ == 0 {
		goto O
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < j7 {
		goto O
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = j8
	if j8 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
O:
	m.G0 = cB + 128
	return cC
bB:
	ku = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[92])))
	kv = *(*int32)(unsafe.Add(a, uint32(n)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(kv)+72))
	if d1 == 0 {
		goto bE
	}
	kw = m.T0[d1].(func(*base.Module, int32, int32) int32)(m, n, d0)
	a = m.M
	o = kw
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = o
	if o != 0 {
		goto bG
	}
	jB = 81
	goto bC
bE:
	kx = m.Env.PyObject_GetAttr(m, n, d0)
	a = m.M
	o = kx
	goto bF
bG:
	d2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ky = m.G27
	kz = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[93])))
	if d2 != ky {
		goto bH
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cD&1 == 0 {
		goto bI
	}
	kA = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	l = kA
e:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l
	if l != 0 {
		goto bJ
	}
	ab = 0
	t = l1
	p = bV
	u = ab
	E = 82
	v = ab
	w = o
	x = ab
	y = ab
	z = ab
	A = ab
	B = ab
	C = ab
	D = ab
	goto a
bK:
	d6 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d4 != 0 {
		goto bL
	}
	d7 = d6
bM:
	kJ = m.Env.PyLong_FromLong(m, d7+-1)
	a = m.M
	l = kJ
	goto e
bH:
	kG = m.G25
	if d2 != kG {
		goto bN
	}
	pX = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	kH = m.Env.PyFloat_FromDouble(m, base.F64_add(pX, float64(-1)))
	a = m.M
	l = kH
	goto e
bI:
	d4 = cD & 2
	d5 = int32(uint32(cD) >> 3)
	if d5 == 1 {
		goto bK
	}
	if d5 != 2 {
		goto bO
	}
	pD = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	pE = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	j9 = pD<<30 | pE
	if d4 != 0 {
		goto bP
	}
	ka = j9
bQ:
	kB = m.Env.PyLong_FromLongLong(m, ka+-1)
	a = m.M
	l = kB
	goto e
bO:
	kC = m.G27
	kD = *(*int32)(unsafe.Add(a, uint32(kC)+48))
	kE = *(*int32)(unsafe.Add(a, uint32(kD)+4))
	kF = m.T0[kE].(func(*base.Module, int32, int32) int32)(m, l1, d3)
	a = m.M
	l = kF
	goto e
bP:
	ka = 0 - j9
	goto bQ
bN:
	kI = m.Env.PyNumber_Subtract(m, l1, d3)
	a = m.M
	l = kI
	goto e
bL:
	d7 = 0 - d6
	goto bM
bJ:
	cE = b + 100
	bW = b + 96 | 4
	kK = m.G5
	kL = m.G14
	kM = m.G26
	d8 = base.B2i32(l2 == kM)
	aw = 0
	i = aw
	j = aw
	f = aw
	S = l1
	q = aw
	ac = aw
	ad = aw
	am = aw
P:
	d9 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < d9 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = d9 + 1
bR:
	kN = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	kO = m.G32
	if kN == kO {
		goto bS
	}
	bX = cE
	bY = -2147483646
	an = 0
	ax = l4
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = an
	e = Fn12321(m, ax, bX, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e
	if an == 0 {
		goto R
	}
	ee = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ee {
		goto R
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ef
	if ef != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	eg = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eg {
		goto av
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = eh
	if eh != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
av:
	ei = 0
	if e != 0 {
		goto bT
	}
	t = S
	p = ei
	u = am
	E = 84
	v = ac
	w = o
	x = ad
	y = l
	z = i
	A = j
	B = f
	C = q
	D = 0
	goto a
aw:
	t = jw
	p = jx
	u = jy
	E = jz
	v = ac
	w = o
	x = ad
	y = l
	z = i
	A = j
	B = f
	C = q
	D = jA
	goto a
c:
	jw = W
	jx = X
	jy = Y
	jz = Z
	jA = 0
	goto aw
ax:
	W = S
	X = ju
	Y = jv
	Z = el
	goto c
b:
	t = K
	p = L
	u = e
	E = N
	v = d
	w = o
	x = k
	y = l
	z = O
	A = P
	B = Q
	C = R
	D = 0
	goto a
S:
	K = c
	L = dV
	N = dW
	O = i
	P = j
	Q = f
	R = q
	goto b
T:
	pB = m.G1
	pC = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[94])))
	dU = m.Env.PyUnicode_Join(m, pC, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dU
	jr = 127
	if dU == 0 {
		dV = I
		dW = jr
		goto S
	}
	ck = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if ck == 0 {
		dV = I
		dW = jr
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ck)+16)) = dU
	js = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < js {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = js + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(ck)+20)) = c
	jt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = jt
	co = c
	cp = b
	cq = e
	cr = d
	cs = o
	ct = k
	cu = l
	cv = i
	cw = j
	cx = f
	cy = q
	cz = jt
	cA = ck
	goto bD
bV:
	t = c
	p = 0
	u = e
	E = ci
	v = d
	w = o
	x = k
	y = l
	z = i
	A = j
	B = f
	C = q
	D = cj
	goto a
bS:
	aU = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aU
	bn = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	ea = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ea {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = ea + 1
bW:
	eb = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < eb {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = eb + 1
bX:
	cF = 3
	cG = b + 96
	ec = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < ec {
		bX = cG
		bY = cF
		an = aU
		ax = bn
		goto Q
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(l4))) = ed
	if ed != 0 {
		bX = cG
		bY = cF
		an = aU
		ax = bn
		goto Q
	}
	m.Env.X_Py_Dealloc(m, l4)
	a = m.M
	bX = cG
	bY = cF
	an = aU
	ax = bn
	goto Q
bT:
	if am == 0 {
		goto U
	}
	ej = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ej {
		goto U
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ek
	if ek != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	kP = m.G5
	if e != kP {
		goto bY
	}
	kQ = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[95])))
	ae = Fn12313(m, kR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ae
	kS = m.G5
	el = 86
	if ae == 0 {
		ju = ei
		jv = kS
		goto ax
	}
	kT = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	kU = m.G32
	if kT == kU {
		goto bZ
	}
	cI = 0
	bo = ae
	eq = -2147483645
	er = bW
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l0
	kV = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = kW
	aV = Fn12321(m, bo, er, eq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aV
	Fn12296(m, cI)
	a = m.M
	es = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < es {
		goto ay
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = et
	if et != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
ay:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cJ
	kX = m.G5
	if aV == cJ {
		ju = cJ
		jv = kX
		goto ax
	}
	eu = 0
	Fn12396(m, aV, eu)
	a = m.M
	ev = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ev {
		goto az
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = ew
	if ew != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	kY = m.G5
	W = S
	X = eu
	Y = kY
	Z = el
	goto c
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	ex = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ex {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ex + 1
b1:
	ey = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ey
	kZ = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	c = m.Env.PyObject_VectorcallMethod(m, k0, b+96, int32(-2147483647), ey)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c
	ez = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ez {
		goto aA
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eA
	if eA != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aA:
	eB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eB
	if c != 0 {
		goto b2
	}
	W = S
	X = eB
	Y = e
	Z = 87
	goto c
bZ:
	bZ = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	em = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < em {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = em + 1
b3:
	en = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < en {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = en + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bZ
	eo = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eo {
		goto aB
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ep
	if ep != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aB:
	cI = cH
	bo = bZ
	eq = 4
	er = b + 96
	goto b0
b2:
	eC = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eC {
		goto aC
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eD
	if eD != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	eE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eE {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = eE + 1
b5:
	eF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eF
	k1 = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	F = m.Env.PyObject_VectorcallMethod(m, k2, b+96, int32(-2147483647), eF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = F
	eG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eG {
		goto aD
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eH
	if eH != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aD:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = I
	ao = 88
	if F == I {
		W = c
		X = I
		Y = e
		Z = ao
		goto c
	}
	eI = *(*int32)(unsafe.Add(a, uint32(F)+4))
	k3 = m.G13
	if eI == k3 {
		goto b6
	}
	k4 = m.G11
	if eI != k4 {
		goto b7
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if eJ != 2 {
		bq = eJ
		goto aE
	}
	eK = *(*int32)(unsafe.Add(a, uint32(F)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(eK)))
	eL = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < eL {
		eM = eK
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = eL + 1
	k5 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	eM = k5
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bp
	cK = *(*int32)(unsafe.Add(a, uint32(eM)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(cK)))
	if eN <= 1073741823 {
		cN = cK
		eT = bp
		eU = eN
		goto aF
	}
	bs = cK
	bt = bp
aG:
	eV = *(*int32)(unsafe.Add(a, uint32(F)))
	if eV <= 1073741823 {
		goto b9
	}
	d = bs
	k = bt
	bv = b + 124
q:
	fd = 0
	*(*int32)(unsafe.Add(a, uint32(bv))) = fd
	if ad == fd {
		goto V
	}
	fe = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fe {
		goto V
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ff
	if ff != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
V:
	fg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fg
	if ac == fg {
		goto W
	}
	fh = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fh {
		goto W
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fi
	if fi != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
W:
	lk = m.G26
	if k == lk {
		goto aH
	}
	ll = m.G14
	if k == ll {
		goto aH
	}
	lm = m.G5
	if k != lm {
		goto ca
	}
aH:
	ln = m.G26
	fl = base.B2i32(k == ln)
cb:
	if fl == 0 {
		goto aI
	}
	fm = *(*int32)(unsafe.Add(a, uint32(n)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if fm <= b0 {
		goto aJ
	}
	if b0 <= fm>>1 {
		goto aJ
	}
	fn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fn {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = fn + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = b0 + 1
	lo = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(lo+b0<<2))) = k
aI:
	lq = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[99])))
	if d == fo {
		goto T
	}
	lr = m.G5
	if d == lr {
		goto cd
	}
	ls = *(*int32)(unsafe.Add(a, uint32(d)+4))
	lt = m.G33
	if ls != lt {
		goto ce
	}
	lu = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if lu != 1 {
		goto aK
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cR = bw & 32
	fp = int32(uint32(bw)>>2) & 7
	if fp == 1 {
		goto cf
	}
	if fp != 2 {
		goto cg
	}
	if cR == 0 {
		goto ch
	}
	if bw&64 != 0 {
		goto ci
	}
	fq = 28
cj:
	lv = int32(*(*uint16)(unsafe.Add(a, uint32(d+fq))))
	bx = lv
r:
	if bx == 34 {
		goto T
	}
aK:
	lE = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[100])))
	if d == fw {
		goto X
	}
	lF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	lG = m.G33
	if lF != lG {
		goto ck
	}
	lH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if lH != 1 {
		goto s
	}
	by = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cS = by & 32
	fx = int32(uint32(by)>>2) & 7
	if fx == 1 {
		goto cl
	}
	if fx != 2 {
		goto cm
	}
	if cS == 0 {
		goto cn
	}
	if by&64 != 0 {
		goto co
	}
	fy = 28
cp:
	lI = int32(*(*uint16)(unsafe.Add(a, uint32(d+fy))))
	bz = lI
t:
	if bz != 92 {
		goto s
	}
X:
	b1 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	lU = *(*int32)(unsafe.Add(a, uint32(b1)+92))
	cT = lU
cq:
	ay = *(*int32)(unsafe.Add(a, uint32(cT)))
	if ay == 0 {
		goto cr
	}
	lV = m.G5
	if ay != lV {
		goto cs
	}
cr:
	fE = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	if fE != 0 {
		cT = fE
		goto cq
	}
	cU = 0
	aX = cU
	aY = cU
	aZ = cU
ct:
	fH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(fH)+52))
	fJ = *(*int32)(unsafe.Add(a, uint32(fH)+56))
	if fJ == 0 {
		goto aL
	}
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+4))
	if fK == 0 {
		goto aL
	}
	lX = m.T0[fK].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	g = lX
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g
	if g != 0 {
		goto cu
	}
	bA = 0
	Fn12296(m, bA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bA
	l6 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn12296(m, l6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bA
	l7 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn12296(m, l7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bA
	l8 = m.G19
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	ma = Fn12308(m, b1, l9)
	a = m.M
	if ma != 0 {
		goto cv
	}
	a0 = 105
f:
	Fn12311(m, b1, aX, aZ, aY)
	a = m.M
	K = c
	L = bA
	N = a0
	O = i
	P = j
	Q = f
	R = q
	goto b
aN:
	m.Env.X_Py_Dealloc(m, fb)
	a = m.M
	d = e9
	k = fa
	bv = fc
	goto q
b9:
	e7 = eV + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = e7
	e8 = b + 124
	if e7 != 0 {
		d = bs
		k = bt
		bv = e8
		goto q
	}
	e9 = bs
	fa = bt
	fb = F
	fc = e8
	goto aN
b7:
	J = m.Env.PyObject_GetIter(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = J
	if J == 0 {
		W = c
		X = I
		Y = e
		Z = ao
		goto c
	}
	eW = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eW {
		goto aO
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eX
	if eX != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aO:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cO
	ld = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(ld)+112))
	aW = m.T0[cP].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aW
	if aW == cO {
		eY = cO
		goto cw
	}
	bu = m.T0[cP].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	if bu != 0 {
		goto cx
	}
	eY = 1
cw:
	eZ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eZ {
		goto aP
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e0
	if e0 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aP:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cQ
	le = Fn12399(m)
	a = m.M
	if le != 0 {
		W = c
		X = cQ
		Y = e
		Z = ao
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eY
	e1 = m.G1
	if aW != 0 {
		goto cy
	}
	e2 = 29040
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e1 + e2
	lf = m.G34
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	lh = m.Env.PyErr_Format(m, lg, e1+55209, b+80)
	a = m.M
	W = c
	X = cQ
	Y = e
	Z = ao
	goto c
aF:
	*(*int32)(unsafe.Add(a, uint32(cN))) = eU + 1
	bs = cN
	bt = eT
	goto aG
cA:
	br = *(*int32)(unsafe.Add(a, uint32(F)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = br
	eR = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < eR {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = eR + 1
cB:
	cM = *(*int32)(unsafe.Add(a, uint32(F)+20))
	eS = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741824 <= eS {
		bs = cM
		bt = br
		goto aG
	}
	cN = cM
	eT = br
	eU = eS
	goto aF
aE:
	if bq < 3 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	k6 = m.G1
	k7 = m.G34
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	k9 = m.Env.PyErr_Format(m, k8, k6+106128, b+48)
	a = m.M
	W = c
	X = I
	Y = e
	Z = ao
	goto c
b6:
	eO = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if eO == 2 {
		goto cA
	}
	bq = eO
	goto aE
cC:
	cL = 0
	if bq < cL {
		W = c
		X = cL
		Y = e
		Z = ao
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bq
	eP = m.G1
	if bq != 0 {
		goto cD
	}
	eQ = 29040
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eP + eQ
	la = m.G34
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	lc = m.Env.PyErr_Format(m, lb, eP+55209, b+64)
	a = m.M
	W = c
	X = cL
	Y = e
	Z = ao
	goto c
cD:
	eQ = 106664
	goto cE
cx:
	e3 = 0
	li = m.T0[cP].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	lj = Fn12400(m, li)
	a = m.M
	if e3 <= lj {
		goto cF
	}
	jw = c
	jx = bu
	jy = e
	jz = ao
	jA = e3
	goto aw
cy:
	e2 = 106664
	goto cz
cF:
	e4 = *(*int32)(unsafe.Add(a, uint32(J)))
	if !(e4 <= 1073741823) {
		d = bu
		k = aW
		bv = b + 116
		goto q
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e5
	e6 = b + 116
	if e5 == 0 {
		e9 = bu
		fa = aW
		fb = J
		fc = e6
		goto aN
	}
	d = bu
	k = aW
	bv = e6
	goto q
u:
	goto bV
ca:
	fj = 0
	fk = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if fj <= fk {
		fl = fk
		goto cb
	}
	ci = 90
	cj = fj
	goto u
aJ:
	lp = m.Env.PyList_Append(m, n, k)
	a = m.M
	if lp != -1 {
		goto aI
	}
	K = c
	L = I
	N = 91
	O = i
	P = j
	Q = f
	R = q
	goto b
Y:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = ch + 1
	pA = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(pA+ch<<2))) = dO
	i = dP
	j = dQ
	f = dR
	S = dS
	q = dT
	ac = d
	ad = k
	am = e
	goto P
aQ:
	pz = m.Env.PyList_Append(m, n, d)
	a = m.M
	if pz != -1 {
		S = c
		ac = d
		ad = k
		am = e
		goto P
	}
	K = c
	L = I
	N = 102
	O = i
	P = j
	Q = f
	R = q
	goto b
aR:
	*(*int32)(unsafe.Add(a, uint32(dN))) = jp + 1
	dO = dN
	dP = jl
	dQ = jm
	dR = jn
	dS = jk
	dT = jo
	ch = jq
	goto Y
s:
	if d8|(base.B2i32(l2 == kL)|base.B2i32(l2 == kK)) != 0 {
		iZ = d8
		goto aS
	}
	iX = 0
	iY = m.Env.PyObject_IsTrue(m, l2)
	a = m.M
	if iX <= iY {
		iZ = iY
		goto aS
	}
	ci = 97
	cj = iX
	goto u
cd:
	lR = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[100])))
	lT = m.G5
	if lS != lT {
		goto s
	}
	goto X
ce:
	fu = 0
	lD = m.Env.PyObject_RichCompare(m, d, fo, int32(2))
	a = m.M
	fv = Fn12401(m, lD)
	a = m.M
	if fu <= fv {
		goto cG
	}
	ci = 94
	cj = fu
	goto u
cg:
	if cR == 0 {
		goto cH
	}
	if bw&64 != 0 {
		goto cI
	}
	fs = 28
cJ:
	ft = d + fs
cK:
	lC = *(*int32)(unsafe.Add(a, uint32(ft)))
	bx = lC
	goto r
ch:
	lz = *(*int32)(unsafe.Add(a, uint32(d)+28))
	lA = int32(*(*uint16)(unsafe.Add(a, uint32(lz))))
	bx = lA
	goto r
cf:
	if cR == 0 {
		goto cL
	}
	if bw&64 != 0 {
		goto cM
	}
	fr = 28
cN:
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(d+fr))))
	bx = lw
	goto r
ci:
	fq = 20
	goto cj
cL:
	lx = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(lx))))
	bx = ly
	goto r
cM:
	fr = 20
	goto cN
cH:
	lB = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ft = lB
	goto cK
cI:
	fs = 20
	goto cJ
cG:
	if fv != 0 {
		goto T
	}
	goto aK
ck:
	fC = 0
	lQ = m.Env.PyObject_RichCompare(m, d, fw, int32(3))
	a = m.M
	fD = Fn12401(m, lQ)
	a = m.M
	if fC <= fD {
		goto cO
	}
	ci = 96
	cj = fC
	goto u
cm:
	if cS == 0 {
		goto cP
	}
	if by&64 != 0 {
		goto cQ
	}
	fA = 28
cR:
	fB = d + fA
cS:
	lP = *(*int32)(unsafe.Add(a, uint32(fB)))
	bz = lP
	goto t
cn:
	lM = *(*int32)(unsafe.Add(a, uint32(d)+28))
	lN = int32(*(*uint16)(unsafe.Add(a, uint32(lM))))
	bz = lN
	goto t
cl:
	if cS == 0 {
		goto cT
	}
	if by&64 != 0 {
		goto cU
	}
	fz = 28
cV:
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(d+fz))))
	bz = lJ
	goto t
co:
	fy = 20
	goto cp
cT:
	lK = *(*int32)(unsafe.Add(a, uint32(d)+28))
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(lK))))
	bz = lL
	goto t
cU:
	fz = 20
	goto cV
cP:
	lO = *(*int32)(unsafe.Add(a, uint32(d)+28))
	fB = lO
	goto cS
cQ:
	fA = 20
	goto cR
cO:
	if fD == 0 {
		goto X
	}
	goto s
cs:
	fF = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fF {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = fF + 1
cW:
	cV = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < fG {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = fG + 1
cX:
	lW = m.Env.PyException_GetTraceback(m, ay)
	a = m.M
	aX = cV
	aY = lW
	aZ = ay
	goto ct
aL:
	if fI == 0 {
		goto cY
	}
	lY = *(*int32)(unsafe.Add(a, uint32(fI)+12))
	if lY != 0 {
		lZ = Fn12402(m, l0, c)
		a = m.M
		g = lZ
		goto aM
	}
cY:
	l5 = Fn12403(m, l0, c)
	a = m.M
	g = l5
	goto aM
Z:
	t = dH
	p = 0
	u = e
	E = dI
	v = d
	w = o
	x = k
	y = l
	z = i
	A = r
	B = f
	C = g
	D = dJ
	goto a
g:
	dH = h
	dI = df
	dJ = bT
	goto Z
aT:
	K = bg
	L = 0
	N = 125
	O = bh
	P = U
	Q = f
	R = g
	goto b
aa:
	*(*int32)(unsafe.Add(a, uint32(dG))) = 0
	iV = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cb = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if iV <= cb {
		goto aU
	}
	if cb <= iV>>1 {
		goto aU
	}
	iW = *(*int32)(unsafe.Add(a, uint32(V)))
	if iW < 1073741824 {
		jk = bk
		dN = V
		jl = bi
		jm = bj
		jn = V
		jo = g
		jp = iW
		jq = cb
		goto aR
	}
	dO = V
	dP = bi
	dQ = bj
	dR = V
	dS = bk
	dT = g
	ch = cb
	goto Y
ab:
	bi = dB
	bj = dC
	V = dE
	bk = dD
	dG = dF
	goto aa
aV:
	dB = bh
	dC = U
	dD = bg
	dE = bS
	dF = b + 116
	goto ab
aW:
	m.Env.X_Py_Dealloc(m, iP)
	a = m.M
	dB = iQ
	dC = iR
	dD = iS
	dE = iT
	dF = iU
	goto ab
ac:
	gQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gQ
	gR = m.G1
	m3 = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[101])))
	da = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[102])))
	m4 = *(*int32)(unsafe.Add(a, uint32(da)+12))
	bJ = m.Env.X_PyDict_GetItem_KnownHash(m, m3, da, m4)
	a = m.M
	if bJ == gQ {
		goto cZ
	}
	gS = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < gS {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = gS + 1
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bJ
	as = bJ
c1:
	m8 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	m9 = m.G32
	if m8 == m9 {
		goto c2
	}
	bK = as
	gZ = -2147483646
	g0 = cE
	a3 = 0
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a3
	r = Fn12321(m, bK, g0, gZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = r
	if a3 == 0 {
		goto ad
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < g1 {
		goto ad
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = g2
	if g2 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	g3 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < g3 {
		goto aX
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = g4
	if g4 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
aX:
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dc
	if r != 0 {
		goto c4
	}
	t = c
	p = 0
	u = e
	E = 118
	v = d
	w = o
	x = k
	y = l
	z = i
	A = j
	B = f
	C = g
	D = dc
	goto a
v:
	az = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	mv = *(*int32)(unsafe.Add(a, uint32(az)+92))
	c1 = mv
c5:
	aA = *(*int32)(unsafe.Add(a, uint32(c1)))
	if aA == 0 {
		goto c6
	}
	mw = m.G5
	if aA != mw {
		goto c7
	}
c6:
	gc = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	if gc != 0 {
		c1 = gc
		goto c5
	}
	c2 = 0
	af = c2
	ag = c2
	ah = c2
c8:
	gf = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+52))
	gh = *(*int32)(unsafe.Add(a, uint32(gf)+56))
	if gh == 0 {
		goto aY
	}
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+4))
	if gi == 0 {
		goto aY
	}
	my = m.T0[gi].(func(*base.Module, int32, int32) int32)(m, l3, g)
	a = m.M
	aq = my
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aq
	if aq != 0 {
		goto c9
	}
	ai = 0
	Fn12296(m, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ai
	Fn12296(m, ai)
	a = m.M
	Fn12296(m, ai)
	a = m.M
	mC = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn12296(m, mC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ai
	Fn12296(m, ai)
	a = m.M
	Fn12296(m, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ai
	mD = m.G21
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	mF = Fn12308(m, az, mE)
	a = m.M
	if mF != 0 {
		goto da
	}
	Fn12311(m, az, af, ah, ag)
	a = m.M
	t = c
	p = ai
	u = e
	E = 112
	v = d
	w = o
	x = k
	y = l
	z = i
	A = j
	B = f
	C = g
	D = 0
	goto a
db:
	ga = 0
	mu = m.Env.PyObject_RichCompare(m, g, fU, int32(3))
	a = m.M
	gb = Fn12401(m, mu)
	a = m.M
	if ga <= gb {
		goto dc
	}
	t = c
	p = 0
	u = e
	E = 110
	v = d
	w = o
	x = k
	y = l
	z = i
	A = j
	B = f
	C = g
	D = ga
	goto a
h:
	if bF != 117 {
		goto v
	}
	goto ac
dd:
	if cW == 0 {
		goto de
	}
	if bB&64 != 0 {
		goto df
	}
	f8 = 28
dg:
	f9 = g + f8
dh:
	mt = *(*int32)(unsafe.Add(a, uint32(f9)))
	bF = mt
	goto h
di:
	mq = *(*int32)(unsafe.Add(a, uint32(g)+28))
	mr = int32(*(*uint16)(unsafe.Add(a, uint32(mq))))
	bF = mr
	goto h
dj:
	if cW == 0 {
		goto dk
	}
	if bB&64 != 0 {
		goto dl
	}
	f7 = 28
dm:
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(g+f7))))
	bF = mn
	goto h
cv:
	cX = m.G1
	Fn12309(m, cX+57706, 105, cX+2383)
	a = m.M
	Fn12310(m, b1, b+124, b+120, b+116)
	a = m.M
	bC = 107
	mh = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[95])))
	ap = Fn12313(m, mh)
	a = m.M
	if ap == 0 {
		a0 = bC
		goto f
	}
	mi = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	mj = m.G32
	if mi == mj {
		goto dn
	}
	bD = ap
	c0 = 0
	f1 = bW
	f2 = -2147483645
do:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l0
	mk = m.G1
	ml = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ml
	bE = Fn12321(m, bD, f1, f2)
	a = m.M
	Fn12296(m, c0)
	a = m.M
	f3 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < f3 {
		goto a0
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = f4
	if f4 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
a0:
	if bE == 0 {
		a0 = bC
		goto f
	}
	mm = m.G5
	Fn12396(m, bE, mm)
	a = m.M
	f5 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < f5 {
		a0 = bC
		goto f
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = f6
	if f6 != 0 {
		a0 = bC
		goto f
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	a0 = bC
	goto f
cu:
	if q == 0 {
		goto ae
	}
	fL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fL {
		goto ae
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fM
	if fM != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ae:
	fN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fN
	if aX == fN {
		goto af
	}
	fO = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fO {
		goto af
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fP
	if fP != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
af:
	if aZ == 0 {
		goto ag
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fQ {
		goto ag
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fR
	if fR != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
ag:
	if aY == 0 {
		goto ah
	}
	fS = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fS {
		goto ah
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fT
	if fT != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
ah:
	mb = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[103])))
	if g == fU {
		goto ac
	}
	mc = m.G5
	if g == mc {
		goto v
	}
	md = *(*int32)(unsafe.Add(a, uint32(g)+4))
	me = m.G33
	if md != me {
		goto db
	}
	mf = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if mf != 1 {
		goto v
	}
	bB = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cW = bB & 32
	fV = int32(uint32(bB)>>2) & 7
	if fV == 1 {
		goto dj
	}
	if fV != 2 {
		goto dd
	}
	if cW == 0 {
		goto di
	}
	if bB&64 != 0 {
		goto dp
	}
	fW = 28
dq:
	mg = int32(*(*uint16)(unsafe.Add(a, uint32(g+fW))))
	bF = mg
	goto h
dp:
	fW = 20
	goto dq
dn:
	cY = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	fX = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < fX {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = fX + 1
dr:
	fY = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < fY {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = fY + 1
ds:
	fZ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fZ {
		goto a1
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = f0
	if f0 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
a1:
	bD = cY
	c0 = cZ
	f1 = b + 96
	f2 = 4
	goto do
dk:
	mo = *(*int32)(unsafe.Add(a, uint32(g)+28))
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(mo))))
	bF = mp
	goto h
dl:
	f7 = 20
	goto dm
de:
	ms = *(*int32)(unsafe.Add(a, uint32(g)+28))
	f9 = ms
	goto dh
df:
	f8 = 20
	goto dg
dc:
	if gb == 0 {
		goto ac
	}
	goto v
c7:
	gd = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gd {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = gd + 1
dt:
	c3 = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	ge = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < ge {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = ge + 1
du:
	mx = m.Env.PyException_GetTraceback(m, aA)
	a = m.M
	af = c3
	ag = mx
	ah = aA
	goto c8
aY:
	if gg == 0 {
		goto dv
	}
	mz = *(*int32)(unsafe.Add(a, uint32(gg)+12))
	if mz != 0 {
		mA = Fn12402(m, l3, g)
		a = m.M
		aq = mA
		goto aZ
	}
dv:
	mB = Fn12403(m, l3, g)
	a = m.M
	aq = mB
	goto aZ
ai:
	gN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gN {
		dB = i
		dC = j
		dD = bI
		dE = aq
		dF = b + 124
		goto ab
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gO
	gP = b + 124
	if gO == 0 {
		iP = c
		iQ = i
		iR = j
		iS = bI
		iT = aq
		iU = gP
		goto aW
	}
	bi = i
	bj = j
	V = aq
	bk = bI
	dG = gP
	goto aa
i:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aB
	if aB != 0 {
		bI = aB
		goto ai
	}
	K = c
	L = I
	N = 116
	O = i
	P = j
	Q = aq
	R = g
	goto b
dw:
	gL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if gJ != 0 {
		goto dx
	}
	gM = gL
dy:
	m2 = m.Env.PyLong_FromLong(m, gM+1)
	a = m.M
	aB = m2
	goto i
dz:
	mZ = m.G25
	if gt != mZ {
		goto dA
	}
	pY = *(*float64)(unsafe.Add(a, uint32(c)+8))
	m0 = m.Env.PyFloat_FromDouble(m, base.F64_add(pY, float64(1)))
	a = m.M
	aB = m0
	goto i
dB:
	gJ = c4 & 2
	gK = int32(uint32(c4) >> 3)
	if gK == 1 {
		goto dw
	}
	if gK != 2 {
		goto dC
	}
	pF = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	pG = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	kb = pF<<30 | pG
	if gJ != 0 {
		goto dD
	}
	kc = kb
dE:
	mU = m.Env.PyLong_FromLongLong(m, kc+1)
	a = m.M
	aB = mU
	goto i
da:
	c5 = m.G1
	Fn12309(m, c5+57706, 112, c5+2383)
	a = m.M
	Fn12310(m, az, b+116, b+120, b+124)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[104])))
	gv = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < gv {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = gv + 1
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b2
	c6 = 0
	mI = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[105])))
	a2 = m.Env.PyObject_VectorcallMethod(m, mJ, b+96, int32(-2147483646), c6)
	a = m.M
	Fn12296(m, b2)
	a = m.M
	gw = 114
	if a2 != 0 {
		goto dG
	}
	Fn12311(m, az, af, ah, ag)
	a = m.M
	t = c
	p = 0
	u = e
	E = gw
	v = d
	w = o
	x = k
	y = l
	z = i
	A = j
	B = f
	C = g
	D = c6
	goto a
c9:
	if f == 0 {
		goto aj
	}
	gj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gj {
		goto aj
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gk
	if gk != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aj:
	gl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gl
	if af == gl {
		goto ak
	}
	gm = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gm {
		goto ak
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gn
	if gn != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ak:
	if ah == 0 {
		goto al
	}
	gp = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gp {
		goto al
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gq
	if gq != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
al:
	if ag == 0 {
		goto am
	}
	gr = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gr {
		goto am
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gs
	if gs != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
am:
	gt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mG = m.G27
	mH = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[93])))
	if gt != mG {
		goto dz
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if c4&1 == 0 {
		goto dB
	}
	gu = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gu {
		bI = a1
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = gu + 1
	bI = a1
	goto ai
dG:
	gx = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	mK = m.G33
	if gx == mK {
		goto dH
	}
	mL = m.G5
	if a2 != mL {
		gy = m.G1
		mM = *(*int32)(unsafe.Add(a, uint32(gx)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = gy + 29314
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = mM
		mN = m.G16
		mO = *(*int32)(unsafe.Add(a, uint32(mN)))
		mP = m.Env.PyErr_Format(m, mO, gy+28805, b+16)
		a = m.M
		Fn12311(m, az, af, ah, ag)
		a = m.M
		t = c
		p = a2
		u = e
		E = gw
		v = d
		w = o
		x = k
		y = l
		z = i
		A = j
		B = f
		C = g
		D = c6
		goto a
	}
dH:
	mQ = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[95])))
	ar = Fn12313(m, mR)
	a = m.M
	if ar == 0 {
		goto dI
	}
	mS = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	mT = m.G32
	if mS == mT {
		goto dJ
	}
	bG = ar
	c9 = 0
	gD = bW
	gE = -2147483645
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c9
	bH = Fn12321(m, bG, gD, gE)
	a = m.M
	Fn12296(m, c9)
	a = m.M
	gF = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < gF {
		goto a2
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = gG
	if gG != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
a2:
	if bH != 0 {
		goto dL
	}
dI:
	b4 = 0
an:
	Fn12311(m, az, af, ah, ag)
	a = m.M
	t = c
	p = b4
	u = e
	E = 115
	v = d
	w = o
	x = k
	y = l
	z = i
	A = j
	B = f
	C = g
	D = a2
	goto a
dL:
	b3 = 0
	Fn12396(m, bH, b3)
	a = m.M
	gH = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gH {
		b4 = b3
		goto an
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = gI
	if gI != 0 {
		b4 = b3
		goto an
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
	b4 = b3
	goto an
dJ:
	c7 = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	gz = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < gz {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = gz + 1
dM:
	gA = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < gA {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = gA + 1
dN:
	gB = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gB {
		goto a3
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = gC
	if gC != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
a3:
	bG = c7
	c9 = c8
	gD = b + 96
	gE = 4
	goto dK
dC:
	mV = m.G27
	mW = *(*int32)(unsafe.Add(a, uint32(mV)+48))
	mX = *(*int32)(unsafe.Add(a, uint32(mW)))
	mY = m.T0[mX].(func(*base.Module, int32, int32) int32)(m, c, a1)
	a = m.M
	aB = mY
	goto i
dD:
	kc = 0 - kb
	goto dE
dA:
	m1 = m.Env.PyNumber_InPlaceAdd(m, c, a1)
	a = m.M
	aB = m1
	goto i
dx:
	gM = 0 - gL
	goto dy
cZ:
	gT = m.Env.PyErr_Occurred(m)
	a = m.M
	if gT == 0 {
		goto a4
	}
	m5 = m.G20
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	m7 = m.Env.PyErr_GivenExceptionMatches(m, gT, m6)
	a = m.M
	if m7 != 0 {
		goto dO
	}
	gU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gU
	K = c
	L = gU
	N = 118
	O = i
	P = j
	Q = f
	R = g
	goto b
a4:
	db = Fn12331(m, da)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = db
	if db != 0 {
		as = db
		goto c1
	}
	K = c
	L = I
	N = 118
	O = i
	P = j
	Q = f
	R = g
	goto b
dO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a4
c2:
	b5 = *(*int32)(unsafe.Add(a, uint32(as)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(as)+8))
	gV = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < gV {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = gV + 1
dP:
	gW = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < gW {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = gW + 1
dQ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b6
	gX = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gX {
		goto a5
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gY
	if gY != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
a5:
	bK = b6
	gZ = 3
	g0 = b + 96
	a3 = b5
	goto c3
c4:
	if j == 0 {
		goto ao
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < g5 {
		goto ao
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = g6
	if g6 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ao:
	g7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	na = m.G27
	nb = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[106])))
	if g7 != na {
		goto dR
	}
	dd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dd&1 == 0 {
		goto dS
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < g8 {
		h = a4
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = g8 + 1
	h = a4
a6:
	hd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hd {
		goto a7
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = he
	if he != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a7:
	de = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = de
	df = 120
	nl = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[107])))
	hf = Fn12404(m, nm, r)
	a = m.M
	if hf < de {
		bT = de
		goto g
	}
	if hf == 0 {
		goto ap
	}
	aD = 0
	nn = m.G1
	no = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[108])))
	hg = Fn12405(m, r, no)
	a = m.M
	if hg < aD {
		bT = aD
		goto g
	}
	if hg == 0 {
		goto ap
	}
	hh = *(*int32)(unsafe.Add(a, uint32(h)+4))
	np = m.G27
	nq = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[109])))
	if hh != np {
		goto dT
	}
	dg = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dg&1 == 0 {
		goto dU
	}
	hi = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < hi {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = hi + 1
dV:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a5
	bL = a5
dW:
	hn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(hn)+56))
	if dh == 0 {
		goto a8
	}
	nA = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	if nA == 0 {
		goto a8
	}
	nB = m.G5
	bM = m.Env.PySlice_New(m, h, bL, nB)
	a = m.M
	if bM == 0 {
		goto a9
	}
	nC = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	T = m.T0[nC].(func(*base.Module, int32, int32) int32)(m, l0, bM)
	a = m.M
	ho = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < ho {
		goto ba
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hp
	if hp != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = T
	if T == 0 {
		bT = aD
		goto g
	}
	hq = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < hq {
		goto bb
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = hr
	if hr != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	nD = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[110])))
	nE = m.G5
	if bN != nE {
		goto dX
	}
	nF = m.G5
	if T != nF {
		goto w
	}
	bO = 1
x:
	hv = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < hv {
		goto bc
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = hw
	if hw != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bc:
	hx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hx
	if bO == hx {
		goto ap
	}
	hy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = hy
	hz = m.G1
	nU = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[101])))
	dk = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[102])))
	nV = *(*int32)(unsafe.Add(a, uint32(dk)+12))
	bP = m.Env.X_PyDict_GetItem_KnownHash(m, nU, dk, nV)
	a = m.M
	if bP == hy {
		goto dY
	}
	hA = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hA {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = hA + 1
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bP
	aF = bP
d0:
	hD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	nZ = m.G27
	n0 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[93])))
	if hD != nZ {
		goto d1
	}
	dm = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dm&1 == 0 {
		goto d2
	}
	hE = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < hE {
		a8 = a6
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = hE + 1
	a8 = a6
bd:
	oa = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	ob = m.G32
	if oa == ob {
		goto d3
	}
	oc = *(*int32)(unsafe.Add(a, uint32(b)+120))
	od = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aG = oc
	b7 = cE
	at = od
	b8 = -2147483646
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = at
	G = Fn12321(m, aG, b7, b8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = G
	if at == 0 {
		goto ar
	}
	hN = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hN {
		goto ar
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = hO
	if hO != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	hP = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < hP {
		goto be
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = hQ
	if hQ != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
be:
	hR = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < hR {
		goto bf
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = hS
	if hS != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bf:
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dp
	if G == dp {
		dA = dp
		goto as
	}
	if i == 0 {
		goto at
	}
	hT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hT {
		goto at
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hU
	if hU != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
at:
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dq
	hV = 122
	oe = m.G1
	of = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[111])))
	hW = Fn12404(m, of, G)
	a = m.M
	if hW < dq {
		be = hV
		bf = dq
		goto d
	}
	if hW == 0 {
		goto bg
	}
	au = 0
	og = m.G1
	oh = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[112])))
	hX = Fn12405(m, G, oh)
	a = m.M
	if hX < au {
		be = hV
		bf = au
		goto d
	}
	if hX == 0 {
		goto bg
	}
	hY = *(*int32)(unsafe.Add(a, uint32(r)+4))
	oi = m.G27
	oj = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[107])))
	if hY != oi {
		goto d4
	}
	dr = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if dr&1 == 0 {
		goto d5
	}
	ok = m.Env.PyLong_FromLong(m, int32(-55296))
	a = m.M
	s = ok
j:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = s
	bQ = 123
	if s == 0 {
		be = bQ
		bf = au
		goto d
	}
	ou = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ov = m.G27
	ow = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[113])))
	if ou != ov {
		goto au
	}
	ds = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if ds&1 == 0 {
		goto d6
	}
	dt = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dt {
		h6 = dt
		goto d7
	}
	h5 = dt + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = h5
	h6 = h5
d7:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = s
	ia = s
	du = h6
d8:
	if 1073741823 < du {
		goto bh
	}
	ib = du + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ib
	if ib != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bh:
	ic = *(*int32)(unsafe.Add(a, uint32(G)+4))
	oF = m.G27
	oG = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[111])))
	if ic != oF {
		goto d9
	}
	dv = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if dv&1 == 0 {
		goto ea
	}
	oH = m.Env.PyLong_FromLong(m, int32(-56320))
	a = m.M
	av = oH
k:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = av
	if av == 0 {
		be = bQ
		bf = au
		goto d
	}
	H = Fn12314(m, ia, av)
	a = m.M
	if H == 0 {
		be = bQ
		bf = au
		goto d
	}
	dw = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ij = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < ij {
		goto bi
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = ik
	if ik != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	dx = *(*int32)(unsafe.Add(a, uint32(b)+116))
	il = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < il {
		goto bj
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = im
	if im != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
bj:
	in = *(*int32)(unsafe.Add(a, uint32(H)+4))
	oR = m.G27
	oS = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[114])))
	if in != oR {
		goto eb
	}
	dy = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if dy&1 == 0 {
		goto ec
	}
	io = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < io {
		b9 = bc
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = io + 1
	b9 = bc
bk:
	it = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < it {
		goto bl
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = iu
	if iu != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bl:
	iv = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < iv {
		goto bm
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = iw
	if iw != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	ix = *(*int32)(unsafe.Add(a, uint32(h)+4))
	o2 = m.G27
	o3 = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[115])))
	if ix != o2 {
		goto ed
	}
	dz = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dz&1 == 0 {
		goto ee
	}
	iy = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < iy {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = iy + 1
ef:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bd
	iD = bd
eg:
	iE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < iE {
		goto bn
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = iF
	if iF != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	U = b9
	bg = iD
	bh = G
bo:
	pd = *(*int32)(unsafe.Add(a, uint32(U)+4))
	pe = int32(*(*uint8)(unsafe.Add(a, uint32(pd)+87)))
	if pe&1 == 0 {
		goto eh
	}
	iL = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if 15 < uint32(iL) {
		goto ei
	}
	pf = *(*int32)(unsafe.Add(a, uint32(U)+12))
	ca = pf * (1 - iL&3)
bp:
	if ca != -1 {
		goto ej
	}
	pi = m.Env.PyErr_Occurred(m)
	a = m.M
	if pi != 0 {
		goto aT
	}
ej:
	bS = m.Env.PyUnicode_FromOrdinal(m, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bS
	if bS == 0 {
		goto aT
	}
	if f == 0 {
		goto aV
	}
	iM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < iM {
		goto aV
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = iN
	iO = b + 116
	if iN != 0 {
		bi = bh
		bj = U
		V = bS
		bk = bg
		dG = iO
		goto aa
	}
	iP = f
	iQ = bh
	iR = U
	iS = bg
	iT = bS
	iU = iO
	goto aW
l:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aC
	if aC != 0 {
		h = aC
		goto a6
	}
	dH = c
	dI = 119
	dJ = dc
	goto Z
ek:
	hb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g9 != 0 {
		goto el
	}
	hc = hb
em:
	nk = m.Env.PyLong_FromLong(m, hc+5)
	a = m.M
	aC = nk
	goto l
dR:
	nh = m.G25
	if g7 != nh {
		goto en
	}
	pZ = *(*float64)(unsafe.Add(a, uint32(c)+8))
	ni = m.Env.PyFloat_FromDouble(m, base.F64_add(pZ, float64(5)))
	a = m.M
	aC = ni
	goto l
dS:
	g9 = dd & 2
	ha = int32(uint32(dd) >> 3)
	if ha == 1 {
		goto ek
	}
	if ha != 2 {
		goto eo
	}
	pH = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	pI = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	kd = pH<<30 | pI
	if g9 != 0 {
		goto ep
	}
	ke = kd
eq:
	nc = m.Env.PyLong_FromLongLong(m, ke+5)
	a = m.M
	aC = nc
	goto l
eo:
	nd = m.G27
	ne = *(*int32)(unsafe.Add(a, uint32(nd)+48))
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	ng = m.T0[nf].(func(*base.Module, int32, int32) int32)(m, c, a4)
	a = m.M
	aC = ng
	goto l
ep:
	ke = 0 - kd
	goto eq
en:
	nj = m.Env.PyNumber_InPlaceAdd(m, c, a4)
	a = m.M
	aC = nj
	goto l
el:
	hc = 0 - hb
	goto em
ap:
	U = r
	bg = h
	bh = i
	goto bo
m:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aE
	if aE == 0 {
		bT = aD
		goto g
	}
	bL = aE
	goto dW
er:
	hl = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if hj != 0 {
		goto es
	}
	hm = hl
et:
	nz = m.Env.PyLong_FromLong(m, hm+2)
	a = m.M
	aE = nz
	goto m
dT:
	nw = m.G25
	if hh != nw {
		goto eu
	}
	p0 = *(*float64)(unsafe.Add(a, uint32(h)+8))
	nx = m.Env.PyFloat_FromDouble(m, base.F64_add(p0, float64(2)))
	a = m.M
	aE = nx
	goto m
dU:
	hj = dg & 2
	hk = int32(uint32(dg) >> 3)
	if hk == 1 {
		goto er
	}
	if hk != 2 {
		goto ev
	}
	pJ = int64(*(*uint32)(unsafe.Add(a, uint32(h)+16)))
	pK = int64(*(*uint32)(unsafe.Add(a, uint32(h)+12)))
	kf = pJ<<30 | pK
	if hj != 0 {
		goto ew
	}
	kg = kf
ex:
	nr = m.Env.PyLong_FromLongLong(m, kg+2)
	a = m.M
	aE = nr
	goto m
ev:
	ns = m.G27
	nt = *(*int32)(unsafe.Add(a, uint32(ns)+48))
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	nv = m.T0[nu].(func(*base.Module, int32, int32) int32)(m, h, a5)
	a = m.M
	aE = nv
	goto m
ew:
	kg = 0 - kf
	goto ex
eu:
	ny = m.Env.PyNumber_Add(m, h, a5)
	a = m.M
	aE = ny
	goto m
es:
	hm = 0 - hl
	goto et
bq:
	K = h
	L = iJ
	N = iK
	O = i
	P = r
	Q = f
	R = g
	goto b
ey:
	nT = m.Env.PyUnicode_Equal(m, T, bN)
	a = m.M
	bO = base.B2i32(nT != 0)
	goto x
w:
	aj = m.Env.PyObject_RichCompare(m, T, bN, int32(2))
	a = m.M
	if aj == 0 {
		bT = aD
		goto g
	}
	nO = m.G26
	if aj == nO {
		goto br
	}
	nP = m.G14
	if aj == nP {
		goto br
	}
	nQ = m.G5
	if aj != nQ {
		goto ez
	}
br:
	nR = m.G26
	dj = base.B2i32(aj == nR)
eA:
	ht = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ht {
		goto bs
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hu
	if hu != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bs:
	if 0 <= dj {
		bO = dj
		goto x
	}
	K = h
	L = 0
	N = df
	O = i
	P = r
	Q = f
	R = g
	goto b
dX:
	di = *(*int32)(unsafe.Add(a, uint32(T)+4))
	nL = m.G25
	if di == nL {
		goto w
	}
	nM = m.G27
	if di != nM {
		goto eB
	}
	if T != bN {
		goto w
	}
	bO = 1
	goto x
a9:
	hs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hs
	iJ = hs
	iK = df
	goto bq
a8:
	nG = *(*int32)(unsafe.Add(a, uint32(hn)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = nG
	nH = m.G1
	nI = m.G16
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	nK = m.Env.PyErr_Format(m, nJ, nH+71107, b)
	a = m.M
	goto a9
eB:
	nN = m.G33
	if di != nN {
		goto w
	}
	if T != bN {
		goto ey
	}
	bO = 1
	goto x
ez:
	nS = m.Env.PyObject_IsTrue(m, aj)
	a = m.M
	dj = nS
	goto eA
as:
	dH = h
	dI = 121
	dJ = dA
	goto Z
dY:
	hB = m.Env.PyErr_Occurred(m)
	a = m.M
	if hB == 0 {
		goto bt
	}
	nW = m.G20
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	nY = m.Env.PyErr_GivenExceptionMatches(m, hB, nX)
	a = m.M
	if nY != 0 {
		goto eC
	}
	hC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = hC
	iJ = hC
	iK = 121
	goto bq
bt:
	dl = Fn12331(m, dk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dl
	if dl == 0 {
		dA = aD
		goto as
	}
	aF = dl
	goto d0
eC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bt
n:
	if a7 == 0 {
		dA = aD
		goto as
	}
	a8 = a7
	goto bd
eD:
	hH = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if hF != 0 {
		goto eE
	}
	hI = hH
eF:
	n9 = m.Env.PyLong_FromLong(m, hI+1)
	a = m.M
	a7 = n9
	goto n
d1:
	n6 = m.G25
	if hD != n6 {
		goto eG
	}
	p1 = *(*float64)(unsafe.Add(a, uint32(h)+8))
	n7 = m.Env.PyFloat_FromDouble(m, base.F64_add(p1, float64(1)))
	a = m.M
	a7 = n7
	goto n
d2:
	hF = dm & 2
	hG = int32(uint32(dm) >> 3)
	if hG == 1 {
		goto eD
	}
	if hG != 2 {
		goto eH
	}
	pL = int64(*(*uint32)(unsafe.Add(a, uint32(h)+16)))
	pM = int64(*(*uint32)(unsafe.Add(a, uint32(h)+12)))
	kh = pL<<30 | pM
	if hF != 0 {
		goto eI
	}
	ki = kh
eJ:
	n1 = m.Env.PyLong_FromLongLong(m, ki+1)
	a = m.M
	a7 = n1
	goto n
eH:
	n2 = m.G27
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)+48))
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	n5 = m.T0[n4].(func(*base.Module, int32, int32) int32)(m, h, a6)
	a = m.M
	a7 = n5
	goto n
eI:
	ki = 0 - kh
	goto eJ
eG:
	n8 = m.Env.PyNumber_Add(m, h, a6)
	a = m.M
	a7 = n8
	goto n
eE:
	hI = 0 - hH
	goto eF
d3:
	a9 = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	hJ = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < hJ {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = hJ + 1
eK:
	hK = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < hK {
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = hK + 1
eL:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ba
	dn = 3
	do = b + 96
	hL = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < hL {
		aG = ba
		b7 = do
		at = a9
		b8 = dn
		goto aq
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = hM
	if hM != 0 {
		aG = ba
		b7 = do
		at = a9
		b8 = dn
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	aG = ba
	b7 = do
	at = a9
	b8 = dn
	goto aq
bu:
	t = h
	p = iG
	u = e
	E = iH
	v = d
	w = o
	x = k
	y = l
	z = G
	A = r
	B = f
	C = g
	D = iI
	goto a
d:
	iG = 0
	iH = be
	iI = bf
	goto bu
bg:
	U = r
	bg = h
	bh = G
	goto bo
eM:
	h2 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if h0 != 0 {
		goto eN
	}
	h3 = h2
eO:
	ot = m.Env.PyLong_FromLong(m, h3+-55296)
	a = m.M
	s = ot
	goto j
d4:
	oq = m.G25
	if hY != oq {
		goto eP
	}
	p2 = *(*float64)(unsafe.Add(a, uint32(r)+8))
	or = m.Env.PyFloat_FromDouble(m, base.F64_add(p2, float64(-55296)))
	a = m.M
	s = or
	goto j
d5:
	h0 = dr & 2
	h1 = int32(uint32(dr) >> 3)
	if h1 == 1 {
		goto eM
	}
	if h1 != 2 {
		goto eQ
	}
	pN = int64(*(*uint32)(unsafe.Add(a, uint32(r)+16)))
	pO = int64(*(*uint32)(unsafe.Add(a, uint32(r)+12)))
	kj = pN<<30 | pO
	if h0 != 0 {
		goto eR
	}
	kk = kj
eS:
	ol = m.Env.PyLong_FromLongLong(m, kk+-55296)
	a = m.M
	s = ol
	goto j
eQ:
	om = m.G27
	on = *(*int32)(unsafe.Add(a, uint32(om)+48))
	oo = *(*int32)(unsafe.Add(a, uint32(on)+4))
	op = m.T0[oo].(func(*base.Module, int32, int32) int32)(m, r, hZ)
	a = m.M
	s = op
	goto j
eR:
	kk = 0 - kj
	goto eS
eP:
	os = m.Env.PyNumber_Subtract(m, r, hZ)
	a = m.M
	s = os
	goto j
eN:
	h3 = 0 - h2
	goto eO
y:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bb
	if bb == 0 {
		be = bQ
		bf = au
		goto d
	}
	oE = *(*int32)(unsafe.Add(a, uint32(s)))
	ia = bb
	du = oE
	goto d8
eT:
	oD = m.Env.PyLong_FromLong(m, bR<<10)
	a = m.M
	bb = oD
	goto y
au:
	oC = m.Env.PyNumber_Lshift(m, s, h4)
	a = m.M
	bb = oC
	goto y
d6:
	h7 = ds & 2
	h8 = int32(uint32(ds) >> 3)
	if h8 == 1 {
		goto eU
	}
	if h8 != 2 {
		goto eV
	}
	pP = int64(*(*uint32)(unsafe.Add(a, uint32(s)+16)))
	pQ = int64(*(*uint32)(unsafe.Add(a, uint32(s)+12)))
	kl = pP<<30 | pQ
	if h7 != 0 {
		goto eW
	}
	km = kl
eX:
	dY = km
eY:
	if uint64(dY+-9007199254740992) < 18428729675200069632 {
		goto au
	}
	oB = m.Env.PyLong_FromLongLong(m, dY<<10)
	a = m.M
	bb = oB
	goto y
eZ:
	if uint32(bR) < 2097152 {
		goto eT
	}
	dY = base.I64_extend_i32_u(bR)
	goto eY
eV:
	ox = m.G27
	oy = *(*int32)(unsafe.Add(a, uint32(ox)+48))
	oz = *(*int32)(unsafe.Add(a, uint32(oy)+44))
	oA = m.T0[oz].(func(*base.Module, int32, int32) int32)(m, s, h4)
	a = m.M
	bb = oA
	goto y
eU:
	h9 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if h7 != 0 {
		goto e0
	}
	bR = h9
e1:
	if 0 <= bR {
		goto eZ
	}
	goto au
eW:
	km = 0 - kl
	goto eX
e0:
	bR = 0 - h9
	goto e1
e2:
	ih = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if ie != 0 {
		goto e3
	}
	ii = ih
e4:
	oQ = m.Env.PyLong_FromLong(m, ii+-56320)
	a = m.M
	av = oQ
	goto k
d9:
	oN = m.G25
	if ic != oN {
		goto e5
	}
	p3 = *(*float64)(unsafe.Add(a, uint32(G)+8))
	oO = m.Env.PyFloat_FromDouble(m, base.F64_add(p3, float64(-56320)))
	a = m.M
	av = oO
	goto k
ea:
	ie = dv & 2
	ig = int32(uint32(dv) >> 3)
	if ig == 1 {
		goto e2
	}
	if ig != 2 {
		goto e6
	}
	pR = int64(*(*uint32)(unsafe.Add(a, uint32(G)+16)))
	pS = int64(*(*uint32)(unsafe.Add(a, uint32(G)+12)))
	kn = pR<<30 | pS
	if ie != 0 {
		goto e7
	}
	ko = kn
e8:
	oI = m.Env.PyLong_FromLongLong(m, ko+-56320)
	a = m.M
	av = oI
	goto k
e6:
	oJ = m.G27
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)+48))
	oL = *(*int32)(unsafe.Add(a, uint32(oK)+4))
	oM = m.T0[oL].(func(*base.Module, int32, int32) int32)(m, G, id)
	a = m.M
	av = oM
	goto k
e7:
	ko = 0 - kn
	goto e8
e5:
	oP = m.Env.PyNumber_Subtract(m, G, id)
	a = m.M
	av = oP
	goto k
e3:
	ii = 0 - ih
	goto e4
o:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aH
	if aH != 0 {
		b9 = aH
		goto bk
	}
	iG = H
	iH = bQ
	iI = au
	goto bu
e9:
	ir = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if ip != 0 {
		goto fa
	}
	is = ir
fb:
	o1 = m.Env.PyLong_FromLong(m, is+65536)
	a = m.M
	aH = o1
	goto o
eb:
	oY = m.G25
	if in != oY {
		goto fc
	}
	p4 = *(*float64)(unsafe.Add(a, uint32(H)+8))
	oZ = m.Env.PyFloat_FromDouble(m, base.F64_add(p4, float64(65536)))
	a = m.M
	aH = oZ
	goto o
ec:
	ip = dy & 2
	iq = int32(uint32(dy) >> 3)
	if iq == 1 {
		goto e9
	}
	if iq != 2 {
		goto fd
	}
	pT = int64(*(*uint32)(unsafe.Add(a, uint32(H)+16)))
	pU = int64(*(*uint32)(unsafe.Add(a, uint32(H)+12)))
	kp = pT<<30 | pU
	if ip != 0 {
		goto fe
	}
	kq = kp
ff:
	oT = m.Env.PyLong_FromLongLong(m, kq+65536)
	a = m.M
	aH = oT
	goto o
fd:
	oU = m.G27
	oV = *(*int32)(unsafe.Add(a, uint32(oU)+48))
	oW = *(*int32)(unsafe.Add(a, uint32(oV)))
	oX = m.T0[oW].(func(*base.Module, int32, int32) int32)(m, bc, H)
	a = m.M
	aH = oX
	goto o
fe:
	kq = 0 - kp
	goto ff
fc:
	o0 = m.Env.PyNumber_Add(m, bc, H)
	a = m.M
	aH = o0
	goto o
fa:
	is = 0 - ir
	goto fb
p:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aI
	if aI != 0 {
		iD = aI
		goto eg
	}
	t = h
	p = 0
	u = e
	E = 124
	v = d
	w = o
	x = k
	y = l
	z = G
	A = b9
	B = f
	C = g
	D = au
	goto a
fg:
	iB = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if iz != 0 {
		goto fh
	}
	iC = iB
fi:
	pc = m.Env.PyLong_FromLong(m, iC+6)
	a = m.M
	aI = pc
	goto p
ed:
	o9 = m.G25
	if ix != o9 {
		goto fj
	}
	p5 = *(*float64)(unsafe.Add(a, uint32(h)+8))
	pa = m.Env.PyFloat_FromDouble(m, base.F64_add(p5, float64(6)))
	a = m.M
	aI = pa
	goto p
ee:
	iz = dz & 2
	iA = int32(uint32(dz) >> 3)
	if iA == 1 {
		goto fg
	}
	if iA != 2 {
		goto fk
	}
	pV = int64(*(*uint32)(unsafe.Add(a, uint32(h)+16)))
	pW = int64(*(*uint32)(unsafe.Add(a, uint32(h)+12)))
	kr = pV<<30 | pW
	if iz != 0 {
		goto fl
	}
	ks = kr
fm:
	o4 = m.Env.PyLong_FromLongLong(m, ks+6)
	a = m.M
	aI = o4
	goto p
fk:
	o5 = m.G27
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)+48))
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	o8 = m.T0[o7].(func(*base.Module, int32, int32) int32)(m, h, bd)
	a = m.M
	aI = o8
	goto p
fl:
	ks = 0 - kr
	goto fm
fj:
	pb = m.Env.PyNumber_InPlaceAdd(m, h, bd)
	a = m.M
	aI = pb
	goto p
fh:
	iC = 0 - iB
	goto fi
eh:
	ph = Fn12406(m, U)
	a = m.M
	ca = ph
	goto bp
ei:
	pg = m.Env.PyLong_AsLong(m, U)
	a = m.M
	ca = pg
	goto bp
aU:
	pj = m.Env.PyList_Append(m, n, V)
	a = m.M
	if pj != -1 {
		i = bi
		j = bj
		f = V
		S = bk
		q = g
		ac = d
		ad = k
		am = e
		goto P
	}
	K = bk
	L = I
	N = 126
	O = bi
	P = bj
	Q = V
	R = g
	goto b
aS:
	if iZ == 0 {
		goto fn
	}
	pk = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[116])))
	i0 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < i0 {
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = i0 + 1
fo:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cc
	cd = 0
	pl = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[105])))
	ak = m.Env.PyObject_VectorcallMethod(m, pm, b+96, int32(-2147483646), cd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ak
	Fn12296(m, cc)
	a = m.M
	i1 = 99
	if ak == cd {
		dV = cd
		dW = i1
		goto S
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	pn = m.G33
	if i2 == pn {
		goto bv
	}
	po = m.G5
	if ak == po {
		goto bv
	}
	i3 = m.G1
	pp = *(*int32)(unsafe.Add(a, uint32(i2)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i3 + 29314
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = pp
	pq = m.G16
	pr = *(*int32)(unsafe.Add(a, uint32(pq)))
	ps = m.Env.PyErr_Format(m, pr, i3+28805, b+32)
	a = m.M
	K = c
	L = cd
	N = i1
	O = i
	P = j
	Q = f
	R = q
	goto b
fn:
	ji = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cg = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if ji <= cg {
		goto aQ
	}
	if cg <= ji>>1 {
		goto aQ
	}
	jj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= jj {
		dO = d
		dP = i
		dQ = j
		dR = f
		dS = c
		dT = q
		ch = cg
		goto Y
	}
	jk = c
	dN = d
	jl = i
	jm = j
	jn = f
	jo = q
	jp = jj
	jq = cg
	goto aR
bv:
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dK
	pt = m.G1
	pu = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[95])))
	al = Fn12313(m, pu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = al
	ce = 100
	if al == 0 {
		t = c
		p = dK
		u = e
		E = ce
		v = d
		w = o
		x = k
		y = l
		z = i
		A = j
		B = f
		C = q
		D = ak
		goto a
	}
	pv = m.G1
	pw = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[93])))
	bl = Fn12407(m, c, pw, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bl
	if bl == 0 {
		t = c
		p = dK
		u = e
		E = ce
		v = d
		w = o
		x = k
		y = l
		z = i
		A = j
		B = f
		C = q
		D = ak
		goto a
	}
	px = *(*int32)(unsafe.Add(a, uint32(al)+4))
	py = m.G32
	if px == py {
		goto fp
	}
	dM = 0
	i8 = bW
	bU = al
	i9 = -2147483645
fq:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dM
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bl
	bm = Fn12321(m, bU, i8, i9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bm
	Fn12296(m, dM)
	a = m.M
	ja = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ja {
		goto bw
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = jb
	if jb != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bw:
	jc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = jc
	jd = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < jd {
		goto bx
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = je
	if je != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if bm != 0 {
		goto fr
	}
	t = c
	p = jc
	u = e
	E = ce
	v = d
	w = o
	x = k
	y = l
	z = i
	A = j
	B = f
	C = q
	D = ak
	goto a
fp:
	cf = *(*int32)(unsafe.Add(a, uint32(al)+8))
	dL = *(*int32)(unsafe.Add(a, uint32(al)+12))
	i4 = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < i4 {
		goto fs
	}
	*(*int32)(unsafe.Add(a, uint32(dL))) = i4 + 1
fs:
	i5 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < i5 {
		goto ft
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = i5 + 1
ft:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cf
	i6 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < i6 {
		goto by
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = i7
	if i7 != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
by:
	dM = dL
	i8 = b + 96
	bU = cf
	i9 = 4
	goto fq
fr:
	jf = 0
	Fn12396(m, bm, jf)
	a = m.M
	jg = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < jg {
		goto bz
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = jh
	if jh != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	t = c
	p = jf
	u = e
	E = ce
	v = d
	w = o
	x = k
	y = l
	z = i
	A = j
	B = f
	C = q
	D = ak
	goto a
}
func Fn12495(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn12422(m, bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = bO
	kP = m.G19
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	kR = Fn12431(m, aS, kQ)
	a = m.M
	if kR != 0 {
		goto bs
	}
	Fn12434(m, aS, R, Q, S)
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
	Fn12432(m, kg+73335, aO, kg+2304)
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
		kN = Fn12496(m, l1, l2)
		a = m.M
		c = kN
		goto ap
	}
bv:
	kO = Fn12497(m, l1, l2)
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
	rk = Fn12506(m)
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
	ro = m.Env.PyErr_Format(m, rn, rl+55209, b+304)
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
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = i9 + 14424
	qU = m.G17
	qV = *(*int32)(unsafe.Add(a, uint32(qU)))
	qW = m.Env.PyErr_Format(m, qV, i9+67147, b+256)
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
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = g0 + 44298
	oo = m.G17
	op = *(*int32)(unsafe.Add(a, uint32(oo)))
	oq = m.Env.PyErr_Format(m, op, g0+67147, b+176)
	a = m.M
	e = 0
	f = 49
	goto a
n:
	of = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[117])))
	bd = Fn12501(m, l2, og, 5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = bd
	dc = 46
	dd = 0
	if bd == dd {
		e = dd
		f = dc
		goto a
	}
	av = Fn12502(m, l1, b+364, b+352)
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
	oi = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[118])))
	gV = Fn12503(m, av, oi)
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
	ok = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[117])))
	dg = Fn12501(m, l2, ok, 5)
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
	oe = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[119])))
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
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[120])))
	a9 = Fn12501(m, l2, nR, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = a9
	c6 = 44
	c7 = 0
	if a9 == c7 {
		e = c7
		f = c6
		goto a
	}
	au = Fn12502(m, l1, b+364, b+352)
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
	nT = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[121])))
	gD = Fn12503(m, au, nT)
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
	nV = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[120])))
	da = Fn12501(m, l2, nV, 4)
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
	gA = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[119])))
	if c != gA {
		gJ = gA
		goto az
	}
	goto n
S:
	ns = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[120])))
	a5 = Fn12501(m, l2, nt, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = a5
	c0 = 42
	c1 = 0
	if a5 == c1 {
		e = c1
		f = c0
		goto a
	}
	at = Fn12502(m, l1, b+364, b+352)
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
	nv = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[122])))
	gj = Fn12503(m, at, nv)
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
	nx = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[120])))
	c4 = Fn12501(m, l2, nx, 4)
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
	f6 = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[123])))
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
	gg = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[124])))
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
	mP = m.Env.PyErr_Format(m, mO, fE+67147, b+128)
	a = m.M
	e = 0
	f = 41
	goto a
U:
	mA = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[125])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fg + 73364
	mg = m.G17
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	mi = m.Env.PyErr_Format(m, mh, fg+67147, b+64)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e3 + 13911
	lT = m.G17
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	lV = m.Env.PyErr_Format(m, lU, e3+67147, b+32)
	a = m.M
	e = e2
	f = 38
	goto a
X:
	lG = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[126])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eH + 13436
	lA = m.G17
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	lC = m.Env.PyErr_Format(m, lB, eH+67147, b+16)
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
	lo = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[126])))
	lp = m.G5
	if lo == lp {
		goto u
	}
	lq = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[125])))
	if c == lr {
		goto s
	}
	ls = m.G1
	lt = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[123])))
	lu = m.G5
	if lt == lu {
		goto S
	}
	lv = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[124])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ez + 58258
	k9 = m.G17
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	lb = m.Env.PyErr_Format(m, la, ez+67147, b)
	a = m.M
	e = ey
	f = 36
	goto a
cv:
	ew = 0
	k8 = m.Env.PyObject_RichCompare(m, c, em, int32(2))
	a = m.M
	ex = Fn12499(m, k8)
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
	Fn12432(m, ep+73335, 31, ep+2304)
	a = m.M
	Fn12433(m, aS, b+360, b+356, b+352)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = l2
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = eq
	kY = m.G15
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	aU = Fn12437(m, kZ, b+324, -2147483647)
	a = m.M
	if aU == eq {
		goto aa
	}
	k0 = m.G5
	Fn12498(m, aU, k0)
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
	Fn12434(m, aS, R, Q, S)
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
	em = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[127])))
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
	am = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[128])))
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
	cK = Fn12437(m, aW, eM, eN)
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
	e1 = Fn12499(m, lS)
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
	ap = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[128])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fe + 13436
	mc = m.G17
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	me = m.Env.PyErr_Format(m, md, fe+67147, b+48)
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
		*(*int32)(unsafe.Add(a, uint32(b)+80)) = fh + 54860
		mk = m.G17
		ml = *(*int32)(unsafe.Add(a, uint32(mk)))
		mm = m.Env.PyErr_Format(m, ml, fh+67147, b+80)
		a = m.M
		goto V
	}
	mn = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if mn == 0 {
		fi = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = fi + 54872
		mo = m.G17
		mp = *(*int32)(unsafe.Add(a, uint32(mo)))
		mq = m.Env.PyErr_Format(m, mp, fi+67147, b+96)
		a = m.M
		goto V
	}
	mr = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if mr == 0 {
		fj = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+112)) = fj + 46605
		ms = m.G17
		mt = *(*int32)(unsafe.Add(a, uint32(ms)))
		mu = m.Env.PyErr_Format(m, mt, fj+67147, b+112)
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
	cR = Fn12437(m, aZ, fp, fo)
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
	fD = Fn12499(m, mM)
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
	ar = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[128])))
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
		*(*int32)(unsafe.Add(a, uint32(b)+144)) = fP + 73364
		m3 = m.G17
		m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
		m5 = m.Env.PyErr_Format(m, m4, fP+67147, b+144)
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
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fR + 54849
	m7 = m.G17
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	m9 = m.Env.PyErr_Format(m, m8, fR+67147, b+160)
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
	cX = Fn12437(m, a2, fX, fW)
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
	ge = Fn12499(m, nq)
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
	gp = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[124])))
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
	gy = Fn12499(m, nO)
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
	gI = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[119])))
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
	gR = Fn12499(m, oc)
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
	g = Fn12437(m, bf, g6, g7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = g
	Fn12422(m, di)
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
	ow = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[129])))
	l = m.Env.PyObject_VectorcallMethod(m, ow, b+320, int32(-2147483647), W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = l
	Fn12422(m, g)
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
	hJ = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[130])))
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
	pb = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[131])))
	ay = Fn12501(m, l2, pb, 3)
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
	az = Fn12502(m, l1, b+364, b+348)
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
	pf = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[132])))
	hV = Fn12503(m, az, pf)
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
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = hZ + 10871
	ph = m.G17
	pi = *(*int32)(unsafe.Add(a, uint32(ph)))
	pj = m.Env.PyErr_Format(m, pi, hZ+67147, b+224)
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
	d5 = oJ + 29040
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
	oE = m.Env.PyErr_Format(m, oD, oB+106128, b+272)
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
	hl = 29040
eD:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hk + hl
	oF = m.G34
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	oH = m.Env.PyErr_Format(m, oG, hk+55209, b+288)
	a = m.M
	i = g
	j = dl
	k = L
	goto b
eC:
	hl = 106664
	goto eD
ex:
	oK = m.G1
	aw = m.T0[b1].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if aw == 0 {
		d4 = 1
		d5 = oK + 106664
		cj = do
		goto Q
	}
	oL = m.G1
	bn = m.T0[b1].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if bn == 0 {
		d4 = 2
		d5 = oL + 29040
		cj = aw
		goto Q
	}
	hv = 0
	oM = m.T0[b1].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	oN = Fn12504(m, oM)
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
	qJ = *(*int32)(unsafe.Add(a, uint32(qI)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = qJ
	dL = Fn12437(m, Z, cb, cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = dL
	Fn12422(m, bC)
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
	qM = *(*int32)(unsafe.Add(a, uint32(qL)+uint32(_consts[134])))
	qN = m.G5
	dN = Fn12501(m, l2, qM, 9)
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
	aH = Fn12437(m, qC, b+324, -2147483647)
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
	Fn12498(m, aH, iU)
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
	qr = *(*int32)(unsafe.Add(a, uint32(qq)+uint32(_consts[134])))
	aF = Fn12501(m, l2, qr, 9)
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
	aG = Fn12502(m, l1, b+364, b+348)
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
	qv = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[133])))
	iO = Fn12503(m, aG, qv)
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
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = iS + 10871
	qx = m.G17
	qy = *(*int32)(unsafe.Add(a, uint32(qx)))
	qz = m.Env.PyErr_Format(m, qy, iS+67147, b+192)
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
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)+uint32(_consts[135])))
	aB = Fn12501(m, l2, pQ, 8)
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
	aC = Fn12502(m, l1, b+364, b+348)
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
	pU = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[136])))
	io = Fn12503(m, aC, pU)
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
	il = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[137])))
	if c != il {
		iC = il
		goto a3
	}
	goto z
a6:
	pM = m.G1
	pN = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[137])))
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
	h9 = *(*int32)(unsafe.Add(a, uint32(px)+uint32(_consts[138])))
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
	h8 = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[138])))
	if c != h8 {
		ia = h8
		goto a7
	}
	goto B
ek:
	o7 = m.G1
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[138])))
	o9 = m.G5
	if o8 == o9 {
		goto B
	}
	goto a6
el:
	hQ = 0
	o5 = m.Env.PyObject_RichCompare(m, c, hJ, int32(2))
	a = m.M
	hR = Fn12499(m, o5)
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
	pp = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = pp
	du = Fn12437(m, X, b3, b4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = du
	Fn12422(m, bs)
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
	ps = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[131])))
	pt = m.G5
	dw = Fn12501(m, l2, ps, 3)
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
	ij = Fn12499(m, pK)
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
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = is + 10871
	pW = m.G17
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	pY = m.Env.PyErr_Format(m, pX, is+67147, b+208)
	a = m.M
	pZ = m.G5
	i = pZ
	j = ir
	k = 60
	goto b
fh:
	qb = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[137])))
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
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = p4
	b9 = Fn12437(m, Y, b7, b8)
	a = m.M
	Fn12422(m, bw)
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
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)+uint32(_consts[135])))
	dE = Fn12501(m, l2, p7, 8)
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
	iK = Fn12499(m, qo)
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
	rj = *(*int32)(unsafe.Add(a, uint32(ri)+uint32(_consts[139])))
	d1 = m.Env.PyObject_VectorcallMethod(m, rj, b+320, int32(-2147483647), bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = d1
	Fn12422(m, g)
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
	jv = Fn12505(m, C, bF)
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
	aJ = Fn12505(m, rf, bG)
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
	jM = Fn12437(m, aa, ci, ch)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = jM
	Fn12422(m, bJ)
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
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = je + 9441
	qZ = m.G17
	q0 = *(*int32)(unsafe.Add(a, uint32(qZ)))
	q1 = m.Env.PyErr_Format(m, q0, je+67147, b+240)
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
	jm = Fn12437(m, bE, jl, jk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = jm
	Fn12422(m, dS)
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
	dT = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[140])))
	ju = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < ju {
		bF = dT
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(dT))) = ju + 1
	q6 = m.G1
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[140])))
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
	dW = *(*int32)(unsafe.Add(a, uint32(rc)+uint32(_consts[140])))
	jC = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < jC {
		bG = dW
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(dW))) = jC + 1
	rd = m.G1
	re = *(*int32)(unsafe.Add(a, uint32(rd)+uint32(_consts[140])))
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
