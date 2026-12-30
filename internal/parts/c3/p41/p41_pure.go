//go:build !arm64 && !amd64

package p41

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p40"
	"unsafe"
)

func Fn3487(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fc, ma, mb, mc, md, fd, fe int64
	var me, b, dD, mf, dE, dF, ff, dG, fg, dH, fh, mg, fi, mh, fj, mi int32
	var fk, mj, fl, bx, mk, dI, ml, dJ, mm, dK, fm, dL, fn, dM, fo, mn int32
	var fp, mo, fq, cc, mp, mq, mr, aQ, fr, j, Y, C, ms, dN, mt, by int32
	var fs, ft, mu, mv, mw, fu, dO, bz, fv, fw, fx, dP, dQ, mx, my, mz int32
	var mA, aR, fy, cd, fz, fA, dR, fB, ce, mB, mC, g, mD, mE, c, mF int32
	var fC, mG, dS, mH, bA, fD, fE, mI, mJ, mK, fF, R, mL, mM, dT, dU int32
	var fG, fH, fI, fJ, bB, aS, fK, fL, mN, fM, fN, fO, fP, dV, fQ, A int32
	var mO, mP, mQ, fR, fS, fT, mR, dW, cf, fU, o, cg, fV, fW, S, mS int32
	var mT, fX, mU, ch, dX, fY, fZ, f0, f1, f2, bC, f3, dY, dZ, d0, mV int32
	var mW, f4, f5, mX, f6, mY, f7, mZ, m0, d, f8, f9, m1, m2, ga, ci int32
	var gb, d1, m3, m4, cj, m5, m6, bD, aT, gc, gd, ge, ai, m7, gf, m8 int32
	var m9, na, T, gg, gh, gi, nb, d2, gj, nc, nd, h, d3, ne, nf, gk int32
	var gl, ng, d4, nh, bE, gm, gn, ni, nj, nk, gp, x, gq, gr, nl, d5 int32
	var nm, bF, gs, gt, nn, no, np, gu, D, gv, nq, nr, gw, d6, gx, gy int32
	var gz, ns, nt, nu, nv, nw, nx, ny, nz, bG, nA, nB, aU, nC, nD, ck int32
	var d7, gA, gB, gC, gD, gE, gF, gG, bH, nE, nF, bI, cl, gH, gI, gJ int32
	var gK, gL, gM, cm, nG, nH, d8, d9, gN, gO, gP, gQ, aV, gR, gS, bJ int32
	var aW, gT, gU, gV, gW, gX, gY, ea, nI, nJ, nK, l, gZ, g0, g1, nL int32
	var nM, nN, g2, nO, g3, g4, g5, g6, nP, g7, g8, nQ, nR, g9, nS, ha int32
	var hb, nT, nU, nV, nW, U, nX, eb, cn, hc, aX, hd, he, aY, ec, hf int32
	var n, hg, hh, nY, aZ, ed, E, nZ, ee, hi, hj, hk, hl, hm, e, ef int32
	var a0, eg, bK, eh, hn, ho, hp, n0, n1, n2, hq, hr, n3, hs, ht, n4 int32
	var n5, n6, hu, n7, hv, hw, n8, n9, oa, ob, y, oc, od, bL, bM, hx int32
	var hy, ei, ej, hz, hA, aj, Z, co, cp, s, hB, hC, hD, hE, hF, hG int32
	var hH, hI, hJ, hK, cq, hL, hM, hN, hO, hP, hQ, oe, of, og, oh, aa int32
	var hR, oi, hS, hT, oj, ok, ol, hU, hV, om, hW, hX, on, oo, op, hY int32
	var oq, hZ, h0, or, os, ot, ou, f, ek, h1, ov, ow, h2, el, ox, h3 int32
	var h4, oy, oz, oA, oB, oC, oD, oE, oF, h5, h6, oG, t, h7, h8, h9 int32
	var ia, ib, ic, oH, oI, oJ, oK, ab, id, ie, ig, oL, ih, ii, ij, em int32
	var u, oM, ik, oN, il, oO, oP, ak, bN, im, in, oQ, al, V, io, ip int32
	var oR, en, iq, ir, is, it, iu, iv, iw, ix, iy, F, eo, a1, ep, bO int32
	var eq, iz, iA, iB, oS, oT, bP, bQ, iC, iD, er, es, iE, iF, am, ac int32
	var cr, cs, iG, iH, iI, iJ, iK, et, iL, iM, iN, eu, bR, i, bS, ct int32
	var bT, iO, iP, iQ, iR, iS, oU, oV, bU, bV, iT, iU, ev, ew, iV, iW int32
	var an, ad, cu, cv, cw, iX, iY, iZ, i0, i1, i2, ex, ey, oW, a2, i3 int32
	var oX, i4, i5, i6, bW, bX, i7, oY, oZ, o0, bY, bZ, b0, b1, ez, eA int32
	var eB, eC, eD, i8, i9, ja, jb, b2, b3, jc, o1, o2, o3, eE, eF, eG int32
	var eH, jd, je, jf, jg, jh, cx, cy, cz, cA, cB, cC, eI, ji, jj, jk int32
	var cD, jl, jm, jn, jo, jp, jq, jr, js, jt, ju, jv, cE, cF, cG, cH int32
	var cI, jw, eJ, jx, jy, jz, jA, b4, eK, eL, a3, eM, eN, eO, eP, eQ int32
	var eR, eS, eT, jB, jC, jD, jE, jF, jG, jH, jI, jJ, jK, jL, cJ, cK int32
	var cL, cM, cN, cO, cP, cQ, cR, cS, cT, a4, a5, a6, jM, jN, jO, jP int32
	var jQ, jR, jS, jT, jU, a7, ao, ap, eU, jV, jW, jX, jY, jZ, ae, aq int32
	var j0, j1, cU, o4, o5, o6, o7, b5, cV, a8, j2, j3, eV, o8, j4, o9 int32
	var pa, pb, cW, pc, eW, j5, pd, pe, W, pf, pg, cX, ph, pi, pj, pk int32
	var b6, cY, a9, j6, j7, j8, pl, pm, j9, cZ, pn, po, pp, pq, b7, c0 int32
	var ba, ka, kb, kc, c1, kd, pr, bb, ps, ar, ke, pt, pu, G, kf, kg int32
	var kh, ki, kj, kk, kl, eX, km, pv, eY, pw, b8, kn, ko, px, py, pz int32
	var kp, v, c2, w, c3, kq, pA, pB, kr, ks, kt, c4, eZ, pC, ku, kv int32
	var e0, q, c5, as, B, pD, pE, kw, pF, e1, kx, e2, ky, kz, e3, e4 int32
	var kA, kB, pG, pH, pI, kC, kD, kE, kF, kG, e5, kH, at, kI, bc, kJ int32
	var kK, kL, pJ, pK, bd, b9, kM, kN, e6, e7, kO, kP, c6, c7, c8, au int32
	var af, c9, kQ, kR, kS, kT, kU, kV, kW, kX, kY, pL, pM, pN, pO, X int32
	var kZ, k0, pP, e8, pQ, e9, k1, k2, da, k3, be, bf, bg, fa, k4, k5 int32
	var av, aw, ax, ay, az, ag, r, H, I, db, k6, k7, k8, k9, la, lb int32
	var J, aA, aB, p, dc, dd, z, de, df, dg, dh, di, dj, dk, dl, dm int32
	var dn, do, dp, dq, dr, ds, bh, bi, k, K, L, aC, ah, N, aD, aE int32
	var O, aF, P, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, dt, lc, ld int32
	var le, lf, lg, lh, li, lj, lk, ll, lm, ln, lo, bj, bk, Q, bl, bm int32
	var bn, bo, bp, bq, br, bs, bt, bu, bv, bw, lp, lq, lr, ls, lt, lu int32
	var lv, lw, lx, ly, lz, lA, lB, lC, lD, lE, lF, lG, lH, lI, lJ, lK int32
	var lL, lM, lN, lO, du, lP, lQ, dv, lR, lS, dw, lT, lU, dx, lV, lW int32
	var fb, dy, pR, pS, pT, dz, lX, lY, dA, lZ, l4, dB, l5, l6, dC, l7 int32
	var l8, l9, ca, cb int32
	var pU, pV float64
	_, _ = mr, pT
	fc = 0
	me = m.G0
	b = me - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fc
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fc
	dD = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = mf
	ma = *(*int64)(unsafe.Add(a, uint32(dD)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(dD)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = mb
	if l3 == 0 {
		goto aC
	}
	dE = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dE < 0 {
		goto y
	}
	if dE == 0 {
		goto aC
	}
	switch l2 {
	case 0:
		goto aD
	case 1:
		goto aE
	case 2:
		goto aF
	case 3:
		goto bQ
	default:
	}
bR:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	cc = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cc + 56552
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cc + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cc + 20997
	mp = m.G15
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	mr = m.Env.PyErr_Format(m, mq, cc+99579, b)
	a = m.M
n:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if dA == 0 {
		goto z
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < lZ {
		goto z
	}
	l4 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = l4
	if l4 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
z:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if dB == 0 {
		goto A
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < l5 {
		goto A
	}
	l6 = l5 + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = l6
	if l6 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
A:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if dC == 0 {
		goto B
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < l7 {
		goto B
	}
	l8 = l7 + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = l8
	if l8 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
B:
	l9 = m.G1
	Fn3334(m, l9+56538, 365, l9+2103)
	a = m.M
	ca = 0
	cb = b
o:
	m.G0 = cb + 128
	return ca
y:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if dz == 0 {
		goto n
	}
	lX = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < lX {
		goto n
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = lY
	if lY != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
	goto n
C:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = fb
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	dy = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dy + 56552
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dy + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dy + 20997
	pR = m.G15
	pS = *(*int32)(unsafe.Add(a, uint32(pR)))
	pT = m.Env.PyErr_Format(m, pS, dy+99579, b+32)
	a = m.M
	goto y
k:
	fr = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+100))
	C = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ms = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[3])))
	dN = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[4])))
	mt = *(*int32)(unsafe.Add(a, uint32(dN)+12))
	by = m.Env.X_PyDict_GetItem_KnownHash(m, ms, dN, mt)
	a = m.M
	if by == 0 {
		goto bS
	}
	fs = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < fs {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = fs + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = by
	bz = by
bU:
	fv = m.Env.PyObject_IsInstance(m, Y, bz)
	a = m.M
	if fv == -1 {
		goto aG
	}
	fw = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < fw {
		goto aH
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = fx
	if fx != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
aH:
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dP
	if fv != 0 {
		goto bV
	}
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dQ
	mx = m.G1
	my = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = my
	mz = m.G15
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	aR = Fn3320(m, mA, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aR
	fy = 419
	if aR == dQ {
		bh = dQ
		bi = fy
		goto l
	}
	cd = 0
	Fn3367(m, aR, cd, cd, cd)
	a = m.M
	fz = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fz {
		goto aI
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fA
	if fA != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	bh = cd
	bi = fy
l:
	k = 0
	K = k
	L = k
	aC = k
	ah = b
	N = k
	aD = k
	aE = k
	O = bh
	aF = bi
	P = k
	aG = k
	aH = k
	aI = k
	aJ = k
	aK = k
	aL = k
	aM = k
	aN = k
	aO = k
	aP = k
f:
	dt = *(*int32)(unsafe.Add(a, uint32(ah)+124))
	if dt == 0 {
		goto D
	}
	lc = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < lc {
		goto D
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = ld
	if ld != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
D:
	if K == 0 {
		goto E
	}
	le = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < le {
		goto E
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = lf
	if lf != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
E:
	if L == 0 {
		goto F
	}
	lg = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < lg {
		goto F
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = lh
	if lh != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
F:
	if N == 0 {
		goto G
	}
	li = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < li {
		goto G
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = lj
	if lj != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
G:
	if P == 0 {
		goto H
	}
	lk = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < lk {
		goto H
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ll
	if ll != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
H:
	if O == 0 {
		goto I
	}
	lm = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < lm {
		goto I
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ln
	if ln != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
I:
	lo = m.G1
	Fn3334(m, lo+56538, aF, lo+2103)
	a = m.M
	bj = 0
	bk = aC
	Q = ah
	bl = aD
	bm = aE
	bn = aG
	bo = aH
	bp = aI
	bq = aJ
	br = aK
	bs = aL
	bt = aM
	bu = aN
	bv = aO
	bw = aP
aJ:
	if bl == 0 {
		goto J
	}
	lp = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < lp {
		goto J
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = lq
	if lq != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
J:
	if bw == 0 {
		goto K
	}
	lr = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < lr {
		goto K
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = ls
	if ls != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
K:
	if bv == 0 {
		goto L
	}
	lt = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < lt {
		goto L
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = lu
	if lu != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
L:
	if bu == 0 {
		goto M
	}
	lv = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < lv {
		goto M
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = lw
	if lw != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
M:
	if bm == 0 {
		goto N
	}
	lx = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < lx {
		goto N
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = ly
	if ly != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
N:
	if bk == 0 {
		goto O
	}
	lz = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < lz {
		goto O
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = lA
	if lA != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
O:
	if bt == 0 {
		goto P
	}
	lB = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < lB {
		goto P
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = lC
	if lC != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
P:
	if bs == 0 {
		goto Q
	}
	lD = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < lD {
		goto Q
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = lE
	if lE != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
Q:
	if br == 0 {
		goto R
	}
	lF = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < lF {
		goto R
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = lG
	if lG != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
R:
	if bq == 0 {
		goto S
	}
	lH = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < lH {
		goto S
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = lI
	if lI != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
S:
	if bp == 0 {
		goto T
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < lJ {
		goto T
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = lK
	if lK != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
T:
	if bo == 0 {
		goto U
	}
	lL = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < lL {
		goto U
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = lM
	if lM != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
U:
	if bn == 0 {
		goto V
	}
	lN = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < lN {
		goto V
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = lO
	if lO != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
V:
	du = *(*int32)(unsafe.Add(a, uint32(Q)+96))
	if du == 0 {
		goto W
	}
	lP = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < lP {
		goto W
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = lQ
	if lQ != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
W:
	dv = *(*int32)(unsafe.Add(a, uint32(Q)+100))
	if dv == 0 {
		goto X
	}
	lR = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < lR {
		goto X
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = lS
	if lS != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
X:
	dw = *(*int32)(unsafe.Add(a, uint32(Q)+104))
	if dw == 0 {
		goto Y
	}
	lT = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < lT {
		goto Y
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = lU
	if lU != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
Y:
	dx = *(*int32)(unsafe.Add(a, uint32(Q)+108))
	if dx == 0 {
		ca = bj
		cb = Q
		goto o
	}
	lV = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < lV {
		ca = bj
		cb = Q
		goto o
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = lW
	if lW != 0 {
		ca = bj
		cb = Q
		goto o
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
	ca = bj
	cb = Q
	goto o
aC:
	if l2 != 3 {
		goto bR
	}
	dK = *(*int32)(unsafe.Add(a, uint32(l1)))
	fm = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < fm {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = fm + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < fn {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(dL))) = fn + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fo = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < fo {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = fo + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dM
	mn = m.G5
	fp = *(*int32)(unsafe.Add(a, uint32(mn)))
	if 1073741823 < fp {
		goto bZ
	}
	mo = m.G5
	*(*int32)(unsafe.Add(a, uint32(mo))) = fp + 1
bZ:
	fq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fq
	aQ = fq
	goto k
aD:
	mg = m.G1
	fi = 0
	mh = Fn3419(m, l3, l1+l2<<2, b+64, b+96, l2, dE, mg+56552, fi)
	a = m.M
	if mh < fi {
		goto y
	}
	fj = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if fj != 0 {
		bx = fj
		goto b0
	}
	mi = m.G5
	fk = *(*int32)(unsafe.Add(a, uint32(mi)))
	if 1073741823 < fk {
		goto b1
	}
	mj = m.G5
	*(*int32)(unsafe.Add(a, uint32(mj))) = fk + 1
b1:
	fl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fl
	bx = fl
b0:
	if 2 < uint32(l2) {
		aQ = bx
		goto k
	}
	mk = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if mk != 0 {
		goto b2
	}
	fb = l2
	goto C
aE:
	dH = *(*int32)(unsafe.Add(a, uint32(l1)))
	fh = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < fh {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = fh + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dH
	goto aD
aF:
	dG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < fg {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(dG))) = fg + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dG
	goto aE
bQ:
	dF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ff = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < ff {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(dF))) = ff + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dF
	goto aF
b2:
	dI = l2 + 1
	if dI == 3 {
		aQ = bx
		goto k
	}
	ml = *(*int32)(unsafe.Add(a, uint32(b+96+dI<<2)))
	if ml == 0 {
		fb = dI
		goto C
	}
	dJ = l2 + 2
	if dJ == 3 {
		aQ = bx
		goto k
	}
	mm = *(*int32)(unsafe.Add(a, uint32(b+96+dJ<<2)))
	if mm == 0 {
		fb = dJ
		goto C
	}
	aQ = bx
	goto k
bV:
	dR = 421
	fB = m.Env.PyObject_Size(m, Y)
	a = m.M
	if fB == -1 {
		bh = dP
		bi = dR
		goto l
	}
	ce = m.Env.PyLong_FromSsize_t(m, fB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ce
	if ce == 0 {
		bh = dP
		bi = dR
		goto l
	}
	mB = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	mC = m.G12
	if mB == mC {
		c = ce
		goto b6
	}
	g = 0
	mD = Fn3486(m, b+124)
	a = m.M
	if mD < g {
		K = g
		L = g
		aC = g
		ah = b
		N = g
		aD = g
		aE = g
		O = g
		aF = dR
		P = g
		aG = g
		aH = g
		aI = g
		aJ = g
		aK = g
		aL = g
		aM = g
		aN = g
		aO = g
		aP = g
		goto f
	}
	mE = *(*int32)(unsafe.Add(a, uint32(b)+124))
	c = mE
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	mF = m.G5
	if aQ == mF {
		goto b7
	}
	fC = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[3])))
	dS = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[6])))
	mH = *(*int32)(unsafe.Add(a, uint32(dS)+12))
	bA = m.Env.X_PyDict_GetItem_KnownHash(m, mG, dS, mH)
	a = m.M
	if bA == 0 {
		goto b8
	}
	fD = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < fD {
		R = bA
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = fD + 1
	R = bA
aK:
	mL = *(*int32)(unsafe.Add(a, uint32(R)+4))
	mM = m.G23
	if mL == mM {
		goto b9
	}
	bB = R
	aS = 0
	fK = -2147483647
	fL = b + 68
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aS
	mN = Fn3320(m, bB, fL, fK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = mN
	if aS == 0 {
		goto Z
	}
	fM = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fM {
		goto Z
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fN
	if fN != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
Z:
	fO = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < fO {
		goto aL
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = fP
	if fP != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
aL:
	dV = 0
	fQ = 423
	A = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if A == dV {
		dc = dV
		dd = fQ
		goto p
	}
	mO = *(*int32)(unsafe.Add(a, uint32(A)+4))
	mP = m.G31
	if mO != mP {
		goto aM
	}
	mQ = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, A)
	a = m.M
	if mQ == 0 {
		goto aM
	}
	fR = *(*int32)(unsafe.Add(a, uint32(A)))
	if fR <= 1073741823 {
		goto cb
	}
	o = A
aa:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cg
	fV = 424
	fW = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if fW == -1 {
		aA = cg
		aB = fV
		goto g
	}
	S = m.Env.PyLong_FromSsize_t(m, fW)
	a = m.M
	if S == 0 {
		aA = cg
		aB = fV
		goto g
	}
	mS = m.G5
	if S != mS {
		goto cc
	}
	mT = m.G5
	if c == mT {
		goto ab
	}
	aq = 0
h:
	j0 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < j0 {
		goto aN
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = j1
	if j1 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aN:
	if aq != 0 {
		goto cd
	}
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cU
	o4 = m.G1
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o5
	o6 = m.G26
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	b5 = Fn3320(m, o7, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cU
	cV = 425
	if b5 == cU {
		aA = cU
		aB = cV
		goto g
	}
	a8 = 0
	Fn3367(m, b5, a8, a8, a8)
	a = m.M
	j2 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < j2 {
		aA = a8
		aB = cV
		goto g
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = j3
	if j3 != 0 {
		aA = a8
		aB = cV
		goto g
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
	aA = a8
	aB = cV
g:
	p = 0
	K = p
	L = p
	aC = p
	ah = b
	N = p
	aD = c
	aE = p
	O = aA
	aF = aB
	P = p
	aG = p
	aH = p
	aI = p
	aJ = p
	aK = p
	aL = p
	aM = p
	aN = p
	aO = p
	aP = o
	goto f
aG:
	bh = 0
	bi = 418
	goto l
bS:
	ft = m.Env.PyErr_Occurred(m)
	a = m.M
	if ft == 0 {
		goto aO
	}
	mu = m.G18
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	mw = m.Env.PyErr_GivenExceptionMatches(m, ft, mv)
	a = m.M
	if mw != 0 {
		goto ce
	}
	fu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fu
	bh = fu
	bi = 418
	goto l
aO:
	dO = Fn3337(m, dN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dO
	if dO == 0 {
		goto aG
	}
	bz = dO
	goto bU
ce:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aO
q:
	ds = 0
	K = de
	L = df
	aC = dg
	ah = b
	N = dh
	aD = c
	aE = ds
	O = di
	aF = dj
	P = dk
	aG = dl
	aH = dm
	aI = dn
	aJ = do
	aK = dp
	aL = dq
	aM = dr
	aN = ds
	aO = ds
	aP = ds
	goto f
p:
	z = 0
	de = z
	df = z
	dg = z
	dh = z
	di = dc
	dj = dd
	dk = z
	dl = z
	dm = z
	dn = z
	do = z
	dp = z
	dq = z
	dr = z
	goto q
aP:
	dc = 0
	dd = 423
	goto p
aQ:
	ae = 0
	de = ae
	df = jV
	dg = d
	dh = jW
	di = jX
	dj = jY
	dk = jZ
	dl = ae
	dm = ae
	dn = ae
	do = ae
	dp = ae
	dq = ae
	dr = ae
	goto q
c:
	eU = 0
	jV = eU
	jW = eU
	jX = ao
	jY = ap
	jZ = eU
	goto aQ
aR:
	a7 = 0
	de = a7
	df = jQ
	dg = d
	dh = jR
	di = jS
	dj = jT
	dk = jU
	dl = a7
	dm = a7
	dn = a7
	do = a7
	dp = a7
	dq = h
	dr = T
	goto q
aS:
	jQ = 0
	jR = jM
	jS = jN
	jT = jO
	jU = jP
	goto aR
i:
	jM = 0
	jN = a4
	jO = a5
	jP = a6
	goto aS
aT:
	a4 = d3
	a5 = 440
	a6 = 0
	goto i
aU:
	a4 = 0
	a5 = 440
	a6 = x
	goto i
r:
	ec = 0
	hf = Fn3488(m, c, aY)
	a = m.M
	if ec <= hf {
		goto cf
	}
	eK = ec
	eL = 441
aV:
	a3 = 0
	eM = a3
	eN = a3
	eO = a3
	eP = eK
	eQ = eL
	eR = a3
	eS = a3
	eT = a3
aW:
	jB = 0
	jC = eM
	jD = eN
	jE = eO
	jF = eP
	jG = eQ
	jH = eR
	jI = eS
	jJ = eT
	jK = jB
	jL = jB
cg:
	cJ = jC
	cK = jD
	cL = jE
	cM = jF
	cN = jG
	cO = jH
	cP = jI
	cQ = jJ
	cR = jK
	cS = jL
	cT = 0
ac:
	de = cJ
	df = cK
	dg = d
	dh = cL
	di = cM
	dj = cN
	dk = cO
	dl = cP
	dm = cQ
	dn = cR
	do = cS
	dp = cT
	dq = aY
	dr = T
	goto q
ad:
	nC = *(*int32)(unsafe.Add(a, uint32(D)+4))
	nD = m.G23
	if nC == nD {
		goto ch
	}
	gE = 0
	gF = b + 68
	gG = -2147483646
	bH = D
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gE
	nE = m.G1
	nF = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = nF
	bI = Fn3320(m, bH, gF, gG)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if cl == 0 {
		goto ae
	}
	gH = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < gH {
		goto ae
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = gI
	if gI != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	gJ = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gJ {
		goto aX
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = gK
	if gK != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aX:
	gL = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gL {
		goto aY
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = gM
	if gM != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
aY:
	cm = 440
	if bI != 0 {
		goto cj
	}
	a4 = 0
	a5 = cm
	a6 = x
	goto i
ck:
	nA = *(*int32)(unsafe.Add(a, uint32(S)+12))
	nB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aq = base.B2i32(nA-nB == 0)
	goto h
b7:
	mX = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[9])))
	mY = *(*int32)(unsafe.Add(a, uint32(C)+4))
	f7 = *(*int32)(unsafe.Add(a, uint32(mY)+72))
	if f7 == 0 {
		goto cl
	}
	mZ = m.T0[f7].(func(*base.Module, int32, int32) int32)(m, C, f6)
	a = m.M
	d = mZ
cm:
	if d != 0 {
		goto cn
	}
	dc = 0
	dd = 434
	goto p
b8:
	fE = m.Env.PyErr_Occurred(m)
	a = m.M
	if fE == 0 {
		goto co
	}
	mI = m.G18
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	mK = m.Env.PyErr_GivenExceptionMatches(m, fE, mJ)
	a = m.M
	if mK == 0 {
		goto aP
	}
	m.Env.PyErr_Clear(m)
	a = m.M
co:
	fF = Fn3337(m, dS)
	a = m.M
	if fF == 0 {
		goto aP
	}
	R = fF
	goto aK
b9:
	dT = *(*int32)(unsafe.Add(a, uint32(R)+8))
	dU = *(*int32)(unsafe.Add(a, uint32(R)+12))
	fG = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < fG {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = fG + 1
cp:
	fH = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < fH {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(dT))) = fH + 1
cq:
	fI = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fI {
		goto aZ
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fJ
	if fJ != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aZ:
	bB = dT
	aS = dU
	fK = 2
	fL = b + 64
	goto ca
a0:
	if 1073741823 < dW {
		o = cf
		goto aa
	}
	fU = dW + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fU
	if fU != 0 {
		o = cf
		goto aa
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	o = cf
	goto aa
aM:
	fT = m.Env.PySequence_List(m, A)
	a = m.M
	if fT == 0 {
		dc = dV
		dd = fQ
		goto p
	}
	mR = *(*int32)(unsafe.Add(a, uint32(A)))
	dW = mR
	cf = fT
	goto a0
cb:
	fS = fR + 1
	*(*int32)(unsafe.Add(a, uint32(A))) = fS
	dW = fS
	cf = A
	goto a0
ab:
	aq = 1
	goto h
cc:
	fX = 0
	mU = m.G5
	if c == mU {
		aq = fX
		goto h
	}
	if S == c {
		goto ab
	}
	ch = *(*int32)(unsafe.Add(a, uint32(S)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ch != dX {
		goto cr
	}
	bC = int32(uint32(ch) >> 3)
cs:
	if bC == 0 {
		goto ab
	}
	if bC == 1 {
		goto ck
	}
	f3 = bC<<2 + 8
	dY = bC
	dZ = S + f3
	d0 = c + f3
ct:
	mV = *(*int32)(unsafe.Add(a, uint32(dZ)))
	mW = *(*int32)(unsafe.Add(a, uint32(d0)))
	f4 = mV - mW
	if uint32(dY) < 2 {
		goto cu
	}
	f5 = -4
	if f4 == 0 {
		dY = dY + -1
		dZ = dZ + f5
		d0 = d0 + f5
		goto ct
	}
cu:
	aq = base.B2i32(f4 == 0)
	goto h
cr:
	fY = 3
	fZ = ch & fY
	if fZ != dX&fY {
		aq = fX
		goto h
	}
	f0 = 0
	f1 = 3
	f2 = int32(uint32(ch) >> (uint(f1) % 32))
	if base.B2i32(f2-int32(uint32(dX)>>(uint(f1)%32)) != f0)&base.B2i32(fZ != 1) != 0 {
		aq = f0
		goto h
	}
	bC = f2
	goto cs
cl:
	m0 = m.Env.PyObject_GetAttr(m, C, f6)
	a = m.M
	d = m0
	goto cm
cn:
	f8 = 0
	f9 = 435
	m1 = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[10])))
	ga = Fn3488(m, m2, j)
	a = m.M
	if ga < f8 {
		ao = f8
		ap = f9
		goto c
	}
	if ga == 0 {
		goto cv
	}
	ci = 0
	gb = Fn3468(m, j, c)
	a = m.M
	if gb < ci {
		ao = ci
		ap = f9
		goto c
	}
	if gb != 0 {
		goto cw
	}
cv:
	d1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d1
	m3 = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = m4
	cj = 436
	m5 = m.G26
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	bD = Fn3320(m, m6, b+68, -2147483647)
	a = m.M
	if bD == d1 {
		ao = d1
		ap = cj
		goto c
	}
	aT = 0
	Fn3367(m, bD, aT, aT, aT)
	a = m.M
	gc = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gc {
		ao = aT
		ap = cj
		goto c
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = gd
	if gd != 0 {
		ao = aT
		ap = cj
		goto c
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	ao = aT
	ap = cj
	goto c
cw:
	ge = 437
	ai = m.Env.PyList_New(m, int32(1))
	a = m.M
	if ai == 0 {
		ao = ci
		ap = ge
		goto c
	}
	m7 = m.G5
	gf = *(*int32)(unsafe.Add(a, uint32(m7)))
	if 1073741823 < gf {
		goto cx
	}
	m8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(m8))) = gf + 1
cx:
	m9 = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	na = m.G5
	*(*int32)(unsafe.Add(a, uint32(m9))) = na
	T = m.Env.PyNumber_InPlaceMultiply(m, ai, j)
	a = m.M
	if T == 0 {
		gg = 0
		jV = ai
		jW = gg
		jX = ci
		jY = ge
		jZ = gg
		goto aQ
	}
	gh = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gh {
		goto a1
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gi
	if gi != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
a1:
	nb = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[12])))
	gj = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < gj {
		h = d2
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(d2))) = gj + 1
	nc = m.G1
	nd = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[12])))
	h = nd
cy:
	d3 = 0
	ne = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[13])))
	gk = Fn3466(m, j, nf)
	a = m.M
	if !(d3 <= gk) {
		a4 = d3
		a5 = 439
		a6 = 0
		goto i
	}
	if gk == 0 {
		aY = h
		goto r
	}
	gl = m.G1
	ng = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[3])))
	d4 = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[14])))
	nh = *(*int32)(unsafe.Add(a, uint32(d4)+12))
	bE = m.Env.X_PyDict_GetItem_KnownHash(m, ng, d4, nh)
	a = m.M
	if bE == 0 {
		goto cz
	}
	gm = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < gm {
		x = bE
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = gm + 1
	x = bE
a2:
	gq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gq
	gr = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[3])))
	d5 = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[15])))
	nm = *(*int32)(unsafe.Add(a, uint32(d5)+12))
	bF = m.Env.X_PyDict_GetItem_KnownHash(m, nl, d5, nm)
	a = m.M
	if bF == gq {
		goto cA
	}
	gs = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < gs {
		D = bF
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = gs + 1
	D = bF
a3:
	gv = *(*int32)(unsafe.Add(a, uint32(j)+4))
	nq = m.G12
	nr = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[16])))
	if gv != nq {
		goto cB
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if d6&1 == 0 {
		goto cC
	}
	gx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gx {
		aU = j
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = gx + 1
	aU = j
	goto ad
cz:
	gn = m.Env.PyErr_Occurred(m)
	a = m.M
	if gn == 0 {
		goto cD
	}
	ni = m.G18
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	nk = m.Env.PyErr_GivenExceptionMatches(m, gn, nj)
	a = m.M
	if nk == 0 {
		goto aT
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cD:
	gp = Fn3337(m, d4)
	a = m.M
	if gp == 0 {
		goto aT
	}
	x = gp
	goto a2
cA:
	gt = m.Env.PyErr_Occurred(m)
	a = m.M
	if gt == 0 {
		goto cE
	}
	nn = m.G18
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	np = m.Env.PyErr_GivenExceptionMatches(m, gt, no)
	a = m.M
	if np == 0 {
		goto aU
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cE:
	gu = Fn3337(m, d5)
	a = m.M
	if gu == 0 {
		goto aU
	}
	D = gu
	goto a3
s:
	if bG != 0 {
		aU = bG
		goto ad
	}
	jM = 0
	jN = D
	jO = 440
	jP = x
	goto aS
cB:
	nx = m.G34
	if gv != nx {
		goto cF
	}
	pU = *(*float64)(unsafe.Add(a, uint32(j)+8))
	ny = m.Env.PyFloat_FromDouble(m, base.F64_mul(pU, float64(3)))
	a = m.M
	bG = ny
	goto s
cC:
	if d6&-8 != 8 {
		goto cG
	}
	gy = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if d6&2 != 0 {
		goto cH
	}
	gz = gy
cI:
	ns = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(gz)*3)
	a = m.M
	bG = ns
	goto s
cG:
	nt = m.G12
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+48))
	nv = *(*int32)(unsafe.Add(a, uint32(nu)+8))
	nw = m.T0[nv].(func(*base.Module, int32, int32) int32)(m, j, gw)
	a = m.M
	bG = nw
	goto s
cH:
	gz = 0 - gy
	goto cI
cF:
	nz = m.Env.PyNumber_Multiply(m, j, gw)
	a = m.M
	bG = nz
	goto s
ch:
	ck = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ck
	d7 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	gA = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < gA {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = gA + 1
cJ:
	gB = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < gB {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(d7))) = gB + 1
cK:
	gC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gC {
		goto a4
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gD
	if gD != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
a4:
	gE = ck
	gF = b + 64
	gG = 3
	bH = d7
	goto ci
cj:
	nG = *(*int32)(unsafe.Add(a, uint32(x)+4))
	nH = m.G23
	if nG == nH {
		goto cL
	}
	aV = 0
	gR = b + 68
	gS = -2147483647
	bJ = x
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aV
	aW = Fn3320(m, bJ, gR, gS)
	a = m.M
	if aV == 0 {
		goto af
	}
	gT = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < gT {
		goto af
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = gU
	if gU != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
af:
	gV = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < gV {
		goto a5
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = gW
	if gW != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
a5:
	gX = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < gX {
		goto a6
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = gY
	if gY != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
a6:
	ea = 0
	if aW != 0 {
		goto cN
	}
	a4 = ea
	a5 = cm
	a6 = 0
	goto i
cL:
	d8 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	gN = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < gN {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = gN + 1
cO:
	gO = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < gO {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(d8))) = gO + 1
cP:
	gP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gP {
		goto a7
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gQ
	if gQ != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
a7:
	aV = d9
	gR = b + 64
	gS = 2
	bJ = d8
	goto cM
cN:
	nI = m.G1
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[8])))
	nK = m.G5
	l = m.Env.PyNumber_Power(m, nJ, aW, nK)
	a = m.M
	if l == 0 {
		gZ = 0
		jQ = aW
		jR = gZ
		jS = ea
		jT = cm
		jU = gZ
		goto aR
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < g0 {
		goto a8
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = g1
	if g1 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
a8:
	nL = m.G5
	if h == nL {
		goto cQ
	}
	nM = *(*int32)(unsafe.Add(a, uint32(l)+4))
	nN = m.G12
	if nM != nN {
		goto ag
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 15 < uint32(g2) {
		goto cR
	}
	nO = *(*int32)(unsafe.Add(a, uint32(h)+12))
	g3 = nO * (1 - g2&3)
	if g3 != 0 {
		goto cS
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if g4 <= 1073741823 {
		goto cT
	}
	aX = l
ah:
	hd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < hd {
		aY = aX
		goto r
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = he
	if he != 0 {
		aY = aX
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	aY = aX
	goto r
a9:
	if 1073741823 < eb {
		aX = cn
		goto ah
	}
	hc = eb + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hc
	if hc != 0 {
		aX = cn
		goto ah
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	aX = cn
	goto ah
b:
	if U == 0 {
		a4 = ea
		a5 = cm
		a6 = l
		goto i
	}
	nX = *(*int32)(unsafe.Add(a, uint32(l)))
	eb = nX
	cn = U
	goto a9
cQ:
	nV = m.G5
	nW = m.Env.PyNumber_InPlaceAdd(m, nV, l)
	a = m.M
	U = nW
	goto b
ag:
	nU = Fn3437(m, h, l, 1)
	a = m.M
	U = nU
	goto b
ba:
	nS = m.G12
	ha = *(*int32)(unsafe.Add(a, uint32(nS)+48))
	if ha == 0 {
		goto ag
	}
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	if hb == 0 {
		goto ag
	}
	nT = m.T0[hb].(func(*base.Module, int32, int32) int32)(m, h, l)
	a = m.M
	U = nT
	goto b
cR:
	nR = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if nR&1 == 0 {
		goto ba
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < g9 {
		U = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = g9 + 1
	U = h
	goto b
cS:
	g6 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if 15 < uint32(g6) {
		goto ba
	}
	nP = *(*int32)(unsafe.Add(a, uint32(l)+12))
	g7 = nP * (1 - g6&3)
	if g7 != 0 {
		goto cU
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < g8 {
		U = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = g8 + 1
	U = h
	goto b
cT:
	g5 = g4 + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = g5
	eb = g5
	cn = l
	goto a9
cU:
	nQ = m.Env.PyLong_FromSsize_t(m, g7+g3)
	a = m.M
	U = nQ
	goto b
cf:
	if hf == 0 {
		goto cV
	}
	n = m.Env.PySequence_List(m, Y)
	a = m.M
	if n != 0 {
		goto cW
	}
	eK = ec
	eL = 444
	goto aV
bb:
	b4 = 0
	cJ = b4
	cK = jy
	cL = jz
	cM = hg
	cN = hh
	cO = jA
	cP = b4
	cQ = b4
	cR = b4
	cS = b4
	cT = n
	goto ac
bc:
	jy = aZ
	jz = 0
	jA = jx
	goto bb
t:
	jw = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < jw {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = jw + 1
cX:
	eJ = 0
	bj = T
	bk = d
	Q = b
	bl = c
	bm = 0
	bn = cF
	bo = cE
	bp = cG
	bq = cH
	br = cI
	bs = aY
	bt = T
	bu = eJ
	bv = eJ
	bw = eJ
	goto aJ
bd:
	cE = js
	cF = jr
	cG = jt
	cH = ju
	cI = jv
	goto t
be:
	m.Env.X_Py_Dealloc(m, jl)
	a = m.M
	jr = jm
	js = jn
	jt = jo
	ju = jp
	jv = jq
	goto bd
bf:
	ji = *(*int32)(unsafe.Add(a, uint32(E)))
	if ji <= 1073741823 {
		goto cY
	}
	jj = 0
	cE = jj
	cF = jj
	cG = b2
	cH = b3
	cI = n
	goto t
cZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bf
u:
	eI = 0
	cJ = eI
	cK = cx
	cL = cy
	cM = cz
	cN = cA
	cO = E
	cP = eI
	cQ = eI
	cR = cB
	cS = cC
	cT = n
	goto ac
bg:
	cx = 0
	cy = jd
	cz = je
	cA = jf
	cB = jg
	cC = jh
	goto u
ai:
	jd = 0
	je = eE
	jf = eF
	jg = eG
	jh = eH
	goto bg
bh:
	jc = m.Env.PyErr_Occurred(m)
	a = m.M
	if jc == 0 {
		goto bf
	}
	o1 = m.G27
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)))
	o3 = Fn3356(m, jc, o2)
	a = m.M
	if o3 != 0 {
		goto cZ
	}
	eE = 0
	eF = hh
	eG = b2
	eH = b3
	goto ai
cV:
	em = 0
	u = m.Env.PySet_New(m, em)
	a = m.M
	if u != 0 {
		goto c0
	}
	eK = em
	eL = 450
	goto aV
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	hg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hg
	hh = 445
	nY = m.G49
	aZ = Fn3320(m, nY, b+68, -2147483647)
	a = m.M
	if aZ == 0 {
		ed = 0
		jy = ed
		jz = ed
		jA = ed
		goto bb
	}
	E = m.Env.PyObject_GetIter(m, aZ)
	a = m.M
	if E == 0 {
		jx = 0
		goto bc
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(nZ)+112))
	if ee == 0 {
		jx = E
		goto bc
	}
	hi = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < hi {
		goto bi
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = hj
	if hj != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bi:
	hk = m.T0[ee].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	if hk == 0 {
		hl = 0
		b2 = hl
		b3 = hl
		goto bh
	}
	hm = 0
	ef = hk
	eg = hm
	eh = hm
	e = ef
	a0 = eg
	bK = eh
c1:
	if bK == 0 {
		goto aj
	}
	hn = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < hn {
		goto aj
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = ho
	if ho != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
aj:
	hp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hp {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = hp + 1
c2:
	n0 = m.G5
	if c == n0 {
		goto c3
	}
	n1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	n2 = m.G12
	if n1 != n2 {
		goto ak
	}
	hq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(hq) {
		goto c4
	}
	hr = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(hr) {
		goto bj
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	hs = n3 * (1 - hr&3)
	if hs != 0 {
		goto c5
	}
	ht = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ht {
		y = c
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ht + 1
	y = c
d:
	if y != 0 {
		goto c6
	}
	hI = d
	hJ = 0
	hK = 446
c7:
	cq = 0
	cJ = cq
	cK = cq
	cL = hI
	cM = hJ
	cN = hK
	cO = E
	cP = cq
	cQ = cq
	cR = a0
	cS = e
	cT = n
	goto ac
c3:
	oa = m.G5
	ob = m.Env.PyNumber_Subtract(m, oa, e)
	a = m.M
	y = ob
	goto d
ak:
	n9 = Fn3463(m, c, e)
	a = m.M
	y = n9
	goto d
bj:
	n7 = m.G12
	hv = *(*int32)(unsafe.Add(a, uint32(n7)+48))
	if hv == 0 {
		goto ak
	}
	hw = *(*int32)(unsafe.Add(a, uint32(hv)+4))
	if hw == 0 {
		goto ak
	}
	n8 = m.T0[hw].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	y = n8
	goto d
c4:
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if n6&1 == 0 {
		goto bj
	}
	hu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hu {
		y = c
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hu + 1
	y = c
	goto d
c5:
	n4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n5 = m.Env.PyLong_FromSsize_t(m, n4*(1-hq&3)-hs)
	a = m.M
	y = n5
	goto d
c8:
	if a0 == 0 {
		goto al
	}
	hL = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < hL {
		goto al
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = hM
	if hM != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
al:
	hN = *(*int32)(unsafe.Add(a, uint32(n)+4))
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+52))
	hP = *(*int32)(unsafe.Add(a, uint32(hN)+56))
	if hP == 0 {
		goto bk
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+4))
	if hQ == 0 {
		goto bk
	}
	oe = m.T0[hQ].(func(*base.Module, int32, int32) int32)(m, n, s)
	a = m.M
	aa = oe
bl:
	if aa != 0 {
		goto c9
	}
	eE = hH
	eF = 447
	eG = s
	eH = e
	goto ai
c6:
	oc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	od = m.G23
	if oc == od {
		goto da
	}
	aj = d
	Z = 0
	co = -2147483647
	cp = b + 68
am:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	s = Fn3320(m, aj, cp, co)
	a = m.M
	if Z == 0 {
		goto an
	}
	hB = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hB {
		goto an
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hC
	if hC != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
an:
	hD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hD {
		goto bm
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hE
	if hE != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bm:
	hF = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hF {
		goto bn
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hG
	if hG != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bn:
	hH = 0
	if s != 0 {
		goto c8
	}
	hI = 0
	hJ = hH
	hK = 446
	goto c7
da:
	bL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	hx = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hx {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = hx + 1
db:
	hy = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < hy {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = hy + 1
dc:
	ei = 2
	ej = b + 64
	hz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hz {
		aj = bL
		Z = bM
		co = ei
		cp = ej
		goto am
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hA
	if hA != 0 {
		aj = bL
		Z = bM
		co = ei
		cp = ej
		goto am
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aj = bL
	Z = bM
	co = ei
	cp = ej
	goto am
bk:
	if hO == 0 {
		goto dd
	}
	of = *(*int32)(unsafe.Add(a, uint32(hO)+12))
	if of != 0 {
		og = Fn3481(m, n, s)
		a = m.M
		aa = og
		goto bl
	}
dd:
	oh = Fn3482(m, n, s)
	a = m.M
	aa = oh
	goto bl
c9:
	hR = 0
	oi = m.Env.PyObject_SetItem(m, T, e, aa)
	a = m.M
	if !(hR <= oi) {
		cx = aa
		cy = 0
		cz = hR
		cA = 447
		cB = s
		cC = e
		goto u
	}
	hS = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hS {
		goto bo
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hT
	if hT != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bo:
	oj = m.G5
	if c == oj {
		goto de
	}
	ok = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ol = m.G12
	if ok != ol {
		goto ao
	}
	hU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(hU) {
		goto df
	}
	hV = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(hV) {
		goto bp
	}
	om = *(*int32)(unsafe.Add(a, uint32(e)+12))
	hW = om * (1 - hV&3)
	if hW != 0 {
		goto dg
	}
	hX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hX {
		f = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hX + 1
	f = c
e:
	ek = 0
	if f != 0 {
		goto dh
	}
	eE = ek
	eF = 448
	eG = s
	eH = e
	goto ai
de:
	ot = m.G5
	ou = m.Env.PyNumber_Subtract(m, ot, e)
	a = m.M
	f = ou
	goto e
ao:
	os = Fn3463(m, c, e)
	a = m.M
	f = os
	goto e
bp:
	oq = m.G12
	hZ = *(*int32)(unsafe.Add(a, uint32(oq)+48))
	if hZ == 0 {
		goto ao
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+4))
	if h0 == 0 {
		goto ao
	}
	or = m.T0[h0].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	f = or
	goto e
df:
	op = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if op&1 == 0 {
		goto bp
	}
	hY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hY {
		f = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hY + 1
	f = c
	goto e
dg:
	on = *(*int32)(unsafe.Add(a, uint32(c)+12))
	oo = m.Env.PyLong_FromSsize_t(m, on*(1-hU&3)-hW)
	a = m.M
	f = oo
	goto e
dh:
	h1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ov = m.G12
	ow = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[17])))
	if h1 != ov {
		goto di
	}
	el = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if el&1 == 0 {
		goto dj
	}
	ox = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	t = ox
m:
	if t != 0 {
		goto dk
	}
	cx = f
	cy = 0
	cz = ek
	cA = 448
	cB = s
	cC = e
	goto u
dl:
	h5 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if h3 != 0 {
		goto dm
	}
	h6 = h5
dn:
	oG = m.Env.PyLong_FromLong(m, h6+-1)
	a = m.M
	t = oG
	goto m
di:
	oD = m.G34
	if h1 != oD {
		goto do
	}
	pV = *(*float64)(unsafe.Add(a, uint32(f)+8))
	oE = m.Env.PyFloat_FromDouble(m, base.F64_add(pV, float64(-1)))
	a = m.M
	t = oE
	goto m
dj:
	h3 = el & 2
	h4 = int32(uint32(el) >> 3)
	if h4 == 1 {
		goto dl
	}
	if h4 != 2 {
		goto dp
	}
	mc = int64(*(*uint32)(unsafe.Add(a, uint32(f)+16)))
	md = int64(*(*uint32)(unsafe.Add(a, uint32(f)+12)))
	fd = mc<<30 | md
	if h3 != 0 {
		goto dq
	}
	fe = fd
dr:
	oy = m.Env.PyLong_FromLongLong(m, fe+-1)
	a = m.M
	t = oy
	goto m
dp:
	oz = m.G12
	oA = *(*int32)(unsafe.Add(a, uint32(oz)+48))
	oB = *(*int32)(unsafe.Add(a, uint32(oA)+4))
	oC = m.T0[oB].(func(*base.Module, int32, int32) int32)(m, f, h2)
	a = m.M
	t = oC
	goto m
dq:
	fe = 0 - fd
	goto dr
do:
	oF = m.Env.PyNumber_Subtract(m, f, h2)
	a = m.M
	t = oF
	goto m
dm:
	h6 = 0 - h5
	goto dn
dk:
	h7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < h7 {
		goto bq
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = h8
	if h8 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bq:
	h9 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ia = *(*int32)(unsafe.Add(a, uint32(h9)+52))
	ib = *(*int32)(unsafe.Add(a, uint32(h9)+56))
	if ib == 0 {
		goto br
	}
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+4))
	if ic == 0 {
		goto br
	}
	oH = m.T0[ic].(func(*base.Module, int32, int32) int32)(m, n, t)
	a = m.M
	ab = oH
bs:
	if ab != 0 {
		goto ds
	}
	jd = t
	je = ek
	jf = 448
	jg = s
	jh = e
	goto bg
br:
	if ia == 0 {
		goto dt
	}
	oI = *(*int32)(unsafe.Add(a, uint32(ia)+12))
	if oI != 0 {
		oJ = Fn3481(m, n, t)
		a = m.M
		ab = oJ
		goto bs
	}
dt:
	oK = Fn3482(m, n, t)
	a = m.M
	ab = oK
	goto bs
ds:
	id = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < id {
		goto bt
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ie
	if ie != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bt:
	ig = 0
	oL = m.Env.PyObject_SetItem(m, n, s, ab)
	a = m.M
	if !(ig <= oL) {
		cx = ab
		cy = 0
		cz = ig
		cA = 448
		cB = s
		cC = e
		goto u
	}
	ih = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ih {
		goto bu
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ii
	if ii != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bu:
	ij = m.T0[ee].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	if ij == 0 {
		b2 = s
		b3 = e
		goto bh
	}
	ef = ij
	eg = s
	eh = e
	e = ef
	a0 = eg
	bK = eh
	goto c1
c0:
	oM = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[18])))
	oN = *(*int32)(unsafe.Add(a, uint32(u)+4))
	il = *(*int32)(unsafe.Add(a, uint32(oN)+72))
	if il == 0 {
		goto du
	}
	oO = m.T0[il].(func(*base.Module, int32, int32) int32)(m, u, ik)
	a = m.M
	ak = oO
dv:
	if ak != 0 {
		goto dw
	}
	bN = 0
	eM = bN
	eN = bN
	eO = bN
	eP = em
	eQ = 451
	eR = bN
	eS = bN
	eT = u
	goto aW
du:
	oP = m.Env.PyObject_GetAttr(m, u, ik)
	a = m.M
	ak = oP
	goto dv
dw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	im = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = im
	in = 452
	oQ = m.G49
	al = Fn3320(m, oQ, b+68, -2147483647)
	a = m.M
	if al != 0 {
		goto dx
	}
	io = 0
dy:
	ip = 0
	iq = ip
	ir = ip
	is = io
dz:
	eM = 0
	eN = iq
	eO = ir
	eP = im
	eQ = in
	eR = is
	eS = ak
	eT = u
	goto aW
dA:
	it = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < it {
		goto bv
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = iu
	if iu != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
bv:
	iv = m.T0[en].(func(*base.Module, int32) int32)(m, V)
	a = m.M
	if iv != 0 {
		goto dB
	}
	iw = 0
	bW = iw
	bX = iw
dC:
	i7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i7 == 0 {
		goto bw
	}
	oY = m.G27
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)))
	o0 = Fn3356(m, i7, oZ)
	a = m.M
	if o0 != 0 {
		goto dD
	}
	bY = 0
	bZ = in
	b0 = bW
	b1 = bX
v:
	ez = bY
	eA = bZ
	eB = 0
	eC = b0
	eD = b1
bx:
	i8 = 0
	jC = i8
	jD = V
	jE = i8
	jF = ez
	jG = eA
	jH = eB
	jI = ak
	jJ = u
	jK = eC
	jL = eD
	goto cg
dE:
	oR = *(*int32)(unsafe.Add(a, uint32(V)+4))
	en = *(*int32)(unsafe.Add(a, uint32(oR)+112))
	if en != 0 {
		goto dA
	}
	iq = V
	ir = 0
	is = al
	goto dz
dx:
	V = m.Env.PyObject_GetIter(m, al)
	a = m.M
	if V != 0 {
		goto dE
	}
	io = al
	goto dy
bw:
	i9 = *(*int32)(unsafe.Add(a, uint32(V)))
	if i9 <= 1073741823 {
		goto dF
	}
	jr = ak
	js = u
	jt = bW
	ju = bX
	jv = 0
	goto bd
dD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bw
dB:
	ix = b + 68
	iy = 0
	eo = iv
	ep = iy
	eq = iy
	F = eo
	a1 = ep
	bO = eq
dG:
	if bO == 0 {
		goto ap
	}
	iz = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < iz {
		goto ap
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = iA
	if iA != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
ap:
	iB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iB {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = iB + 1
dH:
	oS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	oT = m.G23
	if oS == oT {
		goto dI
	}
	am = d
	ac = 0
	cr = -2147483647
	cs = ix
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	iG = Fn3320(m, am, cs, cr)
	a = m.M
	if ac == 0 {
		goto ar
	}
	iH = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < iH {
		goto ar
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = iI
	if iI != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ar:
	iJ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < iJ {
		goto by
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = iK
	if iK != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
by:
	et = 0
	if iG != 0 {
		goto dJ
	}
	bY = et
	bZ = 453
	b0 = a1
	b1 = F
	goto v
dI:
	bP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	iC = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < iC {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = iC + 1
dK:
	iD = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < iD {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = iD + 1
dL:
	er = 2
	es = b + 64
	iE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iE {
		am = bP
		ac = bQ
		cr = er
		cs = es
		goto aq
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = iF
	if iF != 0 {
		am = bP
		ac = bQ
		cr = er
		cs = es
		goto aq
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	am = bP
	ac = bQ
	cr = er
	cs = es
	goto aq
dJ:
	if a1 == 0 {
		goto as
	}
	iL = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < iL {
		goto as
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = iM
	if iM != 0 {
		goto as
	}
	iN = 0
dM:
	bR = iN
	bS = iG
	bT = a1
	eu = bR
	i = bS
	ct = bT
bz:
	switch eu {
	case 0:
		goto dN
	default:
	}
	iO = m.Env.PySet_Contains(m, u, i)
	a = m.M
	if -1 < iO {
		iR = iO
		goto bA
	}
	iP = 0
	iQ = Fn3489(m, u, i)
	a = m.M
	if iP <= iQ {
		iR = iQ
		goto bA
	}
	ez = 0
	eA = 454
	eB = iP
	eC = i
	eD = F
	goto bx
as:
	iN = 1
	goto dM
dO:
	bR = 0
	bS = cw
	bT = i
	eu = bR
	i = bS
	ct = bT
	goto bz
dP:
	oW = m.Env.PySet_Add(m, u, i)
	a = m.M
	if oW != -1 {
		goto dQ
	}
	bY = et
	bZ = 456
	b0 = i
	b1 = F
	goto v
at:
	bR = 1
	bS = ex
	bT = ey
	eu = bR
	i = bS
	ct = bT
	goto bz
dN:
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
	ex = i
	ey = ct
	goto at
bA:
	if iR != 1 {
		goto dP
	}
	iS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iS {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = iS + 1
dR:
	oU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	oV = m.G23
	if oU == oV {
		goto dS
	}
	an = d
	ad = 0
	cu = -2147483647
	cv = ix
au:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	cw = Fn3320(m, an, cv, cu)
	a = m.M
	if ad == 0 {
		goto av
	}
	iX = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < iX {
		goto av
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = iY
	if iY != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
av:
	iZ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < iZ {
		goto bB
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = i0
	if i0 != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bB:
	if cw != 0 {
		goto dT
	}
	bY = 0
	bZ = 455
	b0 = i
	b1 = F
	goto v
dS:
	bU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	iT = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < iT {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = iT + 1
dU:
	iU = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < iU {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = iU + 1
dV:
	ev = 2
	ew = b + 64
	iV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iV {
		an = bU
		ad = bV
		cu = ev
		cv = ew
		goto au
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = iW
	if iW != 0 {
		an = bU
		ad = bV
		cu = ev
		cv = ew
		goto au
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	an = bU
	ad = bV
	cu = ev
	cv = ew
	goto au
dT:
	i1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < i1 {
		ex = cw
		ey = i
		goto at
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = i2
	if i2 == 0 {
		goto dO
	}
	ex = cw
	ey = i
	goto at
dQ:
	a2 = Fn3483(m, Y, i)
	a = m.M
	if a2 == 0 {
		bY = et
		bZ = 457
		b0 = i
		b1 = F
		goto v
	}
	i3 = 0
	oX = m.Env.PyObject_SetItem(m, T, F, a2)
	a = m.M
	if !(i3 <= oX) {
		ez = i3
		eA = 457
		eB = a2
		eC = i
		eD = F
		goto bx
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < i4 {
		goto bC
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = i5
	if i5 != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bC:
	i6 = m.T0[en].(func(*base.Module, int32) int32)(m, V)
	a = m.M
	if i6 == 0 {
		bW = i
		bX = F
		goto dC
	}
	eo = i6
	ep = i
	eq = F
	F = eo
	a1 = ep
	bO = eq
	goto dG
dF:
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ja
	jb = 0
	if ja != 0 {
		cE = u
		cF = ak
		cG = bW
		cH = bX
		cI = jb
		goto t
	}
	jl = V
	jm = ak
	jn = u
	jo = bW
	jp = bX
	jq = jb
	goto be
cY:
	jk = ji + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = jk
	cD = 0
	if jk != 0 {
		cE = cD
		cF = cD
		cG = b2
		cH = b3
		cI = n
		goto t
	}
	jl = E
	jm = cD
	jn = cD
	jo = b2
	jp = b3
	jq = n
	goto be
cd:
	eV = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if eV == 0 {
		goto dW
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if eV <= o8>>1 {
		goto dX
	}
	j4 = eV + -1
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = j4
	o9 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	pa = *(*int32)(unsafe.Add(a, uint32(o9+j4<<2)))
	cW = pa
dY:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cW
	if cW != 0 {
		goto dZ
	}
	aA = cg
	aB = 426
	goto g
aw:
	pf = *(*int32)(unsafe.Add(a, uint32(W)+4))
	pg = int32(*(*uint8)(unsafe.Add(a, uint32(pf)+87)))
	if pg&1 != 0 {
		goto d0
	}
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cX
	ph = m.G1
	pi = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = pi
	pj = m.G15
	pk = *(*int32)(unsafe.Add(a, uint32(pj)))
	b6 = Fn3320(m, pk, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cX
	cY = 428
	if b6 == cX {
		H = cX
		I = cY
		goto a
	}
	a9 = 0
	Fn3367(m, b6, a9, a9, a9)
	a = m.M
	j6 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < j6 {
		H = a9
		I = cY
		goto a
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = j7
	if j7 != 0 {
		H = a9
		I = cY
		goto a
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
	H = a9
	I = cY
a:
	db = 0
	k6 = db
	k7 = db
	k8 = db
	k9 = H
	la = I
	lb = db
d1:
	J = 0
	K = k6
	L = k7
	aC = J
	ah = b
	N = k8
	aD = c
	aE = J
	O = k9
	aF = la
	P = lb
	aG = J
	aH = J
	aI = J
	aJ = J
	aK = J
	aL = J
	aM = J
	aN = J
	aO = W
	aP = o
	goto f
dW:
	pc = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[10])))
	j5 = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < j5 {
		W = eW
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(eW))) = j5 + 1
	pd = m.G1
	pe = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[10])))
	W = pe
	goto aw
dX:
	pb = Fn3490(m, o)
	a = m.M
	cW = pb
	goto dY
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	W = cW
	goto aw
d0:
	j8 = 0
	pl = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[10])))
	j9 = Fn3467(m, W, pm)
	a = m.M
	if !(j8 <= j9) {
		H = j8
		I = 429
		goto a
	}
	if j9 == 0 {
		goto d2
	}
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cZ
	pn = m.G1
	po = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = po
	pp = m.G26
	pq = *(*int32)(unsafe.Add(a, uint32(pp)))
	b7 = Fn3320(m, pq, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cZ
	c0 = 430
	if b7 == cZ {
		H = cZ
		I = c0
		goto a
	}
	ba = 0
	Fn3367(m, b7, ba, ba, ba)
	a = m.M
	ka = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < ka {
		H = ba
		I = c0
		goto a
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = kb
	if kb != 0 {
		H = ba
		I = c0
		goto a
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
	H = ba
	I = c0
	goto a
d2:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = C
	kc = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < kc {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = kc + 1
d3:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c1
	kd = 431
	pr = m.G49
	bb = Fn3320(m, pr, b+68, -2147483647)
	a = m.M
	if bb == c1 {
		H = c1
		I = kd
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	ps = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[21])))
	if ar == 0 {
		kl = bb
		goto d4
	}
	ke = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ke {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = ke + 1
d5:
	pt = m.G1
	pu = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[22])))
	G = m.Env.PyObject_VectorcallMethod(m, pu, b+64, int32(-2147483646), ar)
	a = m.M
	kf = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < kf {
		goto bD
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = kg
	if kg != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	kh = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < kh {
		goto bE
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = ki
	if ki != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bE:
	kj = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < kj {
		goto bF
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = kk
	if kk != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bF:
	if G != 0 {
		goto d6
	}
	kl = 0
d4:
	eX = 0
	k6 = kl
	k7 = eX
	k8 = eX
	k9 = c1
	la = kd
	lb = eX
	goto d1
d6:
	km = m.G1
	pv = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[3])))
	eY = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[23])))
	pw = *(*int32)(unsafe.Add(a, uint32(eY)+12))
	b8 = m.Env.X_PyDict_GetItem_KnownHash(m, pv, eY, pw)
	a = m.M
	if b8 == 0 {
		goto d7
	}
	kn = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < kn {
		v = b8
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = kn + 1
	v = b8
bG:
	c2 = 0
	w = m.Env.PyList_New(m, c2)
	a = m.M
	if w != 0 {
		goto d8
	}
	c3 = 0
	av = c3
	aw = c3
	ax = c3
	ay = c2
	az = c3
j:
	ag = 0
	K = av
	L = aw
	aC = ag
	ah = b
	N = ax
	aD = c
	aE = v
	O = ay
	aF = 433
	P = az
	aG = ag
	aH = ag
	aI = ag
	aJ = ag
	aK = ag
	aL = ag
	aM = ag
	aN = G
	aO = W
	aP = o
	goto f
bH:
	r = 0
	K = r
	L = r
	aC = r
	ah = b
	N = r
	aD = c
	aE = r
	O = r
	aF = 432
	P = r
	aG = r
	aH = r
	aI = r
	aJ = r
	aK = r
	aL = r
	aM = r
	aN = G
	aO = W
	aP = o
	goto f
d7:
	ko = m.Env.PyErr_Occurred(m)
	a = m.M
	if ko == 0 {
		goto d9
	}
	px = m.G18
	py = *(*int32)(unsafe.Add(a, uint32(px)))
	pz = m.Env.PyErr_GivenExceptionMatches(m, ko, py)
	a = m.M
	if pz == 0 {
		goto bH
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d9:
	kp = Fn3337(m, eY)
	a = m.M
	if kp == 0 {
		goto bH
	}
	v = kp
	goto bG
d8:
	kq = *(*int32)(unsafe.Add(a, uint32(G)+4))
	pA = m.G31
	if kq == pA {
		goto ea
	}
	pB = m.G32
	if kq != pB {
		goto eb
	}
ea:
	kr = 0
	ks = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ks {
		e0 = kr
		q = G
		c5 = kr
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ks + 1
	kt = 0
	e0 = kt
	q = G
	c5 = kt
bI:
	as = e0
	B = 0
ec:
	if c5 != 0 {
		goto ed
	}
	pD = *(*int32)(unsafe.Add(a, uint32(q)+4))
	pE = m.G31
	kw = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if pD != pE {
		goto ee
	}
	if kw <= as {
		goto w
	}
	pF = *(*int32)(unsafe.Add(a, uint32(q)+12))
	e1 = *(*int32)(unsafe.Add(a, uint32(pF+as<<2)))
	kx = *(*int32)(unsafe.Add(a, uint32(e1)))
	if kx < 1073741824 {
		kz = kx
		e3 = e1
		goto bJ
	}
	e4 = e1
bK:
	kI = as + 1
	bc = e4
ef:
	if B == 0 {
		goto ax
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < kJ {
		goto ax
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = kK
	if kK != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	kL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < kL {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = kL + 1
eg:
	pJ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	pK = m.G23
	if pJ == pK {
		goto eh
	}
	c6 = 0
	c7 = b + 68
	c8 = -2147483646
	au = v
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c6
	af = Fn3320(m, au, c7, c8)
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if c9 == 0 {
		goto az
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < kQ {
		goto az
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = kR
	if kR != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	kS = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < kS {
		goto bL
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = kT
	if kT != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bL:
	if af != 0 {
		goto ei
	}
	kU = 0
	be = kU
	bf = kU
	bg = bc
aA:
	fa = 0
	k4 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < k4 {
		av = be
		aw = w
		ax = q
		ay = fa
		az = bf
		goto j
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = k5
	if k5 != 0 {
		av = be
		aw = w
		ax = q
		ay = fa
		az = bf
		goto j
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	av = be
	aw = w
	ax = q
	ay = fa
	az = bf
	goto j
eb:
	c4 = m.Env.PyObject_GetIter(m, G)
	a = m.M
	if c4 == 0 {
		eZ = 0
		av = eZ
		aw = w
		ax = eZ
		ay = c2
		az = eZ
		goto j
	}
	pC = *(*int32)(unsafe.Add(a, uint32(c4)+4))
	ku = *(*int32)(unsafe.Add(a, uint32(pC)+112))
	if ku != 0 {
		e0 = -1
		q = c4
		c5 = ku
		goto bI
	}
	kv = 0
	av = kv
	aw = w
	ax = c4
	ay = c2
	az = kv
	goto j
ej:
	be = k3
	bf = X
	bg = bc
	goto aA
x:
	at = 0
	bj = w
	bk = at
	Q = b
	bl = c
	bm = v
	bn = kE
	bo = at
	bp = at
	bq = at
	br = at
	bs = at
	bt = at
	bu = G
	bv = W
	bw = o
	goto aJ
ek:
	e5 = 0
	if B != 0 {
		be = e5
		bf = e5
		bg = B
		goto aA
	}
	kH = 0
	av = e5
	aw = w
	ax = q
	ay = kH
	az = kH
	goto j
w:
	kC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < kC {
		goto bM
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = kD
	if kD != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bM:
	kE = 0
	if B == kE {
		goto x
	}
	kF = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < kF {
		goto x
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = kG
	if kG != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto x
ed:
	kA = m.T0[c5].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if kA != 0 {
		kI = as
		bc = kA
		goto ef
	}
	kB = m.Env.PyErr_Occurred(m)
	a = m.M
	if kB == 0 {
		goto w
	}
	pG = m.G27
	pH = *(*int32)(unsafe.Add(a, uint32(pG)))
	pI = Fn3356(m, kB, pH)
	a = m.M
	if pI == 0 {
		goto ek
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
bJ:
	*(*int32)(unsafe.Add(a, uint32(e3))) = kz + 1
	e4 = e3
	goto bK
ee:
	if kw <= as {
		goto w
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(q+16+as<<2)))
	ky = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < ky {
		e4 = e2
		goto bK
	}
	kz = ky
	e3 = e2
	goto bJ
eh:
	bd = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bd
	b9 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	kM = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < kM {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = kM + 1
el:
	kN = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < kN {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = kN + 1
em:
	e6 = 3
	e7 = b + 64
	kO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < kO {
		c6 = bd
		c7 = e7
		c8 = e6
		au = b9
		goto ay
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = kP
	if kP != 0 {
		c6 = bd
		c7 = e7
		c8 = e6
		au = b9
		goto ay
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	c6 = bd
	c7 = e7
	c8 = e6
	au = b9
	goto ay
ei:
	kV = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	kW = *(*int32)(unsafe.Add(a, uint32(kV)+52))
	kX = *(*int32)(unsafe.Add(a, uint32(kV)+56))
	if kX == 0 {
		goto bN
	}
	kY = *(*int32)(unsafe.Add(a, uint32(kX)+4))
	if kY == 0 {
		goto bN
	}
	pL = m.T0[kY].(func(*base.Module, int32, int32) int32)(m, Y, af)
	a = m.M
	X = pL
bO:
	if X != 0 {
		goto en
	}
	be = af
	bf = 0
	bg = bc
	goto aA
bN:
	if kW == 0 {
		goto eo
	}
	pM = *(*int32)(unsafe.Add(a, uint32(kW)+12))
	if pM != 0 {
		pN = Fn3481(m, Y, af)
		a = m.M
		X = pN
		goto bO
	}
eo:
	pO = Fn3482(m, Y, af)
	a = m.M
	X = pO
	goto bO
en:
	kZ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < kZ {
		goto bP
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = k0
	if k0 != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bP:
	pP = *(*int32)(unsafe.Add(a, uint32(w)+16))
	e8 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if pP <= e8 {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = e8 + 1
	pQ = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(pQ+e8<<2))) = X
	da = 0
aB:
	k3 = 0
	if da == k3 {
		as = kI
		B = bc
		goto ec
	}
	goto ej
ep:
	e9 = m.Env.PyList_Append(m, w, X)
	a = m.M
	k1 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < k1 {
		da = e9
		goto aB
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = k2
	if k2 != 0 {
		da = e9
		goto aB
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	da = e9
	goto aB
}
func Fn7657(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, iS, b, c, iT, iU, iV, c4, c5, c6, iW, b5, iX, aC, c7, c8 int32
	var iY, iZ, i0, c9, i1, b6, i2, i3, da, b7, db, i4, i5, dc, dd, de int32
	var i6, b8, i7, aD, df, dg, i8, i9, ja, dh, jb, b9, jc, ca, di, dj int32
	var jd, je, jf, jg, jh, ji, ak, dk, dl, jj, dm, dn, jk, jl, do, jm int32
	var jn, P, jo, dp, jp, dq, jq, jr, v, js, aE, dr, ds, jt, ju, bd int32
	var be, dt, du, dv, dw, aF, al, dx, dy, jv, jw, E, dz, dA, dB, dC int32
	var dD, dE, dF, dG, jx, jy, Q, dH, dI, R, jz, dJ, dK, cb, jA, jB int32
	var jC, dL, jD, bf, dM, jE, dN, dO, S, dP, dQ, dR, bg, jF, T, dS int32
	var jG, bh, bi, dT, dU, dV, dW, aG, am, dX, dY, dZ, aH, d0, d1, d2 int32
	var d3, d4, d5, d6, d7, d8, jH, cc, F, jI, d9, aI, ea, bj, eb, jJ int32
	var bk, aJ, aK, U, ec, ed, jK, jL, an, ee, ef, eg, eh, ei, ej, cd int32
	var ek, el, aL, em, en, eo, bl, ep, eq, er, bm, es, et, jM, bn, eu int32
	var ev, bo, bp, bq, jN, aM, ew, ce, cf, cg, ao, br, w, ex, ey, ez int32
	var eA, eB, jO, jP, jQ, jR, jS, ch, eC, eD, eE, jT, ci, jU, cj, V int32
	var jV, eF, jW, eG, jX, jY, jZ, eH, j0, j1, j2, j3, W, eI, eJ, eK int32
	var j4, eL, eM, eN, eO, j5, j6, j7, eP, eQ, eR, j8, X, j9, eS, ka int32
	var eT, kb, kc, j, kd, ck, aN, eU, eV, eW, eX, ke, cl, kf, aO, eY int32
	var eZ, kg, kh, ki, e0, kj, cm, kk, aP, kl, e1, cn, km, e2, kn, ko int32
	var Y, kp, kq, kr, ap, e3, e4, e5, e6, e7, e8, e9, fa, fb, ks, fc int32
	var fd, fe, ff, kt, bs, fg, fh, fi, h, fj, ku, kv, fk, fl, bt, fm int32
	var kw, fn, bu, fo, fp, aQ, fq, kx, ky, kz, kA, co, fr, cp, fs, kB int32
	var kC, kD, aR, ft, aS, fu, aT, aU, fv, l, kE, bv, fw, fx, cq, kF int32
	var cr, aq, aV, fy, fz, fA, bw, kG, kH, kI, fB, kJ, kK, fC, fD, fE int32
	var cs, fF, kL, kM, kN, fG, fH, fI, fJ, fK, fL, aW, aX, aY, kO, ct int32
	var Z, kP, fM, cu, fN, cv, fO, kQ, cw, fP, fQ, kR, cx, kS, aZ, fR int32
	var fS, kT, kU, kV, cy, aa, kW, fT, kX, fU, kY, kZ, x, fV, fW, k0 int32
	var k1, bx, by, fX, fY, fZ, f0, ar, as, f1, f2, k2, f3, k3, G, k4 int32
	var f4, f5, f6, f7, f8, f9, ga, gb, cz, a0, gc, gd, ge, k5, k6, k7 int32
	var k8, bz, gf, gg, cA, at, gh, gi, gj, gk, bA, gl, gm, gn, bB, gp int32
	var gq, ab, k9, gr, k, H, la, lb, I, lc, gs, ld, gt, le, cB, gu int32
	var lf, gv, cC, gw, lg, gx, bC, gy, gz, lh, gA, gB, gC, gD, li, lj int32
	var gE, cD, gF, gG, lk, y, gH, gI, ll, lm, bD, bE, gJ, gK, gL, gM int32
	var a1, cE, gN, gO, ln, lo, J, gP, gQ, gR, gS, gT, gU, gV, lp, a2 int32
	var lq, K, cF, lr, ls, A, lt, lu, bF, cG, gW, gX, gY, gZ, a3, cH int32
	var g0, g1, g2, a4, g3, g4, g5, g6, g7, g8, g9, bG, ha, cI, hb, lv int32
	var a5, hc, hd, he, hf, lw, lx, ly, lz, lA, lB, lC, lD, lE, lF, lG int32
	var cJ, hg, hh, lH, lI, bH, L, a6, cK, cL, hi, hj, hk, bI, hl, hm int32
	var hn, bJ, ho, hp, hq, lJ, hr, lK, hs, lL, ac, au, cM, cN, a7, ht int32
	var cO, cP, cQ, av, B, hu, hv, hw, hx, hy, lM, lN, lO, lP, lQ, cR int32
	var hz, hA, lR, cS, lS, lT, lU, lV, lW, hB, lX, lY, lZ, l3, ad, hC int32
	var hD, hE, hF, hG, hH, cT, l4, l5, l6, aw, cU, cV, hI, bK, l7, bL int32
	var bM, hJ, hK, hL, hM, hN, hO, ax, bN, bO, l8, l9, bP, hP, hQ, hR int32
	var hS, hT, hU, ae, p, ma, mb, mc, md, af, me, mf, mg, bQ, a8, a9 int32
	var hV, hW, hX, hY, hZ, h0, bR, h1, h2, h3, bS, h4, h5, N, h6, mh int32
	var bT, ag, O, mi, h7, mj, mk, ml, mm, mn, cW, h8, cX, h9, mo, ia int32
	var cY, ib, mp, mq, cZ, bU, mr, c0, ms, ba, ic, id, mt, mu, mv, ie int32
	var C, mw, ig, mx, ih, my, mz, D, ii, ij, ik, mA, mB, c1, c2, il int32
	var im, in, io, ay, bb, ip, iq, mC, mD, ir, is, it, iu, bV, iv, iw int32
	var bc, mE, mF, mG, mH, n, o, ix, bW, mI, bX, bY, iy, iz, iA, iB int32
	var mJ, bZ, mK, iC, iD, mL, mM, c3, d, e, f, g, q, r, s, t int32
	var u, b0, iE, iF, iG, iH, ah, z, ai, aj, b1, iI, iJ, b2, iK, iL int32
	var b3, iM, iN, iO, iP, mN, mO, b4, az, mP, aA, aB int32
	var iQ, iR int64
	_, _, _, _ = kz, kD, kN, l9
	i = 0
	iS = m.G0
	b = iS - 112
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	iT = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch iT {
	case 0:
		goto br
	case 1:
		goto bs
	case 2:
		goto bt
	case 3:
		goto bu
	case 4:
		goto bv
	case 5:
		goto bw
	default:
		aA = b
		aB = i
	}
f:
	m.G0 = aA + 112
	return aB
g:
	mP = *(*int32)(unsafe.Add(a, uint32(az)+108))
	aA = az
	aB = mP
	goto f
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7387(m, l0)
	a = m.M
	az = b4
	goto g
e:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if b1 == 0 {
		goto n
	}
	iI = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < iI {
		goto n
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = iJ
	if iJ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
n:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if b2 == 0 {
		goto o
	}
	iK = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < iK {
		goto o
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = iL
	if iL != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
o:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if b3 == 0 {
		goto p
	}
	iM = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < iM {
		goto p
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = iN
	if iN != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
p:
	if z == 0 {
		goto q
	}
	iO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < iO {
		goto q
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = iP
	if iP != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	mN = *(*int32)(unsafe.Add(a, uint32(ah)+88))
	if mN == 0 {
		b4 = b
		goto j
	}
	Fn7614(m, 1)
	a = m.M
	mO = m.G1
	Fn7374(m, mO+57102, ai, aj)
	a = m.M
	b4 = b
	goto j
c:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if b0 == 0 {
		goto r
	}
	iE = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < iE {
		goto r
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = iF
	if iF != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
r:
	if r == 0 {
		ah = q
		z = s
		ai = t
		aj = u
		goto e
	}
	iG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < iG {
		ah = q
		z = s
		ai = t
		aj = u
		goto e
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = iH
	if iH != 0 {
		ah = q
		z = s
		ai = t
		aj = u
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	ah = q
	z = s
	ai = t
	aj = u
	goto e
a:
	q = d
	r = 0
	s = e
	t = f
	u = g
	goto c
s:
	d = l1
	e = 0
	f = 445
	g = c3
	goto a
h:
	h0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h0
	bR = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bR == h0 {
		goto t
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < h1 {
		goto t
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = h2
	if h2 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
t:
	h3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = h3
	bS = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bS == h3 {
		goto u
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < h4 {
		goto u
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = h5
	if h5 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
u:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = N
	h6 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	mh = m.G65
	bT = 447
	if h6 == N {
		n = N
		o = bT
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(h6)+4))
	O = *(*int32)(unsafe.Add(a, uint32(mh)))
	if ag == O {
		goto v
	}
	mi = *(*int32)(unsafe.Add(a, uint32(O)+4))
	h7 = *(*int32)(unsafe.Add(a, uint32(mi)+84))
	if h7&67108864 == 0 {
		goto bx
	}
	mj = Fn7635(m, ag, O)
	a = m.M
	cZ = mj
af:
	if cZ == 0 {
		n = N
		o = bT
		goto d
	}
v:
	bU = m.G1
	Fn7374(m, bU+57069, 447, bU+1651)
	a = m.M
	Fn7616(m, l1, b+104, b+100, b+96)
	a = m.M
	mr = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[24])))
	c0 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[25])))
	ms = *(*int32)(unsafe.Add(a, uint32(c0)+12))
	ba = m.Env.X_PyDict_GetItem_KnownHash(m, mr, c0, ms)
	a = m.M
	if ba == 0 {
		goto by
	}
	ic = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ic {
		C = ba
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = ic + 1
	C = ba
ag:
	mw = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[26])))
	mx = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ih = *(*int32)(unsafe.Add(a, uint32(mx)+72))
	if ih == 0 {
		goto bz
	}
	my = m.T0[ih].(func(*base.Module, int32, int32) int32)(m, C, ig)
	a = m.M
	D = my
bA:
	ii = 449
	if D != 0 {
		goto bB
	}
	n = C
	o = ii
d:
	ix = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bW = *(*int32)(unsafe.Add(a, uint32(ix)))
	mI = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(ix))) = mI
	bX = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bY = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bW == 0 {
		goto w
	}
	iy = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < iy {
		goto w
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = iz
	if iz != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
w:
	if bY == 0 {
		goto x
	}
	iA = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < iA {
		goto x
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = iB
	if iB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
x:
	mJ = m.G1
	bZ = 0
	if bX != 0 {
		goto bC
	}
	q = l1
	r = bZ
	s = n
	t = o
	u = mJ + 1651
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	goto h
ah:
	if a9 == 0 {
		goto y
	}
	hV = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < hV {
		goto y
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = hW
	if hW != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
y:
	hX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hX
	if a8 == hX {
		goto h
	}
	hY = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < hY {
		goto h
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = hZ
	if hZ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	goto h
ai:
	*(*int32)(unsafe.Add(a, uint32(bQ)+8)) = ab
	m.Env.PyObject_GC_Track(m, bQ)
	a = m.M
	aA = b
	aB = bQ
	goto f
b:
	ma = *(*int32)(unsafe.Add(a, uint32(b)+84))
	mb = *(*int32)(unsafe.Add(a, uint32(b)+72))
	mc = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn7632(m, p, ma, mb, mc)
	a = m.M
	md = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn7336(m, md)
	a = m.M
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = af
	me = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn7336(m, me)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = af
	mf = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn7336(m, mf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	mg = m.G1
	d = p
	e = af
	f = 455
	g = mg + 1651
	goto a
z:
	hI = *(*int32)(unsafe.Add(a, uint32(aw)+92))
	bK = *(*int32)(unsafe.Add(a, uint32(hI)))
	l7 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(hI))) = l7
	bL = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bM = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bK == 0 {
		goto A
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < hJ {
		goto A
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = hK
	if hK != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
A:
	if bM == 0 {
		goto B
	}
	hL = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hL {
		goto B
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hM
	if hM != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
B:
	if bL == 0 {
		goto C
	}
	hN = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < hN {
		goto C
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = hO
	if hO != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
C:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bN = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bO == 0 {
		goto aj
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(bO)+20))
	if l8 == ax {
		goto aj
	}
	l9 = m.Env.PyException_SetTraceback(m, bO, ax)
	a = m.M
aj:
	bP = *(*int32)(unsafe.Add(a, uint32(aw)+88))
	*(*int32)(unsafe.Add(a, uint32(aw)+88)) = bO
	if bP == 0 {
		goto D
	}
	hP = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hP {
		goto D
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = hQ
	if hQ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
D:
	if bN == 0 {
		goto E
	}
	hR = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < hR {
		goto E
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = hS
	if hS != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
E:
	if ax == 0 {
		goto F
	}
	hT = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hT {
		goto F
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hU
	if hU != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
F:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	d = aw
	e = ae
	f = cU
	g = cV
	goto a
bD:
	Fn7336(m, cO)
	a = m.M
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cT
	Fn7336(m, cP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cT
	Fn7336(m, cQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cT
	l4 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	l5 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	l6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn7632(m, ac, l4, l5, l6)
	a = m.M
	aw = ac
	cU = cM
	cV = cN
	goto z
ak:
	hG = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < hG {
		p = k
		goto b
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = hH
	if hH != 0 {
		p = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	p = k
	goto b
G:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ad
	hC = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hC {
		goto al
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = hD
	if hD != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
al:
	if ad == 0 {
		p = bH
		goto b
	}
	hE = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hE {
		goto am
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = hF
	if hF != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	aw = bH
	cU = cK
	cV = cL
	goto z
bE:
	lV = m.G1
	lW = m.Env.Py_EnterRecursiveCall(m, lV+10430)
	a = m.M
	if lW != 0 {
		goto an
	}
	hB = m.T0[hs].(func(*base.Module, int32, int32, int32) int32)(m, L, hr, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if hB != 0 {
		ad = hB
		goto G
	}
	lX = m.Env.PyErr_Occurred(m)
	a = m.M
	if lX != 0 {
		goto an
	}
	lY = m.G1
	lZ = m.G19
	l3 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	m.Env.PyErr_SetString(m, l3, lY+41256)
	a = m.M
an:
	ad = 0
	goto G
H:
	a7 = 0
	Fn7336(m, a7)
	a = m.M
	Fn7336(m, a7)
	a = m.M
	Fn7336(m, a7)
	a = m.M
	Fn7336(m, a7)
	a = m.M
	ht = m.G1
	Fn7374(m, ht+57069, 456, ht+1651)
	a = m.M
	Fn7616(m, ac, b+100, b+104, b+92)
	a = m.M
	cO = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cQ
	av = m.Env.PyTuple_FromArray(m, b+44, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = av
	if av == a7 {
		goto I
	}
	B = Fn7414(m, au, av, 0)
	a = m.M
	hu = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hu {
		goto ao
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = hv
	if hv != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ao:
	hw = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < hw {
		goto ap
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = hx
	if hx != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ap:
	hy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = hy
	if B == hy {
		goto I
	}
	lM = m.G9
	if B == lM {
		goto aq
	}
	lN = m.G10
	if B == lN {
		goto aq
	}
	lO = m.G5
	if B != lO {
		goto bF
	}
aq:
	lP = m.G9
	cR = base.B2i32(B == lP)
bG:
	hz = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hz {
		goto ar
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hA
	if hA != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ar:
	if cR < 0 {
		goto I
	}
	if cR != 0 {
		goto bD
	}
	lR = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn7405(m, lR, cO, cP, cQ)
	a = m.M
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cS
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cS
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cS
I:
	lS = *(*int32)(unsafe.Add(a, uint32(b)+64))
	lT = *(*int32)(unsafe.Add(a, uint32(b)+60))
	lU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn7632(m, ac, lS, lT, lU)
	a = m.M
	p = ac
	goto b
as:
	if a6 == 0 {
		goto J
	}
	hi = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < hi {
		goto J
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = hj
	if hj != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
J:
	hk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hk
	bI = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bI == hk {
		goto K
	}
	hl = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < hl {
		goto K
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = hm
	if hm != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
K:
	hn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hn
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bJ == hn {
		goto L
	}
	ho = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < ho {
		goto L
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = hp
	if hp != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
L:
	hq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hq
	if L == hq {
		aw = bH
		cU = cK
		cV = cL
		goto z
	}
	lJ = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[27])))
	lK = *(*int32)(unsafe.Add(a, uint32(L)+4))
	hs = *(*int32)(unsafe.Add(a, uint32(lK)+64))
	if hs != 0 {
		goto bE
	}
	lL = m.Env.PyObject_Call(m, L, hr, int32(0))
	a = m.M
	ad = lL
	goto G
at:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = y
	if y == 0 {
		p = k
		goto b
	}
	gH = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gH {
		goto au
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gI
	if gI != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
au:
	ll = *(*int32)(unsafe.Add(a, uint32(y)+4))
	lm = m.G23
	if ll == lm {
		goto bH
	}
	a1 = y
	cE = 0
	gN = -2147483648
	gO = b + 48
bI:
	ln = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ln
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cE
	lo = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = J
	if J == 0 {
		p = k
		goto b
	}
	gP = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gP {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = gP + 1
bJ:
	gQ = m.Env.PyObject_Vectorcall(m, a1, gO, gN, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gQ
	Fn7336(m, cE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	gR = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gR {
		goto av
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gS
	if gS != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	gT = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gT {
		goto aw
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = gU
	if gU != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aw:
	gV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gV
	if gQ == gV {
		p = k
		goto b
	}
	lp = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	lq = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[29])))
	K = Fn7633(m, a2, lq)
	a = m.M
	if K == 0 {
		p = k
		goto b
	}
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cF
	lr = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[30])))
	A = Fn7633(m, a2, ls)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = A
	if A == cF {
		goto ak
	}
	lt = *(*int32)(unsafe.Add(a, uint32(A)+4))
	lu = m.G23
	if lt == lu {
		goto bK
	}
	a3 = A
	cH = cF
	g0 = b + 48
	g1 = -2147483648
bL:
	g2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g2
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cH
	a4 = Fn7365(m, a3, g0, g1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a4
	Fn7336(m, cH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < g3 {
		goto ax
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = g4
	if g4 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
ax:
	g5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g5
	if a4 == g5 {
		goto ak
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < g6 {
		goto ay
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = g7
	if g7 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
ay:
	g8 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < g8 {
		goto az
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = g9
	if g9 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	Fn7630(m, k, b+64, b+60, b+56)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ha = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < ha {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = ha + 1
bM:
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bG
	hb = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[31])))
	a5 = m.Env.PyObject_VectorcallMethod(m, lv, b+44, int32(-2147483647), cI)
	a = m.M
	Fn7336(m, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cI
	hc = 452
	if a5 != 0 {
		goto bN
	}
	ac = k
	au = K
	cM = hc
	cN = hb + 1651
	goto H
bO:
	lk = m.Env.PyObject_GetAttr(m, I, gs)
	a = m.M
	y = lk
	goto at
bP:
	cB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gu = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < gu {
		gv = cB
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = gu + 1
	lf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gv = lf
bQ:
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = gv
	cC = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gw = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < gw {
		gx = cC
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = gw + 1
	lg = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gx = lg
bR:
	*(*int32)(unsafe.Add(a, uint32(ab)+20)) = gx
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bC == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	gy = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gy {
		goto M
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = gz
	if gz != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	lh = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[32])))
	if gA == 0 {
		goto bS
	}
	gB = m.G1
	gC = gA + -1
	*(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[32]))) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(gB+897476+gC<<2+2972)))
	m.Env.X_Py_NewReference(m, gD)
	a = m.M
	bQ = gD
	goto ai
aA:
	k = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	Fn7336(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	Fn7336(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	Fn7336(m, H)
	a = m.M
	Fn7336(m, gr)
	a = m.M
	Fn7653(m, k, b+84, b+72, b+68)
	a = m.M
	Fn7616(m, k, b+80, b+76, b+88)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = H
	la = m.G1
	lb = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[33])))
	I = Fn7367(m, lb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = I
	if I == H {
		p = k
		goto b
	}
	lc = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[34])))
	ld = *(*int32)(unsafe.Add(a, uint32(I)+4))
	gt = *(*int32)(unsafe.Add(a, uint32(ld)+72))
	if gt == 0 {
		goto bO
	}
	le = m.T0[gt].(func(*base.Module, int32, int32) int32)(m, I, gs)
	a = m.M
	y = le
	goto at
N:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cA
	gh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gh
	if at == gh {
		goto O
	}
	gi = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gi {
		goto O
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gj
	if gj != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
O:
	gk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gk
	bA = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bA == gk {
		goto P
	}
	gl = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gl {
		goto P
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = gm
	if gm != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
P:
	gn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gn
	bB = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bB == gn {
		goto Q
	}
	gp = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gp {
		goto Q
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gq
	if gq != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
Q:
	ab = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if ab != 0 {
		goto bP
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	gr = k9
	goto aA
R:
	fj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ku = m.G32
	if fj == ku {
		goto bT
	}
	kv = m.G31
	if fj != kv {
		goto bU
	}
	fk = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if fk != 2 {
		aQ = fk
		goto aB
	}
	fl = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(fl)))
	fm = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < fm {
		fn = fl
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = fm + 1
	kw = *(*int32)(unsafe.Add(a, uint32(h)+12))
	fn = kw
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(fn)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < fo {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = fo + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bu
	aT = bt
	aU = bu
aC:
	fv = *(*int32)(unsafe.Add(a, uint32(h)))
	if fv <= 1073741823 {
		goto bX
	}
	aW = aT
	aX = b + 104
	aY = aU
k:
	*(*int32)(unsafe.Add(a, uint32(aX))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aY
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aW
	kO = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	ct = kO
bY:
	Z = *(*int32)(unsafe.Add(a, uint32(ct)))
	if Z == 0 {
		goto bZ
	}
	kP = m.G5
	if Z != kP {
		goto b0
	}
bZ:
	fM = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	if fM != 0 {
		ct = fM
		goto bY
	}
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cu
	cw = cu
b1:
	fP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fP
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cw
	fQ = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[24])))
	cx = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[33])))
	kS = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	aZ = m.Env.X_PyDict_GetItem_KnownHash(m, kR, cx, kS)
	a = m.M
	if aZ == fP {
		goto b2
	}
	fR = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fR {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fR + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aZ
	aa = aZ
b4:
	kW = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[35])))
	kX = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(kX)+72))
	if fU == 0 {
		goto b5
	}
	kY = m.T0[fU].(func(*base.Module, int32, int32) int32)(m, aa, fT)
	a = m.M
	x = kY
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = x
	if x == 0 {
		goto i
	}
	fV = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fV {
		goto aD
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fW
	if fW != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aD:
	k0 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	k1 = m.G23
	if k0 == k1 {
		goto b7
	}
	ar = x
	as = 0
	f1 = b + 48
	f2 = -2147483647
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = as
	k2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k2
	f3 = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k3
	G = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	if G != 0 {
		goto b9
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	a8 = ar
	a9 = k4
	goto ah
aE:
	j9 = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[38])))
	ka = *(*int32)(unsafe.Add(a, uint32(X)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(ka)+72))
	if eT == 0 {
		goto ca
	}
	kb = m.T0[eT].(func(*base.Module, int32, int32) int32)(m, X, eS)
	a = m.M
	j = kb
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j
	kd = m.G1
	ck = 0
	aN = 445
	if j != 0 {
		goto cc
	}
	d = l1
	e = ck
	f = aN
	g = kd + 1651
	goto a
S:
	eP = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < eP {
		goto aF
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = eQ
	if eQ != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aF:
	eR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eR
	j8 = m.G1
	d = l1
	e = eR
	f = aE
	g = j8 + 1651
	goto a
cd:
	j6 = m.G4
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	m.Env.PyErr_SetObject(m, j7, dO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	goto S
aG:
	V = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if V == 0 {
		goto l
	}
	jV = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[27])))
	jW = *(*int32)(unsafe.Add(a, uint32(V)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(jW)+64))
	if eG != 0 {
		goto ce
	}
	jX = m.Env.PyObject_Call(m, V, eF, int32(0))
	a = m.M
	W = jX
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W
	eI = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eI {
		goto aI
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eJ
	if eJ != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aI:
	eK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eK
	j4 = m.G1
	if W != 0 {
		goto cf
	}
	d = l1
	e = eK
	f = 455
	g = j4 + 1651
	goto a
T:
	jN = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn7336(m, jN)
	a = m.M
	aM = 0
	Fn7336(m, aM)
	a = m.M
	Fn7336(m, aM)
	a = m.M
	Fn7336(m, aM)
	a = m.M
	ew = m.G1
	Fn7374(m, ew+57069, 456, ew+1651)
	a = m.M
	Fn7616(m, l1, b+96, b+92, b+100)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cg
	ao = m.Env.PyTuple_FromArray(m, b+44, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ao
	if ao == aM {
		goto U
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+80))
	w = Fn7414(m, br, ao, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	ex = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ex {
		goto aJ
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = ey
	if ey != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	ez = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ez {
		goto aK
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = eA
	if eA != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aK:
	eB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eB
	if w == eB {
		goto U
	}
	jO = m.G9
	if w == jO {
		goto aL
	}
	jP = m.G10
	if w == jP {
		goto aL
	}
	jQ = m.G5
	if w != jQ {
		goto cg
	}
aL:
	jR = m.G9
	ch = base.B2i32(w == jR)
ch:
	eC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eC {
		goto aM
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eD
	if eD != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aM:
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eE
	if ch < eE {
		goto U
	}
	if ch != 0 {
		goto ci
	}
	jT = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn7405(m, jT, ce, cf, cg)
	a = m.M
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ci
U:
	Fn7632(m, l1, bq, bo, bp)
	a = m.M
	jU = m.G1
	d = l1
	e = aM
	f = 455
	g = jU + 1651
	goto a
cj:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aJ
	jM = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = jM
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aK
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bk
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bn == 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	eu = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < eu {
		goto V
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = ev
	if ev != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	az = b
	goto g
aN:
	if aL == 0 {
		goto W
	}
	em = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < em {
		goto W
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = en
	if en != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
W:
	eo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eo
	bl = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bl == eo {
		goto X
	}
	ep = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ep {
		goto X
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = eq
	if eq != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
X:
	er = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = er
	bm = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bm == er {
		goto Y
	}
	es = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < es {
		goto Y
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = et
	if et != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	goto aG
aO:
	jo = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[34])))
	jp = *(*int32)(unsafe.Add(a, uint32(P)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(jp)+72))
	if dq == 0 {
		goto ck
	}
	jq = m.T0[dq].(func(*base.Module, int32, int32) int32)(m, P, dp)
	a = m.M
	v = jq
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = v
	js = m.G1
	aE = 455
	if v != 0 {
		goto cm
	}
	d = l1
	e = 0
	f = aE
	g = js + 1651
	goto a
cn:
	do = m.G1
	jm = m.G15
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	m.Env.PyErr_SetString(m, jn, do+25902)
	a = m.M
	d = l1
	e = c4
	f = c5
	g = do + 1651
	goto a
bw:
	je = *(*int32)(unsafe.Add(a, uint32(c)+28))
	jf = *(*int32)(unsafe.Add(a, uint32(c)+24))
	iR = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = iR
	jg = *(*int32)(unsafe.Add(a, uint32(c)+36))
	jh = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = iR
	ji = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = jf
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = je
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = jh
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = jg
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ji
	dk = *(*int32)(unsafe.Add(a, uint32(c)+40))
	dl = *(*int32)(unsafe.Add(a, uint32(c)+52))
	jj = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jj
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ak
	dm = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ak
	dn = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dn
	jk = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jk
	jl = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jl
	if l2 != 0 {
		bH = l1
		L = dm
		a6 = dn
		cK = dk
		cL = dl
		goto as
	}
	ac = l1
	au = dm
	cM = dk
	cN = dl
	goto H
bv:
	ca = *(*int32)(unsafe.Add(a, uint32(c)+28))
	di = *(*int32)(unsafe.Add(a, uint32(c)+24))
	iQ = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = iQ
	dj = *(*int32)(unsafe.Add(a, uint32(c)+36))
	jd = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = iQ
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = di
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = jd
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dj
	if l2 != 0 {
		aL = ca
		goto aN
	}
	bo = di
	bp = dj
	bq = ca
	goto T
bu:
	if l2 != 0 {
		goto co
	}
	gr = 0
	goto aA
bt:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	db = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = db
	i4 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	i5 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i4
	if l2 == db {
		goto i
	}
	dc = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < dc {
		cA = l2
		at = b7
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = dc + 1
	cA = l2
	at = b7
	goto N
bs:
	i3 = m.G1
	if l2 != 0 {
		goto cp
	}
	c3 = i3 + 1651
	goto s
br:
	iU = m.G5
	if l2 == iU {
		goto cq
	}
	iV = m.G1
	c4 = 0
	c5 = 443
	if l2 != 0 {
		goto cn
	}
	d = l1
	e = c4
	f = c5
	g = iV + 1651
	goto a
cq:
	c6 = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[24])))
	b5 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[33])))
	iX = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, iW, b5, iX)
	a = m.M
	if aC == 0 {
		goto cr
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < c7 {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = c7 + 1
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aC
	X = aC
	goto aE
cr:
	c8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c8 == 0 {
		goto aP
	}
	iY = m.G18
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	i0 = m.Env.PyErr_GivenExceptionMatches(m, c8, iZ)
	a = m.M
	if i0 != 0 {
		goto ct
	}
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c9
	i1 = m.G1
	d = l1
	e = c9
	f = 445
	g = i1 + 1651
	goto a
aP:
	b6 = Fn7381(m, b5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b6
	i2 = m.G1
	if b6 != 0 {
		X = b6
		goto aE
	}
	c3 = i2 + 1651
	goto s
ct:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aP
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l2
	da = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < da {
		h = l2
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = da + 1
	h = l2
	goto R
co:
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dd
	de = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[24])))
	b8 = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[33])))
	i7 = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, i6, b8, i7)
	a = m.M
	if aD == dd {
		goto cu
	}
	df = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < df {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = df + 1
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aD
	P = aD
	goto aO
cu:
	dg = m.Env.PyErr_Occurred(m)
	a = m.M
	if dg == 0 {
		goto aQ
	}
	i8 = m.G18
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	ja = m.Env.PyErr_GivenExceptionMatches(m, dg, i9)
	a = m.M
	if ja != 0 {
		goto cw
	}
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dh
	jb = m.G1
	ah = l1
	z = dh
	ai = 455
	aj = jb + 1651
	goto e
aQ:
	b9 = Fn7381(m, b8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b9
	jc = m.G1
	if b9 != 0 {
		P = b9
		goto aO
	}
	ah = l1
	z = 0
	ai = 455
	aj = jc + 1651
	goto e
cw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aQ
ck:
	jr = m.Env.PyObject_GetAttr(m, P, dp)
	a = m.M
	v = jr
	goto cl
cm:
	dr = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dr {
		goto aR
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ds
	if ds != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aR:
	jt = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ju = m.G23
	if jt == ju {
		goto cx
	}
	aF = v
	al = 0
	dx = b + 48
	dy = -2147483648
cy:
	jv = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jv
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = al
	jw = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	if E == 0 {
		goto cz
	}
	dz = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dz {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = dz + 1
cA:
	dA = m.Env.PyObject_Vectorcall(m, aF, dx, dy, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dA
	if al == 0 {
		goto Z
	}
	dB = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dB {
		goto Z
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dC
	if dC != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	dD = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dD {
		goto aS
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dE
	if dE != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	dF = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dF {
		goto aT
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dG
	if dG != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	if dA != 0 {
		goto cB
	}
cz:
	jx = m.G1
	d = l1
	e = 0
	f = aE
	g = jx + 1651
	goto a
cx:
	bd = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(v)+8))
	dt = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < dt {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = dt + 1
cC:
	du = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < du {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = du + 1
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = be
	dv = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dv {
		goto aU
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dw
	if dw != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aU:
	aF = be
	al = bd
	dx = b + 44
	dy = 1
	goto cy
cB:
	jy = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	dH = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[29])))
	R = m.Env.X_PyType_Lookup(m, dH, dI)
	a = m.M
	if R == 0 {
		goto cE
	}
	jz = *(*int32)(unsafe.Add(a, uint32(R)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(jz)+136))
	if dJ != 0 {
		goto cF
	}
	dK = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dK {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = dK + 1
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = R
	bf = R
cH:
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dM
	jE = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[30])))
	S = m.Env.X_PyType_Lookup(m, dN, dO)
	a = m.M
	if S == dM {
		goto cd
	}
	dP = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+136))
	if dQ != 0 {
		goto cI
	}
	dR = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dR {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = dR + 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = S
	T = S
	dS = dP
cK:
	jG = m.G23
	if dS == jG {
		goto cL
	}
	aG = T
	am = 0
	dX = b + 48
	dY = -2147483648
cM:
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dZ
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = am
	aH = Fn7365(m, aG, dX, dY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aH
	if am == dZ {
		goto aa
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < d0 {
		goto aa
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = d1
	if d1 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	d2 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < d2 {
		goto aV
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = d3
	if d3 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aV:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d4
	if aH == d4 {
		goto S
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < d5 {
		goto aW
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = d6
	if d6 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aW:
	d7 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < d7 {
		goto aX
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = d8
	if d8 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aX:
	jH = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	cc = jH
cN:
	F = *(*int32)(unsafe.Add(a, uint32(cc)))
	if F == 0 {
		goto cO
	}
	jI = m.G5
	if F != jI {
		goto cP
	}
cO:
	d9 = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	if d9 != 0 {
		cc = d9
		goto cN
	}
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aI
	bk = aI
	aJ = aI
	aK = aI
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aJ
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = U
	ec = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ec {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ec + 1
cR:
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ed
	jK = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U
	an = m.Env.PyObject_VectorcallMethod(m, jL, b+44, int32(-2147483647), ed)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = an
	ee = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ee {
		goto aY
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ef
	if ef != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aY:
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eg
	if an == eg {
		bo = bk
		bp = aJ
		bq = aK
		goto T
	}
	eh = Fn7613(m, l0, an, b+108)
	a = m.M
	ei = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ei {
		goto aZ
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ej
	if ej != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	if eh == 1 {
		goto cj
	}
	if eh != 0 {
		bo = bk
		bp = aJ
		bq = aK
		goto T
	}
	cd = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ek = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < ek {
		goto a0
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = el
	if el != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	aL = aK
	goto aN
cE:
	jB = m.G4
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	m.Env.PyErr_SetObject(m, jC, dI)
	a = m.M
	dL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dL
	jD = m.G1
	d = l1
	e = dL
	f = aE
	g = jD + 1651
	goto a
cF:
	cb = m.T0[dJ].(func(*base.Module, int32, int32, int32) int32)(m, R, Q, dH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cb
	jA = m.G1
	if cb != 0 {
		bf = cb
		goto cH
	}
	d = l1
	e = 0
	f = aE
	g = jA + 1651
	goto a
cI:
	bg = m.T0[dQ].(func(*base.Module, int32, int32, int32) int32)(m, S, Q, dN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bg
	if bg == 0 {
		goto S
	}
	jF = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	T = bg
	dS = jF
	goto cK
cL:
	bh = *(*int32)(unsafe.Add(a, uint32(T)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(T)+8))
	dT = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < dT {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = dT + 1
cS:
	dU = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < dU {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = dU + 1
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bi
	dV = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dV {
		goto a1
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dW
	if dW != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
a1:
	aG = bi
	am = bh
	dX = b + 44
	dY = 1
	goto cM
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	ea = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ea {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ea + 1
cU:
	bj = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bj
	eb = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < eb {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = eb + 1
cV:
	jJ = m.Env.PyException_GetTraceback(m, F)
	a = m.M
	bk = F
	aJ = jJ
	aK = bj
	goto cQ
ci:
	Fn7336(m, ce)
	a = m.M
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cj
	Fn7336(m, cf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cj
	Fn7336(m, cg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cj
	Fn7632(m, l1, bq, bo, bp)
	a = m.M
	goto aG
cg:
	jS = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	ch = jS
	goto ch
l:
	eN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < eO {
		b4 = b
		goto j
	}
	j5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(j5))) = eO + 1
	b4 = b
	goto j
ce:
	jY = m.G1
	jZ = m.Env.Py_EnterRecursiveCall(m, jY+10430)
	a = m.M
	if jZ != 0 {
		goto a2
	}
	eH = m.T0[eG].(func(*base.Module, int32, int32, int32) int32)(m, V, eF, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eH != 0 {
		W = eH
		goto aH
	}
	j0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j0 != 0 {
		goto a2
	}
	j1 = m.G1
	j2 = m.G19
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	m.Env.PyErr_SetString(m, j3, j1+41256)
	a = m.M
a2:
	W = 0
	goto aH
cf:
	eL = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eL {
		goto l
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eM
	if eM != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	goto l
ca:
	kc = m.Env.PyObject_GetAttr(m, X, eS)
	a = m.M
	j = kc
	goto cb
cc:
	eU = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eU {
		goto a3
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eV
	if eV != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
a3:
	eW = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eW {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = eW + 1
cW:
	eX = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[24])))
	cl = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[39])))
	kf = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, ke, cl, kf)
	a = m.M
	if aO == 0 {
		goto cX
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eY {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = eY + 1
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aO
	aP = aO
cZ:
	kl = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[40])))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+16))
	km = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(km)+72))
	if e2 == 0 {
		goto c0
	}
	kn = m.T0[e2].(func(*base.Module, int32, int32) int32)(m, cn, e1)
	a = m.M
	Y = kn
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Y
	kp = m.G1
	if Y != 0 {
		goto c2
	}
	q = l1
	r = j
	s = ck
	t = aN
	u = kp + 1651
	goto c
cX:
	eZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eZ == 0 {
		goto a4
	}
	kg = m.G18
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	ki = m.Env.PyErr_GivenExceptionMatches(m, eZ, kh)
	a = m.M
	if ki != 0 {
		goto c3
	}
	e0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e0
	kj = m.G1
	q = l1
	r = j
	s = e0
	t = aN
	u = kj + 1651
	goto c
a4:
	cm = Fn7381(m, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cm
	kk = m.G1
	if cm != 0 {
		aP = cm
		goto cZ
	}
	q = l1
	r = j
	s = ck
	t = aN
	u = kk + 1651
	goto c
c3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a4
c0:
	ko = m.Env.PyObject_GetAttr(m, cn, e1)
	a = m.M
	Y = ko
	goto c1
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aP
	kq = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	ap = m.Env.PyObject_VectorcallMethod(m, kr, b+44, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ap
	e3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < e3 {
		goto a5
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = e4
	if e4 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
a5:
	e5 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < e5 {
		goto a6
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = e6
	if e6 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	e7 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < e7 {
		goto a7
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = e8
	if e8 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	e9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < e9 {
		goto a8
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fa
	if fa != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
a8:
	fb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fb
	ks = m.G1
	if ap == 0 {
		d = l1
		e = fb
		f = aN
		g = ks + 1651
		goto a
	}
	fc = Fn7613(m, l0, ap, b+108)
	a = m.M
	fd = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fd {
		goto a9
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fe
	if fe != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
a9:
	ff = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ff
	kt = m.G1
	if fc == 1 {
		goto c4
	}
	if fc != 0 {
		ah = l1
		z = ff
		ai = 445
		aj = kt + 1651
		goto e
	}
	fi = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fi
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	h = fi
	goto R
c4:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bs == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	fg = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < fg {
		goto ab
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = fh
	if fh != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	az = b
	goto g
ba:
	m.Env.X_Py_Dealloc(m, fI)
	a = m.M
	aW = fJ
	aX = fK
	aY = fL
	goto k
bX:
	fG = fv + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fG
	fH = b + 104
	if fG != 0 {
		aW = aT
		aX = fH
		aY = aU
		goto k
	}
	fI = h
	fJ = aT
	fK = fH
	fL = aU
	goto ba
bU:
	l = m.Env.PyObject_GetIter(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l
	kE = m.G1
	bv = 445
	if l != 0 {
		goto c5
	}
	d = l1
	e = 0
	f = bv
	g = kE + 1651
	goto a
c6:
	aR = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aR
	ft = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ft {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = ft + 1
c7:
	aS = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aS
	fu = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fu {
		aT = aR
		aU = aS
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = fu + 1
	aT = aR
	aU = aS
	goto aC
aB:
	if aQ < 3 {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	fq = m.G1
	kx = m.G26
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	kz = m.Env.PyErr_Format(m, ky, fq+99663, b)
	a = m.M
	c3 = fq + 1651
	goto s
bT:
	fp = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if fp == 2 {
		goto c6
	}
	aQ = fp
	goto aB
c8:
	kA = m.G1
	co = 0
	fr = 445
	if !(co <= aQ) {
		d = l1
		e = co
		f = fr
		g = kA + 1651
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aQ
	cp = m.G1
	if aQ == 1 {
		goto c9
	}
	fs = 20997
da:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cp + fs
	kB = m.G26
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	kD = m.Env.PyErr_Format(m, kC, cp+42843, b+16)
	a = m.M
	d = l1
	e = co
	f = fr
	g = cp + 1651
	goto a
c9:
	fs = 100125
	goto da
c5:
	fw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fw {
		goto bb
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fx
	if fx != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bb:
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cq
	kF = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(kF)+112))
	aq = m.T0[cr].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aq
	if aq == cq {
		fy = cq
		goto db
	}
	aV = m.T0[cr].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aV
	if aV != 0 {
		goto dc
	}
	fy = 1
db:
	fz = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fz {
		goto bc
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fA
	if fA != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bc:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bw
	kG = m.G1
	kH = Fn7591(m)
	a = m.M
	if kH != bw {
		d = l1
		e = bw
		f = bv
		g = kG + 1651
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fy
	cs = m.G1
	if aq != 0 {
		goto dd
	}
	fF = 20997
de:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cs + fF
	kL = m.G26
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	kN = m.Env.PyErr_Format(m, kM, cs+42843, b+32)
	a = m.M
	d = l1
	e = bw
	f = bv
	g = cs + 1651
	goto a
dc:
	kI = m.G1
	fB = 0
	kJ = m.T0[cr].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	kK = Fn7602(m, kJ)
	a = m.M
	if !(fB <= kK) {
		d = l1
		e = fB
		f = bv
		g = kI + 1651
		goto a
	}
	fC = *(*int32)(unsafe.Add(a, uint32(l)))
	if !(fC <= 1073741823) {
		aW = aq
		aX = b + 100
		aY = aV
		goto k
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fD
	fE = b + 100
	if fD == 0 {
		fI = l
		fJ = aq
		fK = fE
		fL = aV
		goto ba
	}
	aW = aq
	aX = fE
	aY = aV
	goto k
dd:
	fF = 100125
	goto de
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Z
	fN = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fN {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = fN + 1
df:
	cv = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cv
	fO = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < fO {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = fO + 1
dg:
	kQ = m.Env.PyException_GetTraceback(m, Z)
	a = m.M
	cw = kQ
	goto b1
b2:
	fS = m.Env.PyErr_Occurred(m)
	a = m.M
	if fS == 0 {
		goto bd
	}
	kT = m.G18
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	kV = m.Env.PyErr_GivenExceptionMatches(m, fS, kU)
	a = m.M
	if kV != 0 {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	goto i
bd:
	cy = Fn7381(m, cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cy
	if cy == 0 {
		goto i
	}
	aa = cy
	goto b4
dh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bd
b5:
	kZ = m.Env.PyObject_GetAttr(m, aa, fT)
	a = m.M
	x = kZ
	goto b6
b7:
	bx = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(x)+8))
	fX = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < fX {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = fX + 1
di:
	fY = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < fY {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = fY + 1
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = by
	fZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fZ {
		goto be
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = f0
	if f0 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
be:
	ar = by
	as = bx
	f1 = b + 44
	f2 = 2
	goto b8
b9:
	f4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < f4 {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = f4 + 1
dk:
	f5 = m.Env.PyObject_Vectorcall(m, ar, f1, f2, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f5
	if as == 0 {
		goto ac
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < f6 {
		goto ac
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = f7
	if f7 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	f8 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < f8 {
		goto bf
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = f9
	if f9 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	ga = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ga {
		goto bg
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = gb
	if gb != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bg:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cz
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if f5 == cz {
		a8 = cz
		a9 = a0
		goto ah
	}
	gc = Fn7613(m, l0, a0, b+108)
	a = m.M
	gd = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gd {
		goto bh
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = ge
	if ge != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bh:
	if gc == 1 {
		goto dl
	}
	if gc != 0 {
		goto i
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	k6 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	cA = k5
	at = k6
	goto N
dl:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cw
	k7 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = k7
	k8 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = k8
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bz == 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	gf = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gf {
		goto ad
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = gg
	if gg != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	az = b
	goto g
bS:
	li = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[42])))
	gE = m.Env.X_PyObject_GC_New(m, lj)
	a = m.M
	if gE != 0 {
		bQ = gE
		goto ai
	}
	cD = 0
	gF = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gF {
		aA = b
		aB = cD
		goto f
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gG
	if gG != 0 {
		aA = b
		aB = cD
		goto f
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	aA = b
	aB = cD
	goto f
bH:
	bD = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(y)+8))
	gJ = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gJ {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = gJ + 1
dm:
	gK = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < gK {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = gK + 1
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bE
	gL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gL {
		goto bi
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gM
	if gM != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bi:
	a1 = bE
	cE = bD
	gN = 1
	gO = b + 44
	goto bI
bK:
	bF = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(A)+12))
	gW = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < gW {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = gW + 1
do:
	gX = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < gX {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = gX + 1
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bF
	gY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gY {
		goto bj
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gZ
	if gZ != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bj:
	a3 = bF
	cH = cG
	g0 = b + 44
	g1 = 1
	goto bL
bN:
	hd = Fn7613(m, l0, a5, b+108)
	a = m.M
	he = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < he {
		goto bk
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = hf
	if hf != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	lw = m.G1
	if hd == 1 {
		goto dq
	}
	if hd != 0 {
		ac = k
		au = K
		cM = hc
		cN = lw + 1651
		goto H
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	hg = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < hg {
		goto bl
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = hh
	if hh != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	lH = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bH = k
	L = K
	a6 = lI
	cK = 452
	cL = lH + 1651
	goto as
dq:
	lx = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = lx
	ly = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ly
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 452
	lz = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = lz
	lA = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = lA
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	lB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = lB
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = K
	lC = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = lC
	lD = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = lD
	lE = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = lE + 1651
	lF = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = lF
	lG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = lG
	Fn7398(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	az = b
	goto g
bF:
	lQ = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	cR = lQ
	goto bG
bx:
	mk = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	ml = *(*int32)(unsafe.Add(a, uint32(mk)+84))
	if -1 < ml {
		goto m
	}
	if -1 < h7 {
		goto m
	}
	mm = *(*int32)(unsafe.Add(a, uint32(ag)+84))
	if mm&1073741824 == 0 {
		goto m
	}
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(O)+87)))
	if mn&64 == 0 {
		goto m
	}
	cW = *(*int32)(unsafe.Add(a, uint32(ag)+172))
	if cW == 0 {
		goto dr
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(cW)+8))
	if h8 < 1 {
		n = N
		o = bT
		goto d
	}
	cX = cW + 16
	h9 = h8
ds:
	mo = *(*int32)(unsafe.Add(a, uint32(cX)))
	if mo == O {
		goto v
	}
	ia = h9 + -1
	if ia == 0 {
		n = N
		o = bT
		goto d
	}
	cX = cX + 4
	h9 = ia
	goto ds
m:
	mq = m.Env.PyErr_GivenExceptionMatches(m, ag, O)
	a = m.M
	cZ = mq
	goto af
dr:
	cY = ag
dt:
	if cY == 0 {
		goto du
	}
	ib = *(*int32)(unsafe.Add(a, uint32(cY)+128))
	if ib != O {
		cY = ib
		goto dt
	}
	goto v
du:
	mp = m.G21
	cZ = base.B2i32(O == mp)
	goto af
by:
	id = m.Env.PyErr_Occurred(m)
	a = m.M
	if id == 0 {
		goto bm
	}
	mt = m.G18
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	mv = m.Env.PyErr_GivenExceptionMatches(m, id, mu)
	a = m.M
	if mv != 0 {
		goto dv
	}
	n = N
	o = 449
	goto d
bm:
	ie = Fn7381(m, c0)
	a = m.M
	if ie != 0 {
		C = ie
		goto ag
	}
	n = N
	o = 449
	goto d
dv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bm
bz:
	mz = m.Env.PyObject_GetAttr(m, C, ig)
	a = m.M
	D = mz
	goto bA
bB:
	ij = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ij {
		goto bn
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ik
	if ik != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bn:
	mA = *(*int32)(unsafe.Add(a, uint32(D)+4))
	mB = m.G23
	if mA == mB {
		goto dw
	}
	ay = 0
	bb = D
	ip = b + 48
	iq = -2147483647
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ay
	mC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mC
	mD = Fn7365(m, bb, ip, iq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = mD
	if ay == 0 {
		goto ae
	}
	ir = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ir {
		goto ae
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = is
	if is != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ae:
	it = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < it {
		goto bo
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = iu
	if iu != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bo:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bV != 0 {
		goto dy
	}
	n = 0
	o = ii
	goto d
dw:
	c1 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	il = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < il {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = il + 1
dz:
	im = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < im {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = im + 1
dA:
	in = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < in {
		goto bp
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = io
	if io != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bp:
	ay = c2
	bb = c1
	ip = b + 44
	iq = 2
	goto dx
dy:
	iv = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < iv {
		goto bq
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = iw
	if iw != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
bq:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bc
	mE = m.Env.PyThreadState_Get(m)
	a = m.M
	mF = *(*int32)(unsafe.Add(a, uint32(b)+104))
	mG = *(*int32)(unsafe.Add(a, uint32(b)+100))
	mH = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn7405(m, mE, mF, mG, mH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bc
	n = bc
	o = 450
	goto d
bC:
	mK = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(bX)))
	if !(iC <= 1073741823) {
		q = l1
		r = bZ
		s = n
		t = o
		u = mK + 1651
		goto c
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = iD
	mL = m.G1
	if iD != 0 {
		q = l1
		r = bZ
		s = n
		t = o
		u = mL + 1651
		goto c
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
	mM = m.G1
	q = l1
	r = bZ
	s = n
	t = o
	u = mM + 1651
	goto c
}
func Fn7676(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d0, kt, b, c, bQ, ku, kv, d1, kw, kx, ky, d2, kz, cx, kA, a3 int32
	var d3, d4, kB, kC, kD, d5, d6, cy, kE, kF, d7, d8, d9, ea, kG, kH int32
	var eb, ec, ed, ee, cz, kI, kJ, ef, kK, kL, Q, kM, kN, cA, cB, eg int32
	var eh, ei, ej, a4, aS, ek, el, kO, kP, em, en, eo, ep, eq, R, er int32
	var kQ, bR, kR, es, kS, et, kT, kU, S, eu, kV, kW, ev, kX, kY, kZ int32
	var aT, cC, ew, ex, k0, k1, k2, k3, k4, n, ey, ez, eA, eB, eC, k5 int32
	var k6, eD, eE, bS, eF, k7, eG, cD, eH, eI, a5, k8, k9, la, lb, cE int32
	var eJ, eK, eL, lc, ld, le, bT, eM, cF, eN, eO, cG, eP, a6, a7, eQ int32
	var eR, z, eS, eT, lf, cH, W, a8, eU, lg, lh, eV, eW, eX, eY, eZ int32
	var a9, ba, li, lj, I, lk, e0, cI, ll, e1, lm, ln, x, e2, lo, lp int32
	var lq, e3, e4, e5, cJ, lr, bU, cK, e6, X, ls, lt, cL, cM, e7, e8 int32
	var e9, fa, bV, aU, fb, fc, lu, ak, fd, fe, ff, fg, fh, fi, fj, fk int32
	var cN, fl, fm, fn, al, cO, lv, fo, lw, lx, ly, lz, lA, lB, lC, lD int32
	var lE, lF, lG, lH, bb, aV, lI, lJ, aW, fp, fq, lK, fr, lL, lM, lN int32
	var fs, ft, aX, lO, lP, fu, fv, am, lQ, fw, lR, lS, lT, fx, fy, cP int32
	var fz, lU, T, J, cQ, fA, fB, lV, lW, lX, cR, fC, lY, lZ, l3, l4 int32
	var fD, cS, l5, fE, l6, l7, an, fF, l8, l9, ma, fG, fH, mb, mc, cT int32
	var cU, fI, fJ, fK, fL, fM, cV, bc, fN, bd, fO, fP, fQ, fR, fS, fT int32
	var fU, fV, cW, fW, fX, md, me, cX, fY, mf, K, U, fZ, f0, mg, mh int32
	var mi, f1, f2, mj, mk, ml, f3, mm, mn, mo, mp, mq, mr, cY, cZ, f4 int32
	var f5, f6, f7, f8, c0, f9, be, bf, ga, gb, gc, gd, ge, gf, gg, gh int32
	var c1, gi, gj, bg, gk, ms, mt, gl, gm, bW, mu, gn, gp, c2, c3, c4 int32
	var bX, d, L, bY, gq, bh, E, mv, mw, gr, mx, c5, gs, c6, gt, c7 int32
	var gu, c8, gv, o, c9, gw, my, mz, gx, gy, bZ, gz, mA, gA, da, gB int32
	var gC, mB, mC, mD, gD, bi, mE, mF, mG, mH, db, gE, gF, gG, mI, mJ int32
	var mK, b0, gH, dc, gI, gJ, dd, gK, bj, bk, gL, gM, A, gN, gO, mL int32
	var de, ao, bl, gP, mM, mN, gQ, gR, gS, gT, gU, bm, bn, b1, gV, gW int32
	var b2, gX, gY, df, gZ, mO, y, bo, B, g0, g1, g2, mP, mQ, mR, dg int32
	var g3, mS, Y, mT, mU, bp, bq, g4, g5, dh, di, g6, g7, Z, ap, b3 int32
	var b4, mV, mW, aY, g8, g9, ha, hb, mX, mY, mZ, hc, hd, he, m0, m1 int32
	var m2, m3, m4, m5, br, bs, hf, hg, dj, dk, hh, hi, aa, aq, b5, b6 int32
	var bt, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, b7, hu, hv, dl int32
	var hw, hx, aZ, hy, m6, m7, m8, dm, bu, hz, hA, hB, hC, hD, hE, b8 int32
	var hF, hG, dn, hH, hI, hJ, m9, na, hK, V, hL, do, hM, nb, nc, N int32
	var nd, hN, dp, ne, hO, nf, ng, F, hP, hQ, hR, nh, hS, hT, b9, dq int32
	var hU, ar, hV, hW, ni, nj, bv, hX, hY, hZ, h0, h1, h2, h3, h4, h5 int32
	var ca, h6, h7, nk, nl, bw, nm, nn, no, np, h8, h9, ia, nq, ib, dr int32
	var nr, ic, ns, nt, v, ds, nu, id, ie, nv, nw, nx, ny, nz, nA, nB int32
	var nC, nD, nE, nF, cb, ig, nG, dt, cc, ih, O, ii, nH, nI, nJ, ij int32
	var bx, ik, il, im, nK, nL, by, in, io, cd, bz, ip, iq, du, dv, nM int32
	var ir, a0, nN, is, it, iu, dw, iv, iw, dx, ix, nO, C, G, iy, dy int32
	var iz, nP, nQ, nR, iA, nS, nT, nU, nV, iB, nW, nX, nY, nZ, n0, n1 int32
	var bA, bB, iC, iD, dz, dA, iE, iF, ab, ce, as, cf, bC, iG, iH, iI int32
	var iJ, iK, iL, iM, iN, iO, iP, iQ, cg, iR, iS, dB, iT, iU, iV, dC int32
	var iW, n2, D, ch, H, iX, iY, iZ, n3, n4, n5, i0, i1, n6, n7, n8 int32
	var i2, n9, oa, ob, oc, od, oe, bD, bE, i3, i4, dD, dE, i5, i6, ci int32
	var ac, at, cj, bF, i7, i8, i9, ja, jb, jc, jd, je, jf, jg, jh, ck int32
	var ji, jj, dF, jk, jl, jm, jn, dG, jo, of, u, cl, w, dH, cm, jp int32
	var og, oh, oi, au, dI, oj, jq, ok, ol, om, on, oo, op, oq, or, os int32
	var ot, ou, ov, bG, ad, ow, jr, ox, js, a1, jt, ju, a2, jv, jw, jx int32
	var jy, oy, oz, oA, jz, jA, jB, oB, oC, oD, oE, oF, oG, dJ, dK, jC int32
	var jD, jE, jF, jG, jH, bH, dL, bI, jI, jJ, jK, jL, jM, jN, jO, jP int32
	var dM, jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ, oH, j0, j1, oI, oJ int32
	var oK, av, aw, ax, ay, cn, j2, j3, j4, j5, oL, dN, dO, dP, dQ, dR int32
	var dS, j6, j7, j8, j9, dT, oM, ka, kb, oN, oO, oP, co, cp, cq, kc int32
	var cr, cs, ct, cu, cv, kd, bJ, bK, bL, bM, bN, az, bO, ke, kf, dU int32
	var dV, dW, dX, dY, dZ, aA, aB, aC, aD, aE, aF, kg, kh, p, q, r int32
	var s, t, aG, aH, aI, aJ, aK, ki, kj, e, f, g, h, aL, aM, aN int32
	var aO, aP, aQ, aR, kk, kl, ae, af, ag, ah, ai, aj, km, kn, ko, kp int32
	var i, k, j, l, oQ, kq, bP, cw, P, oR, kr, ks int32
	_, _, _, _, _, _ = lb, le, mH, mK, oK, oP
	d0 = 0
	kt = m.G0
	b = kt - 128
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d0
	bQ = b + 100
	ku = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ku {
	case 0:
		goto bw
	case 1:
		goto bx
	case 2:
		goto by
	case 3:
		goto bz
	case 4:
		goto bA
	case 5:
		goto bB
	case 6:
		goto bC
	case 7:
		goto bD
	case 8:
		goto bE
	default:
		kr = b
		ks = d0
	}
bF:
	m.G0 = kr + 128
	return ks
d:
	oR = *(*int32)(unsafe.Add(a, uint32(P)+124))
	kr = P
	ks = oR
	goto bF
m:
	*(*int32)(unsafe.Add(a, uint32(bP)+56)) = -1
	Fn7387(m, bP)
	a = m.M
	P = cw
	goto d
b:
	oQ = *(*int32)(unsafe.Add(a, uint32(k)+88))
	if oQ == 0 {
		bP = i
		cw = j
		goto m
	}
	Fn7614(m, 0)
	a = m.M
	kq = m.G1
	Fn7374(m, kq+19839, l, kq+1651)
	a = m.M
	bP = i
	cw = j
	goto m
g:
	if ah == 0 {
		goto u
	}
	km = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < km {
		goto u
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = kn
	if kn != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
u:
	if aj == 0 {
		i = ae
		k = af
		j = ag
		l = ai
		goto b
	}
	ko = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ko {
		i = ae
		k = af
		j = ag
		l = ai
		goto b
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = kp
	if kp != 0 {
		i = ae
		k = af
		j = ag
		l = ai
		goto b
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	i = ae
	k = af
	j = ag
	l = ai
	goto b
h:
	kk = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < kk {
		ae = aL
		af = aM
		ag = aN
		ah = aO
		ai = aP
		aj = aR
		goto g
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = kl
	if kl != 0 {
		ae = aL
		af = aM
		ag = aN
		ah = aO
		ai = aP
		aj = aR
		goto g
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	ae = aL
	af = aM
	ag = aN
	ah = aO
	ai = aP
	aj = aR
	goto g
a:
	if g == 0 {
		ae = l0
		af = l1
		ag = b
		ah = e
		ai = f
		aj = h
		goto g
	}
	aL = l0
	aM = l1
	aN = b
	aO = e
	aP = f
	aQ = g
	aR = h
	goto h
i:
	ki = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ki {
		e = aG
		f = aH
		g = aJ
		h = aK
		goto a
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = kj
	if kj != 0 {
		e = aG
		f = aH
		g = aJ
		h = aK
		goto a
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	e = aG
	f = aH
	g = aJ
	h = aK
	goto a
c:
	if r == 0 {
		e = p
		f = q
		g = s
		h = t
		goto a
	}
	aG = p
	aH = q
	aI = r
	aJ = s
	aK = t
	goto i
j:
	kg = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < kg {
		p = aA
		q = aB
		r = aC
		s = aD
		t = aF
		goto c
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = kh
	if kh != 0 {
		p = aA
		q = aB
		r = aC
		s = aD
		t = aF
		goto c
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	p = aA
	q = aB
	r = aC
	s = aD
	t = aF
	goto c
V:
	if dY == 0 {
		p = dU
		q = dV
		r = dW
		s = dX
		t = dZ
		goto c
	}
	aA = dU
	aB = dV
	aC = dW
	aD = dX
	aE = dY
	aF = dZ
	goto j
k:
	ke = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ke {
		goto W
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = kf
	if kf != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
W:
	dU = bO
	dV = bK
	dW = bL
	dX = bM
	dY = bJ
	dZ = bN
	goto V
n:
	kd = 0
	bJ = cr
	bK = cs
	bL = ct
	bM = cu
	bN = kd
	az = cv
	bO = kd
	goto k
o:
	kc = 0
	cr = co
	cs = cp
	ct = kc
	cu = kc
	cv = cq
	goto n
X:
	j7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < j7 {
		goto Y
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = j8
	if j8 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
Y:
	j9 = 508
	dT = 0
	oM = Fn7591(m)
	a = m.M
	if oM == dT {
		goto bG
	}
	e = dT
	f = j9
	g = W
	h = 0
	goto a
v:
	dU = dQ
	dV = 514
	dW = dR
	dX = dS
	dY = T
	dZ = 0
	goto V
w:
	dQ = J
	dR = dP
	dS = 0
	goto v
x:
	dO = 0
	bJ = dN
	bK = 516
	bL = dO
	bM = dO
	bN = dO
	az = U
	bO = K
	goto k
e:
	j4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = j4
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	if 1073741823 < j5 {
		bP = l0
		cw = b
		goto m
	}
	oL = m.G5
	*(*int32)(unsafe.Add(a, uint32(oL))) = j5 + 1
	bP = l0
	cw = b
	goto m
Z:
	j3 = 0
	e = j3
	f = j2
	g = d
	h = j3
	goto a
f:
	cn = 0
	if ay == cn {
		p = cn
		q = av
		r = aw
		s = d
		t = ax
		goto c
	}
	bJ = cn
	bK = av
	bL = aw
	bM = d
	bN = ax
	az = ay
	bO = cn
	goto k
aa:
	jY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jY {
		goto ab
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = jZ
	if jZ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ab:
	oH = Fn7591(m)
	a = m.M
	if oH != 0 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jX
	j0 = m.G1
	if ao != 0 {
		goto bI
	}
	j1 = 20997
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j0 + j1
	oI = m.G26
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)))
	oK = m.Env.PyErr_Format(m, oJ, j0+42843, b+32)
	a = m.M
bH:
	av = 518
	aw = 0
	ax = 0
	ay = ao
	goto f
ac:
	jW = 0
	aG = jW
	aH = jT
	aI = jU
	aJ = jV
	aK = jW
	goto i
ad:
	m.Env.X_Py_Dealloc(m, jS)
	a = m.M
	goto e
p:
	gq = l2
	bh = bX
	E = bY
q:
	switch bh {
	case 0:
		goto bK
	case 1:
		goto bL
	case 2:
		goto bM
	default:
	}
	nl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = gq
	Fn7336(m, nl)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	nm = m.G9
	if bw == nm {
		goto ae
	}
	nn = m.G10
	if bw == nn {
		goto ae
	}
	no = m.G5
	if bw != no {
		goto bN
	}
ae:
	np = m.G9
	ia = base.B2i32(bw == np)
bO:
	if ia != 0 {
		goto bP
	}
	nq = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[40])))
	dr = *(*int32)(unsafe.Add(a, uint32(c)+44))
	nr = *(*int32)(unsafe.Add(a, uint32(dr)+4))
	ic = *(*int32)(unsafe.Add(a, uint32(nr)+72))
	if ic == 0 {
		goto bQ
	}
	ns = m.T0[ic].(func(*base.Module, int32, int32) int32)(m, dr, ib)
	a = m.M
	v = ns
bR:
	if v != 0 {
		goto bS
	}
	j2 = 524
	goto Z
y:
	bX = 0
	d = c2
	L = c3
	bY = c4
	goto p
bT:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+40))
	gk = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	ms = m.G31
	if gk == ms {
		goto bU
	}
	mt = m.G32
	if gk != mt {
		goto bV
	}
bU:
	gl = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gl {
		gm = 0
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = gl + 1
	gm = 0
bW:
	c2 = bg
	c3 = gm
	c4 = 0
	goto y
bX:
	fZ = 0
	f0 = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[43])))
	mh = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[44])))
	mi = m.Env.PyDict_SetItem(m, U, mg, mh)
	a = m.M
	if mi < fZ {
		dN = fZ
		goto x
	}
	f1 = 0
	f2 = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[45])))
	mk = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[46])))
	ml = m.Env.PyDict_SetItem(m, U, mj, mk)
	a = m.M
	if ml < f1 {
		dN = f1
		goto x
	}
	f3 = 0
	mm = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[47])))
	mo = m.G10
	mp = m.Env.PyDict_SetItem(m, U, mn, mo)
	a = m.M
	if mp < f3 {
		dN = f3
		goto x
	}
	mq = *(*int32)(unsafe.Add(a, uint32(K)+4))
	mr = m.G23
	if mq == mr {
		goto bY
	}
	f8 = b + 100
	c0 = 0
	f9 = -2147483647
	be = K
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = U
	bf = Fn7365(m, be, f8, f9)
	a = m.M
	Fn7336(m, c0)
	a = m.M
	ga = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ga {
		goto af
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gb
	if gb != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
af:
	gc = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gc {
		goto ag
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gd
	if gd != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
ag:
	ge = 516
	if bf == 0 {
		i = l0
		k = l1
		j = b
		l = ge
		goto b
	}
	gf = Fn7613(m, l0, bf, b+124)
	a = m.M
	gg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < gg {
		goto ah
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = gh
	if gh != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
ah:
	if gf == 1 {
		goto b0
	}
	if gf != 0 {
		i = l0
		k = l1
		j = b
		l = ge
		goto b
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	gi = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < gi {
		goto e
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = gj
	if gj == 0 {
		jS = c1
		goto ad
	}
	goto e
b1:
	Fn7398(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	P = b
	goto d
ai:
	md = *(*int32)(unsafe.Add(a, uint32(c)+24))
	me = m.G5
	if md != me {
		goto bT
	}
	cX = *(*int32)(unsafe.Add(a, uint32(c)+48))
	fY = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < fY {
		K = cX
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = fY + 1
	mf = *(*int32)(unsafe.Add(a, uint32(c)+48))
	K = mf
b2:
	U = m.Env.PyDict_New(m)
	a = m.M
	if U != 0 {
		goto bX
	}
	ae = l0
	af = l1
	ag = b
	ah = K
	ai = 516
	aj = 0
	goto g
z:
	kM = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	kN = m.G23
	if kM == kN {
		goto b3
	}
	a4 = Q
	aS = 0
	ek = b + 100
	el = -2147483647
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aS
	kO = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = kP
	em = Fn7365(m, a4, ek, el)
	a = m.M
	if aS == 0 {
		goto A
	}
	en = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < en {
		goto A
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eo
	if eo != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
A:
	ep = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ep {
		goto aj
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eq
	if eq != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aj:
	if em != 0 {
		goto b5
	}
	i = l0
	k = l1
	j = b
	l = 507
	goto b
ak:
	kK = *(*int32)(unsafe.Add(a, uint32(c)+64))
	kL = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bX = 2
	d = ef
	L = kK
	bY = kL
	goto p
al:
	bX = 3
	d = d9
	L = kH
	bY = kG
	goto p
b6:
	bX = 1
	d = d6
	L = kE
	bY = kF
	goto p
bE:
	if l2 != 0 {
		goto e
	}
	i = l0
	k = l1
	j = b
	l = 528
	goto b
bD:
	ee = *(*int32)(unsafe.Add(a, uint32(c)+56))
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cz
	if l2 == cz {
		goto b7
	}
	kI = *(*int32)(unsafe.Add(a, uint32(c)+64))
	kJ = *(*int32)(unsafe.Add(a, uint32(c)+60))
	c2 = ee
	c3 = kI
	c4 = kJ
	goto y
bC:
	ec = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ed
	if l2 != 0 {
		ef = ec
		goto ak
	}
	e = ed
	f = 526
	g = ec
	h = 0
	goto a
bB:
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ea = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ea
	if l2 != 0 {
		goto b8
	}
	e = ea
	f = 522
	g = d9
	h = 0
	goto a
bA:
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = d8
	if l2 != 0 {
		ef = d7
		goto ak
	}
	e = d8
	f = 520
	g = d7
	h = 0
	goto a
bz:
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cy
	if l2 == cy {
		goto b9
	}
	kE = *(*int32)(unsafe.Add(a, uint32(c)+64))
	kF = *(*int32)(unsafe.Add(a, uint32(c)+60))
	goto b6
by:
	if l2 != 0 {
		goto e
	}
	i = l0
	k = l1
	j = b
	l = 516
	goto b
bx:
	if l2 != 0 {
		goto ai
	}
	i = l0
	k = l1
	j = b
	l = 514
	goto b
bw:
	kv = m.G5
	if l2 == kv {
		goto ca
	}
	d1 = 499
	if l2 == 0 {
		i = l0
		k = l1
		j = b
		l = d1
		goto b
	}
	kw = m.G1
	kx = m.G15
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	m.Env.PyErr_SetString(m, ky, kw+54604)
	a = m.M
	i = l0
	k = l1
	j = b
	l = d1
	goto b
ca:
	d2 = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[24])))
	cx = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[49])))
	kA = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	a3 = m.Env.X_PyDict_GetItem_KnownHash(m, kz, cx, kA)
	a = m.M
	if a3 == 0 {
		goto cb
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < d3 {
		Q = a3
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = d3 + 1
	Q = a3
	goto z
cb:
	d4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d4 == 0 {
		goto am
	}
	kB = m.G18
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	kD = m.Env.PyErr_GivenExceptionMatches(m, d4, kC)
	a = m.M
	if kD != 0 {
		goto cc
	}
	i = l0
	k = l1
	j = b
	l = 507
	goto b
am:
	d5 = Fn7381(m, cx)
	a = m.M
	if d5 != 0 {
		Q = d5
		goto z
	}
	i = l0
	k = l1
	j = b
	l = 507
	goto b
cc:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto am
b9:
	e = cy
	f = 519
	g = d6
	h = 0
	goto a
b8:
	kG = *(*int32)(unsafe.Add(a, uint32(c)+60))
	kH = *(*int32)(unsafe.Add(a, uint32(c)+64))
	eb = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < eb {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = eb + 1
	goto al
b7:
	e = cz
	f = 527
	g = ee
	h = 0
	goto a
b3:
	cA = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	eg = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < eg {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = eg + 1
cd:
	eh = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < eh {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = eh + 1
ce:
	ei = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ei {
		goto an
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ej
	if ej != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
an:
	a4 = cA
	aS = cB
	ek = b + 96
	el = 2
	goto b4
b5:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = em
	R = *(*int32)(unsafe.Add(a, uint32(c)+44))
	er = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < er {
		bR = R
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = er + 1
	kQ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bR = kQ
cf:
	kR = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[50])))
	kS = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	et = *(*int32)(unsafe.Add(a, uint32(kS)+72))
	if et == 0 {
		goto cg
	}
	kT = m.T0[et].(func(*base.Module, int32, int32) int32)(m, bR, es)
	a = m.M
	S = kT
ch:
	if S != 0 {
		goto ci
	}
	jT = 509
	jU = R
	jV = 0
	goto ac
cg:
	kU = m.Env.PyObject_GetAttr(m, bR, es)
	a = m.M
	S = kU
	goto ch
ci:
	eu = *(*int32)(unsafe.Add(a, uint32(S)+4))
	kV = m.G11
	kW = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[51])))
	if eu == kV {
		goto cj
	}
	kX = m.G33
	if eu != kX {
		goto ck
	}
cj:
	kY = Fn7612(m, S, ev)
	a = m.M
	aT = kY
cl:
	if aT != 0 {
		goto cm
	}
	cC = 0
	aA = cC
	aB = 509
	aC = R
	aD = cC
	aE = S
	aF = cC
	goto j
ck:
	kZ = m.Env.PyObject_GetItem(m, S, ev)
	a = m.M
	aT = kZ
	goto cl
cm:
	ew = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ew {
		goto ao
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ex
	if ex != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ao:
	k0 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = k0
	k1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = k1
	k2 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = k2
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aT
	k3 = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	n = m.Env.PyObject_VectorcallMethod(m, k4, b+96, int32(-2147483643), int32(0))
	a = m.M
	ey = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ey {
		goto ap
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ez
	if ez != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ap:
	eA = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eA {
		goto aq
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eB
	if eB != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aq:
	if n == 0 {
		i = l0
		k = l1
		j = b
		l = 508
		goto b
	}
	eC = *(*int32)(unsafe.Add(a, uint32(n)+4))
	k5 = m.G32
	if eC == k5 {
		goto cn
	}
	k6 = m.G31
	if eC != k6 {
		goto co
	}
	eD = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if eD != 2 {
		a5 = eD
		goto ar
	}
	eE = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(eE)))
	eF = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < eF {
		eG = eE
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = eF + 1
	k7 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	eG = k7
cp:
	cD = *(*int32)(unsafe.Add(a, uint32(eG)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(cD)))
	if eH <= 1073741823 {
		eO = eH
		cG = cD
		eP = bS
		goto as
	}
	a6 = cD
	a7 = bS
at:
	eQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eQ {
		a9 = a6
		ba = a7
		goto r
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eR
	if eR == 0 {
		eX = a6
		eY = a7
		eZ = n
		goto au
	}
	a9 = a6
	ba = a7
r:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = a9
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ba
	li = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[53])))
	I = Fn7367(m, lj)
	a = m.M
	if I != 0 {
		goto cq
	}
	i = l0
	k = l1
	j = b
	l = 511
	goto b
au:
	m.Env.X_Py_Dealloc(m, eZ)
	a = m.M
	a9 = eX
	ba = eY
	goto r
cr:
	eS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eS {
		goto av
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eT
	if eT != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
av:
	lf = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(lf)+112))
	W = m.T0[cH].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	if W != 0 {
		goto cs
	}
	j6 = 0
	goto X
aw:
	co = 0
	cp = 508
	cq = n
	goto o
co:
	z = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if z != 0 {
		goto cr
	}
	goto aw
as:
	*(*int32)(unsafe.Add(a, uint32(cG))) = eO + 1
	a6 = cG
	a7 = eP
	goto at
ct:
	bT = *(*int32)(unsafe.Add(a, uint32(n)+16))
	eM = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < eM {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = eM + 1
cu:
	cF = *(*int32)(unsafe.Add(a, uint32(n)+20))
	eN = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741824 <= eN {
		a6 = cF
		a7 = bT
		goto at
	}
	eO = eN
	cG = cF
	eP = bT
	goto as
ar:
	if a5 < 3 {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	k8 = m.G1
	k9 = m.G26
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	lb = m.Env.PyErr_Format(m, la, k8+99663, b+48)
	a = m.M
	goto aw
cn:
	eI = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if eI == 2 {
		goto ct
	}
	a5 = eI
	goto ar
cv:
	cE = 0
	eJ = 508
	if a5 < cE {
		co = cE
		cp = eJ
		cq = n
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a5
	eK = m.G1
	if a5 == 1 {
		goto cw
	}
	eL = 20997
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eK + eL
	lc = m.G26
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	le = m.Env.PyErr_Format(m, ld, eK+42843, b+64)
	a = m.M
	co = cE
	cp = eJ
	cq = n
	goto o
cw:
	eL = 100125
	goto cx
cs:
	a8 = m.T0[cH].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	if a8 == 0 {
		j6 = 1
		goto X
	}
	eU = 0
	lg = m.T0[cH].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	lh = Fn7602(m, lg)
	a = m.M
	if !(eU <= lh) {
		aA = 0
		aB = 508
		aC = a8
		aD = W
		aE = z
		aF = eU
		goto j
	}
	eV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eV {
		a9 = a8
		ba = W
		goto r
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eW
	if eW != 0 {
		a9 = a8
		ba = W
		goto r
	}
	eX = a8
	eY = W
	eZ = z
	goto au
cq:
	lk = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[54])))
	cI = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ll = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(ll)+72))
	if e1 == 0 {
		goto cy
	}
	lm = m.T0[e1].(func(*base.Module, int32, int32) int32)(m, cI, e0)
	a = m.M
	x = lm
cz:
	if x != 0 {
		goto cA
	}
	e2 = 0
	aL = l0
	aM = l1
	aN = b
	aO = e2
	aP = 511
	aQ = I
	aR = e2
	goto h
cy:
	ln = m.Env.PyObject_GetAttr(m, cI, e0)
	a = m.M
	x = ln
	goto cz
cA:
	lo = *(*int32)(unsafe.Add(a, uint32(x)+4))
	lp = m.G31
	if lo != lp {
		goto ax
	}
	lq = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, x)
	a = m.M
	if lq == 0 {
		goto ax
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if e3 <= 1073741823 {
		goto cB
	}
	X = x
B:
	ls = *(*int32)(unsafe.Add(a, uint32(I)+4))
	lt = m.G23
	if ls == lt {
		goto cC
	}
	bV = 0
	aU = I
	fb = -2147483648
	fc = b + 100
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bV
	lu = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[55])))
	if ak == 0 {
		fl = X
		fm = bV
		fn = aU
		goto cE
	}
	fd = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fd {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = fd + 1
cF:
	fe = m.Env.PyObject_Vectorcall(m, aU, fc, fb, ak)
	a = m.M
	Fn7336(m, bV)
	a = m.M
	ff = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ff {
		goto ay
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fg
	if fg != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ay:
	fh = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fh {
		goto az
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fi
	if fi != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
az:
	fj = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fj {
		goto aA
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fk
	if fk != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aA:
	if fe != 0 {
		goto cG
	}
	cN = 0
	fl = cN
	fm = cN
	fn = cN
cE:
	p = fl
	q = 511
	r = fm
	s = fn
	t = 0
	goto c
aB:
	if 1073741823 < cK {
		X = bU
		goto B
	}
	e6 = cK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = e6
	if e6 != 0 {
		X = bU
		goto B
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	X = bU
	goto B
ax:
	e5 = m.Env.PySequence_List(m, x)
	a = m.M
	if e5 != 0 {
		goto cH
	}
	cJ = 0
	aA = cJ
	aB = 511
	aC = cJ
	aD = I
	aE = x
	aF = cJ
	goto j
cB:
	e4 = e3 + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = e4
	bU = x
	cK = e4
	goto aB
cH:
	lr = *(*int32)(unsafe.Add(a, uint32(x)))
	bU = e5
	cK = lr
	goto aB
cC:
	cL = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(I)+12))
	e7 = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < e7 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = e7 + 1
cI:
	e8 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < e8 {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = e8 + 1
cJ:
	e9 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < e9 {
		goto aC
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fa
	if fa != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aC:
	bV = cM
	aU = cL
	fb = 1
	fc = b + 96
	goto cD
cG:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = fe
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(al)+4))
	lv = m.G14
	if cO != lv {
		goto cK
	}
	fo = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fo {
		aV = al
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = fo + 1
	lw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bb = lw
C:
	if bb != 0 {
		aV = bb
		goto aD
	}
	i = l0
	k = l1
	j = b
	l = 512
	goto b
aD:
	lI = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[56])))
	aW = m.Env.PyUnicode_Concat(m, lJ, aV)
	a = m.M
	if aW != 0 {
		goto cL
	}
	co = 0
	cp = 512
	cq = aV
	goto o
cK:
	lx = m.G12
	if cO == lx {
		ly = m.G12
		lz = *(*int32)(unsafe.Add(a, uint32(ly)+44))
		lA = m.T0[lz].(func(*base.Module, int32) int32)(m, al)
		a = m.M
		bb = lA
		goto C
	}
	lB = m.G34
	if cO == lB {
		lC = m.G34
		lD = *(*int32)(unsafe.Add(a, uint32(lC)+44))
		lE = m.T0[lD].(func(*base.Module, int32) int32)(m, al)
		a = m.M
		bb = lE
		goto C
	}
	lF = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[57])))
	lH = m.Env.PyObject_Format(m, al, lG)
	a = m.M
	bb = lH
	goto C
cL:
	fp = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fp {
		goto aE
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fq
	if fq != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aE:
	lK = m.G1
	fr = 0
	lL = *(*int32)(unsafe.Add(a, uint32(c)+36))
	lM = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[51])))
	lN = m.Env.PyObject_SetItem(m, lL, lM, aW)
	a = m.M
	if !(fr <= lN) {
		aL = l0
		aM = l1
		aN = b
		aO = 0
		aP = 512
		aQ = aW
		aR = fr
		goto h
	}
	fs = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fs {
		goto aF
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ft
	if ft != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aF:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	lO = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	lP = m.G14
	if lO != lP {
		goto cM
	}
	fu = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fu {
		am = aX
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = fu + 1
	am = aX
aG:
	lQ = m.G1
	fw = 0
	lR = *(*int32)(unsafe.Add(a, uint32(c)+36))
	lS = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[58])))
	lT = m.Env.PyObject_SetItem(m, lR, lS, am)
	a = m.M
	if fw <= lT {
		goto cN
	}
	aL = l0
	aM = l1
	aN = b
	aO = 0
	aP = 513
	aQ = am
	aR = fw
	goto h
cM:
	fv = m.Env.PyObject_Str(m, aX)
	a = m.M
	if fv != 0 {
		am = fv
		goto aG
	}
	i = l0
	k = l1
	j = b
	l = 513
	goto b
cN:
	fx = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fx {
		goto aH
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fy
	if fy != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aH:
	cP = *(*int32)(unsafe.Add(a, uint32(c)+48))
	fz = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < fz {
		T = cP
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = fz + 1
	lU = *(*int32)(unsafe.Add(a, uint32(c)+48))
	T = lU
cO:
	J = m.Env.PyDict_New(m)
	a = m.M
	if J == 0 {
		cQ = 0
		dQ = cQ
		dR = cQ
		dS = cQ
		goto v
	}
	fA = 0
	fB = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[43])))
	lW = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[59])))
	lX = m.Env.PyDict_SetItem(m, J, lV, lW)
	a = m.M
	if lX < fA {
		dP = fA
		goto w
	}
	cR = 0
	fC = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[60])))
	lZ = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[61])))
	l3 = m.Env.PyDict_SetItem(m, J, lY, lZ)
	a = m.M
	if l3 < cR {
		dP = cR
		goto w
	}
	l4 = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[62])))
	cS = *(*int32)(unsafe.Add(a, uint32(c)+36))
	l5 = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	fE = *(*int32)(unsafe.Add(a, uint32(l5)+72))
	if fE == 0 {
		goto cP
	}
	l6 = m.T0[fE].(func(*base.Module, int32, int32) int32)(m, cS, fD)
	a = m.M
	an = l6
cQ:
	if an == 0 {
		dP = cR
		goto w
	}
	fF = 0
	l8 = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[50])))
	ma = m.Env.PyDict_SetItem(m, J, l9, an)
	a = m.M
	if fF <= ma {
		goto cR
	}
	dQ = J
	dR = an
	dS = fF
	goto v
cP:
	l7 = m.Env.PyObject_GetAttr(m, cS, fD)
	a = m.M
	an = l7
	goto cQ
cR:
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
	mb = *(*int32)(unsafe.Add(a, uint32(T)+4))
	mc = m.G23
	if mb == mc {
		goto cS
	}
	fM = b + 100
	cV = 0
	bc = T
	fN = -2147483647
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	bd = Fn7365(m, bc, fM, fN)
	a = m.M
	Fn7336(m, cV)
	a = m.M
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
	fQ = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fQ {
		goto aK
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fR
	if fR != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aK:
	fS = 514
	if bd == 0 {
		i = l0
		k = l1
		j = b
		l = fS
		goto b
	}
	fT = Fn7613(m, l0, bd, b+124)
	a = m.M
	fU = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fU {
		goto aL
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fV
	if fV != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aL:
	if fT == 1 {
		goto b1
	}
	if fT != 0 {
		i = l0
		k = l1
		j = b
		l = fS
		goto b
	}
	cW = *(*int32)(unsafe.Add(a, uint32(b)+124))
	fW = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < fW {
		goto aM
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = fX
	if fX != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	goto ai
cS:
	cT = *(*int32)(unsafe.Add(a, uint32(T)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(T)+12))
	fI = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < fI {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = fI + 1
cU:
	fJ = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < fJ {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = fJ + 1
cV:
	fK = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fK {
		goto aN
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fL
	if fL != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aN:
	fM = b + 96
	cV = cU
	bc = cT
	fN = 2
	goto cT
bY:
	cY = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(K)+12))
	f4 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < f4 {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = f4 + 1
cW:
	f5 = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < f5 {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = f5 + 1
cX:
	f6 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < f6 {
		goto aO
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = f7
	if f7 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aO:
	f8 = b + 96
	c0 = cZ
	f9 = 2
	be = cY
	goto bZ
b0:
	Fn7398(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	P = b
	goto d
bV:
	bW = m.Env.PyObject_GetIter(m, bg)
	a = m.M
	if bW == 0 {
		i = l0
		k = l1
		j = b
		l = 518
		goto b
	}
	mu = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	gn = *(*int32)(unsafe.Add(a, uint32(mu)+112))
	if gn != 0 {
		c2 = bW
		c3 = gn
		c4 = -1
		goto y
	}
	gp = 0
	aL = l0
	aM = l1
	aN = b
	aO = gp
	aP = 518
	aQ = bW
	aR = gp
	goto h
cY:
	bh = 0
	goto q
s:
	jm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jm {
		goto aP
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = jn
	if jn != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aP:
	dG = *(*int32)(unsafe.Add(a, uint32(c)+48))
	jo = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < jo {
		u = dG
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(dG))) = jo + 1
	of = *(*int32)(unsafe.Add(a, uint32(c)+48))
	u = of
cZ:
	cl = 530
	w = m.Env.PyDict_New(m)
	a = m.M
	if w != 0 {
		goto c0
	}
	dH = 0
	p = dH
	q = cl
	r = u
	s = dH
	t = dH
	goto c
c1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
c2:
	dC = *(*int32)(unsafe.Add(a, uint32(c)+48))
	iW = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < iW {
		D = dC
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = iW + 1
	n2 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	D = n2
c3:
	ch = 527
	H = m.Env.PyDict_New(m)
	a = m.M
	if H != 0 {
		goto c4
	}
	iX = 0
	p = iX
	q = ch
	r = D
	s = d
	t = iX
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	bh = 2
	goto q
aQ:
	m.Env.X_Py_Dealloc(m, iV)
	a = m.M
	goto l
bM:
	hJ = 0
	m9 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	na = *(*int32)(unsafe.Add(a, uint32(c)+20))
	hK = Fn7664(m, m9, na)
	a = m.M
	if hJ <= hK {
		goto c5
	}
	e = hJ
	f = 521
	g = d
	h = 0
	goto a
bL:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	hy = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < hy {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = hy + 1
c6:
	m6 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = m6
	m7 = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aZ
	dm = 0
	bu = m.Env.PyObject_VectorcallMethod(m, m8, b+96, int32(-2147483646), dm)
	a = m.M
	hz = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < hz {
		goto aR
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = hA
	if hA != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aR:
	hB = 520
	if bu != 0 {
		goto c7
	}
	e = dm
	f = hB
	g = d
	h = 0
	goto a
bK:
	if L != 0 {
		goto c8
	}
	mv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mw = m.G31
	gr = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if mv != mw {
		goto c9
	}
	if gr <= E {
		goto s
	}
	mx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c5 = *(*int32)(unsafe.Add(a, uint32(mx+E<<2)))
	gs = *(*int32)(unsafe.Add(a, uint32(c5)))
	if gs < 1073741824 {
		c7 = c5
		gu = gs
		goto aS
	}
	c8 = c5
aT:
	o = c8
	c9 = E + 1
da:
	gw = *(*int32)(unsafe.Add(a, uint32(o)+4))
	my = m.G32
	if gw == my {
		goto db
	}
	mz = m.G31
	if gw != mz {
		goto dc
	}
	gx = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if gx != 2 {
		bi = gx
		goto aU
	}
	gy = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(gy)))
	gz = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < gz {
		gA = gy
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = gz + 1
	mA = *(*int32)(unsafe.Add(a, uint32(o)+12))
	gA = mA
dd:
	da = *(*int32)(unsafe.Add(a, uint32(gA)+4))
	gB = *(*int32)(unsafe.Add(a, uint32(da)))
	if gB <= 1073741823 {
		gJ = gB
		dd = da
		gK = bZ
		goto aV
	}
	bj = da
	bk = bZ
aW:
	gL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gL {
		bm = bj
		bn = bk
		goto t
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gM
	if gM == 0 {
		gS = o
		gT = bj
		gU = bk
		goto aX
	}
	bm = bj
	bn = bk
t:
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bn
	if b1 == 0 {
		goto D
	}
	gV = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < gV {
		goto D
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = gW
	if gW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
D:
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bm
	if b2 == 0 {
		goto E
	}
	gX = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < gX {
		goto E
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = gY
	if gY != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
E:
	df = *(*int32)(unsafe.Add(a, uint32(c)+48))
	gZ = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < gZ {
		y = df
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = gZ + 1
	mO = *(*int32)(unsafe.Add(a, uint32(c)+48))
	y = mO
de:
	bo = 519
	B = m.Env.PyDict_New(m)
	a = m.M
	if B != 0 {
		goto df
	}
	g0 = 0
	av = bo
	aw = g0
	ax = g0
	ay = y
	goto f
aX:
	m.Env.X_Py_Dealloc(m, gS)
	a = m.M
	bm = gT
	bn = gU
	goto t
dg:
	gN = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gN {
		goto aY
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gO
	if gO != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aY:
	mL = *(*int32)(unsafe.Add(a, uint32(A)+4))
	de = *(*int32)(unsafe.Add(a, uint32(mL)+112))
	ao = m.T0[de].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if ao != 0 {
		goto dh
	}
	jX = 0
	goto aa
aZ:
	e = o
	f = 518
	g = d
	h = 0
	goto a
dc:
	A = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if A != 0 {
		goto dg
	}
	goto aZ
aV:
	*(*int32)(unsafe.Add(a, uint32(dd))) = gJ + 1
	bj = dd
	bk = gK
	goto aW
di:
	b0 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	gH = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < gH {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = gH + 1
dj:
	dc = *(*int32)(unsafe.Add(a, uint32(o)+20))
	gI = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741824 <= gI {
		bj = dc
		bk = b0
		goto aW
	}
	gJ = gI
	dd = dc
	gK = b0
	goto aV
aU:
	if bi < 3 {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	mE = m.G1
	mF = m.G26
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	mH = m.Env.PyErr_Format(m, mG, mE+99663, b)
	a = m.M
	goto aZ
db:
	gD = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if gD == 2 {
		goto di
	}
	bi = gD
	goto aU
dl:
	gC = m.Env.PyErr_Occurred(m)
	a = m.M
	if gC == 0 {
		goto s
	}
	mB = m.G27
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	mD = Fn7411(m, gC, mC)
	a = m.M
	if mD != 0 {
		goto c1
	}
	j2 = 518
	goto Z
c8:
	gv = m.T0[L].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if gv == 0 {
		goto dl
	}
	o = gv
	c9 = E
	goto da
aS:
	*(*int32)(unsafe.Add(a, uint32(c7))) = gu + 1
	c8 = c7
	goto aT
c9:
	if gr <= E {
		goto s
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(d+E<<2+16)))
	gt = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < gt {
		c8 = c6
		goto aT
	}
	c7 = c6
	gu = gt
	goto aS
dk:
	db = 0
	gE = 518
	if bi < db {
		e = o
		f = gE
		g = d
		h = db
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bi
	gF = m.G1
	if bi == 1 {
		goto dm
	}
	gG = 20997
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gF + gG
	mI = m.G26
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	mK = m.Env.PyErr_Format(m, mJ, gF+42843, b+16)
	a = m.M
	e = o
	f = gE
	g = d
	h = db
	goto a
dm:
	gG = 100125
	goto dn
dh:
	bl = m.T0[de].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if bl == 0 {
		jX = 1
		goto aa
	}
	gP = 0
	mM = m.T0[de].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	mN = Fn7602(m, mM)
	a = m.M
	if !(gP <= mN) {
		bJ = bl
		bK = 518
		bL = A
		bM = d
		bN = 0
		az = ao
		bO = gP
		goto k
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gQ {
		bm = bl
		bn = ao
		goto t
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gR
	if gR != 0 {
		bm = bl
		bn = ao
		goto t
	}
	gS = A
	gT = bl
	gU = ao
	goto aX
df:
	g1 = 0
	g2 = m.G1
	mP = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[43])))
	mQ = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[44])))
	mR = m.Env.PyDict_SetItem(m, B, mP, mQ)
	a = m.M
	if mR < g1 {
		av = bo
		aw = B
		ax = g1
		ay = y
		goto f
	}
	dg = *(*int32)(unsafe.Add(a, uint32(c)+32))
	g3 = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < g3 {
		Y = dg
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = g3 + 1
	mS = *(*int32)(unsafe.Add(a, uint32(c)+32))
	Y = mS
do:
	mT = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	mU = m.G23
	if mT == mU {
		goto dp
	}
	Z = 0
	ap = Y
	b3 = -2147483646
	b4 = bQ
F:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Z
	mV = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = mV
	mW = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = mW
	aY = Fn7365(m, ap, b4, b3)
	a = m.M
	if Z == 0 {
		goto G
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < g8 {
		goto G
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = g9
	if g9 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
G:
	ha = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ha {
		goto a0
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hb
	if hb != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
a0:
	if aY != 0 {
		goto dq
	}
	av = bo
	aw = B
	ax = 0
	ay = y
	goto f
dp:
	bp = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	g4 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < g4 {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = g4 + 1
dr:
	g5 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < g5 {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = g5 + 1
ds:
	dh = 3
	di = b + 96
	g6 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < g6 {
		Z = bq
		ap = bp
		b3 = dh
		b4 = di
		goto F
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = g7
	if g7 != 0 {
		Z = bq
		ap = bp
		b3 = dh
		b4 = di
		goto F
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	Z = bq
	ap = bp
	b3 = dh
	b4 = di
	goto F
dq:
	mX = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[45])))
	mZ = m.Env.PyDict_SetItem(m, B, mY, aY)
	a = m.M
	if mZ < 0 {
		av = bo
		aw = B
		ax = aY
		ay = y
		goto f
	}
	hc = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < hc {
		goto a1
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = hd
	if hd != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
a1:
	he = 0
	m0 = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[47])))
	m2 = m.G9
	m3 = m.Env.PyDict_SetItem(m, B, m1, m2)
	a = m.M
	if m3 < he {
		av = bo
		aw = B
		ax = he
		ay = y
		goto f
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	m5 = m.G23
	if m4 == m5 {
		goto dt
	}
	aa = 0
	aq = y
	b5 = -2147483647
	b6 = bQ
H:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aa
	bt = Fn7365(m, aq, b6, b5)
	a = m.M
	if aa == 0 {
		goto I
	}
	hj = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hj {
		goto I
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hk
	if hk != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
I:
	hl = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hl {
		goto a2
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hm
	if hm != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
a2:
	hn = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hn {
		goto a3
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ho
	if ho != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
a3:
	hp = 519
	hq = 0
	if bt != 0 {
		goto du
	}
	e = hq
	f = hp
	g = d
	h = 0
	goto a
dt:
	br = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(y)+12))
	hf = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < hf {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = hf + 1
dv:
	hg = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < hg {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = hg + 1
dw:
	dj = 2
	dk = b + 96
	hh = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hh {
		aa = bs
		aq = br
		b5 = dj
		b6 = dk
		goto H
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hi
	if hi != 0 {
		aa = bs
		aq = br
		b5 = dj
		b6 = dk
		goto H
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	aa = bs
	aq = br
	b5 = dj
	b6 = dk
	goto H
du:
	hr = Fn7613(m, l0, bt, b+124)
	a = m.M
	hs = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < hs {
		goto a4
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = ht
	if ht != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
a4:
	if hr == 1 {
		goto dx
	}
	if hr != 0 {
		e = hq
		f = hp
		g = d
		h = 0
		goto a
	}
	dl = *(*int32)(unsafe.Add(a, uint32(b)+124))
	hw = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < hw {
		goto a5
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = hx
	if hx != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	bh = 1
	E = c9
	goto q
dx:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = c9
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b7 == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	hu = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < hu {
		goto J
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = hv
	if hv != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	P = b
	goto d
c7:
	hC = Fn7613(m, l0, bu, b+124)
	a = m.M
	hD = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < hD {
		goto a6
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = hE
	if hE != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
a6:
	if hC == 1 {
		goto dy
	}
	if hC != 0 {
		e = dm
		f = hB
		g = d
		h = 0
		goto a
	}
	dn = *(*int32)(unsafe.Add(a, uint32(b)+124))
	hH = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < hH {
		goto l
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = hI
	if hI != 0 {
		goto l
	}
	iV = dn
	goto aQ
dy:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = E
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b8 == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	hF = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < hF {
		goto K
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = hG
	if hG != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	P = b
	goto d
c5:
	if hK == 0 {
		goto c2
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+24))
	hL = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hL {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = hL + 1
dz:
	do = 522
	hM = 0
	nb = *(*int32)(unsafe.Add(a, uint32(c)+20))
	nc = *(*int32)(unsafe.Add(a, uint32(c)+52))
	N = Fn7663(m, nb, nc)
	a = m.M
	if N == 0 {
		cr = hM
		cs = do
		ct = 0
		cu = d
		cv = V
		goto n
	}
	nd = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[64])))
	dp = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ne = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	hO = *(*int32)(unsafe.Add(a, uint32(ne)+72))
	if hO == 0 {
		goto dA
	}
	nf = m.T0[hO].(func(*base.Module, int32, int32) int32)(m, dp, hN)
	a = m.M
	F = nf
dB:
	if F == 0 {
		cr = hM
		cs = do
		ct = N
		cu = d
		cv = V
		goto n
	}
	hP = 0
	hQ = Fn7664(m, N, F)
	a = m.M
	if hP <= hQ {
		goto dC
	}
	bJ = F
	bK = do
	bL = N
	bM = d
	bN = 0
	az = V
	bO = hP
	goto k
dA:
	ng = m.Env.PyObject_GetAttr(m, dp, hN)
	a = m.M
	F = ng
	goto dB
dC:
	if hQ == 0 {
		goto dD
	}
	hR = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hR {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = hR + 1
dE:
	nh = *(*int32)(unsafe.Add(a, uint32(F)))
	b9 = N
	dq = nh
dF:
	if 1073741823 < dq {
		ar = b9
		goto L
	}
	hU = dq + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hU
	if hU != 0 {
		ar = b9
		goto L
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	ar = b9
L:
	hV = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hV {
		goto a7
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = hW
	if hW != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ar
	ni = m.G1
	nj = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = V
	bv = m.Env.PyObject_VectorcallMethod(m, nj, b+96, int32(-2147483646), int32(0))
	a = m.M
	hX = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hX {
		goto a8
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hY
	if hY != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
a8:
	hZ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hZ {
		goto a9
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = h0
	if h0 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
a9:
	h1 = 522
	h2 = 0
	if bv != 0 {
		goto dG
	}
	e = h2
	f = h1
	g = d
	h = 0
	goto a
dD:
	hS = *(*int32)(unsafe.Add(a, uint32(F)))
	if !(hS <= 1073741823) {
		ar = F
		goto L
	}
	hT = hS + 1
	*(*int32)(unsafe.Add(a, uint32(F))) = hT
	b9 = F
	dq = hT
	goto dF
dG:
	h3 = Fn7613(m, l0, bv, b+124)
	a = m.M
	h4 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < h4 {
		goto ba
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = h5
	if h5 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
ba:
	if h3 == 1 {
		goto dH
	}
	if h3 != 0 {
		e = h2
		f = h1
		g = d
		h = 0
		goto a
	}
	nk = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	gq = nk
	bh = 3
	goto q
dH:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = E
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ca == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	h6 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < h6 {
		goto M
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = h7
	if h7 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	P = b
	goto d
bP:
	du = 525
	dv = 0
	nM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ir = m.Env.PyObject_Size(m, nM)
	a = m.M
	if ir != -1 {
		goto dI
	}
	e = 0
	f = du
	g = d
	h = dv
	goto a
bQ:
	nt = m.Env.PyObject_GetAttr(m, dr, ib)
	a = m.M
	v = nt
	goto bR
dJ:
	e = h8
	f = 523
	g = d
	h = 0
	goto a
bN:
	h8 = 0
	h9 = m.Env.PyObject_IsTrue(m, bw)
	a = m.M
	if h9 < h8 {
		goto dJ
	}
	ia = h9
	goto bO
bS:
	ds = *(*int32)(unsafe.Add(a, uint32(v)+4))
	nu = m.G14
	if ds != nu {
		goto dK
	}
	id = *(*int32)(unsafe.Add(a, uint32(v)))
	if id <= 1073741823 {
		goto dL
	}
	O = v
N:
	ii = m.G1
	nH = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = nH
	nI = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = nI
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = O
	nJ = *(*int32)(unsafe.Add(a, uint32(O)+8))
	ij = *(*int32)(unsafe.Add(a, uint32(O)+16))
	bx = Fn7641(m, b+96, 3, nJ+39, ij<<25>>31+int32(uint32(ij)>>2)&7)
	a = m.M
	if bx != 0 {
		goto dM
	}
	jT = 524
	jU = O
	jV = d
	goto ac
bb:
	if 1073741823 < dt {
		O = cc
		goto N
	}
	ih = dt + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ih
	if ih != 0 {
		O = cc
		goto N
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	O = cc
	goto N
dK:
	nv = m.G12
	if ds != nv {
		goto dN
	}
	nw = m.G12
	nx = *(*int32)(unsafe.Add(a, uint32(nw)+44))
	ny = m.T0[nx].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	cb = ny
bc:
	if cb != 0 {
		goto dO
	}
	ig = 0
	cr = ig
	cs = 524
	ct = ig
	cu = d
	cv = v
	goto n
dL:
	ie = id + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = ie
	dt = ie
	cc = v
	goto bb
dN:
	nz = m.G34
	if ds == nz {
		nA = m.G34
		nB = *(*int32)(unsafe.Add(a, uint32(nA)+44))
		nC = m.T0[nB].(func(*base.Module, int32) int32)(m, v)
		a = m.M
		cb = nC
		goto bc
	}
	nD = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[57])))
	nF = m.Env.PyObject_Format(m, v, nE)
	a = m.M
	cb = nF
	goto bc
dO:
	nG = *(*int32)(unsafe.Add(a, uint32(v)))
	dt = nG
	cc = cb
	goto bb
dM:
	ik = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ik {
		goto bd
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = il
	if il != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bd:
	im = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = im
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bx
	nK = m.G6
	nL = *(*int32)(unsafe.Add(a, uint32(nK)))
	by = Fn7365(m, nL, b+92, -2147483647)
	a = m.M
	in = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < in {
		goto be
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = io
	if io != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
be:
	cd = 524
	if by == 0 {
		e = im
		f = cd
		g = d
		h = 0
		goto a
	}
	bz = 0
	Fn7410(m, by, bz, bz)
	a = m.M
	ip = *(*int32)(unsafe.Add(a, uint32(by)))
	if !(ip <= 1073741823) {
		e = bz
		f = cd
		g = d
		h = 0
		goto a
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = iq
	if iq != 0 {
		e = bz
		f = cd
		g = d
		h = 0
		goto a
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	e = bz
	f = cd
	g = d
	h = 0
	goto a
dI:
	a0 = m.Env.PyLong_FromSsize_t(m, ir)
	a = m.M
	if a0 == 0 {
		e = 0
		f = du
		g = d
		h = dv
		goto a
	}
	nN = *(*int32)(unsafe.Add(a, uint32(c)+52))
	is = Fn7665(m, nN, a0, 1)
	a = m.M
	if is == 0 {
		e = a0
		f = du
		g = d
		h = dv
		goto a
	}
	it = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < it {
		goto bf
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = iu
	if iu != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bf:
	dw = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = is
	iv = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < iv {
		goto bg
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = iw
	if iw != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
bg:
	dx = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ix = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < ix {
		C = dx
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = ix + 1
	nO = *(*int32)(unsafe.Add(a, uint32(c)+48))
	C = nO
dP:
	G = m.Env.PyDict_New(m)
	a = m.M
	if G == 0 {
		e = 0
		f = 526
		g = d
		h = C
		goto a
	}
	iy = 0
	dy = 526
	iz = m.G1
	nP = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[43])))
	nQ = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[44])))
	nR = m.Env.PyDict_SetItem(m, G, nP, nQ)
	a = m.M
	if nR < iy {
		aG = iy
		aH = dy
		aI = G
		aJ = d
		aK = C
		goto i
	}
	iA = 0
	nS = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[45])))
	nU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	nV = m.Env.PyDict_SetItem(m, G, nT, nU)
	a = m.M
	if nV < iA {
		aG = iA
		aH = dy
		aI = G
		aJ = d
		aK = C
		goto i
	}
	iB = 0
	nW = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[47])))
	nY = m.G9
	nZ = m.Env.PyDict_SetItem(m, G, nX, nY)
	a = m.M
	if nZ < iB {
		aG = iB
		aH = dy
		aI = G
		aJ = d
		aK = C
		goto i
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	n1 = m.G23
	if n0 == n1 {
		goto dQ
	}
	ab = 0
	ce = -2147483647
	as = C
	cf = bQ
O:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ab
	bC = Fn7365(m, as, cf, ce)
	a = m.M
	if ab == 0 {
		goto P
	}
	iG = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < iG {
		goto P
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = iH
	if iH != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
P:
	iI = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < iI {
		goto bh
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = iJ
	if iJ != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bh:
	iK = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < iK {
		goto bi
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = iL
	if iL != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bi:
	iM = 526
	iN = 0
	if bC != 0 {
		goto dR
	}
	e = iN
	f = iM
	g = d
	h = 0
	goto a
dQ:
	bA = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(C)+12))
	iC = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < iC {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = iC + 1
dS:
	iD = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < iD {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = iD + 1
dT:
	dz = 2
	dA = b + 96
	iE = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < iE {
		ab = bB
		ce = dz
		as = bA
		cf = dA
		goto O
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = iF
	if iF != 0 {
		ab = bB
		ce = dz
		as = bA
		cf = dA
		goto O
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	ab = bB
	ce = dz
	as = bA
	cf = dA
	goto O
dR:
	iO = Fn7613(m, l0, bC, b+124)
	a = m.M
	iP = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < iP {
		goto bj
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = iQ
	if iQ != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
bj:
	if iO == 1 {
		goto dU
	}
	if iO != 0 {
		e = iN
		f = iM
		g = d
		h = 0
		goto a
	}
	dB = *(*int32)(unsafe.Add(a, uint32(b)+124))
	iT = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < iT {
		goto l
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = iU
	if iU != 0 {
		goto l
	}
	iV = dB
	goto aQ
dU:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = E
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cg == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	iR = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < iR {
		goto Q
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = iS
	if iS != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 6
	P = b
	goto d
c4:
	iY = 0
	iZ = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[43])))
	n4 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[44])))
	n5 = m.Env.PyDict_SetItem(m, H, n3, n4)
	a = m.M
	if n5 < iY {
		p = H
		q = ch
		r = D
		s = d
		t = iY
		goto c
	}
	i0 = 0
	i1 = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[45])))
	n7 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[68])))
	n8 = m.Env.PyDict_SetItem(m, H, n6, n7)
	a = m.M
	if n8 < i0 {
		p = H
		q = ch
		r = D
		s = d
		t = i0
		goto c
	}
	i2 = 0
	n9 = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[47])))
	ob = m.G9
	oc = m.Env.PyDict_SetItem(m, H, oa, ob)
	a = m.M
	if oc < i2 {
		p = H
		q = ch
		r = D
		s = d
		t = i2
		goto c
	}
	od = *(*int32)(unsafe.Add(a, uint32(D)+4))
	oe = m.G23
	if od == oe {
		goto dV
	}
	ci = -2147483647
	ac = 0
	at = D
	cj = bQ
R:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ac
	bF = Fn7365(m, at, cj, ci)
	a = m.M
	if ac == 0 {
		goto S
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < i7 {
		goto S
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = i8
	if i8 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
S:
	i9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < i9 {
		goto bk
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ja
	if ja != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bk:
	jb = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < jb {
		goto bl
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = jc
	if jc != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bl:
	jd = 527
	je = 0
	if bF != 0 {
		goto dW
	}
	e = je
	f = jd
	g = d
	h = 0
	goto a
dV:
	bD = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(D)+12))
	i3 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < i3 {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = i3 + 1
dX:
	i4 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < i4 {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = i4 + 1
dY:
	dD = 2
	dE = b + 96
	i5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < i5 {
		ci = dD
		ac = bE
		at = bD
		cj = dE
		goto R
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = i6
	if i6 != 0 {
		ci = dD
		ac = bE
		at = bD
		cj = dE
		goto R
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	ci = dD
	ac = bE
	at = bD
	cj = dE
	goto R
dW:
	jf = Fn7613(m, l0, bF, b+124)
	a = m.M
	jg = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < jg {
		goto bm
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = jh
	if jh != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
bm:
	if jf == 1 {
		goto dZ
	}
	if jf != 0 {
		e = je
		f = jd
		g = d
		h = 0
		goto a
	}
	dF = *(*int32)(unsafe.Add(a, uint32(b)+124))
	jk = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < jk {
		goto bn
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = jl
	if jl != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	goto cY
dZ:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = E
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ck == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ji = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < ji {
		goto T
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = jj
	if jj != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 7
	P = b
	goto d
c0:
	cm = 0
	jp = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[43])))
	oh = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[44])))
	oi = m.Env.PyDict_SetItem(m, w, og, oh)
	a = m.M
	if !(cm <= oi) {
		p = w
		q = cl
		r = u
		s = cm
		t = 0
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(au)+4))
	oj = m.G14
	if dI != oj {
		goto d0
	}
	jq = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < jq {
		ad = au
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = jq + 1
	ok = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bG = ok
U:
	if bG != 0 {
		ad = bG
		goto bo
	}
	p = w
	q = 531
	r = u
	s = cm
	t = 0
	goto c
bo:
	ow = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = jr
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = jr
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ad
	ox = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	js = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	a1 = Fn7641(m, b+96, 3, ox+4, js<<25>>31+int32(uint32(js)>>2)&7)
	a = m.M
	if a1 != 0 {
		goto d1
	}
	p = w
	q = 531
	r = u
	s = cm
	t = ad
	goto c
d0:
	ol = m.G12
	if dI == ol {
		om = m.G12
		on = *(*int32)(unsafe.Add(a, uint32(om)+44))
		oo = m.T0[on].(func(*base.Module, int32) int32)(m, au)
		a = m.M
		bG = oo
		goto U
	}
	op = m.G34
	if dI == op {
		oq = m.G34
		or = *(*int32)(unsafe.Add(a, uint32(oq)+44))
		os = m.T0[or].(func(*base.Module, int32) int32)(m, au)
		a = m.M
		bG = os
		goto U
	}
	ot = m.G1
	ou = *(*int32)(unsafe.Add(a, uint32(ot)+uint32(_consts[57])))
	ov = m.Env.PyObject_Format(m, au, ou)
	a = m.M
	bG = ov
	goto U
d1:
	jt = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < jt {
		goto bp
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ju
	if ju != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bp:
	a2 = m.Env.PyUnicode_AsLatin1String(m, a1)
	a = m.M
	if a2 == 0 {
		jv = 0
		aA = w
		aB = 531
		aC = u
		aD = jv
		aE = a1
		aF = jv
		goto j
	}
	jw = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < jw {
		goto bq
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = jx
	if jx != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
bq:
	jy = 0
	oy = m.G1
	oz = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[45])))
	oA = m.Env.PyDict_SetItem(m, w, oz, a2)
	a = m.M
	if oA < jy {
		p = w
		q = cl
		r = u
		s = jy
		t = a2
		goto c
	}
	jz = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < jz {
		goto br
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = jA
	if jA != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
br:
	jB = 0
	oB = m.G1
	oC = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[47])))
	oD = m.G10
	oE = m.Env.PyDict_SetItem(m, w, oC, oD)
	a = m.M
	if !(jB <= oE) {
		p = w
		q = cl
		r = u
		s = 0
		t = jB
		goto c
	}
	oF = *(*int32)(unsafe.Add(a, uint32(u)+4))
	oG = m.G23
	if oF == oG {
		goto d2
	}
	jG = -2147483647
	jH = b + 92
	bH = u
	dL = 0
d3:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dL
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = w
	bI = Fn7365(m, bH, jH, jG)
	a = m.M
	Fn7336(m, dL)
	a = m.M
	jI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < jI {
		goto bs
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = jJ
	if jJ != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bs:
	jK = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < jK {
		goto bt
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = jL
	if jL != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
bt:
	jM = 528
	if bI == 0 {
		i = l0
		k = l1
		j = b
		l = jM
		goto b
	}
	jN = Fn7613(m, l0, bI, b+124)
	a = m.M
	jO = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < jO {
		goto bu
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = jP
	if jP != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
bu:
	if jN == 1 {
		goto d4
	}
	if jN != 0 {
		i = l0
		k = l1
		j = b
		l = jM
		goto b
	}
	dM = *(*int32)(unsafe.Add(a, uint32(b)+124))
	jQ = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < jQ {
		goto e
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = jR
	if jR != 0 {
		goto e
	}
	jS = dM
	goto ad
d2:
	dJ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(u)+12))
	jC = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < jC {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = jC + 1
d5:
	jD = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < jD {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = jD + 1
d6:
	jE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < jE {
		goto bv
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = jF
	if jF != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bv:
	jG = 2
	jH = b + 88
	bH = dJ
	dL = dK
	goto d3
d4:
	Fn7398(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 8
	P = b
	goto d
bI:
	j1 = 100125
	goto bJ
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j6
	ka = m.G1
	if W != 0 {
		goto d7
	}
	kb = 20997
d8:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ka + kb
	oN = m.G26
	oO = *(*int32)(unsafe.Add(a, uint32(oN)))
	oP = m.Env.PyErr_Format(m, oO, ka+42843, b+80)
	a = m.M
	e = dT
	f = j9
	g = W
	h = 0
	goto a
d7:
	kb = 100125
	goto d8
}
func Fn8076(m *base.Module, l0 int32) int32 {
	a := m.M
	var je, e, jf, c8, jg, jh, ji, c9, da, bG, b9, db, dc, dd, de, df int32
	var dg, ca, jj, jk, jl, jm, cb, dh, cc, di, jn, dj, cd, jo, dk, jp int32
	var dl, dm, dn, do, dp, dq, dr, ce, v, bc, ds, dt, cf, jq, jr, aF int32
	var bH, ap, js, jt, du, dv, ju, dw, dx, cg, bd, jv, jw, ch, bI, ci int32
	var cj, bJ, bK, ck, bL, cl, cm, jx, jy, dy, dz, bM, jz, bN, dA, dB int32
	var jA, dC, dD, jB, L, dE, jC, dF, jD, dG, jE, dH, jF, dI, jG, dJ int32
	var jH, dK, jI, dL, jJ, dM, jK, dN, dO, dP, cn, aG, aH, jL, jM, jN int32
	var dQ, jO, dR, jP, dS, jQ, dT, jR, dU, jS, dV, jT, dW, jU, be, bf int32
	var dX, dY, dZ, d0, d1, jV, d2, jW, jX, jY, d3, bg, d4, d5, d6, d7 int32
	var jZ, j0, co, j1, j2, j3, d8, d9, ea, eb, ec, ed, ee, j4, j5, j6 int32
	var j7, j8, cp, j9, ka, kb, kc, cq, kd, ke, ef, kf, kg, kh, ki, kj int32
	var kk, kl, km, T, kn, ko, kp, eg, aI, eh, ei, kq, kr, ks, ej, ek int32
	var cr, kt, ku, aJ, el, kv, kw, kx, em, en, cs, ky, kz, aK, eo, kA int32
	var kB, kC, ep, eq, bO, kD, kE, aL, er, kF, kG, kH, es, et, eu, kI int32
	var kJ, aq, ev, kK, ew, aM, ex, kL, kM, kN, ey, ez, eA, eB, eC, kO int32
	var kP, ar, eD, kQ, eE, aN, eF, kR, kS, kT, eG, eH, eI, eJ, ct, kU int32
	var kV, aO, eK, kW, kX, kY, eL, eM, bP, kZ, k0, aP, eN, k1, k2, k3 int32
	var eO, eP, eQ, k4, k5, as, eR, k6, eS, aQ, eT, k7, k8, k9, eU, eV int32
	var eW, eX, cu, la, lb, lc, N, eY, eZ, bQ, e0, aR, e1, ld, le, lf int32
	var e2, e3, aS, e4, lg, lh, li, e5, e6, e7, e8, e9, lj, lk, at, fa int32
	var ll, fb, aT, fc, lm, ln, lo, fd, fe, ff, fg, cv, lp, lq, w, cw int32
	var fh, fi, aU, fj, aV, fk, lr, ls, lt, fl, fm, aW, fn, lu, lv, lw int32
	var fo, fp, aX, fq, lx, ly, lz, fr, fs, ft, fu, cx, lA, lB, x, cy int32
	var fv, fw, aY, fx, aZ, fy, lC, lD, lE, fz, fA, a0, fB, lF, lG, lH int32
	var fC, fD, a1, fE, lI, lJ, lK, fF, fG, fH, fI, fJ, lL, lM, au, fK int32
	var lN, fL, a2, fM, lO, lP, lQ, fN, fO, fP, fQ, lR, lS, av, lT, lU int32
	var lV, cz, fR, a3, a4, fS, fT, fU, fV, fW, fX, lW, lX, lY, fY, fZ int32
	var lZ, l1, a5, s, f0, f1, f2, u, cA, f3, f4, cB, a6, y, f5, f6 int32
	var l2, r, f7, f8, l3, l4, f9, ga, cC, D, l5, l6, gb, gc, gd, l7 int32
	var l8, ge, cD, U, gf, gg, l9, ma, mb, gh, bh, mc, md, me, mf, O int32
	var mg, mh, bi, mi, mj, mk, gi, ml, mm, gj, gk, gl, gm, mn, mo, ad int32
	var mp, gn, gp, gq, gr, mq, mr, ms, gs, gt, gu, gv, gw, gx, gy, gz int32
	var gA, cE, mt, gB, mu, b, P, j, gC, mv, mw, mx, my, gD, mz, mA int32
	var mB, mC, gE, mD, mE, mF, mG, gF, mH, mI, mJ, mK, cF, mL, mM, mN int32
	var mO, k, gG, gH, mP, mQ, mR, gI, gJ, mS, mT, mU, gK, gL, mV, mW int32
	var mX, gM, gN, mY, mZ, m0, gO, gP, m1, m2, m3, gQ, gR, m4, m5, m6 int32
	var cG, bj, m7, m8, m9, na, Q, nb, gS, gT, gU, gV, gW, gX, nc, nd int32
	var ne, gY, nf, ng, gZ, g0, g1, g2, a7, z, g3, g4, nh, ni, nj, g5 int32
	var g6, nk, nl, nm, g7, g8, nn, no, np, cH, bk, nq, nr, ns, nt, R int32
	var nu, nv, cI, g9, bl, nw, nx, ny, ha, nz, nA, hb, hc, hd, he, bm int32
	var A, hf, hg, nB, nC, nD, hh, hi, nE, nF, nG, hj, hk, nH, nI, nJ int32
	var cJ, hl, nK, nL, nM, bn, nN, nO, nP, nQ, V, nR, bo, nS, nT, nU int32
	var hm, nV, nW, hn, ho, hp, hq, cK, W, hr, hs, nX, nY, nZ, ht, hu int32
	var n0, n1, n2, cL, bp, n3, n4, n5, n6, X, n7, bq, n8, n9, oa, hv int32
	var ob, oc, hw, hx, hy, hz, a8, B, hA, hB, od, oe, of, hC, hD, og int32
	var oh, oi, cM, hE, oj, ok, ol, br, om, on, oo, op, Y, oq, bs, or int32
	var os, ot, hF, ou, ov, hG, hH, hI, hJ, cN, Z, hK, hL, ow, ox, oy int32
	var hM, hN, oz, oA, oB, cO, bt, oC, oD, oE, oF, aa, oG, bu, oH, oI int32
	var oJ, hO, oK, oL, hP, hQ, hR, hS, ae, t, hT, hU, oM, oN, oO, hV int32
	var hW, oP, oQ, oR, hX, hY, oS, oT, oU, hZ, h0, oV, oW, oX, h1, h2 int32
	var oY, oZ, o0, cP, bv, o1, o2, o3, o4, S, o5, o6, cQ, h3, bw, o7 int32
	var o8, o9, h4, pa, pb, h5, h6, h7, h8, cR, af, h9, ia, pc, pd, pe int32
	var bx, pf, pg, ph, pi, ab, pj, by, pk, pl, pm, ib, pn, po, ic, id int32
	var ie, ig, a9, C, ih, ii, pp, pq, pr, ij, ik, ps, pt, pu, il, im int32
	var pv, pw, px, cS, bz, py, pz, pA, pB, ac, pC, bA, pD, pE, pF, in int32
	var pG, pH, io, ip, iq, ir, is, pI, pJ, it, pK, aw, pL, iu, iv, pM int32
	var pN, pO, iw, ix, iy, iz, ba, iA, iB, pP, pQ, pR, iC, iD, cT, cU int32
	var l, n, o, cV, bb, cW, bR, bS, bT, ag, ah, ai, aj, ak, iE, iF int32
	var iG, iH, ax, ay, az, aA, p, q, iI, al, am, an, ao, iJ, iK, iL int32
	var iM, iN, iO, bU, bV, bW, f, g, h, i, cX, cY, cZ, c0, c1, iP int32
	var E, F, G, H, I, J, K, iQ, iR, bX, bY, bZ, b0, b1, b2, iS int32
	var iT, bB, bC, bD, bE, bF, b3, b4, b5, b6, b7, iU, iV, aB, aC, aD int32
	var aE, iW, iX, iY, iZ, i0, i1, i2, c2, c3, i3, i4, pS, pT, pU, c4 int32
	var c5, i5, i6, i7, i8, c, d, pV, i9, pW, pX, c6, ja, b8, pY, jb int32
	var jc, pZ, p0, p1, p2, p3, p4, jd, c7 int32
	var p5, p6 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = jn, mg, mh, mp, nb, nu, nR, n7, oq, oG, o5, pj, pC, pL
	je = m.G0
	e = je - 256
	m.G0 = e
	jf = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[70])))
	if c8 == 0 {
		goto aS
	}
	if c8 != l0 {
		goto aT
	}
	c7 = 0
F:
	m.G0 = e + 256
	return c7
aS:
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c9 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c9 + 1
aU:
	da = m.G1
	*(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[70]))) = l0
	bG = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[71]))) = bG
	b9 = 0
	if bG != 0 {
		goto aV
	}
	c = b9
	d = 1
a:
	pV = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[70])))
	if i9 == 0 {
		goto aW
	}
	pW = m.G1
	pX = *(*int32)(unsafe.Add(a, uint32(pW)+uint32(_consts[71])))
	if c^1|base.B2i32(pX == 0) != 0 {
		b8 = i9
		goto aX
	}
	c6 = m.G1
	Fn8095(m, c6+19308, d, c6+1770)
	a = m.M
	ja = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[70])))
	if ja == 0 {
		goto h
	}
	b8 = ja
aX:
	pY = m.G1
	*(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[70]))) = 0
	jb = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < jb {
		goto h
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = jc
	if jc != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
h:
	p3 = m.G1
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[70])))
	if p4 != 0 {
		goto aY
	}
	jd = -1
aZ:
	c7 = jd
	goto F
aT:
	jg = m.G1
	jh = m.G6
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	m.Env.PyErr_SetString(m, ji, jg+96592)
	a = m.M
	c7 = -1
	goto F
aV:
	db = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < db {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = db + 1
a0:
	dc = m.G1
	dd = m.Env.PyImport_AddModuleRef(m, dc+15224)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[72]))) = dd
	if dd == 0 {
		c = b9
		d = 1
		goto a
	}
	de = m.G1
	df = m.Env.PyImport_AddModuleRef(m, de+54893)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[73]))) = df
	if df == 0 {
		c = b9
		d = 1
		goto a
	}
	dg = 0
	ca = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[70])))
	jk = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[72])))
	jl = m.Env.PyObject_SetAttrString(m, jj, ca+80526, jk)
	a = m.M
	if !(dg <= jl) {
		c = dg
		d = 1
		goto a
	}
	jm = m.G7
	cb = *(*int32)(unsafe.Add(a, uint32(jm)))
	if cb&-65536 == 51314688 {
		goto a1
	}
	dh = 16
	*(*int32)(unsafe.Add(a, uint32(e+32))) = int32(uint32(cb) >> 24)
	*(*int32)(unsafe.Add(a, uint32(e+36))) = int32(uint32(cb)>>(uint(dh)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 64424509443
	cc = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = cc + 19313
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = cc + 43845
	di = e + 48
	jn = m.Env.PyOS_snprintf(m, di, int32(200), cc+65154, e+dh)
	a = m.M
	dj = 1
	cd = 0
	jo = m.Env.PyErr_WarnEx(m, cd, di, dj)
	a = m.M
	if jo < cd {
		c = cd
		d = dj
		goto a
	}
a1:
	dk = 0
	jp = m.G1
	dl = m.Env.PyTuple_New(m, dk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[74]))) = dl
	if dl == 0 {
		c = dk
		d = 1
		goto a
	}
	dm = 0
	dn = m.G1
	do = m.Env.PyBytes_FromStringAndSize(m, dn+100125, dm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[75]))) = do
	if do == 0 {
		c = dm
		d = 1
		goto a
	}
	dp = 0
	dq = m.G1
	dr = m.Env.PyUnicode_FromStringAndSize(m, dq+100125, dp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[76]))) = dr
	if dr == 0 {
		c = dp
		d = 1
		goto a
	}
	ce = 0
	v = m.Env.PyBytes_FromStringAndSize(m, ce, int32(2859))
	a = m.M
	if v == ce {
		c = ce
		d = 1
		goto a
	}
	bc = v + 16
	ds = 0
	dt = ds
	cf = ds
a2:
	jq = m.G1
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(jq+459776+cf))))
	aF = dt
	bH = jr | 65280
	ap = cf + 1
a3:
	if bH&1 == 0 {
		goto a4
	}
	js = m.G1
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(js+459776+ap))))
	*(*uint8)(unsafe.Add(a, uint32(bc+aF))) = uint8(jt)
	du = 1
	bJ = aF + du
	bK = ap + du
a5:
	if 2859 <= uint32(bJ) {
		goto a6
	}
	if bH&512 == 0 {
		dt = bJ
		cf = bK
		goto a2
	}
	aF = bJ
	bH = int32(uint32(bH) >> 1)
	ap = bK
	goto a3
a6:
	if bK != 2129 {
		goto a7
	}
	ck = 0
	bL = ck
	cl = ck
	cm = ck
a8:
	jx = m.G1
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(jx+459008+bL))))
	dy = jy & 63
	dz = 0
	bM = m.Env.PyUnicode_DecodeUTF8(m, bc+cl, dy, dz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = bM
	if bM == dz {
		bN = bM
		goto G
	}
	if uint32(cm) < 38 {
		bN = bM
		goto G
	}
	m.Env.PyUnicode_InternInPlace(m, e+48)
	a = m.M
	jz = *(*int32)(unsafe.Add(a, uint32(e)+48))
	bN = jz
G:
	if bN != 0 {
		goto a9
	}
	dA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dA {
		goto H
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dB
	if dB != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
H:
	c = 0
	d = 1
	goto a
a4:
	dv = ap + 2
	ju = m.G1
	dw = ju + 459776 + ap
	dx = int32(*(*int8)(unsafe.Add(a, uint32(dw))))
	cg = dx & 255
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(dw+1))))
	if dx <= -1 {
		goto ba
	}
	ch = dv
	bI = bd
	ci = cg
I:
	cj = bI + 3
	if cj == 0 {
		goto bb
	}
	base.MemoryCopy(m, bc+aF, bc+(aF-(ci+bI))+-3, cj)
bb:
	bJ = cj + aF
	bK = ch
	goto a5
ba:
	if !(base.I32_extend8_s(bd) < 0) {
		ch = dv
		bI = bd & 31
		ci = bd<<2&384 + cg
		goto I
	}
	jv = m.G1
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(jv+459776+ap+2))))
	ch = ap + 3
	bI = jw
	ci = bd<<7&16256 + cg
	goto I
J:
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	c = i7
	d = i8
	goto a
a7:
	pS = m.G1
	pT = m.G6
	pU = *(*int32)(unsafe.Add(a, uint32(pT)))
	m.Env.PyErr_SetString(m, pU, pS+64376)
	a = m.M
	c4 = 0
	c5 = 1
	i5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < i5 {
		c = c4
		d = c5
		goto a
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = i6
	if i6 != 0 {
		c = c4
		d = c5
		goto a
	}
	i7 = c4
	i8 = c5
	goto J
bc:
	jB = m.G1
	L = bc + dC
	dE = m.Env.PyBytes_FromStringAndSize(m, L, int32(186))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[77]))) = dE
	if dE == 0 {
		goto f
	}
	jC = m.G1
	dF = m.Env.PyBytes_FromStringAndSize(m, L+186, int32(81))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[78]))) = dF
	if dF == 0 {
		goto f
	}
	jD = m.G1
	dG = m.Env.PyBytes_FromStringAndSize(m, L+267, int32(126))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[79]))) = dG
	if dG == 0 {
		goto f
	}
	jE = m.G1
	dH = m.Env.PyBytes_FromStringAndSize(m, L+393, int32(45))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[80]))) = dH
	if dH == 0 {
		goto f
	}
	jF = m.G1
	dI = m.Env.PyBytes_FromStringAndSize(m, L+438, int32(51))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[81]))) = dI
	if dI == 0 {
		goto f
	}
	jG = m.G1
	dJ = m.Env.PyBytes_FromStringAndSize(m, L+489, int32(187))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[82]))) = dJ
	if dJ == 0 {
		goto f
	}
	jH = m.G1
	dK = m.Env.PyBytes_FromStringAndSize(m, L+676, int32(166))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[83]))) = dK
	if dK == 0 {
		goto f
	}
	jI = m.G1
	dL = m.Env.PyBytes_FromStringAndSize(m, L+842, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[84]))) = dL
	if dL == 0 {
		goto f
	}
	jJ = m.G1
	dM = m.Env.PyBytes_FromStringAndSize(m, L+847, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[85]))) = dM
	if dM == 0 {
		goto f
	}
	jK = m.G1
	dN = m.Env.PyBytes_FromStringAndSize(m, L+859, int32(9))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[86]))) = dN
	if dN == 0 {
		goto f
	}
	dO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dO {
		goto K
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dP
	if dP != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
K:
	cn = 196
bd:
	aG = 0
	aH = 1
	jL = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(jL+904436+cn)))
	jN = m.Env.PyObject_Hash(m, jM)
	a = m.M
	if jN == -1 {
		c = aG
		d = aH
		goto a
	}
	dQ = cn + 4
	if dQ != 1004 {
		cn = dQ
		goto bd
	}
	jO = m.G1
	dR = m.Env.PyLong_FromLong(m, int32(200))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[87]))) = dR
	if dR == 0 {
		c = aG
		d = aH
		goto a
	}
	jP = m.G1
	dS = m.Env.PyLong_FromLong(m, int32(304))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[88]))) = dS
	if dS == 0 {
		c = aG
		d = aH
		goto a
	}
	jQ = m.G1
	dT = m.Env.PyLong_FromLong(m, int32(401))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[89]))) = dT
	if dT == 0 {
		c = aG
		d = aH
		goto a
	}
	jR = m.G1
	dU = m.Env.PyLong_FromLong(m, int32(404))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[90]))) = dU
	if dU == 0 {
		c = aG
		d = aH
		goto a
	}
	jS = m.G1
	dV = m.Env.PyLong_FromLong(m, int32(405))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[91]))) = dV
	if dV == 0 {
		c = aG
		d = aH
		goto a
	}
	jT = m.Env.PyErr_Occurred(m)
	a = m.M
	if jT != 0 {
		goto e
	}
	dW = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if dW == 0 {
		goto m
	}
	jU = m.G1
	be = m.Env.PyUnicode_FromStringAndSize(m, jU+90092, int32(9))
	a = m.M
	if be == 0 {
		goto m
	}
	bf = m.Env.PyObject_GetItem(m, dW, be)
	a = m.M
	dX = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < dX {
		goto L
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = dY
	if dY != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
L:
	if bf == 0 {
		goto m
	}
	dZ = m.Env.PyObject_IsTrue(m, bf)
	a = m.M
	d0 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < d0 {
		goto M
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = d1
	if d1 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
M:
	if dZ == -1 {
		goto m
	}
	jV = m.G1
	*(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[92]))) = dZ
be:
	jY = m.G8
	*(*int32)(unsafe.Add(a, uint32(e))) = jY
	d3 = 1
	bg = m.Env.PyTuple_Pack(m, d3, e)
	a = m.M
	if bg == 0 {
		goto bf
	}
	d4 = m.G1
	d5 = Fn8077(m, 0, d4+776768, bg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[93]))) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < d6 {
		co = d5
		goto bg
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = d7
	if d7 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
bh:
	jZ = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[93])))
	co = j0
bg:
	if co != 0 {
		d8 = co
		goto N
	}
bf:
	j1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j1 == 0 {
		goto bi
	}
	c = 1
	d = d3
	goto a
a9:
	jA = m.G1
	*(*int32)(unsafe.Add(a, uint32(jA+904436+bL+196))) = bN
	dC = cl + dy
	dD = cm + 1
	if dD != 192 {
		bL = bL + 4
		cl = dC
		cm = dD
		goto a8
	}
	goto bc
f:
	c2 = 0
	c3 = 1
	i3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < i3 {
		c = c2
		d = c3
		goto a
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = i4
	if i4 == 0 {
		i7 = c2
		i8 = c3
		goto J
	}
	c = c2
	d = c3
	goto a
e:
	i2 = 1
	c = i2
	d = i2
	goto a
m:
	d2 = 1
	jW = m.G1
	*(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[92]))) = d2
	jX = m.Env.PyErr_Occurred(m)
	a = m.M
	if jX == 0 {
		goto be
	}
	c = 1
	d = d2
	goto a
N:
	d9 = m.G1
	ea = 0
	eb = Fn8077(m, d8, d9+776856, ea)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[94]))) = eb
	if eb == ea {
		goto bj
	}
	ec = m.G1
	ed = 0
	ee = Fn8077(m, ed, ec+776876, ed)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[95]))) = ee
	if ee != 0 {
		goto bk
	}
bj:
	j4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j4 != 0 {
		goto e
	}
bk:
	j5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j5 != 0 {
		goto e
	}
	j6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j6 != 0 {
		goto e
	}
	j7 = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[96])))
	if j8 == 0 {
		goto bl
	}
	cp = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[70])))
	ka = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[97])))
	kb = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[98])))
	kc = m.Env.PyObject_SetAttr(m, j9, ka, kb)
	a = m.M
	if kc < 0 {
		goto e
	}
bl:
	cq = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if cq == 0 {
		goto e
	}
	kd = m.G1
	ke = m.Env.PyDict_GetItemString(m, cq, kd+19313)
	a = m.M
	if ke != 0 {
		goto bm
	}
	ef = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[70])))
	kg = m.Env.PyDict_SetItemString(m, cq, ef+19313, kf)
	a = m.M
	if kg < 0 {
		goto e
	}
bm:
	kh = Fn8078(m)
	a = m.M
	if kh < 0 {
		goto e
	}
	ki = Fn8079(m)
	a = m.M
	if ki < 0 {
		goto e
	}
	kj = Fn8080(m)
	a = m.M
	if kj < 0 {
		goto e
	}
	kk = Fn8081(m)
	a = m.M
	if kk < 0 {
		goto e
	}
	kl = Fn8082(m)
	a = m.M
	if kl < 0 {
		goto e
	}
	km = Fn8083(m)
	a = m.M
	if km < 0 {
		goto e
	}
	T = 1
	kn = Fn8084(m)
	a = m.M
	if 0 <= kn {
		goto bn
	}
	c = T
	d = 1
	goto a
bi:
	j2 = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[93])))
	d8 = j3
	goto N
bn:
	ko = m.G1
	kp = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[99])))
	eg = 0
	aI = Fn8085(m, kp, eg, eg)
	a = m.M
	if aI == 0 {
		c = T
		d = 3
		goto a
	}
	eh = 0
	ei = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[71])))
	kr = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[99])))
	ks = m.Env.PyDict_SetItem(m, kq, kr, aI)
	a = m.M
	if eh <= ks {
		goto bo
	}
	f = aI
	g = 3
	h = eh
	i = 0
b:
	cX = f
	cY = g
	cZ = 0
	c0 = h
	c1 = i
O:
	iP = 0
	E = cX
	F = cY
	G = iP
	H = cZ
	I = c0
	J = c1
	K = iP
g:
	iQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < iQ {
		goto P
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = iR
	if iR != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
P:
	if G == 0 {
		bB = F
		bC = H
		bD = I
		bE = J
		bF = K
		goto o
	}
	bX = F
	bY = G
	bZ = H
	b0 = I
	b1 = J
	b2 = K
bp:
	iS = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < iS {
		bB = bX
		bC = bZ
		bD = b0
		bE = b1
		bF = b2
		goto o
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = iT
	if iT != 0 {
		bB = bX
		bC = bZ
		bD = b0
		bE = b1
		bF = b2
		goto o
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
	bB = bX
	bC = bZ
	bD = b0
	bE = b1
	bF = b2
o:
	if bF == 0 {
		aB = bB
		aC = bC
		aD = bD
		aE = bE
		goto p
	}
	b3 = bB
	b4 = bC
	b5 = bD
	b6 = bE
	b7 = bF
bq:
	iU = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < iU {
		aB = b3
		aC = b4
		aD = b5
		aE = b6
		goto p
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = iV
	if iV != 0 {
		aB = b3
		aC = b4
		aD = b5
		aE = b6
		goto p
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
	aB = b3
	aC = b4
	aD = b5
	aE = b6
p:
	if aC == 0 {
		goto q
	}
	iW = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < iW {
		goto q
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = iX
	if iX != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
q:
	if aE == 0 {
		goto r
	}
	iY = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < iY {
		goto r
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = iZ
	if iZ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
r:
	if aD == 0 {
		c = T
		d = aB
		goto a
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < i0 {
		c = T
		d = aB
		goto a
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = i1
	if i1 != 0 {
		c = T
		d = aB
		goto a
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	c = T
	d = aB
	goto a
bo:
	ej = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ej {
		goto Q
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ek
	if ek != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
Q:
	cr = 0
	kt = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[100])))
	aJ = Fn8085(m, ku, cr, cr)
	a = m.M
	if aJ == 0 {
		c = T
		d = 4
		goto a
	}
	el = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[71])))
	kw = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[101])))
	kx = m.Env.PyDict_SetItem(m, kv, kw, aJ)
	a = m.M
	if !(0 <= kx) {
		f = aJ
		g = 4
		h = cr
		i = 0
		goto b
	}
	em = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < em {
		goto R
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = en
	if en != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
R:
	cs = 0
	ky = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[102])))
	aK = Fn8085(m, kz, cs, cs)
	a = m.M
	if aK == 0 {
		c = T
		d = 5
		goto a
	}
	eo = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[71])))
	kB = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[102])))
	kC = m.Env.PyDict_SetItem(m, kA, kB, aK)
	a = m.M
	if !(0 <= kC) {
		f = aK
		g = 5
		h = cs
		i = 0
		goto b
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ep {
		goto S
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eq
	if eq != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
S:
	bO = 0
	kD = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[103])))
	aL = Fn8085(m, kE, bO, bO)
	a = m.M
	if aL == 0 {
		c = T
		d = 6
		goto a
	}
	er = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[71])))
	kG = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[103])))
	kH = m.Env.PyDict_SetItem(m, kF, kG, aL)
	a = m.M
	if !(0 <= kH) {
		f = aL
		g = 6
		h = bO
		i = 0
		goto b
	}
	es = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < es {
		goto T
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = et
	if et != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
T:
	eu = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = kI
	kJ = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[105])))
	aq = Fn8085(m, kJ, e+48, 1)
	a = m.M
	if aq == 0 {
		c = 1
		d = 7
		goto a
	}
	ev = 7
	kK = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[104])))
	aM = Fn8086(m, aq, ew)
	a = m.M
	if aM == 0 {
		bU = aq
		bV = ev
		bW = bO
		goto n
	}
	ex = 0
	kL = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[71])))
	kN = m.Env.PyDict_SetItem(m, kM, ew, aM)
	a = m.M
	if kN < ex {
		al = aq
		am = ev
		an = aM
		ao = ex
		goto i
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ey {
		goto U
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ez
	if ez != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
U:
	eA = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eA {
		goto V
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eB
	if eB != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
V:
	eC = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = kO
	kP = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[107])))
	ar = Fn8085(m, kP, e+48, 1)
	a = m.M
	if ar != 0 {
		goto br
	}
	c = 1
	d = 8
	goto a
n:
	f = bU
	g = bV
	h = bW
	i = 0
	goto b
W:
	iO = 0
	E = iJ
	F = iK
	G = iL
	H = iO
	I = iM
	J = iN
	K = iO
	goto g
i:
	iJ = al
	iK = am
	iL = an
	iM = 0
	iN = ao
	goto W
br:
	eD = 8
	kQ = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[106])))
	aN = Fn8086(m, ar, eE)
	a = m.M
	if aN == 0 {
		p = ar
		q = eD
		goto c
	}
	eF = 0
	kR = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[71])))
	kT = m.Env.PyDict_SetItem(m, kS, eE, aN)
	a = m.M
	if kT < eF {
		al = ar
		am = eD
		an = aN
		ao = eF
		goto i
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eG {
		goto X
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eH
	if eH != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
X:
	eI = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eI {
		goto Y
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eJ
	if eJ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
Y:
	ct = 0
	kU = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[108])))
	aO = Fn8085(m, kV, ct, ct)
	a = m.M
	if aO != 0 {
		goto bs
	}
	c = 1
	d = 10
	goto a
c:
	iI = 0
	f = p
	g = q
	h = iI
	i = iI
	goto b
bs:
	eK = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[71])))
	kX = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[108])))
	kY = m.Env.PyDict_SetItem(m, kW, kX, aO)
	a = m.M
	if !(0 <= kY) {
		f = aO
		g = 10
		h = ct
		i = 0
		goto b
	}
	eL = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eL {
		goto Z
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eM
	if eM != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
Z:
	bP = 0
	kZ = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[109])))
	aP = Fn8085(m, k0, bP, bP)
	a = m.M
	if aP == 0 {
		c = 1
		d = 11
		goto a
	}
	eN = m.G1
	k1 = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[71])))
	k2 = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[108])))
	k3 = m.Env.PyDict_SetItem(m, k1, k2, aP)
	a = m.M
	if !(0 <= k3) {
		f = aP
		g = 11
		h = bP
		i = 0
		goto b
	}
	eO = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eO {
		goto aa
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eP
	if eP != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aa:
	eQ = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = k4
	k5 = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[111])))
	as = Fn8085(m, k5, e+48, 1)
	a = m.M
	if as == 0 {
		c = 1
		d = 13
		goto a
	}
	eR = 13
	k6 = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[110])))
	aQ = Fn8086(m, as, eS)
	a = m.M
	if aQ == 0 {
		bU = as
		bV = eR
		bW = bP
		goto n
	}
	eT = 0
	k7 = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[71])))
	k9 = m.Env.PyDict_SetItem(m, k8, eS, aQ)
	a = m.M
	if k9 < eT {
		al = as
		am = eR
		an = aQ
		ao = eT
		goto i
	}
	eU = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eU {
		goto ab
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eV
	if eV != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ab:
	eW = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eW {
		goto ac
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eX
	if eX != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ac:
	cu = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = la
	lb = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = lb
	lc = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[114])))
	N = Fn8085(m, lc, e+48, 2)
	a = m.M
	if N == 0 {
		c = 1
		d = 14
		goto a
	}
	eY = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[113])))
	bQ = 14
	e0 = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[112])))
	aR = Fn8086(m, N, e0)
	a = m.M
	if aR == 0 {
		p = N
		q = bQ
		goto c
	}
	e1 = 0
	ld = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[71])))
	lf = m.Env.PyDict_SetItem(m, le, e0, aR)
	a = m.M
	if lf < e1 {
		ax = N
		ay = bQ
		az = aR
		aA = e1
		goto k
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < e2 {
		goto ad
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = e3
	if e3 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
ad:
	aS = Fn8086(m, N, eZ)
	a = m.M
	if aS == 0 {
		p = N
		q = bQ
		goto c
	}
	e4 = 0
	lg = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[71])))
	li = m.Env.PyDict_SetItem(m, lh, eZ, aS)
	a = m.M
	if li < e4 {
		al = N
		am = bQ
		an = aS
		ao = e4
		goto i
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < e5 {
		goto ae
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = e6
	if e6 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ae:
	e7 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < e7 {
		goto af
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = e8
	if e8 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
af:
	e9 = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = lj
	lk = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[116])))
	at = Fn8085(m, lk, e+48, 1)
	a = m.M
	if at != 0 {
		goto bt
	}
	c = 1
	d = 15
	goto a
k:
	iJ = ax
	iK = ay
	iL = az
	iM = aA
	iN = 0
	goto W
bt:
	fa = 15
	ll = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[115])))
	aT = Fn8086(m, at, fb)
	a = m.M
	if aT == 0 {
		p = at
		q = fa
		goto c
	}
	fc = 0
	lm = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[71])))
	lo = m.Env.PyDict_SetItem(m, ln, fb, aT)
	a = m.M
	if lo < fc {
		al = at
		am = fa
		an = aT
		ao = fc
		goto i
	}
	fd = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fd {
		goto ag
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fe
	if fe != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
ag:
	ff = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ff {
		goto ah
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fg
	if fg != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ah:
	cv = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = lp
	p5 = *(*int64)(unsafe.Add(a, uint32(cv)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(e)+52)) = p5
	lq = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[119])))
	w = Fn8085(m, lq, e+48, 3)
	a = m.M
	if w == 0 {
		c = 1
		d = 16
		goto a
	}
	cw = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[120])))
	fi = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[118])))
	aU = 16
	fj = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[117])))
	aV = Fn8086(m, w, fj)
	a = m.M
	if aV == 0 {
		p = w
		q = aU
		goto c
	}
	fk = 0
	lr = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[71])))
	lt = m.Env.PyDict_SetItem(m, ls, fj, aV)
	a = m.M
	if lt < fk {
		ax = w
		ay = aU
		az = aV
		aA = fk
		goto k
	}
	fl = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fl {
		goto ai
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fm
	if fm != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
ai:
	aW = Fn8086(m, w, fi)
	a = m.M
	if aW == 0 {
		p = w
		q = aU
		goto c
	}
	fn = 0
	lu = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[71])))
	lw = m.Env.PyDict_SetItem(m, lv, fi, aW)
	a = m.M
	if lw < fn {
		ax = w
		ay = aU
		az = aW
		aA = fn
		goto k
	}
	fo = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fo {
		goto aj
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fp
	if fp != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aj:
	aX = Fn8086(m, w, fh)
	a = m.M
	if aX == 0 {
		p = w
		q = aU
		goto c
	}
	fq = 0
	lx = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[71])))
	lz = m.Env.PyDict_SetItem(m, ly, fh, aX)
	a = m.M
	if lz < fq {
		al = w
		am = aU
		an = aX
		ao = fq
		goto i
	}
	fr = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fr {
		goto ak
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fs
	if fs != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
ak:
	ft = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ft {
		goto al
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fu
	if fu != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
al:
	cx = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = lA
	p6 = *(*int64)(unsafe.Add(a, uint32(cx)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(e)+52)) = p6
	lB = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[123])))
	x = Fn8085(m, lB, e+48, 3)
	a = m.M
	if x == 0 {
		c = 1
		d = 17
		goto a
	}
	cy = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[124])))
	fw = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[122])))
	aY = 17
	fx = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[121])))
	aZ = Fn8086(m, x, fx)
	a = m.M
	if aZ == 0 {
		p = x
		q = aY
		goto c
	}
	fy = 0
	lC = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[71])))
	lE = m.Env.PyDict_SetItem(m, lD, fx, aZ)
	a = m.M
	if lE < fy {
		ax = x
		ay = aY
		az = aZ
		aA = fy
		goto k
	}
	fz = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fz {
		goto am
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fA
	if fA != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
am:
	a0 = Fn8086(m, x, fw)
	a = m.M
	if a0 == 0 {
		p = x
		q = aY
		goto c
	}
	fB = 0
	lF = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[71])))
	lH = m.Env.PyDict_SetItem(m, lG, fw, a0)
	a = m.M
	if lH < fB {
		ax = x
		ay = aY
		az = a0
		aA = fB
		goto k
	}
	fC = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fC {
		goto an
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fD
	if fD != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
an:
	a1 = Fn8086(m, x, fv)
	a = m.M
	if a1 == 0 {
		p = x
		q = aY
		goto c
	}
	fE = 0
	lI = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[71])))
	lK = m.Env.PyDict_SetItem(m, lJ, fv, a1)
	a = m.M
	if lK < fE {
		al = x
		am = aY
		an = a1
		ao = fE
		goto i
	}
	fF = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fF {
		goto ao
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fG
	if fG != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
ao:
	fH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fH {
		goto ap
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fI
	if fI != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ap:
	fJ = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = lL
	lM = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[126])))
	au = Fn8085(m, lM, e+48, 1)
	a = m.M
	if au == 0 {
		c = 1
		d = 18
		goto a
	}
	fK = 18
	lN = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[125])))
	a2 = Fn8086(m, au, fL)
	a = m.M
	if a2 == 0 {
		p = au
		q = fK
		goto c
	}
	fM = 0
	lO = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[71])))
	lQ = m.Env.PyDict_SetItem(m, lP, fL, a2)
	a = m.M
	if lQ < fM {
		al = au
		am = fK
		an = a2
		ao = fM
		goto i
	}
	fN = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fN {
		goto aq
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fO
	if fO != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
aq:
	fP = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fP {
		goto ar
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fQ
	if fQ != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ar:
	lR = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[106])))
	av = Fn8087(m, lS)
	a = m.M
	if av == 0 {
		c = 1
		d = 20
		goto a
	}
	lT = m.G14
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = lT
	lU = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = lV
	cz = 0
	fR = 20
	a3 = m.Env.PyTuple_FromArray(m, e+48, int32(2))
	a = m.M
	if a3 == cz {
		bU = av
		bV = fR
		bW = cz
		goto n
	}
	a4 = Fn8088(m, av, a3)
	a = m.M
	if a4 == 0 {
		ax = av
		ay = fR
		az = a3
		aA = cz
		goto k
	}
	fS = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fS {
		goto as
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fT
	if fT != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
as:
	fU = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fU {
		goto at
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fV
	if fV != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
at:
	fW = 0
	fX = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[71])))
	lX = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[128])))
	lY = m.Env.PyDict_SetItem(m, lW, lX, a4)
	a = m.M
	if fW <= lY {
		goto bu
	}
	iF = 20
	iG = a4
bv:
	iH = 0
	b3 = iF
	b4 = iH
	b5 = fW
	b6 = iH
	b7 = iG
	goto bq
bu:
	fY = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fY {
		goto au
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fZ
	if fZ != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
au:
	lZ = m.G1
	l1 = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[120])))
	a5 = Fn8087(m, l1)
	a = m.M
	if a5 == 0 {
		c = 1
		d = 23
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = a5
	s = m.Env.PyTuple_FromArray(m, e+48, int32(1))
	a = m.M
	if s == 0 {
		iF = 23
		iG = a5
		goto bv
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < f0 {
		goto av
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = f1
	if f1 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
av:
	f2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < f2 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = f2 + 1
bw:
	u = Fn8089(m, s)
	a = m.M
	if u == 0 {
		cA = 0
		bX = 23
		bY = s
		bZ = cA
		b0 = cA
		b1 = cA
		b2 = s
		goto bp
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < f3 {
		goto aw
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = f4
	if f4 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aw:
	cB = 0
	a6 = 23
	y = Fn8090(m, u)
	a = m.M
	if y == cB {
		ax = u
		ay = a6
		az = s
		aA = cB
		goto k
	}
	f5 = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[129])))
	l2 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[130])))
	r = Fn8091(m, y, u, f6, f6, l2)
	a = m.M
	if r == 0 {
		f7 = 0
		E = u
		F = a6
		G = s
		H = f7
		I = cB
		J = f7
		K = y
		goto g
	}
	if u == s {
		goto bx
	}
	f8 = 0
	l3 = m.G1
	l4 = m.Env.PyDict_SetItemString(m, r, l3+80962, s)
	a = m.M
	if l4 < f8 {
		bR = a6
		bS = s
		bT = f8
		goto s
	}
bx:
	f9 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < f9 {
		goto ax
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ga
	if ga != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ax:
	cC = 0
	D = m.Env.PyList_New(m, cC)
	a = m.M
	if D == cC {
		ag = u
		ah = a6
		ai = r
		aj = cC
		ak = y
		goto j
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	l6 = m.G11
	gb = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[131])))
	gd = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[132])))
	if l5 != l6 {
		goto by
	}
	l7 = m.Env.PyDict_SetItem(m, r, gd, gc)
	a = m.M
	ge = l7
bz:
	cD = 0
	if cD <= ge {
		goto bA
	}
	bR = 24
	bS = D
	bT = cD
s:
	E = u
	F = bR
	G = bS
	H = r
	I = bT
	J = 0
	K = y
	goto g
j:
	iE = 0
	E = ag
	F = ah
	G = iE
	H = ai
	I = aj
	J = iE
	K = ak
	goto g
by:
	l8 = m.Env.PyObject_SetItem(m, r, gd, gc)
	a = m.M
	ge = l8
	goto bz
bA:
	U = m.Env.PyDict_New(m)
	a = m.M
	if U == 0 {
		bR = 33
		bS = D
		bT = cD
		goto s
	}
	gf = 0
	gg = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[133])))
	ma = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[113])))
	mb = m.Env.PyDict_SetItem(m, U, l9, ma)
	a = m.M
	if !(gf <= mb) {
		E = u
		F = 33
		G = D
		H = r
		I = gf
		J = U
		K = y
		goto g
	}
	gh = 0
	bh = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[134])))
	md = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[130])))
	me = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[71])))
	mf = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[135])))
	O = Fn8092(m, bh+776608, gh, mc, md, me, mf)
	a = m.M
	if O == 0 {
		E = u
		F = 33
		G = D
		H = r
		I = gh
		J = U
		K = y
		goto g
	}
	mg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, O)
	a = m.M
	mh = m.Env.PyList_Append(m, D, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+76)) = U
	bi = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bi {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bi + 1
	if bi == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bi
	if bi != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
t:
	mi = *(*int32)(unsafe.Add(a, uint32(r)+4))
	mj = m.G11
	mk = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[136])))
	if mi != mj {
		goto bB
	}
	ml = m.Env.PyDict_SetItem(m, r, gi, O)
	a = m.M
	gj = ml
bC:
	gk = 0
	if gk <= gj {
		goto bD
	}
	E = u
	F = 33
	G = D
	H = r
	I = O
	J = gk
	K = y
	goto g
bB:
	mm = m.Env.PyObject_SetItem(m, r, gi, O)
	a = m.M
	gj = mm
	goto bC
bD:
	gl = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gl {
		goto ay
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gm
	if gm != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ay:
	mn = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[129])))
	ad = Fn8093(m, y, mo, u, r)
	a = m.M
	if ad == 0 {
		bR = a6
		bS = D
		bT = 0
		goto s
	}
	mp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	Fn8094(m, D, ad)
	a = m.M
	gn = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gn {
		goto az
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gp
	if gp != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
az:
	gq = 0
	gr = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[71])))
	mr = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[129])))
	ms = m.Env.PyDict_SetItem(m, mq, mr, ad)
	a = m.M
	if !(gq <= ms) {
		E = u
		F = a6
		G = 0
		H = r
		I = ad
		J = gq
		K = y
		goto g
	}
	gs = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gs {
		goto aA
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gt
	if gt != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aA:
	gu = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gu {
		goto aB
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gv
	if gv != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aB:
	gw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gw {
		goto aC
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gx
	if gx != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aC:
	gy = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gy {
		goto aD
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gz
	if gz != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aD:
	gA = 0
	cE = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[74])))
	gB = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[137])))
	mu = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[130])))
	b = Fn8091(m, gA, mt, gB, gB, mu)
	a = m.M
	if b == 0 {
		c = 1
		d = 40
		goto a
	}
	P = 41
	j = m.Env.PyDict_New(m)
	a = m.M
	if j == 0 {
		bU = b
		bV = P
		bW = gA
		goto n
	}
	gC = 0
	mv = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[138])))
	mx = m.G5
	my = m.Env.PyDict_SetItem(m, j, mw, mx)
	a = m.M
	if my < gC {
		bb = gC
		goto l
	}
	gD = 0
	mz = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[139])))
	mB = m.G5
	mC = m.Env.PyDict_SetItem(m, j, mA, mB)
	a = m.M
	if mC < gD {
		bb = gD
		goto l
	}
	gE = 0
	mD = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[140])))
	mF = m.G10
	mG = m.Env.PyDict_SetItem(m, j, mE, mF)
	a = m.M
	if mG < gE {
		bb = gE
		goto l
	}
	gF = 0
	mH = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[141])))
	mJ = m.G9
	mK = m.Env.PyDict_SetItem(m, j, mI, mJ)
	a = m.M
	if mK < gF {
		bb = gF
		goto l
	}
	cF = 0
	mL = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[142])))
	mN = m.G10
	mO = m.Env.PyDict_SetItem(m, j, mM, mN)
	a = m.M
	if mO < cF {
		bb = cF
		goto l
	}
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		bb = cF
		goto l
	}
	gG = 0
	gH = m.G1
	mP = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[138])))
	mQ = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[143])))
	mR = m.Env.PyDict_SetItem(m, k, mP, mQ)
	a = m.M
	if mR < gG {
		ag = b
		ah = P
		ai = k
		aj = gG
		ak = j
		goto j
	}
	gI = 0
	gJ = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[139])))
	mT = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[144])))
	mU = m.Env.PyDict_SetItem(m, k, mS, mT)
	a = m.M
	if mU < gI {
		ag = b
		ah = P
		ai = k
		aj = gI
		ak = j
		goto j
	}
	gK = 0
	gL = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[140])))
	mW = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[145])))
	mX = m.Env.PyDict_SetItem(m, k, mV, mW)
	a = m.M
	if mX < gK {
		ag = b
		ah = P
		ai = k
		aj = gK
		ak = j
		goto j
	}
	gM = 0
	gN = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[141])))
	mZ = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[145])))
	m0 = m.Env.PyDict_SetItem(m, k, mY, mZ)
	a = m.M
	if m0 < gM {
		ag = b
		ah = P
		ai = k
		aj = gM
		ak = j
		goto j
	}
	gO = 0
	gP = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[142])))
	m2 = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[145])))
	m3 = m.Env.PyDict_SetItem(m, k, m1, m2)
	a = m.M
	if m3 < gO {
		ag = b
		ah = P
		ai = k
		aj = gO
		ak = j
		goto j
	}
	gQ = 0
	gR = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[146])))
	m5 = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[147])))
	m6 = m.Env.PyDict_SetItem(m, k, m4, m5)
	a = m.M
	if m6 < gQ {
		ag = b
		ah = P
		ai = k
		aj = gQ
		ak = j
		goto j
	}
	cG = 0
	bj = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[148])))
	m8 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[130])))
	m9 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[71])))
	na = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[149])))
	Q = Fn8092(m, bj+776624, cG, m7, m8, m9, na)
	a = m.M
	if Q == cG {
		ag = b
		ah = P
		ai = k
		aj = cG
		ak = j
		goto j
	}
	nb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+68)) = j
	gS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gS {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = gS + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(Q)+76)) = k
	gT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gT {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = gT + 1
bF:
	gU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gU {
		goto aE
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gV
	if gV != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aE:
	gW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gW {
		goto aF
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gX
	if gX != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aF:
	nc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nd = m.G11
	ne = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[136])))
	if nc != nd {
		goto bG
	}
	nf = m.Env.PyDict_SetItem(m, b, gY, Q)
	a = m.M
	gZ = nf
bH:
	g0 = 0
	if g0 <= gZ {
		goto bI
	}
	f = b
	g = P
	h = Q
	i = g0
	goto b
l:
	cW = 0
	E = b
	F = P
	G = cW
	H = cW
	I = bb
	J = cW
	K = j
	goto g
bG:
	ng = m.Env.PyObject_SetItem(m, b, gY, Q)
	a = m.M
	gZ = ng
	goto bH
bI:
	g1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < g1 {
		goto aG
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = g2
	if g2 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aG:
	a7 = 59
	z = m.Env.PyDict_New(m)
	a = m.M
	if z == 0 {
		p = b
		q = a7
		goto c
	}
	g3 = 0
	g4 = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[138])))
	ni = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[143])))
	nj = m.Env.PyDict_SetItem(m, z, nh, ni)
	a = m.M
	if nj < g3 {
		f = b
		g = a7
		h = z
		i = g3
		goto b
	}
	g5 = 0
	g6 = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[139])))
	nl = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[144])))
	nm = m.Env.PyDict_SetItem(m, z, nk, nl)
	a = m.M
	if nm < g5 {
		f = b
		g = a7
		h = z
		i = g5
		goto b
	}
	g7 = 0
	g8 = m.G1
	nn = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[146])))
	no = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[150])))
	np = m.Env.PyDict_SetItem(m, z, nn, no)
	a = m.M
	if np < g7 {
		f = b
		g = a7
		h = z
		i = g7
		goto b
	}
	cH = 0
	bk = m.G1
	nq = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[151])))
	nr = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[130])))
	ns = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[71])))
	nt = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[152])))
	R = Fn8092(m, bk+776640, cH, nq, nr, ns, nt)
	a = m.M
	if R == cH {
		f = b
		g = a7
		h = z
		i = cH
		goto b
	}
	nu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	nv = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(R)+64)) = cI
	g9 = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < g9 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = g9 + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(R)+76)) = z
	bl = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bl {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bl + 1
	if bl == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bl
	if bl != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
u:
	nw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nx = m.G11
	ny = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[154])))
	if nw != nx {
		goto bK
	}
	nz = m.Env.PyDict_SetItem(m, b, ha, R)
	a = m.M
	hb = nz
bL:
	hc = 0
	if hb < hc {
		l = a7
		n = R
		o = hc
		goto d
	}
	hd = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hd {
		goto aH
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = he
	if he != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aH:
	bm = 88
	A = m.Env.PyDict_New(m)
	a = m.M
	if A == 0 {
		p = b
		q = bm
		goto c
	}
	hf = 0
	hg = m.G1
	nB = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[155])))
	nC = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[122])))
	nD = m.Env.PyDict_SetItem(m, A, nB, nC)
	a = m.M
	if nD < hf {
		cV = hf
		goto v
	}
	hh = 0
	hi = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[156])))
	nF = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[121])))
	nG = m.Env.PyDict_SetItem(m, A, nE, nF)
	a = m.M
	if nG < hh {
		cV = hh
		goto v
	}
	hj = 0
	hk = m.G1
	nH = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[157])))
	nI = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[124])))
	nJ = m.Env.PyDict_SetItem(m, A, nH, nI)
	a = m.M
	if nJ < hj {
		cV = hj
		goto v
	}
	cJ = 0
	hl = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[146])))
	nL = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[147])))
	nM = m.Env.PyDict_SetItem(m, A, nK, nL)
	a = m.M
	if nM < cJ {
		l = bm
		n = A
		o = cJ
		goto d
	}
	bn = m.G1
	nN = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[158])))
	nO = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[130])))
	nP = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[71])))
	nQ = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[159])))
	V = Fn8092(m, bn+776656, 8, nN, nO, nP, nQ)
	a = m.M
	if V == 0 {
		l = bm
		n = A
		o = cJ
		goto d
	}
	nR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+76)) = A
	bo = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bo {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bo + 1
	if bo == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bo
	if bo != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
w:
	nS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nT = m.G11
	nU = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[160])))
	if nS != nT {
		goto bM
	}
	nV = m.Env.PyDict_SetItem(m, b, hm, V)
	a = m.M
	hn = nV
bN:
	ho = 0
	if ho <= hn {
		goto bO
	}
	f = b
	g = bm
	h = V
	i = ho
	goto b
bK:
	nA = m.Env.PyObject_SetItem(m, b, ha, R)
	a = m.M
	hb = nA
	goto bL
v:
	cX = b
	cY = bm
	cZ = A
	c0 = cV
	c1 = 0
	goto O
d:
	cX = b
	cY = l
	cZ = n
	c0 = 0
	c1 = o
	goto O
bM:
	nW = m.Env.PyObject_SetItem(m, b, hm, V)
	a = m.M
	hn = nW
	goto bN
bO:
	hp = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hp {
		goto aI
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hq
	if hq != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aI:
	cK = 107
	W = m.Env.PyDict_New(m)
	a = m.M
	if W == 0 {
		p = b
		q = cK
		goto c
	}
	hr = 0
	hs = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[155])))
	nY = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[122])))
	nZ = m.Env.PyDict_SetItem(m, W, nX, nY)
	a = m.M
	if nZ < hr {
		cU = hr
		goto x
	}
	ht = 0
	hu = m.G1
	n0 = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[146])))
	n1 = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[161])))
	n2 = m.Env.PyDict_SetItem(m, W, n0, n1)
	a = m.M
	if n2 < ht {
		cU = ht
		goto x
	}
	cL = 0
	bp = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[162])))
	n4 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[130])))
	n5 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[71])))
	n6 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[163])))
	X = Fn8092(m, bp+776672, cL, n3, n4, n5, n6)
	a = m.M
	if X == cL {
		cU = cL
		goto x
	}
	n7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+76)) = W
	bq = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bq {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bq + 1
	if bq == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bq
	if bq != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
y:
	n8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n9 = m.G11
	oa = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[164])))
	if n8 != n9 {
		goto bP
	}
	ob = m.Env.PyDict_SetItem(m, b, hv, X)
	a = m.M
	hw = ob
bQ:
	hx = 0
	if hw < hx {
		l = cK
		n = X
		o = hx
		goto d
	}
	hy = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hy {
		goto aJ
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hz
	if hz != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aJ:
	a8 = 115
	B = m.Env.PyDict_New(m)
	a = m.M
	if B == 0 {
		p = b
		q = a8
		goto c
	}
	hA = 0
	hB = m.G1
	od = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[165])))
	oe = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[161])))
	of = m.Env.PyDict_SetItem(m, B, od, oe)
	a = m.M
	if of < hA {
		l = a8
		n = B
		o = hA
		goto d
	}
	hC = 0
	hD = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[155])))
	oh = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[122])))
	oi = m.Env.PyDict_SetItem(m, B, og, oh)
	a = m.M
	if oi < hC {
		l = a8
		n = B
		o = hC
		goto d
	}
	cM = 0
	hE = m.G1
	oj = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[146])))
	ok = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[120])))
	ol = m.Env.PyDict_SetItem(m, B, oj, ok)
	a = m.M
	if ol < cM {
		l = a8
		n = B
		o = cM
		goto d
	}
	br = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[166])))
	on = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[130])))
	oo = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[71])))
	op = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[167])))
	Y = Fn8092(m, br+776688, 8, om, on, oo, op)
	a = m.M
	if Y == 0 {
		l = a8
		n = B
		o = cM
		goto d
	}
	oq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+76)) = B
	bs = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bs {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bs + 1
	if bs == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bs
	if bs != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
z:
	or = *(*int32)(unsafe.Add(a, uint32(b)+4))
	os = m.G11
	ot = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(ot)+uint32(_consts[168])))
	if or != os {
		goto bR
	}
	ou = m.Env.PyDict_SetItem(m, b, hF, Y)
	a = m.M
	hG = ou
bS:
	hH = 0
	if hH <= hG {
		goto bT
	}
	f = b
	g = a8
	h = Y
	i = hH
	goto b
x:
	f = b
	g = cK
	h = W
	i = cU
	goto b
bP:
	oc = m.Env.PyObject_SetItem(m, b, hv, X)
	a = m.M
	hw = oc
	goto bQ
bR:
	ov = m.Env.PyObject_SetItem(m, b, hF, Y)
	a = m.M
	hG = ov
	goto bS
bT:
	hI = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hI {
		goto aK
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hJ
	if hJ != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aK:
	cN = 160
	Z = m.Env.PyDict_New(m)
	a = m.M
	if Z == 0 {
		p = b
		q = cN
		goto c
	}
	hK = 0
	hL = m.G1
	ow = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[165])))
	ox = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[161])))
	oy = m.Env.PyDict_SetItem(m, Z, ow, ox)
	a = m.M
	if oy < hK {
		cT = hK
		goto A
	}
	hM = 0
	hN = m.G1
	oz = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[146])))
	oA = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[169])))
	oB = m.Env.PyDict_SetItem(m, Z, oz, oA)
	a = m.M
	if oB < hM {
		cT = hM
		goto A
	}
	cO = 0
	bt = m.G1
	oC = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[170])))
	oD = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[130])))
	oE = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[71])))
	oF = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[171])))
	aa = Fn8092(m, bt+776704, cO, oC, oD, oE, oF)
	a = m.M
	if aa == cO {
		cT = cO
		goto A
	}
	oG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+76)) = Z
	bu = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bu {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bu + 1
	if bu == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bu
	if bu != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
B:
	oH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oI = m.G11
	oJ = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[172])))
	if oH != oI {
		goto bU
	}
	oK = m.Env.PyDict_SetItem(m, b, hO, aa)
	a = m.M
	hP = oK
bV:
	hQ = 0
	if hP < hQ {
		l = cN
		n = aa
		o = hQ
		goto d
	}
	hR = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hR {
		goto aL
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hS
	if hS != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aL:
	ae = 181
	t = m.Env.PyDict_New(m)
	a = m.M
	if t == 0 {
		p = b
		q = ae
		goto c
	}
	hT = 0
	hU = m.G1
	oM = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[173])))
	oN = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[128])))
	oO = m.Env.PyDict_SetItem(m, t, oM, oN)
	a = m.M
	if oO < hT {
		l = ae
		n = t
		o = hT
		goto d
	}
	hV = 0
	hW = m.G1
	oP = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[174])))
	oQ = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[175])))
	oR = m.Env.PyDict_SetItem(m, t, oP, oQ)
	a = m.M
	if oR < hV {
		l = ae
		n = t
		o = hV
		goto d
	}
	hX = 0
	hY = m.G1
	oS = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[155])))
	oT = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[122])))
	oU = m.Env.PyDict_SetItem(m, t, oS, oT)
	a = m.M
	if oU < hX {
		l = ae
		n = t
		o = hX
		goto d
	}
	hZ = 0
	h0 = m.G1
	oV = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[176])))
	oW = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[177])))
	oX = m.Env.PyDict_SetItem(m, t, oV, oW)
	a = m.M
	if oX < hZ {
		l = ae
		n = t
		o = hZ
		goto d
	}
	h1 = 0
	h2 = m.G1
	oY = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[146])))
	oZ = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[120])))
	o0 = m.Env.PyDict_SetItem(m, t, oY, oZ)
	a = m.M
	if o0 < h1 {
		l = ae
		n = t
		o = h1
		goto d
	}
	cP = 0
	bv = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[178])))
	o2 = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[130])))
	o3 = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[71])))
	o4 = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[179])))
	S = Fn8092(m, bv+776720, cP, o1, o2, o3, o4)
	a = m.M
	if S == cP {
		l = ae
		n = t
		o = cP
		goto d
	}
	o5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	o6 = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(S)+64)) = cQ
	h3 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < h3 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = h3 + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(S)+76)) = t
	bw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bw {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bw + 1
	if bw == 1073741823 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bw
	if bw != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
C:
	o7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o8 = m.G11
	o9 = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[181])))
	if o7 != o8 {
		goto bX
	}
	pa = m.Env.PyDict_SetItem(m, b, h4, S)
	a = m.M
	h5 = pa
bY:
	h6 = 0
	if h6 <= h5 {
		goto bZ
	}
	f = b
	g = ae
	h = S
	i = h6
	goto b
A:
	f = b
	g = cN
	h = Z
	i = cT
	goto b
bU:
	oL = m.Env.PyObject_SetItem(m, b, hO, aa)
	a = m.M
	hP = oL
	goto bV
bX:
	pb = m.Env.PyObject_SetItem(m, b, h4, S)
	a = m.M
	h5 = pb
	goto bY
bZ:
	h7 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < h7 {
		goto aM
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = h8
	if h8 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aM:
	cR = 195
	af = m.Env.PyDict_New(m)
	a = m.M
	if af == 0 {
		p = b
		q = cR
		goto c
	}
	h9 = 0
	ia = m.G1
	pc = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[146])))
	pd = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[147])))
	pe = m.Env.PyDict_SetItem(m, af, pc, pd)
	a = m.M
	if pe < h9 {
		goto aN
	}
	bx = m.G1
	pf = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[182])))
	pg = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[130])))
	ph = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[71])))
	pi = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[183])))
	ab = Fn8092(m, bx+776736, 8, pf, pg, ph, pi)
	a = m.M
	if ab == 0 {
		goto aN
	}
	pj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+76)) = af
	by = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < by {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = by + 1
	if by == 1073741823 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = by
	if by != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
D:
	pk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pl = m.G11
	pm = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[184])))
	if pk != pl {
		goto b0
	}
	pn = m.Env.PyDict_SetItem(m, b, ib, ab)
	a = m.M
	ic = pn
b1:
	id = 0
	if ic < id {
		l = cR
		n = ab
		o = id
		goto d
	}
	ie = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ie {
		goto aO
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ig
	if ig != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aO:
	a9 = 211
	C = m.Env.PyDict_New(m)
	a = m.M
	if C == 0 {
		p = b
		q = a9
		goto c
	}
	ih = 0
	ii = m.G1
	pp = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[185])))
	pq = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[113])))
	pr = m.Env.PyDict_SetItem(m, C, pp, pq)
	a = m.M
	if pr < ih {
		l = a9
		n = C
		o = ih
		goto d
	}
	ij = 0
	ik = m.G1
	ps = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[186])))
	pt = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[113])))
	pu = m.Env.PyDict_SetItem(m, C, ps, pt)
	a = m.M
	if pu < ij {
		l = a9
		n = C
		o = ij
		goto d
	}
	il = 0
	im = m.G1
	pv = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[146])))
	pw = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[145])))
	px = m.Env.PyDict_SetItem(m, C, pv, pw)
	a = m.M
	if px < il {
		l = a9
		n = C
		o = il
		goto d
	}
	cS = 0
	bz = m.G1
	py = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[187])))
	pz = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[130])))
	pA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[71])))
	pB = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[188])))
	ac = Fn8092(m, bz+776752, cS, py, pz, pA, pB)
	a = m.M
	if ac == cS {
		l = a9
		n = C
		o = cS
		goto d
	}
	pC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+76)) = C
	bA = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bA {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bA + 1
	if bA == 1073741823 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bA
	if bA != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
E:
	pD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pE = m.G11
	pF = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[189])))
	if pD != pE {
		goto b2
	}
	pG = m.Env.PyDict_SetItem(m, b, in, ac)
	a = m.M
	io = pG
b3:
	ip = 0
	if ip <= io {
		goto b4
	}
	f = b
	g = a9
	h = ac
	i = ip
	goto b
aN:
	f = b
	g = cR
	h = af
	i = h9
	goto b
b0:
	po = m.Env.PyObject_SetItem(m, b, ib, ab)
	a = m.M
	ic = po
	goto b1
b2:
	pH = m.Env.PyObject_SetItem(m, b, in, ac)
	a = m.M
	io = pH
	goto b3
b4:
	iq = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < iq {
		goto aP
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ir
	if ir != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aP:
	is = m.G1
	pI = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[74])))
	pJ = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[137])))
	it = 40
	pK = m.G8
	aw = Fn8093(m, pK, pJ, pI, b)
	a = m.M
	if aw == 0 {
		p = b
		q = it
		goto c
	}
	pL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aw)
	a = m.M
	iu = 0
	iv = m.G1
	pM = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[71])))
	pN = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[137])))
	pO = m.Env.PyDict_SetItem(m, pM, pN, aw)
	a = m.M
	if !(iu <= pO) {
		f = b
		g = it
		h = aw
		i = iu
		goto b
	}
	iw = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < iw {
		goto aQ
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ix
	if ix != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aQ:
	iy = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < iy {
		goto aR
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = iz
	if iz != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
aR:
	ba = m.Env.PyDict_New(m)
	a = m.M
	if ba == 0 {
		goto e
	}
	iA = 0
	iB = m.G1
	pP = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[71])))
	pQ = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[190])))
	pR = m.Env.PyDict_SetItem(m, pP, pQ, ba)
	a = m.M
	if !(iA <= pR) {
		f = ba
		g = 1
		h = iA
		i = 0
		goto b
	}
	iC = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < iC {
		goto h
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = iD
	if iD != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	goto h
aW:
	pZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if pZ != 0 {
		goto h
	}
	p0 = m.G1
	p1 = m.G3
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)))
	m.Env.PyErr_SetString(m, p2, p0+19308)
	a = m.M
	goto h
aY:
	jd = 0
	goto aZ
}
func Fn8728(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cY, lj, b, bV, cZ, c0, eg, c1, eh, c2, ei, c3, ej, c4, ek, c5 int32
	var el, c6, em, c7, lk, ll, en, lm, bW, eo, az, ln, c8, lo, c9, lp int32
	var da, lq, db, lr, dc, ls, bX, ep, dd, de, eq, df, er, dg, es, dh int32
	var et, di, eu, dj, ev, lt, bY, ew, a3, lu, ex, ey, lv, lw, lx, v int32
	var s, aF, ez, eA, ly, e, eB, lz, ac, lA, eC, lB, dk, lC, eD, ad int32
	var lD, lE, lF, lG, lH, bZ, eE, eF, lI, a4, dl, eG, dm, eH, eI, eJ int32
	var eK, a5, eL, dn, do, dp, lJ, lK, dq, eM, lL, lM, a6, lN, lO, a7 int32
	var eN, b0, eO, eP, lP, lQ, b1, lR, lS, a8, eQ, eR, w, aG, eS, eT int32
	var lT, lU, eU, O, eV, eW, aH, eX, lV, lW, eY, eZ, e0, e1, e2, b2 int32
	var aa, lX, e3, ae, lY, b3, dr, b4, b5, e4, b6, f, a9, aA, ab, P int32
	var c, Q, R, S, k, l, T, U, lZ, l4, e5, l5, ds, e6, dt, e7 int32
	var du, e8, dv, e9, fa, l6, l7, l8, fb, fc, l9, ma, dw, b7, fd, fe int32
	var ff, b8, o, ba, fg, mb, mc, fh, fi, b9, fj, md, dx, ca, fk, me int32
	var dy, cb, fl, mf, fm, dz, fn, fo, bb, mg, mh, mi, mj, dA, fp, fq int32
	var fr, mk, ml, mm, cc, fs, cd, ft, ce, fu, dB, fv, fw, fx, dC, fy int32
	var fz, bc, bd, be, bf, fA, fB, y, fC, fD, mn, mo, bg, aO, dD, mp int32
	var fE, aI, mq, aP, mr, bh, ms, mt, fF, fG, fH, fI, fJ, fK, fL, d int32
	var i, h, q, fM, fN, fO, fP, fQ, fR, fS, fT, mu, mv, mw, mx, fU int32
	var fV, fW, fX, cf, fY, my, mz, fZ, f0, mA, dE, mB, bi, f1, f2, mC int32
	var mD, mE, f3, af, mF, f4, mG, f5, mH, mI, ag, f6, f7, f8, f9, mJ int32
	var mK, dF, dG, ga, gb, gc, gd, ge, bj, aQ, gf, t, gg, gh, gi, gj int32
	var gk, gl, mL, mM, gm, gn, cg, gp, mN, gq, dH, gr, gs, bk, mO, mP int32
	var mQ, mR, dI, gt, gu, gv, mS, mT, mU, ch, gw, dJ, gx, gy, gz, dK int32
	var bl, bm, gA, gB, V, gC, gD, mV, dL, aB, bn, gE, mW, mX, gF, gG int32
	var gH, gI, gJ, g, j, gK, gL, gM, gN, mY, bo, mZ, m0, dM, m1, m2 int32
	var m3, m4, gO, ah, m5, m6, m7, m8, m9, dN, gP, gQ, gR, gS, na, nb int32
	var nc, nd, ne, nf, gT, gU, gV, gW, ng, nh, ni, nj, bp, gX, gY, nk int32
	var gZ, nl, g0, nm, g1, g2, g3, nn, dO, no, np, nq, nr, bq, ns, g4 int32
	var nt, g5, nu, nv, nw, nx, g6, ny, aC, br, g7, g8, g9, ha, hb, hc int32
	var nz, nA, aR, dP, hd, he, hf, nB, nC, nD, nE, nF, nG, nH, nI, hg int32
	var hh, nJ, aS, bs, bt, hi, hj, hk, hl, n, p, hm, nK, nL, r, hn int32
	var ho, dQ, ci, hp, hq, nM, nN, hr, hs, cj, ht, nO, hu, dR, hv, hw int32
	var bu, nP, nQ, nR, nS, hx, hy, hz, nT, nU, nV, ck, hA, dS, hB, hC int32
	var hD, dT, bv, bw, hE, hF, W, hG, hH, nW, dU, aJ, bx, nX, nY, hI int32
	var hJ, hK, hL, hM, ai, x, hN, hO, hP, hQ, hR, nZ, n0, cl, hS, hT int32
	var hU, hV, hW, n1, n2, Y, hX, hY, hZ, h0, h1, h2, n3, n4, h3, dV int32
	var n5, h4, h5, n6, n7, n8, n9, oa, ob, oc, od, h6, h7, oe, Z, of int32
	var aK, h8, og, oh, u, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, oi int32
	var oj, ik, il, cm, im, ok, in, dW, io, ip, by, ol, om, on, oo, dX int32
	var iq, ir, is, op, oq, or, cn, it, dY, iu, iv, dZ, iw, bz, bA, ix int32
	var iy, iz, X, iA, iB, os, d0, aL, bB, ot, ou, iC, iD, iE, iF, iG int32
	var aj, aD, iH, iI, iJ, iK, iL, ov, ow, ak, iM, iN, iO, iP, co, iQ int32
	var ox, oy, iR, iS, iT, iU, iV, iW, iX, oz, iY, iZ, oA, oB, oC, cp int32
	var cq, i0, i1, i2, i3, i4, oD, i5, i6, oE, oF, oG, d1, d2, d3, d4 int32
	var d5, cr, i7, cs, ct, cu, d6, cv, cw, i8, i9, ja, jb, d7, oH, jc int32
	var jd, oI, oJ, oK, d8, d9, ea, eb, cx, cy, cz, je, jf, jg, jh, ji int32
	var jj, jk, jl, jm, jn, jo, jp, jq, jr, js, jt, ju, cA, cB, cC, cD int32
	var jv, jw, oL, oM, oN, oO, oP, jx, jy, jz, jA, jB, jC, jD, jE, jF int32
	var jG, jH, jI, jJ, ec, ed, jK, jL, jM, jN, jO, jP, jQ, jR, al, am int32
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, ee, jS, jT, z int32
	var A, B, C, D, E, F, G, H, I, J, K, L, N, cE, bC, bD int32
	var aM, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, aE, bO, bP, jU, jV int32
	var jW, jX, jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7, bQ, bR, bS, bT int32
	var j8, j9, ka, kb, kc, kd, ke, kf, kg, kh, ki, kj, kk, kl, km, kn int32
	var ko, kp, kq, kr, cF, aT, aU, cG, aV, aW, aX, aY, aZ, a0, ks, kt int32
	var ku, kv, kw, kx, ky, kz, kA, kB, kC, kD, kE, kF, kG, kH, kI, kJ int32
	var cH, cI, kK, kL, aN, cJ, kM, kN, cK, kO, kP, cL, kQ, kR, cM, kS int32
	var kT, cN, kU, kV, cO, kW, kX, cP, kY, kZ, a1, cQ, oQ, oR, oS, cR int32
	var k0, k1, cS, k2, k3, cT, k4, k5, cU, k6, k7, cV, k8, k9, cW, la int32
	var lb, cX, lc, ld, le, bU int32
	var ef, oT, oU, oV, oW, oX, oY, lf, lg, oZ, o0, lh, li int64
	var a2, o1, o2 float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = lu, lx, mj, mm, mR, mU, nS, nV, oo, or, oC, oG, oK, oP, oS
	cY = 0
	ef = 0
	lj = m.G0
	b = lj - 320
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ef
	bV = m.G1
	oT = *(*int64)(unsafe.Add(a, uint32(bV)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = oT
	oU = *(*int64)(unsafe.Add(a, uint32(bV)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = oU
	oV = *(*int64)(unsafe.Add(a, uint32(bV)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = oV
	oW = *(*int64)(unsafe.Add(a, uint32(bV)+uint32(_consts[194])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = oW
	if l3 == cY {
		goto as
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cZ < 0 {
		goto B
	}
	if cZ == 0 {
		goto as
	}
	switch l2 {
	case 0:
		goto at
	case 1:
		goto au
	case 2:
		goto av
	case 3:
		goto aw
	case 4:
		goto ax
	case 5:
		goto ay
	case 6:
		goto az
	case 7:
		goto bS
	default:
	}
bT:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	a3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a3 + 10798
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a3 + 20997
	lu = base.B2i32(l2 < 6)
	if l2 < 6 {
		goto bU
	}
	ex = a3 + 4790
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ex
	if l2 < 6 {
		goto bW
	}
	ey = 7
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ey
	lv = m.G15
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	lx = m.Env.PyErr_Format(m, lw, a3+99579, b)
	a = m.M
j:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if cS == 0 {
		goto C
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < k2 {
		goto C
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = k3
	if k3 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
C:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if cT == 0 {
		goto D
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < k4 {
		goto D
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = k5
	if k5 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
D:
	cU = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if cU == 0 {
		goto E
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < k6 {
		goto E
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = k7
	if k7 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
E:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if cV == 0 {
		goto F
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < k8 {
		goto F
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = k9
	if k9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
F:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if cW == 0 {
		goto G
	}
	la = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < la {
		goto G
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = lb
	if lb != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
G:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if cX == 0 {
		goto H
	}
	lc = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < lc {
		goto H
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = ld
	if ld != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
H:
	le = m.G1
	Fn8629(m, le+10781, 218, le+2648)
	a = m.M
	bU = 0
k:
	m.G0 = b + 320
	return bU
B:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if cR == 0 {
		goto j
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < k0 {
		goto j
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = k1
	if k1 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
	goto j
e:
	*(*int32)(unsafe.Add(a, uint32(b+240))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 6
	cQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cQ + 10798
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cQ + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cQ + 20997
	oQ = m.G15
	oR = *(*int32)(unsafe.Add(a, uint32(oQ)))
	oS = m.Env.PyErr_Format(m, oR, cQ+99579, b+224)
	a = m.M
	goto B
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+308))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+304))
	ez = *(*int32)(unsafe.Add(a, uint32(b)+300))
	eA = *(*int32)(unsafe.Add(a, uint32(b)+296))
	ly = *(*int32)(unsafe.Add(a, uint32(b)+292))
	e = *(*int32)(unsafe.Add(a, uint32(b)+288))
	eB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eB {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = eB + 1
bY:
	lz = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[195])))
	lA = m.G5
	if ac == lA {
		goto aA
	}
	if s == ac {
		goto c
	}
	eC = *(*int32)(unsafe.Add(a, uint32(s)+4))
	lB = m.G34
	if eC != lB {
		goto bZ
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(s)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if 15 < uint32(dk) {
		goto b0
	}
	lC = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if base.F64_lt(a2, base.F64_convert_i32_s(lC*(1-dk&3))) == 0 {
		goto c
	}
l:
	eP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eP
	lP = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = lQ
	b1 = 221
	lR = m.G26
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	a8 = Fn8624(m, lS, b+260, -2147483647)
	a = m.M
	if a8 == eP {
		aG = b1
		goto f
	}
	Fn8704(m, a8)
	a = m.M
	eQ = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < eQ {
		aG = b1
		goto f
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = eR
	if eR != 0 {
		aG = b1
		goto f
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	aG = b1
f:
	eS = m.G1
	Fn8629(m, eS+10781, aG, eS+2648)
	a = m.M
	cH = 0
	cI = v
b1:
	kK = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < kK {
		aN = cH
		goto I
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = kL
	if kL != 0 {
		aN = cH
		goto I
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
	aN = cH
I:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if cJ == 0 {
		goto J
	}
	kM = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < kM {
		goto J
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = kN
	if kN != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
J:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if cK == 0 {
		goto K
	}
	kO = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < kO {
		goto K
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = kP
	if kP != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
K:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if cL == 0 {
		goto L
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < kQ {
		goto L
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = kR
	if kR != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
L:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if cM == 0 {
		goto M
	}
	kS = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < kS {
		goto M
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = kT
	if kT != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
M:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if cN == 0 {
		goto N
	}
	kU = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < kU {
		goto N
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = kV
	if kV != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
N:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if cO == 0 {
		goto O
	}
	kW = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < kW {
		goto O
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = kX
	if kX != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
O:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if cP == 0 {
		bU = aN
		goto k
	}
	kY = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < kY {
		bU = aN
		goto k
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = kZ
	if kZ != 0 {
		bU = aN
		goto k
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
	bU = aN
	goto k
as:
	switch l2 + -6 {
	case 0:
		dd = cY
		goto aB
	case 1:
		goto b2
	default:
		goto bT
	}
at:
	c7 = 0
	lk = m.G1
	ll = Fn8691(m, l3, l1+l2<<2, b+256, c7, b+288, l2, cZ, lk+10798, c7)
	a = m.M
	if ll < c7 {
		goto B
	}
	en = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if en != 0 {
		az = en
		goto b3
	}
	lm = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[195])))
	eo = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < eo {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = eo + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = bW
	az = bW
b3:
	if 5 < uint32(l2) {
		v = az
		goto b
	}
	ln = *(*int32)(unsafe.Add(a, uint32(b+288+l2<<2)))
	if ln != 0 {
		goto b5
	}
	a1 = l2
	goto e
au:
	c6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	em = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < em {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = em + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = c6
	goto at
av:
	c5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	el = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < el {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = el + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = c5
	goto au
aw:
	c4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ek = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < ek {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = ek + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = c4
	goto av
ax:
	c3 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ej = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < ej {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = ej + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = c3
	goto aw
ay:
	c2 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ei = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < ei {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = ei + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = c2
	goto ax
az:
	c1 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	eh = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < eh {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = eh + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = c1
	goto ay
bS:
	c0 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	eg = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < eg {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = eg + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = c0
	goto az
b5:
	c8 = l2 + 1
	if c8 == 6 {
		v = az
		goto b
	}
	lo = *(*int32)(unsafe.Add(a, uint32(b+288+c8<<2)))
	if lo == 0 {
		a1 = c8
		goto e
	}
	c9 = l2 + 2
	if c9 == 6 {
		v = az
		goto b
	}
	lp = *(*int32)(unsafe.Add(a, uint32(b+288+c9<<2)))
	if lp == 0 {
		a1 = c9
		goto e
	}
	da = l2 + 3
	if da == 6 {
		v = az
		goto b
	}
	lq = *(*int32)(unsafe.Add(a, uint32(b+288+da<<2)))
	if lq == 0 {
		a1 = da
		goto e
	}
	db = l2 + 4
	if db == 6 {
		v = az
		goto b
	}
	lr = *(*int32)(unsafe.Add(a, uint32(b+288+db<<2)))
	if lr == 0 {
		a1 = db
		goto e
	}
	dc = l2 + 5
	if dc == 6 {
		v = az
		goto b
	}
	ls = *(*int32)(unsafe.Add(a, uint32(b+288+dc<<2)))
	if ls == 0 {
		a1 = dc
		goto e
	}
	v = az
	goto b
aB:
	de = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	eq = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < eq {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = eq + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = de
	df = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	er = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < er {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = er + 1
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	es = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < es {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = es + 1
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	et = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < et {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = et + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < eu {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(di))) = eu + 1
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(l1)))
	ev = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < ev {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = ev + 1
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dj
	if dd != 0 {
		v = dd
		goto b
	}
	lt = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[195])))
	ew = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < ew {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = ew + 1
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = bY
	v = bY
	goto b
b2:
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ep = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ep {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = ep + 1
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = bX
	dd = bX
	goto aB
bU:
	ex = a3 + 5543
	goto bV
bW:
	ey = 6
	goto bX
cl:
	eT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eT {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = eT + 1
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ly
	lT = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = e
	eU = 0
	O = m.Env.PyObject_VectorcallMethod(m, lU, b+256, int32(-2147483646), eU)
	a = m.M
	eV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eV {
		goto aC
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eW
	if eW != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aC:
	if O != 0 {
		goto cn
	}
	aH = 0
	kh = 224
	ki = aH
	kj = eU
	kk = v
	kl = aH
	km = aH
	kn = aH
	ko = aH
	kp = aH
	kq = aH
co:
	kr = m.G1
	Fn8629(m, kr+10781, kh, kr+2648)
	a = m.M
	cF = 0
	aT = ki
	aU = kj
	cG = kk
	aV = kl
	aW = km
	aX = kn
	aY = ko
	aZ = kp
	a0 = kq
aD:
	ks = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ks {
		goto aE
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = kt
	if kt != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aE:
	if aU == 0 {
		goto P
	}
	ku = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ku {
		goto P
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = kv
	if kv != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
P:
	if aT == 0 {
		goto Q
	}
	kw = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < kw {
		goto Q
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = kx
	if kx != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
Q:
	if aV == 0 {
		goto R
	}
	ky = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ky {
		goto R
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = kz
	if kz != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
R:
	if aW == 0 {
		goto S
	}
	kA = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < kA {
		goto S
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = kB
	if kB != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
S:
	if aX == 0 {
		goto T
	}
	kC = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < kC {
		goto T
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = kD
	if kD != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
T:
	if aY == 0 {
		goto U
	}
	kE = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < kE {
		goto U
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = kF
	if kF != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
U:
	if aZ == 0 {
		goto V
	}
	kG = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < kG {
		goto V
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = kH
	if kH != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
V:
	if a0 == 0 {
		goto W
	}
	kI = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < kI {
		goto W
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = kJ
	if kJ != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
W:
	if cG == 0 {
		aN = cF
		goto I
	}
	cH = cF
	cI = cG
	goto b1
c:
	w = m.Env.PyList_New(m, int32(0))
	a = m.M
	if w != 0 {
		goto cl
	}
	aG = 222
	goto f
aF:
	if eO == 0 {
		goto c
	}
	goto l
m:
	eO = int32(uint32(b0) >> 31)
	goto aF
X:
	if a7 == 0 {
		goto c
	}
	if a4&2 != 0 {
		goto cp
	}
	eN = a7
cq:
	b0 = eN
	goto m
cr:
	lN = *(*int32)(unsafe.Add(a, uint32(s)+12))
	lO = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	a7 = lN - lO
	goto X
n:
	if 0 <= a6 {
		eO = a6
		goto aF
	}
	aG = 220
	goto f
aA:
	lL = m.Env.PyObject_RichCompare(m, s, ac, int32(0))
	a = m.M
	lM = Fn8729(m, lL)
	a = m.M
	a6 = lM
	goto n
bZ:
	lI = m.G12
	if eC != lI {
		goto aA
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if a4 != dl {
		goto cs
	}
	a5 = int32(uint32(a4) >> 3)
ct:
	if a5 == 0 {
		goto c
	}
	if a5 == 1 {
		goto cr
	}
	eL = a5<<2 + 8
	dn = a5
	do = ac + eL
	dp = s + eL
cu:
	lJ = *(*int32)(unsafe.Add(a, uint32(dp)))
	lK = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = lJ - lK
	if uint32(dn) < 2 {
		a7 = dq
		goto X
	}
	eM = -4
	if dq == 0 {
		dn = dn + -1
		do = do + eM
		dp = dp + eM
		goto cu
	}
	a7 = dq
	goto X
b0:
	if uint64(base.I64_reinterpret_f64(a2)<<1) < 18437736874454810624 {
		goto cv
	}
	if base.F64_lt(a2, float64(0)) == 0 {
		goto c
	}
	goto l
cv:
	eD = dk & 3
	if base.F64_ge(a2, float64(0)) == 0 {
		goto cw
	}
	if 1 < uint32(eD) {
		goto c
	}
	if base.F64_lt(a2, float64(1.073741824e+09)) != 0 {
		goto l
	}
cx:
	ad = m.Env.PyObject_RichCompare(m, s, ac, int32(0))
	a = m.M
	if ad != 0 {
		goto cy
	}
	aG = 220
	goto f
cw:
	if eD == 0 {
		goto l
	}
	if base.F64_gt(a2, float64(-1.073741824e+09)) != 0 {
		goto c
	}
	goto cx
cy:
	lD = m.G9
	if ad == lD {
		goto aG
	}
	lE = m.G10
	if ad == lE {
		goto aG
	}
	lF = m.G5
	if ad != lF {
		goto cz
	}
aG:
	lG = m.G9
	bZ = base.B2i32(ad == lG)
cA:
	eE = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eE {
		a6 = bZ
		goto n
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eF
	if eF != 0 {
		a6 = bZ
		goto n
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	a6 = bZ
	goto n
cz:
	lH = m.Env.PyObject_IsTrue(m, ad)
	a = m.M
	bZ = lH
	goto cA
cs:
	eG = 3
	dm = a4 & eG
	eH = dl & eG
	if !(uint32(dm) <= uint32(eH)) {
		b0 = -1
		goto m
	}
	if !(uint32(eH) <= uint32(dm)) {
		b0 = 1
		goto m
	}
	eI = 3
	eJ = int32(uint32(a4) >> (uint(eI) % 32))
	eK = (eJ - int32(uint32(dl)>>(uint(eI)%32))) * (1 - dm)
	if eK != 0 {
		b0 = eK
		goto m
	}
	a5 = eJ
	goto ct
cp:
	eN = 0 - a7
	goto cq
cn:
	eX = *(*int32)(unsafe.Add(a, uint32(O)+4))
	lV = m.G31
	if eX == lV {
		goto cB
	}
	lW = m.G32
	if eX != lW {
		goto cC
	}
cB:
	eY = *(*int32)(unsafe.Add(a, uint32(O)))
	if eY <= 1073741823 {
		goto cD
	}
	b6 = 0
	f = O
	a9 = 0
Y:
	aA = 0
	ab = b6
	P = aA
	c = v
	Q = aA
	R = aA
	S = aA
	k = aA
	l = aA
	T = aA
	U = aA
o:
	if a9 != 0 {
		goto cE
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	l4 = m.G31
	e5 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if lZ != l4 {
		goto cF
	}
	if e5 <= ab {
		goto p
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ds = *(*int32)(unsafe.Add(a, uint32(l5+ab<<2)))
	e6 = *(*int32)(unsafe.Add(a, uint32(ds)))
	if e6 < 1073741824 {
		du = ds
		e8 = e6
		goto aH
	}
	dv = ds
aI:
	o = dv
	ba = ab + 1
cG:
	fg = *(*int32)(unsafe.Add(a, uint32(o)+4))
	mb = m.G32
	if fg == mb {
		goto cH
	}
	mc = m.G31
	if fg != mc {
		goto cI
	}
	fh = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if fh != 4 {
		bb = fh
		goto aJ
	}
	fi = *(*int32)(unsafe.Add(a, uint32(o)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(fi)))
	fj = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < fj {
		dx = fi
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = fj + 1
	md = *(*int32)(unsafe.Add(a, uint32(o)+12))
	dx = md
cJ:
	ca = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < fk {
		dy = dx
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = fk + 1
	me = *(*int32)(unsafe.Add(a, uint32(o)+12))
	dy = me
cK:
	cb = *(*int32)(unsafe.Add(a, uint32(dy)+8))
	fl = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < fl {
		fm = dy
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = fl + 1
	mf = *(*int32)(unsafe.Add(a, uint32(o)+12))
	fm = mf
cL:
	dz = *(*int32)(unsafe.Add(a, uint32(fm)+12))
	fn = *(*int32)(unsafe.Add(a, uint32(dz)))
	if fn <= 1073741823 {
		fw = b9
		fx = cb
		dC = dz
		fy = fn
		fz = ca
		goto aK
	}
	bc = b9
	bd = cb
	be = dz
	bf = ca
aL:
	fA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fA {
		d = bc
		i = bd
		h = be
		q = bf
		goto q
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fB
	if fB == 0 {
		fH = o
		fI = bc
		fJ = bd
		fK = be
		fL = bf
		goto aM
	}
	d = bc
	i = bd
	h = be
	q = bf
q:
	if Q == 0 {
		goto Z
	}
	fM = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fM {
		goto Z
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fN
	if fN != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
Z:
	if P == 0 {
		goto aa
	}
	fO = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fO {
		goto aa
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fP
	if fP != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aa:
	if R == 0 {
		goto ab
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fQ {
		goto ab
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fR
	if fR != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ab:
	if S == 0 {
		goto ac
	}
	fS = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fS {
		goto ac
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fT
	if fT != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ac:
	mu = m.G9
	if d == mu {
		goto aN
	}
	mv = m.G10
	if d == mv {
		goto aN
	}
	mw = m.G5
	if d != mw {
		goto cM
	}
aN:
	mx = m.G9
	fW = base.B2i32(d == mx)
cN:
	if fW == 0 {
		goto aO
	}
	fX = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cf = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if fX <= cf {
		goto aP
	}
	if cf <= fX>>1 {
		goto aP
	}
	fY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fY {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fY + 1
cO:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = cf + 1
	my = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(my+cf<<2))) = d
aO:
	fZ = m.G5
	if q == fZ {
		ab = ba
		P = fZ
		Q = d
		R = i
		S = h
		goto o
	}
	f0 = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[198])))
	dE = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[199])))
	mB = *(*int32)(unsafe.Add(a, uint32(dE)+12))
	bi = m.Env.X_PyDict_GetItem_KnownHash(m, mA, dE, mB)
	a = m.M
	if bi == 0 {
		goto cP
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < f1 {
		af = bi
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = f1 + 1
	af = bi
aQ:
	mF = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[200])))
	mG = *(*int32)(unsafe.Add(a, uint32(af)+4))
	f5 = *(*int32)(unsafe.Add(a, uint32(mG)+72))
	if f5 == 0 {
		goto cQ
	}
	mH = m.T0[f5].(func(*base.Module, int32, int32) int32)(m, af, f4)
	a = m.M
	ag = mH
cR:
	f6 = 236
	if ag != 0 {
		goto cS
	}
	f7 = 0
	je = f6
	jf = f7
	jg = af
	jh = f7
cT:
	ji = je
	jj = jf
	jk = jg
	jl = jh
	jm = 0
cU:
	jn = U
	jo = T
	jp = ji
	jq = jj
	jr = jk
	js = jl
	jt = jm
	ju = 0
cV:
	bC = q
	bD = d
	aM = f
	bE = c
	bF = i
	bG = h
	bH = jn
	bI = jo
	bJ = k
	bK = l
	bL = jp
	bM = jq
	bN = jr
	aE = js
	bO = jt
	bP = ju
r:
	jU = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < jU {
		goto aR
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = jV
	if jV != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aR:
	if aE == 0 {
		goto ad
	}
	jW = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < jW {
		goto ad
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = jX
	if jX != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
ad:
	jY = bC
	jZ = bD
	j0 = bE
	j1 = bF
	j2 = bG
	j3 = bH
	j4 = bI
	j5 = bJ
	j6 = bK
	j7 = bL
	bQ = bM
	bR = bN
	bS = bP
	bT = bO
cW:
	if bQ == 0 {
		goto ae
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < j8 {
		goto ae
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = j9
	if j9 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
ae:
	if bR == 0 {
		goto af
	}
	ka = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < ka {
		goto af
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = kb
	if kb != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
af:
	if bT == 0 {
		goto ag
	}
	kc = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < kc {
		goto ag
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = kd
	if kd != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
ag:
	if bS == 0 {
		goto ah
	}
	ke = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ke {
		goto ah
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = kf
	if kf != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
ah:
	kg = m.G1
	Fn8629(m, kg+10781, j7, kg+2648)
	a = m.M
	cF = 0
	aT = jY
	aU = jZ
	cG = j0
	aV = j1
	aW = j2
	aX = j3
	aY = j4
	aZ = j5
	a0 = j6
	goto aD
a:
	cE = 0
	if B == cE {
		jY = z
		jZ = A
		j0 = C
		j1 = D
		j2 = E
		j3 = F
		j4 = G
		j5 = H
		j6 = I
		j7 = J
		bQ = K
		bR = L
		bS = cE
		bT = N
		goto cW
	}
	bC = z
	bD = A
	aM = B
	bE = C
	bF = D
	bG = E
	bH = F
	bI = G
	bJ = H
	bK = I
	bL = J
	bM = K
	bN = L
	aE = cE
	bO = N
	bP = cE
	goto r
d:
	ee = 0
	jS = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < jS {
		z = am
		A = an
		B = ao
		C = ap
		D = aq
		E = ar
		F = as
		G = at
		H = au
		I = av
		J = aw
		K = ax
		L = ay
		N = ee
		goto a
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = jT
	if jT != 0 {
		z = am
		A = an
		B = ao
		C = ap
		D = aq
		E = ar
		F = as
		G = at
		H = au
		I = av
		J = aw
		K = ax
		L = ay
		N = ee
		goto a
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	z = am
	A = an
	B = ao
	C = ap
	D = aq
	E = ar
	F = as
	G = at
	H = au
	I = av
	J = aw
	K = ax
	L = ay
	N = ee
	goto a
aS:
	if 1073741823 < dr {
		b6 = b3
		f = b4
		a9 = b5
		goto Y
	}
	e4 = dr + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = e4
	if e4 != 0 {
		b6 = b3
		f = b4
		a9 = b5
		goto Y
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	b6 = b3
	f = b4
	a9 = b5
	goto Y
cC:
	e1 = 224
	e2 = 0
	b2 = m.Env.PyObject_GetIter(m, O)
	a = m.M
	if b2 != 0 {
		goto cX
	}
	aa = 0
	al = O
	am = aa
	an = aa
	ao = aa
	ap = v
	aq = aa
	ar = aa
	as = aa
	at = aa
	au = aa
	av = aa
	aw = e1
	ax = e2
	ay = aa
	goto d
cD:
	eZ = eY + 1
	*(*int32)(unsafe.Add(a, uint32(O))) = eZ
	e0 = 0
	b3 = e0
	dr = eZ
	b4 = O
	b5 = e0
	goto aS
cX:
	lX = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(lX)+112))
	if e3 == 0 {
		ae = 0
		al = O
		am = ae
		an = ae
		ao = b2
		ap = v
		aq = ae
		ar = ae
		as = ae
		at = ae
		au = ae
		av = ae
		aw = e1
		ax = e2
		ay = ae
		goto d
	}
	lY = *(*int32)(unsafe.Add(a, uint32(O)))
	b3 = -1
	dr = lY
	b4 = b2
	b5 = e3
	goto aS
aT:
	al = jK
	am = jL
	an = jM
	ao = f
	ap = c
	aq = jN
	ar = jO
	as = U
	at = T
	au = k
	av = l
	aw = jP
	ax = jQ
	ay = jR
	goto d
ai:
	jK = o
	jL = P
	jM = Q
	jN = R
	jO = S
	jP = ec
	jQ = ed
	jR = 0
	goto aT
aU:
	bC = P
	bD = Q
	aM = jD
	bE = c
	bF = R
	bG = S
	bH = U
	bI = T
	bJ = k
	bK = l
	bL = jE
	bM = jF
	bN = jG
	aE = jH
	bO = jI
	bP = jJ
	goto r
aV:
	jD = jx
	jE = jy
	jF = jz
	jG = jA
	jH = jB
	jI = jC
	jJ = 0
	goto aU
s:
	jv = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < jv {
		goto aW
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = jw
	if jw != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aW:
	oL = Fn8727(m)
	a = m.M
	if oL != 0 {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cA
	oM = m.G1
	oN = m.G26
	oO = *(*int32)(unsafe.Add(a, uint32(oN)))
	oP = m.Env.PyErr_Format(m, oO, oM+42843, b+208)
	a = m.M
cY:
	jx = f
	jy = 223
	jz = cD
	jA = cC
	jB = aO
	jC = 0
	goto aV
t:
	je = cx
	jf = cy
	jg = 0
	jh = cz
	goto cT
aj:
	cx = ea
	cy = 0
	cz = eb
	goto t
aX:
	ea = 236
	eb = 0
	goto aj
ak:
	jK = t
	jL = q
	jM = d
	jN = i
	jO = h
	jP = d8
	jQ = d9
	jR = 0
	goto aT
aY:
	i9 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < i9 {
		goto aZ
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ja
	if ja != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aZ:
	jb = 236
	d7 = 0
	oH = Fn8727(m)
	a = m.M
	if oH == d7 {
		goto cZ
	}
	cx = jb
	cy = aB
	cz = d7
	goto t
u:
	cw = 0
	bC = q
	bD = d
	aM = f
	bE = cv
	bF = i
	bG = h
	bH = g
	bI = j
	bJ = k
	bK = l
	bL = 239
	bM = cw
	bN = cw
	aE = dO
	bO = cw
	bP = cw
	goto r
v:
	d6 = 0
	jn = g
	jo = j
	jp = cs
	jq = ct
	jr = d6
	js = cu
	jt = d6
	ju = d6
	goto cV
a0:
	cs = i7
	ct = gk
	cu = 0
	goto v
a1:
	z = n
	A = d
	B = f
	C = p
	D = i
	E = h
	F = g
	G = j
	H = k
	I = l
	J = dQ
	K = hx
	L = 0
	N = r
	goto a
a2:
	cr = 0
	if d1 == cr {
		z = n
		A = d
		B = f
		C = p
		D = i
		E = h
		F = g
		G = j
		H = d2
		I = d3
		J = d4
		K = d5
		L = cr
		N = cr
		goto a
	}
	al = d1
	am = n
	an = d
	ao = f
	ap = p
	aq = i
	ar = h
	as = g
	at = j
	au = d2
	av = d3
	aw = d4
	ax = d5
	ay = cr
	goto d
a3:
	i3 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < i3 {
		goto a4
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = i4
	if i4 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
a4:
	oD = Fn8727(m)
	a = m.M
	if oD != 0 {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = i2
	i5 = m.G1
	if aJ != 0 {
		goto c1
	}
	i6 = 20997
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i5 + i6
	oE = m.G26
	oF = *(*int32)(unsafe.Add(a, uint32(oE)))
	oG = m.Env.PyErr_Format(m, oF, i5+42843, b+112)
	a = m.M
c0:
	d1 = aJ
	d2 = k
	d3 = l
	d4 = 255
	d5 = 0
	goto a2
a5:
	i1 = 0
	z = n
	A = d
	B = f
	C = p
	D = i
	E = h
	F = g
	G = j
	H = ai
	I = x
	J = i0
	K = i1
	L = ci
	N = i1
	goto a
w:
	z = n
	A = d
	B = f
	C = p
	D = i
	E = h
	F = g
	G = j
	H = Y
	I = x
	J = cp
	K = cq
	L = 0
	N = u
	goto a
c3:
	iW = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < iW {
		goto a6
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = iX
	if iX != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
a6:
	oz = Fn8727(m)
	a = m.M
	if oz != 0 {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = iV
	iY = m.G1
	if aL != 0 {
		goto c5
	}
	iZ = 20997
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iY + iZ
	oA = m.G26
	oB = *(*int32)(unsafe.Add(a, uint32(oA)))
	oC = m.Env.PyErr_Format(m, oB, iY+42843, b+64)
	a = m.M
c4:
	z = n
	A = d
	B = f
	C = p
	D = i
	E = h
	F = g
	G = j
	H = Y
	I = x
	J = iz
	K = 0
	L = aL
	N = 0
	goto a
a7:
	b8 = 0
	jx = fe
	jy = ff
	jz = b8
	jA = b8
	jB = b8
	jC = b8
	goto aV
p:
	fb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fb {
		goto a8
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fc
	if fc != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a8:
	l9 = m.G1
	ma = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[201])))
	dw = m.Env.PyUnicode_Join(m, ma, w)
	a = m.M
	if dw != 0 {
		goto c7
	}
	kh = 270
	ki = P
	kj = Q
	kk = c
	kl = R
	km = S
	kn = U
	ko = T
	kp = k
	kq = l
	goto co
cE:
	e9 = m.T0[a9].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if e9 != 0 {
		o = e9
		ba = ab
		goto cG
	}
	fa = m.Env.PyErr_Occurred(m)
	a = m.M
	if fa == 0 {
		goto p
	}
	l6 = m.G27
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	l8 = Fn8721(m, fa, l7)
	a = m.M
	if l8 != 0 {
		goto c8
	}
	fe = f
	ff = 224
	goto a7
aH:
	*(*int32)(unsafe.Add(a, uint32(du))) = e8 + 1
	dv = du
	goto aI
cF:
	if e5 <= ab {
		goto p
	}
	dt = *(*int32)(unsafe.Add(a, uint32(f+16+ab<<2)))
	e7 = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < e7 {
		dv = dt
		goto aI
	}
	du = dt
	e8 = e7
	goto aH
c8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
c7:
	b7 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if b7 == 0 {
		fe = dw
		ff = 270
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(b7)+16)) = dw
	fd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fd {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fd + 1
c9:
	*(*int32)(unsafe.Add(a, uint32(b7)+20)) = c
	cF = b7
	aT = P
	aU = Q
	cG = c
	aV = R
	aW = S
	aX = U
	aY = T
	aZ = k
	a0 = l
	goto aD
aM:
	m.Env.X_Py_Dealloc(m, fH)
	a = m.M
	d = fI
	i = fJ
	h = fK
	q = fL
	goto q
da:
	fC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fC {
		goto a9
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fD
	if fD != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
a9:
	mn = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(mo)+112))
	aO = m.T0[bg].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if aO != 0 {
		goto db
	}
	dD = 0
	cA = mn + 20997
	cB = dD
	cC = dD
	cD = dD
	goto s
ba:
	ec = 223
	ed = 0
	goto ai
cI:
	y = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if y != 0 {
		goto da
	}
	goto ba
aK:
	*(*int32)(unsafe.Add(a, uint32(dC))) = fy + 1
	bc = fw
	bd = fx
	be = dC
	bf = fz
	goto aL
dc:
	cc = *(*int32)(unsafe.Add(a, uint32(o)+16))
	fs = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < fs {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = fs + 1
dd:
	cd = *(*int32)(unsafe.Add(a, uint32(o)+20))
	ft = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < ft {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = ft + 1
de:
	ce = *(*int32)(unsafe.Add(a, uint32(o)+24))
	fu = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < fu {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = fu + 1
df:
	dB = *(*int32)(unsafe.Add(a, uint32(o)+28))
	fv = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741824 <= fv {
		bc = cc
		bd = ce
		be = dB
		bf = cd
		goto aL
	}
	fw = cc
	fx = ce
	dC = dB
	fy = fv
	fz = cd
	goto aK
aJ:
	if bb < 5 {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 4
	mg = m.G1
	mh = m.G26
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	mj = m.Env.PyErr_Format(m, mi, mg+99663, b+176)
	a = m.M
	goto ba
cH:
	fo = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if fo == 4 {
		goto dc
	}
	bb = fo
	goto aJ
dg:
	dA = 0
	fp = 223
	if bb < dA {
		ec = fp
		ed = dA
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bb
	fq = m.G1
	if bb == 1 {
		goto dh
	}
	fr = 20997
di:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fq + fr
	mk = m.G26
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	mm = m.Env.PyErr_Format(m, ml, fq+42843, b+192)
	a = m.M
	ec = fp
	ed = dA
	goto ai
dh:
	fr = 100125
	goto di
db:
	mp = m.G1
	fE = 0
	aI = m.T0[bg].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if aI == 0 {
		cA = mp + 100125
		cB = 1
		cC = fE
		cD = 0
		goto s
	}
	mq = m.G1
	aP = m.T0[bg].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if aP == 0 {
		cA = mq + 20997
		cB = 2
		cC = fE
		cD = aI
		goto s
	}
	mr = m.G1
	bh = m.T0[bg].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if bh == 0 {
		cA = mr + 20997
		cB = 3
		cC = aP
		cD = aI
		goto s
	}
	ms = m.T0[bg].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	mt = Fn8726(m, ms, 4)
	a = m.M
	if !(0 <= mt) {
		jD = f
		jE = 223
		jF = aI
		jG = aP
		jH = aO
		jI = bh
		jJ = y
		goto aU
	}
	fF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fF {
		d = aO
		i = aP
		h = bh
		q = aI
		goto q
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fG
	if fG != 0 {
		d = aO
		i = aP
		h = bh
		q = aI
		goto q
	}
	fH = y
	fI = aO
	fJ = aP
	fK = bh
	fL = aI
	goto aM
cM:
	fU = 0
	fV = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if fU <= fV {
		fW = fV
		goto cN
	}
	ea = 227
	eb = fU
	goto aj
aP:
	mz = m.Env.PyList_Append(m, w, d)
	a = m.M
	if mz != -1 {
		goto aO
	}
	ea = 228
	eb = 0
	goto aj
cP:
	f2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f2 == 0 {
		goto dj
	}
	mC = m.G18
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	mE = m.Env.PyErr_GivenExceptionMatches(m, f2, mD)
	a = m.M
	if mE == 0 {
		goto aX
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dj:
	f3 = Fn8632(m, dE)
	a = m.M
	if f3 == 0 {
		goto aX
	}
	af = f3
	goto aQ
cQ:
	mI = m.Env.PyObject_GetAttr(m, af, f4)
	a = m.M
	ag = mI
	goto cR
cS:
	f8 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < f8 {
		goto bb
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = f9
	if f9 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bb:
	mJ = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	mK = m.G23
	if mJ == mK {
		goto dk
	}
	ge = -2147483647
	bj = ag
	aQ = 0
	gf = b + 260
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = aQ
	t = Fn8624(m, bj, gf, ge)
	a = m.M
	if aQ == 0 {
		goto al
	}
	gg = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gg {
		goto al
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gh
	if gh != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
al:
	gi = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gi {
		goto bc
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gj
	if gj != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bc:
	gk = 0
	if t != 0 {
		goto dm
	}
	cx = f6
	cy = gk
	cz = 0
	goto t
dk:
	dF = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	ga = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < ga {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(dG))) = ga + 1
dn:
	gb = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < gb {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(dF))) = gb + 1
do:
	gc = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gc {
		goto bd
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gd
	if gd != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bd:
	ge = 2
	bj = dF
	aQ = dG
	gf = b + 256
	goto dl
dm:
	gl = *(*int32)(unsafe.Add(a, uint32(t)+4))
	mL = m.G32
	if gl == mL {
		goto dp
	}
	mM = m.G31
	if gl != mM {
		goto dq
	}
	gm = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if gm != 2 {
		bk = gm
		goto be
	}
	gn = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(gn)))
	gp = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < gp {
		gq = gn
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = gp + 1
	mN = *(*int32)(unsafe.Add(a, uint32(t)+12))
	gq = mN
dr:
	dH = *(*int32)(unsafe.Add(a, uint32(gq)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(dH)))
	if gr <= 1073741823 {
		gy = gr
		gz = cg
		dK = dH
		goto bf
	}
	bl = cg
	bm = dH
bg:
	gA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gA {
		g = bl
		j = bm
		goto x
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gB
	if gB == 0 {
		gH = t
		gI = bl
		gJ = bm
		goto bh
	}
	g = bl
	j = bm
x:
	if U == 0 {
		goto am
	}
	gK = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gK {
		goto am
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gL
	if gL != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
am:
	if T == 0 {
		goto an
	}
	gM = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gM {
		goto an
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gN
	if gN != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
an:
	mY = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[201])))
	mZ = m.G5
	if bo != mZ {
		goto ds
	}
	m0 = m.G5
	if g != m0 {
		goto y
	}
ao:
	nn = m.G10
	if c != nn {
		goto dt
	}
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dO
	no = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = np
	nq = m.G26
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	bq = Fn8624(m, nr, b+260, -2147483647)
	a = m.M
	ns = m.G10
	if bq == dO {
		cv = ns
		goto u
	}
	Fn8704(m, bq)
	a = m.M
	g4 = *(*int32)(unsafe.Add(a, uint32(bq)))
	nt = m.G10
	if 1073741823 < g4 {
		cv = nt
		goto u
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = g5
	nu = m.G10
	if g5 != 0 {
		cv = nu
		goto u
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	nv = m.G10
	cv = nv
	goto u
bh:
	m.Env.X_Py_Dealloc(m, gH)
	a = m.M
	g = gI
	j = gJ
	goto x
du:
	gC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gC {
		goto bi
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gD
	if gD != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bi:
	mV = *(*int32)(unsafe.Add(a, uint32(V)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(mV)+112))
	aB = m.T0[dL].(func(*base.Module, int32) int32)(m, V)
	a = m.M
	if aB != 0 {
		goto dv
	}
	i8 = 0
	goto aY
bj:
	d8 = 236
	d9 = 0
	goto ak
dq:
	V = m.Env.PyObject_GetIter(m, t)
	a = m.M
	if V != 0 {
		goto du
	}
	goto bj
bf:
	*(*int32)(unsafe.Add(a, uint32(dK))) = gy + 1
	bl = gz
	bm = dK
	goto bg
dw:
	ch = *(*int32)(unsafe.Add(a, uint32(t)+16))
	gw = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < gw {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = gw + 1
dx:
	dJ = *(*int32)(unsafe.Add(a, uint32(t)+20))
	gx = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741824 <= gx {
		bl = ch
		bm = dJ
		goto bg
	}
	gy = gx
	gz = ch
	dK = dJ
	goto bf
be:
	if bk < 3 {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 2
	mO = m.G1
	mP = m.G26
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	mR = m.Env.PyErr_Format(m, mQ, mO+99663, b+128)
	a = m.M
	goto bj
dp:
	gs = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if gs == 2 {
		goto dw
	}
	bk = gs
	goto be
dy:
	dI = 0
	gt = 236
	if bk < dI {
		d8 = gt
		d9 = dI
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bk
	gu = m.G1
	if bk == 1 {
		goto dz
	}
	gv = 20997
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = gu + gv
	mS = m.G26
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	mU = m.Env.PyErr_Format(m, mT, gu+42843, b+144)
	a = m.M
	d8 = gt
	d9 = dI
	goto ak
dz:
	gv = 100125
	goto dA
dv:
	bn = m.T0[dL].(func(*base.Module, int32) int32)(m, V)
	a = m.M
	if bn == 0 {
		i8 = 1
		goto aY
	}
	gE = 0
	mW = m.T0[dL].(func(*base.Module, int32) int32)(m, V)
	a = m.M
	mX = Fn8726(m, mW, 2)
	a = m.M
	if !(gE <= mX) {
		ji = 236
		jj = aB
		jk = V
		jl = gE
		jm = bn
		goto cU
	}
	gF = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gF {
		g = aB
		j = bn
		goto x
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gG
	if gG != 0 {
		g = aB
		j = bn
		goto x
	}
	gH = V
	gI = aB
	gJ = bn
	goto bh
g:
	hm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hm {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = hm + 1
dB:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ez
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = eA
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = n
	nK = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = e
	r = m.Env.PyObject_VectorcallMethod(m, nL, b+256, int32(-2147483644), int32(0))
	a = m.M
	hn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hn {
		goto bk
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ho
	if ho != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bk:
	dQ = 255
	ci = 0
	if r != 0 {
		goto dC
	}
	hp = 0
	z = n
	A = d
	B = f
	C = p
	D = i
	E = h
	F = g
	G = j
	H = k
	I = l
	J = dQ
	K = hp
	L = ci
	N = hp
	goto a
bl:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	n = hk
	p = hl
	goto g
bm:
	if gS != 0 {
		goto ao
	}
	na = *(*int32)(unsafe.Add(a, uint32(g)+4))
	nb = int32(*(*uint8)(unsafe.Add(a, uint32(na)+87)))
	if nb&1 != 0 {
		goto dD
	}
	n = q
	p = c
	goto g
y:
	gO = 237
	ah = m.Env.PyObject_RichCompare(m, g, bo, int32(2))
	a = m.M
	if ah == 0 {
		i7 = gO
		goto a0
	}
	m5 = m.G9
	if ah == m5 {
		goto bn
	}
	m6 = m.G10
	if ah == m6 {
		goto bn
	}
	m7 = m.G5
	if ah != m7 {
		goto dE
	}
bn:
	m8 = m.G9
	dN = base.B2i32(ah == m8)
dF:
	gP = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gP {
		goto bo
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gQ
	if gQ != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bo:
	gR = 0
	if gR <= dN {
		gS = dN
		goto bm
	}
	cs = gO
	ct = 0
	cu = gR
	goto v
ds:
	dM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m1 = m.G34
	if dM == m1 {
		goto y
	}
	m2 = m.G12
	if dM != m2 {
		goto dG
	}
	if g == bo {
		goto ao
	}
	goto y
dG:
	m3 = m.G14
	if dM != m3 {
		goto y
	}
	if g == bo {
		goto ao
	}
	m4 = m.Env.PyUnicode_Equal(m, g, bo)
	a = m.M
	gS = base.B2i32(m4 != 0)
	goto bm
dE:
	m9 = m.Env.PyObject_IsTrue(m, ah)
	a = m.M
	dN = m9
	goto dF
dD:
	nc = m.G9
	if c == nc {
		goto bp
	}
	nd = m.G10
	if c == nd {
		goto bp
	}
	ne = m.G5
	if c != ne {
		goto dH
	}
bp:
	nf = m.G9
	gV = base.B2i32(c == nf)
dI:
	if gV == 0 {
		goto dJ
	}
	gW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gW
	ng = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = nh
	ni = m.G26
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	bp = Fn8624(m, nj, b+260, -2147483647)
	a = m.M
	if bp != 0 {
		goto dK
	}
	cs = 246
	ct = 0
	cu = gW
	goto v
dH:
	gT = 0
	gU = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if gT <= gU {
		gV = gU
		goto dI
	}
	cs = 245
	ct = 0
	cu = gT
	goto v
ap:
	g3 = 0
	z = q
	A = d
	B = f
	C = c
	D = i
	E = h
	F = g
	G = j
	H = k
	I = l
	J = 246
	K = 0
	L = g3
	N = g3
	goto a
dJ:
	nk = m.G10
	gZ = *(*int32)(unsafe.Add(a, uint32(nk)))
	if 1073741823 < gZ {
		goto dL
	}
	nl = m.G10
	*(*int32)(unsafe.Add(a, uint32(nl))) = gZ + 1
dL:
	g0 = *(*int32)(unsafe.Add(a, uint32(c)))
	nm = m.G10
	if g0 <= 1073741823 {
		goto dM
	}
	n = q
	p = nm
	goto g
dK:
	Fn8704(m, bp)
	a = m.M
	gX = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gX {
		goto ap
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gY
	if gY != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	goto ap
dM:
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g1
	g2 = m.G10
	if g1 != 0 {
		n = q
		p = g2
		goto g
	}
	hk = q
	hl = g2
	goto bl
dt:
	nw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nx = m.G14
	if nw != nx {
		goto dN
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g6 {
		aC = c
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g6 + 1
	aC = c
bq:
	if aC != 0 {
		goto dO
	}
	i7 = 242
	goto a0
dN:
	ny = m.Env.PyObject_Str(m, c)
	a = m.M
	aC = ny
	goto bq
dO:
	br = m.Env.PyNumber_Add(m, aC, q)
	a = m.M
	if br == 0 {
		g7 = 0
		al = aC
		am = q
		an = d
		ao = f
		ap = c
		aq = i
		ar = h
		as = g
		at = j
		au = k
		av = l
		aw = 242
		ax = g7
		ay = g7
		goto d
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < g8 {
		goto br
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = g9
	if g9 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
br:
	ha = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ha {
		goto bs
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hb
	if hb != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bs:
	hc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nz = m.G12
	nA = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[205])))
	if hc != nz {
		goto dP
	}
	dP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dP&1 == 0 {
		goto dQ
	}
	hd = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < hd {
		bt = aR
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = hd + 1
	bt = aR
bt:
	hi = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hi {
		n = br
		p = bt
		goto g
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hj
	if hj != 0 {
		n = br
		p = bt
		goto g
	}
	hk = br
	hl = bt
	goto bl
h:
	if aS != 0 {
		bt = aS
		goto bt
	}
	bs = 0
	bC = br
	bD = d
	aM = f
	bE = c
	bF = i
	bG = h
	bH = g
	bI = j
	bJ = k
	bK = l
	bL = 243
	bM = bs
	bN = bs
	aE = bs
	bO = bs
	bP = bs
	goto r
dR:
	hg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if he != 0 {
		goto dS
	}
	hh = hg
dT:
	nJ = m.Env.PyLong_FromLong(m, hh+1)
	a = m.M
	aS = nJ
	goto h
dP:
	nG = m.G34
	if hc != nG {
		goto dU
	}
	o1 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	nH = m.Env.PyFloat_FromDouble(m, base.F64_add(o1, float64(1)))
	a = m.M
	aS = nH
	goto h
dQ:
	he = dP & 2
	hf = int32(uint32(dP) >> 3)
	if hf == 1 {
		goto dR
	}
	if hf != 2 {
		goto dV
	}
	oX = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	oY = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	lf = oX<<30 | oY
	if he != 0 {
		goto dW
	}
	lg = lf
dX:
	nB = m.Env.PyLong_FromLongLong(m, lg+1)
	a = m.M
	aS = nB
	goto h
dV:
	nC = m.G12
	nD = *(*int32)(unsafe.Add(a, uint32(nC)+48))
	nE = *(*int32)(unsafe.Add(a, uint32(nD)))
	nF = m.T0[nE].(func(*base.Module, int32, int32) int32)(m, c, aR)
	a = m.M
	aS = nF
	goto h
dW:
	lg = 0 - lf
	goto dX
dU:
	nI = m.Env.PyNumber_InPlaceAdd(m, c, aR)
	a = m.M
	aS = nI
	goto h
dS:
	hh = 0 - hg
	goto dT
dC:
	hq = *(*int32)(unsafe.Add(a, uint32(r)+4))
	nM = m.G32
	if hq == nM {
		goto dY
	}
	nN = m.G31
	if hq != nN {
		goto dZ
	}
	hr = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if hr != 2 {
		bu = hr
		goto bu
	}
	hs = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(hs)))
	ht = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < ht {
		hu = hs
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = ht + 1
	nO = *(*int32)(unsafe.Add(a, uint32(r)+12))
	hu = nO
d0:
	dR = *(*int32)(unsafe.Add(a, uint32(hu)+4))
	hv = *(*int32)(unsafe.Add(a, uint32(dR)))
	if hv <= 1073741823 {
		hC = cj
		hD = hv
		dT = dR
		goto bv
	}
	bv = cj
	bw = dR
bw:
	hE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hE {
		ai = bv
		x = bw
		goto z
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = hF
	if hF == 0 {
		hK = bv
		hL = bw
		hM = r
		goto bx
	}
	ai = bv
	x = bw
z:
	if k == 0 {
		goto aq
	}
	hN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hN {
		goto aq
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hO
	if hO != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aq:
	if l == 0 {
		goto ar
	}
	hP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < hP {
		goto ar
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hQ
	if hQ != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ar:
	hR = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < hR {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = hR + 1
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = x
	nZ = m.G1
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = aF
	cl = m.Env.PyObject_VectorcallMethod(m, n0, b+256, int32(-2147483646), int32(0))
	a = m.M
	hS = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < hS {
		goto by
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = hT
	if hT != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
by:
	if cl != 0 {
		goto d2
	}
	i0 = 256
	goto a5
bx:
	m.Env.X_Py_Dealloc(m, hM)
	a = m.M
	ai = hK
	x = hL
	goto z
d3:
	hG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hG {
		goto bz
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = hH
	if hH != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bz:
	nW = *(*int32)(unsafe.Add(a, uint32(W)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(nW)+112))
	aJ = m.T0[dU].(func(*base.Module, int32) int32)(m, W)
	a = m.M
	if aJ != 0 {
		goto d4
	}
	i2 = 0
	goto a3
bA:
	z = n
	A = d
	B = f
	C = p
	D = i
	E = h
	F = g
	G = j
	H = k
	I = l
	J = dQ
	K = 0
	L = ci
	N = r
	goto a
dZ:
	W = m.Env.PyObject_GetIter(m, r)
	a = m.M
	if W != 0 {
		goto d3
	}
	goto bA
bv:
	*(*int32)(unsafe.Add(a, uint32(dT))) = hD + 1
	bv = hC
	bw = dT
	goto bw
d5:
	ck = *(*int32)(unsafe.Add(a, uint32(r)+16))
	hA = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < hA {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = hA + 1
d6:
	dS = *(*int32)(unsafe.Add(a, uint32(r)+20))
	hB = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741824 <= hB {
		bv = ck
		bw = dS
		goto bw
	}
	hC = ck
	hD = hB
	dT = dS
	goto bv
bu:
	if bu < 3 {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	nP = m.G1
	nQ = m.G26
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	nS = m.Env.PyErr_Format(m, nR, nP+99663, b+80)
	a = m.M
	goto bA
dY:
	hw = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if hw == 2 {
		goto d5
	}
	bu = hw
	goto bu
d7:
	hx = 0
	if bu < hx {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bu
	hy = m.G1
	if bu == 1 {
		goto d8
	}
	hz = 20997
d9:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hy + hz
	nT = m.G26
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	nV = m.Env.PyErr_Format(m, nU, hy+42843, b+96)
	a = m.M
	goto a1
d8:
	hz = 100125
	goto d9
d4:
	bx = m.T0[dU].(func(*base.Module, int32) int32)(m, W)
	a = m.M
	if bx == 0 {
		i2 = 1
		goto a3
	}
	nX = m.T0[dU].(func(*base.Module, int32) int32)(m, W)
	a = m.M
	nY = Fn8726(m, nX, 2)
	a = m.M
	if !(0 <= nY) {
		al = aJ
		am = n
		an = d
		ao = f
		ap = p
		aq = i
		ar = h
		as = g
		at = j
		au = k
		av = l
		aw = 255
		ax = bx
		ay = W
		goto d
	}
	hI = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hI {
		ai = aJ
		x = bx
		goto z
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = hJ
	if hJ != 0 {
		ai = aJ
		x = bx
		goto z
	}
	hK = aJ
	hL = bx
	hM = W
	goto bx
d2:
	hU = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < hU {
		goto bB
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = hV
	if hV != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
bB:
	hW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hW {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = hW + 1
ea:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ai
	n1 = m.G1
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = e
	Y = m.Env.PyObject_VectorcallMethod(m, n2, b+256, int32(-2147483645), int32(0))
	a = m.M
	hX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hX {
		goto bC
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hY
	if hY != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bC:
	if Y == 0 {
		i0 = 259
		goto a5
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hZ {
		goto bD
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = h0
	if h0 != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bD:
	h1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < h1 {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = h1 + 1
eb:
	h2 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	n3 = m.G12
	n4 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[205])))
	if h2 != n3 {
		goto ec
	}
	dV = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if dV&1 == 0 {
		goto ed
	}
	n5 = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	Z = n5
i:
	if Z != 0 {
		goto ee
	}
	z = n
	A = d
	B = f
	C = p
	D = i
	E = h
	F = g
	G = j
	H = Y
	I = x
	J = 264
	K = e
	L = ci
	N = 0
	goto a
ef:
	h6 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if h4 != 0 {
		goto eg
	}
	h7 = h6
eh:
	oe = m.Env.PyLong_FromLong(m, h7+-1)
	a = m.M
	Z = oe
	goto i
ec:
	ob = m.G34
	if h2 != ob {
		goto ei
	}
	o2 = *(*float64)(unsafe.Add(a, uint32(s)+8))
	oc = m.Env.PyFloat_FromDouble(m, base.F64_add(o2, float64(-1)))
	a = m.M
	Z = oc
	goto i
ed:
	h4 = dV & 2
	h5 = int32(uint32(dV) >> 3)
	if h5 == 1 {
		goto ef
	}
	if h5 != 2 {
		goto ej
	}
	oZ = int64(*(*uint32)(unsafe.Add(a, uint32(s)+16)))
	o0 = int64(*(*uint32)(unsafe.Add(a, uint32(s)+12)))
	lh = oZ<<30 | o0
	if h4 != 0 {
		goto ek
	}
	li = lh
el:
	n6 = m.Env.PyLong_FromLongLong(m, li+-1)
	a = m.M
	Z = n6
	goto i
ej:
	n7 = m.G12
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)+48))
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)+4))
	oa = m.T0[n9].(func(*base.Module, int32, int32) int32)(m, s, h3)
	a = m.M
	Z = oa
	goto i
ek:
	li = 0 - lh
	goto el
ei:
	od = m.Env.PyNumber_Subtract(m, s, h3)
	a = m.M
	Z = od
	goto i
eg:
	h7 = 0 - h6
	goto eh
ee:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ez
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = eA
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = e
	of = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[208])))
	if aK != 0 {
		goto em
	}
	ih = Z
	ii = e
en:
	d1 = ih
	d2 = Y
	d3 = x
	d4 = 262
	d5 = ii
	goto a2
eo:
	ij = *(*int32)(unsafe.Add(a, uint32(u)+4))
	oi = m.G32
	if ij == oi {
		goto ep
	}
	oj = m.G31
	if ij != oj {
		goto eq
	}
	ik = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if ik != 2 {
		by = ik
		goto bE
	}
	il = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(il)))
	im = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < im {
		in = il
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = im + 1
	ok = *(*int32)(unsafe.Add(a, uint32(u)+12))
	in = ok
er:
	dW = *(*int32)(unsafe.Add(a, uint32(in)+4))
	io = *(*int32)(unsafe.Add(a, uint32(dW)))
	if io <= 1073741823 {
		iv = cm
		dZ = dW
		iw = io
		goto bF
	}
	bz = cm
	bA = dW
bG:
	ix = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ix {
		aj = bz
		aD = bA
		goto A
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = iy
	if iy == 0 {
		iE = bz
		iF = bA
		iG = u
		goto bH
	}
	aj = bz
	aD = bA
A:
	iH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < iH {
		goto bI
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = iI
	if iI != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bI:
	iJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < iJ {
		goto bJ
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = iK
	if iK != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bJ:
	iL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < iL {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = iL + 1
es:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = Y
	ov = m.G1
	ow = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = e
	ak = m.Env.PyObject_VectorcallMethod(m, ow, b+256, int32(-2147483645), int32(0))
	a = m.M
	iM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < iM {
		goto bK
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = iN
	if iN != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bK:
	if ak != 0 {
		goto et
	}
	iO = 0
	iR = iO
	iS = iO
eu:
	z = n
	A = d
	B = f
	C = aD
	D = aj
	E = h
	F = g
	G = j
	H = Y
	I = x
	J = 268
	K = 0
	L = iR
	N = iS
	goto a
em:
	h8 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < h8 {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = h8 + 1
ev:
	og = m.G1
	oh = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[210])))
	u = m.Env.PyObject_VectorcallMethod(m, oh, b+256, int32(-2147483642), aK)
	a = m.M
	h9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < h9 {
		goto bL
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ia
	if ia != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bL:
	ib = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ib {
		goto bM
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ic
	if ic != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bM:
	id = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < id {
		goto bN
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ie
	if ie != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bN:
	if u != 0 {
		goto eo
	}
	ig = 0
	ih = ig
	ii = ig
	goto en
bO:
	goto c3
bH:
	m.Env.X_Py_Dealloc(m, iG)
	a = m.M
	aj = iE
	aD = iF
	goto A
eq:
	iz = 262
	X = m.Env.PyObject_GetIter(m, u)
	a = m.M
	if X != 0 {
		goto ew
	}
	cp = iz
	cq = 0
	goto w
bF:
	*(*int32)(unsafe.Add(a, uint32(dZ))) = iw + 1
	bz = iv
	bA = dZ
	goto bG
ex:
	cn = *(*int32)(unsafe.Add(a, uint32(u)+16))
	it = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < it {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = it + 1
ey:
	dY = *(*int32)(unsafe.Add(a, uint32(u)+20))
	iu = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741824 <= iu {
		bz = cn
		bA = dY
		goto bG
	}
	iv = cn
	dZ = dY
	iw = iu
	goto bF
bE:
	if by < 3 {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	ol = m.G1
	om = m.G26
	on = *(*int32)(unsafe.Add(a, uint32(om)))
	oo = m.Env.PyErr_Format(m, on, ol+99663, b+32)
	a = m.M
	cp = 262
	cq = 0
	goto w
ep:
	ip = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if ip == 2 {
		goto ex
	}
	by = ip
	goto bE
ez:
	dX = 0
	iq = 262
	if by < dX {
		cp = iq
		cq = dX
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = by
	ir = m.G1
	if by == 1 {
		goto eA
	}
	is = 20997
eB:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ir + is
	op = m.G26
	oq = *(*int32)(unsafe.Add(a, uint32(op)))
	or = m.Env.PyErr_Format(m, oq, ir+42843, b+48)
	a = m.M
	cp = iq
	cq = dX
	goto w
eA:
	is = 100125
	goto eB
ew:
	iA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < iA {
		goto bP
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = iB
	if iB != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bP:
	os = *(*int32)(unsafe.Add(a, uint32(X)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(os)+112))
	aL = m.T0[d0].(func(*base.Module, int32) int32)(m, X)
	a = m.M
	if aL == 0 {
		iV = 0
		goto bO
	}
	bB = m.T0[d0].(func(*base.Module, int32) int32)(m, X)
	a = m.M
	if bB == 0 {
		iV = 1
		goto bO
	}
	ot = m.T0[d0].(func(*base.Module, int32) int32)(m, X)
	a = m.M
	ou = Fn8726(m, ot, 2)
	a = m.M
	if !(0 <= ou) {
		al = bB
		am = n
		an = d
		ao = f
		ap = p
		aq = i
		ar = h
		as = g
		at = j
		au = Y
		av = x
		aw = 262
		ax = X
		ay = aL
		goto d
	}
	iC = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < iC {
		aj = aL
		aD = bB
		goto A
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = iD
	if iD != 0 {
		aj = aL
		aD = bB
		goto A
	}
	iE = aL
	iF = bB
	iG = X
	goto bH
bQ:
	iT = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < iT {
		ab = ba
		P = n
		c = aD
		Q = d
		R = aj
		S = h
		k = Y
		l = x
		T = j
		U = g
		goto o
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = iU
	if iU != 0 {
		ab = ba
		P = n
		c = aD
		Q = d
		R = aj
		S = h
		k = Y
		l = x
		T = j
		U = g
		goto o
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	ab = ba
	P = n
	c = aD
	Q = d
	R = aj
	S = h
	k = Y
	l = x
	T = j
	U = g
	goto o
et:
	iP = *(*int32)(unsafe.Add(a, uint32(w)+16))
	co = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if iP <= co {
		goto bR
	}
	if co <= iP>>1 {
		goto bR
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < iQ {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = iQ + 1
eC:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = co + 1
	ox = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(ox+co<<2))) = ak
	goto bQ
bR:
	oy = m.Env.PyList_Append(m, w, ak)
	a = m.M
	if oy != -1 {
		goto bQ
	}
	iR = 0
	iS = ak
	goto eu
c5:
	iZ = 100125
	goto c6
c1:
	i6 = 100125
	goto c2
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = i8
	jc = m.G1
	if aB != 0 {
		goto eD
	}
	jd = 20997
eE:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = jc + jd
	oI = m.G26
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)))
	oK = m.Env.PyErr_Format(m, oJ, jc+42843, b+160)
	a = m.M
	cx = jb
	cy = aB
	cz = d7
	goto t
eD:
	jd = 100125
	goto eE
}
func Fn9080(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aj, c, u, ak, o, al, h, v, w, am, an, ao, x, d, ap, y int32
	var aq, z, ar, as, b, n, A, B, at, p, au, i, C, D, av, aw int32
	var ax, E, e, ay, az, q, r, F, G, H, I, j, f, J, K, L int32
	var k, N, O, P, Q, aA, aB, s, t, R, S, T, U, V, l, g int32
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai int32
	aj = m.G0
	c = aj - 16
	m.G0 = c
	u = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[211])))
	o = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[212])))
	al = *(*int32)(unsafe.Add(a, uint32(o)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, ak, o, al)
	a = m.M
	if h == 0 {
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < v {
		d = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = v + 1
	d = h
e:
	ap = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[213])))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	z = *(*int32)(unsafe.Add(a, uint32(aq)+72))
	if z == 0 {
		goto n
	}
	ar = m.T0[z].(func(*base.Module, int32, int32) int32)(m, d, y)
	a = m.M
	b = ar
o:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if b == 0 {
		goto p
	}
	if 1073741823 < n {
		goto f
	}
	A = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	B = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[211])))
	p = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[214])))
	au = *(*int32)(unsafe.Add(a, uint32(p)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, at, p, au)
	a = m.M
	if i == 0 {
		goto q
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < C {
		e = i
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = C + 1
	e = i
g:
	ay = *(*int32)(unsafe.Add(a, uint32(e)+4))
	az = m.G23
	if ay == az {
		goto r
	}
	j = e
	f = 0
	J = c + 12
	K = -2147483648
s:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	k = Fn8911(m, j, J, K)
	a = m.M
	if f == L {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
b:
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < P {
		goto h
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Q
	if Q != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	if k == 0 {
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aB = m.G23
	if aA == aB {
		goto t
	}
	V = c + 12
	l = b
	g = 0
	W = -2147483647
u:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	X = Fn8911(m, l, V, W)
	a = m.M
	if g == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Y {
		goto d
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	if Z != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
d:
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aa {
		goto i
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ab
	if ab != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		goto j
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ad
	if ad != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	if X == 0 {
		goto a
	}
	ai = X
v:
	m.G0 = c + 16
	return ai
a:
	ah = m.G1
	Fn8917(m, ah+29517, 366, ah+2374)
	a = m.M
	ai = 0
	goto v
m:
	w = m.Env.PyErr_Occurred(m)
	a = m.M
	if w == 0 {
		goto w
	}
	am = m.G18
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_GivenExceptionMatches(m, w, an)
	a = m.M
	if ao == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
w:
	x = Fn8930(m, o)
	a = m.M
	if x == 0 {
		goto a
	}
	d = x
	goto e
n:
	as = m.Env.PyObject_GetAttr(m, d, y)
	a = m.M
	b = as
	goto o
c:
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < af {
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	if ag != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
p:
	if 1073741823 < n {
		goto a
	}
	ae = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
q:
	D = m.Env.PyErr_Occurred(m)
	a = m.M
	if D == 0 {
		goto x
	}
	av = m.G18
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_GivenExceptionMatches(m, D, aw)
	a = m.M
	if ax == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
x:
	E = Fn8930(m, p)
	a = m.M
	if E == 0 {
		goto c
	}
	e = E
	goto g
r:
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	r = *(*int32)(unsafe.Add(a, uint32(e)+12))
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < F {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = F + 1
y:
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < G {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = G + 1
z:
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < H {
		goto k
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	if I != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	j = q
	f = r
	J = c + 8
	K = 1
	goto s
t:
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	R = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < R {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = R + 1
A:
	S = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < S {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = S + 1
B:
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
l:
	V = c + 8
	l = s
	g = t
	W = 2
	goto u
}
