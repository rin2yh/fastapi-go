//go:build !arm64 && !amd64

package p33

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p32"
	"unsafe"
)

func Fn697(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = a2 + 47120
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a2 + 30434
	kN = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto bP
	}
	eq = a2 + 6331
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
	kQ = m.Env.PyErr_Format(m, kP, a2+123345, b)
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
	Fn388(m, kA+47101, 2019, kA+2422)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cD + 47120
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cD + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cD + 30434
	oh = m.G10
	oi = *(*int32)(unsafe.Add(a, uint32(oh)))
	oj = m.Env.PyErr_Format(m, oi, cD+123345, b+32)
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
	d = Fn399(m, a4, eD, eE)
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
	kF = Fn524(m, l3, l1+l2<<2, b+64, cO, b+96, l2, cJ, kE+47120, cO)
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
	eq = a2 + 7301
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
	Fn388(m, j0+47101, w, j0+2422)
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
	ey = Fn410(m, cV)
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
	e = Fn399(m, a6, eV, eW)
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
	eQ = Fn410(m, cY)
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
	ff = Fn399(m, a8, fc, fd)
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
	e7 = Fn410(m, c1)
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
	iW = Fn546(m, h, iU, 2)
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
	je = Fn546(m, k, n0, 2)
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
	bu = Fn382(m, nW)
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
	bt = Fn382(m, nS)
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
	fH = Fn423(m, lK)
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
	gf = Fn400(m, d, mc)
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
	ba = Fn382(m, l8)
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
	bb = Fn382(m, me)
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
	bc = Fn382(m, mm)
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
	gG = Fn574(m, aj, ak)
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
	bd = Fn382(m, mw)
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
	be = Fn382(m, mI)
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
	T = Fn382(m, m7)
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
	m3 = Fn596(m, O)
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
	z = Fn399(m, bh, hy, hz)
	a = m.M
	Fn368(m, dk)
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
	U = Fn382(m, nd)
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
	l = Fn399(m, bj, hM, hN)
	a = m.M
	Fn368(m, do)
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
	aC = Fn572(m, Y, aB, h1)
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
	ao = Fn399(m, nw, b+68, -2147483647)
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
	nC = Fn440(m, iq, nB)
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
	Fn368(m, im)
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
	V = Fn382(m, nI)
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
	iJ = Fn399(m, bk, iH, iI)
	a = m.M
	Fn368(m, dx)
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
	bv = Fn382(m, n2)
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
func Fn736(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var lt, b, e7, lu, e8, lv, d1, lw, cm, e9, fa, lx, ly, lz, fb, ah int32
	var lA, lB, d2, d3, fc, fd, fe, ff, fg, cn, fh, bk, fi, dw, fj, fk int32
	var fl, fm, lC, fn, lD, fo, lE, c, fp, lF, aX, fq, lG, lH, d, fr int32
	var fs, ft, fu, fv, lI, lJ, lK, lL, fw, fx, d4, fy, lM, fz, fA, fB int32
	var dx, lN, lO, Y, fC, fD, lP, fE, fF, lQ, lR, lS, fG, lT, fH, lU int32
	var co, fI, fJ, fK, lV, d5, lW, dy, fL, fM, lX, lY, lZ, d6, fN, l2 int32
	var l3, l4, l5, fO, fP, fQ, fR, l6, l7, fS, fT, d7, l8, l9, bl, fU int32
	var ma, mb, fV, fW, fX, fY, mc, md, ak, me, mf, d8, d9, fZ, f0, f1 int32
	var f2, ea, cp, f3, f4, f5, f6, f7, l, mg, f8, mh, f9, mi, mj, e int32
	var ga, dz, mk, ml, f, aY, mm, gb, mn, gc, mo, mp, aZ, eb, mq, mr int32
	var gd, ge, gf, ms, gg, mt, gh, mu, mv, a0, dA, mw, mx, bm, gi, gj int32
	var gk, my, mz, Z, gl, gm, mA, mB, gn, gp, gq, mC, dB, ec, gr, al int32
	var gs, gt, gu, bn, gv, gw, gx, mD, mE, ac, mF, gy, mG, gz, mH, mI int32
	var a1, gA, gB, ed, mJ, mK, cq, gC, gD, mL, mM, ee, ef, gE, gF, gG int32
	var gH, eg, gI, gJ, cr, gK, mN, mO, dC, gL, gM, gN, gO, gP, gQ, w int32
	var mP, gR, mQ, gS, mR, mS, a2, mT, mU, gT, gU, gV, gW, eh, mV, mW int32
	var bo, bp, gX, gY, ei, mX, mY, bq, gZ, g0, g1, mZ, m0, aa, g2, g3 int32
	var m1, m2, g4, g5, g6, m3, dD, ej, g7, am, g8, g9, ha, br, hb, hc int32
	var hd, m4, m5, ad, he, ek, m6, m7, bs, cs, hf, m8, m9, ct, hg, hh int32
	var na, nb, el, em, hi, hj, hk, hl, en, hm, cu, hn, ho, nc, nd, dE int32
	var hp, hq, hr, hs, ht, hu, x, ne, hv, nf, hw, ng, nh, a3, ni, nj int32
	var hx, hy, hz, hA, bt, hB, hC, hD, nk, nl, ab, hE, nm, nn, bu, no int32
	var np, bv, hF, hG, nq, nr, bw, hH, hI, ns, nt, bx, hJ, hK, cv, nu int32
	var nv, eo, ep, hL, hM, hN, hO, eq, hP, hQ, cw, nw, nx, dF, hR, hS int32
	var hT, hU, hV, hW, hX, hY, y, ny, hZ, nz, h0, nA, nB, a4, nC, nD int32
	var h1, h2, h3, by, nE, nF, bz, h4, h5, h6, h7, h8, h9, nG, nH, N int32
	var ia, nI, nJ, bA, nK, nL, a5, ib, ic, id, bB, ie, nM, nN, cx, ig int32
	var ih, nO, nP, er, es, ii, ij, ik, il, et, im, in, cy, nQ, nR, dG int32
	var io, ip, iq, ir, is, it, iu, iv, z, iw, nS, nT, an, nU, nV, eu int32
	var ev, ix, iy, iz, iA, cz, ew, iB, iC, g, iD, iE, ex, nW, iF, nX int32
	var iG, nY, nZ, ae, cA, n0, iH, n1, iI, n2, n3, k, bC, n4, iJ, n5 int32
	var iK, n6, n7, a6, iL, n8, n9, iM, iN, iO, iP, dH, iQ, iR, i, oa int32
	var ey, iS, ob, oc, ez, od, oe, iT, eA, iU, eB, j, ai, ao, ap, cB int32
	var of, og, eC, eD, iV, iW, iX, iY, eE, iZ, i0, cC, n, i1, i2, i3 int32
	var i4, cD, i5, i6, oh, oi, i7, i8, dI, i9, oj, ja, eF, jb, jc, cE int32
	var ok, ol, om, on, jd, je, oo, op, oq, dJ, jf, eG, jg, jh, eH, ji int32
	var cF, cG, jj, jk, O, jl, jm, or, eI, a7, cH, os, ot, jn, jo, jp int32
	var jq, jr, p, h, ou, ov, js, jt, a8, ju, jv, jw, bD, bE, jx, jy int32
	var ow, ox, bF, jz, jA, oy, oz, oA, bG, jB, jC, oB, oC, bH, jD, jE int32
	var af, jF, jG, oD, oE, oF, oG, jH, jI, jJ, jK, oH, oI, eJ, jL, jM int32
	var oJ, oK, jN, jO, oL, oM, aj, oN, oO, jP, jQ, jR, q, r, s, t int32
	var u, jS, cI, jT, P, bI, oP, oQ, eK, eL, jU, jV, jW, jX, eM, jY int32
	var cJ, jZ, oR, oS, dK, j0, j1, j2, j3, j4, j5, cK, cL, cM, cN, cO int32
	var cP, cQ, dL, dM, dN, j6, j7, j8, oT, j9, ka, oU, oV, oW, dO, dP int32
	var dQ, bJ, dR, dS, kb, kc, kd, ke, kf, kg, eN, kh, ki, kj, kk, kl int32
	var bK, km, dT, bL, o, Q, R, S, T, U, V, kn, eO, oX, oY, v int32
	var ko, kp, kq, oZ, o0, cR, kr, o1, o2, ks, bM, kt, ku, kv, o3, o4 int32
	var bN, kw, kx, o5, ky, o6, kz, o7, o8, kA, kB, kC, kD, bO, bP, bQ int32
	var bR, bS, W, X, bT, eP, eQ, eR, eS, eT, eU, kE, kF, aq, kG, ar int32
	var kH, kI, kJ, dU, dV, dW, bU, dX, dY, dZ, d0, kK, kL, cS, eV, eW int32
	var eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, as, at, au, av, aw, ax int32
	var ay, az, aA, aB, aC, aD, aE, aF, kM, kN, cT, cU, cV, cW, cX, cY int32
	var cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de int32
	var df, dg, dh, di, kO, kP, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, kQ, kR int32
	var kS, kT, kU, kV, kW, kX, kY, kZ, k0, k1, k2, k3, k4, a9, ba, bb int32
	var bc, bd, be, bf, cj, bg, bh, bi, bj, k5, dj, aG, aH, aI, A, B int32
	var C, D, E, F, G, H, I, J, K, L, k6, aJ, aK, aL, aM, ag int32
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, k7, k8, dk, dl, dm, dn, do int32
	var dp, dq, dr, ds, dt, du, dv, k9, la, lb, lc, ld, le, lf, lg, lh int32
	var li, lj, lk, ll, lm, ln, lo, lp, lq, aW, ck, cl, lr, ls int32
	var o9 float64
	_, _, _ = on, oq, oW
	lt = m.G0
	b = lt - 64
	m.G0 = b
	e7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < e7 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = e7 + 1
bL:
	lu = m.G5
	if l1 != lu {
		c = l1
		goto v
	}
	e8 = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[3])))
	d1 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[6])))
	lw = *(*int32)(unsafe.Add(a, uint32(d1)+12))
	cm = m.Env.X_PyDict_GetItem_KnownHash(m, lv, d1, lw)
	a = m.M
	if cm == 0 {
		goto bM
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < e9 {
		ah = cm
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = e9 + 1
	ah = cm
N:
	lA = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	lB = m.G43
	if lA == lB {
		goto bN
	}
	fg = b + 52
	cn = ah
	fh = -2147483648
	bk = 0
bO:
	fi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fi
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bk
	dw = Fn399(m, cn, fg, fh)
	a = m.M
	if bk == fi {
		goto w
	}
	fj = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fj {
		goto w
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fk
	if fk != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
w:
	fl = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < fl {
		goto O
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = fm
	if fm != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
O:
	if dw == 0 {
		goto x
	}
	lC = m.G5
	fn = *(*int32)(unsafe.Add(a, uint32(lC)))
	if 1073741823 < fn {
		c = dw
		goto v
	}
	lD = m.G5
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(lD))) = fo
	if fo != 0 {
		c = dw
		goto v
	}
	lE = m.G5
	m.Env.X_Py_Dealloc(m, lE)
	a = m.M
	c = dw
v:
	fp = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fp {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fp + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	lF = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[30])))
	if aX == 0 {
		goto bQ
	}
	fq = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fq {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = fq + 1
bR:
	lG = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[31])))
	d = m.Env.PyObject_VectorcallMethod(m, lH, b+48, int32(-2147483647), aX)
	a = m.M
	fr = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fr {
		goto P
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = fs
	if fs != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
P:
	ft = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ft {
		goto Q
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fu
	if fu != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
Q:
	if d != 0 {
		goto bS
	}
	fv = m.G1
	Fn388(m, fv+42179, 3108, fv+2422)
	a = m.M
	aW = c
	ck = b
	cl = 0
j:
	lr = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < lr {
		goto R
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ls
	if ls != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
R:
	m.G0 = ck + 64
	return cl
S:
	if dn == 0 {
		goto y
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < k9 {
		goto y
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = la
	if la != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
y:
	if dp == 0 {
		goto z
	}
	lb = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < lb {
		goto z
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = lc
	if lc != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
z:
	if dv == 0 {
		goto A
	}
	ld = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < ld {
		goto A
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = le
	if le != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
A:
	if du == 0 {
		goto B
	}
	lf = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < lf {
		goto B
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = lg
	if lg != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
B:
	if dt == 0 {
		goto C
	}
	lh = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < lh {
		goto C
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = li
	if li != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
C:
	if dk == 0 {
		goto D
	}
	lj = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < lj {
		goto D
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = lk
	if lk != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
D:
	if ds == 0 {
		goto E
	}
	ll = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < ll {
		goto E
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = lm
	if lm != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
E:
	if dq == 0 {
		goto F
	}
	ln = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < ln {
		goto F
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = lo
	if lo != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
F:
	if do == 0 {
		aW = dl
		ck = dm
		cl = dr
		goto j
	}
	lp = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < lp {
		aW = dl
		ck = dm
		cl = dr
		goto j
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = lq
	if lq != 0 {
		aW = dl
		ck = dm
		cl = dr
		goto j
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
	aW = dl
	ck = dm
	cl = dr
	goto j
d:
	k7 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < k7 {
		goto T
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = k8
	if k8 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
T:
	dk = aK
	dl = aL
	dm = aM
	dn = aN
	do = aO
	dp = aP
	dq = aQ
	dr = aR
	ds = aS
	dt = aT
	du = aU
	dv = aV
	goto S
U:
	aJ = 0
	aK = aJ
	aL = c
	aM = b
	ag = d
	aN = 0
	aO = aJ
	aP = aJ
	aQ = aJ
	aR = d
	aS = aJ
	aT = aJ
	aU = aJ
	aV = aJ
	goto d
a:
	k6 = m.G1
	Fn388(m, k6+42179, H, k6+2422)
	a = m.M
	aK = A
	aL = B
	aM = b
	ag = C
	aN = D
	aO = E
	aP = F
	aQ = G
	aR = 0
	aS = I
	aT = J
	aU = K
	aV = L
	goto d
e:
	aI = 0
	A = aI
	B = c
	C = d
	D = aI
	E = aG
	F = aI
	G = aI
	H = aH
	I = aI
	J = aI
	K = aI
	L = aI
	goto a
g:
	k5 = m.G1
	Fn388(m, k5+42179, cj, k5+2422)
	a = m.M
	dj = 0
	if bc == dj {
		dk = a9
		dl = ba
		dm = bb
		dn = bd
		do = dj
		dp = be
		dq = bf
		dr = dj
		ds = bg
		dt = bh
		du = bi
		dv = bj
		goto S
	}
	aK = a9
	aL = ba
	aM = bb
	ag = bc
	aN = bd
	aO = dj
	aP = be
	aQ = bf
	aR = dj
	aS = bg
	aT = bh
	aU = bi
	aV = bj
	goto d
V:
	m.Env.X_Py_Dealloc(m, k0)
	a = m.M
	a9 = k1
	ba = kS
	bb = kT
	bc = kU
	bd = kV
	be = kX
	bf = kY
	cj = kZ
	bg = kW
	bh = k2
	bi = k3
	bj = k4
	goto g
m:
	kQ = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < kQ {
		a9 = b7
		ba = b8
		bb = b
		bc = b9
		bd = ca
		be = cb
		bf = cc
		cj = cd
		bg = cf
		bh = cg
		bi = ch
		bj = ci
		goto g
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = kR
	if kR != 0 {
		a9 = b7
		ba = b8
		bb = b
		bc = b9
		bd = ca
		be = cb
		bf = cc
		cj = cd
		bg = cf
		bh = cg
		bi = ch
		bj = ci
		goto g
	}
	kS = b8
	kT = b
	kU = b9
	kV = ca
	kW = cf
	kX = cb
	kY = cc
	kZ = cd
	k0 = ce
	k1 = b7
	k2 = cg
	k3 = ch
	k4 = ci
	goto V
k:
	if b2 == 0 {
		a9 = bV
		ba = bW
		bb = b
		bc = bX
		bd = bY
		be = bZ
		bf = b0
		cj = b1
		bg = b3
		bh = b4
		bi = b5
		bj = b6
		goto g
	}
	b7 = bV
	b8 = bW
	b9 = bX
	ca = bY
	cb = bZ
	cc = b0
	cd = b1
	ce = b2
	cf = b3
	cg = b4
	ch = b5
	ci = b6
	goto m
G:
	kO = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < kO {
		bV = c6
		bW = c7
		bX = c8
		bY = c9
		bZ = da
		b0 = db
		b1 = dc
		b2 = dd
		b3 = de
		b4 = df
		b5 = dg
		b6 = dh
		goto k
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = kP
	if kP != 0 {
		bV = c6
		bW = c7
		bX = c8
		bY = c9
		bZ = da
		b0 = db
		b1 = dc
		b2 = dd
		b3 = de
		b4 = df
		b5 = dg
		b6 = dh
		goto k
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
	bV = c6
	bW = c7
	bX = c8
	bY = c9
	bZ = da
	b0 = db
	b1 = dc
	b2 = dd
	b3 = de
	b4 = df
	b5 = dg
	b6 = dh
	goto k
n:
	if c5 == 0 {
		bV = cT
		bW = cU
		bX = cV
		bY = cW
		bZ = cX
		b0 = cY
		b1 = cZ
		b2 = c0
		b3 = c1
		b4 = c2
		b5 = c3
		b6 = c4
		goto k
	}
	c6 = cT
	c7 = cU
	c8 = cV
	c9 = cW
	da = cX
	db = cY
	dc = cZ
	dd = c0
	de = c1
	df = c2
	dg = c3
	dh = c4
	di = c5
	goto G
h:
	kM = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < kM {
		cT = as
		cU = at
		cV = au
		cW = av
		cX = aw
		cY = ax
		cZ = ay
		c0 = az
		c1 = aA
		c2 = aB
		c3 = aC
		c4 = aD
		c5 = aF
		goto n
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = kN
	if kN != 0 {
		cT = as
		cU = at
		cV = au
		cW = av
		cX = aw
		cY = ax
		cZ = ay
		c0 = az
		c1 = aA
		c2 = aB
		c3 = aC
		c4 = aD
		c5 = aF
		goto n
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	cT = as
	cU = at
	cV = au
	cW = av
	cX = aw
	cY = ax
	cZ = ay
	c0 = az
	c1 = aA
	c2 = aB
	c3 = aC
	c4 = aD
	c5 = aF
	goto n
W:
	if e5 == 0 {
		cT = eV
		cU = c
		cV = d
		cW = eW
		cX = eX
		cY = eY
		cZ = eZ
		c0 = e0
		c1 = e1
		c2 = e2
		c3 = e3
		c4 = e4
		c5 = e6
		goto n
	}
	as = eV
	at = c
	au = d
	av = eW
	aw = eX
	ax = eY
	ay = eZ
	az = e0
	aA = e1
	aB = e2
	aC = e3
	aD = e4
	aE = e5
	aF = e6
	goto h
o:
	kK = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < kK {
		goto X
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = kL
	if kL != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
X:
	cS = 0
	eV = cS
	eW = dV
	eX = dW
	eY = cS
	eZ = dX
	e0 = dY
	e1 = cS
	e2 = cS
	e3 = cS
	e4 = 0
	e5 = dZ
	e6 = d0
	goto W
Y:
	dU = 0
	dV = dU
	dW = dU
	bU = kH
	dX = kI
	dY = kJ
	dZ = dU
	d0 = dU
	goto o
Z:
	ar = 0
	aK = ar
	aL = c
	aM = b
	ag = d
	aN = 0
	aO = ar
	aP = ar
	aQ = ar
	aR = dy
	aS = ar
	aT = ar
	aU = ar
	aV = ar
	goto d
aa:
	aG = kG
	aH = 3114
	goto e
ab:
	aq = 0
	aK = aq
	aL = c
	aM = b
	ag = d
	aN = aq
	aO = kE
	aP = aq
	aQ = aq
	aR = kF
	aS = aq
	aT = aq
	aU = aq
	aV = aq
	goto d
H:
	dV = e
	dW = f
	bU = eR
	dX = eS
	dY = eT
	dZ = 0
	d0 = eU
	goto o
I:
	eR = eP
	eS = 3136
	eT = eQ
	eU = 0
	goto H
c:
	bT = 0
	A = bT
	B = c
	C = d
	D = e
	E = W
	F = f
	G = bT
	H = X
	I = bT
	J = bT
	K = bT
	L = bT
	goto a
ac:
	W = 0
	X = 3136
	goto c
ad:
	W = 0
	X = 3138
	goto c
i:
	bS = 0
	as = bS
	at = c
	au = d
	av = e
	aw = f
	ax = bS
	ay = bO
	az = bP
	aA = bS
	aB = bS
	aC = bS
	aD = bS
	aE = bQ
	aF = bR
	goto h
f:
	kn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < kn {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = kn + 1
bT:
	eO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eO
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	oX = m.G1
	oY = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[32])))
	v = m.Env.PyObject_VectorcallMethod(m, oY, b+48, int32(-2147483647), eO)
	a = m.M
	Fn368(m, c)
	a = m.M
	if v != 0 {
		goto bU
	}
	A = V
	B = c
	C = o
	D = e
	E = eO
	F = f
	G = T
	H = 3169
	I = U
	J = Q
	K = R
	L = S
	goto a
p:
	bL = 0
	o = dT
	Q = bL
	R = bL
	S = bL
	T = bL
	U = bL
	V = bL
	goto f
ae:
	W = 0
	X = 3139
	goto c
af:
	bO = 3139
	bP = ei
	bQ = km
	bR = 0
	goto i
ag:
	W = 0
	X = 3141
	goto c
ah:
	W = 0
	X = 3142
	goto c
ai:
	W = 0
	X = 3144
	goto c
aj:
	bK = 0
	c6 = bK
	c7 = c
	c8 = d
	c9 = e
	da = f
	db = bK
	dc = kj
	dd = kk
	de = bK
	df = bK
	dg = bK
	dh = bK
	di = kl
	goto G
ak:
	bO = 3144
	bP = 0
	bQ = ki
	bR = ab
	goto i
al:
	eR = kh
	eS = 3144
	eT = 0
	eU = ab
	goto H
am:
	W = 0
	X = 3145
	goto c
an:
	W = 0
	X = 3147
	goto c
ao:
	eN = 0
	A = eN
	B = c
	C = d
	D = e
	E = kf
	F = f
	G = eN
	H = kg
	I = eN
	J = k
	K = ae
	L = g
	goto a
q:
	kb = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < kb {
		goto ap
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = kc
	if kc != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
ap:
	kd = m.G1
	Fn388(m, kd+42179, dP, kd+2422)
	a = m.M
	ke = 0
	aK = dO
	aL = c
	aM = b
	ag = d
	aN = e
	aO = ke
	aP = f
	aQ = dQ
	aR = ke
	aS = dR
	aT = k
	aU = dS
	aV = g
	goto d
aq:
	j7 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < j7 {
		goto ar
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = j8
	if j8 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ar:
	oT = Fn553(m)
	a = m.M
	if oT != 0 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j6
	j9 = m.G1
	if a7 != 0 {
		goto bW
	}
	ka = 30434
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j9 + ka
	oU = m.G25
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	oW = m.Env.PyErr_Format(m, oV, j9+59554, b+32)
	a = m.M
bV:
	eV = j
	eW = e
	eX = f
	eY = ao
	eZ = 3160
	e0 = 0
	e1 = ap
	e2 = k
	e3 = i
	e4 = g
	e5 = a7
	e6 = 0
	goto W
r:
	dO = j
	dP = 3161
	dQ = p
	bJ = dN
	dR = h
	dS = i
	goto q
s:
	A = j
	B = c
	C = d
	D = e
	E = dL
	F = f
	G = p
	H = dM
	I = h
	J = k
	K = i
	L = g
	goto a
as:
	dL = cD
	dM = 3161
	goto s
l:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	o = cK
	Q = cL
	R = cM
	S = cN
	T = cO
	U = cP
	V = cQ
	goto f
J:
	oP = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	oQ = m.G43
	if oP == oQ {
		goto bY
	}
	eM = 0
	jY = -2147483645
	cJ = aj
	jZ = iU
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eM
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	oR = m.G1
	oS = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = oS
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bI
	dK = Fn399(m, cJ, jZ, jY)
	a = m.M
	Fn368(m, eM)
	a = m.M
	j0 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < j0 {
		goto at
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = j1
	if j1 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
at:
	j2 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < j2 {
		goto au
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = j3
	if j3 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
au:
	if dK != 0 {
		goto b0
	}
	dL = 0
	dM = jO
	goto s
b:
	jS = *(*int32)(unsafe.Add(a, uint32(u)))
	if jS <= 1073741823 {
		goto b1
	}
	cI = 0
	a9 = cI
	ba = c
	bb = b
	bc = q
	bd = r
	be = s
	bf = 0
	cj = t
	bg = cI
	bh = cI
	bi = cI
	bj = cI
	goto g
av:
	if fz == 0 {
		goto b2
	}
	fA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fA {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fA + 1
	goto U
x:
	fy = m.G1
	Fn388(m, fy+42179, 3105, fy+2422)
	a = m.M
	lM = m.G5
	aW = lM
	ck = b
	cl = 0
	goto j
bM:
	fa = m.Env.PyErr_Occurred(m)
	a = m.M
	if fa == 0 {
		goto b3
	}
	lx = m.G11
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	lz = m.Env.PyErr_GivenExceptionMatches(m, fa, ly)
	a = m.M
	if lz == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b3:
	fb = Fn410(m, d1)
	a = m.M
	if fb == 0 {
		goto x
	}
	ah = fb
	goto N
bN:
	d2 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	d3 = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	fc = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < fc {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(d3))) = fc + 1
b4:
	fd = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < fd {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(d2))) = fd + 1
b5:
	fe = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fe {
		goto aw
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ff
	if ff != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aw:
	fg = b + 48
	cn = d2
	fh = 1
	bk = d3
	goto bO
bQ:
	d4 = 0
	q = d4
	r = d4
	s = d4
	t = 3108
	u = l0
	goto b
bS:
	lI = m.G31
	if d == lI {
		goto ax
	}
	lJ = m.G30
	if d == lJ {
		goto ax
	}
	lK = m.G5
	if d != lK {
		goto b6
	}
ax:
	lL = m.G31
	fz = base.B2i32(d == lL)
	goto av
b6:
	fw = 0
	fx = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if fw <= fx {
		fz = fx
		goto av
	}
	aG = fw
	aH = 3109
	goto e
b2:
	fB = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fB {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fB + 1
b7:
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dx
	lN = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	Y = m.Env.PyObject_VectorcallMethod(m, lO, b+48, int32(-2147483647), dx)
	a = m.M
	fC = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fC {
		goto ay
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = fD
	if fD != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
ay:
	if Y == 0 {
		aG = dx
		aH = 3113
		goto e
	}
	lP = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[34])))
	if Y != fE {
		goto b8
	}
	co = 1
t:
	fI = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fI {
		goto az
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fJ
	if fJ != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
az:
	if co == 0 {
		goto b9
	}
	fK = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[3])))
	d5 = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[35])))
	lW = *(*int32)(unsafe.Add(a, uint32(d5)+12))
	dy = m.Env.X_PyDict_GetItem_KnownHash(m, lV, d5, lW)
	a = m.M
	if dy == 0 {
		goto ca
	}
	fL = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < fL {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = fL + 1
	goto Z
b8:
	fF = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	lQ = m.G36
	if fF != lQ {
		goto cb
	}
	lR = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if lR&-6 != 10 {
		co = 0
		goto t
	}
	lU = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	co = base.B2i32(lU == 1)
	goto t
cb:
	lS = m.G35
	if fF == lS {
		o9 = *(*float64)(unsafe.Add(a, uint32(Y)+8))
		co = base.F64_eq(o9, float64(-1))
		goto t
	}
	fG = 0
	lT = m.Env.PyObject_RichCompare(m, Y, fE, int32(2))
	a = m.M
	fH = Fn423(m, lT)
	a = m.M
	if fG <= fH {
		co = fH
		goto t
	}
	kH = Y
	kI = 3113
	kJ = fG
	goto Y
b9:
	l2 = m.G31
	if l0 == l2 {
		goto aA
	}
	l3 = m.G30
	if l0 == l3 {
		goto aA
	}
	l4 = m.G5
	if l0 != l4 {
		goto cc
	}
aA:
	l5 = m.G31
	fQ = base.B2i32(l0 == l5)
cd:
	if fQ != 0 {
		goto ce
	}
	fR = 0
	l6 = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[36])))
	fS = Fn382(m, l7)
	a = m.M
	if fS != 0 {
		kE = fR
		kF = fS
		goto ab
	}
	aG = fR
	aH = 3118
	goto e
ca:
	fM = m.Env.PyErr_Occurred(m)
	a = m.M
	if fM == 0 {
		goto cf
	}
	lX = m.G11
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	lZ = m.Env.PyErr_GivenExceptionMatches(m, fM, lY)
	a = m.M
	if lZ == 0 {
		kG = dx
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cf:
	d6 = 0
	fN = Fn410(m, d5)
	a = m.M
	if fN == d6 {
		kG = d6
		goto aa
	}
	kE = d6
	kF = fN
	goto ab
cc:
	fO = 0
	fP = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	if fO <= fP {
		fQ = fP
		goto cd
	}
	aG = fO
	aH = 3117
	goto e
ce:
	fT = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fT {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fT + 1
cg:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d7
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	l8 = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[33])))
	bl = m.Env.PyObject_VectorcallMethod(m, l9, b+48, int32(-2147483647), d7)
	a = m.M
	Fn368(m, l0)
	a = m.M
	if bl == 0 {
		aG = d7
		aH = 3121
		goto e
	}
	fU = 0
	ma = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[37])))
	fV = Fn546(m, bl, mb, 1)
	a = m.M
	if !(fU <= fV) {
		kH = bl
		kI = 3121
		kJ = fU
		goto Y
	}
	fW = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fW {
		goto aB
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = fX
	if fX != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aB:
	if fV == 0 {
		goto ch
	}
	fY = 3122
	mc = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[38])))
	ak = Fn382(m, md)
	a = m.M
	if ak != 0 {
		goto ci
	}
	aG = 0
	aH = fY
	goto e
ch:
	mg = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[19])))
	mh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f9 = *(*int32)(unsafe.Add(a, uint32(mh)+72))
	if f9 == 0 {
		goto cj
	}
	mi = m.T0[f9].(func(*base.Module, int32, int32) int32)(m, c, f8)
	a = m.M
	e = mi
ck:
	if e != 0 {
		goto cl
	}
	aG = 0
	aH = 3128
	goto e
ci:
	me = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	mf = m.G43
	if me == mf {
		goto cm
	}
	ea = 0
	cp = ak
	f3 = b + 52
	f4 = -2147483647
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ea
	f5 = Fn399(m, cp, f3, f4)
	a = m.M
	Fn368(m, ea)
	a = m.M
	f6 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < f6 {
		goto aC
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = f7
	if f7 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
aC:
	l = 0
	if f5 != 0 {
		aK = l
		aL = c
		aM = b
		ag = d
		aN = l
		aO = l
		aP = l
		aQ = l
		aR = f5
		aS = l
		aT = l
		aU = l
		aV = l
		goto d
	}
	A = l
	B = c
	C = d
	D = l
	E = l
	F = l
	G = l
	H = fY
	I = l
	J = l
	K = l
	L = l
	goto a
cm:
	d8 = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	fZ = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < fZ {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = fZ + 1
co:
	f0 = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < f0 {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(d8))) = f0 + 1
cp:
	f1 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < f1 {
		goto aD
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = f2
	if f2 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aD:
	ea = d9
	cp = d8
	f3 = b + 48
	f4 = 2
	goto cn
cj:
	mj = m.Env.PyObject_GetAttr(m, c, f8)
	a = m.M
	e = mj
	goto ck
cl:
	ga = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ga {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ga + 1
cq:
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dz
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	mk = m.G1
	ml = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[17])))
	f = m.Env.PyObject_VectorcallMethod(m, ml, b+48, int32(-2147483647), dz)
	a = m.M
	Fn368(m, l0)
	a = m.M
	if f == 0 {
		aY = 0
		A = aY
		B = c
		C = d
		D = e
		E = dz
		F = aY
		G = aY
		H = 3129
		I = aY
		J = aY
		K = aY
		L = aY
		goto a
	}
	mm = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[24])))
	mn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(mn)+72))
	if gc == 0 {
		goto cr
	}
	mo = m.T0[gc].(func(*base.Module, int32, int32) int32)(m, l0, gb)
	a = m.M
	aZ = mo
cs:
	if aZ != 0 {
		goto ct
	}
	W = dz
	X = 3136
	goto c
cr:
	mp = m.Env.PyObject_GetAttr(m, l0, gb)
	a = m.M
	aZ = mp
	goto cs
ct:
	eb = 0
	mq = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[14])))
	gd = Fn546(m, aZ, mr, eb)
	a = m.M
	if gd < eb {
		eP = aZ
		eQ = eb
		goto I
	}
	ge = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ge {
		goto aE
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gf
	if gf != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aE:
	if gd == 0 {
		goto aF
	}
	ms = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[39])))
	mt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gh = *(*int32)(unsafe.Add(a, uint32(mt)+72))
	if gh == 0 {
		goto cu
	}
	mu = m.T0[gh].(func(*base.Module, int32, int32) int32)(m, c, gg)
	a = m.M
	a0 = mu
cv:
	if a0 == 0 {
		goto ac
	}
	dA = 0
	mw = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[37])))
	bm = Fn547(m, a0, mx, 1, dA)
	a = m.M
	if bm == dA {
		eP = a0
		eQ = dA
		goto I
	}
	gi = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gi {
		goto aG
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gj
	if gj != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aG:
	gk = 3136
	my = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[40])))
	Z = Fn700(m, bm, mz, 3)
	a = m.M
	if Z != 0 {
		goto cw
	}
	q = d
	r = e
	s = f
	t = gk
	u = bm
	goto b
aF:
	mP = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[24])))
	mQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gS = *(*int32)(unsafe.Add(a, uint32(mQ)+72))
	if gS == 0 {
		goto cx
	}
	mR = m.T0[gS].(func(*base.Module, int32, int32) int32)(m, l0, gR)
	a = m.M
	a2 = mR
cy:
	if a2 == 0 {
		goto ae
	}
	mT = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[37])))
	gT = Fn546(m, a2, mU, 1)
	a = m.M
	if 0 <= gT {
		goto cz
	}
	q = d
	r = e
	s = f
	t = 3139
	u = a2
	goto b
cu:
	mv = m.Env.PyObject_GetAttr(m, c, gg)
	a = m.M
	a0 = mv
	goto cv
cw:
	gl = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gl {
		goto aH
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = gm
	if gm != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
aH:
	mA = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	mB = m.G17
	if mA != mB {
		goto cA
	}
	gn = *(*int32)(unsafe.Add(a, uint32(Z)))
	if gn <= 1073741823 {
		goto cB
	}
	al = Z
K:
	gs = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if gs != -1 {
		goto cC
	}
	q = d
	r = e
	s = f
	t = gk
	u = al
	goto b
aI:
	if 1073741823 < ec {
		al = dB
		goto K
	}
	gr = ec + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gr
	if gr != 0 {
		al = dB
		goto K
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	al = dB
	goto K
cA:
	gq = m.Env.PyObject_Str(m, Z)
	a = m.M
	if gq == 0 {
		eP = Z
		eQ = dA
		goto I
	}
	mC = *(*int32)(unsafe.Add(a, uint32(Z)))
	dB = gq
	ec = mC
	goto aI
cB:
	gp = gn + 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gp
	dB = Z
	ec = gp
	goto aI
cC:
	gt = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gt {
		goto aJ
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gu
	if gu != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aJ:
	bn = m.Env.PyLong_FromSsize_t(m, gs)
	a = m.M
	if bn == 0 {
		goto ac
	}
	gv = Fn402(m, f, bn)
	a = m.M
	if !(0 <= gv) {
		q = d
		r = e
		s = f
		t = 3136
		u = bn
		goto b
	}
	gw = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gw {
		goto aK
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = gx
	if gx != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
aK:
	if gv == 0 {
		goto aF
	}
	mD = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[29])))
	ac = Fn382(m, mE)
	a = m.M
	if ac == 0 {
		goto ad
	}
	mF = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[39])))
	mG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gz = *(*int32)(unsafe.Add(a, uint32(mG)+72))
	if gz == 0 {
		goto cD
	}
	mH = m.T0[gz].(func(*base.Module, int32, int32) int32)(m, c, gy)
	a = m.M
	a1 = mH
cE:
	gA = 3138
	if a1 != 0 {
		goto cF
	}
	gB = 0
	bO = gA
	bP = gB
	bQ = ac
	bR = gB
	goto i
cD:
	mI = m.Env.PyObject_GetAttr(m, c, gy)
	a = m.M
	a1 = mI
	goto cE
cF:
	ed = 0
	mJ = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[37])))
	cq = Fn547(m, a1, mK, 1, ed)
	a = m.M
	if cq == ed {
		bO = gA
		bP = ed
		bQ = ac
		bR = a1
		goto i
	}
	gC = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gC {
		goto aL
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = gD
	if gD != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aL:
	mL = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	mM = m.G43
	if mL == mM {
		goto cG
	}
	eg = 0
	gI = b + 48 | 4
	gJ = -2147483645
	cr = ac
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eg
	gK = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mN
	mO = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mO
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cq
	dC = Fn399(m, cr, gI, gJ)
	a = m.M
	Fn368(m, eg)
	a = m.M
	gL = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < gL {
		goto aM
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = gM
	if gM != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
aM:
	gN = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < gN {
		goto aN
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = gO
	if gO != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
aN:
	if dC == 0 {
		goto ad
	}
	gP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gP {
		dT = dC
		goto p
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gQ
	w = 0
	if gQ == w {
		cK = dC
		cL = w
		cM = w
		cN = w
		cO = w
		cP = w
		cQ = w
		goto l
	}
	o = dC
	Q = w
	R = w
	S = w
	T = w
	U = w
	V = w
	goto f
cG:
	ee = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	ef = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	gE = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < gE {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(ef))) = gE + 1
cI:
	gF = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < gF {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(ee))) = gF + 1
cJ:
	gG = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gG {
		goto aO
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gH
	if gH != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aO:
	eg = ef
	gI = b + 48
	gJ = 4
	cr = ee
	goto cH
cx:
	mS = m.Env.PyObject_GetAttr(m, l0, gR)
	a = m.M
	a2 = mS
	goto cy
cz:
	gU = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gU {
		goto aP
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = gV
	if gV != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
aP:
	if gT == 0 {
		goto aQ
	}
	gW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gW {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gW + 1
cK:
	eh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eh
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	mV = m.G1
	mW = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[42])))
	bo = m.Env.PyObject_VectorcallMethod(m, mW, b+48, int32(-2147483647), eh)
	a = m.M
	Fn368(m, c)
	a = m.M
	if bo != 0 {
		goto cL
	}
	W = eh
	X = 3139
	goto c
aQ:
	ne = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[24])))
	nf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hw = *(*int32)(unsafe.Add(a, uint32(nf)+72))
	if hw == 0 {
		goto cM
	}
	ng = m.T0[hw].(func(*base.Module, int32, int32) int32)(m, l0, hv)
	a = m.M
	a3 = ng
cN:
	if a3 == 0 {
		goto ah
	}
	ni = m.G1
	nj = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[14])))
	hx = 0
	hy = Fn546(m, a3, nj, hx)
	a = m.M
	if hx <= hy {
		goto cO
	}
	q = d
	r = e
	s = f
	t = 3142
	u = a3
	goto b
cL:
	bp = m.Env.PyNumber_Negative(m, bo)
	a = m.M
	if bp == 0 {
		q = d
		r = e
		s = f
		t = 3139
		u = bo
		goto b
	}
	gX = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gX {
		goto aR
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gY
	if gY != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
aR:
	ei = 0
	mX = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[37])))
	bq = Fn547(m, bp, mY, 1, ei)
	a = m.M
	if bq == ei {
		km = bp
		goto af
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gZ {
		goto aS
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = g0
	if g0 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
aS:
	g1 = 3139
	mZ = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[40])))
	aa = Fn700(m, bq, m0, 3)
	a = m.M
	if aa == 0 {
		q = d
		r = e
		s = f
		t = g1
		u = bq
		goto b
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < g2 {
		goto aT
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = g3
	if g3 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
aT:
	m1 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	m2 = m.G17
	if m1 != m2 {
		goto cP
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if g4 <= 1073741823 {
		goto cQ
	}
	am = aa
L:
	g8 = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if g8 != -1 {
		goto cR
	}
	q = d
	r = e
	s = f
	t = g1
	u = am
	goto b
aU:
	if 1073741823 < ej {
		am = dD
		goto L
	}
	g7 = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = g7
	if g7 != 0 {
		am = dD
		goto L
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	am = dD
	goto L
cP:
	g6 = m.Env.PyObject_Str(m, aa)
	a = m.M
	if g6 == 0 {
		km = aa
		goto af
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(aa)))
	dD = g6
	ej = m3
	goto aU
cQ:
	g5 = g4 + 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = g5
	dD = aa
	ej = g5
	goto aU
cR:
	g9 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < g9 {
		goto aV
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ha
	if ha != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aV:
	br = m.Env.PyLong_FromSsize_t(m, g8)
	a = m.M
	if br == 0 {
		goto ae
	}
	hb = Fn402(m, f, br)
	a = m.M
	if !(0 <= hb) {
		q = d
		r = e
		s = f
		t = 3139
		u = br
		goto b
	}
	hc = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < hc {
		goto aW
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = hd
	if hd != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aW:
	if hb == 0 {
		goto aQ
	}
	m4 = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[29])))
	ad = Fn382(m, m5)
	a = m.M
	if ad == 0 {
		goto ag
	}
	he = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < he {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = he + 1
cS:
	ek = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	m6 = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[42])))
	bs = m.Env.PyObject_VectorcallMethod(m, m7, b+48, int32(-2147483647), ek)
	a = m.M
	Fn368(m, c)
	a = m.M
	if bs == 0 {
		cs = 0
		b7 = cs
		b8 = c
		b9 = d
		ca = e
		cb = f
		cc = cs
		cd = 3141
		ce = ad
		cf = cs
		cg = cs
		ch = cs
		ci = ek
		goto m
	}
	hf = 0
	m8 = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[37])))
	ct = Fn393(m, bs, m9, 1, hf)
	a = m.M
	if ct == 0 {
		eR = bs
		eS = 3141
		eT = ad
		eU = hf
		goto H
	}
	hg = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < hg {
		goto aX
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = hh
	if hh != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
aX:
	na = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	nb = m.G43
	if na == nb {
		goto cT
	}
	en = 0
	hm = b + 48 | 4
	cu = ad
	hn = -2147483645
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = en
	ho = m.G1
	nc = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nc
	nd = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nd
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ct
	dE = Fn399(m, cu, hm, hn)
	a = m.M
	Fn368(m, en)
	a = m.M
	hp = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < hp {
		goto aY
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = hq
	if hq != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
aY:
	hr = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < hr {
		goto aZ
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = hs
	if hs != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
aZ:
	if dE == 0 {
		goto ag
	}
	ht = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ht {
		dT = dE
		goto p
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hu
	x = 0
	if hu == x {
		cK = dE
		cL = x
		cM = x
		cN = x
		cO = x
		cP = x
		cQ = x
		goto l
	}
	o = dE
	Q = x
	R = x
	S = x
	T = x
	U = x
	V = x
	goto f
cT:
	el = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	em = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	hi = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < hi {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(em))) = hi + 1
cV:
	hj = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < hj {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(el))) = hj + 1
cW:
	hk = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hk {
		goto a0
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = hl
	if hl != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
a0:
	en = em
	hm = b + 48
	cu = el
	hn = 4
	goto cU
cM:
	nh = m.Env.PyObject_GetAttr(m, l0, hv)
	a = m.M
	a3 = nh
	goto cN
cO:
	hz = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < hz {
		goto a1
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = hA
	if hA != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
a1:
	if hy == 0 {
		goto a2
	}
	bt = m.Env.PyNumber_Negative(m, e)
	a = m.M
	if bt == 0 {
		goto ah
	}
	hB = Fn573(m, f, bt)
	a = m.M
	if 0 <= hB {
		goto cX
	}
	q = d
	r = e
	s = f
	t = 3142
	u = bt
	goto b
a2:
	ny = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[24])))
	nz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h0 = *(*int32)(unsafe.Add(a, uint32(nz)+72))
	if h0 == 0 {
		goto cY
	}
	nA = m.T0[h0].(func(*base.Module, int32, int32) int32)(m, l0, hZ)
	a = m.M
	a4 = nA
cZ:
	if a4 == 0 {
		goto am
	}
	nC = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[37])))
	h1 = Fn546(m, a4, nD, 1)
	a = m.M
	if 0 <= h1 {
		goto c0
	}
	q = d
	r = e
	s = f
	t = 3145
	u = a4
	goto b
cX:
	hC = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < hC {
		goto a3
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = hD
	if hD != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
a3:
	if hB == 0 {
		goto a2
	}
	nk = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[29])))
	ab = Fn382(m, nl)
	a = m.M
	if ab == 0 {
		goto ai
	}
	hE = 0
	nm = m.G1
	nn = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[37])))
	bu = Fn393(m, e, nn, 1, hE)
	a = m.M
	if bu == 0 {
		kj = 3144
		kk = hE
		kl = ab
		goto aj
	}
	no = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[43])))
	bv = m.Env.PyNumber_Multiply(m, np, bu)
	a = m.M
	if bv == 0 {
		ki = bu
		goto ak
	}
	hF = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < hF {
		goto a4
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = hG
	if hG != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
a4:
	nq = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[41])))
	bw = m.Env.PyNumber_Add(m, nr, bv)
	a = m.M
	if bw == 0 {
		kh = bv
		goto al
	}
	hH = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < hH {
		goto a5
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = hI
	if hI != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
a5:
	ns = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[41])))
	bx = m.Env.PyNumber_Add(m, bw, nt)
	a = m.M
	if bx == 0 {
		ki = bw
		goto ak
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < hJ {
		goto a6
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = hK
	if hK != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
a6:
	cv = m.Env.PyNumber_Negative(m, e)
	a = m.M
	if cv == 0 {
		kh = bx
		goto al
	}
	nu = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	nv = m.G43
	if nu == nv {
		goto c1
	}
	eq = 0
	hP = b + 48 | 4
	hQ = -2147483645
	cw = ab
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cv
	nw = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nx
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bx
	dF = Fn399(m, cw, hP, hQ)
	a = m.M
	Fn368(m, eq)
	a = m.M
	hR = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hR {
		goto a7
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = hS
	if hS != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
a7:
	hT = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < hT {
		goto a8
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = hU
	if hU != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
a8:
	hV = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < hV {
		goto a9
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = hW
	if hW != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
a9:
	if dF == 0 {
		goto ai
	}
	hX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hX {
		dT = dF
		goto p
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hY
	y = 0
	if hY == y {
		cK = dF
		cL = y
		cM = y
		cN = y
		cO = y
		cP = y
		cQ = y
		goto l
	}
	o = dF
	Q = y
	R = y
	S = y
	T = y
	U = y
	V = y
	goto f
c1:
	eo = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	ep = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	hL = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < hL {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(ep))) = hL + 1
c3:
	hM = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < hM {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(eo))) = hM + 1
c4:
	hN = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < hN {
		goto ba
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = hO
	if hO != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ba:
	eq = ep
	hP = b + 48
	hQ = 4
	cw = eo
	goto c2
cY:
	nB = m.Env.PyObject_GetAttr(m, l0, hZ)
	a = m.M
	a4 = nB
	goto cZ
c0:
	h2 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < h2 {
		goto bb
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = h3
	if h3 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
bb:
	if h1 == 0 {
		goto bc
	}
	by = m.Env.PyNumber_Negative(m, e)
	a = m.M
	if by == 0 {
		goto am
	}
	nE = m.G1
	nF = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[37])))
	bz = Fn393(m, by, nF, 1, 0)
	a = m.M
	if bz != 0 {
		goto c5
	}
	q = d
	r = e
	s = f
	t = 3145
	u = by
	goto b
bc:
	iw = 3150
	nS = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[23])))
	an = Fn382(m, nT)
	a = m.M
	if an != 0 {
		goto c6
	}
	W = 0
	X = iw
	goto c
c5:
	h4 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < h4 {
		goto bd
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = h5
	if h5 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
bd:
	h6 = 0
	h7 = Fn573(m, f, bz)
	a = m.M
	if !(h6 <= h7) {
		kj = 3145
		kk = h6
		kl = bz
		goto aj
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < h8 {
		goto be
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = h9
	if h9 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
be:
	if h7 == 0 {
		goto bc
	}
	nG = m.G1
	nH = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[29])))
	N = Fn382(m, nH)
	a = m.M
	if N == 0 {
		goto an
	}
	ia = 0
	nI = m.G1
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[37])))
	bA = Fn547(m, e, nJ, 1, ia)
	a = m.M
	if bA == 0 {
		bO = 3147
		bP = ia
		bQ = N
		bR = 0
		goto i
	}
	nK = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[44])))
	a5 = m.Env.PyNumber_Multiply(m, nL, bA)
	a = m.M
	if a5 == 0 {
		ib = 0
		dV = e
		dW = f
		bU = bA
		dX = 3147
		dY = ib
		dZ = N
		d0 = ib
		goto o
	}
	ic = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ic {
		goto bf
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = id
	if id != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
bf:
	bB = m.Env.PyNumber_Negative(m, e)
	a = m.M
	if bB == 0 {
		bO = 3147
		bP = a5
		bQ = N
		bR = 0
		goto i
	}
	ie = 0
	nM = m.G1
	nN = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[37])))
	cx = Fn393(m, bB, nN, 1, ie)
	a = m.M
	if cx == 0 {
		dV = e
		dW = f
		bU = bB
		dX = 3147
		dY = a5
		dZ = N
		d0 = ie
		goto o
	}
	ig = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ig {
		goto bg
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = ih
	if ih != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
bg:
	nO = *(*int32)(unsafe.Add(a, uint32(N)+4))
	nP = m.G43
	if nO == nP {
		goto c7
	}
	et = 0
	im = b + 48 | 4
	in = -2147483645
	cy = N
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cx
	nQ = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nR
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a5
	dG = Fn399(m, cy, im, in)
	a = m.M
	Fn368(m, et)
	a = m.M
	io = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < io {
		goto bh
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = ip
	if ip != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bh:
	iq = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < iq {
		goto bi
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = ir
	if ir != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
bi:
	is = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < is {
		goto bj
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = it
	if it != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
bj:
	if dG == 0 {
		goto an
	}
	iu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iu {
		dT = dG
		goto p
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = iv
	z = 0
	if iv == z {
		cK = dG
		cL = z
		cM = z
		cN = z
		cO = z
		cP = z
		cQ = z
		goto l
	}
	o = dG
	Q = z
	R = z
	S = z
	T = z
	U = z
	V = z
	goto f
c7:
	er = *(*int32)(unsafe.Add(a, uint32(N)+8))
	es = *(*int32)(unsafe.Add(a, uint32(N)+12))
	ii = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < ii {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(es))) = ii + 1
c9:
	ij = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < ij {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(er))) = ij + 1
da:
	ik = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ik {
		goto bk
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = il
	if il != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bk:
	et = es
	im = b + 48
	in = 4
	cy = er
	goto c8
c6:
	nU = *(*int32)(unsafe.Add(a, uint32(an)+4))
	nV = m.G43
	if nU == nV {
		goto db
	}
	cz = an
	ew = 0
	iB = b + 52
	iC = -2147483647
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ew
	g = Fn399(m, cz, iB, iC)
	a = m.M
	Fn368(m, ew)
	a = m.M
	iD = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < iD {
		goto bl
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = iE
	if iE != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
bl:
	ex = 0
	if g == ex {
		W = ex
		X = iw
		goto c
	}
	nW = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[26])))
	nX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	iG = *(*int32)(unsafe.Add(a, uint32(nX)+72))
	if iG == 0 {
		goto dd
	}
	nY = m.T0[iG].(func(*base.Module, int32, int32) int32)(m, g, iF)
	a = m.M
	ae = nY
de:
	if ae != 0 {
		goto df
	}
	cA = 0
	A = cA
	B = c
	C = d
	D = e
	E = ex
	F = f
	G = cA
	H = 3151
	I = cA
	J = cA
	K = cA
	L = g
	goto a
db:
	eu = *(*int32)(unsafe.Add(a, uint32(an)+8))
	ev = *(*int32)(unsafe.Add(a, uint32(an)+12))
	ix = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < ix {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(ev))) = ix + 1
dg:
	iy = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < iy {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(eu))) = iy + 1
dh:
	iz = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < iz {
		goto bm
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = iA
	if iA != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bm:
	cz = eu
	ew = ev
	iB = b + 48
	iC = 2
	goto dc
dd:
	nZ = m.Env.PyObject_GetAttr(m, g, iF)
	a = m.M
	ae = nZ
	goto de
df:
	n0 = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[27])))
	n1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	iI = *(*int32)(unsafe.Add(a, uint32(n1)+72))
	if iI == 0 {
		goto di
	}
	n2 = m.T0[iI].(func(*base.Module, int32, int32) int32)(m, g, iH)
	a = m.M
	k = n2
dj:
	if k != 0 {
		goto dk
	}
	bC = 0
	c6 = bC
	c7 = c
	c8 = d
	c9 = e
	da = f
	db = bC
	dc = 3151
	dd = bC
	de = bC
	df = bC
	dg = bC
	dh = g
	di = ae
	goto G
di:
	n3 = m.Env.PyObject_GetAttr(m, g, iH)
	a = m.M
	k = n3
	goto dj
dk:
	n4 = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[45])))
	n5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	iK = *(*int32)(unsafe.Add(a, uint32(n5)+72))
	if iK == 0 {
		goto dl
	}
	n6 = m.T0[iK].(func(*base.Module, int32, int32) int32)(m, g, iJ)
	a = m.M
	a6 = n6
dm:
	if a6 != 0 {
		goto dn
	}
	kf = 0
	kg = 3152
	goto ao
dl:
	n7 = m.Env.PyObject_GetAttr(m, g, iJ)
	a = m.M
	a6 = n7
	goto dm
dn:
	iL = 0
	n8 = m.G1
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[37])))
	iM = Fn546(m, a6, n9, 1)
	a = m.M
	if !(iL <= iM) {
		iN = 0
		dO = iN
		dP = 3152
		dQ = iL
		bJ = a6
		dR = iN
		dS = ae
		goto q
	}
	iO = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < iO {
		goto bn
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = iP
	if iP != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bn:
	if iM != 0 {
		goto do
	}
	i = ae
M:
	oa = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[40])))
	iS = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < iS {
		ez = ey
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(ey))) = iS + 1
	ob = m.G1
	oc = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[40])))
	ez = oc
dp:
	od = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[46])))
	iT = Fn382(m, oe)
	a = m.M
	if iT != 0 {
		goto dq
	}
	eA = 0
	A = ez
	B = c
	C = d
	D = e
	E = eA
	F = f
	G = eA
	H = 3160
	I = eA
	J = k
	K = i
	L = g
	goto a
do:
	dH = m.Env.PyNumber_Negative(m, ae)
	a = m.M
	if dH == 0 {
		kf = 0
		kg = 3153
		goto ao
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < iQ {
		i = dH
		goto M
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = iR
	if iR != 0 {
		i = dH
		goto M
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	i = dH
	goto M
dq:
	iU = b + 48 | 4
	eB = 0
	j = ez
	ai = iT
	ao = eB
	ap = eB
dr:
	cB = Fn625(m, e, j)
	a = m.M
	if cB != 0 {
		goto ds
	}
	as = j
	at = c
	au = d
	av = e
	aw = f
	ax = ao
	ay = 3160
	az = eB
	aA = ap
	aB = k
	aC = i
	aD = g
	aE = ai
	aF = 0
	goto h
dt:
	jO = 3165
	oL = m.G1
	oM = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[29])))
	aj = Fn382(m, oM)
	a = m.M
	if aj == 0 {
		dL = cD
		dM = jO
		goto s
	}
	oN = *(*int32)(unsafe.Add(a, uint32(h)+4))
	oO = m.G17
	if oN != oO {
		goto du
	}
	jP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < jP {
		bI = h
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = jP + 1
	bI = h
	goto J
dv:
	A = eJ
	B = c
	C = d
	D = e
	E = cD
	F = f
	G = p
	H = i5
	I = h
	J = k
	K = i
	L = g
	goto a
ds:
	of = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	og = m.G43
	if of == og {
		goto dw
	}
	eE = 0
	iZ = -2147483645
	i0 = iU
	cC = ai
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eE
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cB
	n = Fn399(m, cC, i0, iZ)
	a = m.M
	Fn368(m, eE)
	a = m.M
	i1 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < i1 {
		goto bo
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = i2
	if i2 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
bo:
	i3 = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < i3 {
		goto bp
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = i4
	if i4 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
bp:
	cD = 0
	i5 = 3160
	if n != 0 {
		goto dy
	}
	A = j
	B = c
	C = d
	D = e
	E = cD
	F = f
	G = ao
	H = i5
	I = ap
	J = k
	K = i
	L = g
	goto a
dw:
	eC = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	eD = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	iV = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < iV {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(eD))) = iV + 1
dz:
	iW = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < iW {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(eC))) = iW + 1
dA:
	iX = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < iX {
		goto bq
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = iY
	if iY != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bq:
	eE = eD
	iZ = 4
	i0 = b + 48
	cC = eC
	goto dx
dy:
	i6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	oh = m.G21
	if i6 == oh {
		goto dB
	}
	oi = m.G20
	if i6 != oi {
		goto dC
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if i7 != 2 {
		cE = i7
		goto br
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dI = *(*int32)(unsafe.Add(a, uint32(i8)))
	i9 = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < i9 {
		ja = i8
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(dI))) = i9 + 1
	oj = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ja = oj
dD:
	eF = *(*int32)(unsafe.Add(a, uint32(ja)+4))
	jb = *(*int32)(unsafe.Add(a, uint32(eF)))
	if jb <= 1073741823 {
		jh = jb
		eH = eF
		ji = dI
		goto bs
	}
	cF = eF
	cG = dI
bt:
	jj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < jj {
		p = cF
		h = cG
		goto u
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = jk
	if jk == 0 {
		jp = n
		jq = cF
		jr = cG
		goto bu
	}
	p = cF
	h = cG
u:
	Fn368(m, ap)
	a = m.M
	Fn368(m, ao)
	a = m.M
	ou = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ov = m.G17
	if ou != ov {
		goto dE
	}
	js = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < js {
		a8 = h
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = js + 1
	a8 = h
bv:
	ju = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	if ju == -1 {
		dN = a8
		goto r
	}
	jv = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < jv {
		goto bw
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = jw
	if jw != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bw:
	bD = m.Env.PyLong_FromSsize_t(m, ju)
	a = m.M
	if bD == 0 {
		goto as
	}
	bE = Fn676(m, bD, e)
	a = m.M
	if bE == 0 {
		dN = bD
		goto r
	}
	jx = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < jx {
		goto bx
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = jy
	if jy != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
bx:
	ow = m.G1
	ox = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[37])))
	bF = Fn393(m, bE, ox, 1, 0)
	a = m.M
	if bF != 0 {
		goto dF
	}
	b7 = j
	b8 = c
	b9 = d
	ca = e
	cb = f
	cc = p
	cd = 3161
	ce = bE
	cf = h
	cg = k
	ch = i
	ci = g
	goto m
bu:
	m.Env.X_Py_Dealloc(m, jp)
	a = m.M
	p = jq
	h = jr
	goto u
dG:
	jl = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < jl {
		goto by
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = jm
	if jm != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
by:
	or = *(*int32)(unsafe.Add(a, uint32(O)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(or)+112))
	a7 = m.T0[eI].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	if a7 != 0 {
		goto dH
	}
	j6 = 0
	goto aq
bz:
	dO = j
	dP = 3160
	dQ = ao
	bJ = n
	dR = ap
	dS = i
	goto q
dC:
	O = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if O != 0 {
		goto dG
	}
	goto bz
bs:
	*(*int32)(unsafe.Add(a, uint32(eH))) = jh + 1
	cF = eH
	cG = ji
	goto bt
dI:
	dJ = *(*int32)(unsafe.Add(a, uint32(n)+16))
	jf = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < jf {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = jf + 1
dJ:
	eG = *(*int32)(unsafe.Add(a, uint32(n)+20))
	jg = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741824 <= jg {
		cF = eG
		cG = dJ
		goto bt
	}
	jh = jg
	eH = eG
	ji = dJ
	goto bs
br:
	if cE < 3 {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	ok = m.G1
	ol = m.G25
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	on = m.Env.PyErr_Format(m, om, ok+123429, b)
	a = m.M
	goto bz
dB:
	jc = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if jc == 2 {
		goto dI
	}
	cE = jc
	goto br
dK:
	if cE < 0 {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cE
	jd = m.G1
	if cE == 1 {
		goto dM
	}
	je = 30434
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = jd + je
	oo = m.G25
	op = *(*int32)(unsafe.Add(a, uint32(oo)))
	oq = m.Env.PyErr_Format(m, op, jd+59554, b+16)
	a = m.M
dL:
	dO = j
	dP = 3160
	dQ = ao
	bJ = n
	dR = ap
	dS = i
	goto q
dM:
	je = 123923
	goto dN
dH:
	cH = m.T0[eI].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	if cH == 0 {
		j6 = 1
		goto aq
	}
	os = m.T0[eI].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	ot = Fn556(m, os)
	a = m.M
	if !(0 <= ot) {
		as = j
		at = c
		au = d
		av = e
		aw = f
		ax = ao
		ay = 3160
		az = cH
		aA = ap
		aB = k
		aC = i
		aD = g
		aE = a7
		aF = O
		goto h
	}
	jn = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < jn {
		p = cH
		h = a7
		goto u
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = jo
	if jo != 0 {
		p = cH
		h = a7
		goto u
	}
	jp = O
	jq = cH
	jr = a7
	goto bu
dE:
	jt = m.Env.PyObject_Str(m, h)
	a = m.M
	if jt == 0 {
		goto as
	}
	a8 = jt
	goto bv
dF:
	jz = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < jz {
		goto bA
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = jA
	if jA != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
bA:
	oy = m.G1
	oz = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[28])))
	oA = m.G5
	bG = m.Env.PyNumber_Power(m, oz, bF, oA)
	a = m.M
	if bG == 0 {
		dN = bF
		goto r
	}
	jB = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < jB {
		goto bB
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = jC
	if jC != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
bB:
	oB = m.G1
	oC = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[47])))
	bH = Fn568(m, oC, bG, 5)
	a = m.M
	if bH == 0 {
		b7 = j
		b8 = c
		b9 = d
		ca = e
		cb = f
		cc = p
		cd = 3161
		ce = bG
		cf = h
		cg = k
		ch = i
		ci = g
		goto m
	}
	jD = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < jD {
		goto bC
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = jE
	if jE != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
bC:
	af = m.Env.PyNumber_Remainder(m, h, bH)
	a = m.M
	if af == 0 {
		dN = bH
		goto r
	}
	jF = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < jF {
		goto bD
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = jG
	if jG != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
bD:
	oD = m.G31
	if af == oD {
		goto bE
	}
	oE = m.G30
	if af == oE {
		goto bE
	}
	oF = m.G5
	if af != oF {
		goto dO
	}
bE:
	oG = m.G31
	jI = base.B2i32(af == oG)
dP:
	jJ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < jJ {
		goto bF
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = jK
	if jK != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bF:
	if jI != 0 {
		goto dt
	}
	oH = m.G1
	oI = *(*int32)(unsafe.Add(a, uint32(oH)+uint32(_consts[40])))
	eJ = Fn547(m, j, oI, 3, 1)
	a = m.M
	if eJ != 0 {
		goto dQ
	}
	dL = cD
	dM = 3163
	goto s
dO:
	jH = m.Env.PyObject_IsTrue(m, af)
	a = m.M
	if 0 <= jH {
		jI = jH
		goto dP
	}
	bV = j
	bW = c
	bX = d
	bY = e
	bZ = f
	b0 = p
	b1 = 3161
	b2 = af
	b3 = h
	b4 = k
	b5 = i
	b6 = g
	goto k
dQ:
	jL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < jL {
		goto bG
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = jM
	if jM != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bG:
	oJ = m.G1
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[46])))
	jN = Fn382(m, oK)
	a = m.M
	if jN != 0 {
		j = eJ
		ai = jN
		ao = p
		ap = h
		goto dr
	}
	goto dv
du:
	jQ = m.Env.PyObject_Str(m, h)
	a = m.M
	if jQ != 0 {
		bI = jQ
		goto J
	}
	jR = 0
	as = j
	at = c
	au = d
	av = e
	aw = f
	ax = p
	ay = 3165
	az = jR
	aA = h
	aB = k
	aC = i
	aD = g
	aE = aj
	aF = jR
	goto h
b1:
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = jT
	P = 0
	if jT != 0 {
		a9 = P
		ba = c
		bb = b
		bc = q
		bd = r
		be = s
		bf = P
		cj = t
		bg = P
		bh = P
		bi = P
		bj = P
		goto g
	}
	kS = c
	kT = b
	kU = q
	kV = r
	kW = P
	kX = s
	kY = P
	kZ = t
	k0 = u
	k1 = P
	k2 = P
	k3 = P
	k4 = P
	goto V
bY:
	eK = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	eL = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	jU = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < jU {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(eL))) = jU + 1
dR:
	jV = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < jV {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(eK))) = jV + 1
dS:
	jW = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < jW {
		goto bH
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = jX
	if jX != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bH:
	eM = eL
	jY = 4
	cJ = eK
	jZ = b + 48
	goto bZ
b0:
	j4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j4 {
		o = dK
		Q = k
		R = i
		S = g
		T = p
		U = h
		V = j
		goto f
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j5
	if j5 != 0 {
		o = dK
		Q = k
		R = i
		S = g
		T = p
		U = h
		V = j
		goto f
	}
	cK = dK
	cL = k
	cM = i
	cN = g
	cO = p
	cP = h
	cQ = j
	goto l
bW:
	ka = 123923
	goto bX
bU:
	ko = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ko {
		goto bI
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = kp
	if kp != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bI:
	kq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < kq {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = kq + 1
dT:
	oZ = m.G1
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[48])))
	cR = Fn382(m, o0)
	a = m.M
	if cR == 0 {
		kr = 0
		as = V
		at = v
		au = o
		av = e
		aw = f
		ax = T
		ay = 3170
		az = kr
		aA = U
		aB = Q
		aC = R
		aD = S
		aE = v
		aF = kr
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v
	o1 = m.G1
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cR
	ks = 0
	bM = m.Env.PyObject_VectorcallMethod(m, o2, b+48, int32(-2147483646), ks)
	a = m.M
	Fn368(m, v)
	a = m.M
	kt = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < kt {
		goto bJ
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = ku
	if ku != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
bJ:
	if bM != 0 {
		goto dU
	}
	kC = ks
	kD = 3170
dV:
	A = V
	B = v
	C = o
	D = e
	E = kC
	F = f
	G = T
	H = kD
	I = U
	J = Q
	K = R
	L = S
	goto a
dU:
	kv = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < kv {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = kv + 1
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o
	o3 = m.G1
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[50])))
	bN = m.Env.PyObject_VectorcallMethod(m, o4, b+48, int32(-2147483646), int32(0))
	a = m.M
	Fn368(m, o)
	a = m.M
	if bN == 0 {
		kC = bM
		kD = 3171
		goto dV
	}
	kw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < kw {
		goto bK
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = kx
	if kx != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bK:
	o5 = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[51])))
	o6 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	kz = *(*int32)(unsafe.Add(a, uint32(o6)+76))
	if kz == 0 {
		goto dX
	}
	o7 = m.T0[kz].(func(*base.Module, int32, int32, int32) int32)(m, v, ky, bM)
	a = m.M
	kA = o7
dY:
	if 0 <= kA {
		goto dZ
	}
	A = V
	B = v
	C = bN
	D = e
	E = bM
	F = f
	G = T
	H = 3172
	I = U
	J = Q
	K = R
	L = S
	goto a
dX:
	o8 = m.Env.PyObject_SetAttr(m, v, ky, bM)
	a = m.M
	kA = o8
	goto dY
dZ:
	kB = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < kB {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = kB + 1
d0:
	aK = V
	aL = v
	aM = b
	ag = bN
	aN = e
	aO = bM
	aP = f
	aQ = T
	aR = bN
	aS = U
	aT = Q
	aU = R
	aV = S
	goto d
}
func Fn2924(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, aO, b, d, aP, aQ, H, aR, aS, aT, I, aU, x, aV, q, J int32
	var K, aW, aX, aY, L, N, f, aZ, O, a0, P, a1, a2, g, Q, R int32
	var a3, a4, y, z, S, T, U, V, h, W, X, e, a5, a6, a7, a8 int32
	var a9, ba, bb, bc, Y, bd, be, j, Z, r, aa, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, bf, t, ak, al, A, am, bg, B, bh, s, an, ao int32
	var bi, bj, bk, ap, u, aq, ar, i, bl, bm, C, D, as, at, au, av int32
	var k, p, aw, ax, bn, l, ay, az, aA, aB, aC, aD, aE, aF, v, aG int32
	var aH, E, w, F, aI, aJ, n, o, aK, aL, c, bo, aM, bp, aN int32
	var bq int64
	G = 0
	aO = m.G0
	b = aO - 48
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aP {
	case 0:
		goto w
	case 1:
		goto x
	default:
		aN = G
	}
y:
	m.G0 = b + 48
	return aN
j:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aN = bp
	goto y
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2386(m, l0)
	a = m.M
	goto j
a:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bo == 0 {
		goto b
	}
	Fn2880(m, 0)
	a = m.M
	aM = m.G1
	Fn2373(m, aM+80554, c, aM+2299)
	a = m.M
	goto b
c:
	aK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aK {
		c = o
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aL
	if aL != 0 {
		c = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	c = o
	goto a
k:
	aI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aI {
		goto l
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aJ
	if aJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	if E == 0 {
		c = F
		goto a
	}
	n = E
	o = F
	goto c
d:
	bl = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bm = m.G43
	if bl == bm {
		goto z
	}
	k = 0
	p = i
	aw = b + 4
	ax = -2147483647
A:
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	bq = *(*int64)(unsafe.Add(a, uint32(d)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = bq
	bn = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[56])))
	if l == 0 {
		goto B
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ay {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ay + 1
C:
	az = m.Env.PyObject_Vectorcall(m, p, aw, ax, l)
	a = m.M
	if k == 0 {
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aA {
		goto e
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aB
	if aB != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
e:
	aC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aC {
		goto m
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aD
	if aD != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aE {
		goto n
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aF
	if aF != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	if az != 0 {
		goto D
	}
	c = 243
	goto a
E:
	u = 231
	if e == 0 {
		n = h
		o = u
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		n = h
		o = u
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		n = h
		o = u
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	n = h
	o = u
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = A
	am = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[52])))
	B = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[57])))
	bh = *(*int32)(unsafe.Add(a, uint32(B)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bg, B, bh)
	a = m.M
	if s == 0 {
		goto F
	}
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < an {
		i = s
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = an + 1
	i = s
	goto d
g:
	aZ = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[54])))
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	P = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if P == 0 {
		goto G
	}
	a1 = m.T0[P].(func(*base.Module, int32, int32) int32)(m, f, O)
	a = m.M
	g = a1
H:
	if g != 0 {
		goto I
	}
	E = 0
	w = f
	F = 231
	goto k
x:
	if l2 != 0 {
		goto J
	}
	c = 231
	goto a
w:
	aQ = m.G5
	if l2 == aQ {
		goto K
	}
	H = 206
	if l2 == 0 {
		c = H
		goto a
	}
	aR = m.G1
	aS = m.G10
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	m.Env.PyErr_SetString(m, aT, aR+78268)
	a = m.M
	c = H
	goto a
K:
	I = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[52])))
	x = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[53])))
	aV = *(*int32)(unsafe.Add(a, uint32(x)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, aU, x, aV)
	a = m.M
	if q == 0 {
		goto L
	}
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < J {
		f = q
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = J + 1
	f = q
	goto g
L:
	K = m.Env.PyErr_Occurred(m)
	a = m.M
	if K == 0 {
		goto o
	}
	aW = m.G11
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_GivenExceptionMatches(m, K, aX)
	a = m.M
	if aY != 0 {
		goto M
	}
	c = 231
	goto a
o:
	L = Fn2376(m, x)
	a = m.M
	if L != 0 {
		f = L
		goto g
	}
	c = 231
	goto a
M:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
J:
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < N {
		A = l2
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = N + 1
	A = l2
	goto f
G:
	a2 = m.Env.PyObject_GetAttr(m, f, O)
	a = m.M
	g = a2
	goto H
I:
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Q {
		goto p
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	if R != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a4 = m.G43
	if a3 == a4 {
		goto N
	}
	h = g
	W = -2147483639
	X = b | 4
	e = 0
O:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bb
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Y = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = be
	j = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[56])))
	if j == 0 {
		goto E
	}
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Z {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = Z + 1
P:
	r = m.Env.PyObject_Vectorcall(m, h, X, W, j)
	a = m.M
	if e == 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto h
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	if ab != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ac {
		goto q
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ad
	if ad != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ae {
		goto r
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	if af != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	ag = 231
	if r == 0 {
		c = ag
		goto a
	}
	ah = Fn2879(m, l0, r, b+44)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ai {
		goto s
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aj
	if aj != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
s:
	if ah == 1 {
		goto Q
	}
	if ah != 0 {
		c = ag
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	A = bf
	goto f
N:
	y = *(*int32)(unsafe.Add(a, uint32(g)+8))
	z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	S = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < S {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = S + 1
R:
	T = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < T {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = T + 1
S:
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < U {
		goto t
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	if V != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	h = y
	W = 10
	X = b
	e = z
	goto O
Q:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ak {
		goto i
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = al
	if al != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto j
F:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto u
	}
	bi = m.G11
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_GivenExceptionMatches(m, ao, bj)
	a = m.M
	if bk != 0 {
		goto T
	}
	c = 243
	goto a
u:
	ap = Fn2376(m, B)
	a = m.M
	if ap != 0 {
		i = ap
		goto d
	}
	c = 243
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
z:
	C = *(*int32)(unsafe.Add(a, uint32(i)+8))
	D = *(*int32)(unsafe.Add(a, uint32(i)+12))
	as = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < as {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = as + 1
U:
	at = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < at {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = at + 1
V:
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < au {
		goto v
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = av
	if av != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	k = D
	p = C
	aw = b
	ax = 2
	goto A
B:
	E = k
	w = p
	F = 243
	goto k
D:
	v = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = az
	if v == 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aG {
		goto b
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aH
	if aH != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto b
}
func Fn8484(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, jD, b, c, jE, jF, dK, jG, jH, jI, jJ, cI, aA, jK, dL, cJ int32
	var dM, cK, dN, jL, aM, aN, aO, jM, ag, dO, jN, jO, jP, dP, jQ, jR int32
	var jS, aP, dQ, dR, dS, dT, dU, bP, dV, dW, dX, dY, dZ, cL, d0, d1 int32
	var ah, ai, aj, jT, bQ, d2, jU, jV, jW, jX, d3, jY, d4, jZ, j0, V int32
	var j1, d5, j2, d6, j3, j4, d7, cM, j5, j6, j7, j8, cN, cO, cP, cQ int32
	var d8, d9, cR, cS, cT, ea, eb, ec, ed, aB, j9, ka, kb, kc, kd, ke int32
	var ee, ef, kf, kg, bd, eg, eh, ei, ej, ek, kh, be, bf, bg, bR, el int32
	var em, N, n, o, p, en, eo, ki, kj, s, ep, eq, er, kk, kl, es int32
	var et, bS, eu, km, ev, bT, ew, ex, bh, kn, ko, kp, kq, ey, ez, eA int32
	var kr, ks, kt, bi, eB, bj, eC, bk, bl, eD, E, bU, eE, eF, cU, ku int32
	var cV, aQ, bm, eG, eH, eI, kv, eJ, eK, kw, kx, ky, kz, kA, eL, eM int32
	var eN, eO, eP, eQ, eR, eS, eT, ak, bn, bo, cW, eU, kB, O, eV, kC int32
	var kD, eW, kE, kF, eX, eY, eZ, e0, e1, kG, e2, kH, bp, kI, kJ, kK int32
	var cX, bq, kL, kM, aR, e3, e4, bV, kN, kO, aS, e5, e6, e7, e8, cY int32
	var e9, fa, fb, fc, kP, al, fd, kQ, kR, kS, fe, aT, kT, kU, ff, cZ int32
	var br, kV, kW, aU, fg, fh, fi, fj, fk, fl, fm, fn, fo, kX, bW, fp int32
	var fq, c0, aV, aW, aX, fr, fs, ft, fu, fv, fw, fx, fy, fz, kY, c1 int32
	var kZ, bs, fA, fB, k0, k1, k2, c2, aC, k3, fC, k4, fD, k5, k6, P int32
	var fE, fF, fG, fH, k7, k8, bX, bY, fI, fJ, fK, fL, fM, bt, aY, fN int32
	var k9, L, fO, fP, fQ, fR, fS, la, aD, lb, am, lc, c3, ld, le, lf int32
	var c4, lg, lh, li, fT, lj, fU, W, lk, ll, lm, ln, lo, c5, fV, fW int32
	var fX, aE, lp, lq, lr, ls, lt, lu, c6, c7, aZ, bZ, fY, lv, fZ, f0 int32
	var f1, i, j, k, l, b0, f2, f3, f, y, g, h, f4, b1, f5, f6 int32
	var f7, b2, f8, f9, ga, b3, gb, gc, gd, ge, lw, aF, an, lx, gf, ly int32
	var lz, lA, lB, lC, c8, gg, c9, gh, lD, gi, da, gj, lE, lF, db, gk int32
	var dc, gl, gm, ao, gn, lG, lH, lI, gp, lJ, gq, gr, gs, lK, lL, lM int32
	var lN, lO, b4, gt, gu, gv, gw, gx, lP, dd, aG, lQ, gy, de, gz, df int32
	var gA, lR, gB, lS, ap, gC, lT, lU, lV, gD, gE, lW, lX, bu, gF, gG int32
	var gH, gI, dg, gJ, lY, dh, lZ, bv, gK, gL, l3, l4, l5, di, aq, l6 int32
	var l7, b5, b6, gM, gN, gO, gP, bw, gQ, a0, gR, l8, l9, aH, gS, gT int32
	var gU, gV, gW, gX, gY, gZ, g0, ma, b7, bx, mb, X, mc, md, Y, me int32
	var mf, b8, dj, g1, g2, g3, g4, by, g5, dk, g6, bz, g7, g8, g9, ha int32
	var hb, hc, hd, mg, bA, he, mh, mi, mj, hf, b9, mk, ml, bB, hg, hh int32
	var hi, dl, hj, hk, mm, ca, cb, cc, ar, bC, hl, hm, hn, cd, ho, hp int32
	var hq, ce, hr, hs, ht, mn, hu, mo, hv, mp, mq, mr, ms, mt, mu, mv int32
	var mw, mx, my, bD, bE, bF, aI, cf, hw, dm, dn, do, bG, Z, hx, hy int32
	var hz, hA, mz, mA, mB, mC, mD, dp, hB, hC, mE, dq, mF, mG, mH, mI int32
	var mJ, hD, mK, mL, mM, mN, aJ, hE, hF, hG, hH, hI, hJ, dr, mO, mP int32
	var mQ, ds, dt, du, cg, hK, hL, hM, ch, hN, hO, hP, ci, hQ, hR, a1 int32
	var a2, a3, aa, ab, ac, ad, cj, hS, hT, F, Q, q, G, H, as, I int32
	var J, hU, ck, hV, hW, hX, cl, hY, hZ, h0, dv, mR, aK, at, mS, h1 int32
	var mT, mU, mV, mW, mX, dw, h2, dx, h3, mY, h4, dy, h5, mZ, m0, dz int32
	var h6, h7, cm, h8, h9, ia, cn, m1, co, cp, ib, ic, id, ie, ig, ih int32
	var R, e, K, S, T, U, ii, ij, m2, dA, m3, bH, ik, il, m4, m5 int32
	var m6, dB, au, m7, m8, cq, cr, im, in, io, ip, a4, bI, iq, ir, is int32
	var a5, it, iu, iv, iw, ix, iy, m9, iz, iA, iB, iC, na, nb, nc, nd int32
	var dC, iD, ne, dD, nf, bJ, iE, iF, ng, nh, ni, dE, a6, iG, nj, iH int32
	var iI, iJ, cs, nk, ct, cu, iK, iL, iM, iN, iO, iP, z, d, v, A int32
	var B, C, D, a7, a8, cv, iQ, iR, iS, cw, iT, iU, iV, ae, bK, nl int32
	var iW, iX, dF, iY, bL, iZ, dG, i0, a9, dH, bM, dI, i1, i2, i3, i4 int32
	var cx, i5, i6, i7, i8, i9, ja, ba, cy, cz, nm, nn, cA, jb, jc, jd int32
	var je, jf, jg, bN, av, af, aw, bO, ax, ay, az, jh, cB, ji, jj, jk int32
	var jl, jm, jn, t, w, r, x, cC, jo, jp, cD, jq, jr, cE, js, jt int32
	var cF, ju, jv, cG, jw, jx, cH, jy, jz, no, jA, aL, bb, bc, np, jB int32
	var jC int32
	var dJ int64
	_, _, _, _, _, _, _, _, _, _, _ = jP, jW, kq, kt, ky, kS, lI, lM, lV, mj, nn
	u = 0
	jD = m.G0
	b = jD - 224
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = u
	jE = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch jE {
	case 0:
		goto bv
	case 1:
		goto bw
	case 2:
		goto bx
	case 3:
		goto by
	case 4:
		goto bz
	default:
		jB = b
		jC = u
	}
bA:
	m.G0 = jB + 224
	return jC
h:
	np = *(*int32)(unsafe.Add(a, uint32(bc)+220))
	jB = bc
	jC = np
	goto bA
e:
	*(*int32)(unsafe.Add(a, uint32(aL)+56)) = -1
	Fn8363(m, aL)
	a = m.M
	bc = bb
	goto h
b:
	cC = *(*int32)(unsafe.Add(a, uint32(r)+216))
	if cC == 0 {
		goto u
	}
	jo = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < jo {
		goto u
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = jp
	if jp != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
u:
	cD = *(*int32)(unsafe.Add(a, uint32(r)+212))
	if cD == 0 {
		goto v
	}
	jq = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < jq {
		goto v
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = jr
	if jr != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
v:
	cE = *(*int32)(unsafe.Add(a, uint32(r)+208))
	if cE == 0 {
		goto w
	}
	js = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < js {
		goto w
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = jt
	if jt != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
w:
	cF = *(*int32)(unsafe.Add(a, uint32(r)+204))
	if cF == 0 {
		goto x
	}
	ju = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < ju {
		goto x
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = jv
	if jv != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
x:
	cG = *(*int32)(unsafe.Add(a, uint32(r)+200))
	if cG == 0 {
		goto y
	}
	jw = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < jw {
		goto y
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = jx
	if jx != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
y:
	cH = *(*int32)(unsafe.Add(a, uint32(r)+184))
	if cH == 0 {
		goto z
	}
	jy = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < jy {
		goto z
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = jz
	if jz != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
z:
	no = *(*int32)(unsafe.Add(a, uint32(w)+88))
	if no == 0 {
		aL = t
		bb = r
		goto e
	}
	jA = m.G1
	Fn8476(m)
	a = m.M
	Fn8352(m, jA+86290, x, jA+1148)
	a = m.M
	aL = t
	bb = r
	goto e
i:
	jh = *(*int32)(unsafe.Add(a, uint32(af)+92))
	cB = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = bO
	if cB == 0 {
		goto A
	}
	ji = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < ji {
		goto A
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = jj
	if jj != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
A:
	if ay == 0 {
		goto B
	}
	jk = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < jk {
		goto B
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = jl
	if jl != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
B:
	if az == 0 {
		t = av
		w = af
		r = aw
		x = ax
		goto b
	}
	jm = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < jm {
		t = av
		w = af
		r = aw
		x = ax
		goto b
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = jn
	if jn != 0 {
		t = av
		w = af
		r = aw
		x = ax
		goto b
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	t = av
	w = af
	r = aw
	x = ax
	goto b
c:
	a7 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = a8
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = a8
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = a8
	*(*int32)(unsafe.Add(a, uint32(d)+172)) = a8
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = a8
	cv = *(*int32)(unsafe.Add(a, uint32(d)+200))
	if cv == a8 {
		goto C
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < iQ {
		goto C
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = iR
	if iR != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
C:
	iS = 0
	*(*int32)(unsafe.Add(a, uint32(d)+200)) = iS
	cw = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if cw == iS {
		goto D
	}
	iT = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < iT {
		goto D
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = iU
	if iU != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
D:
	iV = *(*int32)(unsafe.Add(a, uint32(a7)+92))
	ae = *(*int32)(unsafe.Add(a, uint32(iV)))
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(iV))) = bK
	*(*int32)(unsafe.Add(a, uint32(d)+216)) = bK
	*(*int32)(unsafe.Add(a, uint32(d)+184)) = bK
	if ae == bK {
		goto bB
	}
	nl = m.G5
	if ae != nl {
		goto bC
	}
bB:
	if ae == 0 {
		goto E
	}
	iW = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < iW {
		goto E
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = iX
	if iX != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
E:
	i0 = 0
	a9 = i0
	dH = bK
	bM = i0
bD:
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = a9
	*(*int32)(unsafe.Add(a, uint32(d)+172)) = dH
	Fn8458(m, a7, d+188, d+192, d+196)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(v)+12))
	i1 = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < i1 {
		goto ar
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = i2
	if i2 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
ar:
	i3 = 0
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = i3
	i4 = *(*int32)(unsafe.Add(a, uint32(a7)+92))
	cx = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = dH
	if cx == i3 {
		goto F
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < i5 {
		goto F
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = i6
	if i6 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
F:
	if bM == 0 {
		goto G
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < i7 {
		goto G
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = i8
	if i8 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
G:
	if a9 == 0 {
		goto H
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < i9 {
		goto H
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ja
	if ja != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
H:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+196))
	cy = *(*int32)(unsafe.Add(a, uint32(d)+188))
	cz = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if cz == 0 {
		goto as
	}
	nm = *(*int32)(unsafe.Add(a, uint32(cz)+20))
	if nm == ba {
		goto as
	}
	nn = m.Env.PyException_SetTraceback(m, cz, ba)
	a = m.M
as:
	cA = *(*int32)(unsafe.Add(a, uint32(a7)+88))
	*(*int32)(unsafe.Add(a, uint32(a7)+88)) = cz
	if cA == 0 {
		goto I
	}
	jb = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < jb {
		goto I
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = jc
	if jc != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
I:
	if cy == 0 {
		goto J
	}
	jd = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < jd {
		goto J
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = je
	if je != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
J:
	if ba == 0 {
		goto K
	}
	jf = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < jf {
		goto K
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = jg
	if jg != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
K:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = bN
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = bN
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = bN
	*(*int32)(unsafe.Add(a, uint32(d)+172)) = bN
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = bN
	av = z
	af = a7
	aw = d
	bO = A
	ax = B
	ay = C
	az = D
	goto i
n:
	iJ = *(*int32)(unsafe.Add(a, uint32(Q)+92))
	cs = *(*int32)(unsafe.Add(a, uint32(iJ)))
	nk = *(*int32)(unsafe.Add(a, uint32(q)+192))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = nk
	ct = *(*int32)(unsafe.Add(a, uint32(q)+188))
	cu = *(*int32)(unsafe.Add(a, uint32(q)+196))
	if cs == 0 {
		goto L
	}
	iK = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < iK {
		goto L
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = iL
	if iL != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
L:
	if cu == 0 {
		goto M
	}
	iM = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < iM {
		goto M
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = iN
	if iN != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
M:
	if ct == 0 {
		z = F
		d = q
		v = G
		A = H
		B = as
		C = I
		D = J
		goto c
	}
	iO = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < iO {
		z = F
		d = q
		v = G
		A = H
		B = as
		C = I
		D = J
		goto c
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = iP
	if iP != 0 {
		z = F
		d = q
		v = G
		A = H
		B = as
		C = I
		D = J
		goto c
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
	z = F
	d = q
	v = G
	A = H
	B = as
	C = I
	D = J
	goto c
j:
	ii = 0
	*(*int32)(unsafe.Add(a, uint32(e)+184)) = ii
	ij = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[58])))
	dA = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[59])))
	m3 = *(*int32)(unsafe.Add(a, uint32(dA)+12))
	bH = m.Env.X_PyDict_GetItem_KnownHash(m, m2, dA, m3)
	a = m.M
	if bH == ii {
		goto bE
	}
	ik = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < ik {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = ik + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(e)+216)) = bH
	au = bH
bG:
	m7 = *(*int32)(unsafe.Add(a, uint32(au)+4))
	m8 = m.G43
	if m7 == m8 {
		goto bH
	}
	a4 = 0
	bI = au
	iq = e + 164
	ir = -2147483648
bI:
	is = 0
	*(*int32)(unsafe.Add(a, uint32(e)+164)) = is
	*(*int32)(unsafe.Add(a, uint32(e)+160)) = a4
	a5 = Fn8349(m, bI, iq, ir)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = a5
	if a4 == is {
		goto N
	}
	it = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < it {
		goto N
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = iu
	if iu != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(e)+184)) = 0
	iv = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < iv {
		goto at
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = iw
	if iw != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
at:
	ix = 0
	*(*int32)(unsafe.Add(a, uint32(e)+216)) = ix
	iy = 90
	if a5 == ix {
		z = R
		d = e
		v = K
		A = S
		B = iy
		C = T
		D = U
		goto c
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	iz = m.Env.PyObject_IsInstance(m, m9, a5)
	a = m.M
	if iz == -1 {
		z = R
		d = e
		v = K
		A = S
		B = iy
		C = T
		D = U
		goto c
	}
	iA = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < iA {
		goto au
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = iB
	if iB != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
au:
	iC = 0
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = iC
	if iz == iC {
		goto bJ
	}
	na = m.Env.PyThreadState_Get(m)
	a = m.M
	nb = *(*int32)(unsafe.Add(a, uint32(e)+212))
	nc = *(*int32)(unsafe.Add(a, uint32(e)+208))
	nd = *(*int32)(unsafe.Add(a, uint32(e)+204))
	Fn8380(m, na, nb, nc, nd)
	a = m.M
	dC = 0
	*(*int32)(unsafe.Add(a, uint32(e)+208)) = dC
	*(*int32)(unsafe.Add(a, uint32(e)+212)) = dC
	*(*int32)(unsafe.Add(a, uint32(e)+204)) = dC
	z = R
	d = e
	v = K
	A = S
	B = 91
	C = T
	D = U
	goto c
k:
	hU = 0
	*(*int32)(unsafe.Add(a, uint32(q)+200)) = hU
	ck = *(*int32)(unsafe.Add(a, uint32(q)+184))
	if ck == hU {
		goto O
	}
	hV = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < hV {
		goto O
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = hW
	if hW != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
O:
	hX = 0
	*(*int32)(unsafe.Add(a, uint32(q)+184)) = hX
	cl = *(*int32)(unsafe.Add(a, uint32(q)+216))
	if cl == hX {
		goto P
	}
	hY = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < hY {
		goto P
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = hZ
	if hZ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
P:
	h0 = 0
	*(*int32)(unsafe.Add(a, uint32(q)+216)) = h0
	dv = *(*int32)(unsafe.Add(a, uint32(Q)+88))
	mR = m.G72
	if dv == h0 {
		goto n
	}
	aK = *(*int32)(unsafe.Add(a, uint32(dv)+4))
	at = *(*int32)(unsafe.Add(a, uint32(mR)))
	if aK != at {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+88)) = 0
	cm = dv
bL:
	h8 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < h8 {
		goto Q
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = h9
	if h9 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
Q:
	ia = *(*int32)(unsafe.Add(a, uint32(Q)+92))
	cn = *(*int32)(unsafe.Add(a, uint32(ia)))
	m1 = *(*int32)(unsafe.Add(a, uint32(q)+192))
	*(*int32)(unsafe.Add(a, uint32(ia))) = m1
	co = *(*int32)(unsafe.Add(a, uint32(q)+188))
	cp = *(*int32)(unsafe.Add(a, uint32(q)+196))
	if cn == 0 {
		goto R
	}
	ib = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < ib {
		goto R
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = ic
	if ic != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
R:
	if cp == 0 {
		goto S
	}
	id = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < id {
		goto S
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = ie
	if ie != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
S:
	if co == 0 {
		R = F
		e = q
		K = G
		S = H
		T = I
		U = J
		goto j
	}
	ig = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < ig {
		R = F
		e = q
		K = G
		S = H
		T = I
		U = J
		goto j
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = ih
	if ih != 0 {
		R = F
		e = q
		K = G
		S = H
		T = I
		U = J
		goto j
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
	R = F
	e = q
	K = G
	S = H
	T = I
	U = J
	goto j
f:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if cj == 0 {
		F = l0
		Q = l1
		q = b
		G = c
		H = aa
		as = ab
		I = ac
		J = ad
		goto k
	}
	hS = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < hS {
		F = l0
		Q = l1
		q = b
		G = c
		H = aa
		as = ab
		I = ac
		J = ad
		goto k
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = hT
	if hT != 0 {
		F = l0
		Q = l1
		q = b
		G = c
		H = aa
		as = ab
		I = ac
		J = ad
		goto k
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
	F = l0
	Q = l1
	q = b
	G = c
	H = aa
	as = ab
	I = ac
	J = ad
	goto k
g:
	aa = a1
	ab = 85
	ac = a2
	ad = a3
	goto f
T:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if cg == 0 {
		goto U
	}
	hK = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < hK {
		goto U
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = hL
	if hL != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
U:
	hM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = hM
	ch = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if ch == hM {
		goto V
	}
	hN = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < hN {
		goto V
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = hO
	if hO != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
V:
	hP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = hP
	ci = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if ci == hP {
		goto W
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < hQ {
		goto W
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = hR
	if hR != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	R = l0
	e = b
	K = c
	S = ds
	T = dt
	U = du
	goto j
bM:
	Fn8336(m, dm)
	a = m.M
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dr
	Fn8336(m, dn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dr
	Fn8336(m, do)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dr
	mO = *(*int32)(unsafe.Add(a, uint32(b)+180))
	mP = *(*int32)(unsafe.Add(a, uint32(b)+176))
	mQ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn8459(m, l1, mO, mP, mQ)
	a = m.M
	ds = bD
	dt = bE
	du = bF
	goto T
av:
	hI = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hI {
		aa = f
		ab = b7
		ac = g
		ad = h
		goto f
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hJ
	if hJ != 0 {
		aa = f
		ab = b7
		ac = g
		ad = h
		goto f
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	aa = f
	ab = b7
	ac = g
	ad = h
	goto f
X:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aJ
	hE = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hE {
		goto aw
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hF
	if hF != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aw:
	if aJ == 0 {
		a1 = ca
		a2 = cb
		a3 = cc
		goto g
	}
	hG = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < hG {
		goto ax
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = hH
	if hH != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	ds = ca
	dt = cb
	du = cc
	goto T
bN:
	mI = m.G1
	mJ = m.Env.Py_EnterRecursiveCall(m, mI+19374)
	a = m.M
	if mJ != 0 {
		goto ay
	}
	hD = m.T0[hv].(func(*base.Module, int32, int32, int32) int32)(m, ar, hu, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if hD != 0 {
		aJ = hD
		goto X
	}
	mK = m.Env.PyErr_Occurred(m)
	a = m.M
	if mK != 0 {
		goto ay
	}
	mL = m.G1
	mM = m.G12
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	m.Env.PyErr_SetString(m, mN, mL+55649)
	a = m.M
ay:
	aJ = 0
	goto X
o:
	cf = 0
	Fn8336(m, cf)
	a = m.M
	Fn8336(m, cf)
	a = m.M
	Fn8336(m, cf)
	a = m.M
	hw = m.G1
	Fn8352(m, hw+86264, 86, hw+1148)
	a = m.M
	Fn8458(m, l1, b+216, b+184, b+200)
	a = m.M
	dm = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = do
	bG = m.Env.PyTuple_FromArray(m, b+160, int32(3))
	a = m.M
	if bG == cf {
		goto Y
	}
	Z = Fn8387(m, aI, bG)
	a = m.M
	hx = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < hx {
		goto az
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = hy
	if hy != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
az:
	hz = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < hz {
		goto aA
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = hA
	if hA != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
aA:
	if Z == 0 {
		goto Y
	}
	mz = m.G31
	if Z == mz {
		goto aB
	}
	mA = m.G30
	if Z == mA {
		goto aB
	}
	mB = m.G5
	if Z != mB {
		goto bO
	}
aB:
	mC = m.G31
	dp = base.B2i32(Z == mC)
bP:
	hB = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hB {
		goto aC
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hC
	if hC != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aC:
	if dp < 0 {
		goto Y
	}
	if dp != 0 {
		goto bM
	}
	mE = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn8380(m, mE, dm, dn, do)
	a = m.M
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dq
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dq
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dq
Y:
	mF = *(*int32)(unsafe.Add(a, uint32(b)+180))
	mG = *(*int32)(unsafe.Add(a, uint32(b)+176))
	mH = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn8459(m, l1, mF, mG, mH)
	a = m.M
	a1 = bD
	a2 = bE
	a3 = bF
	goto g
bQ:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = g
	mq = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = mq
	mr = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = mr
	ms = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ms
	mt = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = mt
	mu = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = mu
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = X
	mv = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = mv
	mw = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = mw
	mx = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = mx
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	my = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = my
	bc = b
	goto h
aD:
	if bC == 0 {
		goto Z
	}
	hl = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < hl {
		goto Z
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = hm
	if hm != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
Z:
	hn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = hn
	cd = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if cd == hn {
		goto aa
	}
	ho = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < ho {
		goto aa
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = hp
	if hp != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
aa:
	hq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = hq
	ce = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if ce == hq {
		goto ab
	}
	hr = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < hr {
		goto ab
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = hs
	if hs != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
ab:
	ht = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ht
	if ar == ht {
		ds = ca
		dt = cb
		du = cc
		goto T
	}
	mn = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[60])))
	mo = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	hv = *(*int32)(unsafe.Add(a, uint32(mo)+64))
	if hv != 0 {
		goto bN
	}
	mp = m.Env.PyObject_Call(m, ar, hu, int32(0))
	a = m.M
	aJ = mp
	goto X
d:
	f4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = f4
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if b1 == f4 {
		goto ac
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < f5 {
		goto ac
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = f6
	if f6 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
ac:
	f7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = f7
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if b2 == f7 {
		goto ad
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < f8 {
		goto ad
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = f9
	if f9 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
ad:
	ga = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ga
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if b3 == ga {
		goto ae
	}
	gb = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < gb {
		goto ae
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = gc
	if gc != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
ae:
	gd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	lw = m.G70
	if ge == gd {
		av = l0
		af = l1
		aw = b
		bO = f
		ax = y
		ay = g
		az = h
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, uint32(ge)+4))
	an = *(*int32)(unsafe.Add(a, uint32(lw)))
	if aF == an {
		goto af
	}
	lx = *(*int32)(unsafe.Add(a, uint32(an)+4))
	gf = *(*int32)(unsafe.Add(a, uint32(lx)+84))
	if gf&67108864 == 0 {
		goto bR
	}
	ly = Fn8469(m, aF, an)
	a = m.M
	db = ly
aE:
	if db == 0 {
		av = l0
		af = l1
		aw = b
		bO = f
		ax = y
		ay = g
		az = h
		goto i
	}
af:
	gk = m.G1
	Fn8352(m, gk+86264, y, gk+1148)
	a = m.M
	Fn8458(m, l1, b+212, b+208, b+204)
	a = m.M
	dc = *(*int32)(unsafe.Add(a, uint32(b)+208))
	gl = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < gl {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = gl + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dc
	gm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(gm)+88))
	if ao != 0 {
		goto bT
	}
	gn = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = gn + 23898
	lG = m.G15
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	lI = m.Env.PyErr_Format(m, lH, gn+76954, b)
	a = m.M
	z = l0
	d = b
	v = c
	A = f
	B = 82
	C = g
	D = h
	goto c
a:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if b0 == 0 {
		f = i
		y = j
		g = k
		h = l
		goto d
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < f2 {
		f = i
		y = j
		g = k
		h = l
		goto d
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = f3
	if f3 != 0 {
		f = i
		y = j
		g = k
		h = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
	f = i
	y = j
	g = k
	h = l
	goto d
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c0
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fr
	if aW == fr {
		goto ah
	}
	fs = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fs {
		goto ah
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ft
	if ft != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
ah:
	if aV == 0 {
		goto ai
	}
	fu = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fu {
		goto ai
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fv
	if fv != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
ai:
	if aX == 0 {
		goto aj
	}
	fw = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fw {
		goto aj
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fx
	if fx != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aj:
	fy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fy
	fz = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[58])))
	c1 = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[61])))
	kZ = *(*int32)(unsafe.Add(a, uint32(c1)+12))
	bs = m.Env.X_PyDict_GetItem_KnownHash(m, kY, c1, kZ)
	a = m.M
	if bs == fy {
		goto bU
	}
	fA = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < fA {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = fA + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bs
	aC = bs
bW:
	k3 = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[62])))
	k4 = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	fD = *(*int32)(unsafe.Add(a, uint32(k4)+72))
	if fD == 0 {
		goto bX
	}
	k5 = m.T0[fD].(func(*base.Module, int32, int32) int32)(m, aC, fC)
	a = m.M
	P = k5
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = P
	fE = 95
	if P == 0 {
		t = l0
		w = l1
		r = b
		x = fE
		goto b
	}
	fF = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fF {
		goto aF
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fG
	if fG != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aF:
	fH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fH
	k7 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	k8 = m.G43
	if k7 == k8 {
		goto bZ
	}
	fM = b + 164
	bt = P
	aY = fH
	fN = -2147483647
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aY
	k9 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = k9
	L = Fn8349(m, bt, fM, fN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = L
	if aY == 0 {
		goto ak
	}
	fO = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fO {
		goto ak
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fP
	if fP != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 0
	fQ = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < fQ {
		goto aG
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = fR
	if fR != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
aG:
	fS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = fS
	if L == fS {
		t = l0
		w = l1
		r = b
		x = fE
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	la = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[63])))
	lb = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if aD != lb {
		goto b1
	}
	lc = m.G5
	if am != lc {
		goto p
	}
	aE = L
l:
	lp = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[64])))
	if lq == 0 {
		goto aH
	}
	lr = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(lr)+87)))
	if ls&64 != 0 {
		goto aH
	}
	lt = m.G23
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	c6 = 0
	Fn8385(m, lu, c6, c6, c6)
	a = m.M
	t = l0
	w = l1
	r = b
	x = 97
	goto b
al:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = N
	en = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < en {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = en + 1
b2:
	eo = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ki
	kj = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = N
	s = m.Env.PyObject_VectorcallMethod(m, kj, b+160, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = s
	ep = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ep {
		goto aI
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eq
	if eq != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	if s != 0 {
		goto b3
	}
	f = n
	y = 74
	g = o
	h = p
	goto d
b4:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ai
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bR == 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	el = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < el {
		goto am
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = em
	if em != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	bc = b
	goto h
m:
	i = be
	j = 73
	k = bf
	l = bg
	goto a
aJ:
	eg = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eg {
		goto aK
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eh
	if eh != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	ei = Fn8456(m, l0, bd, b+220)
	a = m.M
	ej = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ej {
		goto aL
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = ek
	if ek != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	if ei == 1 {
		goto b4
	}
	if ei != 0 {
		be = ah
		bf = ai
		bg = aj
		goto m
	}
	kh = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	N = kh
	n = ah
	o = ai
	p = aj
	goto al
bz:
	eb = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ec = *(*int32)(unsafe.Add(a, uint32(c)+40))
	dJ = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = dJ
	ed = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aB
	j9 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ka = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = dJ
	kb = *(*int32)(unsafe.Add(a, uint32(c)+64))
	kc = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = dJ
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ka
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = j9
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = kc
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = kb
	kd = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = kd
	ke = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ke
	ee = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aB
	ef = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ef
	kf = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = kf
	kg = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = kg
	if l2 != 0 {
		ca = eb
		cb = ec
		cc = ed
		ar = ee
		bC = ef
		goto aD
	}
	bD = eb
	bE = ec
	bF = ed
	aI = ee
	goto o
by:
	cR = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cS = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	cT = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	if l2 != 0 {
		goto b5
	}
	i = cR
	j = 80
	k = cS
	l = cT
	goto a
bx:
	cO = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cP = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = d8
	if l2 == d8 {
		be = cO
		bf = cP
		bg = cQ
		goto m
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < d9 {
		N = l2
		n = cO
		o = cP
		p = cQ
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = d9 + 1
	N = l2
	n = cO
	o = cP
	p = cQ
	goto al
aM:
	jT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(jT)+16))
	if bQ != 0 {
		goto b6
	}
	d2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d2 + 88908
	jU = m.G15
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	jW = m.Env.PyErr_Format(m, jV, d2+76954, b+80)
	a = m.M
	be = ah
	bf = ai
	bg = aj
	goto m
b7:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+220))
	d0 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < d0 {
		goto aN
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = d1
	if d1 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	ah = aM
	ai = aN
	aj = aO
	goto aM
bw:
	dX = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dY = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	if l2 != 0 {
		ah = dX
		ai = dY
		aj = dZ
		goto aM
	}
	i = dX
	j = 72
	k = dY
	l = dZ
	goto a
bv:
	jF = m.G5
	if l2 == jF {
		goto b8
	}
	dK = 70
	if l2 == 0 {
		t = l0
		w = l1
		r = b
		x = dK
		goto b
	}
	jG = m.G1
	jH = m.G10
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	m.Env.PyErr_SetString(m, jI, jG+78268)
	a = m.M
	t = l0
	w = l1
	r = b
	x = dK
	goto b
b8:
	jJ = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	cI = jJ
b9:
	aA = *(*int32)(unsafe.Add(a, uint32(cI)))
	if aA == 0 {
		goto ca
	}
	jK = m.G5
	if aA != jK {
		goto cb
	}
ca:
	dL = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	if dL != 0 {
		cI = dL
		goto b9
	}
	cJ = 0
	aM = cJ
	aN = cJ
	aO = cJ
cc:
	jM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(jM)+84))
	if ag != 0 {
		goto cd
	}
	dO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dO + 51258
	jN = m.G15
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	jP = m.Env.PyErr_Format(m, jO, dO+76954, b+64)
	a = m.M
	i = aM
	j = 72
	k = aN
	l = aO
	goto a
cb:
	dM = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dM {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = dM + 1
ce:
	cK = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < dN {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = dN + 1
cf:
	jL = m.Env.PyException_GetTraceback(m, aA)
	a = m.M
	aM = aA
	aN = cK
	aO = jL
	goto cc
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ag
	dP = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dP {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = dP + 1
cg:
	jQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = jQ
	jR = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ag
	aP = m.Env.PyObject_VectorcallMethod(m, jS, b+160, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aP
	dQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dQ {
		goto aO
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dR
	if dR != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	if aP == 0 {
		i = aM
		j = 72
		k = aN
		l = aO
		goto a
	}
	dS = Fn8456(m, l0, aP, b+220)
	a = m.M
	dT = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dT {
		goto aP
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dU
	if dU != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	if dS == 1 {
		goto ch
	}
	if dS == 0 {
		goto b7
	}
	f = aM
	y = 72
	g = aN
	h = aO
	goto d
ch:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aO
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aM
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aN
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bP == 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dV = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < dV {
		goto an
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = dW
	if dW != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	bc = b
	goto h
b6:
	jX = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[68])))
	jY = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(jY)+72))
	if d4 == 0 {
		goto ci
	}
	jZ = m.T0[d4].(func(*base.Module, int32, int32) int32)(m, bQ, d3)
	a = m.M
	V = jZ
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = V
	if V != 0 {
		goto ck
	}
	f = ah
	y = 73
	g = ai
	h = aj
	goto d
ci:
	j0 = m.Env.PyObject_GetAttr(m, bQ, d3)
	a = m.M
	V = j0
	goto cj
ck:
	j1 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[69])))
	j2 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(j2)+64))
	if d6 == 0 {
		goto cl
	}
	j3 = m.G1
	j4 = m.Env.Py_EnterRecursiveCall(m, j3+19374)
	a = m.M
	if j4 != 0 {
		goto ao
	}
	d7 = 0
	cM = m.T0[d6].(func(*base.Module, int32, int32, int32) int32)(m, V, d5, d7)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cM == d7 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cM
	bd = cM
	goto aJ
cl:
	cN = m.Env.PyObject_Call(m, V, d5, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cN
	if cN != 0 {
		bd = cN
		goto aJ
	}
	be = ah
	bf = ai
	bg = aj
	goto m
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	be = ah
	bf = ai
	bg = aj
	goto m
cm:
	j5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j5 != 0 {
		goto ao
	}
	j6 = m.G1
	j7 = m.G12
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	m.Env.PyErr_SetString(m, j8, j6+55649)
	a = m.M
	goto ao
b5:
	ea = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ea {
		c0 = l2
		aV = cR
		aW = cS
		aX = cT
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ea + 1
	c0 = l2
	aV = cR
	aW = cS
	aX = cT
	goto ag
b3:
	er = *(*int32)(unsafe.Add(a, uint32(s)+4))
	kk = m.G21
	if er == kk {
		goto cn
	}
	kl = m.G20
	if er != kl {
		goto co
	}
	es = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if es != 2 {
		bh = es
		goto aQ
	}
	et = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(et)))
	eu = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < eu {
		ev = et
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = eu + 1
	km = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ev = km
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(ev)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < ew {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = ew + 1
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bT
	bk = bS
	bl = bT
aR:
	eD = *(*int32)(unsafe.Add(a, uint32(s)))
	if eD <= 1073741823 {
		goto cr
	}
	ak = bk
	bn = b + 212
	bo = bl
q:
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(bn))) = cW
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ak
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cW
	eU = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eU {
		O = ak
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = eU + 1
	kB = *(*int32)(unsafe.Add(a, uint32(c)+36))
	O = kB
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = O
	eV = 75
	kC = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[70])))
	eW = Fn8466(m, O, kD)
	a = m.M
	if eW < 0 {
		i = n
		j = eV
		k = o
		l = p
		goto a
	}
	if eW == 0 {
		goto ct
	}
	kE = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[63])))
	eX = Fn8466(m, O, kF)
	a = m.M
	if eX < 0 {
		i = n
		j = eV
		k = o
		l = p
		goto a
	}
	eY = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eY {
		goto aS
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eZ
	if eZ != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aS:
	e0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = e0
	if eX == e0 {
		goto aT
	}
	e1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e1
	kG = m.G1
	e2 = 77
	kH = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bp = m.Env.PyObject_Repr(m, kH)
	a = m.M
	if bp == e1 {
		f = n
		y = e2
		g = o
		h = p
		goto d
	}
	kI = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[71])))
	kJ = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	kK = m.G17
	if kJ != kK {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bp
	bq = bp
cv:
	kL = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[72])))
	aR = m.Env.PyUnicode_Concat(m, kM, bq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aR
	if aR != 0 {
		goto cw
	}
	i = n
	j = 77
	k = o
	l = p
	goto a
aU:
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
	ak = eQ
	bn = eR
	bo = eT
	goto q
cr:
	eO = eD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eO
	eP = b + 212
	if eO != 0 {
		ak = bk
		bn = eP
		bo = bl
		goto q
	}
	eQ = bk
	eR = eP
	eS = s
	eT = bl
	goto aU
co:
	E = m.Env.PyObject_GetIter(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = E
	bU = 74
	if E == 0 {
		i = n
		j = bU
		k = o
		l = p
		goto a
	}
	eE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eE {
		goto aV
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eF
	if eF != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aV:
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cU
	ku = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(ku)+112))
	aQ = m.T0[cV].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aQ
	if aQ == cU {
		eG = cU
		goto cx
	}
	bm = m.T0[cV].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bm
	if bm != 0 {
		goto cy
	}
	eG = 1
cx:
	eH = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eH {
		goto aW
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eI
	if eI != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	kv = Fn8463(m)
	a = m.M
	if kv != 0 {
		i = n
		j = bU
		k = o
		l = p
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eG
	eJ = m.G1
	if aQ != 0 {
		goto cz
	}
	eK = 30434
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eJ + eK
	kw = m.G25
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	ky = m.Env.PyErr_Format(m, kx, eJ+59554, b+144)
	a = m.M
	i = n
	j = bU
	k = o
	l = p
	goto a
cB:
	bi = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bi
	eB = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < eB {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = eB + 1
cC:
	bj = *(*int32)(unsafe.Add(a, uint32(s)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bj
	eC = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < eC {
		bk = bi
		bl = bj
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = eC + 1
	bk = bi
	bl = bj
	goto aR
aQ:
	if bh < 3 {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 2
	kn = m.G1
	ko = m.G25
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	kq = m.Env.PyErr_Format(m, kp, kn+123429, b+112)
	a = m.M
	i = n
	j = 74
	k = o
	l = p
	goto a
cn:
	ex = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if ex == 2 {
		goto cB
	}
	bh = ex
	goto aQ
cD:
	ey = 74
	if bh < 0 {
		i = n
		j = ey
		k = o
		l = p
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bh
	ez = m.G1
	if bh != 0 {
		goto cE
	}
	eA = 30434
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ez + eA
	kr = m.G25
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	kt = m.Env.PyErr_Format(m, ks, ez+59554, b+128)
	a = m.M
	i = n
	j = ey
	k = o
	l = p
	goto a
cE:
	eA = 123923
	goto cF
cy:
	kz = m.T0[cV].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	kA = Fn8464(m, kz)
	a = m.M
	if kA < 0 {
		i = n
		j = bU
		k = o
		l = p
		goto a
	}
	eL = *(*int32)(unsafe.Add(a, uint32(E)))
	if eL <= 1073741823 {
		goto cG
	}
	ak = aQ
	bn = b + 204
	bo = bm
	goto q
cz:
	eK = 123923
	goto cA
cG:
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eM
	eN = b + 204
	if eM == 0 {
		eQ = aQ
		eR = eN
		eS = E
		eT = bm
		goto aU
	}
	ak = aQ
	bn = eN
	bo = bm
	goto q
aT:
	kP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	al = *(*int32)(unsafe.Add(a, uint32(kP)+16))
	if al != 0 {
		goto cH
	}
	fd = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fd + 88908
	kQ = m.G15
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	kS = m.Env.PyErr_Format(m, kR, fd+76954, b+96)
	a = m.M
	i = n
	j = 80
	k = o
	l = p
	goto a
ct:
	fb = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fb {
		goto aX
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fc
	if fc != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	goto aT
cu:
	cX = Fn8467(m, bp, kI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cX
	if cX == 0 {
		f = n
		y = e2
		g = o
		h = p
		goto d
	}
	bq = cX
	goto cv
cw:
	e3 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < e3 {
		goto aY
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = e4
	if e4 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
aY:
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aR
	kN = m.G6
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	aS = Fn8349(m, kO, b+164, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aS
	Fn8336(m, bV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bV
	e5 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < e5 {
		goto aZ
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = e6
	if e6 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aZ:
	e7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e7
	e8 = 76
	if aS == e7 {
		i = n
		j = e8
		k = o
		l = p
		goto a
	}
	cY = 0
	Fn8385(m, aS, cY, cY, cY)
	a = m.M
	e9 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < e9 {
		goto a0
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fa
	if fa != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	i = n
	j = e8
	k = o
	l = p
	goto a
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = al
	fe = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fe {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = fe + 1
cI:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	kT = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	kU = m.G36
	if kT != kU {
		goto cJ
	}
	ff = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ff {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = ff + 1
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aT
	br = aT
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = br
	kV = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = al
	aU = m.Env.PyObject_VectorcallMethod(m, kW, b+160, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aU
	fg = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fg {
		goto a1
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fh
	if fh != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	fi = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fi {
		goto a2
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = fj
	if fj != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
a2:
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fk
	fl = 80
	if aU == fk {
		i = n
		j = fl
		k = o
		l = p
		goto a
	}
	fm = Fn8456(m, l0, aU, b+220)
	a = m.M
	fn = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fn {
		goto a3
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fo
	if fo != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	if fm == 1 {
		goto cM
	}
	if fm != 0 {
		i = n
		j = fl
		k = o
		l = p
		goto a
	}
	kX = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	c0 = kX
	aV = n
	aW = o
	aX = p
	goto ag
cJ:
	cZ = m.Env.PyNumber_Long(m, aT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cZ
	if cZ != 0 {
		br = cZ
		goto cL
	}
	i = n
	j = 80
	k = o
	l = p
	goto a
cM:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = o
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bW == 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	fp = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < fp {
		goto ap
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = fq
	if fq != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	bc = b
	goto h
bU:
	fB = m.Env.PyErr_Occurred(m)
	a = m.M
	if fB == 0 {
		goto a4
	}
	k0 = m.G11
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	k2 = m.Env.PyErr_GivenExceptionMatches(m, fB, k1)
	a = m.M
	if k2 != 0 {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	t = l0
	w = l1
	r = b
	x = 95
	goto b
a4:
	c2 = Fn8355(m, c1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c2
	if c2 == 0 {
		t = l0
		w = l1
		r = b
		x = 95
		goto b
	}
	aC = c2
	goto bW
cN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a4
bX:
	k6 = m.Env.PyObject_GetAttr(m, aC, fC)
	a = m.M
	P = k6
	goto bY
bZ:
	bX = *(*int32)(unsafe.Add(a, uint32(P)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(P)+8))
	fI = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < fI {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = fI + 1
cO:
	fJ = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < fJ {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = fJ + 1
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bY
	fK = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fK {
		goto a5
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fL
	if fL != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
a5:
	fM = b + 160
	bt = bY
	aY = bX
	fN = 2
	goto b0
r:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+220))
	fY = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fY {
		fZ = aZ
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fY + 1
	lv = *(*int32)(unsafe.Add(a, uint32(c)+32))
	fZ = lv
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = fZ
	if bZ == 0 {
		aL = l0
		bb = b
		goto e
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < f0 {
		aL = l0
		bb = b
		goto e
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = f1
	if f1 != 0 {
		aL = l0
		bb = b
		goto e
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
	aL = l0
	bb = b
	goto e
p:
	fU = 96
	W = m.Env.PyObject_RichCompare(m, am, aD, int32(2))
	a = m.M
	if W == 0 {
		t = l0
		w = l1
		r = b
		x = fU
		goto b
	}
	lk = m.G31
	if W == lk {
		goto a6
	}
	ll = m.G30
	if W == ll {
		goto a6
	}
	lm = m.G5
	if W != lm {
		goto cR
	}
a6:
	ln = m.G31
	c5 = base.B2i32(W == ln)
cS:
	fV = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fV {
		goto a7
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fW
	if fW != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
a7:
	if c5 < 0 {
		t = l0
		w = l1
		r = b
		x = fU
		goto b
	}
	fX = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if c5 == 0 {
		aZ = fX
		goto r
	}
	aE = fX
	goto l
b1:
	c3 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	ld = m.G35
	if c3 == ld {
		goto p
	}
	le = m.G36
	if c3 != le {
		goto cT
	}
	if am == aD {
		aE = L
		goto l
	}
	goto p
cT:
	lf = m.G37
	if c3 != lf {
		goto p
	}
	if am == aD {
		aE = L
		goto l
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(am)+8))
	lg = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if c4 != lg {
		aZ = L
		goto r
	}
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(am)+16)))
	li = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+16)))
	if lh != li {
		aZ = L
		goto r
	}
	if c4 == 1 {
		aE = L
		goto l
	}
	fT = 16
	lj = m.Env.Memcmp(m, am+fT, aD+fT, c4)
	a = m.M
	if lj == 0 {
		aE = L
		goto l
	}
	aZ = L
	goto r
cR:
	lo = m.Env.PyObject_IsTrue(m, W)
	a = m.M
	c5 = lo
	goto cS
aH:
	c7 = 0
	Fn8385(m, aE, c7, c7, c7)
	a = m.M
	t = l0
	w = l1
	r = b
	x = 98
	goto b
bR:
	lz = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+84))
	if -1 < lA {
		goto s
	}
	if -1 < gf {
		goto s
	}
	lB = *(*int32)(unsafe.Add(a, uint32(aF)+84))
	if lB&1073741824 == 0 {
		goto s
	}
	lC = int32(*(*uint8)(unsafe.Add(a, uint32(an)+87)))
	if lC&64 == 0 {
		goto s
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aF)+172))
	if c8 == 0 {
		goto cU
	}
	gg = *(*int32)(unsafe.Add(a, uint32(c8)+8))
	if gg < 1 {
		av = l0
		af = l1
		aw = b
		bO = f
		ax = y
		ay = g
		az = h
		goto i
	}
	c9 = c8 + 16
	gh = gg
cV:
	lD = *(*int32)(unsafe.Add(a, uint32(c9)))
	if lD == an {
		goto af
	}
	gi = gh + -1
	if gi == 0 {
		av = l0
		af = l1
		aw = b
		bO = f
		ax = y
		ay = g
		az = h
		goto i
	}
	c9 = c9 + 4
	gh = gi
	goto cV
s:
	lF = m.Env.PyErr_GivenExceptionMatches(m, aF, an)
	a = m.M
	db = lF
	goto aE
cU:
	da = aF
cW:
	if da == 0 {
		goto cX
	}
	gj = *(*int32)(unsafe.Add(a, uint32(da)+128))
	if gj != an {
		da = gj
		goto cW
	}
	goto af
cX:
	lE = m.G14
	db = base.B2i32(an == lE)
	goto aE
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ao
	gp = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gp {
		gq = gm
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = gp + 1
	lJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gq = lJ
cY:
	gr = *(*int32)(unsafe.Add(a, uint32(gq)+68))
	if gr == 0 {
		gs = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = gs + 23475
		lK = m.G15
		lL = *(*int32)(unsafe.Add(a, uint32(lK)))
		lM = m.Env.PyErr_Format(m, lL, gs+76954, b+16)
		a = m.M
		z = l0
		d = b
		v = c
		A = f
		B = 82
		C = g
		D = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gr
	lN = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ao
	b4 = m.Env.PyObject_VectorcallMethod(m, lO, b+160, int32(-2147483646), int32(0))
	a = m.M
	gt = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gt {
		goto a8
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gu
	if gu != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	if b4 == 0 {
		z = l0
		d = b
		v = c
		A = f
		B = 82
		C = g
		D = h
		goto c
	}
	gv = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < gv {
		goto a9
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = gw
	if gw != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
a9:
	gx = b + 164
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	lP = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	dd = lP
cZ:
	aG = *(*int32)(unsafe.Add(a, uint32(dd)))
	if aG == 0 {
		goto c0
	}
	lQ = m.G5
	if aG != lQ {
		goto c1
	}
c0:
	gy = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	if gy != 0 {
		dd = gy
		goto cZ
	}
	de = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = de
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = de
	gB = de
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = gB
	lS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(lS)+68))
	if ap != 0 {
		goto c3
	}
	gC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gC + 23475
	lT = m.G15
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	lV = m.Env.PyErr_Format(m, lU, gC+76954, b+32)
	a = m.M
	aa = f
	ab = 84
	ac = g
	ad = h
	goto f
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aG
	gz = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < gz {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = gz + 1
c4:
	df = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = df
	gA = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < gA {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = gA + 1
c5:
	lR = m.Env.PyException_GetTraceback(m, aG)
	a = m.M
	gB = lR
	goto c2
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ap
	gD = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gD {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = gD + 1
c6:
	gE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gE
	lW = m.G1
	lX = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ap
	bu = m.Env.PyObject_VectorcallMethod(m, lX, b+160, int32(-2147483647), gE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bu
	gF = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gF {
		goto ba
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gG
	if gG != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ba:
	if bu == 0 {
		F = l0
		Q = l1
		q = b
		G = c
		H = f
		as = 84
		I = g
		J = h
		goto k
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < gH {
		goto bb
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = gI
	if gI != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
bb:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dg
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dg
	gJ = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[58])))
	dh = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[76])))
	lZ = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	bv = m.Env.X_PyDict_GetItem_KnownHash(m, lY, dh, lZ)
	a = m.M
	if bv == dg {
		goto c7
	}
	gK = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < gK {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = gK + 1
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bv
	aq = bv
c9:
	l6 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	l7 = m.G43
	if l6 == l7 {
		goto da
	}
	bw = aq
	gQ = gx
	a0 = 0
	gR = -2147483648
db:
	l8 = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = l8
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a0
	l9 = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[77])))
	if aH == 0 {
		a1 = f
		a2 = g
		a3 = h
		goto g
	}
	gS = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gS {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = gS + 1
dc:
	gT = m.Env.PyObject_Vectorcall(m, bw, gQ, gR, aH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = gT
	if a0 == 0 {
		goto aq
	}
	gU = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gU {
		goto aq
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gV
	if gV != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	gW = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gW {
		goto bc
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gX
	if gX != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bc:
	gY = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gY {
		goto bd
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = gZ
	if gZ != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
bd:
	g0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = g0
	if gT == g0 {
		a1 = f
		a2 = g
		a3 = h
		goto g
	}
	ma = m.G1
	b7 = 85
	bx = *(*int32)(unsafe.Add(a, uint32(b)+216))
	mb = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[78])))
	X = Fn8460(m, bx, mb)
	a = m.M
	if X == 0 {
		aa = f
		ab = b7
		ac = g
		ad = h
		goto f
	}
	mc = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[79])))
	Y = Fn8460(m, bx, md)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = Y
	if Y == 0 {
		goto av
	}
	me = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	mf = m.G43
	if me == mf {
		goto dd
	}
	by = Y
	g5 = gx
	dk = 0
	g6 = -2147483648
de:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dk
	bz = Fn8349(m, by, g5, g6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bz
	Fn8336(m, dk)
	a = m.M
	g7 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < g7 {
		goto be
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = g8
	if g8 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
be:
	g9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = g9
	if bz == g9 {
		goto av
	}
	ha = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < ha {
		goto bf
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = hb
	if hb != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	hc = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hc {
		goto bg
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = hd
	if hd != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
bg:
	Fn8465(m, l1, b+180, b+176, b+172)
	a = m.M
	mg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(mg)+68))
	if bA != 0 {
		goto df
	}
	he = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = he + 23475
	mh = m.G15
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	mj = m.Env.PyErr_Format(m, mi, he+76954, b+48)
	a = m.M
	bD = f
	bE = g
	bF = h
	aI = X
	goto o
c7:
	gL = m.Env.PyErr_Occurred(m)
	a = m.M
	if gL == 0 {
		goto bh
	}
	l3 = m.G11
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	l5 = m.Env.PyErr_GivenExceptionMatches(m, gL, l4)
	a = m.M
	if l5 != 0 {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	a1 = f
	a2 = g
	a3 = h
	goto g
bh:
	di = Fn8355(m, dh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = di
	if di == 0 {
		a1 = f
		a2 = g
		a3 = h
		goto g
	}
	aq = di
	goto c9
dg:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bh
da:
	b5 = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	gM = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < gM {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = gM + 1
dh:
	gN = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < gN {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = gN + 1
di:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = b6
	gO = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gO {
		goto bi
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gP
	if gP != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bi:
	bw = b6
	gQ = b + 160
	a0 = b5
	gR = 1
	goto db
dd:
	b8 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	g1 = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < g1 {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = g1 + 1
dj:
	g2 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < g2 {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = g2 + 1
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = b8
	g3 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < g3 {
		goto bj
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = g4
	if g4 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bj:
	by = b8
	g5 = b + 160
	dk = dj
	g6 = 1
	goto de
df:
	hf = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hf {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = hf + 1
dl:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bA
	mk = m.G1
	ml = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[80])))
	bB = m.Env.PyObject_VectorcallMethod(m, ml, b+160, int32(-2147483647), b9)
	a = m.M
	Fn8336(m, bA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = b9
	if bB == b9 {
		bD = f
		bE = g
		bF = h
		aI = X
		goto o
	}
	hg = Fn8456(m, l0, bB, b+220)
	a = m.M
	hh = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < hh {
		goto bk
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = hi
	if hi != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	if hg == 1 {
		goto bQ
	}
	if hg != 0 {
		bD = f
		bE = g
		bF = h
		aI = X
		goto o
	}
	dl = *(*int32)(unsafe.Add(a, uint32(b)+220))
	hj = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < hj {
		goto bl
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = hk
	if hk != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	mm = *(*int32)(unsafe.Add(a, uint32(b)+180))
	ca = f
	cb = g
	cc = h
	ar = X
	bC = mm
	goto aD
bO:
	mD = m.Env.PyObject_IsTrue(m, Z)
	a = m.M
	dp = mD
	goto bP
bK:
	mS = *(*int32)(unsafe.Add(a, uint32(at)+4))
	h1 = *(*int32)(unsafe.Add(a, uint32(mS)+84))
	if h1&67108864 == 0 {
		goto dm
	}
	mT = Fn8469(m, aK, at)
	a = m.M
	dz = mT
bm:
	if dz == 0 {
		goto n
	}
bn:
	h6 = *(*int32)(unsafe.Add(a, uint32(Q)+88))
	h7 = 0
	*(*int32)(unsafe.Add(a, uint32(Q)+88)) = h7
	if h6 == h7 {
		goto Q
	}
	cm = h6
	goto bL
dm:
	mU = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	mV = *(*int32)(unsafe.Add(a, uint32(mU)+84))
	if -1 < mV {
		goto t
	}
	if -1 < h1 {
		goto t
	}
	mW = *(*int32)(unsafe.Add(a, uint32(aK)+84))
	if mW&1073741824 == 0 {
		goto t
	}
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(at)+87)))
	if mX&64 == 0 {
		goto t
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aK)+172))
	if dw == 0 {
		goto dn
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(dw)+8))
	if h2 < 1 {
		goto n
	}
	dx = dw + 16
	h3 = h2
do:
	mY = *(*int32)(unsafe.Add(a, uint32(dx)))
	if mY == at {
		goto bn
	}
	h4 = h3 + -1
	if h4 == 0 {
		goto n
	}
	dx = dx + 4
	h3 = h4
	goto do
t:
	m0 = m.Env.PyErr_GivenExceptionMatches(m, aK, at)
	a = m.M
	dz = m0
	goto bm
dn:
	dy = aK
dp:
	if dy == 0 {
		goto dq
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(dy)+128))
	if h5 != at {
		dy = h5
		goto dp
	}
	goto bn
dq:
	mZ = m.G14
	dz = base.B2i32(at == mZ)
	goto bm
bE:
	il = m.Env.PyErr_Occurred(m)
	a = m.M
	if il == 0 {
		goto bo
	}
	m4 = m.G11
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	m6 = m.Env.PyErr_GivenExceptionMatches(m, il, m5)
	a = m.M
	if m6 != 0 {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(e)+216)) = 0
	z = R
	d = e
	v = K
	A = S
	B = 90
	C = T
	D = U
	goto c
bo:
	dB = Fn8355(m, dA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+216)) = dB
	if dB != 0 {
		au = dB
		goto bG
	}
	z = R
	d = e
	v = K
	A = S
	B = 90
	C = T
	D = U
	goto c
dr:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bo
bH:
	cq = *(*int32)(unsafe.Add(a, uint32(au)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+184)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(au)+8))
	im = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < im {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = im + 1
ds:
	in = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < in {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = in + 1
dt:
	*(*int32)(unsafe.Add(a, uint32(e)+216)) = cr
	io = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < io {
		goto bp
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ip
	if ip != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bp:
	a4 = cq
	bI = cr
	iq = e + 160
	ir = 1
	goto bI
bJ:
	iD = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[58])))
	dD = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[81])))
	nf = *(*int32)(unsafe.Add(a, uint32(dD)+12))
	bJ = m.Env.X_PyDict_GetItem_KnownHash(m, ne, dD, nf)
	a = m.M
	if bJ == 0 {
		goto du
	}
	iE = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < iE {
		a6 = bJ
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = iE + 1
	a6 = bJ
bq:
	iG = 0
	nj = *(*int32)(unsafe.Add(a, uint32(K)+12))
	Fn8385(m, a6, iG, iG, nj)
	a = m.M
	iH = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < iH {
		goto br
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = iI
	if iI != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
br:
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = 0
bs:
	z = R
	d = e
	v = K
	A = S
	B = 93
	C = T
	D = U
	goto c
du:
	iF = m.Env.PyErr_Occurred(m)
	a = m.M
	if iF == 0 {
		goto bt
	}
	ng = m.G11
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	ni = m.Env.PyErr_GivenExceptionMatches(m, iF, nh)
	a = m.M
	if ni != 0 {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = 0
	goto bs
bt:
	dE = Fn8355(m, dD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = dE
	if dE == 0 {
		goto bs
	}
	a6 = dE
	goto bq
dv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bt
bC:
	dF = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	iY = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < iY {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(dF))) = iY + 1
dw:
	bL = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	if bL != 0 {
		goto dx
	}
	dG = 0
bu:
	a9 = dG
	dH = ae
	bM = dF
	goto bD
dx:
	iZ = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < iZ {
		dG = bL
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = iZ + 1
	dG = bL
	goto bu
}
func Fn8760(m *base.Module, l0 int32) int32 {
	a := m.M
	var do, jY, b, dp, jZ, ch, j0, bd, dq, dr, j1, j2, j3, ds, ae, ci int32
	var dt, du, dv, j4, dw, j5, dx, j6, j7, cj, dy, dz, j8, ck, j9, be int32
	var dA, dB, ka, kb, kc, dC, af, dD, dE, dF, kd, dG, ke, dH, kf, kg int32
	var ag, dI, dJ, dK, kh, dL, ki, dM, kj, kk, ah, dN, dO, dP, dQ, kl int32
	var cl, km, bf, dR, dS, kn, ko, kp, dT, F, kq, dU, kr, dV, ks, kt int32
	var aD, dW, dX, bQ, cm, ku, kv, kw, dY, dZ, kx, ky, G, d0, d1, d2 int32
	var d3, cn, d4, kz, co, kA, bg, d5, d6, kB, kC, kD, d7, ai, kE, d8 int32
	var kF, d9, kG, kH, aE, ea, eb, bR, cp, kI, kJ, kK, ec, ed, kL, kM int32
	var aF, ee, ef, eg, eh, ei, ej, bS, cq, kN, kO, kP, ek, el, kQ, kR int32
	var aG, em, en, eo, ep, eq, bT, kS, er, es, et, aH, eu, kT, cr, kU int32
	var bh, ev, ew, kV, kW, kX, ex, aj, ey, ez, eA, kY, eB, kZ, cs, k0 int32
	var bi, eC, eD, k1, k2, k3, eE, ak, k4, eF, k5, eG, k6, k7, aI, eH int32
	var eI, bU, ct, k8, k9, la, eJ, eK, lb, lc, w, eL, eM, eN, eO, ld int32
	var le, eP, eQ, eR, lf, cu, cv, eS, eT, lg, cw, lh, bj, eU, eV, li int32
	var lj, lk, eW, al, eX, eY, eZ, ll, e0, lm, cx, ln, bk, e1, e2, lo int32
	var lp, lq, e3, am, lr, e4, ls, e5, lt, lu, aJ, e6, e7, bV, cy, lv int32
	var lw, lx, e8, e9, ly, lz, q, fa, fb, fc, fd, lA, lB, lC, fe, ff int32
	var fg, lD, cz, cA, fh, fi, lE, cB, lF, bl, fj, fk, lG, lH, lI, fl int32
	var an, fm, fn, fo, fp, lJ, cC, lK, bm, fq, fr, lL, lM, lN, fs, ao int32
	var lO, ft, lP, fu, lQ, lR, aK, fv, fw, bW, cD, lS, lT, lU, fx, fy int32
	var lV, lW, ap, fz, fA, fB, fC, bX, cE, fD, fE, lX, lY, aL, fF, fG int32
	var fH, lZ, fI, l1, fJ, l2, l3, R, fK, fL, l4, l5, aM, fM, fN, fO int32
	var fP, fQ, l6, fR, l7, fS, l8, l9, H, ma, fT, mb, fU, mc, md, aq int32
	var fV, fW, fX, me, mf, fY, fZ, f0, mg, f1, mh, f2, mi, mj, r, mk int32
	var f3, ml, f4, mm, mn, s, bY, f5, f6, cF, aN, f7, mo, f8, cG, f9 int32
	var ga, gb, gc, gd, ge, cH, gf, gg, gh, gi, gj, mp, mq, aO, gk, gl int32
	var gm, cI, mr, gn, ms, gp, mt, mu, x, mv, mw, I, mx, my, S, mz int32
	var mA, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, mB, gC, mC int32
	var gD, mD, mE, T, mF, mG, aP, gE, gF, gG, gH, gI, mH, gJ, mI, gK int32
	var mJ, mK, J, mL, gL, mM, gM, mN, mO, f, gN, gO, gP, cJ, gQ, gR int32
	var cK, gS, mP, mQ, K, cL, gT, gU, mR, mS, gV, gW, mT, mU, gX, mV int32
	var mW, gY, bZ, gZ, g0, mX, g1, mY, g2, mZ, m0, U, g3, cM, m1, m2 int32
	var aQ, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, L, he, hf, hg, hh int32
	var hi, hj, hk, d, m3, m4, aR, hl, hm, hn, m5, ho, m6, hp, m7, m8 int32
	var y, m9, na, N, nb, nc, V, nd, ne, hq, hr, hs, ht, hu, hv, hw int32
	var hx, hy, hz, hA, hB, nf, hC, ng, hD, nh, ni, z, nj, nk, O, nl int32
	var nm, W, nn, no, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP int32
	var np, hQ, nq, hR, nr, ns, X, nt, nu, aS, hS, hT, hU, hV, hW, nv int32
	var nw, P, nx, hX, ny, hY, nz, nA, aT, bn, nB, nC, cN, cO, hZ, h0 int32
	var h1, h2, cP, h3, h4, bo, e, h5, h6, h7, h8, cQ, h9, ia, cR, ib int32
	var nD, nE, cS, A, ic, id, nF, nG, ie, ig, nH, nI, ih, ii, ij, ik int32
	var il, nJ, nK, Q, im, nL, in, nM, io, nN, nO, aU, ip, nP, nQ, cT int32
	var cU, iq, ir, is, it, bp, iu, cV, iv, l, iw, ix, iy, iz, iA, bq int32
	var nR, nS, iB, nT, nU, nV, iC, nW, iD, nX, nY, ar, nZ, n0, aV, iE int32
	var iF, iG, iH, iI, iJ, b0, iK, cW, iL, iM, iN, cX, cY, cZ, b1, iO int32
	var n, o, n1, c0, iP, n2, n3, iQ, n4, n5, n6, c, c1, iR, iS, n7 int32
	var n8, n9, oa, iT, ob, c2, iU, iV, c3, oc, iW, od, oe, of, og, oh int32
	var oi, oj, ok, ol, om, on, b2, as, oo, op, aW, iX, iY, iZ, i0, i1 int32
	var i2, c4, i3, i4, oq, i5, b3, or, os, ot, i6, aX, ou, ov, aY, i7 int32
	var i8, ow, br, i9, ja, jb, jc, ox, oy, bs, jd, je, b4, jf, jg, jh int32
	var b5, b6, ji, jj, jk, jl, c5, c6, c7, c8, b7, b8, b9, ca, cb, c9 int32
	var aZ, a0, jm, jn, jo, jp, jq, da, jr, js, cc, jt, Y, Z, db, dc int32
	var dd, de, bt, bu, ju, jv, jw, jx, jy, jz, cd, ce, jA, aa, ab, ac int32
	var ad, cf, bv, at, bw, bx, by, bz, bA, bB, jB, jC, df, dg, dh, di int32
	var dj, dk, dl, dm, au, av, aw, ax, ay, az, aA, aB, jD, jE, bC, bD int32
	var bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, jF, jG, a1, a2 int32
	var a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, jH, jI, jJ, jK, dn, p int32
	var jL, t, u, v, jM, g, h, i, j, k, jN, aC, B, C, D, E int32
	var cg, jO, jP, jQ, jR, jS, jT, jU, jV, jW, jX int32
	do = 0
	jY = m.G0
	b = jY - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = do
	dp = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[82])))
	ch = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[83])))
	j0 = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	bd = m.Env.X_PyDict_GetItem_KnownHash(m, jZ, ch, j0)
	a = m.M
	if bd == do {
		goto bW
	}
	dq = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < dq {
		ae = bd
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = dq + 1
	ae = bd
N:
	ci = 0
	dt = m.Env.PyObject_IsInstance(m, l0, ae)
	a = m.M
	if dt != -1 {
		goto bX
	}
	aa = ae
	ab = ci
	ac = 71
	ad = 0
e:
	cf = 0
	bv = cf
	at = aa
	bw = ab
	bx = ac
	by = ad
	bz = cf
	bA = cf
	bB = cf
i:
	jB = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < jB {
		goto O
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = jC
	if jC != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
O:
	df = bw
	dg = bB
	dh = bx
	di = by
	dj = bv
	dk = bz
	dl = bA
bY:
	dm = 0
	if dk == dm {
		bC = dm
		bD = df
		bE = dg
		bF = dh
		bG = di
		bH = dj
		bI = dl
		goto s
	}
	au = dm
	av = df
	aw = dg
	ax = dh
	ay = di
	az = dj
	aA = dk
	aB = dl
j:
	jD = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < jD {
		bC = au
		bD = av
		bE = aw
		bF = ax
		bG = ay
		bH = az
		bI = aB
		goto s
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = jE
	if jE != 0 {
		bC = au
		bD = av
		bE = aw
		bF = ax
		bG = ay
		bH = az
		bI = aB
		goto s
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	bC = au
	bD = av
	bE = aw
	bF = ax
	bG = ay
	bH = az
	bI = aB
s:
	if bI == 0 {
		a1 = bC
		a2 = bD
		a3 = bE
		a4 = bF
		a5 = bG
		a6 = bH
		goto k
	}
	bJ = bC
	bK = bD
	bL = bE
	bM = bF
	bN = bG
	bO = bH
	bP = bI
P:
	jF = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < jF {
		a1 = bJ
		a2 = bK
		a3 = bL
		a4 = bM
		a5 = bN
		a6 = bO
		goto k
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = jG
	if jG != 0 {
		a1 = bJ
		a2 = bK
		a3 = bL
		a4 = bM
		a5 = bN
		a6 = bO
		goto k
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	a1 = bJ
	a2 = bK
	a3 = bL
	a4 = bM
	a5 = bN
	a6 = bO
k:
	if a1 == 0 {
		g = a2
		h = a3
		i = a4
		j = a5
		k = a6
		goto a
	}
	a7 = a1
	a8 = a2
	a9 = a3
	ba = a4
	bb = a5
	bc = a6
t:
	jH = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < jH {
		g = a8
		h = a9
		i = ba
		j = bb
		k = bc
		goto a
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = jI
	if jI != 0 {
		g = a8
		h = a9
		i = ba
		j = bb
		k = bc
		goto a
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	g = a8
	h = a9
	i = ba
	j = bb
	k = bc
a:
	jN = m.G1
	Fn8628(m, jN+56672, i, jN+775)
	a = m.M
	aC = 0
	B = g
	C = h
	D = j
	E = k
g:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if cg == 0 {
		goto u
	}
	jO = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < jO {
		goto u
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = jP
	if jP != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
u:
	if B == 0 {
		goto v
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < jQ {
		goto v
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = jR
	if jR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
v:
	if D == 0 {
		goto w
	}
	jS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < jS {
		goto w
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = jT
	if jT != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
w:
	if E == 0 {
		goto x
	}
	jU = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < jU {
		goto x
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = jV
	if jV != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
x:
	if C == 0 {
		goto y
	}
	jW = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < jW {
		goto y
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = jX
	if jX != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
y:
	m.G0 = b + 16
	return aC
c:
	jM = 0
	g = t
	h = jM
	i = u
	j = v
	k = jM
	goto a
b:
	jL = 0
	t = jL
	u = p
	v = jL
	goto c
Q:
	p = 71
	goto b
bW:
	dr = m.Env.PyErr_Occurred(m)
	a = m.M
	if dr == 0 {
		goto bZ
	}
	j1 = m.G11
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	j3 = m.Env.PyErr_GivenExceptionMatches(m, dr, j2)
	a = m.M
	if j3 == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bZ:
	ds = Fn8635(m, ch)
	a = m.M
	if ds == 0 {
		goto Q
	}
	ae = ds
	goto N
R:
	dn = 0
	aC = jJ
	B = jK
	C = dn
	D = dn
	E = dn
	goto g
l:
	p = 73
	goto b
bX:
	du = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < du {
		goto S
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dv
	if dv != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
S:
	if dt == 0 {
		goto b0
	}
	j4 = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[85])))
	j5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(j5)+72))
	if dx == 0 {
		goto b1
	}
	j6 = m.T0[dx].(func(*base.Module, int32, int32) int32)(m, l0, dw)
	a = m.M
	cj = j6
b2:
	dy = 0
	if cj != 0 {
		jJ = cj
		jK = dy
		goto R
	}
	t = dy
	u = 72
	v = 0
	goto c
b0:
	dz = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[82])))
	ck = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[84])))
	j9 = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	be = m.Env.X_PyDict_GetItem_KnownHash(m, j8, ck, j9)
	a = m.M
	if be == 0 {
		goto b3
	}
	dA = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < dA {
		af = be
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = dA + 1
	af = be
T:
	dD = m.Env.PyObject_IsInstance(m, l0, af)
	a = m.M
	if dD != -1 {
		goto b4
	}
	aa = af
	ab = ci
	ac = 73
	ad = 0
	goto e
b1:
	j7 = m.Env.PyObject_GetAttr(m, l0, dw)
	a = m.M
	cj = j7
	goto b2
b3:
	dB = m.Env.PyErr_Occurred(m)
	a = m.M
	if dB == 0 {
		goto b5
	}
	ka = m.G11
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	kc = m.Env.PyErr_GivenExceptionMatches(m, dB, kb)
	a = m.M
	if kc == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b5:
	dC = Fn8635(m, ck)
	a = m.M
	if dC == 0 {
		goto l
	}
	af = dC
	goto T
b4:
	dE = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dE {
		goto U
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dF
	if dF != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
U:
	if dD == 0 {
		goto V
	}
	kd = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[86])))
	ke = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(ke)+72))
	if dH == 0 {
		goto b6
	}
	kf = m.T0[dH].(func(*base.Module, int32, int32) int32)(m, l0, dG)
	a = m.M
	ag = kf
b7:
	if ag == 0 {
		goto l
	}
	dI = m.Env.PyObject_Size(m, ag)
	a = m.M
	if dI == -1 {
		jz = ag
		goto W
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dJ {
		goto X
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dK
	if dK != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
X:
	kh = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[87])))
	ki = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(ki)+72))
	if dM == 0 {
		goto b8
	}
	kj = m.T0[dM].(func(*base.Module, int32, int32) int32)(m, l0, dL)
	a = m.M
	ah = kj
b9:
	if ah == 0 {
		goto l
	}
	dN = m.Env.PyObject_Size(m, ah)
	a = m.M
	if dN == -1 {
		jz = ah
		goto W
	}
	dO = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dO {
		goto Y
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dP
	if dP != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
Y:
	if dI != dN {
		goto V
	}
	dQ = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[82])))
	cl = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[88])))
	km = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	bf = m.Env.X_PyDict_GetItem_KnownHash(m, kl, cl, km)
	a = m.M
	if bf == 0 {
		goto ca
	}
	dR = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < dR {
		F = bf
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = dR + 1
	F = bf
Z:
	kq = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[86])))
	kr = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(kr)+72))
	if dV == 0 {
		goto cb
	}
	ks = m.T0[dV].(func(*base.Module, int32, int32) int32)(m, l0, dU)
	a = m.M
	aD = ks
cc:
	if aD == 0 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	dW = b + 4
	dX = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[89])))
	cm = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	ku = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[90])))
	if cm != ku {
		goto ce
	}
	dY = 24
cf:
	dZ = *(*int32)(unsafe.Add(a, uint32(bQ+dY)))
	if dZ == 0 {
		goto aa
	}
	kx = m.T0[dZ].(func(*base.Module, int32, int32, int32, int32) int32)(m, bQ, dW, -2147483646, 0)
	a = m.M
	G = kx
cg:
	d0 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < d0 {
		goto ab
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = d1
	if d1 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ab:
	d2 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < d2 {
		goto ac
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = d3
	if d3 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ac:
	cn = 0
	if G != 0 {
		goto ch
	}
	t = cn
	u = 75
	v = 0
	goto c
m:
	jA = 0
	aa = cd
	ab = jA
	ac = ce
	ad = jA
	goto e
W:
	cd = jz
	ce = 73
	goto m
ad:
	p = 75
	goto b
ae:
	ju = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ju {
		goto af
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = jv
	if jv != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
af:
	jw = 76
	if bu == 0 {
		goto z
	}
	jx = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < jx {
		goto z
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = jy
	if jy != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	t = cn
	u = jw
	v = 0
	goto c
A:
	bu = 0
	goto ae
ag:
	p = 78
	goto b
B:
	p = 79
	goto b
C:
	bt = 0
	au = dc
	av = bt
	aw = bt
	ax = dd
	ay = bt
	az = bt
	aA = de
	aB = bt
	goto j
d:
	db = 0
	aC = Y
	B = db
	C = Z
	D = db
	E = db
	goto g
ah:
	Y = jt
	Z = 0
	goto d
ai:
	Y = cv
	Z = eS
	goto d
aj:
	p = 80
	goto b
ak:
	cc = 0
	a7 = jr
	a8 = cc
	a9 = cc
	ba = js
	bb = cc
	bc = cc
	goto t
D:
	p = 81
	goto b
al:
	Y = cA
	Z = fh
	goto d
am:
	p = 82
	goto b
an:
	da = 0
	bJ = da
	bK = jn
	bL = da
	bM = jo
	bN = jp
	bO = da
	bP = jq
	goto P
h:
	jm = 0
	jn = jm
	jo = aZ
	jp = jm
	jq = a0
	goto an
E:
	p = 83
	goto b
ao:
	p = 85
	goto b
n:
	c9 = 0
	bv = c9
	at = b7
	bw = b8
	bx = b9
	by = ca
	bz = c9
	bA = cb
	bB = c9
	goto i
F:
	b7 = c5
	b8 = 0
	b9 = c6
	ca = c7
	cb = c8
	goto n
ap:
	p = 86
	goto b
aq:
	jl = 0
	b7 = ji
	b8 = jl
	b9 = jj
	ca = jl
	cb = jk
	goto n
o:
	m3 = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[91])))
	aR = Fn8624(m, m4)
	a = m.M
	if aR != 0 {
		goto ci
	}
	t = d
	u = 100
	v = cI
	goto c
ar:
	d = 0
	goto o
as:
	hk = 0
	aC = hi
	B = f
	C = hk
	D = hj
	E = hk
	goto g
cd:
	he = 75
	hf = 0
	hg = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hg {
		goto at
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hh
	if hh != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	t = 0
	u = he
	v = hf
	goto c
V:
	eu = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[82])))
	cr = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[92])))
	kU = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	bh = m.Env.X_PyDict_GetItem_KnownHash(m, kT, cr, kU)
	a = m.M
	if bh == 0 {
		goto cj
	}
	ev = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ev {
		aj = bh
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = ev + 1
	aj = bh
au:
	ey = m.Env.PyObject_IsInstance(m, l0, aj)
	a = m.M
	if ey != -1 {
		goto ck
	}
	aa = aj
	ab = ci
	ac = 78
	ad = 0
	goto e
b6:
	kg = m.Env.PyObject_GetAttr(m, l0, dG)
	a = m.M
	ag = kg
	goto b7
b8:
	kk = m.Env.PyObject_GetAttr(m, l0, dL)
	a = m.M
	ah = kk
	goto b9
ca:
	dS = m.Env.PyErr_Occurred(m)
	a = m.M
	if dS == 0 {
		goto cl
	}
	kn = m.G11
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	kp = m.Env.PyErr_GivenExceptionMatches(m, dS, ko)
	a = m.M
	if kp == 0 {
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cl:
	dT = Fn8635(m, cl)
	a = m.M
	if dT == 0 {
		goto ad
	}
	F = dT
	goto Z
cb:
	kt = m.Env.PyObject_GetAttr(m, l0, dU)
	a = m.M
	aD = kt
	goto cc
aa:
	ky = m.Env.PyObject_VectorcallDict(m, bQ, dW, int32(-2147483646), int32(0))
	a = m.M
	G = ky
	goto cg
ce:
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(cm)+85)))
	if kv&8 == 0 {
		goto aa
	}
	kw = *(*int32)(unsafe.Add(a, uint32(cm)+28))
	dY = kw
	goto cf
ch:
	d4 = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[82])))
	co = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[88])))
	kA = *(*int32)(unsafe.Add(a, uint32(co)+12))
	bg = m.Env.X_PyDict_GetItem_KnownHash(m, kz, co, kA)
	a = m.M
	if bg == 0 {
		goto cm
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < d5 {
		ai = bg
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = d5 + 1
	ai = bg
av:
	kE = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[87])))
	kF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(kF)+72))
	if d9 == 0 {
		goto cn
	}
	kG = m.T0[d9].(func(*base.Module, int32, int32) int32)(m, l0, d8)
	a = m.M
	aE = kG
co:
	if aE == 0 {
		bu = ai
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	ea = b + 4
	eb = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[89])))
	cp = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	kI = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[90])))
	if cp != kI {
		goto cp
	}
	ec = 24
cq:
	ed = *(*int32)(unsafe.Add(a, uint32(bR+ec)))
	if ed == 0 {
		goto aw
	}
	kL = m.T0[ed].(func(*base.Module, int32, int32, int32, int32) int32)(m, bR, ea, -2147483646, 0)
	a = m.M
	aF = kL
cr:
	ee = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ee {
		goto ax
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ef
	if ef != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ax:
	eg = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eg {
		goto ay
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = eh
	if eh != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
ay:
	if aF == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	ei = b + 4
	ej = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[93])))
	cq = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	kN = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[90])))
	if cq != kN {
		goto cs
	}
	ek = 24
ct:
	el = *(*int32)(unsafe.Add(a, uint32(bS+ek)))
	if el == 0 {
		goto az
	}
	kQ = m.T0[el].(func(*base.Module, int32, int32, int32, int32) int32)(m, bS, ei, -2147483646, 0)
	a = m.M
	aG = kQ
cu:
	em = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < em {
		goto aA
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = en
	if en != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aA:
	eo = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eo {
		goto aB
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ep
	if ep != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aB:
	eq = 74
	if aG == 0 {
		p = eq
		goto b
	}
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aG
	kS = m.G9
	er = Fn8626(m, kS, b+4, -2147483647, bT)
	a = m.M
	es = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < es {
		goto aC
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = et
	if et != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aC:
	aH = 0
	if er != 0 {
		aC = er
		B = bT
		C = aH
		D = aH
		E = aH
		goto g
	}
	g = bT
	h = aH
	i = eq
	j = aH
	k = aH
	goto a
cm:
	d6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d6 == 0 {
		goto cv
	}
	kB = m.G11
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	kD = m.Env.PyErr_GivenExceptionMatches(m, d6, kC)
	a = m.M
	if kD == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cv:
	d7 = Fn8635(m, co)
	a = m.M
	if d7 == 0 {
		goto A
	}
	ai = d7
	goto av
cn:
	kH = m.Env.PyObject_GetAttr(m, l0, d8)
	a = m.M
	aE = kH
	goto co
aw:
	kM = m.Env.PyObject_VectorcallDict(m, bR, ea, int32(-2147483646), int32(0))
	a = m.M
	aF = kM
	goto cr
cp:
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(cp)+85)))
	if kJ&8 == 0 {
		goto aw
	}
	kK = *(*int32)(unsafe.Add(a, uint32(cp)+28))
	ec = kK
	goto cq
az:
	kR = m.Env.PyObject_VectorcallDict(m, bS, ei, int32(-2147483646), int32(0))
	a = m.M
	aG = kR
	goto cu
cs:
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+85)))
	if kO&8 == 0 {
		goto az
	}
	kP = *(*int32)(unsafe.Add(a, uint32(cq)+28))
	ek = kP
	goto ct
cj:
	ew = m.Env.PyErr_Occurred(m)
	a = m.M
	if ew == 0 {
		goto cw
	}
	kV = m.G11
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	kX = m.Env.PyErr_GivenExceptionMatches(m, ew, kW)
	a = m.M
	if kX == 0 {
		goto ag
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cw:
	ex = Fn8635(m, cr)
	a = m.M
	if ex == 0 {
		goto ag
	}
	aj = ex
	goto au
ck:
	ez = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ez {
		goto aD
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eA
	if eA != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aD:
	kY = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[82])))
	if ey == 0 {
		goto cx
	}
	kZ = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[88])))
	k0 = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	bi = m.Env.X_PyDict_GetItem_KnownHash(m, eB, cs, k0)
	a = m.M
	if bi == 0 {
		goto cy
	}
	eC = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < eC {
		ak = bi
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = eC + 1
	ak = bi
aE:
	k4 = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[94])))
	k5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(k5)+72))
	if eG == 0 {
		goto cz
	}
	k6 = m.T0[eG].(func(*base.Module, int32, int32) int32)(m, l0, eF)
	a = m.M
	aI = k6
cA:
	if aI != 0 {
		goto cB
	}
	dc = 0
	dd = 79
	de = ak
	goto C
cx:
	lg = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[95])))
	lh = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	bj = m.Env.X_PyDict_GetItem_KnownHash(m, eB, cw, lh)
	a = m.M
	if bj == 0 {
		goto cC
	}
	eU = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < eU {
		al = bj
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = eU + 1
	al = bj
aF:
	eX = m.Env.PyObject_IsInstance(m, l0, al)
	a = m.M
	if eX != -1 {
		goto cD
	}
	jr = al
	js = 80
	goto ak
cy:
	eD = m.Env.PyErr_Occurred(m)
	a = m.M
	if eD == 0 {
		goto cE
	}
	k1 = m.G11
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	k3 = m.Env.PyErr_GivenExceptionMatches(m, eD, k2)
	a = m.M
	if k3 == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cE:
	eE = Fn8635(m, cs)
	a = m.M
	if eE == 0 {
		goto B
	}
	ak = eE
	goto aE
cz:
	k7 = m.Env.PyObject_GetAttr(m, l0, eF)
	a = m.M
	aI = k7
	goto cA
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	eH = b + 4
	eI = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[89])))
	ct = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	k8 = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[90])))
	if ct != k8 {
		goto cF
	}
	eJ = 24
cG:
	eK = *(*int32)(unsafe.Add(a, uint32(bU+eJ)))
	if eK == 0 {
		goto aG
	}
	lb = m.T0[eK].(func(*base.Module, int32, int32, int32, int32) int32)(m, bU, eH, -2147483646, 0)
	a = m.M
	w = lb
cH:
	eL = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eL {
		goto aH
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eM
	if eM != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aH:
	eN = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eN {
		goto aI
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eO
	if eO != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aI:
	if w == 0 {
		goto B
	}
	ld = *(*int32)(unsafe.Add(a, uint32(w)+4))
	le = m.G21
	if ld != le {
		goto cI
	}
	eP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eP {
		jt = w
		goto ah
	}
	eQ = eP + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = eQ
	cu = eQ
	cv = w
cJ:
	eS = 0
	if 1073741823 < cu {
		goto ai
	}
	eT = cu + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eT
	if eT != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	Y = cv
	Z = eS
	goto d
aG:
	lc = m.Env.PyObject_VectorcallDict(m, bU, eH, int32(-2147483646), int32(0))
	a = m.M
	w = lc
	goto cH
cF:
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+85)))
	if k9&8 == 0 {
		goto aG
	}
	la = *(*int32)(unsafe.Add(a, uint32(ct)+28))
	eJ = la
	goto cG
cI:
	eR = m.Env.PySequence_Tuple(m, w)
	a = m.M
	if eR == 0 {
		cd = w
		ce = 79
		goto m
	}
	lf = *(*int32)(unsafe.Add(a, uint32(w)))
	cu = lf
	cv = eR
	goto cJ
cC:
	eV = m.Env.PyErr_Occurred(m)
	a = m.M
	if eV == 0 {
		goto cK
	}
	li = m.G11
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	lk = m.Env.PyErr_GivenExceptionMatches(m, eV, lj)
	a = m.M
	if lk == 0 {
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cK:
	eW = Fn8635(m, cw)
	a = m.M
	if eW == 0 {
		goto aj
	}
	al = eW
	goto aF
cD:
	eY = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eY {
		goto aJ
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eZ
	if eZ != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aJ:
	ll = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[82])))
	if eX == 0 {
		goto cL
	}
	lm = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[88])))
	ln = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	bk = m.Env.X_PyDict_GetItem_KnownHash(m, e0, cx, ln)
	a = m.M
	if bk == 0 {
		goto cM
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < e1 {
		am = bk
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = e1 + 1
	am = bk
aK:
	lr = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[94])))
	ls = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e5 = *(*int32)(unsafe.Add(a, uint32(ls)+72))
	if e5 == 0 {
		goto cN
	}
	lt = m.T0[e5].(func(*base.Module, int32, int32) int32)(m, l0, e4)
	a = m.M
	aJ = lt
cO:
	if aJ != 0 {
		goto cP
	}
	dc = 0
	dd = 81
	de = am
	goto C
cL:
	lE = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[96])))
	lF = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	bl = m.Env.X_PyDict_GetItem_KnownHash(m, e0, cB, lF)
	a = m.M
	if bl == 0 {
		goto cQ
	}
	fj = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fj {
		an = bl
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = fj + 1
	an = bl
aL:
	fm = m.Env.PyObject_IsInstance(m, l0, an)
	a = m.M
	if fm != -1 {
		goto cR
	}
	aZ = 82
	a0 = an
	goto h
cM:
	e2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e2 == 0 {
		goto cS
	}
	lo = m.G11
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	lq = m.Env.PyErr_GivenExceptionMatches(m, e2, lp)
	a = m.M
	if lq == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cS:
	e3 = Fn8635(m, cx)
	a = m.M
	if e3 == 0 {
		goto D
	}
	am = e3
	goto aK
cN:
	lu = m.Env.PyObject_GetAttr(m, l0, e4)
	a = m.M
	aJ = lu
	goto cO
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	e6 = b + 4
	e7 = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[89])))
	cy = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	lv = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[90])))
	if cy != lv {
		goto cT
	}
	e8 = 24
cU:
	e9 = *(*int32)(unsafe.Add(a, uint32(bV+e8)))
	if e9 == 0 {
		goto aM
	}
	ly = m.T0[e9].(func(*base.Module, int32, int32, int32, int32) int32)(m, bV, e6, -2147483646, 0)
	a = m.M
	q = ly
cV:
	fa = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fa {
		goto aN
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fb
	if fb != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aN:
	fc = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fc {
		goto aO
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fd
	if fd != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aO:
	if q == 0 {
		goto D
	}
	lA = *(*int32)(unsafe.Add(a, uint32(q)+4))
	lB = m.G20
	if lA != lB {
		goto aP
	}
	lC = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, q)
	a = m.M
	if lC == 0 {
		goto aP
	}
	fe = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fe {
		jt = q
		goto ah
	}
	ff = fe + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = ff
	cz = ff
	cA = q
cW:
	fh = 0
	if 1073741823 < cz {
		goto al
	}
	fi = cz + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fi
	if fi != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	Y = cA
	Z = fh
	goto d
aM:
	lz = m.Env.PyObject_VectorcallDict(m, bV, e6, int32(-2147483646), int32(0))
	a = m.M
	q = lz
	goto cV
cT:
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(cy)+85)))
	if lw&8 == 0 {
		goto aM
	}
	lx = *(*int32)(unsafe.Add(a, uint32(cy)+28))
	e8 = lx
	goto cU
aP:
	fg = m.Env.PySequence_List(m, q)
	a = m.M
	if fg == 0 {
		jr = q
		js = 81
		goto ak
	}
	lD = *(*int32)(unsafe.Add(a, uint32(q)))
	cz = lD
	cA = fg
	goto cW
cQ:
	fk = m.Env.PyErr_Occurred(m)
	a = m.M
	if fk == 0 {
		goto cX
	}
	lG = m.G11
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	lI = m.Env.PyErr_GivenExceptionMatches(m, fk, lH)
	a = m.M
	if lI == 0 {
		goto am
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cX:
	fl = Fn8635(m, cB)
	a = m.M
	if fl == 0 {
		goto am
	}
	an = fl
	goto aL
cR:
	fn = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fn {
		goto aQ
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fo
	if fo != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aQ:
	if fm == 0 {
		goto cY
	}
	fp = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[82])))
	cC = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[88])))
	lK = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	bm = m.Env.X_PyDict_GetItem_KnownHash(m, lJ, cC, lK)
	a = m.M
	if bm == 0 {
		goto cZ
	}
	fq = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fq {
		ao = bm
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = fq + 1
	ao = bm
aR:
	lO = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[94])))
	lP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(lP)+72))
	if fu == 0 {
		goto c0
	}
	lQ = m.T0[fu].(func(*base.Module, int32, int32) int32)(m, l0, ft)
	a = m.M
	aK = lQ
c1:
	if aK != 0 {
		goto c2
	}
	dc = 0
	dd = 83
	de = ao
	goto C
cY:
	lX = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[97])))
	aL = Fn8624(m, lY)
	a = m.M
	if aL == 0 {
		goto ao
	}
	fF = m.Env.PyObject_IsInstance(m, l0, aL)
	a = m.M
	if fF != -1 {
		goto c3
	}
	cd = aL
	ce = 85
	goto m
cZ:
	fr = m.Env.PyErr_Occurred(m)
	a = m.M
	if fr == 0 {
		goto c4
	}
	lL = m.G11
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	lN = m.Env.PyErr_GivenExceptionMatches(m, fr, lM)
	a = m.M
	if lN == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c4:
	fs = Fn8635(m, cC)
	a = m.M
	if fs == 0 {
		goto E
	}
	ao = fs
	goto aR
c0:
	lR = m.Env.PyObject_GetAttr(m, l0, ft)
	a = m.M
	aK = lR
	goto c1
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	fv = b + 4
	fw = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[89])))
	cD = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	lS = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[90])))
	if cD != lS {
		goto c5
	}
	fx = 24
c6:
	fy = *(*int32)(unsafe.Add(a, uint32(bW+fx)))
	if fy == 0 {
		goto aS
	}
	lV = m.T0[fy].(func(*base.Module, int32, int32, int32, int32) int32)(m, bW, fv, -2147483646, 0)
	a = m.M
	ap = lV
c7:
	fz = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fz {
		goto aT
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fA
	if fA != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aT:
	fB = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fB {
		goto aU
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fC
	if fC != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aU:
	if ap == 0 {
		goto E
	}
	bX = m.Env.PySet_New(m, ap)
	a = m.M
	if bX != 0 {
		goto c8
	}
	aZ = 83
	a0 = ap
	goto h
aS:
	lW = m.Env.PyObject_VectorcallDict(m, bW, fv, int32(-2147483646), int32(0))
	a = m.M
	ap = lW
	goto c7
c5:
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(cD)+85)))
	if lT&8 == 0 {
		goto aS
	}
	lU = *(*int32)(unsafe.Add(a, uint32(cD)+28))
	fx = lU
	goto c6
c8:
	cE = 0
	fD = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fD {
		Y = bX
		Z = cE
		goto d
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fE
	if fE != 0 {
		Y = bX
		Z = cE
		goto d
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	Y = bX
	Z = cE
	goto d
c3:
	fG = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fG {
		goto aV
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fH
	if fH != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aV:
	if fF == 0 {
		goto f
	}
	lZ = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[98])))
	l1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if fJ == 0 {
		goto c9
	}
	l2 = m.T0[fJ].(func(*base.Module, int32, int32) int32)(m, l0, fI)
	a = m.M
	R = l2
da:
	if R == 0 {
		goto ao
	}
	fK = 85
	fL = 0
	l4 = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[99])))
	aM = Fn8624(m, l5)
	a = m.M
	if aM != 0 {
		goto db
	}
	aa = R
	ab = 0
	ac = fK
	ad = fL
	goto e
f:
	mp = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[100])))
	aO = Fn8624(m, mq)
	a = m.M
	if aO != 0 {
		goto dc
	}
	p = 90
	goto b
c9:
	l3 = m.Env.PyObject_GetAttr(m, l0, fI)
	a = m.M
	R = l3
	goto da
db:
	fM = m.Env.PyObject_IsInstance(m, R, aM)
	a = m.M
	if fM == -1 {
		c5 = R
		c6 = fK
		c7 = fL
		c8 = aM
		goto F
	}
	fN = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fN {
		goto aW
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fO
	if fO != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aW:
	fP = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fP {
		goto aX
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fQ
	if fQ != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aX:
	if fM == 0 {
		goto f
	}
	l6 = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[98])))
	l7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(l7)+72))
	if fS == 0 {
		goto dd
	}
	l8 = m.T0[fS].(func(*base.Module, int32, int32) int32)(m, l0, fR)
	a = m.M
	H = l8
de:
	if H == 0 {
		goto ap
	}
	ma = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[101])))
	mb = *(*int32)(unsafe.Add(a, uint32(H)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(mb)+72))
	if fU == 0 {
		goto df
	}
	mc = m.T0[fU].(func(*base.Module, int32, int32) int32)(m, H, fT)
	a = m.M
	aq = mc
dg:
	if aq != 0 {
		goto dh
	}
	aZ = 86
	a0 = H
	goto h
dd:
	l9 = m.Env.PyObject_GetAttr(m, l0, fR)
	a = m.M
	H = l9
	goto de
df:
	md = m.Env.PyObject_GetAttr(m, H, fT)
	a = m.M
	aq = md
	goto dg
dh:
	fV = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fV {
		goto aY
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fW
	if fW != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aY:
	fX = 0
	me = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[102])))
	fY = Fn8627(m, aq, mf)
	a = m.M
	if !(fX <= fY) {
		aa = aq
		ab = fX
		ac = 86
		ad = 0
		goto e
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fZ {
		goto aZ
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = f0
	if f0 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aZ:
	if fY == 0 {
		goto f
	}
	mg = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[103])))
	mh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f2 = *(*int32)(unsafe.Add(a, uint32(mh)+72))
	if f2 == 0 {
		goto di
	}
	mi = m.T0[f2].(func(*base.Module, int32, int32) int32)(m, l0, f1)
	a = m.M
	r = mi
dj:
	if r == 0 {
		goto ap
	}
	mk = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[104])))
	ml = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(ml)+72))
	if f4 == 0 {
		goto dk
	}
	mm = m.T0[f4].(func(*base.Module, int32, int32) int32)(m, l0, f3)
	a = m.M
	s = mm
dl:
	bY = 86
	if s == 0 {
		cd = r
		ce = bY
		goto m
	}
	f5 = 0
	f6 = Fn8761(m, r, s)
	a = m.M
	if f6 < f5 {
		c5 = r
		c6 = bY
		c7 = f5
		c8 = s
		goto F
	}
	if f6 == 0 {
		goto dm
	}
	cF = 0
	aN = m.Env.PyList_New(m, cF)
	a = m.M
	if aN == cF {
		c5 = r
		c6 = bY
		c7 = cF
		c8 = s
		goto F
	}
	f7 = 0
	mo = m.Env.PyObject_RichCompare(m, s, aN, int32(2))
	a = m.M
	f8 = Fn8748(m, mo)
	a = m.M
	if f7 <= f8 {
		goto dn
	}
	cG = 0
	bv = cG
	at = r
	bw = cG
	bx = bY
	by = f7
	bz = aN
	bA = s
	bB = cG
	goto i
di:
	mj = m.Env.PyObject_GetAttr(m, l0, f1)
	a = m.M
	r = mj
	goto dj
dk:
	mn = m.Env.PyObject_GetAttr(m, l0, f3)
	a = m.M
	s = mn
	goto dl
dm:
	gg = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gg {
		goto a0
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gh
	if gh != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
a0:
	gi = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gi {
		goto f
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gj
	if gj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto f
dn:
	f9 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < f9 {
		goto a1
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ga
	if ga != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
a1:
	gb = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gb {
		goto a2
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gc
	if gc != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
a2:
	gd = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gd {
		goto a3
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ge
	if ge != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
a3:
	if f8 == 0 {
		goto f
	}
	cH = 0
	gf = m.Env.PySet_New(m, cH)
	a = m.M
	if gf != 0 {
		jJ = gf
		jK = cH
		goto R
	}
	t = cH
	u = 88
	v = 0
	goto c
dc:
	gk = m.Env.PyObject_IsInstance(m, l0, aO)
	a = m.M
	if gk == -1 {
		aZ = 90
		a0 = aO
		goto h
	}
	gl = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gl {
		goto a4
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gm
	if gm != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
a4:
	cI = 0
	if gk == cI {
		d = cI
		goto o
	}
	mr = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[105])))
	ms = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gp = *(*int32)(unsafe.Add(a, uint32(ms)+72))
	if gp == 0 {
		goto do
	}
	mt = m.T0[gp].(func(*base.Module, int32, int32) int32)(m, l0, gn)
	a = m.M
	x = mt
dp:
	if x != 0 {
		goto dq
	}
	p = 91
	goto b
do:
	mu = m.Env.PyObject_GetAttr(m, l0, gn)
	a = m.M
	x = mu
	goto dp
dq:
	mv = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[106])))
	I = Fn8624(m, mw)
	a = m.M
	if I == 0 {
		aZ = 91
		a0 = x
		goto h
	}
	mx = m.G1
	my = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[107])))
	S = Fn8624(m, my)
	a = m.M
	if S == 0 {
		ji = I
		jj = 91
		jk = x
		goto aq
	}
	mz = m.Env.PyObject_IsInstance(m, x, I)
	a = m.M
	if mz != 0 {
		goto dr
	}
	mA = m.Env.PyObject_IsInstance(m, x, S)
	a = m.M
	gq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gq {
		goto a5
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gr
	if gr != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
a5:
	gs = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gs {
		goto a6
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gt
	if gt != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
a6:
	gu = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gu {
		goto a7
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gv
	if gv != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
a7:
	if mA == 0 {
		goto ar
	}
G:
	mB = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[108])))
	mC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gD = *(*int32)(unsafe.Add(a, uint32(mC)+72))
	if gD == 0 {
		goto ds
	}
	mD = m.T0[gD].(func(*base.Module, int32, int32) int32)(m, l0, gC)
	a = m.M
	T = mD
dt:
	if T != 0 {
		goto du
	}
	p = 92
	goto b
dr:
	gw = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gw {
		goto a8
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gx
	if gx != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
a8:
	gy = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gy {
		goto a9
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gz
	if gz != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
a9:
	gA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gA {
		goto G
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gB
	if gB != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto G
ds:
	mE = m.Env.PyObject_GetAttr(m, l0, gC)
	a = m.M
	T = mE
	goto dt
du:
	mF = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[83])))
	aP = Fn8624(m, mG)
	a = m.M
	if aP == 0 {
		aZ = 92
		a0 = T
		goto h
	}
	gE = m.Env.PyObject_IsInstance(m, T, aP)
	a = m.M
	if gE == -1 {
		ji = aP
		jj = 92
		jk = T
		goto aq
	}
	gF = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gF {
		goto ba
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gG
	if gG != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ba:
	gH = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gH {
		goto bb
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = gI
	if gI != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bb:
	if gE == 0 {
		goto ar
	}
	mH = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[108])))
	mI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gK = *(*int32)(unsafe.Add(a, uint32(mI)+72))
	if gK == 0 {
		goto dv
	}
	mJ = m.T0[gK].(func(*base.Module, int32, int32) int32)(m, l0, gJ)
	a = m.M
	J = mJ
dw:
	if J != 0 {
		goto dx
	}
	p = 93
	goto b
dv:
	mK = m.Env.PyObject_GetAttr(m, l0, gJ)
	a = m.M
	J = mK
	goto dw
dx:
	mL = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[85])))
	mM = *(*int32)(unsafe.Add(a, uint32(J)+4))
	gM = *(*int32)(unsafe.Add(a, uint32(mM)+72))
	if gM == 0 {
		goto dy
	}
	mN = m.T0[gM].(func(*base.Module, int32, int32) int32)(m, J, gL)
	a = m.M
	f = mN
dz:
	if f != 0 {
		goto dA
	}
	gN = 0
	aa = J
	ab = gN
	ac = 93
	ad = gN
	goto e
dy:
	mO = m.Env.PyObject_GetAttr(m, J, gL)
	a = m.M
	f = mO
	goto dz
dA:
	gO = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gO {
		goto bc
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gP
	if gP != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bc:
	cJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cJ {
		gR = cJ
		goto dB
	}
	gQ = cJ + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = gQ
	gR = gQ
dB:
	cK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gS = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < gS {
		K = cK
		cL = gR
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = gS + 1
	mP = *(*int32)(unsafe.Add(a, uint32(f)))
	mQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	K = mQ
	cL = mP
dC:
	if 1073741823 < cL {
		goto bd
	}
	gT = cL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gT
	if gT != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bd:
	gU = 0
	mR = m.G36
	mS = m.Env.PyObject_RichCompare(m, K, mR, int32(2))
	a = m.M
	gV = Fn8748(m, mS)
	a = m.M
	if gV < gU {
		goto H
	}
	if gV != 0 {
		bZ = gU
		goto be
	}
	gW = 0
	mT = m.G35
	mU = m.Env.PyObject_RichCompare(m, K, mT, int32(2))
	a = m.M
	gX = Fn8748(m, mU)
	a = m.M
	if gX < gW {
		goto H
	}
	if gX != 0 {
		bZ = gW
		goto be
	}
	mV = m.G52
	mW = m.Env.PyObject_RichCompare(m, K, mV, int32(2))
	a = m.M
	gY = Fn8748(m, mW)
	a = m.M
	if gY < 0 {
		goto H
	}
	bZ = base.B2i32(gY == 0)
be:
	gZ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gZ {
		goto bf
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = g0
	if g0 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	if bZ == 0 {
		goto bg
	}
	d = f
	goto o
H:
	hd = 93
	L = 0
	if K == L {
		g = f
		h = L
		i = hd
		j = L
		k = L
		goto a
	}
	bv = L
	at = K
	bw = f
	bx = hd
	by = L
	bz = L
	bA = L
	bB = L
	goto i
bg:
	mX = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[105])))
	mY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g2 = *(*int32)(unsafe.Add(a, uint32(mY)+72))
	if g2 == 0 {
		goto dD
	}
	mZ = m.T0[g2].(func(*base.Module, int32, int32) int32)(m, l0, g1)
	a = m.M
	U = mZ
dE:
	if U != 0 {
		goto dF
	}
	t = f
	u = 95
	v = 0
	goto c
bf:
	if bZ == 0 {
		goto bg
	}
	d = f
	goto o
dD:
	m0 = m.Env.PyObject_GetAttr(m, l0, g1)
	a = m.M
	U = m0
	goto dE
dF:
	g3 = 95
	cM = 0
	m1 = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[106])))
	aQ = Fn8624(m, m2)
	a = m.M
	if aQ == cM {
		aa = U
		ab = f
		ac = g3
		ad = cM
		goto e
	}
	g4 = m.Env.PyObject_IsInstance(m, U, aQ)
	a = m.M
	if g4 == -1 {
		b7 = U
		b8 = f
		b9 = g3
		ca = cM
		cb = aQ
		goto n
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < g5 {
		goto bh
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = g6
	if g6 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bh:
	g7 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < g7 {
		goto bi
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = g8
	if g8 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bi:
	if g4 == 0 {
		goto dG
	}
	g9 = 0
	ha = m.Env.PyNumber_Positive(m, f)
	a = m.M
	if ha != 0 {
		hi = ha
		hj = g9
		goto as
	}
	t = f
	u = 96
	v = g9
	goto c
dG:
	hb = 0
	hc = m.Env.PyNumber_Negative(m, f)
	a = m.M
	if hc != 0 {
		hi = hc
		hj = hb
		goto as
	}
	t = f
	u = 98
	v = hb
	goto c
at:
	t = 0
	u = he
	v = hf
	goto c
ci:
	hl = m.Env.PyObject_IsInstance(m, l0, aR)
	a = m.M
	if hl != -1 {
		goto dH
	}
	b5 = 100
	b6 = aR
I:
	jn = d
	jo = b5
	jp = 0
	jq = b6
	goto an
dH:
	hm = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < hm {
		goto bj
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = hn
	if hn != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bj:
	if hl == 0 {
		goto p
	}
	m5 = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[105])))
	m6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hp = *(*int32)(unsafe.Add(a, uint32(m6)+72))
	if hp == 0 {
		goto dI
	}
	m7 = m.T0[hp].(func(*base.Module, int32, int32) int32)(m, l0, ho)
	a = m.M
	y = m7
dJ:
	if y != 0 {
		goto dK
	}
	b1 = 101
J:
	t = d
	u = b1
	v = 0
	goto c
q:
	n1 = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[109])))
	iP = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < iP {
		iQ = c0
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = iP + 1
	n2 = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[109])))
	iQ = n3
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = iQ
	n4 = m.G1
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[110])))
	n6 = m.G5
	c = Fn8764(m, l0, n5, n6)
	a = m.M
	if c != 0 {
		goto dM
	}
	g = d
	h = 0
	i = 112
	j = n
	k = o
	goto a
bk:
	n = iO
	o = 0
	goto q
p:
	iO = 0
	goto bk
dI:
	m8 = m.Env.PyObject_GetAttr(m, l0, ho)
	a = m.M
	y = m8
	goto dJ
dK:
	m9 = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[111])))
	N = Fn8624(m, na)
	a = m.M
	if N == 0 {
		b5 = 101
		b6 = y
		goto I
	}
	nb = m.G1
	nc = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[112])))
	V = Fn8624(m, nc)
	a = m.M
	if V != 0 {
		goto dN
	}
	cX = N
	cY = 101
	cZ = y
bl:
	b7 = cX
	b8 = d
	b9 = cY
	ca = 0
	cb = cZ
	goto n
dN:
	nd = m.Env.PyObject_IsInstance(m, y, N)
	a = m.M
	if nd != 0 {
		goto dO
	}
	ne = m.Env.PyObject_IsInstance(m, y, V)
	a = m.M
	hq = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hq {
		goto bm
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hr
	if hr != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bm:
	hs = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hs {
		goto bn
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ht
	if ht != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bn:
	hu = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hu {
		goto bo
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hv
	if hv != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bo:
	if ne == 0 {
		goto p
	}
K:
	nf = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[113])))
	ng = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hD = *(*int32)(unsafe.Add(a, uint32(ng)+72))
	if hD == 0 {
		goto dP
	}
	nh = m.T0[hD].(func(*base.Module, int32, int32) int32)(m, l0, hC)
	a = m.M
	z = nh
dQ:
	if z != 0 {
		goto dR
	}
	b1 = 102
	goto J
dO:
	hw = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hw {
		goto bp
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hx
	if hx != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bp:
	hy = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hy {
		goto bq
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = hz
	if hz != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bq:
	hA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hA {
		goto K
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hB
	if hB != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto K
dP:
	ni = m.Env.PyObject_GetAttr(m, l0, hC)
	a = m.M
	z = ni
	goto dQ
dR:
	nj = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[83])))
	O = Fn8624(m, nk)
	a = m.M
	if O == 0 {
		b5 = 102
		b6 = z
		goto I
	}
	nl = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[100])))
	W = Fn8624(m, nm)
	a = m.M
	if W == 0 {
		cX = O
		cY = 102
		cZ = z
		goto bl
	}
	nn = m.Env.PyObject_IsInstance(m, z, O)
	a = m.M
	if nn != 0 {
		goto dS
	}
	no = m.Env.PyObject_IsInstance(m, z, W)
	a = m.M
	hE = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hE {
		goto br
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = hF
	if hF != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
br:
	hG = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < hG {
		goto bs
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = hH
	if hH != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bs:
	hI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hI {
		goto bt
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hJ
	if hJ != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bt:
	if no == 0 {
		goto p
	}
L:
	np = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[114])))
	nq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hR = *(*int32)(unsafe.Add(a, uint32(nq)+72))
	if hR == 0 {
		goto dT
	}
	nr = m.T0[hR].(func(*base.Module, int32, int32) int32)(m, l0, hQ)
	a = m.M
	X = nr
dU:
	if X != 0 {
		goto dV
	}
	b1 = 103
	goto J
dS:
	hK = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hK {
		goto bu
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = hL
	if hL != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bu:
	hM = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < hM {
		goto bv
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = hN
	if hN != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bv:
	hO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hO {
		goto L
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hP
	if hP != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto L
dT:
	ns = m.Env.PyObject_GetAttr(m, l0, hQ)
	a = m.M
	X = ns
	goto dU
dV:
	nt = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[83])))
	aS = Fn8624(m, nu)
	a = m.M
	if aS == 0 {
		b5 = 103
		b6 = X
		goto I
	}
	hS = m.Env.PyObject_IsInstance(m, X, aS)
	a = m.M
	if hS == -1 {
		cX = aS
		cY = 103
		cZ = X
		goto bl
	}
	hT = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hT {
		goto bw
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hU
	if hU != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bw:
	hV = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < hV {
		goto bx
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = hW
	if hW != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bx:
	if hS == 0 {
		goto p
	}
	nv = m.G1
	nw = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[88])))
	P = Fn8624(m, nw)
	a = m.M
	if P == 0 {
		goto by
	}
	nx = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[113])))
	ny = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hY = *(*int32)(unsafe.Add(a, uint32(ny)+72))
	if hY == 0 {
		goto dW
	}
	nz = m.T0[hY].(func(*base.Module, int32, int32) int32)(m, l0, hX)
	a = m.M
	aT = nz
dX:
	if aT != 0 {
		goto dY
	}
	bn = 0
	au = bn
	av = d
	aw = bn
	ax = 104
	ay = bn
	az = bn
	aA = P
	aB = bn
	goto j
by:
	b1 = 104
	goto J
dW:
	nA = m.Env.PyObject_GetAttr(m, l0, hX)
	a = m.M
	aT = nA
	goto dX
dY:
	nB = *(*int32)(unsafe.Add(a, uint32(P)+4))
	nC = m.G43
	if nB == nC {
		goto dZ
	}
	cP = 0
	h3 = b + 4
	h4 = -2147483647
	bo = P
d0:
	*(*int32)(unsafe.Add(a, uint32(b))) = cP
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aT
	e = Fn8626(m, bo, h3, h4, 0)
	a = m.M
	Fn8602(m, cP)
	a = m.M
	h5 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < h5 {
		goto bz
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = h6
	if h6 != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bz:
	h7 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < h7 {
		goto bA
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = h8
	if h8 != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
bA:
	if e == 0 {
		goto by
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cQ {
		ia = cQ
		goto d1
	}
	h9 = cQ + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = h9
	ia = h9
d1:
	cR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ib = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < ib {
		cS = ia
		A = cR
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = ib + 1
	nD = *(*int32)(unsafe.Add(a, uint32(e)))
	nE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cS = nD
	A = nE
d2:
	if 1073741823 < cS {
		goto bB
	}
	ic = cS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ic
	if ic != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bB:
	id = 0
	nF = m.G36
	nG = m.Env.PyObject_RichCompare(m, A, nF, int32(2))
	a = m.M
	ie = Fn8748(m, nG)
	a = m.M
	if ie < id {
		iM = id
		goto bC
	}
	if ie != 0 {
		goto d3
	}
	ig = 0
	nH = m.G35
	nI = m.Env.PyObject_RichCompare(m, A, nH, int32(2))
	a = m.M
	ih = Fn8748(m, nI)
	a = m.M
	if ih < ig {
		iM = ig
		goto bC
	}
	ii = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ii {
		goto bD
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ij
	if ij != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bD:
	if ih == 0 {
		iO = e
		goto bk
	}
M:
	nJ = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[88])))
	Q = Fn8624(m, nK)
	a = m.M
	if Q != 0 {
		goto d4
	}
	im = 0
	g = d
	h = im
	i = 105
	j = e
	k = im
	goto a
dZ:
	cN = *(*int32)(unsafe.Add(a, uint32(P)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(P)+12))
	hZ = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < hZ {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = hZ + 1
d5:
	h0 = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < h0 {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = h0 + 1
d6:
	h1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < h1 {
		goto bE
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = h2
	if h2 != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bE:
	cP = cO
	h3 = b
	h4 = 2
	bo = cN
	goto d0
bC:
	iN = 0
	df = d
	dg = iN
	dh = 104
	di = e
	dj = iM
	dk = A
	dl = iN
	goto bY
d3:
	ik = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ik {
		goto M
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = il
	if il != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto M
d4:
	nL = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[114])))
	nM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	io = *(*int32)(unsafe.Add(a, uint32(nM)+72))
	if io == 0 {
		goto d7
	}
	nN = m.T0[io].(func(*base.Module, int32, int32) int32)(m, l0, in)
	a = m.M
	aU = nN
d8:
	if aU != 0 {
		goto d9
	}
	ip = 0
	a7 = Q
	a8 = d
	a9 = ip
	ba = 105
	bb = e
	bc = ip
	goto t
d7:
	nO = m.Env.PyObject_GetAttr(m, l0, in)
	a = m.M
	aU = nO
	goto d8
d9:
	nP = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	nQ = m.G43
	if nP == nQ {
		goto ea
	}
	bp = Q
	iu = b + 4
	cV = 0
	iv = -2147483647
eb:
	*(*int32)(unsafe.Add(a, uint32(b))) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aU
	l = Fn8626(m, bp, iu, iv, 0)
	a = m.M
	Fn8602(m, cV)
	a = m.M
	iw = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < iw {
		goto bF
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ix
	if ix != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bF:
	iy = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < iy {
		goto bG
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = iz
	if iz != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
bG:
	iA = 0
	if l != 0 {
		goto ec
	}
	g = d
	h = iA
	i = 105
	j = e
	k = 0
	goto a
ea:
	cT = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	iq = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < iq {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = iq + 1
ed:
	ir = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < ir {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = ir + 1
ee:
	is = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < is {
		goto bH
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = it
	if it != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bH:
	bp = cT
	iu = b
	cV = cU
	iv = 2
	goto eb
ec:
	bq = *(*int32)(unsafe.Add(a, uint32(l)))
	if bq < 1073741824 {
		goto ef
	}
	nR = *(*int32)(unsafe.Add(a, uint32(l)+4))
	nS = m.G52
	if nR != nS {
		n = e
		o = l
		goto q
	}
bI:
	nV = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[105])))
	nW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iD = *(*int32)(unsafe.Add(a, uint32(nW)+72))
	if iD == 0 {
		goto eg
	}
	nX = m.T0[iD].(func(*base.Module, int32, int32) int32)(m, l0, iC)
	a = m.M
	ar = nX
eh:
	if ar != 0 {
		goto ei
	}
	g = d
	h = iA
	i = 107
	j = e
	k = l
	goto a
ef:
	*(*int32)(unsafe.Add(a, uint32(l))) = bq + 1
	iB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if bq == 1073741823 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bq
	if bq != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	nT = m.G52
	if iB != nT {
		n = e
		o = l
		goto q
	}
	goto bI
bJ:
	nU = m.G52
	if iB != nU {
		n = e
		o = l
		goto q
	}
	goto bI
eg:
	nY = m.Env.PyObject_GetAttr(m, l0, iC)
	a = m.M
	ar = nY
	goto eh
ei:
	nZ = m.G1
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[111])))
	aV = Fn8624(m, n0)
	a = m.M
	if aV != 0 {
		goto ej
	}
	iF = 0
ek:
	au = iF
	av = d
	aw = 0
	ax = 107
	ay = e
	az = l
	aA = ar
	aB = 0
	goto j
el:
	iG = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < iG {
		goto bK
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = iH
	if iH != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bK:
	iI = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < iI {
		goto bL
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = iJ
	if iJ != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bL:
	if iE == 0 {
		goto em
	}
	b0 = 0
	iK = Fn8762(m, e, l, b0)
	a = m.M
	if iK == b0 {
		goto en
	}
	aC = iK
	B = d
	C = b0
	D = e
	E = l
	goto g
ej:
	iE = m.Env.PyObject_IsInstance(m, ar, aV)
	a = m.M
	if iE != -1 {
		goto el
	}
	iF = aV
	goto ek
em:
	cW = 0
	iL = Fn8763(m, e, l)
	a = m.M
	if iL == cW {
		goto eo
	}
	aC = iL
	B = d
	C = cW
	D = e
	E = l
	goto g
en:
	g = d
	h = b0
	i = 108
	j = e
	k = l
	goto a
eo:
	g = d
	h = cW
	i = 110
	j = e
	k = l
	goto a
dM:
	c1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c1 {
		iS = c1
		goto ep
	}
	iR = c1 + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = iR
	iS = iR
ep:
	n7 = m.G31
	if c == n7 {
		goto bM
	}
	n8 = m.G30
	if c == n8 {
		goto bM
	}
	n9 = m.G5
	if c != n9 {
		goto eq
	}
bM:
	oa = m.G31
	c2 = iS
	iU = base.B2i32(c != oa)
er:
	if 1073741823 < c2 {
		goto bN
	}
	iV = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = iV
	if iV != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bN:
	if iU != 0 {
		goto r
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oc = m.G17
	if c3 != oc {
		goto es
	}
	iW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iW {
		as = c
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = iW + 1
	as = c
bO:
	oo = m.G1
	op = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[115])))
	aW = m.Env.PyUnicode_Concat(m, op, as)
	a = m.M
	if aW != 0 {
		goto et
	}
	a7 = as
	a8 = d
	a9 = c
	ba = 113
	bb = n
	bc = o
	goto t
eq:
	iT = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if !(0 <= iT) {
		a1 = c
		a2 = d
		a3 = c
		a4 = 112
		a5 = n
		a6 = o
		goto k
	}
	ob = *(*int32)(unsafe.Add(a, uint32(c)))
	c2 = ob
	iU = base.B2i32(iT == 0)
	goto er
r:
	oq = m.G1
	i5 = 114
	b3 = m.Env.PyObject_Repr(m, l0)
	a = m.M
	if b3 != 0 {
		goto eu
	}
	g = d
	h = c
	i = i5
	j = n
	k = o
	goto a
es:
	od = m.G36
	if c3 != od {
		goto ev
	}
	oe = m.G36
	of = *(*int32)(unsafe.Add(a, uint32(oe)+44))
	og = m.T0[of].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b2 = og
bP:
	if b2 != 0 {
		as = b2
		goto bO
	}
	g = d
	h = c
	i = 113
	j = n
	k = o
	goto a
ev:
	oh = m.G35
	if c3 == oh {
		oi = m.G35
		oj = *(*int32)(unsafe.Add(a, uint32(oi)+44))
		ok = m.T0[oj].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		b2 = ok
		goto bP
	}
	ol = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[116])))
	on = m.Env.PyObject_Format(m, c, om)
	a = m.M
	b2 = on
	goto bP
et:
	iX = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < iX {
		goto bQ
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = iY
	if iY != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bQ:
	iZ = Fn8765(m, b+12, aW)
	a = m.M
	if iZ == 0 {
		i0 = 0
		au = i0
		av = d
		aw = c
		ax = 113
		ay = n
		az = o
		aA = aW
		aB = i0
		goto j
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < i1 {
		goto bR
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = i2
	if i2 != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bR:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = iZ
	i3 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < i3 {
		goto r
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = i4
	if i4 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
	goto r
eu:
	or = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[116])))
	os = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	ot = m.G17
	if os == ot {
		aX = b3
		goto bS
	}
	i6 = Fn8766(m, b3, or)
	a = m.M
	if i6 != 0 {
		aX = i6
		goto bS
	}
	g = d
	h = c
	i = i5
	j = n
	k = o
	goto a
bS:
	ou = m.G1
	ov = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[117])))
	aY = m.Env.PyUnicode_Concat(m, ov, aX)
	a = m.M
	if aY == 0 {
		bJ = 0
		bK = d
		bL = c
		bM = 114
		bN = n
		bO = o
		bP = aX
		goto P
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < i7 {
		goto bT
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = i8
	if i8 != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bT:
	ow = *(*int32)(unsafe.Add(a, uint32(b)+12))
	br = m.Env.PyUnicode_Concat(m, ow, aY)
	a = m.M
	if br == 0 {
		i9 = 0
		bv = o
		at = aY
		bw = d
		bx = 114
		by = n
		bz = i9
		bA = i9
		bB = c
		goto i
	}
	ja = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ja {
		goto bU
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = jb
	if jb != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bU:
	jc = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = jc
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = br
	ox = m.G25
	oy = *(*int32)(unsafe.Add(a, uint32(ox)))
	bs = Fn8626(m, oy, b+4, -2147483647, jc)
	a = m.M
	jd = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < jd {
		goto bV
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = je
	if je != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
bV:
	b4 = 114
	if bs == 0 {
		g = d
		h = c
		i = b4
		j = n
		k = o
		goto a
	}
	jf = 0
	Fn8661(m, bs, jf, jf)
	a = m.M
	jg = *(*int32)(unsafe.Add(a, uint32(bs)))
	if !(jg <= 1073741823) {
		g = d
		h = c
		i = b4
		j = n
		k = o
		goto a
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = jh
	if jh != 0 {
		g = d
		h = c
		i = b4
		j = n
		k = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	g = d
	h = c
	i = b4
	j = n
	k = o
	goto a
z:
	t = cn
	u = jw
	v = 0
	goto c
}
func Fn11900(m *base.Module, l0 int32) int32 {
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
	kl = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[118])))
	cd = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[119])))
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
	c0 = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[120])))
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
	ab = Fn11686(m, aH, c6, c7, c8)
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
	kw = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[118])))
	cg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[121])))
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
	ba = Fn11686(m, aJ, dr, ds, dt)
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
	Fn11877(m, ar, b+44, b+40, b+36)
	a = m.M
	hh = m.G1
	ma = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[118])))
	cH = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[119])))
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
	hl = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[120])))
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
	Fn11877(m, ax, b+20, b+16, b+12)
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
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[122])))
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
	Fn11698(m, kd+9328, aE, kd+1714)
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
	Fn11698(m, dm+9328, 257, dm+1714)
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
	cZ = Fn11701(m, cd)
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
	Fn11698(m, dl+9328, 257, dl+1714)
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
	di = Fn11701(m, cg)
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
	dA = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[123])))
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
	dE = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[124])))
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
	Fn11877(m, ae, b+44, b+40, b+36)
	a = m.M
	gn = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[118])))
	cA = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[125])))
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
	bu = Fn11686(m, aV, gw, gx, gy)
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
	bc = Fn11686(m, aM, d5, d6, d7)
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
	kQ = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[118])))
	ck = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[125])))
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
	kN = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[126])))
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
	dW = Fn11701(m, ck)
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
	kX = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[118])))
	cp = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[119])))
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
	ej = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[120])))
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
	Fn11877(m, ai, b+24, b+28, b+32)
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
	lB = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[122])))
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
	fr = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[127])))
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
	eP = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[127])))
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
	lf = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[122])))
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
	eh = Fn11701(m, cp)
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
	s = Fn11686(m, aO, eq, er, es)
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
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[128])))
	if k9 == 0 {
		goto bd
	}
	if s == l0 {
		goto bd
	}
	bd = 0
	la = m.G23
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	Fn11732(m, lb, bd, bd, bd)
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
	lt = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[118])))
	cu = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[129])))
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
	bf = Fn11686(m, aR, e4, e5, e6)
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
	eZ = Fn11701(m, cu)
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
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[129])))
	D = Fn11685(m, lQ)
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
	bi = Fn11686(m, aS, fE, fF, 0)
	a = m.M
	Fn11661(m, cz)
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
	gr = Fn11701(m, cA)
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
	hk = Fn11701(m, cH)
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
	G = Fn11686(m, aZ, hs, ht, hu)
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
	mm = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[128])))
	if mm == 0 {
		goto dH
	}
	if G != l0 {
		bH = 0
		mn = m.G23
		mo = *(*int32)(unsafe.Add(a, uint32(mn)))
		Fn11732(m, mo, bH, bH, bH)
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
	mq = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[122])))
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
	hK = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[127])))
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
	mE = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[118])))
	cK = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[129])))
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
	bI = Fn11686(m, a2, h0, h1, h2)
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
	hV = Fn11701(m, cK)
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
	iH = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[127])))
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
	m4 = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[118])))
	cR = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[129])))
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
	bS = Fn11686(m, a7, iX, iY, iZ)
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
	iS = Fn11701(m, cR)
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
