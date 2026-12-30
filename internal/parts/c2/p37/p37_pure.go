//go:build !arm64 && !amd64

package p37

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p36"
	"unsafe"
)

func Fn5165(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var eg, mi, b, eh, mj, c6, mk, bq, ei, ej, ml, mm, mn, ek, c7, ab int32
	var mo, mp, cf, c8, el, em, en, eo, br, ep, eq, a6, er, d, es, et int32
	var eu, ev, ew, c9, ac, ex, t, an, cg, mq, mr, z, ey, bs, ms, mt int32
	var u, ez, da, eA, eB, eC, eD, mu, eE, mv, mw, mx, eF, my, mz, eG int32
	var mA, eH, eI, eJ, eK, ao, eL, eM, mB, mC, db, dc, eN, eO, mD, ch int32
	var ci, dd, de, bt, eP, eQ, ad, eR, eS, ap, aq, a7, mE, mF, mG, eT int32
	var v, w, c, x, f, mH, g, eU, eV, eW, e, eX, eY, eZ, mI, df int32
	var mJ, bu, e0, e1, mK, mL, mM, e2, dg, e3, e4, cj, dh, e5, e6, bv int32
	var e7, e8, e9, fa, mN, fb, mO, fc, mP, di, mQ, h, fd, fe, ff, mR int32
	var dj, mS, bw, fg, fh, mT, mU, mV, fi, dk, bx, fj, fk, fl, fm, fn int32
	var fo, mW, dl, mX, by, fp, fq, mY, mZ, m0, fr, Q, m1, fs, m2, ft int32
	var m3, m4, A, bz, fu, fv, fw, m5, m6, bA, bB, fx, fy, dm, dn, fz int32
	var fA, ar, ae, ck, cl, fB, as, fC, fD, fE, fF, fG, fH, m7, fI, m8 int32
	var fJ, m9, na, at, nb, nc, cm, do, fK, fL, fM, fN, fO, a8, fP, fQ int32
	var nd, au, fR, ne, cn, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, bC int32
	var nf, f2, ng, f3, nh, ni, av, f4, nj, f5, f6, f7, f8, f9, nk, dp int32
	var nl, bD, ga, gb, nm, nn, no, gc, dq, bE, gd, ge, gf, gg, np, gh int32
	var nq, dr, nr, bF, gi, gj, ns, nt, nu, gk, R, nv, gl, nw, gm, nx int32
	var ny, B, bG, gn, gp, gq, nz, nA, a9, bH, gr, gs, ds, dt, gt, gu int32
	var af, aw, co, cp, gv, ax, gw, gx, gy, gz, du, nB, gA, nC, gB, nD int32
	var nE, cq, nF, nG, dv, dw, gC, gD, gE, gF, ba, ay, gG, gH, nH, az int32
	var gI, nI, gJ, gK, gL, gM, dx, gN, gO, gP, gQ, gR, gS, bI, nJ, gT int32
	var nK, gU, nL, nM, aA, gV, nN, gW, gX, gY, gZ, nO, dy, nP, bJ, g0 int32
	var g1, nQ, nR, nS, g2, dz, bK, g3, g4, g5, g6, nT, g7, nU, dA, nV int32
	var bL, g8, g9, nW, nX, nY, ha, S, nZ, hb, n0, hc, n1, n2, I, cr int32
	var hd, he, hf, n3, n4, bM, bN, hg, hh, dB, dC, hi, hj, ag, aB, cs int32
	var ct, hk, aC, hl, hm, hn, ho, hp, n5, hq, n6, hr, n7, n8, aD, n9 int32
	var oa, cu, dD, hs, ht, hu, hv, bO, hw, aE, hx, ob, aF, hy, hz, hA int32
	var hB, hC, hD, hE, hF, hG, hH, hI, hJ, cv, hK, hL, hM, oc, hN, od int32
	var hO, oe, of, aG, hP, cw, og, hQ, hR, hS, hT, oh, dE, oi, bP, hU int32
	var hV, oj, ok, ol, hW, dF, bQ, hX, hY, hZ, h0, h1, h2, om, dG, on int32
	var bR, h3, h4, oo, op, oq, h5, T, or, h6, os, h7, ot, ou, C, bS int32
	var h8, h9, ia, ov, ow, bT, bU, ib, ic, dH, dI, id, ie, aH, ah, cx int32
	var cy, ig, aI, ih, ii, ij, ik, il, ox, im, oy, in, oz, oA, aJ, oB int32
	var oC, cz, dJ, io, ip, iq, ir, is, bb, it, iu, oD, aK, iv, oE, cA int32
	var iw, ix, iy, iz, iA, iB, iC, iD, iE, iF, bV, oF, iG, oG, iH, oH int32
	var oI, aL, iI, oJ, iJ, iK, iL, iM, iN, oK, dK, oL, bW, iO, iP, oM int32
	var oN, oO, iQ, dL, bX, iR, iS, iT, iU, oP, iV, oQ, dM, oR, bY, iW int32
	var iX, oS, oT, oU, iY, U, oV, iZ, oW, i0, oX, oY, D, bZ, i1, i2 int32
	var i3, oZ, o0, bc, b0, i4, i5, dN, dO, i6, i7, ai, aM, cB, cC, i8 int32
	var aN, i9, ja, jb, jc, dP, o1, jd, o2, je, o3, o4, cD, o5, o6, dQ int32
	var dR, jf, jg, jh, ji, bd, aO, jj, jk, o7, aP, jl, o8, jm, jn, jo int32
	var jp, dS, jq, jr, js, jt, ju, jv, b1, o9, jw, pa, jx, pb, pc, aQ int32
	var jy, pd, jz, jA, jB, jC, pe, dT, pf, b2, jD, jE, pg, ph, pi, jF int32
	var dU, b3, jG, jH, jI, jJ, b4, pj, pk, aj, pl, jK, pm, jL, pn, po int32
	var J, jM, jN, jO, pp, pq, b5, b6, jP, jQ, dV, dW, jR, jS, aR, b7 int32
	var cE, cF, aS, jT, jU, jV, pr, jW, ps, jX, pt, pu, aT, jY, jZ, j0 int32
	var j1, pv, pw, cG, dX, j2, j3, j4, j5, b8, cH, j6, j7, px, aU, j8 int32
	var j9, ka, kb, kc, kd, ke, kf, kg, kh, cI, ki, kj, kk, py, kl, pz int32
	var km, pA, pB, aV, kn, cJ, pC, ko, kp, kq, kr, dY, pD, ks, pE, pF int32
	var dZ, pG, pH, y, kt, d0, ku, kv, d1, kw, kx, ky, pI, pJ, kz, d2 int32
	var pK, d3, pL, pM, d4, b9, pN, pO, ak, pP, kA, pQ, kB, pR, pS, K int32
	var kC, kD, kE, kF, pT, pU, ca, cb, kG, kH, d5, d6, kI, kJ, cc, aW int32
	var cK, cL, be, kK, kL, kM, pV, pW, cM, d7, kN, kO, kP, kQ, kR, kS int32
	var bf, kT, pX, pY, aX, kU, pZ, p0, kV, kW, kX, kY, kZ, k0, cd, k1 int32
	var k2, k3, k4, p1, k5, p2, k6, p3, p4, aY, k7, k8, k9, la, lb, lc int32
	var p5, ld, le, lf, lg, aZ, a0, l, lh, li, lj, p6, lk, p7, ll, p8 int32
	var p9, cN, d8, E, lm, ln, cO, lo, qa, qb, lp, lq, lr, ls, lt, lu int32
	var lv, d9, ea, eb, ec, lw, lx, al, ly, lz, lA, lB, lC, ed, cP, cQ int32
	var cR, cS, cT, cU, cV, lD, i, j, k, L, N, O, P, lE, n, o int32
	var p, q, r, s, lF, lG, ee, lH, lI, lJ, lK, lL, lM, lN, bg, bh int32
	var bi, bj, bk, bl, bm, bn, bo, lO, lP, lQ, lR, ce, bp, F, V, W int32
	var X, Y, G, am, H, Z, aa, cW, lS, lT, cX, lU, lV, lW, lX, lY int32
	var lZ, l3, l4, l5, ef, cY, cZ, c0, c1, c2, c3, c4, l6, l7, c5, a1 int32
	var a2, a3, a4, a5, l8, l9, ma, mb, mc, md, me, mf, mg, mh int32
	_ = mx
	eg = 0
	mi = m.G0
	b = mi - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eg
	eh = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[0])))
	c6 = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[1])))
	mk = *(*int32)(unsafe.Add(a, uint32(c6)+12))
	bq = m.Env.X_PyDict_GetItem_KnownHash(m, mj, c6, mk)
	a = m.M
	if bq == eg {
		goto bN
	}
	ei = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ei {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = ei + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bq
	ab = bq
bP:
	mo = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	mp = m.G12
	if mo == mp {
		goto bQ
	}
	br = ab
	ep = b + 20
	eq = -2147483648
	a6 = 0
bR:
	er = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a6
	d = Fn5014(m, br, ep, eq)
	a = m.M
	if a6 == er {
		goto m
	}
	es = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < es {
		goto m
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = et
	if et != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
m:
	eu = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < eu {
		goto V
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = ev
	if ev != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
V:
	ew = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ew
	if d != 0 {
		goto bS
	}
	c9 = ew
W:
	ac = 0
	F = c9
	V = ac
	W = ac
	X = ac
	Y = ac
	G = ac
	am = 535
	H = ac
	Z = ac
	aa = ac
f:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cW == 0 {
		goto n
	}
	lS = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < lS {
		goto n
	}
	lT = lS + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = lT
	if lT != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
n:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cX == 0 {
		goto o
	}
	lU = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < lU {
		goto o
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = lV
	if lV != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
o:
	if G == 0 {
		goto p
	}
	lW = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < lW {
		goto p
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = lX
	if lX != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
p:
	if H == 0 {
		goto q
	}
	lY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < lY {
		goto q
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = lZ
	if lZ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
q:
	if F == 0 {
		goto r
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < l3 {
		goto r
	}
	l4 = l3 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = l4
	if l4 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
r:
	l5 = m.G1
	Fn5020(m, l5+16641, am, l5+1555)
	a = m.M
	ef = 0
	if V == ef {
		c5 = ef
		a1 = W
		a2 = X
		a3 = Y
		a4 = Z
		a5 = aa
		goto s
	}
	cY = ef
	cZ = V
	c0 = W
	c1 = X
	c2 = Y
	c3 = Z
	c4 = aa
bT:
	l6 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < l6 {
		c5 = cY
		a1 = c0
		a2 = c1
		a3 = c2
		a4 = c3
		a5 = c4
		goto s
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = l7
	if l7 != 0 {
		c5 = cY
		a1 = c0
		a2 = c1
		a3 = c2
		a4 = c3
		a5 = c4
		goto s
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
	c5 = cY
	a1 = c0
	a2 = c1
	a3 = c2
	a4 = c3
	a5 = c4
s:
	if a3 == 0 {
		goto t
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < l8 {
		goto t
	}
	l9 = l8 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = l9
	if l9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
t:
	if a1 == 0 {
		goto u
	}
	ma = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ma {
		goto u
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = mb
	if mb != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
u:
	if a2 == 0 {
		goto v
	}
	mc = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < mc {
		goto v
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = md
	if md != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
v:
	if a5 == 0 {
		goto w
	}
	me = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < me {
		goto w
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = mf
	if mf != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
w:
	if a4 == 0 {
		goto x
	}
	mg = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < mg {
		goto x
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = mh
	if mh != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
x:
	m.G0 = b + 64
	return c5
bS:
	ex = 0
	t = m.Env.PyList_New(m, ex)
	a = m.M
	if t != 0 {
		goto bU
	}
	an = 0
	F = ex
	V = d
	W = an
	X = an
	Y = an
	G = an
	am = 536
	H = an
	Z = an
	aa = an
	goto f
bN:
	ej = m.Env.PyErr_Occurred(m)
	a = m.M
	if ej == 0 {
		goto X
	}
	ml = m.G22
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	mn = m.Env.PyErr_GivenExceptionMatches(m, ej, mm)
	a = m.M
	if mn != 0 {
		goto bV
	}
	ek = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ek
	c9 = ek
	goto W
X:
	c7 = Fn5023(m, c6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c7
	if c7 != 0 {
		ab = c7
		goto bP
	}
	c9 = 0
	goto W
bV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto X
bQ:
	cf = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	el = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < el {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = el + 1
bW:
	em = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < em {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = em + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cf
	en = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < en {
		goto Y
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eo
	if eo != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
Y:
	br = cf
	ep = b + 16
	eq = 1
	a6 = c8
	goto bR
bU:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cg
	mq = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[2])))
	z = Fn5014(m, mr, b+20, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	if z == cg {
		ce = cg
		goto i
	}
	ey = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ey {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ey + 1
bY:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bs
	ms = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	u = m.Env.PyObject_VectorcallMethod(m, mt, b+16, int32(-2147483647), bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	ez = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ez {
		goto y
	}
	da = ez + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = da
	if da != 0 {
		eB = da
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	eA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eA {
		goto y
	}
	eB = eA
bZ:
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eC
	if eC != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
y:
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eD
	if u == eD {
		ce = bs
		goto i
	}
	mu = m.G5
	if u != mu {
		goto b0
	}
	eE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = eE + 20102
	mv = m.G4
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	mx = m.Env.PyErr_Format(m, mw, eE+125025, b)
	a = m.M
	ce = bs
i:
	bp = 0
	F = ce
	V = d
	W = bp
	X = bp
	Y = t
	G = bp
	am = 543
	H = bp
	Z = bp
	aa = bp
	goto f
b0:
	eF = *(*int32)(unsafe.Add(a, uint32(u)+4))
	my = m.G16
	mz = m.G1
	if eF == my {
		goto b1
	}
	eG = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[4])))
	mA = m.G35
	if eF != mA {
		goto b2
	}
b1:
	eH = m.Env.PyDict_Size(m, u)
	a = m.M
	eI = *(*int32)(unsafe.Add(a, uint32(u)))
	if eI <= 1073741823 {
		goto b3
	}
	dd = eH
	de = 1
	bt = u
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bt
	if bt == 0 {
		ce = bs
		goto i
	}
	eP = dd
	eQ = de
	ad = bt
b4:
	eR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eR {
		goto aa
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eS
	if eS != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aa:
	ap = b + 20
	aq = b + 16 | 4
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a7
	mE = m.G5
	mF = m.G17
	mG = m.G18
	eT = base.B2i32(l2 == mG)
	v = a7
	w = a7
	c = a7
	x = a7
h:
	f = 0
	mH = Fn5154(m, ad, eP, b+56, b+52, b+60, eQ)
	a = m.M
	switch mH + 1 {
	case 0:
		bg = f
		bh = v
		bi = w
		bj = f
		bk = 543
		bl = f
		bm = c
		bn = x
		bo = f
		goto ab
	case 1:
		goto b5
	default:
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if v == 0 {
		goto z
	}
	eU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eU {
		goto z
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eV
	if eV != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
z:
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eW
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == eW {
		goto A
	}
	eX = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eX {
		goto A
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eY
	if eY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
A:
	eZ = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[0])))
	df = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[5])))
	mJ = *(*int32)(unsafe.Add(a, uint32(df)+12))
	bu = m.Env.X_PyDict_GetItem_KnownHash(m, mI, df, mJ)
	a = m.M
	if bu == 0 {
		goto b6
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < e0 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = e0 + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bu
	bv = bu
b8:
	e7 = m.Env.PyObject_IsInstance(m, e, bv)
	a = m.M
	if e7 == -1 {
		di = f
		goto B
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < e8 {
		goto ac
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = e9
	if e9 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
ac:
	fa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fa
	if e7 == fa {
		v = g
		w = e
		goto h
	}
	mN = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[6])))
	mO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(mO)+72))
	if fc == 0 {
		goto b9
	}
	mP = m.T0[fc].(func(*base.Module, int32, int32) int32)(m, e, fb)
	a = m.M
	h = mP
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	if h != 0 {
		goto cb
	}
	lF = f
	lG = 545
cc:
	ee = 0
	lH = lF
	lI = ee
	lJ = lG
	lK = ee
	lL = c
	lM = x
	lN = ee
cd:
	bg = lH
	bh = g
	bi = e
	bj = lI
	bk = lJ
	bl = lK
	bm = lL
	bn = lM
	bo = lN
ab:
	lO = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < lO {
		goto ad
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = lP
	if lP != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ad:
	if bo == 0 {
		F = bg
		V = d
		W = bh
		X = bi
		Y = t
		G = bj
		am = bk
		H = bl
		Z = bm
		aa = bn
		goto f
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < lQ {
		F = bg
		V = d
		W = bh
		X = bi
		Y = t
		G = bj
		am = bk
		H = bl
		Z = bm
		aa = bn
		goto f
	}
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = lR
	if lR != 0 {
		F = bg
		V = d
		W = bh
		X = bi
		Y = t
		G = bj
		am = bk
		H = bl
		Z = bm
		aa = bn
		goto f
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	F = bg
	V = d
	W = bh
	X = bi
	Y = t
	G = bj
	am = bk
	H = bl
	Z = bm
	aa = bn
	goto f
ae:
	eP = 0
	eQ = eK
	ad = ao
	goto b4
b2:
	if eG == 0 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	eK = 0
	ao = m.Env.PyObject_VectorcallMethod(m, eG, b+16, int32(-2147483647), eK)
	a = m.M
	if ao != 0 {
		goto cf
	}
	eL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eL
	ce = eL
	goto i
b3:
	eJ = 1
	*(*int32)(unsafe.Add(a, uint32(u))) = eI + eJ
	dd = eH
	de = eJ
	bt = u
	goto Z
j:
	dd = ch
	de = 0
	bt = ci
	goto Z
ce:
	mD = m.Env.PyObject_GetIter(m, u)
	a = m.M
	ch = 0
	ci = mD
	goto j
cf:
	eM = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	mB = m.G13
	if eM == mB {
		goto ae
	}
	mC = m.G14
	if eM == mC {
		goto ae
	}
	db = m.Env.PyObject_GetIter(m, ao)
	a = m.M
	dc = 0
	eN = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eN {
		ch = dc
		ci = db
		goto j
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = eO
	if eO != 0 {
		ch = dc
		ci = db
		goto j
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	ch = dc
	ci = db
	goto j
b:
	lH = n
	lI = o
	lJ = p
	lK = q
	lL = r
	lM = h
	lN = s
	goto cd
d:
	lE = 0
	n = L
	o = lE
	p = N
	q = O
	r = P
	s = lE
	goto b
a:
	L = i
	N = j
	O = 0
	P = k
	goto d
af:
	i = f
	j = 547
	k = c
	goto a
k:
	lD = 0
	n = cT
	o = lD
	p = cU
	q = lD
	r = c
	s = cV
	goto b
l:
	n = cP
	o = cQ
	p = cR
	q = 0
	r = c
	s = cS
	goto b
ag:
	ed = 0
	cP = ed
	cQ = ed
	cR = lC
	cS = ed
	goto l
ah:
	lB = 0
	n = lB
	o = ly
	p = lz
	q = lA
	r = c
	s = lB
	goto b
ai:
	i = f
	j = 551
	k = c
	goto a
e:
	i = 0
	j = al
	k = c
	goto a
aj:
	i = f
	j = 555
	k = c
	goto a
ak:
	L = 0
	N = lw
	O = lx
	P = c
	goto d
al:
	i = f
	j = 559
	k = c
	goto a
am:
	i = f
	j = 563
	k = c
	goto a
cg:
	n = d9
	o = ea
	p = eb
	q = ec
	r = y
	s = 0
	goto b
b9:
	mQ = m.Env.PyObject_GetAttr(m, e, fb)
	a = m.M
	h = mQ
	goto ca
B:
	lF = di
	lG = 544
	goto cc
b5:
	e3 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < e3 {
		goto an
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = e4
	if e4 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
an:
	cj = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if cj != 0 {
		goto ch
	}
	dh = 0
	F = dh
	V = d
	W = v
	X = w
	Y = t
	G = dh
	am = 580
	H = dh
	Z = c
	aa = x
	goto f
b6:
	e1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e1 == 0 {
		goto ao
	}
	mK = m.G22
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	mM = m.Env.PyErr_GivenExceptionMatches(m, e1, mL)
	a = m.M
	if mM != 0 {
		goto ci
	}
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e2
	di = e2
	goto B
ao:
	dg = Fn5023(m, df)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dg
	if dg != 0 {
		bv = dg
		goto b8
	}
	di = f
	goto B
ci:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ao
ch:
	e5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e5 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = e5 + 1
cj:
	*(*int32)(unsafe.Add(a, uint32(cj)+16)) = d
	e6 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < e6 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = e6 + 1
ck:
	*(*int32)(unsafe.Add(a, uint32(cj)+20)) = t
	cY = cj
	cZ = d
	c0 = v
	c1 = w
	c2 = t
	c3 = c
	c4 = x
	goto bT
cb:
	if x == 0 {
		goto C
	}
	fd = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fd {
		goto C
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fe
	if fe != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
C:
	ff = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[0])))
	dj = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[7])))
	mS = *(*int32)(unsafe.Add(a, uint32(dj)+12))
	bw = m.Env.X_PyDict_GetItem_KnownHash(m, mR, dj, mS)
	a = m.M
	if bw == 0 {
		goto cl
	}
	fg = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fg {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = fg + 1
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bw
	bx = bw
cn:
	fj = m.Env.PyObject_IsInstance(m, h, bx)
	a = m.M
	if fj == -1 {
		goto ap
	}
	fk = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < fk {
		goto aq
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = fl
	if fl != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
aq:
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fm
	if fj == fm {
		goto co
	}
	fn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fn
	fo = m.G1
	mW = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[0])))
	dl = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[8])))
	mX = *(*int32)(unsafe.Add(a, uint32(dl)+12))
	by = m.Env.X_PyDict_GetItem_KnownHash(m, mW, dl, mX)
	a = m.M
	if by == fn {
		goto cp
	}
	fp = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < fp {
		Q = by
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = fp + 1
	Q = by
ar:
	m1 = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[9])))
	m2 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(m2)+72))
	if ft == 0 {
		goto cq
	}
	m3 = m.T0[ft].(func(*base.Module, int32, int32) int32)(m, Q, fs)
	a = m.M
	A = m3
cr:
	bz = 547
	if A == 0 {
		cT = f
		cU = bz
		cV = Q
		goto k
	}
	fu = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fu {
		goto as
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fv
	if fv != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
as:
	fw = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < fw {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = fw + 1
cs:
	m5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m6 = m.G12
	if m5 == m6 {
		goto ct
	}
	ar = l1
	ae = 0
	ck = -2147483648
	cl = ap
D:
	fB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fB
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ae
	as = Fn5014(m, ar, cl, ck)
	a = m.M
	if ae == fB {
		goto E
	}
	fC = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fC {
		goto E
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fD
	if fD != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
E:
	fE = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fE {
		goto at
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fF
	if fF != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
at:
	fG = 0
	if as != 0 {
		goto cu
	}
	fH = 0
	n = fH
	o = A
	p = 548
	q = fG
	r = c
	s = fH
	goto b
F:
	goto cg
au:
	lu = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < lu {
		v = g
		w = e
		c = l
		x = h
		goto h
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = lv
	if lv != 0 {
		v = g
		w = e
		c = l
		x = h
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	v = g
	w = e
	c = l
	x = h
	goto h
av:
	lt = 0
	n = lp
	o = lq
	p = lr
	q = lt
	r = ls
	s = lt
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	if eT|(base.B2i32(l2 == mF)|base.B2i32(l2 == mE)) != 0 {
		lj = eT
		goto aw
	}
	lh = 0
	li = m.Env.PyObject_IsTrue(m, l2)
	a = m.M
	if lh <= li {
		lj = li
		goto aw
	}
	L = 0
	N = 577
	O = lh
	P = l
	goto d
g:
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	l = a0
	goto c
co:
	f9 = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[0])))
	dp = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[10])))
	nl = *(*int32)(unsafe.Add(a, uint32(dp)+12))
	bD = m.Env.X_PyDict_GetItem_KnownHash(m, nk, dp, nl)
	a = m.M
	if bD == 0 {
		goto cv
	}
	ga = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ga {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = ga + 1
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bD
	bE = bD
cx:
	gd = m.Env.PyObject_IsInstance(m, h, bE)
	a = m.M
	if gd == -1 {
		goto ax
	}
	ge = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < ge {
		goto ay
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = gf
	if gf != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
ay:
	gg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gg
	np = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[0])))
	if gd == gg {
		goto cy
	}
	nq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[8])))
	nr = *(*int32)(unsafe.Add(a, uint32(dr)+12))
	bF = m.Env.X_PyDict_GetItem_KnownHash(m, gh, dr, nr)
	a = m.M
	if bF == 0 {
		goto cz
	}
	gi = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < gi {
		R = bF
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = gi + 1
	R = bF
az:
	nv = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[9])))
	nw = *(*int32)(unsafe.Add(a, uint32(R)+4))
	gm = *(*int32)(unsafe.Add(a, uint32(nw)+72))
	if gm == 0 {
		goto cA
	}
	nx = m.T0[gm].(func(*base.Module, int32, int32) int32)(m, R, gl)
	a = m.M
	B = nx
cB:
	bG = 551
	if B == 0 {
		L = f
		N = bG
		O = R
		P = c
		goto d
	}
	gn = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gn {
		goto aA
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gp
	if gp != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aA:
	gq = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < gq {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = gq + 1
cC:
	nz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	nA = m.G12
	if nz == nA {
		goto cD
	}
	af = 0
	aw = l1
	co = -2147483648
	cp = ap
G:
	gv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gv
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = af
	ax = Fn5014(m, aw, cp, co)
	a = m.M
	if af == gv {
		goto H
	}
	gw = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gw {
		goto H
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gx
	if gx != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
H:
	gy = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < gy {
		goto aB
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = gz
	if gz != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aB:
	du = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = du
	if ax != 0 {
		goto cE
	}
	lp = B
	lq = du
	lr = 552
	ls = c
	goto av
cp:
	fq = m.Env.PyErr_Occurred(m)
	a = m.M
	if fq == 0 {
		goto cF
	}
	mY = m.G22
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	m0 = m.Env.PyErr_GivenExceptionMatches(m, fq, mZ)
	a = m.M
	if m0 == 0 {
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cF:
	fr = Fn5023(m, dl)
	a = m.M
	if fr == 0 {
		goto af
	}
	Q = fr
	goto ar
ap:
	i = f
	j = 546
	k = c
	goto a
cl:
	fh = m.Env.PyErr_Occurred(m)
	a = m.M
	if fh == 0 {
		goto aC
	}
	mT = m.G22
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	mV = m.Env.PyErr_GivenExceptionMatches(m, fh, mU)
	a = m.M
	if mV != 0 {
		goto cG
	}
	fi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fi
	i = fi
	j = 546
	k = c
	goto a
aC:
	dk = Fn5023(m, dj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dk
	if dk == 0 {
		goto ap
	}
	bx = dk
	goto cn
cG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aC
cq:
	m4 = m.Env.PyObject_GetAttr(m, Q, fs)
	a = m.M
	A = m4
	goto cr
ct:
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	fx = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < fx {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = fx + 1
cH:
	fy = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < fy {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = fy + 1
cI:
	dm = 1
	dn = b + 16
	fz = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < fz {
		ar = bA
		ae = bB
		ck = dm
		cl = dn
		goto D
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = fA
	if fA != 0 {
		ar = bA
		ae = bB
		ck = dm
		cl = dn
		goto D
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
	ar = bA
	ae = bB
	ck = dm
	cl = dn
	goto D
cu:
	m7 = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[11])))
	m8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(m8)+72))
	if fJ == 0 {
		goto cJ
	}
	m9 = m.T0[fJ].(func(*base.Module, int32, int32) int32)(m, e, fI)
	a = m.M
	at = m9
cK:
	if at != 0 {
		goto cL
	}
	n = 0
	o = A
	p = 548
	q = fG
	r = c
	s = as
	goto b
cJ:
	na = m.Env.PyObject_GetAttr(m, e, fI)
	a = m.M
	at = na
	goto cK
cL:
	nb = *(*int32)(unsafe.Add(a, uint32(A)+4))
	nc = m.G12
	if nb == nc {
		goto cM
	}
	fO = 0
	a8 = A
	fP = -2147483647
	fQ = aq
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fO
	nd = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[12])))
	if au != 0 {
		goto cO
	}
	cP = at
	cQ = a8
	cR = bz
	cS = as
	goto l
cM:
	cm = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cm
	do = *(*int32)(unsafe.Add(a, uint32(A)+8))
	fK = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < fK {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = fK + 1
cP:
	fL = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < fL {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = fL + 1
cQ:
	fM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fM {
		goto aD
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fN
	if fN != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aD:
	fO = cm
	a8 = do
	fP = 2
	fQ = b + 16
	goto cN
cO:
	fR = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fR {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = fR + 1
cR:
	ne = m.Env.PyObject_Vectorcall(m, a8, fQ, fP, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ne
	cn = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cn == 0 {
		goto I
	}
	fS = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < fS {
		goto I
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = fT
	if fT != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	fU = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fU {
		goto aE
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fV
	if fV != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aE:
	fW = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fW {
		goto aF
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fX
	if fX != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aF:
	fY = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fY {
		goto aG
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fZ
	if fZ != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aG:
	f0 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < f0 {
		goto aH
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = f1
	if f1 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
aH:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bC == 0 {
		lC = bz
		goto ag
	}
	nf = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[13])))
	ng = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f3 = *(*int32)(unsafe.Add(a, uint32(ng)+72))
	if f3 == 0 {
		goto cS
	}
	nh = m.T0[f3].(func(*base.Module, int32, int32) int32)(m, d, f2)
	a = m.M
	av = nh
cT:
	if av == 0 {
		al = bz
		goto e
	}
	f4 = 0
	nj = m.Env.PyObject_SetItem(m, av, g, bC)
	a = m.M
	if nj < f4 {
		ly = av
		lz = bz
		lA = f4
		goto ah
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < f5 {
		goto aI
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = f6
	if f6 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aI:
	f7 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < f7 {
		l = c
		goto c
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = f8
	if f8 == 0 {
		aZ = bC
		a0 = c
		goto g
	}
	l = c
	goto c
cS:
	ni = m.Env.PyObject_GetAttr(m, d, f2)
	a = m.M
	av = ni
	goto cT
cy:
	nO = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[14])))
	nP = *(*int32)(unsafe.Add(a, uint32(dy)+12))
	bJ = m.Env.X_PyDict_GetItem_KnownHash(m, gh, dy, nP)
	a = m.M
	if bJ == 0 {
		goto cU
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < g0 {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = g0 + 1
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bJ
	bK = bJ
cW:
	g3 = m.Env.PyObject_IsInstance(m, h, bK)
	a = m.M
	if g3 == -1 {
		goto aJ
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < g4 {
		goto aK
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = g5
	if g5 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
aK:
	g6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g6
	nT = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[0])))
	if g3 == g6 {
		goto cX
	}
	nU = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[8])))
	nV = *(*int32)(unsafe.Add(a, uint32(dA)+12))
	bL = m.Env.X_PyDict_GetItem_KnownHash(m, g7, dA, nV)
	a = m.M
	if bL == 0 {
		goto cY
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < g8 {
		S = bL
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = g8 + 1
	S = bL
aL:
	nZ = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[9])))
	n0 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	hc = *(*int32)(unsafe.Add(a, uint32(n0)+72))
	if hc == 0 {
		goto cZ
	}
	n1 = m.T0[hc].(func(*base.Module, int32, int32) int32)(m, S, hb)
	a = m.M
	I = n1
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I
	cr = 555
	if I == 0 {
		cT = f
		cU = cr
		cV = S
		goto k
	}
	hd = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hd {
		goto aM
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = he
	if he != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aM:
	hf = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < hf {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = hf + 1
c1:
	n3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n4 = m.G12
	if n3 == n4 {
		goto c2
	}
	ag = 0
	aB = l1
	cs = -2147483648
	ct = ap
J:
	hk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hk
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ag
	aC = Fn5014(m, aB, ct, cs)
	a = m.M
	if ag == hk {
		goto K
	}
	hl = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hl {
		goto K
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = hm
	if hm != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
K:
	hn = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < hn {
		goto aN
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ho
	if ho != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aN:
	hp = 0
	if aC != 0 {
		goto c3
	}
	L = 0
	N = 556
	O = hp
	P = c
	goto d
cz:
	gj = m.Env.PyErr_Occurred(m)
	a = m.M
	if gj == 0 {
		goto c4
	}
	ns = m.G22
	nt = *(*int32)(unsafe.Add(a, uint32(ns)))
	nu = m.Env.PyErr_GivenExceptionMatches(m, gj, nt)
	a = m.M
	if nu == 0 {
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c4:
	gk = Fn5023(m, dr)
	a = m.M
	if gk == 0 {
		goto ai
	}
	R = gk
	goto az
ax:
	i = f
	j = 550
	k = c
	goto a
cv:
	gb = m.Env.PyErr_Occurred(m)
	a = m.M
	if gb == 0 {
		goto aO
	}
	nm = m.G22
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	no = m.Env.PyErr_GivenExceptionMatches(m, gb, nn)
	a = m.M
	if no != 0 {
		goto c5
	}
	gc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gc
	i = gc
	j = 550
	k = c
	goto a
aO:
	dq = Fn5023(m, dp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dq
	if dq == 0 {
		goto ax
	}
	bE = dq
	goto cx
c5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aO
cA:
	ny = m.Env.PyObject_GetAttr(m, R, gl)
	a = m.M
	B = ny
	goto cB
cD:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	gr = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gr {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = gr + 1
c6:
	gs = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gs {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = gs + 1
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a9
	ds = 1
	dt = b + 16
	gt = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < gt {
		af = bH
		aw = a9
		co = ds
		cp = dt
		goto G
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = gu
	if gu != 0 {
		af = bH
		aw = a9
		co = ds
		cp = dt
		goto G
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
	af = bH
	aw = a9
	co = ds
	cp = dt
	goto G
cE:
	nB = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[11])))
	nC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gB = *(*int32)(unsafe.Add(a, uint32(nC)+72))
	if gB == 0 {
		goto c8
	}
	nD = m.T0[gB].(func(*base.Module, int32, int32) int32)(m, e, gA)
	a = m.M
	cq = nD
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cq
	if cq != 0 {
		goto da
	}
	n = B
	o = du
	p = 552
	q = ax
	r = c
	s = 0
	goto b
c8:
	nE = m.Env.PyObject_GetAttr(m, e, gA)
	a = m.M
	cq = nE
	goto c9
da:
	nF = *(*int32)(unsafe.Add(a, uint32(B)+4))
	nG = m.G12
	if nF == nG {
		goto db
	}
	ba = B
	ay = 0
	gG = -2147483647
	gH = aq
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cq
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ay
	nH = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[12])))
	if az != 0 {
		goto dd
	}
	n = ba
	o = ay
	p = bG
	q = ax
	r = c
	s = 0
	goto b
db:
	dv = *(*int32)(unsafe.Add(a, uint32(B)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(B)+12))
	gC = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < gC {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = gC + 1
de:
	gD = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < gD {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = gD + 1
df:
	gE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gE {
		goto aP
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gF
	if gF != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aP:
	ba = dv
	ay = dw
	gG = 2
	gH = b + 16
	goto dc
dd:
	gI = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gI {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = gI + 1
dg:
	nI = m.Env.PyObject_Vectorcall(m, ba, gH, gG, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = nI
	if ay == 0 {
		goto L
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gJ {
		goto L
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gK
	if gK != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
L:
	gL = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gL {
		goto aQ
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gM
	if gM != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aQ:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+52))
	gN = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < gN {
		goto aR
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = gO
	if gO != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	gP = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gP {
		goto aS
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = gQ
	if gQ != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aS:
	gR = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gR {
		goto aT
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = gS
	if gS != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aT:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bI == 0 {
		al = bG
		goto e
	}
	nJ = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[15])))
	nK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(nK)+72))
	if gU == 0 {
		goto dh
	}
	nL = m.T0[gU].(func(*base.Module, int32, int32) int32)(m, d, gT)
	a = m.M
	aA = nL
di:
	if aA == 0 {
		al = bG
		goto e
	}
	gV = 0
	nN = m.Env.PyObject_SetItem(m, aA, g, bI)
	a = m.M
	if gV <= nN {
		goto dj
	}
	L = aA
	N = bG
	O = gV
	P = c
	goto d
dh:
	nM = m.Env.PyObject_GetAttr(m, d, gT)
	a = m.M
	aA = nM
	goto di
dj:
	gW = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gW {
		goto aU
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = gX
	if gX != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aU:
	gY = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < gY {
		l = c
		goto c
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = gZ
	if gZ == 0 {
		aZ = bI
		a0 = c
		goto g
	}
	l = c
	goto c
dk:
	dY = m.G1
	pD = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = pD
	ks = 571
	pE = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[17])))
	pF = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[18])))
	dZ = Fn5009(m, pE, b+16, 1, pF, 2)
	a = m.M
	if dZ == 0 {
		i = f
		j = ks
		k = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dZ
	pG = m.G1
	pH = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[16])))
	y = Fn5010(m, dZ, pH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	if y == 0 {
		i = f
		j = ks
		k = c
		goto a
	}
	kt = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < kt {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = kt + 1
dl:
	Fn4998(m, c)
	a = m.M
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ku = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < ku {
		goto aV
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = kv
	if kv != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	kw = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < kw {
		goto aW
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = kx
	if kx != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
aW:
	ky = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ky
	pI = m.G1
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[19])))
	if pJ == ky {
		goto dm
	}
	kz = 573
	d2 = 0
	pK = m.Env.PyObject_IsInstance(m, h, y)
	a = m.M
	switch pK + 1 {
	case 0:
		bg = f
		bh = g
		bi = e
		bj = d2
		bk = kz
		bl = d2
		bm = y
		bn = h
		bo = d2
		goto ab
	case 1:
		goto dn
	default:
	}
dm:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d4
	b9 = 574
	pN = m.G1
	pO = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[8])))
	ak = Fn5011(m, pO)
	a = m.M
	if ak != 0 {
		goto do
	}
	k9 = 0
	la = b9
	lb = d4
dp:
	d9 = k9
	ea = 0
	eb = la
	ec = lb
	goto F
dq:
	pv = *(*int32)(unsafe.Add(a, uint32(J)+4))
	pw = m.G12
	if pv == pw {
		goto dr
	}
	b8 = J
	cH = 0
	j6 = -2147483647
	j7 = aq
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cH
	px = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(px)+uint32(_consts[12])))
	if aU == 0 {
		ki = aT
		kj = aS
		kk = cH
		goto dt
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < j8 {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = j8 + 1
du:
	j9 = m.Env.PyObject_Vectorcall(m, b8, j7, j6, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j9
	Fn4998(m, cH)
	a = m.M
	ka = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ka {
		goto aX
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = kb
	if kb != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aX:
	kc = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < kc {
		goto aY
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = kd
	if kd != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aY:
	ke = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ke {
		goto aZ
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = kf
	if kf != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aZ:
	kg = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < kg {
		goto a0
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = kh
	if kh != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
a0:
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cI
	if j9 != 0 {
		goto dv
	}
	ki = cI
	kj = cI
	kk = cI
dt:
	n = kk
	o = ki
	p = b4
	q = kj
	r = c
	s = 0
	goto b
a1:
	j1 = 0
	n = j1
	o = j1
	p = jY
	q = jZ
	r = c
	s = j0
	goto b
cX:
	oh = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[20])))
	oi = *(*int32)(unsafe.Add(a, uint32(dE)+12))
	bP = m.Env.X_PyDict_GetItem_KnownHash(m, g7, dE, oi)
	a = m.M
	if bP == 0 {
		goto dw
	}
	hU = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hU {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = hU + 1
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bP
	bQ = bP
dy:
	hX = m.Env.PyObject_IsInstance(m, h, bQ)
	a = m.M
	if hX == -1 {
		goto a2
	}
	hY = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < hY {
		goto a3
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = hZ
	if hZ != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
a3:
	h0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h0
	if hX == h0 {
		goto dz
	}
	h1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h1
	h2 = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[0])))
	dG = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[8])))
	on = *(*int32)(unsafe.Add(a, uint32(dG)+12))
	bR = m.Env.X_PyDict_GetItem_KnownHash(m, om, dG, on)
	a = m.M
	if bR == h1 {
		goto dA
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < h3 {
		T = bR
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = h3 + 1
	T = bR
a4:
	or = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[9])))
	os = *(*int32)(unsafe.Add(a, uint32(T)+4))
	h7 = *(*int32)(unsafe.Add(a, uint32(os)+72))
	if h7 == 0 {
		goto dB
	}
	ot = m.T0[h7].(func(*base.Module, int32, int32) int32)(m, T, h6)
	a = m.M
	C = ot
dC:
	bS = 559
	if C == 0 {
		L = f
		N = bS
		O = T
		P = c
		goto d
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < h8 {
		goto a5
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = h9
	if h9 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
a5:
	ia = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ia {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ia + 1
dD:
	ov = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ow = m.G12
	if ov == ow {
		goto dE
	}
	aH = l1
	ah = 0
	cx = -2147483648
	cy = ap
M:
	ig = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ig
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ah
	aI = Fn5014(m, aH, cy, cx)
	a = m.M
	if ah == ig {
		goto N
	}
	ih = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ih {
		goto N
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ii
	if ii != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
N:
	ij = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ij {
		goto a6
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ik
	if ik != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
a6:
	il = 0
	if aI != 0 {
		goto dF
	}
	cP = 0
	cQ = C
	cR = 560
	cS = il
	goto l
cY:
	g9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g9 == 0 {
		goto dG
	}
	nW = m.G22
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	nY = m.Env.PyErr_GivenExceptionMatches(m, g9, nX)
	a = m.M
	if nY == 0 {
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dG:
	ha = Fn5023(m, dA)
	a = m.M
	if ha == 0 {
		goto aj
	}
	S = ha
	goto aL
aJ:
	i = f
	j = 554
	k = c
	goto a
cU:
	g1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g1 == 0 {
		goto a7
	}
	nQ = m.G22
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	nS = m.Env.PyErr_GivenExceptionMatches(m, g1, nR)
	a = m.M
	if nS != 0 {
		goto dH
	}
	g2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g2
	i = g2
	j = 554
	k = c
	goto a
a7:
	dz = Fn5023(m, dy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dz
	if dz == 0 {
		goto aJ
	}
	bK = dz
	goto cW
dH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a7
cZ:
	n2 = m.Env.PyObject_GetAttr(m, S, hb)
	a = m.M
	I = n2
	goto c0
c2:
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	hg = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < hg {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = hg + 1
dI:
	hh = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hh {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = hh + 1
dJ:
	dB = 1
	dC = b + 16
	hi = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < hi {
		ag = bN
		aB = bM
		cs = dB
		ct = dC
		goto J
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = hj
	if hj != 0 {
		ag = bN
		aB = bM
		cs = dB
		ct = dC
		goto J
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
	ag = bN
	aB = bM
	cs = dB
	ct = dC
	goto J
c3:
	n5 = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[11])))
	n6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hr = *(*int32)(unsafe.Add(a, uint32(n6)+72))
	if hr == 0 {
		goto dK
	}
	n7 = m.T0[hr].(func(*base.Module, int32, int32) int32)(m, e, hq)
	a = m.M
	aD = n7
dL:
	if aD != 0 {
		goto dM
	}
	jY = 556
	jZ = hp
	j0 = aC
	goto a1
dK:
	n8 = m.Env.PyObject_GetAttr(m, e, hq)
	a = m.M
	aD = n8
	goto dL
dM:
	n9 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	oa = m.G12
	if n9 == oa {
		goto dN
	}
	bO = I
	hw = -2147483647
	aE = 0
	hx = aq
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aE
	ob = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[12])))
	if aF == 0 {
		hK = aD
		hL = aE
		hM = aC
		goto dP
	}
	hy = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < hy {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = hy + 1
dQ:
	hz = m.Env.PyObject_Vectorcall(m, bO, hx, hw, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hz
	if aE == 0 {
		goto O
	}
	hA = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < hA {
		goto O
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = hB
	if hB != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
O:
	hC = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < hC {
		goto a8
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = hD
	if hD != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
a8:
	hE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < hE {
		goto a9
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = hF
	if hF != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
a9:
	hG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < hG {
		goto ba
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = hH
	if hH != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
ba:
	hI = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hI {
		goto bb
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = hJ
	if hJ != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
bb:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cv
	if hz != 0 {
		goto dR
	}
	hK = cv
	hL = cv
	hM = cv
dP:
	n = hL
	o = hK
	p = cr
	q = 0
	r = c
	s = hM
	goto b
dN:
	cu = *(*int32)(unsafe.Add(a, uint32(I)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(I)+12))
	hs = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < hs {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = hs + 1
dS:
	ht = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < ht {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = ht + 1
dT:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cu
	hu = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hu {
		goto bc
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = hv
	if hv != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bc:
	bO = cu
	hw = 2
	aE = dD
	hx = b + 16
	goto dO
dR:
	oc = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[21])))
	od = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hO = *(*int32)(unsafe.Add(a, uint32(od)+72))
	if hO == 0 {
		goto dU
	}
	oe = m.T0[hO].(func(*base.Module, int32, int32) int32)(m, d, hN)
	a = m.M
	aG = oe
dV:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aG
	if aG == 0 {
		al = cr
		goto e
	}
	hP = 0
	cw = *(*int32)(unsafe.Add(a, uint32(b)+60))
	og = m.Env.PyObject_SetItem(m, aG, g, cw)
	a = m.M
	if og < hP {
		lw = cr
		lx = hP
		goto ak
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < hQ {
		goto bd
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = hR
	if hR != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	hS = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < hS {
		l = c
		goto c
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = hT
	if hT == 0 {
		aZ = cw
		a0 = c
		goto g
	}
	l = c
	goto c
dU:
	of = m.Env.PyObject_GetAttr(m, d, hN)
	a = m.M
	aG = of
	goto dV
dz:
	iN = m.G1
	oK = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[0])))
	dK = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[22])))
	oL = *(*int32)(unsafe.Add(a, uint32(dK)+12))
	bW = m.Env.X_PyDict_GetItem_KnownHash(m, oK, dK, oL)
	a = m.M
	if bW == 0 {
		goto dW
	}
	iO = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < iO {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = iO + 1
dX:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bW
	bX = bW
dY:
	iR = m.Env.PyObject_IsInstance(m, h, bX)
	a = m.M
	if iR == -1 {
		goto be
	}
	iS = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < iS {
		goto bf
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = iT
	if iT != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
bf:
	iU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = iU
	oP = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[0])))
	if iR == iU {
		goto dZ
	}
	oQ = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[8])))
	oR = *(*int32)(unsafe.Add(a, uint32(dM)+12))
	bY = m.Env.X_PyDict_GetItem_KnownHash(m, iV, dM, oR)
	a = m.M
	if bY == 0 {
		goto d0
	}
	iW = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < iW {
		U = bY
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = iW + 1
	U = bY
bg:
	oV = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[9])))
	oW = *(*int32)(unsafe.Add(a, uint32(U)+4))
	i0 = *(*int32)(unsafe.Add(a, uint32(oW)+72))
	if i0 == 0 {
		goto d1
	}
	oX = m.T0[i0].(func(*base.Module, int32, int32) int32)(m, U, iZ)
	a = m.M
	D = oX
d2:
	bZ = 563
	if D == 0 {
		cT = f
		cU = bZ
		cV = U
		goto k
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < i1 {
		goto bh
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = i2
	if i2 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bh:
	i3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < i3 {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = i3 + 1
d3:
	oZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o0 = m.G12
	if oZ == o0 {
		goto d4
	}
	ai = 0
	aM = l1
	cB = -2147483648
	cC = ap
P:
	i8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i8
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ai
	aN = Fn5014(m, aM, cC, cB)
	a = m.M
	if ai == i8 {
		goto Q
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < i9 {
		goto Q
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ja
	if ja != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
Q:
	jb = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < jb {
		goto bi
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = jc
	if jc != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bi:
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dP
	if aN != 0 {
		goto d5
	}
	L = D
	N = 564
	O = dP
	P = c
	goto d
dA:
	h4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h4 == 0 {
		goto d6
	}
	oo = m.G22
	op = *(*int32)(unsafe.Add(a, uint32(oo)))
	oq = m.Env.PyErr_GivenExceptionMatches(m, h4, op)
	a = m.M
	if oq == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d6:
	h5 = Fn5023(m, dG)
	a = m.M
	if h5 == 0 {
		goto al
	}
	T = h5
	goto a4
a2:
	i = f
	j = 558
	k = c
	goto a
dw:
	hV = m.Env.PyErr_Occurred(m)
	a = m.M
	if hV == 0 {
		goto bj
	}
	oj = m.G22
	ok = *(*int32)(unsafe.Add(a, uint32(oj)))
	ol = m.Env.PyErr_GivenExceptionMatches(m, hV, ok)
	a = m.M
	if ol != 0 {
		goto d7
	}
	hW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hW
	i = hW
	j = 558
	k = c
	goto a
bj:
	dF = Fn5023(m, dE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dF
	if dF == 0 {
		goto a2
	}
	bQ = dF
	goto dy
d7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bj
dB:
	ou = m.Env.PyObject_GetAttr(m, T, h6)
	a = m.M
	C = ou
	goto dC
dE:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ib = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < ib {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = ib + 1
d8:
	ic = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < ic {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = ic + 1
d9:
	dH = 1
	dI = b + 16
	id = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < id {
		aH = bT
		ah = bU
		cx = dH
		cy = dI
		goto M
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = ie
	if ie != 0 {
		aH = bT
		ah = bU
		cx = dH
		cy = dI
		goto M
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
	aH = bT
	ah = bU
	cx = dH
	cy = dI
	goto M
dF:
	ox = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[11])))
	oy = *(*int32)(unsafe.Add(a, uint32(e)+4))
	in = *(*int32)(unsafe.Add(a, uint32(oy)+72))
	if in == 0 {
		goto ea
	}
	oz = m.T0[in].(func(*base.Module, int32, int32) int32)(m, e, im)
	a = m.M
	aJ = oz
eb:
	if aJ != 0 {
		goto ec
	}
	n = 0
	o = C
	p = 560
	q = aI
	r = c
	s = il
	goto b
ea:
	oA = m.Env.PyObject_GetAttr(m, e, im)
	a = m.M
	aJ = oA
	goto eb
ec:
	oB = *(*int32)(unsafe.Add(a, uint32(C)+4))
	oC = m.G12
	if oB == oC {
		goto ed
	}
	is = 0
	bb = C
	it = -2147483647
	iu = aq
ee:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = is
	oD = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[12])))
	if aK != 0 {
		goto ef
	}
	n = aJ
	o = bb
	p = bS
	q = aI
	r = c
	s = 0
	goto b
ed:
	cz = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cz
	dJ = *(*int32)(unsafe.Add(a, uint32(C)+8))
	io = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < io {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = io + 1
eg:
	ip = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < ip {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = ip + 1
eh:
	iq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < iq {
		goto bk
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ir
	if ir != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bk:
	is = cz
	bb = dJ
	it = 2
	iu = b + 16
	goto ee
ef:
	iv = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < iv {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = iv + 1
ei:
	oE = m.Env.PyObject_Vectorcall(m, bb, iu, it, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = oE
	cA = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cA == 0 {
		goto R
	}
	iw = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < iw {
		goto R
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = ix
	if ix != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	iy = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < iy {
		goto bl
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = iz
	if iz != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bl:
	iA = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < iA {
		goto bm
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = iB
	if iB != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bm:
	iC = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < iC {
		goto bn
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = iD
	if iD != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bn:
	iE = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < iE {
		goto bo
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = iF
	if iF != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bo:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bV == 0 {
		al = bS
		goto e
	}
	oF = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[23])))
	oG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iH = *(*int32)(unsafe.Add(a, uint32(oG)+72))
	if iH == 0 {
		goto ej
	}
	oH = m.T0[iH].(func(*base.Module, int32, int32) int32)(m, d, iG)
	a = m.M
	aL = oH
ek:
	if aL == 0 {
		al = bS
		goto e
	}
	iI = 0
	oJ = m.Env.PyObject_SetItem(m, aL, g, bV)
	a = m.M
	if oJ < iI {
		ly = aL
		lz = bS
		lA = iI
		goto ah
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < iJ {
		goto bp
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = iK
	if iK != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bp:
	iL = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < iL {
		l = c
		goto c
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = iM
	if iM == 0 {
		aZ = bV
		a0 = c
		goto g
	}
	l = c
	goto c
ej:
	oI = m.Env.PyObject_GetAttr(m, d, iG)
	a = m.M
	aL = oI
	goto ek
dZ:
	pe = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[24])))
	pf = *(*int32)(unsafe.Add(a, uint32(dT)+12))
	b2 = m.Env.X_PyDict_GetItem_KnownHash(m, iV, dT, pf)
	a = m.M
	if b2 == 0 {
		goto el
	}
	jD = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < jD {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = jD + 1
em:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b2
	b3 = b2
en:
	jG = m.Env.PyObject_IsInstance(m, h, b3)
	a = m.M
	if jG == -1 {
		goto bq
	}
	jH = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < jH {
		goto br
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = jI
	if jI != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
br:
	jJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jJ
	if jG == jJ {
		goto dk
	}
	b4 = 567
	pj = m.G1
	pk = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[8])))
	aj = Fn5011(m, pk)
	a = m.M
	if aj == 0 {
		i = f
		j = b4
		k = c
		goto a
	}
	pl = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[9])))
	pm = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	jL = *(*int32)(unsafe.Add(a, uint32(pm)+72))
	if jL == 0 {
		goto eo
	}
	pn = m.T0[jL].(func(*base.Module, int32, int32) int32)(m, aj, jK)
	a = m.M
	J = pn
ep:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	if J == 0 {
		L = f
		N = b4
		O = aj
		P = c
		goto d
	}
	jM = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < jM {
		goto bs
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = jN
	if jN != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bs:
	jO = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < jO {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = jO + 1
eq:
	pp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	pq = m.G12
	if pp == pq {
		goto er
	}
	aR = l1
	b7 = 0
	cE = -2147483648
	cF = ap
S:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b7
	aS = Fn5014(m, aR, cF, cE)
	a = m.M
	Fn4998(m, b7)
	a = m.M
	jT = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < jT {
		goto bt
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = jU
	if jU != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bt:
	jV = 0
	if aS != 0 {
		goto es
	}
	cT = 0
	cU = 568
	cV = jV
	goto k
d0:
	iX = m.Env.PyErr_Occurred(m)
	a = m.M
	if iX == 0 {
		goto et
	}
	oS = m.G22
	oT = *(*int32)(unsafe.Add(a, uint32(oS)))
	oU = m.Env.PyErr_GivenExceptionMatches(m, iX, oT)
	a = m.M
	if oU == 0 {
		goto am
	}
	m.Env.PyErr_Clear(m)
	a = m.M
et:
	iY = Fn5023(m, dM)
	a = m.M
	if iY == 0 {
		goto am
	}
	U = iY
	goto bg
be:
	i = f
	j = 562
	k = c
	goto a
dW:
	iP = m.Env.PyErr_Occurred(m)
	a = m.M
	if iP == 0 {
		goto bu
	}
	oM = m.G22
	oN = *(*int32)(unsafe.Add(a, uint32(oM)))
	oO = m.Env.PyErr_GivenExceptionMatches(m, iP, oN)
	a = m.M
	if oO != 0 {
		goto eu
	}
	iQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = iQ
	i = iQ
	j = 562
	k = c
	goto a
bu:
	dL = Fn5023(m, dK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dL
	if dL == 0 {
		goto be
	}
	bX = dL
	goto dY
eu:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bu
d1:
	oY = m.Env.PyObject_GetAttr(m, U, iZ)
	a = m.M
	D = oY
	goto d2
d4:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i4 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < i4 {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = i4 + 1
ev:
	i5 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < i5 {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = i5 + 1
ew:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bc
	dN = 1
	dO = b + 16
	i6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < i6 {
		ai = b0
		aM = bc
		cB = dN
		cC = dO
		goto P
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = i7
	if i7 != 0 {
		ai = b0
		aM = bc
		cB = dN
		cC = dO
		goto P
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
	ai = b0
	aM = bc
	cB = dN
	cC = dO
	goto P
d5:
	o1 = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[11])))
	o2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	je = *(*int32)(unsafe.Add(a, uint32(o2)+72))
	if je == 0 {
		goto ex
	}
	o3 = m.T0[je].(func(*base.Module, int32, int32) int32)(m, e, jd)
	a = m.M
	cD = o3
ey:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cD
	if cD != 0 {
		goto ez
	}
	n = D
	o = 0
	p = 564
	q = dP
	r = c
	s = aN
	goto b
ex:
	o4 = m.Env.PyObject_GetAttr(m, e, jd)
	a = m.M
	cD = o4
	goto ey
ez:
	o5 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	o6 = m.G12
	if o5 == o6 {
		goto eA
	}
	bd = D
	aO = 0
	jj = -2147483647
	jk = aq
eB:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aO
	o7 = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[12])))
	if aP != 0 {
		goto eC
	}
	cP = bd
	cQ = aO
	cR = bZ
	cS = aN
	goto l
eA:
	dQ = *(*int32)(unsafe.Add(a, uint32(D)+8))
	dR = *(*int32)(unsafe.Add(a, uint32(D)+12))
	jf = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < jf {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(dR))) = jf + 1
eD:
	jg = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < jg {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(dQ))) = jg + 1
eE:
	jh = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < jh {
		goto bv
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ji
	if ji != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bv:
	bd = dQ
	aO = dR
	jj = 2
	jk = b + 16
	goto eB
eC:
	jl = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < jl {
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = jl + 1
eF:
	o8 = m.Env.PyObject_Vectorcall(m, bd, jk, jj, aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o8
	if aO == 0 {
		goto T
	}
	jm = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < jm {
		goto T
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = jn
	if jn != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
T:
	jo = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < jo {
		goto bw
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = jp
	if jp != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bw:
	dS = *(*int32)(unsafe.Add(a, uint32(b)+52))
	jq = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < jq {
		goto bx
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = jr
	if jr != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	js = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < js {
		goto by
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = jt
	if jt != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
by:
	ju = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ju {
		goto bz
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = jv
	if jv != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bz:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if b1 == 0 {
		lC = bZ
		goto ag
	}
	o9 = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[25])))
	pa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jx = *(*int32)(unsafe.Add(a, uint32(pa)+72))
	if jx == 0 {
		goto eG
	}
	pb = m.T0[jx].(func(*base.Module, int32, int32) int32)(m, d, jw)
	a = m.M
	aQ = pb
eH:
	if aQ == 0 {
		al = bZ
		goto e
	}
	jy = 0
	pd = m.Env.PyObject_SetItem(m, aQ, g, b1)
	a = m.M
	if jy <= pd {
		goto eI
	}
	L = aQ
	N = bZ
	O = jy
	P = c
	goto d
eG:
	pc = m.Env.PyObject_GetAttr(m, d, jw)
	a = m.M
	aQ = pc
	goto eH
eI:
	jz = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < jz {
		goto bA
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = jA
	if jA != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bA:
	jB = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < jB {
		l = c
		goto c
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = jC
	if jC == 0 {
		aZ = b1
		a0 = c
		goto g
	}
	l = c
	goto c
eo:
	po = m.Env.PyObject_GetAttr(m, aj, jK)
	a = m.M
	J = po
	goto ep
bq:
	i = f
	j = 566
	k = c
	goto a
el:
	jE = m.Env.PyErr_Occurred(m)
	a = m.M
	if jE == 0 {
		goto bB
	}
	pg = m.G22
	ph = *(*int32)(unsafe.Add(a, uint32(pg)))
	pi = m.Env.PyErr_GivenExceptionMatches(m, jE, ph)
	a = m.M
	if pi != 0 {
		goto eJ
	}
	jF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jF
	i = jF
	j = 566
	k = c
	goto a
bB:
	dU = Fn5023(m, dT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dU
	if dU == 0 {
		goto bq
	}
	b3 = dU
	goto en
eJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bB
er:
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	jP = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < jP {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = jP + 1
eK:
	jQ = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < jQ {
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = jQ + 1
eL:
	dV = 1
	dW = b + 16
	jR = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < jR {
		aR = b5
		b7 = b6
		cE = dV
		cF = dW
		goto S
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = jS
	if jS != 0 {
		aR = b5
		b7 = b6
		cE = dV
		cF = dW
		goto S
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
	aR = b5
	b7 = b6
	cE = dV
	cF = dW
	goto S
es:
	pr = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[11])))
	ps = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jX = *(*int32)(unsafe.Add(a, uint32(ps)+72))
	if jX == 0 {
		goto eM
	}
	pt = m.T0[jX].(func(*base.Module, int32, int32) int32)(m, e, jW)
	a = m.M
	aT = pt
eN:
	if aT != 0 {
		goto dq
	}
	jY = 568
	jZ = aS
	j0 = jV
	goto a1
eM:
	pu = m.Env.PyObject_GetAttr(m, e, jW)
	a = m.M
	aT = pu
	goto eN
dr:
	cG = *(*int32)(unsafe.Add(a, uint32(J)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(J)+12))
	j2 = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < j2 {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(dX))) = j2 + 1
eO:
	j3 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < j3 {
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = j3 + 1
eP:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cG
	j4 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < j4 {
		goto bC
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = j5
	if j5 != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bC:
	b8 = cG
	cH = dX
	j6 = 2
	j7 = b + 16
	goto ds
dv:
	py = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[26])))
	pz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	km = *(*int32)(unsafe.Add(a, uint32(pz)+72))
	if km == 0 {
		goto eQ
	}
	pA = m.T0[km].(func(*base.Module, int32, int32) int32)(m, d, kl)
	a = m.M
	aV = pA
eR:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aV
	if aV == 0 {
		al = b4
		goto e
	}
	kn = 0
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	pC = m.Env.PyObject_SetItem(m, aV, g, cJ)
	a = m.M
	if pC < kn {
		lw = b4
		lx = kn
		goto ak
	}
	ko = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ko {
		goto bD
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = kp
	if kp != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	kq = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < kq {
		l = c
		goto c
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = kr
	if kr == 0 {
		aZ = cJ
		a0 = c
		goto g
	}
	l = c
	goto c
eQ:
	pB = m.Env.PyObject_GetAttr(m, d, kl)
	a = m.M
	aV = pB
	goto eR
eS:
	lc = 0
	p5 = m.Env.PyObject_SetItem(m, aY, g, cd)
	a = m.M
	if lc <= p5 {
		goto eT
	}
	d9 = 0
	ea = aY
	eb = b9
	ec = lc
	goto F
bE:
	k9 = k7
	la = k8
	lb = 0
	goto dp
dn:
	d3 = 0
	pL = m.G57
	pM = *(*int32)(unsafe.Add(a, uint32(pL)))
	Fn5055(m, pM, d3, d3)
	a = m.M
	k7 = d3
	k8 = kz
	goto bE
do:
	pP = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(pP)+uint32(_consts[9])))
	pQ = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	kB = *(*int32)(unsafe.Add(a, uint32(pQ)+72))
	if kB == 0 {
		goto eU
	}
	pR = m.T0[kB].(func(*base.Module, int32, int32) int32)(m, ak, kA)
	a = m.M
	K = pR
eV:
	if K != 0 {
		goto eW
	}
	kC = 0
	n = kC
	o = kC
	p = b9
	q = d4
	r = y
	s = ak
	goto b
eU:
	pS = m.Env.PyObject_GetAttr(m, ak, kA)
	a = m.M
	K = pS
	goto eV
eW:
	kD = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < kD {
		goto bF
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = kE
	if kE != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bF:
	kF = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < kF {
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = kF + 1
eX:
	pT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	pU = m.G12
	if pT == pU {
		goto eY
	}
	cc = 0
	aW = l1
	cK = -2147483648
	cL = ap
U:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cc
	be = Fn5014(m, aW, cL, cK)
	a = m.M
	Fn4998(m, cc)
	a = m.M
	kK = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < kK {
		goto bG
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = kL
	if kL != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bG:
	if be != 0 {
		goto eZ
	}
	kM = 0
	d9 = kM
	ea = K
	eb = 575
	ec = kM
	goto F
eY:
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	kG = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < kG {
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = kG + 1
e0:
	kH = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < kH {
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = kH + 1
e1:
	d5 = 1
	d6 = b + 16
	kI = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < kI {
		cc = cb
		aW = ca
		cK = d5
		cL = d6
		goto U
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = kJ
	if kJ != 0 {
		cc = cb
		aW = ca
		cK = d5
		cL = d6
		goto U
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
	cc = cb
	aW = ca
	cK = d5
	cL = d6
	goto U
eZ:
	pV = *(*int32)(unsafe.Add(a, uint32(K)+4))
	pW = m.G12
	if pV == pW {
		goto e2
	}
	kR = -2147483647
	kS = 0
	bf = K
	kT = aq
e3:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	pX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = pX
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = kS
	pY = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[12])))
	if aX == 0 {
		k2 = bf
		k3 = be
		goto e4
	}
	kU = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < kU {
		goto e5
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = kU + 1
e5:
	pZ = m.Env.PyObject_Vectorcall(m, bf, kT, kR, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = pZ
	p0 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn4998(m, p0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	kV = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < kV {
		goto bH
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = kW
	if kW != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
bH:
	kX = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < kX {
		goto bI
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = kY
	if kY != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bI:
	kZ = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < kZ {
		goto bJ
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = k0
	if k0 != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bJ:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cd != 0 {
		goto e6
	}
	k1 = 0
	k2 = k1
	k3 = k1
e4:
	k4 = 0
	n = k4
	o = k2
	p = b9
	q = k4
	r = y
	s = k3
	goto b
e2:
	cM = *(*int32)(unsafe.Add(a, uint32(K)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cM
	d7 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	kN = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < kN {
		goto e7
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = kN + 1
e7:
	kO = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < kO {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(d7))) = kO + 1
e8:
	kP = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < kP {
		goto bK
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = kQ
	if kQ != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bK:
	kR = 2
	kS = cM
	bf = d7
	kT = b + 16
	goto e3
e6:
	p1 = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[27])))
	p2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k6 = *(*int32)(unsafe.Add(a, uint32(p2)+72))
	if k6 == 0 {
		goto e9
	}
	p3 = m.T0[k6].(func(*base.Module, int32, int32) int32)(m, d, k5)
	a = m.M
	aY = p3
fa:
	if aY != 0 {
		goto eS
	}
	k7 = 0
	k8 = b9
	goto bE
e9:
	p4 = m.Env.PyObject_GetAttr(m, d, k5)
	a = m.M
	aY = p4
	goto fa
eT:
	ld = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ld {
		goto bL
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = le
	if le != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bL:
	lf = *(*int32)(unsafe.Add(a, uint32(cd)))
	if !(lf <= 1073741823) {
		l = y
		goto c
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = lg
	if lg != 0 {
		l = y
		goto c
	}
	aZ = cd
	a0 = y
	goto g
aw:
	if lj == 0 {
		v = g
		w = e
		c = l
		x = h
		goto h
	}
	p6 = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(p6)+uint32(_consts[28])))
	p7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ll = *(*int32)(unsafe.Add(a, uint32(p7)+72))
	if ll == 0 {
		goto fb
	}
	p8 = m.T0[ll].(func(*base.Module, int32, int32) int32)(m, e, lk)
	a = m.M
	cN = p8
fc:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cN
	d8 = 578
	if cN == 0 {
		i = f
		j = d8
		k = l
		goto a
	}
	E = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if E == 0 {
		i = f
		j = d8
		k = l
		goto a
	}
	lm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < lm {
		goto fd
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = lm + 1
fd:
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = cN
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	ln = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cO = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if ln <= cO {
		goto bM
	}
	if cO <= ln>>1 {
		goto bM
	}
	lo = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < lo {
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = lo + 1
fe:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = cO + 1
	qa = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(qa+cO<<2))) = E
	goto au
fb:
	p9 = m.Env.PyObject_GetAttr(m, e, lk)
	a = m.M
	cN = p9
	goto fc
bM:
	qb = m.Env.PyList_Append(m, t, E)
	a = m.M
	if qb != -1 {
		goto au
	}
	lp = f
	lq = E
	lr = d8
	ls = l
	goto av
}
func Fn6702(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bg, kI, b, cF, kJ, dY, kK, kL, aS, S, I, kM, kN, aG, cG, kO int32
	var dZ, cH, b2, d0, n, d1, d2, d3, d4, kP, cI, kQ, bh, d5, d6, kR int32
	var kS, kT, d7, cJ, ar, kU, kV, b3, cK, d8, d9, ea, eb, bi, aT, ec int32
	var ed, cL, s, ee, ef, eg, eh, ei, cM, U, cN, ej, kW, cO, kX, bj int32
	var ek, el, kY, kZ, k0, em, ag, k1, k2, b4, cP, en, eo, ep, eq, er int32
	var bk, es, et, cQ, k3, b5, eu, ev, aH, ew, ex, aU, i, ey, k4, b6 int32
	var k5, k6, k7, ez, k8, eA, eB, k9, la, lb, lc, eC, eD, ld, eE, eF int32
	var le, eG, lf, eH, lg, eI, lh, li, lj, lk, ll, lm, ln, lo, lp, lq int32
	var cR, lr, eJ, ls, eK, eL, eM, lt, eN, eO, lu, lv, eP, lw, eQ, eR int32
	var lx, ly, eS, lz, eT, eU, lA, lB, eV, eW, lC, eX, lD, eY, lE, eZ int32
	var lF, lG, lH, lI, lJ, lK, lL, lM, lN, lO, X, cS, e0, lP, cT, cU int32
	var b7, e1, o, e2, j, ah, e3, J, as, e4, t, aI, e5, N, aV, e6 int32
	var lQ, lR, e7, cV, lS, lT, ai, bl, lU, lV, b8, b9, e8, e9, fa, fb int32
	var bm, fc, fd, cW, lW, fe, lX, at, ff, bn, fg, fh, fi, fj, ca, cX int32
	var fk, fl, fm, lY, fn, lZ, l4, l5, fo, l6, l7, fp, l8, l9, fq, fr int32
	var cY, aJ, fs, ft, ma, mb, cZ, c0, fu, fv, mc, au, aW, Y, fw, c1 int32
	var c2, u, l, k, fx, md, me, c, fy, fz, fA, d, fB, fC, mf, bo int32
	var mg, mh, c3, mi, mj, mk, ml, fD, fE, mm, fF, av, cb, mn, fG, mo int32
	var c4, fH, fI, c5, mp, fJ, fK, fL, fM, mq, mr, aj, fN, fO, fP, ms int32
	var c6, mt, bp, fQ, fR, mu, mv, mw, aw, fS, mx, my, cc, cd, fT, fU int32
	var fV, fW, fX, c7, bq, fY, mz, ax, fZ, f0, f1, f2, f3, f4, f5, f6 int32
	var f7, f8, c8, c9, da, f9, ga, ak, mA, mB, mC, mD, mE, db, gb, gc int32
	var gd, ge, mF, br, mG, mH, dc, mI, mJ, mK, mL, gf, al, mM, mN, mO int32
	var mP, mQ, dd, gg, gh, gi, gj, gk, mR, mS, gl, gm, mT, mU, aK, de int32
	var gn, mV, mW, gp, mX, mY, mZ, aL, gq, gr, gs, gt, gu, gv, gw, aX int32
	var m0, m1, gx, gy, m2, gz, m3, gA, m4, m5, O, aY, gB, gC, m6, m7 int32
	var gD, m8, m9, na, P, df, nb, gE, nc, nd, ne, nf, ng, nh, ni, nj int32
	var nk, nl, nm, ce, gF, gG, nn, no, bs, dg, gH, gI, gJ, np, nq, Z int32
	var gK, gL, gM, gN, gO, gP, dh, nr, ns, nt, nu, gQ, gR, gS, gT, gU int32
	var bt, gV, nv, nw, gW, nx, gX, ny, nz, am, nA, gY, nB, gZ, nC, nD int32
	var T, g0, g1, nE, bu, nF, nG, di, nH, nI, nJ, an, nK, nL, nM, nN int32
	var nO, dj, g2, g3, g4, nP, bv, g5, g6, g7, nQ, g8, nR, g9, ha, nS int32
	var nT, aa, hb, hc, cf, hd, nU, nV, nW, nX, he, hf, hg, hh, hi, hj int32
	var bw, aZ, nY, nZ, V, n0, bx, dk, n1, n2, n3, dl, hk, n4, dm, n5 int32
	var by, hl, hm, n6, n7, n8, cg, dn, hn, bz, ho, n9, hp, oa, do, ob int32
	var bA, hq, hr, oc, od, oe, ch, dp, ci, of, og, dq, bB, hs, ht, dr int32
	var ds, dt, hu, hv, cj, ck, ay, oh, hw, ab, hx, hy, du, hz, hA, dv int32
	var oi, oj, ok, ol, hB, hC, hD, hE, hF, hG, hH, om, dw, on, oo, hI int32
	var a0, op, oq, or, os, hJ, hK, hL, bC, cl, hM, ot, dx, hN, ou, ov int32
	var a1, hO, hP, Q, a2, cm, ow, ox, W, oy, cn, oz, oA, oB, hQ, ao int32
	var oC, bD, oD, oE, oF, dy, hR, hS, oG, oH, ac, hT, hU, hV, oI, oJ int32
	var oK, oL, hW, hX, hY, hZ, h0, h1, oM, dz, oN, bE, h2, h3, oO, oP int32
	var oQ, h4, dA, h5, h6, az, oR, oS, co, dB, h7, h8, h9, ia, bF, a3 int32
	var ib, ic, id, ad, ie, ig, ih, ii, cp, ij, oT, oU, oV, oW, ik, il int32
	var im, in, io, ip, iq, cq, ir, oX, oY, dC, is, it, oZ, aM, dD, o0 int32
	var o1, o2, iu, o3, o4, iv, iw, ix, iy, iz, a4, iA, iB, iC, iD, o5 int32
	var o6, dE, bG, iE, iF, dF, dG, iG, iH, cr, aA, cs, o7, o8, o9, aB int32
	var iI, a5, pa, iJ, iK, iL, iM, iN, iO, iP, ct, iQ, iR, iS, aC, pb int32
	var pc, cu, dH, iT, iU, iV, iW, bH, a6, iX, iY, iZ, ae, i0, i1, i2 int32
	var i3, dI, i4, pd, pe, pf, pg, i5, i6, i7, i8, i9, ja, cv, a7, ph int32
	var pi, R, pj, pk, dJ, pl, bI, dK, pm, pn, po, dL, aN, dM, jb, jc int32
	var jd, pp, bJ, je, pq, pr, ps, dN, jf, jg, pt, cw, dO, pu, pv, pw int32
	var jh, px, py, ji, jj, jk, jl, jm, a8, jn, jo, jp, jq, dP, jr, js int32
	var pz, pA, a9, bK, jt, ju, dQ, dR, jv, jw, cx, bL, aD, cy, pB, pC int32
	var bM, jx, pD, jy, ba, jz, jA, dS, jB, jC, jD, jE, jF, bb, jG, jH int32
	var aO, jI, pE, pF, pG, jJ, jK, jL, jM, pH, pI, bc, bN, jN, jO, dT int32
	var dU, jP, jQ, cz, bO, aE, cA, pJ, pK, pL, aF, jR, jS, bd, dV, jT int32
	var jU, jV, jW, jX, jY, jZ, v, w, j0, be, j1, j2, aP, bf, j3, bP int32
	var bQ, j4, K, L, j5, e, f, g, h, ap, aq, bR, aQ, aR, af, p int32
	var x, y, q, r, z, A, B, C, D, E, F, G, H, cB, j6, j7 int32
	var j8, j9, cC, ka, kb, cD, kc, kd, ke, kf, cE, kg, kh, ki, kj, kk int32
	var kl, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, km, kn, ko, kp, kq int32
	var kr, ks, kt, ku, kv, kw, kx, ky, kz, kA, kB, kC, kD, kE, kF int32
	var pM, pN, kG, dW, pO, kH, dX, pP float64
	_, _, _ = lp, lN, l5
	bg = 0
	kI = m.G0
	b = kI - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bg
	cF = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kJ
	dY = 420
	kK = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[30])))
	kL = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[31])))
	aS = Fn6534(m, kK, b+48, 1, kL, 2)
	a = m.M
	if aS != 0 {
		goto bF
	}
	S = 0
	p = bg
	x = S
	y = dY
	q = S
	r = S
	z = S
	A = S
	B = S
	C = S
	D = S
	E = S
	F = S
	G = S
	H = S
c:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if cB == 0 {
		goto t
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < j6 {
		goto t
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = j7
	if j7 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
t:
	if r == 0 {
		goto u
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < j8 {
		goto u
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = j9
	if j9 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cC == 0 {
		goto v
	}
	ka = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < ka {
		goto v
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = kb
	if kb != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
v:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cD == 0 {
		goto w
	}
	kc = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < kc {
		goto w
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = kd
	if kd != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
w:
	if q == 0 {
		goto x
	}
	ke = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ke {
		goto x
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = kf
	if kf != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cE == 0 {
		goto y
	}
	kg = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < kg {
		goto y
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = kh
	if kh != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
y:
	if p == 0 {
		goto z
	}
	ki = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ki {
		goto z
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = kj
	if kj != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
z:
	kk = m.G1
	Fn6546(m, kk+68392, y, kk+2985)
	a = m.M
	kl = 0
	bS = x
	bT = z
	bU = A
	bV = B
	bW = C
	bX = D
	bY = E
	bZ = F
	b0 = G
	b1 = H
bG:
	if b1 == 0 {
		goto A
	}
	km = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < km {
		goto A
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = kn
	if kn != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
A:
	if b0 == 0 {
		goto B
	}
	ko = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < ko {
		goto B
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = kp
	if kp != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
B:
	if bZ == 0 {
		goto C
	}
	kq = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < kq {
		goto C
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = kr
	if kr != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
C:
	if bY == 0 {
		goto D
	}
	ks = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < ks {
		goto D
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = kt
	if kt != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
D:
	if bX == 0 {
		goto E
	}
	ku = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ku {
		goto E
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = kv
	if kv != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
E:
	if bW == 0 {
		goto F
	}
	kw = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < kw {
		goto F
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = kx
	if kx != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
F:
	if bV == 0 {
		goto G
	}
	ky = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < ky {
		goto G
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = kz
	if kz != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
G:
	if bS == 0 {
		goto H
	}
	kA = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < kA {
		goto H
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = kB
	if kB != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
H:
	if bU == 0 {
		goto I
	}
	kC = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < kC {
		goto I
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = kD
	if kD != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
I:
	if bT == 0 {
		goto J
	}
	kE = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < kE {
		goto J
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = kF
	if kF != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
J:
	m.G0 = b + 128
	return kl
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aS
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = I
	kM = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[29])))
	aG = Fn6535(m, aS, kN)
	a = m.M
	if aG == I {
		p = I
		x = I
		y = dY
		q = I
		r = I
		z = I
		A = I
		B = I
		C = I
		D = I
		E = I
		F = I
		G = I
		H = I
		goto c
	}
	cG = *(*int32)(unsafe.Add(a, uint32(aG)))
	kO = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if kO != 0 {
		cH = cG
		b2 = 0
		goto ae
	}
	if cG <= 1073741823 {
		goto bH
	}
	n = aG
K:
	d1 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < d1 {
		goto af
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = d2
	if d2 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
af:
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d3
	d4 = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[32])))
	cI = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[33])))
	kQ = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	bh = m.Env.X_PyDict_GetItem_KnownHash(m, kP, cI, kQ)
	a = m.M
	if bh == d3 {
		goto bI
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < d5 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = d5 + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bh
	ar = bh
bK:
	kU = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	kV = m.G12
	if kU == kV {
		goto bL
	}
	bi = ar
	aT = 0
	ec = b + 52
	ed = -2147483648
bM:
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aT
	s = Fn6537(m, bi, ec, ed, cL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = s
	if aT == cL {
		goto L
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ee {
		goto L
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ef
	if ef != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
L:
	eg = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < eg {
		goto ag
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = eh
	if eh != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
ag:
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ei
	if s != 0 {
		goto bN
	}
	cM = ei
ah:
	U = 0
	p = cM
	x = U
	y = 422
	q = U
	r = U
	z = U
	A = U
	B = U
	C = U
	D = U
	E = U
	F = U
	G = U
	H = n
	goto c
ae:
	if 1073741823 < cH {
		n = b2
		goto K
	}
	d0 = cH + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = d0
	if d0 != 0 {
		n = b2
		goto K
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	n = b2
	goto K
bH:
	dZ = cG + 1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dZ
	cH = dZ
	b2 = aG
	goto ae
bN:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cN
	ej = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[32])))
	cO = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[34])))
	kX = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	bj = m.Env.X_PyDict_GetItem_KnownHash(m, kW, cO, kX)
	a = m.M
	if bj == cN {
		goto bO
	}
	ek = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < ek {
		ag = bj
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = ek + 1
	ag = bj
ai:
	k1 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	k2 = m.G12
	if k1 == k2 {
		goto bP
	}
	er = 0
	bk = ag
	es = b + 52
	et = -2147483648
bQ:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = er
	k3 = Fn6537(m, bk, es, et, cQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = k3
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if b5 == cQ {
		goto M
	}
	eu = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < eu {
		goto M
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = ev
	if ev != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
M:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aH
	ew = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ew {
		goto aj
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = ex
	if ex != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
aj:
	aU = 424
	i = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if i == 0 {
		aQ = aH
		aR = aU
		goto h
	}
	ey = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k4 = m.G10
	if ey != k4 {
		goto bR
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	k5 = m.G10
	if b6 != k5 {
		goto bS
	}
	pM = *(*float64)(unsafe.Add(a, uint32(i)+8))
	pN = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	k6 = m.Env.PyFloat_FromDouble(m, base.F64_add(pM, pN))
	a = m.M
	X = k6
f:
	if X == 0 {
		aQ = aH
		aR = aU
		goto h
	}
	e0 = X
bT:
	lP = *(*int32)(unsafe.Add(a, uint32(i)))
	cU = lP
	b7 = e0
bU:
	if 1073741823 < cU {
		o = b7
		goto m
	}
	e1 = cU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = e1
	if e1 != 0 {
		o = b7
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	o = b7
m:
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e2
	j = m.Env.PyDict_New(m)
	a = m.M
	if j != 0 {
		goto bV
	}
	ah = 0
	p = e2
	x = ah
	y = 426
	q = ah
	r = ah
	z = ah
	A = ah
	B = ah
	C = ah
	D = ah
	E = ah
	F = o
	G = s
	H = n
	goto c
bI:
	d6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d6 == 0 {
		goto ak
	}
	kR = m.G22
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	kT = m.Env.PyErr_GivenExceptionMatches(m, d6, kS)
	a = m.M
	if kT != 0 {
		goto bW
	}
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d7
	cM = d7
	goto ah
ak:
	cJ = Fn6549(m, cI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cJ
	if cJ != 0 {
		ar = cJ
		goto bK
	}
	cM = 0
	goto ah
bW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ak
bL:
	b3 = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	d8 = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < d8 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = d8 + 1
bX:
	d9 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < d9 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = d9 + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b3
	ea = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ea {
		goto al
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eb
	if eb != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
al:
	bi = b3
	aT = cK
	ec = b + 48
	ed = 1
	goto bM
h:
	af = 0
	p = aQ
	x = af
	y = aR
	q = af
	r = af
	z = af
	A = af
	B = af
	C = af
	D = af
	E = af
	F = af
	G = s
	H = n
	goto c
am:
	aQ = 0
	aR = 424
	goto h
bO:
	el = m.Env.PyErr_Occurred(m)
	a = m.M
	if el == 0 {
		goto bZ
	}
	kY = m.G22
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	k0 = m.Env.PyErr_GivenExceptionMatches(m, el, kZ)
	a = m.M
	if k0 == 0 {
		goto am
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bZ:
	em = Fn6549(m, cO)
	a = m.M
	if em == 0 {
		goto am
	}
	ag = em
	goto ai
bP:
	b4 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b4
	cP = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	en = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < en {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = en + 1
b0:
	eo = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < eo {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = eo + 1
b1:
	ep = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ep {
		goto an
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = eq
	if eq != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
an:
	er = b4
	bk = cP
	es = b + 48
	et = 1
	goto bQ
ao:
	*(*int32)(unsafe.Add(a, uint32(i))) = cT
	cU = cT
	b7 = i
	goto bU
n:
	e0 = l1
	goto bT
N:
	*(*int32)(unsafe.Add(a, uint32(l1))) = cS + 1
	goto n
bR:
	lq = m.G26
	if ey != lq {
		goto b2
	}
	cR = *(*int32)(unsafe.Add(a, uint32(i)+4))
	lr = m.G26
	if cR != lr {
		goto b3
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(eJ) {
		goto b4
	}
	ls = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	eK = ls * (1 - eJ&3)
	if eK != 0 {
		goto b5
	}
	eL = *(*int32)(unsafe.Add(a, uint32(i)))
	if eL <= 1073741823 {
		goto b6
	}
	o = i
	goto m
bS:
	k7 = m.G26
	if b6 != k7 {
		goto b7
	}
	ez = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if 15 < uint32(ez) {
		goto b8
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	eA = k8 * (1 - ez&3)
	if eA != 0 {
		goto b9
	}
	eB = *(*int32)(unsafe.Add(a, uint32(l1)))
	if eB < 1073741824 {
		cS = eB
		goto N
	}
	goto n
b7:
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(b6)+87)))
	if lb&1 == 0 {
		goto O
	}
	lc = m.G10
	eC = *(*int32)(unsafe.Add(a, uint32(lc)+48))
	if eC == 0 {
		goto O
	}
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	if eD == 0 {
		goto O
	}
	ld = m.T0[eD].(func(*base.Module, int32, int32) int32)(m, l1, i)
	a = m.M
	X = ld
	goto f
P:
	pO = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	la = m.Env.PyFloat_FromDouble(m, base.F64_add(dW, pO))
	a = m.M
	X = la
	goto f
b9:
	dW = base.F64_convert_i32_s(eA)
	goto P
b8:
	kG = m.Env.PyLong_AsDouble(m, i)
	a = m.M
	if base.F64_ne(kG, float64(-1)) != 0 {
		dW = kG
		goto P
	}
	k9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k9 != 0 {
		aQ = aH
		aR = aU
		goto h
	}
	dW = float64(-1)
	goto P
O:
	eE = *(*int32)(unsafe.Add(a, uint32(b6)+48))
	if eE == 0 {
		goto o
	}
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	if eF == 0 {
		goto o
	}
	le = m.G33
	eG = m.T0[eF].(func(*base.Module, int32, int32) int32)(m, l1, i)
	a = m.M
	if le != eG {
		X = eG
		goto f
	}
	lf = m.G33
	eH = *(*int32)(unsafe.Add(a, uint32(lf)))
	if 1073741823 < eH {
		goto o
	}
	lg = m.G33
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(lg))) = eI
	if eI != 0 {
		goto o
	}
	lh = m.G33
	m.Env.X_Py_Dealloc(m, lh)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 43
	li = *(*int32)(unsafe.Add(a, uint32(i)+4))
	lj = *(*int32)(unsafe.Add(a, uint32(li)+12))
	lk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ll = *(*int32)(unsafe.Add(a, uint32(lk)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ll
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = lj
	lm = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 48
	ln = m.G15
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	lp = m.Env.PyErr_Format(m, lo, lm+125165, b+16)
	a = m.M
	aQ = aH
	aR = aU
	goto h
b2:
	lO = m.Env.PyNumber_Add(m, l1, i)
	a = m.M
	X = lO
	goto f
Q:
	eV = *(*int32)(unsafe.Add(a, uint32(cR)+48))
	if eV == 0 {
		goto p
	}
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	if eW == 0 {
		goto p
	}
	lC = m.G33
	eX = m.T0[eW].(func(*base.Module, int32, int32) int32)(m, l1, i)
	a = m.M
	if lC != eX {
		X = eX
		goto f
	}
	lD = m.G33
	eY = *(*int32)(unsafe.Add(a, uint32(lD)))
	if 1073741823 < eY {
		goto p
	}
	lE = m.G33
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(lE))) = eZ
	if eZ != 0 {
		goto p
	}
	lF = m.G33
	m.Env.X_Py_Dealloc(m, lF)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 43
	lG = *(*int32)(unsafe.Add(a, uint32(i)+4))
	lH = *(*int32)(unsafe.Add(a, uint32(lG)+12))
	lI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = lJ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = lH
	lK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 48
	lL = m.G15
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	lN = m.Env.PyErr_Format(m, lM, lK+125165, b+32)
	a = m.M
	aQ = aH
	aR = aU
	goto h
b3:
	ly = m.G10
	if cR != ly {
		goto Q
	}
	eS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(eS) {
		goto ca
	}
	lz = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	eT = lz * (1 - eS&3)
	if eT != 0 {
		goto cb
	}
	eU = *(*int32)(unsafe.Add(a, uint32(i)))
	if eU <= 1073741823 {
		goto cc
	}
	o = i
	goto m
ap:
	lw = m.G26
	eQ = *(*int32)(unsafe.Add(a, uint32(lw)+48))
	if eQ == 0 {
		goto Q
	}
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if eR == 0 {
		goto Q
	}
	lx = m.T0[eR].(func(*base.Module, int32, int32) int32)(m, l1, i)
	a = m.M
	X = lx
	goto f
b4:
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if lv&1 == 0 {
		goto ap
	}
	eP = *(*int32)(unsafe.Add(a, uint32(l1)))
	if eP < 1073741824 {
		cS = eP
		goto N
	}
	goto n
b5:
	eM = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if 15 < uint32(eM) {
		goto ap
	}
	lt = *(*int32)(unsafe.Add(a, uint32(i)+12))
	eN = lt * (1 - eM&3)
	if eN != 0 {
		goto cd
	}
	eO = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741824 <= eO {
		goto n
	}
	cS = eO
	goto N
b6:
	cT = eL + 1
	goto ao
cd:
	lu = m.Env.PyLong_FromSsize_t(m, eN+eK)
	a = m.M
	X = lu
	goto f
R:
	pP = *(*float64)(unsafe.Add(a, uint32(i)+8))
	lB = m.Env.PyFloat_FromDouble(m, base.F64_add(dX, pP))
	a = m.M
	X = lB
	goto f
cb:
	dX = base.F64_convert_i32_s(eT)
	goto R
ca:
	kH = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(kH, float64(-1)) != 0 {
		dX = kH
		goto R
	}
	lA = m.Env.PyErr_Occurred(m)
	a = m.M
	if lA != 0 {
		aQ = aH
		aR = aU
		goto h
	}
	dX = float64(-1)
	goto R
cc:
	cT = eU + 1
	goto ao
bV:
	e3 = 0
	J = m.Env.PySet_New(m, e3)
	a = m.M
	if J == 0 {
		as = 0
		p = e3
		x = as
		y = 427
		q = as
		r = as
		z = as
		A = as
		B = as
		C = as
		D = as
		E = j
		F = o
		G = s
		H = n
		goto c
	}
	e4 = 0
	t = m.Env.PyList_New(m, e4)
	a = m.M
	if t == 0 {
		aI = 0
		p = e4
		x = aI
		y = 428
		q = aI
		r = aI
		z = aI
		A = aI
		B = aI
		C = aI
		D = J
		E = j
		F = o
		G = s
		H = n
		goto c
	}
	e5 = 0
	N = m.Env.PyList_New(m, e5)
	a = m.M
	if N == 0 {
		aV = 0
		p = e5
		x = aV
		y = 429
		q = aV
		r = aV
		z = aV
		A = aV
		B = aV
		C = t
		D = J
		E = j
		F = o
		G = s
		H = n
		goto c
	}
	e6 = 0
	lQ = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[35])))
	e7 = m.Env.PySequence_Contains(m, l0, lR)
	a = m.M
	if e6 <= e7 {
		goto ce
	}
	ap = e6
	aq = 431
g:
	bR = 0
	p = ap
	x = bR
	y = aq
	q = bR
	r = bR
	z = bR
	A = bR
	B = N
	C = t
	D = J
	E = j
	F = o
	G = s
	H = n
	goto c
ce:
	if e7 != 1 {
		goto cf
	}
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cV
	lS = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[36])))
	ai = Fn6536(m, lT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ai
	bl = 433
	if ai == cV {
		ap = cV
		aq = bl
		goto g
	}
	lU = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	lV = m.G12
	if lU == lV {
		goto cg
	}
	bm = ai
	fc = -2147483647
	fd = b + 52
	cW = 0
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cW
	lW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = lW
	fe = m.G1
	lX = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lX
	at = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = at
	if at == 0 {
		goto ci
	}
	ff = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ff {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = ff + 1
cj:
	bn = m.Env.PyObject_Vectorcall(m, bm, fd, fc, at)
	a = m.M
	Fn6522(m, cW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	fg = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fg {
		goto aq
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fh
	if fh != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	fi = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fi {
		goto ar
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = fj
	if fj != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
ar:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ca
	if bn != 0 {
		goto ck
	}
ci:
	ap = 0
	aq = bl
	goto g
cf:
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fm
	lY = m.G5
	if l0 != lY {
		goto cl
	}
	fn = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = fn + 20102
	lZ = m.G4
	l4 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	l5 = m.Env.PyErr_Format(m, l4, fn+125025, b)
	a = m.M
	ap = fm
	aq = 437
	goto g
cg:
	b8 = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	e8 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < e8 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = e8 + 1
cm:
	e9 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < e9 {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = e9 + 1
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b9
	fa = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fa {
		goto as
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fb
	if fb != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
as:
	bm = b9
	fc = 2
	fd = b + 48
	cW = b8
	goto ch
ck:
	cX = 0
	Fn6579(m, bn, cX, cX, cX)
	a = m.M
	fk = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fk {
		ap = ca
		aq = bl
		goto g
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = fl
	if fl != 0 {
		ap = ca
		aq = bl
		goto g
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
	ap = ca
	aq = bl
	goto g
cl:
	fo = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l6 = m.G16
	l7 = m.G1
	if fo == l6 {
		goto co
	}
	fp = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[39])))
	l8 = m.G35
	if fo != l8 {
		goto cp
	}
co:
	l9 = m.Env.PyDict_Size(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l9
	fq = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fq {
		au = l0
		aW = 1
		goto j
	}
	fr = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = fq + fr
	au = l0
	aW = fr
j:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = au
	if au != 0 {
		Y = au
		fw = aW
		goto at
	}
	ap = 0
	aq = 437
	goto g
at:
	c1 = b + 96
	c2 = b + 52
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = u
	l = u
	k = u
d:
	fx = 0
	md = *(*int32)(unsafe.Add(a, uint32(b)+108))
	me = Fn6665(m, Y, md, b+120, b+116, b+112, fw)
	a = m.M
	switch me + 1 {
	case 0:
		p = u
		x = l
		y = 437
		q = fx
		r = Y
		z = fx
		A = k
		B = N
		C = t
		D = J
		E = j
		F = o
		G = s
		H = n
		goto c
	case 1:
		goto cq
	default:
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if l == 0 {
		goto S
	}
	fy = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fy {
		goto S
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fz
	if fz != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
S:
	fA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fA
	d = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if k == fA {
		goto T
	}
	fB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fB {
		goto T
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fC
	if fC != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	mf = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[40])))
	mg = m.G5
	if bo != mg {
		goto cr
	}
	mh = m.G5
	if c == mh {
		l = c
		k = d
		goto d
	}
U:
	ga = 438
	ak = m.Env.PyObject_RichCompare(m, c, bo, int32(2))
	a = m.M
	if ak == 0 {
		K = u
		L = ga
		goto e
	}
	mA = m.G18
	if ak == mA {
		goto au
	}
	mB = m.G17
	if ak == mB {
		goto au
	}
	mC = m.G5
	if ak != mC {
		goto cs
	}
au:
	mD = m.G18
	db = base.B2i32(ak == mD)
ct:
	gb = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gb {
		goto av
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gc
	if gc != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
av:
	gd = 0
	if db < gd {
		v = ga
		w = gd
		goto b
	}
	ge = db
cu:
	if ge != 0 {
		l = c
		k = d
		goto d
	}
	mF = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[41])))
	mG = m.G5
	if br != mG {
		goto cv
	}
	mH = m.G5
	if c == mH {
		l = c
		k = d
		goto d
	}
V:
	gf = 438
	al = m.Env.PyObject_RichCompare(m, c, br, int32(2))
	a = m.M
	if al == 0 {
		K = u
		L = gf
		goto e
	}
	mM = m.G18
	if al == mM {
		goto aw
	}
	mN = m.G17
	if al == mN {
		goto aw
	}
	mO = m.G5
	if al != mO {
		goto cw
	}
aw:
	mP = m.G18
	dd = base.B2i32(al == mP)
cx:
	gg = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gg {
		goto ax
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gh
	if gh != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ax:
	gi = 0
	if dd < gi {
		v = gf
		w = gi
		goto b
	}
	gj = dd
cy:
	if gj != 0 {
		l = c
		k = d
		goto d
	}
	gk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mR = *(*int32)(unsafe.Add(a, uint32(gk)+84))
	if -1 < mR {
		goto q
	}
	mS = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[42])))
	gm = *(*int32)(unsafe.Add(a, uint32(gk)+72))
	if gm == 0 {
		goto cz
	}
	mT = m.T0[gm].(func(*base.Module, int32, int32) int32)(m, d, gl)
	a = m.M
	aK = mT
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aK
	de = 442
	if aK == 0 {
		K = u
		L = de
		goto e
	}
	gn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mV = m.G16
	mW = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[42])))
	if gn == mV {
		goto cB
	}
	mX = m.G35
	if gn != mX {
		goto cC
	}
cB:
	mY = Fn6700(m, l0, gp)
	a = m.M
	aL = mY
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aL
	if aL == 0 {
		K = u
		L = de
		goto e
	}
	gq = 0
	gr = Fn6703(m, aK, aL)
	a = m.M
	if gr < gq {
		v = de
		w = gq
		goto b
	}
	gs = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gs {
		goto ay
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gt
	if gt != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	gu = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gu {
		goto az
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = gv
	if gv != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
az:
	gw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gw
	if gr == gw {
		goto q
	}
	aX = 0
	m0 = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[43])))
	gx = m.Env.PySequence_Contains(m, l0, m1)
	a = m.M
	if aX <= gx {
		goto cE
	}
	gy = 0
	e = gy
	f = 443
	g = gy
	h = aX
a:
	p = e
	x = c
	y = f
	q = g
	r = Y
	z = h
	A = d
	B = N
	C = t
	D = J
	E = j
	F = o
	G = s
	H = n
	goto c
aA:
	Y = aJ
	fw = 0
	goto at
cp:
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cY
	if fp == cY {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	aJ = m.Env.PyObject_VectorcallMethod(m, fp, b+48, int32(-2147483647), int32(0))
	a = m.M
	if aJ != 0 {
		goto cG
	}
	fs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fs
	ap = fs
	aq = 437
	goto g
cF:
	mc = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	au = mc
	aW = cY
	goto j
cG:
	ft = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	ma = m.G13
	if ft == ma {
		goto aA
	}
	mb = m.G14
	if ft == mb {
		goto aA
	}
	cZ = m.Env.PyObject_GetIter(m, aJ)
	a = m.M
	c0 = 0
	fu = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fu {
		au = cZ
		aW = c0
		goto j
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fv
	if fv != 0 {
		au = cZ
		aW = c0
		goto j
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	au = cZ
	aW = c0
	goto j
e:
	j5 = 0
	e = K
	f = L
	g = j5
	h = j5
	goto a
k:
	j4 = 0
	e = j4
	f = bP
	g = j4
	h = bQ
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aP
	j3 = 0
	e = aP
	f = bf
	g = j3
	h = j3
	goto a
cH:
	be = 0
	Fn6579(m, bd, be, be, be)
	a = m.M
	j1 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < j1 {
		aP = be
		bf = aZ
		goto i
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = j2
	if j2 != 0 {
		aP = be
		bf = aZ
		goto i
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	aP = be
	bf = aZ
	goto i
b:
	j0 = 0
	e = j0
	f = v
	g = w
	h = j0
	goto a
aB:
	jI = m.G1
	pE = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pE
	pF = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = pF
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aO
	pG = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	jJ = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	jK = Fn6649(m, b+48, 3, pG+89, jJ<<25>>31+int32(uint32(jJ)>>2)&7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = jK
	if jK != 0 {
		goto cI
	}
	e = bw
	f = 454
	g = V
	h = 0
	goto a
aC:
	e = cv
	f = 461
	g = R
	h = 0
	goto a
cJ:
	dO = m.G1
	pu = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pu
	pv = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = pv
	pw = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pw
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aN
	jh = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cw
	px = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	py = *(*int32)(unsafe.Add(a, uint32(cw)+8))
	ji = *(*int32)(unsafe.Add(a, uint32(cw)+16))
	jj = 25
	jk = 31
	jl = 2
	jm = 7
	a8 = Fn6649(m, b+48, 5, px+py+87, ji<<(uint(jj)%32)>>(uint(jk)%32)+int32(uint32(ji)>>(uint(jl)%32))&jm|(jh<<(uint(jj)%32)>>(uint(jk)%32)+int32(uint32(jh)>>(uint(jl)%32))&jm))
	a = m.M
	if a8 != 0 {
		goto cK
	}
	jn = 0
	e = jn
	f = 460
	g = R
	h = jn
	goto a
cq:
	fD = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fD {
		goto aD
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fE
	if fE != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	mm = m.Env.PyDict_Size(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = mm
	fF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fF {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = fF + 1
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	av = l
cM:
	cb = 0
	mn = *(*int32)(unsafe.Add(a, uint32(b)+120))
	fG = 1
	mo = Fn6665(m, j, mn, b+108, b+124, cb, fG)
	a = m.M
	switch mo + fG {
	case 0:
		p = cb
		x = av
		y = 485
		q = cb
		r = j
		z = cb
		A = k
		B = N
		C = t
		D = J
		E = j
		F = o
		G = s
		H = n
		goto c
	case 1:
		goto cN
	default:
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if av == 0 {
		goto W
	}
	fH = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fH {
		goto W
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fI
	if fI != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
W:
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c5
	mp = m.Env.PyObject_DelItem(m, l0, c4)
	a = m.M
	if c5 <= mp {
		av = c4
		goto cM
	}
	fJ = 0
	p = c5
	x = c4
	y = 486
	q = fJ
	r = j
	z = fJ
	A = k
	B = N
	C = t
	D = J
	E = j
	F = o
	G = s
	H = n
	goto c
cr:
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mi = m.G10
	if c3 == mi {
		goto U
	}
	mj = m.G26
	if c3 != mj {
		goto cO
	}
	if c == bo {
		l = c
		k = d
		goto d
	}
	goto U
cO:
	mk = m.G27
	if c3 != mk {
		goto U
	}
	if c == bo {
		l = c
		k = d
		goto d
	}
	ml = m.Env.PyUnicode_Equal(m, c, bo)
	a = m.M
	ge = base.B2i32(ml != 0)
	goto cu
cN:
	fK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fK {
		goto aE
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fL
	if fL != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aE:
	fM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fM
	mq = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[48])))
	aj = Fn6536(m, mr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aj
	fN = 488
	if aj != 0 {
		goto cP
	}
	c8 = fM
	c9 = fN
	da = 0
aF:
	f9 = 0
	p = c8
	x = av
	y = c9
	q = da
	r = f9
	z = f9
	A = k
	B = N
	C = t
	D = J
	E = j
	F = o
	G = s
	H = n
	goto c
cQ:
	kl = f0
	bS = av
	bT = 0
	bU = k
	bV = N
	bW = t
	bX = J
	bY = j
	bZ = o
	b0 = s
	b1 = n
	goto bG
cP:
	fO = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fO {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fO + 1
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	fP = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ms
	c6 = 0
	mt = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[49])))
	bp = m.Env.PyObject_VectorcallMethod(m, mt, b+48, int32(-2147483646), c6)
	a = m.M
	Fn6522(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c6
	if bp == 0 {
		c8 = c6
		c9 = 495
		da = 0
		goto aF
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fQ {
		goto aG
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = fR
	if fR != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
aG:
	mu = m.G5
	mv = m.G18
	mw = m.G17
	if bp == mu {
		goto cS
	}
	aw = mv
cT:
	fS = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fS {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = fS + 1
cU:
	mx = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	my = m.G12
	if mx == my {
		goto cV
	}
	fX = -2147483648
	c7 = 0
	bq = aj
	fY = b + 48 | 4
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c7
	mz = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ax
	if ax == 0 {
		f8 = aw
		goto cX
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fZ {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = fZ + 1
cY:
	f0 = m.Env.PyObject_Vectorcall(m, bq, fY, fX, ax)
	a = m.M
	Fn6522(m, c7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	f1 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < f1 {
		goto aH
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = f2
	if f2 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aH:
	f3 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < f3 {
		goto aI
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = f4
	if f4 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aI:
	f5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < f6 {
		goto aJ
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = f7
	if f7 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	if f0 != 0 {
		goto cQ
	}
	f8 = f5
cX:
	c8 = 0
	c9 = fN
	da = f8
	goto aF
cS:
	aw = mw
	goto cT
cV:
	cc = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	fT = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < fT {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = fT + 1
cZ:
	fU = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < fU {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = fU + 1
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cd
	fV = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fV {
		goto aK
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fW
	if fW != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aK:
	fX = 1
	c7 = cc
	bq = cd
	fY = b + 48
	goto cW
cs:
	mE = m.Env.PyObject_IsTrue(m, ak)
	a = m.M
	db = mE
	goto ct
cv:
	dc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mI = m.G10
	if dc == mI {
		goto V
	}
	mJ = m.G26
	if dc != mJ {
		goto c1
	}
	if c == br {
		l = c
		k = d
		goto d
	}
	goto V
c1:
	mK = m.G27
	if dc != mK {
		goto V
	}
	if c == br {
		l = c
		k = d
		goto d
	}
	mL = m.Env.PyUnicode_Equal(m, c, br)
	a = m.M
	gj = base.B2i32(mL != 0)
	goto cy
cw:
	mQ = m.Env.PyObject_IsTrue(m, al)
	a = m.M
	dd = mQ
	goto cx
q:
	bt = 448
	gV = 0
	nv = m.Env.PyObject_IsInstance(m, d, o)
	a = m.M
	switch nv + 1 {
	case 0:
		p = u
		x = c
		y = bt
		q = gV
		r = Y
		z = gV
		A = d
		B = N
		C = t
		D = J
		E = j
		F = o
		G = s
		H = n
		goto c
	case 1:
		goto c2
	default:
	}
c3:
	nQ = m.Env.PySet_Add(m, J, c)
	a = m.M
	if nQ != -1 {
		l = c
		k = d
		goto d
	}
	K = u
	L = 449
	goto e
cz:
	mU = m.Env.PyObject_GetAttr(m, d, gl)
	a = m.M
	aK = mU
	goto cA
cC:
	mZ = m.Env.PyObject_GetItem(m, l0, gp)
	a = m.M
	aL = mZ
	goto cD
cE:
	if gx != 1 {
		goto q
	}
	m2 = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[43])))
	m3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gA = *(*int32)(unsafe.Add(a, uint32(m3)+72))
	if gA == 0 {
		goto c4
	}
	m4 = m.T0[gA].(func(*base.Module, int32, int32) int32)(m, d, gz)
	a = m.M
	O = m4
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = O
	aY = 444
	if O == 0 {
		bP = aY
		bQ = aX
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = O
	gB = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gB {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = gB + 1
c6:
	gC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m6 = m.G16
	m7 = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[43])))
	if gC == m6 {
		goto c7
	}
	m8 = m.G35
	if gC != m8 {
		goto c8
	}
c7:
	m9 = Fn6700(m, l0, gD)
	a = m.M
	P = m9
c9:
	if P == 0 {
		bP = aY
		bQ = aX
		goto k
	}
	df = *(*int32)(unsafe.Add(a, uint32(P)+4))
	nb = m.G27
	if df != nb {
		goto da
	}
	gE = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gE {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = gE + 1
db:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
dc:
	gF = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gF {
		goto aL
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gG
	if gG != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aL:
	nn = m.G1
	no = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[45])))
	bs = Fn6667(m, b+104, no)
	a = m.M
	if bs == 0 {
		bP = aY
		bQ = aX
		goto k
	}
	dg = *(*int32)(unsafe.Add(a, uint32(b)+104))
	gH = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < gH {
		goto aM
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = gI
	if gI != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
aM:
	gJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gJ
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bs
	np = m.G1
	nq = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = O
	Z = m.Env.PyObject_VectorcallMethod(m, nq, b+48, int32(-2147483646), gJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Z
	gK = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gK {
		goto aN
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gL
	if gL != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	gM = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gM {
		goto aO
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = gN
	if gN != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
aO:
	gO = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gO {
		goto aP
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gP
	if gP != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aP:
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dh
	if Z == dh {
		v = aY
		w = dh
		goto b
	}
	nr = m.G18
	if Z == nr {
		goto aQ
	}
	ns = m.G17
	if Z == ns {
		goto aQ
	}
	nt = m.G5
	if Z != nt {
		goto dd
	}
aQ:
	nu = m.G18
	gS = base.B2i32(Z == nu)
de:
	gT = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gT {
		goto aR
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gU
	if gU != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if gS != 0 {
		l = c
		k = d
		goto d
	}
	goto q
c4:
	m5 = m.Env.PyObject_GetAttr(m, d, gz)
	a = m.M
	O = m5
	goto c5
c8:
	na = m.Env.PyObject_GetItem(m, l0, gD)
	a = m.M
	P = na
	goto c9
da:
	nc = m.G26
	if df != nc {
		goto df
	}
	nd = m.G26
	ne = *(*int32)(unsafe.Add(a, uint32(nd)+44))
	nf = m.T0[ne].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	ce = nf
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ce
	if ce != 0 {
		goto dc
	}
	e = 0
	f = aY
	g = P
	h = aX
	goto a
df:
	ng = m.G10
	if df == ng {
		nh = m.G10
		ni = *(*int32)(unsafe.Add(a, uint32(nh)+44))
		nj = m.T0[ni].(func(*base.Module, int32) int32)(m, P)
		a = m.M
		ce = nj
		goto aS
	}
	nk = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[52])))
	nm = m.Env.PyObject_Format(m, P, nl)
	a = m.M
	ce = nm
	goto aS
dd:
	gQ = 0
	gR = m.Env.PyObject_IsTrue(m, Z)
	a = m.M
	if gR < gQ {
		v = aY
		w = gQ
		goto b
	}
	gS = gR
	goto de
dg:
	g8 = 0
	nR = m.Env.PyObject_IsInstance(m, d, n)
	a = m.M
	switch nR + 1 {
	case 0:
		p = u
		x = c
		y = 451
		q = g8
		r = Y
		z = g8
		A = d
		B = N
		C = t
		D = J
		E = j
		F = o
		G = s
		H = n
		goto c
	case 1:
		goto dh
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	g9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g9 {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g9 + 1
di:
	ha = m.G1
	nS = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nS
	nT = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	aa = m.Env.PyObject_VectorcallMethod(m, nT, b+48, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aa
	hb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hb {
		goto aT
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hc
	if hc != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aT:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cf
	hd = 452
	if aa == cf {
		v = hd
		w = cf
		goto b
	}
	nU = m.G18
	if aa == nU {
		goto aU
	}
	nV = m.G17
	if aa == nV {
		goto aU
	}
	nW = m.G5
	if aa != nW {
		goto dj
	}
aU:
	nX = m.G18
	hg = base.B2i32(aa == nX)
dk:
	hh = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hh {
		goto aV
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hi
	if hi != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aV:
	hj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = hj
	if hg == hj {
		goto dl
	}
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bw
	aZ = 453
	nY = m.G1
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[36])))
	V = Fn6536(m, nZ)
	a = m.M
	if V == bw {
		K = bw
		L = aZ
		goto e
	}
	n0 = m.G1
	bx = m.Env.PyObject_Repr(m, c)
	a = m.M
	if bx != 0 {
		goto dm
	}
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dk
	e = dk
	f = 455
	g = V
	h = dk
	goto a
c2:
	nw = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[54])))
	nx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gX = *(*int32)(unsafe.Add(a, uint32(nx)+72))
	if gX == 0 {
		goto dn
	}
	ny = m.T0[gX].(func(*base.Module, int32, int32) int32)(m, d, gW)
	a = m.M
	am = ny
do:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = am
	if am == 0 {
		K = u
		L = bt
		goto e
	}
	nA = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[42])))
	nB = *(*int32)(unsafe.Add(a, uint32(am)+4))
	gZ = *(*int32)(unsafe.Add(a, uint32(nB)+72))
	if gZ == 0 {
		goto dp
	}
	nC = m.T0[gZ].(func(*base.Module, int32, int32) int32)(m, am, gY)
	a = m.M
	T = nC
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = T
	if T == 0 {
		K = u
		L = bt
		goto e
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < g0 {
		goto aW
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = g1
	if g1 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	nE = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[55])))
	nF = m.G5
	if bu != nF {
		goto dr
	}
	nG = m.G5
	if T != nG {
		goto r
	}
	bv = 1
s:
	g5 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < g5 {
		goto aX
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = g6
	if g6 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aX:
	g7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g7
	if bv == g7 {
		goto dg
	}
	goto c3
dn:
	nz = m.Env.PyObject_GetAttr(m, d, gW)
	a = m.M
	am = nz
	goto do
dp:
	nD = m.Env.PyObject_GetAttr(m, am, gY)
	a = m.M
	T = nD
	goto dq
ds:
	nP = m.Env.PyUnicode_Equal(m, T, bu)
	a = m.M
	bv = base.B2i32(nP != 0)
	goto s
r:
	an = m.Env.PyObject_RichCompare(m, T, bu, int32(2))
	a = m.M
	if an == 0 {
		K = u
		L = bt
		goto e
	}
	nK = m.G18
	if an == nK {
		goto aY
	}
	nL = m.G17
	if an == nL {
		goto aY
	}
	nM = m.G5
	if an != nM {
		goto dt
	}
aY:
	nN = m.G18
	dj = base.B2i32(an == nN)
du:
	g2 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < g2 {
		goto aZ
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = g3
	if g3 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aZ:
	g4 = 0
	if g4 <= dj {
		bv = dj
		goto s
	}
	v = bt
	w = g4
	goto b
dr:
	di = *(*int32)(unsafe.Add(a, uint32(T)+4))
	nH = m.G10
	if di == nH {
		goto r
	}
	nI = m.G26
	if di != nI {
		goto dv
	}
	if T != bu {
		goto r
	}
	bv = 1
	goto s
dv:
	nJ = m.G27
	if di != nJ {
		goto r
	}
	if T != bu {
		goto ds
	}
	bv = 1
	goto s
dt:
	nO = m.Env.PyObject_IsTrue(m, an)
	a = m.M
	dj = nO
	goto du
a0:
	pb = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	pc = m.G12
	if pb == pc {
		goto dw
	}
	bH = aC
	a6 = 0
	iX = c2
	iY = -2147483647
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a6
	iZ = 0
	ae = Fn6537(m, bH, iX, iY, iZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ae
	if a6 == iZ {
		goto X
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < i0 {
		goto X
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = i1
	if i1 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
X:
	i2 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < i2 {
		goto a1
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = i3
	if i3 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
a1:
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dI
	i4 = 458
	if ae == dI {
		v = i4
		w = dI
		goto b
	}
	pd = m.G18
	if ae == pd {
		goto a2
	}
	pe = m.G17
	if ae == pe {
		goto a2
	}
	pf = m.G5
	if ae != pf {
		goto dy
	}
a2:
	pg = m.G18
	i7 = base.B2i32(ae == pg)
dz:
	i8 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < i8 {
		goto a3
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = i9
	if i9 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
a3:
	ja = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ja
	if i7 == ja {
		goto dA
	}
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cv
	a7 = 459
	ph = m.G1
	pi = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[36])))
	R = Fn6536(m, pi)
	a = m.M
	if R == cv {
		K = cv
		L = a7
		goto e
	}
	pj = m.G1
	pk = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[56])))
	dJ = m.Env.PyNumber_Add(m, pk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dJ
	if dJ == 0 {
		goto aC
	}
	pl = m.G1
	bI = m.Env.PyObject_Repr(m, dJ)
	a = m.M
	if bI != 0 {
		goto dB
	}
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dK
	e = dK
	f = 461
	g = R
	h = dK
	goto a
dh:
	bz = 465
	ho = 0
	n9 = m.Env.PyObject_IsInstance(m, d, s)
	a = m.M
	switch n9 + 1 {
	case 0:
		p = u
		x = c
		y = bz
		q = ho
		r = Y
		z = ho
		A = d
		B = N
		C = t
		D = J
		E = j
		F = o
		G = s
		H = n
		goto c
	case 1:
		goto a4
	default:
	}
	hp = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[32])))
	do = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[57])))
	ob = *(*int32)(unsafe.Add(a, uint32(do)+12))
	bA = m.Env.X_PyDict_GetItem_KnownHash(m, oa, do, ob)
	a = m.M
	if bA == 0 {
		goto dC
	}
	hq = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hq {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = hq + 1
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bA
	ci = bA
dE:
	of = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	og = m.G12
	if of == og {
		goto dF
	}
	cj = -2147483647
	ck = c2
	ay = 0
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ay
	oh = *(*int32)(unsafe.Add(a, uint32(b)+104))
	hw = 0
	ab = Fn6537(m, oh, ck, cj, hw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ab
	if ay == hw {
		goto Z
	}
	hx = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < hx {
		goto Z
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = hy
	if hy != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
Z:
	du = *(*int32)(unsafe.Add(a, uint32(b)+104))
	hz = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < hz {
		goto a5
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = hA
	if hA != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
a5:
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dv
	if ab == dv {
		v = bz
		w = dv
		goto b
	}
	oi = m.G18
	if ab == oi {
		goto a6
	}
	oj = m.G17
	if ab == oj {
		goto a6
	}
	ok = m.G5
	if ab != ok {
		goto dG
	}
a6:
	ol = m.G18
	hD = base.B2i32(ab == ol)
dH:
	hE = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < hE {
		goto a7
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = hF
	if hF != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if hD != 0 {
		goto a4
	}
	hG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hG {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hG + 1
dI:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	hH = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = om
	dw = 0
	on = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[58])))
	oo = m.Env.PyObject_VectorcallMethod(m, on, b+48, int32(-2147483646), dw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = oo
	Fn6522(m, c)
	a = m.M
	hI = 466
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a0 == dw {
		K = dw
		L = hI
		goto e
	}
	op = m.G18
	if a0 == op {
		goto a8
	}
	oq = m.G17
	if a0 == oq {
		goto a8
	}
	or = m.G5
	if a0 != or {
		goto dJ
	}
a8:
	os = m.G18
	hL = base.B2i32(a0 == os)
dK:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cl = *(*int32)(unsafe.Add(a, uint32(bC)))
	if hL != 0 {
		goto dL
	}
	if 1073741823 < cl {
		goto a9
	}
	hM = cl + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = hM
	if hM != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	ot = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(ot)+uint32(_consts[59])))
	hN = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < hN {
		Q = dx
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = hN + 1
	ou = m.G1
	ov = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[59])))
	Q = ov
l:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a2
	cm = 467
	ow = m.G1
	ox = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[36])))
	W = Fn6536(m, ox)
	a = m.M
	if W != 0 {
		goto dM
	}
	e = a2
	f = cm
	g = 0
	h = Q
	goto a
dj:
	he = 0
	hf = m.Env.PyObject_IsTrue(m, aa)
	a = m.M
	if hf < he {
		bP = hd
		bQ = he
		goto k
	}
	hg = hf
	goto dk
dl:
	hk = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[32])))
	dm = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[57])))
	n5 = *(*int32)(unsafe.Add(a, uint32(dm)+12))
	by = m.Env.X_PyDict_GetItem_KnownHash(m, n4, dm, n5)
	a = m.M
	if by == 0 {
		goto dN
	}
	hl = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < hl {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = hl + 1
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = by
	aC = by
	goto a0
dm:
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[52])))
	n2 = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	n3 = m.G27
	if n2 == n3 {
		*(*int32)(unsafe.Add(a, uint32(b)+112)) = bx
		aO = bx
		goto aB
	}
	dl = Fn6704(m, bx, n1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dl
	if dl != 0 {
		aO = dl
		goto aB
	}
	e = bw
	f = 455
	g = V
	h = 0
	goto a
dN:
	hm = m.Env.PyErr_Occurred(m)
	a = m.M
	if hm == 0 {
		goto ba
	}
	n6 = m.G22
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	n8 = m.Env.PyErr_GivenExceptionMatches(m, hm, n7)
	a = m.M
	if n8 != 0 {
		goto dP
	}
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cg
	e = cg
	f = 458
	g = cg
	h = cg
	goto a
ba:
	dn = Fn6549(m, dm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dn
	if dn != 0 {
		aC = dn
		goto a0
	}
	hn = 0
	e = hn
	f = 458
	g = cf
	h = hn
	goto a
dP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ba
bb:
	e = a2
	f = 469
	g = W
	h = Q
	goto a
bc:
	dD = m.G1
	o0 = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o0
	o1 = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o1
	o2 = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o2
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ao
	iu = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aM
	o3 = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	o4 = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	iv = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	iw = 25
	ix = 31
	iy = 2
	iz = 7
	a4 = Fn6649(m, b+48, 5, o3+o4+75, iv<<(uint(iw)%32)>>(uint(ix)%32)+int32(uint32(iv)>>(uint(iy)%32))&iz|(iu<<(uint(iw)%32)>>(uint(ix)%32)+int32(uint32(iu)>>(uint(iy)%32))&iz))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a4
	if a4 != 0 {
		goto dQ
	}
	e = ao
	f = 468
	g = W
	h = Q
	goto a
a4:
	hR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hR {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hR + 1
dR:
	hS = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = oG
	oH = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	ac = m.Env.PyObject_VectorcallMethod(m, oH, b+48, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ac
	hT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hT {
		goto bd
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hU
	if hU != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bd:
	hV = 472
	if ac == 0 {
		K = u
		L = hV
		goto e
	}
	oI = m.G18
	if ac == oI {
		goto be
	}
	oJ = m.G17
	if ac == oJ {
		goto be
	}
	oK = m.G5
	if ac != oK {
		goto dS
	}
be:
	oL = m.G18
	hY = base.B2i32(ac == oL)
dT:
	hZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < hZ {
		goto bf
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = h0
	if h0 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if hY != 0 {
		l = c
		k = d
		goto d
	}
	h1 = m.G1
	oM = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[32])))
	dz = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[61])))
	oN = *(*int32)(unsafe.Add(a, uint32(dz)+12))
	bE = m.Env.X_PyDict_GetItem_KnownHash(m, oM, dz, oN)
	a = m.M
	if bE == 0 {
		goto dU
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < h2 {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = h2 + 1
dV:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bE
	az = bE
dW:
	oR = *(*int32)(unsafe.Add(a, uint32(az)+4))
	oS = m.G12
	if oR == oS {
		goto dX
	}
	bF = az
	a3 = 0
	ib = c2
	ic = -2147483647
dY:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a3
	id = 0
	ad = Fn6537(m, bF, ib, ic, id)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ad
	if a3 == id {
		goto aa
	}
	ie = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ie {
		goto aa
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = ig
	if ig != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aa:
	ih = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < ih {
		goto bg
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = ii
	if ii != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
bg:
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cp
	ij = 474
	if ad == cp {
		v = ij
		w = cp
		goto b
	}
	oT = m.G18
	if ad == oT {
		goto bh
	}
	oU = m.G17
	if ad == oU {
		goto bh
	}
	oV = m.G5
	if ad != oV {
		goto dZ
	}
bh:
	oW = m.G18
	im = base.B2i32(ad == oW)
d0:
	in = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < in {
		goto bi
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = io
	if io != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bi:
	ip = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ip
	if im == ip {
		goto d1
	}
	iq = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cq = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if iq <= cq {
		goto bj
	}
	if cq <= iq>>1 {
		goto bj
	}
	ir = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ir {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ir + 1
d2:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = cq + 1
	oX = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(oX+cq<<2))) = c
	l = c
	k = d
	goto d
dC:
	hr = m.Env.PyErr_Occurred(m)
	a = m.M
	if hr == 0 {
		goto bk
	}
	oc = m.G22
	od = *(*int32)(unsafe.Add(a, uint32(oc)))
	oe = m.Env.PyErr_GivenExceptionMatches(m, hr, od)
	a = m.M
	if oe != 0 {
		goto d3
	}
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ch
	e = ch
	f = bz
	g = ch
	h = ch
	goto a
bk:
	dp = Fn6549(m, do)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dp
	if dp == 0 {
		K = u
		L = bz
		goto e
	}
	ci = dp
	goto dE
d3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bk
dF:
	dq = *(*int32)(unsafe.Add(a, uint32(ci)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	hs = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < hs {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = hs + 1
d4:
	ht = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < ht {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = ht + 1
d5:
	dr = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dq
	ds = 2
	dt = b + 48
	hu = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < hu {
		cj = ds
		ck = dt
		ay = bB
		goto Y
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = hv
	if hv != 0 {
		cj = ds
		ck = dt
		ay = bB
		goto Y
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
	cj = ds
	ck = dt
	ay = bB
	goto Y
dG:
	hB = 0
	hC = m.Env.PyObject_IsTrue(m, ab)
	a = m.M
	if hC < hB {
		v = bz
		w = hB
		goto b
	}
	hD = hC
	goto dH
dJ:
	hJ = 0
	hK = m.Env.PyObject_IsTrue(m, a0)
	a = m.M
	if hK < hJ {
		K = hJ
		L = hI
		goto e
	}
	hL = hK
	goto dK
dL:
	if 1073741823 < cl {
		Q = bC
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = cl + 1
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	hO = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < hO {
		Q = a1
		goto l
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = hP
	if hP != 0 {
		Q = a1
		goto l
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	Q = a1
	goto l
dM:
	oy = m.G1
	cn = m.Env.PyObject_Repr(m, Q)
	a = m.M
	if cn == 0 {
		goto bb
	}
	oz = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[52])))
	oA = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	oB = m.G27
	if oA == oB {
		ao = cn
		goto d6
	}
	hQ = Fn6704(m, cn, oz)
	a = m.M
	if hQ == 0 {
		goto bb
	}
	ao = hQ
d6:
	oC = m.G1
	bD = m.Env.PyObject_Repr(m, c)
	a = m.M
	if bD != 0 {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
d8:
	e = ao
	f = 469
	g = W
	h = Q
	goto a
d7:
	oD = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[52])))
	oE = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	oF = m.G27
	if oE == oF {
		*(*int32)(unsafe.Add(a, uint32(b)+112)) = bD
		aM = bD
		goto bc
	}
	dy = Fn6704(m, bD, oD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dy
	if dy != 0 {
		aM = dy
		goto bc
	}
	goto d8
dS:
	hW = 0
	hX = m.Env.PyObject_IsTrue(m, ac)
	a = m.M
	if hX < hW {
		v = hV
		w = hW
		goto b
	}
	hY = hX
	goto dT
dU:
	h3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h3 == 0 {
		goto bl
	}
	oO = m.G22
	oP = *(*int32)(unsafe.Add(a, uint32(oO)))
	oQ = m.Env.PyErr_GivenExceptionMatches(m, h3, oP)
	a = m.M
	if oQ != 0 {
		goto d9
	}
	h4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = h4
	h5 = h4
ea:
	h6 = 0
	e = h5
	f = 474
	g = h6
	h = h6
	goto a
bl:
	dA = Fn6549(m, dz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dA
	if dA != 0 {
		az = dA
		goto dW
	}
	h5 = u
	goto ea
d9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bl
dX:
	co = *(*int32)(unsafe.Add(a, uint32(az)+8))
	dB = *(*int32)(unsafe.Add(a, uint32(az)+12))
	h7 = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < h7 {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = h7 + 1
eb:
	h8 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < h8 {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = h8 + 1
ec:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = co
	h9 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < h9 {
		goto bm
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ia
	if ia != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bm:
	bF = co
	a3 = dB
	ib = b + 48
	ic = 2
	goto dY
dZ:
	ik = 0
	il = m.Env.PyObject_IsTrue(m, ad)
	a = m.M
	if il < ik {
		bP = ij
		bQ = ik
		goto k
	}
	im = il
	goto d0
d1:
	dC = 0
	is = m.Env.PySequence_Contains(m, l2, c)
	a = m.M
	if dC <= is {
		goto ed
	}
	it = 0
	e = it
	f = 478
	g = dC
	h = it
	goto a
bj:
	oY = m.Env.PyList_Append(m, t, c)
	a = m.M
	if oY != -1 {
		l = c
		k = d
		goto d
	}
	v = 477
	w = cp
	goto b
ed:
	if is == 1 {
		l = c
		k = d
		goto d
	}
	oZ = Fn6705(m, N, c)
	a = m.M
	if oZ != -1 {
		l = c
		k = d
		goto d
	}
	v = 483
	w = dC
	goto b
dQ:
	iA = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < iA {
		goto bn
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = iB
	if iB != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bn:
	iC = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < iC {
		goto bo
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = iD
	if iD != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bo:
	o5 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	o6 = m.G12
	if o5 == o6 {
		goto ee
	}
	cr = -2147483647
	aA = W
	cs = c1
ab:
	o7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = o7
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a4
	o8 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = o8
	o9 = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aB
	if aB != 0 {
		goto ef
	}
	e = a2
	f = cm
	g = aA
	h = Q
	goto a
ee:
	dE = *(*int32)(unsafe.Add(a, uint32(W)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dE
	bG = *(*int32)(unsafe.Add(a, uint32(W)+8))
	iE = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < iE {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(dE))) = iE + 1
eg:
	iF = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < iF {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = iF + 1
eh:
	dF = 2
	dG = b + 92
	iG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < iG {
		cr = dF
		aA = bG
		cs = dG
		goto ab
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = iH
	if iH != 0 {
		cr = dF
		aA = bG
		cs = dG
		goto ab
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	cr = dF
	aA = bG
	cs = dG
	goto ab
ef:
	iI = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < iI {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = iI + 1
ei:
	a5 = m.Env.PyObject_Vectorcall(m, aA, cs, cr, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a5
	pa = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn6522(m, pa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	iJ = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < iJ {
		goto bp
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = iK
	if iK != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	iL = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < iL {
		goto bq
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = iM
	if iM != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bq:
	iN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = iN
	iO = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < iO {
		goto br
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = iP
	if iP != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
br:
	if a5 == 0 {
		e = a2
		f = cm
		g = iN
		h = Q
		goto a
	}
	ct = 0
	Fn6579(m, a5, ct, ct, ct)
	a = m.M
	iQ = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < iQ {
		goto bs
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = iR
	if iR != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bs:
	iS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = iS
	e = ct
	f = cm
	g = iS
	h = Q
	goto a
dw:
	cu = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	dH = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	iT = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < iT {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = iT + 1
ej:
	iU = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < iU {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = iU + 1
ek:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cu
	iV = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < iV {
		goto bt
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = iW
	if iW != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bt:
	bH = cu
	a6 = dH
	iX = b + 48
	iY = 2
	goto dx
dy:
	i5 = 0
	i6 = m.Env.PyObject_IsTrue(m, ae)
	a = m.M
	if i6 < i5 {
		v = i4
		w = i5
		goto b
	}
	i7 = i6
	goto dz
bu:
	goto cJ
dA:
	jg = 0
	pt = m.Env.PyDict_SetItem(m, j, c, d)
	a = m.M
	if jg <= pt {
		l = c
		k = d
		goto d
	}
	v = 464
	w = jg
	goto b
dB:
	pm = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[52])))
	pn = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	po = m.G27
	if pn != po {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bI
	aN = bI
em:
	dM = *(*int32)(unsafe.Add(a, uint32(b)+104))
	jb = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < jb {
		goto bv
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = jc
	if jc != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
bv:
	jd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = jd
	pp = m.G1
	bJ = m.Env.PyObject_Repr(m, c)
	a = m.M
	if bJ != 0 {
		goto en
	}
	je = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = je
	e = jd
	f = 461
	g = R
	h = je
	goto a
el:
	dL = Fn6704(m, bI, pm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dL
	if dL == 0 {
		goto aC
	}
	aN = dL
	goto em
en:
	pq = *(*int32)(unsafe.Add(a, uint32(pp)+uint32(_consts[52])))
	pr = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	ps = m.G27
	if pr == ps {
		*(*int32)(unsafe.Add(a, uint32(b)+104)) = bJ
		cw = bJ
		goto bu
	}
	dN = Fn6704(m, bJ, pq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dN
	if dN != 0 {
		cw = dN
		goto bu
	}
	jf = 0
	e = jf
	f = 461
	g = R
	h = jf
	goto a
cK:
	jo = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < jo {
		goto bw
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = jp
	if jp != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bw:
	jq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = jq
	dP = *(*int32)(unsafe.Add(a, uint32(b)+104))
	jr = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < jr {
		goto bx
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = js
	if js != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	pz = *(*int32)(unsafe.Add(a, uint32(R)+4))
	pA = m.G12
	if pz == pA {
		goto eo
	}
	cx = -2147483647
	bL = jq
	aD = R
	cy = c1
ac:
	pB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = pB
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bL
	pC = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bM
	if bM != 0 {
		goto ep
	}
	e = a8
	f = a7
	g = aD
	h = 0
	goto a
eo:
	a9 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a9
	bK = *(*int32)(unsafe.Add(a, uint32(R)+8))
	jt = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < jt {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = jt + 1
eq:
	ju = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < ju {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = ju + 1
er:
	dQ = 2
	dR = b + 92
	jv = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < jv {
		cx = dQ
		bL = a9
		aD = bK
		cy = dR
		goto ac
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = jw
	if jw != 0 {
		cx = dQ
		bL = a9
		aD = bK
		cy = dR
		goto ac
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	cx = dQ
	bL = a9
	aD = bK
	cy = dR
	goto ac
ep:
	jx = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < jx {
		jy = bM
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = jx + 1
	pD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	jy = pD
es:
	ba = m.Env.PyObject_Vectorcall(m, aD, cy, cx, jy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ba
	Fn6522(m, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	jz = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < jz {
		goto by
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = jA
	if jA != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
by:
	dS = *(*int32)(unsafe.Add(a, uint32(b)+104))
	jB = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < jB {
		goto bz
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = jC
	if jC != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
bz:
	jD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = jD
	jE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < jE {
		goto bA
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = jF
	if jF != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bA:
	if ba == 0 {
		e = jD
		f = a7
		g = 0
		h = 0
		goto a
	}
	bb = 0
	Fn6579(m, ba, bb, bb, bb)
	a = m.M
	jG = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < jG {
		aP = bb
		bf = a7
		goto i
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = jH
	if jH != 0 {
		aP = bb
		bf = a7
		goto i
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	aP = bb
	bf = a7
	goto i
cI:
	jL = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < jL {
		goto bB
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = jM
	if jM != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bB:
	pH = *(*int32)(unsafe.Add(a, uint32(V)+4))
	pI = m.G12
	if pH == pI {
		goto et
	}
	cz = -2147483647
	bO = 0
	aE = V
	cA = c1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bO
	pJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = pJ
	pK = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = pK
	pL = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aF
	if aF != 0 {
		goto eu
	}
	jR = 0
	e = jR
	f = aZ
	g = aE
	h = jR
	goto a
et:
	bc = *(*int32)(unsafe.Add(a, uint32(V)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bc
	bN = *(*int32)(unsafe.Add(a, uint32(V)+8))
	jN = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < jN {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = jN + 1
ev:
	jO = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < jO {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = jO + 1
ew:
	dT = 2
	dU = b + 92
	jP = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < jP {
		cz = dT
		bO = bc
		aE = bN
		cA = dU
		goto ad
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = jQ
	if jQ != 0 {
		cz = dT
		bO = bc
		aE = bN
		cA = dU
		goto ad
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	cz = dT
	bO = bc
	aE = bN
	cA = dU
	goto ad
eu:
	jS = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < jS {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = jS + 1
ex:
	bd = m.Env.PyObject_Vectorcall(m, aE, cA, cz, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bd
	Fn6522(m, bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	dV = *(*int32)(unsafe.Add(a, uint32(b)+104))
	jT = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < jT {
		goto bC
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = jU
	if jU != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	jV = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < jV {
		goto bD
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = jW
	if jW != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bD:
	jX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = jX
	jY = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < jY {
		goto bE
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = jZ
	if jZ != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
bE:
	if bd != 0 {
		goto cH
	}
	v = aZ
	w = jX
	goto b
}
func Fn9101(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	dQ = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[62])))
	gf = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < gf {
		E = dQ
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(dQ))) = gf + 1
	or = m.G1
	os = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[62])))
	E = os
cc:
	ot = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(ot)+uint32(_consts[63])))
	gg = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < gg {
		F = dR
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(dR))) = gg + 1
	ou = m.G1
	ov = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[63])))
	F = ov
cd:
	ow = m.G18
	if l2 == ow {
		goto al
	}
	ox = m.G17
	if l2 == ox {
		goto al
	}
	oy = m.G5
	if l2 != oy {
		goto ce
	}
al:
	oz = m.G18
	gj = base.B2i32(l2 == oz)
cf:
	if gj == 0 {
		goto cg
	}
	gk = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[64])))
	gl = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741824 <= gl {
		e = dS
		goto am
	}
	gp = gl
	gq = gk + 1035028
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
	oF = *(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[65])))
	G = oF
ci:
	gs = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gs {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = gs + 1
cj:
	b4 = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = oG
	oH = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = oH
	oI = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = oI
	oJ = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[69])))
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
	gw = Fn8938(m, b+48, b5, oK+oL+oM+16, gu<<(uint(dU)%32)>>(uint(dV)%32)+int32(uint32(gu)>>(uint(dW)%32))&b5|(gt<<(uint(dU)%32)>>(uint(dV)%32)+int32(uint32(gt)>>(uint(dW)%32))&b5)|(gv<<(uint(dU)%32)>>(uint(dV)%32)+int32(uint32(gv)>>(uint(dW)%32))&b5))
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
	Fn8765(m, n4+47028, f7, n4+3787)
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
	uC = *(*int32)(unsafe.Add(a, uint32(uB)+uint32(_consts[70])))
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
	uF = *(*int32)(unsafe.Add(a, uint32(uE)+uint32(_consts[65])))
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
	uH = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = uH
	uI = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[67])))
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
	cO = Fn8938(m, b+16, 4, uJ+uK+11, mK<<(uint(mL)%32)>>(uint(mM)%32)+int32(uint32(mK)>>(uint(mN)%32))&mO|(mJ<<(uint(mL)%32)>>(uint(mM)%32)+int32(uint32(mJ)>>(uint(mN)%32))&mO))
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
	tb = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[71])))
	fm = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[72])))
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
	fo = *(*int32)(unsafe.Add(a, uint32(tg)+uint32(_consts[73])))
	ll = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < ll {
		lm = fo
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(fo))) = ll + 1
	th = m.G1
	ti = *(*int32)(unsafe.Add(a, uint32(th)+uint32(_consts[73])))
	lm = ti
cw:
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = lm
	tj = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(tj)+uint32(_consts[74])))
	ln = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < ln {
		lo = fp
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(fp))) = ln + 1
	tk = m.G1
	tl = *(*int32)(unsafe.Add(a, uint32(tk)+uint32(_consts[74])))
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
	to = m.Env.Py_EnterRecursiveCall(m, tn+12782)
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
	sl = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[71])))
	e3 = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[72])))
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
	sr = m.G12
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
	ss = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ss
	st = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = st
	x = Fn8758(m, bL, kD, kE)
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
	sj = m.G20
	sk = *(*int32)(unsafe.Add(a, uint32(sj)))
	m.Env.PyErr_SetString(m, sk, si+51519)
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
	qt = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[71])))
	er = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[72])))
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
	qz = m.G12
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
	qA = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = qA
	qB = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = qB
	r = Fn8758(m, bq, il, im)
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
	qC = m.G27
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
	qQ = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[76])))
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
	pA = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pA
	pB = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = pB
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	ea = 0
	pC = *(*int32)(unsafe.Add(a, uint32(H)+8))
	hp = *(*int32)(unsafe.Add(a, uint32(H)+16))
	z = Fn8938(m, b+48, 3, pC+4, hp<<25>>31+int32(uint32(hp)>>2)&7)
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
	dX = Fn9102(m, l0, l1)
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
	dT = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[78])))
	gn = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < gn {
		e = dT
		goto am
	}
	gp = gn
	gq = gm + 1034076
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
	oX = m.G18
	if l0 == oX {
		goto cS
	}
	oY = m.G17
	if l0 != oY {
		goto cT
	}
cS:
	oZ = m.G18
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
	gE = Fn9001(m, dX, a2)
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
	gP = Fn9103(m, l1, l0)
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
	oS = m.G18
	if f == oS {
		goto a2
	}
	oT = m.G17
	if f == oT {
		goto a2
	}
	oU = m.G5
	if f != oU {
		goto c2
	}
a2:
	oV = m.G18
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
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[79])))
	if o1 == 0 {
		goto a3
	}
	o2 = m.G5
	if l1 != o2 {
		goto a3
	}
	ca = 0
	o3 = m.G57
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)))
	Fn8800(m, o4, ca, ca, ca)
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
	o5 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[71])))
	d2 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[72])))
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
	d4 = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[73])))
	g5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < g5 {
		g6 = d4
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(d4))) = g5 + 1
	pb = m.G1
	pc = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[73])))
	g6 = pc
c6:
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = g6
	pd = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[74])))
	g7 = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < g7 {
		g8 = d5
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(d5))) = g7 + 1
	pe = m.G1
	pf = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[74])))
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
	pi = m.Env.Py_EnterRecursiveCall(m, ph+12782)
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
	pl = m.G20
	pm = *(*int32)(unsafe.Add(a, uint32(pl)))
	m.Env.PyErr_SetString(m, pm, pk+51519)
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
	o7 = m.G22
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
	g4 = Fn8768(m, d2)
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
	pn = m.G27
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
	po = m.G26
	if d8 != po {
		goto dd
	}
	pp = m.G26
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
	ps = m.G10
	if d8 == ps {
		pt = m.G10
		pu = *(*int32)(unsafe.Add(a, uint32(pt)+44))
		pv = m.T0[pu].(func(*base.Module, int32) int32)(m, q)
		a = m.M
		cc = pv
		goto a8
	}
	pw = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[80])))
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
	pD = m.G18
	if l1 == pD {
		goto ba
	}
	pE = m.G17
	if l1 == pE {
		goto ba
	}
	pF = m.G5
	if l1 != pF {
		goto de
	}
ba:
	pG = m.G18
	hu = base.B2i32(l1 == pG)
df:
	if hu == 0 {
		goto dg
	}
	hv = m.G1
	pH = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[71])))
	eb = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[72])))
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
	ee = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[73])))
	hz = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < hz {
		ef = ec
		hA = ee
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(ee))) = hz + 1
	pN = m.G1
	pO = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[73])))
	pP = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ef = pP
	hA = pO
di:
	*(*int32)(unsafe.Add(a, uint32(ef)+16)) = hA
	pQ = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[75])))
	hB = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < hB {
		bm = ef
		hC = eg
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(eg))) = hB + 1
	pR = m.G1
	pS = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[75])))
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
	pW = m.Env.Py_EnterRecursiveCall(m, pV+12782)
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
	pZ = m.G20
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)))
	m.Env.PyErr_SetString(m, p0, pY+51519)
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
	qj = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = qj
	qk = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = qk
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	ql = *(*int32)(unsafe.Add(a, uint32(z)+8))
	hW = *(*int32)(unsafe.Add(a, uint32(z)+16))
	cg = Fn8938(m, b+48, 3, ql+11, hW<<25>>31+int32(uint32(hW)>>2)&7)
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
	qg = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = qg
	qh = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = qh
	qi = *(*int32)(unsafe.Add(a, uint32(el)+8))
	hR = *(*int32)(unsafe.Add(a, uint32(el)+16))
	hS = Fn8938(m, b+48, 3, qi+4, hR<<25>>31+int32(uint32(hR)>>2)&7)
	a = m.M
	if hS != 0 {
		goto dp
	}
	eo = ed
	ep = 0
	goto aa
dg:
	qd = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(qd)+uint32(_consts[82])))
	hN = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < hN {
		W = ek
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ek))) = hN + 1
	qe = m.G1
	qf = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[82])))
	W = qf
	goto ab
dh:
	hx = m.Env.PyErr_Occurred(m)
	a = m.M
	if hx == 0 {
		goto dq
	}
	pJ = m.G22
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)))
	pL = m.Env.PyErr_GivenExceptionMatches(m, hx, pK)
	a = m.M
	if pL == 0 {
		goto bd
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dq:
	hy = Fn8768(m, eb)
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
	p1 = m.G27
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
	p2 = m.G26
	if ej != p2 {
		goto dt
	}
	p3 = m.G26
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
	p6 = m.G10
	if ej == p6 {
		p7 = m.G10
		p8 = *(*int32)(unsafe.Add(a, uint32(p7)+44))
		p9 = m.T0[p8].(func(*base.Module, int32) int32)(m, A)
		a = m.M
		ce = p9
		goto bi
	}
	qa = m.G1
	qb = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[80])))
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
	qo = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[65])))
	ag = qo
du:
	hX = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hX {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = hX + 1
dv:
	qp = m.G1
	qq = *(*int32)(unsafe.Add(a, uint32(qp)+uint32(_consts[83])))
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
	qW = *(*int32)(unsafe.Add(a, uint32(qV)+uint32(_consts[65])))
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
	qY = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[84])))
	Y = Fn8935(m, b+44, qY)
	a = m.M
	if Y != 0 {
		goto dy
	}
	bI = iz
	bJ = 0
	goto g
cG:
	qR = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(qR)+uint32(_consts[85])))
	ix = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < ix {
		l = ey
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(ey))) = ix + 1
	qS = m.G1
	qT = *(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[85])))
	l = qT
	goto i
cH:
	ie = m.Env.PyErr_Occurred(m)
	a = m.M
	if ie == 0 {
		goto dz
	}
	qv = m.G22
	qw = *(*int32)(unsafe.Add(a, uint32(qv)))
	qx = m.Env.PyErr_GivenExceptionMatches(m, ie, qw)
	a = m.M
	if qx == 0 {
		goto aK
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dz:
	ig = Fn8768(m, er)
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
	qD = m.G26
	if ev != qD {
		goto dC
	}
	qE = m.G26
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
	qH = m.G10
	if ev == qH {
		qI = m.G10
		qJ = *(*int32)(unsafe.Add(a, uint32(qI)+44))
		qK = m.T0[qJ].(func(*base.Module, int32) int32)(m, r)
		a = m.M
		ck = qK
		goto bp
	}
	qL = m.G1
	qM = *(*int32)(unsafe.Add(a, uint32(qL)+uint32(_consts[80])))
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
	q1 = m.G46
	ar = Fn8758(m, q1, b+52, -2147483647)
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
	q3 = m.G25
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)))
	q5 = Fn8789(m, iL, q4)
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
	Fn8733(m, ai)
	a = m.M
	q6 = m.G18
	bu = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if q6 == bu {
		goto bv
	}
	q7 = m.G17
	if bu == q7 {
		goto bv
	}
	q8 = m.G5
	if bu != q8 {
		goto dK
	}
bv:
	q9 = m.G18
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
	ra = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[71])))
	eC = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[72])))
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
	eE = *(*int32)(unsafe.Add(a, uint32(rf)+uint32(_consts[73])))
	iU = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < iU {
		iV = eE
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(eE))) = iU + 1
	rg = m.G1
	rh = *(*int32)(unsafe.Add(a, uint32(rg)+uint32(_consts[73])))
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
	rk = m.Env.Py_EnterRecursiveCall(m, rj+12782)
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
	rc = m.G22
	rd = *(*int32)(unsafe.Add(a, uint32(rc)))
	re = m.Env.PyErr_GivenExceptionMatches(m, iS, rd)
	a = m.M
	if re == 0 {
		goto aN
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dU:
	iT = Fn8768(m, eC)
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
	rm = m.G27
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
	rz = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[71])))
	eJ = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[72])))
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
	eK = Fn9102(m, l0, k)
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
	rn = m.G26
	if eH != rn {
		goto dZ
	}
	ro = m.G26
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
	rr = m.G10
	if eH == rr {
		rs = m.G10
		rt = *(*int32)(unsafe.Add(a, uint32(rs)+44))
		ru = m.T0[rt].(func(*base.Module, int32) int32)(m, u)
		a = m.M
		cq = ru
		goto bD
	}
	rv = m.G1
	rw = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[80])))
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
	rB = m.G22
	rC = *(*int32)(unsafe.Add(a, uint32(rB)))
	rD = m.Env.PyErr_GivenExceptionMatches(m, jb, rC)
	a = m.M
	if rD == 0 {
		goto aQ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d1:
	jc = Fn8768(m, eJ)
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
	eL = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[73])))
	je = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < je {
		jf = eL
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(eL))) = je + 1
	rF = m.G1
	rG = *(*int32)(unsafe.Add(a, uint32(rF)+uint32(_consts[73])))
	jf = rG
d2:
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = jf
	rH = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(rH)+uint32(_consts[75])))
	jg = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < jg {
		jh = eM
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(eM))) = jg + 1
	rI = m.G1
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[75])))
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
	rM = m.Env.Py_EnterRecursiveCall(m, rL+12782)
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
	rO = m.G27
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
	jt = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jt
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jt
	r1 = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[77])))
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
	as = Fn8938(m, b+48, 5, r2+r3+6, jv<<(uint(jw)%32)>>(uint(jx)%32)+int32(uint32(jv)>>(uint(jy)%32))&jz|(ju<<(uint(jw)%32)>>(uint(jx)%32)+int32(uint32(ju)>>(uint(jy)%32))&jz))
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
	rP = m.G26
	if eO != rP {
		goto d8
	}
	rQ = m.G26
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
	rT = m.G10
	if eO == rT {
		rU = m.G10
		rV = *(*int32)(unsafe.Add(a, uint32(rU)+44))
		rW = m.T0[rV].(func(*base.Module, int32) int32)(m, w)
		a = m.M
		cs = rW
		goto bI
	}
	rX = m.G1
	rY = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[80])))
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
	sc = m.G14
	if jW == sc {
		goto bL
	}
	sd = m.G5
	if cw == sd {
		goto bL
	}
	jX = m.G1
	se = *(*int32)(unsafe.Add(a, uint32(jW)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = jX + 7201
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = se
	sf = m.G15
	sg = *(*int32)(unsafe.Add(a, uint32(sf)))
	sh = m.Env.PyErr_Format(m, sg, jX+27530, b)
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
	eT = *(*int32)(unsafe.Add(a, uint32(r6)+uint32(_consts[86])))
	jO = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < jO {
		jP = eS
		jQ = eT
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(eT))) = jO + 1
	r7 = m.G1
	r8 = *(*int32)(unsafe.Add(a, uint32(r7)+uint32(_consts[86])))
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
	sM = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[71])))
	fb = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[72])))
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
	sS = m.G12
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
	sT = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = sT
	sU = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = sU
	sV = Fn8758(m, bN, kZ, k0)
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
	sW = m.G27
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
	ta = *(*int32)(unsafe.Add(a, uint32(s9)+uint32(_consts[76])))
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
	fa = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[85])))
	kP = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < kP {
		g = fa
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(fa))) = kP + 1
	sK = m.G1
	sL = *(*int32)(unsafe.Add(a, uint32(sK)+uint32(_consts[85])))
	g = sL
	goto j
cC:
	kx = m.Env.PyErr_Occurred(m)
	a = m.M
	if kx == 0 {
		goto ej
	}
	sn = m.G22
	so = *(*int32)(unsafe.Add(a, uint32(sn)))
	sp = m.Env.PyErr_GivenExceptionMatches(m, kx, so)
	a = m.M
	if sp == 0 {
		goto aw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ej:
	ky = Fn8768(m, e3)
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
	su = m.G27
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
	sI = *(*int32)(unsafe.Add(a, uint32(sH)+uint32(_consts[76])))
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
	sv = m.G26
	if e8 != sv {
		goto ep
	}
	sw = m.G26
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
	sz = m.G10
	if e8 == sz {
		sA = m.G10
		sB = *(*int32)(unsafe.Add(a, uint32(sA)+44))
		sC = m.T0[sB].(func(*base.Module, int32) int32)(m, x)
		a = m.M
		cB = sC
		goto bS
	}
	sD = m.G1
	sE = *(*int32)(unsafe.Add(a, uint32(sD)+uint32(_consts[80])))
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
	sO = m.G22
	sP = *(*int32)(unsafe.Add(a, uint32(sO)))
	sQ = m.Env.PyErr_GivenExceptionMatches(m, kT, sP)
	a = m.M
	if sQ == 0 {
		goto ax
	}
	m.Env.PyErr_Clear(m)
	a = m.M
er:
	kU = Fn8768(m, fb)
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
	sY = m.G26
	if fe == sY {
		sZ = m.G26
		s0 = *(*int32)(unsafe.Add(a, uint32(sZ)+44))
		s1 = m.T0[s0].(func(*base.Module, int32) int32)(m, ak)
		a = m.M
		bO = s1
		goto ah
	}
	s2 = m.G10
	if fe == s2 {
		s3 = m.G10
		s4 = *(*int32)(unsafe.Add(a, uint32(s3)+44))
		s5 = m.T0[s4].(func(*base.Module, int32) int32)(m, ak)
		a = m.M
		bO = s5
		goto ah
	}
	s6 = m.G1
	s7 = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[80])))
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
	tt = m.G27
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
	tG = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = tG
	tH = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = tH
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	lD = 0
	tI = *(*int32)(unsafe.Add(a, uint32(J)+8))
	lE = *(*int32)(unsafe.Add(a, uint32(J)+16))
	o = Fn8938(m, b+48, 3, tI+4, lE<<25>>31+int32(uint32(lE)>>2)&7)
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
	tr = m.G20
	ts = *(*int32)(unsafe.Add(a, uint32(tr)))
	m.Env.PyErr_SetString(m, ts, tq+51519)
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
	td = m.G22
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
	lk = Fn8768(m, fm)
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
	tu = m.G26
	if fu != tu {
		goto ey
	}
	tv = m.G26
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
	ty = m.G10
	if fu == ty {
		tz = m.G10
		tA = *(*int32)(unsafe.Add(a, uint32(tz)+44))
		tB = m.T0[tA].(func(*base.Module, int32) int32)(m, y)
		a = m.M
		cF = tB
		goto bZ
	}
	tC = m.G1
	tD = *(*int32)(unsafe.Add(a, uint32(tC)+uint32(_consts[80])))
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
	tJ = m.G18
	if d == tJ {
		goto eA
	}
	tK = m.G17
	if d != tK {
		goto eB
	}
eA:
	tL = m.G18
	lK = base.B2i32(d == tL)
eC:
	if lK == 0 {
		goto eD
	}
	lL = m.G1
	tM = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[71])))
	fw = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[72])))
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
	fz = *(*int32)(unsafe.Add(a, uint32(tR)+uint32(_consts[73])))
	lP = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < lP {
		fA = fx
		lQ = fz
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(fz))) = lP + 1
	tS = m.G1
	tT = *(*int32)(unsafe.Add(a, uint32(tS)+uint32(_consts[73])))
	tU = *(*int32)(unsafe.Add(a, uint32(b)+44))
	fA = tU
	lQ = tT
eF:
	*(*int32)(unsafe.Add(a, uint32(fA)+16)) = lQ
	tV = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[75])))
	lR = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < lR {
		bR = fA
		lS = fB
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(fB))) = lR + 1
	tW = m.G1
	tX = *(*int32)(unsafe.Add(a, uint32(tW)+uint32(_consts[75])))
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
	t1 = m.Env.Py_EnterRecursiveCall(m, t0+12782)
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
	t4 = m.G20
	t5 = *(*int32)(unsafe.Add(a, uint32(t4)))
	m.Env.PyErr_SetString(m, t5, t3+51519)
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
	uq = *(*int32)(unsafe.Add(a, uint32(up)+uint32(_consts[65])))
	N = uq
eJ:
	md = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < md {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = md + 1
eK:
	me = m.G1
	ur = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ur
	us = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[66])))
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
	cI = Fn8938(m, b+16, 4, ut+uu+5, mg<<(uint(mh)%32)>>(uint(mi)%32)+int32(uint32(mg)>>(uint(mj)%32))&mk|(mf<<(uint(mh)%32)>>(uint(mi)%32)+int32(uint32(mf)>>(uint(mj)%32))&mk))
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
	ul = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ul
	um = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = um
	un = *(*int32)(unsafe.Add(a, uint32(fH)+8))
	l9 = *(*int32)(unsafe.Add(a, uint32(fH)+16))
	ma = Fn8938(m, b+48, 3, un+4, l9<<25>>31+int32(uint32(l9)>>2)&7)
	a = m.M
	if ma != 0 {
		goto eN
	}
	fO = fy
	fP = 0
	goto N
eD:
	ui = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(ui)+uint32(_consts[82])))
	l5 = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < l5 {
		L = fG
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(fG))) = l5 + 1
	uj = m.G1
	uk = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[82])))
	L = uk
	goto ak
eE:
	lN = m.Env.PyErr_Occurred(m)
	a = m.M
	if lN == 0 {
		goto eO
	}
	tO = m.G22
	tP = *(*int32)(unsafe.Add(a, uint32(tO)))
	tQ = m.Env.PyErr_GivenExceptionMatches(m, lN, tP)
	a = m.M
	if tQ == 0 {
		goto az
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eO:
	lO = Fn8768(m, fw)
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
	t6 = m.G27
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
	t7 = m.G26
	if fF != t7 {
		goto eR
	}
	t8 = m.G26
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
	ub = m.G10
	if fF == ub {
		uc = m.G10
		ud = *(*int32)(unsafe.Add(a, uint32(uc)+44))
		ue = m.T0[ud].(func(*base.Module, int32) int32)(m, B)
		a = m.M
		cH = ue
		goto b7
	}
	uf = m.G1
	ug = *(*int32)(unsafe.Add(a, uint32(uf)+uint32(_consts[80])))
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
	ux = *(*int32)(unsafe.Add(a, uint32(uw)+uint32(_consts[65])))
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
func Fn9109(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, nq, b, au, ba, fS, nr, ns, nt, fT, fU, nu, nv, nw, fV, ev int32
	var cs, nx, ny, nz, nA, d, ct, bL, e, cu, nB, nC, P, fW, ew, bM int32
	var fX, fY, fZ, f0, f1, f2, ex, f3, nD, av, ey, f4, cv, j, f5, f6 int32
	var f7, f8, ez, f9, nE, ga, gb, ds, eA, gc, z, gd, ge, cw, nF, nG int32
	var nH, nI, gf, gg, gh, nJ, gi, nK, eB, nL, cx, gj, gk, nM, nN, nO int32
	var gl, aw, gm, V, cy, nP, eC, gn, nQ, nR, gp, nS, eD, gq, nT, nU int32
	var gr, gs, nV, gt, nW, nX, eE, gu, nY, nZ, n0, n1, eF, gv, D, gw int32
	var gx, gy, gz, eG, n2, gA, gB, n3, n4, n5, n6, n7, n8, n9, oa, ob int32
	var oc, od, dt, oe, eH, du, gC, W, gD, of, og, oh, gE, ax, bb, gF int32
	var gG, gH, dv, gI, oi, oj, ok, E, eI, ol, gJ, gK, om, on, oo, op int32
	var oq, or, os, ot, ou, ov, ow, dw, ox, dx, eJ, gL, X, gM, oy, oz int32
	var oA, gN, ay, gO, gP, gQ, dy, gR, oB, oC, eK, gS, gT, gU, dz, oD int32
	var dA, gV, oE, oF, cz, gW, gX, gY, gZ, g0, g1, C, g2, oG, oH, bN int32
	var eL, g3, g4, g5, oI, oJ, oK, oL, oM, oN, oO, oP, g6, g7, oQ, bO int32
	var bP, g8, oR, g9, oS, oT, eM, oU, oV, ha, oW, hb, oX, oY, oZ, o0 int32
	var aY, hc, hd, eN, eO, he, az, o1, hf, hg, hh, aZ, l, hi, o2, o3 int32
	var o4, hj, hk, hl, hm, hn, ho, o5, eP, o6, cA, hp, hq, o7, o8, o9 int32
	var hr, F, hs, pa, pb, ht, eQ, pc, hu, hv, pd, pe, pf, pg, ph, pi int32
	var pj, pk, hw, cB, hx, hy, hz, hA, hB, hC, hD, pl, hE, aA, cC, aB int32
	var hF, pm, pn, hG, eR, po, hH, hI, pp, pq, pr, ps, pt, pu, pv, pw int32
	var hJ, hK, px, a0, Q, py, eS, hL, pz, pA, hM, pB, hN, pC, pD, hO int32
	var pE, pF, pG, pH, eT, hP, G, hQ, hR, hS, hT, eU, pI, hU, hV, pJ int32
	var pK, pL, pM, pN, pO, pP, pQ, pR, pS, pT, dB, hW, pU, eV, dC, hX int32
	var O, bQ, H, hY, hZ, eW, pV, h0, h1, pW, pX, pY, pZ, p0, p1, p2 int32
	var p3, p4, p5, p6, dD, p7, dE, eX, h2, Y, eY, p8, p9, qa, h3, qb int32
	var qc, h4, h5, h6, h7, h8, bc, h9, ia, ib, ic, qd, eZ, qe, e0, id int32
	var ie, dF, ig, ih, ii, ij, e1, ik, il, im, bd, be, bf, bg, dG, dH int32
	var bR, dI, dJ, dK, in, io, ip, dL, dM, iq, ir, is, it, iu, iv, iw int32
	var ix, iy, qf, e2, qg, cD, iz, iA, qh, qi, qj, iB, R, iC, qk, ql int32
	var iD, e3, qm, iE, iF, qn, qo, qp, qq, qr, qs, qt, qu, qv, e4, iG int32
	var qw, qx, iH, iI, qy, a1, e5, iJ, iK, iL, iM, Z, cE, qz, e6, iN int32
	var qA, qB, iO, qC, e7, iP, qD, qE, iQ, qF, iR, qG, qH, e8, iS, qI int32
	var qJ, qK, qL, iT, iU, iV, I, iW, iX, iY, iZ, e9, qM, i0, i1, qN int32
	var qO, qP, qQ, qR, qS, qT, qU, qV, qW, qX, dN, bS, qY, fa, dO, i2 int32
	var aa, i3, qZ, q0, q1, i4, dP, cF, i5, i6, ab, q2, q3, q4, S, i7 int32
	var J, fb, q5, i8, i9, q6, q7, q8, q9, ra, rb, rc, rd, re, rf, rg int32
	var dQ, dR, rh, fc, dS, ja, ac, jb, ri, rj, jc, rk, rl, jd, je, jf int32
	var jg, jh, aC, ji, dT, jj, jk, jl, jm, jn, dU, jo, rm, rn, cG, jp int32
	var jq, g, h, i, c, jr, dV, ro, dW, js, rp, rq, rr, jt, dX, rs int32
	var dY, ju, rt, ru, rv, rw, rx, ry, jv, jw, jx, jy, fd, jz, bh, K int32
	var jA, jB, jC, rz, rA, jD, fe, rB, jE, jF, rC, rD, rE, rF, rG, rH int32
	var rI, rJ, jG, jH, rK, k, bT, jI, jJ, rL, aD, rM, jK, rN, ff, rO int32
	var jL, aE, rP, rQ, rR, rS, rT, dZ, jM, jN, rU, cH, fg, jO, fh, jP int32
	var jQ, jR, jS, cI, jT, fi, fj, fk, rV, rW, fl, jU, rX, rY, cJ, rZ int32
	var r0, cK, jV, d0, jW, jX, r1, fm, r2, cL, jY, jZ, r3, r4, r5, j0 int32
	var aF, r6, r7, fn, fo, j1, j2, j3, j4, j5, cM, bU, j6, L, j7, j8 int32
	var j9, ka, fp, r8, kb, kc, r9, sa, sb, sc, sd, se, sf, sg, sh, si int32
	var sj, d1, sk, fq, d2, kd, a2, sl, sm, aG, fr, ke, kf, kg, d3, kh int32
	var sn, so, ki, kj, kk, kl, sp, km, d4, sq, d5, kn, sr, ko, x, kp int32
	var ad, kq, kr, ks, d6, kt, ss, ku, kv, bV, st, kw, su, sv, kx, ky int32
	var kz, kA, bi, kB, sw, cN, sx, sy, sz, sA, sB, cO, kC, kD, kE, kF int32
	var sC, sD, y, kG, kH, cP, kI, kJ, kK, kL, A, kM, sE, sF, bW, fs int32
	var kN, kO, kP, sG, sH, sI, sJ, sK, sL, sM, sN, kQ, kR, sO, bX, bY int32
	var kS, sP, kT, sQ, sR, ft, sS, sT, kU, sU, kV, sV, sW, sX, sY, a3 int32
	var kW, kX, fu, kY, T, kZ, sZ, k0, k1, k2, k3, a4, B, k4, s0, s1 int32
	var s2, k5, k6, k7, k8, k9, la, lb, lc, ld, d7, bZ, le, N, lf, lg int32
	var fv, s3, lh, li, s4, s5, s6, s7, s8, s9, ta, tb, tc, td, te, d8 int32
	var lj, tf, d9, fw, lk, U, fx, tg, ll, th, ti, tj, tk, tl, tm, tn int32
	var to, tp, tq, tr, ea, eb, lm, aH, ln, ts, tt, lo, tu, tv, lp, lq int32
	var lr, ls, lt, bj, lu, lv, lw, lx, tw, fy, tx, fz, ly, lz, ec, lA int32
	var aI, aJ, aK, aL, lB, lC, lD, ed, a5, a6, ae, ty, tz, tA, tB, lE int32
	var lF, a7, tC, fA, lG, tD, tE, lH, lI, tF, fB, lJ, tG, tH, tI, lK int32
	var lL, ee, ef, lM, lN, lO, lP, bk, tJ, tK, a8, lQ, tL, tM, tN, lR int32
	var lS, lT, lU, fC, lV, lW, lX, lY, lZ, l3, l4, l5, l6, l7, l8, l9 int32
	var ma, mb, mc, md, me, mf, mg, mh, eg, eh, ei, ej, ek, el, em, en int32
	var eo, mi, fD, fE, fF, fG, fH, fI, fJ, fK, fL, bl, mj, cQ, cR, cS int32
	var mk, ml, mm, mn, ep, eq, er, es, et, mo, mp, mq, mr, ms, mt, cT int32
	var fM, fN, fO, fP, fQ, mu, mv, a9, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, aV, aW, aX, mw, mx, my, eu, mz, mA, mB, mC, mD, mE, mF, mG int32
	var mH, mI, mJ, mK, mL, mM, bm, bn, bo, bp, bq, br, bs, bt, bu, bv int32
	var bw, bx, by, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int32
	var as, at, mN, mO, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5 int32
	var c6, c7, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd int32
	var mP, mQ, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, ce int32
	var cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, mR, mS, bz, bA int32
	var bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, mT, mU, mV, mW, n, o int32
	var p, q, r, s, t, u, v, w, mX, mY, mZ, dl, dm, dn, do, dp int32
	var dq, dr, m0, m1, m2, m3, m4, m5, m6, m7, m8, m9, na, nb, nc, nd int32
	var tO, tP, ne, nf, tQ, tR, ng, nh, tS, tT, ni, nj, tU, tV, nk, nl int64
	var tW, tX, nm, nn, fR, tY, tZ, no, np int64
	var t0, t1, t2, t3, t4, cr, t5 float64
	_ = st
	f = 0
	nq = m.G0
	b = nq - 80
	m.G0 = b
	au = m.Env.PyDict_New(m)
	a = m.M
	if au != 0 {
		goto ca
	}
	ba = 0
	n = b
	o = f
	p = 2925
	q = ba
	r = ba
	s = ba
	t = ba
	u = ba
	v = ba
	w = ba
a:
	mX = m.G1
	Fn8765(m, mX+46976, p, mX+3787)
	a = m.M
	mY = n
	mZ = o
	dl = q
	dm = r
	dn = s
	do = t
	dp = u
	dq = v
	dr = w
cb:
	if dr == 0 {
		goto y
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < m0 {
		goto y
	}
	m1 = m0 + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = m1
	if m1 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
y:
	if dq == 0 {
		goto z
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < m2 {
		goto z
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = m3
	if m3 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
z:
	if dp == 0 {
		goto A
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < m4 {
		goto A
	}
	m5 = m4 + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = m5
	if m5 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
A:
	if do == 0 {
		goto B
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < m6 {
		goto B
	}
	m7 = m6 + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = m7
	if m7 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
B:
	if dn == 0 {
		goto C
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < m8 {
		goto C
	}
	m9 = m8 + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = m9
	if m9 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
C:
	if dm == 0 {
		goto D
	}
	na = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < na {
		goto D
	}
	nb = na + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = nb
	if nb != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
D:
	if dl == 0 {
		goto E
	}
	nc = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < nc {
		goto E
	}
	nd = nc + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = nd
	if nd != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
E:
	m.G0 = mY + 80
	return mZ
ca:
	fS = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[87])))
	ns = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[88])))
	nt = m.Env.PyDict_SetItem(m, au, nr, ns)
	a = m.M
	if 0 <= nt {
		goto cc
	}
	fV = 0
cd:
	mu = 0
	mv = fV
ce:
	a9 = 0
	aM = au
	aN = a9
	aO = 2925
	aP = a9
	aQ = a9
	aR = mu
	aS = mv
	aT = a9
	aU = a9
	aV = a9
	aW = a9
	aX = a9
g:
	mw = *(*int32)(unsafe.Add(a, uint32(aM)))
	if mw <= 1073741823 {
		goto cf
	}
	mx = 0
	bm = aN
	bn = aO
	bo = mx
	bp = mx
	bq = aX
	br = aP
	bs = aQ
	bt = aR
	bu = aS
	bv = aT
	bw = aU
	bx = aV
	by = aW
i:
	if bm == 0 {
		cU = b
		cV = f
		cW = bn
		cX = bo
		cY = bp
		cZ = bq
		c0 = br
		c1 = bs
		c2 = bt
		c3 = bu
		c4 = bv
		c5 = bw
		c6 = bx
		c7 = by
		goto F
	}
	af = bm
	ag = b
	ah = f
	ai = bn
	aj = bo
	ak = bp
	al = bq
	am = br
	an = bs
	ao = bt
	ap = bu
	aq = bv
	ar = bw
	as = bx
	at = by
c:
	mN = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < mN {
		cU = ag
		cV = ah
		cW = ai
		cX = aj
		cY = ak
		cZ = al
		c0 = am
		c1 = an
		c2 = ao
		c3 = ap
		c4 = aq
		c5 = ar
		c6 = as
		c7 = at
		goto F
	}
	mO = mN + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = mO
	if mO != 0 {
		cU = ag
		cV = ah
		cW = ai
		cX = aj
		cY = ak
		cZ = al
		c0 = am
		c1 = an
		c2 = ao
		c3 = ap
		c4 = aq
		c5 = ar
		c6 = as
		c7 = at
		goto F
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	cU = ag
	cV = ah
	cW = ai
	cX = aj
	cY = ak
	cZ = al
	c0 = am
	c1 = an
	c2 = ao
	c3 = ap
	c4 = aq
	c5 = ar
	c6 = as
	c7 = at
F:
	if c5 == 0 {
		c8 = cU
		c9 = cV
		da = cW
		db = cX
		dc = cY
		dd = cZ
		de = c0
		df = c1
		dg = c2
		dh = c3
		di = c4
		dj = c6
		dk = c7
		goto G
	}
	b0 = cU
	b1 = cV
	b2 = cW
	b3 = cX
	b4 = cY
	b5 = cZ
	b6 = c0
	b7 = c1
	b8 = c2
	b9 = c3
	ca = c4
	cb = c5
	cc = c6
	cd = c7
H:
	mP = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < mP {
		c8 = b0
		c9 = b1
		da = b2
		db = b3
		dc = b4
		dd = b5
		de = b6
		df = b7
		dg = b8
		dh = b9
		di = ca
		dj = cc
		dk = cd
		goto G
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = mQ
	if mQ != 0 {
		c8 = b0
		c9 = b1
		da = b2
		db = b3
		dc = b4
		dd = b5
		de = b6
		df = b7
		dg = b8
		dh = b9
		di = ca
		dj = cc
		dk = cd
		goto G
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
	c8 = b0
	c9 = b1
	da = b2
	db = b3
	dc = b4
	dd = b5
	de = b6
	df = b7
	dg = b8
	dh = b9
	di = ca
	dj = cc
	dk = cd
G:
	if dk == 0 {
		bz = c8
		bA = c9
		bB = da
		bC = db
		bD = dc
		bE = dd
		bF = de
		bG = df
		bH = dg
		bI = dh
		bJ = di
		bK = dj
		goto I
	}
	ce = c8
	cf = c9
	cg = da
	ch = db
	ci = dc
	cj = dd
	ck = de
	cl = df
	cm = dg
	cn = dh
	co = di
	cp = dj
	cq = dk
J:
	mR = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < mR {
		bz = ce
		bA = cf
		bB = cg
		bC = ch
		bD = ci
		bE = cj
		bF = ck
		bG = cl
		bH = cm
		bI = cn
		bJ = co
		bK = cp
		goto I
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = mS
	if mS != 0 {
		bz = ce
		bA = cf
		bB = cg
		bC = ch
		bD = ci
		bE = cj
		bF = ck
		bG = cl
		bH = cm
		bI = cn
		bJ = co
		bK = cp
		goto I
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
	bz = ce
	bA = cf
	bB = cg
	bC = ch
	bD = ci
	bE = cj
	bF = ck
	bG = cl
	bH = cm
	bI = cn
	bJ = co
	bK = cp
I:
	if bJ == 0 {
		goto K
	}
	mT = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < mT {
		goto K
	}
	mU = mT + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = mU
	if mU != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
K:
	if bK == 0 {
		n = bz
		o = bA
		p = bB
		q = bC
		r = bD
		s = bE
		t = bF
		u = bG
		v = bH
		w = bI
		goto a
	}
	mV = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < mV {
		n = bz
		o = bA
		p = bB
		q = bC
		r = bD
		s = bE
		t = bF
		u = bG
		v = bH
		w = bI
		goto a
	}
	mW = mV + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = mW
	if mW != 0 {
		n = bz
		o = bA
		p = bB
		q = bC
		r = bD
		s = bE
		t = bF
		u = bG
		v = bH
		w = bI
		goto a
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
	n = bz
	o = bA
	p = bB
	q = bC
	r = bD
	s = bE
	t = bF
	u = bG
	v = bH
	w = bI
	goto a
al:
	m.Env.X_Py_Dealloc(m, mz)
	a = m.M
	bm = mA
	bn = mB
	bo = mC
	bp = mD
	bq = mE
	br = mF
	bs = mG
	bt = mH
	bu = mI
	bv = mJ
	bw = mK
	bx = mL
	by = mM
	goto i
cg:
	ev = 0
	cs = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[89])))
	ny = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[90])))
	nz = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[71])))
	nA = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[91])))
	d = Fn8759(m, cs+903520, ev, nx, ev, ny, nz, nA)
	a = m.M
	if d != 0 {
		goto ch
	}
	mu = ev
	mv = 0
	goto ce
cc:
	fT = 0
	fU = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[92])))
	nv = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[93])))
	nw = m.Env.PyDict_SetItem(m, au, nu, nv)
	a = m.M
	if fT <= nw {
		goto cg
	}
	fV = fT
	goto cd
ch:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = au
	ct = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ct {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = ct + 1
	if ct == 1073741823 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = ct
	if ct != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
L:
	bL = 0
	e = m.Env.PyList_New(m, bL)
	a = m.M
	if e == 0 {
		cu = 0
		n = b
		o = f
		p = 2928
		q = bL
		r = cu
		s = cu
		t = cu
		u = cu
		v = cu
		w = d
		goto a
	}
	nB = m.G5
	if l0 == nB {
		goto am
	}
	nC = m.G5
	if l1 == nC {
		goto am
	}
	P = Fn9102(m, l0, l1)
	a = m.M
	if P != 0 {
		goto ci
	}
	fM = 2932
an:
	fN = fM
	fO = bL
	fP = 0
ao:
	fQ = 0
	n = b
	o = f
	p = fN
	q = fO
	r = fP
	s = fQ
	t = fQ
	u = fQ
	v = e
	w = d
	goto a
ap:
	cT = 0
	af = mo
	ag = b
	ah = f
	ai = mp
	aj = cT
	ak = cT
	al = cT
	am = cT
	an = cT
	ao = e
	ap = d
	aq = mq
	ar = mr
	as = ms
	at = mt
	goto c
r:
	mo = ep
	mp = eq
	mq = er
	mr = es
	ms = 0
	mt = et
	goto ap
aq:
	ep = mk
	eq = ml
	er = 0
	es = mm
	et = mn
	goto r
j:
	mk = cQ
	ml = cR
	mm = cS
	mn = 0
	goto aq
ar:
	cQ = P
	cR = fW
	cS = mj
	goto j
as:
	bl = 0
	if fE == bl {
		bm = fF
		bn = fG
		bo = bl
		bp = bl
		bq = bl
		br = bl
		bs = fH
		bt = e
		bu = d
		bv = fI
		bw = fJ
		bx = fK
		by = fL
		goto i
	}
	aM = fE
	aN = fF
	aO = fG
	aP = bl
	aQ = fH
	aR = e
	aS = d
	aT = fI
	aU = fJ
	aV = fK
	aW = fL
	aX = bl
	goto g
at:
	fD = 0
	n = b
	o = f
	p = 2934
	q = fD
	r = fD
	s = fD
	t = z
	u = j
	v = e
	w = d
	goto a
s:
	mi = 0
	b0 = b
	b1 = f
	b2 = eg
	b3 = eh
	b4 = ei
	b5 = ej
	b6 = ek
	b7 = el
	b8 = em
	b9 = d
	ca = mi
	cb = en
	cc = eo
	cd = mi
	goto H
au:
	mh = 0
	eg = ma
	eh = mh
	ei = mb
	ej = mc
	ek = md
	el = me
	em = mf
	en = mg
	eo = mh
	goto s
av:
	ma = l4
	mb = 0
	mc = l5
	md = l6
	me = l7
	mf = l8
	mg = l9
	goto au
aw:
	l3 = 0
	b0 = b
	b1 = f
	b2 = lW
	b3 = lX
	b4 = lY
	b5 = lZ
	b6 = z
	b7 = j
	b8 = e
	b9 = d
	ca = l3
	cb = R
	cc = l3
	cd = Z
	goto H
M:
	lV = 0
	lW = 2934
	lX = lV
	lY = lV
	lZ = fC
	goto aw
N:
	jr = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ro = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[94])))
	if jr <= dV {
		goto ax
	}
	if dV <= jr>>1 {
		goto ax
	}
	js = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < js {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(dW))) = js + 1
cj:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dV + 1
	rp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(rp+dV<<2))) = dW
ck:
	rr = m.G5
	if l0 != rr {
		goto cl
	}
	jt = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	rs = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(rs)+uint32(_consts[95])))
	if jt <= dX {
		goto ay
	}
	if dX <= jt>>1 {
		goto ay
	}
	ju = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < ju {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(dY))) = ju + 1
cm:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dX + 1
	rt = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(rt+dX<<2))) = dY
cn:
	sp = m.G5
	if l1 != sp {
		x = 0
		goto b
	}
	km = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	sq = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(sq)+uint32(_consts[96])))
	if km <= d4 {
		goto az
	}
	if d4 <= km>>1 {
		goto az
	}
	kn = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < kn {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(d5))) = kn + 1
co:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d4 + 1
	sr = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(sr+d4<<2))) = d5
	ko = 0
	a5 = ko
	a6 = ko
	ae = c
aA:
	ty = m.G18
	if l2 == ty {
		goto aB
	}
	tz = m.G17
	if l2 == tz {
		goto aB
	}
	tA = m.G5
	if l2 != tA {
		goto cp
	}
aB:
	tB = m.G18
	lF = base.B2i32(l2 == tB)
cq:
	if lF != 0 {
		goto cr
	}
	bk = ae
O:
	tJ = m.G1
	tK = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[70])))
	a8 = m.Env.PyUnicode_Join(m, tK, bk)
	a = m.M
	if a8 != 0 {
		goto cs
	}
	n = b
	o = f
	p = 2973
	q = a5
	r = a6
	s = g
	t = h
	u = i
	v = bk
	w = d
	goto a
k:
	q2 = m.G5
	if ab != q2 {
		S = ab
		goto ct
	}
	q3 = m.G1
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[65])))
	S = q4
ct:
	i7 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < i7 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = i7 + 1
cu:
	J = Fn9110(m, z)
	a = m.M
	if J != 0 {
		goto cv
	}
	ji = 0
cw:
	dT = 0
	af = S
	ag = b
	ah = f
	ai = 2935
	aj = dT
	ak = dT
	al = ab
	am = z
	an = j
	ao = e
	ap = d
	aq = dT
	ar = 0
	as = dT
	at = ji
	goto c
cx:
	Z = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if Z != 0 {
		goto cy
	}
	cE = 0
	aM = a1
	aN = cE
	aO = e5
	aP = z
	aQ = j
	aR = e
	aS = d
	aT = cE
	aU = R
	aV = cE
	aW = cE
	aX = cE
	goto g
aC:
	l4 = iJ
	l5 = 0
	l6 = iK
	l7 = iL
	l8 = e
	l9 = iM
	goto av
aD:
	if ix == 0 {
		goto cz
	}
	iy = m.G1
	qf = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[71])))
	e2 = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[72])))
	qg = *(*int32)(unsafe.Add(a, uint32(e2)+12))
	cD = m.Env.X_PyDict_GetItem_KnownHash(m, qf, e2, qg)
	a = m.M
	if cD == 0 {
		goto cA
	}
	iz = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < iz {
		R = cD
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = iz + 1
	R = cD
aE:
	iC = *(*int32)(unsafe.Add(a, uint32(j)+4))
	qk = m.G26
	ql = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[75])))
	if iC != qk {
		goto cB
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if e3&1 == 0 {
		goto cC
	}
	qm = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	a1 = qm
l:
	e5 = 2934
	if a1 != 0 {
		goto cx
	}
	iJ = e5
	iK = z
	iL = j
	iM = R
	goto aC
am:
	nJ = m.G5
	if l0 == nJ {
		goto cD
	}
	gi = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[71])))
	eB = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[72])))
	nL = *(*int32)(unsafe.Add(a, uint32(eB)+12))
	cx = m.Env.X_PyDict_GetItem_KnownHash(m, nK, eB, nL)
	a = m.M
	if cx == 0 {
		goto cE
	}
	gj = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < gj {
		aw = cx
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = gj + 1
	aw = cx
aF:
	gm = 0
	V = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if V != 0 {
		goto cF
	}
	cy = 0
	iq = cy
	ir = gm
	is = cy
	it = cy
	iu = cy
	iv = cy
cG:
	iw = 0
	aM = aw
	aN = iw
	aO = 2939
	aP = iq
	aQ = ir
	aR = e
	aS = d
	aT = is
	aU = iw
	aV = it
	aW = iu
	aX = iv
	goto g
ci:
	fW = 2932
	ew = 0
	bM = m.Env.PyLong_FromLong(m, ew)
	a = m.M
	if bM == ew {
		mj = ew
		goto ar
	}
	fX = 0
	fY = Fn9001(m, P, bM)
	a = m.M
	if !(fX <= fY) {
		mk = P
		ml = fW
		mm = bM
		mn = fX
		goto aq
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < fZ {
		goto aG
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = f0
	if f0 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
aG:
	if fY == 0 {
		goto cH
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if f1 <= 1073741823 {
		goto cI
	}
	j = P
t:
	f5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < f5 {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = f5 + 1
cJ:
	f6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < f6 {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = f6 + 1
cK:
	f7 = 0
	f8 = Fn9103(m, l1, l0)
	a = m.M
	if f7 <= f8 {
		goto cL
	}
	ez = 0
	fE = l0
	fF = l1
	fG = 2933
	fH = j
	fI = ez
	fJ = f7
	fK = ez
	fL = ez
	goto as
aH:
	if 1073741823 < ey {
		goto aI
	}
	f4 = ey + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = f4
	if f4 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aI:
	cv = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cv {
		j = av
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = cv + 1
	if cv == 1073741823 {
		j = av
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = cv
	if cv != 0 {
		j = av
		goto t
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	j = av
	goto t
cH:
	ex = 0
	f3 = m.Env.PyLong_FromLong(m, ex)
	a = m.M
	if f3 == ex {
		mj = ex
		goto ar
	}
	nD = *(*int32)(unsafe.Add(a, uint32(P)))
	av = f3
	ey = nD
	goto aH
cI:
	f2 = f1 + 1
	*(*int32)(unsafe.Add(a, uint32(P))) = f2
	av = P
	ey = f2
	goto aH
cL:
	if f8 == 0 {
		goto cM
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < f9 {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = f9 + 1
cN:
	nE = *(*int32)(unsafe.Add(a, uint32(l0)))
	ds = l1
	eA = nE
cO:
	if 1073741823 < eA {
		z = ds
		goto P
	}
	gc = eA + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = gc
	if gc != 0 {
		z = ds
		goto P
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
	z = ds
P:
	gd = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < gd {
		goto aJ
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = ge
	if ge != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
aJ:
	cw = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cw {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = cw + 1
	if cw == 1073741823 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = cw
	if cw != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
Q:
	nF = m.G18
	if j == nF {
		goto aK
	}
	nG = m.G17
	if j == nG {
		goto aK
	}
	nH = m.G5
	if j != nH {
		goto cP
	}
aK:
	nI = m.G18
	ix = base.B2i32(j == nI)
	goto aD
cM:
	ga = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ga {
		z = l0
		goto P
	}
	gb = ga + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = gb
	ds = l0
	eA = gb
	goto cO
cP:
	gf = 0
	gg = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if gf <= gg {
		ix = gg
		goto aD
	}
	gh = 0
	n = b
	o = f
	p = 2934
	q = gh
	r = gf
	s = gh
	t = z
	u = j
	v = e
	w = d
	goto a
aL:
	fM = 2939
	goto an
u:
	dM = 0
	iq = dM
	ir = dL
	is = dM
	it = dM
	iu = V
	iv = dM
	goto cG
aM:
	gZ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gZ {
		goto aN
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = g0
	if g0 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aN:
	g1 = 0
	C = m.Env.PyList_New(m, g1)
	a = m.M
	if C != 0 {
		goto cQ
	}
	fN = 2940
	fO = 0
	fP = g1
	goto ao
cD:
	ok = m.G5
	if l1 == ok {
		goto cR
	}
	E = Fn9110(m, l1)
	a = m.M
	if E != 0 {
		goto cS
	}
	fM = 2945
	goto an
cE:
	gk = m.Env.PyErr_Occurred(m)
	a = m.M
	if gk == 0 {
		goto cT
	}
	nM = m.G22
	nN = *(*int32)(unsafe.Add(a, uint32(nM)))
	nO = m.Env.PyErr_GivenExceptionMatches(m, gk, nN)
	a = m.M
	if nO == 0 {
		goto aL
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cT:
	gl = Fn8768(m, eB)
	a = m.M
	if gl == 0 {
		goto aL
	}
	aw = gl
	goto aF
cF:
	nP = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[73])))
	gn = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < gn {
		gp = eC
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(eC))) = gn + 1
	nQ = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[73])))
	gp = nR
cU:
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = gp
	nS = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[75])))
	gq = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < gq {
		gr = eD
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(eD))) = gq + 1
	nT = m.G1
	nU = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[75])))
	gr = nU
cV:
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gs {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = gs + 1
cW:
	*(*int32)(unsafe.Add(a, uint32(V)+24)) = l0
	nV = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	gt = *(*int32)(unsafe.Add(a, uint32(nV)+64))
	if gt == 0 {
		goto cX
	}
	nW = m.G1
	nX = m.Env.Py_EnterRecursiveCall(m, nW+12782)
	a = m.M
	if nX != 0 {
		dL = gm
		goto u
	}
	eE = 0
	gu = m.T0[gt].(func(*base.Module, int32, int32, int32) int32)(m, aw, V, eE)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if gu != 0 {
		D = gu
		goto aO
	}
	nY = m.Env.PyErr_Occurred(m)
	a = m.M
	if nY != 0 {
		dL = eE
		goto u
	}
	nZ = m.G1
	n0 = m.G20
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	m.Env.PyErr_SetString(m, n1, nZ+51519)
	a = m.M
	dL = eE
	goto u
aO:
	gw = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < gw {
		goto aP
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = gx
	if gx != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aP:
	gy = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gy {
		goto aQ
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gz
	if gz != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aQ:
	eG = *(*int32)(unsafe.Add(a, uint32(D)+4))
	n2 = m.G27
	if eG != n2 {
		goto cY
	}
	gA = *(*int32)(unsafe.Add(a, uint32(D)))
	if gA <= 1073741823 {
		goto cZ
	}
	W = D
R:
	gD = m.G1
	of = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = of
	og = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = og
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	oh = *(*int32)(unsafe.Add(a, uint32(W)+8))
	gE = *(*int32)(unsafe.Add(a, uint32(W)+16))
	ax = Fn8938(m, b+68, 3, oh+10, gE<<25>>31+int32(uint32(gE)>>2)&7)
	a = m.M
	if ax != 0 {
		goto c0
	}
	bb = 0
	ce = b
	cf = f
	cg = 2939
	ch = bb
	ci = bb
	cj = bb
	ck = bb
	cl = bb
	cm = e
	cn = d
	co = bb
	cp = bb
	cq = W
	goto J
cX:
	eF = 0
	gv = m.Env.PyObject_Call(m, aw, V, eF)
	a = m.M
	if gv == eF {
		dL = eF
		goto u
	}
	D = gv
	goto aO
aR:
	if 1073741823 < eH {
		W = du
		goto R
	}
	gC = eH + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gC
	if gC != 0 {
		W = du
		goto R
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	W = du
	goto R
cY:
	n3 = m.G26
	if eG != n3 {
		goto c1
	}
	n4 = m.G26
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)+44))
	n6 = m.T0[n5].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	dt = n6
aS:
	if dt != 0 {
		goto c2
	}
	cQ = D
	cR = 2939
	cS = 0
	goto j
cZ:
	gB = gA + 1
	*(*int32)(unsafe.Add(a, uint32(D))) = gB
	eH = gB
	du = D
	goto aR
c1:
	n7 = m.G10
	if eG == n7 {
		n8 = m.G10
		n9 = *(*int32)(unsafe.Add(a, uint32(n8)+44))
		oa = m.T0[n9].(func(*base.Module, int32) int32)(m, D)
		a = m.M
		dt = oa
		goto aS
	}
	ob = m.G1
	oc = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[80])))
	od = m.Env.PyObject_Format(m, D, oc)
	a = m.M
	dt = od
	goto aS
c2:
	oe = *(*int32)(unsafe.Add(a, uint32(D)))
	eH = oe
	du = dt
	goto aR
c0:
	gF = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gF {
		goto aT
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gG
	if gG != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aT:
	gH = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dv = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if gH <= dv {
		goto aU
	}
	if dv <= gH>>1 {
		goto aU
	}
	gI = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gI {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = gI + 1
c3:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = dv + 1
	oi = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(oi+dv<<2))) = ax
	goto aM
aU:
	oj = m.Env.PyList_Append(m, e, ax)
	a = m.M
	if oj != -1 {
		goto aM
	}
	cQ = ax
	cR = 2939
	cS = 0
	goto j
aV:
	gY = 0
	iJ = 2945
	iK = gY
	iL = gY
	iM = gX
	goto aC
m:
	gW = 0
	g = cz
	h = gW
	i = gW
	c = e
	goto N
cR:
	gU = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dz = *(*int32)(unsafe.Add(a, uint32(e)+8))
	oD = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[99])))
	if gU <= dz {
		goto aW
	}
	if dz <= gU>>1 {
		goto aW
	}
	gV = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < gV {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(dA))) = gV + 1
c4:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = dz + 1
	oE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(oE+dz<<2))) = dA
	cz = 0
	goto m
cS:
	eI = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ol = m.G27
	if eI != ol {
		goto c5
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(E)))
	if gJ <= 1073741823 {
		goto c6
	}
	X = E
S:
	gM = m.G1
	oy = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = oy
	oz = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = oz
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	oA = *(*int32)(unsafe.Add(a, uint32(X)+8))
	gN = *(*int32)(unsafe.Add(a, uint32(X)+16))
	ay = Fn8938(m, b+68, 3, oA+22, gN<<25>>31+int32(uint32(gN)>>2)&7)
	a = m.M
	if ay != 0 {
		goto c7
	}
	cQ = X
	cR = 2945
	cS = 0
	goto j
aX:
	if 1073741823 < eJ {
		X = dx
		goto S
	}
	gL = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gL
	if gL != 0 {
		X = dx
		goto S
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	X = dx
	goto S
c5:
	om = m.G26
	if eI != om {
		goto c8
	}
	on = m.G26
	oo = *(*int32)(unsafe.Add(a, uint32(on)+44))
	op = m.T0[oo].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	dw = op
aY:
	if dw == 0 {
		gX = E
		goto aV
	}
	ox = *(*int32)(unsafe.Add(a, uint32(E)))
	dx = dw
	eJ = ox
	goto aX
c6:
	gK = gJ + 1
	*(*int32)(unsafe.Add(a, uint32(E))) = gK
	dx = E
	eJ = gK
	goto aX
c8:
	oq = m.G10
	if eI == oq {
		or = m.G10
		os = *(*int32)(unsafe.Add(a, uint32(or)+44))
		ot = m.T0[os].(func(*base.Module, int32) int32)(m, E)
		a = m.M
		dw = ot
		goto aY
	}
	ou = m.G1
	ov = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[80])))
	ow = m.Env.PyObject_Format(m, E, ov)
	a = m.M
	dw = ow
	goto aY
c7:
	gO = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gO {
		goto aZ
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gP
	if gP != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aZ:
	gQ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dy = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if gQ <= dy {
		goto a0
	}
	if dy <= gQ>>1 {
		goto a0
	}
	gR = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gR {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = gR + 1
c9:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = dy + 1
	oB = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(oB+dy<<2))) = ay
da:
	eK = 0
	gS = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gS {
		cz = eK
		goto m
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gT
	if gT != 0 {
		cz = eK
		goto m
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	cz = eK
	goto m
a0:
	oC = m.Env.PyList_Append(m, e, ay)
	a = m.M
	if oC == -1 {
		gX = ay
		goto aV
	}
	goto da
aW:
	oF = m.Env.PyList_Append(m, e, dA)
	a = m.M
	if oF != -1 {
		cz = 0
		goto m
	}
	fN = 2947
	fO = 0
	fP = 0
	goto ao
cQ:
	g2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	oG = m.G26
	oH = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(oH)+uint32(_consts[75])))
	if g2 != oG {
		goto db
	}
	eL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if eL&1 == 0 {
		goto dc
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < g3 {
		bP = bN
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = g3 + 1
	bP = bN
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bP
	g8 = m.G1
	oR = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = oR
	g9 = b + 20
	oS = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[101])))
	oT = m.G46
	eM = *(*int32)(unsafe.Add(a, uint32(oT)+4))
	if oS != eM {
		goto dd
	}
	ha = 24
de:
	oW = m.G46
	hb = *(*int32)(unsafe.Add(a, uint32(oW+ha)))
	if hb == 0 {
		goto a2
	}
	oX = m.G46
	oY = m.T0[hb].(func(*base.Module, int32, int32, int32, int32) int32)(m, oX, g9, -2147483646, 0)
	a = m.M
	aY = oY
df:
	hc = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hc {
		goto a3
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = hd
	if hd != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
a3:
	eN = 2942
	eO = 0
	if aY != 0 {
		goto dg
	}
	he = 0
	ep = C
	eq = eN
	er = eO
	es = he
	et = he
	goto r
a4:
	cQ = C
	cR = ip
	cS = 0
	goto j
n:
	if bO != 0 {
		bP = bO
		goto a1
	}
	ip = 2942
	goto a4
dh:
	g6 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g4 != 0 {
		goto di
	}
	g7 = g6
dj:
	oQ = m.Env.PyLong_FromLong(m, g7+1)
	a = m.M
	bO = oQ
	goto n
db:
	oN = m.G10
	if g2 != oN {
		goto dk
	}
	t0 = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	oO = m.Env.PyFloat_FromDouble(m, base.F64_add(t0, float64(1)))
	a = m.M
	bO = oO
	goto n
dc:
	g4 = eL & 2
	g5 = int32(uint32(eL) >> 3)
	if g5 == 1 {
		goto dh
	}
	if g5 != 2 {
		goto dl
	}
	tO = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+16)))
	tP = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+12)))
	ne = tO<<30 | tP
	if g4 != 0 {
		goto dm
	}
	nf = ne
dn:
	oI = m.Env.PyLong_FromLongLong(m, nf+1)
	a = m.M
	bO = oI
	goto n
dl:
	oJ = m.G26
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)+48))
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	oM = m.T0[oL].(func(*base.Module, int32, int32) int32)(m, l0, bN)
	a = m.M
	bO = oM
	goto n
dm:
	nf = 0 - ne
	goto dn
dk:
	oP = m.Env.PyNumber_Add(m, l0, bN)
	a = m.M
	bO = oP
	goto n
di:
	g7 = 0 - g6
	goto dj
a2:
	oZ = m.G46
	o0 = m.Env.PyObject_VectorcallDict(m, oZ, g9, int32(-2147483646), int32(0))
	a = m.M
	aY = o0
	goto df
dd:
	oU = int32(*(*uint8)(unsafe.Add(a, uint32(eM)+85)))
	if oU&8 == 0 {
		goto a2
	}
	oV = *(*int32)(unsafe.Add(a, uint32(eM)+28))
	ha = oV
	goto de
dg:
	az = m.Env.PyObject_GetIter(m, aY)
	a = m.M
	if az == 0 {
		ep = C
		eq = eN
		er = eO
		es = 0
		et = aY
		goto r
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(az)+4))
	hf = *(*int32)(unsafe.Add(a, uint32(o1)+112))
	if hf == 0 {
		ep = C
		eq = eN
		er = eO
		es = az
		et = aY
		goto r
	}
	hg = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < hg {
		goto a5
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = hh
	if hh != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
a5:
	aZ = 0
do:
	l = m.T0[hf].(func(*base.Module, int32) int32)(m, az)
	a = m.M
	if l != 0 {
		goto dp
	}
	hi = m.Env.PyErr_Occurred(m)
	a = m.M
	if hi == 0 {
		goto dq
	}
	o2 = m.G25
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)))
	o4 = Fn8789(m, hi, o3)
	a = m.M
	if o4 == 0 {
		goto dr
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dq:
	hj = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < hj {
		goto a6
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = hk
	if hk != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
a6:
	Fn8733(m, aZ)
	a = m.M
	hl = m.Env.PyNumber_InPlaceAdd(m, e, C)
	a = m.M
	if hl != 0 {
		goto ds
	}
	ip = 2940
	goto a4
v:
	in = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < in {
		goto a7
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = io
	if io != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
a7:
	fE = dG
	fF = C
	fG = dH
	fH = 0
	fI = dI
	fJ = az
	fK = dJ
	fL = dK
	goto as
d:
	dG = 0
	dH = bd
	bR = l
	dI = be
	dJ = bf
	dK = bg
	goto v
a8:
	im = 0
	bd = ik
	be = im
	bf = il
	bg = im
	goto d
a9:
	ik = 2941
	il = 0
	goto a8
T:
	bd = aB
	be = e1
	bf = Q
	bg = F
	goto d
ba:
	bd = aB
	be = ij
	bf = O
	bg = 0
	goto d
bb:
	bd = ig
	be = 0
	bf = ih
	bg = ii
	goto d
dt:
	ig = 2940
	ih = 0
	ii = bc
	goto bb
h:
	cC = 0
	aB = 2941
	if aA != 0 {
		goto du
	}
	bd = aB
	be = cC
	bf = 0
	bg = F
	goto d
U:
	hE = 0
	g = 0
	h = hE
	i = hE
	c = hl
	goto N
dv:
	hC = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if hu != 0 {
		goto dw
	}
	hD = hC
dx:
	pl = m.Env.PyLong_FromLong(m, hD+-1)
	a = m.M
	aA = pl
	goto h
ds:
	hy = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hy {
		goto bc
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = hz
	if hz != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bc:
	hA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hA {
		goto U
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hB
	if hB != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto U
dr:
	hw = 2942
	cB = 0
	if aZ != 0 {
		dG = cB
		dH = hw
		bR = aZ
		dI = cB
		dJ = cB
		dK = cB
		goto v
	}
	hx = 0
	mo = C
	mp = hw
	mq = hx
	mr = az
	ms = cB
	mt = hx
	goto ap
dp:
	if aZ == 0 {
		goto V
	}
	hm = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < hm {
		goto V
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = hn
	if hn != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
V:
	ho = m.G1
	o5 = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[71])))
	eP = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[72])))
	o6 = *(*int32)(unsafe.Add(a, uint32(eP)+12))
	cA = m.Env.X_PyDict_GetItem_KnownHash(m, o5, eP, o6)
	a = m.M
	if cA == 0 {
		goto dy
	}
	hp = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < hp {
		F = cA
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = hp + 1
	F = cA
bd:
	hs = *(*int32)(unsafe.Add(a, uint32(l)+4))
	pa = m.G26
	pb = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[75])))
	if hs != pa {
		goto dz
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if eQ&1 == 0 {
		goto dA
	}
	pc = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	aA = pc
	goto h
dy:
	hq = m.Env.PyErr_Occurred(m)
	a = m.M
	if hq == 0 {
		goto dB
	}
	o7 = m.G22
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)))
	o9 = m.Env.PyErr_GivenExceptionMatches(m, hq, o8)
	a = m.M
	if o9 == 0 {
		goto a9
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dB:
	hr = Fn8768(m, eP)
	a = m.M
	if hr == 0 {
		goto a9
	}
	F = hr
	goto bd
dz:
	pi = m.G10
	if hs != pi {
		goto dC
	}
	t1 = *(*float64)(unsafe.Add(a, uint32(l)+8))
	pj = m.Env.PyFloat_FromDouble(m, base.F64_add(t1, float64(-1)))
	a = m.M
	aA = pj
	goto h
dA:
	hu = eQ & 2
	hv = int32(uint32(eQ) >> 3)
	if hv == 1 {
		goto dv
	}
	if hv != 2 {
		goto dD
	}
	tQ = int64(*(*uint32)(unsafe.Add(a, uint32(l)+16)))
	tR = int64(*(*uint32)(unsafe.Add(a, uint32(l)+12)))
	ng = tQ<<30 | tR
	if hu != 0 {
		goto dE
	}
	nh = ng
dF:
	pd = m.Env.PyLong_FromLongLong(m, nh+-1)
	a = m.M
	aA = pd
	goto h
dD:
	pe = m.G26
	pf = *(*int32)(unsafe.Add(a, uint32(pe)+48))
	pg = *(*int32)(unsafe.Add(a, uint32(pf)+4))
	ph = m.T0[pg].(func(*base.Module, int32, int32) int32)(m, l, ht)
	a = m.M
	aA = ph
	goto h
dE:
	nh = 0 - ng
	goto dF
dC:
	pk = m.Env.PyNumber_Subtract(m, l, ht)
	a = m.M
	aA = pk
	goto h
dw:
	hD = 0 - hC
	goto dx
du:
	hF = *(*int32)(unsafe.Add(a, uint32(l)+4))
	pm = m.G26
	pn = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[75])))
	if hF != pm {
		goto dG
	}
	eR = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if eR&1 == 0 {
		goto dH
	}
	po = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	a0 = po
o:
	if a0 != 0 {
		goto dI
	}
	dG = aA
	dH = aB
	bR = l
	dI = cC
	dJ = 0
	dK = F
	goto v
dJ:
	hJ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if hH != 0 {
		goto dK
	}
	hK = hJ
dL:
	px = m.Env.PyLong_FromLong(m, hK+-1)
	a = m.M
	a0 = px
	goto o
dG:
	pu = m.G10
	if hF != pu {
		goto dM
	}
	t2 = *(*float64)(unsafe.Add(a, uint32(l)+8))
	pv = m.Env.PyFloat_FromDouble(m, base.F64_add(t2, float64(-1)))
	a = m.M
	a0 = pv
	goto o
dH:
	hH = eR & 2
	hI = int32(uint32(eR) >> 3)
	if hI == 1 {
		goto dJ
	}
	if hI != 2 {
		goto dN
	}
	tS = int64(*(*uint32)(unsafe.Add(a, uint32(l)+16)))
	tT = int64(*(*uint32)(unsafe.Add(a, uint32(l)+12)))
	ni = tS<<30 | tT
	if hH != 0 {
		goto dO
	}
	nj = ni
dP:
	pp = m.Env.PyLong_FromLongLong(m, nj+-1)
	a = m.M
	a0 = pp
	goto o
dN:
	pq = m.G26
	pr = *(*int32)(unsafe.Add(a, uint32(pq)+48))
	ps = *(*int32)(unsafe.Add(a, uint32(pr)+4))
	pt = m.T0[ps].(func(*base.Module, int32, int32) int32)(m, l, hG)
	a = m.M
	a0 = pt
	goto o
dO:
	nj = 0 - ni
	goto dP
dM:
	pw = m.Env.PyNumber_Subtract(m, l, hG)
	a = m.M
	a0 = pw
	goto o
dK:
	hK = 0 - hJ
	goto dL
dI:
	Q = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if Q == 0 {
		dG = aA
		dH = aB
		bR = l
		dI = a0
		dJ = 0
		dK = F
		goto v
	}
	py = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[73])))
	hL = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < hL {
		hM = eS
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(eS))) = hL + 1
	pz = m.G1
	pA = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[73])))
	hM = pA
dQ:
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = a0
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = aA
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = hM
	pB = *(*int32)(unsafe.Add(a, uint32(F)+4))
	hN = *(*int32)(unsafe.Add(a, uint32(pB)+64))
	if hN == 0 {
		goto dR
	}
	pC = m.G1
	pD = m.Env.Py_EnterRecursiveCall(m, pC+12782)
	a = m.M
	if pD != 0 {
		e1 = cC
		goto T
	}
	hO = m.T0[hN].(func(*base.Module, int32, int32, int32) int32)(m, F, Q, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if hO != 0 {
		G = hO
		goto be
	}
	pE = m.Env.PyErr_Occurred(m)
	a = m.M
	if pE != 0 {
		e1 = cC
		goto T
	}
	pF = m.G1
	pG = m.G20
	pH = *(*int32)(unsafe.Add(a, uint32(pG)))
	m.Env.PyErr_SetString(m, pH, pF+51519)
	a = m.M
	bd = aB
	be = cC
	bf = Q
	bg = F
	goto d
be:
	hQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hQ {
		goto bf
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hR
	if hR != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bf:
	hS = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < hS {
		goto bg
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = hT
	if hT != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bg:
	eU = *(*int32)(unsafe.Add(a, uint32(G)+4))
	pI = m.G27
	if eU != pI {
		goto dS
	}
	hU = *(*int32)(unsafe.Add(a, uint32(G)))
	if hU <= 1073741823 {
		goto dT
	}
	O = G
W:
	bQ = Fn9102(m, l0, l)
	a = m.M
	if bQ == 0 {
		ik = aB
		il = O
		goto a8
	}
	H = Fn9110(m, bQ)
	a = m.M
	if H == 0 {
		ij = bQ
		goto ba
	}
	hY = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < hY {
		goto bh
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = hZ
	if hZ != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
bh:
	eW = *(*int32)(unsafe.Add(a, uint32(H)+4))
	pV = m.G27
	if eW != pV {
		goto dU
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(H)))
	if h0 <= 1073741823 {
		goto dV
	}
	Y = H
X:
	eY = m.G1
	p8 = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p8
	p9 = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p9
	qa = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = qa
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = O
	h3 = *(*int32)(unsafe.Add(a, uint32(O)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Y
	qb = *(*int32)(unsafe.Add(a, uint32(O)+8))
	qc = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	h4 = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	h5 = 25
	h6 = 31
	h7 = 2
	h8 = 7
	bc = Fn8938(m, b+16, 5, qb+qc+10, h4<<(uint(h5)%32)>>(uint(h6)%32)+int32(uint32(h4)>>(uint(h7)%32))&h8|(h3<<(uint(h5)%32)>>(uint(h6)%32)+int32(uint32(h3)>>(uint(h7)%32))&h8))
	a = m.M
	if bc == 0 {
		ij = Y
		goto ba
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < h9 {
		goto bi
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ia
	if ia != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bi:
	ib = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ib {
		goto bj
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ic
	if ic != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bj:
	qd = *(*int32)(unsafe.Add(a, uint32(C)+16))
	eZ = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if qd <= eZ {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = eZ + 1
	qe = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(qe+eZ<<2))) = bc
	dF = 0
Y:
	if dF == 0 {
		aZ = l
		goto do
	}
	goto dt
dR:
	eT = 0
	hP = m.Env.PyObject_Call(m, F, Q, eT)
	a = m.M
	if hP == eT {
		e1 = eT
		goto T
	}
	G = hP
	goto be
bk:
	if 1073741823 < eV {
		O = dC
		goto W
	}
	hX = eV + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = hX
	if hX != 0 {
		O = dC
		goto W
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	O = dC
	goto W
dS:
	pJ = m.G26
	if eU != pJ {
		goto dX
	}
	pK = m.G26
	pL = *(*int32)(unsafe.Add(a, uint32(pK)+44))
	pM = m.T0[pL].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	dB = pM
bl:
	if dB != 0 {
		goto dY
	}
	hW = 0
	bd = aB
	be = G
	bf = hW
	bg = hW
	goto d
dT:
	hV = hU + 1
	*(*int32)(unsafe.Add(a, uint32(G))) = hV
	eV = hV
	dC = G
	goto bk
dX:
	pN = m.G10
	if eU == pN {
		pO = m.G10
		pP = *(*int32)(unsafe.Add(a, uint32(pO)+44))
		pQ = m.T0[pP].(func(*base.Module, int32) int32)(m, G)
		a = m.M
		dB = pQ
		goto bl
	}
	pR = m.G1
	pS = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[80])))
	pT = m.Env.PyObject_Format(m, G, pS)
	a = m.M
	dB = pT
	goto bl
dY:
	pU = *(*int32)(unsafe.Add(a, uint32(G)))
	eV = pU
	dC = dB
	goto bk
bm:
	if 1073741823 < eX {
		Y = dE
		goto X
	}
	h2 = eX + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = h2
	if h2 != 0 {
		Y = dE
		goto X
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	Y = dE
	goto X
dU:
	pW = m.G26
	if eW != pW {
		goto dZ
	}
	pX = m.G26
	pY = *(*int32)(unsafe.Add(a, uint32(pX)+44))
	pZ = m.T0[pY].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	dD = pZ
bn:
	if dD == 0 {
		ig = aB
		ih = O
		ii = H
		goto bb
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(H)))
	dE = dD
	eX = p7
	goto bm
dV:
	h1 = h0 + 1
	*(*int32)(unsafe.Add(a, uint32(H))) = h1
	dE = H
	eX = h1
	goto bm
dZ:
	p0 = m.G10
	if eW == p0 {
		p1 = m.G10
		p2 = *(*int32)(unsafe.Add(a, uint32(p1)+44))
		p3 = m.T0[p2].(func(*base.Module, int32) int32)(m, H)
		a = m.M
		dD = p3
		goto bn
	}
	p4 = m.G1
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)+uint32(_consts[80])))
	p6 = m.Env.PyObject_Format(m, H, p5)
	a = m.M
	dD = p6
	goto bn
dW:
	e0 = m.Env.PyList_Append(m, C, bc)
	a = m.M
	id = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < id {
		dF = e0
		goto Y
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = ie
	if ie != 0 {
		dF = e0
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	dF = e0
	goto Y
d0:
	iH = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if iE != 0 {
		goto d1
	}
	iI = iH
d2:
	qy = m.Env.PyLong_FromLong(m, iI+-1)
	a = m.M
	a1 = qy
	goto l
cz:
	qv = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[103])))
	iG = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < iG {
		ab = e4
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e4))) = iG + 1
	qw = m.G1
	qx = *(*int32)(unsafe.Add(a, uint32(qw)+uint32(_consts[103])))
	ab = qx
	goto k
cA:
	iA = m.Env.PyErr_Occurred(m)
	a = m.M
	if iA == 0 {
		goto d3
	}
	qh = m.G22
	qi = *(*int32)(unsafe.Add(a, uint32(qh)))
	qj = m.Env.PyErr_GivenExceptionMatches(m, iA, qi)
	a = m.M
	if qj == 0 {
		goto at
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d3:
	iB = Fn8768(m, e2)
	a = m.M
	if iB == 0 {
		goto at
	}
	R = iB
	goto aE
cB:
	qs = m.G10
	if iC != qs {
		goto d4
	}
	t3 = *(*float64)(unsafe.Add(a, uint32(j)+8))
	qt = m.Env.PyFloat_FromDouble(m, base.F64_add(t3, float64(-1)))
	a = m.M
	a1 = qt
	goto l
cC:
	iE = e3 & 2
	iF = int32(uint32(e3) >> 3)
	if iF == 1 {
		goto d0
	}
	if iF != 2 {
		goto d5
	}
	tU = int64(*(*uint32)(unsafe.Add(a, uint32(j)+16)))
	tV = int64(*(*uint32)(unsafe.Add(a, uint32(j)+12)))
	nk = tU<<30 | tV
	if iE != 0 {
		goto d6
	}
	nl = nk
d7:
	qn = m.Env.PyLong_FromLongLong(m, nl+-1)
	a = m.M
	a1 = qn
	goto l
d5:
	qo = m.G26
	qp = *(*int32)(unsafe.Add(a, uint32(qo)+48))
	qq = *(*int32)(unsafe.Add(a, uint32(qp)+4))
	qr = m.T0[qq].(func(*base.Module, int32, int32) int32)(m, j, iD)
	a = m.M
	a1 = qr
	goto l
d6:
	nl = 0 - nk
	goto d7
d4:
	qu = m.Env.PyNumber_Subtract(m, j, iD)
	a = m.M
	a1 = qu
	goto l
d1:
	iI = 0 - iH
	goto d2
cy:
	qz = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[73])))
	iN = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < iN {
		iO = e6
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(e6))) = iN + 1
	qA = m.G1
	qB = *(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[73])))
	iO = qB
d8:
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = iO
	qC = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(qC)+uint32(_consts[74])))
	iP = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < iP {
		iQ = e7
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(e7))) = iP + 1
	qD = m.G1
	qE = *(*int32)(unsafe.Add(a, uint32(qD)+uint32(_consts[74])))
	iQ = qE
d9:
	*(*int32)(unsafe.Add(a, uint32(Z)+24)) = a1
	*(*int32)(unsafe.Add(a, uint32(Z)+20)) = iQ
	qF = *(*int32)(unsafe.Add(a, uint32(R)+4))
	iR = *(*int32)(unsafe.Add(a, uint32(qF)+64))
	if iR == 0 {
		goto ea
	}
	qG = m.G1
	qH = m.Env.Py_EnterRecursiveCall(m, qG+12782)
	a = m.M
	if qH == 0 {
		goto eb
	}
	fC = 0
	goto M
bo:
	iW = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < iW {
		goto bp
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = iX
	if iX != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bp:
	iY = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < iY {
		goto bq
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = iZ
	if iZ != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bq:
	e9 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	qM = m.G27
	if e9 != qM {
		goto ec
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(I)))
	if i0 <= 1073741823 {
		goto ed
	}
	aa = I
Z:
	i3 = m.G1
	qZ = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = qZ
	q0 = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aa
	q1 = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	i4 = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	dP = Fn8938(m, b+68, 3, q1+11, i4<<25>>31+int32(uint32(i4)>>2)&7)
	a = m.M
	if dP != 0 {
		goto ee
	}
	cF = 0
	ce = b
	cf = f
	cg = 2934
	ch = cF
	ci = cF
	cj = cF
	ck = z
	cl = j
	cm = e
	cn = d
	co = cF
	cp = cF
	cq = aa
	goto J
ea:
	iT = 0
	iU = m.Env.PyObject_Call(m, R, Z, iT)
	a = m.M
	if iU != 0 {
		I = iU
		goto bo
	}
	iV = 0
	lW = 2934
	lX = iV
	lY = iV
	lZ = iT
	goto aw
eb:
	e8 = 0
	iS = m.T0[iR].(func(*base.Module, int32, int32, int32) int32)(m, R, Z, e8)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if iS != 0 {
		I = iS
		goto bo
	}
	qI = m.Env.PyErr_Occurred(m)
	a = m.M
	if qI != 0 {
		fC = e8
		goto M
	}
	qJ = m.G1
	qK = m.G20
	qL = *(*int32)(unsafe.Add(a, uint32(qK)))
	m.Env.PyErr_SetString(m, qL, qJ+51519)
	a = m.M
	fC = e8
	goto M
br:
	if 1073741823 < fa {
		aa = dO
		goto Z
	}
	i2 = fa + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = i2
	if i2 != 0 {
		aa = dO
		goto Z
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	aa = dO
	goto Z
ec:
	qN = m.G26
	if e9 != qN {
		goto ef
	}
	qO = m.G26
	qP = *(*int32)(unsafe.Add(a, uint32(qO)+44))
	qQ = m.T0[qP].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	dN = qQ
bs:
	if dN != 0 {
		goto eg
	}
	bS = 0
	aM = I
	aN = bS
	aO = e5
	aP = z
	aQ = j
	aR = e
	aS = d
	aT = bS
	aU = bS
	aV = bS
	aW = bS
	aX = bS
	goto g
ed:
	i1 = i0 + 1
	*(*int32)(unsafe.Add(a, uint32(I))) = i1
	fa = i1
	dO = I
	goto br
ef:
	qR = m.G10
	if e9 == qR {
		qS = m.G10
		qT = *(*int32)(unsafe.Add(a, uint32(qS)+44))
		qU = m.T0[qT].(func(*base.Module, int32) int32)(m, I)
		a = m.M
		dN = qU
		goto bs
	}
	qV = m.G1
	qW = *(*int32)(unsafe.Add(a, uint32(qV)+uint32(_consts[80])))
	qX = m.Env.PyObject_Format(m, I, qW)
	a = m.M
	dN = qX
	goto bs
eg:
	qY = *(*int32)(unsafe.Add(a, uint32(I)))
	fa = qY
	dO = dN
	goto br
ee:
	i5 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < i5 {
		ab = dP
		goto k
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = i6
	if i6 != 0 {
		ab = dP
		goto k
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	ab = dP
	goto k
eh:
	jj = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < jj {
		goto bt
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = jk
	if jk != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bt:
	jl = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < jl {
		goto bu
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = jm
	if jm != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bu:
	jn = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if jn <= dU {
		goto bv
	}
	if dU <= jn>>1 {
		goto bv
	}
	jo = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < jo {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = jo + 1
ei:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = dU + 1
	rm = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(rm+dU<<2))) = aC
ej:
	jp = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < jp {
		goto bw
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = jq
	if jq != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bw:
	g = ab
	h = z
	i = j
	c = e
	goto N
cv:
	fb = *(*int32)(unsafe.Add(a, uint32(J)+4))
	q5 = m.G27
	if fb != q5 {
		goto ek
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if i8 <= 1073741823 {
		goto el
	}
	ac = J
aa:
	jb = m.G1
	ri = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ri
	rj = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = rj
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = S
	jc = *(*int32)(unsafe.Add(a, uint32(S)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ac
	rk = *(*int32)(unsafe.Add(a, uint32(S)+8))
	rl = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	jd = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	je = 25
	jf = 31
	jg = 2
	jh = 7
	aC = Fn8938(m, b+48, 4, rk+rl+5, jd<<(uint(je)%32)>>(uint(jf)%32)+int32(uint32(jd)>>(uint(jg)%32))&jh|(jc<<(uint(je)%32)>>(uint(jf)%32)+int32(uint32(jc)>>(uint(jg)%32))&jh))
	a = m.M
	if aC != 0 {
		goto eh
	}
	ji = ac
	goto cw
bx:
	if 1073741823 < fc {
		ac = dS
		goto aa
	}
	ja = fc + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ja
	if ja != 0 {
		ac = dS
		goto aa
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	ac = dS
	goto aa
ek:
	q6 = m.G26
	if fb != q6 {
		goto em
	}
	q7 = m.G26
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)+44))
	q9 = m.T0[q8].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	dQ = q9
by:
	if dQ != 0 {
		goto en
	}
	dR = 0
	aM = J
	aN = S
	aO = 2935
	aP = z
	aQ = j
	aR = e
	aS = d
	aT = dR
	aU = dR
	aV = dR
	aW = dR
	aX = ab
	goto g
el:
	i9 = i8 + 1
	*(*int32)(unsafe.Add(a, uint32(J))) = i9
	fc = i9
	dS = J
	goto bx
em:
	ra = m.G10
	if fb == ra {
		rb = m.G10
		rc = *(*int32)(unsafe.Add(a, uint32(rb)+44))
		rd = m.T0[rc].(func(*base.Module, int32) int32)(m, J)
		a = m.M
		dQ = rd
		goto by
	}
	re = m.G1
	rf = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[80])))
	rg = m.Env.PyObject_Format(m, J, rf)
	a = m.M
	dQ = rg
	goto by
en:
	rh = *(*int32)(unsafe.Add(a, uint32(J)))
	fc = rh
	dS = dQ
	goto bx
bv:
	rn = m.Env.PyList_Append(m, e, aC)
	a = m.M
	if rn != -1 {
		goto ej
	}
	cG = 0
	aM = aC
	aN = cG
	aO = 2935
	aP = z
	aQ = j
	aR = e
	aS = d
	aT = cG
	aU = cG
	aV = cG
	aW = cG
	aX = ab
	goto g
ax:
	rq = m.Env.PyList_Append(m, c, dW)
	a = m.M
	if rq != -1 {
		goto ck
	}
	n = b
	o = f
	p = 2950
	q = bL
	r = 0
	s = g
	t = h
	u = i
	v = c
	w = d
	goto a
ab:
	ed = 0
	af = ad
	ag = b
	ah = f
	ai = kI
	aj = ed
	ak = x
	al = g
	am = h
	an = i
	ao = c
	ap = d
	aq = ed
	ar = 0
	as = ed
	at = ed
	goto c
eo:
	A = m.Env.PyList_New(m, int32(0))
	a = m.M
	if A != 0 {
		goto ep
	}
	n = b
	o = f
	p = 2967
	q = y
	r = x
	s = g
	t = h
	u = i
	v = c
	w = d
	goto a
ac:
	kI = 2966
	kJ = m.G1
	Fn8765(m, kJ+34142, kI, kJ+3787)
	a = m.M
	kK = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < kK {
		goto ab
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = kL
	if kL != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
	goto ab
bz:
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = ad
	kB = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < kB {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = kB + 1
eq:
	sw = m.G2
	cN = m.G1
	sx = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[106])))
	sy = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[107])))
	sz = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[108])))
	sA = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[109])))
	sB = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[90])))
	cO = Fn8906(m, sx, sw+4790, sy, bi, sz, sA, sB)
	a = m.M
	if cO == 0 {
		cP = bi
		goto ac
	}
	kC = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < kC {
		goto bA
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = kD
	if kD != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
bA:
	kE = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < kE {
		goto bB
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = kF
	if kF != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	sC = m.G1
	sD = *(*int32)(unsafe.Add(a, uint32(sC)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cO
	y = Fn8758(m, sD, b+8, -2147483647)
	a = m.M
	kG = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < kG {
		goto bC
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = kH
	if kH != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
bC:
	if y != 0 {
		goto eo
	}
	n = b
	o = f
	p = kp
	q = 0
	r = x
	s = g
	t = h
	u = i
	v = c
	w = d
	goto a
bD:
	sv = *(*int32)(unsafe.Add(a, uint32(d6)+152))
	kx = m.T0[sv].(func(*base.Module, int32, int32) int32)(m, d6, 0)
	a = m.M
	if kx != 0 {
		bi = kx
		goto bz
	}
	ky = m.G5
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	if 1073741823 < kz {
		cP = ky
		goto ac
	}
	kA = m.G5
	*(*int32)(unsafe.Add(a, uint32(kA))) = kz + 1
	cP = kA
	goto ac
az:
	kw = 0
	su = m.Env.PyList_Append(m, c, d5)
	a = m.M
	if su == -1 {
		goto er
	}
	a5 = kw
	a6 = 0
	ae = c
	goto aA
b:
	kp = 2966
	ad = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if ad == 0 {
		n = b
		o = f
		p = kp
		q = bL
		r = x
		s = g
		t = h
		u = i
		v = c
		w = d
		goto a
	}
	kq = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < kq {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = kq + 1
es:
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = l0
	kr = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < kr {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = kr + 1
et:
	*(*int32)(unsafe.Add(a, uint32(ad)+20)) = l1
	ks = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[111])))
	kt = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[112])))
	if kt < 1 {
		goto bD
	}
	ss = *(*int32)(unsafe.Add(a, uint32(d6)+16))
	if ss != 24 {
		goto bD
	}
	ku = m.G1
	kv = kt + -1
	*(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[112]))) = kv
	bV = *(*int32)(unsafe.Add(a, uint32(ku+1033124+kv<<2)+uint32(_consts[113])))
	fR = 0
	*(*int64)(unsafe.Add(a, uint32(bV)+16)) = fR
	*(*int64)(unsafe.Add(a, uint32(bV)+8)) = fR
	*(*int64)(unsafe.Add(a, uint32(bV))) = fR
	st = m.Env.PyObject_Init(m, bV, d6)
	a = m.M
	m.Env.PyObject_GC_Track(m, bV)
	a = m.M
	bi = bV
	goto bz
cl:
	rv = m.G18
	if l1 == rv {
		goto bE
	}
	rw = m.G17
	if l1 == rw {
		goto bE
	}
	rx = m.G5
	if l1 != rx {
		goto eu
	}
bE:
	ry = m.G18
	jx = base.B2i32(l1 == ry)
ev:
	if jx == 0 {
		goto ew
	}
	jy = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < jy {
		bh = l1
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = jy + 1
	bh = l1
bF:
	K = Fn9102(m, l0, bh)
	a = m.M
	if K != 0 {
		goto ex
	}
	l4 = 2957
	l5 = g
	l6 = h
	l7 = i
	l8 = c
	l9 = bh
	goto av
ay:
	ru = m.Env.PyList_Append(m, c, dY)
	a = m.M
	if ru != -1 {
		goto cn
	}
	n = b
	o = f
	p = 2955
	q = bL
	r = 0
	s = g
	t = h
	u = i
	v = c
	w = d
	goto a
bG:
	n = b
	o = f
	p = 2957
	q = 0
	r = kl
	s = g
	t = h
	u = i
	v = c
	w = d
	goto a
eu:
	jv = 0
	jw = m.Env.PyObject_IsTrue(m, l1)
	a = m.M
	if jw < jv {
		kl = jv
		goto bG
	}
	jx = jw
	goto ev
ew:
	fd = 0
	jz = m.Env.PyLong_FromLong(m, fd)
	a = m.M
	if jz == fd {
		kl = fd
		goto bG
	}
	bh = jz
	goto bF
ex:
	jA = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < jA {
		goto bH
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = jB
	if jB != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
bH:
	jC = *(*int32)(unsafe.Add(a, uint32(K)+4))
	rz = m.G26
	rA = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(rA)+uint32(_consts[75])))
	if jC != rz {
		goto ey
	}
	fe = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if fe&1 == 0 {
		goto ez
	}
	rB = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	k = rB
p:
	if k != 0 {
		goto eA
	}
	bT = 0
	af = K
	ag = b
	ah = f
	ai = 2957
	aj = bT
	ak = bT
	al = g
	am = h
	an = i
	ao = c
	ap = d
	aq = bT
	ar = bT
	as = bT
	at = bT
	goto c
eB:
	jG = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if jE != 0 {
		goto eC
	}
	jH = jG
eD:
	rK = m.Env.PyLong_FromLong(m, jH+-1)
	a = m.M
	k = rK
	goto p
ey:
	rH = m.G10
	if jC != rH {
		goto eE
	}
	t4 = *(*float64)(unsafe.Add(a, uint32(K)+8))
	rI = m.Env.PyFloat_FromDouble(m, base.F64_add(t4, float64(-1)))
	a = m.M
	k = rI
	goto p
ez:
	jE = fe & 2
	jF = int32(uint32(fe) >> 3)
	if jF == 1 {
		goto eB
	}
	if jF != 2 {
		goto eF
	}
	tW = int64(*(*uint32)(unsafe.Add(a, uint32(K)+16)))
	tX = int64(*(*uint32)(unsafe.Add(a, uint32(K)+12)))
	nm = tW<<30 | tX
	if jE != 0 {
		goto eG
	}
	nn = nm
eH:
	rC = m.Env.PyLong_FromLongLong(m, nn+-1)
	a = m.M
	k = rC
	goto p
eF:
	rD = m.G26
	rE = *(*int32)(unsafe.Add(a, uint32(rD)+48))
	rF = *(*int32)(unsafe.Add(a, uint32(rE)+4))
	rG = m.T0[rF].(func(*base.Module, int32, int32) int32)(m, K, jD)
	a = m.M
	k = rG
	goto p
eG:
	nn = 0 - nm
	goto eH
eE:
	rJ = m.Env.PyNumber_Subtract(m, K, jD)
	a = m.M
	k = rJ
	goto p
eC:
	jH = 0 - jG
	goto eD
eA:
	jI = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < jI {
		goto bI
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = jJ
	if jJ != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bI:
	rL = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(rL)+uint32(_consts[75])))
	rM = m.G5
	if aD == rM {
		goto bJ
	}
	if k == aD {
		goto e
	}
	jK = *(*int32)(unsafe.Add(a, uint32(k)+4))
	rN = m.G10
	if jK != rN {
		goto eI
	}
	cr = *(*float64)(unsafe.Add(a, uint32(k)+8))
	ff = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if 15 < uint32(ff) {
		goto eJ
	}
	rO = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	if base.F64_ge(cr, base.F64_convert_i32_s(rO*(1-ff&3))) == 0 {
		x = k
		goto b
	}
e:
	jX = m.G1
	r1 = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[71])))
	fm = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[114])))
	r2 = *(*int32)(unsafe.Add(a, uint32(fm)+12))
	cL = m.Env.X_PyDict_GetItem_KnownHash(m, r1, fm, r2)
	a = m.M
	if cL == 0 {
		goto eK
	}
	jY = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < jY {
		aF = cL
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = jY + 1
	aF = cL
bK:
	r6 = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	r7 = m.G12
	if r6 == r7 {
		goto eL
	}
	j5 = -2147483647
	cM = aF
	bU = 0
	j6 = b + 8
eM:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bU
	L = Fn8758(m, cM, j6, j5)
	a = m.M
	if bU == 0 {
		goto ad
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < j7 {
		goto ad
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = j8
	if j8 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
ad:
	j9 = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < j9 {
		goto bL
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = ka
	if ka != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
bL:
	if L == 0 {
		goto ae
	}
	fp = *(*int32)(unsafe.Add(a, uint32(L)+4))
	r8 = m.G27
	if fp != r8 {
		goto eN
	}
	kb = *(*int32)(unsafe.Add(a, uint32(L)))
	if kb <= 1073741823 {
		goto eO
	}
	a2 = L
af:
	sl = m.G1
	sm = *(*int32)(unsafe.Add(a, uint32(sl)+uint32(_consts[115])))
	aG = m.Env.PyUnicode_Concat(m, sm, a2)
	a = m.M
	if aG != 0 {
		goto eP
	}
	fr = 0
	ce = b
	cf = f
	cg = 2959
	ch = fr
	ci = k
	cj = g
	ck = h
	cl = i
	cm = c
	cn = d
	co = fr
	cp = fr
	cq = a2
	goto J
bM:
	if jW == 0 {
		x = k
		goto b
	}
	goto e
w:
	jW = int32(uint32(d0^-1) >> 31)
	goto bM
ag:
	if cK == 0 {
		goto e
	}
	if cH&2 != 0 {
		goto eQ
	}
	jV = cK
eR:
	d0 = jV
	goto w
eS:
	rZ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	r0 = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	cK = rZ - r0
	goto ag
x:
	if 0 <= cJ {
		jW = cJ
		goto bM
	}
	n = b
	o = f
	p = 2958
	q = 0
	r = k
	s = g
	t = h
	u = i
	v = c
	w = d
	goto a
bJ:
	rX = m.Env.PyObject_RichCompare(m, k, aD, int32(5))
	a = m.M
	rY = Fn8919(m, rX)
	a = m.M
	cJ = rY
	goto x
eI:
	rU = m.G26
	if jK != rU {
		goto bJ
	}
	cH = *(*int32)(unsafe.Add(a, uint32(k)+8))
	fg = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if cH != fg {
		goto eT
	}
	cI = int32(uint32(cH) >> 3)
eU:
	if cI == 0 {
		goto e
	}
	if cI == 1 {
		goto eS
	}
	jT = cI<<2 + 8
	fi = cI
	fj = k + jT
	fk = aD + jT
eV:
	rV = *(*int32)(unsafe.Add(a, uint32(fj)))
	rW = *(*int32)(unsafe.Add(a, uint32(fk)))
	fl = rV - rW
	if uint32(fi) < 2 {
		cK = fl
		goto ag
	}
	jU = -4
	if fl == 0 {
		fi = fi + -1
		fj = fj + jU
		fk = fk + jU
		goto eV
	}
	cK = fl
	goto ag
eJ:
	if uint64(base.I64_reinterpret_f64(cr)<<1) < 18437736874454810624 {
		goto eW
	}
	if base.F64_ge(cr, float64(0)) != 0 {
		goto e
	}
	x = k
	goto b
eW:
	jL = ff & 3
	if base.F64_ge(cr, float64(0)) == 0 {
		goto eX
	}
	if 1 < uint32(jL) {
		goto e
	}
	if base.F64_lt(cr, float64(1.073741824e+09)) != 0 {
		x = k
		goto b
	}
eY:
	aE = m.Env.PyObject_RichCompare(m, k, aD, int32(5))
	a = m.M
	if aE != 0 {
		goto eZ
	}
	n = b
	o = f
	p = 2958
	q = 0
	r = k
	s = g
	t = h
	u = i
	v = c
	w = d
	goto a
eX:
	if jL == 0 {
		x = k
		goto b
	}
	if base.F64_gt(cr, float64(-1.073741824e+09)) != 0 {
		goto e
	}
	goto eY
eZ:
	rP = m.G18
	if aE == rP {
		goto bN
	}
	rQ = m.G17
	if aE == rQ {
		goto bN
	}
	rR = m.G5
	if aE != rR {
		goto e0
	}
bN:
	rS = m.G18
	dZ = base.B2i32(aE == rS)
e1:
	jM = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < jM {
		cJ = dZ
		goto x
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = jN
	if jN != 0 {
		cJ = dZ
		goto x
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	cJ = dZ
	goto x
e0:
	rT = m.Env.PyObject_IsTrue(m, aE)
	a = m.M
	dZ = rT
	goto e1
eT:
	jO = 3
	fh = cH & jO
	jP = fg & jO
	if !(uint32(fh) <= uint32(jP)) {
		d0 = -1
		goto w
	}
	if !(uint32(jP) <= uint32(fh)) {
		d0 = 1
		goto w
	}
	jQ = 3
	jR = int32(uint32(cH) >> (uint(jQ) % 32))
	jS = (jR - int32(uint32(fg)>>(uint(jQ)%32))) * (1 - fh)
	if jS != 0 {
		d0 = jS
		goto w
	}
	cI = jR
	goto eU
eQ:
	jV = 0 - cK
	goto eR
ae:
	n = b
	o = f
	p = 2959
	q = 0
	r = k
	s = g
	t = h
	u = i
	v = c
	w = d
	goto a
eK:
	jZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if jZ == 0 {
		goto e2
	}
	r3 = m.G22
	r4 = *(*int32)(unsafe.Add(a, uint32(r3)))
	r5 = m.Env.PyErr_GivenExceptionMatches(m, jZ, r4)
	a = m.M
	if r5 == 0 {
		goto ae
	}
	m.Env.PyErr_Clear(m)
	a = m.M
e2:
	j0 = Fn8768(m, fm)
	a = m.M
	if j0 == 0 {
		goto ae
	}
	aF = j0
	goto bK
eL:
	fn = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	fo = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	j1 = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < j1 {
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(fo))) = j1 + 1
e3:
	j2 = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < j2 {
		goto e4
	}
	*(*int32)(unsafe.Add(a, uint32(fn))) = j2 + 1
e4:
	j3 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < j3 {
		goto bO
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = j4
	if j4 != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bO:
	j5 = 2
	cM = fn
	bU = fo
	j6 = b + 4
	goto eM
bP:
	ma = 2959
	mb = k
	mc = g
	md = h
	me = i
	mf = c
	mg = kk
	goto au
bQ:
	if 1073741823 < fq {
		a2 = d2
		goto af
	}
	kd = fq + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = kd
	if kd != 0 {
		a2 = d2
		goto af
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	a2 = d2
	goto af
eN:
	r9 = m.G26
	if fp != r9 {
		goto e5
	}
	sa = m.G26
	sb = *(*int32)(unsafe.Add(a, uint32(sa)+44))
	sc = m.T0[sb].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	d1 = sc
bR:
	if d1 == 0 {
		kk = L
		goto bP
	}
	sk = *(*int32)(unsafe.Add(a, uint32(L)))
	fq = sk
	d2 = d1
	goto bQ
eO:
	kc = kb + 1
	*(*int32)(unsafe.Add(a, uint32(L))) = kc
	fq = kc
	d2 = L
	goto bQ
e5:
	sd = m.G10
	if fp == sd {
		se = m.G10
		sf = *(*int32)(unsafe.Add(a, uint32(se)+44))
		sg = m.T0[sf].(func(*base.Module, int32) int32)(m, L)
		a = m.M
		d1 = sg
		goto bR
	}
	sh = m.G1
	si = *(*int32)(unsafe.Add(a, uint32(sh)+uint32(_consts[80])))
	sj = m.Env.PyObject_Format(m, L, si)
	a = m.M
	d1 = sj
	goto bR
eP:
	ke = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ke {
		goto bS
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = kf
	if kf != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bS:
	kg = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if kg <= d3 {
		goto bT
	}
	if d3 <= kg>>1 {
		goto bT
	}
	kh = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < kh {
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = kh + 1
e6:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d3 + 1
	sn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(sn+d3<<2))) = aG
e7:
	ki = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ki {
		x = k
		goto b
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = kj
	if kj != 0 {
		x = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	x = k
	goto b
bT:
	so = m.Env.PyList_Append(m, c, aG)
	a = m.M
	if so == -1 {
		kk = aG
		goto bP
	}
	goto e7
er:
	n = b
	o = f
	p = 2964
	q = kw
	r = 0
	s = g
	t = h
	u = i
	v = c
	w = d
	goto a
ep:
	kM = *(*int32)(unsafe.Add(a, uint32(y)+4))
	sE = m.G26
	sF = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(sF)+uint32(_consts[75])))
	if kM != sE {
		goto e8
	}
	fs = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if fs&1 == 0 {
		goto e9
	}
	kN = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < kN {
		bY = bW
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = kN + 1
	bY = bW
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bY
	kS = m.G1
	sP = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = sP
	kT = b + 8
	sQ = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[101])))
	sR = m.G46
	ft = *(*int32)(unsafe.Add(a, uint32(sR)+4))
	if sQ != ft {
		goto fa
	}
	kU = 24
fb:
	sU = m.G46
	kV = *(*int32)(unsafe.Add(a, uint32(sU+kU)))
	if kV == 0 {
		goto bV
	}
	sV = m.G46
	sW = m.T0[kV].(func(*base.Module, int32, int32, int32, int32) int32)(m, sV, kT, -2147483646, 0)
	a = m.M
	a3 = sW
fc:
	kW = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < kW {
		goto bW
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = kX
	if kX != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
bW:
	fu = 0
	kY = 2967
	if a3 == fu {
		eg = kY
		eh = y
		ei = x
		ej = g
		ek = h
		el = i
		em = c
		en = A
		eo = fu
		goto s
	}
	T = m.Env.PyObject_GetIter(m, a3)
	a = m.M
	if T != 0 {
		goto fd
	}
	b0 = b
	b1 = f
	b2 = kY
	b3 = y
	b4 = x
	b5 = g
	b6 = h
	b7 = i
	b8 = c
	b9 = d
	ca = a3
	cb = A
	cc = fu
	cd = 0
	goto H
bX:
	eg = 2967
	eh = y
	ei = x
	ej = g
	ek = h
	el = i
	em = c
	en = A
	eo = 0
	goto s
q:
	if bX == 0 {
		goto bX
	}
	bY = bX
	goto bU
fe:
	kQ = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if kO != 0 {
		goto ff
	}
	kR = kQ
fg:
	sO = m.Env.PyLong_FromLong(m, kR+1)
	a = m.M
	bX = sO
	goto q
e8:
	sL = m.G10
	if kM != sL {
		goto fh
	}
	t5 = *(*float64)(unsafe.Add(a, uint32(y)+8))
	sM = m.Env.PyFloat_FromDouble(m, base.F64_add(t5, float64(1)))
	a = m.M
	bX = sM
	goto q
e9:
	kO = fs & 2
	kP = int32(uint32(fs) >> 3)
	if kP == 1 {
		goto fe
	}
	if kP != 2 {
		goto fi
	}
	tY = int64(*(*uint32)(unsafe.Add(a, uint32(y)+16)))
	tZ = int64(*(*uint32)(unsafe.Add(a, uint32(y)+12)))
	no = tY<<30 | tZ
	if kO != 0 {
		goto fj
	}
	np = no
fk:
	sG = m.Env.PyLong_FromLongLong(m, np+1)
	a = m.M
	bX = sG
	goto q
fi:
	sH = m.G26
	sI = *(*int32)(unsafe.Add(a, uint32(sH)+48))
	sJ = *(*int32)(unsafe.Add(a, uint32(sI)))
	sK = m.T0[sJ].(func(*base.Module, int32, int32) int32)(m, y, bW)
	a = m.M
	bX = sK
	goto q
fj:
	np = 0 - no
	goto fk
fh:
	sN = m.Env.PyNumber_Add(m, y, bW)
	a = m.M
	bX = sN
	goto q
ff:
	kR = 0 - kQ
	goto fg
bV:
	sX = m.G46
	sY = m.Env.PyObject_VectorcallDict(m, sX, kT, int32(-2147483646), int32(0))
	a = m.M
	a3 = sY
	goto fc
fa:
	sS = int32(*(*uint8)(unsafe.Add(a, uint32(ft)+85)))
	if sS&8 == 0 {
		goto bV
	}
	sT = *(*int32)(unsafe.Add(a, uint32(ft)+28))
	kU = sT
	goto fb
fd:
	kZ = 2967
	sZ = *(*int32)(unsafe.Add(a, uint32(T)+4))
	k0 = *(*int32)(unsafe.Add(a, uint32(sZ)+112))
	if k0 == 0 {
		k1 = 0
		af = T
		ag = b
		ah = f
		ai = kZ
		aj = y
		ak = x
		al = g
		am = h
		an = i
		ao = c
		ap = d
		aq = a3
		ar = A
		as = k1
		at = k1
		goto c
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < k2 {
		goto bY
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = k3
	if k3 != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
bY:
	a4 = 0
fl:
	B = m.T0[k0].(func(*base.Module, int32) int32)(m, T)
	a = m.M
	if B != 0 {
		goto fm
	}
	k4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k4 == 0 {
		goto fn
	}
	s0 = m.G25
	s1 = *(*int32)(unsafe.Add(a, uint32(s0)))
	s2 = Fn8789(m, k4, s1)
	a = m.M
	if s2 == 0 {
		goto fo
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fn:
	k5 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < k5 {
		goto bZ
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = k6
	if k6 != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bZ:
	Fn8733(m, a4)
	a = m.M
	k7 = m.Env.PyNumber_InPlaceAdd(m, c, A)
	a = m.M
	if k7 == 0 {
		goto bX
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < k8 {
		goto b0
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = k9
	if k9 != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
b0:
	la = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < la {
		goto b1
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = lb
	if lb != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b1:
	a5 = y
	a6 = x
	ae = k7
	goto aA
f:
	lB = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < lB {
		bm = T
		bn = 2967
		bo = y
		bp = x
		bq = g
		br = h
		bs = i
		bt = c
		bu = d
		bv = aJ
		bw = A
		bx = aK
		by = aL
		goto i
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = lC
	lD = 2967
	if lC == 0 {
		mz = aI
		mA = T
		mB = lD
		mC = y
		mD = x
		mE = g
		mF = h
		mG = i
		mH = c
		mI = d
		mJ = aJ
		mK = A
		mL = aK
		mM = aL
		goto al
	}
	bm = T
	bn = lD
	bo = y
	bp = x
	bq = g
	br = h
	bs = i
	bt = c
	bu = d
	bv = aJ
	bw = A
	bx = aK
	by = aL
	goto i
fp:
	aI = B
	aJ = lA
	aK = bj
	aL = d7
	goto f
ah:
	ln = m.G1
	ts = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ts
	tt = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = tt
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = U
	lo = *(*int32)(unsafe.Add(a, uint32(U)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aH
	tu = *(*int32)(unsafe.Add(a, uint32(U)+8))
	tv = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	lp = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	lq = 25
	lr = 31
	ls = 2
	lt = 7
	bj = Fn8938(m, b+48, 4, tu+tv+12, lp<<(uint(lq)%32)>>(uint(lr)%32)+int32(uint32(lp)>>(uint(ls)%32))&lt|(lo<<(uint(lq)%32)>>(uint(lr)%32)+int32(uint32(lo)>>(uint(ls)%32))&lt))
	a = m.M
	if bj != 0 {
		goto fq
	}
	aI = B
	aJ = U
	aK = 0
	aL = aH
	goto f
fo:
	eb = 0
	if a4 != 0 {
		aI = a4
		aJ = eb
		aK = eb
		aL = eb
		goto f
	}
	lm = 0
	af = T
	ag = b
	ah = f
	ai = kZ
	aj = y
	ak = x
	al = g
	am = h
	an = i
	ao = c
	ap = d
	aq = lm
	ar = A
	as = eb
	at = lm
	goto c
fm:
	if a4 == 0 {
		goto ai
	}
	lc = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < lc {
		goto ai
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = ld
	if ld != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
ai:
	d7 = 0
	bZ = Fn9102(m, y, B)
	a = m.M
	if bZ == 0 {
		le = 0
		aI = B
		aJ = le
		aK = le
		aL = d7
		goto f
	}
	N = Fn9110(m, bZ)
	a = m.M
	if N == 0 {
		aI = B
		aJ = bZ
		aK = 0
		aL = d7
		goto f
	}
	lf = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < lf {
		goto b2
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = lg
	if lg != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
b2:
	fv = *(*int32)(unsafe.Add(a, uint32(N)+4))
	s3 = m.G27
	if fv != s3 {
		goto fr
	}
	lh = *(*int32)(unsafe.Add(a, uint32(N)))
	if lh <= 1073741823 {
		goto fs
	}
	U = N
aj:
	fx = *(*int32)(unsafe.Add(a, uint32(B)+4))
	tg = m.G27
	if fx != tg {
		goto ft
	}
	ll = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ll {
		aH = B
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ll + 1
	aH = B
	goto ah
b3:
	if 1073741823 < fw {
		U = d9
		goto aj
	}
	lk = fw + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = lk
	if lk != 0 {
		U = d9
		goto aj
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	U = d9
	goto aj
fr:
	s4 = m.G26
	if fv != s4 {
		goto fu
	}
	s5 = m.G26
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)+44))
	s7 = m.T0[s6].(func(*base.Module, int32) int32)(m, N)
	a = m.M
	d8 = s7
b4:
	if d8 != 0 {
		goto fv
	}
	lj = 0
	aI = B
	aJ = lj
	aK = lj
	aL = N
	goto f
fs:
	li = lh + 1
	*(*int32)(unsafe.Add(a, uint32(N))) = li
	d9 = N
	fw = li
	goto b3
fu:
	s8 = m.G10
	if fv == s8 {
		s9 = m.G10
		ta = *(*int32)(unsafe.Add(a, uint32(s9)+44))
		tb = m.T0[ta].(func(*base.Module, int32) int32)(m, N)
		a = m.M
		d8 = tb
		goto b4
	}
	tc = m.G1
	td = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[80])))
	te = m.Env.PyObject_Format(m, N, td)
	a = m.M
	d8 = te
	goto b4
fv:
	tf = *(*int32)(unsafe.Add(a, uint32(N)))
	d9 = d8
	fw = tf
	goto b3
ft:
	th = m.G26
	if fx != th {
		goto fw
	}
	ti = m.G26
	tj = *(*int32)(unsafe.Add(a, uint32(ti)+44))
	tk = m.T0[tj].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	ea = tk
b5:
	if ea != 0 {
		aH = ea
		goto ah
	}
	aI = B
	aJ = U
	aK = 0
	aL = d7
	goto f
fw:
	tl = m.G10
	if fx == tl {
		tm = m.G10
		tn = *(*int32)(unsafe.Add(a, uint32(tm)+44))
		to = m.T0[tn].(func(*base.Module, int32) int32)(m, B)
		a = m.M
		ea = to
		goto b5
	}
	tp = m.G1
	tq = *(*int32)(unsafe.Add(a, uint32(tp)+uint32(_consts[80])))
	tr = m.Env.PyObject_Format(m, B, tq)
	a = m.M
	ea = tr
	goto b5
fq:
	lu = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < lu {
		goto b6
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = lv
	if lv != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
b6:
	lw = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < lw {
		goto b7
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = lx
	if lx != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
b7:
	tw = *(*int32)(unsafe.Add(a, uint32(A)+16))
	fy = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if tw <= fy {
		goto fx
	}
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = fy + 1
	tx = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(tx+fy<<2))) = bj
	ec = 0
ak:
	lA = 0
	if ec == lA {
		a4 = B
		goto fl
	}
	goto fp
fx:
	fz = m.Env.PyList_Append(m, A, bj)
	a = m.M
	ly = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < ly {
		ec = fz
		goto ak
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = lz
	if lz != 0 {
		ec = fz
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	ec = fz
	goto ak
cp:
	lE = m.Env.PyObject_IsTrue(m, l2)
	a = m.M
	if 0 <= lE {
		lF = lE
		goto cq
	}
	n = b
	o = f
	p = 2969
	q = a5
	r = a6
	s = g
	t = h
	u = i
	v = ae
	w = d
	goto a
cr:
	a7 = m.Env.PyList_New(m, int32(2))
	a = m.M
	if a7 == 0 {
		n = b
		o = f
		p = 2971
		q = a5
		r = a6
		s = g
		t = h
		u = i
		v = ae
		w = d
		goto a
	}
	tC = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(tC)+uint32(_consts[119])))
	lG = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < lG {
		lH = fA
		goto fy
	}
	*(*int32)(unsafe.Add(a, uint32(fA))) = lG + 1
	tD = m.G1
	tE = *(*int32)(unsafe.Add(a, uint32(tD)+uint32(_consts[119])))
	lH = tE
fy:
	lI = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	*(*int32)(unsafe.Add(a, uint32(lI))) = lH
	tF = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(tF)+uint32(_consts[120])))
	lJ = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < lJ {
		lK = fB
		lL = lI
		goto fz
	}
	*(*int32)(unsafe.Add(a, uint32(fB))) = lJ + 1
	tG = m.G1
	tH = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[120])))
	tI = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	lK = tH
	lL = tI
fz:
	*(*int32)(unsafe.Add(a, uint32(lL)+4)) = lK
	ee = m.Env.PyNumber_InPlaceAdd(m, ae, a7)
	a = m.M
	if ee == 0 {
		ef = 0
		af = a7
		ag = b
		ah = f
		ai = 2971
		aj = a5
		ak = a6
		al = g
		am = h
		an = i
		ao = ae
		ap = d
		aq = ef
		ar = ef
		as = ef
		at = ef
		goto c
	}
	lM = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < lM {
		goto b8
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = lN
	if lN != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
b8:
	lO = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < lO {
		bk = ee
		goto O
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = lP
	if lP != 0 {
		bk = ee
		goto O
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	bk = ee
	goto O
cs:
	lQ = m.G1
	tL = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = tL
	tM = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = tM
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a8
	tN = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	lR = *(*int32)(unsafe.Add(a, uint32(a8)+16))
	lS = Fn8938(m, b+68, 3, tN+8, lR<<25>>31+int32(uint32(lR)>>2)&7)
	a = m.M
	if lS == 0 {
		eg = 2973
		eh = a5
		ei = a6
		ej = g
		ek = h
		el = i
		em = bk
		en = a8
		eo = 0
		goto s
	}
	lT = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < lT {
		goto b9
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = lU
	if lU != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
b9:
	mY = b
	mZ = lS
	dl = a5
	dm = a6
	dn = g
	do = h
	dp = i
	dq = bk
	dr = d
	goto cb
cf:
	my = mw + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = my
	eu = 0
	if my != 0 {
		bm = aN
		bn = aO
		bo = eu
		bp = eu
		bq = aX
		br = aP
		bs = aQ
		bt = aR
		bu = aS
		bv = aT
		bw = aU
		bx = aV
		by = aW
		goto i
	}
	mz = aM
	mA = aN
	mB = aO
	mC = eu
	mD = eu
	mE = aX
	mF = aP
	mG = aQ
	mH = aR
	mI = aS
	mJ = aT
	mK = aU
	mL = aV
	mM = aW
	goto al
}
func Fn10189(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var dK, b, aX, aY, ac, dL, ax, ay, dM, dN, x, dO, aZ, dP, a0, az int32
	var a1, dQ, a2, dR, a3, aA, a4, dS, a5, dT, a6, aB, a7, dU, a8, dV int32
	var a9, aC, ba, dW, bb, dX, bc, aD, bd, dY, be, dZ, bf, bg, d0, q int32
	var d1, bh, bi, d2, bj, d3, bk, ad, d4, d5, bl, d6, d7, d8, bm, d9 int32
	var ea, eb, B, ec, ed, ae, ee, ef, eg, bn, bo, af, bp, bq, ag, br int32
	var bs, ah, bt, bu, ai, bv, bw, aj, bx, by, bz, bA, bB, C, D, E int32
	var F, G, r, bC, ak, bD, eh, bE, bF, s, ei, ej, bG, bH, bI, bJ int32
	var bK, c, bL, bM, bN, bO, bP, bQ, ek, aE, el, H, em, en, n, eo int32
	var ep, aF, aG, bR, bS, bT, bU, I, bV, aH, bW, eq, er, J, bX, bY int32
	var bZ, b0, b1, i, b2, b3, es, aI, et, K, b4, b5, eu, ev, ew, b6 int32
	var t, b7, b8, b9, ca, cb, L, ex, ey, o, ez, eA, aJ, cc, cd, ce int32
	var aK, aL, cf, cg, ch, ci, N, cj, aM, ck, eB, eC, O, cl, cm, cn int32
	var co, cp, cq, al, aN, cr, eD, cs, ct, P, eE, eF, cu, cv, cw, cx int32
	var u, cy, eG, Q, eH, eI, eJ, eK, eL, j, cz, cA, eM, eN, cB, eO int32
	var eP, eQ, R, am, cC, cD, cE, eR, eS, cF, g, cG, cH, eT, eU, eV int32
	var eW, cI, cJ, cK, cL, S, eX, eY, p, eZ, e0, aO, aP, cM, cN, cO int32
	var cP, T, cQ, aQ, cR, e1, e2, U, cS, cT, cU, cV, cW, e3, cX, e4 int32
	var aR, e5, V, cY, cZ, e6, e7, e8, c0, k, e9, c1, fa, c2, fb, fc int32
	var l, c3, c4, fd, fe, aS, aT, c5, c6, c7, c8, y, W, c9, da, ff int32
	var fg, fh, fi, an, db, dc, dd, de, df, dg, fj, fk, fl, fm, fn, fo int32
	var fp, fq, fr, fs, ft, dh, di, fu, fv, ao, dj, aU, dk, dl, f, aV int32
	var dm, fw, fx, fy, dn, fz, fA, fB, X, fC, fD, fE, fF, h, Y, Z int32
	var z, A, do, dp, aa, ab, dq, dr, d, e, ds, v, w, dt, du, ap int32
	var dv, dw, aq, dx, dy, ar, dz, dA, as, dB, dC, at, dD, dE, au, dF int32
	var dG, dH, dI, av int32
	var aW, fG, fH, fI, aw, dJ int64
	_, _, _, _ = eg, ei, eE, eS
	dK = m.G0
	b = dK - 96
	m.G0 = b
	aW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aX {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aX + 1
X:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dL
	fG = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fI
	if l2 == 0 {
		goto v
	}
	ax = m.Env.PyDict_Size(m, l2)
	a = m.M
	if ax <= -1 {
		goto b
	}
	if ax == 0 {
		goto v
	}
	ay = 0
	dM = m.G1
	dN = Fn10181(m, l2, ay, b+32, b+64, ay, ax, dM+39035)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if dN < ay {
		goto Y
	}
	if x != 0 {
		az = x
		goto Z
	}
	dO = m.G17
	aZ = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < aZ {
		goto aa
	}
	dP = m.G17
	*(*int32)(unsafe.Add(a, uint32(dP))) = aZ + 1
aa:
	a0 = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a0
	az = a0
Z:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if a1 != 0 {
		aA = a1
		goto ab
	}
	dQ = m.G17
	a2 = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < a2 {
		goto ac
	}
	dR = m.G17
	*(*int32)(unsafe.Add(a, uint32(dR))) = a2 + 1
ac:
	a3 = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a3
	aA = a3
ab:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a4 != 0 {
		aB = a4
		goto ad
	}
	dS = m.G17
	a5 = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < a5 {
		goto ae
	}
	dT = m.G17
	*(*int32)(unsafe.Add(a, uint32(dT))) = a5 + 1
ae:
	a6 = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a6
	aB = a6
ad:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if a7 != 0 {
		aC = a7
		goto af
	}
	dU = m.G18
	a8 = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < a8 {
		goto ag
	}
	dV = m.G18
	*(*int32)(unsafe.Add(a, uint32(dV))) = a8 + 1
ag:
	a9 = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a9
	aC = a9
af:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ba != 0 {
		aD = ba
		goto ah
	}
	dW = m.G5
	bb = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < bb {
		goto ai
	}
	dX = m.G5
	*(*int32)(unsafe.Add(a, uint32(dX))) = bb + 1
ai:
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bc
	aD = bc
ah:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bd != 0 {
		C = bd
		D = az
		E = aA
		F = aB
		G = aC
		r = aD
		goto w
	}
	dY = m.G17
	be = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < be {
		goto aj
	}
	dZ = m.G17
	*(*int32)(unsafe.Add(a, uint32(dZ))) = be + 1
aj:
	bf = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bf
	C = bf
	D = az
	E = aA
	F = aB
	G = aC
	r = aD
w:
	bC = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[126])))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[127])))
	if bD < 1 {
		goto x
	}
	eh = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	if eh != 32 {
		goto x
	}
	bE = m.G1
	bF = bD + -1
	*(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[127]))) = bF
	s = *(*int32)(unsafe.Add(a, uint32(bE+1049380+bF<<2)+1348))
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = aw
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = aw
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = aw
	*(*int64)(unsafe.Add(a, uint32(s))) = aw
	ei = m.Env.PyObject_Init(m, s, ak)
	a = m.M
	m.Env.PyObject_GC_Track(m, s)
	a = m.M
	c = s
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = D
	bL = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bL {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bL + 1
al:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = E
	bM = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bM {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bM + 1
am:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = F
	bN = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bN {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bN + 1
an:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = G
	bO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bO {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bO + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	bP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bP {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bP + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l1
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < bQ {
		aE = l1
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = bQ + 1
	ek = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aE = ek
aq:
	el = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	if el != 0 {
		goto ar
	}
	H = 72
	em = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[128])))
	n = Fn10053(m, en)
	a = m.M
	if n == 0 {
		d = c
		e = H
		goto a
	}
	eo = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ep = m.G12
	if eo == ep {
		goto as
	}
	I = n
	bV = b + 36
	aH = 0
	bW = -2147483647
at:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aH
	eq = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = er
	J = Fn10059(m, I, bV, bW)
	a = m.M
	Fn10036(m, aH)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bX {
		goto y
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bY
	if bY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
y:
	if J == 0 {
		d = c
		e = H
		goto a
	}
	bZ = 0
	Fn10095(m, J, bZ, bZ)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b0 {
		d = c
		e = H
		goto a
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b1
	if b1 != 0 {
		d = c
		e = H
		goto a
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	d = c
	e = H
a:
	ds = m.G1
	Fn10060(m, ds+39006, e, ds+1596)
	a = m.M
	v = 0
	w = d
c:
	dt = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dt {
		goto z
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = du
	if du != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
z:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ap == 0 {
		goto f
	}
	dv = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dv {
		goto f
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dw
	if dw != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
f:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aq == 0 {
		goto g
	}
	dx = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dx {
		goto g
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dy
	if dy != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
g:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ar == 0 {
		goto h
	}
	dz = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dz {
		goto h
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dA
	if dA != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
h:
	as = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if as == 0 {
		goto i
	}
	dB = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dB {
		goto i
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dC
	if dC != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
i:
	at = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if at == 0 {
		goto j
	}
	dD = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dD {
		goto j
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dE
	if dE != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
j:
	au = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if au == 0 {
		goto k
	}
	dF = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dF {
		goto k
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dG
	if dG != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
k:
	dH = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741824 <= dH {
		av = v
		goto l
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = dI
	if dI != 0 {
		av = v
		goto l
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
	av = v
l:
	m.G0 = b + 96
	return av
b:
	af = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if af == 0 {
		goto m
	}
	bp = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bp {
		goto m
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bq
	if bq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
m:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ag == 0 {
		goto n
	}
	br = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < br {
		goto n
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bs
	if bs != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
n:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ah == 0 {
		goto o
	}
	bt = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bt {
		goto o
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bu
	if bu != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
o:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ai == 0 {
		goto p
	}
	bv = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bv {
		goto p
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bw
	if bw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
p:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aj == 0 {
		goto q
	}
	bx = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bx {
		goto q
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = by
	if by != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
q:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741824 <= bz {
		goto A
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = bA
	if bA != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
A:
	bB = m.G1
	Fn10060(m, bB+39006, 52, bB+1596)
	a = m.M
	av = 0
	goto l
Y:
	if x == 0 {
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bn {
		goto b
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bo
	if bo != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto b
v:
	if aY < 0 {
		goto au
	}
	bg = 1073741824
	d0 = m.G17
	q = *(*int32)(unsafe.Add(a, uint32(d0)))
	if q < bg {
		goto av
	}
	d1 = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d1
	bi = q
aw:
	d2 = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d2
	ad = bi
B:
	d4 = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d4
	d5 = m.G18
	bl = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < bl {
		goto ax
	}
	d6 = m.G18
	*(*int32)(unsafe.Add(a, uint32(d6))) = bl + 1
ax:
	d7 = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d7
	d8 = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < bm {
		goto ay
	}
	d9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d9))) = bm + 1
ay:
	ea = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ea
	if 1073741823 < ad {
		goto az
	}
	eb = m.G17
	*(*int32)(unsafe.Add(a, uint32(eb))) = ad + 1
az:
	B = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	ec = m.G18
	ed = m.G5
	C = B
	D = B
	E = B
	F = B
	G = ec
	r = ed
	goto w
au:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ae + 39035
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ae + 27635
	ee = m.G15
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = m.Env.PyErr_Format(m, ef, ae+124861, b)
	a = m.M
	goto b
aA:
	bj = m.G17
	*(*int32)(unsafe.Add(a, uint32(bj))) = q + 2
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	if 1073741821 < q {
		ad = 1073741824
		goto B
	}
	d3 = m.G17
	bk = q + 3
	*(*int32)(unsafe.Add(a, uint32(d3))) = bk
	ad = bk
	goto B
av:
	bh = m.G17
	*(*int32)(unsafe.Add(a, uint32(bh))) = q + 1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bh
	if q != 1073741823 {
		goto aA
	}
	bi = bg
	goto aw
x:
	ej = *(*int32)(unsafe.Add(a, uint32(ak)+152))
	bG = m.T0[ej].(func(*base.Module, int32, int32) int32)(m, ak, 0)
	a = m.M
	if bG != 0 {
		c = bG
		goto ak
	}
	bH = 52
	bI = m.G5
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < bJ {
		d = bI
		e = bH
		goto a
	}
	bK = m.G5
	*(*int32)(unsafe.Add(a, uint32(bK))) = bJ + 1
	d = bK
	e = bH
	goto a
ar:
	i = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	b2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b2 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = b2 + 1
aB:
	b3 = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[130])))
	aI = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[131])))
	et = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, es, aI, et)
	a = m.M
	if K == 0 {
		goto aC
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b4 {
		t = K
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = b4 + 1
	t = K
C:
	b7 = m.Env.PyObject_IsInstance(m, i, t)
	a = m.M
	if b7 == -1 {
		aJ = t
		goto D
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b8 {
		goto E
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b9
	if b9 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	ca = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ca {
		goto F
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cb
	if cb != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
F:
	if b7 == 0 {
		goto aD
	}
	L = 74
	ex = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[128])))
	o = Fn10053(m, ey)
	a = m.M
	if o == 0 {
		d = c
		e = L
		goto a
	}
	ez = *(*int32)(unsafe.Add(a, uint32(o)+4))
	eA = m.G12
	if ez == eA {
		goto aE
	}
	N = o
	cj = b + 36
	aM = 0
	ck = -2147483647
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aM
	eB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eC
	O = Fn10059(m, N, cj, ck)
	a = m.M
	Fn10036(m, aM)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cl {
		goto G
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cm
	if cm != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
G:
	if O == 0 {
		d = c
		e = L
		goto a
	}
	cn = 0
	Fn10095(m, O, cn, cn)
	a = m.M
	co = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < co {
		d = c
		e = L
		goto a
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cp
	if cp != 0 {
		d = c
		e = L
		goto a
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	d = c
	e = L
	goto a
as:
	aF = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bR {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bR + 1
aG:
	bS = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bS {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bS + 1
aH:
	bT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bT {
		goto H
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bU
	if bU != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
H:
	I = aF
	bV = b + 32
	aH = aG
	bW = 2
	goto at
r:
	dq = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dq {
		d = c
		e = ab
		goto a
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dr
	if dr != 0 {
		d = c
		e = ab
		goto a
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	d = c
	e = ab
	goto a
aD:
	cq = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[133])))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[134])))
	if cr < 1 {
		goto I
	}
	eD = *(*int32)(unsafe.Add(a, uint32(al)+16))
	if eD != 16 {
		goto I
	}
	cs = m.G1
	ct = cr + -1
	*(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[134]))) = ct
	P = *(*int32)(unsafe.Add(a, uint32(cs+1049380+ct<<2)+1384))
	dJ = 0
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = dJ
	*(*int64)(unsafe.Add(a, uint32(P))) = dJ
	eE = m.Env.PyObject_Init(m, P, al)
	a = m.M
	m.Env.PyObject_GC_Track(m, P)
	a = m.M
	u = P
aI:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = aN
	cy = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cy {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cy + 1
aJ:
	eG = m.G2
	Q = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[135])))
	eI = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[136])))
	eJ = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[137])))
	eK = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[138])))
	eL = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[139])))
	j = Fn10191(m, eH, eG+5560, eI, u, eJ, eK, eL)
	a = m.M
	if j == 0 {
		R = u
		goto s
	}
	cz = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cz {
		goto J
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cA
	if cA != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
J:
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(j)+60)))
	eN = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+60)) = uint8(eN)
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cB
	if eM == cB {
		goto aK
	}
	eO = m.G1
	eP = m.G9
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	m.Env.PyErr_SetString(m, eQ, eO+54900)
	a = m.M
aL:
	aa = j
	ab = 78
	goto r
aE:
	aK = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cf {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = cf + 1
aM:
	cg = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cg {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = cg + 1
aN:
	ch = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ch {
		goto K
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ci
	if ci != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
K:
	N = aK
	cj = b + 32
	aM = aL
	ck = 2
	goto aF
D:
	cc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cc {
		goto L
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cd
	if cd != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
L:
	ce = 73
	if aJ == 0 {
		d = c
		e = ce
		goto a
	}
	aa = aJ
	ab = ce
	goto r
aC:
	b5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b5 == 0 {
		goto aO
	}
	eu = m.G22
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = m.Env.PyErr_GivenExceptionMatches(m, b5, ev)
	a = m.M
	if ew == 0 {
		goto aP
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aO:
	b6 = Fn10063(m, aI)
	a = m.M
	if b6 != 0 {
		t = b6
		goto C
	}
aP:
	aJ = 0
	goto D
aK:
	eR = m.G5
	eS = Fn10078(m, j, eR, b+32)
	a = m.M
	cF = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+60)) = uint8(cF)
	g = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if g == cF {
		goto aL
	}
	cG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cG {
		goto M
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cH
	if cH != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
M:
	eT = m.G18
	if g == eT {
		goto N
	}
	eU = m.G17
	if g == eU {
		goto N
	}
	eV = m.G5
	if g != eV {
		goto aQ
	}
N:
	eW = m.G18
	cJ = base.B2i32(g == eW)
aR:
	cK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cK {
		goto O
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cL
	if cL != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
O:
	if cJ != 0 {
		goto aS
	}
	S = 79
	eX = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[128])))
	p = Fn10053(m, eY)
	a = m.M
	if p == 0 {
		d = c
		e = S
		goto a
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	e0 = m.G12
	if eZ == e0 {
		goto aT
	}
	T = p
	cQ = b + 36
	aQ = 0
	cR = -2147483647
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aQ
	e1 = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e2
	U = Fn10059(m, T, cQ, cR)
	a = m.M
	Fn10036(m, aQ)
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cS {
		goto P
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cT
	if cT != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
P:
	if U == 0 {
		d = c
		e = S
		goto a
	}
	cU = 0
	Fn10095(m, U, cU, cU)
	a = m.M
	cV = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cV {
		d = c
		e = S
		goto a
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cW
	if cW != 0 {
		d = c
		e = S
		goto a
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	d = c
	e = S
	goto a
s:
	am = 78
	cC = m.G1
	Fn10060(m, cC+33848, am, cC+1596)
	a = m.M
	cD = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cD {
		d = c
		e = am
		goto a
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cE
	if cE != 0 {
		d = c
		e = am
		goto a
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	d = c
	e = am
	goto a
I:
	eF = *(*int32)(unsafe.Add(a, uint32(al)+152))
	cu = m.T0[eF].(func(*base.Module, int32, int32) int32)(m, al, 0)
	a = m.M
	if cu != 0 {
		u = cu
		goto aI
	}
	cv = m.G5
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < cw {
		R = cv
		goto s
	}
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(cx))) = cw + 1
	R = cx
	goto s
d:
	do = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < do {
		d = c
		e = A
		goto a
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dp
	if dp != 0 {
		d = c
		e = A
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	d = c
	e = A
	goto a
aQ:
	cI = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= cI {
		cJ = cI
		goto aR
	}
	z = g
	A = 78
	goto d
aS:
	e3 = m.G5
	if r == e3 {
		goto e
	}
	cX = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[130])))
	aR = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[141])))
	e5 = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, e4, aR, e5)
	a = m.M
	if V == 0 {
		goto aV
	}
	cY = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cY {
		k = V
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cY + 1
	k = V
Q:
	e9 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[142])))
	fa = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(fa)+72))
	if c2 == 0 {
		goto aW
	}
	fb = m.T0[c2].(func(*base.Module, int32, int32) int32)(m, k, c1)
	a = m.M
	l = fb
aX:
	if l != 0 {
		goto aY
	}
	aa = k
	ab = 85
	goto r
aT:
	aO = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cM {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = cM + 1
aZ:
	cN = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cN {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cN + 1
a0:
	cO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cO {
		goto R
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cP
	if cP != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
R:
	T = aO
	cQ = b + 32
	aQ = aP
	cR = 2
	goto aU
e:
	f = m.Env.PyDict_New(m)
	a = m.M
	if f != 0 {
		goto a1
	}
	d = c
	e = 92
	goto a
aV:
	cZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cZ == 0 {
		goto S
	}
	e6 = m.G22
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = m.Env.PyErr_GivenExceptionMatches(m, cZ, e7)
	a = m.M
	if e8 != 0 {
		goto a2
	}
	d = c
	e = 85
	goto a
S:
	c0 = Fn10063(m, aR)
	a = m.M
	if c0 != 0 {
		k = c0
		goto Q
	}
	d = c
	e = 85
	goto a
a2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
aW:
	fc = m.Env.PyObject_GetAttr(m, k, c1)
	a = m.M
	l = fc
	goto aX
aY:
	c3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c3 {
		goto T
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c4
	if c4 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
T:
	fd = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fe = m.G12
	if fd == fe {
		goto a3
	}
	y = 0
	W = l
	c9 = b + 36
	da = -2147483646
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	ff = m.G65
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fg
	fh = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fi
	an = Fn10059(m, W, c9, da)
	a = m.M
	if y == 0 {
		goto t
	}
	db = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < db {
		goto t
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dc
	if dc != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
t:
	dd = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dd {
		goto U
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = de
	if de != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
U:
	if an != 0 {
		goto a5
	}
	d = c
	e = 85
	goto a
a3:
	aS = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(l)+12))
	c5 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < c5 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = c5 + 1
a6:
	c6 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < c6 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = c6 + 1
a7:
	c7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c7 {
		goto V
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c8
	if c8 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
V:
	y = aT
	W = aS
	c9 = b + 32
	da = 3
	goto a4
a5:
	df = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < df {
		goto W
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dg
	if dg != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
W:
	fj = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[144])))
	if fk == 0 {
		goto a8
	}
	fl = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fm = m.G17
	if fl != fm {
		fn = m.G1
		fo = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[145])))
		fp = m.G57
		fq = *(*int32)(unsafe.Add(a, uint32(fp)))
		Fn10095(m, fq, fo, 0)
		a = m.M
		d = c
		e = 89
		goto a
	}
a8:
	fr = m.G18
	if r == fr {
		goto a9
	}
	fs = m.G17
	if r != fs {
		goto ba
	}
a9:
	ft = m.G18
	di = base.B2i32(r == ft)
bb:
	fu = m.G18
	fv = m.G17
	if di != 0 {
		goto bc
	}
	ao = fu
bd:
	dj = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dj {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = dj + 1
be:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ao
	dk = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dk {
		goto e
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = dl
	if dl != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	goto e
ba:
	dh = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if 0 <= dh {
		di = dh
		goto bb
	}
	d = c
	e = 90
	goto a
bc:
	ao = fv
	goto bd
a1:
	aV = 92
	dm = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[146])))
	fx = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[147])))
	fy = m.Env.PyDict_SetItem(m, f, fw, fx)
	a = m.M
	if fy < 0 {
		z = f
		A = aV
		goto d
	}
	dn = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[148])))
	fA = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[149])))
	fB = m.Env.PyDict_SetItem(m, f, fz, fA)
	a = m.M
	if fB < 0 {
		z = f
		A = aV
		goto d
	}
	X = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[150])))
	fD = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[139])))
	fE = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[130])))
	fF = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[151])))
	h = Fn10055(m, X+920380, fC, c, fD, fE, fF)
	a = m.M
	if h == 0 {
		z = f
		A = aV
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h)+76)) = f
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = Y + 1
	if Y == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	if Y != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741824 <= Z {
		v = h
		w = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Z + 1
	if Z == 1073741823 {
		v = h
		w = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	if Z != 0 {
		v = h
		w = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	v = h
	w = c
	goto c
}
