//go:build !arm64 && !amd64

package p34

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p33"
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
	Fn780(m, m0+77630, x, m0+2244)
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
	mE = 29282
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = mD + mE
	rv = m.G34
	rw = *(*int32)(unsafe.Add(a, uint32(rv)))
	rx = m.Env.PyErr_Format(m, rw, mD+55781, b+32)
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
	Fn780(m, mz+77630, 1152, mz+2244)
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
	ir = 29282
dw:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = iq + ir
	pk = m.G34
	pl = *(*int32)(unsafe.Add(a, uint32(pk)))
	pm = m.Env.PyErr_Format(m, pl, iq+55781, b+112)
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
	n3 = m.Env.PyErr_Format(m, n2, n0+107006, b+80)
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
	gn = 29282
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gm + gn
	n4 = m.G34
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	n6 = m.Env.PyErr_Format(m, n5, gm+55781, b+96)
	a = m.M
	goto y
dC:
	gn = 107542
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
	ir = 107542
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
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kh + 29282
	qj = m.G34
	qk = *(*int32)(unsafe.Add(a, uint32(qj)))
	ql = m.Env.PyErr_Format(m, qk, kh+55781, b+48)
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
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kZ + 29282
	qI = m.G34
	qJ = *(*int32)(unsafe.Add(a, uint32(qI)))
	qK = m.Env.PyErr_Format(m, qJ, kZ+55781, b+64)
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
	rh = m.Env.PyErr_Format(m, rg, re+107006, b)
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
	mb = 29282
fF:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ma + mb
	ri = m.G34
	rj = *(*int32)(unsafe.Add(a, uint32(ri)))
	rk = m.Env.PyErr_Format(m, rj, ma+55781, b+16)
	a = m.M
	e8 = e4
	e9 = l9
	goto S
fE:
	mb = 107542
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
	mE = 107542
	goto cK
}
func Fn1098(m *base.Module, l0 int32) int32 {
	a := m.M
	var cw, ov, b, fz, fA, fB, ow, dZ, ox, bq, fC, fD, oy, oz, oA, fE int32
	var d0, ah, oB, oC, cx, cy, fF, fG, fH, fI, br, aV, fJ, fK, fL, c int32
	var fM, fN, fO, fP, fQ, d1, bs, oD, fR, oE, oF, oG, oH, oI, fS, fT int32
	var oJ, fU, oK, bt, aW, oL, cz, fV, oM, d2, oN, bu, fW, fX, oO, oP int32
	var oQ, fY, oR, d3, oS, bv, fZ, f0, oT, f1, f2, f3, f4, oU, f5, f6 int32
	var oV, d4, oW, bw, f7, f8, oX, oY, oZ, f9, o0, d5, o1, ai, o2, o3 int32
	var cA, cB, ga, gb, gc, gd, bx, aX, ge, gf, z, gg, gh, cC, gi, gj int32
	var gk, o4, aj, gl, o5, o6, gm, gn, cD, gp, o7, gq, cE, gr, gs, by int32
	var o8, o9, pa, pb, pc, d6, pd, gt, gu, pe, pf, pg, ph, bz, gv, bA int32
	var gw, bB, bC, gx, J, pi, gy, gz, d7, pj, d8, aY, bD, gA, gB, gC int32
	var cF, pk, pl, d9, gD, pm, pn, po, ea, gE, gF, gG, gH, gI, pp, pq int32
	var pr, ps, gJ, gK, gL, gM, gN, gO, bE, bF, bG, pt, gP, pu, gQ, pv int32
	var gR, gS, e, f, pw, px, py, pz, gT, gU, gV, cG, pA, pB, ak, cH int32
	var pC, gW, pD, gX, pE, pF, T, gY, gZ, pG, cI, g0, cJ, pH, pI, al int32
	var g1, pJ, pK, g2, pL, pM, pN, pO, pP, pQ, cK, cL, g3, g4, g5, g6 int32
	var bH, eb, g7, g8, aZ, g9, ha, hb, hc, hd, he, ec, hf, hg, a0, am int32
	var pR, ed, aA, pS, hh, ee, hi, ef, hj, pT, aB, E, K, hk, hl, pU int32
	var eg, pV, bI, hm, hn, pW, pX, pY, ho, eh, hp, an, pZ, p0, cM, cN int32
	var hq, hr, hs, ht, a1, bJ, hu, hv, A, hw, hx, ei, hy, hz, hA, hB int32
	var p1, p2, hC, hD, cO, hE, p3, hF, cP, hG, hH, bK, p4, p5, p6, p7 int32
	var ej, hI, hJ, p8, p9, qa, bL, hK, bM, hL, bN, bO, hM, L, hN, hO int32
	var ek, qb, el, ab, bP, hP, hQ, hR, qc, hS, hT, qd, qe, qf, qg, qh int32
	var hU, hV, hW, hX, hY, hZ, h0, h1, h2, ao, bQ, ap, h3, h4, h5, h6 int32
	var h7, h8, h9, ia, ib, ic, Q, cQ, id, ie, aq, ig, ih, ii, cR, ij int32
	var ik, cS, il, im, cT, in, io, ar, cU, ip, a2, iq, a3, ir, n, ac int32
	var is, qi, em, qj, bR, it, iu, qk, ql, qm, iv, en, aC, qn, iw, qo int32
	var ix, qp, qq, o, iy, iz, qr, qs, qt, qu, iA, qv, iB, eo, iC, ep int32
	var eq, iD, iE, er, iF, qw, bS, iG, es, et, iH, qx, iI, eu, a4, qy int32
	var qz, qA, cV, ev, iJ, ew, iK, qB, iL, ex, iM, qC, iN, bT, ey, qD int32
	var cW, iO, iP, iQ, qE, qF, cX, iR, iS, iT, iU, iV, iW, cY, iX, as int32
	var qG, ez, aD, qH, iY, eA, iZ, eB, i0, qI, aE, F, N, i1, i2, qJ int32
	var eC, qK, bU, i3, i4, qL, qM, qN, eD, eE, eF, at, qO, qP, cZ, c0 int32
	var i5, i6, i7, i8, a5, bV, i9, ja, B, jb, jc, c1, jd, je, jf, qQ int32
	var qR, jg, jh, c2, ji, qS, jj, c3, jk, jl, bW, qT, qU, qV, qW, eG int32
	var jm, jn, qX, qY, qZ, eH, bX, jo, bY, jp, eI, eJ, jq, jr, js, O int32
	var jt, ju, eK, q0, eL, au, bZ, jv, jw, jx, jy, q1, jz, jA, q2, q3 int32
	var q4, q5, q6, jB, jC, aF, aG, jD, jE, jF, jG, jH, jI, jJ, jK, jL int32
	var R, S, c4, jM, jN, jO, jP, jQ, jR, c5, jS, jT, av, eM, jU, a6 int32
	var jV, a7, jW, ad, p, jX, q7, eN, q8, b0, jY, jZ, q9, ra, rb, j0 int32
	var ae, rc, j1, rd, j2, re, rf, v, j3, j4, rg, rh, ri, rj, j5, rk int32
	var j6, eO, j7, eP, eQ, j8, j9, eR, ka, rl, b1, kb, eS, eT, kc, rm int32
	var kd, eU, a8, rn, ro, rp, c6, eV, ke, eW, kf, rq, kg, eX, kh, rr int32
	var ki, b2, eY, rs, c7, kj, kk, rt, ru, c8, kl, km, kn, ko, kp, kq int32
	var c9, kr, da, a9, w, ks, rv, kt, rw, rx, ry, rz, b3, eZ, ku, kv int32
	var rA, kw, rB, rC, rD, rE, rF, kx, rG, ky, rH, b4, kz, rI, kA, db int32
	var kB, kC, b5, aw, kD, rJ, e0, rK, b6, kE, kF, rL, rM, rN, kG, aH int32
	var kH, kI, kJ, kK, kL, rO, rP, rQ, rR, dc, kM, rS, e1, rT, b7, kN int32
	var kO, rU, rV, rW, kP, af, rX, rY, b8, b9, kQ, kR, e2, e3, kS, kT int32
	var ax, dd, aI, de, kU, ca, kV, kW, kX, kY, df, kZ, k0, k1, dg, k2 int32
	var k3, k4, dh, k5, k6, k7, di, k8, k9, la, lb, lc, ld, le, lf, lg int32
	var U, V, dj, lh, li, lj, dk, lk, ll, lm, dl, ln, lo, lp, dm, lq int32
	var lr, ls, lt, lu, lv, lw, cb, cc, W, X, Y, lx, dn, ly, lz, lA int32
	var lB, lC, lD, lE, ba, bb, bc, lF, do, lG, lH, lI, lJ, lK, lL, lM int32
	var lN, lO, d, i, rZ, dp, e4, e5, lP, r0, lQ, lR, lS, r1, r2, r3 int32
	var r4, r5, lT, r6, r7, r8, e6, lU, lV, r9, sa, lW, dq, lX, sb, lY int32
	var sc, sd, se, e7, dr, lZ, l1, sf, sg, sh, si, l2, l3, l4, ds, x int32
	var bd, sj, l5, e8, sk, sl, sm, sn, cd, e9, l6, l7, so, l8, sp, sq int32
	var sr, ss, st, l9, su, ma, sv, ce, mb, sw, mc, be, md, me, fa, fb int32
	var bf, mf, sx, fc, sy, cf, mg, mh, sz, sA, sB, mi, fd, cg, mj, mk int32
	var ml, mm, mn, mo, mp, mq, mr, ms, sC, fe, sD, dt, mt, mu, sE, sF int32
	var sG, mv, mw, sH, sI, mx, ff, my, bg, ag, fg, mz, mA, aJ, sJ, sK int32
	var sL, du, dv, mB, mC, mD, mE, mF, bh, ch, mG, C, mH, mI, mJ, mK int32
	var mL, mM, ci, mN, sM, sN, mO, mP, dw, mQ, sO, mR, dx, mS, mT, cj int32
	var sP, sQ, sR, sS, fh, mU, mV, sT, sU, sV, ck, mW, cl, mX, cm, cn int32
	var mY, P, mZ, m0, fi, sW, fj, bi, co, m1, m2, m3, fk, sX, m4, m5 int32
	var sY, sZ, s0, m6, s1, s2, m7, m8, m9, na, nb, nc, nd, ne, nf, D int32
	var cp, j, ng, nh, ni, nj, s3, nk, s4, nl, s5, s6, aK, nm, nn, s7 int32
	var s8, no, np, nq, nr, s9, dy, ta, dz, tb, tc, aL, cq, fl, td, te int32
	var ay, tf, ns, tg, nt, th, ti, Z, nu, nv, tj, tk, bj, bk, nw, nx int32
	var fm, fn, ny, nz, dA, aM, dB, cr, tl, tm, bl, nA, nB, fo, tn, nC int32
	var nD, nE, nF, nG, to, tp, aN, cs, fp, tq, tr, az, ts, nH, tt, nI int32
	var tu, tv, aa, nJ, nK, tw, tx, bm, bn, nL, nM, fq, fr, nN, nO, dC int32
	var aO, dD, ct, ty, tz, bo, nP, nQ, fs, tA, nR, nS, nT, nU, nV, nW int32
	var nX, cu, cv, tB, ft, nY, nZ, bp, fu, dE, n0, n1, tC, fv, n2, g int32
	var h, n3, aP, aQ, fw, G, H, I, fx, dF, dG, dH, dI, dJ, dK, dL int32
	var q, r, k, s, t, u, y, l, dM, n4, n5, dN, n6, n7, dO, n8 int32
	var n9, dP, oa, ob, dQ, oc, od, dR, oe, of, og, oh, oi, oj, ok, fy int32
	var dS, dT, dU, dV, dW, dX, ol, om, dY, aR, aS, aT, aU, on, oo, op int32
	var oq, or, os, ot, ou int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = pb, pg, pr, pO, p7, qa, qf, qF, qW, qZ, q4, ru, r5, sS, sV, s0
	cw = 0
	ov = m.G0
	b = ov - 256
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cw
	fz = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fz {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fz + 1
co:
	fA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fA
	fB = m.G1
	ow = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[0])))
	dZ = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[27])))
	ox = *(*int32)(unsafe.Add(a, uint32(dZ)+12))
	bq = m.Env.X_PyDict_GetItem_KnownHash(m, ow, dZ, ox)
	a = m.M
	if bq == fA {
		goto cp
	}
	fC = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fC {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = fC + 1
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bq
	ah = bq
cr:
	oB = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	oC = m.G32
	if oB == oC {
		goto cs
	}
	br = ah
	aV = 0
	fJ = -2147483648
	fK = b + 252
ct:
	fL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = fL
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aV
	c = Fn772(m, br, fK, fJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = c
	if aV == fL {
		goto B
	}
	fM = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fM {
		goto B
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fN
	if fN != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
B:
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fP {
		goto aP
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = fQ
	if fQ != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	if c != 0 {
		goto cu
	}
	d1 = fO
aQ:
	bs = 0
	dF = bs
	dG = d1
	dH = bs
	dI = bs
	dJ = bs
	dK = 1499
	dL = bs
C:
	q = dF
	r = l0
	k = dG
	s = dH
	t = dI
	u = dJ
	y = dK
	l = dL
b:
	dM = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if dM == 0 {
		goto D
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < n4 {
		goto D
	}
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = n5
	if n5 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
D:
	dN = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if dN == 0 {
		goto E
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < n6 {
		goto E
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = n7
	if n7 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
E:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if dO == 0 {
		goto F
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < n8 {
		goto F
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = n9
	if n9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
F:
	dP = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if dP == 0 {
		goto G
	}
	oa = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < oa {
		goto G
	}
	ob = oa + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = ob
	if ob != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
G:
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if dQ == 0 {
		goto H
	}
	oc = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < oc {
		goto H
	}
	od = oc + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = od
	if od != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
H:
	dR = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if dR == 0 {
		goto I
	}
	oe = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < oe {
		goto I
	}
	of = oe + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = of
	if of != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
I:
	if l == 0 {
		goto J
	}
	og = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < og {
		goto J
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = oh
	if oh != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
J:
	if k == 0 {
		goto K
	}
	oi = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < oi {
		goto K
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = oj
	if oj != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	ok = m.G1
	Fn780(m, ok+8817, y, ok+2244)
	a = m.M
	fy = 0
	if s == fy {
		dY = fy
		aR = q
		aS = r
		aT = t
		aU = u
		goto L
	}
	dS = fy
	dT = q
	dU = r
	dV = s
	dW = t
	dX = u
cv:
	ol = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < ol {
		dY = dS
		aR = dT
		aS = dU
		aT = dW
		aU = dX
		goto L
	}
	om = ol + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = om
	if om != 0 {
		dY = dS
		aR = dT
		aS = dU
		aT = dW
		aU = dX
		goto L
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
	dY = dS
	aR = dT
	aS = dU
	aT = dW
	aU = dX
L:
	if aT == 0 {
		goto M
	}
	on = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < on {
		goto M
	}
	oo = on + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = oo
	if oo != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
M:
	if aR == 0 {
		goto N
	}
	op = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < op {
		goto N
	}
	oq = op + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = oq
	if oq != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
N:
	if aU == 0 {
		goto O
	}
	or = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < or {
		goto O
	}
	os = or + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = os
	if os != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
O:
	if aS == 0 {
		goto P
	}
	ot = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ot {
		goto P
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ou
	if ou != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
P:
	m.G0 = b + 256
	return dY
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	oD = m.G5
	fR = *(*int32)(unsafe.Add(a, uint32(oD)))
	if 1073741823 < fR {
		goto cw
	}
	oE = m.G5
	*(*int32)(unsafe.Add(a, uint32(oE))) = fR + 1
cw:
	oF = m.G26
	if l0 == oF {
		goto aR
	}
	oG = m.G14
	if l0 == oG {
		goto aR
	}
	oH = m.G5
	if l0 != oH {
		goto cx
	}
aR:
	oI = m.G26
	fU = base.B2i32(l0 == oI)
cy:
	oK = m.G5
	if fU != 0 {
		goto cz
	}
	e = l0
	f = oK
aS:
	pw = m.G26
	if e == pw {
		goto aT
	}
	px = m.G14
	if e == px {
		goto aT
	}
	py = m.G5
	if e != py {
		goto cA
	}
aT:
	pz = m.G26
	gV = base.B2i32(e == pz)
cB:
	if gV != 0 {
		goto cC
	}
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cG
	pA = m.G1
	pB = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[14])))
	ak = Fn769(m, pB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ak
	cH = 1504
	if ak == cG {
		aP = cG
		aQ = cH
		goto g
	}
	pC = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[20])))
	pD = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	gX = *(*int32)(unsafe.Add(a, uint32(pD)+72))
	if gX == 0 {
		goto cD
	}
	pE = m.T0[gX].(func(*base.Module, int32, int32) int32)(m, ak, gW)
	a = m.M
	T = pE
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = T
	if T == 0 {
		aP = cG
		aQ = cH
		goto g
	}
	gY = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gY {
		goto aU
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gZ
	if gZ != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aU:
	pG = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[28])))
	g0 = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < g0 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = g0 + 1
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cI
	cJ = 0
	pH = m.G1
	pI = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[29])))
	al = m.Env.PyObject_VectorcallMethod(m, pI, b+248, int32(-2147483646), cJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = al
	Fn746(m, cI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cJ
	if al != 0 {
		goto cG
	}
	aP = cJ
	aQ = 1505
g:
	fw = 0
	q = fw
	r = e
	k = aP
	s = c
	t = f
	u = fw
	y = aQ
	l = fw
	goto b
cp:
	fD = m.Env.PyErr_Occurred(m)
	a = m.M
	if fD == 0 {
		goto aV
	}
	oy = m.G20
	oz = *(*int32)(unsafe.Add(a, uint32(oy)))
	oA = m.Env.PyErr_GivenExceptionMatches(m, fD, oz)
	a = m.M
	if oA != 0 {
		goto cH
	}
	fE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = fE
	d1 = fE
	goto aQ
aV:
	d0 = Fn783(m, dZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = d0
	if d0 != 0 {
		ah = d0
		goto cr
	}
	d1 = 0
	goto aQ
cH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aV
cs:
	cx = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	fF = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < fF {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = fF + 1
cI:
	fG = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < fG {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = fG + 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cy
	fH = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fH {
		goto aW
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fI
	if fI != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aW:
	br = cy
	aV = cx
	fJ = 1
	fK = b + 248
	goto ct
c:
	fx = 0
	dF = fx
	dG = G
	dH = c
	dI = H
	dJ = fx
	dK = I
	dL = fx
	goto C
cx:
	fS = 0
	fT = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	oJ = m.G5
	if fS <= fT {
		fU = fT
		goto cy
	}
	G = fS
	H = oJ
	I = 1501
	goto c
cz:
	bt = 0
	aW = Fn948(m, l0, bt, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aW
	oL = m.G5
	cz = 1501
	if aW == bt {
		G = bt
		H = oL
		I = cz
		goto c
	}
	fV = m.G1
	oM = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[0])))
	d2 = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[30])))
	oN = *(*int32)(unsafe.Add(a, uint32(d2)+12))
	bu = m.Env.X_PyDict_GetItem_KnownHash(m, oM, d2, oN)
	a = m.M
	if bu == 0 {
		goto cK
	}
	fW = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < fW {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = fW + 1
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bu
	bv = bu
cM:
	fZ = 0
	f0 = m.Env.PySequence_Contains(m, bv, aW)
	a = m.M
	oT = m.G5
	if f0 < fZ {
		G = fZ
		H = oT
		I = cz
		goto c
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < f1 {
		goto aX
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = f2
	if f2 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	f3 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < f3 {
		goto aY
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = f4
	if f4 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	oU = m.G5
	if f0 == 1 {
		goto cN
	}
	e = l0
	f = oU
	goto aS
cK:
	fX = m.Env.PyErr_Occurred(m)
	a = m.M
	if fX == 0 {
		goto aZ
	}
	oO = m.G20
	oP = *(*int32)(unsafe.Add(a, uint32(oO)))
	oQ = m.Env.PyErr_GivenExceptionMatches(m, fX, oP)
	a = m.M
	if oQ != 0 {
		goto cO
	}
	fY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = fY
	oR = m.G5
	G = fY
	H = oR
	I = cz
	goto c
aZ:
	d3 = Fn783(m, d2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = d3
	oS = m.G5
	if d3 == 0 {
		G = bt
		H = oS
		I = cz
		goto c
	}
	bv = d3
	goto cM
cO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aZ
cN:
	f5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = f5
	f6 = m.G1
	oV = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[0])))
	d4 = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[31])))
	oW = *(*int32)(unsafe.Add(a, uint32(d4)+12))
	bw = m.Env.X_PyDict_GetItem_KnownHash(m, oV, d4, oW)
	a = m.M
	if bw == f5 {
		goto cP
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < f7 {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = f7 + 1
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bw
	ai = bw
cR:
	o2 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	o3 = m.G32
	if o2 == o3 {
		goto cS
	}
	bx = ai
	aX = 0
	ge = b + 252
	gf = -2147483647
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aX
	z = Fn772(m, bx, ge, gf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = z
	if aX == 0 {
		goto Q
	}
	gg = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < gg {
		goto Q
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = gh
	if gh != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
Q:
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cC
	gi = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gi {
		goto a0
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = gj
	if gj != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
a0:
	gk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = gk
	o4 = m.G5
	aj = 1502
	if z == gk {
		G = cC
		H = o4
		I = aj
		goto c
	}
	gl = *(*int32)(unsafe.Add(a, uint32(z)+4))
	o5 = m.G13
	if gl == o5 {
		goto cU
	}
	o6 = m.G11
	if gl != o6 {
		goto cV
	}
	gm = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if gm != 2 {
		by = gm
		goto a1
	}
	gn = *(*int32)(unsafe.Add(a, uint32(z)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(gn)))
	gp = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < gp {
		gq = gn
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = gp + 1
	o7 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	gq = o7
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(gq)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < gr {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = gr + 1
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cE
	bB = cE
	bC = cD
a2:
	gx = *(*int32)(unsafe.Add(a, uint32(z)))
	if gx <= 1073741823 {
		goto cY
	}
	bE = b + 236
	bF = bB
	bG = bC
v:
	*(*int32)(unsafe.Add(a, uint32(bE))) = 0
	pt = m.G5
	gP = *(*int32)(unsafe.Add(a, uint32(pt)))
	if 1073741823 < gP {
		goto a3
	}
	pu = m.G5
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(pu))) = gQ
	if gQ != 0 {
		goto a3
	}
	pv = m.G5
	m.Env.X_Py_Dealloc(m, pv)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	gR = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gR {
		goto a4
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = gS
	if gS != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	e = bF
	f = bG
	goto aS
cP:
	f8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f8 == 0 {
		goto a5
	}
	oX = m.G20
	oY = *(*int32)(unsafe.Add(a, uint32(oX)))
	oZ = m.Env.PyErr_GivenExceptionMatches(m, f8, oY)
	a = m.M
	if oZ != 0 {
		goto cZ
	}
	f9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = f9
	o0 = m.G5
	G = f9
	H = o0
	I = 1502
	goto c
a5:
	d5 = Fn783(m, d4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = d5
	o1 = m.G5
	if d5 != 0 {
		ai = d5
		goto cR
	}
	G = 0
	H = o1
	I = 1502
	goto c
cZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a5
cS:
	cA = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	ga = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < ga {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = ga + 1
c0:
	gb = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < gb {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = gb + 1
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cB
	gc = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gc {
		goto a6
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gd
	if gd != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
a6:
	bx = cB
	aX = cA
	ge = b + 248
	gf = 2
	goto cT
a7:
	m.Env.X_Py_Dealloc(m, gO)
	a = m.M
	bE = gL
	bF = gM
	bG = gN
	goto v
cY:
	gJ = gx + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = gJ
	gK = b + 236
	if gJ != 0 {
		bE = gK
		bF = bB
		bG = bC
		goto v
	}
	gL = gK
	gM = bB
	gN = bC
	gO = z
	goto a7
cV:
	J = m.Env.PyObject_GetIter(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = J
	pi = m.G5
	if J == 0 {
		G = cC
		H = pi
		I = aj
		goto c
	}
	gy = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gy {
		goto a8
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = gz
	if gz != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
a8:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = d7
	pj = *(*int32)(unsafe.Add(a, uint32(J)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(pj)+112))
	aY = m.T0[d8].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = aY
	if aY == d7 {
		gA = d7
		goto c2
	}
	bD = m.T0[d8].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bD
	if bD != 0 {
		goto c3
	}
	gA = 1
c2:
	gB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gB {
		goto a9
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gC
	if gC != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
a9:
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cF
	pk = m.G5
	pl = Fn1035(m)
	a = m.M
	if pl == cF {
		goto c4
	}
	d9 = 0
	dF = d9
	dG = cF
	dH = c
	dI = pk
	dJ = d9
	dK = aj
	dL = d9
	goto C
c5:
	bz = *(*int32)(unsafe.Add(a, uint32(z)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bz
	gv = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gv {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = gv + 1
c6:
	bA = *(*int32)(unsafe.Add(a, uint32(z)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bA
	gw = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gw {
		bB = bA
		bC = bz
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = gw + 1
	bB = bA
	bC = bz
	goto a2
a1:
	if by < 3 {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 2
	o8 = m.G1
	o9 = m.G34
	pa = *(*int32)(unsafe.Add(a, uint32(o9)))
	pb = m.Env.PyErr_Format(m, pa, o8+107006, b+176)
	a = m.M
	pc = m.G5
	G = cC
	H = pc
	I = aj
	goto c
cU:
	gs = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if gs == 2 {
		goto c5
	}
	by = gs
	goto a1
c7:
	d6 = 0
	pd = m.G5
	if by < d6 {
		G = d6
		H = pd
		I = aj
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = by
	gt = m.G1
	if by == 1 {
		goto c8
	}
	gu = 29282
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = gt + gu
	pe = m.G34
	pf = *(*int32)(unsafe.Add(a, uint32(pe)))
	pg = m.Env.PyErr_Format(m, pf, gt+55781, b+192)
	a = m.M
	ph = m.G5
	G = d6
	H = ph
	I = aj
	goto c
c8:
	gu = 107542
	goto c9
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = gA
	gH = m.G1
	if aY != 0 {
		goto da
	}
	gI = 29282
db:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = gH + gI
	pp = m.G34
	pq = *(*int32)(unsafe.Add(a, uint32(pp)))
	pr = m.Env.PyErr_Format(m, pq, gH+55781, b+208)
	a = m.M
	ps = m.G5
	G = cF
	H = ps
	I = aj
	goto c
c3:
	gD = 0
	pm = m.T0[d8].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	pn = Fn1038(m, pm, 2)
	a = m.M
	po = m.G5
	if !(gD <= pn) {
		ea = 0
		dF = ea
		dG = gD
		dH = c
		dI = po
		dJ = ea
		dK = aj
		dL = ea
		goto C
	}
	gE = *(*int32)(unsafe.Add(a, uint32(J)))
	if !(gE <= 1073741823) {
		bE = b + 232
		bF = bD
		bG = aY
		goto v
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gF
	gG = b + 232
	if gF == 0 {
		gL = gG
		gM = bD
		gN = aY
		gO = J
		goto a7
	}
	bE = gG
	bF = bD
	bG = aY
	goto v
da:
	gI = 107542
	goto db
cA:
	gT = 0
	gU = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if gT <= gU {
		gV = gU
		goto cB
	}
	aP = gT
	aQ = 1503
	goto g
cC:
	a0 = b + 252
	am = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	pR = *(*int32)(unsafe.Add(a, uint32(am)+92))
	ed = pR
dc:
	aA = *(*int32)(unsafe.Add(a, uint32(ed)))
	if aA == 0 {
		goto dd
	}
	pS = m.G5
	if aA != pS {
		goto de
	}
dd:
	hh = *(*int32)(unsafe.Add(a, uint32(ed)+4))
	if hh != 0 {
		ed = hh
		goto dc
	}
	ee = 0
	aB = ee
	E = ee
	K = ee
df:
	hk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = hk
	hl = m.G1
	pU = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[0])))
	eg = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[32])))
	pV = *(*int32)(unsafe.Add(a, uint32(eg)+12))
	bI = m.Env.X_PyDict_GetItem_KnownHash(m, pU, eg, pV)
	a = m.M
	if bI == hk {
		goto dg
	}
	hm = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < hm {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = hm + 1
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bI
	an = bI
di:
	pZ = *(*int32)(unsafe.Add(a, uint32(an)+4))
	p0 = m.G32
	if pZ == p0 {
		goto dj
	}
	a1 = 0
	bJ = an
	hu = a0
	hv = -2147483647
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = a1
	A = Fn772(m, bJ, hu, hv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = A
	if a1 == 0 {
		goto R
	}
	hw = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < hw {
		goto R
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = hx
	if hx != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
R:
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ei
	hy = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < hy {
		goto ba
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = hz
	if hz != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
ba:
	hA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = hA
	if A == hA {
		Q = ei
		goto d
	}
	hB = *(*int32)(unsafe.Add(a, uint32(A)+4))
	p1 = m.G13
	if hB == p1 {
		goto dl
	}
	p2 = m.G11
	if hB != p2 {
		goto dm
	}
	hC = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if hC != 2 {
		bK = hC
		goto bb
	}
	hD = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(hD)))
	hE = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < hE {
		hF = hD
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = hE + 1
	p3 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	hF = p3
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(hF)+4))
	hG = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < hG {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = hG + 1
do:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cP
	bN = cO
	bO = cP
bc:
	hM = *(*int32)(unsafe.Add(a, uint32(A)))
	if hM <= 1073741823 {
		goto dp
	}
	ao = bN
	bQ = b + 236
	ap = bO
w:
	h3 = 0
	*(*int32)(unsafe.Add(a, uint32(bQ))) = h3
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = h3
	h4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < h4 {
		goto bd
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = h5
	if h5 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bd:
	h6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = h6
	if E == h6 {
		goto S
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < h7 {
		goto S
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = h8
	if h8 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
S:
	if aB == 0 {
		goto T
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < h9 {
		goto T
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ia
	if ia != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
T:
	if K == 0 {
		d = ao
		i = ap
		goto h
	}
	ib = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ib {
		d = ao
		i = ap
		goto h
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ic
	if ic != 0 {
		d = ao
		i = ap
		goto h
	}
	lN = ao
	lO = ap
dq:
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	d = lN
	i = lO
h:
	rZ = m.G5
	if f == rZ {
		goto be
	}
	dp = m.Env.PyList_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dp
	e4 = 0
	e5 = 1516
	if dp == e4 {
		g = e4
		h = e5
		goto a
	}
	lP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < lP {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = lP + 1
dr:
	r0 = *(*int32)(unsafe.Add(a, uint32(dp)+12))
	*(*int32)(unsafe.Add(a, uint32(r0))) = f
	lQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)+56))
	if lR == 0 {
		goto ds
	}
	lS = *(*int32)(unsafe.Add(a, uint32(lR)+8))
	if lS != 0 {
		goto dt
	}
ds:
	r1 = *(*int32)(unsafe.Add(a, uint32(lQ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r1
	r2 = m.G1
	r3 = m.G16
	r4 = *(*int32)(unsafe.Add(a, uint32(r3)))
	r5 = m.Env.PyErr_Format(m, r4, r2+10760, b+64)
	a = m.M
	g = e4
	h = e5
a:
	n3 = 0
	q = d
	r = i
	k = g
	s = c
	t = f
	u = n3
	y = h
	l = n3
	goto b
cD:
	pF = m.Env.PyObject_GetAttr(m, ak, gW)
	a = m.M
	T = pF
	goto cE
cG:
	g1 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	pJ = m.G33
	if g1 == pJ {
		goto du
	}
	pK = m.G5
	if al != pK {
		g2 = m.G1
		pL = *(*int32)(unsafe.Add(a, uint32(g1)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = g2 + 29556
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = pL
		pM = m.G16
		pN = *(*int32)(unsafe.Add(a, uint32(pM)))
		pO = m.Env.PyErr_Format(m, pN, g2+29047, b)
		a = m.M
		aP = cJ
		aQ = 1505
		goto g
	}
du:
	pP = *(*int32)(unsafe.Add(a, uint32(T)+4))
	pQ = m.G32
	if pP == pQ {
		goto dv
	}
	bH = T
	eb = 0
	g7 = b + 252
	g8 = -2147483647
dw:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = eb
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = al
	aZ = Fn772(m, bH, g7, g8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = aZ
	Fn746(m, eb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	g9 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < g9 {
		goto bf
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ha
	if ha != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
bf:
	hb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = hb
	hc = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < hc {
		goto bg
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = hd
	if hd != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
bg:
	he = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = he
	if aZ == he {
		aP = hb
		aQ = cH
		goto g
	}
	ec = 0
	Fn815(m, aZ, ec, ec)
	a = m.M
	hf = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < hf {
		goto bh
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = hg
	if hg != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	aP = ec
	aQ = cH
	goto g
dv:
	cK = *(*int32)(unsafe.Add(a, uint32(T)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(T)+8))
	g3 = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < g3 {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = g3 + 1
dx:
	g4 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < g4 {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = g4 + 1
dy:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cL
	g5 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < g5 {
		goto bi
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = g6
	if g6 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bi:
	bH = cL
	eb = cK
	g7 = b + 248
	g8 = 2
	goto dw
de:
	hi = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < hi {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = hi + 1
dz:
	ef = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	hj = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < hj {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(ef))) = hj + 1
dA:
	pT = m.Env.PyException_GetTraceback(m, aA)
	a = m.M
	aB = aA
	E = ef
	K = pT
	goto df
j:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if cR == 0 {
		goto U
	}
	ij = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < ij {
		goto U
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = ik
	if ik != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
U:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if cS == 0 {
		goto V
	}
	il = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < il {
		goto V
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = im
	if im != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
V:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if cT == 0 {
		goto W
	}
	in = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < in {
		goto W
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = io
	if io != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
W:
	ar = *(*int32)(unsafe.Add(a, uint32(am)+88))
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(am)+88)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ar
	if ar != 0 {
		goto dB
	}
	ip = 0
	n = ip
	ac = ip
X:
	is = m.G1
	qi = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[0])))
	em = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[14])))
	qj = *(*int32)(unsafe.Add(a, uint32(em)+12))
	bR = m.Env.X_PyDict_GetItem_KnownHash(m, qi, em, qj)
	a = m.M
	if bR == 0 {
		goto dC
	}
	it = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < it {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = it + 1
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bR
	aC = bR
dE:
	qn = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[20])))
	qo = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	ix = *(*int32)(unsafe.Add(a, uint32(qo)+72))
	if ix == 0 {
		goto dF
	}
	qp = m.T0[ix].(func(*base.Module, int32, int32) int32)(m, aC, iw)
	a = m.M
	o = qp
dG:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = o
	if o == 0 {
		goto bj
	}
	iy = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < iy {
		goto bk
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = iz
	if iz != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	if n == o {
		cW = 1
		goto Y
	}
	qr = *(*int32)(unsafe.Add(a, uint32(n)+4))
	qs = *(*int32)(unsafe.Add(a, uint32(qr)+84))
	if -1 < qs {
		goto Z
	}
	qt = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if qt&64 == 0 {
		goto Z
	}
	qu = *(*int32)(unsafe.Add(a, uint32(o)+4))
	iA = *(*int32)(unsafe.Add(a, uint32(qu)+84))
	if -1 < iA {
		goto bl
	}
	qv = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if qv&64 == 0 {
		goto bl
	}
	iB = 1
	if n == o {
		bS = iB
		goto k
	}
	eo = *(*int32)(unsafe.Add(a, uint32(n)+172))
	if eo == 0 {
		goto dH
	}
	iC = *(*int32)(unsafe.Add(a, uint32(eo)+8))
	if 1 <= iC {
		goto dI
	}
	iG = 0
dJ:
	cW = iG
Y:
	iO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < iO {
		goto bm
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = iP
	if iP != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bm:
	iQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = iQ
	if ar == iQ {
		goto bn
	}
	qE = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	if qE == ac {
		goto bn
	}
	qF = m.Env.PyException_SetTraceback(m, ar, ac)
	a = m.M
bn:
	cX = *(*int32)(unsafe.Add(a, uint32(am)+88))
	*(*int32)(unsafe.Add(a, uint32(am)+88)) = ar
	if cX == 0 {
		goto aa
	}
	iR = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < iR {
		goto aa
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = iS
	if iS != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
aa:
	if n == 0 {
		goto ab
	}
	iT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < iT {
		goto ab
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = iU
	if iU != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ab:
	if ac == 0 {
		goto ac
	}
	iV = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < iV {
		goto ac
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = iW
	if iW != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ac:
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cY
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cY
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cY
	if cW != 0 {
		goto dK
	}
	ba = cY
	bb = 1507
	bc = 0
l:
	lF = *(*int32)(unsafe.Add(a, uint32(am)+92))
	do = *(*int32)(unsafe.Add(a, uint32(lF)))
	*(*int32)(unsafe.Add(a, uint32(lF))) = aB
	if do == 0 {
		goto ad
	}
	lG = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < lG {
		goto ad
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = lH
	if lH != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
ad:
	if E == 0 {
		goto ae
	}
	lI = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < lI {
		goto ae
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = lJ
	if lJ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ae:
	lK = 0
	if K == lK {
		goto af
	}
	lL = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < lL {
		goto af
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = lM
	if lM != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
af:
	q = 0
	r = e
	k = ba
	s = c
	t = f
	u = lK
	y = bb
	l = bc
	goto b
m:
	ig = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ig
	if aq == ig {
		goto j
	}
	ih = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ih {
		goto j
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ii
	if ii != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	goto j
d:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if cQ == 0 {
		aq = Q
		goto m
	}
	id = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < id {
		aq = Q
		goto m
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = ie
	if ie != 0 {
		aq = Q
		goto m
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
	aq = Q
	goto m
dg:
	hn = m.Env.PyErr_Occurred(m)
	a = m.M
	if hn == 0 {
		goto bo
	}
	pW = m.G20
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	pY = m.Env.PyErr_GivenExceptionMatches(m, hn, pX)
	a = m.M
	if pY != 0 {
		goto dL
	}
	ho = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ho
	Q = ho
	goto d
bo:
	eh = Fn783(m, eg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = eh
	hp = 0
	if eh == hp {
		Q = hp
		goto d
	}
	an = eh
	goto di
dL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bo
dj:
	cM = *(*int32)(unsafe.Add(a, uint32(an)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(an)+8))
	hq = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < hq {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = hq + 1
dM:
	hr = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < hr {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = hr + 1
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cN
	hs = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hs {
		goto bp
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ht
	if ht != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bp:
	a1 = cM
	bJ = cN
	hu = b + 248
	hv = 2
	goto dk
bq:
	m.Env.X_Py_Dealloc(m, h1)
	a = m.M
	ao = hZ
	bQ = h0
	ap = h2
	goto w
dp:
	hX = hM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = hX
	hY = b + 236
	if hX != 0 {
		ao = bN
		bQ = hY
		ap = bO
		goto w
	}
	hZ = bN
	h0 = hY
	h1 = A
	h2 = bO
	goto bq
dm:
	L = m.Env.PyObject_GetIter(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = L
	if L != 0 {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	goto j
dP:
	bL = *(*int32)(unsafe.Add(a, uint32(A)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bL
	hK = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < hK {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = hK + 1
dQ:
	bM = *(*int32)(unsafe.Add(a, uint32(A)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bM
	hL = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hL {
		bN = bL
		bO = bM
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = hL + 1
	bN = bL
	bO = bM
	goto bc
bb:
	if bK < 3 {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 2
	p4 = m.G1
	p5 = m.G34
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)))
	p7 = m.Env.PyErr_Format(m, p6, p4+107006, b+128)
	a = m.M
	Q = ei
	goto d
dl:
	hH = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if hH == 2 {
		goto dP
	}
	bK = hH
	goto bb
dR:
	ej = 0
	if bK < ej {
		Q = ej
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bK
	hI = m.G1
	if bK == 1 {
		goto dS
	}
	hJ = 29282
dT:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = hI + hJ
	p8 = m.G34
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)))
	qa = m.Env.PyErr_Format(m, p9, hI+55781, b+144)
	a = m.M
	Q = ej
	goto d
dS:
	hJ = 107542
	goto dT
dO:
	hN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < hN {
		goto br
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = hO
	if hO != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
br:
	ek = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ek
	qb = *(*int32)(unsafe.Add(a, uint32(L)+4))
	el = *(*int32)(unsafe.Add(a, uint32(qb)+112))
	ab = m.T0[el].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ab
	if ab == ek {
		hP = ek
		goto dU
	}
	bP = m.T0[el].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bP
	if bP != 0 {
		goto dV
	}
	hP = 1
dU:
	hQ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hQ {
		goto bs
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = hR
	if hR != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	qc = Fn1035(m)
	a = m.M
	if qc != 0 {
		aq = ab
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = hP
	hS = m.G1
	if ab != 0 {
		goto dW
	}
	hT = 29282
dX:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hS + hT
	qd = m.G34
	qe = *(*int32)(unsafe.Add(a, uint32(qd)))
	qf = m.Env.PyErr_Format(m, qe, hS+55781, b+160)
	a = m.M
	Q = ab
	goto d
dV:
	qg = m.T0[el].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	qh = Fn1038(m, qg, 2)
	a = m.M
	if qh < 0 {
		Q = ab
		goto d
	}
	hU = *(*int32)(unsafe.Add(a, uint32(L)))
	if hU <= 1073741823 {
		goto dY
	}
	ao = ab
	bQ = b + 244
	ap = bP
	goto w
dW:
	hT = 107542
	goto dX
dY:
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = hV
	hW = b + 244
	if hV == 0 {
		hZ = ab
		h0 = hW
		h1 = L
		h2 = bP
		goto bq
	}
	ao = ab
	bQ = hW
	ap = bP
	goto w
dB:
	a2 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = a2
	iq = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < iq {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = iq + 1
dZ:
	a3 = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = a3
	if a3 == 0 {
		n = a2
		ac = 0
		goto X
	}
	ir = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ir {
		n = a2
		ac = a3
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = ir + 1
	n = a2
	ac = a3
	goto X
bt:
	ba = lE
	bb = 1508
	bc = 0
	goto l
bj:
	lE = 0
	goto bt
dC:
	iu = m.Env.PyErr_Occurred(m)
	a = m.M
	if iu == 0 {
		goto bu
	}
	qk = m.G20
	ql = *(*int32)(unsafe.Add(a, uint32(qk)))
	qm = m.Env.PyErr_GivenExceptionMatches(m, iu, ql)
	a = m.M
	if qm != 0 {
		goto d0
	}
	iv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = iv
	lE = iv
	goto bt
bu:
	en = Fn783(m, em)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = en
	if en == 0 {
		goto bj
	}
	aC = en
	goto dE
d0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bu
dF:
	qq = m.Env.PyObject_GetAttr(m, aC, iw)
	a = m.M
	o = qq
	goto dG
Z:
	qD = m.Env.PyErr_GivenExceptionMatches(m, n, o)
	a = m.M
	cW = qD
	goto Y
bl:
	if iA&67108864 == 0 {
		goto Z
	}
	es = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if 1 <= es {
		goto d1
	}
	ey = 0
bv:
	cW = ey
	goto Y
k:
	iG = bS
	goto dJ
dH:
	er = n
d2:
	if er == 0 {
		goto d3
	}
	iF = *(*int32)(unsafe.Add(a, uint32(er)+128))
	if iF != o {
		er = iF
		goto d2
	}
	bS = iB
	goto k
dI:
	ep = eo + 16
	eq = iC + -1
d4:
	iD = *(*int32)(unsafe.Add(a, uint32(ep)))
	iE = base.B2i32(iD == o)
	if iD == o {
		bS = iE
		goto k
	}
	if eq != 0 {
		ep = ep + 4
		eq = eq + -1
		goto d4
	}
	bS = iE
	goto k
d3:
	qw = m.G23
	bS = base.B2i32(o == qw)
	goto k
d1:
	et = o + 16
	iH = es
d5:
	qx = *(*int32)(unsafe.Add(a, uint32(et)))
	if n == qx {
		goto d6
	}
	iI = iH + -1
	if iI != 0 {
		et = et + 4
		iH = iI
		goto d5
	}
	eu = 0
d7:
	a4 = *(*int32)(unsafe.Add(a, uint32(o+16+eu<<2)))
	qy = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	qz = *(*int32)(unsafe.Add(a, uint32(qy)+84))
	if -1 < qz {
		goto n
	}
	qA = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+87)))
	if qA&64 == 0 {
		goto n
	}
	cV = 1
	if n == a4 {
		bT = cV
		goto o
	}
	ev = *(*int32)(unsafe.Add(a, uint32(n)+172))
	if ev == 0 {
		goto d8
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(ev)+8))
	if iJ < 1 {
		goto n
	}
	ew = ev + 16
	iK = iJ
d9:
	qB = *(*int32)(unsafe.Add(a, uint32(ew)))
	if qB == a4 {
		bT = cV
		goto o
	}
	iL = iK + -1
	if iL == 0 {
		goto n
	}
	ew = ew + 4
	iK = iL
	goto d9
d6:
	ey = 1
	goto bv
o:
	ey = bT
	goto bv
ea:
	bT = 0
	goto o
n:
	iN = eu + 1
	if iN != es {
		eu = iN
		goto d7
	}
	goto ea
d8:
	ex = n
eb:
	if ex == 0 {
		goto ec
	}
	iM = *(*int32)(unsafe.Add(a, uint32(ex)+128))
	if iM != a4 {
		ex = iM
		goto eb
	}
	bT = cV
	goto o
ec:
	qC = m.G23
	if a4 == qC {
		bT = cV
		goto o
	}
	goto n
dK:
	iX = m.G1
	Fn780(m, iX+8817, 1507, iX+2244)
	a = m.M
	Fn941(m, am, b+240, b+232, b+236)
	a = m.M
	as = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	qG = *(*int32)(unsafe.Add(a, uint32(as)+92))
	ez = qG
ed:
	aD = *(*int32)(unsafe.Add(a, uint32(ez)))
	if aD == 0 {
		goto ee
	}
	qH = m.G5
	if aD != qH {
		goto ef
	}
ee:
	iY = *(*int32)(unsafe.Add(a, uint32(ez)+4))
	if iY != 0 {
		ez = iY
		goto ed
	}
	eA = 0
	aE = eA
	F = eA
	N = eA
eg:
	i1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = i1
	i2 = m.G1
	qJ = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[0])))
	eC = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[33])))
	qK = *(*int32)(unsafe.Add(a, uint32(eC)+12))
	bU = m.Env.X_PyDict_GetItem_KnownHash(m, qJ, eC, qK)
	a = m.M
	if bU == i1 {
		goto eh
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < i3 {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = i3 + 1
ei:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bU
	at = bU
ej:
	qO = *(*int32)(unsafe.Add(a, uint32(at)+4))
	qP = m.G32
	if qO == qP {
		goto ek
	}
	a5 = 0
	bV = at
	i9 = a0
	ja = -2147483647
el:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = a5
	B = Fn772(m, bV, i9, ja)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = B
	if a5 == 0 {
		goto ag
	}
	jb = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < jb {
		goto ag
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = jc
	if jc != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
ag:
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = c1
	jd = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < jd {
		goto bw
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = je
	if je != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
bw:
	if B == 0 {
		eH = c1
		goto ah
	}
	jf = *(*int32)(unsafe.Add(a, uint32(B)+4))
	qQ = m.G13
	if jf == qQ {
		goto em
	}
	qR = m.G11
	if jf != qR {
		goto en
	}
	jg = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if jg != 2 {
		bW = jg
		goto bx
	}
	jh = *(*int32)(unsafe.Add(a, uint32(B)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(jh)))
	ji = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < ji {
		jj = jh
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = ji + 1
	qS = *(*int32)(unsafe.Add(a, uint32(B)+12))
	jj = qS
eo:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(jj)+4))
	jk = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < jk {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = jk + 1
ep:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = c3
	eI = c2
	eJ = c3
by:
	jq = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < jq {
		goto bz
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = jr
	if jr != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = 0
	aF = eI
	aG = eJ
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 0
	jD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < jD {
		goto bA
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = jE
	if jE != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bA:
	jF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = jF
	if F == jF {
		goto aj
	}
	jG = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < jG {
		goto aj
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = jH
	if jH != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aj:
	if aE == 0 {
		goto ak
	}
	jI = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < jI {
		goto ak
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = jJ
	if jJ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
ak:
	if N == 0 {
		U = aF
		V = aG
		goto i
	}
	jK = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < jK {
		U = aF
		V = aG
		goto i
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = jL
	if jL == 0 {
		lf = aF
		lg = aG
		goto bB
	}
	U = aF
	V = aG
i:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if dj == 0 {
		goto al
	}
	lh = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < lh {
		goto al
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = li
	if li != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
al:
	lj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = lj
	dk = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if dk == lj {
		goto am
	}
	lk = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < lk {
		goto am
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = ll
	if ll != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
am:
	lm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = lm
	dl = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if dl == lm {
		goto an
	}
	ln = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < ln {
		goto an
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = lo
	if lo != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
an:
	lp = *(*int32)(unsafe.Add(a, uint32(am)+92))
	dm = *(*int32)(unsafe.Add(a, uint32(lp)))
	*(*int32)(unsafe.Add(a, uint32(lp))) = aB
	lq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = lq
	if dm == lq {
		goto ao
	}
	lr = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < lr {
		goto ao
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = ls
	if ls != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
ao:
	if E == 0 {
		goto ap
	}
	lt = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < lt {
		goto ap
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = lu
	if lu != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ap:
	if K == 0 {
		d = U
		i = V
		goto h
	}
	lv = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < lv {
		d = U
		i = V
		goto h
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = lw
	if lw == 0 {
		lN = U
		lO = V
		goto dq
	}
	d = U
	i = V
	goto h
ef:
	iZ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < iZ {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = iZ + 1
eq:
	eB = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	i0 = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < i0 {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(eB))) = i0 + 1
er:
	qI = m.Env.PyException_GetTraceback(m, aD)
	a = m.M
	aE = aD
	F = eB
	N = qI
	goto eg
f:
	lx = *(*int32)(unsafe.Add(a, uint32(as)+92))
	dn = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(lx))) = aE
	if dn == 0 {
		goto aq
	}
	ly = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < ly {
		goto aq
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = lz
	if lz != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
aq:
	if F == 0 {
		goto ar
	}
	lA = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < lA {
		goto ar
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = lB
	if lB != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ar:
	if N == 0 {
		ba = W
		bb = X
		bc = Y
		goto l
	}
	lC = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < lC {
		ba = W
		bb = X
		bc = Y
		goto l
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = lD
	if lD != 0 {
		ba = W
		bb = X
		bc = Y
		goto l
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	ba = W
	bb = X
	bc = Y
	goto l
p:
	W = cb
	X = cc
	Y = 0
	goto f
bC:
	cb = 0
	cc = 1511
	goto p
as:
	cb = 0
	cc = 1514
	goto p
bB:
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	U = lf
	V = lg
	goto i
e:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if c4 == 0 {
		goto at
	}
	jM = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < jM {
		goto at
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = jN
	if jN != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
at:
	if R == 0 {
		goto au
	}
	jO = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < jO {
		goto au
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = jP
	if jP != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
au:
	if S == 0 {
		goto av
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < jQ {
		goto av
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = jR
	if jR != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
av:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if c5 == 0 {
		goto aw
	}
	jS = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < jS {
		goto aw
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = jT
	if jT != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
aw:
	av = *(*int32)(unsafe.Add(a, uint32(as)+88))
	eM = 0
	*(*int32)(unsafe.Add(a, uint32(as)+88)) = eM
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = eM
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = eM
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = av
	if av != 0 {
		goto es
	}
	jU = 0
	ad = jU
	p = jU
ax:
	jX = m.G1
	q7 = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[0])))
	eN = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[14])))
	q8 = *(*int32)(unsafe.Add(a, uint32(eN)+12))
	b0 = m.Env.X_PyDict_GetItem_KnownHash(m, q7, eN, q8)
	a = m.M
	if b0 == 0 {
		goto et
	}
	jY = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < jY {
		ae = b0
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = jY + 1
	ae = b0
bD:
	rc = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(rc)+uint32(_consts[20])))
	rd = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	j2 = *(*int32)(unsafe.Add(a, uint32(rd)+72))
	if j2 == 0 {
		goto eu
	}
	re = m.T0[j2].(func(*base.Module, int32, int32) int32)(m, ae, j1)
	a = m.M
	v = re
ev:
	if v != 0 {
		goto ew
	}
	W = 0
	X = 1511
	Y = ae
	goto f
eh:
	i4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i4 == 0 {
		goto bE
	}
	qL = m.G20
	qM = *(*int32)(unsafe.Add(a, uint32(qL)))
	qN = m.Env.PyErr_GivenExceptionMatches(m, i4, qM)
	a = m.M
	if qN != 0 {
		goto ex
	}
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = eD
	R = eD
	S = eD
	goto e
bE:
	eE = Fn783(m, eC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = eE
	eF = 0
	if eE == eF {
		R = eF
		S = eF
		goto e
	}
	at = eE
	goto ej
ex:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bE
ek:
	cZ = *(*int32)(unsafe.Add(a, uint32(at)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(at)+8))
	i5 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < i5 {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = i5 + 1
ey:
	i6 = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < i6 {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = i6 + 1
ez:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = c0
	i7 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < i7 {
		goto bF
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = i8
	if i8 != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bF:
	a5 = cZ
	bV = c0
	i9 = b + 248
	ja = 2
	goto el
en:
	js = 0
	O = m.Env.PyObject_GetIter(m, B)
	a = m.M
	if O == js {
		R = c1
		S = js
		goto e
	}
	jt = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < jt {
		goto bG
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ju
	if ju != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bG:
	eK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = eK
	q0 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(q0)+112))
	au = m.T0[eL].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	if au == eK {
		jv = eK
		goto eA
	}
	bZ = m.T0[eL].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bZ
	if bZ != 0 {
		goto eB
	}
	jv = 1
eA:
	jw = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < jw {
		goto bH
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = jx
	if jx != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bH:
	jy = 0
	q1 = Fn1035(m)
	a = m.M
	if q1 != 0 {
		R = au
		S = jy
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = jv
	jz = m.G1
	if au != 0 {
		goto eC
	}
	jA = 29282
eD:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = jz + jA
	q2 = m.G34
	q3 = *(*int32)(unsafe.Add(a, uint32(q2)))
	q4 = m.Env.PyErr_Format(m, q3, jz+55781, b+112)
	a = m.M
	R = au
	S = jy
	goto e
eE:
	bX = *(*int32)(unsafe.Add(a, uint32(B)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bX
	jo = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < jo {
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = jo + 1
eF:
	bY = *(*int32)(unsafe.Add(a, uint32(B)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bY
	jp = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < jp {
		eI = bX
		eJ = bY
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = jp + 1
	eI = bX
	eJ = bY
	goto by
ah:
	R = eH
	S = 0
	goto e
bx:
	if bW < 3 {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	qT = m.G1
	qU = m.G34
	qV = *(*int32)(unsafe.Add(a, uint32(qU)))
	qW = m.Env.PyErr_Format(m, qV, qT+107006, b+80)
	a = m.M
	R = c1
	S = 0
	goto e
em:
	jl = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if jl == 2 {
		goto eE
	}
	bW = jl
	goto bx
eG:
	eG = 0
	if bW < eG {
		eH = eG
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bW
	jm = m.G1
	if bW == 1 {
		goto eH
	}
	jn = 29282
eI:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = jm + jn
	qX = m.G34
	qY = *(*int32)(unsafe.Add(a, uint32(qX)))
	qZ = m.Env.PyErr_Format(m, qY, jm+55781, b+96)
	a = m.M
	eH = eG
	goto ah
eH:
	jn = 107542
	goto eI
eB:
	q5 = m.T0[eL].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	q6 = Fn1038(m, q5, 2)
	a = m.M
	if 0 <= q6 {
		goto eJ
	}
	R = au
	S = O
	goto e
eC:
	jA = 107542
	goto eD
eJ:
	jB = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < jB {
		aF = au
		aG = bZ
		goto ai
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = jC
	if jC != 0 {
		aF = au
		aG = bZ
		goto ai
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	aF = au
	aG = bZ
	goto ai
es:
	a6 = *(*int32)(unsafe.Add(a, uint32(av)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = a6
	jV = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < jV {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = jV + 1
eK:
	a7 = *(*int32)(unsafe.Add(a, uint32(av)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = a7
	if a7 == 0 {
		ad = 0
		p = a6
		goto ax
	}
	jW = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < jW {
		ad = a7
		p = a6
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = jW + 1
	ad = a7
	p = a6
	goto ax
et:
	jZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if jZ == 0 {
		goto eL
	}
	q9 = m.G20
	ra = *(*int32)(unsafe.Add(a, uint32(q9)))
	rb = m.Env.PyErr_GivenExceptionMatches(m, jZ, ra)
	a = m.M
	if rb == 0 {
		goto bC
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eL:
	j0 = Fn783(m, eN)
	a = m.M
	if j0 == 0 {
		goto bC
	}
	ae = j0
	goto bD
eu:
	rf = m.Env.PyObject_GetAttr(m, ae, j1)
	a = m.M
	v = rf
	goto ev
ew:
	j3 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < j3 {
		goto bI
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = j4
	if j4 != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bI:
	if p == v {
		c7 = 1
		goto ay
	}
	rg = *(*int32)(unsafe.Add(a, uint32(p)+4))
	rh = *(*int32)(unsafe.Add(a, uint32(rg)+84))
	if -1 < rh {
		goto az
	}
	ri = int32(*(*uint8)(unsafe.Add(a, uint32(p)+87)))
	if ri&64 == 0 {
		goto az
	}
	rj = *(*int32)(unsafe.Add(a, uint32(v)+4))
	j5 = *(*int32)(unsafe.Add(a, uint32(rj)+84))
	if -1 < j5 {
		goto bJ
	}
	rk = int32(*(*uint8)(unsafe.Add(a, uint32(v)+87)))
	if rk&64 == 0 {
		goto bJ
	}
	j6 = 1
	if p == v {
		b1 = j6
		goto q
	}
	eO = *(*int32)(unsafe.Add(a, uint32(p)+172))
	if eO == 0 {
		goto eM
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(eO)+8))
	if 1 <= j7 {
		goto eN
	}
	kb = 0
eO:
	c7 = kb
ay:
	kj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < kj {
		goto bK
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = kk
	if kk != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bK:
	if av == 0 {
		goto bL
	}
	rt = *(*int32)(unsafe.Add(a, uint32(av)+20))
	if rt == ad {
		goto bL
	}
	ru = m.Env.PyException_SetTraceback(m, av, ad)
	a = m.M
bL:
	c8 = *(*int32)(unsafe.Add(a, uint32(as)+88))
	*(*int32)(unsafe.Add(a, uint32(as)+88)) = av
	if c8 == 0 {
		goto aA
	}
	kl = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < kl {
		goto aA
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = km
	if km != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
aA:
	if p == 0 {
		goto aB
	}
	kn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < kn {
		goto aB
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ko
	if ko != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aB:
	if ad == 0 {
		goto aC
	}
	kp = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < kp {
		goto aC
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = kq
	if kq != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aC:
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = c9
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = c9
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = c9
	if c7 != 0 {
		goto eP
	}
	cb = c9
	cc = 1510
	goto p
az:
	rs = m.Env.PyErr_GivenExceptionMatches(m, p, v)
	a = m.M
	c7 = rs
	goto ay
bJ:
	if j5&67108864 == 0 {
		goto az
	}
	eS = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 1 <= eS {
		goto eQ
	}
	eY = 0
bM:
	c7 = eY
	goto ay
q:
	kb = b1
	goto eO
eM:
	eR = p
eR:
	if eR == 0 {
		goto eS
	}
	ka = *(*int32)(unsafe.Add(a, uint32(eR)+128))
	if ka != v {
		eR = ka
		goto eR
	}
	b1 = j6
	goto q
eN:
	eP = eO + 16
	eQ = j7 + -1
eT:
	j8 = *(*int32)(unsafe.Add(a, uint32(eP)))
	j9 = base.B2i32(j8 == v)
	if j8 == v {
		b1 = j9
		goto q
	}
	if eQ != 0 {
		eP = eP + 4
		eQ = eQ + -1
		goto eT
	}
	b1 = j9
	goto q
eS:
	rl = m.G23
	b1 = base.B2i32(v == rl)
	goto q
eQ:
	eT = v + 16
	kc = eS
eU:
	rm = *(*int32)(unsafe.Add(a, uint32(eT)))
	if p == rm {
		goto eV
	}
	kd = kc + -1
	if kd != 0 {
		eT = eT + 4
		kc = kd
		goto eU
	}
	eU = 0
eW:
	a8 = *(*int32)(unsafe.Add(a, uint32(v+16+eU<<2)))
	rn = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	ro = *(*int32)(unsafe.Add(a, uint32(rn)+84))
	if -1 < ro {
		goto r
	}
	rp = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+87)))
	if rp&64 == 0 {
		goto r
	}
	c6 = 1
	if p == a8 {
		b2 = c6
		goto s
	}
	eV = *(*int32)(unsafe.Add(a, uint32(p)+172))
	if eV == 0 {
		goto eX
	}
	ke = *(*int32)(unsafe.Add(a, uint32(eV)+8))
	if ke < 1 {
		goto r
	}
	eW = eV + 16
	kf = ke
eY:
	rq = *(*int32)(unsafe.Add(a, uint32(eW)))
	if rq == a8 {
		b2 = c6
		goto s
	}
	kg = kf + -1
	if kg == 0 {
		goto r
	}
	eW = eW + 4
	kf = kg
	goto eY
eV:
	eY = 1
	goto bM
s:
	eY = b2
	goto bM
eZ:
	b2 = 0
	goto s
r:
	ki = eU + 1
	if ki != eS {
		eU = ki
		goto eW
	}
	goto eZ
eX:
	eX = p
e0:
	if eX == 0 {
		goto e1
	}
	kh = *(*int32)(unsafe.Add(a, uint32(eX)+128))
	if kh != a8 {
		eX = kh
		goto e0
	}
	b2 = c6
	goto s
e1:
	rr = m.G23
	if a8 == rr {
		b2 = c6
		goto s
	}
	goto r
eP:
	kr = m.G1
	Fn780(m, kr+8817, 1510, kr+2244)
	a = m.M
	Fn941(m, as, b+224, b+244, b+228)
	a = m.M
	da = 0
	a9 = 1512
	w = Fn948(m, e, da, da)
	a = m.M
	if w == da {
		cb = da
		cc = a9
		goto p
	}
	ks = 0
	rv = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[34])))
	if w == kt {
		db = ks
		goto aD
	}
	rw = m.G5
	if w == rw {
		goto bN
	}
	rx = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ry = m.G33
	if rx != ry {
		goto e2
	}
	rz = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if rz != 1 {
		goto bN
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	eZ = b3 & 32
	ku = int32(uint32(b3)>>2) & 7
	if ku == 1 {
		goto e3
	}
	if ku != 2 {
		goto e4
	}
	if eZ == 0 {
		goto e5
	}
	if b3&64 != 0 {
		goto e6
	}
	kv = 28
e7:
	rA = int32(*(*uint16)(unsafe.Add(a, uint32(w+kv))))
	b4 = rA
x:
	if b4 == 92 {
		db = ks
		goto aD
	}
bN:
	db = 1
aD:
	kB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < kB {
		goto bO
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = kC
	if kC != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bO:
	if db == 0 {
		goto bP
	}
	b5 = 0
	aw = Fn948(m, e, b5, b5)
	a = m.M
	if aw != 0 {
		goto e8
	}
	W = 0
	X = a9
	Y = b5
	goto f
e2:
	kz = 0
	rI = m.Env.PyObject_RichCompare(m, w, kt, int32(3))
	a = m.M
	kA = Fn963(m, rI)
	a = m.M
	if kz <= kA {
		db = kA
		goto aD
	}
	W = w
	X = a9
	Y = kz
	goto f
e4:
	if eZ == 0 {
		goto e9
	}
	if b3&64 != 0 {
		goto fa
	}
	kx = 28
fb:
	ky = w + kx
fc:
	rH = *(*int32)(unsafe.Add(a, uint32(ky)))
	b4 = rH
	goto x
e5:
	rE = *(*int32)(unsafe.Add(a, uint32(w)+28))
	rF = int32(*(*uint16)(unsafe.Add(a, uint32(rE))))
	b4 = rF
	goto x
e3:
	if eZ == 0 {
		goto fd
	}
	if b3&64 != 0 {
		goto fe
	}
	kw = 28
ff:
	rB = int32(*(*uint8)(unsafe.Add(a, uint32(w+kw))))
	b4 = rB
	goto x
e6:
	kv = 20
	goto e7
fd:
	rC = *(*int32)(unsafe.Add(a, uint32(w)+28))
	rD = int32(*(*uint8)(unsafe.Add(a, uint32(rC))))
	b4 = rD
	goto x
fe:
	kw = 20
	goto ff
e9:
	rG = *(*int32)(unsafe.Add(a, uint32(w)+28))
	ky = rG
	goto fc
fa:
	kx = 20
	goto fb
bP:
	kM = m.G1
	rS = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[0])))
	e1 = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[35])))
	rT = *(*int32)(unsafe.Add(a, uint32(e1)+12))
	b7 = m.Env.X_PyDict_GetItem_KnownHash(m, rS, e1, rT)
	a = m.M
	if b7 == 0 {
		goto fg
	}
	kN = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < kN {
		af = b7
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = kN + 1
	af = b7
bQ:
	rX = *(*int32)(unsafe.Add(a, uint32(af)+4))
	rY = m.G32
	if rX == rY {
		goto fh
	}
	ax = 0
	dd = -2147483648
	aI = af
	de = a0
aE:
	kU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = kU
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ax
	ca = Fn772(m, aI, de, dd)
	a = m.M
	if ax == kU {
		goto aF
	}
	kV = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < kV {
		goto aF
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = kW
	if kW != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aF:
	kX = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < kX {
		goto bR
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = kY
	if kY != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bR:
	if ca == 0 {
		goto as
	}
	df = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if df == 0 {
		goto aG
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < kZ {
		goto aG
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = k0
	if k0 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
aG:
	k1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = k1
	dg = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if dg == k1 {
		goto aH
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < k2 {
		goto aH
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = k3
	if k3 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
aH:
	k4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = k4
	dh = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if dh == k4 {
		goto aI
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < k5 {
		goto aI
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = k6
	if k6 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
aI:
	k7 = *(*int32)(unsafe.Add(a, uint32(as)+92))
	di = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = aE
	k8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = k8
	if di == k8 {
		goto aJ
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < k9 {
		goto aJ
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = la
	if la != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
aJ:
	if F == 0 {
		goto aK
	}
	lb = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < lb {
		goto aK
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = lc
	if lc != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aK:
	if N != 0 {
		goto fi
	}
	U = ca
	V = e
	goto i
e8:
	kD = m.G1
	rJ = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[0])))
	e0 = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[36])))
	rK = *(*int32)(unsafe.Add(a, uint32(e0)+12))
	b6 = m.Env.X_PyDict_GetItem_KnownHash(m, rJ, e0, rK)
	a = m.M
	if b6 == 0 {
		goto fj
	}
	kE = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < kE {
		aH = b6
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = kE + 1
	aH = b6
bS:
	kH = m.Env.PySequence_Contains(m, aH, aw)
	a = m.M
	if 0 <= kH {
		goto fk
	}
	W = aw
	X = a9
	Y = aH
	goto f
fj:
	kF = m.Env.PyErr_Occurred(m)
	a = m.M
	if kF == 0 {
		goto fl
	}
	rL = m.G20
	rM = *(*int32)(unsafe.Add(a, uint32(rL)))
	rN = m.Env.PyErr_GivenExceptionMatches(m, kF, rM)
	a = m.M
	if rN == 0 {
		W = aw
		X = a9
		Y = b5
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fl:
	kG = Fn783(m, e0)
	a = m.M
	if kG == 0 {
		W = aw
		X = a9
		Y = b5
		goto f
	}
	aH = kG
	goto bS
fk:
	kI = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < kI {
		goto bT
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = kJ
	if kJ != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bT:
	kK = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < kK {
		goto bU
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = kL
	if kL != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bU:
	if kH != 1 {
		goto bP
	}
	rO = m.Env.PyThreadState_Get(m)
	a = m.M
	rP = *(*int32)(unsafe.Add(a, uint32(b)+224))
	rQ = *(*int32)(unsafe.Add(a, uint32(b)+244))
	rR = *(*int32)(unsafe.Add(a, uint32(b)+228))
	Fn805(m, rO, rP, rQ, rR)
	a = m.M
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dc
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = dc
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = dc
	cb = dc
	cc = 1513
	goto p
fg:
	kO = m.Env.PyErr_Occurred(m)
	a = m.M
	if kO == 0 {
		goto fm
	}
	rU = m.G20
	rV = *(*int32)(unsafe.Add(a, uint32(rU)))
	rW = m.Env.PyErr_GivenExceptionMatches(m, kO, rV)
	a = m.M
	if rW == 0 {
		goto as
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fm:
	kP = Fn783(m, e1)
	a = m.M
	if kP == 0 {
		goto as
	}
	af = kP
	goto bQ
fh:
	b8 = *(*int32)(unsafe.Add(a, uint32(af)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	kQ = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < kQ {
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = kQ + 1
fn:
	kR = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < kR {
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = kR + 1
fo:
	e2 = 1
	e3 = b + 248
	kS = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < kS {
		ax = b9
		dd = e2
		aI = b8
		de = e3
		goto aE
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = kT
	if kT != 0 {
		ax = b9
		dd = e2
		aI = b8
		de = e3
		goto aE
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	ax = b9
	dd = e2
	aI = b8
	de = e3
	goto aE
fi:
	ld = *(*int32)(unsafe.Add(a, uint32(N)))
	if !(ld <= 1073741823) {
		U = ca
		V = e
		goto i
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = le
	if le != 0 {
		U = ca
		V = e
		goto i
	}
	lf = ca
	lg = e
	goto bB
be:
	r9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sa = m.G11
	if r9 != sa {
		goto fp
	}
	lW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if lW <= dq {
		goto bV
	}
	if dq <= lW>>1 {
		goto bV
	}
	lX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < lX {
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = lX + 1
fq:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dq + 1
	sb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(sb+dq<<2))) = d
y:
	sf = m.G26
	if i == sf {
		goto bW
	}
	sg = m.G14
	if i == sg {
		goto bW
	}
	sh = m.G5
	if i != sh {
		goto fr
	}
bW:
	si = m.G26
	l4 = base.B2i32(i == si)
fs:
	if l4 != 0 {
		goto ft
	}
	nZ = 0
fu:
	bp = i
	fu = nZ
fv:
	dE = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = dE
	if dE != 0 {
		goto fw
	}
	q = d
	r = bp
	k = 0
	s = c
	t = f
	u = fu
	y = 1527
	l = 0
	goto b
dt:
	lT = 0
	r6 = m.G1
	r7 = *(*int32)(unsafe.Add(a, uint32(r6)+uint32(_consts[37])))
	r8 = m.T0[lS].(func(*base.Module, int32, int32, int32) int32)(m, d, r7, dp)
	a = m.M
	if r8 < lT {
		g = lT
		h = e5
		goto a
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	lU = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < lU {
		goto bX
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = lV
	if lV != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	goto be
bY:
	g = n2
	h = 1517
	goto a
fp:
	sd = m.G1
	se = *(*int32)(unsafe.Add(a, uint32(sd)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = c
	e7 = 0
	dr = m.Env.PyObject_VectorcallMethod(m, se, b+248, int32(-2147483646), e7)
	a = m.M
	if dr == e7 {
		n2 = e7
		goto bY
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < lZ {
		goto y
	}
	l1 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = l1
	if l1 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
	goto y
bV:
	lY = 0
	sc = m.Env.PyList_Append(m, c, d)
	a = m.M
	if lY <= sc {
		goto y
	}
	n2 = lY
	goto bY
fr:
	l2 = 0
	l3 = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if l2 <= l3 {
		l4 = l3
		goto fs
	}
	g = l2
	h = 1518
	goto a
ft:
	ds = 0
	x = Fn948(m, i, ds, ds)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = x
	bd = 1518
	if x == ds {
		g = ds
		h = bd
		goto a
	}
	sj = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(sj)+uint32(_consts[34])))
	if x != l5 {
		goto fx
	}
	be = 1
t:
	md = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < md {
		goto bZ
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = me
	if me != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bZ:
	fa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = fa
	if be != 0 {
		goto b0
	}
	fb = 0
	bf = Fn948(m, i, fb, fb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bf
	if bf == fb {
		g = fa
		h = bd
		goto a
	}
	mf = m.G1
	sx = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[0])))
	fc = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[36])))
	sy = *(*int32)(unsafe.Add(a, uint32(fc)+12))
	cf = m.Env.X_PyDict_GetItem_KnownHash(m, sx, fc, sy)
	a = m.M
	if cf == 0 {
		goto fy
	}
	mg = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < mg {
		goto fz
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = mg + 1
fz:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cf
	cg = cf
fA:
	mj = 0
	mk = m.Env.PySequence_Contains(m, cg, bf)
	a = m.M
	if mj <= mk {
		goto fB
	}
	ml = 0
	q = d
	r = i
	k = ml
	s = c
	t = f
	u = mj
	y = bd
	l = ml
	goto b
fx:
	e8 = 0
	sk = m.G5
	if x == sk {
		be = e8
		goto t
	}
	sl = *(*int32)(unsafe.Add(a, uint32(x)+4))
	sm = m.G33
	if sl != sm {
		goto fC
	}
	sn = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if sn != 1 {
		be = e8
		goto t
	}
	cd = *(*int32)(unsafe.Add(a, uint32(x)+16))
	e9 = cd & 32
	l6 = int32(uint32(cd)>>2) & 7
	if l6 == 1 {
		goto fD
	}
	if l6 != 2 {
		goto fE
	}
	if e9 == 0 {
		goto fF
	}
	if cd&64 != 0 {
		goto fG
	}
	l7 = 28
fH:
	so = int32(*(*uint16)(unsafe.Add(a, uint32(x+l7))))
	ce = so
z:
	if ce != 92 {
		be = e8
		goto t
	}
	be = 1
	goto t
fC:
	mb = 0
	sw = m.Env.PyObject_RichCompare(m, x, l5, int32(2))
	a = m.M
	mc = Fn963(m, sw)
	a = m.M
	if mc < mb {
		g = mb
		h = bd
		goto a
	}
	be = mc
	goto t
fE:
	if e9 == 0 {
		goto fI
	}
	if cd&64 != 0 {
		goto fJ
	}
	l9 = 28
fK:
	ma = x + l9
fL:
	sv = *(*int32)(unsafe.Add(a, uint32(ma)))
	ce = sv
	goto z
fF:
	ss = *(*int32)(unsafe.Add(a, uint32(x)+28))
	st = int32(*(*uint16)(unsafe.Add(a, uint32(ss))))
	ce = st
	goto z
fD:
	if e9 == 0 {
		goto fM
	}
	if cd&64 != 0 {
		goto fN
	}
	l8 = 28
fO:
	sp = int32(*(*uint8)(unsafe.Add(a, uint32(x+l8))))
	ce = sp
	goto z
fG:
	l7 = 20
	goto fH
fM:
	sq = *(*int32)(unsafe.Add(a, uint32(x)+28))
	sr = int32(*(*uint8)(unsafe.Add(a, uint32(sq))))
	ce = sr
	goto z
fN:
	l8 = 20
	goto fO
fI:
	su = *(*int32)(unsafe.Add(a, uint32(x)+28))
	ma = su
	goto fL
fJ:
	l9 = 20
	goto fK
b0:
	mr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = mr
	ms = m.G1
	sC = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[0])))
	fe = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[38])))
	sD = *(*int32)(unsafe.Add(a, uint32(fe)+12))
	dt = m.Env.X_PyDict_GetItem_KnownHash(m, sC, fe, sD)
	a = m.M
	if dt == mr {
		goto fP
	}
	mt = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < mt {
		goto fQ
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = mt + 1
fQ:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dt
fR:
	sH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sI = m.G33
	if sH != sI {
		goto fS
	}
	mx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < mx {
		goto fT
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = mx + 1
fT:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = c
	my = c
fU:
	bg = m.Env.PyNumber_Add(m, my, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bg
	ag = 1519
	if bg != 0 {
		goto fV
	}
	g = 0
	h = ag
	goto a
fy:
	mh = m.Env.PyErr_Occurred(m)
	a = m.M
	if mh == 0 {
		goto b1
	}
	sz = m.G20
	sA = *(*int32)(unsafe.Add(a, uint32(sz)))
	sB = m.Env.PyErr_GivenExceptionMatches(m, mh, sA)
	a = m.M
	if sB != 0 {
		goto fW
	}
	mi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = mi
	g = mi
	h = bd
	goto a
b1:
	fd = Fn783(m, fc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = fd
	if fd == 0 {
		g = fa
		h = bd
		goto a
	}
	cg = fd
	goto fA
fW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b1
fB:
	mm = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < mm {
		goto b2
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = mn
	if mn != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
b2:
	mo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = mo
	mp = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < mp {
		goto b3
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = mq
	if mq != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	if mk != 0 {
		nZ = mo
		goto fu
	}
	goto b0
b4:
	g = 0
	h = 1519
	goto a
fP:
	mu = m.Env.PyErr_Occurred(m)
	a = m.M
	if mu == 0 {
		goto b5
	}
	sE = m.G20
	sF = *(*int32)(unsafe.Add(a, uint32(sE)))
	sG = m.Env.PyErr_GivenExceptionMatches(m, mu, sF)
	a = m.M
	if sG != 0 {
		goto fX
	}
	mv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = mv
	g = mv
	h = 1519
	goto a
b5:
	mw = Fn783(m, fe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = mw
	if mw == 0 {
		goto b4
	}
	goto fR
fX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b5
fS:
	ff = m.Env.PyObject_Str(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ff
	if ff == 0 {
		goto b4
	}
	my = ff
	goto fU
fV:
	fg = *(*int32)(unsafe.Add(a, uint32(b)+228))
	mz = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < mz {
		goto b6
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(fg))) = mA
	if mA != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, fg)
	a = m.M
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+240))
	sJ = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	sK = m.G32
	if sJ == sK {
		goto fY
	}
	sL = *(*int32)(unsafe.Add(a, uint32(b)+236))
	mF = -2147483647
	bh = sL
	ch = aJ
	mG = a0
fZ:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bh
	C = Fn772(m, ch, mG, mF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = C
	if bh == 0 {
		goto aL
	}
	mH = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < mH {
		goto aL
	}
	mI = mH + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = mI
	if mI != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	mJ = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < mJ {
		goto b7
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = mK
	if mK != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	mL = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < mL {
		goto b8
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = mM
	if mM != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
b8:
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ci
	if C == ci {
		g = ci
		h = ag
		goto a
	}
	mN = *(*int32)(unsafe.Add(a, uint32(C)+4))
	sM = m.G13
	if mN == sM {
		goto f0
	}
	sN = m.G11
	if mN != sN {
		goto f1
	}
	mO = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if mO != 2 {
		cj = mO
		goto b9
	}
	mP = *(*int32)(unsafe.Add(a, uint32(C)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(mP)))
	mQ = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < mQ {
		mR = mP
		goto f2
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = mQ + 1
	sO = *(*int32)(unsafe.Add(a, uint32(C)+12))
	mR = sO
f2:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(mR)+4))
	mS = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < mS {
		goto f3
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = mS + 1
f3:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dx
	cm = dx
	cn = dw
ca:
	mY = *(*int32)(unsafe.Add(a, uint32(C)))
	if mY <= 1073741823 {
		goto f4
	}
	D = cm
	cp = b + 232
	j = cn
A:
	ng = 0
	*(*int32)(unsafe.Add(a, uint32(cp))) = ng
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ng
	nh = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < nh {
		goto cb
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ni
	if ni != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
cb:
	nj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = nj
	s3 = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[11])))
	s4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	nl = *(*int32)(unsafe.Add(a, uint32(s4)+72))
	if nl == nj {
		goto f5
	}
	s5 = m.T0[nl].(func(*base.Module, int32, int32) int32)(m, j, nk)
	a = m.M
	aK = s5
f6:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aK
	nm = 1520
	if aK == 0 {
		ft = nm
		goto aM
	}
	nn = 0
	s7 = m.G1
	s8 = *(*int32)(unsafe.Add(a, uint32(s7)+uint32(_consts[39])))
	no = Fn962(m, aK, s8)
	a = m.M
	if nn <= no {
		goto f7
	}
	q = d
	r = D
	k = nn
	s = c
	t = f
	u = j
	y = nm
	l = 0
	goto b
fY:
	du = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	mB = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < mB {
		goto f8
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = mB + 1
f8:
	mC = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < mC {
		goto f9
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = mC + 1
f9:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dv
	mD = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < mD {
		goto cc
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = mE
	if mE != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
cc:
	mF = 2
	bh = du
	ch = dv
	mG = b + 248
	goto fZ
cd:
	m.Env.X_Py_Dealloc(m, nc)
	a = m.M
	D = nd
	cp = ne
	j = nf
	goto A
f4:
	na = mY + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = na
	nb = b + 232
	if na != 0 {
		D = cm
		cp = nb
		j = cn
		goto A
	}
	nc = C
	nd = cm
	ne = nb
	nf = cn
	goto cd
f1:
	P = m.Env.PyObject_GetIter(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = P
	if P == 0 {
		g = ci
		h = ag
		goto a
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < mZ {
		goto ce
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = m0
	if m0 != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ce:
	fi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = fi
	sW = *(*int32)(unsafe.Add(a, uint32(P)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(sW)+112))
	bi = m.T0[fj].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bi
	if bi == fi {
		m1 = fi
		goto ga
	}
	co = m.T0[fj].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = co
	if co != 0 {
		goto gb
	}
	m1 = 1
ga:
	m2 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < m2 {
		goto cf
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = m3
	if m3 != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
cf:
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = fk
	sX = Fn1035(m)
	a = m.M
	if sX != 0 {
		g = fk
		h = ag
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = m1
	m4 = m.G1
	if bi != 0 {
		goto gc
	}
	m5 = 29282
gd:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = m4 + m5
	sY = m.G34
	sZ = *(*int32)(unsafe.Add(a, uint32(sY)))
	s0 = m.Env.PyErr_Format(m, sZ, m4+55781, b+48)
	a = m.M
	g = fk
	h = ag
	goto a
ge:
	ck = *(*int32)(unsafe.Add(a, uint32(C)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ck
	mW = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < mW {
		goto gf
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = mW + 1
gf:
	cl = *(*int32)(unsafe.Add(a, uint32(C)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cl
	mX = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < mX {
		cm = cl
		cn = ck
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = mX + 1
	cm = cl
	cn = ck
	goto ca
b9:
	if cj < 3 {
		goto gg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	sP = m.G1
	sQ = m.G34
	sR = *(*int32)(unsafe.Add(a, uint32(sQ)))
	sS = m.Env.PyErr_Format(m, sR, sP+107006, b+16)
	a = m.M
	g = ci
	h = ag
	goto a
f0:
	mT = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if mT == 2 {
		goto ge
	}
	cj = mT
	goto b9
gg:
	fh = 0
	if cj < fh {
		g = fh
		h = ag
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cj
	mU = m.G1
	if cj == 1 {
		goto gh
	}
	mV = 29282
gi:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = mU + mV
	sT = m.G34
	sU = *(*int32)(unsafe.Add(a, uint32(sT)))
	sV = m.Env.PyErr_Format(m, sU, mU+55781, b+32)
	a = m.M
	g = fh
	h = ag
	goto a
gh:
	mV = 107542
	goto gi
gb:
	m6 = 0
	s1 = m.T0[fj].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	s2 = Fn1038(m, s1, 2)
	a = m.M
	if s2 < m6 {
		g = m6
		h = ag
		goto a
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(P)))
	if m7 <= 1073741823 {
		goto gj
	}
	D = co
	cp = b + 236
	j = bi
	goto A
gc:
	m5 = 107542
	goto gd
gj:
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = m8
	m9 = b + 236
	if m8 == 0 {
		nc = P
		nd = co
		ne = m9
		nf = bi
		goto cd
	}
	D = co
	cp = m9
	j = bi
	goto A
f5:
	s6 = m.Env.PyObject_GetAttr(m, j, nk)
	a = m.M
	aK = s6
	goto f6
aM:
	nY = 0
	q = d
	r = D
	k = nY
	s = c
	t = f
	u = j
	y = ft
	l = nY
	goto b
f7:
	np = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < np {
		goto cg
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = nq
	if nq != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
cg:
	nr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = nr
	s9 = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(s9)+uint32(_consts[13])))
	ta = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(ta)+72))
	if no == nr {
		goto gk
	}
	if dz == 0 {
		goto gl
	}
	tb = m.T0[dz].(func(*base.Module, int32, int32) int32)(m, c, dy)
	a = m.M
	aL = tb
gm:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aL
	cq = 1521
	if aL == 0 {
		ft = cq
		goto aM
	}
	fl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fl
	td = m.G1
	te = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[14])))
	ay = Fn769(m, te)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ay
	if ay != 0 {
		goto gn
	}
	q = d
	r = D
	k = fl
	s = c
	t = f
	u = j
	y = cq
	l = 0
	goto b
u:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(cu))) = cv
	tB = Fn1016(m, c, cv, j, cv)
	a = m.M
	if cv <= tB {
		bp = D
		fu = j
		goto fv
	}
	q = d
	r = D
	k = cv
	s = c
	t = f
	u = j
	y = 1526
	l = 0
	goto b
ch:
	m.Env.X_Py_Dealloc(m, nW)
	a = m.M
	cu = nX
	goto u
gk:
	if dz == 0 {
		goto gp
	}
	to = m.T0[dz].(func(*base.Module, int32, int32) int32)(m, c, dy)
	a = m.M
	aN = to
gq:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aN
	cs = 1524
	if aN == 0 {
		ft = cs
		goto aM
	}
	fp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = fp
	tq = m.G1
	tr = *(*int32)(unsafe.Add(a, uint32(tq)+uint32(_consts[14])))
	az = Fn769(m, tr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = az
	if az != 0 {
		goto gr
	}
	q = d
	r = D
	k = fp
	s = c
	t = f
	u = j
	y = cs
	l = 0
	goto b
gl:
	tc = m.Env.PyObject_GetAttr(m, c, dy)
	a = m.M
	aL = tc
	goto gm
gn:
	tf = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(tf)+uint32(_consts[15])))
	tg = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	nt = *(*int32)(unsafe.Add(a, uint32(tg)+72))
	if nt == 0 {
		goto gs
	}
	th = m.T0[nt].(func(*base.Module, int32, int32) int32)(m, ay, ns)
	a = m.M
	Z = th
gt:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = Z
	if Z != 0 {
		goto gu
	}
	q = d
	r = D
	k = fl
	s = c
	t = f
	u = j
	y = cq
	l = 0
	goto b
gs:
	ti = m.Env.PyObject_GetAttr(m, ay, ns)
	a = m.M
	Z = ti
	goto gt
gu:
	nu = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < nu {
		goto ci
	}
	nv = nu + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = nv
	if nv != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	tj = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	tk = m.G32
	if tj == tk {
		goto gv
	}
	dA = -2147483647
	aM = Z
	dB = a0
	cr = 0
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cr
	tl = m.G1
	tm = *(*int32)(unsafe.Add(a, uint32(tl)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = tm
	bl = Fn772(m, aM, dB, dA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bl
	Fn746(m, cr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	nA = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < nA {
		goto cj
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = nB
	if nB != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
cj:
	fo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = fo
	if bl != 0 {
		goto gw
	}
	q = d
	r = D
	k = fo
	s = c
	t = f
	u = j
	y = cq
	l = 0
	goto b
gv:
	bj = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	nw = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < nw {
		goto gx
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = nw + 1
gx:
	nx = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < nx {
		goto gy
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = nx + 1
gy:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bk
	fm = 2
	fn = b + 248
	ny = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ny {
		dA = fm
		aM = bk
		dB = fn
		cr = bj
		goto aN
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = nz
	if nz != 0 {
		dA = fm
		aM = bk
		dB = fn
		cr = bj
		goto aN
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	dA = fm
	aM = bk
	dB = fn
	cr = bj
	goto aN
gw:
	tn = Fn1026(m, aL, bl)
	a = m.M
	if tn == -1 {
		q = d
		r = D
		k = fo
		s = c
		t = f
		u = j
		y = cq
		l = 0
		goto b
	}
	nC = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < nC {
		goto ck
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = nD
	if nD != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	nE = *(*int32)(unsafe.Add(a, uint32(bl)))
	if !(nE <= 1073741823) {
		cu = b + 244
		goto u
	}
	nF = nE + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = nF
	nG = b + 244
	if nF == 0 {
		nW = bl
		nX = nG
		goto ch
	}
	cu = nG
	goto u
gp:
	tp = m.Env.PyObject_GetAttr(m, c, dy)
	a = m.M
	aN = tp
	goto gq
gr:
	ts = m.G1
	nH = *(*int32)(unsafe.Add(a, uint32(ts)+uint32(_consts[41])))
	tt = *(*int32)(unsafe.Add(a, uint32(az)+4))
	nI = *(*int32)(unsafe.Add(a, uint32(tt)+72))
	if nI == 0 {
		goto gz
	}
	tu = m.T0[nI].(func(*base.Module, int32, int32) int32)(m, az, nH)
	a = m.M
	aa = tu
gA:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = aa
	if aa != 0 {
		goto gB
	}
	q = d
	r = D
	k = fp
	s = c
	t = f
	u = j
	y = cs
	l = 0
	goto b
gz:
	tv = m.Env.PyObject_GetAttr(m, az, nH)
	a = m.M
	aa = tv
	goto gA
gB:
	nJ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < nJ {
		goto cl
	}
	nK = nJ + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = nK
	if nK != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	tw = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	tx = m.G32
	if tw == tx {
		goto gC
	}
	dC = -2147483647
	aO = aa
	dD = a0
	ct = 0
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ct
	ty = m.G1
	tz = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = tz
	bo = Fn772(m, aO, dD, dC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bo
	Fn746(m, ct)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = 0
	nP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < nP {
		goto cm
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = nQ
	if nQ != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
cm:
	fs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = fs
	if bo != 0 {
		goto gD
	}
	q = d
	r = D
	k = fs
	s = c
	t = f
	u = j
	y = cs
	l = 0
	goto b
gC:
	bm = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	nL = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < nL {
		goto gE
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = nL + 1
gE:
	nM = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < nM {
		goto gF
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = nM + 1
gF:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bn
	fq = 2
	fr = b + 248
	nN = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < nN {
		dC = fq
		aO = bn
		dD = fr
		ct = bm
		goto aO
	}
	nO = nN + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = nO
	if nO != 0 {
		dC = fq
		aO = bn
		dD = fr
		ct = bm
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	dC = fq
	aO = bn
	dD = fr
	ct = bm
	goto aO
gD:
	tA = Fn1026(m, aN, bo)
	a = m.M
	if tA == -1 {
		q = d
		r = D
		k = fs
		s = c
		t = f
		u = j
		y = cs
		l = 0
		goto b
	}
	nR = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < nR {
		goto cn
	}
	nS = nR + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = nS
	if nS != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	nT = *(*int32)(unsafe.Add(a, uint32(bo)))
	if !(nT <= 1073741823) {
		cu = b + 232
		goto u
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = nU
	nV = b + 232
	if nU != 0 {
		cu = nV
		goto u
	}
	nW = bo
	nX = nV
	goto ch
fw:
	n0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n0 {
		goto gG
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n0 + 1
gG:
	*(*int32)(unsafe.Add(a, uint32(dE)+16)) = c
	n1 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < n1 {
		fv = dE
		goto gH
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = n1 + 1
	tC = *(*int32)(unsafe.Add(a, uint32(b)+232))
	fv = tC
gH:
	*(*int32)(unsafe.Add(a, uint32(fv)+20)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	dS = fv
	dT = d
	dU = bp
	dV = c
	dW = f
	dX = fu
	goto cv
}
func Fn1145(m *base.Module, l0 int32) int32 {
	a := m.M
	var oD, b, fu, fv, fw, oE, dD, oF, bw, fx, fy, oG, oH, oI, fz, dE int32
	var aw, oJ, oK, cB, cC, fA, fB, fC, fD, bx, bg, fE, fF, fG, c, fH int32
	var fI, fJ, fK, fL, dF, ax, aS, cD, f, r, y, z, oL, oM, oN, oO int32
	var fM, fN, cE, fO, ah, oP, dG, aT, oQ, fP, dH, fQ, dI, fR, oR, ay int32
	var n, s, fS, fT, oS, dJ, oT, by, fU, fV, oU, oV, oW, fW, dK, fX int32
	var fY, az, oX, oY, cF, cG, fZ, f0, f1, f2, bz, bh, f3, f4, t, f5 int32
	var f6, f7, f8, bA, cH, f9, oZ, o0, ga, gb, cI, gc, o1, gd, dL, ge int32
	var gf, bB, o2, o3, o4, o5, dM, gg, gh, o6, o7, o8, bC, gi, dN, gj int32
	var dO, gk, gl, D, gm, gn, dP, o9, dQ, bi, gp, gq, gr, gs, gt, pa int32
	var gu, gv, pb, pc, pd, pe, pf, gw, gx, A, gy, gz, bD, gA, gB, pg int32
	var ph, gC, cJ, gD, pi, gE, pj, pk, pl, dR, cK, gF, gG, gH, gI, gJ int32
	var gK, gL, gM, gN, bE, B, U, aA, u, cL, gO, gP, cM, gQ, gR, cN int32
	var gS, gT, gU, gV, aB, dS, gW, bj, gX, bk, gY, ai, j, gZ, pm, dT int32
	var pn, bF, g0, g1, po, pp, pq, g2, aj, pr, g3, ps, g4, pt, pu, o int32
	var g5, g6, pv, pw, px, py, g7, pz, g8, dU, g9, dV, dW, ha, hb, dX int32
	var hc, pA, bG, hd, dY, dZ, he, pB, hf, d0, bl, pC, pD, pE, cO, d1 int32
	var hg, d2, hh, pF, hi, d3, hj, pG, hk, bH, d4, pH, cP, hl, hm, pI int32
	var pJ, cQ, hn, ho, hp, hq, hr, hs, bI, ht, pK, hu, pL, hv, hw, pM int32
	var bJ, d5, aU, hx, pN, d6, pO, bK, hy, hz, pP, pQ, pR, pS, pT, hA int32
	var aV, hB, hC, pU, hD, hE, hF, hG, hH, pV, hI, pW, d7, pX, bL, hJ int32
	var hK, pY, pZ, p0, p1, p2, hL, ak, p3, p4, d8, d9, hM, hN, hO, hP int32
	var hQ, bm, bM, hR, h, hS, hT, hU, hV, p5, cR, aC, hW, p6, p7, hX int32
	var hY, cS, hZ, p8, h0, ea, h1, h2, bN, p9, qa, qb, qc, qd, eb, qe int32
	var h3, h4, qf, qg, qh, qi, cT, h5, ec, h6, h7, ed, h8, bO, bP, h9 int32
	var ia, qj, E, bQ, bR, bS, bT, ee, ib, ic, qk, ef, aD, bU, id, ql int32
	var qm, qn, ie, ig, ih, ii, ij, aW, aX, qo, ik, qp, il, qq, im, in int32
	var k, d, qr, qs, qt, qu, io, ip, iq, qv, qw, ir, cU, is, qx, it int32
	var qy, qz, qA, eg, cV, iu, iv, iw, eh, ix, iy, ei, iz, iA, ej, iB int32
	var iC, iD, cW, iE, iF, iG, iH, iI, iJ, iK, bn, iL, p, iM, qB, iN int32
	var qC, qD, qE, qF, bV, ek, iO, iP, qG, iQ, qH, qI, qJ, qK, qL, iR int32
	var qM, iS, qN, bW, iT, qO, iU, cX, iV, iW, qP, qQ, qR, iX, cY, iY int32
	var qS, iZ, qT, qU, qV, el, cZ, i0, i1, qW, i2, qX, i3, qY, qZ, v int32
	var bX, i4, q0, em, q1, bY, i5, i6, q2, q3, q4, i7, al, q5, i8, q6 int32
	var i9, q7, q8, am, ja, jb, q9, ra, en, eo, jc, jd, je, jf, bZ, bo int32
	var jg, jh, rb, rc, V, ji, jj, jk, jl, rd, re, jm, c0, jn, rf, jo int32
	var rg, rh, ri, jp, c1, jq, jr, js, jt, ju, jv, jw, jx, jy, rj, ep int32
	var rk, b0, jz, jA, rl, rm, rn, jB, an, ro, rp, eq, er, jC, jD, jE int32
	var jF, bp, b1, jG, jH, w, jI, jJ, jK, jL, F, b2, jM, rq, rr, jN int32
	var jO, c2, jP, rs, jQ, es, jR, jS, b3, rt, ru, rv, rw, et, jT, jU int32
	var rx, ry, rz, c3, jV, eu, jW, ev, jX, jY, b4, b5, jZ, j0, G, c4 int32
	var ew, j1, j2, rA, ex, aE, b6, j3, rB, rC, j4, j5, j6, j7, j8, H int32
	var g, j9, ka, kb, kc, rD, rE, rF, rG, kd, ke, kf, ey, aF, kg, rH int32
	var kh, ki, kj, rI, rJ, rK, rL, rM, kk, rN, rO, rP, kl, km, rQ, rR int32
	var kn, c5, ko, rS, kp, rT, rU, rV, ez, c6, kq, kr, rW, ks, rX, kt int32
	var rY, rZ, L, ku, r0, eA, r1, b7, kv, kw, r2, r3, r4, kx, ao, r5 int32
	var ky, r6, kz, r7, r8, N, kA, kB, kC, r9, bq, kD, sa, sb, aG, kE int32
	var kF, kG, kH, sc, sd, kI, se, sf, sg, sh, si, sj, eB, eC, kJ, kK int32
	var kL, kM, br, kN, kO, b8, bs, kP, kQ, kR, kS, kT, kU, eD, sk, kV int32
	var kW, kX, kY, kZ, k0, k1, k2, aH, aI, c7, k3, k4, k5, c8, k6, k7 int32
	var k8, c9, k9, la, lb, da, lc, ld, le, lf, lg, lh, li, eE, db, dc int32
	var dd, de, lj, lk, ll, lm, eF, eG, eH, eI, ln, lo, lp, eJ, sl, lq int32
	var lr, sm, sn, so, ls, lt, lu, lv, lw, lx, eK, eL, eM, eN, eO, eP int32
	var ly, sp, lz, df, dg, eQ, eR, eS, lA, lB, lC, lD, lE, b9, ca, cb int32
	var cc, cd, ce, lF, lG, lH, sq, eT, sr, eU, lI, lJ, ss, st, su, eV int32
	var sv, lK, lL, eW, cf, cg, ch, dh, aY, aZ, a0, a1, a2, a3, a4, a5 int32
	var a6, a7, a8, a9, ba, bb, bc, bd, lM, di, lN, lO, lP, lQ, lR, lS int32
	var lT, lU, lV, l, C, I, sw, sx, sy, sz, lW, lX, lY, dj, q, lZ int32
	var l1, sA, l2, sB, sC, sD, sE, ci, eX, l3, l4, sF, l5, sG, sH, sI int32
	var sJ, sK, l6, sL, l7, sM, cj, l8, sN, l9, ck, ma, mb, mc, e, md int32
	var me, mf, mg, mh, mi, sO, mj, sP, sQ, mk, eY, ml, mm, sR, eZ, sS int32
	var cl, mn, mo, sT, sU, sV, mp, e0, aJ, sW, sX, dk, dl, mq, mr, ms int32
	var mt, mu, cm, bt, mv, x, mw, mx, my, mz, cn, aK, mA, sY, sZ, mB int32
	var mC, dm, mD, s0, mE, e1, mF, mG, co, s1, s2, s3, s4, e2, mH, mI int32
	var s5, s6, s7, cp, mJ, e3, mK, e4, mL, mM, J, mN, mO, e5, s8, e6 int32
	var bu, mP, mQ, mR, mS, mT, s9, mU, mV, ta, tb, tc, mW, td, te, e7 int32
	var mX, mY, K, mZ, m0, be, m1, m2, m3, tf, tg, cq, m4, m5, aL, m6 int32
	var m7, th, m8, ti, m9, tj, tk, e8, na, nb, tl, e9, tm, cr, nc, nd int32
	var tn, to, tp, ne, ap, tq, nf, tr, ng, ts, tt, O, fa, nh, ni, tu int32
	var bv, nj, tv, tw, aM, nk, nl, nm, fb, nn, tx, ty, no, tz, tA, tB int32
	var tC, np, tD, tE, dn, fc, nq, nr, ns, nt, nu, nv, cs, nw, tF, do int32
	var nx, ny, nz, nA, nB, nC, aq, W, tG, tH, nD, dp, nE, tI, nF, tJ int32
	var tK, tL, fd, dq, nG, nH, nI, nJ, nK, nL, ct, X, Y, dr, ds, dt int32
	var du, fe, ff, fg, fh, fi, fj, fk, i, Z, aa, tM, tN, tO, tP, nM int32
	var nN, nO, nP, tQ, fl, tR, cu, nQ, nR, tS, tT, tU, nS, fm, bf, tV int32
	var nT, tW, nU, tX, tY, nV, fn, tZ, t0, t1, t2, nW, fo, fp, ar, nX int32
	var nY, t3, t4, nZ, dv, n0, t5, n1, t6, t7, t8, fq, dw, n2, n3, n4 int32
	var n5, n6, n7, n8, n9, t9, ua, ub, uc, ud, oa, ue, uf, fr, ob, oc int32
	var fs, ab, ac, ad, ae, af, dx, as, P, at, Q, ag, R, aN, S, T int32
	var au, av, dy, od, oe, dz, of, og, dA, oh, oi, oj, ok, ol, om, on int32
	var oo, op, oq, or, os, ot, ft, ug, cv, cw, cx, dB, dC, cy, cz, ou int32
	var aO, cA, aP, aQ, aR, ov, ow, ox, oy, oz, oA, oB, oC int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = o5, o8, pd, pJ, qc, qh, rw, rz, rM, sh, so, su, s4, s7, tc, tC
	_ = ud
	oD = m.G0
	b = oD - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 0
	fu = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fu {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fu + 1
cH:
	fv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fv
	fw = m.G1
	oE = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[0])))
	dD = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[43])))
	oF = *(*int32)(unsafe.Add(a, uint32(dD)+12))
	bw = m.Env.X_PyDict_GetItem_KnownHash(m, oE, dD, oF)
	a = m.M
	if bw == fv {
		goto cI
	}
	fx = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fx {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = fx + 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bw
	aw = bw
cK:
	oJ = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	oK = m.G32
	if oJ == oK {
		goto cL
	}
	bx = aw
	bg = 0
	fE = b + 268
	fF = -2147483648
cM:
	fG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = fG
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bg
	c = Fn772(m, bx, fE, fF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = c
	if bg == fG {
		goto I
	}
	fH = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fH {
		goto I
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fI
	if fI != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
I:
	fJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < fK {
		goto aO
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = fL
	if fL != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	if c != 0 {
		goto cN
	}
	dF = fJ
aP:
	ax = 0
	as = l0
	P = ax
	at = ax
	Q = dF
	ag = ax
	R = ax
	aN = 2648
	S = ax
	T = ax
	au = ax
	av = ax
c:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if dy == 0 {
		goto J
	}
	od = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < od {
		goto J
	}
	oe = od + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = oe
	if oe != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
J:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if dz == 0 {
		goto K
	}
	of = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < of {
		goto K
	}
	og = of + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = og
	if og != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
K:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if dA == 0 {
		goto L
	}
	oh = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < oh {
		goto L
	}
	oi = oh + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = oi
	if oi != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
L:
	if P == 0 {
		goto M
	}
	oj = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < oj {
		goto M
	}
	ok = oj + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ok
	if ok != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
M:
	if R == 0 {
		goto N
	}
	ol = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ol {
		goto N
	}
	om = ol + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = om
	if om != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
N:
	if T == 0 {
		goto O
	}
	on = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < on {
		goto O
	}
	oo = on + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = oo
	if oo != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
O:
	if S == 0 {
		goto P
	}
	op = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < op {
		goto P
	}
	oq = op + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = oq
	if oq != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
P:
	if Q == 0 {
		goto Q
	}
	or = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < or {
		goto Q
	}
	os = or + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = os
	if os != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
Q:
	ot = m.G1
	Fn780(m, ot+19315, aN, ot+2244)
	a = m.M
	ft = 0
	if ag == ft {
		aO = as
		cA = ft
		aP = at
		aQ = au
		aR = av
		goto r
	}
	ug = *(*int32)(unsafe.Add(a, uint32(ag)))
	cv = as
	cw = ft
	cx = at
	dB = ag
	dC = ug
	cy = au
	cz = av
aQ:
	if 1073741823 < dC {
		aO = cv
		cA = cw
		aP = cx
		aQ = cy
		aR = cz
		goto r
	}
	ou = dC + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = ou
	if ou != 0 {
		aO = cv
		cA = cw
		aP = cx
		aQ = cy
		aR = cz
		goto r
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
	aO = cv
	cA = cw
	aP = cx
	aQ = cy
	aR = cz
r:
	if aR == 0 {
		goto R
	}
	ov = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ov {
		goto R
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ow
	if ow != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
R:
	if aQ == 0 {
		goto S
	}
	ox = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ox {
		goto S
	}
	oy = ox + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = oy
	if oy != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
S:
	if aP == 0 {
		goto T
	}
	oz = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < oz {
		goto T
	}
	oA = oz + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = oA
	if oA != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
T:
	if aO == 0 {
		goto U
	}
	oB = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < oB {
		goto U
	}
	oC = oB + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = oC
	if oC != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
U:
	m.G0 = b + 272
	return cA
cN:
	aS = b + 268
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cD
	f = l0
	r = cD
	y = cD
	z = cD
aR:
	oL = m.G26
	if f == oL {
		goto aS
	}
	oM = m.G14
	if f == oM {
		goto aS
	}
	oN = m.G5
	if f != oN {
		goto cO
	}
aS:
	oO = m.G26
	fO = base.B2i32(f == oO)
cP:
	if fO == 0 {
		goto cQ
	}
	ah = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	oP = *(*int32)(unsafe.Add(a, uint32(ah)+92))
	dG = oP
cR:
	aT = *(*int32)(unsafe.Add(a, uint32(dG)))
	if aT == 0 {
		goto cS
	}
	oQ = m.G5
	if aT != oQ {
		goto cT
	}
cS:
	fP = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	if fP != 0 {
		dG = fP
		goto cR
	}
	dH = 0
	ay = dH
	n = dH
	s = dH
cU:
	fS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = fS
	fT = m.G1
	oS = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[0])))
	dJ = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[44])))
	oT = *(*int32)(unsafe.Add(a, uint32(dJ)+12))
	by = m.Env.X_PyDict_GetItem_KnownHash(m, oS, dJ, oT)
	a = m.M
	if by == fS {
		goto cV
	}
	fU = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < fU {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = fU + 1
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = by
	az = by
cX:
	oX = *(*int32)(unsafe.Add(a, uint32(az)+4))
	oY = m.G32
	if oX == oY {
		goto cY
	}
	bz = az
	bh = 0
	f3 = -2147483647
	f4 = aS
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bh
	t = Fn772(m, bz, f4, f3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = t
	if bh == 0 {
		goto V
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < f5 {
		goto V
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = f6
	if f6 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	f7 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < f7 {
		goto aT
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = f8
	if f8 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
aT:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bA
	cH = 2651
	if t == bA {
		bE = bA
		goto h
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	oZ = m.G13
	if f9 == oZ {
		goto c0
	}
	o0 = m.G11
	if f9 != o0 {
		goto c1
	}
	ga = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if ga != 2 {
		bB = ga
		goto aU
	}
	gb = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(gb)))
	gc = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < gc {
		gd = gb
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = gc + 1
	o1 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	gd = o1
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cI
	dL = *(*int32)(unsafe.Add(a, uint32(gd)+4))
	ge = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < ge {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(dL))) = ge + 1
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dL
	dO = cI
aV:
	gk = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gk {
		goto aW
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gl
	if gl != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 0
	A = dO
W:
	if y == 0 {
		goto X
	}
	gy = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gy {
		goto X
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gz
	if gz != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	bD = *(*int32)(unsafe.Add(a, uint32(b)+252))
	gA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gA {
		goto aX
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gB
	if gB != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	pg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ph = m.G11
	if pg != ph {
		goto c4
	}
	gC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if gC <= cJ {
		goto aY
	}
	if cJ <= gC>>1 {
		goto aY
	}
	gD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gD {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = gD + 1
c5:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cJ + 1
	pi = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(pi+cJ<<2))) = A
s:
	if n == 0 {
		goto Y
	}
	gH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gH {
		goto Y
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gI
	if gI != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Y:
	if ay == 0 {
		goto Z
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gJ {
		goto Z
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gK
	if gK != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
Z:
	if s == 0 {
		l = bD
		C = r
		I = A
		goto e
	}
	gL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gL {
		l = bD
		C = r
		I = A
		goto e
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gM
	if gM != 0 {
		l = bD
		C = r
		I = A
		goto e
	}
	lT = bD
	lU = r
	lV = A
c6:
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	l = lT
	C = lU
	I = lV
e:
	sw = m.G26
	if l == sw {
		goto aZ
	}
	sx = m.G14
	if l == sx {
		goto aZ
	}
	sy = m.G5
	if l != sy {
		goto c7
	}
aZ:
	sz = m.G26
	lY = base.B2i32(l == sz)
c8:
	if lY == 0 {
		goto a0
	}
	dj = 0
	q = Fn948(m, l, dj, dj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = q
	lZ = 2672
	if q == dj {
		ds = dj
		dt = lZ
		goto aa
	}
	l1 = 0
	sA = m.G1
	l2 = *(*int32)(unsafe.Add(a, uint32(sA)+uint32(_consts[45])))
	if q == l2 {
		ck = l1
		goto t
	}
	sB = m.G5
	if q != sB {
		goto c9
	}
	ck = 1
t:
	ma = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ma {
		goto a1
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = mb
	if mb != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
a1:
	mc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = mc
	if ck == mc {
		goto a0
	}
	e = Fn948(m, c, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = e
	if e != 0 {
		goto da
	}
	ds = 0
	dt = 2675
aa:
	du = 0
	fe = du
	ff = z
	fg = ds
	fh = du
	fi = dt
	fj = du
	fk = du
a2:
	as = l
	P = fe
	at = ff
	Q = fg
	ag = c
	R = fh
	aN = fi
	S = fj
	T = fk
	au = C
	av = I
	goto c
cI:
	fy = m.Env.PyErr_Occurred(m)
	a = m.M
	if fy == 0 {
		goto a3
	}
	oG = m.G20
	oH = *(*int32)(unsafe.Add(a, uint32(oG)))
	oI = m.Env.PyErr_GivenExceptionMatches(m, fy, oH)
	a = m.M
	if oI != 0 {
		goto db
	}
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = fz
	dF = fz
	goto aP
a3:
	dE = Fn783(m, dD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dE
	if dE != 0 {
		aw = dE
		goto cK
	}
	dF = 0
	goto aP
db:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a3
cL:
	cB = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	fA = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < fA {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = fA + 1
dc:
	fB = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < fB {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = fB + 1
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cC
	fC = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fC {
		goto a4
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fD
	if fD != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
a4:
	bx = cC
	bg = cB
	fE = b + 264
	fF = 1
	goto cM
a:
	dx = 0
	as = ab
	P = dx
	at = ac
	Q = ad
	ag = c
	R = dx
	aN = ae
	S = dx
	T = dx
	au = C
	av = af
	goto c
de:
	ab = i
	ac = Z
	ad = fs
	ae = 2683
	af = aa
	goto a
cO:
	fM = 0
	fN = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if fM <= fN {
		fO = fN
		goto cP
	}
	cE = 0
	as = f
	P = cE
	at = z
	Q = fM
	ag = c
	R = cE
	aN = 2649
	S = cE
	T = cE
	au = r
	av = y
	goto c
d:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if cL == 0 {
		goto ab
	}
	gO = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < gO {
		goto ab
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = gP
	if gP != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
ab:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if cM == 0 {
		goto ac
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < gQ {
		goto ac
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = gR
	if gR != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
ac:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if cN == 0 {
		goto ad
	}
	gS = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < gS {
		goto ad
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = gT
	if gT != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
ad:
	if U == 0 {
		goto ae
	}
	gU = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gU {
		goto ae
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gV
	if gV != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ae:
	aB = *(*int32)(unsafe.Add(a, uint32(ah)+88))
	dS = 0
	*(*int32)(unsafe.Add(a, uint32(ah)+88)) = dS
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dS
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dS
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = aB
	if aB != 0 {
		goto df
	}
	gW = 0
	ai = gW
	j = gW
af:
	gZ = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[0])))
	dT = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[14])))
	pn = *(*int32)(unsafe.Add(a, uint32(dT)+12))
	bF = m.Env.X_PyDict_GetItem_KnownHash(m, pm, dT, pn)
	a = m.M
	if bF == 0 {
		goto dg
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < g0 {
		aj = bF
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = g0 + 1
	aj = bF
a5:
	pr = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[20])))
	ps = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	g4 = *(*int32)(unsafe.Add(a, uint32(ps)+72))
	if g4 == 0 {
		goto dh
	}
	pt = m.T0[g4].(func(*base.Module, int32, int32) int32)(m, aj, g3)
	a = m.M
	o = pt
di:
	if o != 0 {
		goto dj
	}
	bQ = aj
	bR = 0
	bS = 2653
	bT = r
u:
	ee = 0
	aY = bQ
	aZ = bR
	a0 = ee
	a1 = bS
	a2 = ee
	a3 = ee
	a4 = bT
f:
	a5 = B
	a6 = aY
	a7 = aZ
	a8 = a0
	a9 = a1
	ba = a2
	bb = a3
	bc = a4
	bd = u
g:
	lM = *(*int32)(unsafe.Add(a, uint32(ah)+92))
	di = *(*int32)(unsafe.Add(a, uint32(lM)))
	*(*int32)(unsafe.Add(a, uint32(lM))) = ay
	if di == 0 {
		goto ag
	}
	lN = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < lN {
		goto ag
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = lO
	if lO != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
ag:
	if n == 0 {
		goto ah
	}
	lP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < lP {
		goto ah
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = lQ
	if lQ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ah:
	if s == 0 {
		goto ai
	}
	lR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < lR {
		goto ai
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = lS
	if lS != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ai:
	as = a5
	P = a6
	at = z
	Q = a7
	ag = c
	R = a8
	aN = a9
	S = ba
	T = bb
	au = bc
	av = bd
	goto c
cQ:
	fX = *(*int32)(unsafe.Add(a, uint32(c)))
	if fX <= 1073741823 {
		goto dk
	}
	aO = f
	cA = c
	aP = z
	aQ = r
	aR = y
	goto r
cT:
	fQ = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fQ {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = fQ + 1
dl:
	dI = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < fR {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(dI))) = fR + 1
dm:
	oR = m.Env.PyException_GetTraceback(m, aT)
	a = m.M
	ay = aT
	n = dI
	s = oR
	goto cU
cV:
	fV = m.Env.PyErr_Occurred(m)
	a = m.M
	if fV == 0 {
		goto a6
	}
	oU = m.G20
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	oW = m.Env.PyErr_GivenExceptionMatches(m, fV, oV)
	a = m.M
	if oW != 0 {
		goto dn
	}
	fW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fW
	B = f
	U = fW
	aA = 2651
	u = y
	goto d
a6:
	dK = Fn783(m, dJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dK
	if dK != 0 {
		az = dK
		goto cX
	}
	B = f
	U = 0
	aA = 2651
	u = y
	goto d
dn:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a6
dk:
	fY = fX + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = fY
	cv = f
	cw = c
	cx = z
	dB = c
	dC = fY
	cy = r
	cz = y
	goto aQ
cY:
	cF = *(*int32)(unsafe.Add(a, uint32(az)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(az)+8))
	fZ = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < fZ {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = fZ + 1
do:
	f0 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < f0 {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = f0 + 1
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cG
	f1 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < f1 {
		goto a7
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = f2
	if f2 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
a7:
	bz = cG
	bh = cF
	f3 = 2
	f4 = b + 264
	goto cZ
h:
	B = f
	U = bE
	aA = cH
	u = y
	goto d
c1:
	D = m.Env.PyObject_GetIter(m, t)
	a = m.M
	if D == 0 {
		bE = bA
		goto h
	}
	gm = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gm {
		goto a8
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gn
	if gn != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
a8:
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dP
	o9 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(o9)+112))
	bi = m.T0[dQ].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bi
	if bi == dP {
		gq = dP
		goto dq
	}
	gp = m.T0[dQ].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = gp
	if gp != 0 {
		goto dr
	}
	gq = 1
dq:
	gr = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gr {
		goto a9
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gs
	if gs != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
a9:
	gt = 0
	pa = Fn1035(m)
	a = m.M
	if pa != 0 {
		bE = gt
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = gq
	gu = m.G1
	if bi != 0 {
		goto ds
	}
	gv = 29282
dt:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = gu + gv
	pb = m.G34
	pc = *(*int32)(unsafe.Add(a, uint32(pb)))
	pd = m.Env.PyErr_Format(m, pc, gu+55781, b+240)
	a = m.M
	B = f
	U = gt
	aA = cH
	u = y
	goto d
du:
	bC = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bC
	gi = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gi {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = gi + 1
dv:
	dN = *(*int32)(unsafe.Add(a, uint32(t)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dN
	gj = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < gj {
		dO = bC
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(dN))) = gj + 1
	dO = bC
	goto aV
aU:
	if bB < 3 {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 2
	o2 = m.G1
	o3 = m.G34
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)))
	o5 = m.Env.PyErr_Format(m, o4, o2+107006, b+208)
	a = m.M
	B = f
	U = bA
	aA = cH
	u = y
	goto d
c0:
	gf = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if gf == 2 {
		goto du
	}
	bB = gf
	goto aU
dw:
	dM = 0
	if bB < dM {
		bE = dM
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bB
	gg = m.G1
	if bB == 1 {
		goto dx
	}
	gh = 29282
dy:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = gg + gh
	o6 = m.G34
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	o8 = m.Env.PyErr_Format(m, o7, gg+55781, b+224)
	a = m.M
	bE = dM
	goto h
dx:
	gh = 107542
	goto dy
dr:
	pe = m.T0[dQ].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	pf = Fn1038(m, pe, 2)
	a = m.M
	if 0 <= pf {
		goto dz
	}
	B = f
	U = D
	aA = cH
	u = y
	goto d
ds:
	gv = 107542
	goto dt
dz:
	gw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gw {
		A = bi
		goto W
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gx
	if gx != 0 {
		A = bi
		goto W
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	A = bi
	goto W
ba:
	B = bD
	U = gN
	aA = 2652
	u = A
	goto d
c4:
	pk = m.G1
	pl = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = c
	dR = 0
	cK = m.Env.PyObject_VectorcallMethod(m, pl, b+264, int32(-2147483646), dR)
	a = m.M
	if cK == dR {
		gN = dR
		goto ba
	}
	gF = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < gF {
		goto s
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = gG
	if gG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
	goto s
aY:
	gE = 0
	pj = m.Env.PyList_Append(m, c, A)
	a = m.M
	if gE <= pj {
		goto s
	}
	gN = gE
	goto ba
df:
	bj = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bj
	gX = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gX {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = gX + 1
dA:
	bk = *(*int32)(unsafe.Add(a, uint32(aB)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bk
	if bk == 0 {
		ai = 0
		j = bj
		goto af
	}
	gY = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gY {
		ai = bk
		j = bj
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = gY + 1
	ai = bk
	j = bj
	goto af
i:
	dh = 0
	aY = dh
	aZ = cf
	a0 = dh
	a1 = cg
	a2 = dh
	a3 = dh
	a4 = ch
	goto f
bb:
	cf = 0
	cg = 2653
	ch = r
	goto i
dg:
	g1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g1 == 0 {
		goto dB
	}
	po = m.G20
	pp = *(*int32)(unsafe.Add(a, uint32(po)))
	pq = m.Env.PyErr_GivenExceptionMatches(m, g1, pp)
	a = m.M
	if pq == 0 {
		goto bb
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dB:
	g2 = Fn783(m, dT)
	a = m.M
	if g2 == 0 {
		goto bb
	}
	aj = g2
	goto a5
dh:
	pu = m.Env.PyObject_GetAttr(m, aj, g3)
	a = m.M
	o = pu
	goto di
bc:
	eW = 0
	aY = eW
	aZ = bJ
	a0 = aU
	a1 = d5
	a2 = eW
	a3 = eW
	a4 = lL
	goto f
bd:
	cf = 0
	cg = 2656
	ch = lK
	goto i
be:
	lG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < lG {
		goto bf
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = lH
	if lH != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bf:
	sq = m.G5
	eT = 0
	sr = Fn1035(m)
	a = m.M
	if sr == eT {
		goto dC
	}
	eU = 0
	aY = eU
	aZ = eT
	a0 = eU
	a1 = aC
	a2 = eU
	a3 = aD
	a4 = sq
	goto f
v:
	qr = m.G26
	if k == qr {
		goto bg
	}
	qs = m.G14
	if k == qs {
		goto bg
	}
	qt = m.G5
	if k != qt {
		goto dD
	}
bg:
	qu = m.G26
	iq = base.B2i32(k == qu)
dE:
	if iq != 0 {
		goto dF
	}
	qv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	qw = m.G11
	if qv != qw {
		goto dG
	}
	ir = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ir <= cU {
		goto bh
	}
	if cU <= ir>>1 {
		goto bh
	}
	is = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < is {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = is + 1
dH:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cU + 1
	qx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(qx+cU<<2))) = d
w:
	iw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iw {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = iw + 1
dI:
	eh = *(*int32)(unsafe.Add(a, uint32(b)+260))
	ix = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < ix {
		goto bi
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = iy
	if iy != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 0
	ei = *(*int32)(unsafe.Add(a, uint32(b)+256))
	iz = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < iz {
		goto bj
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = iA
	if iA != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	ej = *(*int32)(unsafe.Add(a, uint32(b)+252))
	iB = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < iB {
		goto bk
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = iC
	if iC != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
bk:
	iD = *(*int32)(unsafe.Add(a, uint32(ah)+92))
	cW = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = ay
	iE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = iE
	if cW == iE {
		goto aj
	}
	iF = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < iF {
		goto aj
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = iG
	if iG != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
aj:
	if n == 0 {
		goto ak
	}
	iH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < iH {
		goto ak
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = iI
	if iI != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ak:
	if s == 0 {
		goto al
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < iJ {
		goto al
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = iK
	if iK != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
al:
	sp = *(*int32)(unsafe.Add(a, uint32(c)))
	cv = k
	cw = c
	cx = z
	dB = c
	dC = sp
	cy = d
	cz = u
	goto aQ
j:
	qo = m.G5
	ik = *(*int32)(unsafe.Add(a, uint32(qo)))
	if 1073741823 < ik {
		goto bl
	}
	qp = m.G5
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(qp))) = il
	if il != 0 {
		goto bl
	}
	qq = m.G5
	m.Env.X_Py_Dealloc(m, qq)
	a = m.M
bl:
	im = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < im {
		k = aW
		d = aX
		goto v
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = in
	if in != 0 {
		k = aW
		d = aX
		goto v
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	k = aW
	d = aX
	goto v
bm:
	m.Env.X_Py_Dealloc(m, ih)
	a = m.M
	aW = ii
	aX = ij
	goto j
dJ:
	ib = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ib {
		goto bn
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ic
	if ic != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bn:
	qk = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(qk)+112))
	aD = m.T0[ef].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	if aD != 0 {
		goto dK
	}
	lF = 0
	goto be
dj:
	g5 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < g5 {
		goto bo
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = g6
	if g6 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bo:
	if j == o {
		cP = 1
		goto am
	}
	pv = *(*int32)(unsafe.Add(a, uint32(j)+4))
	pw = *(*int32)(unsafe.Add(a, uint32(pv)+84))
	if -1 < pw {
		goto an
	}
	px = int32(*(*uint8)(unsafe.Add(a, uint32(j)+87)))
	if px&64 == 0 {
		goto an
	}
	py = *(*int32)(unsafe.Add(a, uint32(o)+4))
	g7 = *(*int32)(unsafe.Add(a, uint32(py)+84))
	if -1 < g7 {
		goto bp
	}
	pz = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if pz&64 == 0 {
		goto bp
	}
	g8 = 1
	if j == o {
		bG = g8
		goto k
	}
	dU = *(*int32)(unsafe.Add(a, uint32(j)+172))
	if dU == 0 {
		goto dL
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(dU)+8))
	if 1 <= g9 {
		goto dM
	}
	hd = 0
dN:
	cP = hd
am:
	hl = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hl {
		goto bq
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hm
	if hm != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bq:
	if aB == 0 {
		goto br
	}
	pI = *(*int32)(unsafe.Add(a, uint32(aB)+20))
	if pI == ai {
		goto br
	}
	pJ = m.Env.PyException_SetTraceback(m, aB, ai)
	a = m.M
br:
	cQ = *(*int32)(unsafe.Add(a, uint32(ah)+88))
	*(*int32)(unsafe.Add(a, uint32(ah)+88)) = aB
	if cQ == 0 {
		goto ao
	}
	hn = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < hn {
		goto ao
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = ho
	if ho != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
ao:
	if j == 0 {
		goto ap
	}
	hp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hp {
		goto ap
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = hq
	if hq != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ap:
	if ai == 0 {
		goto aq
	}
	hr = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hr {
		goto aq
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hs
	if hs != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aq:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bI
	if cP == bI {
		cf = bI
		cg = aA
		ch = r
		goto i
	}
	ht = m.G1
	Fn780(m, ht+19315, aA, ht+2244)
	a = m.M
	Fn941(m, ah, b+256, b+252, b+260)
	a = m.M
	pK = m.G5
	hu = *(*int32)(unsafe.Add(a, uint32(pK)))
	if 1073741823 < hu {
		goto dO
	}
	pL = m.G5
	*(*int32)(unsafe.Add(a, uint32(pL))) = hu + 1
dO:
	if r == 0 {
		goto ar
	}
	hv = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hv {
		goto ar
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = hw
	if hw != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ar:
	pM = m.G5
	bJ = 0
	d5 = 2655
	aU = Fn948(m, B, bJ, bJ)
	a = m.M
	if aU == bJ {
		cf = bJ
		cg = d5
		ch = pM
		goto i
	}
	hx = m.G1
	pN = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[0])))
	d6 = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[30])))
	pO = *(*int32)(unsafe.Add(a, uint32(d6)+12))
	bK = m.Env.X_PyDict_GetItem_KnownHash(m, pN, d6, pO)
	a = m.M
	if bK == 0 {
		goto dP
	}
	hy = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < hy {
		aV = bK
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = hy + 1
	aV = bK
bs:
	hB = 0
	hC = m.Env.PySequence_Contains(m, aV, aU)
	a = m.M
	pU = m.G5
	if hB <= hC {
		goto dQ
	}
	hD = 0
	aY = aV
	aZ = hB
	a0 = aU
	a1 = d5
	a2 = hD
	a3 = hD
	a4 = pU
	goto f
an:
	pH = m.Env.PyErr_GivenExceptionMatches(m, j, o)
	a = m.M
	cP = pH
	goto am
bp:
	if g7&67108864 == 0 {
		goto an
	}
	dY = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if 1 <= dY {
		goto dR
	}
	d4 = 0
bt:
	cP = d4
	goto am
k:
	hd = bG
	goto dN
dL:
	dX = j
dS:
	if dX == 0 {
		goto dT
	}
	hc = *(*int32)(unsafe.Add(a, uint32(dX)+128))
	if hc != o {
		dX = hc
		goto dS
	}
	bG = g8
	goto k
dM:
	dV = dU + 16
	dW = g9 + -1
dU:
	ha = *(*int32)(unsafe.Add(a, uint32(dV)))
	hb = base.B2i32(ha == o)
	if ha == o {
		bG = hb
		goto k
	}
	if dW != 0 {
		dV = dV + 4
		dW = dW + -1
		goto dU
	}
	bG = hb
	goto k
dT:
	pA = m.G23
	bG = base.B2i32(o == pA)
	goto k
dR:
	dZ = o + 16
	he = dY
dV:
	pB = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if j == pB {
		goto dW
	}
	hf = he + -1
	if hf != 0 {
		dZ = dZ + 4
		he = hf
		goto dV
	}
	d0 = 0
dX:
	bl = *(*int32)(unsafe.Add(a, uint32(o+16+d0<<2)))
	pC = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	pD = *(*int32)(unsafe.Add(a, uint32(pC)+84))
	if -1 < pD {
		goto l
	}
	pE = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+87)))
	if pE&64 == 0 {
		goto l
	}
	cO = 1
	if j == bl {
		bH = cO
		goto m
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(j)+172))
	if d1 == 0 {
		goto dY
	}
	hg = *(*int32)(unsafe.Add(a, uint32(d1)+8))
	if hg < 1 {
		goto l
	}
	d2 = d1 + 16
	hh = hg
dZ:
	pF = *(*int32)(unsafe.Add(a, uint32(d2)))
	if pF == bl {
		bH = cO
		goto m
	}
	hi = hh + -1
	if hi == 0 {
		goto l
	}
	d2 = d2 + 4
	hh = hi
	goto dZ
dW:
	d4 = 1
	goto bt
m:
	d4 = bH
	goto bt
d0:
	bH = 0
	goto m
l:
	hk = d0 + 1
	if hk != dY {
		d0 = hk
		goto dX
	}
	goto d0
dY:
	d3 = j
d1:
	if d3 == 0 {
		goto d2
	}
	hj = *(*int32)(unsafe.Add(a, uint32(d3)+128))
	if hj != bl {
		d3 = hj
		goto d1
	}
	bH = cO
	goto m
d2:
	pG = m.G23
	if bl == pG {
		bH = cO
		goto m
	}
	goto l
dP:
	hz = m.Env.PyErr_Occurred(m)
	a = m.M
	if hz == 0 {
		goto d3
	}
	pP = m.G20
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)))
	pR = m.G5
	pS = m.Env.PyErr_GivenExceptionMatches(m, hz, pQ)
	a = m.M
	if pS == 0 {
		lL = pR
		goto bc
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d3:
	pT = m.G5
	hA = Fn783(m, d6)
	a = m.M
	if hA == 0 {
		lL = pT
		goto bc
	}
	aV = hA
	goto bs
dQ:
	hE = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < hE {
		goto bu
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = hF
	if hF != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bu:
	hG = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < hG {
		goto bv
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = hH
	if hH != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bv:
	pV = m.G5
	if hC != 1 {
		k = B
		d = pV
		goto v
	}
	hI = m.G1
	pW = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[0])))
	d7 = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[31])))
	pX = *(*int32)(unsafe.Add(a, uint32(d7)+12))
	bL = m.Env.X_PyDict_GetItem_KnownHash(m, pW, d7, pX)
	a = m.M
	if bL == 0 {
		goto d4
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < hJ {
		ak = bL
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = hJ + 1
	ak = bL
bw:
	p3 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	p4 = m.G32
	if p3 == p4 {
		goto d5
	}
	hQ = -2147483647
	bm = 0
	bM = ak
	hR = aS
d6:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bm
	h = Fn772(m, bM, hR, hQ)
	a = m.M
	if bm == 0 {
		goto as
	}
	hS = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < hS {
		goto as
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = hT
	if hT != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
as:
	hU = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hU {
		goto bx
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hV
	if hV != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
bx:
	p5 = m.G5
	cR = 0
	aC = 2656
	if h == cR {
		cf = cR
		cg = aC
		ch = p5
		goto i
	}
	hW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	p6 = m.G13
	if hW == p6 {
		goto d7
	}
	p7 = m.G11
	if hW != p7 {
		goto d8
	}
	hX = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if hX != 2 {
		bN = hX
		goto by
	}
	hY = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(hY)))
	hZ = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < hZ {
		h0 = hY
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = hZ + 1
	p8 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	h0 = p8
d9:
	ea = *(*int32)(unsafe.Add(a, uint32(h0)+4))
	h1 = *(*int32)(unsafe.Add(a, uint32(ea)))
	if h1 <= 1073741823 {
		h7 = h1
		ed = ea
		h8 = cS
		goto bz
	}
	bO = ea
	bP = cS
bA:
	h9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < h9 {
		aW = bO
		aX = bP
		goto j
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ia
	if ia == 0 {
		ih = h
		ii = bO
		ij = bP
		goto bm
	}
	aW = bO
	aX = bP
	goto j
d4:
	hK = m.Env.PyErr_Occurred(m)
	a = m.M
	if hK == 0 {
		goto ea
	}
	pY = m.G20
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)))
	p0 = m.G5
	p1 = m.Env.PyErr_GivenExceptionMatches(m, hK, pZ)
	a = m.M
	if p1 == 0 {
		lK = p0
		goto bd
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ea:
	p2 = m.G5
	hL = Fn783(m, d7)
	a = m.M
	if hL == 0 {
		lK = p2
		goto bd
	}
	ak = hL
	goto bw
d5:
	d8 = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	hM = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < hM {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = hM + 1
eb:
	hN = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < hN {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(d8))) = hN + 1
ec:
	hO = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hO {
		goto bB
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hP
	if hP != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bB:
	hQ = 2
	bm = d9
	bM = d8
	hR = b + 264
	goto d6
d8:
	qj = m.G5
	E = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if E != 0 {
		goto dJ
	}
	bQ = h
	bR = cR
	bS = aC
	bT = qj
	goto u
bz:
	*(*int32)(unsafe.Add(a, uint32(ed))) = h7 + 1
	bO = ed
	bP = h8
	goto bA
ed:
	cT = *(*int32)(unsafe.Add(a, uint32(h)+16))
	h5 = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < h5 {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = h5 + 1
ee:
	ec = *(*int32)(unsafe.Add(a, uint32(h)+20))
	h6 = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741824 <= h6 {
		bO = ec
		bP = cT
		goto bA
	}
	h7 = h6
	ed = ec
	h8 = cT
	goto bz
by:
	if bN < 3 {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 2
	p9 = m.G1
	qa = m.G34
	qb = *(*int32)(unsafe.Add(a, uint32(qa)))
	qc = m.Env.PyErr_Format(m, qb, p9+107006, b+160)
	a = m.M
	qd = m.G5
	bQ = h
	bR = cR
	bS = aC
	bT = qd
	goto u
d7:
	h2 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if h2 == 2 {
		goto ed
	}
	bN = h2
	goto by
ef:
	eb = 0
	qe = m.G5
	if bN < eb {
		bQ = h
		bR = eb
		bS = aC
		bT = qe
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bN
	h3 = m.G1
	if bN == 1 {
		goto eg
	}
	h4 = 29282
eh:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = h3 + h4
	qf = m.G34
	qg = *(*int32)(unsafe.Add(a, uint32(qf)))
	qh = m.Env.PyErr_Format(m, qg, h3+55781, b+176)
	a = m.M
	qi = m.G5
	bQ = h
	bR = eb
	bS = aC
	bT = qi
	goto u
eg:
	h4 = 107542
	goto eh
dK:
	bU = m.T0[ef].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	if bU == 0 {
		lF = 1
		goto be
	}
	id = 0
	ql = m.T0[ef].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	qm = Fn1038(m, ql, 2)
	a = m.M
	qn = m.G5
	if !(id <= qm) {
		aY = 0
		aZ = id
		a0 = bU
		a1 = aC
		a2 = E
		a3 = aD
		a4 = qn
		goto f
	}
	ie = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ie {
		aW = bU
		aX = aD
		goto j
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ig
	if ig != 0 {
		aW = bU
		aX = aD
		goto j
	}
	ih = E
	ii = bU
	ij = aD
	goto bm
n:
	a5 = k
	a6 = b9
	a7 = ca
	a8 = cb
	a9 = cc
	ba = cd
	bb = ce
	bc = d
	bd = u
	goto g
bC:
	lE = 0
	b9 = lE
	ca = lA
	cb = lE
	cc = lB
	cd = lC
	ce = lD
	goto n
at:
	lA = eQ
	lB = eR
	lC = eS
	lD = 0
	goto bC
x:
	eQ = df
	eR = dg
	eS = 0
	goto at
dD:
	io = 0
	ip = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if io <= ip {
		iq = ip
		goto dE
	}
	df = io
	dg = 2657
	goto x
bD:
	df = lz
	dg = 2658
	goto x
dF:
	bn = 0
	iL = 2660
	p = Fn948(m, k, bn, bn)
	a = m.M
	if p == bn {
		eP = iL
		goto au
	}
	iM = 1
	qB = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[45])))
	if p == iN {
		cX = iM
		goto av
	}
	qC = m.G5
	if p == qC {
		goto bE
	}
	qD = *(*int32)(unsafe.Add(a, uint32(p)+4))
	qE = m.G33
	if qD != qE {
		goto ei
	}
	qF = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if qF != 1 {
		goto bE
	}
	bV = *(*int32)(unsafe.Add(a, uint32(p)+16))
	ek = bV & 32
	iO = int32(uint32(bV)>>2) & 7
	if iO == 1 {
		goto ej
	}
	if iO != 2 {
		goto ek
	}
	if ek == 0 {
		goto el
	}
	if bV&64 != 0 {
		goto em
	}
	iP = 28
en:
	qG = int32(*(*uint16)(unsafe.Add(a, uint32(p+iP))))
	bW = qG
y:
	if bW == 59 {
		cX = iM
		goto av
	}
bE:
	cX = 0
av:
	iV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < iV {
		goto bF
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = iW
	if iW != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bF:
	if cX == 0 {
		goto eo
	}
	qP = m.G5
	if d == qP {
		goto o
	}
	qQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	qR = m.G11
	if qQ != qR {
		goto ep
	}
	iX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if iX <= cY {
		goto bG
	}
	if cY <= iX>>1 {
		goto bG
	}
	iY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iY {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = iY + 1
eq:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cY + 1
	qS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(qS+cY<<2))) = d
o:
	qW = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(qW)+uint32(_consts[13])))
	qX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i3 = *(*int32)(unsafe.Add(a, uint32(qX)+72))
	if i3 == 0 {
		goto er
	}
	qY = m.T0[i3].(func(*base.Module, int32, int32) int32)(m, c, i2)
	a = m.M
	v = qY
es:
	bX = 2663
	if v == 0 {
		eP = bX
		goto au
	}
	i4 = m.G1
	q0 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[0])))
	em = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[14])))
	q1 = *(*int32)(unsafe.Add(a, uint32(em)+12))
	bY = m.Env.X_PyDict_GetItem_KnownHash(m, q0, em, q1)
	a = m.M
	if bY == 0 {
		goto et
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < i5 {
		al = bY
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = i5 + 1
	al = bY
bH:
	q5 = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[15])))
	q6 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	i9 = *(*int32)(unsafe.Add(a, uint32(q6)+72))
	if i9 == 0 {
		goto eu
	}
	q7 = m.T0[i9].(func(*base.Module, int32, int32) int32)(m, al, i8)
	a = m.M
	am = q7
ev:
	if am != 0 {
		goto ew
	}
	eK = v
	eL = 0
	eM = bX
	eN = al
	eO = bn
bI:
	b9 = eK
	ca = eL
	cb = 0
	cc = eM
	cd = eN
	ce = eO
	goto n
dG:
	qz = m.G1
	qA = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = c
	eg = 0
	cV = m.Env.PyObject_VectorcallMethod(m, qA, b+264, int32(-2147483646), eg)
	a = m.M
	if cV == eg {
		lz = eg
		goto bD
	}
	iu = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < iu {
		goto w
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = iv
	if iv != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
	goto w
bh:
	it = 0
	qy = m.Env.PyList_Append(m, c, d)
	a = m.M
	if it <= qy {
		goto w
	}
	lz = it
	goto bD
au:
	ly = 0
	lA = ly
	lB = eP
	lC = ly
	lD = bn
	goto bC
bJ:
	lx = 0
	eK = lu
	eL = lv
	eM = lw
	eN = lx
	eO = lx
	goto bI
ei:
	iT = 0
	qO = m.Env.PyObject_RichCompare(m, p, iN, int32(2))
	a = m.M
	iU = Fn963(m, qO)
	a = m.M
	if iU < iT {
		lu = p
		lv = iT
		lw = iL
		goto bJ
	}
	cX = iU
	goto av
ek:
	if ek == 0 {
		goto ex
	}
	if bV&64 != 0 {
		goto ey
	}
	iR = 28
ez:
	iS = p + iR
eA:
	qN = *(*int32)(unsafe.Add(a, uint32(iS)))
	bW = qN
	goto y
el:
	qK = *(*int32)(unsafe.Add(a, uint32(p)+28))
	qL = int32(*(*uint16)(unsafe.Add(a, uint32(qK))))
	bW = qL
	goto y
ej:
	if ek == 0 {
		goto eB
	}
	if bV&64 != 0 {
		goto eC
	}
	iQ = 28
eD:
	qH = int32(*(*uint8)(unsafe.Add(a, uint32(p+iQ))))
	bW = qH
	goto y
em:
	iP = 20
	goto en
eB:
	qI = *(*int32)(unsafe.Add(a, uint32(p)+28))
	qJ = int32(*(*uint8)(unsafe.Add(a, uint32(qI))))
	bW = qJ
	goto y
eC:
	iQ = 20
	goto eD
ex:
	qM = *(*int32)(unsafe.Add(a, uint32(p)+28))
	iS = qM
	goto eA
ey:
	iR = 20
	goto ez
bK:
	df = lt
	dg = 2662
	goto x
bL:
	ls = 0
	eK = v
	eL = ls
	eM = bX
	eN = ls
	eO = bn
	goto bI
bM:
	eP = 2666
	goto au
bN:
	lo = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < lo {
		goto bO
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = lp
	if lp != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bO:
	eJ = 0
	sl = Fn1035(m)
	a = m.M
	if sl == eJ {
		goto eE
	}
	eQ = aE
	eR = b2
	eS = eJ
	goto at
aw:
	eI = 0
	a5 = H
	a6 = eI
	a7 = eF
	a8 = eI
	a9 = eG
	ba = eH
	bb = eI
	bc = d
	bd = g
	goto g
bP:
	eF = 0
	eG = ll
	eH = lm
	goto aw
bQ:
	ll = 2669
	lm = lk
	goto bP
z:
	lj = 0
	a5 = H
	a6 = lj
	a7 = db
	a8 = dc
	a9 = dd
	ba = de
	bb = lj
	bc = d
	bd = g
	goto g
ax:
	db = eE
	dc = L
	dd = 2670
	de = 0
	goto z
p:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if c7 == 0 {
		goto ay
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < k3 {
		goto ay
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = k4
	if k4 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
ay:
	k5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = k5
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if c8 == k5 {
		goto az
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < k6 {
		goto az
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = k7
	if k7 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
az:
	k8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = k8
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if c9 == k8 {
		goto aA
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < k9 {
		goto aA
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = la
	if la != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
aA:
	lb = *(*int32)(unsafe.Add(a, uint32(ah)+92))
	da = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*int32)(unsafe.Add(a, uint32(lb))) = ay
	lc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = lc
	if da == lc {
		goto aB
	}
	ld = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < ld {
		goto aB
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = le
	if le != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
aB:
	if n == 0 {
		goto aC
	}
	lf = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < lf {
		goto aC
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = lg
	if lg != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aC:
	if s == 0 {
		l = aH
		C = d
		I = aI
		goto e
	}
	lh = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < lh {
		l = aH
		C = d
		I = aI
		goto e
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = li
	if li == 0 {
		lT = aH
		lU = d
		lV = aI
		goto c6
	}
	l = aH
	C = d
	I = aI
	goto e
bR:
	m.Env.X_Py_Dealloc(m, k2)
	a = m.M
	aH = k0
	aI = k1
	goto p
eo:
	jy = m.G1
	rj = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[0])))
	ep = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[46])))
	rk = *(*int32)(unsafe.Add(a, uint32(ep)+12))
	b0 = m.Env.X_PyDict_GetItem_KnownHash(m, rj, ep, rk)
	a = m.M
	if b0 == 0 {
		goto eF
	}
	jz = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < jz {
		an = b0
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = jz + 1
	an = b0
bS:
	ro = *(*int32)(unsafe.Add(a, uint32(an)+4))
	rp = m.G32
	if ro == rp {
		goto eG
	}
	bp = 0
	b1 = an
	jG = -2147483647
	jH = aS
eH:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bp
	w = Fn772(m, b1, jH, jG)
	a = m.M
	if bp == 0 {
		goto aD
	}
	jI = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < jI {
		goto aD
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = jJ
	if jJ != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
aD:
	jK = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < jK {
		goto bT
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = jL
	if jL != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
bT:
	F = 0
	b2 = 2666
	if w == F {
		df = F
		dg = b2
		goto x
	}
	jM = *(*int32)(unsafe.Add(a, uint32(w)+4))
	rq = m.G13
	if jM == rq {
		goto eI
	}
	rr = m.G11
	if jM != rr {
		goto eJ
	}
	jN = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if jN != 2 {
		b3 = jN
		goto bU
	}
	jO = *(*int32)(unsafe.Add(a, uint32(w)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(jO)))
	jP = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < jP {
		jQ = jO
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = jP + 1
	rs = *(*int32)(unsafe.Add(a, uint32(w)+12))
	jQ = rs
eK:
	es = *(*int32)(unsafe.Add(a, uint32(jQ)+4))
	jR = *(*int32)(unsafe.Add(a, uint32(es)))
	if jR <= 1073741823 {
		ev = es
		jX = jR
		jY = c2
		goto bV
	}
	b4 = es
	b5 = c2
bW:
	jZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < jZ {
		H = b4
		g = b5
		goto A
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = j0
	if j0 == 0 {
		j6 = b4
		j7 = w
		j8 = b5
		goto bX
	}
	H = b4
	g = b5
A:
	if u == 0 {
		goto aE
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < j9 {
		goto aE
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ka
	if ka != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aE:
	kb = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < kb {
		goto bY
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = kc
	if kc != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bY:
	rD = m.G26
	if d == rD {
		goto bZ
	}
	rE = m.G14
	if d == rE {
		goto bZ
	}
	rF = m.G5
	if d != rF {
		goto eL
	}
bZ:
	rG = m.G26
	kf = base.B2i32(d == rG)
eM:
	if kf == 0 {
		goto B
	}
	ey = 2668
	aF = m.Env.PyList_New(m, int32(1))
	a = m.M
	if aF != 0 {
		goto eN
	}
	eF = F
	eG = ey
	eH = 0
	goto aw
ep:
	qU = m.G1
	qV = *(*int32)(unsafe.Add(a, uint32(qU)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = c
	el = 0
	cZ = m.Env.PyObject_VectorcallMethod(m, qV, b+264, int32(-2147483646), el)
	a = m.M
	if cZ == el {
		lt = el
		goto bK
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < i0 {
		goto o
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = i1
	if i1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
	goto o
bG:
	iZ = 0
	qT = m.Env.PyList_Append(m, c, d)
	a = m.M
	if iZ <= qT {
		goto o
	}
	lt = iZ
	goto bK
er:
	qZ = m.Env.PyObject_GetAttr(m, c, i2)
	a = m.M
	v = qZ
	goto es
et:
	i6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i6 == 0 {
		goto eO
	}
	q2 = m.G20
	q3 = *(*int32)(unsafe.Add(a, uint32(q2)))
	q4 = m.Env.PyErr_GivenExceptionMatches(m, i6, q3)
	a = m.M
	if q4 == 0 {
		goto bL
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eO:
	i7 = Fn783(m, em)
	a = m.M
	if i7 == 0 {
		goto bL
	}
	al = i7
	goto bH
eu:
	q8 = m.Env.PyObject_GetAttr(m, al, i8)
	a = m.M
	am = q8
	goto ev
ew:
	ja = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ja {
		goto b0
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = jb
	if jb != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
b0:
	q9 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	ra = m.G32
	if q9 == ra {
		goto eP
	}
	bZ = am
	bo = 0
	jg = -2147483647
	jh = aS
eQ:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bo
	rb = m.G1
	rc = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = rc
	V = Fn772(m, bZ, jh, jg)
	a = m.M
	if bo == 0 {
		goto aF
	}
	ji = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ji {
		goto aF
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = jj
	if jj != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
aF:
	jk = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < jk {
		goto b1
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = jl
	if jl != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
b1:
	if V != 0 {
		goto eR
	}
	lu = v
	lv = 0
	lw = bX
	goto bJ
eP:
	en = *(*int32)(unsafe.Add(a, uint32(am)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(am)+12))
	jc = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < jc {
		goto eS
	}
	*(*int32)(unsafe.Add(a, uint32(eo))) = jc + 1
eS:
	jd = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < jd {
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(en))) = jd + 1
eT:
	je = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < je {
		goto b2
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = jf
	if jf != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
b2:
	bZ = en
	bo = eo
	jg = 2
	jh = b + 264
	goto eQ
eR:
	rd = *(*int32)(unsafe.Add(a, uint32(v)+4))
	re = m.G11
	if rd != re {
		goto eU
	}
	jm = *(*int32)(unsafe.Add(a, uint32(v)+16))
	c0 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if jm <= c0 {
		goto b3
	}
	if c0 <= jm>>1 {
		goto b3
	}
	jn = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < jn {
		goto eV
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = jn + 1
eV:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = c0 + 1
	rf = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(rf+c0<<2))) = V
C:
	ju = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ju {
		goto b4
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = jv
	if jv != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
b4:
	jw = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < jw {
		aH = k
		aI = u
		goto p
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = jx
	if jx == 0 {
		k0 = k
		k1 = u
		k2 = V
		goto bR
	}
	aH = k
	aI = u
	goto p
eW:
	js = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < js {
		goto C
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = jt
	if jt != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
	goto C
b5:
	jr = 0
	b9 = v
	ca = jq
	cb = V
	cc = bX
	cd = jr
	ce = jr
	goto n
eU:
	rh = m.G1
	ri = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = v
	jp = 0
	c1 = m.Env.PyObject_VectorcallMethod(m, ri, b+264, int32(-2147483646), jp)
	a = m.M
	if c1 != 0 {
		goto eW
	}
	jq = jp
	goto b5
b3:
	jo = 0
	rg = m.Env.PyList_Append(m, v, V)
	a = m.M
	if rg < jo {
		jq = jo
		goto b5
	}
	goto C
eF:
	jA = m.Env.PyErr_Occurred(m)
	a = m.M
	if jA == 0 {
		goto eX
	}
	rl = m.G20
	rm = *(*int32)(unsafe.Add(a, uint32(rl)))
	rn = m.Env.PyErr_GivenExceptionMatches(m, jA, rm)
	a = m.M
	if rn == 0 {
		goto bM
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eX:
	jB = Fn783(m, ep)
	a = m.M
	if jB == 0 {
		goto bM
	}
	an = jB
	goto bS
eG:
	eq = *(*int32)(unsafe.Add(a, uint32(an)+8))
	er = *(*int32)(unsafe.Add(a, uint32(an)+12))
	jC = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < jC {
		goto eY
	}
	*(*int32)(unsafe.Add(a, uint32(er))) = jC + 1
eY:
	jD = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < jD {
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(eq))) = jD + 1
eZ:
	jE = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < jE {
		goto b6
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = jF
	if jF != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
b6:
	bp = er
	b1 = eq
	jG = 2
	jH = b + 264
	goto eH
bX:
	m.Env.X_Py_Dealloc(m, j7)
	a = m.M
	H = j6
	g = j8
	goto A
e0:
	j1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < j1 {
		goto b7
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = j2
	if j2 != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
b7:
	rA = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(rA)+112))
	aE = m.T0[ex].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	if aE != 0 {
		goto e1
	}
	ln = 0
	goto bN
D:
	ew = 0
	b9 = ew
	ca = c4
	cb = w
	cc = b2
	cd = ew
	ce = ew
	goto n
eJ:
	G = m.Env.PyObject_GetIter(m, w)
	a = m.M
	if G != 0 {
		goto e0
	}
	c4 = F
	goto D
bV:
	*(*int32)(unsafe.Add(a, uint32(ev))) = jX + 1
	b4 = ev
	b5 = jY
	goto bW
e2:
	c3 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	jV = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < jV {
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = jV + 1
e3:
	eu = *(*int32)(unsafe.Add(a, uint32(w)+20))
	jW = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741824 <= jW {
		b4 = eu
		b5 = c3
		goto bW
	}
	ev = eu
	jX = jW
	jY = c3
	goto bV
bU:
	if b3 < 3 {
		goto e4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 2
	rt = m.G1
	ru = m.G34
	rv = *(*int32)(unsafe.Add(a, uint32(ru)))
	rw = m.Env.PyErr_Format(m, rv, rt+107006, b+112)
	a = m.M
	c4 = F
	goto D
eI:
	jS = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if jS == 2 {
		goto e2
	}
	b3 = jS
	goto bU
e4:
	et = 0
	if b3 < et {
		c4 = et
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b3
	jT = m.G1
	if b3 == 1 {
		goto e5
	}
	jU = 29282
e6:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = jT + jU
	rx = m.G34
	ry = *(*int32)(unsafe.Add(a, uint32(rx)))
	rz = m.Env.PyErr_Format(m, ry, jT+55781, b+128)
	a = m.M
	c4 = et
	goto D
e5:
	jU = 107542
	goto e6
e1:
	b6 = m.T0[ex].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	if b6 == 0 {
		ln = 1
		goto bN
	}
	j3 = 0
	rB = m.T0[ex].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	rC = Fn1038(m, rB, 2)
	a = m.M
	if !(j3 <= rC) {
		b9 = b6
		ca = aE
		cb = 0
		cc = b2
		cd = j3
		ce = G
		goto n
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < j4 {
		H = b6
		g = aE
		goto A
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = j5
	if j5 != 0 {
		H = b6
		g = aE
		goto A
	}
	j6 = b6
	j7 = G
	j8 = aE
	goto bX
eL:
	kd = 0
	ke = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if kd <= ke {
		kf = ke
		goto eM
	}
	ll = 2667
	lm = kd
	goto bP
B:
	rQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	rR = m.G11
	if rQ != rR {
		goto e7
	}
	kn = *(*int32)(unsafe.Add(a, uint32(c)+16))
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if kn <= c5 {
		goto b8
	}
	if c5 <= kn>>1 {
		goto b8
	}
	ko = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ko {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ko + 1
e8:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c5 + 1
	rS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(rS+c5<<2))) = g
E:
	rW = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(rW)+uint32(_consts[13])))
	rX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kt = *(*int32)(unsafe.Add(a, uint32(rX)+72))
	if kt == 0 {
		goto e9
	}
	rY = m.T0[kt].(func(*base.Module, int32, int32) int32)(m, c, ks)
	a = m.M
	L = rY
fa:
	if L != 0 {
		goto fb
	}
	eF = F
	eG = 2670
	eH = 0
	goto aw
eN:
	kg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < kg {
		goto fc
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = kg + 1
fc:
	rH = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	*(*int32)(unsafe.Add(a, uint32(rH))) = d
	kh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ki = *(*int32)(unsafe.Add(a, uint32(kh)+56))
	if ki == 0 {
		goto fd
	}
	kj = *(*int32)(unsafe.Add(a, uint32(ki)+8))
	if kj != 0 {
		goto fe
	}
fd:
	rI = *(*int32)(unsafe.Add(a, uint32(kh)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = rI
	rJ = m.G1
	rK = m.G16
	rL = *(*int32)(unsafe.Add(a, uint32(rK)))
	rM = m.Env.PyErr_Format(m, rL, rJ+10760, b+96)
	a = m.M
	db = F
	dc = aF
	dd = ey
	de = 0
	goto z
fe:
	kk = 0
	rN = m.G1
	rO = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[37])))
	rP = m.T0[kj].(func(*base.Module, int32, int32, int32) int32)(m, g, rO, aF)
	a = m.M
	if !(kk <= rP) {
		db = 0
		dc = aF
		dd = ey
		de = kk
		goto z
	}
	kl = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < kl {
		goto B
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = km
	if km != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	goto B
e7:
	rU = m.G1
	rV = *(*int32)(unsafe.Add(a, uint32(rU)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = c
	ez = 0
	c6 = m.Env.PyObject_VectorcallMethod(m, rV, b+264, int32(-2147483646), ez)
	a = m.M
	if c6 == ez {
		lk = ez
		goto bQ
	}
	kq = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < kq {
		goto E
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = kr
	if kr != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
	goto E
b8:
	kp = 0
	rT = m.Env.PyList_Append(m, c, g)
	a = m.M
	if kp <= rT {
		goto E
	}
	lk = kp
	goto bQ
e9:
	rZ = m.Env.PyObject_GetAttr(m, c, ks)
	a = m.M
	L = rZ
	goto fa
fb:
	ku = m.G1
	r0 = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[0])))
	eA = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[14])))
	r1 = *(*int32)(unsafe.Add(a, uint32(eA)+12))
	b7 = m.Env.X_PyDict_GetItem_KnownHash(m, r0, eA, r1)
	a = m.M
	if b7 == 0 {
		goto ff
	}
	kv = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < kv {
		ao = b7
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = kv + 1
	ao = b7
b9:
	r5 = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[15])))
	r6 = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	kz = *(*int32)(unsafe.Add(a, uint32(r6)+72))
	if kz == 0 {
		goto fg
	}
	r7 = m.T0[kz].(func(*base.Module, int32, int32) int32)(m, ao, ky)
	a = m.M
	N = r7
fh:
	if N != 0 {
		goto fi
	}
	kA = 0
	a5 = H
	a6 = kA
	a7 = F
	a8 = L
	a9 = 2670
	ba = kA
	bb = ao
	bc = d
	bd = g
	goto g
ff:
	kw = m.Env.PyErr_Occurred(m)
	a = m.M
	if kw == 0 {
		goto fj
	}
	r2 = m.G20
	r3 = *(*int32)(unsafe.Add(a, uint32(r2)))
	r4 = m.Env.PyErr_GivenExceptionMatches(m, kw, r3)
	a = m.M
	if r4 == 0 {
		eE = F
		goto ax
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fj:
	kx = Fn783(m, eA)
	a = m.M
	if kx == 0 {
		eE = F
		goto ax
	}
	ao = kx
	goto b9
fg:
	r8 = m.Env.PyObject_GetAttr(m, ao, ky)
	a = m.M
	N = r8
	goto fh
fi:
	kB = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < kB {
		goto ca
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = kC
	if kC != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ca:
	r9 = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[48])))
	kD = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < kD {
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = kD + 1
fk:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = g
	sa = m.G1
	sb = *(*int32)(unsafe.Add(a, uint32(sa)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bq
	aG = m.Env.PyObject_VectorcallMethod(m, sb, b+264, int32(-2147483646), int32(0))
	a = m.M
	kE = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < kE {
		goto cb
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = kF
	if kF != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
cb:
	kG = 2671
	if aG == 0 {
		db = F
		dc = L
		dd = kG
		de = N
		goto z
	}
	kH = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	sc = m.G33
	if kH == sc {
		goto fl
	}
	sd = m.G5
	if aG != sd {
		kI = m.G1
		se = *(*int32)(unsafe.Add(a, uint32(kH)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+80)) = kI + 29556
		*(*int32)(unsafe.Add(a, uint32(b)+84)) = se
		sf = m.G16
		sg = *(*int32)(unsafe.Add(a, uint32(sf)))
		sh = m.Env.PyErr_Format(m, sg, kI+29047, b+80)
		a = m.M
		a5 = H
		a6 = 0
		a7 = F
		a8 = L
		a9 = kG
		ba = N
		bb = aG
		bc = d
		bd = g
		goto g
	}
fl:
	si = *(*int32)(unsafe.Add(a, uint32(N)+4))
	sj = m.G32
	if si == sj {
		goto fm
	}
	br = 0
	kN = aS
	kO = -2147483647
	b8 = N
fn:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = br
	bs = Fn772(m, b8, kN, kO)
	a = m.M
	if br == 0 {
		goto aG
	}
	kP = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < kP {
		goto aG
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = kQ
	if kQ != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aG:
	kR = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < kR {
		goto cc
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = kS
	if kS != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
cc:
	kT = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < kT {
		goto cd
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = kU
	if kU != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
cd:
	eD = 0
	if bs == eD {
		eE = eD
		goto ax
	}
	sk = Fn1026(m, L, bs)
	a = m.M
	if sk != -1 {
		goto fo
	}
	kV = 0
	a5 = H
	a6 = bs
	a7 = eD
	a8 = L
	a9 = 2670
	ba = kV
	bb = kV
	bc = d
	bd = g
	goto g
fm:
	eB = *(*int32)(unsafe.Add(a, uint32(N)+8))
	eC = *(*int32)(unsafe.Add(a, uint32(N)+12))
	kJ = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < kJ {
		goto fp
	}
	*(*int32)(unsafe.Add(a, uint32(eC))) = kJ + 1
fp:
	kK = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < kK {
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(eB))) = kK + 1
fq:
	kL = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < kL {
		goto ce
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = kM
	if kM != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ce:
	br = eC
	kN = b + 264
	kO = 2
	b8 = eB
	goto fn
fo:
	kW = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < kW {
		goto cf
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = kX
	if kX != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
cf:
	kY = *(*int32)(unsafe.Add(a, uint32(bs)))
	if !(kY <= 1073741823) {
		aH = H
		aI = g
		goto p
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = kZ
	if kZ != 0 {
		aH = H
		aI = g
		goto p
	}
	k0 = H
	k1 = g
	k2 = bs
	goto bR
eE:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ln
	lq = m.G1
	if aE != 0 {
		goto fr
	}
	lr = 29282
fs:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = lq + lr
	sm = m.G34
	sn = *(*int32)(unsafe.Add(a, uint32(sm)))
	so = m.Env.PyErr_Format(m, sn, lq+55781, b+144)
	a = m.M
	eQ = aE
	eR = b2
	eS = eJ
	goto at
fr:
	lr = 107542
	goto fs
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = lF
	lI = m.G1
	if aD != 0 {
		goto ft
	}
	lJ = 29282
fu:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = lI + lJ
	ss = m.G34
	st = *(*int32)(unsafe.Add(a, uint32(ss)))
	su = m.Env.PyErr_Format(m, st, lI+55781, b+192)
	a = m.M
	eV = 0
	sv = m.G5
	aY = eV
	aZ = eT
	a0 = eV
	a1 = aC
	a2 = eV
	a3 = aD
	a4 = sv
	goto f
ft:
	lJ = 107542
	goto fu
cg:
	tM = m.G26
	if i == tM {
		goto ch
	}
	tN = m.G14
	if i == tN {
		goto ch
	}
	tO = m.G5
	if i != tO {
		goto fv
	}
ch:
	tP = m.G26
	nO = base.B2i32(i == tP)
fw:
	if nO == 0 {
		f = i
		r = C
		y = aa
		z = Z
		goto aR
	}
	nP = m.G1
	tQ = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[0])))
	fl = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[23])))
	tR = *(*int32)(unsafe.Add(a, uint32(fl)+12))
	cu = m.Env.X_PyDict_GetItem_KnownHash(m, tQ, fl, tR)
	a = m.M
	if cu == 0 {
		goto fx
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < nQ {
		goto fy
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = nQ + 1
fy:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cu
	bf = cu
fz:
	tV = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[49])))
	tW = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	nU = *(*int32)(unsafe.Add(a, uint32(tW)+64))
	if nU == 0 {
		goto fA
	}
	tX = m.G1
	tY = m.Env.Py_EnterRecursiveCall(m, tX+14230)
	a = m.M
	if tY != 0 {
		goto aH
	}
	nV = 0
	fn = m.T0[nU].(func(*base.Module, int32, int32, int32) int32)(m, bf, nT, nV)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fn == nV {
		goto fB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fn
	ar = fn
fC:
	nX = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < nX {
		goto ci
	}
	nY = nX + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = nY
	if nY != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	t3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t4 = m.G11
	if t3 != t4 {
		goto fD
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if nZ <= dv {
		goto cj
	}
	if dv <= nZ>>1 {
		goto cj
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < n0 {
		goto fE
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = n0 + 1
fE:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dv + 1
	t5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(t5+dv<<2))) = ar
F:
	n4 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < n4 {
		goto ck
	}
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = n5
	if n5 != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ck:
	n6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = n6
	n7 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)+56))
	if n8 == n6 {
		goto fF
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)+4))
	if n9 != 0 {
		goto fG
	}
fF:
	t9 = *(*int32)(unsafe.Add(a, uint32(n7)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = t9
	ua = m.G1
	ub = m.G16
	uc = *(*int32)(unsafe.Add(a, uint32(ub)))
	ud = m.Env.PyErr_Format(m, uc, ua+71878, b)
	a = m.M
	oa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = oa
	ab = i
	ac = Z
	ad = oa
	ae = 2684
	af = aa
	goto a
a0:
	i = l
	Z = z
	aa = I
	goto cg
c7:
	lW = 0
	lX = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if lW <= lX {
		lY = lX
		goto c8
	}
	ds = lW
	dt = 2672
	goto aa
c9:
	sC = *(*int32)(unsafe.Add(a, uint32(q)+4))
	sD = m.G33
	if sC != sD {
		goto fH
	}
	sE = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if sE != 1 {
		goto fI
	}
	ci = *(*int32)(unsafe.Add(a, uint32(q)+16))
	eX = ci & 32
	l3 = int32(uint32(ci)>>2) & 7
	if l3 == 1 {
		goto fJ
	}
	if l3 != 2 {
		goto fK
	}
	if eX == 0 {
		goto fL
	}
	if ci&64 != 0 {
		goto fM
	}
	l4 = 28
fN:
	sF = int32(*(*uint16)(unsafe.Add(a, uint32(q+l4))))
	cj = sF
G:
	if cj == 59 {
		ck = l1
		goto t
	}
fI:
	ck = 1
	goto t
fH:
	l8 = 0
	sN = m.Env.PyObject_RichCompare(m, q, l2, int32(3))
	a = m.M
	l9 = Fn963(m, sN)
	a = m.M
	if l9 < l8 {
		ds = l8
		dt = lZ
		goto aa
	}
	ck = l9
	goto t
fK:
	if eX == 0 {
		goto fO
	}
	if ci&64 != 0 {
		goto fP
	}
	l6 = 28
fQ:
	l7 = q + l6
fR:
	sM = *(*int32)(unsafe.Add(a, uint32(l7)))
	cj = sM
	goto G
fL:
	sJ = *(*int32)(unsafe.Add(a, uint32(q)+28))
	sK = int32(*(*uint16)(unsafe.Add(a, uint32(sJ))))
	cj = sK
	goto G
fJ:
	if eX == 0 {
		goto fS
	}
	if ci&64 != 0 {
		goto fT
	}
	l5 = 28
fU:
	sG = int32(*(*uint8)(unsafe.Add(a, uint32(q+l5))))
	cj = sG
	goto G
fM:
	l4 = 20
	goto fN
fS:
	sH = *(*int32)(unsafe.Add(a, uint32(q)+28))
	sI = int32(*(*uint8)(unsafe.Add(a, uint32(sH))))
	cj = sI
	goto G
fT:
	l5 = 20
	goto fU
fO:
	sL = *(*int32)(unsafe.Add(a, uint32(q)+28))
	l7 = sL
	goto fR
fP:
	l6 = 20
	goto fQ
da:
	if z == 0 {
		goto aI
	}
	md = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < md {
		goto aI
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = me
	if me != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aI:
	mf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = mf
	mg = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[50])))
	mi = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[11])))
	sO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	mj = *(*int32)(unsafe.Add(a, uint32(sO)+76))
	if mj == mf {
		goto fV
	}
	sP = m.T0[mj].(func(*base.Module, int32, int32, int32) int32)(m, e, mi, mh)
	a = m.M
	mk = sP
fW:
	eY = 0
	if eY <= mk {
		goto fX
	}
	X = eY
	Y = 2676
b:
	dr = 0
	fe = dr
	ff = e
	fg = X
	fh = dr
	fi = Y
	fj = dr
	fk = dr
	goto a2
fV:
	sQ = m.Env.PyObject_SetAttr(m, e, mi, mh)
	a = m.M
	mk = sQ
	goto fW
fX:
	ml = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ml
	mm = m.G1
	sR = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[0])))
	eZ = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[46])))
	sS = *(*int32)(unsafe.Add(a, uint32(eZ)+12))
	cl = m.Env.X_PyDict_GetItem_KnownHash(m, sR, eZ, sS)
	a = m.M
	if cl == ml {
		goto fY
	}
	mn = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < mn {
		goto fZ
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = mn + 1
fZ:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cl
	aJ = cl
f0:
	sW = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	sX = m.G32
	if sW == sX {
		goto f1
	}
	mu = -2147483647
	cm = aJ
	bt = 0
	mv = aS
f2:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bt
	x = Fn772(m, cm, mv, mu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = x
	if bt == 0 {
		goto aJ
	}
	mw = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < mw {
		goto aJ
	}
	mx = mw + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = mx
	if mx != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	my = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < my {
		goto cl
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = mz
	if mz != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
cl:
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cn
	aK = 2677
	if x == cn {
		X = cn
		Y = aK
		goto b
	}
	mA = *(*int32)(unsafe.Add(a, uint32(x)+4))
	sY = m.G13
	if mA == sY {
		goto f3
	}
	sZ = m.G11
	if mA != sZ {
		goto f4
	}
	mB = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if mB != 2 {
		co = mB
		goto cm
	}
	mC = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dm = *(*int32)(unsafe.Add(a, uint32(mC)))
	mD = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < mD {
		mE = mC
		goto f5
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = mD + 1
	s0 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	mE = s0
f5:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dm
	e1 = *(*int32)(unsafe.Add(a, uint32(mE)+4))
	mF = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < mF {
		goto f6
	}
	*(*int32)(unsafe.Add(a, uint32(e1))) = mF + 1
f6:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = e1
	e4 = dm
cn:
	mL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < mL {
		goto co
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = mM
	if mM != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
co:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 0
	K = e4
aK:
	if I == 0 {
		goto aL
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < mZ {
		goto aL
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = m0
	if m0 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	be = *(*int32)(unsafe.Add(a, uint32(b)+252))
	m1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < m1 {
		goto cp
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = m2
	if m2 != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = e
	m3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < m3 {
		goto f7
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = m3 + 1
f7:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = K
	tf = m.G1
	tg = *(*int32)(unsafe.Add(a, uint32(tf)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = e
	cq = m.Env.PyObject_VectorcallMethod(m, tg, b+264, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cq
	m4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < m4 {
		goto cq
	}
	m5 = m4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = m5
	if m5 != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
cq:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = aL
	if cq != 0 {
		goto f8
	}
	ab = be
	ac = e
	ad = aL
	ae = 2678
	af = K
	goto a
fY:
	mo = m.Env.PyErr_Occurred(m)
	a = m.M
	if mo == 0 {
		goto cr
	}
	sT = m.G20
	sU = *(*int32)(unsafe.Add(a, uint32(sT)))
	sV = m.Env.PyErr_GivenExceptionMatches(m, mo, sU)
	a = m.M
	if sV != 0 {
		goto f9
	}
	mp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = mp
	X = mp
	Y = 2677
	goto b
cr:
	e0 = Fn783(m, eZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = e0
	if e0 != 0 {
		aJ = e0
		goto f0
	}
	X = eY
	Y = 2677
	goto b
f9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cr
f1:
	dk = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	mq = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < mq {
		goto ga
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = mq + 1
ga:
	mr = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < mr {
		goto gb
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = mr + 1
gb:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dl
	ms = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ms {
		goto cs
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = mt
	if mt != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
cs:
	mu = 2
	cm = dl
	bt = dk
	mv = b + 264
	goto f2
f4:
	J = m.Env.PyObject_GetIter(m, x)
	a = m.M
	if J == 0 {
		X = cn
		Y = aK
		goto b
	}
	mN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < mN {
		goto ct
	}
	mO = mN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = mO
	if mO != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ct:
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = e5
	s8 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(s8)+112))
	bu = m.T0[e6].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bu
	if bu == e5 {
		mQ = e5
		goto gc
	}
	mP = m.T0[e6].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = mP
	if mP != 0 {
		goto gd
	}
	mQ = 1
gc:
	mR = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < mR {
		goto cu
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = mS
	if mS != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
cu:
	mT = 0
	s9 = Fn1035(m)
	a = m.M
	if s9 != 0 {
		X = mT
		Y = aK
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = mQ
	mU = m.G1
	if bu != 0 {
		goto ge
	}
	mV = 29282
gf:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mU + mV
	ta = m.G34
	tb = *(*int32)(unsafe.Add(a, uint32(ta)))
	tc = m.Env.PyErr_Format(m, tb, mU+55781, b+64)
	a = m.M
	X = mT
	Y = aK
	goto b
gg:
	cp = *(*int32)(unsafe.Add(a, uint32(x)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cp
	mJ = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < mJ {
		goto gh
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = mJ + 1
gh:
	e3 = *(*int32)(unsafe.Add(a, uint32(x)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = e3
	mK = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < mK {
		e4 = cp
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(e3))) = mK + 1
	e4 = cp
	goto cn
cm:
	if co < 3 {
		goto gi
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	s1 = m.G1
	s2 = m.G34
	s3 = *(*int32)(unsafe.Add(a, uint32(s2)))
	s4 = m.Env.PyErr_Format(m, s3, s1+107006, b+32)
	a = m.M
	X = cn
	Y = aK
	goto b
f3:
	mG = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if mG == 2 {
		goto gg
	}
	co = mG
	goto cm
gi:
	e2 = 0
	if co < e2 {
		X = e2
		Y = aK
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = co
	mH = m.G1
	if co == 1 {
		goto gj
	}
	mI = 29282
gk:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mH + mI
	s5 = m.G34
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)))
	s7 = m.Env.PyErr_Format(m, s6, mH+55781, b+48)
	a = m.M
	X = e2
	Y = aK
	goto b
gj:
	mI = 107542
	goto gk
gd:
	mW = 0
	td = m.T0[e6].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	te = Fn1038(m, td, 2)
	a = m.M
	if mW <= te {
		goto gl
	}
	e7 = 0
	fe = J
	ff = e
	fg = mW
	fh = e7
	fi = aK
	fj = e7
	fk = e7
	goto a2
ge:
	mV = 107542
	goto gf
gl:
	mX = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < mX {
		K = bu
		goto aK
	}
	mY = mX + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = mY
	if mY != 0 {
		K = bu
		goto aK
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	K = bu
	goto aK
f8:
	m6 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < m6 {
		goto cv
	}
	m7 = m6 + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = m7
	if m7 != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
cv:
	th = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(th)+uint32(_consts[13])))
	ti = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m9 = *(*int32)(unsafe.Add(a, uint32(ti)+72))
	if m9 == 0 {
		goto gm
	}
	tj = m.T0[m9].(func(*base.Module, int32, int32) int32)(m, c, m8)
	a = m.M
	e8 = tj
gn:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = e8
	if e8 == 0 {
		ct = aL
		goto q
	}
	na = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = na
	nb = m.G1
	tl = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[0])))
	e9 = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[14])))
	tm = *(*int32)(unsafe.Add(a, uint32(e9)+12))
	cr = m.Env.X_PyDict_GetItem_KnownHash(m, tl, e9, tm)
	a = m.M
	if cr == na {
		goto gp
	}
	nc = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < nc {
		ap = cr
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = nc + 1
	ap = cr
cw:
	tq = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(tq)+uint32(_consts[15])))
	tr = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	ng = *(*int32)(unsafe.Add(a, uint32(tr)+72))
	if ng == 0 {
		goto gq
	}
	ts = m.T0[ng].(func(*base.Module, int32, int32) int32)(m, ap, nf)
	a = m.M
	O = ts
gr:
	if O != 0 {
		goto gs
	}
	fa = 0
	as = be
	P = ap
	at = e
	Q = aL
	ag = c
	R = fa
	aN = 2679
	S = fa
	T = fa
	au = C
	av = K
	goto c
gm:
	tk = m.Env.PyObject_GetAttr(m, c, m8)
	a = m.M
	e8 = tk
	goto gn
q:
	ab = be
	ac = e
	ad = ct
	ae = 2679
	af = K
	goto a
gp:
	nd = m.Env.PyErr_Occurred(m)
	a = m.M
	if nd == 0 {
		goto gt
	}
	tn = m.G20
	to = *(*int32)(unsafe.Add(a, uint32(tn)))
	tp = m.Env.PyErr_GivenExceptionMatches(m, nd, to)
	a = m.M
	if tp == 0 {
		ct = aL
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gt:
	ne = Fn783(m, e9)
	a = m.M
	if ne == 0 {
		ct = aL
		goto q
	}
	ap = ne
	goto cw
gq:
	tt = m.Env.PyObject_GetAttr(m, ap, nf)
	a = m.M
	O = tt
	goto gr
gs:
	nh = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < nh {
		goto cx
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ni
	if ni != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
cx:
	tu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[52])))
	nj = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < nj {
		goto gu
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = nj + 1
gu:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = K
	tv = m.G1
	tw = *(*int32)(unsafe.Add(a, uint32(tv)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bv
	aM = m.Env.PyObject_VectorcallMethod(m, tw, b+264, int32(-2147483646), int32(0))
	a = m.M
	nk = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < nk {
		goto cy
	}
	nl = nk + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = nl
	if nl != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
cy:
	nm = 2680
	if aM == 0 {
		fb = 0
		as = be
		P = fb
		at = e
		Q = aL
		ag = c
		R = O
		aN = nm
		S = fb
		T = fb
		au = C
		av = K
		goto c
	}
	nn = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	tx = m.G33
	if nn == tx {
		goto gv
	}
	ty = m.G5
	if aM != ty {
		no = m.G1
		tz = *(*int32)(unsafe.Add(a, uint32(nn)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = no + 29556
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = tz
		tA = m.G16
		tB = *(*int32)(unsafe.Add(a, uint32(tA)))
		tC = m.Env.PyErr_Format(m, tB, no+29047, b+16)
		a = m.M
		np = 0
		as = be
		P = aM
		at = e
		Q = aL
		ag = c
		R = O
		aN = nm
		S = np
		T = np
		au = C
		av = K
		goto c
	}
gv:
	tD = *(*int32)(unsafe.Add(a, uint32(O)+4))
	tE = m.G32
	if tD == tE {
		goto gw
	}
	nu = -2147483647
	nv = 0
	cs = O
	nw = aS
gx:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = nv
	tF = Fn772(m, cs, nw, nu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = tF
	do = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if do == 0 {
		goto aM
	}
	nx = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < nx {
		goto aM
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = ny
	if ny != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	nz = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < nz {
		goto cz
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = nA
	if nA != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
cz:
	nB = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < nB {
		goto cA
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = nC
	if nC != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
cA:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if aq != 0 {
		goto gy
	}
	ab = be
	ac = e
	ad = 0
	ae = 2679
	af = K
	goto a
gw:
	dn = *(*int32)(unsafe.Add(a, uint32(O)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dn
	fc = *(*int32)(unsafe.Add(a, uint32(O)+8))
	nq = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < nq {
		goto gz
	}
	*(*int32)(unsafe.Add(a, uint32(dn))) = nq + 1
gz:
	nr = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < nr {
		goto gA
	}
	*(*int32)(unsafe.Add(a, uint32(fc))) = nr + 1
gA:
	ns = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ns {
		goto cB
	}
	nt = ns + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = nt
	if nt != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
cB:
	nu = 2
	nv = dn
	cs = fc
	nw = b + 264
	goto gx
gy:
	W = *(*int32)(unsafe.Add(a, uint32(b)+260))
	tG = *(*int32)(unsafe.Add(a, uint32(W)+4))
	tH = m.G11
	if tG != tH {
		goto gB
	}
	nD = *(*int32)(unsafe.Add(a, uint32(W)+16))
	dp = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if nD <= dp {
		goto cC
	}
	if dp <= nD>>1 {
		goto cC
	}
	nE = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < nE {
		goto gC
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = nE + 1
gC:
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = dp + 1
	tI = *(*int32)(unsafe.Add(a, uint32(W)+12))
	*(*int32)(unsafe.Add(a, uint32(tI+dp<<2))) = aq
H:
	nI = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < nI {
		goto cD
	}
	nJ = nI + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = nJ
	if nJ != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 0
	nK = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < nK {
		goto cE
	}
	nL = nK + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = nL
	if nL != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	i = be
	Z = e
	aa = K
	goto cg
gB:
	tK = m.G1
	tL = *(*int32)(unsafe.Add(a, uint32(tK)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = W
	fd = 0
	dq = m.Env.PyObject_VectorcallMethod(m, tL, b+264, int32(-2147483646), fd)
	a = m.M
	if dq == fd {
		ct = fd
		goto q
	}
	nG = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < nG {
		goto H
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = nH
	if nH != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
	goto H
cC:
	nF = 0
	tJ = m.Env.PyList_Append(m, W, aq)
	a = m.M
	if tJ < nF {
		ct = nF
		goto q
	}
	goto H
fv:
	nM = 0
	nN = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if nM <= nN {
		nO = nN
		goto fw
	}
	ab = i
	ac = Z
	ad = nM
	ae = 2681
	af = aa
	goto a
fx:
	nR = m.Env.PyErr_Occurred(m)
	a = m.M
	if nR == 0 {
		goto cF
	}
	tS = m.G20
	tT = *(*int32)(unsafe.Add(a, uint32(tS)))
	tU = m.Env.PyErr_GivenExceptionMatches(m, nR, tT)
	a = m.M
	if tU != 0 {
		goto gD
	}
	nS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = nS
	ab = i
	ac = Z
	ad = nS
	ae = 2683
	af = aa
	goto a
cF:
	fm = Fn783(m, fl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = fm
	if fm != 0 {
		bf = fm
		goto fz
	}
	ab = i
	ac = Z
	ad = 0
	ae = 2683
	af = aa
	goto a
gD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cF
aN:
	goto de
fA:
	fo = 0
	fp = m.Env.PyObject_Call(m, bf, nT, fo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fp
	if fp == fo {
		fs = fo
		goto aN
	}
	ar = fp
	goto fC
aH:
	nW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = nW
	ab = i
	ac = Z
	ad = nW
	ae = 2683
	af = aa
	goto a
fB:
	tZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if tZ != 0 {
		goto aH
	}
	t0 = m.G1
	t1 = m.G24
	t2 = *(*int32)(unsafe.Add(a, uint32(t1)))
	m.Env.PyErr_SetString(m, t2, t0+53211)
	a = m.M
	goto aH
fD:
	t7 = m.G1
	t8 = *(*int32)(unsafe.Add(a, uint32(t7)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = c
	fq = 0
	dw = m.Env.PyObject_VectorcallMethod(m, t8, b+264, int32(-2147483646), fq)
	a = m.M
	if dw == fq {
		fs = fq
		goto aN
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < n2 {
		goto F
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = n3
	if n3 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
	goto F
cj:
	n1 = 0
	t6 = m.Env.PyList_Append(m, c, ar)
	a = m.M
	if t6 < n1 {
		fs = n1
		goto aN
	}
	goto F
fG:
	ue = m.G1
	uf = *(*int32)(unsafe.Add(a, uint32(ue)+uint32(_consts[53])))
	fr = m.T0[n9].(func(*base.Module, int32, int32) int32)(m, i, uf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fr
	if fr == 0 {
		ab = i
		ac = Z
		ad = 0
		ae = 2684
		af = aa
		goto a
	}
	ob = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ob {
		goto cG
	}
	oc = ob + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = oc
	if oc != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 0
	f = fr
	r = C
	y = aa
	z = Z
	goto aR
}
func Fn1166(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, h, e, i, f, j, g, k, c int32
	d = 1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != h {
		c = d
		goto a
	}
	if b == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if i != j {
		c = d
		goto a
	}
	g = 1
	if b == g {
		goto b
	}
	k = m.Env.Memcmp(m, e, f, b)
	a = m.M
	if k != 0 {
		c = g
		goto a
	}
b:
	c = 0
a:
	return c
}
func Fn5856(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32) int32 {
	a := m.M
	var o, ti, b, c, Y, jg, tj, tk, tl, jh, tm, tn, to, tp, tq, tr int32
	var ts, ji, jj, jk, jl, tt, tu, tv, tw, tx, ty, tz, jm, jn, jo, jp int32
	var tA, tB, tC, tD, tE, tF, tG, jq, jr, js, jt, tH, tI, tJ, tK, tL int32
	var tM, tN, ju, jv, jw, jx, tO, tP, tQ, tR, tS, tT, tU, jy, jz, jA int32
	var jB, tV, tW, tX, d, jC, tY, tZ, t0, jD, t1, t2, t3, t4, t5, t6 int32
	var t7, jE, jF, jG, jH, t8, t9, ua, hu, e, g, aq, h, as, gv, i int32
	var aw, jI, ub, hv, uc, eU, jJ, jK, ud, ue, uf, jL, ax, hw, hx, bo int32
	var ay, ug, uh, ui, jM, uj, jN, jO, jP, jQ, hy, aT, eV, ak, uk, ul int32
	var um, jR, jS, jT, az, un, hz, gw, jU, bp, eW, aA, jV, jW, jX, jY int32
	var uo, up, hA, hB, jZ, j0, j1, j2, dM, j3, eX, j4, j, j5, j6, j7 int32
	var j8, j9, ka, hC, kb, uq, hD, ur, eY, kc, kd, us, ut, uu, ke, aL int32
	var kf, dN, hE, uv, uw, hF, hG, kg, kh, ki, kj, dO, kk, cK, kl, ux int32
	var cL, km, l, kn, ko, kp, kq, kr, ks, kt, ku, hH, kv, kw, kx, at int32
	var ky, uy, hI, uz, eZ, kz, kA, uA, uB, uC, kB, aU, uD, uE, hJ, hK int32
	var kC, kD, kE, kF, dP, e0, kG, kH, k, kI, kJ, kK, kL, hL, kM, uF int32
	var hM, uG, e1, kN, kO, uH, uI, uJ, kP, aV, uK, uL, hN, hO, kQ, kR int32
	var kS, kT, dQ, cM, kU, kV, uM, cN, kW, al, kX, kY, kZ, k0, k1, k2 int32
	var k3, k4, k5, k6, uN, uO, k7, k8, gx, k9, uP, la, hP, lb, lc, e2 int32
	var uQ, uR, uS, uT, hQ, ld, le, lf, uU, uV, uW, gy, lg, hR, lh, li int32
	var hS, lj, e3, e4, lk, ll, aB, lm, ln, uX, hT, cO, e5, lo, uY, uZ int32
	var aM, lp, lq, lr, ls, lt, f, n, u0, u1, bq, u2, lu, u3, lv, u4 int32
	var u5, aW, lw, lx, ly, lz, lA, lB, br, lC, lD, u6, u7, hU, hV, lE int32
	var lF, lG, lH, e6, hW, lI, lJ, aC, lK, lL, lM, u8, u9, lN, lO, lP int32
	var lQ, lR, gz, va, lS, e7, vb, gA, hX, gB, gC, lT, gD, U, e8, hY int32
	var hZ, e9, aE, p, ag, q, ah, ai, vc, vd, lU, ve, h0, lV, h1, lW int32
	var lX, h2, h3, lY, lZ, vf, vg, vh, ma, mb, mc, vi, vj, bs, vk, md int32
	var vl, me, vm, vn, aN, dR, mf, mg, vo, mh, mi, mj, mk, h4, aX, fa int32
	var aY, vp, vq, h5, h6, ml, mm, mn, mo, mp, fb, h7, mq, aD, mr, ms int32
	var mt, mu, mv, vr, vs, mw, mx, my, gE, mz, vt, mA, vu, gF, h8, gG int32
	var gH, mB, Q, gI, fc, mC, R, r, aF, S, s, t, vv, vw, mD, vx int32
	var h9, mE, ia, mF, mG, ib, ic, mH, mI, vy, vz, vA, mJ, mK, mL, vB int32
	var vC, vD, vE, mM, mN, fd, bt, gJ, ar, mO, vF, fe, mP, vG, mQ, mR int32
	var id, mS, vH, cP, mT, dS, vI, mU, mV, mW, vJ, mX, mY, mZ, m0, vK int32
	var vL, vM, m1, m2, vN, vO, vP, vQ, vR, vS, vT, vU, vV, vW, vX, vY int32
	var vZ, v0, v1, m3, m4, v2, v3, v4, v5, v6, v7, v8, m5, m6, v9, wa int32
	var wb, wc, wd, aG, we, wf, cQ, dT, wg, wh, dU, m7, m8, m9, na, wi int32
	var wj, ie, ig, nb, nc, nd, ne, nf, dV, gK, ng, nh, wk, cR, ni, nj int32
	var nk, nl, nm, nn, no, np, ih, nq, nr, ns, nt, gL, gM, gN, V, dW int32
	var wl, wm, bu, wn, wo, ii, ij, nu, nv, nw, nx, ff, ik, ny, nz, T int32
	var nA, nB, nC, nD, wp, wq, wr, bv, ws, wt, il, im, nE, nF, nG, nH int32
	var nI, nJ, cS, fg, wu, cT, nK, W, nL, nM, nN, nO, in, nP, wv, ww int32
	var nQ, nR, gO, nS, wx, io, gP, nT, wy, nU, ip, nV, nW, fh, wz, wA int32
	var wB, wC, nX, nY, nZ, wD, wE, wF, gQ, n0, gR, n1, iq, n2, n3, ir int32
	var n4, n5, fi, fj, fk, n6, n7, au, n8, n9, wG, wH, gS, dX, oa, wI int32
	var dY, wJ, fl, ob, wK, wL, oc, od, oe, of, og, oh, Z, aa, ab, wM int32
	var wN, wO, wP, oi, oj, cU, ok, ol, wQ, om, wR, on, wS, wT, bw, oo int32
	var dZ, wU, aO, op, oq, or, os, ot, ou, wV, wW, gT, ov, is, ow, ox int32
	var oy, oz, oA, wX, wY, wZ, w0, oB, oC, oD, d0, w1, w2, w3, aP, oE int32
	var oF, oG, oH, w4, w5, gU, oI, it, oJ, oK, oL, oM, oN, w6, w7, w8 int32
	var w9, oO, oP, oQ, oR, oS, xa, xb, gV, oT, oU, cV, cW, oV, iu, iv int32
	var iw, oW, oX, xc, xd, xe, xf, xg, oY, oZ, o0, o1, o2, o3, o4, o5 int32
	var o6, o7, o8, o9, d1, am, xh, xi, bx, xj, xk, ix, iy, pa, pb, pc int32
	var pd, fm, pe, iz, pf, X, pg, ph, pi, pj, xl, xm, xn, by, xo, xp int32
	var iA, iB, pk, pl, pm, pn, po, gW, pp, d2, xq, cX, pq, ac, pr, ps int32
	var pt, pu, pv, pw, px, py, pz, xr, xs, pA, pB, gX, pC, xt, iC, gY int32
	var pD, xu, pE, iD, pF, pG, fn, xv, xw, xx, xy, iE, pH, pI, pJ, xz int32
	var xA, xB, gZ, pK, g0, pL, iF, pM, pN, pO, pP, iG, fo, fp, fq, pQ int32
	var pR, av, pS, pT, xC, pU, xD, g1, d3, xE, d4, xF, fr, pV, xG, xH int32
	var pW, pX, pY, pZ, p0, p1, ad, ae, af, xI, xJ, xK, xL, p2, p3, p4 int32
	var p5, p6, p7, p8, p9, qa, qb, qc, qd, qe, qf, qg, xM, qh, xN, qi int32
	var xO, xP, bz, d5, qj, xQ, aQ, g2, qk, ql, qm, qn, qo, xR, xS, g3 int32
	var qp, iH, qq, qr, qs, qt, qu, xT, xU, xV, xW, qv, qw, qx, qy, qz int32
	var qA, qB, qC, qD, qE, qF, qG, qH, qI, d6, xX, xY, xZ, aR, qJ, qK int32
	var qL, qM, x0, x1, g4, qN, iI, qO, qP, qQ, qR, qS, x2, x3, x4, x5 int32
	var qT, qU, qV, qW, qX, x6, x7, g5, qY, qZ, d7, d8, q0, q1, q2, q3 int32
	var q4, q5, q6, q7, q8, q9, iJ, iK, iL, ra, rb, x8, x9, ya, yb, yc int32
	var iM, iN, iO, rc, rd, re, rf, rg, rh, ri, rj, rk, iP, rl, rm, rn int32
	var ro, rp, rq, rr, rs, rt, ru, rv, rw, rx, cY, ry, rz, rA, yd, rB int32
	var rC, ye, yf, yg, iQ, iR, rD, rE, rF, rG, rH, rI, d9, rJ, rK, rL int32
	var rM, bA, bB, rN, aZ, aS, rO, aH, rP, rQ, rR, rS, rT, rU, rV, rW int32
	var rX, rY, rZ, r0, r1, r2, iS, aI, iT, iU, ap, r3, an, aJ, aK, ao int32
	var r4, aj, iV, iW, iX, iY, iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8 int32
	var i9, ja, jb, jc, jd, je, jf, r5, r6, r7, r8, r9, sa, sb, sc, sd int32
	var se, sf, sg, sh, si, sj, sk, sl, sm, sn, so, sp, sq, sr, ss, g6 int32
	var g7, g8, g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm int32
	var hn, ho, hp, hq, hr, ea, hs, ht, st, su, cZ, c0, c1, c2, c3, c4 int32
	var c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk int32
	var dl, dm, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP int32
	var bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, sv, sw, fs, ft, fu, fv int32
	var fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL int32
	var fM, fN, fO, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz int32
	var dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, sx, sy, a0, a1 int32
	var a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh int32
	var bi, bj, bk, bl, bm, bn, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9 int32
	var ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, sz, sA int32
	var eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq int32
	var er, es, et, eu, ev, ew, ex, fP, fQ, fR, fS, fT, fU, fV, fW, fX int32
	var fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, sB, sC int32
	var ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN int32
	var eO, eP, eQ, eR, eS, eT, co, cp, cq, cr, cs, ct, cu, cv, cw, cx int32
	var cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, sD, sE, u, v int32
	var w, x, y, z, A, B, C, D, E, F, G, H, I, J, K, L int32
	var N, O, P, sF, gc, gd, ge, gf, gg, gh, sG, sH, gi, gj, gk, gl int32
	var gm, gn, gp, gq, gr, gs, gt, gu, sI, sJ, sK, sL, sM, sN, sO, sP int32
	var sQ, sR, sS, sT, sU, sV, sW, sX, sY, sZ, s0, s1, s2, s3, s4, s5 int32
	var s6, s7, s8, s9, ta, tb, tc, td, te, tf, tg, th int32
	_, _, _, _, _, _, _, _, _, _, _, _, _ = uT, uW, wC, wF, wU, w3, xg, xy, xB, xQ, xZ, yc, yg
	o = 0
	ti = m.G0
	b = ti - 176
	m.G0 = b
	c = m.Env.PyDict_New(m)
	a = m.M
	if c != 0 {
		goto cz
	}
	Y = 0
	u = Y
	v = Y
	w = Y
	x = Y
	y = Y
	z = Y
	A = b
	B = o
	C = Y
	D = 594
	E = Y
	F = Y
	G = Y
	H = Y
	I = Y
	J = Y
	K = Y
	L = Y
	N = Y
	O = Y
	P = Y
a:
	sF = m.G1
	Fn5720(m, sF+56093, D, sF+1906)
	a = m.M
	gc = u
	gd = v
	ge = w
	gf = x
	gg = y
	gh = z
	sG = A
	sH = B
	gi = C
	gj = E
	gk = F
	gl = G
	gm = H
	gn = I
	gp = J
	gq = K
	gr = L
	gs = N
	gt = O
	gu = P
cA:
	if gi == 0 {
		goto C
	}
	sI = *(*int32)(unsafe.Add(a, uint32(gi)))
	if 1073741823 < sI {
		goto C
	}
	sJ = sI + -1
	*(*int32)(unsafe.Add(a, uint32(gi))) = sJ
	if sJ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, gi)
	a = m.M
C:
	if gg == 0 {
		goto D
	}
	sK = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < sK {
		goto D
	}
	sL = sK + -1
	*(*int32)(unsafe.Add(a, uint32(gg))) = sL
	if sL != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, gg)
	a = m.M
D:
	if gu == 0 {
		goto E
	}
	sM = *(*int32)(unsafe.Add(a, uint32(gu)))
	if 1073741823 < sM {
		goto E
	}
	sN = sM + -1
	*(*int32)(unsafe.Add(a, uint32(gu))) = sN
	if sN != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, gu)
	a = m.M
E:
	if gt == 0 {
		goto F
	}
	sO = *(*int32)(unsafe.Add(a, uint32(gt)))
	if 1073741823 < sO {
		goto F
	}
	sP = sO + -1
	*(*int32)(unsafe.Add(a, uint32(gt))) = sP
	if sP != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, gt)
	a = m.M
F:
	if gs == 0 {
		goto G
	}
	sQ = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < sQ {
		goto G
	}
	sR = sQ + -1
	*(*int32)(unsafe.Add(a, uint32(gs))) = sR
	if sR != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, gs)
	a = m.M
G:
	if gr == 0 {
		goto H
	}
	sS = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < sS {
		goto H
	}
	sT = sS + -1
	*(*int32)(unsafe.Add(a, uint32(gr))) = sT
	if sT != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, gr)
	a = m.M
H:
	if gq == 0 {
		goto I
	}
	sU = *(*int32)(unsafe.Add(a, uint32(gq)))
	if 1073741823 < sU {
		goto I
	}
	sV = sU + -1
	*(*int32)(unsafe.Add(a, uint32(gq))) = sV
	if sV != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, gq)
	a = m.M
I:
	if gp == 0 {
		goto J
	}
	sW = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < sW {
		goto J
	}
	sX = sW + -1
	*(*int32)(unsafe.Add(a, uint32(gp))) = sX
	if sX != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, gp)
	a = m.M
J:
	if gn == 0 {
		goto K
	}
	sY = *(*int32)(unsafe.Add(a, uint32(gn)))
	if 1073741823 < sY {
		goto K
	}
	sZ = sY + -1
	*(*int32)(unsafe.Add(a, uint32(gn))) = sZ
	if sZ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, gn)
	a = m.M
K:
	if gm == 0 {
		goto L
	}
	s0 = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < s0 {
		goto L
	}
	s1 = s0 + -1
	*(*int32)(unsafe.Add(a, uint32(gm))) = s1
	if s1 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, gm)
	a = m.M
L:
	if gl == 0 {
		goto M
	}
	s2 = *(*int32)(unsafe.Add(a, uint32(gl)))
	if 1073741823 < s2 {
		goto M
	}
	s3 = s2 + -1
	*(*int32)(unsafe.Add(a, uint32(gl))) = s3
	if s3 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, gl)
	a = m.M
M:
	if gh == 0 {
		goto N
	}
	s4 = *(*int32)(unsafe.Add(a, uint32(gh)))
	if 1073741823 < s4 {
		goto N
	}
	s5 = s4 + -1
	*(*int32)(unsafe.Add(a, uint32(gh))) = s5
	if s5 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, gh)
	a = m.M
N:
	if gd == 0 {
		goto O
	}
	s6 = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < s6 {
		goto O
	}
	s7 = s6 + -1
	*(*int32)(unsafe.Add(a, uint32(gd))) = s7
	if s7 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, gd)
	a = m.M
O:
	if gk == 0 {
		goto P
	}
	s8 = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < s8 {
		goto P
	}
	s9 = s8 + -1
	*(*int32)(unsafe.Add(a, uint32(gk))) = s9
	if s9 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, gk)
	a = m.M
P:
	if gj == 0 {
		goto Q
	}
	ta = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < ta {
		goto Q
	}
	tb = ta + -1
	*(*int32)(unsafe.Add(a, uint32(gj))) = tb
	if tb != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, gj)
	a = m.M
Q:
	if ge == 0 {
		goto R
	}
	tc = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1073741823 < tc {
		goto R
	}
	td = tc + -1
	*(*int32)(unsafe.Add(a, uint32(ge))) = td
	if td != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ge)
	a = m.M
R:
	if gf == 0 {
		goto S
	}
	te = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < te {
		goto S
	}
	tf = te + -1
	*(*int32)(unsafe.Add(a, uint32(gf))) = tf
	if tf != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, gf)
	a = m.M
S:
	if gc == 0 {
		goto T
	}
	tg = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < tg {
		goto T
	}
	th = tg + -1
	*(*int32)(unsafe.Add(a, uint32(gc))) = th
	if th != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, gc)
	a = m.M
T:
	m.G0 = sG + 176
	return sH
cz:
	jg = 0
	tj = m.G1
	tk = *(*int32)(unsafe.Add(a, uint32(tj)+uint32(_consts[54])))
	tl = m.Env.PyDict_SetItem(m, c, tk, l0)
	a = m.M
	if tl < jg {
		r4 = jg
		goto ao
	}
	jh = 0
	tm = m.G1
	tn = *(*int32)(unsafe.Add(a, uint32(tm)+uint32(_consts[55])))
	to = m.Env.PyDict_SetItem(m, c, tn, l1)
	a = m.M
	if to < jh {
		r4 = jh
		goto ao
	}
	tp = m.G26
	if l3 == tp {
		goto ap
	}
	tq = m.G14
	if l3 == tq {
		goto ap
	}
	tr = m.G5
	if l3 != tr {
		goto cB
	}
ap:
	ts = m.G26
	jk = base.B2i32(l3 == ts)
cC:
	if jk == 0 {
		goto aq
	}
	jl = 0
	tt = m.G1
	tu = *(*int32)(unsafe.Add(a, uint32(tt)+uint32(_consts[56])))
	tv = m.Env.PyDict_SetItem(m, c, tu, l3)
	a = m.M
	if jl <= tv {
		goto aq
	}
	aJ = jl
	aK = 596
b:
	ao = 0
	u = aJ
	v = ao
	w = ao
	x = ao
	y = ao
	z = ao
	A = b
	B = o
	C = c
	D = aK
	E = ao
	F = ao
	G = ao
	H = ao
	I = ao
	J = ao
	K = ao
	L = ao
	N = ao
	O = ao
	P = ao
	goto a
e:
	sD = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < sD {
		u = co
		v = cp
		w = cr
		x = cs
		y = ct
		z = cu
		A = cv
		B = cw
		C = cx
		D = cy
		E = cz
		F = cA
		G = cB
		H = cC
		I = cD
		J = cE
		K = cF
		L = cG
		N = cH
		O = cI
		P = cJ
		goto a
	}
	sE = sD + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = sE
	if sE != 0 {
		u = co
		v = cp
		w = cr
		x = cs
		y = ct
		z = cu
		A = cv
		B = cw
		C = cx
		D = cy
		E = cz
		F = cA
		G = cB
		H = cC
		I = cD
		J = cE
		K = cF
		L = cG
		N = cH
		O = cI
		P = cJ
		goto a
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
	u = co
	v = cp
	w = cr
	x = cs
	y = ct
	z = cu
	A = cv
	B = cw
	C = cx
	D = cy
	E = cz
	F = cA
	G = cB
	H = cC
	I = cD
	J = cE
	K = cF
	L = cG
	N = cH
	O = cI
	P = cJ
	goto a
j:
	if eA == 0 {
		u = ey
		v = ez
		w = eB
		x = eC
		y = eD
		z = eE
		A = eF
		B = eG
		C = eH
		D = eI
		E = eJ
		F = eK
		G = eL
		H = eM
		I = eN
		J = eO
		K = eP
		L = eQ
		N = eR
		O = eS
		P = eT
		goto a
	}
	co = ey
	cp = ez
	cq = eA
	cr = eB
	cs = eC
	ct = eD
	cu = eE
	cv = eF
	cw = eG
	cx = eH
	cy = eI
	cz = eJ
	cA = eK
	cB = eL
	cC = eM
	cD = eN
	cE = eO
	cF = eP
	cG = eQ
	cH = eR
	cI = eS
	cJ = eT
	goto e
U:
	sB = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < sB {
		ey = fP
		ez = fQ
		eA = fS
		eB = fT
		eC = fU
		eD = fV
		eE = fW
		eF = fX
		eG = fY
		eH = fZ
		eI = f0
		eJ = f1
		eK = f2
		eL = f3
		eM = f4
		eN = f5
		eO = f6
		eP = f7
		eQ = f8
		eR = f9
		eS = ga
		eT = gb
		goto j
	}
	sC = sB + -1
	*(*int32)(unsafe.Add(a, uint32(fR))) = sC
	if sC != 0 {
		ey = fP
		ez = fQ
		eA = fS
		eB = fT
		eC = fU
		eD = fV
		eE = fW
		eF = fX
		eG = fY
		eH = fZ
		eI = f0
		eJ = f1
		eK = f2
		eL = f3
		eM = f4
		eN = f5
		eO = f6
		eP = f7
		eQ = f8
		eR = f9
		eS = ga
		eT = gb
		goto j
	}
	m.Env.X_Py_Dealloc(m, fR)
	a = m.M
	ey = fP
	ez = fQ
	eA = fS
	eB = fT
	eC = fU
	eD = fV
	eE = fW
	eF = fX
	eG = fY
	eH = fZ
	eI = f0
	eJ = f1
	eK = f2
	eL = f3
	eM = f4
	eN = f5
	eO = f6
	eP = f7
	eQ = f8
	eR = f9
	eS = ga
	eT = gb
	goto j
k:
	if ed == 0 {
		ey = eb
		ez = ec
		eA = ee
		eB = ef
		eC = eg
		eD = eh
		eE = ei
		eF = ej
		eG = ek
		eH = el
		eI = em
		eJ = en
		eK = eo
		eL = ep
		eM = eq
		eN = er
		eO = es
		eP = et
		eQ = eu
		eR = ev
		eS = ew
		eT = ex
		goto j
	}
	fP = eb
	fQ = ec
	fR = ed
	fS = ee
	fT = ef
	fU = eg
	fV = eh
	fW = ei
	fX = ej
	fY = ek
	fZ = el
	f0 = em
	f1 = en
	f2 = eo
	f3 = ep
	f4 = eq
	f5 = er
	f6 = es
	f7 = et
	f8 = eu
	f9 = ev
	ga = ew
	gb = ex
	goto U
f:
	sz = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < sz {
		eb = b0
		ec = b1
		ed = b3
		ee = b4
		ef = b5
		eg = b6
		eh = b7
		ei = b8
		ej = b9
		ek = ca
		el = cb
		em = cc
		en = cd
		eo = ce
		ep = cf
		eq = cg
		er = ch
		es = ci
		et = cj
		eu = ck
		ev = cl
		ew = cm
		ex = cn
		goto k
	}
	sA = sz + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = sA
	if sA != 0 {
		eb = b0
		ec = b1
		ed = b3
		ee = b4
		ef = b5
		eg = b6
		eh = b7
		ei = b8
		ej = b9
		ek = ca
		el = cb
		em = cc
		en = cd
		eo = ce
		ep = cf
		eq = cg
		er = ch
		es = ci
		et = cj
		eu = ck
		ev = cl
		ew = cm
		ex = cn
		goto k
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	eb = b0
	ec = b1
	ed = b3
	ee = b4
	ef = b5
	eg = b6
	eh = b7
	ei = b8
	ej = b9
	ek = ca
	el = cb
	em = cc
	en = cd
	eo = ce
	ep = cf
	eq = cg
	er = ch
	es = ci
	et = cj
	eu = ck
	ev = cl
	ew = cm
	ex = cn
	goto k
c:
	if a2 == 0 {
		eb = a0
		ec = a1
		ed = a3
		ee = a4
		ef = a5
		eg = a6
		eh = a7
		ei = a8
		ej = a9
		ek = ba
		el = bb
		em = bc
		en = bd
		eo = be
		ep = bf
		eq = bg
		er = bh
		es = bi
		et = bj
		eu = bk
		ev = bl
		ew = bm
		ex = bn
		goto k
	}
	b0 = a0
	b1 = a1
	b2 = a2
	b3 = a3
	b4 = a4
	b5 = a5
	b6 = a6
	b7 = a7
	b8 = a8
	b9 = a9
	ca = ba
	cb = bb
	cc = bc
	cd = bd
	ce = be
	cf = bf
	cg = bg
	ch = bh
	ci = bi
	cj = bj
	ck = bk
	cl = bl
	cm = bm
	cn = bn
	goto f
l:
	sx = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < sx {
		a0 = dn
		a1 = do
		a2 = dp
		a3 = dq
		a4 = dr
		a5 = ds
		a6 = du
		a7 = dv
		a8 = dw
		a9 = dx
		ba = dy
		bb = dz
		bc = dA
		bd = dB
		be = dC
		bf = dD
		bg = dE
		bh = dF
		bi = dG
		bj = dH
		bk = dI
		bl = dJ
		bm = dK
		bn = dL
		goto c
	}
	sy = sx + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = sy
	if sy != 0 {
		a0 = dn
		a1 = do
		a2 = dp
		a3 = dq
		a4 = dr
		a5 = ds
		a6 = du
		a7 = dv
		a8 = dw
		a9 = dx
		ba = dy
		bb = dz
		bc = dA
		bd = dB
		be = dC
		bf = dD
		bg = dE
		bh = dF
		bi = dG
		bj = dH
		bk = dI
		bl = dJ
		bm = dK
		bn = dL
		goto c
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
	a0 = dn
	a1 = do
	a2 = dp
	a3 = dq
	a4 = dr
	a5 = ds
	a6 = du
	a7 = dv
	a8 = dw
	a9 = dx
	ba = dy
	bb = dz
	bc = dA
	bd = dB
	be = dC
	bf = dD
	bg = dE
	bh = dF
	bi = dG
	bj = dH
	bk = dI
	bl = dJ
	bm = dK
	bn = dL
	goto c
q:
	if fy == 0 {
		a0 = fs
		a1 = ft
		a2 = fu
		a3 = fv
		a4 = fw
		a5 = fx
		a6 = fz
		a7 = fA
		a8 = fB
		a9 = b
		ba = o
		bb = fC
		bc = fD
		bd = fE
		be = fF
		bf = fG
		bg = fH
		bh = fI
		bi = fJ
		bj = fK
		bk = fL
		bl = fM
		bm = fN
		bn = fO
		goto c
	}
	dn = fs
	do = ft
	dp = fu
	dq = fv
	dr = fw
	ds = fx
	dt = fy
	du = fz
	dv = fA
	dw = fB
	dx = b
	dy = o
	dz = fC
	dA = fD
	dB = fE
	dC = fF
	dD = fG
	dE = fH
	dF = fI
	dG = fJ
	dH = fK
	dI = fL
	dJ = fM
	dK = fN
	dL = fO
	goto l
g:
	sv = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < sv {
		fs = bC
		ft = bD
		fu = bE
		fv = bF
		fw = bG
		fx = bH
		fy = bI
		fz = bJ
		fA = bK
		fB = bL
		fC = bM
		fD = bN
		fE = bO
		fF = bP
		fG = bQ
		fH = bR
		fI = bS
		fJ = bT
		fK = bU
		fL = bV
		fM = bW
		fN = bX
		fO = bY
		goto q
	}
	sw = sv + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = sw
	if sw != 0 {
		fs = bC
		ft = bD
		fu = bE
		fv = bF
		fw = bG
		fx = bH
		fy = bI
		fz = bJ
		fA = bK
		fB = bL
		fC = bM
		fD = bN
		fE = bO
		fF = bP
		fG = bQ
		fH = bR
		fI = bS
		fJ = bT
		fK = bU
		fL = bV
		fM = bW
		fN = bX
		fO = bY
		goto q
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
	fs = bC
	ft = bD
	fu = bE
	fv = bF
	fw = bG
	fx = bH
	fy = bI
	fz = bJ
	fA = bK
	fB = bL
	fC = bM
	fD = bN
	fE = bO
	fF = bP
	fG = bQ
	fH = bR
	fI = bS
	fJ = bT
	fK = bU
	fL = bV
	fM = bW
	fN = bX
	fO = bY
	goto q
h:
	if dm == 0 {
		fs = cZ
		ft = c0
		fu = c1
		fv = c2
		fw = c3
		fx = c4
		fy = c5
		fz = c6
		fA = c7
		fB = c8
		fC = c9
		fD = da
		fE = db
		fF = dc
		fG = dd
		fH = de
		fI = df
		fJ = dg
		fK = dh
		fL = di
		fM = dj
		fN = dk
		fO = dl
		goto q
	}
	bC = cZ
	bD = c0
	bE = c1
	bF = c2
	bG = c3
	bH = c4
	bI = c5
	bJ = c6
	bK = c7
	bL = c8
	bM = c9
	bN = da
	bO = db
	bP = dc
	bQ = dd
	bR = de
	bS = df
	bT = dg
	bU = dh
	bV = di
	bW = dj
	bX = dk
	bY = dl
	bZ = dm
	goto g
r:
	st = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < st {
		goto ar
	}
	su = st + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = su
	if su != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
ar:
	cZ = ht
	c0 = g6
	c1 = g7
	c2 = hs
	c3 = hq
	c4 = g9
	c5 = g8
	c6 = ha
	c7 = hp
	c8 = hb
	c9 = ho
	da = hc
	db = hd
	dc = he
	dd = hf
	de = hg
	df = hh
	dg = hi
	dh = hj
	di = hk
	dj = hl
	dk = hm
	dl = hn
	dm = hr
	goto h
as:
	ss = 0
	g6 = r5
	g7 = r6
	g8 = r7
	g9 = r8
	ha = r9
	hb = sa
	hc = sb
	hd = sc
	he = sd
	hf = se
	hg = sf
	hh = sg
	hi = sh
	hj = si
	hk = sj
	hl = sk
	hm = sl
	hn = sm
	ho = sn
	hp = so
	hq = ss
	hr = sp
	ea = sq
	hs = ss
	ht = sr
	goto r
V:
	jf = 0
	r5 = iV
	r6 = jf
	r7 = jf
	r8 = iW
	r9 = iX
	sa = iY
	sb = iZ
	sc = i0
	sd = i1
	se = i2
	sf = i3
	sg = i4
	sh = i5
	si = i6
	sj = i7
	sk = i8
	sl = i9
	sm = ja
	sn = jb
	so = jc
	sp = jf
	sq = jd
	sr = je
	goto as
ao:
	aj = 0
	iV = aj
	iW = aj
	iX = aj
	iY = aj
	iZ = 594
	i0 = aj
	i1 = aj
	i2 = aj
	i3 = aj
	i4 = aj
	i5 = aj
	i6 = aj
	i7 = aj
	i8 = aj
	i9 = aj
	ja = aj
	jb = r4
	jc = aj
	jd = c
	je = aj
	goto V
cB:
	ji = 0
	jj = m.Env.PyObject_IsTrue(m, l3)
	a = m.M
	if ji <= jj {
		jk = jj
		goto cC
	}
	aJ = ji
	aK = 595
	goto b
aq:
	tw = m.G26
	if l4 == tw {
		goto at
	}
	tx = m.G14
	if l4 == tx {
		goto at
	}
	ty = m.G5
	if l4 != ty {
		goto cD
	}
at:
	tz = m.G26
	jo = base.B2i32(l4 == tz)
cE:
	if jo == 0 {
		goto au
	}
	jp = 0
	tA = m.G1
	tB = *(*int32)(unsafe.Add(a, uint32(tA)+uint32(_consts[57])))
	tC = m.Env.PyDict_SetItem(m, c, tB, l4)
	a = m.M
	if jp <= tC {
		goto au
	}
	aJ = jp
	aK = 598
	goto b
cD:
	jm = 0
	jn = m.Env.PyObject_IsTrue(m, l4)
	a = m.M
	if jm <= jn {
		jo = jn
		goto cE
	}
	aJ = jm
	aK = 597
	goto b
au:
	tD = m.G26
	if l9 == tD {
		goto av
	}
	tE = m.G14
	if l9 == tE {
		goto av
	}
	tF = m.G5
	if l9 != tF {
		goto cF
	}
av:
	tG = m.G26
	js = base.B2i32(l9 == tG)
cG:
	if js == 0 {
		goto aw
	}
	jt = 0
	tH = m.G1
	tI = *(*int32)(unsafe.Add(a, uint32(tH)+uint32(_consts[58])))
	tJ = m.Env.PyDict_SetItem(m, c, tI, l9)
	a = m.M
	if jt <= tJ {
		goto aw
	}
	aJ = jt
	aK = 600
	goto b
cF:
	jq = 0
	jr = m.Env.PyObject_IsTrue(m, l9)
	a = m.M
	if jq <= jr {
		js = jr
		goto cG
	}
	aJ = jq
	aK = 599
	goto b
aw:
	tK = m.G26
	if l10 == tK {
		goto ax
	}
	tL = m.G14
	if l10 == tL {
		goto ax
	}
	tM = m.G5
	if l10 != tM {
		goto cH
	}
ax:
	tN = m.G26
	jw = base.B2i32(l10 == tN)
cI:
	if jw == 0 {
		goto ay
	}
	jx = 0
	tO = m.G1
	tP = *(*int32)(unsafe.Add(a, uint32(tO)+uint32(_consts[59])))
	tQ = m.Env.PyDict_SetItem(m, c, tP, l10)
	a = m.M
	if jx <= tQ {
		goto ay
	}
	aJ = jx
	aK = 602
	goto b
cH:
	ju = 0
	jv = m.Env.PyObject_IsTrue(m, l10)
	a = m.M
	if ju <= jv {
		jw = jv
		goto cI
	}
	aJ = ju
	aK = 601
	goto b
ay:
	tR = m.G26
	if l11 == tR {
		goto az
	}
	tS = m.G14
	if l11 == tS {
		goto az
	}
	tT = m.G5
	if l11 != tT {
		goto cJ
	}
az:
	tU = m.G26
	jA = base.B2i32(l11 == tU)
cK:
	if jA == 0 {
		goto aA
	}
	jB = 0
	tV = m.G1
	tW = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[60])))
	tX = m.Env.PyDict_SetItem(m, c, tW, l11)
	a = m.M
	if jB <= tX {
		goto aA
	}
	aJ = jB
	aK = 604
	goto b
cJ:
	jy = 0
	jz = m.Env.PyObject_IsTrue(m, l11)
	a = m.M
	if jy <= jz {
		jA = jz
		goto cK
	}
	aJ = jy
	aK = 603
	goto b
aA:
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		aJ = 0
		aK = 605
		goto b
	}
	jC = 0
	tY = m.G1
	tZ = *(*int32)(unsafe.Add(a, uint32(tY)+uint32(_consts[61])))
	t0 = m.Env.PyDict_SetItem(m, d, tZ, l2)
	a = m.M
	if t0 < jC {
		r3 = jC
		goto aB
	}
	jD = 0
	t1 = m.G1
	t2 = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[62])))
	t3 = m.Env.PyDict_SetItem(m, d, t2, c)
	a = m.M
	if t3 < jD {
		r3 = jD
		goto aB
	}
	t4 = m.G26
	if l8 == t4 {
		goto aC
	}
	t5 = m.G14
	if l8 == t5 {
		goto aC
	}
	t6 = m.G5
	if l8 != t6 {
		goto cL
	}
aC:
	t7 = m.G26
	jG = base.B2i32(l8 == t7)
cM:
	if jG == 0 {
		goto aD
	}
	jH = 0
	t8 = m.G1
	t9 = *(*int32)(unsafe.Add(a, uint32(t8)+uint32(_consts[63])))
	ua = m.Env.PyDict_SetItem(m, d, t9, l8)
	a = m.M
	if jH <= ua {
		goto aD
	}
	iT = jH
	iU = 607
aE:
	ap = 0
	u = iT
	v = ap
	w = ap
	x = ap
	y = d
	z = ap
	A = b
	B = o
	C = c
	D = iU
	E = ap
	F = ap
	G = ap
	H = ap
	I = ap
	J = ap
	K = ap
	L = ap
	N = ap
	O = ap
	P = ap
	goto a
aB:
	an = 0
	iV = an
	iW = an
	iX = an
	iY = an
	iZ = 605
	i0 = an
	i1 = an
	i2 = an
	i3 = an
	i4 = an
	i5 = an
	i6 = an
	i7 = an
	i8 = an
	i9 = an
	ja = an
	jb = c
	jc = r3
	jd = d
	je = an
	goto V
cL:
	jE = 0
	jF = m.Env.PyObject_IsTrue(m, l8)
	a = m.M
	if jE <= jF {
		jG = jF
		goto cM
	}
	iT = jE
	iU = 606
	goto aE
aD:
	hu = 0
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == 0 {
		iT = hu
		iU = 608
		goto aE
	}
	g = m.Env.PyDict_New(m)
	a = m.M
	if g == 0 {
		aq = 0
		u = hu
		v = aq
		w = aq
		x = aq
		y = d
		z = aq
		A = b
		B = o
		C = c
		D = 609
		E = aq
		F = aq
		G = aq
		H = aq
		I = aq
		J = aq
		K = aq
		L = aq
		N = aq
		O = aq
		P = e
		goto a
	}
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == 0 {
		as = 0
		u = hu
		v = as
		w = as
		x = as
		y = d
		z = as
		A = b
		B = o
		C = c
		D = 610
		E = as
		F = as
		G = as
		H = as
		I = as
		J = as
		K = as
		L = as
		N = as
		O = g
		P = e
		goto a
	}
	gv = 0
	i = m.Env.PySet_New(m, gv)
	a = m.M
	if i == 0 {
		aw = 0
		u = aw
		v = aw
		w = aw
		x = gv
		y = d
		z = aw
		A = b
		B = o
		C = c
		D = 611
		E = aw
		F = aw
		G = aw
		H = aw
		I = aw
		J = aw
		K = aw
		L = aw
		N = h
		O = g
		P = e
		goto a
	}
	jI = m.G1
	ub = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[64])))
	hv = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[65])))
	uc = *(*int32)(unsafe.Add(a, uint32(hv)+12))
	eU = m.Env.X_PyDict_GetItem_KnownHash(m, ub, hv, uc)
	a = m.M
	if eU == 0 {
		goto cN
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < jJ {
		ax = eU
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(eU))) = jJ + 1
	ax = eU
aF:
	hw = 612
	hx = 0
	bo = m.Env.PySequence_List(m, l5)
	a = m.M
	if bo != 0 {
		goto cO
	}
	ay = 0
	rP = ay
	rQ = ay
	rR = ay
	rS = ay
	rT = ay
	rU = ay
	rV = ay
	rW = ay
	rX = ay
	rY = ay
	rZ = ay
	r0 = ay
	r1 = hx
cP:
	r2 = 0
	dn = rP
	do = rQ
	dp = rR
	dq = r2
	dr = r2
	ds = rS
	dt = ax
	du = rT
	dv = d
	dw = rU
	dx = b
	dy = o
	dz = c
	dA = hw
	dB = rV
	dC = rW
	dD = rX
	dE = rY
	dF = rZ
	dG = r0
	dH = r1
	dI = i
	dJ = h
	dK = g
	dL = e
	goto l
W:
	aI = 0
	u = aI
	v = aI
	w = aI
	x = iS
	y = d
	z = aI
	A = b
	B = o
	C = c
	D = 612
	E = aI
	F = aI
	G = aI
	H = aI
	I = aI
	J = aI
	K = aI
	L = i
	N = h
	O = g
	P = e
	goto a
cN:
	jK = m.Env.PyErr_Occurred(m)
	a = m.M
	if jK == 0 {
		goto cQ
	}
	ud = m.G20
	ue = *(*int32)(unsafe.Add(a, uint32(ud)))
	uf = m.Env.PyErr_GivenExceptionMatches(m, jK, ue)
	a = m.M
	if uf == 0 {
		iS = gv
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cQ:
	jL = Fn5723(m, hv)
	a = m.M
	if jL == 0 {
		iS = gv
		goto W
	}
	ax = jL
	goto aF
cO:
	ug = m.G5
	uh = m.G14
	ui = m.G26
	jM = base.B2i32(l6 == ui) | (base.B2i32(l6 == uh) | base.B2i32(l6 == ug))
	if jM != 1 {
		goto cR
	}
	uj = m.G26
	jP = base.B2i32(l6 == uj)
cS:
	if jP == 0 {
		goto cT
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 1073741823 < jQ {
		ak = l6
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = jQ + 1
	ak = l6
m:
	uk = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	ul = m.G11
	if uk != ul {
		goto aG
	}
	um = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, ak)
	a = m.M
	if um == 0 {
		goto aG
	}
	jR = *(*int32)(unsafe.Add(a, uint32(ak)))
	if jR <= 1073741823 {
		goto cU
	}
	bp = ak
X:
	eW = m.Env.PyNumber_Add(m, bo, bp)
	a = m.M
	if eW != 0 {
		goto cV
	}
	aA = 0
	dn = aA
	do = aA
	dp = bo
	dq = aA
	dr = bp
	ds = aA
	dt = ax
	du = aA
	dv = d
	dw = aA
	dx = b
	dy = o
	dz = c
	dA = hw
	dB = aA
	dC = aA
	dD = aA
	dE = aA
	dF = aA
	dG = aA
	dH = hx
	dI = i
	dJ = h
	dK = g
	dL = e
	goto l
aH:
	aH = 0
	rP = aH
	rQ = aH
	rR = bo
	rS = aH
	rT = aH
	rU = aH
	rV = aH
	rW = aH
	rX = aH
	rY = aH
	rZ = aH
	r0 = rO
	r1 = aH
	goto cP
cR:
	jN = 0
	jO = m.Env.PyObject_IsTrue(m, l6)
	a = m.M
	if jO < jN {
		rO = jN
		goto aH
	}
	jP = jO
	goto cS
cT:
	hy = 0
	aT = m.Env.PyList_New(m, hy)
	a = m.M
	if aT == hy {
		rO = hy
		goto aH
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eV {
		ak = aT
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = eV + 1
	if eV == 1073741823 {
		ak = aT
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = eV
	if eV != 0 {
		ak = aT
		goto m
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	ak = aT
	goto m
aI:
	if 1073741823 < hz {
		bp = gw
		goto X
	}
	jU = hz + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = jU
	if jU != 0 {
		bp = gw
		goto X
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	bp = gw
	goto X
aG:
	jT = m.Env.PySequence_List(m, ak)
	a = m.M
	if jT != 0 {
		goto cW
	}
	az = 0
	dn = az
	do = az
	dp = bo
	dq = ak
	dr = az
	ds = az
	dt = ax
	du = az
	dv = d
	dw = az
	dx = b
	dy = o
	dz = c
	dA = hw
	dB = az
	dC = az
	dD = az
	dE = az
	dF = az
	dG = az
	dH = hx
	dI = i
	dJ = h
	dK = g
	dL = e
	goto l
cU:
	jS = jR + 1
	*(*int32)(unsafe.Add(a, uint32(ak))) = jS
	hz = jS
	gw = ak
	goto aI
cW:
	un = *(*int32)(unsafe.Add(a, uint32(ak)))
	hz = un
	gw = jT
	goto aI
cV:
	jV = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < jV {
		goto aJ
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = jW
	if jW != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
aJ:
	jX = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < jX {
		goto aK
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = jY
	if jY != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
aK:
	uo = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	up = m.G32
	if uo == up {
		goto cX
	}
	dM = 0
	j3 = b + 148
	eX = ax
	j4 = -2147483647
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eW
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dM
	j = Fn5718(m, eX, j3, j4)
	a = m.M
	if dM == 0 {
		goto Y
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < j5 {
		goto Y
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = j6
	if j6 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
Y:
	j7 = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < j7 {
		goto aL
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(eW))) = j8
	if j8 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, eW)
	a = m.M
aL:
	j9 = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < j9 {
		goto aM
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(eX))) = ka
	if ka != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
aM:
	hC = 0
	if j == hC {
		iS = hC
		goto W
	}
	kb = m.G1
	uq = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[64])))
	hD = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[66])))
	ur = *(*int32)(unsafe.Add(a, uint32(hD)+12))
	eY = m.Env.X_PyDict_GetItem_KnownHash(m, uq, hD, ur)
	a = m.M
	if eY == 0 {
		goto cZ
	}
	kc = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < kc {
		aL = eY
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(eY))) = kc + 1
	aL = eY
aN:
	kf = 0
	dN = m.Env.PySet_New(m, kf)
	a = m.M
	if dN != 0 {
		goto c0
	}
	hE = 0
	lw = aL
	lx = 613
	ly = hE
	lz = hE
	lA = hE
	lB = kf
c1:
	br = 0
	fP = br
	fQ = br
	fR = lw
	fS = br
	fT = br
	fU = br
	fV = d
	fW = br
	fX = b
	fY = o
	fZ = c
	f0 = lx
	f1 = br
	f2 = br
	f3 = ly
	f4 = lz
	f5 = lA
	f6 = lB
	f7 = j
	f8 = i
	f9 = h
	ga = g
	gb = e
	goto U
cX:
	hA = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	hB = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	jZ = *(*int32)(unsafe.Add(a, uint32(hB)))
	if 1073741823 < jZ {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(hB))) = jZ + 1
c2:
	j0 = *(*int32)(unsafe.Add(a, uint32(hA)))
	if 1073741823 < j0 {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(hA))) = j0 + 1
c3:
	j1 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < j1 {
		goto aO
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = j2
	if j2 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aO:
	dM = hB
	j3 = b + 144
	eX = hA
	j4 = 2
	goto cY
aP:
	aS = 0
	u = aS
	v = aS
	w = aS
	x = hC
	y = d
	z = aS
	A = b
	B = o
	C = c
	D = 613
	E = aS
	F = aS
	G = aS
	H = aS
	I = aS
	J = aS
	K = j
	L = i
	N = h
	O = g
	P = e
	goto a
cZ:
	kd = m.Env.PyErr_Occurred(m)
	a = m.M
	if kd == 0 {
		goto c4
	}
	us = m.G20
	ut = *(*int32)(unsafe.Add(a, uint32(us)))
	uu = m.Env.PyErr_GivenExceptionMatches(m, kd, ut)
	a = m.M
	if uu == 0 {
		goto aP
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c4:
	ke = Fn5723(m, hD)
	a = m.M
	if ke == 0 {
		goto aP
	}
	aL = ke
	goto aN
aQ:
	aZ = 0
	u = aZ
	v = aZ
	w = aZ
	x = rN
	y = d
	z = aZ
	A = b
	B = o
	C = c
	D = 614
	E = aZ
	F = aZ
	G = aZ
	H = aZ
	I = aZ
	J = l
	K = j
	L = i
	N = h
	O = g
	P = e
	goto a
aR:
	rN = 0
	goto aQ
aS:
	bB = 0
	u = bB
	v = bB
	w = bB
	x = hL
	y = d
	z = bB
	A = b
	B = o
	C = c
	D = 615
	E = bB
	F = bB
	G = bB
	H = bB
	I = k
	J = l
	K = j
	L = i
	N = h
	O = g
	P = e
	goto a
aT:
	bA = 0
	eb = rJ
	ec = bA
	ed = rK
	ee = rL
	ef = bA
	eg = bA
	eh = d
	ei = bA
	ej = b
	ek = o
	el = c
	em = rM
	en = bA
	eo = bA
	ep = bA
	eq = bA
	er = k
	es = l
	et = j
	eu = i
	ev = h
	ew = g
	ex = e
	goto k
aU:
	d9 = 0
	iV = d9
	iW = d9
	iX = d9
	iY = rE
	iZ = rF
	i0 = d9
	i1 = d9
	i2 = rG
	i3 = rH
	i4 = k
	i5 = l
	i6 = j
	i7 = i
	i8 = h
	i9 = g
	ja = e
	jb = c
	jc = d
	jd = rI
	je = d9
	goto V
Z:
	rD = 0
	rE = rD
	rF = iQ
	rG = rD
	rH = iR
	rI = al
	goto aU
aV:
	rz = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < rz {
		goto aW
	}
	rA = rz + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = rA
	if rA != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aW:
	yd = Fn5822(m)
	a = m.M
	if yd != 0 {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ry
	rB = m.G1
	if cO != 0 {
		goto c6
	}
	rC = 29282
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = rB + rC
	ye = m.G34
	yf = *(*int32)(unsafe.Add(a, uint32(ye)))
	yg = m.Env.PyErr_Format(m, yf, rB+55781, b+128)
	a = m.M
c5:
	rJ = 0
	rK = cO
	rL = 0
	rM = 615
	goto aT
aX:
	cY = 0
	u = cY
	v = cY
	w = cY
	x = cY
	y = d
	z = cY
	A = b
	B = o
	C = c
	D = 620
	E = cY
	F = cY
	G = f
	H = n
	I = k
	J = l
	K = j
	L = i
	N = h
	O = g
	P = e
	goto a
c8:
	lC = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < lC {
		goto aY
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = lD
	if lD != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
aY:
	u6 = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	u7 = m.G32
	if u6 == u7 {
		goto c9
	}
	e6 = aW
	hW = 0
	lI = b + 148
	lJ = -2147483647
da:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = hW
	aC = Fn5718(m, e6, lI, lJ)
	a = m.M
	Fn5701(m, hW)
	a = m.M
	lK = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < lK {
		goto aZ
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = lL
	if lL != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
aZ:
	if aC == 0 {
		goto aX
	}
	lM = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	u8 = m.G11
	if lM == u8 {
		goto db
	}
	u9 = m.G13
	if lM != u9 {
		goto dc
	}
db:
	lN = *(*int32)(unsafe.Add(a, uint32(aC)))
	if lN <= 1073741823 {
		goto dd
	}
	gD = 0
	U = aC
	e8 = 0
aa:
	hY = b + 148
	hZ = b + 144 | 4
	e9 = 0
	aE = gD
	p = e9
	ag = e9
	q = e9
	ah = e9
	ai = e9
n:
	if e8 != 0 {
		goto de
	}
	vc = *(*int32)(unsafe.Add(a, uint32(U)+4))
	vd = m.G11
	lU = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if vc != vd {
		goto df
	}
	if lU <= aE {
		goto s
	}
	ve = *(*int32)(unsafe.Add(a, uint32(U)+12))
	h0 = *(*int32)(unsafe.Add(a, uint32(ve+aE<<2)))
	lV = *(*int32)(unsafe.Add(a, uint32(h0)))
	if lV < 1073741824 {
		lX = lV
		h2 = h0
		goto a0
	}
	h3 = h0
a1:
	d1 = aE + 1
	am = h3
dg:
	Fn5701(m, q)
	a = m.M
	xh = m.G1
	xi = *(*int32)(unsafe.Add(a, uint32(xh)+uint32(_consts[67])))
	bx = Fn5715(m, xi)
	a = m.M
	if bx != 0 {
		goto dh
	}
	pj = 0
di:
	co = 0
	cp = p
	cq = U
	cr = ag
	cs = pj
	ct = d
	cu = am
	cv = b
	cw = o
	cx = c
	cy = 621
	cz = ah
	cA = ai
	cB = f
	cC = n
	cD = k
	cE = l
	cF = j
	cG = i
	cH = h
	cI = g
	cJ = e
	goto e
c0:
	uv = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	uw = m.G32
	if uv == uw {
		goto dj
	}
	dO = aL
	kk = b + 148
	cK = 0
	kl = -2147483647
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dN
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cK
	ux = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(ux)+uint32(_consts[68])))
	if cL == 0 {
		kv = dO
		kw = cK
		kx = dN
		goto dl
	}
	km = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < km {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = km + 1
dm:
	l = m.Env.PyObject_Vectorcall(m, dO, kk, kl, cL)
	a = m.M
	if cK == 0 {
		goto ab
	}
	kn = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < kn {
		goto ab
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = ko
	if ko != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
ab:
	kp = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < kp {
		goto a2
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = kq
	if kq != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
a2:
	kr = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < kr {
		goto a3
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = ks
	if ks != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
a3:
	kt = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < kt {
		goto a4
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = ku
	if ku != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
a4:
	if l != 0 {
		goto dn
	}
	hH = 0
	kv = hH
	kw = hH
	kx = hH
dl:
	at = 0
	cZ = at
	c0 = at
	c1 = at
	c2 = kv
	c3 = at
	c4 = at
	c5 = kw
	c6 = at
	c7 = d
	c8 = at
	c9 = c
	da = 613
	db = at
	dc = at
	dd = at
	de = at
	df = at
	dg = at
	dh = j
	di = i
	dj = h
	dk = g
	dl = e
	dm = kx
	goto h
dj:
	hF = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	hG = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	kg = *(*int32)(unsafe.Add(a, uint32(hG)))
	if 1073741823 < kg {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(hG))) = kg + 1
do:
	kh = *(*int32)(unsafe.Add(a, uint32(hF)))
	if 1073741823 < kh {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(hF))) = kh + 1
dp:
	ki = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ki {
		goto a5
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = kj
	if kj != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
a5:
	dO = hF
	kk = b + 144
	cK = hG
	kl = 2
	goto dk
dn:
	ky = m.G1
	uy = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[64])))
	hI = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[69])))
	uz = *(*int32)(unsafe.Add(a, uint32(hI)+12))
	eZ = m.Env.X_PyDict_GetItem_KnownHash(m, uy, hI, uz)
	a = m.M
	if eZ == 0 {
		goto dq
	}
	kz = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < kz {
		aU = eZ
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(eZ))) = kz + 1
	aU = eZ
a6:
	uD = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	uE = m.G32
	if uD == uE {
		goto dr
	}
	dP = 0
	e0 = aU
	kG = b + 148
	kH = -2147483647
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dP
	k = Fn5718(m, e0, kG, kH)
	a = m.M
	if dP == 0 {
		goto ac
	}
	kI = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < kI {
		goto ac
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = kJ
	if kJ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
ac:
	kK = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < kK {
		goto a7
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(e0))) = kL
	if kL != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, e0)
	a = m.M
a7:
	hL = 0
	if k == hL {
		rN = hL
		goto aQ
	}
	kM = m.G1
	uF = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[64])))
	hM = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[70])))
	uG = *(*int32)(unsafe.Add(a, uint32(hM)+12))
	e1 = m.Env.X_PyDict_GetItem_KnownHash(m, uF, hM, uG)
	a = m.M
	if e1 == 0 {
		goto dt
	}
	kN = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < kN {
		aV = e1
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(e1))) = kN + 1
	aV = e1
a8:
	uK = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	uL = m.G32
	if uK == uL {
		goto du
	}
	dQ = aV
	cM = 0
	kU = b + 144 | 4
	kV = -2147483648
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = l12
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cM
	uM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(uM)+uint32(_consts[71])))
	if cN == 0 {
		k4 = dQ
		k5 = cM
		goto dw
	}
	kW = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < kW {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = kW + 1
dx:
	al = m.Env.PyObject_Vectorcall(m, dQ, kU, kV, cN)
	a = m.M
	if cM == 0 {
		goto ad
	}
	kX = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < kX {
		goto ad
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = kY
	if kY != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
ad:
	kZ = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < kZ {
		goto a9
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = k0
	if k0 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
a9:
	k1 = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < k1 {
		goto ba
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = k2
	if k2 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
ba:
	if al != 0 {
		goto dy
	}
	k3 = 0
	k4 = k3
	k5 = k3
dw:
	rJ = 0
	rK = k4
	rL = k5
	rM = 615
	goto aT
dq:
	kA = m.Env.PyErr_Occurred(m)
	a = m.M
	if kA == 0 {
		goto dz
	}
	uA = m.G20
	uB = *(*int32)(unsafe.Add(a, uint32(uA)))
	uC = m.Env.PyErr_GivenExceptionMatches(m, kA, uB)
	a = m.M
	if uC == 0 {
		goto aR
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dz:
	kB = Fn5723(m, hI)
	a = m.M
	if kB == 0 {
		goto aR
	}
	aU = kB
	goto a6
dr:
	hJ = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	hK = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	kC = *(*int32)(unsafe.Add(a, uint32(hK)))
	if 1073741823 < kC {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(hK))) = kC + 1
dA:
	kD = *(*int32)(unsafe.Add(a, uint32(hJ)))
	if 1073741823 < kD {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(hJ))) = kD + 1
dB:
	kE = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < kE {
		goto bb
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = kF
	if kF != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bb:
	dP = hK
	e0 = hJ
	kG = b + 144
	kH = 2
	goto ds
dt:
	kO = m.Env.PyErr_Occurred(m)
	a = m.M
	if kO == 0 {
		goto dC
	}
	uH = m.G20
	uI = *(*int32)(unsafe.Add(a, uint32(uH)))
	uJ = m.Env.PyErr_GivenExceptionMatches(m, kO, uI)
	a = m.M
	if uJ == 0 {
		goto aS
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dC:
	kP = Fn5723(m, hM)
	a = m.M
	if kP == 0 {
		goto aS
	}
	aV = kP
	goto a8
du:
	hN = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	hO = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	kQ = *(*int32)(unsafe.Add(a, uint32(hO)))
	if 1073741823 < kQ {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(hO))) = kQ + 1
dD:
	kR = *(*int32)(unsafe.Add(a, uint32(hN)))
	if 1073741823 < kR {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(hN))) = kR + 1
dE:
	kS = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < kS {
		goto bc
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = kT
	if kT != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bc:
	dQ = hN
	cM = hO
	kU = b + 144
	kV = 1
	goto dv
dy:
	k6 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	uN = m.G13
	if k6 == uN {
		goto dF
	}
	uO = m.G11
	if k6 != uO {
		goto dG
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if k7 != 2 {
		e2 = k7
		goto bd
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(al)+12))
	gx = *(*int32)(unsafe.Add(a, uint32(k8)))
	k9 = *(*int32)(unsafe.Add(a, uint32(gx)))
	if 1073741823 < k9 {
		la = k8
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(gx))) = k9 + 1
	uP = *(*int32)(unsafe.Add(a, uint32(al)+12))
	la = uP
dH:
	hP = *(*int32)(unsafe.Add(a, uint32(la)+4))
	lb = *(*int32)(unsafe.Add(a, uint32(hP)))
	if lb <= 1073741823 {
		li = lb
		hS = hP
		lj = gx
		goto be
	}
	e3 = hP
	e4 = gx
bf:
	lk = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < lk {
		f = e3
		n = e4
		goto t
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ll
	if ll == 0 {
		lr = e3
		ls = e4
		lt = al
		goto bg
	}
	f = e3
	n = e4
t:
	u0 = m.G1
	u1 = *(*int32)(unsafe.Add(a, uint32(u0)+uint32(_consts[72])))
	bq = Fn5715(m, u1)
	a = m.M
	if bq == 0 {
		goto aX
	}
	u2 = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(u2)+uint32(_consts[73])))
	u3 = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	lv = *(*int32)(unsafe.Add(a, uint32(u3)+72))
	if lv == 0 {
		goto dI
	}
	u4 = m.T0[lv].(func(*base.Module, int32, int32) int32)(m, bq, lu)
	a = m.M
	aW = u4
dJ:
	if aW != 0 {
		goto c8
	}
	lw = bq
	lx = 620
	ly = f
	lz = n
	lA = k
	lB = l
	goto c1
bg:
	m.Env.X_Py_Dealloc(m, lt)
	a = m.M
	f = lr
	n = ls
	goto t
dK:
	lm = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < lm {
		goto bh
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ln
	if ln != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
bh:
	uX = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	hT = *(*int32)(unsafe.Add(a, uint32(uX)+112))
	cO = m.T0[hT].(func(*base.Module, int32) int32)(m, aB)
	a = m.M
	if cO != 0 {
		goto dL
	}
	ry = 0
	goto aV
bi:
	iQ = 615
	iR = 0
	goto Z
dG:
	aB = m.Env.PyObject_GetIter(m, al)
	a = m.M
	if aB != 0 {
		goto dK
	}
	goto bi
be:
	*(*int32)(unsafe.Add(a, uint32(hS))) = li + 1
	e3 = hS
	e4 = lj
	goto bf
dM:
	gy = *(*int32)(unsafe.Add(a, uint32(al)+16))
	lg = *(*int32)(unsafe.Add(a, uint32(gy)))
	if 1073741823 < lg {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(gy))) = lg + 1
dN:
	hR = *(*int32)(unsafe.Add(a, uint32(al)+20))
	lh = *(*int32)(unsafe.Add(a, uint32(hR)))
	if 1073741824 <= lh {
		e3 = hR
		e4 = gy
		goto bf
	}
	li = lh
	hS = hR
	lj = gy
	goto be
bd:
	if e2 < 3 {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	uQ = m.G1
	uR = m.G34
	uS = *(*int32)(unsafe.Add(a, uint32(uR)))
	uT = m.Env.PyErr_Format(m, uS, uQ+107006, b+96)
	a = m.M
	goto bi
dF:
	lc = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if lc == 2 {
		goto dM
	}
	e2 = lc
	goto bd
dO:
	hQ = 0
	ld = 615
	if e2 < hQ {
		iQ = ld
		iR = hQ
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e2
	le = m.G1
	if e2 == 1 {
		goto dP
	}
	lf = 29282
dQ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = le + lf
	uU = m.G34
	uV = *(*int32)(unsafe.Add(a, uint32(uU)))
	uW = m.Env.PyErr_Format(m, uV, le+55781, b+112)
	a = m.M
	iQ = ld
	iR = hQ
	goto Z
dP:
	lf = 107542
	goto dQ
dL:
	e5 = m.T0[hT].(func(*base.Module, int32) int32)(m, aB)
	a = m.M
	if e5 == 0 {
		ry = 1
		goto aV
	}
	lo = 0
	uY = m.T0[hT].(func(*base.Module, int32) int32)(m, aB)
	a = m.M
	uZ = Fn5819(m, uY, 2)
	a = m.M
	if !(lo <= uZ) {
		aM = 0
		bC = aM
		bD = aM
		bE = lo
		bF = cO
		bG = aB
		bH = aM
		bI = aM
		bJ = aM
		bK = d
		bL = aM
		bM = c
		bN = 615
		bO = aM
		bP = aM
		bQ = aM
		bR = aM
		bS = k
		bT = l
		bU = j
		bV = i
		bW = h
		bX = g
		bY = e
		bZ = e5
		goto g
	}
	lp = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < lp {
		f = e5
		n = cO
		goto t
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = lq
	if lq != 0 {
		f = e5
		n = cO
		goto t
	}
	lr = e5
	ls = cO
	lt = aB
	goto bg
dI:
	u5 = m.Env.PyObject_GetAttr(m, bq, lu)
	a = m.M
	aW = u5
	goto dJ
c9:
	hU = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	hV = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	lE = *(*int32)(unsafe.Add(a, uint32(hV)))
	if 1073741823 < lE {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(hV))) = lE + 1
dR:
	lF = *(*int32)(unsafe.Add(a, uint32(hU)))
	if 1073741823 < lF {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(hU))) = lF + 1
dS:
	lG = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < lG {
		goto bj
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = lH
	if lH != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bj:
	e6 = hU
	hW = hV
	lI = b + 144
	lJ = 2
	goto da
bk:
	rx = 0
	g6 = rl
	g7 = rx
	g8 = rm
	g9 = ro
	ha = rp
	hb = rq
	hc = rr
	hd = rs
	he = rt
	hf = f
	hg = n
	hh = k
	hi = l
	hj = j
	hk = i
	hl = h
	hm = g
	hn = e
	ho = c
	hp = d
	hq = rn
	hr = ru
	ea = rv
	hs = rx
	ht = rw
	goto r
bl:
	iP = 0
	rl = rc
	rm = iP
	rn = rd
	ro = re
	rp = rf
	rq = rg
	rr = rh
	rs = ri
	rt = rj
	ru = iP
	rv = rk
	rw = iP
	goto bk
bm:
	if 1073741823 < hX {
		gD = gA
		U = gB
		e8 = gC
		goto aa
	}
	lT = hX + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = lT
	if lT != 0 {
		gD = gA
		U = gB
		e8 = gC
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	gD = gA
	U = gB
	e8 = gC
	goto aa
dc:
	lQ = 620
	lR = 0
	gz = m.Env.PyObject_GetIter(m, aC)
	a = m.M
	if gz != 0 {
		goto dT
	}
	rE = lR
	rF = lQ
	rG = f
	rH = n
	rI = aC
	goto aU
dd:
	lO = lN + 1
	*(*int32)(unsafe.Add(a, uint32(aC))) = lO
	lP = 0
	gA = lP
	hX = lO
	gB = aC
	gC = lP
	goto bm
dT:
	va = *(*int32)(unsafe.Add(a, uint32(gz)+4))
	lS = *(*int32)(unsafe.Add(a, uint32(va)+112))
	if lS == 0 {
		e7 = 0
		rc = e7
		rd = gz
		re = e7
		rf = e7
		rg = lR
		rh = lQ
		ri = e7
		rj = e7
		rk = aC
		goto bl
	}
	vb = *(*int32)(unsafe.Add(a, uint32(aC)))
	gA = -1
	hX = vb
	gB = gz
	gC = lS
	goto bm
ae:
	rc = X
	rd = U
	re = ag
	rf = iN
	rg = am
	rh = iO
	ri = ah
	rj = ai
	rk = ac
	goto bl
af:
	ra = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ra {
		goto bn
	}
	rb = ra + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = rb
	if rb != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bn:
	x8 = Fn5822(m)
	a = m.M
	if x8 != 0 {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = iL
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = iJ
	x9 = m.G1
	ya = m.G34
	yb = *(*int32)(unsafe.Add(a, uint32(ya)))
	yc = m.Env.PyErr_Format(m, yb, x9+55781, b+32)
	a = m.M
dU:
	iM = 0
	cZ = iM
	c0 = X
	c1 = iM
	c2 = iM
	c3 = U
	c4 = ag
	c5 = iK
	c6 = 0
	c7 = d
	c8 = am
	c9 = c
	da = 623
	db = ah
	dc = ai
	dd = f
	de = n
	df = k
	dg = l
	dh = j
	di = i
	dj = h
	dk = g
	dl = e
	dm = d3
	goto h
bo:
	bC = q0
	bD = X
	bE = q1
	bF = q2
	bG = U
	bH = q3
	bI = q4
	bJ = q5
	bK = d
	bL = am
	bM = c
	bN = q6
	bO = q7
	bP = q8
	bQ = f
	bR = n
	bS = k
	bT = l
	bU = j
	bV = i
	bW = h
	bX = g
	bY = e
	bZ = q9
	goto g
i:
	ey = 0
	ez = X
	eA = U
	eB = af
	eC = d7
	eD = d
	eE = am
	eF = b
	eG = o
	eH = c
	eI = d8
	eJ = ae
	eK = ad
	eL = f
	eM = n
	eN = k
	eO = l
	eP = j
	eQ = i
	eR = h
	eS = g
	eT = e
	goto j
bp:
	d7 = 0
	d8 = 631
	goto i
dV:
	d7 = 0
	d8 = 633
	goto i
bq:
	if qI == 0 {
		goto u
	}
	d6 = m.Env.PyDict_New(m)
	a = m.M
	if d6 == 0 {
		goto br
	}
	xX = m.G1
	xY = *(*int32)(unsafe.Add(a, uint32(xX)+uint32(_consts[74])))
	xZ = m.Env.PyDict_SetDefaultRef(m, e, xY, d6, b+144)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aR != 0 {
		goto dW
	}
	qJ = 0
	fP = qJ
	fQ = X
	fR = d6
	fS = U
	fT = af
	fU = qJ
	fV = d
	fW = am
	fX = b
	fY = o
	fZ = c
	f0 = 633
	f1 = ae
	f2 = ad
	f3 = f
	f4 = n
	f5 = k
	f6 = l
	f7 = j
	f8 = i
	f9 = h
	ga = g
	gb = e
	goto U
bs:
	qH = 0
	dn = qx
	do = qy
	dp = qH
	dq = qH
	dr = qz
	ds = qA
	dt = qB
	du = qC
	dv = d
	dw = qD
	dx = b
	dy = o
	dz = c
	dA = qE
	dB = qF
	dC = qG
	dD = f
	dE = n
	dF = k
	dG = l
	dH = j
	dI = i
	dJ = h
	dK = g
	dL = e
	goto l
bt:
	if qg == 0 {
		goto v
	}
	xM = m.G1
	qh = *(*int32)(unsafe.Add(a, uint32(xM)+uint32(_consts[75])))
	xN = *(*int32)(unsafe.Add(a, uint32(X)+4))
	qi = *(*int32)(unsafe.Add(a, uint32(xN)+72))
	if qi == 0 {
		goto dX
	}
	xO = m.T0[qi].(func(*base.Module, int32, int32) int32)(m, X, qh)
	a = m.M
	bz = xO
dY:
	if bz == 0 {
		goto bp
	}
	d5 = m.Env.PyDict_New(m)
	a = m.M
	if d5 != 0 {
		goto dZ
	}
	qj = 0
	qx = qj
	qy = X
	qz = U
	qA = af
	qB = bz
	qC = qj
	qD = am
	qE = 631
	qF = ae
	qG = ad
	goto bs
bu:
	qf = 0
	cZ = p4
	c0 = p5
	c1 = qf
	c2 = p6
	c3 = p7
	c4 = p8
	c5 = qf
	c6 = p9
	c7 = d
	c8 = qa
	c9 = c
	da = qb
	db = qc
	dc = qd
	dd = f
	de = n
	df = k
	dg = l
	dh = j
	di = i
	dj = h
	dk = g
	dl = e
	dm = qe
	goto h
s:
	mb = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < mb {
		goto bv
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = mc
	if mc != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bv:
	vi = m.G1
	vj = *(*int32)(unsafe.Add(a, uint32(vi)+uint32(_consts[72])))
	bs = Fn5715(m, vj)
	a = m.M
	if bs == 0 {
		goto bw
	}
	vk = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(vk)+uint32(_consts[73])))
	vl = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	me = *(*int32)(unsafe.Add(a, uint32(vl)+72))
	if me == 0 {
		goto d0
	}
	vm = m.T0[me].(func(*base.Module, int32, int32) int32)(m, bs, md)
	a = m.M
	aN = vm
d1:
	if aN != 0 {
		goto d2
	}
	dR = 0
	bC = dR
	bD = p
	bE = dR
	bF = dR
	bG = dR
	bH = ag
	bI = dR
	bJ = dR
	bK = d
	bL = q
	bM = c
	bN = 636
	bO = ah
	bP = ai
	bQ = f
	bR = n
	bS = k
	bT = l
	bU = j
	bV = i
	bW = h
	bX = g
	bY = e
	bZ = bs
	goto g
de:
	lY = m.T0[e8].(func(*base.Module, int32) int32)(m, U)
	a = m.M
	if lY != 0 {
		d1 = aE
		am = lY
		goto dg
	}
	lZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if lZ == 0 {
		goto s
	}
	vf = m.G15
	vg = *(*int32)(unsafe.Add(a, uint32(vf)))
	vh = Fn5742(m, lZ, vg)
	a = m.M
	if vh != 0 {
		goto d3
	}
	ma = 0
	co = ma
	cp = p
	cq = U
	cr = ag
	cs = ma
	ct = d
	cu = q
	cv = b
	cw = o
	cx = c
	cy = 620
	cz = ah
	cA = ai
	cB = f
	cC = n
	cD = k
	cE = l
	cF = j
	cG = i
	cH = h
	cI = g
	cJ = e
	goto e
a0:
	*(*int32)(unsafe.Add(a, uint32(h2))) = lX + 1
	h3 = h2
	goto a1
df:
	if lU <= aE {
		goto s
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(U+16+aE<<2)))
	lW = *(*int32)(unsafe.Add(a, uint32(h1)))
	if 1073741823 < lW {
		h3 = h1
		goto a1
	}
	lX = lW
	h2 = h1
	goto a0
d3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
bw:
	o9 = 0
	u = o9
	v = p
	w = ag
	x = o9
	y = d
	z = q
	A = b
	B = o
	C = c
	D = 636
	E = ah
	F = ai
	G = f
	H = n
	I = k
	J = l
	K = j
	L = i
	N = h
	O = g
	P = e
	goto a
d0:
	vn = m.Env.PyObject_GetAttr(m, bs, md)
	a = m.M
	aN = vn
	goto d1
d2:
	mf = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < mf {
		goto bx
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = mg
	if mg != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
bx:
	if jM == 0 {
		goto d4
	}
	vo = m.G26
	mj = base.B2i32(l6 == vo)
d5:
	if mj == 0 {
		goto d6
	}
	mk = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 1073741823 < mk {
		aY = l6
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = mk + 1
	aY = l6
o:
	vp = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	vq = m.G32
	if vp == vq {
		goto d7
	}
	mp = -2147483647
	fb = aN
	h7 = 0
	mq = hY
d8:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = h7
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aY
	aD = Fn5718(m, fb, mq, mp)
	a = m.M
	Fn5701(m, h7)
	a = m.M
	mr = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < mr {
		goto by
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = ms
	if ms != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
by:
	mt = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < mt {
		goto bz
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(fb))) = mu
	if mu != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, fb)
	a = m.M
bz:
	if aD == 0 {
		goto bw
	}
	mv = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	vr = m.G11
	if mv == vr {
		goto d9
	}
	vs = m.G13
	if mv != vs {
		goto ea
	}
d9:
	mw = *(*int32)(unsafe.Add(a, uint32(aD)))
	if mw <= 1073741823 {
		goto eb
	}
	Q = aD
	gI = 0
	fc = 0
ag:
	mC = 0
	R = mC
	r = ag
	aF = gI
	S = mC
	s = ah
	t = ai
p:
	if fc != 0 {
		goto ec
	}
	vv = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	vw = m.G11
	mD = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if vv != vw {
		goto ed
	}
	if mD <= aF {
		goto w
	}
	vx = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	h9 = *(*int32)(unsafe.Add(a, uint32(vx+aF<<2)))
	mE = *(*int32)(unsafe.Add(a, uint32(h9)))
	if mE < 1073741824 {
		mG = mE
		ib = h9
		goto bA
	}
	ic = h9
bB:
	V = ic
	dW = aF + 1
ee:
	Fn5701(m, S)
	a = m.M
	wl = m.G1
	wm = *(*int32)(unsafe.Add(a, uint32(wl)+uint32(_consts[67])))
	bu = Fn5715(m, wm)
	a = m.M
	if bu != 0 {
		goto ef
	}
	nD = 0
eg:
	b0 = R
	b1 = p
	b2 = Q
	b3 = 0
	b4 = nD
	b5 = r
	b6 = V
	b7 = d
	b8 = q
	b9 = b
	ca = o
	cb = c
	cc = 637
	cd = s
	ce = t
	cf = f
	cg = n
	ch = k
	ci = l
	cj = j
	ck = i
	cl = h
	cm = g
	cn = e
	goto f
bC:
	o8 = 0
	b0 = o8
	b1 = p
	b2 = o4
	b3 = o5
	b4 = o6
	b5 = ag
	b6 = o8
	b7 = d
	b8 = q
	b9 = b
	ca = o
	cb = c
	cc = o7
	cd = ah
	ce = ai
	cf = f
	cg = n
	ch = k
	ci = l
	cj = j
	ck = i
	cl = h
	cm = g
	cn = e
	goto f
bD:
	o4 = aN
	o5 = 0
	o6 = o3
	o7 = 636
	goto bC
d4:
	mh = 0
	mi = m.Env.PyObject_IsTrue(m, l6)
	a = m.M
	if mi < mh {
		o3 = mh
		goto bD
	}
	mj = mi
	goto d5
d6:
	h4 = 0
	aX = m.Env.PyList_New(m, h4)
	a = m.M
	if aX == h4 {
		o3 = h4
		goto bD
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fa {
		aY = aX
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = fa + 1
	if fa == 1073741823 {
		aY = aX
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = fa
	if fa != 0 {
		aY = aX
		goto o
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	aY = aX
	goto o
d7:
	h5 = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	h6 = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	ml = *(*int32)(unsafe.Add(a, uint32(h6)))
	if 1073741823 < ml {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(h6))) = ml + 1
eh:
	mm = *(*int32)(unsafe.Add(a, uint32(h5)))
	if 1073741823 < mm {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(h5))) = mm + 1
ei:
	mn = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < mn {
		goto bE
	}
	mo = mn + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = mo
	if mo != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bE:
	mp = 2
	fb = h5
	h7 = h6
	mq = b + 144
	goto d8
bF:
	if 1073741823 < h8 {
		Q = gF
		gI = gG
		fc = gH
		goto ag
	}
	mB = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = mB
	if mB != 0 {
		Q = gF
		gI = gG
		fc = gH
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	Q = gF
	gI = gG
	fc = gH
	goto ag
ea:
	gE = m.Env.PyObject_GetIter(m, aD)
	a = m.M
	if gE != 0 {
		goto ej
	}
	mz = 0
	co = mz
	cp = p
	cq = aD
	cr = ag
	cs = mz
	ct = d
	cu = q
	cv = b
	cw = o
	cx = c
	cy = 636
	cz = ah
	cA = ai
	cB = f
	cC = n
	cD = k
	cE = l
	cF = j
	cG = i
	cH = h
	cI = g
	cJ = e
	goto e
eb:
	mx = mw + 1
	*(*int32)(unsafe.Add(a, uint32(aD))) = mx
	my = 0
	gF = aD
	h8 = mx
	gG = my
	gH = my
	goto bF
ej:
	vt = *(*int32)(unsafe.Add(a, uint32(gE)+4))
	mA = *(*int32)(unsafe.Add(a, uint32(vt)+112))
	if mA == 0 {
		o4 = gE
		o5 = 0
		o6 = aD
		o7 = 636
		goto bC
	}
	vu = *(*int32)(unsafe.Add(a, uint32(aD)))
	gF = gE
	h8 = vu
	gG = -1
	gH = mA
	goto bF
bG:
	o2 = 0
	a0 = T
	a1 = p
	a2 = Q
	a3 = o2
	a4 = o2
	a5 = oY
	a6 = V
	a7 = d
	a8 = q
	a9 = b
	ba = o
	bb = c
	bc = oZ
	bd = o0
	be = o1
	bf = f
	bg = n
	bh = k
	bi = l
	bj = j
	bk = i
	bl = h
	bm = g
	bn = e
	goto c
bH:
	a0 = T
	a1 = p
	a2 = Q
	a3 = nX
	a4 = W
	a5 = r
	a6 = V
	a7 = d
	a8 = q
	a9 = b
	ba = o
	bb = c
	bc = in
	bd = s
	be = t
	bf = f
	bg = n
	bh = k
	bi = l
	bj = j
	bk = i
	bl = h
	bm = g
	bn = e
	goto c
ah:
	oW = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < oW {
		goto bI
	}
	oX = oW + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = oX
	if oX != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bI:
	xc = Fn5822(m)
	a = m.M
	if xc != 0 {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = iv
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iu
	xd = m.G1
	xe = m.G34
	xf = *(*int32)(unsafe.Add(a, uint32(xe)))
	xg = m.Env.PyErr_Format(m, xf, xd+55781, b+80)
	a = m.M
ek:
	cZ = T
	c0 = p
	c1 = Q
	c2 = iw
	c3 = 0
	c4 = r
	c5 = 0
	c6 = V
	c7 = d
	c8 = q
	c9 = c
	da = 639
	db = s
	dc = t
	dd = f
	de = n
	df = k
	dg = l
	dh = j
	di = i
	dj = h
	dk = g
	dl = e
	dm = dX
	goto h
bJ:
	oY = Z
	oZ = oV
	o0 = aa
	o1 = ab
	goto bG
el:
	a0 = T
	a1 = p
	a2 = Q
	a3 = cV
	a4 = 0
	a5 = Z
	a6 = V
	a7 = d
	a8 = q
	a9 = b
	ba = o
	bb = c
	bc = cW
	bd = aa
	be = ab
	bf = f
	bg = n
	bh = k
	bi = l
	bj = j
	bk = i
	bl = h
	bm = g
	bn = e
	goto c
w:
	mK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < mK {
		goto bK
	}
	mL = mK + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = mL
	if mL != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bK:
	vB = m.G26
	if f == vB {
		goto bL
	}
	vC = m.G14
	if f == vC {
		goto bL
	}
	vD = m.G5
	if f != vD {
		goto em
	}
bL:
	vE = m.G26
	mN = base.B2i32(f == vE)
en:
	if mN == 0 {
		goto x
	}
	fd = 0
	bt = m.Env.PyDict_New(m)
	a = m.M
	if bt == fd {
		gL = fd
		gM = fd
		gN = fd
		goto ai
	}
	gJ = 0
	ar = m.Env.PySequence_List(m, f)
	a = m.M
	if ar == gJ {
		gL = gJ
		gM = gJ
		gN = gJ
		goto ai
	}
	mO = 0
	vF = m.Env.PyList_Sort(m, ar)
	a = m.M
	if mO <= vF {
		goto eo
	}
	gL = 0
	gM = ar
	gN = mO
ai:
	Fn5701(m, gL)
	a = m.M
	cZ = R
	c0 = p
	c1 = bt
	c2 = 0
	c3 = gM
	c4 = r
	c5 = fd
	c6 = S
	c7 = d
	c8 = q
	c9 = c
	da = 653
	db = s
	dc = t
	dd = f
	de = n
	df = k
	dg = l
	dh = j
	di = i
	dj = h
	dk = g
	dl = e
	dm = gN
	goto h
ec:
	mH = m.T0[fc].(func(*base.Module, int32) int32)(m, Q)
	a = m.M
	if mH != 0 {
		V = mH
		dW = aF
		goto ee
	}
	mI = m.Env.PyErr_Occurred(m)
	a = m.M
	if mI == 0 {
		goto w
	}
	vy = m.G15
	vz = *(*int32)(unsafe.Add(a, uint32(vy)))
	vA = Fn5742(m, mI, vz)
	a = m.M
	if vA != 0 {
		goto ep
	}
	mJ = 0
	b0 = R
	b1 = p
	b2 = Q
	b3 = mJ
	b4 = mJ
	b5 = r
	b6 = S
	b7 = d
	b8 = q
	b9 = b
	ca = o
	cb = c
	cc = 636
	cd = s
	ce = t
	cf = f
	cg = n
	ch = k
	ci = l
	cj = j
	ck = i
	cl = h
	cm = g
	cn = e
	goto f
bA:
	*(*int32)(unsafe.Add(a, uint32(ib))) = mG + 1
	ic = ib
	goto bB
ed:
	if mD <= aF {
		goto w
	}
	ia = *(*int32)(unsafe.Add(a, uint32(Q+16+aF<<2)))
	mF = *(*int32)(unsafe.Add(a, uint32(ia)))
	if 1073741823 < mF {
		ic = ia
		goto bB
	}
	mG = mF
	ib = ia
	goto bA
ep:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
em:
	mM = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= mM {
		mN = mM
		goto en
	}
	u = R
	v = p
	w = r
	x = S
	y = d
	z = q
	A = b
	B = o
	C = c
	D = 652
	E = s
	F = t
	G = f
	H = n
	I = k
	J = l
	K = j
	L = i
	N = h
	O = g
	P = e
	goto a
bM:
	gL = cP
	gM = nt
	gN = ar
	goto ai
x:
	vN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if vN == 0 {
		goto bN
	}
	vO = m.G1
	vP = *(*int32)(unsafe.Add(a, uint32(vO)+uint32(_consts[76])))
	vQ = m.Env.PyDict_SetItem(m, d, vP, e)
	a = m.M
	if 0 <= vQ {
		goto bN
	}
	u = R
	v = p
	w = r
	x = S
	y = d
	z = q
	A = b
	B = o
	C = c
	D = 655
	E = s
	F = t
	G = f
	H = n
	I = k
	J = l
	K = j
	L = i
	N = h
	O = g
	P = e
	goto a
eo:
	fe = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fe {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = fe + 1
	if fe == 1073741823 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = fe
	if fe != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aj:
	mP = 0
	vG = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	if vG < 1 {
		mX = mP
		goto bO
	}
	mQ = 0
	mR = mP
	id = mQ
	mS = mQ
eq:
	vH = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(vH+id)))
	mT = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < mT {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = mT + 1
er:
	Fn5701(m, mR)
	a = m.M
	dS = Fn5857(m, f, cP)
	a = m.M
	if dS != 0 {
		goto es
	}
	nt = 0
	goto bM
bO:
	mY = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < mY {
		goto bP
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = mZ
	if mZ != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bP:
	Fn5701(m, mX)
	a = m.M
	m0 = 0
	vK = m.G1
	vL = *(*int32)(unsafe.Add(a, uint32(vK)+uint32(_consts[77])))
	vM = m.Env.PyDict_SetItem(m, e, vL, bt)
	a = m.M
	if m0 <= vM {
		goto et
	}
	b0 = R
	b1 = p
	b2 = bt
	b3 = 0
	b4 = m0
	b5 = r
	b6 = S
	b7 = d
	b8 = q
	b9 = b
	ca = o
	cb = c
	cc = 653
	cd = s
	ce = t
	cf = f
	cg = n
	ch = k
	ci = l
	cj = j
	ck = i
	cl = h
	cm = g
	cn = e
	goto f
eu:
	mX = cP
	goto bO
es:
	vI = m.Env.PyDict_SetItem(m, bt, cP, dS)
	a = m.M
	if vI != 0 {
		nt = dS
		goto bM
	}
	mU = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < mU {
		goto bQ
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = mV
	if mV != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
bQ:
	mW = mS + 1
	vJ = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	if mW < vJ {
		mR = cP
		id = id + 4
		mS = mW
		goto eq
	}
	goto eu
et:
	m1 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < m1 {
		goto x
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = m2
	if m2 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	goto x
bN:
	vR = m.G1
	vS = *(*int32)(unsafe.Add(a, uint32(vR)+uint32(_consts[78])))
	vT = m.Env.PyDict_SetItem(m, d, vS, g)
	a = m.M
	if !(0 <= vT) {
		u = R
		v = p
		w = r
		x = S
		y = d
		z = q
		A = b
		B = o
		C = c
		D = 656
		E = s
		F = t
		G = f
		H = n
		I = k
		J = l
		K = j
		L = i
		N = h
		O = g
		P = e
		goto a
	}
	vU = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if vU == 0 {
		goto ev
	}
	vV = m.G1
	vW = *(*int32)(unsafe.Add(a, uint32(vV)+uint32(_consts[79])))
	vX = m.Env.PyDict_SetItem(m, d, vW, h)
	a = m.M
	if !(0 <= vX) {
		u = R
		v = p
		w = r
		x = S
		y = d
		z = q
		A = b
		B = o
		C = c
		D = 658
		E = s
		F = t
		G = f
		H = n
		I = k
		J = l
		K = j
		L = i
		N = h
		O = g
		P = e
		goto a
	}
ev:
	vY = m.G26
	if l7 == vY {
		goto bR
	}
	vZ = m.G14
	if l7 == vZ {
		goto bR
	}
	v0 = m.G5
	if l7 != v0 {
		goto ew
	}
bR:
	v1 = m.G26
	m4 = base.B2i32(l7 == v1)
ex:
	if m4 == 0 {
		goto bS
	}
	v2 = m.G1
	v3 = *(*int32)(unsafe.Add(a, uint32(v2)+uint32(_consts[80])))
	v4 = m.Env.PyDict_SetItem(m, d, v3, l7)
	a = m.M
	if 0 <= v4 {
		goto bS
	}
	u = R
	v = p
	w = r
	x = S
	y = d
	z = q
	A = b
	B = o
	C = c
	D = 660
	E = s
	F = t
	G = f
	H = n
	I = k
	J = l
	K = j
	L = i
	N = h
	O = g
	P = e
	goto a
ew:
	m3 = m.Env.PyObject_IsTrue(m, l7)
	a = m.M
	if 0 <= m3 {
		m4 = m3
		goto ex
	}
	u = R
	v = p
	w = r
	x = S
	y = d
	z = q
	A = b
	B = o
	C = c
	D = 659
	E = s
	F = t
	G = f
	H = n
	I = k
	J = l
	K = j
	L = i
	N = h
	O = g
	P = e
	goto a
bS:
	v5 = m.G26
	if l13 == v5 {
		goto bT
	}
	v6 = m.G14
	if l13 == v6 {
		goto bT
	}
	v7 = m.G5
	if l13 != v7 {
		goto ey
	}
bT:
	v8 = m.G26
	m6 = base.B2i32(l13 == v8)
ez:
	if m6 == 0 {
		goto bU
	}
	v9 = m.G1
	wa = *(*int32)(unsafe.Add(a, uint32(v9)+uint32(_consts[81])))
	wb = m.Env.PyDict_SetItem(m, d, wa, l13)
	a = m.M
	if 0 <= wb {
		goto bU
	}
	u = R
	v = p
	w = r
	x = S
	y = d
	z = q
	A = b
	B = o
	C = c
	D = 662
	E = s
	F = t
	G = f
	H = n
	I = k
	J = l
	K = j
	L = i
	N = h
	O = g
	P = e
	goto a
ey:
	m5 = m.Env.PyObject_IsTrue(m, l13)
	a = m.M
	if 0 <= m5 {
		m6 = m5
		goto ez
	}
	u = R
	v = p
	w = r
	x = S
	y = d
	z = q
	A = b
	B = o
	C = c
	D = 661
	E = s
	F = t
	G = f
	H = n
	I = k
	J = l
	K = j
	L = i
	N = h
	O = g
	P = e
	goto a
bU:
	wc = m.G1
	wd = *(*int32)(unsafe.Add(a, uint32(wc)+uint32(_consts[82])))
	aG = Fn5715(m, wd)
	a = m.M
	if aG == 0 {
		u = R
		v = p
		w = r
		x = S
		y = d
		z = q
		A = b
		B = o
		C = c
		D = 663
		E = s
		F = t
		G = f
		H = n
		I = k
		J = l
		K = j
		L = i
		N = h
		O = g
		P = e
		goto a
	}
	we = m.G1
	wf = *(*int32)(unsafe.Add(a, uint32(we)+uint32(_consts[83])))
	cQ = Fn5715(m, wf)
	a = m.M
	if cQ == 0 {
		co = R
		cp = p
		cq = aG
		cr = r
		cs = S
		ct = d
		cu = q
		cv = b
		cw = o
		cx = c
		cy = 663
		cz = s
		cA = t
		cB = f
		cC = n
		cD = k
		cE = l
		cF = j
		cG = i
		cH = h
		cI = g
		cJ = e
		goto e
	}
	dT = m.Env.PyDict_Copy(m, d)
	a = m.M
	if dT == 0 {
		qx = R
		qy = p
		qz = aG
		qA = r
		qB = cQ
		qC = S
		qD = q
		qE = 663
		qF = s
		qG = t
		goto bs
	}
	wg = m.G1
	wh = *(*int32)(unsafe.Add(a, uint32(wg)+uint32(_consts[84])))
	dU = Fn5754(m, cQ, wh, dT)
	a = m.M
	if dU == 0 {
		rl = p
		rm = cQ
		rn = aG
		ro = r
		rp = S
		rq = q
		rr = 663
		rs = s
		rt = t
		ru = 0
		rv = dT
		rw = R
		goto bk
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < m7 {
		goto bV
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = m8
	if m8 != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
bV:
	m9 = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < m9 {
		goto bW
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = na
	if na != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
bW:
	wi = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	wj = m.G32
	if wi == wj {
		goto eA
	}
	nf = -2147483647
	dV = aG
	gK = 0
	ng = hZ
eB:
	nh = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = nh
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = nh
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dU
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = gK
	wk = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(wk)+uint32(_consts[85])))
	if cR == 0 {
		nq = dU
		nr = dV
		ns = gK
		goto eC
	}
	ni = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < ni {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = ni + 1
eD:
	nj = m.Env.PyObject_Vectorcall(m, dV, ng, nf, cR)
	a = m.M
	Fn5701(m, gK)
	a = m.M
	nk = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < nk {
		goto bX
	}
	nl = nk + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = nl
	if nl != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
bX:
	nm = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < nm {
		goto bY
	}
	nn = nm + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = nn
	if nn != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
bY:
	no = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < no {
		goto bZ
	}
	np = no + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = np
	if np != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
bZ:
	if nj != 0 {
		goto eE
	}
	ih = 0
	nq = ih
	nr = ih
	ns = ih
eC:
	p4 = R
	p5 = p
	p6 = nq
	p7 = nr
	p8 = r
	p9 = S
	qa = q
	qb = 663
	qc = s
	qd = t
	qe = ns
	goto bu
eA:
	ie = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	ig = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	nb = *(*int32)(unsafe.Add(a, uint32(ig)))
	if 1073741823 < nb {
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(ig))) = nb + 1
eF:
	nc = *(*int32)(unsafe.Add(a, uint32(ie)))
	if 1073741823 < nc {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(ie))) = nc + 1
eG:
	nd = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < nd {
		goto b0
	}
	ne = nd + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ne
	if ne != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
b0:
	nf = 2
	dV = ie
	gK = ig
	ng = b + 144
	goto eB
eE:
	gc = R
	gd = p
	ge = r
	gf = S
	gg = d
	gh = q
	sG = b
	sH = nj
	gi = c
	gj = s
	gk = t
	gl = f
	gm = n
	gn = k
	gp = l
	gq = j
	gr = i
	gs = h
	gt = g
	gu = e
	goto cA
eH:
	Fn5701(m, R)
	a = m.M
	wp = m.G5
	if T == wp {
		R = T
		aF = dW
		S = V
		goto p
	}
	wq = m.G1
	wr = *(*int32)(unsafe.Add(a, uint32(wq)+uint32(_consts[86])))
	bv = Fn5715(m, wr)
	a = m.M
	if bv != 0 {
		goto eI
	}
	b0 = T
	b1 = p
	b2 = Q
	b3 = 0
	b4 = nC
	b5 = r
	b6 = V
	b7 = d
	b8 = q
	b9 = b
	ca = o
	cb = c
	cc = 639
	cd = s
	ce = t
	cf = f
	cg = n
	ch = k
	ci = l
	cj = j
	ck = i
	cl = h
	cm = g
	cn = e
	goto f
ef:
	wn = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	wo = m.G32
	if wn == wo {
		goto eJ
	}
	ff = bu
	ik = 0
	ny = -2147483647
	nz = hY
eK:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ik
	T = Fn5718(m, ff, nz, ny)
	a = m.M
	Fn5701(m, ik)
	a = m.M
	nA = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < nA {
		goto b1
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(ff))) = nB
	if nB != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, ff)
	a = m.M
b1:
	nC = 0
	if T != 0 {
		goto eH
	}
	nD = nC
	goto eg
eJ:
	ii = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	ij = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	nu = *(*int32)(unsafe.Add(a, uint32(ij)))
	if 1073741823 < nu {
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(ij))) = nu + 1
eL:
	nv = *(*int32)(unsafe.Add(a, uint32(ii)))
	if 1073741823 < nv {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(ii))) = nv + 1
eM:
	nw = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < nw {
		goto b2
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = nx
	if nx != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
b2:
	ff = ii
	ik = ij
	ny = 2
	nz = b + 144
	goto eK
eI:
	ws = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	wt = m.G32
	if ws == wt {
		goto eN
	}
	nI = -2147483648
	nJ = hZ
	cS = bv
	fg = 0
eO:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = l12
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = fg
	wu = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(wu)+uint32(_consts[87])))
	if cT == 0 {
		goto eP
	}
	nK = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < nK {
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = nK + 1
eQ:
	W = m.Env.PyObject_Vectorcall(m, cS, nJ, nI, cT)
	a = m.M
	Fn5701(m, fg)
	a = m.M
	nL = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < nL {
		goto b3
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = nM
	if nM != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
b3:
	nN = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < nN {
		goto b4
	}
	nO = nN + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = nO
	if nO != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
b4:
	in = 639
	if W == 0 {
		oY = r
		oZ = in
		o0 = s
		o1 = t
		goto bG
	}
	nP = *(*int32)(unsafe.Add(a, uint32(W)+4))
	wv = m.G13
	if nP == wv {
		goto eR
	}
	ww = m.G11
	if nP != ww {
		goto eS
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if nQ != 3 {
		fh = nQ
		goto b5
	}
	nR = *(*int32)(unsafe.Add(a, uint32(W)+12))
	gO = *(*int32)(unsafe.Add(a, uint32(nR)))
	nS = *(*int32)(unsafe.Add(a, uint32(gO)))
	if 1073741823 < nS {
		io = nR
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(gO))) = nS + 1
	wx = *(*int32)(unsafe.Add(a, uint32(W)+12))
	io = wx
eT:
	gP = *(*int32)(unsafe.Add(a, uint32(io)+4))
	nT = *(*int32)(unsafe.Add(a, uint32(gP)))
	if 1073741823 < nT {
		nU = io
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(gP))) = nT + 1
	wy = *(*int32)(unsafe.Add(a, uint32(W)+12))
	nU = wy
eU:
	ip = *(*int32)(unsafe.Add(a, uint32(nU)+8))
	nV = *(*int32)(unsafe.Add(a, uint32(ip)))
	if nV <= 1073741823 {
		n3 = nV
		ir = ip
		n4 = gP
		n5 = gO
		goto b6
	}
	fi = ip
	fj = gP
	fk = gO
b7:
	n6 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < n6 {
		Z = fi
		aa = fj
		ab = fk
		goto y
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = n7
	if n7 == 0 {
		oe = W
		of = fi
		og = fj
		oh = fk
		goto b8
	}
	Z = fi
	aa = fj
	ab = fk
y:
	Fn5701(m, t)
	a = m.M
	Fn5701(m, s)
	a = m.M
	Fn5701(m, r)
	a = m.M
	wM = m.G26
	if ab == wM {
		goto b9
	}
	wN = m.G14
	if ab == wN {
		goto b9
	}
	wO = m.G5
	if ab != wO {
		goto eV
	}
b9:
	wP = m.G26
	ol = base.B2i32(ab == wP)
eW:
	if ol == 0 {
		goto z
	}
	wQ = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(wQ)+uint32(_consts[75])))
	wR = *(*int32)(unsafe.Add(a, uint32(T)+4))
	on = *(*int32)(unsafe.Add(a, uint32(wR)+72))
	if on == 0 {
		goto eX
	}
	wS = m.T0[on].(func(*base.Module, int32, int32) int32)(m, T, om)
	a = m.M
	bw = wS
eY:
	oo = 647
	if bw == 0 {
		oV = oo
		goto bJ
	}
	dZ = m.Env.PyDict_New(m)
	a = m.M
	if dZ == 0 {
		cV = bw
		cW = oo
		goto d
	}
	wU = m.Env.PyDict_SetDefaultRef(m, h, bw, dZ, b+144)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aO != 0 {
		goto eZ
	}
	op = 0
	bC = T
	bD = p
	bE = Q
	bF = bw
	bG = op
	bH = Z
	bI = op
	bJ = V
	bK = d
	bL = q
	bM = c
	bN = 647
	bO = aa
	bP = ab
	bQ = f
	bR = n
	bS = k
	bT = l
	bU = j
	bV = i
	bW = h
	bX = g
	bY = e
	bZ = dZ
	goto g
eN:
	il = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	im = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	nE = *(*int32)(unsafe.Add(a, uint32(im)))
	if 1073741823 < nE {
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(im))) = nE + 1
e0:
	nF = *(*int32)(unsafe.Add(a, uint32(il)))
	if 1073741823 < nF {
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(il))) = nF + 1
e1:
	nG = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < nG {
		goto ca
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = nH
	if nH != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
ca:
	nI = 1
	nJ = b + 144
	cS = il
	fg = im
	goto eO
d:
	goto el
eP:
	cU = 0
	ok = 639
	if fg == cU {
		bC = T
		bD = p
		bE = Q
		bF = cU
		bG = cU
		bH = r
		bI = cU
		bJ = V
		bK = d
		bL = q
		bM = c
		bN = ok
		bO = s
		bP = t
		bQ = f
		bR = n
		bS = k
		bT = l
		bU = j
		bV = i
		bW = h
		bX = g
		bY = e
		bZ = cS
		goto g
	}
	g6 = p
	g7 = Q
	g8 = cU
	g9 = r
	ha = V
	hb = q
	hc = ok
	hd = s
	he = t
	hf = f
	hg = n
	hh = k
	hi = l
	hj = j
	hk = i
	hl = h
	hm = g
	hn = e
	ho = c
	hp = d
	hq = cU
	hr = cS
	ea = fg
	hs = cU
	ht = T
	goto r
b8:
	m.Env.X_Py_Dealloc(m, oe)
	a = m.M
	Z = of
	aa = og
	ab = oh
	goto y
e2:
	n8 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < n8 {
		goto cb
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = n9
	if n9 != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
cb:
	wG = m.G1
	wH = *(*int32)(unsafe.Add(a, uint32(au)+4))
	gS = *(*int32)(unsafe.Add(a, uint32(wH)+112))
	dX = m.T0[gS].(func(*base.Module, int32) int32)(m, au)
	a = m.M
	if dX != 0 {
		goto e3
	}
	oa = 0
	iu = wG + 29282
	iv = oa
	iw = oa
	goto ah
cc:
	a0 = T
	a1 = p
	a2 = Q
	a3 = 0
	a4 = W
	a5 = r
	a6 = V
	a7 = d
	a8 = q
	a9 = b
	ba = o
	bb = c
	bc = in
	bd = s
	be = t
	bf = f
	bg = n
	bh = k
	bi = l
	bj = j
	bk = i
	bl = h
	bm = g
	bn = e
	goto c
eS:
	au = m.Env.PyObject_GetIter(m, W)
	a = m.M
	if au != 0 {
		goto e2
	}
	goto cc
b6:
	*(*int32)(unsafe.Add(a, uint32(ir))) = n3 + 1
	fi = ir
	fj = n4
	fk = n5
	goto b7
e4:
	gQ = *(*int32)(unsafe.Add(a, uint32(W)+16))
	n0 = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if 1073741823 < n0 {
		goto e5
	}
	*(*int32)(unsafe.Add(a, uint32(gQ))) = n0 + 1
e5:
	gR = *(*int32)(unsafe.Add(a, uint32(W)+20))
	n1 = *(*int32)(unsafe.Add(a, uint32(gR)))
	if 1073741823 < n1 {
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(gR))) = n1 + 1
e6:
	iq = *(*int32)(unsafe.Add(a, uint32(W)+24))
	n2 = *(*int32)(unsafe.Add(a, uint32(iq)))
	if 1073741824 <= n2 {
		fi = iq
		fj = gR
		fk = gQ
		goto b7
	}
	n3 = n2
	ir = iq
	n4 = gR
	n5 = gQ
	goto b6
b5:
	if fh < 4 {
		goto e7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 3
	wz = m.G1
	wA = m.G34
	wB = *(*int32)(unsafe.Add(a, uint32(wA)))
	wC = m.Env.PyErr_Format(m, wB, wz+107006, b+48)
	a = m.M
	goto cc
eR:
	nW = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if nW == 3 {
		goto e4
	}
	fh = nW
	goto b5
e7:
	nX = 0
	if fh < nX {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fh
	nY = m.G1
	if fh == 1 {
		goto e8
	}
	nZ = 29282
e9:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = nY + nZ
	wD = m.G34
	wE = *(*int32)(unsafe.Add(a, uint32(wD)))
	wF = m.Env.PyErr_Format(m, wE, nY+55781, b+64)
	a = m.M
	goto bH
e8:
	nZ = 107542
	goto e9
e3:
	wI = m.G1
	dY = m.T0[gS].(func(*base.Module, int32) int32)(m, au)
	a = m.M
	if dY == 0 {
		iu = wI + 107542
		iv = 1
		iw = 0
		goto ah
	}
	wJ = m.G1
	fl = m.T0[gS].(func(*base.Module, int32) int32)(m, au)
	a = m.M
	if fl == 0 {
		iu = wJ + 29282
		iv = 2
		iw = dY
		goto ah
	}
	ob = 0
	wK = m.T0[gS].(func(*base.Module, int32) int32)(m, au)
	a = m.M
	wL = Fn5819(m, wK, 3)
	a = m.M
	if !(ob <= wL) {
		g6 = p
		g7 = Q
		g8 = au
		g9 = r
		ha = V
		hb = q
		hc = 639
		hd = s
		he = t
		hf = f
		hg = n
		hh = k
		hi = l
		hj = j
		hk = i
		hl = h
		hm = g
		hn = e
		ho = c
		hp = d
		hq = ob
		hr = dX
		ea = fl
		hs = dY
		ht = T
		goto r
	}
	oc = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < oc {
		Z = fl
		aa = dY
		ab = dX
		goto y
	}
	od = oc + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = od
	if od != 0 {
		Z = fl
		aa = dY
		ab = dX
		goto y
	}
	oe = au
	of = fl
	og = dY
	oh = dX
	goto b8
eV:
	oi = 0
	oj = m.Env.PyObject_IsTrue(m, ab)
	a = m.M
	if oi <= oj {
		ol = oj
		goto eW
	}
	cV = oi
	cW = 646
	goto d
z:
	wX = m.G26
	if aa == wX {
		goto cd
	}
	wY = m.G14
	if aa == wY {
		goto cd
	}
	wZ = m.G5
	if aa != wZ {
		goto fa
	}
cd:
	w0 = m.G26
	oD = base.B2i32(aa == w0)
fb:
	if oD == 0 {
		goto A
	}
	d0 = m.Env.PyDict_New(m)
	a = m.M
	if d0 != 0 {
		goto fc
	}
	oV = 649
	goto bJ
eX:
	wT = m.Env.PyObject_GetAttr(m, T, om)
	a = m.M
	bw = wT
	goto eY
eZ:
	oq = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < oq {
		goto ce
	}
	or = oq + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = or
	if or != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
ce:
	os = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < os {
		goto cf
	}
	ot = os + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = ot
	if ot != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
cf:
	ou = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ou {
		goto fd
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = ou + 1
fd:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ab
	wV = m.G1
	wW = *(*int32)(unsafe.Add(a, uint32(wV)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aO
	gT = m.Env.PyObject_VectorcallMethod(m, wW, b+144, int32(-2147483646), int32(0))
	a = m.M
	ov = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ov {
		goto ak
	}
	is = ov + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = is
	if is != 0 {
		ox = is
		goto fe
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	ow = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ow {
		goto ak
	}
	ox = ow
fe:
	oy = ox + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = oy
	if oy != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ak:
	if gT == 0 {
		cV = 0
		cW = 647
		goto d
	}
	oz = *(*int32)(unsafe.Add(a, uint32(gT)))
	if 1073741823 < oz {
		goto z
	}
	oA = oz + -1
	*(*int32)(unsafe.Add(a, uint32(gT))) = oA
	if oA != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, gT)
	a = m.M
	goto z
fa:
	oB = 0
	oC = m.Env.PyObject_IsTrue(m, aa)
	a = m.M
	if oB <= oC {
		oD = oC
		goto fb
	}
	cV = oB
	cW = 648
	goto d
A:
	w6 = m.G26
	if Z == w6 {
		goto cg
	}
	w7 = m.G14
	if Z == w7 {
		goto cg
	}
	w8 = m.G5
	if Z != w8 {
		goto ff
	}
cg:
	w9 = m.G26
	oQ = base.B2i32(Z == w9)
fg:
	if oQ == 0 {
		R = T
		r = Z
		aF = dW
		S = V
		s = aa
		t = ab
		goto p
	}
	oR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < oR {
		goto fh
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = oR + 1
fh:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = f
	oS = 0
	xa = m.G1
	xb = *(*int32)(unsafe.Add(a, uint32(xa)+uint32(_consts[88])))
	gV = m.Env.PyObject_VectorcallMethod(m, xb, b+144, int32(-2147483646), oS)
	a = m.M
	Fn5701(m, f)
	a = m.M
	if gV != 0 {
		goto fi
	}
	cV = oS
	cW = 651
	goto d
fc:
	w1 = m.G1
	w2 = *(*int32)(unsafe.Add(a, uint32(w1)+uint32(_consts[74])))
	w3 = m.Env.PyDict_SetDefaultRef(m, e, w2, d0, b+144)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aP == 0 {
		oE = 0
		r5 = p
		r6 = Q
		r7 = oE
		r8 = Z
		r9 = V
		sa = q
		sb = 649
		sc = aa
		sd = ab
		se = f
		sf = n
		sg = k
		sh = l
		si = j
		sj = i
		sk = h
		sl = g
		sm = e
		sn = c
		so = d
		sp = oE
		sq = d0
		sr = T
		goto as
	}
	oF = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < oF {
		goto ch
	}
	oG = oF + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = oG
	if oG != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
ch:
	oH = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < oH {
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = oH + 1
fj:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aa
	w4 = m.G1
	w5 = *(*int32)(unsafe.Add(a, uint32(w4)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aP
	gU = m.Env.PyObject_VectorcallMethod(m, w5, b+144, int32(-2147483646), int32(0))
	a = m.M
	oI = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < oI {
		goto al
	}
	it = oI + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = it
	if it != 0 {
		oK = it
		goto fk
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	oJ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < oJ {
		goto al
	}
	oK = oJ
fk:
	oL = oK + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = oL
	if oL != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
al:
	if gU == 0 {
		cV = 0
		cW = 649
		goto d
	}
	oM = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < oM {
		goto A
	}
	oN = oM + -1
	*(*int32)(unsafe.Add(a, uint32(gU))) = oN
	if oN != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, gU)
	a = m.M
	goto A
ff:
	oO = 0
	oP = m.Env.PyObject_IsTrue(m, Z)
	a = m.M
	if oO <= oP {
		oQ = oP
		goto fg
	}
	cV = oO
	cW = 650
	goto d
fi:
	oT = *(*int32)(unsafe.Add(a, uint32(gV)))
	if 1073741823 < oT {
		R = T
		r = Z
		aF = dW
		S = V
		s = aa
		t = ab
		goto p
	}
	oU = oT + -1
	*(*int32)(unsafe.Add(a, uint32(gV))) = oU
	if oU != 0 {
		R = T
		r = Z
		aF = dW
		S = V
		s = aa
		t = ab
		goto p
	}
	m.Env.X_Py_Dealloc(m, gV)
	a = m.M
	R = T
	r = Z
	aF = dW
	S = V
	s = aa
	t = ab
	goto p
fl:
	Fn5701(m, p)
	a = m.M
	xl = m.G5
	if X == xl {
		aE = d1
		p = X
		q = am
		goto n
	}
	xm = m.G1
	xn = *(*int32)(unsafe.Add(a, uint32(xm)+uint32(_consts[86])))
	by = Fn5715(m, xn)
	a = m.M
	if by != 0 {
		goto fm
	}
	co = 0
	cp = X
	cq = U
	cr = ag
	cs = pi
	ct = d
	cu = am
	cv = b
	cw = o
	cx = c
	cy = 623
	cz = ah
	cA = ai
	cB = f
	cC = n
	cD = k
	cE = l
	cF = j
	cG = i
	cH = h
	cI = g
	cJ = e
	goto e
dh:
	xj = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	xk = m.G32
	if xj == xk {
		goto fn
	}
	fm = bx
	pe = hY
	iz = 0
	pf = -2147483647
fo:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = iz
	X = Fn5718(m, fm, pe, pf)
	a = m.M
	Fn5701(m, iz)
	a = m.M
	pg = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < pg {
		goto ci
	}
	ph = pg + -1
	*(*int32)(unsafe.Add(a, uint32(fm))) = ph
	if ph != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, fm)
	a = m.M
ci:
	pi = 0
	if X != 0 {
		goto fl
	}
	pj = pi
	goto di
fn:
	ix = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	iy = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	pa = *(*int32)(unsafe.Add(a, uint32(iy)))
	if 1073741823 < pa {
		goto fp
	}
	*(*int32)(unsafe.Add(a, uint32(iy))) = pa + 1
fp:
	pb = *(*int32)(unsafe.Add(a, uint32(ix)))
	if 1073741823 < pb {
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(ix))) = pb + 1
fq:
	pc = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < pc {
		goto cj
	}
	pd = pc + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = pd
	if pd != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
cj:
	fm = ix
	pe = b + 144
	iz = iy
	pf = 2
	goto fo
fm:
	xo = *(*int32)(unsafe.Add(a, uint32(by)+4))
	xp = m.G32
	if xo == xp {
		goto fr
	}
	po = hZ
	gW = 0
	pp = -2147483648
	d2 = by
fs:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = l12
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = gW
	xq = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(xq)+uint32(_consts[87])))
	if cX == 0 {
		pw = gW
		px = d2
		goto ft
	}
	pq = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < pq {
		goto fu
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = pq + 1
fu:
	ac = m.Env.PyObject_Vectorcall(m, d2, po, pp, cX)
	a = m.M
	Fn5701(m, gW)
	a = m.M
	pr = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < pr {
		goto ck
	}
	ps = pr + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = ps
	if ps != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
ck:
	pt = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < pt {
		goto cl
	}
	pu = pt + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = pu
	if pu != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
cl:
	if ac != 0 {
		goto fv
	}
	pv = 0
	pw = pv
	px = pv
ft:
	py = 0
	p4 = py
	p5 = X
	p6 = pw
	p7 = U
	p8 = ag
	p9 = py
	qa = am
	qb = 623
	qc = ah
	qd = ai
	qe = px
	goto bu
fr:
	iA = *(*int32)(unsafe.Add(a, uint32(by)+8))
	iB = *(*int32)(unsafe.Add(a, uint32(by)+12))
	pk = *(*int32)(unsafe.Add(a, uint32(iB)))
	if 1073741823 < pk {
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(iB))) = pk + 1
fw:
	pl = *(*int32)(unsafe.Add(a, uint32(iA)))
	if 1073741823 < pl {
		goto fx
	}
	*(*int32)(unsafe.Add(a, uint32(iA))) = pl + 1
fx:
	pm = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < pm {
		goto cm
	}
	pn = pm + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = pn
	if pn != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
cm:
	po = b + 144
	gW = iB
	pp = 1
	d2 = iA
	goto fs
fv:
	pz = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	xr = m.G13
	if pz == xr {
		goto fy
	}
	xs = m.G11
	if pz != xs {
		goto fz
	}
	pA = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if pA != 3 {
		fn = pA
		goto cn
	}
	pB = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	gX = *(*int32)(unsafe.Add(a, uint32(pB)))
	pC = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741823 < pC {
		iC = pB
		goto fA
	}
	*(*int32)(unsafe.Add(a, uint32(gX))) = pC + 1
	xt = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	iC = xt
fA:
	gY = *(*int32)(unsafe.Add(a, uint32(iC)+4))
	pD = *(*int32)(unsafe.Add(a, uint32(gY)))
	if 1073741823 < pD {
		pE = iC
		goto fB
	}
	*(*int32)(unsafe.Add(a, uint32(gY))) = pD + 1
	xu = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	pE = xu
fB:
	iD = *(*int32)(unsafe.Add(a, uint32(pE)+8))
	pF = *(*int32)(unsafe.Add(a, uint32(iD)))
	if pF <= 1073741823 {
		pN = pF
		pO = gX
		pP = gY
		iG = iD
		goto co
	}
	fo = gX
	fp = gY
	fq = iD
cp:
	pQ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < pQ {
		ad = fo
		ae = fp
		af = fq
		goto B
	}
	pR = pQ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = pR
	if pR == 0 {
		pY = ac
		pZ = fo
		p0 = fp
		p1 = fq
		goto cq
	}
	ad = fo
	ae = fp
	af = fq
B:
	Fn5701(m, ai)
	a = m.M
	Fn5701(m, ah)
	a = m.M
	Fn5701(m, ag)
	a = m.M
	xI = m.G26
	if ad == xI {
		goto cr
	}
	xJ = m.G14
	if ad == xJ {
		goto cr
	}
	xK = m.G5
	if ad != xK {
		goto fC
	}
cr:
	xL = m.G26
	qg = base.B2i32(ad == xL)
	goto bt
cq:
	m.Env.X_Py_Dealloc(m, pY)
	a = m.M
	ad = pZ
	ae = p0
	af = p1
	goto B
fD:
	pS = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < pS {
		goto cs
	}
	pT = pS + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = pT
	if pT != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
cs:
	xC = m.G1
	pU = 0
	xD = *(*int32)(unsafe.Add(a, uint32(av)+4))
	g1 = *(*int32)(unsafe.Add(a, uint32(xD)+112))
	d3 = m.T0[g1].(func(*base.Module, int32) int32)(m, av)
	a = m.M
	if d3 != 0 {
		goto fE
	}
	iJ = xC + 29282
	iK = pU
	iL = 0
	goto af
ct:
	iN = 0
	iO = 623
	goto ae
fz:
	av = m.Env.PyObject_GetIter(m, ac)
	a = m.M
	if av != 0 {
		goto fD
	}
	goto ct
co:
	*(*int32)(unsafe.Add(a, uint32(iG))) = pN + 1
	fo = pO
	fp = pP
	fq = iG
	goto cp
fF:
	gZ = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	pK = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if 1073741823 < pK {
		goto fG
	}
	*(*int32)(unsafe.Add(a, uint32(gZ))) = pK + 1
fG:
	g0 = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	pL = *(*int32)(unsafe.Add(a, uint32(g0)))
	if 1073741823 < pL {
		goto fH
	}
	*(*int32)(unsafe.Add(a, uint32(g0))) = pL + 1
fH:
	iF = *(*int32)(unsafe.Add(a, uint32(ac)+24))
	pM = *(*int32)(unsafe.Add(a, uint32(iF)))
	if 1073741824 <= pM {
		fo = gZ
		fp = g0
		fq = iF
		goto cp
	}
	pN = pM
	pO = gZ
	pP = g0
	iG = iF
	goto co
cn:
	if fn < 4 {
		goto fI
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	xv = m.G1
	xw = m.G34
	xx = *(*int32)(unsafe.Add(a, uint32(xw)))
	xy = m.Env.PyErr_Format(m, xx, xv+107006, b)
	a = m.M
	goto ct
fy:
	pG = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if pG == 3 {
		goto fF
	}
	fn = pG
	goto cn
fI:
	iE = 0
	pH = 623
	if fn < iE {
		iN = iE
		iO = pH
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fn
	pI = m.G1
	if fn == 1 {
		goto fJ
	}
	pJ = 29282
fK:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = pI + pJ
	xz = m.G34
	xA = *(*int32)(unsafe.Add(a, uint32(xz)))
	xB = m.Env.PyErr_Format(m, xA, pI+55781, b+16)
	a = m.M
	iN = iE
	iO = pH
	goto ae
fJ:
	pJ = 107542
	goto fK
fE:
	xE = m.G1
	d4 = m.T0[g1].(func(*base.Module, int32) int32)(m, av)
	a = m.M
	if d4 == 0 {
		iJ = xE + 107542
		iK = pU
		iL = 1
		goto af
	}
	xF = m.G1
	fr = m.T0[g1].(func(*base.Module, int32) int32)(m, av)
	a = m.M
	if fr == 0 {
		iJ = xF + 29282
		iK = d4
		iL = 2
		goto af
	}
	pV = 0
	xG = m.T0[g1].(func(*base.Module, int32) int32)(m, av)
	a = m.M
	xH = Fn5819(m, xG, 3)
	a = m.M
	if !(pV <= xH) {
		q0 = 0
		q1 = av
		q2 = fr
		q3 = ag
		q4 = d4
		q5 = pV
		q6 = 623
		q7 = ah
		q8 = ai
		q9 = d3
		goto bo
	}
	pW = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < pW {
		ad = d3
		ae = d4
		af = fr
		goto B
	}
	pX = pW + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = pX
	if pX != 0 {
		ad = d3
		ae = d4
		af = fr
		goto B
	}
	pY = av
	pZ = d3
	p0 = d4
	p1 = fr
	goto cq
fC:
	p2 = 0
	p3 = m.Env.PyObject_IsTrue(m, ad)
	a = m.M
	if p2 <= p3 {
		qg = p3
		goto bt
	}
	d7 = p2
	d8 = 630
	goto i
v:
	xT = m.G26
	if ae == xT {
		goto cu
	}
	xU = m.G14
	if ae == xU {
		goto cu
	}
	xV = m.G5
	if ae != xV {
		goto fL
	}
cu:
	xW = m.G26
	qI = base.B2i32(ae == xW)
	goto bq
dX:
	xP = m.Env.PyObject_GetAttr(m, X, qh)
	a = m.M
	bz = xP
	goto dY
dZ:
	xQ = m.Env.PyDict_SetDefaultRef(m, g, bz, d5, b+144)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aQ == 0 {
		g2 = 0
		q0 = g2
		q1 = g2
		q2 = g2
		q3 = af
		q4 = bz
		q5 = g2
		q6 = 631
		q7 = ae
		q8 = ad
		q9 = d5
		goto bo
	}
	qk = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < qk {
		goto cv
	}
	ql = qk + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = ql
	if ql != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
cv:
	qm = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < qm {
		goto cw
	}
	qn = qm + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = qn
	if qn != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
cw:
	qo = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < qo {
		goto fM
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = qo + 1
fM:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ad
	xR = m.G1
	xS = *(*int32)(unsafe.Add(a, uint32(xR)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aQ
	g3 = m.Env.PyObject_VectorcallMethod(m, xS, b+144, int32(-2147483646), int32(0))
	a = m.M
	qp = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < qp {
		goto am
	}
	iH = qp + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = iH
	if iH != 0 {
		qr = iH
		goto fN
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	qq = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < qq {
		goto am
	}
	qr = qq
fN:
	qs = qr + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = qs
	if qs != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
am:
	if g3 == 0 {
		goto bp
	}
	qt = *(*int32)(unsafe.Add(a, uint32(g3)))
	if 1073741823 < qt {
		goto v
	}
	qu = qt + -1
	*(*int32)(unsafe.Add(a, uint32(g3))) = qu
	if qu != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g3)
	a = m.M
	goto v
fL:
	qv = 0
	qw = m.Env.PyObject_IsTrue(m, ae)
	a = m.M
	if qv <= qw {
		qI = qw
		goto bq
	}
	d7 = qv
	d8 = 632
	goto i
br:
	goto dV
u:
	x2 = m.G26
	if af == x2 {
		goto cx
	}
	x3 = m.G14
	if af == x3 {
		goto cx
	}
	x4 = m.G5
	if af != x4 {
		goto fO
	}
cx:
	x5 = m.G26
	qV = base.B2i32(af == x5)
fP:
	if qV == 0 {
		aE = d1
		p = X
		ag = af
		q = am
		ah = ae
		ai = ad
		goto n
	}
	qW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < qW {
		goto fQ
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = qW + 1
fQ:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = f
	qX = 0
	x6 = m.G1
	x7 = *(*int32)(unsafe.Add(a, uint32(x6)+uint32(_consts[88])))
	g5 = m.Env.PyObject_VectorcallMethod(m, x7, b+144, int32(-2147483646), qX)
	a = m.M
	Fn5701(m, f)
	a = m.M
	if g5 != 0 {
		goto fR
	}
	d7 = qX
	d8 = 635
	goto i
dW:
	qK = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < qK {
		goto cy
	}
	qL = qK + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = qL
	if qL != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
cy:
	qM = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < qM {
		goto fS
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = qM + 1
fS:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ae
	x0 = m.G1
	x1 = *(*int32)(unsafe.Add(a, uint32(x0)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aR
	g4 = m.Env.PyObject_VectorcallMethod(m, x1, b+144, int32(-2147483646), int32(0))
	a = m.M
	qN = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < qN {
		goto an
	}
	iI = qN + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = iI
	if iI != 0 {
		qP = iI
		goto fT
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	qO = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < qO {
		goto an
	}
	qP = qO
fT:
	qQ = qP + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = qQ
	if qQ != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
an:
	if g4 == 0 {
		goto br
	}
	qR = *(*int32)(unsafe.Add(a, uint32(g4)))
	if 1073741823 < qR {
		goto u
	}
	qS = qR + -1
	*(*int32)(unsafe.Add(a, uint32(g4))) = qS
	if qS != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g4)
	a = m.M
	goto u
fO:
	qT = 0
	qU = m.Env.PyObject_IsTrue(m, af)
	a = m.M
	if qT <= qU {
		qV = qU
		goto fP
	}
	d7 = qT
	d8 = 634
	goto i
fR:
	qY = *(*int32)(unsafe.Add(a, uint32(g5)))
	if 1073741823 < qY {
		aE = d1
		p = X
		ag = af
		q = am
		ah = ae
		ai = ad
		goto n
	}
	qZ = qY + -1
	*(*int32)(unsafe.Add(a, uint32(g5))) = qZ
	if qZ != 0 {
		aE = d1
		p = X
		ag = af
		q = am
		ah = ae
		ai = ad
		goto n
	}
	m.Env.X_Py_Dealloc(m, g5)
	a = m.M
	aE = d1
	p = X
	ag = af
	q = am
	ah = ae
	ai = ad
	goto n
c6:
	rC = 107542
	goto c7
}
