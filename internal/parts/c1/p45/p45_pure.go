//go:build !arm64 && !amd64

package p45

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p44"
	"unsafe"
)

func Fn498(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bX, j2, b, c, j3, j4, do, bY, j5, j6, j7, az, j8, j9, ka, kb int32
	var dp, dq, dr, bZ, kc, kd, ds, dt, ai, du, dv, dw, dx, dy, dz, dA int32
	var dB, b0, b1, ke, dC, dD, aA, kf, kg, kh, ki, dE, dF, dG, bc, dH int32
	var dI, kj, kk, S, aB, kl, aC, b2, dJ, dK, km, dL, kn, ko, kp, bd int32
	var kq, dM, kr, ks, dN, dO, kt, b3, ku, aD, dP, dQ, kv, kw, kx, dR int32
	var D, ky, kz, be, b4, dS, dT, dU, dV, aE, dW, dX, dY, kA, dZ, t int32
	var bf, d0, d1, d2, d3, d4, d5, kB, kC, d6, d7, d8, d9, ea, bg, eb int32
	var kD, ec, kE, b5, bh, bi, bj, ed, E, aj, aF, G, ak, kF, kG, ee int32
	var kH, b6, ef, b7, eg, eh, b8, b9, ei, ej, kI, kJ, kK, ca, al, ek int32
	var el, em, en, eo, d, ep, eq, j, er, kL, kM, es, et, cb, eu, kN int32
	var cc, cd, ev, kO, ce, cf, ew, kP, ex, cg, ey, ez, aG, kQ, kR, kS int32
	var kT, ch, eA, eB, eC, kU, kV, kW, ci, cj, ck, cl, cm, eD, bk, eE int32
	var bl, eF, cn, eG, aH, aI, eH, eI, o, eJ, eK, kX, kY, aJ, eL, co int32
	var kZ, eM, T, k0, am, k1, eN, k2, k3, eO, eP, eQ, eR, eS, aK, aL int32
	var bm, k4, eT, eU, bn, eV, eW, eX, bo, eY, eZ, bp, k5, e0, e1, bq int32
	var e2, k6, k7, e3, e4, k8, k9, br, e5, cp, e6, e7, aM, la, lb, lc int32
	var ld, e8, e9, fa, cq, bs, fb, fc, fd, fe, le, lf, lg, lh, bt, ff int32
	var cr, fg, fh, fi, li, fj, lj, fk, cs, fl, fm, lk, fn, ll, ct, lm int32
	var fo, fp, fq, fr, ln, cu, lo, aN, fs, ft, lp, lq, lr, fu, w, ls int32
	var fv, fw, fx, lt, cv, lu, lv, lw, lx, ly, cw, cx, U, lz, lA, fy int32
	var fz, H, cy, fA, fB, cz, lB, fC, lC, lD, fD, fE, lE, lF, lG, lH int32
	var fF, fG, fH, fI, fJ, fK, fL, bu, lI, fM, fN, fO, fP, lJ, cA, lK int32
	var aO, fQ, fR, lL, lM, lN, fS, F, lO, lP, cB, cC, fT, fU, fV, fW int32
	var aP, fX, an, fY, lQ, fZ, lR, f0, f1, f2, f3, f4, f5, f6, bv, f7 int32
	var f8, cD, bw, f9, ga, gb, gc, lS, lT, lU, lV, aQ, gd, cE, ge, gf int32
	var aR, lW, lX, lY, lZ, gg, gh, gi, ao, gj, l3, l4, l5, l6, l7, bx int32
	var k, gk, gl, aS, gm, l8, l9, gn, gp, by, gq, ma, gr, cF, gs, gt int32
	var aT, mb, mc, md, me, gu, cG, gv, gw, mf, mg, mh, gx, bz, gy, cH int32
	var gz, cI, gA, gB, cJ, cK, gC, gD, u, gE, gF, cL, mi, cM, V, aU int32
	var gG, gH, gI, mj, gJ, gK, mk, ml, mm, mn, mo, gL, gM, bA, bB, mp int32
	var mq, aV, gN, mr, gO, gP, cN, bC, gQ, gR, bD, gS, gT, gU, gV, ms int32
	var cO, mt, aW, gW, gX, mu, mv, mw, gY, x, gZ, mx, cP, my, aX, g0 int32
	var g1, mz, mA, mB, g2, z, cQ, g3, g4, g5, g6, mC, mD, mE, mF, aY int32
	var g7, g8, mG, mH, bE, cR, g9, ha, hb, hc, hd, he, aZ, hf, hg, hh int32
	var bF, hi, hj, cS, hk, hl, hm, hn, bG, ho, hp, a0, mI, hq, mJ, W int32
	var y, hr, mK, cT, hs, ht, hu, hv, bH, hw, hx, mL, hy, hz, hA, mM int32
	var hB, hC, bI, hD, hE, hF, mN, mO, mP, mQ, mR, hG, mS, mT, mU, hH int32
	var hI, a1, mV, mW, mX, mY, hJ, hK, hL, hM, hN, hO, hP, mZ, cU, hQ int32
	var m0, hR, m1, cV, m2, m3, X, m4, m5, ap, m6, aq, hS, hT, Y, hU int32
	var hV, hW, hX, cW, m7, hY, m8, m9, na, nb, nc, l, hZ, h0, bJ, nd int32
	var ne, nf, bK, ng, h1, h2, bL, nh, h3, h4, h5, I, h6, ni, nj, a2 int32
	var cX, h7, h8, h9, nk, nl, nm, nn, no, np, nq, nr, ia, ib, ns, ar int32
	var ic, id, J, ie, nt, nu, as, cY, ig, ih, ii, nv, nw, nx, ny, nz int32
	var nA, nB, nC, ij, ik, nD, Z, il, A, im, nE, nF, in, cZ, io, ip int32
	var iq, nG, nH, nI, nJ, nK, nL, nM, nN, a3, aa, ir, K, c0, is, it int32
	var iu, iv, iw, ix, c1, nO, iy, c2, bM, nP, a4, nQ, iz, iA, iB, iC int32
	var iD, iE, iF, bN, iG, iH, B, iI, nR, nS, iJ, c3, iK, iL, iM, nT int32
	var nU, nV, nW, nX, nY, nZ, n0, a5, iN, n1, n2, n3, n4, n5, ab, n6 int32
	var iO, iP, iQ, c4, iR, iS, iT, c5, v, c6, iU, n7, iV, c7, iW, n8 int32
	var iX, c8, iY, n9, iZ, a6, i0, bO, i1, oa, ob, i2, i3, oc, i4, od int32
	var oe, of, a7, og, oh, oi, oj, i5, i6, i7, bP, i8, ok, i9, ol, om int32
	var ja, jb, jc, jd, je, jf, c9, on, oo, op, C, da, oq, or, at, os int32
	var au, jg, bQ, bR, jh, ji, ot, ou, db, dc, jj, jk, jl, jm, a8, jn int32
	var dd, jo, ov, ow, ox, oy, oz, oA, oB, jp, jq, jr, js, jt, ju, jv int32
	var jw, ac, ad, ae, af, de, df, dg, jx, jy, jz, dh, jA, di, av, aw int32
	var jB, dj, ag, ah, jC, p, q, r, n, s, jD, jE, jF, a9, bS, ba int32
	var bT, jG, jH, jI, dk, oC, oD, oE, oF, oG, ax, ay, dl, e, f, g int32
	var h, i, bU, jJ, jK, L, N, O, P, Q, jL, jM, jN, jO, jP, jQ int32
	var R, bb, bV, jR, jS, jT, jU, dm, oH, jV, bW, dn int32
	var oI, oJ, jW, jX, oK, oL, jY, jZ, oM, oN int64
	var oO, oP, j0, j1 float64
	_, _, _, _, _, _, _, _, _, _ = kT, kW, ly, me, mh, mm, mR, na, n5, oG
	bX = 0
	j2 = m.G0
	b = j2 - 240
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bX
	j3 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch j3 {
	case 0:
		goto bD
	case 1:
		goto bE
	default:
		dn = bX
	}
aa:
	m.G0 = b + 240
	return dn
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn294(m, l0)
	a = m.M
	dn = bW
	goto aa
h:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if bV == 0 {
		goto w
	}
	jR = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < jR {
		goto w
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = jS
	if jS != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
w:
	if R == 0 {
		goto x
	}
	jT = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < jT {
		goto x
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = jU
	if jU != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
x:
	dm = 0
	oH = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if oH == dm {
		bW = dm
		goto m
	}
	jV = m.G1
	Fn475(m)
	a = m.M
	Fn277(m, jV+24332, bb, jV+2009)
	a = m.M
	bW = dm
	goto m
i:
	if Q == 0 {
		goto y
	}
	jL = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < jL {
		goto y
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = jM
	if jM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
y:
	if P == 0 {
		goto z
	}
	jN = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < jN {
		goto z
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = jO
	if jO != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
z:
	if L == 0 {
		R = N
		bb = O
		goto h
	}
	jP = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < jP {
		R = N
		bb = O
		goto h
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = jQ
	if jQ != 0 {
		R = N
		bb = O
		goto h
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	R = N
	bb = O
	goto h
a:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if bU == 0 {
		L = e
		N = f
		O = g
		P = h
		Q = i
		goto i
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < jJ {
		L = e
		N = f
		O = g
		P = h
		Q = i
		goto i
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = jK
	if jK != 0 {
		L = e
		N = f
		O = g
		P = h
		Q = i
		goto i
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
	L = e
	N = f
	O = g
	P = h
	Q = i
	goto i
d:
	dl = 0
	e = dl
	f = dl
	g = ax
	h = ay
	i = dl
	goto a
ab:
	ax = 783
	ay = 0
	goto d
n:
	jG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < jG {
		goto ac
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = jH
	if jH != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ac:
	jI = 783
	dk = 0
	oC = Fn281(m)
	a = m.M
	if oC == dk {
		goto bF
	}
	e = ba
	f = dk
	g = jI
	h = a9
	i = d
	goto a
ad:
	jF = 0
	e = jF
	f = jF
	g = 792
	h = bq
	i = d
	goto a
b:
	jD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < jD {
		goto ae
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = jE
	if jE != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ae:
	e = p
	f = 0
	g = q
	h = s
	i = r
	goto a
c:
	jC = 0
	p = jC
	q = ag
	r = d
	n = ah
	s = jC
	goto b
j:
	bm = *(*int32)(unsafe.Add(a, uint32(c)+80))
	k4 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = k4
	if bm == 0 {
		goto A
	}
	eT = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < eT {
		goto A
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = eU
	if eU != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
A:
	bn = *(*int32)(unsafe.Add(a, uint32(c)+100))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = aL
	eV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = eV
	if bn == eV {
		goto B
	}
	eW = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < eW {
		goto B
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = eX
	if eX != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
B:
	bo = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = aK
	if bo == 0 {
		goto C
	}
	eY = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < eY {
		goto C
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = eZ
	if eZ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
C:
	bp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k5 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k5
	if bp == 0 {
		goto D
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < e0 {
		goto D
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = e1
	if e1 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
D:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bq
	e2 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	k6 = m.G5
	if e2 == k6 {
		goto e
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	e3 = m.Env.PySequence_Contains(m, e2, k7)
	a = m.M
	if 0 <= e3 {
		goto bG
	}
	e4 = 0
	e = e4
	f = e4
	g = 785
	h = bq
	i = d
	goto a
af:
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
	aK = eQ
	aL = eR
	goto j
bH:
	o = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if o != 0 {
		goto bI
	}
	ag = 783
	ah = j
	goto c
E:
	eH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eH {
		aK = aH
		aL = aI
		goto j
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eI
	if eI == 0 {
		eQ = aH
		eR = aI
		eS = j
		goto af
	}
	aK = aH
	aL = aI
	goto j
bJ:
	cm = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cm
	eD = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < eD {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = eD + 1
bK:
	bk = *(*int32)(unsafe.Add(a, uint32(j)+20))
	eE = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < eE {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = eE + 1
bL:
	bl = *(*int32)(unsafe.Add(a, uint32(j)+24))
	eF = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < eF {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = eF + 1
bM:
	cn = *(*int32)(unsafe.Add(a, uint32(j)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cn
	eG = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < eG {
		aH = bl
		aI = bk
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = eG + 1
	aH = bl
	aI = bk
	goto E
F:
	p = 0
	q = ci
	r = cj
	n = ck
	s = cl
	goto b
ag:
	er = *(*int32)(unsafe.Add(a, uint32(j)+4))
	kL = m.G13
	if er == kL {
		goto bN
	}
	kM = m.G11
	if er != kM {
		goto bH
	}
	es = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if es != 4 {
		aG = es
		goto ah
	}
	et = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(et)))
	eu = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < eu {
		cc = et
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = eu + 1
	kN = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cc = kN
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cb
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < ev {
		ce = cc
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = ev + 1
	kO = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ce = kO
bP:
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+8))
	ew = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < ew {
		ex = ce
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = ew + 1
	kP = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ex = kP
bQ:
	cg = *(*int32)(unsafe.Add(a, uint32(ex)+12))
	ey = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < ey {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = ey + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cg
	aH = cf
	aI = cd
	goto E
o:
	ek = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ek {
		goto ai
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = el
	if el != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ai:
	em = m.G5
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < en {
		bW = em
		goto m
	}
	eo = m.G5
	*(*int32)(unsafe.Add(a, uint32(eo))) = en + 1
	bW = eo
	goto m
bS:
	ei = m.T0[aj].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	if ei != 0 {
		d = E
		ep = aj
		eq = aF
		j = ei
		goto ag
	}
	ej = m.Env.PyErr_Occurred(m)
	a = m.M
	if ej == 0 {
		al = E
		goto o
	}
	kI = m.G15
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	kK = Fn276(m, ej, kJ)
	a = m.M
	if kK != 0 {
		goto bT
	}
	ca = 0
	e = ca
	f = ca
	g = 783
	h = ca
	i = E
	goto a
aj:
	kF = *(*int32)(unsafe.Add(a, uint32(G)+4))
	kG = m.G11
	ee = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if kF != kG {
		goto bU
	}
	if ee <= ak {
		al = G
		goto o
	}
	kH = *(*int32)(unsafe.Add(a, uint32(G)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(kH+ak<<2)))
	ef = *(*int32)(unsafe.Add(a, uint32(b6)))
	if ef < 1073741824 {
		eh = ef
		b8 = b6
		goto ak
	}
	b9 = b6
al:
	d = G
	ep = 0
	eq = ak + 1
	j = b9
	goto ag
p:
	if aj != 0 {
		goto bS
	}
	G = E
	ak = aF
	goto aj
am:
	ai = c + 88
	if dt == 0 {
		goto bV
	}
	du = *(*int32)(unsafe.Add(a, uint32(ai)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	if dv < 1073741824 {
		dz = du
		dA = ai
		dB = dv
		goto an
	}
	b0 = ai
ao:
	b1 = *(*int32)(unsafe.Add(a, uint32(ai)))
	ke = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ke
	dC = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < dC {
		goto ap
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = dD
	if dD != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
ap:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+40))
	kf = m.G26
	if aA == kf {
		goto aq
	}
	kg = m.G14
	if aA == kg {
		goto aq
	}
	kh = m.G5
	if aA != kh {
		goto bW
	}
aq:
	ki = m.G26
	dG = base.B2i32(aA == ki)
bX:
	if dG == 0 {
		goto bY
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+40))
	dH = *(*int32)(unsafe.Add(a, uint32(bc)))
	if dH <= 1073741823 {
		goto bZ
	}
	aC = bc
	b2 = bc
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = b2
	dJ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dJ {
		goto as
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dK
	if dK != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
as:
	km = m.G14
	dL = *(*int32)(unsafe.Add(a, uint32(km)))
	if 1073741823 < dL {
		goto b0
	}
	kn = m.G14
	*(*int32)(unsafe.Add(a, uint32(kn))) = dL + 1
b0:
	ko = m.G14
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = ko
	kp = m.G5
	bd = *(*int32)(unsafe.Add(a, uint32(kp)))
	if bd < 1073741824 {
		goto b1
	}
	kq = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = kq
at:
	ks = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ks
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dN
	dO = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[0])))
	b3 = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[1])))
	ku = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, kt, b3, ku)
	a = m.M
	if aD == dN {
		goto b2
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dP {
		D = aD
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = dP + 1
	D = aD
au:
	ky = *(*int32)(unsafe.Add(a, uint32(D)+4))
	kz = m.G32
	if ky == kz {
		goto b3
	}
	aE = D
	dW = 0
	dX = b + 164
	dY = -2147483647
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dW
	kA = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = kA
	dZ = 0
	t = Fn261(m, aE, dX, dY, dZ)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if bf == dZ {
		goto G
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < d0 {
		goto G
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = d1
	if d1 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
G:
	d2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < d3 {
		goto av
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = d4
	if d4 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
av:
	if t != 0 {
		goto b5
	}
	ax = 783
	ay = d2
	goto d
bE:
	dr = *(*int32)(unsafe.Add(a, uint32(c)+108))
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bZ
	if l2 == bZ {
		goto b6
	}
	kc = *(*int32)(unsafe.Add(a, uint32(c)+116))
	kd = *(*int32)(unsafe.Add(a, uint32(c)+112))
	E = dr
	aj = kc
	aF = kd
	goto p
bD:
	j4 = m.G5
	if l2 == j4 {
		goto b7
	}
	do = 766
	bY = 0
	if l2 == bY {
		ax = do
		ay = bY
		goto d
	}
	j5 = m.G1
	j6 = m.G16
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	m.Env.PyErr_SetString(m, j7, j5+38944)
	a = m.M
	ax = do
	ay = bY
	goto d
b7:
	az = *(*int32)(unsafe.Add(a, uint32(c)+88))
	j8 = m.G26
	if az == j8 {
		goto aw
	}
	j9 = m.G14
	if az == j9 {
		goto aw
	}
	ka = m.G5
	if az != ka {
		goto b8
	}
aw:
	kb = m.G26
	dt = base.B2i32(az == kb)
	goto am
b8:
	dp = 0
	dq = m.Env.PyObject_IsTrue(m, az)
	a = m.M
	if dp <= dq {
		dt = dq
		goto am
	}
	ax = 777
	ay = dp
	goto d
b6:
	ds = 0
	e = ds
	f = ds
	g = 817
	h = bZ
	i = dr
	goto a
an:
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 1
	b0 = dA
	goto ao
bV:
	dw = c + 44
	dx = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < dy {
		b0 = dw
		goto ao
	}
	dz = dx
	dA = dw
	dB = dy
	goto an
bW:
	dE = 0
	dF = m.Env.PyObject_IsTrue(m, aA)
	a = m.M
	if dE <= dF {
		dG = dF
		goto bX
	}
	ax = 778
	ay = dE
	goto d
bY:
	kj = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[2])))
	S = m.Env.PyObject_GetIter(m, kk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = S
	if S != 0 {
		goto b9
	}
	R = 0
	bb = 778
	goto h
bZ:
	*(*int32)(unsafe.Add(a, uint32(bc))) = dH + 1
	dI = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aC = dI
	b2 = dI
	goto ar
b9:
	aB = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aB {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aB + 1
	if aB == 1073741823 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aB
	if aB != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	kl = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aC = kl
	b2 = S
	goto ar
b1:
	dM = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = dM
	*(*int32)(unsafe.Add(a, uint32(dM))) = bd + 1
	if bd == 1073741823 {
		goto at
	}
	kr = m.G5
	*(*int32)(unsafe.Add(a, uint32(kr))) = bd + 2
	goto at
b2:
	dQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dQ == 0 {
		goto ca
	}
	kv = m.G20
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	kx = m.Env.PyErr_GivenExceptionMatches(m, dQ, kw)
	a = m.M
	if kx == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ca:
	dR = Fn278(m, b3)
	a = m.M
	if dR == 0 {
		goto ab
	}
	D = dR
	goto au
b3:
	be = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = be
	b4 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	dS = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < dS {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = dS + 1
cb:
	dT = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < dT {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = dT + 1
cc:
	dU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dU {
		goto ax
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dV
	if dV != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ax:
	aE = b4
	dW = be
	dX = b + 160
	dY = 2
	goto b4
b5:
	d5 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	kB = m.G11
	if d5 == kB {
		goto cd
	}
	kC = m.G13
	if d5 != kC {
		goto ce
	}
cd:
	d6 = *(*int32)(unsafe.Add(a, uint32(t)))
	if d6 <= 1073741823 {
		goto cf
	}
	G = t
	ak = 0
	goto aj
ay:
	if 1073741823 < b5 {
		E = bh
		aj = bi
		aF = bj
		goto p
	}
	ed = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ed
	if ed != 0 {
		E = bh
		aj = bi
		aF = bj
		goto p
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	E = bh
	aj = bi
	aF = bj
	goto p
ce:
	d9 = 783
	ea = 0
	bg = m.Env.PyObject_GetIter(m, t)
	a = m.M
	if bg != 0 {
		goto cg
	}
	eb = 0
	p = eb
	q = d9
	r = eb
	n = t
	s = ea
	goto b
cf:
	d7 = d6 + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = d7
	d8 = 0
	b5 = d7
	bh = t
	bi = d8
	bj = d8
	goto ay
cg:
	kD = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(kD)+112))
	if ec == 0 {
		ci = d9
		cj = bg
		ck = t
		cl = ea
		goto F
	}
	kE = *(*int32)(unsafe.Add(a, uint32(t)))
	b5 = kE
	bh = bg
	bi = ec
	bj = -1
	goto ay
ak:
	*(*int32)(unsafe.Add(a, uint32(b8))) = eh + 1
	b9 = b8
	goto al
bU:
	if ee <= ak {
		al = G
		goto o
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(G+ak<<2+16)))
	eg = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < eg {
		b9 = b7
		goto al
	}
	eh = eg
	b8 = b7
	goto ak
bT:
	m.Env.PyErr_Clear(m)
	a = m.M
	al = E
	goto o
ah:
	if aG < 5 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 4
	kQ = m.G1
	kR = m.G34
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	kT = m.Env.PyErr_Format(m, kS, kQ+107363, b+112)
	a = m.M
	ag = 783
	ah = j
	goto c
bN:
	ez = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ez == 4 {
		goto bJ
	}
	aG = ez
	goto ah
ch:
	ch = 0
	eA = 783
	if aG < ch {
		ci = eA
		cj = d
		ck = j
		cl = ch
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aG
	eB = m.G1
	if aG == 1 {
		goto ci
	}
	eC = 29282
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eB + eC
	kU = m.G34
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	kW = m.Env.PyErr_Format(m, kV, eB+56102, b+128)
	a = m.M
	ci = eA
	cj = d
	ck = j
	cl = ch
	goto F
ci:
	eC = 107899
	goto cj
bI:
	eJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eJ {
		goto az
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eK
	if eK != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
az:
	kX = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(kY)+112))
	eL = m.T0[aJ].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if eL == 0 {
		co = 0
		a9 = co
		bS = kX + 29282
		ba = co
		bT = co
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = eL
	kZ = m.G1
	eM = 0
	T = m.T0[aJ].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if T == 0 {
		a9 = 0
		bS = kZ + 107899
		ba = eM
		bT = 1
		goto n
	}
	k0 = m.G1
	am = m.T0[aJ].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if am == 0 {
		a9 = T
		bS = k0 + 29282
		ba = eM
		bT = 2
		goto n
	}
	k1 = m.G1
	eN = m.T0[aJ].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if eN == 0 {
		a9 = T
		bS = k1 + 29282
		ba = am
		bT = 3
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = eN
	k2 = m.T0[aJ].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	k3 = Fn409(m, k2, 4)
	a = m.M
	if !(0 <= k3) {
		e = am
		f = o
		g = 783
		h = T
		i = d
		goto a
	}
	eO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eO {
		aK = am
		aL = T
		goto j
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eP
	if eP != 0 {
		aK = am
		aL = T
		goto j
	}
	eQ = am
	eR = T
	eS = o
	goto af
aA:
	ag = 792
	ah = w
	goto c
aB:
	dj = 0
	e = dj
	f = dj
	g = 793
	h = dj
	i = d
	goto a
f:
	jB = 0
	e = jB
	f = jB
	g = av
	h = aw
	i = d
	goto a
I:
	di = 0
	e = di
	f = di
	g = 801
	h = di
	i = d
	goto a
aC:
	ag = 801
	ah = x
	goto c
J:
	jA = 0
	e = jA
	f = jA
	g = 809
	h = dh
	i = d
	goto a
aD:
	jz = 0
	L = jx
	N = jz
	O = jy
	P = jz
	Q = d
	goto i
aE:
	jx = X
	jy = 809
	goto aD
K:
	p = 0
	q = 810
	r = d
	n = l
	s = bJ
	goto b
L:
	e = de
	f = 0
	g = df
	h = dg
	i = d
	goto a
g:
	if af == 0 {
		de = ac
		df = ad
		dg = ae
		goto L
	}
	p = ac
	q = ad
	r = d
	n = af
	s = ae
	goto b
aF:
	ac = jv
	ad = jw
	ae = 0
	af = l
	goto g
ck:
	jh = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < jh {
		goto aG
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ji
	if ji != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	ot = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ou = m.G32
	if ot == ou {
		goto cl
	}
	a8 = C
	jn = b + 160 | 4
	dd = 0
	jo = -2147483636
cm:
	ov = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ow = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ox = *(*int32)(unsafe.Add(a, uint32(c)+12))
	oy = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = oy
	oM = *(*int64)(unsafe.Add(a, uint32(c)+100))
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = oM
	oN = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = base.I64_rotl(oN, int64(32))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dd
	oz = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = oz
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ox
	oA = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = oA
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ow
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ov
	oB = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = oB
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = au
	jp = Fn261(m, a8, jn, jo, 0)
	a = m.M
	Fn236(m, dd)
	a = m.M
	jq = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < jq {
		goto aH
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = jr
	if jr != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aH:
	js = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = js
	jt = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < jt {
		goto aI
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = ju
	if ju != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
aI:
	if jp == 0 {
		av = jg
		aw = js
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = ep
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = eq
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = d
	Fn305(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	dn = jp
	goto aa
q:
	de = bQ
	df = bR
	dg = 0
	goto L
e:
	fr = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[0])))
	cu = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[3])))
	lo = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, ln, cu, lo)
	a = m.M
	if aN == 0 {
		goto cn
	}
	fs = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fs {
		w = aN
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = fs + 1
	w = aN
aJ:
	ls = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(c)+40))
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(fw)+112))
	if fx == 0 {
		goto co
	}
	lt = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[2])))
	cv = m.T0[fx].(func(*base.Module, int32) int32)(m, fv)
	a = m.M
	if cv == 0 {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cv
	U = cv
cq:
	lz = *(*int32)(unsafe.Add(a, uint32(U)+4))
	lA = m.G13
	if lz != lA {
		goto cr
	}
	fy = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fy {
		H = U
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = fy + 1
	H = U
aK:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+232))
	fA = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < fA {
		goto aL
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = fB
	if fB != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
aL:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cz
	lB = *(*int32)(unsafe.Add(a, uint32(w)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(lB)+64))
	if fC == cz {
		goto cs
	}
	lC = m.G1
	lD = m.Env.Py_EnterRecursiveCall(m, lC+14230)
	a = m.M
	if lD != 0 {
		goto M
	}
	fD = 0
	fE = m.T0[fC].(func(*base.Module, int32, int32, int32) int32)(m, w, H, fD)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fE == fD {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = fE
cu:
	fI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fI {
		goto aM
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fJ
	if fJ != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aM:
	fK = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fK {
		goto aN
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fL
	if fL != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aN:
	bu = *(*int32)(unsafe.Add(a, uint32(c)+92))
	lI = *(*int32)(unsafe.Add(a, uint32(b)+232))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = lI
	if bu == 0 {
		goto N
	}
	fM = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < fM {
		goto N
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = fN
	if fN != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
N:
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = fO
	fP = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[0])))
	cA = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[4])))
	lK = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, lJ, cA, lK)
	a = m.M
	if aO == fO {
		goto cv
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fQ {
		F = aO
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = fQ + 1
	F = aO
aO:
	lO = *(*int32)(unsafe.Add(a, uint32(F)+4))
	lP = m.G32
	if lO == lP {
		goto cw
	}
	aP = F
	fX = b + 164
	an = 0
	fY = -2147483647
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = an
	lQ = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = lQ
	fZ = 0
	lR = Fn261(m, aP, fX, fY, fZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = lR
	if an == fZ {
		goto O
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < f0 {
		goto O
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = f1
	if f1 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
O:
	f2 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < f2 {
		goto aP
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = f3
	if f3 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aP:
	f4 = 0
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if f5 != 0 {
		goto cy
	}
	f6 = 0
	e = f6
	f = f6
	g = 793
	h = f4
	i = d
	goto a
bG:
	k8 = m.G14
	k9 = m.G26
	if e3 == 1 {
		goto cz
	}
	br = k8
cA:
	e5 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < e5 {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = e5 + 1
cB:
	cp = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = br
	e6 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < e6 {
		goto aQ
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = e7
	if e7 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
aQ:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+104))
	la = m.G26
	if aM == la {
		goto aR
	}
	lb = m.G14
	if aM == lb {
		goto aR
	}
	lc = m.G5
	if aM != lc {
		goto cC
	}
aR:
	ld = m.G26
	fa = base.B2i32(aM == ld)
cD:
	if fa == 0 {
		goto r
	}
	cq = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+68))
	fb = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)+52))
	fd = *(*int32)(unsafe.Add(a, uint32(fb)+56))
	if fd == 0 {
		goto aS
	}
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+4))
	if fe == 0 {
		goto aS
	}
	le = m.T0[fe].(func(*base.Module, int32, int32) int32)(m, bs, cq)
	a = m.M
	bt = le
aT:
	if bt != 0 {
		goto cE
	}
	ff = 0
	e = ff
	f = ff
	g = 787
	h = bq
	i = d
	goto a
cz:
	br = k9
	goto cA
cC:
	e8 = 0
	e9 = m.Env.PyObject_IsTrue(m, aM)
	a = m.M
	if e8 <= e9 {
		fa = e9
		goto cD
	}
	bQ = e8
	bR = 786
	goto q
r:
	fi = *(*int32)(unsafe.Add(a, uint32(c)+72))
	li = m.G5
	if fi == li {
		goto cF
	}
	fj = 0
	lj = *(*int32)(unsafe.Add(a, uint32(c)+64))
	fk = Fn450(m, fi, lj, fj)
	a = m.M
	if fk != 0 {
		goto cG
	}
	bQ = fj
	bR = 789
	goto q
aS:
	if fc == 0 {
		goto cH
	}
	lf = *(*int32)(unsafe.Add(a, uint32(fc)+12))
	if lf != 0 {
		lg = Fn430(m, bs, cq)
		a = m.M
		bt = lg
		goto aT
	}
cH:
	lh = Fn431(m, bs, cq)
	a = m.M
	bt = lh
	goto aT
cE:
	cr = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bt
	fg = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < fg {
		goto r
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = fh
	if fh != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
	goto r
aU:
	m.Env.X_Py_Dealloc(m, fq)
	a = m.M
	goto e
cF:
	lk = m.G5
	fn = *(*int32)(unsafe.Add(a, uint32(lk)))
	if 1073741823 < fn {
		goto cI
	}
	ll = m.G5
	*(*int32)(unsafe.Add(a, uint32(ll))) = fn + 1
cI:
	ct = *(*int32)(unsafe.Add(a, uint32(c)+60))
	lm = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = lm
	fo = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < fo {
		goto e
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = fp
	if fp != 0 {
		goto e
	}
	fq = ct
	goto aU
cG:
	cs = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < fl {
		goto e
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = fm
	if fm == 0 {
		fq = cs
		goto aU
	}
	goto e
cn:
	ft = m.Env.PyErr_Occurred(m)
	a = m.M
	if ft == 0 {
		goto cJ
	}
	lp = m.G20
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	lr = m.Env.PyErr_GivenExceptionMatches(m, ft, lq)
	a = m.M
	if lr == 0 {
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cJ:
	fu = Fn278(m, cu)
	a = m.M
	if fu == 0 {
		goto ad
	}
	w = fu
	goto aJ
cp:
	cx = Fn493(m, lt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cx
	if cx == 0 {
		goto aA
	}
	U = cx
	goto cq
co:
	lu = *(*int32)(unsafe.Add(a, uint32(fw)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = lu
	lv = m.G1
	lw = m.G16
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	ly = m.Env.PyErr_Format(m, lx, lv+38654, b)
	a = m.M
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cw
	p = cw
	q = 792
	r = d
	n = w
	s = cw
	goto b
cr:
	fz = m.Env.PySequence_Tuple(m, U)
	a = m.M
	if fz == 0 {
		goto aA
	}
	H = fz
	goto aK
aV:
	p = H
	q = 792
	r = d
	n = w
	s = fH
	goto b
cs:
	fG = m.Env.PyObject_Call(m, w, H, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = fG
	if fG != 0 {
		goto cu
	}
	fH = cz
	goto aV
M:
	fF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = fF
	fH = fF
	goto aV
ct:
	lE = m.Env.PyErr_Occurred(m)
	a = m.M
	if lE != 0 {
		goto M
	}
	lF = m.G1
	lG = m.G24
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	m.Env.PyErr_SetString(m, lH, lF+53532)
	a = m.M
	goto M
cv:
	fR = m.Env.PyErr_Occurred(m)
	a = m.M
	if fR == 0 {
		goto cK
	}
	lL = m.G20
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	lN = m.Env.PyErr_GivenExceptionMatches(m, fR, lM)
	a = m.M
	if lN == 0 {
		goto aB
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cK:
	fS = Fn278(m, cA)
	a = m.M
	if fS == 0 {
		goto aB
	}
	F = fS
	goto aO
cw:
	cB = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(F)+12))
	fT = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < fT {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = fT + 1
cL:
	fU = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < fU {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = fU + 1
cM:
	fV = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fV {
		goto aW
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fW
	if fW != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aW:
	aP = cB
	fX = b + 160
	an = cC
	fY = 2
	goto cx
cy:
	bv = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = f5
	if bv == 0 {
		goto P
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < f7 {
		goto P
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = f8
	if f8 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
P:
	cD = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+44))
	f9 = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+52))
	gb = *(*int32)(unsafe.Add(a, uint32(f9)+56))
	if gb == 0 {
		goto aX
	}
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+4))
	if gc == 0 {
		goto aX
	}
	lS = m.T0[gc].(func(*base.Module, int32, int32) int32)(m, bw, cD)
	a = m.M
	aQ = lS
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aQ
	if aQ != 0 {
		goto cN
	}
	gd = 0
	e = gd
	f = gd
	g = 794
	h = f4
	i = d
	goto a
aX:
	if ga == 0 {
		goto cO
	}
	lT = *(*int32)(unsafe.Add(a, uint32(ga)+12))
	if lT != 0 {
		lU = Fn430(m, bw, cD)
		a = m.M
		aQ = lU
		goto aY
	}
cO:
	lV = Fn431(m, bw, cD)
	a = m.M
	aQ = lV
	goto aY
cN:
	cE = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = aQ
	ge = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < ge {
		goto aZ
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = gf
	if gf != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	aR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	lW = m.G26
	if aR == lW {
		goto a0
	}
	lX = m.G14
	if aR == lX {
		goto a0
	}
	lY = m.G5
	if aR != lY {
		goto cP
	}
a0:
	lZ = m.G26
	gi = base.B2i32(aR == lZ)
cQ:
	if gi == 0 {
		goto cR
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gj = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gj {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = gj + 1
cS:
	l3 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = l3
	l4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l5 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = l4
	l6 = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ao
	bx = 0
	k = m.Env.PyObject_VectorcallMethod(m, l7, b+160, int32(-2147483644), bx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = k
	gk = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gk {
		goto a1
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gl
	if gl != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
a1:
	aS = 797
	if k == 0 {
		av = aS
		aw = bx
		goto f
	}
	gm = *(*int32)(unsafe.Add(a, uint32(k)+4))
	l8 = m.G13
	if gm == l8 {
		goto cT
	}
	l9 = m.G11
	if gm != l9 {
		goto cU
	}
	gn = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if gn != 2 {
		aT = gn
		goto a2
	}
	gp = *(*int32)(unsafe.Add(a, uint32(k)+12))
	by = *(*int32)(unsafe.Add(a, uint32(gp)))
	gq = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < gq {
		gr = gp
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = gq + 1
	ma = *(*int32)(unsafe.Add(a, uint32(k)+12))
	gr = ma
cV:
	cF = *(*int32)(unsafe.Add(a, uint32(gr)+4))
	gs = *(*int32)(unsafe.Add(a, uint32(cF)))
	if gs <= 1073741823 {
		cI = cF
		gA = gs
		gB = by
		goto a3
	}
	cJ = cF
	cK = by
a4:
	gC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gC {
		goto a5
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gD
	if gD != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	bA = cJ
	bB = cK
Q:
	mp = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bB
	Fn236(m, mp)
	a = m.M
	mq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bA
	Fn236(m, mq)
	a = m.M
s:
	gU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = gU
	gV = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[0])))
	cO = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[6])))
	mt = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	aW = m.Env.X_PyDict_GetItem_KnownHash(m, ms, cO, mt)
	a = m.M
	if aW == gU {
		goto cW
	}
	gW = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gW {
		x = aW
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = gW + 1
	x = aW
a6:
	gZ = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[0])))
	cP = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[7])))
	my = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	aX = m.Env.X_PyDict_GetItem_KnownHash(m, mx, cP, my)
	a = m.M
	if aX == 0 {
		goto cX
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < g0 {
		z = aX
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = g0 + 1
	z = aX
a7:
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	g3 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)+52))
	g5 = *(*int32)(unsafe.Add(a, uint32(g3)+56))
	if g5 == 0 {
		goto a8
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)+4))
	if g6 == 0 {
		goto a8
	}
	mC = m.T0[g6].(func(*base.Module, int32, int32) int32)(m, z, cQ)
	a = m.M
	aY = mC
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = aY
	if aY != 0 {
		goto cY
	}
	p = 0
	q = 801
	r = d
	n = x
	s = z
	goto b
cP:
	gg = 0
	gh = m.Env.PyObject_IsTrue(m, aR)
	a = m.M
	if gg <= gh {
		gi = gh
		goto cQ
	}
	av = 796
	aw = gg
	goto f
cR:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aV
	gN = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < gN {
		gO = aV
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = gN + 1
	mr = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gO = mr
cZ:
	gP = m.Env.PyObject_Repr(m, gO)
	a = m.M
	if gP != 0 {
		goto c0
	}
	cN = 0
	e = cN
	f = cN
	g = 799
	h = cN
	i = d
	goto a
cU:
	u = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if u == 0 {
		av = aS
		aw = bx
		goto f
	}
	gE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gE {
		goto ba
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gF
	if gF != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ba:
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cL
	mi = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(mi)+112))
	V = m.T0[cM].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if V == cL {
		gG = cL
		goto c1
	}
	aU = m.T0[cM].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if aU != 0 {
		goto c2
	}
	gG = 1
c1:
	gH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gH {
		goto bb
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gI
	if gI != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bb:
	mj = Fn281(m)
	a = m.M
	if mj != 0 {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gG
	gJ = m.G1
	if V != 0 {
		goto c4
	}
	gK = 29282
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gJ + gK
	mk = m.G34
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	mm = m.Env.PyErr_Format(m, ml, gJ+56102, b+96)
	a = m.M
c3:
	ac = 0
	ad = 797
	ae = 0
	af = V
	goto g
a3:
	*(*int32)(unsafe.Add(a, uint32(cI))) = gA + 1
	cJ = cI
	cK = gB
	goto a4
c6:
	bz = *(*int32)(unsafe.Add(a, uint32(k)+16))
	gy = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gy {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = gy + 1
c7:
	cH = *(*int32)(unsafe.Add(a, uint32(k)+20))
	gz = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741824 <= gz {
		cJ = cH
		cK = bz
		goto a4
	}
	cI = cH
	gA = gz
	gB = bz
	goto a3
a2:
	if aT < 3 {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	mb = m.G1
	mc = m.G34
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	me = m.Env.PyErr_Format(m, md, mb+107363, b+64)
	a = m.M
	gu = 0
	e = gu
	f = gu
	g = aS
	h = bx
	i = d
	goto a
cT:
	gt = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if gt == 2 {
		goto c6
	}
	aT = gt
	goto a2
c8:
	cG = 0
	if aT < cG {
		av = aS
		aw = cG
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aT
	gv = m.G1
	if aT == 1 {
		goto c9
	}
	gw = 29282
da:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gv + gw
	mf = m.G34
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	mh = m.Env.PyErr_Format(m, mg, gv+56102, b+80)
	a = m.M
	gx = 0
	e = gx
	f = gx
	g = aS
	h = cG
	i = d
	goto a
c9:
	gw = 107899
	goto da
c2:
	mn = m.T0[cM].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	mo = Fn409(m, mn, 2)
	a = m.M
	if 0 <= mo {
		goto db
	}
	p = aU
	q = 797
	r = d
	n = V
	s = u
	goto b
c4:
	gK = 107899
	goto c5
db:
	gL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gL {
		bA = aU
		bB = V
		goto Q
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gM
	if gM != 0 {
		bA = aU
		bB = V
		goto Q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	bA = aU
	bB = V
	goto Q
c0:
	bC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aV
	if bC == 0 {
		goto R
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gQ {
		goto R
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = gR
	if gR != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
R:
	bD = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = gP
	if bD == 0 {
		goto s
	}
	gS = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gS {
		goto s
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = gT
	if gT != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	goto s
cW:
	gX = m.Env.PyErr_Occurred(m)
	a = m.M
	if gX == 0 {
		goto dc
	}
	mu = m.G20
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	mw = m.Env.PyErr_GivenExceptionMatches(m, gX, mv)
	a = m.M
	if mw == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dc:
	gY = Fn278(m, cO)
	a = m.M
	if gY == 0 {
		goto I
	}
	x = gY
	goto a6
cX:
	g1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g1 == 0 {
		goto dd
	}
	mz = m.G20
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	mB = m.Env.PyErr_GivenExceptionMatches(m, g1, mA)
	a = m.M
	if mB == 0 {
		goto aC
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dd:
	g2 = Fn278(m, cP)
	a = m.M
	if g2 == 0 {
		goto aC
	}
	z = g2
	goto a7
a8:
	if g4 == 0 {
		goto de
	}
	mD = *(*int32)(unsafe.Add(a, uint32(g4)+12))
	if mD != 0 {
		mE = Fn430(m, z, cQ)
		a = m.M
		aY = mE
		goto a9
	}
de:
	mF = Fn431(m, z, cQ)
	a = m.M
	aY = mF
	goto a9
cY:
	g7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < g7 {
		goto bc
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = g8
	if g8 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bc:
	mG = *(*int32)(unsafe.Add(a, uint32(x)+4))
	mH = m.G32
	if mG == mH {
		goto df
	}
	hd = b + 164
	he = 0
	aZ = x
	hf = -2147483647
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = he
	hg = 0
	hh = Fn261(m, aZ, hd, hf, hg)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if bF == hg {
		goto S
	}
	hi = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < hi {
		goto S
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = hj
	if hj != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	cS = *(*int32)(unsafe.Add(a, uint32(b)+236))
	hk = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < hk {
		goto bd
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = hl
	if hl != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	hm = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < hm {
		goto be
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = hn
	if hn != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
be:
	if hh == 0 {
		goto I
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = hh
	if bG == 0 {
		goto T
	}
	ho = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < ho {
		goto T
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = hp
	if hp != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
T:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a0
	mI = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = mI
	hq = 803
	mJ = m.G41
	W = Fn261(m, mJ, b+164, -2147483647, a0)
	a = m.M
	if W == a0 {
		av = hq
		aw = a0
		goto f
	}
	y = m.Env.PyObject_GetIter(m, W)
	a = m.M
	if y == 0 {
		de = W
		df = hq
		dg = a0
		goto L
	}
	hr = 803
	mK = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(mK)+112))
	if cT != 0 {
		goto dh
	}
	p = W
	q = hr
	r = d
	n = y
	s = 0
	goto b
df:
	bE = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bE
	cR = *(*int32)(unsafe.Add(a, uint32(x)+8))
	g9 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < g9 {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = g9 + 1
di:
	ha = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < ha {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = ha + 1
dj:
	hb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hb {
		goto bf
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hc
	if hc != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bf:
	hd = b + 160
	he = bE
	aZ = cR
	hf = 2
	goto dg
dh:
	hs = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hs {
		goto bg
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ht
	if ht != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bg:
	hu = m.T0[cT].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if hu == 0 {
		goto bh
	}
	hv = hu
dk:
	bH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = hv
	if bH == 0 {
		goto U
	}
	hw = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < hw {
		goto U
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = hx
	if hx != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
U:
	mL = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(c)+40))
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+4))
	hA = *(*int32)(unsafe.Add(a, uint32(hz)+112))
	if hA == 0 {
		goto dl
	}
	mM = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[2])))
	hB = m.T0[hA].(func(*base.Module, int32) int32)(m, hy)
	a = m.M
	if hB != 0 {
		bI = hB
		goto bi
	}
	hC = Fn493(m, mM)
	a = m.M
	if hC != 0 {
		bI = hC
		goto bi
	}
	ag = 804
	ah = y
	goto c
bh:
	hG = m.Env.PyErr_Occurred(m)
	a = m.M
	if hG == 0 {
		goto dm
	}
	mS = m.G15
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	mU = Fn276(m, hG, mT)
	a = m.M
	if mU == 0 {
		ag = hr
		ah = y
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dm:
	hH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hH {
		goto bj
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hI
	if hI != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bj:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	mV = m.G26
	if a1 == mV {
		goto bk
	}
	mW = m.G14
	if a1 == mW {
		goto bk
	}
	mX = m.G5
	if a1 != mX {
		goto dn
	}
bk:
	mY = m.G26
	hM = base.B2i32(a1 == mY)
do:
	if hM == 0 {
		goto dp
	}
	hN = 0
	hO = m.Env.PyList_New(m, hN)
	a = m.M
	if hO != 0 {
		goto dq
	}
	hP = 0
	e = hP
	f = hP
	g = 807
	h = hN
	i = d
	goto a
dl:
	mN = *(*int32)(unsafe.Add(a, uint32(hz)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mN
	mO = m.G1
	mP = m.G16
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	mR = m.Env.PyErr_Format(m, mQ, mO+38654, b+48)
	a = m.M
	ag = 804
	ah = y
	goto c
bi:
	hD = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < hD {
		goto bl
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = hE
	if hE != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
bl:
	hF = m.T0[cT].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if hF != 0 {
		hv = hF
		goto dk
	}
	goto bh
dn:
	hJ = 0
	hK = m.Env.PyObject_IsTrue(m, a1)
	a = m.M
	if hJ <= hK {
		hM = hK
		goto do
	}
	hL = 0
	e = hL
	f = hL
	g = 806
	h = hJ
	i = d
	goto a
t:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	og = m.G26
	if a7 == og {
		goto bm
	}
	oh = m.G14
	if a7 == oh {
		goto bm
	}
	oi = m.G5
	if a7 != oi {
		goto dr
	}
bm:
	oj = m.G26
	i7 = base.B2i32(a7 == oj)
ds:
	if i7 == 0 {
		goto dt
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	i8 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < i8 {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = i8 + 1
du:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bP
	ok = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ok
	i9 = 0
	ol = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[8])))
	ja = m.Env.PyObject_VectorcallMethod(m, om, b+160, int32(-2147483646), i9)
	a = m.M
	Fn236(m, bP)
	a = m.M
	if ja != 0 {
		c9 = ja
		goto V
	}
	jb = i9
dv:
	jc = 0
	e = jc
	f = jc
	g = 816
	h = jb
	i = d
	goto a
dp:
	oc = m.G5
	i4 = *(*int32)(unsafe.Add(a, uint32(oc)))
	if 1073741823 < i4 {
		goto dw
	}
	od = m.G5
	*(*int32)(unsafe.Add(a, uint32(od))) = i4 + 1
dw:
	oe = *(*int32)(unsafe.Add(a, uint32(c)+28))
	of = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = of
	Fn236(m, oe)
	a = m.M
	goto t
dq:
	mZ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = hO
	Fn236(m, mZ)
	a = m.M
	cU = *(*int32)(unsafe.Add(a, uint32(c)+80))
	hQ = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < hQ {
		hR = cU
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = hQ + 1
	m0 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	hR = m0
dx:
	m1 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = hR
	Fn236(m, m1)
	a = m.M
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cV
	m2 = m.G1
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[9])))
	X = Fn259(m, m3)
	a = m.M
	if X == cV {
		dh = cV
		goto J
	}
	m4 = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[10])))
	ap = Fn259(m, m5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ap
	if ap == 0 {
		goto aE
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aq = Fn432(m, ap, m6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aq
	if aq == 0 {
		bQ = X
		bR = 809
		goto q
	}
	hS = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hS {
		goto bn
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hT
	if hT != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bn:
	Y = Fn432(m, X, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = Y
	if Y == 0 {
		goto aE
	}
	hU = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hU {
		goto bo
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hV
	if hV != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bo:
	hW = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hW {
		goto bp
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hX
	if hX != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bp:
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cW
	m7 = m.G5
	if Y == m7 {
		hY = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = hY + 21364
		m8 = m.G4
		m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
		na = m.Env.PyErr_Format(m, m9, hY+107539, b+16)
		a = m.M
		dh = cW
		goto J
	}
	nb = m.G1
	nc = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[11])))
	l = Fn262(m, Y, nc, b+224, b+220)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = l
	if l == 0 {
		dh = cW
		goto J
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hZ {
		goto bq
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = h0
	if h0 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bq:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bJ
W:
	nd = *(*int32)(unsafe.Add(a, uint32(b)+224))
	ne = *(*int32)(unsafe.Add(a, uint32(b)+220))
	nf = Fn263(m, l, nd, b+228, b+232, b+236, ne)
	a = m.M
	switch nf + 1 {
	case 0:
		p = 0
		q = 809
		r = d
		n = l
		s = bJ
		goto b
	case 1:
		goto dy
	default:
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)+76))
	ng = *(*int32)(unsafe.Add(a, uint32(b)+232))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ng
	if bK == 0 {
		goto X
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < h1 {
		goto X
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = h2
	if h2 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
X:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+96))
	nh = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = nh
	h3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = h3
	if bL == h3 {
		goto Y
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < h4 {
		goto Y
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = h5
	if h5 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
Y:
	I = *(*int32)(unsafe.Add(a, uint32(c)+32))
	h6 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ni = m.G27
	nj = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[12])))
	if h6 != ni {
		goto dz
	}
	cX = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if cX&1 == 0 {
		goto dA
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < h7 {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = h7 + 1
dB:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = a2
dC:
	J = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ie = *(*int32)(unsafe.Add(a, uint32(J)+4))
	nt = m.G27
	nu = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[12])))
	if ie != nt {
		goto dD
	}
	cY = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if cY&1 == 0 {
		goto dE
	}
	ig = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ig {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = ig + 1
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = as
	il = as
dG:
	A = *(*int32)(unsafe.Add(a, uint32(c)+96))
	im = *(*int32)(unsafe.Add(a, uint32(A)+4))
	nE = m.G27
	nF = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[12])))
	if im != nE {
		goto dH
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if cZ&1 == 0 {
		goto dI
	}
	io = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < io {
		aa = A
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = io + 1
	aa = A
br:
	ir = 810
	K = Fn450(m, il, aa, 0)
	a = m.M
	if K != 0 {
		goto dJ
	}
	p = aa
	q = ir
	r = d
	n = l
	s = 0
	goto b
dy:
	ic = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ic {
		goto t
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = id
	if id != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto t
k:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ar
	if ar != 0 {
		goto dC
	}
	goto K
dK:
	ia = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if h8 != 0 {
		goto dL
	}
	ib = ia
dM:
	ns = m.Env.PyLong_FromLong(m, ib+2)
	a = m.M
	ar = ns
	goto k
dz:
	np = m.G25
	if h6 != np {
		goto dN
	}
	oO = *(*float64)(unsafe.Add(a, uint32(I)+8))
	nq = m.Env.PyFloat_FromDouble(m, base.F64_add(oO, float64(2)))
	a = m.M
	ar = nq
	goto k
dA:
	h8 = cX & 2
	h9 = int32(uint32(cX) >> 3)
	if h9 == 1 {
		goto dK
	}
	if h9 != 2 {
		goto dO
	}
	oI = int64(*(*uint32)(unsafe.Add(a, uint32(I)+16)))
	oJ = int64(*(*uint32)(unsafe.Add(a, uint32(I)+12)))
	jW = oI<<30 | oJ
	if h8 != 0 {
		goto dP
	}
	jX = jW
dQ:
	nk = m.Env.PyLong_FromLongLong(m, jX+2)
	a = m.M
	ar = nk
	goto k
dO:
	nl = m.G27
	nm = *(*int32)(unsafe.Add(a, uint32(nl)+48))
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	no = m.T0[nn].(func(*base.Module, int32, int32) int32)(m, I, a2)
	a = m.M
	ar = no
	goto k
dP:
	jX = 0 - jW
	goto dQ
dN:
	nr = m.Env.PyNumber_Add(m, I, a2)
	a = m.M
	ar = nr
	goto k
dL:
	ib = 0 - ia
	goto dM
l:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = Z
	if Z == 0 {
		goto K
	}
	il = Z
	goto dG
dR:
	ij = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if ih != 0 {
		goto dS
	}
	ik = ij
dT:
	nD = m.Env.PyLong_FromLong(m, ik+2)
	a = m.M
	Z = nD
	goto l
dD:
	nA = m.G25
	if ie != nA {
		goto dU
	}
	oP = *(*float64)(unsafe.Add(a, uint32(J)+8))
	nB = m.Env.PyFloat_FromDouble(m, base.F64_add(oP, float64(2)))
	a = m.M
	Z = nB
	goto l
dE:
	ih = cY & 2
	ii = int32(uint32(cY) >> 3)
	if ii == 1 {
		goto dR
	}
	if ii != 2 {
		goto dV
	}
	oK = int64(*(*uint32)(unsafe.Add(a, uint32(J)+16)))
	oL = int64(*(*uint32)(unsafe.Add(a, uint32(J)+12)))
	jY = oK<<30 | oL
	if ih != 0 {
		goto dW
	}
	jZ = jY
dX:
	nv = m.Env.PyLong_FromLongLong(m, jZ+2)
	a = m.M
	Z = nv
	goto l
dV:
	nw = m.G27
	nx = *(*int32)(unsafe.Add(a, uint32(nw)+48))
	ny = *(*int32)(unsafe.Add(a, uint32(nx)))
	nz = m.T0[ny].(func(*base.Module, int32, int32) int32)(m, J, as)
	a = m.M
	Z = nz
	goto l
dW:
	jZ = 0 - jY
	goto dX
dU:
	nC = m.Env.PyNumber_Add(m, J, as)
	a = m.M
	Z = nC
	goto l
dS:
	ik = 0 - ij
	goto dT
u:
	if a3 == 0 {
		goto K
	}
	aa = a3
	goto br
dH:
	nL = m.G25
	if im != nL {
		goto dY
	}
	j0 = *(*float64)(unsafe.Add(a, uint32(A)+8))
	nM = m.Env.PyFloat_FromDouble(m, base.F64_add(j0, j0))
	a = m.M
	a3 = nM
	goto u
dI:
	if cZ&-8 != 8 {
		goto dZ
	}
	ip = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if cZ&2 != 0 {
		goto d0
	}
	iq = ip
d1:
	nG = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(iq)<<1)
	a = m.M
	a3 = nG
	goto u
dZ:
	nH = m.G27
	nI = *(*int32)(unsafe.Add(a, uint32(nH)+48))
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)+8))
	nK = m.T0[nJ].(func(*base.Module, int32, int32) int32)(m, in, A)
	a = m.M
	a3 = nK
	goto u
d0:
	iq = 0 - ip
	goto d1
dY:
	nN = m.Env.PyNumber_Multiply(m, in, A)
	a = m.M
	a3 = nN
	goto u
dJ:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	is = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < is {
		goto bs
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = it
	if it != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	iu = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < iu {
		goto bt
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = iv
	if iv != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bt:
	iw = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ix = *(*int32)(unsafe.Add(a, uint32(iw)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(ix)+56))
	if c1 == 0 {
		goto bu
	}
	nO = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	if nO == 0 {
		goto bu
	}
	iy = 810
	c2 = 0
	bM = *(*int32)(unsafe.Add(a, uint32(b)+236))
	nP = m.G5
	a4 = m.Env.PySlice_New(m, bM, K, nP)
	a = m.M
	if a4 == c2 {
		ac = c2
		ad = iy
		ae = K
		af = l
		goto g
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	iz = m.T0[nQ].(func(*base.Module, int32, int32) int32)(m, iw, a4)
	a = m.M
	iA = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < iA {
		goto bv
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = iB
	if iB != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
bv:
	if iz == 0 {
		ac = c2
		ad = iy
		ae = K
		af = l
		goto g
	}
	iC = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < iC {
		goto bw
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = iD
	if iD != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	iE = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < iE {
		goto bx
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = iF
	if iF != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bx:
	bN = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = iz
	if bN == 0 {
		goto Z
	}
	iG = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < iG {
		goto Z
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = iH
	if iH != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
Z:
	B = *(*int32)(unsafe.Add(a, uint32(c)+96))
	iI = *(*int32)(unsafe.Add(a, uint32(B)+4))
	nR = m.G27
	nS = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[12])))
	if iI != nR {
		goto d2
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if c3&1 == 0 {
		goto d3
	}
	iK = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < iK {
		ab = B
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = iK + 1
	ab = B
by:
	n6 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	iO = Fn450(m, n6, ab, 1)
	a = m.M
	if iO != 0 {
		goto d4
	}
	jv = ab
	jw = 811
	goto aF
bu:
	n1 = *(*int32)(unsafe.Add(a, uint32(ix)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n1
	n2 = m.G1
	n3 = m.G16
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	n5 = m.Env.PyErr_Format(m, n4, n2+72199, b+32)
	a = m.M
	p = 0
	q = ir
	r = d
	n = l
	s = K
	goto b
v:
	if a5 != 0 {
		ab = a5
		goto by
	}
	iN = 0
	ac = iN
	ad = 811
	ae = iN
	af = l
	goto g
d2:
	nY = m.G25
	if iI != nY {
		goto d5
	}
	j1 = *(*float64)(unsafe.Add(a, uint32(B)+8))
	nZ = m.Env.PyFloat_FromDouble(m, base.F64_add(j1, j1))
	a = m.M
	a5 = nZ
	goto v
d3:
	if c3&-8 != 8 {
		goto d6
	}
	iL = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if c3&2 != 0 {
		goto d7
	}
	iM = iL
d8:
	nT = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(iM)<<1)
	a = m.M
	a5 = nT
	goto v
d6:
	nU = m.G27
	nV = *(*int32)(unsafe.Add(a, uint32(nU)+48))
	nW = *(*int32)(unsafe.Add(a, uint32(nV)+8))
	nX = m.T0[nW].(func(*base.Module, int32, int32) int32)(m, B, iJ)
	a = m.M
	a5 = nX
	goto v
d7:
	iM = 0 - iL
	goto d8
d5:
	n0 = m.Env.PyNumber_Multiply(m, B, iJ)
	a = m.M
	a5 = n0
	goto v
d4:
	iP = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < iP {
		goto bz
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = iQ
	if iQ != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bz:
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = iO
	iR = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < iR {
		goto bA
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = iS
	if iS != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
bA:
	iT = 812
	c5 = 0
	v = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if v == c5 {
		jv = c5
		jw = iT
		goto aF
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	iU = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < iU {
		iV = c6
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = iU + 1
	n7 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	iV = n7
d9:
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = iV
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+96))
	iW = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < iW {
		iX = c7
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = iW + 1
	n8 = *(*int32)(unsafe.Add(a, uint32(c)+96))
	iX = n8
ea:
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = iX
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	iY = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < iY {
		iZ = c8
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = iY + 1
	n9 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	iZ = n9
eb:
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = iZ
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	i0 = *(*int32)(unsafe.Add(a, uint32(a6)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	if i0 <= bO {
		goto bB
	}
	if bO <= i0>>1 {
		goto bB
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < i1 {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = i1 + 1
ec:
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = bO + 1
	oa = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	*(*int32)(unsafe.Add(a, uint32(oa+bO<<2))) = v
ed:
	i2 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < i2 {
		goto W
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = i3
	if i3 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto W
bB:
	ob = m.Env.PyList_Append(m, a6, v)
	a = m.M
	if ob == -1 {
		ac = c5
		ad = iT
		ae = v
		af = l
		goto g
	}
	goto ed
V:
	on = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = c9
	Fn236(m, on)
	a = m.M
	oo = m.G1
	op = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[13])))
	C = Fn259(m, op)
	a = m.M
	if C != 0 {
		goto ee
	}
	da = 0
	e = da
	f = da
	g = 817
	h = da
	i = d
	goto a
dt:
	jd = m.G5
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	if 1073741823 < je {
		c9 = jd
		goto V
	}
	jf = m.G5
	*(*int32)(unsafe.Add(a, uint32(jf))) = je + 1
	c9 = jf
	goto V
dr:
	i5 = 0
	i6 = m.Env.PyObject_IsTrue(m, a7)
	a = m.M
	if i6 < i5 {
		jb = i5
		goto dv
	}
	i7 = i6
	goto ds
ee:
	oq = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[7])))
	at = Fn259(m, or)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = at
	if at == 0 {
		jx = C
		jy = 817
		goto aD
	}
	os = *(*int32)(unsafe.Add(a, uint32(c)+84))
	au = Fn432(m, at, os)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = au
	jg = 817
	if au != 0 {
		goto ck
	}
	bQ = C
	bR = jg
	goto q
cl:
	db = *(*int32)(unsafe.Add(a, uint32(C)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(C)+12))
	jj = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < jj {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = jj + 1
ef:
	jk = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < jk {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = jk + 1
eg:
	jl = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < jl {
		goto bC
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = jm
	if jm != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bC:
	a8 = db
	jn = b + 160
	dd = dc
	jo = 13
	goto cm
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bS
	oD = m.G1
	oE = m.G34
	oF = *(*int32)(unsafe.Add(a, uint32(oE)))
	oG = m.Env.PyErr_Format(m, oF, oD+56102, b+144)
	a = m.M
	e = ba
	f = dk
	g = jI
	h = a9
	i = d
	goto a
}
func Fn654(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, A, B, C, c, g, h, r, s, i, j, t, k, D, l, u int32
	var E, v, n, w, o, p, x, y, q, z, F, b, d, G, H, e int32
	f = 1
	if l0 == l1 {
		e = f
		goto b
	}
	if l0 == l2 {
		e = f
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)+84))
	if -1 < B {
		goto d
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if C&64 == 0 {
		goto d
	}
	if l1 == 0 {
		goto e
	}
	c = 1
	if l0 == l1 {
		b = c
		goto a
	}
	if l0 == l2 {
		b = c
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if g != 0 {
		goto f
	}
	h = l0
g:
	if h == 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if r != l1 {
		h = r
		goto g
	}
	b = c
a:
	d = b
c:
	return d
b:
	return e
d:
	G = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	if G != 0 {
		e = f
		goto b
	}
	H = m.Env.PyErr_GivenExceptionMatches(m, l0, l2)
	a = m.M
	e = base.B2i32(H != 0)
	goto b
e:
	v = 1
	if l0 == l2 {
		b = v
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if 1 <= w {
		goto j
	}
	d = 0
	goto c
h:
	D = m.G23
	if l1 == D {
		b = c
		goto a
	}
	l = l0
k:
	if l == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)+128))
	if u != l2 {
		l = u
		goto k
	}
	b = c
	goto a
f:
	s = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if !(1 <= s) {
		d = 0
		goto c
	}
	i = g + 16
	j = s + -1
m:
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	k = base.B2i32(t == l1) | base.B2i32(t == l2)
	if k != 0 {
		b = k
		goto a
	}
	if j != 0 {
		i = i + 4
		j = j + -1
		goto m
	}
	b = k
	goto a
l:
	E = m.G23
	d = base.B2i32(l2 == E)
	goto c
i:
	q = l0
n:
	if q == 0 {
		goto o
	}
	z = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if z != l2 {
		q = z
		goto n
	}
	b = v
	goto a
j:
	o = n + 16
	p = w + -1
p:
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	y = base.B2i32(x == l2)
	if x == l2 {
		b = y
		goto a
	}
	if p != 0 {
		o = o + 4
		p = p + -1
		goto p
	}
	b = y
	goto a
o:
	F = m.G23
	b = base.B2i32(l2 == F)
	goto a
}
func Fn1645(m *base.Module, l0 int32) int32 {
	a := m.M
	var jb, b, jc, c7, jd, je, jf, c8, c9, bE, b7, da, db, dc, dd, de int32
	var df, b8, jg, jh, ji, jj, b9, ca, dg, jk, dh, cb, jl, di, jm, dj int32
	var dk, dl, dm, dn, do, dp, cc, p, cd, aQ, dq, dr, ce, jn, jo, aC int32
	var bF, ah, jp, jq, ds, dt, jr, du, dv, cf, aR, js, jt, cg, bG, ch int32
	var ci, bH, bI, cj, ck, bJ, cl, ju, jv, dw, dx, bK, jw, bL, dy, dz int32
	var jx, dA, dB, cm, bM, dC, jy, dD, dE, cn, co, dF, dG, dH, dI, dJ int32
	var cp, cq, jz, jA, jB, dK, bN, jC, dL, jD, dM, jE, jF, dN, aS, dO int32
	var dP, dQ, dR, jG, jH, dS, jI, jJ, jK, jL, cr, jM, jN, jO, jP, cs int32
	var jQ, jR, dT, jS, jT, jU, jV, jW, jX, jY, jZ, j0, ct, aD, dU, dV int32
	var j1, j2, j3, dW, dX, bO, cu, j4, j5, aE, dY, j6, j7, j8, dZ, d0 int32
	var cv, j9, ka, aF, d1, kb, kc, kd, d2, d3, cw, ke, kf, aG, d4, kg int32
	var kh, ki, d5, d6, bP, kj, kk, aH, d7, kl, km, kn, d8, d9, ea, ko int32
	var u, kp, ai, eb, kq, ec, aI, ed, kr, ks, kt, ee, ef, eg, eh, ei int32
	var ku, kv, f, ej, cx, aT, kw, kx, ky, kz, L, kA, kB, kC, kD, ek int32
	var kE, kF, el, em, en, eo, ep, cy, aU, kG, kH, kI, kJ, N, kK, kL int32
	var kM, kN, eq, kO, kP, er, es, et, eu, ev, cz, aV, kQ, kR, kS, kT int32
	var O, kU, kV, kW, kX, ew, kY, kZ, ex, ey, ez, eA, eB, cA, aW, k0 int32
	var k1, k2, k3, P, k4, k5, k6, k7, eC, k8, k9, eD, eE, eF, eG, eH int32
	var cB, aX, la, lb, lc, ld, Q, le, lf, lg, lh, eI, li, lj, eJ, eK int32
	var eL, eM, eN, cC, aY, lk, ll, lm, ln, R, lo, lp, lq, lr, eO, ls int32
	var lt, eP, eQ, eR, eS, eT, eU, lu, lv, aj, eV, lw, eW, eX, lx, ly int32
	var lz, eY, eZ, e0, e1, e2, lA, lB, aZ, aJ, e3, e4, e5, e6, lC, lD int32
	var lE, e7, e8, a0, lF, lG, lH, lI, S, lJ, lK, cD, e9, fa, fb, lL int32
	var lM, lN, fc, fd, lO, lP, T, lQ, fe, lR, ff, lS, lT, ak, cE, fg int32
	var fh, lU, lV, a1, lW, lX, bQ, fi, fj, fk, fl, fm, fn, fo, a2, lY int32
	var lZ, l1, l2, al, l3, fp, l4, l5, l6, fq, fr, fs, l7, l8, l, l9 int32
	var ft, fu, ma, a3, mb, fv, fw, cF, mc, v, fx, fy, md, me, mf, fz int32
	var fA, mg, mh, mi, fB, fC, fD, mj, mk, U, ml, fE, mm, fF, mn, mo int32
	var r, fG, fH, fI, mp, mq, aK, mr, ms, a4, mt, mu, cG, cH, fJ, fK int32
	var fL, fM, a5, fN, cI, fO, bR, fP, fQ, fR, fS, fT, fU, fV, fW, fX int32
	var mv, fY, fZ, f0, f1, cJ, mw, f2, mx, my, f3, cK, a6, mz, mA, mB int32
	var mC, am, mD, f4, f5, mE, mF, mG, f6, f7, mH, mI, k, f8, mJ, f9 int32
	var mK, mL, mM, mN, a7, mO, ga, cL, gb, mP, w, gc, gd, mQ, mR, mS int32
	var ge, gf, mT, mU, mV, gg, gh, gi, aL, cM, mW, mX, V, mY, gj, mZ int32
	var gk, m0, m1, q, cN, gl, gm, m2, m3, aM, gn, m4, m5, aN, gp, gq int32
	var gr, m6, m7, a8, m8, m9, cO, cP, gs, gt, gu, gv, gw, gx, a9, cQ int32
	var bS, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, na, gI, gJ, gK, gL int32
	var cR, nb, gM, nc, nd, gN, o, ba, ne, nf, ng, nh, an, ni, gO, gP int32
	var nj, nk, nl, gQ, gR, nm, nn, W, no, gS, np, gT, nq, nr, ao, gU int32
	var gV, ns, nt, bb, nu, nv, bT, gW, gX, gY, gZ, g0, g1, g2, bc, nw int32
	var nx, ny, nz, ap, nA, g3, nB, nC, nD, g4, g5, g6, bd, nE, nF, nG int32
	var nH, aq, nI, g7, nJ, nK, nL, g8, g9, ha, be, nM, nN, nO, nP, ar int32
	var nQ, hb, nR, nS, nT, hc, hd, bf, nU, nV, nW, nX, X, nY, nZ, cS int32
	var he, hf, hg, n0, n1, n2, hh, hi, n3, n4, Y, n5, hj, n6, hk, n7 int32
	var n8, as, hl, hm, n9, oa, bg, ob, bU, hn, ho, hp, hq, hr, hs, bh int32
	var oc, od, oe, of, Z, og, oh, cT, ht, hu, hv, oi, oj, ok, hw, hx int32
	var ol, om, aa, on, hy, oo, hz, op, oq, x, hA, hB, hC, or, os, ab int32
	var ot, hD, ou, hE, ov, ow, E, hF, hG, ox, hH, oy, hI, oz, oA, at int32
	var hJ, hK, hL, oB, oC, bi, bV, hM, hN, hO, hP, hQ, hR, hS, hT, bj int32
	var oD, oE, oF, oG, ac, oH, oI, cU, hU, hV, hW, oJ, oK, oL, hX, hY int32
	var hZ, oM, n, bk, cV, y, h0, h1, oN, oO, oP, h2, h3, oQ, oR, oS int32
	var h4, h5, oT, oU, ad, oV, h6, oW, h7, oX, oY, s, h8, h9, oZ, o0 int32
	var aO, o1, o2, bl, o3, o4, cW, cX, ia, ib, ic, id, ie, cY, ig, bm int32
	var bW, ih, ii, ij, ik, il, im, in, io, ip, iq, ir, is, it, cZ, o5 int32
	var iu, o6, o7, iv, aP, iw, o8, o9, pa, ix, iy, iz, iA, iB, iC, iD int32
	var iE, iF, iG, iH, iI, iJ, iK, iL, iM, iN, bX, bY, bZ, iO, b0, b1 int32
	var b2, b3, b4, b5, pb, pc, pd, pe, pf, iP, au, av, aw, g, h, i int32
	var j, iQ, z, t, A, B, C, D, iR, iS, bn, bo, bp, bq, br, iT int32
	var iU, bs, bt, bu, bv, c0, F, G, H, I, J, iV, iW, ax, ay, az int32
	var aA, bw, bx, by, bz, bA, iX, iY, aB, bB, bC, bD, iZ, i0, ae, af int32
	var ag, c1, i1, i2, i3, pg, ph, pi, c2, c3, i4, i5, d, c, e, pj int32
	var i6, pk, pl, c4, i7, b6, pm, i8, i9, pn, po, pp, pq, K, pr, ps int32
	var ja, c5, c6 int32
	var pt int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = jk, kA, kK, kU, k4, le, lo, lw, lJ, l3, mD, mN, ni, nA, nI, nQ
	_, _, _, _ = nY, og, oH, pf
	jb = m.G0
	b = jb - 288
	m.G0 = b
	jc = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[14])))
	if c7 == 0 {
		goto a3
	}
	if c7 != l0 {
		goto a4
	}
	c5 = 0
	c6 = b
t:
	m.G0 = c6 + 288
	return c5
a3:
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c8 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c8 + 1
a5:
	c9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[14]))) = l0
	bE = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[15]))) = bE
	b7 = 0
	if bE != 0 {
		goto a6
	}
	d = b7
	c = b
	e = 1
a:
	pj = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[14])))
	if i6 == 0 {
		goto a7
	}
	pk = m.G1
	pl = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[15])))
	if d^1|base.B2i32(pl == 0) != 0 {
		b6 = i6
		goto a8
	}
	c4 = m.G1
	Fn1659(m, c4+43761, e, c4+2352)
	a = m.M
	i7 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[14])))
	if i7 == 0 {
		K = c
		goto e
	}
	b6 = i7
a8:
	pm = m.G1
	*(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[14]))) = 0
	i8 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < i8 {
		K = c
		goto e
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = i9
	if i9 != 0 {
		K = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
	K = c
e:
	pr = m.G1
	ps = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[14])))
	if ps != 0 {
		goto a9
	}
	ja = -1
ba:
	c5 = ja
	c6 = K
	goto t
a4:
	jd = m.G1
	je = m.G6
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	m.Env.PyErr_SetString(m, jf, jd+104237)
	a = m.M
	c5 = -1
	c6 = b
	goto t
a6:
	da = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < da {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = da + 1
bb:
	db = m.G1
	dc = m.Env.PyImport_AddModuleRef(m, db+21141)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[16]))) = dc
	if dc == 0 {
		d = b7
		c = b
		e = 1
		goto a
	}
	dd = m.G1
	de = m.Env.PyImport_AddModuleRef(m, dd+69297)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[17]))) = de
	if de == 0 {
		d = b7
		c = b
		e = 1
		goto a
	}
	df = 0
	b8 = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[14])))
	jh = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[16])))
	ji = m.Env.PyObject_SetAttrString(m, jg, b8+89047, jh)
	a = m.M
	if !(df <= ji) {
		d = df
		c = b
		e = 1
		goto a
	}
	jj = m.G7
	b9 = *(*int32)(unsafe.Add(a, uint32(jj)))
	if b9&-65536 == 51314688 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = int32(uint32(b9) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+68))) = int32(uint32(b9)>>16) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 64424509443
	ca = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ca + 43766
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ca + 58501
	dg = b + 80
	jk = m.Env.PyOS_snprintf(m, dg, int32(200), ca+80033, b+48)
	a = m.M
	dh = 1
	cb = 0
	jl = m.Env.PyErr_WarnEx(m, cb, dg, dh)
	a = m.M
	if jl < cb {
		d = cb
		c = b
		e = dh
		goto a
	}
bc:
	di = 0
	jm = m.G1
	dj = m.Env.PyTuple_New(m, di)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[18]))) = dj
	if dj == 0 {
		d = di
		c = b
		e = 1
		goto a
	}
	dk = 0
	dl = m.G1
	dm = m.Env.PyBytes_FromStringAndSize(m, dl+107899, dk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[19]))) = dm
	if dm == 0 {
		d = dk
		c = b
		e = 1
		goto a
	}
	dn = 0
	do = m.G1
	dp = m.Env.PyUnicode_FromStringAndSize(m, do+107899, dn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[20]))) = dp
	if dp == 0 {
		d = dn
		c = b
		e = 1
		goto a
	}
	cc = 0
	p = m.Env.PyBytes_FromStringAndSize(m, cc, int32(3672))
	a = m.M
	if p == cc {
		d = cc
		c = b
		e = 1
		goto a
	}
	cd = b + 84
	aQ = p + 16
	dq = 0
	dr = dq
	ce = dq
bd:
	jn = m.G1
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(jn+195904+ce))))
	aC = dr
	bF = jo | 65280
	ah = ce + 1
be:
	if bF&1 == 0 {
		goto bf
	}
	jp = m.G1
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(jp+195904+ah))))
	*(*uint8)(unsafe.Add(a, uint32(aQ+aC))) = uint8(jq)
	ds = 1
	bH = aC + ds
	bI = ah + ds
bg:
	if 3672 <= uint32(bH) {
		goto bh
	}
	if bF&512 == 0 {
		dr = bH
		ce = bI
		goto bd
	}
	aC = bH
	bF = int32(uint32(bF) >> 1)
	ah = bI
	goto be
bh:
	if bI != 2632 {
		goto bi
	}
	cj = 0
	ck = cj
	bJ = cj
	cl = cj
bj:
	ju = m.G1
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(ju+195120+bJ))))
	dw = jv & 63
	dx = 0
	bK = m.Env.PyUnicode_DecodeUTF8(m, aQ+ck, dw, dx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bK
	if bK == dx {
		bL = bK
		goto u
	}
	if uint32(cl) < 28 {
		bL = bK
		goto u
	}
	m.Env.PyUnicode_InternInPlace(m, b+80)
	a = m.M
	jw = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bL = jw
u:
	if bL != 0 {
		goto bk
	}
	dy = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dy {
		goto v
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dz
	if dz != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
v:
	d = 0
	c = b
	e = 1
	goto a
bf:
	dt = ah + 2
	jr = m.G1
	du = jr + 195904 + ah
	dv = int32(*(*int8)(unsafe.Add(a, uint32(du))))
	cf = dv & 255
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(du+1))))
	if dv <= -1 {
		goto bl
	}
	cg = dt
	bG = aR
	ch = cf
w:
	ci = bG + 3
	if ci == 0 {
		goto bm
	}
	base.MemoryCopy(m, aQ+aC, aQ+(aC-(ch+bG))+-3, ci)
bm:
	bH = ci + aC
	bI = cg
	goto bg
bl:
	if !(base.I32_extend8_s(aR) < 0) {
		cg = dt
		bG = aR & 31
		ch = aR<<2&384 + cf
		goto w
	}
	js = m.G1
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(js+195904+ah+2))))
	cg = ah + 3
	bG = jt
	ch = aR<<7&16256 + cf
	goto w
bi:
	pg = m.G1
	ph = m.G6
	pi = *(*int32)(unsafe.Add(a, uint32(ph)))
	m.Env.PyErr_SetString(m, pi, pg+78537)
	a = m.M
	c2 = 0
	c3 = 1
	i4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < i4 {
		d = c2
		c = b
		e = c3
		goto a
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = i5
	if i5 != 0 {
		d = c2
		c = b
		e = c3
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	d = c2
	c = b
	e = c3
	goto a
bn:
	cm = dA
	bM = -76
bo:
	dC = m.G1
	jy = int32(*(*uint16)(unsafe.Add(a, uint32(dC+195824+bM+76))))
	dD = jy & 511
	dE = m.Env.PyBytes_FromStringAndSize(m, aQ+cm, dD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dC+926340+bM+988))) = dE
	if dE != 0 {
		goto bp
	}
	cn = 0
	co = 1
	dF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dF {
		d = cn
		c = b
		e = co
		goto a
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dG
	if dG != 0 {
		d = cn
		c = b
		e = co
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	d = cn
	c = b
	e = co
	goto a
bk:
	jx = m.G1
	*(*int32)(unsafe.Add(a, uint32(jx+926340+bJ+220))) = bL
	dA = ck + dw
	dB = cl + 1
	if dB != 173 {
		ck = dA
		bJ = bJ + 4
		cl = dB
		goto bj
	}
	goto bn
bq:
	dI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dI {
		goto x
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dJ
	if dJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	cp = 220
br:
	cq = 1
	jz = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(jz+926340+cp)))
	jB = m.Env.PyObject_Hash(m, jA)
	a = m.M
	if jB == -1 {
		goto bs
	}
	dK = cp + 4
	if dK != 988 {
		cp = dK
		goto br
	}
	bN = 0
	jC = m.G1
	dL = m.Env.PyLong_FromLong(m, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[21]))) = dL
	if dL == bN {
		d = bN
		c = b
		e = cq
		goto a
	}
	jD = m.G1
	dM = m.Env.PyLong_FromLong(m, int32(10))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[22]))) = dM
	if dM == 0 {
		d = bN
		c = b
		e = cq
		goto a
	}
	jE = m.Env.PyErr_Occurred(m)
	a = m.M
	if jE != 0 {
		goto c
	}
	jF = m.G8
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jF
	dN = 1
	aS = m.Env.PyTuple_Pack(m, dN, b+32)
	a = m.M
	if aS == 0 {
		goto bt
	}
	dO = m.G1
	dP = Fn1646(m, 0, dO+730044, aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[23]))) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dQ {
		dS = dP
		goto bu
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = dR
	if dR != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bv:
	jG = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[23])))
	dS = jH
bu:
	if dS != 0 {
		goto y
	}
bt:
	jI = m.Env.PyErr_Occurred(m)
	a = m.M
	if jI == 0 {
		goto y
	}
	d = 1
	c = b
	e = dN
	goto a
bp:
	dH = bM + 4
	if dH != 0 {
		cm = cm + dD
		bM = dH
		goto bo
	}
	goto bq
c:
	i3 = 1
	d = i3
	c = b
	e = i3
	goto a
h:
	c1 = 1
	i1 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < i1 {
		d = c1
		c = ae
		e = af
		goto a
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = i2
	if i2 != 0 {
		d = c1
		c = ae
		e = af
		goto a
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	d = c1
	c = ae
	e = af
	goto a
j:
	if aB == 0 {
		goto n
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < iZ {
		goto n
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = i0
	if i0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
n:
	if bD != 0 {
		ae = bB
		af = bC
		ag = bD
		goto h
	}
	d = 1
	c = bB
	e = bC
	goto a
o:
	iX = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < iX {
		aB = bw
		bB = bx
		bC = by
		bD = bA
		goto j
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = iY
	if iY != 0 {
		aB = bw
		bB = bx
		bC = by
		bD = bA
		goto j
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	aB = bw
	bB = bx
	bC = by
	bD = bA
	goto j
i:
	if az == 0 {
		aB = ax
		bB = b
		bC = ay
		bD = aA
		goto j
	}
	bw = ax
	bx = b
	by = ay
	bz = az
	bA = aA
	goto o
f:
	iV = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < iV {
		ax = F
		ay = G
		az = I
		aA = J
		goto i
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = iW
	if iW != 0 {
		ax = F
		ay = G
		az = I
		aA = J
		goto i
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	ax = F
	ay = G
	az = I
	aA = J
	goto i
k:
	c0 = 0
	if bt == c0 {
		ax = c0
		ay = bs
		az = bu
		aA = bv
		goto i
	}
	F = c0
	G = bs
	H = bt
	I = bu
	J = bv
	goto f
p:
	iT = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < iT {
		bs = bn
		bt = bp
		bu = bq
		bv = br
		goto k
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = iU
	if iU != 0 {
		bs = bn
		bt = bp
		bu = bq
		bv = br
		goto k
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	bs = bn
	bt = bp
	bu = bq
	bv = br
	goto k
d:
	iR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < iR {
		goto z
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = iS
	if iS != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
z:
	if A == 0 {
		bs = z
		bt = B
		bu = C
		bv = D
		goto k
	}
	bn = z
	bo = A
	bp = B
	bq = C
	br = D
	goto p
b:
	iQ = 0
	z = g
	t = h
	A = i
	B = j
	C = iQ
	D = iQ
	goto d
g:
	g = au
	h = av
	i = aw
	j = 0
	goto b
l:
	pb = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = pb
	pc = m.G1
	pd = m.G16
	pe = *(*int32)(unsafe.Add(a, uint32(pd)))
	pf = m.Env.PyErr_Format(m, pe, pc+29047, b)
	a = m.M
	iP = 0
	z = b1
	t = b2
	A = iP
	B = iP
	C = b4
	D = b5
	goto d
A:
	iO = 0
	ax = iO
	ay = 75
	az = l
	aA = iO
	goto i
m:
	bw = 0
	bx = b
	by = bX
	bz = bY
	bA = bZ
	goto o
B:
	iN = 0
	F = iN
	G = iK
	H = iL
	I = iM
	J = iN
	goto f
C:
	iK = iI
	iL = iJ
	iM = 0
	goto B
D:
	iH = 0
	F = iH
	G = iE
	H = iF
	I = iH
	J = iG
	goto f
E:
	iD = 0
	z = iz
	t = iA
	A = iB
	B = iD
	C = iD
	D = iC
	goto d
bs:
	d = 0
	c = b
	e = cq
	goto a
y:
	jJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if jJ != 0 {
		goto c
	}
	jK = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[24])))
	if jL == 0 {
		goto bw
	}
	cr = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[14])))
	jN = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[25])))
	jO = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[26])))
	jP = m.Env.PyObject_SetAttr(m, jM, jN, jO)
	a = m.M
	if jP < 0 {
		goto c
	}
bw:
	cs = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if cs == 0 {
		goto c
	}
	jQ = m.G1
	jR = m.Env.PyDict_GetItemString(m, cs, jQ+43766)
	a = m.M
	if jR != 0 {
		goto bx
	}
	dT = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[14])))
	jT = m.Env.PyDict_SetItemString(m, cs, dT+43766, jS)
	a = m.M
	if jT < 0 {
		goto c
	}
bx:
	jU = Fn1647(m)
	a = m.M
	if jU < 0 {
		goto c
	}
	jV = Fn1648(m)
	a = m.M
	if jV < 0 {
		goto c
	}
	jW = Fn1649(m)
	a = m.M
	if jW < 0 {
		goto c
	}
	jX = Fn1650(m)
	a = m.M
	if jX < 0 {
		goto c
	}
	jY = Fn1651(m)
	a = m.M
	if jY < 0 {
		goto c
	}
	jZ = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[27])))
	ct = 0
	aD = Fn1652(m, j0, ct, ct)
	a = m.M
	if aD == ct {
		goto c
	}
	dU = 0
	dV = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[15])))
	j2 = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[27])))
	j3 = m.Env.PyDict_SetItem(m, j1, j2, aD)
	a = m.M
	if !(dU <= j3) {
		g = 1
		h = aD
		i = dU
		j = 0
		goto b
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dW {
		goto F
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dX
	if dX != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
F:
	bO = 1
	cu = 0
	j4 = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[28])))
	aE = Fn1652(m, j5, cu, cu)
	a = m.M
	if aE == 0 {
		d = bO
		c = b
		e = 2
		goto a
	}
	dY = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[15])))
	j7 = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[29])))
	j8 = m.Env.PyDict_SetItem(m, j6, j7, aE)
	a = m.M
	if !(0 <= j8) {
		g = 2
		h = aE
		i = cu
		j = 0
		goto b
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dZ {
		goto G
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = d0
	if d0 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
G:
	cv = 0
	j9 = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[30])))
	aF = Fn1652(m, ka, cv, cv)
	a = m.M
	if aF == 0 {
		d = bO
		c = b
		e = 3
		goto a
	}
	d1 = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[15])))
	kc = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[29])))
	kd = m.Env.PyDict_SetItem(m, kb, kc, aF)
	a = m.M
	if !(0 <= kd) {
		g = 3
		h = aF
		i = cv
		j = 0
		goto b
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < d2 {
		goto H
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = d3
	if d3 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
H:
	cw = 0
	ke = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[31])))
	aG = Fn1652(m, kf, cw, cw)
	a = m.M
	if aG == 0 {
		d = bO
		c = b
		e = 4
		goto a
	}
	d4 = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[15])))
	kh = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[29])))
	ki = m.Env.PyDict_SetItem(m, kg, kh, aG)
	a = m.M
	if !(0 <= ki) {
		g = 4
		h = aG
		i = cw
		j = 0
		goto b
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < d5 {
		goto I
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = d6
	if d6 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
I:
	bP = 0
	kj = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[32])))
	aH = Fn1652(m, kk, bP, bP)
	a = m.M
	if aH == 0 {
		d = bO
		c = b
		e = 5
		goto a
	}
	d7 = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[15])))
	km = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[32])))
	kn = m.Env.PyDict_SetItem(m, kl, km, aH)
	a = m.M
	if !(0 <= kn) {
		g = 5
		h = aH
		i = bP
		j = 0
		goto b
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < d8 {
		goto J
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = d9
	if d9 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
J:
	ea = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ko
	u = 1
	kp = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[29])))
	ai = Fn1652(m, kp, b+80, u)
	a = m.M
	if ai == 0 {
		d = u
		c = b
		e = 6
		goto a
	}
	eb = 6
	kq = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[33])))
	aI = Fn1653(m, ai, ec)
	a = m.M
	if aI == 0 {
		au = eb
		av = ai
		aw = bP
		goto g
	}
	ed = 0
	kr = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[15])))
	kt = m.Env.PyDict_SetItem(m, ks, ec, aI)
	a = m.M
	if !(ed <= kt) {
		g = eb
		h = ai
		i = aI
		j = ed
		goto b
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ee {
		goto K
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ef
	if ef != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
K:
	eg = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eg {
		goto L
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eh
	if eh != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
L:
	ei = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[34])))
	kv = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[35])))
	f = Fn1654(m, ku, kv)
	a = m.M
	if f == 0 {
		d = u
		c = b
		e = 8
		goto a
	}
	ej = 10
	cx = 0
	aT = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[36])))
	kx = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[35])))
	ky = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[15])))
	kz = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[37])))
	L = Fn1655(m, aT+729776, kw, cx, kx, ky, kz)
	a = m.M
	if L == cx {
		au = ej
		av = f
		aw = cx
		goto g
	}
	kA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, L)
	a = m.M
	kB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kC = m.G9
	kD = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[38])))
	if kB != kC {
		goto by
	}
	kE = m.Env.PyDict_SetItem(m, f, ek, L)
	a = m.M
	el = kE
bz:
	em = 0
	if em <= el {
		goto bA
	}
	g = ej
	h = f
	i = L
	j = em
	goto b
by:
	kF = m.Env.PyObject_SetItem(m, f, ek, L)
	a = m.M
	el = kF
	goto bz
bA:
	en = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < en {
		goto M
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eo
	if eo != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
M:
	ep = 14
	cy = 0
	aU = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[39])))
	kH = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[35])))
	kI = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[15])))
	kJ = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[40])))
	N = Fn1655(m, aU+729792, kG, cy, kH, kI, kJ)
	a = m.M
	if N == cy {
		au = ep
		av = f
		aw = cy
		goto g
	}
	kK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, N)
	a = m.M
	kL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kM = m.G9
	kN = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[41])))
	if kL != kM {
		goto bB
	}
	kO = m.Env.PyDict_SetItem(m, f, eq, N)
	a = m.M
	er = kO
bC:
	es = 0
	if es <= er {
		goto bD
	}
	g = ep
	h = f
	i = N
	j = es
	goto b
bB:
	kP = m.Env.PyObject_SetItem(m, f, eq, N)
	a = m.M
	er = kP
	goto bC
bD:
	et = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < et {
		goto N
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eu
	if eu != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
N:
	ev = 17
	cz = 0
	aV = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[42])))
	kR = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[35])))
	kS = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[15])))
	kT = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[43])))
	O = Fn1655(m, aV+729808, kQ, cz, kR, kS, kT)
	a = m.M
	if O == cz {
		au = ev
		av = f
		aw = cz
		goto g
	}
	kU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, O)
	a = m.M
	kV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kW = m.G9
	kX = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[44])))
	if kV != kW {
		goto bE
	}
	kY = m.Env.PyDict_SetItem(m, f, ew, O)
	a = m.M
	ex = kY
bF:
	ey = 0
	if ey <= ex {
		goto bG
	}
	g = ev
	h = f
	i = O
	j = ey
	goto b
bE:
	kZ = m.Env.PyObject_SetItem(m, f, ew, O)
	a = m.M
	ex = kZ
	goto bF
bG:
	ez = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ez {
		goto O
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eA
	if eA != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
O:
	eB = 28
	cA = 0
	aW = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[45])))
	k1 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[35])))
	k2 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[15])))
	k3 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[46])))
	P = Fn1655(m, aW+729824, k0, cA, k1, k2, k3)
	a = m.M
	if P == cA {
		au = eB
		av = f
		aw = cA
		goto g
	}
	k4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	k5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	k6 = m.G9
	k7 = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[47])))
	if k5 != k6 {
		goto bH
	}
	k8 = m.Env.PyDict_SetItem(m, f, eC, P)
	a = m.M
	eD = k8
bI:
	eE = 0
	if eE <= eD {
		goto bJ
	}
	g = eB
	h = f
	i = P
	j = eE
	goto b
bH:
	k9 = m.Env.PyObject_SetItem(m, f, eC, P)
	a = m.M
	eD = k9
	goto bI
bJ:
	eF = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eF {
		goto P
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eG
	if eG != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
P:
	eH = 31
	cB = 0
	aX = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[48])))
	lb = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[35])))
	lc = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[15])))
	ld = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[49])))
	Q = Fn1655(m, aX+729840, la, cB, lb, lc, ld)
	a = m.M
	if Q == cB {
		au = eH
		av = f
		aw = cB
		goto g
	}
	le = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Q)
	a = m.M
	lf = *(*int32)(unsafe.Add(a, uint32(f)+4))
	lg = m.G9
	lh = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[50])))
	if lf != lg {
		goto bK
	}
	li = m.Env.PyDict_SetItem(m, f, eI, Q)
	a = m.M
	eJ = li
bL:
	eK = 0
	if eK <= eJ {
		goto bM
	}
	g = eH
	h = f
	i = Q
	j = eK
	goto b
bK:
	lj = m.Env.PyObject_SetItem(m, f, eI, Q)
	a = m.M
	eJ = lj
	goto bL
bM:
	eL = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eL {
		goto Q
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eM
	if eM != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
Q:
	eN = 40
	cC = 0
	aY = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[51])))
	ll = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[35])))
	lm = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[15])))
	ln = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[52])))
	R = Fn1655(m, aY+729856, lk, cC, ll, lm, ln)
	a = m.M
	if R == cC {
		au = eN
		av = f
		aw = cC
		goto g
	}
	lo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	lp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	lq = m.G9
	lr = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[53])))
	if lp != lq {
		goto bN
	}
	ls = m.Env.PyDict_SetItem(m, f, eO, R)
	a = m.M
	eP = ls
bO:
	eQ = 0
	if eQ <= eP {
		goto bP
	}
	g = eN
	h = f
	i = R
	j = eQ
	goto b
bN:
	lt = m.Env.PyObject_SetItem(m, f, eO, R)
	a = m.M
	eP = lt
	goto bO
bP:
	eR = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eR {
		goto R
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eS
	if eS != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
R:
	eT = 8
	eU = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[34])))
	lv = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[18])))
	aj = Fn1656(m, lu, lv, f)
	a = m.M
	if aj == 0 {
		eV = 0
		g = eT
		h = f
		i = eV
		j = eV
		goto b
	}
	lw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aj)
	a = m.M
	eW = 0
	eX = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[15])))
	ly = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[34])))
	lz = m.Env.PyDict_SetItem(m, lx, ly, aj)
	a = m.M
	if lz < eW {
		g = eT
		h = f
		i = aj
		j = eW
		goto b
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eY {
		goto S
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eZ
	if eZ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
S:
	e0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < e0 {
		goto T
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = e1
	if e1 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
T:
	e2 = 62
	lA = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[34])))
	aZ = Fn1657(m, lB)
	a = m.M
	if aZ == 0 {
		d = u
		c = b
		e = e2
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aJ = Fn1658(m, aZ, b+84, -2147483648)
	a = m.M
	e3 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < e3 {
		goto U
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = e4
	if e4 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
U:
	if aJ == 0 {
		d = u
		c = b
		e = e2
		goto a
	}
	e5 = 0
	e6 = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[15])))
	lD = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[54])))
	lE = m.Env.PyDict_SetItem(m, lC, lD, aJ)
	a = m.M
	if !(e5 <= lE) {
		g = 62
		h = aJ
		i = e5
		j = 0
		goto b
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < e7 {
		goto V
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = e8
	if e8 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
V:
	a0 = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[55])))
	lG = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[35])))
	lH = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[15])))
	lI = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[56])))
	S = Fn1655(m, a0+729872, lF, 0, lG, lH, lI)
	a = m.M
	if S == 0 {
		d = u
		c = b
		e = 65
		goto a
	}
	lJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	lK = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(S)+64)) = cD
	e9 = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < e9 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = e9 + 1
bQ:
	fa = 0
	fb = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[15])))
	lM = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[55])))
	lN = m.Env.PyDict_SetItem(m, lL, lM, S)
	a = m.M
	if !(fa <= lN) {
		g = 65
		h = S
		i = fa
		j = 0
		goto b
	}
	fc = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fc {
		goto W
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fd
	if fd != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
W:
	lO = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[54])))
	T = Fn1657(m, lP)
	a = m.M
	if T == 0 {
		d = u
		c = b
		e = 69
		goto a
	}
	lQ = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[41])))
	lR = *(*int32)(unsafe.Add(a, uint32(T)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(lR)+72))
	if ff == 0 {
		goto bR
	}
	lS = m.T0[ff].(func(*base.Module, int32, int32) int32)(m, T, fe)
	a = m.M
	ak = lS
bS:
	if ak != 0 {
		goto bT
	}
	cE = 0
	bn = 69
	bo = T
	bp = cE
	bq = cE
	br = cE
	goto p
bR:
	lT = m.Env.PyObject_GetAttr(m, T, fe)
	a = m.M
	ak = lT
	goto bS
bT:
	fg = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fg {
		goto X
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fh
	if fh != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
X:
	lU = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[55])))
	a1 = Fn1657(m, lV)
	a = m.M
	if a1 == 0 {
		bX = 69
		bY = ak
		bZ = 0
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	lW = m.G1
	lX = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = lX
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a1
	bQ = Fn1658(m, ak, b+84, -2147483646)
	a = m.M
	fi = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fi {
		goto Y
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fj
	if fj != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
Y:
	fk = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fk {
		goto Z
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fl
	if fl != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
Z:
	if bQ == 0 {
		d = u
		c = b
		e = 69
		goto a
	}
	fm = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < fm {
		goto aa
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = fn
	if fn != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
aa:
	fo = 0
	a2 = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[59])))
	lZ = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[35])))
	l1 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[15])))
	l2 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[60])))
	al = Fn1655(m, a2+729888, lY, fo, lZ, l1, l2)
	a = m.M
	if al == 0 {
		d = u
		c = b
		e = 72
		goto a
	}
	l3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, al)
	a = m.M
	fp = m.G1
	l4 = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[15])))
	l5 = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[59])))
	l6 = m.Env.PyDict_SetItem(m, l4, l5, al)
	a = m.M
	if !(0 <= l6) {
		g = 72
		h = al
		i = fo
		j = 0
		goto b
	}
	fq = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fq {
		goto ab
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fr
	if fr != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ab:
	fs = 0
	l7 = m.G1
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[61])))
	l = m.Env.PyUnicode_Split(m, l8, fs, int32(-1))
	a = m.M
	if l == 0 {
		d = u
		c = b
		e = 74
		goto a
	}
	l9 = m.G1
	ft = 74
	fu = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ma = m.G11
	if fu != ma {
		b0 = fu
		b1 = ft
		b2 = l
		b3 = l9 + 8167
		b4 = fs
		b5 = 0
		goto l
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a3 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = a3 + 1
	if a3 == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = a3
	if a3 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	mb = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if mb < 1 {
		goto ac
	}
	fv = 0
	fw = fv
	cF = fv
bU:
	mc = *(*int32)(unsafe.Add(a, uint32(l)+12))
	v = *(*int32)(unsafe.Add(a, uint32(mc+cF)))
	fx = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fx {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = fx + 1
bV:
	fy = *(*int32)(unsafe.Add(a, uint32(v)+4))
	md = m.G33
	if fy == md {
		goto ad
	}
	me = m.G1
	mf = m.G5
	if v == mf {
		goto ad
	}
	b0 = fy
	b1 = ft
	b2 = v
	b3 = me + 29556
	b4 = l
	b5 = 0
	goto l
ac:
	fY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fY {
		goto ae
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fZ
	if fZ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ae:
	f0 = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[62])))
	cJ = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[14])))
	mw = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	f2 = *(*int32)(unsafe.Add(a, uint32(mw)+76))
	if f2 == 0 {
		goto bW
	}
	mx = m.T0[f2].(func(*base.Module, int32, int32, int32) int32)(m, cJ, f1, 0)
	a = m.M
	f3 = mx
bX:
	cK = 1
	if 0 <= f3 {
		goto bY
	}
	d = cK
	c = b
	e = 76
	goto a
ad:
	fz = 0
	fA = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[15])))
	mh = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[62])))
	mi = m.Env.PyDict_SetItem(m, mg, mh, v)
	a = m.M
	if !(fz <= mi) {
		fB = 0
		z = 74
		t = v
		A = fz
		B = fB
		C = l
		D = fB
		goto d
	}
	fC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fC {
		goto af
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fD
	if fD != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
af:
	mj = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[54])))
	U = Fn1657(m, mk)
	a = m.M
	if U == 0 {
		goto A
	}
	ml = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[41])))
	mm = *(*int32)(unsafe.Add(a, uint32(U)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(mm)+72))
	if fF == 0 {
		goto bZ
	}
	mn = m.T0[fF].(func(*base.Module, int32, int32) int32)(m, U, fE)
	a = m.M
	r = mn
b0:
	if r != 0 {
		goto b1
	}
	fG = 0
	F = fG
	G = 75
	H = U
	I = l
	J = fG
	goto f
bZ:
	mo = m.Env.PyObject_GetAttr(m, U, fE)
	a = m.M
	r = mo
	goto b0
b1:
	fH = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fH {
		goto ag
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fI
	if fI != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ag:
	mp = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[62])))
	aK = Fn1657(m, mq)
	a = m.M
	if aK == 0 {
		ax = r
		ay = 75
		az = l
		aA = 0
		goto i
	}
	mr = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[59])))
	a4 = Fn1657(m, ms)
	a = m.M
	if a4 == 0 {
		F = r
		G = 75
		H = aK
		I = l
		J = 0
		goto f
	}
	mt = *(*int32)(unsafe.Add(a, uint32(r)+4))
	mu = m.G32
	if mt == mu {
		goto b2
	}
	a5 = r
	fN = -2147483646
	cI = 0
	fO = cd
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aK
	bR = Fn1658(m, a5, fO, fN)
	a = m.M
	Fn1644(m, cI)
	a = m.M
	fP = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fP {
		goto ah
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fQ
	if fQ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
ah:
	fR = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fR {
		goto ai
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fS
	if fS != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
ai:
	fT = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fT {
		goto aj
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fU
	if fU != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aj:
	if bR == 0 {
		goto A
	}
	fV = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < fV {
		goto ak
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = fW
	if fW != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
ak:
	fX = fw + 1
	mv = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if fX < mv {
		fw = fX
		cF = cF + 4
		goto bU
	}
	goto ac
b2:
	cG = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(r)+12))
	fJ = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < fJ {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = fJ + 1
b4:
	fK = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < fK {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = fK + 1
b5:
	fL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fL {
		goto al
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fM
	if fM != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
al:
	a5 = cG
	fN = 3
	cI = cH
	fO = b + 80
	goto b3
bW:
	my = m.Env.PyObject_SetAttr(m, cJ, f1, int32(0))
	a = m.M
	f3 = my
	goto bX
bY:
	a6 = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[63])))
	mA = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[35])))
	mB = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[15])))
	mC = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[64])))
	am = Fn1655(m, a6+729904, mz, 0, mA, mB, mC)
	a = m.M
	if am == 0 {
		d = cK
		c = b
		e = 79
		goto a
	}
	mD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	f4 = 0
	f5 = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[15])))
	mF = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[63])))
	mG = m.Env.PyDict_SetItem(m, mE, mF, am)
	a = m.M
	if !(f4 <= mG) {
		bX = 79
		bY = am
		bZ = f4
		goto m
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < f6 {
		goto am
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = f7
	if f7 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
am:
	mH = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[65])))
	k = m.Env.PyUnicode_Split(m, mI, int32(0), int32(-1))
	a = m.M
	if k == 0 {
		d = cK
		c = b
		e = 81
		goto a
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	mJ = m.G11
	if f8 != mJ {
		f9 = m.G1
		mK = *(*int32)(unsafe.Add(a, uint32(f8)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = f9 + 8167
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = mK
		mL = m.G16
		mM = *(*int32)(unsafe.Add(a, uint32(mL)))
		mN = m.Env.PyErr_Format(m, mM, f9+29047, b+16)
		a = m.M
		bX = 81
		bY = k
		bZ = 0
		goto m
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a7 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = a7 + 1
	if a7 == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = a7
	if a7 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	mO = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if mO < 1 {
		goto an
	}
	ga = 0
	cL = ga
	gb = ga
b6:
	mP = *(*int32)(unsafe.Add(a, uint32(k)+12))
	w = *(*int32)(unsafe.Add(a, uint32(mP+cL)))
	gc = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gc {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = gc + 1
b7:
	gd = *(*int32)(unsafe.Add(a, uint32(w)+4))
	mQ = m.G33
	if gd == mQ {
		goto ao
	}
	mR = m.G1
	mS = m.G5
	if w == mS {
		goto ao
	}
	b0 = gd
	b1 = 81
	b2 = k
	b3 = mR + 29556
	b4 = w
	b5 = 0
	goto l
an:
	gI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gI {
		goto ap
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gJ
	if gJ != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ap:
	gK = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[66])))
	cR = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[14])))
	nb = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	gM = *(*int32)(unsafe.Add(a, uint32(nb)+76))
	if gM == 0 {
		goto b8
	}
	nc = m.T0[gM].(func(*base.Module, int32, int32, int32) int32)(m, cR, gL, 0)
	a = m.M
	gN = nc
b9:
	o = 1
	if 0 <= gN {
		goto ca
	}
	d = o
	c = b
	e = 83
	goto a
ao:
	ge = 0
	gf = m.G1
	mT = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[15])))
	mU = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[66])))
	mV = m.Env.PyDict_SetItem(m, mT, mU, w)
	a = m.M
	if !(ge <= mV) {
		gg = 0
		z = 81
		t = k
		A = ge
		B = gg
		C = w
		D = gg
		goto d
	}
	gh = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gh {
		goto aq
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gi
	if gi != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aq:
	aL = 82
	cM = 0
	mW = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[54])))
	V = Fn1657(m, mX)
	a = m.M
	if V == 0 {
		iz = aL
		iA = k
		iB = 0
		iC = cM
		goto E
	}
	mY = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[41])))
	mZ = *(*int32)(unsafe.Add(a, uint32(V)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(mZ)+72))
	if gk == 0 {
		goto cb
	}
	m0 = m.T0[gk].(func(*base.Module, int32, int32) int32)(m, V, gj)
	a = m.M
	q = m0
cc:
	if q != 0 {
		goto cd
	}
	cN = 0
	z = aL
	t = k
	A = cN
	B = cN
	C = cN
	D = V
	goto d
cb:
	m1 = m.Env.PyObject_GetAttr(m, V, gj)
	a = m.M
	q = m1
	goto cc
cd:
	gl = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gl {
		goto ar
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gm
	if gm != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ar:
	m2 = m.G1
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[66])))
	aM = Fn1657(m, m3)
	a = m.M
	if aM == 0 {
		gn = 0
		z = aL
		t = k
		A = gn
		B = q
		C = gn
		D = cM
		goto d
	}
	m4 = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[67])))
	aN = m.Env.PyNumber_Add(m, m5, aM)
	a = m.M
	if aN == 0 {
		gp = 0
		z = aL
		t = k
		A = gp
		B = q
		C = gp
		D = aM
		goto d
	}
	gq = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gq {
		goto as
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gr
	if gr != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
as:
	m6 = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[63])))
	a8 = Fn1657(m, m7)
	a = m.M
	if a8 == 0 {
		z = aL
		t = k
		A = aN
		B = q
		C = 0
		D = cM
		goto d
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	m9 = m.G32
	if m8 == m9 {
		goto ce
	}
	gw = -2147483646
	gx = cd
	a9 = q
	cQ = 0
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aN
	bS = Fn1658(m, a9, gx, gw)
	a = m.M
	Fn1644(m, cQ)
	a = m.M
	gy = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gy {
		goto at
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gz
	if gz != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
at:
	gA = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gA {
		goto au
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = gB
	if gB != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
au:
	gC = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gC {
		goto av
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = gD
	if gD != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
av:
	if bS != 0 {
		goto cg
	}
	gE = 0
	g = aL
	h = k
	i = gE
	j = gE
	goto b
ce:
	cO = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(q)+12))
	gs = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < gs {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = gs + 1
ch:
	gt = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < gt {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = gt + 1
ci:
	gu = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gu {
		goto aw
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gv
	if gv != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aw:
	gw = 3
	gx = b + 80
	a9 = cO
	cQ = cP
	goto cf
cg:
	gF = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < gF {
		goto ax
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = gG
	if gG != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
ax:
	gH = gb + 1
	na = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if gH < na {
		cL = cL + 4
		gb = gH
		goto b6
	}
	goto an
b8:
	nd = m.Env.PyObject_SetAttr(m, cR, gL, int32(0))
	a = m.M
	gN = nd
	goto b9
ca:
	ba = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[68])))
	nf = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[35])))
	ng = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[15])))
	nh = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[69])))
	an = Fn1655(m, ba+729920, ne, 0, nf, ng, nh)
	a = m.M
	if an == 0 {
		d = o
		c = b
		e = 86
		goto a
	}
	ni = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	gO = 0
	gP = m.G1
	nj = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[15])))
	nk = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[68])))
	nl = m.Env.PyDict_SetItem(m, nj, nk, an)
	a = m.M
	if !(gO <= nl) {
		g = 86
		h = an
		i = gO
		j = 0
		goto b
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gQ {
		goto ay
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gR
	if gR != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ay:
	nm = m.G1
	nn = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[54])))
	W = Fn1657(m, nn)
	a = m.M
	if W == 0 {
		d = o
		c = b
		e = 94
		goto a
	}
	no = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[41])))
	np = *(*int32)(unsafe.Add(a, uint32(W)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(np)+72))
	if gT == 0 {
		goto cj
	}
	nq = m.T0[gT].(func(*base.Module, int32, int32) int32)(m, W, gS)
	a = m.M
	ao = nq
ck:
	if ao != 0 {
		goto cl
	}
	iI = 94
	iJ = W
	goto C
cj:
	nr = m.Env.PyObject_GetAttr(m, W, gS)
	a = m.M
	ao = nr
	goto ck
cl:
	gU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gU {
		goto az
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gV
	if gV != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
az:
	ns = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[68])))
	bb = Fn1657(m, nt)
	a = m.M
	if bb == 0 {
		ae = b
		af = 95
		ag = ao
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	nu = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = nv
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bb
	bT = Fn1658(m, ao, b+84, -2147483646)
	a = m.M
	gW = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gW {
		goto aA
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = gX
	if gX != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aA:
	gY = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gY {
		goto aB
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gZ
	if gZ != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aB:
	if bT == 0 {
		d = o
		c = b
		e = 94
		goto a
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < g0 {
		goto aC
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = g1
	if g1 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
aC:
	g2 = 0
	bc = m.G1
	nw = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[71])))
	nx = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[35])))
	ny = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[15])))
	nz = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[72])))
	ap = Fn1655(m, bc+729936, nw, g2, nx, ny, nz)
	a = m.M
	if ap == 0 {
		d = o
		c = b
		e = 98
		goto a
	}
	nA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	g3 = m.G1
	nB = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[15])))
	nC = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[71])))
	nD = m.Env.PyDict_SetItem(m, nB, nC, ap)
	a = m.M
	if !(0 <= nD) {
		g = 98
		h = ap
		i = g2
		j = 0
		goto b
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < g4 {
		goto aD
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = g5
	if g5 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aD:
	g6 = 0
	bd = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[73])))
	nF = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[35])))
	nG = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[15])))
	nH = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[74])))
	aq = Fn1655(m, bd+729952, nE, g6, nF, nG, nH)
	a = m.M
	if aq == 0 {
		d = o
		c = b
		e = 115
		goto a
	}
	nI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	g7 = m.G1
	nJ = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[15])))
	nK = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[73])))
	nL = m.Env.PyDict_SetItem(m, nJ, nK, aq)
	a = m.M
	if !(0 <= nL) {
		g = 115
		h = aq
		i = g6
		j = 0
		goto b
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < g8 {
		goto aE
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = g9
	if g9 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aE:
	ha = 0
	be = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[75])))
	nN = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[35])))
	nO = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[15])))
	nP = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[76])))
	ar = Fn1655(m, be+729968, nM, ha, nN, nO, nP)
	a = m.M
	if ar == 0 {
		d = o
		c = b
		e = 132
		goto a
	}
	nQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ar)
	a = m.M
	hb = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[15])))
	nS = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[75])))
	nT = m.Env.PyDict_SetItem(m, nR, nS, ar)
	a = m.M
	if !(0 <= nT) {
		g = 132
		h = ar
		i = ha
		j = 0
		goto b
	}
	hc = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hc {
		goto aF
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hd
	if hd != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aF:
	bf = m.G1
	nU = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[77])))
	nV = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[35])))
	nW = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[15])))
	nX = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[78])))
	X = Fn1655(m, bf+729984, nU, 0, nV, nW, nX)
	a = m.M
	if X == 0 {
		d = o
		c = b
		e = 172
		goto a
	}
	nY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	nZ = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(X)+64)) = cS
	he = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < he {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = he + 1
cm:
	hf = 0
	hg = m.G1
	n0 = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[15])))
	n1 = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[77])))
	n2 = m.Env.PyDict_SetItem(m, n0, n1, X)
	a = m.M
	if !(hf <= n2) {
		g = 172
		h = X
		i = hf
		j = 0
		goto b
	}
	hh = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hh {
		goto aG
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hi
	if hi != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aG:
	n3 = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[54])))
	Y = Fn1657(m, n4)
	a = m.M
	if Y == 0 {
		d = o
		c = b
		e = 184
		goto a
	}
	n5 = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[47])))
	n6 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	hk = *(*int32)(unsafe.Add(a, uint32(n6)+72))
	if hk == 0 {
		goto cn
	}
	n7 = m.T0[hk].(func(*base.Module, int32, int32) int32)(m, Y, hj)
	a = m.M
	as = n7
co:
	if as != 0 {
		goto cp
	}
	iI = 184
	iJ = Y
	goto C
cn:
	n8 = m.Env.PyObject_GetAttr(m, Y, hj)
	a = m.M
	as = n8
	goto co
cp:
	hl = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hl {
		goto aH
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hm
	if hm != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aH:
	n9 = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[77])))
	bg = Fn1657(m, oa)
	a = m.M
	if bg == 0 {
		bX = 184
		bY = as
		bZ = 0
		goto m
	}
	ob = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ob
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bg
	bU = Fn1658(m, as, b+84, -2147483646)
	a = m.M
	hn = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < hn {
		goto aI
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = ho
	if ho != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
aI:
	hp = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hp {
		goto aJ
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hq
	if hq != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aJ:
	if bU == 0 {
		d = o
		c = b
		e = 184
		goto a
	}
	hr = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < hr {
		goto aK
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = hs
	if hs != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
aK:
	bh = m.G1
	oc = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[80])))
	od = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[35])))
	oe = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[15])))
	of = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[81])))
	Z = Fn1655(m, bh+730000, oc, 0, od, oe, of)
	a = m.M
	if Z == 0 {
		d = o
		c = b
		e = 187
		goto a
	}
	og = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Z)
	a = m.M
	oh = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(Z)+64)) = cT
	ht = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < ht {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = ht + 1
cq:
	hu = 0
	hv = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[15])))
	oj = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[80])))
	ok = m.Env.PyDict_SetItem(m, oi, oj, Z)
	a = m.M
	if !(hu <= ok) {
		g = 187
		h = Z
		i = hu
		j = 0
		goto b
	}
	hw = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hw {
		goto aL
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hx
	if hx != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aL:
	ol = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[54])))
	aa = Fn1657(m, om)
	a = m.M
	if aa == 0 {
		d = o
		c = b
		e = 217
		goto a
	}
	on = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[47])))
	oo = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	hz = *(*int32)(unsafe.Add(a, uint32(oo)+72))
	if hz == 0 {
		goto cr
	}
	op = m.T0[hz].(func(*base.Module, int32, int32) int32)(m, aa, hy)
	a = m.M
	x = op
cs:
	hA = 0
	if x != 0 {
		goto ct
	}
	iK = 217
	iL = aa
	iM = hA
	goto B
cr:
	oq = m.Env.PyObject_GetAttr(m, aa, hy)
	a = m.M
	x = oq
	goto cs
ct:
	hB = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hB {
		goto aM
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hC
	if hC != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aM:
	or = m.G1
	os = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[29])))
	ab = Fn1657(m, os)
	a = m.M
	if ab == 0 {
		ae = b
		af = 217
		ag = x
		goto h
	}
	ot = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(ot)+uint32(_consts[70])))
	ou = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	hE = *(*int32)(unsafe.Add(a, uint32(ou)+72))
	if hE == 0 {
		goto cu
	}
	ov = m.T0[hE].(func(*base.Module, int32, int32) int32)(m, ab, hD)
	a = m.M
	E = ov
cv:
	if E != 0 {
		goto cw
	}
	F = 0
	G = 217
	H = ab
	I = hA
	J = x
	goto f
cu:
	ow = m.Env.PyObject_GetAttr(m, ab, hD)
	a = m.M
	E = ow
	goto cv
cw:
	hF = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < hF {
		goto aN
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = hG
	if hG != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aN:
	ox = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[83])))
	oy = *(*int32)(unsafe.Add(a, uint32(E)+4))
	hI = *(*int32)(unsafe.Add(a, uint32(oy)+72))
	if hI == 0 {
		goto cx
	}
	oz = m.T0[hI].(func(*base.Module, int32, int32) int32)(m, E, hH)
	a = m.M
	at = oz
cy:
	if at != 0 {
		goto cz
	}
	hJ = 0
	bn = 217
	bo = E
	bp = hJ
	bq = hJ
	br = x
	goto p
cx:
	oA = m.Env.PyObject_GetAttr(m, E, hH)
	a = m.M
	at = oA
	goto cy
cz:
	hK = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hK {
		goto aO
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = hL
	if hL != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aO:
	oB = m.G1
	oC = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[80])))
	bi = Fn1657(m, oC)
	a = m.M
	if bi == 0 {
		iE = 217
		iF = at
		iG = x
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = at
	bV = Fn1658(m, x, b+84, -2147483646)
	a = m.M
	hM = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hM {
		goto aP
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = hN
	if hN != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aP:
	hO = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < hO {
		goto aQ
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = hP
	if hP != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
aQ:
	hQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hQ {
		goto aR
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hR
	if hR != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aR:
	if bV == 0 {
		d = o
		c = b
		e = 217
		goto a
	}
	hS = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < hS {
		goto aS
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = hT
	if hT != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
aS:
	bj = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[84])))
	oE = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[35])))
	oF = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[15])))
	oG = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[85])))
	ac = Fn1655(m, bj+730016, oD, 0, oE, oF, oG)
	a = m.M
	if ac == 0 {
		d = o
		c = b
		e = 220
		goto a
	}
	oH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	oI = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(ac)+64)) = cU
	hU = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < hU {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = hU + 1
cA:
	hV = 0
	hW = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[15])))
	oK = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[84])))
	oL = m.Env.PyDict_SetItem(m, oJ, oK, ac)
	a = m.M
	if !(hV <= oL) {
		g = 220
		h = ac
		i = hV
		j = 0
		goto b
	}
	hX = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < hX {
		goto aT
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = hY
	if hY != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aT:
	hZ = m.G1
	oM = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = oM
	pt = *(*int64)(unsafe.Add(a, uint32(hZ)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = pt
	n = m.Env.PyTuple_FromArray(m, b+80, int32(3))
	a = m.M
	if n == 0 {
		d = o
		c = b
		e = 240
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bk {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bk + 1
	if bk == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bk
	if bk != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	cV = 16
cB:
	y = *(*int32)(unsafe.Add(a, uint32(n+cV)))
	h0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < h0 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = h0 + 1
cC:
	h1 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	oN = m.G8
	if h1 == oN {
		goto aU
	}
	oO = m.G1
	oP = m.G5
	if y == oP {
		goto aU
	}
	b0 = h1
	b1 = 240
	b2 = y
	b3 = oO + 67950
	b4 = 0
	b5 = n
	goto l
cD:
	iq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < iq {
		goto aV
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ir
	if ir != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aV:
	is = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[89])))
	cZ = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[14])))
	o5 = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	iu = *(*int32)(unsafe.Add(a, uint32(o5)+76))
	if iu == 0 {
		goto cE
	}
	o6 = m.T0[iu].(func(*base.Module, int32, int32, int32) int32)(m, cZ, it, 0)
	a = m.M
	iv = o6
cF:
	if 0 <= iv {
		goto cG
	}
	d = 1
	c = b
	e = 242
	goto a
aU:
	h2 = 0
	h3 = m.G1
	oQ = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[15])))
	oR = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[89])))
	oS = m.Env.PyDict_SetItem(m, oQ, oR, y)
	a = m.M
	if !(h2 <= oS) {
		iz = 240
		iA = y
		iB = h2
		iC = n
		goto E
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < h4 {
		goto aW
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = h5
	if h5 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aW:
	oT = m.G1
	oU = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[54])))
	ad = Fn1657(m, oU)
	a = m.M
	if ad == 0 {
		ae = b
		af = 241
		ag = n
		goto h
	}
	oV = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[47])))
	oW = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	h7 = *(*int32)(unsafe.Add(a, uint32(oW)+72))
	if h7 == 0 {
		goto cH
	}
	oX = m.T0[h7].(func(*base.Module, int32, int32) int32)(m, ad, h6)
	a = m.M
	s = oX
cI:
	if s != 0 {
		goto cJ
	}
	iE = 241
	iF = ad
	iG = n
	goto D
cH:
	oY = m.Env.PyObject_GetAttr(m, ad, h6)
	a = m.M
	s = oY
	goto cI
cJ:
	h8 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < h8 {
		goto aX
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = h9
	if h9 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aX:
	oZ = m.G1
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[89])))
	aO = Fn1657(m, o0)
	a = m.M
	if aO == 0 {
		bw = 0
		bx = b
		by = 241
		bz = s
		bA = n
		goto o
	}
	o1 = m.G1
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[84])))
	bl = Fn1657(m, o2)
	a = m.M
	if bl == 0 {
		F = 0
		G = 241
		H = aO
		I = s
		J = n
		goto f
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	o4 = m.G32
	if o3 == o4 {
		goto cK
	}
	ie = -2147483646
	cY = 0
	ig = cd
	bm = s
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cY
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aO
	bW = Fn1658(m, bm, ig, ie)
	a = m.M
	Fn1644(m, cY)
	a = m.M
	ih = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ih {
		goto aY
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ii
	if ii != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aY:
	ij = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ij {
		goto aZ
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = ik
	if ik != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aZ:
	il = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < il {
		goto a0
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = im
	if im != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
a0:
	if bW != 0 {
		goto cM
	}
	ae = b
	af = 241
	ag = n
	goto h
cK:
	cW = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ia = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < ia {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = ia + 1
cN:
	ib = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < ib {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = ib + 1
cO:
	ic = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ic {
		goto a1
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = id
	if id != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
a1:
	ie = 3
	cY = cX
	ig = b + 80
	bm = cW
	goto cL
cM:
	in = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < in {
		goto a2
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = io
	if io != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
a2:
	ip = cV + 4
	if ip != 28 {
		cV = ip
		goto cB
	}
	goto cD
cE:
	o7 = m.Env.PyObject_SetAttr(m, cZ, it, int32(0))
	a = m.M
	iv = o7
	goto cF
cG:
	aP = m.Env.PyDict_New(m)
	a = m.M
	if aP == 0 {
		goto c
	}
	iw = m.G1
	o8 = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[15])))
	o9 = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[90])))
	pa = m.Env.PyDict_SetItem(m, o8, o9, aP)
	a = m.M
	if !(0 <= pa) {
		ae = b
		af = 1
		ag = aP
		goto h
	}
	ix = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ix {
		K = b
		goto e
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = iy
	if iy != 0 {
		K = b
		goto e
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	K = b
	goto e
a7:
	pn = m.Env.PyErr_Occurred(m)
	a = m.M
	if pn != 0 {
		K = c
		goto e
	}
	po = m.G1
	pp = m.G3
	pq = *(*int32)(unsafe.Add(a, uint32(pp)))
	m.Env.PyErr_SetString(m, pq, po+43761)
	a = m.M
	K = c
	goto e
a9:
	ja = 0
	goto ba
}
func Fn2044(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var lq, b, eo, lr, bJ, ep, cV, eq, cW, er, ls, lt, cX, es, cY, et int32
	var bK, lu, lv, lw, lx, ly, eu, cZ, c0, ev, lz, ew, ex, c1, aR, aS int32
	var lA, lB, lC, lD, ey, lE, aH, i, c2, ez, lF, lG, bL, aT, c3, aU int32
	var lH, c4, eA, lI, lJ, c5, eB, lK, lL, eC, eD, eE, bM, lM, eF, eG int32
	var bN, bO, c6, j, bP, bk, t, p, f, v, u, q, c, r, g, w int32
	var o, E, l, aI, e, z, y, s, lN, lO, eH, lP, c7, eI, c8, eJ int32
	var c9, eK, da, eL, eM, lQ, lR, lS, eN, eO, eP, eQ, lT, lU, lV, lW int32
	var eR, eS, lX, eT, lY, eU, lZ, l4, as, l5, eV, l6, eW, l7, l8, ae int32
	var eX, eY, eZ, l9, e0, ma, e1, mb, mc, Y, e2, e3, md, me, db, Z int32
	var e4, dc, e5, e6, e7, mf, mg, e8, e9, fa, mh, dd, bQ, fb, I, mi int32
	var fc, mj, mk, de, fd, ml, mm, mn, mo, df, fe, bR, ff, fg, fh, fi int32
	var fj, fk, fl, fm, fn, fo, aV, aW, fp, fq, d, C, fr, fs, ft, fu int32
	var fv, fw, mp, mq, aX, dg, fx, fy, fz, mr, ms, mt, mu, mv, mw, mx int32
	var my, fA, fB, mz, aY, h, fC, fD, fE, bS, aJ, mA, fF, fG, fH, fI int32
	var fJ, fK, mB, mC, mD, fL, mE, fM, fN, mF, fO, fP, fQ, mG, fR, mH int32
	var fS, mI, mJ, at, aZ, bl, mK, fT, mL, fU, mM, mN, J, fV, fW, mO int32
	var fX, mP, fY, mQ, mR, aa, fZ, mS, mT, ab, f0, dh, f1, f2, f3, mU int32
	var mV, f4, f5, f6, mW, bT, di, f7, af, mX, f8, mY, mZ, f9, m0, m1 int32
	var m2, m3, ga, gb, bU, gc, gd, ge, gf, gg, gh, m4, a0, gi, gj, bV int32
	var gk, gl, gm, gn, n, k, gp, gq, m5, m6, ag, gr, gs, gt, au, m7 int32
	var m8, m9, na, gu, gv, gw, gx, gy, nb, gz, gA, nc, nd, ne, gB, nf int32
	var gC, gD, gE, ng, nh, A, gF, gG, gH, gI, ni, gJ, gK, nj, nk, nl int32
	var gL, nm, gM, dj, nn, no, gN, gO, np, nq, gP, gQ, nr, dk, ns, bm int32
	var gR, gS, nt, nu, nv, gT, av, nw, gU, nx, gV, ny, nz, aw, gW, gX int32
	var gY, nA, nB, dl, dm, gZ, g0, g1, g2, bn, a1, g3, g4, nC, nD, aK int32
	var g5, g6, g7, g8, bW, g9, ha, nE, hb, nF, hc, nG, nH, F, hd, he int32
	var nI, hf, nJ, hg, nK, nL, a2, nM, nN, bX, hh, hi, hj, hk, hl, hm int32
	var hn, ho, nO, nP, hp, nQ, nR, hq, dn, nS, hr, bo, nT, bp, hs, ht int32
	var hu, hv, bq, hw, nU, hx, hy, nV, nW, nX, nY, nZ, bY, bZ, hz, hA int32
	var hB, b0, b1, hC, hD, hE, hF, do, dp, dq, dr, ds, dt, du, b2, hG int32
	var B, n0, n1, hH, n2, dv, n3, br, hI, hJ, n4, n5, n6, hK, ax, n7 int32
	var hL, n8, hM, n9, oa, ay, hN, hO, hP, ob, oc, dw, dx, hQ, hR, hS int32
	var hT, a3, bs, hU, hV, x, hW, hX, hY, hZ, a4, h0, h1, od, oe, of int32
	var og, h2, h3, h4, oh, dy, h5, oi, h6, az, h7, oj, ok, ol, om, on int32
	var b3, h8, h9, oo, b4, dz, ia, ib, ic, id, ie, bt, ig, ih, dA, dB int32
	var dC, op, oq, ii, ij, or, os, bu, ik, ot, ou, ah, il, im, ov, in int32
	var ow, io, ox, oy, ac, ip, iq, oz, oA, ir, b5, is, dD, it, iu, iv int32
	var iw, ix, oB, iy, oC, iz, iA, iB, oD, iC, oE, oF, dE, iD, oG, dF int32
	var oH, bv, iE, iF, oI, oJ, oK, iG, aA, oL, iH, oM, iI, oN, oO, aB int32
	var iJ, iK, iL, oP, oQ, dG, dH, iM, iN, iO, iP, bw, a5, iQ, iR, aL int32
	var iS, iT, iU, iV, b6, iW, iX, oR, iY, oS, iZ, oT, oU, G, i0, i1 int32
	var oV, i2, oW, i3, oX, oY, a6, oZ, o0, b7, i4, i5, i6, i7, i8, i9 int32
	var ja, jb, jc, jd, b8, b9, je, jf, jg, o1, o2, a7, jh, ji, dI, jj int32
	var jk, jl, jm, dJ, o3, jn, bx, jo, by, jp, jq, o4, ca, jr, js, jt int32
	var ju, aF, o5, jv, o6, jw, o7, o8, ad, jx, o9, pa, cb, jy, dK, jz int32
	var jA, jB, jC, jD, jE, jF, jG, jH, pb, pc, pd, pe, pf, jI, jJ, jK int32
	var jL, jM, jN, jO, jP, cc, jQ, jR, jS, jT, jU, jV, bz, bA, bB, bC int32
	var jW, jX, pg, dL, ph, bD, jY, jZ, pi, pj, pk, j0, aC, pl, j1, pm int32
	var j2, pn, po, aD, j3, j4, j5, pp, pq, dM, dN, j6, j7, j8, j9, a8 int32
	var bE, ka, kb, aM, kc, kd, ke, kf, cd, kg, kh, pr, ki, ps, kj, pt int32
	var pu, H, kk, kl, pv, km, pw, kn, px, py, a9, pz, pA, ce, ko, kp int32
	var kq, kr, ks, kt, ku, kv, kw, cf, kx, pB, dO, dP, dQ, dR, pC, ky int32
	var kz, kA, kB, kC, kD, kE, kF, kG, kH, kI, kJ, kK, kL, dS, dT, dU int32
	var dV, dW, dX, dY, dZ, d0, kM, aE, ba, bb, ai, aj, ak, al, am, an int32
	var ao, ap, aq, ar, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, kN int32
	var K, L, N, O, P, Q, D, R, S, T, U, V, W, X, kO, kP int32
	var d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, cr, cs, ct int32
	var cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, kQ, kR, cG, cH int32
	var cI, aN, cJ, aO, cK, cL, cM, cN, cO, aP, cP, aQ, kS, kT, kU, kV int32
	var kW, kX, kY, kZ, ee, ef, eg, eh, ei, ej, ek, el, em, en, k0, bc int32
	var bd, aG, be, bf, bg, bh, bi, bj, k1, k2, k3, k4, k5, k6, k7, k8 int32
	var k9, la, lb, lc, ld, le, cQ, lf, lg, cR, lh, li, bF, cS, pD, pE int32
	var pF, cT, lj, lk, cU, ll, lm, ln, bG, bH int32
	var pG, pH, pI, lo, lp int64
	var pJ, pK, pL, bI float64
	_, _, _, _ = lw, nZ, pf, pF
	lq = m.G0
	b = lq - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	eo = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = lr
	pG = *(*int64)(unsafe.Add(a, uint32(eo)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = pG
	if l3 == 0 {
		goto ag
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bJ < 0 {
		goto k
	}
	if bJ == 0 {
		goto ag
	}
	ep = l1 + l2<<2
	switch l2 {
	case 0:
		goto bO
	case 1:
		goto ah
	case 2:
		goto bP
	default:
	}
bQ:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	bK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bK + 19861
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bK + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bK + 29282
	lu = m.G16
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	lw = m.Env.PyErr_Format(m, lv, bK+107279, b+32)
	a = m.M
l:
	cU = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cU == 0 {
		goto w
	}
	ll = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < ll {
		goto w
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = lm
	if lm != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
w:
	ln = m.G1
	Fn1914(m, ln+19833, 472, ln+2217)
	a = m.M
	bG = b
	bH = 0
m:
	m.G0 = bG + 112
	return bH
k:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cT == 0 {
		goto l
	}
	lj = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < lj {
		goto l
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = lk
	if lk != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
	goto l
h:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	cS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cS + 19861
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cS + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cS + 29282
	pD = m.G16
	pE = *(*int32)(unsafe.Add(a, uint32(pD)))
	pF = m.Env.PyErr_Format(m, pE, cS+107279, b+64)
	a = m.M
	goto k
bR:
	bF = aR + 2
	goto h
bS:
	bF = aR + 3
	goto h
n:
	lE = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(b)+92))
	i = *(*int32)(unsafe.Add(a, uint32(b)+88))
	c2 = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[93])))
	ez = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < ez {
		bL = c2
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = ez + 1
	lF = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[93])))
	bL = lG
bT:
	aT = 0
	c3 = m.Env.PyList_New(m, aT)
	a = m.M
	if c3 != 0 {
		goto bU
	}
	aU = 0
	ee = aU
	ef = aU
	eg = b
	eh = bL
	ei = aT
	ej = 475
	ek = aU
	el = aU
	em = aU
	en = aU
ai:
	k0 = m.G1
	Fn1914(m, k0+19833, ej, k0+2217)
	a = m.M
	bc = ee
	bd = ef
	aG = eg
	be = eh
	bf = ei
	bg = ek
	bh = el
	bi = em
	bj = en
aj:
	if be == 0 {
		goto x
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < k1 {
		goto x
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = k2
	if k2 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
x:
	if bj == 0 {
		goto y
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < k3 {
		goto y
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = k4
	if k4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
y:
	if bd == 0 {
		goto z
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < k5 {
		goto z
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = k6
	if k6 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
z:
	if bc == 0 {
		goto A
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < k7 {
		goto A
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = k8
	if k8 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
A:
	if bi == 0 {
		goto B
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < k9 {
		goto B
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = la
	if la != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
B:
	if bh == 0 {
		goto C
	}
	lb = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < lb {
		goto C
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = lc
	if lc != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
C:
	if bg == 0 {
		goto D
	}
	ld = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ld {
		goto D
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = le
	if le != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
D:
	cQ = *(*int32)(unsafe.Add(a, uint32(aG)+88))
	if cQ == 0 {
		goto E
	}
	lf = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < lf {
		goto E
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = lg
	if lg != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
E:
	cR = *(*int32)(unsafe.Add(a, uint32(aG)+92))
	if cR == 0 {
		bG = aG
		bH = bf
		goto m
	}
	lh = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < lh {
		bG = aG
		bH = bf
		goto m
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = li
	if li != 0 {
		bG = aG
		bH = bf
		goto m
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
	bG = aG
	bH = bf
	goto m
ak:
	eu = (2 - l2) & 3
	if eu == 0 {
		c1 = l2
		goto bV
	}
	cZ = l2
	c0 = b + 88 + l2<<2
	ev = eu
bW:
	lz = *(*int32)(unsafe.Add(a, uint32(c0)))
	if lz == 0 {
		bF = cZ
		goto h
	}
	ew = cZ + 1
	ex = ev + -1
	if ex != 0 {
		cZ = ew
		c0 = c0 + 4
		ev = ex
		goto bW
	}
	c1 = ew
bV:
	if uint32(l2+1) < 3 {
		goto n
	}
	aR = c1
	aS = b + 88 + c1<<2
bX:
	lA = *(*int32)(unsafe.Add(a, uint32(aS)))
	if lA == 0 {
		bF = aR
		goto h
	}
	lB = *(*int32)(unsafe.Add(a, uint32(aS+4)))
	if lB != 0 {
		goto bY
	}
	bF = aR + 1
	goto h
bO:
	lx = m.G1
	ly = Fn2001(m, l3, ep, b+96, b+88, l2, bJ, lx+19861)
	a = m.M
	if ly < 0 {
		goto k
	}
	goto ak
ag:
	if l2 != 2 {
		goto bQ
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l1)))
	es = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < es {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = es + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	et = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < et {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = et + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cY
	goto n
ah:
	cW = *(*int32)(unsafe.Add(a, uint32(l1)))
	er = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < er {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = er + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cW
	ls = m.G1
	lt = Fn2001(m, l3, ep, b+96, b+88, l2, bJ, ls+19861)
	a = m.M
	if lt < 0 {
		goto k
	}
	if 1 < uint32(l2) {
		goto n
	}
	goto ak
bP:
	cV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < eq {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = eq + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cV
	goto ah
bY:
	lC = *(*int32)(unsafe.Add(a, uint32(aS+8)))
	if lC == 0 {
		goto bR
	}
	lD = *(*int32)(unsafe.Add(a, uint32(aS+12)))
	if lD == 0 {
		goto bS
	}
	ey = aR + 4
	if ey != 2 {
		aR = ey
		aS = aS + 16
		goto bX
	}
	goto n
bU:
	lH = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[94])))
	eA = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < eA {
		c5 = c4
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = eA + 1
	lI = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[94])))
	c5 = lJ
b3:
	eB = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	lK = m.G11
	if eB == lK {
		goto b4
	}
	lL = m.G13
	if eB != lL {
		goto b5
	}
b4:
	eC = 0
	eD = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eD {
		bO = eC
		c6 = eC
		j = aH
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = eD + 1
	eE = 0
	bO = eE
	c6 = eE
	j = aH
al:
	bP = b + 100
	bk = 0
	p = bk
	v = bL
	q = bk
	r = c5
	w = c3
	E = bk
	aI = bk
	z = bk
	s = c6
	t = p
	f = v
	u = q
	c = r
	g = w
	o = E
	l = aI
	e = z
	y = s
a:
	if bO != 0 {
		goto b6
	}
	lN = *(*int32)(unsafe.Add(a, uint32(j)+4))
	lO = m.G11
	eH = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if lN != lO {
		goto b7
	}
	if eH <= y {
		goto o
	}
	lP = *(*int32)(unsafe.Add(a, uint32(j)+12))
	c7 = *(*int32)(unsafe.Add(a, uint32(lP+y<<2)))
	eI = *(*int32)(unsafe.Add(a, uint32(c7)))
	if eI < 1073741824 {
		c9 = c7
		eK = eI
		goto am
	}
	da = c7
an:
	d = da
	C = y + 1
b8:
	if t == 0 {
		goto F
	}
	fr = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fr {
		goto F
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fs
	if fs != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
F:
	ft = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ft {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ft + 1
b9:
	if u == 0 {
		goto G
	}
	fu = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fu {
		goto G
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fv
	if fv != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
G:
	fw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mp = m.G27
	mq = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[95])))
	if fw != mp {
		goto ca
	}
	dg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dg&1 == 0 {
		goto cb
	}
	fx = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fx {
		h = aX
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = fx + 1
	h = aX
ao:
	fC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fC {
		goto ap
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fD
	if fD != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ap:
	fE = 478
	bS = 0
	aJ = Fn2018(m, d, bS, bS)
	a = m.M
	if aJ == bS {
		ba = bS
		bb = fE
		goto e
	}
	mA = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[96])))
	if aJ != fF {
		goto cc
	}
	fI = 0
cd:
	fJ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fJ {
		goto aq
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fK
	if fK != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aq:
	mB = m.G5
	mC = m.G14
	mD = m.G26
	fL = base.B2i32(f == mD) | (base.B2i32(f == mC) | base.B2i32(f == mB))
	if fI != 0 {
		goto ce
	}
	if fL == 0 {
		goto cf
	}
	mE = m.G26
	jW = base.B2i32(f == mE)
cg:
	if jW != 0 {
		goto ch
	}
	jX = m.G1
	pg = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[97])))
	dL = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[98])))
	ph = *(*int32)(unsafe.Add(a, uint32(dL)+12))
	bD = m.Env.X_PyDict_GetItem_KnownHash(m, pg, dL, ph)
	a = m.M
	if bD == 0 {
		goto ci
	}
	jY = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < jY {
		aC = bD
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = jY + 1
	aC = bD
ar:
	pl = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[99])))
	pm = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	j2 = *(*int32)(unsafe.Add(a, uint32(pm)+72))
	if j2 == 0 {
		goto cj
	}
	pn = m.T0[j2].(func(*base.Module, int32, int32) int32)(m, aC, j1)
	a = m.M
	aD = pn
ck:
	j3 = 483
	if aD != 0 {
		goto cl
	}
	ky = 0
	kz = j3
	kA = aC
cm:
	kB = ky
	kC = f
	kD = kz
	kE = g
	kF = kA
cn:
	kG = kB
	kH = kC
	kI = kD
	kJ = kE
	kK = kF
co:
	kL = 0
	K = d
	L = kL
	N = c
	O = kG
	P = kH
	Q = kL
	D = h
	R = kI
	S = o
	T = e
	U = kJ
	V = j
	W = l
	X = kK
b:
	kO = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < kO {
		goto as
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = kP
	if kP != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
as:
	d1 = K
	d2 = N
	d3 = O
	d4 = P
	d5 = Q
	d6 = R
	d7 = S
	d8 = T
	d9 = U
	ea = X
	eb = V
	ec = W
	ed = L
cp:
	if eb == 0 {
		cG = d1
		cH = d2
		cI = b
		aN = d3
		cJ = d4
		aO = d5
		cK = aT
		cL = d6
		cM = d7
		cN = d8
		cO = d9
		aP = ea
		cP = ec
		aQ = ed
		goto H
	}
	cr = d1
	cs = d2
	ct = b
	cu = d3
	cv = d4
	cw = d5
	cx = aT
	cy = d6
	cz = d7
	cA = d8
	cB = d9
	cC = ea
	cD = eb
	cE = ec
	cF = ed
cq:
	kQ = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < kQ {
		cG = cr
		cH = cs
		cI = ct
		aN = cu
		cJ = cv
		aO = cw
		cK = cx
		cL = cy
		cM = cz
		cN = cA
		cO = cB
		aP = cC
		cP = cE
		aQ = cF
		goto H
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = kR
	if kR != 0 {
		cG = cr
		cH = cs
		cI = ct
		aN = cu
		cJ = cv
		aO = cw
		cK = cx
		cL = cy
		cM = cz
		cN = cA
		cO = cB
		aP = cC
		cP = cE
		aQ = cF
		goto H
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
	cG = cr
	cH = cs
	cI = ct
	aN = cu
	cJ = cv
	aO = cw
	cK = cx
	cL = cy
	cM = cz
	cN = cA
	cO = cB
	aP = cC
	cP = cE
	aQ = cF
H:
	if aN == 0 {
		goto I
	}
	kS = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < kS {
		goto I
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = kT
	if kT != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
I:
	if aQ == 0 {
		goto J
	}
	kU = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < kU {
		goto J
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = kV
	if kV != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
J:
	if aP == 0 {
		goto K
	}
	kW = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < kW {
		goto K
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = kX
	if kX != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
K:
	if aO == 0 {
		goto L
	}
	kY = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < kY {
		goto L
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = kZ
	if kZ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
L:
	ee = cG
	ef = cH
	eg = cI
	eh = cJ
	ei = cK
	ej = cL
	ek = cM
	el = cP
	em = cN
	en = cO
	goto ai
p:
	kN = 0
	K = cg
	L = ch
	N = ci
	O = cj
	P = ck
	Q = kN
	D = cl
	R = cm
	S = o
	T = cn
	U = co
	V = cp
	W = cq
	X = kN
	goto b
c:
	cg = ai
	ch = 0
	ci = aj
	cj = ak
	ck = al
	cl = am
	cm = an
	cn = ao
	co = ap
	cp = aq
	cq = ar
	goto p
e:
	ai = d
	aj = c
	ak = ba
	al = f
	am = h
	an = bb
	ao = e
	ap = g
	aq = j
	ar = l
	goto c
at:
	kM = 476
	aE = 0
	if dV == aE {
		d1 = dS
		d2 = dT
		d3 = aE
		d4 = dU
		d5 = aE
		d6 = kM
		d7 = dX
		d8 = dY
		d9 = dW
		ea = aE
		eb = dZ
		ec = d0
		ed = aE
		goto cp
	}
	K = dS
	L = aE
	N = dT
	O = aE
	P = dU
	Q = aE
	D = dV
	R = kM
	S = dX
	T = dY
	U = dW
	V = dZ
	W = d0
	X = aE
	goto b
b5:
	bM = m.Env.PyObject_GetIter(m, aH)
	a = m.M
	if bM != 0 {
		goto cr
	}
	eG = 0
cs:
	bN = 0
	dS = bN
	dT = bN
	dU = bL
	dV = c5
	dW = c3
	dX = 0
	dY = bN
	dZ = eG
	d0 = bN
	goto at
cr:
	lM = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(lM)+112))
	if eF != 0 {
		bO = eF
		c6 = -1
		j = bM
		goto al
	}
	eG = bM
	goto cs
au:
	ba = 0
	bb = 483
	goto e
av:
	ai = d
	aj = c
	ak = cd
	al = f
	am = h
	an = kk
	ao = aM
	ap = g
	aq = j
	ar = l
	goto c
ct:
	ba = 0
	bb = 486
	goto e
o:
	eN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eN {
		goto aw
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eO
	if eO != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aw:
	eP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eP {
		goto ax
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eQ
	if eQ != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ax:
	lT = m.G26
	if f == lT {
		goto ay
	}
	lU = m.G14
	if f == lU {
		goto ay
	}
	lV = m.G5
	if f != lV {
		goto cu
	}
ay:
	lW = m.G26
	eS = base.B2i32(f == lW)
cv:
	if eS == 0 {
		goto q
	}
	lX = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[100])))
	lY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(lY)+72))
	if eU == 0 {
		goto cw
	}
	lZ = m.T0[eU].(func(*base.Module, int32, int32) int32)(m, i, eT)
	a = m.M
	as = lZ
cx:
	if as != 0 {
		goto cy
	}
	fq = 529
cz:
	ee = t
	ef = u
	eg = b
	eh = f
	ei = aT
	ej = fq
	ek = o
	el = l
	em = e
	en = g
	goto ai
b6:
	eL = m.T0[bO].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if eL != 0 {
		d = eL
		C = y
		goto b8
	}
	eM = m.Env.PyErr_Occurred(m)
	a = m.M
	if eM == 0 {
		goto o
	}
	lQ = m.G15
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	lS = Fn1937(m, eM, lR)
	a = m.M
	if lS != 0 {
		goto cA
	}
	dS = t
	dT = u
	dU = f
	dV = c
	dW = g
	dX = o
	dY = e
	dZ = j
	d0 = l
	goto at
am:
	*(*int32)(unsafe.Add(a, uint32(c9))) = eK + 1
	da = c9
	goto an
b7:
	if eH <= y {
		goto o
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(j+16+y<<2)))
	eJ = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < eJ {
		da = c8
		goto an
	}
	c9 = c8
	eK = eJ
	goto am
cA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
cu:
	eR = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= eR {
		eS = eR
		goto cv
	}
	fq = 528
	goto cz
f:
	fp = 0
	cr = t
	cs = u
	ct = b
	cu = fp
	cv = f
	cw = aV
	cx = aT
	cy = 529
	cz = o
	cA = e
	cB = g
	cC = aW
	cD = ae
	cE = l
	cF = fp
	goto cq
q:
	fl = m.G5
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < fm {
		fo = fl
		goto cB
	}
	fn = m.G5
	*(*int32)(unsafe.Add(a, uint32(fn))) = fm + 1
	fo = fn
cB:
	bc = t
	bd = u
	aG = b
	be = f
	bf = fo
	bg = o
	bh = l
	bi = e
	bj = g
	goto aj
cw:
	l4 = m.Env.PyObject_GetAttr(m, i, eT)
	a = m.M
	as = l4
	goto cx
cy:
	l5 = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[101])))
	l6 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(l6)+72))
	if eW == 0 {
		goto cC
	}
	l7 = m.T0[eW].(func(*base.Module, int32, int32) int32)(m, as, eV)
	a = m.M
	ae = l7
cD:
	if ae != 0 {
		goto cE
	}
	eX = 0
	ai = t
	aj = u
	ak = eX
	al = f
	am = as
	an = 529
	ao = e
	ap = g
	aq = eX
	ar = l
	goto c
cC:
	l8 = m.Env.PyObject_GetAttr(m, as, eV)
	a = m.M
	ae = l8
	goto cD
cE:
	eY = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eY {
		goto az
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eZ
	if eZ != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
az:
	l9 = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[102])))
	ma = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(ma)+72))
	if e1 == 0 {
		goto cF
	}
	mb = m.T0[e1].(func(*base.Module, int32, int32) int32)(m, i, e0)
	a = m.M
	Y = mb
cG:
	if Y != 0 {
		goto cH
	}
	e2 = 0
	aV = e2
	aW = e2
	goto f
cF:
	mc = m.Env.PyObject_GetAttr(m, i, e0)
	a = m.M
	Y = mc
	goto cG
cH:
	e3 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < e3 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = e3 + 1
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
	md = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Y
	db = 0
	Z = m.Env.PyObject_VectorcallMethod(m, me, b+96, int32(-2147483646), db)
	a = m.M
	e4 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < e4 {
		goto M
	}
	dc = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dc
	if dc != 0 {
		e6 = dc
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	e5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < e5 {
		goto M
	}
	e6 = e5
cJ:
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = e7
	if e7 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
M:
	if Z == 0 {
		aV = db
		aW = 0
		goto f
	}
	mf = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	mg = m.G13
	if mf != mg {
		goto cK
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if e8 <= 1073741823 {
		goto cL
	}
	I = Z
N:
	mi = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(mi)+64))
	if fc == 0 {
		goto cM
	}
	mj = m.G1
	mk = m.Env.Py_EnterRecursiveCall(m, mj+14230)
	a = m.M
	if mk != 0 {
		aV = db
		aW = I
		goto f
	}
	de = 0
	fd = m.T0[fc].(func(*base.Module, int32, int32, int32) int32)(m, ae, I, de)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fd != 0 {
		bR = fd
		goto aA
	}
	ml = m.Env.PyErr_Occurred(m)
	a = m.M
	if ml != 0 {
		aV = de
		aW = I
		goto f
	}
	mm = m.G1
	mn = m.G24
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	m.Env.PyErr_SetString(m, mo, mm+53532)
	a = m.M
	aV = de
	aW = I
	goto f
aB:
	if 1073741823 < dd {
		I = bQ
		goto N
	}
	fb = dd + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fb
	if fb != 0 {
		I = bQ
		goto N
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	I = bQ
	goto N
cK:
	fa = m.Env.PySequence_Tuple(m, Z)
	a = m.M
	if fa != 0 {
		goto cN
	}
	ai = t
	aj = u
	ak = 0
	al = f
	am = Z
	an = 529
	ao = e
	ap = g
	aq = ae
	ar = l
	goto c
cL:
	e9 = e8 + 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = e9
	dd = e9
	bQ = Z
	goto aB
cN:
	mh = *(*int32)(unsafe.Add(a, uint32(Z)))
	dd = mh
	bQ = fa
	goto aB
aA:
	ff = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ff {
		goto aC
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fg
	if fg != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aC:
	fh = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fh {
		goto aD
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fi
	if fi != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aD:
	fj = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < fj {
		goto q
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = fk
	if fk != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
	goto q
cM:
	df = 0
	fe = m.Env.PyObject_Call(m, ae, I, df)
	a = m.M
	if fe == df {
		aV = df
		aW = I
		goto f
	}
	bR = fe
	goto aA
i:
	if aY != 0 {
		h = aY
		goto ao
	}
	ai = d
	aj = c
	ak = 0
	al = f
	am = c
	an = 476
	ao = e
	ap = g
	aq = j
	ar = l
	goto c
cO:
	fA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if fy != 0 {
		goto cP
	}
	fB = fA
cQ:
	mz = m.Env.PyLong_FromLong(m, fB+1)
	a = m.M
	aY = mz
	goto i
ca:
	mw = m.G25
	if fw != mw {
		goto cR
	}
	pJ = *(*float64)(unsafe.Add(a, uint32(c)+8))
	mx = m.Env.PyFloat_FromDouble(m, base.F64_add(pJ, float64(1)))
	a = m.M
	aY = mx
	goto i
cb:
	fy = dg & 2
	fz = int32(uint32(dg) >> 3)
	if fz == 1 {
		goto cO
	}
	if fz != 2 {
		goto cS
	}
	pH = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	pI = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	lo = pH<<30 | pI
	if fy != 0 {
		goto cT
	}
	lp = lo
cU:
	mr = m.Env.PyLong_FromLongLong(m, lp+1)
	a = m.M
	aY = mr
	goto i
cS:
	ms = m.G27
	mt = *(*int32)(unsafe.Add(a, uint32(ms)+48))
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	mv = m.T0[mu].(func(*base.Module, int32, int32) int32)(m, c, aX)
	a = m.M
	aY = mv
	goto i
cT:
	lp = 0 - lo
	goto cU
cR:
	my = m.Env.PyNumber_Add(m, c, aX)
	a = m.M
	aY = my
	goto i
cP:
	fB = 0 - fA
	goto cQ
cc:
	fG = 0
	fH = m.Env.PyUnicode_Contains(m, fF, aJ)
	a = m.M
	if !(fG <= fH) {
		cg = d
		ch = fG
		ci = c
		cj = aJ
		ck = f
		cl = h
		cm = fE
		cn = e
		co = g
		cp = j
		cq = l
		goto p
	}
	fI = base.B2i32(fH != 1)
	goto cd
aE:
	pC = m.Env.PyList_Append(m, g, d)
	a = m.M
	if pC != -1 {
		p = d
		q = c
		r = h
		s = C
		t = p
		u = q
		c = r
		y = s
		goto a
	}
	goto ct
O:
	p = d
	v = dO
	q = c
	r = h
	w = dP
	E = dQ
	z = dR
	s = C
	t = p
	f = v
	u = q
	c = r
	g = w
	o = E
	e = z
	y = s
	goto a
ce:
	if fL == 0 {
		goto cV
	}
	mF = m.G26
	fQ = base.B2i32(f == mF)
cW:
	if fQ != 0 {
		goto cX
	}
	n = g
	k = f
P:
	gp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gp {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gp + 1
cY:
	gq = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = m5
	m6 = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	ag = m.Env.PyObject_VectorcallMethod(m, m6, b+96, int32(-2147483646), int32(0))
	a = m.M
	gr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gr {
		goto aF
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gs
	if gs != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aF:
	gt = 492
	au = 0
	if ag == au {
		cc = gt
		goto r
	}
	m7 = m.G26
	if ag == m7 {
		goto aG
	}
	m8 = m.G14
	if ag == m8 {
		goto aG
	}
	m9 = m.G5
	if ag != m9 {
		goto cZ
	}
aG:
	na = m.G26
	gw = base.B2i32(ag == na)
c0:
	gx = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gx {
		goto aH
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gy
	if gy != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aH:
	if gw == 0 {
		goto c1
	}
	nb = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[94])))
	if c == gz {
		goto aI
	}
	gA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nc = m.G27
	if gA != nc {
		goto c2
	}
	nd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	du = nd & 1
aJ:
	if du != 0 {
		goto aI
	}
	b2 = 500
	hG = m.Env.PyObject_Size(m, aH)
	a = m.M
	if hG == -1 {
		cc = b2
		goto r
	}
	B = m.Env.PyLong_FromSsize_t(m, hG+-1)
	a = m.M
	if B == 0 {
		cc = b2
		goto r
	}
	n0 = m.G5
	if B != n0 {
		goto c3
	}
	n1 = m.G5
	if c != n1 {
		goto aK
	}
	ah = 1
d:
	il = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < il {
		goto aL
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = im
	if im != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aL:
	if ah == 0 {
		goto c4
	}
	ov = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[106])))
	ow = *(*int32)(unsafe.Add(a, uint32(i)+4))
	io = *(*int32)(unsafe.Add(a, uint32(ow)+72))
	if io == 0 {
		goto c5
	}
	ox = m.T0[io].(func(*base.Module, int32, int32) int32)(m, i, in)
	a = m.M
	ac = ox
c6:
	ip = 504
	if ac == 0 {
		cc = ip
		goto r
	}
	iq = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < iq {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = iq + 1
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	oz = m.G1
	oA = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ac
	ir = 0
	b5 = m.Env.PyObject_VectorcallMethod(m, oA, b+96, int32(-2147483646), ir)
	a = m.M
	is = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < is {
		goto Q
	}
	dD = is + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dD
	if dD != 0 {
		iu = dD
		goto c8
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	it = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < it {
		goto Q
	}
	iu = it
c8:
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = iv
	if iv != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
Q:
	if b5 == 0 {
		b8 = ir
		b9 = ip
		goto s
	}
	iw = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < iw {
		goto aM
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = ix
	if ix != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
aM:
	oB = m.G5
	iy = *(*int32)(unsafe.Add(a, uint32(oB)))
	if 1073741823 < iy {
		goto c9
	}
	oC = m.G5
	*(*int32)(unsafe.Add(a, uint32(oC))) = iy + 1
c9:
	iz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < iz {
		goto aN
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = iA
	if iA != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aN:
	iB = *(*int32)(unsafe.Add(a, uint32(j)))
	oD = m.G5
	if 1073741823 < iB {
		dE = oD
		goto aO
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = iC
	oE = m.G5
	if iC != 0 {
		dE = oE
		goto aO
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	oF = m.G5
	dE = oF
aO:
	bc = d
	bd = c
	aG = b
	be = k
	bf = dE
	bg = o
	bh = l
	bi = e
	bj = n
	goto aj
cf:
	fM = 0
	fN = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if fM <= fN {
		jW = fN
		goto cg
	}
	ba = fM
	bb = 479
	goto e
cV:
	fO = 0
	fP = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if fO <= fP {
		fQ = fP
		goto cW
	}
	ba = fO
	bb = 488
	goto e
j:
	kG = 0
	kH = bz
	kI = bA
	kJ = bB
	kK = bC
	goto co
aP:
	jV = 0
	K = d
	L = jQ
	N = c
	O = jV
	P = jR
	Q = jV
	D = h
	R = jS
	S = o
	T = e
	U = jT
	V = j
	W = l
	X = jU
	goto b
aQ:
	jQ = J
	jR = f
	jS = aZ
	jT = g
	jU = bl
	goto aP
R:
	K = d
	L = J
	N = c
	O = 0
	P = f
	Q = af
	D = h
	R = aZ
	S = o
	T = e
	U = g
	V = j
	W = l
	X = bl
	goto b
cX:
	mG = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[100])))
	mH = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(mH)+72))
	if fS == 0 {
		goto da
	}
	mI = m.T0[fS].(func(*base.Module, int32, int32) int32)(m, i, fR)
	a = m.M
	at = mI
db:
	aZ = 489
	bl = 0
	if at != 0 {
		goto dc
	}
	bz = f
	bA = aZ
	bB = g
	bC = bl
	goto j
da:
	mJ = m.Env.PyObject_GetAttr(m, i, fR)
	a = m.M
	at = mJ
	goto db
dc:
	mK = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[101])))
	mL = *(*int32)(unsafe.Add(a, uint32(at)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(mL)+72))
	if fU == 0 {
		goto dd
	}
	mM = m.T0[fU].(func(*base.Module, int32, int32) int32)(m, at, fT)
	a = m.M
	J = mM
de:
	if J == 0 {
		ky = at
		kz = aZ
		kA = bl
		goto cm
	}
	fV = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fV {
		goto aR
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fW
	if fW != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aR:
	mO = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[102])))
	mP = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(mP)+72))
	if fY == 0 {
		goto df
	}
	mQ = m.T0[fY].(func(*base.Module, int32, int32) int32)(m, i, fX)
	a = m.M
	aa = mQ
dg:
	if aa == 0 {
		goto aQ
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fZ {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = fZ + 1
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
	mS = m.G1
	mT = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aa
	ab = m.Env.PyObject_VectorcallMethod(m, mT, b+96, int32(-2147483646), int32(0))
	a = m.M
	f0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < f0 {
		goto S
	}
	dh = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dh
	if dh != 0 {
		f2 = dh
		goto di
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	f1 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < f1 {
		goto S
	}
	f2 = f1
di:
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = f3
	if f3 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
S:
	if ab == 0 {
		goto aQ
	}
	mU = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	mV = m.G13
	if mU != mV {
		goto dj
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if f4 <= 1073741823 {
		goto dk
	}
	af = ab
T:
	mX = *(*int32)(unsafe.Add(a, uint32(J)+4))
	f8 = *(*int32)(unsafe.Add(a, uint32(mX)+64))
	if f8 == 0 {
		goto dl
	}
	mY = m.G1
	mZ = m.Env.Py_EnterRecursiveCall(m, mY+14230)
	a = m.M
	if mZ != 0 {
		goto R
	}
	f9 = m.T0[f8].(func(*base.Module, int32, int32, int32) int32)(m, J, af, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if f9 != 0 {
		bU = f9
		goto aS
	}
	m0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if m0 != 0 {
		goto R
	}
	m1 = m.G1
	m2 = m.G24
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	m.Env.PyErr_SetString(m, m3, m1+53532)
	a = m.M
	goto R
dd:
	mN = m.Env.PyObject_GetAttr(m, at, fT)
	a = m.M
	J = mN
	goto de
df:
	mR = m.Env.PyObject_GetAttr(m, i, fX)
	a = m.M
	aa = mR
	goto dg
aT:
	if 1073741823 < di {
		af = bT
		goto T
	}
	f7 = di + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = f7
	if f7 != 0 {
		af = bT
		goto T
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	af = bT
	goto T
dj:
	f6 = m.Env.PySequence_Tuple(m, ab)
	a = m.M
	if f6 != 0 {
		goto dm
	}
	K = d
	L = J
	N = c
	O = ab
	P = f
	Q = 0
	D = h
	R = aZ
	S = o
	T = e
	U = g
	V = j
	W = l
	X = bl
	goto b
dk:
	f5 = f4 + 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = f5
	bT = ab
	di = f5
	goto aT
dm:
	mW = *(*int32)(unsafe.Add(a, uint32(ab)))
	bT = f6
	di = mW
	goto aT
aS:
	gc = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gc {
		goto aU
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gd
	if gd != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aU:
	ge = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ge {
		goto aV
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gf
	if gf != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aV:
	gg = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < gg {
		goto aW
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = gh
	if gh != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
aW:
	m4 = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[93])))
	gi = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gi {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = gi + 1
dn:
	gj = 0
	bV = m.Env.PyList_New(m, gj)
	a = m.M
	if bV != 0 {
		goto do
	}
	cg = d
	ch = gj
	ci = c
	cj = a0
	ck = f
	cl = h
	cm = 490
	cn = e
	co = g
	cp = j
	cq = l
	goto p
dl:
	ga = 0
	gb = m.Env.PyObject_Call(m, J, af, ga)
	a = m.M
	if gb != 0 {
		bU = gb
		goto aS
	}
	K = d
	L = J
	N = c
	O = ga
	P = f
	Q = af
	D = h
	R = aZ
	S = o
	T = e
	U = g
	V = j
	W = l
	X = 0
	goto b
do:
	gk = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gk {
		goto aX
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gl
	if gl != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aX:
	gm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gm {
		n = bV
		k = a0
		goto P
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gn
	if gn != 0 {
		n = bV
		k = a0
		goto P
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = bV
	k = a0
	goto P
r:
	bz = k
	bA = cc
	bB = n
	bC = au
	goto j
aY:
	jP = 0
	K = d
	L = jP
	N = c
	O = jL
	P = k
	Q = jM
	D = h
	R = jN
	S = o
	T = e
	U = n
	V = j
	W = jO
	X = jP
	goto b
aZ:
	jL = jI
	jM = jJ
	jN = jK
	jO = l
	goto aY
cZ:
	gu = 0
	gv = m.Env.PyObject_IsTrue(m, ag)
	a = m.M
	if gv < gu {
		jI = gu
		jJ = ag
		jK = gt
		goto aZ
	}
	gw = gv
	goto c0
a0:
	bz = k
	bA = 495
	bB = n
	bC = au
	goto j
t:
	ai = d
	aj = c
	ak = a4
	al = k
	am = h
	an = dI
	ao = e
	ap = n
	aq = j
	ar = x
	goto c
a1:
	ai = aF
	aj = c
	ak = a4
	al = k
	am = h
	an = 498
	ao = e
	ap = n
	aq = j
	ar = x
	goto c
a2:
	pb = *(*int32)(unsafe.Add(a, uint32(jm)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = pb
	pc = m.G1
	pd = m.G16
	pe = *(*int32)(unsafe.Add(a, uint32(pd)))
	pf = m.Env.PyErr_Format(m, pe, pc+72199, b+16)
	a = m.M
	ai = d
	aj = c
	ak = a4
	al = k
	am = h
	an = dI
	ao = e
	ap = n
	aq = j
	ar = x
	goto c
a3:
	p = jE
	v = k
	q = c
	r = h
	w = n
	E = jF
	aI = jG
	z = jH
	s = C
	t = p
	f = v
	u = q
	c = r
	g = w
	o = E
	l = aI
	e = z
	y = s
	goto a
a4:
	if je != 0 {
		goto dp
	}
	aF = d
U:
	o5 = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[100])))
	o6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	jw = *(*int32)(unsafe.Add(a, uint32(o6)+72))
	if jw == 0 {
		goto dq
	}
	o7 = m.T0[jw].(func(*base.Module, int32, int32) int32)(m, i, jv)
	a = m.M
	ad = o7
dr:
	if ad == 0 {
		goto a1
	}
	jx = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < jx {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = jx + 1
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aF
	o9 = m.G1
	pa = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ad
	cb = m.Env.PyObject_VectorcallMethod(m, pa, b+96, int32(-2147483646), int32(0))
	a = m.M
	jy = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < jy {
		goto V
	}
	dK = jy + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dK
	if dK != 0 {
		jA = dK
		goto dt
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	jz = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < jz {
		goto V
	}
	jA = jz
dt:
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = jB
	if jB != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
V:
	if cb == 0 {
		goto a1
	}
	jC = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < jC {
		p = aF
		v = k
		q = c
		r = h
		w = n
		aI = x
		s = C
		t = p
		f = v
		u = q
		c = r
		g = w
		l = aI
		y = s
		goto a
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = jD
	if jD != 0 {
		p = aF
		v = k
		q = c
		r = h
		w = n
		aI = x
		s = C
		t = p
		f = v
		u = q
		c = r
		g = w
		l = aI
		y = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
	jE = aF
	jF = o
	jG = x
	jH = e
	goto a3
s:
	ai = d
	aj = c
	ak = b8
	al = k
	am = h
	an = b9
	ao = e
	ap = n
	aq = j
	ar = l
	goto c
a5:
	bz = k
	bA = 508
	bB = n
	bC = au
	goto j
a6:
	ai = d
	aj = c
	ak = b6
	al = k
	am = h
	an = i0
	ao = aL
	ap = n
	aq = j
	ar = l
	goto c
a7:
	jE = d
	jF = jc
	jG = l
	jH = jd
	goto a3
g:
	ah = 0
	goto d
du:
	ot = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ou = *(*int32)(unsafe.Add(a, uint32(B)+12))
	ah = base.B2i32(ot-ou == 0)
	goto d
u:
	ik = 0
	if bu < ik {
		jI = ik
		jJ = B
		jK = b2
		goto aZ
	}
	ah = bu
	goto d
aK:
	or = m.Env.PyObject_RichCompare(m, c, B, int32(2))
	a = m.M
	os = Fn2026(m, or)
	a = m.M
	bu = os
	goto u
c3:
	if c == B {
		ah = 1
		goto d
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oh = m.G25
	if h4 != oh {
		goto dv
	}
	bI = *(*float64)(unsafe.Add(a, uint32(c)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if 15 < uint32(dy) {
		goto dw
	}
	h5 = 1
	oi = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if base.F64_eq(bI, base.F64_convert_i32_s(oi*(h5-dy&3))) != 0 {
		ah = h5
		goto d
	}
	goto g
aI:
	hH = m.G1
	n2 = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[97])))
	dv = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[109])))
	n3 = *(*int32)(unsafe.Add(a, uint32(dv)+12))
	br = m.Env.X_PyDict_GetItem_KnownHash(m, n2, dv, n3)
	a = m.M
	if br == 0 {
		goto dx
	}
	hI = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < hI {
		ax = br
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = hI + 1
	ax = br
a8:
	n7 = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[110])))
	n8 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	hM = *(*int32)(unsafe.Add(a, uint32(n8)+72))
	if hM == 0 {
		goto dy
	}
	n9 = m.T0[hM].(func(*base.Module, int32, int32) int32)(m, ax, hL)
	a = m.M
	ay = n9
dz:
	hN = 495
	if ay != 0 {
		goto dA
	}
	jQ = ax
	jR = k
	jS = hN
	jT = n
	jU = au
	goto aP
c1:
	gD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gD {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gD + 1
dB:
	gE = m.G1
	ng = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ng
	nh = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	A = m.Env.PyObject_VectorcallMethod(m, nh, b+96, int32(-2147483646), int32(0))
	a = m.M
	gF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gF {
		goto a9
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gG
	if gG != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a9:
	if A != 0 {
		goto dC
	}
	bz = k
	bA = 514
	bB = n
	bC = au
	goto j
c2:
	ne = m.G25
	if gA == ne {
		pK = *(*float64)(unsafe.Add(a, uint32(c)+8))
		du = base.F64_eq(pK, float64(0))
		goto aJ
	}
	gB = 0
	nf = m.Env.PyObject_RichCompare(m, c, gz, int32(2))
	a = m.M
	gC = Fn2026(m, nf)
	a = m.M
	if gB <= gC {
		du = gC
		goto aJ
	}
	b8 = gB
	b9 = 493
	goto s
dC:
	if o == 0 {
		goto W
	}
	gH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gH {
		goto W
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gI
	if gI != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
W:
	ni = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[94])))
	if A == gJ {
		goto ba
	}
	gK = *(*int32)(unsafe.Add(a, uint32(A)+4))
	nj = m.G27
	if gK != nj {
		goto dD
	}
	nk = *(*int32)(unsafe.Add(a, uint32(A)+8))
	dj = nk & 1
bb:
	if dj != 0 {
		goto ba
	}
	nn = m.G1
	no = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[113])))
	if no == 0 {
		goto bc
	}
	gN = 0
	gO = 524
	np = m.G1
	nq = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[94])))
	gP = Fn2045(m, A, nq)
	a = m.M
	if gN <= gP {
		goto dE
	}
	b0 = gN
	b1 = gO
X:
	hC = b0
	hD = b1
	hE = e
dF:
	hF = 0
	do = hF
	dp = hC
	dq = k
	dr = hD
	ds = hE
	dt = hF
bd:
	K = d
	L = do
	N = c
	O = dp
	P = dq
	Q = 0
	D = h
	R = dr
	S = A
	T = ds
	U = n
	V = j
	W = l
	X = dt
	goto b
be:
	do = 0
	dp = hz
	dq = hA
	dr = hB
	ds = e
	dt = au
	goto bd
v:
	hz = 0
	hA = bY
	hB = bZ
	goto be
bf:
	bY = k
	bZ = 520
	goto v
bg:
	hC = bW
	hD = hd
	hE = aK
	goto dF
bc:
	hq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(hq)+56))
	if dn == 0 {
		goto bh
	}
	nS = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	if nS == 0 {
		goto bh
	}
	hr = m.G5
	bo = m.Env.PySlice_New(m, hr, A, hr)
	a = m.M
	if bo == 0 {
		goto bi
	}
	nT = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	bp = m.T0[nT].(func(*base.Module, int32, int32) int32)(m, d, bo)
	a = m.M
	hs = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < hs {
		goto bj
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = ht
	if ht != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
bj:
	if bp == 0 {
		goto bi
	}
	hu = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hu {
		goto bk
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hv
	if hv != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bk:
	bq = m.Env.PyList_New(m, int32(1))
	a = m.M
	if bq != 0 {
		goto dG
	}
	bY = bp
	bZ = 526
	goto v
dE:
	if gP != 0 {
		goto bc
	}
	nO = m.G1
	nP = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[114])))
	hp = 0
	nQ = m.G12
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	Fn1948(m, nR, nP, hp)
	a = m.M
	b0 = hp
	b1 = gO
	goto X
ba:
	gQ = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[97])))
	dk = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[98])))
	ns = *(*int32)(unsafe.Add(a, uint32(dk)+12))
	bm = m.Env.X_PyDict_GetItem_KnownHash(m, nr, dk, ns)
	a = m.M
	if bm == 0 {
		goto dH
	}
	gR = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gR {
		av = bm
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = gR + 1
	av = bm
bl:
	nw = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[115])))
	nx = *(*int32)(unsafe.Add(a, uint32(av)+4))
	gV = *(*int32)(unsafe.Add(a, uint32(nx)+72))
	if gV == 0 {
		goto dI
	}
	ny = m.T0[gV].(func(*base.Module, int32, int32) int32)(m, av, gU)
	a = m.M
	aw = ny
dJ:
	gW = 520
	if aw != 0 {
		goto dK
	}
	hz = av
	hA = k
	hB = gW
	goto be
dD:
	nl = m.G25
	if gK == nl {
		pL = *(*float64)(unsafe.Add(a, uint32(A)+8))
		dj = base.F64_eq(pL, float64(0))
		goto bb
	}
	gL = 0
	nm = m.Env.PyObject_RichCompare(m, A, gJ, int32(2))
	a = m.M
	gM = Fn2026(m, nm)
	a = m.M
	if gL <= gM {
		dj = gM
		goto bb
	}
	b0 = gL
	b1 = 519
	goto X
dH:
	gS = m.Env.PyErr_Occurred(m)
	a = m.M
	if gS == 0 {
		goto dL
	}
	nt = m.G20
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	nv = m.Env.PyErr_GivenExceptionMatches(m, gS, nu)
	a = m.M
	if nv == 0 {
		goto bf
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dL:
	gT = Fn1917(m, dk)
	a = m.M
	if gT == 0 {
		goto bf
	}
	av = gT
	goto bl
dI:
	nz = m.Env.PyObject_GetAttr(m, av, gU)
	a = m.M
	aw = nz
	goto dJ
dK:
	gX = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gX {
		goto bm
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = gY
	if gY != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bm:
	nA = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	nB = m.G32
	if nA == nB {
		goto dM
	}
	bn = aw
	a1 = 0
	g3 = -2147483647
	g4 = bP
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a1
	nC = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = nD
	aK = Fn1906(m, bn, g4, g3)
	a = m.M
	if a1 == 0 {
		goto Y
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < g5 {
		goto Y
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = g6
	if g6 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
Y:
	g7 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < g7 {
		goto bn
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = g8
	if g8 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bn:
	bW = 0
	if aK == bW {
		b0 = bW
		b1 = gW
		goto X
	}
	if e == 0 {
		goto Z
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < g9 {
		goto Z
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ha
	if ha != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Z:
	nE = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[102])))
	nF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hc = *(*int32)(unsafe.Add(a, uint32(nF)+72))
	if hc == 0 {
		goto dO
	}
	nG = m.T0[hc].(func(*base.Module, int32, int32) int32)(m, i, hb)
	a = m.M
	F = nG
dP:
	hd = 521
	if F == 0 {
		goto bg
	}
	he = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < he {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = he + 1
dQ:
	nI = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[100])))
	nJ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hg = *(*int32)(unsafe.Add(a, uint32(nJ)+72))
	if hg == 0 {
		goto dR
	}
	nK = m.T0[hg].(func(*base.Module, int32, int32) int32)(m, i, hf)
	a = m.M
	a2 = nK
dS:
	if a2 != 0 {
		goto dT
	}
	do = F
	dp = bW
	dq = k
	dr = hd
	ds = aK
	dt = F
	goto bd
dM:
	dl = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	gZ = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < gZ {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = gZ + 1
dU:
	g0 = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < g0 {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = g0 + 1
dV:
	g1 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < g1 {
		goto bo
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = g2
	if g2 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bo:
	bn = dl
	a1 = dm
	g3 = 2
	g4 = b + 96
	goto dN
dO:
	nH = m.Env.PyObject_GetAttr(m, i, hb)
	a = m.M
	F = nH
	goto dP
dR:
	nL = m.Env.PyObject_GetAttr(m, i, hf)
	a = m.M
	a2 = nL
	goto dS
dT:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a2
	nM = m.G1
	nN = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	bX = m.Env.PyObject_VectorcallMethod(m, nN, b+96, int32(-2147483645), int32(0))
	a = m.M
	hh = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hh {
		goto bp
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hi
	if hi != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bp:
	hj = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < hj {
		goto bq
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = hk
	if hk != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bq:
	hl = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hl {
		goto br
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hm
	if hm != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
br:
	if bX == 0 {
		goto bg
	}
	hn = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < hn {
		p = d
		v = k
		q = c
		r = h
		w = n
		E = A
		z = aK
		s = C
		t = p
		f = v
		u = q
		c = r
		g = w
		o = E
		e = z
		y = s
		goto a
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = ho
	if ho != 0 {
		p = d
		v = k
		q = c
		r = h
		w = n
		E = A
		z = aK
		s = C
		t = p
		f = v
		u = q
		c = r
		g = w
		o = E
		e = z
		y = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
	jc = A
	jd = aK
	goto a7
bi:
	bY = k
	bZ = 525
	goto v
bh:
	nV = *(*int32)(unsafe.Add(a, uint32(hq)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = nV
	nW = m.G1
	nX = m.G16
	nY = *(*int32)(unsafe.Add(a, uint32(nX)))
	nZ = m.Env.PyErr_Format(m, nY, nW+72199, b)
	a = m.M
	bY = k
	bZ = 525
	goto v
dG:
	hw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hw {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = hw + 1
dW:
	nU = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	*(*int32)(unsafe.Add(a, uint32(nU))) = d
	hx = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hx {
		p = d
		v = bp
		q = c
		r = h
		w = bq
		E = A
		s = C
		t = p
		f = v
		u = q
		c = r
		g = w
		o = E
		y = s
		goto a
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = hy
	if hy != 0 {
		p = d
		v = bp
		q = c
		r = h
		w = bq
		E = A
		s = C
		t = p
		f = v
		u = q
		c = r
		g = w
		o = E
		y = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	dO = bp
	dP = bq
	dQ = A
	dR = e
	goto O
dx:
	hJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if hJ == 0 {
		goto dX
	}
	n4 = m.G20
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	n6 = m.Env.PyErr_GivenExceptionMatches(m, hJ, n5)
	a = m.M
	if n6 == 0 {
		goto a0
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dX:
	hK = Fn1917(m, dv)
	a = m.M
	if hK == 0 {
		goto a0
	}
	ax = hK
	goto a8
dy:
	oa = m.Env.PyObject_GetAttr(m, ax, hL)
	a = m.M
	ay = oa
	goto dz
dA:
	hO = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hO {
		goto bs
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hP
	if hP != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bs:
	ob = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	oc = m.G32
	if ob == oc {
		goto dY
	}
	a3 = 0
	bs = ay
	hU = -2147483647
	hV = bP
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a3
	x = Fn1906(m, bs, hV, hU)
	a = m.M
	if a3 == 0 {
		goto aa
	}
	hW = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < hW {
		goto aa
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = hX
	if hX != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aa:
	hY = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < hY {
		goto bt
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = hZ
	if hZ != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
bt:
	a4 = 0
	if x == a4 {
		b8 = a4
		b9 = hN
		goto s
	}
	if l == 0 {
		goto ab
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < h0 {
		goto ab
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = h1
	if h1 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ab:
	od = m.G26
	if x == od {
		goto bu
	}
	oe = m.G14
	if x == oe {
		goto bu
	}
	of = m.G5
	if x != of {
		goto d0
	}
bu:
	og = m.G26
	je = base.B2i32(x == og)
	goto a4
dY:
	dw = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	hQ = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < hQ {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = hQ + 1
d1:
	hR = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < hR {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = hR + 1
d2:
	hS = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < hS {
		goto bv
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = hT
	if hT != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bv:
	a3 = dx
	bs = dw
	hU = 2
	hV = b + 96
	goto dZ
d0:
	h2 = 0
	h3 = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if h2 <= h3 {
		je = h3
		goto a4
	}
	cg = d
	ch = h2
	ci = c
	cj = 0
	ck = k
	cl = h
	cm = 496
	cn = e
	co = n
	cp = j
	cq = x
	goto p
dv:
	oo = m.G27
	if h4 != oo {
		goto aK
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if b4 != dz {
		goto d3
	}
	bt = int32(uint32(b4) >> 3)
d4:
	if bt == 0 {
		ah = 1
		goto d
	}
	if bt == 1 {
		goto du
	}
	ig = bt << 2
	ih = 8
	dA = c + ig + ih
	dB = bt
	dC = B + ig + ih
d5:
	op = *(*int32)(unsafe.Add(a, uint32(dA)))
	oq = *(*int32)(unsafe.Add(a, uint32(dC)))
	ii = op - oq
	if uint32(dB) < 2 {
		goto d6
	}
	ij = -4
	if ii == 0 {
		dA = dA + ij
		dB = dB + -1
		dC = dC + ij
		goto d5
	}
d6:
	ah = base.B2i32(ii == 0)
	goto d
dw:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(bI)<<1) {
		goto g
	}
	h6 = dy & 3
	if base.F64_ge(bI, float64(0)) == 0 {
		goto d7
	}
	if 1 < uint32(h6) {
		goto g
	}
	if base.F64_lt(bI, float64(1.073741824e+09)) != 0 {
		goto g
	}
d8:
	az = m.Env.PyObject_RichCompare(m, c, B, int32(2))
	a = m.M
	if az != 0 {
		goto d9
	}
	h7 = 0
	K = d
	L = h7
	N = c
	O = h7
	P = k
	Q = B
	D = h
	R = b2
	S = o
	T = e
	U = n
	V = j
	W = l
	X = au
	goto b
d7:
	if h6 == 0 {
		goto g
	}
	if base.F64_gt(bI, float64(-1.073741824e+09)) != 0 {
		goto g
	}
	goto d8
d9:
	oj = m.G26
	if az == oj {
		goto bw
	}
	ok = m.G14
	if az == ok {
		goto bw
	}
	ol = m.G5
	if az != ol {
		goto ea
	}
bw:
	om = m.G26
	b3 = base.B2i32(az == om)
eb:
	h8 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < h8 {
		bu = b3
		goto u
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = h9
	if h9 != 0 {
		bu = b3
		goto u
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	bu = b3
	goto u
ea:
	on = m.Env.PyObject_IsTrue(m, az)
	a = m.M
	b3 = on
	goto eb
d3:
	ia = 3
	ib = b4 & ia
	if ib != dz&ia {
		ah = 0
		goto d
	}
	ic = 0
	id = 3
	ie = int32(uint32(b4) >> (uint(id) % 32))
	if base.B2i32(ie-int32(uint32(dz)>>(uint(id)%32)) != ic)&base.B2i32(ib != 1) != 0 {
		ah = ic
		goto d
	}
	bt = ie
	goto d4
c4:
	iD = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[97])))
	dF = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[98])))
	oH = *(*int32)(unsafe.Add(a, uint32(dF)+12))
	bv = m.Env.X_PyDict_GetItem_KnownHash(m, oG, dF, oH)
	a = m.M
	if bv == 0 {
		goto ec
	}
	iE = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < iE {
		aA = bv
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = iE + 1
	aA = bv
bx:
	oL = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[118])))
	oM = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	iI = *(*int32)(unsafe.Add(a, uint32(oM)+72))
	if iI == 0 {
		goto ed
	}
	oN = m.T0[iI].(func(*base.Module, int32, int32) int32)(m, aA, iH)
	a = m.M
	aB = oN
ee:
	iJ = 508
	if aB != 0 {
		goto ef
	}
	kB = aA
	kC = k
	kD = iJ
	kE = n
	kF = au
	goto cn
c5:
	oy = m.Env.PyObject_GetAttr(m, i, in)
	a = m.M
	ac = oy
	goto c6
ec:
	iF = m.Env.PyErr_Occurred(m)
	a = m.M
	if iF == 0 {
		goto eg
	}
	oI = m.G20
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)))
	oK = m.Env.PyErr_GivenExceptionMatches(m, iF, oJ)
	a = m.M
	if oK == 0 {
		goto a5
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eg:
	iG = Fn1917(m, dF)
	a = m.M
	if iG == 0 {
		goto a5
	}
	aA = iG
	goto bx
ed:
	oO = m.Env.PyObject_GetAttr(m, aA, iH)
	a = m.M
	aB = oO
	goto ee
ef:
	iK = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < iK {
		goto by
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = iL
	if iL != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
by:
	oP = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	oQ = m.G32
	if oP == oQ {
		goto eh
	}
	bw = aB
	a5 = 0
	iQ = -2147483647
	iR = bP
ei:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a5
	aL = Fn1906(m, bw, iR, iQ)
	a = m.M
	if a5 == 0 {
		goto ac
	}
	iS = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < iS {
		goto ac
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = iT
	if iT != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
ac:
	iU = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < iU {
		goto bz
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = iV
	if iV != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
bz:
	b6 = 0
	if aL == b6 {
		b8 = b6
		b9 = iJ
		goto s
	}
	if e == 0 {
		goto ad
	}
	iW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < iW {
		goto ad
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = iX
	if iX != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ad:
	oR = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[102])))
	oS = *(*int32)(unsafe.Add(a, uint32(i)+4))
	iZ = *(*int32)(unsafe.Add(a, uint32(oS)+72))
	if iZ == 0 {
		goto ej
	}
	oT = m.T0[iZ].(func(*base.Module, int32, int32) int32)(m, i, iY)
	a = m.M
	G = oT
ek:
	i0 = 509
	if G == 0 {
		goto a6
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < i1 {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = i1 + 1
el:
	oV = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[100])))
	oW = *(*int32)(unsafe.Add(a, uint32(i)+4))
	i3 = *(*int32)(unsafe.Add(a, uint32(oW)+72))
	if i3 == 0 {
		goto em
	}
	oX = m.T0[i3].(func(*base.Module, int32, int32) int32)(m, i, i2)
	a = m.M
	a6 = oX
en:
	if a6 != 0 {
		goto eo
	}
	K = d
	L = G
	N = c
	O = b6
	P = k
	Q = 0
	D = h
	R = i0
	S = o
	T = aL
	U = n
	V = j
	W = l
	X = G
	goto b
eh:
	dG = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	dH = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	iM = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < iM {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = iM + 1
ep:
	iN = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < iN {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(dG))) = iN + 1
eq:
	iO = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < iO {
		goto bA
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = iP
	if iP != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bA:
	bw = dG
	a5 = dH
	iQ = 2
	iR = b + 96
	goto ei
ej:
	oU = m.Env.PyObject_GetAttr(m, i, iY)
	a = m.M
	G = oU
	goto ek
em:
	oY = m.Env.PyObject_GetAttr(m, i, i2)
	a = m.M
	a6 = oY
	goto en
eo:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a6
	oZ = m.G1
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	b7 = m.Env.PyObject_VectorcallMethod(m, o0, b+96, int32(-2147483645), int32(0))
	a = m.M
	i4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < i4 {
		goto bB
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = i5
	if i5 != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bB:
	i6 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < i6 {
		goto bC
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = i7
	if i7 != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bC:
	i8 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < i8 {
		goto bD
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = i9
	if i9 != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bD:
	if b7 == 0 {
		goto a6
	}
	ja = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < ja {
		p = d
		v = k
		q = c
		r = h
		w = n
		z = aL
		s = C
		t = p
		f = v
		u = q
		c = r
		g = w
		e = z
		y = s
		goto a
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = jb
	if jb != 0 {
		p = d
		v = k
		q = c
		r = h
		w = n
		z = aL
		s = C
		t = p
		f = v
		u = q
		c = r
		g = w
		e = z
		y = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
	jc = o
	jd = aL
	goto a7
dp:
	jf = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jf {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = jf + 1
er:
	jg = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = o1
	o2 = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = x
	a7 = m.Env.PyObject_VectorcallMethod(m, o2, b+96, int32(-2147483646), int32(0))
	a = m.M
	jh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jh {
		goto bE
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ji
	if ji != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bE:
	dI = 497
	if a7 == 0 {
		goto t
	}
	jj = m.Env.PyObject_Size(m, a7)
	a = m.M
	if jj == -1 {
		jL = a4
		jM = a7
		jN = dI
		jO = x
		goto aY
	}
	jk = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < jk {
		goto bF
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = jl
	if jl != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bF:
	jm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(jm)+56))
	if dJ == 0 {
		goto a2
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	if o3 == 0 {
		goto a2
	}
	jn = 0
	bx = m.Env.PyLong_FromSsize_t(m, jn-jj)
	a = m.M
	if bx == jn {
		goto t
	}
	jo = m.G5
	by = m.Env.PySlice_New(m, jo, bx, jo)
	a = m.M
	jp = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < jp {
		goto bG
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = jq
	if jq != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
bG:
	if by == 0 {
		goto t
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	ca = m.T0[o4].(func(*base.Module, int32, int32) int32)(m, d, by)
	a = m.M
	jr = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < jr {
		goto bH
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = js
	if js != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
bH:
	if ca == 0 {
		goto t
	}
	jt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jt {
		aF = ca
		goto U
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ju
	if ju != 0 {
		aF = ca
		goto U
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aF = ca
	goto U
dq:
	o8 = m.Env.PyObject_GetAttr(m, i, jv)
	a = m.M
	ad = o8
	goto dr
ch:
	kw = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cf = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if kw <= cf {
		goto aE
	}
	if cf <= kw>>1 {
		goto aE
	}
	kx = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < kx {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = kx + 1
es:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = cf + 1
	pB = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(pB+cf<<2))) = d
	dO = f
	dP = g
	dQ = o
	dR = e
	goto O
ci:
	jZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if jZ == 0 {
		goto et
	}
	pi = m.G20
	pj = *(*int32)(unsafe.Add(a, uint32(pi)))
	pk = m.Env.PyErr_GivenExceptionMatches(m, jZ, pj)
	a = m.M
	if pk == 0 {
		goto au
	}
	m.Env.PyErr_Clear(m)
	a = m.M
et:
	j0 = Fn1917(m, dL)
	a = m.M
	if j0 == 0 {
		goto au
	}
	aC = j0
	goto ar
cj:
	po = m.Env.PyObject_GetAttr(m, aC, j1)
	a = m.M
	aD = po
	goto ck
cl:
	j4 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < j4 {
		goto bI
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = j5
	if j5 != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bI:
	pp = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	pq = m.G32
	if pp == pq {
		goto eu
	}
	a8 = 0
	bE = aD
	ka = -2147483647
	kb = bP
ev:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a8
	aM = Fn1906(m, bE, kb, ka)
	a = m.M
	if a8 == 0 {
		goto ae
	}
	kc = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < kc {
		goto ae
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = kd
	if kd != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
ae:
	ke = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < ke {
		goto bJ
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = kf
	if kf != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
bJ:
	cd = 0
	if aM == cd {
		ba = cd
		bb = j3
		goto e
	}
	if e == 0 {
		goto af
	}
	kg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < kg {
		goto af
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = kh
	if kh != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
af:
	pr = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[102])))
	ps = *(*int32)(unsafe.Add(a, uint32(i)+4))
	kj = *(*int32)(unsafe.Add(a, uint32(ps)+72))
	if kj == 0 {
		goto ew
	}
	pt = m.T0[kj].(func(*base.Module, int32, int32) int32)(m, i, ki)
	a = m.M
	H = pt
ex:
	kk = 484
	if H == 0 {
		goto av
	}
	kl = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < kl {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = kl + 1
ey:
	pv = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[100])))
	pw = *(*int32)(unsafe.Add(a, uint32(i)+4))
	kn = *(*int32)(unsafe.Add(a, uint32(pw)+72))
	if kn == 0 {
		goto ez
	}
	px = m.T0[kn].(func(*base.Module, int32, int32) int32)(m, i, km)
	a = m.M
	a9 = px
eA:
	if a9 != 0 {
		goto eB
	}
	K = d
	L = H
	N = c
	O = cd
	P = f
	Q = H
	D = h
	R = kk
	S = o
	T = aM
	U = g
	V = j
	W = l
	X = 0
	goto b
eu:
	dM = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	j6 = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < j6 {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(dN))) = j6 + 1
eC:
	j7 = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < j7 {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = j7 + 1
eD:
	j8 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < j8 {
		goto bK
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = j9
	if j9 != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bK:
	a8 = dN
	bE = dM
	ka = 2
	kb = b + 96
	goto ev
ew:
	pu = m.Env.PyObject_GetAttr(m, i, ki)
	a = m.M
	H = pu
	goto ex
ez:
	py = m.Env.PyObject_GetAttr(m, i, km)
	a = m.M
	a9 = py
	goto eA
eB:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a9
	pz = m.G1
	pA = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	ce = m.Env.PyObject_VectorcallMethod(m, pA, b+96, int32(-2147483645), int32(0))
	a = m.M
	ko = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ko {
		goto bL
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = kp
	if kp != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bL:
	kq = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < kq {
		goto bM
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = kr
	if kr != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
bM:
	ks = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ks {
		goto bN
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = kt
	if kt != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bN:
	if ce == 0 {
		goto av
	}
	ku = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < ku {
		p = d
		q = c
		r = h
		z = aM
		s = C
		t = p
		u = q
		c = r
		e = z
		y = s
		goto a
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = kv
	if kv != 0 {
		p = d
		q = c
		r = h
		z = aM
		s = C
		t = p
		u = q
		c = r
		e = z
		y = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
	dO = f
	dP = g
	dQ = o
	dR = aM
	goto O
}
func Fn6930(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ch, iP, b, iQ, N, bq, br, ci, bs, iR, iS, iT, iU, bt, cj, iV int32
	var iW, ck, iX, iY, iZ, i0, cl, i1, i2, i3, bu, cm, i4, i5, cn, i6 int32
	var i7, i8, i9, co, ja, jb, jc, jd, cp, je, jf, jg, jh, cq, ji, jj int32
	var jk, jl, cr, jm, jn, jo, jp, cs, jq, jr, js, bv, ct, jt, ju, cu int32
	var jv, jw, jx, jy, cv, jz, jA, jB, jC, cw, jD, jE, jF, jG, cx, jH int32
	var jI, jJ, jK, cy, jL, jM, jN, bw, cz, cA, a0, cB, bx, cC, jO, cD int32
	var jP, cE, by, cF, jQ, cG, jR, cH, bz, jS, a1, jT, jU, jV, a2, cI int32
	var jW, jX, bA, cJ, jY, jZ, cK, j0, j1, j2, j3, cL, j4, j5, j6, bB int32
	var cM, j7, j8, cN, j9, ka, kb, kc, cO, kd, ke, kf, kg, cP, kh, ki int32
	var kj, kk, cQ, kl, km, kn, ko, cR, kp, kq, kr, ks, cS, kt, ku, kv int32
	var bC, cT, kw, kx, cU, ky, kz, kA, kB, cV, kC, kD, kE, kF, cW, kG int32
	var kH, kI, kJ, cX, kK, kL, kM, kN, cY, kO, kP, kQ, bD, cZ, c0, a3 int32
	var c1, bE, c2, kR, c3, kS, c4, bF, c5, kT, c6, kU, c7, O, ax, a4 int32
	var c8, c9, da, db, P, dc, dd, de, df, kV, kW, kX, v, w, dg, x int32
	var y, f, c, kY, bG, kZ, ay, dh, a5, k0, k1, k2, bH, a6, di, dj int32
	var dk, dl, dm, k3, k4, k5, dn, z, k6, k7, bI, bJ, do, dp, dq, dr int32
	var ai, az, ds, dt, du, a7, dv, dw, dx, dy, dz, dA, k8, k9, dB, la int32
	var bK, lb, aA, dC, dD, lc, ld, le, dE, lf, bL, lg, aB, dF, dG, lh int32
	var li, lj, dH, A, lk, dI, ll, dJ, lm, ln, B, dK, dL, dM, lo, lp int32
	var bM, bN, dN, dO, dP, dQ, aj, dR, aC, dS, dT, n, dU, dV, dW, dX int32
	var lq, lr, ls, lt, dY, dZ, d0, d1, d2, lu, d3, lv, bO, lw, aD, d4 int32
	var d5, lx, ly, lz, d6, lA, bP, lB, aE, d7, d8, lC, lD, lE, d9, C int32
	var lF, ea, lG, eb, lH, lI, D, aF, ec, ed, lJ, lK, bQ, bR, ee, ef int32
	var eg, eh, aG, ei, ak, ej, ek, o, el, em, en, eo, lL, lM, lN, lO int32
	var ep, eq, er, es, et, eu, lP, bS, lQ, aH, ev, ew, lR, lS, lT, ex int32
	var ey, E, lU, lV, bT, bU, ez, eA, eB, eC, al, aI, eD, eE, eF, eG int32
	var eH, eI, eJ, eK, F, lW, lX, bV, bW, eL, eM, eN, eO, am, aJ, eP int32
	var eQ, eR, eS, eT, eU, eV, eW, G, lY, lZ, bX, bY, eX, eY, eZ, e0 int32
	var e1, an, aK, e2, e3, e4, e5, e6, e7, e8, e, l4, e9, l5, fa, l6 int32
	var l7, fb, fc, R, l8, l9, ma, fd, fe, ff, a8, bZ, mb, mc, md, fg int32
	var fh, me, mf, g, fi, fj, fk, fl, mg, fm, mh, b0, mi, aL, fn, fo int32
	var mj, mk, ml, fp, p, fq, mm, b1, mn, aM, fr, fs, mo, mp, mq, ft int32
	var S, mr, ms, b2, b3, fu, fv, fw, fx, fy, ao, T, fz, mt, U, fA int32
	var b4, fB, fC, fD, fE, fF, fG, fH, fI, b5, fJ, fK, fL, fM, b6, mu int32
	var fN, fO, fP, V, mv, W, fQ, mw, mx, a9, fR, fS, fT, fU, fV, fW int32
	var fX, fY, fZ, f0, my, mz, mA, mB, f1, f2, mC, mD, f3, f4, mE, mF int32
	var q, f5, f6, f7, mG, mH, mI, mJ, f8, f9, ga, gb, mK, mL, mM, mN int32
	var gc, mO, mP, gd, ge, mQ, mR, r, gf, gg, gh, mS, mT, mU, mV, gi int32
	var gj, gk, gl, mW, mX, mY, mZ, gm, m0, gn, gp, X, m1, gq, m2, gr int32
	var m3, m4, gs, gt, gu, m5, gv, gw, Y, m6, gx, m7, gy, m8, m9, gz int32
	var gA, gB, na, gC, nb, gD, nc, nd, gE, ne, nf, ng, nh, gF, gG, gH int32
	var H, aN, j, ni, gI, nj, gJ, nk, nl, gK, gL, gM, nm, nn, no, np int32
	var gN, gO, gP, I, aO, h, nq, nr, ns, gQ, gR, gS, nt, ba, b7, gT int32
	var J, nu, gU, nv, gV, nw, nx, gW, gX, gY, gZ, ny, g0, nz, g1, nA int32
	var nB, g2, nC, g3, nD, g4, nE, nF, g5, nG, nH, nI, nJ, g6, g7, g8 int32
	var K, aP, k, nK, g9, nL, ha, nM, nN, hb, hc, hd, he, nO, nP, nQ int32
	var nR, hf, hg, hh, L, aQ, l, nS, hi, nT, hj, nU, nV, hk, hl, hm int32
	var hn, nW, ho, nX, hp, nY, nZ, hq, n0, hr, n1, hs, n2, n3, ht, n4 int32
	var hu, n5, hv, n6, n7, hw, n8, hx, n9, hy, oa, ob, hz, hA, oc, od int32
	var Q, oe, of, b8, b9, hB, hC, hD, hE, hF, aR, ca, hG, Z, hH, hI int32
	var og, hJ, oh, hK, oi, oj, hL, hM, hN, hO, ok, hP, ol, hQ, om, on int32
	var hR, oo, hS, op, hT, oq, or, hU, hV, hW, hX, os, hY, ot, ou, hZ int32
	var ov, h0, ow, h1, ox, oy, oz, oA, h2, aa, oB, h3, oC, h4, oD, oE int32
	var h5, h6, h7, h8, oF, h9, oG, ia, oH, oI, oJ, oK, ib, ic, id, ie int32
	var ap, aq, ar, as, bb, d, ig, cb, ih, cc, cd, ce, ii, ij, ik, il int32
	var im, in, bc, bd, be, bf, bg, bh, io, ip, aS, at, aT, aU, aV, aW int32
	var aX, aY, iq, ir, bi, bj, bk, bl, bm, bn, bo, is, it, ab, ac, ad int32
	var ae, af, ag, iu, iv, iw, ix, iy, iz, iA, iB, s, t, u, iC, iD int32
	var iE, iF, iG, au, ah, iH, cf, av, aw, iI, iJ, i, iK, aZ, cg, bp int32
	var iL, iM, iN, iO int32
	_, _ = jV, k2
	ch = 0
	iP = m.G0
	b = iP - 256
	m.G0 = b
	base.MemoryFill(m, b+160, ch, int32(84))
	iQ = m.G1
	base.MemoryCopy(m, b+64, iQ+821888, int32(88))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == ch {
		goto I
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bq < 0 {
		goto q
	}
	if bq == 0 {
		goto I
	}
	switch l2 {
	case 0:
		goto J
	case 1:
		goto a6
	default:
	}
a7:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a5 + 87756
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a5 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a5 + 107899
	k0 = m.G16
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	k2 = m.Env.PyErr_Format(m, k1, a5+107279, b)
	a = m.M
q:
	bH = 0
a8:
	a6 = *(*int32)(unsafe.Add(a, uint32(b+160+bH)))
	if a6 == 0 {
		goto r
	}
	di = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < di {
		goto r
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = dj
	if dj != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
r:
	dk = bH + 4
	if dk != 84 {
		bH = dk
		goto a8
	}
	dl = m.G1
	Fn6255(m, dl+84924, 2662, dl+2714)
	a = m.M
	iO = 0
a9:
	m.G0 = b + 256
	return iO
f:
	cg = 0
ba:
	bp = *(*int32)(unsafe.Add(a, uint32(b+160+cg)))
	if bp == 0 {
		goto s
	}
	iL = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < iL {
		goto s
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = iM
	if iM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
s:
	iN = cg + 4
	if iN != 84 {
		cg = iN
		goto ba
	}
	iO = aZ
	goto a9
b:
	iK = m.G1
	Fn6255(m, iK+84924, i, iK+2714)
	a = m.M
	aZ = 0
	goto f
t:
	i = 2918
	goto b
u:
	k6 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	k7 = m.G32
	if k6 == k7 {
		goto bb
	}
	ai = 0
	az = z
	ds = b + 68
	dt = -2147483647
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	du = 0
	a7 = Fn6235(m, az, ds, dt, du)
	a = m.M
	if ai == du {
		goto v
	}
	dv = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dv {
		goto v
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dw
	if dw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
v:
	dx = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dx {
		goto K
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dy
	if dy != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
K:
	if a7 == 0 {
		goto t
	}
	dz = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < dz {
		goto L
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = dA
	if dA != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
L:
	k8 = m.G5
	k9 = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[121])))
	if P != k8 {
		goto bd
	}
	la = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[122])))
	lb = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, dB, bK, lb)
	a = m.M
	if aA == 0 {
		goto be
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dC {
		G = aA
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = dC + 1
	G = aA
M:
	lY = *(*int32)(unsafe.Add(a, uint32(G)+4))
	lZ = m.G32
	if lY == lZ {
		goto bf
	}
	e1 = -2147483647
	an = 0
	aK = G
	e2 = b + 68
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = an
	e3 = 0
	e4 = Fn6235(m, aK, e2, e1, e3)
	a = m.M
	if an == e3 {
		goto w
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < e5 {
		goto w
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = e6
	if e6 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
w:
	e7 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < e7 {
		goto N
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = e8
	if e8 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
N:
	if e4 != 0 {
		e = e4
		goto k
	}
	i = 2922
	goto b
bh:
	dm = m.Env.PyErr_Occurred(m)
	a = m.M
	if dm == 0 {
		goto bi
	}
	k3 = m.G20
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	k5 = m.Env.PyErr_GivenExceptionMatches(m, dm, k4)
	a = m.M
	if k5 == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bi:
	dn = Fn6258(m, bG)
	a = m.M
	if dn == 0 {
		goto t
	}
	z = dn
	goto u
l:
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	da = *(*int32)(unsafe.Add(a, uint32(b)+224))
	db = *(*int32)(unsafe.Add(a, uint32(b)+220))
	P = *(*int32)(unsafe.Add(a, uint32(b)+216))
	dc = *(*int32)(unsafe.Add(a, uint32(b)+212))
	dd = *(*int32)(unsafe.Add(a, uint32(b)+208))
	de = *(*int32)(unsafe.Add(a, uint32(b)+204))
	df = *(*int32)(unsafe.Add(a, uint32(b)+200))
	kV = *(*int32)(unsafe.Add(a, uint32(b)+196))
	kW = *(*int32)(unsafe.Add(a, uint32(b)+192))
	kX = *(*int32)(unsafe.Add(a, uint32(b)+188))
	v = *(*int32)(unsafe.Add(a, uint32(b)+184))
	w = *(*int32)(unsafe.Add(a, uint32(b)+180))
	dg = *(*int32)(unsafe.Add(a, uint32(b)+176))
	x = *(*int32)(unsafe.Add(a, uint32(b)+172))
	y = *(*int32)(unsafe.Add(a, uint32(b)+168))
	f = *(*int32)(unsafe.Add(a, uint32(b)+164))
	c = *(*int32)(unsafe.Add(a, uint32(b)+160))
	kY = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[121])))
	bG = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[123])))
	kZ = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, kY, bG, kZ)
	a = m.M
	if ay == 0 {
		goto bh
	}
	dh = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dh {
		z = ay
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = dh + 1
	z = ay
	goto u
I:
	if l2 != 1 {
		goto a7
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cI = *(*int32)(unsafe.Add(a, uint32(a2)))
	if cI < 1073741824 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a2
bk:
	jX = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[120])))
	cJ = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < cJ {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = cJ + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bA
bm:
	jY = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if jY != 0 {
		goto bn
	}
	jZ = m.G5
	cK = *(*int32)(unsafe.Add(a, uint32(jZ)))
	if 1073741823 < cK {
		goto bo
	}
	j0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(j0))) = cK + 1
bo:
	j1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = j1
bn:
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if j2 != 0 {
		goto bp
	}
	j3 = m.G5
	cL = *(*int32)(unsafe.Add(a, uint32(j3)))
	if 1073741823 < cL {
		goto bq
	}
	j4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(j4))) = cL + 1
bq:
	j5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = j5
bp:
	j6 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if j6 != 0 {
		goto br
	}
	bB = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < cM {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = cM + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bB
br:
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if j7 != 0 {
		goto bt
	}
	j8 = m.G5
	cN = *(*int32)(unsafe.Add(a, uint32(j8)))
	if 1073741823 < cN {
		goto bu
	}
	j9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(j9))) = cN + 1
bu:
	ka = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ka
bt:
	kb = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if kb != 0 {
		goto bv
	}
	kc = m.G5
	cO = *(*int32)(unsafe.Add(a, uint32(kc)))
	if 1073741823 < cO {
		goto bw
	}
	kd = m.G5
	*(*int32)(unsafe.Add(a, uint32(kd))) = cO + 1
bw:
	ke = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ke
bv:
	kf = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if kf != 0 {
		goto bx
	}
	kg = m.G5
	cP = *(*int32)(unsafe.Add(a, uint32(kg)))
	if 1073741823 < cP {
		goto by
	}
	kh = m.G5
	*(*int32)(unsafe.Add(a, uint32(kh))) = cP + 1
by:
	ki = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ki
bx:
	kj = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if kj != 0 {
		goto bz
	}
	kk = m.G26
	cQ = *(*int32)(unsafe.Add(a, uint32(kk)))
	if 1073741823 < cQ {
		goto bA
	}
	kl = m.G26
	*(*int32)(unsafe.Add(a, uint32(kl))) = cQ + 1
bA:
	km = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = km
bz:
	kn = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if kn != 0 {
		goto bB
	}
	ko = m.G5
	cR = *(*int32)(unsafe.Add(a, uint32(ko)))
	if 1073741823 < cR {
		goto bC
	}
	kp = m.G5
	*(*int32)(unsafe.Add(a, uint32(kp))) = cR + 1
bC:
	kq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = kq
bB:
	kr = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if kr != 0 {
		goto bD
	}
	ks = m.G5
	cS = *(*int32)(unsafe.Add(a, uint32(ks)))
	if 1073741823 < cS {
		goto bE
	}
	kt = m.G5
	*(*int32)(unsafe.Add(a, uint32(kt))) = cS + 1
bE:
	ku = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ku
bD:
	kv = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if kv != 0 {
		goto bF
	}
	bC = *(*int32)(unsafe.Add(a, uint32(N)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < cT {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = cT + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bC
bF:
	kw = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if kw != 0 {
		goto bH
	}
	kx = m.G5
	cU = *(*int32)(unsafe.Add(a, uint32(kx)))
	if 1073741823 < cU {
		goto bI
	}
	ky = m.G5
	*(*int32)(unsafe.Add(a, uint32(ky))) = cU + 1
bI:
	kz = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = kz
bH:
	kA = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if kA != 0 {
		goto bJ
	}
	kB = m.G5
	cV = *(*int32)(unsafe.Add(a, uint32(kB)))
	if 1073741823 < cV {
		goto bK
	}
	kC = m.G5
	*(*int32)(unsafe.Add(a, uint32(kC))) = cV + 1
bK:
	kD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = kD
bJ:
	kE = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if kE != 0 {
		goto bL
	}
	kF = m.G5
	cW = *(*int32)(unsafe.Add(a, uint32(kF)))
	if 1073741823 < cW {
		goto bM
	}
	kG = m.G5
	*(*int32)(unsafe.Add(a, uint32(kG))) = cW + 1
bM:
	kH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = kH
bL:
	kI = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if kI != 0 {
		goto bN
	}
	kJ = m.G5
	cX = *(*int32)(unsafe.Add(a, uint32(kJ)))
	if 1073741823 < cX {
		goto bO
	}
	kK = m.G5
	*(*int32)(unsafe.Add(a, uint32(kK))) = cX + 1
bO:
	kL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = kL
bN:
	kM = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if kM != 0 {
		goto bP
	}
	kN = m.G26
	cY = *(*int32)(unsafe.Add(a, uint32(kN)))
	if 1073741823 < cY {
		goto bQ
	}
	kO = m.G26
	*(*int32)(unsafe.Add(a, uint32(kO))) = cY + 1
bQ:
	kP = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = kP
bP:
	kQ = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if kQ != 0 {
		goto bR
	}
	bD = *(*int32)(unsafe.Add(a, uint32(N)+16))
	cZ = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cZ {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = cZ + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bD
bR:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if c0 != 0 {
		bE = c0
		goto bT
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(N)+20))
	c1 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < c1 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = c1 + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = a3
	bE = a3
bT:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if c2 != 0 {
		bF = c2
		goto bV
	}
	kR = m.G5
	c3 = *(*int32)(unsafe.Add(a, uint32(kR)))
	if 1073741823 < c3 {
		goto bW
	}
	kS = m.G5
	*(*int32)(unsafe.Add(a, uint32(kS))) = c3 + 1
bW:
	c4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = c4
	bF = c4
bV:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if c5 != 0 {
		O = bF
		ax = bE
		a4 = c5
		goto l
	}
	kT = m.G5
	c6 = *(*int32)(unsafe.Add(a, uint32(kT)))
	if 1073741823 < c6 {
		goto bX
	}
	kU = m.G5
	*(*int32)(unsafe.Add(a, uint32(kU))) = c6 + 1
bX:
	c7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = c7
	O = bF
	ax = bE
	a4 = c7
	goto l
J:
	bs = 0
	iR = m.G1
	iS = Fn6687(m, l3, l1+l2<<2, b+64, bs, b+160, l2, bq, iR+87756, bs)
	a = m.M
	if iS < bs {
		goto q
	}
	iT = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if iT != 0 {
		goto bY
	}
	iU = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[120])))
	cj = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cj {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = cj + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bt
bY:
	iV = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if iV != 0 {
		goto b0
	}
	iW = m.G5
	ck = *(*int32)(unsafe.Add(a, uint32(iW)))
	if 1073741823 < ck {
		goto b1
	}
	iX = m.G5
	*(*int32)(unsafe.Add(a, uint32(iX))) = ck + 1
b1:
	iY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = iY
b0:
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if iZ != 0 {
		goto b2
	}
	i0 = m.G5
	cl = *(*int32)(unsafe.Add(a, uint32(i0)))
	if 1073741823 < cl {
		goto b3
	}
	i1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(i1))) = cl + 1
b3:
	i2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = i2
b2:
	i3 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if i3 != 0 {
		goto b4
	}
	bu = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cm {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cm + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bu
b4:
	i4 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if i4 != 0 {
		goto b6
	}
	i5 = m.G5
	cn = *(*int32)(unsafe.Add(a, uint32(i5)))
	if 1073741823 < cn {
		goto b7
	}
	i6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(i6))) = cn + 1
b7:
	i7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = i7
b6:
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if i8 != 0 {
		goto b8
	}
	i9 = m.G5
	co = *(*int32)(unsafe.Add(a, uint32(i9)))
	if 1073741823 < co {
		goto b9
	}
	ja = m.G5
	*(*int32)(unsafe.Add(a, uint32(ja))) = co + 1
b9:
	jb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = jb
b8:
	jc = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if jc != 0 {
		goto ca
	}
	jd = m.G5
	cp = *(*int32)(unsafe.Add(a, uint32(jd)))
	if 1073741823 < cp {
		goto cb
	}
	je = m.G5
	*(*int32)(unsafe.Add(a, uint32(je))) = cp + 1
cb:
	jf = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = jf
ca:
	jg = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if jg != 0 {
		goto cc
	}
	jh = m.G26
	cq = *(*int32)(unsafe.Add(a, uint32(jh)))
	if 1073741823 < cq {
		goto cd
	}
	ji = m.G26
	*(*int32)(unsafe.Add(a, uint32(ji))) = cq + 1
cd:
	jj = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = jj
cc:
	jk = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if jk != 0 {
		goto ce
	}
	jl = m.G5
	cr = *(*int32)(unsafe.Add(a, uint32(jl)))
	if 1073741823 < cr {
		goto cf
	}
	jm = m.G5
	*(*int32)(unsafe.Add(a, uint32(jm))) = cr + 1
cf:
	jn = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = jn
ce:
	jo = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if jo != 0 {
		goto cg
	}
	jp = m.G5
	cs = *(*int32)(unsafe.Add(a, uint32(jp)))
	if 1073741823 < cs {
		goto ch
	}
	jq = m.G5
	*(*int32)(unsafe.Add(a, uint32(jq))) = cs + 1
ch:
	jr = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = jr
cg:
	js = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if js != 0 {
		goto ci
	}
	bv = *(*int32)(unsafe.Add(a, uint32(N)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ct {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = ct + 1
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bv
ci:
	jt = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if jt != 0 {
		goto ck
	}
	ju = m.G5
	cu = *(*int32)(unsafe.Add(a, uint32(ju)))
	if 1073741823 < cu {
		goto cl
	}
	jv = m.G5
	*(*int32)(unsafe.Add(a, uint32(jv))) = cu + 1
cl:
	jw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = jw
ck:
	jx = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if jx != 0 {
		goto cm
	}
	jy = m.G5
	cv = *(*int32)(unsafe.Add(a, uint32(jy)))
	if 1073741823 < cv {
		goto cn
	}
	jz = m.G5
	*(*int32)(unsafe.Add(a, uint32(jz))) = cv + 1
cn:
	jA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = jA
cm:
	jB = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if jB != 0 {
		goto co
	}
	jC = m.G5
	cw = *(*int32)(unsafe.Add(a, uint32(jC)))
	if 1073741823 < cw {
		goto cp
	}
	jD = m.G5
	*(*int32)(unsafe.Add(a, uint32(jD))) = cw + 1
cp:
	jE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = jE
co:
	jF = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if jF != 0 {
		goto cq
	}
	jG = m.G5
	cx = *(*int32)(unsafe.Add(a, uint32(jG)))
	if 1073741823 < cx {
		goto cr
	}
	jH = m.G5
	*(*int32)(unsafe.Add(a, uint32(jH))) = cx + 1
cr:
	jI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = jI
cq:
	jJ = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if jJ != 0 {
		goto cs
	}
	jK = m.G26
	cy = *(*int32)(unsafe.Add(a, uint32(jK)))
	if 1073741823 < cy {
		goto ct
	}
	jL = m.G26
	*(*int32)(unsafe.Add(a, uint32(jL))) = cy + 1
ct:
	jM = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = jM
cs:
	jN = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if jN != 0 {
		goto cu
	}
	bw = *(*int32)(unsafe.Add(a, uint32(N)+16))
	cz = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < cz {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = cz + 1
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bw
cu:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if cA != 0 {
		bx = cA
		goto cw
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(N)+20))
	cB = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < cB {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = cB + 1
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = a0
	bx = a0
cw:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if cC != 0 {
		by = cC
		goto cy
	}
	jO = m.G5
	cD = *(*int32)(unsafe.Add(a, uint32(jO)))
	if 1073741823 < cD {
		goto cz
	}
	jP = m.G5
	*(*int32)(unsafe.Add(a, uint32(jP))) = cD + 1
cz:
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cE
	by = cE
cy:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if cF != 0 {
		bz = cF
		goto cA
	}
	jQ = m.G5
	cG = *(*int32)(unsafe.Add(a, uint32(jQ)))
	if 1073741823 < cG {
		goto cB
	}
	jR = m.G5
	*(*int32)(unsafe.Add(a, uint32(jR))) = cG + 1
cB:
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cH
	bz = cH
cA:
	if l2 != 0 {
		O = by
		ax = bx
		a4 = bz
		goto l
	}
	jS = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if jS != 0 {
		O = by
		ax = bx
		a4 = bz
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	a1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a1 + 87756
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a1 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a1 + 107899
	jT = m.G16
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	jV = m.Env.PyErr_Format(m, jU, a1+107279, b+32)
	a = m.M
	goto q
a6:
	br = *(*int32)(unsafe.Add(a, uint32(l1)))
	ci = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ci {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = ci + 1
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = br
	goto J
bj:
	*(*int32)(unsafe.Add(a, uint32(a2))) = cI + 1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a2
	jW = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if jW != 0 {
		goto bm
	}
	goto bk
bb:
	bI = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(z)+12))
	do = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < do {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = do + 1
cD:
	dp = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < dp {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = dp + 1
cE:
	dq = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dq {
		goto O
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dr
	if dr != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
O:
	ai = bJ
	az = bI
	ds = b + 64
	dt = 2
	goto bc
m:
	iI = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < iI {
		aZ = av
		goto f
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = iJ
	if iJ != 0 {
		aZ = av
		goto f
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	aZ = av
	goto f
d:
	iH = m.G1
	Fn6255(m, iH+84924, au, iH+2714)
	a = m.M
	cf = 0
	if ah == cf {
		aZ = cf
		goto f
	}
	av = cf
	aw = ah
	goto m
P:
	m.Env.X_Py_Dealloc(m, iF)
	a = m.M
	au = iE
	ah = iG
	goto d
c:
	iC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < iC {
		au = s
		ah = u
		goto d
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = iD
	if iD != 0 {
		au = s
		ah = u
		goto d
	}
	iE = s
	iF = t
	iG = u
	goto P
n:
	if ae == 0 {
		goto x
	}
	iu = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < iu {
		goto x
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = iv
	if iv != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
x:
	if ag == 0 {
		goto y
	}
	iw = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < iw {
		goto y
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ix
	if ix != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
y:
	if af == 0 {
		goto z
	}
	iy = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < iy {
		goto z
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = iz
	if iz != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
z:
	if ac == 0 {
		au = ab
		ah = ad
		goto d
	}
	iA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < iA {
		au = ab
		ah = ad
		goto d
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = iB
	if iB != 0 {
		au = ab
		ah = ad
		goto d
	}
	iE = ab
	iF = ac
	iG = ad
	goto P
Q:
	is = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < is {
		ab = bi
		ac = bj
		ad = bk
		ae = bm
		af = bn
		ag = bo
		goto n
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = it
	if it != 0 {
		ab = bi
		ac = bj
		ad = bk
		ae = bm
		af = bn
		ag = bo
		goto n
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	ab = bi
	ac = bj
	ad = bk
	ae = bm
	af = bn
	ag = bo
	goto n
o:
	iq = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < iq {
		goto R
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ir
	if ir != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
R:
	if aV == 0 {
		ab = aS
		ac = aT
		ad = aU
		ae = aW
		af = aX
		ag = aY
		goto n
	}
	bi = aS
	bj = aT
	bk = aU
	bl = aV
	bm = aW
	bn = aX
	bo = aY
	goto Q
S:
	io = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < io {
		aS = bc
		at = g
		aT = bd
		aU = e
		aV = be
		aW = bf
		aX = bg
		aY = bh
		goto o
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ip
	if ip != 0 {
		aS = bc
		at = g
		aT = bd
		aU = e
		aV = be
		aW = bf
		aX = bg
		aY = bh
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aS = bc
	at = g
	aT = bd
	aU = e
	aV = be
	aW = bf
	aX = bg
	aY = bh
	goto o
T:
	bc = ij
	bd = 0
	be = ik
	bf = il
	bg = im
	bh = in
	goto S
A:
	ii = 0
	ij = cc
	ik = cd
	il = ce
	im = ii
	in = ii
	goto T
U:
	ih = 0
	cc = 2937
	cd = ih
	ce = ih
	goto A
V:
	cb = 0
	ij = 2937
	ik = cb
	il = cb
	im = p
	in = cb
	goto T
a:
	ig = m.G1
	Fn6255(m, ig+84924, d, ig+2714)
	a = m.M
	av = fc
	aw = e
	goto m
e:
	bb = 0
	aS = ap
	at = aq
	aT = bb
	aU = ar
	aV = as
	aW = bb
	aX = bb
	aY = bb
	goto o
k:
	l4 = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[124])))
	l5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fa = *(*int32)(unsafe.Add(a, uint32(l5)+76))
	if fa == 0 {
		goto cF
	}
	l6 = m.T0[fa].(func(*base.Module, int32, int32, int32) int32)(m, c, e9, e)
	a = m.M
	fb = l6
cG:
	fc = 0
	if fc <= fb {
		goto cH
	}
	d = 2929
	goto a
bd:
	lf = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[125])))
	lg = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	aB = m.Env.X_PyDict_GetItem_KnownHash(m, dB, bL, lg)
	a = m.M
	if aB == 0 {
		goto cI
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dF {
		A = aB
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = dF + 1
	A = aB
W:
	lk = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[126])))
	ll = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(ll)+72))
	if dJ == 0 {
		goto cJ
	}
	lm = m.T0[dJ].(func(*base.Module, int32, int32) int32)(m, A, dI)
	a = m.M
	B = lm
cK:
	if B != 0 {
		goto cL
	}
	dK = 0
	ap = 2923
	aq = A
	ar = dK
	as = dK
	goto e
be:
	dD = m.Env.PyErr_Occurred(m)
	a = m.M
	if dD == 0 {
		goto X
	}
	lc = m.G20
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	le = m.Env.PyErr_GivenExceptionMatches(m, dD, ld)
	a = m.M
	if le != 0 {
		goto cM
	}
	i = 2922
	goto b
X:
	dE = Fn6258(m, bK)
	a = m.M
	if dE != 0 {
		G = dE
		goto M
	}
	i = 2922
	goto b
cM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto X
cI:
	dG = m.Env.PyErr_Occurred(m)
	a = m.M
	if dG == 0 {
		goto Y
	}
	lh = m.G20
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	lj = m.Env.PyErr_GivenExceptionMatches(m, dG, li)
	a = m.M
	if lj != 0 {
		goto cN
	}
	i = 2923
	goto b
Y:
	dH = Fn6258(m, bL)
	a = m.M
	if dH != 0 {
		A = dH
		goto W
	}
	i = 2923
	goto b
cN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Y
cJ:
	ln = m.Env.PyObject_GetAttr(m, A, dI)
	a = m.M
	B = ln
	goto cK
cL:
	dL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dL {
		goto Z
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dM
	if dM != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Z:
	lo = *(*int32)(unsafe.Add(a, uint32(B)+4))
	lp = m.G32
	if lo == lp {
		goto cO
	}
	aj = 0
	dR = b + 68
	aC = B
	dS = -2147483647
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj
	dT = 0
	n = Fn6235(m, aC, dR, dS, dT)
	a = m.M
	if aj == dT {
		goto B
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dU {
		goto B
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dV
	if dV != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
B:
	dW = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dW {
		goto aa
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dX
	if dX != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aa:
	if n != 0 {
		goto cQ
	}
	i = 2923
	goto b
cO:
	bM = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(B)+12))
	dN = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < dN {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = dN + 1
cR:
	dO = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < dO {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = dO + 1
cS:
	dP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dP {
		goto ab
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dQ
	if dQ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ab:
	aj = bN
	dR = b + 64
	aC = bM
	dS = 2
	goto cP
cQ:
	lq = m.G26
	if n == lq {
		goto ac
	}
	lr = m.G14
	if n == lr {
		goto ac
	}
	ls = m.G5
	if n != ls {
		goto cT
	}
ac:
	lt = m.G26
	d0 = base.B2i32(n == lt)
cU:
	d1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < d1 {
		goto ad
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = d2
	if d2 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ad:
	lu = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[121])))
	if d0 == 0 {
		goto cV
	}
	lv = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[127])))
	lw = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, d3, bO, lw)
	a = m.M
	if aD == 0 {
		goto cW
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < d4 {
		F = aD
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = d4 + 1
	F = aD
ae:
	lW = *(*int32)(unsafe.Add(a, uint32(F)+4))
	lX = m.G32
	if lW == lX {
		goto cX
	}
	am = 0
	aJ = F
	eP = b + 68
	eQ = -2147483647
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am
	eR = 0
	eS = Fn6235(m, aJ, eP, eQ, eR)
	a = m.M
	if am == eR {
		goto C
	}
	eT = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eT {
		goto C
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eU
	if eU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
C:
	eV = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eV {
		goto af
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eW
	if eW != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
af:
	if eS != 0 {
		e = eS
		goto k
	}
	i = 2924
	goto b
cT:
	dY = 0
	dZ = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if dY <= dZ {
		d0 = dZ
		goto cU
	}
	s = 2923
	t = n
	u = dY
	goto c
cV:
	lA = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[125])))
	lB = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	aE = m.Env.X_PyDict_GetItem_KnownHash(m, d3, bP, lB)
	a = m.M
	if aE == 0 {
		goto cZ
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < d7 {
		C = aE
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = d7 + 1
	C = aE
ag:
	lF = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[128])))
	lG = *(*int32)(unsafe.Add(a, uint32(C)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(lG)+72))
	if eb == 0 {
		goto c0
	}
	lH = m.T0[eb].(func(*base.Module, int32, int32) int32)(m, C, ea)
	a = m.M
	D = lH
c1:
	if D != 0 {
		goto c2
	}
	aF = 0
	bi = 2925
	bj = aF
	bk = aF
	bl = C
	bm = aF
	bn = aF
	bo = aF
	goto Q
cW:
	d5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d5 == 0 {
		goto ah
	}
	lx = m.G20
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	lz = m.Env.PyErr_GivenExceptionMatches(m, d5, ly)
	a = m.M
	if lz != 0 {
		goto c3
	}
	i = 2924
	goto b
ah:
	d6 = Fn6258(m, bO)
	a = m.M
	if d6 != 0 {
		F = d6
		goto ae
	}
	i = 2924
	goto b
c3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ah
cZ:
	d8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d8 == 0 {
		goto ai
	}
	lC = m.G20
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	lE = m.Env.PyErr_GivenExceptionMatches(m, d8, lD)
	a = m.M
	if lE != 0 {
		goto c4
	}
	i = 2925
	goto b
ai:
	d9 = Fn6258(m, bP)
	a = m.M
	if d9 != 0 {
		C = d9
		goto ag
	}
	i = 2925
	goto b
c4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ai
c0:
	lI = m.Env.PyObject_GetAttr(m, C, ea)
	a = m.M
	D = lI
	goto c1
c2:
	ec = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ec {
		goto aj
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ed
	if ed != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aj:
	lJ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	lK = m.G32
	if lJ == lK {
		goto c5
	}
	aG = D
	ei = b + 68
	ak = 0
	ej = -2147483647
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	ek = 0
	o = Fn6235(m, aG, ei, ej, ek)
	a = m.M
	if ak == ek {
		goto D
	}
	el = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < el {
		goto D
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = em
	if em != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
D:
	en = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < en {
		goto ak
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eo
	if eo != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ak:
	if o != 0 {
		goto c7
	}
	i = 2925
	goto b
c5:
	bQ = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(D)+12))
	ee = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < ee {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = ee + 1
c8:
	ef = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < ef {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ef + 1
c9:
	eg = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eg {
		goto al
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eh
	if eh != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
al:
	aG = bQ
	ei = b + 64
	ak = bR
	ej = 2
	goto c6
c7:
	lL = m.G26
	if o == lL {
		goto am
	}
	lM = m.G14
	if o == lM {
		goto am
	}
	lN = m.G5
	if o != lN {
		goto da
	}
am:
	lO = m.G26
	er = base.B2i32(o == lO)
db:
	es = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < es {
		goto an
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = et
	if et != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
an:
	if er == 0 {
		goto dc
	}
	eu = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[121])))
	bS = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[129])))
	lQ = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	aH = m.Env.X_PyDict_GetItem_KnownHash(m, lP, bS, lQ)
	a = m.M
	if aH == 0 {
		goto dd
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ev {
		E = aH
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = ev + 1
	E = aH
ao:
	lU = *(*int32)(unsafe.Add(a, uint32(E)+4))
	lV = m.G32
	if lU == lV {
		goto de
	}
	al = 0
	aI = E
	eD = b + 68
	eE = -2147483647
df:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = al
	eF = 0
	eG = Fn6235(m, aI, eD, eE, eF)
	a = m.M
	if al == eF {
		goto E
	}
	eH = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eH {
		goto E
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eI
	if eI != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
E:
	eJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eJ {
		goto ap
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eK
	if eK != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
ap:
	if eG != 0 {
		e = eG
		goto k
	}
	i = 2926
	goto b
da:
	ep = 0
	eq = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if ep <= eq {
		er = eq
		goto db
	}
	s = 2925
	t = o
	u = ep
	goto c
dc:
	ey = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ey {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ey + 1
dg:
	e = P
	goto k
dd:
	ew = m.Env.PyErr_Occurred(m)
	a = m.M
	if ew == 0 {
		goto aq
	}
	lR = m.G20
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	lT = m.Env.PyErr_GivenExceptionMatches(m, ew, lS)
	a = m.M
	if lT != 0 {
		goto dh
	}
	i = 2926
	goto b
aq:
	ex = Fn6258(m, bS)
	a = m.M
	if ex != 0 {
		E = ex
		goto ao
	}
	i = 2926
	goto b
dh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aq
de:
	bT = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ez = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < ez {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = ez + 1
di:
	eA = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < eA {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = eA + 1
dj:
	eB = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eB {
		goto ar
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eC
	if eC != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ar:
	al = bU
	aI = bT
	eD = b + 64
	eE = 2
	goto df
cX:
	bV = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(F)+12))
	eL = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < eL {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = eL + 1
dk:
	eM = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < eM {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = eM + 1
dl:
	eN = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eN {
		goto as
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eO
	if eO != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
as:
	am = bW
	aJ = bV
	eP = b + 64
	eQ = 2
	goto cY
bf:
	bX = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(G)+12))
	eX = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < eX {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = eX + 1
dm:
	eY = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < eY {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = eY + 1
dn:
	eZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eZ {
		goto at
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = e0
	if e0 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
at:
	e1 = 2
	an = bY
	aK = bX
	e2 = b + 64
	goto bg
cF:
	l7 = m.Env.PyObject_SetAttr(m, c, e9, e)
	a = m.M
	fb = l7
	goto cG
cH:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if R == 0 {
		l8 = m.G1
		l9 = m.G6
		ma = *(*int32)(unsafe.Add(a, uint32(l9)))
		m.Env.PyErr_SetString(m, ma, l8+53379)
		a = m.M
		d = 2931
		goto a
	}
	fd = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fd {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = fd + 1
do:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	fe = b + 68
	ff = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[130])))
	bZ = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	mb = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[131])))
	if bZ != mb {
		goto dp
	}
	fg = 24
dq:
	fh = *(*int32)(unsafe.Add(a, uint32(a8+fg)))
	if fh == 0 {
		goto au
	}
	me = m.T0[fh].(func(*base.Module, int32, int32, int32, int32) int32)(m, a8, fe, -2147483646, 0)
	a = m.M
	g = me
dr:
	fi = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fi {
		goto av
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fj
	if fj != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
av:
	fk = 2931
	if g == 0 {
		d = fk
		goto a
	}
	fl = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fl {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = fl + 1
ds:
	mg = m.G5
	if O == mg {
		goto dt
	}
	fm = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[121])))
	b0 = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[132])))
	mi = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	aL = m.Env.X_PyDict_GetItem_KnownHash(m, mh, b0, mi)
	a = m.M
	if aL == 0 {
		goto du
	}
	fn = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fn {
		p = aL
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = fn + 1
	p = aL
aw:
	fq = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[121])))
	b1 = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[133])))
	mn = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	aM = m.Env.X_PyDict_GetItem_KnownHash(m, mm, b1, mn)
	a = m.M
	if aM == 0 {
		goto dv
	}
	fr = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fr {
		S = aM
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = fr + 1
	S = aM
ax:
	mr = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ms = m.G32
	if mr == ms {
		goto dw
	}
	fy = b + 68
	ao = p
	T = 0
	fz = -2147483647
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	mt = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[134])))
	if U == 0 {
		fJ = S
		fK = ao
		fL = T
		goto dy
	}
	fA = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fA {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = fA + 1
dz:
	b4 = m.Env.PyObject_Vectorcall(m, ao, fy, fz, U)
	a = m.M
	if T == 0 {
		goto F
	}
	fB = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fB {
		goto F
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fC
	if fC != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
F:
	fD = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fD {
		goto ay
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fE
	if fE != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ay:
	fF = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fF {
		goto az
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fG
	if fG != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
az:
	fH = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fH {
		goto aA
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fI
	if fI != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aA:
	if b4 != 0 {
		goto dA
	}
	b5 = 0
	fJ = b5
	fK = b5
	fL = b5
dy:
	fM = 0
	bc = 2937
	bd = fJ
	be = fM
	bf = fM
	bg = fK
	bh = fL
	goto S
au:
	mf = m.Env.PyObject_VectorcallDict(m, a8, fe, int32(-2147483646), int32(0))
	a = m.M
	g = mf
	goto dr
dp:
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(bZ)+85)))
	if mc&8 == 0 {
		goto au
	}
	md = *(*int32)(unsafe.Add(a, uint32(bZ)+28))
	fg = md
	goto dq
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = kV
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = kW
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kX
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	mv = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[135])))
	if W == 0 {
		goto dB
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fQ {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = fQ + 1
dC:
	mw = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[136])))
	a9 = m.Env.PyObject_VectorcallMethod(m, mx, b+64, int32(-2147483647), W)
	a = m.M
	fR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fR {
		goto aB
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fS
	if fS != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aB:
	fT = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fT {
		goto aC
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fU
	if fU != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aC:
	fV = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fV {
		goto aD
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fW
	if fW != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aD:
	fX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fX {
		goto aE
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fY
	if fY != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aE:
	if a9 == 0 {
		d = fk
		goto a
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fZ {
		goto aF
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = f0
	if f0 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aF:
	my = m.G26
	if f == my {
		goto aG
	}
	mz = m.G14
	if f == mz {
		goto aG
	}
	mA = m.G5
	if f != mA {
		goto dD
	}
aG:
	mB = m.G26
	f2 = base.B2i32(f == mB)
dE:
	mC = m.G1
	if f2 == 0 {
		goto p
	}
	mD = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[137])))
	if mD == 0 {
		goto p
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < f3 {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = f3 + 1
dF:
	f4 = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mE
	mF = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	q = m.Env.PyObject_VectorcallMethod(m, mF, b+64, int32(-2147483646), int32(0))
	a = m.M
	f5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < f5 {
		goto aH
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = f6
	if f6 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aH:
	f7 = 2943
	if q == 0 {
		d = f7
		goto a
	}
	mG = m.G26
	if q == mG {
		goto aI
	}
	mH = m.G14
	if q == mH {
		goto aI
	}
	mI = m.G5
	if q != mI {
		goto dG
	}
aI:
	mJ = m.G26
	f9 = base.B2i32(q == mJ)
dH:
	ga = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ga {
		goto aJ
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gb
	if gb != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aJ:
	if f9 != 0 {
		goto dI
	}
	mK = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[140])))
	mM = m.G12
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	gc = 0
	Fn6291(m, mN, mL, gc, gc)
	a = m.M
	d = f7
	goto a
dt:
	fN = m.G5
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < fO {
		V = fN
		goto G
	}
	fP = m.G5
	*(*int32)(unsafe.Add(a, uint32(fP))) = fO + 1
	V = fP
	goto G
du:
	fo = m.Env.PyErr_Occurred(m)
	a = m.M
	if fo == 0 {
		goto dJ
	}
	mj = m.G20
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	ml = m.Env.PyErr_GivenExceptionMatches(m, fo, mk)
	a = m.M
	if ml == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dJ:
	fp = Fn6258(m, b0)
	a = m.M
	if fp == 0 {
		goto U
	}
	p = fp
	goto aw
dv:
	fs = m.Env.PyErr_Occurred(m)
	a = m.M
	if fs == 0 {
		goto dK
	}
	mo = m.G20
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	mq = m.Env.PyErr_GivenExceptionMatches(m, fs, mp)
	a = m.M
	if mq == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dK:
	ft = Fn6258(m, b1)
	a = m.M
	if ft == 0 {
		goto V
	}
	S = ft
	goto ax
dw:
	b2 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	fu = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < fu {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = fu + 1
dL:
	fv = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < fv {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = fv + 1
dM:
	fw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fw {
		goto aK
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fx
	if fx != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aK:
	fy = b + 64
	ao = b2
	T = b3
	fz = 2
	goto dx
dA:
	b6 = m.Env.PyList_New(m, int32(1))
	a = m.M
	if b6 == 0 {
		cc = 2937
		cd = b4
		ce = 0
		goto A
	}
	mu = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	*(*int32)(unsafe.Add(a, uint32(mu))) = b4
	V = b6
	goto G
dB:
	cc = 2931
	cd = 0
	ce = V
	goto A
dD:
	f1 = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= f1 {
		f2 = f1
		goto dE
	}
	d = 2942
	goto a
p:
	m0 = m.G5
	if dd != m0 {
		goto dN
	}
	gn = m.Env.PyList_New(m, int32(0))
	a = m.M
	if gn != 0 {
		X = gn
		goto aL
	}
	d = 2952
	goto a
dG:
	f8 = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if 0 <= f8 {
		f9 = f8
		goto dH
	}
	s = 2943
	t = q
	u = e
	goto c
dI:
	mO = m.G1
	mP = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[137])))
	if mP == 0 {
		goto p
	}
	gd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gd {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = gd + 1
dO:
	ge = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mQ
	mR = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	r = m.Env.PyObject_VectorcallMethod(m, mR, b+64, int32(-2147483646), int32(0))
	a = m.M
	gf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gf {
		goto aM
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gg
	if gg != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aM:
	gh = 2944
	if r == 0 {
		d = gh
		goto a
	}
	mS = m.G26
	if r == mS {
		goto aN
	}
	mT = m.G14
	if r == mT {
		goto aN
	}
	mU = m.G5
	if r != mU {
		goto dP
	}
aN:
	mV = m.G26
	gj = base.B2i32(r == mV)
dQ:
	gk = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gk {
		goto aO
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gl
	if gl != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aO:
	if gj == 0 {
		goto p
	}
	mW = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[142])))
	mY = m.G12
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	gm = 0
	Fn6291(m, mZ, mX, gm, gm)
	a = m.M
	d = gh
	goto a
dP:
	gi = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if 0 <= gi {
		gj = gi
		goto dQ
	}
	s = 2944
	t = r
	u = e
	goto c
aL:
	m1 = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[143])))
	m2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(m2)+76))
	if gr == 0 {
		goto dR
	}
	m3 = m.T0[gr].(func(*base.Module, int32, int32, int32) int32)(m, c, gq, X)
	a = m.M
	gs = m3
dS:
	if 0 <= gs {
		goto dT
	}
	s = 2951
	t = X
	u = e
	goto c
dN:
	gp = m.Env.PySequence_List(m, dd)
	a = m.M
	if gp != 0 {
		X = gp
		goto aL
	}
	d = 2952
	goto a
dR:
	m4 = m.Env.PyObject_SetAttr(m, c, gq, X)
	a = m.M
	gs = m4
	goto dS
dT:
	gt = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gt {
		goto aP
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gu
	if gu != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aP:
	m5 = m.G5
	if dc != m5 {
		goto dU
	}
	gv = m.Env.PyList_New(m, int32(0))
	a = m.M
	if gv != 0 {
		Y = gv
		goto aQ
	}
	d = 2955
	goto a
aQ:
	m6 = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[144])))
	m7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gy = *(*int32)(unsafe.Add(a, uint32(m7)+76))
	if gy == 0 {
		goto dV
	}
	m8 = m.T0[gy].(func(*base.Module, int32, int32, int32) int32)(m, c, gx, Y)
	a = m.M
	gz = m8
dW:
	if 0 <= gz {
		goto dX
	}
	s = 2954
	t = Y
	u = e
	goto c
dU:
	gw = m.Env.PySequence_List(m, dc)
	a = m.M
	if gw != 0 {
		Y = gw
		goto aQ
	}
	d = 2955
	goto a
dV:
	m9 = m.Env.PyObject_SetAttr(m, c, gx, Y)
	a = m.M
	gz = m9
	goto dW
dX:
	gA = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gA {
		goto aR
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gB
	if gB != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aR:
	na = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[145])))
	nb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gD = *(*int32)(unsafe.Add(a, uint32(nb)+76))
	if gD == 0 {
		goto dY
	}
	nc = m.T0[gD].(func(*base.Module, int32, int32, int32) int32)(m, c, gC, f)
	a = m.M
	gE = nc
dZ:
	if 0 <= gE {
		goto d0
	}
	d = 2958
	goto a
dY:
	nd = m.Env.PyObject_SetAttr(m, c, gC, f)
	a = m.M
	gE = nd
	goto dZ
d0:
	ne = m.G26
	if y == ne {
		goto aS
	}
	nf = m.G14
	if y == nf {
		goto aS
	}
	ng = m.G5
	if y != ng {
		goto d1
	}
aS:
	nh = m.G26
	gG = base.B2i32(y == nh)
d2:
	if gG == 0 {
		goto d3
	}
	gH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gH {
		j = y
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = gH + 1
	j = y
g:
	ni = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[146])))
	nj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gJ = *(*int32)(unsafe.Add(a, uint32(nj)+76))
	if gJ == 0 {
		goto d4
	}
	nk = m.T0[gJ].(func(*base.Module, int32, int32, int32) int32)(m, c, gI, j)
	a = m.M
	gK = nk
d5:
	if 0 <= gK {
		goto d6
	}
	s = 2959
	t = j
	u = e
	goto c
d1:
	gF = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if 0 <= gF {
		gG = gF
		goto d2
	}
	d = 2959
	goto a
d3:
	H = m.Env.PyList_New(m, int32(0))
	a = m.M
	if H == 0 {
		d = 2959
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aN {
		j = H
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aN + 1
	if aN == 1073741823 {
		j = H
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aN
	if aN != 0 {
		j = H
		goto g
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	j = H
	goto g
d4:
	nl = m.Env.PyObject_SetAttr(m, c, gI, j)
	a = m.M
	gK = nl
	goto d5
d6:
	gL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gL {
		goto aT
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gM
	if gM != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aT:
	nm = m.G26
	if x == nm {
		goto aU
	}
	nn = m.G14
	if x == nn {
		goto aU
	}
	no = m.G5
	if x != no {
		goto d7
	}
aU:
	np = m.G26
	gO = base.B2i32(x == np)
d8:
	if gO == 0 {
		goto d9
	}
	gP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gP {
		h = x
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = gP + 1
	h = x
h:
	nq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	nr = m.G11
	if nq != nr {
		goto aV
	}
	ns = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, h)
	a = m.M
	if ns == 0 {
		goto aV
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if gQ <= 1073741823 {
		goto ea
	}
	J = h
H:
	nu = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[147])))
	nv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gV = *(*int32)(unsafe.Add(a, uint32(nv)+76))
	if gV == 0 {
		goto eb
	}
	nw = m.T0[gV].(func(*base.Module, int32, int32, int32) int32)(m, c, gU, J)
	a = m.M
	gW = nw
ec:
	gX = 0
	if gX <= gW {
		goto ed
	}
	ap = 2960
	aq = J
	ar = e
	as = gX
	goto e
d7:
	gN = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if 0 <= gN {
		gO = gN
		goto d8
	}
	d = 2960
	goto a
d9:
	I = m.Env.PyList_New(m, int32(0))
	a = m.M
	if I == 0 {
		d = 2960
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aO {
		h = I
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aO + 1
	if aO == 1073741823 {
		h = I
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aO
	if aO != 0 {
		h = I
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	h = I
	goto h
aW:
	if 1073741823 < b7 {
		J = ba
		goto H
	}
	gT = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gT
	if gT != 0 {
		J = ba
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	J = ba
	goto H
aV:
	gS = m.Env.PySequence_List(m, h)
	a = m.M
	if gS != 0 {
		goto ee
	}
	s = 2960
	t = h
	u = e
	goto c
ea:
	gR = gQ + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = gR
	ba = h
	b7 = gR
	goto aW
ee:
	nt = *(*int32)(unsafe.Add(a, uint32(h)))
	ba = gS
	b7 = nt
	goto aW
eb:
	nx = m.Env.PyObject_SetAttr(m, c, gU, J)
	a = m.M
	gW = nx
	goto ec
ed:
	gY = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gY {
		goto aX
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gZ
	if gZ != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aX:
	ny = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[148])))
	nz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g1 = *(*int32)(unsafe.Add(a, uint32(nz)+76))
	if g1 == 0 {
		goto ef
	}
	nA = m.T0[g1].(func(*base.Module, int32, int32, int32) int32)(m, c, g0, db)
	a = m.M
	g2 = nA
eg:
	if 0 <= g2 {
		goto eh
	}
	d = 2961
	goto a
ef:
	nB = m.Env.PyObject_SetAttr(m, c, g0, db)
	a = m.M
	g2 = nB
	goto eg
eh:
	nC = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[149])))
	nD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g4 = *(*int32)(unsafe.Add(a, uint32(nD)+76))
	if g4 == 0 {
		goto ei
	}
	nE = m.T0[g4].(func(*base.Module, int32, int32, int32) int32)(m, c, g3, da)
	a = m.M
	g5 = nE
ej:
	if 0 <= g5 {
		goto ek
	}
	d = 2962
	goto a
ei:
	nF = m.Env.PyObject_SetAttr(m, c, g3, da)
	a = m.M
	g5 = nF
	goto ej
ek:
	nG = m.G26
	if w == nG {
		goto aY
	}
	nH = m.G14
	if w == nH {
		goto aY
	}
	nI = m.G5
	if w != nI {
		goto el
	}
aY:
	nJ = m.G26
	g7 = base.B2i32(w == nJ)
em:
	if g7 == 0 {
		goto en
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < g8 {
		k = w
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = g8 + 1
	k = w
i:
	nK = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[150])))
	nL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ha = *(*int32)(unsafe.Add(a, uint32(nL)+76))
	if ha == 0 {
		goto eo
	}
	nM = m.T0[ha].(func(*base.Module, int32, int32, int32) int32)(m, c, g9, k)
	a = m.M
	hb = nM
ep:
	hc = 0
	if hc <= hb {
		goto eq
	}
	ap = 2963
	aq = k
	ar = e
	as = hc
	goto e
el:
	g6 = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if 0 <= g6 {
		g7 = g6
		goto em
	}
	d = 2963
	goto a
en:
	K = m.Env.PyDict_New(m)
	a = m.M
	if K == 0 {
		d = 2963
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aP {
		k = K
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aP + 1
	if aP == 1073741823 {
		k = K
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aP
	if aP != 0 {
		k = K
		goto i
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	k = K
	goto i
eo:
	nN = m.Env.PyObject_SetAttr(m, c, g9, k)
	a = m.M
	hb = nN
	goto ep
eq:
	hd = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hd {
		goto aZ
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = he
	if he != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aZ:
	nO = m.G26
	if v == nO {
		goto a0
	}
	nP = m.G14
	if v == nP {
		goto a0
	}
	nQ = m.G5
	if v != nQ {
		goto er
	}
a0:
	nR = m.G26
	hg = base.B2i32(v == nR)
es:
	if hg == 0 {
		goto et
	}
	hh = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hh {
		l = v
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = hh + 1
	l = v
j:
	nS = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[151])))
	nT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hj = *(*int32)(unsafe.Add(a, uint32(nT)+76))
	if hj == 0 {
		goto eu
	}
	nU = m.T0[hj].(func(*base.Module, int32, int32, int32) int32)(m, c, hi, l)
	a = m.M
	hk = nU
ev:
	hl = 0
	if hl <= hk {
		goto ew
	}
	ap = 2964
	aq = l
	ar = e
	as = hl
	goto e
er:
	hf = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if 0 <= hf {
		hg = hf
		goto es
	}
	d = 2964
	goto a
et:
	L = m.Env.PyList_New(m, int32(0))
	a = m.M
	if L == 0 {
		d = 2964
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aQ {
		l = L
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aQ + 1
	if aQ == 1073741823 {
		l = L
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aQ
	if aQ != 0 {
		l = L
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	l = L
	goto j
eu:
	nV = m.Env.PyObject_SetAttr(m, c, hi, l)
	a = m.M
	hk = nV
	goto ev
ew:
	hm = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < hm {
		goto a1
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hn
	if hn != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
a1:
	nW = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[152])))
	nX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hp = *(*int32)(unsafe.Add(a, uint32(nX)+76))
	if hp == 0 {
		goto ex
	}
	nY = m.T0[hp].(func(*base.Module, int32, int32, int32) int32)(m, c, ho, df)
	a = m.M
	hq = nY
ey:
	if 0 <= hq {
		goto ez
	}
	d = 2965
	goto a
ex:
	nZ = m.Env.PyObject_SetAttr(m, c, ho, df)
	a = m.M
	hq = nZ
	goto ey
ez:
	n0 = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[153])))
	n1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hs = *(*int32)(unsafe.Add(a, uint32(n1)+76))
	if hs == 0 {
		goto eA
	}
	n2 = m.T0[hs].(func(*base.Module, int32, int32, int32) int32)(m, c, hr, de)
	a = m.M
	ht = n2
eB:
	if 0 <= ht {
		goto eC
	}
	d = 2966
	goto a
eA:
	n3 = m.Env.PyObject_SetAttr(m, c, hr, de)
	a = m.M
	ht = n3
	goto eB
eC:
	n4 = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[154])))
	n5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hv = *(*int32)(unsafe.Add(a, uint32(n5)+76))
	if hv == 0 {
		goto eD
	}
	n6 = m.T0[hv].(func(*base.Module, int32, int32, int32) int32)(m, c, hu, dg)
	a = m.M
	hw = n6
eE:
	if 0 <= hw {
		goto eF
	}
	d = 2967
	goto a
eD:
	n7 = m.Env.PyObject_SetAttr(m, c, hu, dg)
	a = m.M
	hw = n7
	goto eE
eF:
	n8 = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[155])))
	n9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hy = *(*int32)(unsafe.Add(a, uint32(n9)+76))
	if hy == 0 {
		goto eG
	}
	oa = m.T0[hy].(func(*base.Module, int32, int32, int32) int32)(m, c, hx, c9)
	a = m.M
	hz = oa
eH:
	if 0 <= hz {
		goto eI
	}
	d = 2968
	goto a
eG:
	ob = m.Env.PyObject_SetAttr(m, c, hx, c9)
	a = m.M
	hz = ob
	goto eH
eI:
	hA = 2969
	oc = m.G1
	od = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[156])))
	Q = Fn6228(m, od)
	a = m.M
	if Q == 0 {
		d = hA
		goto a
	}
	oe = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	of = m.G32
	if oe == of {
		goto eJ
	}
	hF = b + 68
	aR = Q
	ca = 0
	hG = -2147483647
eK:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ca
	Z = Fn6235(m, aR, hF, hG, 0)
	a = m.M
	Fn6160(m, ca)
	a = m.M
	hH = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < hH {
		goto a2
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = hI
	if hI != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
a2:
	if Z == 0 {
		d = hA
		goto a
	}
	og = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[157])))
	oh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hK = *(*int32)(unsafe.Add(a, uint32(oh)+76))
	if hK == 0 {
		goto eL
	}
	oi = m.T0[hK].(func(*base.Module, int32, int32, int32) int32)(m, c, hJ, Z)
	a = m.M
	hL = oi
eM:
	hM = 0
	if hM <= hL {
		goto eN
	}
	ap = 2969
	aq = Z
	ar = e
	as = hM
	goto e
eJ:
	b8 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	hB = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < hB {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = hB + 1
eO:
	hC = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < hC {
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = hC + 1
eP:
	hD = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < hD {
		goto a3
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = hE
	if hE != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
a3:
	hF = b + 64
	aR = b8
	ca = b9
	hG = 2
	goto eK
eL:
	oj = m.Env.PyObject_SetAttr(m, c, hJ, Z)
	a = m.M
	hL = oj
	goto eM
eN:
	hN = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hN {
		goto a4
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hO
	if hO != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
a4:
	ok = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[158])))
	ol = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hQ = *(*int32)(unsafe.Add(a, uint32(ol)+76))
	if hQ == 0 {
		goto eQ
	}
	om = m.T0[hQ].(func(*base.Module, int32, int32, int32) int32)(m, c, hP, ax)
	a = m.M
	hR = om
eR:
	if 0 <= hR {
		goto eS
	}
	d = 2970
	goto a
eQ:
	on = m.Env.PyObject_SetAttr(m, c, hP, ax)
	a = m.M
	hR = on
	goto eR
eS:
	oo = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[159])))
	op = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hT = *(*int32)(unsafe.Add(a, uint32(op)+76))
	if hT == 0 {
		goto eT
	}
	oq = m.T0[hT].(func(*base.Module, int32, int32, int32) int32)(m, c, hS, O)
	a = m.M
	hU = oq
eU:
	if 0 <= hU {
		goto eV
	}
	d = 2971
	goto a
eT:
	or = m.Env.PyObject_SetAttr(m, c, hS, O)
	a = m.M
	hU = or
	goto eU
eV:
	hV = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[160])))
	hX = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[161])))
	os = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hY = *(*int32)(unsafe.Add(a, uint32(os)+76))
	if hY == 0 {
		goto eW
	}
	ot = m.T0[hY].(func(*base.Module, int32, int32, int32) int32)(m, c, hX, hW)
	a = m.M
	hZ = ot
eX:
	if 0 <= hZ {
		goto eY
	}
	d = 2972
	goto a
eW:
	ou = m.Env.PyObject_SetAttr(m, c, hX, hW)
	a = m.M
	hZ = ou
	goto eX
eY:
	ov = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[162])))
	ow = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h1 = *(*int32)(unsafe.Add(a, uint32(ow)+76))
	if h1 == 0 {
		goto eZ
	}
	ox = m.G5
	oy = m.T0[h1].(func(*base.Module, int32, int32, int32) int32)(m, c, h0, ox)
	a = m.M
	h2 = oy
e0:
	if 0 <= h2 {
		goto e1
	}
	d = 2973
	goto a
eZ:
	oz = m.G5
	oA = m.Env.PyObject_SetAttr(m, c, h0, oz)
	a = m.M
	h2 = oA
	goto e0
e1:
	aa = m.Env.PyList_New(m, int32(0))
	a = m.M
	if aa == 0 {
		d = 2974
		goto a
	}
	oB = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[163])))
	oC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h4 = *(*int32)(unsafe.Add(a, uint32(oC)+76))
	if h4 == 0 {
		goto e2
	}
	oD = m.T0[h4].(func(*base.Module, int32, int32, int32) int32)(m, c, h3, aa)
	a = m.M
	h5 = oD
e3:
	h6 = 0
	if h6 <= h5 {
		goto e4
	}
	ap = 2974
	aq = aa
	ar = e
	as = h6
	goto e
e2:
	oE = m.Env.PyObject_SetAttr(m, c, h3, aa)
	a = m.M
	h5 = oE
	goto e3
e4:
	h7 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < h7 {
		goto a5
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = h8
	if h8 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
a5:
	oF = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[164])))
	oG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ia = *(*int32)(unsafe.Add(a, uint32(oG)+76))
	if ia == 0 {
		goto e5
	}
	oH = m.G5
	oI = m.T0[ia].(func(*base.Module, int32, int32, int32) int32)(m, c, h9, oH)
	a = m.M
	ib = oI
e6:
	if 0 <= ib {
		goto e7
	}
	d = 2975
	goto a
e5:
	oJ = m.G5
	oK = m.Env.PyObject_SetAttr(m, c, h9, oJ)
	a = m.M
	ib = oK
	goto e6
e7:
	ic = m.G5
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	if 1073741823 < id {
		av = ic
		aw = e
		goto m
	}
	ie = m.G5
	*(*int32)(unsafe.Add(a, uint32(ie))) = id + 1
	av = ie
	aw = e
	goto m
}
func Fn8435(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var lL, b, lM, lN, eh, lO, ei, lP, lQ, B, ej, ek, el, lR, lS, b8 int32
	var em, cY, en, eo, ep, eq, er, es, et, lT, cZ, lU, bc, eu, ev, lV int32
	var lW, lX, ew, n, lY, ex, lZ, l2, l3, l4, ey, l5, l6, ez, l7, eA int32
	var eB, eC, eD, av, eE, eF, l8, l9, c0, c1, eG, eH, ma, b9, ca, bd int32
	var c2, c3, eI, eJ, mb, c4, mc, be, eK, eL, md, me, mf, eM, R, mg int32
	var eN, mh, eO, mi, mj, S, eP, c5, c6, eQ, eR, eS, af, eT, eU, mk int32
	var ml, cb, c7, eV, eW, eX, eY, eZ, e0, bf, e1, e2, k, cc, e3, e4 int32
	var e5, e6, e7, u, e8, mm, mn, e9, fa, cd, fb, mo, c8, bg, fc, mp int32
	var fd, c9, fe, ff, bh, mq, mr, ms, mt, da, fg, fh, fi, mu, mv, mw int32
	var ce, fj, bi, fk, db, fl, dc, fm, fn, fo, bj, bk, bl, fp, fq, v int32
	var fr, fs, mx, my, cf, bm, bn, mz, mA, bo, ft, mB, mC, ag, fu, fv int32
	var fw, fx, fy, fz, c, d, f, mD, mE, mF, mG, fA, fB, fC, fD, fE int32
	var mH, dd, mI, bp, fF, fG, mJ, mK, mL, fH, T, mM, fI, mN, fJ, mO int32
	var mP, C, cg, fK, fL, fM, fN, fO, mQ, mR, aI, de, fP, fQ, fR, mS int32
	var mT, mU, mV, mW, mX, mY, mZ, fS, fT, fU, fV, fW, m0, aJ, ah, aw int32
	var fX, df, m1, bq, m2, br, fY, fZ, m3, bs, f0, f1, f2, f3, m4, m5 int32
	var m6, ch, dg, f4, f5, f6, f7, f8, f9, ga, bt, gb, gc, ci, gd, ge int32
	var gf, gg, gh, gi, e, gj, m7, m8, aK, dh, gk, gl, gm, m9, na, nb int32
	var nc, nd, ne, nf, ng, nh, ni, nj, nk, nl, gn, gp, nm, aL, U, gq int32
	var di, nn, gr, dj, gs, bu, no, i, gt, gu, gv, gw, dk, np, nq, gx int32
	var gy, nr, dl, ns, bv, gz, gA, nt, nu, nv, gB, V, nw, nx, dm, dn int32
	var gC, gD, gE, gF, bw, aM, gG, gH, do, h, gI, gJ, gK, gL, dp, dq int32
	var ny, gM, nz, gN, nA, nB, ax, dr, gO, nC, cj, gP, gQ, bx, nD, gR int32
	var nE, gS, nF, nG, w, gT, A, gU, gV, gW, nH, nI, nJ, ds, nK, nL int32
	var nM, gX, nN, nO, gY, nP, nQ, nR, ay, gZ, nS, nT, nU, g0, g1, g2 int32
	var nV, nW, ck, g3, g4, g5, g6, g7, g8, dt, g9, ha, nX, nY, ai, du int32
	var nZ, hb, n0, hc, n1, n2, W, hd, he, n3, n4, dv, dw, hf, hg, hh int32
	var hi, by, dx, hj, hk, hl, X, hm, hn, ho, hp, hq, n5, n6, bz, n7 int32
	var n8, o, hr, hs, ht, hu, hv, n9, hw, oa, hx, ob, oc, D, hy, hz int32
	var od, oe, cl, cm, hA, dy, hB, hC, hD, hE, hF, hG, of, hH, og, hI int32
	var oh, oi, Y, dz, cn, oj, hJ, ok, hK, ol, om, aN, dA, hL, hM, on int32
	var oo, hN, co, hO, hP, hQ, hR, hS, bA, cp, op, oq, hT, hU, or, dB int32
	var os, bB, hV, hW, ot, ou, ov, hX, Z, ow, hY, ox, hZ, oy, oz, aa int32
	var h0, h1, h2, h3, h4, h5, aO, h6, h7, oA, oB, dC, dD, h8, h9, ia int32
	var ib, bC, aP, ic, id, oC, ie, l, ig, ih, ii, ij, ik, dE, il, cq int32
	var oD, oE, J, im, oF, oG, oH, oI, in, io, ip, bD, oJ, oK, iq, dF int32
	var oL, oM, aj, oN, ir, oO, is, oP, oQ, ab, bE, it, iu, oR, oS, dG int32
	var dH, iv, iw, ix, iy, bF, dI, iz, iA, j, iB, iC, bG, iD, iE, iF int32
	var iG, oT, oU, bH, bI, iH, iI, dJ, dK, iJ, iK, cr, az, bJ, cs, iL int32
	var ct, iM, iN, dL, iO, cu, cv, iP, iQ, aA, oV, iR, oW, iS, oX, oY int32
	var ac, iT, iU, iV, oZ, o0, g, iW, iX, bK, iY, dM, iZ, dN, i0, dO int32
	var cw, o1, o2, i1, o3, cx, o4, i2, o5, o6, E, i3, K, dP, i4, i5 int32
	var o7, o8, o9, dQ, pa, pb, pc, i6, pd, pe, i7, pf, pg, ph, aB, i8 int32
	var pi, pj, pk, i9, ja, pl, pm, cy, jb, jc, jd, je, jf, jg, aC, pn int32
	var jh, po, pp, ad, ji, jj, cz, pq, pr, cA, jk, jl, jm, jn, ps, jo int32
	var pt, jp, pu, pv, p, jq, jr, aD, js, jt, pw, px, py, pz, pA, cB int32
	var ju, jv, jw, jx, jy, jz, jA, jB, aQ, pB, pC, pD, pE, pF, dR, dS int32
	var dT, dU, dV, jC, jD, jE, jF, jG, aE, bL, jH, jI, jJ, pG, pH, cC int32
	var jK, jL, jM, jN, aR, bM, bN, bO, bP, bQ, dW, q, r, s, t, jO int32
	var jP, jQ, jR, jS, jT, jU, dX, dY, jV, jW, jX, dZ, jY, x, y, z int32
	var bR, bS, L, N, aF, d0, d1, d2, d3, jZ, j0, pI, pJ, pK, pL, pM int32
	var O, j1, j2, j3, j4, j5, j6, j7, j8, j9, ka, kb, kc, d4, d5, aG int32
	var kd, ke, kf, kg, d6, ae, P, pN, Q, kh, ki, kj, kk, pO, pP, bT int32
	var kl, km, kn, ko, kp, kq, kr, ks, kt, ku, kv, kw, kx, d7, cD, cE int32
	var cF, cG, cH, cI, cJ, bU, aS, aT, ak, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, ky, kz, kA, kB, aH, cK, cL, kC, kD, kE, kF, kG, kH, kI int32
	var kJ, kK, kL, kM, kN, kO, kP, kQ, kR, kS, kT, d8, d9, ea, eb, ec int32
	var ed, ee, ef, kU, kV, kW, kX, kY, kZ, k0, k1, k2, k3, k4, k5, k6 int32
	var k7, k8, k9, la, lb, lc, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV int32
	var cW, ld, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, F int32
	var al, G, am, an, ao, ap, aq, ar, as, at, au, H, I, cX, le, lf int32
	var lg, lh, li, lj, lk, ll, lm, ln, lo, eg, a3, a4, a5, a6, a7, a8 int32
	var a9, ba, bb, lp, lq, lr, ls, lt, lu, lv, lw, lx, ly, lz, lA, lB int32
	var lC, lD, lE, lF, lG int32
	var pQ, pR, lH, lI, pS, pT, lJ, lK int64
	var pU, pV float64
	_, _, _, _, _, _ = l3, mt, mw, nl, pF, pM
	lL = m.G0
	b = lL - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	lM = m.G5
	if l1 != lM {
		goto bG
	}
	lN = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[165])))
	lO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(lO)+72))
	if ei == 0 {
		goto bH
	}
	lP = m.T0[ei].(func(*base.Module, int32, int32) int32)(m, l0, eh)
	a = m.M
	B = lP
bI:
	ej = 128
	if B == 0 {
		cK = ej
		goto j
	}
	ek = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ek {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ek + 1
bJ:
	el = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = el
	lR = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = B
	b8 = m.Env.PyObject_VectorcallMethod(m, lS, b+96, int32(-2147483647), el)
	a = m.M
	em = *(*int32)(unsafe.Add(a, uint32(B)))
	if em < 1073741824 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
p:
	if b8 == 0 {
		cK = ej
		goto j
	}
	eq = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < eq {
		goto ab
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = er
	if er != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
ab:
	es = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = es
	et = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[167])))
	cZ = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[168])))
	lU = *(*int32)(unsafe.Add(a, uint32(cZ)+12))
	bc = m.Env.X_PyDict_GetItem_KnownHash(m, lT, cZ, lU)
	a = m.M
	if bc == es {
		goto bL
	}
	eu = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < eu {
		n = bc
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = eu + 1
	n = bc
ac:
	lY = m.G5
	if n != lY {
		goto bM
	}
	ex = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ex + 24194
	lZ = m.G4
	l2 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	l3 = m.Env.PyErr_Format(m, l2, ex+107539, b)
	a = m.M
	l4 = m.G5
	c5 = l4
	c6 = 129
ad:
	eQ = c5
	eR = c6
	eS = 0
bN:
	af = 0
	cM = eQ
	cN = eR
	cO = eS
	cP = af
	cQ = af
	cR = af
	cS = af
	cT = af
	cU = af
	cV = af
	cW = af
q:
	ld = 0
	bV = cM
	bW = cN
	bX = cO
	bY = cP
	bZ = cQ
	b0 = cR
	b1 = cS
	b2 = cT
	b3 = cU
	b4 = cV
	b5 = cW
	b6 = ld
	b7 = ld
k:
	F = bV
	al = bW
	G = 0
	am = bX
	an = bY
	ao = bZ
	ap = b0
	aq = b1
	ar = b2
	as = b3
	at = b4
	au = b5
	H = b6
	I = b7
d:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if cX == 0 {
		goto r
	}
	le = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < le {
		goto r
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = lf
	if lf != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
r:
	if F == 0 {
		goto s
	}
	lg = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < lg {
		goto s
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = lh
	if lh != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
s:
	if G == 0 {
		goto t
	}
	li = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < li {
		goto t
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = lj
	if lj != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
t:
	if H == 0 {
		goto u
	}
	lk = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < lk {
		goto u
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ll
	if ll != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
u:
	if I == 0 {
		goto v
	}
	lm = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < lm {
		goto v
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ln
	if ln != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
v:
	lo = m.G1
	Fn8167(m, lo+69637, al, lo+1010)
	a = m.M
	eg = 0
	a3 = am
	a4 = an
	a5 = ao
	a6 = ap
	a7 = aq
	a8 = ar
	a9 = as
	ba = at
	bb = au
ae:
	if a3 == 0 {
		goto w
	}
	lp = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < lp {
		goto w
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = lq
	if lq != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
w:
	if a6 == 0 {
		goto x
	}
	lr = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < lr {
		goto x
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = ls
	if ls != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
x:
	if a7 == 0 {
		goto y
	}
	lt = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < lt {
		goto y
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = lu
	if lu != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
y:
	if a8 == 0 {
		goto z
	}
	lv = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < lv {
		goto z
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = lw
	if lw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
z:
	if a9 == 0 {
		goto A
	}
	lx = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < lx {
		goto A
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ly
	if ly != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
A:
	if ba == 0 {
		goto B
	}
	lz = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < lz {
		goto B
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = lA
	if lA != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
B:
	if a4 == 0 {
		goto C
	}
	lB = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < lB {
		goto C
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = lC
	if lC != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
C:
	if bb == 0 {
		goto D
	}
	lD = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < lD {
		goto D
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = lE
	if lE != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
D:
	if a5 == 0 {
		goto E
	}
	lF = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < lF {
		goto E
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = lG
	if lG != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
E:
	m.G0 = b + 128
	return eg
af:
	cM = 0
	cN = k3
	cO = k4
	cP = k5
	cQ = k6
	cR = k7
	cS = k8
	cT = k9
	cU = la
	cV = lb
	cW = lc
	goto q
ag:
	k3 = kU
	k4 = kV
	k5 = kW
	k6 = 0
	k7 = kX
	k8 = kY
	k9 = kZ
	la = k0
	lb = k1
	lc = k2
	goto af
F:
	kU = d8
	kV = d9
	kW = ea
	kX = eb
	kY = ec
	kZ = ed
	k0 = ee
	k1 = ef
	k2 = 0
	goto ag
ah:
	d8 = kN
	d9 = kO
	ea = 0
	eb = kP
	ec = kQ
	ed = kR
	ee = kS
	ef = kT
	goto F
ai:
	kN = kH
	kO = kI
	kP = kJ
	kQ = kK
	kR = kL
	kS = kM
	kT = 0
	goto ah
aj:
	kH = kC
	kI = kD
	kJ = kE
	kK = kF
	kL = kG
	kM = 0
	goto ai
j:
	cL = 0
	kC = cK
	kD = cL
	kE = cL
	kF = cL
	kG = cL
	goto aj
ak:
	cK = 129
	goto j
al:
	aH = 0
	eg = kB
	a3 = ae
	a4 = aH
	a5 = 0
	a6 = aH
	a7 = aH
	a8 = aH
	a9 = aH
	ba = aH
	bb = aH
	goto ae
e:
	ky = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ky {
		goto am
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = kz
	if kz != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
am:
	kA = 0
	F = kA
	al = aU
	G = aV
	am = aW
	an = aS
	ao = kA
	ap = a2
	aq = aX
	ar = aT
	as = aY
	at = aZ
	au = 0
	H = a0
	I = a1
	goto d
l:
	bU = 0
	aS = bU
	aT = cD
	ak = cE
	aU = cF
	aV = bU
	aW = cG
	aX = cH
	aY = cI
	aZ = bU
	a0 = bU
	a1 = bU
	a2 = cJ
	goto e
an:
	d7 = 0
	cD = d7
	cE = ku
	cF = kv
	cG = kw
	cH = d7
	cI = d7
	cJ = kx
	goto l
ao:
	kf = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < kf {
		goto ap
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = kg
	if kg != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ap:
	d6 = 0
	ae = d6
G:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = P
	pN = Fn8440(m, aG, kd, b+120, P, b+124, ke)
	a = m.M
	switch pN + 1 {
	case 0:
		aS = P
		aT = P
		ak = aG
		aU = 129
		aV = P
		aW = ae
		aX = P
		aY = P
		aZ = P
		a0 = P
		a1 = P
		a2 = d6
		goto e
	case 1:
		goto bO
	default:
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ae == 0 {
		goto H
	}
	kh = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < kh {
		goto H
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ki
	if ki != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
H:
	kj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < kj {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = kj + 1
bP:
	kk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = kk
	pO = m.G1
	pP = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Q
	bT = m.Env.PyObject_VectorcallMethod(m, pP, b+96, int32(-2147483647), kk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bT
	kl = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < kl {
		goto aq
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = km
	if km != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aq:
	if bT != 0 {
		goto bQ
	}
	ku = aG
	kv = 130
	kw = Q
	kx = d6
	goto an
ar:
	aG = av
	kd = 0
	ke = eD
	goto ao
as:
	cK = 132
	goto j
bR:
	eT = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eT {
		goto at
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eU
	if eU != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
at:
	mk = *(*int32)(unsafe.Add(a, uint32(S)+4))
	ml = m.G32
	if mk == ml {
		goto bS
	}
	eZ = 0
	e0 = b + 100
	bf = S
	e1 = -2147483647
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eZ
	e2 = 0
	k = Fn8160(m, bf, e0, e1, e2)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if cc == e2 {
		goto I
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < e3 {
		goto I
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = e4
	if e4 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
I:
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < e6 {
		goto au
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = e7
	if e7 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
au:
	u = 0
	if k == u {
		F = u
		al = eP
		G = u
		am = e5
		an = u
		ao = u
		ap = u
		aq = u
		ar = u
		as = u
		at = u
		au = u
		H = u
		I = u
		goto d
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	mm = m.G13
	if e8 == mm {
		goto bU
	}
	mn = m.G11
	if e8 != mn {
		goto bV
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if e9 != 3 {
		bh = e9
		goto av
	}
	fa = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(fa)))
	fb = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < fb {
		c8 = fa
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = fb + 1
	mo = *(*int32)(unsafe.Add(a, uint32(k)+12))
	c8 = mo
bW:
	bg = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fc {
		fd = c8
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = fc + 1
	mp = *(*int32)(unsafe.Add(a, uint32(k)+12))
	fd = mp
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bg
	c9 = *(*int32)(unsafe.Add(a, uint32(fd)+8))
	fe = *(*int32)(unsafe.Add(a, uint32(c9)))
	if fe <= 1073741823 {
		dc = c9
		fm = fe
		fn = bg
		fo = cd
		goto aw
	}
	bj = c9
	bk = bg
	bl = cd
ax:
	fp = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fp {
		c = bj
		d = bk
		f = bl
		goto m
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fq
	if fq == 0 {
		fw = bj
		fx = k
		fy = bk
		fz = bl
		goto ay
	}
	c = bj
	d = bk
	f = bl
m:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	mD = m.G26
	if c == mD {
		goto az
	}
	mE = m.G14
	if c == mE {
		goto az
	}
	mF = m.G5
	if c != mF {
		goto bY
	}
az:
	mG = m.G26
	fC = base.B2i32(c == mG)
bZ:
	if fC == 0 {
		goto b0
	}
	fD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fD
	fE = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[167])))
	dd = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[170])))
	mI = *(*int32)(unsafe.Add(a, uint32(dd)+12))
	bp = m.Env.X_PyDict_GetItem_KnownHash(m, mH, dd, mI)
	a = m.M
	if bp == fD {
		goto b1
	}
	fF = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fF {
		T = bp
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = fF + 1
	T = bp
aA:
	mM = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[171])))
	mN = *(*int32)(unsafe.Add(a, uint32(T)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(mN)+72))
	if fJ == 0 {
		goto b2
	}
	mO = m.T0[fJ].(func(*base.Module, int32, int32) int32)(m, T, fI)
	a = m.M
	C = mO
b3:
	cg = 133
	fK = 0
	if C != 0 {
		goto b4
	}
	fL = 0
	h1 = cg
	h2 = T
	h3 = fK
	h4 = fL
	h5 = fL
b5:
	aO = 0
	F = aO
	al = h1
	G = h2
	am = h3
	an = aO
	ao = aO
	ap = f
	aq = d
	ar = c
	as = h4
	at = h5
	au = aO
	H = aO
	I = aO
	goto d
bG:
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eI
	eJ = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[167])))
	c4 = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[172])))
	mc = *(*int32)(unsafe.Add(a, uint32(c4)+12))
	be = m.Env.X_PyDict_GetItem_KnownHash(m, mb, c4, mc)
	a = m.M
	if be == eI {
		goto b6
	}
	eK = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < eK {
		R = be
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = eK + 1
	R = be
aB:
	mg = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[173])))
	mh = *(*int32)(unsafe.Add(a, uint32(R)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(mh)+72))
	if eO == 0 {
		goto b7
	}
	mi = m.T0[eO].(func(*base.Module, int32, int32) int32)(m, R, eN)
	a = m.M
	S = mi
b8:
	eP = 132
	if S != 0 {
		goto bR
	}
	c5 = R
	c6 = eP
	goto ad
bH:
	lQ = m.Env.PyObject_GetAttr(m, l0, eh)
	a = m.M
	B = lQ
	goto bI
bK:
	cY = em + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cY
	if cY == 0 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	eo = cY
ca:
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ep
	if ep != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto p
b9:
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	en = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < en {
		goto p
	}
	eo = en
	goto ca
bL:
	ev = m.Env.PyErr_Occurred(m)
	a = m.M
	if ev == 0 {
		goto cb
	}
	lV = m.G20
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	lX = m.Env.PyErr_GivenExceptionMatches(m, ev, lW)
	a = m.M
	if lX == 0 {
		goto ak
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cb:
	ew = Fn8170(m, cZ)
	a = m.M
	if ew == 0 {
		goto ak
	}
	n = ew
	goto ac
bM:
	ey = *(*int32)(unsafe.Add(a, uint32(n)+4))
	l5 = m.G9
	l6 = m.G1
	if ey == l5 {
		goto cc
	}
	ez = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[174])))
	l7 = m.G10
	if ey != l7 {
		goto cd
	}
cc:
	eA = m.Env.PyDict_Size(m, n)
	a = m.M
	eB = *(*int32)(unsafe.Add(a, uint32(n)))
	if eB <= 1073741823 {
		goto ce
	}
	bd = n
	c2 = eA
	c3 = 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bd
	if bd != 0 {
		aG = bd
		kd = c2
		ke = c3
		goto ao
	}
	c5 = n
	c6 = 129
	goto ad
cd:
	if ez == 0 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = n
	eD = 0
	av = m.Env.PyObject_VectorcallMethod(m, ez, b+96, int32(-2147483647), eD)
	a = m.M
	if av != 0 {
		goto cg
	}
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eE
	eQ = n
	eR = 129
	eS = eE
	goto bN
ce:
	eC = 1
	*(*int32)(unsafe.Add(a, uint32(n))) = eB + eC
	bd = n
	c2 = eA
	c3 = eC
	goto aC
n:
	bd = b9
	c2 = ca
	c3 = 0
	goto aC
cf:
	ma = m.Env.PyObject_GetIter(m, n)
	a = m.M
	b9 = ma
	ca = 0
	goto n
cg:
	eF = *(*int32)(unsafe.Add(a, uint32(av)+4))
	l8 = m.G13
	if eF == l8 {
		goto ar
	}
	l9 = m.G11
	if eF == l9 {
		goto ar
	}
	c0 = m.Env.PyObject_GetIter(m, av)
	a = m.M
	c1 = 0
	eG = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eG {
		b9 = c0
		ca = c1
		goto n
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = eH
	if eH != 0 {
		b9 = c0
		ca = c1
		goto n
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	b9 = c0
	ca = c1
	goto n
b6:
	eL = m.Env.PyErr_Occurred(m)
	a = m.M
	if eL == 0 {
		goto ch
	}
	md = m.G20
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	mf = m.Env.PyErr_GivenExceptionMatches(m, eL, me)
	a = m.M
	if mf == 0 {
		goto as
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ch:
	eM = Fn8170(m, c4)
	a = m.M
	if eM == 0 {
		goto as
	}
	R = eM
	goto aB
b7:
	mj = m.Env.PyObject_GetAttr(m, R, eN)
	a = m.M
	S = mj
	goto b8
bS:
	cb = *(*int32)(unsafe.Add(a, uint32(S)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cb
	c7 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	eV = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < eV {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = eV + 1
ci:
	eW = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < eW {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = eW + 1
cj:
	eX = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eX {
		goto aD
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eY
	if eY != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aD:
	eZ = cb
	e0 = b + 96
	bf = c7
	e1 = 2
	goto bT
J:
	ku = k
	kv = d4
	kw = d5
	kx = 0
	goto an
aE:
	F = j1
	al = j2
	G = bm
	am = j3
	an = j4
	ao = j5
	ap = j6
	aq = j7
	ar = j8
	as = j9
	at = ka
	au = kb
	H = kc
	I = 0
	goto d
K:
	jZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < jZ {
		goto aF
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = j0
	if j0 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aF:
	pI = Fn8439(m)
	a = m.M
	if pI != 0 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d3
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d2
	pJ = m.G1
	pK = m.G34
	pL = *(*int32)(unsafe.Add(a, uint32(pK)))
	pM = m.Env.PyErr_Format(m, pL, pJ+56102, b+80)
	a = m.M
ck:
	O = 0
	j1 = O
	j2 = 132
	j3 = 0
	j4 = O
	j5 = O
	j6 = O
	j7 = O
	j8 = O
	j9 = O
	ka = O
	kb = O
	kc = O
	goto aE
ay:
	m.Env.X_Py_Dealloc(m, fx)
	a = m.M
	c = fw
	d = fy
	f = fz
	goto m
cl:
	fr = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fr {
		goto aG
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fs
	if fs != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aG:
	mx = m.G1
	my = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(my)+112))
	bm = m.T0[cf].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if bm != 0 {
		goto cm
	}
	d2 = mx + 29282
	d3 = 0
	goto K
aH:
	d4 = 132
	d5 = 0
	goto J
bV:
	v = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if v != 0 {
		goto cl
	}
	goto aH
aw:
	*(*int32)(unsafe.Add(a, uint32(dc))) = fm + 1
	bj = dc
	bk = fn
	bl = fo
	goto ax
cn:
	ce = *(*int32)(unsafe.Add(a, uint32(k)+16))
	fj = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < fj {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = fj + 1
co:
	bi = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bi
	fk = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fk {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = fk + 1
cp:
	db = *(*int32)(unsafe.Add(a, uint32(k)+24))
	fl = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741824 <= fl {
		bj = db
		bk = bi
		bl = ce
		goto ax
	}
	dc = db
	fm = fl
	fn = bi
	fo = ce
	goto aw
av:
	if bh < 4 {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 3
	mq = m.G1
	mr = m.G34
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	mt = m.Env.PyErr_Format(m, ms, mq+107363, b+48)
	a = m.M
	goto aH
bU:
	ff = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if ff == 3 {
		goto cn
	}
	bh = ff
	goto av
cq:
	da = 0
	fg = 132
	if bh < da {
		d4 = fg
		d5 = da
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bh
	fh = m.G1
	if bh == 1 {
		goto cr
	}
	fi = 29282
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fh + fi
	mu = m.G34
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	mw = m.Env.PyErr_Format(m, mv, fh+56102, b+64)
	a = m.M
	d4 = fg
	d5 = da
	goto J
cr:
	fi = 107899
	goto cs
cm:
	bn = m.T0[cf].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bn
	mz = m.G1
	if bn == 0 {
		d2 = mz + 107899
		d3 = 1
		goto K
	}
	mA = m.G1
	bo = m.T0[cf].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if bo == 0 {
		d2 = mA + 29282
		d3 = 2
		goto K
	}
	ft = 0
	mB = m.T0[cf].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	mC = Fn8436(m, mB, 3)
	a = m.M
	if !(ft <= mC) {
		ag = 0
		j1 = bo
		j2 = 132
		j3 = ft
		j4 = ag
		j5 = ag
		j6 = ag
		j7 = ag
		j8 = ag
		j9 = ag
		ka = ag
		kb = ag
		kc = v
		goto aE
	}
	fu = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fu {
		c = bo
		d = bn
		f = bm
		goto m
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fv
	if fv != 0 {
		c = bo
		d = bn
		f = bm
		goto m
	}
	fw = bo
	fx = v
	fy = bn
	fz = bm
	goto ay
L:
	kC = d0
	kD = d1
	kE = f
	kF = d
	kG = c
	goto aj
bY:
	fA = 0
	fB = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if fA <= fB {
		fC = fB
		goto bZ
	}
	d0 = 133
	d1 = fA
	goto L
aI:
	d0 = 133
	d1 = 0
	goto L
o:
	aF = 0
	F = aF
	al = cg
	G = aw
	am = fK
	an = aF
	ao = aF
	ap = f
	aq = d
	ar = c
	as = aF
	at = aF
	au = aF
	H = C
	I = aF
	goto d
c:
	kN = L
	kO = N
	kP = f
	kQ = d
	kR = c
	kS = e
	kT = i
	goto ah
aJ:
	L = 136
	N = dk
	goto c
f:
	aS = h
	aT = c
	ak = w
	aU = 137
	aV = 0
	aW = bR
	aX = d
	aY = e
	aZ = i
	a0 = w
	a1 = bS
	a2 = f
	goto e
b:
	d8 = y
	d9 = z
	ea = x
	eb = f
	ec = d
	ed = c
	ee = e
	ef = i
	goto F
aK:
	jY = 0
	aS = jV
	aT = c
	ak = dZ
	aU = jW
	aV = jY
	aW = jX
	aX = d
	aY = e
	aZ = i
	a0 = jY
	a1 = dZ
	a2 = f
	goto e
M:
	kU = dX
	kV = dY
	kW = h
	kX = f
	kY = d
	kZ = c
	k0 = e
	k1 = i
	k2 = o
	goto ag
aL:
	L = 142
	N = cp
	goto c
aM:
	L = jU
	N = 0
	goto c
aN:
	d8 = jS
	d9 = l
	ea = jT
	eb = f
	ec = d
	ed = c
	ee = e
	ef = i
	goto F
a:
	jO = m.G5
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	if 1073741823 < jP {
		jR = jO
		goto ct
	}
	jQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(jQ))) = jP + 1
	jR = jQ
ct:
	eg = jR
	a3 = r
	a4 = q
	a5 = s
	a6 = f
	a7 = d
	a8 = c
	a9 = e
	ba = i
	bb = t
	goto ae
aO:
	dW = 0
	q = dW
	r = l
	s = dW
	t = dW
	goto a
g:
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
	q = bM
	r = bO
	s = bP
	t = bQ
	goto a
aP:
	jD = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < jD {
		goto aQ
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = jE
	if jE != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aQ:
	if jC != 0 {
		goto aO
	}
	jF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < jF {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = jF + 1
cu:
	jG = 144
	aE = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aE != 0 {
		goto cv
	}
	bL = 0
	bV = bL
	bW = jG
	bX = l
	bY = bL
	bZ = bL
	b0 = f
	b1 = d
	b2 = c
	b3 = e
	b4 = i
	b5 = bL
	b6 = bL
	b7 = l
	goto k
N:
	aS = g
	aT = c
	ak = E
	aU = 150
	aV = E
	aW = dT
	aX = d
	aY = e
	aZ = i
	a0 = dU
	a1 = dV
	a2 = f
	goto e
O:
	dT = dS
	dU = 0
	dV = K
	goto N
aR:
	dR = 0
	q = g
	r = dR
	s = dR
	t = dR
	goto a
aS:
	pB = *(*int32)(unsafe.Add(a, uint32(gq)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = pB
	pC = m.G1
	pD = m.G16
	pE = *(*int32)(unsafe.Add(a, uint32(pD)))
	pF = m.Env.PyErr_Format(m, pE, pC+72199, b+16)
	a = m.M
	cD = c
	cE = U
	cF = 134
	cG = 0
	cH = d
	cI = e
	cJ = f
	goto l
cw:
	bD = 0
	oJ = m.G1
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[175])))
	iq = Fn8437(m, f, oK)
	a = m.M
	if bD <= iq {
		goto cx
	}
	L = 145
	N = bD
	goto c
cy:
	h6 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < h6 {
		goto aT
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = h7
	if h7 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aT:
	oA = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	oB = m.G32
	if oA == oB {
		goto cz
	}
	bC = aa
	aP = 0
	ic = b + 100
	id = -2147483646
cA:
	oC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = oC
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aP
	ie = 0
	l = Fn8160(m, bC, ic, id, ie)
	a = m.M
	if aP == ie {
		goto P
	}
	ig = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ig {
		goto P
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ih
	if ih != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
P:
	ii = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < ii {
		goto aU
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = ij
	if ij != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
aU:
	if l == 0 {
		jU = h0
		goto aM
	}
	ik = m.G5
	if l != ik {
		goto cB
	}
	dE = 0
	q = dE
	r = ik
	s = dE
	t = dE
	goto a
Q:
	gq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	di = *(*int32)(unsafe.Add(a, uint32(gq)+56))
	if di == 0 {
		goto aS
	}
	nn = *(*int32)(unsafe.Add(a, uint32(di)+4))
	if nn == 0 {
		goto aS
	}
	gr = 134
	dj = 0
	gs = m.G5
	bu = m.Env.PySlice_New(m, U, gs, gs)
	a = m.M
	if bu == dj {
		cD = c
		cE = U
		cF = gr
		cG = dj
		cH = d
		cI = e
		cJ = f
		goto l
	}
	no = *(*int32)(unsafe.Add(a, uint32(di)+4))
	i = m.T0[no].(func(*base.Module, int32, int32) int32)(m, l1, bu)
	a = m.M
	gt = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < gt {
		goto aV
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = gu
	if gu != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
aV:
	if i == 0 {
		cD = c
		cE = U
		cF = gr
		cG = dj
		cH = d
		cI = e
		cJ = f
		goto l
	}
	gv = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gv {
		goto aW
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gw
	if gw != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aW:
	dk = 0
	np = m.G1
	nq = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[176])))
	gx = Fn8437(m, f, nq)
	a = m.M
	if dk <= gx {
		goto cC
	}
	L = 135
	N = dk
	goto c
h:
	if aL != 0 {
		U = aL
		goto Q
	}
	kH = 134
	kI = 0
	kJ = f
	kK = d
	kL = c
	kM = e
	goto ai
cD:
	gn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if gl != 0 {
		goto cE
	}
	gp = gn
cF:
	nm = m.Env.PyLong_FromLong(m, gp+9)
	a = m.M
	aL = nm
	goto h
aX:
	nh = *(*int32)(unsafe.Add(a, uint32(fX)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = nh
	ni = m.G1
	nj = m.G16
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	nl = m.Env.PyErr_Format(m, nk, ni+72199, b+32)
	a = m.M
	goto o
R:
	gj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m7 = m.G27
	m8 = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[177])))
	if gj != m7 {
		goto cG
	}
	dh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dh&1 == 0 {
		goto cH
	}
	gk = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gk {
		U = aK
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = gk + 1
	U = aK
	goto Q
S:
	fX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	df = *(*int32)(unsafe.Add(a, uint32(fX)+56))
	if df == 0 {
		goto aX
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(df)+4))
	if m1 == 0 {
		goto aX
	}
	bq = m.Env.PyLong_FromSsize_t(m, int32(9))
	a = m.M
	if bq == 0 {
		goto o
	}
	m2 = m.G5
	br = m.Env.PySlice_New(m, bq, aw, m2)
	a = m.M
	fY = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fY {
		goto aY
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = fZ
	if fZ != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
aY:
	if br == 0 {
		goto o
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(df)+4))
	bs = m.T0[m3].(func(*base.Module, int32, int32) int32)(m, l1, br)
	a = m.M
	f0 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < f0 {
		goto aZ
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = f1
	if f1 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aZ:
	if bs == 0 {
		goto o
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < f2 {
		goto a0
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = f3
	if f3 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
a0:
	m4 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	m5 = m.G32
	if m4 == m5 {
		goto cI
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	f8 = m6
	f9 = b + 100
	ga = -2147483647
	bt = C
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f8
	gb = 0
	gc = Fn8160(m, bt, f9, ga, gb)
	a = m.M
	ci = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ci == gb {
		goto T
	}
	gd = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < gd {
		goto T
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = ge
	if ge != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	gf = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gf {
		goto a1
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = gg
	if gg != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
a1:
	gh = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < gh {
		goto a2
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = gi
	if gi != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
a2:
	if gc != 0 {
		e = gc
		goto R
	}
	d0 = cg
	d1 = 0
	goto L
i:
	if aJ != 0 {
		aw = aJ
		goto S
	}
	ah = 0
	bV = ah
	bW = cg
	bX = ah
	bY = ah
	bZ = ah
	b0 = f
	b1 = d
	b2 = c
	b3 = ah
	b4 = ah
	b5 = ah
	b6 = C
	b7 = ah
	goto k
cK:
	fV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if fQ != 0 {
		goto cL
	}
	fW = fV
cM:
	m0 = m.Env.PyLong_FromLong(m, fW+9)
	a = m.M
	aJ = m0
	goto i
b0:
	fS = m.G5
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < fT {
		e = fS
		goto R
	}
	fU = m.G5
	*(*int32)(unsafe.Add(a, uint32(fU))) = fT + 1
	e = fU
	goto R
b1:
	fG = m.Env.PyErr_Occurred(m)
	a = m.M
	if fG == 0 {
		goto cN
	}
	mJ = m.G20
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)))
	mL = m.Env.PyErr_GivenExceptionMatches(m, fG, mK)
	a = m.M
	if mL == 0 {
		goto aI
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cN:
	fH = Fn8170(m, dd)
	a = m.M
	if fH == 0 {
		goto aI
	}
	T = fH
	goto aA
b2:
	mP = m.Env.PyObject_GetAttr(m, T, fI)
	a = m.M
	C = mP
	goto b3
b4:
	fM = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fM {
		goto a3
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fN
	if fN != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
a3:
	fO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mQ = m.G27
	mR = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[177])))
	if fO != mQ {
		goto cO
	}
	de = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if de&1 == 0 {
		goto cP
	}
	fP = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fP {
		aw = aI
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = fP + 1
	aw = aI
	goto S
cO:
	mX = m.G25
	if fO != mX {
		goto cQ
	}
	pU = *(*float64)(unsafe.Add(a, uint32(c)+8))
	mY = m.Env.PyFloat_FromDouble(m, base.F64_add(pU, float64(9)))
	a = m.M
	aJ = mY
	goto i
cP:
	fQ = de & 2
	fR = int32(uint32(de) >> 3)
	if fR == 1 {
		goto cK
	}
	if fR != 2 {
		goto cR
	}
	pQ = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	pR = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	lH = pQ<<30 | pR
	if fQ != 0 {
		goto cS
	}
	lI = lH
cT:
	mS = m.Env.PyLong_FromLongLong(m, lI+9)
	a = m.M
	aJ = mS
	goto i
cR:
	mT = m.G27
	mU = *(*int32)(unsafe.Add(a, uint32(mT)+48))
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	mW = m.T0[mV].(func(*base.Module, int32, int32) int32)(m, aI, c)
	a = m.M
	aJ = mW
	goto i
cS:
	lI = 0 - lH
	goto cT
cQ:
	mZ = m.Env.PyNumber_Add(m, aI, c)
	a = m.M
	aJ = mZ
	goto i
cL:
	fW = 0 - fV
	goto cM
cI:
	ch = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ch
	dg = *(*int32)(unsafe.Add(a, uint32(C)+8))
	f4 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < f4 {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = f4 + 1
cU:
	f5 = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < f5 {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = f5 + 1
cV:
	f6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < f6 {
		goto a4
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = f7
	if f7 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
a4:
	f8 = ch
	f9 = b + 96
	ga = 2
	bt = dg
	goto cJ
cG:
	ne = m.G25
	if gj != ne {
		goto cW
	}
	pV = *(*float64)(unsafe.Add(a, uint32(c)+8))
	nf = m.Env.PyFloat_FromDouble(m, base.F64_add(pV, float64(9)))
	a = m.M
	aL = nf
	goto h
cH:
	gl = dh & 2
	gm = int32(uint32(dh) >> 3)
	if gm == 1 {
		goto cD
	}
	if gm != 2 {
		goto cX
	}
	pS = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	pT = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	lJ = pS<<30 | pT
	if gl != 0 {
		goto cY
	}
	lK = lJ
cZ:
	m9 = m.Env.PyLong_FromLongLong(m, lK+9)
	a = m.M
	aL = m9
	goto h
cX:
	na = m.G27
	nb = *(*int32)(unsafe.Add(a, uint32(na)+48))
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	nd = m.T0[nc].(func(*base.Module, int32, int32) int32)(m, aK, c)
	a = m.M
	aL = nd
	goto h
cY:
	lK = 0 - lJ
	goto cZ
cW:
	ng = m.Env.PyNumber_Add(m, aK, c)
	a = m.M
	aL = ng
	goto h
cE:
	gp = 0 - gn
	goto cF
cC:
	if gx == 0 {
		goto c0
	}
	gy = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[167])))
	dl = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[178])))
	ns = *(*int32)(unsafe.Add(a, uint32(dl)+12))
	bv = m.Env.X_PyDict_GetItem_KnownHash(m, nr, dl, ns)
	a = m.M
	if bv == 0 {
		goto c1
	}
	gz = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < gz {
		V = bv
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = gz + 1
	V = bv
a5:
	nw = *(*int32)(unsafe.Add(a, uint32(V)+4))
	nx = m.G32
	if nw == nx {
		goto c2
	}
	bw = V
	aM = 0
	gG = b + 100
	gH = -2147483648
c3:
	do = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = do
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aM
	h = Fn8160(m, bw, gG, gH, do)
	a = m.M
	if aM == do {
		goto U
	}
	gI = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gI {
		goto U
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gJ
	if gJ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
U:
	gK = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gK {
		goto a6
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = gL
	if gL != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
a6:
	dp = 136
	dq = 0
	if h == dq {
		L = dp
		N = dq
		goto c
	}
	ny = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[179])))
	nz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gN = *(*int32)(unsafe.Add(a, uint32(nz)+72))
	if gN == 0 {
		goto c4
	}
	nA = m.T0[gN].(func(*base.Module, int32, int32) int32)(m, l0, gM)
	a = m.M
	ax = nA
c5:
	if ax != 0 {
		goto c6
	}
	dr = 0
	cM = h
	cN = dp
	cO = dq
	cP = dr
	cQ = dr
	cR = f
	cS = d
	cT = c
	cU = e
	cV = i
	cW = dr
	goto q
c0:
	cp = 0
	op = m.G1
	oq = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[180])))
	hT = Fn8437(m, f, oq)
	a = m.M
	if cp <= hT {
		goto c7
	}
	L = 141
	N = cp
	goto c
c1:
	gA = m.Env.PyErr_Occurred(m)
	a = m.M
	if gA == 0 {
		goto c8
	}
	nt = m.G20
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	nv = m.Env.PyErr_GivenExceptionMatches(m, gA, nu)
	a = m.M
	if nv == 0 {
		goto aJ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c8:
	gB = Fn8170(m, dl)
	a = m.M
	if gB == 0 {
		goto aJ
	}
	V = gB
	goto a5
c2:
	dm = *(*int32)(unsafe.Add(a, uint32(V)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(V)+12))
	gC = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < gC {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(dn))) = gC + 1
c9:
	gD = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < gD {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = gD + 1
da:
	gE = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gE {
		goto a7
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gF
	if gF != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
a7:
	bw = dm
	aM = dn
	gG = b + 96
	gH = 1
	goto c3
c4:
	nB = m.Env.PyObject_GetAttr(m, l0, gM)
	a = m.M
	ax = nB
	goto c5
c6:
	gO = 0
	nC = m.Env.PyObject_SetItem(m, ax, d, h)
	a = m.M
	if !(gO <= nC) {
		cj = 0
		bV = h
		bW = dp
		bX = gO
		bY = cj
		bZ = cj
		b0 = f
		b1 = d
		b2 = c
		b3 = e
		b4 = i
		b5 = cj
		b6 = ax
		b7 = cj
		goto k
	}
	gP = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gP {
		goto a8
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gQ
	if gQ != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
a8:
	bx = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bx {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bx + 1
	if bx == 1073741823 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bx
	if bx != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
V:
	nD = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[181])))
	nE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gS = *(*int32)(unsafe.Add(a, uint32(nE)+72))
	if gS == 0 {
		goto db
	}
	nF = m.T0[gS].(func(*base.Module, int32, int32) int32)(m, h, gR)
	a = m.M
	w = nF
dc:
	if w != 0 {
		goto dd
	}
	x = h
	y = 137
	z = 0
	goto b
db:
	nG = m.Env.PyObject_GetAttr(m, h, gR)
	a = m.M
	w = nG
	goto dc
dd:
	gT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gT {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = gT + 1
de:
	A = m.Env.PyDict_New(m)
	a = m.M
	if A == 0 {
		gU = 0
		bR = gU
		bS = gU
		goto f
	}
	gV = 0
	gW = m.G1
	nH = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[182])))
	nI = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[183])))
	nJ = m.Env.PyDict_SetItem(m, A, nH, nI)
	a = m.M
	if nJ < gV {
		bR = gV
		bS = A
		goto f
	}
	ds = 0
	nK = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[184])))
	nM = m.Env.PyDict_SetItem(m, A, nL, i)
	a = m.M
	if nM < ds {
		bR = ds
		bS = A
		goto f
	}
	gX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	nN = m.G9
	nO = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[185])))
	if gX == nN {
		goto df
	}
	nP = m.G10
	if gX != nP {
		goto dg
	}
df:
	nQ = Fn8438(m, e, gY)
	a = m.M
	ay = nQ
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ay
	if ay == 0 {
		bR = ds
		bS = A
		goto f
	}
	gZ = 0
	nS = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[186])))
	nU = m.Env.PyDict_SetItem(m, A, nT, ay)
	a = m.M
	if nU < gZ {
		bR = gZ
		bS = A
		goto f
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < g0 {
		goto a9
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = g1
	if g1 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
a9:
	g2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g2
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A
	nV = m.G1
	nW = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = w
	ck = m.Env.PyObject_VectorcallMethod(m, nW, b+96, int32(-2147483646), g2)
	a = m.M
	g3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < g3 {
		goto ba
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = g4
	if g4 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ba:
	g5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < g5 {
		goto bb
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = g6
	if g6 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bb:
	g7 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < g7 {
		goto bc
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = g8
	if g8 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bc:
	dt = 0
	if ck != 0 {
		goto di
	}
	x = h
	y = 137
	z = dt
	goto b
dg:
	nR = m.Env.PyObject_GetItem(m, e, gY)
	a = m.M
	ay = nR
	goto dh
di:
	g9 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < g9 {
		goto bd
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = ha
	if ha != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
bd:
	nX = m.G1
	nY = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[188])))
	ai = Fn8159(m, nY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ai
	du = 138
	if ai == 0 {
		x = h
		y = du
		z = dt
		goto b
	}
	nZ = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[189])))
	n0 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	hc = *(*int32)(unsafe.Add(a, uint32(n0)+72))
	if hc == 0 {
		goto dj
	}
	n1 = m.T0[hc].(func(*base.Module, int32, int32) int32)(m, ai, hb)
	a = m.M
	W = n1
dk:
	if W == 0 {
		x = h
		y = du
		z = dt
		goto b
	}
	hd = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hd {
		goto be
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = he
	if he != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
be:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	n3 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	n4 = m.G32
	if n3 == n4 {
		goto dl
	}
	by = W
	dx = 0
	hj = b + 100
	hk = -2147483648
dm:
	hl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hl
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dx
	X = Fn8160(m, by, hj, hk, hl)
	a = m.M
	Fn8127(m, dx)
	a = m.M
	hm = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < hm {
		goto bf
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = hn
	if hn != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
bf:
	if X != 0 {
		goto dn
	}
	x = h
	y = du
	z = 0
	goto b
dj:
	n2 = m.Env.PyObject_GetAttr(m, ai, hb)
	a = m.M
	W = n2
	goto dk
dl:
	dv = *(*int32)(unsafe.Add(a, uint32(W)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(W)+12))
	hf = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < hf {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = hf + 1
do:
	hg = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < hg {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = hg + 1
dp:
	hh = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hh {
		goto bg
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = hi
	if hi != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bg:
	by = dv
	dx = dw
	hj = b + 96
	hk = 1
	goto dm
dn:
	ho = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ho {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ho + 1
dq:
	hp = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hp {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = hp + 1
dr:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l0
	hq = 0
	n5 = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[190])))
	bz = m.Env.PyObject_VectorcallMethod(m, n6, b+96, int32(-2147483644), hq)
	a = m.M
	Fn8127(m, l0)
	a = m.M
	if bz == 0 {
		jV = h
		jW = 138
		jX = hq
		dZ = X
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = X
	n7 = m.G1
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bz
	o = m.Env.PyObject_VectorcallMethod(m, n8, b+96, int32(-2147483646), int32(0))
	a = m.M
	Fn8127(m, X)
	a = m.M
	hr = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < hr {
		goto bh
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = hs
	if hs != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
bh:
	ht = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ht {
		goto bi
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hu
	if hu != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bi:
	hv = 0
	if o == 0 {
		x = h
		y = 138
		z = hv
		goto b
	}
	n9 = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[192])))
	oa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hx = *(*int32)(unsafe.Add(a, uint32(oa)+72))
	if hx == 0 {
		goto ds
	}
	ob = m.T0[hx].(func(*base.Module, int32, int32) int32)(m, l0, hw)
	a = m.M
	D = ob
dt:
	hy = 139
	if D == 0 {
		dX = hy
		dY = hv
		goto M
	}
	hz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hz {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = hz + 1
du:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = o
	od = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	cl = 0
	cm = m.Env.PyObject_VectorcallMethod(m, oe, b+96, int32(-2147483646), cl)
	a = m.M
	hA = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hA {
		goto W
	}
	dy = hA + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dy
	if dy != 0 {
		hC = dy
		goto dv
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	hB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hB {
		goto W
	}
	hC = hB
dv:
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hD
	if hD != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
W:
	if cm == 0 {
		dX = hy
		dY = cl
		goto M
	}
	hE = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < hE {
		goto bj
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = hF
	if hF != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
bj:
	hG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hG {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = hG + 1
dw:
	of = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[192])))
	og = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hI = *(*int32)(unsafe.Add(a, uint32(og)+72))
	if hI == 0 {
		goto dx
	}
	oh = m.T0[hI].(func(*base.Module, int32, int32) int32)(m, l0, hH)
	a = m.M
	Y = oh
dy:
	dz = 140
	if Y != 0 {
		goto dz
	}
	cn = 0
	F = cn
	al = dz
	G = o
	am = cl
	an = h
	ao = cn
	ap = f
	aq = d
	ar = c
	as = e
	at = i
	au = o
	H = cn
	I = cn
	goto d
ds:
	oc = m.Env.PyObject_GetAttr(m, l0, hw)
	a = m.M
	D = oc
	goto dt
dx:
	oi = m.Env.PyObject_GetAttr(m, l0, hH)
	a = m.M
	Y = oi
	goto dy
dz:
	oj = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[194])))
	ok = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	hK = *(*int32)(unsafe.Add(a, uint32(ok)+72))
	if hK == 0 {
		goto dA
	}
	ol = m.T0[hK].(func(*base.Module, int32, int32) int32)(m, Y, hJ)
	a = m.M
	aN = ol
dB:
	if aN != 0 {
		goto dC
	}
	dA = 0
	F = dA
	al = dz
	G = o
	am = cl
	an = h
	ao = dA
	ap = f
	aq = d
	ar = c
	as = e
	at = i
	au = o
	H = dA
	I = Y
	goto d
dA:
	om = m.Env.PyObject_GetAttr(m, Y, hJ)
	a = m.M
	aN = om
	goto dB
dC:
	hL = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hL {
		goto bk
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hM
	if hM != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = o
	on = m.G1
	oo = *(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aN
	hN = 0
	co = m.Env.PyObject_VectorcallMethod(m, oo, b+96, int32(-2147483646), hN)
	a = m.M
	Fn8127(m, o)
	a = m.M
	hO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < hO {
		goto bl
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = hP
	if hP != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bl:
	if co == 0 {
		dX = dz
		dY = hN
		goto M
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(co)))
	if !(hQ <= 1073741823) {
		hR = 0
		q = h
		r = hR
		s = hR
		t = o
		goto a
	}
	hS = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = hS
	bA = 0
	if hS == bA {
		bM = h
		bN = co
		bO = bA
		bP = bA
		bQ = o
		goto g
	}
	q = h
	r = bA
	s = bA
	t = o
	goto a
c7:
	if hT == 0 {
		goto cw
	}
	hU = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[167])))
	dB = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[168])))
	os = *(*int32)(unsafe.Add(a, uint32(dB)+12))
	bB = m.Env.X_PyDict_GetItem_KnownHash(m, or, dB, os)
	a = m.M
	if bB == 0 {
		goto dD
	}
	hV = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < hV {
		Z = bB
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = hV + 1
	Z = bB
bm:
	ow = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[196])))
	ox = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	hZ = *(*int32)(unsafe.Add(a, uint32(ox)+72))
	if hZ == 0 {
		goto dE
	}
	oy = m.T0[hZ].(func(*base.Module, int32, int32) int32)(m, Z, hY)
	a = m.M
	aa = oy
dF:
	h0 = 142
	if aa != 0 {
		goto cy
	}
	h1 = h0
	h2 = Z
	h3 = cp
	h4 = e
	h5 = i
	goto b5
dD:
	hW = m.Env.PyErr_Occurred(m)
	a = m.M
	if hW == 0 {
		goto dG
	}
	ot = m.G20
	ou = *(*int32)(unsafe.Add(a, uint32(ot)))
	ov = m.Env.PyErr_GivenExceptionMatches(m, hW, ou)
	a = m.M
	if ov == 0 {
		goto aL
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dG:
	hX = Fn8170(m, dB)
	a = m.M
	if hX == 0 {
		goto aL
	}
	Z = hX
	goto bm
dE:
	oz = m.Env.PyObject_GetAttr(m, Z, hY)
	a = m.M
	aa = oz
	goto dF
cz:
	dC = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	h8 = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < h8 {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = h8 + 1
dH:
	h9 = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < h9 {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = h9 + 1
dI:
	ia = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ia {
		goto bn
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ib
	if ib != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bn:
	bC = dC
	aP = dD
	ic = b + 96
	id = 3
	goto cA
cB:
	il = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < il {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = il + 1
dJ:
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cq
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l
	oD = m.G1
	oE = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[197])))
	J = m.Env.PyObject_VectorcallMethod(m, oE, b+96, int32(-2147483647), cq)
	a = m.M
	Fn8127(m, l)
	a = m.M
	im = 143
	if J == cq {
		jS = im
		jT = cq
		goto aN
	}
	oF = m.G26
	if J == oF {
		goto bo
	}
	oG = m.G14
	if J == oG {
		goto bo
	}
	oH = m.G5
	if J != oH {
		goto dK
	}
bo:
	oI = m.G26
	jC = base.B2i32(J == oI)
	goto aP
dK:
	in = 0
	io = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	if in <= io {
		jC = io
		goto aP
	}
	ip = 0
	cM = J
	cN = im
	cO = l
	cP = in
	cQ = ip
	cR = f
	cS = d
	cT = c
	cU = e
	cV = i
	cW = ip
	goto q
cx:
	if iq == 0 {
		goto dL
	}
	dF = 146
	oL = m.G1
	oM = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[198])))
	aj = Fn8159(m, oM)
	a = m.M
	if aj == 0 {
		L = dF
		N = bD
		goto c
	}
	oN = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[199])))
	oO = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	is = *(*int32)(unsafe.Add(a, uint32(oO)+72))
	if is == 0 {
		goto dM
	}
	oP = m.T0[is].(func(*base.Module, int32, int32) int32)(m, aj, ir)
	a = m.M
	ab = oP
dN:
	if ab != 0 {
		goto dO
	}
	bE = 0
	bV = bE
	bW = dF
	bX = bD
	bY = bE
	bZ = bE
	b0 = f
	b1 = d
	b2 = c
	b3 = e
	b4 = i
	b5 = bE
	b6 = bE
	b7 = aj
	goto k
dL:
	oV = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[179])))
	oW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iS = *(*int32)(unsafe.Add(a, uint32(oW)+72))
	if iS == 0 {
		goto dP
	}
	oX = m.T0[iS].(func(*base.Module, int32, int32) int32)(m, l0, iR)
	a = m.M
	ac = oX
dQ:
	iT = 148
	if ac == 0 {
		L = iT
		N = bD
		goto c
	}
	iU = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < iU {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = iU + 1
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ac
	iV = 0
	oZ = m.G1
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[199])))
	g = m.Env.PyObject_VectorcallMethod(m, o0, b+96, int32(-2147483646), iV)
	a = m.M
	Fn8127(m, ac)
	a = m.M
	iW = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < iW {
		goto bp
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = iX
	if iX != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bp:
	if g == 0 {
		L = iT
		N = iV
		goto c
	}
	bK = *(*int32)(unsafe.Add(a, uint32(g)))
	if bK < 1073741824 {
		goto dS
	}
	iY = m.G5
	if g != iY {
		goto X
	}
	dM = 0
	q = iY
	r = dM
	s = dM
	t = dM
	goto a
dM:
	oQ = m.Env.PyObject_GetAttr(m, aj, ir)
	a = m.M
	ab = oQ
	goto dN
dO:
	it = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < it {
		goto bq
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = iu
	if iu != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bq:
	oR = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	oS = m.G32
	if oR == oS {
		goto dT
	}
	bF = ab
	dI = 0
	iz = b + 100
	iA = -2147483647
dU:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dI
	j = Fn8160(m, bF, iz, iA, 0)
	a = m.M
	Fn8127(m, dI)
	a = m.M
	iB = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < iB {
		goto br
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = iC
	if iC != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
br:
	if j == 0 {
		jU = dF
		goto aM
	}
	bG = *(*int32)(unsafe.Add(a, uint32(j)))
	if bG < 1073741824 {
		goto dV
	}
	iD = m.G5
	if j != iD {
		goto Y
	}
	cu = iD
	cv = 0
Z:
	iP = 0
	q = iP
	r = iP
	s = cu
	t = cv
	goto a
dT:
	dG = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	dH = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	iv = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < iv {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = iv + 1
dW:
	iw = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < iw {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(dG))) = iw + 1
dX:
	ix = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ix {
		goto bs
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = iy
	if iy != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bs:
	bF = dG
	dI = dH
	iz = b + 96
	iA = 2
	goto dU
dY:
	iQ = iO + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = iQ
	aA = 0
	if iQ == aA {
		bM = aA
		bN = ct
		bO = aA
		bP = j
		bQ = aA
		goto g
	}
	q = aA
	r = aA
	s = j
	t = aA
	goto a
Y:
	oT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	oU = m.G32
	if oT == oU {
		goto dZ
	}
	cr = b + 100
	az = j
	bJ = 0
	cs = -2147483648
aa:
	iL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = iL
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bJ
	ct = Fn8160(m, az, cr, cs, iL)
	a = m.M
	Fn8127(m, bJ)
	a = m.M
	iM = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < iM {
		goto bt
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = iN
	if iN != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bt:
	if ct != 0 {
		goto d0
	}
	dL = 0
	k3 = 147
	k4 = dL
	k5 = dL
	k6 = j
	k7 = f
	k8 = d
	k9 = c
	la = e
	lb = i
	lc = dL
	goto af
dV:
	*(*int32)(unsafe.Add(a, uint32(j))) = bG + 1
	if bG == 1073741823 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bG
	if bG != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	iE = m.G5
	if j == iE {
		cu = iE
		cv = 0
		goto Z
	}
d1:
	iG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < iG {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = iG + 1
	goto Y
bu:
	iF = m.G5
	if j != iF {
		goto d1
	}
	cu = iF
	cv = 0
	goto Z
dZ:
	bH = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(j)+12))
	iH = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < iH {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = iH + 1
d2:
	iI = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < iI {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = iI + 1
d3:
	dJ = 1
	dK = b + 96
	iJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < iJ {
		cr = dK
		az = bH
		bJ = bI
		cs = dJ
		goto aa
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = iK
	if iK != 0 {
		cr = dK
		az = bH
		bJ = bI
		cs = dJ
		goto aa
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	cr = dK
	az = bH
	bJ = bI
	cs = dJ
	goto aa
d0:
	iO = *(*int32)(unsafe.Add(a, uint32(ct)))
	if iO <= 1073741823 {
		goto dY
	}
	cu = j
	cv = 0
	goto Z
dP:
	oY = m.Env.PyObject_GetAttr(m, l0, iR)
	a = m.M
	ac = oY
	goto dQ
X:
	cw = 0
	o1 = m.G1
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[200])))
	i1 = Fn8437(m, f, o2)
	a = m.M
	if cw <= i1 {
		goto d4
	}
	x = g
	y = 149
	z = cw
	goto b
dS:
	*(*int32)(unsafe.Add(a, uint32(g))) = bK + 1
	if bK == 1073741823 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bK
	if bK != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	iZ = m.G5
	if g != iZ {
		goto X
	}
	dN = 0
	q = iZ
	r = dN
	s = dN
	t = dN
	goto a
bv:
	i0 = m.G5
	if g != i0 {
		goto X
	}
	dO = 0
	q = i0
	r = dO
	s = dO
	t = dO
	goto a
d4:
	o3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(o3)+72))
	if i1 == 0 {
		goto d5
	}
	o4 = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[181])))
	if cx == 0 {
		goto d6
	}
	o5 = m.T0[cx].(func(*base.Module, int32, int32) int32)(m, g, i2)
	a = m.M
	E = o5
d7:
	if E != 0 {
		goto d8
	}
	x = g
	y = 150
	z = cw
	goto b
d5:
	pn = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[201])))
	if cx == 0 {
		goto d9
	}
	po = m.T0[cx].(func(*base.Module, int32, int32) int32)(m, g, jh)
	a = m.M
	ad = po
ea:
	ji = 152
	if ad == 0 {
		x = g
		y = ji
		z = cw
		goto b
	}
	jj = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < jj {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = jj + 1
eb:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ad
	pq = m.G1
	pr = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[166])))
	cA = m.Env.PyObject_VectorcallMethod(m, pr, b+96, int32(-2147483647), cz)
	a = m.M
	Fn8127(m, ad)
	a = m.M
	jk = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < jk {
		goto bw
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = jl
	if jl != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bw:
	if cA == 0 {
		x = g
		y = ji
		z = cz
		goto b
	}
	jm = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < jm {
		goto bx
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = jn
	if jn != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
bx:
	ps = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[181])))
	pt = *(*int32)(unsafe.Add(a, uint32(g)+4))
	jp = *(*int32)(unsafe.Add(a, uint32(pt)+72))
	if jp == 0 {
		goto ec
	}
	pu = m.T0[jp].(func(*base.Module, int32, int32) int32)(m, g, jo)
	a = m.M
	p = pu
ed:
	if p != 0 {
		goto ee
	}
	x = g
	y = 153
	z = cz
	goto b
d6:
	o6 = m.Env.PyObject_GetAttr(m, g, i2)
	a = m.M
	E = o6
	goto d7
d8:
	i3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < i3 {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = i3 + 1
ef:
	K = m.Env.PyDict_New(m)
	a = m.M
	if K == 0 {
		dP = 0
		dT = dP
		dU = dP
		dV = dP
		goto N
	}
	i4 = 0
	i5 = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[182])))
	o8 = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[183])))
	o9 = m.Env.PyDict_SetItem(m, K, o7, o8)
	a = m.M
	if o9 < i4 {
		dS = i4
		goto O
	}
	dQ = 0
	pa = m.G1
	pb = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[184])))
	pc = m.Env.PyDict_SetItem(m, K, pb, i)
	a = m.M
	if pc < dQ {
		dS = dQ
		goto O
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	pd = m.G9
	pe = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[185])))
	if i6 == pd {
		goto eg
	}
	pf = m.G10
	if i6 != pf {
		goto eh
	}
eg:
	pg = Fn8438(m, e, i7)
	a = m.M
	aB = pg
ei:
	if aB == 0 {
		dS = dQ
		goto O
	}
	i8 = 0
	pi = m.G1
	pj = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[186])))
	pk = m.Env.PyDict_SetItem(m, K, pj, aB)
	a = m.M
	if pk < i8 {
		dT = i8
		dU = aB
		dV = K
		goto N
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < i9 {
		goto by
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ja
	if ja != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
by:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	pl = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = K
	cy = m.Env.PyObject_VectorcallMethod(m, pm, b+96, int32(-2147483646), int32(0))
	a = m.M
	Fn8127(m, E)
	a = m.M
	jb = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < jb {
		goto bz
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = jc
	if jc != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bz:
	jd = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < jd {
		goto bA
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = je
	if je != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bA:
	if cy != 0 {
		goto ej
	}
	x = g
	y = 150
	z = 0
	goto b
eh:
	ph = m.Env.PyObject_GetItem(m, e, i7)
	a = m.M
	aB = ph
	goto ei
ej:
	jf = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < jf {
		goto aR
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = jg
	aC = 0
	if jg == aC {
		bM = g
		bN = cy
		bO = aC
		bP = aC
		bQ = aC
		goto g
	}
	q = g
	r = aC
	s = aC
	t = aC
	goto a
d9:
	pp = m.Env.PyObject_GetAttr(m, g, jh)
	a = m.M
	ad = pp
	goto ea
ec:
	pv = m.Env.PyObject_GetAttr(m, g, jo)
	a = m.M
	p = pv
	goto ed
ee:
	jq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < jq {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = jq + 1
ek:
	jr = 153
	aD = m.Env.PyDict_New(m)
	a = m.M
	if aD == 0 {
		jV = g
		jW = jr
		jX = 0
		dZ = p
		goto aK
	}
	js = 0
	jt = m.G1
	pw = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[182])))
	px = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[202])))
	py = m.Env.PyDict_SetItem(m, aD, pw, px)
	a = m.M
	if !(js <= py) {
		aS = g
		aT = c
		ak = p
		aU = jr
		aV = aD
		aW = js
		aX = d
		aY = e
		aZ = i
		a0 = 0
		a1 = p
		a2 = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aD
	pz = m.G1
	pA = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = p
	cB = m.Env.PyObject_VectorcallMethod(m, pA, b+96, int32(-2147483646), int32(0))
	a = m.M
	ju = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ju {
		goto bB
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = jv
	if jv != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bB:
	jw = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < jw {
		goto bC
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = jx
	if jx != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bC:
	jy = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < jy {
		goto bD
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = jz
	if jz != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bD:
	if cB == 0 {
		x = g
		y = 153
		z = 0
		goto b
	}
	jA = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < jA {
		goto aR
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = jB
	aQ = 0
	if jB != 0 {
		q = g
		r = aQ
		s = aQ
		t = aQ
		goto a
	}
	bM = g
	bN = cB
	bO = aQ
	bP = aQ
	bQ = aQ
	goto g
cv:
	jH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < jH {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = jH + 1
el:
	*(*int32)(unsafe.Add(a, uint32(aE)+16)) = e
	jI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < jI {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = jI + 1
em:
	*(*int32)(unsafe.Add(a, uint32(aE)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l
	jJ = 0
	pG = m.G1
	pH = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[203])))
	cC = m.Env.PyObject_VectorcallMethod(m, pH, b+96, int32(-2147483646), jJ)
	a = m.M
	Fn8127(m, l)
	a = m.M
	jK = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < jK {
		goto bE
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = jL
	if jL != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
bE:
	if cC == 0 {
		jS = jG
		jT = jJ
		goto aN
	}
	jM = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < jM {
		goto aO
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = jN
	aR = 0
	if jN != 0 {
		q = aR
		r = l
		s = aR
		t = aR
		goto a
	}
	bM = aR
	bN = cC
	bO = l
	bP = aR
	bQ = aR
	goto g
bO:
	kp = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < kp {
		goto bF
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = kq
	if kq != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bF:
	kr = m.G5
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	if 1073741823 < ks {
		kB = kr
		goto al
	}
	kt = m.G5
	*(*int32)(unsafe.Add(a, uint32(kt))) = ks + 1
	kB = kt
	goto al
bQ:
	kn = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < kn {
		ae = Q
		goto G
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = ko
	if ko != 0 {
		ae = Q
		goto G
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
	ae = Q
	goto G
}
