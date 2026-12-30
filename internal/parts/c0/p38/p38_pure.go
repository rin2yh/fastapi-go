//go:build !arm64 && !amd64

package p38

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p37"
	"unsafe"
)

func Fn698(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j6, b, cF, j7, cG, cH, dP, cI, dQ, cJ, dR, cK, dS, cL, j8, j9 int32
	var dT, ka, dU, kb, dV, aQ, kc, cM, kd, cN, ke, bN, dW, cO, cP, dX int32
	var cQ, dY, cR, dZ, kf, d0, kg, d1, aR, kh, d2, d3, ki, kj, kk, f int32
	var y, G, d4, d5, e, d6, d7, kl, cS, km, aS, d8, d9, kn, ko, kp int32
	var ea, C, kq, kr, cT, cU, eb, ec, ed, ee, au, ef, T, eg, ks, kt int32
	var U, eh, d, ei, ej, ek, el, em, en, eo, ep, eq, er, es, et, ku int32
	var cV, kv, aT, eu, ev, kw, kx, ky, ew, D, kz, kA, cW, cX, ex, ey int32
	var ez, eA, V, av, eB, eC, kB, kC, W, eD, z, eE, eF, eG, eH, eI int32
	var eJ, eK, eL, eM, cY, eN, eO, kD, eP, kE, eQ, kF, kG, w, eR, kH int32
	var kI, kJ, kK, eS, eT, eU, eV, eW, kL, eX, kM, eY, kN, kO, x, kP int32
	var kQ, kR, kS, eZ, e0, e1, e2, e3, kT, e4, kU, cZ, kV, aU, e5, e6 int32
	var kW, kX, kY, kZ, k0, e7, E, k1, k2, c0, c1, e8, e9, fa, fb, aV int32
	var aw, fc, fd, fe, ff, fg, fh, fi, fj, k3, k4, fk, k5, fl, k6, c int32
	var k7, fm, k8, fn, k9, la, j, lb, fo, c2, lc, ld, le, lf, aW, c3 int32
	var fp, fq, lg, fr, lh, li, lj, lk, ll, fs, lm, ft, ln, aX, fu, lo int32
	var fv, fw, lp, c4, lq, aY, fx, fy, lr, ls, lt, fz, h, lu, fA, lv int32
	var fB, lw, lx, H, bO, ly, fC, lz, fD, lA, lB, X, fE, c5, t, fF int32
	var fG, fH, fI, lC, fJ, lD, fK, lE, lF, u, fL, fM, fN, lG, lH, fO int32
	var fP, fQ, lI, bP, c6, fR, k, lJ, fS, lK, fT, lL, lM, v, c7, c8 int32
	var c9, lN, lO, fU, fV, fW, fX, lP, da, bQ, fY, g, lQ, lR, fZ, lS int32
	var f0, f1, f2, lT, f3, f4, lU, lV, f5, lW, f6, f7, lX, lY, lZ, l4 int32
	var i, f8, f9, ga, gb, gc, l5, l6, gd, ge, gf, gg, l7, db, bR, gh int32
	var A, l8, gi, l9, gj, ma, mb, I, gk, gl, mc, gm, md, gn, me, mf int32
	var Y, gp, aZ, gq, gr, gs, gt, mg, mh, dc, dd, gu, gv, gw, gx, ax int32
	var gy, gz, a0, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, a1, gL int32
	var gM, gN, gO, mi, de, mj, a2, gP, gQ, mk, ml, mm, gR, ay, gS, mn int32
	var mo, gT, gU, gV, gW, gX, mp, gY, mq, gZ, mr, ms, l, mt, g0, df int32
	var mu, mv, mw, mx, a3, dg, g1, g2, my, g3, mz, mA, mB, mC, mD, g4 int32
	var mE, g5, mF, a4, g6, mG, g7, a5, g8, g9, ha, hb, mH, dh, mI, a6 int32
	var hc, hd, mJ, mK, mL, he, az, hf, mM, mN, hg, hh, hi, hj, hk, mO int32
	var hl, mP, hm, mQ, mR, n, mS, hn, mT, mU, mV, mW, a7, di, ho, hp int32
	var mX, hq, mY, mZ, m0, m1, m2, hr, m3, hs, m4, a8, ht, hu, m5, hv int32
	var bS, hw, hx, hy, hz, m6, hA, m7, hB, m8, m9, o, na, hC, nb, nc int32
	var nd, ne, a9, dj, hD, hE, nf, hF, ng, nh, ni, nj, nk, hG, nl, hH int32
	var nm, ba, hI, hJ, nn, hK, bT, hL, hM, hN, hO, no, hP, np, hQ, nq int32
	var nr, p, ns, hR, nt, nu, nv, nw, bb, dk, hS, hT, nx, hU, ny, nz int32
	var nA, nB, nC, hV, nD, hW, nE, bc, hX, hY, nF, hZ, bU, h0, h1, nG int32
	var nH, nI, nJ, h2, nK, h3, nL, h4, nM, nN, q, nO, h5, nP, nQ, nR int32
	var nS, bd, dl, h6, h7, nT, h8, nU, nV, nW, nX, nY, h9, nZ, ia, n0 int32
	var be, ib, ic, n1, id, bV, ie, ig, n2, n3, n4, n5, ih, ii, n6, n7 int32
	var n8, ij, ik, n9, oa, bf, bW, il, ob, oc, im, in, io, ip, iq, od int32
	var oe, F, of, ir, og, is, oh, oi, J, bX, oj, it, ok, iu, ol, om int32
	var Z, iv, iw, aA, ix, iy, iz, iA, bY, dm, iB, iC, iD, iE, K, L int32
	var N, O, P, Q, R, iF, iG, on, oo, bg, iH, op, oq, iI, iJ, iK int32
	var iL, iM, or, os, S, ot, iN, ou, iO, ov, ow, aa, dn, do, iP, ox int32
	var iQ, oy, iR, oz, oA, ab, aB, iS, iT, iU, iV, iW, bZ, iX, iY, iZ int32
	var i0, i1, i2, ac, aC, oB, bh, bi, bj, bk, bl, bm, dp, b0, bn, b1 int32
	var B, ad, oC, oD, b2, i3, i4, i5, i6, i7, ae, af, dq, i8, i9, b3 int32
	var ja, jb, jc, jd, je, jf, jg, jh, dr, ji, jj, ag, ah, ai, aj, ak int32
	var jk, ds, dt, du, dv, dw, dx, dy, jl, al, bo, bp, bq, br, bs, bt int32
	var bu, bv, jm, jn, r, s, jo, jp, jq, jr, js, jt, b4, dz, dA, dB int32
	var dC, dD, dE, dF, dG, dH, dI, b5, b6, b7, b8, b9, ca, cb, cc, cd int32
	var ce, ju, jv, aD, aE, aF, aG, aH, aI, aJ, aK, aL, cf, cg, ch, ci int32
	var cj, ck, cl, cm, cn, jw, jx, bw, bx, by, bz, bA, bB, bC, bD, co int32
	var cp, cq, cr, cs, ct, cu, cv, jy, jz, am, an, ao, ap, aq, ar, as int32
	var jA, jB, jC, jD, jE, jF, aM, aN, aO, bE, jG, dJ, dK, dL, dM, dN int32
	var jH, bF, bG, bH, bI, jI, jJ, bJ, bK, bL, jK, jL, at, aP, jM, jN int32
	var cw, jO, jP, cx, jQ, jR, cy, jS, jT, cz, jU, jV, dO, cA, oE, oF int32
	var oG, cB, jW, jX, cC, jY, jZ, cD, j0, j1, cE, j2, j3, j4, bM int32
	var j5, oH, oI int64
	_, _, _, _ = kh, kk, n8, oG
	j6 = m.G0
	b = j6 - 128
	m.G0 = b
	j5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j5
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = j5
	cF = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j7
	oH = *(*int64)(unsafe.Add(a, uint32(cF)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = oH
	oI = *(*int64)(unsafe.Add(a, uint32(cF)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = oI
	if l3 == 0 {
		goto ab
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cG < 0 {
		goto w
	}
	if cG == 0 {
		goto ab
	}
	switch l2 {
	case 0:
		goto ac
	case 1:
		goto ad
	case 2:
		goto ae
	case 3:
		goto af
	case 4:
		goto bs
	default:
	}
bt:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aR + 94614
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aR + 30796
	kh = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto bu
	}
	d2 = aR + 6360
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d2
	if l2 < 3 {
		goto bw
	}
	d3 = 4
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d3
	ki = m.G10
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	kk = m.Env.PyErr_Format(m, kj, aR+124823, b)
	a = m.M
k:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cC == 0 {
		goto x
	}
	jY = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < jY {
		goto x
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = jZ
	if jZ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
x:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if cD == 0 {
		goto y
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < j0 {
		goto y
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = j1
	if j1 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
y:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if cE == 0 {
		goto z
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < j2 {
		goto z
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = j3
	if j3 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
z:
	j4 = m.G1
	Fn389(m, j4+94595, 1975, j4+2451)
	a = m.M
	bM = 0
l:
	m.G0 = b + 128
	return bM
w:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cB == 0 {
		goto k
	}
	jW = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < jW {
		goto k
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = jX
	if jX != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
	goto k
A:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = dO
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	cA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cA + 94614
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cA + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cA + 30796
	oE = m.G10
	oF = *(*int32)(unsafe.Add(a, uint32(oE)))
	oG = m.Env.PyErr_Format(m, oF, cA+124823, b+48)
	a = m.M
	goto w
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+120))
	G = *(*int32)(unsafe.Add(a, uint32(b)+116))
	d4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < d4 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = d4 + 1
by:
	d5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < d5 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = d5 + 1
bz:
	e = *(*int32)(unsafe.Add(a, uint32(b)+112))
	d6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < d6 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = d6 + 1
bA:
	d7 = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[3])))
	cS = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[4])))
	km = *(*int32)(unsafe.Add(a, uint32(cS)+12))
	aS = m.Env.X_PyDict_GetItem_KnownHash(m, kl, cS, km)
	a = m.M
	if aS == 0 {
		goto bB
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < d8 {
		C = aS
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = d8 + 1
	C = aS
ag:
	kq = *(*int32)(unsafe.Add(a, uint32(C)+4))
	kr = m.G43
	if kq == kr {
		goto bC
	}
	au = C
	ef = b + 84
	T = 0
	eg = -2147483647
bD:
	ks = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ks
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = T
	kt = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[5])))
	if U == 0 {
		ep = au
		eq = T
		goto bE
	}
	eh = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eh {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = eh + 1
bF:
	d = m.Env.PyObject_Vectorcall(m, au, ef, eg, U)
	a = m.M
	if T == 0 {
		goto B
	}
	ei = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ei {
		goto B
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ej
	if ej != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
B:
	ek = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ek {
		goto ah
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = el
	if el != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ah:
	em = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < em {
		goto ai
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = en
	if en != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ai:
	if d != 0 {
		goto bG
	}
	eo = 0
	ep = eo
	eq = eo
bE:
	jo = y
	jp = ep
	jq = f
	jr = G
	js = eq
	jt = 1986
bH:
	b4 = 0
	dz = jo
	dA = jp
	dB = jq
	dC = jr
	dD = b4
	dE = js
	dF = b4
	dG = jt
	dH = b4
	dI = b4
bI:
	if dE == 0 {
		aD = dz
		aE = dA
		aF = dB
		aG = dC
		aH = dD
		aI = dF
		aJ = dG
		aK = dH
		aL = dI
		goto m
	}
	b5 = dz
	b6 = dA
	b7 = dB
	b8 = dC
	b9 = dD
	ca = dE
	cb = dF
	cc = dG
	cd = dH
	ce = dI
bJ:
	ju = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < ju {
		aD = b5
		aE = b6
		aF = b7
		aG = b8
		aH = b9
		aI = cb
		aJ = cc
		aK = cd
		aL = ce
		goto m
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = jv
	if jv != 0 {
		aD = b5
		aE = b6
		aF = b7
		aG = b8
		aH = b9
		aI = cb
		aJ = cc
		aK = cd
		aL = ce
		goto m
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
	aD = b5
	aE = b6
	aF = b7
	aG = b8
	aH = b9
	aI = cb
	aJ = cc
	aK = cd
	aL = ce
m:
	if aE == 0 {
		bw = aD
		bx = aF
		by = aG
		bz = aH
		bA = aI
		bB = aJ
		bC = aK
		bD = aL
		goto C
	}
	cf = aD
	cg = aE
	ch = aF
	ci = aG
	cj = aH
	ck = aI
	cl = aJ
	cm = aK
	cn = aL
bK:
	jw = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < jw {
		bw = cf
		bx = ch
		by = ci
		bz = cj
		bA = ck
		bB = cl
		bC = cm
		bD = cn
		goto C
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = jx
	if jx != 0 {
		bw = cf
		bx = ch
		by = ci
		bz = cj
		bA = ck
		bB = cl
		bC = cm
		bD = cn
		goto C
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
	bw = cf
	bx = ch
	by = ci
	bz = cj
	bA = ck
	bB = cl
	bC = cm
	bD = cn
C:
	if bz == 0 {
		am = bw
		an = bx
		ao = by
		ap = bA
		aq = bB
		ar = bC
		as = bD
		goto D
	}
	co = bw
	cp = bx
	cq = by
	cr = bz
	cs = bA
	ct = bB
	cu = bC
	cv = bD
bL:
	jy = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < jy {
		am = co
		an = cp
		ao = cq
		ap = cs
		aq = ct
		ar = cu
		as = cv
		goto D
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = jz
	if jz != 0 {
		am = co
		an = cp
		ao = cq
		ap = cs
		aq = ct
		ar = cu
		as = cv
		goto D
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
	am = co
	an = cp
	ao = cq
	ap = cs
	aq = ct
	ar = cu
	as = cv
D:
	if ap == 0 {
		goto E
	}
	jA = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < jA {
		goto E
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = jB
	if jB != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
E:
	if as == 0 {
		goto F
	}
	jC = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < jC {
		goto F
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = jD
	if jD != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
F:
	if ar == 0 {
		aM = am
		aN = an
		aO = ao
		bE = aq
		goto n
	}
	jE = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < jE {
		aM = am
		aN = an
		aO = ao
		bE = aq
		goto n
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = jF
	if jF != 0 {
		aM = am
		aN = an
		aO = ao
		bE = aq
		goto n
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	aM = am
	aN = an
	aO = ao
	bE = aq
n:
	jG = m.G1
	Fn389(m, jG+94595, bE, jG+2451)
	a = m.M
	dJ = 0
	if aO == dJ {
		bJ = aM
		bK = dJ
		bL = aN
		goto aj
	}
	bF = aM
	bG = dJ
	bH = aN
	bI = aO
ak:
	jI = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < jI {
		bJ = bF
		bK = bG
		bL = bH
		goto aj
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = jJ
	if jJ != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
bM:
	if bF == 0 {
		at = bG
		aP = bH
		goto G
	}
	bJ = bF
	bK = bG
	bL = bH
aj:
	jK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < jK {
		at = bK
		aP = bL
		goto G
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = jL
	if jL != 0 {
		at = bK
		aP = bL
		goto G
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
	at = bK
	aP = bL
G:
	jM = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < jM {
		goto al
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = jN
	if jN != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
al:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cw == 0 {
		goto H
	}
	jO = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < jO {
		goto H
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = jP
	if jP != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
H:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cx == 0 {
		goto I
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < jQ {
		goto I
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = jR
	if jR != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
I:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if cy == 0 {
		goto J
	}
	jS = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < jS {
		goto J
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = jT
	if jT != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
J:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if cz == 0 {
		bM = at
		goto l
	}
	jU = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < jU {
		bM = at
		goto l
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = jV
	if jV != 0 {
		bM = at
		goto l
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
	bM = at
	goto l
ab:
	switch l2 + -3 {
	case 0:
		cO = 0
		goto am
	case 1:
		goto bN
	default:
		goto bt
	}
ac:
	cL = 0
	j8 = m.G1
	j9 = Fn526(m, l3, l1+l2<<2, b+80, cL, b+112, l2, cG, j8+94614, cL)
	a = m.M
	if j9 < cL {
		goto w
	}
	dT = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if dT != 0 {
		aQ = dT
		goto bO
	}
	ka = m.G5
	dU = *(*int32)(unsafe.Add(a, uint32(ka)))
	if 1073741823 < dU {
		goto bP
	}
	kb = m.G5
	*(*int32)(unsafe.Add(a, uint32(kb))) = dU + 1
bP:
	dV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dV
	aQ = dV
bO:
	if 2 < uint32(l2) {
		f = aQ
		goto f
	}
	kc = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if kc != 0 {
		goto bQ
	}
	dO = l2
	goto A
ad:
	cK = *(*int32)(unsafe.Add(a, uint32(l1)))
	dS = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < dS {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = dS + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cK
	goto ac
ae:
	cJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < dR {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = dR + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cJ
	goto ad
af:
	cI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < dQ {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = dQ + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cI
	goto ae
bs:
	cH = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dP = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < dP {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = dP + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cH
	goto af
bQ:
	cM = l2 + 1
	if cM == 3 {
		f = aQ
		goto f
	}
	kd = *(*int32)(unsafe.Add(a, uint32(b+112+cM<<2)))
	if kd == 0 {
		dO = cM
		goto A
	}
	cN = l2 + 2
	if cN == 3 {
		f = aQ
		goto f
	}
	ke = *(*int32)(unsafe.Add(a, uint32(b+112+cN<<2)))
	if ke == 0 {
		dO = cN
		goto A
	}
	f = aQ
	goto f
am:
	cP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < dX {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = dX + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < dY {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = dY + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(l1)))
	dZ = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < dZ {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = dZ + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cR
	if cO != 0 {
		f = cO
		goto f
	}
	kf = m.G5
	d0 = *(*int32)(unsafe.Add(a, uint32(kf)))
	if 1073741823 < d0 {
		goto bY
	}
	kg = m.G5
	*(*int32)(unsafe.Add(a, uint32(kg))) = d0 + 1
bY:
	d1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d1
	f = d1
	goto f
bN:
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dW = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < dW {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = dW + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bN
	cO = bN
	goto am
bu:
	d2 = aR + 7330
	goto bv
bw:
	d3 = 3
	goto bx
K:
	jH = m.G1
	Fn389(m, jH+94595, dN, jH+2451)
	a = m.M
	bF = dK
	bG = 0
	bH = dL
	bI = dM
	goto ak
bB:
	d9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d9 == 0 {
		goto b0
	}
	kn = m.G11
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	kp = m.Env.PyErr_GivenExceptionMatches(m, d9, ko)
	a = m.M
	if kp == 0 {
		goto b1
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b0:
	ea = Fn411(m, cS)
	a = m.M
	if ea != 0 {
		C = ea
		goto ag
	}
b1:
	dK = y
	dL = f
	dM = G
	dN = 1986
	goto K
bC:
	cT = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(C)+12))
	eb = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < eb {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = eb + 1
b2:
	ec = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < ec {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = ec + 1
b3:
	ed = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ed {
		goto an
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ee
	if ee != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
an:
	au = cT
	ef = b + 80
	T = cU
	eg = 2
	goto bD
bG:
	er = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < er {
		goto ao
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = es
	if es != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ao:
	et = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[3])))
	cV = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[4])))
	kv = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	aT = m.Env.X_PyDict_GetItem_KnownHash(m, ku, cV, kv)
	a = m.M
	if aT == 0 {
		goto b4
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eu {
		D = aT
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = eu + 1
	D = aT
ap:
	kz = *(*int32)(unsafe.Add(a, uint32(D)+4))
	kA = m.G43
	if kz == kA {
		goto b5
	}
	V = 0
	av = D
	eB = b + 84
	eC = -2147483647
b6:
	kB = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = kB
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = V
	kC = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[5])))
	if W == 0 {
		eL = V
		eM = av
		goto b7
	}
	eD = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eD {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = eD + 1
b8:
	z = m.Env.PyObject_Vectorcall(m, av, eB, eC, W)
	a = m.M
	if V == 0 {
		goto L
	}
	eE = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eE {
		goto L
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eF
	if eF != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
L:
	eG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eG {
		goto aq
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eH
	if eH != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aq:
	eI = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eI {
		goto ar
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = eJ
	if eJ != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ar:
	if z != 0 {
		goto b9
	}
	eK = 0
	eL = eK
	eM = eK
b7:
	cY = 0
	aD = y
	aE = eL
	aF = f
	aG = d
	aH = eM
	aI = cY
	aJ = 1987
	aK = cY
	aL = cY
	goto m
as:
	dK = y
	dL = f
	dM = d
	dN = 1987
	goto K
b4:
	ev = m.Env.PyErr_Occurred(m)
	a = m.M
	if ev == 0 {
		goto ca
	}
	kw = m.G11
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	ky = m.Env.PyErr_GivenExceptionMatches(m, ev, kx)
	a = m.M
	if ky == 0 {
		goto as
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ca:
	ew = Fn411(m, cV)
	a = m.M
	if ew == 0 {
		goto as
	}
	D = ew
	goto ap
b5:
	cW = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(D)+12))
	ex = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < ex {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = ex + 1
cb:
	ey = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < ey {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = ey + 1
cc:
	ez = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ez {
		goto at
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eA
	if eA != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
at:
	V = cX
	av = cW
	eB = b + 80
	eC = 2
	goto b6
b9:
	eN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eN {
		goto au
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eO
	if eO != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
au:
	kD = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[6])))
	kE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(kE)+72))
	if eQ == 0 {
		goto cd
	}
	kF = m.T0[eQ].(func(*base.Module, int32, int32) int32)(m, e, eP)
	a = m.M
	w = kF
ce:
	eR = 1991
	if w == 0 {
		r = f
		s = eR
		goto a
	}
	kH = m.G31
	if w == kH {
		goto av
	}
	kI = m.G30
	if w == kI {
		goto av
	}
	kJ = m.G5
	if w != kJ {
		goto cf
	}
av:
	kK = m.G31
	eU = base.B2i32(w == kK)
cg:
	eV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eV {
		goto aw
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eW
	if eW != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aw:
	if eU != 0 {
		goto ch
	}
	kL = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[6])))
	kM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(kM)+72))
	if eY == 0 {
		goto ci
	}
	kN = m.T0[eY].(func(*base.Module, int32, int32) int32)(m, d, eX)
	a = m.M
	x = kN
cj:
	if x == 0 {
		r = f
		s = eR
		goto a
	}
	kP = m.G31
	if x == kP {
		goto ax
	}
	kQ = m.G30
	if x == kQ {
		goto ax
	}
	kR = m.G5
	if x != kR {
		goto ck
	}
ax:
	kS = m.G31
	e1 = base.B2i32(x == kS)
cl:
	e2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < e2 {
		goto ay
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = e3
	if e3 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ay:
	if e1 == 0 {
		goto cm
	}
ch:
	kT = m.G5
	if f != kT {
		c = f
		goto cn
	}
	e4 = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[3])))
	cZ = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[7])))
	kV = *(*int32)(unsafe.Add(a, uint32(cZ)+12))
	aU = m.Env.X_PyDict_GetItem_KnownHash(m, kU, cZ, kV)
	a = m.M
	if aU == 0 {
		goto co
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < e5 {
		E = aU
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = e5 + 1
	E = aU
az:
	k1 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	k2 = m.G43
	if k1 == k2 {
		goto cp
	}
	aV = E
	aw = 0
	fc = b + 84
	fd = -2147483648
cq:
	fe = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fe
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aw
	ff = Fn400(m, aV, fc, fd)
	a = m.M
	if aw == fe {
		goto M
	}
	fg = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fg {
		goto M
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fh
	if fh != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
M:
	fi = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fi {
		goto aA
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fj
	if fj != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aA:
	k3 = m.G5
	if ff == 0 {
		dr = k3
		goto N
	}
	k4 = m.G5
	fk = *(*int32)(unsafe.Add(a, uint32(k4)))
	if 1073741823 < fk {
		goto aB
	}
	k5 = m.G5
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(k5))) = fl
	if fl != 0 {
		goto aB
	}
	k6 = m.G5
	m.Env.X_Py_Dealloc(m, k6)
	a = m.M
aB:
	c = ff
cn:
	k7 = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[8])))
	k8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(k8)+72))
	if fn == 0 {
		goto cr
	}
	k9 = m.T0[fn].(func(*base.Module, int32, int32) int32)(m, e, fm)
	a = m.M
	j = k9
cs:
	if j != 0 {
		goto ct
	}
	r = c
	s = 1994
a:
	dK = z
	dL = r
	dM = d
	dN = s
	goto K
cd:
	kG = m.Env.PyObject_GetAttr(m, e, eP)
	a = m.M
	w = kG
	goto ce
h:
	jm = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < jm {
		goto aC
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = jn
	if jn != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aC:
	dz = z
	dA = bo
	dB = bp
	dC = d
	dD = bq
	dE = br
	dF = bs
	dG = bt
	dH = bu
	dI = bv
	goto bI
O:
	jl = 0
	al = ds
	bo = dt
	bp = du
	bq = dv
	br = dw
	bs = dx
	bt = dy
	bu = jl
	bv = jl
	goto h
d:
	jk = 0
	ds = ag
	dt = ah
	du = ai
	dv = jk
	dw = aj
	dx = jk
	dy = ak
	goto O
aD:
	ag = ji
	ah = 0
	ai = f
	aj = jj
	ak = 1991
	goto d
cf:
	eS = 0
	eT = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if eT < eS {
		ji = w
		jj = eS
		goto aD
	}
	eU = eT
	goto cg
N:
	r = dr
	s = 1993
	goto a
aE:
	b5 = z
	b6 = ja
	b7 = jb
	b8 = d
	b9 = jc
	ca = jd
	cb = je
	cc = jf
	cd = jg
	ce = jh
	goto bJ
aF:
	b3 = 0
	ja = b3
	jb = c
	jc = b3
	jd = c
	je = b3
	jf = i8
	jg = i9
	jh = b3
	goto aE
aG:
	i8 = 1995
	i9 = 0
	goto aF
aH:
	dq = 0
	co = z
	cp = c
	cq = d
	cr = c
	cs = dq
	ct = 1997
	cu = dq
	cv = dq
	goto bL
e:
	bF = z
	bG = ae
	bH = af
	bI = d
	goto ak
o:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	oC = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	b2 = m.Env.PyObject_VectorcallMethod(m, oD, b+80, int32(-2147483645), int32(0))
	a = m.M
	i3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < i3 {
		goto aI
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = i4
	if i4 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aI:
	if b2 != 0 {
		goto cu
	}
	i5 = m.G1
	Fn389(m, i5+94595, 2017, i5+2451)
	a = m.M
cu:
	i6 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < i6 {
		ae = b2
		af = ad
		goto e
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = i7
	if i7 != 0 {
		ae = b2
		af = ad
		goto e
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	ae = b2
	af = ad
	goto e
P:
	if 1073741823 < b0 {
		B = bn
		ad = b1
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = b0 + 1
	B = bn
	ad = b1
	goto o
Q:
	aM = z
	aN = c
	aO = d
	bE = dp
	goto n
i:
	ds = bh
	dt = bi
	du = bj
	dv = 0
	dw = bk
	dx = bl
	dy = bm
	goto O
g:
	oB = *(*int32)(unsafe.Add(a, uint32(ac)))
	b0 = oB
	bn = ac
	b1 = aC
	goto P
aJ:
	m.Env.X_Py_Dealloc(m, i2)
	a = m.M
	ac = i1
	aC = c
	goto g
aK:
	if iF != 0 {
		goto cv
	}
	iG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iG {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = iG + 1
cw:
	on = m.G1
	oo = *(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[10])))
	bg = Fn383(m, oo)
	a = m.M
	if bg != 0 {
		goto cx
	}
	i8 = 2004
	i9 = 0
	goto aF
c:
	ja = 0
	jb = K
	jc = L
	jd = N
	je = O
	jf = P
	jg = Q
	jh = R
	goto aE
j:
	gL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gL {
		goto aL
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gM
	if gM != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aL:
	if a1 == 0 {
		goto cy
	}
	gN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gN {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gN + 1
cz:
	gO = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[3])))
	de = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[10])))
	mj = *(*int32)(unsafe.Add(a, uint32(de)+12))
	a2 = m.Env.X_PyDict_GetItem_KnownHash(m, mi, de, mj)
	a = m.M
	if a2 == 0 {
		goto cA
	}
	gP = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gP {
		ay = a2
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = gP + 1
	ay = a2
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
	gS = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = mn
	mo = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	gT = m.Env.PyObject_VectorcallMethod(m, mo, b+80, int32(-2147483644), int32(0))
	a = m.M
	gU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gU {
		goto aN
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gV
	if gV != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aN:
	gW = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gW {
		goto aO
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gX
	if gX != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aO:
	if gT != 0 {
		ae = gT
		af = c
		goto e
	}
	r = c
	s = 1995
	goto a
aP:
	a1 = 1
	goto j
cm:
	fw = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[3])))
	c4 = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[13])))
	lq = *(*int32)(unsafe.Add(a, uint32(c4)+12))
	aY = m.Env.X_PyDict_GetItem_KnownHash(m, lp, c4, lq)
	a = m.M
	if aY == 0 {
		goto cB
	}
	fx = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fx {
		h = aY
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = fx + 1
	h = aY
aQ:
	lu = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[14])))
	lv = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(lv)+72))
	if fB == 0 {
		goto cC
	}
	lw = m.T0[fB].(func(*base.Module, int32, int32) int32)(m, e, fA)
	a = m.M
	H = lw
cD:
	if H != 0 {
		goto cE
	}
	bO = 0
	K = f
	L = bO
	N = h
	O = bO
	P = 2013
	Q = bO
	R = bO
	goto c
ci:
	kO = m.Env.PyObject_GetAttr(m, d, eX)
	a = m.M
	x = kO
	goto cj
ck:
	eZ = 0
	e0 = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if e0 < eZ {
		ji = x
		jj = eZ
		goto aD
	}
	e1 = e0
	goto cl
co:
	e6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e6 == 0 {
		goto cF
	}
	kW = m.G11
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	kY = m.G5
	kZ = m.Env.PyErr_GivenExceptionMatches(m, e6, kX)
	a = m.M
	if kZ == 0 {
		dr = kY
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cF:
	k0 = m.G5
	e7 = Fn411(m, cZ)
	a = m.M
	if e7 == 0 {
		dr = k0
		goto N
	}
	E = e7
	goto az
cp:
	c0 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	e8 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < e8 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = e8 + 1
cG:
	e9 = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < e9 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = e9 + 1
cH:
	fa = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fa {
		goto aR
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fb
	if fb != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aR:
	aV = c0
	aw = c1
	fc = b + 80
	fd = 1
	goto cq
cr:
	la = m.Env.PyObject_GetAttr(m, e, fm)
	a = m.M
	j = la
	goto cs
ct:
	lb = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[15])))
	if j == fo {
		goto aP
	}
	c2 = 0
	lc = m.G5
	if j == lc {
		a1 = c2
		goto j
	}
	ld = *(*int32)(unsafe.Add(a, uint32(j)+4))
	le = m.G17
	if ld != le {
		goto cI
	}
	lf = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if lf != 1 {
		a1 = c2
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(j)+16))
	c3 = aW & 32
	fp = int32(uint32(aW)>>2) & 7
	if fp == 1 {
		goto cJ
	}
	if fp != 2 {
		goto cK
	}
	if c3 == 0 {
		goto cL
	}
	if aW&64 != 0 {
		goto cM
	}
	fq = 28
cN:
	lg = int32(*(*uint16)(unsafe.Add(a, uint32(j+fq))))
	aX = lg
p:
	if aX == 78 {
		goto aP
	}
	a1 = c2
	goto j
cI:
	fu = 0
	lo = m.Env.PyObject_RichCompare(m, j, fo, int32(2))
	a = m.M
	fv = Fn424(m, lo)
	a = m.M
	if fu <= fv {
		a1 = fv
		goto j
	}
	ag = j
	ah = 0
	ai = c
	aj = fu
	ak = 1994
	goto d
cK:
	if c3 == 0 {
		goto cO
	}
	if aW&64 != 0 {
		goto cP
	}
	fs = 28
cQ:
	ft = j + fs
cR:
	ln = *(*int32)(unsafe.Add(a, uint32(ft)))
	aX = ln
	goto p
cL:
	lk = *(*int32)(unsafe.Add(a, uint32(j)+28))
	ll = int32(*(*uint16)(unsafe.Add(a, uint32(lk))))
	aX = ll
	goto p
cJ:
	if c3 == 0 {
		goto cS
	}
	if aW&64 != 0 {
		goto cT
	}
	fr = 28
cU:
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(j+fr))))
	aX = lh
	goto p
cM:
	fq = 20
	goto cN
cS:
	li = *(*int32)(unsafe.Add(a, uint32(j)+28))
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(li))))
	aX = lj
	goto p
cT:
	fr = 20
	goto cU
cO:
	lm = *(*int32)(unsafe.Add(a, uint32(j)+28))
	ft = lm
	goto cR
cP:
	fs = 20
	goto cQ
R:
	r = f
	s = 2013
	goto a
cB:
	fy = m.Env.PyErr_Occurred(m)
	a = m.M
	if fy == 0 {
		goto cV
	}
	lr = m.G11
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	lt = m.Env.PyErr_GivenExceptionMatches(m, fy, ls)
	a = m.M
	if lt == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cV:
	fz = Fn411(m, c4)
	a = m.M
	if fz == 0 {
		goto R
	}
	h = fz
	goto aQ
cC:
	lx = m.Env.PyObject_GetAttr(m, e, fA)
	a = m.M
	H = lx
	goto cD
cE:
	ly = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[14])))
	lz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fD = *(*int32)(unsafe.Add(a, uint32(lz)+72))
	if fD == 0 {
		goto cW
	}
	lA = m.T0[fD].(func(*base.Module, int32, int32) int32)(m, d, fC)
	a = m.M
	X = lA
cX:
	fE = 2013
	c5 = 0
	if X == c5 {
		ag = H
		ah = c5
		ai = f
		aj = h
		ak = fE
		goto d
	}
	t = Fn644(m, H, X)
	a = m.M
	if t == 0 {
		bh = H
		bi = c5
		bj = f
		bk = h
		bl = X
		bm = fE
		goto i
	}
	fF = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fF {
		goto aS
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fG
	if fG != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aS:
	fH = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fH {
		goto aT
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fI
	if fI != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aT:
	lC = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[16])))
	lD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(lD)+72))
	if fK == 0 {
		goto cY
	}
	lE = m.T0[fK].(func(*base.Module, int32, int32) int32)(m, e, fJ)
	a = m.M
	u = lE
cZ:
	fL = 0
	fM = 2014
	if u != 0 {
		goto c0
	}
	fN = 0
	K = f
	L = fN
	N = h
	O = fN
	P = fM
	Q = fL
	R = t
	goto c
cW:
	lB = m.Env.PyObject_GetAttr(m, d, fC)
	a = m.M
	X = lB
	goto cX
cY:
	lF = m.Env.PyObject_GetAttr(m, e, fJ)
	a = m.M
	u = lF
	goto cZ
c0:
	lG = *(*int32)(unsafe.Add(a, uint32(u)+4))
	lH = m.G36
	if lG != lH {
		goto c1
	}
	fO = *(*int32)(unsafe.Add(a, uint32(u)))
	if fO <= 1073741823 {
		goto c2
	}
	k = u
S:
	lJ = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[16])))
	lK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fT = *(*int32)(unsafe.Add(a, uint32(lK)+72))
	if fT == 0 {
		goto c3
	}
	lL = m.T0[fT].(func(*base.Module, int32, int32) int32)(m, d, fS)
	a = m.M
	v = lL
c4:
	c7 = 2014
	c8 = 0
	if v != 0 {
		goto c5
	}
	c9 = 0
	al = k
	bo = c8
	bp = f
	bq = c9
	br = h
	bs = c9
	bt = c7
	bu = c9
	bv = t
	goto h
aU:
	if 1073741823 < c6 {
		k = bP
		goto S
	}
	fR = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fR
	if fR != 0 {
		k = bP
		goto S
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	k = bP
	goto S
c1:
	fQ = m.Env.PyNumber_Long(m, u)
	a = m.M
	if fQ != 0 {
		goto c6
	}
	K = f
	L = 0
	N = h
	O = u
	P = fM
	Q = fL
	R = t
	goto c
c2:
	fP = fO + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = fP
	bP = u
	c6 = fP
	goto aU
c6:
	lI = *(*int32)(unsafe.Add(a, uint32(u)))
	bP = fQ
	c6 = lI
	goto aU
c3:
	lM = m.Env.PyObject_GetAttr(m, d, fS)
	a = m.M
	v = lM
	goto c4
c5:
	lN = *(*int32)(unsafe.Add(a, uint32(v)+4))
	lO = m.G36
	if lN != lO {
		goto c7
	}
	fU = *(*int32)(unsafe.Add(a, uint32(v)))
	if fU <= 1073741823 {
		goto c8
	}
	g = v
T:
	lQ = m.G5
	if k == lQ {
		goto c9
	}
	lR = m.G5
	if g == lR {
		goto U
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if 15 < uint32(fZ) {
		goto da
	}
	lS = *(*int32)(unsafe.Add(a, uint32(k)+12))
	f0 = lS * (1 - fZ&3)
	if f0 != 0 {
		goto db
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < f1 {
		i = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = f1 + 1
	i = k
b:
	if i != 0 {
		goto dc
	}
	f8 = 0
	al = k
	bo = c8
	bp = f
	bq = f8
	br = h
	bs = f8
	bt = c7
	bu = g
	bv = t
	goto h
aV:
	if 1073741823 < da {
		g = bQ
		goto T
	}
	fY = da + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fY
	if fY != 0 {
		g = bQ
		goto T
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	g = bQ
	goto T
c7:
	fW = m.Env.PyNumber_Long(m, v)
	a = m.M
	if fW != 0 {
		goto dd
	}
	fX = 0
	al = k
	bo = c8
	bp = f
	bq = fX
	br = h
	bs = v
	bt = c7
	bu = fX
	bv = t
	goto h
c8:
	fV = fU + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = fV
	da = fV
	bQ = v
	goto aV
dd:
	lP = *(*int32)(unsafe.Add(a, uint32(v)))
	da = lP
	bQ = fW
	goto aV
c9:
	lZ = m.G5
	l4 = m.Env.PyNumber_Multiply(m, lZ, g)
	a = m.M
	i = l4
	goto b
U:
	lY = Fn670(m, k, g)
	a = m.M
	i = lY
	goto b
aW:
	lW = m.G36
	f6 = *(*int32)(unsafe.Add(a, uint32(lW)+48))
	if f6 == 0 {
		goto U
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+8))
	if f7 == 0 {
		goto U
	}
	lX = m.T0[f7].(func(*base.Module, int32, int32) int32)(m, k, g)
	a = m.M
	i = lX
	goto b
da:
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if lV&1 == 0 {
		goto aW
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < f5 {
		i = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = f5 + 1
	i = g
	goto b
db:
	f2 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 15 < uint32(f2) {
		goto aW
	}
	lT = *(*int32)(unsafe.Add(a, uint32(g)+12))
	f3 = lT * (1 - f2&3)
	if f3 != 0 {
		goto de
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < f4 {
		i = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = f4 + 1
	i = g
	goto b
de:
	lU = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(f3)*base.I64_extend_i32_s(f0))
	a = m.M
	i = lU
	goto b
dc:
	f9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < f9 {
		goto aX
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ga
	if ga != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aX:
	gb = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gb {
		goto aY
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gc
	if gc != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aY:
	l5 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	l6 = m.G17
	if l5 != l6 {
		goto df
	}
	gd = *(*int32)(unsafe.Add(a, uint32(i)))
	if gd <= 1073741823 {
		goto dg
	}
	A = i
V:
	l8 = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[8])))
	l9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gj = *(*int32)(unsafe.Add(a, uint32(l9)+72))
	if gj == 0 {
		goto dh
	}
	ma = m.T0[gj].(func(*base.Module, int32, int32) int32)(m, e, gi)
	a = m.M
	I = ma
di:
	gk = 0
	gl = 2015
	if I != 0 {
		goto dj
	}
	K = f
	L = gk
	N = h
	O = 0
	P = gl
	Q = A
	R = t
	goto c
aZ:
	if 1073741823 < db {
		A = bR
		goto V
	}
	gh = db + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gh
	if gh != 0 {
		A = bR
		goto V
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	A = bR
	goto V
df:
	gf = m.Env.PyObject_Str(m, i)
	a = m.M
	if gf != 0 {
		goto dk
	}
	gg = 0
	K = f
	L = gg
	N = h
	O = i
	P = 2014
	Q = gg
	R = t
	goto c
dg:
	ge = gd + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = ge
	db = ge
	bR = i
	goto aZ
dk:
	l7 = *(*int32)(unsafe.Add(a, uint32(i)))
	db = l7
	bR = gf
	goto aZ
dh:
	mb = m.Env.PyObject_GetAttr(m, e, gi)
	a = m.M
	I = mb
	goto di
dj:
	mc = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[8])))
	md = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gn = *(*int32)(unsafe.Add(a, uint32(md)+72))
	if gn == 0 {
		goto dl
	}
	me = m.T0[gn].(func(*base.Module, int32, int32) int32)(m, d, gm)
	a = m.M
	Y = me
dm:
	if Y == 0 {
		K = f
		L = gk
		N = h
		O = I
		P = gl
		Q = A
		R = t
		goto c
	}
	gp = 0
	aZ = Fn592(m, I, Y, gp)
	a = m.M
	if aZ != 0 {
		goto dn
	}
	al = Y
	bo = gp
	bp = f
	bq = 0
	br = h
	bs = I
	bt = 2015
	bu = A
	bv = t
	goto h
dl:
	mf = m.Env.PyObject_GetAttr(m, d, gm)
	a = m.M
	Y = mf
	goto dm
dn:
	gq = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gq {
		goto a0
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gr
	if gr != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
a0:
	gs = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gs {
		goto a1
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gt
	if gt != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
a1:
	mg = *(*int32)(unsafe.Add(a, uint32(h)+4))
	mh = m.G43
	if mg == mh {
		goto do
	}
	ax = 0
	gy = b + 80 | 4
	gz = -2147483645
	a0 = h
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ax
	gA = Fn400(m, a0, gy, gz)
	a = m.M
	if ax == 0 {
		goto W
	}
	gB = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gB {
		goto W
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gC
	if gC != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
W:
	gD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gD {
		goto a2
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gE
	if gE != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
a2:
	gF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gF {
		goto a3
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gG
	if gG != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
a3:
	gH = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < gH {
		goto a4
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gI
	if gI != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
a4:
	gJ = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gJ {
		goto a5
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gK
	if gK != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
a5:
	if gA != 0 {
		ac = gA
		aC = f
		goto g
	}
	goto R
do:
	dc = *(*int32)(unsafe.Add(a, uint32(h)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(h)+12))
	gu = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < gu {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = gu + 1
dq:
	gv = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < gv {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = gv + 1
dr:
	gw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gw {
		goto a6
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gx
	if gx != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
a6:
	ax = dd
	gy = b + 80
	gz = 4
	a0 = dc
	goto dp
cy:
	mp = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[8])))
	mq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gZ = *(*int32)(unsafe.Add(a, uint32(mq)+72))
	if gZ == 0 {
		goto ds
	}
	mr = m.T0[gZ].(func(*base.Module, int32, int32) int32)(m, d, gY)
	a = m.M
	l = mr
dt:
	if l != 0 {
		goto du
	}
	r = c
	s = 1996
	goto a
cA:
	gQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if gQ == 0 {
		goto dv
	}
	mk = m.G11
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	mm = m.Env.PyErr_GivenExceptionMatches(m, gQ, ml)
	a = m.M
	if mm == 0 {
		goto aG
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dv:
	gR = Fn411(m, de)
	a = m.M
	if gR == 0 {
		goto aG
	}
	ay = gR
	goto aM
ds:
	ms = m.Env.PyObject_GetAttr(m, d, gY)
	a = m.M
	l = ms
	goto dt
du:
	mt = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[15])))
	if l == g0 {
		goto a7
	}
	df = 0
	mu = m.G5
	if l == mu {
		a5 = df
		goto q
	}
	mv = *(*int32)(unsafe.Add(a, uint32(l)+4))
	mw = m.G17
	if mv != mw {
		goto dw
	}
	mx = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if mx != 1 {
		a5 = df
		goto q
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	dg = a3 & 32
	g1 = int32(uint32(a3)>>2) & 7
	if g1 == 1 {
		goto dx
	}
	if g1 != 2 {
		goto dy
	}
	if dg == 0 {
		goto dz
	}
	if a3&64 != 0 {
		goto dA
	}
	g2 = 28
dB:
	my = int32(*(*uint16)(unsafe.Add(a, uint32(l+g2))))
	a4 = my
r:
	if a4 == 78 {
		goto a7
	}
	a5 = df
q:
	g8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < g8 {
		goto a8
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = g9
	if g9 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
a8:
	if a5 == 0 {
		goto dC
	}
	ha = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ha {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ha + 1
dD:
	hb = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[3])))
	dh = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[10])))
	mI = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	a6 = m.Env.X_PyDict_GetItem_KnownHash(m, mH, dh, mI)
	a = m.M
	if a6 == 0 {
		goto dE
	}
	hc = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < hc {
		az = a6
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = hc + 1
	az = a6
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	hf = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = mM
	mN = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	hg = m.Env.PyObject_VectorcallMethod(m, mN, b+80, int32(-2147483644), int32(0))
	a = m.M
	hh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hh {
		goto ba
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hi
	if hi != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ba:
	hj = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < hj {
		goto bb
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = hk
	if hk != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bb:
	if hg != 0 {
		ae = hg
		af = c
		goto e
	}
	r = c
	s = 1997
	goto a
a7:
	a5 = 1
	goto q
dw:
	g6 = 0
	mG = m.Env.PyObject_RichCompare(m, l, g0, int32(2))
	a = m.M
	g7 = Fn424(m, mG)
	a = m.M
	if g6 <= g7 {
		a5 = g7
		goto q
	}
	ag = l
	ah = 0
	ai = c
	aj = g6
	ak = 1996
	goto d
dy:
	if dg == 0 {
		goto dF
	}
	if a3&64 != 0 {
		goto dG
	}
	g4 = 28
dH:
	g5 = l + g4
dI:
	mF = *(*int32)(unsafe.Add(a, uint32(g5)))
	a4 = mF
	goto r
dz:
	mC = *(*int32)(unsafe.Add(a, uint32(l)+28))
	mD = int32(*(*uint16)(unsafe.Add(a, uint32(mC))))
	a4 = mD
	goto r
dx:
	if dg == 0 {
		goto dJ
	}
	if a3&64 != 0 {
		goto dK
	}
	g3 = 28
dL:
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(l+g3))))
	a4 = mz
	goto r
dA:
	g2 = 20
	goto dB
dJ:
	mA = *(*int32)(unsafe.Add(a, uint32(l)+28))
	mB = int32(*(*uint8)(unsafe.Add(a, uint32(mA))))
	a4 = mB
	goto r
dK:
	g3 = 20
	goto dL
dF:
	mE = *(*int32)(unsafe.Add(a, uint32(l)+28))
	g5 = mE
	goto dI
dG:
	g4 = 20
	goto dH
dC:
	mO = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[8])))
	mP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hm = *(*int32)(unsafe.Add(a, uint32(mP)+72))
	if hm == 0 {
		goto dM
	}
	mQ = m.T0[hm].(func(*base.Module, int32, int32) int32)(m, e, hl)
	a = m.M
	n = mQ
dN:
	if n != 0 {
		goto dO
	}
	r = c
	s = 1998
	goto a
dE:
	hd = m.Env.PyErr_Occurred(m)
	a = m.M
	if hd == 0 {
		goto dP
	}
	mJ = m.G11
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)))
	mL = m.Env.PyErr_GivenExceptionMatches(m, hd, mK)
	a = m.M
	if mL == 0 {
		goto aH
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dP:
	he = Fn411(m, dh)
	a = m.M
	if he == 0 {
		goto aH
	}
	az = he
	goto a9
dM:
	mR = m.Env.PyObject_GetAttr(m, e, hl)
	a = m.M
	n = mR
	goto dN
dO:
	mS = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[17])))
	if n != hn {
		goto dQ
	}
	bS = 1
X:
	hw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hw {
		goto bc
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = hx
	if hx != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bc:
	if bS == 0 {
		goto dR
	}
	hy = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hy {
		B = e
		ad = c
		goto o
	}
	hz = hy + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = hz
	b0 = hz
	bn = e
	b1 = c
	goto P
dQ:
	mT = m.G5
	if n == mT {
		bS = 0
		goto X
	}
	mU = *(*int32)(unsafe.Add(a, uint32(n)+4))
	mV = m.G17
	if mU != mV {
		goto dS
	}
	mW = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if mW != 1 {
		goto dT
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	di = a7 & 32
	ho = int32(uint32(a7)>>2) & 7
	if ho == 1 {
		goto dU
	}
	if ho != 2 {
		goto dV
	}
	if di == 0 {
		goto dW
	}
	if a7&64 != 0 {
		goto dX
	}
	hp = 28
dY:
	mX = int32(*(*uint16)(unsafe.Add(a, uint32(n+hp))))
	a8 = mX
s:
	if a8 == 110 {
		ht = 1
		goto dZ
	}
dT:
	ht = 0
dZ:
	bS = ht
	goto X
dS:
	hu = 0
	m5 = m.Env.PyObject_RichCompare(m, n, hn, int32(2))
	a = m.M
	hv = Fn424(m, m5)
	a = m.M
	if hu <= hv {
		bS = hv
		goto X
	}
	ag = n
	ah = 0
	ai = c
	aj = hu
	ak = 1998
	goto d
dV:
	if di == 0 {
		goto d0
	}
	if a7&64 != 0 {
		goto d1
	}
	hr = 28
d2:
	hs = n + hr
d3:
	m4 = *(*int32)(unsafe.Add(a, uint32(hs)))
	a8 = m4
	goto s
dW:
	m1 = *(*int32)(unsafe.Add(a, uint32(n)+28))
	m2 = int32(*(*uint16)(unsafe.Add(a, uint32(m1))))
	a8 = m2
	goto s
dU:
	if di == 0 {
		goto d4
	}
	if a7&64 != 0 {
		goto d5
	}
	hq = 28
d6:
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(n+hq))))
	a8 = mY
	goto s
dX:
	hp = 20
	goto dY
d4:
	mZ = *(*int32)(unsafe.Add(a, uint32(n)+28))
	m0 = int32(*(*uint8)(unsafe.Add(a, uint32(mZ))))
	a8 = m0
	goto s
d5:
	hq = 20
	goto d6
d0:
	m3 = *(*int32)(unsafe.Add(a, uint32(n)+28))
	hs = m3
	goto d3
d1:
	hr = 20
	goto d2
dR:
	m6 = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[8])))
	m7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hB = *(*int32)(unsafe.Add(a, uint32(m7)+72))
	if hB == 0 {
		goto d7
	}
	m8 = m.T0[hB].(func(*base.Module, int32, int32) int32)(m, d, hA)
	a = m.M
	o = m8
d8:
	if o != 0 {
		goto d9
	}
	r = c
	s = 2000
	goto a
d7:
	m9 = m.Env.PyObject_GetAttr(m, d, hA)
	a = m.M
	o = m9
	goto d8
d9:
	na = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[17])))
	if o != hC {
		goto ea
	}
	bT = 1
Y:
	hL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hL {
		goto bd
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hM
	if hM != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bd:
	if bT == 0 {
		goto eb
	}
	hN = *(*int32)(unsafe.Add(a, uint32(d)))
	if hN <= 1073741823 {
		goto ec
	}
	B = d
	ad = c
	goto o
ea:
	nb = m.G5
	if o == nb {
		bT = 0
		goto Y
	}
	nc = *(*int32)(unsafe.Add(a, uint32(o)+4))
	nd = m.G17
	if nc != nd {
		goto ed
	}
	ne = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if ne != 1 {
		goto ee
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	dj = a9 & 32
	hD = int32(uint32(a9)>>2) & 7
	if hD == 1 {
		goto ef
	}
	if hD != 2 {
		goto eg
	}
	if dj == 0 {
		goto eh
	}
	if a9&64 != 0 {
		goto ei
	}
	hE = 28
ej:
	nf = int32(*(*uint16)(unsafe.Add(a, uint32(o+hE))))
	ba = nf
t:
	if ba == 110 {
		hI = 1
		goto ek
	}
ee:
	hI = 0
ek:
	bT = hI
	goto Y
ed:
	hJ = 0
	nn = m.Env.PyObject_RichCompare(m, o, hC, int32(2))
	a = m.M
	hK = Fn424(m, nn)
	a = m.M
	if hJ <= hK {
		bT = hK
		goto Y
	}
	ag = o
	ah = 0
	ai = c
	aj = hJ
	ak = 2000
	goto d
eg:
	if dj == 0 {
		goto el
	}
	if a9&64 != 0 {
		goto em
	}
	hG = 28
en:
	hH = o + hG
eo:
	nm = *(*int32)(unsafe.Add(a, uint32(hH)))
	ba = nm
	goto t
eh:
	nj = *(*int32)(unsafe.Add(a, uint32(o)+28))
	nk = int32(*(*uint16)(unsafe.Add(a, uint32(nj))))
	ba = nk
	goto t
ef:
	if dj == 0 {
		goto ep
	}
	if a9&64 != 0 {
		goto eq
	}
	hF = 28
er:
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(o+hF))))
	ba = ng
	goto t
ei:
	hE = 20
	goto ej
ep:
	nh = *(*int32)(unsafe.Add(a, uint32(o)+28))
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(nh))))
	ba = ni
	goto t
eq:
	hF = 20
	goto er
el:
	nl = *(*int32)(unsafe.Add(a, uint32(o)+28))
	hH = nl
	goto eo
em:
	hG = 20
	goto en
eb:
	no = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[8])))
	np = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hQ = *(*int32)(unsafe.Add(a, uint32(np)+72))
	if hQ == 0 {
		goto es
	}
	nq = m.T0[hQ].(func(*base.Module, int32, int32) int32)(m, e, hP)
	a = m.M
	p = nq
et:
	if p != 0 {
		goto eu
	}
	r = c
	s = 2002
	goto a
ec:
	hO = hN + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = hO
	b0 = hO
	bn = d
	b1 = c
	goto P
es:
	nr = m.Env.PyObject_GetAttr(m, e, hP)
	a = m.M
	p = nr
	goto et
eu:
	ns = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[18])))
	if p != hR {
		goto ev
	}
	bU = 1
Z:
	h0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < h0 {
		goto be
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = h1
	if h1 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
be:
	if bU == 0 {
		goto ew
	}
	nG = m.G31
	if d == nG {
		goto bf
	}
	nH = m.G30
	if d == nH {
		goto bf
	}
	nI = m.G5
	if d != nI {
		goto ex
	}
bf:
	nJ = m.G31
	iF = base.B2i32(d == nJ)
	goto aK
ev:
	nt = m.G5
	if p == nt {
		bU = 0
		goto Z
	}
	nu = *(*int32)(unsafe.Add(a, uint32(p)+4))
	nv = m.G17
	if nu != nv {
		goto ey
	}
	nw = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if nw != 1 {
		goto ez
	}
	bb = *(*int32)(unsafe.Add(a, uint32(p)+16))
	dk = bb & 32
	hS = int32(uint32(bb)>>2) & 7
	if hS == 1 {
		goto eA
	}
	if hS != 2 {
		goto eB
	}
	if dk == 0 {
		goto eC
	}
	if bb&64 != 0 {
		goto eD
	}
	hT = 28
eE:
	nx = int32(*(*uint16)(unsafe.Add(a, uint32(p+hT))))
	bc = nx
u:
	if bc == 70 {
		hX = 1
		goto eF
	}
ez:
	hX = 0
eF:
	bU = hX
	goto Z
ey:
	hY = 0
	nF = m.Env.PyObject_RichCompare(m, p, hR, int32(2))
	a = m.M
	hZ = Fn424(m, nF)
	a = m.M
	if hY <= hZ {
		bU = hZ
		goto Z
	}
	ag = p
	ah = 0
	ai = c
	aj = hY
	ak = 2002
	goto d
eB:
	if dk == 0 {
		goto eG
	}
	if bb&64 != 0 {
		goto eH
	}
	hV = 28
eI:
	hW = p + hV
eJ:
	nE = *(*int32)(unsafe.Add(a, uint32(hW)))
	bc = nE
	goto u
eC:
	nB = *(*int32)(unsafe.Add(a, uint32(p)+28))
	nC = int32(*(*uint16)(unsafe.Add(a, uint32(nB))))
	bc = nC
	goto u
eA:
	if dk == 0 {
		goto eK
	}
	if bb&64 != 0 {
		goto eL
	}
	hU = 28
eM:
	ny = int32(*(*uint8)(unsafe.Add(a, uint32(p+hU))))
	bc = ny
	goto u
eD:
	hT = 20
	goto eE
eK:
	nz = *(*int32)(unsafe.Add(a, uint32(p)+28))
	nA = int32(*(*uint8)(unsafe.Add(a, uint32(nz))))
	bc = nA
	goto u
eL:
	hU = 20
	goto eM
eG:
	nD = *(*int32)(unsafe.Add(a, uint32(p)+28))
	hW = nD
	goto eJ
eH:
	hV = 20
	goto eI
ew:
	nK = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[8])))
	nL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h4 = *(*int32)(unsafe.Add(a, uint32(nL)+72))
	if h4 == 0 {
		goto eN
	}
	nM = m.T0[h4].(func(*base.Module, int32, int32) int32)(m, d, h3)
	a = m.M
	q = nM
eO:
	if q != 0 {
		goto eP
	}
	r = c
	s = 2007
	goto a
ex:
	h2 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= h2 {
		iF = h2
		goto aK
	}
	dp = 2003
	goto Q
eN:
	nN = m.Env.PyObject_GetAttr(m, d, h3)
	a = m.M
	q = nN
	goto eO
eP:
	nO = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[18])))
	if q != h5 {
		goto eQ
	}
	bV = 1
aa:
	ie = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ie {
		goto bg
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ig
	if ig != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bg:
	if bV == 0 {
		goto eR
	}
	n2 = m.G31
	if e == n2 {
		goto bh
	}
	n3 = m.G30
	if e == n3 {
		goto bh
	}
	n4 = m.G5
	if e != n4 {
		goto eS
	}
bh:
	n5 = m.G31
	ij = base.B2i32(e == n5)
eT:
	if ij != 0 {
		goto eU
	}
	ik = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ik {
		goto eV
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ik + 1
eV:
	n9 = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[10])))
	bf = Fn383(m, oa)
	a = m.M
	if bf != 0 {
		goto eW
	}
	bW = 0
	cf = z
	cg = c
	ch = c
	ci = d
	cj = bW
	ck = bW
	cl = 2009
	cm = bW
	cn = bW
	goto bK
eQ:
	nP = m.G5
	if q == nP {
		bV = 0
		goto aa
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	nR = m.G17
	if nQ != nR {
		goto eX
	}
	nS = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if nS != 1 {
		goto eY
	}
	bd = *(*int32)(unsafe.Add(a, uint32(q)+16))
	dl = bd & 32
	h6 = int32(uint32(bd)>>2) & 7
	if h6 == 1 {
		goto eZ
	}
	if h6 != 2 {
		goto e0
	}
	if dl == 0 {
		goto e1
	}
	if bd&64 != 0 {
		goto e2
	}
	h7 = 28
e3:
	nT = int32(*(*uint16)(unsafe.Add(a, uint32(q+h7))))
	be = nT
v:
	if be == 70 {
		ib = 1
		goto e4
	}
eY:
	ib = 0
e4:
	bV = ib
	goto aa
eX:
	ic = 0
	n1 = m.Env.PyObject_RichCompare(m, q, h5, int32(2))
	a = m.M
	id = Fn424(m, n1)
	a = m.M
	if ic <= id {
		bV = id
		goto aa
	}
	jo = z
	jp = ic
	jq = c
	jr = d
	js = q
	jt = 2007
	goto bH
e0:
	if dl == 0 {
		goto e5
	}
	if bd&64 != 0 {
		goto e6
	}
	h9 = 28
e7:
	ia = q + h9
e8:
	n0 = *(*int32)(unsafe.Add(a, uint32(ia)))
	be = n0
	goto v
e1:
	nX = *(*int32)(unsafe.Add(a, uint32(q)+28))
	nY = int32(*(*uint16)(unsafe.Add(a, uint32(nX))))
	be = nY
	goto v
eZ:
	if dl == 0 {
		goto e9
	}
	if bd&64 != 0 {
		goto fa
	}
	h8 = 28
fb:
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(q+h8))))
	be = nU
	goto v
e2:
	h7 = 20
	goto e3
e9:
	nV = *(*int32)(unsafe.Add(a, uint32(q)+28))
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(nV))))
	be = nW
	goto v
fa:
	h8 = 20
	goto fb
e5:
	nZ = *(*int32)(unsafe.Add(a, uint32(q)+28))
	ia = nZ
	goto e8
e6:
	h9 = 20
	goto e7
eR:
	ii = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ii + 18442
	n6 = m.G27
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	n8 = m.Env.PyErr_Format(m, n7, ii+11197, b+32)
	a = m.M
	r = c
	s = 2017
	goto a
eS:
	ih = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= ih {
		ij = ih
		goto eT
	}
	r = c
	s = 2008
	goto a
eU:
	od = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[19])))
	F = Fn383(m, oe)
	a = m.M
	if F != 0 {
		goto fc
	}
	r = c
	s = 2011
	goto a
eW:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bf
	il = m.G1
	ob = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ob
	oc = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	im = m.Env.PyObject_VectorcallMethod(m, oc, b+80, int32(-2147483645), int32(0))
	a = m.M
	in = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < in {
		goto bi
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = io
	if io != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bi:
	ip = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ip {
		goto bj
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = iq
	if iq != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bj:
	if im != 0 {
		ae = im
		af = c
		goto e
	}
	r = c
	s = 2009
	goto a
fc:
	of = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[14])))
	og = *(*int32)(unsafe.Add(a, uint32(e)+4))
	is = *(*int32)(unsafe.Add(a, uint32(og)+72))
	if is == 0 {
		goto fd
	}
	oh = m.T0[is].(func(*base.Module, int32, int32) int32)(m, e, ir)
	a = m.M
	J = oh
fe:
	if J != 0 {
		goto ff
	}
	bX = 0
	K = c
	L = bX
	N = F
	O = bX
	P = 2011
	Q = bX
	R = bX
	goto c
fd:
	oi = m.Env.PyObject_GetAttr(m, e, ir)
	a = m.M
	J = oi
	goto fe
ff:
	oj = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[14])))
	ok = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iu = *(*int32)(unsafe.Add(a, uint32(ok)+72))
	if iu == 0 {
		goto fg
	}
	ol = m.T0[iu].(func(*base.Module, int32, int32) int32)(m, d, it)
	a = m.M
	Z = ol
fh:
	iv = 2011
	iw = 0
	if Z != 0 {
		goto fi
	}
	bh = J
	bi = 0
	bj = c
	bk = F
	bl = iw
	bm = iv
	goto i
fg:
	om = m.Env.PyObject_GetAttr(m, d, it)
	a = m.M
	Z = om
	goto fh
fi:
	aA = Fn644(m, J, Z)
	a = m.M
	if aA == 0 {
		bh = J
		bi = Z
		bj = c
		bk = F
		bl = iw
		bm = iv
		goto i
	}
	ix = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ix {
		goto bk
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = iy
	if iy != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bk:
	iz = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < iz {
		goto bl
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = iA
	if iA != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bl:
	bY = Fn538(m, F, aA)
	a = m.M
	if bY == 0 {
		dm = 0
		K = c
		L = aA
		N = F
		O = dm
		P = 2011
		Q = dm
		R = dm
		goto c
	}
	iB = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < iB {
		goto bm
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = iC
	if iC != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bm:
	iD = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < iD {
		ac = bY
		aC = c
		goto g
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = iE
	if iE == 0 {
		i1 = bY
		i2 = aA
		goto aJ
	}
	ac = bY
	aC = c
	goto g
cv:
	or = m.G1
	os = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[19])))
	S = Fn383(m, os)
	a = m.M
	if S != 0 {
		goto fj
	}
	dp = 2006
	goto Q
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bg
	iH = m.G1
	op = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = op
	oq = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	iI = m.Env.PyObject_VectorcallMethod(m, oq, b+80, int32(-2147483645), int32(0))
	a = m.M
	iJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iJ {
		goto bn
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = iK
	if iK != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bn:
	iL = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < iL {
		goto bo
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = iM
	if iM != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
bo:
	if iI != 0 {
		ae = iI
		af = c
		goto e
	}
	dp = 2004
	goto Q
fj:
	ot = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(ot)+uint32(_consts[14])))
	ou = *(*int32)(unsafe.Add(a, uint32(e)+4))
	iO = *(*int32)(unsafe.Add(a, uint32(ou)+72))
	if iO == 0 {
		goto fk
	}
	ov = m.T0[iO].(func(*base.Module, int32, int32) int32)(m, e, iN)
	a = m.M
	aa = ov
fl:
	dn = 2006
	do = 0
	if aa != 0 {
		goto fm
	}
	iP = 0
	bh = S
	bi = iP
	bj = c
	bk = iP
	bl = do
	bm = dn
	goto i
fk:
	ow = m.Env.PyObject_GetAttr(m, e, iN)
	a = m.M
	aa = ow
	goto fl
fm:
	ox = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[14])))
	oy = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iR = *(*int32)(unsafe.Add(a, uint32(oy)+72))
	if iR == 0 {
		goto fn
	}
	oz = m.T0[iR].(func(*base.Module, int32, int32) int32)(m, d, iQ)
	a = m.M
	ab = oz
fo:
	if ab != 0 {
		goto fp
	}
	iS = 0
fq:
	ds = S
	dt = 0
	du = c
	dv = aa
	dw = iS
	dx = do
	dy = dn
	goto O
fn:
	oA = m.Env.PyObject_GetAttr(m, d, iQ)
	a = m.M
	ab = oA
	goto fo
fr:
	iT = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < iT {
		goto bp
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = iU
	if iU != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bp:
	iV = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < iV {
		goto bq
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = iW
	if iW != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bq:
	bZ = Fn538(m, S, aB)
	a = m.M
	if bZ != 0 {
		goto fs
	}
	bh = S
	bi = aB
	bj = c
	bk = 0
	bl = do
	bm = dn
	goto i
fp:
	aB = Fn644(m, aa, ab)
	a = m.M
	if aB != 0 {
		goto fr
	}
	iS = ab
	goto fq
fs:
	iX = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < iX {
		goto br
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = iY
	if iY != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
br:
	iZ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < iZ {
		ac = bZ
		aC = c
		goto g
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = i0
	if i0 != 0 {
		ac = bZ
		aC = c
		goto g
	}
	i1 = bZ
	i2 = aB
	goto aJ
}
func Fn915(m *base.Module, l0 int32) int32 {
	a := m.M
	var gT, k, gU, bx, gV, gW, gX, by, bz, aR, a4, bA, bB, bC, bD, bE int32
	var bF, a5, gY, gZ, g0, g1, a6, bG, a7, bH, g2, bI, a8, g3, bJ, g4 int32
	var bK, bL, bM, bN, bO, bP, bQ, a9, l, ak, bR, bS, ba, g5, g6, ae int32
	var aS, S, g7, g8, bT, bU, g9, bV, bW, bb, al, ha, hb, bc, aT, bd int32
	var be, aU, aV, bf, bg, aW, bh, hc, hd, bX, bY, aX, he, aY, bZ, b0 int32
	var hf, b1, b2, bi, aZ, b3, hg, b4, b5, bj, bk, b6, b7, b8, b9, ca int32
	var bl, hh, hi, hj, cb, hk, cc, am, cd, ce, cf, cg, hl, hm, ch, hn int32
	var ho, bm, hp, ci, hq, hr, hs, bn, ht, hu, hv, hw, bo, hx, hy, cj int32
	var hz, hA, hB, hC, ck, hD, cl, hE, hF, hG, hH, hI, hJ, hK, hL, hM int32
	var hN, hO, hP, hQ, cm, hR, af, hS, T, cn, hT, co, ag, cp, hU, hV int32
	var hW, cq, cr, cs, ct, cu, hX, hY, U, cv, hZ, cw, ah, cx, h0, h1 int32
	var h2, cy, cz, cA, cB, h3, bp, V, h4, cC, bq, cD, h5, h6, h7, cE int32
	var cF, cG, h8, h9, b, cH, an, ia, ib, ic, id, n, ie, ig, br, cI int32
	var ih, ii, ij, cJ, ik, il, cK, cL, cM, cN, cO, ao, im, in, io, ip int32
	var o, iq, ir, is, it, cP, iu, iv, cQ, cR, cS, cT, cU, ap, iw, ix int32
	var iy, iz, p, iA, iB, iC, iD, cV, iE, iF, cW, cX, cY, cZ, c0, aq int32
	var iG, iH, iI, iJ, q, iK, iL, iM, iN, c1, iO, iP, c2, c3, c4, c5 int32
	var c6, ar, iQ, iR, iS, iT, r, iU, iV, iW, iX, c7, iY, iZ, c8, c9 int32
	var da, db, dc, as, i0, i1, i2, i3, s, i4, i5, i6, i7, dd, i8, i9 int32
	var de, df, dg, dh, di, at, ja, jb, jc, jd, t, je, jf, jg, jh, dj int32
	var ji, jj, dk, dl, dm, dn, do, au, jk, jl, jm, jn, u, jo, jp, jq int32
	var jr, dp, js, jt, dq, dr, ds, dt, du, av, ju, jv, jw, jx, v, jy int32
	var jz, jA, jB, dv, jC, jD, dw, dx, dy, dz, dA, aw, jE, jF, jG, jH int32
	var w, jI, jJ, jK, jL, dB, jM, jN, dC, dD, dE, dF, dG, ax, jO, jP int32
	var jQ, jR, x, jS, jT, jU, jV, dH, jW, jX, dI, dJ, dK, dL, dM, ay int32
	var jY, jZ, j0, j1, y, j2, j3, j4, j5, dN, j6, j7, dO, dP, dQ, dR int32
	var dS, az, j8, j9, ka, kb, z, kc, kd, ke, kf, dT, kg, kh, dU, dV int32
	var dW, dX, dY, aA, ki, kj, kk, kl, A, km, kn, ko, kp, dZ, kq, kr int32
	var d0, d1, d2, d3, ks, kt, d4, ku, kv, d5, W, kw, kx, ky, d6, kz int32
	var kA, d7, d8, d9, ea, eb, aB, kB, kC, kD, kE, B, kF, kG, kH, kI int32
	var ec, kJ, kK, ed, ee, ef, eg, eh, aC, kL, kM, kN, kO, C, kP, kQ int32
	var kR, kS, ei, kT, kU, ej, ek, el, em, en, aD, kV, kW, kX, kY, D int32
	var kZ, k0, k1, k2, eo, k3, k4, ep, eq, er, es, k5, k6, et, k7, k8 int32
	var eu, X, k9, la, lb, ev, lc, ld, ew, ex, ey, ez, eA, aE, le, lf int32
	var lg, lh, E, li, lj, lk, ll, eB, lm, ln, eC, eD, eE, eF, eG, aF int32
	var lo, lp, lq, lr, F, ls, lt, lu, lv, eH, lw, lx, eI, eJ, eK, eL int32
	var eM, aG, ly, lz, lA, lB, G, lC, lD, lE, lF, eN, lG, lH, eO, eP int32
	var eQ, eR, lI, lJ, eS, lK, lL, eT, Y, lM, lN, lO, eU, lP, lQ, eV int32
	var eW, eX, eY, eZ, aH, lR, lS, lT, lU, H, lV, lW, lX, lY, e0, lZ int32
	var l1, e1, e2, e3, e4, e5, aI, l2, l3, l4, l5, I, l6, l7, l8, l9 int32
	var e6, ma, mb, e7, e8, e9, fa, mc, md, fb, me, mf, fc, Z, mg, mh int32
	var mi, fd, mj, mk, fe, ff, fg, fh, fi, aJ, ml, mm, mn, mo, J, mp int32
	var mq, mr, ms, fj, mt, mu, fk, fl, fm, fn, fo, aK, mv, mw, mx, my int32
	var K, mz, mA, mB, mC, fp, mD, mE, fq, fr, fs, ft, fu, aL, mF, mG int32
	var mH, mI, L, mJ, mK, mL, mM, fv, mN, mO, fw, fx, fy, fz, mP, mQ int32
	var fA, mR, mS, fB, aa, mT, mU, mV, fC, mW, mX, fD, fE, fF, fG, fH int32
	var aM, mY, mZ, m0, m1, N, m2, m3, m4, m5, fI, m6, m7, fJ, fK, fL int32
	var fM, fN, aN, m8, m9, na, nb, O, nc, nd, ne, nf, fO, ng, nh, fP int32
	var fQ, fR, fS, fT, aO, ni, nj, nk, nl, P, nm, nn, no, np, fU, nq int32
	var nr, fV, fW, fX, fY, ns, nt, fZ, nu, nv, f0, ab, nw, nx, ny, f1 int32
	var nz, nA, f2, f3, f4, f5, f6, aP, nB, nC, nD, nE, Q, nF, nG, nH int32
	var nI, f7, nJ, nK, f8, f9, ga, gb, gc, aQ, nL, nM, nN, nO, R, nP int32
	var nQ, nR, nS, gd, nT, nU, ge, gf, gg, gh, bs, gi, nV, nW, ai, ac int32
	var gj, gk, nX, nY, nZ, gl, n0, n1, gm, gn, gp, gq, gr, gs, n2, n3 int32
	var ad, n4, gt, gu, n5, n6, n7, gv, gw, gx, gy, aj, gz, gA, n8, n9 int32
	var oa, gB, gC, g, h, a0, a1, a2, f, c, d, e, gD, gE, gF, gG int32
	var gH, gI, gJ, ob, oc, od, bt, bu, gK, gL, gM, gN, i, j, oe, gO int32
	var of, og, bv, gP, a3, oh, gQ, gR, oi, oj, ok, ol, om, on, gS, bw int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = g2, ie, iq, iA, iK, iU, i4, je, jo, jy, jI, jS, j2, kc, km, kF
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = kP, kZ, li, ls, lC, lV, l6, mp, mz, mJ, m2, nc, nm, nF, nP, n4
	gT = m.G0
	k = gT - 256
	m.G0 = k
	gU = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[22])))
	if bx == 0 {
		goto ao
	}
	if bx != l0 {
		goto ap
	}
	bw = 0
i:
	m.G0 = k + 256
	return bw
ao:
	by = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < by {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = by + 1
aq:
	bz = m.G1
	*(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[22]))) = l0
	aR = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[23]))) = aR
	a4 = 0
	if aR != 0 {
		goto ar
	}
	i = a4
	j = 1
c:
	oe = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[22])))
	if gO == 0 {
		goto as
	}
	of = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[23])))
	if i^1|base.B2i32(og == 0) != 0 {
		a3 = gO
		goto at
	}
	bv = m.G1
	Fn938(m, bv+14727, j, bv+789)
	a = m.M
	gP = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[22])))
	if gP == 0 {
		goto e
	}
	a3 = gP
at:
	oh = m.G1
	*(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[22]))) = 0
	gQ = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gQ {
		goto e
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gR
	if gR != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
e:
	om = m.G1
	on = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[22])))
	if on != 0 {
		goto au
	}
	gS = -1
av:
	bw = gS
	goto i
ap:
	gV = m.G1
	gW = m.G6
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	m.Env.PyErr_SetString(m, gX, gV+118927)
	a = m.M
	bw = -1
	goto i
ar:
	bA = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bA {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bA + 1
aw:
	bB = m.G1
	bC = m.Env.PyImport_AddModuleRef(m, bB+25047)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[24]))) = bC
	if bC == 0 {
		i = a4
		j = 1
		goto c
	}
	bD = m.G1
	bE = m.Env.PyImport_AddModuleRef(m, bD+79762)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[25]))) = bE
	if bE == 0 {
		i = a4
		j = 1
		goto c
	}
	bF = 0
	a5 = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[22])))
	gZ = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[24])))
	g0 = m.Env.PyObject_SetAttrString(m, gY, a5+106005, gZ)
	a = m.M
	if !(bF <= g0) {
		i = bF
		j = 1
		goto c
	}
	g1 = m.G7
	a6 = *(*int32)(unsafe.Add(a, uint32(g1)))
	if a6&-65536 == 51314688 {
		goto ax
	}
	bG = 16
	*(*int32)(unsafe.Add(a, uint32(k+32))) = int32(uint32(a6) >> 24)
	*(*int32)(unsafe.Add(a, uint32(k+36))) = int32(uint32(a6)>>(uint(bG)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = 64424509443
	a7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = a7 + 14732
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = a7 + 61814
	bH = k + 48
	g2 = m.Env.PyOS_snprintf(m, bH, int32(200), a7+92658, k+bG)
	a = m.M
	bI = 1
	a8 = 0
	g3 = m.Env.PyErr_WarnEx(m, a8, bH, bI)
	a = m.M
	if g3 < a8 {
		i = a8
		j = bI
		goto c
	}
ax:
	bJ = 0
	g4 = m.G1
	bK = m.Env.PyTuple_New(m, bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[26]))) = bK
	if bK == 0 {
		i = bJ
		j = 1
		goto c
	}
	bL = 0
	bM = m.G1
	bN = m.Env.PyBytes_FromStringAndSize(m, bM+125401, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[27]))) = bN
	if bN == 0 {
		i = bL
		j = 1
		goto c
	}
	bO = 0
	bP = m.G1
	bQ = m.Env.PyUnicode_FromStringAndSize(m, bP+125401, bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[28]))) = bQ
	if bQ == 0 {
		i = bO
		j = 1
		goto c
	}
	a9 = 0
	l = m.Env.PyBytes_FromStringAndSize(m, a9, int32(2156))
	a = m.M
	if l == a9 {
		i = a9
		j = 1
		goto c
	}
	ak = l + 16
	bR = 0
	bS = bR
	ba = bR
ay:
	g5 = m.G1
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(g5+254624+ba))))
	ae = bS
	aS = g6 | 65280
	S = ba + 1
az:
	if aS&1 == 0 {
		goto aA
	}
	g7 = m.G1
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(g7+254624+S))))
	*(*uint8)(unsafe.Add(a, uint32(ak+ae))) = uint8(g8)
	bT = 1
	aU = ae + bT
	aV = S + bT
aB:
	if 2156 <= uint32(aU) {
		goto aC
	}
	if aS&512 == 0 {
		bS = aU
		ba = aV
		goto ay
	}
	ae = aU
	aS = int32(uint32(aS) >> 1)
	S = aV
	goto az
aC:
	if aV != 1217 {
		goto aD
	}
	bf = 0
	bg = bf
	aW = bf
	bh = bf
aE:
	hc = m.G1
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(hc+253968+aW))))
	bX = hd & 63
	bY = 0
	aX = m.Env.PyUnicode_DecodeUTF8(m, ak+bg, bX, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = aX
	if aX == bY {
		aY = aX
		goto j
	}
	if uint32(bh) < 8 {
		aY = aX
		goto j
	}
	m.Env.PyUnicode_InternInPlace(m, k+48)
	a = m.M
	he = *(*int32)(unsafe.Add(a, uint32(k)+48))
	aY = he
j:
	if aY != 0 {
		goto aF
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bZ {
		goto g
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b0
	if b0 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	i = 0
	j = 1
	goto c
aA:
	bU = S + 2
	g9 = m.G1
	bV = g9 + 254624 + S
	bW = int32(*(*int8)(unsafe.Add(a, uint32(bV))))
	bb = bW & 255
	al = int32(*(*uint8)(unsafe.Add(a, uint32(bV+1))))
	if bW <= -1 {
		goto aG
	}
	bc = bU
	aT = al
	bd = bb
k:
	be = aT + 3
	if be == 0 {
		goto aH
	}
	base.MemoryCopy(m, ak+ae, ak+(ae-(bd+aT))+-3, be)
aH:
	aU = be + ae
	aV = bc
	goto aB
aG:
	if !(base.I32_extend8_s(al) < 0) {
		bc = bU
		aT = al & 31
		bd = al<<2&384 + bb
		goto k
	}
	ha = m.G1
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(ha+254624+S+2))))
	bc = S + 3
	aT = hb
	bd = al<<7&16256 + bb
	goto k
l:
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	i = gM
	j = gN
	goto c
aD:
	ob = m.G1
	oc = m.G6
	od = *(*int32)(unsafe.Add(a, uint32(oc)))
	m.Env.PyErr_SetString(m, od, ob+90949)
	a = m.M
	bt = 1
	bu = 0
	gK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gK {
		i = bu
		j = bt
		goto c
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gL
	if gL != 0 {
		i = bu
		j = bt
		goto c
	}
	gM = bu
	gN = bt
	goto l
aI:
	bi = b1
	aZ = -128
aJ:
	b3 = m.G1
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(b3+254496+aZ+128))))
	b4 = hg & 63
	b5 = m.Env.PyBytes_FromStringAndSize(m, ak+bi, b4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b3+923540+aZ+992))) = b5
	if b5 != 0 {
		goto aK
	}
	bj = 1
	bk = 0
	b6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b6 {
		i = bk
		j = bj
		goto c
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b7
	if b7 == 0 {
		gM = bk
		gN = bj
		goto l
	}
	i = bk
	j = bj
	goto c
aF:
	hf = m.G1
	*(*int32)(unsafe.Add(a, uint32(hf+923540+aW+348))) = aY
	b1 = bg + bX
	b2 = bh + 1
	if b2 != 129 {
		bg = b1
		aW = aW + 4
		bh = b2
		goto aE
	}
	goto aI
aL:
	b9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b9 {
		goto m
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ca
	if ca != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	bl = 348
aM:
	hh = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(hh+923540+bl)))
	hj = m.Env.PyObject_Hash(m, hi)
	a = m.M
	if hj == -1 {
		goto g
	}
	cb = bl + 4
	if cb != 992 {
		bl = cb
		goto aM
	}
	hk = m.G8
	*(*int32)(unsafe.Add(a, uint32(k))) = hk
	cc = 1
	am = m.Env.PyTuple_Pack(m, cc, k)
	a = m.M
	if am == 0 {
		goto aN
	}
	cd = m.G1
	ce = Fn916(m, 0, cd+664624, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[29]))) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cf {
		ch = ce
		goto aO
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cg
	if cg != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aP:
	hl = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[29])))
	ch = hm
aO:
	if ch != 0 {
		goto n
	}
aN:
	hn = m.Env.PyErr_Occurred(m)
	a = m.M
	if hn == 0 {
		goto n
	}
	i = cc
	j = 1
	goto c
aK:
	b8 = aZ + 4
	if b8 != 0 {
		bi = bi + b4
		aZ = b8
		goto aJ
	}
	goto aL
n:
	ho = m.Env.PyErr_Occurred(m)
	a = m.M
	if ho != 0 {
		goto d
	}
	bm = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[29])))
	ci = Fn916(m, hp, bm+664712, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[30]))) = ci
	if ci != 0 {
		goto aQ
	}
	hq = m.Env.PyErr_Occurred(m)
	a = m.M
	if hq != 0 {
		goto d
	}
aQ:
	hr = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[31])))
	if hs == 0 {
		goto aR
	}
	bn = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[22])))
	hu = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[32])))
	hv = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[33])))
	hw = m.Env.PyObject_SetAttr(m, ht, hu, hv)
	a = m.M
	if hw < 0 {
		goto d
	}
aR:
	bo = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bo == 0 {
		goto d
	}
	hx = m.G1
	hy = m.Env.PyDict_GetItemString(m, bo, hx+14732)
	a = m.M
	if hy != 0 {
		goto aS
	}
	cj = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[22])))
	hA = m.Env.PyDict_SetItemString(m, bo, cj+14732, hz)
	a = m.M
	if hA < 0 {
		goto d
	}
aS:
	hB = Fn917(m)
	a = m.M
	if hB < 0 {
		goto d
	}
	hC = m.G5
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = hC
	ck = 1
	hD = m.G1
	cl = m.Env.PyTuple_FromArray(m, k+48, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[34]))) = cl
	if cl != 0 {
		goto aT
	}
	i = ck
	j = 1
	goto c
d:
	gJ = 1
	i = gJ
	j = gJ
	goto c
aT:
	hE = Fn918(m)
	a = m.M
	if hE < 0 {
		goto d
	}
	hF = Fn919(m)
	a = m.M
	if hF < 0 {
		goto d
	}
	hG = Fn920(m)
	a = m.M
	if hG < 0 {
		goto d
	}
	hH = Fn921(m)
	a = m.M
	if hH < 0 {
		goto d
	}
	hI = Fn922(m)
	a = m.M
	if hI < 0 {
		goto d
	}
	hJ = Fn923(m)
	a = m.M
	if hJ < 0 {
		goto d
	}
	hK = Fn924(m)
	a = m.M
	if hK < 0 {
		goto d
	}
	hL = Fn925(m)
	a = m.M
	if hL < 0 {
		goto d
	}
	hM = Fn926(m)
	a = m.M
	if hM < 0 {
		goto d
	}
	hN = Fn927(m)
	a = m.M
	if hN < 0 {
		goto d
	}
	hO = Fn928(m)
	a = m.M
	if hO < 0 {
		goto d
	}
	hP = Fn929(m)
	a = m.M
	if hP < 0 {
		goto d
	}
	hQ = Fn930(m)
	a = m.M
	if hQ < 0 {
		goto d
	}
	cm = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = hR
	af = 1
	hS = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[36])))
	T = Fn931(m, hS, k+48)
	a = m.M
	if T == 0 {
		i = af
		j = 5
		goto c
	}
	cn = 5
	hT = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[35])))
	ag = Fn932(m, T, co)
	a = m.M
	if ag == 0 {
		g = T
		h = cn
		goto b
	}
	cp = 0
	hU = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[23])))
	hW = m.Env.PyDict_SetItem(m, hV, co, ag)
	a = m.M
	if hW < cp {
		f = T
		c = cn
		d = ag
		e = cp
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cq {
		goto o
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cr
	if cr != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
o:
	cs = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cs {
		goto p
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ct
	if ct != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
p:
	cu = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = hX
	hY = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[38])))
	U = Fn931(m, hY, k+48)
	a = m.M
	if U != 0 {
		goto aU
	}
	i = af
	j = 6
	goto c
a:
	gD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gD {
		goto q
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gE
	if gE != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if d == 0 {
		goto h
	}
	gF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gF {
		goto h
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gG
	if gG != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	if e == 0 {
		i = af
		j = c
		goto c
	}
	gH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gH {
		i = af
		j = c
		goto c
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gI
	if gI != 0 {
		i = af
		j = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = af
	j = c
	goto c
f:
	f = a0
	c = a1
	d = a2
	e = 0
	goto a
b:
	a0 = g
	a1 = h
	a2 = 0
	goto f
aU:
	cv = 6
	hZ = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[37])))
	ah = Fn932(m, U, cw)
	a = m.M
	if ah == 0 {
		g = U
		h = cv
		goto b
	}
	cx = 0
	h0 = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[23])))
	h2 = m.Env.PyDict_SetItem(m, h1, cw, ah)
	a = m.M
	if h2 < cx {
		f = U
		c = cv
		d = ah
		e = cx
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cy {
		goto r
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cz
	if cz != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
r:
	cA = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cA {
		goto s
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cB
	if cB != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
s:
	h3 = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[39])))
	V = m.Env.PyList_New(m, int32(1))
	a = m.M
	if V == 0 {
		i = 1
		j = 8
		goto c
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	*(*int32)(unsafe.Add(a, uint32(h4))) = bp
	cC = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cC {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cC + 1
aV:
	bq = 0
	cD = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[23])))
	h6 = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[40])))
	h7 = m.Env.PyDict_SetItem(m, h5, h6, V)
	a = m.M
	if !(bq <= h7) {
		a0 = V
		a1 = 8
		a2 = bq
		goto f
	}
	cE = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cE {
		goto t
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cF
	if cF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
t:
	cG = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[39])))
	h9 = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[41])))
	b = Fn933(m, h8, h9)
	a = m.M
	if b == 0 {
		i = 1
		j = 11
		goto c
	}
	cH = 12
	an = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[42])))
	ib = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[41])))
	ic = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[23])))
	id = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[43])))
	n = Fn934(m, an+664144, ia, ib, ic, id)
	a = m.M
	if n == 0 {
		a0 = b
		a1 = cH
		a2 = bq
		goto f
	}
	ie = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, n)
	a = m.M
	ig = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = br
	cI = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < cI {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = cI + 1
aW:
	ih = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ii = m.G9
	ij = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[44])))
	if ih != ii {
		goto aX
	}
	ik = m.Env.PyDict_SetItem(m, b, cJ, n)
	a = m.M
	cK = ik
aY:
	cL = 0
	if cL <= cK {
		goto aZ
	}
	f = b
	c = cH
	d = n
	e = cL
	goto a
aX:
	il = m.Env.PyObject_SetItem(m, b, cJ, n)
	a = m.M
	cK = il
	goto aY
aZ:
	cM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cM {
		goto u
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cN
	if cN != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	cO = 24
	ao = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[45])))
	in = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[41])))
	io = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[23])))
	ip = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[46])))
	o = Fn934(m, ao+664160, im, in, io, ip)
	a = m.M
	if o == 0 {
		g = b
		h = cO
		goto b
	}
	iq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, o)
	a = m.M
	ir = *(*int32)(unsafe.Add(a, uint32(b)+4))
	is = m.G9
	it = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[47])))
	if ir != is {
		goto a0
	}
	iu = m.Env.PyDict_SetItem(m, b, cP, o)
	a = m.M
	cQ = iu
a1:
	cR = 0
	if cQ < cR {
		f = b
		c = cO
		d = o
		e = cR
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cS {
		goto v
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cT
	if cT != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	cU = 32
	ap = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[48])))
	ix = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[41])))
	iy = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[23])))
	iz = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[49])))
	p = Fn934(m, ap+664176, iw, ix, iy, iz)
	a = m.M
	if p == 0 {
		g = b
		h = cU
		goto b
	}
	iA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, p)
	a = m.M
	iB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iC = m.G9
	iD = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[50])))
	if iB != iC {
		goto a2
	}
	iE = m.Env.PyDict_SetItem(m, b, cV, p)
	a = m.M
	cW = iE
a3:
	cX = 0
	if cW < cX {
		f = b
		c = cU
		d = p
		e = cX
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cY {
		goto w
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cZ
	if cZ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	c0 = 35
	aq = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[51])))
	iH = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[41])))
	iI = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[23])))
	iJ = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[52])))
	q = Fn934(m, aq+664192, iG, iH, iI, iJ)
	a = m.M
	if q == 0 {
		g = b
		h = c0
		goto b
	}
	iK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, q)
	a = m.M
	iL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iM = m.G9
	iN = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[53])))
	if iL != iM {
		goto a4
	}
	iO = m.Env.PyDict_SetItem(m, b, c1, q)
	a = m.M
	c2 = iO
a5:
	c3 = 0
	if c2 < c3 {
		f = b
		c = c0
		d = q
		e = c3
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c4 {
		goto x
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c5
	if c5 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	c6 = 42
	ar = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[54])))
	iR = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[41])))
	iS = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[23])))
	iT = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[55])))
	r = Fn934(m, ar+664208, iQ, iR, iS, iT)
	a = m.M
	if r == 0 {
		g = b
		h = c6
		goto b
	}
	iU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, r)
	a = m.M
	iV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iW = m.G9
	iX = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[56])))
	if iV != iW {
		goto a6
	}
	iY = m.Env.PyDict_SetItem(m, b, c7, r)
	a = m.M
	c8 = iY
a7:
	c9 = 0
	if c8 < c9 {
		f = b
		c = c6
		d = r
		e = c9
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < da {
		goto y
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = db
	if db != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	dc = 45
	as = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[57])))
	i1 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[41])))
	i2 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[23])))
	i3 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[58])))
	s = Fn934(m, as+664224, i0, i1, i2, i3)
	a = m.M
	if s == 0 {
		g = b
		h = dc
		goto b
	}
	i4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, s)
	a = m.M
	i5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i6 = m.G9
	i7 = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[59])))
	if i5 != i6 {
		goto a8
	}
	i8 = m.Env.PyDict_SetItem(m, b, dd, s)
	a = m.M
	de = i8
a9:
	df = 0
	if de < df {
		f = b
		c = dc
		d = s
		e = df
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dg {
		goto z
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dh
	if dh != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
z:
	di = 48
	at = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[60])))
	jb = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[41])))
	jc = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[23])))
	jd = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[61])))
	t = Fn934(m, at+664240, ja, jb, jc, jd)
	a = m.M
	if t == 0 {
		g = b
		h = di
		goto b
	}
	je = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, t)
	a = m.M
	jf = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jg = m.G9
	jh = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[62])))
	if jf != jg {
		goto ba
	}
	ji = m.Env.PyDict_SetItem(m, b, dj, t)
	a = m.M
	dk = ji
bb:
	dl = 0
	if dk < dl {
		f = b
		c = di
		d = t
		e = dl
		goto a
	}
	dm = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dm {
		goto A
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dn
	if dn != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
A:
	do = 51
	au = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[63])))
	jl = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[41])))
	jm = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[23])))
	jn = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[64])))
	u = Fn934(m, au+664256, jk, jl, jm, jn)
	a = m.M
	if u == 0 {
		g = b
		h = do
		goto b
	}
	jo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, u)
	a = m.M
	jp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jq = m.G9
	jr = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[65])))
	if jp != jq {
		goto bc
	}
	js = m.Env.PyDict_SetItem(m, b, dp, u)
	a = m.M
	dq = js
bd:
	dr = 0
	if dq < dr {
		f = b
		c = do
		d = u
		e = dr
		goto a
	}
	ds = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ds {
		goto B
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dt
	if dt != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
B:
	du = 54
	av = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[66])))
	jv = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[41])))
	jw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[23])))
	jx = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[67])))
	v = Fn934(m, av+664272, ju, jv, jw, jx)
	a = m.M
	if v == 0 {
		g = b
		h = du
		goto b
	}
	jy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, v)
	a = m.M
	jz = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jA = m.G9
	jB = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[68])))
	if jz != jA {
		goto be
	}
	jC = m.Env.PyDict_SetItem(m, b, dv, v)
	a = m.M
	dw = jC
bf:
	dx = 0
	if dw < dx {
		f = b
		c = du
		d = v
		e = dx
		goto a
	}
	dy = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dy {
		goto C
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dz
	if dz != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
C:
	dA = 64
	aw = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[69])))
	jF = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[41])))
	jG = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[23])))
	jH = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[70])))
	w = Fn934(m, aw+664288, jE, jF, jG, jH)
	a = m.M
	if w == 0 {
		g = b
		h = dA
		goto b
	}
	jI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, w)
	a = m.M
	jJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jK = m.G9
	jL = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[71])))
	if jJ != jK {
		goto bg
	}
	jM = m.Env.PyDict_SetItem(m, b, dB, w)
	a = m.M
	dC = jM
bh:
	dD = 0
	if dC < dD {
		f = b
		c = dA
		d = w
		e = dD
		goto a
	}
	dE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dE {
		goto D
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dF
	if dF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
D:
	dG = 67
	ax = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[72])))
	jP = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[41])))
	jQ = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[23])))
	jR = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[73])))
	x = Fn934(m, ax+664304, jO, jP, jQ, jR)
	a = m.M
	if x == 0 {
		g = b
		h = dG
		goto b
	}
	jS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, x)
	a = m.M
	jT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jU = m.G9
	jV = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[74])))
	if jT != jU {
		goto bi
	}
	jW = m.Env.PyDict_SetItem(m, b, dH, x)
	a = m.M
	dI = jW
bj:
	dJ = 0
	if dI < dJ {
		f = b
		c = dG
		d = x
		e = dJ
		goto a
	}
	dK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dK {
		goto E
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dL
	if dL != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
E:
	dM = 70
	ay = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[75])))
	jZ = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[41])))
	j0 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[23])))
	j1 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[76])))
	y = Fn934(m, ay+664320, jY, jZ, j0, j1)
	a = m.M
	if y == 0 {
		g = b
		h = dM
		goto b
	}
	j2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, y)
	a = m.M
	j3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j4 = m.G9
	j5 = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[77])))
	if j3 != j4 {
		goto bk
	}
	j6 = m.Env.PyDict_SetItem(m, b, dN, y)
	a = m.M
	dO = j6
bl:
	dP = 0
	if dO < dP {
		f = b
		c = dM
		d = y
		e = dP
		goto a
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dQ {
		goto F
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dR
	if dR != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
F:
	dS = 74
	az = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[78])))
	j9 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[41])))
	ka = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[23])))
	kb = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[79])))
	z = Fn934(m, az+664336, j8, j9, ka, kb)
	a = m.M
	if z == 0 {
		g = b
		h = dS
		goto b
	}
	kc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, z)
	a = m.M
	kd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ke = m.G9
	kf = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[80])))
	if kd != ke {
		goto bm
	}
	kg = m.Env.PyDict_SetItem(m, b, dT, z)
	a = m.M
	dU = kg
bn:
	dV = 0
	if dU < dV {
		f = b
		c = dS
		d = z
		e = dV
		goto a
	}
	dW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dW {
		goto G
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dX
	if dX != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
G:
	dY = 78
	aA = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[81])))
	kj = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[41])))
	kk = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[23])))
	kl = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[82])))
	A = Fn934(m, aA+664352, ki, kj, kk, kl)
	a = m.M
	if A == 0 {
		g = b
		h = dY
		goto b
	}
	km = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, A)
	a = m.M
	kn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ko = m.G9
	kp = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[83])))
	if kn != ko {
		goto bo
	}
	kq = m.Env.PyDict_SetItem(m, b, dZ, A)
	a = m.M
	d0 = kq
bp:
	d1 = 0
	if d0 < d1 {
		f = b
		c = dY
		d = A
		e = d1
		goto a
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < d2 {
		goto H
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = d3
	if d3 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
H:
	ks = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[83])))
	d4 = m.Env.PyObject_GetItem(m, b, kt)
	a = m.M
	if d4 != 0 {
		W = d4
		goto I
	}
	ku = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	kv = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[83])))
	d5 = Fn935(m, kv)
	a = m.M
	if d5 != 0 {
		W = d5
		goto I
	}
	g = b
	h = 82
	goto b
a0:
	iv = m.Env.PyObject_SetItem(m, b, cP, o)
	a = m.M
	cQ = iv
	goto a1
a2:
	iF = m.Env.PyObject_SetItem(m, b, cV, p)
	a = m.M
	cW = iF
	goto a3
a4:
	iP = m.Env.PyObject_SetItem(m, b, c1, q)
	a = m.M
	c2 = iP
	goto a5
a6:
	iZ = m.Env.PyObject_SetItem(m, b, c7, r)
	a = m.M
	c8 = iZ
	goto a7
a8:
	i9 = m.Env.PyObject_SetItem(m, b, dd, s)
	a = m.M
	de = i9
	goto a9
ba:
	jj = m.Env.PyObject_SetItem(m, b, dj, t)
	a = m.M
	dk = jj
	goto bb
bc:
	jt = m.Env.PyObject_SetItem(m, b, dp, u)
	a = m.M
	dq = jt
	goto bd
be:
	jD = m.Env.PyObject_SetItem(m, b, dv, v)
	a = m.M
	dw = jD
	goto bf
bg:
	jN = m.Env.PyObject_SetItem(m, b, dB, w)
	a = m.M
	dC = jN
	goto bh
bi:
	jX = m.Env.PyObject_SetItem(m, b, dH, x)
	a = m.M
	dI = jX
	goto bj
bk:
	j7 = m.Env.PyObject_SetItem(m, b, dN, y)
	a = m.M
	dO = j7
	goto bl
bm:
	kh = m.Env.PyObject_SetItem(m, b, dT, z)
	a = m.M
	dU = kh
	goto bn
bo:
	kr = m.Env.PyObject_SetItem(m, b, dZ, A)
	a = m.M
	d0 = kr
	goto bp
I:
	kw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kx = m.G9
	ky = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[84])))
	if kw != kx {
		goto bq
	}
	kz = m.Env.PyDict_SetItem(m, b, d6, W)
	a = m.M
	d7 = kz
br:
	d8 = 0
	if d8 <= d7 {
		goto bs
	}
	f = b
	c = 82
	d = W
	e = d8
	goto a
bq:
	kA = m.Env.PyObject_SetItem(m, b, d6, W)
	a = m.M
	d7 = kA
	goto br
bs:
	d9 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < d9 {
		goto J
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ea
	if ea != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
J:
	eb = 84
	aB = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[85])))
	kC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[41])))
	kD = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[23])))
	kE = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[86])))
	B = Fn934(m, aB+664368, kB, kC, kD, kE)
	a = m.M
	if B == 0 {
		g = b
		h = eb
		goto b
	}
	kF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	kG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kH = m.G9
	kI = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[87])))
	if kG != kH {
		goto bt
	}
	kJ = m.Env.PyDict_SetItem(m, b, ec, B)
	a = m.M
	ed = kJ
bu:
	ee = 0
	if ed < ee {
		f = b
		c = eb
		d = B
		e = ee
		goto a
	}
	ef = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ef {
		goto K
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eg
	if eg != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
K:
	eh = 86
	aC = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[88])))
	kM = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[41])))
	kN = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[23])))
	kO = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[89])))
	C = Fn934(m, aC+664384, kL, kM, kN, kO)
	a = m.M
	if C == 0 {
		g = b
		h = eh
		goto b
	}
	kP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, C)
	a = m.M
	kQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kR = m.G9
	kS = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[90])))
	if kQ != kR {
		goto bv
	}
	kT = m.Env.PyDict_SetItem(m, b, ei, C)
	a = m.M
	ej = kT
bw:
	ek = 0
	if ej < ek {
		f = b
		c = eh
		d = C
		e = ek
		goto a
	}
	el = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < el {
		goto L
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = em
	if em != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
L:
	en = 93
	aD = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[91])))
	kW = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[41])))
	kX = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[23])))
	kY = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[92])))
	D = Fn934(m, aD+664400, kV, kW, kX, kY)
	a = m.M
	if D == 0 {
		g = b
		h = en
		goto b
	}
	kZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	k0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k1 = m.G9
	k2 = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[93])))
	if k0 != k1 {
		goto bx
	}
	k3 = m.Env.PyDict_SetItem(m, b, eo, D)
	a = m.M
	ep = k3
by:
	eq = 0
	if ep < eq {
		f = b
		c = en
		d = D
		e = eq
		goto a
	}
	er = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < er {
		goto M
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = es
	if es != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
M:
	k5 = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[93])))
	et = m.Env.PyObject_GetItem(m, b, k6)
	a = m.M
	if et != 0 {
		X = et
		goto N
	}
	k7 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[93])))
	eu = Fn935(m, k8)
	a = m.M
	if eu != 0 {
		X = eu
		goto N
	}
	g = b
	h = 95
	goto b
bt:
	kK = m.Env.PyObject_SetItem(m, b, ec, B)
	a = m.M
	ed = kK
	goto bu
bv:
	kU = m.Env.PyObject_SetItem(m, b, ei, C)
	a = m.M
	ej = kU
	goto bw
bx:
	k4 = m.Env.PyObject_SetItem(m, b, eo, D)
	a = m.M
	ep = k4
	goto by
N:
	k9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	la = m.G9
	lb = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[94])))
	if k9 != la {
		goto bz
	}
	lc = m.Env.PyDict_SetItem(m, b, ev, X)
	a = m.M
	ew = lc
bA:
	ex = 0
	if ex <= ew {
		goto bB
	}
	f = b
	c = 95
	d = X
	e = ex
	goto a
bz:
	ld = m.Env.PyObject_SetItem(m, b, ev, X)
	a = m.M
	ew = ld
	goto bA
bB:
	ey = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ey {
		goto O
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ez
	if ez != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
O:
	eA = 97
	aE = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[95])))
	lf = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[41])))
	lg = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[23])))
	lh = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[96])))
	E = Fn934(m, aE+664416, le, lf, lg, lh)
	a = m.M
	if E == 0 {
		g = b
		h = eA
		goto b
	}
	li = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, E)
	a = m.M
	lj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lk = m.G9
	ll = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[97])))
	if lj != lk {
		goto bC
	}
	lm = m.Env.PyDict_SetItem(m, b, eB, E)
	a = m.M
	eC = lm
bD:
	eD = 0
	if eC < eD {
		f = b
		c = eA
		d = E
		e = eD
		goto a
	}
	eE = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eE {
		goto P
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eF
	if eF != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
P:
	eG = 99
	aF = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[98])))
	lp = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[41])))
	lq = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[23])))
	lr = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[99])))
	F = Fn934(m, aF+664432, lo, lp, lq, lr)
	a = m.M
	if F == 0 {
		g = b
		h = eG
		goto b
	}
	ls = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, F)
	a = m.M
	lt = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lu = m.G9
	lv = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[100])))
	if lt != lu {
		goto bE
	}
	lw = m.Env.PyDict_SetItem(m, b, eH, F)
	a = m.M
	eI = lw
bF:
	eJ = 0
	if eI < eJ {
		f = b
		c = eG
		d = F
		e = eJ
		goto a
	}
	eK = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eK {
		goto Q
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eL
	if eL != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
Q:
	eM = 103
	aG = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[101])))
	lz = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[41])))
	lA = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[23])))
	lB = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[102])))
	G = Fn934(m, aG+664448, ly, lz, lA, lB)
	a = m.M
	if G == 0 {
		g = b
		h = eM
		goto b
	}
	lC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, G)
	a = m.M
	lD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lE = m.G9
	lF = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[103])))
	if lD != lE {
		goto bG
	}
	lG = m.Env.PyDict_SetItem(m, b, eN, G)
	a = m.M
	eO = lG
bH:
	eP = 0
	if eO < eP {
		f = b
		c = eM
		d = G
		e = eP
		goto a
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eQ {
		goto R
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eR
	if eR != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
R:
	lI = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[103])))
	eS = m.Env.PyObject_GetItem(m, b, lJ)
	a = m.M
	if eS != 0 {
		Y = eS
		goto S
	}
	lK = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	lL = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[103])))
	eT = Fn935(m, lL)
	a = m.M
	if eT != 0 {
		Y = eT
		goto S
	}
	g = b
	h = 105
	goto b
bC:
	ln = m.Env.PyObject_SetItem(m, b, eB, E)
	a = m.M
	eC = ln
	goto bD
bE:
	lx = m.Env.PyObject_SetItem(m, b, eH, F)
	a = m.M
	eI = lx
	goto bF
bG:
	lH = m.Env.PyObject_SetItem(m, b, eN, G)
	a = m.M
	eO = lH
	goto bH
S:
	lM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lN = m.G9
	lO = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[104])))
	if lM != lN {
		goto bI
	}
	lP = m.Env.PyDict_SetItem(m, b, eU, Y)
	a = m.M
	eV = lP
bJ:
	eW = 0
	if eW <= eV {
		goto bK
	}
	f = b
	c = 105
	d = Y
	e = eW
	goto a
bI:
	lQ = m.Env.PyObject_SetItem(m, b, eU, Y)
	a = m.M
	eV = lQ
	goto bJ
bK:
	eX = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eX {
		goto T
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eY
	if eY != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
T:
	eZ = 107
	aH = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[105])))
	lS = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[41])))
	lT = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[23])))
	lU = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[106])))
	H = Fn934(m, aH+664464, lR, lS, lT, lU)
	a = m.M
	if H == 0 {
		g = b
		h = eZ
		goto b
	}
	lV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, H)
	a = m.M
	lW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lX = m.G9
	lY = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[107])))
	if lW != lX {
		goto bL
	}
	lZ = m.Env.PyDict_SetItem(m, b, e0, H)
	a = m.M
	e1 = lZ
bM:
	e2 = 0
	if e1 < e2 {
		f = b
		c = eZ
		d = H
		e = e2
		goto a
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < e3 {
		goto U
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = e4
	if e4 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
U:
	e5 = 110
	aI = m.G1
	l2 = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[108])))
	l3 = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[41])))
	l4 = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[23])))
	l5 = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[109])))
	I = Fn934(m, aI+664480, l2, l3, l4, l5)
	a = m.M
	if I == 0 {
		g = b
		h = e5
		goto b
	}
	l6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, I)
	a = m.M
	l7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	l8 = m.G9
	l9 = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[110])))
	if l7 != l8 {
		goto bN
	}
	ma = m.Env.PyDict_SetItem(m, b, e6, I)
	a = m.M
	e7 = ma
bO:
	e8 = 0
	if e7 < e8 {
		f = b
		c = e5
		d = I
		e = e8
		goto a
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < e9 {
		goto V
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fa
	if fa != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
V:
	mc = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[110])))
	fb = m.Env.PyObject_GetItem(m, b, md)
	a = m.M
	if fb != 0 {
		Z = fb
		goto W
	}
	me = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	mf = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[110])))
	fc = Fn935(m, mf)
	a = m.M
	if fc != 0 {
		Z = fc
		goto W
	}
	g = b
	h = 112
	goto b
bL:
	l1 = m.Env.PyObject_SetItem(m, b, e0, H)
	a = m.M
	e1 = l1
	goto bM
bN:
	mb = m.Env.PyObject_SetItem(m, b, e6, I)
	a = m.M
	e7 = mb
	goto bO
W:
	mg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mh = m.G9
	mi = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[111])))
	if mg != mh {
		goto bP
	}
	mj = m.Env.PyDict_SetItem(m, b, fd, Z)
	a = m.M
	fe = mj
bQ:
	ff = 0
	if ff <= fe {
		goto bR
	}
	f = b
	c = 112
	d = Z
	e = ff
	goto a
bP:
	mk = m.Env.PyObject_SetItem(m, b, fd, Z)
	a = m.M
	fe = mk
	goto bQ
bR:
	fg = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fg {
		goto X
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fh
	if fh != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
X:
	fi = 114
	aJ = m.G1
	ml = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[112])))
	mm = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[41])))
	mn = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[23])))
	mo = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[113])))
	J = Fn934(m, aJ+664496, ml, mm, mn, mo)
	a = m.M
	if J == 0 {
		g = b
		h = fi
		goto b
	}
	mp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, J)
	a = m.M
	mq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mr = m.G9
	ms = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[114])))
	if mq != mr {
		goto bS
	}
	mt = m.Env.PyDict_SetItem(m, b, fj, J)
	a = m.M
	fk = mt
bT:
	fl = 0
	if fk < fl {
		f = b
		c = fi
		d = J
		e = fl
		goto a
	}
	fm = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fm {
		goto Y
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fn
	if fn != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Y:
	fo = 117
	aK = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[115])))
	mw = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[41])))
	mx = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[23])))
	my = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[116])))
	K = Fn934(m, aK+664512, mv, mw, mx, my)
	a = m.M
	if K == 0 {
		g = b
		h = fo
		goto b
	}
	mz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, K)
	a = m.M
	mA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mB = m.G9
	mC = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[117])))
	if mA != mB {
		goto bU
	}
	mD = m.Env.PyDict_SetItem(m, b, fp, K)
	a = m.M
	fq = mD
bV:
	fr = 0
	if fq < fr {
		f = b
		c = fo
		d = K
		e = fr
		goto a
	}
	fs = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fs {
		goto Z
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ft
	if ft != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
Z:
	fu = 122
	aL = m.G1
	mF = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[118])))
	mG = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[41])))
	mH = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[23])))
	mI = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[119])))
	L = Fn934(m, aL+664528, mF, mG, mH, mI)
	a = m.M
	if L == 0 {
		g = b
		h = fu
		goto b
	}
	mJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, L)
	a = m.M
	mK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mL = m.G9
	mM = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[120])))
	if mK != mL {
		goto bW
	}
	mN = m.Env.PyDict_SetItem(m, b, fv, L)
	a = m.M
	fw = mN
bX:
	fx = 0
	if fw < fx {
		f = b
		c = fu
		d = L
		e = fx
		goto a
	}
	fy = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fy {
		goto aa
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fz
	if fz != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aa:
	mP = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[120])))
	fA = m.Env.PyObject_GetItem(m, b, mQ)
	a = m.M
	if fA != 0 {
		aa = fA
		goto ab
	}
	mR = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	mS = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[120])))
	fB = Fn935(m, mS)
	a = m.M
	if fB != 0 {
		aa = fB
		goto ab
	}
	g = b
	h = 126
	goto b
bS:
	mu = m.Env.PyObject_SetItem(m, b, fj, J)
	a = m.M
	fk = mu
	goto bT
bU:
	mE = m.Env.PyObject_SetItem(m, b, fp, K)
	a = m.M
	fq = mE
	goto bV
bW:
	mO = m.Env.PyObject_SetItem(m, b, fv, L)
	a = m.M
	fw = mO
	goto bX
ab:
	mT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mU = m.G9
	mV = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[121])))
	if mT != mU {
		goto bY
	}
	mW = m.Env.PyDict_SetItem(m, b, fC, aa)
	a = m.M
	fD = mW
bZ:
	fE = 0
	if fE <= fD {
		goto b0
	}
	f = b
	c = 126
	d = aa
	e = fE
	goto a
bY:
	mX = m.Env.PyObject_SetItem(m, b, fC, aa)
	a = m.M
	fD = mX
	goto bZ
b0:
	fF = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fF {
		goto ac
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fG
	if fG != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ac:
	fH = 128
	aM = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[122])))
	mZ = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[41])))
	m0 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[23])))
	m1 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[123])))
	N = Fn934(m, aM+664544, mY, mZ, m0, m1)
	a = m.M
	if N == 0 {
		g = b
		h = fH
		goto b
	}
	m2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, N)
	a = m.M
	m3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m4 = m.G9
	m5 = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[124])))
	if m3 != m4 {
		goto b1
	}
	m6 = m.Env.PyDict_SetItem(m, b, fI, N)
	a = m.M
	fJ = m6
b2:
	fK = 0
	if fJ < fK {
		f = b
		c = fH
		d = N
		e = fK
		goto a
	}
	fL = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fL {
		goto ad
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fM
	if fM != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ad:
	fN = 130
	aN = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[125])))
	m9 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[41])))
	na = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[23])))
	nb = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[126])))
	O = Fn934(m, aN+664560, m8, m9, na, nb)
	a = m.M
	if O == 0 {
		g = b
		h = fN
		goto b
	}
	nc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, O)
	a = m.M
	nd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ne = m.G9
	nf = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[127])))
	if nd != ne {
		goto b3
	}
	ng = m.Env.PyDict_SetItem(m, b, fO, O)
	a = m.M
	fP = ng
b4:
	fQ = 0
	if fP < fQ {
		f = b
		c = fN
		d = O
		e = fQ
		goto a
	}
	fR = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fR {
		goto ae
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fS
	if fS != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ae:
	fT = 137
	aO = m.G1
	ni = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[128])))
	nj = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[41])))
	nk = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[23])))
	nl = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[129])))
	P = Fn934(m, aO+664576, ni, nj, nk, nl)
	a = m.M
	if P == 0 {
		g = b
		h = fT
		goto b
	}
	nm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	nn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	no = m.G9
	np = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[130])))
	if nn != no {
		goto b5
	}
	nq = m.Env.PyDict_SetItem(m, b, fU, P)
	a = m.M
	fV = nq
b6:
	fW = 0
	if fV < fW {
		f = b
		c = fT
		d = P
		e = fW
		goto a
	}
	fX = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fX {
		goto af
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fY
	if fY != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
af:
	ns = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[130])))
	fZ = m.Env.PyObject_GetItem(m, b, nt)
	a = m.M
	if fZ != 0 {
		ab = fZ
		goto ag
	}
	nu = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	nv = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[130])))
	f0 = Fn935(m, nv)
	a = m.M
	if f0 != 0 {
		ab = f0
		goto ag
	}
	g = b
	h = 139
	goto b
b1:
	m7 = m.Env.PyObject_SetItem(m, b, fI, N)
	a = m.M
	fJ = m7
	goto b2
b3:
	nh = m.Env.PyObject_SetItem(m, b, fO, O)
	a = m.M
	fP = nh
	goto b4
b5:
	nr = m.Env.PyObject_SetItem(m, b, fU, P)
	a = m.M
	fV = nr
	goto b6
ag:
	nw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nx = m.G9
	ny = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[131])))
	if nw != nx {
		goto b7
	}
	nz = m.Env.PyDict_SetItem(m, b, f1, ab)
	a = m.M
	f2 = nz
b8:
	f3 = 0
	if f3 <= f2 {
		goto b9
	}
	f = b
	c = 139
	d = ab
	e = f3
	goto a
b7:
	nA = m.Env.PyObject_SetItem(m, b, f1, ab)
	a = m.M
	f2 = nA
	goto b8
b9:
	f4 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < f4 {
		goto ah
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = f5
	if f5 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ah:
	f6 = 141
	aP = m.G1
	nB = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[132])))
	nC = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[41])))
	nD = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[23])))
	nE = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[133])))
	Q = Fn934(m, aP+664592, nB, nC, nD, nE)
	a = m.M
	if Q == 0 {
		g = b
		h = f6
		goto b
	}
	nF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Q)
	a = m.M
	nG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nH = m.G9
	nI = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[134])))
	if nG != nH {
		goto ca
	}
	nJ = m.Env.PyDict_SetItem(m, b, f7, Q)
	a = m.M
	f8 = nJ
cb:
	f9 = 0
	if f8 < f9 {
		f = b
		c = f6
		d = Q
		e = f9
		goto a
	}
	ga = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ga {
		goto ai
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gb
	if gb != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ai:
	gc = 144
	aQ = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[135])))
	nM = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[41])))
	nN = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[23])))
	nO = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[136])))
	R = Fn934(m, aQ+664608, nL, nM, nN, nO)
	a = m.M
	if R == 0 {
		g = b
		h = gc
		goto b
	}
	nP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	nQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nR = m.G9
	nS = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[137])))
	if nQ != nR {
		goto cc
	}
	nT = m.Env.PyDict_SetItem(m, b, gd, R)
	a = m.M
	ge = nT
cd:
	gf = 0
	if ge < gf {
		f = b
		c = gc
		d = R
		e = gf
		goto a
	}
	gg = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gg {
		goto aj
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gh
	if gh != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aj:
	bs = 147
	gi = 0
	nV = m.G1
	nW = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[37])))
	ai = Fn935(m, nW)
	a = m.M
	if ai != 0 {
		goto ce
	}
	f = b
	c = bs
	d = 0
	e = gi
	goto a
ca:
	nK = m.Env.PyObject_SetItem(m, b, f7, Q)
	a = m.M
	f8 = nK
	goto cb
cc:
	nU = m.Env.PyObject_SetItem(m, b, gd, R)
	a = m.M
	ge = nU
	goto cd
ce:
	ac = Fn936(m, ai)
	a = m.M
	if ac == 0 {
		f = b
		c = bs
		d = ai
		e = gi
		goto a
	}
	gj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gj {
		goto ak
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gk
	if gk != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ak:
	nX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nY = m.G9
	nZ = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[138])))
	if nX != nY {
		goto cf
	}
	n0 = m.Env.PyDict_SetItem(m, b, gl, ac)
	a = m.M
	gm = n0
cg:
	gn = 0
	if gn <= gm {
		goto ch
	}
	f = b
	c = bs
	d = gn
	e = ac
	goto a
cf:
	n1 = m.Env.PyObject_SetItem(m, b, gl, ac)
	a = m.M
	gm = n1
	goto cg
ch:
	gp = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gp {
		goto al
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gq
	if gq != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
al:
	gr = 11
	gs = m.G1
	n2 = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[39])))
	n3 = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[26])))
	ad = Fn937(m, n2, n3, b)
	a = m.M
	if ad == 0 {
		g = b
		h = gr
		goto b
	}
	n4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	gt = 0
	gu = m.G1
	n5 = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[23])))
	n6 = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[39])))
	n7 = m.Env.PyDict_SetItem(m, n5, n6, ad)
	a = m.M
	if n7 < gt {
		f = b
		c = gr
		d = gt
		e = ad
		goto a
	}
	gv = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gv {
		goto am
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gw
	if gw != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
am:
	gx = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < gx {
		goto an
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = gy
	if gy != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
an:
	aj = m.Env.PyDict_New(m)
	a = m.M
	if aj == 0 {
		goto d
	}
	gz = 0
	gA = m.G1
	n8 = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[23])))
	n9 = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[139])))
	oa = m.Env.PyDict_SetItem(m, n8, n9, aj)
	a = m.M
	if !(gz <= oa) {
		a0 = aj
		a1 = 1
		a2 = gz
		goto f
	}
	gB = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gB {
		goto e
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gC
	if gC != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	goto e
as:
	oi = m.Env.PyErr_Occurred(m)
	a = m.M
	if oi != 0 {
		goto e
	}
	oj = m.G1
	ok = m.G3
	ol = *(*int32)(unsafe.Add(a, uint32(ok)))
	m.Env.PyErr_SetString(m, ol, oj+14727)
	a = m.M
	goto e
au:
	gS = 0
	goto av
}
func Fn8580(m *base.Module, l0 int32) int32 {
	a := m.M
	var gV, d, gW, b2, gX, gY, gZ, b3, b4, aY, bi, b5, b6, b7, b8, b9 int32
	var ca, bj, g0, g1, g2, g3, bk, cb, bl, cc, g4, cd, bm, g5, ce, g6 int32
	var cf, cg, ch, ci, cj, ck, cl, bn, o, aD, cm, cn, bo, g7, g8, P int32
	var aZ, D, g9, ha, co, cp, hb, cq, cr, bp, aE, hc, hd, bq, a0, br int32
	var bs, a1, a2, bt, bu, a3, bv, he, hf, cs, ct, a4, hg, a5, cu, cv int32
	var hh, cw, cx, bw, a6, cy, hi, cz, cA, bx, by, cB, cC, cD, cE, cF int32
	var bz, E, F, hj, hk, hl, cG, hm, cH, hn, cI, ho, cJ, hp, cK, hq int32
	var cL, hr, cM, hs, cN, aF, cO, cP, cQ, cR, ht, hu, bA, hv, hw, hx int32
	var cS, cT, cU, cV, cW, cX, cY, hy, hz, cZ, hA, aG, aH, c0, c1, c2 int32
	var c3, c4, hB, c5, hC, hD, hE, hF, hG, hH, bB, hI, hJ, hK, hL, bC int32
	var hM, hN, c6, hO, hP, hQ, hR, hS, hT, hU, hV, bD, hW, hX, hY, hZ int32
	var h0, h1, a7, Q, c7, c8, h2, h3, h4, c9, da, aI, h5, h6, R, db int32
	var h7, h8, h9, dc, dd, aJ, ia, ib, S, de, ic, id, ie, df, dg, aK int32
	var ig, ih, T, dh, ii, ij, ik, di, dj, aL, il, im, U, dk, in, io int32
	var ip, dl, dm, dn, iq, bE, do, ir, G, dp, is, dq, V, it, iu, iv int32
	var dr, ds, dt, du, dv, iw, bF, dw, ix, H, dx, iy, dy, W, iz, iA int32
	var iB, dz, dA, dB, dC, dD, iC, bG, bH, iD, I, dE, iE, dF, X, iF int32
	var iG, iH, dG, dH, dI, dJ, bI, iI, iJ, bJ, iK, r, dK, dL, a8, dM int32
	var Y, iL, iM, iN, dN, dO, Z, iO, iP, iQ, dP, dQ, dR, dS, a9, iR int32
	var dT, iS, iT, p, bK, dU, dV, aa, dW, ab, iU, iV, iW, dX, dY, ac int32
	var iX, iY, iZ, dZ, d0, ad, i0, i1, i2, d1, d2, d3, d4, bL, i3, bM int32
	var i4, i5, J, d5, i6, d6, ae, i7, i8, i9, d7, d8, d9, ea, bN, ja int32
	var bO, jb, jc, K, eb, jd, ec, af, je, jf, jg, ed, ee, ef, eg, bP int32
	var jh, bQ, ji, jj, L, eh, jk, ei, ag, jl, jm, jn, ej, ek, el, em int32
	var ba, jo, jp, en, jq, jr, s, eo, ep, bb, eq, ah, js, jt, ju, er int32
	var es, ai, jv, jw, jx, et, eu, ev, ew, bc, jy, ex, jz, jA, q, bR int32
	var ey, ez, aj, eA, ak, jB, jC, jD, eB, eC, al, jE, jF, jG, eD, eE int32
	var am, jH, jI, jJ, eF, eG, eH, eI, bd, jK, jL, eJ, jM, jN, t, eK int32
	var eL, be, eM, an, jO, jP, jQ, eN, eO, ao, jR, jS, jT, eP, eQ, eR int32
	var eS, bS, jU, h, jV, jW, N, eT, jX, eU, ap, jY, jZ, j0, eV, eW int32
	var eX, eY, j1, j2, A, j3, eZ, j4, e0, j5, j6, O, e1, e2, e3, j7 int32
	var j8, j9, e4, e5, e6, e7, bT, ka, u, e8, e9, fa, aq, kb, kc, kd int32
	var fb, fc, ar, ke, kf, kg, fd, fe, ff, fg, fh, bU, kh, v, fi, fj int32
	var fk, as, ki, kj, kk, fl, fm, at, kl, km, kn, fn, fo, fp, fq, fr int32
	var bV, ko, kp, kq, kr, fs, ks, kt, aM, ku, kv, au, ft, fu, fv, fw int32
	var kw, kx, ky, fx, fy, fz, kz, kA, aN, kB, kC, av, fA, fB, fC, fD int32
	var kD, kE, kF, fE, fF, fG, kG, kH, aO, kI, kJ, aw, fH, fI, fJ, fK int32
	var kK, kL, kM, fL, fM, fN, kN, kO, aP, kP, kQ, ax, fO, fP, fQ, fR int32
	var kR, kS, kT, fS, fT, fU, kU, kV, aQ, kW, kX, ay, fV, fW, fX, fY int32
	var kY, kZ, k0, fZ, f0, l, f1, w, k1, k2, k3, k4, bW, k5, k6, k7 int32
	var k8, n, f2, k9, la, lb, f3, lc, ld, le, f4, lf, lg, lh, f5, li int32
	var lj, lk, f6, ll, lm, ln, aR, lo, lp, lq, lr, x, ls, f7, f8, f9 int32
	var ga, gb, gc, gd, ge, lt, lu, lv, gf, gg, y, gh, gi, gj, lw, lx int32
	var ly, bf, aS, lz, lA, lB, lC, B, lD, aT, gk, lE, lF, lG, gl, gm int32
	var z, gn, gp, lH, lI, lJ, aU, bX, lK, lL, lM, lN, C, lO, aV, gq int32
	var gr, lP, lQ, lR, gs, gt, lS, lT, az, gu, lU, lV, gv, gw, gx, gy int32
	var lW, lX, aW, bg, gz, gA, gB, gC, aA, gD, gE, lY, lZ, l1, gF, gG int32
	var e, f, g, gH, gI, j, i, k, gJ, gK, aB, aC, gL, gM, aX, gN int32
	var l2, l3, l4, bY, bZ, gO, gP, b, c, l5, gQ, l6, l7, b0, gR, bh int32
	var l8, gS, gT, l9, ma, mb, mc, md, me, gU, b1 int32
	var mf, mg, mh, mi int64
	_, _, _, _ = g4, ls, lD, lO
	gV = m.G0
	d = gV - 256
	m.G0 = d
	gW = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[140])))
	if b2 == 0 {
		goto aE
	}
	if b2 != l0 {
		goto aF
	}
	b1 = 0
m:
	m.G0 = d + 256
	return b1
aE:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < b3 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b3 + 1
aG:
	b4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[140]))) = l0
	aY = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[141]))) = aY
	bi = 0
	if aY != 0 {
		goto aH
	}
	b = bi
	c = 1
a:
	l5 = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[140])))
	if gQ == 0 {
		goto aI
	}
	l6 = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[141])))
	if b^1|base.B2i32(l7 == 0) != 0 {
		bh = gQ
		goto aJ
	}
	b0 = m.G1
	Fn8595(m, b0+23496, c, b0+1148)
	a = m.M
	gR = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[140])))
	if gR == 0 {
		goto e
	}
	bh = gR
aJ:
	l8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[140]))) = 0
	gS = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gS {
		goto e
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = gT
	if gT != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
e:
	md = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[140])))
	if me != 0 {
		goto aK
	}
	gU = -1
aL:
	b1 = gU
	goto m
aF:
	gX = m.G1
	gY = m.G6
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	m.Env.PyErr_SetString(m, gZ, gX+119925)
	a = m.M
	b1 = -1
	goto m
aH:
	b5 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < b5 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = b5 + 1
aM:
	b6 = m.G1
	b7 = m.Env.PyImport_AddModuleRef(m, b6+25047)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[142]))) = b7
	if b7 == 0 {
		b = bi
		c = 1
		goto a
	}
	b8 = m.G1
	b9 = m.Env.PyImport_AddModuleRef(m, b8+79762)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[143]))) = b9
	if b9 == 0 {
		b = bi
		c = 1
		goto a
	}
	ca = 0
	bj = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[140])))
	g1 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[142])))
	g2 = m.Env.PyObject_SetAttrString(m, g0, bj+106005, g1)
	a = m.M
	if !(ca <= g2) {
		b = ca
		c = 1
		goto a
	}
	g3 = m.G7
	bk = *(*int32)(unsafe.Add(a, uint32(g3)))
	if bk&-65536 == 51314688 {
		goto aN
	}
	cb = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(bk) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(bk)>>(uint(cb)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	bl = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bl + 23501
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bl + 61814
	cc = d + 48
	g4 = m.Env.PyOS_snprintf(m, cc, int32(200), bl+92658, d+cb)
	a = m.M
	cd = 1
	bm = 0
	g5 = m.Env.PyErr_WarnEx(m, bm, cc, cd)
	a = m.M
	if g5 < bm {
		b = bm
		c = cd
		goto a
	}
aN:
	ce = 0
	g6 = m.G1
	cf = m.Env.PyTuple_New(m, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[144]))) = cf
	if cf == 0 {
		b = ce
		c = 1
		goto a
	}
	cg = 0
	ch = m.G1
	ci = m.Env.PyBytes_FromStringAndSize(m, ch+125401, cg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[145]))) = ci
	if ci == 0 {
		b = cg
		c = 1
		goto a
	}
	cj = 0
	ck = m.G1
	cl = m.Env.PyUnicode_FromStringAndSize(m, ck+125401, cj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[146]))) = cl
	if cl == 0 {
		b = cj
		c = 1
		goto a
	}
	bn = 0
	o = m.Env.PyBytes_FromStringAndSize(m, bn, int32(2413))
	a = m.M
	if o == bn {
		b = bn
		c = 1
		goto a
	}
	aD = o + 16
	cm = 0
	cn = cm
	bo = cm
aO:
	g7 = m.G1
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(g7+434688+bo))))
	P = cn
	aZ = g8 | 65280
	D = bo + 1
aP:
	if aZ&1 == 0 {
		goto aQ
	}
	g9 = m.G1
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(g9+434688+D))))
	*(*uint8)(unsafe.Add(a, uint32(aD+P))) = uint8(ha)
	co = 1
	a1 = P + co
	a2 = D + co
aR:
	if 2413 <= uint32(a1) {
		goto aS
	}
	if aZ&512 == 0 {
		cn = a1
		bo = a2
		goto aO
	}
	P = a1
	aZ = int32(uint32(aZ) >> 1)
	D = a2
	goto aP
aS:
	if a2 != 1803 {
		goto aT
	}
	bt = 0
	bu = bt
	a3 = bt
	bv = bt
aU:
	he = m.G1
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(he+433936+a3))))
	cs = hf & 63
	ct = 0
	a4 = m.Env.PyUnicode_DecodeUTF8(m, aD+bu, cs, ct)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = a4
	if a4 == ct {
		a5 = a4
		goto n
	}
	if uint32(bv) < 22 {
		a5 = a4
		goto n
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	hg = *(*int32)(unsafe.Add(a, uint32(d)+48))
	a5 = hg
n:
	if a5 != 0 {
		goto aV
	}
	cu = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cu {
		goto o
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cv
	if cv != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	b = 0
	c = 1
	goto a
aQ:
	cp = D + 2
	hb = m.G1
	cq = hb + 434688 + D
	cr = int32(*(*int8)(unsafe.Add(a, uint32(cq))))
	bp = cr & 255
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(cq+1))))
	if cr <= -1 {
		goto aW
	}
	bq = cp
	a0 = aE
	br = bp
p:
	bs = a0 + 3
	if bs == 0 {
		goto aX
	}
	base.MemoryCopy(m, aD+P, aD+(P-(br+a0))+-3, bs)
aX:
	a1 = bs + P
	a2 = bq
	goto aR
aW:
	if !(base.I32_extend8_s(aE) < 0) {
		bq = cp
		a0 = aE & 31
		br = aE<<2&384 + bp
		goto p
	}
	hc = m.G1
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(hc+434688+D+2))))
	bq = D + 3
	a0 = hd
	br = aE<<7&16256 + bp
	goto p
aT:
	l2 = m.G1
	l3 = m.G6
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.Env.PyErr_SetString(m, l4, l2+90949)
	a = m.M
	bY = 1
	bZ = 0
	gO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gO {
		b = bZ
		c = bY
		goto a
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gP
	if gP != 0 {
		b = bZ
		c = bY
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	b = bZ
	c = bY
	goto a
aY:
	bw = cw
	a6 = -40
aZ:
	cy = m.G1
	hi = int32(*(*uint16)(unsafe.Add(a, uint32(cy+434640+a6+40))))
	cz = hi & 511
	cA = m.Env.PyBytes_FromStringAndSize(m, aD+bw, cz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cy+977188+a6+912))) = cA
	if cA != 0 {
		goto a0
	}
	bx = 1
	by = 0
	cB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cB {
		b = by
		c = bx
		goto a
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cC
	if cC != 0 {
		b = by
		c = bx
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	b = by
	c = bx
	goto a
aV:
	hh = m.G1
	*(*int32)(unsafe.Add(a, uint32(hh+977188+a3+168))) = a5
	cw = bu + cs
	cx = bv + 1
	if cx != 176 {
		bu = cw
		a3 = a3 + 4
		bv = cx
		goto aU
	}
	goto aY
a1:
	cE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cE {
		goto q
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cF
	if cF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	bz = 168
a2:
	E = 1
	F = 0
	hj = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(hj+977188+bz)))
	hl = m.Env.PyObject_Hash(m, hk)
	a = m.M
	if hl == -1 {
		b = F
		c = E
		goto a
	}
	cG = bz + 4
	if cG != 912 {
		bz = cG
		goto a2
	}
	hm = m.G1
	cH = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[147]))) = cH
	if cH == 0 {
		b = F
		c = E
		goto a
	}
	hn = m.G1
	cI = m.Env.PyLong_FromLong(m, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[148]))) = cI
	if cI == 0 {
		b = F
		c = E
		goto a
	}
	ho = m.G1
	cJ = m.Env.PyLong_FromLong(m, int32(11))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[149]))) = cJ
	if cJ == 0 {
		b = F
		c = E
		goto a
	}
	hp = m.G1
	cK = m.Env.PyLong_FromLong(m, int32(20))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[150]))) = cK
	if cK == 0 {
		b = F
		c = E
		goto a
	}
	hq = m.G1
	cL = m.Env.PyLong_FromLong(m, int32(50))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[151]))) = cL
	if cL == 0 {
		b = F
		c = E
		goto a
	}
	hr = m.G1
	cM = m.Env.PyLong_FromLong(m, int32(300))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[152]))) = cM
	if cM == 0 {
		b = F
		c = E
		goto a
	}
	hs = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = hs
	cN = 1
	aF = m.Env.PyTuple_Pack(m, cN, d)
	a = m.M
	if aF == 0 {
		goto a3
	}
	cO = m.G1
	cP = Fn8581(m, 0, cO+812096, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[153]))) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cQ {
		bA = cP
		goto a4
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = cR
	if cR != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
a5:
	ht = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[153])))
	bA = hu
a4:
	if bA != 0 {
		cS = bA
		goto r
	}
a3:
	hv = m.Env.PyErr_Occurred(m)
	a = m.M
	if hv == 0 {
		goto a6
	}
	b = cN
	c = 1
	goto a
a0:
	cD = a6 + 4
	if cD != 0 {
		bw = bw + cz
		a6 = cD
		goto aZ
	}
	goto a1
r:
	cT = m.G1
	cU = 0
	cV = Fn8581(m, cS, cT+812184, cU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[154]))) = cV
	if cV == cU {
		goto a7
	}
	cW = m.G1
	cX = 0
	cY = Fn8581(m, cX, cW+812204, cX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[155]))) = cY
	if cY != 0 {
		goto a8
	}
a7:
	hy = m.Env.PyErr_Occurred(m)
	a = m.M
	if hy != 0 {
		goto d
	}
a8:
	hz = m.Env.PyErr_Occurred(m)
	a = m.M
	if hz != 0 {
		goto d
	}
	cZ = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if cZ == 0 {
		goto g
	}
	hA = m.G1
	aG = m.Env.PyUnicode_FromStringAndSize(m, hA+114226, int32(9))
	a = m.M
	if aG == 0 {
		goto g
	}
	aH = m.Env.PyObject_GetItem(m, cZ, aG)
	a = m.M
	c0 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < c0 {
		goto s
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = c1
	if c1 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
s:
	if aH == 0 {
		goto g
	}
	c2 = m.Env.PyObject_IsTrue(m, aH)
	a = m.M
	c3 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < c3 {
		goto t
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = c4
	if c4 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
t:
	if c2 == -1 {
		goto g
	}
	hB = m.G1
	*(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[156]))) = c2
a9:
	hE = m.Env.PyErr_Occurred(m)
	a = m.M
	if hE != 0 {
		goto d
	}
	hF = m.Env.PyErr_Occurred(m)
	a = m.M
	if hF != 0 {
		goto d
	}
	hG = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[157])))
	if hH == 0 {
		goto ba
	}
	bB = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[140])))
	hJ = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[158])))
	hK = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[159])))
	hL = m.Env.PyObject_SetAttr(m, hI, hJ, hK)
	a = m.M
	if hL < 0 {
		goto d
	}
ba:
	bC = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bC == 0 {
		goto d
	}
	hM = m.G1
	hN = m.Env.PyDict_GetItemString(m, bC, hM+23501)
	a = m.M
	if hN != 0 {
		goto bb
	}
	c6 = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[140])))
	hP = m.Env.PyDict_SetItemString(m, bC, c6+23501, hO)
	a = m.M
	if hP < 0 {
		goto d
	}
bb:
	hQ = Fn8582(m)
	a = m.M
	if hQ < 0 {
		goto d
	}
	hR = Fn8583(m)
	a = m.M
	if hR < 0 {
		goto d
	}
	hS = Fn8584(m)
	a = m.M
	if hS < 0 {
		goto d
	}
	hT = Fn8585(m)
	a = m.M
	if hT < 0 {
		goto d
	}
	hU = Fn8586(m)
	a = m.M
	if hU < 0 {
		goto d
	}
	hV = Fn8587(m)
	a = m.M
	if hV < 0 {
		goto d
	}
	bD = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[141])))
	hX = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[160])))
	hY = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[161])))
	hZ = m.Env.PyDict_SetItem(m, hW, hX, hY)
	a = m.M
	if 0 <= hZ {
		goto bc
	}
	b = 1
	c = 3
	goto a
a6:
	hw = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[153])))
	cS = hx
	goto r
d:
	gN = 1
	b = gN
	c = gN
	goto a
g:
	c5 = 1
	hC = m.G1
	*(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[156]))) = c5
	hD = m.Env.PyErr_Occurred(m)
	a = m.M
	if hD == 0 {
		goto a9
	}
	b = c5
	c = 1
	goto a
bc:
	h0 = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[162])))
	a7 = 0
	Q = Fn8588(m, h1, a7, a7, a7, a7)
	a = m.M
	if Q == 0 {
		b = 1
		c = 9
		goto a
	}
	c7 = 0
	c8 = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[141])))
	h3 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[162])))
	h4 = m.Env.PyDict_SetItem(m, h2, h3, Q)
	a = m.M
	if c7 <= h4 {
		goto bd
	}
	e = Q
	f = 9
	g = c7
b:
	gH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gH {
		goto u
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gI
	if gI != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if g == 0 {
		aX = f
		goto h
	}
	j = f
	i = g
	k = 0
c:
	gJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gJ {
		goto v
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gK
	if gK != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	if k == 0 {
		aX = j
		goto h
	}
	aB = j
	aC = k
i:
	gL = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gL {
		aX = aB
		goto h
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = gM
	if gM != 0 {
		aX = aB
		goto h
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	aX = aB
h:
	b = 1
	c = aX
	goto a
bd:
	c9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < c9 {
		goto w
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = da
	if da != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
w:
	aI = 0
	h5 = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[163])))
	R = Fn8588(m, h6, aI, aI, aI, aI)
	a = m.M
	if R == 0 {
		b = 1
		c = 10
		goto a
	}
	db = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[141])))
	h8 = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[163])))
	h9 = m.Env.PyDict_SetItem(m, h7, h8, R)
	a = m.M
	if !(0 <= h9) {
		e = R
		f = 10
		g = aI
		goto b
	}
	dc = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dc {
		goto x
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dd
	if dd != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
x:
	aJ = 0
	ia = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[164])))
	S = Fn8588(m, ib, aJ, aJ, aJ, aJ)
	a = m.M
	if S == 0 {
		b = 1
		c = 11
		goto a
	}
	de = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[141])))
	id = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[164])))
	ie = m.Env.PyDict_SetItem(m, ic, id, S)
	a = m.M
	if !(0 <= ie) {
		e = S
		f = 11
		g = aJ
		goto b
	}
	df = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < df {
		goto y
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dg
	if dg != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
y:
	aK = 0
	ig = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[165])))
	T = Fn8588(m, ih, aK, aK, aK, aK)
	a = m.M
	if T == 0 {
		b = 1
		c = 12
		goto a
	}
	dh = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[141])))
	ij = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[165])))
	ik = m.Env.PyDict_SetItem(m, ii, ij, T)
	a = m.M
	if !(0 <= ik) {
		e = T
		f = 12
		g = aK
		goto b
	}
	di = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < di {
		goto z
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dj
	if dj != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
z:
	aL = 0
	il = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[166])))
	U = Fn8588(m, im, aL, aL, aL, aL)
	a = m.M
	if U == 0 {
		b = 1
		c = 13
		goto a
	}
	dk = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[141])))
	io = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[166])))
	ip = m.Env.PyDict_SetItem(m, in, io, U)
	a = m.M
	if !(0 <= ip) {
		e = U
		f = 13
		g = aL
		goto b
	}
	dl = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dl {
		goto A
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dm
	if dm != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
A:
	dn = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = iq
	bE = 0
	do = 1
	ir = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[168])))
	G = Fn8588(m, ir, d+48, do, bE, bE)
	a = m.M
	if G == 0 {
		b = do
		c = 14
		goto a
	}
	dp = 14
	is = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[167])))
	V = Fn8589(m, G, dq)
	a = m.M
	if V == 0 {
		e = G
		f = dp
		g = bE
		goto b
	}
	it = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[141])))
	iv = m.Env.PyDict_SetItem(m, iu, dq, V)
	a = m.M
	if !(0 <= iv) {
		e = G
		f = dp
		g = V
		goto b
	}
	dr = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dr {
		goto B
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ds
	if ds != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
B:
	dt = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dt {
		goto C
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = du
	if du != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
C:
	dv = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = iw
	bF = 0
	dw = 1
	ix = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[170])))
	H = Fn8588(m, ix, d+48, dw, bF, bF)
	a = m.M
	if H == 0 {
		b = dw
		c = 15
		goto a
	}
	dx = 15
	iy = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[169])))
	W = Fn8589(m, H, dy)
	a = m.M
	if W == 0 {
		e = H
		f = dx
		g = bF
		goto b
	}
	iz = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[141])))
	iB = m.Env.PyDict_SetItem(m, iA, dy, W)
	a = m.M
	if !(0 <= iB) {
		e = H
		f = dx
		g = W
		goto b
	}
	dz = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dz {
		goto D
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dA
	if dA != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
D:
	dB = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dB {
		goto E
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dC
	if dC != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
E:
	dD = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = iC
	bG = 0
	bH = 1
	iD = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[172])))
	I = Fn8588(m, iD, d+48, bH, bG, bG)
	a = m.M
	if I == 0 {
		b = bH
		c = 16
		goto a
	}
	dE = 16
	iE = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[171])))
	X = Fn8589(m, I, dF)
	a = m.M
	if X == 0 {
		e = I
		f = dE
		g = bG
		goto b
	}
	iF = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[141])))
	iH = m.Env.PyDict_SetItem(m, iG, dF, X)
	a = m.M
	if !(0 <= iH) {
		e = I
		f = dE
		g = X
		goto b
	}
	dG = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dG {
		goto F
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dH
	if dH != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
F:
	dI = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dI {
		goto G
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dJ
	if dJ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
G:
	bI = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = iI
	iJ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = iJ
	bJ = 0
	iK = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[175])))
	r = Fn8588(m, iK, d+48, 2, bJ, bJ)
	a = m.M
	if r == 0 {
		b = bH
		c = 17
		goto a
	}
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[174])))
	a8 = 17
	dM = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[173])))
	Y = Fn8589(m, r, dM)
	a = m.M
	if Y == 0 {
		e = r
		f = a8
		g = bJ
		goto b
	}
	iL = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[141])))
	iN = m.Env.PyDict_SetItem(m, iM, dM, Y)
	a = m.M
	if !(0 <= iN) {
		e = r
		f = a8
		g = Y
		goto b
	}
	dN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dN {
		goto H
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dO
	if dO != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
H:
	Z = Fn8589(m, r, dL)
	a = m.M
	if Z == 0 {
		e = r
		f = a8
		g = 0
		goto b
	}
	iO = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[141])))
	iQ = m.Env.PyDict_SetItem(m, iP, dL, Z)
	a = m.M
	if iQ < 0 {
		e = r
		f = a8
		g = Z
		goto b
	}
	dP = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dP {
		goto I
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dQ
	if dQ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
I:
	dR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dR {
		goto J
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dS
	if dS != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
J:
	a9 = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = iR
	mf = *(*int64)(unsafe.Add(a, uint32(a9)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = mf
	dT = 1
	iS = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[178])))
	iT = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[179])))
	p = Fn8588(m, iS, d+48, 3, iT, dT)
	a = m.M
	if p == 0 {
		b = dT
		c = 19
		goto a
	}
	bK = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[180])))
	dV = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[177])))
	aa = 19
	dW = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[176])))
	ab = Fn8589(m, p, dW)
	a = m.M
	if ab == 0 {
		e = p
		f = aa
		g = 0
		goto b
	}
	iU = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[141])))
	iW = m.Env.PyDict_SetItem(m, iV, dW, ab)
	a = m.M
	if iW < 0 {
		e = p
		f = aa
		g = ab
		goto b
	}
	dX = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dX {
		goto K
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dY
	if dY != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
K:
	ac = Fn8589(m, p, dV)
	a = m.M
	if ac == 0 {
		e = p
		f = aa
		g = 0
		goto b
	}
	iX = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[141])))
	iZ = m.Env.PyDict_SetItem(m, iY, dV, ac)
	a = m.M
	if iZ < 0 {
		e = p
		f = aa
		g = ac
		goto b
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dZ {
		goto L
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = d0
	if d0 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
L:
	ad = Fn8589(m, p, dU)
	a = m.M
	if ad == 0 {
		e = p
		f = aa
		g = 0
		goto b
	}
	i0 = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[141])))
	i2 = m.Env.PyDict_SetItem(m, i1, dU, ad)
	a = m.M
	if i2 < 0 {
		e = p
		f = aa
		g = ad
		goto b
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < d1 {
		goto M
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = d2
	if d2 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
M:
	d3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d3 {
		goto N
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = d4
	if d4 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
N:
	bL = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = i3
	bM = 1
	i4 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[182])))
	i5 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[183])))
	J = Fn8588(m, i4, d+48, bM, i5, bM)
	a = m.M
	if J == 0 {
		b = bM
		c = 20
		goto a
	}
	d5 = 20
	i6 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[181])))
	ae = Fn8589(m, J, d6)
	a = m.M
	if ae == 0 {
		e = J
		f = d5
		g = 0
		goto b
	}
	i7 = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[141])))
	i9 = m.Env.PyDict_SetItem(m, i8, d6, ae)
	a = m.M
	if i9 < 0 {
		e = J
		f = d5
		g = ae
		goto b
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < d7 {
		goto O
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = d8
	if d8 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
O:
	d9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < d9 {
		goto P
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ea
	if ea != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
P:
	bN = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ja
	bO = 1
	jb = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[185])))
	jc = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[186])))
	K = Fn8588(m, jb, d+48, bO, jc, bO)
	a = m.M
	if K == 0 {
		b = bO
		c = 21
		goto a
	}
	eb = 21
	jd = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[184])))
	af = Fn8589(m, K, ec)
	a = m.M
	if af == 0 {
		e = K
		f = eb
		g = 0
		goto b
	}
	je = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[141])))
	jg = m.Env.PyDict_SetItem(m, jf, ec, af)
	a = m.M
	if jg < 0 {
		e = K
		f = eb
		g = af
		goto b
	}
	ed = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ed {
		goto Q
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ee
	if ee != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
Q:
	ef = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ef {
		goto R
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eg
	if eg != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
R:
	bP = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = jh
	bQ = 1
	ji = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[188])))
	jj = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[189])))
	L = Fn8588(m, ji, d+48, bQ, jj, bQ)
	a = m.M
	if L == 0 {
		b = bQ
		c = 22
		goto a
	}
	eh = 22
	jk = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[187])))
	ag = Fn8589(m, L, ei)
	a = m.M
	if ag == 0 {
		e = L
		f = eh
		g = 0
		goto b
	}
	jl = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[141])))
	jn = m.Env.PyDict_SetItem(m, jm, ei, ag)
	a = m.M
	if jn < 0 {
		e = L
		f = eh
		g = ag
		goto b
	}
	ej = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ej {
		goto S
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ek
	if ek != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
S:
	el = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < el {
		goto T
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = em
	if em != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
T:
	ba = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = jo
	jp = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = jp
	en = 1
	jq = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[192])))
	jr = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[193])))
	s = Fn8588(m, jq, d+48, 2, jr, en)
	a = m.M
	if s == 0 {
		b = en
		c = 23
		goto a
	}
	eo = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[191])))
	bb = 23
	eq = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[190])))
	ah = Fn8589(m, s, eq)
	a = m.M
	if ah == 0 {
		e = s
		f = bb
		g = 0
		goto b
	}
	js = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[141])))
	ju = m.Env.PyDict_SetItem(m, jt, eq, ah)
	a = m.M
	if ju < 0 {
		e = s
		f = bb
		g = ah
		goto b
	}
	er = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < er {
		goto U
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = es
	if es != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
U:
	ai = Fn8589(m, s, ep)
	a = m.M
	if ai == 0 {
		e = s
		f = bb
		g = 0
		goto b
	}
	jv = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[141])))
	jx = m.Env.PyDict_SetItem(m, jw, ep, ai)
	a = m.M
	if jx < 0 {
		e = s
		f = bb
		g = ai
		goto b
	}
	et = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < et {
		goto V
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eu
	if eu != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
V:
	ev = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ev {
		goto W
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ew
	if ew != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
W:
	bc = m.G1
	mg = *(*int64)(unsafe.Add(a, uint32(bc)+uint32(_consts[194])))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = mg
	jy = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = jy
	ex = 1
	jz = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[196])))
	jA = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[197])))
	q = Fn8588(m, jz, d+48, 3, jA, ex)
	a = m.M
	if q == 0 {
		b = ex
		c = 24
		goto a
	}
	bR = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[195])))
	ez = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[198])))
	aj = 24
	eA = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[194])))
	ak = Fn8589(m, q, eA)
	a = m.M
	if ak == 0 {
		e = q
		f = aj
		g = 0
		goto b
	}
	jB = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[141])))
	jD = m.Env.PyDict_SetItem(m, jC, eA, ak)
	a = m.M
	if jD < 0 {
		e = q
		f = aj
		g = ak
		goto b
	}
	eB = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eB {
		goto X
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eC
	if eC != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
X:
	al = Fn8589(m, q, ez)
	a = m.M
	if al == 0 {
		e = q
		f = aj
		g = 0
		goto b
	}
	jE = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[141])))
	jG = m.Env.PyDict_SetItem(m, jF, ez, al)
	a = m.M
	if jG < 0 {
		e = q
		f = aj
		g = al
		goto b
	}
	eD = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eD {
		goto Y
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eE
	if eE != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
Y:
	am = Fn8589(m, q, ey)
	a = m.M
	if am == 0 {
		e = q
		f = aj
		g = 0
		goto b
	}
	jH = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[141])))
	jJ = m.Env.PyDict_SetItem(m, jI, ey, am)
	a = m.M
	if jJ < 0 {
		e = q
		f = aj
		g = am
		goto b
	}
	eF = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eF {
		goto Z
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eG
	if eG != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
Z:
	eH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eH {
		goto aa
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eI
	if eI != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aa:
	bd = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = jK
	jL = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = jL
	eJ = 1
	jM = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[201])))
	jN = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[202])))
	t = Fn8588(m, jM, d+48, 2, jN, eJ)
	a = m.M
	if t == 0 {
		b = eJ
		c = 25
		goto a
	}
	eK = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[200])))
	be = 25
	eM = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[199])))
	an = Fn8589(m, t, eM)
	a = m.M
	if an == 0 {
		e = t
		f = be
		g = 0
		goto b
	}
	jO = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[141])))
	jQ = m.Env.PyDict_SetItem(m, jP, eM, an)
	a = m.M
	if jQ < 0 {
		e = t
		f = be
		g = an
		goto b
	}
	eN = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < eN {
		goto ab
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = eO
	if eO != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ab:
	ao = Fn8589(m, t, eL)
	a = m.M
	if ao == 0 {
		e = t
		f = be
		g = 0
		goto b
	}
	jR = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[141])))
	jT = m.Env.PyDict_SetItem(m, jS, eL, ao)
	a = m.M
	if jT < 0 {
		e = t
		f = be
		g = ao
		goto b
	}
	eP = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eP {
		goto ac
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = eQ
	if eQ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ac:
	eR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eR {
		goto ad
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eS
	if eS != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ad:
	bS = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = jU
	h = 1
	jV = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[204])))
	jW = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[205])))
	N = Fn8588(m, jV, d+48, h, jW, h)
	a = m.M
	if N == 0 {
		b = h
		c = 26
		goto a
	}
	eT = 26
	jX = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[203])))
	ap = Fn8589(m, N, eU)
	a = m.M
	if ap == 0 {
		e = N
		f = eT
		g = 0
		goto b
	}
	jY = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[141])))
	j0 = m.Env.PyDict_SetItem(m, jZ, eU, ap)
	a = m.M
	if j0 < 0 {
		e = N
		f = eT
		g = ap
		goto b
	}
	eV = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eV {
		goto ae
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eW
	if eW != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ae:
	eX = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eX {
		goto af
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eY
	if eY != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
af:
	j1 = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[166])))
	A = Fn8590(m, j2)
	a = m.M
	if A == 0 {
		b = h
		c = 28
		goto a
	}
	j3 = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[206])))
	j4 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(j4)+72))
	if e0 == 0 {
		goto be
	}
	j5 = m.T0[e0].(func(*base.Module, int32, int32) int32)(m, A, eZ)
	a = m.M
	O = j5
bf:
	if O != 0 {
		goto bg
	}
	e = A
	f = 28
	g = 0
	goto b
be:
	j6 = m.Env.PyObject_GetAttr(m, A, eZ)
	a = m.M
	O = j6
	goto bf
bg:
	e1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < e1 {
		goto ag
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = e2
	if e2 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ag:
	e3 = 0
	j7 = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[207])))
	j9 = m.Env.PyObject_RichCompare(m, O, j8, int32(5))
	a = m.M
	e4 = Fn8591(m, j9)
	a = m.M
	if !(e3 <= e4) {
		j = 28
		i = O
		k = e3
		goto c
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < e5 {
		goto ah
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = e6
	if e6 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ah:
	if e4 == 0 {
		goto bh
	}
	e7 = m.G1
	mh = *(*int64)(unsafe.Add(a, uint32(e7)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = mh
	bT = 0
	ka = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[175])))
	u = Fn8588(m, ka, d+48, 2, bT, bT)
	a = m.M
	if u != 0 {
		goto bi
	}
	b = h
	c = 29
	goto a
f:
	bV = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[141])))
	kp = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[209])))
	kq = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[152])))
	kr = m.Env.PyDict_SetItem(m, ko, kp, kq)
	a = m.M
	if 0 <= kr {
		goto bj
	}
	b = h
	c = 33
	goto a
ai:
	m.Env.X_Py_Dealloc(m, fr)
	a = m.M
	goto f
bh:
	fh = m.G1
	mi = *(*int64)(unsafe.Add(a, uint32(fh)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = mi
	bU = 0
	kh = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[210])))
	v = Fn8588(m, kh, d+48, 2, bU, bU)
	a = m.M
	if v != 0 {
		goto bk
	}
	b = h
	c = 31
	goto a
bi:
	e8 = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[211])))
	fa = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[208])))
	aq = Fn8589(m, u, fa)
	a = m.M
	if aq == 0 {
		j = 29
		i = u
		k = bT
		goto c
	}
	kb = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[141])))
	kd = m.Env.PyDict_SetItem(m, kc, fa, aq)
	a = m.M
	if !(0 <= kd) {
		e = aq
		f = 29
		g = u
		goto b
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fb {
		goto aj
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fc
	if fc != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aj:
	ar = Fn8589(m, u, e9)
	a = m.M
	if ar == 0 {
		j = 29
		i = u
		k = 0
		goto c
	}
	ke = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[141])))
	kg = m.Env.PyDict_SetItem(m, kf, e9, ar)
	a = m.M
	if !(0 <= kg) {
		e = ar
		f = 29
		g = u
		goto b
	}
	fd = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fd {
		goto ak
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fe
	if fe != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ak:
	ff = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ff {
		goto f
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fg
	if fg == 0 {
		fr = u
		goto ai
	}
	goto f
bk:
	fi = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[211])))
	fk = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[208])))
	as = Fn8589(m, v, fk)
	a = m.M
	if as == 0 {
		j = 31
		i = v
		k = bU
		goto c
	}
	ki = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[141])))
	kk = m.Env.PyDict_SetItem(m, kj, fk, as)
	a = m.M
	if !(0 <= kk) {
		e = as
		f = 31
		g = v
		goto b
	}
	fl = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fl {
		goto al
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fm
	if fm != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
al:
	at = Fn8589(m, v, fj)
	a = m.M
	if at == 0 {
		j = 31
		i = v
		k = 0
		goto c
	}
	kl = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[141])))
	kn = m.Env.PyDict_SetItem(m, km, fj, at)
	a = m.M
	if !(0 <= kn) {
		e = at
		f = 31
		g = v
		goto b
	}
	fn = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fn {
		goto am
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fo
	if fo != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
am:
	fp = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fp {
		goto f
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fq
	if fq != 0 {
		goto f
	}
	fr = v
	goto ai
bj:
	fs = 35
	ks = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[173])))
	aM = Fn8590(m, kt)
	a = m.M
	if aM == 0 {
		b = h
		c = fs
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	ku = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = kv
	au = Fn8592(m, aM, d+52, -2147483647)
	a = m.M
	ft = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ft {
		goto an
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fu
	if fu != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
an:
	if au == 0 {
		b = h
		c = fs
		goto a
	}
	fv = 0
	fw = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[141])))
	kx = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[212])))
	ky = m.Env.PyDict_SetItem(m, kw, kx, au)
	a = m.M
	if !(fv <= ky) {
		j = 35
		i = au
		k = fv
		goto c
	}
	fx = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fx {
		goto ao
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fy
	if fy != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ao:
	fz = 36
	kz = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[208])))
	aN = Fn8590(m, kA)
	a = m.M
	if aN == 0 {
		b = h
		c = fz
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	kB = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = kC
	av = Fn8592(m, aN, d+52, -2147483647)
	a = m.M
	fA = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fA {
		goto ap
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fB
	if fB != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
ap:
	if av == 0 {
		b = h
		c = fz
		goto a
	}
	fC = 0
	fD = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[141])))
	kE = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[213])))
	kF = m.Env.PyDict_SetItem(m, kD, kE, av)
	a = m.M
	if !(fC <= kF) {
		j = 36
		i = av
		k = fC
		goto c
	}
	fE = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fE {
		goto aq
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fF
	if fF != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aq:
	fG = 38
	kG = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[199])))
	aO = Fn8590(m, kH)
	a = m.M
	if aO == 0 {
		b = h
		c = fG
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	kI = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = kJ
	aw = Fn8592(m, aO, d+52, -2147483647)
	a = m.M
	fH = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fH {
		goto ar
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fI
	if fI != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ar:
	if aw == 0 {
		b = h
		c = fG
		goto a
	}
	fJ = 0
	fK = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[141])))
	kL = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[214])))
	kM = m.Env.PyDict_SetItem(m, kK, kL, aw)
	a = m.M
	if !(fJ <= kM) {
		j = 38
		i = aw
		k = fJ
		goto c
	}
	fL = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fL {
		goto as
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fM
	if fM != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
as:
	fN = 39
	kN = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[199])))
	aP = Fn8590(m, kO)
	a = m.M
	if aP == 0 {
		b = h
		c = fN
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	kP = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = kQ
	ax = Fn8592(m, aP, d+52, -2147483647)
	a = m.M
	fO = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fO {
		goto at
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fP
	if fP != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
at:
	if ax == 0 {
		b = h
		c = fN
		goto a
	}
	fQ = 0
	fR = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[141])))
	kS = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[215])))
	kT = m.Env.PyDict_SetItem(m, kR, kS, ax)
	a = m.M
	if !(fQ <= kT) {
		j = 39
		i = ax
		k = fQ
		goto c
	}
	fS = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fS {
		goto au
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fT
	if fT != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
au:
	fU = 42
	kU = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[199])))
	aQ = Fn8590(m, kV)
	a = m.M
	if aQ == 0 {
		b = h
		c = fU
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	kW = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = kX
	ay = Fn8592(m, aQ, d+52, -2147483647)
	a = m.M
	fV = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fV {
		goto av
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fW
	if fW != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
av:
	if ay == 0 {
		b = h
		c = fU
		goto a
	}
	fX = 0
	fY = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[141])))
	kZ = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[216])))
	k0 = m.Env.PyDict_SetItem(m, kY, kZ, ay)
	a = m.M
	if !(fX <= k0) {
		j = 42
		i = ay
		k = fX
		goto c
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fZ {
		goto aw
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = f0
	if f0 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aw:
	l = m.Env.PyDict_New(m)
	a = m.M
	if l == 0 {
		b = h
		c = 45
		goto a
	}
	f1 = 0
	w = 45
	k1 = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[217])))
	k3 = m.G30
	k4 = m.Env.PyDict_SetItem(m, l, k2, k3)
	a = m.M
	if k4 < f1 {
		j = w
		i = l
		k = f1
		goto c
	}
	bW = 0
	k5 = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[218])))
	k7 = m.G5
	k8 = m.Env.PyDict_SetItem(m, l, k6, k7)
	a = m.M
	if k8 < bW {
		j = w
		i = l
		k = bW
		goto c
	}
	n = m.Env.PyDict_New(m)
	a = m.M
	if n == 0 {
		j = w
		i = l
		k = bW
		goto c
	}
	f2 = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[219])))
	la = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[220])))
	lb = m.Env.PyDict_SetItem(m, n, k9, la)
	a = m.M
	if !(0 <= lb) {
		j = w
		i = l
		k = n
		goto c
	}
	f3 = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[217])))
	ld = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[221])))
	le = m.Env.PyDict_SetItem(m, n, lc, ld)
	a = m.M
	if !(0 <= le) {
		j = w
		i = l
		k = n
		goto c
	}
	f4 = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[218])))
	lg = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[222])))
	lh = m.Env.PyDict_SetItem(m, n, lf, lg)
	a = m.M
	if !(0 <= lh) {
		j = w
		i = l
		k = n
		goto c
	}
	f5 = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[223])))
	lj = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[224])))
	lk = m.Env.PyDict_SetItem(m, n, li, lj)
	a = m.M
	if !(0 <= lk) {
		j = w
		i = l
		k = n
		goto c
	}
	f6 = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[225])))
	lm = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[212])))
	ln = m.Env.PyDict_SetItem(m, n, ll, lm)
	a = m.M
	if !(0 <= ln) {
		j = w
		i = l
		k = n
		goto c
	}
	aR = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[226])))
	lp = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[227])))
	lq = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[141])))
	lr = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[228])))
	x = Fn8593(m, aR+812048, 8, lo, 0, lp, lq, lr)
	a = m.M
	if x == 0 {
		j = w
		i = l
		k = n
		goto c
	}
	ls = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+68)) = l
	f7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < f7 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = f7 + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(x)+76)) = n
	f8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < f8 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = f8 + 1
bm:
	f9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < f9 {
		goto ax
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ga
	if ga != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ax:
	gb = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gb {
		goto ay
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gc
	if gc != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ay:
	gd = 0
	ge = m.G1
	lt = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[141])))
	lu = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[226])))
	lv = m.Env.PyDict_SetItem(m, lt, lu, x)
	a = m.M
	if !(gd <= lv) {
		e = x
		f = 45
		g = gd
		goto b
	}
	gf = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gf {
		goto az
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gg
	if gg != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
az:
	y = m.Env.PyDict_New(m)
	a = m.M
	if y == 0 {
		b = h
		c = 191
		goto a
	}
	gh = 0
	gi = 191
	gj = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[225])))
	lx = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[187])))
	ly = m.Env.PyDict_SetItem(m, y, lw, lx)
	a = m.M
	if ly < gh {
		e = y
		f = gi
		g = gh
		goto b
	}
	bf = 0
	aS = m.G1
	lz = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[229])))
	lA = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[227])))
	lB = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[141])))
	lC = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[230])))
	B = Fn8593(m, aS+812064, bf, lz, bf, lA, lB, lC)
	a = m.M
	if B == bf {
		e = y
		f = gi
		g = bf
		goto b
	}
	lD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+76)) = y
	aT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aT {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aT + 1
	if aT == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aT
	if aT != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	gk = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[141])))
	lF = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[229])))
	lG = m.Env.PyDict_SetItem(m, lE, lF, B)
	a = m.M
	if !(0 <= lG) {
		aB = 191
		aC = B
		goto i
	}
	gl = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gl {
		goto aA
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gm
	if gm != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aA:
	z = m.Env.PyDict_New(m)
	a = m.M
	if z == 0 {
		b = h
		c = 207
		goto a
	}
	gn = 207
	gp = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[225])))
	lI = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[231])))
	lJ = m.Env.PyDict_SetItem(m, z, lH, lI)
	a = m.M
	if lJ < 0 {
		aB = gn
		aC = z
		goto i
	}
	aU = m.G1
	bX = 0
	lK = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[232])))
	lL = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[227])))
	lM = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[141])))
	lN = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[233])))
	C = Fn8593(m, aU+812080, bX, lK, bX, lL, lM, lN)
	a = m.M
	if C == bX {
		aB = gn
		aC = z
		goto i
	}
	lO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+76)) = z
	aV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aV {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aV + 1
	if aV == 1073741823 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aV
	if aV != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	gq = 0
	gr = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[141])))
	lQ = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[232])))
	lR = m.Env.PyDict_SetItem(m, lP, lQ, C)
	a = m.M
	if !(gq <= lR) {
		e = C
		f = 207
		g = gq
		goto b
	}
	gs = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gs {
		goto aB
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gt
	if gt != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aB:
	lS = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[158])))
	az = Fn8590(m, lT)
	a = m.M
	if az == 0 {
		b = h
		c = 268
		goto a
	}
	gu = 0
	lU = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[159])))
	gv = Fn8594(m, az, lV)
	a = m.M
	if !(gu <= gv) {
		e = az
		f = 268
		g = gu
		goto b
	}
	gw = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gw {
		goto aC
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = gx
	if gx != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aC:
	if gv == 0 {
		goto l
	}
	gy = 269
	lW = m.G1
	lX = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[232])))
	aW = Fn8590(m, lX)
	a = m.M
	if aW == 0 {
		b = h
		c = gy
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 0
	bg = Fn8592(m, aW, d+52, -2147483648)
	a = m.M
	gz = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gz {
		goto aD
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = gA
	if gA != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aD:
	if bg == 0 {
		b = h
		c = gy
		goto a
	}
	gB = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gB {
		goto l
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = gC
	if gC != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
l:
	aA = m.Env.PyDict_New(m)
	a = m.M
	if aA == 0 {
		goto d
	}
	gD = 0
	gE = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[141])))
	lZ = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[234])))
	l1 = m.Env.PyDict_SetItem(m, lY, lZ, aA)
	a = m.M
	if !(gD <= l1) {
		e = aA
		f = 1
		g = gD
		goto b
	}
	gF = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gF {
		goto e
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = gG
	if gG != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	goto e
aI:
	l9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if l9 != 0 {
		goto e
	}
	ma = m.G1
	mb = m.G3
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	m.Env.PyErr_SetString(m, mc, ma+23496)
	a = m.M
	goto e
aK:
	gU = 0
	goto aL
}
func Fn9932(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ao, gb, b, s, R, ap, aQ, aR, bL, aS, bM, aT, bN, aU, bO, aV int32
	var bP, aW, bQ, aX, bR, aY, bS, aZ, bT, a0, bU, a1, bV, gc, gd, bW int32
	var ge, bX, gf, bY, aq, bZ, gg, b0, gh, b1, ar, b2, a2, a3, b3, gi int32
	var b4, b5, a4, S, T, gj, gk, gl, gm, b6, a5, as, b7, b8, at, b9 int32
	var a6, a7, a8, ca, a9, cb, ba, cc, bb, cd, bc, ce, bd, cf, be, cg int32
	var bf, ch, bg, ci, gn, cj, gp, ck, bh, gq, cl, gr, cm, Y, Z, gs int32
	var cn, co, cp, gt, D, cq, cr, c, U, u, gu, gv, gw, aa, gx, cs int32
	var ct, gy, gz, gA, cu, cv, cw, au, bi, gB, gC, gD, cx, cy, gE, gF int32
	var n, cz, cA, bj, cB, cC, gG, gH, cD, ab, cE, bk, cF, cG, cH, bl int32
	var cI, cJ, cK, gI, cL, gJ, cM, gK, gL, gM, gN, cN, cO, gO, cP, gP int32
	var cQ, gQ, gR, cR, cS, gS, cT, gT, cU, gU, gV, cV, cW, gW, cX, gX int32
	var cY, gY, gZ, g0, g1, cZ, c0, g2, c1, g3, c2, g4, g5, g6, g7, c3 int32
	var c4, g8, c5, g9, c6, ha, hb, hc, hd, c7, c8, c9, E, he, da, hf int32
	var db, hg, hh, dc, dd, de, df, bm, hi, hj, v, hk, dg, hl, dh, hm int32
	var hn, p, bn, di, dj, ho, hp, av, aw, dk, dl, dm, dn, bo, do, dp int32
	var ac, dq, F, dr, ds, bp, hq, dt, hr, du, hs, ht, dv, bq, dw, dx int32
	var G, hu, dy, hv, dz, hw, hx, dA, dB, dC, dD, dE, hy, dF, hz, dG int32
	var hA, hB, hC, hD, dH, dI, hE, hF, w, hG, dJ, hH, dK, hI, hJ, H int32
	var dL, dM, br, dN, dO, dP, hK, dQ, hL, dR, hM, hN, I, dS, ax, hO int32
	var hP, dT, dU, hQ, hR, x, hS, dV, hT, dW, hU, hV, J, dX, dY, bs int32
	var dZ, d0, d1, hW, d2, hX, d3, hY, hZ, y, d4, h0, h1, d5, d6, h2 int32
	var h3, z, h4, d7, h5, d8, h6, h7, K, d9, ea, bt, eb, ec, ed, ee int32
	var h8, ef, h9, eg, ia, ib, L, eh, bu, ic, id, ei, ej, bv, ie, ek int32
	var ig, el, ih, ii, N, ij, bw, f, em, ik, il, im, in, io, ip, iq int32
	var ir, is, it, iu, iv, iw, ix, iy, iz, iA, iB, ay, iC, iD, iE, ad int32
	var en, eo, ep, eq, er, es, ae, iF, iG, iH, iI, et, iJ, eu, iK, iL int32
	var t, iM, ev, iN, ew, iO, iP, A, ex, ey, ez, iQ, eA, iR, eB, iS int32
	var iT, eC, eD, eE, eF, iU, eG, iV, eH, iW, iX, O, iY, eI, iZ, eJ int32
	var i0, i1, P, eK, bx, i2, i3, i4, eL, eM, eN, eO, eP, i5, eQ, i6 int32
	var eR, i7, i8, o, by, eS, eT, i9, ja, q, eU, bz, eV, eW, eX, bA int32
	var jb, jc, jd, je, bB, eY, eZ, e0, e1, bC, jf, jg, e2, bD, bE, B int32
	var jh, ji, C, e3, jj, e4, jk, e5, jl, jm, r, e6, e7, jn, e8, jo int32
	var e9, jp, jq, az, jr, js, aA, bF, fa, fb, fc, fd, af, fe, ff, fg int32
	var jt, ju, jv, jw, bG, fh, fi, fj, fk, aB, fl, fm, V, jx, fn, jy int32
	var fo, jz, jA, j, bH, fp, fq, jB, jC, W, fr, fs, jD, jE, ag, ft int32
	var fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, ah, ai, aj, fE, fF, fG int32
	var jF, jG, aC, fH, fI, fJ, fK, jH, jI, jJ, jK, bI, fL, jL, jM, jN int32
	var aD, d, e, g, h, i, fM, aE, aF, aG, aH, fN, fO, Q, aI, aJ int32
	var fP, fQ, k, l, aK, fR, fS, fT, fU, aL, fV, fW, fX, ak, X, fY int32
	var fZ, bJ, aM, f0, f1, f2, f3, f4, al, aN, jO, jP, jQ, aO, bK, aP int32
	var f5, f6, f7, f8, f9, ga, am int32
	var an, jR, jS, jT, jU, jV, jW int64
	_, _, _ = gx, gA, jQ
	ao = 0
	gb = m.G0
	b = gb - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ao
	an = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = an
	s = m.Env.PyDict_New(m)
	a = m.M
	if s == ao {
		am = ao
		goto g
	}
	R = m.G1
	jR = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[235])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[236])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[237])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[238])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[239])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[240])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = jW
	if l3 == 0 {
		goto w
	}
	ap = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aQ < ap {
		aO = ap
		goto l
	}
	if aQ == 0 {
		goto w
	}
	switch l2 {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto A
	case 4:
		goto B
	case 5:
		goto C
	case 6:
		goto D
	case 7:
		goto E
	case 8:
		goto F
	case 9:
		goto G
	case 10:
		goto H
	case 11:
		goto aA
	default:
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aa + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa + 30796
	gx = base.B2i32(l2 < 9)
	if l2 < 9 {
		goto aC
	}
	cs = aa + 6360
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cs
	if l2 < 9 {
		goto aE
	}
	ct = 11
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ct
	gy = m.G10
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	gA = m.Env.PyErr_Format(m, gz, aa+124823, b)
	a = m.M
	aO = 0
l:
	bK = aO
aG:
	aP = *(*int32)(unsafe.Add(a, uint32(b+112+bK)))
	if aP == 0 {
		goto m
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < f5 {
		goto m
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = f6
	if f6 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
m:
	f7 = bK + 4
	if f7 != 44 {
		bK = f7
		goto aG
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < f8 {
		goto I
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = f9
	if f9 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
I:
	ga = m.G1
	Fn9822(m, ga+100391, 15, ga+1085)
	a = m.M
	am = ao
g:
	m.G0 = b + 192
	return am
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 9
	aN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aN + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aN + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aN + 30796
	jO = m.G10
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	jQ = m.Env.PyErr_Format(m, jP, aN+124823, b+32)
	a = m.M
	aO = ap
	goto l
aH:
	al = T + 2
	goto e
aI:
	al = T + 3
	goto e
n:
	if X == 0 {
		goto o
	}
	fY = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fY {
		goto o
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fZ
	if fZ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
o:
	bJ = 0
aJ:
	aM = *(*int32)(unsafe.Add(a, uint32(b+112+bJ)))
	if aM == 0 {
		goto p
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < f0 {
		goto p
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = f1
	if f1 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
p:
	f2 = bJ + 4
	if f2 != 44 {
		bJ = f2
		goto aJ
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < f3 {
		am = ak
		goto g
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = f4
	if f4 != 0 {
		am = ak
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	am = ak
	goto g
J:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if aL == 0 {
		goto q
	}
	fV = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fV {
		goto q
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fW
	if fW != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
q:
	fX = m.G1
	Fn9822(m, fX+100391, fT, fX+1085)
	a = m.M
	ak = 0
	X = fU
	goto n
b:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if aK == 0 {
		goto r
	}
	fR = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fR {
		goto r
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fS
	if fS != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
r:
	fT = l
	fU = k
	goto J
h:
	if Q == 0 {
		goto s
	}
	fP = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fP {
		goto s
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fQ
	if fQ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
s:
	k = aJ
	l = aI
	goto b
K:
	fN = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fN {
		Q = aE
		aI = aF
		aJ = aH
		goto h
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fO
	if fO != 0 {
		Q = aE
		aI = aF
		aJ = aH
		goto h
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	Q = aE
	aI = aF
	aJ = aH
	goto h
c:
	fM = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if fM == 0 {
		Q = g
		aI = h
		aJ = i
		goto h
	}
	aE = g
	aF = h
	aG = fM
	aH = i
	goto K
a:
	g = d
	h = e
	i = 0
	goto c
aK:
	cu = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cu {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = cu + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	cv = b + 68
	cw = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[241])))
	bi = *(*int32)(unsafe.Add(a, uint32(au)+4))
	gB = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[242])))
	if bi != gB {
		goto aM
	}
	cx = 24
aN:
	cy = *(*int32)(unsafe.Add(a, uint32(au+cx)))
	if cy == 0 {
		goto L
	}
	gE = m.T0[cy].(func(*base.Module, int32, int32, int32, int32) int32)(m, au, cv, -2147483646, 0)
	a = m.M
	n = gE
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = n
	cz = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cz {
		goto M
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cA
	if cA != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
M:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bj
	cB = 18
	if n == bj {
		d = bj
		e = cB
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cC {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cC + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	gG = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	cD = 0
	ab = m.Env.PyObject_VectorcallMethod(m, gH, b+64, int32(-2147483646), cD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ab
	cE = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cE {
		goto t
	}
	bk = cE + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bk
	if bk != 0 {
		cG = bk
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cF {
		goto t
	}
	cG = cF
aQ:
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cH
	if cH != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bl
	if ab == bl {
		g = cD
		h = cB
		i = bl
		goto c
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cI {
		goto N
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cJ
	if cJ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
N:
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cK
	gI = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[244])))
	gJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(gJ)+76))
	if cM == cK {
		goto aR
	}
	gK = m.G30
	gL = m.T0[cM].(func(*base.Module, int32, int32, int32) int32)(m, c, cL, gK)
	a = m.M
	cN = gL
aS:
	cO = 0
	if cO <= cN {
		goto aT
	}
	d = cO
	e = 19
	goto a
f:
	gs = *(*int32)(unsafe.Add(a, uint32(b)+144))
	cn = *(*int32)(unsafe.Add(a, uint32(b)+140))
	co = *(*int32)(unsafe.Add(a, uint32(b)+136))
	cp = *(*int32)(unsafe.Add(a, uint32(b)+132))
	gt = *(*int32)(unsafe.Add(a, uint32(b)+128))
	D = *(*int32)(unsafe.Add(a, uint32(b)+124))
	cq = *(*int32)(unsafe.Add(a, uint32(b)+120))
	cr = *(*int32)(unsafe.Add(a, uint32(b)+116))
	c = *(*int32)(unsafe.Add(a, uint32(b)+112))
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = U
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = u
	if u != 0 {
		goto aK
	}
	gu = m.G1
	gv = m.G6
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	m.Env.PyErr_SetString(m, gw, gu+55529)
	a = m.M
	d = U
	e = 18
	goto a
w:
	a5 = 0
	switch l2 + -9 {
	case 0:
		a6 = a5
		a7 = a5
		goto O
	case 1:
		b8 = a5
		goto P
	case 2:
		goto aU
	default:
		goto aB
	}
x:
	gc = m.G1
	gd = Fn9933(m, l3, l1+l2<<2, b+64, s, b+112, l2, aQ, gc+104311, 1)
	a = m.M
	if gd < 0 {
		aO = ap
		goto l
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bW != 0 {
		aq = bW
		goto aV
	}
	ge = m.G5
	bX = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1073741823 < bX {
		goto aW
	}
	gf = m.G5
	*(*int32)(unsafe.Add(a, uint32(gf))) = bX + 1
aW:
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bY
	aq = bY
aV:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bZ != 0 {
		ar = bZ
		goto aX
	}
	gg = m.G5
	b0 = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < b0 {
		goto aY
	}
	gh = m.G5
	*(*int32)(unsafe.Add(a, uint32(gh))) = b0 + 1
aY:
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b1
	ar = b1
aX:
	if 8 < uint32(l2) {
		Y = aq
		Z = ar
		goto f
	}
	b2 = (1 - l2) & 3
	if b2 == 0 {
		a4 = l2
		goto aZ
	}
	a2 = b + 112 + l2<<2
	a3 = l2
	b3 = b2
a0:
	gi = *(*int32)(unsafe.Add(a, uint32(a2)))
	if gi == 0 {
		al = a3
		goto e
	}
	b4 = a3 + 1
	b5 = b3 + -1
	if b5 != 0 {
		a2 = a2 + 4
		a3 = b4
		b3 = b5
		goto a0
	}
	a4 = b4
aZ:
	if 5 < uint32(l2) {
		Y = aq
		Z = ar
		goto f
	}
	S = b + 112 + a4<<2
	T = a4
a1:
	gj = *(*int32)(unsafe.Add(a, uint32(S)))
	if gj == 0 {
		al = T
		goto e
	}
	gk = *(*int32)(unsafe.Add(a, uint32(S+4)))
	if gk != 0 {
		goto a2
	}
	al = T + 1
	goto e
y:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bV = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bV {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bV + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a1
	goto x
z:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bU {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bU + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a0
	goto y
A:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bT {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bT + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aZ
	goto z
B:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bS {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bS + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aY
	goto A
C:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bR {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bR + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aX
	goto B
D:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bQ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bQ {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bQ + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aW
	goto C
E:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bP = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bP {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bP + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aV
	goto D
F:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bO = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bO {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bO + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aU
	goto E
G:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	bN = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bN {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bN + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aT
	goto F
H:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bM = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bM {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bM + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aS
	goto G
aA:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	bL = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bL {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bL + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aR
	goto H
a2:
	gl = *(*int32)(unsafe.Add(a, uint32(S+8)))
	if gl == 0 {
		goto aH
	}
	gm = *(*int32)(unsafe.Add(a, uint32(S+12)))
	if gm == 0 {
		goto aI
	}
	b6 = T + 4
	if b6 != 9 {
		S = S + 16
		T = b6
		goto a1
	}
	Y = aq
	Z = ar
	goto f
O:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	ca = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ca {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = ca + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	cb = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cb {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cb + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	cc = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cc {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cc + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cd = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cd {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cd + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ce {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = ce + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cf {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = cf + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < cg {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = cg + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ch {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = ch + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(l1)))
	ci = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ci {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = ci + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bg
	if a6 != 0 {
		bh = a6
		goto bn
	}
	gn = m.G5
	cj = *(*int32)(unsafe.Add(a, uint32(gn)))
	if 1073741823 < cj {
		goto bo
	}
	gp = m.G5
	*(*int32)(unsafe.Add(a, uint32(gp))) = cj + 1
bo:
	ck = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ck
	bh = ck
bn:
	if a7 != 0 {
		Y = bh
		Z = a7
		goto f
	}
	gq = m.G5
	cl = *(*int32)(unsafe.Add(a, uint32(gq)))
	if 1073741823 < cl {
		goto bp
	}
	gr = m.G5
	*(*int32)(unsafe.Add(a, uint32(gr))) = cl + 1
bp:
	cm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cm
	Y = bh
	Z = cm
	goto f
P:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	b9 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < b9 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = b9 + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = at
	a6 = at
	a7 = b8
	goto O
aU:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	b7 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < b7 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = b7 + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = as
	b8 = as
	goto P
aC:
	cs = aa + 7330
	goto aD
aE:
	ct = 9
	goto aF
L:
	gF = m.Env.PyObject_VectorcallDict(m, au, cv, int32(-2147483646), int32(0))
	a = m.M
	n = gF
	goto aO
aM:
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+85)))
	if gC&8 == 0 {
		goto L
	}
	gD = *(*int32)(unsafe.Add(a, uint32(bi)+28))
	cx = gD
	goto aN
aR:
	gM = m.G30
	gN = m.Env.PyObject_SetAttr(m, c, cL, gM)
	a = m.M
	cN = gN
	goto aS
aT:
	gO = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[245])))
	gP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(gP)+76))
	if cQ == 0 {
		goto bs
	}
	gQ = m.T0[cQ].(func(*base.Module, int32, int32, int32) int32)(m, c, cP, cq)
	a = m.M
	cR = gQ
bt:
	cS = 0
	if cS <= cR {
		goto bu
	}
	d = cS
	e = 20
	goto a
bs:
	gR = m.Env.PyObject_SetAttr(m, c, cP, cq)
	a = m.M
	cR = gR
	goto bt
bu:
	gS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[246])))
	gT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(gT)+76))
	if cU == 0 {
		goto bv
	}
	gU = m.T0[cU].(func(*base.Module, int32, int32, int32) int32)(m, c, cT, cr)
	a = m.M
	cV = gU
bw:
	cW = 0
	if cW <= cV {
		goto bx
	}
	d = cW
	e = 21
	goto a
bv:
	gV = m.Env.PyObject_SetAttr(m, c, cT, cr)
	a = m.M
	cV = gV
	goto bw
bx:
	gW = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[247])))
	gX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(gX)+76))
	if cY == 0 {
		goto by
	}
	gY = m.G5
	gZ = m.T0[cY].(func(*base.Module, int32, int32, int32) int32)(m, c, cX, gY)
	a = m.M
	cZ = gZ
bz:
	c0 = 0
	if c0 <= cZ {
		goto bA
	}
	d = c0
	e = 22
	goto a
by:
	g0 = m.G5
	g1 = m.Env.PyObject_SetAttr(m, c, cX, g0)
	a = m.M
	cZ = g1
	goto bz
bA:
	g2 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[248])))
	g3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(g3)+76))
	if c2 == 0 {
		goto bB
	}
	g4 = m.G5
	g5 = m.T0[c2].(func(*base.Module, int32, int32, int32) int32)(m, c, c1, g4)
	a = m.M
	c3 = g5
bC:
	c4 = 0
	if c4 <= c3 {
		goto bD
	}
	d = c4
	e = 23
	goto a
bB:
	g6 = m.G5
	g7 = m.Env.PyObject_SetAttr(m, c, c1, g6)
	a = m.M
	c3 = g7
	goto bC
bD:
	g8 = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[249])))
	g9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(g9)+76))
	if c6 == 0 {
		goto bE
	}
	ha = m.G5
	hb = m.T0[c6].(func(*base.Module, int32, int32, int32) int32)(m, c, c5, ha)
	a = m.M
	c7 = hb
bF:
	c8 = 0
	if c8 <= c7 {
		goto bG
	}
	d = c8
	e = 24
	goto a
bE:
	hc = m.G5
	hd = m.Env.PyObject_SetAttr(m, c, c5, hc)
	a = m.M
	c7 = hd
	goto bF
bG:
	c9 = 0
	E = m.Env.PySet_New(m, c9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = E
	if E == 0 {
		k = c9
		l = 25
		goto b
	}
	he = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[250])))
	hf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	db = *(*int32)(unsafe.Add(a, uint32(hf)+76))
	if db == 0 {
		goto bH
	}
	hg = m.T0[db].(func(*base.Module, int32, int32, int32) int32)(m, c, da, E)
	a = m.M
	dc = hg
bI:
	dd = 0
	if dd <= dc {
		goto bJ
	}
	d = dd
	e = 25
	goto a
bH:
	hh = m.Env.PyObject_SetAttr(m, c, da, E)
	a = m.M
	dc = hh
	goto bI
bJ:
	de = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < de {
		goto Q
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = df
	if df != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Q:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bm
	hi = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[251])))
	v = Fn9813(m, hj)
	a = m.M
	if v == 0 {
		fT = 26
		fU = bm
		goto J
	}
	hk = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[252])))
	hl = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(hl)+72))
	if dh == 0 {
		goto bK
	}
	hm = m.T0[dh].(func(*base.Module, int32, int32) int32)(m, v, dg)
	a = m.M
	p = hm
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = p
	bn = 26
	if p == 0 {
		d = v
		e = bn
		goto a
	}
	di = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < di {
		goto R
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dj
	if dj != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
R:
	ho = *(*int32)(unsafe.Add(a, uint32(p)+4))
	hp = m.G43
	if ho == hp {
		goto bM
	}
	bo = 0
	do = b + 68
	dp = -2147483648
	ac = p
bN:
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dq
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bo
	F = Fn9826(m, ac, do, dp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = F
	Fn9800(m, bo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dr {
		goto S
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ds
	if ds != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
S:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bp
	if F == bp {
		d = bp
		e = bn
		goto a
	}
	hq = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[253])))
	hr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	du = *(*int32)(unsafe.Add(a, uint32(hr)+76))
	if du == 0 {
		goto bO
	}
	hs = m.T0[du].(func(*base.Module, int32, int32, int32) int32)(m, c, dt, F)
	a = m.M
	dv = hs
bP:
	bq = 0
	if dv < bq {
		g = bq
		h = bn
		i = bq
		goto c
	}
	dw = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dw {
		goto T
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dx
	if dx != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
T:
	G = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = G
	if G != 0 {
		goto bQ
	}
	k = 0
	l = 27
	goto b
bK:
	hn = m.Env.PyObject_GetAttr(m, v, dg)
	a = m.M
	p = hn
	goto bL
bM:
	av = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(p)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dk {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = dk + 1
bR:
	dl = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dl {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = dl + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aw
	dm = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dm {
		goto U
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dn
	if dn != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
U:
	bo = av
	do = b + 64
	dp = 1
	ac = aw
	goto bN
bO:
	ht = m.Env.PyObject_SetAttr(m, c, dt, F)
	a = m.M
	dv = ht
	goto bP
bQ:
	hu = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[254])))
	hv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(hv)+76))
	if dz == 0 {
		goto bT
	}
	hw = m.T0[dz].(func(*base.Module, int32, int32, int32) int32)(m, c, dy, G)
	a = m.M
	dA = hw
bU:
	dB = 0
	if dB <= dA {
		goto bV
	}
	d = dB
	e = 27
	goto a
bT:
	hx = m.Env.PyObject_SetAttr(m, c, dy, G)
	a = m.M
	dA = hx
	goto bU
bV:
	dC = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dC {
		goto V
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dD
	if dD != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
V:
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dE
	hy = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[255])))
	hz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(hz)+76))
	if dG == dE {
		goto bW
	}
	hA = m.G30
	hB = m.T0[dG].(func(*base.Module, int32, int32, int32) int32)(m, c, dF, hA)
	a = m.M
	dH = hB
bX:
	dI = 0
	if dI <= dH {
		goto bY
	}
	d = dI
	e = 28
	goto a
bW:
	hC = m.G30
	hD = m.Env.PyObject_SetAttr(m, c, dF, hC)
	a = m.M
	dH = hD
	goto bX
bY:
	hE = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[256])))
	w = Fn9813(m, hF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = w
	if w == 0 {
		k = 0
		l = 30
		goto b
	}
	hG = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[257])))
	hH = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(hH)+72))
	if dK == 0 {
		goto bZ
	}
	hI = m.T0[dK].(func(*base.Module, int32, int32) int32)(m, w, dJ)
	a = m.M
	H = hI
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = H
	if H != 0 {
		goto b1
	}
	d = 0
	e = 30
	goto a
bZ:
	hJ = m.Env.PyObject_GetAttr(m, w, dJ)
	a = m.M
	H = hJ
	goto b0
b1:
	dL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dL {
		goto W
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dM
	if dM != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
W:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = br
	dN = Fn9934(m, cp, H)
	a = m.M
	if !(br <= dN) {
		k = br
		l = 30
		goto b
	}
	dO = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dO {
		goto X
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dP
	if dP != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
X:
	if dN == 0 {
		goto u
	}
	hK = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[254])))
	hL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(hL)+72))
	if dR == 0 {
		goto b2
	}
	hM = m.T0[dR].(func(*base.Module, int32, int32) int32)(m, c, dQ)
	a = m.M
	I = hM
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = I
	dS = 31
	if I == 0 {
		aD = dS
		goto i
	}
	ax = 0
	hO = m.G5
	hP = Fn9935(m, I, ax, hO)
	a = m.M
	if hP < ax {
		g = ax
		h = dS
		i = ax
		goto c
	}
	dT = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dT {
		goto u
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dU
	if dU != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
u:
	hQ = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[256])))
	x = Fn9813(m, hR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = x
	if x != 0 {
		goto b4
	}
	d = 0
	e = 32
	goto a
i:
	d = 0
	e = aD
	goto a
b2:
	hN = m.Env.PyObject_GetAttr(m, c, dQ)
	a = m.M
	I = hN
	goto b3
b4:
	hS = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[257])))
	hT = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(hT)+72))
	if dW == 0 {
		goto b5
	}
	hU = m.T0[dW].(func(*base.Module, int32, int32) int32)(m, x, dV)
	a = m.M
	J = hU
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = J
	if J != 0 {
		goto b7
	}
	k = 0
	l = 32
	goto b
b5:
	hV = m.Env.PyObject_GetAttr(m, x, dV)
	a = m.M
	J = hV
	goto b6
b7:
	dX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dX {
		goto Y
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dY
	if dY != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Y:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bs
	dZ = Fn9934(m, co, J)
	a = m.M
	if !(bs <= dZ) {
		d = bs
		e = 32
		goto a
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < d0 {
		goto Z
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = d1
	if d1 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Z:
	if dZ == 0 {
		goto j
	}
	hW = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[254])))
	hX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(hX)+72))
	if d3 == 0 {
		goto b8
	}
	hY = m.T0[d3].(func(*base.Module, int32, int32) int32)(m, c, d2)
	a = m.M
	y = hY
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = y
	if y != 0 {
		goto ca
	}
	k = 0
	l = 33
	goto b
j:
	h2 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[256])))
	z = Fn9813(m, h3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = z
	if z != 0 {
		goto cb
	}
	k = 0
	l = 34
	goto b
b8:
	hZ = m.Env.PyObject_GetAttr(m, c, d2)
	a = m.M
	y = hZ
	goto b9
ca:
	d4 = 0
	h0 = m.G5
	h1 = Fn9935(m, y, 1, h0)
	a = m.M
	if !(d4 <= h1) {
		aE = 0
		aF = 33
		aG = y
		aH = d4
		goto K
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < d5 {
		goto j
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = d6
	if d6 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto j
cb:
	h4 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[257])))
	h5 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(h5)+72))
	if d8 == 0 {
		goto cc
	}
	h6 = m.T0[d8].(func(*base.Module, int32, int32) int32)(m, z, d7)
	a = m.M
	K = h6
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = K
	if K != 0 {
		goto ce
	}
	d = 0
	e = 34
	goto a
cc:
	h7 = m.Env.PyObject_GetAttr(m, z, d7)
	a = m.M
	K = h7
	goto cd
ce:
	d9 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d9 {
		goto aa
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ea
	if ea != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aa:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bt
	eb = Fn9934(m, cn, K)
	a = m.M
	if !(bt <= eb) {
		k = bt
		l = 34
		goto b
	}
	ec = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ec {
		goto ab
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ed
	if ed != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ab:
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ee
	if eb == ee {
		goto cf
	}
	h8 = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[254])))
	h9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(h9)+72))
	if eg == 0 {
		goto cg
	}
	ia = m.T0[eg].(func(*base.Module, int32, int32) int32)(m, c, ef)
	a = m.M
	L = ia
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = L
	eh = 35
	if L == 0 {
		aD = eh
		goto i
	}
	bu = 0
	ic = m.G5
	id = Fn9935(m, L, 2, ic)
	a = m.M
	if id < bu {
		g = bu
		h = eh
		i = bu
		goto c
	}
	ei = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ei {
		goto ac
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ej
	if ej != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
cf:
	bv = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn9936(m, bv, b+176, b+172, b+168)
	a = m.M
	ie = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[258])))
	ig = *(*int32)(unsafe.Add(a, uint32(c)+4))
	el = *(*int32)(unsafe.Add(a, uint32(ig)+72))
	if el == 0 {
		goto ci
	}
	ih = m.T0[el].(func(*base.Module, int32, int32) int32)(m, c, ek)
	a = m.M
	N = ih
cj:
	if N != 0 {
		goto ck
	}
	ij = *(*int32)(unsafe.Add(a, uint32(b)+184))
	ah = 39
	ai = ij
	aj = 0
k:
	Fn9800(m, aj)
	a = m.M
	Fn9800(m, ai)
	a = m.M
	Fn9800(m, N)
	a = m.M
	fE = m.G1
	Fn9822(m, fE+100391, ah, fE+1085)
	a = m.M
	Fn9939(m, bv, b+184, b+188, b+180)
	a = m.M
	fF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fF {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fF + 1
cl:
	fG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fG
	jF = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aC = m.Env.PyObject_VectorcallMethod(m, jG, b+64, int32(-2147483647), fG)
	a = m.M
	fH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fH {
		goto ad
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fI
	if fI != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ad:
	if aC != 0 {
		goto cm
	}
	fL = 42
cn:
	jL = *(*int32)(unsafe.Add(a, uint32(b)+176))
	jM = *(*int32)(unsafe.Add(a, uint32(b)+172))
	jN = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn9940(m, bv, jL, jM, jN)
	a = m.M
	d = 0
	e = fL
	goto a
cg:
	ib = m.Env.PyObject_GetAttr(m, c, ef)
	a = m.M
	L = ib
	goto ch
ci:
	ii = m.Env.PyObject_GetAttr(m, c, ek)
	a = m.M
	N = ii
	goto cj
ck:
	bw = 39
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == 0 {
		em = 0
		ah = bw
		ai = em
		aj = em
		goto k
	}
	ik = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[260])))
	im = m.Env.PyDict_SetItem(m, f, il, D)
	a = m.M
	if im < 0 {
		goto d
	}
	in = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[261])))
	ip = m.Env.PyDict_SetItem(m, f, io, gt)
	a = m.M
	if ip < 0 {
		goto d
	}
	iq = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[262])))
	is = m.Env.PyDict_SetItem(m, f, ir, cp)
	a = m.M
	if is < 0 {
		goto d
	}
	it = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[263])))
	iv = m.Env.PyDict_SetItem(m, f, iu, co)
	a = m.M
	if iv < 0 {
		goto d
	}
	iw = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[264])))
	iy = m.Env.PyDict_SetItem(m, f, ix, cn)
	a = m.M
	if iy < 0 {
		goto d
	}
	iz = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[265])))
	iB = m.Env.PyDict_SetItem(m, f, iA, gs)
	a = m.M
	if iB < 0 {
		goto d
	}
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = f
	iC = Fn9937(m, f, s)
	a = m.M
	if ay <= iC {
		goto co
	}
	ah = 40
	ai = ay
	aj = f
	goto k
d:
	ah = bw
	ai = f
	aj = 0
	goto k
co:
	iD = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[266])))
	ad = Fn9851(m, N, iE, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ad
	if ad == 0 {
		ah = bw
		ai = ay
		aj = f
		goto k
	}
	en = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < en {
		goto ae
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eo
	if eo != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	ep = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ep {
		goto af
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eq
	if eq != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	er = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < er {
		goto ag
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = es
	if es != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ag:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ae
	iF = *(*int32)(unsafe.Add(a, uint32(b)+176))
	Fn9800(m, iF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ae
	iG = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn9800(m, iG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ae
	iH = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn9800(m, iH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ae
	iI = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[247])))
	iJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(iJ)+72))
	if eu == ae {
		goto cp
	}
	iK = m.T0[eu].(func(*base.Module, int32, int32) int32)(m, c, et)
	a = m.M
	t = iK
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = t
	if t != 0 {
		goto cr
	}
	d = 0
	e = 45
	goto a
cp:
	iL = m.Env.PyObject_GetAttr(m, c, et)
	a = m.M
	t = iL
	goto cq
cr:
	iM = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[267])))
	iN = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(iN)+72))
	if ew == 0 {
		goto cs
	}
	iO = m.T0[ew].(func(*base.Module, int32, int32) int32)(m, t, ev)
	a = m.M
	A = iO
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = A
	if A != 0 {
		goto cu
	}
	k = 0
	l = 45
	goto b
cs:
	iP = m.Env.PyObject_GetAttr(m, t, ev)
	a = m.M
	A = iP
	goto ct
cu:
	ex = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ex {
		goto ah
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ey
	if ey != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ah:
	ez = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ez
	iQ = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[248])))
	iR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(iR)+76))
	if eB == ez {
		goto cv
	}
	iS = m.T0[eB].(func(*base.Module, int32, int32, int32) int32)(m, c, eA, A)
	a = m.M
	eC = iS
cw:
	eD = 0
	if eD <= eC {
		goto cx
	}
	d = eD
	e = 45
	goto a
cv:
	iT = m.Env.PyObject_SetAttr(m, c, eA, A)
	a = m.M
	eC = iT
	goto cw
cx:
	eE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eE {
		goto ai
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eF
	if eF != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ai:
	iU = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[247])))
	iV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(iV)+72))
	if eH == 0 {
		goto cy
	}
	iW = m.T0[eH].(func(*base.Module, int32, int32) int32)(m, c, eG)
	a = m.M
	O = iW
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = O
	if O != 0 {
		goto cA
	}
	k = 0
	l = 46
	goto b
cy:
	iX = m.Env.PyObject_GetAttr(m, c, eG)
	a = m.M
	O = iX
	goto cz
cA:
	iY = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[268])))
	iZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(iZ)+72))
	if eJ == 0 {
		goto cB
	}
	i0 = m.T0[eJ].(func(*base.Module, int32, int32) int32)(m, c, eI)
	a = m.M
	P = i0
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = P
	eK = 46
	if P == 0 {
		aD = eK
		goto i
	}
	bx = 0
	i2 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[256])))
	i4 = m.Env.PyObject_SetItem(m, P, i3, O)
	a = m.M
	if i4 < bx {
		g = bx
		h = eK
		i = bx
		goto c
	}
	eL = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eL {
		goto aj
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eM
	if eM != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	eN = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eN {
		goto ak
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eO
	if eO != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ak:
	eP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = eP
	i5 = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[246])))
	i6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(i6)+72))
	if eR == eP {
		goto cD
	}
	i7 = m.T0[eR].(func(*base.Module, int32, int32) int32)(m, c, eQ)
	a = m.M
	o = i7
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = o
	by = 48
	if o == 0 {
		aD = by
		goto i
	}
	eS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eS {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = eS + 1
cF:
	eT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eT
	i9 = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	q = m.Env.PyObject_VectorcallMethod(m, ja, b+64, int32(-2147483647), eT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = q
	eU = *(*int32)(unsafe.Add(a, uint32(o)))
	if eU < 1073741824 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
v:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bA
	if q == bA {
		d = bA
		e = by
		goto a
	}
	jb = m.G31
	if q == jb {
		goto al
	}
	jc = m.G30
	if q == jc {
		goto al
	}
	jd = m.G5
	if q != jd {
		goto cH
	}
al:
	je = m.G31
	eZ = base.B2i32(q == je)
cI:
	e0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < e0 {
		goto am
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = e1
	if e1 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
am:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bC
	if eZ == bC {
		V = bC
		goto an
	}
	jf = *(*int32)(unsafe.Add(a, uint32(D)+4))
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(jf)+87)))
	if jg&24 == 0 {
		goto cJ
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if e2 <= 1073741823 {
		goto cK
	}
	B = D
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	jh = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[270])))
	C = Fn9813(m, ji)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = C
	e3 = 53
	if C != 0 {
		goto cL
	}
	g = 0
	h = e3
	i = B
	goto c
cB:
	i1 = m.Env.PyObject_GetAttr(m, c, eI)
	a = m.M
	P = i1
	goto cC
cD:
	i8 = m.Env.PyObject_GetAttr(m, c, eQ)
	a = m.M
	o = i8
	goto cE
cG:
	bz = eU + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bz
	if bz == 0 {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	eW = bz
cN:
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eX
	if eX != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto v
cM:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	eV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eV {
		goto v
	}
	eW = eV
	goto cN
cH:
	bB = 0
	eY = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if eY < bB {
		g = bB
		h = by
		i = bB
		goto c
	}
	eZ = eY
	goto cI
an:
	jx = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[246])))
	jy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(jy)+72))
	if fo == 0 {
		goto cO
	}
	jz = m.T0[fo].(func(*base.Module, int32, int32) int32)(m, c, fn)
	a = m.M
	j = jz
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = j
	bH = 56
	if j != 0 {
		goto cQ
	}
	g = 0
	h = bH
	i = V
	goto c
cJ:
	bD = 0
	bE = Fn9938(m, D, bD, bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bE
	if bE != 0 {
		goto cR
	}
	k = bD
	l = 52
	goto b
cK:
	*(*int32)(unsafe.Add(a, uint32(D))) = e2 + 1
	B = D
	goto ao
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	B = bE
	goto ao
cL:
	jj = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[271])))
	jk = *(*int32)(unsafe.Add(a, uint32(C)+4))
	e5 = *(*int32)(unsafe.Add(a, uint32(jk)+72))
	if e5 == 0 {
		goto cS
	}
	jl = m.T0[e5].(func(*base.Module, int32, int32) int32)(m, C, e4)
	a = m.M
	r = jl
cT:
	if r != 0 {
		goto cU
	}
	g = 0
	h = e3
	i = B
	goto c
cS:
	jm = m.Env.PyObject_GetAttr(m, C, e4)
	a = m.M
	r = jm
	goto cT
cU:
	e6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < e6 {
		goto ap
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = e7
	if e7 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ap:
	jn = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[248])))
	jo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e9 = *(*int32)(unsafe.Add(a, uint32(jo)+72))
	if e9 == 0 {
		goto cV
	}
	jp = m.T0[e9].(func(*base.Module, int32, int32) int32)(m, c, e8)
	a = m.M
	az = jp
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = az
	if az != 0 {
		goto cX
	}
	g = r
	h = 54
	i = B
	goto c
cV:
	jq = m.Env.PyObject_GetAttr(m, c, e8)
	a = m.M
	az = jq
	goto cW
cX:
	jr = *(*int32)(unsafe.Add(a, uint32(r)+4))
	js = m.G43
	if jr == js {
		goto cY
	}
	af = r
	fe = 0
	ff = b + 64 | 4
	fg = -2147483645
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fe
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	jt = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ju
	jv = Fn9826(m, af, ff, fg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = jv
	jw = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn9800(m, jw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	bG = *(*int32)(unsafe.Add(a, uint32(b)+180))
	fh = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < fh {
		goto aq
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = fi
	if fi != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	fj = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fj {
		goto ar
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fk
	if fk != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ar:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if aB != 0 {
		goto c0
	}
	k = B
	l = 53
	goto b
cY:
	aA = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aA
	bF = *(*int32)(unsafe.Add(a, uint32(r)+8))
	fa = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fa {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = fa + 1
c1:
	fb = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < fb {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = fb + 1
c2:
	fc = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fc {
		goto as
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fd
	if fd != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
as:
	af = bF
	fe = aA
	ff = b + 64
	fg = 4
	goto cZ
c0:
	fl = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fl {
		goto at
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fm
	if fm != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	V = B
	goto an
cO:
	jA = m.Env.PyObject_GetAttr(m, c, fn)
	a = m.M
	j = jA
	goto cP
cQ:
	fp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fp {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = fp + 1
c3:
	fq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fq {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fq + 1
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	jB = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	W = m.Env.PyObject_VectorcallMethod(m, jC, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = W
	fr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fr {
		goto au
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fs
	if fs != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
au:
	if W == 0 {
		g = j
		h = bH
		i = V
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	jD = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	ag = m.Env.PyObject_VectorcallMethod(m, jE, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ag
	ft = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ft {
		goto av
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fu
	if fu != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
av:
	fv = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fv {
		goto aw
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fw
	if fw != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	fx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fx {
		goto ax
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fy
	if fy != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	if ag == 0 {
		g = 0
		h = bH
		i = V
		goto c
	}
	fz = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fz {
		goto ay
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fA
	if fA != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	fB = m.G5
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < fC {
		ak = fB
		X = V
		goto n
	}
	fD = m.G5
	*(*int32)(unsafe.Add(a, uint32(fD))) = fC + 1
	ak = fD
	X = V
	goto n
cm:
	fJ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fJ {
		goto az
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fK
	if fK != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
az:
	jH = m.Env.PyThreadState_Get(m)
	a = m.M
	jI = *(*int32)(unsafe.Add(a, uint32(b)+184))
	jJ = *(*int32)(unsafe.Add(a, uint32(b)+188))
	jK = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Fn9850(m, jH, jI, jJ, jK)
	a = m.M
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bI
	fL = 43
	goto cn
}
func Fn11904(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, hl, b, c, hm, hn, a8, ch, ho, hp, hq, hr, ci, a9, hs, cj int32
	var ht, hu, hv, hw, ck, aD, cl, hx, Q, cm, hy, cn, hz, hA, t, co int32
	var cp, cq, hB, hC, hD, hE, cr, ba, hF, hG, cs, ct, cu, cv, hH, cw int32
	var bb, hI, cx, hJ, hK, R, cy, cz, hL, hM, cA, cB, bc, hN, cC, hO int32
	var hP, cD, hQ, hR, cE, hS, bd, hT, ap, cF, cG, hU, hV, hW, cH, be int32
	var S, hX, cI, hY, cJ, hZ, h0, T, cK, cL, cM, h1, cN, cO, cP, bf int32
	var cQ, h2, cR, cS, cT, cU, aE, h3, h4, h5, cV, bg, h6, cW, h7, h8 int32
	var n, cX, h9, ia, ib, ic, cY, cZ, c0, c1, c2, U, c3, bh, id, ie int32
	var aq, c4, c5, c6, c7, ig, c8, ih, ii, bi, bj, aF, bk, ij, c9, bl int32
	var ik, da, il, im, o, ad, db, in, io, ip, iq, dc, dd, de, df, ir int32
	var dg, bm, is, dh, it, iu, V, di, dj, iv, iw, dk, bn, ix, dl, iy int32
	var iz, k, bo, dm, dn, iA, iB, W, do, bp, dp, dq, dr, bq, iC, ds int32
	var br, iD, dt, iE, iF, du, dv, dw, dx, iG, bs, F, iH, dy, ar, dz int32
	var aG, dA, iI, dB, aH, bt, iJ, dC, bu, iK, dD, iL, iM, ae, dE, dF int32
	var dG, bv, dH, dI, bw, iN, iO, aI, dJ, dK, iP, G, iQ, H, af, dL int32
	var ag, dM, C, g, dN, iR, iS, I, iT, dO, iU, dP, iV, iW, h, dQ int32
	var dR, iX, iY, iZ, i0, dS, i1, dT, bx, dU, by, bz, dV, dW, bA, dX int32
	var i2, as, dY, bB, bC, dZ, i3, d0, bD, ah, i4, i5, i6, aJ, bE, d1 int32
	var bF, d2, i7, d3, bG, d4, i8, d5, at, bH, i9, aK, d6, d7, ja, jb int32
	var aL, d8, d9, ea, eb, ec, ed, aM, ee, D, ef, eg, jc, eh, bI, ei int32
	var ej, jd, ek, bJ, je, el, jf, jg, p, em, jh, ji, jj, jk, en, eo int32
	var ep, eq, bK, er, jl, es, bL, et, eu, ai, ev, bM, jm, jn, aN, ew int32
	var ex, bN, bO, au, aj, bP, ey, ez, J, jo, jp, jq, jr, js, jt, av int32
	var aO, aP, ju, jv, jw, eA, eB, bQ, eC, eD, eE, aQ, eF, eG, eH, eI int32
	var eJ, aR, eK, eL, eM, aS, jx, eN, aT, aU, eO, eP, eQ, eR, eS, eT int32
	var jy, eU, bR, jz, eV, jA, jB, jC, jD, eW, eX, jE, jF, jG, eY, bS int32
	var jH, eZ, jI, jJ, q, bT, jK, jL, jM, jN, e0, e1, e2, e3, e4, jO int32
	var jP, aV, jQ, e5, bU, jR, e6, jS, jT, X, e7, e8, jU, aw, jV, aW int32
	var jW, e9, jX, jY, ak, bV, fa, fb, ax, ay, jZ, j0, j1, fc, j2, bW int32
	var j3, fd, fe, j4, j5, j6, j7, j8, j9, Y, ka, ff, kb, kc, r, fg int32
	var kd, ke, kf, kg, fh, fi, fj, fk, fl, fm, kh, fn, bX, ki, fo, kj int32
	var kk, u, fp, fq, aX, kl, km, al, fr, fs, ft, fu, kn, ko, fv, fw int32
	var fx, fy, kp, fz, kq, bY, kr, fA, fB, ks, kt, bZ, fC, ku, kv, kw int32
	var fD, aY, fE, fF, fG, kx, ky, kz, fH, b0, kA, fI, kB, kC, l, fJ int32
	var kD, kE, kF, kG, fK, fL, fM, fN, kH, K, aZ, kI, kJ, kK, fO, kL int32
	var b1, kM, fP, fQ, kN, kO, kP, kQ, kR, kS, fR, fS, fT, az, E, kT int32
	var kU, kV, fU, kW, b2, kX, fV, fW, kY, kZ, k0, k1, k2, k3, Z, k4 int32
	var fX, k5, b3, k6, fY, fZ, k7, k8, k9, la, L, lb, f0, lc, f1, ld int32
	var le, aa, f2, f3, f4, lf, f5, f6, f7, lg, f8, b4, lh, f9, li, lj int32
	var ab, lk, ll, ga, gb, lm, gc, b5, ln, gd, lo, lp, s, lq, lr, ls int32
	var lt, ge, gf, gg, gh, gi, gj, lu, gk, b6, lv, gl, lw, lx, v, b7 int32
	var gm, a0, ly, lz, w, gn, gp, gq, lA, lB, lC, lD, gr, gs, gt, gu int32
	var gv, gw, lE, gx, b8, lF, gy, lG, lH, x, gz, gA, a1, lI, lJ, aA int32
	var gB, gC, gD, gE, gF, gG, lK, gH, b9, lL, gI, lM, lN, y, gJ, gK int32
	var a2, lO, lP, aB, gL, gM, gN, gO, gP, gQ, lQ, gR, lR, lS, lT, lU int32
	var gS, ca, lV, gT, lW, lX, N, gU, gV, gW, gX, gY, lY, cb, a3, lZ int32
	var l3, am, cc, l4, gZ, cd, l5, g0, l6, l7, an, a4, l8, l9, ao, g1 int32
	var g2, g3, g4, ce, cf, ma, g5, g6, O, P, aC, z, mb, mc, md, g7 int32
	var me, cg, mf, g8, g9, mg, mh, mi, mj, mk, ml, ac, mm, mn, ha, mo int32
	var mp, d, e, f, a5, hb, hc, A, j, B, a6, hd, he, a7, hf, hg int32
	var hh, hi, mq, hj, mr, hk int32
	_ = jb
	i = 0
	hl = m.G0
	b = hl - 64
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	hm = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch hm {
	case 0:
		goto a1
	case 1:
		goto a2
	default:
		hk = i
	}
a3:
	m.G0 = b + 64
	return hk
J:
	mr = *(*int32)(unsafe.Add(a, uint32(b)+60))
	hk = mr
	goto a3
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn11790(m, l0)
	a = m.M
	goto J
b:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a6 == 0 {
		goto o
	}
	hd = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < hd {
		goto o
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = he
	if he != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
o:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if a7 == 0 {
		goto p
	}
	hf = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < hf {
		goto p
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = hg
	if hg != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
p:
	if j == 0 {
		goto q
	}
	hh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hh {
		goto q
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = hi
	if hi != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	mq = *(*int32)(unsafe.Add(a, uint32(A)+88))
	if mq == 0 {
		goto n
	}
	hj = m.G1
	Fn11894(m)
	a = m.M
	Fn11780(m, hj+11933, B, hj+1262)
	a = m.M
	goto n
a:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if a5 == 0 {
		goto r
	}
	hb = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < hb {
		goto r
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = hc
	if hc != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
r:
	A = d
	j = e
	B = f
	goto b
s:
	aF = bi
	bk = bj
t:
	switch aF {
	case 0:
		goto a4
	case 1:
		goto a5
	default:
	}
	iP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn11767(m, iP)
	a = m.M
	G = 0
	Fn11767(m, G)
	a = m.M
	iQ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn11767(m, iQ)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H
	if H == G {
		C = G
		g = G
		goto u
	}
	af = *(*int32)(unsafe.Add(a, uint32(H)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = af
	dL = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dL {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = dL + 1
a6:
	ag = *(*int32)(unsafe.Add(a, uint32(H)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ag
	if ag != 0 {
		goto a7
	}
	C = 0
	g = af
u:
	dN = 126
	iR = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[275])))
	I = Fn11895(m, iS)
	a = m.M
	if I == 0 {
		av = l1
		aO = G
		aP = dN
		goto v
	}
	iT = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[276])))
	iU = *(*int32)(unsafe.Add(a, uint32(I)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(iU)+72))
	if dP == 0 {
		goto a8
	}
	iV = m.T0[dP].(func(*base.Module, int32, int32) int32)(m, I, dO)
	a = m.M
	h = iV
a9:
	if h != 0 {
		goto ba
	}
	av = l1
	aO = I
	aP = dN
v:
	ju = *(*int32)(unsafe.Add(a, uint32(b)+44))
	jv = *(*int32)(unsafe.Add(a, uint32(b)+40))
	jw = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn11902(m, av, ju, jv, jw)
	a = m.M
	d = av
	e = aO
	f = aP
	goto a
k:
	hQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hR = m.G5
	if hQ == hR {
		goto K
	}
	cE = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[277])))
	bd = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[275])))
	hT = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, hS, bd, hT)
	a = m.M
	if ap == 0 {
		goto bb
	}
	cF = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cF {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = cF + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ap
	S = ap
bd:
	hX = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[276])))
	hY = *(*int32)(unsafe.Add(a, uint32(S)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(hY)+72))
	if cJ == 0 {
		goto be
	}
	hZ = m.T0[cJ].(func(*base.Module, int32, int32) int32)(m, S, cI)
	a = m.M
	T = hZ
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = T
	if T != 0 {
		goto bg
	}
	d = l1
	e = aD
	f = 94
	goto a
L:
	ct = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ct {
		goto M
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cu
	if cu != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
M:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cv
	if cs == cv {
		goto k
	}
	hH = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[278])))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+28))
	hI = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(hI)+72))
	if cx == 0 {
		goto bh
	}
	hJ = m.T0[cx].(func(*base.Module, int32, int32) int32)(m, bb, cw)
	a = m.M
	R = hJ
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = R
	if R != 0 {
		goto bj
	}
	A = l1
	j = 0
	B = 91
	goto b
a2:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	hF = *(*int32)(unsafe.Add(a, uint32(c)+40))
	hG = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hG
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hF
	if l2 != 0 {
		goto bk
	}
	bi = 2
	bj = ba
	goto s
a1:
	hn = m.G5
	if l2 == hn {
		goto bl
	}
	a8 = 0
	ch = 86
	if l2 == a8 {
		d = l1
		e = a8
		f = ch
		goto a
	}
	ho = m.G1
	hp = m.G10
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	m.Env.PyErr_SetString(m, hq, ho+79133)
	a = m.M
	d = l1
	e = a8
	f = ch
	goto a
bl:
	hr = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[279])))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	hs = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(hs)+76))
	if cj == 0 {
		goto bm
	}
	ht = m.G31
	hu = m.T0[cj].(func(*base.Module, int32, int32, int32) int32)(m, a9, ci, ht)
	a = m.M
	ck = hu
bn:
	aD = 0
	if aD <= ck {
		goto bo
	}
	d = l1
	e = aD
	f = 87
	goto a
bm:
	hv = m.G31
	hw = m.Env.PyObject_SetAttr(m, a9, ci, hv)
	a = m.M
	ck = hw
	goto bn
bo:
	cl = *(*int32)(unsafe.Add(a, uint32(c)+16))
	hx = m.G5
	if cl == hx {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q
	cm = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cm {
		cn = cl
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cm + 1
	hy = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cn = hy
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cn
	hz = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	t = m.Env.PyObject_VectorcallMethod(m, hA, b, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	co = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < co {
		goto N
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cp
	if cp != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	cq = 90
	if t == 0 {
		d = l1
		e = 0
		f = cq
		goto a
	}
	hB = m.G31
	if t == hB {
		goto O
	}
	hC = m.G30
	if t == hC {
		goto O
	}
	hD = m.G5
	if t != hD {
		goto bq
	}
O:
	hE = m.G31
	cs = base.B2i32(t == hE)
	goto L
bq:
	cr = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if 0 <= cr {
		cs = cr
		goto L
	}
	d = l1
	e = 0
	f = cq
	goto a
bk:
	bi = 1
	bj = ba
	goto s
bh:
	hK = m.Env.PyObject_GetAttr(m, bb, cw)
	a = m.M
	R = hK
	goto bi
bj:
	cy = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cy {
		goto P
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cz
	if cz != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	hL = m.G5
	if R != hL {
		goto k
	}
	hM = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[278])))
	cB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+28))
	hN = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(hN)+76))
	if cC == 0 {
		goto br
	}
	hO = m.T0[cC].(func(*base.Module, int32, int32, int32) int32)(m, bc, cA, cB)
	a = m.M
	cD = hO
bs:
	if 0 <= cD {
		goto k
	}
	d = l1
	e = 0
	f = 92
	goto a
br:
	hP = m.Env.PyObject_SetAttr(m, bc, cA, cB)
	a = m.M
	cD = hP
	goto bs
l:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aE
	h3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h4 = m.G5
	if h3 == h4 {
		goto e
	}
	h5 = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[281])))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+28))
	h6 = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(h6)+72))
	if cW == 0 {
		goto bt
	}
	h7 = m.T0[cW].(func(*base.Module, int32, int32) int32)(m, bg, cV)
	a = m.M
	n = h7
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	cX = 100
	if n == 0 {
		d = l1
		e = aD
		f = cX
		goto a
	}
	h9 = m.G31
	if n == h9 {
		goto Q
	}
	ia = m.G30
	if n == ia {
		goto Q
	}
	ib = m.G5
	if n != ib {
		goto bv
	}
Q:
	ic = m.G31
	c0 = base.B2i32(n == ic)
bw:
	c1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c1 {
		goto R
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c2
	if c2 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
R:
	if c0 != 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U
	c3 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < c3 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = c3 + 1
bx:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bh
	id = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	aq = m.Env.PyObject_VectorcallMethod(m, ie, b, int32(-2147483647), bh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aq
	c4 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < c4 {
		goto S
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = c5
	if c5 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	if aq != 0 {
		goto by
	}
	A = l1
	j = bh
	B = 113
	goto b
K:
	cS = m.G5
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < cT {
		aE = cS
		goto l
	}
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(cU))) = cT + 1
	aE = cU
	goto l
T:
	A = l1
	j = cR
	B = 94
	goto b
bb:
	cG = m.Env.PyErr_Occurred(m)
	a = m.M
	if cG == 0 {
		goto U
	}
	hU = m.G11
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	hW = m.Env.PyErr_GivenExceptionMatches(m, cG, hV)
	a = m.M
	if hW != 0 {
		goto bz
	}
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cH
	cR = cH
	goto T
U:
	be = Fn11823(m, bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = be
	if be != 0 {
		S = be
		goto bd
	}
	A = l1
	j = 0
	B = 94
	goto b
bz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto U
be:
	h0 = m.Env.PyObject_GetAttr(m, S, cI)
	a = m.M
	T = h0
	goto bf
bg:
	cK = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cK {
		goto V
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cL
	if cL != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
V:
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cM
	h1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cN = m.Env.PyObject_IsSubclass(m, h1, T)
	a = m.M
	if cN == -1 {
		cR = cM
		goto T
	}
	cO = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cO {
		goto W
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cP
	if cP != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
W:
	if cN == 0 {
		goto K
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cQ = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < cQ {
		aE = bf
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = cQ + 1
	h2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aE = h2
	goto l
e:
	ig = m.G5
	c8 = *(*int32)(unsafe.Add(a, uint32(ig)))
	if 1073741823 < c8 {
		goto bA
	}
	ih = m.G5
	*(*int32)(unsafe.Add(a, uint32(ih))) = c8 + 1
bA:
	ii = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ii
	bi = 0
	bj = i
	goto s
bt:
	h8 = m.Env.PyObject_GetAttr(m, bg, cV)
	a = m.M
	n = h8
	goto bu
bv:
	cY = 0
	cZ = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if cZ < cY {
		d = l1
		e = cY
		f = cX
		goto a
	}
	c0 = cZ
	goto bw
by:
	c6 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c6 {
		goto e
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = c7
	if c7 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	goto e
X:
	jQ = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[278])))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+28))
	jR = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(jR)+72))
	if e6 == 0 {
		goto bB
	}
	jS = m.T0[e6].(func(*base.Module, int32, int32) int32)(m, bU, e5)
	a = m.M
	X = jS
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = X
	if X != 0 {
		goto bD
	}
	d = l1
	e = ad
	f = 144
	goto a
Y:
	e2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < e2 {
		goto Z
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = e3
	if e3 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Z:
	e4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e4
	if e1 == e4 {
		goto X
	}
	jO = m.G23
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	aV = 0
	Fn11812(m, jP, aV, aV, aV)
	a = m.M
	d = l1
	e = aV
	f = bT
	goto a
aa:
	aF = 2
	bk = aH
	goto t
bE:
	aF = 0
	goto t
bF:
	jE = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[283])))
	if jF == 0 {
		goto X
	}
	jG = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[284])))
	bS = *(*int32)(unsafe.Add(a, uint32(c)+28))
	jH = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(jH)+72))
	if eZ == 0 {
		goto bG
	}
	jI = m.T0[eZ].(func(*base.Module, int32, int32) int32)(m, bS, eY)
	a = m.M
	q = jI
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	bT = 142
	if q == 0 {
		d = l1
		e = ad
		f = bT
		goto a
	}
	jK = m.G31
	if q == jK {
		goto ab
	}
	jL = m.G30
	if q == jL {
		goto ab
	}
	jM = m.G5
	if q != jM {
		goto bI
	}
ab:
	jN = m.G31
	e1 = base.B2i32(q == jN)
	goto Y
f:
	jy = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[285])))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+28))
	jz = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(jz)+76))
	if eV == 0 {
		goto bJ
	}
	jA = m.G5
	jB = m.T0[eV].(func(*base.Module, int32, int32, int32) int32)(m, bR, eU, jA)
	a = m.M
	eW = jB
bK:
	eX = 0
	if eX <= eW {
		goto bE
	}
	d = l1
	e = eX
	f = 140
	goto a
bL:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bt
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = dB
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aI == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dJ {
		goto w
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dK
	if dK != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto J
a5:
	Fn11767(m, bk)
	a = m.M
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bw
	iN = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn11767(m, iN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bw
	iO = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn11767(m, iO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bw
	goto f
a4:
	ij = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[284])))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ik = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	da = *(*int32)(unsafe.Add(a, uint32(ik)+72))
	if da == 0 {
		goto bM
	}
	il = m.T0[da].(func(*base.Module, int32, int32) int32)(m, bl, c9)
	a = m.M
	o = il
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	ad = 0
	db = 120
	if o == ad {
		d = l1
		e = ad
		f = db
		goto a
	}
	in = m.G31
	if o == in {
		goto ac
	}
	io = m.G30
	if o == io {
		goto ac
	}
	ip = m.G5
	if o != ip {
		goto bO
	}
ac:
	iq = m.G31
	dd = base.B2i32(o == iq)
bP:
	de = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < de {
		goto ad
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = df
	if df != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ad:
	if dd == 0 {
		goto bF
	}
	ir = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[285])))
	bm = *(*int32)(unsafe.Add(a, uint32(c)+28))
	is = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(is)+72))
	if dh == 0 {
		goto bQ
	}
	it = m.T0[dh].(func(*base.Module, int32, int32) int32)(m, bm, dg)
	a = m.M
	V = it
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V
	if V != 0 {
		goto bS
	}
	d = l1
	e = ad
	f = 121
	goto a
bM:
	im = m.Env.PyObject_GetAttr(m, bl, c9)
	a = m.M
	o = im
	goto bN
bQ:
	iu = m.Env.PyObject_GetAttr(m, bm, dg)
	a = m.M
	V = iu
	goto bR
bT:
	d = l1
	e = 0
	f = db
	goto a
bO:
	dc = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if dc < 0 {
		goto bT
	}
	dd = dc
	goto bP
bS:
	di = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < di {
		goto ae
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dj
	if dj != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	iv = m.G5
	if V != iv {
		goto af
	}
	iw = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[286])))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ix = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(ix)+72))
	if dl == 0 {
		goto bU
	}
	iy = m.T0[dl].(func(*base.Module, int32, int32) int32)(m, bn, dk)
	a = m.M
	k = iy
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k
	bo = 122
	if k != 0 {
		goto bW
	}
	d = l1
	e = 0
	f = bo
	goto a
af:
	iG = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bs = iG
bX:
	F = *(*int32)(unsafe.Add(a, uint32(bs)))
	if F == 0 {
		goto bY
	}
	iH = m.G5
	if F != iH {
		goto bZ
	}
bY:
	dy = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	if dy != 0 {
		bs = dy
		goto bX
	}
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ar
	dB = ar
	aH = ar
	bt = ar
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bt
	iJ = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[285])))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+28))
	iK = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(iK)+72))
	if dD == 0 {
		goto b1
	}
	iL = m.T0[dD].(func(*base.Module, int32, int32) int32)(m, bu, dC)
	a = m.M
	ae = iL
b2:
	if ae == 0 {
		goto aa
	}
	dE = Fn11899(m, l0, ae, b+60)
	a = m.M
	dF = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dF {
		goto ag
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dG
	if dG != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	if dE == 1 {
		goto bL
	}
	if dE != 0 {
		goto aa
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+60))
	dH = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < dH {
		goto ah
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = dI
	if dI != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	aF = 1
	bk = aH
	goto t
bU:
	iz = m.Env.PyObject_GetAttr(m, bn, dk)
	a = m.M
	k = iz
	goto bV
bW:
	dm = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dm {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dm + 1
b3:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dn
	iA = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	W = m.Env.PyObject_VectorcallMethod(m, iB, b, int32(-2147483647), dn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = W
	do = *(*int32)(unsafe.Add(a, uint32(k)))
	if do < 1073741824 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
x:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bq
	if W == bq {
		d = l1
		e = bq
		f = bo
		goto a
	}
	iC = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[285])))
	br = *(*int32)(unsafe.Add(a, uint32(c)+28))
	iD = *(*int32)(unsafe.Add(a, uint32(br)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(iD)+76))
	if dt == 0 {
		goto b5
	}
	iE = m.T0[dt].(func(*base.Module, int32, int32, int32) int32)(m, br, ds, W)
	a = m.M
	du = iE
b6:
	dv = 0
	if du < dv {
		d = l1
		e = dv
		f = bo
		goto a
	}
	dw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dw {
		goto ai
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dx
	if dx != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	goto af
b4:
	bp = do + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bp
	if bp == 0 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	dq = bp
b8:
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dr
	if dr != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto x
b7:
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	dp = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dp {
		goto x
	}
	dq = dp
	goto b8
b5:
	iF = m.Env.PyObject_SetAttr(m, br, ds, W)
	a = m.M
	du = iF
	goto b6
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = F
	dz = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dz {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = dz + 1
b9:
	aG = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aG
	dA = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dA {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = dA + 1
ca:
	iI = m.Env.PyException_GetTraceback(m, F)
	a = m.M
	dB = F
	aH = aG
	bt = iI
	goto b0
b1:
	iM = m.Env.PyObject_GetAttr(m, bu, dC)
	a = m.M
	ae = iM
	goto b2
a7:
	dM = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dM {
		C = ag
		g = af
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = dM + 1
	C = ag
	g = af
	goto u
m:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eC = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < eC {
		goto aj
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = eD
	if eD != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
aj:
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = eE
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aQ == eE {
		goto y
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eF {
		goto y
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eG
	if eG != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	eH = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eH {
		goto ak
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eI
	if eI != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ak:
	eJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eJ
	aR = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aR == eJ {
		goto z
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eK {
		goto z
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eL
	if eL != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
z:
	eM = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aS = *(*int32)(unsafe.Add(a, uint32(eM)))
	jx = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(eM))) = jx
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eN
	aT = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aS == eN {
		goto A
	}
	eO = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eO {
		goto A
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eP
	if eP != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
A:
	if aU == 0 {
		goto B
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eQ {
		goto B
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eR
	if eR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
B:
	if aT == 0 {
		goto f
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eS {
		goto f
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eT
	if eT != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	goto f
cb:
	eA = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eA {
		goto m
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eB
	if eB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	goto m
a8:
	iW = m.Env.PyObject_GetAttr(m, I, dO)
	a = m.M
	h = iW
	goto a9
ba:
	dQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dQ {
		goto al
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dR
	if dR != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
al:
	if g == h {
		aK = 1
		goto C
	}
	iX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	iY = *(*int32)(unsafe.Add(a, uint32(iX)+84))
	if -1 < iY {
		goto D
	}
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if iZ&64 == 0 {
		goto D
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(i0)+84))
	if -1 < dS {
		goto am
	}
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if i1&64 == 0 {
		goto am
	}
	dT = 1
	if g == h {
		as = dT
		goto g
	}
	bx = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if bx == 0 {
		goto cc
	}
	dU = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	if 1 <= dU {
		goto cd
	}
	dY = 0
ce:
	aK = dY
C:
	d6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < d6 {
		goto an
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = d7
	if d7 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
an:
	if H == 0 {
		goto ao
	}
	ja = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if ja == C {
		goto ao
	}
	jb = m.Env.PyException_SetTraceback(m, H, C)
	a = m.M
ao:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = H
	if aL == 0 {
		goto E
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < d8 {
		goto E
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = d9
	if d9 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
E:
	if g == 0 {
		goto F
	}
	ea = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ea {
		goto F
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eb
	if eb != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	if C == 0 {
		goto G
	}
	ec = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ec {
		goto G
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ed
	if ed != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
G:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aM
	if aK != 0 {
		goto cf
	}
	av = l1
	aO = aM
	aP = 125
	goto v
D:
	i9 = m.Env.PyErr_GivenExceptionMatches(m, g, h)
	a = m.M
	aK = i9
	goto C
am:
	if dS&67108864 == 0 {
		goto D
	}
	bB = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 1 <= bB {
		goto cg
	}
	bH = 0
ap:
	aK = bH
	goto C
g:
	dY = as
	goto ce
cc:
	bA = g
ch:
	if bA == 0 {
		goto ci
	}
	dX = *(*int32)(unsafe.Add(a, uint32(bA)+128))
	if dX != h {
		bA = dX
		goto ch
	}
	as = dT
	goto g
cd:
	by = bx + 16
	bz = dU + -1
cj:
	dV = *(*int32)(unsafe.Add(a, uint32(by)))
	dW = base.B2i32(dV == h)
	if dV == h {
		as = dW
		goto g
	}
	if bz != 0 {
		by = by + 4
		bz = bz + -1
		goto cj
	}
	as = dW
	goto g
ci:
	i2 = m.G14
	as = base.B2i32(h == i2)
	goto g
cg:
	bC = h + 16
	dZ = bB
ck:
	i3 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if g == i3 {
		goto cl
	}
	d0 = dZ + -1
	if d0 != 0 {
		bC = bC + 4
		dZ = d0
		goto ck
	}
	bD = 0
cm:
	ah = *(*int32)(unsafe.Add(a, uint32(h+16+bD<<2)))
	i4 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)+84))
	if -1 < i5 {
		goto h
	}
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+87)))
	if i6&64 == 0 {
		goto h
	}
	aJ = 1
	if g == ah {
		at = aJ
		goto i
	}
	bE = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if bE == 0 {
		goto cn
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	if d1 < 1 {
		goto h
	}
	bF = bE + 16
	d2 = d1
co:
	i7 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if i7 == ah {
		at = aJ
		goto i
	}
	d3 = d2 + -1
	if d3 == 0 {
		goto h
	}
	bF = bF + 4
	d2 = d3
	goto co
cl:
	bH = 1
	goto ap
i:
	bH = at
	goto ap
cp:
	at = 0
	goto i
h:
	d5 = bD + 1
	if d5 != bB {
		bD = d5
		goto cm
	}
	goto cp
cn:
	bG = g
cq:
	if bG == 0 {
		goto cr
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(bG)+128))
	if d4 != ah {
		bG = d4
		goto cq
	}
	at = aJ
	goto i
cr:
	i8 = m.G14
	if ah == i8 {
		at = aJ
		goto i
	}
	goto h
cf:
	ee = m.G1
	Fn11780(m, ee+11904, 125, ee+1262)
	a = m.M
	Fn11896(m, l1, b+56, b+48, b+52)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ef = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ef {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ef + 1
cs:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	eg = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eg {
		eh = D
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = eg + 1
	jc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eh = jc
ct:
	bI = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < ei {
		goto aq
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = ej
	if ej != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
aq:
	jd = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[281])))
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	je = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	el = *(*int32)(unsafe.Add(a, uint32(je)+72))
	if el == 0 {
		goto cu
	}
	jf = m.T0[el].(func(*base.Module, int32, int32) int32)(m, bJ, ek)
	a = m.M
	p = jf
cv:
	em = 128
	if p != 0 {
		goto cw
	}
	bN = 0
	bO = em
ar:
	au = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aj
	Fn11767(m, bN)
	a = m.M
	Fn11901(m, au, b+20, b+16, b+12)
	a = m.M
	Fn11896(m, au, b+32, b+28, b+24)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ey = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < ey {
		goto as
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = ez
	if ez != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
as:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = J
	jo = *(*int32)(unsafe.Add(a, uint32(b)+20))
	jp = *(*int32)(unsafe.Add(a, uint32(b)+16))
	jq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn11902(m, au, jo, jp, jq)
	a = m.M
	jr = *(*int32)(unsafe.Add(a, uint32(b)+32))
	js = *(*int32)(unsafe.Add(a, uint32(b)+28))
	jt = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn11807(m, au, jr, js, jt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J
	av = au
	aO = J
	aP = bO
	goto v
cu:
	jg = m.Env.PyObject_GetAttr(m, bJ, ek)
	a = m.M
	p = jg
	goto cv
cw:
	jh = m.G31
	if p == jh {
		goto at
	}
	ji = m.G30
	if p == ji {
		goto at
	}
	jj = m.G5
	if p != jj {
		goto cx
	}
at:
	jk = m.G31
	eo = base.B2i32(p == jk)
cy:
	ep = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ep {
		goto au
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eq
	if eq != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
au:
	if eo != 0 {
		goto m
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	er = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < er {
		es = bK
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = er + 1
	jl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	es = jl
cz:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = es
	et = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < et {
		goto av
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = eu
	if eu != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
av:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ev = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ev {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = ev + 1
cA:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bM
	jm = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	aN = m.Env.PyObject_VectorcallMethod(m, jn, b, int32(-2147483647), bM)
	a = m.M
	ew = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ew {
		goto aw
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ex
	if ex != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aw:
	if aN != 0 {
		goto cb
	}
	bN = bM
	bO = 138
	goto ar
cx:
	en = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if en < 0 {
		bN = p
		bO = em
		goto ar
	}
	eo = en
	goto cy
bJ:
	jC = m.G5
	jD = m.Env.PyObject_SetAttr(m, bR, eU, jC)
	a = m.M
	eW = jD
	goto bK
bG:
	jJ = m.Env.PyObject_GetAttr(m, bS, eY)
	a = m.M
	q = jJ
	goto bH
bI:
	e0 = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if 0 <= e0 {
		e1 = e0
		goto Y
	}
	d = l1
	e = 0
	f = bT
	goto a
bB:
	jT = m.Env.PyObject_GetAttr(m, bU, e5)
	a = m.M
	X = jT
	goto bC
bD:
	e7 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < e7 {
		goto ax
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = e8
	if e8 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ax:
	jU = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(c)+28))
	jV = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(jV)+72))
	if X == jU {
		goto cB
	}
	jW = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[278])))
	if aW == 0 {
		goto cC
	}
	jX = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, aw, e9)
	a = m.M
	ak = jX
cD:
	if ak == 0 {
		goto H
	}
	bV = 0
	Fn11812(m, ak, bV, bV, bV)
	a = m.M
	fa = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fa {
		goto H
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fb
	if fb != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
H:
	ax = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ay
	jZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn11767(m, jZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ay
	Fn11767(m, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ay
	j0 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn11767(m, j0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ay
	Fn11901(m, ax, b+12, b+16, b+20)
	a = m.M
	Fn11896(m, ax, b+36, b+40, b+44)
	a = m.M
	j1 = m.G5
	fc = *(*int32)(unsafe.Add(a, uint32(j1)))
	if 1073741823 < fc {
		goto cE
	}
	j2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(j2))) = fc + 1
cE:
	bW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	j3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j3
	fd = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < fd {
		goto ay
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = fe
	if fe != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
ay:
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	j6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn11902(m, ax, j4, j5, j6)
	a = m.M
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	j8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	j9 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn11807(m, ax, j7, j8, j9)
	a = m.M
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Y
	d = ax
	e = Y
	f = 146
	goto a
cB:
	ka = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[288])))
	if aW == 0 {
		goto cF
	}
	kb = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, aw, ff)
	a = m.M
	r = kb
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	fg = 150
	if r == 0 {
		d = l1
		e = ad
		f = fg
		goto a
	}
	kd = m.G31
	if r == kd {
		goto az
	}
	ke = m.G30
	if r == ke {
		goto az
	}
	kf = m.G5
	if r != kf {
		goto cH
	}
az:
	kg = m.G31
	fj = base.B2i32(r == kg)
cI:
	fk = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fk {
		goto aA
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fl
	if fl != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aA:
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fm
	if fj == fm {
		goto c
	}
	kh = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[289])))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ki = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(ki)+72))
	if fo == 0 {
		goto cJ
	}
	kj = m.T0[fo].(func(*base.Module, int32, int32) int32)(m, bX, fn)
	a = m.M
	u = kj
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	fp = 152
	if u != 0 {
		goto cL
	}
	A = l1
	j = 0
	B = fp
	goto b
cC:
	jY = m.Env.PyObject_GetAttr(m, aw, e9)
	a = m.M
	ak = jY
	goto cD
cF:
	kc = m.Env.PyObject_GetAttr(m, aw, ff)
	a = m.M
	r = kc
	goto cG
cH:
	fh = 0
	fi = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if fi < fh {
		d = l1
		e = fh
		f = fg
		goto a
	}
	fj = fi
	goto cI
c:
	kx = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ky = m.G5
	if kx == ky {
		goto aB
	}
	kz = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[290])))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	kA = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(kA)+72))
	if fI == 0 {
		goto cM
	}
	kB = m.T0[fI].(func(*base.Module, int32, int32) int32)(m, b0, fH)
	a = m.M
	l = kB
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	fJ = 163
	if l == 0 {
		fR = fJ
		goto cO
	}
	kD = m.G31
	if l == kD {
		goto aC
	}
	kE = m.G30
	if l == kE {
		goto aC
	}
	kF = m.G5
	if l != kF {
		goto cP
	}
aC:
	kG = m.G31
	fL = base.B2i32(l == kG)
cQ:
	fM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fM {
		goto aD
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fN
	if fN != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	if fL != 0 {
		goto aB
	}
	kH = *(*int32)(unsafe.Add(a, uint32(c)+24))
	K = 0
	Fn11812(m, kH, K, K, K)
	a = m.M
	aZ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = K
	kI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn11767(m, kI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	Fn11767(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	kJ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn11767(m, kJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K
	Fn11901(m, aZ, b+44, b+40, b+36)
	a = m.M
	Fn11896(m, aZ, b+20, b+16, b+12)
	a = m.M
	kK = m.G5
	fO = *(*int32)(unsafe.Add(a, uint32(kK)))
	if 1073741823 < fO {
		goto cR
	}
	kL = m.G5
	*(*int32)(unsafe.Add(a, uint32(kL))) = fO + 1
cR:
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	kM = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = kM
	fP = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < fP {
		goto aE
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = fQ
	if fQ != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
aE:
	kN = *(*int32)(unsafe.Add(a, uint32(b)+44))
	kO = *(*int32)(unsafe.Add(a, uint32(b)+40))
	kP = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn11902(m, aZ, kN, kO, kP)
	a = m.M
	kQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	kR = *(*int32)(unsafe.Add(a, uint32(b)+16))
	kS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn11807(m, aZ, kQ, kR, kS)
	a = m.M
	fR = 165
cO:
	fS = fR
	fT = 0
cS:
	az = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = E
	kT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn11767(m, kT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	Fn11767(m, fT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	kU = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn11767(m, kU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = E
	Fn11901(m, az, b+12, b+16, b+20)
	a = m.M
	Fn11896(m, az, b+36, b+40, b+44)
	a = m.M
	kV = m.G5
	fU = *(*int32)(unsafe.Add(a, uint32(kV)))
	if 1073741823 < fU {
		goto cT
	}
	kW = m.G5
	*(*int32)(unsafe.Add(a, uint32(kW))) = fU + 1
cT:
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	kX = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = kX
	fV = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < fV {
		goto aF
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = fW
	if fW != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
aF:
	kY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	kZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	k0 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn11902(m, az, kY, kZ, k0)
	a = m.M
	k1 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	k2 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	k3 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn11807(m, az, k1, k2, k3)
	a = m.M
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Z
	d = az
	e = Z
	f = fS
	goto a
cJ:
	kk = m.Env.PyObject_GetAttr(m, bX, fn)
	a = m.M
	u = kk
	goto cK
cL:
	fq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fq {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = fq + 1
cU:
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	kl = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[291])))
	al = m.Env.PyObject_VectorcallMethod(m, km, b, int32(-2147483647), aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = al
	Fn11767(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aX
	fr = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fr {
		goto aG
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fs
	if fs != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aG:
	ft = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ft
	if al == ft {
		A = l1
		j = aX
		B = fp
		goto b
	}
	fu = 0
	kn = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[292])))
	fv = Fn11905(m, al, ko)
	a = m.M
	if !(fu <= fv) {
		d = l1
		e = fu
		f = 152
		goto a
	}
	fw = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fw {
		goto aH
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fx
	if fx != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aH:
	fy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fy
	if fv == fy {
		goto cV
	}
	kp = m.G5
	fz = *(*int32)(unsafe.Add(a, uint32(kp)))
	if 1073741823 < fz {
		goto cW
	}
	kq = m.G5
	*(*int32)(unsafe.Add(a, uint32(kq))) = fz + 1
cW:
	bY = *(*int32)(unsafe.Add(a, uint32(c)+24))
	kr = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = kr
	fA = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < fA {
		goto c
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = fB
	if fB == 0 {
		fG = bY
		goto aI
	}
	goto c
aI:
	m.Env.X_Py_Dealloc(m, fG)
	a = m.M
	goto c
cV:
	ks = *(*int32)(unsafe.Add(a, uint32(c)+24))
	kt = m.G5
	if ks != kt {
		goto c
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fC = *(*int32)(unsafe.Add(a, uint32(bZ)))
	ku = m.G5
	if 1073741823 < fC {
		fD = bZ
		aY = ku
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = fC + 1
	kv = *(*int32)(unsafe.Add(a, uint32(c)+20))
	kw = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fD = kv
	aY = kw
cX:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fE {
		goto c
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fF
	if fF != 0 {
		goto c
	}
	fG = aY
	goto aI
aB:
	k4 = m.G5
	fX = *(*int32)(unsafe.Add(a, uint32(k4)))
	if 1073741823 < fX {
		goto cY
	}
	k5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(k5))) = fX + 1
cY:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	k6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = k6
	fY = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < fY {
		goto aJ
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = fZ
	if fZ != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
aJ:
	k7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k8 = m.G5
	if k7 == k8 {
		goto j
	}
	k9 = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[275])))
	L = Fn11895(m, la)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	if L != 0 {
		goto cZ
	}
	d = l1
	e = 0
	f = 171
	goto a
cM:
	kC = m.Env.PyObject_GetAttr(m, b0, fH)
	a = m.M
	l = kC
	goto cN
cP:
	fK = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if fK < 0 {
		fS = fJ
		fT = l
		goto cS
	}
	fL = fK
	goto cQ
j:
	lm = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[290])))
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ln = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(ln)+72))
	if gd == 0 {
		goto c0
	}
	lo = m.T0[gd].(func(*base.Module, int32, int32) int32)(m, b5, gc)
	a = m.M
	s = lo
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	if s != 0 {
		goto c2
	}
	A = l1
	j = 0
	B = 174
	goto b
cZ:
	lb = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[276])))
	lc = *(*int32)(unsafe.Add(a, uint32(L)+4))
	f1 = *(*int32)(unsafe.Add(a, uint32(lc)+72))
	if f1 == 0 {
		goto c3
	}
	ld = m.T0[f1].(func(*base.Module, int32, int32) int32)(m, L, f0)
	a = m.M
	aa = ld
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aa
	if aa != 0 {
		goto c5
	}
	A = l1
	j = 0
	B = 171
	goto b
c3:
	le = m.Env.PyObject_GetAttr(m, L, f0)
	a = m.M
	aa = le
	goto c4
c5:
	f2 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < f2 {
		goto aK
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = f3
	if f3 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aK:
	f4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f4
	lf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f5 = m.Env.PyObject_IsSubclass(m, lf, aa)
	a = m.M
	if f5 == -1 {
		d = l1
		e = f4
		f = 171
		goto a
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < f6 {
		goto aL
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = f7
	if f7 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aL:
	if f5 != 0 {
		goto j
	}
	lg = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[290])))
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	lh = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	f9 = *(*int32)(unsafe.Add(a, uint32(lh)+72))
	if f9 == 0 {
		goto c6
	}
	li = m.T0[f9].(func(*base.Module, int32, int32) int32)(m, b4, f8)
	a = m.M
	ab = li
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	if ab != 0 {
		goto c8
	}
	A = l1
	j = 0
	B = 172
	goto b
c6:
	lj = m.Env.PyObject_GetAttr(m, b4, f8)
	a = m.M
	ab = lj
	goto c7
c8:
	lk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ll = Fn11906(m, ab, lk)
	a = m.M
	if ll == -1 {
		d = l1
		e = 0
		f = 172
		goto a
	}
	ga = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ga {
		goto j
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gb
	if gb != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto j
c0:
	lp = m.Env.PyObject_GetAttr(m, b5, gc)
	a = m.M
	s = lp
	goto c1
c2:
	lq = m.G31
	if s == lq {
		goto aM
	}
	lr = m.G30
	if s == lr {
		goto aM
	}
	ls = m.G5
	if s != ls {
		goto c9
	}
aM:
	lt = m.G31
	gg = base.B2i32(s == lt)
da:
	gh = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gh {
		goto aN
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gi
	if gi != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aN:
	gj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gj
	if gg == gj {
		goto db
	}
	lu = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[289])))
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	lv = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	gl = *(*int32)(unsafe.Add(a, uint32(lv)+72))
	if gl == 0 {
		goto dc
	}
	lw = m.T0[gl].(func(*base.Module, int32, int32) int32)(m, b6, gk)
	a = m.M
	v = lw
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v
	b7 = 178
	if v != 0 {
		goto de
	}
	d = l1
	e = 0
	f = b7
	goto a
c9:
	ge = 0
	gf = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if ge <= gf {
		gg = gf
		goto da
	}
	d = l1
	e = ge
	f = 174
	goto a
db:
	mm = m.G31
	mn = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ha = *(*int32)(unsafe.Add(a, uint32(mm)))
	if 1073741823 < ha {
		goto df
	}
	mo = m.G31
	*(*int32)(unsafe.Add(a, uint32(mo))) = ha + 1
df:
	mp = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = mp
	Fn11767(m, mn)
	a = m.M
	goto n
dc:
	lx = m.Env.PyObject_GetAttr(m, b6, gk)
	a = m.M
	v = lx
	goto dd
de:
	gm = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gm {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = gm + 1
dg:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	ly = m.G1
	lz = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[293])))
	w = m.Env.PyObject_VectorcallMethod(m, lz, b, int32(-2147483647), a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	Fn11767(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a0
	gn = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gn {
		goto aO
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gp
	if gp != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aO:
	gq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gq
	if w == gq {
		d = l1
		e = a0
		f = b7
		goto a
	}
	lA = m.G31
	if w == lA {
		goto aP
	}
	lB = m.G30
	if w == lB {
		goto aP
	}
	lC = m.G5
	if w != lC {
		goto dh
	}
aP:
	lD = m.G31
	gt = base.B2i32(w == lD)
di:
	gu = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gu {
		goto aQ
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gv
	if gv != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aQ:
	gw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gw
	if gt == gw {
		goto aR
	}
	lE = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[289])))
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	lF = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	gy = *(*int32)(unsafe.Add(a, uint32(lF)+72))
	if gy == 0 {
		goto dj
	}
	lG = m.T0[gy].(func(*base.Module, int32, int32) int32)(m, b8, gx)
	a = m.M
	x = lG
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	gz = 179
	if x != 0 {
		goto dl
	}
	d = l1
	e = 0
	f = gz
	goto a
dh:
	gr = 0
	gs = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if gs < gr {
		d = l1
		e = gr
		f = b7
		goto a
	}
	gt = gs
	goto di
aR:
	gQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	lQ = m.G5
	if gQ == lQ {
		goto I
	}
	gR = 0
	lR = m.G29
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	lT = m.Env.PyObject_IsSubclass(m, gQ, lS)
	a = m.M
	switch lT + 1 {
	case 0:
		O = gR
		P = 190
		goto d
	case 1:
		goto I
	default:
	}
	lU = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[290])))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+28))
	lV = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(lV)+72))
	if gT == 0 {
		goto dm
	}
	lW = m.T0[gT].(func(*base.Module, int32, int32) int32)(m, ca, gS)
	a = m.M
	N = lW
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = N
	gU = 191
	if N == 0 {
		O = gR
		P = gU
		goto d
	}
	gV = m.Env.PyObject_Size(m, N)
	a = m.M
	if gV != -1 {
		goto do
	}
	O = N
	P = gU
d:
	aC = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z
	Fn11767(m, z)
	a = m.M
	Fn11767(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	mb = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn11767(m, mb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	mc = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn11767(m, mc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z
	Fn11901(m, aC, b+44, b+40, b+36)
	a = m.M
	Fn11896(m, aC, b+20, b+16, b+12)
	a = m.M
	md = m.G5
	g7 = *(*int32)(unsafe.Add(a, uint32(md)))
	if 1073741823 < g7 {
		goto dp
	}
	me = m.G5
	*(*int32)(unsafe.Add(a, uint32(me))) = g7 + 1
dp:
	cg = *(*int32)(unsafe.Add(a, uint32(c)+16))
	mf = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = mf
	g8 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < g8 {
		goto aS
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = g9
	if g9 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
aS:
	mg = *(*int32)(unsafe.Add(a, uint32(b)+44))
	mh = *(*int32)(unsafe.Add(a, uint32(b)+40))
	mi = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn11902(m, aC, mg, mh, mi)
	a = m.M
	mj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	mk = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ml = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn11807(m, aC, mj, mk, ml)
	a = m.M
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ac
	d = aC
	e = ac
	f = P
	goto a
dj:
	lH = m.Env.PyObject_GetAttr(m, b8, gx)
	a = m.M
	x = lH
	goto dk
dl:
	gA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gA {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = gA + 1
dq:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	lI = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[291])))
	aA = m.Env.PyObject_VectorcallMethod(m, lJ, b, int32(-2147483647), a1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aA
	Fn11767(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a1
	gB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gB {
		goto aT
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gC
	if gC != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aT:
	gD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gD
	if aA == gD {
		d = l1
		e = a1
		f = gz
		goto a
	}
	gE = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gE {
		goto aU
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = gF
	if gF != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aU:
	gG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gG
	lK = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[289])))
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	lL = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(lL)+72))
	if gI == gG {
		goto dr
	}
	lM = m.T0[gI].(func(*base.Module, int32, int32) int32)(m, b9, gH)
	a = m.M
	y = lM
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y
	gJ = 180
	if y != 0 {
		goto dt
	}
	d = l1
	e = 0
	f = gJ
	goto a
dr:
	lN = m.Env.PyObject_GetAttr(m, b9, gH)
	a = m.M
	y = lN
	goto ds
dt:
	gK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gK {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = gK + 1
du:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	lO = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[294])))
	aB = m.Env.PyObject_VectorcallMethod(m, lP, b, int32(-2147483647), a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aB
	Fn11767(m, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a2
	gL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gL {
		goto aV
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gM
	if gM != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aV:
	gN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gN
	if aB == gN {
		d = l1
		e = a2
		f = gJ
		goto a
	}
	gO = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gO {
		goto aW
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = gP
	if gP != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	goto aR
I:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a3
	lZ = m.G1
	l3 = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[295])))
	am = Fn11895(m, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = am
	cc = 195
	if am == a3 {
		O = a3
		P = cc
		goto d
	}
	l4 = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[290])))
	cd = *(*int32)(unsafe.Add(a, uint32(c)+28))
	l5 = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	g0 = *(*int32)(unsafe.Add(a, uint32(l5)+72))
	if g0 == 0 {
		goto dv
	}
	l6 = m.T0[g0].(func(*base.Module, int32, int32) int32)(m, cd, gZ)
	a = m.M
	an = l6
dw:
	if an != 0 {
		goto dx
	}
	O = a3
	P = 197
	goto d
dm:
	lX = m.Env.PyObject_GetAttr(m, ca, gS)
	a = m.M
	N = lX
	goto dn
do:
	gW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gW {
		goto aX
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gX
	if gX != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aX:
	gY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gY
	if gV != 1 {
		goto I
	}
	lY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cb = 0
	Fn11812(m, lY, cb, cb, cb)
	a = m.M
	O = gY
	P = 193
	goto d
dv:
	l7 = m.Env.PyObject_GetAttr(m, cd, gZ)
	a = m.M
	an = l7
	goto dw
dx:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = a4
	l8 = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l9
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an
	ao = Fn11806(m, am, b+4, -2147483646, a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ao
	Fn11767(m, a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a4
	g1 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < g1 {
		goto aY
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = g2
	if g2 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aY:
	g3 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < g3 {
		goto aZ
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = g4
	if g4 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aZ:
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ce
	if ao == ce {
		O = ce
		P = cc
		goto d
	}
	cf = 0
	ma = m.G5
	Fn11812(m, ao, cf, cf, ma)
	a = m.M
	g5 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < g5 {
		goto a0
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = g6
	if g6 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	O = cf
	P = cc
	goto d
}
func Fn13066(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	a = Fn13067(m)
	return a
}
func Fn14369(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var hW, b, bP, hX, aN, cQ, bQ, cR, bR, cS, bS, cT, bT, cU, bU, hY int32
	var hZ, bV, cV, bW, cW, bX, cX, bY, cY, aO, h0, h1, h2, bZ, h3, h4 int32
	var cZ, c0, b0, c1, b1, h5, c2, c3, b2, U, V, h6, h7, h8, h9, c4 int32
	var c5, aP, s, l, y, n, c6, ia, W, ib, b3, F, ic, c7, aj, c8 int32
	var aQ, c9, id, b4, X, O, ie, da, ig, db, ih, ii, G, dc, dd, ak int32
	var de, df, dg, dh, di, ij, ik, il, im, al, b5, dj, dk, Y, dl, z int32
	var am, in, dm, dn, b6, do, an, dp, b7, io, ip, iq, ir, is, dq, it int32
	var iu, iv, aR, dr, ds, dt, iw, du, ix, iy, iz, dv, iA, iB, aS, aT int32
	var dw, dx, dy, dz, ao, dA, Z, dB, dC, b8, dD, dE, dF, dG, iC, iD int32
	var dH, iE, dI, iF, c, A, iG, b9, H, iH, dJ, ap, dK, aU, dL, iI int32
	var P, f, h, iJ, dM, iK, dN, iL, iM, r, dO, iN, iO, aV, dP, ca int32
	var dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, cb, iP int32
	var iQ, iR, iS, aq, cc, d4, d5, aa, d6, B, ar, iT, aW, aX, iU, aY int32
	var Q, I, iV, d7, iW, iX, iY, iZ, i0, cd, d8, ce, d9, i1, ea, cf int32
	var eb, i2, i3, cg, i4, ch, aZ, i5, R, J, i6, ec, i7, i8, i9, ja int32
	var jb, ci, ed, cj, ee, jc, ef, ck, eg, jd, je, cl, jf, cm, eh, jg int32
	var K, t, jh, ei, ji, jj, jk, jl, jm, ej, cn, ek, co, cp, el, em int32
	var cq, en, jn, as, eo, jo, cr, ep, g, eq, jp, jq, jr, cs, js, jt int32
	var er, ju, ct, es, et, cu, eu, ev, ew, jv, cv, ex, jw, ey, ez, cw int32
	var eA, at, eB, cx, eC, eD, jx, eE, jy, eF, a0, eG, eH, jz, jA, jB int32
	var jC, jD, jE, eI, d, eJ, jF, jG, eK, jH, cy, eL, eM, cz, eN, eO int32
	var eP, jI, cA, a1, cB, eQ, cC, eR, jJ, eS, cD, eT, jK, au, eU, eV int32
	var jL, eW, jM, eX, jN, jO, eY, jP, eZ, jQ, cE, e0, e1, cF, e2, e3 int32
	var e4, e5, a2, jR, ab, jS, a3, e6, e7, e8, e9, fa, fb, cG, S, av int32
	var fc, C, cH, jT, fd, fe, cI, ff, aw, fg, cJ, jU, fh, ac, ad, cK int32
	var fi, fj, fk, a4, fl, fm, fn, fo, fp, fq, ae, a5, a6, jV, jW, a7 int32
	var fr, fs, ft, fu, a8, a9, ba, bb, bc, bd, fv, fw, ax, ay, az, aA int32
	var aB, aC, aD, af, L, fx, be, fy, fz, fA, fB, fC, fD, bf, fE, jX int32
	var fF, fG, jY, fH, jZ, fI, D, fJ, j0, j1, T, fK, cL, fL, fM, cM int32
	var fN, fO, fP, cN, fQ, fR, fS, fT, e, o, fU, fV, bg, fW, fX, fY int32
	var fZ, f0, f1, f2, u, v, bh, j2, f3, j3, f4, j4, j5, p, f5, f6 int32
	var j6, j7, aE, f7, cO, f8, f9, ga, gb, gc, gd, ge, bi, gf, gg, gh int32
	var gi, gj, gk, gl, ag, bj, bk, j8, j9, bl, gm, gn, gp, gq, gr, gs int32
	var ah, gt, bm, gu, gv, gw, gx, gy, gz, bn, gA, gB, gC, bo, gD, gE int32
	var gF, bp, gG, gH, bq, gI, w, x, br, ka, gJ, kb, gK, kc, kd, q int32
	var gL, gM, ke, kf, aF, gN, cP, gO, gP, gQ, gR, gS, gT, gU, bs, gV int32
	var gW, gX, gY, gZ, g0, g1, ai, bt, bu, kg, kh, bv, g2, g3, g4, g5 int32
	var g6, g7, g8, g9, bw, ha, hb, hc, hd, he, hf, bx, hg, hh, hi, by int32
	var hj, hk, hl, bz, bA, hm, hn, aG, bB, aH, ho, bC, hp, hq, hr, hs int32
	var ht, hu, i, j, bD, hv, hw, aI, aJ, bE, hx, hy, bF, hz, hA, hB int32
	var E, N, k, hC, hD, bG, hE, hF, bH, hG, hH, bI, hI, hJ, bJ, hK int32
	var hL, aK, bK, ki, kj, kk, bL, hM, hN, bM, hO, hP, bN, hQ, hR, bO int32
	var hS, hT, hU, aL, aM int32
	var hV, kl, km int64
	_, _, _, _, _, _, _ = h2, is, jS, jW, j9, kh, kk
	hW = m.G0
	b = hW - 176
	m.G0 = b
	hV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hV
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hV
	bP = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = hX
	kl = *(*int64)(unsafe.Add(a, uint32(bP)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(bP)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = km
	if l3 == 0 {
		goto aB
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aN < 0 {
		goto h
	}
	if aN == 0 {
		goto aB
	}
	cQ = l1 + l2<<2
	switch l2 {
	case 0:
		goto bj
	case 1:
		goto aC
	case 2:
		goto aD
	case 3:
		goto aE
	case 4:
		goto bk
	default:
	}
bl:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	aO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aO + 99865
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aO + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aO + 30796
	h0 = m.G10
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	h2 = m.Env.PyErr_Format(m, h1, aO+124823, b+16)
	a = m.M
i:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bM == 0 {
		goto v
	}
	hO = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hO {
		goto v
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hP
	if hP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
v:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bN == 0 {
		goto w
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < hQ {
		goto w
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = hR
	if hR != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
w:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bO == 0 {
		goto x
	}
	hS = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hS {
		goto x
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = hT
	if hT != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
x:
	hU = m.G1
	Fn14065(m, hU+99298, 207, hU+2827)
	a = m.M
	aL = 0
	aM = b
j:
	m.G0 = aM + 176
	return aL
h:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bL == 0 {
		goto i
	}
	hM = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < hM {
		goto i
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = hN
	if hN != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
	goto i
c:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 4
	bK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bK + 99865
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bK + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bK + 30796
	ki = m.G10
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	kk = m.Env.PyErr_Format(m, kj, bK+124823, b+48)
	a = m.M
	goto h
bm:
	aK = V + 2
	goto c
bn:
	aK = V + 3
	goto c
k:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+124))
	s = *(*int32)(unsafe.Add(a, uint32(b)+116))
	l = *(*int32)(unsafe.Add(a, uint32(b)+112))
	y = *(*int32)(unsafe.Add(a, uint32(b)+120))
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = n
	c6 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c6 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = c6 + 1
bo:
	ia = m.G5
	if s != ia {
		goto bp
	}
	W = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ib = *(*int32)(unsafe.Add(a, uint32(W)+92))
	b3 = ib
bq:
	F = *(*int32)(unsafe.Add(a, uint32(b3)))
	if F == 0 {
		goto br
	}
	ic = m.G5
	if F != ic {
		goto bs
	}
br:
	c7 = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	if c7 != 0 {
		b3 = c7
		goto bq
	}
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aj
	b4 = aj
	X = aj
	O = aj
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = O
	ie = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[300])))
	ig = *(*int32)(unsafe.Add(a, uint32(l)+4))
	db = *(*int32)(unsafe.Add(a, uint32(ig)+72))
	if db == 0 {
		goto bu
	}
	ih = m.T0[db].(func(*base.Module, int32, int32) int32)(m, l, da)
	a = m.M
	G = ih
bv:
	if G == 0 {
		goto aF
	}
	dc = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+112))
	if dd == 0 {
		goto bw
	}
	ak = m.T0[dd].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	if ak != 0 {
		goto bx
	}
	Fn14366(m)
	a = m.M
aF:
	Fn14020(m, G)
	a = m.M
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dq
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dq
	it = m.G22
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	iv = Fn14367(m, W, iu)
	a = m.M
	if iv != 0 {
		goto by
	}
	aH = 210
bz:
	ho = *(*int32)(unsafe.Add(a, uint32(W)+92))
	bC = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = b4
	if bC == 0 {
		goto y
	}
	hp = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < hp {
		goto y
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = hq
	if hq != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
y:
	if X == 0 {
		goto z
	}
	hr = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hr {
		goto z
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hs
	if hs != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
z:
	if O == 0 {
		i = y
		j = aH
		goto b
	}
	ht = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ht {
		i = y
		j = aH
		goto b
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = hu
	if hu != 0 {
		i = y
		j = aH
		goto b
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	i = y
	j = aH
b:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bD == 0 {
		aI = i
		aJ = j
		goto l
	}
	hv = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < hv {
		aI = i
		aJ = j
		goto l
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = hw
	if hw != 0 {
		aI = i
		aJ = j
		goto l
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	aI = i
	aJ = j
l:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bE == 0 {
		goto A
	}
	hx = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < hx {
		goto A
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = hy
	if hy != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
A:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bF == 0 {
		goto B
	}
	hz = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < hz {
		goto B
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = hA
	if hA != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
B:
	hB = m.G1
	Fn14065(m, hB+99298, aJ, hB+2827)
	a = m.M
	E = 0
	N = aI
	k = b
d:
	hC = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hC {
		goto aG
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = hD
	if hD != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aG:
	bG = *(*int32)(unsafe.Add(a, uint32(k)+112))
	if bG == 0 {
		goto C
	}
	hE = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < hE {
		goto C
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = hF
	if hF != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
C:
	bH = *(*int32)(unsafe.Add(a, uint32(k)+116))
	if bH == 0 {
		goto D
	}
	hG = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < hG {
		goto D
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = hH
	if hH != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
D:
	bI = *(*int32)(unsafe.Add(a, uint32(k)+120))
	if bI == 0 {
		goto E
	}
	hI = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < hI {
		goto E
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = hJ
	if hJ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
E:
	bJ = *(*int32)(unsafe.Add(a, uint32(k)+124))
	if bJ == 0 {
		aL = E
		aM = k
		goto j
	}
	hK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < hK {
		aL = E
		aM = k
		goto j
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = hL
	if hL != 0 {
		aL = E
		aM = k
		goto j
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
	aL = E
	aM = k
	goto j
aH:
	cZ = 0
	c0 = (cZ - l2) & 3
	if c0 == cZ {
		b2 = l2
		goto bA
	}
	b0 = b + 112 + l2<<2
	c1 = c0
	b1 = l2
bB:
	h5 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if h5 == 0 {
		aK = b1
		goto c
	}
	c2 = b1 + 1
	c3 = c1 + -1
	if c3 != 0 {
		b0 = b0 + 4
		c1 = c3
		b1 = c2
		goto bB
	}
	b2 = c2
bA:
	if uint32(l2+-1) < 3 {
		goto k
	}
	U = b + 112 + b2<<2
	V = b2
bC:
	h6 = *(*int32)(unsafe.Add(a, uint32(U)))
	if h6 == 0 {
		aK = V
		goto c
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(U+4)))
	if h7 != 0 {
		goto bD
	}
	aK = V + 1
	goto c
bj:
	bZ = 0
	h3 = m.G1
	h4 = Fn14322(m, l3, cQ, b+80, bZ, b+112, l2, aN, h3+99865, bZ)
	a = m.M
	if h4 < bZ {
		goto h
	}
	goto aH
aB:
	if l2 != 4 {
		goto bl
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l1)))
	cV = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < cV {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = cV + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < cW {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = cW + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < cX {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = cX + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < cY {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = cY + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bY
	goto k
aC:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)))
	cU = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < cU {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = cU + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bT
	bU = 0
	hY = m.G1
	hZ = Fn14322(m, l3, cQ, b+80, bU, b+112, l2, aN, hY+99865, bU)
	a = m.M
	if hZ < bU {
		goto h
	}
	if 3 < uint32(l2) {
		goto k
	}
	goto aH
aD:
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < cT {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = cT + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bS
	goto aC
aE:
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < cS {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = cS + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bR
	goto aD
bk:
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < cR {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = cR + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bQ
	goto aE
bD:
	h8 = *(*int32)(unsafe.Add(a, uint32(U+8)))
	if h8 == 0 {
		goto bm
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(U+12)))
	if h9 == 0 {
		goto bn
	}
	c4 = 4
	c5 = V + c4
	if c5 != c4 {
		U = U + 16
		V = c5
		goto bC
	}
	goto k
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = w
	Fn14334(m, Y, b+152, b+148, b+144)
	a = m.M
	ka = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[300])))
	kb = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gK = *(*int32)(unsafe.Add(a, uint32(kb)+72))
	if gK == 0 {
		goto bM
	}
	kc = m.T0[gK].(func(*base.Module, int32, int32) int32)(m, l, gJ)
	a = m.M
	q = kc
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = q
	if q == 0 {
		goto aJ
	}
	gL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gL {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = gL + 1
bO:
	gM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gM
	ke = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q
	aF = m.Env.PyObject_VectorcallMethod(m, kf, b+80, int32(-2147483647), gM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aF
	gN = *(*int32)(unsafe.Add(a, uint32(q)))
	if gN < 1073741824 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
F:
	gR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = gR
	if aF == gR {
		goto aJ
	}
	gS = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < gS {
		goto aK
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = gT
	if gT != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aK:
	gU = *(*int32)(unsafe.Add(a, uint32(Y)+92))
	bs = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = br
	gV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gV
	if bs == gV {
		goto G
	}
	gW = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gW {
		goto G
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = gX
	if gX != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
G:
	if x == 0 {
		goto H
	}
	gY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gY {
		goto H
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gZ
	if gZ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
H:
	if w == 0 {
		goto I
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < g0 {
		goto I
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = g1
	if g1 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
I:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+144))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+152))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bu == 0 {
		goto aL
	}
	kg = *(*int32)(unsafe.Add(a, uint32(bu)+20))
	if kg == ai {
		goto aL
	}
	kh = m.Env.PyException_SetTraceback(m, bu, ai)
	a = m.M
aL:
	bv = *(*int32)(unsafe.Add(a, uint32(Y)+88))
	*(*int32)(unsafe.Add(a, uint32(Y)+88)) = bu
	if bv == 0 {
		goto J
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < g2 {
		goto J
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = g3
	if g3 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
J:
	if bt == 0 {
		goto K
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < g4 {
		goto K
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = g5
	if g5 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
K:
	if ai == 0 {
		goto L
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < g6 {
		goto L
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = g7
	if g7 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
L:
	g8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = g8
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = g8
	aG = 215
m:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bB
	aH = aG
	goto bz
n:
	gI = 0
	w = gI
	x = gI
	br = am
	goto aI
bp:
	iz = m.G5
	if y != iz {
		c = y
		goto aM
	}
	dv = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dv {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = dv + 1
bQ:
	iA = *(*int32)(unsafe.Add(a, uint32(s)+4))
	iB = m.G43
	if iA == iB {
		goto bR
	}
	ao = s
	dA = b + 84
	Z = 0
	dB = -2147483648
bS:
	dC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dC
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Z
	b8 = Fn14063(m, ao, dA, dB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b8
	if Z == dC {
		goto M
	}
	dD = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dD {
		goto M
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dE
	if dE != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	dF = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dF {
		goto aN
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dG
	if dG != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	iC = m.G5
	if b8 != 0 {
		goto bT
	}
	aI = iC
	aJ = 222
	goto l
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = F
	c8 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < c8 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = c8 + 1
bU:
	aQ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aQ
	c9 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < c9 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = c9 + 1
bV:
	id = m.Env.PyException_GetTraceback(m, F)
	a = m.M
	b4 = F
	X = aQ
	O = id
	goto bt
bu:
	ii = m.Env.PyObject_GetAttr(m, l, da)
	a = m.M
	G = ii
	goto bv
bw:
	io = *(*int32)(unsafe.Add(a, uint32(dc)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = io
	ip = m.G1
	iq = m.G10
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	is = m.Env.PyErr_Format(m, ir, ip+34556, b)
	a = m.M
	goto aF
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ak
	de = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < de {
		goto aO
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = df
	if df != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	dg = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dg {
		goto aP
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dh
	if dh != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aP:
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = di
	ij = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ik
	il = m.G6
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	al = Fn14063(m, im, b+84, -2147483647)
	a = m.M
	if al == di {
		goto N
	}
	b5 = 0
	Fn14098(m, al, b5, b5, b5)
	a = m.M
	dj = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dj {
		goto N
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dk
	if dk != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
N:
	Y = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dl = *(*int32)(unsafe.Add(a, uint32(Y)+92))
	z = *(*int32)(unsafe.Add(a, uint32(dl)))
	am = 0
	*(*int32)(unsafe.Add(a, uint32(dl))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = am
	if z == am {
		goto bW
	}
	in = m.G5
	if z != in {
		goto bX
	}
bW:
	if z == 0 {
		goto n
	}
	dm = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dm {
		goto n
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dn
	if dn != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto n
bX:
	b6 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	do = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < do {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = do + 1
bY:
	an = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if an != 0 {
		goto bZ
	}
	b7 = 0
aQ:
	w = b7
	x = b6
	br = z
	goto aI
bZ:
	dp = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dp {
		b7 = an
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = dp + 1
	b7 = an
	goto aQ
by:
	aR = *(*int32)(unsafe.Add(a, uint32(W)+88))
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(W)+88)) = dr
	if aR == dr {
		goto O
	}
	ds = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ds {
		goto O
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = dt
	if dt != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
O:
	iw = m.G30
	du = *(*int32)(unsafe.Add(a, uint32(iw)))
	if 1073741823 < du {
		goto b0
	}
	ix = m.G30
	*(*int32)(unsafe.Add(a, uint32(ix))) = du + 1
b0:
	Fn14346(m, W, X, b4, O)
	a = m.M
	iy = m.G30
	E = iy
	N = y
	k = b
	goto d
aM:
	A = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	iG = *(*int32)(unsafe.Add(a, uint32(A)+92))
	b9 = iG
b1:
	H = *(*int32)(unsafe.Add(a, uint32(b9)))
	if H == 0 {
		goto b2
	}
	iH = m.G5
	if H != iH {
		goto b3
	}
b2:
	dJ = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	if dJ != 0 {
		b9 = dJ
		goto b1
	}
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ap
	P = ap
	f = ap
	h = ap
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = f
	iJ = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[300])))
	iK = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(iK)+72))
	if dN == 0 {
		goto b5
	}
	iL = m.T0[dN].(func(*base.Module, int32, int32) int32)(m, l, dM)
	a = m.M
	r = iL
b6:
	if r == 0 {
		goto aR
	}
	dO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dO {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = dO + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	iN = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	aV = m.Env.PyObject_VectorcallMethod(m, iO, b+80, int32(-2147483646), int32(0))
	a = m.M
	dP = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dP {
		goto P
	}
	ca = dP + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ca
	if ca == 0 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	dR = ca
b9:
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dS
	if dS != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
P:
	if aV == 0 {
		goto aR
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dT {
		goto aS
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = dU
	if dU != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aS:
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dV
	if h == dV {
		goto Q
	}
	dW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dW {
		goto Q
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dX
	if dX != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Q:
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dY
	if P == dY {
		goto R
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dZ {
		goto R
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = d0
	if d0 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
R:
	d1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d1
	if f == d1 {
		goto S
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < d2 {
		goto S
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = d3
	if d3 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
S:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cb
	iP = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iQ
	iR = m.G6
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	aq = Fn14063(m, iS, b+84, -2147483647)
	a = m.M
	if aq == cb {
		goto T
	}
	cc = 0
	Fn14098(m, aq, cc, cc, cc)
	a = m.M
	d4 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < d4 {
		goto T
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = d5
	if d5 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
T:
	aa = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	d6 = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	B = *(*int32)(unsafe.Add(a, uint32(d6)))
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(d6))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ar
	if B == ar {
		goto ca
	}
	iT = m.G5
	if B != iT {
		goto cb
	}
ca:
	if B != 0 {
		goto cc
	}
U:
	f2 = 0
	u = f2
	v = f2
	bh = ar
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = u
	Fn14334(m, aa, b+172, b+168, b+164)
	a = m.M
	j2 = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[300])))
	j3 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(j3)+72))
	if f4 == 0 {
		goto ce
	}
	j4 = m.T0[f4].(func(*base.Module, int32, int32) int32)(m, l, f3)
	a = m.M
	p = j4
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = p
	if p == 0 {
		goto aT
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < f5 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = f5 + 1
cg:
	f6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f6
	j6 = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	aE = m.Env.PyObject_VectorcallMethod(m, j7, b+80, int32(-2147483647), f6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aE
	f7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if f7 < 1073741824 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
V:
	gb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gb
	if aE == gb {
		goto aT
	}
	gc = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gc {
		goto aU
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gd
	if gd != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aU:
	ge = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	bi = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = bh
	gf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = gf
	if bi == gf {
		goto W
	}
	gg = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < gg {
		goto W
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = gh
	if gh != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
W:
	if v == 0 {
		goto X
	}
	gi = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gi {
		goto X
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gj
	if gj != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
X:
	if u == 0 {
		goto Y
	}
	gk = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gk {
		goto Y
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gl
	if gl != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Y:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+164))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+172))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bk == 0 {
		goto aV
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(bk)+20))
	if j8 == ag {
		goto aV
	}
	j9 = m.Env.PyException_SetTraceback(m, bk, ag)
	a = m.M
aV:
	bl = *(*int32)(unsafe.Add(a, uint32(aa)+88))
	*(*int32)(unsafe.Add(a, uint32(aa)+88)) = bk
	if bl == 0 {
		goto Z
	}
	gm = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gm {
		goto Z
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = gn
	if gn != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
Z:
	if bj == 0 {
		goto aa
	}
	gp = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gp {
		goto aa
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gq
	if gq != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aa:
	if ag == 0 {
		goto ab
	}
	gr = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gr {
		goto ab
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gs
	if gs != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ab:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ah
	i = c
	j = 260
	goto b
bR:
	aS = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(s)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dw {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = dw + 1
ci:
	dx = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dx {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = dx + 1
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aT
	dy = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dy {
		goto aW
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dz
	if dz != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aW:
	ao = aT
	dA = b + 80
	Z = aS
	dB = 1
	goto bS
bT:
	iD = m.G5
	dH = *(*int32)(unsafe.Add(a, uint32(iD)))
	if 1073741823 < dH {
		goto aX
	}
	iE = m.G5
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(iE))) = dI
	if dI != 0 {
		goto aX
	}
	iF = m.G5
	m.Env.X_Py_Dealloc(m, iF)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	c = b8
	goto aM
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = H
	dK = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dK {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = dK + 1
ck:
	aU = *(*int32)(unsafe.Add(a, uint32(H)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aU
	dL = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dL {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = dL + 1
cl:
	iI = m.Env.PyException_GetTraceback(m, H)
	a = m.M
	P = H
	f = iI
	h = aU
	goto b4
b5:
	iM = m.Env.PyObject_GetAttr(m, l, dM)
	a = m.M
	r = iM
	goto b6
a:
	fU = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(A)+92))
	bg = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = P
	if bg == fU {
		goto ac
	}
	fW = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fW {
		goto ac
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fX
	if fX != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
ac:
	if h == 0 {
		goto ad
	}
	fY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fY {
		goto ad
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fZ
	if fZ != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ad:
	if f == 0 {
		E = e
		N = c
		k = b
		goto d
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < f0 {
		E = e
		N = c
		k = b
		goto d
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = f1
	if f1 != 0 {
		E = e
		N = c
		k = b
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	E = e
	N = c
	k = b
	goto d
o:
	fI = m.G1
	Fn14065(m, fI+99298, 224, fI+2827)
	a = m.M
	Fn14334(m, A, b+156, b+128, b+160)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+128))
	fJ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fJ {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = fJ + 1
cm:
	j0 = m.G31
	j1 = m.G30
	if D == c {
		goto cn
	}
	T = j0
co:
	fK = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fK {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = fK + 1
cp:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+160))
	fL = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < fL {
		goto aY
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = fM
	if fM != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	cM = *(*int32)(unsafe.Add(a, uint32(b)+156))
	fN = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < fN {
		goto aZ
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = fO
	if fO != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	fP = *(*int32)(unsafe.Add(a, uint32(D)))
	if fP < 1073741824 {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	e = T
	o = b + 152
	goto a
a0:
	*(*int32)(unsafe.Add(a, uint32(d))) = bf
	if bf == 0 {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	fF = bf
cs:
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fG
	jY = m.G30
	fH = b + 132
	if fG != 0 {
		e = jY
		o = fH
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	jZ = m.G30
	e = jZ
	o = fH
	goto a
e:
	fx = *(*int32)(unsafe.Add(a, uint32(A)+92))
	be = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = P
	if be == 0 {
		goto ae
	}
	fy = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fy {
		goto ae
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fz
	if fz != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
ae:
	if h == 0 {
		goto af
	}
	fA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fA {
		goto af
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fB
	if fB != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
af:
	if f == 0 {
		i = c
		j = L
		goto b
	}
	fC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fC {
		i = c
		j = L
		goto b
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fD
	if fD != 0 {
		i = c
		j = L
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = c
	j = L
	goto b
f:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(aC))) = af
	*(*int32)(unsafe.Add(a, uint32(aD))) = af
	*(*int32)(unsafe.Add(a, uint32(aA))) = af
	*(*int32)(unsafe.Add(a, uint32(az))) = af
	*(*int32)(unsafe.Add(a, uint32(aB))) = af
	*(*int32)(unsafe.Add(a, uint32(ax))) = af
	L = ay
	goto e
p:
	eI = m.G1
	Fn14065(m, eI+99298, 224, eI+2827)
	a = m.M
	Fn14334(m, A, b+160, b+128, b+156)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+128))
	eJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eJ {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eJ + 1
ct:
	if d != c {
		goto cu
	}
	jF = Fn14370(m, d, aP)
	a = m.M
	if jF != -1 {
		goto cv
	}
	S = 233
ag:
	av = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fc = *(*int32)(unsafe.Add(a, uint32(av)+92))
	C = *(*int32)(unsafe.Add(a, uint32(fc)))
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(fc))) = cH
	if C == cH {
		goto cw
	}
	jT = m.G5
	if C != jT {
		goto cx
	}
cw:
	if C == 0 {
		goto ah
	}
	fd = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fd {
		goto ah
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fe
	if fe != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ah:
	fh = 0
	ac = fh
	ad = fh
	cK = cH
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ac
	Fn14334(m, av, b+152, b+148, b+144)
	a = m.M
	fi = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fi {
		goto a1
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fj
	if fj != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a1:
	fk = *(*int32)(unsafe.Add(a, uint32(av)+92))
	a4 = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = cK
	if a4 == 0 {
		goto ai
	}
	fl = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fl {
		goto ai
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fm
	if fm != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
ai:
	if ad == 0 {
		goto aj
	}
	fn = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fn {
		goto aj
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fo
	if fo != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aj:
	if ac == 0 {
		goto ak
	}
	fp = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fp {
		goto ak
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fq
	if fq != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ak:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+144))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if a6 == 0 {
		goto a2
	}
	jV = *(*int32)(unsafe.Add(a, uint32(a6)+20))
	if jV == ae {
		goto a2
	}
	jW = m.Env.PyException_SetTraceback(m, a6, ae)
	a = m.M
a2:
	a7 = *(*int32)(unsafe.Add(a, uint32(av)+88))
	*(*int32)(unsafe.Add(a, uint32(av)+88)) = a6
	if a7 == 0 {
		goto al
	}
	fr = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fr {
		goto al
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fs
	if fs != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
al:
	if a5 == 0 {
		goto am
	}
	ft = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ft {
		goto am
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fu
	if fu != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
am:
	a8 = b + 132
	a9 = b + 136
	ba = b + 140
	bb = b + 144
	bc = b + 148
	bd = b + 152
	if ae == 0 {
		ax = a8
		ay = S
		az = ba
		aA = bb
		aB = a9
		aC = bc
		aD = bd
		goto f
	}
	fv = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fv {
		ax = a8
		ay = S
		az = ba
		aA = bb
		aB = a9
		aC = bc
		aD = bd
		goto f
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fw
	if fw != 0 {
		ax = a8
		ay = S
		az = ba
		aA = bb
		aB = a9
		aC = bc
		aD = bd
		goto f
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	ax = a8
	ay = S
	az = ba
	aA = bb
	aB = a9
	aC = bc
	aD = bd
	goto f
a3:
	a0 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	Fn14371(m, a0, b+144, b+148, b+152)
	a = m.M
	Fn14334(m, a0, b+132, b+136, b+140)
	a = m.M
	eG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eG {
		goto a4
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eH
	if eH != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
a4:
	jz = *(*int32)(unsafe.Add(a, uint32(b)+144))
	jA = *(*int32)(unsafe.Add(a, uint32(b)+148))
	jB = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn14346(m, a0, jz, jA, jB)
	a = m.M
	jC = *(*int32)(unsafe.Add(a, uint32(b)+132))
	jD = *(*int32)(unsafe.Add(a, uint32(b)+136))
	jE = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn14093(m, a0, jC, jD, jE)
	a = m.M
	ax = b + 152
	ay = eF
	az = b + 144
	aA = b + 140
	aB = b + 148
	aC = b + 136
	aD = b + 132
	goto f
a5:
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eD
	jx = m.G30
	eE = b + 152
	if eD != 0 {
		e = jx
		o = eE
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	jy = m.G30
	e = jy
	o = eE
	goto a
cb:
	cw = *(*int32)(unsafe.Add(a, uint32(B)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < eA {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = eA + 1
cz:
	at = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if at != 0 {
		goto cA
	}
	cx = 0
a6:
	u = cx
	v = cw
	bh = B
	goto cd
cc:
	ey = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ey {
		goto U
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ez
	if ez != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto U
aR:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(A)+88))
	iU = m.G22
	aY = 224
	if aX == aW {
		L = aY
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	I = *(*int32)(unsafe.Add(a, uint32(iU)))
	if Q == I {
		goto o
	}
	iV = *(*int32)(unsafe.Add(a, uint32(I)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(iV)+84))
	if d7&67108864 == 0 {
		goto cB
	}
	iW = Fn14368(m, Q, I)
	a = m.M
	cg = iW
a7:
	if cg != 0 {
		goto o
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(A)+88))
	ch = i4
cC:
	if ch == 0 {
		L = aY
		goto e
	}
	aZ = ch
cD:
	i5 = m.G6
	R = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	J = *(*int32)(unsafe.Add(a, uint32(i5)))
	if R == J {
		goto p
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(i6)+84))
	if ec&67108864 == 0 {
		goto cE
	}
	i7 = Fn14368(m, R, J)
	a = m.M
	cl = i7
a8:
	if cl != 0 {
		goto p
	}
	jf = *(*int32)(unsafe.Add(a, uint32(A)+88))
	cm = jf
cF:
	if cm == 0 {
		L = aY
		goto e
	}
	eh = cm
cG:
	jg = m.G70
	K = *(*int32)(unsafe.Add(a, uint32(eh)+4))
	t = *(*int32)(unsafe.Add(a, uint32(jg)))
	if K == t {
		goto cH
	}
	jh = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(jh)+84))
	if ei&67108864 == 0 {
		goto cI
	}
	ji = Fn14368(m, K, t)
	a = m.M
	cr = ji
a9:
	if cr == 0 {
		L = aY
		goto e
	}
cH:
	ep = m.G1
	Fn14065(m, ep+99298, 224, ep+2827)
	a = m.M
	Fn14334(m, A, b+156, b+128, b+160)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+128))
	eq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eq {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = eq + 1
cJ:
	if g == c {
		goto cK
	}
	jp = m.Env.PyThreadState_Get(m)
	a = m.M
	jq = *(*int32)(unsafe.Add(a, uint32(b)+156))
	jr = *(*int32)(unsafe.Add(a, uint32(b)+160))
	Fn14093(m, jp, jq, g, jr)
	a = m.M
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cs
	eF = 256
	goto a3
b8:
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	dQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dQ {
		goto P
	}
	dR = dQ
	goto b9
cB:
	iX = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	iY = *(*int32)(unsafe.Add(a, uint32(iX)+84))
	if -1 < iY {
		goto q
	}
	if -1 < d7 {
		goto q
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(Q)+84))
	if iZ&1073741824 == 0 {
		goto q
	}
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+87)))
	if i0&64 == 0 {
		goto q
	}
	cd = *(*int32)(unsafe.Add(a, uint32(Q)+172))
	if cd == 0 {
		goto cL
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(cd)+8))
	if d8 < 1 {
		aZ = aX
		goto cD
	}
	ce = cd + 16
	d9 = d8
cM:
	i1 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if i1 == I {
		goto o
	}
	ea = d9 + -1
	if ea == 0 {
		ch = aX
		goto cC
	}
	ce = ce + 4
	d9 = ea
	goto cM
q:
	i3 = m.Env.PyErr_GivenExceptionMatches(m, Q, I)
	a = m.M
	cg = i3
	goto a7
cL:
	cf = Q
cN:
	if cf == 0 {
		goto cO
	}
	eb = *(*int32)(unsafe.Add(a, uint32(cf)+128))
	if eb == I {
		goto o
	}
	cf = eb
	goto cN
cO:
	i2 = m.G14
	cg = base.B2i32(I == i2)
	goto a7
cE:
	i8 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)+84))
	if -1 < i9 {
		goto r
	}
	if -1 < ec {
		goto r
	}
	ja = *(*int32)(unsafe.Add(a, uint32(R)+84))
	if ja&1073741824 == 0 {
		goto r
	}
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(J)+87)))
	if jb&64 == 0 {
		goto r
	}
	ci = *(*int32)(unsafe.Add(a, uint32(R)+172))
	if ci == 0 {
		goto cP
	}
	ed = *(*int32)(unsafe.Add(a, uint32(ci)+8))
	if ed < 1 {
		eh = aZ
		goto cG
	}
	cj = ci + 16
	ee = ed
cQ:
	jc = *(*int32)(unsafe.Add(a, uint32(cj)))
	if jc == J {
		goto p
	}
	ef = ee + -1
	if ef == 0 {
		cm = aZ
		goto cF
	}
	cj = cj + 4
	ee = ef
	goto cQ
r:
	je = m.Env.PyErr_GivenExceptionMatches(m, R, J)
	a = m.M
	cl = je
	goto a8
cP:
	ck = R
cR:
	if ck == 0 {
		goto cS
	}
	eg = *(*int32)(unsafe.Add(a, uint32(ck)+128))
	if eg == J {
		goto p
	}
	ck = eg
	goto cR
cS:
	jd = m.G14
	cl = base.B2i32(J == jd)
	goto a8
cI:
	jj = *(*int32)(unsafe.Add(a, uint32(K)+4))
	jk = *(*int32)(unsafe.Add(a, uint32(jj)+84))
	if -1 < jk {
		goto s
	}
	if -1 < ei {
		goto s
	}
	jl = *(*int32)(unsafe.Add(a, uint32(K)+84))
	if jl&1073741824 == 0 {
		goto s
	}
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(t)+87)))
	if jm&64 == 0 {
		goto s
	}
	ej = 1
	if K == t {
		as = ej
		goto g
	}
	cn = *(*int32)(unsafe.Add(a, uint32(K)+172))
	if cn == 0 {
		goto cT
	}
	ek = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	if 1 <= ek {
		goto cU
	}
	eo = 0
cV:
	cr = eo
	goto a9
s:
	jo = m.Env.PyErr_GivenExceptionMatches(m, K, t)
	a = m.M
	cr = jo
	goto a9
g:
	eo = as
	goto cV
cT:
	cq = K
cW:
	if cq == 0 {
		goto cX
	}
	en = *(*int32)(unsafe.Add(a, uint32(cq)+128))
	if en != t {
		cq = en
		goto cW
	}
	as = ej
	goto g
cU:
	co = cn + 16
	cp = ek + -1
cY:
	el = *(*int32)(unsafe.Add(a, uint32(co)))
	em = base.B2i32(el == t)
	if el == t {
		as = em
		goto g
	}
	if cp != 0 {
		co = co + 4
		cp = cp + -1
		goto cY
	}
	as = em
	goto g
cX:
	jn = m.G14
	as = base.B2i32(t == jn)
	goto g
cK:
	js = Fn14370(m, g, aP)
	a = m.M
	if js == -1 {
		eF = 257
		goto a3
	}
	jt = m.G30
	er = *(*int32)(unsafe.Add(a, uint32(jt)))
	if 1073741823 < er {
		goto cZ
	}
	ju = m.G30
	*(*int32)(unsafe.Add(a, uint32(ju))) = er + 1
cZ:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+160))
	es = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < es {
		goto ba
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = et
	if et != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	cu = *(*int32)(unsafe.Add(a, uint32(b)+156))
	eu = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < eu {
		goto bb
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = ev
	if ev != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	ew = *(*int32)(unsafe.Add(a, uint32(g)))
	if !(ew < 1073741824) {
		*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
		jv = m.G30
		e = jv
		o = b + 152
		goto a
	}
	cv = ew + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cv
	if cv != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
		eC = cv
		goto a5
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	ex = *(*int32)(unsafe.Add(a, uint32(g)))
	jw = m.G30
	if ex <= 1073741823 {
		eC = ex
		goto a5
	}
	e = jw
	o = b + 152
	goto a
cA:
	eB = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eB {
		cx = at
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = eB + 1
	cx = at
	goto a6
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	jU = m.G30
	e = jU
	o = b + 132
	goto a
cu:
	jI = m.G22
	cA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(jI)))
	if cA == a1 {
		goto t
	}
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+172))
	if cB == 0 {
		goto c0
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(cB)+8))
	if eQ < 1 {
		goto u
	}
	cC = cB + 16
	eR = eQ
c1:
	jJ = *(*int32)(unsafe.Add(a, uint32(cC)))
	if jJ == a1 {
		goto t
	}
	eS = eR + -1
	if eS == 0 {
		goto u
	}
	cC = cC + 4
	eR = eS
	goto c1
cv:
	jG = m.G30
	eK = *(*int32)(unsafe.Add(a, uint32(jG)))
	if 1073741823 < eK {
		goto c2
	}
	jH = m.G30
	*(*int32)(unsafe.Add(a, uint32(jH))) = eK + 1
c2:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+160))
	eL = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < eL {
		goto bd
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = eM
	if eM != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	cz = *(*int32)(unsafe.Add(a, uint32(b)+156))
	eN = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < eN {
		goto be
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = eO
	if eO != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
be:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	eP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eP {
		goto bc
	}
	bf = eP + -1
	goto a0
u:
	e5 = m.Env.PyThreadState_Get(m)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	jR = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if jR == ab {
		goto c3
	}
	jS = m.Env.PyException_SetTraceback(m, d, ab)
	a = m.M
c3:
	a3 = *(*int32)(unsafe.Add(a, uint32(e5)+88))
	*(*int32)(unsafe.Add(a, uint32(e5)+88)) = d
	if a3 == 0 {
		goto an
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < e6 {
		goto an
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = e7
	if e7 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
an:
	if a2 == 0 {
		goto ao
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < e8 {
		goto ao
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = e9
	if e9 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
ao:
	if ab == 0 {
		goto ap
	}
	fa = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fa {
		goto ap
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fb
	if fb != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ap:
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cG
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cG
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cG
	S = 247
	goto ag
t:
	au = Fn14372(m, d)
	a = m.M
	if au != 0 {
		goto c4
	}
	S = 243
	goto ag
c0:
	cD = cA
c5:
	if cD == 0 {
		goto c6
	}
	eT = *(*int32)(unsafe.Add(a, uint32(cD)+128))
	if eT != a1 {
		cD = eT
		goto c5
	}
	goto t
c6:
	jK = m.G14
	if a1 != jK {
		goto u
	}
	goto t
c4:
	eU = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eU {
		goto bf
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eV
	if eV != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bf:
	if au != c {
		goto u
	}
	jL = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[305])))
	jM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(jM)+76))
	if eX == 0 {
		goto c7
	}
	jN = m.T0[eX].(func(*base.Module, int32, int32, int32) int32)(m, c, eW, aP)
	a = m.M
	eY = jN
c8:
	if 0 <= eY {
		goto c9
	}
	S = 245
	goto ag
c7:
	jO = m.Env.PyObject_SetAttr(m, c, eW, aP)
	a = m.M
	eY = jO
	goto c8
c9:
	jP = m.G30
	eZ = *(*int32)(unsafe.Add(a, uint32(jP)))
	if 1073741823 < eZ {
		goto da
	}
	jQ = m.G30
	*(*int32)(unsafe.Add(a, uint32(jQ))) = eZ + 1
da:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+160))
	e0 = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < e0 {
		goto bg
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = e1
	if e1 != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	cF = *(*int32)(unsafe.Add(a, uint32(b)+156))
	e2 = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < e2 {
		goto bh
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = e3
	if e3 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	e4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e4 {
		goto bc
	}
	bf = e4 + -1
	goto a0
cx:
	cI = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < ff {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = ff + 1
db:
	aw = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if aw != 0 {
		goto dc
	}
	cJ = 0
bi:
	ac = cJ
	ad = cI
	cK = C
	goto cy
dc:
	fg = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fg {
		cJ = aw
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = fg + 1
	cJ = aw
	goto bi
cr:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	fE = *(*int32)(unsafe.Add(a, uint32(d)))
	jX = m.G30
	if fE <= 1073741823 {
		fF = fE
		goto cs
	}
	e = jX
	o = b + 132
	goto a
cn:
	T = j1
	goto co
cq:
	cN = fP + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cN
	if cN == 0 {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	fR = cN
de:
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fS
	fT = b + 152
	if fS != 0 {
		e = T
		o = fT
		goto a
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	e = T
	o = fT
	goto a
dd:
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	fQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if fQ <= 1073741823 {
		fR = fQ
		goto de
	}
	e = T
	o = b + 152
	goto a
ce:
	j5 = m.Env.PyObject_GetAttr(m, l, f3)
	a = m.M
	p = j5
	goto cf
aT:
	gt = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	bm = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = bh
	if bm == 0 {
		goto aq
	}
	gu = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gu {
		goto aq
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = gv
	if gv != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
aq:
	if v == 0 {
		goto ar
	}
	gw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gw {
		goto ar
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gx
	if gx != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ar:
	if u == 0 {
		goto as
	}
	gy = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gy {
		goto as
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gz
	if gz != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
as:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bn == 0 {
		goto at
	}
	gA = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gA {
		goto at
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = gB
	if gB != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
at:
	gC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gC
	bo = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bo == gC {
		goto au
	}
	gD = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gD {
		goto au
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gE
	if gE != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
au:
	gF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gF
	bp = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bp == gF {
		goto av
	}
	gG = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gG {
		goto av
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gH
	if gH != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
av:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bq
	i = c
	j = 262
	goto b
ch:
	cO = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cO
	if cO == 0 {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	f9 = cO
dg:
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ga
	if ga != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto V
df:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	f8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < f8 {
		goto V
	}
	f9 = f8
	goto dg
bM:
	kd = m.Env.PyObject_GetAttr(m, l, gJ)
	a = m.M
	q = kd
	goto bN
aJ:
	g9 = *(*int32)(unsafe.Add(a, uint32(Y)+92))
	bw = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = br
	if bw == 0 {
		goto aw
	}
	ha = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ha {
		goto aw
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = hb
	if hb != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
aw:
	if x == 0 {
		goto ax
	}
	hc = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hc {
		goto ax
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hd
	if hd != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ax:
	if w == 0 {
		goto ay
	}
	he = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < he {
		goto ay
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = hf
	if hf != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ay:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bx == 0 {
		goto az
	}
	hg = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hg {
		goto az
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = hh
	if hh != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
az:
	hi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = hi
	by = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if by == hi {
		goto aA
	}
	hj = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < hj {
		goto aA
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = hk
	if hk != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
aA:
	hl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = hl
	bz = 217
	bA = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bA == hl {
		aG = bz
		goto m
	}
	hm = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hm {
		aG = bz
		goto m
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = hn
	if hn != 0 {
		aG = bz
		goto m
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	aG = bz
	goto m
bP:
	cP = gN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cP
	if cP == 0 {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	gP = cP
di:
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gQ
	if gQ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto F
dh:
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	gO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gO {
		goto F
	}
	gP = gO
	goto di
}
