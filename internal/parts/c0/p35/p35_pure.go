//go:build !arm64 && !amd64

package p35

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p34"
	"unsafe"
)

func Fn702(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var kC, b, cI, kD, cJ, cK, ed, cL, ee, cM, ef, cN, eg, cO, kE, kF int32
	var eh, kG, ei, kH, ej, a1, kI, cP, kJ, cQ, kK, bG, ek, cR, cS, el int32
	var cT, em, cU, en, kL, eo, kM, ep, a2, kN, eq, er, kO, kP, kQ, A int32
	var I, ai, es, et, g, eu, ev, kR, cV, kS, a3, ew, ex, kT, kU, kV int32
	var ey, Q, kW, kX, cW, cX, ez, eA, eB, eC, a4, eD, ax, eE, d, eF int32
	var eG, eH, eI, bH, eJ, eK, kY, kZ, eL, eM, eN, k0, cY, k1, a5, eO int32
	var eP, k2, k3, k4, eQ, R, k5, k6, cZ, c0, eR, eS, eT, eU, eV, ay int32
	var a6, eW, e, eX, eY, eZ, e0, bI, e1, e2, k7, k8, e3, k9, e4, la int32
	var c1, lb, a7, e5, e6, lc, ld, le, lf, lg, e7, S, lh, li, c2, c3 int32
	var e8, e9, fa, fb, a8, az, fc, fd, fe, ff, fg, fh, fi, fj, lj, lk int32
	var fk, ll, fl, lm, c, fm, c4, ln, lo, f, fn, fo, fp, c5, lp, lq int32
	var h, fq, fr, a9, fs, bJ, lr, ls, k, ft, fu, bK, lt, lu, lv, fv int32
	var lw, fw, fx, fy, lx, ly, lz, lA, fz, fA, fB, lB, lC, lD, lE, fC int32
	var fD, fE, lF, c6, fF, lG, lH, lI, lJ, fG, lK, fH, fI, c7, lL, lM int32
	var J, fJ, fK, lN, lO, lP, lQ, fL, fM, fN, fO, fP, fQ, c8, lR, lS int32
	var K, fR, fS, lT, lU, lV, lW, fT, fU, fV, fW, fX, fY, c9, lX, lY int32
	var L, fZ, f0, lZ, l4, l5, l6, f1, f2, f3, f4, f5, f6, l7, l8, ba int32
	var f7, l9, ma, f8, f9, ga, gb, gc, gd, ge, mb, mc, gf, gg, md, me int32
	var bb, gh, mf, mg, gi, gj, gk, gl, gm, gn, mh, mi, mj, mk, gp, gq int32
	var gr, gs, ml, mm, bc, gt, mn, mo, gu, gv, gw, gx, gy, gz, gA, da int32
	var mp, mq, aj, gB, gC, mr, gD, ms, gE, mt, mu, ak, gF, db, gG, bL int32
	var gH, gI, gJ, gK, gL, mv, mw, bd, bM, gM, mx, my, gN, gO, gP, gQ int32
	var gR, gS, mz, mA, mB, mC, gT, gU, gV, mD, mE, mF, mG, gW, gX, gY int32
	var gZ, mH, mI, be, g0, mJ, mK, g1, g2, g3, g4, g5, g6, g7, aA, mL int32
	var mM, N, g8, g9, mN, mO, mP, mQ, ha, hb, bN, hc, hd, he, mR, dc int32
	var hf, mS, mT, mU, hg, mV, hh, mW, mX, dd, j, mY, mZ, hi, bf, hj int32
	var m0, m1, O, m2, hk, hl, m3, m4, de, bO, df, m5, bP, dg, dh, hm int32
	var i, hn, ho, m6, m7, T, hp, hq, hr, m8, m9, bg, hs, ht, na, nb int32
	var di, dj, hu, hv, hw, hx, dk, hy, hz, bh, z, hA, hB, hC, hD, hE int32
	var nc, nd, U, hF, dl, ne, nf, bi, hG, hH, ng, nh, dm, dn, hI, hJ int32
	var hK, hL, do, hM, hN, bj, l, hO, hP, hQ, hR, dp, ni, hS, nj, hT int32
	var nk, nl, al, Y, hU, hV, nm, hW, nn, hX, no, np, am, nq, nr, aB int32
	var hY, hZ, h0, h1, aC, h2, h3, h4, h5, an, h6, h7, h8, h9, ns, ia int32
	var nt, ib, nu, nv, aD, ic, id, nw, ao, ie, ig, ih, ii, P, nx, dq int32
	var ij, ik, il, aE, dr, im, ds, bQ, dt, ny, nz, du, in, io, ip, Z int32
	var aa, iq, nA, nB, nC, ir, is, nD, it, nE, iu, nF, nG, ap, G, iv int32
	var iw, ix, iy, iz, nH, nI, V, nJ, nK, iA, iB, iC, aF, nL, nM, dv int32
	var dw, iD, iE, iF, iG, iH, bk, dx, iI, nN, nO, iJ, iK, iL, iM, iN int32
	var iO, iP, iQ, bR, bS, bT, dy, dz, dA, dB, dC, dD, dE, dF, iR, aG int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, iS, iT, bl, bm, bn, bo, bp, bq int32
	var br, bs, dG, nP, nQ, iU, iV, iW, iX, nR, nS, bt, iY, nT, nU, iZ int32
	var i0, i1, i2, i3, i4, i5, nV, nW, bu, bU, bV, i6, nX, nY, i7, i8 int32
	var i9, ja, jb, jc, jd, nZ, n0, je, jf, n1, n2, bv, jg, n3, n4, jh int32
	var ji, jj, jk, jl, jm, n5, jn, jo, bW, bX, bY, bZ, jp, jq, bw, dH int32
	var dI, dJ, dK, jr, js, jt, n6, n7, dL, ju, jv, jw, n8, n9, oa, ob int32
	var jx, jy, jz, jA, oc, od, dM, jB, jC, jD, jE, oe, of, dN, jF, jG int32
	var jH, W, X, dO, jI, jJ, dP, dQ, b0, dR, dS, dT, dU, dV, dW, dX int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, jK, jL, bx, by, bz, bA, bB, bC int32
	var bD, ab, ac, ad, ae, af, ag, ah, jM, jN, jO, jP, jQ, jR, jS, jT int32
	var jU, dY, E, F, B, C, D, jV, dZ, d0, jW, jX, jY, aX, d1, aY int32
	var jZ, aZ, n, o, p, q, r, s, t, u, v, w, x, y, j0, b1 int32
	var b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch int32
	var ci, cj, ck, cl, cm, cn, co, j1, j2, cp, cq, cr, cs, aq, ct, ar int32
	var as, at, au, av, j3, j4, j5, j6, j7, j8, j9, ka, kb, kc, kd, ke int32
	var d2, d3, cu, d4, d5, og, d6, d7, d8, d9, ea, eb, kf, cv, cw, cx int32
	var cy, kg, kh, aw, H, a0, ki, kj, cz, kk, kl, cA, km, kn, cB, ko int32
	var kp, cC, kq, kr, ec, cD, oh, oi, oj, cE, ks, kt, cF, ku, kv, cG int32
	var kw, kx, cH, ky, kz, kA, bE, bF int32
	var kB, ok, ol int64
	var om float64
	_, _, _ = kN, kQ, oj
	kC = m.G0
	b = kC - 112
	m.G0 = b
	kB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = kB
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = kB
	cI = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = kD
	ok = *(*int64)(unsafe.Add(a, uint32(cI)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ok
	ol = *(*int64)(unsafe.Add(a, uint32(cI)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ol
	if l3 == 0 {
		goto R
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cJ < 0 {
		goto p
	}
	if cJ == 0 {
		goto R
	}
	switch l2 {
	case 0:
		goto S
	case 1:
		goto T
	case 2:
		goto U
	case 3:
		goto V
	case 4:
		goto bN
	default:
	}
bO:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	a2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a2 + 39311
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a2 + 24710
	kN = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto bP
	}
	eq = a2 + 5792
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eq
	if l2 < 3 {
		goto bR
	}
	er = 4
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = er
	kO = m.G10
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	kQ = m.Env.PyErr_Format(m, kP, a2+98279, b)
	a = m.M
g:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if cF == 0 {
		goto q
	}
	ku = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < ku {
		goto q
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = kv
	if kv != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
q:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cG == 0 {
		goto r
	}
	kw = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < kw {
		goto r
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = kx
	if kx != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
r:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cH == 0 {
		goto s
	}
	ky = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < ky {
		goto s
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = kz
	if kz != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
s:
	kA = m.G1
	Fn393(m, kA+39292, 2019, kA+1936)
	a = m.M
	bE = 0
	bF = b
h:
	m.G0 = bF + 112
	return bE
p:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cE == 0 {
		goto g
	}
	ks = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < ks {
		goto g
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = kt
	if kt != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
	goto g
t:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ec
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	cD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cD + 39311
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cD + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cD + 24710
	oh = m.G10
	oi = *(*int32)(unsafe.Add(a, uint32(oh)))
	oj = m.Env.PyErr_Format(m, oi, cD+98279, b+32)
	a = m.M
	goto p
e:
	I = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+100))
	es = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < es {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = es + 1
bT:
	et = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < et {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = et + 1
bU:
	g = *(*int32)(unsafe.Add(a, uint32(b)+96))
	eu = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eu {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = eu + 1
bV:
	ev = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[3])))
	cV = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[4])))
	kS = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	a3 = m.Env.X_PyDict_GetItem_KnownHash(m, kR, cV, kS)
	a = m.M
	if a3 == 0 {
		goto bW
	}
	ew = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ew {
		Q = a3
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = ew + 1
	Q = a3
W:
	kW = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	kX = m.G43
	if kW == kX {
		goto bX
	}
	a4 = Q
	eD = b + 68
	ax = 0
	eE = -2147483647
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	d = Fn404(m, a4, eD, eE)
	a = m.M
	if ax == 0 {
		goto u
	}
	eF = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eF {
		goto u
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = eG
	if eG != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
u:
	eH = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eH {
		goto X
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eI
	if eI != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
X:
	bH = 0
	if d == bH {
		jZ = bH
		goto Y
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eJ {
		goto Z
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eK
	if eK != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
Z:
	kY = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[5])))
	if d != kZ {
		goto bZ
	}
	eL = *(*int32)(unsafe.Add(a, uint32(d)))
	if eL <= 1073741823 {
		goto b0
	}
	cv = d
	cw = I
	cx = b
	cy = A
b1:
	kg = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < kg {
		aw = cv
		H = cx
		a0 = cy
		goto v
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = kh
	if kh != 0 {
		aw = cv
		H = cx
		a0 = cy
		goto v
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
	aw = cv
	H = cx
	a0 = cy
v:
	ki = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ki {
		goto aa
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = kj
	if kj != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aa:
	cz = *(*int32)(unsafe.Add(a, uint32(H)+96))
	if cz == 0 {
		goto w
	}
	kk = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < kk {
		goto w
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = kl
	if kl != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
w:
	cA = *(*int32)(unsafe.Add(a, uint32(H)+100))
	if cA == 0 {
		goto x
	}
	km = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < km {
		goto x
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = kn
	if kn != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
x:
	cB = *(*int32)(unsafe.Add(a, uint32(H)+104))
	if cB == 0 {
		goto y
	}
	ko = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < ko {
		goto y
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = kp
	if kp != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
y:
	cC = *(*int32)(unsafe.Add(a, uint32(H)+108))
	if cC == 0 {
		bE = aw
		bF = H
		goto h
	}
	kq = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < kq {
		bE = aw
		bF = H
		goto h
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = kr
	if kr != 0 {
		bE = aw
		bF = H
		goto h
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
	bE = aw
	bF = H
	goto h
R:
	switch l2 + -3 {
	case 0:
		cR = 0
		goto ab
	case 1:
		goto b2
	default:
		goto bO
	}
S:
	cO = 0
	kE = m.G1
	kF = Fn529(m, l3, l1+l2<<2, b+64, cO, b+96, l2, cJ, kE+39311, cO)
	a = m.M
	if kF < cO {
		goto p
	}
	eh = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if eh != 0 {
		a1 = eh
		goto b3
	}
	kG = m.G5
	ei = *(*int32)(unsafe.Add(a, uint32(kG)))
	if 1073741823 < ei {
		goto b4
	}
	kH = m.G5
	*(*int32)(unsafe.Add(a, uint32(kH))) = ei + 1
b4:
	ej = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ej
	a1 = ej
b3:
	if 2 < uint32(l2) {
		A = a1
		goto e
	}
	kI = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if kI != 0 {
		goto b5
	}
	ec = l2
	goto t
T:
	cN = *(*int32)(unsafe.Add(a, uint32(l1)))
	eg = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < eg {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = eg + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cN
	goto S
U:
	cM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < ef {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = ef + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cM
	goto T
V:
	cL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ee = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < ee {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = ee + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cL
	goto U
bN:
	cK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ed = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < ed {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = ed + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cK
	goto V
b5:
	cP = l2 + 1
	if cP == 3 {
		A = a1
		goto e
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(b+96+cP<<2)))
	if kJ == 0 {
		ec = cP
		goto t
	}
	cQ = l2 + 2
	if cQ == 3 {
		A = a1
		goto e
	}
	kK = *(*int32)(unsafe.Add(a, uint32(b+96+cQ<<2)))
	if kK == 0 {
		ec = cQ
		goto t
	}
	A = a1
	goto e
ab:
	cS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	el = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < el {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = el + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	em = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < em {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = em + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(l1)))
	en = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < en {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = en + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cU
	if cR != 0 {
		A = cR
		goto e
	}
	kL = m.G5
	eo = *(*int32)(unsafe.Add(a, uint32(kL)))
	if 1073741823 < eo {
		goto cd
	}
	kM = m.G5
	*(*int32)(unsafe.Add(a, uint32(kM))) = eo + 1
cd:
	ep = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ep
	A = ep
	goto e
b2:
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ek = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < ek {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = ek + 1
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bG
	cR = bG
	goto ab
bP:
	eq = a2 + 6863
	goto bQ
bR:
	er = 3
	goto bS
ac:
	if 1073741823 < eb {
		goto ad
	}
	kf = eb + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = kf
	if kf != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
ad:
	if d7 == 0 {
		aw = d6
		H = d9
		a0 = ea
		goto v
	}
	cv = d6
	cw = d7
	cx = d9
	cy = ea
	goto b1
z:
	og = *(*int32)(unsafe.Add(a, uint32(cu)))
	d6 = d2
	d7 = d3
	d8 = cu
	d9 = d4
	ea = d5
	eb = og
	goto ac
i:
	if as == 0 {
		goto A
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < j3 {
		goto A
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = j4
	if j4 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
A:
	if at == 0 {
		goto B
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < j5 {
		goto B
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = j6
	if j6 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
B:
	if av == 0 {
		goto C
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < j7 {
		goto C
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = j8
	if j8 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
C:
	if ar == 0 {
		goto D
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < j9 {
		goto D
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ka
	if ka != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
D:
	if au == 0 {
		goto E
	}
	kb = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < kb {
		goto E
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = kc
	if kc != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
E:
	if aq == 0 {
		goto F
	}
	kd = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < kd {
		goto F
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ke
	if ke != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
F:
	d2 = ct
	d3 = cp
	cu = cq
	d4 = cr
	d5 = cs
	goto z
ae:
	j1 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < j1 {
		cp = cd
		cq = ce
		cr = cf
		cs = cg
		aq = ch
		ct = ci
		ar = cj
		as = cl
		at = cm
		au = cn
		av = co
		goto i
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = j2
	if j2 != 0 {
		cp = cd
		cq = ce
		cr = cf
		cs = cg
		aq = ch
		ct = ci
		ar = cj
		as = cl
		at = cm
		au = cn
		av = co
		goto i
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
	cp = cd
	cq = ce
	cr = cf
	cs = cg
	aq = ch
	ct = ci
	ar = cj
	as = cl
	at = cm
	au = cn
	av = co
	goto i
G:
	if b8 == 0 {
		cp = b1
		cq = b2
		cr = b3
		cs = b4
		aq = b5
		ct = b6
		ar = b7
		as = b9
		at = ca
		au = cb
		av = cc
		goto i
	}
	cd = b1
	ce = b2
	cf = b3
	cg = b4
	ch = b5
	ci = b6
	cj = b7
	ck = b8
	cl = b9
	cm = ca
	cn = cb
	co = cc
	goto ae
a:
	j0 = m.G1
	Fn393(m, j0+39292, w, j0+1936)
	a = m.M
	b1 = n
	b2 = o
	b3 = p
	b4 = q
	b5 = r
	b6 = 0
	b7 = s
	b8 = t
	b9 = u
	ca = v
	cb = x
	cc = y
	goto G
Y:
	aZ = 0
	n = I
	o = ai
	p = b
	q = A
	r = jZ
	s = aZ
	t = aZ
	u = aZ
	v = aZ
	w = 2022
	x = aZ
	y = aZ
	goto a
af:
	jZ = 0
	goto Y
bW:
	ex = m.Env.PyErr_Occurred(m)
	a = m.M
	if ex == 0 {
		goto cf
	}
	kT = m.G11
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	kV = m.Env.PyErr_GivenExceptionMatches(m, ex, kU)
	a = m.M
	if kV == 0 {
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cf:
	ey = Fn415(m, cV)
	a = m.M
	if ey == 0 {
		goto af
	}
	Q = ey
	goto W
bX:
	cW = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	ez = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < ez {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = ez + 1
cg:
	eA = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < eA {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = eA + 1
ch:
	eB = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eB {
		goto ag
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eC
	if eC != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ag:
	a4 = cW
	eD = b + 64
	ax = cX
	eE = 2
	goto bY
bZ:
	eN = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[3])))
	cY = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[4])))
	k1 = *(*int32)(unsafe.Add(a, uint32(cY)+12))
	a5 = m.Env.X_PyDict_GetItem_KnownHash(m, k0, cY, k1)
	a = m.M
	if a5 == 0 {
		goto ci
	}
	eO = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eO {
		R = a5
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = eO + 1
	R = a5
ah:
	k5 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	k6 = m.G43
	if k5 == k6 {
		goto cj
	}
	eV = b + 68
	ay = 0
	a6 = R
	eW = -2147483647
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ay
	e = Fn404(m, a6, eV, eW)
	a = m.M
	if ay == 0 {
		goto H
	}
	eX = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eX {
		goto H
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eY
	if eY != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
H:
	eZ = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eZ {
		goto ai
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = e0
	if e0 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
ai:
	bI = 0
	if e == bI {
		d1 = bI
		goto I
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < e1 {
		goto aj
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = e2
	if e2 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aj:
	k7 = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[5])))
	if e != k8 {
		goto cl
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if e3 <= 1073741823 {
		goto cm
	}
	d2 = e
	d3 = e
	cu = d
	d4 = b
	d5 = A
	goto z
b0:
	eM = eL + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = eM
	d6 = d
	d7 = I
	d8 = d
	d9 = b
	ea = A
	eb = eM
	goto ac
I:
	aY = 0
	n = I
	o = d
	p = b
	q = A
	r = d1
	s = aY
	t = aY
	u = aY
	v = aY
	w = 2025
	x = aY
	y = aY
	goto a
ci:
	eP = m.Env.PyErr_Occurred(m)
	a = m.M
	if eP == 0 {
		goto cn
	}
	k2 = m.G11
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	k4 = m.Env.PyErr_GivenExceptionMatches(m, eP, k3)
	a = m.M
	if k4 == 0 {
		d1 = bH
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cn:
	eQ = Fn415(m, cY)
	a = m.M
	if eQ == 0 {
		d1 = bH
		goto I
	}
	R = eQ
	goto ah
cj:
	cZ = *(*int32)(unsafe.Add(a, uint32(R)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	eR = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < eR {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = eR + 1
co:
	eS = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < eS {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = eS + 1
cp:
	eT = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eT {
		goto ak
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eU
	if eU != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ak:
	eV = b + 64
	ay = c0
	a6 = cZ
	eW = 2
	goto ck
cl:
	k9 = m.G5
	if A != k9 {
		c = A
		goto al
	}
	e4 = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[3])))
	c1 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[6])))
	lb = *(*int32)(unsafe.Add(a, uint32(c1)+12))
	a7 = m.Env.X_PyDict_GetItem_KnownHash(m, la, c1, lb)
	a = m.M
	if a7 == 0 {
		goto cq
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < e5 {
		S = a7
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = e5 + 1
	S = a7
am:
	lh = *(*int32)(unsafe.Add(a, uint32(S)+4))
	li = m.G43
	if lh == li {
		goto cr
	}
	a8 = S
	az = 0
	fc = b + 68
	fd = -2147483648
cs:
	fe = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fe
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = az
	ff = Fn404(m, a8, fc, fd)
	a = m.M
	if az == fe {
		goto J
	}
	fg = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fg {
		goto J
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fh
	if fh != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
J:
	fi = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fi {
		goto an
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fj
	if fj != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
an:
	lj = m.G5
	if ff != 0 {
		goto ct
	}
	dZ = lj
	d0 = 0
ao:
	jW = dZ
	jX = d0
	jY = 2030
cu:
	aX = 0
	n = e
	o = d
	p = b
	q = jW
	r = jX
	s = aX
	t = aX
	u = aX
	v = aX
	w = jY
	x = aX
	y = aX
	goto a
cm:
	*(*int32)(unsafe.Add(a, uint32(e))) = e3 + 1
	d2 = e
	d3 = e
	cu = d
	d4 = b
	d5 = A
	goto z
al:
	fm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fm {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = fm + 1
cv:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c4
	ln = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	f = m.Env.PyObject_VectorcallMethod(m, lo, b+64, int32(-2147483647), c4)
	a = m.M
	fn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fn {
		goto ap
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fo
	if fo != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ap:
	if f != 0 {
		goto cw
	}
	jW = c
	jX = c4
	jY = 2034
	goto cu
cq:
	e6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e6 == 0 {
		goto cx
	}
	lc = m.G11
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	le = m.G5
	lf = m.Env.PyErr_GivenExceptionMatches(m, e6, ld)
	a = m.M
	if lf == 0 {
		dZ = le
		d0 = bI
		goto ao
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cx:
	lg = m.G5
	e7 = Fn415(m, c1)
	a = m.M
	if e7 == 0 {
		dZ = lg
		d0 = bI
		goto ao
	}
	S = e7
	goto am
cr:
	c2 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	e8 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < e8 {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = e8 + 1
cy:
	e9 = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < e9 {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = e9 + 1
cz:
	fa = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fa {
		goto aq
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fb
	if fb != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aq:
	a8 = c2
	az = c3
	fc = b + 64
	fd = 1
	goto cs
ct:
	lk = m.G5
	fk = *(*int32)(unsafe.Add(a, uint32(lk)))
	if 1073741823 < fk {
		goto ar
	}
	ll = m.G5
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(ll))) = fl
	if fl != 0 {
		goto ar
	}
	lm = m.G5
	m.Env.X_Py_Dealloc(m, lm)
	a = m.M
ar:
	c = ff
	goto al
cw:
	fp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fp {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fp + 1
cA:
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c5
	lp = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	h = m.Env.PyObject_VectorcallMethod(m, lq, b+64, int32(-2147483647), c5)
	a = m.M
	fq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fq {
		goto as
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fr
	if fr != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
as:
	if h == 0 {
		a9 = 0
		n = e
		o = d
		p = b
		q = c
		r = c5
		s = a9
		t = f
		u = a9
		v = a9
		w = 2035
		x = a9
		y = a9
		goto a
	}
	fs = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fs {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fs + 1
cB:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bJ
	lr = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	k = m.Env.PyObject_VectorcallMethod(m, ls, b+64, int32(-2147483647), bJ)
	a = m.M
	ft = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ft {
		goto at
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fu
	if fu != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
at:
	if k == 0 {
		bK = 0
		n = e
		o = d
		p = b
		q = c
		r = bJ
		s = bK
		t = f
		u = h
		v = bK
		w = 2036
		x = bK
		y = bK
		goto a
	}
	lt = m.G5
	lu = m.G30
	lv = m.G31
	fv = base.B2i32(f == lv) | (base.B2i32(f == lu) | base.B2i32(f == lt))
	if fv != 1 {
		goto cC
	}
	lw = m.G31
	fy = base.B2i32(f == lw)
cD:
	if fy != 0 {
		goto au
	}
	lx = m.G31
	if h == lx {
		goto av
	}
	ly = m.G30
	if h == ly {
		goto av
	}
	lz = m.G5
	if h != lz {
		goto cE
	}
av:
	lA = m.G31
	fB = base.B2i32(h == lA)
cF:
	if fB != 0 {
		goto au
	}
	lB = m.G31
	if k == lB {
		goto aw
	}
	lC = m.G30
	if k == lC {
		goto aw
	}
	lD = m.G5
	if k != lD {
		goto cG
	}
aw:
	lE = m.G31
	fE = base.B2i32(k == lE)
cH:
	if fE == 0 {
		goto cI
	}
au:
	lF = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[8])))
	if f == c6 {
		goto ax
	}
	fF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	lG = m.G36
	if fF != lG {
		goto cJ
	}
	lH = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if lH&-6 != 8 {
		iU = c6
		goto cK
	}
	lI = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dG = base.B2i32(lI == 2)
ay:
	if dG != 0 {
		goto ax
	}
	nP = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[8])))
	iU = nQ
cK:
	iV = 0
	iW = Fn551(m, h, iU, 2)
	a = m.M
	if iV <= iW {
		goto cL
	}
	E = 2041
	F = iV
c:
	B = 0
	C = E
	D = F
b:
	jV = 0
	n = e
	o = d
	p = b
	q = c
	r = B
	s = jV
	t = f
	u = h
	v = k
	w = C
	x = D
	y = jV
	goto a
K:
	E = 2037
	F = dY
	goto c
cC:
	fw = 0
	fx = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if fx < fw {
		dY = fw
		goto K
	}
	fy = fx
	goto cD
az:
	m.Env.X_Py_Dealloc(m, jU)
	a = m.M
	n = jO
	o = d
	p = b
	q = c
	r = jP
	s = jQ
	t = f
	u = h
	v = k
	w = jR
	x = jS
	y = jT
	goto a
f:
	jM = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < jM {
		n = ab
		o = d
		p = b
		q = c
		r = ac
		s = ad
		t = f
		u = h
		v = k
		w = ae
		x = af
		y = ag
		goto a
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = jN
	if jN != 0 {
		n = ab
		o = d
		p = b
		q = c
		r = ac
		s = ad
		t = f
		u = h
		v = k
		w = ae
		x = af
		y = ag
		goto a
	}
	jO = ab
	jP = ac
	jQ = ad
	jR = ae
	jS = af
	jT = ag
	jU = ah
	goto az
j:
	if bD == 0 {
		n = bx
		o = d
		p = b
		q = c
		r = by
		s = bz
		t = f
		u = h
		v = k
		w = bA
		x = bB
		y = bC
		goto a
	}
	ab = bx
	ac = by
	ad = bz
	ae = bA
	af = bB
	ag = bC
	ah = bD
	goto f
k:
	jK = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < jK {
		bx = aP
		by = aQ
		bz = aS
		bA = aT
		bB = aU
		bC = aV
		bD = aW
		goto j
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = jL
	if jL != 0 {
		bx = aP
		by = aQ
		bz = aS
		bA = aT
		bB = aU
		bC = aV
		bD = aW
		goto j
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	bx = aP
	by = aQ
	bz = aS
	bA = aT
	bB = aU
	bC = aV
	bD = aW
	goto j
L:
	aP = dR
	aQ = dS
	aR = dT
	aS = dU
	aT = dV
	aU = dW
	aV = dX
	aW = 0
	goto k
M:
	b0 = 0
	dR = e
	dS = b0
	dT = c
	dU = b0
	dV = dQ
	dW = b0
	dX = b0
	goto L
aA:
	dP = 0
	cd = e
	ce = d
	cf = b
	cg = c
	ch = jI
	ci = jJ
	cj = dP
	ck = f
	cl = h
	cm = k
	cn = dP
	co = dP
	goto ae
d:
	dO = 0
	b1 = e
	b2 = d
	b3 = b
	b4 = c
	b5 = W
	b6 = X
	b7 = dO
	b8 = f
	b9 = h
	ca = k
	cb = dO
	cc = dO
	goto G
aB:
	if js == 0 {
		goto cM
	}
	jt = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < jt {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = jt + 1
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	n6 = m.G1
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	dL = 0
	ju = m.Env.PyObject_VectorcallMethod(m, n7, b+64, int32(-2147483646), dL)
	a = m.M
	jv = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < jv {
		goto aC
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = jw
	if jw != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aC:
	if ju != 0 {
		W = dL
		X = ju
		goto d
	}
	B = dL
	C = 2048
	D = 0
	goto b
N:
	jr = 0
	n = dH
	o = d
	p = b
	q = c
	r = dI
	s = jr
	t = f
	u = h
	v = k
	w = dJ
	x = jr
	y = dK
	goto a
aD:
	jp = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < jp {
		dH = bW
		dI = bJ
		dJ = bX
		dK = bY
		goto N
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = jq
	bw = 0
	if jq == bw {
		jO = bW
		jP = bw
		jQ = bw
		jR = bX
		jS = bw
		jT = bY
		jU = bZ
		goto az
	}
	dH = bW
	dI = bw
	dJ = bX
	dK = bY
	goto N
cO:
	jd = 0
	nZ = m.G1
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[8])))
	je = Fn551(m, k, n0, 2)
	a = m.M
	if jd <= je {
		goto cP
	}
	B = jd
	C = 2044
	D = 0
	goto b
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	i6 = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = nX
	nY = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	i7 = m.Env.PyObject_VectorcallMethod(m, nY, b+64, int32(-2147483644), int32(0))
	a = m.M
	i8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i8 {
		goto aE
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i9
	if i9 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aE:
	ja = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ja {
		goto aF
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = jb
	if jb != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
aF:
	jc = 0
	if i7 != 0 {
		jI = jc
		jJ = i7
		goto aA
	}
	B = jc
	C = 2042
	D = 0
	goto b
l:
	bW = e
	bX = bU
	bY = bV
	bZ = c
	goto aD
cL:
	if iW == 0 {
		goto cO
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i5 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i5 + 1
cR:
	nV = m.G1
	nW = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[12])))
	bu = Fn387(m, nW)
	a = m.M
	if bu != 0 {
		goto cQ
	}
	bU = 2042
	bV = 0
	goto l
ax:
	iX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iX {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = iX + 1
cS:
	nR = m.G1
	nS = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[12])))
	bt = Fn387(m, nS)
	a = m.M
	if bt != 0 {
		goto cT
	}
	dQ = 2039
	goto M
cI:
	fI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fI {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = fI + 1
cU:
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c7
	lL = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	J = m.Env.PyObject_VectorcallMethod(m, lM, b+64, int32(-2147483647), c7)
	a = m.M
	fJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fJ {
		goto aG
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fK
	if fK != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aG:
	if J != 0 {
		goto cV
	}
	E = 2054
	F = c7
	goto c
cE:
	fz = 0
	fA = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if fA < fz {
		dY = fz
		goto K
	}
	fB = fA
	goto cF
cG:
	fC = 0
	fD = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if fD < fC {
		dY = fC
		goto K
	}
	fE = fD
	goto cH
cJ:
	lJ = m.G35
	if fF == lJ {
		om = *(*float64)(unsafe.Add(a, uint32(f)+8))
		dG = base.F64_eq(om, float64(2))
		goto ay
	}
	fG = 0
	lK = m.Env.PyObject_RichCompare(m, f, c6, int32(2))
	a = m.M
	fH = Fn428(m, lK)
	a = m.M
	if fG <= fH {
		dG = fH
		goto ay
	}
	E = 2038
	F = fG
	goto c
cV:
	lN = m.G31
	if J == lN {
		goto aH
	}
	lO = m.G30
	if J == lO {
		goto aH
	}
	lP = m.G5
	if J != lP {
		goto cW
	}
aH:
	lQ = m.G31
	fN = base.B2i32(J == lQ)
cX:
	fO = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fO {
		goto aI
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fP
	if fP != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aI:
	if fN == 0 {
		goto O
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fQ {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fQ + 1
cY:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c8
	lR = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	K = m.Env.PyObject_VectorcallMethod(m, lS, b+64, int32(-2147483647), c8)
	a = m.M
	fR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fR {
		goto aJ
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fS
	if fS != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aJ:
	if K != 0 {
		goto cZ
	}
	E = 2055
	F = c8
	goto c
m:
	if bn != 0 {
		aP = bl
		aQ = bm
		aR = bn
		aS = bo
		aT = bp
		aU = bq
		aV = br
		aW = bs
		goto k
	}
	bx = bl
	by = bm
	bz = bo
	bA = bp
	bB = bq
	bC = br
	bD = bs
	goto j
n:
	iS = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < iS {
		bl = aG
		bm = aH
		bn = aI
		bo = aJ
		bp = aK
		bq = aL
		br = aM
		bs = aO
		goto m
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = iT
	if iT != 0 {
		bl = aG
		bm = aH
		bn = aI
		bo = aJ
		bp = aK
		bq = aL
		br = aM
		bs = aO
		goto m
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	bl = aG
	bm = aH
	bn = aI
	bo = aJ
	bp = aK
	bq = aL
	br = aM
	bs = aO
	goto m
P:
	iR = 0
	aG = dz
	aH = dA
	aI = iR
	aJ = dB
	aK = dC
	aL = dD
	aM = dE
	aN = dF
	aO = iR
	goto n
o:
	dy = 0
	dz = e
	dA = dy
	dB = dy
	dC = bR
	dD = dy
	dE = bS
	dF = bT
	goto P
cW:
	fL = 0
	fM = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	if fL <= fM {
		fN = fM
		goto cX
	}
	bR = 2054
	bS = fL
	bT = J
	goto o
c0:
	ge = 0
	mb = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[14])))
	gf = Fn405(m, d, mc)
	a = m.M
	if ge <= gf {
		goto c1
	}
	E = 2060
	F = ge
	goto c
O:
	f6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f6 {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f6 + 1
c2:
	l7 = m.G1
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[12])))
	ba = Fn387(m, l8)
	a = m.M
	if ba != 0 {
		goto c3
	}
	bU = 2057
	bV = 0
	goto l
cZ:
	lT = m.G31
	if K == lT {
		goto aK
	}
	lU = m.G30
	if K == lU {
		goto aK
	}
	lV = m.G5
	if K != lV {
		goto c4
	}
aK:
	lW = m.G31
	fV = base.B2i32(K == lW)
c5:
	fW = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fW {
		goto aL
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fX
	if fX != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aL:
	if fV == 0 {
		goto O
	}
	fY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fY {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fY + 1
c6:
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c9
	lX = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	L = m.Env.PyObject_VectorcallMethod(m, lY, b+64, int32(-2147483647), c9)
	a = m.M
	fZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fZ {
		goto aM
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = f0
	if f0 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aM:
	if L != 0 {
		goto c7
	}
	E = 2056
	F = c9
	goto c
c4:
	fT = 0
	fU = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	if fT <= fU {
		fV = fU
		goto c5
	}
	bR = 2055
	bS = fT
	bT = K
	goto o
c7:
	lZ = m.G31
	if L == lZ {
		goto aN
	}
	l4 = m.G30
	if L == l4 {
		goto aN
	}
	l5 = m.G5
	if L != l5 {
		goto c8
	}
aN:
	l6 = m.G31
	f3 = base.B2i32(L == l6)
c9:
	f4 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < f4 {
		goto aO
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = f5
	if f5 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aO:
	if f3 != 0 {
		goto c0
	}
	goto O
c8:
	f1 = 0
	f2 = m.Env.PyObject_IsTrue(m, L)
	a = m.M
	if f1 <= f2 {
		f3 = f2
		goto c9
	}
	bR = 2056
	bS = f1
	bT = L
	goto o
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	f7 = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l9
	ma = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	f8 = m.Env.PyObject_VectorcallMethod(m, ma, b+64, int32(-2147483645), int32(0))
	a = m.M
	f9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f9 {
		goto aP
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ga
	if ga != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aP:
	gb = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gb {
		goto aQ
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = gc
	if gc != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aQ:
	gd = 0
	if f8 != 0 {
		W = gd
		X = f8
		goto d
	}
	B = gd
	C = 2057
	D = 0
	goto b
c1:
	if gf == 0 {
		goto da
	}
	gg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gg {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gg + 1
db:
	md = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[12])))
	bb = Fn387(m, me)
	a = m.M
	if bb != 0 {
		goto dc
	}
	dQ = 2061
	goto M
da:
	mh = m.G31
	if e == mh {
		goto aR
	}
	mi = m.G30
	if e == mi {
		goto aR
	}
	mj = m.G5
	if e != mj {
		goto dd
	}
aR:
	mk = m.G31
	gr = base.B2i32(e == mk)
de:
	if gr != 0 {
		goto df
	}
	gs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gs {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gs + 1
dg:
	ml = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[12])))
	bc = Fn387(m, mm)
	a = m.M
	if bc != 0 {
		goto dh
	}
	bU = 2065
	bV = 0
	goto l
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bb
	gh = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = mf
	mg = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	gi = m.Env.PyObject_VectorcallMethod(m, mg, b+64, int32(-2147483645), int32(0))
	a = m.M
	gj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gj {
		goto aS
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gk
	if gk != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aS:
	gl = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gl {
		goto aT
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = gm
	if gm != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aT:
	gn = 0
	if gi != 0 {
		W = gn
		X = gi
		goto d
	}
	B = gn
	C = 2061
	D = 0
	goto b
dd:
	gp = 0
	gq = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if gp <= gq {
		gr = gq
		goto de
	}
	E = 2064
	F = gp
	goto c
df:
	gA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gA {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = gA + 1
di:
	da = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = da
	mp = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	aj = m.Env.PyObject_VectorcallMethod(m, mq, b+64, int32(-2147483647), da)
	a = m.M
	gB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gB {
		goto aU
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gC
	if gC != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aU:
	if aj != 0 {
		goto dj
	}
	E = 2070
	F = da
	goto c
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bc
	gt = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = mn
	mo = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	gu = m.Env.PyObject_VectorcallMethod(m, mo, b+64, int32(-2147483645), int32(0))
	a = m.M
	gv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gv {
		goto aV
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gw
	if gw != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aV:
	gx = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gx {
		goto aW
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gy
	if gy != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aW:
	gz = 0
	if gu != 0 {
		W = gz
		X = gu
		goto d
	}
	B = gz
	C = 2065
	D = 0
	goto b
dj:
	mr = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[19])))
	ms = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gE = *(*int32)(unsafe.Add(a, uint32(ms)+72))
	if gE == 0 {
		goto dk
	}
	mt = m.T0[gE].(func(*base.Module, int32, int32) int32)(m, c, gD)
	a = m.M
	ak = mt
dl:
	gF = 2070
	db = 0
	if ak == db {
		bR = gF
		bS = db
		bT = aj
		goto o
	}
	gG = Fn579(m, aj, ak)
	a = m.M
	if 0 <= gG {
		goto dm
	}
	bL = 0
	aG = e
	aH = bL
	aI = ak
	aJ = bL
	aK = gF
	aL = bL
	aM = db
	aN = aj
	aO = bL
	goto n
dk:
	mu = m.Env.PyObject_GetAttr(m, c, gD)
	a = m.M
	ak = mu
	goto dl
dm:
	gH = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gH {
		goto aX
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gI
	if gI != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aX:
	gJ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gJ {
		goto aY
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gK
	if gK != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aY:
	if gG == 0 {
		goto dn
	}
	gL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gL {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gL + 1
do:
	mv = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[12])))
	bd = Fn387(m, mw)
	a = m.M
	if bd != 0 {
		goto dp
	}
	bM = 0
	dz = e
	dA = bM
	dB = bM
	dC = 2071
	dD = bM
	dE = bM
	dF = c
	goto P
dn:
	mz = m.G31
	if d == mz {
		goto aZ
	}
	mA = m.G30
	if d == mA {
		goto aZ
	}
	mB = m.G5
	if d != mB {
		goto dq
	}
aZ:
	mC = m.G31
	gV = base.B2i32(d == mC)
dr:
	if gV != 0 {
		goto a0
	}
	mD = m.G31
	if g == mD {
		goto a1
	}
	mE = m.G30
	if g == mE {
		goto a1
	}
	mF = m.G5
	if g != mF {
		goto ds
	}
a1:
	mG = m.G31
	gY = base.B2i32(g == mG)
dt:
	if gY != 0 {
		goto a0
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gZ {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gZ + 1
du:
	mH = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[12])))
	be = Fn387(m, mI)
	a = m.M
	if be != 0 {
		goto dv
	}
	bU = 2079
	bV = 0
	goto l
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bd
	gM = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = mx
	my = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	gN = m.Env.PyObject_VectorcallMethod(m, my, b+64, int32(-2147483645), int32(0))
	a = m.M
	gO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gO {
		goto a2
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gP
	if gP != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a2:
	gQ = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gQ {
		goto a3
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = gR
	if gR != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
a3:
	gS = 0
	if gN != 0 {
		W = gS
		X = gN
		goto d
	}
	B = gS
	C = 2071
	D = 0
	goto b
a4:
	E = 2078
	F = iQ
	goto c
dq:
	gT = 0
	gU = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if gU < gT {
		iQ = gT
		goto a4
	}
	gV = gU
	goto dr
a0:
	g7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < g7 {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g7 + 1
dw:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aA
	mL = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	N = m.Env.PyObject_VectorcallMethod(m, mM, b+64, int32(-2147483647), aA)
	a = m.M
	g8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < g8 {
		goto a5
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = g9
	if g9 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a5:
	if N != 0 {
		goto dx
	}
	E = 2085
	F = aA
	goto c
ds:
	gW = 0
	gX = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if gX < gW {
		iQ = gW
		goto a4
	}
	gY = gX
	goto dt
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = be
	g0 = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = mJ
	mK = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	g1 = m.Env.PyObject_VectorcallMethod(m, mK, b+64, int32(-2147483645), int32(0))
	a = m.M
	g2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g2 {
		goto a6
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g3
	if g3 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a6:
	g4 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < g4 {
		goto a7
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = g5
	if g5 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
a7:
	g6 = 0
	if g1 != 0 {
		W = g6
		X = g1
		goto d
	}
	B = g6
	C = 2079
	D = 0
	goto b
dx:
	mN = m.G31
	if N == mN {
		goto a8
	}
	mO = m.G30
	if N == mO {
		goto a8
	}
	mP = m.G5
	if N != mP {
		goto dy
	}
a8:
	mQ = m.G31
	hc = base.B2i32(N == mQ)
dz:
	hd = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hd {
		goto a9
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = he
	if he != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
a9:
	if hc == 0 {
		goto dA
	}
	mR = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[14])))
	hf = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < hf {
		j = dc
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = hf + 1
	mS = m.G1
	mT = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[14])))
	j = mT
ba:
	mY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	mZ = m.G36
	if mY != mZ {
		goto dB
	}
	hi = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hi {
		O = e
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = hi + 1
	O = e
bb:
	m2 = int32(*(*uint8)(unsafe.Add(a, uint32(O)+8)))
	if m2&2 != 0 {
		goto dC
	}
	hk = *(*int32)(unsafe.Add(a, uint32(O)))
	if hk <= 1073741823 {
		goto dD
	}
	i = O
Q:
	hn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hn {
		goto bc
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ho
	if ho != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bc:
	m6 = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[23])))
	T = Fn387(m, m7)
	a = m.M
	if T != 0 {
		goto dE
	}
	hp = 0
	n = i
	o = d
	p = b
	q = c
	r = hp
	s = hp
	t = f
	u = h
	v = k
	w = 2093
	x = aA
	y = j
	goto a
dy:
	ha = 0
	hb = m.Env.PyObject_IsTrue(m, N)
	a = m.M
	if ha <= hb {
		hc = hb
		goto dz
	}
	bN = 0
	bl = e
	bm = bN
	bn = N
	bo = bN
	bp = 2085
	bq = bN
	br = bN
	bs = ha
	goto m
dA:
	mU = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[24])))
	mV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hh = *(*int32)(unsafe.Add(a, uint32(mV)+72))
	if hh == 0 {
		goto dF
	}
	mW = m.T0[hh].(func(*base.Module, int32, int32) int32)(m, g, hg)
	a = m.M
	dd = mW
dG:
	if dd != 0 {
		j = dd
		goto ba
	}
	E = 2088
	F = aA
	goto c
dF:
	mX = m.Env.PyObject_GetAttr(m, g, hg)
	a = m.M
	dd = mX
	goto dG
bd:
	if 1073741823 < dh {
		i = bP
		goto Q
	}
	hm = dh + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = hm
	if hm != 0 {
		i = bP
		goto Q
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
	i = bP
	goto Q
be:
	if de != 0 {
		goto dH
	}
	df = 0
	dR = e
	dS = df
	dT = bO
	dU = df
	dV = 2092
	dW = df
	dX = j
	goto L
dI:
	m4 = m.Env.PyNumber_Absolute(m, bf)
	a = m.M
	de = m4
	bO = bf
	goto be
dB:
	bf = m.Env.PyNumber_Long(m, e)
	a = m.M
	if bf == 0 {
		hj = 0
		n = e
		o = d
		p = b
		q = c
		r = hj
		s = hj
		t = f
		u = h
		v = k
		w = 2092
		x = aA
		y = j
		goto a
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	m1 = m.G36
	if m0 != m1 {
		goto dI
	}
	O = bf
	goto bb
dC:
	m3 = Fn601(m, O)
	a = m.M
	de = m3
	bO = O
	goto be
dD:
	hl = hk + 1
	*(*int32)(unsafe.Add(a, uint32(O))) = hl
	bP = O
	dg = O
	dh = hl
	goto bd
dH:
	m5 = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = de
	dg = bO
	dh = m5
	goto bd
dE:
	hq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hq {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = hq + 1
dJ:
	hr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hr
	m8 = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	bg = m.Env.PyObject_VectorcallMethod(m, m9, b+64, int32(-2147483647), hr)
	a = m.M
	hs = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hs {
		goto bf
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ht
	if ht != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bf:
	if bg == 0 {
		bW = i
		bX = 2093
		bY = j
		bZ = T
		goto aD
	}
	na = *(*int32)(unsafe.Add(a, uint32(T)+4))
	nb = m.G43
	if na == nb {
		goto dK
	}
	dk = 0
	hy = b + 68
	hz = -2147483647
	bh = T
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dk
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bg
	z = Fn404(m, bh, hy, hz)
	a = m.M
	Fn373(m, dk)
	a = m.M
	hA = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < hA {
		goto bg
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = hB
	if hB != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
bg:
	hC = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < hC {
		goto bh
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = hD
	if hD != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
bh:
	hE = 0
	if z != 0 {
		goto dM
	}
	dH = i
	dI = hE
	dJ = 2093
	dK = j
	goto N
dK:
	di = *(*int32)(unsafe.Add(a, uint32(T)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(T)+12))
	hu = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < hu {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = hu + 1
dN:
	hv = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < hv {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(di))) = hv + 1
dO:
	hw = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < hw {
		goto bi
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = hx
	if hx != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bi:
	dk = dj
	hy = b + 64
	hz = 2
	bh = di
	goto dL
dM:
	nc = m.G1
	nd = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[23])))
	U = Fn387(m, nd)
	a = m.M
	if U == 0 {
		iP = hE
		goto bj
	}
	hF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hF {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = hF + 1
dP:
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dl
	ne = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bi = m.Env.PyObject_VectorcallMethod(m, nf, b+64, int32(-2147483647), dl)
	a = m.M
	hG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hG {
		goto bk
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hH
	if hH != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bk:
	if bi != 0 {
		goto dQ
	}
	ab = i
	ac = dl
	ad = z
	ae = 2094
	af = 0
	ag = j
	ah = U
	goto f
bj:
	n = i
	o = d
	p = b
	q = c
	r = iP
	s = z
	t = f
	u = h
	v = k
	w = 2094
	x = 0
	y = j
	goto a
dQ:
	ng = *(*int32)(unsafe.Add(a, uint32(U)+4))
	nh = m.G43
	if ng == nh {
		goto dR
	}
	do = 0
	hM = b + 68
	hN = -2147483647
	bj = U
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = do
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bi
	l = Fn404(m, bj, hM, hN)
	a = m.M
	Fn373(m, do)
	a = m.M
	hO = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < hO {
		goto bl
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = hP
	if hP != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
bl:
	hQ = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < hQ {
		goto bm
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = hR
	if hR != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bm:
	dp = 0
	if l == dp {
		iP = dp
		goto bj
	}
	ni = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[26])))
	nj = *(*int32)(unsafe.Add(a, uint32(z)+4))
	hT = *(*int32)(unsafe.Add(a, uint32(nj)+72))
	if hT == 0 {
		goto dT
	}
	nk = m.T0[hT].(func(*base.Module, int32, int32) int32)(m, z, hS)
	a = m.M
	al = nk
dU:
	if al != 0 {
		goto dV
	}
	n = i
	o = d
	p = b
	q = c
	r = dp
	s = z
	t = f
	u = h
	v = k
	w = 2097
	x = l
	y = j
	goto a
dR:
	dm = *(*int32)(unsafe.Add(a, uint32(U)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(U)+12))
	hI = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < hI {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(dn))) = hI + 1
dW:
	hJ = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < hJ {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = hJ + 1
dX:
	hK = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hK {
		goto bn
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hL
	if hL != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bn:
	do = dn
	hM = b + 64
	hN = 2
	bj = dm
	goto dS
dT:
	nl = m.Env.PyObject_GetAttr(m, z, hS)
	a = m.M
	al = nl
	goto dU
dV:
	Y = m.Env.PyNumber_Remainder(m, al, i)
	a = m.M
	if Y == 0 {
		iO = al
		goto bo
	}
	hU = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < hU {
		goto bp
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = hV
	if hV != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
bp:
	nm = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[27])))
	nn = *(*int32)(unsafe.Add(a, uint32(z)+4))
	hX = *(*int32)(unsafe.Add(a, uint32(nn)+72))
	if hX == 0 {
		goto dY
	}
	no = m.T0[hX].(func(*base.Module, int32, int32) int32)(m, z, hW)
	a = m.M
	am = no
dZ:
	if am != 0 {
		goto d0
	}
	ab = i
	ac = 0
	ad = z
	ae = 2097
	af = l
	ag = j
	ah = Y
	goto f
bo:
	dz = i
	dA = 0
	dB = z
	dC = 2097
	dD = l
	dE = j
	dF = iO
	goto P
dY:
	np = m.Env.PyObject_GetAttr(m, z, hW)
	a = m.M
	am = np
	goto dZ
d0:
	nq = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[28])))
	aB = m.Env.PyNumber_Power(m, nr, am, i)
	a = m.M
	if aB == 0 {
		hY = 0
		aG = i
		aH = hY
		aI = hY
		aJ = z
		aK = 2097
		aL = l
		aM = j
		aN = am
		aO = Y
		goto n
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hZ {
		goto bq
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = h0
	if h0 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bq:
	h1 = 0
	aC = Fn577(m, Y, aB, h1)
	a = m.M
	if aC == 0 {
		aP = i
		aQ = h1
		aR = aB
		aS = z
		aT = 2097
		aU = l
		aV = j
		aW = Y
		goto k
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < h2 {
		goto br
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = h3
	if h3 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
br:
	h4 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < h4 {
		goto bs
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = h5
	if h5 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bs:
	an = m.Env.PyNumber_Remainder(m, aC, i)
	a = m.M
	if an == 0 {
		iO = aC
		goto bo
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < h6 {
		goto bt
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = h7
	if h7 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bt:
	h8 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < h8 {
		goto bu
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = h9
	if h9 != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bu:
	ns = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[27])))
	nt = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ib = *(*int32)(unsafe.Add(a, uint32(nt)+72))
	if ib == 0 {
		goto d1
	}
	nu = m.T0[ib].(func(*base.Module, int32, int32) int32)(m, l, ia)
	a = m.M
	aD = nu
d2:
	ic = 2098
	id = 0
	if aD != 0 {
		goto d3
	}
	n = i
	o = d
	p = b
	q = c
	r = id
	s = an
	t = f
	u = h
	v = k
	w = ic
	x = l
	y = j
	goto a
d1:
	nv = m.Env.PyObject_GetAttr(m, l, ia)
	a = m.M
	aD = nv
	goto d2
d3:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aD
	nw = m.G53
	ao = Fn404(m, nw, b+68, -2147483647)
	a = m.M
	ie = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ie {
		goto bv
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ig
	if ig != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bv:
	if ao == 0 {
		n = i
		o = d
		p = b
		q = c
		r = id
		s = an
		t = f
		u = h
		v = k
		w = ic
		x = l
		y = j
		goto a
	}
	ih = 2098
	ii = 0
	P = m.Env.PyObject_GetIter(m, ao)
	a = m.M
	if P == 0 {
		dR = i
		dS = ii
		dT = ao
		dU = an
		dV = ih
		dW = l
		dX = j
		goto L
	}
	nx = *(*int32)(unsafe.Add(a, uint32(P)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(nx)+112))
	if dq == 0 {
		aP = i
		aQ = ii
		aR = ao
		aS = an
		aT = ih
		aU = l
		aV = j
		aW = P
		goto k
	}
	ij = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ij {
		goto bw
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ik
	if ik != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bw:
	il = m.T0[dq].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	if il != 0 {
		goto d4
	}
	Z = an
	aa = 0
d5:
	iq = m.Env.PyErr_Occurred(m)
	a = m.M
	if iq == 0 {
		goto bx
	}
	nA = m.G22
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	nC = Fn445(m, iq, nB)
	a = m.M
	if nC != 0 {
		goto d6
	}
	ab = i
	ac = aa
	ad = Z
	ae = 2098
	af = l
	ag = j
	ah = P
	goto f
d4:
	dr = an
	ds = 0
	dt = il
	aE = dr
	im = ds
	bQ = dt
d7:
	Fn373(m, im)
	a = m.M
	ny = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[28])))
	du = m.Env.PyNumber_Power(m, aE, nz, i)
	a = m.M
	if du != 0 {
		goto d8
	}
	ab = i
	ac = bQ
	ad = aE
	ae = 2099
	af = l
	ag = j
	ah = P
	goto f
d9:
	Z = du
	aa = bQ
	goto d5
d8:
	in = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < in {
		goto by
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = io
	if io != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
by:
	ip = m.T0[dq].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	if ip != 0 {
		dr = du
		ds = bQ
		dt = ip
		aE = dr
		im = ds
		bQ = dt
		goto d7
	}
	goto d9
bx:
	ir = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ir {
		goto bz
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = is
	if is != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bz:
	nD = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[26])))
	nE = *(*int32)(unsafe.Add(a, uint32(l)+4))
	iu = *(*int32)(unsafe.Add(a, uint32(nE)+72))
	if iu == 0 {
		goto ea
	}
	nF = m.T0[iu].(func(*base.Module, int32, int32) int32)(m, l, it)
	a = m.M
	ap = nF
eb:
	if ap != 0 {
		goto ec
	}
	n = i
	o = d
	p = b
	q = c
	r = aa
	s = Z
	t = f
	u = h
	v = k
	w = 2100
	x = l
	y = j
	goto a
d6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bx
ea:
	nG = m.Env.PyObject_GetAttr(m, l, it)
	a = m.M
	ap = nG
	goto eb
ec:
	G = m.Env.PyNumber_Power(m, Z, ap, i)
	a = m.M
	if G == 0 {
		ab = i
		ac = aa
		ad = Z
		ae = 2100
		af = l
		ag = j
		ah = ap
		goto f
	}
	iv = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < iv {
		goto bA
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = iw
	if iw != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bA:
	ix = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ix {
		goto bB
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = iy
	if iy != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bB:
	iz = 2102
	nH = m.G1
	nI = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[29])))
	V = Fn387(m, nI)
	a = m.M
	if V == 0 {
		n = i
		o = d
		p = b
		q = c
		r = aa
		s = G
		t = f
		u = h
		v = k
		w = iz
		x = l
		y = j
		goto a
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	nK = m.G17
	if nJ != nK {
		goto ed
	}
	iA = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < iA {
		aF = G
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = iA + 1
	aF = G
bC:
	nL = *(*int32)(unsafe.Add(a, uint32(V)+4))
	nM = m.G43
	if nL == nM {
		goto ee
	}
	iH = b + 64 | 4
	bk = V
	dx = 0
	iI = -2147483645
ef:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dx
	nN = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = nO
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aF
	iJ = Fn404(m, bk, iH, iI)
	a = m.M
	Fn373(m, dx)
	a = m.M
	iK = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < iK {
		goto bD
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = iL
	if iL != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bD:
	iM = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < iM {
		goto bE
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = iN
	if iN != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bE:
	if iJ == 0 {
		n = i
		o = d
		p = b
		q = c
		r = aa
		s = G
		t = f
		u = h
		v = k
		w = iz
		x = l
		y = j
		goto a
	}
	b1 = i
	b2 = d
	b3 = b
	b4 = c
	b5 = aa
	b6 = iJ
	b7 = G
	b8 = f
	b9 = h
	ca = k
	cb = l
	cc = j
	goto G
ed:
	iB = m.Env.PyObject_Str(m, G)
	a = m.M
	if iB != 0 {
		aF = iB
		goto bC
	}
	iC = 0
	aG = i
	aH = aa
	aI = iC
	aJ = G
	aK = 2102
	aL = l
	aM = j
	aN = V
	aO = iC
	goto n
ee:
	dv = *(*int32)(unsafe.Add(a, uint32(V)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(V)+12))
	iD = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < iD {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = iD + 1
eg:
	iE = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < iE {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = iE + 1
eh:
	iF = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < iF {
		goto bF
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = iG
	if iG != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bF:
	iH = b + 64
	bk = dv
	dx = dw
	iI = 4
	goto ef
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	iY = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = nT
	nU = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	iZ = m.Env.PyObject_VectorcallMethod(m, nU, b+64, int32(-2147483644), int32(0))
	a = m.M
	i0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i0 {
		goto bG
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i1
	if i1 != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bG:
	i2 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < i2 {
		goto bH
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = i3
	if i3 != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
bH:
	i4 = 0
	if iZ != 0 {
		W = i4
		X = iZ
		goto d
	}
	B = i4
	C = 2039
	D = 0
	goto b
cP:
	if je == 0 {
		goto ei
	}
	jf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jf {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = jf + 1
ej:
	n1 = m.G1
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[12])))
	bv = Fn387(m, n2)
	a = m.M
	if bv != 0 {
		goto ek
	}
	dQ = 2045
	goto M
ei:
	if fv == 0 {
		goto el
	}
	n5 = m.G31
	js = base.B2i32(f == n5)
	goto aB
ek:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	jg = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n3
	n4 = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	jh = m.Env.PyObject_VectorcallMethod(m, n4, b+64, int32(-2147483644), int32(0))
	a = m.M
	ji = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ji {
		goto bI
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = jj
	if jj != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bI:
	jk = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < jk {
		goto bJ
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = jl
	if jl != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
bJ:
	jm = 0
	if jh != 0 {
		jI = jm
		jJ = jh
		goto aA
	}
	B = jm
	C = 2045
	D = 0
	goto b
el:
	jn = 0
	jo = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if jn <= jo {
		js = jo
		goto aB
	}
	B = jn
	C = 2047
	D = 0
	goto b
cM:
	n8 = m.G31
	if h == n8 {
		goto bK
	}
	n9 = m.G30
	if h == n9 {
		goto bK
	}
	oa = m.G5
	if h != oa {
		goto em
	}
bK:
	ob = m.G31
	jz = base.B2i32(h == ob)
en:
	if jz == 0 {
		goto eo
	}
	jA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jA {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = jA + 1
ep:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	oc = m.G1
	od = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	dM = 0
	jB = m.Env.PyObject_VectorcallMethod(m, od, b+64, int32(-2147483646), dM)
	a = m.M
	jC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jC {
		goto bL
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = jD
	if jD != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bL:
	if jB != 0 {
		W = dM
		X = jB
		goto d
	}
	B = dM
	C = 2050
	D = 0
	goto b
em:
	jx = 0
	jy = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if jx <= jy {
		jz = jy
		goto en
	}
	B = jx
	C = 2049
	D = 0
	goto b
eo:
	jE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < jE {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = jE + 1
eq:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	oe = m.G1
	of = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	dN = 0
	jF = m.Env.PyObject_VectorcallMethod(m, of, b+64, int32(-2147483646), dN)
	a = m.M
	jG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < jG {
		goto bM
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = jH
	if jH != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bM:
	if jF != 0 {
		W = dN
		X = jF
		goto d
	}
	B = dN
	C = 2051
	D = 0
	goto b
}
func Fn1072(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aX, b, K, aY, B, C, L, D, N, aZ, a0, O, a1, P, a2, Q int32
	var E, a3, t, a4, a5, a6, u, R, S, v, T, F, G, U, a7, V int32
	var a8, W, l, c, X, f, j, a9, Y, Z, aa, ba, bb, bc, w, ab int32
	var ac, ad, bd, ae, be, af, bf, bg, ag, ah, ai, n, bh, bi, bj, bk int32
	var d, bl, bm, aj, ak, x, al, bn, H, bo, o, am, an, bp, bq, br int32
	var ao, e, bs, bt, I, J, ap, aq, ar, as, p, k, at, au, av, aw int32
	var ax, ay, az, bu, bv, bw, aA, bx, aB, by, bz, aC, aD, bA, aE, bB int32
	var bC, y, aF, aG, aH, aI, aJ, aK, aL, aM, aN, q, aO, aP, g, h int32
	var aQ, aR, r, aS, i, z, aT, aU, A, aV, aW, s int32
	var bD int64
	_, _, _ = a6, a9, bc
	aX = m.G0
	b = aX - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	K = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aY
	bD = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bD
	if l3 == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto h
	}
	if B == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 81865
	a9 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto x
	}
	Y = j + 5792
y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	if l2 < 1 {
		goto z
	}
	Z = 2
A:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Z
	if l2 < 1 {
		goto B
	}
	aa = j + 24710
C:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa
	ba = m.G10
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, j+98279, b)
	a = m.M
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ab {
		goto i
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ac
	if ac != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	ad = m.G1
	Fn941(m, ad+79318, 12, ad+825)
	a = m.M
	s = 0
c:
	m.G0 = b + 80
	return s
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aT {
		goto j
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aU
	if aU != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		s = i
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aV {
		s = i
		goto c
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aW
	if aW != 0 {
		s = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	s = i
	goto c
a:
	aS = m.G1
	Fn941(m, aS+79318, r, aS+825)
	a = m.M
	i = X
	goto d
D:
	bd = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[32])))
	be = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(be)+76))
	if af == 0 {
		goto E
	}
	bf = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, c, ae, f)
	a = m.M
	ag = bf
F:
	if 0 <= ag {
		goto G
	}
	g = f
	h = 13
e:
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aQ {
		r = h
		goto a
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aR
	if aR != 0 {
		r = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	r = h
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	X = 0
	f = m.Env.PySet_New(m, X)
	a = m.M
	if f != 0 {
		goto D
	}
	r = 13
	goto a
l:
	switch l2 + -1 {
	case 0:
		F = 0
		goto o
	case 1:
		goto H
	default:
		goto w
	}
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < R {
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = S
	if S != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto b
m:
	aZ = m.G1
	a0 = Fn1073(m, l3, l1+l2<<2, b+56, b+72, l2, B, aZ+81865)
	a = m.M
	if a0 < 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if O != 0 {
		E = O
		goto I
	}
	a1 = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < P {
		goto J
	}
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a2))) = P + 1
J:
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Q
	E = Q
I:
	if l2 != 0 {
		l = E
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a3 != 0 {
		l = E
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 98896
	a4 = m.G10
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, t+98279, b+32)
	a = m.M
	goto h
n:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < N {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = N + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	goto m
v:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < L {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = L + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto n
o:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < U {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = U + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	if F != 0 {
		l = F
		goto f
	}
	a7 = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < V {
		goto N
	}
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a8))) = V + 1
N:
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W
	l = W
	goto f
H:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < T {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = T + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	F = v
	goto o
x:
	Y = j + 6863
	goto y
z:
	Z = 1
	goto A
B:
	aa = j + 98896
	goto C
E:
	bg = m.Env.PyObject_SetAttr(m, c, ae, f)
	a = m.M
	ag = bg
	goto F
G:
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto p
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	if ai != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	n = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[33])))
	bi = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[34])))
	bj = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[35])))
	bk = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[36])))
	d = Fn937(m, n+626840, bh, bi, bj, bk)
	a = m.M
	if d == 0 {
		r = 15
		goto a
	}
	bl = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[37])))
	aj = 0
	ak = m.Env.PyObject_CallObject(m, bm, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = ak
	x = 15
	if ak == aj {
		g = d
		h = x
		goto e
	}
	al = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[35])))
	H = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[38])))
	bo = *(*int32)(unsafe.Add(a, uint32(H)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bn, H, bo)
	a = m.M
	if o == 0 {
		goto P
	}
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < am {
		e = o
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = am + 1
	e = o
q:
	bs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bt = m.G43
	if bs == bt {
		goto Q
	}
	p = e
	k = 0
	at = b + 60
	au = -2147483647
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	av = Fn966(m, p, at, au)
	a = m.M
	if k == 0 {
		goto k
	}
	aw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aw {
		goto k
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ax
	if ax != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	ay = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ay {
		goto r
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = az
	if az != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
r:
	if av == 0 {
		g = d
		h = x
		goto e
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = av
	bv = m.G2
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = bv + 424
	bw = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[39])))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bx)+76))
	if aB == 0 {
		goto S
	}
	by = m.T0[aB].(func(*base.Module, int32, int32, int32) int32)(m, c, aA, d)
	a = m.M
	aC = by
T:
	aD = 0
	if aD <= aC {
		goto U
	}
	aM = 20
V:
	aN = m.G1
	Fn941(m, aN+79318, aM, aN+825)
	a = m.M
	q = aD
s:
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		i = q
		goto d
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		i = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = q
	goto d
P:
	an = m.Env.PyErr_Occurred(m)
	a = m.M
	if an == 0 {
		goto W
	}
	bp = m.G11
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_GivenExceptionMatches(m, an, bq)
	a = m.M
	if br == 0 {
		g = d
		h = x
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	ao = Fn948(m, H)
	a = m.M
	if ao == 0 {
		g = d
		h = x
		goto e
	}
	e = ao
	goto q
Q:
	I = *(*int32)(unsafe.Add(a, uint32(e)+8))
	J = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ap {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ap + 1
X:
	aq = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aq {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aq + 1
Y:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto t
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	p = I
	k = J
	at = b + 56
	au = 2
	goto R
S:
	bz = m.Env.PyObject_SetAttr(m, c, aA, d)
	a = m.M
	aC = bz
	goto T
U:
	bA = m.G5
	if l == bA {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aE + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	bB = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	y = m.Env.PyObject_VectorcallMethod(m, bC, b+56, int32(-2147483646), int32(0))
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto u
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if y != 0 {
		goto aa
	}
	aM = 22
	goto V
g:
	aJ = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < aK {
		q = aJ
		goto s
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = aK + 1
	q = aL
	goto s
aa:
	aH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aH {
		goto g
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aI
	if aI != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto g
}
func Fn4911(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, kk, b, cV, cW, kl, cd, km, aG, cX, cY, kn, ko, kp, cZ, c int32
	var kq, c0, kr, c1, ks, kt, Z, ku, kv, ce, cf, c2, c3, c4, c5, aH int32
	var aa, c6, c7, c8, ab, c9, da, db, dc, dd, de, df, kw, cg, kx, aI int32
	var dg, dh, ky, kz, kA, di, dj, dk, dl, dm, o, kB, kC, ch, ci, dn int32
	var do, dp, dq, aJ, ac, dr, ds, dt, ba, du, dv, dw, dx, dy, dz, kD int32
	var dA, kE, dB, kF, kG, d, dC, dD, kH, dE, kI, dF, kJ, kK, ad, kL int32
	var kM, kN, bb, dG, dH, dI, dJ, dK, dL, p, ae, L, dM, cj, dN, dO int32
	var dP, dQ, q, kO, kP, dR, dS, dT, kQ, ck, kR, aK, dU, dV, kS, kT int32
	var kU, dW, dX, dY, cl, dZ, aL, d0, cm, r, kV, kW, cn, co, d1, d2 int32
	var d3, d4, aM, af, d5, d6, d7, bc, d8, d9, ea, eb, ec, ed, ee, kX int32
	var cp, kY, aN, ef, eg, kZ, k0, k1, eh, ei, e, k2, ej, k3, ek, k4 int32
	var k5, ag, el, k6, k7, cq, cr, em, en, eo, ep, aO, eq, ah, er, es int32
	var s, et, eu, ev, ew, ex, ey, ez, k8, k9, bd, la, lb, N, C, be int32
	var ai, O, eA, eB, eC, t, lc, ld, eD, eE, le, lf, f, eF, eG, lg int32
	var lh, li, lj, eH, eI, eJ, cs, eK, aP, eL, ct, eM, eN, eO, lk, eP int32
	var ll, eQ, lm, ln, lo, lp, eR, lq, eS, lr, eT, ls, eU, eV, eW, lt int32
	var cu, lu, aQ, eX, eY, lv, lw, lx, eZ, u, ly, lz, cv, cw, e0, e1 int32
	var e2, e3, aR, aj, e4, e5, e6, bf, e7, e8, e9, fa, fb, fc, fd, fe int32
	var ak, ff, fg, fh, fi, g, h, bg, fj, bh, lA, lB, i, fk, fl, fm int32
	var lC, lD, lE, lF, fn, fo, fp, fq, lG, fr, lH, fs, lI, lJ, lK, lL int32
	var ft, fu, lM, fv, lN, fw, lO, fx, fy, fz, lP, lQ, D, lR, lS, cx int32
	var cy, fA, fB, fC, fD, cz, aS, fE, fF, bi, fG, fH, fI, fJ, fK, fL int32
	var aT, fM, bj, fN, fO, fP, fQ, fR, fS, al, bk, bl, lT, lU, bm, fT int32
	var fU, fV, fW, fX, fY, am, E, F, fZ, bn, f0, f1, f2, f3, f4, f5 int32
	var bo, f6, f7, f8, bp, f9, ga, gb, gc, gd, ge, gf, bq, gg, gh, gi int32
	var gj, gk, gl, gm, br, bs, bt, gn, lV, cA, lW, aU, gp, gq, lX, lY int32
	var lZ, gr, v, l1, l2, cB, cC, gs, gt, gu, gv, aV, an, gw, gx, gy int32
	var bu, gz, gA, gB, gC, l3, l4, l5, ao, ap, cD, gD, bv, gE, gF, gG int32
	var gH, gI, gJ, bw, gK, gL, gM, bx, gN, gO, gP, by, bz, gQ, gR, gS int32
	var gT, gU, bA, l6, bB, bC, gV, gW, gX, gY, gZ, g0, aq, bD, bE, l7 int32
	var l8, bF, g1, g2, g3, g4, g5, g6, g7, aW, bG, P, ar, g8, w, cE int32
	var l9, g9, ha, cF, hb, aX, hc, cG, hd, he, hf, hg, hh, ma, cH, mb int32
	var aY, hi, hj, mc, md, me, hk, j, mf, hl, mg, hm, mh, mi, as, hn int32
	var mj, mk, cI, cJ, ho, hp, hq, hr, aZ, hs, at, ht, hu, G, hv, hw int32
	var hx, hy, hz, hA, hB, ml, mm, bH, mn, mo, hC, a0, mp, mq, k, hD int32
	var hE, hF, mr, ms, mt, mu, hG, hH, hI, hJ, mv, hK, mw, hL, mx, my int32
	var mz, mA, hM, hN, mB, hO, mC, hP, mD, hQ, hR, hS, mE, cK, mF, a1 int32
	var hT, hU, mG, mH, mI, hV, x, mJ, mK, cL, cM, hW, hX, hY, hZ, au int32
	var a2, h0, h1, h2, bI, h3, h4, h5, h6, h7, h8, h9, ia, a3, ib, bJ int32
	var mL, bK, bL, ic, id, ie, ig, ih, ii, av, bM, bN, mM, mN, bO, ij int32
	var ik, il, im, in, io, aw, cN, ip, Q, bP, bQ, ax, bR, iq, ir, is int32
	var y, it, mO, iu, iv, iw, cO, ix, a4, iy, cP, iz, z, A, cQ, iA int32
	var a5, mP, mQ, l, iB, iC, mR, mS, mT, mU, iD, iE, iF, iG, mV, iH int32
	var mW, iI, mX, mY, mZ, m0, iJ, iK, m1, iL, m2, iM, m3, iN, iO, iP int32
	var m4, cR, m5, a6, iQ, iR, m6, m7, m8, iS, B, m9, na, cS, cT, iT int32
	var iU, iV, iW, ay, a7, iX, iY, iZ, bS, i0, i1, i2, i3, i4, i5, i6 int32
	var i7, a8, i8, bT, i9, ja, jb, jc, jd, je, az, bU, bV, nb, nc, bW int32
	var jf, jg, jh, ji, jj, jk, cU, aA, aB, jl, bX, jm, jn, jo, jp, jq int32
	var jr, bY, js, jt, ju, bZ, jv, jw, jx, b0, jy, jz, jA, jB, jC, H int32
	var I, J, K, jD, b1, nd, b2, b3, jE, jF, jG, jH, jI, jJ, b4, jK int32
	var jL, jM, b5, jN, jO, jP, jQ, jR, jS, b6, jT, jU, jV, jW, jX, jY int32
	var jZ, j0, j1, j2, j3, j4, j5, j6, j7, R, S, T, U, V, W, X int32
	var Y, b7, j8, a9, j9, ka, kb, kc, aC, aD, aE, kd, b8, aF, b9, ke int32
	var kf, kg, kh, ca, cb, ki, kj, cc int32
	_, _, _, _ = lU, l8, mN, nc
	n = 0
	kk = m.G0
	b = kk - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	cV = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cV {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cV + 1
bQ:
	cW = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[41])))
	cd = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[42])))
	km = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	aG = m.Env.X_PyDict_GetItem_KnownHash(m, kl, cd, km)
	a = m.M
	if aG == 0 {
		goto bR
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cX {
		c = aG
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = cX + 1
	c = aG
aD:
	kq = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[43])))
	kr = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(kr)+72))
	if c1 == 0 {
		goto bS
	}
	ks = m.T0[c1].(func(*base.Module, int32, int32) int32)(m, l0, c0)
	a = m.M
	Z = ks
bT:
	if Z == 0 {
		goto bU
	}
	ku = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kv = m.G43
	if ku == kv {
		goto bV
	}
	aH = c
	aa = 0
	c6 = b + 4
	c7 = -2147483646
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	c8 = 0
	ab = Fn4697(m, aH, c6, c7, c8)
	a = m.M
	if aa == c8 {
		goto m
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < c9 {
		goto m
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = da
	if da != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
m:
	db = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < db {
		goto aE
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dc
	if dc != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aE:
	dd = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dd {
		goto aF
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = de
	if de != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aF:
	if ab == 0 {
		goto n
	}
	df = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[41])))
	cg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[44])))
	kx = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	aI = m.Env.X_PyDict_GetItem_KnownHash(m, kw, cg, kx)
	a = m.M
	if aI == 0 {
		goto bX
	}
	dg = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dg {
		o = aI
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = dg + 1
	o = aI
aG:
	kB = *(*int32)(unsafe.Add(a, uint32(o)+4))
	kC = m.G43
	if kB == kC {
		goto bY
	}
	aJ = o
	ac = 0
	dr = b + 4
	ds = -2147483647
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	dt = 0
	ba = Fn4697(m, aJ, dr, ds, dt)
	a = m.M
	if ac == dt {
		goto o
	}
	du = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < du {
		goto o
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dv
	if dv != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
o:
	dw = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dw {
		goto aH
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dx
	if dx != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aH:
	if ba != 0 {
		goto b0
	}
	P = 259
a:
	ar = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g8 = *(*int32)(unsafe.Add(a, uint32(ar)+92))
	w = *(*int32)(unsafe.Add(a, uint32(g8)))
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(g8))) = cE
	if w == cE {
		goto b1
	}
	l9 = m.G5
	if w != l9 {
		goto b2
	}
b1:
	if w == 0 {
		goto p
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < g9 {
		goto p
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ha
	if ha != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
p:
	hd = 0
	he = hd
	hf = cE
	hg = hd
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = hf
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hg
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = he
	Fn4888(m, ar, b+44, b+40, b+36)
	a = m.M
	hh = m.G1
	ma = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[41])))
	cH = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[42])))
	mb = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	aY = m.Env.X_PyDict_GetItem_KnownHash(m, ma, cH, mb)
	a = m.M
	if aY == 0 {
		goto b4
	}
	hi = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < hi {
		j = aY
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = hi + 1
	j = aY
aI:
	mf = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[43])))
	mg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hm = *(*int32)(unsafe.Add(a, uint32(mg)+72))
	if hm == 0 {
		goto b5
	}
	mh = m.T0[hm].(func(*base.Module, int32, int32) int32)(m, l0, hl)
	a = m.M
	as = mh
b6:
	hn = 266
	if as != 0 {
		goto b7
	}
	Q = j
	bP = 0
	bQ = hn
q:
	ax = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bR
	if Q == bR {
		goto r
	}
	iq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < iq {
		goto r
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ir
	if ir != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
r:
	is = *(*int32)(unsafe.Add(a, uint32(ax)+92))
	y = *(*int32)(unsafe.Add(a, uint32(is)))
	it = 0
	*(*int32)(unsafe.Add(a, uint32(is))) = it
	if y == it {
		goto b8
	}
	mO = m.G5
	if y != mO {
		goto b9
	}
b8:
	iu = 0
	if y == iu {
		goto s
	}
	iv = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < iv {
		goto s
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = iw
	if iw != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
s:
	iz = 0
	z = iz
	A = iz
	cQ = iu
ca:
	Fn4888(m, ax, b+20, b+16, b+12)
	a = m.M
	iA = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < iA {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = iA + 1
cb:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a5
	mP = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	l = m.Env.PyObject_VectorcallMethod(m, mQ, b, int32(-2147483647), a5)
	a = m.M
	iB = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < iB {
		goto aJ
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = iC
	if iC != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aJ:
	if l != 0 {
		goto cc
	}
	aA = a5
	aB = 269
c:
	jl = *(*int32)(unsafe.Add(a, uint32(ax)+92))
	bX = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = cQ
	if bX == 0 {
		goto t
	}
	jm = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < jm {
		goto t
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = jn
	if jn != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
t:
	if A == 0 {
		goto u
	}
	jo = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jo {
		goto u
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = jp
	if jp != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
u:
	if z == 0 {
		goto v
	}
	jq = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < jq {
		goto v
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = jr
	if jr != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
v:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bY == 0 {
		goto w
	}
	js = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < js {
		goto w
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = jt
	if jt != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
w:
	ju = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ju
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bZ == ju {
		goto x
	}
	jv = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < jv {
		goto x
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = jw
	if jw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
x:
	jx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = jx
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if b0 == jx {
		goto y
	}
	jy = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < jy {
		goto y
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = jz
	if jz != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
y:
	jA = aA
	jB = aB
	jC = l0
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	H = jA
	I = bP
	J = jB
	K = jC
i:
	jD = *(*int32)(unsafe.Add(a, uint32(ar)+92))
	b1 = *(*int32)(unsafe.Add(a, uint32(jD)))
	nd = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(jD))) = nd
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if b1 == 0 {
		goto z
	}
	jE = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < jE {
		goto z
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = jF
	if jF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
z:
	if b3 == 0 {
		goto A
	}
	jG = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < jG {
		goto A
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = jH
	if jH != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
A:
	if b2 == 0 {
		goto B
	}
	jI = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < jI {
		goto B
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = jJ
	if jJ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
B:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if b4 == 0 {
		goto C
	}
	jK = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < jK {
		goto C
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = jL
	if jL != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
C:
	jM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = jM
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if b5 == jM {
		goto D
	}
	jN = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < jN {
		goto D
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = jO
	if jO != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	jP = b + 24
	jQ = b + 28
	jR = b + 32
	jS = b + 36
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if b6 != 0 {
		goto ce
	}
	R = K
	S = H
	T = I
	U = jP
	V = jQ
	W = jR
	X = jS
	Y = J
b:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(W))) = b7
	*(*int32)(unsafe.Add(a, uint32(X))) = b7
	*(*int32)(unsafe.Add(a, uint32(V))) = b7
	*(*int32)(unsafe.Add(a, uint32(U))) = b7
	j8 = R
	a9 = S
	j9 = T
	ka = Y
cf:
	if a9 == 0 {
		goto E
	}
	kb = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < kb {
		goto E
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = kc
	if kc != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
E:
	aC = j8
	aD = j9
	aE = ka
d:
	kd = m.G1
	Fn4709(m, kd+8859, aE, kd+1425)
	a = m.M
	b8 = aC
	aF = aD
	b9 = 0
aK:
	ke = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ke {
		goto aL
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = kf
	if kf != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aL:
	if aF == 0 {
		goto F
	}
	kg = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < kg {
		goto F
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = kh
	if kh != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
F:
	if b8 == 0 {
		cc = b9
		goto G
	}
	ca = b8
	cb = b9
cg:
	ki = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < ki {
		cc = cb
		goto G
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = kj
	if kj != 0 {
		cc = cb
		goto G
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
	cc = cb
G:
	m.G0 = b + 48
	return cc
ch:
	R = K
	S = H
	T = I
	U = jV
	V = jW
	W = jX
	X = jY
	Y = J
	goto b
aM:
	m.Env.X_Py_Dealloc(m, j7)
	a = m.M
	R = jZ
	S = j0
	T = j1
	U = j2
	V = j3
	W = j4
	X = j5
	Y = j6
	goto b
aN:
	ca = l0
	cb = 0
	goto cg
n:
	dm = m.G1
	Fn4709(m, dm+8859, 257, dm+1425)
	a = m.M
	goto aN
bR:
	cY = m.Env.PyErr_Occurred(m)
	a = m.M
	if cY == 0 {
		goto ci
	}
	kn = m.G11
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	kp = m.Env.PyErr_GivenExceptionMatches(m, cY, ko)
	a = m.M
	if kp == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ci:
	cZ = Fn4712(m, cd)
	a = m.M
	if cZ == 0 {
		goto n
	}
	c = cZ
	goto aD
bS:
	kt = m.Env.PyObject_GetAttr(m, l0, c0)
	a = m.M
	Z = kt
	goto bT
bU:
	dj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dj {
		goto aO
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dk
	if dk != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aO:
	dl = m.G1
	Fn4709(m, dl+8859, 257, dl+1425)
	a = m.M
	goto aN
bV:
	ce = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < c2 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = c2 + 1
cj:
	c3 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < c3 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = c3 + 1
ck:
	c4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c4 {
		goto aP
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c5
	if c5 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aP:
	aH = ce
	aa = cf
	c6 = b
	c7 = 3
	goto bW
bX:
	dh = m.Env.PyErr_Occurred(m)
	a = m.M
	if dh == 0 {
		goto aQ
	}
	ky = m.G11
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	kA = m.Env.PyErr_GivenExceptionMatches(m, dh, kz)
	a = m.M
	if kA != 0 {
		goto cl
	}
	P = 259
	goto a
aQ:
	di = Fn4712(m, cg)
	a = m.M
	if di != 0 {
		o = di
		goto aG
	}
	P = 259
	goto a
cl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aQ
bY:
	ch = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(o)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < dn {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = dn + 1
cm:
	do = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < do {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = do + 1
cn:
	dp = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dp {
		goto aR
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dq
	if dq != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aR:
	aJ = ch
	ac = ci
	dr = b
	ds = 2
	goto bZ
b0:
	dy = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dy {
		goto aS
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = dz
	if dz != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aS:
	kD = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[46])))
	kE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(kE)+72))
	if dB == 0 {
		goto co
	}
	kF = m.T0[dB].(func(*base.Module, int32, int32) int32)(m, l0, dA)
	a = m.M
	d = kF
cp:
	dC = 0
	if d == dC {
		p = dC
		goto aT
	}
	dD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dD {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dD + 1
cq:
	kH = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[47])))
	kI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(kI)+72))
	if dF == 0 {
		goto cr
	}
	kJ = m.T0[dF].(func(*base.Module, int32, int32) int32)(m, l0, dE)
	a = m.M
	ad = kJ
cs:
	if ad != 0 {
		goto ct
	}
	p = d
aT:
	ae = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = L
	if p == L {
		goto j
	}
	dM = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dM {
		goto j
	}
	cj = dM + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cj
	if cj != 0 {
		dO = cj
		goto cu
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	dN = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dN {
		goto j
	}
	dO = dN
cu:
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dP
	if dP != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	dQ = *(*int32)(unsafe.Add(a, uint32(ae)+92))
	q = *(*int32)(unsafe.Add(a, uint32(dQ)))
	kO = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = kO
	if q == 0 {
		goto cv
	}
	kP = m.G5
	if q != kP {
		goto cw
	}
cv:
	if q != 0 {
		goto cx
	}
H:
	gm = 0
	br = gm
	bs = gm
	bt = 0
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = br
	Fn4888(m, ae, b+44, b+40, b+36)
	a = m.M
	gn = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[41])))
	cA = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[48])))
	lW = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	aU = m.Env.X_PyDict_GetItem_KnownHash(m, lV, cA, lW)
	a = m.M
	if aU == 0 {
		goto cz
	}
	gp = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gp {
		v = aU
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = gp + 1
	v = aU
aU:
	l1 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	l2 = m.G43
	if l1 == l2 {
		goto cA
	}
	aV = v
	an = 0
	gw = b + 4
	gx = -2147483647
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	gy = 0
	bu = Fn4697(m, aV, gw, gx, gy)
	a = m.M
	if an == gy {
		goto I
	}
	gz = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gz {
		goto I
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gA
	if gA != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
I:
	gB = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < gB {
		goto aV
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = gC
	if gC != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aV:
	if bu != 0 {
		goto cC
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	l4 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	l5 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ao = l3
	ap = l5
	cD = l4
aW:
	gD = *(*int32)(unsafe.Add(a, uint32(ae)+92))
	bv = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = cD
	if bv == 0 {
		goto J
	}
	gE = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < gE {
		goto J
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = gF
	if gF != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
J:
	if ap == 0 {
		goto K
	}
	gG = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gG {
		goto K
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gH
	if gH != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
K:
	if ao == 0 {
		goto L
	}
	gI = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gI {
		goto L
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gJ
	if gJ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
L:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bw == 0 {
		goto M
	}
	gK = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gK {
		goto M
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = gL
	if gL != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
M:
	gM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gM
	bx = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bx == gM {
		goto N
	}
	gN = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gN {
		goto N
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = gO
	if gO != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
N:
	gP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gP
	by = 263
	bz = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bz == gP {
		aW = by
		goto k
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gQ {
		aW = by
		goto k
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = gR
	if gR != 0 {
		aW = by
		goto k
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	aW = by
k:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bG
	P = aW
	goto a
co:
	kG = m.Env.PyObject_GetAttr(m, l0, dA)
	a = m.M
	d = kG
	goto cp
O:
	kV = *(*int32)(unsafe.Add(a, uint32(r)+4))
	kW = m.G43
	if kV == kW {
		goto cD
	}
	aM = r
	af = 0
	d5 = b + 4
	d6 = -2147483647
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	d7 = 0
	bc = Fn4697(m, aM, d5, d6, d7)
	a = m.M
	if af == d7 {
		goto P
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < d8 {
		goto P
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = d9
	if d9 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
P:
	ea = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ea {
		goto aX
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eb
	if eb != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aX:
	if bc != 0 {
		goto cF
	}
	P = 263
	goto a
cw:
	cl = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < dZ {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = dZ + 1
cG:
	aL = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if aL != 0 {
		goto cH
	}
	cm = 0
aY:
	br = cm
	bs = cl
	bt = q
	goto cy
cx:
	dX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dX {
		goto H
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dY
	if dY != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto H
cI:
	dR = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < dR {
		goto aZ
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = dS
	if dS != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aZ:
	dT = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[41])))
	ck = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[48])))
	kR = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	aK = m.Env.X_PyDict_GetItem_KnownHash(m, kQ, ck, kR)
	a = m.M
	if aK == 0 {
		goto cJ
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dU {
		r = aK
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = dU + 1
	r = aK
	goto O
cr:
	kK = m.Env.PyObject_GetAttr(m, l0, dE)
	a = m.M
	ad = kK
	goto cs
ct:
	kL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = kL
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad
	kM = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	bb = m.Env.PyObject_VectorcallMethod(m, kN, b, int32(-2147483645), int32(0))
	a = m.M
	dG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dG {
		goto a0
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dH
	if dH != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a0:
	dI = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dI {
		goto a1
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dJ
	if dJ != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
a1:
	dK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dK {
		goto a2
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dL
	if dL != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a2:
	if bb != 0 {
		goto cI
	}
	p = 0
	goto aT
cJ:
	dV = m.Env.PyErr_Occurred(m)
	a = m.M
	if dV == 0 {
		goto a3
	}
	kS = m.G11
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	kU = m.Env.PyErr_GivenExceptionMatches(m, dV, kT)
	a = m.M
	if kU != 0 {
		goto cK
	}
	P = 263
	goto a
a3:
	dW = Fn4712(m, ck)
	a = m.M
	if dW != 0 {
		r = dW
		goto O
	}
	P = 263
	goto a
cK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a3
cH:
	d0 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < d0 {
		cm = aL
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = d0 + 1
	cm = aL
	goto aY
cD:
	cn = *(*int32)(unsafe.Add(a, uint32(r)+8))
	co = *(*int32)(unsafe.Add(a, uint32(r)+12))
	d1 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < d1 {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = d1 + 1
cL:
	d2 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < d2 {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = d2 + 1
cM:
	d3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < d3 {
		goto a4
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = d4
	if d4 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
a4:
	aM = cn
	af = co
	d5 = b
	d6 = 2
	goto cE
cF:
	ec = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ec {
		goto a5
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = ed
	if ed != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
a5:
	ee = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[41])))
	cp = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[42])))
	kY = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, kX, cp, kY)
	a = m.M
	if aN == 0 {
		goto cN
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ef {
		e = aN
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = ef + 1
	e = aN
a6:
	k2 = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[43])))
	k3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(k3)+72))
	if ek == 0 {
		goto cO
	}
	k4 = m.T0[ek].(func(*base.Module, int32, int32) int32)(m, l0, ej)
	a = m.M
	ag = k4
cP:
	el = 266
	if ag != 0 {
		goto cQ
	}
	N = e
	C = 0
	be = el
Q:
	ai = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O
	if N == O {
		goto R
	}
	eA = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eA {
		goto R
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eB
	if eB != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
R:
	eC = *(*int32)(unsafe.Add(a, uint32(ai)+92))
	t = *(*int32)(unsafe.Add(a, uint32(eC)))
	lc = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(eC))) = lc
	if t == 0 {
		goto cR
	}
	ld = m.G5
	if t != ld {
		goto cS
	}
cR:
	if t != 0 {
		goto cT
	}
S:
	fi = 0
	g = fi
	h = fi
	bg = 0
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	Fn4888(m, ai, b+24, b+28, b+32)
	a = m.M
	fj = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fj {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fj + 1
cV:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bh
	lA = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	i = m.Env.PyObject_VectorcallMethod(m, lB, b, int32(-2147483647), bh)
	a = m.M
	fk = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fk {
		goto a7
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = fl
	if fl != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
a7:
	fm = 269
	if i == 0 {
		E = bh
		F = fm
		goto l
	}
	lC = m.G31
	if i == lC {
		goto a8
	}
	lD = m.G30
	if i == lD {
		goto a8
	}
	lE = m.G5
	if i != lE {
		goto cW
	}
a8:
	lF = m.G31
	fo = base.B2i32(i == lF)
cX:
	fp = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fp {
		goto a9
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fq
	if fq != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a9:
	if fo == 0 {
		goto cY
	}
	lG = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[50])))
	lH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(lH)+76))
	if fs == 0 {
		goto cZ
	}
	lI = m.G5
	lJ = m.T0[fs].(func(*base.Module, int32, int32, int32) int32)(m, l0, fr, lI)
	a = m.M
	ft = lJ
c0:
	fu = 0
	if fu <= ft {
		goto c1
	}
	E = fu
	F = 270
l:
	fZ = *(*int32)(unsafe.Add(a, uint32(ai)+92))
	bn = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = bg
	if bn == 0 {
		goto T
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < f0 {
		goto T
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = f1
	if f1 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
T:
	if h == 0 {
		goto U
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < f2 {
		goto U
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = f3
	if f3 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
U:
	if g == 0 {
		goto V
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < f4 {
		goto V
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = f5
	if f5 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
V:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bo == 0 {
		goto W
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < f6 {
		goto W
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = f7
	if f7 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
W:
	f8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f8
	bp = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bp == f8 {
		goto X
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < f9 {
		goto X
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = ga
	if ga != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
X:
	gb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = gb
	gc = b + 44
	gd = b + 40
	ge = b + 36
	gf = b + 32
	bq = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bq == gb {
		R = l0
		S = E
		T = C
		U = gc
		V = gd
		W = ge
		X = gf
		Y = F
		goto b
	}
	gg = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gg {
		R = l0
		S = E
		T = C
		U = gc
		V = gd
		W = ge
		X = gf
		Y = F
		goto b
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gh
	gi = b + 44
	gj = b + 40
	gk = b + 36
	gl = b + 32
	if gh == 0 {
		jZ = l0
		j0 = E
		j1 = C
		j2 = gi
		j3 = gj
		j4 = gk
		j5 = gl
		j6 = F
		j7 = bq
		goto aM
	}
	R = l0
	S = E
	T = C
	U = gi
	V = gj
	W = gk
	X = gl
	Y = F
	goto b
ba:
	eN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eN {
		goto bb
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eO
	if eO != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bb:
	if eM == 0 {
		goto c2
	}
	lk = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[50])))
	ll = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(ll)+76))
	if eQ == 0 {
		goto c3
	}
	lm = m.G5
	ln = m.T0[eQ].(func(*base.Module, int32, int32, int32) int32)(m, l0, eP, lm)
	a = m.M
	eR = ln
c4:
	if 0 <= eR {
		goto c5
	}
	aC = l0
	aD = s
	aE = 270
	goto d
cS:
	cs = *(*int32)(unsafe.Add(a, uint32(t)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < eK {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = eK + 1
c6:
	aP = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if aP != 0 {
		goto c7
	}
	ct = 0
bc:
	g = ct
	h = cs
	bg = t
	goto cU
cT:
	eI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eI {
		goto S
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eJ
	if eJ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto S
bd:
	eD = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < eD {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = eD + 1
c8:
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eE
	le = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	f = m.Env.PyObject_VectorcallMethod(m, lf, b, int32(-2147483647), eE)
	a = m.M
	eF = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < eF {
		goto be
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = eG
	if eG != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
be:
	if f != 0 {
		goto c9
	}
	aC = l0
	aD = s
	aE = 269
	goto d
cN:
	eg = m.Env.PyErr_Occurred(m)
	a = m.M
	if eg == 0 {
		goto da
	}
	kZ = m.G11
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	k1 = m.Env.PyErr_GivenExceptionMatches(m, eg, k0)
	a = m.M
	if k1 == 0 {
		goto db
	}
	m.Env.PyErr_Clear(m)
	a = m.M
da:
	eh = Fn4712(m, cp)
	a = m.M
	if eh != 0 {
		e = eh
		goto a6
	}
db:
	ei = 0
	N = ei
	C = ei
	be = 266
	goto Q
cO:
	k5 = m.Env.PyObject_GetAttr(m, l0, ej)
	a = m.M
	ag = k5
	goto cP
cQ:
	k6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	k7 = m.G43
	if k6 == k7 {
		goto dc
	}
	aO = e
	eq = b + 4
	ah = 0
	er = -2147483646
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	es = 0
	s = Fn4697(m, aO, eq, er, es)
	a = m.M
	if ah == es {
		goto Y
	}
	et = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < et {
		goto Y
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eu
	if eu != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
Y:
	ev = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ev {
		goto bf
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ew
	if ew != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bf:
	ex = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ex {
		goto bg
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ey
	if ey != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bg:
	if s != 0 {
		goto de
	}
	ez = 0
	N = ez
	C = ez
	be = el
	goto Q
dc:
	cq = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(e)+12))
	em = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < em {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = em + 1
df:
	en = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < en {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = en + 1
dg:
	eo = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eo {
		goto bh
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ep
	if ep != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bh:
	aO = cq
	eq = b
	ah = cr
	er = 3
	goto dd
de:
	k8 = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[51])))
	if k9 == 0 {
		goto bd
	}
	if s == l0 {
		goto bd
	}
	bd = 0
	la = m.G23
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	Fn4743(m, lb, bd, bd, bd)
	a = m.M
	N = bd
	C = s
	be = 267
	goto Q
c9:
	lg = m.G31
	if f == lg {
		goto bi
	}
	lh = m.G30
	if f == lh {
		goto bi
	}
	li = m.G5
	if f != li {
		goto dh
	}
bi:
	lj = m.G31
	eM = base.B2i32(f == lj)
	goto ba
dh:
	eH = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= eH {
		eM = eH
		goto ba
	}
	j8 = l0
	a9 = f
	j9 = s
	ka = 269
	goto cf
c7:
	eL = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eL {
		ct = aP
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = eL + 1
	ct = aP
	goto bc
Z:
	aC = l0
	aD = s
	aE = 273
	goto d
e:
	ff = m.G5
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < fg {
		b8 = ak
		aF = s
		b9 = ff
		goto aK
	}
	fh = m.G5
	*(*int32)(unsafe.Add(a, uint32(fh))) = fg + 1
	b8 = ak
	aF = s
	b9 = fh
	goto aK
bj:
	m.Env.X_Py_Dealloc(m, fe)
	a = m.M
	ak = fd
	goto e
c2:
	eW = m.G1
	lt = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[41])))
	cu = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[52])))
	lu = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	aQ = m.Env.X_PyDict_GetItem_KnownHash(m, lt, cu, lu)
	a = m.M
	if aQ == 0 {
		goto di
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eX {
		u = aQ
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eX + 1
	u = aQ
bk:
	ly = *(*int32)(unsafe.Add(a, uint32(u)+4))
	lz = m.G43
	if ly == lz {
		goto dj
	}
	aR = u
	aj = 0
	e4 = b + 4
	e5 = -2147483647
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	e6 = 0
	bf = Fn4697(m, aR, e4, e5, e6)
	a = m.M
	if aj == e6 {
		goto aa
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < e7 {
		goto aa
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = e8
	if e8 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aa:
	e9 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < e9 {
		goto bl
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fa
	if fa != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bl:
	if bf == 0 {
		goto Z
	}
	fb = *(*int32)(unsafe.Add(a, uint32(bf)))
	if fb <= 1073741823 {
		goto dl
	}
	ak = l0
	goto e
c3:
	lo = m.G5
	lp = m.Env.PyObject_SetAttr(m, l0, eP, lo)
	a = m.M
	eR = lp
	goto c4
c5:
	lq = m.G5
	eS = *(*int32)(unsafe.Add(a, uint32(lq)))
	if 1073741823 < eS {
		goto dm
	}
	lr = m.G5
	*(*int32)(unsafe.Add(a, uint32(lr))) = eS + 1
dm:
	eT = *(*int32)(unsafe.Add(a, uint32(l0)))
	ls = m.G5
	if 1073741823 < eT {
		ak = ls
		goto e
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = eU
	eV = m.G5
	if eU == 0 {
		fd = eV
		fe = l0
		goto bj
	}
	ak = eV
	goto e
di:
	eY = m.Env.PyErr_Occurred(m)
	a = m.M
	if eY == 0 {
		goto dn
	}
	lv = m.G11
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	lx = m.Env.PyErr_GivenExceptionMatches(m, eY, lw)
	a = m.M
	if lx == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dn:
	eZ = Fn4712(m, cu)
	a = m.M
	if eZ == 0 {
		goto Z
	}
	u = eZ
	goto bk
dj:
	cv = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(u)+12))
	e0 = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < e0 {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = e0 + 1
do:
	e1 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < e1 {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = e1 + 1
dp:
	e2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < e2 {
		goto bm
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = e3
	if e3 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bm:
	aR = cv
	aj = cw
	e4 = b
	e5 = 2
	goto dk
dl:
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fc
	if fc != 0 {
		ak = l0
		goto e
	}
	fd = l0
	fe = bf
	goto bj
cW:
	fn = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= fn {
		fo = fn
		goto cX
	}
	E = i
	F = fm
	goto l
f:
	fM = *(*int32)(unsafe.Add(a, uint32(ai)+92))
	bj = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = bg
	if bj == 0 {
		goto ab
	}
	fN = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fN {
		goto ab
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fO
	if fO != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
ab:
	if h == 0 {
		goto ac
	}
	fP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fP {
		goto ac
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fQ
	if fQ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ac:
	if g == 0 {
		goto ad
	}
	fR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fR {
		goto ad
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fS
	if fS != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ad:
	al = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bl == 0 {
		goto bn
	}
	lT = *(*int32)(unsafe.Add(a, uint32(bl)+20))
	if lT == al {
		goto bn
	}
	lU = m.Env.PyException_SetTraceback(m, bl, al)
	a = m.M
bn:
	bm = *(*int32)(unsafe.Add(a, uint32(ai)+88))
	*(*int32)(unsafe.Add(a, uint32(ai)+88)) = bl
	if bm == 0 {
		goto ae
	}
	fT = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fT {
		goto ae
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = fU
	if fU != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
ae:
	if bk == 0 {
		goto af
	}
	fV = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fV {
		goto af
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fW
	if fW != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
af:
	if al == 0 {
		goto ag
	}
	fX = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fX {
		goto ag
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fY
	if fY != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ag:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = am
	aC = aT
	aD = C
	aE = be
	goto d
bo:
	m.Env.X_Py_Dealloc(m, fL)
	a = m.M
	aT = fK
	goto f
cY:
	fz = 273
	lP = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[52])))
	D = Fn4696(m, lQ)
	a = m.M
	if D == 0 {
		E = bh
		F = fz
		goto l
	}
	lR = *(*int32)(unsafe.Add(a, uint32(D)+4))
	lS = m.G43
	if lR == lS {
		goto dq
	}
	cz = 0
	aS = D
	fE = b + 4
	fF = -2147483647
dr:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = cz
	bi = Fn4697(m, aS, fE, fF, 0)
	a = m.M
	Fn4672(m, cz)
	a = m.M
	fG = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fG {
		goto bp
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fH
	if fH != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bp:
	if bi != 0 {
		goto ds
	}
	E = 0
	F = fz
	goto l
cZ:
	lK = m.G5
	lL = m.Env.PyObject_SetAttr(m, l0, fr, lK)
	a = m.M
	ft = lL
	goto c0
c1:
	lM = m.G5
	fv = *(*int32)(unsafe.Add(a, uint32(lM)))
	if 1073741823 < fv {
		goto dt
	}
	lN = m.G5
	*(*int32)(unsafe.Add(a, uint32(lN))) = fv + 1
dt:
	fw = *(*int32)(unsafe.Add(a, uint32(l0)))
	lO = m.G5
	if 1073741823 < fw {
		aT = lO
		goto f
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = fx
	fy = m.G5
	if fx == 0 {
		fK = fy
		fL = l0
		goto bo
	}
	aT = fy
	goto f
dq:
	cx = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(D)+12))
	fA = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < fA {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = fA + 1
du:
	fB = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < fB {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = fB + 1
dv:
	fC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fC {
		goto bq
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fD
	if fD != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bq:
	cz = cy
	aS = cx
	fE = b
	fF = 2
	goto dr
ds:
	fI = *(*int32)(unsafe.Add(a, uint32(bi)))
	if !(fI <= 1073741823) {
		aT = l0
		goto f
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fJ
	if fJ != 0 {
		aT = l0
		goto f
	}
	fK = l0
	fL = bi
	goto bo
cC:
	gS = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < gS {
		goto br
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = gT
	if gT != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
br:
	gU = *(*int32)(unsafe.Add(a, uint32(ae)+92))
	bA = *(*int32)(unsafe.Add(a, uint32(gU)))
	l6 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(gU))) = l6
	bB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bA == 0 {
		goto ah
	}
	gV = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gV {
		goto ah
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = gW
	if gW != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
ah:
	if bC == 0 {
		goto ai
	}
	gX = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gX {
		goto ai
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = gY
	if gY != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
ai:
	if bB == 0 {
		goto aj
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gZ {
		goto aj
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = g0
	if g0 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
aj:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bE = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bE == 0 {
		goto bs
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(bE)+20))
	if l7 == aq {
		goto bs
	}
	l8 = m.Env.PyException_SetTraceback(m, bE, aq)
	a = m.M
bs:
	bF = *(*int32)(unsafe.Add(a, uint32(ae)+88))
	*(*int32)(unsafe.Add(a, uint32(ae)+88)) = bE
	if bF == 0 {
		goto ak
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < g1 {
		goto ak
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = g2
	if g2 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
ak:
	if bD == 0 {
		goto al
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < g3 {
		goto al
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = g4
	if g4 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
al:
	if aq == 0 {
		goto am
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < g5 {
		goto am
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = g6
	if g6 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
am:
	g7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g7
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g7
	aW = 261
	goto k
cz:
	gq = m.Env.PyErr_Occurred(m)
	a = m.M
	if gq == 0 {
		goto dw
	}
	lX = m.G11
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	lZ = m.Env.PyErr_GivenExceptionMatches(m, gq, lY)
	a = m.M
	if lZ == 0 {
		ao = br
		ap = bs
		cD = bt
		goto aW
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dw:
	gr = Fn4712(m, cA)
	a = m.M
	if gr == 0 {
		ao = br
		ap = bs
		cD = bt
		goto aW
	}
	v = gr
	goto aU
cA:
	cB = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(v)+12))
	gs = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < gs {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = gs + 1
dx:
	gt = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < gt {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = gt + 1
dy:
	gu = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gu {
		goto bt
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gv
	if gv != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bt:
	aV = cB
	an = cC
	gw = b
	gx = 2
	goto cB
b2:
	cF = *(*int32)(unsafe.Add(a, uint32(w)+4))
	hb = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < hb {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = hb + 1
dz:
	aX = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if aX != 0 {
		goto dA
	}
	cG = 0
bu:
	he = cG
	hf = w
	hg = cF
	goto b3
dA:
	hc = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < hc {
		cG = aX
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = hc + 1
	cG = aX
	goto bu
bv:
	ip = 0
	Q = ip
	bP = ip
	bQ = 266
	goto q
b4:
	hj = m.Env.PyErr_Occurred(m)
	a = m.M
	if hj == 0 {
		goto dB
	}
	mc = m.G11
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	me = m.Env.PyErr_GivenExceptionMatches(m, hj, md)
	a = m.M
	if me == 0 {
		goto bv
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dB:
	hk = Fn4712(m, cH)
	a = m.M
	if hk == 0 {
		goto bv
	}
	j = hk
	goto aI
b5:
	mi = m.Env.PyObject_GetAttr(m, l0, hl)
	a = m.M
	as = mi
	goto b6
b7:
	mj = *(*int32)(unsafe.Add(a, uint32(j)+4))
	mk = m.G43
	if mj == mk {
		goto dC
	}
	aZ = j
	hs = b + 4
	at = 0
	ht = -2147483646
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	hu = 0
	G = Fn4697(m, aZ, hs, ht, hu)
	a = m.M
	if at == hu {
		goto an
	}
	hv = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hv {
		goto an
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = hw
	if hw != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
an:
	hx = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hx {
		goto bw
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hy
	if hy != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bw:
	hz = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < hz {
		goto bx
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = hA
	if hA != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bx:
	if G != 0 {
		goto dE
	}
	hB = 0
	Q = hB
	bP = hB
	bQ = hn
	goto q
dC:
	cI = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ho = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < ho {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = ho + 1
dF:
	hp = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < hp {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = hp + 1
dG:
	hq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hq {
		goto by
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = hr
	if hr != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
by:
	aZ = cI
	hs = b
	at = cJ
	ht = 3
	goto dD
dE:
	ml = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[51])))
	if mm == 0 {
		goto dH
	}
	if G != l0 {
		bH = 0
		mn = m.G23
		mo = *(*int32)(unsafe.Add(a, uint32(mn)))
		Fn4743(m, mo, bH, bH, bH)
		a = m.M
		Q = bH
		bP = G
		bQ = 267
		goto q
	}
dH:
	hC = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hC {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = hC + 1
dI:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a0
	mp = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	k = m.Env.PyObject_VectorcallMethod(m, mq, b, int32(-2147483647), a0)
	a = m.M
	hD = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hD {
		goto bz
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = hE
	if hE != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
bz:
	hF = 269
	if k == 0 {
		H = a0
		I = G
		J = hF
		K = l0
		goto i
	}
	mr = m.G31
	if k == mr {
		goto bA
	}
	ms = m.G30
	if k == ms {
		goto bA
	}
	mt = m.G5
	if k != mt {
		goto dJ
	}
bA:
	mu = m.G31
	hH = base.B2i32(k == mu)
dK:
	hI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hI {
		goto bB
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hJ
	if hJ != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bB:
	if hH == 0 {
		goto dL
	}
	mv = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[50])))
	mw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hL = *(*int32)(unsafe.Add(a, uint32(mw)+76))
	if hL == 0 {
		goto dM
	}
	mx = m.G5
	my = m.T0[hL].(func(*base.Module, int32, int32, int32) int32)(m, l0, hK, mx)
	a = m.M
	hM = my
dN:
	hN = 0
	if hN <= hM {
		goto dO
	}
	H = hN
	I = G
	J = 270
	K = l0
	goto i
dJ:
	hG = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= hG {
		hH = hG
		goto dK
	}
	H = k
	I = G
	J = hF
	K = l0
	goto i
ao:
	H = cN
	I = G
	J = 273
	K = l0
	goto i
g:
	ib = *(*int32)(unsafe.Add(a, uint32(ar)+92))
	bJ = *(*int32)(unsafe.Add(a, uint32(ib)))
	mL = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(ib))) = mL
	bK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bJ == 0 {
		goto ap
	}
	ic = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < ic {
		goto ap
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = id
	if id != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
ap:
	if bL == 0 {
		goto aq
	}
	ie = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < ie {
		goto aq
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = ig
	if ig != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
aq:
	if bK == 0 {
		goto ar
	}
	ih = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < ih {
		goto ar
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = ii
	if ii != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
ar:
	av = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bM = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bN = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bN == 0 {
		goto bC
	}
	mM = *(*int32)(unsafe.Add(a, uint32(bN)+20))
	if mM == av {
		goto bC
	}
	mN = m.Env.PyException_SetTraceback(m, bN, av)
	a = m.M
bC:
	bO = *(*int32)(unsafe.Add(a, uint32(ar)+88))
	*(*int32)(unsafe.Add(a, uint32(ar)+88)) = bN
	if bO == 0 {
		goto as
	}
	ij = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < ij {
		goto as
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = ik
	if ik != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
as:
	if bM == 0 {
		goto at
	}
	il = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < il {
		goto at
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = im
	if im != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
at:
	if av == 0 {
		goto au
	}
	in = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < in {
		goto au
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = io
	if io != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
au:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aw
	aC = a3
	aD = G
	aE = P
	goto d
bD:
	m.Env.X_Py_Dealloc(m, ia)
	a = m.M
	a3 = h9
	goto g
dL:
	hS = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[41])))
	cK = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[52])))
	mF = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	a1 = m.Env.X_PyDict_GetItem_KnownHash(m, mE, cK, mF)
	a = m.M
	if a1 == 0 {
		goto dP
	}
	hT = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < hT {
		x = a1
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = hT + 1
	x = a1
bE:
	mJ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	mK = m.G43
	if mJ == mK {
		goto dQ
	}
	au = 0
	a2 = x
	h0 = b + 4
	h1 = -2147483647
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	h2 = 0
	bI = Fn4697(m, a2, h0, h1, h2)
	a = m.M
	if au == h2 {
		goto av
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < h3 {
		goto av
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = h4
	if h4 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
av:
	h5 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < h5 {
		goto bF
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = h6
	if h6 != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bF:
	if bI != 0 {
		goto dS
	}
	cN = 0
	goto ao
dM:
	mz = m.G5
	mA = m.Env.PyObject_SetAttr(m, l0, hK, mz)
	a = m.M
	hM = mA
	goto dN
dO:
	mB = m.G5
	hO = *(*int32)(unsafe.Add(a, uint32(mB)))
	if 1073741823 < hO {
		goto dT
	}
	mC = m.G5
	*(*int32)(unsafe.Add(a, uint32(mC))) = hO + 1
dT:
	hP = *(*int32)(unsafe.Add(a, uint32(l0)))
	mD = m.G5
	if 1073741823 < hP {
		a3 = mD
		goto g
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = hQ
	hR = m.G5
	if hQ == 0 {
		h9 = hR
		ia = l0
		goto bD
	}
	a3 = hR
	goto g
dP:
	hU = m.Env.PyErr_Occurred(m)
	a = m.M
	if hU == 0 {
		goto dU
	}
	mG = m.G11
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	mI = m.Env.PyErr_GivenExceptionMatches(m, hU, mH)
	a = m.M
	if mI == 0 {
		cN = a0
		goto ao
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dU:
	hV = Fn4712(m, cK)
	a = m.M
	if hV == 0 {
		cN = a0
		goto ao
	}
	x = hV
	goto bE
dQ:
	cL = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(x)+12))
	hW = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < hW {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = hW + 1
dV:
	hX = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < hX {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = hX + 1
dW:
	hY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hY {
		goto bG
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hZ
	if hZ != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bG:
	au = cM
	a2 = cL
	h0 = b
	h1 = 2
	goto dR
dS:
	h7 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if !(h7 <= 1073741823) {
		a3 = l0
		goto g
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = h8
	if h8 != 0 {
		a3 = l0
		goto g
	}
	h9 = l0
	ia = bI
	goto bD
b9:
	cO = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ix = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < ix {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = ix + 1
dX:
	a4 = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if a4 != 0 {
		goto dY
	}
	cP = 0
bH:
	z = cP
	A = cO
	cQ = y
	goto ca
dY:
	iy = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < iy {
		cP = a4
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = iy + 1
	cP = a4
	goto bH
cc:
	mR = m.G31
	if l == mR {
		goto bI
	}
	mS = m.G30
	if l == mS {
		goto bI
	}
	mT = m.G5
	if l != mT {
		goto dZ
	}
bI:
	mU = m.G31
	iE = base.B2i32(l == mU)
d0:
	iF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < iF {
		goto bJ
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = iG
	if iG != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bJ:
	if iE == 0 {
		goto d1
	}
	mV = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[50])))
	mW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iI = *(*int32)(unsafe.Add(a, uint32(mW)+76))
	if iI == 0 {
		goto d2
	}
	mX = m.G5
	mY = m.T0[iI].(func(*base.Module, int32, int32, int32) int32)(m, l0, iH, mX)
	a = m.M
	iJ = mY
d3:
	iK = 0
	if iK <= iJ {
		goto d4
	}
	aA = iK
	aB = 270
	goto c
dZ:
	iD = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= iD {
		iE = iD
		goto d0
	}
	aA = l
	aB = 269
	goto c
h:
	i8 = *(*int32)(unsafe.Add(a, uint32(ax)+92))
	bT = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = cQ
	if bT == 0 {
		goto aw
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < i9 {
		goto aw
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = ja
	if ja != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
aw:
	if A == 0 {
		goto ax
	}
	jb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jb {
		goto ax
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = jc
	if jc != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ax:
	if z == 0 {
		goto ay
	}
	jd = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < jd {
		goto ay
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = je
	if je != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ay:
	az = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bV = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bV == 0 {
		goto bK
	}
	nb = *(*int32)(unsafe.Add(a, uint32(bV)+20))
	if nb == az {
		goto bK
	}
	nc = m.Env.PyException_SetTraceback(m, bV, az)
	a = m.M
bK:
	bW = *(*int32)(unsafe.Add(a, uint32(ax)+88))
	*(*int32)(unsafe.Add(a, uint32(ax)+88)) = bV
	if bW == 0 {
		goto az
	}
	jf = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < jf {
		goto az
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = jg
	if jg != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
az:
	if bU == 0 {
		goto aA
	}
	jh = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < jh {
		goto aA
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = ji
	if ji != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
aA:
	if az == 0 {
		goto aB
	}
	jj = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < jj {
		goto aB
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = jk
	if jk != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aB:
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cU
	jA = cU
	jB = bQ
	jC = a8
	goto cd
bL:
	m.Env.X_Py_Dealloc(m, i7)
	a = m.M
	a8 = i6
	goto h
d1:
	iP = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[41])))
	cR = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[52])))
	m5 = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	a6 = m.Env.X_PyDict_GetItem_KnownHash(m, m4, cR, m5)
	a = m.M
	if a6 == 0 {
		goto d5
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < iQ {
		B = a6
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = iQ + 1
	B = a6
bM:
	m9 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	na = m.G43
	if m9 == na {
		goto d6
	}
	ay = 0
	a7 = B
	iX = b + 4
	iY = -2147483647
d7:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = ay
	iZ = 0
	bS = Fn4697(m, a7, iX, iY, iZ)
	a = m.M
	if ay == iZ {
		goto aC
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < i0 {
		goto aC
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = i1
	if i1 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aC:
	i2 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < i2 {
		goto bN
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = i3
	if i3 != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bN:
	if bS != 0 {
		goto d8
	}
	aA = 0
	aB = 273
	goto c
d2:
	mZ = m.G5
	m0 = m.Env.PyObject_SetAttr(m, l0, iH, mZ)
	a = m.M
	iJ = m0
	goto d3
d4:
	m1 = m.G5
	iL = *(*int32)(unsafe.Add(a, uint32(m1)))
	if 1073741823 < iL {
		goto d9
	}
	m2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(m2))) = iL + 1
d9:
	iM = *(*int32)(unsafe.Add(a, uint32(l0)))
	m3 = m.G5
	if 1073741823 < iM {
		a8 = m3
		goto h
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = iN
	iO = m.G5
	if iN == 0 {
		i6 = iO
		i7 = l0
		goto bL
	}
	a8 = iO
	goto h
d5:
	iR = m.Env.PyErr_Occurred(m)
	a = m.M
	if iR == 0 {
		goto bO
	}
	m6 = m.G11
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	m8 = m.Env.PyErr_GivenExceptionMatches(m, iR, m7)
	a = m.M
	if m8 != 0 {
		goto ea
	}
	aA = a5
	aB = 273
	goto c
bO:
	iS = Fn4712(m, cR)
	a = m.M
	if iS != 0 {
		B = iS
		goto bM
	}
	aA = a5
	aB = 273
	goto c
ea:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bO
d6:
	cS = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(B)+12))
	iT = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < iT {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = iT + 1
eb:
	iU = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < iU {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = iU + 1
ec:
	iV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < iV {
		goto bP
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = iW
	if iW != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bP:
	ay = cT
	a7 = cS
	iX = b
	iY = 2
	goto d7
d8:
	i4 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if !(i4 <= 1073741823) {
		a8 = l0
		goto h
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = i5
	if i5 != 0 {
		a8 = l0
		goto h
	}
	i6 = l0
	i7 = bS
	goto bL
ce:
	jT = *(*int32)(unsafe.Add(a, uint32(b6)))
	if !(jT <= 1073741823) {
		R = K
		S = H
		T = I
		U = jP
		V = jQ
		W = jR
		X = jS
		Y = J
		goto b
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = jU
	jV = b + 24
	jW = b + 28
	jX = b + 32
	jY = b + 36
	if jU != 0 {
		goto ch
	}
	jZ = K
	j0 = H
	j1 = I
	j2 = jV
	j3 = jW
	j4 = jX
	j5 = jY
	j6 = J
	j7 = b6
	goto aM
}
func Fn7685(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn7482(m, l0)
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
	Fn7662(m)
	a = m.M
	Fn7465(m, jV+22909, bb, jV+1473)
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
	oC = Fn7469(m)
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
	kL = m.G21
	if er == kL {
		goto bN
	}
	kM = m.G20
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
	kI = m.G22
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	kK = Fn7464(m, ej, kJ)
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
	kG = m.G20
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
	kf = m.G31
	if aA == kf {
		goto aq
	}
	kg = m.G30
	if aA == kg {
		goto aq
	}
	kh = m.G5
	if aA != kh {
		goto bW
	}
aq:
	ki = m.G31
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
	km = m.G30
	dL = *(*int32)(unsafe.Add(a, uint32(km)))
	if 1073741823 < dL {
		goto b0
	}
	kn = m.G30
	*(*int32)(unsafe.Add(a, uint32(kn))) = dL + 1
b0:
	ko = m.G30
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
	kt = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[53])))
	b3 = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[54])))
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
	kz = m.G43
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
	t = Fn7449(m, aE, dX, dY, dZ)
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
	j6 = m.G10
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	m.Env.PyErr_SetString(m, j7, j5+30419)
	a = m.M
	ax = do
	ay = bY
	goto d
b7:
	az = *(*int32)(unsafe.Add(a, uint32(c)+88))
	j8 = m.G31
	if az == j8 {
		goto aw
	}
	j9 = m.G30
	if az == j9 {
		goto aw
	}
	ka = m.G5
	if az != ka {
		goto b8
	}
aw:
	kb = m.G31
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
	kk = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[55])))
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
	kv = m.G11
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	kx = m.Env.PyErr_GivenExceptionMatches(m, dQ, kw)
	a = m.M
	if kx == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ca:
	dR = Fn7466(m, b3)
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
	kB = m.G20
	if d5 == kB {
		goto cd
	}
	kC = m.G21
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
	kR = m.G25
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	kT = m.Env.PyErr_Format(m, kS, kQ+98363, b+112)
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
	eC = 24710
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eB + eC
	kU = m.G25
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	kW = m.Env.PyErr_Format(m, kV, eB+49421, b+128)
	a = m.M
	ci = eA
	cj = d
	ck = j
	cl = ch
	goto F
ci:
	eC = 98896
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
		bS = kX + 24710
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
		bS = kZ + 98896
		ba = eM
		bT = 1
		goto n
	}
	k0 = m.G1
	am = m.T0[aJ].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if am == 0 {
		a9 = T
		bS = k0 + 24710
		ba = eM
		bT = 2
		goto n
	}
	k1 = m.G1
	eN = m.T0[aJ].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if eN == 0 {
		a9 = T
		bS = k1 + 24710
		ba = am
		bT = 3
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = eN
	k2 = m.T0[aJ].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	k3 = Fn7596(m, k2, 4)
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
	ou = m.G43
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
	jp = Fn7449(m, a8, jn, jo, 0)
	a = m.M
	Fn7424(m, dd)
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
	Fn7493(m, l0+16)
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
	ln = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[53])))
	cu = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[56])))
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
	lt = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[55])))
	cv = m.T0[fx].(func(*base.Module, int32) int32)(m, fv)
	a = m.M
	if cv == 0 {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cv
	U = cv
cq:
	lz = *(*int32)(unsafe.Add(a, uint32(U)+4))
	lA = m.G21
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
	lD = m.Env.Py_EnterRecursiveCall(m, lC+15237)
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
	lJ = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[53])))
	cA = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[57])))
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
	lP = m.G43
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
	lR = Fn7449(m, aP, fX, fY, fZ)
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
	k8 = m.G30
	k9 = m.G31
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
	la = m.G31
	if aM == la {
		goto aR
	}
	lb = m.G30
	if aM == lb {
		goto aR
	}
	lc = m.G5
	if aM != lc {
		goto cC
	}
aR:
	ld = m.G31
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
	fk = Fn7637(m, fi, lj, fj)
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
		lg = Fn7617(m, bs, cq)
		a = m.M
		bt = lg
		goto aT
	}
cH:
	lh = Fn7618(m, bs, cq)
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
	lp = m.G11
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	lr = m.Env.PyErr_GivenExceptionMatches(m, ft, lq)
	a = m.M
	if lr == 0 {
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cJ:
	fu = Fn7466(m, cu)
	a = m.M
	if fu == 0 {
		goto ad
	}
	w = fu
	goto aJ
cp:
	cx = Fn7680(m, lt)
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
	lw = m.G10
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	ly = m.Env.PyErr_Format(m, lx, lv+30277, b)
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
	lG = m.G12
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	m.Env.PyErr_SetString(m, lH, lF+46857)
	a = m.M
	goto M
cv:
	fR = m.Env.PyErr_Occurred(m)
	a = m.M
	if fR == 0 {
		goto cK
	}
	lL = m.G11
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	lN = m.Env.PyErr_GivenExceptionMatches(m, fR, lM)
	a = m.M
	if lN == 0 {
		goto aB
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cK:
	fS = Fn7466(m, cA)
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
		lU = Fn7617(m, bw, cD)
		a = m.M
		aQ = lU
		goto aY
	}
cO:
	lV = Fn7618(m, bw, cD)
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
	lW = m.G31
	if aR == lW {
		goto a0
	}
	lX = m.G30
	if aR == lX {
		goto a0
	}
	lY = m.G5
	if aR != lY {
		goto cP
	}
a0:
	lZ = m.G31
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
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[58])))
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
	l8 = m.G21
	if gm == l8 {
		goto cT
	}
	l9 = m.G20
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
	Fn7424(m, mp)
	a = m.M
	mq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bA
	Fn7424(m, mq)
	a = m.M
s:
	gU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = gU
	gV = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[53])))
	cO = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[59])))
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
	mx = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[53])))
	cP = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[60])))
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
	mj = Fn7469(m)
	a = m.M
	if mj != 0 {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gG
	gJ = m.G1
	if V != 0 {
		goto c4
	}
	gK = 24710
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gJ + gK
	mk = m.G25
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	mm = m.Env.PyErr_Format(m, ml, gJ+49421, b+96)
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
	mc = m.G25
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	me = m.Env.PyErr_Format(m, md, mb+98363, b+64)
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
	gw = 24710
da:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gv + gw
	mf = m.G25
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	mh = m.Env.PyErr_Format(m, mg, gv+49421, b+80)
	a = m.M
	gx = 0
	e = gx
	f = gx
	g = aS
	h = cG
	i = d
	goto a
c9:
	gw = 98896
	goto da
c2:
	mn = m.T0[cM].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	mo = Fn7596(m, mn, 2)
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
	gK = 98896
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
	mu = m.G11
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	mw = m.Env.PyErr_GivenExceptionMatches(m, gX, mv)
	a = m.M
	if mw == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dc:
	gY = Fn7466(m, cO)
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
	mz = m.G11
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	mB = m.Env.PyErr_GivenExceptionMatches(m, g1, mA)
	a = m.M
	if mB == 0 {
		goto aC
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dd:
	g2 = Fn7466(m, cP)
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
		mE = Fn7617(m, z, cQ)
		a = m.M
		aY = mE
		goto a9
	}
de:
	mF = Fn7618(m, z, cQ)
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
	mH = m.G43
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
	hh = Fn7449(m, aZ, hd, hf, hg)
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
	mJ = m.G53
	W = Fn7449(m, mJ, b+164, -2147483647, a0)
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
	mM = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[55])))
	hB = m.T0[hA].(func(*base.Module, int32) int32)(m, hy)
	a = m.M
	if hB != 0 {
		bI = hB
		goto bi
	}
	hC = Fn7680(m, mM)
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
	mS = m.G22
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	mU = Fn7464(m, hG, mT)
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
	mV = m.G31
	if a1 == mV {
		goto bk
	}
	mW = m.G30
	if a1 == mW {
		goto bk
	}
	mX = m.G5
	if a1 != mX {
		goto dn
	}
bk:
	mY = m.G31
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
	mP = m.G10
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	mR = m.Env.PyErr_Format(m, mQ, mO+30277, b+48)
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
	og = m.G31
	if a7 == og {
		goto bm
	}
	oh = m.G30
	if a7 == oh {
		goto bm
	}
	oi = m.G5
	if a7 != oi {
		goto dr
	}
bm:
	oj = m.G31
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
	om = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[61])))
	ja = m.Env.PyObject_VectorcallMethod(m, om, b+160, int32(-2147483646), i9)
	a = m.M
	Fn7424(m, bP)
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
	Fn7424(m, oe)
	a = m.M
	goto t
dq:
	mZ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = hO
	Fn7424(m, mZ)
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
	Fn7424(m, m1)
	a = m.M
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cV
	m2 = m.G1
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[62])))
	X = Fn7447(m, m3)
	a = m.M
	if X == cV {
		dh = cV
		goto J
	}
	m4 = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[63])))
	ap = Fn7447(m, m5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ap
	if ap == 0 {
		goto aE
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aq = Fn7619(m, ap, m6)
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
	Y = Fn7619(m, X, aq)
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
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = hY + 20833
		m8 = m.G4
		m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
		na = m.Env.PyErr_Format(m, m9, hY+98539, b+16)
		a = m.M
		dh = cW
		goto J
	}
	nb = m.G1
	nc = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[64])))
	l = Fn7450(m, Y, nc, b+224, b+220)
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
	nf = Fn7451(m, l, nd, b+228, b+232, b+236, ne)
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
	ni = m.G36
	nj = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[65])))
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
	nt = m.G36
	nu = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[65])))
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
	nE = m.G36
	nF = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[65])))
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
	K = Fn7637(m, il, aa, 0)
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
	np = m.G35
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
	nl = m.G36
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
	nA = m.G35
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
	nw = m.G36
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
	nL = m.G35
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
	nH = m.G36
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
	nR = m.G36
	nS = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[65])))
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
	iO = Fn7637(m, n6, ab, 1)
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
	n3 = m.G10
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	n5 = m.Env.PyErr_Format(m, n4, n2+67404, b+32)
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
	nY = m.G35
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
	nU = m.G36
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
	Fn7424(m, on)
	a = m.M
	oo = m.G1
	op = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[66])))
	C = Fn7447(m, op)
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
	or = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[60])))
	at = Fn7447(m, or)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = at
	if at == 0 {
		jx = C
		jy = 817
		goto aD
	}
	os = *(*int32)(unsafe.Add(a, uint32(c)+84))
	au = Fn7619(m, at, os)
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
	oE = m.G25
	oF = *(*int32)(unsafe.Add(a, uint32(oE)))
	oG = m.Env.PyErr_Format(m, oF, oD+49421, b+144)
	a = m.M
	e = ba
	f = dk
	g = jI
	h = a9
	i = d
	goto a
}
func Fn8808(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	pC = *(*int64)(unsafe.Add(a, uint32(fG)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = pC
	pD = *(*int64)(unsafe.Add(a, uint32(fG)+uint32(_consts[68])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cA + 23847
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cA + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cA + 24710
	mi = m.G10
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	mk = m.Env.PyErr_Format(m, mj, cA+98279, b+48)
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
	Fn8725(m, md+23825, 337, md+801)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dQ + 23847
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dQ + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dQ + 24710
	pz = m.G10
	pA = *(*int32)(unsafe.Add(a, uint32(pz)))
	pB = m.Env.PyErr_Format(m, pA, dQ+98279, b+80)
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
	fR = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[69])))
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
	Fn8725(m, lw+23825, aO, lw+801)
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
	mm = Fn8772(m, l3, fH, b+112, b+128, l2, cz, ml+23847)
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
	mh = Fn8772(m, l3, fH, b+112, b+128, l2, cz, mg+23847)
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
	mw = m.G31
	if B == mw {
		goto au
	}
	mx = m.G30
	if B == mx {
		goto au
	}
	my = m.G5
	if B != my {
		goto b4
	}
au:
	mz = m.G31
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
	d4 = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[70])))
	fX = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < fX {
		g = d4
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(d4))) = fX + 1
	mB = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[70])))
	g = mC
aw:
	fY = m.G1
	mD = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[71])))
	d5 = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[72])))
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
	mJ = m.G43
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
	x = Fn8752(m, bf, f6, f7)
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
	mL = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[73])))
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
	mF = m.G11
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	mH = m.Env.PyErr_GivenExceptionMatches(m, f0, mG)
	a = m.M
	if mH == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cc:
	f1 = Fn8727(m, d5)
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
	mM = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[71])))
	d9 = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[74])))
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
	gj = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[75])))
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
	mO = m.G11
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	mQ = m.Env.PyErr_GivenExceptionMatches(m, gh, mP)
	a = m.M
	if mQ == 0 {
		goto aA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cj:
	gi = Fn8727(m, d9)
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
	mW = m.G43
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
	ah = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[76])))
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
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[77])))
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
	m0 = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[71])))
	ed = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[78])))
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
	m6 = m.G36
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
	m2 = m.G11
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	m4 = m.Env.PyErr_GivenExceptionMatches(m, gL, m3)
	a = m.M
	if m4 != 0 {
		goto cy
	}
	al = 0
	goto j
aO:
	gM = Fn8727(m, ed)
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
	nh = m.G41
	g2 = m.T0[g1].(func(*base.Module, int32, int32) int32)(m, t, u)
	a = m.M
	if nh != g2 {
		F = g2
		goto b
	}
	ni = m.G41
	g3 = *(*int32)(unsafe.Add(a, uint32(ni)))
	if 1073741823 < g3 {
		goto r
	}
	nj = m.G41
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(nj))) = g4
	if g4 != 0 {
		goto r
	}
	nk = m.G41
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
	nq = m.G10
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	ns = m.Env.PyErr_Format(m, nr, np+98679, b+32)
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
	nd = m.G35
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
	nb = m.G36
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
	Fn8809(m)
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
	pw = m.G10
	px = *(*int32)(unsafe.Add(a, uint32(pw)))
	py = m.Env.PyErr_Format(m, px, pv+30277, b)
	a = m.M
	goto cE
cD:
	cD = Fn8810(m, a4, q)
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
	nv = m.G20
	if he == nv {
		goto cG
	}
	nw = m.G21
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
	nz = m.G20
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
	nV = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[71])))
	ex = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[79])))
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
	h7 = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[80])))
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
	pr = m.G10
	ps = *(*int32)(unsafe.Add(a, uint32(pr)))
	pt = m.Env.PyErr_Format(m, ps, pq+30277, b+16)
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
	nF = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[79])))
	V = Fn8720(m, nF)
	a = m.M
	if V == 0 {
		goto a6
	}
	nG = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[80])))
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
	nB = m.G22
	nC = *(*int32)(unsafe.Add(a, uint32(nB)))
	nD = Fn8792(m, ho, nC)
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
	nL = m.G43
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
	bk = Fn8752(m, bj, hA, hz)
	a = m.M
	Fn8710(m, eo)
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
	Fn8710(m, v)
	a = m.M
	hD = 394
	nM = m.G1
	nN = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[72])))
	W = Fn8720(m, nN)
	a = m.M
	if W == 0 {
		ev = hD
		ew = r
		goto a9
	}
	nO = *(*int32)(unsafe.Add(a, uint32(W)+4))
	nP = m.G43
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
	bm = Fn8752(m, bl, hJ, hI)
	a = m.M
	Fn8710(m, er)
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
	nR = m.G43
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
	a5 = Fn8752(m, ai, cH, cG)
	a = m.M
	Fn8710(m, bp)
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
	nS = Fn8811(m, i, a5)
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
	nX = m.G11
	nY = *(*int32)(unsafe.Add(a, uint32(nX)))
	nZ = m.Env.PyErr_GivenExceptionMatches(m, h5, nY)
	a = m.M
	if nZ == 0 {
		goto aR
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dc:
	h6 = Fn8727(m, ex)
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
	n5 = m.G43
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
	o = Fn8752(m, br, ii, ih)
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
	n6 = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[71])))
	eA = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[72])))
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
	oc = m.G43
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
	bu = Fn8752(m, bt, iA, iz)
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
	n8 = m.G11
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)))
	oa = m.Env.PyErr_GivenExceptionMatches(m, it, n9)
	a = m.M
	if oa == 0 {
		goto aU
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dn:
	iu = Fn8727(m, eA)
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
	oe = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[81])))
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
	of = m.G35
	if bv != of {
		goto dq
	}
	iN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	og = m.G35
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
	oN = m.G31
	if O == oN {
		goto bp
	}
	oO = m.G30
	if O == oO {
		goto bp
	}
	oP = m.G5
	if O != oP {
		goto dy
	}
bp:
	oQ = m.G31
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
	oo = m.G36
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
	op = m.G36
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
	oh = m.G36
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
	oj = m.G31
	if L == oj {
		goto bq
	}
	ok = m.G30
	if L == ok {
		goto bq
	}
	ol = m.G5
	if L != ol {
		goto dJ
	}
bq:
	om = m.G31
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
	oz = m.G17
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
	oB = m.G17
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
	os = m.G35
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
	ou = m.G31
	if N == ou {
		goto br
	}
	ov = m.G30
	if N == ov {
		goto br
	}
	ow = m.G5
	if N != ow {
		goto dR
	}
br:
	ox = m.G31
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
	oD = m.G37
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
	oE = m.G37
	if i4 != oE {
		goto dU
	}
	oF = Fn8812(m, c, e)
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
	oK = Fn8814(m, c, e)
	a = m.M
	P = oK
	goto d
dU:
	oG = m.G38
	if i4 != oG {
		goto g
	}
	oH = Fn8813(m, c, e)
	a = m.M
	P = oH
	goto d
dV:
	oL = m.G37
	if i5 != oL {
		goto g
	}
	oM = Fn8815(m, c, e)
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
	oX = Fn8816(m, j)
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
	o2 = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[71])))
	eN = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[79])))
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
	jj = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[80])))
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
	o4 = m.G11
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)))
	o6 = m.Env.PyErr_GivenExceptionMatches(m, jh, o5)
	a = m.M
	if o6 == 0 {
		goto aW
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d1:
	ji = Fn8727(m, eN)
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
	pc = m.G43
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
	bC = Fn8752(m, bB, jt, js)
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
	pd = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[71])))
	eQ = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[72])))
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
	pj = m.G43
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
	cN = Fn8752(m, bE, jK, jJ)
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
	pf = m.G11
	pg = *(*int32)(unsafe.Add(a, uint32(pf)))
	ph = m.Env.PyErr_GivenExceptionMatches(m, jD, pg)
	a = m.M
	if ph == 0 {
		goto aY
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eb:
	jE = Fn8727(m, eQ)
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
	pl = m.G43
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
	T = Fn8752(m, aj, cP, cO)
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
		Fn8809(m)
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
	cR = Fn8810(m, ba, q)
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
func Fn9078(m *base.Module, l0 int32) int32 {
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
	cs = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[82])))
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
	*(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[82]))) = l0
	bu = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[83]))) = bu
	bQ = 0
	if bu != 0 {
		goto aT
	}
	e = bQ
	f = 1
a:
	pa = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[82])))
	if ik == 0 {
		goto aU
	}
	pb = m.G1
	pc = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[83])))
	if e^1|base.B2i32(pc == 0) != 0 {
		bP = ik
		goto aV
	}
	cq = m.G1
	Fn9098(m, cq+32400, f, cq+1671)
	a = m.M
	il = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[82])))
	if il == 0 {
		goto f
	}
	bP = il
aV:
	pd = m.G1
	*(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[82]))) = 0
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
	pj = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[82])))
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
	m.Env.PyErr_SetString(m, it, ir+96012)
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
	cx = m.Env.PyImport_AddModuleRef(m, cw+20492)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[84]))) = cx
	if cx == 0 {
		e = bQ
		f = 1
		goto a
	}
	cy = m.G1
	cz = m.Env.PyImport_AddModuleRef(m, cy+64981)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[85]))) = cz
	if cz == 0 {
		e = bQ
		f = 1
		goto a
	}
	cA = 0
	bR = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[82])))
	iv = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[84])))
	iw = m.Env.PyObject_SetAttrString(m, iu, bR+83040, iv)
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
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bT + 32405
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bT + 50801
	cC = d + 48
	iy = m.Env.PyOS_snprintf(m, cC, int32(200), bT+74492, d+cB)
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
	*(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[86]))) = cF
	if cF == 0 {
		e = cE
		f = 1
		goto a
	}
	cG = 0
	cH = m.G1
	cI = m.Env.PyBytes_FromStringAndSize(m, cH+98896, cG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[87]))) = cI
	if cI == 0 {
		e = cG
		f = 1
		goto a
	}
	cJ = 0
	cK = m.G1
	cL = m.Env.PyUnicode_FromStringAndSize(m, cK+98896, cJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[88]))) = cL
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
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(iB+561824+bW))))
	an = cN
	bv = iC | 65280
	ae = bW + 1
a1:
	if bv&1 == 0 {
		goto a2
	}
	iD = m.G1
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(iD+561824+ae))))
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
	iJ = int32(*(*uint16)(unsafe.Add(a, uint32(iI+560880+bz))))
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
	cQ = iF + 561824 + ae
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
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(iG+561824+ae+2))))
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
	m.Env.PyErr_SetString(m, o9, o7+73750)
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
	iM = int32(*(*uint16)(unsafe.Add(a, uint32(cY+561728+bC+84))))
	cZ = iM & 511
	c0 = m.Env.PyBytes_FromStringAndSize(m, aT+b4, cZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cY+847252+bC+1160))) = c0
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
	*(*int32)(unsafe.Add(a, uint32(iL+847252+bz+232))) = bB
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
	iO = *(*int32)(unsafe.Add(a, uint32(iN+847252+b7)))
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
	*(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[89]))) = c8
	if c8 == bD {
		e = bD
		f = c6
		goto a
	}
	c9 = 1
	iR = m.G1
	da = m.Env.PyLong_FromLong(m, c9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[90]))) = da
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
	aV = m.Env.PyUnicode_FromStringAndSize(m, iS+89535, int32(9))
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
	*(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[91]))) = de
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
	dk = Fn9079(m, 0, dj+754752, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[92]))) = dk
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
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[92])))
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
	*(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[91]))) = dh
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
	i2 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[92])))
	do = Fn9079(m, i2, b8+754840, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[93]))) = do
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
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[94])))
	if i5 == 0 {
		goto bl
	}
	b9 = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[82])))
	i7 = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[95])))
	i8 = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[96])))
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
	jb = m.Env.PyDict_GetItemString(m, ca, ja+32405)
	a = m.M
	if jb != 0 {
		goto bm
	}
	dp = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[82])))
	jd = m.Env.PyDict_SetItemString(m, ca, dp+32405, jc)
	a = m.M
	if jd < 0 {
		goto d
	}
bm:
	je = Fn9080(m)
	a = m.M
	if je < 0 {
		goto d
	}
	jf = Fn9081(m)
	a = m.M
	if jf < 0 {
		goto d
	}
	jg = Fn9082(m)
	a = m.M
	if jg < 0 {
		goto d
	}
	jh = Fn9083(m)
	a = m.M
	if jh < 0 {
		goto d
	}
	ji = Fn9084(m)
	a = m.M
	if ji < 0 {
		goto d
	}
	jj = Fn9085(m)
	a = m.M
	if jj < 0 {
		goto d
	}
	dq = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = jk
	jl = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = jl
	ao = 1
	ap = Fn9086(m, d+48, 2)
	a = m.M
	if ap == 0 {
		e = ao
		f = 22
		goto a
	}
	dr = 0
	ds = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[83])))
	jn = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[99])))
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
	jq = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[100])))
	aq = Fn9087(m, jq, bE, bE)
	a = m.M
	if aq == 0 {
		e = ao
		f = 24
		goto a
	}
	dv = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[83])))
	js = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[100])))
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
	ju = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ju
	jv = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[102])))
	af = Fn9087(m, jv, d+48, 1)
	a = m.M
	if af == 0 {
		e = 1
		f = 26
		goto a
	}
	dz = 26
	jw = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[101])))
	ar = Fn9088(m, af, dA)
	a = m.M
	if ar == 0 {
		z = dz
		A = af
		B = bE
		goto e
	}
	dB = 0
	jx = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[83])))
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
	jA = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = jA
	jB = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[104])))
	ag = Fn9087(m, jB, d+48, 1)
	a = m.M
	if ag == 0 {
		e = 1
		f = 27
		goto a
	}
	dH = 27
	jC = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[103])))
	as = Fn9088(m, ag, dI)
	a = m.M
	if as == 0 {
		bI = dH
		bJ = ag
		goto i
	}
	dJ = 0
	jD = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[83])))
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
	jG = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = jG
	jH = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[106])))
	ah = Fn9087(m, jH, d+48, 1)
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
	dQ = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[105])))
	at = Fn9088(m, ah, dQ)
	a = m.M
	if at == 0 {
		bI = dP
		bJ = ah
		goto i
	}
	dR = 0
	jJ = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[83])))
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
	jM = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = jM
	jN = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[108])))
	ai = Fn9087(m, jN, d+48, 1)
	a = m.M
	if ai == 0 {
		e = 1
		f = 29
		goto a
	}
	dX = 29
	jO = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[107])))
	au = Fn9088(m, ai, dY)
	a = m.M
	if au == 0 {
		bI = dX
		bJ = ai
		goto i
	}
	dZ = 0
	jP = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[83])))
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
	jT = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[100])))
	E = Fn9089(m, jT)
	a = m.M
	if E == 0 {
		goto J
	}
	jU = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[109])))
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
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = jZ
	aw = Fn9090(m, av, d+52, -2147483647)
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
	j0 = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[83])))
	j1 = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[111])))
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
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[100])))
	F = Fn9089(m, j4)
	a = m.M
	if F == 0 {
		goto N
	}
	j5 = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[109])))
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
	ka = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = ka
	ay = Fn9090(m, ax, d+52, -2147483647)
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
	kb = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[83])))
	kc = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[113])))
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
	kf = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[100])))
	G = Fn9089(m, kf)
	a = m.M
	if G == 0 {
		goto R
	}
	kg = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[109])))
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
	kl = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = kl
	aA = Fn9090(m, az, d+52, -2147483647)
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
	km = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[83])))
	kn = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[115])))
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
	kq = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[100])))
	H = Fn9089(m, kq)
	a = m.M
	if H == 0 {
		goto V
	}
	kr = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[109])))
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
	kw = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = kw
	aC = Fn9090(m, aB, d+52, -2147483647)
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
	kx = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[83])))
	ky = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[116])))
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
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[100])))
	I = Fn9089(m, kB)
	a = m.M
	if I == 0 {
		goto Z
	}
	kC = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[109])))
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
	kH = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = kH
	aE = Fn9090(m, aD, d+52, -2147483647)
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
	kI = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[83])))
	kJ = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[118])))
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
	kL = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[83])))
	kM = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[119])))
	kN = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[120])))
	kO = m.Env.PyDict_SetItem(m, kL, kM, kN)
	a = m.M
	if !(0 <= kO) {
		e = 1
		f = 38
		goto a
	}
	cc = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[83])))
	kQ = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[121])))
	kR = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[122])))
	kS = m.Env.PyDict_SetItem(m, kP, kQ, kR)
	a = m.M
	if !(0 <= kS) {
		e = 1
		f = 39
		goto a
	}
	kT = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[100])))
	J = Fn9089(m, kU)
	a = m.M
	if J == 0 {
		goto ad
	}
	kV = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[109])))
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
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = k0
	aG = Fn9090(m, aF, d+52, -2147483647)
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
	k1 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[83])))
	k2 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[124])))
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
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[125])))
	aH = Fn9090(m, k5, d+52, -2147483648)
	a = m.M
	if aH == 0 {
		e = 1
		f = 43
		goto a
	}
	bF = 0
	e4 = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[83])))
	k7 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[126])))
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
	la = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[127])))
	g = Fn9091(m, la)
	a = m.M
	if g == 0 {
		e = 1
		f = 46
		goto a
	}
	aY = 46
	h = Fn9092(m, g)
	a = m.M
	if h == 0 {
		j = aY
		k = g
		l = 0
		n = bF
		goto b
	}
	cd = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[128])))
	lb = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[129])))
	lc = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[130])))
	b = Fn9093(m, h, g, e7, e7, lb, lc)
	a = m.M
	if b == 0 {
		j = aY
		k = g
		l = h
		n = bF
		goto b
	}
	ld = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[127])))
	if g == e8 {
		goto bL
	}
	e9 = 0
	le = m.G1
	lf = m.Env.PyDict_SetItemString(m, b, le+83216, e8)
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
	lg = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[131])))
	lh = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[129])))
	li = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[83])))
	lj = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[132])))
	K = Fn9094(m, aZ+754432, lg, fa, lh, li, lj)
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
	fb = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[133])))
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
	lq = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[134])))
	lr = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[129])))
	ls = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[83])))
	lt = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[135])))
	L = Fn9094(m, a0+754448, lq, fg, lr, ls, lt)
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
	fh = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[136])))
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
	lA = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[137])))
	lB = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[129])))
	lC = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[83])))
	lD = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[138])))
	N = Fn9094(m, a1+754464, lA, fm, lB, lC, lD)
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
	fn = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[139])))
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
	lK = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[140])))
	lL = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[129])))
	lM = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[83])))
	lN = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[141])))
	O = Fn9094(m, a2+754480, lK, fs, lL, lM, lN)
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
	ft = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[142])))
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
	lU = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[143])))
	lV = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[129])))
	lW = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[83])))
	lX = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[144])))
	P = Fn9094(m, a3+754496, lU, fy, lV, lW, lX)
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
	fz = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[145])))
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
	l5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[146])))
	l6 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[129])))
	l7 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[83])))
	l8 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[147])))
	Q = Fn9094(m, a4+754512, l5, fE, l6, l7, l8)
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
	fF = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[148])))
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
	mf = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[149])))
	mg = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[129])))
	mh = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[83])))
	mi = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[150])))
	R = Fn9094(m, a5+754528, mf, fK, mg, mh, mi)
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
	fL = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[151])))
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
	mp = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[152])))
	mq = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[129])))
	mr = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[83])))
	ms = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[153])))
	S = Fn9094(m, a6+754544, mp, fQ, mq, mr, ms)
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
	fR = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[154])))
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
	mz = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[155])))
	mA = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[129])))
	mB = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[83])))
	mC = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[156])))
	T = Fn9094(m, a7+754560, mz, fW, mA, mB, mC)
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
	fX = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[157])))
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
	mJ = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[158])))
	mK = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[129])))
	mL = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[83])))
	mM = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[159])))
	U = Fn9094(m, a8+754576, mJ, f2, mK, mL, mM)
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
	f3 = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[160])))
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
	mU = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[128])))
	aj = Fn9095(m, h, mU, g, b)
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
	mW = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[83])))
	mX = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[128])))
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
	mZ = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[86])))
	gj = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[97])))
	m0 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[129])))
	m1 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[161])))
	c = Fn9093(m, gi, mZ, gj, gj, m0, m1)
	a = m.M
	if c == 0 {
		e = 1
		f = 136
		goto a
	}
	gk = 139
	a9 = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[162])))
	gl = 0
	m3 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[129])))
	m4 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[83])))
	m5 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[163])))
	y = Fn9094(m, a9+754592, m2, gl, m3, m4, m5)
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
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[164])))
	gm = m.Env.PyObject_CallObject(m, m8, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+56)) = gm
	if gm == bH {
		cn = bH
		goto n
	}
	m9 = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[103])))
	gn = Fn9089(m, na)
	a = m.M
	if gn == 0 {
		cn = bH
		goto n
	}
	nb = *(*int32)(unsafe.Add(a, uint32(y)+56))
	*(*int32)(unsafe.Add(a, uint32(nb)+8)) = gn
	nc = m.G2
	*(*int32)(unsafe.Add(a, uint32(y)+72)) = nc + 5148
	nd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ne = m.G9
	nf = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[133])))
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
	ni = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[165])))
	nj = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[129])))
	nk = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[83])))
	nl = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[166])))
	V = Fn9094(m, ba+754608, ni, ce, nj, nk, nl)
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
	gv = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[167])))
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
	ns = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[168])))
	nt = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[129])))
	nu = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[83])))
	nv = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[169])))
	W = Fn9094(m, bb+754624, ns, cf, nt, nu, nv)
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
	gB = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[170])))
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
	nC = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[171])))
	nD = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[129])))
	nE = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[83])))
	nF = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[172])))
	X = Fn9094(m, bc+754640, nC, cg, nD, nE, nF)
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
	gH = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[173])))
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
	nM = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[174])))
	nN = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[129])))
	nO = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[83])))
	nP = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[175])))
	Y = Fn9094(m, bd+754656, nM, ch, nN, nO, nP)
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
	gN = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[142])))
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
	nW = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[176])))
	nX = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[129])))
	nY = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[83])))
	nZ = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[177])))
	Z = Fn9094(m, be+754672, nW, ci, nX, nY, nZ)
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
	gT = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[178])))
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
	n6 = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[179])))
	n7 = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[129])))
	n8 = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[83])))
	n9 = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[180])))
	aa = Fn9094(m, bf+754688, n6, cj, n7, n8, n9)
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
	gZ = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[181])))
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
	og = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[182])))
	oh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[129])))
	oi = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[83])))
	oj = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[183])))
	ab = Fn9094(m, bg+754704, og, ck, oh, oi, oj)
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
	g5 = *(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[184])))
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
	oq = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[185])))
	or = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[129])))
	os = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[83])))
	ot = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[186])))
	ac = Fn9094(m, bh+754720, oq, cl, or, os, ot)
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
	hb = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[187])))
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
	oA = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[86])))
	oB = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[97])))
	hh = 136
	oC = m.G8
	ak = Fn9095(m, oC, oB, oA, c)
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
	oE = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[83])))
	oF = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[97])))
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
	oI = *(*int32)(unsafe.Add(a, uint32(oH)+uint32(_consts[97])))
	aI = Fn9089(m, oI)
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
	u = Fn9091(m, t)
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
	x = Fn9092(m, u)
	a = m.M
	if x == 0 {
		hY = 532
		hZ = t
		h0 = u
		goto by
	}
	bi = 532
	cm = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[98])))
	oJ = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[129])))
	oK = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[188])))
	v = Fn9093(m, x, u, hw, hw, oJ, oK)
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
	oM = m.Env.PyDict_SetItemString(m, v, oL+83216, t)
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
	oN = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[189])))
	oO = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[129])))
	oP = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[83])))
	oQ = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[190])))
	D = Fn9094(m, bj+754736, oN, hB, oO, oP, oQ)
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
	hC = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[170])))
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
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[98])))
	ad = Fn9095(m, x, oZ, u, v)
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
	Fn9097(m, C, ad)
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
	o1 = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[83])))
	o2 = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[98])))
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
	o4 = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[83])))
	o5 = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[191])))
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
	m.Env.PyErr_SetString(m, ph, pf+32400)
	a = m.M
	goto f
aW:
	io = 0
	goto aX
}
