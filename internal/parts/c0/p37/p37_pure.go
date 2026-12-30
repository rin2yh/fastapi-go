//go:build !arm64 && !amd64

package p37

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p36"
	"unsafe"
)

func Fn696(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aR + 93499
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aR + 30434
	kh = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto bu
	}
	d2 = aR + 6331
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
	kk = m.Env.PyErr_Format(m, kj, aR+123345, b)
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
	Fn388(m, j4+93480, 1975, j4+2422)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cA + 93499
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cA + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cA + 30434
	oE = m.G10
	oF = *(*int32)(unsafe.Add(a, uint32(oE)))
	oG = m.Env.PyErr_Format(m, oF, cA+123345, b+48)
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
	Fn388(m, jG+93480, bE, jG+2422)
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
	j9 = Fn524(m, l3, l1+l2<<2, b+80, cL, b+112, l2, cG, j8+93499, cL)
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
	d2 = aR + 7301
	goto bv
bw:
	d3 = 3
	goto bx
K:
	jH = m.G1
	Fn388(m, jH+93480, dN, jH+2422)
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
	ea = Fn410(m, cS)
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
	ew = Fn410(m, cV)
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
	ff = Fn399(m, aV, fc, fd)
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
	Fn388(m, i5+93480, 2017, i5+2422)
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
	bg = Fn382(m, oo)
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
	e7 = Fn410(m, cZ)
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
	fv = Fn423(m, lo)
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
	fz = Fn410(m, c4)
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
	t = Fn642(m, H, X)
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
	lY = Fn668(m, k, g)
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
	aZ = Fn590(m, I, Y, gp)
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
	gA = Fn399(m, a0, gy, gz)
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
	gR = Fn410(m, de)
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
	g7 = Fn423(m, mG)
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
	he = Fn410(m, dh)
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
	hv = Fn423(m, m5)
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
	hK = Fn423(m, nn)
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
	hZ = Fn423(m, nF)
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
	bf = Fn382(m, oa)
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
	id = Fn423(m, n1)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ii + 18285
	n6 = m.G27
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	n8 = m.Env.PyErr_Format(m, n7, ii+11168, b+32)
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
	F = Fn382(m, oe)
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
	aA = Fn642(m, J, Z)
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
	bY = Fn536(m, F, aA)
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
	S = Fn382(m, os)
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
	bZ = Fn536(m, S, aB)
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
	aB = Fn642(m, aa, ab)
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
func Fn754(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var kH, b, et, kI, dl, dm, eu, dn, ev, do, kJ, kK, ew, kL, ex, kM int32
	var ey, dp, kN, cG, kO, kP, kQ, cH, ez, eA, cI, eB, dq, dr, eC, kR int32
	var eD, kS, eE, al, d, eF, kT, eG, kU, ds, kV, bE, eH, aD, kW, eI int32
	var eJ, eK, kX, kY, kZ, cJ, eL, eM, eN, eO, k0, k1, k2, eP, O, k3 int32
	var k4, dt, du, eQ, eR, eS, eT, bF, eU, aE, eV, eW, cK, eX, eY, eZ int32
	var e0, k5, e1, k6, e2, k7, c, e3, k8, am, e4, k9, la, e, e5, e6 int32
	var e7, e8, e9, U, lb, lc, ld, le, fa, fb, fc, lf, fd, fe, lg, lh int32
	var li, lj, ff, fg, fh, fi, lk, dv, ll, bG, fj, fk, fl, lm, ln, lo int32
	var fm, fn, fo, bH, lp, lq, H, fp, fq, lr, fr, fs, ls, lt, lu, ft int32
	var lv, fu, lw, bI, fv, fw, fx, lx, dw, ly, bJ, fy, fz, fA, lz, lA int32
	var lB, dx, fB, lC, fC, lD, fD, lE, lF, an, fE, lG, lH, fF, fG, fH int32
	var fI, lI, lJ, bK, aF, fJ, lK, lL, fK, fL, fM, fN, fO, fP, lM, fQ int32
	var lN, fR, lO, lP, ao, dy, o, fS, fT, lQ, fU, lR, lS, lT, lU, bL int32
	var dz, fV, fW, lV, fX, lW, lX, lY, lZ, l4, fY, l5, fZ, l6, bM, f0 int32
	var f1, l7, f2, aG, cL, f3, f4, l8, f5, l9, f6, ma, mb, V, f7, f8 int32
	var f9, mc, md, me, mf, mg, mh, mi, P, ga, gb, mj, gc, mk, gd, ml int32
	var mm, ap, cM, cN, ge, gf, gg, mn, mo, aH, gh, gi, gj, gk, gl, gm int32
	var mp, mq, t, mr, gn, ms, gp, mt, mu, W, cO, dA, bN, gq, gr, gs int32
	var gt, gu, gv, gw, gx, gy, mv, gz, mw, gA, mx, my, aq, gB, gC, gD int32
	var aI, aJ, gE, gF, gG, gH, gI, mz, mA, bO, ar, gJ, gK, mB, mC, dB int32
	var dC, gL, gM, gN, gO, dD, bP, gP, gQ, cP, gR, gS, gT, gU, gV, bQ int32
	var gW, s, gX, bR, aK, bS, bT, bU, dE, dF, dG, dH, aL, gY, mD, mE int32
	var X, mF, mG, dI, dJ, gZ, g0, g1, g2, bV, dK, g3, g4, h, g5, g6 int32
	var dL, mH, g7, mI, g8, mJ, mK, j, bW, mL, g9, mM, ha, mN, mO, k int32
	var hb, hc, hd, bX, mP, he, mQ, hf, mR, mS, i, cQ, hg, dM, mT, mU int32
	var aM, hh, hi, hj, hk, aN, hl, hm, hn, ho, mV, mW, hp, hq, hr, hs int32
	var ht, hu, hv, hw, hx, hy, hz, hA, hB, g, Q, hC, mX, dN, mY, bY int32
	var hD, hE, mZ, m0, m1, hF, R, m2, m3, dO, dP, hG, hH, hI, hJ, bZ int32
	var aO, hK, hL, f, hM, hN, hO, hP, hQ, hR, hS, m4, m5, m6, hT, m7 int32
	var m8, S, m9, na, hU, hV, aP, hW, nb, cR, dQ, dR, hX, Y, hY, hZ int32
	var h0, h1, n, nc, nd, ne, h2, h3, nf, h4, h5, ng, nh, ni, h6, nj int32
	var h7, h8, nk, nl, nm, nn, l, h9, ia, ib, ic, no, np, id, dS, nq int32
	var ie, ig, nr, ns, nt, nu, nv, nw, nx, ny, ih, ii, nz, I, ij, ik int32
	var il, im, nA, nB, nC, q, in, io, ip, nD, nE, iq, dT, ir, is, it int32
	var iu, nF, nG, nH, nI, nJ, nK, nL, nM, b0, nN, cS, dU, iv, Z, K int32
	var iw, ix, nO, nP, nQ, nR, iy, iz, iA, iB, iC, iD, nS, nT, aQ, dV int32
	var iE, iF, iG, nU, nV, nW, nX, nY, nZ, n0, n1, n2, n3, u, dW, iH int32
	var n4, n5, J, n6, n7, iI, iJ, iK, n8, cT, dX, iL, L, n9, oa, ob int32
	var iM, oc, od, T, oe, of, iN, iO, iP, iQ, og, aR, iR, oh, cU, dY int32
	var dZ, iS, aa, b1, oi, oj, d0, d1, iT, iU, iV, iW, b2, d2, iX, iY int32
	var cV, iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja, aS, b3, jb int32
	var jc, jd, je, jf, jg, jh, ji, jj, jk, jl, jm, jn, jo, jp, jq, ab int32
	var ac, r, ad, ae, af, ag, jr, d3, ok, ol, p, js, jt, ju, jv, jw int32
	var om, on, b4, jx, oo, op, aT, jy, jz, jA, jB, jC, oq, or, aU, jD int32
	var jE, jF, jG, jH, jI, os, jJ, ot, jK, ou, ov, jL, jM, cW, cX, cY int32
	var cZ, c0, c1, c2, c3, c4, c5, jN, jO, aV, aW, aX, aY, aZ, a0, a1 int32
	var a2, a3, a4, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, a5, a6 int32
	var a7, a8, a9, ba, bb, bc, bd, be, bf, bg, jP, jQ, jR, jS, ef, as int32
	var at, au, av, aw, ax, ay, az, aA, aB, c6, c7, c8, c9, da, db, dc int32
	var dd, de, df, dg, jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3, j4 int32
	var j5, j6, j7, b5, b6, ah, b7, b8, b9, ca, cb, cc, cd, ce, cf, j8 int32
	var j9, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, cg, ch, ci, cj int32
	var ck, cl, cm, cn, co, cp, cq, cr, ka, kb, bh, bi, bj, bk, bl, bm int32
	var ai, cs, bn, bo, bp, kc, kd, ke, ct, er, es, bq, kf, v, w, br int32
	var x, y, z, A, B, C, D, E, F, G, kg, dh, di, bs, bt, aj int32
	var bu, bv, bw, bx, by, bz, bA, bB, bC, bD, kh, ki, cu, cv, cw, cx int32
	var cy, cz, cA, cB, cC, cD, kj, kk, kl, km, kn, ko, kp, kq, kr, ks int32
	var kt, ku, kv, kw, ak, aC, N, kx, ky, dj, kz, kA, dk, kB, kC, cE int32
	var cF int32
	var ow, ox, oy, kD, kE, oz, oA, kF, kG int64
	var oB, oC, oD, oE float64
	_, _, _, _ = kQ, kW, kZ, mg
	kH = m.G0
	b = kH - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	et = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = kI
	ow = *(*int64)(unsafe.Add(a, uint32(et)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ow
	if l3 == 0 {
		goto Z
	}
	dl = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dl < 0 {
		goto x
	}
	if dl == 0 {
		goto Z
	}
	switch l2 {
	case 0:
		goto aa
	case 1:
		goto ab
	case 2:
		goto bx
	default:
	}
by:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aD + 116170
	kW = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto bz
	}
	eI = aD + 6331
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eI
	if l2 < 1 {
		goto bB
	}
	eJ = 2
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eJ
	if l2 < 1 {
		goto bD
	}
	eK = aD + 30434
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eK
	kX = m.G10
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	kZ = m.Env.PyErr_Format(m, kY, aD+123345, b)
	a = m.M
m:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cJ == 0 {
		goto y
	}
	eL = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < eL {
		goto y
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = eM
	if eM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
y:
	eN = m.G1
	Fn388(m, eN+116151, 3337, eN+2422)
	a = m.M
	cE = 0
	cF = b
n:
	m.G0 = cF + 96
	return cE
f:
	kx = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < kx {
		goto ac
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ky
	if ky != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ac:
	dj = *(*int32)(unsafe.Add(a, uint32(N)+72))
	if dj == 0 {
		goto z
	}
	kz = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < kz {
		goto z
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = kA
	if kA != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
z:
	dk = *(*int32)(unsafe.Add(a, uint32(N)+76))
	if dk == 0 {
		cE = ak
		cF = N
		goto n
	}
	kB = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < kB {
		cE = ak
		cF = N
		goto n
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = kC
	if kC != 0 {
		cE = ak
		cF = N
		goto n
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
	cE = ak
	cF = N
	goto n
ad:
	if cz == 0 {
		goto A
	}
	kj = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < kj {
		goto A
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = kk
	if kk != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
A:
	if cy == 0 {
		goto B
	}
	kl = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < kl {
		goto B
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = km
	if km != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
B:
	if cC == 0 {
		goto C
	}
	kn = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < kn {
		goto C
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = ko
	if ko != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
C:
	if cB == 0 {
		goto D
	}
	kp = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < kp {
		goto D
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = kq
	if kq != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
D:
	if cA == 0 {
		goto E
	}
	kr = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < kr {
		goto E
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = ks
	if ks != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
E:
	if cD == 0 {
		goto F
	}
	kt = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < kt {
		goto F
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = ku
	if ku != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
F:
	if cx == 0 {
		ak = cu
		aC = cv
		N = cw
		goto f
	}
	kv = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < kv {
		ak = cu
		aC = cv
		N = cw
		goto f
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = kw
	if kw != 0 {
		ak = cu
		aC = cv
		N = cw
		goto f
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
	ak = cu
	aC = cv
	N = cw
	goto f
e:
	kh = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < kh {
		goto ae
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ki
	if ki != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ae:
	cu = bA
	cv = bu
	cw = bv
	cx = bw
	cy = bx
	cz = by
	cA = bz
	cB = bB
	cC = bC
	cD = bD
	goto ad
af:
	bt = 0
	aj = e
	bu = c
	bv = b
	bw = bt
	bx = bt
	by = 0
	bz = bt
	bA = e
	bB = bt
	bC = bt
	bD = bt
	goto e
o:
	bs = 0
	aj = e
	bu = c
	bv = b
	bw = bs
	bx = bs
	by = dh
	bz = bs
	bA = di
	bB = bs
	bC = bs
	bD = bs
	goto e
a:
	kg = m.G1
	Fn388(m, kg+116151, D, kg+2422)
	a = m.M
	aj = x
	bu = y
	bv = b
	bw = z
	bx = A
	by = B
	bz = C
	bA = 0
	bB = E
	bC = F
	bD = G
	goto e
b:
	br = 0
	x = e
	y = c
	z = v
	A = br
	B = br
	C = br
	D = w
	E = br
	F = br
	G = br
	goto a
ag:
	v = kf
	w = 3354
	goto b
G:
	bq = 0
	aj = e
	bu = c
	bv = b
	bw = er
	bx = bq
	by = bq
	bz = bq
	bA = es
	bB = bq
	bC = bq
	bD = bq
	goto e
ah:
	v = 0
	w = 3362
	goto b
g:
	if ai == 0 {
		goto H
	}
	kc = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < kc {
		goto H
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = kd
	if kd != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
H:
	ke = m.G1
	Fn388(m, ke+116151, cs, ke+2422)
	a = m.M
	ct = 0
	if bh == ct {
		cu = ct
		cv = bi
		cw = bj
		cx = ct
		cy = bk
		cz = bl
		cA = bm
		cB = bn
		cC = bo
		cD = bp
		goto ad
	}
	aj = bh
	bu = bi
	bv = bj
	bw = ct
	bx = bk
	by = bl
	bz = bm
	bA = ct
	bB = bn
	bC = bo
	bD = bp
	goto e
I:
	ka = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < ka {
		bh = cg
		bi = ch
		bj = ci
		bk = cj
		bl = ck
		bm = cl
		ai = cm
		cs = cn
		bn = co
		bo = cp
		bp = cq
		goto g
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = kb
	if kb != 0 {
		bh = cg
		bi = ch
		bj = ci
		bk = cj
		bl = ck
		bm = cl
		ai = cm
		cs = cn
		bn = co
		bo = cp
		bp = cq
		goto g
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
	bh = cg
	bi = ch
	bj = ci
	bk = cj
	bl = ck
	bm = cl
	ai = cm
	cs = cn
	bn = co
	bo = cp
	bp = cq
	goto g
ai:
	if eq == 0 {
		bh = eg
		bi = eh
		bj = b
		bk = ei
		bl = ej
		bm = ek
		ai = el
		cs = em
		bn = en
		bo = eo
		bp = ep
		goto g
	}
	cg = eg
	ch = eh
	ci = b
	cj = ei
	ck = ej
	cl = ek
	cm = el
	cn = em
	co = en
	cp = eo
	cq = ep
	cr = eq
	goto I
h:
	if ah == 0 {
		goto J
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < j8 {
		goto J
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = j9
	if j9 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
J:
	eg = b5
	eh = b6
	ei = ce
	ej = b7
	ek = b8
	el = b9
	em = ca
	en = cc
	eo = cd
	ep = cb
	eq = cf
	goto ai
aj:
	m.Env.X_Py_Dealloc(m, jY)
	a = m.M
	b5 = jV
	b6 = jW
	ah = jX
	b7 = jZ
	b8 = j0
	b9 = j1
	ca = j2
	cb = j3
	cc = j4
	cd = j5
	ce = j6
	cf = j7
	goto h
ak:
	jT = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < jT {
		b5 = e
		b6 = c
		ah = c6
		b7 = c8
		b8 = c9
		b9 = da
		ca = db
		cb = dc
		cc = dd
		cd = de
		ce = df
		cf = dg
		goto h
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = jU
	if jU != 0 {
		b5 = e
		b6 = c
		ah = c6
		b7 = c8
		b8 = c9
		b9 = da
		ca = db
		cb = dc
		cc = dd
		cd = de
		ce = df
		cf = dg
		goto h
	}
	jV = e
	jW = c
	jX = c6
	jY = c7
	jZ = c8
	j0 = c9
	j1 = da
	j2 = db
	j3 = dc
	j4 = dd
	j5 = de
	j6 = df
	j7 = dg
	goto aj
c:
	c6 = as
	c7 = at
	c8 = au
	c9 = av
	da = 0
	db = aw
	dc = ax
	dd = ay
	de = az
	df = aA
	dg = aB
	goto ak
al:
	x = e
	y = c
	z = 0
	A = j
	B = h
	C = g
	D = 3375
	E = i
	F = k
	G = Q
	goto a
K:
	cg = e
	ch = c
	ci = b
	cj = j
	ck = h
	cl = g
	cm = 0
	cn = 3377
	co = i
	cp = k
	cq = f
	cr = ef
	goto I
am:
	x = e
	y = c
	z = jS
	A = j
	B = h
	C = g
	D = 3377
	E = i
	F = k
	G = f
	goto a
p:
	jP = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < jP {
		b5 = a5
		b6 = a6
		ah = a7
		b7 = a9
		b8 = ba
		b9 = bb
		ca = bc
		cb = bd
		cc = be
		cd = bf
		ce = bg
		cf = 0
		goto h
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = jQ
	jR = 0
	if jQ != 0 {
		b5 = a5
		b6 = a6
		ah = a7
		b7 = a9
		b8 = ba
		b9 = bb
		ca = bc
		cb = bd
		cc = be
		cd = bf
		ce = bg
		cf = jR
		goto h
	}
	jV = a5
	jW = a6
	jX = a7
	jY = a8
	jZ = a9
	j0 = ba
	j1 = bb
	j2 = bc
	j3 = bd
	j4 = be
	j5 = bf
	j6 = bg
	j7 = jR
	goto aj
L:
	a5 = d5
	a6 = c
	a7 = d6
	a8 = d4
	a9 = d8
	ba = d9
	bb = ea
	bc = eb
	bd = ec
	be = ed
	bf = ee
	bg = d7
	goto p
i:
	if aV != 0 {
		goto bF
	}
	bh = aW
	bi = c
	bj = b
	bk = aX
	bl = aY
	bm = aZ
	ai = a0
	cs = a1
	bn = a3
	bo = a4
	bp = a2
	goto g
an:
	if fd == 0 {
		goto bG
	}
	fe = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fe {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fe + 1
	goto af
M:
	fc = m.G1
	Fn388(m, fc+116151, 3341, fc+2422)
	a = m.M
	lf = m.G5
	ak = 0
	aC = lf
	N = b
	goto f
q:
	e3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e3 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = e3 + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	k8 = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[24])))
	if am == 0 {
		e9 = d
		goto bI
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < e4 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = e4 + 1
bJ:
	k9 = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[25])))
	e = m.Env.PyObject_VectorcallMethod(m, la, b+80, int32(-2147483647), am)
	a = m.M
	e5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e5 {
		goto ao
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = e6
	if e6 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ao:
	e7 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < e7 {
		goto ap
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = e8
	if e8 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ap:
	if e != 0 {
		goto bK
	}
	e9 = 0
bI:
	U = 0
	aV = e9
	aW = U
	aX = U
	aY = U
	aZ = U
	a0 = U
	a1 = 3344
	a2 = U
	a3 = U
	a4 = U
	goto i
N:
	k3 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	k4 = m.G43
	if k3 == k4 {
		goto bL
	}
	bF = O
	eU = b + 84
	aE = 0
	eV = -2147483648
bM:
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eW
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aE
	cK = Fn399(m, bF, eU, eV)
	a = m.M
	if aE == eW {
		goto O
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eX {
		goto O
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = eY
	if eY != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
O:
	eZ = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < eZ {
		goto aq
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = e0
	if e0 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
aq:
	if cK == 0 {
		goto M
	}
	k5 = m.G5
	e1 = *(*int32)(unsafe.Add(a, uint32(k5)))
	if 1073741823 < e1 {
		c = cK
		goto q
	}
	k6 = m.G5
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(k6))) = e2
	if e2 != 0 {
		c = cK
		goto q
	}
	k7 = m.G5
	m.Env.X_Py_Dealloc(m, k7)
	a = m.M
	c = cK
	goto q
bN:
	eO = m.Env.PyErr_Occurred(m)
	a = m.M
	if eO == 0 {
		goto bO
	}
	k0 = m.G11
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	k2 = m.Env.PyErr_GivenExceptionMatches(m, eO, k1)
	a = m.M
	if k2 == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bO:
	eP = Fn410(m, ds)
	a = m.M
	if eP == 0 {
		goto M
	}
	O = eP
	goto N
r:
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	eF = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eF {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = eF + 1
bP:
	kT = m.G5
	if al != kT {
		c = al
		goto q
	}
	eG = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[3])))
	ds = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[7])))
	kV = *(*int32)(unsafe.Add(a, uint32(ds)+12))
	bE = m.Env.X_PyDict_GetItem_KnownHash(m, kU, ds, kV)
	a = m.M
	if bE == 0 {
		goto bN
	}
	eH = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < eH {
		O = bE
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = eH + 1
	O = bE
	goto N
Z:
	switch l2 + -1 {
	case 0:
		dq = 0
		goto ar
	case 1:
		goto bQ
	default:
		goto by
	}
x:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cH == 0 {
		goto m
	}
	ez = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < ez {
		goto m
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = eA
	if eA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
	goto m
aa:
	do = 0
	kJ = m.G1
	kK = Fn524(m, l3, l1+l2<<2, b+80, do, b+72, l2, dl, kJ+116170, do)
	a = m.M
	if kK < do {
		goto x
	}
	ew = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ew != 0 {
		dp = ew
		goto bR
	}
	kL = m.G5
	ex = *(*int32)(unsafe.Add(a, uint32(kL)))
	if 1073741823 < ex {
		goto bS
	}
	kM = m.G5
	*(*int32)(unsafe.Add(a, uint32(kM))) = ex + 1
bS:
	ey = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ey
	dp = ey
bR:
	if l2 != 0 {
		al = dp
		goto r
	}
	kN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if kN != 0 {
		al = dp
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	cG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cG + 116170
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cG + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cG + 123923
	kO = m.G10
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	kQ = m.Env.PyErr_Format(m, kP, cG+123345, b+48)
	a = m.M
	goto x
ab:
	dn = *(*int32)(unsafe.Add(a, uint32(l1)))
	ev = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < ev {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(dn))) = ev + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dn
	goto aa
bx:
	dm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < eu {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = eu + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dm
	goto ab
ar:
	dr = *(*int32)(unsafe.Add(a, uint32(l1)))
	eC = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < eC {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = eC + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dr
	if dq != 0 {
		al = dq
		goto r
	}
	kR = m.G5
	eD = *(*int32)(unsafe.Add(a, uint32(kR)))
	if 1073741823 < eD {
		goto bW
	}
	kS = m.G5
	*(*int32)(unsafe.Add(a, uint32(kS))) = eD + 1
bW:
	eE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eE
	al = eE
	goto r
bQ:
	cI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < eB {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = eB + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cI
	dq = cI
	goto ar
bz:
	eI = aD + 7301
	goto bA
bB:
	eJ = 1
	goto bC
bD:
	eK = aD + 123923
	goto bE
bL:
	dt = *(*int32)(unsafe.Add(a, uint32(O)+8))
	du = *(*int32)(unsafe.Add(a, uint32(O)+12))
	eQ = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < eQ {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = eQ + 1
bY:
	eR = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < eR {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = eR + 1
bZ:
	eS = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eS {
		goto as
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eT
	if eT != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
as:
	bF = dt
	eU = b + 80
	aE = du
	eV = 1
	goto bM
bK:
	lb = m.G31
	if e == lb {
		goto at
	}
	lc = m.G30
	if e == lc {
		goto at
	}
	ld = m.G5
	if e != ld {
		goto b0
	}
at:
	le = m.G31
	fd = base.B2i32(e == le)
	goto an
b0:
	fa = 0
	fb = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if fa <= fb {
		fd = fb
		goto an
	}
	v = fa
	w = 3345
	goto b
bG:
	lg = m.G31
	if d == lg {
		goto au
	}
	lh = m.G30
	if d == lh {
		goto au
	}
	li = m.G5
	if d != li {
		goto b1
	}
au:
	lj = m.G31
	fh = base.B2i32(d == lj)
b2:
	if fh != 0 {
		goto b3
	}
	fi = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[3])))
	dv = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[26])))
	ll = *(*int32)(unsafe.Add(a, uint32(dv)+12))
	bG = m.Env.X_PyDict_GetItem_KnownHash(m, lk, dv, ll)
	a = m.M
	if bG == 0 {
		goto b4
	}
	fj = 0
	fk = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < fk {
		dh = fj
		di = bG
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = fk + 1
	dh = fj
	di = bG
	goto o
b1:
	ff = 0
	fg = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if ff <= fg {
		fh = fg
		goto b2
	}
	v = ff
	w = 3349
	goto b
b3:
	fo = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fo {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fo + 1
b5:
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bH
	lp = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	H = m.Env.PyObject_VectorcallMethod(m, lq, b+80, int32(-2147483647), bH)
	a = m.M
	fp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fp {
		goto av
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fq
	if fq != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
av:
	if H != 0 {
		goto b6
	}
	v = bH
	w = 3353
	goto b
b4:
	fl = m.Env.PyErr_Occurred(m)
	a = m.M
	if fl == 0 {
		goto aw
	}
	lm = m.G11
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	lo = m.Env.PyErr_GivenExceptionMatches(m, fl, ln)
	a = m.M
	if lo != 0 {
		goto b7
	}
	v = 0
	w = 3350
	goto b
aw:
	fm = 0
	fn = Fn410(m, dv)
	a = m.M
	if fn != 0 {
		er = fm
		es = fn
		goto G
	}
	v = fm
	w = 3350
	goto b
b7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aw
b6:
	lr = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[28])))
	if H != fr {
		goto b8
	}
	bI = 1
s:
	fv = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fv {
		goto ax
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fw
	if fw != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ax:
	if bI == 0 {
		goto b9
	}
	fx = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[3])))
	dw = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[29])))
	ly = *(*int32)(unsafe.Add(a, uint32(dw)+12))
	bJ = m.Env.X_PyDict_GetItem_KnownHash(m, lx, dw, ly)
	a = m.M
	if bJ == 0 {
		goto ca
	}
	fy = 0
	fz = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < fz {
		dh = fy
		di = bJ
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = fz + 1
	dh = fy
	di = bJ
	goto o
ay:
	jN = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < jN {
		aV = cW
		aW = e
		aX = cX
		aY = cY
		aZ = cZ
		a0 = c0
		a1 = c1
		a2 = c2
		a3 = c3
		a4 = c4
		goto i
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = jO
	if jO != 0 {
		aV = cW
		aW = e
		aX = cX
		aY = cY
		aZ = cZ
		a0 = c0
		a1 = c1
		a2 = c2
		a3 = c3
		a4 = c4
		goto i
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
	aV = cW
	aW = e
	aX = cX
	aY = cY
	aZ = cZ
	a0 = c0
	a1 = c1
	a2 = c2
	a3 = c3
	a4 = c4
	goto i
t:
	jr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jr {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = jr + 1
cb:
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d3
	ok = m.G1
	ol = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	p = m.Env.PyObject_VectorcallMethod(m, ol, b+80, int32(-2147483647), d3)
	a = m.M
	js = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < js {
		goto az
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = jt
	if jt != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
az:
	if p != 0 {
		goto cc
	}
	x = r
	y = c
	z = d3
	A = ac
	B = ag
	C = ad
	D = 3382
	E = ae
	F = af
	G = ab
	goto a
aA:
	ab = jn
	ac = jk
	r = jq
	ad = jm
	ae = jo
	af = jp
	ag = jl
	goto t
aB:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	jk = jd
	jl = je
	jm = jf
	jn = jg
	jo = jh
	jp = ji
	jq = jj
	goto aA
cd:
	hz = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < hz {
		goto aC
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = hA
	if hA != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aC:
	hB = b + 80 | 4
	g = hp
	Q = 0
P:
	hC = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[3])))
	dN = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[31])))
	mY = *(*int32)(unsafe.Add(a, uint32(dN)+12))
	bY = m.Env.X_PyDict_GetItem_KnownHash(m, mX, dN, mY)
	a = m.M
	if bY == 0 {
		goto ce
	}
	hD = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < hD {
		R = bY
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = hD + 1
	R = bY
aD:
	m2 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	m3 = m.G43
	if m2 == m3 {
		goto cf
	}
	bZ = R
	aO = 0
	hK = -2147483645
	hL = hB
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aO
	f = Fn399(m, bZ, hL, hK)
	a = m.M
	if aO == 0 {
		goto Q
	}
	hM = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < hM {
		goto Q
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = hN
	if hN != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
Q:
	hO = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < hO {
		goto aE
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = hP
	if hP != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
aE:
	hQ = 0
	if f != 0 {
		goto ch
	}
	x = e
	y = c
	z = hQ
	A = j
	B = h
	C = g
	D = 3375
	E = i
	F = k
	G = Q
	goto a
aF:
	hy = 0
	a5 = e
	a6 = c
	a7 = hy
	a8 = hq
	a9 = hr
	ba = hs
	bb = hy
	bc = ht
	bd = hu
	be = hv
	bf = hw
	bg = hx
	goto p
ci:
	mP = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[32])))
	mQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hf = *(*int32)(unsafe.Add(a, uint32(mQ)+72))
	if hf == 0 {
		goto cj
	}
	mR = m.T0[hf].(func(*base.Module, int32, int32) int32)(m, c, he)
	a = m.M
	i = mR
ck:
	if i != 0 {
		goto cl
	}
	cQ = 0
	x = e
	y = c
	z = cQ
	A = j
	B = h
	C = cQ
	D = 3369
	E = cQ
	F = k
	G = cQ
	goto a
aG:
	bX = 0
	hq = hb
	hr = hc
	hs = bX
	ht = hd
	hu = bX
	hv = bX
	hw = bX
	hx = bX
	goto aF
aH:
	gY = 3367
	mD = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[33])))
	X = Fn382(m, mE)
	a = m.M
	if X != 0 {
		goto cm
	}
	v = 0
	w = gY
	goto b
R:
	aL = 0
	cW = dE
	cX = aL
	cY = aL
	cZ = aL
	c0 = dF
	c1 = dG
	c2 = aL
	c3 = aL
	c4 = aL
	c5 = dH
	goto ay
j:
	dE = 0
	dF = bS
	dG = bT
	dH = bU
	goto R
b8:
	fs = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ls = m.G36
	if fs != ls {
		goto cn
	}
	lt = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if lt&-6 != 8 {
		bI = 0
		goto s
	}
	lw = *(*int32)(unsafe.Add(a, uint32(H)+12))
	bI = base.B2i32(lw == 1)
	goto s
cn:
	lu = m.G35
	if fs == lu {
		oB = *(*float64)(unsafe.Add(a, uint32(H)+8))
		bI = base.F64_eq(oB, float64(1))
		goto s
	}
	ft = 0
	lv = m.Env.PyObject_RichCompare(m, H, fr, int32(2))
	a = m.M
	fu = Fn423(m, lv)
	a = m.M
	if ft <= fu {
		bI = fu
		goto s
	}
	bS = ft
	bT = 3353
	bU = H
	goto j
b9:
	lC = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[14])))
	lD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fD = *(*int32)(unsafe.Add(a, uint32(lD)+72))
	if fD == 0 {
		goto co
	}
	lE = m.T0[fD].(func(*base.Module, int32, int32) int32)(m, d, fC)
	a = m.M
	an = lE
cp:
	if an != 0 {
		goto cq
	}
	v = bH
	w = 3357
	goto b
ca:
	fA = m.Env.PyErr_Occurred(m)
	a = m.M
	if fA == 0 {
		goto cr
	}
	lz = m.G11
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	lB = m.Env.PyErr_GivenExceptionMatches(m, fA, lA)
	a = m.M
	if lB == 0 {
		kf = bH
		goto ag
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cr:
	dx = 0
	fB = Fn410(m, dw)
	a = m.M
	if fB == dx {
		kf = dx
		goto ag
	}
	er = dx
	es = fB
	goto G
co:
	lF = m.Env.PyObject_GetAttr(m, d, fC)
	a = m.M
	an = lF
	goto cp
cq:
	fE = 0
	lG = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[28])))
	fF = Fn546(m, an, lH, 1)
	a = m.M
	if !(fE <= fF) {
		bS = fE
		bT = 3357
		bU = an
		goto j
	}
	fG = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fG {
		goto aI
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fH
	if fH != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aI:
	if fF == 0 {
		goto cs
	}
	fI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fI {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fI + 1
ct:
	lI = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[10])))
	bK = Fn382(m, lJ)
	a = m.M
	if bK != 0 {
		goto cu
	}
	aF = 0
	gq = c
	gr = aF
	gs = aF
	gt = 3358
	gu = aF
	gv = aF
	gw = aF
	gx = aF
cv:
	gy = 0
	as = gy
	at = gq
	au = gr
	av = gs
	aw = gt
	ax = gu
	ay = gv
	az = gw
	aA = gx
	aB = gy
	goto c
aJ:
	v = 0
	w = 3364
	goto b
cw:
	mv = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[16])))
	mw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gA = *(*int32)(unsafe.Add(a, uint32(mw)+72))
	if gA == 0 {
		goto cx
	}
	mx = m.T0[gA].(func(*base.Module, int32, int32) int32)(m, d, gz)
	a = m.M
	aq = mx
cy:
	if aq == 0 {
		goto aK
	}
	gB = m.Env.PyObject_Size(m, aq)
	a = m.M
	if gB == -1 {
		gX = aq
		goto aL
	}
	gC = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gC {
		goto aM
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gD
	if gD != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aM:
	aI = m.Env.PyLong_FromSsize_t(m, gB)
	a = m.M
	if aI == 0 {
		goto aK
	}
	aJ = Fn625(m, W, aI)
	a = m.M
	if aJ == 0 {
		gX = aI
		goto aL
	}
	gE = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gE {
		goto aN
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gF
	if gF != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aN:
	gG = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gG {
		goto aO
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = gH
	if gH != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aO:
	gI = 0
	mz = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[28])))
	bO = Fn393(m, aJ, mA, 1, gI)
	a = m.M
	if bO != 0 {
		goto cz
	}
	ar = 0
	c6 = ar
	c7 = t
	c8 = gI
	c9 = ar
	da = aJ
	db = cO
	dc = ar
	dd = ar
	de = ar
	df = ar
	dg = ar
	goto ak
cs:
	lM = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[16])))
	lN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(lN)+72))
	if fR == 0 {
		goto cA
	}
	lO = m.T0[fR].(func(*base.Module, int32, int32) int32)(m, d, fQ)
	a = m.M
	ao = lO
cB:
	if ao == 0 {
		goto ah
	}
	dy = 0
	o = Fn538(m, ao, dy, dy)
	a = m.M
	if o != 0 {
		goto cC
	}
	bS = dy
	bT = 3362
	bU = ao
	goto j
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bK
	fJ = m.G1
	lK = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = lK
	lL = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	fK = m.Env.PyObject_VectorcallMethod(m, lL, b+80, int32(-2147483645), int32(0))
	a = m.M
	fL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fL {
		goto aP
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fM
	if fM != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aP:
	fN = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < fN {
		goto aQ
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = fO
	if fO != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
aQ:
	fP = 0
	if fK != 0 {
		er = fP
		es = fK
		goto G
	}
	v = fP
	w = 3358
	goto b
cA:
	lP = m.Env.PyObject_GetAttr(m, d, fQ)
	a = m.M
	ao = lP
	goto cB
cC:
	fS = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fS {
		goto aR
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fT
	if fT != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aR:
	lQ = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[35])))
	if o != fU {
		goto cD
	}
	cL = 1
S:
	f3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < f3 {
		goto aS
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = f4
	if f4 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aS:
	if cL == 0 {
		goto aH
	}
	l8 = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[16])))
	l9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f6 = *(*int32)(unsafe.Add(a, uint32(l9)+72))
	if f6 == 0 {
		goto cE
	}
	ma = m.T0[f6].(func(*base.Module, int32, int32) int32)(m, d, f5)
	a = m.M
	V = ma
cF:
	if V == 0 {
		goto ah
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+56))
	if f8 == 0 {
		goto cG
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+4))
	if f9 != 0 {
		goto cH
	}
cG:
	mc = *(*int32)(unsafe.Add(a, uint32(f7)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = mc
	md = m.G1
	me = m.G10
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	mg = m.Env.PyErr_Format(m, mf, md+81690, b+32)
	a = m.M
cI:
	hb = V
	hc = 0
	hd = 3362
	goto aG
cD:
	lR = m.G5
	if o == lR {
		cL = 0
		goto S
	}
	lS = *(*int32)(unsafe.Add(a, uint32(o)+4))
	lT = m.G17
	if lS != lT {
		goto cJ
	}
	lU = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if lU != 1 {
		goto cK
	}
	bL = *(*int32)(unsafe.Add(a, uint32(o)+16))
	dz = bL & 32
	fV = int32(uint32(bL)>>2) & 7
	if fV == 1 {
		goto cL
	}
	if fV != 2 {
		goto cM
	}
	if dz == 0 {
		goto cN
	}
	if bL&64 != 0 {
		goto cO
	}
	fW = 28
cP:
	lV = int32(*(*uint16)(unsafe.Add(a, uint32(o+fW))))
	bM = lV
u:
	if bM == 49 {
		f0 = 1
		goto cQ
	}
cK:
	f0 = 0
cQ:
	cL = f0
	goto S
cJ:
	f1 = 0
	l7 = m.Env.PyObject_RichCompare(m, o, fU, int32(2))
	a = m.M
	f2 = Fn423(m, l7)
	a = m.M
	if f1 <= f2 {
		cL = f2
		goto S
	}
	aG = 0
	aV = o
	aW = e
	aX = aG
	aY = aG
	aZ = aG
	a0 = f1
	a1 = 3362
	a2 = aG
	a3 = aG
	a4 = aG
	goto i
cM:
	if dz == 0 {
		goto cR
	}
	if bL&64 != 0 {
		goto cS
	}
	fY = 28
cT:
	fZ = o + fY
cU:
	l6 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	bM = l6
	goto u
cN:
	lZ = *(*int32)(unsafe.Add(a, uint32(o)+28))
	l4 = int32(*(*uint16)(unsafe.Add(a, uint32(lZ))))
	bM = l4
	goto u
cL:
	if dz == 0 {
		goto cV
	}
	if bL&64 != 0 {
		goto cW
	}
	fX = 28
cX:
	lW = int32(*(*uint8)(unsafe.Add(a, uint32(o+fX))))
	bM = lW
	goto u
cO:
	fW = 20
	goto cP
cV:
	lX = *(*int32)(unsafe.Add(a, uint32(o)+28))
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(lX))))
	bM = lY
	goto u
cW:
	fX = 20
	goto cX
cR:
	l5 = *(*int32)(unsafe.Add(a, uint32(o)+28))
	fZ = l5
	goto cU
cS:
	fY = 20
	goto cT
cE:
	mb = m.Env.PyObject_GetAttr(m, d, f5)
	a = m.M
	V = mb
	goto cF
cY:
	ga = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ga {
		goto aT
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gb
	if gb != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aT:
	mj = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[16])))
	mk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(mk)+72))
	if gd == 0 {
		goto cZ
	}
	ml = m.T0[gd].(func(*base.Module, int32, int32) int32)(m, d, gc)
	a = m.M
	ap = ml
c0:
	cM = 0
	cN = 3362
	if ap == cM {
		bS = cM
		bT = cN
		bU = P
		goto j
	}
	ge = m.Env.PyObject_Size(m, ap)
	a = m.M
	if ge != -1 {
		goto c1
	}
	dE = ap
	dF = cM
	dG = cN
	dH = P
	goto R
cH:
	mh = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[36])))
	P = m.T0[f9].(func(*base.Module, int32, int32) int32)(m, V, mi)
	a = m.M
	if P != 0 {
		goto cY
	}
	goto cI
cZ:
	mm = m.Env.PyObject_GetAttr(m, d, gc)
	a = m.M
	ap = mm
	goto c0
c1:
	gf = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gf {
		goto aU
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gg
	if gg != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aU:
	mn = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[37])))
	aH = Fn725(m, mo, ge+-1)
	a = m.M
	if aH == 0 {
		bS = cM
		bT = cN
		bU = P
		goto j
	}
	gh = 0
	gi = Fn755(m, P, aH)
	a = m.M
	if !(gh <= gi) {
		dE = aH
		dF = gh
		dG = cN
		dH = P
		goto R
	}
	gj = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gj {
		goto aV
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gk
	if gk != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aV:
	gl = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gl {
		goto aW
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gm
	if gm != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aW:
	if gi == 0 {
		goto aH
	}
	mp = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[38])))
	t = Fn382(m, mq)
	a = m.M
	if t == 0 {
		goto aJ
	}
	mr = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[8])))
	ms = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gp = *(*int32)(unsafe.Add(a, uint32(ms)+72))
	if gp == 0 {
		goto c2
	}
	mt = m.T0[gp].(func(*base.Module, int32, int32) int32)(m, d, gn)
	a = m.M
	W = mt
c3:
	cO = 3364
	dA = 0
	if W != 0 {
		goto cw
	}
	bN = 0
	gq = t
	gr = dA
	gs = bN
	gt = cO
	gu = bN
	gv = bN
	gw = bN
	gx = bN
	goto cv
c2:
	mu = m.Env.PyObject_GetAttr(m, d, gn)
	a = m.M
	W = mu
	goto c3
cx:
	my = m.Env.PyObject_GetAttr(m, d, gz)
	a = m.M
	aq = my
	goto cy
aK:
	aK = 0
	as = W
	at = t
	au = dA
	av = aK
	aw = cO
	ax = aK
	ay = aK
	az = aK
	aA = aK
	aB = aK
	goto c
aL:
	bR = 0
	as = W
	at = t
	au = dA
	av = bR
	aw = cO
	ax = bR
	ay = bR
	az = bR
	aA = bR
	aB = gX
	goto c
cz:
	gJ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < gJ {
		goto aX
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = gK
	if gK != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aX:
	mB = *(*int32)(unsafe.Add(a, uint32(t)+4))
	mC = m.G43
	if mB == mC {
		goto c4
	}
	dD = 0
	bP = t
	gP = b + 84
	gQ = -2147483647
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dD
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bO
	cP = Fn399(m, bP, gP, gQ)
	a = m.M
	Fn368(m, dD)
	a = m.M
	gR = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < gR {
		goto aY
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = gS
	if gS != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
aY:
	gT = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < gT {
		goto aZ
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = gU
	if gU != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
aZ:
	if cP == 0 {
		goto aJ
	}
	gV = *(*int32)(unsafe.Add(a, uint32(e)))
	if gV <= 1073741823 {
		goto c6
	}
	bQ = 0
	ab = 0
	ac = bQ
	r = cP
	ad = bQ
	ae = bQ
	af = bQ
	ag = bQ
	goto t
c4:
	dB = *(*int32)(unsafe.Add(a, uint32(t)+8))
	dC = *(*int32)(unsafe.Add(a, uint32(t)+12))
	gL = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < gL {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = gL + 1
c7:
	gM = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < gM {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = gM + 1
c8:
	gN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gN {
		goto a0
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gO
	if gO != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
a0:
	dD = dC
	bP = dB
	gP = b + 80
	gQ = 2
	goto c5
c6:
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gW
	s = 0
	if gW == s {
		jd = s
		je = s
		jf = s
		jg = s
		jh = s
		ji = s
		jj = cP
		goto aB
	}
	ab = s
	ac = s
	r = cP
	ad = s
	ae = s
	af = s
	ag = s
	goto t
cm:
	mF = *(*int32)(unsafe.Add(a, uint32(X)+4))
	mG = m.G43
	if mF == mG {
		goto c9
	}
	bV = X
	dK = 0
	g3 = b + 84
	g4 = -2147483647
da:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dK
	h = Fn399(m, bV, g3, g4)
	a = m.M
	Fn368(m, dK)
	a = m.M
	g5 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < g5 {
		goto a1
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = g6
	if g6 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
a1:
	dL = 0
	if h == dL {
		v = dL
		w = gY
		goto b
	}
	mH = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[39])))
	mI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	g8 = *(*int32)(unsafe.Add(a, uint32(mI)+72))
	if g8 == 0 {
		goto db
	}
	mJ = m.T0[g8].(func(*base.Module, int32, int32) int32)(m, h, g7)
	a = m.M
	j = mJ
dc:
	if j != 0 {
		goto dd
	}
	bW = 0
	x = e
	y = c
	z = dL
	A = bW
	B = h
	C = bW
	D = 3368
	E = bW
	F = bW
	G = bW
	goto a
c9:
	dI = *(*int32)(unsafe.Add(a, uint32(X)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(X)+12))
	gZ = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < gZ {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = gZ + 1
de:
	g0 = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < g0 {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(dI))) = g0 + 1
df:
	g1 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < g1 {
		goto a2
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = g2
	if g2 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
a2:
	bV = dI
	dK = dJ
	g3 = b + 80
	g4 = 2
	goto da
db:
	mK = m.Env.PyObject_GetAttr(m, h, g7)
	a = m.M
	j = mK
	goto dc
dd:
	mL = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[40])))
	mM = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ha = *(*int32)(unsafe.Add(a, uint32(mM)+72))
	if ha == 0 {
		goto dg
	}
	mN = m.T0[ha].(func(*base.Module, int32, int32) int32)(m, h, g9)
	a = m.M
	k = mN
dh:
	if k != 0 {
		goto ci
	}
	hb = j
	hc = h
	hd = 3368
	goto aG
dg:
	mO = m.Env.PyObject_GetAttr(m, h, g9)
	a = m.M
	k = mO
	goto dh
cj:
	mS = m.Env.PyObject_GetAttr(m, c, he)
	a = m.M
	i = mS
	goto ck
cl:
	hg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hg {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = hg + 1
di:
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dM
	mT = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	aM = m.Env.PyObject_VectorcallMethod(m, mU, b+80, int32(-2147483647), dM)
	a = m.M
	hh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hh {
		goto a3
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hi
	if hi != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a3:
	if aM == 0 {
		hj = 0
		x = e
		y = c
		z = dM
		A = j
		B = h
		C = hj
		D = 3373
		E = i
		F = k
		G = hj
		goto a
	}
	hk = 0
	aN = Fn394(m, i, aM, hk)
	a = m.M
	if aN == 0 {
		hl = 0
		cg = e
		ch = c
		ci = b
		cj = j
		ck = h
		cl = hk
		cm = hl
		cn = 3373
		co = i
		cp = k
		cq = hl
		cr = aM
		goto I
	}
	hm = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < hm {
		goto a4
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = hn
	if hn != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
a4:
	ho = 0
	mV = m.G1
	mW = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[42])))
	hp = Fn547(m, aN, mW, 2, ho)
	a = m.M
	if hp != 0 {
		goto cd
	}
	hq = aN
	hr = h
	hs = ho
	ht = 3373
	hu = 0
	hv = i
	hw = k
	hx = j
	goto aF
ce:
	hE = m.Env.PyErr_Occurred(m)
	a = m.M
	if hE == 0 {
		goto dj
	}
	mZ = m.G11
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	m1 = m.Env.PyErr_GivenExceptionMatches(m, hE, m0)
	a = m.M
	if m1 == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dj:
	hF = Fn410(m, dN)
	a = m.M
	if hF == 0 {
		goto al
	}
	R = hF
	goto aD
cf:
	dO = *(*int32)(unsafe.Add(a, uint32(R)+8))
	dP = *(*int32)(unsafe.Add(a, uint32(R)+12))
	hG = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < hG {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(dP))) = hG + 1
dk:
	hH = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < hH {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(dO))) = hH + 1
dl:
	hI = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hI {
		goto a5
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hJ
	if hJ != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
a5:
	bZ = dO
	aO = dP
	hK = 4
	hL = b + 80
	goto cg
ch:
	if Q == 0 {
		goto T
	}
	hR = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < hR {
		goto T
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = hS
	if hS != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
T:
	m4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m5 = m.G36
	if m4 != m5 {
		goto dm
	}
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if m6&2 != 0 {
		goto dn
	}
	hT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hT {
		aP = f
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = hT + 1
	aP = f
a6:
	hW = m.Env.PyObject_Str(m, aP)
	a = m.M
	if hW == 0 {
		ef = aP
		goto K
	}
	nb = *(*int32)(unsafe.Add(a, uint32(aP)))
	cR = hW
	dQ = nb
	dR = aP
do:
	if 1073741823 < dQ {
		Y = cR
		goto U
	}
	hX = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = hX
	if hX != 0 {
		Y = cR
		goto U
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
	Y = cR
U:
	hY = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if hY != -1 {
		goto dp
	}
	hZ = 0
	as = hZ
	at = Y
	au = h
	av = g
	aw = 3377
	ax = f
	ay = i
	az = k
	aA = j
	aB = hZ
	goto c
a7:
	if S == 0 {
		jS = hQ
		goto am
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	na = m.G17
	if m9 != na {
		aP = S
		goto a6
	}
	hU = *(*int32)(unsafe.Add(a, uint32(S)))
	if hU <= 1073741823 {
		goto dq
	}
	Y = S
	goto U
dm:
	m8 = m.Env.PyNumber_Absolute(m, f)
	a = m.M
	S = m8
	goto a7
dn:
	m7 = Fn596(m, f)
	a = m.M
	S = m7
	goto a7
dq:
	hV = hU + 1
	*(*int32)(unsafe.Add(a, uint32(S))) = hV
	cR = S
	dQ = hV
	dR = S
	goto do
dp:
	h0 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < h0 {
		goto a8
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = h1
	if h1 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
a8:
	n = m.Env.PyLong_FromSsize_t(m, hY)
	a = m.M
	if n == 0 {
		jS = 0
		goto am
	}
	nc = m.G5
	if n == nc {
		goto dr
	}
	nd = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ne = m.G36
	if nd != ne {
		goto V
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if 15 < uint32(h2) {
		goto ds
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if 15 < uint32(h3) {
		goto a9
	}
	nf = *(*int32)(unsafe.Add(a, uint32(i)+12))
	h4 = nf * (1 - h3&3)
	if h4 != 0 {
		goto dt
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < h5 {
		l = n
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = h5 + 1
	l = n
d:
	if l != 0 {
		goto du
	}
	h9 = 0
	as = h9
	at = n
	au = h
	av = g
	aw = 3377
	ax = f
	ay = i
	az = k
	aA = j
	aB = h9
	goto c
dr:
	nm = m.G5
	nn = m.Env.PyNumber_Subtract(m, nm, i)
	a = m.M
	l = nn
	goto d
V:
	nl = Fn421(m, n, i, 0)
	a = m.M
	l = nl
	goto d
a9:
	nj = m.G36
	h7 = *(*int32)(unsafe.Add(a, uint32(nj)+48))
	if h7 == 0 {
		goto V
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)+4))
	if h8 == 0 {
		goto V
	}
	nk = m.T0[h8].(func(*base.Module, int32, int32) int32)(m, n, i)
	a = m.M
	l = nk
	goto d
ds:
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if ni&1 == 0 {
		goto a9
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < h6 {
		l = n
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = h6 + 1
	l = n
	goto d
dt:
	ng = *(*int32)(unsafe.Add(a, uint32(n)+12))
	nh = m.Env.PyLong_FromSsize_t(m, ng*(1-h2&3)-h4)
	a = m.M
	l = nh
	goto d
du:
	ia = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ia {
		goto ba
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ib
	if ib != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ba:
	ic = *(*int32)(unsafe.Add(a, uint32(l)+4))
	no = m.G36
	np = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[28])))
	if ic != no {
		goto dv
	}
	dS = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if dS&1 == 0 {
		goto dw
	}
	nq = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	I = nq
k:
	if I == 0 {
		ef = l
		goto K
	}
	ij = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ij {
		goto bb
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ik
	if ik != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bb:
	il = 3377
	im = 0
	nA = m.G1
	nB = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[43])))
	nC = m.G5
	q = m.Env.PyNumber_Power(m, nB, I, nC)
	a = m.M
	if q != 0 {
		goto dx
	}
	as = im
	at = I
	au = h
	av = g
	aw = il
	ax = f
	ay = i
	az = k
	aA = j
	aB = 0
	goto c
dy:
	ih = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if ie != 0 {
		goto dz
	}
	ii = ih
dA:
	nz = m.Env.PyLong_FromLong(m, ii+-1)
	a = m.M
	I = nz
	goto k
dv:
	nw = m.G35
	if ic != nw {
		goto dB
	}
	oC = *(*float64)(unsafe.Add(a, uint32(l)+8))
	nx = m.Env.PyFloat_FromDouble(m, base.F64_add(oC, float64(-1)))
	a = m.M
	I = nx
	goto k
dw:
	ie = dS & 2
	ig = int32(uint32(dS) >> 3)
	if ig == 1 {
		goto dy
	}
	if ig != 2 {
		goto dC
	}
	ox = int64(*(*uint32)(unsafe.Add(a, uint32(l)+16)))
	oy = int64(*(*uint32)(unsafe.Add(a, uint32(l)+12)))
	kD = ox<<30 | oy
	if ie != 0 {
		goto dD
	}
	kE = kD
dE:
	nr = m.Env.PyLong_FromLongLong(m, kE+-1)
	a = m.M
	I = nr
	goto k
dC:
	ns = m.G36
	nt = *(*int32)(unsafe.Add(a, uint32(ns)+48))
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+4))
	nv = m.T0[nu].(func(*base.Module, int32, int32) int32)(m, l, id)
	a = m.M
	I = nv
	goto k
dD:
	kE = 0 - kD
	goto dE
dB:
	ny = m.Env.PyNumber_Subtract(m, l, id)
	a = m.M
	I = ny
	goto k
dz:
	ii = 0 - ih
	goto dA
dx:
	in = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < in {
		goto bc
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = io
	if io != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bc:
	ip = *(*int32)(unsafe.Add(a, uint32(q)+4))
	nD = m.G36
	nE = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[44])))
	if ip != nD {
		goto dF
	}
	dT = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if dT&1 == 0 {
		goto dG
	}
	ir = *(*int32)(unsafe.Add(a, uint32(q)))
	if ir <= 1073741823 {
		goto dH
	}
	Z = q
W:
	K = m.Env.PyNumber_Remainder(m, f, Z)
	a = m.M
	if K != 0 {
		goto dI
	}
	as = im
	at = Z
	au = h
	av = g
	aw = il
	ax = f
	ay = i
	az = k
	aA = j
	aB = 0
	goto c
bd:
	if 1073741823 < dU {
		Z = cS
		goto W
	}
	iv = dU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = iv
	if iv != 0 {
		Z = cS
		goto W
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	Z = cS
	goto W
v:
	if b0 == 0 {
		ef = q
		goto K
	}
	nN = *(*int32)(unsafe.Add(a, uint32(q)))
	cS = b0
	dU = nN
	goto bd
dF:
	nK = m.G35
	if ip != nK {
		goto dJ
	}
	oD = *(*float64)(unsafe.Add(a, uint32(q)+8))
	nL = m.Env.PyFloat_FromDouble(m, base.F64_mul(oD, float64(5)))
	a = m.M
	b0 = nL
	goto v
dG:
	if dT&-8 != 8 {
		goto dK
	}
	it = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if dT&2 != 0 {
		goto dL
	}
	iu = it
dM:
	nF = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(iu)*5)
	a = m.M
	b0 = nF
	goto v
dH:
	is = ir + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = is
	cS = q
	dU = is
	goto bd
dK:
	nG = m.G36
	nH = *(*int32)(unsafe.Add(a, uint32(nG)+48))
	nI = *(*int32)(unsafe.Add(a, uint32(nH)+8))
	nJ = m.T0[nI].(func(*base.Module, int32, int32) int32)(m, iq, q)
	a = m.M
	b0 = nJ
	goto v
dL:
	iu = 0 - it
	goto dM
dJ:
	nM = m.Env.PyNumber_Multiply(m, iq, q)
	a = m.M
	b0 = nM
	goto v
dI:
	iw = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < iw {
		goto be
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ix
	if ix != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
be:
	nO = m.G31
	if K == nO {
		goto bf
	}
	nP = m.G30
	if K == nP {
		goto bf
	}
	nQ = m.G5
	if K != nQ {
		goto dN
	}
bf:
	nR = m.G31
	iA = base.B2i32(K == nR)
dO:
	iB = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < iB {
		goto bg
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = iC
	if iC != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bg:
	if iA != 0 {
		goto dP
	}
	iD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	nS = m.G36
	nT = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[45])))
	if iD != nS {
		goto dQ
	}
	dV = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dV&1 == 0 {
		goto dR
	}
	iE = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < iE {
		b3 = aQ
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = iE + 1
	b3 = aQ
bh:
	jb = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < jb {
		g = b3
		Q = f
		goto P
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = jc
	if jc != 0 {
		g = b3
		Q = f
		goto P
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	g = b3
	Q = f
	goto P
dN:
	iy = 0
	iz = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	if iy <= iz {
		iA = iz
		goto dO
	}
	eg = e
	eh = c
	ei = j
	ej = h
	ek = g
	el = iy
	em = 3377
	en = i
	eo = k
	ep = f
	eq = K
	goto ai
l:
	if aS != 0 {
		b3 = aS
		goto bh
	}
	x = e
	y = c
	z = 0
	A = j
	B = h
	C = g
	D = 3379
	E = i
	F = k
	G = f
	goto a
bi:
	x = e
	y = c
	z = 0
	A = j
	B = h
	C = g
	D = 3380
	E = i
	F = k
	G = f
	goto a
bj:
	cW = u
	cX = j
	cY = h
	cZ = g
	c0 = i9
	c1 = 3380
	c2 = f
	c3 = i
	c4 = k
	c5 = ja
	goto ay
w:
	b1 = m.Env.PyNumber_Negative(m, g)
	a = m.M
	if b1 == 0 {
		d4 = u
		d5 = e
		d6 = aa
		d7 = j
		d8 = h
		d9 = g
		ea = L
		eb = dW
		ec = f
		ed = i
		ee = k
		goto L
	}
	oi = *(*int32)(unsafe.Add(a, uint32(u)+4))
	oj = m.G43
	if oi == oj {
		goto dS
	}
	b2 = u
	d2 = 0
	iX = -2147483645
	iY = hB
dT:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d2
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	cV = Fn399(m, b2, iY, iX)
	a = m.M
	Fn368(m, d2)
	a = m.M
	iZ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < iZ {
		goto bk
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = i0
	if i0 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bk:
	i1 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < i1 {
		goto bl
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = i2
	if i2 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bl:
	i3 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < i3 {
		goto bm
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = i4
	if i4 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
bm:
	i5 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < i5 {
		goto bn
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = i6
	if i6 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
bn:
	if cV == 0 {
		goto bi
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i7 {
		jk = j
		jl = h
		jm = g
		jn = f
		jo = i
		jp = k
		jq = cV
		goto aA
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = i8
	if i8 != 0 {
		ab = f
		ac = j
		r = cV
		ad = g
		ae = i
		af = k
		ag = h
		goto t
	}
	jd = j
	je = h
	jf = g
	jg = f
	jh = i
	ji = k
	jj = cV
	goto aB
bo:
	if 1073741823 < dZ {
		aa = cU
		goto w
	}
	iS = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = iS
	if iS != 0 {
		aa = cU
		goto w
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
	aa = cU
	goto w
X:
	iR = m.Env.PyObject_Str(m, aR)
	a = m.M
	if iR == 0 {
		i9 = L
		ja = aR
		goto bj
	}
	oh = *(*int32)(unsafe.Add(a, uint32(aR)))
	cU = iR
	dY = aR
	dZ = oh
	goto bo
dU:
	iP = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if iF != 0 {
		goto dV
	}
	iQ = iP
dW:
	og = m.Env.PyLong_FromLong(m, iQ+3)
	a = m.M
	aS = og
	goto l
dP:
	n2 = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[13])))
	u = Fn382(m, n3)
	a = m.M
	if u == 0 {
		goto bi
	}
	dW = 3380
	iH = 0
	n4 = m.G1
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[46])))
	J = Fn613(m, f, n5)
	a = m.M
	if J != 0 {
		goto dX
	}
	a5 = e
	a6 = c
	a7 = iH
	a8 = u
	a9 = h
	ba = g
	bb = 0
	bc = dW
	bd = f
	be = i
	bf = k
	bg = j
	goto p
dQ:
	nZ = m.G35
	if iD != nZ {
		goto dY
	}
	oE = *(*float64)(unsafe.Add(a, uint32(g)+8))
	n0 = m.Env.PyFloat_FromDouble(m, base.F64_add(oE, float64(3)))
	a = m.M
	aS = n0
	goto l
dR:
	iF = dV & 2
	iG = int32(uint32(dV) >> 3)
	if iG == 1 {
		goto dU
	}
	if iG != 2 {
		goto dZ
	}
	oz = int64(*(*uint32)(unsafe.Add(a, uint32(g)+16)))
	oA = int64(*(*uint32)(unsafe.Add(a, uint32(g)+12)))
	kF = oz<<30 | oA
	if iF != 0 {
		goto d0
	}
	kG = kF
d1:
	nU = m.Env.PyLong_FromLongLong(m, kG+3)
	a = m.M
	aS = nU
	goto l
dZ:
	nV = m.G36
	nW = *(*int32)(unsafe.Add(a, uint32(nV)+48))
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	nY = m.T0[nX].(func(*base.Module, int32, int32) int32)(m, g, aQ)
	a = m.M
	aS = nY
	goto l
d0:
	kG = 0 - kF
	goto d1
dY:
	n1 = m.Env.PyNumber_InPlaceAdd(m, g, aQ)
	a = m.M
	aS = n1
	goto l
dX:
	n6 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	n7 = m.G36
	if n6 != n7 {
		goto d2
	}
	iI = *(*int32)(unsafe.Add(a, uint32(J)))
	if iI <= 1073741823 {
		goto d3
	}
	L = J
Y:
	n9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	oa = m.G36
	if n9 != oa {
		goto d4
	}
	ob = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ob&2 != 0 {
		goto d5
	}
	iM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < iM {
		aR = f
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = iM + 1
	aR = f
	goto X
bp:
	if 1073741823 < dX {
		L = cT
		goto Y
	}
	iL = dX + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = iL
	if iL != 0 {
		L = cT
		goto Y
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	L = cT
	goto Y
d2:
	iK = m.Env.PyNumber_Long(m, J)
	a = m.M
	if iK != 0 {
		goto d6
	}
	i9 = 0
	ja = J
	goto bj
d3:
	iJ = iI + 1
	*(*int32)(unsafe.Add(a, uint32(J))) = iJ
	cT = J
	dX = iJ
	goto bp
d6:
	n8 = *(*int32)(unsafe.Add(a, uint32(J)))
	cT = iK
	dX = n8
	goto bp
bq:
	if T == 0 {
		d4 = u
		d5 = e
		d6 = iH
		d7 = j
		d8 = h
		d9 = g
		ea = L
		eb = dW
		ec = f
		ed = i
		ee = k
		goto L
	}
	oe = *(*int32)(unsafe.Add(a, uint32(T)+4))
	of = m.G17
	if oe != of {
		aR = T
		goto X
	}
	iN = *(*int32)(unsafe.Add(a, uint32(T)))
	if iN <= 1073741823 {
		goto d7
	}
	aa = T
	goto w
d4:
	od = m.Env.PyNumber_Absolute(m, f)
	a = m.M
	T = od
	goto bq
d5:
	oc = Fn596(m, f)
	a = m.M
	T = oc
	goto bq
d7:
	iO = iN + 1
	*(*int32)(unsafe.Add(a, uint32(T))) = iO
	cU = T
	dY = T
	dZ = iO
	goto bo
dV:
	iQ = 0 - iP
	goto dW
dS:
	d0 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	d1 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	iT = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < iT {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(d1))) = iT + 1
d8:
	iU = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < iU {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(d0))) = iU + 1
d9:
	iV = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < iV {
		goto br
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = iW
	if iW != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
br:
	b2 = d0
	d2 = d1
	iX = 4
	iY = b + 80
	goto dT
cc:
	ju = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ju {
		goto bs
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = jv
	if jv != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bs:
	jw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < jw {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = jw + 1
ea:
	om = m.G1
	on = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[47])))
	b4 = Fn382(m, on)
	a = m.M
	if b4 == 0 {
		jx = 0
		a5 = r
		a6 = p
		a7 = jx
		a8 = p
		a9 = ag
		ba = ad
		bb = jx
		bc = 3383
		bd = ab
		be = ae
		bf = af
		bg = ac
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b4
	oo = m.G1
	op = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	aT = m.Env.PyObject_VectorcallMethod(m, op, b+80, int32(-2147483646), int32(0))
	a = m.M
	jy = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < jy {
		goto bt
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = jz
	if jz != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bt:
	jA = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < jA {
		goto bu
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = jB
	if jB != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
bu:
	if aT != 0 {
		goto eb
	}
	jF = 0
	jG = 3383
ec:
	x = r
	y = p
	z = jF
	A = ac
	B = ag
	C = ad
	D = jG
	E = ae
	F = af
	G = ab
	goto a
ed:
	jH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < jH {
		goto bv
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = jI
	if jI != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bv:
	os = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[49])))
	ot = *(*int32)(unsafe.Add(a, uint32(p)+4))
	jK = *(*int32)(unsafe.Add(a, uint32(ot)+76))
	if jK == 0 {
		goto ee
	}
	ou = m.T0[jK].(func(*base.Module, int32, int32, int32) int32)(m, p, jJ, aT)
	a = m.M
	jL = ou
ef:
	if 0 <= jL {
		goto eg
	}
	x = aU
	y = p
	z = aT
	A = ac
	B = ag
	C = ad
	D = 3385
	E = ae
	F = af
	G = ab
	goto a
eb:
	jC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < jC {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = jC + 1
eh:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p
	oq = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	aU = m.Env.PyObject_VectorcallMethod(m, or, b+80, int32(-2147483646), int32(0))
	a = m.M
	jD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < jD {
		goto bw
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = jE
	if jE != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bw:
	if aU != 0 {
		goto ed
	}
	jF = aT
	jG = 3384
	goto ec
ee:
	ov = m.Env.PyObject_SetAttr(m, p, jJ, aT)
	a = m.M
	jL = ov
	goto ef
eg:
	jM = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < jM {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = jM + 1
ei:
	aj = aU
	bu = p
	bv = b
	bw = aT
	bx = ac
	by = ag
	bz = ad
	bA = aU
	bB = ae
	bC = af
	bD = ab
	goto e
bF:
	d4 = aV
	d5 = aW
	d6 = 0
	d7 = aX
	d8 = aY
	d9 = aZ
	ea = a0
	eb = a1
	ec = a2
	ed = a3
	ee = a4
	goto L
}
func Fn1686(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d int32
	b = m.G1
	c = m.G10
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	m.Env.PyErr_SetString(m, d, b+90548)
	a = m.M
	return 0
}
func Fn3681(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cH, iy, b, cI, by, bz, cJ, bA, cK, iz, iA, cL, iB, cM, iC, cN int32
	var a4, iD, bB, iE, bC, cO, bD, cP, iF, cQ, iG, cR, a5, iH, iI, iJ int32
	var a6, bE, h, cS, cT, cU, cV, iK, bF, iL, aA, cW, cX, iM, iN, iO int32
	var cY, bG, R, iP, cZ, iQ, c0, iR, iS, p, c1, c2, c3, iT, iU, bH int32
	var bI, c4, c5, c6, c7, c8, ai, aB, c9, iV, da, db, dc, dd, c, bJ int32
	var a7, iW, bK, S, iX, de, bL, df, bM, dg, iY, aj, q, r, dh, iZ int32
	var i0, i1, bN, aC, di, dj, dk, dl, dm, dn, i2, bO, i3, aD, do, dp int32
	var i4, i5, i6, bP, T, i7, dq, i8, dr, i9, ja, U, ds, dt, du, bQ int32
	var dv, dw, dx, dy, dz, jb, bR, jc, aE, dA, dB, jd, je, jf, dC, s int32
	var dD, jg, bS, jh, aF, dE, dF, ji, jj, jk, bT, bU, dG, V, jl, dH int32
	var jm, dI, jn, jo, W, dJ, dK, dL, dM, jp, jq, a8, dN, dO, dP, dQ int32
	var dR, dS, bV, dT, dU, dV, jr, bW, js, aG, dW, dX, jt, ju, jv, dY int32
	var t, jw, dZ, jx, d0, jy, jz, k, bX, d1, d2, jA, aH, jB, jC, bY int32
	var jD, jE, jF, u, jG, jH, jI, jJ, jK, bZ, d3, d4, d5, jL, aI, d6 int32
	var d7, d8, d9, ea, jM, b0, jN, aJ, eb, ec, jO, jP, jQ, ed, v, jR int32
	var ee, jS, ef, jT, jU, X, eg, eh, ei, ej, jV, b1, jW, aK, ek, el int32
	var jX, jY, jZ, em, w, j0, en, j1, eo, j2, j3, Y, ep, eq, er, es int32
	var j4, j5, aL, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, j6 int32
	var b2, j7, aM, eF, eG, j8, j9, ka, b3, Z, kb, eH, kc, eI, kd, ke int32
	var H, b4, b5, eJ, eK, eL, kf, b6, kg, aN, eM, eN, kh, ki, kj, b7 int32
	var aa, kk, eO, kl, eP, km, kn, ak, eQ, eR, eS, eT, ko, kp, aO, eU int32
	var eV, eW, eX, eY, eZ, e0, e1, e2, e3, al, e4, kq, kr, ks, kt, ku int32
	var kv, kw, e5, e6, e7, e8, e9, fa, fb, kx, b8, ky, aP, fc, fd, kz int32
	var kA, kB, fe, x, kC, ff, kD, fg, kE, kF, ab, fh, fi, fj, fk, kG int32
	var b9, kH, aQ, fl, fm, kI, kJ, kK, fn, y, kL, fo, kM, fp, kN, kO int32
	var ac, fq, fr, fs, ft, fu, kP, kQ, aR, fv, fw, fx, fy, fz, fA, fB int32
	var fC, fD, fE, kR, ca, kS, aS, fF, fG, kT, kU, kV, fH, cb, ad, kW int32
	var fI, kX, fJ, kY, kZ, ae, fK, fL, cc, fM, fN, fO, cd, ce, am, fP int32
	var k0, k1, fQ, fR, fS, fT, a9, I, k2, fU, k3, fV, k4, k5, z, J int32
	var fW, fX, k6, fY, k7, fZ, k8, k9, f0, cf, la, lb, lc, ld, f1, cg int32
	var ch, i, f2, f3, f4, le, lf, f5, f6, ba, f7, lg, f8, bb, f9, ga int32
	var aT, lh, li, lj, lk, ci, gb, gc, ll, lm, ln, gd, aU, ge, aV, gf int32
	var aW, aX, gg, gh, l, gi, gj, cj, lo, ck, an, aY, gk, gl, gm, gn int32
	var lp, gp, gq, lq, lr, ls, gr, gs, lt, lu, gt, gu, gv, gw, gx, n int32
	var j, bc, cl, lv, lw, gy, cm, gz, A, gA, lx, cn, gB, ly, lz, gC int32
	var gD, gE, gF, gG, gH, af, ao, ap, gI, lA, lB, gJ, aZ, gK, gL, gM int32
	var gN, gO, gP, gQ, lC, lD, lE, lF, lG, gR, a0, gS, gT, gU, gV, gW int32
	var gX, gY, gZ, g0, g1, g2, g3, g4, co, cp, bd, g5, g6, g7, g8, a1 int32
	var cq, aq, ar, g9, cr, ha, hb, hc, cs, d, e, f, g, ct, cu, cv int32
	var cw, cx, cy, be, hd, he, hf, hg, hh, hi, cz, bf, bg, hj, hk, hl int32
	var hm, B, C, D, E, F, o, hn, bh, ho, hp, hq, hr, hs, bi, ht int32
	var hu, hv, hw, hx, hy, lH, ag, K, lI, hz, lJ, lK, lL, lM, lN, cA int32
	var hA, cB, hB, lO, hC, cC, hD, lP, lQ, cD, hE, hF, hG, lR, lS, bj int32
	var hH, hI, hJ, hK, hL, as, bk, bl, lT, lU, bm, hM, hN, hO, hP, hQ int32
	var hR, cE, G, hS, bn, hT, hU, hV, hW, hX, hY, hZ, h0, L, N, O int32
	var P, Q, bo, h1, h2, ah, at, au, av, a2, bp, h3, h4, bq, h5, h6 int32
	var h7, lV, h8, cF, h9, cG, ia, ib, ic, aw, ax, ay, az, id, ie, ig int32
	var ih, ii, ij, br, ik, il, bs, im, in, bt, io, ip, iq, bu, lW, lX int32
	var lY, bv, ir, is, bw, it, iu, bx, iv, iw, ix, a3 int32
	var lZ, l4 int64
	_, _, _, _, _, _, _, _ = iJ, ks, lk, ln, ls, lE, lU, lY
	cH = 0
	iy = m.G0
	b = iy - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 0
	cI = m.G1
	lZ = *(*int64)(unsafe.Add(a, uint32(cI)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = lZ
	l4 = *(*int64)(unsafe.Add(a, uint32(cI)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l4
	if l3 == cH {
		goto W
	}
	by = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if by < 0 {
		goto u
	}
	if by == 0 {
		goto W
	}
	switch l2 {
	case 0:
		goto X
	case 1:
		goto Y
	case 2:
		goto bs
	default:
	}
bt:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a5 + 15008
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a5 + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a5 + 30434
	iH = m.G10
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	iJ = m.Env.PyErr_Format(m, iI, a5+123345, b+80)
	a = m.M
h:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bw == 0 {
		goto v
	}
	it = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < it {
		goto v
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = iu
	if iu != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
v:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bx == 0 {
		goto w
	}
	iv = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < iv {
		goto w
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = iw
	if iw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
w:
	ix = m.G1
	Fn3437(m, ix+14967, 340, ix+1025)
	a = m.M
	a3 = 0
i:
	m.G0 = b + 192
	return a3
u:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bv == 0 {
		goto h
	}
	ir = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ir {
		goto h
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = is
	if is != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
	goto h
Z:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = iq
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 2
	bu = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bu + 15008
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bu + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bu + 30434
	lW = m.G10
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	lY = m.Env.PyErr_Format(m, lX, bu+123345, b+112)
	a = m.M
	goto u
j:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+144))
	h = *(*int32)(unsafe.Add(a, uint32(b)+148))
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cS
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	cU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cU {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cU + 1
bu:
	cV = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[53])))
	bF = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[54])))
	iL = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, iK, bF, iL)
	a = m.M
	if aA == 0 {
		goto bv
	}
	cW = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cW {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = cW + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aA
	R = aA
bx:
	iP = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[54])))
	iQ = *(*int32)(unsafe.Add(a, uint32(R)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(iQ)+72))
	if c0 == 0 {
		goto by
	}
	iR = m.T0[c0].(func(*base.Module, int32, int32) int32)(m, R, cZ)
	a = m.M
	p = iR
bz:
	if p == 0 {
		goto aa
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < c1 {
		goto ab
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = c2
	if c2 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ab:
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = c3
	iT = *(*int32)(unsafe.Add(a, uint32(p)+4))
	iU = m.G43
	if iT == iU {
		goto bA
	}
	c8 = b + 164
	ai = c3
	aB = p
	c9 = -2147483647
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ai
	iV = Fn3427(m, aB, c8, c9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = iV
	if ai == 0 {
		goto x
	}
	da = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < da {
		goto x
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = db
	if db != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
x:
	dc = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dc {
		goto ac
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dd
	if dd != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ac:
	c = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if c != 0 {
		goto bC
	}
	bJ = 0
	ah = bJ
	at = h
	au = bJ
	av = bJ
	a2 = 346
k:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bp == 0 {
		goto y
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < h3 {
		goto y
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = h4
	if h4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
y:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bq == 0 {
		goto z
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < h5 {
		goto z
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = h6
	if h6 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
z:
	h7 = m.G1
	Fn3437(m, h7+14967, a2, h7+1025)
	a = m.M
	if ah != 0 {
		goto bD
	}
	aw = 0
	ax = at
	ay = au
	az = av
ad:
	if ay == 0 {
		goto A
	}
	id = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < id {
		goto A
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ie
	if ie != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
A:
	if az == 0 {
		goto B
	}
	ig = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ig {
		goto B
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ih
	if ih != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
B:
	if ax == 0 {
		goto C
	}
	ii = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ii {
		goto C
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ij
	if ij != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
C:
	br = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if br == 0 {
		goto D
	}
	ik = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ik {
		goto D
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = il
	if il != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
D:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bs == 0 {
		goto E
	}
	im = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < im {
		goto E
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = in
	if in != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
E:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bt == 0 {
		a3 = aw
		goto i
	}
	io = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < io {
		a3 = aw
		goto i
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = ip
	if ip != 0 {
		a3 = aw
		goto i
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	a3 = aw
	goto i
W:
	if l2 != 2 {
		goto bt
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l1)))
	cO = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < cO {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = cO + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cP {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = cP + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bD
	iF = m.G31
	cQ = *(*int32)(unsafe.Add(a, uint32(iF)))
	if 1073741823 < cQ {
		goto bG
	}
	iG = m.G31
	*(*int32)(unsafe.Add(a, uint32(iG))) = cQ + 1
bG:
	cR = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cR
	a6 = cR
	goto j
X:
	iz = m.G1
	iA = Fn3632(m, l3, l1+l2<<2, b+160, b+144, l2, by, iz+15008)
	a = m.M
	if iA < 0 {
		goto u
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cL != 0 {
		a4 = cL
		goto bH
	}
	iB = m.G31
	cM = *(*int32)(unsafe.Add(a, uint32(iB)))
	if 1073741823 < cM {
		goto bI
	}
	iC = m.G31
	*(*int32)(unsafe.Add(a, uint32(iC))) = cM + 1
bI:
	cN = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cN
	a4 = cN
bH:
	if 1 < uint32(l2) {
		a6 = a4
		goto j
	}
	iD = *(*int32)(unsafe.Add(a, uint32(b+144+l2<<2)))
	if iD == 0 {
		iq = l2
		goto Z
	}
	bB = l2 + 1
	if bB == 2 {
		a6 = a4
		goto j
	}
	iE = *(*int32)(unsafe.Add(a, uint32(b+144+bB<<2)))
	if iE == 0 {
		iq = bB
		goto Z
	}
	a6 = a4
	goto j
Y:
	bA = *(*int32)(unsafe.Add(a, uint32(l1)))
	cK = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < cK {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = cK + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bA
	goto X
bs:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < cJ {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = cJ + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bz
	goto Y
ae:
	if 1073741823 < cG {
		goto af
	}
	ic = cG + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = ic
	if ic != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
af:
	aw = h9
	ax = h8
	ay = ia
	az = ib
	goto ad
c:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if bo == 0 {
		ah = L
		at = N
		au = O
		av = P
		a2 = Q
		goto k
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < h1 {
		ah = L
		at = N
		au = O
		av = P
		a2 = Q
		goto k
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = h2
	if h2 != 0 {
		ah = L
		at = N
		au = O
		av = P
		a2 = Q
		goto k
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	ah = L
	at = N
	au = O
	av = P
	a2 = Q
	goto k
ag:
	h0 = 0
	L = h0
	N = h
	O = h0
	P = hZ
	Q = 346
	goto c
aa:
	hZ = 0
	goto ag
bv:
	cX = m.Env.PyErr_Occurred(m)
	a = m.M
	if cX == 0 {
		goto ah
	}
	iM = m.G11
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	iO = m.Env.PyErr_GivenExceptionMatches(m, cX, iN)
	a = m.M
	if iO != 0 {
		goto bL
	}
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cY
	hZ = cY
	goto ag
ah:
	bG = Fn3440(m, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bG
	if bG == 0 {
		goto aa
	}
	R = bG
	goto bx
bL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ah
by:
	iS = m.Env.PyObject_GetAttr(m, R, cZ)
	a = m.M
	p = iS
	goto bz
bA:
	bH = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(p)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < c4 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = c4 + 1
bM:
	c5 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < c5 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = c5 + 1
bN:
	c6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c6 {
		goto ai
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c7
	if c7 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ai:
	c8 = b + 160
	ai = bI
	aB = bH
	c9 = 2
	goto bB
bC:
	a7 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	iW = *(*int32)(unsafe.Add(a, uint32(a7)+92))
	bK = iW
bO:
	S = *(*int32)(unsafe.Add(a, uint32(bK)))
	if S == 0 {
		goto bP
	}
	iX = m.G5
	if S != iX {
		goto bQ
	}
bP:
	de = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	if de != 0 {
		bK = de
		goto bO
	}
	bL = 0
	aj = bL
	q = bL
	r = bL
bR:
	dh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dh {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dh + 1
bS:
	iZ = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = iZ
	i0 = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c
	bN = 0
	aC = m.Env.PyObject_VectorcallMethod(m, i1, b+160, int32(-2147483646), bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aC
	di = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < di {
		goto aj
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dj
	if dj != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aj:
	if aC != 0 {
		goto bT
	}
	dk = 0
	d = dk
	e = bN
	f = dk
	g = 348
a:
	ct = d
	cu = e
	cv = h
	cw = 0
	cx = f
	cy = g
ak:
	be = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if be == 0 {
		goto F
	}
	hd = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < hd {
		goto F
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = he
	if he != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
F:
	B = cu
	C = ct
	D = cv
	E = cw
	F = cx
	o = cy
d:
	hn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = hn
	bh = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bh == hn {
		goto G
	}
	ho = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ho {
		goto G
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = hp
	if hp != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
G:
	hq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = hq
	if C == hq {
		goto H
	}
	hr = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hr {
		goto H
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = hs
	if hs != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
H:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bi == 0 {
		goto I
	}
	ht = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ht {
		goto I
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = hu
	if hu != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
I:
	hv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = hv
	if B == hv {
		goto J
	}
	hw = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hw {
		goto J
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hx
	if hx != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
J:
	hy = *(*int32)(unsafe.Add(a, uint32(a7)+88))
	lH = m.G70
	if hy == 0 {
		G = o
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(hy)+4))
	K = *(*int32)(unsafe.Add(a, uint32(lH)))
	if ag == K {
		goto K
	}
	lI = *(*int32)(unsafe.Add(a, uint32(K)+4))
	hz = *(*int32)(unsafe.Add(a, uint32(lI)+84))
	if hz&67108864 == 0 {
		goto bU
	}
	lJ = Fn3633(m, ag, K)
	a = m.M
	cD = lJ
al:
	if cD == 0 {
		G = o
		goto e
	}
K:
	hE = m.G1
	Fn3437(m, hE+14967, o, hE+1025)
	a = m.M
	Fn3634(m, a7, b+180, b+184, b+188)
	a = m.M
	hF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hF {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hF + 1
bV:
	hG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hG
	lR = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c
	bj = m.Env.PyObject_VectorcallMethod(m, lS, b+160, int32(-2147483647), hG)
	a = m.M
	hH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hH {
		goto am
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hI
	if hI != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
am:
	if bj != 0 {
		goto bW
	}
	G = 371
e:
	hS = *(*int32)(unsafe.Add(a, uint32(a7)+92))
	bn = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = aj
	if bn == 0 {
		goto L
	}
	hT = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < hT {
		goto L
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = hU
	if hU != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
L:
	if q == 0 {
		goto M
	}
	hV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hV {
		goto M
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hW
	if hW != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
M:
	if r == 0 {
		L = c
		N = D
		O = E
		P = F
		Q = G
		goto c
	}
	hX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hX {
		L = c
		N = D
		O = E
		P = F
		Q = G
		goto c
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = hY
	if hY != 0 {
		L = c
		N = D
		O = E
		P = F
		Q = G
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	L = c
	N = D
	O = E
	P = F
	Q = G
	goto c
bQ:
	df = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < df {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = df + 1
bX:
	bM = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < dg {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = dg + 1
bY:
	iY = m.Env.PyException_GetTraceback(m, S)
	a = m.M
	aj = S
	q = bM
	r = iY
	goto bR
an:
	hm = 0
	B = hm
	C = hm
	D = h
	E = hj
	F = hk
	o = hl
	goto d
l:
	hj = bf
	hk = 0
	hl = bg
	goto an
N:
	bf = 0
	bg = cz
	goto l
ao:
	cz = 350
	goto N
ap:
	hi = 0
	B = hf
	C = hi
	D = h
	E = hg
	F = hi
	o = hh
	goto d
bT:
	dl = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dl {
		goto aq
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dm
	if dm != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aq:
	dn = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[53])))
	bO = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[57])))
	i3 = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, i2, bO, i3)
	a = m.M
	if aD == 0 {
		goto bZ
	}
	do = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < do {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = do + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aD
	T = aD
b1:
	i7 = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[58])))
	i8 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(i8)+72))
	if dr == 0 {
		goto b2
	}
	i9 = m.T0[dr].(func(*base.Module, int32, int32) int32)(m, T, dq)
	a = m.M
	U = i9
b3:
	if U != 0 {
		goto b4
	}
	ds = 0
	d = ds
	e = bN
	f = ds
	g = 350
	goto a
bZ:
	dp = m.Env.PyErr_Occurred(m)
	a = m.M
	if dp == 0 {
		goto b5
	}
	i4 = m.G11
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	i6 = m.Env.PyErr_GivenExceptionMatches(m, dp, i5)
	a = m.M
	if i6 == 0 {
		goto ao
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b5:
	bP = Fn3440(m, bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bP
	if bP == 0 {
		goto ao
	}
	T = bP
	goto b1
b2:
	ja = m.Env.PyObject_GetAttr(m, T, dq)
	a = m.M
	U = ja
	goto b3
b4:
	dt = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dt {
		goto ar
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = du
	if du != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ar:
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bQ
	dv = Fn3656(m, bE, U)
	a = m.M
	if !(bQ <= dv) {
		hf = U
		hg = bQ
		hh = 350
		goto ap
	}
	dw = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dw {
		goto as
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dx
	if dx != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
as:
	if dv == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c
	dy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dy {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dy + 1
b6:
	dz = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[53])))
	bR = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[59])))
	jc = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	aE = m.Env.X_PyDict_GetItem_KnownHash(m, jb, bR, jc)
	a = m.M
	if aE == 0 {
		goto b7
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dA {
		s = aE
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = dA + 1
	s = aE
at:
	dD = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[53])))
	bS = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[54])))
	jh = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	aF = m.Env.X_PyDict_GetItem_KnownHash(m, jg, bS, jh)
	a = m.M
	if aF == 0 {
		goto b8
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dE {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = dE + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aF
	V = aF
ca:
	jl = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[60])))
	jm = *(*int32)(unsafe.Add(a, uint32(V)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(jm)+72))
	if dI == 0 {
		goto cb
	}
	jn = m.T0[dI].(func(*base.Module, int32, int32) int32)(m, V, dH)
	a = m.M
	W = jn
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = W
	dJ = 351
	if W == 0 {
		ha = s
		hb = dJ
		goto au
	}
	dK = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dK {
		goto av
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dL
	if dL != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
av:
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dM
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = s
	jp = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c
	a8 = m.Env.PyObject_VectorcallMethod(m, jq, b+160, int32(-2147483644), dM)
	a = m.M
	dN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dN {
		goto aw
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dO
	if dO != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	dP = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dP {
		goto ax
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dQ
	if dQ != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ax:
	dR = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dR {
		goto ay
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dS
	if dS != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ay:
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bV
	if a8 == bV {
		aq = bV
		ar = dJ
		goto b
	}
	dT = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < dT {
		goto O
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = dU
	if dU != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
O:
	dV = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[53])))
	bW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[62])))
	js = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	aG = m.Env.X_PyDict_GetItem_KnownHash(m, jr, bW, js)
	a = m.M
	if aG == 0 {
		goto cd
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dW {
		t = aG
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = dW + 1
	t = aG
az:
	jw = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[63])))
	jx = *(*int32)(unsafe.Add(a, uint32(t)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(jx)+72))
	if d0 == 0 {
		goto ce
	}
	jy = m.T0[d0].(func(*base.Module, int32, int32) int32)(m, t, dZ)
	a = m.M
	k = jy
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = k
	bX = 355
	if k == 0 {
		aq = t
		ar = bX
		goto b
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d1 {
		goto aA
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d2
	if d2 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aA:
	jA = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[64])))
	jB = m.G5
	if aH != jB {
		goto cg
	}
	jC = m.G5
	if k != jC {
		goto m
	}
	aI = 1
n:
	d6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d6 {
		goto aB
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = d7
	if d7 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aB:
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = d8
	if aI == d8 {
		goto ch
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d9 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d9 + 1
ci:
	ea = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[53])))
	b0 = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[54])))
	jN = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	aJ = m.Env.X_PyDict_GetItem_KnownHash(m, jM, b0, jN)
	a = m.M
	if aJ == 0 {
		goto cj
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eb {
		v = aJ
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eb + 1
	v = aJ
aC:
	jR = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[65])))
	jS = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(jS)+72))
	if ef == 0 {
		goto ck
	}
	jT = m.T0[ef].(func(*base.Module, int32, int32) int32)(m, v, ee)
	a = m.M
	X = jT
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = X
	if X != 0 {
		goto cm
	}
	eg = 0
	B = c
	C = v
	D = h
	E = eg
	F = eg
	o = 356
	goto d
aD:
	cs = 0
	d = cs
	e = cs
	f = cs
	g = 351
	goto a
au:
	hc = 0
	d = ha
	e = hc
	f = hc
	g = hb
	goto a
aE:
	cr = 0
	d = cr
	e = cr
	f = cr
	g = 355
	goto a
b:
	g9 = 0
	d = g9
	e = aq
	f = g9
	g = ar
	goto a
b7:
	dB = m.Env.PyErr_Occurred(m)
	a = m.M
	if dB == 0 {
		goto cn
	}
	jd = m.G11
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	jf = m.Env.PyErr_GivenExceptionMatches(m, dB, je)
	a = m.M
	if jf == 0 {
		goto aD
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cn:
	dC = Fn3440(m, bR)
	a = m.M
	if dC == 0 {
		goto aD
	}
	s = dC
	goto at
b8:
	dF = m.Env.PyErr_Occurred(m)
	a = m.M
	if dF == 0 {
		goto aF
	}
	ji = m.G11
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	jk = m.Env.PyErr_GivenExceptionMatches(m, dF, jj)
	a = m.M
	if jk != 0 {
		goto co
	}
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bT
	d = s
	e = bT
	f = bT
	g = 351
	goto a
aF:
	bU = Fn3440(m, bS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bU
	if bU != 0 {
		V = bU
		goto ca
	}
	dG = 0
	d = s
	e = dG
	f = dG
	g = 351
	goto a
co:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aF
cb:
	jo = m.Env.PyObject_GetAttr(m, V, dH)
	a = m.M
	W = jo
	goto cc
cd:
	dX = m.Env.PyErr_Occurred(m)
	a = m.M
	if dX == 0 {
		goto cp
	}
	jt = m.G11
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	jv = m.Env.PyErr_GivenExceptionMatches(m, dX, ju)
	a = m.M
	if jv == 0 {
		goto aE
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cp:
	dY = Fn3440(m, bW)
	a = m.M
	if dY == 0 {
		goto aE
	}
	t = dY
	goto az
ce:
	jz = m.Env.PyObject_GetAttr(m, t, dZ)
	a = m.M
	k = jz
	goto cf
f:
	cq = 0
	d = cq
	e = cq
	f = cq
	g = a1
	goto a
cq:
	jL = m.Env.PyUnicode_Equal(m, k, aH)
	a = m.M
	aI = base.B2i32(jL != 0)
	goto n
m:
	u = m.Env.PyObject_RichCompare(m, k, aH, int32(2))
	a = m.M
	if u == 0 {
		a1 = bX
		goto f
	}
	jG = m.G31
	if u == jG {
		goto aG
	}
	jH = m.G30
	if u == jH {
		goto aG
	}
	jI = m.G5
	if u != jI {
		goto cr
	}
aG:
	jJ = m.G31
	bZ = base.B2i32(u == jJ)
cs:
	d3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d3 {
		goto aH
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = d4
	if d4 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aH:
	d5 = 0
	if bZ < d5 {
		aq = d5
		ar = bX
		goto b
	}
	aI = bZ
	goto n
cg:
	bY = *(*int32)(unsafe.Add(a, uint32(k)+4))
	jD = m.G35
	if bY == jD {
		goto m
	}
	jE = m.G36
	if bY != jE {
		goto ct
	}
	if k != aH {
		goto m
	}
	aI = 1
	goto n
ct:
	jF = m.G17
	if bY != jF {
		goto m
	}
	if k != aH {
		goto cq
	}
	aI = 1
	goto n
cr:
	jK = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	bZ = jK
	goto cs
o:
	g8 = 0
	d = g8
	e = c
	f = g8
	g = 356
	goto a
aI:
	cz = 358
	goto N
aJ:
	hf = H
	hg = 0
	hh = 358
	goto ap
g:
	e3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = e3
	al = *(*int32)(unsafe.Add(a, uint32(cT)+72))
	if al != 0 {
		goto cu
	}
	e4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e4 + 8872
	kq = m.G15
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	ks = m.Env.PyErr_Format(m, kr, e4+76954, b)
	a = m.M
	e7 = e3
cv:
	e8 = 0
	d = e8
	e = e7
	f = e8
	g = 360
	goto a
aK:
	m.Env.X_Py_Dealloc(m, e2)
	a = m.M
	goto g
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = c
	eD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eD {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eD + 1
cw:
	eE = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[53])))
	b2 = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[54])))
	j7 = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	aM = m.Env.X_PyDict_GetItem_KnownHash(m, j6, b2, j7)
	a = m.M
	if aM == 0 {
		goto cx
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eF {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = eF + 1
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aM
	Z = aM
cz:
	kb = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[65])))
	kc = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(kc)+72))
	if eI == 0 {
		goto cA
	}
	kd = m.T0[eI].(func(*base.Module, int32, int32) int32)(m, Z, eH)
	a = m.M
	H = kd
cB:
	b4 = 0
	b5 = 358
	if H == b4 {
		ha = b4
		hb = b5
		goto au
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eJ {
		goto aL
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eK
	if eK != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aL:
	eL = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[53])))
	b6 = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[54])))
	kg = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, kf, b6, kg)
	a = m.M
	if aN == 0 {
		goto cC
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eM {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = eM + 1
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aN
	aa = aN
cE:
	kk = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[66])))
	kl = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(kl)+72))
	if eP == 0 {
		goto cF
	}
	km = m.T0[eP].(func(*base.Module, int32, int32) int32)(m, aa, eO)
	a = m.M
	ak = km
cG:
	if ak != 0 {
		goto cH
	}
	d = b4
	e = H
	f = 0
	g = b5
	goto a
cj:
	ec = m.Env.PyErr_Occurred(m)
	a = m.M
	if ec == 0 {
		goto cI
	}
	jO = m.G11
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	jQ = m.Env.PyErr_GivenExceptionMatches(m, ec, jP)
	a = m.M
	if jQ == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cI:
	ed = Fn3440(m, b0)
	a = m.M
	if ed == 0 {
		goto o
	}
	v = ed
	goto aC
ck:
	jU = m.Env.PyObject_GetAttr(m, v, ee)
	a = m.M
	X = jU
	goto cl
cm:
	eh = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eh {
		goto aM
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ei
	if ei != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aM:
	ej = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[53])))
	b1 = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[54])))
	jW = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	aK = m.Env.X_PyDict_GetItem_KnownHash(m, jV, b1, jW)
	a = m.M
	if aK == 0 {
		goto cJ
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ek {
		w = aK
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = ek + 1
	w = aK
aN:
	j0 = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[67])))
	j1 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(j1)+72))
	if eo == 0 {
		goto cK
	}
	j2 = m.T0[eo].(func(*base.Module, int32, int32) int32)(m, w, en)
	a = m.M
	Y = j2
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = Y
	ep = 356
	if Y != 0 {
		goto cM
	}
	d = w
	e = c
	f = 0
	g = ep
	goto a
cJ:
	el = m.Env.PyErr_Occurred(m)
	a = m.M
	if el == 0 {
		goto cN
	}
	jX = m.G11
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	jZ = m.Env.PyErr_GivenExceptionMatches(m, el, jY)
	a = m.M
	if jZ == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cN:
	em = Fn3440(m, b1)
	a = m.M
	if em == 0 {
		goto o
	}
	w = em
	goto aN
cK:
	j3 = m.Env.PyObject_GetAttr(m, w, en)
	a = m.M
	Y = j3
	goto cL
cM:
	eq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eq {
		goto aO
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = er
	if er != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = X
	es = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = j4
	j5 = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c
	aL = m.Env.PyObject_VectorcallMethod(m, j5, b+160, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aL
	et = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < et {
		goto aP
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eu
	if eu != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aP:
	ev = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ev {
		goto aQ
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ew
	if ew != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aQ:
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ey {
		goto aR
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ez
	if ez != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aR:
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eA
	if aL == eA {
		aq = ex
		ar = ep
		goto b
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eB {
		goto g
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eC
	if eC == 0 {
		e2 = aL
		goto aK
	}
	goto g
cx:
	eG = m.Env.PyErr_Occurred(m)
	a = m.M
	if eG == 0 {
		goto cO
	}
	j8 = m.G11
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	ka = m.Env.PyErr_GivenExceptionMatches(m, eG, j9)
	a = m.M
	if ka == 0 {
		goto aI
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cO:
	b3 = Fn3440(m, b2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = b3
	if b3 == 0 {
		goto aI
	}
	Z = b3
	goto cz
cA:
	ke = m.Env.PyObject_GetAttr(m, Z, eH)
	a = m.M
	H = ke
	goto cB
cC:
	eN = m.Env.PyErr_Occurred(m)
	a = m.M
	if eN == 0 {
		goto cP
	}
	kh = m.G11
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	kj = m.Env.PyErr_GivenExceptionMatches(m, eN, ki)
	a = m.M
	if kj == 0 {
		goto aJ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cP:
	b7 = Fn3440(m, b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = b7
	if b7 == 0 {
		goto aJ
	}
	aa = b7
	goto cE
cF:
	kn = m.Env.PyObject_GetAttr(m, aa, eO)
	a = m.M
	ak = kn
	goto cG
cH:
	eQ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eQ {
		goto aS
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eR
	if eR != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aS:
	eS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = eS
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = H
	eT = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ko
	kp = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c
	aO = m.Env.PyObject_VectorcallMethod(m, kp, b+160, int32(-2147483644), eS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aO
	eU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eU {
		goto aT
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eV
	if eV != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	eW = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eW {
		goto aU
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eX
	if eX != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aU:
	eY = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eY {
		goto aV
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eZ
	if eZ != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aV:
	if aO == 0 {
		a1 = b5
		goto f
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < e0 {
		goto g
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = e1
	if e1 != 0 {
		goto g
	}
	e2 = aO
	goto aK
aW:
	if e9 == 0 {
		goto p
	}
	fa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fa {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fa + 1
cQ:
	fb = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[53])))
	b8 = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[54])))
	ky = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, kx, b8, ky)
	a = m.M
	if aP == 0 {
		goto cR
	}
	fc = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fc {
		x = aP
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = fc + 1
	x = aP
aX:
	kC = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[65])))
	kD = *(*int32)(unsafe.Add(a, uint32(x)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(kD)+72))
	if fg == 0 {
		goto cS
	}
	kE = m.T0[fg].(func(*base.Module, int32, int32) int32)(m, x, ff)
	a = m.M
	ab = kE
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ab
	fh = 361
	if ab != 0 {
		goto cU
	}
	d = c
	e = x
	f = 0
	g = fh
	goto a
cu:
	kt = m.G31
	if al == kt {
		goto aY
	}
	ku = m.G30
	if al == ku {
		goto aY
	}
	kv = m.G5
	if al != kv {
		goto cV
	}
aY:
	kw = m.G31
	e9 = base.B2i32(al == kw)
	goto aW
cV:
	e5 = 0
	e6 = m.Env.PyObject_IsTrue(m, al)
	a = m.M
	if e5 <= e6 {
		e9 = e6
		goto aW
	}
	e7 = e5
	goto cv
aZ:
	g7 = 0
	d = c
	e = g7
	f = g7
	g = 361
	goto a
a0:
	g6 = 0
	d = c
	e = g6
	f = g6
	g = fh
	goto a
p:
	fE = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[53])))
	ca = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[54])))
	kS = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	aS = m.Env.X_PyDict_GetItem_KnownHash(m, kR, ca, kS)
	a = m.M
	if aS == 0 {
		goto cW
	}
	fF = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fF {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = fF + 1
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aS
	ad = aS
cY:
	kW = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[58])))
	kX = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(kX)+72))
	if fJ == 0 {
		goto cZ
	}
	kY = m.T0[fJ].(func(*base.Module, int32, int32) int32)(m, ad, fI)
	a = m.M
	ae = kY
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ae
	if ae != 0 {
		goto c1
	}
	cz = 364
	goto N
cR:
	fd = m.Env.PyErr_Occurred(m)
	a = m.M
	if fd == 0 {
		goto c2
	}
	kz = m.G11
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	kB = m.Env.PyErr_GivenExceptionMatches(m, fd, kA)
	a = m.M
	if kB == 0 {
		goto aZ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c2:
	fe = Fn3440(m, b8)
	a = m.M
	if fe == 0 {
		goto aZ
	}
	x = fe
	goto aX
cS:
	kF = m.Env.PyObject_GetAttr(m, x, ff)
	a = m.M
	ab = kF
	goto cT
cU:
	fi = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fi {
		goto a1
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fj
	if fj != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
a1:
	fk = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[53])))
	b9 = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[54])))
	kH = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	aQ = m.Env.X_PyDict_GetItem_KnownHash(m, kG, b9, kH)
	a = m.M
	if aQ == 0 {
		goto c3
	}
	fl = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fl {
		y = aQ
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fl + 1
	y = aQ
a2:
	kL = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[69])))
	kM = *(*int32)(unsafe.Add(a, uint32(y)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(kM)+72))
	if fp == 0 {
		goto c4
	}
	kN = m.T0[fp].(func(*base.Module, int32, int32) int32)(m, y, fo)
	a = m.M
	ac = kN
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ac
	fq = 361
	if ac != 0 {
		goto c6
	}
	fr = 0
	B = y
	C = c
	D = h
	E = fr
	F = fr
	o = fq
	goto d
c3:
	fm = m.Env.PyErr_Occurred(m)
	a = m.M
	if fm == 0 {
		goto c7
	}
	kI = m.G11
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	kK = m.Env.PyErr_GivenExceptionMatches(m, fm, kJ)
	a = m.M
	if kK == 0 {
		goto a0
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c7:
	fn = Fn3440(m, b9)
	a = m.M
	if fn == 0 {
		goto a0
	}
	y = fn
	goto a2
c4:
	kO = m.Env.PyObject_GetAttr(m, y, fo)
	a = m.M
	ac = kO
	goto c5
c6:
	fs = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fs {
		goto a3
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ft
	if ft != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ab
	fu = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = kP
	kQ = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c
	aR = m.Env.PyObject_VectorcallMethod(m, kQ, b+160, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aR
	fv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fv {
		goto a4
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fw
	if fw != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a4:
	fx = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fx {
		goto a5
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fy
	if fy != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
a5:
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fA {
		goto a6
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fB
	if fB != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	if aR == 0 {
		hj = 0
		hk = fz
		hl = fq
		goto an
	}
	fC = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fC {
		goto p
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fD
	if fD != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	goto p
q:
	g5 = 0
	d = g5
	e = bd
	f = g5
	g = 364
	goto a
cW:
	fG = m.Env.PyErr_Occurred(m)
	a = m.M
	if fG == 0 {
		goto a7
	}
	kT = m.G11
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	kV = m.Env.PyErr_GivenExceptionMatches(m, fG, kU)
	a = m.M
	if kV != 0 {
		goto c8
	}
	fH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fH
	bd = fH
	goto q
a7:
	cb = Fn3440(m, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cb
	if cb != 0 {
		ad = cb
		goto cY
	}
	bd = 0
	goto q
c8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a7
cZ:
	kZ = m.Env.PyObject_GetAttr(m, ad, fI)
	a = m.M
	ae = kZ
	goto c0
c1:
	fK = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fK {
		goto a8
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fL
	if fL != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
a8:
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cc
	fM = Fn3656(m, bE, ae)
	a = m.M
	if fM < cc {
		bd = cc
		goto q
	}
	fN = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fN {
		goto a9
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fO
	if fO != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
a9:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cd
	if fM == cd {
		gH = cd
		goto ba
	}
	ce = 0
	am = Fn3627(m, h, ce, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = am
	if am != 0 {
		goto c9
	}
	bf = ce
	bg = 364
	goto l
r:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = c
	gI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gI {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gI + 1
da:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = af
	lA = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c
	gJ = 0
	aZ = m.Env.PyObject_VectorcallMethod(m, lB, b+160, int32(-2147483646), gJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aZ
	gK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gK {
		goto bb
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gL
	if gL != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	if aZ != 0 {
		goto db
	}
	co = gJ
	cp = 368
bc:
	ct = 0
	cu = co
	cv = af
	cw = ao
	cx = ap
	cy = cp
	goto ak
ba:
	af = h
	ao = 0
	ap = gH
	goto r
c9:
	fP = 0
	k0 = m.G1
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[71])))
	fQ = m.Env.PySequence_Contains(m, am, k1)
	a = m.M
	if fQ < fP {
		bd = fP
		goto q
	}
	fR = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fR {
		goto bd
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fS
	if fS != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bd:
	fT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fT
	if fQ != 1 {
		gH = fT
		goto ba
	}
	a9 = 0
	I = Fn3627(m, h, a9, a9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = I
	if I == a9 {
		gG = a9
		goto be
	}
	k2 = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[72])))
	k3 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(k3)+72))
	if fV == 0 {
		goto dc
	}
	k4 = m.T0[fV].(func(*base.Module, int32, int32) int32)(m, I, fU)
	a = m.M
	z = k4
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = z
	J = 365
	if z == 0 {
		a1 = J
		goto f
	}
	fW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fW {
		goto bf
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fX
	if fX != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bf:
	k6 = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[73])))
	k7 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	fZ = *(*int32)(unsafe.Add(a, uint32(k7)+64))
	if fZ == 0 {
		goto de
	}
	k8 = m.G1
	k9 = m.Env.Py_EnterRecursiveCall(m, k8+19374)
	a = m.M
	if k9 != 0 {
		goto P
	}
	f0 = 0
	cf = m.T0[fZ].(func(*base.Module, int32, int32, int32) int32)(m, z, fY, f0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cf == f0 {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cf
	i = cf
dg:
	f2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < f2 {
		goto bg
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = f3
	if f3 != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	f4 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	le = m.G21
	if f4 == le {
		goto dh
	}
	lf = m.G20
	if f4 != lf {
		goto di
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if f5 != 2 {
		aT = f5
		goto bh
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(f6)))
	f7 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < f7 {
		f8 = f6
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = f7 + 1
	lg = *(*int32)(unsafe.Add(a, uint32(i)+12))
	f8 = lg
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(f8)+4))
	f9 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < f9 {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = f9 + 1
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bb
	aW = ba
	aX = bb
bi:
	gg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gg {
		n = aW
		j = aX
		goto s
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gh
	if gh == 0 {
		gv = i
		gw = aW
		gx = aX
		goto bj
	}
	n = aW
	j = aX
s:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bc
	cl = Fn3627(m, h, 1, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cl
	if cl != 0 {
		goto dl
	}
	B = 0
	C = bc
	D = h
	E = n
	F = j
	o = 366
	goto d
be:
	bf = gG
	bg = 365
	goto l
dc:
	k5 = m.Env.PyObject_GetAttr(m, I, fU)
	a = m.M
	z = k5
	goto dd
de:
	cg = 0
	ch = m.Env.PyObject_Call(m, z, fY, cg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ch
	if ch == cg {
		gG = cg
		goto be
	}
	i = ch
	goto dg
P:
	f1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = f1
	bf = f1
	bg = 365
	goto l
df:
	la = m.Env.PyErr_Occurred(m)
	a = m.M
	if la != 0 {
		goto P
	}
	lb = m.G1
	lc = m.G12
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	m.Env.PyErr_SetString(m, ld, lb+55649)
	a = m.M
	goto P
bj:
	m.Env.X_Py_Dealloc(m, gv)
	a = m.M
	n = gw
	j = gx
	goto s
di:
	l = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if l == 0 {
		a1 = J
		goto f
	}
	gi = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gi {
		goto bk
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gj
	if gj != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bk:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cj
	lo = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(lo)+112))
	an = m.T0[ck].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = an
	if an == cj {
		gk = cj
		goto dm
	}
	aY = m.T0[ck].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aY
	if aY != 0 {
		goto dn
	}
	gk = 1
dm:
	gl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gl {
		goto bl
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gm
	if gm != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bl:
	gn = 0
	lp = Fn3657(m)
	a = m.M
	if lp != 0 {
		aq = gn
		ar = J
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gk
	gp = m.G1
	if an != 0 {
		goto do
	}
	gq = 30434
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gp + gq
	lq = m.G25
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	ls = m.Env.PyErr_Format(m, lr, gp+59554, b+64)
	a = m.M
	gr = 0
	d = gr
	e = gn
	f = gr
	g = J
	goto a
dq:
	aU = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aU
	ge = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ge {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = ge + 1
dr:
	aV = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aV
	gf = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < gf {
		aW = aU
		aX = aV
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = gf + 1
	aW = aU
	aX = aV
	goto bi
bh:
	if aT < 3 {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	lh = m.G1
	li = m.G25
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	lk = m.Env.PyErr_Format(m, lj, lh+123429, b+32)
	a = m.M
	a1 = J
	goto f
dh:
	ga = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ga == 2 {
		goto dq
	}
	aT = ga
	goto bh
ds:
	ci = 0
	if aT < ci {
		aq = ci
		ar = J
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aT
	gb = m.G1
	if aT == 1 {
		goto dt
	}
	gc = 30434
du:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gb + gc
	ll = m.G25
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	ln = m.Env.PyErr_Format(m, lm, gb+59554, b+48)
	a = m.M
	gd = 0
	d = gd
	e = ci
	f = gd
	g = J
	goto a
dt:
	gc = 123923
	goto du
dn:
	gs = 0
	lt = m.T0[ck].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	lu = Fn3658(m, lt, 2)
	a = m.M
	if gs <= lu {
		goto dv
	}
	d = l
	e = gs
	f = 0
	g = J
	goto a
do:
	gq = 123923
	goto dp
dv:
	gt = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gt {
		n = an
		j = aY
		goto s
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gu
	if gu != 0 {
		n = an
		j = aY
		goto s
	}
	gv = l
	gw = an
	gx = aY
	goto bj
dl:
	lv = *(*int32)(unsafe.Add(a, uint32(j)+4))
	lw = m.G36
	if lv != lw {
		goto dw
	}
	gy = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gy {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = gy + 1
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = j
	gz = j
dy:
	A = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = A
	if A == 0 {
		goto bm
	}
	gA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gA {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = gA + 1
dz:
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = cl
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = n
	lx = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[74])))
	gB = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < gB {
		gC = cn
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = gB + 1
	ly = m.G1
	lz = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[74])))
	gC = lz
dA:
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = gz
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = gC
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	gD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gD {
		af = A
		ao = n
		ap = j
		goto r
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gE
	if gE != 0 {
		af = A
		ao = n
		ap = j
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	af = A
	ao = n
	ap = j
	goto r
bm:
	gF = 0
	ct = gF
	cu = gF
	cv = h
	cw = n
	cx = j
	cy = 366
	goto ak
dw:
	cm = m.Env.PyNumber_Long(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cm
	if cm == 0 {
		goto bm
	}
	gz = cm
	goto dy
db:
	gM = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < gM {
		goto bn
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gN
	if gN != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = c
	gO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gO {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gO + 1
dB:
	gP = *(*int32)(unsafe.Add(a, uint32(cT)+16))
	if gP == 0 {
		gQ = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = gQ + 61413
		lC = m.G15
		lD = *(*int32)(unsafe.Add(a, uint32(lC)))
		lE = m.Env.PyErr_Format(m, lD, gQ+76954, b+16)
		a = m.M
		co = 0
		cp = 369
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gP
	lF = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c
	gR = 0
	a0 = m.Env.PyObject_VectorcallMethod(m, lG, b+160, int32(-2147483646), gR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a0
	gS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gS {
		goto bo
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gT
	if gT != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	if a0 == 0 {
		co = gR
		cp = 369
		goto bc
	}
	gU = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gU {
		goto bp
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gV
	if gV != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bp:
	gW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = gW
	if q == gW {
		goto Q
	}
	gX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gX {
		goto Q
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gY
	if gY != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Q:
	if aj == 0 {
		goto R
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gZ {
		goto R
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = g0
	if g0 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
R:
	if r == 0 {
		goto S
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < g1 {
		goto S
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = g2
	if g2 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
S:
	g3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(g3 <= 1073741823) {
		aw = c
		ax = af
		ay = ao
		az = ap
		goto ad
	}
	g4 = g3 + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = g4
	h8 = af
	cF = c
	h9 = c
	cG = g4
	ia = ao
	ib = ap
	goto ae
bU:
	lK = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	lL = *(*int32)(unsafe.Add(a, uint32(lK)+84))
	if -1 < lL {
		goto t
	}
	if -1 < hz {
		goto t
	}
	lM = *(*int32)(unsafe.Add(a, uint32(ag)+84))
	if lM&1073741824 == 0 {
		goto t
	}
	lN = int32(*(*uint8)(unsafe.Add(a, uint32(K)+87)))
	if lN&64 == 0 {
		goto t
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ag)+172))
	if cA == 0 {
		goto dC
	}
	hA = *(*int32)(unsafe.Add(a, uint32(cA)+8))
	if hA < 1 {
		G = o
		goto e
	}
	cB = cA + 16
	hB = hA
dD:
	lO = *(*int32)(unsafe.Add(a, uint32(cB)))
	if lO == K {
		goto K
	}
	hC = hB + -1
	if hC == 0 {
		G = o
		goto e
	}
	cB = cB + 4
	hB = hC
	goto dD
t:
	lQ = m.Env.PyErr_GivenExceptionMatches(m, ag, K)
	a = m.M
	cD = lQ
	goto al
dC:
	cC = ag
dE:
	if cC == 0 {
		goto dF
	}
	hD = *(*int32)(unsafe.Add(a, uint32(cC)+128))
	if hD != K {
		cC = hD
		goto dE
	}
	goto K
dF:
	lP = m.G14
	cD = base.B2i32(K == lP)
	goto al
bW:
	hJ = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < hJ {
		goto bq
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = hK
	if hK != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bq:
	hL = m.Env.PyThreadState_Get(m)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(b)+188))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+180))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bl == 0 {
		goto br
	}
	lT = *(*int32)(unsafe.Add(a, uint32(bl)+20))
	if lT == as {
		goto br
	}
	lU = m.Env.PyException_SetTraceback(m, bl, as)
	a = m.M
br:
	bm = *(*int32)(unsafe.Add(a, uint32(hL)+88))
	*(*int32)(unsafe.Add(a, uint32(hL)+88)) = bl
	if bm == 0 {
		goto T
	}
	hM = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < hM {
		goto T
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = hN
	if hN != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
T:
	if bk == 0 {
		goto U
	}
	hO = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < hO {
		goto U
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = hP
	if hP != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
U:
	if as == 0 {
		goto V
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hQ {
		goto V
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hR
	if hR != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
V:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cE
	G = 372
	goto e
bD:
	lV = *(*int32)(unsafe.Add(a, uint32(ah)))
	h8 = at
	cF = ah
	h9 = 0
	cG = lV
	ia = au
	ib = av
	goto ae
}
func Fn8841(m *base.Module, l0 int32) int32 {
	a := m.M
	var hp, b, hq, b7, hr, hs, ht, b8, b9, a8, bl, ca, cb, cc, cd, ce int32
	var cf, bm, hu, hv, hw, hx, bn, cg, bo, ch, hy, ci, bp, hz, cj, hA int32
	var ck, cl, cm, cn, co, cp, cq, bq, r, a1, cr, cs, br, hB, hC, aC int32
	var a9, ai, hD, hE, ct, cu, hF, cv, cw, bs, a2, hG, hH, bt, ba, bu int32
	var bv, bb, bc, bw, bd, bx, by, hI, hJ, cx, cy, be, hK, bf, cz, cA int32
	var hL, cB, cC, hM, cD, bg, bz, bA, cE, cF, bB, bC, bD, hN, hO, hP int32
	var cG, hQ, cH, hR, cI, hS, cJ, a3, cK, cL, cM, cN, hT, hU, cO, hV int32
	var hW, hX, hY, bE, hZ, h0, h1, h2, bF, h3, h4, cP, h5, h6, s, bG int32
	var h7, h8, h9, a4, ia, ib, bh, aD, cQ, cR, ic, id, ie, cS, cT, bH int32
	var ig, ih, cU, ii, aE, cV, ij, cW, cX, bI, ik, il, cY, im, aF, cZ int32
	var in, c0, c1, bJ, io, ip, c2, iq, aG, c3, ir, c4, c5, bK, is, it int32
	var c6, iu, aH, c7, iv, c8, c9, bL, iw, ix, da, iy, aI, db, iz, dc int32
	var dd, bM, iA, iB, de, iC, aJ, df, iD, dg, dh, bN, iE, iF, di, iG int32
	var aK, dj, iH, dk, dl, bO, iI, iJ, dm, iK, aL, dn, iL, do, dp, bP int32
	var iM, iN, dq, iO, aM, dr, iP, ds, dt, bQ, iQ, iR, du, iS, aN, dv int32
	var iT, dw, dx, bR, iU, iV, dy, iW, aO, dz, iX, dA, dB, bS, iY, iZ int32
	var dC, i0, aP, dD, i1, dE, dF, bT, i2, i3, dG, i4, aQ, dH, i5, dI int32
	var dJ, bU, i6, i7, dK, i8, aR, dL, i9, dM, dN, bV, ja, jb, dO, jc int32
	var aS, dP, jd, dQ, dR, bW, je, jf, dS, jg, aT, dT, jh, dU, dV, bX int32
	var ji, jj, dW, jk, aU, bY, jl, dX, dY, jm, jn, v, jo, dZ, jp, d0 int32
	var jq, jr, t, d1, d2, js, jt, w, ju, d3, jv, d4, jw, jx, aj, d5 int32
	var d6, d7, x, d8, d9, ea, eb, ec, jy, jz, y, jA, ed, jB, ee, jC int32
	var jD, ak, ef, eg, z, eh, ei, ej, ek, jE, jF, A, jG, el, jH, em int32
	var jI, jJ, al, en, eo, B, ep, eq, er, es, jK, jL, C, jM, et, jN int32
	var eu, jO, jP, am, ev, ew, ex, D, ey, ez, eA, eB, eC, jQ, jR, E int32
	var jS, eD, jT, eE, jU, jV, an, eF, eG, F, eH, eI, eJ, eK, jW, jX int32
	var G, jY, eL, jZ, eM, j0, j1, ao, eN, eO, H, eP, eQ, eR, eS, j2 int32
	var j3, I, j4, eT, j5, eU, j6, j7, ap, eV, eW, eX, J, eY, eZ, e0 int32
	var e1, e2, j8, j9, K, ka, e3, kb, e4, kc, kd, aq, e5, e6, L, e7 int32
	var e8, e9, fa, ke, kf, N, kg, fb, kh, fc, ki, kj, ar, fd, fe, O int32
	var ff, fg, fh, fi, kk, kl, P, km, fj, kn, fk, ko, kp, as, fl, fm int32
	var fn, Q, fo, fp, fq, fr, fs, kq, kr, R, ks, ft, kt, fu, ku, kv int32
	var at, fv, fw, S, fx, fy, fz, fA, kw, kx, T, ky, fB, kz, fC, kA int32
	var kB, au, fD, fE, U, fF, fG, fH, fI, kC, kD, V, kE, fJ, kF, fK int32
	var kG, kH, av, fL, fM, fN, W, fO, fP, fQ, fR, fS, kI, kJ, X, kK int32
	var fT, kL, fU, kM, kN, aw, fV, fW, Y, fX, fY, fZ, f0, kO, kP, Z int32
	var kQ, f1, kR, f2, kS, kT, ax, f3, f4, f5, aa, f6, f7, f8, f9, kU int32
	var kV, ab, kW, ga, kX, gb, kY, kZ, ay, gc, gd, ge, aV, gf, gg, gh int32
	var gi, bZ, gj, k0, k1, k2, gk, gl, k3, k4, ac, k5, gm, k6, gn, k7 int32
	var k8, az, gp, gq, k9, la, gr, gs, gt, b0, lb, lc, gu, ld, aW, le int32
	var gv, gw, lf, lg, ad, lh, li, ae, lj, gx, lk, gy, ll, lm, aA, gz int32
	var gA, aX, gB, gC, gD, gE, gF, gG, ln, lo, lp, gH, gI, b1, lq, lr int32
	var gJ, ls, aY, bi, lt, gK, gL, lu, lv, af, b2, lw, lx, ag, ly, gM int32
	var lz, gN, lA, lB, aB, gO, gP, aZ, gQ, gR, gS, gT, gU, gV, lC, lD int32
	var lE, gW, gX, gY, u, gZ, g0, lF, lG, lH, bj, lI, lJ, lK, lL, ah int32
	var lM, a5, g1, lN, lO, lP, g2, g3, a0, g4, lQ, lR, lS, g5, g6, g7 int32
	var g8, e, f, g, h, l, n, o, g9, ha, i, j, k, hb, hc, a6 int32
	var a7, p, q, hd, he, hf, lT, lU, lV, b3, b4, hg, hh, hi, hj, c int32
	var d, lW, hk, lX, lY, b5, hl, bk, lZ, hm, hn, l1, l2, l3, l4, l5 int32
	var l6, ho, b6 int32
	_, _ = hy, lM
	hp = m.G0
	b = hp - 256
	m.G0 = b
	hq = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[76])))
	if b7 == 0 {
		goto aU
	}
	if b7 != l0 {
		goto aV
	}
	b6 = 0
k:
	m.G0 = b + 256
	return b6
aU:
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < b8 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b8 + 1
aW:
	b9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[76]))) = l0
	a8 = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[77]))) = a8
	bl = 0
	if a8 != 0 {
		goto aX
	}
	c = bl
	d = 1
a:
	lW = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[76])))
	if hk == 0 {
		goto aY
	}
	lX = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[77])))
	if c^1|base.B2i32(lY == 0) != 0 {
		bk = hk
		goto aZ
	}
	b5 = m.G1
	Fn8852(m, b5+47195, d, b5+2948)
	a = m.M
	hl = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[76])))
	if hl == 0 {
		goto f
	}
	bk = hl
aZ:
	lZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[76]))) = 0
	hm = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < hm {
		goto f
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = hn
	if hn != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
f:
	l5 = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[76])))
	if l6 != 0 {
		goto a0
	}
	ho = -1
a1:
	b6 = ho
	goto k
aV:
	hr = m.G1
	hs = m.G6
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	m.Env.PyErr_SetString(m, ht, hr+121413)
	a = m.M
	b6 = -1
	goto k
aX:
	ca = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ca {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = ca + 1
a2:
	cb = m.G1
	cc = m.Env.PyImport_AddModuleRef(m, cb+24715)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[78]))) = cc
	if cc == 0 {
		c = bl
		d = 1
		goto a
	}
	cd = m.G1
	ce = m.Env.PyImport_AddModuleRef(m, cd+78811)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[79]))) = ce
	if ce == 0 {
		c = bl
		d = 1
		goto a
	}
	cf = 0
	bm = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[76])))
	hv = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[78])))
	hw = m.Env.PyObject_SetAttrString(m, hu, bm+104650, hv)
	a = m.M
	if !(cf <= hw) {
		c = cf
		d = 1
		goto a
	}
	hx = m.G7
	bn = *(*int32)(unsafe.Add(a, uint32(hx)))
	if bn&-65536 == 51314688 {
		goto a3
	}
	cg = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(bn) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(bn)>>(uint(cg)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	bo = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bo + 47200
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bo + 61061
	ch = b + 48
	hy = m.Env.PyOS_snprintf(m, ch, int32(200), bo+91543, b+cg)
	a = m.M
	ci = 1
	bp = 0
	hz = m.Env.PyErr_WarnEx(m, bp, ch, ci)
	a = m.M
	if hz < bp {
		c = bp
		d = ci
		goto a
	}
a3:
	cj = 0
	hA = m.G1
	ck = m.Env.PyTuple_New(m, cj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[80]))) = ck
	if ck == 0 {
		c = cj
		d = 1
		goto a
	}
	cl = 0
	cm = m.G1
	cn = m.Env.PyBytes_FromStringAndSize(m, cm+123923, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[81]))) = cn
	if cn == 0 {
		c = cl
		d = 1
		goto a
	}
	co = 0
	cp = m.G1
	cq = m.Env.PyUnicode_FromStringAndSize(m, cp+123923, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[82]))) = cq
	if cq == 0 {
		c = co
		d = 1
		goto a
	}
	bq = 0
	r = m.Env.PyBytes_FromStringAndSize(m, bq, int32(1031))
	a = m.M
	if r == bq {
		c = bq
		d = 1
		goto a
	}
	a1 = r + 16
	cr = 0
	cs = cr
	br = cr
a4:
	hB = m.G1
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(hB+442624+br))))
	aC = cs
	a9 = hC | 65280
	ai = br + 1
a5:
	if a9&1 == 0 {
		goto a6
	}
	hD = m.G1
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(hD+442624+ai))))
	*(*uint8)(unsafe.Add(a, uint32(a1+aC))) = uint8(hE)
	ct = 1
	bb = aC + ct
	bc = ai + ct
a7:
	if 1031 <= uint32(bb) {
		goto a8
	}
	if a9&512 == 0 {
		cs = bb
		br = bc
		goto a4
	}
	aC = bb
	a9 = int32(uint32(a9) >> 1)
	ai = bc
	goto a5
a8:
	if bc != 652 {
		goto a9
	}
	bw = 0
	bd = bw
	bx = bw
	by = bw
ba:
	hI = m.G1
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(hI+442304+bd))))
	cx = hJ & 31
	cy = 0
	be = m.Env.PyUnicode_DecodeUTF8(m, a1+bx, cx, cy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = be
	if be == cy {
		bf = be
		goto l
	}
	if uint32(by) < 24 {
		bf = be
		goto l
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	hK = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bf = hK
l:
	if bf != 0 {
		goto bb
	}
	cz = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cz {
		goto m
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cA
	if cA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	c = 0
	d = 1
	goto a
a6:
	cu = ai + 2
	hF = m.G1
	cv = hF + 442624 + ai
	cw = int32(*(*int8)(unsafe.Add(a, uint32(cv))))
	bs = cw & 255
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(cv+1))))
	if cw <= -1 {
		goto bc
	}
	bt = cu
	ba = a2
	bu = bs
n:
	bv = ba + 3
	if bv == 0 {
		goto bd
	}
	base.MemoryCopy(m, a1+aC, a1+(aC-(bu+ba))+-3, bv)
bd:
	bb = bv + aC
	bc = bt
	goto a7
bc:
	if !(base.I32_extend8_s(a2) < 0) {
		bt = cu
		ba = a2 & 31
		bu = a2<<2&384 + bs
		goto n
	}
	hG = m.G1
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(hG+442624+ai+2))))
	bt = ai + 3
	ba = hH
	bu = a2<<7&16256 + bs
	goto n
o:
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	c = hi
	d = hj
	goto a
a9:
	lT = m.G1
	lU = m.G6
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	m.Env.PyErr_SetString(m, lV, lT+89834)
	a = m.M
	b3 = 1
	b4 = 0
	hg = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hg {
		c = b4
		d = b3
		goto a
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = hh
	if hh != 0 {
		c = b4
		d = b3
		goto a
	}
	hi = b4
	hj = b3
	goto o
be:
	hM = m.G1
	cD = m.Env.PyBytes_FromStringAndSize(m, a1+cB, int32(189))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[83]))) = cD
	bg = *(*int32)(unsafe.Add(a, uint32(r)))
	if cD != 0 {
		goto bf
	}
	bz = 1
	bA = 0
	if 1073741823 < bg {
		c = bA
		d = bz
		goto a
	}
	cE = bg + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cE
	if cE == 0 {
		hi = bA
		hj = bz
		goto o
	}
	c = bA
	d = bz
	goto a
bb:
	hL = m.G1
	*(*int32)(unsafe.Add(a, uint32(hL+963444+bd+96))) = bf
	cB = bx + cx
	cC = by + 1
	if cC != 78 {
		bd = bd + 4
		bx = cB
		by = cC
		goto ba
	}
	goto be
bf:
	if 1073741823 < bg {
		goto p
	}
	cF = bg + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cF
	if cF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	bB = 96
bg:
	bC = 1
	bD = 0
	hN = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(hN+963444+bB)))
	hP = m.Env.PyObject_Hash(m, hO)
	a = m.M
	if hP == -1 {
		c = bD
		d = bC
		goto a
	}
	cG = bB + 4
	if cG != 412 {
		bB = cG
		goto bg
	}
	hQ = m.G1
	cH = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[84]))) = cH
	if cH == 0 {
		c = bD
		d = bC
		goto a
	}
	hR = m.G1
	cI = m.Env.PyLong_FromLong(m, int32(16))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[85]))) = cI
	if cI == 0 {
		c = bD
		d = bC
		goto a
	}
	hS = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = hS
	cJ = 1
	a3 = m.Env.PyTuple_Pack(m, cJ, b)
	a = m.M
	if a3 == 0 {
		goto bh
	}
	cK = m.G1
	cL = Fn8842(m, 0, cK+803680, a3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[86]))) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cM {
		cO = cL
		goto bi
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = cN
	if cN != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
bj:
	hT = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[86])))
	cO = hU
bi:
	if cO != 0 {
		goto bk
	}
bh:
	hV = m.Env.PyErr_Occurred(m)
	a = m.M
	if hV != 0 {
		c = cJ
		d = 1
		goto a
	}
bk:
	hW = m.Env.PyErr_Occurred(m)
	a = m.M
	if hW != 0 {
		goto g
	}
	hX = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[87])))
	if hY == 0 {
		goto bl
	}
	bE = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[76])))
	h0 = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[88])))
	h1 = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[89])))
	h2 = m.Env.PyObject_SetAttr(m, hZ, h0, h1)
	a = m.M
	if h2 < 0 {
		goto g
	}
bl:
	bF = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bF == 0 {
		goto g
	}
	h3 = m.G1
	h4 = m.Env.PyDict_GetItemString(m, bF, h3+47200)
	a = m.M
	if h4 != 0 {
		goto bm
	}
	cP = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[76])))
	h6 = m.Env.PyDict_SetItemString(m, bF, cP+47200, h5)
	a = m.M
	if h6 < 0 {
		goto g
	}
bm:
	s = m.G1
	bG = m.G9
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[90]))) = bG
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[91]))) = bG
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[92]))) = bG
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[93]))) = s + 963836
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[94]))) = s + 963772
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[95]))) = s + 963756
	h7 = Fn8843(m)
	a = m.M
	if h7 < 0 {
		goto g
	}
	h8 = Fn8844(m)
	a = m.M
	if h8 < 0 {
		goto g
	}
	h9 = Fn8845(m)
	a = m.M
	if h9 < 0 {
		goto g
	}
	a4 = 1
	ia = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[96])))
	bh = 0
	aD = Fn8846(m, ib, bh, bh, bh, bh)
	a = m.M
	if aD != 0 {
		goto bn
	}
	c = a4
	d = 5
	goto a
g:
	hf = 1
	c = hf
	d = hf
	goto a
bn:
	cQ = 0
	cR = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[77])))
	id = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[96])))
	ie = m.Env.PyDict_SetItem(m, ic, id, aD)
	a = m.M
	if cQ <= ie {
		goto bo
	}
	e = aD
	f = 5
	g = cQ
b:
	h = e
	l = f
	n = 0
	o = g
c:
	g9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < g9 {
		goto q
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ha
	if ha != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	if o == 0 {
		a6 = l
		a7 = n
		goto i
	}
	i = l
	j = n
	k = o
d:
	hb = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hb {
		a6 = i
		a7 = j
		goto i
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hc
	if hc != 0 {
		a6 = i
		a7 = j
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	a6 = i
	a7 = j
i:
	if a7 == 0 {
		c = a4
		d = a6
		goto a
	}
	p = a6
	q = a7
e:
	hd = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hd {
		c = a4
		d = p
		goto a
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = he
	if he != 0 {
		c = a4
		d = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	c = a4
	d = p
	goto a
bo:
	cS = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cS {
		goto r
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = cT
	if cT != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
r:
	bH = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ig
	ih = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[98])))
	cU = 1
	ii = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[99])))
	aE = Fn8846(m, ih, b+48, cU, ii, cU)
	a = m.M
	if aE == 0 {
		c = 1
		d = 8
		goto a
	}
	cV = 0
	ij = Fn8847(m, aE)
	a = m.M
	if !(cV <= ij) {
		e = aE
		f = 8
		g = cV
		goto b
	}
	cW = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cW {
		goto s
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = cX
	if cX != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
s:
	bI = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ik
	il = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[100])))
	cY = 1
	im = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[101])))
	aF = Fn8846(m, il, b+48, cY, im, cY)
	a = m.M
	if aF == 0 {
		c = 1
		d = 9
		goto a
	}
	cZ = 0
	in = Fn8847(m, aF)
	a = m.M
	if !(cZ <= in) {
		e = aF
		f = 9
		g = cZ
		goto b
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < c0 {
		goto t
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = c1
	if c1 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
t:
	bJ = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = io
	ip = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[102])))
	c2 = 1
	iq = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[103])))
	aG = Fn8846(m, ip, b+48, c2, iq, c2)
	a = m.M
	if aG == 0 {
		c = 1
		d = 10
		goto a
	}
	c3 = 0
	ir = Fn8847(m, aG)
	a = m.M
	if !(c3 <= ir) {
		e = aG
		f = 10
		g = c3
		goto b
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < c4 {
		goto u
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = c5
	if c5 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
u:
	bK = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = is
	it = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[104])))
	c6 = 1
	iu = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[105])))
	aH = Fn8846(m, it, b+48, c6, iu, c6)
	a = m.M
	if aH == 0 {
		c = 1
		d = 11
		goto a
	}
	c7 = 0
	iv = Fn8847(m, aH)
	a = m.M
	if !(c7 <= iv) {
		e = aH
		f = 11
		g = c7
		goto b
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < c8 {
		goto v
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = c9
	if c9 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
v:
	bL = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iw
	ix = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[106])))
	da = 1
	iy = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[107])))
	aI = Fn8846(m, ix, b+48, da, iy, da)
	a = m.M
	if aI == 0 {
		c = 1
		d = 12
		goto a
	}
	db = 0
	iz = Fn8847(m, aI)
	a = m.M
	if !(db <= iz) {
		e = aI
		f = 12
		g = db
		goto b
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dc {
		goto w
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dd
	if dd != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
w:
	bM = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iA
	iB = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[108])))
	de = 1
	iC = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[109])))
	aJ = Fn8846(m, iB, b+48, de, iC, de)
	a = m.M
	if aJ == 0 {
		c = 1
		d = 13
		goto a
	}
	df = 0
	iD = Fn8847(m, aJ)
	a = m.M
	if !(df <= iD) {
		e = aJ
		f = 13
		g = df
		goto b
	}
	dg = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dg {
		goto x
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dh
	if dh != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
x:
	bN = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iE
	iF = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[110])))
	di = 1
	iG = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[111])))
	aK = Fn8846(m, iF, b+48, di, iG, di)
	a = m.M
	if aK == 0 {
		c = 1
		d = 14
		goto a
	}
	dj = 0
	iH = Fn8847(m, aK)
	a = m.M
	if !(dj <= iH) {
		e = aK
		f = 14
		g = dj
		goto b
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dk {
		goto y
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dl
	if dl != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
y:
	bO = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iI
	iJ = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[112])))
	dm = 1
	iK = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[113])))
	aL = Fn8846(m, iJ, b+48, dm, iK, dm)
	a = m.M
	if aL == 0 {
		c = 1
		d = 15
		goto a
	}
	dn = 0
	iL = Fn8847(m, aL)
	a = m.M
	if !(dn <= iL) {
		e = aL
		f = 15
		g = dn
		goto b
	}
	do = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < do {
		goto z
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dp
	if dp != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
z:
	bP = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iM
	iN = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[114])))
	dq = 1
	iO = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[115])))
	aM = Fn8846(m, iN, b+48, dq, iO, dq)
	a = m.M
	if aM == 0 {
		c = 1
		d = 16
		goto a
	}
	dr = 0
	iP = Fn8847(m, aM)
	a = m.M
	if !(dr <= iP) {
		e = aM
		f = 16
		g = dr
		goto b
	}
	ds = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ds {
		goto A
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dt
	if dt != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
A:
	bQ = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iQ
	iR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[116])))
	du = 1
	iS = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[117])))
	aN = Fn8846(m, iR, b+48, du, iS, du)
	a = m.M
	if aN == 0 {
		c = 1
		d = 17
		goto a
	}
	dv = 0
	iT = Fn8847(m, aN)
	a = m.M
	if !(dv <= iT) {
		e = aN
		f = 17
		g = dv
		goto b
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dw {
		goto B
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dx
	if dx != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
B:
	bR = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iU
	iV = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[118])))
	dy = 1
	iW = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[119])))
	aO = Fn8846(m, iV, b+48, dy, iW, dy)
	a = m.M
	if aO == 0 {
		c = 1
		d = 18
		goto a
	}
	dz = 0
	iX = Fn8847(m, aO)
	a = m.M
	if !(dz <= iX) {
		e = aO
		f = 18
		g = dz
		goto b
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dA {
		goto C
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dB
	if dB != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
C:
	bS = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iY
	iZ = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[120])))
	dC = 1
	i0 = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[121])))
	aP = Fn8846(m, iZ, b+48, dC, i0, dC)
	a = m.M
	if aP == 0 {
		c = 1
		d = 19
		goto a
	}
	dD = 0
	i1 = Fn8847(m, aP)
	a = m.M
	if !(dD <= i1) {
		e = aP
		f = 19
		g = dD
		goto b
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dE {
		goto D
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dF
	if dF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
D:
	bT = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i2
	i3 = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[122])))
	dG = 1
	i4 = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[123])))
	aQ = Fn8846(m, i3, b+48, dG, i4, dG)
	a = m.M
	if aQ == 0 {
		c = 1
		d = 20
		goto a
	}
	dH = 0
	i5 = Fn8847(m, aQ)
	a = m.M
	if !(dH <= i5) {
		e = aQ
		f = 20
		g = dH
		goto b
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dI {
		goto E
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dJ
	if dJ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
E:
	bU = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i6
	i7 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[124])))
	dK = 1
	i8 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[125])))
	aR = Fn8846(m, i7, b+48, dK, i8, dK)
	a = m.M
	if aR == 0 {
		c = 1
		d = 21
		goto a
	}
	dL = 0
	i9 = Fn8847(m, aR)
	a = m.M
	if !(dL <= i9) {
		e = aR
		f = 21
		g = dL
		goto b
	}
	dM = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dM {
		goto F
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = dN
	if dN != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
F:
	bV = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ja
	jb = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[126])))
	dO = 1
	jc = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[127])))
	aS = Fn8846(m, jb, b+48, dO, jc, dO)
	a = m.M
	if aS == 0 {
		c = 1
		d = 22
		goto a
	}
	dP = 0
	jd = Fn8847(m, aS)
	a = m.M
	if !(dP <= jd) {
		e = aS
		f = 22
		g = dP
		goto b
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dQ {
		goto G
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = dR
	if dR != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
G:
	bW = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = je
	jf = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[128])))
	dS = 1
	jg = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[129])))
	aT = Fn8846(m, jf, b+48, dS, jg, dS)
	a = m.M
	if aT == 0 {
		c = 1
		d = 23
		goto a
	}
	dT = 0
	jh = Fn8847(m, aT)
	a = m.M
	if !(dT <= jh) {
		e = aT
		f = 23
		g = dT
		goto b
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dU {
		goto H
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = dV
	if dV != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
H:
	bX = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ji
	jj = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[130])))
	dW = 1
	jk = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[131])))
	aU = Fn8846(m, jj, b+48, dW, jk, dW)
	a = m.M
	if aU == 0 {
		c = 1
		d = 24
		goto a
	}
	bY = 0
	jl = Fn8847(m, aU)
	a = m.M
	if !(bY <= jl) {
		e = aU
		f = 24
		g = bY
		goto b
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dX {
		goto I
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = dY
	if dY != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
I:
	jm = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[98])))
	v = Fn8848(m, jn)
	a = m.M
	if v == 0 {
		c = 1
		d = 26
		goto a
	}
	jo = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[132])))
	jp = *(*int32)(unsafe.Add(a, uint32(v)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(jp)+72))
	if d0 == 0 {
		goto bp
	}
	jq = m.T0[d0].(func(*base.Module, int32, int32) int32)(m, v, dZ)
	a = m.M
	t = jq
bq:
	if t == 0 {
		g7 = v
		g8 = bY
		goto J
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < d1 {
		goto K
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = d2
	if d2 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
K:
	js = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[100])))
	w = Fn8848(m, jt)
	a = m.M
	if w != 0 {
		goto br
	}
	i = 27
	j = 0
	k = t
	goto d
bp:
	jr = m.Env.PyObject_GetAttr(m, v, dZ)
	a = m.M
	t = jr
	goto bq
J:
	e = g7
	f = 26
	g = g8
	goto b
br:
	ju = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[132])))
	jv = *(*int32)(unsafe.Add(a, uint32(w)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(jv)+72))
	if d4 == 0 {
		goto bs
	}
	jw = m.T0[d4].(func(*base.Module, int32, int32) int32)(m, w, d3)
	a = m.M
	aj = jw
bt:
	d5 = 27
	if aj != 0 {
		goto bu
	}
	h = w
	l = d5
	n = 0
	o = t
	goto c
bs:
	jx = m.Env.PyObject_GetAttr(m, w, d3)
	a = m.M
	aj = jx
	goto bt
bu:
	d6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < d6 {
		goto L
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = d7
	if d7 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
L:
	x = Fn8849(m, t, aj, 0)
	a = m.M
	if x == 0 {
		i = 26
		j = aj
		k = t
		goto d
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d8 {
		goto M
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d9
	if d9 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
M:
	ea = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ea {
		goto N
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eb
	if eb != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
N:
	ec = 0
	jy = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[102])))
	y = Fn8848(m, jz)
	a = m.M
	if y == 0 {
		h = x
		l = 28
		n = 0
		o = ec
		goto c
	}
	jA = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[132])))
	jB = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(jB)+72))
	if ee == 0 {
		goto bv
	}
	jC = m.T0[ee].(func(*base.Module, int32, int32) int32)(m, y, ed)
	a = m.M
	ak = jC
bw:
	if ak != 0 {
		goto bx
	}
	h = x
	l = 28
	n = y
	o = ec
	goto c
bv:
	jD = m.Env.PyObject_GetAttr(m, y, ed)
	a = m.M
	ak = jD
	goto bw
bx:
	ef = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ef {
		goto O
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eg
	if eg != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
O:
	z = Fn8849(m, x, ak, 0)
	a = m.M
	if z == 0 {
		e = x
		f = d5
		g = ak
		goto b
	}
	eh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eh {
		goto P
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ei
	if ei != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
P:
	ej = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ej {
		goto Q
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ek
	if ek != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
Q:
	jE = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[104])))
	A = Fn8848(m, jF)
	a = m.M
	if A == 0 {
		p = 29
		q = z
		goto e
	}
	jG = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[132])))
	jH = *(*int32)(unsafe.Add(a, uint32(A)+4))
	em = *(*int32)(unsafe.Add(a, uint32(jH)+72))
	if em == 0 {
		goto by
	}
	jI = m.T0[em].(func(*base.Module, int32, int32) int32)(m, A, el)
	a = m.M
	al = jI
bz:
	if al != 0 {
		goto bA
	}
	i = 29
	j = z
	k = A
	goto d
by:
	jJ = m.Env.PyObject_GetAttr(m, A, el)
	a = m.M
	al = jJ
	goto bz
bA:
	en = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < en {
		goto R
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eo
	if eo != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
R:
	B = Fn8849(m, z, al, 0)
	a = m.M
	if B == 0 {
		h = al
		l = 28
		n = z
		o = 0
		goto c
	}
	ep = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ep {
		goto S
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eq
	if eq != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
S:
	er = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < er {
		goto T
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = es
	if es != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
T:
	jK = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[106])))
	C = Fn8848(m, jL)
	a = m.M
	if C == 0 {
		i = 30
		j = 0
		k = B
		goto d
	}
	jM = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[132])))
	jN = *(*int32)(unsafe.Add(a, uint32(C)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(jN)+72))
	if eu == 0 {
		goto bB
	}
	jO = m.T0[eu].(func(*base.Module, int32, int32) int32)(m, C, et)
	a = m.M
	am = jO
bC:
	ev = 30
	if am == 0 {
		e = C
		f = ev
		g = B
		goto b
	}
	ew = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ew {
		goto U
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ex
	if ex != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
U:
	D = Fn8849(m, B, am, 0)
	a = m.M
	if D != 0 {
		goto bD
	}
	i = 29
	j = am
	k = B
	goto d
bB:
	jP = m.Env.PyObject_GetAttr(m, C, et)
	a = m.M
	am = jP
	goto bC
bD:
	ey = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ey {
		goto V
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ez
	if ez != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
V:
	eA = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eA {
		goto W
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eB
	if eB != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
W:
	eC = 0
	jQ = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[108])))
	E = Fn8848(m, jR)
	a = m.M
	if E == 0 {
		h = D
		l = 31
		n = 0
		o = eC
		goto c
	}
	jS = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[132])))
	jT = *(*int32)(unsafe.Add(a, uint32(E)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(jT)+72))
	if eE == 0 {
		goto bE
	}
	jU = m.T0[eE].(func(*base.Module, int32, int32) int32)(m, E, eD)
	a = m.M
	an = jU
bF:
	if an != 0 {
		goto bG
	}
	h = D
	l = 31
	n = E
	o = eC
	goto c
bE:
	jV = m.Env.PyObject_GetAttr(m, E, eD)
	a = m.M
	an = jV
	goto bF
bG:
	eF = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eF {
		goto X
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eG
	if eG != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
X:
	F = Fn8849(m, D, an, 0)
	a = m.M
	if F == 0 {
		e = D
		f = ev
		g = an
		goto b
	}
	eH = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eH {
		goto Y
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eI
	if eI != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Y:
	eJ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < eJ {
		goto Z
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = eK
	if eK != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
Z:
	jW = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[110])))
	G = Fn8848(m, jX)
	a = m.M
	if G == 0 {
		p = 32
		q = F
		goto e
	}
	jY = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[132])))
	jZ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(jZ)+72))
	if eM == 0 {
		goto bH
	}
	j0 = m.T0[eM].(func(*base.Module, int32, int32) int32)(m, G, eL)
	a = m.M
	ao = j0
bI:
	if ao != 0 {
		goto bJ
	}
	i = 32
	j = F
	k = G
	goto d
bH:
	j1 = m.Env.PyObject_GetAttr(m, G, eL)
	a = m.M
	ao = j1
	goto bI
bJ:
	eN = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eN {
		goto aa
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eO
	if eO != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aa:
	H = Fn8849(m, F, ao, 0)
	a = m.M
	if H == 0 {
		h = ao
		l = 31
		n = F
		o = 0
		goto c
	}
	eP = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eP {
		goto ab
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eQ
	if eQ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ab:
	eR = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eR {
		goto ac
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = eS
	if eS != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ac:
	j2 = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[112])))
	I = Fn8848(m, j3)
	a = m.M
	if I == 0 {
		i = 33
		j = 0
		k = H
		goto d
	}
	j4 = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[132])))
	j5 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(j5)+72))
	if eU == 0 {
		goto bK
	}
	j6 = m.T0[eU].(func(*base.Module, int32, int32) int32)(m, I, eT)
	a = m.M
	ap = j6
bL:
	eV = 33
	if ap == 0 {
		e = I
		f = eV
		g = H
		goto b
	}
	eW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eW {
		goto ad
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eX
	if eX != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ad:
	J = Fn8849(m, H, ap, 0)
	a = m.M
	if J != 0 {
		goto bM
	}
	i = 32
	j = ap
	k = H
	goto d
bK:
	j7 = m.Env.PyObject_GetAttr(m, I, eT)
	a = m.M
	ap = j7
	goto bL
bM:
	eY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eY {
		goto ae
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eZ
	if eZ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ae:
	e0 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < e0 {
		goto af
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = e1
	if e1 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
af:
	e2 = 0
	j8 = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[114])))
	K = Fn8848(m, j9)
	a = m.M
	if K == 0 {
		h = J
		l = 34
		n = 0
		o = e2
		goto c
	}
	ka = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[132])))
	kb = *(*int32)(unsafe.Add(a, uint32(K)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(kb)+72))
	if e4 == 0 {
		goto bN
	}
	kc = m.T0[e4].(func(*base.Module, int32, int32) int32)(m, K, e3)
	a = m.M
	aq = kc
bO:
	if aq != 0 {
		goto bP
	}
	h = J
	l = 34
	n = K
	o = e2
	goto c
bN:
	kd = m.Env.PyObject_GetAttr(m, K, e3)
	a = m.M
	aq = kd
	goto bO
bP:
	e5 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < e5 {
		goto ag
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = e6
	if e6 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ag:
	L = Fn8849(m, J, aq, 0)
	a = m.M
	if L == 0 {
		e = J
		f = eV
		g = aq
		goto b
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e7 {
		goto ah
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e8
	if e8 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ah:
	e9 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < e9 {
		goto ai
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fa
	if fa != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ai:
	ke = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[116])))
	N = Fn8848(m, kf)
	a = m.M
	if N == 0 {
		p = 35
		q = L
		goto e
	}
	kg = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[132])))
	kh = *(*int32)(unsafe.Add(a, uint32(N)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(kh)+72))
	if fc == 0 {
		goto bQ
	}
	ki = m.T0[fc].(func(*base.Module, int32, int32) int32)(m, N, fb)
	a = m.M
	ar = ki
bR:
	if ar != 0 {
		goto bS
	}
	i = 35
	j = L
	k = N
	goto d
bQ:
	kj = m.Env.PyObject_GetAttr(m, N, fb)
	a = m.M
	ar = kj
	goto bR
bS:
	fd = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fd {
		goto aj
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fe
	if fe != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aj:
	O = Fn8849(m, L, ar, 0)
	a = m.M
	if O == 0 {
		h = ar
		l = 34
		n = L
		o = 0
		goto c
	}
	ff = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ff {
		goto ak
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fg
	if fg != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ak:
	fh = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fh {
		goto al
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fi
	if fi != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
al:
	kk = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[118])))
	P = Fn8848(m, kl)
	a = m.M
	if P == 0 {
		i = 36
		j = 0
		k = O
		goto d
	}
	km = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[132])))
	kn = *(*int32)(unsafe.Add(a, uint32(P)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(kn)+72))
	if fk == 0 {
		goto bT
	}
	ko = m.T0[fk].(func(*base.Module, int32, int32) int32)(m, P, fj)
	a = m.M
	as = ko
bU:
	fl = 36
	if as == 0 {
		e = P
		f = fl
		g = O
		goto b
	}
	fm = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fm {
		goto am
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fn
	if fn != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
am:
	Q = Fn8849(m, O, as, 0)
	a = m.M
	if Q != 0 {
		goto bV
	}
	i = 35
	j = as
	k = O
	goto d
bT:
	kp = m.Env.PyObject_GetAttr(m, P, fj)
	a = m.M
	as = kp
	goto bU
bV:
	fo = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fo {
		goto an
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fp
	if fp != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
an:
	fq = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fq {
		goto ao
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fr
	if fr != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ao:
	fs = 0
	kq = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[120])))
	R = Fn8848(m, kr)
	a = m.M
	if R == 0 {
		h = Q
		l = 37
		n = 0
		o = fs
		goto c
	}
	ks = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[132])))
	kt = *(*int32)(unsafe.Add(a, uint32(R)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(kt)+72))
	if fu == 0 {
		goto bW
	}
	ku = m.T0[fu].(func(*base.Module, int32, int32) int32)(m, R, ft)
	a = m.M
	at = ku
bX:
	if at != 0 {
		goto bY
	}
	h = Q
	l = 37
	n = R
	o = fs
	goto c
bW:
	kv = m.Env.PyObject_GetAttr(m, R, ft)
	a = m.M
	at = kv
	goto bX
bY:
	fv = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fv {
		goto ap
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fw
	if fw != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ap:
	S = Fn8849(m, Q, at, 0)
	a = m.M
	if S == 0 {
		e = Q
		f = fl
		g = at
		goto b
	}
	fx = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fx {
		goto aq
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fy
	if fy != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aq:
	fz = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fz {
		goto ar
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fA
	if fA != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ar:
	kw = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[122])))
	T = Fn8848(m, kx)
	a = m.M
	if T == 0 {
		p = 38
		q = S
		goto e
	}
	ky = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[132])))
	kz = *(*int32)(unsafe.Add(a, uint32(T)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(kz)+72))
	if fC == 0 {
		goto bZ
	}
	kA = m.T0[fC].(func(*base.Module, int32, int32) int32)(m, T, fB)
	a = m.M
	au = kA
b0:
	if au != 0 {
		goto b1
	}
	i = 38
	j = S
	k = T
	goto d
bZ:
	kB = m.Env.PyObject_GetAttr(m, T, fB)
	a = m.M
	au = kB
	goto b0
b1:
	fD = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fD {
		goto as
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fE
	if fE != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
as:
	U = Fn8849(m, S, au, 0)
	a = m.M
	if U == 0 {
		h = au
		l = 37
		n = S
		o = 0
		goto c
	}
	fF = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fF {
		goto at
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fG
	if fG != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
at:
	fH = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fH {
		goto au
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fI
	if fI != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
au:
	kC = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[124])))
	V = Fn8848(m, kD)
	a = m.M
	if V == 0 {
		i = 39
		j = 0
		k = U
		goto d
	}
	kE = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[132])))
	kF = *(*int32)(unsafe.Add(a, uint32(V)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(kF)+72))
	if fK == 0 {
		goto b2
	}
	kG = m.T0[fK].(func(*base.Module, int32, int32) int32)(m, V, fJ)
	a = m.M
	av = kG
b3:
	fL = 39
	if av == 0 {
		e = V
		f = fL
		g = U
		goto b
	}
	fM = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fM {
		goto av
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fN
	if fN != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
av:
	W = Fn8849(m, U, av, 0)
	a = m.M
	if W != 0 {
		goto b4
	}
	i = 38
	j = av
	k = U
	goto d
b2:
	kH = m.Env.PyObject_GetAttr(m, V, fJ)
	a = m.M
	av = kH
	goto b3
b4:
	fO = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fO {
		goto aw
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fP
	if fP != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aw:
	fQ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fQ {
		goto ax
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fR
	if fR != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ax:
	fS = 0
	kI = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[128])))
	X = Fn8848(m, kJ)
	a = m.M
	if X == 0 {
		h = W
		l = 40
		n = 0
		o = fS
		goto c
	}
	kK = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[132])))
	kL = *(*int32)(unsafe.Add(a, uint32(X)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(kL)+72))
	if fU == 0 {
		goto b5
	}
	kM = m.T0[fU].(func(*base.Module, int32, int32) int32)(m, X, fT)
	a = m.M
	aw = kM
b6:
	if aw != 0 {
		goto b7
	}
	h = W
	l = 40
	n = X
	o = fS
	goto c
b5:
	kN = m.Env.PyObject_GetAttr(m, X, fT)
	a = m.M
	aw = kN
	goto b6
b7:
	fV = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fV {
		goto ay
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fW
	if fW != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ay:
	Y = Fn8849(m, W, aw, 0)
	a = m.M
	if Y == 0 {
		e = W
		f = fL
		g = aw
		goto b
	}
	fX = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fX {
		goto az
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fY
	if fY != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
az:
	fZ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fZ {
		goto aA
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = f0
	if f0 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aA:
	kO = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[126])))
	Z = Fn8848(m, kP)
	a = m.M
	if Z == 0 {
		p = 41
		q = Y
		goto e
	}
	kQ = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[132])))
	kR = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	f2 = *(*int32)(unsafe.Add(a, uint32(kR)+72))
	if f2 == 0 {
		goto b8
	}
	kS = m.T0[f2].(func(*base.Module, int32, int32) int32)(m, Z, f1)
	a = m.M
	ax = kS
b9:
	f3 = 41
	if ax == 0 {
		i = f3
		j = Y
		k = Z
		goto d
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < f4 {
		goto aB
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = f5
	if f5 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aB:
	aa = Fn8849(m, Y, ax, 0)
	a = m.M
	if aa != 0 {
		goto ca
	}
	h = ax
	l = 40
	n = Y
	o = 0
	goto c
b8:
	kT = m.Env.PyObject_GetAttr(m, Z, f1)
	a = m.M
	ax = kT
	goto b9
ca:
	f6 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < f6 {
		goto aC
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = f7
	if f7 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aC:
	f8 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < f8 {
		goto aD
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = f9
	if f9 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aD:
	kU = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[130])))
	ab = Fn8848(m, kV)
	a = m.M
	if ab == 0 {
		i = 42
		j = 0
		k = aa
		goto d
	}
	kW = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[132])))
	kX = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(kX)+72))
	if gb == 0 {
		goto cb
	}
	kY = m.T0[gb].(func(*base.Module, int32, int32) int32)(m, ab, ga)
	a = m.M
	ay = kY
cc:
	if ay != 0 {
		goto cd
	}
	e = ab
	f = 42
	g = aa
	goto b
cb:
	kZ = m.Env.PyObject_GetAttr(m, ab, ga)
	a = m.M
	ay = kZ
	goto cc
cd:
	gc = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gc {
		goto aE
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gd
	if gd != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aE:
	ge = 0
	aV = Fn8849(m, aa, ay, ge)
	a = m.M
	if aV == ge {
		i = f3
		j = ay
		k = aa
		goto d
	}
	gf = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gf {
		goto aF
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gg
	if gg != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aF:
	gh = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gh {
		goto aG
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gi
	if gi != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aG:
	bZ = 0
	gj = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[77])))
	k1 = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[132])))
	k2 = m.Env.PyDict_SetItem(m, k0, k1, aV)
	a = m.M
	if k2 < bZ {
		g7 = aV
		g8 = bZ
		goto J
	}
	gk = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < gk {
		goto aH
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = gl
	if gl != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aH:
	k3 = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[96])))
	ac = Fn8848(m, k4)
	a = m.M
	if ac == 0 {
		c = 1
		d = 44
		goto a
	}
	k5 = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[133])))
	k6 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	gn = *(*int32)(unsafe.Add(a, uint32(k6)+72))
	if gn == 0 {
		goto ce
	}
	k7 = m.T0[gn].(func(*base.Module, int32, int32) int32)(m, ac, gm)
	a = m.M
	az = k7
cf:
	if az != 0 {
		goto cg
	}
	e = ac
	f = 44
	g = bZ
	goto b
ce:
	k8 = m.Env.PyObject_GetAttr(m, ac, gm)
	a = m.M
	az = k8
	goto cf
cg:
	gp = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gp {
		goto aI
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gq
	if gq != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aI:
	k9 = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[134])))
	gr = Fn8850(m, az, la)
	a = m.M
	if !(0 <= gr) {
		p = 44
		q = az
		goto e
	}
	gs = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gs {
		goto aJ
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = gt
	if gt != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aJ:
	if gr == 0 {
		goto ch
	}
	b0 = m.G1
	lb = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lb
	lc = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[135])))
	gu = 1
	ld = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[136])))
	aW = Fn8846(m, lc, b+48, gu, ld, gu)
	a = m.M
	if aW != 0 {
		goto ci
	}
	c = 1
	d = 45
	goto a
h:
	u = m.Env.PyDict_New(m)
	a = m.M
	if u != 0 {
		goto cj
	}
	c = 1
	d = 51
	goto a
aK:
	m.Env.X_Py_Dealloc(m, gY)
	a = m.M
	goto h
ch:
	b1 = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lq
	lr = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[137])))
	gJ = 1
	ls = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[138])))
	aY = Fn8846(m, lr, b+48, gJ, ls, gJ)
	a = m.M
	if aY != 0 {
		goto ck
	}
	c = 1
	d = 48
	goto a
ci:
	le = Fn8847(m, aW)
	a = m.M
	if !(0 <= le) {
		p = 45
		q = aW
		goto e
	}
	gv = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gv {
		goto aL
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = gw
	if gw != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aL:
	lf = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[132])))
	ad = Fn8848(m, lg)
	a = m.M
	if ad == 0 {
		c = 1
		d = 46
		goto a
	}
	lh = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[135])))
	ae = Fn8848(m, li)
	a = m.M
	if ae == 0 {
		p = 46
		q = ad
		goto e
	}
	lj = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[132])))
	lk = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	gy = *(*int32)(unsafe.Add(a, uint32(lk)+72))
	if gy == 0 {
		goto cl
	}
	ll = m.T0[gy].(func(*base.Module, int32, int32) int32)(m, ae, gx)
	a = m.M
	aA = ll
cm:
	if aA != 0 {
		goto cn
	}
	h = ae
	l = 46
	n = ad
	o = 0
	goto c
cl:
	lm = m.Env.PyObject_GetAttr(m, ae, gx)
	a = m.M
	aA = lm
	goto cm
cn:
	gz = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gz {
		goto aM
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gA
	if gA != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aM:
	aX = Fn8849(m, ad, aA, 1)
	a = m.M
	if aX == 0 {
		i = 46
		j = ad
		k = aA
		goto d
	}
	gB = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gB {
		goto aN
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gC
	if gC != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aN:
	gD = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gD {
		goto aO
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = gE
	if gE != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aO:
	gF = 0
	gG = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[77])))
	lo = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[132])))
	lp = m.Env.PyDict_SetItem(m, ln, lo, aX)
	a = m.M
	if !(gF <= lp) {
		e = aX
		f = 46
		g = gF
		goto b
	}
	gH = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < gH {
		goto h
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = gI
	if gI == 0 {
		gY = aX
		goto aK
	}
	goto h
ck:
	bi = 0
	lt = Fn8847(m, aY)
	a = m.M
	if !(bi <= lt) {
		h = aY
		l = 48
		n = bi
		o = 0
		goto c
	}
	gK = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < gK {
		goto aP
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = gL
	if gL != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aP:
	lu = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[132])))
	af = Fn8848(m, lv)
	a = m.M
	if af == 0 {
		c = 1
		d = 49
		goto a
	}
	b2 = 49
	lw = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[137])))
	ag = Fn8848(m, lx)
	a = m.M
	if ag == 0 {
		h = af
		l = b2
		n = bi
		o = 0
		goto c
	}
	ly = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[132])))
	lz = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	gN = *(*int32)(unsafe.Add(a, uint32(lz)+72))
	if gN == 0 {
		goto co
	}
	lA = m.T0[gN].(func(*base.Module, int32, int32) int32)(m, ag, gM)
	a = m.M
	aB = lA
cp:
	if aB != 0 {
		goto cq
	}
	h = af
	l = b2
	n = bi
	o = ag
	goto c
co:
	lB = m.Env.PyObject_GetAttr(m, ag, gM)
	a = m.M
	aB = lB
	goto cp
cq:
	gO = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gO {
		goto aQ
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gP
	if gP != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aQ:
	aZ = Fn8849(m, af, aB, 1)
	a = m.M
	if aZ == 0 {
		h = af
		l = b2
		n = aB
		o = 0
		goto c
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gQ {
		goto aR
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gR
	if gR != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aR:
	gS = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gS {
		goto aS
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = gT
	if gT != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aS:
	gU = 0
	gV = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[77])))
	lD = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[132])))
	lE = m.Env.PyDict_SetItem(m, lC, lD, aZ)
	a = m.M
	if !(gU <= lE) {
		i = 49
		j = gU
		k = aZ
		goto d
	}
	gW = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < gW {
		goto h
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gX
	if gX != 0 {
		goto h
	}
	gY = aZ
	goto aK
cj:
	gZ = 51
	g0 = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[139])))
	lG = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[140])))
	lH = m.Env.PyDict_SetItem(m, u, lF, lG)
	a = m.M
	if !(0 <= lH) {
		i = gZ
		j = 0
		k = u
		goto d
	}
	bj = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[141])))
	lJ = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[142])))
	lK = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[77])))
	lL = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[143])))
	ah = Fn8851(m, lI, lJ, lK, lL)
	a = m.M
	if ah == 0 {
		i = gZ
		j = 0
		k = u
		goto d
	}
	lM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+76)) = u
	a5 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a5 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = a5 + 1
	if a5 == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = a5
	if a5 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	g1 = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[77])))
	lO = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[141])))
	lP = m.Env.PyDict_SetItem(m, lN, lO, ah)
	a = m.M
	if !(0 <= lP) {
		p = 51
		q = ah
		goto e
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < g2 {
		goto aT
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = g3
	if g3 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aT:
	a0 = m.Env.PyDict_New(m)
	a = m.M
	if a0 == 0 {
		goto g
	}
	g4 = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[77])))
	lR = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[144])))
	lS = m.Env.PyDict_SetItem(m, lQ, lR, a0)
	a = m.M
	if !(0 <= lS) {
		p = 1
		q = a0
		goto e
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < g5 {
		goto f
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = g6
	if g6 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	goto f
aY:
	l1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if l1 != 0 {
		goto f
	}
	l2 = m.G1
	l3 = m.G3
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.Env.PyErr_SetString(m, l4, l2+47195)
	a = m.M
	goto f
a0:
	ho = 0
	goto a1
}
func Fn11650(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn11537(m, l0)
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
	Fn11640(m)
	a = m.M
	Fn11527(m, hj+11904, B, hj+1262)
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
	Fn11514(m, iP)
	a = m.M
	G = 0
	Fn11514(m, G)
	a = m.M
	iQ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn11514(m, iQ)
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
	iS = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[145])))
	I = Fn11641(m, iS)
	a = m.M
	if I == 0 {
		av = l1
		aO = G
		aP = dN
		goto v
	}
	iT = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[146])))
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
	Fn11648(m, av, ju, jv, jw)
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
	hS = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[147])))
	bd = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[145])))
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
	cI = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[146])))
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
	cw = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[148])))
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
	m.Env.PyErr_SetString(m, hq, ho+78268)
	a = m.M
	d = l1
	e = a8
	f = ch
	goto a
bl:
	hr = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[149])))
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
	hA = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[150])))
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
	cA = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[148])))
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
	cV = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[151])))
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
	ie = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[152])))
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
	be = Fn11569(m, bd)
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
	e5 = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[148])))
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
	Fn11559(m, jP, aV, aV, aV)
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
	jF = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[153])))
	if jF == 0 {
		goto X
	}
	jG = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[154])))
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
	eU = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[155])))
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
	Fn11514(m, bk)
	a = m.M
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bw
	iN = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn11514(m, iN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bw
	iO = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn11514(m, iO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bw
	goto f
a4:
	ij = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[154])))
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
	dg = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[155])))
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
	dk = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[156])))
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
	dC = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[155])))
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
	dE = Fn11645(m, l0, ae, b+60)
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
	iB = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[157])))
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
	ds = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[155])))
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
	Fn11527(m, ee+11875, 125, ee+1262)
	a = m.M
	Fn11642(m, l1, b+56, b+48, b+52)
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
	ek = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[151])))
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
	Fn11514(m, bN)
	a = m.M
	Fn11647(m, au, b+20, b+16, b+12)
	a = m.M
	Fn11642(m, au, b+32, b+28, b+24)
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
	Fn11648(m, au, jo, jp, jq)
	a = m.M
	jr = *(*int32)(unsafe.Add(a, uint32(b)+32))
	js = *(*int32)(unsafe.Add(a, uint32(b)+28))
	jt = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn11554(m, au, jr, js, jt)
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
	jn = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[152])))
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
	e9 = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[148])))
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
	Fn11559(m, ak, bV, bV, bV)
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
	Fn11514(m, jZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ay
	Fn11514(m, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ay
	j0 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn11514(m, j0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ay
	Fn11647(m, ax, b+12, b+16, b+20)
	a = m.M
	Fn11642(m, ax, b+36, b+40, b+44)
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
	Fn11648(m, ax, j4, j5, j6)
	a = m.M
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	j8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	j9 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn11554(m, ax, j7, j8, j9)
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
	ff = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[158])))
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
	fn = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[159])))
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
	fH = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[160])))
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
	Fn11559(m, kH, K, K, K)
	a = m.M
	aZ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = K
	kI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn11514(m, kI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	Fn11514(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	kJ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn11514(m, kJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K
	Fn11647(m, aZ, b+44, b+40, b+36)
	a = m.M
	Fn11642(m, aZ, b+20, b+16, b+12)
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
	Fn11648(m, aZ, kN, kO, kP)
	a = m.M
	kQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	kR = *(*int32)(unsafe.Add(a, uint32(b)+16))
	kS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn11554(m, aZ, kQ, kR, kS)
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
	Fn11514(m, kT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	Fn11514(m, fT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	kU = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn11514(m, kU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = E
	Fn11647(m, az, b+12, b+16, b+20)
	a = m.M
	Fn11642(m, az, b+36, b+40, b+44)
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
	Fn11648(m, az, kY, kZ, k0)
	a = m.M
	k1 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	k2 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	k3 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn11554(m, az, k1, k2, k3)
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
	km = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[161])))
	al = m.Env.PyObject_VectorcallMethod(m, km, b, int32(-2147483647), aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = al
	Fn11514(m, u)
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
	ko = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[162])))
	fv = Fn11651(m, al, ko)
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
	la = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[145])))
	L = Fn11641(m, la)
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
	gc = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[160])))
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
	f0 = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[146])))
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
	f8 = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[160])))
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
	ll = Fn11652(m, ab, lk)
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
	gk = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[159])))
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
	Fn11514(m, mn)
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
	lz = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[163])))
	w = m.Env.PyObject_VectorcallMethod(m, lz, b, int32(-2147483647), a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	Fn11514(m, v)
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
	gx = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[159])))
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
	gS = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[160])))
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
	Fn11514(m, z)
	a = m.M
	Fn11514(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	mb = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn11514(m, mb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	mc = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn11514(m, mc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z
	Fn11647(m, aC, b+44, b+40, b+36)
	a = m.M
	Fn11642(m, aC, b+20, b+16, b+12)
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
	Fn11648(m, aC, mg, mh, mi)
	a = m.M
	mj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	mk = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ml = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn11554(m, aC, mj, mk, ml)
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
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[161])))
	aA = m.Env.PyObject_VectorcallMethod(m, lJ, b, int32(-2147483647), a1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aA
	Fn11514(m, x)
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
	gH = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[159])))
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
	lP = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[164])))
	aB = m.Env.PyObject_VectorcallMethod(m, lP, b, int32(-2147483647), a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aB
	Fn11514(m, y)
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
	l3 = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[165])))
	am = Fn11641(m, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = am
	cc = 195
	if am == a3 {
		O = a3
		P = cc
		goto d
	}
	l4 = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[160])))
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
	Fn11559(m, lY, cb, cb, cb)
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
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l9
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an
	ao = Fn11553(m, am, b+4, -2147483646, a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ao
	Fn11514(m, a4)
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
	Fn11559(m, ao, cf, cf, ma)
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
func Fn12681(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, gE, b, k, au, av, b9, bc, ca, bd, cb, be, cc, bf, cd, bg int32
	var ce, bh, cf, bi, cg, gF, gG, bj, ch, bk, ci, bl, cj, bm, ck, bn int32
	var cl, bo, cm, bp, cn, aw, gH, gI, gJ, gK, gL, co, cp, bq, br, gM int32
	var bs, bt, I, J, gN, gO, gP, gQ, cq, cr, gR, gS, gT, gU, K, c int32
	var bu, cs, gV, ct, gW, cu, gX, bv, gY, ab, cv, cw, gZ, g0, g1, g2 int32
	var g3, cx, q, g4, cy, g5, cz, g6, g7, D, cA, cB, cC, cD, cE, g8 int32
	var cF, g9, bw, ha, ac, cG, cH, hb, hc, hd, he, hf, cI, r, hg, cJ int32
	var hh, cK, hi, hj, n, cL, cM, cN, cO, hk, hl, o, cP, bx, cQ, cR int32
	var cS, hm, hn, ho, hp, hq, cT, cU, cV, cW, hr, cX, hs, by, ht, ad int32
	var cY, cZ, hu, hv, hw, hx, hy, c0, s, hz, c1, hA, c2, hB, hC, t int32
	var c3, c4, hD, hE, bz, bA, c5, c6, c7, c8, c9, L, ae, da, bB, e int32
	var db, dc, dd, de, hF, df, hG, hH, dg, dh, ax, di, hI, dj, bC, dk int32
	var dl, af, hJ, hK, hL, hM, dm, dn, do, hN, hO, hP, ay, dp, bD, dq int32
	var dr, bE, ds, ag, ah, dt, du, l, dv, dw, hQ, bF, z, ai, hR, hS int32
	var dx, dy, dz, dA, dB, aj, ak, dC, dD, hT, dE, hU, dF, hV, d, f int32
	var dG, hW, bG, hX, al, dH, dI, hY, hZ, h0, dJ, u, h1, dK, h2, dL int32
	var h3, h4, p, bH, dM, dN, h, bI, dO, h5, h6, h7, dP, h8, h9, ia int32
	var dQ, ib, ic, id, dR, ie, ig, ih, dS, ii, ij, ik, il, dT, im, in int32
	var io, bJ, ip, iq, ir, is, it, iu, dU, dV, iv, iw, bK, bL, dW, dX int32
	var dY, dZ, bM, d0, am, d1, E, d2, d3, d4, d5, ix, d6, iy, d7, iz int32
	var iA, d8, d9, ea, eb, iB, ec, bN, iC, iD, az, ed, ee, ef, eg, eh int32
	var bO, iE, iF, N, ei, ej, an, aA, ek, iG, F, el, iH, iI, A, em int32
	var en, eo, ep, bP, bQ, bR, iJ, eq, iK, er, iL, iM, v, es, iN, et int32
	var iO, eu, iP, iQ, ev, ew, bS, bT, bU, bV, ex, ey, ez, eA, eB, iR int32
	var eC, iS, eD, eE, eF, eG, bW, eH, O, bX, bY, bZ, b0, aB, aC, eI int32
	var eJ, eK, eL, eM, eN, P, Q, b1, R, S, T, U, aD, eO, eP, eQ int32
	var eR, eS, eT, eU, eV, eW, eX, eY, w, b2, iT, eZ, e0, b3, e1, ao int32
	var e2, b4, e3, x, y, b5, iU, e4, e5, iV, iW, aE, e6, e7, e8, e9 int32
	var fa, fb, iX, iY, aF, fc, fd, fe, ff, fg, aG, fh, fi, fj, fk, fl int32
	var fm, V, aH, aI, iZ, i0, aJ, fn, fo, fp, fq, fr, fs, ft, ap, fu int32
	var aK, fv, fw, fx, fy, fz, fA, aL, fB, fC, fD, aM, fE, fF, fG, aN int32
	var fH, fI, aq, fJ, fK, fL, fM, fN, i1, fO, fP, i2, i3, i4, B, C int32
	var fQ, i5, fR, i6, fS, fT, fU, aO, aP, aQ, aR, fV, fW, W, X, Y int32
	var aS, aT, aU, fX, fY, G, H, i7, fZ, i8, f0, i9, f1, ja, g, i int32
	var j, f2, jb, b6, b7, aV, aW, f3, Z, aa, f4, f5, aX, f6, f7, aY int32
	var f8, f9, aZ, ga, gb, a0, gc, gd, a1, ge, gf, a2, gg, gh, a3, gi int32
	var gj, gk, gl, ar, a4, jc, jd, je, a5, gm, gn, a6, gp, gq, a7, gr int32
	var gs, a8, gt, gu, a9, gv, gw, ba, gx, gy, bb, gz, gA, gB, gC, gD int32
	var as int32
	var b8, jf, jg, jh, ji int64
	_, _, _, _, _, _ = gJ, hM, hP, i0, i4, je
	at = 0
	gE = m.G0
	b = gE - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = at
	b8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b8
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == at {
		as = at
		goto e
	}
	au = m.G1
	jf = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ji
	if l3 == 0 {
		goto Z
	}
	av = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if av < 0 {
		goto f
	}
	if av == 0 {
		goto Z
	}
	b9 = l1 + l2<<2
	switch l2 {
	case 0:
		goto a3
	case 1:
		goto aa
	case 2:
		goto ab
	case 3:
		goto ac
	case 4:
		goto ad
	case 5:
		goto ae
	case 6:
		goto af
	case 7:
		goto a4
	default:
	}
a5:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 7
	aw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aw + 9592
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aw + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aw + 30434
	gH = m.G10
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	gJ = m.Env.PyErr_Format(m, gI, aw+123345, b+48)
	a = m.M
g:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if a6 == 0 {
		goto o
	}
	gp = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gp {
		goto o
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gq
	if gq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
o:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if a7 == 0 {
		goto p
	}
	gr = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gr {
		goto p
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = gs
	if gs != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
p:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if a8 == 0 {
		goto q
	}
	gt = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gt {
		goto q
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = gu
	if gu != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
q:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if a9 == 0 {
		goto r
	}
	gv = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gv {
		goto r
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = gw
	if gw != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
r:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ba == 0 {
		goto s
	}
	gx = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gx {
		goto s
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = gy
	if gy != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
s:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bb == 0 {
		goto t
	}
	gz = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gz {
		goto t
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = gA
	if gA != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
t:
	gB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741824 <= gB {
		goto ag
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gC
	if gC != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ag:
	gD = m.G1
	Fn12445(m, gD+9492, 849, gD+903)
	a = m.M
	as = at
e:
	m.G0 = b + 192
	return as
f:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if a5 == 0 {
		goto g
	}
	gm = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gm {
		goto g
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = gn
	if gn != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 7
	a4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a4 + 9592
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a4 + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a4 + 30434
	jc = m.G10
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	je = m.Env.PyErr_Format(m, jd, a4+123345, b+80)
	a = m.M
	goto f
a6:
	ar = J + 2
	goto c
a7:
	ar = J + 3
	goto c
a8:
	ar = l2 + br
	goto c
h:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+168))
	gR = *(*int32)(unsafe.Add(a, uint32(b)+164))
	gS = *(*int32)(unsafe.Add(a, uint32(b)+160))
	gT = *(*int32)(unsafe.Add(a, uint32(b)+152))
	gU = *(*int32)(unsafe.Add(a, uint32(b)+148))
	K = *(*int32)(unsafe.Add(a, uint32(b)+144))
	c = *(*int32)(unsafe.Add(a, uint32(b)+156))
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bu
	cs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cs {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cs + 1
a9:
	gV = m.G5
	ct = *(*int32)(unsafe.Add(a, uint32(gV)))
	if 1073741823 < ct {
		goto ba
	}
	gW = m.G5
	*(*int32)(unsafe.Add(a, uint32(gW))) = ct + 1
ba:
	cu = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[171])))
	bv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[172])))
	gY = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, gX, bv, gY)
	a = m.M
	if ab == 0 {
		goto bb
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cv {
		q = ab
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cv + 1
	q = ab
ah:
	g4 = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[173])))
	g5 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(g5)+72))
	if cz == 0 {
		goto bc
	}
	g6 = m.T0[cz].(func(*base.Module, int32, int32) int32)(m, q, cy)
	a = m.M
	D = g6
bd:
	if D != 0 {
		goto be
	}
	fS = q
	fT = 851
bf:
	fU = 0
	aO = fS
	aP = fU
	aQ = fU
	aR = fT
bg:
	fV = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fV {
		W = aP
		X = aQ
		Y = aR
		goto i
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fW
	if fW != 0 {
		W = aP
		X = aQ
		Y = aR
		goto i
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	W = aP
	X = aQ
	Y = aR
i:
	if X == 0 {
		G = W
		H = Y
		goto u
	}
	aS = W
	aT = X
	aU = Y
bh:
	fX = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fX {
		G = aS
		H = aU
		goto u
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fY
	if fY != 0 {
		G = aS
		H = aU
		goto u
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	G = aS
	H = aU
u:
	i7 = m.G5
	if G != 0 {
		goto bi
	}
	g = i7
	i = c
	j = H
a:
	f2 = m.G1
	Fn12445(m, f2+9492, j, f2+903)
	a = m.M
	jb = *(*int32)(unsafe.Add(a, uint32(g)))
	b6 = jb
	b7 = g
	aV = 0
	aW = i
bj:
	if 1073741823 < b6 {
		Z = aV
		aa = aW
		goto v
	}
	f3 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = f3
	if f3 != 0 {
		Z = aV
		aa = aW
		goto v
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
	Z = aV
	aa = aW
v:
	f4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < f4 {
		goto ai
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = f5
	if f5 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ai:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aX == 0 {
		goto w
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < f6 {
		goto w
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = f7
	if f7 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
w:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aY == 0 {
		goto x
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < f8 {
		goto x
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = f9
	if f9 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
x:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aZ == 0 {
		goto y
	}
	ga = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ga {
		goto y
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gb
	if gb != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
y:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if a0 == 0 {
		goto z
	}
	gc = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gc {
		goto z
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gd
	if gd != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
z:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if a1 == 0 {
		goto A
	}
	ge = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ge {
		goto A
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = gf
	if gf != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
A:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if a2 == 0 {
		goto B
	}
	gg = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gg {
		goto B
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = gh
	if gh != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
B:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if a3 == 0 {
		goto C
	}
	gi = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gi {
		goto C
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gj
	if gj != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
C:
	gk = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741824 <= gk {
		as = Z
		goto e
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gl
	if gl != 0 {
		as = Z
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	as = Z
	goto e
aj:
	co = 3
	cp = l2 & co
	if cp == co {
		bt = l2
		goto bk
	}
	bq = b + 144 + l2<<2
	br = 0
bl:
	gM = *(*int32)(unsafe.Add(a, uint32(bq)))
	if gM == 0 {
		goto a8
	}
	bs = br + 1
	if cp^bs != 3 {
		bq = bq + 4
		br = bs
		goto bl
	}
	bt = l2 + bs
bk:
	if uint32(l2+-4) < 3 {
		goto h
	}
	I = b + 144 + bt<<2
	J = bt
bm:
	gN = *(*int32)(unsafe.Add(a, uint32(I)))
	if gN == 0 {
		ar = J
		goto c
	}
	gO = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if gO != 0 {
		goto bn
	}
	ar = J + 1
	goto c
a3:
	gK = m.G1
	gL = Fn12564(m, l3, b9, b+112, k, b+144, l2, av, gK+9592, 1)
	a = m.M
	if gL < 0 {
		goto f
	}
	goto aj
Z:
	if l2 != 7 {
		goto a5
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l1)))
	ch = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < ch {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = ch + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ci {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = ci + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cj {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cj + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < ck {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = ck + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cl = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < cl {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = cl + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cm = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < cm {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = cm + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	cn = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cn {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cn + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bp
	goto h
aa:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)))
	cg = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cg {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cg + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bi
	gF = m.G1
	gG = Fn12564(m, l3, b9, b+112, k, b+144, l2, av, gF+9592, 1)
	a = m.M
	if gG < 0 {
		goto f
	}
	if 6 < uint32(l2) {
		goto h
	}
	goto aj
ab:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cf {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cf + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bh
	goto aa
ac:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ce {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = ce + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bg
	goto ab
ad:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < cd {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = cd + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bf
	goto ac
ae:
	be = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < cc {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = cc + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = be
	goto ad
af:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cb = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cb {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = cb + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bd
	goto ae
a4:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ca = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ca {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = ca + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bc
	goto af
bn:
	gP = *(*int32)(unsafe.Add(a, uint32(I+8)))
	if gP == 0 {
		goto a6
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(I+12)))
	if gQ == 0 {
		goto a7
	}
	cq = J + 4
	if cq != 7 {
		I = I + 16
		J = cq
		goto bm
	}
	goto h
bb:
	cw = m.Env.PyErr_Occurred(m)
	a = m.M
	if cw == 0 {
		goto ak
	}
	gZ = m.G11
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = m.G5
	g2 = m.Env.PyErr_GivenExceptionMatches(m, cw, g0)
	a = m.M
	if g2 != 0 {
		goto bC
	}
	g = g1
	i = c
	j = 851
	goto a
ak:
	g3 = m.G5
	cx = Fn12448(m, bv)
	a = m.M
	if cx != 0 {
		q = cx
		goto ah
	}
	g = g3
	i = c
	j = 851
	goto a
bC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ak
bc:
	g7 = m.Env.PyObject_GetAttr(m, q, cy)
	a = m.M
	D = g7
	goto bd
al:
	ja = m.G5
	g = ja
	i = c
	j = f1
	goto a
be:
	cA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cA {
		goto am
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cB
	if cB != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
am:
	cC = Fn12584(m, c, D)
	a = m.M
	if 0 <= cC {
		goto bD
	}
	B = D
	C = 851
d:
	fQ = *(*int32)(unsafe.Add(a, uint32(B)))
	i5 = m.G5
	if 1073741823 < fQ {
		g = i5
		i = c
		j = C
		goto a
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fR
	i6 = m.G5
	if fR != 0 {
		g = i6
		i = c
		j = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	f1 = C
	goto al
bD:
	cD = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cD {
		goto an
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cE
	if cE != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
an:
	g8 = m.G5
	if cC == 0 {
		d = g8
		f = c
		goto D
	}
	cF = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[171])))
	bw = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[174])))
	ha = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, g9, bw, ha)
	a = m.M
	if ac == 0 {
		goto bE
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cG {
		r = ac
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cG + 1
	r = ac
ao:
	hg = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[175])))
	hh = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(hh)+72))
	if cK == 0 {
		goto bF
	}
	hi = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, r, cJ)
	a = m.M
	n = hi
bG:
	if n != 0 {
		goto bH
	}
	aS = 0
	aT = r
	aU = 851
	goto bh
ap:
	fK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fK {
		goto aq
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fL
	if fL != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aq:
	fM = 0
	fN = 856
	i1 = Fn12603(m)
	a = m.M
	if i1 != 0 {
		W = fM
		X = z
		Y = fN
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fJ
	fO = m.G1
	if z != 0 {
		goto bI
	}
	fP = 30434
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fO + fP
	i2 = m.G25
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	i4 = m.Env.PyErr_Format(m, i3, fO+59554, b+32)
	a = m.M
	W = fM
	X = z
	Y = fN
	goto i
D:
	dG = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[171])))
	bG = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[172])))
	hX = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, hW, bG, hX)
	a = m.M
	if al == 0 {
		goto bK
	}
	dH = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dH {
		u = al
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = dH + 1
	u = al
ar:
	h1 = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[176])))
	h2 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(h2)+72))
	if dL == 0 {
		goto bL
	}
	h3 = m.T0[dL].(func(*base.Module, int32, int32) int32)(m, u, dK)
	a = m.M
	p = h3
bM:
	bH = 858
	if p != 0 {
		goto bN
	}
	bP = u
	bQ = bH
	bR = 0
as:
	eJ = bP
	eK = 0
	eL = bQ
	eM = bR
bO:
	eN = 0
	P = eJ
	Q = eK
	b1 = eL
	R = eN
	S = eN
	T = eM
at:
	U = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aD
	if R == aD {
		goto E
	}
	eO = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eO {
		goto E
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eP
	if eP != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
E:
	if S == 0 {
		goto F
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eQ {
		goto F
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eR
	if eR != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
F:
	if P == 0 {
		goto G
	}
	eS = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eS {
		goto G
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eT
	if eT != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
G:
	if Q == 0 {
		goto H
	}
	eU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eU {
		goto H
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eV
	if eV != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
H:
	if T == 0 {
		goto I
	}
	eW = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eW {
		goto I
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eX
	if eX != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
I:
	eY = *(*int32)(unsafe.Add(a, uint32(U)+92))
	w = *(*int32)(unsafe.Add(a, uint32(eY)))
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(eY))) = b2
	if w == b2 {
		goto bP
	}
	iT = m.G5
	if w != iT {
		goto bQ
	}
bP:
	if w == 0 {
		goto J
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eZ {
		goto J
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = e0
	if e0 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
J:
	e3 = 0
	x = e3
	y = e3
	b5 = b2
bR:
	Fn12582(m, U, b+188, b+184, b+180)
	a = m.M
	iU = m.G5
	if d == iU {
		goto j
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < e4 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = e4 + 1
bS:
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e5
	iV = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	aE = m.Env.PyObject_VectorcallMethod(m, iW, b+112, int32(-2147483647), e5)
	a = m.M
	e6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < e6 {
		goto au
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = e7
	if e7 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
au:
	if aE != 0 {
		goto bT
	}
	ap = 867
bU:
	fu = *(*int32)(unsafe.Add(a, uint32(U)+92))
	aK = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = b5
	if aK == 0 {
		goto K
	}
	fv = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fv {
		goto K
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fw
	if fw != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
K:
	if y == 0 {
		goto L
	}
	fx = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fx {
		goto L
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fy
	if fy != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
L:
	if x == 0 {
		goto M
	}
	fz = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fz {
		goto M
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fA
	if fA != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
M:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if aL == 0 {
		goto N
	}
	fB = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fB {
		goto N
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fC
	if fC != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
N:
	fD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fD
	aM = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if aM == fD {
		goto O
	}
	fE = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fE {
		goto O
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fF
	if fF != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
O:
	fG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fG
	aN = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if aN == fG {
		aq = ap
		goto k
	}
	fH = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fH {
		aq = ap
		goto k
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fI
	if fI != 0 {
		aq = ap
		goto k
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	aq = ap
k:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	g = d
	i = f
	j = aq
	goto a
bE:
	cH = m.Env.PyErr_Occurred(m)
	a = m.M
	if cH == 0 {
		goto av
	}
	hb = m.G11
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = m.G5
	he = m.Env.PyErr_GivenExceptionMatches(m, cH, hc)
	a = m.M
	if he != 0 {
		goto bV
	}
	g = hd
	i = c
	j = 851
	goto a
av:
	hf = m.G5
	cI = Fn12448(m, bw)
	a = m.M
	if cI != 0 {
		r = cI
		goto ao
	}
	g = hf
	i = c
	j = 851
	goto a
bV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto av
bF:
	hj = m.Env.PyObject_GetAttr(m, r, cJ)
	a = m.M
	n = hj
	goto bG
bH:
	cL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cL {
		goto aw
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cM
	if cM != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aw:
	cN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cN {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cN + 1
bW:
	cO = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = n
	o = m.Env.PyObject_VectorcallMethod(m, hl, b+112, int32(-2147483646), int32(0))
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cP {
		goto P
	}
	bx = cP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bx
	if bx != 0 {
		cR = bx
		goto bX
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cQ {
		goto P
	}
	cR = cQ
bX:
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cS
	if cS != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
P:
	hm = m.G5
	if o == 0 {
		g = hm
		i = c
		j = 851
		goto a
	}
	hn = m.G31
	if o == hn {
		goto ax
	}
	ho = m.G30
	if o == ho {
		goto ax
	}
	hp = m.G5
	if o != hp {
		goto bY
	}
ax:
	hq = m.G31
	cU = base.B2i32(o == hq)
bZ:
	cV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cV {
		goto ay
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cW
	if cW != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ay:
	hr = m.G5
	if cU == 0 {
		d = hr
		f = c
		goto D
	}
	cX = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[171])))
	by = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[180])))
	ht = *(*int32)(unsafe.Add(a, uint32(by)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, hs, by, ht)
	a = m.M
	if ad == 0 {
		goto b0
	}
	cY = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cY {
		s = ad
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cY + 1
	s = ad
az:
	hz = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[181])))
	hA = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(hA)+72))
	if c2 == 0 {
		goto b1
	}
	hB = m.T0[c2].(func(*base.Module, int32, int32) int32)(m, s, c1)
	a = m.M
	t = hB
b2:
	if t != 0 {
		goto b3
	}
	fS = s
	fT = 856
	goto bf
bY:
	cT = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if 0 <= cT {
		cU = cT
		goto bZ
	}
	B = o
	C = 851
	goto d
b0:
	cZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cZ == 0 {
		goto aA
	}
	hu = m.G11
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	hw = m.G5
	hx = m.Env.PyErr_GivenExceptionMatches(m, cZ, hv)
	a = m.M
	if hx != 0 {
		goto b4
	}
	g = hw
	i = c
	j = 856
	goto a
aA:
	hy = m.G5
	c0 = Fn12448(m, by)
	a = m.M
	if c0 != 0 {
		s = c0
		goto az
	}
	g = hy
	i = c
	j = 856
	goto a
b4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aA
b1:
	hC = m.Env.PyObject_GetAttr(m, s, c1)
	a = m.M
	t = hC
	goto b2
b3:
	c3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c3 {
		goto aB
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c4
	if c4 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aB:
	hD = *(*int32)(unsafe.Add(a, uint32(t)+4))
	hE = m.G43
	if hD == hE {
		goto b5
	}
	c9 = b + 116
	L = 0
	ae = t
	da = -2147483648
b6:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = L
	e = Fn12434(m, ae, c9, da, bB)
	a = m.M
	if L == bB {
		goto Q
	}
	db = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < db {
		goto Q
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dc
	if dc != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
Q:
	dd = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dd {
		goto aC
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = de
	if de != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aC:
	hF = m.G5
	if e != 0 {
		goto b7
	}
	g = hF
	i = c
	j = 856
	goto a
b5:
	bz = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(t)+12))
	c5 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < c5 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = c5 + 1
b8:
	c6 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < c6 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = c6 + 1
b9:
	c7 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c7 {
		goto aD
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c8
	if c8 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aD:
	c9 = b + 112
	L = bA
	ae = bz
	da = 1
	goto b6
b7:
	df = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hG = m.G21
	if df == hG {
		goto ca
	}
	hH = m.G20
	if df != hH {
		goto cb
	}
	dg = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dg != 2 {
		af = dg
		goto aE
	}
	dh = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(dh)))
	di = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < di {
		dj = dh
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = di + 1
	hI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dj = hI
cc:
	bC = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(bC)))
	if dk <= 1073741823 {
		dr = dk
		bE = bC
		ds = ax
		goto aF
	}
	ag = bC
	ah = ax
aG:
	dt = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dt {
		aj = ag
		ak = ah
		goto l
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = du
	if du == 0 {
		dz = e
		dA = ag
		dB = ah
		goto aH
	}
	aj = ag
	ak = ah
l:
	dC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dC {
		goto aI
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dD
	if dD != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aI:
	hT = m.G5
	dE = *(*int32)(unsafe.Add(a, uint32(hT)))
	if 1073741823 < dE {
		goto aJ
	}
	hU = m.G5
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(hU))) = dF
	if dF != 0 {
		goto aJ
	}
	hV = m.G5
	m.Env.X_Py_Dealloc(m, hV)
	a = m.M
aJ:
	d = aj
	f = ak
	goto D
aH:
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
	aj = dA
	ak = dB
	goto l
cb:
	l = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if l != 0 {
		goto cd
	}
	B = e
	C = 856
	goto d
aF:
	*(*int32)(unsafe.Add(a, uint32(bE))) = dr + 1
	ag = bE
	ah = ds
	goto aG
ce:
	ay = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dp = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dp {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = dp + 1
cf:
	bD = *(*int32)(unsafe.Add(a, uint32(e)+20))
	dq = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741824 <= dq {
		ag = bD
		ah = ay
		goto aG
	}
	dr = dq
	bE = bD
	ds = ay
	goto aF
aE:
	if af < 3 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	hJ = m.G1
	hK = m.G25
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	hM = m.Env.PyErr_Format(m, hL, hJ+123429, b)
	a = m.M
	B = e
	C = 856
	goto d
ca:
	dl = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dl == 2 {
		goto ce
	}
	af = dl
	goto aE
cg:
	dm = 856
	if af < 0 {
		B = e
		C = dm
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = af
	dn = m.G1
	if af == 1 {
		goto ch
	}
	do = 30434
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dn + do
	hN = m.G25
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	hP = m.Env.PyErr_Format(m, hO, dn+59554, b+16)
	a = m.M
	B = e
	C = dm
	goto d
ch:
	do = 123923
	goto ci
cd:
	dv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dv {
		goto aK
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dw
	if dw != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aK:
	hQ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(hQ)+112))
	z = m.T0[bF].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if z == 0 {
		fJ = 0
		goto ap
	}
	ai = m.T0[bF].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if ai == 0 {
		fJ = 1
		goto ap
	}
	hR = m.T0[bF].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	hS = Fn12606(m, hR)
	a = m.M
	if !(0 <= hS) {
		aO = l
		aP = ai
		aQ = z
		aR = 856
		goto bg
	}
	dx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dx {
		aj = ai
		ak = z
		goto l
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dy
	if dy != 0 {
		aj = ai
		ak = z
		goto l
	}
	dz = l
	dA = ai
	dB = z
	goto aH
m:
	eI = 0
	eJ = eI
	eK = eI
	eL = aB
	eM = aC
	goto bO
aL:
	aB = 858
	aC = 0
	goto m
bK:
	dI = m.Env.PyErr_Occurred(m)
	a = m.M
	if dI == 0 {
		goto cj
	}
	hY = m.G11
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	h0 = m.Env.PyErr_GivenExceptionMatches(m, dI, hZ)
	a = m.M
	if h0 == 0 {
		goto aL
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cj:
	dJ = Fn12448(m, bG)
	a = m.M
	if dJ == 0 {
		goto aL
	}
	u = dJ
	goto ar
bL:
	h4 = m.Env.PyObject_GetAttr(m, u, dK)
	a = m.M
	p = h4
	goto bM
R:
	P = bX
	Q = bY
	b1 = bZ
	R = p
	S = 0
	T = b0
	goto at
b:
	bX = 0
	bY = O
	bZ = 859
	b0 = h
	goto R
n:
	eF = m.G5
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < eG {
		Z = eF
		aa = f
		goto v
	}
	bW = m.G5
	eH = eG + 1
	*(*int32)(unsafe.Add(a, uint32(bW))) = eH
	b6 = eH
	b7 = bW
	aV = bW
	aW = f
	goto bj
ck:
	ey = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ey {
		goto aM
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ez
	if ez != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aM:
	eA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eA {
		goto aN
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eB
	if eB != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aN:
	iR = m.G5
	eC = *(*int32)(unsafe.Add(a, uint32(iR)))
	if 1073741823 < eC {
		goto cl
	}
	iS = m.G5
	*(*int32)(unsafe.Add(a, uint32(iS))) = eC + 1
cl:
	eD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eD {
		goto n
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eE
	if eE != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto n
S:
	ex = 0
	P = ex
	Q = bS
	b1 = bT
	R = ex
	S = bU
	T = bV
	goto at
cm:
	iJ = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[182])))
	iK = *(*int32)(unsafe.Add(a, uint32(K)+4))
	er = *(*int32)(unsafe.Add(a, uint32(iK)+72))
	if er == 0 {
		goto cn
	}
	iL = m.T0[er].(func(*base.Module, int32, int32) int32)(m, K, eq)
	a = m.M
	v = iL
co:
	if v != 0 {
		goto cp
	}
	es = 0
	bS = es
	bT = an
	bU = A
	bV = es
	goto S
bN:
	dM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dM {
		goto aO
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dN
	if dN != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aO:
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == 0 {
		bI = 0
		bX = bI
		bY = bI
		bZ = 859
		b0 = bI
		goto R
	}
	dO = 0
	h5 = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[183])))
	h7 = m.Env.PyDict_SetItem(m, h, h6, gT)
	a = m.M
	if h7 < dO {
		O = dO
		goto b
	}
	dP = 0
	h8 = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[184])))
	ia = m.Env.PyDict_SetItem(m, h, h9, f)
	a = m.M
	if ia < dP {
		O = dP
		goto b
	}
	dQ = 0
	ib = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[185])))
	id = m.Env.PyDict_SetItem(m, h, ic, gS)
	a = m.M
	if id < dQ {
		O = dQ
		goto b
	}
	dR = 0
	ie = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[186])))
	ih = m.Env.PyDict_SetItem(m, h, ig, gR)
	a = m.M
	if ih < dR {
		O = dR
		goto b
	}
	dS = 0
	ii = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[187])))
	ik = m.G30
	il = m.Env.PyDict_SetItem(m, h, ij, ik)
	a = m.M
	if il < dS {
		O = dS
		goto b
	}
	dT = 0
	im = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[188])))
	io = m.Env.PyDict_SetItem(m, h, in, cr)
	a = m.M
	if io < dT {
		O = dT
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ip = *(*int32)(unsafe.Add(a, uint32(bJ)+84))
	iq = m.G28
	if bJ == iq {
		goto aP
	}
	if ip&536870912 != 0 {
		goto aP
	}
	ir = m.G28
	is = m.Env.PyType_IsSubtype(m, bJ, ir)
	a = m.M
	if is == 0 {
		goto cq
	}
aP:
	it = Fn12598(m, h, k)
	a = m.M
	dU = it
cr:
	dV = 0
	if dV <= dU {
		goto cs
	}
	bX = h
	bY = 0
	bZ = 860
	b0 = dV
	goto R
cq:
	iu = Fn12599(m, h, k)
	a = m.M
	dU = iu
	goto cr
cs:
	iv = *(*int32)(unsafe.Add(a, uint32(p)+4))
	iw = m.G43
	if iv == iw {
		goto ct
	}
	bM = 0
	d0 = b + 116
	am = p
	d1 = -2147483647
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gU
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bM
	E = Fn12434(m, am, d0, d1, h)
	a = m.M
	Fn12417(m, bM)
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < d2 {
		goto aQ
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = d3
	if d3 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aQ:
	d4 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < d4 {
		goto aR
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = d5
	if d5 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aR:
	if E != 0 {
		goto cv
	}
	aB = bH
	aC = 0
	goto m
ct:
	bK = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dW = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < dW {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = dW + 1
cw:
	dX = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < dX {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = dX + 1
cx:
	dY = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dY {
		goto aS
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dZ
	if dZ != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aS:
	bM = bL
	d0 = b + 112
	am = bK
	d1 = 2
	goto cu
cv:
	ix = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[182])))
	iy = *(*int32)(unsafe.Add(a, uint32(K)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(iy)+76))
	if d7 == 0 {
		goto cy
	}
	iz = m.T0[d7].(func(*base.Module, int32, int32, int32) int32)(m, K, d6, E)
	a = m.M
	d8 = iz
cz:
	d9 = 0
	if d9 <= d8 {
		goto cA
	}
	bS = 0
	bT = bH
	bU = E
	bV = d9
	goto S
cy:
	iA = m.Env.PyObject_SetAttr(m, K, d6, E)
	a = m.M
	d8 = iA
	goto cz
cA:
	ea = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ea {
		goto aT
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eb
	if eb != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aT:
	iB = m.G5
	if d == iB {
		goto n
	}
	ec = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ec {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ec + 1
cB:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bN
	iC = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	az = m.Env.PyObject_VectorcallMethod(m, iD, b+112, int32(-2147483647), bN)
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ed {
		goto aU
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ee
	if ee != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aU:
	if az == 0 {
		aB = 862
		aC = bN
		goto m
	}
	ef = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ef {
		goto aV
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eg
	if eg != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aV:
	eh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eh {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eh + 1
cC:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bO
	iE = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	N = m.Env.PyObject_VectorcallMethod(m, iF, b+112, int32(-2147483647), bO)
	a = m.M
	ei = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ei {
		goto aW
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ej
	if ej != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aW:
	an = 863
	if N == 0 {
		aB = an
		aC = bO
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = N
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cr
	ek = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = iG
	F = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[191])))
	if F == aA {
		bP = N
		bQ = an
		bR = aA
		goto as
	}
	el = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < el {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = el + 1
cD:
	iH = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[192])))
	A = m.Env.PyObject_Vectorcall(m, iI, b+112|4, int32(-2147483646), F)
	a = m.M
	em = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < em {
		goto aX
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = en
	if en != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aX:
	eo = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eo {
		goto aY
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ep
	if ep != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aY:
	if A != 0 {
		goto cm
	}
	bP = 0
	bQ = an
	bR = aA
	goto as
cn:
	iM = m.Env.PyObject_GetAttr(m, K, eq)
	a = m.M
	v = iM
	goto co
cp:
	iN = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[184])))
	iO = *(*int32)(unsafe.Add(a, uint32(v)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(iO)+76))
	if eu == 0 {
		goto cE
	}
	iP = m.T0[eu].(func(*base.Module, int32, int32, int32) int32)(m, v, et, A)
	a = m.M
	ev = iP
cF:
	ew = 0
	if ew <= ev {
		goto ck
	}
	bS = v
	bT = an
	bU = A
	bV = ew
	goto S
cE:
	iQ = m.Env.PyObject_SetAttr(m, v, et, A)
	a = m.M
	ev = iQ
	goto cF
bQ:
	b3 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < e1 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = e1 + 1
cG:
	ao = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if ao != 0 {
		goto cH
	}
	b4 = 0
aZ:
	x = b4
	y = b3
	b5 = w
	goto bR
cH:
	e2 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < e2 {
		b4 = ao
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = e2 + 1
	b4 = ao
	goto aZ
j:
	fg = *(*int32)(unsafe.Add(a, uint32(U)+92))
	aG = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = b5
	if aG == 0 {
		goto T
	}
	fh = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fh {
		goto T
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fi
	if fi != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
T:
	if y == 0 {
		goto U
	}
	fj = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fj {
		goto U
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fk
	if fk != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
U:
	if x == 0 {
		goto V
	}
	fl = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fl {
		goto V
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fm
	if fm != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
V:
	V = *(*int32)(unsafe.Add(a, uint32(b)+180))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+188))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if aI == 0 {
		goto a0
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(aI)+20))
	if iZ == V {
		goto a0
	}
	i0 = m.Env.PyException_SetTraceback(m, aI, V)
	a = m.M
a0:
	aJ = *(*int32)(unsafe.Add(a, uint32(U)+88))
	*(*int32)(unsafe.Add(a, uint32(U)+88)) = aI
	if aJ == 0 {
		goto W
	}
	fn = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fn {
		goto W
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fo
	if fo != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
W:
	if aH == 0 {
		goto X
	}
	fp = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fp {
		goto X
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fq
	if fq != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
X:
	if V == 0 {
		goto Y
	}
	fr = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fr {
		goto Y
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fs
	if fs != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
Y:
	ft = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ft
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ft
	aq = b1
	goto k
bT:
	e8 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < e8 {
		goto a1
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = e9
	if e9 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
a1:
	fa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fa {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fa + 1
cI:
	fb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fb
	iX = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	aF = m.Env.PyObject_VectorcallMethod(m, iY, b+112, int32(-2147483647), fb)
	a = m.M
	fc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fc {
		goto a2
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fd
	if fd != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a2:
	if aF == 0 {
		ap = 868
		goto bU
	}
	fe = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fe {
		goto j
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ff
	if ff != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	goto j
bI:
	fP = 123923
	goto bJ
bi:
	fZ = *(*int32)(unsafe.Add(a, uint32(G)))
	i8 = m.G5
	if !(fZ <= 1073741823) {
		g = i8
		i = c
		j = H
		goto a
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = f0
	i9 = m.G5
	if f0 != 0 {
		g = i9
		i = c
		j = H
		goto a
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	f1 = H
	goto al
}
