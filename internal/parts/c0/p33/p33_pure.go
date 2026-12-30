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
	*(*int32)(unsafe.Add(a, uint32(b))) = a2 + 46766
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a2 + 30144
	kN = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto bP
	}
	eq = a2 + 6181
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
	kQ = m.Env.PyErr_Format(m, kP, a2+122397, b)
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
	Fn388(m, kA+46747, 2019, kA+2351)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cD + 46766
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cD + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cD + 30144
	oh = m.G10
	oi = *(*int32)(unsafe.Add(a, uint32(oh)))
	oj = m.Env.PyErr_Format(m, oi, cD+122397, b+32)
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
	kF = Fn524(m, l3, l1+l2<<2, b+64, cO, b+96, l2, cJ, kE+46766, cO)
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
	eq = a2 + 7131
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
	Fn388(m, j0+46747, w, j0+2351)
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
func Fn1609(m *base.Module, l0 int32) int32 {
	a := m.M
	var hI, b, hJ, ck, hK, hL, hM, cl, cm, bp, bG, cn, co, cp, cq, cr int32
	var cs, bH, hN, hO, hP, hQ, bI, ct, bJ, cu, hR, cv, bK, hS, cw, hT int32
	var cx, cy, cz, cA, cB, cC, cD, bL, y, aU, cE, cF, bM, hU, hV, am int32
	var bq, X, hW, hX, cG, cH, hY, cI, cJ, bN, aV, hZ, h0, bO, br, bP int32
	var bQ, bs, bt, bR, bS, bu, bT, h1, h2, cK, cL, bv, h3, bw, cM, cN int32
	var h4, cO, cP, bU, bx, cQ, h5, cR, cS, bV, bW, cT, cU, cV, cW, cX int32
	var bX, cY, h6, h7, h8, cZ, by, h9, c0, c1, ia, c2, ib, c3, aW, c4 int32
	var c5, c6, c7, ic, id, bY, ie, ig, ih, c8, c9, da, db, dc, dd, de int32
	var ii, ij, ik, il, bZ, im, df, in, b0, io, dg, dh, di, b1, dj, dk int32
	var b2, dl, dm, dn, do, ip, iq, ir, b3, is, it, iu, iv, b4, iw, ix int32
	var dp, iy, iz, iA, iB, iC, iD, iE, iF, iG, iH, iI, iJ, iK, iL, iM int32
	var iN, iO, iP, iQ, dq, iR, P, iS, dr, Y, ds, iT, dt, an, iU, iV int32
	var iW, du, dv, dw, dx, b5, iX, iY, iZ, i0, bz, i1, i2, dy, l, aX int32
	var dz, dA, dB, dC, J, dD, ao, i3, i4, i5, dE, dF, ap, i6, i7, i8 int32
	var dG, dH, aq, i9, ja, jb, dI, dJ, ar, jc, jd, je, dK, dL, as, jf int32
	var jg, jh, dM, dN, dO, dP, dQ, ji, b6, jj, Z, dR, jk, dS, at, jl int32
	var jm, jn, dT, dU, dV, dW, aY, jo, jp, jq, jr, b7, js, s, bA, dX int32
	var dY, dZ, T, d0, au, jt, ju, jv, d1, d2, av, jw, jx, jy, d3, d4 int32
	var aw, jz, jA, jB, d5, d6, ax, jC, jD, jE, d7, d8, d9, ea, b8, jF int32
	var jG, jH, aa, eb, jI, ec, ay, jJ, jK, jL, ed, ee, ef, eg, b9, jM int32
	var jN, eh, jO, ab, ei, jP, ej, az, jQ, jR, jS, ek, el, em, en, ca int32
	var jT, jU, eo, jV, ac, ep, jW, eq, aA, jX, jY, jZ, er, es, et, eu int32
	var bB, j0, j1, j2, j3, K, ev, ew, bC, ex, aB, j4, j5, j6, ey, ez int32
	var aC, j7, j8, j9, eA, eB, eC, eD, ka, kb, L, kc, kd, ke, kf, eE int32
	var eF, eG, eH, eI, eJ, cb, kg, N, eK, eL, bD, eM, aD, kh, ki, kj int32
	var eN, eO, aE, kk, kl, km, eP, eQ, eR, eS, eT, kn, ko, aZ, kp, kq int32
	var aF, eU, eV, eW, eX, kr, ks, kt, eY, eZ, e0, ku, kv, a0, kw, kx int32
	var aG, e1, e2, e3, e4, ky, kz, kA, e5, e6, e7, kB, kC, a1, kD, kE int32
	var aH, e8, e9, fa, fb, kF, kG, kH, fc, fd, fe, kI, kJ, a2, kK, kL int32
	var aI, ff, fg, fh, fi, kM, kN, kO, fj, fk, fl, kP, kQ, a3, kR, kS int32
	var aJ, fm, fn, fo, fp, kT, kU, kV, fq, fr, fs, kW, kX, a4, kY, kZ int32
	var aK, ft, fu, fv, fw, k0, k1, k2, fx, fy, k3, k4, O, a5, z, fz int32
	var k5, k6, k7, fA, k8, k9, la, fB, lb, lc, ld, a6, le, fC, lf, lg int32
	var lh, ad, li, a7, aL, fD, fE, fF, fG, fH, fI, lj, lk, ll, fJ, fK int32
	var lm, ln, D, u, a8, fL, lo, lp, lq, fM, lr, ls, lt, fN, lu, lv int32
	var lw, fO, lx, ly, lz, a9, lA, fP, lB, lC, lD, ae, lE, ba, aM, fQ int32
	var fR, fS, fT, fU, fV, lF, lG, lH, fW, fX, lI, lJ, C, p, aN, fY int32
	var lK, lL, lM, fZ, lN, lO, lP, f0, lQ, lR, lS, f1, lT, lU, lV, f2 int32
	var lW, lX, lY, bb, lZ, f3, l1, l2, l3, af, l4, bc, aO, f4, f5, f6 int32
	var f7, f8, f9, l5, l6, l7, ga, gb, l8, l9, A, U, n, gc, ma, mb int32
	var mc, gd, md, me, mf, ge, mg, mh, mi, gf, mj, mk, ml, gg, mm, mn int32
	var mo, gh, mp, mq, mr, bd, ms, gi, mt, mu, mv, ag, mw, be, aP, gj int32
	var gk, gl, gm, gn, gp, mx, my, mz, gq, gr, mA, mB, x, Q, k, gs int32
	var mC, mD, mE, gt, mF, mG, mH, gu, mI, mJ, mK, gv, mL, mM, mN, gw int32
	var mO, mP, mQ, gx, mR, mS, mT, gy, mU, mV, mW, bf, mX, gz, mY, mZ int32
	var m0, ah, m1, bg, aQ, gA, gB, gC, gD, gE, gF, m2, m3, m4, gG, gH int32
	var m5, m6, R, E, cc, gI, m7, m8, m9, gJ, na, nb, nc, bh, nd, gK int32
	var ne, nf, ng, ai, nh, bi, aR, gL, gM, gN, gO, gP, gQ, ni, nj, nk int32
	var gR, gS, F, gT, cd, gU, nl, nm, nn, gV, gW, no, np, nq, ce, bj int32
	var nr, ns, nt, nu, V, nv, bk, gX, nw, nx, ny, gY, gZ, nz, nA, S int32
	var G, cf, g0, nB, nC, nD, g1, nE, nF, nG, bl, nH, g2, nI, nJ, nK int32
	var aj, nL, bm, aS, g3, g4, g5, g6, g7, nM, nN, nO, g8, g9, B, bE int32
	var ha, nP, nQ, nR, hb, nS, nT, nU, hc, nV, nW, nX, bn, nY, hd, nZ int32
	var n0, n1, W, n2, bo, he, n3, n4, n5, hf, hg, aT, hh, n6, n7, n8 int32
	var hi, hj, hk, hl, i, j, h, hm, hn, ak, al, ho, hp, t, v, w int32
	var f, g, e, hq, hr, hs, ht, q, o, r, hu, hv, H, I, hw, hx int32
	var hy, n9, oa, ob, cg, ch, hz, hA, hB, hC, c, d, oc, hD, od, oe int32
	var ci, hE, bF, of, hF, hG, og, oh, oi, oj, ok, ol, hH, cj int32
	var om, on, oo int64
	_, _, _, _, _, _, _, _, _, _ = hR, li, lE, l4, mw, m1, nh, nv, nL, n2
	hI = m.G0
	b = hI - 256
	m.G0 = b
	hJ = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[30])))
	if ck == 0 {
		goto a0
	}
	if ck != l0 {
		goto a1
	}
	cj = 0
v:
	m.G0 = b + 256
	return cj
a0:
	cl = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cl {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cl + 1
a2:
	cm = m.G1
	*(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[30]))) = l0
	bp = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[31]))) = bp
	bG = 0
	if bp != 0 {
		goto a3
	}
	c = bG
	d = 1
a:
	oc = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[30])))
	if hD == 0 {
		goto a4
	}
	od = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[31])))
	if c^1|base.B2i32(oe == 0) != 0 {
		bF = hD
		goto a5
	}
	ci = m.G1
	Fn1633(m, ci+25657, d, ci+1515)
	a = m.M
	hE = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[30])))
	if hE == 0 {
		goto i
	}
	bF = hE
a5:
	of = m.G1
	*(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[30]))) = 0
	hF = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < hF {
		goto i
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = hG
	if hG != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
i:
	ok = m.G1
	ol = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[30])))
	if ol != 0 {
		goto a6
	}
	hH = -1
a7:
	cj = hH
	goto v
a1:
	hK = m.G1
	hL = m.G6
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	m.Env.PyErr_SetString(m, hM, hK+118813)
	a = m.M
	cj = -1
	goto v
a3:
	cn = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cn {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cn + 1
a8:
	co = m.G1
	cp = m.Env.PyImport_AddModuleRef(m, co+24444)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[32]))) = cp
	if cp == 0 {
		c = bG
		d = 1
		goto a
	}
	cq = m.G1
	cr = m.Env.PyImport_AddModuleRef(m, cq+78359)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[33]))) = cr
	if cr == 0 {
		c = bG
		d = 1
		goto a
	}
	cs = 0
	bH = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[30])))
	hO = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[32])))
	hP = m.Env.PyObject_SetAttrString(m, hN, bH+104043, hO)
	a = m.M
	if !(cs <= hP) {
		c = cs
		d = 1
		goto a
	}
	hQ = m.G7
	bI = *(*int32)(unsafe.Add(a, uint32(hQ)))
	if bI&-65536 == 51314688 {
		goto a9
	}
	ct = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(bI) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(bI)>>(uint(ct)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	bJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bJ + 25662
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bJ + 60639
	cu = b + 48
	hR = m.Env.PyOS_snprintf(m, cu, int32(200), bJ+90976, b+ct)
	a = m.M
	cv = 1
	bK = 0
	hS = m.Env.PyErr_WarnEx(m, bK, cu, cv)
	a = m.M
	if hS < bK {
		c = bK
		d = cv
		goto a
	}
a9:
	cw = 0
	hT = m.G1
	cx = m.Env.PyTuple_New(m, cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[34]))) = cx
	if cx == 0 {
		c = cw
		d = 1
		goto a
	}
	cy = 0
	cz = m.G1
	cA = m.Env.PyBytes_FromStringAndSize(m, cz+122975, cy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[35]))) = cA
	if cA == 0 {
		c = cy
		d = 1
		goto a
	}
	cB = 0
	cC = m.G1
	cD = m.Env.PyUnicode_FromStringAndSize(m, cC+122975, cB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[36]))) = cD
	if cD == 0 {
		c = cB
		d = 1
		goto a
	}
	bL = 0
	y = m.Env.PyBytes_FromStringAndSize(m, bL, int32(1653))
	a = m.M
	if y == bL {
		c = bL
		d = 1
		goto a
	}
	aU = y + 16
	cE = 0
	cF = cE
	bM = cE
ba:
	hU = m.G1
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(hU+276208+bM))))
	am = cF
	bq = hV | 65280
	X = bM + 1
bb:
	if bq&1 == 0 {
		goto bc
	}
	hW = m.G1
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(hW+276208+X))))
	*(*uint8)(unsafe.Add(a, uint32(aU+am))) = uint8(hX)
	cG = 1
	bs = am + cG
	bt = X + cG
bd:
	if 1653 <= uint32(bs) {
		goto be
	}
	if bq&512 == 0 {
		cF = bs
		bM = bt
		goto ba
	}
	am = bs
	bq = int32(uint32(bq) >> 1)
	X = bt
	goto bb
be:
	if bt != 1011 {
		goto bf
	}
	bR = 0
	bS = bR
	bu = bR
	bT = bR
bg:
	h1 = m.G1
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(h1+275616+bu))))
	cK = h2 & 63
	cL = 0
	bv = m.Env.PyUnicode_DecodeUTF8(m, aU+bS, cK, cL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bv
	if bv == cL {
		bw = bv
		goto w
	}
	if uint32(bT) < 32 {
		bw = bv
		goto w
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bw = h3
w:
	if bw != 0 {
		goto bh
	}
	cM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cM {
		goto x
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cN
	if cN != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
x:
	c = 0
	d = 1
	goto a
bc:
	cH = X + 2
	hY = m.G1
	cI = hY + 276208 + X
	cJ = int32(*(*int8)(unsafe.Add(a, uint32(cI))))
	bN = cJ & 255
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(cI+1))))
	if cJ <= -1 {
		goto bi
	}
	bO = cH
	br = aV
	bP = bN
y:
	bQ = br + 3
	if bQ == 0 {
		goto bj
	}
	base.MemoryCopy(m, aU+am, aU+(am-(bP+br))+-3, bQ)
bj:
	bs = bQ + am
	bt = bO
	goto bd
bi:
	if !(base.I32_extend8_s(aV) < 0) {
		bO = cH
		br = aV & 31
		bP = aV<<2&384 + bN
		goto y
	}
	hZ = m.G1
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(hZ+276208+X+2))))
	bO = X + 3
	br = h0
	bP = aV<<7&16256 + bN
	goto y
z:
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	c = hB
	d = hC
	goto a
bf:
	n9 = m.G1
	oa = m.G6
	ob = *(*int32)(unsafe.Add(a, uint32(oa)))
	m.Env.PyErr_SetString(m, ob, n9+89267)
	a = m.M
	cg = 1
	ch = 0
	hz = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hz {
		c = ch
		d = cg
		goto a
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hA
	if hA != 0 {
		c = ch
		d = cg
		goto a
	}
	hB = ch
	hC = cg
	goto z
bk:
	bU = cO
	bx = -52
bl:
	cQ = m.G1
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(cQ+276144+bx+52))))
	cR = h5 & 31
	cS = m.Env.PyBytes_FromStringAndSize(m, aU+bU, cR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cQ+901460+bx+828))) = cS
	if cS != 0 {
		goto bm
	}
	bV = 1
	bW = 0
	cT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cT {
		c = bW
		d = bV
		goto a
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cU
	if cU == 0 {
		hB = bW
		hC = bV
		goto z
	}
	c = bW
	d = bV
	goto a
bh:
	h4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(h4+901460+bu+252))) = bw
	cO = bS + cK
	cP = bT + 1
	if cP != 131 {
		bS = cO
		bu = bu + 4
		bT = cP
		goto bg
	}
	goto bk
bn:
	cW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cW {
		goto A
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cX
	if cX != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
A:
	bX = 252
bo:
	cY = 1
	h6 = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(h6+901460+bX)))
	h8 = m.Env.PyObject_Hash(m, h7)
	a = m.M
	if h8 == -1 {
		goto bp
	}
	cZ = bX + 4
	if cZ != 828 {
		bX = cZ
		goto bo
	}
	by = 0
	h9 = m.G1
	c0 = m.Env.PyLong_FromLong(m, by)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[37]))) = c0
	if c0 == by {
		c = by
		d = cY
		goto a
	}
	c1 = 1
	ia = m.G1
	c2 = m.Env.PyLong_FromLong(m, c1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[38]))) = c2
	if c2 == 0 {
		c = by
		d = c1
		goto a
	}
	ib = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = ib
	c3 = 1
	aW = m.Env.PyTuple_Pack(m, c3, b)
	a = m.M
	if aW == 0 {
		goto bq
	}
	c4 = m.G1
	c5 = Fn1610(m, 0, c4+655200, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[39]))) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < c6 {
		bY = c5
		goto br
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = c7
	if c7 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bs:
	ic = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[39])))
	bY = id
br:
	if bY != 0 {
		c8 = bY
		goto B
	}
bq:
	ie = m.Env.PyErr_Occurred(m)
	a = m.M
	if ie == 0 {
		goto bt
	}
	c = c3
	d = 1
	goto a
bm:
	cV = bx + 4
	if cV != 0 {
		bU = bU + cR
		bx = cV
		goto bl
	}
	goto bn
c:
	hy = 1
	c = hy
	d = hy
	goto a
h:
	hw = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hw {
		c = P
		d = H
		goto a
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = hx
	if hx != 0 {
		c = P
		d = H
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	c = P
	d = H
	goto a
e:
	hu = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hu {
		goto C
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hv
	if hv != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	if r == 0 {
		c = P
		d = q
		goto a
	}
	H = q
	I = r
	goto h
D:
	q = hs
	o = ht
	r = 0
	goto e
b:
	hq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hq {
		goto E
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hr
	if hr != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	if g == 0 {
		c = P
		d = f
		goto a
	}
	hs = f
	ht = g
	goto D
g:
	f = v
	g = 0
	e = w
	goto b
F:
	eH = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eH {
		goto G
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eI
	if eI != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
G:
	if eG == 0 {
		goto k
	}
	eJ = m.G1
	oo = *(*int64)(unsafe.Add(a, uint32(eJ)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = oo
	cb = 0
	kg = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[41])))
	N = Fn1628(m, kg, b+48, 2, cb, cb)
	a = m.M
	if N != 0 {
		goto bu
	}
	c = 1
	d = 17
	goto a
bp:
	c = 0
	d = cY
	goto a
B:
	c9 = m.G1
	da = 0
	db = Fn1610(m, c8, c9+655288, da)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[42]))) = db
	if db == da {
		goto bv
	}
	dc = m.G1
	dd = 0
	de = Fn1610(m, dd, dc+655308, dd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[43]))) = de
	if de != 0 {
		goto bw
	}
bv:
	ii = m.Env.PyErr_Occurred(m)
	a = m.M
	if ii != 0 {
		goto c
	}
bw:
	ij = m.Env.PyErr_Occurred(m)
	a = m.M
	if ij != 0 {
		goto c
	}
	ik = m.Env.PyErr_Occurred(m)
	a = m.M
	if ik != 0 {
		goto c
	}
	il = m.Env.PyErr_Occurred(m)
	a = m.M
	if il != 0 {
		goto c
	}
	bZ = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[39])))
	df = Fn1610(m, im, bZ+655872, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[44]))) = df
	if df != 0 {
		goto bx
	}
	in = m.Env.PyErr_Occurred(m)
	a = m.M
	if in != 0 {
		goto c
	}
bx:
	b0 = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[39])))
	dg = 0
	dh = Fn1610(m, io, b0+656276, dg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[45]))) = dh
	if dh == dg {
		goto l
	}
	di = m.G1
	b1 = 0
	dj = Fn1610(m, b1, di+656296, b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[46]))) = dj
	if dj == b1 {
		goto l
	}
	dk = m.G1
	b2 = 0
	dl = Fn1610(m, b2, dk+656316, b2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[47]))) = dl
	if dl == b2 {
		goto l
	}
	dm = m.G1
	dn = 0
	do = Fn1610(m, dn, dm+656336, dn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[48]))) = do
	if do != 0 {
		goto by
	}
l:
	ip = m.Env.PyErr_Occurred(m)
	a = m.M
	if ip != 0 {
		goto c
	}
by:
	iq = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[49])))
	if ir == 0 {
		goto bz
	}
	b3 = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[30])))
	it = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[50])))
	iu = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[51])))
	iv = m.Env.PyObject_SetAttr(m, is, it, iu)
	a = m.M
	if iv < 0 {
		goto c
	}
bz:
	b4 = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if b4 == 0 {
		goto c
	}
	iw = m.G1
	ix = m.Env.PyDict_GetItemString(m, b4, iw+25662)
	a = m.M
	if ix != 0 {
		goto bA
	}
	dp = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[30])))
	iz = m.Env.PyDict_SetItemString(m, b4, dp+25662, iy)
	a = m.M
	if iz < 0 {
		goto c
	}
bA:
	iA = Fn1611(m)
	a = m.M
	if iA < 0 {
		goto c
	}
	iB = Fn1612(m)
	a = m.M
	if iB < 0 {
		goto c
	}
	iC = Fn1613(m)
	a = m.M
	if iC < 0 {
		goto c
	}
	iD = Fn1614(m)
	a = m.M
	if iD < 0 {
		goto c
	}
	iE = Fn1615(m)
	a = m.M
	if iE < 0 {
		goto c
	}
	iF = Fn1616(m)
	a = m.M
	if iF < 0 {
		goto c
	}
	iG = Fn1617(m)
	a = m.M
	if iG < 0 {
		goto c
	}
	iH = Fn1618(m)
	a = m.M
	if iH < 0 {
		goto c
	}
	iI = Fn1619(m)
	a = m.M
	if iI < 0 {
		goto c
	}
	iJ = Fn1620(m)
	a = m.M
	if iJ < 0 {
		goto c
	}
	iK = Fn1621(m)
	a = m.M
	if iK < 0 {
		goto c
	}
	iL = Fn1622(m)
	a = m.M
	if iL < 0 {
		goto c
	}
	iM = Fn1623(m)
	a = m.M
	if iM < 0 {
		goto c
	}
	iN = Fn1624(m)
	a = m.M
	if iN < 0 {
		goto c
	}
	iO = Fn1625(m)
	a = m.M
	if iO < 0 {
		goto c
	}
	iP = Fn1626(m)
	a = m.M
	if iP < 0 {
		goto c
	}
	iQ = Fn1627(m)
	a = m.M
	if iQ < 0 {
		goto c
	}
	dq = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iR
	P = 1
	iS = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[53])))
	dr = 0
	Y = Fn1628(m, iS, b+48, P, dr, dr)
	a = m.M
	if Y != 0 {
		goto bB
	}
	c = P
	d = 3
	goto a
bt:
	ig = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[39])))
	c8 = ih
	goto B
bB:
	ds = 3
	iT = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[52])))
	an = Fn1629(m, Y, dt)
	a = m.M
	if an == 0 {
		v = ds
		w = Y
		goto g
	}
	iU = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[31])))
	iW = m.Env.PyDict_SetItem(m, iV, dt, an)
	a = m.M
	if iW < 0 {
		f = ds
		g = an
		e = Y
		goto b
	}
	du = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < du {
		goto H
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dv
	if dv != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
H:
	dw = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dw {
		goto I
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dx
	if dx != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
I:
	b5 = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[31])))
	iY = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[54])))
	iZ = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[55])))
	i0 = m.Env.PyDict_SetItem(m, iX, iY, iZ)
	a = m.M
	if !(0 <= i0) {
		c = P
		d = 5
		goto a
	}
	bz = m.G1
	om = *(*int64)(unsafe.Add(a, uint32(bz)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = om
	i1 = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i1
	on = *(*int64)(unsafe.Add(a, uint32(bz)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = on
	i2 = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[59])))
	dy = 0
	l = Fn1628(m, i2, b+48, 5, dy, dy)
	a = m.M
	if l == 0 {
		c = P
		d = 7
		goto a
	}
	aX = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[60])))
	dA = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[58])))
	dB = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[57])))
	dC = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[61])))
	J = 7
	dD = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[56])))
	ao = Fn1629(m, l, dD)
	a = m.M
	if ao == 0 {
		v = J
		w = l
		goto g
	}
	i3 = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[31])))
	i5 = m.Env.PyDict_SetItem(m, i4, dD, ao)
	a = m.M
	if i5 < 0 {
		f = J
		g = ao
		e = l
		goto b
	}
	dE = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dE {
		goto J
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dF
	if dF != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
J:
	ap = Fn1629(m, l, dC)
	a = m.M
	if ap == 0 {
		v = J
		w = l
		goto g
	}
	i6 = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[31])))
	i8 = m.Env.PyDict_SetItem(m, i7, dC, ap)
	a = m.M
	if i8 < 0 {
		f = J
		g = ap
		e = l
		goto b
	}
	dG = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dG {
		goto K
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dH
	if dH != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
K:
	aq = Fn1629(m, l, dB)
	a = m.M
	if aq == 0 {
		v = J
		w = l
		goto g
	}
	i9 = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[31])))
	jb = m.Env.PyDict_SetItem(m, ja, dB, aq)
	a = m.M
	if jb < 0 {
		f = J
		g = aq
		e = l
		goto b
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dI {
		goto L
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dJ
	if dJ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
L:
	ar = Fn1629(m, l, dA)
	a = m.M
	if ar == 0 {
		v = J
		w = l
		goto g
	}
	jc = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[31])))
	je = m.Env.PyDict_SetItem(m, jd, dA, ar)
	a = m.M
	if je < 0 {
		f = J
		g = ar
		e = l
		goto b
	}
	dK = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dK {
		goto M
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dL
	if dL != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
M:
	as = Fn1629(m, l, dz)
	a = m.M
	if as == 0 {
		v = J
		w = l
		goto g
	}
	jf = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[31])))
	jh = m.Env.PyDict_SetItem(m, jg, dz, as)
	a = m.M
	if jh < 0 {
		f = J
		g = as
		e = l
		goto b
	}
	dM = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dM {
		goto N
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dN
	if dN != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
N:
	dO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dO {
		goto O
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dP
	if dP != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
O:
	dQ = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ji
	b6 = 0
	jj = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[63])))
	Z = Fn1628(m, jj, b+48, 1, b6, b6)
	a = m.M
	if Z == 0 {
		c = 1
		d = 8
		goto a
	}
	dR = 8
	jk = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[62])))
	at = Fn1629(m, Z, dS)
	a = m.M
	if at == 0 {
		f = dR
		g = b6
		e = Z
		goto b
	}
	jl = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[31])))
	jn = m.Env.PyDict_SetItem(m, jm, dS, at)
	a = m.M
	if !(0 <= jn) {
		f = dR
		g = at
		e = Z
		goto b
	}
	dT = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dT {
		goto P
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dU
	if dU != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
P:
	dV = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dV {
		goto Q
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dW
	if dW != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
Q:
	aY = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jo
	jp = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jp
	jq = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jq
	jr = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jr
	b7 = 0
	js = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[68])))
	s = Fn1628(m, js, b+48, 4, b7, b7)
	a = m.M
	if s == 0 {
		c = 1
		d = 9
		goto a
	}
	bA = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[67])))
	dY = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[66])))
	dZ = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[65])))
	T = 9
	d0 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[64])))
	au = Fn1629(m, s, d0)
	a = m.M
	if au == 0 {
		f = T
		g = b7
		e = s
		goto b
	}
	jt = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[31])))
	jv = m.Env.PyDict_SetItem(m, ju, d0, au)
	a = m.M
	if !(0 <= jv) {
		f = T
		g = au
		e = s
		goto b
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < d1 {
		goto R
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = d2
	if d2 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
R:
	av = Fn1629(m, s, dZ)
	a = m.M
	if av == 0 {
		v = T
		w = s
		goto g
	}
	jw = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[31])))
	jy = m.Env.PyDict_SetItem(m, jx, dZ, av)
	a = m.M
	if jy < 0 {
		f = T
		g = av
		e = s
		goto b
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < d3 {
		goto S
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = d4
	if d4 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
S:
	aw = Fn1629(m, s, dY)
	a = m.M
	if aw == 0 {
		v = T
		w = s
		goto g
	}
	jz = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[31])))
	jB = m.Env.PyDict_SetItem(m, jA, dY, aw)
	a = m.M
	if jB < 0 {
		f = T
		g = aw
		e = s
		goto b
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < d5 {
		goto T
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = d6
	if d6 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
T:
	ax = Fn1629(m, s, dX)
	a = m.M
	if ax == 0 {
		v = T
		w = s
		goto g
	}
	jC = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[31])))
	jE = m.Env.PyDict_SetItem(m, jD, dX, ax)
	a = m.M
	if jE < 0 {
		f = T
		g = ax
		e = s
		goto b
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < d7 {
		goto U
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = d8
	if d8 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
U:
	d9 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < d9 {
		goto V
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ea
	if ea != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
V:
	b8 = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jF
	jG = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[70])))
	jH = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[71])))
	aa = Fn1628(m, jG, b+48, 1, jH, 2)
	a = m.M
	if aa == 0 {
		c = 1
		d = 11
		goto a
	}
	eb = 11
	jI = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[69])))
	ay = Fn1629(m, aa, ec)
	a = m.M
	if ay == 0 {
		v = eb
		w = aa
		goto g
	}
	jJ = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[31])))
	jL = m.Env.PyDict_SetItem(m, jK, ec, ay)
	a = m.M
	if jL < 0 {
		f = eb
		g = ay
		e = aa
		goto b
	}
	ed = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ed {
		goto W
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ee
	if ee != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
W:
	ef = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ef {
		goto X
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eg
	if eg != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
X:
	b9 = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jM
	jN = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[73])))
	eh = 1
	jO = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[74])))
	ab = Fn1628(m, jN, b+48, eh, jO, eh)
	a = m.M
	if ab == 0 {
		c = 1
		d = 12
		goto a
	}
	ei = 12
	jP = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[72])))
	az = Fn1629(m, ab, ej)
	a = m.M
	if az == 0 {
		v = ei
		w = ab
		goto g
	}
	jQ = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[31])))
	jS = m.Env.PyDict_SetItem(m, jR, ej, az)
	a = m.M
	if jS < 0 {
		f = ei
		g = az
		e = ab
		goto b
	}
	ek = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ek {
		goto Y
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = el
	if el != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
Y:
	em = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < em {
		goto Z
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = en
	if en != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
Z:
	ca = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jT
	jU = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[76])))
	eo = 1
	jV = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[77])))
	ac = Fn1628(m, jU, b+48, eo, jV, eo)
	a = m.M
	if ac == 0 {
		c = 1
		d = 13
		goto a
	}
	ep = 13
	jW = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[75])))
	aA = Fn1629(m, ac, eq)
	a = m.M
	if aA == 0 {
		v = ep
		w = ac
		goto g
	}
	jX = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[31])))
	jZ = m.Env.PyDict_SetItem(m, jY, eq, aA)
	a = m.M
	if jZ < 0 {
		f = ep
		g = aA
		e = ac
		goto b
	}
	er = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < er {
		goto aa
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = es
	if es != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aa:
	et = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < et {
		goto ab
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eu
	if eu != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ab:
	bB = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j0
	j1 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j1
	j2 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[80])))
	j3 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[81])))
	K = Fn1628(m, j2, b+48, 2, j3, 1)
	a = m.M
	if K == 0 {
		c = 1
		d = 14
		goto a
	}
	ev = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[79])))
	bC = 14
	ex = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[78])))
	aB = Fn1629(m, K, ex)
	a = m.M
	if aB == 0 {
		v = bC
		w = K
		goto g
	}
	j4 = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[31])))
	j6 = m.Env.PyDict_SetItem(m, j5, ex, aB)
	a = m.M
	if j6 < 0 {
		f = bC
		g = aB
		e = K
		goto b
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ey {
		goto ac
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ez
	if ez != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ac:
	aC = Fn1629(m, K, ew)
	a = m.M
	if aC == 0 {
		v = bC
		w = K
		goto g
	}
	j7 = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[31])))
	j9 = m.Env.PyDict_SetItem(m, j8, ew, aC)
	a = m.M
	if j9 < 0 {
		f = bC
		g = aC
		e = K
		goto b
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eA {
		goto ad
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eB
	if eB != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ad:
	eC = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eC {
		goto ae
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eD
	if eD != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ae:
	ka = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[64])))
	L = Fn1630(m, kb)
	a = m.M
	if L == 0 {
		c = 1
		d = 16
		goto a
	}
	kc = m.G31
	if L == kc {
		goto af
	}
	kd = m.G30
	if L == kd {
		goto af
	}
	ke = m.G5
	if L != ke {
		goto bC
	}
af:
	kf = m.G31
	eG = base.B2i32(L == kf)
	goto F
bC:
	eE = 0
	eF = m.Env.PyObject_IsTrue(m, L)
	a = m.M
	if eE <= eF {
		eG = eF
		goto F
	}
	f = 16
	g = eE
	e = L
	goto b
k:
	eT = 19
	kn = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[66])))
	aZ = Fn1630(m, ko)
	a = m.M
	if aZ == 0 {
		t = eT
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	kp = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kq
	aF = Fn1631(m, aZ, b+52, -2147483647)
	a = m.M
	eU = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eU {
		goto ag
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eV
	if eV != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
ag:
	if aF == 0 {
		t = eT
		goto f
	}
	eW = 0
	eX = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[31])))
	ks = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[82])))
	kt = m.Env.PyDict_SetItem(m, kr, ks, aF)
	a = m.M
	if eW <= kt {
		goto bD
	}
	f = 19
	g = eW
	e = aF
	goto b
bu:
	eK = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[83])))
	bD = 17
	eM = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[40])))
	aD = Fn1629(m, N, eM)
	a = m.M
	if aD == 0 {
		f = bD
		g = cb
		e = N
		goto b
	}
	kh = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[31])))
	kj = m.Env.PyDict_SetItem(m, ki, eM, aD)
	a = m.M
	if !(0 <= kj) {
		f = bD
		g = aD
		e = N
		goto b
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eN {
		goto ah
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eO
	if eO != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ah:
	aE = Fn1629(m, N, eL)
	a = m.M
	if aE == 0 {
		v = bD
		w = N
		goto g
	}
	kk = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[31])))
	km = m.Env.PyDict_SetItem(m, kl, eL, aE)
	a = m.M
	if km < 0 {
		f = bD
		g = aE
		e = N
		goto b
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eP {
		goto ai
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = eQ
	if eQ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
ai:
	eR = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eR {
		goto k
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eS
	if eS != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto k
aj:
	c = 1
	d = 27
	goto a
f:
	c = 1
	d = t
	goto a
bD:
	eY = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eY {
		goto ak
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eZ
	if eZ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
ak:
	e0 = 20
	ku = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[66])))
	a0 = Fn1630(m, kv)
	a = m.M
	if a0 == 0 {
		t = e0
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	kw = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kx
	aG = Fn1631(m, a0, b+52, -2147483647)
	a = m.M
	e1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < e1 {
		goto al
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = e2
	if e2 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
al:
	if aG == 0 {
		t = e0
		goto f
	}
	e3 = 0
	e4 = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[31])))
	kz = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[84])))
	kA = m.Env.PyDict_SetItem(m, ky, kz, aG)
	a = m.M
	if !(e3 <= kA) {
		f = 20
		g = e3
		e = aG
		goto b
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < e5 {
		goto am
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = e6
	if e6 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
am:
	e7 = 21
	kB = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[66])))
	a1 = Fn1630(m, kC)
	a = m.M
	if a1 == 0 {
		t = e7
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	kD = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kE
	aH = Fn1631(m, a1, b+52, -2147483647)
	a = m.M
	e8 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < e8 {
		goto an
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = e9
	if e9 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
an:
	if aH == 0 {
		t = e7
		goto f
	}
	fa = 0
	fb = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[31])))
	kG = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[85])))
	kH = m.Env.PyDict_SetItem(m, kF, kG, aH)
	a = m.M
	if !(fa <= kH) {
		f = 21
		g = fa
		e = aH
		goto b
	}
	fc = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fc {
		goto ao
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fd
	if fd != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ao:
	fe = 22
	kI = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[66])))
	a2 = Fn1630(m, kJ)
	a = m.M
	if a2 == 0 {
		t = fe
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	kK = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kL
	aI = Fn1631(m, a2, b+52, -2147483647)
	a = m.M
	ff = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ff {
		goto ap
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fg
	if fg != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
ap:
	if aI == 0 {
		t = fe
		goto f
	}
	fh = 0
	fi = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[31])))
	kN = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[86])))
	kO = m.Env.PyDict_SetItem(m, kM, kN, aI)
	a = m.M
	if !(fh <= kO) {
		f = 22
		g = fh
		e = aI
		goto b
	}
	fj = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fj {
		goto aq
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fk
	if fk != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aq:
	fl = 23
	kP = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[66])))
	a3 = Fn1630(m, kQ)
	a = m.M
	if a3 == 0 {
		t = fl
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	kR = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kS
	aJ = Fn1631(m, a3, b+52, -2147483647)
	a = m.M
	fm = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fm {
		goto ar
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fn
	if fn != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
ar:
	if aJ == 0 {
		t = fl
		goto f
	}
	fo = 0
	fp = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[31])))
	kU = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[87])))
	kV = m.Env.PyDict_SetItem(m, kT, kU, aJ)
	a = m.M
	if !(fo <= kV) {
		f = 23
		g = fo
		e = aJ
		goto b
	}
	fq = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fq {
		goto as
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fr
	if fr != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
as:
	fs = 24
	kW = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[66])))
	a4 = Fn1630(m, kX)
	a = m.M
	if a4 == 0 {
		t = fs
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	kY = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kZ
	aK = Fn1631(m, a4, b+52, -2147483647)
	a = m.M
	ft = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ft {
		goto at
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fu
	if fu != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
at:
	if aK == 0 {
		t = fs
		goto f
	}
	fv = 0
	fw = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[31])))
	k1 = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[88])))
	k2 = m.Env.PyDict_SetItem(m, k0, k1, aK)
	a = m.M
	if !(fv <= k2) {
		f = 24
		g = fv
		e = aK
		goto b
	}
	fx = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fx {
		goto au
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fy
	if fy != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
au:
	k3 = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[67])))
	O = Fn1630(m, k4)
	a = m.M
	if O == 0 {
		goto aj
	}
	a5 = 27
	z = m.Env.PyDict_New(m)
	a = m.M
	if z == 0 {
		hk = a5
		hl = O
		goto av
	}
	fz = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[89])))
	k6 = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[90])))
	k7 = m.Env.PyDict_SetItem(m, z, k5, k6)
	a = m.M
	if k7 < 0 {
		i = a5
		j = z
		h = O
		goto d
	}
	fA = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[91])))
	k9 = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[92])))
	la = m.Env.PyDict_SetItem(m, z, k8, k9)
	a = m.M
	if la < 0 {
		i = a5
		j = z
		h = O
		goto d
	}
	fB = m.G1
	lb = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[93])))
	lc = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[94])))
	ld = m.Env.PyDict_SetItem(m, z, lb, lc)
	a = m.M
	if ld < 0 {
		i = a5
		j = z
		h = O
		goto d
	}
	a6 = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[95])))
	fC = 0
	lf = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[96])))
	lg = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[31])))
	lh = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[97])))
	ad = Fn1632(m, a6+655056, le, fC, lf, lg, lh)
	a = m.M
	if ad == fC {
		i = a5
		j = z
		h = O
		goto d
	}
	li = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+76)) = z
	a7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a7 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = a7 + 1
	if a7 == 1073741823 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = a7
	if a7 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad
	aL = Fn1631(m, O, b+52, -2147483647)
	a = m.M
	fD = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fD {
		goto aw
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fE
	if fE != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aw:
	fF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fF {
		goto ax
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fG
	if fG != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ax:
	if aL == 0 {
		goto aj
	}
	fH = 0
	fI = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[31])))
	lk = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[95])))
	ll = m.Env.PyDict_SetItem(m, lj, lk, aL)
	a = m.M
	if fH <= ll {
		goto bE
	}
	f = 27
	g = fH
	e = aL
	goto b
j:
	ho = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ho {
		t = ak
		goto f
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = hp
	if hp != 0 {
		t = ak
		goto f
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	t = ak
	goto f
d:
	hm = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < hm {
		goto ay
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = hn
	if hn != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ay:
	if j == 0 {
		t = i
		goto f
	}
	ak = i
	al = j
	goto j
av:
	i = hk
	j = 0
	h = hl
	goto d
bE:
	fJ = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fJ {
		goto az
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fK
	if fK != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
az:
	lm = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[67])))
	D = Fn1630(m, ln)
	a = m.M
	if D == 0 {
		goto aA
	}
	u = m.Env.PyDict_New(m)
	a = m.M
	if u != 0 {
		goto bF
	}
	H = 33
	I = D
	goto h
aA:
	c = 1
	d = 33
	goto a
bF:
	a8 = 33
	fL = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[89])))
	lp = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[90])))
	lq = m.Env.PyDict_SetItem(m, u, lo, lp)
	a = m.M
	if lq < 0 {
		q = a8
		o = u
		r = D
		goto e
	}
	fM = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[91])))
	ls = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[92])))
	lt = m.Env.PyDict_SetItem(m, u, lr, ls)
	a = m.M
	if lt < 0 {
		q = a8
		o = u
		r = D
		goto e
	}
	fN = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[98])))
	lv = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[99])))
	lw = m.Env.PyDict_SetItem(m, u, lu, lv)
	a = m.M
	if lw < 0 {
		q = a8
		o = u
		r = D
		goto e
	}
	fO = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[93])))
	ly = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[100])))
	lz = m.Env.PyDict_SetItem(m, u, lx, ly)
	a = m.M
	if lz < 0 {
		q = a8
		o = u
		r = D
		goto e
	}
	a9 = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[95])))
	fP = 0
	lB = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[96])))
	lC = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[31])))
	lD = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[101])))
	ae = Fn1632(m, a9+655072, lA, fP, lB, lC, lD)
	a = m.M
	if ae == fP {
		q = a8
		o = u
		r = D
		goto e
	}
	lE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+76)) = u
	ba = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ba {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ba + 1
	if ba == 1073741823 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ba
	if ba != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae
	aM = Fn1631(m, D, b+52, -2147483647)
	a = m.M
	fQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fQ {
		goto aB
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fR
	if fR != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aB:
	fS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fS {
		goto aC
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fT
	if fT != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aC:
	if aM == 0 {
		goto aA
	}
	fU = 0
	fV = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[31])))
	lG = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[95])))
	lH = m.Env.PyDict_SetItem(m, lF, lG, aM)
	a = m.M
	if !(fU <= lH) {
		f = 33
		g = fU
		e = aM
		goto b
	}
	fW = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fW {
		goto aD
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fX
	if fX != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aD:
	lI = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[67])))
	C = Fn1630(m, lJ)
	a = m.M
	if C == 0 {
		goto aE
	}
	p = m.Env.PyDict_New(m)
	a = m.M
	if p != 0 {
		goto bG
	}
	ak = 42
	al = C
	goto j
aE:
	c = 1
	d = 42
	goto a
bG:
	aN = 42
	fY = m.G1
	lK = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[89])))
	lL = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[90])))
	lM = m.Env.PyDict_SetItem(m, p, lK, lL)
	a = m.M
	if lM < 0 {
		i = aN
		j = C
		h = p
		goto d
	}
	fZ = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[91])))
	lO = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[92])))
	lP = m.Env.PyDict_SetItem(m, p, lN, lO)
	a = m.M
	if lP < 0 {
		i = aN
		j = C
		h = p
		goto d
	}
	f0 = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[98])))
	lR = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[99])))
	lS = m.Env.PyDict_SetItem(m, p, lQ, lR)
	a = m.M
	if lS < 0 {
		i = aN
		j = C
		h = p
		goto d
	}
	f1 = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[102])))
	lU = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[103])))
	lV = m.Env.PyDict_SetItem(m, p, lT, lU)
	a = m.M
	if lV < 0 {
		i = aN
		j = C
		h = p
		goto d
	}
	f2 = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[93])))
	lX = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[104])))
	lY = m.Env.PyDict_SetItem(m, p, lW, lX)
	a = m.M
	if lY < 0 {
		i = aN
		j = C
		h = p
		goto d
	}
	bb = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[95])))
	f3 = 0
	l1 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[96])))
	l2 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[31])))
	l3 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[105])))
	af = Fn1632(m, bb+655088, lZ, f3, l1, l2, l3)
	a = m.M
	if af == f3 {
		i = aN
		j = C
		h = p
		goto d
	}
	l4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+76)) = p
	bc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bc {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bc + 1
	if bc == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bc
	if bc != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = af
	aO = Fn1631(m, C, b+52, -2147483647)
	a = m.M
	f4 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < f4 {
		goto aF
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = f5
	if f5 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aF:
	f6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < f6 {
		goto aG
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = f7
	if f7 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aG:
	if aO == 0 {
		goto aE
	}
	f8 = 0
	f9 = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[31])))
	l6 = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[95])))
	l7 = m.Env.PyDict_SetItem(m, l5, l6, aO)
	a = m.M
	if !(f8 <= l7) {
		f = 42
		g = f8
		e = aO
		goto b
	}
	ga = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ga {
		goto aH
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gb
	if gb != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aH:
	l8 = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[67])))
	A = Fn1630(m, l9)
	a = m.M
	if A == 0 {
		goto aI
	}
	U = 52
	n = m.Env.PyDict_New(m)
	a = m.M
	if n == 0 {
		hs = U
		ht = A
		goto D
	}
	gc = m.G1
	ma = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[89])))
	mb = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[90])))
	mc = m.Env.PyDict_SetItem(m, n, ma, mb)
	a = m.M
	if mc < 0 {
		q = U
		o = A
		r = n
		goto e
	}
	gd = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[91])))
	me = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[92])))
	mf = m.Env.PyDict_SetItem(m, n, md, me)
	a = m.M
	if mf < 0 {
		q = U
		o = A
		r = n
		goto e
	}
	ge = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[98])))
	mh = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[99])))
	mi = m.Env.PyDict_SetItem(m, n, mg, mh)
	a = m.M
	if mi < 0 {
		q = U
		o = A
		r = n
		goto e
	}
	gf = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[102])))
	mk = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[103])))
	ml = m.Env.PyDict_SetItem(m, n, mj, mk)
	a = m.M
	if ml < 0 {
		q = U
		o = A
		r = n
		goto e
	}
	gg = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[106])))
	mn = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[107])))
	mo = m.Env.PyDict_SetItem(m, n, mm, mn)
	a = m.M
	if mo < 0 {
		q = U
		o = A
		r = n
		goto e
	}
	gh = m.G1
	mp = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[93])))
	mq = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[108])))
	mr = m.Env.PyDict_SetItem(m, n, mp, mq)
	a = m.M
	if mr < 0 {
		q = U
		o = A
		r = n
		goto e
	}
	bd = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[95])))
	gi = 0
	mt = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[96])))
	mu = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[31])))
	mv = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[109])))
	ag = Fn1632(m, bd+655104, ms, gi, mt, mu, mv)
	a = m.M
	if ag == gi {
		q = U
		o = A
		r = n
		goto e
	}
	mw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+76)) = n
	be = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < be {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = be + 1
	if be == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = be
	if be != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ag
	aP = Fn1631(m, A, b+52, -2147483647)
	a = m.M
	gj = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gj {
		goto aJ
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gk
	if gk != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aJ:
	gl = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gl {
		goto aK
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gm
	if gm != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aK:
	if aP == 0 {
		goto aI
	}
	gn = 0
	gp = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[31])))
	my = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[95])))
	mz = m.Env.PyDict_SetItem(m, mx, my, aP)
	a = m.M
	if gn <= mz {
		goto bH
	}
	f = 52
	g = gn
	e = aP
	goto b
aI:
	c = 1
	d = 52
	goto a
bH:
	gq = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gq {
		goto aL
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = gr
	if gr != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aL:
	mA = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[67])))
	x = Fn1630(m, mB)
	a = m.M
	if x == 0 {
		goto aM
	}
	Q = 63
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		hk = Q
		hl = x
		goto av
	}
	gs = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[89])))
	mD = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[90])))
	mE = m.Env.PyDict_SetItem(m, k, mC, mD)
	a = m.M
	if mE < 0 {
		i = Q
		j = k
		h = x
		goto d
	}
	gt = m.G1
	mF = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[91])))
	mG = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[92])))
	mH = m.Env.PyDict_SetItem(m, k, mF, mG)
	a = m.M
	if mH < 0 {
		i = Q
		j = k
		h = x
		goto d
	}
	gu = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[98])))
	mJ = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[99])))
	mK = m.Env.PyDict_SetItem(m, k, mI, mJ)
	a = m.M
	if mK < 0 {
		i = Q
		j = k
		h = x
		goto d
	}
	gv = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[102])))
	mM = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[103])))
	mN = m.Env.PyDict_SetItem(m, k, mL, mM)
	a = m.M
	if mN < 0 {
		i = Q
		j = k
		h = x
		goto d
	}
	gw = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[106])))
	mP = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[107])))
	mQ = m.Env.PyDict_SetItem(m, k, mO, mP)
	a = m.M
	if mQ < 0 {
		i = Q
		j = k
		h = x
		goto d
	}
	gx = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[110])))
	mS = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[111])))
	mT = m.Env.PyDict_SetItem(m, k, mR, mS)
	a = m.M
	if mT < 0 {
		i = Q
		j = k
		h = x
		goto d
	}
	gy = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[93])))
	mV = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[112])))
	mW = m.Env.PyDict_SetItem(m, k, mU, mV)
	a = m.M
	if mW < 0 {
		i = Q
		j = k
		h = x
		goto d
	}
	bf = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[95])))
	gz = 0
	mY = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[96])))
	mZ = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[31])))
	m0 = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[113])))
	ah = Fn1632(m, bf+655120, mX, gz, mY, mZ, m0)
	a = m.M
	if ah == gz {
		i = Q
		j = k
		h = x
		goto d
	}
	m1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+76)) = k
	bg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bg {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bg + 1
	if bg == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bg
	if bg != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah
	aQ = Fn1631(m, x, b+52, -2147483647)
	a = m.M
	gA = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gA {
		goto aN
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gB
	if gB != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aN:
	gC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gC {
		goto aO
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gD
	if gD != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aO:
	if aQ == 0 {
		goto aM
	}
	gE = 0
	gF = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[31])))
	m3 = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[95])))
	m4 = m.Env.PyDict_SetItem(m, m2, m3, aQ)
	a = m.M
	if gE <= m4 {
		goto bI
	}
	f = 63
	g = gE
	e = aQ
	goto b
aM:
	c = 1
	d = 63
	goto a
bI:
	gG = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gG {
		goto aP
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gH
	if gH != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aP:
	m5 = m.G1
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[67])))
	R = Fn1630(m, m6)
	a = m.M
	if R == 0 {
		goto aQ
	}
	E = m.Env.PyDict_New(m)
	a = m.M
	if E != 0 {
		goto bJ
	}
	H = 76
	I = R
	goto h
aQ:
	c = 1
	d = 76
	goto a
bJ:
	cc = 76
	gI = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[114])))
	m8 = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[90])))
	m9 = m.Env.PyDict_SetItem(m, E, m7, m8)
	a = m.M
	if m9 < 0 {
		q = cc
		o = E
		r = R
		goto e
	}
	gJ = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[93])))
	nb = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[115])))
	nc = m.Env.PyDict_SetItem(m, E, na, nb)
	a = m.M
	if nc < 0 {
		q = cc
		o = E
		r = R
		goto e
	}
	bh = m.G1
	nd = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[95])))
	gK = 0
	ne = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[96])))
	nf = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[31])))
	ng = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[116])))
	ai = Fn1632(m, bh+655136, nd, gK, ne, nf, ng)
	a = m.M
	if ai == gK {
		q = cc
		o = E
		r = R
		goto e
	}
	nh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+76)) = E
	bi = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bi {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bi + 1
	if bi == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bi
	if bi != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ai
	aR = Fn1631(m, R, b+52, -2147483647)
	a = m.M
	gL = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gL {
		goto aR
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gM
	if gM != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aR:
	gN = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gN {
		goto aS
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gO
	if gO != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aS:
	if aR == 0 {
		goto aQ
	}
	gP = 0
	gQ = m.G1
	ni = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[31])))
	nj = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[95])))
	nk = m.Env.PyDict_SetItem(m, ni, nj, aR)
	a = m.M
	if !(gP <= nk) {
		f = 76
		g = gP
		e = aR
		goto b
	}
	gR = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < gR {
		goto aT
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = gS
	if gS != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aT:
	F = m.Env.PyDict_New(m)
	a = m.M
	if F == 0 {
		c = 1
		d = 80
		goto a
	}
	gT = 0
	cd = 80
	gU = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[114])))
	nm = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[117])))
	nn = m.Env.PyDict_SetItem(m, F, nl, nm)
	a = m.M
	if nn < gT {
		f = cd
		g = gT
		e = F
		goto b
	}
	gV = 0
	gW = m.G1
	no = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[93])))
	np = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[118])))
	nq = m.Env.PyDict_SetItem(m, F, no, np)
	a = m.M
	if nq < gV {
		f = cd
		g = gV
		e = F
		goto b
	}
	ce = 0
	bj = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[95])))
	ns = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[96])))
	nt = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[31])))
	nu = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[119])))
	V = Fn1632(m, bj+655152, nr, ce, ns, nt, nu)
	a = m.M
	if V == ce {
		f = cd
		g = ce
		e = F
		goto b
	}
	nv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+76)) = F
	bk = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bk {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bk + 1
	if bk == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bk
	if bk != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
s:
	gX = m.G1
	nw = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[31])))
	nx = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[95])))
	ny = m.Env.PyDict_SetItem(m, nw, nx, V)
	a = m.M
	if !(0 <= ny) {
		H = 80
		I = V
		goto h
	}
	gY = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gY {
		goto aU
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gZ
	if gZ != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aU:
	nz = m.G1
	nA = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[62])))
	S = Fn1630(m, nA)
	a = m.M
	if S == 0 {
		goto aV
	}
	G = m.Env.PyDict_New(m)
	a = m.M
	if G != 0 {
		goto bK
	}
	ak = 96
	al = S
	goto j
aV:
	c = 1
	d = 96
	goto a
bK:
	cf = 96
	g0 = m.G1
	nB = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[120])))
	nC = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[121])))
	nD = m.Env.PyDict_SetItem(m, G, nB, nC)
	a = m.M
	if nD < 0 {
		i = cf
		j = S
		h = G
		goto d
	}
	g1 = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[93])))
	nF = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[122])))
	nG = m.Env.PyDict_SetItem(m, G, nE, nF)
	a = m.M
	if nG < 0 {
		i = cf
		j = S
		h = G
		goto d
	}
	bl = m.G1
	nH = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[123])))
	g2 = 0
	nI = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[96])))
	nJ = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[31])))
	nK = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[124])))
	aj = Fn1632(m, bl+655168, nH, g2, nI, nJ, nK)
	a = m.M
	if aj == g2 {
		i = cf
		j = S
		h = G
		goto d
	}
	nL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+76)) = G
	bm = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bm {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bm + 1
	if bm == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bm
	if bm != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aj
	aS = Fn1631(m, S, b+52, -2147483647)
	a = m.M
	g3 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < g3 {
		goto aW
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = g4
	if g4 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aW:
	g5 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < g5 {
		goto aX
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = g6
	if g6 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aX:
	if aS == 0 {
		goto aV
	}
	g7 = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[31])))
	nN = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[123])))
	nO = m.Env.PyDict_SetItem(m, nM, nN, aS)
	a = m.M
	if !(0 <= nO) {
		H = 96
		I = aS
		goto h
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < g8 {
		goto aY
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = g9
	if g9 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aY:
	B = m.Env.PyDict_New(m)
	a = m.M
	if B == 0 {
		c = 1
		d = 141
		goto a
	}
	bE = 141
	ha = m.G1
	nP = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[125])))
	nQ = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[126])))
	nR = m.Env.PyDict_SetItem(m, B, nP, nQ)
	a = m.M
	if nR < 0 {
		H = bE
		I = B
		goto h
	}
	hb = m.G1
	nS = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[127])))
	nT = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[128])))
	nU = m.Env.PyDict_SetItem(m, B, nS, nT)
	a = m.M
	if nU < 0 {
		H = bE
		I = B
		goto h
	}
	hc = m.G1
	nV = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[93])))
	nW = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[129])))
	nX = m.Env.PyDict_SetItem(m, B, nV, nW)
	a = m.M
	if nX < 0 {
		H = bE
		I = B
		goto h
	}
	bn = m.G1
	nY = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[130])))
	hd = 0
	nZ = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[96])))
	n0 = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[31])))
	n1 = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[131])))
	W = Fn1632(m, bn+655184, nY, hd, nZ, n0, n1)
	a = m.M
	if W == hd {
		H = bE
		I = B
		goto h
	}
	n2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+76)) = B
	bo = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bo {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bo + 1
	if bo == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bo
	if bo != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
u:
	he = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[31])))
	n4 = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[130])))
	n5 = m.Env.PyDict_SetItem(m, n3, n4, W)
	a = m.M
	if !(0 <= n5) {
		ak = 141
		al = W
		goto j
	}
	hf = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hf {
		goto aZ
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = hg
	if hg != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aZ:
	aT = m.Env.PyDict_New(m)
	a = m.M
	if aT == 0 {
		goto c
	}
	hh = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[31])))
	n7 = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[132])))
	n8 = m.Env.PyDict_SetItem(m, n6, n7, aT)
	a = m.M
	if !(0 <= n8) {
		ak = 1
		al = aT
		goto j
	}
	hi = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < hi {
		goto i
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = hj
	if hj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	goto i
a4:
	og = m.Env.PyErr_Occurred(m)
	a = m.M
	if og != 0 {
		goto i
	}
	oh = m.G1
	oi = m.G3
	oj = *(*int32)(unsafe.Add(a, uint32(oi)))
	m.Env.PyErr_SetString(m, oj, oh+25657)
	a = m.M
	goto i
a6:
	hH = 0
	goto a7
}
func Fn4693(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var be, b, d, bf, g, l, n, H, o, I, p, J, q, K, r, L int32
	var s, N, t, O, u, P, v, Q, bg, bh, bi, bj, R, bk, bl, bm int32
	var bn, S, bo, bp, bq, br, T, bs, bt, bu, bv, U, bw, bx, by, bz int32
	var V, bA, bB, bC, bD, W, bE, bF, bG, bH, X, bI, bJ, bK, bL, Y int32
	var bM, bN, bO, bP, Z, bQ, bR, bS, h, bT, bU, bV, c, w, aa, ab int32
	var x, ac, ad, ae, y, af, ag, ah, ai, z, aj, ak, al, am, an, A int32
	var ao, ap, aq, ar, as, at, B, au, av, aw, ax, ay, az, aA, C, aB int32
	var aC, aD, aE, aF, aG, aH, aI, D, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var aR, E, aS, bW, aT, bX, bY, bZ, aU, b0, b1, b2, aV, b3, b4, b5 int32
	var aW, b6, b7, b8, aX, b9, ca, cb, aY, cc, cd, ce, aZ, cf, cg, ch int32
	var a0, ci, cj, ck, a1, cl, cm, cn, a2, co, F, i, a3, a4, cp, a5 int32
	var e, cq, a6, a7, a8, cr, cs, ct, j, G, k, a9, ba, bb, bc, bd int32
	var f, cu, cv, cw, cx, cy int64
	_, _, _ = bV, cq, ct
	be = m.G0
	b = be - 160
	m.G0 = b
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	d = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bf
	cu = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cy
	if l3 == 0 {
		goto e
	}
	g = 0
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < g {
		j = g
		goto a
	}
	if l == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	case 4:
		goto j
	case 5:
		goto k
	case 6:
		goto l
	case 7:
		goto m
	case 8:
		goto n
	case 9:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 102489
	cq = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto y
	}
	a6 = e + 6181
z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a6
	if l2 < 1 {
		goto A
	}
	a7 = 9
B:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a7
	if l2 < 1 {
		goto C
	}
	a8 = e + 30144
D:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a8
	cr = m.G10
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, e+122397, b)
	a = m.M
	j = 0
a:
	G = j
E:
	k = *(*int32)(unsafe.Add(a, uint32(b+112+G)))
	if k == 0 {
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a9 {
		goto b
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ba
	if ba != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
b:
	bb = G + 4
	if bb != 40 {
		G = bb
		goto E
	}
	bc = m.G1
	Fn4407(m, bc+102036, 243, bc+2539)
	a = m.M
	bd = 0
F:
	m.G0 = b + 160
	return bd
c:
	cn = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < a2 {
		goto G
	}
	co = m.G5
	*(*int32)(unsafe.Add(a, uint32(co))) = a2 + 1
G:
	F = 0
H:
	i = *(*int32)(unsafe.Add(a, uint32(b+112+F)))
	if i == 0 {
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a3 {
		goto d
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a4
	if a4 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
d:
	cp = m.G5
	a5 = F + 4
	if a5 != 40 {
		F = a5
		goto H
	}
	bd = cp
	goto F
e:
	c = 1
	switch l2 + -1 {
	case 0:
		aK = c
		aL = c
		aM = c
		aN = c
		aO = c
		aP = c
		aQ = c
		aR = c
		goto o
	case 1:
		aC = c
		aD = c
		aE = c
		aF = c
		aG = c
		aH = c
		aI = c
		goto p
	case 2:
		av = c
		aw = c
		ax = c
		ay = c
		az = c
		aA = c
		goto q
	case 3:
		ap = c
		aq = c
		ar = c
		as = c
		at = c
		goto r
	case 4:
		ak = c
		al = c
		am = c
		an = c
		goto s
	case 5:
		ag = c
		ah = c
		ai = c
		goto t
	case 6:
		ad = c
		ae = c
		goto u
	case 7:
		ab = c
		goto v
	case 8:
		goto I
	default:
		goto x
	}
f:
	bg = m.G1
	bh = Fn4667(m, l3, l1+l2<<2, b+64, b+112, l2, l, bg+102489)
	a = m.M
	if bh < 0 {
		j = g
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bi != 0 {
		goto J
	}
	bj = m.G61
	R = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < R {
		goto K
	}
	bk = m.G61
	*(*int32)(unsafe.Add(a, uint32(bk))) = R + 1
K:
	bl = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bl
J:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bm != 0 {
		goto L
	}
	bn = m.G61
	S = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < S {
		goto M
	}
	bo = m.G61
	*(*int32)(unsafe.Add(a, uint32(bo))) = S + 1
M:
	bp = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bp
L:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bq != 0 {
		goto N
	}
	br = m.G61
	T = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < T {
		goto O
	}
	bs = m.G61
	*(*int32)(unsafe.Add(a, uint32(bs))) = T + 1
O:
	bt = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bt
N:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bu != 0 {
		goto P
	}
	bv = m.G61
	U = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < U {
		goto Q
	}
	bw = m.G61
	*(*int32)(unsafe.Add(a, uint32(bw))) = U + 1
Q:
	bx = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bx
P:
	by = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if by != 0 {
		goto R
	}
	bz = m.G61
	V = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < V {
		goto S
	}
	bA = m.G61
	*(*int32)(unsafe.Add(a, uint32(bA))) = V + 1
S:
	bB = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bB
R:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bC != 0 {
		goto T
	}
	bD = m.G61
	W = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < W {
		goto U
	}
	bE = m.G61
	*(*int32)(unsafe.Add(a, uint32(bE))) = W + 1
U:
	bF = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bF
T:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bG != 0 {
		goto V
	}
	bH = m.G61
	X = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < X {
		goto W
	}
	bI = m.G61
	*(*int32)(unsafe.Add(a, uint32(bI))) = X + 1
W:
	bJ = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bJ
V:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bK != 0 {
		goto X
	}
	bL = m.G61
	Y = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < Y {
		goto Y
	}
	bM = m.G61
	*(*int32)(unsafe.Add(a, uint32(bM))) = Y + 1
Y:
	bN = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bN
X:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bO != 0 {
		goto Z
	}
	bP = m.G61
	Z = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < Z {
		goto aa
	}
	bQ = m.G61
	*(*int32)(unsafe.Add(a, uint32(bQ))) = Z + 1
aa:
	bR = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bR
Z:
	if l2 != 0 {
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bS != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 102489
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 122975
	bT = m.G10
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, h+122397, b+32)
	a = m.M
	j = g
	goto a
g:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Q {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = Q + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = v
	goto f
h:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < P {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = P + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = u
	goto g
i:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < O {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = O + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = t
	goto h
j:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < N {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = N + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = s
	goto i
k:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	L = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < L {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = L + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = r
	goto j
l:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < K {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = K + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = q
	goto k
m:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	J = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < J {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = J + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = p
	goto l
n:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < I {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = I + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = o
	goto m
w:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < H {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = H + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = n
	goto n
o:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aS {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aS + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = E
	if aR == 0 {
		goto al
	}
	bW = m.G61
	aT = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < aT {
		goto am
	}
	bX = m.G61
	*(*int32)(unsafe.Add(a, uint32(bX))) = aT + 1
am:
	bY = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bY
al:
	if aQ == 0 {
		goto an
	}
	bZ = m.G61
	aU = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < aU {
		goto ao
	}
	b0 = m.G61
	*(*int32)(unsafe.Add(a, uint32(b0))) = aU + 1
ao:
	b1 = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b1
an:
	if aO == 0 {
		goto ap
	}
	b2 = m.G61
	aV = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < aV {
		goto aq
	}
	b3 = m.G61
	*(*int32)(unsafe.Add(a, uint32(b3))) = aV + 1
aq:
	b4 = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b4
ap:
	if aN == 0 {
		goto ar
	}
	b5 = m.G61
	aW = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < aW {
		goto as
	}
	b6 = m.G61
	*(*int32)(unsafe.Add(a, uint32(b6))) = aW + 1
as:
	b7 = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b7
ar:
	if aM == 0 {
		goto at
	}
	b8 = m.G61
	aX = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < aX {
		goto au
	}
	b9 = m.G61
	*(*int32)(unsafe.Add(a, uint32(b9))) = aX + 1
au:
	ca = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ca
at:
	if aK == 0 {
		goto av
	}
	cb = m.G61
	aY = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < aY {
		goto aw
	}
	cc = m.G61
	*(*int32)(unsafe.Add(a, uint32(cc))) = aY + 1
aw:
	cd = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cd
av:
	if aL == 0 {
		goto ax
	}
	ce = m.G61
	aZ = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < aZ {
		goto ay
	}
	cf = m.G61
	*(*int32)(unsafe.Add(a, uint32(cf))) = aZ + 1
ay:
	cg = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cg
ax:
	if aP == 0 {
		goto az
	}
	ch = m.G61
	a0 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < a0 {
		goto aA
	}
	ci = m.G61
	*(*int32)(unsafe.Add(a, uint32(ci))) = a0 + 1
aA:
	cj = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cj
az:
	ck = m.G61
	a1 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < a1 {
		goto aB
	}
	cl = m.G61
	*(*int32)(unsafe.Add(a, uint32(cl))) = a1 + 1
aB:
	cm = m.G61
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cm
	goto c
p:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aJ {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aJ + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = D
	aK = aE
	aL = aD
	aM = aF
	aN = aG
	aO = aH
	aP = aC
	aQ = aI
	aR = 0
	goto o
q:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aB {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aB + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = C
	aC = av
	aD = aw
	aE = ax
	aF = ay
	aG = az
	aH = aA
	aI = 0
	goto p
r:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	au = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < au {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = au + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = B
	av = ap
	aw = aq
	ax = ar
	ay = as
	az = at
	aA = 0
	goto q
s:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ao {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ao + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = A
	ap = ak
	aq = al
	ar = am
	as = an
	at = 0
	goto r
t:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aj {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aj + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = z
	ak = ag
	al = ah
	am = ai
	an = 0
	goto s
u:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	af = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < af {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = af + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = y
	ag = ad
	ah = ae
	ai = 0
	goto t
v:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ac = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ac {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ac + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = x
	ad = ab
	ae = 0
	goto u
I:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aa = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aa {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aa + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = w
	ab = 0
	goto v
y:
	a6 = e + 7131
	goto z
A:
	a7 = 1
	goto B
C:
	a8 = e + 122975
	goto D
}
func Fn8144(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, jc, b, c, jd, je, db, jf, jg, jh, ji, dc, b5, jj, dd, jk int32
	var jl, w, jm, jn, jo, jp, de, df, dg, dh, jq, b6, di, dj, dk, jr int32
	var js, jt, ju, jv, jw, b7, dl, dm, dn, jx, jy, jz, jA, jB, do, dp int32
	var dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, bd, jC, jD, aH int32
	var b8, dC, dD, aI, aJ, aK, aL, aM, aN, aO, aP, dE, an, D, r, E int32
	var s, dF, dG, dH, jE, b9, Y, jF, dI, ca, dJ, cb, dK, jG, e, f int32
	var g, dL, cc, jH, dM, jI, jJ, dN, cd, jK, jL, jM, jN, dO, be, aQ int32
	var dP, ao, dQ, ap, dR, aR, bf, jO, jP, P, dS, jQ, dT, jR, dU, jS int32
	var jT, Z, dV, dW, jU, dX, dY, bg, dZ, aS, d0, ce, jV, jW, aT, cf int32
	var d1, d2, d3, cg, d4, d5, jX, d6, ch, jY, d7, jZ, j0, j1, j2, j3 int32
	var j4, j5, bh, d8, d9, j6, t, ea, eb, ec, j7, j8, aq, ed, ci, ee int32
	var ef, eg, Q, R, cj, eh, ei, ej, ek, el, j9, ka, kb, kc, kd, ke int32
	var kf, kg, em, kh, en, ck, ki, eo, kj, kk, u, cl, ep, kl, km, kn int32
	var aU, eq, cm, er, es, et, eu, ev, ew, ex, bi, ey, ez, eA, bj, eB int32
	var eC, eD, bk, eE, eF, ar, eG, as, eH, J, n, eI, ko, cn, kp, aV int32
	var eJ, eK, kq, kr, ks, eL, o, kt, ku, kv, kw, eM, kx, eN, co, eO int32
	var cp, cq, eP, eQ, cr, eR, ky, aW, eS, cs, ct, eT, kz, eU, cu, at int32
	var kA, kB, kC, bl, cv, eV, cw, eW, kD, eX, cx, eY, kE, eZ, aX, cy int32
	var kF, bm, e0, e1, kG, kH, bn, e2, e3, e4, e5, e6, e7, bo, cz, e8 int32
	var cA, kI, e9, kJ, kK, x, au, fa, fb, kL, kM, bp, fc, cB, fd, fe int32
	var ff, fg, fh, bq, fi, fj, fk, br, fl, fm, fn, bs, fo, fp, fq, bt int32
	var kN, fr, bu, bv, fs, ft, fu, fv, fw, fx, S, bw, fy, fz, fA, bx int32
	var fB, fC, fD, by, fE, fF, kO, kP, kQ, fG, cC, fH, kR, fI, cD, kS int32
	var fJ, kT, kU, y, fK, fL, fM, kV, kW, bz, fN, cE, fO, fP, fQ, fR int32
	var fS, kX, fT, cF, kY, fU, kZ, k0, z, fV, fW, fX, k1, k2, bA, fY int32
	var cG, fZ, f0, f1, f2, f3, bB, k3, k4, aY, f4, k5, f5, f6, T, aZ int32
	var bC, cH, f7, f8, aa, k6, k7, k8, k9, la, lb, v, A, f9, bD, lc int32
	var bE, bF, ga, gb, gc, gd, ge, gf, a0, gg, gh, av, gi, aw, gj, a1 int32
	var bG, ld, le, U, gk, lf, gl, lg, gm, lh, li, ab, gn, gp, lj, gq int32
	var gr, cI, gs, bH, gt, bI, lk, ll, ax, cJ, gu, gv, gw, cK, gx, gy int32
	var lm, ln, lo, gz, a2, gA, bJ, gB, gC, gD, gE, gF, gG, gH, lp, lq int32
	var lr, a3, gI, gJ, ay, gK, az, gL, bK, a4, ls, lt, V, gM, lu, gN int32
	var lv, gO, lw, lx, ac, gP, gQ, ly, gR, gS, bL, gT, cL, gU, lz, gV int32
	var cM, lA, gW, lB, lC, F, gX, gY, cN, lD, lE, a5, gZ, g0, g1, g2 int32
	var g3, g4, lF, g5, cO, lG, g6, lH, lI, K, g7, g8, cP, lJ, lK, a6 int32
	var g9, ha, hb, hc, lL, lM, aA, hd, he, lN, hf, hg, aB, a7, a8, lO int32
	var lP, cQ, hh, hi, ad, lQ, lR, lS, lT, lU, lV, a9, hj, hk, aC, hl int32
	var aD, hm, bM, ba, lW, lX, W, hn, lY, ho, lZ, hp, l3, l4, ae, hq int32
	var hr, l5, hs, ht, bN, hu, bO, hv, l6, hw, cR, l7, hx, l8, l9, L int32
	var hy, hz, bP, ma, mb, bQ, hA, hB, hC, hD, hE, mc, hF, cS, md, hG int32
	var me, mf, G, hH, hI, bR, mg, mh, bS, hJ, hK, hL, hM, hN, cT, mi int32
	var mj, X, mk, hO, ml, hP, mm, mn, af, hQ, hR, mo, hS, hT, hU, mp int32
	var hV, cU, mq, hW, mr, ms, B, bT, mt, mu, mv, mw, hX, hY, hZ, h0 int32
	var h1, h2, mx, h3, cV, my, h4, mz, mA, ag, h5, mB, mC, h6, h7, h8 int32
	var mD, h9, cW, mE, ia, mF, mG, C, ib, mH, mI, mJ, mK, ic, id, ie int32
	var ig, ih, mL, mM, aE, ii, mN, cX, cY, ij, ik, mO, mP, aF, il, mQ int32
	var cZ, c0, im, in, mR, mS, mT, io, ah, ai, ip, p, q, bb, bc, mU int32
	var c1, iq, ir, aj, mV, mW, mX, mY, mZ, m0, c2, c3, c4, c5, is, bU int32
	var it, iu, ak, iv, iw, m1, m2, aG, ix, iy, iz, iA, iB, iC, iD, c6 int32
	var iE, iF, al, bV, am, c7, iG, m3, iH, iI, bW, iJ, iK, iL, iM, iN int32
	var iO, bX, iP, iQ, h, i, j, l, k, iR, bY, iS, iT, iU, iV, iW int32
	var iX, H, I, bZ, iY, iZ, N, O, b0, i0, i1, b1, i2, i3, b2, i4 int32
	var i5, b3, i6, i7, b4, i8, i9, m4, ja, m5, jb int32
	var c8, c9, da int64
	_ = kH
	d = 0
	jc = m.G0
	b = jc - 80
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	jd = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch jd {
	case 0:
		goto ba
	case 1:
		goto bb
	case 2:
		goto bc
	case 3:
		goto bd
	case 4:
		goto be
	default:
		jb = d
	}
bf:
	m.G0 = b + 80
	return jb
j:
	m5 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	jb = m5
	goto bf
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7970(m, l0)
	a = m.M
	goto j
c:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if b0 == 0 {
		goto v
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < i0 {
		goto v
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = i1
	if i1 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
v:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if b1 == 0 {
		goto w
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < i2 {
		goto w
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = i3
	if i3 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
w:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if b2 == 0 {
		goto x
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < i4 {
		goto x
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = i5
	if i5 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
x:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if b3 == 0 {
		goto y
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < i6 {
		goto y
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = i7
	if i7 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
y:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if b4 == 0 {
		goto z
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < i8 {
		goto z
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = i9
	if i9 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
z:
	m4 = *(*int32)(unsafe.Add(a, uint32(N)+88))
	if m4 == 0 {
		goto h
	}
	ja = m.G1
	Fn8134(m)
	a = m.M
	Fn7957(m, ja+84257, O, ja+1407)
	a = m.M
	goto h
e:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bZ == 0 {
		N = H
		O = I
		goto c
	}
	iY = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < iY {
		N = H
		O = I
		goto c
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = iZ
	if iZ != 0 {
		N = H
		O = I
		goto c
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
	N = H
	O = I
	goto c
a:
	iR = *(*int32)(unsafe.Add(a, uint32(h)+92))
	bY = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = l
	if bY == 0 {
		goto A
	}
	iS = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < iS {
		goto A
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = iT
	if iT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
A:
	if j == 0 {
		goto B
	}
	iU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < iU {
		goto B
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = iV
	if iV != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	if k == 0 {
		H = h
		I = i
		goto e
	}
	iW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < iW {
		H = h
		I = i
		goto e
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = iX
	if iX != 0 {
		H = h
		I = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	H = h
	I = i
	goto e
bg:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bX == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	iP = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < iP {
		goto C
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = iQ
	if iQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto j
r:
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	iG = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < iG {
		iH = c7
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = iG + 1
	m3 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	iH = m3
bh:
	iI = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bW = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = iH
	if bW == 0 {
		goto D
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < iJ {
		goto D
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = iK
	if iK != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
D:
	if al == 0 {
		goto E
	}
	iL = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < iL {
		goto E
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = iM
	if iM != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
E:
	if am == 0 {
		goto h
	}
	iN = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < iN {
		goto h
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = iO
	if iO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	goto h
k:
	dE = l2
	an = aI
	D = aJ
	r = aK
	E = aL
	s = aM
	dF = aN
	dG = aO
	dH = aP
l:
	switch an {
	case 0:
		goto bi
	case 1:
		goto bj
	case 2:
		goto bk
	case 3:
		goto bl
	default:
	}
	Fn7923(m, dG)
	a = m.M
	gz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gz
	Fn7923(m, dH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gz
	Fn7923(m, dF)
	a = m.M
	a2 = D
s:
	gA = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bJ = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = E
	gB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gB
	if bJ == gB {
		goto F
	}
	gC = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < gC {
		goto F
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = gD
	if gD != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
F:
	if r == 0 {
		goto G
	}
	gE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gE {
		goto G
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gF
	if gF != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
G:
	if s == 0 {
		goto H
	}
	gG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gG {
		goto H
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gH
	if gH != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
H:
	an = 0
	D = a2
	goto l
ak:
	dA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dA {
		goto al
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dB
	if dB != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
al:
	if dz == 0 {
		goto bm
	}
	bd = 199
	jC = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[139])))
	aH = Fn7947(m, jD)
	a = m.M
	if aH == 0 {
		N = l1
		O = bd
		goto c
	}
	b8 = 0
	Fn7992(m, aH, b8, b8, b8)
	a = m.M
	dC = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dC {
		N = l1
		O = bd
		goto c
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dD
	if dD != 0 {
		N = l1
		O = bd
		goto c
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	N = l1
	O = bd
	goto c
am:
	aI = 2
	aJ = dv
	aK = dw
	aL = dx
	aM = dy
	aN = d
	aO = d
	aP = d
	goto k
bn:
	aI = 4
	aJ = d
	aK = dp
	aL = ds
	aM = dr
	aN = dq
	aO = dt
	aP = du
	goto k
bo:
	aI = 1
	aJ = d
	aK = dj
	aL = di
	aM = dk
	aN = d
	aO = d
	aP = d
	goto k
be:
	dp = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dq = *(*int32)(unsafe.Add(a, uint32(c)+32))
	da = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = da
	dr = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ds = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = da
	dt = *(*int32)(unsafe.Add(a, uint32(c)+52))
	du = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = da
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dq
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = du
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dt
	if l2 != 0 {
		goto bn
	}
	h = l1
	i = 219
	j = dp
	l = ds
	k = dr
	goto a
bd:
	jw = *(*int32)(unsafe.Add(a, uint32(c)+32))
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = b7
	dl = *(*int32)(unsafe.Add(a, uint32(c)+40))
	dm = *(*int32)(unsafe.Add(a, uint32(c)+36))
	c9 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = c9
	dn = *(*int32)(unsafe.Add(a, uint32(c)+44))
	jx = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = c9
	jy = *(*int32)(unsafe.Add(a, uint32(c)+56))
	jz = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = c9
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jw
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jx
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jz
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jy
	jA = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jA
	jB = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = jB
	if l2 != 0 {
		goto bp
	}
	dv = 209
	dw = dm
	dx = dl
	dy = dn
	goto am
bc:
	jq = *(*int32)(unsafe.Add(a, uint32(c)+32))
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = b6
	di = *(*int32)(unsafe.Add(a, uint32(c)+40))
	dj = *(*int32)(unsafe.Add(a, uint32(c)+36))
	c8 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = c8
	dk = *(*int32)(unsafe.Add(a, uint32(c)+44))
	jr = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = c8
	js = *(*int32)(unsafe.Add(a, uint32(c)+56))
	jt = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = c8
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jq
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jr
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jt
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = js
	ju = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ju
	jv = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = jv
	if l2 != 0 {
		goto bo
	}
	dv = 207
	dw = dj
	dx = di
	dy = dk
	goto am
bb:
	df = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dg = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	dh = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	if l2 != 0 {
		al = dg
		bV = df
		am = dh
		goto r
	}
	h = l1
	i = 238
	j = dg
	l = df
	k = dh
	goto a
ba:
	je = m.G5
	if l2 == je {
		goto bq
	}
	db = 195
	if l2 == 0 {
		H = l1
		I = db
		goto e
	}
	jf = m.G1
	jg = m.G10
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	m.Env.PyErr_SetString(m, jh, jf+77816)
	a = m.M
	H = l1
	I = db
	goto e
bq:
	ji = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[140])))
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	jj = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(jj)+72))
	if dd == 0 {
		goto br
	}
	jk = m.T0[dd].(func(*base.Module, int32, int32) int32)(m, b5, dc)
	a = m.M
	w = jk
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	if w != 0 {
		goto bt
	}
	N = l1
	O = 198
	goto c
br:
	jl = m.Env.PyObject_GetAttr(m, b5, dc)
	a = m.M
	w = jl
	goto bs
bt:
	jm = m.G31
	if w == jm {
		goto an
	}
	jn = m.G30
	if w == jn {
		goto an
	}
	jo = m.G5
	if w != jo {
		goto bu
	}
an:
	jp = m.G31
	dz = base.B2i32(w == jp)
	goto ak
bu:
	de = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if 0 <= de {
		dz = de
		goto ak
	}
	H = l1
	I = 198
	goto e
bp:
	do = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < do {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = do + 1
bv:
	aI = 3
	aJ = d
	aK = dm
	aL = dl
	aM = dn
	aN = d
	aO = d
	aP = d
	goto k
bm:
	aI = 0
	aJ = d
	aK = d
	aL = d
	aM = d
	aN = d
	aO = d
	aP = d
	goto k
ao:
	bU = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = is
	if bU == 0 {
		goto I
	}
	it = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < it {
		goto I
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = iu
	if iu != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
I:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak
	iv = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < iv {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = iv + 1
bw:
	iw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = iw
	m1 = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ak
	aG = m.Env.PyObject_VectorcallMethod(m, m2, b+8, int32(-2147483647), iw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aG
	ix = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ix {
		goto ap
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = iy
	if iy != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ap:
	iz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iz
	iA = 238
	if aG == iz {
		h = l1
		i = iA
		j = e
		l = f
		k = g
		goto a
	}
	iB = Fn8133(m, l0, aG, b+76)
	a = m.M
	iC = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < iC {
		goto aq
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = iD
	if iD != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	if iB == 1 {
		goto bg
	}
	if iB != 0 {
		h = l1
		i = iA
		j = e
		l = f
		k = g
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	iE = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < iE {
		al = e
		bV = f
		am = g
		goto r
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = iF
	if iF != 0 {
		al = e
		bV = f
		am = g
		goto r
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
	al = e
	bV = f
	am = g
	goto r
bx:
	dE = j9
	an = 3
	D = el
	goto l
J:
	an = 2
	D = c2
	r = c3
	E = c4
	s = c5
	goto l
by:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	gI = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = gI
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gI
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a3
	if a3 != 0 {
		goto bz
	}
	gJ = 0
	bK = gJ
	a4 = gJ
K:
	ls = m.G1
	lt = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[142])))
	V = Fn7947(m, lt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	gM = 220
	if V == 0 {
		h = l1
		i = gM
		j = e
		l = f
		k = g
		goto a
	}
	lu = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[143])))
	lv = *(*int32)(unsafe.Add(a, uint32(V)+4))
	gO = *(*int32)(unsafe.Add(a, uint32(lv)+72))
	if gO == 0 {
		goto bA
	}
	lw = m.T0[gO].(func(*base.Module, int32, int32) int32)(m, V, gN)
	a = m.M
	ac = lw
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ac
	if ac == 0 {
		h = l1
		i = gM
		j = e
		l = f
		k = g
		goto a
	}
	gP = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gP {
		goto ar
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gQ
	if gQ != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	ly = Fn7993(m, a4, ac)
	a = m.M
	gR = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gR {
		goto as
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gS
	if gS != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
as:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bL
	Fn7987(m, l1, a4, a3, bK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bL
	if ly == bL {
		goto bC
	}
	gT = m.G1
	Fn7957(m, gT+84229, 203, gT+1407)
	a = m.M
	Fn8136(m, l1, b+64, b+68, b+72)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(b)+68))
	gU = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < gU {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = gU + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cL
	lz = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[144])))
	cM = *(*int32)(unsafe.Add(a, uint32(c)+28))
	lA = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	gW = *(*int32)(unsafe.Add(a, uint32(lA)+72))
	if gW == 0 {
		goto bE
	}
	lB = m.T0[gW].(func(*base.Module, int32, int32) int32)(m, cM, gV)
	a = m.M
	F = lB
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	gX = 221
	if F == 0 {
		aB = gX
		goto m
	}
	gY = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gY {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = gY + 1
bG:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	lD = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[145])))
	a5 = m.Env.PyObject_VectorcallMethod(m, lE, b+8, int32(-2147483647), cN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a5
	Fn7923(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cN
	gZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gZ {
		goto at
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = g0
	if g0 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
at:
	g1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g1
	if a5 == g1 {
		aB = gX
		goto m
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < g2 {
		goto au
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = g3
	if g3 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
au:
	g4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g4
	lF = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[146])))
	cO = *(*int32)(unsafe.Add(a, uint32(c)+28))
	lG = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	g6 = *(*int32)(unsafe.Add(a, uint32(lG)+72))
	if g6 == g4 {
		goto bH
	}
	lH = m.T0[g6].(func(*base.Module, int32, int32) int32)(m, cO, g5)
	a = m.M
	K = lH
bI:
	g7 = 222
	if K == 0 {
		aB = g7
		goto m
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < g8 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = g8 + 1
bJ:
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cP
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	lJ = m.G1
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[145])))
	a6 = m.Env.PyObject_VectorcallMethod(m, lK, b+8, int32(-2147483647), cP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a6
	Fn7923(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cP
	g9 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < g9 {
		goto av
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ha
	if ha != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
av:
	if a6 == 0 {
		aB = g7
		goto m
	}
	hb = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < hb {
		goto aw
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = hc
	if hc != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
aw:
	lL = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[139])))
	aA = Fn7947(m, lM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aA
	hd = 223
	if aA == 0 {
		aB = hd
		goto m
	}
	he = 0
	lN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Fn7992(m, aA, he, he, lN)
	a = m.M
	hf = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < hf {
		goto ax
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = hg
	if hg != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	aB = hd
m:
	a7 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a8
	Fn7923(m, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a8
	lO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn7923(m, lO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a8
	lP = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn7923(m, lP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a8
	Fn8145(m, a7, b+16, b+20, b+24)
	a = m.M
	Fn8136(m, a7, b+44, b+48, b+52)
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	hh = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < hh {
		goto ay
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = hi
	if hi != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
ay:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ad
	lQ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	lR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	lS = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn8142(m, a7, lQ, lR, lS)
	a = m.M
	lT = *(*int32)(unsafe.Add(a, uint32(b)+44))
	lU = *(*int32)(unsafe.Add(a, uint32(b)+48))
	lV = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn7987(m, a7, lT, lU, lV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ad
	h = a7
	i = aB
	j = e
	l = f
	k = g
	goto a
bK:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = e
	lp = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = lp
	lq = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = lq
	lr = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = lr
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	goto j
bL:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	gg = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = gg
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gg
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a0
	if a0 != 0 {
		goto bM
	}
	gh = 0
	a1 = gh
	bG = gh
L:
	ld = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[142])))
	U = Fn7947(m, le)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = U
	gk = 218
	if U == 0 {
		h = l1
		i = gk
		j = e
		l = f
		k = g
		goto a
	}
	lf = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[147])))
	lg = *(*int32)(unsafe.Add(a, uint32(U)+4))
	gm = *(*int32)(unsafe.Add(a, uint32(lg)+72))
	if gm == 0 {
		goto bN
	}
	lh = m.T0[gm].(func(*base.Module, int32, int32) int32)(m, U, gl)
	a = m.M
	ab = lh
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	if ab == 0 {
		h = l1
		i = gk
		j = e
		l = f
		k = g
		goto a
	}
	gn = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gn {
		goto az
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gp
	if gp != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	lj = Fn7993(m, a1, ab)
	a = m.M
	gq = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gq {
		goto aA
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gr
	if gr != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aA:
	Fn7987(m, l1, a1, a0, bG)
	a = m.M
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cI
	if lj == cI {
		goto by
	}
	gs = m.G1
	Fn7957(m, gs+84229, 203, gs+1407)
	a = m.M
	Fn8136(m, l1, b+64, b+68, b+72)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(c)+28))
	gt = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gt {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = gt + 1
bP:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bH
	lk = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[141])))
	ax = m.Env.PyObject_VectorcallMethod(m, ll, b+8, int32(-2147483647), bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ax
	Fn7923(m, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bI
	cJ = 219
	if ax == bI {
		h = l1
		i = cJ
		j = e
		l = f
		k = g
		goto a
	}
	gu = Fn8133(m, l0, ax, b+76)
	a = m.M
	gv = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gv {
		goto aB
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gw
	if gw != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	if gu == 1 {
		goto bK
	}
	if gu != 0 {
		h = l1
		i = cJ
		j = e
		l = f
		k = g
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(b)+76))
	gx = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < gx {
		goto aC
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = gy
	if gy != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	lm = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ln = *(*int32)(unsafe.Add(a, uint32(b)+68))
	lo = *(*int32)(unsafe.Add(a, uint32(b)+64))
	an = 4
	D = cJ
	r = e
	E = f
	s = g
	dF = lm
	dG = lo
	dH = ln
	goto l
d:
	f9 = *(*int32)(unsafe.Add(a, uint32(v)+92))
	bD = *(*int32)(unsafe.Add(a, uint32(f9)))
	lc = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(f9))) = lc
	bE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bD == 0 {
		goto M
	}
	ga = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ga {
		goto M
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = gb
	if gb != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
M:
	if bF == 0 {
		goto N
	}
	gc = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < gc {
		goto N
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = gd
	if gd != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
N:
	if bE == 0 {
		h = v
		i = A
		j = r
		l = E
		k = s
		goto a
	}
	ge = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < ge {
		h = v
		i = A
		j = r
		l = E
		k = s
		goto a
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = gf
	if gf != 0 {
		h = v
		i = A
		j = r
		l = E
		k = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	h = v
	i = A
	j = r
	l = E
	k = s
	goto a
bQ:
	kO = m.G67
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	kQ = Fn8141(m, l1, kP)
	a = m.M
	if kQ == 0 {
		v = l1
		A = Q
		goto d
	}
	fG = m.G1
	Fn7957(m, fG+84229, Q, fG+1407)
	a = m.M
	Fn8136(m, l1, b+56, b+60, b+40)
	a = m.M
	cC = *(*int32)(unsafe.Add(a, uint32(b)+60))
	fH = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < fH {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = fH + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cC
	kR = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[144])))
	cD = *(*int32)(unsafe.Add(a, uint32(c)+28))
	kS = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(kS)+72))
	if fJ == 0 {
		goto bS
	}
	kT = m.T0[fJ].(func(*base.Module, int32, int32) int32)(m, cD, fI)
	a = m.M
	y = kT
bT:
	fK = 213
	if y == 0 {
		T = fK
		goto f
	}
	fL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fL {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = fL + 1
bU:
	fM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fM
	kV = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	bz = m.Env.PyObject_VectorcallMethod(m, kW, b+8, int32(-2147483647), fM)
	a = m.M
	fN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fN {
		goto O
	}
	cE = fN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cE
	if cE != 0 {
		fP = cE
		goto bV
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	fO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fO {
		goto O
	}
	fP = fO
bV:
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fQ
	if fQ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
O:
	if bz == 0 {
		T = fK
		goto f
	}
	fR = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < fR {
		goto aD
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = fS
	if fS != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
aD:
	kX = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[146])))
	cF = *(*int32)(unsafe.Add(a, uint32(c)+28))
	kY = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(kY)+72))
	if fU == 0 {
		goto bW
	}
	kZ = m.T0[fU].(func(*base.Module, int32, int32) int32)(m, cF, fT)
	a = m.M
	z = kZ
bX:
	fV = 214
	if z == 0 {
		T = fV
		goto f
	}
	fW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fW {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = fW + 1
bY:
	fX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fX
	k1 = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	bA = m.Env.PyObject_VectorcallMethod(m, k2, b+8, int32(-2147483647), fX)
	a = m.M
	fY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fY {
		goto P
	}
	cG = fY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cG
	if cG != 0 {
		f0 = cG
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	fZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fZ {
		goto P
	}
	f0 = fZ
bZ:
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = f1
	if f1 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
P:
	if bA == 0 {
		T = fV
		goto f
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < f2 {
		goto aE
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = f3
	if f3 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
aE:
	bB = 215
	k3 = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[139])))
	aY = Fn7947(m, k4)
	a = m.M
	if aY == 0 {
		T = bB
		goto f
	}
	f4 = 0
	k5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Fn7992(m, aY, f4, f4, k5)
	a = m.M
	f5 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < f5 {
		T = bB
		goto f
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = f6
	if f6 != 0 {
		T = bB
		goto f
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	T = bB
f:
	aZ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bC
	Fn7923(m, bC)
	a = m.M
	Fn7923(m, bC)
	a = m.M
	Fn7923(m, bC)
	a = m.M
	Fn8145(m, aZ, b+24, b+20, b+16)
	a = m.M
	Fn8136(m, aZ, b+36, b+32, b+28)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	f7 = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < f7 {
		goto aF
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = f8
	if f8 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
aF:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aa
	k6 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	k7 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	k8 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn8142(m, aZ, k6, k7, k8)
	a = m.M
	k9 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	la = *(*int32)(unsafe.Add(a, uint32(b)+32))
	lb = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn7987(m, aZ, k9, la, lb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aa
	v = aZ
	A = T
	goto d
n:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bw == 0 {
		goto Q
	}
	fy = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fy {
		goto Q
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = fz
	if fz != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
Q:
	fA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fA
	bx = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bx == fA {
		goto R
	}
	fB = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < fB {
		goto R
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = fC
	if fC != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
R:
	fD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fD
	by = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if by == fD {
		a2 = S
		goto s
	}
	fE = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < fE {
		a2 = S
		goto s
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = fF
	if fF != 0 {
		a2 = S
		goto s
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	a2 = S
	goto s
t:
	eI = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[148])))
	cn = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[149])))
	kp = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	aV = m.Env.X_PyDict_GetItem_KnownHash(m, ko, cn, kp)
	a = m.M
	if aV == 0 {
		goto b0
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eJ {
		o = aV
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = eJ + 1
	o = aV
aG:
	if n == o {
		bm = 1
		goto S
	}
	kt = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ku = *(*int32)(unsafe.Add(a, uint32(kt)+84))
	if -1 < ku {
		goto T
	}
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if kv&64 == 0 {
		goto T
	}
	kw = *(*int32)(unsafe.Add(a, uint32(o)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(kw)+84))
	if -1 < eM {
		goto aH
	}
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if kx&64 == 0 {
		goto aH
	}
	eN = 1
	if n == o {
		aW = eN
		goto o
	}
	co = *(*int32)(unsafe.Add(a, uint32(n)+172))
	if co == 0 {
		goto b1
	}
	eO = *(*int32)(unsafe.Add(a, uint32(co)+8))
	if 1 <= eO {
		goto b2
	}
	eS = 0
b3:
	bm = eS
S:
	e0 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < e0 {
		goto aI
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = e1
	if e1 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aI:
	if R == 0 {
		goto aJ
	}
	kG = *(*int32)(unsafe.Add(a, uint32(R)+20))
	if kG == J {
		goto aJ
	}
	kH = m.Env.PyException_SetTraceback(m, R, J)
	a = m.M
aJ:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = R
	if bn == 0 {
		goto U
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < e2 {
		goto U
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = e3
	if e3 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
U:
	if n == 0 {
		goto V
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < e4 {
		goto V
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = e5
	if e5 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
V:
	if J == 0 {
		goto W
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e6 {
		goto W
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e7
	if e7 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
W:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bo
	if bm == bo {
		goto bQ
	}
	cz = m.G1
	Fn7957(m, cz+84229, Q, cz+1407)
	a = m.M
	Fn8136(m, l1, b+40, b+60, b+56)
	a = m.M
	e8 = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[144])))
	cA = *(*int32)(unsafe.Add(a, uint32(c)+28))
	kI = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	e9 = *(*int32)(unsafe.Add(a, uint32(kI)+72))
	if e9 == 0 {
		goto b4
	}
	kJ = m.T0[e9].(func(*base.Module, int32, int32) int32)(m, cA, e8)
	a = m.M
	x = kJ
b5:
	au = 211
	if x == 0 {
		v = l1
		A = au
		goto d
	}
	fa = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fa {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = fa + 1
b6:
	fb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fb
	kL = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	bp = m.Env.PyObject_VectorcallMethod(m, kM, b+8, int32(-2147483647), fb)
	a = m.M
	fc = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fc {
		goto X
	}
	cB = fc + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cB
	if cB != 0 {
		fe = cB
		goto b7
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	fd = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fd {
		goto X
	}
	fe = fd
b7:
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ff
	if ff != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
X:
	if bp == 0 {
		v = l1
		A = au
		goto d
	}
	fg = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fg {
		goto aK
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = fh
	if fh != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
aK:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bq == 0 {
		goto Y
	}
	fi = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fi {
		goto Y
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = fj
	if fj != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
Y:
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fk
	br = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if br == fk {
		goto Z
	}
	fl = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fl {
		goto Z
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = fm
	if fm != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
Z:
	fn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fn
	bs = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bs == fn {
		goto aa
	}
	fo = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < fo {
		goto aa
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = fp
	if fp != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
aa:
	fq = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bt = *(*int32)(unsafe.Add(a, uint32(fq)))
	kN = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(fq))) = kN
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fr
	bu = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bv = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bt == fr {
		goto ab
	}
	fs = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < fs {
		goto ab
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = ft
	if ft != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
ab:
	if bv == 0 {
		goto ac
	}
	fu = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < fu {
		goto ac
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = fv
	if fv != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
ac:
	if bu == 0 {
		S = au
		goto n
	}
	fw = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < fw {
		S = au
		goto n
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = fx
	if fx != 0 {
		S = au
		goto n
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	S = au
	goto n
b8:
	ar = *(*int32)(unsafe.Add(a, uint32(R)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ar
	eG = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eG {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = eG + 1
b9:
	as = *(*int32)(unsafe.Add(a, uint32(R)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = as
	if as != 0 {
		goto ca
	}
	J = 0
	n = ar
	goto t
bl:
	kg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dE
	Fn7923(m, kg)
	a = m.M
	em = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = em
	kh = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[144])))
	ck = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ki = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(ki)+72))
	if eo == em {
		goto cb
	}
	kj = m.T0[eo].(func(*base.Module, int32, int32) int32)(m, ck, en)
	a = m.M
	u = kj
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	cl = 217
	if u == 0 {
		v = l1
		A = cl
		goto d
	}
	ep = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ep {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ep + 1
cd:
	kl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = kl
	km = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	aU = m.Env.PyObject_VectorcallMethod(m, kn, b+8, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aU
	eq = *(*int32)(unsafe.Add(a, uint32(u)))
	if eq < 1073741824 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
ad:
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eu
	if aU == eu {
		v = l1
		A = cl
		goto d
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ev {
		goto aL
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ew
	if ew != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aL:
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ex
	bi = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bi == ex {
		goto ae
	}
	ey = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ey {
		goto ae
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = ez
	if ez != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
ae:
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eA
	bj = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bj == eA {
		goto af
	}
	eB = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < eB {
		goto af
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = eC
	if eC != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
af:
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eD
	bk = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bk == eD {
		goto ag
	}
	eE = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < eE {
		goto ag
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = eF
	if eF != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	S = cl
	goto n
cf:
	ei = Fn8133(m, l0, aq, b+76)
	a = m.M
	ej = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ej {
		goto aM
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ek
	if ek != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aM:
	if ei == 1 {
		goto cg
	}
	el = 209
	if ei != 0 {
		c2 = el
		c3 = r
		c4 = E
		c5 = s
		goto J
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	goto bx
i:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	if R != 0 {
		goto b8
	}
	eh = 0
	J = eh
	n = eh
	goto t
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	ea = 209
	if t == 0 {
		Q = ea
		goto i
	}
	eb = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eb {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = eb + 1
ch:
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ec
	j7 = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	aq = m.Env.PyObject_VectorcallMethod(m, j8, b+8, int32(-2147483647), ec)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aq
	ed = *(*int32)(unsafe.Add(a, uint32(t)))
	if ed < 1073741824 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	if aq != 0 {
		goto cf
	}
	Q = ea
	goto i
cj:
	j6 = m.Env.PyObject_GetAttr(m, ch, d6)
	a = m.M
	t = j6
	goto aN
bk:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bh == 0 {
		Q = D
		goto i
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < d8 {
		Q = D
		goto i
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = d9
	if d9 != 0 {
		Q = D
		goto i
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	Q = D
	goto i
ck:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = e
	j0 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = j0
	j1 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = j1
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = j2
	j3 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = j3
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = j4
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = j5
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto j
bj:
	jX = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[152])))
	ch = *(*int32)(unsafe.Add(a, uint32(c)+28))
	jY = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(jY)+72))
	if d7 == 0 {
		goto cj
	}
	jZ = m.T0[d7].(func(*base.Module, int32, int32) int32)(m, ch, d6)
	a = m.M
	t = jZ
	goto aN
bi:
	jE = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	b9 = jE
cl:
	Y = *(*int32)(unsafe.Add(a, uint32(b9)))
	if Y == 0 {
		goto cm
	}
	jF = m.G5
	if Y != jF {
		goto cn
	}
cm:
	dI = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	if dI != 0 {
		b9 = dI
		goto cl
	}
	ca = 0
	e = ca
	f = ca
	g = ca
co:
	dL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+20))
	jH = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(jH)+64))
	if dM == 0 {
		goto cp
	}
	jI = m.G1
	jJ = m.Env.Py_EnterRecursiveCall(m, jI+19140)
	a = m.M
	if jJ != 0 {
		goto u
	}
	dN = 0
	cd = m.T0[dM].(func(*base.Module, int32, int32, int32) int32)(m, cc, dL, dN)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cd == dN {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cd
	is = cd
	goto ao
cn:
	dJ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dJ {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = dJ + 1
cr:
	cb = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < dK {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = dK + 1
cs:
	jG = m.Env.PyException_GetTraceback(m, Y)
	a = m.M
	e = cb
	f = Y
	g = jG
	goto co
u:
	be = 0
	Fn7923(m, be)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aQ
	if aQ != 0 {
		goto ct
	}
	dP = 0
	aR = dP
	bf = dP
ai:
	jO = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[142])))
	P = Fn7947(m, jP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	dS = 204
	if P == 0 {
		h = l1
		i = dS
		j = e
		l = f
		k = g
		goto a
	}
	jQ = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[153])))
	jR = *(*int32)(unsafe.Add(a, uint32(P)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(jR)+72))
	if dU == 0 {
		goto cu
	}
	jS = m.T0[dU].(func(*base.Module, int32, int32) int32)(m, P, dT)
	a = m.M
	Z = jS
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	if Z == 0 {
		h = l1
		i = dS
		j = e
		l = f
		k = g
		goto a
	}
	dV = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dV {
		goto aO
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dW
	if dW != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	jU = Fn7993(m, aR, Z)
	a = m.M
	dX = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dX {
		goto aP
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dY
	if dY != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aP:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bg
	Fn7987(m, l1, aR, aQ, bf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bg
	if jU == bg {
		goto bL
	}
	dZ = m.G1
	Fn7957(m, dZ+84229, 203, dZ+1407)
	a = m.M
	Fn8136(m, l1, b+64, b+68, b+72)
	a = m.M
	Fn8140(m, l1, b+52, b+48, b+44)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aS
	d0 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < d0 {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = d0 + 1
cw:
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aS
	jV = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[141])))
	aT = m.Env.PyObject_VectorcallMethod(m, jW, b+8, int32(-2147483647), ce)
	a = m.M
	Fn7923(m, aS)
	a = m.M
	cf = 207
	if aT == ce {
		c2 = cf
		c3 = e
		c4 = f
		c5 = g
		goto J
	}
	d1 = Fn8133(m, l0, aT, b+76)
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < d2 {
		goto aQ
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = d3
	if d3 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aQ:
	if d1 == 1 {
		goto ck
	}
	if d1 != 0 {
		c2 = cf
		c3 = e
		c4 = f
		c5 = g
		goto J
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d4 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < d4 {
		goto aR
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = d5
	if d5 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	an = 1
	D = cf
	r = e
	E = f
	s = g
	goto l
cp:
	dO = m.Env.PyObject_Call(m, cc, dL, int32(0))
	a = m.M
	if dO != 0 {
		is = dO
		goto ao
	}
	goto u
cq:
	jK = m.Env.PyErr_Occurred(m)
	a = m.M
	if jK != 0 {
		goto u
	}
	jL = m.G1
	jM = m.G12
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	m.Env.PyErr_SetString(m, jN, jL+55227)
	a = m.M
	goto u
ct:
	ao = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	dQ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dQ {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = dQ + 1
cx:
	ap = *(*int32)(unsafe.Add(a, uint32(aQ)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ap
	if ap == 0 {
		aR = ao
		bf = 0
		goto ai
	}
	dR = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dR {
		aR = ao
		bf = ap
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = dR + 1
	aR = ao
	bf = ap
	goto ai
cu:
	jT = m.Env.PyObject_GetAttr(m, P, dT)
	a = m.M
	Z = jT
	goto cv
ci:
	ci = ed + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ci
	if ci == 0 {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	ef = ci
cz:
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eg
	if eg != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto ah
cy:
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	ee = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ee {
		goto ah
	}
	ef = ee
	goto cz
cg:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = r
	ka = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ka
	kb = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = kb
	kc = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = kc
	kd = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = kd
	ke = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ke
	kf = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = kf
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	goto j
cb:
	kk = m.Env.PyObject_GetAttr(m, ck, en)
	a = m.M
	u = kk
	goto cc
ce:
	cm = eq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cm
	if cm == 0 {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	es = cm
cB:
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = et
	if et != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto ad
cA:
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	er = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < er {
		goto ad
	}
	es = er
	goto cB
ca:
	eH = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eH {
		J = as
		n = ar
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = eH + 1
	J = as
	n = ar
	goto t
T:
	kF = m.Env.PyErr_GivenExceptionMatches(m, n, o)
	a = m.M
	bm = kF
	goto S
aH:
	if eM&67108864 == 0 {
		goto T
	}
	cs = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if 1 <= cs {
		goto cC
	}
	cy = 0
aS:
	bm = cy
	goto S
cD:
	v = l1
	A = 210
	goto d
b0:
	eK = m.Env.PyErr_Occurred(m)
	a = m.M
	if eK == 0 {
		goto aT
	}
	kq = m.G11
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	ks = m.Env.PyErr_GivenExceptionMatches(m, eK, kr)
	a = m.M
	if ks != 0 {
		goto cE
	}
	v = l1
	A = 210
	goto d
aT:
	eL = Fn7960(m, cn)
	a = m.M
	if eL == 0 {
		goto cD
	}
	o = eL
	goto aG
cE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aT
o:
	eS = aW
	goto b3
b1:
	cr = n
cF:
	if cr == 0 {
		goto cG
	}
	eR = *(*int32)(unsafe.Add(a, uint32(cr)+128))
	if eR != o {
		cr = eR
		goto cF
	}
	aW = eN
	goto o
b2:
	cp = co + 16
	cq = eO + -1
cH:
	eP = *(*int32)(unsafe.Add(a, uint32(cp)))
	eQ = base.B2i32(eP == o)
	if eP == o {
		aW = eQ
		goto o
	}
	if cq != 0 {
		cp = cp + 4
		cq = cq + -1
		goto cH
	}
	aW = eQ
	goto o
cG:
	ky = m.G14
	aW = base.B2i32(o == ky)
	goto o
cC:
	ct = o + 16
	eT = cs
cI:
	kz = *(*int32)(unsafe.Add(a, uint32(ct)))
	if n == kz {
		goto cJ
	}
	eU = eT + -1
	if eU != 0 {
		ct = ct + 4
		eT = eU
		goto cI
	}
	cu = 0
cK:
	at = *(*int32)(unsafe.Add(a, uint32(o+16+cu<<2)))
	kA = *(*int32)(unsafe.Add(a, uint32(at)+4))
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+84))
	if -1 < kB {
		goto p
	}
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(at)+87)))
	if kC&64 == 0 {
		goto p
	}
	bl = 1
	if n == at {
		aX = bl
		goto q
	}
	cv = *(*int32)(unsafe.Add(a, uint32(n)+172))
	if cv == 0 {
		goto cL
	}
	eV = *(*int32)(unsafe.Add(a, uint32(cv)+8))
	if eV < 1 {
		goto p
	}
	cw = cv + 16
	eW = eV
cM:
	kD = *(*int32)(unsafe.Add(a, uint32(cw)))
	if kD == at {
		aX = bl
		goto q
	}
	eX = eW + -1
	if eX == 0 {
		goto p
	}
	cw = cw + 4
	eW = eX
	goto cM
cJ:
	cy = 1
	goto aS
q:
	cy = aX
	goto aS
cN:
	aX = 0
	goto q
p:
	eZ = cu + 1
	if eZ != cs {
		cu = eZ
		goto cK
	}
	goto cN
cL:
	cx = n
cO:
	if cx == 0 {
		goto cP
	}
	eY = *(*int32)(unsafe.Add(a, uint32(cx)+128))
	if eY != at {
		cx = eY
		goto cO
	}
	aX = bl
	goto q
cP:
	kE = m.G14
	if at == kE {
		aX = bl
		goto q
	}
	goto p
b4:
	kK = m.Env.PyObject_GetAttr(m, cA, e8)
	a = m.M
	x = kK
	goto b5
bS:
	kU = m.Env.PyObject_GetAttr(m, cD, fI)
	a = m.M
	y = kU
	goto bT
bW:
	k0 = m.Env.PyObject_GetAttr(m, cF, fT)
	a = m.M
	z = k0
	goto bX
bM:
	av = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = av
	gi = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gi {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = gi + 1
cQ:
	aw = *(*int32)(unsafe.Add(a, uint32(a0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aw
	if aw == 0 {
		a1 = av
		bG = 0
		goto L
	}
	gj = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < gj {
		a1 = av
		bG = aw
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = gj + 1
	a1 = av
	bG = aw
	goto L
bN:
	li = m.Env.PyObject_GetAttr(m, U, gl)
	a = m.M
	ab = li
	goto bO
bz:
	ay = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ay
	gK = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gK {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = gK + 1
cR:
	az = *(*int32)(unsafe.Add(a, uint32(a3)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = az
	if az == 0 {
		bK = 0
		a4 = ay
		goto K
	}
	gL = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gL {
		bK = az
		a4 = ay
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = gL + 1
	bK = az
	a4 = ay
	goto K
bA:
	lx = m.Env.PyObject_GetAttr(m, V, gN)
	a = m.M
	ac = lx
	goto bB
bC:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	hj = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = hj
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hj
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a9
	if a9 != 0 {
		goto cS
	}
	hk = 0
	bM = hk
	ba = hk
aj:
	lW = m.G1
	lX = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[142])))
	W = Fn7947(m, lX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = W
	hn = 224
	if W == 0 {
		h = l1
		i = hn
		j = e
		l = f
		k = g
		goto a
	}
	lY = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[154])))
	lZ = *(*int32)(unsafe.Add(a, uint32(W)+4))
	hp = *(*int32)(unsafe.Add(a, uint32(lZ)+72))
	if hp == 0 {
		goto cT
	}
	l3 = m.T0[hp].(func(*base.Module, int32, int32) int32)(m, W, ho)
	a = m.M
	ae = l3
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	if ae == 0 {
		h = l1
		i = hn
		j = e
		l = f
		k = g
		goto a
	}
	hq = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hq {
		goto aU
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = hr
	if hr != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	l5 = Fn7993(m, ba, ae)
	a = m.M
	hs = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hs {
		goto aV
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ht
	if ht != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aV:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bN
	Fn7987(m, l1, ba, a9, bM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bN
	if l5 != 0 {
		goto cV
	}
	h = l1
	i = 203
	j = e
	l = f
	k = g
	goto a
bE:
	lC = m.Env.PyObject_GetAttr(m, cM, gV)
	a = m.M
	F = lC
	goto bF
bH:
	lI = m.Env.PyObject_GetAttr(m, cO, g5)
	a = m.M
	K = lI
	goto bI
cS:
	aC = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	hl = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < hl {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = hl + 1
cW:
	aD = *(*int32)(unsafe.Add(a, uint32(a9)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aD
	if aD == 0 {
		bM = 0
		ba = aC
		goto aj
	}
	hm = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < hm {
		bM = aD
		ba = aC
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = hm + 1
	bM = aD
	ba = aC
	goto aj
cT:
	l4 = m.Env.PyObject_GetAttr(m, W, ho)
	a = m.M
	ae = l4
	goto cU
cV:
	hu = m.G1
	Fn7957(m, hu+84229, 203, hu+1407)
	a = m.M
	Fn8136(m, l1, b+64, b+68, b+72)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(b)+68))
	hv = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hv {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = hv + 1
cX:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bO
	l6 = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[144])))
	cR = *(*int32)(unsafe.Add(a, uint32(c)+28))
	l7 = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	hx = *(*int32)(unsafe.Add(a, uint32(l7)+72))
	if hx == 0 {
		goto cY
	}
	l8 = m.T0[hx].(func(*base.Module, int32, int32) int32)(m, cR, hw)
	a = m.M
	L = l8
cZ:
	hy = 225
	if L != 0 {
		goto c0
	}
	p = 0
	q = hy
b:
	bb = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bc
	Fn7923(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bc
	Fn7923(m, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bc
	mU = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn7923(m, mU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bc
	Fn8145(m, bb, b+52, b+48, b+44)
	a = m.M
	Fn8136(m, bb, b+24, b+20, b+16)
	a = m.M
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	iq = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < iq {
		goto aW
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = ir
	if ir != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
aW:
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aj
	mV = *(*int32)(unsafe.Add(a, uint32(b)+52))
	mW = *(*int32)(unsafe.Add(a, uint32(b)+48))
	mX = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn8142(m, bb, mV, mW, mX)
	a = m.M
	mY = *(*int32)(unsafe.Add(a, uint32(b)+24))
	mZ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	m0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn7987(m, bb, mY, mZ, m0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aj
	h = bb
	i = q
	j = e
	l = f
	k = g
	goto a
cY:
	l9 = m.Env.PyObject_GetAttr(m, cR, hw)
	a = m.M
	L = l9
	goto cZ
c0:
	hz = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hz {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = hz + 1
c1:
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L
	ma = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[145])))
	bQ = m.Env.PyObject_VectorcallMethod(m, mb, b+8, int32(-2147483647), bP)
	a = m.M
	Fn7923(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bP
	hA = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hA {
		goto aX
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = hB
	if hB != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aX:
	if bQ == 0 {
		p = bP
		q = hy
		goto b
	}
	hC = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < hC {
		goto aY
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = hD
	if hD != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
aY:
	hE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hE
	mc = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[146])))
	cS = *(*int32)(unsafe.Add(a, uint32(c)+28))
	md = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	hG = *(*int32)(unsafe.Add(a, uint32(md)+72))
	if hG == hE {
		goto c2
	}
	me = m.T0[hG].(func(*base.Module, int32, int32) int32)(m, cS, hF)
	a = m.M
	G = me
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = G
	hH = 226
	if G != 0 {
		goto c4
	}
	p = 0
	q = hH
	goto b
c2:
	mf = m.Env.PyObject_GetAttr(m, cS, hF)
	a = m.M
	G = mf
	goto c3
c4:
	hI = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hI {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = hI + 1
c5:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	mg = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[145])))
	bS = m.Env.PyObject_VectorcallMethod(m, mh, b+8, int32(-2147483647), bR)
	a = m.M
	Fn7923(m, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bR
	hJ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hJ {
		goto aZ
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = hK
	if hK != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aZ:
	hL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hL
	if bS == hL {
		p = bR
		q = hH
		goto b
	}
	hM = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < hM {
		goto a0
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = hN
	if hN != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	cT = 227
	mi = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[142])))
	X = Fn7947(m, mj)
	a = m.M
	if X == 0 {
		p = 0
		q = cT
		goto b
	}
	mk = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[155])))
	ml = *(*int32)(unsafe.Add(a, uint32(X)+4))
	hP = *(*int32)(unsafe.Add(a, uint32(ml)+72))
	if hP == 0 {
		goto c6
	}
	mm = m.T0[hP].(func(*base.Module, int32, int32) int32)(m, X, hO)
	a = m.M
	af = mm
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = af
	if af == 0 {
		p = X
		q = cT
		goto b
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hQ {
		goto a1
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hR
	if hR != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
a1:
	mo = *(*int32)(unsafe.Add(a, uint32(c)+16))
	hS = m.Env.PyObject_IsInstance(m, mo, af)
	a = m.M
	if hS != -1 {
		goto c8
	}
	p = 0
	q = cT
	goto b
c6:
	mn = m.Env.PyObject_GetAttr(m, X, hO)
	a = m.M
	af = mn
	goto c7
c8:
	hT = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hT {
		goto a2
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = hU
	if hU != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
a2:
	if hS != 0 {
		goto a3
	}
	mp = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[156])))
	cU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	mq = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	hW = *(*int32)(unsafe.Add(a, uint32(mq)+72))
	if hW == 0 {
		goto c9
	}
	mr = m.T0[hW].(func(*base.Module, int32, int32) int32)(m, cU, hV)
	a = m.M
	B = mr
da:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = B
	bT = 228
	if B != 0 {
		goto db
	}
	p = 0
	q = bT
	goto b
g:
	ip = 0
	*(*int32)(unsafe.Add(a, uint32(ai))) = ip
	p = ip
	q = ah
	goto b
a4:
	mR = m.Env.PyThreadState_Get(m)
	a = m.M
	mS = *(*int32)(unsafe.Add(a, uint32(b)+64))
	mT = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn7987(m, mR, mS, bO, mT)
	a = m.M
	io = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = io
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = io
	ah = 235
	ai = b + 72
	goto g
a3:
	mD = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[157])))
	cW = *(*int32)(unsafe.Add(a, uint32(c)+28))
	mE = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	ia = *(*int32)(unsafe.Add(a, uint32(mE)+72))
	if ia == 0 {
		goto dc
	}
	mF = m.T0[ia].(func(*base.Module, int32, int32) int32)(m, cW, h9)
	a = m.M
	C = mF
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = C
	ib = 230
	if C != 0 {
		goto de
	}
	p = 0
	q = ib
	goto b
c9:
	ms = m.Env.PyObject_GetAttr(m, cU, hV)
	a = m.M
	B = ms
	goto da
db:
	mt = m.G31
	if B == mt {
		goto a5
	}
	mu = m.G30
	if B == mu {
		goto a5
	}
	mv = m.G5
	if B != mv {
		goto df
	}
a5:
	mw = m.G31
	hZ = base.B2i32(B == mw)
dg:
	h0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < h0 {
		goto a6
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = h1
	if h1 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
a6:
	h2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h2
	if hZ == h2 {
		goto a4
	}
	mx = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[156])))
	cV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	my = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	h4 = *(*int32)(unsafe.Add(a, uint32(my)+72))
	if h4 == 0 {
		goto dh
	}
	mz = m.T0[h4].(func(*base.Module, int32, int32) int32)(m, cV, h3)
	a = m.M
	ag = mz
di:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ag
	if ag != 0 {
		goto dj
	}
	p = 0
	q = bT
	goto b
df:
	hX = 0
	hY = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if hY < hX {
		p = hX
		q = bT
		goto b
	}
	hZ = hY
	goto dg
dh:
	mA = m.Env.PyObject_GetAttr(m, cV, h3)
	a = m.M
	ag = mA
	goto di
dj:
	h5 = 0
	mB = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[158])))
	h6 = m.Env.PySequence_Contains(m, ag, mC)
	a = m.M
	if h6 < h5 {
		p = h5
		q = bT
		goto b
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < h7 {
		goto a7
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = h8
	if h8 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	if h6 != 1 {
		goto a4
	}
	goto a3
dc:
	mG = m.Env.PyObject_GetAttr(m, cW, h9)
	a = m.M
	C = mG
	goto dd
de:
	mH = m.G31
	if C == mH {
		goto a8
	}
	mI = m.G30
	if C == mI {
		goto a8
	}
	mJ = m.G5
	if C != mJ {
		goto dk
	}
a8:
	mK = m.G31
	ie = base.B2i32(C == mK)
dl:
	ig = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ig {
		goto a9
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ih
	if ih != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
a9:
	if ie == 0 {
		goto dm
	}
	mL = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[139])))
	aE = Fn7947(m, mM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aE
	if aE != 0 {
		goto dn
	}
	p = 0
	q = 231
	goto b
dk:
	ic = 0
	id = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	if id < ic {
		p = ic
		q = ib
		goto b
	}
	ie = id
	goto dl
dm:
	mO = m.G1
	mP = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[149])))
	aF = Fn7947(m, mP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aF
	if aF != 0 {
		goto do
	}
	p = 0
	q = 233
	goto b
dn:
	ii = 0
	mN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Fn7992(m, aE, ii, ii, mN)
	a = m.M
	cX = 231
	cY = b + 40
	ij = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ij {
		ah = cX
		ai = cY
		goto g
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ik
	if ik != 0 {
		ah = cX
		ai = cY
		goto g
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	ah = cX
	ai = cY
	goto g
do:
	il = 0
	mQ = m.G5
	Fn7992(m, aF, il, il, mQ)
	a = m.M
	cZ = 233
	c0 = b + 40
	im = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < im {
		ah = cZ
		ai = c0
		goto g
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = in
	if in != 0 {
		ah = cZ
		ai = c0
		goto g
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	ah = cZ
	ai = c0
	goto g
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
	jZ = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[159])))
	ch = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[160])))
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
	Fn8628(m, jN+56250, i, jN+726)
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
	dw = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[162])))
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
	j8 = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[159])))
	ck = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[161])))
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
	dG = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[163])))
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
	dL = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[164])))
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
	kl = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[159])))
	cl = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[165])))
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
	dU = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[163])))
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
	bQ = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[166])))
	cm = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	ku = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[167])))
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
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[168])))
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
	kT = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[159])))
	cr = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[169])))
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
	kz = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[159])))
	co = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[165])))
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
	d8 = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[164])))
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
	bR = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[166])))
	cp = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	kI = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[167])))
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
	bS = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[170])))
	cq = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	kN = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[167])))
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
	eB = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[159])))
	if ey == 0 {
		goto cx
	}
	kZ = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[165])))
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
	eF = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[171])))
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
	cw = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[172])))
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
	bU = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[166])))
	ct = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	k8 = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[167])))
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
	e0 = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[159])))
	if eX == 0 {
		goto cL
	}
	lm = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[165])))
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
	e4 = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[171])))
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
	cB = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[173])))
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
	bV = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[166])))
	cy = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	lv = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[167])))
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
	lJ = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[159])))
	cC = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[165])))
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
	ft = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[171])))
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
	lY = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[174])))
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
	bW = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[166])))
	cD = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	lS = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[167])))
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
	fI = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[175])))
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
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[176])))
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
	mq = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[177])))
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
	fR = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[175])))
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
	fT = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[178])))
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
	mf = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[179])))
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
	f1 = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[180])))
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
	f3 = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[181])))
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
	gn = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[182])))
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
	mw = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[183])))
	I = Fn8624(m, mw)
	a = m.M
	if I == 0 {
		aZ = 91
		a0 = x
		goto h
	}
	mx = m.G1
	my = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[184])))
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
	gC = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[185])))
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
	mG = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[160])))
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
	gJ = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[185])))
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
	gL = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[162])))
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
	g1 = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[182])))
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
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[183])))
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
	ho = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[182])))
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
	c0 = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[186])))
	iP = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < iP {
		iQ = c0
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = iP + 1
	n2 = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[186])))
	iQ = n3
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = iQ
	n4 = m.G1
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[187])))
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
	na = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[188])))
	N = Fn8624(m, na)
	a = m.M
	if N == 0 {
		b5 = 101
		b6 = y
		goto I
	}
	nb = m.G1
	nc = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[189])))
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
	hC = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[190])))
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
	nk = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[160])))
	O = Fn8624(m, nk)
	a = m.M
	if O == 0 {
		b5 = 102
		b6 = z
		goto I
	}
	nl = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[177])))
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
	hQ = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[191])))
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
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[160])))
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
	nw = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[165])))
	P = Fn8624(m, nw)
	a = m.M
	if P == 0 {
		goto by
	}
	nx = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[190])))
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
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[165])))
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
	in = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[191])))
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
	iC = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[182])))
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
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[188])))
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
	op = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[192])))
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
	om = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[193])))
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
	or = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[193])))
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
	ov = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[194])))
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
	kl = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[195])))
	cd = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[196])))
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
	c0 = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[197])))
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
	kw = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[195])))
	cg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[198])))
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
	ma = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[195])))
	cH = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[196])))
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
	hl = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[197])))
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
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[199])))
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
	Fn11698(m, kd+9158, aE, kd+1643)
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
	Fn11698(m, dm+9158, 257, dm+1643)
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
	Fn11698(m, dl+9158, 257, dl+1643)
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
	dA = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[200])))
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
	dE = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[201])))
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
	lV = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[195])))
	cA = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[202])))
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
	kQ = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[195])))
	ck = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[202])))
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
	kN = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[203])))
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
	kX = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[195])))
	cp = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[196])))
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
	ej = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[197])))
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
	lB = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[199])))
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
	fr = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[204])))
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
	eP = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[204])))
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
	lf = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[199])))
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
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[205])))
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
	lt = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[195])))
	cu = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[206])))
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
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[206])))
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
	mm = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[205])))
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
	mq = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[199])))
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
	hK = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[204])))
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
	mE = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[195])))
	cK = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[206])))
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
	iH = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[204])))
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
	m4 = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[195])))
	cR = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[206])))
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
