//go:build !arm64 && !amd64

package p47

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p46"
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
	Fn277(m, jV+24136, bb, jV+2009)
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
	m.Env.PyErr_SetString(m, j7, j5+38801)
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
	kT = m.Env.PyErr_Format(m, kS, kQ+106887, b+112)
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
	eC = 29060
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eB + eC
	kU = m.G34
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	kW = m.Env.PyErr_Format(m, kV, eB+55889, b+128)
	a = m.M
	ci = eA
	cj = d
	ck = j
	cl = ch
	goto F
ci:
	eC = 107423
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
		bS = kX + 29060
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
		bS = kZ + 107423
		ba = eM
		bT = 1
		goto n
	}
	k0 = m.G1
	am = m.T0[aJ].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if am == 0 {
		a9 = T
		bS = k0 + 29060
		ba = eM
		bT = 2
		goto n
	}
	k1 = m.G1
	eN = m.T0[aJ].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if eN == 0 {
		a9 = T
		bS = k1 + 29060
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
	lD = m.Env.Py_EnterRecursiveCall(m, lC+14034)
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
	ly = m.Env.PyErr_Format(m, lx, lv+38511, b)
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
	m.Env.PyErr_SetString(m, lH, lF+53319)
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
	gK = 29060
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gJ + gK
	mk = m.G34
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	mm = m.Env.PyErr_Format(m, ml, gJ+55889, b+96)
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
	me = m.Env.PyErr_Format(m, md, mb+106887, b+64)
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
	gw = 29060
da:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gv + gw
	mf = m.G34
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	mh = m.Env.PyErr_Format(m, mg, gv+55889, b+80)
	a = m.M
	gx = 0
	e = gx
	f = gx
	g = aS
	h = cG
	i = d
	goto a
c9:
	gw = 107423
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
	gK = 107423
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
	mR = m.Env.PyErr_Format(m, mQ, mO+38511, b+48)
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
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = hY + 21168
		m8 = m.G4
		m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
		na = m.Env.PyErr_Format(m, m9, hY+107063, b+16)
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
	n5 = m.Env.PyErr_Format(m, n4, n2+71830, b+32)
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
	oG = m.Env.PyErr_Format(m, oF, oD+55889, b+144)
	a = m.M
	e = ba
	f = dk
	g = jI
	h = a9
	i = d
	goto a
}
func Fn1624(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fF, mf, b, fG, cz, fH, dU, fI, dV, fJ, dW, fK, mg, mh, dX, fL int32
	var dY, fM, dZ, fN, cA, mi, mj, mk, ml, mm, fO, fP, d0, d1, mn, d2 int32
	var d3, aY, aZ, mo, mp, mq, mr, fQ, ms, fR, cB, a0, A, mt, fS, mu int32
	var mv, B, z, mw, mx, my, mz, fT, fU, bd, fV, ae, fW, mA, d4, fX int32
	var mB, mC, g, fY, mD, d5, mE, be, fZ, f0, mF, mG, mH, f1, G, mI int32
	var mJ, d6, d7, f2, f3, f4, f5, a1, bf, f6, f7, x, f8, f9, ga, gb int32
	var gc, mK, mL, d8, f, gd, ge, gf, mM, d9, mN, bg, gg, gh, mO, mP int32
	var mQ, gi, E, mR, gj, mS, gk, mT, mU, af, C, mV, mW, ea, eb, gl int32
	var gm, gn, gp, a2, gq, gr, ag, mX, ah, gs, d, gt, gu, gv, gw, gx int32
	var gy, gz, gA, ec, gB, gC, gD, D, gE, cC, mY, mZ, p, gF, gG, gH int32
	var gI, t, gJ, m0, ed, m1, bh, gK, gL, m2, m3, m4, gM, u, m5, ee int32
	var m6, gN, m7, gO, gP, gQ, m8, gR, gS, m9, na, gT, nb, gU, gV, nc int32
	var nd, gW, ne, gX, gY, gZ, nf, ng, g0, g1, nh, g2, ni, g3, nj, g4 int32
	var nk, nl, nm, nn, no, np, nq, nr, ns, nt, nu, F, q, g5, g6, g7 int32
	var g8, g9, i, ef, a3, ha, hb, a4, cD, bi, hc, hd, he, nv, nw, hf int32
	var hg, cE, nx, hh, y, hi, eg, U, cF, j, n, l, r, v, k, e int32
	var s, ny, nz, hj, nA, eh, hk, ei, hl, hm, ej, ek, hn, ho, nB, nC int32
	var nD, el, hp, hq, nE, nF, V, nG, hr, nH, hs, nI, nJ, H, ht, hu int32
	var nK, nL, em, en, hv, hw, hx, hy, eo, bj, hz, hA, bk, hB, hC, hD int32
	var nM, nN, W, nO, nP, ep, eq, hE, hF, hG, hH, er, bl, hI, hJ, bm int32
	var hK, hL, hM, hN, hO, nQ, nR, bn, bo, hP, hQ, es, et, hR, hS, cG int32
	var ai, bp, cH, a5, hT, hU, nS, eu, hV, hW, hX, ev, ew, h, w, hY int32
	var hZ, h0, cI, h1, nT, nU, h2, h3, nV, ex, nW, bq, h4, h5, nX, nY int32
	var nZ, h6, I, n0, h7, n1, h8, n2, n3, J, h9, ia, ib, n4, n5, ey int32
	var ez, ic, id, ie, ig, br, a6, ih, ii, o, ij, ik, il, im, in, io int32
	var ip, iq, ir, n6, eA, n7, bs, is, it, n8, n9, oa, iu, K, ob, oc int32
	var eB, eC, iv, iw, ix, iy, iz, bt, a7, iA, bu, iB, iC, iD, iE, iF int32
	var od, oe, c, iG, iH, iI, iJ, cJ, iK, iL, iM, bv, of, iN, og, oh int32
	var eD, oi, iO, L, oj, ok, ol, om, on, cK, iP, iQ, oo, iR, op, bw int32
	var eE, iS, eF, iT, iU, iV, iW, bx, iX, iY, eG, eH, eI, oq, or, eJ int32
	var iZ, os, eK, ot, i0, N, ou, ov, ow, ox, oy, cL, i1, i2, oz, oA int32
	var oB, i3, oC, oD, i4, oE, oF, oG, oH, oI, i5, oJ, oK, oL, oM, O int32
	var oN, oO, oP, oQ, oR, cM, i6, i7, eL, eM, X, i8, oS, oT, by, i9 int32
	var ja, P, jb, oU, jc, oV, oW, oX, bz, jd, je, oY, oZ, o0, o1, jf int32
	var o2, eN, o3, bA, jg, jh, o4, o5, o6, ji, Q, o7, jj, o8, jk, o9 int32
	var pa, R, jl, jm, jn, pb, pc, eO, eP, jo, jp, jq, jr, a8, bB, js int32
	var jt, bC, ju, jv, jw, jx, jy, jz, jA, jB, pd, eQ, pe, bD, jC, jD int32
	var pf, pg, ph, jE, S, pi, pj, eR, eS, jF, jG, jH, jI, bE, a9, jJ int32
	var jK, cN, jL, jM, jN, jO, jP, jQ, jR, jS, pk, pl, bF, bG, jT, jU int32
	var eT, eU, jV, jW, cO, Y, aj, cP, T, jX, jY, jZ, j0, j1, cQ, j2 int32
	var pm, pn, j3, j4, Z, aa, ab, j5, po, j6, j7, j8, j9, ba, cR, ka int32
	var kb, kc, kd, ke, pp, pq, pr, ps, pt, kf, pu, pv, pw, px, py, kg int32
	var kh, ki, kj, bH, bI, bJ, eV, eW, eX, eY, eZ, kk, kl, km, kn, ko int32
	var kp, kq, kr, ks, kt, ku, kv, e0, e1, e2, e3, e4, e5, e6, e7, e8 int32
	var e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, kw, cS, cT, cU, kx int32
	var ky, kz, kA, kB, kC, kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN int32
	var kO, kP, kQ, ak, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6 int32
	var c7, c8, c9, da, db, dc, dd, de, al, fk, fl, kR, kS, df, dg, dh int32
	var di, dj, dk, dl, dm, ac, kT, kU, kV, kW, kX, kY, kZ, k0, k1, k2 int32
	var k3, k4, k5, k6, k7, k8, k9, dn, do, dp, dq, dr, ds, dt, du, dv int32
	var dw, dx, dy, dz, dA, dB, dC, dD, dE, am, an, ao, ap, aq, ar, as int32
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, la, lb, bK int32
	var aG, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, aH, bX, bY int32
	var bZ, b0, lc, ld, le, lf, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca int32
	var cb, cc, cd, ce, cf, cg, ch, lg, lh, li, lj, fm, fn, fo, fp, fq int32
	var fr, fs, dF, dG, dH, dI, dJ, dK, dL, dM, lk, ft, fu, fv, fw, fx int32
	var fy, fz, fA, fB, fC, ll, lm, ln, lo, lp, lq, lr, ls, lt, lu, lv int32
	var fD, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, lw, ci, ad, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu int32
	var cv, lx, ly, lz, lA, lB, lC, lD, lE, lF, lG, lH, lI, lJ, lK, lL int32
	var lM, lN, lO, lP, lQ, lR, lS, lT, lU, lV, lW, dN, lX, lY, dO, lZ int32
	var l4, dP, l5, l6, cw, dQ, pz, pA, pB, dR, l7, l8, dS, l9, ma, dT int32
	var mb, mc, md, cx, cy int32
	var pC, pD int64
	var me, fE, pE, pF, pG, bb, bc float64
	_, _, _, _, _ = mk, ns, pt, py, pB
	fF = 0
	mf = m.G0
	b = mf - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fF
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
	fG = m.G1
	pC = *(*int64)(unsafe.Add(a, uint32(fG)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = pC
	pD = *(*int64)(unsafe.Add(a, uint32(fG)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = pD
	if l3 == fF {
		goto ao
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cz < 0 {
		goto l
	}
	if cz == 0 {
		goto ao
	}
	fH = l1 + l2<<2
	switch l2 {
	case 0:
		goto bI
	case 1:
		goto ap
	case 2:
		goto aq
	case 3:
		goto bJ
	default:
	}
bK:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	cA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cA + 25973
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cA + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cA + 29060
	mi = m.G16
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	mk = m.Env.PyErr_Format(m, mj, cA+106803, b+48)
	a = m.M
m:
	dS = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if dS == 0 {
		goto w
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < l9 {
		goto w
	}
	ma = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = ma
	if ma != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
w:
	dT = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if dT == 0 {
		goto x
	}
	mb = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < mb {
		goto x
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = mc
	if mc != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
x:
	md = m.G1
	Fn1541(m, md+25951, 337, md+1088)
	a = m.M
	cx = b
	cy = 0
n:
	m.G0 = cx + 144
	return cy
l:
	dR = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if dR == 0 {
		goto m
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < l7 {
		goto m
	}
	l8 = l7 + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = l8
	if l8 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
	goto m
h:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3
	dQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dQ + 25973
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dQ + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dQ + 29060
	pz = m.G16
	pA = *(*int32)(unsafe.Add(a, uint32(pz)))
	pB = m.Env.PyErr_Format(m, pA, dQ+106803, b+80)
	a = m.M
	goto l
bL:
	cw = aZ + 2
	goto h
bM:
	cw = aZ + 3
	goto h
bN:
	cw = l2 + d1
	goto h
o:
	ms = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[16])))
	cB = *(*int32)(unsafe.Add(a, uint32(b)+136))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	A = *(*int32)(unsafe.Add(a, uint32(b)+128))
	mt = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(mt)+72))
	if fS == 0 {
		goto bO
	}
	mu = m.T0[fS].(func(*base.Module, int32, int32) int32)(m, A, fR)
	a = m.M
	B = mu
bP:
	z = 0
	if B != 0 {
		goto bQ
	}
	li = 355
	lj = 0
bR:
	fm = 0
	fn = fm
	fo = li
	fp = lj
	fq = fm
	fr = fm
ar:
	fs = 0
	dF = fn
	dG = fo
	dH = fp
	dI = fq
	dJ = fr
	dK = fs
	dL = fs
	dM = fs
y:
	lk = 0
	ft = lk
	fu = dF
	fv = dG
	fw = dH
	fx = dI
	fy = dJ
	fz = dK
	fA = dL
	fB = lk
	fC = dM
as:
	ll = ft
	lm = fu
	ln = 0
	lo = fv
	lp = fw
	lq = fx
	lr = fy
	ls = fz
	lt = fA
	lu = fB
	lv = fC
bS:
	fD = 0
	aI = ll
	aJ = b
	aK = lm
	aL = ln
	aM = fD
	aN = z
	aO = lo
	aP = lp
	aQ = lq
	aR = lr
	aS = ls
	aT = lt
	aU = fD
	aV = fD
	aW = lu
	aX = lv
f:
	lw = m.G1
	Fn1541(m, lw+25951, aO, lw+1088)
	a = m.M
	ci = aI
	ad = aJ
	cj = aK
	ck = aL
	cl = aM
	cm = aN
	cn = aP
	co = aQ
	cp = aR
	cq = aS
	cr = aT
	cs = aU
	ct = aV
	cu = aW
	cv = aX
bT:
	if cn == 0 {
		goto z
	}
	lx = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < lx {
		goto z
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = ly
	if ly != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
z:
	if co == 0 {
		goto A
	}
	lz = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < lz {
		goto A
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = lA
	if lA != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
A:
	if cj == 0 {
		goto B
	}
	lB = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < lB {
		goto B
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = lC
	if lC != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
B:
	if cp == 0 {
		goto C
	}
	lD = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < lD {
		goto C
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = lE
	if lE != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
C:
	if cq == 0 {
		goto D
	}
	lF = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < lF {
		goto D
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = lG
	if lG != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
D:
	if cr == 0 {
		goto E
	}
	lH = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < lH {
		goto E
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = lI
	if lI != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
E:
	if cv == 0 {
		goto F
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < lJ {
		goto F
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = lK
	if lK != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
F:
	if ci == 0 {
		goto G
	}
	lL = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < lL {
		goto G
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = lM
	if lM != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
G:
	if cu == 0 {
		goto H
	}
	lN = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < lN {
		goto H
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = lO
	if lO != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
H:
	if ck == 0 {
		goto I
	}
	lP = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < lP {
		goto I
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = lQ
	if lQ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
I:
	if cl == 0 {
		goto J
	}
	lR = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < lR {
		goto J
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = lS
	if lS != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
J:
	if ct == 0 {
		goto K
	}
	lT = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < lT {
		goto K
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = lU
	if lU != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
K:
	if cs == 0 {
		goto L
	}
	lV = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < lV {
		goto L
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = lW
	if lW != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
L:
	dN = *(*int32)(unsafe.Add(a, uint32(ad)+128))
	if dN == 0 {
		goto M
	}
	lX = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < lX {
		goto M
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = lY
	if lY != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
M:
	dO = *(*int32)(unsafe.Add(a, uint32(ad)+132))
	if dO == 0 {
		goto N
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < lZ {
		goto N
	}
	l4 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = l4
	if l4 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
N:
	dP = *(*int32)(unsafe.Add(a, uint32(ad)+136))
	if dP == 0 {
		cx = ad
		cy = cm
		goto n
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < l5 {
		cx = ad
		cy = cm
		goto n
	}
	l6 = l5 + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = l6
	if l6 != 0 {
		cx = ad
		cy = cm
		goto n
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
	cx = ad
	cy = cm
	goto n
at:
	fO = 3
	fP = l2 & fO
	if fP == fO {
		d3 = l2
		goto bU
	}
	d0 = b + 128 + l2<<2
	d1 = 0
bV:
	mn = *(*int32)(unsafe.Add(a, uint32(d0)))
	if mn == 0 {
		goto bN
	}
	d2 = d1 + 1
	if fP^d2 != 3 {
		d0 = d0 + 4
		d1 = d2
		goto bV
	}
	d3 = l2 + d2
bU:
	if uint32(l2) < 3 {
		goto o
	}
	aY = b + 128 + d3<<2
	aZ = d3
bW:
	mo = *(*int32)(unsafe.Add(a, uint32(aY)))
	if mo == 0 {
		cw = aZ
		goto h
	}
	mp = *(*int32)(unsafe.Add(a, uint32(aY+4)))
	if mp != 0 {
		goto bX
	}
	cw = aZ + 1
	goto h
bI:
	ml = m.G1
	mm = Fn1588(m, l3, fH, b+112, b+128, l2, cz, ml+25973)
	a = m.M
	if mm < 0 {
		goto l
	}
	goto at
ao:
	if l2 != 3 {
		goto bK
	}
	dX = *(*int32)(unsafe.Add(a, uint32(l1)))
	fL = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < fL {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(dX))) = fL + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < fM {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(dY))) = fM + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fN = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < fN {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(dZ))) = fN + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dZ
	goto o
ap:
	dW = *(*int32)(unsafe.Add(a, uint32(l1)))
	fK = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < fK {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(dW))) = fK + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dW
	mg = m.G1
	mh = Fn1588(m, l3, fH, b+112, b+128, l2, cz, mg+25973)
	a = m.M
	if mh < 0 {
		goto l
	}
	if 2 < uint32(l2) {
		goto o
	}
	goto at
aq:
	dV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < fJ {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(dV))) = fJ + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dV
	goto ap
bJ:
	dU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fI = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < fI {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = fI + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dU
	goto aq
bX:
	mq = *(*int32)(unsafe.Add(a, uint32(aY+8)))
	if mq == 0 {
		goto bL
	}
	mr = *(*int32)(unsafe.Add(a, uint32(aY+12)))
	if mr == 0 {
		goto bM
	}
	fQ = aZ + 4
	if fQ != 3 {
		aY = aY + 16
		aZ = fQ
		goto bW
	}
	goto o
bO:
	mv = m.Env.PyObject_GetAttr(m, A, fR)
	a = m.M
	B = mv
	goto bP
bQ:
	mw = m.G26
	if B == mw {
		goto au
	}
	mx = m.G14
	if B == mx {
		goto au
	}
	my = m.G5
	if B != my {
		goto b4
	}
au:
	mz = m.G26
	fV = base.B2i32(B == mz)
b5:
	ae = *(*int32)(unsafe.Add(a, uint32(B)))
	if fV != 0 {
		goto b6
	}
	if 1073741823 < ae {
		goto av
	}
	fW = ae + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fW
	if fW != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
av:
	mA = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[17])))
	fX = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < fX {
		g = d4
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(d4))) = fX + 1
	mB = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[17])))
	g = mC
aw:
	fY = m.G1
	mD = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[18])))
	d5 = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[19])))
	mE = *(*int32)(unsafe.Add(a, uint32(d5)+12))
	be = m.Env.X_PyDict_GetItem_KnownHash(m, mD, d5, mE)
	a = m.M
	if be == 0 {
		goto b7
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fZ {
		G = be
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = fZ + 1
	G = be
ax:
	mI = *(*int32)(unsafe.Add(a, uint32(G)+4))
	mJ = m.G32
	if mI == mJ {
		goto b8
	}
	a1 = 0
	bf = G
	f6 = b + 116
	f7 = -2147483646
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a1
	x = Fn1568(m, bf, f6, f7)
	a = m.M
	if a1 == 0 {
		goto O
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < f8 {
		goto O
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = f9
	if f9 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
O:
	ga = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ga {
		goto ay
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = gb
	if gb != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
ay:
	if x == 0 {
		goto P
	}
	gc = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gc {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = gc + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = x
	mK = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = A
	d8 = 0
	f = m.Env.PyObject_VectorcallMethod(m, mL, b+112, int32(-2147483646), d8)
	a = m.M
	gd = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gd {
		goto az
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ge
	if ge != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
az:
	if f != 0 {
		goto cb
	}
	fn = 0
	fo = 357
	fp = g
	fq = x
	fr = d8
	goto ar
P:
	li = 356
	lj = g
	goto bR
aA:
	fn = f
	fo = 358
	fp = g
	fq = x
	fr = d8
	goto ar
aB:
	dF = f
	dG = 362
	dH = g
	dI = x
	dJ = d
	dK = p
	dL = cC
	dM = 0
	goto y
Q:
	lg = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < lg {
		aI = b1
		aJ = b2
		aK = b3
		aL = b4
		aM = b5
		aN = b6
		aO = b7
		aP = b8
		aQ = b9
		aR = ca
		aS = cb
		aT = cc
		aU = ce
		aV = cf
		aW = cg
		aX = ch
		goto f
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = lh
	if lh != 0 {
		aI = b1
		aJ = b2
		aK = b3
		aL = b4
		aM = b5
		aN = b6
		aO = b7
		aP = b8
		aQ = b9
		aR = ca
		aS = cb
		aT = cc
		aU = ce
		aV = cf
		aW = cg
		aX = ch
		goto f
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
	aI = b1
	aJ = b2
	aK = b3
	aL = b4
	aM = b5
	aN = b6
	aO = b7
	aP = b8
	aQ = b9
	aR = ca
	aS = cb
	aT = cc
	aU = ce
	aV = cf
	aW = cg
	aX = ch
	goto f
p:
	if aH == 0 {
		goto R
	}
	lc = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < lc {
		goto R
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ld
	if ld != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
R:
	if aG == 0 {
		goto S
	}
	le = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < le {
		goto S
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = lf
	if lf != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
S:
	if bW == 0 {
		aI = bK
		aJ = bL
		aK = bM
		aL = bN
		aM = bO
		aN = bP
		aO = bQ
		aP = bR
		aQ = bS
		aR = bT
		aS = bU
		aT = bV
		aU = bX
		aV = bY
		aW = bZ
		aX = b0
		goto f
	}
	b1 = bK
	b2 = bL
	b3 = bM
	b4 = bN
	b5 = bO
	b6 = bP
	b7 = bQ
	b8 = bR
	b9 = bS
	ca = bT
	cb = bU
	cc = bV
	cd = bW
	ce = bX
	cf = bY
	cg = bZ
	ch = b0
	goto Q
i:
	la = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < la {
		bK = am
		aG = ao
		bL = ap
		bM = aq
		bN = ar
		bO = as
		bP = at
		bQ = au
		bR = av
		bS = aw
		bT = ax
		bU = ay
		bV = az
		bW = aA
		aH = aB
		bX = aC
		bY = aD
		bZ = aE
		b0 = aF
		goto p
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = lb
	if lb != 0 {
		bK = am
		aG = ao
		bL = ap
		bM = aq
		bN = ar
		bO = as
		bP = at
		bQ = au
		bR = av
		bS = aw
		bT = ax
		bU = ay
		bV = az
		bW = aA
		aH = aB
		bX = aC
		bY = aD
		bZ = aE
		b0 = aF
		goto p
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	bK = am
	aG = ao
	bL = ap
	bM = aq
	bN = ar
	bO = as
	bP = at
	bQ = au
	bR = av
	bS = aw
	bT = ax
	bU = ay
	bV = az
	bW = aA
	aH = aB
	bX = aC
	bY = aD
	bZ = aE
	b0 = aF
	goto p
T:
	if do == 0 {
		bK = dn
		aG = dp
		bL = b
		bM = dq
		bN = dr
		bO = ds
		bP = z
		bQ = dt
		bR = du
		bS = dv
		bT = dw
		bU = dx
		bV = dy
		bW = dz
		aH = dA
		bX = dB
		bY = dC
		bZ = dD
		b0 = dE
		goto p
	}
	am = dn
	an = do
	ao = dp
	ap = b
	aq = dq
	ar = dr
	as = ds
	at = z
	au = dt
	av = du
	aw = dv
	ax = dw
	ay = dx
	az = dy
	aA = dz
	aB = dA
	aC = dB
	aD = dC
	aE = dD
	aF = dE
	goto i
aC:
	k9 = 0
	dn = kT
	do = kU
	dp = k9
	dq = kV
	dr = kW
	ds = kX
	dt = kY
	du = kZ
	dv = k0
	dw = k1
	dx = k2
	dy = k3
	dz = k9
	dA = k4
	dB = k5
	dC = k6
	dD = k7
	dE = k8
	goto T
q:
	ac = 0
	kT = ac
	kU = df
	kV = dg
	kW = ac
	kX = ac
	kY = dh
	kZ = di
	k0 = dj
	k1 = dk
	k2 = dl
	k3 = dm
	k4 = ac
	k5 = ac
	k6 = ac
	k7 = ac
	k8 = ac
	goto aC
b4:
	fT = 0
	fU = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if fT <= fU {
		fV = fU
		goto b5
	}
	bd = 0
	df = B
	dg = bd
	dh = 355
	di = fT
	dj = bd
	dk = bd
	dl = bd
	dm = bd
	goto q
b6:
	if 1073741823 < ae {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ae + 1
	if ae == 1073741823 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ae
	if ae != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
U:
	g = B
	goto aw
b7:
	f0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f0 == 0 {
		goto cc
	}
	mF = m.G20
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	mH = m.Env.PyErr_GivenExceptionMatches(m, f0, mG)
	a = m.M
	if mH == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cc:
	f1 = Fn1543(m, d5)
	a = m.M
	if f1 == 0 {
		goto P
	}
	G = f1
	goto ax
b8:
	d6 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	d7 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	f2 = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < f2 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(d7))) = f2 + 1
cd:
	f3 = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < f3 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(d6))) = f3 + 1
ce:
	f4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < f4 {
		goto aD
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = f5
	if f5 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aD:
	a1 = d7
	bf = d6
	f6 = b + 112
	f7 = 3
	goto b9
cb:
	gf = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[18])))
	d9 = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[21])))
	mN = *(*int32)(unsafe.Add(a, uint32(d9)+12))
	bg = m.Env.X_PyDict_GetItem_KnownHash(m, mM, d9, mN)
	a = m.M
	if bg == 0 {
		goto cf
	}
	gg = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gg {
		E = bg
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = gg + 1
	E = bg
aE:
	mR = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[22])))
	mS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(mS)+72))
	if gk == 0 {
		goto cg
	}
	mT = m.T0[gk].(func(*base.Module, int32, int32) int32)(m, f, gj)
	a = m.M
	af = mT
ch:
	if af != 0 {
		goto ci
	}
	C = 0
	am = C
	an = E
	ao = C
	ap = b
	aq = f
	ar = C
	as = C
	at = z
	au = 358
	av = g
	aw = x
	ax = C
	ay = C
	az = C
	aA = C
	aB = C
	aC = C
	aD = C
	aE = C
	aF = C
	goto i
cf:
	gh = m.Env.PyErr_Occurred(m)
	a = m.M
	if gh == 0 {
		goto cj
	}
	mO = m.G20
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	mQ = m.Env.PyErr_GivenExceptionMatches(m, gh, mP)
	a = m.M
	if mQ == 0 {
		goto aA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cj:
	gi = Fn1543(m, d9)
	a = m.M
	if gi == 0 {
		goto aA
	}
	E = gi
	goto aE
cg:
	mU = m.Env.PyObject_GetAttr(m, f, gj)
	a = m.M
	af = mU
	goto ch
ci:
	mV = *(*int32)(unsafe.Add(a, uint32(E)+4))
	mW = m.G32
	if mV == mW {
		goto ck
	}
	a2 = E
	gq = b + 116
	gr = -2147483647
	ag = 0
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ag
	mX = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[23])))
	if ah == 0 {
		gB = a2
		gC = af
		gD = ag
		goto cm
	}
	gs = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gs {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = gs + 1
cn:
	d = m.Env.PyObject_Vectorcall(m, a2, gq, gr, ah)
	a = m.M
	if ag == 0 {
		goto V
	}
	gt = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gt {
		goto V
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gu
	if gu != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
V:
	gv = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gv {
		goto aF
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gw
	if gw != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aF:
	gx = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gx {
		goto aG
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gy
	if gy != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aG:
	gz = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gz {
		goto aH
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = gA
	if gA != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
aH:
	if d != 0 {
		goto co
	}
	ec = 0
	gB = ec
	gC = ec
	gD = ec
cm:
	D = 0
	dn = D
	do = gB
	dp = gC
	dq = f
	dr = D
	ds = D
	dt = 358
	du = g
	dv = x
	dw = D
	dx = D
	dy = D
	dz = D
	dA = gD
	dB = D
	dC = D
	dD = D
	dE = D
	goto T
ck:
	ea = *(*int32)(unsafe.Add(a, uint32(E)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(E)+12))
	gl = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < gl {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(eb))) = gl + 1
cp:
	gm = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < gm {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(ea))) = gm + 1
cq:
	gn = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gn {
		goto aI
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gp
	if gp != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aI:
	a2 = ea
	gq = b + 112
	gr = 2
	ag = eb
	goto cl
co:
	gE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gE {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = gE + 1
cr:
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cC
	mY = m.G1
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = A
	p = m.Env.PyObject_VectorcallMethod(m, mZ, b+112, int32(-2147483647), cC)
	a = m.M
	gF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gF {
		goto aJ
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gG
	if gG != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aJ:
	if p == 0 {
		gH = 0
		dF = f
		dG = 361
		dH = g
		dI = x
		dJ = d
		dK = gH
		dL = cC
		dM = gH
		goto y
	}
	gI = m.Env.PyObject_Size(m, p)
	a = m.M
	if gI == -1 {
		goto aB
	}
	t = m.Env.PyLong_FromSsize_t(m, gI)
	a = m.M
	if t == 0 {
		goto aB
	}
	gJ = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[18])))
	ed = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[25])))
	m1 = *(*int32)(unsafe.Add(a, uint32(ed)+12))
	bh = m.Env.X_PyDict_GetItem_KnownHash(m, m0, ed, m1)
	a = m.M
	if bh == 0 {
		goto cs
	}
	gK = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gK {
		u = bh
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = gK + 1
	u = bh
aK:
	m5 = m.G5
	if t == m5 {
		goto ct
	}
	ee = *(*int32)(unsafe.Add(a, uint32(u)+4))
	m6 = m.G27
	if ee != m6 {
		goto cu
	}
	gN = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if 15 < uint32(gN) {
		goto cv
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	gO = m7 * (1 - gN&3)
	if gO != 0 {
		goto cw
	}
	gP = *(*int32)(unsafe.Add(a, uint32(u)))
	if gP < 1073741824 {
		gZ = gP
		goto aL
	}
	q = u
W:
	g5 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < g5 {
		goto aM
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = g6
	if g6 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aM:
	g7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < g7 {
		goto aN
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = g8
	if g8 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aN:
	g9 = 0
	i = m.Env.PyList_New(m, g9)
	a = m.M
	if i != 0 {
		goto cx
	}
	dF = f
	dG = 374
	dH = g
	dI = x
	dJ = d
	dK = p
	dL = q
	dM = g9
	goto y
j:
	fk = 362
	fl = 0
	kR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < kR {
		df = al
		dg = f
		dh = fk
		di = g
		dj = x
		dk = d
		dl = p
		dm = fl
		goto q
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = kS
	if kS != 0 {
		df = al
		dg = f
		dh = fk
		di = g
		dj = x
		dk = d
		dl = p
		dm = fl
		goto q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	df = al
	dg = f
	dh = fk
	di = g
	dj = x
	dk = d
	dl = p
	dm = fl
	goto q
cs:
	gL = m.Env.PyErr_Occurred(m)
	a = m.M
	if gL == 0 {
		goto aO
	}
	m2 = m.G20
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	m4 = m.Env.PyErr_GivenExceptionMatches(m, gL, m3)
	a = m.M
	if m4 != 0 {
		goto cy
	}
	al = 0
	goto j
aO:
	gM = Fn1543(m, ed)
	a = m.M
	if gM != 0 {
		u = gM
		goto aK
	}
	al = 0
	goto j
cy:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aO
b:
	if F == 0 {
		al = u
		goto j
	}
	q = F
	goto W
ct:
	nt = m.G5
	nu = m.Env.PyNumber_Add(m, nt, u)
	a = m.M
	F = nu
	goto b
X:
	g0 = *(*int32)(unsafe.Add(a, uint32(ee)+48))
	if g0 == 0 {
		goto r
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	if g1 == 0 {
		goto r
	}
	nh = m.G39
	g2 = m.T0[g1].(func(*base.Module, int32, int32) int32)(m, t, u)
	a = m.M
	if nh != g2 {
		F = g2
		goto b
	}
	ni = m.G39
	g3 = *(*int32)(unsafe.Add(a, uint32(ni)))
	if 1073741823 < g3 {
		goto r
	}
	nj = m.G39
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(nj))) = g4
	if g4 != 0 {
		goto r
	}
	nk = m.G39
	m.Env.X_Py_Dealloc(m, nk)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 43
	nl = *(*int32)(unsafe.Add(a, uint32(u)+4))
	nm = *(*int32)(unsafe.Add(a, uint32(nl)+12))
	nn = *(*int32)(unsafe.Add(a, uint32(t)+4))
	no = *(*int32)(unsafe.Add(a, uint32(nn)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = no
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = nm
	np = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 112
	nq = m.G16
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	ns = m.Env.PyErr_Format(m, nr, np+107203, b+32)
	a = m.M
	al = u
	goto j
Y:
	pE = *(*float64)(unsafe.Add(a, uint32(u)+8))
	ng = m.Env.PyFloat_FromDouble(m, base.F64_add(fE, pE))
	a = m.M
	F = ng
	goto b
cz:
	fE = base.F64_convert_i32_s(gX)
	goto Y
cA:
	me = m.Env.PyLong_AsDouble(m, t)
	a = m.M
	if base.F64_ne(me, float64(-1)) != 0 {
		fE = me
		goto Y
	}
	nf = m.Env.PyErr_Occurred(m)
	a = m.M
	if nf == 0 {
		fE = float64(-1)
		goto Y
	}
	al = u
	goto j
aL:
	*(*int32)(unsafe.Add(a, uint32(u))) = gZ + 1
	q = u
	goto W
cu:
	nd = m.G25
	if ee != nd {
		goto X
	}
	gW = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if 15 < uint32(gW) {
		goto cA
	}
	ne = *(*int32)(unsafe.Add(a, uint32(t)+12))
	gX = ne * (1 - gW&3)
	if gX != 0 {
		goto cz
	}
	gY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741824 <= gY {
		q = u
		goto W
	}
	gZ = gY
	goto aL
aP:
	nb = m.G27
	gU = *(*int32)(unsafe.Add(a, uint32(nb)+48))
	if gU == 0 {
		goto X
	}
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	if gV == 0 {
		goto X
	}
	nc = m.T0[gV].(func(*base.Module, int32, int32) int32)(m, t, u)
	a = m.M
	F = nc
	goto b
cv:
	na = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if na&1 == 0 {
		goto aP
	}
	gT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gT {
		F = t
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = gT + 1
	F = t
	goto b
cw:
	gQ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 15 < uint32(gQ) {
		goto aP
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	gR = m8 * (1 - gQ&3)
	if gR != 0 {
		goto cB
	}
	gS = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gS {
		F = t
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = gS + 1
	F = t
	goto b
cB:
	m9 = m.Env.PyLong_FromSsize_t(m, gR+gO)
	a = m.M
	F = m9
	goto b
cx:
	ef = 0
	a3 = m.Env.PyList_New(m, ef)
	a = m.M
	if a3 == 0 {
		ft = 0
		fu = f
		fv = 375
		fw = g
		fx = x
		fy = d
		fz = p
		fA = q
		fB = ef
		fC = i
		goto as
	}
	ha = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	hb = *(*int32)(unsafe.Add(a, uint32(ha)+112))
	if hb == 0 {
		goto cC
	}
	a4 = m.T0[hb].(func(*base.Module, int32) int32)(m, cB)
	a = m.M
	if a4 != 0 {
		goto cD
	}
	Fn1625(m)
	a = m.M
cE:
	ft = a3
	fu = f
	fv = 376
	fw = g
	fx = x
	fy = d
	fz = p
	fA = q
	fB = ef
	fC = i
	goto as
s:
	am = cV
	an = cW
	ao = cX
	ap = cY
	aq = cZ
	ar = c0
	as = c1
	at = c2
	au = c3
	av = c4
	aw = c5
	ax = c6
	ay = c7
	az = c8
	aA = c9
	aB = da
	aC = db
	aD = dc
	aE = dd
	aF = de
	goto i
cF:
	ak = 0
	cV = a3
	cW = cE
	cX = ak
	cY = b
	cZ = f
	c0 = ak
	c1 = ak
	c2 = z
	c3 = 377
	c4 = g
	c5 = x
	c6 = d
	c7 = p
	c8 = q
	c9 = ak
	da = ak
	db = ak
	dc = ak
	dd = cD
	de = i
	goto s
aQ:
	cV = kx
	cW = ky
	cX = kz
	cY = kA
	cZ = kB
	c0 = kC
	c1 = kD
	c2 = kE
	c3 = kF
	c4 = kG
	c5 = kH
	c6 = kI
	c7 = kJ
	c8 = kK
	c9 = kL
	da = kM
	db = kN
	dc = kO
	dd = kQ
	de = kP
	goto s
t:
	kx = j
	ky = y
	kz = cS
	kA = b
	kB = f
	kC = h
	kD = l
	kE = z
	kF = cT
	kG = g
	kH = r
	kI = d
	kJ = p
	kK = q
	kL = cU
	kM = 0
	kN = v
	kO = k
	kP = i
	kQ = e
	goto aQ
aR:
	kw = 0
	cS = kw
	cT = 379
	cU = kw
	goto t
Z:
	kx = e0
	ky = e1
	kz = e2
	kA = e3
	kB = e4
	kC = e5
	kD = fj
	kE = e6
	kF = e7
	kG = e8
	kH = e9
	kI = fa
	kJ = fb
	kK = fc
	kL = fd
	kM = fe
	kN = ff
	kO = fg
	kP = fh
	kQ = fi
	goto aQ
aS:
	e0 = j
	e1 = y
	e2 = ks
	e3 = b
	e4 = f
	e5 = h
	e6 = z
	e7 = kt
	e8 = g
	e9 = r
	fa = d
	fb = p
	fc = q
	fd = ku
	fe = kv
	ff = v
	fg = k
	fh = i
	fi = e
	fj = o
	goto Z
aT:
	ks = 0
	kt = kq
	ku = kr
	kv = f
	goto aS
aU:
	kq = 380
	kr = in
	goto aT
aV:
	e0 = j
	e1 = y
	e2 = kk
	e3 = b
	e4 = f
	e5 = h
	e6 = z
	e7 = kl
	e8 = g
	e9 = km
	fa = d
	fb = p
	fc = q
	fd = kn
	fe = ko
	ff = kp
	fg = c
	fh = i
	fi = e
	fj = o
	goto Z
aa:
	kk = eV
	kl = eW
	km = eX
	kn = eY
	ko = 0
	kp = eZ
	goto aV
k:
	eV = 0
	eW = bH
	eX = bI
	eY = cJ
	eZ = bJ
	goto aa
u:
	bH = 381
	bI = r
	bJ = v
	goto k
aW:
	bH = 388
	bI = r
	bJ = v
	goto k
aX:
	e0 = j
	e1 = y
	e2 = kh
	e3 = b
	e4 = f
	e5 = h
	e6 = z
	e7 = ki
	e8 = g
	e9 = r
	fa = d
	fb = p
	fc = q
	fd = kj
	fe = 0
	ff = bC
	fg = c
	fh = i
	fi = e
	fj = o
	goto Z
aY:
	kh = jy
	ki = 389
	kj = 0
	goto aX
aZ:
	am = j
	an = y
	ao = 0
	ap = b
	aq = f
	ar = h
	as = o
	at = z
	au = 390
	av = g
	aw = cN
	ax = d
	ay = p
	az = q
	aA = kg
	aB = 0
	aC = bC
	aD = c
	aE = e
	aF = i
	goto i
cC:
	pu = *(*int32)(unsafe.Add(a, uint32(ha)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = pu
	pv = m.G1
	pw = m.G16
	px = *(*int32)(unsafe.Add(a, uint32(pw)))
	py = m.Env.PyErr_Format(m, px, pv+38511, b)
	a = m.M
	goto cE
cD:
	cD = Fn1626(m, a4, q)
	a = m.M
	if cD == 0 {
		bi = 0
		b1 = a3
		b2 = b
		b3 = f
		b4 = bi
		b5 = bi
		b6 = z
		b7 = 376
		b8 = g
		b9 = x
		ca = d
		cb = p
		cc = q
		cd = a4
		ce = bi
		cf = bi
		cg = bi
		ch = i
		goto Q
	}
	hc = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < hc {
		goto a0
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = hd
	if hd != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
a0:
	he = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	nv = m.G11
	if he == nv {
		goto cG
	}
	nw = m.G13
	if he != nw {
		goto cH
	}
cG:
	hf = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < hf {
		hg = 0
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = hf + 1
	hg = 0
cI:
	y = a0
	hi = 0
	eg = hg
cJ:
	U = b + 116
	cF = 0
	j = a3
	n = cF
	l = cF
	r = x
	v = cF
	k = cF
	e = cD
	s = hi
a:
	if eg != 0 {
		goto cK
	}
	ny = *(*int32)(unsafe.Add(a, uint32(y)+4))
	nz = m.G11
	hj = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if ny != nz {
		goto cL
	}
	if hj <= s {
		goto v
	}
	nA = *(*int32)(unsafe.Add(a, uint32(y)+12))
	eh = *(*int32)(unsafe.Add(a, uint32(nA+s<<2)))
	hk = *(*int32)(unsafe.Add(a, uint32(eh)))
	if hk < 1073741824 {
		hm = hk
		ej = eh
		goto a1
	}
	ek = eh
a2:
	h = ek
	w = s + 1
cM:
	if n == 0 {
		goto ab
	}
	hY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hY {
		goto ab
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = hZ
	if hZ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ab:
	h0 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cI = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if h0 <= cI {
		goto a3
	}
	if cI <= h0>>1 {
		goto a3
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < h1 {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = h1 + 1
cN:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = cI + 1
	nT = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(nT+cI<<2))) = h
cO:
	h3 = m.G1
	nV = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[18])))
	ex = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[26])))
	nW = *(*int32)(unsafe.Add(a, uint32(ex)+12))
	bq = m.Env.X_PyDict_GetItem_KnownHash(m, nV, ex, nW)
	a = m.M
	if bq == 0 {
		goto cP
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < h4 {
		I = bq
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = h4 + 1
	I = bq
a4:
	n0 = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[27])))
	n1 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	h8 = *(*int32)(unsafe.Add(a, uint32(n1)+72))
	if h8 == 0 {
		goto cQ
	}
	n2 = m.T0[h8].(func(*base.Module, int32, int32) int32)(m, I, h7)
	a = m.M
	J = n2
cR:
	h9 = 379
	if J != 0 {
		goto cS
	}
	cS = I
	cT = h9
	cU = 0
	goto t
cH:
	cE = m.Env.PyObject_GetIter(m, a0)
	a = m.M
	if cE == 0 {
		ll = a3
		lm = f
		ln = 0
		lo = 377
		lp = g
		lq = x
		lr = d
		ls = p
		lt = q
		lu = cD
		lv = i
		goto bS
	}
	nx = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	hh = *(*int32)(unsafe.Add(a, uint32(nx)+112))
	if hh == 0 {
		goto cF
	}
	y = cE
	hi = -1
	eg = hh
	goto cJ
cT:
	pp = *(*int32)(unsafe.Add(a, uint32(j8)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = pp
	pq = m.G1
	pr = m.G16
	ps = *(*int32)(unsafe.Add(a, uint32(pr)))
	pt = m.Env.PyErr_Format(m, ps, pq+38511, b+16)
	a = m.M
	kf = 0
	cV = ab
	cW = y
	cX = kf
	cY = b
	cZ = f
	c0 = h
	c1 = o
	c2 = z
	c3 = 392
	c4 = g
	c5 = Z
	c6 = d
	c7 = p
	c8 = q
	c9 = cJ
	da = kf
	db = aa
	dc = c
	dd = e
	de = i
	goto s
v:
	hp = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hp {
		goto a5
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hq
	if hq != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a5:
	nE = m.G1
	nF = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[26])))
	V = Fn1536(m, nF)
	a = m.M
	if V == 0 {
		goto a6
	}
	nG = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[27])))
	nH = *(*int32)(unsafe.Add(a, uint32(V)+4))
	hs = *(*int32)(unsafe.Add(a, uint32(nH)+72))
	if hs == 0 {
		goto cU
	}
	nI = m.T0[hs].(func(*base.Module, int32, int32) int32)(m, V, hr)
	a = m.M
	H = nI
cV:
	if H != 0 {
		goto cW
	}
	b1 = j
	b2 = b
	b3 = f
	b4 = n
	b5 = l
	b6 = z
	b7 = 393
	b8 = g
	b9 = r
	ca = d
	cb = p
	cc = q
	cd = V
	ce = v
	cf = k
	cg = e
	ch = i
	goto Q
cK:
	hn = m.T0[eg].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if hn != 0 {
		h = hn
		w = s
		goto cM
	}
	ho = m.Env.PyErr_Occurred(m)
	a = m.M
	if ho == 0 {
		goto v
	}
	nB = m.G15
	nC = *(*int32)(unsafe.Add(a, uint32(nB)))
	nD = Fn1608(m, ho, nC)
	a = m.M
	if nD != 0 {
		goto cX
	}
	el = 0
	cV = j
	cW = y
	cX = el
	cY = b
	cZ = f
	c0 = n
	c1 = l
	c2 = z
	c3 = 377
	c4 = g
	c5 = r
	c6 = d
	c7 = p
	c8 = q
	c9 = el
	da = el
	db = v
	dc = k
	dd = e
	de = i
	goto s
a1:
	*(*int32)(unsafe.Add(a, uint32(ej))) = hm + 1
	ek = ej
	goto a2
cL:
	if hj <= s {
		goto v
	}
	ei = *(*int32)(unsafe.Add(a, uint32(y+16+s<<2)))
	hl = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < hl {
		ek = ei
		goto a2
	}
	hm = hl
	ej = ei
	goto a1
cX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
a6:
	aI = j
	aJ = b
	aK = f
	aL = n
	aM = l
	aN = z
	aO = 393
	aP = g
	aQ = r
	aR = d
	aS = p
	aT = q
	aU = v
	aV = k
	aW = e
	aX = i
	goto f
cU:
	nJ = m.Env.PyObject_GetAttr(m, V, hr)
	a = m.M
	H = nJ
	goto cV
cW:
	ht = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ht {
		goto a7
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hu
	if hu != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
a7:
	nK = *(*int32)(unsafe.Add(a, uint32(H)+4))
	nL = m.G32
	if nK == nL {
		goto cY
	}
	eo = 0
	bj = H
	hz = -2147483647
	hA = U
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eo
	bk = Fn1568(m, bj, hA, hz)
	a = m.M
	Fn1526(m, eo)
	a = m.M
	hB = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < hB {
		goto a8
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = hC
	if hC != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
a8:
	if bk == 0 {
		goto a6
	}
	Fn1526(m, v)
	a = m.M
	hD = 394
	nM = m.G1
	nN = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[19])))
	W = Fn1536(m, nN)
	a = m.M
	if W == 0 {
		ev = hD
		ew = r
		goto a9
	}
	nO = *(*int32)(unsafe.Add(a, uint32(W)+4))
	nP = m.G32
	if nO == nP {
		goto c0
	}
	er = 0
	bl = W
	hI = -2147483646
	hJ = U
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = er
	bm = Fn1568(m, bl, hJ, hI)
	a = m.M
	Fn1526(m, er)
	a = m.M
	hK = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < hK {
		goto ba
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = hL
	if hL != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
ba:
	if bm == 0 {
		ev = hD
		ew = r
		goto a9
	}
	hM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hM {
		goto bb
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = hN
	if hN != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bb:
	hO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hO {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = hO + 1
c2:
	nQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	nR = m.G32
	if nQ == nR {
		goto c3
	}
	cG = -2147483647
	ai = d
	bp = 0
	cH = U
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bp
	a5 = Fn1568(m, ai, cH, cG)
	a = m.M
	Fn1526(m, bp)
	a = m.M
	hT = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hT {
		goto bc
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hU
	if hU != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bc:
	if a5 != 0 {
		goto c4
	}
	ev = 395
	ew = bm
a9:
	aI = j
	aJ = b
	aK = f
	aL = n
	aM = l
	aN = z
	aO = ev
	aP = g
	aQ = ew
	aR = d
	aS = p
	aT = q
	aU = bk
	aV = k
	aW = e
	aX = i
	goto f
cY:
	em = *(*int32)(unsafe.Add(a, uint32(H)+8))
	en = *(*int32)(unsafe.Add(a, uint32(H)+12))
	hv = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < hv {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(en))) = hv + 1
c5:
	hw = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < hw {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(em))) = hw + 1
c6:
	hx = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hx {
		goto bd
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = hy
	if hy != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bd:
	eo = en
	bj = em
	hz = 2
	hA = b + 112
	goto cZ
c0:
	ep = *(*int32)(unsafe.Add(a, uint32(W)+8))
	eq = *(*int32)(unsafe.Add(a, uint32(W)+12))
	hE = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < hE {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(eq))) = hE + 1
c7:
	hF = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < hF {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(ep))) = hF + 1
c8:
	hG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hG {
		goto be
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = hH
	if hH != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
be:
	er = eq
	bl = ep
	hI = 3
	hJ = b + 112
	goto c1
c3:
	bn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(d)+12))
	hP = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < hP {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = hP + 1
c9:
	hQ = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < hQ {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = hQ + 1
da:
	es = 2
	et = b + 112
	hR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hR {
		cG = es
		ai = bn
		bp = bo
		cH = et
		goto ac
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hS
	if hS != 0 {
		cG = es
		ai = bn
		bp = bo
		cH = et
		goto ac
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	cG = es
	ai = bn
	bp = bo
	cH = et
	goto ac
c4:
	nS = Fn1627(m, i, a5)
	a = m.M
	if nS == -1 {
		eu = 0
		am = j
		an = a5
		ao = eu
		ap = b
		aq = f
		ar = n
		as = l
		at = z
		au = 395
		av = g
		aw = bm
		ax = d
		ay = p
		az = q
		aA = eu
		aB = eu
		aC = bk
		aD = k
		aE = e
		aF = i
		goto i
	}
	hV = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < hV {
		goto bf
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = hW
	if hW != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bf:
	hX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hX {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = hX + 1
db:
	ci = j
	ad = b
	cj = f
	ck = n
	cl = l
	cm = i
	cn = g
	co = bm
	cp = d
	cq = p
	cr = q
	cs = bk
	ct = k
	cu = e
	cv = i
	goto bT
a3:
	nU = m.Env.PyList_Append(m, j, h)
	a = m.M
	if nU != -1 {
		goto cO
	}
	h2 = 0
	cS = h2
	cT = 378
	cU = h2
	goto t
cP:
	h5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h5 == 0 {
		goto dc
	}
	nX = m.G20
	nY = *(*int32)(unsafe.Add(a, uint32(nX)))
	nZ = m.Env.PyErr_GivenExceptionMatches(m, h5, nY)
	a = m.M
	if nZ == 0 {
		goto aR
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dc:
	h6 = Fn1543(m, ex)
	a = m.M
	if h6 == 0 {
		goto aR
	}
	I = h6
	goto a4
cQ:
	n3 = m.Env.PyObject_GetAttr(m, I, h7)
	a = m.M
	J = n3
	goto cR
cS:
	ia = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ia {
		goto bg
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ib
	if ib != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bg:
	n4 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	n5 = m.G32
	if n4 == n5 {
		goto dd
	}
	br = J
	a6 = 0
	ih = -2147483647
	ii = U
de:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a6
	o = Fn1568(m, br, ii, ih)
	a = m.M
	if a6 == 0 {
		goto ad
	}
	ij = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ij {
		goto ad
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = ik
	if ik != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
ad:
	il = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < il {
		goto bh
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = im
	if im != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
bh:
	in = 0
	if o != 0 {
		goto df
	}
	cS = 0
	cT = h9
	cU = in
	goto t
dd:
	ey = *(*int32)(unsafe.Add(a, uint32(J)+8))
	ez = *(*int32)(unsafe.Add(a, uint32(J)+12))
	ic = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < ic {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(ez))) = ic + 1
dg:
	id = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < id {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(ey))) = id + 1
dh:
	ie = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ie {
		goto bi
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ig
	if ig != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bi:
	br = ey
	a6 = ez
	ih = 2
	ii = b + 112
	goto de
df:
	if l == 0 {
		goto ae
	}
	io = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < io {
		goto ae
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ip
	if ip != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ae:
	iq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < iq {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = iq + 1
di:
	ir = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[18])))
	eA = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[19])))
	n7 = *(*int32)(unsafe.Add(a, uint32(eA)+12))
	bs = m.Env.X_PyDict_GetItem_KnownHash(m, n6, eA, n7)
	a = m.M
	if bs == 0 {
		goto dj
	}
	is = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < is {
		K = bs
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = is + 1
	K = bs
bj:
	ob = *(*int32)(unsafe.Add(a, uint32(K)+4))
	oc = m.G32
	if ob == oc {
		goto dk
	}
	iz = -2147483646
	bt = K
	a7 = 0
	iA = U
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a7
	bu = Fn1568(m, bt, iA, iz)
	a = m.M
	if a7 == 0 {
		goto af
	}
	iB = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < iB {
		goto af
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = iC
	if iC != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
af:
	iD = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < iD {
		goto bk
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = iE
	if iE != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
bk:
	iF = 380
	if bu != 0 {
		goto dm
	}
	kq = iF
	kr = 0
	goto aT
dj:
	it = m.Env.PyErr_Occurred(m)
	a = m.M
	if it == 0 {
		goto dn
	}
	n8 = m.G20
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)))
	oa = m.Env.PyErr_GivenExceptionMatches(m, it, n9)
	a = m.M
	if oa == 0 {
		goto aU
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dn:
	iu = Fn1543(m, eA)
	a = m.M
	if iu == 0 {
		goto aU
	}
	K = iu
	goto bj
dk:
	eB = *(*int32)(unsafe.Add(a, uint32(K)+8))
	eC = *(*int32)(unsafe.Add(a, uint32(K)+12))
	iv = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < iv {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(eC))) = iv + 1
do:
	iw = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < iw {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(eB))) = iw + 1
dp:
	ix = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ix {
		goto bl
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = iy
	if iy != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bl:
	iz = 3
	bt = eB
	a7 = eC
	iA = b + 112
	goto dl
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bu
	od = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	c = m.Env.PyObject_VectorcallMethod(m, oe, b+112, int32(-2147483646), int32(0))
	a = m.M
	iG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < iG {
		goto bm
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = iH
	if iH != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bm:
	iI = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < iI {
		goto bn
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = iJ
	if iJ != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
bn:
	cJ = 0
	if c == 0 {
		iK = 0
		ks = iK
		kt = iF
		ku = cJ
		kv = iK
		goto aS
	}
	if k == 0 {
		goto ag
	}
	iL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < iL {
		goto ag
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = iM
	if iM != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ag:
	bv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	of = m.G25
	if bv != of {
		goto dq
	}
	iN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	og = m.G25
	if iN != og {
		goto dr
	}
	pF = *(*float64)(unsafe.Add(a, uint32(c)+8))
	pG = *(*float64)(unsafe.Add(a, uint32(e)+8))
	if base.F64_gt(pF, pG) == 0 {
		n = h
		l = o
		k = c
		s = w
		goto a
	}
c:
	jb = *(*int32)(unsafe.Add(a, uint32(j)+8))
	oU = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if jb <= oU>>1 {
		goto ds
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = jc
	oV = *(*int32)(unsafe.Add(a, uint32(j)+12))
	oW = *(*int32)(unsafe.Add(a, uint32(oV+jc<<2)))
	bz = oW
dt:
	if bz != 0 {
		goto du
	}
	bH = 383
	bI = r
	bJ = v
	goto k
d:
	if P == 0 {
		n = h
		l = o
		k = c
		s = w
		goto a
	}
	goto c
bo:
	P = base.B2i32(0 < ja)
	goto d
ah:
	if by == 0 {
		n = h
		l = o
		k = c
		s = w
		goto a
	}
	if bw&2 != 0 {
		goto dv
	}
	i9 = by
dw:
	ja = i9
	goto bo
dx:
	oS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	oT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	by = oS - oT
	goto ah
e:
	i8 = 0
	if i8 <= X {
		P = X
		goto d
	}
	eV = i8
	eW = 381
	eX = r
	eY = 0
	eZ = v
	goto aa
ai:
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
	X = eL
	goto e
g:
	O = m.Env.PyObject_RichCompare(m, c, e, int32(4))
	a = m.M
	if O == 0 {
		goto u
	}
	oN = m.G26
	if O == oN {
		goto bp
	}
	oO = m.G14
	if O == oO {
		goto bp
	}
	oP = m.G5
	if O != oP {
		goto dy
	}
bp:
	oQ = m.G26
	cM = base.B2i32(O == oQ)
dz:
	i6 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < i6 {
		X = cM
		goto e
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = i7
	if i7 != 0 {
		X = cM
		goto e
	}
	eL = cM
	eM = O
	goto ai
dq:
	oo = m.G27
	if bv != oo {
		goto dA
	}
	if c == e {
		n = h
		l = o
		k = c
		s = w
		goto a
	}
	iR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	op = m.G27
	if iR != op {
		goto dB
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bw != eE {
		goto dC
	}
	bx = int32(uint32(bw) >> 3)
dD:
	if bx == 0 {
		n = h
		l = o
		k = c
		s = w
		goto a
	}
	if bx == 1 {
		goto dx
	}
	iX = bx << 2
	iY = 8
	eG = c + iX + iY
	eH = bx
	eI = e + iX + iY
dE:
	oq = *(*int32)(unsafe.Add(a, uint32(eG)))
	or = *(*int32)(unsafe.Add(a, uint32(eI)))
	eJ = oq - or
	if uint32(eH) < 2 {
		by = eJ
		goto ah
	}
	iZ = -4
	if eJ == 0 {
		eG = eG + iZ
		eH = eH + -1
		eI = eI + iZ
		goto dE
	}
	by = eJ
	goto ah
dr:
	oh = m.G27
	if iN != oh {
		goto g
	}
	bb = *(*float64)(unsafe.Add(a, uint32(c)+8))
	eD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(eD) {
		goto dF
	}
	oi = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if base.F64_gt(bb, base.F64_convert_i32_s(oi*(1-eD&3))) == 0 {
		n = h
		l = o
		k = c
		s = w
		goto a
	}
	goto c
dF:
	if uint64(base.I64_reinterpret_f64(bb)<<1) < 18437736874454810624 {
		goto dG
	}
	if base.F64_gt(bb, float64(0)) == 0 {
		n = h
		l = o
		k = c
		s = w
		goto a
	}
	goto c
dG:
	iO = eD & 3
	if base.F64_ge(bb, float64(0)) == 0 {
		goto dH
	}
	if 1 < uint32(iO) {
		goto c
	}
	if base.F64_lt(bb, float64(1.073741824e+09)) != 0 {
		n = h
		l = o
		k = c
		s = w
		goto a
	}
dI:
	L = m.Env.PyObject_RichCompare(m, c, e, int32(4))
	a = m.M
	if L == 0 {
		goto u
	}
	oj = m.G26
	if L == oj {
		goto bq
	}
	ok = m.G14
	if L == ok {
		goto bq
	}
	ol = m.G5
	if L != ol {
		goto dJ
	}
bq:
	om = m.G26
	cK = base.B2i32(L == om)
dK:
	iP = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < iP {
		X = cK
		goto e
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = iQ
	if iQ == 0 {
		eL = cK
		eM = L
		goto ai
	}
	X = cK
	goto e
dH:
	if iO == 0 {
		n = h
		l = o
		k = c
		s = w
		goto a
	}
	if base.F64_gt(bb, float64(-1.073741824e+09)) != 0 {
		goto c
	}
	goto dI
dJ:
	on = m.Env.PyObject_IsTrue(m, L)
	a = m.M
	cK = on
	goto dK
dA:
	oz = m.G33
	if bv != oz {
		goto dL
	}
	if c == e {
		n = h
		l = o
		k = c
		s = w
		goto a
	}
	oA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	oB = m.G33
	if oA != oB {
		goto g
	}
	i3 = m.Env.PyUnicode_Compare(m, c, e)
	a = m.M
	if i3 != -1 {
		goto dM
	}
	oC = m.Env.PyErr_Occurred(m)
	a = m.M
	if oC != 0 {
		goto u
	}
dM:
	P = base.B2i32(0 < i3)
	goto d
dB:
	os = m.G25
	if iR != os {
		goto g
	}
	bc = *(*float64)(unsafe.Add(a, uint32(e)+8))
	eK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(eK) {
		goto dN
	}
	ot = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.F64_lt(bc, base.F64_convert_i32_s(ot*(1-eK&3))) == 0 {
		n = h
		l = o
		k = c
		s = w
		goto a
	}
	goto c
dC:
	iS = 3
	eF = bw & iS
	iT = eE & iS
	if !(uint32(eF) <= uint32(iT)) {
		P = 0
		goto d
	}
	if !(uint32(iT) <= uint32(eF)) {
		P = 1
		goto d
	}
	iU = 3
	iV = int32(uint32(bw) >> (uint(iU) % 32))
	iW = (iV - int32(uint32(eE)>>(uint(iU)%32))) * (1 - eF)
	if iW != 0 {
		ja = iW
		goto bo
	}
	bx = iV
	goto dD
dN:
	if uint64(base.I64_reinterpret_f64(bc)<<1) < 18437736874454810624 {
		goto dO
	}
	if base.F64_lt(bc, float64(0)) == 0 {
		n = h
		l = o
		k = c
		s = w
		goto a
	}
	goto c
dO:
	i0 = eK & 3
	if base.F64_ge(bc, float64(0)) == 0 {
		goto dP
	}
	if 1 < uint32(i0) {
		n = h
		l = o
		k = c
		s = w
		goto a
	}
	if base.F64_lt(bc, float64(1.073741824e+09)) != 0 {
		goto c
	}
dQ:
	N = m.Env.PyObject_RichCompare(m, c, e, int32(4))
	a = m.M
	if N == 0 {
		goto u
	}
	ou = m.G26
	if N == ou {
		goto br
	}
	ov = m.G14
	if N == ov {
		goto br
	}
	ow = m.G5
	if N != ow {
		goto dR
	}
br:
	ox = m.G26
	cL = base.B2i32(N == ox)
dS:
	i1 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < i1 {
		X = cL
		goto e
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = i2
	if i2 == 0 {
		eL = cL
		eM = N
		goto ai
	}
	X = cL
	goto e
dP:
	if i0 == 0 {
		goto c
	}
	if base.F64_gt(bc, float64(-1.073741824e+09)) != 0 {
		n = h
		l = o
		k = c
		s = w
		goto a
	}
	goto dQ
dR:
	oy = m.Env.PyObject_IsTrue(m, N)
	a = m.M
	cL = oy
	goto dS
dL:
	oD = m.G42
	if bv != oD {
		goto dT
	}
	if c == e {
		n = h
		l = o
		k = c
		s = w
		goto a
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	oE = m.G42
	if i4 != oE {
		goto dU
	}
	oF = Fn1628(m, c, e)
	a = m.M
	P = oF
	goto d
dT:
	oI = m.G38
	if bv != oI {
		goto g
	}
	if c == e {
		n = h
		l = o
		k = c
		s = w
		goto a
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	oJ = m.G38
	if i5 != oJ {
		goto dV
	}
	oK = Fn1630(m, c, e)
	a = m.M
	P = oK
	goto d
dU:
	oG = m.G38
	if i4 != oG {
		goto g
	}
	oH = Fn1629(m, c, e)
	a = m.M
	P = oH
	goto d
dV:
	oL = m.G42
	if i5 != oL {
		goto g
	}
	oM = Fn1631(m, c, e)
	a = m.M
	P = oM
	goto d
dy:
	oR = m.Env.PyObject_IsTrue(m, O)
	a = m.M
	cM = oR
	goto dz
dv:
	i9 = 0 - by
	goto dw
ds:
	oX = Fn1632(m, j)
	a = m.M
	bz = oX
	goto dt
du:
	jd = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < jd {
		goto bs
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = je
	if je != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
bs:
	oY = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if oY != 0 {
		goto bt
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if oZ != 0 {
		goto bt
	}
	o0 = m.G5
	o1 = m.Env.PyList_Append(m, i, o0)
	a = m.M
	if o1 != -1 {
		Z = r
		aa = v
		goto bu
	}
	bH = 386
	bI = r
	bJ = v
	goto k
bu:
	ab = m.Env.PyList_New(m, int32(1))
	a = m.M
	if ab != 0 {
		goto dW
	}
	bH = 391
	bI = Z
	bJ = aa
	goto k
bt:
	jf = m.G1
	o2 = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[18])))
	eN = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[26])))
	o3 = *(*int32)(unsafe.Add(a, uint32(eN)+12))
	bA = m.Env.X_PyDict_GetItem_KnownHash(m, o2, eN, o3)
	a = m.M
	if bA == 0 {
		goto dX
	}
	jg = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < jg {
		Q = bA
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = jg + 1
	Q = bA
bv:
	o7 = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[27])))
	o8 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	jk = *(*int32)(unsafe.Add(a, uint32(o8)+72))
	if jk == 0 {
		goto dY
	}
	o9 = m.T0[jk].(func(*base.Module, int32, int32) int32)(m, Q, jj)
	a = m.M
	R = o9
dZ:
	jl = 388
	if R != 0 {
		goto d0
	}
	kk = 0
	kl = jl
	km = r
	kn = cJ
	ko = Q
	kp = v
	goto aV
dX:
	jh = m.Env.PyErr_Occurred(m)
	a = m.M
	if jh == 0 {
		goto d1
	}
	o4 = m.G20
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)))
	o6 = m.Env.PyErr_GivenExceptionMatches(m, jh, o5)
	a = m.M
	if o6 == 0 {
		goto aW
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d1:
	ji = Fn1543(m, eN)
	a = m.M
	if ji == 0 {
		goto aW
	}
	Q = ji
	goto bv
dY:
	pa = m.Env.PyObject_GetAttr(m, Q, jj)
	a = m.M
	R = pa
	goto dZ
d0:
	jm = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < jm {
		goto bw
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = jn
	if jn != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bw:
	pb = *(*int32)(unsafe.Add(a, uint32(R)+4))
	pc = m.G32
	if pb == pc {
		goto d2
	}
	a8 = 0
	bB = R
	js = -2147483647
	jt = U
d3:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a8
	bC = Fn1568(m, bB, jt, js)
	a = m.M
	if a8 == 0 {
		goto aj
	}
	ju = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ju {
		goto aj
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = jv
	if jv != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
aj:
	jw = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < jw {
		goto bx
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = jx
	if jx != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
bx:
	jy = 0
	if bC != 0 {
		goto d4
	}
	eV = jy
	eW = jl
	eX = r
	eY = 0
	eZ = v
	goto aa
d2:
	eO = *(*int32)(unsafe.Add(a, uint32(R)+8))
	eP = *(*int32)(unsafe.Add(a, uint32(R)+12))
	jo = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < jo {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(eP))) = jo + 1
d5:
	jp = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < jp {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(eO))) = jp + 1
d6:
	jq = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < jq {
		goto by
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = jr
	if jr != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
by:
	a8 = eP
	bB = eO
	js = 2
	jt = b + 112
	goto d3
d4:
	if v == 0 {
		goto ak
	}
	jz = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < jz {
		goto ak
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = jA
	if jA != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ak:
	jB = m.G1
	pd = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[18])))
	eQ = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[19])))
	pe = *(*int32)(unsafe.Add(a, uint32(eQ)+12))
	bD = m.Env.X_PyDict_GetItem_KnownHash(m, pd, eQ, pe)
	a = m.M
	if bD == 0 {
		goto d7
	}
	jC = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < jC {
		S = bD
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = jC + 1
	S = bD
bz:
	pi = *(*int32)(unsafe.Add(a, uint32(S)+4))
	pj = m.G32
	if pi == pj {
		goto d8
	}
	bE = S
	a9 = 0
	jJ = -2147483646
	jK = U
d9:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a9
	cN = Fn1568(m, bE, jK, jJ)
	a = m.M
	if a9 == 0 {
		goto al
	}
	jL = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < jL {
		goto al
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = jM
	if jM != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
al:
	jN = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < jN {
		goto bA
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = jO
	if jO != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
bA:
	if cN != 0 {
		goto ea
	}
	jP = 0
	kh = jP
	ki = 389
	kj = jP
	goto aX
d7:
	jD = m.Env.PyErr_Occurred(m)
	a = m.M
	if jD == 0 {
		goto eb
	}
	pf = m.G20
	pg = *(*int32)(unsafe.Add(a, uint32(pf)))
	ph = m.Env.PyErr_GivenExceptionMatches(m, jD, pg)
	a = m.M
	if ph == 0 {
		goto aY
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eb:
	jE = Fn1543(m, eQ)
	a = m.M
	if jE == 0 {
		goto aY
	}
	S = jE
	goto bz
d8:
	eR = *(*int32)(unsafe.Add(a, uint32(S)+8))
	eS = *(*int32)(unsafe.Add(a, uint32(S)+12))
	jF = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < jF {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(eS))) = jF + 1
ec:
	jG = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < jG {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(eR))) = jG + 1
ed:
	jH = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < jH {
		goto bB
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = jI
	if jI != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bB:
	bE = eR
	a9 = eS
	jJ = 3
	jK = b + 112
	goto d9
ea:
	jQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < jQ {
		goto bC
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = jR
	if jR != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bC:
	jS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jS {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = jS + 1
ee:
	pk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	pl = m.G32
	if pk == pl {
		goto ef
	}
	cO = -2147483647
	Y = 0
	aj = d
	cP = U
am:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Y
	T = Fn1568(m, aj, cP, cO)
	a = m.M
	if Y == 0 {
		goto an
	}
	jX = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < jX {
		goto an
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = jY
	if jY != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
an:
	jZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < jZ {
		goto bD
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = j0
	if j0 != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bD:
	if T != 0 {
		goto eg
	}
	kg = 0
	goto aZ
ef:
	bF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	jT = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < jT {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = jT + 1
eh:
	jU = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < jU {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = jU + 1
ei:
	eT = 2
	eU = b + 112
	jV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jV {
		cO = eT
		Y = bG
		aj = bF
		cP = eU
		goto am
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = jW
	if jW != 0 {
		cO = eT
		Y = bG
		aj = bF
		cP = eU
		goto am
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	cO = eT
	Y = bG
	aj = bF
	cP = eU
	goto am
eg:
	j1 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cQ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if j1 <= cQ {
		goto bE
	}
	if cQ <= j1>>1 {
		goto bE
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < j2 {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = j2 + 1
ej:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = cQ + 1
	pm = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(pm+cQ<<2))) = T
ek:
	j3 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < j3 {
		goto bF
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = j4
	if j4 != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bF:
	Z = cN
	aa = bC
	goto bu
bE:
	pn = m.Env.PyList_Append(m, i, T)
	a = m.M
	if pn != -1 {
		goto ek
	}
	kg = T
	goto aZ
dW:
	j5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < j5 {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = j5 + 1
el:
	po = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	*(*int32)(unsafe.Add(a, uint32(po))) = h
	j6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < j6 {
		goto bG
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = j7
	if j7 != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bG:
	j8 = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+112))
	if j9 == 0 {
		goto cT
	}
	ba = m.T0[j9].(func(*base.Module, int32) int32)(m, cB)
	a = m.M
	if ba == 0 {
		Fn1625(m)
		a = m.M
		kT = ab
		kU = y
		kV = f
		kW = h
		kX = o
		kY = 392
		kZ = g
		k0 = Z
		k1 = d
		k2 = p
		k3 = q
		k4 = 0
		k5 = aa
		k6 = c
		k7 = e
		k8 = i
		goto aC
	}
	cR = Fn1626(m, ba, q)
	a = m.M
	if cR == 0 {
		ka = 0
		dn = ab
		do = y
		dp = ka
		dq = f
		dr = h
		ds = o
		dt = 392
		du = g
		dv = Z
		dw = d
		dx = p
		dy = q
		dz = ba
		dA = ka
		dB = aa
		dC = c
		dD = e
		dE = i
		goto T
	}
	kb = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < kb {
		goto bH
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = kc
	if kc != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bH:
	kd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < kd {
		j = ab
		n = h
		l = o
		r = Z
		v = aa
		k = c
		e = cR
		s = w
		goto a
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ke
	if ke != 0 {
		j = ab
		n = h
		l = o
		r = Z
		v = aa
		k = c
		e = cR
		s = w
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = ab
	n = h
	l = o
	r = Z
	v = aa
	k = c
	e = cR
	s = w
	goto a
}
func Fn1894(m *base.Module, l0 int32) int32 {
	a := m.M
	var ip, d, iq, cs, ir, is, it, ct, cu, bu, bQ, cv, cw, cx, cy, cz int32
	var cA, bR, iu, iv, iw, ix, bS, cB, bT, cC, iy, cD, bU, iz, cE, iA int32
	var cF, cG, cH, cI, cJ, cK, cL, bV, w, aT, cM, cN, bW, iB, iC, an int32
	var bv, ae, iD, iE, cO, cP, iF, cQ, cR, bX, aU, iG, iH, bY, bw, bZ int32
	var b0, bx, by, b1, b2, bz, b3, iI, iJ, cS, cT, bA, iK, bB, cU, cV int32
	var iL, cW, cX, b4, bC, cY, iM, cZ, c0, b5, b6, c1, c2, c3, c4, c5 int32
	var b7, c6, iN, iO, iP, c7, bD, iQ, c8, c9, iR, da, db, iS, aV, aW int32
	var dc, dd, de, df, dg, iT, dh, iU, iV, iW, iX, di, aX, dj, dk, dl int32
	var dm, iY, iZ, dn, i0, i1, b8, i2, do, i3, i4, i5, b9, i6, i7, i8 int32
	var i9, ca, ja, jb, dp, jc, jd, je, jf, jg, jh, ji, jj, dq, jk, jl int32
	var ao, ap, dr, ds, jm, jn, jo, dt, du, bE, jp, jq, aq, dv, jr, js int32
	var jt, dw, dx, dy, ju, jv, af, dz, jw, dA, ar, dB, jx, jy, jz, dC int32
	var dD, dE, dF, dG, jA, jB, ag, dH, jC, dI, as, dJ, jD, jE, jF, dK int32
	var dL, dM, dN, dO, jG, jH, ah, dP, jI, dQ, at, dR, jJ, jK, jL, dS int32
	var dT, dU, dV, dW, jM, jN, ai, dX, jO, dY, au, dZ, jP, jQ, jR, d0 int32
	var d1, d2, d3, jS, jT, E, jU, d4, jV, d5, jW, jX, av, d6, d7, d8 int32
	var jY, jZ, aw, d9, ea, eb, ec, j0, j1, j2, ed, ee, j3, j4, F, j5 int32
	var ef, j6, eg, j7, j8, ax, eh, ei, j9, ka, ay, ej, ek, el, em, kb int32
	var kc, kd, en, eo, ke, kf, G, kg, ep, kh, eq, ki, kj, az, er, es int32
	var kk, kl, aA, et, eu, ev, ew, km, kn, ko, ex, ey, kp, kq, H, kr int32
	var ez, ks, eA, kt, ku, aB, eB, eC, eD, kv, kw, aC, eE, eF, eG, eH int32
	var kx, ky, kz, eI, eJ, kA, kB, I, kC, eK, kD, eL, kE, kF, aD, eM int32
	var eN, kG, kH, aE, eO, eP, eQ, eR, kI, kJ, kK, eS, eT, cb, kL, kM int32
	var kN, kO, cc, kP, kQ, kR, kS, kT, kU, J, kV, eU, kW, eV, kX, kY int32
	var aF, eW, eX, kZ, k0, aG, eY, eZ, e0, e1, k1, k2, k3, e2, e3, k4 int32
	var k5, aH, bF, e4, k6, k7, k8, e5, e6, k9, la, g, aY, h, cd, e7 int32
	var lb, lc, b, ld, e8, e9, le, lf, fa, aZ, lg, lh, li, lj, K, lk int32
	var ll, lm, ln, fb, lo, lp, fc, fd, fe, ff, fg, a0, lq, lr, ls, lt int32
	var L, lu, lv, lw, lx, fh, ly, lz, fi, fj, fk, fl, fm, a1, lA, lB int32
	var lC, lD, N, lE, lF, lG, lH, fn, lI, lJ, fo, fp, fq, fr, fs, a2 int32
	var lK, lL, lM, lN, O, lO, lP, lQ, lR, ft, lS, lT, fu, fv, fw, fx int32
	var fy, a3, lU, lV, lW, lX, P, lY, lZ, l1, l2, fz, l3, l4, fA, fB int32
	var fC, fD, fE, a4, l5, l6, l7, l8, Q, l9, ma, mb, mc, fF, md, me int32
	var fG, fH, fI, fJ, fK, a5, mf, mg, mh, mi, R, mj, mk, ml, mm, fL int32
	var mn, mo, fM, fN, fO, fP, fQ, a6, mp, mq, mr, ms, S, mt, mu, mv int32
	var mw, fR, mx, my, fS, fT, fU, fV, fW, a7, mz, mA, mB, mC, T, mD int32
	var mE, mF, mG, fX, mH, mI, fY, fZ, f0, f1, f2, a8, mJ, mK, mL, mM int32
	var U, mN, mO, mP, mQ, f3, mR, mS, f4, f5, f6, f7, mT, mU, aj, mV int32
	var f8, f9, mW, mX, mY, ga, gb, gc, gd, ge, gf, gg, gh, gi, bG, mZ int32
	var gj, m0, m1, c, gk, a9, m2, gl, m3, m4, m5, y, m6, bH, m7, m8 int32
	var gm, m9, na, gn, nb, nc, nd, ne, nf, gp, ng, nh, gq, gr, gs, gt int32
	var gu, ce, ba, ni, nj, nk, nl, V, nm, nn, no, np, gv, nq, nr, gw int32
	var gx, gy, gz, gA, cf, bb, ns, nt, nu, nv, W, nw, nx, ny, nz, gB int32
	var nA, nB, gC, gD, gE, gF, gG, cg, bc, nC, nD, nE, nF, X, nG, nH int32
	var nI, nJ, gH, nK, nL, gI, gJ, gK, gL, gM, ch, bd, nM, nN, nO, nP int32
	var Y, nQ, nR, nS, nT, gN, nU, nV, gO, gP, gQ, gR, gS, ci, be, nW int32
	var nX, nY, nZ, Z, n0, n1, n2, n3, gT, n4, n5, gU, gV, gW, gX, gY int32
	var cj, bf, n6, n7, n8, n9, aa, oa, ob, oc, od, gZ, oe, of, g0, g1 int32
	var g2, g3, g4, ck, bg, og, oh, oi, oj, ab, ok, ol, om, on, g5, oo int32
	var op, g6, g7, g8, g9, ha, cl, bh, oq, or, os, ot, ac, ou, ov, ow int32
	var ox, hb, oy, oz, hc, hd, he, hf, hg, oA, oB, hh, oC, ak, oD, hi int32
	var hj, oE, oF, oG, hk, hl, hm, hn, oH, oI, aI, ho, hp, t, hq, hr int32
	var hs, ht, u, hu, hv, x, bi, cm, hw, oJ, oK, v, hx, oL, oM, hy int32
	var hz, hA, C, hB, bj, oN, oO, oP, oQ, D, oR, oS, oT, oU, oV, hC int32
	var oW, oX, hD, hE, hF, oY, oZ, ad, o0, hG, hH, hI, hJ, o1, o2, o3 int32
	var hK, hL, hM, hN, hO, hP, hQ, hR, aJ, hS, hT, o4, o5, o6, hU, hV int32
	var cn, hW, hX, hY, hZ, h0, h1, bI, bJ, h2, z, A, B, j, k, l int32
	var n, aK, aL, aM, aN, aO, o, i, p, q, r, s, h3, h4, bK, bL int32
	var bM, bN, bO, h5, h6, bk, bl, bm, bn, aP, aQ, aR, aS, h7, h8, bo int32
	var bp, bq, br, bs, bt, h9, ia, al, am, ib, ic, id, o7, o8, o9, co int32
	var cp, ie, ig, ih, ii, ij, e, f, pa, ik, pb, pc, cq, il, bP, pd int32
	var im, in, pe, pf, pg, ph, pi, pj, io, cr int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = iy, lk, lu, lE, lO, lY, l9, mj, mt, mD, mN, mV, m6, nm, nw, nG
	_, _, _, _, _, _, _, _, _ = nQ, n0, oa, ok, ou, oD, oR, oS, o0
	ip = m.G0
	d = ip - 256
	m.G0 = d
	iq = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[29])))
	if cs == 0 {
		goto aQ
	}
	if cs != l0 {
		goto aR
	}
	cr = 0
o:
	m.G0 = d + 256
	return cr
aQ:
	ct = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ct {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ct + 1
aS:
	cu = m.G1
	*(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[29]))) = l0
	bu = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[30]))) = bu
	bQ = 0
	if bu != 0 {
		goto aT
	}
	e = bQ
	f = 1
a:
	pa = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[29])))
	if ik == 0 {
		goto aU
	}
	pb = m.G1
	pc = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[30])))
	if e^1|base.B2i32(pc == 0) != 0 {
		bP = ik
		goto aV
	}
	cq = m.G1
	Fn1914(m, cq+41235, f, cq+2217)
	a = m.M
	il = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[29])))
	if il == 0 {
		goto f
	}
	bP = il
aV:
	pd = m.G1
	*(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[29]))) = 0
	im = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < im {
		goto f
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = in
	if in != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
f:
	pi = m.G1
	pj = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[29])))
	if pj != 0 {
		goto aW
	}
	io = -1
aX:
	cr = io
	goto o
aR:
	ir = m.G1
	is = m.G6
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	m.Env.PyErr_SetString(m, it, ir+103347)
	a = m.M
	cr = -1
	goto o
aT:
	cv = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cv {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cv + 1
aY:
	cw = m.G1
	cx = m.Env.PyImport_AddModuleRef(m, cw+20945)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[31]))) = cx
	if cx == 0 {
		e = bQ
		f = 1
		goto a
	}
	cy = m.G1
	cz = m.Env.PyImport_AddModuleRef(m, cy+68928)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[32]))) = cz
	if cz == 0 {
		e = bQ
		f = 1
		goto a
	}
	cA = 0
	bR = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[29])))
	iv = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[31])))
	iw = m.Env.PyObject_SetAttrString(m, iu, bR+88571, iv)
	a = m.M
	if !(cA <= iw) {
		e = cA
		f = 1
		goto a
	}
	ix = m.G7
	bS = *(*int32)(unsafe.Add(a, uint32(ix)))
	if bS&-65536 == 51314688 {
		goto aZ
	}
	cB = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(bS) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(bS)>>(uint(cB)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	bT = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bT + 41240
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bT + 58132
	cC = d + 48
	iy = m.Env.PyOS_snprintf(m, cC, int32(200), bT+79590, d+cB)
	a = m.M
	cD = 1
	bU = 0
	iz = m.Env.PyErr_WarnEx(m, bU, cC, cD)
	a = m.M
	if iz < bU {
		e = bU
		f = cD
		goto a
	}
aZ:
	cE = 0
	iA = m.G1
	cF = m.Env.PyTuple_New(m, cE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[33]))) = cF
	if cF == 0 {
		e = cE
		f = 1
		goto a
	}
	cG = 0
	cH = m.G1
	cI = m.Env.PyBytes_FromStringAndSize(m, cH+107423, cG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[34]))) = cI
	if cI == 0 {
		e = cG
		f = 1
		goto a
	}
	cJ = 0
	cK = m.G1
	cL = m.Env.PyUnicode_FromStringAndSize(m, cK+107423, cJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[35]))) = cL
	if cL == 0 {
		e = cJ
		f = 1
		goto a
	}
	bV = 0
	w = m.Env.PyBytes_FromStringAndSize(m, bV, int32(4126))
	a = m.M
	if w == bV {
		e = bV
		f = 1
		goto a
	}
	aT = w + 16
	cM = 0
	cN = cM
	bW = cM
a0:
	iB = m.G1
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(iB+203136+bW))))
	an = cN
	bv = iC | 65280
	ae = bW + 1
a1:
	if bv&1 == 0 {
		goto a2
	}
	iD = m.G1
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(iD+203136+ae))))
	*(*uint8)(unsafe.Add(a, uint32(aT+an))) = uint8(iE)
	cO = 1
	bx = an + cO
	by = ae + cO
a3:
	if 4126 <= uint32(bx) {
		goto a4
	}
	if bv&512 == 0 {
		cN = bx
		bW = by
		goto a0
	}
	an = bx
	bv = int32(uint32(bv) >> 1)
	ae = by
	goto a1
a4:
	if by != 2948 {
		goto a5
	}
	b1 = 0
	b2 = b1
	bz = b1
	b3 = b1
a6:
	iI = m.G1
	iJ = int32(*(*uint16)(unsafe.Add(a, uint32(iI+202192+bz))))
	cS = iJ & 511
	cT = 0
	bA = m.Env.PyUnicode_DecodeUTF8(m, aT+b2, cS, cT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bA
	if bA == cT {
		bB = bA
		goto p
	}
	if uint32(b3) < 30 {
		bB = bA
		goto p
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	iK = *(*int32)(unsafe.Add(a, uint32(d)+48))
	bB = iK
p:
	if bB != 0 {
		goto a7
	}
	cU = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cU {
		goto q
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cV
	if cV != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
q:
	ij = 1
a8:
	e = 0
	f = ij
	goto a
a2:
	cP = ae + 2
	iF = m.G1
	cQ = iF + 203136 + ae
	cR = int32(*(*int8)(unsafe.Add(a, uint32(cQ))))
	bX = cR & 255
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(cQ+1))))
	if cR <= -1 {
		goto a9
	}
	bY = cP
	bw = aU
	bZ = bX
r:
	b0 = bw + 3
	if b0 == 0 {
		goto ba
	}
	base.MemoryCopy(m, aT+an, aT+(an-(bZ+bw))+-3, b0)
ba:
	bx = b0 + an
	by = bY
	goto a3
a9:
	if !(base.I32_extend8_s(aU) < 0) {
		bY = cP
		bw = aU & 31
		bZ = aU<<2&384 + bX
		goto r
	}
	iG = m.G1
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(iG+203136+ae+2))))
	bY = ae + 3
	bw = iH
	bZ = aU<<7&16256 + bX
	goto r
s:
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	e = ih
	f = ii
	goto a
a5:
	o7 = m.G1
	o8 = m.G6
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)))
	m.Env.PyErr_SetString(m, o9, o7+78094)
	a = m.M
	co = 1
	cp = 0
	ie = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ie {
		e = cp
		f = co
		goto a
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ig
	if ig != 0 {
		e = cp
		f = co
		goto a
	}
	ih = cp
	ii = co
	goto s
bb:
	b4 = cW
	bC = -84
bc:
	cY = m.G1
	iM = int32(*(*uint16)(unsafe.Add(a, uint32(cY+203040+bC+84))))
	cZ = iM & 511
	c0 = m.Env.PyBytes_FromStringAndSize(m, aT+b4, cZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cY+924052+bC+1160))) = c0
	if c0 != 0 {
		goto bd
	}
	b5 = 1
	b6 = 0
	c1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c1 {
		e = b6
		f = b5
		goto a
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c2
	if c2 == 0 {
		ih = b6
		ii = b5
		goto s
	}
	e = b6
	f = b5
	goto a
a7:
	iL = m.G1
	*(*int32)(unsafe.Add(a, uint32(iL+924052+bz+232))) = bB
	cW = b2 + cS
	cX = b3 + 1
	if cX != 211 {
		b2 = cW
		bz = bz + 4
		b3 = cX
		goto a6
	}
	goto bb
be:
	c4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c4 {
		goto t
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c5
	if c5 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
t:
	b7 = 232
bf:
	c6 = 1
	iN = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(iN+924052+b7)))
	iP = m.Env.PyObject_Hash(m, iO)
	a = m.M
	if iP == -1 {
		ij = c6
		goto a8
	}
	c7 = b7 + 4
	if c7 != 1160 {
		b7 = c7
		goto bf
	}
	bD = 0
	iQ = m.G1
	c8 = m.Env.PyLong_FromLong(m, bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[36]))) = c8
	if c8 == bD {
		e = bD
		f = c6
		goto a
	}
	c9 = 1
	iR = m.G1
	da = m.Env.PyLong_FromLong(m, c9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[37]))) = da
	if da == 0 {
		e = bD
		f = c9
		goto a
	}
	db = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if db == 0 {
		goto h
	}
	iS = m.G1
	aV = m.Env.PyUnicode_FromStringAndSize(m, iS+95372, int32(9))
	a = m.M
	if aV == 0 {
		goto h
	}
	aW = m.Env.PyObject_GetItem(m, db, aV)
	a = m.M
	dc = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dc {
		goto u
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = dd
	if dd != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
u:
	if aW == 0 {
		goto h
	}
	de = m.Env.PyObject_IsTrue(m, aW)
	a = m.M
	df = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < df {
		goto v
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = dg
	if dg != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
v:
	if de == -1 {
		goto h
	}
	iT = m.G1
	*(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[38]))) = de
bg:
	iW = m.Env.PyErr_Occurred(m)
	a = m.M
	if iW != 0 {
		goto d
	}
	iX = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = iX
	di = 1
	aX = m.Env.PyTuple_Pack(m, di, d)
	a = m.M
	if aX == 0 {
		goto bh
	}
	dj = m.G1
	dk = Fn1895(m, 0, dj+731088, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[39]))) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < dl {
		dn = dk
		goto bi
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = dm
	if dm != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bj:
	iY = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[39])))
	dn = iZ
bi:
	if dn != 0 {
		goto w
	}
bh:
	i0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i0 == 0 {
		goto w
	}
	e = di
	f = 1
	goto a
bd:
	c3 = bC + 4
	if c3 != 0 {
		b4 = b4 + cZ
		bC = c3
		goto bc
	}
	goto be
h:
	dh = 1
	iU = m.G1
	*(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[38]))) = dh
	iV = m.Env.PyErr_Occurred(m)
	a = m.M
	if iV == 0 {
		goto bg
	}
	e = dh
	f = 1
	goto a
d:
	id = 1
	e = id
	f = id
	goto a
w:
	i1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i1 != 0 {
		goto d
	}
	b8 = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[39])))
	do = Fn1895(m, i2, b8+731176, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[40]))) = do
	if do != 0 {
		goto bk
	}
	i3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i3 != 0 {
		goto d
	}
bk:
	i4 = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[41])))
	if i5 == 0 {
		goto bl
	}
	b9 = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[29])))
	i7 = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[42])))
	i8 = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[43])))
	i9 = m.Env.PyObject_SetAttr(m, i6, i7, i8)
	a = m.M
	if i9 < 0 {
		goto d
	}
bl:
	ca = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if ca == 0 {
		goto d
	}
	ja = m.G1
	jb = m.Env.PyDict_GetItemString(m, ca, ja+41240)
	a = m.M
	if jb != 0 {
		goto bm
	}
	dp = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[29])))
	jd = m.Env.PyDict_SetItemString(m, ca, dp+41240, jc)
	a = m.M
	if jd < 0 {
		goto d
	}
bm:
	je = Fn1896(m)
	a = m.M
	if je < 0 {
		goto d
	}
	jf = Fn1897(m)
	a = m.M
	if jf < 0 {
		goto d
	}
	jg = Fn1898(m)
	a = m.M
	if jg < 0 {
		goto d
	}
	jh = Fn1899(m)
	a = m.M
	if jh < 0 {
		goto d
	}
	ji = Fn1900(m)
	a = m.M
	if ji < 0 {
		goto d
	}
	jj = Fn1901(m)
	a = m.M
	if jj < 0 {
		goto d
	}
	dq = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = jk
	jl = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = jl
	ao = 1
	ap = Fn1902(m, d+48, 2)
	a = m.M
	if ap == 0 {
		e = ao
		f = 22
		goto a
	}
	dr = 0
	ds = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[30])))
	jn = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[46])))
	jo = m.Env.PyDict_SetItem(m, jm, jn, ap)
	a = m.M
	if dr <= jo {
		goto bn
	}
	j = 22
	k = ap
	l = dr
	n = 0
b:
	aK = j
	aL = k
	aM = l
	aN = n
	aO = 0
g:
	o = aK
	i = aL
	p = aM
	q = aN
	r = aO
	s = 0
c:
	h3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < h3 {
		goto x
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = h4
	if h4 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	if p == 0 {
		bk = o
		bl = q
		bm = r
		bn = s
		goto j
	}
	bK = o
	bL = p
	bM = q
	bN = r
	bO = s
bo:
	h5 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < h5 {
		bk = bK
		bl = bM
		bm = bN
		bn = bO
		goto j
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = h6
	if h6 != 0 {
		bk = bK
		bl = bM
		bm = bN
		bn = bO
		goto j
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
	bk = bK
	bl = bM
	bm = bN
	bn = bO
j:
	if bl == 0 {
		bo = bk
		bp = bm
		bq = bn
		goto k
	}
	aP = bk
	aQ = bl
	aR = bm
	aS = bn
l:
	h7 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < h7 {
		bo = aP
		bp = aR
		bq = aS
		goto k
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = h8
	if h8 != 0 {
		bo = aP
		bp = aR
		bq = aS
		goto k
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	bo = aP
	bp = aR
	bq = aS
k:
	if bp == 0 {
		al = bo
		am = bq
		goto m
	}
	br = bo
	bs = bp
	bt = bq
y:
	h9 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < h9 {
		al = br
		am = bt
		goto m
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = ia
	if ia != 0 {
		al = br
		am = bt
		goto m
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	al = br
	am = bt
m:
	if am == 0 {
		e = ao
		f = al
		goto a
	}
	ib = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ib {
		e = ao
		f = al
		goto a
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ic
	if ic != 0 {
		e = ao
		f = al
		goto a
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	e = ao
	f = al
	goto a
bn:
	dt = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dt {
		goto z
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = du
	if du != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
z:
	bE = 0
	jp = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[47])))
	aq = Fn1903(m, jq, bE, bE)
	a = m.M
	if aq == 0 {
		e = ao
		f = 24
		goto a
	}
	dv = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[30])))
	js = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[47])))
	jt = m.Env.PyDict_SetItem(m, jr, js, aq)
	a = m.M
	if !(0 <= jt) {
		j = 24
		k = aq
		l = bE
		n = 0
		goto b
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dw {
		goto A
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dx
	if dx != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
A:
	dy = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ju
	jv = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[49])))
	af = Fn1903(m, jv, d+48, 1)
	a = m.M
	if af == 0 {
		e = 1
		f = 26
		goto a
	}
	dz = 26
	jw = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[48])))
	ar = Fn1904(m, af, dA)
	a = m.M
	if ar == 0 {
		z = dz
		A = af
		B = bE
		goto e
	}
	dB = 0
	jx = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[30])))
	jz = m.Env.PyDict_SetItem(m, jy, dA, ar)
	a = m.M
	if dB <= jz {
		goto bp
	}
	j = dz
	k = af
	l = ar
	n = dB
	goto b
e:
	j = z
	k = A
	l = B
	n = 0
	goto b
bp:
	dC = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dC {
		goto B
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dD
	if dD != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
B:
	dE = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dE {
		goto C
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dF
	if dF != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
C:
	dG = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = jA
	jB = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[51])))
	ag = Fn1903(m, jB, d+48, 1)
	a = m.M
	if ag == 0 {
		e = 1
		f = 27
		goto a
	}
	dH = 27
	jC = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[50])))
	as = Fn1904(m, ag, dI)
	a = m.M
	if as == 0 {
		bI = dH
		bJ = ag
		goto i
	}
	dJ = 0
	jD = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[30])))
	jF = m.Env.PyDict_SetItem(m, jE, dI, as)
	a = m.M
	if jF < dJ {
		j = dH
		k = ag
		l = as
		n = dJ
		goto b
	}
	dK = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dK {
		goto D
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dL
	if dL != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
D:
	dM = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dM {
		goto E
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dN
	if dN != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
E:
	dO = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = jG
	jH = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[53])))
	ah = Fn1903(m, jH, d+48, 1)
	a = m.M
	if ah != 0 {
		goto bq
	}
	e = 1
	f = 28
	goto a
i:
	h2 = 0
	j = bI
	k = bJ
	l = h2
	n = h2
	goto b
bq:
	dP = 28
	jI = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[52])))
	at = Fn1904(m, ah, dQ)
	a = m.M
	if at == 0 {
		bI = dP
		bJ = ah
		goto i
	}
	dR = 0
	jJ = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[30])))
	jL = m.Env.PyDict_SetItem(m, jK, dQ, at)
	a = m.M
	if jL < dR {
		j = dP
		k = ah
		l = at
		n = dR
		goto b
	}
	dS = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dS {
		goto F
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dT
	if dT != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
F:
	dU = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dU {
		goto G
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dV
	if dV != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
G:
	dW = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = jM
	jN = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[55])))
	ai = Fn1903(m, jN, d+48, 1)
	a = m.M
	if ai == 0 {
		e = 1
		f = 29
		goto a
	}
	dX = 29
	jO = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[54])))
	au = Fn1904(m, ai, dY)
	a = m.M
	if au == 0 {
		bI = dX
		bJ = ai
		goto i
	}
	dZ = 0
	jP = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[30])))
	jR = m.Env.PyDict_SetItem(m, jQ, dY, au)
	a = m.M
	if jR < dZ {
		j = dX
		k = ai
		l = au
		n = dZ
		goto b
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < d0 {
		goto H
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = d1
	if d1 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
H:
	d2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < d2 {
		goto I
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = d3
	if d3 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
I:
	jS = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[47])))
	E = Fn1905(m, jT)
	a = m.M
	if E == 0 {
		goto J
	}
	jU = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[56])))
	jV = *(*int32)(unsafe.Add(a, uint32(E)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(jV)+72))
	if d5 == 0 {
		goto br
	}
	jW = m.T0[d5].(func(*base.Module, int32, int32) int32)(m, E, d4)
	a = m.M
	av = jW
bs:
	if av != 0 {
		goto bt
	}
	d6 = 0
	aP = 31
	aQ = E
	aR = d6
	aS = d6
	goto l
J:
	e = 1
	f = 31
	goto a
br:
	jX = m.Env.PyObject_GetAttr(m, E, d4)
	a = m.M
	av = jX
	goto bs
bt:
	d7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < d7 {
		goto K
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = d8
	if d8 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	jY = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = jZ
	aw = Fn1906(m, av, d+52, -2147483647)
	a = m.M
	d9 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < d9 {
		goto L
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ea
	if ea != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
L:
	if aw == 0 {
		goto J
	}
	eb = 0
	ec = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[30])))
	j1 = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[58])))
	j2 = m.Env.PyDict_SetItem(m, j0, j1, aw)
	a = m.M
	if !(eb <= j2) {
		j = 31
		k = aw
		l = eb
		n = 0
		goto b
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ed {
		goto M
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ee
	if ee != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
M:
	j3 = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[47])))
	F = Fn1905(m, j4)
	a = m.M
	if F == 0 {
		goto N
	}
	j5 = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[56])))
	j6 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(j6)+72))
	if eg == 0 {
		goto bu
	}
	j7 = m.T0[eg].(func(*base.Module, int32, int32) int32)(m, F, ef)
	a = m.M
	ax = j7
bv:
	if ax != 0 {
		goto bw
	}
	hW = 32
	hX = F
bx:
	hY = hW
	hZ = hX
	h0 = 0
by:
	h1 = 0
	bK = hY
	bL = hZ
	bM = h0
	bN = h1
	bO = h1
	goto bo
N:
	e = 1
	f = 32
	goto a
bu:
	j8 = m.Env.PyObject_GetAttr(m, F, ef)
	a = m.M
	ax = j8
	goto bv
bw:
	eh = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eh {
		goto O
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ei
	if ei != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	j9 = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = ka
	ay = Fn1906(m, ax, d+52, -2147483647)
	a = m.M
	ej = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ej {
		goto P
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ek
	if ek != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
P:
	if ay == 0 {
		goto N
	}
	el = 0
	em = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[30])))
	kc = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[60])))
	kd = m.Env.PyDict_SetItem(m, kb, kc, ay)
	a = m.M
	if !(el <= kd) {
		j = 32
		k = ay
		l = el
		n = 0
		goto b
	}
	en = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < en {
		goto Q
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eo
	if eo != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
Q:
	ke = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[47])))
	G = Fn1905(m, kf)
	a = m.M
	if G == 0 {
		goto R
	}
	kg = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[56])))
	kh = *(*int32)(unsafe.Add(a, uint32(G)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(kh)+72))
	if eq == 0 {
		goto bz
	}
	ki = m.T0[eq].(func(*base.Module, int32, int32) int32)(m, G, ep)
	a = m.M
	az = ki
bA:
	if az != 0 {
		goto bB
	}
	br = 33
	bs = G
	bt = 0
	goto y
R:
	e = 1
	f = 33
	goto a
bz:
	kj = m.Env.PyObject_GetAttr(m, G, ep)
	a = m.M
	az = kj
	goto bA
bB:
	er = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < er {
		goto S
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = es
	if es != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	kk = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = kl
	aA = Fn1906(m, az, d+52, -2147483647)
	a = m.M
	et = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < et {
		goto T
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eu
	if eu != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
T:
	if aA == 0 {
		goto R
	}
	ev = 0
	ew = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[30])))
	kn = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[62])))
	ko = m.Env.PyDict_SetItem(m, km, kn, aA)
	a = m.M
	if !(ev <= ko) {
		j = 33
		k = aA
		l = ev
		n = 0
		goto b
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ex {
		goto U
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ey
	if ey != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
U:
	kp = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[47])))
	H = Fn1905(m, kq)
	a = m.M
	if H == 0 {
		goto V
	}
	kr = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[56])))
	ks = *(*int32)(unsafe.Add(a, uint32(H)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(ks)+72))
	if eA == 0 {
		goto bC
	}
	kt = m.T0[eA].(func(*base.Module, int32, int32) int32)(m, H, ez)
	a = m.M
	aB = kt
bD:
	if aB != 0 {
		goto bE
	}
	eB = 0
	aP = 34
	aQ = H
	aR = eB
	aS = eB
	goto l
V:
	e = 1
	f = 34
	goto a
bC:
	ku = m.Env.PyObject_GetAttr(m, H, ez)
	a = m.M
	aB = ku
	goto bD
bE:
	eC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eC {
		goto W
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eD
	if eD != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	kv = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = kw
	aC = Fn1906(m, aB, d+52, -2147483647)
	a = m.M
	eE = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < eE {
		goto X
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eF
	if eF != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
X:
	if aC == 0 {
		goto V
	}
	eG = 0
	eH = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[30])))
	ky = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[63])))
	kz = m.Env.PyDict_SetItem(m, kx, ky, aC)
	a = m.M
	if !(eG <= kz) {
		j = 34
		k = aC
		l = eG
		n = 0
		goto b
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eI {
		goto Y
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eJ
	if eJ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
Y:
	kA = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[47])))
	I = Fn1905(m, kB)
	a = m.M
	if I == 0 {
		goto Z
	}
	kC = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[56])))
	kD = *(*int32)(unsafe.Add(a, uint32(I)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(kD)+72))
	if eL == 0 {
		goto bF
	}
	kE = m.T0[eL].(func(*base.Module, int32, int32) int32)(m, I, eK)
	a = m.M
	aD = kE
bG:
	if aD != 0 {
		goto bH
	}
	hW = 37
	hX = I
	goto bx
Z:
	e = 1
	f = 37
	goto a
bF:
	kF = m.Env.PyObject_GetAttr(m, I, eK)
	a = m.M
	aD = kF
	goto bG
bH:
	eM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eM {
		goto aa
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eN
	if eN != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	kG = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = kH
	aE = Fn1906(m, aD, d+52, -2147483647)
	a = m.M
	eO = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eO {
		goto ab
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eP
	if eP != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ab:
	if aE == 0 {
		goto Z
	}
	eQ = 0
	eR = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[30])))
	kJ = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[65])))
	kK = m.Env.PyDict_SetItem(m, kI, kJ, aE)
	a = m.M
	if !(eQ <= kK) {
		j = 37
		k = aE
		l = eQ
		n = 0
		goto b
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eS {
		goto ac
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = eT
	if eT != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
ac:
	cb = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[30])))
	kM = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[66])))
	kN = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[67])))
	kO = m.Env.PyDict_SetItem(m, kL, kM, kN)
	a = m.M
	if !(0 <= kO) {
		e = 1
		f = 38
		goto a
	}
	cc = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[30])))
	kQ = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[68])))
	kR = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[69])))
	kS = m.Env.PyDict_SetItem(m, kP, kQ, kR)
	a = m.M
	if !(0 <= kS) {
		e = 1
		f = 39
		goto a
	}
	kT = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[47])))
	J = Fn1905(m, kU)
	a = m.M
	if J == 0 {
		goto ad
	}
	kV = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[56])))
	kW = *(*int32)(unsafe.Add(a, uint32(J)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(kW)+72))
	if eV == 0 {
		goto bI
	}
	kX = m.T0[eV].(func(*base.Module, int32, int32) int32)(m, J, eU)
	a = m.M
	aF = kX
bJ:
	if aF != 0 {
		goto bK
	}
	br = 40
	bs = J
	bt = 0
	goto y
ad:
	e = 1
	f = 40
	goto a
bI:
	kY = m.Env.PyObject_GetAttr(m, J, eU)
	a = m.M
	aF = kY
	goto bJ
bK:
	eW = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eW {
		goto ae
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eX
	if eX != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	kZ = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = k0
	aG = Fn1906(m, aF, d+52, -2147483647)
	a = m.M
	eY = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eY {
		goto af
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eZ
	if eZ != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
af:
	if aG == 0 {
		goto ad
	}
	e0 = 0
	e1 = m.G1
	k1 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[30])))
	k2 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[71])))
	k3 = m.Env.PyDict_SetItem(m, k1, k2, aG)
	a = m.M
	if !(e0 <= k3) {
		j = 40
		k = aG
		l = e0
		n = 0
		goto b
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < e2 {
		goto ag
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = e3
	if e3 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ag:
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 0
	k4 = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[72])))
	aH = Fn1906(m, k5, d+52, -2147483648)
	a = m.M
	if aH == 0 {
		e = 1
		f = 43
		goto a
	}
	bF = 0
	e4 = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[30])))
	k7 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[73])))
	k8 = m.Env.PyDict_SetItem(m, k6, k7, aH)
	a = m.M
	if !(bF <= k8) {
		j = 43
		k = aH
		l = 0
		n = bF
		goto b
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < e5 {
		goto ah
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = e6
	if e6 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ah:
	k9 = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[74])))
	g = Fn1907(m, la)
	a = m.M
	if g == 0 {
		e = 1
		f = 46
		goto a
	}
	aY = 46
	h = Fn1908(m, g)
	a = m.M
	if h == 0 {
		j = aY
		k = g
		l = 0
		n = bF
		goto b
	}
	cd = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[75])))
	lb = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[76])))
	lc = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[77])))
	b = Fn1909(m, h, g, e7, e7, lb, lc)
	a = m.M
	if b == 0 {
		j = aY
		k = g
		l = h
		n = bF
		goto b
	}
	ld = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[74])))
	if g == e8 {
		goto bL
	}
	e9 = 0
	le = m.G1
	lf = m.Env.PyDict_SetItemString(m, b, le+88903, e8)
	a = m.M
	if !(e9 <= lf) {
		aK = aY
		aL = g
		aM = h
		aN = b
		aO = e9
		goto g
	}
bL:
	fa = 0
	aZ = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[78])))
	lh = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[76])))
	li = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[30])))
	lj = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[79])))
	K = Fn1910(m, aZ+730768, lg, fa, lh, li, lj)
	a = m.M
	if K == 0 {
		o = 54
		i = g
		p = h
		q = b
		r = fa
		s = 0
		goto c
	}
	lk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, K)
	a = m.M
	ll = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lm = m.G9
	ln = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[80])))
	if ll != lm {
		goto bM
	}
	lo = m.Env.PyDict_SetItem(m, b, fb, K)
	a = m.M
	fc = lo
bN:
	fd = 0
	if fd <= fc {
		goto bO
	}
	o = 54
	i = g
	p = h
	q = b
	r = K
	s = fd
	goto c
bM:
	lp = m.Env.PyObject_SetItem(m, b, fb, K)
	a = m.M
	fc = lp
	goto bN
bO:
	fe = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fe {
		goto ai
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ff
	if ff != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ai:
	fg = 0
	a0 = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[81])))
	lr = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[76])))
	ls = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[30])))
	lt = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[82])))
	L = Fn1910(m, a0+730784, lq, fg, lr, ls, lt)
	a = m.M
	if L == 0 {
		o = 65
		i = g
		p = h
		q = b
		r = fg
		s = 0
		goto c
	}
	lu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, L)
	a = m.M
	lv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lw = m.G9
	lx = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[83])))
	if lv != lw {
		goto bP
	}
	ly = m.Env.PyDict_SetItem(m, b, fh, L)
	a = m.M
	fi = ly
bQ:
	fj = 0
	if fj <= fi {
		goto bR
	}
	o = 65
	i = g
	p = h
	q = b
	r = L
	s = fj
	goto c
bP:
	lz = m.Env.PyObject_SetItem(m, b, fh, L)
	a = m.M
	fi = lz
	goto bQ
bR:
	fk = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fk {
		goto aj
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fl
	if fl != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aj:
	fm = 0
	a1 = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[84])))
	lB = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[76])))
	lC = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[30])))
	lD = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[85])))
	N = Fn1910(m, a1+730800, lA, fm, lB, lC, lD)
	a = m.M
	if N == 0 {
		o = 68
		i = g
		p = h
		q = b
		r = fm
		s = 0
		goto c
	}
	lE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, N)
	a = m.M
	lF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lG = m.G9
	lH = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[86])))
	if lF != lG {
		goto bS
	}
	lI = m.Env.PyDict_SetItem(m, b, fn, N)
	a = m.M
	fo = lI
bT:
	fp = 0
	if fp <= fo {
		goto bU
	}
	o = 68
	i = g
	p = h
	q = b
	r = N
	s = fp
	goto c
bS:
	lJ = m.Env.PyObject_SetItem(m, b, fn, N)
	a = m.M
	fo = lJ
	goto bT
bU:
	fq = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fq {
		goto ak
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fr
	if fr != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ak:
	fs = 0
	a2 = m.G1
	lK = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[87])))
	lL = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[76])))
	lM = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[30])))
	lN = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[88])))
	O = Fn1910(m, a2+730816, lK, fs, lL, lM, lN)
	a = m.M
	if O == 0 {
		o = 71
		i = g
		p = h
		q = b
		r = fs
		s = 0
		goto c
	}
	lO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, O)
	a = m.M
	lP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lQ = m.G9
	lR = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[89])))
	if lP != lQ {
		goto bV
	}
	lS = m.Env.PyDict_SetItem(m, b, ft, O)
	a = m.M
	fu = lS
bW:
	fv = 0
	if fv <= fu {
		goto bX
	}
	o = 71
	i = g
	p = h
	q = b
	r = O
	s = fv
	goto c
bV:
	lT = m.Env.PyObject_SetItem(m, b, ft, O)
	a = m.M
	fu = lT
	goto bW
bX:
	fw = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fw {
		goto al
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fx
	if fx != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
al:
	fy = 0
	a3 = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[90])))
	lV = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[76])))
	lW = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[30])))
	lX = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[91])))
	P = Fn1910(m, a3+730832, lU, fy, lV, lW, lX)
	a = m.M
	if P == 0 {
		o = 79
		i = g
		p = h
		q = b
		r = fy
		s = 0
		goto c
	}
	lY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	lZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	l1 = m.G9
	l2 = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[92])))
	if lZ != l1 {
		goto bY
	}
	l3 = m.Env.PyDict_SetItem(m, b, fz, P)
	a = m.M
	fA = l3
bZ:
	fB = 0
	if fB <= fA {
		goto b0
	}
	o = 79
	i = g
	p = h
	q = b
	r = P
	s = fB
	goto c
bY:
	l4 = m.Env.PyObject_SetItem(m, b, fz, P)
	a = m.M
	fA = l4
	goto bZ
b0:
	fC = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fC {
		goto am
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fD
	if fD != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
am:
	fE = 0
	a4 = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[93])))
	l6 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[76])))
	l7 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[30])))
	l8 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[94])))
	Q = Fn1910(m, a4+730848, l5, fE, l6, l7, l8)
	a = m.M
	if Q == 0 {
		o = 97
		i = g
		p = h
		q = b
		r = fE
		s = 0
		goto c
	}
	l9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Q)
	a = m.M
	ma = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mb = m.G9
	mc = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[95])))
	if ma != mb {
		goto b1
	}
	md = m.Env.PyDict_SetItem(m, b, fF, Q)
	a = m.M
	fG = md
b2:
	fH = 0
	if fH <= fG {
		goto b3
	}
	o = 97
	i = g
	p = h
	q = b
	r = Q
	s = fH
	goto c
b1:
	me = m.Env.PyObject_SetItem(m, b, fF, Q)
	a = m.M
	fG = me
	goto b2
b3:
	fI = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fI {
		goto an
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fJ
	if fJ != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
an:
	fK = 0
	a5 = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[96])))
	mg = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[76])))
	mh = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[30])))
	mi = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[97])))
	R = Fn1910(m, a5+730864, mf, fK, mg, mh, mi)
	a = m.M
	if R == 0 {
		o = 102
		i = g
		p = h
		q = b
		r = fK
		s = 0
		goto c
	}
	mj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	mk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ml = m.G9
	mm = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[98])))
	if mk != ml {
		goto b4
	}
	mn = m.Env.PyDict_SetItem(m, b, fL, R)
	a = m.M
	fM = mn
b5:
	fN = 0
	if fN <= fM {
		goto b6
	}
	o = 102
	i = g
	p = h
	q = b
	r = R
	s = fN
	goto c
b4:
	mo = m.Env.PyObject_SetItem(m, b, fL, R)
	a = m.M
	fM = mo
	goto b5
b6:
	fO = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fO {
		goto ao
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fP
	if fP != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ao:
	fQ = 0
	a6 = m.G1
	mp = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[99])))
	mq = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[76])))
	mr = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[30])))
	ms = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[100])))
	S = Fn1910(m, a6+730880, mp, fQ, mq, mr, ms)
	a = m.M
	if S == 0 {
		o = 123
		i = g
		p = h
		q = b
		r = fQ
		s = 0
		goto c
	}
	mt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	mu = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mv = m.G9
	mw = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[101])))
	if mu != mv {
		goto b7
	}
	mx = m.Env.PyDict_SetItem(m, b, fR, S)
	a = m.M
	fS = mx
b8:
	fT = 0
	if fT <= fS {
		goto b9
	}
	o = 123
	i = g
	p = h
	q = b
	r = S
	s = fT
	goto c
b7:
	my = m.Env.PyObject_SetItem(m, b, fR, S)
	a = m.M
	fS = my
	goto b8
b9:
	fU = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fU {
		goto ap
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fV
	if fV != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ap:
	fW = 0
	a7 = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[102])))
	mA = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[76])))
	mB = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[30])))
	mC = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[103])))
	T = Fn1910(m, a7+730896, mz, fW, mA, mB, mC)
	a = m.M
	if T == 0 {
		o = 126
		i = g
		p = h
		q = b
		r = fW
		s = 0
		goto c
	}
	mD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, T)
	a = m.M
	mE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mF = m.G9
	mG = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[104])))
	if mE != mF {
		goto ca
	}
	mH = m.Env.PyDict_SetItem(m, b, fX, T)
	a = m.M
	fY = mH
cb:
	fZ = 0
	if fZ <= fY {
		goto cc
	}
	o = 126
	i = g
	p = h
	q = b
	r = T
	s = fZ
	goto c
ca:
	mI = m.Env.PyObject_SetItem(m, b, fX, T)
	a = m.M
	fY = mI
	goto cb
cc:
	f0 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < f0 {
		goto aq
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = f1
	if f1 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aq:
	f2 = 0
	a8 = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[105])))
	mK = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[76])))
	mL = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[30])))
	mM = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[106])))
	U = Fn1910(m, a8+730912, mJ, f2, mK, mL, mM)
	a = m.M
	if U == 0 {
		o = 129
		i = g
		p = h
		q = b
		r = f2
		s = 0
		goto c
	}
	mN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, U)
	a = m.M
	mO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mP = m.G9
	mQ = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[107])))
	if mO != mP {
		goto cd
	}
	mR = m.Env.PyDict_SetItem(m, b, f3, U)
	a = m.M
	f4 = mR
ce:
	f5 = 0
	if f5 <= f4 {
		goto cf
	}
	o = 129
	i = g
	p = h
	q = b
	r = U
	s = f5
	goto c
cd:
	mS = m.Env.PyObject_SetItem(m, b, f3, U)
	a = m.M
	f4 = mS
	goto ce
cf:
	f6 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < f6 {
		goto ar
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = f7
	if f7 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ar:
	mT = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[75])))
	aj = Fn1911(m, h, mU, g, b)
	a = m.M
	if aj == 0 {
		aK = aY
		aL = g
		aM = h
		aN = b
		aO = 0
		goto g
	}
	mV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aj)
	a = m.M
	f8 = 0
	f9 = m.G1
	mW = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[30])))
	mX = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[75])))
	mY = m.Env.PyDict_SetItem(m, mW, mX, aj)
	a = m.M
	if !(f8 <= mY) {
		o = aY
		i = g
		p = h
		q = b
		r = aj
		s = f8
		goto c
	}
	ga = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ga {
		goto as
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gb
	if gb != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
as:
	gc = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < gc {
		goto at
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = gd
	if gd != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
at:
	ge = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ge {
		goto au
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gf
	if gf != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
au:
	gg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gg {
		goto av
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gh
	if gh != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
av:
	gi = 0
	bG = m.G1
	mZ = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[33])))
	gj = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[44])))
	m0 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[76])))
	m1 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[108])))
	c = Fn1909(m, gi, mZ, gj, gj, m0, m1)
	a = m.M
	if c == 0 {
		e = 1
		f = 136
		goto a
	}
	gk = 139
	a9 = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[109])))
	gl = 0
	m3 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[76])))
	m4 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[30])))
	m5 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[110])))
	y = Fn1910(m, a9+730928, m2, gl, m3, m4, m5)
	a = m.M
	if y == gl {
		z = gk
		A = c
		B = gi
		goto e
	}
	m6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, y)
	a = m.M
	bH = 0
	m7 = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[111])))
	gm = m.Env.PyObject_CallObject(m, m8, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+56)) = gm
	if gm == bH {
		cn = bH
		goto n
	}
	m9 = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[50])))
	gn = Fn1905(m, na)
	a = m.M
	if gn == 0 {
		cn = bH
		goto n
	}
	nb = *(*int32)(unsafe.Add(a, uint32(y)+56))
	*(*int32)(unsafe.Add(a, uint32(nb)+8)) = gn
	nc = m.G2
	*(*int32)(unsafe.Add(a, uint32(y)+72)) = nc + 919
	nd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ne = m.G9
	nf = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[80])))
	if nd != ne {
		goto cg
	}
	ng = m.Env.PyDict_SetItem(m, c, gp, y)
	a = m.M
	gq = ng
ch:
	gr = 0
	if gq < gr {
		cn = gr
		goto n
	}
	gs = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gs {
		goto aw
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gt
	if gt != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aw:
	gu = 170
	ce = 0
	ba = m.G1
	ni = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[112])))
	nj = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[76])))
	nk = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[30])))
	nl = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[113])))
	V = Fn1910(m, ba+730944, ni, ce, nj, nk, nl)
	a = m.M
	if V == ce {
		z = gu
		A = c
		B = ce
		goto e
	}
	nm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	nn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	no = m.G9
	np = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[114])))
	if nn != no {
		goto ci
	}
	nq = m.Env.PyDict_SetItem(m, c, gv, V)
	a = m.M
	gw = nq
cj:
	gx = 0
	if gx <= gw {
		goto ck
	}
	j = gu
	k = c
	l = V
	n = gx
	goto b
n:
	j = gk
	k = c
	l = y
	n = cn
	goto b
cg:
	nh = m.Env.PyObject_SetItem(m, c, gp, y)
	a = m.M
	gq = nh
	goto ch
ci:
	nr = m.Env.PyObject_SetItem(m, c, gv, V)
	a = m.M
	gw = nr
	goto cj
ck:
	gy = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gy {
		goto ax
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gz
	if gz != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ax:
	gA = 173
	cf = 0
	bb = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[115])))
	nt = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[76])))
	nu = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[30])))
	nv = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[116])))
	W = Fn1910(m, bb+730960, ns, cf, nt, nu, nv)
	a = m.M
	if W == cf {
		z = gA
		A = c
		B = cf
		goto e
	}
	nw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	nx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ny = m.G9
	nz = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[117])))
	if nx != ny {
		goto cl
	}
	nA = m.Env.PyDict_SetItem(m, c, gB, W)
	a = m.M
	gC = nA
cm:
	gD = 0
	if gD <= gC {
		goto cn
	}
	j = gA
	k = c
	l = W
	n = gD
	goto b
cl:
	nB = m.Env.PyObject_SetItem(m, c, gB, W)
	a = m.M
	gC = nB
	goto cm
cn:
	gE = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gE {
		goto ay
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gF
	if gF != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ay:
	gG = 178
	cg = 0
	bc = m.G1
	nC = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[118])))
	nD = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[76])))
	nE = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[30])))
	nF = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[119])))
	X = Fn1910(m, bc+730976, nC, cg, nD, nE, nF)
	a = m.M
	if X == cg {
		z = gG
		A = c
		B = cg
		goto e
	}
	nG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	nH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nI = m.G9
	nJ = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[120])))
	if nH != nI {
		goto co
	}
	nK = m.Env.PyDict_SetItem(m, c, gH, X)
	a = m.M
	gI = nK
cp:
	gJ = 0
	if gJ <= gI {
		goto cq
	}
	j = gG
	k = c
	l = X
	n = gJ
	goto b
co:
	nL = m.Env.PyObject_SetItem(m, c, gH, X)
	a = m.M
	gI = nL
	goto cp
cq:
	gK = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gK {
		goto az
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gL
	if gL != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
az:
	gM = 184
	ch = 0
	bd = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[121])))
	nN = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[76])))
	nO = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[30])))
	nP = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[122])))
	Y = Fn1910(m, bd+730992, nM, ch, nN, nO, nP)
	a = m.M
	if Y == ch {
		z = gM
		A = c
		B = ch
		goto e
	}
	nQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Y)
	a = m.M
	nR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nS = m.G9
	nT = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[89])))
	if nR != nS {
		goto cr
	}
	nU = m.Env.PyDict_SetItem(m, c, gN, Y)
	a = m.M
	gO = nU
cs:
	gP = 0
	if gP <= gO {
		goto ct
	}
	j = gM
	k = c
	l = Y
	n = gP
	goto b
cr:
	nV = m.Env.PyObject_SetItem(m, c, gN, Y)
	a = m.M
	gO = nV
	goto cs
ct:
	gQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gQ {
		goto aA
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gR
	if gR != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aA:
	gS = 197
	ci = 0
	be = m.G1
	nW = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[123])))
	nX = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[76])))
	nY = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[30])))
	nZ = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[124])))
	Z = Fn1910(m, be+731008, nW, ci, nX, nY, nZ)
	a = m.M
	if Z == ci {
		z = gS
		A = c
		B = ci
		goto e
	}
	n0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Z)
	a = m.M
	n1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n2 = m.G9
	n3 = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[125])))
	if n1 != n2 {
		goto cu
	}
	n4 = m.Env.PyDict_SetItem(m, c, gT, Z)
	a = m.M
	gU = n4
cv:
	gV = 0
	if gV <= gU {
		goto cw
	}
	j = gS
	k = c
	l = Z
	n = gV
	goto b
cu:
	n5 = m.Env.PyObject_SetItem(m, c, gT, Z)
	a = m.M
	gU = n5
	goto cv
cw:
	gW = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gW {
		goto aB
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gX
	if gX != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aB:
	gY = 210
	cj = 0
	bf = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[126])))
	n7 = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[76])))
	n8 = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[30])))
	n9 = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[127])))
	aa = Fn1910(m, bf+731024, n6, cj, n7, n8, n9)
	a = m.M
	if aa == cj {
		z = gY
		A = c
		B = cj
		goto e
	}
	oa = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aa)
	a = m.M
	ob = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oc = m.G9
	od = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[128])))
	if ob != oc {
		goto cx
	}
	oe = m.Env.PyDict_SetItem(m, c, gZ, aa)
	a = m.M
	g0 = oe
cy:
	g1 = 0
	if g1 <= g0 {
		goto cz
	}
	j = gY
	k = c
	l = aa
	n = g1
	goto b
cx:
	of = m.Env.PyObject_SetItem(m, c, gZ, aa)
	a = m.M
	g0 = of
	goto cy
cz:
	g2 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < g2 {
		goto aC
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = g3
	if g3 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aC:
	g4 = 218
	ck = 0
	bg = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[129])))
	oh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[76])))
	oi = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[30])))
	oj = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[130])))
	ab = Fn1910(m, bg+731040, og, ck, oh, oi, oj)
	a = m.M
	if ab == ck {
		z = g4
		A = c
		B = ck
		goto e
	}
	ok = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	ol = *(*int32)(unsafe.Add(a, uint32(c)+4))
	om = m.G9
	on = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[131])))
	if ol != om {
		goto cA
	}
	oo = m.Env.PyDict_SetItem(m, c, g5, ab)
	a = m.M
	g6 = oo
cB:
	g7 = 0
	if g7 <= g6 {
		goto cC
	}
	j = g4
	k = c
	l = ab
	n = g7
	goto b
cA:
	op = m.Env.PyObject_SetItem(m, c, g5, ab)
	a = m.M
	g6 = op
	goto cB
cC:
	g8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < g8 {
		goto aD
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = g9
	if g9 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aD:
	ha = 472
	cl = 0
	bh = m.G1
	oq = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[132])))
	or = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[76])))
	os = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[30])))
	ot = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[133])))
	ac = Fn1910(m, bh+731056, oq, cl, or, os, ot)
	a = m.M
	if ac == cl {
		z = ha
		A = c
		B = cl
		goto e
	}
	ou = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	ov = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ow = m.G9
	ox = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[134])))
	if ov != ow {
		goto cD
	}
	oy = m.Env.PyDict_SetItem(m, c, hb, ac)
	a = m.M
	hc = oy
cE:
	hd = 0
	if hd <= hc {
		goto cF
	}
	j = ha
	k = c
	l = ac
	n = hd
	goto b
cD:
	oz = m.Env.PyObject_SetItem(m, c, hb, ac)
	a = m.M
	hc = oz
	goto cE
cF:
	he = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < he {
		goto aE
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = hf
	if hf != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aE:
	hg = m.G1
	oA = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[33])))
	oB = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[44])))
	hh = 136
	oC = m.G8
	ak = Fn1911(m, oC, oB, oA, c)
	a = m.M
	if ak == 0 {
		bI = hh
		bJ = c
		goto i
	}
	oD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ak)
	a = m.M
	hi = 0
	hj = m.G1
	oE = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[30])))
	oF = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[44])))
	oG = m.Env.PyDict_SetItem(m, oE, oF, ak)
	a = m.M
	if oG < hi {
		j = hh
		k = c
		l = ak
		n = hi
		goto b
	}
	hk = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hk {
		goto aF
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hl
	if hl != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aF:
	hm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hm {
		goto aG
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hn
	if hn != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aG:
	oH = m.G1
	oI = *(*int32)(unsafe.Add(a, uint32(oH)+uint32(_consts[44])))
	aI = Fn1905(m, oI)
	a = m.M
	if aI == 0 {
		e = 1
		f = 532
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aI
	ho = 532
	hp = 0
	t = m.Env.PyTuple_FromArray(m, d+48, int32(1))
	a = m.M
	if t == 0 {
		hq = 0
		aK = ho
		aL = aI
		aM = hq
		aN = hq
		aO = hp
		goto g
	}
	hr = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < hr {
		goto aH
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = hs
	if hs != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aH:
	ht = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ht {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ht + 1
cG:
	u = Fn1907(m, t)
	a = m.M
	if u == 0 {
		aK = ho
		aL = t
		aM = t
		aN = 0
		aO = hp
		goto g
	}
	hu = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hu {
		goto aI
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hv
	if hv != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aI:
	x = Fn1908(m, u)
	a = m.M
	if x == 0 {
		hY = 532
		hZ = t
		h0 = u
		goto by
	}
	bi = 532
	cm = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[45])))
	oJ = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[76])))
	oK = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[135])))
	v = Fn1909(m, x, u, hw, hw, oJ, oK)
	a = m.M
	if v == 0 {
		j = bi
		k = x
		l = t
		n = u
		goto b
	}
	if u == t {
		goto cH
	}
	hx = 0
	oL = m.G1
	oM = m.Env.PyDict_SetItemString(m, v, oL+88903, t)
	a = m.M
	if oM < hx {
		o = bi
		i = x
		p = t
		q = u
		r = v
		s = hx
		goto c
	}
cH:
	hy = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hy {
		goto aJ
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hz
	if hz != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aJ:
	hA = 0
	C = m.Env.PyList_New(m, hA)
	a = m.M
	if C == 0 {
		o = bi
		i = x
		p = 0
		q = u
		r = v
		s = hA
		goto c
	}
	hB = 0
	bj = m.G1
	oN = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[136])))
	oO = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[76])))
	oP = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[30])))
	oQ = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[137])))
	D = Fn1910(m, bj+731072, oN, hB, oO, oP, oQ)
	a = m.M
	if D == 0 {
		o = 535
		i = x
		p = C
		q = u
		r = v
		s = hB
		goto c
	}
	oR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	oS = m.Env.PyList_Append(m, C, D)
	a = m.M
	oT = *(*int32)(unsafe.Add(a, uint32(v)+4))
	oU = m.G9
	oV = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[117])))
	if oT != oU {
		goto cI
	}
	oW = m.Env.PyDict_SetItem(m, v, hC, D)
	a = m.M
	hD = oW
cJ:
	if 0 <= hD {
		goto cK
	}
	o = 535
	i = x
	p = C
	q = u
	r = v
	s = D
	goto c
cI:
	oX = m.Env.PyObject_SetItem(m, v, hC, D)
	a = m.M
	hD = oX
	goto cJ
cK:
	hE = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hE {
		goto aK
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hF
	if hF != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aK:
	oY = m.G1
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[45])))
	ad = Fn1911(m, x, oZ, u, v)
	a = m.M
	if ad == 0 {
		aK = bi
		aL = x
		aM = C
		aN = u
		aO = v
		goto g
	}
	o0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	Fn1913(m, C, ad)
	a = m.M
	hG = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hG {
		goto aL
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = hH
	if hH != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aL:
	hI = 0
	hJ = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[30])))
	o2 = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[45])))
	o3 = m.Env.PyDict_SetItem(m, o1, o2, ad)
	a = m.M
	if o3 < hI {
		o = bi
		i = x
		p = hI
		q = u
		r = v
		s = ad
		goto c
	}
	hK = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hK {
		goto aM
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = hL
	if hL != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aM:
	hM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hM {
		goto aN
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hN
	if hN != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aN:
	hO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hO {
		goto aO
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hP
	if hP != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aO:
	hQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hQ {
		goto aP
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hR
	if hR != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aP:
	aJ = m.Env.PyDict_New(m)
	a = m.M
	if aJ == 0 {
		goto d
	}
	hS = 0
	hT = m.G1
	o4 = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[30])))
	o5 = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[138])))
	o6 = m.Env.PyDict_SetItem(m, o4, o5, aJ)
	a = m.M
	if !(hS <= o6) {
		aP = 1
		aQ = aJ
		aR = 0
		aS = hS
		goto l
	}
	hU = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < hU {
		goto f
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = hV
	if hV != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	goto f
aU:
	pe = m.Env.PyErr_Occurred(m)
	a = m.M
	if pe != 0 {
		goto f
	}
	pf = m.G1
	pg = m.G3
	ph = *(*int32)(unsafe.Add(a, uint32(pg)))
	m.Env.PyErr_SetString(m, ph, pf+41235)
	a = m.M
	goto f
aW:
	io = 0
	goto aX
}
func Fn4323(m *base.Module, l0 int32) int32 {
	a := m.M
	var i2, n, i3, cU, i4, i5, i6, cV, cW, bz, bX, cX, cY, cZ, c0, c1 int32
	var c2, bY, i7, i8, i9, ja, bZ, c3, b0, c4, jb, c5, b1, jc, c6, jd int32
	var c7, c8, c9, da, db, dc, dd, b2, x, aZ, de, df, b3, je, jf, aA int32
	var bA, ai, jg, jh, dg, dh, ji, di, dj, b4, a0, jj, jk, b5, bB, b6 int32
	var b7, bC, bD, b8, b9, bE, ca, jl, jm, dk, dl, bF, jn, bG, dm, dn int32
	var jo, do, dp, cb, bH, dq, jp, dr, ds, cc, cd, dt, du, dv, dw, dx int32
	var ce, dy, dz, jq, jr, js, dA, jt, dB, ju, dC, a1, dD, dE, dF, dG int32
	var jv, jw, cf, jx, jy, jz, dH, dI, dJ, dK, dL, dM, dN, jA, jB, jC int32
	var jD, jE, cg, jF, jG, jH, jI, ch, jJ, jK, dO, jL, jM, jN, dP, jO int32
	var dQ, dR, jP, jQ, jR, jS, jT, jU, ci, jV, jW, bI, jX, L, dS, dT int32
	var bJ, dU, aB, dV, jY, jZ, j0, dW, dX, aC, dY, j1, j2, j3, dZ, d0 int32
	var d1, d2, a2, j4, j5, j6, cj, j7, r, a3, d3, d4, d5, d6, N, d7 int32
	var aD, d8, j8, j9, ka, d9, ea, aE, eb, kb, kc, kd, ec, ed, aF, ee int32
	var ke, kf, kg, ef, eg, aG, eh, kh, ki, kj, ei, ej, aH, ek, kk, kl int32
	var km, el, em, en, eo, ep, kn, ck, eq, ko, aj, er, kp, es, aI, et int32
	var kq, kr, ks, eu, ev, ew, ex, ey, kt, cl, ez, ku, ak, eA, kv, eB int32
	var aJ, eC, kw, kx, ky, eD, eE, eF, eG, eH, kz, cm, eI, kA, al, eJ int32
	var kB, eK, aK, eL, kC, kD, kE, eM, eN, eO, eP, eQ, kF, cn, eR, kG int32
	var am, eS, kH, eT, aL, eU, kI, kJ, kK, eV, eW, eX, eY, eZ, kL, co int32
	var e0, kM, an, e1, kN, e2, aM, e3, kO, kP, kQ, e4, e5, e6, e7, e8 int32
	var kR, cp, e9, kS, ao, fa, kT, fb, aN, fc, kU, kV, kW, fd, fe, ff int32
	var fg, fh, kX, cq, fi, kY, ap, fj, kZ, fk, aO, fl, k0, k1, k2, fm int32
	var fn, fo, fp, fq, k3, cr, fr, k4, aq, fs, k5, ft, aP, fu, k6, k7 int32
	var k8, fv, fw, fx, fy, fz, k9, cs, ct, la, ar, fA, lb, lc, aQ, fB int32
	var fC, ld, le, lf, fD, fE, fF, fG, lg, lh, aR, cu, fH, s, fI, fJ int32
	var fK, c, cv, fL, fM, d, cw, C, cx, fN, li, lj, b, cy, fO, lk int32
	var ll, fP, fQ, cz, f, fR, t, fS, fT, lm, ln, lo, fU, fV, lp, lq int32
	var lr, fW, fX, ls, lt, lu, fY, fZ, lv, lw, lx, f0, f1, ly, lz, lA int32
	var lB, lC, lD, f2, lE, lF, f3, f4, f5, f6, G, f7, f8, f9, lG, lH int32
	var lI, cA, ga, lJ, lK, lL, a4, lM, lN, lO, lP, O, lQ, lR, a5, lS int32
	var lT, lU, gb, lV, lW, gc, gd, ge, gf, H, gg, gh, gi, lX, lY, lZ int32
	var cB, gj, l1, l2, l3, a6, l4, l5, l6, l7, I, l8, l9, ma, cC, gk int32
	var a7, mb, mc, md, gl, me, mf, gm, gn, gp, gq, J, gr, gs, gt, mg int32
	var mh, mi, cD, gu, mj, mk, ml, a8, mm, mn, mo, mp, P, mq, mr, a9 int32
	var ms, mt, mu, gv, mv, mw, gw, gx, gy, gz, W, gA, cE, gB, mx, my int32
	var mz, ba, mA, mB, mC, mD, Q, mE, mF, bb, mG, mH, mI, gC, mJ, mK int32
	var gD, gE, gF, gG, D, gH, gI, gJ, mL, mM, mN, gK, gL, mO, mP, mQ int32
	var gM, mR, mS, mT, bc, mU, mV, mW, mX, ad, mY, bd, as, gN, gO, mZ int32
	var m0, m1, gP, m2, m3, gQ, gR, gS, gT, E, gU, gV, gW, m4, m5, m6 int32
	var gX, gY, m7, m8, m9, gZ, na, nb, nc, be, nd, ne, nf, ng, ae, nh int32
	var bf, at, g0, g1, ni, nj, nk, g2, nl, nm, g3, g4, g5, g6, F, g7 int32
	var g8, g9, nn, no, np, ha, hb, nq, nr, ns, hc, nt, nu, nv, bg, nw int32
	var nx, ny, nz, af, nA, bh, au, hd, he, nB, nC, nD, hf, nE, nF, hg int32
	var hh, hi, hj, nG, nH, ag, hk, nI, hl, hm, hn, ho, nJ, nK, nL, hp int32
	var hq, hr, hs, ht, hu, hv, hw, aS, hx, bK, nM, hy, nN, nO, q, X int32
	var hz, hA, hB, nP, nQ, nR, cF, bi, nS, nT, nU, nV, Y, nW, bj, nX int32
	var nY, nZ, hC, n0, n1, hD, hE, hF, hG, cG, Z, hH, hI, n2, n3, n4 int32
	var hJ, bk, n5, n6, n7, n8, aa, n9, bl, oa, ob, oc, hK, od, oe, hL int32
	var hM, hN, hO, K, hP, cH, hQ, of, og, oh, hR, hS, oi, oj, ok, cI int32
	var bm, ol, om, on, oo, ab, op, bn, oq, or, os, hT, ot, ou, hU, hV int32
	var hW, hX, hY, ov, ow, hZ, ox, av, oy, h0, h1, oz, oA, oB, h2, h3 int32
	var h4, h5, h6, oC, oD, bo, oE, oF, aT, h7, h8, h9, ia, oG, oH, oI int32
	var ib, ic, ac, id, ie, oJ, oK, oL, ig, ih, oM, oN, oO, cJ, bp, oP int32
	var oQ, oR, oS, ah, oT, bq, ii, ij, oU, oV, oW, ik, il, im, oX, oY int32
	var br, oZ, aU, in, io, ip, iq, o0, o1, o2, ir, is, aV, it, iu, o3 int32
	var o4, o5, iv, iw, cK, ix, iy, aW, aX, aY, cL, bL, bM, bN, iz, cM int32
	var cN, cO, cP, bs, bt, y, z, A, B, iA, iB, iC, iD, iE, iF, u int32
	var v, w, bO, g, h, e, i, j, k, l, iG, iH, bP, bQ, bR, bS int32
	var bT, bU, iI, iJ, bu, bv, bw, bx, by, R, S, T, U, V, iK, iL int32
	var aw, ax, ay, az, iM, iN, iO, iP, bV, iQ, iR, iS, o6, o7, o8, cQ int32
	var cR, iT, iU, iV, iW, o, p, o9, iX, pa, pb, cS, iY, bW, pc, iZ int32
	var i0, pd, pe, pf, pg, ph, pi, i1, cT int32
	var pj int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = jb, lQ, lR, l8, l9, mq, mr, mE, mF, mY, nh, nA, nI, nW, n9, op
	_, _ = oy, oT
	i2 = m.G0
	n = i2 - 256
	m.G0 = n
	i3 = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[139])))
	if cU == 0 {
		goto aT
	}
	if cU != l0 {
		goto aU
	}
	cT = 0
B:
	m.G0 = n + 256
	return cT
aT:
	cV = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cV {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cV + 1
aV:
	cW = m.G1
	*(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[139]))) = l0
	bz = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[140]))) = bz
	bX = 0
	if bz != 0 {
		goto aW
	}
	o = bX
	p = 1
b:
	o9 = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[139])))
	if iX == 0 {
		goto aX
	}
	pa = m.G1
	pb = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[140])))
	if o^1|base.B2i32(pb == 0) != 0 {
		bW = iX
		goto aY
	}
	cS = m.G1
	Fn4343(m, cS+25451, p, cS+2051)
	a = m.M
	iY = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[139])))
	if iY == 0 {
		goto f
	}
	bW = iY
aY:
	pc = m.G1
	*(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[139]))) = 0
	iZ = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < iZ {
		goto f
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = i0
	if i0 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
f:
	ph = m.G1
	pi = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[139])))
	if pi != 0 {
		goto aZ
	}
	i1 = -1
a0:
	cT = i1
	goto B
aU:
	i4 = m.G1
	i5 = m.G6
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	m.Env.PyErr_SetString(m, i6, i4+102857)
	a = m.M
	cT = -1
	goto B
aW:
	cX = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < cX {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = cX + 1
a1:
	cY = m.G1
	cZ = m.Env.PyImport_AddModuleRef(m, cY+20945)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[141]))) = cZ
	if cZ == 0 {
		o = bX
		p = 1
		goto b
	}
	c0 = m.G1
	c1 = m.Env.PyImport_AddModuleRef(m, c0+68928)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[142]))) = c1
	if c1 == 0 {
		o = bX
		p = 1
		goto b
	}
	c2 = 0
	bY = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[139])))
	i8 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[141])))
	i9 = m.Env.PyObject_SetAttrString(m, i7, bY+88571, i8)
	a = m.M
	if !(c2 <= i9) {
		o = c2
		p = 1
		goto b
	}
	ja = m.G7
	bZ = *(*int32)(unsafe.Add(a, uint32(ja)))
	if bZ&-65536 == 51314688 {
		goto a2
	}
	c3 = 16
	*(*int32)(unsafe.Add(a, uint32(n+32))) = int32(uint32(bZ) >> 24)
	*(*int32)(unsafe.Add(a, uint32(n+36))) = int32(uint32(bZ)>>(uint(c3)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = 64424509443
	b0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = b0 + 25456
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = b0 + 58132
	c4 = n + 48
	jb = m.Env.PyOS_snprintf(m, c4, int32(200), b0+79590, n+c3)
	a = m.M
	c5 = 1
	b1 = 0
	jc = m.Env.PyErr_WarnEx(m, b1, c4, c5)
	a = m.M
	if jc < b1 {
		o = b1
		p = c5
		goto b
	}
a2:
	c6 = 0
	jd = m.G1
	c7 = m.Env.PyTuple_New(m, c6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[143]))) = c7
	if c7 == 0 {
		o = c6
		p = 1
		goto b
	}
	c8 = 0
	c9 = m.G1
	da = m.Env.PyBytes_FromStringAndSize(m, c9+107423, c8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[144]))) = da
	if da == 0 {
		o = c8
		p = 1
		goto b
	}
	db = 0
	dc = m.G1
	dd = m.Env.PyUnicode_FromStringAndSize(m, dc+107423, db)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[145]))) = dd
	if dd == 0 {
		o = db
		p = 1
		goto b
	}
	b2 = 0
	x = m.Env.PyBytes_FromStringAndSize(m, b2, int32(3161))
	a = m.M
	if x == b2 {
		o = b2
		p = 1
		goto b
	}
	aZ = x + 16
	de = 0
	df = de
	b3 = de
a3:
	je = m.G1
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(je+315936+b3))))
	aA = df
	bA = jf | 65280
	ai = b3 + 1
a4:
	if bA&1 == 0 {
		goto a5
	}
	jg = m.G1
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(jg+315936+ai))))
	*(*uint8)(unsafe.Add(a, uint32(aZ+aA))) = uint8(jh)
	dg = 1
	bC = aA + dg
	bD = ai + dg
a6:
	if 3161 <= uint32(bC) {
		goto a7
	}
	if bA&512 == 0 {
		df = bC
		b3 = bD
		goto a3
	}
	aA = bC
	bA = int32(uint32(bA) >> 1)
	ai = bD
	goto a4
a7:
	if bD != 2021 {
		goto a8
	}
	b8 = 0
	b9 = b8
	bE = b8
	ca = b8
a9:
	jl = m.G1
	jm = int32(*(*uint16)(unsafe.Add(a, uint32(jl+315376+bE))))
	dk = jm & 1023
	dl = 0
	bF = m.Env.PyUnicode_DecodeUTF8(m, aZ+b9, dk, dl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = bF
	if bF == dl {
		bG = bF
		goto C
	}
	if uint32(ca) < 25 {
		bG = bF
		goto C
	}
	m.Env.PyUnicode_InternInPlace(m, n+48)
	a = m.M
	jn = *(*int32)(unsafe.Add(a, uint32(n)+48))
	bG = jn
C:
	if bG != 0 {
		goto ba
	}
	dm = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dm {
		goto D
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dn
	if dn != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
D:
	o = 0
	p = 1
	goto b
a5:
	dh = ai + 2
	ji = m.G1
	di = ji + 315936 + ai
	dj = int32(*(*int8)(unsafe.Add(a, uint32(di))))
	b4 = dj & 255
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(di+1))))
	if dj <= -1 {
		goto bb
	}
	b5 = dh
	bB = a0
	b6 = b4
E:
	b7 = bB + 3
	if b7 == 0 {
		goto bc
	}
	base.MemoryCopy(m, aZ+aA, aZ+(aA-(b6+bB))+-3, b7)
bc:
	bC = b7 + aA
	bD = b5
	goto a6
bb:
	if !(base.I32_extend8_s(a0) < 0) {
		b5 = dh
		bB = a0 & 31
		b6 = a0<<2&384 + b4
		goto E
	}
	jj = m.G1
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(jj+315936+ai+2))))
	b5 = ai + 3
	bB = jk
	b6 = a0<<7&16256 + b4
	goto E
F:
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	o = iV
	p = iW
	goto b
a8:
	o6 = m.G1
	o7 = m.G6
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)))
	m.Env.PyErr_SetString(m, o8, o6+78094)
	a = m.M
	cQ = 0
	cR = 1
	iT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < iT {
		o = cQ
		p = cR
		goto b
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = iU
	if iU != 0 {
		o = cQ
		p = cR
		goto b
	}
	iV = cQ
	iW = cR
	goto F
bd:
	cb = do
	bH = -44
be:
	dq = m.G1
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(dq+315888+bH+44))))
	dr = jp & 63
	ds = m.Env.PyBytes_FromStringAndSize(m, aZ+cb, dr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dq+944212+bH+712))) = ds
	if ds != 0 {
		goto bf
	}
	cc = 0
	cd = 1
	dt = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dt {
		o = cc
		p = cd
		goto b
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = du
	if du == 0 {
		iV = cc
		iW = cd
		goto F
	}
	o = cc
	p = cd
	goto b
ba:
	jo = m.G1
	*(*int32)(unsafe.Add(a, uint32(jo+944212+bE+164))) = bG
	do = b9 + dk
	dp = ca + 1
	if dp != 126 {
		b9 = do
		bE = bE + 4
		ca = dp
		goto a9
	}
	goto bd
bg:
	dw = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dw {
		goto G
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dx
	if dx != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
G:
	ce = 164
bh:
	dy = 0
	dz = 1
	jq = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(jq+944212+ce)))
	js = m.Env.PyObject_Hash(m, jr)
	a = m.M
	if js == -1 {
		o = dy
		p = dz
		goto b
	}
	dA = ce + 4
	if dA != 712 {
		ce = dA
		goto bh
	}
	jt = m.G1
	dB = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[146]))) = dB
	if dB == 0 {
		o = dy
		p = dz
		goto b
	}
	ju = m.G8
	*(*int32)(unsafe.Add(a, uint32(n))) = ju
	dC = 1
	a1 = m.Env.PyTuple_Pack(m, dC, n)
	a = m.M
	if a1 == 0 {
		goto bi
	}
	dD = m.G1
	dE = Fn4324(m, 0, dD+769760, a1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[147]))) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dF {
		cf = dE
		goto bj
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = dG
	if dG != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
bk:
	jv = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[147])))
	cf = jw
bj:
	if cf != 0 {
		dH = cf
		goto H
	}
bi:
	jx = m.Env.PyErr_Occurred(m)
	a = m.M
	if jx == 0 {
		goto bl
	}
	o = 1
	p = dC
	goto b
bf:
	dv = bH + 4
	if dv != 0 {
		cb = cb + dr
		bH = dv
		goto be
	}
	goto bg
H:
	dI = m.G1
	dJ = 0
	dK = Fn4324(m, dH, dI+769848, dJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[148]))) = dK
	if dK == dJ {
		goto bm
	}
	dL = m.G1
	dM = 0
	dN = Fn4324(m, dM, dL+769868, dM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[149]))) = dN
	if dN != 0 {
		goto bn
	}
bm:
	jA = m.Env.PyErr_Occurred(m)
	a = m.M
	if jA != 0 {
		goto d
	}
bn:
	jB = m.Env.PyErr_Occurred(m)
	a = m.M
	if jB != 0 {
		goto d
	}
	jC = m.Env.PyErr_Occurred(m)
	a = m.M
	if jC != 0 {
		goto d
	}
	jD = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[150])))
	if jE == 0 {
		goto bo
	}
	cg = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[139])))
	jG = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[151])))
	jH = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[152])))
	jI = m.Env.PyObject_SetAttr(m, jF, jG, jH)
	a = m.M
	if jI < 0 {
		goto d
	}
bo:
	ch = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if ch == 0 {
		goto d
	}
	jJ = m.G1
	jK = m.Env.PyDict_GetItemString(m, ch, jJ+25456)
	a = m.M
	if jK != 0 {
		goto bp
	}
	dO = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[139])))
	jM = m.Env.PyDict_SetItemString(m, ch, dO+25456, jL)
	a = m.M
	if jM < 0 {
		goto d
	}
bp:
	jN = Fn4325(m)
	a = m.M
	if jN < 0 {
		goto d
	}
	dP = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = jO
	dQ = 1
	dR = m.Env.PyTuple_FromArray(m, n+48, dQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[153]))) = dR
	if dR != 0 {
		goto bq
	}
	o = 1
	p = dQ
	goto b
bl:
	jy = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[147])))
	dH = jz
	goto H
d:
	iS = 1
	o = iS
	p = iS
	goto b
bq:
	jP = Fn4326(m)
	a = m.M
	if jP < 0 {
		goto d
	}
	jQ = Fn4327(m)
	a = m.M
	if jQ < 0 {
		goto d
	}
	jR = Fn4328(m)
	a = m.M
	if jR < 0 {
		goto d
	}
	jS = Fn4329(m)
	a = m.M
	if jS < 0 {
		goto d
	}
	jT = Fn4330(m)
	a = m.M
	if jT < 0 {
		goto d
	}
	jU = Fn4331(m)
	a = m.M
	if jU < 0 {
		goto d
	}
	ci = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = jV
	jW = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(n)+52)) = jW
	bI = 0
	jX = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[156])))
	L = Fn4332(m, jX, n+48, 2, bI, bI)
	a = m.M
	if L == bI {
		goto d
	}
	dS = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[155])))
	bJ = 1
	dU = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[154])))
	aB = Fn4333(m, L, dU)
	a = m.M
	if aB == 0 {
		u = bJ
		v = L
		w = bI
		goto c
	}
	dV = 0
	jY = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[140])))
	j0 = m.Env.PyDict_SetItem(m, jZ, dU, aB)
	a = m.M
	if j0 < dV {
		y = aB
		z = bJ
		A = L
		B = dV
		goto e
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dW {
		goto I
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dX
	if dX != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
I:
	aC = Fn4333(m, L, dT)
	a = m.M
	if aC == 0 {
		bs = bJ
		bt = L
		goto i
	}
	dY = 0
	j1 = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[140])))
	j3 = m.Env.PyDict_SetItem(m, j2, dT, aC)
	a = m.M
	if j3 < dY {
		y = aC
		z = bJ
		A = L
		B = dY
		goto e
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dZ {
		goto J
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = d0
	if d0 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
J:
	d1 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < d1 {
		goto K
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = d2
	if d2 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
K:
	a2 = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = j4
	pj = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(n)+52)) = pj
	j5 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(n)+60)) = j5
	j6 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = j6
	cj = 0
	j7 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[161])))
	r = Fn4332(m, j7, n+48, 5, cj, cj)
	a = m.M
	if r != 0 {
		goto br
	}
	o = 1
	p = 2
	goto b
j:
	if ax == 0 {
		goto l
	}
	iM = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < iM {
		goto l
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = iN
	if iN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
l:
	if az == 0 {
		goto m
	}
	iO = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < iO {
		goto m
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = iP
	if iP != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
m:
	bV = 1
	if ay == 0 {
		o = bV
		p = aw
		goto b
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < iQ {
		o = bV
		p = aw
		goto b
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = iR
	if iR != 0 {
		o = bV
		p = aw
		goto b
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	o = bV
	p = aw
	goto b
g:
	iK = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < iK {
		aw = R
		ax = S
		ay = T
		az = U
		goto j
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = iL
	if iL != 0 {
		aw = R
		ax = S
		ay = T
		az = U
		goto j
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	aw = R
	ax = S
	ay = T
	az = U
	goto j
k:
	if by == 0 {
		aw = bu
		ax = bv
		ay = bw
		az = bx
		goto j
	}
	R = bu
	S = bv
	T = bw
	U = bx
	V = by
	goto g
L:
	iI = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < iI {
		bu = bQ
		bv = bR
		bw = bS
		bx = bT
		by = bU
		goto k
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = iJ
	if iJ != 0 {
		bu = bQ
		bv = bR
		bw = bS
		bx = bT
		by = bU
		goto k
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	bu = bQ
	bv = bR
	bw = bS
	bx = bT
	by = bU
	goto k
a:
	iG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < iG {
		goto M
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = iH
	if iH != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
M:
	if g == 0 {
		bu = h
		bv = i
		bw = j
		bx = k
		by = l
		goto k
	}
	bP = g
	bQ = h
	bR = i
	bS = j
	bT = k
	bU = l
	goto L
c:
	bO = 0
	g = bO
	h = u
	e = v
	i = bO
	j = w
	k = bO
	l = bO
	goto a
N:
	iF = 0
	g = iA
	h = iB
	e = iC
	i = iF
	j = iD
	k = iE
	l = iF
	goto a
e:
	iA = y
	iB = z
	iC = A
	iD = B
	iE = 0
	goto N
i:
	u = bs
	v = bt
	w = 0
	goto c
br:
	a3 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[160])))
	d4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[159])))
	d5 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[162])))
	d6 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[158])))
	N = 2
	d7 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[157])))
	aD = Fn4333(m, r, d7)
	a = m.M
	if aD == 0 {
		u = N
		v = r
		w = cj
		goto c
	}
	d8 = 0
	j8 = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[140])))
	ka = m.Env.PyDict_SetItem(m, j9, d7, aD)
	a = m.M
	if ka < d8 {
		y = aD
		z = N
		A = r
		B = d8
		goto e
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < d9 {
		goto O
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ea
	if ea != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
O:
	aE = Fn4333(m, r, d6)
	a = m.M
	if aE == 0 {
		bs = N
		bt = r
		goto i
	}
	eb = 0
	kb = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[140])))
	kd = m.Env.PyDict_SetItem(m, kc, d6, aE)
	a = m.M
	if kd < eb {
		y = aE
		z = N
		A = r
		B = eb
		goto e
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ec {
		goto P
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ed
	if ed != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
P:
	aF = Fn4333(m, r, d5)
	a = m.M
	if aF == 0 {
		bs = N
		bt = r
		goto i
	}
	ee = 0
	ke = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[140])))
	kg = m.Env.PyDict_SetItem(m, kf, d5, aF)
	a = m.M
	if kg < ee {
		y = aF
		z = N
		A = r
		B = ee
		goto e
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ef {
		goto Q
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eg
	if eg != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
Q:
	aG = Fn4333(m, r, d4)
	a = m.M
	if aG == 0 {
		bs = N
		bt = r
		goto i
	}
	eh = 0
	kh = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[140])))
	kj = m.Env.PyDict_SetItem(m, ki, d4, aG)
	a = m.M
	if kj < eh {
		y = aG
		z = N
		A = r
		B = eh
		goto e
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ei {
		goto R
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ej
	if ej != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
R:
	aH = Fn4333(m, r, d3)
	a = m.M
	if aH == 0 {
		bs = N
		bt = r
		goto i
	}
	ek = 0
	kk = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[140])))
	km = m.Env.PyDict_SetItem(m, kl, d3, aH)
	a = m.M
	if km < ek {
		y = aH
		z = N
		A = r
		B = ek
		goto e
	}
	el = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < el {
		goto S
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = em
	if em != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
S:
	en = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < en {
		goto T
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eo
	if eo != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
T:
	ep = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = kn
	ck = 0
	eq = 1
	ko = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[164])))
	aj = Fn4332(m, ko, n+48, eq, ck, ck)
	a = m.M
	if aj == 0 {
		o = eq
		p = 10
		goto b
	}
	er = 10
	kp = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[163])))
	aI = Fn4333(m, aj, es)
	a = m.M
	if aI == 0 {
		u = er
		v = aj
		w = ck
		goto c
	}
	et = 0
	kq = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[140])))
	ks = m.Env.PyDict_SetItem(m, kr, es, aI)
	a = m.M
	if ks < et {
		y = aI
		z = er
		A = aj
		B = et
		goto e
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eu {
		goto U
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ev
	if ev != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
U:
	ew = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ew {
		goto V
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ex
	if ex != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
V:
	ey = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = kt
	cl = 0
	ez = 1
	ku = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[166])))
	ak = Fn4332(m, ku, n+48, ez, cl, cl)
	a = m.M
	if ak == 0 {
		o = ez
		p = 11
		goto b
	}
	eA = 11
	kv = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[165])))
	aJ = Fn4333(m, ak, eB)
	a = m.M
	if aJ == 0 {
		u = eA
		v = ak
		w = cl
		goto c
	}
	eC = 0
	kw = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[140])))
	ky = m.Env.PyDict_SetItem(m, kx, eB, aJ)
	a = m.M
	if ky < eC {
		y = aJ
		z = eA
		A = ak
		B = eC
		goto e
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eD {
		goto W
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eE
	if eE != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
W:
	eF = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eF {
		goto X
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eG
	if eG != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
X:
	eH = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = kz
	cm = 0
	eI = 1
	kA = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[168])))
	al = Fn4332(m, kA, n+48, eI, cm, cm)
	a = m.M
	if al == 0 {
		o = eI
		p = 12
		goto b
	}
	eJ = 12
	kB = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[167])))
	aK = Fn4333(m, al, eK)
	a = m.M
	if aK == 0 {
		u = eJ
		v = al
		w = cm
		goto c
	}
	eL = 0
	kC = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[140])))
	kE = m.Env.PyDict_SetItem(m, kD, eK, aK)
	a = m.M
	if kE < eL {
		y = aK
		z = eJ
		A = al
		B = eL
		goto e
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eM {
		goto Y
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eN
	if eN != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
Y:
	eO = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eO {
		goto Z
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eP
	if eP != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
Z:
	eQ = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = kF
	cn = 0
	eR = 1
	kG = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[168])))
	am = Fn4332(m, kG, n+48, eR, cn, cn)
	a = m.M
	if am == 0 {
		o = eR
		p = 13
		goto b
	}
	eS = 13
	kH = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[169])))
	aL = Fn4333(m, am, eT)
	a = m.M
	if aL == 0 {
		u = eS
		v = am
		w = cn
		goto c
	}
	eU = 0
	kI = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[140])))
	kK = m.Env.PyDict_SetItem(m, kJ, eT, aL)
	a = m.M
	if kK < eU {
		y = aL
		z = eS
		A = am
		B = eU
		goto e
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eV {
		goto aa
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eW
	if eW != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aa:
	eX = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eX {
		goto ab
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eY
	if eY != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ab:
	eZ = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = kL
	co = 0
	e0 = 1
	kM = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[168])))
	an = Fn4332(m, kM, n+48, e0, co, co)
	a = m.M
	if an == 0 {
		o = e0
		p = 14
		goto b
	}
	e1 = 14
	kN = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[170])))
	aM = Fn4333(m, an, e2)
	a = m.M
	if aM == 0 {
		u = e1
		v = an
		w = co
		goto c
	}
	e3 = 0
	kO = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[140])))
	kQ = m.Env.PyDict_SetItem(m, kP, e2, aM)
	a = m.M
	if kQ < e3 {
		y = aM
		z = e1
		A = an
		B = e3
		goto e
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < e4 {
		goto ac
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = e5
	if e5 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ac:
	e6 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < e6 {
		goto ad
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = e7
	if e7 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ad:
	e8 = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = kR
	cp = 0
	e9 = 1
	kS = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[168])))
	ao = Fn4332(m, kS, n+48, e9, cp, cp)
	a = m.M
	if ao == 0 {
		o = e9
		p = 15
		goto b
	}
	fa = 15
	kT = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[171])))
	aN = Fn4333(m, ao, fb)
	a = m.M
	if aN == 0 {
		u = fa
		v = ao
		w = cp
		goto c
	}
	fc = 0
	kU = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[140])))
	kW = m.Env.PyDict_SetItem(m, kV, fb, aN)
	a = m.M
	if kW < fc {
		y = aN
		z = fa
		A = ao
		B = fc
		goto e
	}
	fd = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fd {
		goto ae
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fe
	if fe != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
ae:
	ff = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ff {
		goto af
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fg
	if fg != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
af:
	fh = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = kX
	cq = 0
	fi = 1
	kY = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[168])))
	ap = Fn4332(m, kY, n+48, fi, cq, cq)
	a = m.M
	if ap == 0 {
		o = fi
		p = 16
		goto b
	}
	fj = 16
	kZ = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[172])))
	aO = Fn4333(m, ap, fk)
	a = m.M
	if aO == 0 {
		u = fj
		v = ap
		w = cq
		goto c
	}
	fl = 0
	k0 = m.G1
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[140])))
	k2 = m.Env.PyDict_SetItem(m, k1, fk, aO)
	a = m.M
	if k2 < fl {
		cM = aO
		cN = fj
		cO = ap
		cP = fl
		goto n
	}
	fm = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fm {
		goto ag
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fn
	if fn != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ag:
	fo = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fo {
		goto ah
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fp
	if fp != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ah:
	fq = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = k3
	cr = 0
	fr = 1
	k4 = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[168])))
	aq = Fn4332(m, k4, n+48, fr, cr, cr)
	a = m.M
	if aq != 0 {
		goto bs
	}
	o = fr
	p = 17
	goto b
n:
	iA = cM
	iB = cN
	iC = cO
	iD = 0
	iE = cP
	goto N
bs:
	fs = 17
	k5 = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[173])))
	aP = Fn4333(m, aq, ft)
	a = m.M
	if aP == 0 {
		u = fs
		v = aq
		w = cr
		goto c
	}
	fu = 0
	k6 = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[140])))
	k8 = m.Env.PyDict_SetItem(m, k7, ft, aP)
	a = m.M
	if k8 < fu {
		cM = aP
		cN = fs
		cO = aq
		cP = fu
		goto n
	}
	fv = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fv {
		goto ai
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fw
	if fw != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
ai:
	fx = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fx {
		goto aj
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fy
	if fy != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aj:
	fz = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = k9
	cs = 0
	ct = 1
	la = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[168])))
	ar = Fn4332(m, la, n+48, ct, cs, cs)
	a = m.M
	if ar == 0 {
		o = ct
		p = 18
		goto b
	}
	fA = 18
	lb = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[174])))
	aQ = Fn4333(m, ar, lc)
	a = m.M
	if aQ == 0 {
		u = fA
		v = ar
		w = cs
		goto c
	}
	fB = 0
	fC = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[140])))
	le = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[175])))
	lf = m.Env.PyDict_SetItem(m, ld, le, aQ)
	a = m.M
	if lf < fB {
		cM = aQ
		cN = fA
		cO = ar
		cP = fB
		goto n
	}
	fD = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fD {
		goto ak
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fE
	if fE != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ak:
	fF = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fF {
		goto al
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fG
	if fG != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
al:
	lg = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[175])))
	aR = Fn4334(m, lh)
	a = m.M
	if aR == 0 {
		o = ct
		p = 21
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = aR
	cu = 0
	fH = 21
	s = m.Env.PyTuple_FromArray(m, n+48, int32(1))
	a = m.M
	if s == cu {
		u = fH
		v = aR
		w = cu
		goto c
	}
	fI = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fI {
		goto am
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fJ
	if fJ != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
am:
	fK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fK {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = fK + 1
bt:
	c = Fn4335(m, s)
	a = m.M
	if c == 0 {
		cv = 0
		g = s
		h = fH
		e = s
		i = cv
		j = cu
		k = cv
		l = cv
		goto a
	}
	fL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fL {
		goto an
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fM
	if fM != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
an:
	d = Fn4336(m, c)
	a = m.M
	if d == 0 {
		cw = 0
		bP = s
		bQ = 21
		bR = cw
		bS = cw
		bT = cw
		bU = c
		goto L
	}
	C = 21
	cx = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[174])))
	li = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[176])))
	lj = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[177])))
	b = Fn4337(m, d, c, fN, fN, li, lj)
	a = m.M
	if b == 0 {
		cy = 0
		g = s
		h = C
		e = d
		i = cy
		j = cy
		k = cy
		l = c
		goto a
	}
	if c == s {
		goto bu
	}
	fO = 0
	lk = m.G1
	ll = m.Env.PyDict_SetItemString(m, b, lk+88903, s)
	a = m.M
	if !(fO <= ll) {
		g = s
		h = C
		e = d
		i = b
		j = fO
		k = 0
		l = c
		goto a
	}
bu:
	fP = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fP {
		goto ao
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fQ
	if fQ != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ao:
	cz = 0
	f = m.Env.PyList_New(m, cz)
	a = m.M
	if f == 0 {
		fR = 0
		g = fR
		h = C
		e = d
		i = b
		j = cz
		k = fR
		l = c
		goto a
	}
	t = m.Env.PyDict_New(m)
	a = m.M
	if t == 0 {
		g = f
		h = C
		e = d
		i = b
		j = cz
		k = 0
		l = c
		goto a
	}
	fS = 0
	fT = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[178])))
	ln = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[179])))
	lo = m.Env.PyDict_SetItem(m, t, lm, ln)
	a = m.M
	if lo < fS {
		g = f
		h = C
		e = d
		i = b
		j = fS
		k = t
		l = c
		goto a
	}
	fU = 0
	fV = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[180])))
	lq = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[181])))
	lr = m.Env.PyDict_SetItem(m, t, lp, lq)
	a = m.M
	if lr < fU {
		g = f
		h = C
		e = d
		i = b
		j = fU
		k = t
		l = c
		goto a
	}
	fW = 0
	fX = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[182])))
	lt = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[183])))
	lu = m.Env.PyDict_SetItem(m, t, ls, lt)
	a = m.M
	if lu < fW {
		g = f
		h = C
		e = d
		i = b
		j = fW
		k = t
		l = c
		goto a
	}
	fY = 0
	fZ = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[184])))
	lw = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[185])))
	lx = m.Env.PyDict_SetItem(m, t, lv, lw)
	a = m.M
	if lx < fY {
		g = f
		h = C
		e = d
		i = b
		j = fY
		k = t
		l = c
		goto a
	}
	f0 = 0
	f1 = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[186])))
	lz = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[187])))
	lA = m.Env.PyDict_SetItem(m, t, ly, lz)
	a = m.M
	if lA < f0 {
		g = f
		h = C
		e = d
		i = b
		j = f0
		k = t
		l = c
		goto a
	}
	lB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lC = m.G9
	lD = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[188])))
	if lB != lC {
		goto bv
	}
	lE = m.Env.PyDict_SetItem(m, b, f2, t)
	a = m.M
	f3 = lE
bw:
	f4 = 0
	if f3 < f4 {
		g = f
		h = C
		e = d
		i = b
		j = f4
		k = t
		l = c
		goto a
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < f5 {
		goto ap
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = f6
	if f6 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ap:
	G = m.Env.PyDict_New(m)
	a = m.M
	if G != 0 {
		goto bx
	}
	f7 = 0
	g = f
	h = 66
	e = d
	i = b
	j = f7
	k = f7
	l = c
	goto a
bv:
	lF = m.Env.PyObject_SetItem(m, b, f2, t)
	a = m.M
	f3 = lF
	goto bw
bx:
	f8 = 0
	f9 = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[189])))
	lH = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[190])))
	lI = m.Env.PyDict_SetItem(m, G, lG, lH)
	a = m.M
	if !(f8 <= lI) {
		g = f
		h = 66
		e = d
		i = b
		j = f8
		k = G
		l = c
		goto a
	}
	cA = 0
	ga = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[191])))
	lK = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[192])))
	lL = m.Env.PyDict_SetItem(m, G, lJ, lK)
	a = m.M
	if !(cA <= lL) {
		g = f
		h = 66
		e = d
		i = b
		j = cA
		k = G
		l = c
		goto a
	}
	a4 = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[193])))
	lN = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[176])))
	lO = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[140])))
	lP = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[194])))
	O = Fn4338(m, a4+769584, 8, lM, lN, lO, lP)
	a = m.M
	if O == 0 {
		g = f
		h = 66
		e = d
		i = b
		j = cA
		k = G
		l = c
		goto a
	}
	lQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, O)
	a = m.M
	lR = m.Env.PyList_Append(m, f, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+76)) = G
	a5 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a5 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = a5 + 1
	if a5 == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = a5
	if a5 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
o:
	lS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lT = m.G9
	lU = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[195])))
	if lS != lT {
		goto by
	}
	lV = m.Env.PyDict_SetItem(m, b, gb, O)
	a = m.M
	gc = lV
bz:
	gd = 0
	if gd <= gc {
		goto bA
	}
	g = f
	h = 66
	e = d
	i = b
	j = O
	k = gd
	l = c
	goto a
by:
	lW = m.Env.PyObject_SetItem(m, b, gb, O)
	a = m.M
	gc = lW
	goto bz
bA:
	ge = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ge {
		goto aq
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gf
	if gf != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aq:
	H = m.Env.PyDict_New(m)
	a = m.M
	if H == 0 {
		gg = 0
		g = f
		h = 86
		e = d
		i = b
		j = gg
		k = gg
		l = c
		goto a
	}
	gh = 0
	gi = m.G1
	lX = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[182])))
	lY = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[196])))
	lZ = m.Env.PyDict_SetItem(m, H, lX, lY)
	a = m.M
	if !(gh <= lZ) {
		g = f
		h = 86
		e = d
		i = b
		j = H
		k = gh
		l = c
		goto a
	}
	cB = 0
	gj = m.G1
	l1 = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[191])))
	l2 = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[197])))
	l3 = m.Env.PyDict_SetItem(m, H, l1, l2)
	a = m.M
	if !(cB <= l3) {
		g = f
		h = 86
		e = d
		i = b
		j = H
		k = cB
		l = c
		goto a
	}
	a6 = m.G1
	l4 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[198])))
	l5 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[176])))
	l6 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[140])))
	l7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[199])))
	I = Fn4338(m, a6+769600, 8, l4, l5, l6, l7)
	a = m.M
	if I == 0 {
		g = f
		h = 86
		e = d
		i = b
		j = H
		k = cB
		l = c
		goto a
	}
	l8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, I)
	a = m.M
	l9 = m.Env.PyList_Append(m, f, I)
	a = m.M
	ma = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(I)+64)) = cC
	gk = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < gk {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = gk + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(I)+76)) = H
	a7 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a7 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = a7 + 1
	if a7 == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = a7
	if a7 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
p:
	mb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mc = m.G9
	md = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[200])))
	if mb != mc {
		goto bC
	}
	me = m.Env.PyDict_SetItem(m, b, gl, I)
	a = m.M
	gm = me
bD:
	gn = 0
	if gn <= gm {
		goto bE
	}
	g = f
	h = 86
	e = d
	i = b
	j = gn
	k = I
	l = c
	goto a
bC:
	mf = m.Env.PyObject_SetItem(m, b, gl, I)
	a = m.M
	gm = mf
	goto bD
bE:
	gp = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gp {
		goto ar
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gq
	if gq != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ar:
	J = m.Env.PyDict_New(m)
	a = m.M
	if J == 0 {
		gr = 0
		g = f
		h = 104
		e = d
		i = b
		j = gr
		k = gr
		l = c
		goto a
	}
	gs = 0
	gt = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[201])))
	mh = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[202])))
	mi = m.Env.PyDict_SetItem(m, J, mg, mh)
	a = m.M
	if !(gs <= mi) {
		g = f
		h = 104
		e = d
		i = b
		j = gs
		k = J
		l = c
		goto a
	}
	cD = 0
	gu = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[191])))
	mk = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[192])))
	ml = m.Env.PyDict_SetItem(m, J, mj, mk)
	a = m.M
	if !(cD <= ml) {
		g = f
		h = 104
		e = d
		i = b
		j = cD
		k = J
		l = c
		goto a
	}
	a8 = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[203])))
	mn = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[176])))
	mo = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[140])))
	mp = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[204])))
	P = Fn4338(m, a8+769616, 8, mm, mn, mo, mp)
	a = m.M
	if P == 0 {
		g = f
		h = 104
		e = d
		i = b
		j = cD
		k = J
		l = c
		goto a
	}
	mq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	mr = m.Env.PyList_Append(m, f, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+76)) = J
	a9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a9 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = a9 + 1
	if a9 == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = a9
	if a9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
q:
	ms = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mt = m.G9
	mu = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[205])))
	if ms != mt {
		goto bF
	}
	mv = m.Env.PyDict_SetItem(m, b, gv, P)
	a = m.M
	gw = mv
bG:
	gx = 0
	if gx <= gw {
		goto bH
	}
	g = f
	h = 104
	e = d
	i = b
	j = P
	k = gx
	l = c
	goto a
bF:
	mw = m.Env.PyObject_SetItem(m, b, gv, P)
	a = m.M
	gw = mw
	goto bG
bH:
	gy = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gy {
		goto as
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gz
	if gz != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
as:
	W = m.Env.PyDict_New(m)
	a = m.M
	if W == 0 {
		gA = 0
		g = f
		h = 124
		e = d
		i = b
		j = gA
		k = gA
		l = c
		goto a
	}
	cE = 0
	gB = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[191])))
	my = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[192])))
	mz = m.Env.PyDict_SetItem(m, W, mx, my)
	a = m.M
	if !(cE <= mz) {
		g = f
		h = 124
		e = d
		i = b
		j = W
		k = cE
		l = c
		goto a
	}
	ba = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[206])))
	mB = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[176])))
	mC = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[140])))
	mD = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[207])))
	Q = Fn4338(m, ba+769632, 8, mA, mB, mC, mD)
	a = m.M
	if Q == 0 {
		g = f
		h = 124
		e = d
		i = b
		j = W
		k = cE
		l = c
		goto a
	}
	mE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Q)
	a = m.M
	mF = m.Env.PyList_Append(m, f, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+76)) = W
	bb = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bb {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bb + 1
	if bb == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bb
	if bb != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
r:
	mG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mH = m.G9
	mI = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[208])))
	if mG != mH {
		goto bI
	}
	mJ = m.Env.PyDict_SetItem(m, b, gC, Q)
	a = m.M
	gD = mJ
bJ:
	gE = 0
	if gE <= gD {
		goto bK
	}
	g = f
	h = 124
	e = d
	i = b
	j = gE
	k = Q
	l = c
	goto a
bI:
	mK = m.Env.PyObject_SetItem(m, b, gC, Q)
	a = m.M
	gD = mK
	goto bJ
bK:
	gF = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gF {
		goto at
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gG
	if gG != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
at:
	D = m.Env.PyDict_New(m)
	a = m.M
	if D == 0 {
		gH = 0
		g = f
		h = 132
		e = d
		i = b
		j = gH
		k = gH
		l = c
		goto a
	}
	gI = 0
	gJ = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[209])))
	mM = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[158])))
	mN = m.Env.PyDict_SetItem(m, D, mL, mM)
	a = m.M
	if !(gI <= mN) {
		g = f
		h = 132
		e = d
		i = b
		j = gI
		k = D
		l = c
		goto a
	}
	gK = 0
	gL = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[210])))
	mP = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[158])))
	mQ = m.Env.PyDict_SetItem(m, D, mO, mP)
	a = m.M
	if !(gK <= mQ) {
		g = f
		h = 132
		e = d
		i = b
		j = gK
		k = D
		l = c
		goto a
	}
	gM = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[191])))
	mS = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[211])))
	mT = m.Env.PyDict_SetItem(m, D, mR, mS)
	a = m.M
	if mT < 0 {
		goto au
	}
	bc = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[212])))
	mV = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[176])))
	mW = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[140])))
	mX = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[213])))
	ad = Fn4338(m, bc+769648, 2, mU, mV, mW, mX)
	a = m.M
	if ad == 0 {
		goto au
	}
	mY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+76)) = D
	bd = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bd {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bd + 1
	if bd == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bd
	if bd != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
s:
	as = Fn4339(m, ad)
	a = m.M
	if as != 0 {
		goto bL
	}
	g = f
	h = 132
	e = d
	i = b
	j = ad
	k = 0
	l = c
	goto a
au:
	g = f
	h = 132
	e = d
	i = b
	j = 0
	k = D
	l = c
	goto a
bL:
	gN = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gN {
		goto av
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gO
	if gO != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
av:
	mZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m0 = m.G9
	m1 = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[214])))
	if mZ != m0 {
		goto bM
	}
	m2 = m.Env.PyDict_SetItem(m, b, gP, as)
	a = m.M
	gQ = m2
bN:
	gR = 0
	if gR <= gQ {
		goto bO
	}
	g = f
	h = 132
	e = d
	i = b
	j = gR
	k = as
	l = c
	goto a
bM:
	m3 = m.Env.PyObject_SetItem(m, b, gP, as)
	a = m.M
	gQ = m3
	goto bN
bO:
	gS = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gS {
		goto aw
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gT
	if gT != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aw:
	E = m.Env.PyDict_New(m)
	a = m.M
	if E == 0 {
		gU = 0
		g = f
		h = 138
		e = d
		i = b
		j = gU
		k = gU
		l = c
		goto a
	}
	gV = 0
	gW = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[215])))
	m5 = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[216])))
	m6 = m.Env.PyDict_SetItem(m, E, m4, m5)
	a = m.M
	if !(gV <= m6) {
		g = f
		h = 138
		e = d
		i = b
		j = gV
		k = E
		l = c
		goto a
	}
	gX = 0
	gY = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[217])))
	m8 = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[165])))
	m9 = m.Env.PyDict_SetItem(m, E, m7, m8)
	a = m.M
	if !(gX <= m9) {
		g = f
		h = 138
		e = d
		i = b
		j = gX
		k = E
		l = c
		goto a
	}
	gZ = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[191])))
	nb = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[218])))
	nc = m.Env.PyDict_SetItem(m, E, na, nb)
	a = m.M
	if nc < 0 {
		goto ax
	}
	be = m.G1
	nd = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[219])))
	ne = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[176])))
	nf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[140])))
	ng = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[220])))
	ae = Fn4338(m, be+769664, 2, nd, ne, nf, ng)
	a = m.M
	if ae == 0 {
		goto ax
	}
	nh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+76)) = E
	bf = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bf {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bf + 1
	if bf == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bf
	if bf != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
t:
	at = Fn4339(m, ae)
	a = m.M
	if at != 0 {
		goto bP
	}
	g = f
	h = 138
	e = d
	i = b
	j = ae
	k = 0
	l = c
	goto a
ax:
	g = f
	h = 138
	e = d
	i = b
	j = 0
	k = E
	l = c
	goto a
bP:
	g0 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < g0 {
		goto ay
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = g1
	if g1 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ay:
	ni = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nj = m.G9
	nk = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[221])))
	if ni != nj {
		goto bQ
	}
	nl = m.Env.PyDict_SetItem(m, b, g2, at)
	a = m.M
	g3 = nl
bR:
	g4 = 0
	if g4 <= g3 {
		goto bS
	}
	g = f
	h = 138
	e = d
	i = b
	j = g4
	k = at
	l = c
	goto a
bQ:
	nm = m.Env.PyObject_SetItem(m, b, g2, at)
	a = m.M
	g3 = nm
	goto bR
bS:
	g5 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < g5 {
		goto az
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = g6
	if g6 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
az:
	F = m.Env.PyDict_New(m)
	a = m.M
	if F == 0 {
		g7 = 0
		g = f
		h = 149
		e = d
		i = b
		j = g7
		k = g7
		l = c
		goto a
	}
	g8 = 0
	g9 = m.G1
	nn = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[222])))
	no = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[223])))
	np = m.Env.PyDict_SetItem(m, F, nn, no)
	a = m.M
	if !(g8 <= np) {
		g = f
		h = 149
		e = d
		i = b
		j = g8
		k = F
		l = c
		goto a
	}
	ha = 0
	hb = m.G1
	nq = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[217])))
	nr = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[224])))
	ns = m.Env.PyDict_SetItem(m, F, nq, nr)
	a = m.M
	if !(ha <= ns) {
		g = f
		h = 149
		e = d
		i = b
		j = ha
		k = F
		l = c
		goto a
	}
	hc = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[191])))
	nu = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[216])))
	nv = m.Env.PyDict_SetItem(m, F, nt, nu)
	a = m.M
	if nv < 0 {
		goto aA
	}
	bg = m.G1
	nw = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[225])))
	nx = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[176])))
	ny = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[140])))
	nz = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[226])))
	af = Fn4338(m, bg+769680, 2, nw, nx, ny, nz)
	a = m.M
	if af == 0 {
		goto aA
	}
	nA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+76)) = F
	bh = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bh {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bh + 1
	if bh == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bh
	if bh != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
u:
	au = Fn4339(m, af)
	a = m.M
	if au != 0 {
		goto bT
	}
	g = f
	h = 149
	e = d
	i = b
	j = af
	k = 0
	l = c
	goto a
aA:
	g = f
	h = 149
	e = d
	i = b
	j = 0
	k = F
	l = c
	goto a
bT:
	hd = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hd {
		goto aB
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = he
	if he != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aB:
	nB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nC = m.G9
	nD = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[227])))
	if nB != nC {
		goto bU
	}
	nE = m.Env.PyDict_SetItem(m, b, hf, au)
	a = m.M
	hg = nE
bV:
	hh = 0
	if hh <= hg {
		goto bW
	}
	g = f
	h = 149
	e = d
	i = b
	j = hh
	k = au
	l = c
	goto a
bU:
	nF = m.Env.PyObject_SetItem(m, b, hf, au)
	a = m.M
	hg = nF
	goto bV
bW:
	hi = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hi {
		goto aC
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = hj
	if hj != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aC:
	nG = m.G1
	nH = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[174])))
	ag = Fn4340(m, d, nH, c, b)
	a = m.M
	if ag == 0 {
		hk = 0
		g = f
		h = C
		e = d
		i = b
		j = hk
		k = hk
		l = c
		goto a
	}
	nI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	Fn4341(m, f, ag)
	a = m.M
	hl = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hl {
		goto aD
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = hm
	if hm != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aD:
	hn = 0
	ho = m.G1
	nJ = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[140])))
	nK = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[174])))
	nL = m.Env.PyDict_SetItem(m, nJ, nK, ag)
	a = m.M
	if !(hn <= nL) {
		g = 0
		h = C
		e = d
		i = b
		j = hn
		k = ag
		l = c
		goto a
	}
	hp = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hp {
		goto aE
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = hq
	if hq != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aE:
	hr = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < hr {
		goto aF
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = hs
	if hs != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
aF:
	ht = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ht {
		goto aG
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hu
	if hu != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aG:
	hv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hv {
		goto aH
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hw
	if hw != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aH:
	aS = 1
	hx = 0
	bK = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[143])))
	hy = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[228])))
	nN = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[176])))
	nO = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[229])))
	q = Fn4337(m, hx, nM, hy, hy, nN, nO)
	a = m.M
	if q == 0 {
		o = aS
		p = 158
		goto b
	}
	X = m.Env.PyDict_New(m)
	a = m.M
	if X != 0 {
		goto bX
	}
	bL = 166
	bM = hx
	bN = q
v:
	iz = 0
	R = bL
	S = iz
	T = bM
	U = iz
	V = bN
	goto g
bX:
	hz = 0
	hA = 166
	hB = m.G1
	nP = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[230])))
	nQ = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[158])))
	nR = m.Env.PyDict_SetItem(m, X, nP, nQ)
	a = m.M
	if nR < hz {
		aW = hA
		aX = X
		aY = hz
		goto h
	}
	cF = 0
	bi = m.G1
	nS = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[231])))
	nT = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[176])))
	nU = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[140])))
	nV = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[232])))
	Y = Fn4338(m, bi+769696, cF, nS, nT, nU, nV)
	a = m.M
	if Y == cF {
		aW = hA
		aX = X
		aY = cF
		goto h
	}
	nW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+76)) = X
	bj = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bj {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bj + 1
	if bj == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bj
	if bj != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
w:
	nX = *(*int32)(unsafe.Add(a, uint32(q)+4))
	nY = m.G9
	nZ = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[233])))
	if nX != nY {
		goto bY
	}
	n0 = m.Env.PyDict_SetItem(m, q, hC, Y)
	a = m.M
	hD = n0
bZ:
	hE = 0
	if hE <= hD {
		goto b0
	}
	R = 166
	S = Y
	T = hE
	U = 0
	V = q
	goto g
h:
	cL = 0
	g = cL
	h = aW
	e = aX
	i = cL
	j = aY
	k = cL
	l = q
	goto a
bY:
	n1 = m.Env.PyObject_SetItem(m, q, hC, Y)
	a = m.M
	hD = n1
	goto bZ
b0:
	hF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hF {
		goto aI
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hG
	if hG != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aI:
	cG = 169
	Z = m.Env.PyDict_New(m)
	a = m.M
	if Z == 0 {
		iy = cG
		goto aJ
	}
	hH = 0
	hI = m.G1
	n2 = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[191])))
	n3 = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[234])))
	n4 = m.Env.PyDict_SetItem(m, Z, n2, n3)
	a = m.M
	if hH <= n4 {
		goto b1
	}
	R = cG
	S = Z
	T = 0
	U = hH
	V = q
	goto g
aJ:
	bL = iy
	bM = 0
	bN = q
	goto v
b1:
	hJ = 0
	bk = m.G1
	n5 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[235])))
	n6 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[176])))
	n7 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[140])))
	n8 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[236])))
	aa = Fn4338(m, bk+769712, hJ, n5, n6, n7, n8)
	a = m.M
	if aa == 0 {
		R = cG
		S = Z
		T = 0
		U = hJ
		V = q
		goto g
	}
	n9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+76)) = Z
	bl = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bl {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bl + 1
	if bl == 1073741823 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bl
	if bl != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
x:
	oa = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ob = m.G9
	oc = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[237])))
	if oa != ob {
		goto b2
	}
	od = m.Env.PyDict_SetItem(m, q, hK, aa)
	a = m.M
	hL = od
b3:
	hM = 0
	if hM <= hL {
		goto b4
	}
	aW = 169
	aX = aa
	aY = hM
	goto h
b2:
	oe = m.Env.PyObject_SetItem(m, q, hK, aa)
	a = m.M
	hL = oe
	goto b3
b4:
	hN = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hN {
		goto aK
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hO
	if hO != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aK:
	K = m.Env.PyDict_New(m)
	a = m.M
	if K == 0 {
		bL = 172
		bM = 0
		bN = q
		goto v
	}
	hP = 0
	cH = 172
	hQ = m.G1
	of = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[238])))
	og = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[239])))
	oh = m.Env.PyDict_SetItem(m, K, of, og)
	a = m.M
	if oh < hP {
		aW = cH
		aX = K
		aY = hP
		goto h
	}
	hR = 0
	hS = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[191])))
	oj = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[234])))
	ok = m.Env.PyDict_SetItem(m, K, oi, oj)
	a = m.M
	if ok < hR {
		aW = cH
		aX = K
		aY = hR
		goto h
	}
	cI = 0
	bm = m.G1
	ol = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[240])))
	om = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[176])))
	on = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[140])))
	oo = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[241])))
	ab = Fn4338(m, bm+769728, cI, ol, om, on, oo)
	a = m.M
	if ab == cI {
		aW = cH
		aX = K
		aY = cI
		goto h
	}
	op = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+76)) = K
	bn = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bn {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bn + 1
	if bn == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bn
	if bn != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
y:
	oq = *(*int32)(unsafe.Add(a, uint32(q)+4))
	or = m.G9
	os = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[242])))
	if oq != or {
		goto b5
	}
	ot = m.Env.PyDict_SetItem(m, q, hT, ab)
	a = m.M
	hU = ot
b6:
	hV = 0
	if hV <= hU {
		goto b7
	}
	R = 172
	S = ab
	T = hV
	U = 0
	V = q
	goto g
b5:
	ou = m.Env.PyObject_SetItem(m, q, hT, ab)
	a = m.M
	hU = ou
	goto b6
b7:
	hW = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < hW {
		goto aL
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = hX
	if hX != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aL:
	hY = m.G1
	ov = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[143])))
	ow = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[228])))
	hZ = 158
	ox = m.G8
	av = Fn4340(m, ox, ow, ov, q)
	a = m.M
	if av == 0 {
		iy = hZ
		goto aJ
	}
	oy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, av)
	a = m.M
	h0 = 0
	h1 = m.G1
	oz = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[140])))
	oA = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[228])))
	oB = m.Env.PyDict_SetItem(m, oz, oA, av)
	a = m.M
	if !(h0 <= oB) {
		R = hZ
		S = av
		T = 0
		U = h0
		V = q
		goto g
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < h2 {
		goto aM
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = h3
	if h3 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aM:
	h4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < h4 {
		goto aN
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = h5
	if h5 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aN:
	h6 = 176
	oC = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[159])))
	bo = Fn4334(m, oD)
	a = m.M
	if bo == 0 {
		o = aS
		p = h6
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = 0
	oE = m.G1
	oF = *(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(n)+52)) = oF
	aT = Fn4342(m, bo, n+52, -2147483647)
	a = m.M
	h7 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < h7 {
		goto aO
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = h8
	if h8 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
aO:
	if aT == 0 {
		o = aS
		p = h6
		goto b
	}
	h9 = 0
	ia = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[140])))
	oH = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[243])))
	oI = m.Env.PyDict_SetItem(m, oG, oH, aT)
	a = m.M
	if !(h9 <= oI) {
		bL = 176
		bM = h9
		bN = aT
		goto v
	}
	ib = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ib {
		goto aP
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ic
	if ic != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aP:
	ac = m.Env.PyDict_New(m)
	a = m.M
	if ac == 0 {
		o = aS
		p = 179
		goto b
	}
	id = 0
	ie = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[230])))
	oK = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[243])))
	oL = m.Env.PyDict_SetItem(m, ac, oJ, oK)
	a = m.M
	if oL < id {
		cK = id
		goto z
	}
	ig = 0
	ih = m.G1
	oM = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[191])))
	oN = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[243])))
	oO = m.Env.PyDict_SetItem(m, ac, oM, oN)
	a = m.M
	if oO < ig {
		cK = ig
		goto z
	}
	cJ = 0
	bp = m.G1
	oP = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[244])))
	oQ = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[176])))
	oR = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[140])))
	oS = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[245])))
	ah = Fn4338(m, bp+769744, cJ, oP, oQ, oR, oS)
	a = m.M
	if ah == cJ {
		cK = cJ
		goto z
	}
	oT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+76)) = ac
	bq = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bq {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bq + 1
	if bq == 1073741823 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bq
	if bq != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
A:
	ii = 0
	ij = m.G1
	oU = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[140])))
	oV = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[244])))
	oW = m.Env.PyDict_SetItem(m, oU, oV, ah)
	a = m.M
	if ii <= oW {
		goto b8
	}
	u = 179
	v = ah
	w = ii
	goto c
z:
	ix = 0
	R = 179
	S = ix
	T = ix
	U = cK
	V = ac
	goto g
b8:
	ik = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ik {
		goto aQ
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = il
	if il != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aQ:
	im = 191
	oX = m.G1
	oY = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[244])))
	br = Fn4334(m, oY)
	a = m.M
	if br == 0 {
		o = aS
		p = im
		goto b
	}
	oZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(n)+52)) = oZ
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = 0
	aU = Fn4342(m, br, n+52, -2147483647)
	a = m.M
	in = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < in {
		goto aR
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = io
	if io != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aR:
	if aU == 0 {
		o = aS
		p = im
		goto b
	}
	ip = 0
	iq = m.G1
	o0 = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[140])))
	o1 = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[246])))
	o2 = m.Env.PyDict_SetItem(m, o0, o1, aU)
	a = m.M
	if !(ip <= o2) {
		u = 191
		v = aU
		w = ip
		goto c
	}
	ir = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ir {
		goto aS
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = is
	if is != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aS:
	aV = m.Env.PyDict_New(m)
	a = m.M
	if aV == 0 {
		goto d
	}
	it = 0
	iu = m.G1
	o3 = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[140])))
	o4 = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[247])))
	o5 = m.Env.PyDict_SetItem(m, o3, o4, aV)
	a = m.M
	if !(it <= o5) {
		u = 1
		v = aV
		w = it
		goto c
	}
	iv = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < iv {
		goto f
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = iw
	if iw != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	goto f
aX:
	pd = m.Env.PyErr_Occurred(m)
	a = m.M
	if pd != 0 {
		goto f
	}
	pe = m.G1
	pf = m.G3
	pg = *(*int32)(unsafe.Add(a, uint32(pf)))
	m.Env.PyErr_SetString(m, pg, pe+25451)
	a = m.M
	goto f
aZ:
	i1 = 0
	goto a0
}
func Fn7787(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, aK, b, aL, F, G, T, aM, aN, k, u, aO, aP, aQ, v, U int32
	var w, H, V, aR, c, aS, W, aT, X, aU, x, aV, aW, aX, Y, Z int32
	var aY, f, aa, I, aZ, l, a0, a1, J, a2, a3, a4, i, a5, a6, a7 int32
	var a8, a9, K, ab, ac, ad, ae, ba, n, af, ag, bb, y, bc, ah, bd int32
	var be, d, o, L, bf, ai, aj, bg, bh, bi, bj, bk, bl, bm, bn, bo int32
	var bp, bq, z, ak, br, A, N, al, g, bs, am, bt, an, bu, bv, e int32
	var O, bw, ao, ap, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, B int32
	var bI, C, P, aq, h, bJ, bK, ar, bL, bM, as, at, au, av, aw, D int32
	var ax, ay, az, aA, bN, aB, bO, bP, Q, R, aC, aD, p, q, r, s int32
	var aE, j, aF, aG, E, aH, aI, aJ, t int32
	var bQ int64
	_, _ = aQ, aX
	S = 0
	aK = m.G0
	b = aK - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	aL = m.G1
	bQ = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bQ
	if l3 == S {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto a
	}
	if F == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 66986
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 107423
	aV = m.G16
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, x+106803, b)
	a = m.M
a:
	aJ = m.G1
	Fn7703(m, aJ+66963, 184, aJ+2629)
	a = m.M
	t = 0
c:
	m.G0 = b + 80
	return t
m:
	aa = 188
	I = 0
	if f == I {
		R = aa
		goto g
	}
	aZ = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[250])))
	a0 = m.G5
	if l != a0 {
		goto z
	}
	a1 = m.G5
	if f != a1 {
		goto d
	}
	n = 0
e:
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		goto n
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	if ag != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(bb)+72))
	if n == 0 {
		goto A
	}
	bc = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[249])))
	if y == 0 {
		goto B
	}
	bd = m.T0[y].(func(*base.Module, int32, int32) int32)(m, c, ah)
	a = m.M
	d = bd
C:
	o = 187
	if d == 0 {
		R = o
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bf = m.G33
	if L != bf {
		goto D
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if ai <= 1073741823 {
		goto E
	}
	g = d
h:
	bs = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[251])))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bt)+72))
	if an == 0 {
		goto F
	}
	bu = m.T0[an].(func(*base.Module, int32, int32) int32)(m, c, am)
	a = m.M
	e = bu
G:
	if e == 0 {
		aC = g
		aD = o
		goto o
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bw = m.G33
	if O != bw {
		goto H
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if ao <= 1073741823 {
		goto I
	}
	h = e
i:
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	ar = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	bL = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(h)+8))
	as = *(*int32)(unsafe.Add(a, uint32(h)+16))
	at = 25
	au = 31
	av = 2
	aw = 7
	D = Fn7788(m, b+64, bL+bM+1, as<<(uint(at)%32)>>(uint(au)%32)+int32(uint32(as)>>(uint(av)%32))&aw|(ar<<(uint(at)%32)>>(uint(au)%32)+int32(uint32(ar)>>(uint(av)%32))&aw))
	a = m.M
	if D == 0 {
		p = g
		q = h
		r = o
		s = I
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		goto p
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ay
	if ay != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < az {
		j = D
		goto f
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aA
	if aA != 0 {
		j = D
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = D
f:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto q
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if E == 0 {
		t = j
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aH {
		t = j
		goto c
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aI
	if aI != 0 {
		t = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	t = j
	goto c
J:
	aY = m.Env.PyObject_GetAttr(m, c, W)
	a = m.M
	f = aY
	goto m
K:
	if k == 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Y {
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Z
	if Z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
j:
	H = *(*int32)(unsafe.Add(a, uint32(w)+4))
	V = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < V {
		c = H
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = V + 1
	aR = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c = aR
L:
	aS = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[249])))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if X == 0 {
		goto J
	}
	aU = m.T0[X].(func(*base.Module, int32, int32) int32)(m, c, W)
	a = m.M
	f = aU
	goto m
k:
	if l2 != 1 {
		goto y
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < U {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = U + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	w = v
	goto j
l:
	aM = m.G1
	aN = Fn7780(m, l3, l1+l2<<2, b+64, b+60, l2, F, aM+66986)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aN < 0 {
		goto K
	}
	if l2 != 0 {
		w = k
		goto j
	}
	if k != 0 {
		w = k
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 66986
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 107423
	aO = m.G16
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, u+106803, b+32)
	a = m.M
	goto a
x:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < T {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = T + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	goto l
b:
	Fn7687(m, s)
	a = m.M
	Fn7687(m, p)
	a = m.M
	Fn7687(m, q)
	a = m.M
	aE = m.G1
	Fn7703(m, aE+66963, r, aE+2629)
	a = m.M
	j = 0
	goto f
o:
	p = aC
	q = 0
	r = aD
	s = I
	goto b
g:
	aC = 0
	aD = R
	goto o
O:
	ba = m.Env.PyUnicode_Equal(m, f, l)
	a = m.M
	n = base.B2i32(ba == 0)
	goto e
d:
	i = m.Env.PyObject_RichCompare(m, f, l, int32(3))
	a = m.M
	if i != 0 {
		goto P
	}
	ae = 0
Q:
	p = ae
	q = 0
	r = aa
	s = f
	goto b
z:
	J = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a2 = m.G25
	if J == a2 {
		goto d
	}
	a3 = m.G27
	if J != a3 {
		goto R
	}
	if f != l {
		goto d
	}
	n = 0
	goto e
R:
	a4 = m.G33
	if J != a4 {
		goto d
	}
	if f != l {
		goto O
	}
	n = 0
	goto e
P:
	a5 = m.G26
	if i == a5 {
		goto r
	}
	a6 = m.G14
	if i == a6 {
		goto r
	}
	a7 = m.G5
	if i != a7 {
		goto S
	}
r:
	a8 = m.G26
	K = base.B2i32(i == a8)
T:
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		goto s
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	ad = 0
	if ad <= K {
		n = K
		goto e
	}
	ae = ad
	goto Q
S:
	a9 = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	K = a9
	goto T
A:
	bN = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[251])))
	if y == 0 {
		goto U
	}
	bO = m.T0[y].(func(*base.Module, int32, int32) int32)(m, c, aB)
	a = m.M
	Q = bO
V:
	if Q != 0 {
		j = Q
		goto f
	}
	R = 189
	goto g
B:
	be = m.Env.PyObject_GetAttr(m, c, ah)
	a = m.M
	d = be
	goto C
t:
	if 1073741823 < N {
		g = A
		goto h
	}
	al = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		g = A
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = A
	goto h
D:
	bg = m.G27
	if L != bg {
		goto W
	}
	bh = m.G27
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+44))
	bj = m.T0[bi].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	z = bj
u:
	if z != 0 {
		goto X
	}
	ak = 0
	p = ak
	q = ak
	r = o
	s = d
	goto b
E:
	aj = ai + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	A = d
	N = aj
	goto t
W:
	bk = m.G25
	if L == bk {
		bl = m.G25
		bm = *(*int32)(unsafe.Add(a, uint32(bl)+44))
		bn = m.T0[bm].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		z = bn
		goto u
	}
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[253])))
	bq = m.Env.PyObject_Format(m, d, bp)
	a = m.M
	z = bq
	goto u
X:
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	A = z
	N = br
	goto t
F:
	bv = m.Env.PyObject_GetAttr(m, c, am)
	a = m.M
	e = bv
	goto G
v:
	if 1073741823 < P {
		h = C
		goto i
	}
	aq = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	if aq != 0 {
		h = C
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = C
	goto i
H:
	bx = m.G27
	if O != bx {
		goto Y
	}
	by = m.G27
	bz = *(*int32)(unsafe.Add(a, uint32(by)+44))
	bA = m.T0[bz].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	B = bA
w:
	if B != 0 {
		goto Z
	}
	p = g
	q = 0
	r = o
	s = e
	goto b
I:
	ap = ao + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	C = e
	P = ap
	goto v
Y:
	bB = m.G25
	if O == bB {
		bC = m.G25
		bD = *(*int32)(unsafe.Add(a, uint32(bC)+44))
		bE = m.T0[bD].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		B = bE
		goto w
	}
	bF = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[253])))
	bH = m.Env.PyObject_Format(m, e, bG)
	a = m.M
	B = bH
	goto w
Z:
	bI = *(*int32)(unsafe.Add(a, uint32(e)))
	C = B
	P = bI
	goto v
U:
	bP = m.Env.PyObject_GetAttr(m, c, aB)
	a = m.M
	Q = bP
	goto V
}
func Fn10724(m *base.Module) int32 {
	a := m.M
	var dz, b, bj, c, aq, dA, dB, dC, dD, dE, bk, e, dF, dG, dH, dI int32
	var dJ, dK, dL, dM, dN, dO, bl, ar, dP, dQ, dR, dS, dT, bm, as, dU int32
	var dV, dW, dX, dY, bn, at, dZ, d0, d1, d2, d3, bo, au, d4, d5, d6 int32
	var d7, d8, bp, av, d9, ea, eb, ec, ed, bq, aw, ee, ef, eg, eh, ei int32
	var br, ax, ej, ek, el, em, en, bs, l, eo, ep, eq, er, es, et, eu int32
	var ev, bt, F, ew, ex, ey, ez, eA, eB, bu, ay, eC, eD, eE, eF, eG int32
	var bv, az, eH, eI, eJ, eK, eL, bw, f, eM, bx, by, bz, eN, eO, eP int32
	var eQ, eR, eS, bA, aA, eT, eU, eV, eW, eX, bB, h, eY, eZ, e0, e1 int32
	var e2, e3, e4, e5, e6, bC, aB, e7, e8, e9, fa, fb, bD, aC, fc, fd int32
	var fe, ff, fg, bE, aD, fh, fi, fj, fk, fl, bF, aE, fm, fn, fo, fp int32
	var fq, bG, aF, fr, fs, ft, fu, fv, bH, aG, fw, fx, fy, fz, fA, bI int32
	var aH, fB, fC, fD, fE, fF, bJ, aI, fG, bK, fH, fI, fJ, bL, t, fK int32
	var fL, bM, fM, fN, fO, fP, bN, aJ, fQ, fR, fS, fT, fU, bO, n, fV int32
	var fW, fX, fY, fZ, f0, f1, f2, bP, u, f3, f4, f5, f6, f7, f8, f9 int32
	var bQ, aK, ga, gb, gc, gd, ge, bR, aL, gf, gg, gh, gi, gj, bS, aM int32
	var gk, gl, gm, gn, gp, bT, G, gq, gr, gs, gt, gu, gv, bU, H, gw int32
	var gx, gy, gz, gA, gB, bV, o, gC, gD, gE, bW, gF, gG, gH, gI, bX int32
	var aN, gJ, gK, gL, gM, gN, bY, aO, gO, gP, gQ, gR, gS, bZ, I, gT int32
	var gU, gV, gW, gX, gY, b0, J, gZ, g0, g1, g2, g3, g4, b1, v, g5 int32
	var g6, g7, g8, g9, ha, hb, b2, aP, hc, hd, he, hf, hg, b3, aQ, hh int32
	var hi, hj, hk, hl, b4, K, hm, hn, ho, hp, hq, hr, b5, aR, hs, ht int32
	var hu, hv, hw, b6, w, hx, hy, b7, hz, hA, hB, hC, b8, L, hD, hE int32
	var hF, hG, hH, hI, b9, N, hJ, hK, hL, hM, hN, hO, ca, p, hP, hQ int32
	var hR, cb, hS, hT, hU, hV, cc, O, hW, cd, hX, hY, hZ, h0, ce, P int32
	var h1, h2, h3, h4, h5, h6, cf, aS, h7, h8, h9, ia, ib, cg, aT, ic int32
	var id, ie, ig, ih, ch, x, ii, ij, ik, il, im, in, io, ci, aU, ip int32
	var iq, ir, is, it, cj, Q, iu, iv, iw, ix, iy, iz, ck, R, iA, iB int32
	var iC, iD, iE, iF, cl, S, iG, iH, iI, iJ, iK, iL, cm, q, iM, iN int32
	var iO, cn, iP, iQ, iR, iS, co, y, iT, iU, iV, iW, iX, iY, iZ, cp int32
	var aV, i0, i1, i2, i3, i4, cq, T, i5, cr, i6, i7, i8, i9, cs, U int32
	var ja, jb, jc, jd, je, jf, ct, V, jg, jh, ji, jj, jk, jl, cu, W int32
	var jm, jn, jo, jp, jq, jr, cv, aW, js, jt, ju, jv, jw, cw, aX, jx int32
	var jy, jz, jA, jB, cx, aY, jC, jD, jE, jF, jG, cy, aZ, jH, jI, jJ int32
	var jK, jL, cz, r, jM, cA, cB, cC, jN, jO, jP, jQ, cD, X, jR, jS int32
	var jT, jU, jV, jW, cE, i, jX, jY, jZ, j0, cF, j1, j2, j3, j4, cG int32
	var Y, j5, j6, j7, j8, j9, ka, cH, Z, kb, kc, kd, ke, kf, kg, cI int32
	var a0, kh, ki, kj, kk, kl, cJ, aa, km, kn, ko, kp, kq, kr, cK, ab int32
	var ks, kt, ku, kv, kw, kx, cL, a1, ky, kz, kA, kB, kC, cM, z, kD int32
	var kE, kF, kG, kH, kI, kJ, cN, ac, kK, kL, kM, kN, kO, kP, cO, a2 int32
	var kQ, kR, kS, kT, kU, cP, ad, kV, kW, kX, kY, kZ, k0, cQ, a3, k1 int32
	var k2, k3, k4, k5, cR, ae, k6, k7, k8, k9, la, lb, cS, af, lc, ld int32
	var le, lf, lg, lh, cT, ag, li, lj, lk, ll, lm, ln, cU, a4, lo, lp int32
	var lq, lr, ls, cV, j, lt, lu, lv, lw, cW, lx, ly, lz, lA, cX, ah int32
	var lB, lC, lD, lE, lF, lG, cY, a5, lH, lI, lJ, lK, lL, cZ, ai, lM int32
	var lN, lO, lP, lQ, lR, c0, d, lS, lT, lU, lV, lW, lX, lY, lZ, l0 int32
	var l1, l2, c1, s, l3, l4, l5, l6, l7, l8, l9, ma, c2, aj, mb, mc int32
	var md, me, mf, mg, c3, ak, mh, mi, mj, mk, ml, mm, c4, a6, mn, mo int32
	var mp, mq, mr, c5, a7, ms, mt, mu, mv, mw, c6, A, mx, my, mz, mA int32
	var mB, mC, mD, c7, k, mE, mF, mG, mH, c8, mI, mJ, mK, mL, c9, a8 int32
	var mM, mN, mO, mP, mQ, da, al, mR, mS, mT, mU, mV, mW, db, am, mX int32
	var mY, mZ, m0, m1, m2, dc, an, m3, m4, m5, m6, m7, m8, dd, ao, m9 int32
	var na, nb, nc, nd, ne, de, g, nf, ng, nh, ni, nj, nk, nl, nm, nn int32
	var no, df, a9, np, nq, nr, ns, nt, dg, ba, nu, nv, nw, nx, ny, dh int32
	var bb, nz, nA, nB, nC, nD, di, bc, nE, nF, nG, nH, nI, dj, B, nJ int32
	var nK, dk, nL, nM, nN, nO, dl, bd, nP, nQ, nR, nS, nT, dm, be, nU int32
	var nV, nW, nX, nY, dn, C, nZ, n0, n1, n2, n3, n4, n5, do, bf, n6 int32
	var n7, n8, n9, oa, dp, D, ob, oc, od, oe, of, og, oh, dq, ap, oi int32
	var oj, ok, ol, om, on, dr, E, oo, op, ds, oq, or, os, ot, dt, du int32
	var dv, bh, dw, bi, dx, dy, bg int32
	var ou int64
	dz = m.G0
	b = dz - 512
	m.G0 = b
	bj = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		bg = bj
		goto b
	}
	aq = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[256])))
	dD = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[257])))
	dE = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[258])))
	bk = Fn10763(m, b+460, b+464, dC, dD, dE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[259]))) = bk
	if bk == 0 {
		goto a
	}
	e = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[256])))
	dN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[267])))
	dO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[268])))
	bl = Fn10763(m, b+456, b+464, dM, dN, dO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[269]))) = bl
	if bl == 0 {
		goto a
	}
	ar = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[256])))
	dS = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[257])))
	dT = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[272])))
	bm = Fn10763(m, b+452, b+464, dR, dS, dT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[273]))) = bm
	if bm == 0 {
		goto a
	}
	as = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[256])))
	dX = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[257])))
	dY = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[276])))
	bn = Fn10763(m, b+448, b+464, dW, dX, dY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[277]))) = bn
	if bn == 0 {
		goto a
	}
	at = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[256])))
	d2 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[257])))
	d3 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[279])))
	bo = Fn10763(m, b+444, b+464, d1, d2, d3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[280]))) = bo
	if bo == 0 {
		goto a
	}
	au = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[256])))
	d7 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[257])))
	d8 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[283])))
	bp = Fn10763(m, b+440, b+464, d6, d7, d8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[284]))) = bp
	if bp == 0 {
		goto a
	}
	av = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[256])))
	ec = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[257])))
	ed = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[287])))
	bq = Fn10763(m, b+436, b+464, eb, ec, ed, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[288]))) = bq
	if bq == 0 {
		goto a
	}
	aw = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[256])))
	eh = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[257])))
	ei = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[291])))
	br = Fn10763(m, b+432, b+464, eg, eh, ei, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[292]))) = br
	if br == 0 {
		goto a
	}
	ax = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[256])))
	em = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[295])))
	en = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[296])))
	bs = Fn10763(m, b+428, b+464, el, em, en, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[297]))) = bs
	if bs == 0 {
		goto a
	}
	l = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = er
	es = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = es
	et = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[256])))
	eu = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[302])))
	ev = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[303])))
	bt = Fn10763(m, b+424, b+464, et, eu, ev, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[304]))) = bt
	if bt == 0 {
		goto a
	}
	F = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[256])))
	eA = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[307])))
	eB = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[308])))
	bu = Fn10763(m, b+420, b+464, ez, eA, eB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[309]))) = bu
	if bu == 0 {
		goto a
	}
	ay = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[256])))
	eF = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[312])))
	eG = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[313])))
	bv = Fn10763(m, b+416, b+464, eE, eF, eG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[314]))) = bv
	if bv == 0 {
		goto a
	}
	az = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[256])))
	eK = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[257])))
	eL = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[316])))
	bw = Fn10763(m, b+412, b+464, eJ, eK, eL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[317]))) = bw
	if bw == 0 {
		goto a
	}
	f = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = eM
	bx = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = bz
	eN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[256])))
	eQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[323])))
	eR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[324])))
	eS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = eS
	bA = Fn10763(m, b+408, b+464, eP, eQ, eR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[326]))) = bA
	if bA == 0 {
		goto a
	}
	aA = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[256])))
	eW = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[319])))
	eX = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[328])))
	bB = Fn10763(m, b+404, b+464, eV, eW, eX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[329]))) = bB
	if bB == 0 {
		goto a
	}
	h = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[256])))
	e5 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[320])))
	e6 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[335])))
	bC = Fn10763(m, b+400, b+464, e4, e5, e6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[336]))) = bC
	if bC == 0 {
		goto a
	}
	aB = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[256])))
	fa = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[321])))
	fb = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[339])))
	bD = Fn10763(m, b+396, b+464, e9, fa, fb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[340]))) = bD
	if bD == 0 {
		goto a
	}
	aC = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[256])))
	ff = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[295])))
	fg = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[343])))
	bE = Fn10763(m, b+392, b+464, fe, ff, fg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[344]))) = bE
	if bE == 0 {
		goto a
	}
	aD = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[256])))
	fk = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[257])))
	fl = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[347])))
	bF = Fn10763(m, b+388, b+464, fj, fk, fl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[348]))) = bF
	if bF == 0 {
		goto a
	}
	aE = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[256])))
	fp = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[257])))
	fq = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[350])))
	bG = Fn10763(m, b+384, b+464, fo, fp, fq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[351]))) = bG
	if bG == 0 {
		goto a
	}
	aF = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[256])))
	fu = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[257])))
	fv = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[354])))
	bH = Fn10763(m, b+380, b+464, ft, fu, fv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[355]))) = bH
	if bH == 0 {
		goto a
	}
	aG = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[256])))
	fz = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[357])))
	fA = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[358])))
	bI = Fn10763(m, b+376, b+464, fy, fz, fA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[359]))) = bI
	if bI == 0 {
		goto a
	}
	aH = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[256])))
	fE = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[362])))
	fF = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[363])))
	bJ = Fn10763(m, b+372, b+464, fD, fE, fF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[364]))) = bJ
	if bJ == 0 {
		goto a
	}
	aI = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = fG
	bK = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = bK
	fH = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[256])))
	fJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[366])))
	bL = Fn10763(m, b+368, b+464, fI, bK, fJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[367]))) = bL
	if bL == 0 {
		goto a
	}
	t = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = fL
	bM = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = bM
	fM = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[256])))
	fO = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[370])))
	fP = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[371])))
	bN = Fn10763(m, b+364, b+464, fN, fO, fP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[372]))) = bN
	if bN == 0 {
		goto a
	}
	aJ = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[256])))
	fT = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[375])))
	fU = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[376])))
	bO = Fn10763(m, b+360, b+464, fS, fT, fU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[377]))) = bO
	if bO == 0 {
		goto a
	}
	n = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[256])))
	f1 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[380])))
	f2 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[381])))
	bP = Fn10763(m, b+356, b+464, f0, f1, f2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[382]))) = bP
	if bP == 0 {
		goto a
	}
	u = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[256])))
	f8 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[386])))
	f9 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[387])))
	bQ = Fn10763(m, b+352, b+464, f7, f8, f9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[388]))) = bQ
	if bQ == 0 {
		goto a
	}
	aK = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[256])))
	gd = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[383])))
	ge = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[390])))
	bR = Fn10763(m, b+348, b+464, gc, gd, ge, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[391]))) = bR
	if bR == 0 {
		goto a
	}
	aL = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[392])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[256])))
	gi = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[393])))
	gj = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[394])))
	bS = Fn10763(m, b+344, b+464, gh, gi, gj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[395]))) = bS
	if bS == 0 {
		goto a
	}
	aM = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[396])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[256])))
	gn = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[397])))
	gp = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[398])))
	bT = Fn10763(m, b+340, b+464, gm, gn, gp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[399]))) = bT
	if bT == 0 {
		goto a
	}
	G = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[400])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[401])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[256])))
	gu = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[402])))
	gv = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[403])))
	bU = Fn10763(m, b+336, b+464, gt, gu, gv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[404]))) = bU
	if bU == 0 {
		goto a
	}
	H = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = gw
	gx = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = gx
	gy = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[405])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[256])))
	gA = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[406])))
	gB = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[407])))
	bV = Fn10763(m, b+332, b+464, gz, gA, gB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[408]))) = bV
	if bV == 0 {
		goto a
	}
	o = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[409])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = gD
	gE = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = gE
	bW = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = bW
	gF = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[410])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[256])))
	gH = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[411])))
	gI = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[412])))
	bX = Fn10763(m, b+328, b+464, gG, gH, gI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[413]))) = bX
	if bX == 0 {
		goto a
	}
	aN = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[409])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = gJ
	gK = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[414])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[256])))
	gM = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[415])))
	gN = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[416])))
	bY = Fn10763(m, b+324, b+464, gL, gM, gN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[417]))) = bY
	if bY == 0 {
		goto a
	}
	aO = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = gO
	gP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = gP
	gQ = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[256])))
	gR = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[419])))
	gS = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[420])))
	bZ = Fn10763(m, b+320, b+464, gQ, gR, gS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[421]))) = bZ
	if bZ == 0 {
		goto a
	}
	I = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[422])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[423])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[256])))
	gX = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[424])))
	gY = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[425])))
	b0 = Fn10763(m, b+316, b+464, gW, gX, gY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[426]))) = b0
	if b0 == 0 {
		goto a
	}
	J = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[422])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[427])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[256])))
	g3 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[428])))
	g4 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[429])))
	b1 = Fn10763(m, b+312, b+464, g2, g3, g4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[430]))) = b1
	if b1 == 0 {
		goto a
	}
	v = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = g6
	g7 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[256])))
	ha = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[432])))
	hb = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[433])))
	b2 = Fn10763(m, b+308, b+464, g9, ha, hb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[434]))) = b2
	if b2 == 0 {
		goto a
	}
	aP = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[256])))
	hf = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[436])))
	hg = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[437])))
	b3 = Fn10763(m, b+304, b+464, he, hf, hg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[438]))) = b3
	if b3 == 0 {
		goto a
	}
	aQ = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[439])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = hi
	hj = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[256])))
	hk = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[440])))
	hl = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[441])))
	b4 = Fn10763(m, b+300, b+464, hj, hk, hl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[442]))) = b4
	if b4 == 0 {
		goto a
	}
	K = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = hm
	hn = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = hn
	ho = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[443])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ho
	hp = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[256])))
	hq = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[444])))
	hr = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[445])))
	b5 = Fn10763(m, b+296, b+464, hp, hq, hr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[446]))) = b5
	if b5 == 0 {
		goto a
	}
	aR = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = hs
	ht = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[447])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ht
	hu = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[256])))
	hv = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[436])))
	hw = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[448])))
	b6 = Fn10763(m, b+292, b+464, hu, hv, hw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[449]))) = b6
	if b6 == 0 {
		goto a
	}
	w = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[409])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = hy
	b7 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = b7
	hz = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[450])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hz
	hA = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[256])))
	hB = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[451])))
	hC = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[452])))
	b8 = Fn10763(m, b+288, b+464, hA, hB, hC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[453]))) = b8
	if b8 == 0 {
		goto a
	}
	L = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = hD
	hE = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = hE
	hF = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[454])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = hF
	hG = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[256])))
	hH = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[455])))
	hI = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[456])))
	b9 = Fn10763(m, b+284, b+464, hG, hH, hI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[457]))) = b9
	if b9 == 0 {
		goto a
	}
	N = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = hJ
	hK = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = hK
	hL = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[458])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[256])))
	hN = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[459])))
	hO = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[460])))
	ca = Fn10763(m, b+280, b+464, hM, hN, hO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[461]))) = ca
	if ca == 0 {
		goto a
	}
	p = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = hP
	hQ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = hQ
	hR = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = hR
	cb = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = cb
	hS = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[462])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[256])))
	hU = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[463])))
	hV = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[464])))
	cc = Fn10763(m, b+276, b+464, hT, hU, hV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[465]))) = cc
	if cc == 0 {
		goto a
	}
	O = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = hW
	cd = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = cd
	hX = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[466])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = hX
	hY = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[256])))
	hZ = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[467])))
	h0 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[468])))
	ce = Fn10763(m, b+272, b+464, hY, hZ, h0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[469]))) = ce
	if ce == 0 {
		goto a
	}
	P = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = h1
	h2 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[470])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = h2
	h3 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[471])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = h3
	h4 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[256])))
	h5 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[472])))
	h6 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[473])))
	cf = Fn10763(m, b+268, b+464, h4, h5, h6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[474]))) = cf
	if cf == 0 {
		goto a
	}
	aS = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = h7
	h8 = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[475])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = h8
	h9 = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[256])))
	ia = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[476])))
	ib = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[477])))
	cg = Fn10763(m, b+264, b+464, h9, ia, ib, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[478]))) = cg
	if cg == 0 {
		goto a
	}
	aT = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = ic
	id = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[479])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = id
	ie = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[256])))
	ig = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[480])))
	ih = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[481])))
	ch = Fn10763(m, b+260, b+464, ie, ig, ih, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[482]))) = ch
	if ch == 0 {
		goto a
	}
	x = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = ii
	ij = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[483])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = ij
	ik = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[484])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = ik
	il = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[485])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = il
	im = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[256])))
	in = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[380])))
	io = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[486])))
	ci = Fn10763(m, b+256, b+464, im, in, io, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[487]))) = ci
	if ci == 0 {
		goto a
	}
	aU = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = ip
	iq = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[488])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = iq
	ir = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[256])))
	is = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[436])))
	it = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[489])))
	cj = Fn10763(m, b+252, b+464, ir, is, it, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[490]))) = cj
	if cj == 0 {
		goto a
	}
	Q = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = iu
	iv = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[491])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = iv
	iw = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[492])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = iw
	ix = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[256])))
	iy = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[472])))
	iz = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[493])))
	ck = Fn10763(m, b+248, b+464, ix, iy, iz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[494]))) = ck
	if ck == 0 {
		goto a
	}
	R = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = iA
	iB = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = iB
	iC = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[495])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = iC
	iD = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[256])))
	iE = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[496])))
	iF = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[497])))
	cl = Fn10763(m, b+244, b+464, iD, iE, iF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[498]))) = cl
	if cl == 0 {
		goto a
	}
	S = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = iG
	iH = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = iH
	iI = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[499])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = iI
	iJ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[256])))
	iK = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[500])))
	iL = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[501])))
	cm = Fn10763(m, b+240, b+464, iJ, iK, iL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[502]))) = cm
	if cm == 0 {
		goto a
	}
	q = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = iM
	iN = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[503])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = iN
	iO = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[504])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = iO
	cn = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = cn
	iP = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[505])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = iP
	iQ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[256])))
	iR = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[506])))
	iS = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[507])))
	co = Fn10763(m, b+236, b+464, iQ, iR, iS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[508]))) = co
	if co == 0 {
		goto a
	}
	y = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[509])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = iT
	iU = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[510])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = iU
	iV = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[511])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = iV
	iW = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[512])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = iW
	iX = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[256])))
	iY = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[513])))
	iZ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[514])))
	cp = Fn10763(m, b+232, b+464, iX, iY, iZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[515]))) = cp
	if cp == 0 {
		goto a
	}
	aV = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = i0
	i1 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[516])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = i1
	i2 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[256])))
	i3 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[517])))
	i4 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[518])))
	cq = Fn10763(m, b+228, b+464, i2, i3, i4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[519]))) = cq
	if cq == 0 {
		goto a
	}
	T = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[520])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = i5
	cr = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = cr
	i6 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[521])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = i6
	i7 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[256])))
	i8 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[522])))
	i9 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[523])))
	cs = Fn10763(m, b+224, b+464, i7, i8, i9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[524]))) = cs
	if cs == 0 {
		goto a
	}
	U = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = ja
	jb = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = jb
	jc = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[525])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = jc
	jd = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[256])))
	je = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[526])))
	jf = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[527])))
	ct = Fn10763(m, b+220, b+464, jd, je, jf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[528]))) = ct
	if ct == 0 {
		goto a
	}
	V = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = jg
	jh = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[529])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = jh
	ji = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[530])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ji
	jj = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[256])))
	jk = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[531])))
	jl = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[532])))
	cu = Fn10763(m, b+216, b+464, jj, jk, jl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[533]))) = cu
	if cu == 0 {
		goto a
	}
	W = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = jm
	jn = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = jn
	jo = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[534])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = jo
	jp = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[256])))
	jq = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[535])))
	jr = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[536])))
	cv = Fn10763(m, b+212, b+464, jp, jq, jr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[537]))) = cv
	if cv == 0 {
		goto a
	}
	aW = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = js
	jt = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[538])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = jt
	ju = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[256])))
	jv = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[263])))
	jw = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[539])))
	cw = Fn10763(m, b+208, b+464, ju, jv, jw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[540]))) = cw
	if cw == 0 {
		goto a
	}
	aX = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = jx
	jy = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[541])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = jy
	jz = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[256])))
	jA = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[542])))
	jB = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[543])))
	cx = Fn10763(m, b+204, b+464, jz, jA, jB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[544]))) = cx
	if cx == 0 {
		goto a
	}
	aY = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = jC
	jD = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[545])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = jD
	jE = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[256])))
	jF = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[546])))
	jG = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[547])))
	cy = Fn10763(m, b+200, b+464, jE, jF, jG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[548]))) = cy
	if cy == 0 {
		goto a
	}
	aZ = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = jH
	jI = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[549])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = jI
	jJ = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[256])))
	jK = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[550])))
	jL = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[551])))
	cz = Fn10763(m, b+196, b+464, jJ, jK, jL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[552]))) = cz
	if cz == 0 {
		goto a
	}
	r = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = jM
	cA = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = cC
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = cC
	jN = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[553])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = jN
	jO = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[256])))
	jP = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[554])))
	jQ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[555])))
	cD = Fn10763(m, b+192, b+464, jO, jP, jQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[556]))) = cD
	if cD == 0 {
		goto a
	}
	X = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = jR
	jS = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = jS
	jT = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[557])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = jT
	jU = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[256])))
	jV = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[558])))
	jW = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[559])))
	cE = Fn10763(m, b+188, b+464, jU, jV, jW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[560]))) = cE
	if cE == 0 {
		goto a
	}
	i = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = jX
	jY = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = jY
	jZ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[561])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = jZ
	j0 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[562])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = j0
	cF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = cF
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = cF
	j1 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[563])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = j1
	j2 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[256])))
	j3 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[564])))
	j4 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[565])))
	cG = Fn10763(m, b+184, b+464, j2, j3, j4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[566]))) = cG
	if cG == 0 {
		goto a
	}
	Y = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = j5
	j6 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = j6
	j7 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[567])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = j7
	j8 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[256])))
	j9 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[568])))
	ka = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[569])))
	cH = Fn10763(m, b+180, b+464, j8, j9, ka, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[570]))) = cH
	if cH == 0 {
		goto a
	}
	Z = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = kb
	kc = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[571])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = kc
	kd = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[572])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = kd
	ke = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[256])))
	kf = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[573])))
	kg = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[574])))
	cI = Fn10763(m, b+176, b+464, ke, kf, kg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[575]))) = cI
	if cI == 0 {
		goto a
	}
	a0 = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = kh
	ki = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[576])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ki
	kj = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[256])))
	kk = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[577])))
	kl = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[578])))
	cJ = Fn10763(m, b+172, b+464, kj, kk, kl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[579]))) = cJ
	if cJ == 0 {
		goto a
	}
	aa = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = km
	kn = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[580])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = kn
	ko = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[581])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ko
	kp = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[256])))
	kq = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[582])))
	kr = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[583])))
	cK = Fn10763(m, b+168, b+464, kp, kq, kr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[584]))) = cK
	if cK == 0 {
		goto a
	}
	ab = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = ks
	kt = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[580])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = kt
	ku = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[585])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ku
	kv = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[256])))
	kw = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[586])))
	kx = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[587])))
	cL = Fn10763(m, b+164, b+464, kv, kw, kx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[588]))) = cL
	if cL == 0 {
		goto a
	}
	a1 = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = ky
	kz = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[589])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = kz
	kA = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[256])))
	kB = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[590])))
	kC = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[591])))
	cM = Fn10763(m, b+160, b+464, kA, kB, kC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[592]))) = cM
	if cM == 0 {
		goto a
	}
	z = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = kD
	kE = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[491])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = kE
	kF = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[593])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = kF
	kG = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[594])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = kG
	kH = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[256])))
	kI = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[595])))
	kJ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[596])))
	cN = Fn10763(m, b+156, b+464, kH, kI, kJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[597]))) = cN
	if cN == 0 {
		goto a
	}
	ac = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = kK
	kL = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[504])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = kL
	kM = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[598])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = kM
	kN = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[256])))
	kO = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[380])))
	kP = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[599])))
	cO = Fn10763(m, b+152, b+464, kN, kO, kP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[600]))) = cO
	if cO == 0 {
		goto a
	}
	a2 = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = kQ
	kR = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[601])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = kR
	kS = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[256])))
	kT = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[293])))
	kU = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[602])))
	cP = Fn10763(m, b+148, b+464, kS, kT, kU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[603]))) = cP
	if cP == 0 {
		goto a
	}
	ad = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = kV
	kW = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[503])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = kW
	kX = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[604])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = kX
	kY = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[256])))
	kZ = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[605])))
	k0 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[606])))
	cQ = Fn10763(m, b+144, b+464, kY, kZ, k0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[607]))) = cQ
	if cQ == 0 {
		goto a
	}
	a3 = m.G1
	k1 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[608])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = k1
	k2 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[609])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = k2
	k3 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[256])))
	k4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[610])))
	k5 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[611])))
	cR = Fn10763(m, b+140, b+464, k3, k4, k5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[612]))) = cR
	if cR == 0 {
		goto a
	}
	ae = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = k6
	k7 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[613])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = k7
	k8 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[614])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = k8
	k9 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[256])))
	la = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[615])))
	lb = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[616])))
	cS = Fn10763(m, b+136, b+464, k9, la, lb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[617]))) = cS
	if cS == 0 {
		goto a
	}
	af = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = lc
	ld = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[613])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = ld
	le = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[618])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = le
	lf = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[256])))
	lg = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[380])))
	lh = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[619])))
	cT = Fn10763(m, b+132, b+464, lf, lg, lh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[620]))) = cT
	if cT == 0 {
		goto a
	}
	ag = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = li
	lj = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = lj
	lk = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[621])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = lk
	ll = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[256])))
	lm = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[622])))
	ln = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[623])))
	cU = Fn10763(m, b+128, b+464, ll, lm, ln, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[624]))) = cU
	if cU == 0 {
		goto a
	}
	a4 = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = lo
	lp = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[625])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = lp
	lq = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[256])))
	lr = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[626])))
	ls = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[627])))
	cV = Fn10763(m, b+124, b+464, lq, lr, ls, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[628]))) = cV
	if cV == 0 {
		goto a
	}
	j = m.G1
	lt = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = lt
	lu = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[629])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = lu
	lv = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[630])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = lv
	lw = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[455])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = lw
	cW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = cW
	lx = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[631])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = lx
	ly = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[256])))
	lz = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[632])))
	lA = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[633])))
	cX = Fn10763(m, b+120, b+464, ly, lz, lA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[634]))) = cX
	if cX == 0 {
		goto a
	}
	ah = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = lB
	lC = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = lC
	lD = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[635])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = lD
	lE = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[256])))
	lF = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[636])))
	lG = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[637])))
	cY = Fn10763(m, b+116, b+464, lE, lF, lG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[638]))) = cY
	if cY == 0 {
		goto a
	}
	a5 = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = lH
	lI = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[639])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = lI
	lJ = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[256])))
	lK = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[640])))
	lL = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[641])))
	cZ = Fn10763(m, b+112, b+464, lJ, lK, lL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[642]))) = cZ
	if cZ == 0 {
		goto a
	}
	ai = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = lM
	lN = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[640])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = lN
	lO = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[643])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = lO
	lP = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[256])))
	lQ = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[644])))
	lR = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[645])))
	c0 = Fn10763(m, b+108, b+464, lP, lQ, lR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[646]))) = c0
	if c0 == 0 {
		goto a
	}
	d = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = lS
	lT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = lT
	ou = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[647])))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ou
	lU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = lU
	lV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[648])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = lV
	lW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = lW
	lX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[649])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = lX
	lY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[650])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = lY
	lZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[651])))
	l0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[380])))
	l1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[256])))
	l2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[652])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l2
	c1 = Fn10763(m, b+104, b+464, l1, l0, lZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[653]))) = c1
	if c1 == 0 {
		goto a
	}
	s = m.G1
	l3 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = l3
	l4 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[654])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = l4
	l5 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[655])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = l5
	l6 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[656])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = l6
	l7 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[657])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l7
	l8 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[256])))
	l9 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[636])))
	ma = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[658])))
	c2 = Fn10763(m, b+100, b+464, l8, l9, ma, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[659]))) = c2
	if c2 == 0 {
		goto a
	}
	aj = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = mb
	mc = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = mc
	md = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[660])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = md
	me = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[256])))
	mf = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[380])))
	mg = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[661])))
	c3 = Fn10763(m, b+96, b+464, me, mf, mg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[662]))) = c3
	if c3 == 0 {
		goto a
	}
	ak = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = mh
	mi = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = mi
	mj = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[663])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = mj
	mk = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[256])))
	ml = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[664])))
	mm = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[665])))
	c4 = Fn10763(m, b+92, b+464, mk, ml, mm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[666]))) = c4
	if c4 == 0 {
		goto a
	}
	a6 = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = mn
	mo = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[667])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = mo
	mp = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[256])))
	mq = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[668])))
	mr = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[669])))
	c5 = Fn10763(m, b+88, b+464, mp, mq, mr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[670]))) = c5
	if c5 == 0 {
		goto a
	}
	a7 = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = ms
	mt = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[671])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = mt
	mu = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[256])))
	mv = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[672])))
	mw = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[673])))
	c6 = Fn10763(m, b+84, b+464, mu, mv, mw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[674]))) = c6
	if c6 == 0 {
		goto a
	}
	A = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = mx
	my = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[503])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = my
	mz = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[675])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = mz
	mA = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[676])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = mA
	mB = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[256])))
	mC = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[605])))
	mD = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[677])))
	c7 = Fn10763(m, b+80, b+464, mB, mC, mD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[678]))) = c7
	if c7 == 0 {
		goto a
	}
	k = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = mE
	mF = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = mF
	mG = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[562])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = mG
	mH = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[654])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = mH
	c8 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = c8
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = c8
	mI = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[679])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = mI
	mJ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[256])))
	mK = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[680])))
	mL = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[681])))
	c9 = Fn10763(m, b+76, b+464, mJ, mK, mL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[682]))) = c9
	if c9 == 0 {
		goto a
	}
	a8 = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = mM
	mN = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[683])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = mN
	mO = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[256])))
	mP = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[684])))
	mQ = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[685])))
	da = Fn10763(m, b+72, b+464, mO, mP, mQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[686]))) = da
	if da == 0 {
		goto a
	}
	al = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = mR
	mS = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = mS
	mT = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[687])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mT
	mU = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[256])))
	mV = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[380])))
	mW = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[688])))
	db = Fn10763(m, b+68, b+464, mU, mV, mW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[689]))) = db
	if db == 0 {
		goto a
	}
	am = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = mX
	mY = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[491])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = mY
	mZ = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[690])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = mZ
	m0 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[256])))
	m1 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[472])))
	m2 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[691])))
	dc = Fn10763(m, b+64, b+464, m0, m1, m2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[692]))) = dc
	if dc == 0 {
		goto a
	}
	an = m.G1
	m3 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = m3
	m4 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = m4
	m5 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[693])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = m5
	m6 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[256])))
	m7 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[496])))
	m8 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[694])))
	dd = Fn10763(m, b+60, b+464, m6, m7, m8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[695]))) = dd
	if dd == 0 {
		goto a
	}
	ao = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = m9
	na = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[696])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = na
	nb = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[697])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nb
	nc = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[256])))
	nd = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[542])))
	ne = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[698])))
	de = Fn10763(m, b+56, b+464, nc, nd, ne, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[699]))) = de
	if de == 0 {
		goto a
	}
	g = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[696])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = nf
	ng = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[491])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = ng
	nh = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[700])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = nh
	ni = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = ni
	nj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = nj
	nk = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[701])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = nk
	nl = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[702])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nl
	nm = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[256])))
	nn = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[703])))
	no = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[704])))
	df = Fn10763(m, b+52, b+464, nm, nn, no, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[705]))) = df
	if df == 0 {
		goto a
	}
	a9 = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[706])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = np
	nq = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[707])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nq
	nr = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[256])))
	ns = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[708])))
	nt = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[709])))
	dg = Fn10763(m, b+48, b+464, nr, ns, nt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[710]))) = dg
	if dg == 0 {
		goto a
	}
	ba = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[504])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = nu
	nv = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[711])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = nv
	nw = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[256])))
	nx = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[712])))
	ny = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[713])))
	dh = Fn10763(m, b+44, b+464, nw, nx, ny, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[714]))) = dh
	if dh == 0 {
		goto a
	}
	bb = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[706])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = nz
	nA = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[715])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = nA
	nB = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[256])))
	nC = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[526])))
	nD = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[716])))
	di = Fn10763(m, b+40, b+464, nB, nC, nD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[717]))) = di
	if di == 0 {
		goto a
	}
	bc = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[706])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = nE
	nF = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[718])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = nF
	nG = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[256])))
	nH = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[546])))
	nI = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[719])))
	dj = Fn10763(m, b+36, b+464, nG, nH, nI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[720]))) = dj
	if dj == 0 {
		goto a
	}
	B = m.G1
	nJ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[409])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = nJ
	nK = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[721])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = nK
	dk = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = dk
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = dk
	nL = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[722])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = nL
	nM = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[256])))
	nN = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[550])))
	nO = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[723])))
	dl = Fn10763(m, b+32, b+464, nM, nN, nO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[724]))) = dl
	if dl == 0 {
		goto a
	}
	bd = m.G1
	nP = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[706])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = nP
	nQ = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[725])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = nQ
	nR = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[256])))
	nS = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[554])))
	nT = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[726])))
	dm = Fn10763(m, b+28, b+464, nR, nS, nT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[727]))) = dm
	if dm == 0 {
		goto a
	}
	be = m.G1
	nU = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[706])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = nU
	nV = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[728])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = nV
	nW = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[256])))
	nX = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[573])))
	nY = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[729])))
	dn = Fn10763(m, b+24, b+464, nW, nX, nY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[730]))) = dn
	if dn == 0 {
		goto a
	}
	C = m.G1
	nZ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[731])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = nZ
	n0 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = n0
	n1 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[732])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = n1
	n2 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[733])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n2
	n3 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[256])))
	n4 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[734])))
	n5 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[735])))
	do = Fn10763(m, b+20, b+464, n3, n4, n5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[736]))) = do
	if do == 0 {
		goto a
	}
	bf = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = n6
	n7 = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[737])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n7
	n8 = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[256])))
	n9 = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[738])))
	oa = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[739])))
	dp = Fn10763(m, b+16, b+464, n8, n9, oa, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[740]))) = dp
	if dp == 0 {
		goto a
	}
	D = m.G1
	ob = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = ob
	oc = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[741])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = oc
	od = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[701])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = od
	oe = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[742])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = oe
	of = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[256])))
	og = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[743])))
	oh = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[744])))
	dq = Fn10763(m, b+12, b+464, of, og, oh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[745]))) = dq
	if dq == 0 {
		goto a
	}
	ap = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = oi
	oj = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[746])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = oj
	ok = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[747])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ok
	ol = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[256])))
	om = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[748])))
	on = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[749])))
	dr = Fn10763(m, b+8, b+464, ol, om, on, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[750]))) = dr
	if dr == 0 {
		goto a
	}
	E = m.G1
	oo = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = oo
	op = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[751])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = op
	ds = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = ds
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = ds
	oq = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[752])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = oq
	or = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[256])))
	os = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[753])))
	ot = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[754])))
	dt = Fn10763(m, b+4, b+464, or, os, ot, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[755]))) = dt
	if dt == 0 {
		goto a
	}
	du = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < du {
		bg = 0
		goto b
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dv
	bh = 0
	if dv == bh {
		dy = bh
		goto c
	}
	bg = bh
b:
	m.G0 = b + 512
	return bg
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bg = dy
	goto b
a:
	dw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dw {
		bg = bj
		goto b
	}
	bi = -1
	dx = dw + bi
	*(*int32)(unsafe.Add(a, uint32(c))) = dx
	if dx != 0 {
		bg = bi
		goto b
	}
	dy = bi
	goto c
}
