//go:build !arm64 && !amd64

package p49

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p48"
	"unsafe"
)

func Fn1656(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var oi, b, ff, oj, gF, fg, fh, gG, fi, gH, fj, gI, fk, gJ, ok, ol int32
	var gK, om, gL, on, gM, c8, gN, c9, gO, da, oo, fl, op, fm, db, gP int32
	var gQ, dc, gR, fn, fo, fp, gS, fq, gT, oq, gU, or, gV, fr, dd, gW int32
	var aX, os, gX, gY, ot, ou, ov, k, T, gZ, l, g0, ow, g1, ox, fs int32
	var oy, aY, g2, g3, oz, oA, oB, oC, oD, g4, K, oE, oF, ft, fu, g5 int32
	var g6, g7, g8, an, aZ, g9, ha, hb, de, hc, hd, he, hf, oG, oH, hg int32
	var oI, hh, oJ, d, hi, oK, hj, oL, hk, oM, oN, ao, oO, oP, e, hl int32
	var hm, hn, ho, hp, U, oQ, oR, oS, oT, hq, hr, hs, ht, hu, ap, hv int32
	var hw, hx, A, oU, hy, oV, hz, oW, oX, B, oY, fv, hA, oZ, a0, fw int32
	var hB, fx, hC, hD, hE, hF, a1, hG, fy, fz, fA, o0, o1, fB, hH, o2 int32
	var o3, o4, o5, fC, hI, L, o6, o7, a2, hJ, df, a3, hK, hL, hM, hN int32
	var o8, hO, o9, fD, pa, a4, hP, hQ, pb, pc, pd, hR, N, pe, hS, pf int32
	var hT, pg, ph, G, hU, hV, hW, aq, hX, hY, pi, hZ, pj, h0, pk, pl int32
	var ar, C, pm, pn, fE, fF, h1, h2, h3, h4, h5, as, h6, a5, po, pp int32
	var dg, h7, h8, h9, ia, ib, ic, id, ie, ig, ih, pq, fG, pr, a6, ii int32
	var ij, ps, pt, pu, ik, O, pv, il, pw, im, px, py, E, V, in, io int32
	var pz, ip, pA, iq, pB, pC, ae, ir, fH, a7, af, pD, pE, fI, fJ, is int32
	var it, iu, iv, iw, a8, at, ix, c, iy, iz, iA, iB, iC, iD, iE, iF int32
	var pF, pG, pH, pI, iG, iH, iI, iJ, iK, iL, pJ, pK, iM, f, iN, iO int32
	var iP, iQ, pL, pM, iR, g, iS, iT, a9, iU, iV, pN, pO, iW, h, iX int32
	var iY, dh, iZ, i0, pP, pQ, i1, i, i2, i3, fK, i4, i5, pR, pS, i6 int32
	var i7, pT, pU, i8, i9, ja, jb, pV, pW, jc, jd, je, pX, pY, jf, H int32
	var jg, jh, pZ, p0, p1, p2, ji, jj, ba, jk, jl, jm, jn, jo, jp, p3 int32
	var p4, jq, jr, js, jt, p5, ju, p6, jv, p7, p8, au, jw, p9, qa, j int32
	var jx, jy, jz, jA, fL, qb, jB, jC, jD, bb, jE, qc, qd, W, jF, jG int32
	var jH, jI, jJ, av, aw, jK, jL, jM, jN, qe, qf, ag, bc, jO, jP, jQ int32
	var qg, qh, ax, jR, jS, di, jT, jU, jV, jW, qi, qj, X, qk, jX, ql int32
	var jY, qm, qn, I, jZ, j0, qo, qp, bd, j1, j2, j3, j4, j5, j6, j7 int32
	var j8, j9, qq, qr, fM, fN, ka, kb, kc, kd, be, ke, fO, kf, qs, qt int32
	var dj, kg, kh, ki, kj, kk, kl, km, kn, ko, kp, qu, qv, Y, qw, kq int32
	var qx, kr, qy, qz, P, ks, kt, qA, qB, fP, fQ, ku, kv, kw, kx, fR int32
	var bf, ky, kz, kA, kB, kC, n, qC, qD, Z, qE, kD, qF, kE, qG, qH int32
	var D, kF, kG, kH, qI, qJ, qK, kI, aa, bg, dk, qL, qM, qN, ah, dl int32
	var qO, qP, ab, qQ, kJ, qR, kK, qS, qT, J, kL, kM, kN, qU, qV, qW int32
	var bh, qX, qY, fS, fT, kO, kP, kQ, kR, bi, fU, kS, kT, ay, kU, kV int32
	var kW, kX, kY, qZ, q0, fV, fW, kZ, k0, k1, k2, dm, k3, k4, az, q1 int32
	var q2, ai, k5, aj, k6, k7, k8, k9, la, lb, lc, ld, le, lf, bj, lg int32
	var lh, li, lj, lk, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8 int32
	var f9, ga, q3, q4, ac, q5, ll, q6, lm, q7, q8, F, ln, lo, q9, ra int32
	var ad, rb, lp, rc, lq, rd, re, Q, lr, ls, lt, rf, rg, gb, gc, lu int32
	var lv, lw, lx, bk, gd, ly, lz, bl, lA, lB, rh, ri, ge, gf, lC, lD int32
	var lE, lF, gg, lG, lH, bm, lI, lJ, lK, lL, lM, lN, dn, do, lO, lP int32
	var lQ, lR, lS, lT, lU, lV, lW, lX, lY, lZ, l4, l5, l6, l7, l8, l9 int32
	var ma, mb, mc, md, me, gh, mf, mg, mh, mi, mj, mk, ml, mm, mn, mo int32
	var mp, mq, mr, ms, mt, mu, mv, mw, dp, dq, dr, aA, aB, mx, aC, aD int32
	var my, mz, mA, aE, aF, ds, ak, dt, du, dv, dw, dx, dy, dz, dA, dB int32
	var mB, mC, mD, mE, bn, mF, mG, mH, mI, mJ, mK, mL, mM, mN, mO, mP int32
	var mQ, mR, mS, mT, mU, mV, mW, mX, mY, mZ, m0, m1, m2, m3, m4, m5 int32
	var m6, m7, m8, m9, na, nb, nc, nd, ne, nf, ng, nh, ni, nj, gi, bo int32
	var bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE int32
	var nk, nl, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, aV, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS int32
	var bT, al, bU, bV, bW, nm, nn, gj, gk, gl, gm, gn, gp, gq, gr, gs int32
	var gt, gu, gv, gw, gx, gy, gz, gA, gB, dC, dD, dE, dF, dG, dH, dI int32
	var dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, no, np, bX, bY, bZ int32
	var b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, dU, dV int32
	var dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, nq int32
	var nr, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs int32
	var ct, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep int32
	var eq, ns, nt, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG int32
	var cH, cI, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE int32
	var eF, nu, nv, am, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU int32
	var cV, nw, nx, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS int32
	var ny, nz, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, nA, gC int32
	var gD, nB, nC, nD, aW, gE, R, o, p, q, r, s, t, u, v, w int32
	var x, y, z, nE, cW, cX, cY, S, e5, cZ, c0, c1, c2, c3, c4, c5 int32
	var nF, nG, nH, nI, nJ, nK, nL, nM, nN, nO, nP, nQ, nR, nS, nT, nU int32
	var nV, nW, nX, nY, e6, nZ, n0, e7, n1, n2, e8, n3, n4, e9, n5, n6 int32
	var n7, fa, rj, rk, rl, fb, n8, n9, fc, oa, ob, fd, oc, od, fe, oe int32
	var of, og, c6, c7 int32
	var oh, rm, rn int64
	_, _, _ = os, ov, rl
	oi = m.G0
	b = oi - 112
	m.G0 = b
	oh = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = oh
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = oh
	ff = m.G1
	oj = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = oj
	rm = *(*int64)(unsafe.Add(a, uint32(ff)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = rm
	rn = *(*int64)(unsafe.Add(a, uint32(ff)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = rn
	gF = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto U
	}
	fg = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fg < 0 {
		goto o
	}
	if fg == 0 {
		goto U
	}
	switch l2 {
	case 0:
		goto V
	case 1:
		goto W
	case 2:
		goto X
	case 3:
		goto Y
	case 4:
		goto bA
	default:
	}
bB:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aX + 13066
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aX + 27185
	os = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto bC
	}
	gX = aX + 6388
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gX
	if l2 < 2 {
		goto bE
	}
	gY = 4
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gY
	ot = m.G10
	ou = *(*int32)(unsafe.Add(a, uint32(ot)))
	ov = m.Env.PyErr_Format(m, ou, aX+122245, b)
	a = m.M
g:
	fc = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if fc == 0 {
		goto p
	}
	oa = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < oa {
		goto p
	}
	ob = oa + -1
	*(*int32)(unsafe.Add(a, uint32(fc))) = ob
	if ob != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, fc)
	a = m.M
p:
	fd = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if fd == 0 {
		goto q
	}
	oc = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < oc {
		goto q
	}
	od = oc + -1
	*(*int32)(unsafe.Add(a, uint32(fd))) = od
	if od != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, fd)
	a = m.M
q:
	fe = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if fe == 0 {
		goto r
	}
	oe = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < oe {
		goto r
	}
	of = oe + -1
	*(*int32)(unsafe.Add(a, uint32(fe))) = of
	if of != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, fe)
	a = m.M
r:
	og = m.G1
	Fn1574(m, og+12772, 31, og+1087)
	a = m.M
	c6 = 0
	c7 = b
h:
	m.G0 = c7 + 112
	return c6
o:
	fb = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if fb == 0 {
		goto g
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < n8 {
		goto g
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(fb))) = n9
	if n9 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, fb)
	a = m.M
	goto g
Z:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n7
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	fa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fa + 13066
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fa + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fa + 27185
	rj = m.G10
	rk = *(*int32)(unsafe.Add(a, uint32(rj)))
	rl = m.Env.PyErr_Format(m, rk, fa+122245, b+32)
	a = m.M
	goto o
d:
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	l = *(*int32)(unsafe.Add(a, uint32(b)+64))
	g0 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < g0 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = g0 + 1
bG:
	ow = m.G5
	if T != ow {
		d = T
		goto s
	}
	g1 = m.G1
	ox = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[3])))
	fs = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[4])))
	oy = *(*int32)(unsafe.Add(a, uint32(fs)+12))
	aY = m.Env.X_PyDict_GetItem_KnownHash(m, ox, fs, oy)
	a = m.M
	if aY == 0 {
		goto bH
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < g2 {
		K = aY
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = g2 + 1
	K = aY
aa:
	oE = *(*int32)(unsafe.Add(a, uint32(K)+4))
	oF = m.G27
	if oE == oF {
		goto bI
	}
	an = 0
	aZ = K
	g9 = b + 84
	ha = -2147483648
bJ:
	hb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hb
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = an
	de = Fn1566(m, aZ, g9, ha)
	a = m.M
	if an == hb {
		goto t
	}
	hc = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hc {
		goto t
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = hd
	if hd != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
t:
	he = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < he {
		goto ab
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = hf
	if hf != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
ab:
	oG = m.G5
	if de == 0 {
		gE = oG
		goto u
	}
	oH = m.G5
	hg = *(*int32)(unsafe.Add(a, uint32(oH)))
	if 1073741823 < hg {
		d = de
		goto s
	}
	oI = m.G5
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(oI))) = hh
	if hh != 0 {
		d = de
		goto s
	}
	oJ = m.G5
	m.Env.X_Py_Dealloc(m, oJ)
	a = m.M
	d = de
s:
	hi = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hi {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = hi + 1
bK:
	oK = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[5])))
	oL = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hk = *(*int32)(unsafe.Add(a, uint32(oL)+72))
	if hk == 0 {
		goto bL
	}
	oM = m.T0[hk].(func(*base.Module, int32, int32) int32)(m, l, hj)
	a = m.M
	ao = oM
bM:
	if ao != 0 {
		goto bN
	}
	hU = 0
	hV = k
	hW = 44
bO:
	aq = 0
	j1 = aq
	j2 = hU
	j3 = hV
	j4 = hW
	j5 = aq
	j6 = aq
	j7 = aq
	j8 = aq
	j9 = aq
bP:
	lQ = j1
	lR = j2
	lS = j3
	lT = 0
	lU = j4
	lV = j5
	lW = j6
	lX = j7
	lY = j8
	lZ = j9
bQ:
	l4 = lQ
	l5 = lR
	l6 = lS
	l7 = 0
	l8 = lT
	l9 = lU
	ma = lV
	mb = lW
	mc = lX
	md = lY
	me = lZ
bR:
	gh = 0
	mf = l4
	mg = l5
	mh = l6
	mi = b
	mj = d
	mk = l7
	ml = gh
	mm = l8
	mn = l9
	mo = ma
	mp = mb
	mq = mc
	mr = md
	ms = me
	mt = gh
	mu = gh
bS:
	mv = 0
	dC = mv
	dD = mf
	dE = mg
	dF = mh
	dG = mi
	dH = mj
	dI = mk
	dJ = ml
	dK = mm
	dL = mn
	dM = mo
	dN = mp
	dO = mq
	dP = mr
	dQ = ms
	dR = mt
	dS = mv
	dT = mu
bT:
	no = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < no {
		bX = dC
		bY = dD
		bZ = dE
		b0 = dG
		b1 = dH
		b2 = dI
		b3 = dJ
		b4 = dK
		b5 = dL
		b6 = dM
		b7 = dN
		b8 = dO
		b9 = dP
		ca = dQ
		cb = dR
		cc = dS
		cd = dT
		goto v
	}
	np = no + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = np
	if np != 0 {
		bX = dC
		bY = dD
		bZ = dE
		b0 = dG
		b1 = dH
		b2 = dI
		b3 = dJ
		b4 = dK
		b5 = dL
		b6 = dM
		b7 = dN
		b8 = dO
		b9 = dP
		ca = dQ
		cb = dR
		cc = dS
		cd = dT
		goto v
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
	bX = dC
	bY = dD
	bZ = dE
	b0 = dG
	b1 = dH
	b2 = dI
	b3 = dJ
	b4 = dK
	b5 = dL
	b6 = dM
	b7 = dN
	b8 = dO
	b9 = dP
	ca = dQ
	cb = dR
	cc = dS
	cd = dT
v:
	if b3 == 0 {
		ce = bX
		cf = bY
		cg = bZ
		ch = b0
		ci = b1
		cj = b2
		ck = b4
		cl = b5
		cm = b6
		cn = b7
		co = b8
		cp = b9
		cq = ca
		cr = cb
		cs = cc
		ct = cd
		goto w
	}
	dU = bX
	dV = bY
	dW = bZ
	dX = b0
	dY = b1
	dZ = b2
	d0 = b3
	d1 = b4
	d2 = b5
	d3 = b6
	d4 = b7
	d5 = b8
	d6 = b9
	d7 = ca
	d8 = cb
	d9 = cc
	ea = cd
bU:
	nq = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < nq {
		ce = dU
		cf = dV
		cg = dW
		ch = dX
		ci = dY
		cj = dZ
		ck = d1
		cl = d2
		cm = d3
		cn = d4
		co = d5
		cp = d6
		cq = d7
		cr = d8
		cs = d9
		ct = ea
		goto w
	}
	nr = nq + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = nr
	if nr != 0 {
		ce = dU
		cf = dV
		cg = dW
		ch = dX
		ci = dY
		cj = dZ
		ck = d1
		cl = d2
		cm = d3
		cn = d4
		co = d5
		cp = d6
		cq = d7
		cr = d8
		cs = d9
		ct = ea
		goto w
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
	ce = dU
	cf = dV
	cg = dW
	ch = dX
	ci = dY
	cj = dZ
	ck = d1
	cl = d2
	cm = d3
	cn = d4
	co = d5
	cp = d6
	cq = d7
	cr = d8
	cs = d9
	ct = ea
w:
	if ct == 0 {
		cu = ce
		cv = cf
		cw = cg
		cx = ch
		cy = ci
		cz = cj
		cA = ck
		cB = cl
		cC = cm
		cD = cn
		cE = co
		cF = cp
		cG = cq
		cH = cr
		cI = cs
		goto x
	}
	eb = ce
	ec = cf
	ed = cg
	ee = ch
	ef = ci
	eg = cj
	eh = ck
	ei = cl
	ej = cm
	ek = cn
	el = co
	em = cp
	en = cq
	eo = cr
	ep = cs
	eq = ct
bV:
	ns = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < ns {
		cu = eb
		cv = ec
		cw = ed
		cx = ee
		cy = ef
		cz = eg
		cA = eh
		cB = ei
		cC = ej
		cD = ek
		cE = el
		cF = em
		cG = en
		cH = eo
		cI = ep
		goto x
	}
	nt = ns + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = nt
	if nt != 0 {
		cu = eb
		cv = ec
		cw = ed
		cx = ee
		cy = ef
		cz = eg
		cA = eh
		cB = ei
		cC = ej
		cD = ek
		cE = el
		cF = em
		cG = en
		cH = eo
		cI = ep
		goto x
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
	cu = eb
	cv = ec
	cw = ed
	cx = ee
	cy = ef
	cz = eg
	cA = eh
	cB = ei
	cC = ej
	cD = ek
	cE = el
	cF = em
	cG = en
	cH = eo
	cI = ep
x:
	if cH == 0 {
		am = cu
		cJ = cv
		cK = cw
		cL = cx
		cM = cy
		cN = cz
		cO = cA
		cP = cB
		cQ = cC
		cR = cD
		cS = cE
		cT = cF
		cU = cG
		cV = cI
		goto y
	}
	er = cu
	es = cv
	et = cw
	eu = cx
	ev = cy
	ew = cz
	ex = cA
	ey = cB
	ez = cC
	eA = cD
	eB = cE
	eC = cF
	eD = cG
	eE = cH
	eF = cI
bW:
	nu = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < nu {
		am = er
		cJ = es
		cK = et
		cL = eu
		cM = ev
		cN = ew
		cO = ex
		cP = ey
		cQ = ez
		cR = eA
		cS = eB
		cT = eC
		cU = eD
		cV = eF
		goto y
	}
	nv = nu + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = nv
	if nv != 0 {
		am = er
		cJ = es
		cK = et
		cL = eu
		cM = ev
		cN = ew
		cO = ex
		cP = ey
		cQ = ez
		cR = eA
		cS = eB
		cT = eC
		cU = eD
		cV = eF
		goto y
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
	am = er
	cJ = es
	cK = et
	cL = eu
	cM = ev
	cN = ew
	cO = ex
	cP = ey
	cQ = ez
	cR = eA
	cS = eB
	cT = eC
	cU = eD
	cV = eF
y:
	if am == 0 {
		goto z
	}
	nw = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < nw {
		goto z
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = nx
	if nx != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
z:
	if cV == 0 {
		eT = cJ
		eU = cK
		eV = cL
		eW = cM
		eX = cN
		eY = cO
		eZ = cP
		e0 = cQ
		e1 = cR
		e2 = cS
		e3 = cT
		e4 = cU
		goto A
	}
	eG = cJ
	eH = cK
	eI = cL
	eJ = cM
	eK = cN
	eL = cO
	eM = cP
	eN = cQ
	eO = cR
	eP = cS
	eQ = cT
	eR = cU
	eS = cV
bX:
	ny = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < ny {
		eT = eG
		eU = eH
		eV = eI
		eW = eJ
		eX = eK
		eY = eL
		eZ = eM
		e0 = eN
		e1 = eO
		e2 = eP
		e3 = eQ
		e4 = eR
		goto A
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = nz
	if nz != 0 {
		eT = eG
		eU = eH
		eV = eI
		eW = eJ
		eX = eK
		eY = eL
		eZ = eM
		e0 = eN
		e1 = eO
		e2 = eP
		e3 = eQ
		e4 = eR
		goto A
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
	eT = eG
	eU = eH
	eV = eI
	eW = eJ
	eX = eK
	eY = eL
	eZ = eM
	e0 = eN
	e1 = eO
	e2 = eP
	e3 = eQ
	e4 = eR
A:
	o = eT
	p = eU
	q = eV
	r = eW
	s = eX
	t = eY
	u = eZ
	v = e0
	w = e1
	x = e2
	y = e3
	z = e4
a:
	nE = m.G1
	Fn1574(m, nE+12772, u, nE+1087)
	a = m.M
	cW = o
	cX = p
	cY = 0
	S = q
	e5 = r
	cZ = s
	c0 = t
	c1 = v
	c2 = w
	c3 = x
	c4 = y
	c5 = z
bY:
	if cX == 0 {
		goto B
	}
	nF = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < nF {
		goto B
	}
	nG = nF + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = nG
	if nG != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
B:
	if cW == 0 {
		goto C
	}
	nH = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < nH {
		goto C
	}
	nI = nH + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = nI
	if nI != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
C:
	if c5 == 0 {
		goto D
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < nJ {
		goto D
	}
	nK = nJ + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = nK
	if nK != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
D:
	if c4 == 0 {
		goto E
	}
	nL = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < nL {
		goto E
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = nM
	if nM != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
E:
	if c3 == 0 {
		goto F
	}
	nN = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < nN {
		goto F
	}
	nO = nN + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = nO
	if nO != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
F:
	if c2 == 0 {
		goto G
	}
	nP = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < nP {
		goto G
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = nQ
	if nQ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
G:
	if c1 == 0 {
		goto H
	}
	nR = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < nR {
		goto H
	}
	nS = nR + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = nS
	if nS != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
H:
	if c0 == 0 {
		goto I
	}
	nT = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < nT {
		goto I
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = nU
	if nU != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
I:
	if cZ == 0 {
		goto J
	}
	nV = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < nV {
		goto J
	}
	nW = nV + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = nW
	if nW != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
J:
	nX = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < nX {
		goto ac
	}
	nY = nX + -1
	*(*int32)(unsafe.Add(a, uint32(e5))) = nY
	if nY != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, e5)
	a = m.M
ac:
	e6 = *(*int32)(unsafe.Add(a, uint32(S)+64))
	if e6 == 0 {
		goto K
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < nZ {
		goto K
	}
	n0 = nZ + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = n0
	if n0 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
K:
	e7 = *(*int32)(unsafe.Add(a, uint32(S)+68))
	if e7 == 0 {
		goto L
	}
	n1 = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < n1 {
		goto L
	}
	n2 = n1 + -1
	*(*int32)(unsafe.Add(a, uint32(e7))) = n2
	if n2 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, e7)
	a = m.M
L:
	e8 = *(*int32)(unsafe.Add(a, uint32(S)+72))
	if e8 == 0 {
		goto M
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < n3 {
		goto M
	}
	n4 = n3 + -1
	*(*int32)(unsafe.Add(a, uint32(e8))) = n4
	if n4 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
M:
	e9 = *(*int32)(unsafe.Add(a, uint32(S)+76))
	if e9 == 0 {
		c6 = cY
		c7 = S
		goto h
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < n5 {
		c6 = cY
		c7 = S
		goto h
	}
	n6 = n5 + -1
	*(*int32)(unsafe.Add(a, uint32(e9))) = n6
	if n6 != 0 {
		c6 = cY
		c7 = S
		goto h
	}
	m.Env.X_Py_Dealloc(m, e9)
	a = m.M
	c6 = cY
	c7 = S
	goto h
U:
	fm = 0
	switch l2 + -2 {
	case 0:
		fn = fm
		fo = fm
		goto ad
	case 1:
		gQ = fm
		goto ae
	case 2:
		goto bZ
	default:
		goto bB
	}
V:
	ok = m.G1
	ol = Fn1657(m, l3, l1+l2<<2, b+80, b+64, l2, fg, ok+13066)
	a = m.M
	if ol < 0 {
		goto o
	}
	gK = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if gK != 0 {
		c8 = gK
		goto b0
	}
	om = m.G5
	gL = *(*int32)(unsafe.Add(a, uint32(om)))
	if 1073741823 < gL {
		goto b1
	}
	on = m.G5
	*(*int32)(unsafe.Add(a, uint32(on))) = gL + 1
b1:
	gM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gM
	c8 = gM
b0:
	gN = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if gN != 0 {
		da = gN
		goto b2
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(gF)+8))
	gO = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < gO {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = gO + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c9
	da = c9
b2:
	if 1 < uint32(l2) {
		k = da
		T = c8
		goto d
	}
	oo = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if oo == 0 {
		n7 = l2
		goto Z
	}
	fl = l2 + 1
	if fl == 2 {
		k = da
		T = c8
		goto d
	}
	op = *(*int32)(unsafe.Add(a, uint32(b+64+fl<<2)))
	if op == 0 {
		n7 = fl
		goto Z
	}
	k = da
	T = c8
	goto d
W:
	fk = *(*int32)(unsafe.Add(a, uint32(l1)))
	gJ = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < gJ {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(fk))) = gJ + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fk
	goto V
X:
	fj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < gI {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(fj))) = gI + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fj
	goto W
Y:
	fi = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gH = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < gH {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(fi))) = gH + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fi
	goto X
bA:
	fh = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	gG = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < gG {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(fh))) = gG + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fh
	goto Y
ad:
	fp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gS = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < gS {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(fp))) = gS + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(l1)))
	gT = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < gT {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(fq))) = gT + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fq
	if fo != 0 {
		fr = fo
		goto ca
	}
	oq = m.G5
	gU = *(*int32)(unsafe.Add(a, uint32(oq)))
	if 1073741823 < gU {
		goto cb
	}
	or = m.G5
	*(*int32)(unsafe.Add(a, uint32(or))) = gU + 1
cb:
	gV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gV
	fr = gV
ca:
	if fn != 0 {
		k = fn
		T = fr
		goto d
	}
	dd = *(*int32)(unsafe.Add(a, uint32(gF)+8))
	gW = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < gW {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = gW + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dd
	k = dd
	T = fr
	goto d
ae:
	dc = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gR = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < gR {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = gR + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dc
	fn = gQ
	fo = dc
	goto ad
bZ:
	db = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	gP = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < gP {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = gP + 1
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = db
	gQ = db
	goto ae
bC:
	gX = aX + 6849
	goto bD
bE:
	gY = 2
	goto bF
u:
	R = 0
	o = R
	p = R
	q = b
	r = gE
	s = R
	t = R
	u = 42
	v = R
	w = R
	x = R
	y = R
	z = R
	goto a
bH:
	g3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g3 == 0 {
		goto cf
	}
	oz = m.G13
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	oB = m.G5
	oC = m.Env.PyErr_GivenExceptionMatches(m, g3, oA)
	a = m.M
	if oC == 0 {
		gE = oB
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cf:
	oD = m.G5
	g4 = Fn1577(m, fs)
	a = m.M
	if g4 == 0 {
		gE = oD
		goto u
	}
	K = g4
	goto aa
bI:
	ft = *(*int32)(unsafe.Add(a, uint32(K)+8))
	fu = *(*int32)(unsafe.Add(a, uint32(K)+12))
	g5 = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < g5 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(fu))) = g5 + 1
cg:
	g6 = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < g6 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(ft))) = g6 + 1
ch:
	g7 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < g7 {
		goto af
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = g8
	if g8 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
af:
	an = fu
	aZ = ft
	g9 = b + 80
	ha = 1
	goto bJ
bL:
	oN = m.Env.PyObject_GetAttr(m, l, hj)
	a = m.M
	ao = oN
	goto bM
ag:
	aW = 0
	o = aW
	p = e
	q = b
	r = d
	s = nB
	t = nC
	u = nD
	v = aW
	w = aW
	x = aW
	y = aW
	z = aW
	goto a
N:
	nB = gC
	nC = 0
	nD = gD
	goto ag
ah:
	gC = nA
	gD = 49
	goto N
ai:
	gB = 0
	if gm == gB {
		bX = gj
		bY = gk
		bZ = gl
		b0 = gn
		b1 = gp
		b2 = gB
		b3 = gq
		b4 = gr
		b5 = gs
		b6 = gt
		b7 = gu
		b8 = gv
		b9 = gw
		ca = gx
		cb = gy
		cc = gz
		cd = gA
		goto v
	}
	dC = gj
	dD = gk
	dE = gl
	dF = gm
	dG = gn
	dH = gp
	dI = gB
	dJ = gq
	dK = gr
	dL = gs
	dM = gt
	dN = gu
	dO = gv
	dP = gw
	dQ = gx
	dR = gy
	dS = gz
	dT = gA
	goto bT
e:
	nm = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < nm {
		goto aj
	}
	nn = nm + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = nn
	if nn != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aj:
	gj = bL
	gk = bG
	gl = bH
	gm = bI
	gn = bJ
	gp = bK
	gq = bM
	gr = bN
	gs = bO
	gt = bP
	gu = bQ
	gv = bR
	gw = bS
	gx = bT
	gy = bU
	gz = bV
	gA = bW
	goto ai
f:
	bF = 0
	if aT == bF {
		gj = bF
		gk = aG
		gl = aH
		gm = aI
		gn = aJ
		gp = aK
		gq = aL
		gr = aM
		gs = aN
		gt = aO
		gu = aP
		gv = aQ
		gw = aR
		gx = aS
		gy = aU
		gz = bF
		gA = aV
		goto ai
	}
	bG = aG
	bH = aH
	bI = aI
	bJ = aJ
	bK = aK
	bL = bF
	bM = aL
	bN = aM
	bO = aN
	bP = aO
	bQ = aP
	bR = aQ
	bS = aR
	bT = aS
	al = aT
	bU = aU
	bV = bF
	bW = aV
	goto e
O:
	nk = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < nk {
		aG = bo
		aH = bp
		aI = bq
		aJ = br
		aK = bs
		aL = bu
		aM = bv
		aN = bw
		aO = bx
		aP = by
		aQ = bz
		aR = bA
		aS = bB
		aT = bC
		aU = bD
		aV = bE
		goto f
	}
	nl = nk + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = nl
	if nl != 0 {
		aG = bo
		aH = bp
		aI = bq
		aJ = br
		aK = bs
		aL = bu
		aM = bv
		aN = bw
		aO = bx
		aP = by
		aQ = bz
		aR = bA
		aS = bB
		aT = bC
		aU = bD
		aV = bE
		goto f
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	aG = bo
	aH = bp
	aI = bq
	aJ = br
	aK = bs
	aL = bu
	aM = bv
	aN = bw
	aO = bx
	aP = by
	aQ = bz
	aR = bA
	aS = bB
	aT = bC
	aU = bD
	aV = bE
	goto f
ak:
	gi = 0
	bo = m6
	bp = m7
	bq = m8
	br = m9
	bs = na
	bt = nb
	bu = gi
	bv = nc
	bw = nd
	bx = ne
	by = nf
	bz = ng
	bA = nh
	bB = ni
	bC = nj
	bD = gi
	bE = gi
	goto O
al:
	m6 = mW
	m7 = e
	m8 = 0
	m9 = b
	na = d
	nb = mX
	nc = mY
	nd = mZ
	ne = m0
	nf = m1
	ng = m2
	nh = m3
	ni = m4
	nj = m5
	goto ak
am:
	mW = mN
	mX = mO
	mY = mP
	mZ = mQ
	m0 = mR
	m1 = mS
	m2 = mT
	m3 = mU
	m4 = mV
	m5 = 0
	goto al
an:
	mN = mF
	mO = mG
	mP = 0
	mQ = mH
	mR = mI
	mS = mJ
	mT = mK
	mU = mL
	mV = mM
	goto am
ao:
	bn = 0
	mF = mC
	mG = mD
	mH = mE
	mI = bn
	mJ = bn
	mK = bn
	mL = bn
	mM = bn
	goto an
ap:
	mC = 0
	mD = mB
	mE = 49
	goto ao
P:
	gC = 0
	gD = 50
	goto N
i:
	cW = dt
	cX = e
	cY = du
	S = b
	e5 = d
	cZ = dv
	c0 = dw
	c1 = dx
	c2 = dy
	c3 = dz
	c4 = dA
	c5 = dB
	goto bY
j:
	ak = 0
	dt = ak
	du = d
	dv = ds
	dw = ak
	dx = ak
	dy = ak
	dz = ak
	dA = ak
	dB = ak
	goto i
Q:
	gC = 0
	gD = 56
	goto N
aq:
	aF = 0
	dt = c
	du = d
	dv = 0
	dw = aF
	dx = aF
	dy = aF
	dz = aF
	dA = aF
	dB = aF
	goto i
ar:
	aE = 0
	o = c
	p = e
	q = b
	r = d
	s = mz
	t = aE
	u = mA
	v = aE
	w = aE
	x = aE
	y = aE
	z = aE
	goto a
b:
	my = 0
	o = c
	p = e
	q = b
	r = d
	s = aC
	t = my
	u = aD
	v = my
	w = i
	x = h
	y = g
	z = f
	goto a
c:
	mx = 0
	dt = c
	du = d
	dv = aB
	dw = mx
	dx = mx
	dy = i
	dz = h
	dA = g
	dB = f
	goto i
k:
	aA = 0
	bG = c
	bH = e
	bI = aA
	bJ = b
	bK = d
	bL = aA
	bM = aA
	bN = aA
	bO = dp
	bP = j
	bQ = i
	bR = h
	bS = g
	bT = f
	al = dq
	bU = aA
	bV = dr
	bW = aA
	goto e
as:
	mw = 0
	o = c
	p = e
	q = b
	r = d
	s = mw
	t = mw
	u = 82
	v = j
	w = i
	x = h
	y = g
	z = f
	goto a
at:
	lP = 0
	o = c
	p = e
	q = b
	r = d
	s = lP
	t = lP
	u = 88
	v = j
	w = i
	x = h
	y = g
	z = f
	goto a
l:
	lO = 0
	bG = c
	bH = e
	bI = aa
	bJ = b
	bK = d
	bL = dn
	bM = ah
	bN = n
	bO = 94
	bP = j
	bQ = i
	bR = h
	bS = g
	bT = f
	al = D
	bU = lO
	bV = do
	bW = lO
	goto e
ci:
	q3 = m.G1
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[6])))
	ac = Fn1565(m, q4)
	a = m.M
	if ac == 0 {
		goto au
	}
	q5 = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[7])))
	q6 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	lm = *(*int32)(unsafe.Add(a, uint32(q6)+72))
	if lm == 0 {
		goto cj
	}
	q7 = m.T0[lm].(func(*base.Module, int32, int32) int32)(m, ac, ll)
	a = m.M
	F = q7
ck:
	if F != 0 {
		goto cl
	}
	eG = c
	eH = e
	eI = b
	eJ = d
	eK = aj
	eL = n
	eM = 97
	eN = j
	eO = i
	eP = h
	eQ = g
	eR = f
	eS = ac
	goto bX
av:
	ga = 0
	if fZ == ga {
		aG = fX
		aH = e
		aI = fY
		aJ = b
		aK = d
		aL = f0
		aM = f1
		aN = f2
		aO = f3
		aP = f4
		aQ = f5
		aR = f6
		aS = f7
		aT = f8
		aU = f9
		aV = ga
		goto f
	}
	bo = fX
	bp = e
	bq = fY
	br = b
	bs = d
	bt = fZ
	bu = f0
	bv = f1
	bw = f2
	bx = f3
	by = f4
	bz = f5
	bA = f6
	bB = f7
	bC = f8
	bD = f9
	bE = ga
	goto O
m:
	qC = m.G1
	qD = *(*int32)(unsafe.Add(a, uint32(qC)+uint32(_consts[6])))
	Z = Fn1565(m, qD)
	a = m.M
	if Z != 0 {
		goto cm
	}
	o = c
	p = e
	q = b
	r = d
	s = fL
	t = n
	u = 90
	v = j
	w = i
	x = h
	y = g
	z = f
	goto a
cn:
	qu = m.G1
	qv = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[8])))
	Y = Fn1565(m, qv)
	a = m.M
	if Y == 0 {
		goto at
	}
	qw = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(qw)+uint32(_consts[9])))
	qx = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	kr = *(*int32)(unsafe.Add(a, uint32(qx)+72))
	if kr == 0 {
		goto co
	}
	qy = m.T0[kr].(func(*base.Module, int32, int32) int32)(m, Y, kq)
	a = m.M
	P = qy
cp:
	if P != 0 {
		goto cq
	}
	dp = 88
	dq = Y
	dr = 0
	goto k
aw:
	kp = m.G5
	*(*int32)(unsafe.Add(a, uint32(kp))) = ko + 1
	n = kp
	goto m
cr:
	qq = *(*int32)(unsafe.Add(a, uint32(I)+4))
	qr = m.G27
	if qq == qr {
		goto cs
	}
	be = I
	ke = b + 84
	fO = 0
	kf = -2147483646
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fO
	qs = m.G1
	qt = *(*int32)(unsafe.Add(a, uint32(qs)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = qt
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bd
	dj = Fn1566(m, be, ke, kf)
	a = m.M
	Fn1554(m, fO)
	a = m.M
	kg = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < kg {
		goto ax
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = kh
	if kh != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
ax:
	ki = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ki {
		goto ay
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = kj
	if kj != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
ay:
	if dj == 0 {
		goto as
	}
	kk = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < kk {
		goto az
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = kl
	if kl != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
az:
	km = m.G5
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	if 1073741824 <= kn {
		n = km
		goto m
	}
	ko = kn
	goto aw
cu:
	pq = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[11])))
	pr = *(*int32)(unsafe.Add(a, uint32(fG)+12))
	a6 = m.Env.X_PyDict_GetItem_KnownHash(m, hO, fG, pr)
	a = m.M
	if a6 == 0 {
		goto cv
	}
	ii = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ii {
		O = a6
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = ii + 1
	O = a6
aA:
	pv = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[12])))
	pw = *(*int32)(unsafe.Add(a, uint32(O)+4))
	im = *(*int32)(unsafe.Add(a, uint32(pw)+72))
	if im == 0 {
		goto cw
	}
	px = m.T0[im].(func(*base.Module, int32, int32) int32)(m, O, il)
	a = m.M
	E = px
cx:
	if E != 0 {
		goto cy
	}
	V = 0
	l4 = V
	l5 = e
	l6 = O
	l7 = V
	l8 = V
	l9 = 56
	ma = V
	mb = V
	mc = V
	md = V
	me = V
	goto bR
cz:
	hX = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hX {
		goto aB
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = hY
	if hY != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aB:
	pi = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[13])))
	pj = *(*int32)(unsafe.Add(a, uint32(l)+4))
	h0 = *(*int32)(unsafe.Add(a, uint32(pj)+72))
	if h0 == 0 {
		goto cA
	}
	pk = m.T0[h0].(func(*base.Module, int32, int32) int32)(m, l, hZ)
	a = m.M
	ar = pk
cB:
	if ar != 0 {
		goto cC
	}
	C = 0
	dU = C
	dV = C
	dW = e
	dX = b
	dY = d
	dZ = C
	d0 = G
	d1 = C
	d2 = 52
	d3 = C
	d4 = C
	d5 = C
	d6 = C
	d7 = C
	d8 = C
	d9 = C
	ea = C
	goto bU
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gZ
	oO = m.G1
	oP = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	e = m.Env.PyObject_VectorcallMethod(m, oP, b+80, int32(-2147483645), int32(0))
	a = m.M
	hl = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hl {
		goto aC
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hm
	if hm != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aC:
	hn = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < hn {
		goto aD
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ho
	if ho != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aD:
	hp = 0
	if e == 0 {
		U = 0
		o = U
		p = U
		q = b
		r = d
		s = hp
		t = U
		u = 44
		v = U
		w = U
		x = U
		y = U
		z = U
		goto a
	}
	oQ = m.G22
	if e == oQ {
		goto aE
	}
	oR = m.G21
	if e == oR {
		goto aE
	}
	oS = m.G5
	if e != oS {
		goto cD
	}
aE:
	oT = m.G22
	hs = base.B2i32(e == oT)
cE:
	if hs != 0 {
		goto cF
	}
	ht = 0
	hu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hu {
		ds = ht
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = hu + 1
	ds = ht
	goto j
cD:
	hq = 0
	hr = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if hq <= hr {
		hs = hr
		goto cE
	}
	nB = 0
	nC = hq
	nD = 46
	goto ag
cF:
	ap = Fn1658(m, e)
	a = m.M
	if ap == 0 {
		nA = hp
		goto ah
	}
	hv = m.Env.PyObject_Size(m, ap)
	a = m.M
	if hv == -1 {
		mB = ap
		goto ap
	}
	hw = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hw {
		goto aF
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hx
	if hx != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aF:
	A = m.Env.PyLong_FromSsize_t(m, hv)
	a = m.M
	if A == 0 {
		nA = 0
		goto ah
	}
	oU = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[13])))
	oV = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hz = *(*int32)(unsafe.Add(a, uint32(oV)+72))
	if hz == 0 {
		goto cG
	}
	oW = m.T0[hz].(func(*base.Module, int32, int32) int32)(m, l, hy)
	a = m.M
	B = oW
cH:
	if B == 0 {
		mB = A
		goto ap
	}
	oY = m.G5
	if A == oY {
		goto aG
	}
	fv = 0
	if A == B {
		a3 = fv
		goto n
	}
	hA = *(*int32)(unsafe.Add(a, uint32(B)+4))
	oZ = m.G24
	if hA != oZ {
		goto cI
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	fw = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if a0 != fw {
		goto cJ
	}
	a1 = int32(uint32(a0) >> 3)
cK:
	if a1 == 0 {
		a3 = fv
		goto n
	}
	if a1 == 1 {
		goto cL
	}
	hG = a1<<2 + 8
	fy = a1
	fz = A + hG
	fA = B + hG
cM:
	o0 = *(*int32)(unsafe.Add(a, uint32(fz)))
	o1 = *(*int32)(unsafe.Add(a, uint32(fA)))
	fB = o0 - o1
	if uint32(fy) < 2 {
		a2 = fB
		goto aH
	}
	hH = -4
	if fB == 0 {
		fy = fy + -1
		fz = fz + hH
		fA = fA + hH
		goto cM
	}
	a2 = fB
aH:
	if a2 == 0 {
		a3 = fv
		goto n
	}
	if a0&2 != 0 {
		goto cN
	}
	hJ = a2
cO:
	df = hJ
R:
	a3 = base.B2i32(0 < df)
n:
	hK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < hK {
		goto aI
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = hL
	if hL != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aI:
	hM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hM {
		goto aJ
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hN
	if hN != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aJ:
	o8 = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[3])))
	if a3 == 0 {
		goto cu
	}
	o9 = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[15])))
	pa = *(*int32)(unsafe.Add(a, uint32(fD)+12))
	a4 = m.Env.X_PyDict_GetItem_KnownHash(m, hO, fD, pa)
	a = m.M
	if a4 == 0 {
		goto cP
	}
	hP = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < hP {
		N = a4
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = hP + 1
	N = a4
aK:
	pe = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[16])))
	pf = *(*int32)(unsafe.Add(a, uint32(N)+4))
	hT = *(*int32)(unsafe.Add(a, uint32(pf)+72))
	if hT == 0 {
		goto cQ
	}
	pg = m.T0[hT].(func(*base.Module, int32, int32) int32)(m, N, hS)
	a = m.M
	G = pg
cR:
	if G != 0 {
		goto cz
	}
	hU = e
	hV = N
	hW = 50
	goto bO
cG:
	oX = m.Env.PyObject_GetAttr(m, l, hy)
	a = m.M
	B = oX
	goto cH
cL:
	o6 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	o7 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	a2 = o6 - o7
	goto aH
aL:
	hI = 0
	if hI <= fC {
		a3 = fC
		goto n
	}
	L = 0
	fX = L
	fY = L
	fZ = A
	f0 = L
	f1 = L
	f2 = 49
	f3 = L
	f4 = L
	f5 = L
	f6 = L
	f7 = L
	f8 = B
	f9 = hI
	goto av
aG:
	o4 = m.Env.PyObject_RichCompare(m, A, B, int32(4))
	a = m.M
	o5 = Fn1660(m, o4)
	a = m.M
	fC = o5
	goto aL
cI:
	o2 = m.G25
	if hA != o2 {
		goto aG
	}
	o3 = Fn1659(m, A, B)
	a = m.M
	fC = o3
	goto aL
cJ:
	hB = 3
	fx = a0 & hB
	hC = fw & hB
	if !(uint32(fx) <= uint32(hC)) {
		df = -1
		goto R
	}
	if !(uint32(hC) <= uint32(fx)) {
		df = 1
		goto R
	}
	hD = 3
	hE = int32(uint32(a0) >> (uint(hD) % 32))
	hF = (hE - int32(uint32(fw)>>(uint(hD)%32))) * (1 - fx)
	if hF != 0 {
		df = hF
		goto R
	}
	a1 = hE
	goto cK
cN:
	hJ = 0 - a2
	goto cO
cP:
	hQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if hQ == 0 {
		goto cS
	}
	pb = m.G13
	pc = *(*int32)(unsafe.Add(a, uint32(pb)))
	pd = m.Env.PyErr_GivenExceptionMatches(m, hQ, pc)
	a = m.M
	if pd == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cS:
	hR = Fn1577(m, fD)
	a = m.M
	if hR == 0 {
		goto P
	}
	N = hR
	goto aK
cQ:
	ph = m.Env.PyObject_GetAttr(m, N, hS)
	a = m.M
	G = ph
	goto cR
cA:
	pl = m.Env.PyObject_GetAttr(m, l, hZ)
	a = m.M
	ar = pl
	goto cB
cC:
	pm = *(*int32)(unsafe.Add(a, uint32(G)+4))
	pn = m.G27
	if pm == pn {
		goto cT
	}
	h5 = b + 84
	as = 0
	h6 = -2147483646
	a5 = G
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ar
	po = m.G1
	pp = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = pp
	dg = Fn1566(m, a5, h5, h6)
	a = m.M
	if as == 0 {
		goto S
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < h7 {
		goto S
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = h8
	if h8 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
S:
	h9 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < h9 {
		goto aM
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ia
	if ia != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aM:
	ib = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ib {
		goto aN
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = ic
	if ic != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aN:
	if dg == 0 {
		goto P
	}
	id = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < id {
		goto aO
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = ie
	if ie != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
aO:
	ig = 0
	ih = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ih {
		ds = ig
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ih + 1
	ds = ig
	goto j
cT:
	fE = *(*int32)(unsafe.Add(a, uint32(G)+8))
	fF = *(*int32)(unsafe.Add(a, uint32(G)+12))
	h1 = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < h1 {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(fF))) = h1 + 1
cV:
	h2 = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < h2 {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(fE))) = h2 + 1
cW:
	h3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < h3 {
		goto aP
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = h4
	if h4 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aP:
	h5 = b + 80
	as = fF
	h6 = 3
	a5 = fE
	goto cU
cv:
	ij = m.Env.PyErr_Occurred(m)
	a = m.M
	if ij == 0 {
		goto cX
	}
	ps = m.G13
	pt = *(*int32)(unsafe.Add(a, uint32(ps)))
	pu = m.Env.PyErr_GivenExceptionMatches(m, ij, pt)
	a = m.M
	if pu == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cX:
	ik = Fn1577(m, fG)
	a = m.M
	if ik == 0 {
		goto Q
	}
	O = ik
	goto aA
cw:
	py = m.Env.PyObject_GetAttr(m, O, il)
	a = m.M
	E = py
	goto cx
cy:
	in = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < in {
		goto aQ
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = io
	if io != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aQ:
	pz = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[18])))
	pA = *(*int32)(unsafe.Add(a, uint32(l)+4))
	iq = *(*int32)(unsafe.Add(a, uint32(pA)+72))
	if iq == 0 {
		goto cY
	}
	pB = m.T0[iq].(func(*base.Module, int32, int32) int32)(m, l, ip)
	a = m.M
	ae = pB
cZ:
	ir = 56
	fH = 0
	if ae == fH {
		mC = fH
		mD = E
		mE = ir
		goto ao
	}
	a7 = Fn1658(m, e)
	a = m.M
	if a7 != 0 {
		goto c0
	}
	af = 0
	m6 = fH
	m7 = e
	m8 = ae
	m9 = b
	na = d
	nb = E
	nc = af
	nd = ir
	ne = af
	nf = af
	ng = af
	nh = af
	ni = af
	nj = af
	goto ak
cY:
	pC = m.Env.PyObject_GetAttr(m, l, ip)
	a = m.M
	ae = pC
	goto cZ
c0:
	pD = *(*int32)(unsafe.Add(a, uint32(E)+4))
	pE = m.G27
	if pD == pE {
		goto c1
	}
	iw = b + 84
	a8 = E
	at = 0
	ix = -2147483646
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = at
	c = Fn1566(m, a8, iw, ix)
	a = m.M
	if at == 0 {
		goto T
	}
	iy = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < iy {
		goto T
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = iz
	if iz != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
T:
	iA = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < iA {
		goto aR
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = iB
	if iB != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aR:
	iC = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < iC {
		goto aS
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = iD
	if iD != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aS:
	iE = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < iE {
		goto aT
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = iF
	if iF != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
aT:
	if c == 0 {
		goto Q
	}
	pF = m.G22
	if c == pF {
		goto aU
	}
	pG = m.G21
	if c == pG {
		goto aU
	}
	pH = m.G5
	if c != pH {
		goto c3
	}
aU:
	pI = m.G22
	iI = base.B2i32(c == pI)
c4:
	if iI != 0 {
		goto c5
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iJ {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = iJ + 1
	goto aq
c1:
	fI = *(*int32)(unsafe.Add(a, uint32(E)+8))
	fJ = *(*int32)(unsafe.Add(a, uint32(E)+12))
	is = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if 1073741823 < is {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(fJ))) = is + 1
c6:
	it = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < it {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(fI))) = it + 1
c7:
	iu = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < iu {
		goto aV
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = iv
	if iv != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aV:
	iw = b + 80
	a8 = fI
	at = fJ
	ix = 3
	goto c2
c3:
	iG = 0
	iH = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if iG <= iH {
		iI = iH
		goto c4
	}
	mz = iG
	mA = 57
	goto ar
c5:
	iK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iK {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = iK + 1
c8:
	iL = m.G1
	pJ = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = pJ
	pK = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	iM = 0
	f = m.Env.PyObject_VectorcallMethod(m, pK, b+80, int32(-2147483646), iM)
	a = m.M
	iN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iN {
		goto aW
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = iO
	if iO != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aW:
	if f == 0 {
		mz = iM
		mA = 60
		goto ar
	}
	iP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iP {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = iP + 1
c9:
	iQ = m.G1
	pL = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = pL
	pM = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	iR = 0
	g = m.Env.PyObject_VectorcallMethod(m, pM, b+80, int32(-2147483646), iR)
	a = m.M
	iS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iS {
		goto aX
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = iT
	if iT != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aX:
	if g == 0 {
		a9 = 0
		o = c
		p = e
		q = b
		r = d
		s = iR
		t = a9
		u = 61
		v = a9
		w = a9
		x = a9
		y = a9
		z = f
		goto a
	}
	iU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iU {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = iU + 1
da:
	iV = m.G1
	pN = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = pN
	pO = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	iW = 0
	h = m.Env.PyObject_VectorcallMethod(m, pO, b+80, int32(-2147483646), iW)
	a = m.M
	iX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iX {
		goto aY
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = iY
	if iY != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aY:
	if h == 0 {
		dh = 0
		o = c
		p = e
		q = b
		r = d
		s = iW
		t = dh
		u = 62
		v = dh
		w = dh
		x = dh
		y = g
		z = f
		goto a
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iZ {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = iZ + 1
db:
	i0 = m.G1
	pP = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = pP
	pQ = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	i1 = 0
	i = m.Env.PyObject_VectorcallMethod(m, pQ, b+80, int32(-2147483646), i1)
	a = m.M
	i2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i2 {
		goto aZ
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i3
	if i3 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aZ:
	if i == 0 {
		fK = 0
		o = c
		p = e
		q = b
		r = d
		s = i1
		t = fK
		u = 63
		v = fK
		w = fK
		x = h
		y = g
		z = f
		goto a
	}
	i4 = 0
	i5 = 65
	pR = m.G1
	pS = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[24])))
	i6 = Fn1661(m, g, pS)
	a = m.M
	if i6 < i4 {
		aC = i4
		aD = i5
		goto b
	}
	if i6 != 0 {
		goto dc
	}
	i7 = 0
	pT = m.G1
	pU = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[25])))
	i8 = Fn1661(m, h, pU)
	a = m.M
	if i8 < i7 {
		aC = i7
		aD = i5
		goto b
	}
	if i8 == 0 {
		goto dd
	}
dc:
	i9 = 0
	ja = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ja {
		aB = i9
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ja + 1
	aB = i9
	goto c
dd:
	jb = 0
	pV = m.G1
	pW = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[26])))
	jc = Fn1661(m, f, pW)
	a = m.M
	if !(jb <= jc) {
		aC = jb
		aD = 68
		goto b
	}
	if jc == 0 {
		goto a0
	}
	jd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jd {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = jd + 1
de:
	je = m.G1
	pX = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = pX
	pY = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	jf = 0
	H = m.Env.PyObject_VectorcallMethod(m, pY, b+80, int32(-2147483646), jf)
	a = m.M
	jg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jg {
		goto a1
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = jh
	if jh != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a1:
	if H != 0 {
		goto df
	}
	aC = jf
	aD = 69
	goto b
a0:
	jp = 0
	p3 = m.G1
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[28])))
	jq = Fn1661(m, f, p4)
	a = m.M
	if jp <= jq {
		goto dg
	}
	aC = jp
	aD = 71
	goto b
df:
	pZ = m.G22
	if H == pZ {
		goto a2
	}
	p0 = m.G21
	if H == p0 {
		goto a2
	}
	p1 = m.G5
	if H != p1 {
		goto dh
	}
a2:
	p2 = m.G22
	jk = base.B2i32(H == p2)
di:
	jl = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < jl {
		goto a3
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = jm
	if jm != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
a3:
	if jk == 0 {
		goto a0
	}
	jn = 0
	jo = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jo {
		aB = jn
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = jo + 1
	aB = jn
	goto c
dh:
	ji = 0
	jj = m.Env.PyObject_IsTrue(m, H)
	a = m.M
	if ji <= jj {
		jk = jj
		goto di
	}
	ba = 0
	aG = c
	aH = e
	aI = ba
	aJ = b
	aK = d
	aL = ba
	aM = ba
	aN = 69
	aO = ji
	aP = i
	aQ = h
	aR = g
	aS = f
	aT = H
	aU = ba
	aV = ba
	goto f
dg:
	if jq == 0 {
		goto dj
	}
	jr = 0
	js = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < js {
		aB = jr
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = js + 1
	aB = jr
	goto c
dj:
	jt = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < jt {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = jt + 1
dk:
	p5 = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[29])))
	p6 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	jv = *(*int32)(unsafe.Add(a, uint32(p6)+72))
	if jv == 0 {
		goto dl
	}
	p7 = m.T0[jv].(func(*base.Module, int32, int32) int32)(m, l, ju)
	a = m.M
	au = p7
dm:
	if au != 0 {
		goto dn
	}
	jw = 0
	mN = c
	mO = k
	mP = jw
	mQ = 74
	mR = jw
	mS = i
	mT = h
	mU = g
	mV = f
	goto am
dl:
	p8 = m.Env.PyObject_GetAttr(m, l, ju)
	a = m.M
	au = p8
	goto dm
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gZ
	p9 = m.G1
	qa = *(*int32)(unsafe.Add(a, uint32(p9)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	j = m.Env.PyObject_VectorcallMethod(m, qa, b+80, int32(-2147483645), int32(0))
	a = m.M
	jx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < jx {
		goto a4
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = jy
	if jy != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
a4:
	jz = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < jz {
		goto a5
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = jA
	if jA != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
a5:
	fL = 0
	if j == 0 {
		aC = fL
		aD = 74
		goto b
	}
	qb = m.G5
	if j != qb {
		goto do
	}
	jB = m.G5
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	if jC < 1073741824 {
		ko = jC
		goto aw
	}
	n = jB
	goto m
do:
	jD = 79
	bb = Fn1662(m, j)
	a = m.M
	if bb == 0 {
		o = c
		p = e
		q = b
		r = d
		s = fL
		t = 0
		u = jD
		v = j
		w = i
		x = h
		y = g
		z = f
		goto a
	}
	jE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = jE
	qc = m.G1
	qd = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bb
	W = Fn1566(m, qd, b+84, -2147483647)
	a = m.M
	jF = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < jF {
		goto a6
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = jG
	if jG != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
a6:
	if W == 0 {
		o = c
		p = e
		q = b
		r = d
		s = 0
		t = jE
		u = jD
		v = j
		w = i
		x = h
		y = g
		z = f
		goto a
	}
	jH = 0
	jI = 79
	jJ = m.Env.PyObject_Size(m, j)
	a = m.M
	if jJ == -1 {
		dp = jI
		dq = W
		dr = jH
		goto k
	}
	av = m.Env.PyLong_FromSsize_t(m, jJ)
	a = m.M
	if av == 0 {
		dp = jI
		dq = W
		dr = jH
		goto k
	}
	aw = Fn1663(m, W, av)
	a = m.M
	if aw == 0 {
		mW = c
		mX = av
		mY = 0
		mZ = 79
		m0 = j
		m1 = i
		m2 = h
		m3 = g
		m4 = f
		m5 = W
		goto al
	}
	jK = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < jK {
		goto a7
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = jL
	if jL != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
a7:
	jM = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < jM {
		goto a8
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = jN
	if jN != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
a8:
	qe = m.G1
	qf = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[19])))
	ag = Fn1664(m, aw, qf)
	a = m.M
	if ag == 0 {
		bc = 0
		eb = bc
		ec = c
		ed = e
		ee = b
		ef = d
		eg = bc
		eh = bc
		ei = 79
		ej = j
		ek = i
		el = h
		em = g
		en = f
		eo = bc
		ep = bc
		eq = aw
		goto bV
	}
	jO = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < jO {
		goto a9
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = jP
	if jP != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
a9:
	jQ = 80
	qg = m.G1
	qh = *(*int32)(unsafe.Add(a, uint32(qg)+uint32(_consts[31])))
	ax = Fn1565(m, qh)
	a = m.M
	if ax == 0 {
		mF = c
		mG = ag
		mH = jQ
		mI = j
		mJ = i
		mK = h
		mL = g
		mM = f
		goto an
	}
	jR = 0
	jS = Fn1665(m, ag, ax)
	a = m.M
	if !(jR <= jS) {
		di = 0
		bo = c
		bp = e
		bq = di
		br = b
		bs = d
		bt = ag
		bu = di
		bv = jR
		bw = jQ
		bx = j
		by = i
		bz = h
		bA = g
		bB = f
		bC = di
		bD = di
		bE = ax
		goto O
	}
	jT = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < jT {
		goto ba
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = jU
	if jU != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ba:
	jV = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < jV {
		goto bb
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = jW
	if jW != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bb:
	if jS == 0 {
		goto cn
	}
	qi = m.G1
	qj = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[15])))
	X = Fn1565(m, qj)
	a = m.M
	if X == 0 {
		goto as
	}
	qk = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[16])))
	ql = *(*int32)(unsafe.Add(a, uint32(X)+4))
	jY = *(*int32)(unsafe.Add(a, uint32(ql)+72))
	if jY == 0 {
		goto dp
	}
	qm = m.T0[jY].(func(*base.Module, int32, int32) int32)(m, X, jX)
	a = m.M
	I = qm
dq:
	if I != 0 {
		goto dr
	}
	dp = 82
	dq = X
	dr = 0
	goto k
dp:
	qn = m.Env.PyObject_GetAttr(m, X, jX)
	a = m.M
	I = qn
	goto dq
dr:
	jZ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < jZ {
		goto bc
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = j0
	if j0 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bc:
	qo = m.G1
	qp = *(*int32)(unsafe.Add(a, uint32(qo)+uint32(_consts[31])))
	bd = Fn1565(m, qp)
	a = m.M
	if bd != 0 {
		goto cr
	}
	j1 = c
	j2 = e
	j3 = I
	j4 = 84
	j5 = j
	j6 = i
	j7 = h
	j8 = g
	j9 = f
	goto bP
cs:
	fM = *(*int32)(unsafe.Add(a, uint32(I)+8))
	fN = *(*int32)(unsafe.Add(a, uint32(I)+12))
	ka = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < ka {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(fN))) = ka + 1
ds:
	kb = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < kb {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(fM))) = kb + 1
dt:
	kc = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < kc {
		goto bd
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = kd
	if kd != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bd:
	be = fM
	ke = b + 80
	fO = fN
	kf = 3
	goto ct
co:
	qz = m.Env.PyObject_GetAttr(m, Y, kq)
	a = m.M
	P = qz
	goto cp
cq:
	ks = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ks {
		goto be
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = kt
	if kt != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
be:
	qA = *(*int32)(unsafe.Add(a, uint32(P)+4))
	qB = m.G27
	if qA == qB {
		goto du
	}
	fR = 0
	bf = P
	ky = b + 84
	kz = -2147483647
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fR
	kA = Fn1566(m, bf, ky, kz)
	a = m.M
	Fn1554(m, fR)
	a = m.M
	kB = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < kB {
		goto bf
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = kC
	if kC != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bf:
	if kA == 0 {
		goto at
	}
	n = kA
	goto m
du:
	fP = *(*int32)(unsafe.Add(a, uint32(P)+8))
	fQ = *(*int32)(unsafe.Add(a, uint32(P)+12))
	ku = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < ku {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(fQ))) = ku + 1
dw:
	kv = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < kv {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(fP))) = kv + 1
dx:
	kw = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < kw {
		goto bg
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = kx
	if kx != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bg:
	fR = fQ
	bf = fP
	ky = b + 80
	kz = 2
	goto dv
cm:
	qE = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(qE)+uint32(_consts[32])))
	qF = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	kE = *(*int32)(unsafe.Add(a, uint32(qF)+72))
	if kE == 0 {
		goto dy
	}
	qG = m.T0[kE].(func(*base.Module, int32, int32) int32)(m, Z, kD)
	a = m.M
	D = qG
dz:
	if D != 0 {
		goto dA
	}
	lQ = c
	lR = e
	lS = Z
	lT = n
	lU = 90
	lV = j
	lW = i
	lX = h
	lY = g
	lZ = f
	goto bQ
dy:
	qH = m.Env.PyObject_GetAttr(m, Z, kD)
	a = m.M
	D = qH
	goto dz
dA:
	kF = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < kF {
		goto bh
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = kG
	if kG != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	kH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = kH
	qI = m.G1
	qJ = *(*int32)(unsafe.Add(a, uint32(qI)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = qJ
	qK = m.G24
	kI = b + 84
	aa = Fn1566(m, qK, kI, -2147483646)
	a = m.M
	if aa == 0 {
		bg = 0
		bG = c
		bH = e
		bI = bg
		bJ = b
		bK = d
		bL = bg
		bM = bg
		bN = n
		bO = 91
		bP = j
		bQ = i
		bR = h
		bS = g
		bT = f
		al = D
		bU = bg
		bV = kH
		bW = bg
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dk
	qL = m.G1
	qM = *(*int32)(unsafe.Add(a, uint32(qL)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = qM
	qN = m.G24
	ah = Fn1566(m, qN, kI, -2147483646)
	a = m.M
	if ah == 0 {
		dl = 0
		bG = c
		bH = e
		bI = aa
		bJ = b
		bK = d
		bL = dl
		bM = dl
		bN = n
		bO = 92
		bP = j
		bQ = i
		bR = h
		bS = g
		bT = f
		al = D
		bU = dl
		bV = dk
		bW = dl
		goto e
	}
	qO = m.G1
	qP = *(*int32)(unsafe.Add(a, uint32(qO)+uint32(_consts[6])))
	ab = Fn1565(m, qP)
	a = m.M
	if ab == 0 {
		dn = 0
		do = dk
		goto l
	}
	qQ = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(qQ)+uint32(_consts[34])))
	qR = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	kK = *(*int32)(unsafe.Add(a, uint32(qR)+72))
	if kK == 0 {
		goto dB
	}
	qS = m.T0[kK].(func(*base.Module, int32, int32) int32)(m, ab, kJ)
	a = m.M
	J = qS
dC:
	if J == 0 {
		dn = ab
		do = dk
		goto l
	}
	kL = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < kL {
		goto bi
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = kM
	if kM != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	kN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = kN
	qU = m.G1
	qV = *(*int32)(unsafe.Add(a, uint32(qU)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = qV
	qW = m.G24
	bh = Fn1566(m, qW, b+84, -2147483646)
	a = m.M
	if bh != 0 {
		goto dD
	}
	dn = kN
	do = J
	goto l
dB:
	qT = m.Env.PyObject_GetAttr(m, ab, kJ)
	a = m.M
	J = qT
	goto dC
dD:
	qX = *(*int32)(unsafe.Add(a, uint32(J)+4))
	qY = m.G27
	if qX == qY {
		goto dE
	}
	bi = J
	fU = 0
	kS = -2147483647
	kT = b + 84
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fU
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bh
	ay = Fn1566(m, bi, kT, kS)
	a = m.M
	Fn1554(m, fU)
	a = m.M
	kU = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < kU {
		goto bj
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = kV
	if kV != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
bj:
	kW = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < kW {
		goto bk
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = kX
	if kX != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
bk:
	if ay != 0 {
		goto dG
	}
	kY = 0
	dn = kY
	do = kY
	goto l
dE:
	fS = *(*int32)(unsafe.Add(a, uint32(J)+8))
	fT = *(*int32)(unsafe.Add(a, uint32(J)+12))
	kO = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < kO {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(fT))) = kO + 1
dH:
	kP = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < kP {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(fS))) = kP + 1
dI:
	kQ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < kQ {
		goto bl
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = kR
	if kR != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bl:
	bi = fS
	fU = fT
	kS = 2
	kT = b + 80
	goto dF
dG:
	qZ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	q0 = m.G27
	if qZ == q0 {
		goto dJ
	}
	dm = 0
	k3 = b + 80 | 4
	k4 = -2147483648
	az = D
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ay
	q1 = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = q1
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dm
	q2 = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(q2)+uint32(_consts[35])))
	if ai == 0 {
		lg = aa
		lh = dm
		li = ah
		lj = az
		lk = ay
		goto dL
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < k5 {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = k5 + 1
dM:
	aj = m.Env.PyObject_Vectorcall(m, az, k3, k4, ai)
	a = m.M
	Fn1554(m, dm)
	a = m.M
	k6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < k6 {
		goto bm
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = k7
	if k7 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bm:
	k8 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < k8 {
		goto bn
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = k9
	if k9 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bn:
	la = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < la {
		goto bo
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = lb
	if lb != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bo:
	lc = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < lc {
		goto bp
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ld
	if ld != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bp:
	le = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < le {
		goto bq
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = lf
	if lf != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bq:
	if aj != 0 {
		goto ci
	}
	bj = 0
	lg = bj
	lh = bj
	li = bj
	lj = bj
	lk = bj
dL:
	fX = c
	fY = lg
	fZ = lh
	f0 = li
	f1 = n
	f2 = 90
	f3 = j
	f4 = i
	f5 = h
	f6 = g
	f7 = f
	f8 = lj
	f9 = lk
	goto av
dJ:
	fV = *(*int32)(unsafe.Add(a, uint32(D)+8))
	fW = *(*int32)(unsafe.Add(a, uint32(D)+12))
	kZ = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741823 < kZ {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(fW))) = kZ + 1
dN:
	k0 = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < k0 {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(fV))) = k0 + 1
dO:
	k1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < k1 {
		goto br
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = k2
	if k2 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
br:
	dm = fW
	k3 = b + 80
	k4 = 1
	az = fV
	goto dK
au:
	o = c
	p = e
	q = b
	r = d
	s = aj
	t = n
	u = 97
	v = j
	w = i
	x = h
	y = g
	z = f
	goto a
cj:
	q8 = m.Env.PyObject_GetAttr(m, ac, ll)
	a = m.M
	F = q8
	goto ck
cl:
	ln = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ln {
		goto bs
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = lo
	if lo != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bs:
	q9 = m.G1
	ra = *(*int32)(unsafe.Add(a, uint32(q9)+uint32(_consts[6])))
	ad = Fn1565(m, ra)
	a = m.M
	if ad == 0 {
		goto bt
	}
	rb = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[36])))
	rc = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	lq = *(*int32)(unsafe.Add(a, uint32(rc)+72))
	if lq == 0 {
		goto dP
	}
	rd = m.T0[lq].(func(*base.Module, int32, int32) int32)(m, ad, lp)
	a = m.M
	Q = rd
dQ:
	if Q != 0 {
		goto dR
	}
	lr = 0
	mf = c
	mg = e
	mh = ad
	mi = b
	mj = d
	mk = aj
	ml = lr
	mm = n
	mn = 97
	mo = j
	mp = i
	mq = h
	mr = g
	ms = f
	mt = F
	mu = lr
	goto bS
bt:
	lN = 0
	er = lN
	es = c
	et = e
	eu = b
	ev = d
	ew = aj
	ex = n
	ey = 97
	ez = j
	eA = i
	eB = h
	eC = g
	eD = f
	eE = F
	eF = lN
	goto bW
dP:
	re = m.Env.PyObject_GetAttr(m, ad, lp)
	a = m.M
	Q = re
	goto dQ
dR:
	ls = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ls {
		goto bu
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = lt
	if lt != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bu:
	rf = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	rg = m.G27
	if rf == rg {
		goto dS
	}
	bk = Q
	gd = 0
	ly = b + 84
	lz = -2147483647
dT:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gd
	bl = Fn1566(m, bk, ly, lz)
	a = m.M
	Fn1554(m, gd)
	a = m.M
	lA = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < lA {
		goto bv
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = lB
	if lB != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bv:
	if bl == 0 {
		goto bt
	}
	rh = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ri = m.G27
	if rh == ri {
		goto dU
	}
	gg = 0
	lG = b + 84
	lH = -2147483646
	bm = F
dV:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gg
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bl
	lI = Fn1566(m, bm, lG, lH)
	a = m.M
	Fn1554(m, gg)
	a = m.M
	lJ = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < lJ {
		goto bw
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = lK
	if lK != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bw:
	lL = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < lL {
		goto bx
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = lM
	if lM != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
bx:
	if lI == 0 {
		goto au
	}
	dt = c
	du = lI
	dv = aj
	dw = n
	dx = j
	dy = i
	dz = h
	dA = g
	dB = f
	goto i
dS:
	gb = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	gc = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	lu = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < lu {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(gc))) = lu + 1
dW:
	lv = *(*int32)(unsafe.Add(a, uint32(gb)))
	if 1073741823 < lv {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(gb))) = lv + 1
dX:
	lw = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < lw {
		goto by
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = lx
	if lx != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
by:
	bk = gb
	gd = gc
	ly = b + 80
	lz = 2
	goto dT
dU:
	ge = *(*int32)(unsafe.Add(a, uint32(F)+8))
	gf = *(*int32)(unsafe.Add(a, uint32(F)+12))
	lC = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < lC {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(gf))) = lC + 1
dY:
	lD = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1073741823 < lD {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(ge))) = lD + 1
dZ:
	lE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < lE {
		goto bz
	}
	lF = lE + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = lF
	if lF != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bz:
	gg = gf
	lG = b + 80
	lH = 3
	bm = ge
	goto dV
}
func Fn4046(m *base.Module, l0 int32) int32 {
	a := m.M
	var hw, k, hx, ch, hy, hz, hA, ci, cj, bh, bx, ck, cl, cm, cn, co int32
	var cp, by, hB, hC, hD, hE, bz, cq, bA, cr, hF, cs, bB, hG, ct, hH int32
	var cu, cv, cw, cx, cy, cz, cA, bC, v, aV, cB, cC, bD, hI, hJ, aC int32
	var bi, as, hK, hL, cD, cE, hM, cF, cG, bE, aW, hN, hO, bF, bj, bG int32
	var bH, bk, bl, bI, bm, bJ, bK, hP, hQ, cH, cI, bn, hR, bo, cJ, cK int32
	var hS, cL, cM, hT, aD, cN, hU, cO, hV, cP, hW, cQ, hX, cR, hY, cS int32
	var cT, cU, bL, hZ, h0, h1, cV, h2, h3, cW, aX, cX, cY, cZ, c0, h4 int32
	var h5, c1, h6, h7, h8, h9, bM, ia, ib, ic, id, bN, ie, ig, c2, ih int32
	var ii, K, bO, ij, ik, il, l, im, in, c3, aE, bP, c4, io, ip, iq int32
	var c5, c6, bQ, ir, is, it, G, c7, c8, bp, c9, aF, da, iu, iv, iw int32
	var db, dc, aG, dd, ix, iy, iz, de, df, dg, dh, bq, iA, iB, iC, s int32
	var br, di, dj, dk, T, dl, aH, dm, iD, iE, iF, dn, do, aI, dp, iG int32
	var iH, iI, dq, dr, aJ, ds, iJ, iK, iL, dt, du, aK, dv, iM, iN, iO int32
	var dw, dx, dy, dz, bR, iP, iQ, iR, H, dA, dB, bs, dC, aL, dD, iS int32
	var iT, iU, dE, dF, aM, dG, iV, iW, iX, dH, dI, dJ, dK, iY, iZ, I int32
	var i0, i1, i2, i3, dL, dM, dN, dO, dP, dQ, i4, i5, at, dR, i6, dS int32
	var aN, dT, i7, i8, i9, dU, dV, dW, dX, ja, jb, U, jc, dY, jd, dZ int32
	var je, jf, L, d0, d1, jg, jh, V, ji, d2, jj, d3, jk, jl, au, d4 int32
	var d5, W, d6, d7, d8, d9, ea, bS, jm, jn, X, jo, eb, jp, ec, jq int32
	var jr, av, ed, ee, Y, ef, eg, eh, ei, js, jt, Z, ju, ej, jv, ek int32
	var jw, jx, aw, el, em, aO, en, eo, ep, eq, bT, er, jy, jz, jA, es int32
	var et, jB, jC, aa, jD, eu, jE, ev, jF, jG, N, ew, ex, bU, jH, jI int32
	var ab, jJ, ey, jK, ez, jL, jM, ax, eA, eB, ac, eC, eD, eE, eF, eG int32
	var jN, jO, ad, jP, eH, jQ, eI, jR, jS, ay, eJ, eK, aP, eL, eM, eN int32
	var eO, eP, jT, jU, jV, eQ, eR, jW, jX, ae, jY, eS, jZ, eT, j0, j1 int32
	var O, eU, eV, eW, bV, j2, j3, af, j4, eX, j5, eY, j6, j7, az, eZ int32
	var e0, ag, e1, e2, e3, e4, j8, j9, ah, ka, e5, kb, e6, kc, kd, aA int32
	var e7, e8, ai, e9, fa, fb, fc, ke, kf, aj, kg, fd, kh, fe, ki, kj int32
	var aB, ff, fg, aQ, fh, fi, fj, fk, bt, fl, kk, kl, km, fm, fn, kn int32
	var ko, ak, kp, fo, kq, fp, kr, ks, al, fq, fr, kt, ku, aR, aS, fs int32
	var ft, fu, fv, fw, fx, kv, kw, kx, fy, fz, fA, t, aY, ky, kz, kA int32
	var fB, kB, kC, kD, fC, kE, kF, kG, fD, kH, kI, kJ, fE, fF, kK, kL int32
	var kM, fG, fH, fI, x, bu, kN, kO, kP, fJ, kQ, kR, kS, fK, kT, kU int32
	var kV, fL, fM, kW, kX, kY, fN, fO, fP, u, aZ, kZ, k0, k1, fQ, k2 int32
	var k3, k4, fR, k5, k6, k7, fS, k8, k9, la, fT, fU, lb, lc, ld, fV int32
	var fW, y, fX, bW, fY, le, lf, lg, bX, fZ, lh, li, lj, a0, lk, ll int32
	var lm, ln, am, lo, a1, f0, f1, lp, lq, lr, f2, f3, z, f4, bY, f5 int32
	var ls, lt, lu, bZ, f6, lv, lw, lx, a2, ly, lz, lA, lB, an, lC, a3 int32
	var f7, f8, lD, lE, lF, f9, ga, A, gb, b0, gc, lG, lH, lI, b1, gd int32
	var lJ, lK, lL, a4, lM, lN, lO, lP, ao, lQ, a5, ge, gf, lR, lS, lT int32
	var gg, gh, B, gi, b2, gj, lU, lV, lW, b3, gk, lX, lY, lZ, a6, l1 int32
	var l2, l3, l4, ap, l5, a7, gl, gm, l6, l7, l8, gn, gp, C, gq, b4 int32
	var gr, l9, ma, mb, b5, gs, mc, md, me, a8, mf, mg, mh, mi, aq, mj int32
	var a9, gt, gu, mk, ml, mm, gv, gw, D, gx, b6, gy, mn, mo, mp, b7 int32
	var gz, mq, mr, ms, ba, mt, mu, mv, mw, ar, mx, bb, gA, gB, my, mz int32
	var mA, gC, gD, w, gE, bv, gF, mB, mC, mD, gG, gH, mE, mF, mG, b8 int32
	var gI, mH, mI, mJ, bc, mK, mL, mM, mN, P, mO, mP, b9, gJ, bd, gK int32
	var gL, mQ, mR, mS, gM, gN, q, gO, J, mT, mU, mV, mW, gP, mX, mY int32
	var mZ, m0, ca, m1, m2, m3, m4, r, gQ, gR, m5, m6, m7, gS, gT, m8 int32
	var m9, na, gU, gV, nb, nc, nd, gW, gX, ne, nf, ng, gY, nh, ni, nj int32
	var be, nk, nl, nm, nn, Q, no, gZ, g0, g1, g2, g3, g4, g5, np, nq int32
	var nr, g6, g7, ns, nt, aT, g8, nu, nv, nw, g9, ha, aU, hb, nx, ny int32
	var nz, hc, hd, R, S, n, o, p, g, h, i, j, he, hf, b, c int32
	var d, hg, hh, bf, bg, E, F, hi, hj, hk, cb, cc, hl, hm, nA, nB int32
	var nC, cd, ce, hn, ho, hp, hq, e, f, nD, hr, nE, nF, cf, hs, bw int32
	var nG, ht, hu, nH, nI, nJ, nK, nL, nM, hv, cg int32
	var nN int64
	_, _, _, _, _, _, _, _, _ = hF, lo, lC, lQ, l5, mj, mx, mO, no
	hw = m.G0
	k = hw - 256
	m.G0 = k
	hx = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[37])))
	if ch == 0 {
		goto aL
	}
	if ch != l0 {
		goto aM
	}
	cg = 0
t:
	m.G0 = k + 256
	return cg
aL:
	ci = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ci {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ci + 1
aN:
	cj = m.G1
	*(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[37]))) = l0
	bh = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[38]))) = bh
	bx = 0
	if bh != 0 {
		goto aO
	}
	e = bx
	f = 1
a:
	nD = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[37])))
	if hr == 0 {
		goto aP
	}
	nE = m.G1
	nF = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[38])))
	if e^1|base.B2i32(nF == 0) != 0 {
		bw = hr
		goto aQ
	}
	cf = m.G1
	Fn4056(m, cf+20291, f, cf+1758)
	a = m.M
	hs = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[37])))
	if hs == 0 {
		goto g
	}
	bw = hs
aQ:
	nG = m.G1
	*(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[37]))) = 0
	ht = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ht {
		goto g
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = hu
	if hu != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
g:
	nL = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[37])))
	if nM != 0 {
		goto aR
	}
	hv = -1
aS:
	cg = hv
	goto t
aM:
	hy = m.G1
	hz = m.G6
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	m.Env.PyErr_SetString(m, hA, hy+117459)
	a = m.M
	cg = -1
	goto t
aO:
	ck = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ck {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = ck + 1
aT:
	cl = m.G1
	cm = m.Env.PyImport_AddModuleRef(m, cl+19450)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[39]))) = cm
	if cm == 0 {
		e = bx
		f = 1
		goto a
	}
	cn = m.G1
	co = m.Env.PyImport_AddModuleRef(m, cn+62459)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[40]))) = co
	if co == 0 {
		e = bx
		f = 1
		goto a
	}
	cp = 0
	by = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[37])))
	hC = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[39])))
	hD = m.Env.PyObject_SetAttrString(m, hB, by+93996, hC)
	a = m.M
	if !(cp <= hD) {
		e = cp
		f = 1
		goto a
	}
	hE = m.G7
	bz = *(*int32)(unsafe.Add(a, uint32(hE)))
	if bz&-65536 == 51314688 {
		goto aU
	}
	cq = 16
	*(*int32)(unsafe.Add(a, uint32(k+32))) = int32(uint32(bz) >> 24)
	*(*int32)(unsafe.Add(a, uint32(k+36))) = int32(uint32(bz)>>(uint(cq)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = 64424509443
	bA = m.G1
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = bA + 20296
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = bA + 53884
	cr = k + 48
	hF = m.Env.PyOS_snprintf(m, cr, int32(200), bA+71310, k+cq)
	a = m.M
	cs = 1
	bB = 0
	hG = m.Env.PyErr_WarnEx(m, bB, cr, cs)
	a = m.M
	if hG < bB {
		e = bB
		f = cs
		goto a
	}
aU:
	ct = 0
	hH = m.G1
	cu = m.Env.PyTuple_New(m, ct)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[41]))) = cu
	if cu == 0 {
		e = ct
		f = 1
		goto a
	}
	cv = 0
	cw = m.G1
	cx = m.Env.PyBytes_FromStringAndSize(m, cw+122704, cv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[42]))) = cx
	if cx == 0 {
		e = cv
		f = 1
		goto a
	}
	cy = 0
	cz = m.G1
	cA = m.Env.PyUnicode_FromStringAndSize(m, cz+122704, cy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[43]))) = cA
	if cA == 0 {
		e = cy
		f = 1
		goto a
	}
	bC = 0
	v = m.Env.PyBytes_FromStringAndSize(m, bC, int32(2170))
	a = m.M
	if v == bC {
		e = bC
		f = 1
		goto a
	}
	aV = v + 16
	cB = 0
	cC = cB
	bD = cB
aV:
	hI = m.G1
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(hI+294032+bD))))
	aC = cC
	bi = hJ | 65280
	as = bD + 1
aW:
	if bi&1 == 0 {
		goto aX
	}
	hK = m.G1
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(hK+294032+as))))
	*(*uint8)(unsafe.Add(a, uint32(aV+aC))) = uint8(hL)
	cD = 1
	bk = aC + cD
	bl = as + cD
aY:
	if 2170 <= uint32(bk) {
		goto aZ
	}
	if bi&512 == 0 {
		cC = bk
		bD = bl
		goto aV
	}
	aC = bk
	bi = int32(uint32(bi) >> 1)
	as = bl
	goto aW
aZ:
	if bl != 1484 {
		goto a0
	}
	bI = 0
	bm = bI
	bJ = bI
	bK = bI
a1:
	hP = m.G1
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(hP+293552+bm))))
	cH = hQ & 127
	cI = 0
	bn = m.Env.PyUnicode_DecodeUTF8(m, aV+bJ, cH, cI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = bn
	if bn == cI {
		bo = bn
		goto u
	}
	if uint32(bK) < 21 {
		bo = bn
		goto u
	}
	m.Env.PyUnicode_InternInPlace(m, k+48)
	a = m.M
	hR = *(*int32)(unsafe.Add(a, uint32(k)+48))
	bo = hR
u:
	if bo != 0 {
		goto a2
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cJ {
		goto k
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cK
	if cK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	e = 0
	f = 1
	goto a
aX:
	cE = as + 2
	hM = m.G1
	cF = hM + 294032 + as
	cG = int32(*(*int8)(unsafe.Add(a, uint32(cF))))
	bE = cG & 255
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(cF+1))))
	if cG <= -1 {
		goto a3
	}
	bF = cE
	bj = aW
	bG = bE
v:
	bH = bj + 3
	if bH == 0 {
		goto a4
	}
	base.MemoryCopy(m, aV+aC, aV+(aC-(bG+bj))+-3, bH)
a4:
	bk = bH + aC
	bl = bF
	goto aY
a3:
	if !(base.I32_extend8_s(aW) < 0) {
		bF = cE
		bj = aW & 31
		bG = aW<<2&384 + bE
		goto v
	}
	hN = m.G1
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(hN+294032+as+2))))
	bF = as + 3
	bj = hO
	bG = aW<<7&16256 + bE
	goto v
w:
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	e = hp
	f = hq
	goto a
a0:
	nA = m.G1
	nB = m.G6
	nC = *(*int32)(unsafe.Add(a, uint32(nB)))
	m.Env.PyErr_SetString(m, nC, nA+70322)
	a = m.M
	cd = 1
	ce = 0
	hn = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hn {
		e = ce
		f = cd
		goto a
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ho
	if ho != 0 {
		e = ce
		f = cd
		goto a
	}
	hp = ce
	hq = cd
	goto w
a5:
	hT = m.G1
	aD = aV + cL
	cN = m.Env.PyBytes_FromStringAndSize(m, aD, int32(140))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[44]))) = cN
	if cN == 0 {
		goto i
	}
	hU = m.G1
	cO = m.Env.PyBytes_FromStringAndSize(m, aD+140, int32(21))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[45]))) = cO
	if cO == 0 {
		goto i
	}
	hV = m.G1
	cP = m.Env.PyBytes_FromStringAndSize(m, aD+161, int32(21))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[46]))) = cP
	if cP == 0 {
		goto i
	}
	hW = m.G1
	cQ = m.Env.PyBytes_FromStringAndSize(m, aD+182, int32(22))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[47]))) = cQ
	if cQ == 0 {
		goto i
	}
	hX = m.G1
	cR = m.Env.PyBytes_FromStringAndSize(m, aD+204, int32(100))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[48]))) = cR
	if cR == 0 {
		goto i
	}
	hY = m.G1
	cS = m.Env.PyBytes_FromStringAndSize(m, aD+304, int32(241))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[49]))) = cS
	if cS == 0 {
		goto i
	}
	cT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cT {
		goto x
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cU
	if cU != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
x:
	bL = 132
a6:
	hZ = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ+932084+bL)))
	h1 = m.Env.PyObject_Hash(m, h0)
	a = m.M
	if h1 == -1 {
		goto k
	}
	cV = bL + 4
	if cV != 628 {
		bL = cV
		goto a6
	}
	h2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h2 != 0 {
		goto e
	}
	h3 = m.G8
	*(*int32)(unsafe.Add(a, uint32(k))) = h3
	cW = 1
	aX = m.Env.PyTuple_Pack(m, cW, k)
	a = m.M
	if aX == 0 {
		goto a7
	}
	cX = m.G1
	cY = Fn4047(m, 0, cX+788016, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[50]))) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cZ {
		c1 = cY
		goto a8
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = c0
	if c0 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
a9:
	h4 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[50])))
	c1 = h5
a8:
	if c1 != 0 {
		goto y
	}
a7:
	h6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h6 == 0 {
		goto y
	}
	e = cW
	f = 1
	goto a
a2:
	hS = m.G1
	*(*int32)(unsafe.Add(a, uint32(hS+932084+bm+132))) = bo
	cL = bJ + cH
	cM = bK + 1
	if cM != 118 {
		bm = bm + 4
		bJ = cL
		bK = cM
		goto a1
	}
	goto a5
i:
	cb = 1
	cc = 0
	hl = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hl {
		e = cc
		f = cb
		goto a
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hm
	if hm == 0 {
		hp = cc
		hq = cb
		goto w
	}
	e = cc
	f = cb
	goto a
e:
	hk = 1
	e = hk
	f = hk
	goto a
y:
	h7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h7 != 0 {
		goto e
	}
	h8 = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[51])))
	if h9 == 0 {
		goto ba
	}
	bM = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[37])))
	ib = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[52])))
	ic = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[53])))
	id = m.Env.PyObject_SetAttr(m, ia, ib, ic)
	a = m.M
	if id < 0 {
		goto e
	}
ba:
	bN = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bN == 0 {
		goto e
	}
	ie = m.G1
	ig = m.Env.PyDict_GetItemString(m, bN, ie+20296)
	a = m.M
	if ig != 0 {
		goto bb
	}
	c2 = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[37])))
	ii = m.Env.PyDict_SetItemString(m, bN, c2+20296, ih)
	a = m.M
	if ii < 0 {
		goto e
	}
bb:
	K = m.G1
	bO = m.G9
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[54]))) = bO
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[55]))) = bO
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[56]))) = bO
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[57]))) = K + 932684
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[58]))) = K + 932580
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[59]))) = K + 932532
	ij = Fn4048(m)
	a = m.M
	if ij < 0 {
		goto e
	}
	ik = Fn4049(m)
	a = m.M
	if ik < 0 {
		goto e
	}
	il = Fn4050(m)
	a = m.M
	if il < 0 {
		goto e
	}
	l = 1
	im = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[60])))
	c3 = 0
	aE = Fn4051(m, in, c3, c3)
	a = m.M
	if aE == 0 {
		e = l
		f = 3
		goto a
	}
	bP = 0
	c4 = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[38])))
	ip = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[60])))
	iq = m.Env.PyDict_SetItem(m, io, ip, aE)
	a = m.M
	if bP <= iq {
		goto bc
	}
	n = aE
	o = 3
	p = bP
d:
	g = n
	h = o
	i = p
	j = 0
c:
	he = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < he {
		goto z
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = hf
	if hf != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	if j == 0 {
		bf = h
		bg = i
		goto l
	}
	b = h
	c = i
	d = j
b:
	hg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hg {
		bf = b
		bg = c
		goto l
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hh
	if hh != 0 {
		bf = b
		bg = c
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	bf = b
	bg = c
l:
	if bg == 0 {
		e = l
		f = bf
		goto a
	}
	E = bf
	F = bg
h:
	hi = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hi {
		e = l
		f = E
		goto a
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hj
	if hj != 0 {
		e = l
		f = E
		goto a
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	e = l
	f = E
	goto a
bc:
	c5 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < c5 {
		goto A
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = c6
	if c6 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
A:
	bQ = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = ir
	is = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = is
	it = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[63])))
	G = Fn4051(m, it, k+48, 2)
	a = m.M
	if G == 0 {
		e = l
		f = 4
		goto a
	}
	c7 = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[62])))
	bp = 4
	c9 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[61])))
	aF = Fn4052(m, G, c9)
	a = m.M
	if aF == 0 {
		n = G
		o = bp
		p = bP
		goto d
	}
	da = 0
	iu = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[38])))
	iw = m.Env.PyDict_SetItem(m, iv, c9, aF)
	a = m.M
	if iw < da {
		g = G
		h = bp
		i = da
		j = aF
		goto c
	}
	db = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < db {
		goto B
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dc
	if dc != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
B:
	aG = Fn4052(m, G, c8)
	a = m.M
	if aG == 0 {
		R = G
		S = bp
		goto f
	}
	dd = 0
	ix = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[38])))
	iz = m.Env.PyDict_SetItem(m, iy, c8, aG)
	a = m.M
	if iz < dd {
		g = G
		h = bp
		i = dd
		j = aG
		goto c
	}
	de = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < de {
		goto C
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = df
	if df != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
C:
	dg = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dg {
		goto D
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dh
	if dh != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
D:
	bq = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = iA
	iB = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = iB
	nN = *(*int64)(unsafe.Add(a, uint32(bq)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(k)+56)) = nN
	iC = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[67])))
	s = Fn4051(m, iC, k+48, 4)
	a = m.M
	if s != 0 {
		goto bd
	}
	e = l
	f = 5
	goto a
f:
	n = R
	o = S
	p = 0
	goto d
bd:
	br = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[68])))
	dj = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[66])))
	dk = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[65])))
	T = 5
	dl = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[64])))
	aH = Fn4052(m, s, dl)
	a = m.M
	if aH == 0 {
		R = s
		S = T
		goto f
	}
	dm = 0
	iD = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[38])))
	iF = m.Env.PyDict_SetItem(m, iE, dl, aH)
	a = m.M
	if iF < dm {
		g = s
		h = T
		i = dm
		j = aH
		goto c
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dn {
		goto E
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = do
	if do != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
E:
	aI = Fn4052(m, s, dk)
	a = m.M
	if aI == 0 {
		R = s
		S = T
		goto f
	}
	dp = 0
	iG = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[38])))
	iI = m.Env.PyDict_SetItem(m, iH, dk, aI)
	a = m.M
	if iI < dp {
		g = s
		h = T
		i = dp
		j = aI
		goto c
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dq {
		goto F
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dr
	if dr != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
F:
	aJ = Fn4052(m, s, dj)
	a = m.M
	if aJ == 0 {
		R = s
		S = T
		goto f
	}
	ds = 0
	iJ = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[38])))
	iL = m.Env.PyDict_SetItem(m, iK, dj, aJ)
	a = m.M
	if iL < ds {
		g = s
		h = T
		i = ds
		j = aJ
		goto c
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dt {
		goto G
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = du
	if du != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
G:
	aK = Fn4052(m, s, di)
	a = m.M
	if aK == 0 {
		R = s
		S = T
		goto f
	}
	dv = 0
	iM = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[38])))
	iO = m.Env.PyDict_SetItem(m, iN, di, aK)
	a = m.M
	if iO < dv {
		g = s
		h = T
		i = dv
		j = aK
		goto c
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dw {
		goto H
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dx
	if dx != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
H:
	dy = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dy {
		goto I
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dz
	if dz != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
I:
	bR = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = iP
	iQ = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = iQ
	iR = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[71])))
	H = Fn4051(m, iR, k+48, 2)
	a = m.M
	if H == 0 {
		e = l
		f = 7
		goto a
	}
	dA = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[70])))
	bs = 7
	dC = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[69])))
	aL = Fn4052(m, H, dC)
	a = m.M
	if aL == 0 {
		R = H
		S = bs
		goto f
	}
	dD = 0
	iS = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[38])))
	iU = m.Env.PyDict_SetItem(m, iT, dC, aL)
	a = m.M
	if iU < dD {
		g = H
		h = bs
		i = dD
		j = aL
		goto c
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dE {
		goto J
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dF
	if dF != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
J:
	aM = Fn4052(m, H, dB)
	a = m.M
	if aM == 0 {
		R = H
		S = bs
		goto f
	}
	dG = 0
	iV = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[38])))
	iX = m.Env.PyDict_SetItem(m, iW, dB, aM)
	a = m.M
	if iX < dG {
		g = H
		h = bs
		i = dG
		j = aM
		goto c
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dH {
		goto K
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dI
	if dI != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
K:
	dJ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dJ {
		goto L
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dK
	if dK != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
L:
	iY = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[64])))
	I = Fn4053(m, iZ)
	a = m.M
	if I == 0 {
		e = l
		f = 9
		goto a
	}
	i0 = m.G22
	if I == i0 {
		goto M
	}
	i1 = m.G21
	if I == i1 {
		goto M
	}
	i2 = m.G5
	if I != i2 {
		goto be
	}
M:
	i3 = m.G22
	dN = base.B2i32(I == i3)
bf:
	dO = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dO {
		goto N
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dP
	if dP != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
N:
	if dN == 0 {
		goto j
	}
	dQ = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = i4
	i5 = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[73])))
	at = Fn4051(m, i5, k+48, 1)
	a = m.M
	if at != 0 {
		goto bg
	}
	e = 1
	f = 10
	goto a
be:
	dL = 0
	dM = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	if dL <= dM {
		dN = dM
		goto bf
	}
	n = I
	o = 9
	p = dL
	goto d
j:
	ja = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[70])))
	U = Fn4053(m, jb)
	a = m.M
	if U != 0 {
		goto bh
	}
	e = l
	f = 13
	goto a
bg:
	dR = 10
	i6 = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[72])))
	aN = Fn4052(m, at, dS)
	a = m.M
	if aN == 0 {
		R = at
		S = dR
		goto f
	}
	dT = 0
	i7 = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[38])))
	i9 = m.Env.PyDict_SetItem(m, i8, dS, aN)
	a = m.M
	if i9 < dT {
		g = at
		h = dR
		i = dT
		j = aN
		goto c
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dU {
		goto O
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dV
	if dV != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
O:
	dW = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dW {
		goto j
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dX
	if dX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	goto j
bh:
	jc = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[74])))
	jd = *(*int32)(unsafe.Add(a, uint32(U)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(jd)+72))
	if dZ == 0 {
		goto bi
	}
	je = m.T0[dZ].(func(*base.Module, int32, int32) int32)(m, U, dY)
	a = m.M
	L = je
bj:
	if L != 0 {
		goto bk
	}
	n = U
	o = 13
	p = 0
	goto d
bi:
	jf = m.Env.PyObject_GetAttr(m, U, dY)
	a = m.M
	L = jf
	goto bj
bk:
	d0 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < d0 {
		goto P
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = d1
	if d1 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
P:
	jg = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[70])))
	V = Fn4053(m, jh)
	a = m.M
	if V == 0 {
		b = 14
		c = 0
		d = L
		goto b
	}
	ji = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[75])))
	jj = *(*int32)(unsafe.Add(a, uint32(V)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(jj)+72))
	if d3 == 0 {
		goto bl
	}
	jk = m.T0[d3].(func(*base.Module, int32, int32) int32)(m, V, d2)
	a = m.M
	au = jk
bm:
	if au != 0 {
		goto bn
	}
	g = V
	h = 14
	i = 0
	j = L
	goto c
bl:
	jl = m.Env.PyObject_GetAttr(m, V, d2)
	a = m.M
	au = jl
	goto bm
bn:
	d4 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < d4 {
		goto Q
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = d5
	if d5 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
Q:
	W = Fn4054(m, L, au)
	a = m.M
	if W == 0 {
		b = 14
		c = au
		d = L
		goto b
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < d6 {
		goto R
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = d7
	if d7 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
R:
	d8 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < d8 {
		goto S
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = d9
	if d9 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
S:
	ea = 0
	bS = 15
	jm = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[70])))
	X = Fn4053(m, jn)
	a = m.M
	if X == 0 {
		g = W
		h = bS
		i = 0
		j = ea
		goto c
	}
	jo = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[76])))
	jp = *(*int32)(unsafe.Add(a, uint32(X)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(jp)+72))
	if ec == 0 {
		goto bo
	}
	jq = m.T0[ec].(func(*base.Module, int32, int32) int32)(m, X, eb)
	a = m.M
	av = jq
bp:
	if av == 0 {
		g = W
		h = bS
		i = X
		j = ea
		goto c
	}
	ed = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ed {
		goto T
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ee
	if ee != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
T:
	Y = Fn4054(m, W, av)
	a = m.M
	if Y != 0 {
		goto bq
	}
	g = W
	h = bS
	i = 0
	j = av
	goto c
bo:
	jr = m.Env.PyObject_GetAttr(m, X, eb)
	a = m.M
	av = jr
	goto bp
bq:
	ef = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ef {
		goto U
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eg
	if eg != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
U:
	eh = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eh {
		goto V
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ei
	if ei != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
V:
	js = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[70])))
	Z = Fn4053(m, jt)
	a = m.M
	if Z == 0 {
		E = 16
		F = Y
		goto h
	}
	ju = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[77])))
	jv = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(jv)+72))
	if ek == 0 {
		goto br
	}
	jw = m.T0[ek].(func(*base.Module, int32, int32) int32)(m, Z, ej)
	a = m.M
	aw = jw
bs:
	if aw != 0 {
		goto bt
	}
	b = 16
	c = Y
	d = Z
	goto b
br:
	jx = m.Env.PyObject_GetAttr(m, Z, ej)
	a = m.M
	aw = jx
	goto bs
bt:
	el = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < el {
		goto W
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = em
	if em != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
W:
	aO = Fn4054(m, Y, aw)
	a = m.M
	if aO == 0 {
		n = aw
		o = 16
		p = Y
		goto d
	}
	en = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < en {
		goto X
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eo
	if eo != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
X:
	ep = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ep {
		goto Y
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eq
	if eq != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
Y:
	bT = 0
	er = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[38])))
	jz = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[78])))
	jA = m.Env.PyDict_SetItem(m, jy, jz, aO)
	a = m.M
	if !(bT <= jA) {
		b = 12
		c = bT
		d = aO
		goto b
	}
	es = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < es {
		goto Z
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = et
	if et != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
Z:
	jB = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[70])))
	aa = Fn4053(m, jC)
	a = m.M
	if aa == 0 {
		e = l
		f = 21
		goto a
	}
	jD = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[74])))
	jE = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(jE)+72))
	if ev == 0 {
		goto bu
	}
	jF = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, aa, eu)
	a = m.M
	N = jF
bv:
	if N != 0 {
		goto bw
	}
	b = 21
	c = bT
	d = aa
	goto b
bu:
	jG = m.Env.PyObject_GetAttr(m, aa, eu)
	a = m.M
	N = jG
	goto bv
bw:
	ew = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ew {
		goto aa
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ex
	if ex != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aa:
	bU = 22
	jH = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[70])))
	ab = Fn4053(m, jI)
	a = m.M
	if ab == 0 {
		R = N
		S = bU
		goto f
	}
	jJ = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[75])))
	jK = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(jK)+72))
	if ez == 0 {
		goto bx
	}
	jL = m.T0[ez].(func(*base.Module, int32, int32) int32)(m, ab, ey)
	a = m.M
	ax = jL
by:
	if ax != 0 {
		goto bz
	}
	g = N
	h = bU
	i = 0
	j = ab
	goto c
bx:
	jM = m.Env.PyObject_GetAttr(m, ab, ey)
	a = m.M
	ax = jM
	goto by
bz:
	eA = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eA {
		goto ab
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eB
	if eB != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ab:
	ac = Fn4054(m, N, ax)
	a = m.M
	if ac == 0 {
		n = N
		o = bU
		p = ax
		goto d
	}
	eC = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eC {
		goto ac
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eD
	if eD != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ac:
	eE = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eE {
		goto ad
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = eF
	if eF != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ad:
	eG = 23
	jN = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[70])))
	ad = Fn4053(m, jO)
	a = m.M
	if ad == 0 {
		b = eG
		c = 0
		d = ac
		goto b
	}
	jP = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[76])))
	jQ = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(jQ)+72))
	if eI == 0 {
		goto bA
	}
	jR = m.T0[eI].(func(*base.Module, int32, int32) int32)(m, ad, eH)
	a = m.M
	ay = jR
bB:
	if ay == 0 {
		b = eG
		c = ad
		d = ac
		goto b
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eJ {
		goto ae
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eK
	if eK != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ae:
	aP = Fn4054(m, ac, ay)
	a = m.M
	if aP != 0 {
		goto bC
	}
	g = ay
	h = 23
	i = 0
	j = ac
	goto c
bA:
	jS = m.Env.PyObject_GetAttr(m, ad, eH)
	a = m.M
	ay = jS
	goto bB
bC:
	eL = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eL {
		goto af
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eM
	if eM != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
af:
	eN = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eN {
		goto ag
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eO
	if eO != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ag:
	eP = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[38])))
	jU = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[79])))
	jV = m.Env.PyDict_SetItem(m, jT, jU, aP)
	a = m.M
	if !(0 <= jV) {
		E = 20
		F = aP
		goto h
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eQ {
		goto ah
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eR
	if eR != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
ah:
	jW = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[70])))
	ae = Fn4053(m, jX)
	a = m.M
	if ae == 0 {
		e = l
		f = 28
		goto a
	}
	jY = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[80])))
	jZ = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(jZ)+72))
	if eT == 0 {
		goto bD
	}
	j0 = m.T0[eT].(func(*base.Module, int32, int32) int32)(m, ae, eS)
	a = m.M
	O = j0
bE:
	if O != 0 {
		goto bF
	}
	E = 28
	F = ae
	goto h
bD:
	j1 = m.Env.PyObject_GetAttr(m, ae, eS)
	a = m.M
	O = j1
	goto bE
bF:
	eU = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eU {
		goto ai
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = eV
	if eV != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ai:
	eW = 0
	bV = 28
	j2 = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[70])))
	af = Fn4053(m, j3)
	a = m.M
	if af == 0 {
		g = O
		h = bV
		i = 0
		j = eW
		goto c
	}
	j4 = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[81])))
	j5 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(j5)+72))
	if eY == 0 {
		goto bG
	}
	j6 = m.T0[eY].(func(*base.Module, int32, int32) int32)(m, af, eX)
	a = m.M
	az = j6
bH:
	if az == 0 {
		g = O
		h = bV
		i = af
		j = eW
		goto c
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eZ {
		goto aj
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = e0
	if e0 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aj:
	ag = Fn4054(m, O, az)
	a = m.M
	if ag != 0 {
		goto bI
	}
	g = O
	h = bV
	i = 0
	j = az
	goto c
bG:
	j7 = m.Env.PyObject_GetAttr(m, af, eX)
	a = m.M
	az = j7
	goto bH
bI:
	e1 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < e1 {
		goto ak
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = e2
	if e2 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ak:
	e3 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < e3 {
		goto al
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = e4
	if e4 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
al:
	j8 = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[70])))
	ah = Fn4053(m, j9)
	a = m.M
	if ah == 0 {
		E = 28
		F = ag
		goto h
	}
	ka = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[82])))
	kb = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(kb)+72))
	if e6 == 0 {
		goto bJ
	}
	kc = m.T0[e6].(func(*base.Module, int32, int32) int32)(m, ah, e5)
	a = m.M
	aA = kc
bK:
	if aA != 0 {
		goto bL
	}
	b = 28
	c = ag
	d = ah
	goto b
bJ:
	kd = m.Env.PyObject_GetAttr(m, ah, e5)
	a = m.M
	aA = kd
	goto bK
bL:
	e7 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < e7 {
		goto am
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = e8
	if e8 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
am:
	ai = Fn4054(m, ag, aA)
	a = m.M
	if ai == 0 {
		n = aA
		o = 28
		p = ag
		goto d
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < e9 {
		goto an
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fa
	if fa != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
an:
	fb = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fb {
		goto ao
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fc
	if fc != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ao:
	ke = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[70])))
	aj = Fn4053(m, kf)
	a = m.M
	if aj == 0 {
		b = 28
		c = 0
		d = ai
		goto b
	}
	kg = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[83])))
	kh = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(kh)+72))
	if fe == 0 {
		goto bM
	}
	ki = m.T0[fe].(func(*base.Module, int32, int32) int32)(m, aj, fd)
	a = m.M
	aB = ki
bN:
	if aB != 0 {
		goto bO
	}
	g = aj
	h = 28
	i = 0
	j = ai
	goto c
bM:
	kj = m.Env.PyObject_GetAttr(m, aj, fd)
	a = m.M
	aB = kj
	goto bN
bO:
	ff = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ff {
		goto ap
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fg
	if fg != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ap:
	aQ = Fn4054(m, ai, aB)
	a = m.M
	if aQ == 0 {
		b = 28
		c = aB
		d = ai
		goto b
	}
	fh = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fh {
		goto aq
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fi
	if fi != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aq:
	fj = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fj {
		goto ar
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fk
	if fk != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ar:
	bt = 0
	fl = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[38])))
	kl = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[84])))
	km = m.Env.PyDict_SetItem(m, kk, kl, aQ)
	a = m.M
	if !(bt <= km) {
		g = aQ
		h = 27
		i = 0
		j = bt
		goto c
	}
	fm = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fm {
		goto as
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fn
	if fn != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
as:
	kn = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[70])))
	ak = Fn4053(m, ko)
	a = m.M
	if ak == 0 {
		e = l
		f = 31
		goto a
	}
	kp = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[69])))
	kq = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(kq)+72))
	if fp == 0 {
		goto bP
	}
	kr = m.T0[fp].(func(*base.Module, int32, int32) int32)(m, ak, fo)
	a = m.M
	al = kr
bQ:
	if al != 0 {
		goto bR
	}
	g = ak
	h = 31
	i = 0
	j = bt
	goto c
bP:
	ks = m.Env.PyObject_GetAttr(m, ak, fo)
	a = m.M
	al = ks
	goto bQ
bR:
	fq = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fq {
		goto at
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fr
	if fr != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
at:
	kt = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[84])))
	aR = Fn4053(m, ku)
	a = m.M
	if aR == 0 {
		E = 31
		F = al
		goto h
	}
	aS = Fn4054(m, al, aR)
	a = m.M
	if aS == 0 {
		g = aR
		h = 31
		i = al
		j = bt
		goto c
	}
	fs = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fs {
		goto au
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ft
	if ft != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
au:
	fu = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fu {
		goto av
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fv
	if fv != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
av:
	fw = 0
	fx = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[38])))
	kw = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[85])))
	kx = m.Env.PyDict_SetItem(m, kv, kw, aS)
	a = m.M
	if !(fw <= kx) {
		b = 31
		c = fw
		d = aS
		goto b
	}
	fy = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fy {
		goto aw
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fz
	if fz != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aw:
	fA = 0
	t = m.Env.PySet_New(m, fA)
	a = m.M
	if t == 0 {
		e = l
		f = 33
		goto a
	}
	aY = 33
	ky = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[86])))
	kA = m.Env.PySet_Add(m, t, kz)
	a = m.M
	if kA < 0 {
		b = aY
		c = fA
		d = t
		goto b
	}
	fB = 0
	kB = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[87])))
	kD = m.Env.PySet_Add(m, t, kC)
	a = m.M
	if kD < fB {
		b = aY
		c = fB
		d = t
		goto b
	}
	fC = 0
	kE = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[88])))
	kG = m.Env.PySet_Add(m, t, kF)
	a = m.M
	if kG < fC {
		b = aY
		c = fC
		d = t
		goto b
	}
	fD = 0
	kH = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[89])))
	kJ = m.Env.PySet_Add(m, t, kI)
	a = m.M
	if kJ < fD {
		b = aY
		c = fD
		d = t
		goto b
	}
	fE = 0
	fF = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[38])))
	kL = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[90])))
	kM = m.Env.PyDict_SetItem(m, kK, kL, t)
	a = m.M
	if kM < fE {
		b = aY
		c = fE
		d = t
		goto b
	}
	fG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fG {
		goto ax
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fH
	if fH != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ax:
	fI = 0
	x = m.Env.PySet_New(m, fI)
	a = m.M
	if x == 0 {
		e = l
		f = 34
		goto a
	}
	bu = 34
	kN = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[91])))
	kP = m.Env.PySet_Add(m, x, kO)
	a = m.M
	if kP < 0 {
		b = bu
		c = fI
		d = x
		goto b
	}
	fJ = 0
	kQ = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[92])))
	kS = m.Env.PySet_Add(m, x, kR)
	a = m.M
	if kS < fJ {
		b = bu
		c = fJ
		d = x
		goto b
	}
	fK = 0
	kT = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[93])))
	kV = m.Env.PySet_Add(m, x, kU)
	a = m.M
	if kV < fK {
		b = bu
		c = fK
		d = x
		goto b
	}
	fL = 0
	fM = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[38])))
	kX = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[94])))
	kY = m.Env.PyDict_SetItem(m, kW, kX, x)
	a = m.M
	if kY < fL {
		b = bu
		c = fL
		d = x
		goto b
	}
	fN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fN {
		goto ay
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fO
	if fO != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ay:
	fP = 0
	u = m.Env.PySet_New(m, fP)
	a = m.M
	if u == 0 {
		e = l
		f = 35
		goto a
	}
	aZ = 35
	kZ = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[95])))
	k1 = m.Env.PySet_Add(m, u, k0)
	a = m.M
	if k1 < 0 {
		b = aZ
		c = fP
		d = u
		goto b
	}
	fQ = 0
	k2 = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[96])))
	k4 = m.Env.PySet_Add(m, u, k3)
	a = m.M
	if k4 < fQ {
		b = aZ
		c = fQ
		d = u
		goto b
	}
	fR = 0
	k5 = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[97])))
	k7 = m.Env.PySet_Add(m, u, k6)
	a = m.M
	if k7 < fR {
		b = aZ
		c = fR
		d = u
		goto b
	}
	fS = 0
	k8 = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[98])))
	la = m.Env.PySet_Add(m, u, k9)
	a = m.M
	if la < fS {
		b = aZ
		c = fS
		d = u
		goto b
	}
	fT = 0
	fU = m.G1
	lb = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[38])))
	lc = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[99])))
	ld = m.Env.PyDict_SetItem(m, lb, lc, u)
	a = m.M
	if ld < fT {
		b = aZ
		c = fT
		d = u
		goto b
	}
	fV = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fV {
		goto az
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fW
	if fW != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
az:
	y = m.Env.PyDict_New(m)
	a = m.M
	if y == 0 {
		e = l
		f = 38
		goto a
	}
	fX = 0
	bW = 38
	fY = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[100])))
	lf = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[85])))
	lg = m.Env.PyDict_SetItem(m, y, le, lf)
	a = m.M
	if lg < fX {
		b = bW
		c = fX
		d = y
		goto b
	}
	bX = 0
	fZ = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[101])))
	li = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[102])))
	lj = m.Env.PyDict_SetItem(m, y, lh, li)
	a = m.M
	if lj < bX {
		b = bW
		c = bX
		d = y
		goto b
	}
	a0 = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[103])))
	ll = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[104])))
	lm = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[38])))
	ln = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[105])))
	am = Fn4055(m, a0+787888, lk, ll, lm, ln)
	a = m.M
	if am == 0 {
		b = bW
		c = bX
		d = y
		goto b
	}
	lo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+76)) = y
	a1 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a1 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = a1 + 1
	if a1 == 1073741823 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = a1
	if a1 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	f0 = 0
	f1 = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[38])))
	lq = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[103])))
	lr = m.Env.PyDict_SetItem(m, lp, lq, am)
	a = m.M
	if !(f0 <= lr) {
		n = am
		o = 38
		p = f0
		goto d
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < f2 {
		goto aA
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = f3
	if f3 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aA:
	z = m.Env.PyDict_New(m)
	a = m.M
	if z == 0 {
		e = l
		f = 44
		goto a
	}
	f4 = 0
	bY = 44
	f5 = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[100])))
	lt = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[85])))
	lu = m.Env.PyDict_SetItem(m, z, ls, lt)
	a = m.M
	if lu < f4 {
		n = z
		o = bY
		p = f4
		goto d
	}
	bZ = 0
	f6 = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[101])))
	lw = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[106])))
	lx = m.Env.PyDict_SetItem(m, z, lv, lw)
	a = m.M
	if lx < bZ {
		n = z
		o = bY
		p = bZ
		goto d
	}
	a2 = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[107])))
	lz = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[104])))
	lA = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[38])))
	lB = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[108])))
	an = Fn4055(m, a2+787904, ly, lz, lA, lB)
	a = m.M
	if an == 0 {
		n = z
		o = bY
		p = bZ
		goto d
	}
	lC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+76)) = z
	a3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a3 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = a3 + 1
	if a3 == 1073741823 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = a3
	if a3 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
n:
	f7 = 0
	f8 = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[38])))
	lE = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[107])))
	lF = m.Env.PyDict_SetItem(m, lD, lE, an)
	a = m.M
	if !(f7 <= lF) {
		b = 44
		c = f7
		d = an
		goto b
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < f9 {
		goto aB
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ga
	if ga != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aB:
	A = m.Env.PyDict_New(m)
	a = m.M
	if A == 0 {
		e = l
		f = 50
		goto a
	}
	gb = 0
	b0 = 50
	gc = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[100])))
	lH = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[85])))
	lI = m.Env.PyDict_SetItem(m, A, lG, lH)
	a = m.M
	if lI < gb {
		b = b0
		c = gb
		d = A
		goto b
	}
	b1 = 0
	gd = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[101])))
	lK = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[109])))
	lL = m.Env.PyDict_SetItem(m, A, lJ, lK)
	a = m.M
	if lL < b1 {
		b = b0
		c = b1
		d = A
		goto b
	}
	a4 = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[110])))
	lN = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[104])))
	lO = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[38])))
	lP = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[111])))
	ao = Fn4055(m, a4+787920, lM, lN, lO, lP)
	a = m.M
	if ao == 0 {
		b = b0
		c = b1
		d = A
		goto b
	}
	lQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+76)) = A
	a5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a5 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = a5 + 1
	if a5 == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = a5
	if a5 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
o:
	ge = 0
	gf = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[38])))
	lS = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[110])))
	lT = m.Env.PyDict_SetItem(m, lR, lS, ao)
	a = m.M
	if !(ge <= lT) {
		n = ao
		o = 50
		p = ge
		goto d
	}
	gg = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gg {
		goto aC
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gh
	if gh != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aC:
	B = m.Env.PyDict_New(m)
	a = m.M
	if B == 0 {
		e = l
		f = 56
		goto a
	}
	gi = 0
	b2 = 56
	gj = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[100])))
	lV = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[69])))
	lW = m.Env.PyDict_SetItem(m, B, lU, lV)
	a = m.M
	if lW < gi {
		n = B
		o = b2
		p = gi
		goto d
	}
	b3 = 0
	gk = m.G1
	lX = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[101])))
	lY = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[112])))
	lZ = m.Env.PyDict_SetItem(m, B, lX, lY)
	a = m.M
	if lZ < b3 {
		n = B
		o = b2
		p = b3
		goto d
	}
	a6 = m.G1
	l1 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[113])))
	l2 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[104])))
	l3 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[38])))
	l4 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[114])))
	ap = Fn4055(m, a6+787936, l1, l2, l3, l4)
	a = m.M
	if ap == 0 {
		n = B
		o = b2
		p = b3
		goto d
	}
	l5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+76)) = B
	a7 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a7 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = a7 + 1
	if a7 == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = a7
	if a7 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
p:
	gl = 0
	gm = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[38])))
	l7 = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[113])))
	l8 = m.Env.PyDict_SetItem(m, l6, l7, ap)
	a = m.M
	if !(gl <= l8) {
		b = 56
		c = gl
		d = ap
		goto b
	}
	gn = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gn {
		goto aD
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gp
	if gp != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aD:
	C = m.Env.PyDict_New(m)
	a = m.M
	if C == 0 {
		e = l
		f = 79
		goto a
	}
	gq = 0
	b4 = 79
	gr = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[100])))
	ma = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[69])))
	mb = m.Env.PyDict_SetItem(m, C, l9, ma)
	a = m.M
	if mb < gq {
		b = b4
		c = gq
		d = C
		goto b
	}
	b5 = 0
	gs = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[101])))
	md = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[115])))
	me = m.Env.PyDict_SetItem(m, C, mc, md)
	a = m.M
	if me < b5 {
		b = b4
		c = b5
		d = C
		goto b
	}
	a8 = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[116])))
	mg = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[104])))
	mh = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[38])))
	mi = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[117])))
	aq = Fn4055(m, a8+787952, mf, mg, mh, mi)
	a = m.M
	if aq == 0 {
		b = b4
		c = b5
		d = C
		goto b
	}
	mj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+76)) = C
	a9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a9 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = a9 + 1
	if a9 == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = a9
	if a9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
q:
	gt = 0
	gu = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[38])))
	ml = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[116])))
	mm = m.Env.PyDict_SetItem(m, mk, ml, aq)
	a = m.M
	if !(gt <= mm) {
		n = aq
		o = 79
		p = gt
		goto d
	}
	gv = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gv {
		goto aE
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gw
	if gw != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aE:
	D = m.Env.PyDict_New(m)
	a = m.M
	if D == 0 {
		e = l
		f = 85
		goto a
	}
	gx = 0
	b6 = 85
	gy = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[118])))
	mo = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[119])))
	mp = m.Env.PyDict_SetItem(m, D, mn, mo)
	a = m.M
	if mp < gx {
		n = D
		o = b6
		p = gx
		goto d
	}
	b7 = 0
	gz = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[101])))
	mr = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[120])))
	ms = m.Env.PyDict_SetItem(m, D, mq, mr)
	a = m.M
	if ms < b7 {
		n = D
		o = b6
		p = b7
		goto d
	}
	ba = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[121])))
	mu = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[104])))
	mv = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[38])))
	mw = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[122])))
	ar = Fn4055(m, ba+787968, mt, mu, mv, mw)
	a = m.M
	if ar == 0 {
		n = D
		o = b6
		p = b7
		goto d
	}
	mx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+76)) = D
	bb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bb {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bb + 1
	if bb == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bb
	if bb != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
r:
	gA = 0
	gB = m.G1
	my = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[38])))
	mz = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[121])))
	mA = m.Env.PyDict_SetItem(m, my, mz, ar)
	a = m.M
	if !(gA <= mA) {
		b = 85
		c = gA
		d = ar
		goto b
	}
	gC = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gC {
		goto aF
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = gD
	if gD != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aF:
	w = m.Env.PyDict_New(m)
	a = m.M
	if w == 0 {
		e = l
		f = 92
		goto a
	}
	gE = 0
	bv = 92
	gF = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[123])))
	mC = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[65])))
	mD = m.Env.PyDict_SetItem(m, w, mB, mC)
	a = m.M
	if mD < gE {
		b = bv
		c = gE
		d = w
		goto b
	}
	gG = 0
	gH = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[124])))
	mF = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[125])))
	mG = m.Env.PyDict_SetItem(m, w, mE, mF)
	a = m.M
	if mG < gG {
		b = bv
		c = gG
		d = w
		goto b
	}
	b8 = 0
	gI = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[101])))
	mI = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[65])))
	mJ = m.Env.PyDict_SetItem(m, w, mH, mI)
	a = m.M
	if mJ < b8 {
		b = bv
		c = b8
		d = w
		goto b
	}
	bc = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[126])))
	mL = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[104])))
	mM = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[38])))
	mN = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[127])))
	P = Fn4055(m, bc+787984, mK, mL, mM, mN)
	a = m.M
	if P == 0 {
		b = bv
		c = b8
		d = w
		goto b
	}
	mO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	mP = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(P)+64)) = b9
	gJ = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < gJ {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = gJ + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(P)+76)) = w
	bd = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bd {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bd + 1
	if bd == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bd
	if bd != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
s:
	gK = 0
	gL = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[38])))
	mR = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[126])))
	mS = m.Env.PyDict_SetItem(m, mQ, mR, P)
	a = m.M
	if !(gK <= mS) {
		n = P
		o = 92
		p = gK
		goto d
	}
	gM = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gM {
		goto aG
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gN
	if gN != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aG:
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		e = l
		f = 123
		goto a
	}
	gO = 0
	J = 123
	mT = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[129])))
	mV = m.G5
	mW = m.Env.PyDict_SetItem(m, q, mU, mV)
	a = m.M
	if mW < gO {
		n = q
		o = J
		p = gO
		goto d
	}
	gP = 0
	mX = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[130])))
	mZ = m.G5
	m0 = m.Env.PyDict_SetItem(m, q, mY, mZ)
	a = m.M
	if m0 < gP {
		n = q
		o = J
		p = gP
		goto d
	}
	ca = 0
	m1 = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[124])))
	m3 = m.G22
	m4 = m.Env.PyDict_SetItem(m, q, m2, m3)
	a = m.M
	if m4 < ca {
		n = q
		o = J
		p = ca
		goto d
	}
	r = m.Env.PyDict_New(m)
	a = m.M
	if r == 0 {
		n = q
		o = J
		p = ca
		goto d
	}
	gQ = 0
	gR = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[131])))
	m6 = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[65])))
	m7 = m.Env.PyDict_SetItem(m, r, m5, m6)
	a = m.M
	if m7 < gQ {
		g = q
		h = J
		i = gQ
		j = r
		goto c
	}
	gS = 0
	gT = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[129])))
	m9 = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[132])))
	na = m.Env.PyDict_SetItem(m, r, m8, m9)
	a = m.M
	if na < gS {
		g = q
		h = J
		i = gS
		j = r
		goto c
	}
	gU = 0
	gV = m.G1
	nb = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[130])))
	nc = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[133])))
	nd = m.Env.PyDict_SetItem(m, r, nb, nc)
	a = m.M
	if nd < gU {
		g = q
		h = J
		i = gU
		j = r
		goto c
	}
	gW = 0
	gX = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[124])))
	nf = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[125])))
	ng = m.Env.PyDict_SetItem(m, r, ne, nf)
	a = m.M
	if ng < gW {
		g = q
		h = J
		i = gW
		j = r
		goto c
	}
	gY = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[101])))
	ni = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[134])))
	nj = m.Env.PyDict_SetItem(m, r, nh, ni)
	a = m.M
	if !(0 <= nj) {
		g = q
		h = J
		i = 0
		j = r
		goto c
	}
	be = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[135])))
	nl = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[104])))
	nm = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[38])))
	nn = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[136])))
	Q = Fn4055(m, be+788000, nk, nl, nm, nn)
	a = m.M
	if Q == 0 {
		g = q
		h = J
		i = 0
		j = r
		goto c
	}
	no = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+68)) = q
	gZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gZ {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = gZ + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(Q)+76)) = r
	g0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < g0 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = g0 + 1
bU:
	g1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < g1 {
		goto aH
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = g2
	if g2 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aH:
	g3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < g3 {
		goto aI
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = g4
	if g4 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aI:
	g5 = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[38])))
	nq = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[135])))
	nr = m.Env.PyDict_SetItem(m, np, nq, Q)
	a = m.M
	if !(0 <= nr) {
		E = 123
		F = Q
		goto h
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < g6 {
		goto aJ
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = g7
	if g7 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aJ:
	ns = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[135])))
	aT = Fn4053(m, nt)
	a = m.M
	if aT == 0 {
		e = l
		f = 156
		goto a
	}
	g8 = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[38])))
	nv = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[137])))
	nw = m.Env.PyDict_SetItem(m, nu, nv, aT)
	a = m.M
	if !(0 <= nw) {
		E = 156
		F = aT
		goto h
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < g9 {
		goto aK
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ha
	if ha != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aK:
	aU = m.Env.PyDict_New(m)
	a = m.M
	if aU == 0 {
		goto e
	}
	hb = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[38])))
	ny = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[138])))
	nz = m.Env.PyDict_SetItem(m, nx, ny, aU)
	a = m.M
	if !(0 <= nz) {
		E = 1
		F = aU
		goto h
	}
	hc = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < hc {
		goto g
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = hd
	if hd != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	goto g
aP:
	nH = m.Env.PyErr_Occurred(m)
	a = m.M
	if nH != 0 {
		goto g
	}
	nI = m.G1
	nJ = m.G3
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)))
	m.Env.PyErr_SetString(m, nK, nI+20291)
	a = m.M
	goto g
aR:
	hv = 0
	goto aS
}
func Fn4235(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, iP, b, c, iQ, iR, bH, cQ, iS, iT, iU, bI, cR, iV, cS, bJ int32
	var iW, cT, iX, iY, F, cU, cV, cW, iZ, i0, i1, i2, i3, cX, i4, i5 int32
	var r, cY, cZ, c0, i6, i7, c1, c2, c3, a2, i8, c4, i9, a3, bK, a4 int32
	var a5, c5, d, a6, aA, c6, D, ja, jb, c7, jc, bL, c8, bM, c9, da int32
	var bN, bO, db, dc, jd, je, jf, dd, de, jg, df, jh, ji, dg, aB, a7 int32
	var dh, di, jj, dj, bP, jk, dk, jl, jm, q, bQ, bR, dl, an, dm, jn int32
	var jo, dn, do, dp, dq, dr, ds, dt, k, a8, du, dv, n, G, jp, dw int32
	var jq, jr, js, dx, jt, ju, dy, jv, jw, dz, dA, dB, Y, dC, dD, jx int32
	var jy, bS, bT, dE, dF, jz, S, ao, ap, dG, jA, jB, a9, jC, dH, dI int32
	var ba, jD, dJ, dK, dL, jE, dM, bU, jF, dN, jG, jH, Z, bV, dO, jI int32
	var bb, jJ, aC, dP, dQ, jK, jL, jM, jN, jO, jP, dR, jQ, jR, jS, jT int32
	var jU, dS, dT, dU, bc, dV, dW, dX, jV, jW, dY, y, bW, dZ, jX, d0 int32
	var bX, d1, jY, d2, aD, d3, bd, d4, jZ, j0, d5, d6, j, j1, d7, j2 int32
	var d8, j3, be, j4, d9, ea, bf, j5, eb, ec, bY, ed, j6, bZ, j7, aE int32
	var ee, ef, j8, j9, ka, eg, b0, eh, ei, T, ej, kb, b1, kc, aF, ek int32
	var el, kd, ke, kf, em, b2, aG, kg, en, b3, kh, eo, ki, kj, aq, ep int32
	var kk, kl, bg, bh, eq, er, es, et, aH, ar, eu, ev, b4, ew, ex, ey int32
	var ez, eA, eB, eC, eD, eE, bi, eF, eG, b5, eH, km, b6, kn, aI, eI int32
	var eJ, ko, kp, kq, eK, H, kr, eL, ks, eM, kt, ku, E, eN, eO, eP int32
	var kv, kw, bj, bk, eQ, eR, eS, eT, aJ, as, eU, eV, kx, b7, eW, eX int32
	var eY, eZ, e0, bl, e1, e2, ky, e3, b8, kz, e4, kA, kB, aa, e5, e6 int32
	var kC, kD, e7, b9, kE, e8, kF, kG, U, e9, kH, fa, ca, kI, fb, kJ int32
	var kK, fc, fd, fe, kL, ff, cb, kM, fg, kN, kO, ab, fh, fi, kP, kQ int32
	var fj, cc, kR, fk, kS, kT, V, fl, kU, fm, cd, kV, fn, kW, kX, fo int32
	var fp, fq, kY, fr, ce, kZ, fs, k0, k1, ac, ft, fu, k2, k3, fv, cf int32
	var k4, fw, k5, k6, k7, k8, fx, k9, la, lb, lc, ad, fy, fz, fA, fB int32
	var fC, fD, ld, fE, cg, le, fF, lf, lg, I, fG, lh, fH, li, fI, lj int32
	var lk, ae, fJ, fK, fL, fM, ll, lm, fN, ch, ln, fO, lo, lp, J, fP int32
	var lq, fQ, lr, fR, ls, lt, af, fS, fT, fU, fV, lu, lv, fW, ci, lw int32
	var fX, lx, ly, K, fY, lz, fZ, lA, f0, lB, lC, ag, f1, f2, f3, f4 int32
	var lD, lE, f5, cj, lF, f6, lG, lH, L, f7, lI, f8, lJ, f9, lK, lL int32
	var ah, ga, gb, gc, gd, lM, lN, lO, lP, ai, W, N, ck, ge, gf, lQ int32
	var cl, lR, l, gg, gh, lS, lT, gi, gj, bm, gk, lU, gl, bn, gm, gn int32
	var aK, lV, lW, lX, lY, gp, gq, gr, lZ, l3, l4, aL, gs, aM, gt, aN int32
	var aO, gu, gv, s, gw, gx, l5, cm, at, aP, gy, l6, l7, gz, gA, gB int32
	var gC, gD, aQ, aR, l8, l9, cn, gE, ma, gF, gG, mb, mc, md, me, mf int32
	var aj, gH, gI, gJ, mg, mh, mi, bo, mj, gK, gL, bp, mk, gM, gN, gO int32
	var gP, ml, mm, mn, mo, gQ, gR, gS, mp, mq, co, gT, gU, mr, ms, mt int32
	var mu, mv, mw, au, gV, gW, gX, cp, gY, mx, gZ, g0, my, mz, mA, g1 int32
	var g2, O, P, mB, mC, mD, mE, ak, mF, mG, p, cq, g3, g4, mH, cr int32
	var mI, o, g5, g6, mJ, mK, g7, g8, bq, g9, mL, ha, br, hb, hc, aS int32
	var hd, mM, mN, mO, mP, he, hf, hg, mQ, mR, mS, cs, aT, hh, aU, hi int32
	var aV, aW, hj, hk, hl, t, hm, hn, mT, ct, av, aX, mU, mV, ho, hp int32
	var hq, hr, hs, al, aY, bs, ht, hu, bt, hv, hw, hx, mW, z, hy, mX int32
	var hz, hA, mY, mZ, m0, hB, m1, m2, hC, m3, m4, hD, hE, hF, am, cu int32
	var hG, hH, m5, m6, cv, cw, hI, hJ, m7, X, aw, hK, ax, hL, hM, m8 int32
	var m9, bu, na, hN, hO, bv, nb, hP, hQ, hR, hS, nc, nd, ne, nf, hT int32
	var hU, hV, hW, ng, nh, cx, hX, hY, hZ, h0, h1, h2, h3, cy, h4, ni int32
	var h5, h6, nj, nk, nl, cz, cA, cB, A, B, C, h7, h8, f, e, g int32
	var h, i, h9, ia, bw, bx, by, bz, ib, ic, Q, u, R, bA, id, ie int32
	var bB, ig, ih, bC, ii, ij, bD, ik, il, im, in, nm, io, ip, nn, v int32
	var no, w, np, nq, nr, ns, iq, nt, ir, cC, is, cD, cE, it, iu, cF int32
	var iv, nu, aZ, iw, cG, cH, ix, nv, iy, cI, ay, nw, nx, ny, bE, cJ int32
	var iz, cK, iA, nz, iB, cL, iC, nA, iD, a0, cM, nB, cN, bF, iE, iF int32
	var bG, iG, iH, iI, nC, nD, az, a1, iJ, iK, nE, nF, iL, iM, iN, iO int32
	var cO, cP int32
	_, _, _, _, _, _, _, _, _, _, _, _ = i3, js, jP, jU, lY, l4, md, mA, mP, mS, m0, nl
	x = 0
	iP = m.G0
	b = iP - 256
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = x
	iQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch iQ {
	case 0:
		goto bb
	case 1:
		goto bc
	default:
		cP = x
	}
T:
	m.G0 = b + 256
	return cP
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4149(m, l0)
	a = m.M
	cP = cO
	goto T
c:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if bA == 0 {
		goto p
	}
	id = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < id {
		goto p
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = ie
	if ie != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
p:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if bB == 0 {
		goto q
	}
	ig = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ig {
		goto q
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = ih
	if ih != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
q:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if bC == 0 {
		goto r
	}
	ii = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < ii {
		goto r
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = ij
	if ij != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
r:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if bD == 0 {
		goto s
	}
	ik = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ik {
		goto s
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = il
	if il != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
s:
	if u == 0 {
		goto t
	}
	im = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < im {
		goto t
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = in
	if in != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	nm = *(*int32)(unsafe.Add(a, uint32(Q)+88))
	if nm == 0 {
		goto bd
	}
	io = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ip = *(*int32)(unsafe.Add(a, uint32(io)+88))
	if ip != 0 {
		goto be
	}
	v = 0
bf:
	no = m.G18
	w = *(*int32)(unsafe.Add(a, uint32(no)))
	if v == w {
		goto bg
	}
	np = *(*int32)(unsafe.Add(a, uint32(v)+4))
	nq = *(*int32)(unsafe.Add(a, uint32(np)+84))
	if -1 < nq {
		goto u
	}
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(v)+87)))
	if nr&64 == 0 {
		goto u
	}
	ns = *(*int32)(unsafe.Add(a, uint32(w)+4))
	iq = *(*int32)(unsafe.Add(a, uint32(ns)+84))
	if -1 < iq {
		goto U
	}
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(w)+87)))
	if nt&64 == 0 {
		goto U
	}
	ir = 1
	if v == w {
		aZ = ir
		goto g
	}
	cC = *(*int32)(unsafe.Add(a, uint32(v)+172))
	if cC == 0 {
		goto bh
	}
	is = *(*int32)(unsafe.Add(a, uint32(cC)+8))
	if 1 <= is {
		goto bi
	}
	iw = 0
bj:
	cN = iw
V:
	if cN == 0 {
		goto e
	}
bg:
	Fn4224(m, io, b+184, b+252, b+248)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bF == 0 {
		goto v
	}
	iE = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < iE {
		goto v
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = iF
	if iF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
v:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if bG == 0 {
		goto w
	}
	iG = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < iG {
		goto w
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = iH
	if iH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
w:
	iI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = iI + 48312
	nC = m.G6
	nD = *(*int32)(unsafe.Add(a, uint32(nC)))
	az = m.Env.PyObject_CallFunction(m, nD, iI+27185, b)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if az != 0 {
		goto bk
	}
	if a1 == 0 {
		goto e
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < iJ {
		goto e
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = iK
	if iK == 0 {
		iN = a1
		goto W
	}
e:
	iO = m.G1
	Fn4137(m, iO+26062, R, iO+2021)
	a = m.M
bd:
	cO = 0
	goto o
X:
	ib = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ib {
		Q = bw
		u = by
		R = bz
		goto c
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = ic
	if ic != 0 {
		Q = bw
		u = by
		R = bz
		goto c
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
	Q = bw
	u = by
	R = bz
	goto c
a:
	h9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < h9 {
		goto Y
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ia
	if ia != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Y:
	if g == 0 {
		Q = f
		u = h
		R = i
		goto c
	}
	bw = f
	bx = g
	by = h
	bz = i
	goto X
Z:
	h8 = 0
	f = l1
	e = h7
	g = h8
	h = h8
	i = 291
	goto a
b:
	f = l1
	e = A
	g = B
	h = 0
	i = C
	goto a
bc:
	if l2 != 0 {
		goto bl
	}
	ai = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = W
	Fn4119(m, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = W
	Fn4119(m, W)
	a = m.M
	Fn4119(m, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = W
	Fn4119(m, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = W
	Fn4227(m, ai, b+208, b+204, b+200)
	a = m.M
	Fn4224(m, ai, b+220, b+216, b+212)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ck = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ck {
		gf = ck
		goto bm
	}
	ge = ck + 1
	*(*int32)(unsafe.Add(a, uint32(N))) = ge
	gf = ge
bm:
	lQ = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if lQ < 1 {
		co = gf
		goto aa
	}
	cl = 0
bn:
	lR = *(*int32)(unsafe.Add(a, uint32(N)+12))
	l = *(*int32)(unsafe.Add(a, uint32(lR+cl<<2)))
	gg = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gg {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = gg + 1
bo:
	gh = *(*int32)(unsafe.Add(a, uint32(l)+4))
	lS = m.G29
	if gh == lS {
		goto bp
	}
	lT = m.G28
	if gh != lT {
		goto bq
	}
	gi = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if gi != 2 {
		aK = gi
		goto ab
	}
	gj = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(gj)))
	gk = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gk {
		gl = gj
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = gk + 1
	lU = *(*int32)(unsafe.Add(a, uint32(l)+12))
	gl = lU
br:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(gl)+4))
	gm = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gm {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = gm + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bn
	aN = bm
	aO = bn
ac:
	gu = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gu {
		aQ = aN
		aR = aO
		goto k
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gv
	if gv == 0 {
		gB = l
		gC = aN
		gD = aO
		goto ad
	}
	aQ = aN
	aR = aO
k:
	l8 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aQ
	Fn4119(m, l8)
	a = m.M
	l9 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aR
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cn
	Fn4119(m, l9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cn
	gE = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ma = m.G5
	if gE != ma {
		goto bt
	}
	gF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = gF
	gG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gG + 19817
	mb = m.G4
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	md = m.Env.PyErr_Format(m, mc, gG+122409, b+64)
	a = m.M
	O = gF
	P = 326
d:
	mB = *(*int32)(unsafe.Add(a, uint32(b)+208))
	mC = *(*int32)(unsafe.Add(a, uint32(b)+204))
	mD = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn4225(m, ai, mB, mC, mD)
	a = m.M
	mE = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Fn4119(m, mE)
	a = m.M
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ak
	mF = *(*int32)(unsafe.Add(a, uint32(b)+216))
	Fn4119(m, mF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ak
	mG = *(*int32)(unsafe.Add(a, uint32(b)+212))
	Fn4119(m, mG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ak
	f = ai
	e = N
	g = O
	h = ak
	i = P
	goto a
bb:
	iR = m.G5
	if l2 == iR {
		goto bu
	}
	bH = 0
	cQ = 234
	if l2 == bH {
		Q = l1
		u = bH
		R = cQ
		goto c
	}
	iS = m.G1
	iT = m.G10
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	m.Env.PyErr_SetString(m, iU, iS+36199)
	a = m.M
	Q = l1
	u = bH
	R = cQ
	goto c
bu:
	bI = 0
	cR = m.Env.PyList_New(m, bI)
	a = m.M
	if cR == 0 {
		Q = l1
		u = bI
		R = 289
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cR
	iV = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[139])))
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	iW = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(iW)+72))
	if cT == 0 {
		goto bv
	}
	iX = m.T0[cT].(func(*base.Module, int32, int32) int32)(m, bJ, cS)
	a = m.M
	F = iX
bw:
	if F != 0 {
		goto bx
	}
	Q = l1
	u = bI
	R = 291
	goto c
bv:
	iY = m.Env.PyObject_GetAttr(m, bJ, cS)
	a = m.M
	F = iY
	goto bw
bx:
	cU = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+56))
	if cV == 0 {
		goto by
	}
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	if cW != 0 {
		goto bz
	}
by:
	iZ = *(*int32)(unsafe.Add(a, uint32(cU)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = iZ
	i0 = m.G1
	i1 = m.G10
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	i3 = m.Env.PyErr_Format(m, i2, i0+64768, b+16)
	a = m.M
	cX = 0
	f = l1
	e = F
	g = cX
	h = cX
	i = 291
	goto a
bz:
	i4 = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[140])))
	r = m.T0[cW].(func(*base.Module, int32, int32) int32)(m, F, i5)
	a = m.M
	if r == 0 {
		h7 = F
		goto Z
	}
	cY = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cY {
		goto ae
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cZ
	if cZ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ae:
	c0 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	i6 = m.G28
	if c0 == i6 {
		goto bA
	}
	i7 = m.G29
	if c0 != i7 {
		goto bB
	}
bA:
	c1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if c1 <= 1073741823 {
		goto bC
	}
	d = r
	a6 = 0
	aA = 0
x:
	c6 = b + 188
	D = a6
l:
	if aA != 0 {
		goto bD
	}
	ja = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jb = m.G28
	c7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ja != jb {
		goto bE
	}
	if c7 <= D {
		goto m
	}
	jc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(jc+D<<2)))
	c8 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if c8 < 1073741824 {
		da = c8
		bN = bL
		goto af
	}
	bO = bL
ag:
	dg = bO
	aB = D + 1
bF:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dg
	if a7 == 0 {
		goto y
	}
	dh = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < dh {
		goto y
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = di
	if di != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
y:
	jj = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[141])))
	bP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	jk = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(jk)+72))
	if dk == 0 {
		goto bG
	}
	jl = m.T0[dk].(func(*base.Module, int32, int32) int32)(m, bP, dj)
	a = m.M
	q = jl
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = q
	bQ = 292
	bR = 0
	if q == bR {
		A = d
		B = bR
		C = bQ
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = q
	dl = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dl {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = dl + 1
bI:
	an = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = an
	if an == 0 {
		A = d
		B = bR
		C = bQ
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = an
	dm = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = jn
	jo = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = q
	dn = m.Env.PyObject_VectorcallMethod(m, jo, b+184, int32(-2147483645), int32(0))
	a = m.M
	do = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < do {
		goto ah
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dp
	if dp != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	dq = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dq {
		goto ai
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dr
	if dr != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	ds = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ds {
		goto aj
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dt
	if dt != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aj:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = k
	if dn != 0 {
		goto bJ
	}
	f = l1
	e = d
	g = 0
	h = k
	i = bQ
	goto a
ak:
	if 1073741823 < bK {
		d = a3
		a6 = a4
		aA = a5
		goto x
	}
	c5 = bK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c5
	if c5 != 0 {
		d = a3
		a6 = a4
		aA = a5
		goto x
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	d = a3
	a6 = a4
	aA = a5
	goto x
bB:
	a2 = m.Env.PyObject_GetIter(m, r)
	a = m.M
	if a2 != 0 {
		goto bK
	}
	bw = l1
	bx = r
	by = 0
	bz = 291
	goto X
bC:
	c2 = c1 + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = c2
	c3 = 0
	a3 = r
	bK = c2
	a4 = c3
	a5 = c3
	goto ak
bK:
	i8 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(i8)+112))
	if c4 == 0 {
		f = l1
		e = a2
		g = r
		h = 0
		i = 291
		goto a
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(r)))
	a3 = a2
	bK = i9
	a4 = -1
	a5 = c4
	goto ak
bL:
	f = l1
	e = d
	g = n
	h = k
	i = 294
	goto a
m:
	dd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dd {
		goto al
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = de
	if de != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
al:
	jg = m.G5
	df = *(*int32)(unsafe.Add(a, uint32(jg)))
	if 1073741823 < df {
		goto bM
	}
	jh = m.G5
	*(*int32)(unsafe.Add(a, uint32(jh))) = df + 1
bM:
	Fn4160(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	ji = m.G5
	cP = ji
	goto T
bD:
	db = m.T0[aA].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if db != 0 {
		dg = db
		aB = D
		goto bF
	}
	dc = m.Env.PyErr_Occurred(m)
	a = m.M
	if dc == 0 {
		goto m
	}
	jd = m.G18
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	jf = Fn4161(m, dc, je)
	a = m.M
	if jf == 0 {
		h7 = d
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
af:
	*(*int32)(unsafe.Add(a, uint32(bN))) = da + 1
	bO = bN
	goto ag
bE:
	if c7 <= D {
		goto m
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d+16+D<<2)))
	c9 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < c9 {
		bO = bM
		goto ag
	}
	da = c9
	bN = bM
	goto af
bG:
	jm = m.Env.PyObject_GetAttr(m, bP, dj)
	a = m.M
	q = jm
	goto bH
bJ:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dn
	if a8 == 0 {
		goto z
	}
	du = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < du {
		goto z
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = dv
	if dv != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
z:
	n = m.Env.PyDict_New(m)
	a = m.M
	if n == 0 {
		f = l1
		e = d
		g = 0
		h = k
		i = 293
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	G = *(*int32)(unsafe.Add(a, uint32(c)+16))
	jp = m.G5
	if G == jp {
		dw = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = dw + 19817
		jq = m.G4
		jr = *(*int32)(unsafe.Add(a, uint32(jq)))
		js = m.Env.PyErr_Format(m, jr, dw+122409, b+32)
		a = m.M
		f = l1
		e = d
		g = n
		h = k
		i = 295
		goto a
	}
	dx = *(*int32)(unsafe.Add(a, uint32(G)+4))
	jt = m.G9
	ju = m.G1
	if dx == jt {
		goto bN
	}
	dy = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[144])))
	jv = m.G33
	if dx != jv {
		goto bO
	}
bN:
	jw = m.Env.PyDict_Size(m, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = jw
	dz = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dz {
		S = G
		ao = 1
		goto h
	}
	dA = 1
	*(*int32)(unsafe.Add(a, uint32(G))) = dz + dA
	S = G
	ao = dA
h:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = S
	if S != 0 {
		ap = S
		dG = ao
		goto am
	}
	f = l1
	e = d
	g = n
	h = k
	i = 295
	goto a
am:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ap
A:
	jA = *(*int32)(unsafe.Add(a, uint32(b)+228))
	jB = Fn4236(m, ap, jA, b+232, b+236, b+244, dG)
	a = m.M
	switch jB + 1 {
	case 0:
		f = l1
		e = d
		g = n
		h = k
		i = 295
		goto a
	case 1:
		goto bP
	default:
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	jC = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = jC
	if a9 == 0 {
		goto B
	}
	dH = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < dH {
		goto B
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = dI
	if dI != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
B:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+28))
	jD = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = jD
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dJ
	if ba == dJ {
		goto C
	}
	dK = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dK {
		goto C
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = dL
	if dL != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
C:
	jE = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[145])))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+28))
	jF = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(jF)+72))
	if dN == 0 {
		goto bQ
	}
	jG = m.T0[dN].(func(*base.Module, int32, int32) int32)(m, bU, dM)
	a = m.M
	Z = jG
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = Z
	bV = 296
	if Z == 0 {
		f = l1
		e = d
		g = n
		h = k
		i = bV
		goto a
	}
	dO = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[146])))
	bb = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[147])))
	jJ = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, jI, bb, jJ)
	a = m.M
	if aC == 0 {
		goto bS
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dP {
		ad = aC
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = dP + 1
	ad = aC
an:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ad
	fy = m.Env.PyObject_IsInstance(m, Z, ad)
	a = m.M
	if fy == -1 {
		f = l1
		e = d
		g = n
		h = k
		i = bV
		goto a
	}
	fz = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fz {
		goto ao
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fA
	if fA != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	fB = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fB {
		goto ap
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fC
	if fC != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ap:
	fD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = fD
	if fy == fD {
		goto A
	}
	ld = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[145])))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+28))
	le = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(le)+72))
	if fF == 0 {
		goto bT
	}
	lf = m.T0[fF].(func(*base.Module, int32, int32) int32)(m, cg, fE)
	a = m.M
	I = lf
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = I
	fG = 299
	if I == 0 {
		f = l1
		e = d
		g = n
		h = k
		i = fG
		goto a
	}
	lh = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[148])))
	li = *(*int32)(unsafe.Add(a, uint32(I)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(li)+72))
	if fI == 0 {
		goto bV
	}
	lj = m.T0[fI].(func(*base.Module, int32, int32) int32)(m, I, fH)
	a = m.M
	ae = lj
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ae
	if ae == 0 {
		f = l1
		e = d
		g = n
		h = k
		i = fG
		goto a
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fJ {
		goto aq
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fK
	if fK != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	fL = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fL {
		goto ar
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fM
	if fM != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	ll = m.G5
	if ae != ll {
		goto D
	}
	lm = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[145])))
	ch = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ln = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(ln)+72))
	if fO == 0 {
		goto bX
	}
	lo = m.T0[fO].(func(*base.Module, int32, int32) int32)(m, ch, fN)
	a = m.M
	J = lo
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = J
	fP = 300
	if J == 0 {
		f = l1
		e = d
		g = n
		h = k
		i = fP
		goto a
	}
	lq = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[149])))
	lr = *(*int32)(unsafe.Add(a, uint32(J)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(lr)+72))
	if fR == 0 {
		goto bZ
	}
	ls = m.T0[fR].(func(*base.Module, int32, int32) int32)(m, J, fQ)
	a = m.M
	af = ls
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = af
	if af == 0 {
		f = l1
		e = d
		g = n
		h = k
		i = fP
		goto a
	}
	fS = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fS {
		goto as
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fT
	if fT != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	fU = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fU {
		goto at
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fV
	if fV != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	lu = m.G5
	if af != lu {
		goto D
	}
	lv = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[145])))
	ci = *(*int32)(unsafe.Add(a, uint32(c)+28))
	lw = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	fX = *(*int32)(unsafe.Add(a, uint32(lw)+72))
	if fX == 0 {
		goto b1
	}
	lx = m.T0[fX].(func(*base.Module, int32, int32) int32)(m, ci, fW)
	a = m.M
	K = lx
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = K
	fY = 301
	if K == 0 {
		f = l1
		e = d
		g = n
		h = k
		i = fY
		goto a
	}
	lz = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[150])))
	lA = *(*int32)(unsafe.Add(a, uint32(K)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(lA)+72))
	if f0 == 0 {
		goto b3
	}
	lB = m.T0[f0].(func(*base.Module, int32, int32) int32)(m, K, fZ)
	a = m.M
	ag = lB
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ag
	if ag == 0 {
		f = l1
		e = d
		g = n
		h = k
		i = fY
		goto a
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < f1 {
		goto au
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = f2
	if f2 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	f3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < f3 {
		goto av
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = f4
	if f4 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	lD = m.G22
	if ag != lD {
		goto D
	}
	lE = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[145])))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+28))
	lF = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	f6 = *(*int32)(unsafe.Add(a, uint32(lF)+72))
	if f6 == 0 {
		goto b5
	}
	lG = m.T0[f6].(func(*base.Module, int32, int32) int32)(m, cj, f5)
	a = m.M
	L = lG
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = L
	f7 = 302
	if L == 0 {
		f = l1
		e = d
		g = n
		h = k
		i = f7
		goto a
	}
	lI = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[151])))
	lJ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	f9 = *(*int32)(unsafe.Add(a, uint32(lJ)+72))
	if f9 == 0 {
		goto b7
	}
	lK = m.T0[f9].(func(*base.Module, int32, int32) int32)(m, L, f8)
	a = m.M
	ah = lK
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ah
	if ah == 0 {
		f = l1
		e = d
		g = n
		h = k
		i = f7
		goto a
	}
	ga = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ga {
		goto aw
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gb
	if gb != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	gc = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gc {
		goto ax
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gd
	if gd != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	lM = m.G21
	if ah != lM {
		goto A
	}
D:
	lN = *(*int32)(unsafe.Add(a, uint32(c)+36))
	lO = *(*int32)(unsafe.Add(a, uint32(c)+28))
	lP = m.Env.PyDict_SetItem(m, n, lN, lO)
	a = m.M
	if lP == 0 {
		goto A
	}
	goto bL
ay:
	ap = Y
	dG = 0
	goto am
bO:
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = dB
	if dy == dB {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = G
	Y = m.Env.PyObject_VectorcallMethod(m, dy, b+184, int32(-2147483647), int32(0))
	a = m.M
	if Y != 0 {
		goto ca
	}
	dC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dC
	f = l1
	e = d
	g = n
	h = dC
	i = 295
	goto a
b9:
	jz = m.Env.PyObject_GetIter(m, G)
	a = m.M
	S = jz
	ao = 0
	goto h
ca:
	dD = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	jx = m.G29
	if dD == jx {
		goto ay
	}
	jy = m.G28
	if dD == jy {
		goto ay
	}
	bS = m.Env.PyObject_GetIter(m, Y)
	a = m.M
	bT = 0
	dE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dE {
		S = bS
		ao = bT
		goto h
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dF
	if dF != 0 {
		S = bS
		ao = bT
		goto h
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	S = bS
	ao = bT
	goto h
bP:
	dT = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dT {
		goto az
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dU
	if dU != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
az:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dV
	if bc == dV {
		goto E
	}
	dW = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < dW {
		goto E
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = dX
	if dX != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
E:
	jV = *(*int32)(unsafe.Add(a, uint32(c)+20))
	jW = *(*int32)(unsafe.Add(a, uint32(jV)+8))
	if jW == 0 {
		D = aB
		goto l
	}
	dY = 306
	y = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if y != 0 {
		goto cb
	}
	f = l1
	e = d
	g = 0
	h = k
	i = dY
	goto a
bQ:
	jH = m.Env.PyObject_GetAttr(m, bU, dM)
	a = m.M
	Z = jH
	goto bR
bS:
	dQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dQ == 0 {
		goto cc
	}
	jK = m.G13
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	jM = m.Env.PyErr_GivenExceptionMatches(m, dQ, jL)
	a = m.M
	if jM == 0 {
		goto aA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cc:
	jN = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[152])))
	jP = m.Env.PyObject_GetOptionalAttr(m, jO, bb, b+184)
	a = m.M
	dR = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if dR != 0 {
		ad = dR
		goto an
	}
	jQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if jQ != 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bb
	jR = m.G1
	jS = m.G11
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	jU = m.Env.PyErr_Format(m, jT, jR+70190, b+48)
	a = m.M
aA:
	dS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dS
	f = l1
	e = d
	g = n
	h = dS
	i = bV
	goto a
cb:
	bW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dZ = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < dZ {
		d0 = bW
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = dZ + 1
	jX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d0 = jX
cd:
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = d0
	bX = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d1 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < d1 {
		d2 = bX
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = d1 + 1
	jY = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d2 = jY
ce:
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = d2
	aD = *(*int32)(unsafe.Add(a, uint32(c)+60))
	d3 = *(*int32)(unsafe.Add(a, uint32(aD)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if d3 <= bd {
		goto aB
	}
	if bd <= d3>>1 {
		goto aB
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < d4 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = d4 + 1
cf:
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = bd + 1
	jZ = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	*(*int32)(unsafe.Add(a, uint32(jZ+bd<<2))) = y
cg:
	d5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < d5 {
		goto aC
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = d6
	if d6 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(c)+20))
	j1 = m.Env.PyDict_Size(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = j1
	d7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < d7 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = d7 + 1
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
ci:
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	d8 = 1
	j3 = Fn4236(m, j, j2, b+228, b+240, b+236, d8)
	a = m.M
	switch j3 + d8 {
	case 0:
		f = l1
		e = d
		g = j
		h = k
		i = 307
		goto a
	case 1:
		goto cj
	default:
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)+40))
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = j4
	if be == 0 {
		goto F
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < d9 {
		goto F
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = ea
	if ea != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
F:
	bf = *(*int32)(unsafe.Add(a, uint32(c)+32))
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = j5
	if bf == 0 {
		goto G
	}
	eb = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < eb {
		goto G
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = ec
	if ec != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
G:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bY
	ed = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[146])))
	bZ = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[153])))
	j7 = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	aE = m.Env.X_PyDict_GetItem_KnownHash(m, j6, bZ, j7)
	a = m.M
	if aE == bY {
		goto ck
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ee {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = ee + 1
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aE
	T = aE
cm:
	ej = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[146])))
	b1 = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[147])))
	kc = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	aF = m.Env.X_PyDict_GetItem_KnownHash(m, kb, b1, kc)
	a = m.M
	if aF == 0 {
		goto cn
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ek {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = ek + 1
co:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aF
	aG = aF
cp:
	kg = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[145])))
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	kh = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(kh)+72))
	if eo == 0 {
		goto cq
	}
	ki = m.T0[eo].(func(*base.Module, int32, int32) int32)(m, b3, en)
	a = m.M
	aq = ki
cr:
	ep = 308
	if aq == 0 {
		f = l1
		e = d
		g = j
		h = k
		i = ep
		goto a
	}
	kk = *(*int32)(unsafe.Add(a, uint32(T)+4))
	kl = m.G27
	if kk == kl {
		goto cs
	}
	aH = T
	ar = 0
	eu = -2147483646
	ev = c6
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ar
	b4 = Fn4136(m, aH, ev, eu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = b4
	if ar == 0 {
		goto H
	}
	ew = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ew {
		goto H
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ex
	if ex != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	ey = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ey {
		goto aD
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ez
	if ez != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 0
	eA = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eA {
		goto aE
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eB
	if eB != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aE:
	eC = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eC {
		goto aF
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eD
	if eD != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aF:
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = eE
	if b4 == eE {
		A = d
		B = j
		C = ep
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b4
	if bi == 0 {
		goto I
	}
	eF = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < eF {
		goto I
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = eG
	if eG != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
I:
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = b5
	eH = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[146])))
	b6 = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[154])))
	kn = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	aI = m.Env.X_PyDict_GetItem_KnownHash(m, km, b6, kn)
	a = m.M
	if aI == b5 {
		goto cu
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eI {
		H = aI
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = eI + 1
	H = aI
aG:
	kr = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[154])))
	ks = *(*int32)(unsafe.Add(a, uint32(H)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(ks)+72))
	if eM == 0 {
		goto cv
	}
	kt = m.T0[eM].(func(*base.Module, int32, int32) int32)(m, H, eL)
	a = m.M
	E = kt
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = E
	eN = 311
	if E != 0 {
		goto cx
	}
	f = l1
	e = d
	g = j
	h = H
	i = eN
	goto a
aB:
	j0 = m.Env.PyList_Append(m, aD, y)
	a = m.M
	if j0 == -1 {
		f = l1
		e = d
		g = y
		h = k
		i = dY
		goto a
	}
	goto cg
cy:
	f = l1
	e = d
	g = j
	h = 0
	i = 311
	goto a
cj:
	eh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eh {
		D = aB
		goto l
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ei
	if ei != 0 {
		D = aB
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	D = aB
	goto l
ck:
	ef = m.Env.PyErr_Occurred(m)
	a = m.M
	if ef == 0 {
		goto aH
	}
	j8 = m.G13
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	ka = m.Env.PyErr_GivenExceptionMatches(m, ef, j9)
	a = m.M
	if ka != 0 {
		goto cz
	}
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = eg
	f = l1
	e = d
	g = j
	h = eg
	i = 308
	goto a
aH:
	b0 = Fn4139(m, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = b0
	if b0 != 0 {
		T = b0
		goto cm
	}
	f = l1
	e = d
	g = j
	h = k
	i = 308
	goto a
cz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aH
cn:
	el = m.Env.PyErr_Occurred(m)
	a = m.M
	if el == 0 {
		goto aI
	}
	kd = m.G13
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	kf = m.Env.PyErr_GivenExceptionMatches(m, el, ke)
	a = m.M
	if kf != 0 {
		goto cA
	}
	em = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = em
	f = l1
	e = d
	g = j
	h = em
	i = 308
	goto a
aI:
	b2 = Fn4139(m, b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = b2
	if b2 != 0 {
		aG = b2
		goto cp
	}
	f = l1
	e = d
	g = j
	h = k
	i = 308
	goto a
cA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aI
cq:
	kj = m.Env.PyObject_GetAttr(m, b3, en)
	a = m.M
	aq = kj
	goto cr
cs:
	bg = *(*int32)(unsafe.Add(a, uint32(T)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(T)+8))
	eq = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < eq {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = eq + 1
cB:
	er = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < er {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = er + 1
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bh
	es = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < es {
		goto aJ
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = et
	if et != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aJ:
	aH = bh
	ar = bg
	eu = 3
	ev = b + 184
	goto ct
aK:
	goto cy
cu:
	eJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eJ == 0 {
		goto cD
	}
	ko = m.G13
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	kq = m.Env.PyErr_GivenExceptionMatches(m, eJ, kp)
	a = m.M
	if kq == 0 {
		goto aK
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cD:
	eK = Fn4139(m, b6)
	a = m.M
	if eK == 0 {
		goto aK
	}
	H = eK
	goto aG
cv:
	ku = m.Env.PyObject_GetAttr(m, H, eL)
	a = m.M
	E = ku
	goto cw
cx:
	eO = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eO {
		goto aL
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eP
	if eP != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aL:
	kv = *(*int32)(unsafe.Add(a, uint32(E)+4))
	kw = m.G27
	if kv == kw {
		goto cE
	}
	aJ = E
	as = 0
	eU = -2147483647
	eV = c6
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = as
	kx = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = kx
	b7 = Fn4136(m, aJ, eV, eU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = b7
	if as == 0 {
		goto J
	}
	eW = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eW {
		goto J
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eX
	if eX != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	eY = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eY {
		goto aM
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eZ
	if eZ != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aM:
	e0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = e0
	if b7 == e0 {
		A = d
		B = j
		C = eN
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = b7
	if bl == 0 {
		goto K
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < e1 {
		goto K
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = e2
	if e2 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
K:
	ky = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[149])))
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	kz = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(kz)+72))
	if e4 == 0 {
		goto cG
	}
	kA = m.T0[e4].(func(*base.Module, int32, int32) int32)(m, b8, e3)
	a = m.M
	aa = kA
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = aa
	if aa != 0 {
		goto cI
	}
	f = l1
	e = d
	g = j
	h = 0
	i = 314
	goto a
cE:
	bj = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(E)+8))
	eQ = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < eQ {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = eQ + 1
cJ:
	eR = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < eR {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = eR + 1
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bk
	eS = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eS {
		goto aN
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eT
	if eT != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aN:
	aJ = bk
	as = bj
	eU = 2
	eV = b + 184
	goto cF
cG:
	kB = m.Env.PyObject_GetAttr(m, b8, e3)
	a = m.M
	aa = kB
	goto cH
cI:
	e5 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < e5 {
		goto aO
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = e6
	if e6 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aO:
	kC = m.G5
	if aa == kC {
		goto L
	}
	kD = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[149])))
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	kE = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	e8 = *(*int32)(unsafe.Add(a, uint32(kE)+72))
	if e8 == 0 {
		goto cL
	}
	kF = m.T0[e8].(func(*base.Module, int32, int32) int32)(m, b9, e7)
	a = m.M
	U = kF
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = U
	e9 = 315
	if U == 0 {
		A = d
		B = j
		C = e9
		goto b
	}
	kH = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[149])))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+48))
	kI = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(kI)+76))
	if fb == 0 {
		goto cN
	}
	kJ = m.T0[fb].(func(*base.Module, int32, int32, int32) int32)(m, ca, fa, U)
	a = m.M
	fc = kJ
cO:
	if fc < 0 {
		A = d
		B = j
		C = e9
		goto b
	}
	fd = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fd {
		goto L
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fe
	if fe != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
L:
	kL = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[150])))
	cb = *(*int32)(unsafe.Add(a, uint32(c)+24))
	kM = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(kM)+72))
	if fg == 0 {
		goto cP
	}
	kN = m.T0[fg].(func(*base.Module, int32, int32) int32)(m, cb, ff)
	a = m.M
	ab = kN
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ab
	if ab != 0 {
		goto cR
	}
	f = l1
	e = d
	g = j
	h = 0
	i = 316
	goto a
cL:
	kG = m.Env.PyObject_GetAttr(m, b9, e7)
	a = m.M
	U = kG
	goto cM
cN:
	kK = m.Env.PyObject_SetAttr(m, ca, fa, U)
	a = m.M
	fc = kK
	goto cO
cP:
	kO = m.Env.PyObject_GetAttr(m, cb, ff)
	a = m.M
	ab = kO
	goto cQ
cR:
	fh = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fh {
		goto aP
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fi
	if fi != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aP:
	kP = m.G22
	if ab == kP {
		goto M
	}
	kQ = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[150])))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+24))
	kR = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(kR)+72))
	if fk == 0 {
		goto cS
	}
	kS = m.T0[fk].(func(*base.Module, int32, int32) int32)(m, cc, fj)
	a = m.M
	V = kS
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = V
	fl = 317
	if V == 0 {
		A = d
		B = j
		C = fl
		goto b
	}
	kU = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[150])))
	cd = *(*int32)(unsafe.Add(a, uint32(c)+48))
	kV = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(kV)+76))
	if fn == 0 {
		goto cU
	}
	kW = m.T0[fn].(func(*base.Module, int32, int32, int32) int32)(m, cd, fm, V)
	a = m.M
	fo = kW
cV:
	if fo < 0 {
		A = d
		B = j
		C = fl
		goto b
	}
	fp = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fp {
		goto M
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fq
	if fq != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
M:
	kY = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[151])))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+24))
	kZ = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(kZ)+72))
	if fs == 0 {
		goto cW
	}
	k0 = m.T0[fs].(func(*base.Module, int32, int32) int32)(m, ce, fr)
	a = m.M
	ac = k0
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ac
	if ac != 0 {
		goto cY
	}
	f = l1
	e = d
	g = j
	h = 0
	i = 318
	goto a
cS:
	kT = m.Env.PyObject_GetAttr(m, cc, fj)
	a = m.M
	V = kT
	goto cT
cU:
	kX = m.Env.PyObject_SetAttr(m, cd, fm, V)
	a = m.M
	fo = kX
	goto cV
cW:
	k1 = m.Env.PyObject_GetAttr(m, ce, fr)
	a = m.M
	ac = k1
	goto cX
cY:
	ft = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ft {
		goto aQ
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fu
	if fu != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	k2 = m.G21
	if ac != k2 {
		goto cZ
	}
	k3 = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[151])))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+48))
	k4 = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(k4)+76))
	if fw == 0 {
		goto c0
	}
	k5 = m.G21
	k6 = m.T0[fw].(func(*base.Module, int32, int32, int32) int32)(m, cf, fv, k5)
	a = m.M
	fx = k6
c1:
	if !(0 <= fx) {
		f = l1
		e = d
		g = j
		h = 0
		i = 319
		goto a
	}
cZ:
	k9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	la = *(*int32)(unsafe.Add(a, uint32(c)+40))
	lb = *(*int32)(unsafe.Add(a, uint32(c)+48))
	lc = m.Env.PyObject_SetItem(m, k9, la, lb)
	a = m.M
	if 0 <= lc {
		goto ci
	}
	A = d
	B = j
	C = 320
	goto b
c0:
	k7 = m.G21
	k8 = m.Env.PyObject_SetAttr(m, cf, fv, k7)
	a = m.M
	fx = k8
	goto c1
bT:
	lg = m.Env.PyObject_GetAttr(m, cg, fE)
	a = m.M
	I = lg
	goto bU
bV:
	lk = m.Env.PyObject_GetAttr(m, I, fH)
	a = m.M
	ae = lk
	goto bW
bX:
	lp = m.Env.PyObject_GetAttr(m, ch, fN)
	a = m.M
	J = lp
	goto bY
bZ:
	lt = m.Env.PyObject_GetAttr(m, J, fQ)
	a = m.M
	af = lt
	goto b0
b1:
	ly = m.Env.PyObject_GetAttr(m, ci, fW)
	a = m.M
	K = ly
	goto b2
b3:
	lC = m.Env.PyObject_GetAttr(m, K, fZ)
	a = m.M
	ag = lC
	goto b4
b5:
	lH = m.Env.PyObject_GetAttr(m, cj, f5)
	a = m.M
	L = lH
	goto b6
b7:
	lL = m.Env.PyObject_GetAttr(m, L, f8)
	a = m.M
	ah = lL
	goto b8
bl:
	p = *(*int32)(unsafe.Add(a, uint32(c)+60))
	cq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cq {
		g4 = cq
		goto c2
	}
	g3 = cq + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = g3
	g4 = g3
c2:
	mH = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if mH < 1 {
		cx = g4
		goto aR
	}
	cr = 0
c3:
	mI = *(*int32)(unsafe.Add(a, uint32(p)+12))
	o = *(*int32)(unsafe.Add(a, uint32(mI+cr<<2)))
	g5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < g5 {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = g5 + 1
c4:
	g6 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	mJ = m.G29
	if g6 == mJ {
		goto c5
	}
	mK = m.G28
	if g6 != mK {
		goto c6
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if g7 != 2 {
		aS = g7
		goto aS
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(g8)))
	g9 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < g9 {
		ha = g8
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = g9 + 1
	mL = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ha = mL
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(ha)+4))
	hb = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < hb {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = hb + 1
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = br
	aV = br
	aW = bq
aT:
	hj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hj {
		al = aV
		aY = aW
		goto n
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hk
	if hk == 0 {
		hq = aV
		hr = o
		hs = aW
		goto aU
	}
	al = aV
	aY = aW
n:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aY
	if bs == 0 {
		goto N
	}
	ht = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ht {
		goto N
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = hu
	if hu != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
N:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = al
	hv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = hv
	if bt == hv {
		z = al
		goto aV
	}
	hw = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < hw {
		z = al
		goto aV
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = hx
	if hx != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
c9:
	mW = *(*int32)(unsafe.Add(a, uint32(c)+56))
	z = mW
aV:
	hy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = hy
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = hy
	mX = m.G5
	if z != mX {
		goto da
	}
	hz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = hz
	hA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = hA + 19817
	mY = m.G4
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	m0 = m.Env.PyErr_Format(m, mZ, hA+122409, b+128)
	a = m.M
	hG = hz
db:
	f = l1
	e = p
	g = hG
	h = 0
	i = 326
	goto a
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = g2
	O = g1
	P = 325
	goto d
aX:
	gW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gW {
		goto aY
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gX
	if gX != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aY:
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cp
	gY = 325
	mx = Fn4239(m)
	a = m.M
	if mx != 0 {
		O = cp
		P = gY
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = gV
	gZ = m.G1
	if at != 0 {
		goto dc
	}
	g0 = 27185
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gZ + g0
	my = m.G17
	mz = *(*int32)(unsafe.Add(a, uint32(my)))
	mA = m.Env.PyErr_Format(m, mz, gZ+52540, b+112)
	a = m.M
	O = cp
	P = gY
	goto d
aa:
	gT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = gT
	if 1073741823 < co {
		goto aZ
	}
	gU = co + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gU
	if gU != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aZ:
	mr = *(*int32)(unsafe.Add(a, uint32(b)+208))
	ms = *(*int32)(unsafe.Add(a, uint32(b)+204))
	mt = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn4225(m, ai, mr, ms, mt)
	a = m.M
	mu = *(*int32)(unsafe.Add(a, uint32(b)+220))
	mv = *(*int32)(unsafe.Add(a, uint32(b)+216))
	mw = *(*int32)(unsafe.Add(a, uint32(b)+212))
	Fn4162(m, ai, mu, mv, mw)
	a = m.M
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = au
	Q = ai
	u = gT
	R = 323
	goto c
de:
	mq = *(*int32)(unsafe.Add(a, uint32(N)))
	co = mq
	goto aa
ad:
	m.Env.X_Py_Dealloc(m, gB)
	a = m.M
	aQ = gC
	aR = gD
	goto k
bq:
	s = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if s != 0 {
		goto df
	}
	g1 = l
	g2 = 0
	goto aW
dg:
	aL = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = aL
	gs = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gs {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = gs + 1
dh:
	aM = *(*int32)(unsafe.Add(a, uint32(l)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aM
	gt = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gt {
		aN = aL
		aO = aM
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = gt + 1
	aN = aL
	aO = aM
	goto ac
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	if aK < 3 {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	lV = m.G1
	lW = m.G17
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	lY = m.Env.PyErr_Format(m, lX, lV+122329, b+80)
	a = m.M
	O = l
	P = 325
	goto d
bp:
	gn = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if gn == 2 {
		goto dg
	}
	aK = gn
	goto ab
di:
	gp = 325
	if aK < 0 {
		O = l
		P = gp
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aK
	gq = m.G1
	if aK == 1 {
		goto dj
	}
	gr = 27185
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gq + gr
	lZ = m.G17
	l3 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	l4 = m.Env.PyErr_Format(m, l3, gq+52540, b+96)
	a = m.M
	O = l
	P = gp
	goto d
dj:
	gr = 122704
	goto dk
df:
	gw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gw {
		goto a0
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gx
	if gx != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
a0:
	l5 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(l5)+112))
	at = m.T0[cm].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = at
	if at == 0 {
		gV = 0
		goto aX
	}
	aP = m.T0[cm].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aP
	if aP == 0 {
		gV = 1
		goto aX
	}
	gy = 0
	l6 = m.T0[cm].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	l7 = Fn4237(m, l6)
	a = m.M
	if l7 < gy {
		g1 = gy
		g2 = s
		goto aW
	}
	gz = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gz {
		aQ = at
		aR = aP
		goto k
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gA
	if gA != 0 {
		aQ = at
		aR = aP
		goto k
	}
	gB = s
	gC = at
	gD = aP
	goto ad
bt:
	me = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[144])))
	aj = Fn4238(m, gE, 0, mf, b+232, b+196)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aj
	if aj == 0 {
		gH = 0
		*(*int32)(unsafe.Add(a, uint32(b)+244)) = gH
		O = gH
		P = 326
		goto d
	}
	gI = cl + 1
	gJ = 0
	Fn4119(m, gJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = gJ
	mg = *(*int32)(unsafe.Add(a, uint32(b)+196))
dl:
	mh = *(*int32)(unsafe.Add(a, uint32(b)+232))
	mi = Fn4236(m, aj, mh, b+228, b+224, b+236, mg)
	a = m.M
	switch mi + 1 {
	case 0:
		gQ = 326
		goto dm
	case 1:
		goto dn
	default:
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+40))
	mj = *(*int32)(unsafe.Add(a, uint32(b)+224))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = mj
	if bo == 0 {
		goto O
	}
	gK = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gK {
		goto O
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gL
	if gL != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
O:
	bp = *(*int32)(unsafe.Add(a, uint32(c)+52))
	mk = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = mk
	gM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = gM
	if bp == gM {
		goto P
	}
	gN = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gN {
		goto P
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gO
	if gO != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
P:
	gP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = gP
	ml = *(*int32)(unsafe.Add(a, uint32(c)+44))
	mm = *(*int32)(unsafe.Add(a, uint32(c)+40))
	mn = *(*int32)(unsafe.Add(a, uint32(c)+52))
	mo = m.Env.PyObject_SetItem(m, ml, mm, mn)
	a = m.M
	if gP <= mo {
		goto dl
	}
	gQ = 327
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	O = aj
	P = gQ
	goto d
dn:
	gR = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gR {
		goto a1
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gS
	if gS != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
a1:
	mp = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if gI < mp {
		cl = gI
		goto bn
	}
	goto de
dc:
	g0 = 122704
	goto dd
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cB
	A = p
	B = cz
	C = cA
	goto b
a2:
	h2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < h2 {
		goto a3
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = h3
	if h3 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
a3:
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cy
	h4 = 325
	ni = Fn4239(m)
	a = m.M
	if ni != 0 {
		A = p
		B = cy
		C = h4
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = h1
	h5 = m.G1
	if av != 0 {
		goto do
	}
	h6 = 27185
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = h5 + h6
	nj = m.G17
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	nl = m.Env.PyErr_Format(m, nk, h5+52540, b+176)
	a = m.M
	f = l1
	e = p
	g = cy
	h = 0
	i = h4
	goto a
aR:
	if 1073741823 < cx {
		goto a4
	}
	hX = cx + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = hX
	if hX != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
a4:
	hY = m.G5
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	if 1073741823 < hZ {
		cO = hY
		goto o
	}
	h0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(h0))) = hZ + 1
	cO = h0
	goto o
dq:
	nh = *(*int32)(unsafe.Add(a, uint32(p)))
	cx = nh
	goto aR
aU:
	m.Env.X_Py_Dealloc(m, hr)
	a = m.M
	al = hq
	aY = hs
	goto n
c6:
	hl = 325
	t = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if t != 0 {
		goto dr
	}
	cz = o
	cA = hl
	cB = 0
	goto Q
ds:
	aT = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = aT
	hh = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < hh {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = hh + 1
dt:
	aU = *(*int32)(unsafe.Add(a, uint32(o)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aU
	hi = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < hi {
		aV = aU
		aW = aT
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = hi + 1
	aV = aU
	aW = aT
	goto aT
aS:
	hd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = hd
	if aS < 3 {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 2
	mM = m.G1
	mN = m.G17
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	mP = m.Env.PyErr_Format(m, mO, mM+122329, b+144)
	a = m.M
	cs = 325
a5:
	f = l1
	e = p
	g = o
	h = hd
	i = cs
	goto a
c5:
	hc = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if hc == 2 {
		goto ds
	}
	aS = hc
	goto aS
du:
	he = 325
	if aS < 0 {
		cs = he
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aS
	hf = m.G1
	if aS == 1 {
		goto dv
	}
	hg = 27185
dw:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hf + hg
	mQ = m.G17
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	mS = m.Env.PyErr_Format(m, mR, hf+52540, b+160)
	a = m.M
	cs = he
	goto a5
dv:
	hg = 122704
	goto dw
dr:
	hm = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hm {
		goto a6
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hn
	if hn != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
a6:
	mT = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(mT)+112))
	av = m.T0[ct].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = av
	if av == 0 {
		h1 = 0
		goto a2
	}
	aX = m.T0[ct].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aX
	if aX == 0 {
		h1 = 1
		goto a2
	}
	mU = m.T0[ct].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	mV = Fn4237(m, mU)
	a = m.M
	if !(0 <= mV) {
		cz = 0
		cA = hl
		cB = t
		goto Q
	}
	ho = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ho {
		al = aX
		aY = av
		goto n
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hp
	if hp != 0 {
		al = aX
		aY = av
		goto n
	}
	hq = aX
	hr = t
	hs = av
	goto aU
a7:
	hM = cr + 1
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 0
dx:
	m8 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	m9 = Fn4236(m, ax, m8, b+232, b+224, b+236, hL)
	a = m.M
	switch m9 + 1 {
	case 0:
		hT = 326
		goto dy
	case 1:
		goto dz
	default:
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+40))
	na = *(*int32)(unsafe.Add(a, uint32(b)+224))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = na
	if bu == 0 {
		goto R
	}
	hN = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < hN {
		goto R
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = hO
	if hO != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
R:
	bv = *(*int32)(unsafe.Add(a, uint32(c)+52))
	nb = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = nb
	hP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = hP
	if bv == hP {
		goto S
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < hQ {
		goto S
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = hR
	if hR != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
S:
	hS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = hS
	nc = *(*int32)(unsafe.Add(a, uint32(c)+44))
	nd = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ne = *(*int32)(unsafe.Add(a, uint32(c)+52))
	nf = m.Env.PyObject_SetItem(m, nc, nd, ne)
	a = m.M
	if hS <= nf {
		goto dx
	}
	hT = 327
dy:
	hU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = hU
	f = l1
	e = p
	g = ax
	h = hU
	i = hT
	goto a
a8:
	ax = am
	hL = 0
	goto a7
f:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = X
	if X != 0 {
		ax = X
		hL = aw
		goto a7
	}
	hK = 0
	cz = hK
	cA = 326
	cB = hK
	goto Q
dA:
	m7 = m.Env.PyObject_GetIter(m, z)
	a = m.M
	X = m7
	aw = 0
	goto f
dB:
	hH = *(*int32)(unsafe.Add(a, uint32(am)+4))
	m5 = m.G29
	if hH == m5 {
		goto a8
	}
	m6 = m.G28
	if hH == m6 {
		goto a8
	}
	cv = m.Env.PyObject_GetIter(m, am)
	a = m.M
	cw = 0
	hI = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hI {
		X = cv
		aw = cw
		goto f
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = hJ
	if hJ != 0 {
		X = cv
		aw = cw
		goto f
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	X = cv
	aw = cw
	goto f
da:
	hB = *(*int32)(unsafe.Add(a, uint32(z)+4))
	m1 = m.G9
	m2 = m.G1
	if hB == m1 {
		goto dC
	}
	hC = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[144])))
	m3 = m.G33
	if hB != m3 {
		goto dD
	}
dC:
	m4 = m.Env.PyDict_Size(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = m4
	hD = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hD {
		X = z
		aw = 1
		goto f
	}
	hE = 1
	*(*int32)(unsafe.Add(a, uint32(z))) = hD + hE
	X = z
	aw = hE
	goto f
dD:
	hF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = hF
	if hC == hF {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = z
	am = m.Env.PyObject_VectorcallMethod(m, hC, b+184, int32(-2147483647), int32(0))
	a = m.M
	if am != 0 {
		goto dB
	}
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cu
	hG = cu
	goto db
dz:
	hV = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hV {
		goto a9
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hW
	if hW != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
a9:
	ng = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if hM < ng {
		cr = hM
		goto c3
	}
	goto dq
do:
	h6 = 122704
	goto dp
be:
	nn = *(*int32)(unsafe.Add(a, uint32(ip)+4))
	v = nn
	goto bf
u:
	nB = m.Env.PyErr_GivenExceptionMatches(m, v, w)
	a = m.M
	cN = nB
	goto V
U:
	if iq&67108864 == 0 {
		goto u
	}
	cG = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if 1 <= cG {
		goto dE
	}
	cM = 0
ba:
	cN = cM
	goto V
g:
	iw = aZ
	goto bj
bh:
	cF = v
dF:
	if cF == 0 {
		goto dG
	}
	iv = *(*int32)(unsafe.Add(a, uint32(cF)+128))
	if iv != w {
		cF = iv
		goto dF
	}
	aZ = ir
	goto g
bi:
	cD = cC + 16
	cE = is + -1
dH:
	it = *(*int32)(unsafe.Add(a, uint32(cD)))
	iu = base.B2i32(it == w)
	if it == w {
		aZ = iu
		goto g
	}
	if cE != 0 {
		cD = cD + 4
		cE = cE + -1
		goto dH
	}
	aZ = iu
	goto g
dG:
	nu = m.G15
	aZ = base.B2i32(w == nu)
	goto g
dE:
	cH = w + 16
	ix = cG
dI:
	nv = *(*int32)(unsafe.Add(a, uint32(cH)))
	if v == nv {
		goto dJ
	}
	iy = ix + -1
	if iy != 0 {
		cH = cH + 4
		ix = iy
		goto dI
	}
	cI = 0
dK:
	ay = *(*int32)(unsafe.Add(a, uint32(w+16+cI<<2)))
	nw = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	nx = *(*int32)(unsafe.Add(a, uint32(nw)+84))
	if -1 < nx {
		goto i
	}
	ny = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+87)))
	if ny&64 == 0 {
		goto i
	}
	bE = 1
	if v == ay {
		a0 = bE
		goto j
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(v)+172))
	if cJ == 0 {
		goto dL
	}
	iz = *(*int32)(unsafe.Add(a, uint32(cJ)+8))
	if iz < 1 {
		goto i
	}
	cK = cJ + 16
	iA = iz
dM:
	nz = *(*int32)(unsafe.Add(a, uint32(cK)))
	if nz == ay {
		a0 = bE
		goto j
	}
	iB = iA + -1
	if iB == 0 {
		goto i
	}
	cK = cK + 4
	iA = iB
	goto dM
dJ:
	cM = 1
	goto ba
j:
	cM = a0
	goto ba
dN:
	a0 = 0
	goto j
i:
	iD = cI + 1
	if iD != cG {
		cI = iD
		goto dK
	}
	goto dN
dL:
	cL = v
dO:
	if cL == 0 {
		goto dP
	}
	iC = *(*int32)(unsafe.Add(a, uint32(cL)+128))
	if iC != ay {
		cL = iC
		goto dO
	}
	a0 = bE
	goto j
dP:
	nA = m.G15
	if ay == nA {
		a0 = bE
		goto j
	}
	goto i
W:
	m.Env.X_Py_Dealloc(m, iN)
	a = m.M
	goto e
bk:
	m.Env.PyException_SetCause(m, az, a1)
	a = m.M
	nE = m.G6
	nF = *(*int32)(unsafe.Add(a, uint32(nE)))
	m.Env.PyErr_SetObject(m, nF, az)
	a = m.M
	iL = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < iL {
		goto e
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = iM
	if iM != 0 {
		goto e
	}
	iN = az
	goto W
}
func Fn4522(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ip, b, cJ, iq, bd, cK, bG, cL, bH, cM, ir, is, bI, cN, bJ, cO int32
	var be, it, iu, iv, iw, ix, cP, bK, bL, cQ, iy, cR, cS, bM, au, av int32
	var iz, iA, iB, iC, cT, d, c, cU, cV, iD, iE, cW, iF, iG, iH, p int32
	var z, cX, iI, aN, iJ, iK, bN, iL, iM, iN, cY, G, iO, iP, iQ, iR int32
	var iS, bO, cZ, c0, c1, iT, aO, c2, c3, c4, iU, iV, c5, iW, iX, iY int32
	var R, c6, iZ, c7, i0, c8, i1, i2, Y, c9, da, db, dc, dd, de, df int32
	var i3, i4, H, dg, i5, i6, dh, i7, i8, i9, aw, bP, ja, jb, bf, bQ int32
	var di, dj, dk, dl, bR, aP, dm, dn, aQ, do, dp, dq, dr, ds, dt, bS int32
	var bT, du, dv, dw, dx, jc, jd, dy, je, jf, jg, q, dz, jh, aR, ji int32
	var jj, bU, jk, jl, jm, dA, I, jn, jo, jp, jq, jr, bV, dB, dC, dD int32
	var js, aS, dE, dF, jt, dG, ju, dH, jv, jw, jx, jy, dI, bW, dJ, dK int32
	var jz, jA, dL, jB, jC, jD, r, dM, jE, aT, jF, jG, bX, jH, jI, jJ int32
	var dN, J, jK, jL, jM, jN, jO, bY, dO, dP, dQ, jP, aU, dR, dS, dT int32
	var dU, jQ, jR, dV, jS, jT, jU, ax, dW, dX, jV, jW, bg, dY, dZ, d0 int32
	var d1, d2, d3, Z, d4, jX, jY, d5, jZ, j0, j1, s, d6, j2, aV, j3 int32
	var j4, bZ, j5, j6, j7, d7, K, j8, j9, ka, kb, kc, b0, d8, d9, ea int32
	var kd, aW, eb, ec, ke, ed, kf, ee, kg, kh, ki, kj, ef, eg, eh, ei int32
	var ej, kk, kl, ek, km, kn, ko, aa, b1, kp, kq, bh, el, em, en, eo int32
	var ep, eq, er, ab, es, kr, ks, et, kt, ku, kv, t, eu, kw, aX, kx int32
	var ky, b2, kz, kA, kB, ev, L, kC, kD, kE, kF, kG, b3, ew, ex, ey int32
	var kH, aY, ez, eA, kI, eB, kJ, eC, kK, kL, kM, kN, eD, eE, eF, eG int32
	var eH, kO, kP, eI, u, eJ, eK, aZ, eL, eM, eN, eO, eP, eQ, eR, kQ int32
	var kR, eS, bi, eT, eU, eV, eW, a0, eX, kS, kT, eY, kU, kV, kW, ac int32
	var eZ, e0, kX, kY, e1, e2, e3, a1, A, e4, kZ, k0, e5, k1, k2, k3 int32
	var ad, b4, b5, k4, k5, C, e6, e7, e8, k6, k7, e9, fa, b6, k8, fb int32
	var b7, fc, fd, ae, S, k9, la, fe, ay, lb, b8, ff, b9, fg, ca, fh int32
	var lc, cb, cc, fi, fj, ld, le, lf, fk, fl, fm, lg, fn, lh, fo, li int32
	var lj, B, fp, lk, ll, bj, fq, cd, fr, fs, ft, fu, fv, fw, a2, ce int32
	var D, fx, fy, lm, ln, fz, fA, fB, T, lo, cf, lp, cg, fC, fD, bk int32
	var fE, lq, lr, fF, ls, lt, lu, n, ch, fG, af, lv, lw, fH, fI, lx int32
	var ly, fJ, fK, lz, lA, fL, fM, lB, lC, fN, fO, lD, lE, fP, fQ, lF int32
	var lG, fR, fS, lH, lI, fT, fU, fV, lJ, lK, U, fW, fX, lL, fY, lM int32
	var fZ, lN, lO, N, f0, f1, f2, f3, lP, lQ, ci, cj, f4, f5, f6, f7 int32
	var a3, f8, ck, f9, E, ga, gb, cl, lR, lS, lT, lU, gc, gd, ge, gf int32
	var gg, gh, lV, lW, gi, lX, lY, lZ, V, gj, l4, gk, gl, bl, l5, l6 int32
	var l7, gm, W, gn, gp, gq, l8, l9, ma, gr, gs, gt, gu, gv, gw, gx int32
	var mb, mc, gy, md, me, mf, ag, cm, gz, mg, mh, gA, gB, gC, mi, mj int32
	var gD, cn, co, gE, gF, az, mk, bm, ml, mm, a4, gG, gH, gI, gJ, mn int32
	var mo, gK, mp, mq, mr, ah, gL, ms, mt, gM, gN, gO, gP, mu, mv, gQ int32
	var F, gR, gS, gT, gU, mw, mx, my, mz, gV, gW, gX, gY, gZ, g0, o int32
	var g1, g2, mA, mB, g3, mC, mD, mE, X, cp, cq, mF, g4, mG, mH, mI int32
	var mJ, mK, mL, ai, g5, g6, g7, mM, mN, O, mO, P, g8, g9, mP, mQ int32
	var mR, cr, ha, mS, hb, hc, mT, hd, mU, he, mV, mW, v, hf, mX, mY int32
	var a5, mZ, m0, bn, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr int32
	var hs, ht, hu, m1, hv, hw, m2, m3, aj, hx, m4, m5, aA, hy, hz, hA int32
	var hB, cs, hC, m6, m7, hD, bo, hE, hF, hG, hH, hI, bp, a6, a7, a8 int32
	var a9, ak, al, ct, hJ, w, x, y, hK, hL, hM, hN, hO, cu, bq, br int32
	var hP, aB, aC, hQ, bs, bt, hR, hS, hT, hU, cv, cw, hV, am, an, ao int32
	var ap, cx, hW, hX, aq, ar, as, at, i, j, k, l, hY, hZ, e, f int32
	var g, h, cy, cz, cA, cB, cC, bu, h0, h1, bv, bw, bx, by, bz, cD int32
	var h2, h3, aD, aE, aF, aG, aH, h4, cE, aI, cF, cG, cH, cI, h5, h6 int32
	var aJ, aK, Q, aL, aM, bA, h7, h8, h9, ia, ib, ic, id, ie, bB, ig int32
	var ih, bC, ii, ij, ba, bD, m8, m9, na, bE, ik, il, bF, im, in, io int32
	var bb, bc int32
	var nb int64
	_, _, _ = iv, mI, na
	ip = m.G0
	b = ip - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	cJ = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = iq
	nb = *(*int64)(unsafe.Add(a, uint32(cJ)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = nb
	if l3 == 0 {
		goto U
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bd < 0 {
		goto m
	}
	if bd == 0 {
		goto U
	}
	cK = l1 + l2<<2
	switch l2 {
	case 0:
		goto bc
	case 1:
		goto V
	case 2:
		goto bd
	default:
	}
be:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	be = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = be + 67038
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = be + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = be + 27185
	it = m.G10
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	iv = m.Env.PyErr_Format(m, iu, be+122245, b+16)
	a = m.M
n:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bF == 0 {
		goto E
	}
	im = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < im {
		goto E
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = in
	if in != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
E:
	io = m.G1
	Fn4444(m, io+66970, 250, io+2932)
	a = m.M
	bb = b
	bc = 0
o:
	m.G0 = bb + 128
	return bc
m:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bE == 0 {
		goto n
	}
	ik = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < ik {
		goto n
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = il
	if il != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	goto n
h:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	bD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bD + 67038
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bD + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bD + 27185
	m8 = m.G10
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	na = m.Env.PyErr_Format(m, m9, bD+122245, b+48)
	a = m.M
	goto m
bf:
	ba = au + 2
	goto h
bg:
	ba = au + 3
	goto h
p:
	d = *(*int32)(unsafe.Add(a, uint32(b)+80))
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iD = m.G9
	iE = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[157])))
	if cV == iD {
		goto bh
	}
	iF = m.G33
	if cV != iF {
		goto bi
	}
bh:
	iG = Fn4498(m, c, cW)
	a = m.M
	p = iG
bj:
	z = 0
	if p != 0 {
		goto bk
	}
	cX = 0
	e = cX
	f = z
	g = cX
	h = 261
a:
	cy = 0
	cz = e
	cA = f
	cB = g
	cC = h
bl:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bu == 0 {
		goto F
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < h0 {
		goto F
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = h1
	if h1 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
F:
	if cz == 0 {
		goto bm
	}
	bv = cz
	bw = cy
	bx = cA
	by = cB
	bz = cC
bn:
	cD = 0
	h2 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < h2 {
		aD = cD
		aE = bw
		aF = bx
		aG = by
		aH = bz
		goto i
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = h3
	if h3 != 0 {
		aD = cD
		aE = bw
		aF = bx
		aG = by
		aH = bz
		goto i
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
	aD = cD
	aE = bw
	aF = bx
	aG = by
	aH = bz
i:
	h4 = m.G1
	Fn4444(m, h4+66970, aH, h4+2932)
	a = m.M
	cE = aD
	aI = aE
	cF = b
	cG = 0
	cH = aF
	cI = aG
W:
	if aI == 0 {
		goto G
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < h5 {
		goto G
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = h6
	if h6 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
G:
	aJ = cE
	aK = cI
	Q = cF
	aL = cG
	aM = cH
X:
	bA = *(*int32)(unsafe.Add(a, uint32(Q)+124))
	if bA == 0 {
		goto H
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < h7 {
		goto H
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = h8
	if h8 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
H:
	if aK == 0 {
		goto I
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < h9 {
		goto I
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ia
	if ia != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
I:
	if aM == 0 {
		goto J
	}
	ib = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ib {
		goto J
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ic
	if ic != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
J:
	if aJ == 0 {
		goto K
	}
	id = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < id {
		goto K
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ie
	if ie != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
K:
	bB = *(*int32)(unsafe.Add(a, uint32(Q)+80))
	if bB == 0 {
		goto L
	}
	ig = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ig {
		goto L
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = ih
	if ih != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
L:
	bC = *(*int32)(unsafe.Add(a, uint32(Q)+84))
	if bC == 0 {
		bb = Q
		bc = aL
		goto o
	}
	ii = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < ii {
		bb = Q
		bc = aL
		goto o
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = ij
	if ij != 0 {
		bb = Q
		bc = aL
		goto o
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
	bb = Q
	bc = aL
	goto o
Y:
	cP = (2 - l2) & 3
	if cP == 0 {
		bM = l2
		goto bo
	}
	bK = l2
	bL = b + 80 + l2<<2
	cQ = cP
bp:
	iy = *(*int32)(unsafe.Add(a, uint32(bL)))
	if iy == 0 {
		ba = bK
		goto h
	}
	cR = bK + 1
	cS = cQ + -1
	if cS != 0 {
		bK = cR
		bL = bL + 4
		cQ = cS
		goto bp
	}
	bM = cR
bo:
	if uint32(l2+1) < 3 {
		goto p
	}
	au = bM
	av = b + 80 + bM<<2
bq:
	iz = *(*int32)(unsafe.Add(a, uint32(av)))
	if iz == 0 {
		ba = au
		goto h
	}
	iA = *(*int32)(unsafe.Add(a, uint32(av+4)))
	if iA != 0 {
		goto br
	}
	ba = au + 1
	goto h
bc:
	iw = m.G1
	ix = Fn4485(m, l3, cK, b+104, b+80, l2, bd, iw+67038)
	a = m.M
	if ix < 0 {
		goto m
	}
	goto Y
U:
	if l2 != 2 {
		goto be
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l1)))
	cN = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < cN {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = cN + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < cO {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = cO + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bJ
	goto p
V:
	bH = *(*int32)(unsafe.Add(a, uint32(l1)))
	cM = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < cM {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = cM + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bH
	ir = m.G1
	is = Fn4485(m, l3, cK, b+104, b+80, l2, bd, ir+67038)
	a = m.M
	if is < 0 {
		goto m
	}
	if 1 < uint32(l2) {
		goto p
	}
	goto Y
bd:
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < cL {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = cL + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bG
	goto V
br:
	iB = *(*int32)(unsafe.Add(a, uint32(av+8)))
	if iB == 0 {
		goto bf
	}
	iC = *(*int32)(unsafe.Add(a, uint32(av+12)))
	if iC == 0 {
		goto bg
	}
	cT = au + 4
	if cT != 2 {
		au = cT
		av = av + 16
		goto bq
	}
	goto p
bi:
	iH = m.Env.PyObject_GetItem(m, c, cW)
	a = m.M
	p = iH
	goto bj
bm:
	aD = 0
	aE = cy
	aF = cA
	aG = cB
	aH = cC
	goto i
bk:
	iI = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[158])))
	iJ = m.G5
	if aN != iJ {
		goto bw
	}
	iK = m.G5
	if p != iK {
		goto q
	}
	aO = 1
r:
	c2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c2 {
		goto Z
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c3
	if c3 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Z:
	if aO == 0 {
		goto aa
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iU = m.G9
	iV = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[159])))
	if c4 == iU {
		goto bx
	}
	iW = m.G33
	if c4 != iW {
		goto by
	}
bx:
	iX = Fn4498(m, c, c5)
	a = m.M
	R = iX
bz:
	if R != 0 {
		goto bA
	}
	c6 = 0
	e = c6
	f = z
	g = c6
	h = 262
	goto a
b:
	hY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hY {
		e = j
		f = z
		g = k
		h = l
		goto a
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hZ
	if hZ != 0 {
		e = j
		f = z
		g = k
		h = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	e = j
	f = z
	g = k
	h = l
	goto a
e:
	if aq == 0 {
		e = ar
		f = z
		g = as
		h = at
		goto a
	}
	i = aq
	j = ar
	k = as
	l = at
	goto b
j:
	cx = 0
	hW = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hW {
		aq = an
		ar = cx
		as = ao
		at = ap
		goto e
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = hX
	if hX != 0 {
		aq = an
		ar = cx
		as = ao
		at = ap
		goto e
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	aq = an
	ar = cx
	as = ao
	at = ap
	goto e
M:
	hV = 0
	am = cv
	an = hV
	ao = hV
	ap = cw
	goto j
bB:
	iT = m.Env.PyUnicode_Equal(m, p, aN)
	a = m.M
	aO = base.B2i32(iT != 0)
	goto r
q:
	cY = 261
	G = m.Env.PyObject_RichCompare(m, p, aN, int32(2))
	a = m.M
	if G == 0 {
		cv = p
		cw = cY
		goto M
	}
	iO = m.G22
	if G == iO {
		goto ab
	}
	iP = m.G21
	if G == iP {
		goto ab
	}
	iQ = m.G5
	if G != iQ {
		goto bC
	}
ab:
	iR = m.G22
	bO = base.B2i32(G == iR)
bD:
	cZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cZ {
		goto ac
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = c0
	if c0 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ac:
	c1 = 0
	if c1 <= bO {
		aO = bO
		goto r
	}
	am = p
	an = 0
	ao = c1
	ap = cY
	goto j
bw:
	bN = *(*int32)(unsafe.Add(a, uint32(p)+4))
	iL = m.G25
	if bN == iL {
		goto q
	}
	iM = m.G24
	if bN != iM {
		goto bE
	}
	if p != aN {
		goto q
	}
	aO = 1
	goto r
bE:
	iN = m.G26
	if bN != iN {
		goto q
	}
	if p != aN {
		goto bB
	}
	aO = 1
	goto r
bC:
	iS = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	bO = iS
	goto bD
ad:
	hU = 0
	aD = hR
	aE = hU
	aF = hS
	aG = hU
	aH = hT
	goto i
s:
	hR = bs
	hS = 0
	hT = bt
	goto ad
f:
	hQ = 0
	e = aB
	f = hQ
	g = hQ
	h = aC
	goto a
aa:
	dx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jc = m.G9
	jd = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[157])))
	if dx == jc {
		goto bF
	}
	je = m.G33
	if dx != je {
		goto bG
	}
bF:
	jf = Fn4498(m, c, dy)
	a = m.M
	q = jf
bH:
	if q != 0 {
		goto bI
	}
	dz = 0
	e = dz
	f = z
	g = dz
	h = 265
	goto a
by:
	iY = m.Env.PyObject_GetItem(m, c, c5)
	a = m.M
	R = iY
	goto bz
bA:
	iZ = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[160])))
	i0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(i0)+72))
	if c8 == 0 {
		goto bJ
	}
	i1 = m.T0[c8].(func(*base.Module, int32, int32) int32)(m, d, c7)
	a = m.M
	Y = i1
bK:
	c9 = 262
	if Y == 0 {
		cv = R
		cw = c9
		goto M
	}
	da = 0
	db = m.Env.PySequence_Contains(m, Y, R)
	a = m.M
	if db < da {
		am = R
		an = Y
		ao = da
		ap = c9
		goto j
	}
	dc = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dc {
		goto ae
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dd
	if dd != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ae:
	de = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < de {
		goto af
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = df
	if df != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
af:
	if db != 0 {
		goto aa
	}
	i3 = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[161])))
	H = Fn4437(m, i4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = H
	if H != 0 {
		goto bL
	}
	dt = 0
bM:
	bs = dt
	bt = 263
	goto s
bJ:
	i2 = m.Env.PyObject_GetAttr(m, d, c7)
	a = m.M
	Y = i2
	goto bK
bN:
	Fn4495(m, aQ)
	a = m.M
	bS = 0
	bT = 263
	du = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < du {
		aB = bS
		aC = bT
		goto f
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dv
	if dv != 0 {
		aB = bS
		aC = bT
		goto f
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	dw = 0
	e = bS
	f = dw
	g = dw
	h = bT
	goto a
bL:
	dg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i5 = m.G9
	i6 = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[159])))
	if dg == i5 {
		goto bO
	}
	i7 = m.G33
	if dg != i7 {
		goto bP
	}
bO:
	i8 = Fn4498(m, c, dh)
	a = m.M
	aw = i8
bQ:
	if aw != 0 {
		goto bR
	}
	bP = 0
	e = bP
	f = bP
	g = bP
	h = 263
	goto a
bP:
	i9 = m.Env.PyObject_GetItem(m, c, dh)
	a = m.M
	aw = i9
	goto bQ
bR:
	ja = *(*int32)(unsafe.Add(a, uint32(H)+4))
	jb = m.G27
	if ja == jb {
		goto bS
	}
	bR = 0
	aP = H
	dm = b + 108
	dn = -2147483647
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aw
	aQ = Fn4447(m, aP, dm, dn)
	a = m.M
	Fn4428(m, bR)
	a = m.M
	do = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < do {
		goto ag
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dp
	if dp != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ag:
	dq = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dq {
		goto ah
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dr
	if dr != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
ah:
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ds
	if aQ != 0 {
		goto bN
	}
	dt = ds
	goto bM
bS:
	bf = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(H)+12))
	di = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < di {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = di + 1
bU:
	dj = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < dj {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = dj + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bf
	dk = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dk {
		goto ai
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dl
	if dl != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ai:
	bR = bQ
	aP = bf
	dm = b + 104
	dn = 2
	goto bT
bG:
	jg = m.Env.PyObject_GetItem(m, c, dy)
	a = m.M
	q = jg
	goto bH
bI:
	jh = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[162])))
	ji = m.G5
	if aR != ji {
		goto bW
	}
	jj = m.G5
	if q != jj {
		goto t
	}
	aS = 1
u:
	dE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dE {
		goto aj
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dF
	if dF != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aj:
	if aS == 0 {
		goto bX
	}
	jt = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[163])))
	ju = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(ju)+76))
	if dH == 0 {
		goto bY
	}
	jv = m.G22
	jw = m.T0[dH].(func(*base.Module, int32, int32, int32) int32)(m, d, dG, jv)
	a = m.M
	dI = jw
bZ:
	bW = 0
	if bW <= dI {
		ct = bW
		goto N
	}
	dJ = 0
	e = bW
	f = dJ
	g = dJ
	h = 266
	goto a
v:
	hP = 0
	i = bq
	j = hP
	k = hP
	l = br
	goto b
b0:
	js = m.Env.PyUnicode_Equal(m, q, aR)
	a = m.M
	aS = base.B2i32(js != 0)
	goto u
t:
	dA = 265
	I = m.Env.PyObject_RichCompare(m, q, aR, int32(2))
	a = m.M
	if I == 0 {
		bq = q
		br = dA
		goto v
	}
	jn = m.G22
	if I == jn {
		goto ak
	}
	jo = m.G21
	if I == jo {
		goto ak
	}
	jp = m.G5
	if I != jp {
		goto b1
	}
ak:
	jq = m.G22
	bV = base.B2i32(I == jq)
b2:
	dB = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dB {
		goto al
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dC
	if dC != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
al:
	dD = 0
	if dD <= bV {
		aS = bV
		goto u
	}
	i = q
	j = dD
	k = 0
	l = dA
	goto b
bW:
	bU = *(*int32)(unsafe.Add(a, uint32(q)+4))
	jk = m.G25
	if bU == jk {
		goto t
	}
	jl = m.G24
	if bU != jl {
		goto b3
	}
	if q != aR {
		goto t
	}
	aS = 1
	goto u
b3:
	jm = m.G26
	if bU != jm {
		goto t
	}
	if q != aR {
		goto b0
	}
	aS = 1
	goto u
b1:
	jr = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	bV = jr
	goto b2
am:
	cu = 0
	e = cu
	f = cu
	g = cu
	h = hO
	goto a
c:
	hK = 0
	hL = m.G5
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	if hM <= 1073741823 {
		goto b4
	}
	cE = x
	aI = w
	cF = b
	cG = hL
	cH = y
	cI = hK
	goto W
N:
	hJ = 0
	w = hJ
	x = ct
	y = hJ
	goto c
bX:
	dK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jz = m.G9
	jA = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[157])))
	if dK == jz {
		goto b5
	}
	jB = m.G33
	if dK != jB {
		goto b6
	}
b5:
	jC = Fn4498(m, c, dL)
	a = m.M
	r = jC
b7:
	if r != 0 {
		goto b8
	}
	dM = 0
	e = dM
	f = z
	g = dM
	h = 267
	goto a
bY:
	jx = m.G22
	jy = m.Env.PyObject_SetAttr(m, d, dG, jx)
	a = m.M
	dI = jy
	goto bZ
b6:
	jD = m.Env.PyObject_GetItem(m, c, dL)
	a = m.M
	r = jD
	goto b7
b8:
	jE = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[160])))
	jF = m.G5
	if aT != jF {
		goto b9
	}
	jG = m.G5
	if r != jG {
		goto w
	}
	aU = 1
x:
	dR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dR {
		goto an
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dS
	if dS != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
an:
	if aU == 0 {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	dT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dT {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dT + 1
cb:
	dU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jQ = m.G9
	jR = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[164])))
	if dU == jQ {
		goto cc
	}
	jS = m.G33
	if dU != jS {
		goto cd
	}
cc:
	jT = Fn4498(m, c, dV)
	a = m.M
	ax = jT
ce:
	dW = 268
	if ax != 0 {
		goto cf
	}
	dX = 0
	e = dX
	f = z
	g = dX
	h = dW
	goto a
cg:
	jP = m.Env.PyUnicode_Equal(m, r, aT)
	a = m.M
	aU = base.B2i32(jP != 0)
	goto x
w:
	dN = 267
	J = m.Env.PyObject_RichCompare(m, r, aT, int32(2))
	a = m.M
	if J == 0 {
		bq = r
		br = dN
		goto v
	}
	jK = m.G22
	if J == jK {
		goto ao
	}
	jL = m.G21
	if J == jL {
		goto ao
	}
	jM = m.G5
	if J != jM {
		goto ch
	}
ao:
	jN = m.G22
	bY = base.B2i32(J == jN)
ci:
	dO = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dO {
		goto ap
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dP
	if dP != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ap:
	dQ = 0
	if dQ <= bY {
		aU = bY
		goto x
	}
	i = r
	j = dQ
	k = 0
	l = dN
	goto b
b9:
	bX = *(*int32)(unsafe.Add(a, uint32(r)+4))
	jH = m.G25
	if bX == jH {
		goto w
	}
	jI = m.G24
	if bX != jI {
		goto cj
	}
	if r != aT {
		goto w
	}
	aU = 1
	goto x
cj:
	jJ = m.G26
	if bX != jJ {
		goto w
	}
	if r != aT {
		goto cg
	}
	aU = 1
	goto x
ch:
	jO = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	bY = jO
	goto ci
aq:
	ct = 0
	goto N
d:
	Fn4428(m, ak)
	a = m.M
	aq = A
	ar = al
	as = a1
	at = 278
	goto e
ar:
	ak = 0
	al = C
	goto d
k:
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	w = a6
	x = a8
	y = a9
	goto c
ca:
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jX = m.G9
	jY = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[157])))
	if d4 == jX {
		goto ck
	}
	jZ = m.G33
	if d4 != jZ {
		goto cl
	}
ck:
	j0 = Fn4498(m, c, d5)
	a = m.M
	s = j0
cm:
	if s != 0 {
		goto cn
	}
	d6 = 0
	e = d6
	f = z
	g = d6
	h = 269
	goto a
cd:
	jU = m.Env.PyObject_GetItem(m, c, dV)
	a = m.M
	ax = jU
	goto ce
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ax
	jV = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	bg = m.Env.PyObject_VectorcallMethod(m, jW, b+104, int32(-2147483646), int32(0))
	a = m.M
	dY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dY {
		goto as
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dZ
	if dZ != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	d0 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < d0 {
		goto at
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = d1
	if d1 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
at:
	if bg == 0 {
		hO = dW
		goto am
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < d2 {
		goto aq
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = d3
	Z = 0
	if d3 == Z {
		a6 = Z
		a7 = bg
		a8 = Z
		a9 = Z
		goto k
	}
	w = Z
	x = Z
	y = Z
	goto c
cl:
	j1 = m.Env.PyObject_GetItem(m, c, d5)
	a = m.M
	s = j1
	goto cm
cn:
	j2 = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[166])))
	j3 = m.G5
	if aV != j3 {
		goto co
	}
	j4 = m.G5
	if s != j4 {
		goto y
	}
	aW = 1
z:
	eb = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eb {
		goto au
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ec
	if ec != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
au:
	if aW == 0 {
		goto cp
	}
	ke = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[163])))
	kf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(kf)+76))
	if ee == 0 {
		goto cq
	}
	kg = m.G22
	kh = m.T0[ee].(func(*base.Module, int32, int32, int32) int32)(m, d, ed, kg)
	a = m.M
	ef = kh
cr:
	eg = 0
	if eg <= ef {
		goto cs
	}
	eh = 0
	e = eg
	f = eh
	g = eh
	h = 270
	goto a
ct:
	kd = m.Env.PyUnicode_Equal(m, s, aV)
	a = m.M
	aW = base.B2i32(kd != 0)
	goto z
y:
	d7 = 269
	K = m.Env.PyObject_RichCompare(m, s, aV, int32(2))
	a = m.M
	if K == 0 {
		bq = s
		br = d7
		goto v
	}
	j8 = m.G22
	if K == j8 {
		goto av
	}
	j9 = m.G21
	if K == j9 {
		goto av
	}
	ka = m.G5
	if K != ka {
		goto cu
	}
av:
	kb = m.G22
	b0 = base.B2i32(K == kb)
cv:
	d8 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < d8 {
		goto aw
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = d9
	if d9 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aw:
	ea = 0
	if ea <= b0 {
		aW = b0
		goto z
	}
	i = s
	j = ea
	k = 0
	l = d7
	goto b
co:
	bZ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	j5 = m.G25
	if bZ == j5 {
		goto y
	}
	j6 = m.G24
	if bZ != j6 {
		goto cw
	}
	if s != aV {
		goto y
	}
	aW = 1
	goto z
cw:
	j7 = m.G26
	if bZ != j7 {
		goto y
	}
	if s != aV {
		goto ct
	}
	aW = 1
	goto z
cu:
	kc = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	b0 = kc
	goto cv
cp:
	es = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kr = m.G9
	ks = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[157])))
	if es == kr {
		goto cx
	}
	kt = m.G33
	if es != kt {
		goto cy
	}
cx:
	ku = Fn4498(m, c, et)
	a = m.M
	t = ku
cz:
	if t != 0 {
		goto cA
	}
	eu = 0
	e = eu
	f = z
	g = eu
	h = 272
	goto a
cq:
	ki = m.G22
	kj = m.Env.PyObject_SetAttr(m, d, ed, ki)
	a = m.M
	ef = kj
	goto cr
cs:
	ei = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ei {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ei + 1
cB:
	ej = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kk = m.G9
	kl = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[164])))
	if ej == kk {
		goto cC
	}
	km = m.G33
	if ej != km {
		goto cD
	}
cC:
	kn = Fn4498(m, c, ek)
	a = m.M
	aa = kn
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aa
	if aa != 0 {
		goto cF
	}
	b1 = 0
	bv = d
	bw = b1
	bx = b1
	by = b1
	bz = 271
	goto bn
cD:
	ko = m.Env.PyObject_GetItem(m, c, ek)
	a = m.M
	aa = ko
	goto cE
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aa
	kp = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	bh = m.Env.PyObject_VectorcallMethod(m, kq, b+104, int32(-2147483646), int32(0))
	a = m.M
	el = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < el {
		goto ax
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = em
	if em != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ax:
	en = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < en {
		goto ay
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eo
	if eo != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ay:
	ep = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ep
	if bh == 0 {
		bs = ep
		bt = 271
		goto s
	}
	eq = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < eq {
		goto aq
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = er
	ab = 0
	if er == ab {
		a6 = ab
		a7 = bh
		a8 = ab
		a9 = ab
		goto k
	}
	w = ab
	x = ab
	y = ab
	goto c
cy:
	kv = m.Env.PyObject_GetItem(m, c, et)
	a = m.M
	t = kv
	goto cz
cA:
	kw = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[167])))
	kx = m.G5
	if aX != kx {
		goto cG
	}
	ky = m.G5
	if t != ky {
		goto A
	}
	aY = 1
B:
	ez = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ez {
		goto az
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eA
	if eA != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
az:
	if aY == 0 {
		goto cH
	}
	kI = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[168])))
	kJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(kJ)+76))
	if eC == 0 {
		goto cI
	}
	kK = m.G22
	kL = m.T0[eC].(func(*base.Module, int32, int32, int32) int32)(m, d, eB, kK)
	a = m.M
	eD = kL
cJ:
	eE = 0
	if eE <= eD {
		goto cK
	}
	eF = 0
	e = eE
	f = eF
	g = eF
	h = 273
	goto a
cL:
	kH = m.Env.PyUnicode_Equal(m, t, aX)
	a = m.M
	aY = base.B2i32(kH != 0)
	goto B
A:
	ev = 272
	L = m.Env.PyObject_RichCompare(m, t, aX, int32(2))
	a = m.M
	if L == 0 {
		bq = t
		br = ev
		goto v
	}
	kC = m.G22
	if L == kC {
		goto aA
	}
	kD = m.G21
	if L == kD {
		goto aA
	}
	kE = m.G5
	if L != kE {
		goto cM
	}
aA:
	kF = m.G22
	b3 = base.B2i32(L == kF)
cN:
	ew = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ew {
		goto aB
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ex
	if ex != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aB:
	ey = 0
	if ey <= b3 {
		aY = b3
		goto B
	}
	i = t
	j = ey
	k = 0
	l = ev
	goto b
cG:
	b2 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	kz = m.G25
	if b2 == kz {
		goto A
	}
	kA = m.G24
	if b2 != kA {
		goto cO
	}
	if t != aX {
		goto A
	}
	aY = 1
	goto B
cO:
	kB = m.G26
	if b2 != kB {
		goto A
	}
	if t != aX {
		goto cL
	}
	aY = 1
	goto B
cM:
	kG = m.Env.PyObject_IsTrue(m, L)
	a = m.M
	b3 = kG
	goto cN
cH:
	eX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kS = m.G9
	kT = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[157])))
	if eX == kS {
		goto cP
	}
	kU = m.G33
	if eX != kU {
		goto cQ
	}
cP:
	kV = Fn4498(m, c, eY)
	a = m.M
	ac = kV
cR:
	if ac != 0 {
		goto cS
	}
	eZ = 0
	e = eZ
	f = z
	g = eZ
	h = 276
	goto a
cI:
	kM = m.G22
	kN = m.Env.PyObject_SetAttr(m, d, eB, kM)
	a = m.M
	eD = kN
	goto cJ
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	eG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eG {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eG + 1
cT:
	eH = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = kO
	kP = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	eI = 0
	u = m.Env.PyObject_VectorcallMethod(m, kP, b+104, int32(-2147483646), eI)
	a = m.M
	eJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eJ {
		goto aC
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eK
	if eK != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if u == 0 {
		bs = eI
		bt = 274
		goto s
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if aZ < 1073741824 {
		goto cU
	}
	eL = m.G5
	if u == eL {
		eM = 0
		w = eM
		x = eL
		y = eM
		goto c
	}
aD:
	eR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eR {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eR + 1
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	kQ = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	eS = 0
	bi = m.Env.PyObject_VectorcallMethod(m, kR, b+104, int32(-2147483646), eS)
	a = m.M
	eT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eT {
		goto aE
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eU
	if eU != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if bi != 0 {
		goto cW
	}
	hR = u
	hS = eS
	hT = 275
	goto ad
cU:
	*(*int32)(unsafe.Add(a, uint32(u))) = aZ + 1
	if aZ == 1073741823 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aZ
	if aZ != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	eN = m.G5
	if u != eN {
		goto aD
	}
	eO = 0
	w = eO
	x = eN
	y = eO
	goto c
aF:
	eP = m.G5
	if u != eP {
		goto aD
	}
	eQ = 0
	w = eQ
	x = eP
	y = eQ
	goto c
cW:
	eV = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < eV {
		ct = u
		goto N
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = eW
	a0 = 0
	if eW == a0 {
		a6 = a0
		a7 = bi
		a8 = u
		a9 = a0
		goto k
	}
	w = a0
	x = u
	y = a0
	goto c
cQ:
	kW = m.Env.PyObject_GetItem(m, c, eY)
	a = m.M
	ac = kW
	goto cR
cS:
	e0 = 0
	kX = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[170])))
	e1 = Fn4506(m, ac, kY)
	a = m.M
	if !(e0 <= e1) {
		i = ac
		j = e0
		k = 0
		l = 276
		goto b
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < e2 {
		goto aG
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = e3
	if e3 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aG:
	if e1 == 0 {
		goto cX
	}
	a1 = 0
	A = m.Env.PyList_New(m, a1)
	a = m.M
	if A == a1 {
		ak = a1
		al = a1
		goto d
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kZ = m.G9
	k0 = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[171])))
	if e4 == kZ {
		goto cY
	}
	k1 = m.G33
	if e4 != k1 {
		goto cZ
	}
cY:
	k2 = Fn4498(m, c, e5)
	a = m.M
	ad = k2
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ad
	b4 = 0
	if ad == b4 {
		ak = b4
		al = b4
		goto d
	}
	b5 = 0
	k4 = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[172])))
	C = Fn4507(m, ad, k5)
	a = m.M
	if C == b5 {
		ak = b5
		al = b5
		goto d
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < e6 {
		goto aH
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = e7
	if e7 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aH:
	e8 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	k6 = m.G28
	if e8 == k6 {
		goto c1
	}
	k7 = m.G29
	if e8 != k7 {
		goto c2
	}
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = C
	e9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < e9 {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = e9 + 1
c3:
	fa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fa
	b7 = fa
c4:
	fc = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fc {
		goto aI
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fd
	if fd != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aI:
	ae = 0
c5:
	S = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if b7 != 0 {
		goto c6
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	la = m.G28
	fe = *(*int32)(unsafe.Add(a, uint32(S)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if k9 != la {
		goto c7
	}
	if fe <= ay {
		goto C
	}
	lb = *(*int32)(unsafe.Add(a, uint32(S)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(lb+ay<<2)))
	ff = *(*int32)(unsafe.Add(a, uint32(b8)))
	if ff < 1073741824 {
		ca = b8
		fh = ff
		goto aJ
	}
	cb = b8
	cc = ay
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cc + 1
	D = cb
c8:
	if ae == 0 {
		goto O
	}
	fx = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fx {
		goto O
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fy
	if fy != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
O:
	lm = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(lm)+87)))
	if ln&4 == 0 {
		goto c9
	}
	fz = 0
	fA = Fn4505(m, D, fz, fz)
	a = m.M
	if fA != 0 {
		T = fA
		goto P
	}
	ak = D
	al = 0
	goto d
cX:
	fE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lq = m.G9
	lr = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[157])))
	if fE == lq {
		goto da
	}
	ls = m.G33
	if fE != ls {
		goto db
	}
da:
	lt = Fn4498(m, c, fF)
	a = m.M
	n = lt
dc:
	if n != 0 {
		goto dd
	}
	ch = 0
	e = ch
	f = ch
	g = ch
	h = 280
	goto a
cZ:
	k3 = m.Env.PyObject_GetItem(m, c, e5)
	a = m.M
	ad = k3
	goto c0
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = -1
	b6 = m.Env.PyObject_GetIter(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b6
	if b6 == 0 {
		goto ar
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(k8)+112))
	if fb == 0 {
		goto ar
	}
	b7 = fb
	goto c4
C:
	fk = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fk {
		goto aL
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fl
	if fl != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aL:
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fm
	Fn4428(m, ae)
	a = m.M
	lg = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[173])))
	lh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(lh)+72))
	if fo == fm {
		goto de
	}
	li = m.T0[fo].(func(*base.Module, int32, int32) int32)(m, d, fn)
	a = m.M
	B = li
df:
	if B == 0 {
		goto aM
	}
	fp = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fp {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = fp + 1
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	lk = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	bj = m.Env.PyObject_VectorcallMethod(m, ll, b+104, int32(-2147483646), int32(0))
	a = m.M
	fq = *(*int32)(unsafe.Add(a, uint32(B)))
	if fq < 1073741824 {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
Q:
	if bj == 0 {
		goto aM
	}
	fu = *(*int32)(unsafe.Add(a, uint32(bj)))
	if fu <= 1073741823 {
		goto di
	}
	fv = 0
	w = A
	x = fv
	y = fv
	goto c
c6:
	fi = m.T0[b7].(func(*base.Module, int32) int32)(m, S)
	a = m.M
	if fi != 0 {
		D = fi
		goto c8
	}
	fj = m.Env.PyErr_Occurred(m)
	a = m.M
	if fj == 0 {
		goto C
	}
	ld = m.G18
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	lf = Fn4501(m, fj, le)
	a = m.M
	if lf != 0 {
		goto dj
	}
	ak = ae
	al = 0
	goto d
aJ:
	*(*int32)(unsafe.Add(a, uint32(ca))) = fh + 1
	lc = *(*int32)(unsafe.Add(a, uint32(b)+116))
	cb = ca
	cc = lc
	goto aK
c7:
	if fe <= ay {
		goto C
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(S+ay<<2+16)))
	fg = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < fg {
		cb = b9
		cc = ay
		goto aK
	}
	ca = b9
	fh = fg
	goto aJ
dj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
de:
	lj = m.Env.PyObject_GetAttr(m, d, fn)
	a = m.M
	B = lj
	goto df
aM:
	ce = 0
	cy = A
	cz = ce
	cA = ce
	cB = ce
	cC = 279
	goto bl
dh:
	cd = fq + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cd
	if cd == 0 {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	fs = cd
dl:
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ft
	if ft != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto Q
dk:
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	fr = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fr {
		goto Q
	}
	fs = fr
	goto dl
di:
	fw = fu + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fw
	a2 = 0
	if fw == a2 {
		a6 = A
		a7 = bj
		a8 = a2
		a9 = a2
		goto k
	}
	w = A
	x = a2
	y = a2
	goto c
P:
	lo = *(*int32)(unsafe.Add(a, uint32(A)+16))
	cf = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if lo <= cf {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = cf + 1
	lp = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(lp+cf<<2))) = T
	bk = 0
R:
	if bk == 0 {
		ae = D
		goto c5
	}
	ak = D
	al = T
	goto d
c9:
	fB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fB {
		T = D
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = fB + 1
	T = D
	goto P
dm:
	cg = m.Env.PyList_Append(m, A, T)
	a = m.M
	fC = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fC {
		bk = cg
		goto R
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fD
	if fD != 0 {
		bk = cg
		goto R
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	bk = cg
	goto R
db:
	lu = m.Env.PyObject_GetItem(m, c, fF)
	a = m.M
	n = lu
	goto dc
dd:
	fG = 0
	af = 280
	lv = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[175])))
	fH = Fn4508(m, n, lw)
	a = m.M
	if !(fG <= fH) {
		i = n
		j = fG
		k = 0
		l = af
		goto b
	}
	if fH == 0 {
		goto g
	}
	fI = 0
	lx = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[176])))
	fJ = Fn4508(m, n, ly)
	a = m.M
	if fI <= fJ {
		goto dn
	}
	i = n
	j = fI
	k = 0
	l = af
	goto b
l:
	gJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mn = m.G9
	mo = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[157])))
	if gJ == mn {
		goto do
	}
	mp = m.G33
	if gJ != mp {
		goto dp
	}
do:
	mq = Fn4498(m, c, gK)
	a = m.M
	ah = mq
dq:
	if ah != 0 {
		goto dr
	}
	gT = 0
ds:
	gU = 0
	e = gT
	f = gU
	g = gU
	h = 298
	goto a
dt:
	lL = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[177])))
	lM = *(*int32)(unsafe.Add(a, uint32(U)+4))
	fZ = *(*int32)(unsafe.Add(a, uint32(lM)+72))
	if fZ == 0 {
		goto du
	}
	lN = m.T0[fZ].(func(*base.Module, int32, int32) int32)(m, U, fY)
	a = m.M
	N = lN
dv:
	f0 = 288
	if N == 0 {
		hO = f0
		goto am
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < f1 {
		goto aN
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = f2
	if f2 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aN:
	f3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f3
	lP = *(*int32)(unsafe.Add(a, uint32(N)+4))
	lQ = m.G27
	if lP == lQ {
		goto dw
	}
	a3 = N
	f8 = b + 108
	ck = f3
	f9 = -2147483647
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ck
	E = Fn4447(m, a3, f8, f9)
	a = m.M
	Fn4428(m, ck)
	a = m.M
	ga = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ga {
		goto aO
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gb
	if gb != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aO:
	cl = 0
	if E == cl {
		aB = cl
		aC = f0
		goto f
	}
	lR = m.G22
	if E == lR {
		goto aP
	}
	lS = m.G21
	if E == lS {
		goto aP
	}
	lT = m.G5
	if E != lT {
		goto dy
	}
aP:
	lU = m.G22
	ge = base.B2i32(E == lU)
dz:
	gf = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gf {
		goto aQ
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gg
	if gg != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aQ:
	if ge != 0 {
		goto l
	}
	gh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lV = m.G9
	lW = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[157])))
	if gh == lV {
		goto dA
	}
	lX = m.G33
	if gh != lX {
		goto dB
	}
dA:
	lY = Fn4498(m, c, gi)
	a = m.M
	V = lY
dC:
	if V != 0 {
		goto dD
	}
	gj = 0
	e = cl
	f = gj
	g = gj
	h = 290
	goto a
g:
	fW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fW {
		goto l
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fX
	if fX != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto l
dn:
	if fJ == 0 {
		goto g
	}
	fK = 0
	lz = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[178])))
	fL = Fn4508(m, n, lA)
	a = m.M
	if !(fK <= fL) {
		i = n
		j = fK
		k = 0
		l = af
		goto b
	}
	if fL == 0 {
		goto g
	}
	fM = 0
	lB = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[179])))
	fN = Fn4508(m, n, lC)
	a = m.M
	if !(fM <= fN) {
		i = n
		j = fM
		k = 0
		l = af
		goto b
	}
	if fN == 0 {
		goto g
	}
	fO = 0
	lD = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[180])))
	fP = Fn4508(m, n, lE)
	a = m.M
	if !(fO <= fP) {
		i = n
		j = fO
		k = 0
		l = af
		goto b
	}
	if fP == 0 {
		goto g
	}
	fQ = 0
	lF = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[181])))
	fR = Fn4508(m, n, lG)
	a = m.M
	if !(fQ <= fR) {
		i = n
		j = fQ
		k = 0
		l = af
		goto b
	}
	if fR == 0 {
		goto g
	}
	fS = 0
	lH = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[158])))
	fT = Fn4508(m, n, lI)
	a = m.M
	if !(fS <= fT) {
		i = n
		j = fS
		k = 0
		l = af
		goto b
	}
	fU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fU {
		goto aR
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fV
	if fV != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aR:
	if fT == 0 {
		goto l
	}
	lJ = m.G1
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[182])))
	U = Fn4437(m, lK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = U
	if U != 0 {
		goto dt
	}
	bs = 0
	bt = 288
	goto s
du:
	lO = m.Env.PyObject_GetAttr(m, U, fY)
	a = m.M
	N = lO
	goto dv
dw:
	ci = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(N)+12))
	f4 = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < f4 {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = f4 + 1
dE:
	f5 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < f5 {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = f5 + 1
dF:
	f6 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < f6 {
		goto aS
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = f7
	if f7 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aS:
	a3 = ci
	f8 = b + 104
	ck = cj
	f9 = 2
	goto dx
dy:
	gc = 0
	gd = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if gc <= gd {
		ge = gd
		goto dz
	}
	aq = E
	ar = 0
	as = gc
	at = 288
	goto e
dB:
	lZ = m.Env.PyObject_GetItem(m, c, gi)
	a = m.M
	V = lZ
	goto dC
dD:
	l4 = m.G1
	gk = 0
	gl = 290
	bl = m.Env.PyObject_Repr(m, V)
	a = m.M
	if bl == 0 {
		i = V
		j = gk
		k = 0
		l = gl
		goto b
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[183])))
	l6 = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	l7 = m.G26
	if l6 == l7 {
		W = bl
		goto aT
	}
	gm = Fn4486(m, bl, l5)
	a = m.M
	if gm != 0 {
		W = gm
		goto aT
	}
	i = V
	j = gk
	k = 0
	l = gl
	goto b
aT:
	gn = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gn {
		goto aU
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gp
	if gp != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aU:
	gq = m.G1
	l8 = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l8
	l9 = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l9
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = W
	ma = *(*int32)(unsafe.Add(a, uint32(W)+8))
	gr = ma + 65
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(W)+16))
	gt = gs<<25>>31 + int32(uint32(gs)>>2)&7
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gt
	gu = Fn4523(m, b+104, 3, gr, gt)
	a = m.M
	if gu == 0 {
		cv = W
		cw = 290
		goto M
	}
	gv = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gv {
		goto aV
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gw
	if gw != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gu
	gx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mb = m.G9
	mc = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[157])))
	if gx == mb {
		goto dG
	}
	md = m.G33
	if gx != md {
		goto dH
	}
dG:
	me = Fn4498(m, c, gy)
	a = m.M
	ag = me
dI:
	if ag != 0 {
		goto dJ
	}
	cm = 0
	e = cm
	f = cm
	g = cm
	h = 291
	goto a
dH:
	mf = m.Env.PyObject_GetItem(m, c, gy)
	a = m.M
	ag = mf
	goto dI
dJ:
	gz = 0
	mg = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[186])))
	gA = Fn4506(m, ag, mh)
	a = m.M
	if !(gz <= gA) {
		i = ag
		j = gz
		k = 0
		l = 291
		goto b
	}
	gB = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gB {
		goto aW
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gC
	if gC != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aW:
	if gA == 0 {
		goto D
	}
	mi = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[187])))
	gD = Fn4524(m, b+124, mj)
	a = m.M
	if gD != 0 {
		goto dK
	}
	cn = 0
	e = cn
	f = cn
	g = cn
	h = 292
	goto a
D:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = az
	mk = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = mk
	bm = 296
	ml = m.G10
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	a4 = Fn4447(m, mm, b+96, -2147483647)
	a = m.M
	if a4 == az {
		aB = az
		aC = bm
		goto f
	}
	Fn4495(m, a4)
	a = m.M
	gG = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < gG {
		aB = az
		aC = bm
		goto f
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = gH
	if gH != 0 {
		aB = az
		aC = bm
		goto f
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	gI = 0
	e = az
	f = gI
	g = gI
	h = bm
	goto a
dK:
	co = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gD
	gE = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < gE {
		goto D
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = gF
	if gF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
	goto D
dp:
	mr = m.Env.PyObject_GetItem(m, c, gK)
	a = m.M
	ah = mr
	goto dq
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	hw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hw {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = hw + 1
dL:
	m2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = m2
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	m3 = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[188])))
	if aj == 0 {
		goto dM
	}
	hx = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hx {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = hx + 1
dN:
	m4 = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[189])))
	aA = m.Env.PyObject_VectorcallMethod(m, m5, b+104, int32(-2147483646), aj)
	a = m.M
	hy = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hy {
		goto aY
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hz
	if hz != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	hA = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hA {
		goto aZ
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hB
	if hB != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aZ:
	if aA != 0 {
		goto dO
	}
dM:
	cs = 0
	e = cs
	f = cs
	g = cs
	h = 306
	goto a
dP:
	mw = m.G22
	if F == mw {
		goto a0
	}
	mx = m.G21
	if F == mx {
		goto a0
	}
	my = m.G5
	if F != my {
		goto dQ
	}
a0:
	mz = m.G22
	gX = base.B2i32(F == mz)
dR:
	gY = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gY {
		goto a1
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gZ
	if gZ != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
a1:
	if gX == 0 {
		goto aX
	}
	g0 = 0
	o = m.Env.PyList_New(m, g0)
	a = m.M
	if o != 0 {
		goto dS
	}
	g1 = 0
	e = g0
	f = g1
	g = g1
	h = 301
	goto a
dr:
	gL = 0
	ms = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[178])))
	gM = Fn4506(m, ah, mt)
	a = m.M
	if !(gL <= gM) {
		i = ah
		j = gL
		k = 0
		l = 298
		goto b
	}
	gN = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gN {
		goto a2
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gO
	if gO != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
a2:
	if gM == 0 {
		goto aX
	}
	gP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gP {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gP + 1
dT:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	mu = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	gQ = 0
	F = m.Env.PyObject_VectorcallMethod(m, mv, b+104, int32(-2147483646), gQ)
	a = m.M
	gR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gR {
		goto a3
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gS
	if gS != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a3:
	if F != 0 {
		goto dP
	}
	gT = gQ
	goto ds
dQ:
	gV = 0
	gW = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	if gV <= gW {
		gX = gW
		goto dR
	}
	aq = F
	ar = 0
	as = gV
	at = 298
	goto e
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	g2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mA = m.G9
	mB = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[171])))
	if g2 == mA {
		goto dU
	}
	mC = m.G33
	if g2 != mC {
		goto dV
	}
dU:
	mD = Fn4498(m, c, g3)
	a = m.M
	X = mD
dW:
	cp = 0
	cq = 301
	if X != 0 {
		goto dX
	}
	i = o
	j = 0
	k = cp
	l = cq
	goto b
dV:
	mE = m.Env.PyObject_GetItem(m, c, g3)
	a = m.M
	X = mE
	goto dW
dX:
	mF = m.G5
	if X == mF {
		g4 = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = g4 + 22721
		mG = m.G4
		mH = *(*int32)(unsafe.Add(a, uint32(mG)))
		mI = m.Env.PyErr_Format(m, mH, g4+122409, b)
		a = m.M
		mJ = m.G5
		i = o
		j = mJ
		k = cp
		l = cq
		goto b
	}
	mK = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[191])))
	ai = Fn4525(m, X, mL, b+92, b+100)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ai
	if ai == 0 {
		i = o
		j = X
		k = cp
		l = cq
		goto b
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < g5 {
		goto a4
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = g6
	if g6 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
a4:
	g7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = g7
	mM = *(*int32)(unsafe.Add(a, uint32(b)+100))
	mN = *(*int32)(unsafe.Add(a, uint32(b)+92))
	O = g7
S:
	mO = Fn4526(m, ai, mN, b+116, b+120, mM)
	a = m.M
	switch mO + 1 {
	case 0:
		hv = O
		goto a5
	case 1:
		goto dY
	default:
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if O == 0 {
		goto T
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < g8 {
		goto T
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = g9
	if g9 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	mP = *(*int32)(unsafe.Add(a, uint32(P)+4))
	mQ = int32(*(*uint8)(unsafe.Add(a, uint32(mP)+87)))
	if mQ&17 != 0 {
		O = P
		goto S
	}
	mR = *(*int32)(unsafe.Add(a, uint32(o)+16))
	cr = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if mR <= cr {
		goto dZ
	}
	ha = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ha {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ha + 1
d0:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = cr + 1
	mS = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(mS+cr<<2))) = P
	O = P
	goto S
a5:
	Fn4428(m, hv)
	a = m.M
	am = ai
	an = o
	ao = 0
	ap = 301
	goto j
d1:
	hv = P
	goto a5
dZ:
	m1 = m.Env.PyList_Append(m, o, P)
	a = m.M
	if m1 == 0 {
		O = P
		goto S
	}
	goto d1
dY:
	hb = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hb {
		goto a6
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hc
	if hc != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
a6:
	Fn4428(m, O)
	a = m.M
	mT = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[173])))
	mU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	he = *(*int32)(unsafe.Add(a, uint32(mU)+72))
	if he == 0 {
		goto d2
	}
	mV = m.T0[he].(func(*base.Module, int32, int32) int32)(m, d, hd)
	a = m.M
	v = mV
d3:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = v
	if v != 0 {
		goto d4
	}
	hn = 0
d5:
	ho = 0
	aD = hn
	aE = ho
	aF = ho
	aG = o
	aH = 303
	goto i
d2:
	mW = m.Env.PyObject_GetAttr(m, d, hd)
	a = m.M
	v = mW
	goto d3
d6:
	hp = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < hp {
		goto a7
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = hq
	if hq != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
a7:
	hr = 0
	hs = m.G5
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	if ht <= 1073741823 {
		goto d7
	}
	aJ = 0
	aK = o
	Q = b
	aL = hs
	aM = hr
	goto X
d4:
	hf = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hf {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = hf + 1
d8:
	mX = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[172])))
	a5 = Fn4507(m, o, mY)
	a = m.M
	if a5 == 0 {
		am = v
		an = 0
		ao = o
		ap = 303
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a5
	mZ = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	bn = m.Env.PyObject_VectorcallMethod(m, m0, b+104, int32(-2147483646), int32(0))
	a = m.M
	hg = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hg {
		goto a8
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hh
	if hh != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
a8:
	hi = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < hi {
		goto a9
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = hj
	if hj != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
a9:
	hk = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hk {
		goto ba
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hl
	if hl != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ba:
	hm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = hm
	if bn != 0 {
		goto d6
	}
	hn = hm
	goto d5
d7:
	hu = m.G5
	*(*int32)(unsafe.Add(a, uint32(hu))) = ht + 1
	aJ = 0
	aK = o
	Q = b
	aL = hu
	aM = hr
	goto X
dO:
	hC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hC {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = hC + 1
d9:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	m6 = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	hD = 0
	bo = m.Env.PyObject_VectorcallMethod(m, m7, b+104, int32(-2147483645), hD)
	a = m.M
	hE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hE {
		goto bb
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hF
	if hF != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bb:
	if bo == 0 {
		e = hD
		f = aA
		g = 0
		h = 307
		goto a
	}
	hG = *(*int32)(unsafe.Add(a, uint32(bo)))
	if !(hG <= 1073741823) {
		hH = 0
		w = hH
		x = hH
		y = aA
		goto c
	}
	hI = hG + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = hI
	bp = 0
	if hI != 0 {
		w = bp
		x = bp
		y = aA
		goto c
	}
	a6 = bp
	a7 = bo
	a8 = bp
	a9 = aA
	goto k
b4:
	hN = m.G5
	*(*int32)(unsafe.Add(a, uint32(hN))) = hM + 1
	cE = x
	aI = w
	cF = b
	cG = hN
	cH = y
	cI = hK
	goto W
}
func Fn5295(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ct, in, b, cu, bh, cv, by, cw, bz, cx, bA, cy, io, ip, bB, cz int32
	var bC, cA, bD, cB, bi, iq, ir, is, it, iu, cC, cD, bE, bF, iv, bG int32
	var bH, aE, aF, iw, ix, iy, iz, cE, n, l, cF, cG, d, cH, iA, bI int32
	var iB, aN, cI, cJ, iC, iD, iE, cK, O, iF, cL, iG, cM, iH, iI, P int32
	var cN, cO, iJ, iK, bJ, bK, cP, cQ, cR, cS, cT, aO, aG, cU, E, cV int32
	var cW, cX, cY, aP, bL, iL, iM, iN, iO, cZ, c0, c1, c2, c3, c4, iP int32
	var bM, iQ, aQ, c5, c6, iR, iS, iT, c7, Q, iU, c8, iV, c9, iW, iX int32
	var R, da, db, dc, iY, iZ, bN, bO, dd, de, df, dg, dh, aR, aH, di int32
	var F, dj, dk, dl, dm, i0, i1, i2, i3, dn, do, dp, dq, dr, ds, i4 int32
	var bP, i5, aS, dt, du, i6, i7, i8, dv, S, i9, dw, ja, dx, jb, jc int32
	var T, dy, dz, dA, jd, je, bQ, bR, dB, dC, dD, dE, dF, aT, aI, dG int32
	var dH, dI, dJ, dK, dL, dM, jf, dN, jg, bS, jh, aU, dO, dP, ji, jj int32
	var jk, dQ, U, jl, dR, jm, dS, jn, jo, q, dT, dU, dV, dW, jp, jq int32
	var aV, jr, js, o, dX, dY, dZ, d0, d1, d2, bT, d3, d4, jt, ju, jv int32
	var jw, d5, d6, jx, bU, d7, d8, d9, ea, eb, jy, ec, jz, ed, ee, c int32
	var e, am, ab, jA, bV, an, jB, ef, bW, eg, bX, eh, jC, aW, aX, aY int32
	var jD, ei, jE, ej, jF, jG, w, ek, jH, jI, r, el, bY, em, en, eo int32
	var jJ, ep, jK, jL, aZ, a0, eq, er, bZ, b0, es, et, bj, ac, bk, ao int32
	var eu, ev, ew, ex, ey, b1, jM, b2, ez, ad, G, jN, eA, jO, jP, jQ int32
	var jR, jS, eB, b3, eC, b4, b5, eD, eE, b6, eF, jT, a1, eG, jU, b7 int32
	var eH, eI, bl, eJ, eK, jV, jW, f, eL, jX, b8, jY, a2, eM, eN, jZ int32
	var j0, j1, j2, j3, eO, eP, j4, j5, eQ, eR, eS, eT, V, j6, eU, j7 int32
	var eV, j8, j9, W, ka, eW, eX, kb, kc, b9, ca, eY, eZ, e0, e1, e2 int32
	var aJ, a3, e3, H, e4, e5, e6, e7, kd, ke, kf, kg, kh, e8, ki, e9 int32
	var fa, fb, fc, kj, kk, fd, fe, ff, fg, kl, km, kn, fh, ae, ko, kp int32
	var cb, cc, fi, fj, fk, fl, fm, cd, a4, fn, I, fo, fp, kq, kr, ks int32
	var kt, ku, fq, kv, fr, fs, ft, fu, kw, kx, ky, fv, fw, fx, fy, kz int32
	var kA, kB, af, kC, fz, kD, fA, kE, kF, X, kG, fB, fC, kH, kI, ce int32
	var cf, fD, fE, fF, fG, fH, cg, a5, fI, J, fJ, fK, kJ, fL, kK, kL int32
	var kM, kN, fM, kO, fN, fO, fP, kP, kQ, kR, aK, fQ, kS, fR, fS, fT int32
	var kT, kU, fU, fV, fW, fX, kV, kW, kX, ag, kY, fY, kZ, fZ, k0, k1 int32
	var Y, k2, f0, f1, k3, k4, ch, ci, f2, f3, f4, f5, f6, cj, a6, f7 int32
	var K, f8, f9, k5, k6, k7, k8, k9, ga, la, gb, gc, gd, ge, lb, lc int32
	var ld, gf, gg, gh, gi, le, lf, lg, ah, lh, gj, li, gk, lj, lk, Z int32
	var ll, gl, gm, lm, ln, ck, cl, gn, gp, gq, gr, gs, cm, a7, gt, L int32
	var gu, gv, lo, lp, lq, lr, ls, gw, lt, gx, gy, gz, gA, lu, gB, lv int32
	var gC, lw, lx, aL, ly, lz, lA, gD, gE, gF, gG, gH, gI, lB, lC, lD int32
	var ai, lE, gJ, lF, gK, lG, lH, ap, lI, gL, gM, gN, gO, lJ, gP, gQ int32
	var gR, lK, lL, gS, gT, gU, gV, lM, lN, lO, aM, gW, lP, gX, gY, gZ int32
	var lQ, lR, g0, g1, g2, g3, lS, lT, lU, aj, lV, g4, lW, g5, lX, lY int32
	var aa, lZ, g6, g7, l4, l5, cn, co, g8, g9, ha, hb, cp, hc, a8, hd int32
	var N, he, hf, l6, l7, l8, l9, ma, hg, hh, mb, hi, hj, hk, hl, mc int32
	var md, me, hm, hn, ho, hp, mf, hq, mg, hr, mh, mi, x, mj, mk, ml int32
	var mm, mn, hs, ht, mo, hu, hv, hw, bm, mp, mq, hx, hy, hz, hA, mr int32
	var ms, hB, hC, hD, hE, cq, cr, mt, hF, cs, hG, hH, hI, hJ, hK, hL int32
	var aq, ar, as, at, au, av, ak, hM, hN, aw, ax, ay, az, aA, aB, hO int32
	var hP, hQ, hR, y, z, A, B, C, D, hS, hT, hU, hV, hW, a9, ba int32
	var bb, bc, bd, be, hX, hY, hZ, g, h, i, j, k, h0, s, t, u int32
	var v, p, h1, h2, bn, bo, bp, bq, h3, h4, al, aC, aD, h5, h6, h7 int32
	var h8, br, h9, ia, bs, ib, ic, bt, id, ie, bf, bu, mu, mv, mw, bv int32
	var ig, ih, bw, ii, ij, bx, ik, il, im, bg int32
	var mx, my int64
	_, _ = is, mw
	ct = 0
	in = m.G0
	b = in - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	cu = m.G1
	mx = *(*int64)(unsafe.Add(a, uint32(cu)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = mx
	my = *(*int64)(unsafe.Add(a, uint32(cu)+uint32(_consts[194])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = my
	if l3 == ct {
		goto E
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bh < 0 {
		goto g
	}
	if bh == 0 {
		goto E
	}
	cv = l1 + l2<<2
	switch l2 {
	case 0:
		goto bg
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto bh
	default:
	}
bi:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	bi = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bi + 60900
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bi + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bi + 27185
	iq = m.G10
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	is = m.Env.PyErr_Format(m, ir, bi+122245, b)
	a = m.M
h:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bw == 0 {
		goto n
	}
	ii = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ii {
		goto n
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = ij
	if ij != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
n:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bx == 0 {
		goto o
	}
	ik = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ik {
		goto o
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = il
	if il != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
o:
	im = m.G1
	Fn4944(m, im+60849, 1183, im+3579)
	a = m.M
	bg = 0
i:
	m.G0 = b + 96
	return bg
g:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bv == 0 {
		goto h
	}
	ig = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ig {
		goto h
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = ih
	if ih != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	bu = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bu + 60900
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bu + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bu + 27185
	mu = m.G10
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	mw = m.Env.PyErr_Format(m, mv, bu+122245, b+32)
	a = m.M
	goto g
bj:
	bf = aF + 2
	goto d
bk:
	bf = aF + 3
	goto d
bl:
	bf = l2 + bF
	goto d
j:
	n = *(*int32)(unsafe.Add(a, uint32(b)+88))
	l = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cF {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = cF + 1
bm:
	cG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cG {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cG + 1
bn:
	d = *(*int32)(unsafe.Add(a, uint32(b)+80))
	cH = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[195])))
	bI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[196])))
	iB = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, iA, bI, iB)
	a = m.M
	if aN == 0 {
		goto bo
	}
	cI = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cI {
		O = aN
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cI + 1
	O = aN
H:
	iF = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[197])))
	iG = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(iG)+72))
	if cM == 0 {
		goto bp
	}
	iH = m.T0[cM].(func(*base.Module, int32, int32) int32)(m, O, cL)
	a = m.M
	P = iH
bq:
	if P != 0 {
		goto br
	}
	hU = O
	hV = 0
	hW = 1196
bs:
	a9 = hU
	ba = l
	bb = hV
	bc = n
	bd = 0
	be = hW
I:
	hX = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < hX {
		g = ba
		h = bb
		i = bc
		j = bd
		k = be
		goto a
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = hY
	if hY != 0 {
		g = ba
		h = bb
		i = bc
		j = bd
		k = be
		goto a
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	g = ba
	h = bb
	i = bc
	j = bd
	k = be
a:
	h0 = m.G1
	Fn4944(m, h0+60849, k, h0+3579)
	a = m.M
	s = 0
	t = g
	u = h
	v = i
	p = j
b:
	if p == 0 {
		goto p
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < h1 {
		goto p
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = h2
	if h2 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	if u == 0 {
		al = s
		aC = t
		aD = v
		goto k
	}
	bn = s
	bo = t
	bp = u
	bq = v
bt:
	h3 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < h3 {
		al = bn
		aC = bo
		aD = bq
		goto k
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = h4
	if h4 != 0 {
		al = bn
		aC = bo
		aD = bq
		goto k
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	al = bn
	aC = bo
	aD = bq
k:
	h5 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < h5 {
		goto J
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = h6
	if h6 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
J:
	h7 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < h7 {
		goto K
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = h8
	if h8 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
K:
	br = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if br == 0 {
		goto q
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < h9 {
		goto q
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = ia
	if ia != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
q:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bs == 0 {
		goto r
	}
	ib = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ib {
		goto r
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = ic
	if ic != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
r:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bt == 0 {
		bg = al
		goto i
	}
	id = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < id {
		bg = al
		goto i
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = ie
	if ie != 0 {
		bg = al
		goto i
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	bg = al
	goto i
L:
	cC = 3
	cD = l2 & cC
	if cD == cC {
		bH = l2
		goto bu
	}
	bE = b + 80 + l2<<2
	bF = 0
bv:
	iv = *(*int32)(unsafe.Add(a, uint32(bE)))
	if iv == 0 {
		goto bl
	}
	bG = bF + 1
	if cD^bG != 3 {
		bE = bE + 4
		bF = bG
		goto bv
	}
	bH = l2 + bG
bu:
	if uint32(l2) < 3 {
		goto j
	}
	aE = b + 80 + bH<<2
	aF = bH
bw:
	iw = *(*int32)(unsafe.Add(a, uint32(aE)))
	if iw == 0 {
		bf = aF
		goto d
	}
	ix = *(*int32)(unsafe.Add(a, uint32(aE+4)))
	if ix != 0 {
		goto bx
	}
	bf = aF + 1
	goto d
bg:
	it = m.G1
	iu = Fn5146(m, l3, cv, b+64, b+80, l2, bh, it+60900)
	a = m.M
	if iu < 0 {
		goto g
	}
	goto L
E:
	if l2 != 3 {
		goto bi
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l1)))
	cz = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < cz {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = cz + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < cA {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = cA + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cB {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = cB + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bD
	goto j
F:
	bA = *(*int32)(unsafe.Add(a, uint32(l1)))
	cy = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < cy {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = cy + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bA
	io = m.G1
	ip = Fn5146(m, l3, cv, b+64, b+80, l2, bh, io+60900)
	a = m.M
	if ip < 0 {
		goto g
	}
	if 2 < uint32(l2) {
		goto j
	}
	goto L
G:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < cx {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = cx + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bz
	goto F
bh:
	by = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < cw {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = cw + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = by
	goto G
bx:
	iy = *(*int32)(unsafe.Add(a, uint32(aE+8)))
	if iy == 0 {
		goto bj
	}
	iz = *(*int32)(unsafe.Add(a, uint32(aE+12)))
	if iz == 0 {
		goto bk
	}
	cE = aF + 4
	if cE != 3 {
		aE = aE + 16
		aF = cE
		goto bw
	}
	goto j
s:
	hZ = 0
	g = l
	h = hZ
	i = n
	j = hZ
	k = 1196
	goto a
bo:
	cJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cJ == 0 {
		goto bE
	}
	iC = m.G13
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	iE = m.Env.PyErr_GivenExceptionMatches(m, cJ, iD)
	a = m.M
	if iE == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bE:
	cK = Fn4947(m, bI)
	a = m.M
	if cK == 0 {
		goto s
	}
	O = cK
	goto H
bp:
	iI = m.Env.PyObject_GetAttr(m, O, cL)
	a = m.M
	P = iI
	goto bq
br:
	cN = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cN {
		goto M
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cO
	if cO != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
M:
	iJ = *(*int32)(unsafe.Add(a, uint32(P)+4))
	iK = m.G27
	if iJ == iK {
		goto bF
	}
	cT = b + 68
	aO = P
	aG = 0
	cU = -2147483647
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aG
	E = Fn4931(m, aO, cT, cU)
	a = m.M
	if aG == 0 {
		goto t
	}
	cV = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cV {
		goto t
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = cW
	if cW != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
t:
	cX = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cX {
		goto N
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = cY
	if cY != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
N:
	aP = 0
	bL = 1196
	if E != 0 {
		goto bH
	}
	g = l
	h = aP
	i = n
	j = 0
	k = bL
	goto a
bF:
	bJ = *(*int32)(unsafe.Add(a, uint32(P)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(P)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < cP {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = cP + 1
bI:
	cQ = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < cQ {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = cQ + 1
bJ:
	cR = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cR {
		goto O
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cS
	if cS != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
O:
	cT = b + 64
	aO = bJ
	aG = bK
	cU = 2
	goto bG
bH:
	iL = m.G22
	if E == iL {
		goto P
	}
	iM = m.G21
	if E == iM {
		goto P
	}
	iN = m.G5
	if E != iN {
		goto bK
	}
P:
	iO = m.G22
	c1 = base.B2i32(E == iO)
bL:
	c2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < c2 {
		goto Q
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = c3
	if c3 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Q:
	if c1 != 0 {
		goto R
	}
	c4 = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[195])))
	bM = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[196])))
	iQ = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	aQ = m.Env.X_PyDict_GetItem_KnownHash(m, iP, bM, iQ)
	a = m.M
	if aQ == 0 {
		goto bM
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < c5 {
		Q = aQ
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = c5 + 1
	Q = aQ
S:
	iU = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[198])))
	iV = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(iV)+72))
	if c9 == 0 {
		goto bN
	}
	iW = m.T0[c9].(func(*base.Module, int32, int32) int32)(m, Q, c8)
	a = m.M
	R = iW
bO:
	if R != 0 {
		goto bP
	}
	da = 0
	hG = l
	hH = da
	hI = n
	hJ = da
	hK = 1196
	hL = Q
bQ:
	aq = 0
	ar = hG
	as = hH
	at = hI
	au = hJ
	av = hK
	ak = hL
e:
	hM = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hM {
		goto T
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hN
	if hN != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
T:
	if aq == 0 {
		g = ar
		h = as
		i = at
		j = au
		k = av
		goto a
	}
	aw = aq
	ax = ar
	ay = as
	az = at
	aA = au
	aB = av
l:
	hO = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < hO {
		g = ax
		h = ay
		i = az
		j = aA
		k = aB
		goto a
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = hP
	if hP != 0 {
		g = ax
		h = ay
		i = az
		j = aA
		k = aB
		goto a
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	g = ax
	h = ay
	i = az
	j = aA
	k = aB
	goto a
c:
	hS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hS {
		g = z
		h = A
		i = B
		j = C
		k = D
		goto a
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hT
	if hT != 0 {
		g = z
		h = A
		i = B
		j = C
		k = D
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	g = z
	h = A
	i = B
	j = C
	k = D
	goto a
U:
	y = hQ
	z = l
	A = 0
	B = n
	C = hR
	D = 1196
	goto c
bK:
	cZ = 0
	c0 = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if c0 < cZ {
		hQ = E
		hR = cZ
		goto U
	}
	c1 = c0
	goto bL
u:
	g = l
	h = cs
	i = n
	j = 0
	k = 1199
	goto a
bR:
	jf = m.G5
	if n != jf {
		goto bS
	}
	c = l
	e = 0
bT:
	am = b + 68
	ab = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jA = *(*int32)(unsafe.Add(a, uint32(ab)+92))
	bV = jA
bU:
	an = *(*int32)(unsafe.Add(a, uint32(bV)))
	if an == 0 {
		goto bV
	}
	jB = m.G5
	if an != jB {
		goto bW
	}
bV:
	ef = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	if ef != 0 {
		bV = ef
		goto bU
	}
	bW = 0
	aW = bW
	aX = bW
	aY = bW
bX:
	jD = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[199])))
	jE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(jE)+72))
	if ej == 0 {
		goto bY
	}
	jF = m.T0[ej].(func(*base.Module, int32, int32) int32)(m, d, ei)
	a = m.M
	w = jF
bZ:
	if w == 0 {
		goto V
	}
	ek = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ek {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ek + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	jH = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	r = m.Env.PyObject_VectorcallMethod(m, jI, b+64, int32(-2147483646), int32(0))
	a = m.M
	el = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < el {
		goto v
	}
	bY = el + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bY
	if bY != 0 {
		en = bY
		goto b1
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	em = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < em {
		goto v
	}
	en = em
b1:
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eo
	if eo != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	if r == 0 {
		goto V
	}
	jJ = m.G5
	if r == jJ {
		goto b2
	}
	ep = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ep {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ep + 1
b3:
	jK = *(*int32)(unsafe.Add(a, uint32(r)+4))
	jL = m.G27
	if jK == jL {
		goto b4
	}
	bj = -2147483646
	ac = 0
	bk = am
	ao = r
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	eu = Fn4931(m, ao, bk, bj)
	a = m.M
	if ac == 0 {
		goto x
	}
	ev = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ev {
		goto x
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ew
	if ew != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
x:
	ex = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ex {
		goto W
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ey
	if ey != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
W:
	if eu != 0 {
		goto b5
	}
	cq = r
	cr = 1216
X:
	Fn5258(m, ab, aX, aW, aY)
	a = m.M
	mt = m.G5
	g = c
	h = e
	i = mt
	j = cq
	k = cr
	goto a
R:
	ds = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[195])))
	bP = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[201])))
	i5 = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	aS = m.Env.X_PyDict_GetItem_KnownHash(m, i4, bP, i5)
	a = m.M
	if aS == 0 {
		goto b6
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dt {
		S = aS
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = dt + 1
	S = aS
Y:
	i9 = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[202])))
	ja = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(ja)+72))
	if dx == 0 {
		goto b7
	}
	jb = m.T0[dx].(func(*base.Module, int32, int32) int32)(m, S, dw)
	a = m.M
	T = jb
b8:
	if T != 0 {
		goto b9
	}
	dy = 0
	aw = S
	ax = l
	ay = dy
	az = n
	aA = dy
	aB = 1199
	goto l
bM:
	c6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c6 == 0 {
		goto Z
	}
	iR = m.G13
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	iT = m.Env.PyErr_GivenExceptionMatches(m, c6, iS)
	a = m.M
	if iT != 0 {
		goto ca
	}
	g = l
	h = aP
	i = n
	j = 0
	k = bL
	goto a
Z:
	c7 = Fn4947(m, bM)
	a = m.M
	if c7 != 0 {
		Q = c7
		goto S
	}
	g = l
	h = aP
	i = n
	j = 0
	k = bL
	goto a
ca:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Z
bN:
	iX = m.Env.PyObject_GetAttr(m, Q, c8)
	a = m.M
	R = iX
	goto bO
bP:
	db = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < db {
		goto aa
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dc
	if dc != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aa:
	iY = *(*int32)(unsafe.Add(a, uint32(R)+4))
	iZ = m.G27
	if iY == iZ {
		goto cb
	}
	dh = b + 68
	aR = R
	aH = 0
	di = -2147483647
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aH
	F = Fn4931(m, aR, dh, di)
	a = m.M
	if aH == 0 {
		goto y
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dj {
		goto y
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dk
	if dk != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
y:
	dl = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dl {
		goto ab
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = dm
	if dm != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
ab:
	if F == 0 {
		goto s
	}
	i0 = m.G22
	if F == i0 {
		goto ac
	}
	i1 = m.G21
	if F == i1 {
		goto ac
	}
	i2 = m.G5
	if F != i2 {
		goto cd
	}
ac:
	i3 = m.G22
	dp = base.B2i32(F == i3)
ce:
	dq = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dq {
		goto ad
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dr
	if dr != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ad:
	if dp == 0 {
		goto bR
	}
	goto R
cb:
	bN = *(*int32)(unsafe.Add(a, uint32(R)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(R)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < dd {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = dd + 1
cf:
	de = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < de {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = de + 1
cg:
	df = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < df {
		goto ae
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dg
	if dg != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ae:
	dh = b + 64
	aR = bN
	aH = bO
	di = 2
	goto cc
cd:
	dn = 0
	do = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	if do < dn {
		hQ = F
		hR = dn
		goto U
	}
	dp = do
	goto ce
b6:
	du = m.Env.PyErr_Occurred(m)
	a = m.M
	if du == 0 {
		goto ch
	}
	i6 = m.G13
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	i8 = m.Env.PyErr_GivenExceptionMatches(m, du, i7)
	a = m.M
	if i8 == 0 {
		cs = aP
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ch:
	dv = Fn4947(m, bP)
	a = m.M
	if dv == 0 {
		cs = aP
		goto u
	}
	S = dv
	goto Y
b7:
	jc = m.Env.PyObject_GetAttr(m, S, dw)
	a = m.M
	T = jc
	goto b8
b9:
	dz = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dz {
		goto af
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dA
	if dA != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
af:
	jd = *(*int32)(unsafe.Add(a, uint32(T)+4))
	je = m.G27
	if jd == je {
		goto ci
	}
	dF = b + 68
	aT = T
	aI = 0
	dG = -2147483648
cj:
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dH
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aI
	dI = Fn4931(m, aT, dF, dG)
	a = m.M
	if aI == dH {
		goto z
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dJ {
		goto z
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dK
	if dK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
z:
	dL = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dL {
		goto ag
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = dM
	if dM != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
ag:
	if dI != 0 {
		al = dI
		aC = l
		aD = n
		goto k
	}
	cs = 0
	goto u
ci:
	bQ = *(*int32)(unsafe.Add(a, uint32(T)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(T)+12))
	dB = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < dB {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = dB + 1
ck:
	dC = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < dC {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = dC + 1
cl:
	dD = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dD {
		goto ah
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dE
	if dE != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ah:
	dF = b + 64
	aT = bQ
	aI = bR
	dG = 1
	goto cj
A:
	hF = 0
	g = l
	h = hF
	i = n
	j = hF
	k = 1201
	goto a
B:
	j6 = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[203])))
	j7 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(j7)+72))
	if eV == 0 {
		goto cm
	}
	j8 = m.T0[eV].(func(*base.Module, int32, int32) int32)(m, V, eU)
	a = m.M
	W = j8
cn:
	ka = m.G5
	if W != 0 {
		goto co
	}
	a9 = V
	ba = c
	bb = e
	bc = ka
	bd = f
	be = 1218
	goto I
cp:
	eP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eP {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eP + 1
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	j4 = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	eQ = 0
	eR = m.Env.PyObject_VectorcallMethod(m, j5, b+64, int32(-2147483645), eQ)
	a = m.M
	eS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eS {
		goto ai
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eT
	if eT != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ai:
	if eR != 0 {
		bn = eR
		bo = l
		bp = o
		bq = n
		goto bt
	}
	g = l
	h = o
	i = n
	j = eQ
	k = 1240
	goto a
bS:
	dN = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[195])))
	bS = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[196])))
	jh = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	aU = m.Env.X_PyDict_GetItem_KnownHash(m, jg, bS, jh)
	a = m.M
	if aU == 0 {
		goto cr
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dO {
		U = aU
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = dO + 1
	U = aU
aj:
	jl = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[205])))
	jm = *(*int32)(unsafe.Add(a, uint32(U)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(jm)+72))
	if dS == 0 {
		goto cs
	}
	jn = m.T0[dS].(func(*base.Module, int32, int32) int32)(m, U, dR)
	a = m.M
	q = jn
ct:
	if q != 0 {
		goto cu
	}
	hU = U
	hV = 0
	hW = 1201
	goto bs
cr:
	dP = m.Env.PyErr_Occurred(m)
	a = m.M
	if dP == 0 {
		goto cv
	}
	ji = m.G13
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	jk = m.Env.PyErr_GivenExceptionMatches(m, dP, jj)
	a = m.M
	if jk == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cv:
	dQ = Fn4947(m, bS)
	a = m.M
	if dQ == 0 {
		goto A
	}
	U = dQ
	goto aj
cs:
	jo = m.Env.PyObject_GetAttr(m, U, dR)
	a = m.M
	q = jo
	goto ct
cu:
	dT = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dT {
		goto ak
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dU
	if dU != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ak:
	dV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dV {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = dV + 1
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dW
	jp = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[206])))
	aV = Fn4931(m, jq, b+68, -2147483647)
	a = m.M
	if aV == 0 {
		aq = q
		ar = l
		as = 0
		at = n
		au = dW
		av = 1201
		ak = q
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aV
	jr = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	o = m.Env.PyObject_VectorcallMethod(m, js, b+64, int32(-2147483646), int32(0))
	a = m.M
	dX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dX {
		goto al
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dY
	if dY != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
al:
	dZ = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dZ {
		goto am
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = d0
	if d0 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
am:
	d1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < d1 {
		goto an
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = d2
	if d2 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
an:
	if o == 0 {
		goto A
	}
	bT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bT {
		d4 = bT
		goto cx
	}
	d3 = bT + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = d3
	d4 = d3
cx:
	jt = m.G22
	if o == jt {
		goto ao
	}
	ju = m.G21
	if o == ju {
		goto ao
	}
	jv = m.G5
	if o != jv {
		goto cy
	}
ao:
	jw = m.G22
	bU = d4
	d7 = base.B2i32(o != jw)
cz:
	if 1073741823 < bU {
		goto ap
	}
	d8 = bU + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = d8
	if d8 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ap:
	if d7 != 0 {
		goto cp
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d9 {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = d9 + 1
cA:
	ea = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ea {
		goto aq
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eb
	if eb != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aq:
	jy = m.G5
	ec = *(*int32)(unsafe.Add(a, uint32(jy)))
	if 1073741823 < ec {
		goto cB
	}
	jz = m.G5
	*(*int32)(unsafe.Add(a, uint32(jz))) = ec + 1
cB:
	ed = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ed {
		goto ar
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ee
	if ee != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ar:
	c = o
	e = o
	goto bT
cy:
	d5 = 0
	d6 = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if !(d5 <= d6) {
		y = o
		z = l
		A = o
		B = n
		C = d5
		D = 1201
		goto c
	}
	jx = *(*int32)(unsafe.Add(a, uint32(o)))
	bU = jx
	d7 = base.B2i32(d6 == 0)
	goto cz
bW:
	eg = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < eg {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = eg + 1
cC:
	bX = *(*int32)(unsafe.Add(a, uint32(an)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < eh {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = eh + 1
cD:
	jC = m.Env.PyException_GetTraceback(m, an)
	a = m.M
	aW = an
	aX = bX
	aY = jC
	goto bX
bY:
	jG = m.Env.PyObject_GetAttr(m, d, ei)
	a = m.M
	w = jG
	goto bZ
as:
	eL = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[195])))
	b8 = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[196])))
	jY = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	a2 = m.Env.X_PyDict_GetItem_KnownHash(m, jX, b8, jY)
	a = m.M
	if a2 == 0 {
		goto cE
	}
	eM = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < eM {
		V = a2
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = eM + 1
	V = a2
	goto B
b2:
	Fn4894(m, aX)
	a = m.M
	Fn4894(m, aW)
	a = m.M
	Fn4894(m, aY)
	a = m.M
	jW = m.G5
	f = jW
	goto as
b5:
	Fn5258(m, ab, aX, aW, aY)
	a = m.M
	jV = m.G5
	s = eu
	t = c
	u = e
	v = jV
	p = r
	goto b
V:
	b1 = *(*int32)(unsafe.Add(a, uint32(ab)+88))
	jM = m.G10
	b2 = 0
	ez = 1211
	if b1 == b2 {
		cq = b2
		cr = ez
		goto X
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(jM)))
	if ad != G {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+88)) = 0
	bl = b1
cG:
	eJ = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < eJ {
		goto C
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = eK
	if eK != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
C:
	Fn5258(m, ab, aX, aW, aY)
	a = m.M
	f = 0
	goto as
b4:
	aZ = *(*int32)(unsafe.Add(a, uint32(r)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	eq = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eq {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = eq + 1
cH:
	er = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < er {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = er + 1
cI:
	bZ = 3
	b0 = b + 64
	es = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < es {
		bj = bZ
		ac = a0
		bk = b0
		ao = aZ
		goto w
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = et
	if et != 0 {
		bj = bZ
		ac = a0
		bk = b0
		ao = aZ
		goto w
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	bj = bZ
	ac = a0
	bk = b0
	ao = aZ
	goto w
cF:
	jN = *(*int32)(unsafe.Add(a, uint32(G)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(jN)+84))
	if eA&67108864 == 0 {
		goto cJ
	}
	jO = Fn5253(m, ad, G)
	a = m.M
	b7 = jO
at:
	if b7 == 0 {
		cq = b2
		cr = ez
		goto X
	}
	eH = *(*int32)(unsafe.Add(a, uint32(ab)+88))
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(ab)+88)) = eI
	if eH == eI {
		goto C
	}
	bl = eH
	goto cG
cJ:
	jP = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)+84))
	if -1 < jQ {
		goto m
	}
	if -1 < eA {
		goto m
	}
	jR = *(*int32)(unsafe.Add(a, uint32(ad)+84))
	if jR&1073741824 == 0 {
		goto m
	}
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(G)+87)))
	if jS&64 == 0 {
		goto m
	}
	eB = 1
	if ad == G {
		a1 = eB
		goto f
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(ad)+172))
	if b3 == 0 {
		goto cK
	}
	eC = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	if 1 <= eC {
		goto cL
	}
	eG = 0
cM:
	b7 = eG
	goto at
m:
	jU = m.Env.PyErr_GivenExceptionMatches(m, ad, G)
	a = m.M
	b7 = jU
	goto at
f:
	eG = a1
	goto cM
cK:
	b6 = ad
cN:
	if b6 == 0 {
		goto cO
	}
	eF = *(*int32)(unsafe.Add(a, uint32(b6)+128))
	if eF != G {
		b6 = eF
		goto cN
	}
	a1 = eB
	goto f
cL:
	b4 = b3 + 16
	b5 = eC + -1
cP:
	eD = *(*int32)(unsafe.Add(a, uint32(b4)))
	eE = base.B2i32(eD == G)
	if eD == G {
		a1 = eE
		goto f
	}
	if b5 != 0 {
		b4 = b4 + 4
		b5 = b5 + -1
		goto cP
	}
	a1 = eE
	goto f
cO:
	jT = m.G15
	a1 = base.B2i32(G == jT)
	goto f
cE:
	eN = m.Env.PyErr_Occurred(m)
	a = m.M
	if eN == 0 {
		goto au
	}
	jZ = m.G13
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	j1 = m.G5
	j2 = m.Env.PyErr_GivenExceptionMatches(m, eN, j0)
	a = m.M
	if j2 != 0 {
		goto cQ
	}
	g = c
	h = e
	i = j1
	j = f
	k = 1218
	goto a
au:
	j3 = m.G5
	eO = Fn4947(m, b8)
	a = m.M
	if eO != 0 {
		V = eO
		goto B
	}
	g = c
	h = e
	i = j3
	j = f
	k = 1218
	goto a
cQ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto au
cm:
	j9 = m.Env.PyObject_GetAttr(m, V, eU)
	a = m.M
	W = j9
	goto cn
co:
	eW = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eW {
		goto av
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eX
	if eX != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
av:
	kb = *(*int32)(unsafe.Add(a, uint32(W)+4))
	kc = m.G27
	if kb == kc {
		goto cR
	}
	e2 = -2147483647
	aJ = 0
	a3 = W
	e3 = am
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aJ
	H = Fn4931(m, a3, e3, e2)
	a = m.M
	if aJ == 0 {
		goto D
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < e4 {
		goto D
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = e5
	if e5 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
D:
	e6 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < e6 {
		goto aw
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = e7
	if e7 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aw:
	kd = m.G5
	if H != 0 {
		goto cT
	}
	g = c
	h = e
	i = kd
	j = f
	k = 1218
	goto a
cR:
	b9 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(W)+12))
	eY = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < eY {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = eY + 1
cU:
	eZ = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < eZ {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = eZ + 1
cV:
	e0 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < e0 {
		goto ax
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = e1
	if e1 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ax:
	e2 = 2
	aJ = ca
	a3 = b9
	e3 = b + 64
	goto cS
cT:
	ke = m.G22
	if H == ke {
		goto ay
	}
	kf = m.G21
	if H == kf {
		goto ay
	}
	kg = m.G5
	if H != kg {
		goto cW
	}
ay:
	kh = m.G22
	e9 = base.B2i32(H == kh)
cX:
	fa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fa {
		goto az
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fb
	if fb != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
az:
	if e9 == 0 {
		goto cY
	}
	fc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fc {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fc + 1
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	kj = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	fd = m.Env.PyObject_VectorcallMethod(m, kk, b+64, int32(-2147483646), int32(0))
	a = m.M
	fe = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fe {
		goto aA
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ff
	if ff != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aA:
	fg = m.G5
	if fd != 0 {
		s = fd
		t = c
		u = e
		v = fg
		p = f
		goto b
	}
	g = c
	h = e
	i = fg
	j = f
	k = 1219
	goto a
cW:
	e8 = m.Env.PyObject_IsTrue(m, H)
	a = m.M
	ki = m.G5
	if 0 <= e8 {
		e9 = e8
		goto cX
	}
	y = H
	z = c
	A = e
	B = ki
	C = f
	D = 1218
	goto c
cY:
	kl = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[208])))
	kn = m.G5
	fh = 1220
	ae = Fn4925(m, km)
	a = m.M
	if ae == 0 {
		g = c
		h = e
		i = kn
		j = f
		k = fh
		goto a
	}
	ko = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	kp = m.G27
	if ko == kp {
		goto c0
	}
	fm = -2147483647
	cd = 0
	a4 = ae
	fn = am
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cd
	I = Fn4931(m, a4, fn, fm)
	a = m.M
	Fn4894(m, cd)
	a = m.M
	fo = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fo {
		goto aB
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fp
	if fp != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aB:
	kq = m.G5
	if I == 0 {
		g = c
		h = e
		i = kq
		j = f
		k = fh
		goto a
	}
	kr = m.G22
	if I == kr {
		goto aC
	}
	ks = m.G21
	if I == ks {
		goto aC
	}
	kt = m.G5
	if I != kt {
		goto c2
	}
aC:
	ku = m.G22
	fr = base.B2i32(I == ku)
c3:
	fs = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fs {
		goto aD
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ft
	if ft != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aD:
	if fr == 0 {
		goto c4
	}
	fu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fu {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fu + 1
c5:
	kw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = kw
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	kx = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	fv = m.Env.PyObject_VectorcallMethod(m, ky, b+64, int32(-2147483645), int32(0))
	a = m.M
	fw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fw {
		goto aE
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fx
	if fx != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aE:
	fy = m.G5
	if fv != 0 {
		s = fv
		t = c
		u = e
		v = fy
		p = f
		goto b
	}
	g = c
	h = e
	i = fy
	j = f
	k = 1221
	goto a
c0:
	cb = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	fi = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < fi {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = fi + 1
c6:
	fj = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < fj {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = fj + 1
c7:
	fk = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fk {
		goto aF
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fl
	if fl != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aF:
	fm = 2
	cd = cc
	a4 = cb
	fn = b + 64
	goto c1
c2:
	fq = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	kv = m.G5
	if 0 <= fq {
		fr = fq
		goto c3
	}
	y = I
	z = c
	A = e
	B = kv
	C = f
	D = 1220
	goto c
c4:
	kz = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[210])))
	kB = m.G5
	af = Fn4925(m, kA)
	a = m.M
	if af == 0 {
		g = c
		h = e
		i = kB
		j = f
		k = 1222
		goto a
	}
	kC = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[211])))
	kD = *(*int32)(unsafe.Add(a, uint32(af)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(kD)+72))
	if fA == 0 {
		goto c8
	}
	kE = m.T0[fA].(func(*base.Module, int32, int32) int32)(m, af, fz)
	a = m.M
	X = kE
c9:
	kG = m.G5
	if X != 0 {
		goto da
	}
	hG = c
	hH = e
	hI = kG
	hJ = f
	hK = 1222
	hL = af
	goto bQ
c8:
	kF = m.Env.PyObject_GetAttr(m, af, fz)
	a = m.M
	X = kF
	goto c9
da:
	fB = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fB {
		goto aG
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fC
	if fC != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aG:
	kH = *(*int32)(unsafe.Add(a, uint32(X)+4))
	kI = m.G27
	if kH == kI {
		goto db
	}
	fH = -2147483647
	cg = 0
	a5 = X
	fI = am
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cg
	J = Fn4931(m, a5, fI, fH)
	a = m.M
	Fn4894(m, cg)
	a = m.M
	fJ = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fJ {
		goto aH
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fK
	if fK != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aH:
	kJ = m.G5
	fL = 1222
	if J == 0 {
		g = c
		h = e
		i = kJ
		j = f
		k = fL
		goto a
	}
	kK = m.G22
	if J == kK {
		goto aI
	}
	kL = m.G21
	if J == kL {
		goto aI
	}
	kM = m.G5
	if J != kM {
		goto dd
	}
aI:
	kN = m.G22
	fN = base.B2i32(J == kN)
de:
	fO = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fO {
		goto aJ
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fP
	if fP != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aJ:
	if fN == 0 {
		goto aK
	}
	kP = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[212])))
	kR = m.G5
	aK = Fn4925(m, kQ)
	a = m.M
	if aK == 0 {
		g = c
		h = e
		i = kR
		j = f
		k = fL
		goto a
	}
	fQ = m.Env.PyObject_IsSubclass(m, c, aK)
	a = m.M
	kS = m.G5
	if fQ != -1 {
		goto df
	}
	y = aK
	z = c
	A = e
	B = kS
	C = f
	D = 1222
	goto c
db:
	ce = *(*int32)(unsafe.Add(a, uint32(X)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(X)+12))
	fD = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < fD {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = fD + 1
dg:
	fE = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < fE {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = fE + 1
dh:
	fF = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fF {
		goto aL
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fG
	if fG != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aL:
	fH = 2
	cg = cf
	a5 = ce
	fI = b + 64
	goto dc
dd:
	fM = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	kO = m.G5
	if 0 <= fM {
		fN = fM
		goto de
	}
	y = J
	z = c
	A = e
	B = kO
	C = f
	D = 1222
	goto c
aK:
	kV = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[213])))
	kX = m.G5
	ag = Fn4925(m, kW)
	a = m.M
	if ag != 0 {
		goto di
	}
	g = c
	h = e
	i = kX
	j = f
	k = 1226
	goto a
df:
	fR = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fR {
		goto aM
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fS
	if fS != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aM:
	if fQ == 0 {
		goto aK
	}
	fT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fT {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fT + 1
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	kT = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	fU = m.Env.PyObject_VectorcallMethod(m, kU, b+64, int32(-2147483646), int32(0))
	a = m.M
	fV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fV {
		goto aN
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fW
	if fW != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aN:
	fX = m.G5
	if fU != 0 {
		s = fU
		t = c
		u = e
		v = fX
		p = f
		goto b
	}
	g = c
	h = e
	i = fX
	j = f
	k = 1225
	goto a
di:
	kY = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[215])))
	kZ = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	fZ = *(*int32)(unsafe.Add(a, uint32(kZ)+72))
	if fZ == 0 {
		goto dk
	}
	k0 = m.T0[fZ].(func(*base.Module, int32, int32) int32)(m, ag, fY)
	a = m.M
	Y = k0
dl:
	k2 = m.G5
	if Y != 0 {
		goto dm
	}
	aw = ag
	ax = c
	ay = e
	az = k2
	aA = f
	aB = 1226
	goto l
dk:
	k1 = m.Env.PyObject_GetAttr(m, ag, fY)
	a = m.M
	Y = k1
	goto dl
dm:
	f0 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < f0 {
		goto aO
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = f1
	if f1 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aO:
	k3 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	k4 = m.G27
	if k3 == k4 {
		goto dn
	}
	f6 = -2147483647
	cj = 0
	a6 = Y
	f7 = am
do:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cj
	K = Fn4931(m, a6, f7, f6)
	a = m.M
	Fn4894(m, cj)
	a = m.M
	f8 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < f8 {
		goto aP
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = f9
	if f9 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
aP:
	k5 = m.G5
	if K != 0 {
		goto dp
	}
	g = c
	h = e
	i = k5
	j = f
	k = 1226
	goto a
dn:
	ch = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	f2 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < f2 {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = f2 + 1
dq:
	f3 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < f3 {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = f3 + 1
dr:
	f4 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < f4 {
		goto aQ
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = f5
	if f5 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aQ:
	f6 = 2
	cj = ci
	a6 = ch
	f7 = b + 64
	goto do
dp:
	k6 = m.G22
	if K == k6 {
		goto aR
	}
	k7 = m.G21
	if K == k7 {
		goto aR
	}
	k8 = m.G5
	if K != k8 {
		goto ds
	}
aR:
	k9 = m.G22
	gb = base.B2i32(K == k9)
dt:
	gc = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gc {
		goto aS
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gd
	if gd != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aS:
	if gb == 0 {
		goto du
	}
	ge = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ge {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ge + 1
dv:
	lb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = lb
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	lc = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	gf = m.Env.PyObject_VectorcallMethod(m, ld, b+64, int32(-2147483645), int32(0))
	a = m.M
	gg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gg {
		goto aT
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gh
	if gh != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aT:
	gi = m.G5
	if gf != 0 {
		s = gf
		t = c
		u = e
		v = gi
		p = f
		goto b
	}
	g = c
	h = e
	i = gi
	j = f
	k = 1227
	goto a
ds:
	ga = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	la = m.G5
	if 0 <= ga {
		gb = ga
		goto dt
	}
	y = K
	z = c
	A = e
	B = la
	C = f
	D = 1226
	goto c
du:
	le = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[196])))
	lg = m.G5
	ah = Fn4925(m, lf)
	a = m.M
	if ah == 0 {
		g = c
		h = e
		i = lg
		j = f
		k = 1228
		goto a
	}
	lh = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[217])))
	li = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(li)+72))
	if gk == 0 {
		goto dw
	}
	lj = m.T0[gk].(func(*base.Module, int32, int32) int32)(m, ah, gj)
	a = m.M
	Z = lj
dx:
	ll = m.G5
	if Z != 0 {
		goto dy
	}
	a9 = ah
	ba = c
	bb = e
	bc = ll
	bd = f
	be = 1228
	goto I
dw:
	lk = m.Env.PyObject_GetAttr(m, ah, gj)
	a = m.M
	Z = lk
	goto dx
dy:
	gl = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gl {
		goto aU
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gm
	if gm != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aU:
	lm = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	ln = m.G27
	if lm == ln {
		goto dz
	}
	gs = -2147483647
	cm = 0
	a7 = Z
	gt = am
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cm
	L = Fn4931(m, a7, gt, gs)
	a = m.M
	Fn4894(m, cm)
	a = m.M
	gu = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gu {
		goto aV
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = gv
	if gv != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aV:
	lo = m.G5
	if L != 0 {
		goto dB
	}
	g = c
	h = e
	i = lo
	j = f
	k = 1228
	goto a
dz:
	ck = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	gn = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < gn {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = gn + 1
dC:
	gp = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < gp {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = gp + 1
dD:
	gq = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gq {
		goto aW
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gr
	if gr != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aW:
	gs = 2
	cm = cl
	a7 = ck
	gt = b + 64
	goto dA
dB:
	lp = m.G22
	if L == lp {
		goto aX
	}
	lq = m.G21
	if L == lq {
		goto aX
	}
	lr = m.G5
	if L != lr {
		goto dE
	}
aX:
	ls = m.G22
	gx = base.B2i32(L == ls)
dF:
	gy = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gy {
		goto aY
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gz
	if gz != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aY:
	if gx == 0 {
		goto dG
	}
	gA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gA {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gA + 1
dH:
	lu = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[218])))
	lv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gC = *(*int32)(unsafe.Add(a, uint32(lv)+72))
	if gC == 0 {
		goto dI
	}
	lw = m.T0[gC].(func(*base.Module, int32, int32) int32)(m, c, gB)
	a = m.M
	aL = lw
dJ:
	ly = m.G5
	if aL != 0 {
		goto dK
	}
	aw = d
	ax = c
	ay = e
	az = ly
	aA = f
	aB = 1229
	goto l
dE:
	gw = m.Env.PyObject_IsTrue(m, L)
	a = m.M
	lt = m.G5
	if 0 <= gw {
		gx = gw
		goto dF
	}
	y = L
	z = c
	A = e
	B = lt
	C = f
	D = 1228
	goto c
dG:
	lB = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[219])))
	lD = m.G5
	ai = Fn4925(m, lC)
	a = m.M
	if ai != 0 {
		goto dL
	}
	g = c
	h = e
	i = lD
	j = f
	k = 1230
	goto a
dI:
	lx = m.Env.PyObject_GetAttr(m, c, gB)
	a = m.M
	aL = lx
	goto dJ
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aL
	lz = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	gD = m.Env.PyObject_VectorcallMethod(m, lA, b+64, int32(-2147483646), int32(0))
	a = m.M
	gE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gE {
		goto aZ
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gF
	if gF != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aZ:
	gG = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gG {
		goto a0
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = gH
	if gH != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
a0:
	gI = m.G5
	if gD != 0 {
		s = gD
		t = c
		u = e
		v = gI
		p = f
		goto b
	}
	g = c
	h = e
	i = gI
	j = f
	k = 1229
	goto a
dL:
	lE = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[221])))
	lF = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	gK = *(*int32)(unsafe.Add(a, uint32(lF)+72))
	if gK == 0 {
		goto dM
	}
	lG = m.T0[gK].(func(*base.Module, int32, int32) int32)(m, ai, gJ)
	a = m.M
	ap = lG
dN:
	lI = m.G5
	if ap != 0 {
		goto dO
	}
	y = ai
	z = c
	A = e
	B = lI
	C = f
	D = 1230
	goto c
dM:
	lH = m.Env.PyObject_GetAttr(m, ai, gJ)
	a = m.M
	ap = lH
	goto dN
dO:
	gL = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gL {
		goto a1
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gM
	if gM != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
a1:
	gN = m.Env.PyObject_IsInstance(m, c, ap)
	a = m.M
	gO = 0
	lJ = m.G5
	if gN == -1 {
		aq = gO
		ar = c
		as = e
		at = lJ
		au = f
		av = 1230
		ak = ap
		goto e
	}
	gP = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gP {
		goto a2
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gQ
	if gQ != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
a2:
	if gN == 0 {
		goto dP
	}
	gR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gR {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gR + 1
dQ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	lK = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	gS = m.Env.PyObject_VectorcallMethod(m, lL, b+64, int32(-2147483646), int32(0))
	a = m.M
	gT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gT {
		goto a3
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gU
	if gU != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a3:
	gV = m.G5
	if gS != 0 {
		s = gS
		t = c
		u = e
		v = gV
		p = f
		goto b
	}
	g = c
	h = e
	i = gV
	j = f
	k = 1231
	goto a
dP:
	lM = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[223])))
	lO = m.G5
	aM = Fn4925(m, lN)
	a = m.M
	if aM == 0 {
		g = c
		h = e
		i = lO
		j = f
		k = 1232
		goto a
	}
	gW = m.Env.PyObject_IsInstance(m, c, aM)
	a = m.M
	lP = m.G5
	if gW == -1 {
		aq = gO
		ar = c
		as = e
		at = lP
		au = f
		av = 1232
		ak = aM
		goto e
	}
	gX = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gX {
		goto a4
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gY
	if gY != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
a4:
	if gW == 0 {
		goto dR
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gZ {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gZ + 1
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	lQ = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	g0 = m.Env.PyObject_VectorcallMethod(m, lR, b+64, int32(-2147483646), int32(0))
	a = m.M
	g1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < g1 {
		goto a5
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = g2
	if g2 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a5:
	g3 = m.G5
	if g0 != 0 {
		s = g0
		t = c
		u = e
		v = g3
		p = f
		goto b
	}
	g = c
	h = e
	i = g3
	j = f
	k = 1233
	goto a
dR:
	lS = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[225])))
	lU = m.G5
	aj = Fn4925(m, lT)
	a = m.M
	if aj == 0 {
		g = c
		h = e
		i = lU
		j = f
		k = 1236
		goto a
	}
	lV = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[226])))
	lW = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	g5 = *(*int32)(unsafe.Add(a, uint32(lW)+72))
	if g5 == 0 {
		goto dT
	}
	lX = m.T0[g5].(func(*base.Module, int32, int32) int32)(m, aj, g4)
	a = m.M
	aa = lX
dU:
	lZ = m.G5
	if aa != 0 {
		goto dV
	}
	aw = aj
	ax = c
	ay = e
	az = lZ
	aA = f
	aB = 1236
	goto l
dT:
	lY = m.Env.PyObject_GetAttr(m, aj, g4)
	a = m.M
	aa = lY
	goto dU
dV:
	g6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < g6 {
		goto a6
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = g7
	if g7 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
a6:
	l4 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	l5 = m.G27
	if l4 == l5 {
		goto dW
	}
	cp = 0
	hc = -2147483647
	a8 = aa
	hd = am
dX:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cp
	N = Fn4931(m, a8, hd, hc)
	a = m.M
	Fn4894(m, cp)
	a = m.M
	he = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < he {
		goto a7
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = hf
	if hf != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
a7:
	l6 = m.G5
	if N != 0 {
		goto dY
	}
	g = c
	h = e
	i = l6
	j = f
	k = 1236
	goto a
dW:
	cn = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	co = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	g8 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < g8 {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = g8 + 1
dZ:
	g9 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < g9 {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = g9 + 1
d0:
	ha = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ha {
		goto a8
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hb
	if hb != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
a8:
	cp = co
	hc = 2
	a8 = cn
	hd = b + 64
	goto dX
dY:
	l7 = m.G22
	if N == l7 {
		goto a9
	}
	l8 = m.G21
	if N == l8 {
		goto a9
	}
	l9 = m.G5
	if N != l9 {
		goto d1
	}
a9:
	ma = m.G22
	hi = base.B2i32(N == ma)
d2:
	hj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hj {
		goto ba
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = hk
	if hk != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ba:
	if hi == 0 {
		goto d3
	}
	hl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hl {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = hl + 1
d4:
	mc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = mc
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	md = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	hm = m.Env.PyObject_VectorcallMethod(m, me, b+64, int32(-2147483645), int32(0))
	a = m.M
	hn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hn {
		goto bb
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ho
	if ho != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bb:
	hp = m.G5
	if hm != 0 {
		s = hm
		t = c
		u = e
		v = hp
		p = f
		goto b
	}
	g = c
	h = e
	i = hp
	j = f
	k = 1237
	goto a
d1:
	hg = 0
	hh = m.Env.PyObject_IsTrue(m, N)
	a = m.M
	mb = m.G5
	if hg <= hh {
		hi = hh
		goto d2
	}
	aq = hg
	ar = c
	as = e
	at = mb
	au = f
	av = 1236
	ak = N
	goto e
d3:
	mf = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[228])))
	mg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hr = *(*int32)(unsafe.Add(a, uint32(mg)+72))
	if hr == 0 {
		goto d5
	}
	mh = m.T0[hr].(func(*base.Module, int32, int32) int32)(m, d, hq)
	a = m.M
	x = mh
d6:
	mj = m.G5
	if x != 0 {
		goto d7
	}
	g = c
	h = e
	i = mj
	j = f
	k = 1242
	goto a
d5:
	mi = m.Env.PyObject_GetAttr(m, d, hq)
	a = m.M
	x = mi
	goto d6
d7:
	mk = m.G22
	if x == mk {
		goto bc
	}
	ml = m.G21
	if x == ml {
		goto bc
	}
	mm = m.G5
	if x != mm {
		goto d8
	}
bc:
	mn = m.G22
	hu = base.B2i32(x == mn)
d9:
	hv = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hv {
		goto bd
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hw
	if hw != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bd:
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	if hu == 0 {
		goto ea
	}
	if 1073741823 < bm {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bm + 1
eb:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	mp = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	hx = m.Env.PyObject_VectorcallMethod(m, mq, b+64, int32(-2147483646), int32(0))
	a = m.M
	hy = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hy {
		goto be
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hz
	if hz != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
be:
	hA = m.G5
	if hx != 0 {
		s = hx
		t = c
		u = e
		v = hA
		p = f
		goto b
	}
	g = c
	h = e
	i = hA
	j = f
	k = 1243
	goto a
d8:
	hs = 0
	ht = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	mo = m.G5
	if hs <= ht {
		hu = ht
		goto d9
	}
	aq = hs
	ar = c
	as = e
	at = mo
	au = f
	av = 1242
	ak = x
	goto e
ea:
	if 1073741823 < bm {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bm + 1
ec:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	mr = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	hB = m.Env.PyObject_VectorcallMethod(m, ms, b+64, int32(-2147483646), int32(0))
	a = m.M
	hC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hC {
		goto bf
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hD
	if hD != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bf:
	hE = m.G5
	if hB != 0 {
		s = hB
		t = c
		u = e
		v = hE
		p = f
		goto b
	}
	g = c
	h = e
	i = hE
	j = f
	k = 1244
	goto a
}
func Fn6091(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b8, e7, c, e8, bv, bw, b9, e9, fa, G, be, fb, fc, fd, bf, ca int32
	var g, fe, cb, ff, cc, fg, bg, fh, fi, fj, cd, ce, fk, s, fl, fm int32
	var fn, fo, cf, cg, ap, ch, ci, cj, fp, bh, fq, ck, fr, fs, bx, ft int32
	var cl, fu, fv, H, f, aD, cm, cn, co, fw, by, fx, aE, cp, cq, fy int32
	var fz, fA, cr, B, fB, fC, bz, bA, cs, ct, cu, cv, aq, aF, cw, cx int32
	var e, cy, cz, cA, cB, cC, aG, b, cD, fD, cE, fE, cF, fF, fG, ar int32
	var cG, cH, fH, fI, cI, fJ, cJ, fK, fL, x, cK, bi, cL, fM, fN, cM int32
	var cN, fO, cO, fP, cP, fQ, fR, I, cQ, cR, cS, fS, cT, fT, cU, fU int32
	var fV, J, cV, bB, t, cW, cX, u, fW, cY, fX, cZ, fY, fZ, K, c0 int32
	var f0, c1, c2, c3, c4, bj, c5, f1, f2, c6, c7, h, c8, bk, f3, f4 int32
	var c9, da, d, f5, f6, f7, f8, db, dc, bC, v, dd, f9, ga, de, df int32
	var dg, bl, dh, gb, di, j, bD, bm, C, r, gc, gd, dj, ge, bE, dk int32
	var bF, dl, bG, dm, bH, dn, do, gf, gg, gh, dp, dq, dr, ds, dt, bn int32
	var du, gi, gj, dv, dw, dx, y, bo, dy, dz, gk, dA, gl, dB, gm, gn int32
	var L, gp, dC, dD, gq, gr, gs, gt, gu, D, dE, bp, dF, gv, gw, dG int32
	var dH, dI, w, gx, dJ, gy, dK, gz, gA, N, dL, gB, dM, dN, dO, bq int32
	var dP, gC, gD, dQ, dR, dS, gE, bI, gF, aH, dT, dU, gG, gH, gI, dV int32
	var i, dW, gJ, bJ, gK, aI, dX, dY, gL, gM, gN, dZ, k, aJ, d0, z int32
	var d1, gO, d2, gP, gQ, bK, d3, gR, gS, gT, gU, d4, d5, aK, d6, d7 int32
	var d8, d9, gV, gW, bL, bM, ea, eb, ec, ed, ee, as, aL, ef, eg, eh int32
	var ei, ej, ek, el, em, en, eo, ep, eq, er, es, et, br, eu, ev, aM int32
	var aN, aO, bN, bO, bP, bQ, bR, bS, bT, bU, bV, aP, O, P, E, Q int32
	var R, S, T, U, V, W, X, ew, ex, bW, bX, bY, bZ, b0, b1, b2 int32
	var b3, b4, b5, b6, ey, ez, eA, eB, eC, bs, at, au, av, aw, ax, ay int32
	var az, aA, aB, aC, eD, eE, aQ, aR, aS, aT, aU, aV, aW, aX, aY, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, eF, eG, ah, aZ, ai, bt, a0, a1 int32
	var a2, a3, a4, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, l, n int32
	var o, p, q, eS, a5, a6, a7, a8, a9, ba, bb, eT, eU, aj, ak, al int32
	var am, an, ao, eV, eW, eX, eY, eZ, e0, e1, e2, b7, e3, F, A, bu int32
	var e4, e5, e6, bc, bd int32
	var gX int64
	_, _ = fd, fj
	b8 = 0
	e7 = m.G0
	c = e7 - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = b8
	e8 = m.G1
	gX = *(*int64)(unsafe.Add(a, uint32(e8)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = gX
	if l3 == b8 {
		goto D
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bv < 0 {
		goto c
	}
	if bv == 0 {
		goto D
	}
	switch l2 {
	case 0:
		goto E
	case 1:
		goto ax
	default:
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	bg = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = bg + 67415
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bg + 4357
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bg + 122704
	fh = m.G10
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = m.Env.PyErr_Format(m, fi, bg+122245, c)
	a = m.M
c:
	e6 = m.G1
	Fn5991(m, e6+67368, 239, e6+1799)
	a = m.M
	bc = 0
	bd = c
g:
	m.G0 = bd + 80
	return bc
F:
	if s != 0 {
		goto az
	}
	b7 = 242
G:
	e3 = m.G1
	Fn5991(m, e3+67368, b7, e3+1799)
	a = m.M
	F = 0
	A = c
d:
	bu = *(*int32)(unsafe.Add(a, uint32(A)+60))
	if bu == 0 {
		bc = F
		bd = A
		goto g
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < e4 {
		bc = F
		bd = A
		goto g
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = e5
	if e5 != 0 {
		bc = F
		bd = A
		goto g
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	bc = F
	bd = A
	goto g
aA:
	fk = m.Env.PyObject_GetAttr(m, g, cb)
	a = m.M
	s = fk
	goto F
aB:
	if G == 0 {
		goto c
	}
	cd = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cd {
		goto c
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ce
	if ce != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto c
q:
	fe = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[232])))
	ff = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(ff)+72))
	if cc == 0 {
		goto aA
	}
	fg = m.T0[cc].(func(*base.Module, int32, int32) int32)(m, g, cb)
	a = m.M
	s = fg
	goto F
D:
	if l2 != 1 {
		goto ay
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l1)))
	ca = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ca {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = ca + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bf
	g = bf
	goto q
E:
	e9 = m.G1
	fa = Fn6073(m, l3, l1+l2<<2, c+64, c+60, l2, bv, e9+67415)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if fa < 0 {
		goto aB
	}
	if l2 != 0 {
		g = G
		goto q
	}
	if G != 0 {
		g = G
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	be = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = be + 67415
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = be + 4357
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = be + 122704
	fb = m.G10
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = m.Env.PyErr_Format(m, fc, be+122245, c+32)
	a = m.M
	goto c
ax:
	bw = *(*int32)(unsafe.Add(a, uint32(l1)))
	b9 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < b9 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = b9 + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bw
	goto E
az:
	fl = m.G22
	if s == fl {
		goto H
	}
	fm = m.G21
	if s == fm {
		goto H
	}
	fn = m.G5
	if s != fn {
		goto aE
	}
H:
	fo = m.G22
	ch = base.B2i32(s == fo)
aF:
	ci = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ci {
		goto I
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cj
	if cj != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
I:
	fp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(fp)+72))
	if ch != 0 {
		goto aG
	}
	fq = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[233])))
	if bh == 0 {
		goto aH
	}
	fr = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, g, ck)
	a = m.M
	bx = fr
aI:
	if bx != 0 {
		F = bx
		A = c
		goto d
	}
	b7 = 253
	goto G
h:
	if ao == 0 {
		goto r
	}
	eV = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eV {
		goto r
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = eW
	if eW != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
r:
	if an == 0 {
		goto s
	}
	eX = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < eX {
		goto s
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = eY
	if eY != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
s:
	if am == 0 {
		goto t
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eZ {
		goto t
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = e0
	if e0 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
t:
	if al == 0 {
		F = aj
		A = ak
		goto d
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < e1 {
		F = aj
		A = ak
		goto d
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = e2
	if e2 != 0 {
		F = aj
		A = ak
		goto d
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	F = aj
	A = ak
	goto d
u:
	eT = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < eT {
		aj = a5
		ak = a6
		al = a7
		am = a8
		an = a9
		ao = ba
		goto h
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = eU
	if eU != 0 {
		aj = a5
		ak = a6
		al = a7
		am = a8
		an = a9
		ao = ba
		goto h
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
	aj = a5
	ak = a6
	al = a7
	am = a8
	an = a9
	ao = ba
	goto h
a:
	eS = m.G1
	Fn5991(m, eS+67368, l, eS+1799)
	a = m.M
	a5 = 0
	a6 = c
	a7 = n
	a8 = o
	a9 = p
	ba = q
	bb = f
	goto u
J:
	eR = 0
	l = eO
	n = eR
	o = eR
	p = eP
	q = eQ
	goto a
K:
	eN = 0
	eO = 257
	eP = eN
	eQ = eN
	goto J
i:
	if ai == 0 {
		goto v
	}
	eH = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eH {
		goto v
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eI
	if eI != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
v:
	if ah == 0 {
		goto w
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eJ {
		goto w
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eK
	if eK != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
w:
	eL = m.G1
	Fn5991(m, eL+67368, bt, eL+1799)
	a = m.M
	eM = 0
	if a4 != 0 {
		a5 = eM
		a6 = aZ
		a7 = a0
		a8 = a1
		a9 = a2
		ba = a3
		bb = a4
		goto u
	}
	aj = eM
	ak = aZ
	al = a0
	am = a1
	an = a2
	ao = a3
	goto h
e:
	eF = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eF {
		ah = Y
		aZ = c
		ai = Z
		bt = aa
		a0 = ac
		a1 = ad
		a2 = ae
		a3 = af
		a4 = ag
		goto i
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eG
	if eG != 0 {
		ah = Y
		aZ = c
		ai = Z
		bt = aa
		a0 = ac
		a1 = ad
		a2 = ae
		a3 = af
		a4 = ag
		goto i
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	ah = Y
	aZ = c
	ai = Z
	bt = aa
	a0 = ac
	a1 = ad
	a2 = ae
	a3 = af
	a4 = ag
	goto i
j:
	if aT == 0 {
		ah = aQ
		aZ = c
		ai = aR
		bt = aS
		a0 = aU
		a1 = aV
		a2 = aW
		a3 = aX
		a4 = aY
		goto i
	}
	Y = aQ
	Z = aR
	aa = aS
	ab = aT
	ac = aU
	ad = aV
	ae = aW
	af = aX
	ag = aY
	goto e
k:
	eD = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eD {
		aQ = at
		aR = av
		aS = aw
		aT = ax
		aU = ay
		aV = az
		aW = aA
		aX = aB
		aY = aC
		goto j
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eE
	if eE != 0 {
		aQ = at
		aR = av
		aS = aw
		aT = ax
		aU = ay
		aV = az
		aW = aA
		aX = aB
		aY = aC
		goto j
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	aQ = at
	aR = av
	aS = aw
	aT = ax
	aU = ay
	aV = az
	aW = aA
	aX = aB
	aY = aC
	goto j
L:
	bs = 0
	at = bs
	au = eA
	av = bs
	aw = eB
	ax = eC
	ay = bs
	az = bs
	aA = b
	aB = e
	aC = f
	goto k
M:
	eA = ey
	eB = ez
	eC = 0
	goto L
N:
	b6 = 0
	Y = b6
	Z = b6
	aa = 266
	ab = u
	ac = b6
	ad = t
	ae = b
	af = e
	ag = f
	goto e
O:
	if bX == 0 {
		aQ = bW
		aR = bY
		aS = bZ
		aT = b0
		aU = b1
		aV = b2
		aW = b3
		aX = b4
		aY = b5
		goto j
	}
	at = bW
	au = bX
	av = bY
	aw = bZ
	ax = b0
	ay = b1
	az = b2
	aA = b3
	aB = b4
	aC = b5
	goto k
b:
	ew = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ew {
		goto P
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ex
	if ex != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
P:
	bW = O
	bX = P
	bY = Q
	bZ = R
	b0 = S
	b1 = T
	b2 = U
	b3 = V
	b4 = W
	b5 = X
	goto O
Q:
	aP = 0
	if bO == aP {
		bW = aP
		bX = bN
		bY = aP
		bZ = bP
		b0 = bQ
		b1 = bR
		b2 = bS
		b3 = bT
		b4 = bU
		b5 = bV
		goto O
	}
	O = aP
	P = bN
	E = bO
	Q = aP
	R = bP
	S = bQ
	T = bR
	U = bS
	V = bT
	W = bU
	X = bV
	goto b
aE:
	cf = 0
	cg = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if cf <= cg {
		ch = cg
		goto aF
	}
	ap = 0
	bN = ap
	bO = s
	bP = 242
	bQ = cf
	bR = ap
	bS = ap
	bT = ap
	bU = ap
	bV = ap
	goto Q
aG:
	ft = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[232])))
	if bh == 0 {
		goto aJ
	}
	fu = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, g, cl)
	a = m.M
	H = fu
aK:
	if H != 0 {
		goto aL
	}
	b7 = 255
	goto G
aH:
	fs = m.Env.PyObject_GetAttr(m, g, ck)
	a = m.M
	bx = fs
	goto aI
aJ:
	fv = m.Env.PyObject_GetAttr(m, g, cl)
	a = m.M
	H = fv
	goto aK
aL:
	f = Fn6068(m, H, -1, 1)
	a = m.M
	if f != 0 {
		goto aM
	}
	aD = 0
	en = H
	eo = 255
	ep = aD
	eq = aD
	er = aD
	es = aD
	et = aD
aN:
	br = 0
	O = br
	P = br
	E = en
	Q = br
	R = eo
	S = br
	T = ep
	U = eq
	V = er
	W = es
	X = et
	goto b
f:
	Fn5973(m, aO)
	a = m.M
	bN = aM
	bO = aN
	bP = 278
	bQ = v
	bR = d
	bS = h
	bT = b
	bU = e
	bV = f
	goto Q
R:
	ev = 0
	aM = ev
	aN = bC
	aO = ev
	goto f
S:
	eu = 0
	Y = eu
	Z = eu
	aa = 286
	ab = w
	ac = d
	ad = h
	ae = b
	af = e
	ag = f
	goto e
aM:
	cm = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cm {
		goto T
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cn
	if cn != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
T:
	co = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[234])))
	by = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[235])))
	fx = *(*int32)(unsafe.Add(a, uint32(by)+12))
	aE = m.Env.X_PyDict_GetItem_KnownHash(m, fw, by, fx)
	a = m.M
	if aE == 0 {
		goto aO
	}
	cp = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cp {
		B = aE
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = cp + 1
	B = aE
U:
	fB = *(*int32)(unsafe.Add(a, uint32(B)+4))
	fC = m.G27
	if fB == fC {
		goto aP
	}
	aq = 0
	aF = B
	cw = c + 68
	cx = -2147483647
aQ:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aq
	e = Fn5990(m, aF, cw, cx)
	a = m.M
	if aq == 0 {
		goto x
	}
	cy = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cy {
		goto x
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cz
	if cz != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
x:
	cA = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cA {
		goto V
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = cB
	if cB != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
V:
	if e != 0 {
		goto aR
	}
	cC = 0
	eO = 257
	eP = cC
	eQ = cC
	goto J
aO:
	cq = m.Env.PyErr_Occurred(m)
	a = m.M
	if cq == 0 {
		goto aS
	}
	fy = m.G13
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = m.Env.PyErr_GivenExceptionMatches(m, cq, fz)
	a = m.M
	if fA == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aS:
	cr = Fn5993(m, by)
	a = m.M
	if cr == 0 {
		goto K
	}
	B = cr
	goto U
aP:
	bz = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(B)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < cs {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = cs + 1
aT:
	ct = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < ct {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = ct + 1
aU:
	cu = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cu {
		goto W
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cv
	if cv != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
W:
	aq = bA
	aF = bz
	cw = c + 64
	cx = 2
	goto aQ
aR:
	aG = 0
	b = m.Env.PyList_New(m, aG)
	a = m.M
	if b == 0 {
		cD = 0
		l = 259
		n = cD
		o = aG
		p = cD
		q = e
		goto a
	}
	fD = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[236])))
	fE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(fE)+72))
	if cF == 0 {
		goto aV
	}
	fF = m.T0[cF].(func(*base.Module, int32, int32) int32)(m, g, cE)
	a = m.M
	ar = fF
aW:
	if ar != 0 {
		goto aX
	}
	l = 262
	n = 0
	o = aG
	p = b
	q = e
	goto a
aV:
	fG = m.Env.PyObject_GetAttr(m, g, cE)
	a = m.M
	ar = fG
	goto aW
aX:
	cG = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cG {
		goto X
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cH
	if cH != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
X:
	fH = m.G5
	if ar == fH {
		goto l
	}
	fI = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[236])))
	fJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(fJ)+72))
	if cJ == 0 {
		goto aY
	}
	fK = m.T0[cJ].(func(*base.Module, int32, int32) int32)(m, g, cI)
	a = m.M
	x = fK
aZ:
	if x != 0 {
		goto a0
	}
	l = 263
	n = 0
	o = aG
	p = b
	q = e
	goto a
l:
	fO = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[232])))
	fP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(fP)+72))
	if cP == 0 {
		goto a1
	}
	fQ = m.T0[cP].(func(*base.Module, int32, int32) int32)(m, g, cO)
	a = m.M
	I = fQ
a2:
	if I != 0 {
		goto a3
	}
	l = 264
	n = 0
	o = aG
	p = b
	q = e
	goto a
aY:
	fL = m.Env.PyObject_GetAttr(m, g, cI)
	a = m.M
	x = fL
	goto aZ
a0:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if cK <= bi {
		goto Y
	}
	if bi <= cK>>1 {
		goto Y
	}
	cL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cL {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = cL + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bi + 1
	fM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(fM+bi<<2))) = x
a5:
	cM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cM {
		goto l
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cN
	if cN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto l
Y:
	fN = m.Env.PyList_Append(m, b, x)
	a = m.M
	if fN != -1 {
		goto a5
	}
	ey = x
	ez = 263
	goto M
a1:
	fR = m.Env.PyObject_GetAttr(m, g, cO)
	a = m.M
	I = fR
	goto a2
a3:
	cQ = m.Env.PyObject_Size(m, I)
	a = m.M
	if cQ == -1 {
		ey = I
		ez = 264
		goto M
	}
	cR = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cR {
		goto Z
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cS
	if cS != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
Z:
	if cQ < 2 {
		h = 0
		goto m
	}
	fS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[232])))
	fT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(fT)+72))
	if cU == 0 {
		goto a6
	}
	fU = m.T0[cU].(func(*base.Module, int32, int32) int32)(m, g, cT)
	a = m.M
	J = fU
a7:
	if J != 0 {
		goto a8
	}
	cV = 0
	l = 265
	n = cV
	o = cV
	p = b
	q = e
	goto a
m:
	c8 = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[237])))
	f3 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[238])))
	f4 = m.Env.PyObject_GetOptionalAttr(m, f, f3, c+64)
	a = m.M
	if f4 != 0 {
		goto a9
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < c9 {
		d = bk
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = c9 + 1
	d = bk
aa:
	f5 = m.G22
	if d == f5 {
		goto ab
	}
	f6 = m.G21
	if d == f6 {
		goto ab
	}
	f7 = m.G5
	if d != f7 {
		goto ba
	}
ab:
	f8 = m.G22
	dc = base.B2i32(d == f8)
bb:
	if dc == 0 {
		goto n
	}
	bC = 0
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == bC {
		goto R
	}
	dd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f9 = m.G28
	if dd == f9 {
		goto bc
	}
	ga = m.G29
	if dd != ga {
		goto bd
	}
bc:
	de = 0
	df = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < df {
		j = d
		bD = de
		bm = de
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = df + 1
	dg = 0
	j = d
	bD = dg
	bm = dg
ac:
	C = bD
	r = 0
y:
	if bm != 0 {
		goto be
	}
	gc = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gd = m.G28
	dj = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if gc != gd {
		goto bf
	}
	if dj <= C {
		goto o
	}
	ge = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(ge+C<<2)))
	dk = *(*int32)(unsafe.Add(a, uint32(bE)))
	if dk < 1073741824 {
		bG = bE
		dm = dk
		goto ad
	}
	bH = bE
ae:
	y = bH
	bo = C + 1
bg:
	if r == 0 {
		goto z
	}
	dy = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dy {
		goto z
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dz
	if dz != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
z:
	gk = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[239])))
	gl = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(gl)+72))
	if dB == 0 {
		goto bh
	}
	gm = m.T0[dB].(func(*base.Module, int32, int32) int32)(m, y, dA)
	a = m.M
	L = gm
bi:
	if L != 0 {
		goto bj
	}
	aM = j
	aN = 0
	aO = y
	goto f
a6:
	fV = m.Env.PyObject_GetAttr(m, g, cT)
	a = m.M
	J = fV
	goto a7
a8:
	bB = 0
	t = Fn6068(m, J, bB, bB)
	a = m.M
	if t == 0 {
		eA = J
		eB = 265
		eC = bB
		goto L
	}
	cW = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cW {
		goto af
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cX
	if cX != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
af:
	u = m.Env.PyDict_New(m)
	a = m.M
	if u == 0 {
		l = 266
		n = 0
		o = t
		p = b
		q = e
		goto a
	}
	fW = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[239])))
	fX = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(fX)+72))
	if cZ == 0 {
		goto bk
	}
	fY = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, t, cY)
	a = m.M
	K = fY
bl:
	if K == 0 {
		goto N
	}
	c0 = 0
	f0 = m.Env.PyDict_SetItem(m, u, K, t)
	a = m.M
	if c0 <= f0 {
		goto bm
	}
	c1 = 0
	at = c1
	au = K
	av = c0
	aw = 266
	ax = u
	ay = c1
	az = t
	aA = b
	aB = e
	aC = f
	goto k
bk:
	fZ = m.Env.PyObject_GetAttr(m, t, cY)
	a = m.M
	K = fZ
	goto bl
bm:
	c2 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < c2 {
		goto ag
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = c3
	if c3 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ag:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c4 <= bj {
		goto ah
	}
	if bj <= c4>>1 {
		goto ah
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c5 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = c5 + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bj + 1
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(f1+bj<<2))) = u
bo:
	c6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c6 {
		h = t
		goto m
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c7
	if c7 != 0 {
		h = t
		goto m
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	h = t
	goto m
ah:
	f2 = m.Env.PyList_Append(m, b, u)
	a = m.M
	if f2 == -1 {
		goto N
	}
	goto bo
a9:
	da = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if da != 0 {
		d = da
		goto aa
	}
	l = 271
	n = 0
	o = h
	p = b
	q = e
	goto a
ba:
	db = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= db {
		dc = db
		goto bb
	}
	l = 272
	n = d
	o = h
	p = b
	q = e
	goto a
n:
	gq = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[240])))
	gs = m.Env.PyObject_HasAttrWithError(m, f, gr)
	a = m.M
	switch gs + 1 {
	case 0:
		l = 282
		n = d
		o = h
		p = b
		q = e
		goto a
	case 1:
		goto p
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	gt = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[241])))
	D = Fn5990(m, gu, c+68, -2147483647)
	a = m.M
	if D != 0 {
		goto bp
	}
	l = 283
	n = d
	o = h
	p = b
	q = e
	goto a
bd:
	bl = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if bl == 0 {
		goto R
	}
	dh = 0
	gb = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	di = *(*int32)(unsafe.Add(a, uint32(gb)+112))
	if di == dh {
		aM = bl
		aN = bC
		aO = dh
		goto f
	}
	j = bl
	bD = -1
	bm = di
	goto ac
o:
	dp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dp {
		goto ai
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dq
	if dq != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ai:
	if r == 0 {
		goto A
	}
	dr = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dr {
		goto A
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ds
	if ds != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
A:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if dt <= bn {
		goto aj
	}
	if bn <= dt>>1 {
		goto aj
	}
	du = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < du {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = du + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bn + 1
	gi = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(gi+bn<<2))) = v
br:
	dw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dw {
		goto n
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dx
	if dx != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto n
be:
	dn = m.T0[bm].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if dn != 0 {
		y = dn
		bo = C
		goto bg
	}
	do = m.Env.PyErr_Occurred(m)
	a = m.M
	if do == 0 {
		goto o
	}
	gf = m.G18
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = Fn6014(m, do, gg)
	a = m.M
	if gh != 0 {
		goto bs
	}
	aM = j
	aN = 0
	aO = r
	goto f
ad:
	*(*int32)(unsafe.Add(a, uint32(bG))) = dm + 1
	bH = bG
	goto ae
bf:
	if dj <= C {
		goto o
	}
	bF = *(*int32)(unsafe.Add(a, uint32(j+16+C<<2)))
	dl = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < dl {
		bH = bF
		goto ae
	}
	bG = bF
	dm = dl
	goto ad
bs:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
aj:
	gj = m.Env.PyList_Append(m, b, v)
	a = m.M
	if gj != -1 {
		goto br
	}
	dv = 0
	Y = dv
	Z = dv
	aa = 278
	ab = v
	ac = d
	ad = h
	ae = b
	af = e
	ag = f
	goto e
bh:
	gn = m.Env.PyObject_GetAttr(m, y, dA)
	a = m.M
	L = gn
	goto bi
bj:
	gp = m.Env.PyDict_SetItem(m, v, L, y)
	a = m.M
	if gp != 0 {
		aM = j
		aN = L
		aO = y
		goto f
	}
	dC = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dC {
		C = bo
		r = y
		goto y
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dD
	if dD != 0 {
		C = bo
		r = y
		goto y
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	C = bo
	r = y
	goto y
p:
	w = m.Env.PyDict_New(m)
	a = m.M
	if w != 0 {
		goto bt
	}
	l = 286
	n = d
	o = h
	p = b
	q = e
	goto a
bp:
	dE = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if dE <= bp {
		goto ak
	}
	if bp <= dE>>1 {
		goto ak
	}
	dF = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dF {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = dF + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bp + 1
	gv = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(gv+bp<<2))) = D
bv:
	dH = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dH {
		goto p
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dI
	if dI != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto p
ak:
	gw = m.Env.PyList_Append(m, b, D)
	a = m.M
	if gw != -1 {
		goto bv
	}
	dG = 0
	Y = dG
	Z = dG
	aa = 283
	ab = D
	ac = d
	ad = h
	ae = b
	af = e
	ag = f
	goto e
bt:
	gx = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[239])))
	gy = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(gy)+72))
	if dK == 0 {
		goto bw
	}
	gz = m.T0[dK].(func(*base.Module, int32, int32) int32)(m, f, dJ)
	a = m.M
	N = gz
bx:
	if N == 0 {
		goto S
	}
	dL = 0
	gB = m.Env.PyDict_SetItem(m, w, N, f)
	a = m.M
	if dL <= gB {
		goto by
	}
	at = 0
	au = N
	av = dL
	aw = 286
	ax = w
	ay = d
	az = h
	aA = b
	aB = e
	aC = f
	goto k
bw:
	gA = m.Env.PyObject_GetAttr(m, f, dJ)
	a = m.M
	N = gA
	goto bx
by:
	dM = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dM {
		goto al
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dN
	if dN != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
al:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if dO <= bq {
		goto am
	}
	if bq <= dO>>1 {
		goto am
	}
	dP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dP {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = dP + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bq + 1
	gC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(gC+bq<<2))) = w
bA:
	dQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dQ {
		goto an
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dR
	if dR != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
an:
	dS = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[234])))
	bI = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[242])))
	gF = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	aH = m.Env.X_PyDict_GetItem_KnownHash(m, gE, bI, gF)
	a = m.M
	if aH == 0 {
		goto bB
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dT {
		i = aH
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = dT + 1
	i = aH
ao:
	dW = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[234])))
	bJ = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[243])))
	gK = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	aI = m.Env.X_PyDict_GetItem_KnownHash(m, gJ, bJ, gK)
	a = m.M
	if aI == 0 {
		goto bC
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dX {
		k = aI
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = dX + 1
	k = aI
ap:
	aJ = 288
	d0 = 0
	z = m.Env.PySequence_Tuple(m, b)
	a = m.M
	if z != 0 {
		goto bD
	}
	d1 = 0
	O = d1
	P = d0
	E = i
	Q = k
	R = aJ
	S = d1
	T = d
	U = h
	V = b
	W = e
	X = f
	goto b
am:
	gD = m.Env.PyList_Append(m, b, w)
	a = m.M
	if gD == -1 {
		goto S
	}
	goto bA
aq:
	en = i
	eo = 288
	ep = d
	eq = h
	er = b
	es = e
	et = f
	goto aN
B:
	l = 288
	n = d
	o = h
	p = b
	q = e
	goto a
bB:
	dU = m.Env.PyErr_Occurred(m)
	a = m.M
	if dU == 0 {
		goto bE
	}
	gG = m.G13
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	gI = m.Env.PyErr_GivenExceptionMatches(m, dU, gH)
	a = m.M
	if gI == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bE:
	dV = Fn5993(m, bI)
	a = m.M
	if dV == 0 {
		goto B
	}
	i = dV
	goto ao
bC:
	dY = m.Env.PyErr_Occurred(m)
	a = m.M
	if dY == 0 {
		goto bF
	}
	gL = m.G13
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = m.Env.PyErr_GivenExceptionMatches(m, dY, gM)
	a = m.M
	if gN == 0 {
		goto aq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bF:
	dZ = Fn5993(m, bJ)
	a = m.M
	if dZ == 0 {
		goto aq
	}
	k = dZ
	goto ap
bD:
	gO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(gO)+64))
	if d2 == 0 {
		goto bG
	}
	gP = m.G1
	gQ = m.Env.Py_EnterRecursiveCall(m, gP+12537)
	a = m.M
	if gQ == 0 {
		goto bH
	}
	O = z
	P = d0
	E = i
	Q = k
	R = aJ
	S = 0
	T = d
	U = h
	V = b
	W = e
	X = f
	goto b
ar:
	d6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d6 {
		goto as
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = d7
	if d7 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
as:
	d8 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d8 {
		goto at
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = d9
	if d9 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
at:
	gV = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gW = m.G27
	if gV == gW {
		goto bI
	}
	ee = c + 68
	as = 0
	aL = i
	ef = -2147483646
bJ:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aK
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = as
	eg = Fn5990(m, aL, ee, ef)
	a = m.M
	if as == 0 {
		goto C
	}
	eh = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eh {
		goto C
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ei
	if ei != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
C:
	ej = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ej {
		goto au
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ek
	if ek != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
au:
	el = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < el {
		goto av
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = em
	if em != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
av:
	if eg != 0 {
		a5 = eg
		a6 = c
		a7 = d
		a8 = h
		a9 = b
		ba = e
		bb = f
		goto u
	}
	goto B
bG:
	d4 = 0
	d5 = m.Env.PyObject_Call(m, k, z, d4)
	a = m.M
	if d5 != 0 {
		aK = d5
		goto ar
	}
	O = z
	P = d4
	E = i
	Q = k
	R = aJ
	S = 0
	T = d
	U = h
	V = b
	W = e
	X = f
	goto b
bH:
	bK = 0
	d3 = m.T0[d2].(func(*base.Module, int32, int32, int32) int32)(m, k, z, bK)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if d3 != 0 {
		aK = d3
		goto ar
	}
	gR = m.Env.PyErr_Occurred(m)
	a = m.M
	if gR != 0 {
		O = z
		P = bK
		E = i
		Q = k
		R = aJ
		S = 0
		T = d
		U = h
		V = b
		W = e
		X = f
		goto b
	}
	gS = m.G1
	gT = m.G16
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	m.Env.PyErr_SetString(m, gU, gS+50997)
	a = m.M
	O = z
	P = bK
	E = i
	Q = k
	R = aJ
	S = 0
	T = d
	U = h
	V = b
	W = e
	X = f
	goto b
bI:
	bL = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ea = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < ea {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = ea + 1
bK:
	eb = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < eb {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = eb + 1
bL:
	ec = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ec {
		goto aw
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ed
	if ed != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aw:
	ee = c + 64
	as = bM
	aL = bL
	ef = 3
	goto bJ
}
