//go:build !arm64 && !amd64

package p35

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p34"
	"unsafe"
)

func Fn2908(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = cc + 50587
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cc + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cc + 18628
	mp = m.G13
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	mr = m.Env.PyErr_Format(m, mq, cc+88888, b)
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
	Fn2755(m, l9+50573, 365, l9+1948)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dy + 50587
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dy + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dy + 18628
	pR = m.G13
	pS = *(*int32)(unsafe.Add(a, uint32(pR)))
	pT = m.Env.PyErr_Format(m, pS, dy+88888, b+32)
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
	mz = m.G13
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	aR = Fn2741(m, mA, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aR
	fy = 419
	if aR == dQ {
		bh = dQ
		bi = fy
		goto l
	}
	cd = 0
	Fn2788(m, aR, cd, cd, cd)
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
	Fn2755(m, lo+50573, aF, lo+1948)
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
	mh = Fn2840(m, l3, l1+l2<<2, b+64, b+96, l2, dE, mg+50587, fi)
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
	mC = m.G26
	if mB == mC {
		c = ce
		goto b6
	}
	g = 0
	mD = Fn2907(m, b+124)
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
	mM = m.G28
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
	mN = Fn2741(m, bB, fL, fK)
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
	mP = m.G20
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
	o6 = m.G38
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	b5 = Fn2741(m, o7, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cU
	cV = 425
	if b5 == cU {
		aA = cU
		aB = cV
		goto g
	}
	a8 = 0
	Fn2788(m, b5, a8, a8, a8)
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
	mu = m.G15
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
	dO = Fn2758(m, dN)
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
	hf = Fn2909(m, c, aY)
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
	nD = m.G28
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
	bI = Fn2741(m, bH, gF, gG)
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
	mI = m.G15
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	mK = m.Env.PyErr_GivenExceptionMatches(m, fE, mJ)
	a = m.M
	if mK == 0 {
		goto aP
	}
	m.Env.PyErr_Clear(m)
	a = m.M
co:
	fF = Fn2758(m, dS)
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
	ga = Fn2909(m, m2, j)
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
	gb = Fn2889(m, j, c)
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
	m5 = m.G38
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	bD = Fn2741(m, m6, b+68, -2147483647)
	a = m.M
	if bD == d1 {
		ao = d1
		ap = cj
		goto c
	}
	aT = 0
	Fn2788(m, bD, aT, aT, aT)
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
	gk = Fn2887(m, j, nf)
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
	nq = m.G26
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
	ni = m.G15
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	nk = m.Env.PyErr_GivenExceptionMatches(m, gn, nj)
	a = m.M
	if nk == 0 {
		goto aT
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cD:
	gp = Fn2758(m, d4)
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
	nn = m.G15
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	np = m.Env.PyErr_GivenExceptionMatches(m, gt, no)
	a = m.M
	if np == 0 {
		goto aU
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cE:
	gu = Fn2758(m, d5)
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
	nx = m.G27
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
	nt = m.G26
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
	nH = m.G28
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
	aW = Fn2741(m, bJ, gR, gS)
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
	nN = m.G26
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
	nU = Fn2858(m, h, l, 1)
	a = m.M
	U = nU
	goto b
ba:
	nS = m.G26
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
	o1 = m.G37
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)))
	o3 = Fn2777(m, jc, o2)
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
	nY = m.G45
	aZ = Fn2741(m, nY, b+68, -2147483647)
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
	n2 = m.G26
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
	n9 = Fn2884(m, c, e)
	a = m.M
	y = n9
	goto d
bj:
	n7 = m.G26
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
	od = m.G28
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
	s = Fn2741(m, aj, cp, co)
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
		og = Fn2902(m, n, s)
		a = m.M
		aa = og
		goto bl
	}
dd:
	oh = Fn2903(m, n, s)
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
	ol = m.G26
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
	os = Fn2884(m, c, e)
	a = m.M
	f = os
	goto e
bp:
	oq = m.G26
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
	ov = m.G26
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
	oD = m.G27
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
	oz = m.G26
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
		oJ = Fn2902(m, n, t)
		a = m.M
		ab = oJ
		goto bs
	}
dt:
	oK = Fn2903(m, n, t)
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
	oQ = m.G45
	al = Fn2741(m, oQ, b+68, -2147483647)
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
	oY = m.G37
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)))
	o0 = Fn2777(m, i7, oZ)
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
	oT = m.G28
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
	iG = Fn2741(m, am, cs, cr)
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
	iQ = Fn2910(m, u, i)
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
	oV = m.G28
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
	cw = Fn2741(m, an, cv, cu)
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
	a2 = Fn2904(m, Y, i)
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
	pj = m.G13
	pk = *(*int32)(unsafe.Add(a, uint32(pj)))
	b6 = Fn2741(m, pk, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cX
	cY = 428
	if b6 == cX {
		H = cX
		I = cY
		goto a
	}
	a9 = 0
	Fn2788(m, b6, a9, a9, a9)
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
	pb = Fn2911(m, o)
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
	j9 = Fn2888(m, W, pm)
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
	pp = m.G38
	pq = *(*int32)(unsafe.Add(a, uint32(pp)))
	b7 = Fn2741(m, pq, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cZ
	c0 = 430
	if b7 == cZ {
		H = cZ
		I = c0
		goto a
	}
	ba = 0
	Fn2788(m, b7, ba, ba, ba)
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
	pr = m.G45
	bb = Fn2741(m, pr, b+68, -2147483647)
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
	px = m.G15
	py = *(*int32)(unsafe.Add(a, uint32(px)))
	pz = m.Env.PyErr_GivenExceptionMatches(m, ko, py)
	a = m.M
	if pz == 0 {
		goto bH
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d9:
	kp = Fn2758(m, eY)
	a = m.M
	if kp == 0 {
		goto bH
	}
	v = kp
	goto bG
d8:
	kq = *(*int32)(unsafe.Add(a, uint32(G)+4))
	pA = m.G20
	if kq == pA {
		goto ea
	}
	pB = m.G21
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
	pE = m.G20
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
	pK = m.G28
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
	af = Fn2741(m, au, c7, c8)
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
	pG = m.G37
	pH = *(*int32)(unsafe.Add(a, uint32(pG)))
	pI = Fn2777(m, kB, pH)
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
		pN = Fn2902(m, Y, af)
		a = m.M
		X = pN
		goto bO
	}
eo:
	pO = Fn2903(m, Y, af)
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
func Fn7667(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b8, lJ, b, em, cY, cZ, en, c0, eo, c1, ep, lK, lL, aD, lM, eq int32
	var lN, er, b9, es, lO, et, lP, eu, ca, ev, lQ, ew, lR, cb, ex, ey int32
	var cc, ez, c2, c3, a4, eA, lS, eB, lT, eC, eD, eE, lU, eF, lV, eG int32
	var cd, c4, ce, lW, eH, lX, a5, lY, eI, eJ, lZ, l4, l5, eK, eL, cf int32
	var eM, eN, cg, eO, eP, eQ, ch, ci, eR, G, H, I, eS, eT, eU, eV int32
	var eW, eX, l6, c5, l7, a6, eY, eZ, l8, l9, ma, e0, J, mb, mc, cj int32
	var c6, e1, e2, e3, e4, e5, e6, a7, e7, i, ck, e8, e9, cl, fa, fb int32
	var am, fc, md, me, fd, fe, cm, ff, mf, c7, a8, fg, mg, c8, cn, fh int32
	var mh, fi, c9, fj, fk, a9, mi, mj, mk, ml, da, fl, fm, mm, mn, mo int32
	var co, fn, ba, fo, cp, fp, db, fq, fr, fs, ft, fu, dc, bb, bc, bd int32
	var be, fv, n, fw, fx, fy, mp, mq, bf, aE, mr, fz, bg, ms, aF, mt int32
	var bh, fA, mu, mv, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, bi int32
	var d, e, c, g, fM, fN, fO, fP, fQ, fR, fS, mw, dd, mx, bj, fT int32
	var fU, my, mz, mA, fV, K, mB, mC, de, df, fW, fX, fY, fZ, bk, f0 int32
	var aG, f1, f2, y, f3, f4, f5, f6, mD, mE, f7, mF, dg, mG, bl, f8 int32
	var f9, mH, mI, mJ, mK, ad, mL, ga, ae, L, mM, gb, mN, gc, mO, mP int32
	var an, mQ, gd, ao, ge, gf, gg, gh, cq, dh, mR, mS, mT, gi, gj, mU int32
	var mV, cr, gk, gl, gm, mW, ap, gn, gp, mX, mY, gq, h, gr, mZ, di int32
	var m0, bm, gs, gt, m1, m2, m3, gu, aH, cs, m4, aI, gv, gw, dj, f int32
	var m5, dk, gx, gy, dl, dm, gz, dn, af, do, j, dp, bn, dq, aJ, dr int32
	var gA, gB, gC, gD, gE, l, gF, gG, gH, gI, m6, ds, m7, bo, gJ, gK int32
	var m8, m9, na, gL, N, nb, gM, nc, gN, nd, ne, O, gO, gP, gQ, aK int32
	var aL, gR, gS, gT, bp, nf, ng, gU, k, gV, gW, gX, gY, gZ, g0, dt int32
	var g1, g2, g3, g4, nh, du, ni, bq, g5, g6, nj, nk, nl, g7, dv, nm int32
	var nn, no, np, nq, aq, nr, g8, ns, g9, nt, nu, C, ha, hb, hc, nv int32
	var nw, aM, br, hd, he, dw, dx, hf, hg, ag, ct, cu, cv, nx, ny, bs int32
	var hh, hi, dy, hj, hk, dz, hl, hm, ar, nz, dA, as, nA, hn, dB, ho int32
	var dC, hp, nB, at, p, q, hq, hr, nC, dD, nD, bt, hs, ht, nE, nF int32
	var nG, hu, P, nH, hv, nI, hw, nJ, nK, D, hx, hy, nL, nM, cw, cx int32
	var hz, hA, hB, hC, hD, bu, hE, hF, nN, nO, bv, cy, hG, hH, hI, hJ int32
	var hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, nP, nQ, ah, dE, dF, nR int32
	var hU, nS, hV, nT, bw, cz, hW, hX, E, hY, cA, hZ, h0, h1, h2, h3 int32
	var cB, h4, h5, au, cC, nU, av, ai, nV, h6, nW, nX, nY, nZ, n0, dG int32
	var h7, dH, h8, n1, h9, dI, ia, n2, n3, dJ, n4, dK, ib, n5, aw, aj int32
	var n6, ic, n7, n8, n9, oa, ob, dL, id, dM, ie, oc, ig, dN, ih, od int32
	var oe, dO, cD, of, dP, og, bx, ii, ij, oh, oi, oj, ik, Q, ok, il int32
	var ol, im, om, on, r, in, io, oo, by, op, oq, dQ, or, os, ot, R int32
	var ou, ov, ow, ox, oy, dR, ip, iq, ir, oz, bz, is, it, iu, oA, dS int32
	var oB, bA, iv, iw, oC, oD, oE, ix, S, oF, iy, oG, iz, oH, oI, z int32
	var iA, iB, iC, iD, oJ, oK, F, iE, dT, iF, iG, iH, oL, oM, oN, oO int32
	var iI, iJ, iK, iL, iM, iN, oP, dU, oQ, bB, iO, iP, oR, oS, oT, iQ int32
	var o, iR, oU, oV, iS, dV, oW, iT, iU, oX, oY, oZ, o0, o1, o2, o3 int32
	var o4, o5, A, iV, iW, iX, o6, o7, dW, iY, dX, iZ, i0, i1, i2, i3 int32
	var i4, i5, o8, B, i6, i7, i8, i9, ja, jb, o9, pa, pb, pc, aN, dY int32
	var jc, jd, dZ, je, jf, jg, jh, cE, ji, jj, jk, jl, jm, jn, jo, jp int32
	var jq, d0, jr, js, d1, jt, ju, jv, jw, cF, jx, jy, jz, jA, jB, ax int32
	var jC, jD, cG, jE, jF, jG, jH, jI, jJ, d2, jK, ay, az, aA, aB, bC int32
	var bD, bE, bF, bG, jL, cH, jM, jN, jO, jP, jQ, jR, jS, jT, jU, jV int32
	var jW, jX, jY, jZ, bH, cI, cJ, cK, j0, pd, pe, pf, j1, j2, j3, j4 int32
	var j5, j6, j7, j8, j9, ka, kb, kc, kd, cL, ke, pg, ph, ak, pi, kf int32
	var pj, kg, pk, pl, aC, kh, ki, kj, d3, pm, pn, po, pp, bI, kk, kl int32
	var km, bJ, kn, ko, bK, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int32
	var aZ, kp, kq, kr, ks, kt, ku, kv, kw, kx, ky, kz, kA, kB, kC, kD int32
	var kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN, kO, kP, bL, bM, bN, bO int32
	var bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, d4, d5, d6, d7, d8 int32
	var d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, kQ, ej, ek, el, a0, T int32
	var cM, cN, cO, kR, kS, kT, pq, pr, ps, pt, pu, a1, a2, kU, kV, kW int32
	var kX, kY, kZ, k0, k1, k2, k3, a3, s, t, u, U, V, W, X, Y int32
	var Z, aa, ab, ac, v, w, x, cP, k4, k5, cQ, k6, k7, k8, k9, la int32
	var lb, lc, ld, cR, le, lf, lg, lh, li, lj, lk, b0, al, b1, b2, b3 int32
	var b4, cS, cT, cU, b5, ll, lm, ln, lo, lp, lq, lr, ls, lt, lu, lv int32
	var lw, lx, ly, lz, lA, cV, lB, lC, cW, lD, lE, cX, lF, lG, b6, b7 int32
	var pv, pw, px, py, lH, lI int64
	var pz float64
	_, _, _, _, _, _ = lY, l5, ml, mo, nq, pu
	b8 = 0
	lJ = m.G0
	b = lJ - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	em = m.G1
	pv = *(*int64)(unsafe.Add(a, uint32(em)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = pv
	pw = *(*int64)(unsafe.Add(a, uint32(em)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = pw
	if l3 == b8 {
		goto an
	}
	cY = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cY <= -1 {
		goto g
	}
	if cY == 0 {
		goto an
	}
	switch l2 {
	case 0:
		goto ao
	case 1:
		goto ap
	case 2:
		goto aq
	case 3:
		goto bQ
	default:
	}
bR:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a5 + 29801
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a5 + 18628
	lY = base.B2i32(l2 < 0)
	if l2 < 0 {
		goto bS
	}
	eI = a5 + 4318
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eI
	if l2 < 0 {
		goto bU
	}
	eJ = 3
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eJ
	lZ = m.G13
	l4 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	l5 = m.Env.PyErr_Format(m, l4, a5+88888, b)
	a = m.M
g:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if cf == 0 {
		goto v
	}
	eM = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < eM {
		goto v
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = eN
	if eN != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
v:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cg == 0 {
		goto w
	}
	eO = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < eO {
		goto w
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = eP
	if eP != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
w:
	eQ = m.G1
	Fn7499(m, eQ+29792, 411, eQ+2191)
	a = m.M
	b6 = 0
	b7 = b
l:
	m.G0 = b7 + 144
	return b6
x:
	eS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eS
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eT {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = eT + 1
bW:
	eU = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eU {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = eU + 1
bX:
	eV = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eV {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = eV + 1
bY:
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eW
	eX = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[26])))
	c5 = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[27])))
	l7 = *(*int32)(unsafe.Add(a, uint32(c5)+12))
	a6 = m.Env.X_PyDict_GetItem_KnownHash(m, l6, c5, l7)
	a = m.M
	if a6 == eW {
		goto bZ
	}
	eY = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eY {
		J = a6
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = eY + 1
	J = a6
ar:
	mb = *(*int32)(unsafe.Add(a, uint32(J)+4))
	mc = m.G28
	if mb == mc {
		goto b0
	}
	e5 = 0
	e6 = b + 112 | 4
	a7 = J
	e7 = -2147483645
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e5
	i = Fn7493(m, a7, e6, e7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = i
	ck = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ck == 0 {
		goto y
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < e8 {
		goto y
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = e9
	if e9 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
y:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cl
	fa = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fa {
		goto as
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fb
	if fb != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
as:
	am = 424
	if i == 0 {
		a1 = cl
		a2 = am
		goto e
	}
	fc = *(*int32)(unsafe.Add(a, uint32(i)+4))
	md = m.G21
	if fc == md {
		goto b2
	}
	me = m.G20
	if fc != me {
		goto b3
	}
	fd = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if fd != 4 {
		a9 = fd
		goto at
	}
	fe = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(fe)))
	ff = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < ff {
		c7 = fe
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = ff + 1
	mf = *(*int32)(unsafe.Add(a, uint32(i)+12))
	c7 = mf
b4:
	a8 = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fg {
		c8 = c7
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = fg + 1
	mg = *(*int32)(unsafe.Add(a, uint32(i)+12))
	c8 = mg
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a8
	cn = *(*int32)(unsafe.Add(a, uint32(c8)+8))
	fh = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < fh {
		fi = c8
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = fh + 1
	mh = *(*int32)(unsafe.Add(a, uint32(i)+12))
	fi = mh
b6:
	c9 = *(*int32)(unsafe.Add(a, uint32(fi)+12))
	fj = *(*int32)(unsafe.Add(a, uint32(c9)))
	if fj <= 1073741823 {
		fr = fj
		fs = cm
		ft = a8
		fu = cn
		dc = c9
		goto au
	}
	bb = cm
	bc = a8
	bd = cn
	be = c9
av:
	fv = *(*int32)(unsafe.Add(a, uint32(i)))
	if fv <= 1073741823 {
		goto b7
	}
	bi = b + 140
	d = bb
	e = bc
	c = bd
	g = be
m:
	*(*int32)(unsafe.Add(a, uint32(bi))) = 0
	fM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fM {
		goto aw
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fN
	if fN != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aw:
	fO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fO {
		goto ax
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fP
	if fP != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	fQ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fQ {
		goto ay
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fR
	if fR != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ay:
	fS = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[26])))
	dd = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[28])))
	mx = *(*int32)(unsafe.Add(a, uint32(dd)+12))
	bj = m.Env.X_PyDict_GetItem_KnownHash(m, mw, dd, mx)
	a = m.M
	if bj == 0 {
		goto b8
	}
	fT = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fT {
		K = bj
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = fT + 1
	K = bj
az:
	mB = *(*int32)(unsafe.Add(a, uint32(K)+4))
	mC = m.G28
	if mB == mC {
		goto b9
	}
	bk = K
	f0 = b + 116
	aG = 0
	f1 = -2147483648
ca:
	f2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f2
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aG
	y = Fn7493(m, bk, f0, f1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = y
	if aG == f2 {
		goto z
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < f3 {
		goto z
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = f4
	if f4 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
z:
	f5 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < f5 {
		goto aA
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = f6
	if f6 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
aA:
	if y == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	mD = m.G32
	mE = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[26])))
	if g == mD {
		goto cb
	}
	gq = f7
	h = y
cc:
	gr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = gr
	mZ = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[29])))
	m0 = *(*int32)(unsafe.Add(a, uint32(di)+12))
	bm = m.Env.X_PyDict_GetItem_KnownHash(m, gq, di, m0)
	a = m.M
	if bm == gr {
		goto cd
	}
	gs = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gs {
		aH = bm
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = gs + 1
	aH = bm
aB:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aH
	m4 = m.G45
	aI = Fn7493(m, m4, b+116, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aI
	gv = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gv {
		goto aC
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gw
	if gw != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aC:
	dj = 430
	if aI == 0 {
		goto aD
	}
	f = m.Env.PyObject_GetIter(m, aI)
	a = m.M
	if f == 0 {
		goto aD
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(m5)+112))
	if dk == 0 {
		ej = cs
		ek = dj
		el = f
		goto B
	}
	gx = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gx {
		goto aE
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = gy
	if gy != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aE:
	dl = m.T0[dk].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dl
	if dl != 0 {
		goto ce
	}
	dm = 0
	cI = dm
	cJ = dm
	cK = dm
cf:
	j0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j0 == 0 {
		goto aF
	}
	pd = m.G37
	pe = *(*int32)(unsafe.Add(a, uint32(pd)))
	pf = Fn7533(m, j0, pe)
	a = m.M
	if pf != 0 {
		goto cg
	}
	j1 = cI
	j2 = b
	j3 = h
	j4 = cJ
	j5 = dj
	j6 = d
	j7 = e
	j8 = c
	j9 = g
	ka = f
	kb = cK
ch:
	aO = j1
	aP = 0
	aQ = j2
	aR = j3
	aS = j4
	aT = j5
	aU = j6
	aV = j7
	aW = j8
	aX = j9
	aY = ka
	aZ = kb
h:
	kp = aO
	kq = 0
	kr = aP
	ks = aQ
	kt = aR
	ku = aS
	kv = aT
	kw = aU
	kx = aV
	ky = aW
	kz = aX
	kA = aY
	kB = aZ
ci:
	kC = kp
	kD = kq
	kE = kr
	kF = ks
	kG = kt
	kH = ku
	kI = kv
	kJ = kw
	kK = kx
	kL = ky
	kM = kz
	kN = kA
	kO = 0
	kP = kB
cj:
	bL = kC
	bM = kD
	bN = kE
	bO = kF
	bP = kG
	bQ = kH
	bR = kI
	bS = kJ
	bT = kK
	bU = kL
	bV = kM
	bW = kN
	bX = kO
	bY = 0
	bZ = kP
n:
	d4 = bM
	d5 = bN
	d6 = bO
	d7 = bL
	d8 = bP
	d9 = bQ
	ea = bR
	eb = bS
	ec = bT
	ed = bU
	ee = bV
	ef = bW
	eg = bX
	eh = bY
	ei = bZ
aG:
	s = d4
	t = d5
	u = d6
	U = ei
	V = d7
	W = d8
	X = d9
	Y = ea
	Z = eb
	aa = ec
	ab = ed
	ac = ee
	v = ef
	w = eg
	x = eh
a:
	cP = *(*int32)(unsafe.Add(a, uint32(u)+140))
	if cP == 0 {
		goto C
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < k4 {
		goto C
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = k5
	if k5 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
C:
	cQ = *(*int32)(unsafe.Add(a, uint32(u)+136))
	if cQ == 0 {
		goto D
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < k6 {
		goto D
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = k7
	if k7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
D:
	if t == 0 {
		goto E
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < k8 {
		goto E
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = k9
	if k9 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
E:
	if v == 0 {
		goto F
	}
	la = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < la {
		goto F
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = lb
	if lb != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
F:
	if s == 0 {
		goto G
	}
	lc = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < lc {
		goto G
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ld
	if ld != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
G:
	cR = *(*int32)(unsafe.Add(a, uint32(u)+132))
	if cR == 0 {
		goto H
	}
	le = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < le {
		goto H
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = lf
	if lf != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
H:
	if x == 0 {
		goto I
	}
	lg = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < lg {
		goto I
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = lh
	if lh != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
I:
	if w == 0 {
		goto J
	}
	li = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < li {
		goto J
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = lj
	if lj != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
J:
	lk = m.G1
	Fn7499(m, lk+29792, Y, lk+2191)
	a = m.M
	b0 = 0
	al = u
	b1 = U
	b2 = V
	b3 = W
	b4 = X
	cS = Z
	cT = aa
	cU = ab
	b5 = ac
ck:
	if b5 == 0 {
		goto K
	}
	ll = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < ll {
		goto K
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = lm
	if lm != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
K:
	if b3 == 0 {
		goto L
	}
	ln = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < ln {
		goto L
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = lo
	if lo != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
L:
	if b4 == 0 {
		goto M
	}
	lp = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < lp {
		goto M
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = lq
	if lq != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
M:
	if b1 == 0 {
		goto N
	}
	lr = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < lr {
		goto N
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = ls
	if ls != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
N:
	if b2 == 0 {
		goto O
	}
	lt = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < lt {
		goto O
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = lu
	if lu != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
O:
	lv = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < lv {
		goto aH
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = lw
	if lw != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
aH:
	lx = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < lx {
		goto aI
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = ly
	if ly != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
aI:
	lz = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < lz {
		goto aJ
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = lA
	if lA != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
aJ:
	cV = *(*int32)(unsafe.Add(a, uint32(al)+96))
	if cV == 0 {
		goto P
	}
	lB = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < lB {
		goto P
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = lC
	if lC != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
P:
	cW = *(*int32)(unsafe.Add(a, uint32(al)+100))
	if cW == 0 {
		goto Q
	}
	lD = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < lD {
		goto Q
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = lE
	if lE != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
Q:
	cX = *(*int32)(unsafe.Add(a, uint32(al)+104))
	if cX == 0 {
		b6 = b0
		b7 = al
		goto l
	}
	lF = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < lF {
		b6 = b0
		b7 = al
		goto l
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = lG
	if lG != 0 {
		b6 = b0
		b7 = al
		goto l
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
	b6 = b0
	b7 = al
	goto l
o:
	eR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eR
	G = ch
	H = eR
	I = ci
	goto x
cl:
	if aD == 0 {
		goto g
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eK {
		goto g
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eL
	if eL != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	goto g
an:
	switch l2 {
	case 0:
		goto cm
	case 1:
		c2 = b8
		c3 = 0
		goto aK
	case 2:
		ey = b8
		goto aL
	case 3:
		goto cn
	default:
		goto bR
	}
ao:
	lK = m.G1
	lL = Fn7624(m, l3, l1+l2<<2, b+112, b+96, l2, cY, lK+29801)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if lL < 0 {
		goto cl
	}
	if aD != 0 {
		b9 = aD
		goto co
	}
	lM = m.G5
	eq = *(*int32)(unsafe.Add(a, uint32(lM)))
	if 1073741823 < eq {
		goto cp
	}
	lN = m.G5
	*(*int32)(unsafe.Add(a, uint32(lN))) = eq + 1
cp:
	er = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = er
	b9 = er
co:
	es = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if es != 0 {
		ca = es
		goto cq
	}
	lO = m.G5
	et = *(*int32)(unsafe.Add(a, uint32(lO)))
	if 1073741823 < et {
		goto cr
	}
	lP = m.G5
	*(*int32)(unsafe.Add(a, uint32(lP))) = et + 1
cr:
	eu = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eu
	ca = eu
cq:
	ev = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ev != 0 {
		G = b9
		H = ev
		I = ca
		goto x
	}
	lQ = m.G5
	ew = *(*int32)(unsafe.Add(a, uint32(lQ)))
	if 1073741823 < ew {
		ch = b9
		ci = ca
		goto o
	}
	lR = m.G5
	*(*int32)(unsafe.Add(a, uint32(lR))) = ew + 1
	ch = b9
	ci = ca
	goto o
ap:
	c1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ep = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < ep {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = ep + 1
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c1
	goto ao
aq:
	c0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < eo {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = eo + 1
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c0
	goto ap
bQ:
	cZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	en = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < en {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = en + 1
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cZ
	goto aq
aM:
	if c4 != 0 {
		G = cd
		H = c4
		I = ce
		goto x
	}
	lW = m.G5
	eH = *(*int32)(unsafe.Add(a, uint32(lW)))
	if 1073741823 < eH {
		ch = cd
		ci = ce
		goto o
	}
	lX = m.G5
	*(*int32)(unsafe.Add(a, uint32(lX))) = eH + 1
	ch = cd
	ci = ce
	goto o
aN:
	lU = m.G5
	eF = *(*int32)(unsafe.Add(a, uint32(lU)))
	if 1073741823 < eF {
		goto cv
	}
	lV = m.G5
	*(*int32)(unsafe.Add(a, uint32(lV))) = eF + 1
cv:
	eG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eG
	cd = eD
	c4 = eE
	ce = eG
	goto aM
cm:
	lS = m.G5
	eB = *(*int32)(unsafe.Add(a, uint32(lS)))
	if 1073741823 < eB {
		goto cw
	}
	lT = m.G5
	*(*int32)(unsafe.Add(a, uint32(lT))) = eB + 1
cw:
	eC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eC
	eD = eC
	eE = 0
	goto aN
aK:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	eA = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eA {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = eA + 1
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a4
	if c3 == 0 {
		eD = a4
		eE = c2
		goto aN
	}
	cd = a4
	c4 = c2
	ce = c3
	goto aM
aL:
	cc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < ez {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = ez + 1
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cc
	c2 = ey
	c3 = cc
	goto aK
cn:
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ex = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < ex {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = ex + 1
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cb
	ey = cb
	goto aL
bS:
	eI = a5 + 5029
	goto bT
bU:
	eJ = 0
	goto bV
aO:
	a3 = 0
	s = kZ
	t = k0
	u = b
	U = a3
	V = a3
	W = a3
	X = a3
	Y = k1
	Z = I
	aa = G
	ab = H
	ac = a3
	v = k2
	w = k3
	x = a3
	goto a
aP:
	kZ = kV
	k0 = kW
	k1 = kX
	k2 = kY
	k3 = 0
	goto aO
e:
	kU = 0
	kV = kU
	kW = a1
	kX = a2
	kY = kU
	goto aP
aQ:
	a1 = 0
	a2 = 424
	goto e
bZ:
	eZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eZ == 0 {
		goto cA
	}
	l8 = m.G15
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	ma = m.Env.PyErr_GivenExceptionMatches(m, eZ, l9)
	a = m.M
	if ma == 0 {
		goto aQ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cA:
	e0 = Fn7512(m, c5)
	a = m.M
	if e0 == 0 {
		goto aQ
	}
	J = e0
	goto ar
b0:
	cj = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cj
	c6 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	e1 = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < e1 {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = e1 + 1
cB:
	e2 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < e2 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = e2 + 1
cC:
	e3 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e3 {
		goto aR
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e4
	if e4 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aR:
	e5 = cj
	e6 = b + 112
	a7 = c6
	e7 = 4
	goto b1
p:
	kR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < kR {
		goto aS
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = kS
	if kS != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aS:
	kT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = kT
	pq = Fn7666(m)
	a = m.M
	if pq != 0 {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cM
	pr = m.G1
	ps = m.G38
	pt = *(*int32)(unsafe.Add(a, uint32(ps)))
	pu = m.Env.PyErr_Format(m, pt, pr+37992, b+80)
	a = m.M
cD:
	kV = kT
	kW = aE
	kX = am
	kY = cO
	goto aP
aT:
	m.Env.X_Py_Dealloc(m, fG)
	a = m.M
	bi = fH
	d = fI
	e = fJ
	c = fK
	g = fL
	goto m
b7:
	fE = fv + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fE
	fF = b + 140
	if fE != 0 {
		bi = fF
		d = bb
		e = bc
		c = bd
		g = be
		goto m
	}
	fG = i
	fH = fF
	fI = bb
	fJ = bc
	fK = bd
	fL = be
	goto aT
b3:
	n = m.Env.PyObject_GetIter(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = n
	if n == 0 {
		a1 = cl
		a2 = am
		goto e
	}
	fw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fw {
		goto aU
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fx
	if fx != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aU:
	fy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fy
	mp = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(mq)+112))
	aE = m.T0[bf].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if aE != 0 {
		goto cE
	}
	cM = mp + 18628
	cN = 0
	cO = fy
	goto p
au:
	*(*int32)(unsafe.Add(a, uint32(dc))) = fr + 1
	bb = fs
	bc = ft
	bd = fu
	be = dc
	goto av
cF:
	co = *(*int32)(unsafe.Add(a, uint32(i)+16))
	fn = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < fn {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = fn + 1
cG:
	ba = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ba
	fo = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fo {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = fo + 1
cH:
	cp = *(*int32)(unsafe.Add(a, uint32(i)+24))
	fp = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < fp {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = fp + 1
cI:
	db = *(*int32)(unsafe.Add(a, uint32(i)+28))
	fq = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741824 <= fq {
		bb = co
		bc = ba
		bd = cp
		be = db
		goto av
	}
	fr = fq
	fs = co
	ft = ba
	fu = cp
	dc = db
	goto au
at:
	if a9 < 5 {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 4
	mi = m.G1
	mj = m.G38
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	ml = m.Env.PyErr_Format(m, mk, mi+88972, b+48)
	a = m.M
	a1 = cl
	a2 = am
	goto e
b2:
	fk = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if fk == 4 {
		goto cF
	}
	a9 = fk
	goto at
cJ:
	da = 0
	if a9 < da {
		a1 = da
		a2 = am
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a9
	fl = m.G1
	if a9 == 1 {
		goto cK
	}
	fm = 18628
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fl + fm
	mm = m.G38
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	mo = m.Env.PyErr_Format(m, mn, fl+37992, b+64)
	a = m.M
	a1 = da
	a2 = am
	goto e
cK:
	fm = 89434
	goto cL
cE:
	mr = m.G1
	fz = 0
	bg = m.T0[bf].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if bg == 0 {
		cM = mr + 89434
		cN = 1
		cO = fz
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bg
	ms = m.G1
	aF = m.T0[bf].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if aF == 0 {
		cM = ms + 18628
		cN = 2
		cO = fz
		goto p
	}
	mt = m.G1
	bh = m.T0[bf].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if bh == 0 {
		cM = mt + 18628
		cN = 3
		cO = aF
		goto p
	}
	fA = 0
	mu = m.T0[bf].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	mv = Fn7665(m, mu, 4)
	a = m.M
	if !(fA <= mv) {
		kZ = bh
		k0 = aE
		k1 = am
		k2 = aF
		k3 = fA
		goto aO
	}
	fB = *(*int32)(unsafe.Add(a, uint32(n)))
	if !(fB <= 1073741823) {
		bi = b + 132
		d = aE
		e = bg
		c = aF
		g = bh
		goto m
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fC
	fD = b + 132
	if fC == 0 {
		fG = n
		fH = fD
		fI = aE
		fJ = bg
		fK = aF
		fL = bh
		goto aT
	}
	bi = fD
	d = aE
	e = bg
	c = aF
	g = bh
	goto m
A:
	T = 0
	s = T
	t = T
	u = b
	U = T
	V = T
	W = T
	X = T
	Y = 426
	Z = d
	aa = e
	ab = c
	ac = g
	v = T
	w = T
	x = T
	goto a
b8:
	fU = m.Env.PyErr_Occurred(m)
	a = m.M
	if fU == 0 {
		goto cM
	}
	my = m.G15
	mz = *(*int32)(unsafe.Add(a, uint32(my)))
	mA = m.Env.PyErr_GivenExceptionMatches(m, fU, mz)
	a = m.M
	if mA == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cM:
	fV = Fn7512(m, dd)
	a = m.M
	if fV == 0 {
		goto A
	}
	K = fV
	goto az
b9:
	de = *(*int32)(unsafe.Add(a, uint32(K)+8))
	df = *(*int32)(unsafe.Add(a, uint32(K)+12))
	fW = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < fW {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = fW + 1
cN:
	fX = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < fX {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = fX + 1
cO:
	fY = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fY {
		goto aV
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fZ
	if fZ != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aV:
	bk = de
	f0 = b + 112
	aG = df
	f1 = 1
	goto ca
cb:
	mF = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[30])))
	mG = *(*int32)(unsafe.Add(a, uint32(dg)+12))
	bl = m.Env.X_PyDict_GetItem_KnownHash(m, f7, dg, mG)
	a = m.M
	if bl == 0 {
		goto cP
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < f8 {
		L = bl
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = f8 + 1
	L = bl
aW:
	mM = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[31])))
	mN = *(*int32)(unsafe.Add(a, uint32(L)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(mN)+72))
	if gc == 0 {
		goto cQ
	}
	mO = m.T0[gc].(func(*base.Module, int32, int32) int32)(m, L, gb)
	a = m.M
	an = mO
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = an
	mQ = m.G32
	gd = 428
	if an != 0 {
		goto cS
	}
	ao = 0
	s = L
	t = ao
	u = b
	U = ao
	V = ao
	W = y
	X = ao
	Y = gd
	Z = d
	aa = e
	ab = c
	ac = mQ
	v = ao
	w = ao
	x = ao
	goto a
cP:
	f9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f9 == 0 {
		goto aX
	}
	mH = m.G15
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	mJ = m.G32
	mK = m.Env.PyErr_GivenExceptionMatches(m, f9, mI)
	a = m.M
	if mK != 0 {
		goto cT
	}
	ad = 0
	s = ad
	t = ad
	u = b
	U = ad
	V = ad
	W = y
	X = ad
	Y = 428
	Z = d
	aa = e
	ab = c
	ac = mJ
	v = ad
	w = ad
	x = ad
	goto a
aX:
	mL = m.G32
	ga = Fn7512(m, dg)
	a = m.M
	if ga != 0 {
		L = ga
		goto aW
	}
	ae = 0
	s = ae
	t = ae
	u = b
	U = ae
	V = ae
	W = y
	X = ae
	Y = 428
	Z = d
	aa = e
	ab = c
	ac = mL
	v = ae
	w = ae
	x = ae
	goto a
cT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aX
cQ:
	mP = m.Env.PyObject_GetAttr(m, L, gb)
	a = m.M
	an = mP
	goto cR
cS:
	ge = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ge {
		goto aY
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gf
	if gf != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	gg = b + 116
	gh = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[32])))
	dh = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	mR = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[33])))
	if dh != mR {
		goto cU
	}
	gi = 24
cV:
	gj = *(*int32)(unsafe.Add(a, uint32(cq+gi)))
	if gj == 0 {
		goto aZ
	}
	mU = m.T0[gj].(func(*base.Module, int32, int32, int32, int32) int32)(m, cq, gg, -2147483646, 0)
	a = m.M
	cr = mU
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cr
	gk = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gk {
		goto a0
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gl
	if gl != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
a0:
	gm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = gm
	mW = m.G32
	if cr != 0 {
		goto cX
	}
	ap = 0
	s = ap
	t = gm
	u = b
	U = ap
	V = ap
	W = y
	X = ap
	Y = gd
	Z = d
	aa = e
	ab = c
	ac = mW
	v = ap
	w = ap
	x = ap
	goto a
aZ:
	mV = m.Env.PyObject_VectorcallDict(m, cq, gg, int32(-2147483646), int32(0))
	a = m.M
	cr = mV
	goto cW
cU:
	mS = int32(*(*uint8)(unsafe.Add(a, uint32(dh)+85)))
	if mS&8 == 0 {
		goto aZ
	}
	mT = *(*int32)(unsafe.Add(a, uint32(dh)+28))
	gi = mT
	goto cV
cX:
	gn = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gn {
		goto a1
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gp
	if gp != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	mX = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[26])))
	gq = mY
	h = cr
	goto cc
B:
	a0 = 0
	s = a0
	t = ej
	u = b
	U = a0
	V = a0
	W = h
	X = a0
	Y = ek
	Z = d
	aa = e
	ab = c
	ac = g
	v = el
	w = a0
	x = a0
	goto a
a2:
	kQ = 0
	ej = kQ
	ek = 430
	el = kQ
	goto B
cd:
	gt = m.Env.PyErr_Occurred(m)
	a = m.M
	if gt == 0 {
		goto cY
	}
	m1 = m.G15
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	m3 = m.Env.PyErr_GivenExceptionMatches(m, gt, m2)
	a = m.M
	if m3 == 0 {
		goto a2
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cY:
	gu = Fn7512(m, di)
	a = m.M
	if gu == 0 {
		goto a2
	}
	aH = gu
	goto aB
aD:
	ej = cs
	ek = dj
	el = 0
	goto B
aF:
	kc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < kc {
		goto a3
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = kd
	if kd != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a3:
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cL
	ke = 452
	pg = m.G1
	ph = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[34])))
	ak = Fn7491(m, ph)
	a = m.M
	if ak == cL {
		bK = cL
		goto i
	}
	pi = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[35])))
	pj = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	kg = *(*int32)(unsafe.Add(a, uint32(pj)+72))
	if kg == 0 {
		goto cZ
	}
	pk = m.T0[kg].(func(*base.Module, int32, int32) int32)(m, ak, kf)
	a = m.M
	aC = pk
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aC
	if aC != 0 {
		goto c1
	}
	kh = 0
	kC = cI
	kD = kh
	kE = cL
	kF = b
	kG = h
	kH = cJ
	kI = ke
	kJ = d
	kK = e
	kL = c
	kM = g
	kN = kh
	kO = ak
	kP = cK
	goto cj
cg:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aF
ce:
	gz = b + 116
	dn = 0
	do = dn
	dp = dl
	dq = dn
	dr = dn
	af = do
	j = dp
	bn = dq
	aJ = dr
c2:
	if bn == 0 {
		goto R
	}
	gA = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gA {
		goto R
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = gB
	if gB != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
R:
	gC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+112))
	if gE == gC {
		goto c3
	}
	l = m.T0[gE].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if l != 0 {
		goto c4
	}
	Fn7644(m)
	a = m.M
c5:
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bH
	s = bH
	t = bH
	u = b
	U = aJ
	V = af
	W = h
	X = j
	Y = 431
	Z = d
	aa = e
	ab = c
	ac = g
	v = f
	w = bH
	x = bH
	goto a
a4:
	jZ = 0
	d4 = jW
	d5 = jX
	d6 = b
	d7 = af
	d8 = h
	d9 = j
	ea = jY
	eb = d
	ec = e
	ed = c
	ee = g
	ef = f
	eg = jZ
	eh = jZ
	ei = l
	goto aG
a5:
	jV = 0
	jW = jV
	jX = jV
	jY = 432
	goto a4
a6:
	jW = jT
	jX = jU
	jY = 432
	goto a4
a7:
	kp = k
	kq = 0
	kr = jS
	ks = b
	kt = h
	ku = j
	kv = 433
	kw = d
	kx = e
	ky = c
	kz = g
	kA = f
	kB = l
	goto ci
a8:
	jL = *(*int32)(unsafe.Add(a, uint32(ar)+92))
	cH = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = at
	if cH == 0 {
		goto S
	}
	jM = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < jM {
		goto S
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = jN
	if jN != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
S:
	if p == 0 {
		goto T
	}
	jO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < jO {
		goto T
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = jP
	if jP != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
T:
	if q == 0 {
		bL = k
		bM = bC
		bN = bD
		bO = b
		bP = h
		bQ = j
		bR = bE
		bS = d
		bT = e
		bU = c
		bV = g
		bW = f
		bX = bF
		bY = bG
		bZ = l
		goto n
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < jQ {
		bL = k
		bM = bC
		bN = bD
		bO = b
		bP = h
		bQ = j
		bR = bE
		bS = d
		bT = e
		bU = c
		bV = g
		bW = f
		bX = bF
		bY = bG
		bZ = l
		goto n
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = jR
	if jR != 0 {
		bL = k
		bM = bC
		bN = bD
		bO = b
		bP = h
		bQ = j
		bR = bE
		bS = d
		bT = e
		bU = c
		bV = g
		bW = f
		bX = bF
		bY = bG
		bZ = l
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	bL = k
	bM = bC
	bN = bD
	bO = b
	bP = h
	bQ = j
	bR = bE
	bS = d
	bT = e
	bU = c
	bV = g
	bW = f
	bX = bF
	bY = bG
	bZ = l
	goto n
b:
	bC = ay
	bD = az
	bE = aA
	bF = aB
	bG = 0
	goto a8
c6:
	jK = 0
	ay = jK
	az = jK
	aA = 435
	aB = au
	goto b
a9:
	nr = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[36])))
	ns = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	g9 = *(*int32)(unsafe.Add(a, uint32(ns)+72))
	if g9 == 0 {
		goto c7
	}
	nt = m.T0[g9].(func(*base.Module, int32, int32) int32)(m, aq, g8)
	a = m.M
	C = nt
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = C
	if C == 0 {
		jS = dt
		goto a7
	}
	ha = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ha {
		goto ba
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hb
	if hb != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ba:
	hc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = hc
	nv = *(*int32)(unsafe.Add(a, uint32(C)+4))
	nw = m.G28
	if nv == nw {
		goto c9
	}
	ag = hc
	ct = C
	cu = -2147483646
	cv = gz
U:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = k
	nx = m.G1
	ny = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ny
	bs = Fn7493(m, ct, cv, cu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bs
	if ag == 0 {
		goto V
	}
	hh = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hh {
		goto V
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = hi
	if hi != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
V:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+136))
	hj = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < hj {
		goto bb
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = hk
	if hk != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
bb:
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dz
	if bs == dz {
		jS = dz
		goto a7
	}
	hl = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < hl {
		goto bc
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = hm
	if hm != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	ar = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	nz = *(*int32)(unsafe.Add(a, uint32(ar)+92))
	dA = nz
da:
	as = *(*int32)(unsafe.Add(a, uint32(dA)))
	if as == 0 {
		goto db
	}
	nA = m.G5
	if as != nA {
		goto dc
	}
db:
	hn = *(*int32)(unsafe.Add(a, uint32(dA)+4))
	if hn != 0 {
		dA = hn
		goto da
	}
	dB = 0
	at = dB
	p = dB
	q = dB
dd:
	hq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = hq
	hr = m.G1
	nC = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[26])))
	dD = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[30])))
	nD = *(*int32)(unsafe.Add(a, uint32(dD)+12))
	bt = m.Env.X_PyDict_GetItem_KnownHash(m, nC, dD, nD)
	a = m.M
	if bt == hq {
		goto de
	}
	hs = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < hs {
		P = bt
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = hs + 1
	P = bt
bd:
	nH = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[38])))
	nI = *(*int32)(unsafe.Add(a, uint32(P)+4))
	hw = *(*int32)(unsafe.Add(a, uint32(nI)+72))
	if hw == 0 {
		goto df
	}
	nJ = m.T0[hw].(func(*base.Module, int32, int32) int32)(m, P, hv)
	a = m.M
	D = nJ
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = D
	if D == 0 {
		E = P
		goto c
	}
	hx = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hx {
		goto be
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hy
	if hy != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
be:
	nL = *(*int32)(unsafe.Add(a, uint32(D)+4))
	nM = m.G28
	if nL == nM {
		goto dh
	}
	hD = 0
	bu = D
	hE = -2147483646
	hF = gz
di:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = hD
	nN = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = nO
	bv = Fn7493(m, bu, hF, hE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bv
	cy = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if cy == 0 {
		goto W
	}
	hG = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < hG {
		goto W
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = hH
	if hH != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	hI = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < hI {
		goto bf
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = hJ
	if hJ != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
bf:
	hK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = hK
	if bv == hK {
		goto dj
	}
	hL = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < hL {
		goto bg
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = hM
	if hM != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
bg:
	hN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = hN
	if p == hN {
		goto X
	}
	hO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < hO {
		goto X
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = hP
	if hP != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
X:
	if at == 0 {
		goto Y
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hQ {
		goto Y
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = hR
	if hR != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
Y:
	if q == 0 {
		goto Z
	}
	hS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hS {
		goto Z
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hT
	if hT != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Z:
	nP = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[30])))
	ah = Fn7491(m, nQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ah
	dE = 450
	dF = 0
	if ah == dF {
		aO = k
		aP = dF
		aQ = b
		aR = h
		aS = j
		aT = dE
		aU = d
		aV = e
		aW = c
		aX = g
		aY = f
		aZ = l
		goto h
	}
	nR = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[40])))
	nS = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	hV = *(*int32)(unsafe.Add(a, uint32(nS)+72))
	if hV == 0 {
		goto dk
	}
	nT = m.T0[hV].(func(*base.Module, int32, int32) int32)(m, ah, hU)
	a = m.M
	A = nT
dl:
	if A == 0 {
		aO = k
		aP = dF
		aQ = b
		aR = h
		aS = j
		aT = dE
		aU = d
		aV = e
		aW = c
		aX = g
		aY = f
		aZ = l
		goto h
	}
	iV = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < iV {
		goto bh
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = iW
	if iW != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	iX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < iX {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = iX + 1
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = k
	o6 = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = A
	dW = m.Env.PyObject_VectorcallMethod(m, o7, b+112, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dW
	iY = *(*int32)(unsafe.Add(a, uint32(A)))
	if iY < 1073741824 {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
aa:
	if dW == 0 {
		j1 = k
		j2 = b
		j3 = h
		j4 = j
		j5 = dE
		j6 = d
		j7 = e
		j8 = c
		j9 = g
		ka = f
		kb = l
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	i2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < i2 {
		goto bi
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = i3
	if i3 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bi:
	b0 = dW
	al = b
	b1 = l
	b2 = k
	b3 = h
	b4 = j
	cS = d
	cT = e
	cU = c
	b5 = g
	goto ck
c3:
	nm = *(*int32)(unsafe.Add(a, uint32(gD)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = nm
	nn = m.G1
	no = m.G13
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	nq = m.Env.PyErr_Format(m, np, nn+22310, b+32)
	a = m.M
	goto c5
c4:
	if aJ == 0 {
		goto ab
	}
	gF = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < gF {
		goto ab
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = gG
	if gG != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ab:
	gH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = gH
	gI = m.G1
	m6 = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[26])))
	ds = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[30])))
	m7 = *(*int32)(unsafe.Add(a, uint32(ds)+12))
	bo = m.Env.X_PyDict_GetItem_KnownHash(m, m6, ds, m7)
	a = m.M
	if bo == gH {
		goto do
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gJ {
		N = bo
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = gJ + 1
	N = bo
bj:
	nb = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[40])))
	nc = *(*int32)(unsafe.Add(a, uint32(N)+4))
	gN = *(*int32)(unsafe.Add(a, uint32(nc)+72))
	if gN == 0 {
		goto dp
	}
	nd = m.T0[gN].(func(*base.Module, int32, int32) int32)(m, N, gM)
	a = m.M
	O = nd
dq:
	if O != 0 {
		goto dr
	}
	jT = N
	jU = 0
	goto a6
do:
	gK = m.Env.PyErr_Occurred(m)
	a = m.M
	if gK == 0 {
		goto ds
	}
	m8 = m.G15
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	na = m.Env.PyErr_GivenExceptionMatches(m, gK, m9)
	a = m.M
	if na == 0 {
		goto a5
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ds:
	gL = Fn7512(m, ds)
	a = m.M
	if gL == 0 {
		goto a5
	}
	N = gL
	goto bj
dp:
	ne = m.Env.PyObject_GetAttr(m, N, gM)
	a = m.M
	O = ne
	goto dq
dr:
	gO = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gO {
		goto bk
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gP
	if gP != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = O
	gQ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gQ {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = gQ + 1
dt:
	aK = Fn7648(m, d, l)
	a = m.M
	if aK != 0 {
		goto du
	}
	gR = 0
dv:
	d4 = gR
	d5 = O
	d6 = b
	d7 = af
	d8 = h
	d9 = j
	ea = 432
	eb = d
	ec = e
	ed = c
	ee = g
	ef = f
	eg = 0
	eh = 0
	ei = l
	goto aG
dw:
	gS = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gS {
		goto bl
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gT
	if gT != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	bp = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bp
	nf = m.G1
	ng = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[42])))
	gU = 0
	k = m.Env.PyObject_VectorcallMethod(m, ng, b+112, int32(-2147483645), gU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = k
	if bp == gU {
		goto ac
	}
	gV = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gV {
		goto ac
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gW
	if gW != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	gX = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gX {
		goto bm
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = gY
	if gY != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	gZ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gZ {
		goto bn
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = g0
	if g0 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bn:
	dt = 0
	if k != 0 {
		goto dx
	}
	jT = 0
	jU = dt
	goto a6
du:
	aL = Fn7648(m, aK, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aL
	if aL != 0 {
		goto dw
	}
	gR = aK
	goto dv
dx:
	if af == 0 {
		goto ad
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < g1 {
		goto ad
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = g2
	if g2 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ad:
	g3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = g3
	g4 = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[26])))
	du = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[43])))
	ni = *(*int32)(unsafe.Add(a, uint32(du)+12))
	bq = m.Env.X_PyDict_GetItem_KnownHash(m, nh, du, ni)
	a = m.M
	if bq == g3 {
		goto dy
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < g5 {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = g5 + 1
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bq
	aq = bq
	goto a9
dy:
	g6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g6 == 0 {
		goto bo
	}
	nj = m.G15
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	nl = m.Env.PyErr_GivenExceptionMatches(m, g6, nk)
	a = m.M
	if nl != 0 {
		goto dA
	}
	g7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = g7
	aO = k
	aP = g7
	aQ = b
	aR = h
	aS = j
	aT = 433
	aU = d
	aV = e
	aW = c
	aX = g
	aY = f
	aZ = l
	goto h
bo:
	dv = Fn7512(m, du)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dv
	if dv != 0 {
		aq = dv
		goto a9
	}
	aO = k
	aP = dt
	aQ = b
	aR = h
	aS = j
	aT = 433
	aU = d
	aV = e
	aW = c
	aX = g
	aY = f
	aZ = l
	goto h
dA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bo
c7:
	nu = m.Env.PyObject_GetAttr(m, aq, g8)
	a = m.M
	C = nu
	goto c8
c9:
	aM = *(*int32)(unsafe.Add(a, uint32(C)+8))
	br = *(*int32)(unsafe.Add(a, uint32(C)+12))
	hd = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < hd {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = hd + 1
dB:
	he = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < he {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = he + 1
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aM
	dw = 3
	dx = b + 112
	hf = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hf {
		ag = br
		ct = aM
		cu = dw
		cv = dx
		goto U
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = hg
	if hg != 0 {
		ag = br
		ct = aM
		cu = dw
		cv = dx
		goto U
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	ag = br
	ct = aM
	cu = dw
	cv = dx
	goto U
dc:
	ho = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ho {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = ho + 1
dD:
	dC = *(*int32)(unsafe.Add(a, uint32(as)+4))
	hp = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < hp {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = hp + 1
dE:
	nB = m.Env.PyException_GetTraceback(m, as)
	a = m.M
	at = as
	p = dC
	q = nB
	goto dd
j:
	goto c6
d:
	jC = 0
	*(*int32)(unsafe.Add(a, uint32(ax))) = jC
	jD = *(*int32)(unsafe.Add(a, uint32(ar)+92))
	cG = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jD))) = at
	if cG == jC {
		goto ae
	}
	jE = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < jE {
		goto ae
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = jF
	if jF != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
ae:
	if p == 0 {
		goto af
	}
	jG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < jG {
		goto af
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = jH
	if jH != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
af:
	if q == 0 {
		goto ag
	}
	jI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < jI {
		goto ag
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = jJ
	if jJ != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ag:
	d2 = m.T0[dk].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d2
	if d2 == 0 {
		cI = k
		cJ = j
		cK = l
		goto cf
	}
	do = k
	dp = d2
	dq = j
	dr = l
	af = do
	j = dp
	bn = dq
	aJ = dr
	goto c2
bp:
	m.Env.X_Py_Dealloc(m, jB)
	a = m.M
	ax = jA
	goto d
q:
	jq = m.G1
	Fn7499(m, jq+29792, 435, jq+2191)
	a = m.M
	Fn7500(m, ar, b+140, b+132, b+136)
	a = m.M
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	jr = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < jr {
		goto bq
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = js
	if js != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	jt = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < jt {
		goto br
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = ju
	if ju != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
br:
	jv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = jv
	jw = b + 136
	cF = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if cF == jv {
		ax = jw
		goto d
	}
	jx = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < jx {
		ax = jw
		goto d
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = jy
	jz = b + 136
	if jy != 0 {
		ax = jz
		goto d
	}
	jA = jz
	jB = cF
	goto bp
bs:
	jp = 0
	ay = jp
	az = jp
	aA = 446
	aB = au
	goto b
bt:
	ay = 0
	az = jo
	aA = 446
	aB = au
	goto b
bu:
	ay = jn
	az = 0
	aA = 446
	aB = au
	goto b
bv:
	ay = jl
	az = jm
	aA = 446
	aB = 0
	goto b
k:
	jo = 0
	goto bt
dF:
	dY = *(*int32)(unsafe.Add(a, uint32(b)+136))
	jc = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < jc {
		goto bw
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = jd
	if jd != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+132))
	je = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < je {
		goto bx
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = jf
	if jf != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
bx:
	jg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = jg
	jh = b + 140
	cE = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if cE == jg {
		ax = jh
		goto d
	}
	ji = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < ji {
		ax = jh
		goto d
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = jj
	jk = b + 140
	if jj != 0 {
		ax = jk
		goto d
	}
	jA = jk
	jB = cE
	goto bp
ah:
	o9 = m.Env.PyThreadState_Get(m)
	a = m.M
	pa = *(*int32)(unsafe.Add(a, uint32(b)+136))
	pb = *(*int32)(unsafe.Add(a, uint32(b)+132))
	pc = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn7534(m, o9, pa, pb, pc)
	a = m.M
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aN
	ay = aN
	az = aN
	aA = 449
	aB = aN
	goto b
f:
	if B == 0 {
		jn = o
		goto bu
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < i6 {
		goto by
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = i7
	if i7 != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
by:
	i8 = 0
	i9 = Fn7649(m, j, B)
	a = m.M
	if i8 <= i9 {
		goto dG
	}
	ay = 0
	az = i8
	aA = 446
	aB = B
	goto b
dH:
	i4 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if iT != 0 {
		goto dI
	}
	i5 = i4
dJ:
	o8 = m.Env.PyLong_FromLong(m, i5+-1)
	a = m.M
	B = o8
	goto f
dk:
	o5 = m.Env.PyObject_GetAttr(m, ah, hU)
	a = m.M
	A = o5
	goto dl
c:
	hY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = hY
	cA = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if cA == hY {
		goto ai
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < hZ {
		goto ai
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = h0
	if h0 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
ai:
	h1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = h1
	if E == h1 {
		goto aj
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < h2 {
		goto aj
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = h3
	if h3 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aj:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if cB == 0 {
		goto ak
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < h4 {
		goto ak
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = h5
	if h5 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
ak:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = au
	cC = *(*int32)(unsafe.Add(a, uint32(ar)+88))
	nU = m.G77
	if cC == au {
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(nU)))
	if av == ai {
		goto q
	}
	nV = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	h6 = *(*int32)(unsafe.Add(a, uint32(nV)+84))
	if h6&67108864 == 0 {
		goto dK
	}
	nW = Fn7517(m, av, ai)
	a = m.M
	dJ = nW
bz:
	if dJ != 0 {
		goto q
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(ar)+88))
	dK = n4
dL:
	if dK == 0 {
		goto j
	}
	ib = dK
dM:
	n5 = m.G66
	aw = *(*int32)(unsafe.Add(a, uint32(ib)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(n5)))
	if aw == aj {
		goto al
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	ic = *(*int32)(unsafe.Add(a, uint32(n6)+84))
	if ic&67108864 == 0 {
		goto dN
	}
	n7 = Fn7517(m, aw, aj)
	a = m.M
	dO = n7
bA:
	if dO == 0 {
		goto j
	}
al:
	cD = m.G1
	Fn7499(m, cD+29792, 435, cD+2191)
	a = m.M
	Fn7500(m, ar, b+136, b+132, b+140)
	a = m.M
	of = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[26])))
	dP = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[30])))
	og = *(*int32)(unsafe.Add(a, uint32(dP)+12))
	bx = m.Env.X_PyDict_GetItem_KnownHash(m, of, dP, og)
	a = m.M
	if bx == 0 {
		goto dO
	}
	ii = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ii {
		Q = bx
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = ii + 1
	Q = bx
bB:
	ok = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[44])))
	ol = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	im = *(*int32)(unsafe.Add(a, uint32(ol)+72))
	if im == 0 {
		goto dP
	}
	om = m.T0[im].(func(*base.Module, int32, int32) int32)(m, Q, il)
	a = m.M
	r = om
dQ:
	if r == 0 {
		jo = Q
		goto bt
	}
	in = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < in {
		goto bC
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = io
	if io != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bC:
	oo = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[45])))
	op = m.G5
	if by != op {
		goto dR
	}
	oq = m.G5
	if r != oq {
		goto r
	}
	bz = 1
s:
	is = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < is {
		goto bD
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = it
	if it != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bD:
	if bz == 0 {
		goto ah
	}
	iu = m.G1
	oA = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[26])))
	dS = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[30])))
	oB = *(*int32)(unsafe.Add(a, uint32(dS)+12))
	bA = m.Env.X_PyDict_GetItem_KnownHash(m, oA, dS, oB)
	a = m.M
	if bA == 0 {
		goto dS
	}
	iv = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < iv {
		S = bA
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = iv + 1
	S = bA
bE:
	oF = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[40])))
	oG = *(*int32)(unsafe.Add(a, uint32(S)+4))
	iz = *(*int32)(unsafe.Add(a, uint32(oG)+72))
	if iz == 0 {
		goto dT
	}
	oH = m.T0[iz].(func(*base.Module, int32, int32) int32)(m, S, iy)
	a = m.M
	z = oH
dU:
	if z != 0 {
		goto dV
	}
	iA = 0
	bC = iA
	bD = iA
	bE = 446
	bF = au
	bG = S
	goto a8
de:
	ht = m.Env.PyErr_Occurred(m)
	a = m.M
	if ht == 0 {
		goto bF
	}
	nE = m.G15
	nF = *(*int32)(unsafe.Add(a, uint32(nE)))
	nG = m.Env.PyErr_GivenExceptionMatches(m, ht, nF)
	a = m.M
	if nG != 0 {
		goto dW
	}
	E = 0
	goto c
bF:
	hu = Fn7512(m, dD)
	a = m.M
	if hu != 0 {
		P = hu
		goto bd
	}
	E = 0
	goto c
dW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bF
df:
	nK = m.Env.PyObject_GetAttr(m, P, hv)
	a = m.M
	D = nK
	goto dg
dh:
	cw = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(D)+8))
	hz = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < hz {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = hz + 1
dX:
	hA = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < hA {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = hA + 1
dY:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cx
	hB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hB {
		goto bG
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hC
	if hC != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bG:
	hD = cw
	bu = cx
	hE = 3
	hF = b + 112
	goto di
dj:
	bw = 0
	cz = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if cz == bw {
		E = bw
		goto c
	}
	hW = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < hW {
		E = bw
		goto c
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = hX
	if hX != 0 {
		E = bw
		goto c
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
	E = bw
	goto c
dK:
	nX = *(*int32)(unsafe.Add(a, uint32(av)+4))
	nY = *(*int32)(unsafe.Add(a, uint32(nX)+84))
	if -1 < nY {
		goto t
	}
	if -1 < h6 {
		goto t
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(av)+84))
	if nZ&1073741824 == 0 {
		goto t
	}
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+87)))
	if n0&64 == 0 {
		goto t
	}
	dG = *(*int32)(unsafe.Add(a, uint32(av)+172))
	if dG == 0 {
		goto dZ
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(dG)+8))
	if h7 < 1 {
		ib = cC
		goto dM
	}
	dH = dG + 16
	h8 = h7
d0:
	n1 = *(*int32)(unsafe.Add(a, uint32(dH)))
	if n1 == ai {
		goto q
	}
	h9 = h8 + -1
	if h9 == 0 {
		dK = cC
		goto dL
	}
	dH = dH + 4
	h8 = h9
	goto d0
t:
	n3 = m.Env.PyErr_GivenExceptionMatches(m, av, ai)
	a = m.M
	dJ = n3
	goto bz
dZ:
	dI = av
d1:
	if dI == 0 {
		goto d2
	}
	ia = *(*int32)(unsafe.Add(a, uint32(dI)+128))
	if ia == ai {
		goto q
	}
	dI = ia
	goto d1
d2:
	n2 = m.G18
	dJ = base.B2i32(ai == n2)
	goto bz
dN:
	n8 = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)+84))
	if -1 < n9 {
		goto u
	}
	if -1 < ic {
		goto u
	}
	oa = *(*int32)(unsafe.Add(a, uint32(aw)+84))
	if oa&1073741824 == 0 {
		goto u
	}
	ob = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+87)))
	if ob&64 == 0 {
		goto u
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aw)+172))
	if dL == 0 {
		goto d3
	}
	id = *(*int32)(unsafe.Add(a, uint32(dL)+8))
	if id < 1 {
		goto j
	}
	dM = dL + 16
	ie = id
d4:
	oc = *(*int32)(unsafe.Add(a, uint32(dM)))
	if oc == aj {
		goto al
	}
	ig = ie + -1
	if ig == 0 {
		goto j
	}
	dM = dM + 4
	ie = ig
	goto d4
u:
	oe = m.Env.PyErr_GivenExceptionMatches(m, aw, aj)
	a = m.M
	dO = oe
	goto bA
d3:
	dN = aw
d5:
	if dN == 0 {
		goto d6
	}
	ih = *(*int32)(unsafe.Add(a, uint32(dN)+128))
	if ih != aj {
		dN = ih
		goto d5
	}
	goto al
d6:
	od = m.G18
	dO = base.B2i32(aj == od)
	goto bA
dO:
	ij = m.Env.PyErr_Occurred(m)
	a = m.M
	if ij == 0 {
		goto d7
	}
	oh = m.G15
	oi = *(*int32)(unsafe.Add(a, uint32(oh)))
	oj = m.Env.PyErr_GivenExceptionMatches(m, ij, oi)
	a = m.M
	if oj == 0 {
		goto bs
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d7:
	ik = Fn7512(m, dP)
	a = m.M
	if ik == 0 {
		goto bs
	}
	Q = ik
	goto bB
dP:
	on = m.Env.PyObject_GetAttr(m, Q, il)
	a = m.M
	r = on
	goto dQ
d8:
	oz = m.Env.PyUnicode_Equal(m, r, by)
	a = m.M
	bz = base.B2i32(oz != 0)
	goto s
r:
	R = m.Env.PyObject_RichCompare(m, r, by, int32(2))
	a = m.M
	if R == 0 {
		jn = r
		goto bu
	}
	ou = m.G11
	if R == ou {
		goto bH
	}
	ov = m.G12
	if R == ov {
		goto bH
	}
	ow = m.G5
	if R != ow {
		goto d9
	}
bH:
	ox = m.G11
	dR = base.B2i32(R == ox)
ea:
	ip = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ip {
		goto bI
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = iq
	if iq != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bI:
	ir = 0
	if ir <= dR {
		bz = dR
		goto s
	}
	jl = r
	jm = ir
	goto bv
dR:
	dQ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	or = m.G27
	if dQ == or {
		goto r
	}
	os = m.G26
	if dQ != os {
		goto eb
	}
	if r != by {
		goto r
	}
	bz = 1
	goto s
eb:
	ot = m.G10
	if dQ != ot {
		goto r
	}
	if r != by {
		goto d8
	}
	bz = 1
	goto s
d9:
	oy = m.Env.PyObject_IsTrue(m, R)
	a = m.M
	dR = oy
	goto ea
dS:
	iw = m.Env.PyErr_Occurred(m)
	a = m.M
	if iw == 0 {
		goto ec
	}
	oC = m.G15
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	oE = m.Env.PyErr_GivenExceptionMatches(m, iw, oD)
	a = m.M
	if oE == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ec:
	ix = Fn7512(m, dS)
	a = m.M
	if ix == 0 {
		goto k
	}
	S = ix
	goto bE
dT:
	oI = m.Env.PyObject_GetAttr(m, S, iy)
	a = m.M
	z = oI
	goto dU
dV:
	iB = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < iB {
		goto bJ
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = iC
	if iC != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bJ:
	iD = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < iD {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = iD + 1
ed:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	oJ = m.G1
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = z
	F = m.Env.PyObject_VectorcallMethod(m, oK, b+112, int32(-2147483646), int32(0))
	a = m.M
	iE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < iE {
		goto am
	}
	dT = iE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dT
	if dT != 0 {
		iG = dT
		goto ee
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	iF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < iF {
		goto am
	}
	iG = iF
ee:
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = iH
	if iH != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
am:
	if F == 0 {
		goto k
	}
	oL = m.G11
	if F == oL {
		goto bK
	}
	oM = m.G12
	if F == oM {
		goto bK
	}
	oN = m.G5
	if F != oN {
		goto ef
	}
bK:
	oO = m.G11
	iK = base.B2i32(F == oO)
eg:
	iL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < iL {
		goto bL
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = iM
	if iM != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bL:
	if iK == 0 {
		goto ah
	}
	iN = m.G1
	oP = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[26])))
	dU = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[29])))
	oQ = *(*int32)(unsafe.Add(a, uint32(dU)+12))
	bB = m.Env.X_PyDict_GetItem_KnownHash(m, oP, dU, oQ)
	a = m.M
	if bB == 0 {
		goto eh
	}
	iO = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < iO {
		o = bB
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = iO + 1
	o = bB
bM:
	iR = *(*int32)(unsafe.Add(a, uint32(o)+4))
	oU = m.G26
	oV = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[47])))
	if iR != oU {
		goto ei
	}
	dV = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if dV&1 == 0 {
		goto ej
	}
	oW = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	B = oW
	goto f
ef:
	iI = 0
	iJ = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	if iJ < iI {
		jl = F
		jm = iI
		goto bv
	}
	iK = iJ
	goto eg
eh:
	iP = m.Env.PyErr_Occurred(m)
	a = m.M
	if iP == 0 {
		goto ek
	}
	oR = m.G15
	oS = *(*int32)(unsafe.Add(a, uint32(oR)))
	oT = m.Env.PyErr_GivenExceptionMatches(m, iP, oS)
	a = m.M
	if oT == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ek:
	iQ = Fn7512(m, dU)
	a = m.M
	if iQ == 0 {
		goto k
	}
	o = iQ
	goto bM
ei:
	o2 = m.G27
	if iR != o2 {
		goto el
	}
	pz = *(*float64)(unsafe.Add(a, uint32(o)+8))
	o3 = m.Env.PyFloat_FromDouble(m, base.F64_add(pz, float64(-1)))
	a = m.M
	B = o3
	goto f
ej:
	iT = dV & 2
	iU = int32(uint32(dV) >> 3)
	if iU == 1 {
		goto dH
	}
	if iU != 2 {
		goto em
	}
	px = int64(*(*uint32)(unsafe.Add(a, uint32(o)+16)))
	py = int64(*(*uint32)(unsafe.Add(a, uint32(o)+12)))
	lH = px<<30 | py
	if iT != 0 {
		goto en
	}
	lI = lH
eo:
	oX = m.Env.PyLong_FromLongLong(m, lI+-1)
	a = m.M
	B = oX
	goto f
em:
	oY = m.G26
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)+48))
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)+4))
	o1 = m.T0[o0].(func(*base.Module, int32, int32) int32)(m, o, iS)
	a = m.M
	B = o1
	goto f
en:
	lI = 0 - lH
	goto eo
el:
	o4 = m.Env.PyNumber_Subtract(m, o, iS)
	a = m.M
	B = o4
	goto f
dn:
	dX = iY + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dX
	if dX == 0 {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	i0 = dX
eq:
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = i1
	if i1 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto aa
ep:
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	iZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < iZ {
		goto aa
	}
	i0 = iZ
	goto eq
dI:
	i5 = 0 - i4
	goto dJ
dG:
	ja = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ja {
		goto bN
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = jb
	if jb != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bN:
	if i9 != 0 {
		goto dF
	}
	goto ah
i:
	aO = cI
	aP = bK
	aQ = b
	aR = h
	aS = cJ
	aT = ke
	aU = d
	aV = e
	aW = c
	aX = g
	aY = 0
	aZ = cK
	goto h
cZ:
	pl = m.Env.PyObject_GetAttr(m, ak, kf)
	a = m.M
	aC = pl
	goto c0
c1:
	ki = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ki {
		goto bO
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = kj
	if kj != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bO:
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d3
	pm = m.G1
	pn = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = pn
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aC
	po = m.G77
	pp = *(*int32)(unsafe.Add(a, uint32(po)))
	bI = Fn7493(m, pp, b+116, -2147483646)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d3
	kk = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < kk {
		goto bP
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = kl
	if kl != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bP:
	km = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = km
	if bI == km {
		bK = d3
		goto i
	}
	bJ = 0
	Fn7543(m, bI, bJ, bJ)
	a = m.M
	kn = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < kn {
		bK = bJ
		goto i
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = ko
	if ko != 0 {
		bK = bJ
		goto i
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
	bK = bJ
	goto i
}
func Fn7685(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var kn, b, W, ko, cm, cn, co, d2, cp, d3, cq, d4, cr, d5, cs, d6 int32
	var ct, d7, cu, d8, cv, d9, kp, kq, kr, ks, cw, ea, eb, kt, a6, ec int32
	var a7, ed, ku, ee, kv, ef, a8, eg, kw, eh, kx, ei, a9, ej, ky, ek int32
	var kz, el, ba, em, kA, en, kB, eo, bb, ep, kC, eq, kD, er, bc, es int32
	var kE, et, kF, eu, bd, ev, kG, ew, kH, ex, be, ey, kI, ez, kJ, cx int32
	var eA, cy, eB, cz, eC, cA, eD, cB, eE, cC, eF, cD, eG, cE, eH, kK int32
	var cF, eI, eJ, cG, cH, eK, kL, bf, eL, bg, eM, kM, eN, kN, eO, bh int32
	var eP, kO, eQ, kP, eR, bi, eS, kQ, eT, kR, eU, bj, eV, kS, eW, kT int32
	var eX, bk, eY, kU, eZ, kV, e0, bl, e1, kW, e2, kX, e3, bm, e4, kY int32
	var e5, kZ, e6, bn, e7, k0, e8, k1, aq, bo, k2, e9, fa, k3, k4, k5 int32
	var cI, cJ, bp, fb, fc, fd, fe, bq, br, bs, bt, bu, bv, bw, bx, ff int32
	var o, ar, as, at, cK, cL, j, cM, k, fg, cN, fh, by, fi, k6, fj int32
	var fk, J, k7, k8, fl, fm, fn, fo, fp, fq, c, fr, fs, ft, fu, fv int32
	var k9, cO, la, au, fw, fx, lb, lc, ld, fy, q, le, lf, cP, cQ, fz int32
	var fA, fB, fC, fD, av, X, fE, lg, d, fF, fG, fH, fI, C, bz, fJ int32
	var lh, li, fK, fL, cR, fM, lj, cS, cT, fN, lk, cU, bA, fO, ll, fP int32
	var bB, fQ, fR, aw, lm, ln, lo, lp, cV, fS, fT, lq, lr, ls, bC, fU int32
	var bD, fV, ax, fW, ay, fX, cW, cX, cY, cZ, fY, fZ, i, f0, f1, f2 int32
	var lt, lu, az, K, lv, L, lw, aA, lx, aB, f3, ly, lz, f4, f5, bE int32
	var bF, bG, bH, c0, f6, f7, c1, f8, f9, c2, ga, gb, c3, gc, lA, c4 int32
	var lB, aC, gd, ge, lC, lD, lE, gf, c5, c6, gg, lF, c7, lG, aD, gh int32
	var gi, lH, lI, lJ, gj, c8, N, lK, gk, lL, gl, lM, lN, n, aE, gm int32
	var gn, lO, aF, lP, lQ, c9, lR, lS, lT, r, lU, lV, lW, lX, lY, da int32
	var gp, gq, gr, lZ, aG, gs, gt, db, l4, l5, l6, l7, gu, gv, gw, l8 int32
	var l9, ma, mb, gx, gy, gz, gA, mc, dc, md, aH, gB, gC, me, mf, mg int32
	var gD, dd, O, mh, gE, mi, gF, mj, mk, P, gG, de, gH, gI, ml, df int32
	var gJ, gK, dg, gL, gM, mm, mn, gN, gO, gP, mo, dh, mp, aI, gQ, gR int32
	var mq, mr, ms, gS, di, Q, mt, gT, mu, gU, mv, mw, s, gV, gW, gX int32
	var gY, mx, my, bI, dj, gZ, g0, g1, g2, aJ, Y, g3, g4, mz, g5, g6 int32
	var g7, g8, g9, bJ, dk, ha, hb, R, mA, hc, mB, mC, hd, aK, mD, mE int32
	var mF, mG, aL, aM, he, bK, mH, dl, S, mI, hf, dm, hg, dn, hh, mJ int32
	var do, t, u, hi, mK, dp, mL, aN, hj, hk, mM, mN, mO, dq, T, mP int32
	var hl, mQ, hm, mR, mS, p, hn, ho, mT, mU, bL, dr, hp, hq, hr, hs int32
	var U, ht, hu, hv, mV, mW, D, hw, h, hx, hy, hz, hA, hB, ds, hC int32
	var hD, dt, hE, bM, mX, du, V, mY, hF, dv, hG, dw, hH, mZ, dx, v int32
	var w, m0, m1, m2, hI, dy, x, m3, m4, m5, hJ, dz, Z, hK, hL, hM int32
	var m6, hN, hO, m7, hP, m8, m9, hQ, hR, hS, na, dA, nb, aO, hT, hU int32
	var nc, nd, ne, dB, bN, bO, hV, hW, E, nf, ng, bP, bQ, hX, hY, hZ int32
	var h0, aP, h1, h2, h3, nh, ni, bR, h4, h5, h6, h7, h8, h9, ia, bS int32
	var ib, ic, id, ie, ig, ih, ii, ij, bT, ik, il, im, in, io, ip, aa int32
	var ab, dC, bU, iq, ir, bV, is, it, iu, iv, iw, nj, nk, bW, ix, iy int32
	var iz, iA, iB, ac, bX, bY, nl, nm, bZ, iC, iD, iE, iF, iG, iH, dD int32
	var aQ, iI, b0, iJ, iK, iL, iM, aR, iN, iO, F, G, H, I, b1, iP int32
	var iQ, iR, iS, iT, iU, aS, aT, aU, b2, iV, iW, b3, iX, iY, iZ, nn int32
	var no, i0, np, dE, nq, aV, i1, i2, nr, ns, nt, i3, y, nu, i4, nv int32
	var i5, nw, nx, l, aW, i6, i7, ny, aX, nz, nA, dF, nB, nC, nD, z int32
	var nE, nF, nG, nH, nI, dG, i8, i9, ja, nJ, aY, jb, jc, nK, nL, nM int32
	var nN, jd, je, jf, nO, nP, nQ, nR, b4, jg, jh, ji, nS, dH, nT, aZ int32
	var jj, jk, nU, nV, nW, jl, A, nX, jm, nY, jn, nZ, n0, B, jo, jp int32
	var jq, jr, n1, n2, dI, dJ, js, jt, ju, jv, ad, a0, jw, jx, n3, b5 int32
	var jy, jz, jA, jB, jC, jD, jE, ae, b6, b7, n4, n5, b8, jF, jG, jH int32
	var jI, jJ, jK, b9, af, ag, dK, dL, dM, dN, dO, dP, dQ, jL, ca, jM int32
	var jN, jO, jP, jQ, jR, cb, cc, dR, dS, cd, ce, a1, jS, jT, dT, n6 int32
	var n7, n8, n9, oa, e, f, g, dU, ah, ai, aj, ak, al, am, jU, dV int32
	var dW, an, dX, dY, ao, dZ, d0, ap, cf, jV, jW, jX, jY, jZ, j0, cg int32
	var j1, j2, ch, j3, j4, j5, j6, j7, ci, cj, a2, a3, j8, a4, j9, ka int32
	var kb, kc, kd, ke, kf, kg, kh, ki, d1, ck, kj, kk, kl, km int32
	var a5, ob, oc, od, oe, of, cl, og int64
	_, _, _, _, _, _, _, _ = k2, k5, k7, lp, ls, nm, n5, oa
	kn = m.G0
	b = kn - 192
	m.G0 = b
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a5
	W = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ko
	ob = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ob
	oc = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = oc
	od = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = od
	oe = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = oe
	of = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = of
	if l3 == 0 {
		goto ah
	}
	cm = 0
	cn = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cn < cm {
		cI = cm
		goto ai
	}
	if cn == 0 {
		goto ah
	}
	switch l2 {
	case 0:
		goto aj
	case 1:
		goto ak
	case 2:
		goto al
	case 3:
		goto am
	case 4:
		goto an
	case 5:
		goto ao
	case 6:
		goto ap
	case 7:
		goto aq
	case 8:
		goto bB
	default:
	}
bC:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 51183
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aq + 18628
	bo = 0
	k2 = base.B2i32(l2 < bo)
	if l2 < bo {
		goto bD
	}
	e9 = aq + 4318
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e9
	if l2 < bo {
		goto bF
	}
	fa = 8
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fa
	k3 = m.G13
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	k5 = m.Env.PyErr_Format(m, k4, aq+88888, b)
	a = m.M
	cI = bo
ai:
	cJ = cI
bH:
	bp = *(*int32)(unsafe.Add(a, uint32(b+128+cJ)))
	if bp == 0 {
		goto o
	}
	fb = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fb {
		goto o
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = fc
	if fc != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
o:
	fd = cJ + 4
	if fd != 40 {
		cJ = fd
		goto bH
	}
	fe = m.G1
	Fn7499(m, fe+51174, 612, fe+2191)
	a = m.M
	km = 0
bI:
	m.G0 = b + 192
	return km
p:
	fg = *(*int32)(unsafe.Add(a, uint32(b)+128))
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cN
	fh = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[55])))
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[56])))
	if fi < 1 {
		goto ar
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(by)+16))
	if k6 != 32 {
		goto ar
	}
	fj = m.G1
	fk = fi + -1
	*(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[56]))) = fk
	J = *(*int32)(unsafe.Add(a, uint32(fj+817380+fk<<2)+2420))
	cl = 0
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = cl
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = cl
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = cl
	*(*int64)(unsafe.Add(a, uint32(J))) = cl
	k7 = m.Env.PyObject_Init(m, J, by)
	a = m.M
	m.Env.PyObject_GC_Track(m, J)
	a = m.M
	c = J
bJ:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = as
	fr = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fr {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = fr + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ar
	fs = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fs {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = fs + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = at
	ft = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ft {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = ft + 1
bM:
	fu = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fu {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = fu + 1
bN:
	fv = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[26])))
	cO = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[27])))
	la = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, k9, cO, la)
	a = m.M
	if au == 0 {
		goto bO
	}
	fw = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fw {
		q = au
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = fw + 1
	q = au
as:
	le = *(*int32)(unsafe.Add(a, uint32(q)+4))
	lf = m.G28
	if le == lf {
		goto bP
	}
	fD = b + 80 | 4
	av = q
	X = 0
	fE = -2147483645
bQ:
	og = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = og
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = X
	lg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = lg
	d = Fn7493(m, av, fD, fE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d
	if X == 0 {
		goto q
	}
	fF = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fF {
		goto q
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fG
	if fG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
q:
	fH = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fH {
		goto at
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fI
	if fI != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
at:
	C = 639
	bz = 0
	if d == bz {
		e = c
		f = bz
		g = C
		goto a
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	lh = m.G21
	if fJ == lh {
		goto bR
	}
	li = m.G20
	if fJ != li {
		goto bS
	}
	fK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fK != 4 {
		aw = fK
		goto au
	}
	fL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(fL)))
	fM = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < fM {
		cS = fL
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = fM + 1
	lj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cS = lj
bT:
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	fN = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < fN {
		cU = cS
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = fN + 1
	lk = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cU = lk
bU:
	bA = *(*int32)(unsafe.Add(a, uint32(cU)+8))
	fO = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < fO {
		fP = cU
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = fO + 1
	ll = *(*int32)(unsafe.Add(a, uint32(d)+12))
	fP = ll
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(fP)+12))
	fQ = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < fQ {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = fQ + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bB
	cW = cR
	cX = bA
	cY = cT
	cZ = bB
av:
	fY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fY {
		goto aw
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fZ
	if fZ != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	bE = cW
	bF = cX
	bG = cY
	bH = cZ
r:
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bE
	f6 = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < f6 {
		goto ax
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = f7
	if f7 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
ax:
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bG
	f8 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < f8 {
		goto ay
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = f9
	if f9 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
ay:
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bF
	ga = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < ga {
		goto az
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = gb
	if gb != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bH
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = c3
	gc = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[26])))
	c4 = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[57])))
	lB = *(*int32)(unsafe.Add(a, uint32(c4)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, lA, c4, lB)
	a = m.M
	if aC == c3 {
		goto bX
	}
	gd = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gd {
		c6 = aC
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = gd + 1
	c6 = aC
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c6
	gg = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[26])))
	c7 = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[30])))
	lG = *(*int32)(unsafe.Add(a, uint32(c7)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, lF, c7, lG)
	a = m.M
	if aD == 0 {
		goto bY
	}
	gh = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gh {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = gh + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aD
	N = aD
b0:
	lK = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[44])))
	lL = *(*int32)(unsafe.Add(a, uint32(N)+4))
	gl = *(*int32)(unsafe.Add(a, uint32(lL)+72))
	if gl == 0 {
		goto b1
	}
	lM = m.T0[gl].(func(*base.Module, int32, int32) int32)(m, N, gk)
	a = m.M
	n = lM
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = n
	aE = 645
	if n == 0 {
		dS = aE
		goto s
	}
	gm = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gm {
		goto aB
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gn
	if gn != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	lO = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[45])))
	lP = m.G5
	if aF != lP {
		goto b3
	}
	lQ = m.G5
	if n != lQ {
		goto f
	}
	aG = 1
g:
	gs = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gs {
		goto aC
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gt
	if gt != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aC:
	db = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = db
	if aG == db {
		goto t
	}
	l4 = m.G11
	if j == l4 {
		goto aD
	}
	l5 = m.G12
	if j == l5 {
		goto aD
	}
	l6 = m.G5
	if j != l6 {
		goto b4
	}
aD:
	l7 = m.G11
	gw = base.B2i32(j == l7)
b5:
	if gw == 0 {
		goto t
	}
	l8 = m.G11
	if k == l8 {
		goto aE
	}
	l9 = m.G12
	if k == l9 {
		goto aE
	}
	ma = m.G5
	if k != ma {
		goto b6
	}
aE:
	mb = m.G11
	gz = base.B2i32(k == mb)
b7:
	if gz == 0 {
		goto t
	}
	gA = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[26])))
	dc = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[30])))
	md = *(*int32)(unsafe.Add(a, uint32(dc)+12))
	aH = m.Env.X_PyDict_GetItem_KnownHash(m, mc, dc, md)
	a = m.M
	if aH == 0 {
		goto b8
	}
	gB = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gB {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = gB + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aH
	O = aH
ca:
	mh = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[58])))
	mi = *(*int32)(unsafe.Add(a, uint32(O)+4))
	gF = *(*int32)(unsafe.Add(a, uint32(mi)+72))
	if gF == 0 {
		goto cb
	}
	mj = m.T0[gF].(func(*base.Module, int32, int32) int32)(m, O, gE)
	a = m.M
	P = mj
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = P
	gG = 646
	de = 0
	if P == de {
		cb = de
		cc = gG
		goto h
	}
	gH = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gH {
		goto aF
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gI
	if gI != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aF:
	ml = *(*int32)(unsafe.Add(a, uint32(c)+12))
	df = Fn7492(m, ml, P, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = df
	if df == 0 {
		cb = de
		cc = gG
		goto h
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gJ {
		goto aG
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gK
	if gK != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aG:
	dg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = df
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	gL = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < gL {
		goto aH
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = gM
	if gM != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
t:
	mm = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[59])))
	gN = m.Env.PySequence_Contains(m, fg, mn)
	a = m.M
	if 0 <= gN {
		goto cd
	}
	e = c
	f = db
	g = 648
a:
	dU = 0
	ah = e
	ai = f
	aj = dU
	ak = dU
	al = g
	am = dU
d:
	jU = 0
	dV = ah
	dW = o
	an = ai
	dX = jU
	dY = aj
	ao = ak
	dZ = al
	d0 = jU
	ap = am
aI:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if cf == 0 {
		goto u
	}
	jV = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < jV {
		goto u
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = jW
	if jW != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
u:
	if ao == 0 {
		goto v
	}
	jX = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < jX {
		goto v
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = jY
	if jY != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
v:
	if an == 0 {
		goto w
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < jZ {
		goto w
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = j0
	if j0 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
w:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if cg == 0 {
		goto x
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < j1 {
		goto x
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = j2
	if j2 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
x:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if ch == 0 {
		goto y
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < j3 {
		goto y
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = j4
	if j4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
y:
	if ap == 0 {
		goto z
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < j5 {
		goto z
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = j6
	if j6 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
z:
	j7 = m.G1
	Fn7499(m, j7+51174, dZ, j7+2191)
	a = m.M
	ci = dV
	cj = dW
	a2 = dX
	a3 = dY
	j8 = 0
	a4 = d0
ce:
	if a4 == 0 {
		goto A
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < j9 {
		goto A
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = ka
	if ka != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
A:
	if a2 == 0 {
		goto B
	}
	kb = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < kb {
		goto B
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = kc
	if kc != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
B:
	if a3 == 0 {
		goto C
	}
	kd = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < kd {
		goto C
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = ke
	if ke != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
C:
	kf = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < kf {
		goto aJ
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = kg
	if kg != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
aJ:
	kh = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < kh {
		goto aK
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = ki
	if ki != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
aK:
	d1 = 0
cf:
	ck = *(*int32)(unsafe.Add(a, uint32(b+128+d1)))
	if ck == 0 {
		goto D
	}
	kj = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < kj {
		goto D
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = kk
	if kk != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
D:
	kl = d1 + 4
	if kl != 40 {
		d1 = kl
		goto cf
	}
	km = j8
	goto bI
i:
	ff = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ff
	o = bq
	ar = br
	as = bs
	at = bt
	cK = bu
	cL = bv
	j = bw
	cM = bx
	k = ff
	goto p
ah:
	switch l2 {
	case 0:
		goto cg
	case 1:
		goto aL
	case 2:
		goto aM
	case 3:
		goto aN
	case 4:
		goto aO
	case 5:
		goto aP
	case 6:
		goto aQ
	case 7:
		goto aR
	case 8:
		goto ch
	default:
		goto bC
	}
aj:
	kp = m.G1
	kq = Fn7624(m, l3, l1+l2<<2, b+80, b+128, l2, cn, kp+51183)
	a = m.M
	if kq < 0 {
		cI = cm
		goto ai
	}
	kr = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if kr != 0 {
		goto ci
	}
	ks = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[60])))
	ea = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < ea {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = ea + 1
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cw
ci:
	eb = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if eb != 0 {
		a7 = eb
		goto ck
	}
	kt = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[61])))
	ec = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ec {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = ec + 1
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a6
	a7 = a6
ck:
	ed = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ed != 0 {
		a8 = ed
		goto cm
	}
	ku = m.G5
	ee = *(*int32)(unsafe.Add(a, uint32(ku)))
	if 1073741823 < ee {
		goto cn
	}
	kv = m.G5
	*(*int32)(unsafe.Add(a, uint32(kv))) = ee + 1
cn:
	ef = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ef
	a8 = ef
cm:
	eg = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if eg != 0 {
		a9 = eg
		goto co
	}
	kw = m.G5
	eh = *(*int32)(unsafe.Add(a, uint32(kw)))
	if 1073741823 < eh {
		goto cp
	}
	kx = m.G5
	*(*int32)(unsafe.Add(a, uint32(kx))) = eh + 1
cp:
	ei = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ei
	a9 = ei
co:
	ej = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ej != 0 {
		ba = ej
		goto cq
	}
	ky = m.G5
	ek = *(*int32)(unsafe.Add(a, uint32(ky)))
	if 1073741823 < ek {
		goto cr
	}
	kz = m.G5
	*(*int32)(unsafe.Add(a, uint32(kz))) = ek + 1
cr:
	el = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = el
	ba = el
cq:
	em = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if em != 0 {
		bb = em
		goto cs
	}
	kA = m.G5
	en = *(*int32)(unsafe.Add(a, uint32(kA)))
	if 1073741823 < en {
		goto ct
	}
	kB = m.G5
	*(*int32)(unsafe.Add(a, uint32(kB))) = en + 1
ct:
	eo = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eo
	bb = eo
cs:
	ep = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ep != 0 {
		bc = ep
		goto cu
	}
	kC = m.G5
	eq = *(*int32)(unsafe.Add(a, uint32(kC)))
	if 1073741823 < eq {
		goto cv
	}
	kD = m.G5
	*(*int32)(unsafe.Add(a, uint32(kD))) = eq + 1
cv:
	er = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = er
	bc = er
cu:
	es = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if es != 0 {
		bd = es
		goto cw
	}
	kE = m.G11
	et = *(*int32)(unsafe.Add(a, uint32(kE)))
	if 1073741823 < et {
		goto cx
	}
	kF = m.G11
	*(*int32)(unsafe.Add(a, uint32(kF))) = et + 1
cx:
	eu = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eu
	bd = eu
cw:
	ev = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if ev != 0 {
		be = ev
		goto cy
	}
	kG = m.G5
	ew = *(*int32)(unsafe.Add(a, uint32(kG)))
	if 1073741823 < ew {
		goto cz
	}
	kH = m.G5
	*(*int32)(unsafe.Add(a, uint32(kH))) = ew + 1
cz:
	ex = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ex
	be = ex
cy:
	ey = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ey != 0 {
		o = a8
		ar = bb
		as = ba
		at = bc
		cK = a7
		cL = a9
		j = bd
		cM = be
		k = ey
		goto p
	}
	kI = m.G11
	ez = *(*int32)(unsafe.Add(a, uint32(kI)))
	if 1073741823 < ez {
		bq = a8
		br = bb
		bs = ba
		bt = bc
		bu = a7
		bv = a9
		bw = bd
		bx = be
		goto i
	}
	kJ = m.G11
	*(*int32)(unsafe.Add(a, uint32(kJ))) = ez + 1
	bq = a8
	br = bb
	bs = ba
	bt = bc
	bu = a7
	bv = a9
	bw = bd
	bx = be
	goto i
ak:
	cv = *(*int32)(unsafe.Add(a, uint32(l1)))
	d9 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < d9 {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = d9 + 1
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cv
	goto aj
al:
	cu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < d8 {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = d8 + 1
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cu
	goto ak
am:
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d7 = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < d7 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = d7 + 1
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ct
	goto al
an:
	cs = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d6 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < d6 {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = d6 + 1
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cs
	goto am
ao:
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	d5 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < d5 {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = d5 + 1
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cr
	goto an
ap:
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	d4 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < d4 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = d4 + 1
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cq
	goto ao
aq:
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	d3 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < d3 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = d3 + 1
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cp
	goto ap
bB:
	co = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	d2 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < d2 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = d2 + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = co
	goto aq
E:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cH
	eK = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if eK != 0 {
		bg = eK
		goto cI
	}
	kL = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[61])))
	eL = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < eL {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = eL + 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bf
	bg = bf
cI:
	eM = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if eM != 0 {
		bh = eM
		goto cK
	}
	kM = m.G5
	eN = *(*int32)(unsafe.Add(a, uint32(kM)))
	if 1073741823 < eN {
		goto cL
	}
	kN = m.G5
	*(*int32)(unsafe.Add(a, uint32(kN))) = eN + 1
cL:
	eO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eO
	bh = eO
cK:
	eP = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if eP != 0 {
		bi = eP
		goto cM
	}
	kO = m.G5
	eQ = *(*int32)(unsafe.Add(a, uint32(kO)))
	if 1073741823 < eQ {
		goto cN
	}
	kP = m.G5
	*(*int32)(unsafe.Add(a, uint32(kP))) = eQ + 1
cN:
	eR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eR
	bi = eR
cM:
	eS = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if eS != 0 {
		bj = eS
		goto cO
	}
	kQ = m.G5
	eT = *(*int32)(unsafe.Add(a, uint32(kQ)))
	if 1073741823 < eT {
		goto cP
	}
	kR = m.G5
	*(*int32)(unsafe.Add(a, uint32(kR))) = eT + 1
cP:
	eU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eU
	bj = eU
cO:
	eV = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if eV != 0 {
		bk = eV
		goto cQ
	}
	kS = m.G5
	eW = *(*int32)(unsafe.Add(a, uint32(kS)))
	if 1073741823 < eW {
		goto cR
	}
	kT = m.G5
	*(*int32)(unsafe.Add(a, uint32(kT))) = eW + 1
cR:
	eX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eX
	bk = eX
cQ:
	eY = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if eY != 0 {
		bl = eY
		goto cS
	}
	kU = m.G5
	eZ = *(*int32)(unsafe.Add(a, uint32(kU)))
	if 1073741823 < eZ {
		goto cT
	}
	kV = m.G5
	*(*int32)(unsafe.Add(a, uint32(kV))) = eZ + 1
cT:
	e0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = e0
	bl = e0
cS:
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if e1 != 0 {
		bm = e1
		goto cU
	}
	kW = m.G11
	e2 = *(*int32)(unsafe.Add(a, uint32(kW)))
	if 1073741823 < e2 {
		goto cV
	}
	kX = m.G11
	*(*int32)(unsafe.Add(a, uint32(kX))) = e2 + 1
cV:
	e3 = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = e3
	bm = e3
cU:
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if e4 != 0 {
		bn = e4
		goto cW
	}
	kY = m.G5
	e5 = *(*int32)(unsafe.Add(a, uint32(kY)))
	if 1073741823 < e5 {
		goto cX
	}
	kZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(kZ))) = e5 + 1
cX:
	e6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = e6
	bn = e6
cW:
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if e7 != 0 {
		o = bh
		ar = bk
		as = bj
		at = bl
		cK = bg
		cL = bi
		j = bm
		cM = bn
		k = e7
		goto p
	}
	k0 = m.G11
	e8 = *(*int32)(unsafe.Add(a, uint32(k0)))
	if 1073741823 < e8 {
		bq = bh
		br = bk
		bs = bj
		bt = bl
		bu = bg
		bv = bi
		bw = bm
		bx = bn
		goto i
	}
	k1 = m.G11
	*(*int32)(unsafe.Add(a, uint32(k1))) = e8 + 1
	bq = bh
	br = bk
	bs = bj
	bt = bl
	bu = bg
	bv = bi
	bw = bm
	bx = bn
	goto i
aS:
	*(*int32)(unsafe.Add(a, uint32(cG))) = eJ + 1
	cH = cG
	goto E
cg:
	kK = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[60])))
	eI = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < eI {
		cH = cF
		goto E
	}
	eJ = eI
	cG = cF
	goto aS
aL:
	cE = *(*int32)(unsafe.Add(a, uint32(l1)))
	eH = *(*int32)(unsafe.Add(a, uint32(cE)))
	if eH < 1073741824 {
		eJ = eH
		cG = cE
		goto aS
	}
	cH = cE
	goto E
aM:
	cD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < eG {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = eG + 1
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cD
	goto aL
aN:
	cC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eF = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < eF {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = eF + 1
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cC
	goto aM
aO:
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	eE = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < eE {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = eE + 1
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cB
	goto aN
aP:
	cA = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	eD = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < eD {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = eD + 1
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cA
	goto aO
aQ:
	cz = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	eC = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < eC {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = eC + 1
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cz
	goto aP
aR:
	cy = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	eB = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < eB {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = eB + 1
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cy
	goto aQ
ch:
	cx = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	eA = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < eA {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = eA + 1
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cx
	goto aR
bD:
	e9 = aq + 5029
	goto bE
bF:
	fa = 0
	goto bG
ar:
	k8 = *(*int32)(unsafe.Add(a, uint32(by)+152))
	fl = m.T0[k8].(func(*base.Module, int32, int32) int32)(m, by, 0)
	a = m.M
	if fl != 0 {
		c = fl
		goto bJ
	}
	fm = 612
	fn = 0
	fo = m.G5
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < fp {
		e = fo
		f = fn
		g = fm
		goto a
	}
	fq = m.G5
	*(*int32)(unsafe.Add(a, uint32(fq))) = fp + 1
	e = fq
	f = fn
	g = fm
	goto a
aT:
	e = c
	f = 0
	g = 639
	goto a
bO:
	fx = m.Env.PyErr_Occurred(m)
	a = m.M
	if fx == 0 {
		goto c5
	}
	lb = m.G15
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	ld = m.Env.PyErr_GivenExceptionMatches(m, fx, lc)
	a = m.M
	if ld == 0 {
		goto aT
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c5:
	fy = Fn7512(m, cO)
	a = m.M
	if fy == 0 {
		goto aT
	}
	q = fy
	goto as
bP:
	cP = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(q)+12))
	fz = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < fz {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = fz + 1
c6:
	fA = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < fA {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = fA + 1
c7:
	fB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fB {
		goto aU
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fC
	if fC != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aU:
	fD = b + 80
	av = cP
	X = cQ
	fE = 4
	goto bQ
j:
	jS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < jS {
		goto aV
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = jT
	if jT != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aV:
	dT = 0
	n6 = Fn7666(m)
	a = m.M
	if n6 == dT {
		goto c8
	}
	ah = c
	ai = K
	aj = 0
	ak = a1
	al = C
	am = dT
	goto d
bS:
	i = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if i == 0 {
		e = c
		f = bz
		g = C
		goto a
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < f0 {
		goto aW
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = f1
	if f1 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aW:
	f2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = f2
	lt = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(i)+4))
	az = *(*int32)(unsafe.Add(a, uint32(lu)+112))
	K = m.T0[az].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if K != 0 {
		goto c9
	}
	cd = lt + 18628
	ce = 0
	a1 = f2
	goto j
da:
	bC = *(*int32)(unsafe.Add(a, uint32(d)+16))
	fU = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < fU {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = fU + 1
db:
	bD = *(*int32)(unsafe.Add(a, uint32(d)+20))
	fV = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < fV {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = fV + 1
dc:
	ax = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ax
	fW = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fW {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = fW + 1
dd:
	ay = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ay
	fX = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fX {
		cW = bC
		cX = ax
		cY = bD
		cZ = ay
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = fX + 1
	cW = bC
	cX = ax
	cY = bD
	cZ = ay
	goto av
au:
	if aw < 5 {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 4
	lm = m.G1
	ln = m.G38
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	lp = m.Env.PyErr_Format(m, lo, lm+88972, b+32)
	a = m.M
	e = c
	f = bz
	g = C
	goto a
bR:
	fR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fR == 4 {
		goto da
	}
	aw = fR
	goto au
de:
	cV = 0
	if aw < cV {
		e = c
		f = cV
		g = C
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aw
	fS = m.G1
	if aw == 1 {
		goto df
	}
	fT = 18628
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fS + fT
	lq = m.G38
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	ls = m.Env.PyErr_Format(m, lr, fS+37992, b+48)
	a = m.M
	e = c
	f = cV
	g = C
	goto a
df:
	fT = 89434
	goto dg
c9:
	lv = m.G1
	L = m.T0[az].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if L == 0 {
		cd = lv + 89434
		ce = 1
		a1 = 0
		goto j
	}
	lw = m.G1
	aA = m.T0[az].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if aA == 0 {
		cd = lw + 18628
		ce = 2
		a1 = L
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aA
	lx = m.G1
	aB = m.T0[az].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if aB == 0 {
		cd = lx + 18628
		ce = 3
		a1 = L
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aB
	f3 = 0
	ly = m.T0[az].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	lz = Fn7665(m, ly, 4)
	a = m.M
	if lz < f3 {
		ah = c
		ai = K
		aj = f3
		ak = L
		al = C
		am = i
		goto d
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < f4 {
		bE = K
		bF = aA
		bG = L
		bH = aB
		goto r
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = f5
	if f5 != 0 {
		bE = K
		bF = aA
		bG = L
		bH = aB
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	bE = K
	bF = aA
	bG = L
	bH = aB
	goto r
bX:
	ge = m.Env.PyErr_Occurred(m)
	a = m.M
	if ge == 0 {
		goto aX
	}
	lC = m.G15
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	lE = m.Env.PyErr_GivenExceptionMatches(m, ge, lD)
	a = m.M
	if lE != 0 {
		goto dh
	}
	gf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = gf
	e = c
	f = gf
	g = 641
	goto a
aX:
	c5 = Fn7512(m, c4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c5
	if c5 != 0 {
		c6 = c5
		goto aA
	}
	e = c
	f = 0
	g = 641
	goto a
dh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aX
bY:
	gi = m.Env.PyErr_Occurred(m)
	a = m.M
	if gi == 0 {
		goto aY
	}
	lH = m.G15
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	lJ = m.Env.PyErr_GivenExceptionMatches(m, gi, lI)
	a = m.M
	if lJ != 0 {
		goto di
	}
	gj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = gj
	e = c
	f = gj
	g = 645
	goto a
aY:
	c8 = Fn7512(m, c7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c8
	if c8 != 0 {
		N = c8
		goto b0
	}
	e = c
	f = 0
	g = 645
	goto a
di:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aY
b1:
	lN = m.Env.PyObject_GetAttr(m, N, gk)
	a = m.M
	n = lN
	goto b2
s:
	e = c
	f = 0
	g = dS
	goto a
dj:
	lZ = m.Env.PyUnicode_Equal(m, n, aF)
	a = m.M
	aG = base.B2i32(lZ != 0)
	goto g
f:
	r = m.Env.PyObject_RichCompare(m, n, aF, int32(2))
	a = m.M
	if r == 0 {
		dS = aE
		goto s
	}
	lU = m.G11
	if r == lU {
		goto aZ
	}
	lV = m.G12
	if r == lV {
		goto aZ
	}
	lW = m.G5
	if r != lW {
		goto dk
	}
aZ:
	lX = m.G11
	da = base.B2i32(r == lX)
dl:
	gp = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gp {
		goto a0
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gq
	if gq != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
a0:
	gr = 0
	if da < gr {
		e = c
		f = gr
		g = aE
		goto a
	}
	aG = da
	goto g
b3:
	c9 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	lR = m.G27
	if c9 == lR {
		goto f
	}
	lS = m.G26
	if c9 != lS {
		goto dm
	}
	if n != aF {
		goto f
	}
	aG = 1
	goto g
dm:
	lT = m.G10
	if c9 != lT {
		goto f
	}
	if n != aF {
		goto dj
	}
	aG = 1
	goto g
dk:
	lY = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	da = lY
	goto dl
h:
	dR = 0
	ah = c
	ai = dR
	aj = dR
	ak = cb
	al = cc
	am = dR
	goto d
b4:
	gu = 0
	gv = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if gv < gu {
		cb = gu
		cc = aE
		goto h
	}
	gw = gv
	goto b5
b6:
	gx = 0
	gy = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if gy < gx {
		cb = gx
		cc = aE
		goto h
	}
	gz = gy
	goto b7
b8:
	gC = m.Env.PyErr_Occurred(m)
	a = m.M
	if gC == 0 {
		goto a1
	}
	me = m.G15
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	mg = m.Env.PyErr_GivenExceptionMatches(m, gC, mf)
	a = m.M
	if mg != 0 {
		goto dn
	}
	gD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = gD
	e = c
	f = gD
	g = 646
	goto a
a1:
	dd = Fn7512(m, dc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dd
	if dd != 0 {
		O = dd
		goto ca
	}
	e = c
	f = 0
	g = 646
	goto a
dn:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a1
cb:
	mk = m.Env.PyObject_GetAttr(m, O, gE)
	a = m.M
	P = mk
	goto cc
cd:
	if gN == 0 {
		goto do
	}
	R = o
F:
	mA = m.G5
	hc = *(*int32)(unsafe.Add(a, uint32(mA)))
	if 1073741823 < hc {
		goto dp
	}
	mB = m.G5
	*(*int32)(unsafe.Add(a, uint32(mB))) = hc + 1
dp:
	mC = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = mC
	hd = 0
	aK = m.G1
	mD = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[62])))
	mE = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[63])))
	mF = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[26])))
	mG = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[64])))
	aL = Fn7494(m, aK+712316, hd, mD, c, mE, mF, mG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aL
	if aL != 0 {
		goto dq
	}
	aM = 0
	dV = c
	dW = R
	an = hd
	dX = aM
	dY = aM
	ao = aM
	dZ = 652
	d0 = aM
	ap = aM
	goto aI
do:
	gO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = gO
	gP = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[26])))
	dh = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[65])))
	mp = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	aI = m.Env.X_PyDict_GetItem_KnownHash(m, mo, dh, mp)
	a = m.M
	if aI == gO {
		goto dr
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gQ {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = gQ + 1
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aI
	Q = aI
dt:
	mt = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[66])))
	mu = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(mu)+72))
	if gU == 0 {
		goto du
	}
	mv = m.T0[gU].(func(*base.Module, int32, int32) int32)(m, Q, gT)
	a = m.M
	s = mv
dv:
	gV = 649
	if s == 0 {
		dS = gV
		goto s
	}
	gW = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gW {
		goto a2
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gX
	if gX != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
a2:
	gY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = gY
	mx = *(*int32)(unsafe.Add(a, uint32(s)+4))
	my = m.G28
	if mx == my {
		goto dw
	}
	aJ = s
	Y = gY
	g3 = b + 84
	g4 = -2147483647
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Y
	mz = Fn7493(m, aJ, g3, g4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = mz
	if Y == 0 {
		goto G
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < g5 {
		goto G
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = g6
	if g6 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
G:
	g7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < g8 {
		goto a3
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = g9
	if g9 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
a3:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bJ != 0 {
		goto dy
	}
	dk = 0
	ah = c
	ai = dk
	aj = g7
	ak = dk
	al = gV
	am = dk
	goto d
dr:
	gR = m.Env.PyErr_Occurred(m)
	a = m.M
	if gR == 0 {
		goto a4
	}
	mq = m.G15
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	ms = m.Env.PyErr_GivenExceptionMatches(m, gR, mr)
	a = m.M
	if ms != 0 {
		goto dz
	}
	gS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = gS
	e = c
	f = gS
	g = 649
	goto a
a4:
	di = Fn7512(m, dh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = di
	if di != 0 {
		Q = di
		goto dt
	}
	e = c
	f = 0
	g = 649
	goto a
dz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a4
du:
	mw = m.Env.PyObject_GetAttr(m, Q, gT)
	a = m.M
	s = mw
	goto dv
dw:
	bI = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bI
	dj = *(*int32)(unsafe.Add(a, uint32(s)+8))
	gZ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < gZ {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = gZ + 1
dA:
	g0 = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < g0 {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = g0 + 1
dB:
	g1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < g1 {
		goto a5
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = g2
	if g2 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
a5:
	aJ = dj
	Y = bI
	g3 = b + 80
	g4 = 2
	goto dx
dy:
	ha = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ha {
		R = bJ
		goto F
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hb
	if hb != 0 {
		R = bJ
		goto F
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	R = bJ
	goto F
dq:
	he = b + 80 | 4
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	bK = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	mH = *(*int32)(unsafe.Add(a, uint32(bK)+92))
	dl = mH
dC:
	S = *(*int32)(unsafe.Add(a, uint32(dl)))
	if S == 0 {
		goto dD
	}
	mI = m.G5
	if S != mI {
		goto dE
	}
dD:
	hf = *(*int32)(unsafe.Add(a, uint32(dl)+4))
	if hf != 0 {
		dl = hf
		goto dC
	}
	dm = 0
	do = dm
	t = dm
	u = dm
dF:
	hi = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[26])))
	dp = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[65])))
	mL = *(*int32)(unsafe.Add(a, uint32(dp)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, mK, dp, mL)
	a = m.M
	if aN == 0 {
		goto dG
	}
	hj = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < hj {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = hj + 1
dH:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aN
	T = aN
dI:
	mP = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[67])))
	mQ = *(*int32)(unsafe.Add(a, uint32(T)+4))
	hm = *(*int32)(unsafe.Add(a, uint32(mQ)+72))
	if hm == 0 {
		goto dJ
	}
	mR = m.T0[hm].(func(*base.Module, int32, int32) int32)(m, T, hl)
	a = m.M
	p = mR
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = p
	if p != 0 {
		goto dL
	}
	dt = 0
a6:
	hE = 0
	F = dt
	G = hE
	H = hE
	I = 657
k:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if b1 == 0 {
		goto H
	}
	iP = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < iP {
		goto H
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = iQ
	if iQ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
H:
	iR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = iR
	if F == iR {
		aS = G
		aT = H
		aU = I
		goto l
	}
	iS = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < iS {
		aS = G
		aT = H
		aU = I
		goto l
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = iT
	if iT != 0 {
		aS = G
		aT = H
		aU = I
		goto l
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	aS = G
	aT = H
	aU = I
l:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if b2 == 0 {
		goto I
	}
	iV = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < iV {
		goto I
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = iW
	if iW != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
I:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if b3 == 0 {
		goto J
	}
	iX = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < iX {
		goto J
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = iY
	if iY != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
J:
	iZ = m.G1
	Fn7499(m, iZ+51174, aU, iZ+2191)
	a = m.M
	Fn7500(m, bK, b+184, b+188, b+180)
	a = m.M
	nn = *(*int32)(unsafe.Add(a, uint32(c)+16))
	no = m.G5
	if nn == no {
		goto e
	}
	i0 = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[26])))
	dE = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[30])))
	nq = *(*int32)(unsafe.Add(a, uint32(dE)+12))
	aV = m.Env.X_PyDict_GetItem_KnownHash(m, np, dE, nq)
	a = m.M
	if aV == 0 {
		goto dM
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < i1 {
		y = aV
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = i1 + 1
	y = aV
a7:
	nu = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[44])))
	nv = *(*int32)(unsafe.Add(a, uint32(y)+4))
	i5 = *(*int32)(unsafe.Add(a, uint32(nv)+72))
	if i5 == 0 {
		goto dN
	}
	nw = m.T0[i5].(func(*base.Module, int32, int32) int32)(m, y, i4)
	a = m.M
	l = nw
dO:
	aW = 670
	if l != 0 {
		goto dP
	}
	dK = 0
	dL = y
	dM = aW
a8:
	dN = dK
	dO = dL
	dP = dM
	dQ = 0
a9:
	jL = *(*int32)(unsafe.Add(a, uint32(bK)+92))
	ca = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = do
	if ca == 0 {
		goto K
	}
	jM = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < jM {
		goto K
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = jN
	if jN != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
K:
	if t == 0 {
		goto L
	}
	jO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < jO {
		goto L
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = jP
	if jP != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
L:
	if u == 0 {
		goto M
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < jQ {
		goto M
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = jR
	if jR != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
M:
	dV = c
	dW = R
	an = dN
	dX = aS
	dY = aT
	ao = dO
	dZ = dP
	d0 = aL
	ap = dQ
	goto aI
dE:
	hg = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hg {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = hg + 1
dQ:
	dn = *(*int32)(unsafe.Add(a, uint32(S)+4))
	hh = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < hh {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(dn))) = hh + 1
dR:
	mJ = m.Env.PyException_GetTraceback(m, S)
	a = m.M
	do = S
	t = dn
	u = mJ
	goto dF
ba:
	iU = 0
	aS = iU
	aT = iU
	aU = 657
	goto l
dG:
	hk = m.Env.PyErr_Occurred(m)
	a = m.M
	if hk == 0 {
		goto dS
	}
	mM = m.G15
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	mO = m.Env.PyErr_GivenExceptionMatches(m, hk, mN)
	a = m.M
	if mO == 0 {
		goto ba
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dS:
	dq = Fn7512(m, dp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dq
	if dq == 0 {
		goto ba
	}
	T = dq
	goto dI
dJ:
	mS = m.Env.PyObject_GetAttr(m, T, hl)
	a = m.M
	p = mS
	goto dK
dT:
	bM = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	mX = *(*int32)(unsafe.Add(a, uint32(bM)+92))
	du = mX
dU:
	V = *(*int32)(unsafe.Add(a, uint32(du)))
	if V == 0 {
		goto dV
	}
	mY = m.G5
	if V != mY {
		goto dW
	}
dV:
	hF = *(*int32)(unsafe.Add(a, uint32(du)+4))
	if hF != 0 {
		du = hF
		goto dU
	}
	dv = 0
	dx = dv
	v = dv
	w = dv
dX:
	m0 = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[68])))
	m2 = m.Env.PyObject_GetOptionalAttr(m, h, m1, b+80)
	a = m.M
	if m2 != 0 {
		goto dY
	}
	hI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < hI {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = hI + 1
dZ:
	x = h
d0:
	m3 = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[69])))
	m5 = m.Env.PyObject_GetOptionalAttr(m, x, m4, b+80)
	a = m.M
	if m5 != 0 {
		goto d1
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hJ {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = hJ + 1
d2:
	Z = x
d3:
	hK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hK {
		goto bb
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hL
	if hL != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bb:
	hM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = hM
	m6 = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[44])))
	hO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m7 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	hP = *(*int32)(unsafe.Add(a, uint32(m7)+76))
	if hP == hM {
		goto d4
	}
	m8 = m.T0[hP].(func(*base.Module, int32, int32, int32) int32)(m, Z, hN, hO)
	a = m.M
	hQ = m8
d5:
	if hQ < 0 {
		goto d6
	}
	hR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = hR
	hS = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[26])))
	dA = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[70])))
	nb = *(*int32)(unsafe.Add(a, uint32(dA)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, na, dA, nb)
	a = m.M
	if aO == hR {
		goto d7
	}
	hT = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < hT {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = hT + 1
d8:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aO
	E = aO
d9:
	nf = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ng = m.G28
	if nf == ng {
		goto ea
	}
	aP = E
	h1 = 0
	h2 = -2147483644
	h3 = he
eb:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h1
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	nh = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = nh
	ni = Fn7493(m, aP, h3, h2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ni
	bR = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bR == 0 {
		goto N
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < h4 {
		goto N
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = h5
	if h5 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	h6 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < h6 {
		goto bc
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = h7
	if h7 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bc:
	h8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = h8
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if h9 == h8 {
		goto bd
	}
	ia = *(*int32)(unsafe.Add(a, uint32(bM)+92))
	bS = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = dx
	ib = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ib
	if bS == ib {
		goto O
	}
	ic = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ic {
		goto O
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = id
	if id != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
O:
	if v == 0 {
		goto P
	}
	ie = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ie {
		goto P
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ig
	if ig != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
P:
	if w == 0 {
		goto Q
	}
	ih = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ih {
		goto Q
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ii
	if ii != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
Q:
	ij = *(*int32)(unsafe.Add(a, uint32(bK)+92))
	bT = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = do
	if bT == 0 {
		goto R
	}
	ik = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < ik {
		goto R
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = il
	if il != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
R:
	if t == 0 {
		goto S
	}
	im = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < im {
		goto S
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = in
	if in != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
S:
	if u == 0 {
		goto T
	}
	io = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < io {
		goto T
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ip
	if ip != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
T:
	ci = c
	cj = R
	a2 = h
	a3 = Z
	j8 = h9
	a4 = aL
	goto ce
dL:
	hn = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < hn {
		goto be
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ho
	if ho != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
be:
	mT = *(*int32)(unsafe.Add(a, uint32(p)+4))
	mU = m.G28
	if mT == mU {
		goto ec
	}
	U = 0
	ht = p
	hu = he
	hv = -2147483646
ed:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = U
	mV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fg
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = mV
	mW = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = D
	if D == 0 {
		dt = U
		goto a6
	}
	hw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hw {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = hw + 1
ee:
	h = m.Env.PyObject_Vectorcall(m, ht, hu, hv, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = h
	if U == 0 {
		goto U
	}
	hx = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hx {
		goto U
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hy
	if hy != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
U:
	hz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hz {
		goto bf
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hA
	if hA != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bf:
	hB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = hB
	ds = *(*int32)(unsafe.Add(a, uint32(b)+184))
	hC = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < hC {
		goto bg
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = hD
	if hD != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	if h != 0 {
		goto dT
	}
	dt = hB
	goto a6
ec:
	bL = *(*int32)(unsafe.Add(a, uint32(p)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(p)+12))
	hp = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < hp {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = hp + 1
ef:
	hq = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < hq {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = hq + 1
eg:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bL
	hr = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < hr {
		goto bh
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = hs
	if hs != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bh:
	U = dr
	ht = bL
	hu = b + 80
	hv = 3
	goto ed
dW:
	hG = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hG {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = hG + 1
eh:
	dw = *(*int32)(unsafe.Add(a, uint32(V)+4))
	hH = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < hH {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = hH + 1
ei:
	mZ = m.Env.PyException_GetTraceback(m, V)
	a = m.M
	dx = V
	v = dw
	w = mZ
	goto dX
V:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bU == 0 {
		goto W
	}
	iq = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < iq {
		goto W
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = ir
	if ir != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
W:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bV == 0 {
		goto X
	}
	is = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < is {
		goto X
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = it
	if it != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
X:
	iu = m.G1
	Fn7499(m, iu+51174, dC, iu+2191)
	a = m.M
	Fn7500(m, bM, b+180, b+188, b+184)
	a = m.M
	iv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < iv {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = iv + 1
ej:
	iw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iw
	nj = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	bW = m.Env.PyObject_VectorcallMethod(m, nk, b+80, int32(-2147483647), iw)
	a = m.M
	ix = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ix {
		goto bi
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = iy
	if iy != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bi:
	if bW != 0 {
		goto ek
	}
	aQ = 666
el:
	iI = *(*int32)(unsafe.Add(a, uint32(bM)+92))
	b0 = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = dx
	if b0 == 0 {
		goto Y
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < iJ {
		goto Y
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = iK
	if iK != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
Y:
	if v == 0 {
		goto Z
	}
	iL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < iL {
		goto Z
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = iM
	if iM != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Z:
	aR = 0
	if w == aR {
		F = aR
		G = h
		H = ab
		I = aQ
		goto k
	}
	iN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < iN {
		F = aR
		G = h
		H = ab
		I = aQ
		goto k
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = iO
	if iO != 0 {
		F = aR
		G = h
		H = ab
		I = aQ
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	F = aR
	G = h
	H = ab
	I = aQ
	goto k
dY:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dy
	if dy != 0 {
		x = dy
		goto d0
	}
	ab = 0
	dC = 661
	goto V
d1:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dz
	if dz != 0 {
		Z = dz
		goto d3
	}
	ab = x
	dC = 662
	goto V
d4:
	m9 = m.Env.PyObject_SetAttr(m, Z, hN, hO)
	a = m.M
	hQ = m9
	goto d5
b:
	ab = Z
	dC = aa
	goto V
bd:
	aa = 664
	goto b
d6:
	bN = 663
	bO = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if bO == 0 {
		aa = bN
		goto b
	}
	hV = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hV {
		aa = bN
		goto b
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = hW
	if hW != 0 {
		aa = bN
		goto b
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
	aa = bN
	goto b
d7:
	hU = m.Env.PyErr_Occurred(m)
	a = m.M
	if hU == 0 {
		goto bj
	}
	nc = m.G15
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	ne = m.Env.PyErr_GivenExceptionMatches(m, hU, nd)
	a = m.M
	if ne != 0 {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	aa = 664
	goto b
bj:
	dB = Fn7512(m, dA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dB
	if dB != 0 {
		E = dB
		goto d9
	}
	goto bd
em:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bj
ea:
	bP = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(E)+8))
	hX = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hX {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = hX + 1
en:
	hY = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < hY {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = hY + 1
eo:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bQ
	hZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hZ {
		goto bk
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = h0
	if h0 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bk:
	aP = bQ
	h1 = bP
	h2 = 5
	h3 = b + 80
	goto eb
ek:
	iz = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < iz {
		goto bl
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = iA
	if iA != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
bl:
	iB = m.Env.PyThreadState_Get(m)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(b)+184))
	bX = *(*int32)(unsafe.Add(a, uint32(b)+180))
	bY = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if bY == 0 {
		goto bm
	}
	nl = *(*int32)(unsafe.Add(a, uint32(bY)+20))
	if nl == ac {
		goto bm
	}
	nm = m.Env.PyException_SetTraceback(m, bY, ac)
	a = m.M
bm:
	bZ = *(*int32)(unsafe.Add(a, uint32(iB)+88))
	*(*int32)(unsafe.Add(a, uint32(iB)+88)) = bY
	if bZ == 0 {
		goto aa
	}
	iC = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < iC {
		goto aa
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = iD
	if iD != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
aa:
	if bX == 0 {
		goto ab
	}
	iE = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < iE {
		goto ab
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = iF
	if iF != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
ab:
	if ac == 0 {
		goto ac
	}
	iG = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < iG {
		goto ac
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = iH
	if iH != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ac:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dD
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dD
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dD
	aQ = 667
	goto el
c:
	dK = af
	dL = 0
	dM = ag
	goto a8
bn:
	af = 0
	ag = 670
	goto c
bo:
	af = 0
	ag = 671
	goto c
e:
	jE = m.Env.PyThreadState_Get(m)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(b)+180))
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if b7 == 0 {
		goto bp
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(b7)+20))
	if n4 == ae {
		goto bp
	}
	n5 = m.Env.PyException_SetTraceback(m, b7, ae)
	a = m.M
bp:
	b8 = *(*int32)(unsafe.Add(a, uint32(jE)+88))
	*(*int32)(unsafe.Add(a, uint32(jE)+88)) = b7
	if b8 == 0 {
		goto ad
	}
	jF = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < jF {
		goto ad
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = jG
	if jG != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
ad:
	if b6 == 0 {
		goto ae
	}
	jH = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < jH {
		goto ae
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = jI
	if jI != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
ae:
	if ae == 0 {
		goto af
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < jJ {
		goto af
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = jK
	if jK != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
af:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = b9
	af = b9
	ag = 672
	goto c
dM:
	i2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i2 == 0 {
		goto ep
	}
	nr = m.G15
	ns = *(*int32)(unsafe.Add(a, uint32(nr)))
	nt = m.Env.PyErr_GivenExceptionMatches(m, i2, ns)
	a = m.M
	if nt == 0 {
		goto bn
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ep:
	i3 = Fn7512(m, dE)
	a = m.M
	if i3 == 0 {
		goto bn
	}
	y = i3
	goto a7
dN:
	nx = m.Env.PyObject_GetAttr(m, y, i4)
	a = m.M
	l = nx
	goto dO
dP:
	i6 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < i6 {
		goto bq
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = i7
	if i7 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bq:
	ny = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[45])))
	nz = m.G5
	if aX != nz {
		goto eq
	}
	nA = m.G5
	if l != nA {
		goto m
	}
	aY = 1
n:
	jb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < jb {
		goto br
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = jc
	if jc != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
br:
	if aY == 0 {
		goto bs
	}
	nK = m.G11
	if j == nK {
		goto bt
	}
	nL = m.G12
	if j == nL {
		goto bt
	}
	nM = m.G5
	if j != nM {
		goto er
	}
bt:
	nN = m.G11
	jf = base.B2i32(j == nN)
es:
	if jf == 0 {
		goto bs
	}
	nO = m.G11
	if k == nO {
		goto bu
	}
	nP = m.G12
	if k == nP {
		goto bu
	}
	nQ = m.G5
	if k != nQ {
		goto et
	}
bu:
	nR = m.G11
	jh = base.B2i32(k == nR)
eu:
	if jh != 0 {
		goto e
	}
bs:
	ji = m.G1
	nS = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[26])))
	dH = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[30])))
	nT = *(*int32)(unsafe.Add(a, uint32(dH)+12))
	aZ = m.Env.X_PyDict_GetItem_KnownHash(m, nS, dH, nT)
	a = m.M
	if aZ == 0 {
		goto ev
	}
	jj = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < jj {
		A = aZ
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = jj + 1
	A = aZ
bv:
	nX = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[73])))
	nY = *(*int32)(unsafe.Add(a, uint32(A)+4))
	jn = *(*int32)(unsafe.Add(a, uint32(nY)+72))
	if jn == 0 {
		goto ew
	}
	nZ = m.T0[jn].(func(*base.Module, int32, int32) int32)(m, A, jm)
	a = m.M
	B = nZ
ex:
	jo = 671
	if B != 0 {
		goto ey
	}
	jp = 0
	dN = jp
	dO = jp
	dP = jo
	dQ = A
	goto a9
ez:
	nJ = m.Env.PyUnicode_Equal(m, l, aX)
	a = m.M
	aY = base.B2i32(nJ != 0)
	goto n
m:
	z = m.Env.PyObject_RichCompare(m, l, aX, int32(2))
	a = m.M
	if z == 0 {
		af = l
		ag = aW
		goto c
	}
	nE = m.G11
	if z == nE {
		goto bw
	}
	nF = m.G12
	if z == nF {
		goto bw
	}
	nG = m.G5
	if z != nG {
		goto eA
	}
bw:
	nH = m.G11
	dG = base.B2i32(z == nH)
eB:
	i8 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < i8 {
		goto bx
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = i9
	if i9 != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bx:
	ja = 0
	if ja <= dG {
		aY = dG
		goto n
	}
	dK = l
	dL = ja
	dM = aW
	goto a8
eq:
	dF = *(*int32)(unsafe.Add(a, uint32(l)+4))
	nB = m.G27
	if dF == nB {
		goto m
	}
	nC = m.G26
	if dF != nC {
		goto eC
	}
	if l != aX {
		goto m
	}
	aY = 1
	goto n
eC:
	nD = m.G10
	if dF != nD {
		goto m
	}
	if l != aX {
		goto ez
	}
	aY = 1
	goto n
eA:
	nI = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	dG = nI
	goto eB
er:
	jd = 0
	je = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if je < jd {
		af = jd
		ag = aW
		goto c
	}
	jf = je
	goto es
et:
	b4 = 0
	jg = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if jg < b4 {
		dN = b4
		dO = b4
		dP = aW
		dQ = b4
		goto a9
	}
	jh = jg
	goto eu
ev:
	jk = m.Env.PyErr_Occurred(m)
	a = m.M
	if jk == 0 {
		goto eD
	}
	nU = m.G15
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	nW = m.Env.PyErr_GivenExceptionMatches(m, jk, nV)
	a = m.M
	if nW == 0 {
		goto bo
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eD:
	jl = Fn7512(m, dH)
	a = m.M
	if jl == 0 {
		goto bo
	}
	A = jl
	goto bv
ew:
	n0 = m.Env.PyObject_GetAttr(m, A, jm)
	a = m.M
	B = n0
	goto ex
ey:
	jq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jq {
		goto by
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = jr
	if jr != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
by:
	n1 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	n2 = m.G28
	if n1 == n2 {
		goto eE
	}
	ad = 0
	a0 = B
	jw = -2147483647
	jx = b + 84
eF:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ad
	n3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n3
	b5 = Fn7493(m, a0, jx, jw)
	a = m.M
	if ad == 0 {
		goto ag
	}
	jy = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < jy {
		goto ag
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = jz
	if jz != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ag:
	jA = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < jA {
		goto bz
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = jB
	if jB != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bz:
	if b5 != 0 {
		goto eG
	}
	af = 0
	ag = jo
	goto c
eE:
	dI = *(*int32)(unsafe.Add(a, uint32(B)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(B)+12))
	js = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < js {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = js + 1
eH:
	jt = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < jt {
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(dI))) = jt + 1
eI:
	ju = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ju {
		goto bA
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = jv
	if jv != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bA:
	ad = dJ
	a0 = dI
	jw = 2
	jx = b + 80
	goto eF
eG:
	jC = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < jC {
		goto e
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = jD
	if jD != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
	goto e
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cd
	n7 = m.G1
	n8 = m.G38
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)))
	oa = m.Env.PyErr_Format(m, n9, n7+37992, b+64)
	a = m.M
	ah = c
	ai = K
	aj = 0
	ak = a1
	al = C
	am = dT
	goto d
}
func Fn8117(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, d, u, e, g, v, w, x, y, h, z, i, A, B, b, C int32
	var j, D, k, E, F, G, H, l, I, J, K, n, o, c, p, q int32
	var r, s, f int32
	var L float64
	_ = x
	t = m.G0
	d = t - 16
	m.G0 = d
	u = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	e = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if e != 0 {
		goto c
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = g + 40323
	v = m.G19
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_Format(m, w, g+48262, d)
	a = m.M
d:
	r = 0
e:
	Fn7909(m, r)
	a = m.M
	s = m.G1
	Fn7925(m, s+62251, 770, s+2114)
	a = m.M
	f = 0
a:
	m.G0 = d + 16
	return f
c:
	y = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[74])))
	z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i = *(*int32)(unsafe.Add(a, uint32(z)+72))
	if i == 0 {
		goto f
	}
	A = m.T0[i].(func(*base.Module, int32, int32) int32)(m, e, h)
	a = m.M
	b = A
g:
	if b == 0 {
		goto d
	}
	C = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[75])))
	D = m.G12
	if b == j {
		c = D
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	E = m.G26
	if k != E {
		goto h
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	G = m.G11
	H = m.G12
	if F&1 != 0 {
		goto i
	}
	l = G
j:
	c = l
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		f = c
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	if q != 0 {
		f = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	f = c
	goto a
f:
	B = m.Env.PyObject_GetAttr(m, e, h)
	a = m.M
	b = B
	goto g
h:
	I = m.G27
	if k != I {
		goto k
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+8))
	J = m.G12
	K = m.G11
	if base.F64_ne(L, float64(0)) != 0 {
		goto l
	}
	n = J
m:
	c = n
	goto b
i:
	l = H
	goto j
k:
	o = m.Env.PyObject_RichCompare(m, b, j, int32(3))
	a = m.M
	if o == 0 {
		r = b
		goto e
	}
	c = o
	goto b
l:
	n = K
	goto m
}
func Fn8794(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bL, km, kn, ko, kp, ea, kq, kr, eb, ec int64
	var ks, b, bc, kt, cS, cT, ed, cU, ee, cV, ef, cW, eg, cX, eh, cY int32
	var ei, cZ, ej, c0, ku, kv, kw, kx, ek, ky, kz, kA, kB, el, kC, kD int32
	var kE, kF, c1, em, kG, kH, c2, en, kI, kJ, eo, kK, kL, kM, kN, c3 int32
	var ep, eq, kO, bM, er, c4, kP, bN, kQ, kR, kS, bO, es, et, c5, eu int32
	var c6, ev, c7, ew, c8, ex, c9, ey, bP, ez, eA, da, eB, kT, eC, kU int32
	var eD, kV, kW, kX, kY, eE, kZ, k0, k1, k2, db, eF, k3, k4, dc, eG int32
	var k5, k6, eH, k7, k8, k9, la, dd, eI, eJ, lb, bQ, eK, bR, f, eL int32
	var de, df, bd, bS, e, dg, eM, bT, eN, lc, eO, eP, be, ld, aG, le int32
	var eQ, eR, eS, lf, lg, lh, bU, eT, eU, bV, eV, eW, bW, eX, eY, bX int32
	var eZ, e0, bY, e1, e2, bZ, e3, e4, b0, e5, e6, e7, li, e8, e9, fa int32
	var fb, fc, fd, d, fe, ff, fg, fh, lj, lk, ll, lm, fi, fj, fk, ln int32
	var fl, b1, lo, lp, lq, lr, aH, fm, b2, fn, fo, ls, lt, lu, lv, fp int32
	var lw, fq, lx, ly, dh, lz, lA, fr, lB, fs, lC, lD, lE, lF, aI, ft int32
	var fu, fv, bf, lG, di, fw, lH, lI, dj, bg, lJ, lK, lL, lM, dk, fx int32
	var lN, fy, dl, lO, lP, bh, lQ, dm, ap, lR, fz, dn, fA, do, fB, lS int32
	var aq, Y, Z, bi, lT, b3, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL int32
	var fM, fN, lU, lV, aa, fO, lW, b4, ar, al, lX, fP, lY, lZ, l4, l5 int32
	var l6, dp, fQ, fR, dq, l7, fS, dr, fT, l8, l9, ds, fU, ma, mb, mc int32
	var fV, fW, fX, md, fY, me, mf, dt, mg, mh, fZ, mi, f0, mj, mk, ml int32
	var mm, aJ, f1, w, f2, f3, bj, mn, du, f4, mo, mp, dv, dw, bk, mq int32
	var mr, ms, mt, dx, f5, s, c, t, x, mu, mv, mw, mx, f6, f7, y int32
	var P, f8, f9, dy, as, ga, my, gb, mz, mA, dz, z, gc, gd, ge, gf int32
	var gg, mB, mC, aK, dA, gh, gi, gj, mD, mE, mF, mG, mH, mI, mJ, mK int32
	var gk, gl, mL, at, bl, gm, gn, b5, gp, b6, mM, mN, mO, mP, aL, gq int32
	var b7, gr, gs, ab, h, gt, mQ, mR, gu, Q, gv, gw, gx, gy, gz, mS int32
	var mT, gA, gB, gC, b8, mU, gD, mV, b9, dB, ca, cb, gE, cc, cd, bm int32
	var bn, gF, gG, gH, gI, dC, gJ, gK, ae, au, af, av, ag, ah, mW, mX int32
	var gL, mY, dD, gM, dE, gN, gO, dF, ce, dG, gP, mZ, m0, m1, aM, gQ int32
	var gR, gS, g, gT, gU, gV, m2, m3, m4, m5, gW, gX, gY, gZ, g0, g1 int32
	var g2, g3, m6, m7, i, g4, g5, am, g6, m8, m9, g7, g8, bo, g9, na int32
	var dH, cf, ha, nb, hb, dI, hc, hd, bp, nc, nd, ne, nf, dJ, he, hf int32
	var ng, nh, ni, bq, hg, cg, hh, dK, hi, dL, hj, hk, hl, dM, dN, dO int32
	var hm, hn, A, ho, hp, hq, nj, ch, br, nk, nl, aN, nm, bs, hr, nn int32
	var no, hs, ht, j, u, ac, hu, hv, hw, hx, hy, hz, hA, np, nq, nr int32
	var ns, hB, hC, hD, hE, hF, hG, nt, dP, ci, hH, nu, nv, nw, hI, aO int32
	var nx, ny, aP, cj, hJ, hK, hL, nz, nA, aQ, hM, hN, hO, ck, hP, hQ int32
	var hR, nB, nC, nD, nE, hS, hT, hU, hV, hW, hX, hY, hZ, an, h0, h1 int32
	var dQ, aw, bt, h2, h3, R, h4, h5, h6, cl, h7, nF, nG, h8, h9, dR int32
	var dS, dT, nH, bu, dU, bv, bw, bx, cm, dV, dW, dX, ia, ib, nI, nJ int32
	var nK, nL, nM, ic, id, ie, ig, ih, ii, ij, by, ik, il, im, cn, in int32
	var io, ip, iq, ir, is, it, ai, dY, dZ, iu, iv, iw, ix, aj, co, cp int32
	var S, iy, ax, nN, nO, ao, nP, iz, nQ, iA, nR, nS, B, iB, iC, iD int32
	var nT, iE, d0, nU, iF, nV, nW, v, iG, d1, nX, iH, iI, nY, nZ, n0 int32
	var n1, n2, n3, n4, n5, n6, n7, n8, cq, n9, d2, cr, iJ, ad, iK, oa int32
	var ob, oc, iL, ay, iM, iN, od, oe, aR, of, og, d3, d4, iO, iP, iQ int32
	var iR, iS, cs, iT, aS, oh, oi, oj, az, iU, ct, iV, iW, iX, iY, iZ int32
	var i0, i1, i2, i3, i4, i5, i6, d5, i7, i8, d6, i9, ja, d7, jb, jc int32
	var jd, aT, cu, cv, ok, ol, cw, je, jf, jg, jh, ji, jj, cx, cy, cz int32
	var d8, bz, d9, T, U, V, W, X, jk, cA, jl, jm, jn, jo, bA, jp int32
	var jq, aA, aB, aC, aD, cB, bB, bC, bD, bE, bF, bG, bH, bI, ak, C int32
	var D, E, F, k, G, l, H, I, n, J, K, L, N, o, p, q int32
	var O, cC, jr, js, cD, jt, ju, cE, jv, jw, jx, jy, jz, jA, jB, jC int32
	var jD, jE, jF, jG, jH, jI, jJ, aU, aV, aW, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, a5, jK, jL, jM, jN, jO, jP, jQ, jR, jS, jT, jU, jV, jW int32
	var jX, jY, jZ, a6, a7, a8, a9, ba, cF, cG, cH, cI, cJ, j0, j1, r int32
	var aE, bb, aF, j2, j3, j4, j5, cK, j6, j7, cL, j8, j9, cM, ka, kb int32
	var cN, kc, kd, cO, ke, kf, cP, kg, kh, cQ, ki, kj, cR, kk, kl, bJ int32
	var bK int32
	var om float64
	_, _, _, _, _, _, _, _ = kS, ld, le, lh, nf, ni, nM, ol
	bL = 0
	ks = m.G0
	b = ks - 224
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bL
	bc = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = kt
	km = *(*int64)(unsafe.Add(a, uint32(bc)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(bc)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(bc)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(bc)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = kp
	if l3 == 0 {
		goto at
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cS < 0 {
		goto s
	}
	if cS == 0 {
		goto at
	}
	switch l2 {
	case 0:
		goto au
	case 1:
		goto av
	case 2:
		goto aw
	case 3:
		goto ax
	case 4:
		goto ay
	case 5:
		goto az
	case 6:
		goto aA
	case 7:
		goto bP
	default:
	}
bQ:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aG + 35717
	le = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto bR
	}
	eQ = aG + 4318
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eQ
	if l2 < 1 {
		goto bT
	}
	eR = 7
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eR
	if l2 < 1 {
		goto bV
	}
	eS = aG + 18628
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eS
	lf = m.G13
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	lh = m.Env.PyErr_Format(m, lg, aG+88888, b)
	a = m.M
j:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bU == 0 {
		goto t
	}
	eT = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < eT {
		goto t
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = eU
	if eU != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
t:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bV == 0 {
		goto u
	}
	eV = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < eV {
		goto u
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = eW
	if eW != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
u:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bW == 0 {
		goto v
	}
	eX = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < eX {
		goto v
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = eY
	if eY != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
v:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if bX == 0 {
		goto w
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < eZ {
		goto w
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = e0
	if e0 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
w:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bY == 0 {
		goto x
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < e1 {
		goto x
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = e2
	if e2 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
x:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bZ == 0 {
		goto y
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < e3 {
		goto y
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = e4
	if e4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
y:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if b0 == 0 {
		goto z
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < e5 {
		goto z
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = e6
	if e6 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
z:
	e7 = m.G1
	Fn8555(m, e7+35704, 902, e7+2168)
	a = m.M
	bJ = b
	bK = 0
k:
	m.G0 = bJ + 224
	return bK
l:
	if aE == 0 {
		goto A
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < j2 {
		goto A
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = j3
	if j3 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
A:
	j4 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < j4 {
		goto aB
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = j5
	if j5 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aB:
	cK = *(*int32)(unsafe.Add(a, uint32(r)+160))
	if cK == 0 {
		goto B
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < j6 {
		goto B
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = j7
	if j7 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
B:
	cL = *(*int32)(unsafe.Add(a, uint32(r)+164))
	if cL == 0 {
		goto C
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < j8 {
		goto C
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = j9
	if j9 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
C:
	cM = *(*int32)(unsafe.Add(a, uint32(r)+168))
	if cM == 0 {
		goto D
	}
	ka = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < ka {
		goto D
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = kb
	if kb != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
D:
	cN = *(*int32)(unsafe.Add(a, uint32(r)+172))
	if cN == 0 {
		goto E
	}
	kc = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < kc {
		goto E
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = kd
	if kd != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
E:
	cO = *(*int32)(unsafe.Add(a, uint32(r)+176))
	if cO == 0 {
		goto F
	}
	ke = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < ke {
		goto F
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = kf
	if kf != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
F:
	cP = *(*int32)(unsafe.Add(a, uint32(r)+180))
	if cP == 0 {
		goto G
	}
	kg = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < kg {
		goto G
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = kh
	if kh != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
G:
	cQ = *(*int32)(unsafe.Add(a, uint32(r)+184))
	if cQ == 0 {
		goto H
	}
	ki = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < ki {
		goto H
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = kj
	if kj != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
H:
	cR = *(*int32)(unsafe.Add(a, uint32(r)+188))
	if cR == 0 {
		bJ = r
		bK = aF
		goto k
	}
	kk = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < kk {
		bJ = r
		bK = aF
		goto k
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = kl
	if kl != 0 {
		bJ = r
		bK = aF
		goto k
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
	bJ = r
	bK = aF
	goto k
aC:
	j0 = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < j0 {
		r = cF
		aE = cG
		bb = cI
		aF = cJ
		goto l
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = j1
	if j1 != 0 {
		r = cF
		aE = cG
		bb = cI
		aF = cJ
		goto l
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
	r = cF
	aE = cG
	bb = cI
	aF = cJ
	goto l
d:
	if a8 == 0 {
		r = a6
		aE = a7
		bb = a9
		aF = ba
		goto l
	}
	cF = a6
	cG = a7
	cH = a8
	cI = a9
	cJ = ba
	goto aC
I:
	if a3 == 0 {
		goto J
	}
	jK = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < jK {
		goto J
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = jL
	if jL != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
J:
	if a2 == 0 {
		goto K
	}
	jM = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < jM {
		goto K
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = jN
	if jN != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
K:
	if a5 == 0 {
		goto L
	}
	jO = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < jO {
		goto L
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = jP
	if jP != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
L:
	if a4 == 0 {
		goto M
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < jQ {
		goto M
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = jR
	if jR != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
M:
	if aW == 0 {
		goto N
	}
	jS = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < jS {
		goto N
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = jT
	if jT != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
N:
	if aY == 0 {
		goto O
	}
	jU = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < jU {
		goto O
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = jV
	if jV != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
O:
	if aV == 0 {
		goto P
	}
	jW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < jW {
		goto P
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = jX
	if jX != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
P:
	if aU == 0 {
		a6 = b
		a7 = aX
		a8 = aZ
		a9 = a0
		ba = a1
		goto d
	}
	jY = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < jY {
		a6 = b
		a7 = aX
		a8 = aZ
		a9 = a0
		ba = a1
		goto d
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = jZ
	if jZ != 0 {
		a6 = b
		a7 = aX
		a8 = aZ
		a9 = a0
		ba = a1
		goto d
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	a6 = b
	a7 = aX
	a8 = aZ
	a9 = a0
	ba = a1
	goto d
a:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if cC == 0 {
		goto Q
	}
	jr = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < jr {
		goto Q
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = js
	if js != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
Q:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if cD == 0 {
		goto R
	}
	jt = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < jt {
		goto R
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = ju
	if ju != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
R:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if cE == 0 {
		goto S
	}
	jv = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < jv {
		goto S
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = jw
	if jw != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
S:
	if q == 0 {
		goto T
	}
	jx = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < jx {
		goto T
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = jy
	if jy != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
T:
	if l == 0 {
		goto U
	}
	jz = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < jz {
		goto U
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = jA
	if jA != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
U:
	if n == 0 {
		goto V
	}
	jB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < jB {
		goto V
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = jC
	if jC != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
V:
	if p == 0 {
		goto W
	}
	jD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < jD {
		goto W
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = jE
	if jE != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
W:
	if o == 0 {
		goto X
	}
	jF = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < jF {
		goto X
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = jG
	if jG != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
X:
	if k == 0 {
		goto Y
	}
	jH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < jH {
		goto Y
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = jI
	if jI != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Y:
	jJ = m.G1
	Fn8555(m, jJ+35704, J, jJ+2168)
	a = m.M
	aU = C
	aV = D
	aW = E
	aX = F
	aY = G
	aZ = H
	a0 = I
	a1 = 0
	a2 = K
	a3 = L
	a4 = N
	a5 = O
	goto I
e:
	ak = 0
	C = ak
	D = ak
	E = ak
	F = f
	k = bB
	G = ak
	l = bC
	H = bD
	I = bE
	n = bF
	J = bG
	K = ak
	L = ak
	N = ak
	o = bH
	p = bI
	q = ak
	O = ak
	goto a
c:
	cB = 0
	bB = aA
	bC = cB
	bD = aB
	bE = aC
	bF = cB
	bG = aD
	bH = cB
	bI = cB
	goto e
aD:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = df
	fe = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < fe {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = fe + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = de
	ff = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < ff {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = ff + 1
bY:
	fg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fg {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fg + 1
bZ:
	fh = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fh {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = fh + 1
b0:
	lj = m.G11
	if f == lj {
		goto aE
	}
	lk = m.G12
	if f == lk {
		goto aE
	}
	ll = m.G5
	if f != ll {
		goto b1
	}
aE:
	lm = m.G11
	fk = base.B2i32(f == lm)
b2:
	if fk == 0 {
		goto b3
	}
	ln = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(ln)+84))
	if fl&268435456 != 0 {
		goto b4
	}
	if fl&134217728 != 0 {
		goto b5
	}
b3:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b1
	lo = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = lp
	lq = m.G38
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	aH = Fn8545(m, lr, b+116, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = aH
	fm = 932
	if aH == b1 {
		aA = b1
		aB = e
		aC = d
		aD = fm
		goto c
	}
	b2 = 0
	Fn8588(m, aH, b2, b2, b2)
	a = m.M
	fn = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fn {
		goto aF
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fo
	if fo != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	aA = b2
	aB = e
	aC = d
	aD = fm
	goto c
aG:
	li = *(*int32)(unsafe.Add(a, uint32(bT)+152))
	e8 = m.T0[li].(func(*base.Module, int32, int32) int32)(m, bT, 0)
	a = m.M
	if e8 != 0 {
		d = e8
		goto aD
	}
	e9 = 902
	fa = 0
	fb = m.G5
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < fc {
		aA = fa
		aB = e
		aC = fb
		aD = e9
		goto c
	}
	fd = m.G5
	*(*int32)(unsafe.Add(a, uint32(fd))) = fc + 1
	aA = fa
	aB = e
	aC = fd
	aD = e9
	goto c
m:
	f = *(*int32)(unsafe.Add(a, uint32(b)+184))
	eL = *(*int32)(unsafe.Add(a, uint32(b)+180))
	de = *(*int32)(unsafe.Add(a, uint32(b)+176))
	df = *(*int32)(unsafe.Add(a, uint32(b)+172))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+168))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+164))
	e = *(*int32)(unsafe.Add(a, uint32(b)+160))
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dg
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dg
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dg
	eM = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[82])))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[83])))
	if eN < 1 {
		goto aG
	}
	lc = *(*int32)(unsafe.Add(a, uint32(bT)+16))
	if lc != 16 {
		goto aG
	}
	eO = m.G1
	eP = eN + -1
	*(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[83]))) = eP
	be = *(*int32)(unsafe.Add(a, uint32(eO+827732+eP<<2)+3156))
	ea = 0
	*(*int64)(unsafe.Add(a, uint32(be)+8)) = ea
	*(*int64)(unsafe.Add(a, uint32(be))) = ea
	ld = m.Env.PyObject_Init(m, be, bT)
	a = m.M
	m.Env.PyObject_GC_Track(m, be)
	a = m.M
	d = be
	goto aD
at:
	switch l2 + -1 {
	case 0:
		eA = 0
		goto aH
	case 1:
		goto aI
	case 2:
		goto aJ
	case 3:
		goto aK
	case 4:
		goto aL
	case 5:
		goto aM
	case 6:
		goto b6
	default:
		goto bQ
	}
s:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bO == 0 {
		goto j
	}
	es = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < es {
		goto j
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = et
	if et != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
	goto j
au:
	c0 = 0
	ku = m.G1
	kv = Fn8685(m, l3, l1+l2<<2, b+112, c0, b+160, l2, cS, ku+35717, c0)
	a = m.M
	if kv < c0 {
		goto s
	}
	kw = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if kw != 0 {
		goto b7
	}
	kx = m.G12
	ek = *(*int32)(unsafe.Add(a, uint32(kx)))
	if 1073741823 < ek {
		goto b8
	}
	ky = m.G12
	*(*int32)(unsafe.Add(a, uint32(ky))) = ek + 1
b8:
	kz = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = kz
b7:
	kA = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if kA != 0 {
		goto b9
	}
	kB = m.G12
	el = *(*int32)(unsafe.Add(a, uint32(kB)))
	if 1073741823 < el {
		goto ca
	}
	kC = m.G12
	*(*int32)(unsafe.Add(a, uint32(kC))) = el + 1
ca:
	kD = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = kD
b9:
	kE = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if kE != 0 {
		goto cb
	}
	kF = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[84])))
	em = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < em {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = em + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c1
cb:
	kG = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if kG != 0 {
		goto cd
	}
	kH = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[85])))
	en = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < en {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = en + 1
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c2
cd:
	kI = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if kI != 0 {
		goto cf
	}
	kJ = m.G5
	eo = *(*int32)(unsafe.Add(a, uint32(kJ)))
	if 1073741823 < eo {
		goto cg
	}
	kK = m.G5
	*(*int32)(unsafe.Add(a, uint32(kK))) = eo + 1
cg:
	kL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = kL
cf:
	kM = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if kM != 0 {
		goto ch
	}
	kN = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[86])))
	ep = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < ep {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = ep + 1
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = c3
ch:
	eq = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if eq != 0 {
		c4 = eq
		goto cj
	}
	kO = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[87])))
	er = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < er {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = er + 1
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bM
	c4 = bM
cj:
	if l2 != 0 {
		bR = c4
		goto m
	}
	kP = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if kP != 0 {
		bR = c4
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	bN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bN + 35717
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bN + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bN + 89434
	kQ = m.G13
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	kS = m.Env.PyErr_Format(m, kR, bN+88888, b+80)
	a = m.M
	goto s
av:
	cZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	ej = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < ej {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = ej + 1
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cZ
	goto au
aw:
	cY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < ei {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = ei + 1
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cY
	goto av
ax:
	cX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < eh {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = eh + 1
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cX
	goto aw
ay:
	cW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	eg = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < eg {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = eg + 1
co:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cW
	goto ax
az:
	cV = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ef = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < ef {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = ef + 1
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cV
	goto ay
aA:
	cU = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ee = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < ee {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = ee + 1
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cU
	goto az
bP:
	cT = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ed = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < ed {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = ed + 1
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cT
	goto aA
aH:
	da = *(*int32)(unsafe.Add(a, uint32(l1)))
	eB = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < eB {
		eC = eA
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = eB + 1
	kT = *(*int32)(unsafe.Add(a, uint32(b)+164))
	eC = kT
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = da
	if eC != 0 {
		goto ct
	}
	kU = m.G12
	eD = *(*int32)(unsafe.Add(a, uint32(kU)))
	if 1073741823 < eD {
		goto cu
	}
	kV = m.G12
	*(*int32)(unsafe.Add(a, uint32(kV))) = eD + 1
cu:
	kW = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = kW
ct:
	kX = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if kX != 0 {
		goto cv
	}
	kY = m.G12
	eE = *(*int32)(unsafe.Add(a, uint32(kY)))
	if 1073741823 < eE {
		goto cw
	}
	kZ = m.G12
	*(*int32)(unsafe.Add(a, uint32(kZ))) = eE + 1
cw:
	k0 = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = k0
cv:
	k1 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if k1 != 0 {
		goto cx
	}
	k2 = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[84])))
	eF = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < eF {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = eF + 1
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = db
cx:
	k3 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if k3 != 0 {
		goto cz
	}
	k4 = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[85])))
	eG = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < eG {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = eG + 1
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dc
cz:
	k5 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if k5 != 0 {
		goto cB
	}
	k6 = m.G5
	eH = *(*int32)(unsafe.Add(a, uint32(k6)))
	if 1073741823 < eH {
		goto cC
	}
	k7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(k7))) = eH + 1
cC:
	k8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = k8
cB:
	k9 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if k9 != 0 {
		goto cD
	}
	la = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[86])))
	eI = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < eI {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = eI + 1
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dd
cD:
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if eJ != 0 {
		bR = eJ
		goto m
	}
	lb = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[87])))
	eK = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < eK {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = eK + 1
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bQ
	bR = bQ
	goto m
aI:
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < ez {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = ez + 1
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bP
	eA = bP
	goto aH
aJ:
	c9 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ey = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < ey {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = ey + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c9
	goto aI
aK:
	c8 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ex = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < ex {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = ex + 1
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c8
	goto aJ
aL:
	c7 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ew = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < ew {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = ew + 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c7
	goto aK
aM:
	c6 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ev = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < ev {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = ev + 1
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = c6
	goto aL
b6:
	c5 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	eu = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < eu {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = eu + 1
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = c5
	goto aM
bR:
	eQ = aG + 5029
	goto bS
bT:
	eR = 1
	goto bU
bV:
	eS = aG + 89434
	goto bW
b1:
	fi = 0
	fj = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if fi <= fj {
		fk = fj
		goto b2
	}
	aA = fi
	aB = e
	aC = d
	aD = 931
	goto c
b:
	jk = *(*int32)(unsafe.Add(a, uint32(bh)+92))
	cA = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = aq
	if cA == 0 {
		goto Z
	}
	jl = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < jl {
		goto Z
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = jm
	if jm != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
Z:
	if Y == 0 {
		goto aa
	}
	jn = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < jn {
		goto aa
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = jo
	if jo != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aa:
	bA = 0
	if Z == bA {
		bB = bA
		bC = T
		bD = e
		bE = d
		bF = U
		bG = V
		bH = W
		bI = X
		goto e
	}
	jp = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < jp {
		bB = bA
		bC = T
		bD = e
		bE = d
		bF = U
		bG = V
		bH = W
		bI = X
		goto e
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = jq
	if jq != 0 {
		bB = bA
		bC = T
		bD = e
		bE = d
		bF = U
		bG = V
		bH = W
		bI = X
		goto e
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	bB = bA
	bC = T
	bD = e
	bE = d
	bF = U
	bG = V
	bH = W
	bI = X
	goto e
f:
	d9 = 0
	T = aa
	U = d9
	V = bz
	W = d9
	X = d9
	goto b
n:
	d8 = 0
	T = d8
	U = d8
	V = cy
	W = cz
	X = d8
	goto b
aN:
	if iy != 0 {
		goto cM
	}
	ax = 948
	nN = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[88])))
	ao = Fn8538(m, nO)
	a = m.M
	if ao == 0 {
		bz = ax
		goto f
	}
	nP = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[89])))
	nQ = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	iA = *(*int32)(unsafe.Add(a, uint32(nQ)+72))
	if iA == 0 {
		goto cN
	}
	nR = m.T0[iA].(func(*base.Module, int32, int32) int32)(m, ao, iz)
	a = m.M
	B = nR
cO:
	if B != 0 {
		goto cP
	}
	iB = 0
	T = aa
	U = ao
	V = ax
	W = iB
	X = iB
	goto b
o:
	S = 0
	C = S
	D = S
	E = S
	F = s
	k = co
	G = S
	l = S
	H = c
	I = d
	n = S
	J = cp
	K = t
	L = x
	N = S
	o = S
	p = S
	q = S
	O = S
	goto a
aO:
	if f8 != 0 {
		goto cQ
	}
	f9 = 0
	dy = m.Env.PyList_New(m, f9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dy
	if dy != 0 {
		goto cR
	}
	co = f9
	cp = 961
	goto o
cS:
	P = 0
	C = P
	D = P
	E = P
	F = bj
	k = dw
	G = P
	l = P
	H = b3
	I = d
	n = P
	J = 957
	K = P
	L = dv
	N = P
	o = P
	p = P
	q = P
	O = P
	goto a
cT:
	y = 0
	C = y
	D = y
	E = y
	F = bf
	k = y
	G = y
	l = y
	H = e
	I = d
	n = y
	J = 937
	K = y
	L = dj
	N = y
	o = y
	p = y
	q = y
	O = y
	goto a
aP:
	*(*int32)(unsafe.Add(a, uint32(f5))) = 0
	mu = m.G11
	if c == mu {
		goto aQ
	}
	mv = m.G12
	if c == mv {
		goto aQ
	}
	mw = m.G5
	if c != mw {
		goto cU
	}
aQ:
	mx = m.G11
	f8 = base.B2i32(c == mx)
	goto aO
aR:
	lN = m.G5
	if e != lN {
		goto cV
	}
	fy = 0
	dl = m.Env.PyList_New(m, fy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dl
	lO = m.G5
	if dl != 0 {
		goto cW
	}
	aA = fy
	aB = lO
	aC = d
	aD = 940
	goto c
cX:
	fx = e + 4
	goto aR
p:
	lG = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[90])))
	fw = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < fw {
		dj = di
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(di))) = fw + 1
	lH = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[90])))
	dj = lI
cY:
	bg = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[91])))
	lK = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[92])))
	lL = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[93])))
	lM = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[94])))
	dk = Fn8537(m, bg+727652, lJ, d, lK, lL, lM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dk
	if dk == 0 {
		goto cT
	}
	f5 = b + 220
	s = bf
	c = e
	t = dk
	x = dj
	goto aP
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	fp = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = lw
	fq = b + 116
	lx = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[96])))
	ly = m.G10
	dh = *(*int32)(unsafe.Add(a, uint32(ly)+4))
	if lx != dh {
		goto c0
	}
	fr = 24
c1:
	lB = m.G10
	fs = *(*int32)(unsafe.Add(a, uint32(lB+fr)))
	if fs == 0 {
		goto aS
	}
	lC = m.G10
	lD = m.T0[fs].(func(*base.Module, int32, int32, int32, int32) int32)(m, lC, fq, -2147483646, 0)
	a = m.M
	aI = lD
c2:
	ft = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ft
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = aI
	if aI != 0 {
		goto c3
	}
	aA = ft
	aB = e
	aC = d
	aD = 935
	goto c
b4:
	lu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(lu)+87)))
	if lv&16 == 0 {
		goto cX
	}
	bf = f
	goto p
b5:
	ls = *(*int32)(unsafe.Add(a, uint32(e)+4))
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(ls)+87)))
	if lt&16 != 0 {
		goto cZ
	}
	fx = e + 4
	goto aR
aS:
	lE = m.G10
	lF = m.Env.PyObject_VectorcallDict(m, lE, fq, int32(-2147483646), int32(0))
	a = m.M
	aI = lF
	goto c2
c0:
	lz = int32(*(*uint8)(unsafe.Add(a, uint32(dh)+85)))
	if lz&8 == 0 {
		goto aS
	}
	lA = *(*int32)(unsafe.Add(a, uint32(dh)+28))
	fr = lA
	goto c1
c3:
	fu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fu {
		bf = aI
		goto p
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fv
	if fv != 0 {
		bf = aI
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	bf = aI
	goto p
cV:
	bh = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	lQ = *(*int32)(unsafe.Add(a, uint32(bh)+92))
	dm = lQ
c4:
	ap = *(*int32)(unsafe.Add(a, uint32(dm)))
	if ap == 0 {
		goto c5
	}
	lR = m.G5
	if ap != lR {
		goto c6
	}
c5:
	fz = *(*int32)(unsafe.Add(a, uint32(dm)+4))
	if fz != 0 {
		dm = fz
		goto c4
	}
	dn = 0
	aq = dn
	Y = dn
	Z = dn
c7:
	bi = m.Env.PyMemoryView_FromObject(m, e)
	a = m.M
	if bi == 0 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bi
	lT = m.G32
	b3 = Fn8545(m, lT, b+116, -2147483647)
	a = m.M
	fC = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fC {
		goto aU
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fD
	if fD != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
aU:
	fE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fE
	if b3 == fE {
		goto aT
	}
	fF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fF {
		goto aV
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fG
	if fG != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aV:
	fH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = fH
	if Y == fH {
		goto ab
	}
	fI = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fI {
		goto ab
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fJ
	if fJ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ab:
	if aq == 0 {
		goto ac
	}
	fK = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fK {
		goto ac
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fL
	if fL != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ac:
	if Z == 0 {
		goto ad
	}
	fM = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fM {
		goto ad
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fN
	if fN != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ad:
	lU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(lU)+87)))
	if lV&16 != 0 {
		goto c8
	}
	bj = f
ae:
	mn = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[97])))
	f4 = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < f4 {
		dv = du
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = f4 + 1
	mo = m.G1
	mp = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[97])))
	dv = mp
c9:
	dw = 0
	bk = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[91])))
	mr = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[92])))
	ms = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[93])))
	mt = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[98])))
	dx = Fn8537(m, bk+727668, mq, dw, mr, ms, mt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dx
	if dx == dw {
		goto cS
	}
	f5 = b + 216
	s = bj
	c = b3
	t = dx
	x = dv
	goto aP
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	lP = m.G5
	cF = b
	cG = f
	cH = lP
	cI = d
	cJ = dl
	goto aC
c6:
	fA = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fA {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = fA + 1
da:
	do = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < fB {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = fB + 1
db:
	lS = m.Env.PyException_GetTraceback(m, ap)
	a = m.M
	aq = ap
	Y = do
	Z = lS
	goto c7
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	fX = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = md
	fY = b + 116
	me = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[96])))
	mf = m.G32
	dt = *(*int32)(unsafe.Add(a, uint32(mf)+4))
	if me != dt {
		goto dc
	}
	fZ = 24
dd:
	mi = m.G32
	f0 = *(*int32)(unsafe.Add(a, uint32(mi+fZ)))
	if f0 == 0 {
		goto aW
	}
	mj = m.G32
	mk = m.T0[f0].(func(*base.Module, int32, int32, int32, int32) int32)(m, mj, fY, -2147483646, 0)
	a = m.M
	aJ = mk
de:
	f1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = f1
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aJ
	if aJ != 0 {
		goto df
	}
	w = 0
	C = w
	D = w
	E = w
	F = f
	k = f1
	G = w
	l = w
	H = b3
	I = d
	n = w
	J = 955
	K = w
	L = w
	N = w
	o = w
	p = w
	q = w
	O = w
	goto a
aT:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aa
	fO = *(*int32)(unsafe.Add(a, uint32(bh)+88))
	lW = m.G13
	b4 = 945
	if fO == aa {
		bz = b4
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(fO)+4))
	al = *(*int32)(unsafe.Add(a, uint32(lW)))
	if ar == al {
		goto af
	}
	lX = *(*int32)(unsafe.Add(a, uint32(al)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(lX)+84))
	if fP&67108864 == 0 {
		goto dg
	}
	lY = Fn8702(m, ar, al)
	a = m.M
	ds = lY
aX:
	if ds == 0 {
		bz = b4
		goto f
	}
af:
	fU = m.G1
	Fn8555(m, fU+35704, 945, fU+2168)
	a = m.M
	Fn8696(m, bh, b+220, b+212, b+216)
	a = m.M
	ma = m.G11
	if e == ma {
		goto dh
	}
	mb = m.G12
	if e != mb {
		goto di
	}
dh:
	mc = m.G11
	iy = base.B2i32(e == mc)
	goto aN
dg:
	lZ = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	l4 = *(*int32)(unsafe.Add(a, uint32(lZ)+84))
	if -1 < l4 {
		goto q
	}
	if -1 < fP {
		goto q
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(ar)+84))
	if l5&1073741824 == 0 {
		goto q
	}
	l6 = int32(*(*uint8)(unsafe.Add(a, uint32(al)+87)))
	if l6&64 == 0 {
		goto q
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ar)+172))
	if dp == 0 {
		goto dj
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(dp)+8))
	if fQ < 1 {
		bz = b4
		goto f
	}
	fR = fQ
	dq = dp + 16
dk:
	l7 = *(*int32)(unsafe.Add(a, uint32(dq)))
	if l7 == al {
		goto af
	}
	fS = fR + -1
	if fS == 0 {
		bz = b4
		goto f
	}
	fR = fS
	dq = dq + 4
	goto dk
q:
	l9 = m.Env.PyErr_GivenExceptionMatches(m, ar, al)
	a = m.M
	ds = l9
	goto aX
dj:
	dr = ar
dl:
	if dr == 0 {
		goto dm
	}
	fT = *(*int32)(unsafe.Add(a, uint32(dr)+128))
	if fT != al {
		dr = fT
		goto dl
	}
	goto af
dm:
	l8 = m.G18
	ds = base.B2i32(al == l8)
	goto aX
di:
	fV = 0
	fW = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if fV <= fW {
		iy = fW
		goto aN
	}
	cy = 947
	cz = fV
	goto n
aW:
	ml = m.G32
	mm = m.Env.PyObject_VectorcallDict(m, ml, fY, int32(-2147483646), int32(0))
	a = m.M
	aJ = mm
	goto de
dc:
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(dt)+85)))
	if mg&8 == 0 {
		goto aW
	}
	mh = *(*int32)(unsafe.Add(a, uint32(dt)+28))
	fZ = mh
	goto dd
df:
	f2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < f2 {
		bj = aJ
		goto ae
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = f3
	if f3 != 0 {
		bj = aJ
		goto ae
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	bj = aJ
	goto ae
cU:
	f6 = 0
	f7 = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if f6 <= f7 {
		f8 = f7
		goto aO
	}
	co = f6
	cp = 960
	goto o
cQ:
	ga = 0
	my = m.G5
	if eL == my {
		ab = ga
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	gb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gb {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gb + 1
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = s
	mz = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	dz = 0
	z = m.Env.PyObject_VectorcallMethod(m, mA, b+112, int32(-2147483646), dz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = z
	gc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gc {
		goto aZ
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gd
	if gd != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aZ:
	ge = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ge
	gf = 967
	if z == ge {
		co = dz
		cp = gf
		goto o
	}
	gg = *(*int32)(unsafe.Add(a, uint32(z)+4))
	mB = m.G26
	mC = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[87])))
	if gg != mB {
		goto do
	}
	dA = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if dA&1 == 0 {
		goto dp
	}
	gh = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gh {
		bl = aK
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = gh + 1
	bl = aK
a0:
	gm = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gm {
		goto a1
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = gn
	if gn != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
a1:
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = b5
	gp = Fn8748(m, eL, bl)
	a = m.M
	if b5 <= gp {
		goto dq
	}
	dY = b5
	dZ = 968
a2:
	iu = dY
	iv = dZ
	iw = 0
	ix = bl
dr:
	aj = 0
	C = aj
	D = aj
	E = aj
	F = s
	k = iu
	G = aj
	l = aj
	H = c
	I = d
	n = aj
	J = iv
	K = t
	L = x
	N = aj
	o = iw
	p = aj
	q = aj
	O = ix
	goto a
cR:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = as
	aU = as
	aV = as
	aW = as
	aX = s
	aY = as
	aZ = c
	a0 = d
	a1 = dy
	a2 = t
	a3 = x
	a4 = as
	a5 = as
	goto I
aY:
	h = m.Env.PyList_New(m, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = h
	if h != 0 {
		goto ds
	}
	iu = 0
	iv = 971
	iw = ga
	ix = ab
	goto dr
g:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = at
	if at == 0 {
		co = dz
		cp = gf
		goto o
	}
	bl = at
	goto a0
dt:
	gk = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if gi != 0 {
		goto du
	}
	gl = gk
dv:
	mL = m.Env.PyLong_FromLong(m, gl+1)
	a = m.M
	at = mL
	goto g
do:
	mI = m.G27
	if gg != mI {
		goto dw
	}
	om = *(*float64)(unsafe.Add(a, uint32(z)+8))
	mJ = m.Env.PyFloat_FromDouble(m, base.F64_add(om, float64(1)))
	a = m.M
	at = mJ
	goto g
dp:
	gi = dA & 2
	gj = int32(uint32(dA) >> 3)
	if gj == 1 {
		goto dt
	}
	if gj != 2 {
		goto dx
	}
	kq = int64(*(*uint32)(unsafe.Add(a, uint32(z)+16)))
	kr = int64(*(*uint32)(unsafe.Add(a, uint32(z)+12)))
	eb = kq<<30 | kr
	if gi != 0 {
		goto dy
	}
	ec = eb
dz:
	mD = m.Env.PyLong_FromLongLong(m, ec+1)
	a = m.M
	at = mD
	goto g
dx:
	mE = m.G26
	mF = *(*int32)(unsafe.Add(a, uint32(mE)+48))
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	mH = m.T0[mG].(func(*base.Module, int32, int32) int32)(m, aK, z)
	a = m.M
	at = mH
	goto g
dy:
	ec = 0 - eb
	goto dz
dw:
	mK = m.Env.PyNumber_Add(m, aK, z)
	a = m.M
	at = mK
	goto g
du:
	gl = 0 - gk
	goto dv
dq:
	if gp == 0 {
		ab = bl
		goto aY
	}
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b6
	mM = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = mN
	mO = m.G38
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	aL = Fn8545(m, mP, b+116, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aL
	gq = 969
	if aL == b6 {
		dY = b6
		dZ = gq
		goto a2
	}
	b7 = 0
	Fn8588(m, aL, b7, b7, b7)
	a = m.M
	gr = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gr {
		goto a3
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = gs
	if gs != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	dY = b7
	dZ = gq
	goto a2
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = c
	gt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gt {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gt + 1
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = s
	mQ = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	gu = 0
	Q = m.Env.PyObject_VectorcallMethod(m, mR, b+112, int32(-2147483646), gu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = Q
	gv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gv {
		goto a4
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gw
	if gw != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a4:
	gx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = gx
	gy = 972
	if Q == gx {
		goto ag
	}
	gz = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	mS = m.G20
	if gz == mS {
		goto dB
	}
	mT = m.G21
	if gz != mT {
		goto dC
	}
dB:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = Q
	gA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if gA <= 1073741823 {
		goto dD
	}
	cc = Q
	cd = 0
	bm = 0
ah:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bn
	gF = m.G5
	gG = m.G12
	gH = m.G11
	gI = base.B2i32(bS == gH)
	dC = base.B2i32(bd == gH)
	gJ = dC | (base.B2i32(bd == gG) | base.B2i32(bd == gF))
	gK = b + 116
	ae = cc
	au = bn
	af = bn
	av = cd
	ag = bn
	ah = bn
dE:
	if bm != 0 {
		goto dF
	}
	mW = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	mX = m.G20
	gL = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if mW != mX {
		goto dG
	}
	if gL <= av {
		goto r
	}
	mY = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	dD = *(*int32)(unsafe.Add(a, uint32(mY+av<<2)))
	gM = *(*int32)(unsafe.Add(a, uint32(dD)))
	if gM < 1073741824 {
		gO = gM
		dF = dD
		goto a5
	}
	ce = dD
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ce
	g = ce
	gT = av + 1
dH:
	if au == 0 {
		goto ai
	}
	gU = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gU {
		goto ai
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gV
	if gV != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	m2 = m.G11
	if g == m2 {
		goto a7
	}
	m3 = m.G12
	if g == m3 {
		goto a7
	}
	m4 = m.G5
	if g != m4 {
		goto dI
	}
a7:
	m5 = m.G11
	gY = base.B2i32(g == m5)
dJ:
	if gY != 0 {
		goto a8
	}
	if gJ != 0 {
		g1 = dC
		goto dK
	}
	gZ = 0
	g0 = m.Env.PyObject_IsTrue(m, bd)
	a = m.M
	if g0 < gZ {
		g2 = gZ
		goto a9
	}
	g1 = g0
dK:
	if g1 != 0 {
		goto a8
	}
	dR = ag
	dS = af
	dT = ah
ba:
	nH = *(*int32)(unsafe.Add(a, uint32(b)+216))
	ae = nH
	au = g
	af = dS
	av = gT
	ag = dR
	ah = dT
	goto dE
ag:
	ai = 0
	C = ai
	D = ai
	E = ai
	F = s
	k = gu
	G = ai
	l = ai
	H = c
	I = d
	n = ai
	J = gy
	K = t
	L = x
	N = h
	o = ai
	p = ai
	q = ai
	O = ab
	goto a
bb:
	if 1073741823 < dB {
		cc = b9
		cd = ca
		bm = cb
		goto ah
	}
	gE = dB + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gE
	if gE != 0 {
		cc = b9
		cd = ca
		bm = cb
		goto ah
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	cc = b9
	cd = ca
	bm = cb
	goto ah
dC:
	b8 = m.Env.PyObject_GetIter(m, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = b8
	if b8 == 0 {
		goto ag
	}
	mU = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	gD = *(*int32)(unsafe.Add(a, uint32(mU)+112))
	if gD == 0 {
		goto ag
	}
	mV = *(*int32)(unsafe.Add(a, uint32(Q)))
	b9 = b8
	dB = mV
	ca = -1
	cb = gD
	goto bb
dD:
	gB = gA + 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gB
	gC = 0
	b9 = Q
	dB = gB
	ca = gC
	cb = gC
	goto bb
bc:
	C = ah
	D = ag
	E = g
	F = s
	k = in
	G = af
	l = io
	H = c
	I = d
	n = ip
	J = iq
	K = t
	L = x
	N = h
	o = ir
	p = is
	q = it
	O = ab
	goto a
bd:
	cn = 0
	in = ik
	io = cn
	ip = cn
	iq = il
	ir = im
	is = cn
	it = cn
	goto bc
h:
	ik = by
	il = 974
	im = 0
	goto bd
be:
	ij = 0
	in = ie
	io = ij
	ip = ij
	iq = ig
	ir = ih
	is = ii
	it = id
	goto bc
aj:
	ia = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ia {
		goto bf
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ib
	if ib != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bf:
	nI = Fn8717(m)
	a = m.M
	if nI != 0 {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dX
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dV
	nJ = m.G1
	nK = m.G38
	nL = *(*int32)(unsafe.Add(a, uint32(nK)))
	nM = m.Env.PyErr_Format(m, nL, nJ+37992, b+64)
	a = m.M
dL:
	ic = 0
	id = dW
	ie = 0
	ig = 974
	ih = ic
	ii = ic
	goto be
i:
	cm = 0
	C = j
	D = u
	E = g
	F = s
	k = bv
	G = ac
	l = cm
	H = c
	I = d
	n = cm
	J = bw
	K = t
	L = x
	N = h
	o = bx
	p = cm
	q = cm
	O = ab
	goto a
ak:
	bv = dU
	bw = dP
	bx = 0
	goto i
dM:
	bu = 0
	C = aw
	D = u
	E = g
	F = s
	k = dQ
	G = an
	l = bu
	H = c
	I = d
	n = bu
	J = 980
	K = t
	L = x
	N = h
	o = bu
	p = bu
	q = bu
	O = ab
	goto a
r:
	gQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gQ {
		goto bg
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gR
	if gR != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	gS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gS {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = gS + 1
dN:
	aU = ah
	aV = ag
	aW = au
	aX = s
	aY = af
	aZ = c
	a0 = d
	a1 = h
	a2 = t
	a3 = x
	a4 = h
	a5 = ab
	goto I
dF:
	dG = m.T0[bm].(func(*base.Module, int32) int32)(m, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dG
	if dG != 0 {
		g = dG
		gT = av
		goto dH
	}
	gP = m.Env.PyErr_Occurred(m)
	a = m.M
	if gP == 0 {
		goto r
	}
	mZ = m.G37
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	m1 = Fn8577(m, gP, m0)
	a = m.M
	if m1 != 0 {
		goto dO
	}
	aM = 0
	C = ah
	D = ag
	E = au
	F = s
	k = aM
	G = af
	l = aM
	H = c
	I = d
	n = aM
	J = gy
	K = t
	L = x
	N = h
	o = aM
	p = aM
	q = aM
	O = ab
	goto a
a5:
	*(*int32)(unsafe.Add(a, uint32(dF))) = gO + 1
	ce = dF
	goto a6
dG:
	if gL <= av {
		goto r
	}
	dE = *(*int32)(unsafe.Add(a, uint32(ae+av<<2+16)))
	gN = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < gN {
		ce = dE
		goto a6
	}
	gO = gN
	dF = dE
	goto a5
dO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
bh:
	goto dM
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = g
	g3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < g3 {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = g3 + 1
dP:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = x
	m6 = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = g
	i = m.Env.PyObject_VectorcallMethod(m, m7, b+112, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = i
	g4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < g4 {
		goto bi
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = g5
	if g5 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bi:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = am
	if i == am {
		by = am
		goto h
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m8 = m.G21
	if g6 == m8 {
		goto dQ
	}
	m9 = m.G20
	if g6 != m9 {
		goto dR
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if g7 != 3 {
		bp = g7
		goto bj
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(g8)))
	g9 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < g9 {
		dH = g8
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = g9 + 1
	na = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dH = na
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bo
	cf = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	ha = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < ha {
		hb = dH
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = ha + 1
	nb = *(*int32)(unsafe.Add(a, uint32(i)+12))
	hb = nb
dT:
	dI = *(*int32)(unsafe.Add(a, uint32(hb)+8))
	hc = *(*int32)(unsafe.Add(a, uint32(dI)))
	if hc <= 1073741823 {
		dL = dI
		hj = cf
		hk = bo
		hl = hc
		goto bk
	}
	dM = dI
	dN = cf
	dO = bo
bl:
	hm = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hm {
		goto bm
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hn
	if hn != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	j = dM
	u = dN
	ac = dO
al:
	if af == 0 {
		goto am
	}
	hu = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hu {
		goto am
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = hv
	if hv != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
am:
	hw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = hw
	if ag == hw {
		goto an
	}
	hx = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hx {
		goto an
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = hy
	if hy != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
an:
	if ah == 0 {
		goto ao
	}
	hz = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < hz {
		goto ao
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = hA
	if hA != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ao:
	np = m.G11
	if u == np {
		goto bn
	}
	nq = m.G12
	if u == nq {
		goto bn
	}
	nr = m.G5
	if u != nr {
		goto dU
	}
bn:
	ns = m.G11
	hD = base.B2i32(u == ns)
dV:
	if hD != 0 {
		goto bo
	}
	if gJ != 0 {
		hG = dC
		goto dW
	}
	hE = 0
	hF = m.Env.PyObject_IsTrue(m, bd)
	a = m.M
	if hF < hE {
		hH = hE
		goto bp
	}
	hG = hF
dW:
	if hG == 0 {
		goto bo
	}
	nt = m.G1
	dP = 976
	ci = m.Env.PyObject_Repr(m, g)
	a = m.M
	if ci != 0 {
		goto dX
	}
	dU = am
	goto ak
a9:
	ik = g2
	il = 973
	im = 0
	goto bd
dI:
	gW = 0
	gX = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if gX < gW {
		g2 = gW
		goto a9
	}
	gY = gX
	goto dJ
dR:
	A = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if A == 0 {
		by = am
		goto h
	}
	ho = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ho {
		goto bq
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hp
	if hp != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bq:
	hq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = hq
	nj = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(nj)+112))
	br = m.T0[ch].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = br
	nk = m.G1
	if br != 0 {
		goto dY
	}
	dV = nk + 18628
	dW = hq
	dX = 0
	goto aj
bk:
	*(*int32)(unsafe.Add(a, uint32(dL))) = hl + 1
	dM = dL
	dN = hj
	dO = hk
	goto bl
dZ:
	bq = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bq
	hg = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < hg {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = hg + 1
d0:
	cg = *(*int32)(unsafe.Add(a, uint32(i)+20))
	hh = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < hh {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = hh + 1
d1:
	dK = *(*int32)(unsafe.Add(a, uint32(i)+24))
	hi = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741824 <= hi {
		dM = dK
		dN = cg
		dO = bq
		goto bl
	}
	dL = dK
	hj = cg
	hk = bq
	hl = hi
	goto bk
bj:
	if bp < 4 {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 3
	nc = m.G1
	nd = m.G38
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	nf = m.Env.PyErr_Format(m, ne, nc+88972, b+32)
	a = m.M
	by = am
	goto h
dQ:
	hd = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if hd == 3 {
		goto dZ
	}
	bp = hd
	goto bj
d2:
	dJ = 0
	if bp < dJ {
		by = dJ
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bp
	he = m.G1
	if bp == 1 {
		goto d3
	}
	hf = 18628
d4:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = he + hf
	ng = m.G38
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	ni = m.Env.PyErr_Format(m, nh, he+37992, b+48)
	a = m.M
	by = dJ
	goto h
d3:
	hf = 89434
	goto d4
dY:
	nl = m.G1
	aN = m.T0[ch].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if aN == 0 {
		dV = nl + 89434
		dW = 0
		dX = 1
		goto aj
	}
	nm = m.G1
	bs = m.T0[ch].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if bs == 0 {
		dV = nm + 18628
		dW = aN
		dX = 2
		goto aj
	}
	hr = 0
	nn = m.T0[ch].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	no = Fn8715(m, nn, 3)
	a = m.M
	if !(hr <= no) {
		id = aN
		ie = A
		ig = 974
		ih = hr
		ii = bs
		goto be
	}
	hs = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < hs {
		j = bs
		u = aN
		ac = br
		goto al
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ht
	if ht != 0 {
		j = bs
		u = aN
		ac = br
		goto al
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	j = bs
	u = aN
	ac = br
	goto al
bo:
	nB = m.G11
	if j == nB {
		goto br
	}
	nC = m.G12
	if j == nC {
		goto br
	}
	nD = m.G5
	if j != nD {
		goto d5
	}
br:
	nE = m.G11
	hU = base.B2i32(j == nE)
d6:
	if hU != 0 {
		goto bs
	}
	if gI|(base.B2i32(bS == gG)|base.B2i32(bS == gF)) != 0 {
		hX = gI
		goto d7
	}
	hV = 0
	hW = m.Env.PyObject_IsTrue(m, bS)
	a = m.M
	if hW < hV {
		hY = hV
		goto bt
	}
	hX = hW
d7:
	if hX != 0 {
		goto bs
	}
	dR = u
	dS = ac
	dT = j
	goto ba
dX:
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[103])))
	nv = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	nw = m.G10
	if nv == nw {
		aO = ci
		goto d8
	}
	hI = Fn8720(m, ci, nu)
	a = m.M
	if hI == 0 {
		dU = am
		goto ak
	}
	aO = hI
d8:
	nx = m.G1
	ny = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[104])))
	aP = m.Env.PyUnicode_Concat(m, ny, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = aP
	if aP != 0 {
		goto d9
	}
	cj = 0
	C = j
	D = u
	E = g
	F = s
	k = am
	G = ac
	l = cj
	H = c
	I = d
	n = cj
	J = dP
	K = t
	L = x
	N = h
	o = cj
	p = cj
	q = aO
	O = ab
	goto a
bp:
	bv = 0
	bw = 975
	bx = hH
	goto i
dU:
	hB = 0
	hC = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if hC < hB {
		hH = hB
		goto bp
	}
	hD = hC
	goto dV
d9:
	hJ = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < hJ {
		goto bu
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = hK
	if hK != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bu:
	hL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = hL
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aP
	nz = m.G38
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	aQ = Fn8545(m, nA, b+116, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aQ
	hM = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < hM {
		goto bv
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = hN
	if hN != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bv:
	hO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = hO
	if aQ == hO {
		dU = hL
		goto ak
	}
	ck = 0
	Fn8588(m, aQ, ck, ck, ck)
	a = m.M
	hP = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < hP {
		goto bw
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = hQ
	if hQ != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bw:
	hR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = hR
	bv = ck
	bw = dP
	bx = hR
	goto i
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ac
	hZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = hZ
	an = Fn8545(m, t, gK, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = an
	if an != 0 {
		goto ea
	}
	bv = hZ
	bw = 978
	bx = 0
	goto i
bt:
	bv = hY
	bw = 977
	bx = 0
	goto i
d5:
	hS = 0
	hT = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if hT < hS {
		hY = hS
		goto bt
	}
	hU = hT
	goto d6
ea:
	h0 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < h0 {
		goto bx
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = h1
	if h1 != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = j
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dQ
	aw = Fn8545(m, t, gK, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aw
	if aw == 0 {
		bt = 0
		C = j
		D = u
		E = g
		F = s
		k = dQ
		G = an
		l = bt
		H = c
		I = d
		n = bt
		J = 979
		K = t
		L = x
		N = h
		o = bt
		p = bt
		q = bt
		O = ab
		goto a
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < h2 {
		goto by
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = h3
	if h3 != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
by:
	R = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = R
	if R == 0 {
		goto bh
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < h4 {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = h4 + 1
eb:
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = an
	h5 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < h5 {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = h5 + 1
ec:
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = aw
	h6 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cl = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if h6 <= cl {
		goto bz
	}
	if cl <= h6>>1 {
		goto bz
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < h7 {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = h7 + 1
ed:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = cl + 1
	nF = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(nF+cl<<2))) = R
ee:
	h8 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < h8 {
		goto bA
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = h9
	if h9 != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	dR = u
	dS = an
	dT = aw
	goto ba
bz:
	nG = m.Env.PyList_Append(m, h, R)
	a = m.M
	if nG == -1 {
		goto bh
	}
	goto ee
cM:
	jd = m.Env.PyThreadState_Get(m)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(b)+216))
	cu = *(*int32)(unsafe.Add(a, uint32(b)+220))
	cv = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if cv == 0 {
		goto bB
	}
	ok = *(*int32)(unsafe.Add(a, uint32(cv)+20))
	if ok == aT {
		goto bB
	}
	ol = m.Env.PyException_SetTraceback(m, cv, aT)
	a = m.M
bB:
	cw = *(*int32)(unsafe.Add(a, uint32(jd)+88))
	*(*int32)(unsafe.Add(a, uint32(jd)+88)) = cv
	if cw == 0 {
		goto ap
	}
	je = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < je {
		goto ap
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = jf
	if jf != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
ap:
	if cu == 0 {
		goto aq
	}
	jg = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < jg {
		goto aq
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = jh
	if jh != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
aq:
	if aT == 0 {
		goto ar
	}
	ji = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ji {
		goto ar
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = jj
	if jj != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
ar:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cx
	cy = 953
	cz = cx
	goto n
cN:
	nS = m.Env.PyObject_GetAttr(m, ao, iz)
	a = m.M
	B = nS
	goto cO
cP:
	iC = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < iC {
		goto bC
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = iD
	if iD != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bC:
	nT = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[105])))
	d0 = *(*int32)(unsafe.Add(a, uint32(fx)))
	nU = *(*int32)(unsafe.Add(a, uint32(d0)+4))
	iF = *(*int32)(unsafe.Add(a, uint32(nU)+72))
	if iF == 0 {
		goto ef
	}
	nV = m.T0[iF].(func(*base.Module, int32, int32) int32)(m, d0, iE)
	a = m.M
	v = nV
eg:
	if v != 0 {
		goto eh
	}
	iG = 0
	T = aa
	U = iG
	V = ax
	W = iG
	X = B
	goto b
ef:
	nW = m.Env.PyObject_GetAttr(m, d0, iE)
	a = m.M
	v = nW
	goto eg
eh:
	d1 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	nX = m.G10
	if d1 != nX {
		goto ei
	}
	iH = *(*int32)(unsafe.Add(a, uint32(v)))
	if iH <= 1073741823 {
		goto ej
	}
	ad = v
as:
	iK = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = oa
	ob = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ob
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ad
	oc = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	iL = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	ay = Fn8761(m, b+200, oc+88, iL<<25>>31+int32(uint32(iL)>>2)&7)
	a = m.M
	if ay != 0 {
		goto ek
	}
	T = aa
	U = 0
	V = ax
	W = ad
	X = B
	goto b
bD:
	if 1073741823 < d2 {
		ad = cr
		goto as
	}
	iJ = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = iJ
	if iJ != 0 {
		ad = cr
		goto as
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	ad = cr
	goto as
ei:
	nY = m.G26
	if d1 != nY {
		goto el
	}
	nZ = m.G26
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)+44))
	n1 = m.T0[n0].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	cq = n1
bE:
	if cq != 0 {
		goto em
	}
	T = aa
	U = v
	V = ax
	W = 0
	X = B
	goto b
ej:
	iI = iH + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = iI
	d2 = iI
	cr = v
	goto bD
el:
	n2 = m.G27
	if d1 == n2 {
		n3 = m.G27
		n4 = *(*int32)(unsafe.Add(a, uint32(n3)+44))
		n5 = m.T0[n4].(func(*base.Module, int32) int32)(m, v)
		a = m.M
		cq = n5
		goto bE
	}
	n6 = m.G1
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[103])))
	n8 = m.Env.PyObject_Format(m, v, n7)
	a = m.M
	cq = n8
	goto bE
em:
	n9 = *(*int32)(unsafe.Add(a, uint32(v)))
	d2 = n9
	cr = cq
	goto bD
ek:
	iM = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < iM {
		goto bF
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = iN
	if iN != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bF:
	od = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[87])))
	aR = Fn8746(m, bR, oe)
	a = m.M
	if aR == 0 {
		T = aa
		U = ay
		V = 951
		W = 0
		X = B
		goto b
	}
	of = *(*int32)(unsafe.Add(a, uint32(B)+4))
	og = m.G28
	if of == og {
		goto en
	}
	iS = -2147483646
	cs = 0
	iT = b + 112 | 4
	aS = B
eo:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aR
	oh = m.G44
	oi = *(*int32)(unsafe.Add(a, uint32(oh)))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = oi
	oj = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[108])))
	if az == 0 {
		T = cs
		U = ay
		V = ax
		W = aR
		X = aS
		goto b
	}
	iU = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < iU {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = iU + 1
ep:
	ct = m.Env.PyObject_Vectorcall(m, aS, iT, iS, az)
	a = m.M
	Fn8517(m, cs)
	a = m.M
	iV = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < iV {
		goto bG
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = iW
	if iW != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bG:
	iX = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < iX {
		goto bH
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = iY
	if iY != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bH:
	iZ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < iZ {
		goto bI
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = i0
	if i0 != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bI:
	i1 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < i1 {
		goto bJ
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = i2
	if i2 != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bJ:
	if ct != 0 {
		goto eq
	}
	cy = ax
	cz = 0
	goto n
en:
	d3 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	d4 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	iO = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < iO {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(d4))) = iO + 1
er:
	iP = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < iP {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(d3))) = iP + 1
es:
	iQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < iQ {
		goto bK
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = iR
	if iR != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bK:
	iS = 3
	cs = d4
	iT = b + 112
	aS = d3
	goto eo
eq:
	i3 = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < i3 {
		goto bL
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = i4
	if i4 != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
bL:
	i5 = 0
	i6 = m.Env.PyList_New(m, i5)
	a = m.M
	if i6 == 0 {
		cy = 952
		cz = i5
		goto n
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	i7 = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < i7 {
		goto bM
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = i8
	if i8 != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	i9 = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < i9 {
		goto bN
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = ja
	if ja != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	jb = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < jb {
		goto bO
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = jc
	if jc != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	Fn8705(m, bh, Y, aq, Z)
	a = m.M
	a6 = b
	a7 = f
	a8 = e
	a9 = d
	ba = i6
	goto d
}
func Fn9779(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cO, kS, c, dB, dC, cP, cQ, dD, cR, dE, cS, dF, kT, kU, dG, bC int32
	var dH, bD, kV, cT, kW, bE, dI, cU, cV, dJ, cW, dK, bF, dL, aK, kX int32
	var dM, dN, kY, kZ, k0, ak, k1, dO, aC, b, k2, dP, k3, k4, A, h int32
	var k5, k6, k7, k8, dQ, dR, dS, dT, dU, dV, k9, la, dW, lb, lc, aL int32
	var dX, ab, dY, dZ, d0, B, ld, d1, le, d2, lf, lg, C, lh, li, lj int32
	var lk, d3, d4, d5, d6, d7, ll, lm, ac, ln, d8, lo, d9, lp, lq, K int32
	var aD, ea, eb, lr, ls, cX, cY, ec, ed, ee, ef, cZ, aM, eg, eh, lt int32
	var lu, aN, ei, ej, ek, bG, c0, ad, el, em, en, D, eo, bH, lv, lw int32
	var d, ep, eq, er, es, lx, c1, ly, aO, et, eu, lz, lA, lB, ev, L int32
	var lC, ew, lD, ex, lE, lF, al, ey, ez, c2, eA, eB, eC, eD, eE, lG int32
	var c3, lH, aP, eF, eG, lI, lJ, lK, eH, N, lL, eI, lM, eJ, lN, lO int32
	var am, eK, eL, c4, eM, eN, eO, eP, eQ, eR, lP, c5, lQ, aQ, eS, eT int32
	var lR, lS, lT, eU, O, lU, eV, lV, eW, lW, lX, an, eX, eY, eZ, e0 int32
	var e1, e2, lY, e3, lZ, e4, l4, l5, ao, e5, e6, bI, e7, e8, c6, l6 int32
	var l7, l8, l9, aR, bJ, e9, fa, fb, P, fc, fd, fe, y, ma, ff, mb int32
	var fg, mc, md, ap, fh, fi, fj, fk, me, fl, mf, fm, mg, mh, aS, fn int32
	var fo, Q, fp, mi, mj, fq, mk, c7, fr, ml, mm, bK, fs, ft, e, c8 int32
	var f, fu, mn, fv, mo, fw, mp, mq, aq, fx, g, fy, fz, bL, fA, mr int32
	var ms, fB, mt, fC, mu, fD, mv, mw, ar, fE, fF, fG, aE, fH, fI, fJ int32
	var fK, mx, fL, my, fM, mz, mA, fN, fO, mB, c9, fP, mC, mD, bM, fQ int32
	var fR, mE, fS, mF, fT, mG, mH, ae, fU, mI, da, mJ, aT, fV, fW, mK int32
	var mL, mM, fX, as, fY, fZ, f0, f1, f2, f3, mN, f4, mO, f5, mP, mQ int32
	var aF, f6, f7, f8, mR, mS, f9, ga, mT, mU, mV, gb, mW, gc, db, dc int32
	var mX, mY, gd, mZ, ge, m0, gf, m1, m2, m3, m4, gg, dd, m5, gh, m6 int32
	var gi, m7, m8, at, gj, gk, gl, s, m9, gm, na, gn, nb, nc, u, gp int32
	var gq, nd, ne, nf, gr, gs, ng, gt, gu, nh, ni, nj, gv, nk, gw, gx int32
	var nl, nm, nn, no, v, gy, gz, gA, gB, gC, gD, gE, gF, gG, z, gH int32
	var gI, gJ, gK, np, gL, nq, gM, nr, ns, t, gN, gO, nt, de, nu, aU int32
	var gP, gQ, nv, nw, nx, gR, R, ny, gS, nz, gT, nA, nB, aG, gU, gV int32
	var nC, nD, bN, gW, gX, gY, gZ, g0, g1, g2, g3, g4, nE, g5, nF, g6 int32
	var nG, nH, au, av, g7, g8, nI, g9, nJ, ha, nK, nL, hb, hc, hd, he int32
	var nM, hf, nN, hg, nO, nP, aw, ax, hh, hi, nQ, hj, nR, hk, nS, nT int32
	var hl, hm, hn, ho, nU, hp, nV, hq, nW, nX, ay, nY, nZ, az, hr, hs int32
	var n0, ht, n1, hu, n2, n3, hv, hw, hx, hy, n4, df, hz, n5, n6, bO int32
	var hA, hB, hC, hD, hE, n7, hF, n8, n9, hG, hH, hI, hJ, hK, oa, hL int32
	var ob, oc, hM, hN, od, hO, oe, hP, of, og, w, hQ, oh, hR, oi, hS int32
	var oj, ok, aH, ol, om, bP, hT, hU, hV, hW, hX, hY, dg, hZ, h0, on int32
	var h1, oo, h2, op, oq, af, or, h3, os, h4, ot, ou, h5, h6, h7, h8 int32
	var ov, h9, ow, ia, ox, oy, ag, oz, ib, oA, ic, oB, oC, id, ie, ig int32
	var ih, oD, ii, oE, ij, oF, oG, ah, oH, ik, oI, il, oJ, oK, im, in int32
	var io, ip, oL, iq, oM, ir, oN, oO, ai, oP, is, oQ, it, oR, oS, iu int32
	var iv, iw, ix, iy, iz, iA, oT, iB, oU, oV, iC, iD, iE, iF, iG, oW int32
	var iH, oX, oY, iI, dh, oZ, o0, S, o1, iJ, o2, iK, o3, o4, aI, o5 int32
	var o6, di, dj, iL, iM, iN, iO, aV, iP, dk, iQ, aA, iR, iS, iT, iU int32
	var o7, iV, o8, iW, o9, pa, iX, iY, iZ, i0, pb, i1, pc, i2, pd, pe int32
	var pf, pg, i3, dl, i4, i5, i6, ph, i7, pi, i8, pj, pk, aJ, i9, ja int32
	var pl, jb, dm, pm, pn, bQ, jc, jd, je, jf, jg, jh, J, ji, po, pp int32
	var jj, jk, r, T, jl, pq, jm, pr, jn, ps, pt, E, jo, jp, jq, jr int32
	var js, pu, jt, ju, dn, bR, jv, x, jw, jx, aW, jy, jz, jA, pv, pw int32
	var bS, jB, jC, jD, jE, bT, jF, jG, px, py, jH, jI, jJ, pz, pA, jK int32
	var jL, jM, jN, jO, jP, jQ, jR, do, dp, dq, jS, jT, jU, jV, jW, jX int32
	var dr, ds, dt, jY, jZ, j0, j1, aB, j2, j3, j4, j5, bU, bV, bW, bX int32
	var F, G, H, I, j6, du, dv, dw, dx, dy, dz, dA, j7, j8, j9, ka int32
	var kb, kc, kd, ke, kf, kg, kh, U, V, W, X, Y, Z, aa, ki, bY int32
	var bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, aX, b9, ca, cb, cc, cd int32
	var ce, cf, kj, kk, cg, ch, ci, cj, ck, cl, cm, cn, co, kl, km, aY int32
	var aZ, a0, a1, a2, a3, a4, a5, cp, cq, cr, cs, ct, cu, cv, cw, kn int32
	var ko, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk int32
	var bl, bm, bn, bo, cx, bp, bq, br, bs, bt, kp, kq, kr, ks, cy, cz int32
	var cA, cB, cC, cD, cE, cF, cG, i, j, k, l, n, o, p, q, kt int32
	var bu, bv, aj, bw, bx, by, bz, ku, kv, kw, kx, ky, kz, kA, kB, kC int32
	var kD, cH, kE, kF, cI, kG, kH, cJ, kI, kJ, kK, cK, pB, pC, pD, cL int32
	var kL, kM, cM, kN, kO, cN, kP, kQ, kR, bA, bB int32
	var pE, pF int64
	var pG float64
	_, _, _ = kX, k0, pD
	cO = 0
	kS = m.G0
	c = kS - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = cO
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 0
	dB = m.G1
	pE = *(*int64)(unsafe.Add(a, uint32(dB)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = pE
	pF = *(*int64)(unsafe.Add(a, uint32(dB)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = pF
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == cO {
		goto O
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cP < 0 {
		goto p
	}
	if cP == 0 {
		goto O
	}
	switch l2 {
	case 0:
		goto P
	case 1:
		goto Q
	case 2:
		goto R
	case 3:
		goto bt
	default:
	}
bu:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	aK = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK + 37643
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aK + 18628
	kX = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto bv
	}
	dM = aK + 4318
bw:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dM
	if l2 < 2 {
		goto bx
	}
	dN = 3
by:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dN
	kY = m.G13
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	k0 = m.Env.PyErr_Format(m, kZ, aK+88888, c)
	a = m.M
j:
	cM = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if cM == 0 {
		goto q
	}
	kN = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < kN {
		goto q
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = kO
	if kO != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
q:
	cN = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if cN == 0 {
		goto r
	}
	kP = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < kP {
		goto r
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = kQ
	if kQ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
r:
	kR = m.G1
	Fn9467(m, kR+37558, 1251, kR+2593)
	a = m.M
	bA = c
	bB = 0
k:
	m.G0 = bA + 96
	return bB
p:
	cL = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if cL == 0 {
		goto j
	}
	kL = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < kL {
		goto j
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = kM
	if kM != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
	goto j
S:
	*(*int32)(unsafe.Add(a, uint32(c+48))) = kK
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 2
	cK = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cK + 37643
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cK + 5029
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = cK + 18628
	pB = m.G13
	pC = *(*int32)(unsafe.Add(a, uint32(pB)))
	pD = m.Env.PyErr_Format(m, pC, cK+88888, c+32)
	a = m.M
	goto p
g:
	k1 = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[111])))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+84))
	b = *(*int32)(unsafe.Add(a, uint32(c)+80))
	k2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(k2)+72))
	if dP == 0 {
		goto bz
	}
	k3 = m.T0[dP].(func(*base.Module, int32, int32) int32)(m, b, dO)
	a = m.M
	A = k3
bA:
	h = 0
	if A != 0 {
		goto bB
	}
	bG = 1252
s:
	c0 = 0
	F = c0
	G = c0
	H = bG
	I = c0
b:
	j6 = 0
	i = F
	j = G
	k = c
	l = j6
	n = h
	o = H
	p = I
	q = j6
a:
	kt = m.G1
	Fn9467(m, kt+37558, o, kt+2593)
	a = m.M
	bu = i
	bv = j
	aj = k
	bw = l
	bx = n
	by = p
	bz = q
bC:
	if by == 0 {
		goto t
	}
	ku = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ku {
		goto t
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = kv
	if kv != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
t:
	if bu == 0 {
		goto u
	}
	kw = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < kw {
		goto u
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = kx
	if kx != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
u:
	if bv == 0 {
		goto v
	}
	ky = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ky {
		goto v
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = kz
	if kz != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
v:
	if bz == 0 {
		goto w
	}
	kA = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < kA {
		goto w
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = kB
	if kB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
w:
	if bw == 0 {
		goto x
	}
	kC = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < kC {
		goto x
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = kD
	if kD != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
x:
	cH = *(*int32)(unsafe.Add(a, uint32(aj)+80))
	if cH == 0 {
		goto y
	}
	kE = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < kE {
		goto y
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = kF
	if kF != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
y:
	cI = *(*int32)(unsafe.Add(a, uint32(aj)+84))
	if cI == 0 {
		goto z
	}
	kG = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < kG {
		goto z
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = kH
	if kH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
z:
	cJ = *(*int32)(unsafe.Add(a, uint32(aj)+88))
	if cJ == 0 {
		bA = aj
		bB = bx
		goto k
	}
	kI = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < kI {
		bA = aj
		bB = bx
		goto k
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = kJ
	if kJ != 0 {
		bA = aj
		bB = bx
		goto k
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
	bA = aj
	bB = bx
	goto k
O:
	switch l2 + -2 {
	case 0:
		cU = cO
		goto T
	case 1:
		goto bD
	default:
		goto bu
	}
P:
	kT = m.G1
	kU = Fn9620(m, l3, l1+l2<<2, c+64, c+80, l2, cP, kT+37643)
	a = m.M
	if kU < 0 {
		goto p
	}
	dG = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if dG != 0 {
		bD = dG
		goto bE
	}
	bC = *(*int32)(unsafe.Add(a, uint32(dC)+8))
	dH = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < dH {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = dH + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = bC
	bD = bC
bE:
	if 1 < uint32(l2) {
		ak = bD
		goto g
	}
	kV = *(*int32)(unsafe.Add(a, uint32(c+80+l2<<2)))
	if kV == 0 {
		kK = l2
		goto S
	}
	cT = l2 + 1
	if cT == 2 {
		ak = bD
		goto g
	}
	kW = *(*int32)(unsafe.Add(a, uint32(c+80+cT<<2)))
	if kW == 0 {
		kK = cT
		goto S
	}
	ak = bD
	goto g
Q:
	cS = *(*int32)(unsafe.Add(a, uint32(l1)))
	dF = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < dF {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = dF + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = cS
	goto P
R:
	cR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < dE {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = dE + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = cR
	goto Q
bt:
	cQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < dD {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = dD + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = cQ
	goto R
T:
	cV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < dJ {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = dJ + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(l1)))
	dK = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < dK {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = dK + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = cW
	if cU != 0 {
		ak = cU
		goto g
	}
	bF = *(*int32)(unsafe.Add(a, uint32(dC)+8))
	dL = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < dL {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = dL + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = bF
	ak = bF
	goto g
bD:
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dI {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = dI + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = bE
	cU = bE
	goto T
bv:
	dM = aK + 5029
	goto bw
bx:
	dN = 2
	goto by
bz:
	k4 = m.Env.PyObject_GetAttr(m, b, dO)
	a = m.M
	A = k4
	goto bA
l:
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
	i = cy
	j = cz
	k = cA
	l = cB
	n = cC
	o = cD
	p = cE
	q = cG
	goto a
U:
	kp = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < kp {
		goto V
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = kq
	if kq != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
V:
	if bs == 0 {
		i = bl
		j = bm
		k = bn
		l = bo
		n = bp
		o = bq
		p = br
		q = bt
		goto a
	}
	kr = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < kr {
		i = bl
		j = bm
		k = bn
		l = bo
		n = bp
		o = bq
		p = br
		q = bt
		goto a
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = ks
	if ks != 0 {
		i = bl
		j = bm
		k = bn
		l = bo
		n = bp
		o = bq
		p = br
		q = bt
		goto a
	}
	cy = bl
	cz = bm
	cA = bn
	cB = bo
	cC = bp
	cD = bq
	cE = br
	cF = bs
	cG = bt
	goto l
h:
	bl = bk
	bm = bd
	bn = c
	bo = be
	cx = bf
	bp = h
	bq = bg
	br = bh
	bs = bi
	bt = bj
	goto U
m:
	if a7 != 0 {
		goto bN
	}
	i = bb
	j = a6
	k = c
	l = a8
	n = h
	o = a9
	p = ba
	q = bc
	goto a
W:
	kn = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < kn {
		a6 = cp
		a7 = cr
		a8 = cs
		a9 = ct
		ba = cu
		bb = cv
		bc = cw
		goto m
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = ko
	if ko != 0 {
		a6 = cp
		a7 = cr
		a8 = cs
		a9 = ct
		ba = cu
		bb = cv
		bc = cw
		goto m
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
	a6 = cp
	a7 = cr
	a8 = cs
	a9 = ct
	ba = cu
	bb = cv
	bc = cw
	goto m
n:
	if aZ == 0 {
		a6 = aY
		a7 = a0
		a8 = a1
		a9 = a2
		ba = a3
		bb = a4
		bc = a5
		goto m
	}
	cp = aY
	cq = aZ
	cr = a0
	cs = a1
	ct = a2
	cu = a3
	cv = a4
	cw = a5
	goto W
X:
	kl = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < kl {
		aY = ch
		aZ = ci
		a0 = cj
		a1 = ck
		a2 = cl
		a3 = cm
		a4 = cn
		a5 = co
		goto n
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = km
	if km != 0 {
		aY = ch
		aZ = ci
		a0 = cj
		a1 = ck
		a2 = cl
		a3 = cm
		a4 = cn
		a5 = co
		goto n
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
	aY = ch
	aZ = ci
	a0 = cj
	a1 = ck
	a2 = cl
	a3 = cm
	a4 = cn
	a5 = co
	goto n
A:
	kj = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < kj {
		goto Y
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = kk
	if kk != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
Y:
	if b7 == 0 {
		aY = b8
		aZ = b9
		a0 = ca
		a1 = cb
		a2 = cc
		a3 = cd
		a4 = ce
		a5 = cf
		goto n
	}
	cg = b7
	ch = b8
	ci = b9
	cj = ca
	ck = cb
	cl = cc
	cm = cd
	cn = ce
	co = cf
	goto X
o:
	b7 = bY
	b8 = bZ
	aX = b0
	b9 = b1
	ca = 0
	cb = b2
	cc = b3
	cd = b4
	ce = b5
	cf = b6
	goto A
c:
	ki = 0
	bY = ki
	bZ = U
	b0 = V
	b1 = ki
	b2 = W
	b3 = X
	b4 = Y
	b5 = Z
	b6 = aa
	goto o
Z:
	U = kc
	V = kd
	W = 0
	X = ke
	Y = kf
	Z = kg
	aa = kh
	goto c
aa:
	kc = j7
	kd = j8
	ke = j9
	kf = ka
	kg = kb
	kh = 0
	goto Z
B:
	j7 = 0
	j8 = dx
	j9 = dy
	ka = dz
	kb = dA
	goto aa
C:
	dx = du
	dy = dv
	dz = dw
	dA = 0
	goto B
bO:
	eo = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < eo {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = eo + 1
bP:
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = bH
	lv = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = b
	d = m.Env.PyObject_VectorcallMethod(m, lw, c+64, int32(-2147483647), bH)
	a = m.M
	ep = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ep {
		goto ab
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = eq
	if eq != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
ab:
	if d != 0 {
		goto bQ
	}
	er = 0
	F = bH
	G = er
	H = 1256
	I = er
	goto b
bR:
	ad = 0
	Fn9517(m, aN, ad, ad, ad)
	a = m.M
	el = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < el {
		i = ad
		j = ad
		k = c
		l = ad
		n = h
		o = ek
		p = ad
		q = ad
		goto a
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = em
	en = 1255
	D = 0
	if em == D {
		cy = D
		cz = D
		cA = c
		cB = D
		cC = h
		cD = en
		cE = D
		cF = aN
		cG = D
		goto l
	}
	i = D
	j = D
	k = c
	l = D
	n = h
	o = en
	p = D
	q = D
	goto a
bB:
	k5 = m.G11
	if A == k5 {
		goto ac
	}
	k6 = m.G12
	if A == k6 {
		goto ac
	}
	k7 = m.G5
	if A != k7 {
		goto bS
	}
ac:
	k8 = m.G11
	dS = base.B2i32(A == k8)
bT:
	dT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dT {
		goto ad
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dU
	if dU != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ad:
	if dS == 0 {
		goto bU
	}
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = dV
	k9 = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = la
	dW = 1253
	lb = m.G38
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	aL = Fn9476(m, lc, c+68, -2147483647)
	a = m.M
	if aL != 0 {
		goto bV
	}
	dX = 0
	F = dV
	G = dX
	H = dW
	I = dX
	goto b
bS:
	dQ = 0
	dR = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if dQ <= dR {
		dS = dR
		goto bT
	}
	du = A
	dv = 1252
	dw = dQ
	goto C
bU:
	ld = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[114])))
	le = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(le)+72))
	if d2 == 0 {
		goto bW
	}
	lf = m.T0[d2].(func(*base.Module, int32, int32) int32)(m, b, d1)
	a = m.M
	C = lf
bX:
	if C != 0 {
		goto bY
	}
	bG = 1254
	goto s
bV:
	ab = 0
	Fn9517(m, aL, ab, ab, ab)
	a = m.M
	dY = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dY {
		i = ab
		j = ab
		k = c
		l = ab
		n = h
		o = dW
		p = ab
		q = ab
		goto a
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dZ
	d0 = 1253
	B = 0
	if dZ == B {
		cy = B
		cz = B
		cA = c
		cB = B
		cC = h
		cD = d0
		cE = B
		cF = aL
		cG = B
		goto l
	}
	i = B
	j = B
	k = c
	l = B
	n = h
	o = d0
	p = B
	q = B
	goto a
bW:
	lg = m.Env.PyObject_GetAttr(m, b, d1)
	a = m.M
	C = lg
	goto bX
bY:
	lh = m.G11
	if C == lh {
		goto ae
	}
	li = m.G12
	if C == li {
		goto ae
	}
	lj = m.G5
	if C != lj {
		goto bZ
	}
ae:
	lk = m.G11
	d5 = base.B2i32(C == lk)
b0:
	d6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < d6 {
		goto af
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = d7
	if d7 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
af:
	if d5 != 0 {
		goto bO
	}
	ll = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[115])))
	ac = Fn9465(m, lm)
	a = m.M
	if ac != 0 {
		goto b1
	}
	bG = 1255
	goto s
bZ:
	d3 = 0
	d4 = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	if d3 <= d4 {
		d5 = d4
		goto b0
	}
	du = C
	dv = 1254
	dw = d3
	goto C
b1:
	ln = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[116])))
	lo = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(lo)+72))
	if d9 == 0 {
		goto b2
	}
	lp = m.T0[d9].(func(*base.Module, int32, int32) int32)(m, ac, d8)
	a = m.M
	K = lp
b3:
	if K != 0 {
		goto b4
	}
	aD = 0
	cp = aD
	cq = ac
	cr = aD
	cs = aD
	ct = 1255
	cu = aD
	cv = aD
	cw = aD
	goto W
b2:
	lq = m.Env.PyObject_GetAttr(m, ac, d8)
	a = m.M
	K = lq
	goto b3
b4:
	ea = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ea {
		goto ag
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eb
	if eb != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ag:
	lr = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ls = m.G28
	if lr == ls {
		goto b5
	}
	cZ = 0
	aM = K
	eg = -2147483647
	eh = c + 68
b6:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cZ
	lt = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = lu
	aN = Fn9476(m, aM, eh, eg)
	a = m.M
	Fn9445(m, cZ)
	a = m.M
	ei = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ei {
		goto ah
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ej
	if ej != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ah:
	ek = 1255
	if aN != 0 {
		goto bR
	}
	bG = ek
	goto s
b5:
	cX = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(K)+12))
	ec = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < ec {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = ec + 1
b7:
	ed = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < ed {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = ed + 1
b8:
	ee = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ee {
		goto ai
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ef
	if ef != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ai:
	cZ = cY
	aM = cX
	eg = 2
	eh = c + 64
	goto b6
bQ:
	es = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[118])))
	c1 = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[119])))
	ly = *(*int32)(unsafe.Add(a, uint32(c1)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, lx, c1, ly)
	a = m.M
	if aO == 0 {
		goto b9
	}
	et = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < et {
		L = aO
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = et + 1
	L = aO
aj:
	lC = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[120])))
	lD = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(lD)+72))
	if ex == 0 {
		goto ca
	}
	lE = m.T0[ex].(func(*base.Module, int32, int32) int32)(m, L, ew)
	a = m.M
	al = lE
cb:
	if al != 0 {
		goto cc
	}
	du = L
	dv = 1257
	dw = d
	goto C
ak:
	F = bH
	G = 0
	H = 1257
	I = d
	goto b
b9:
	eu = m.Env.PyErr_Occurred(m)
	a = m.M
	if eu == 0 {
		goto cd
	}
	lz = m.G15
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	lB = m.Env.PyErr_GivenExceptionMatches(m, eu, lA)
	a = m.M
	if lB == 0 {
		goto ak
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cd:
	ev = Fn9486(m, c1)
	a = m.M
	if ev == 0 {
		goto ak
	}
	L = ev
	goto aj
ca:
	lF = m.Env.PyObject_GetAttr(m, L, ew)
	a = m.M
	al = lF
	goto cb
cc:
	ey = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ey {
		goto al
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ez
	if ez != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
al:
	c2 = 0
	eA = Fn9641(m, ak, al)
	a = m.M
	if c2 <= eA {
		goto ce
	}
	bU = al
	bV = 1257
	bW = c2
D:
	bX = 0
	bl = bX
	bm = bX
	bn = c
	bo = bX
	cx = bU
	bp = h
	bq = bV
	br = d
	bs = bW
	bt = bX
	goto U
ce:
	eB = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eB {
		goto am
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eC
	if eC != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
am:
	if eA == 0 {
		goto cf
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eD {
		y = aC
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = eD + 1
	y = aC
i:
	ma = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[121])))
	mb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(mb)+72))
	if fg == 0 {
		goto cg
	}
	mc = m.T0[fg].(func(*base.Module, int32, int32) int32)(m, b, ff)
	a = m.M
	ap = mc
ch:
	if ap != 0 {
		goto ci
	}
	j5 = 1267
cj:
	F = y
	G = 0
	H = j5
	I = d
	goto b
cf:
	eE = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[118])))
	c3 = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[119])))
	lH = *(*int32)(unsafe.Add(a, uint32(c3)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, lG, c3, lH)
	a = m.M
	if aP == 0 {
		goto ck
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eF {
		N = aP
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = eF + 1
	N = aP
an:
	lL = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[122])))
	lM = *(*int32)(unsafe.Add(a, uint32(N)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(lM)+72))
	if eJ == 0 {
		goto cl
	}
	lN = m.T0[eJ].(func(*base.Module, int32, int32) int32)(m, N, eI)
	a = m.M
	am = lN
cm:
	if am != 0 {
		goto cn
	}
	bU = N
	bV = 1259
	bW = c2
	goto D
ao:
	fe = 0
	F = fe
	G = fe
	H = 1259
	I = d
	goto b
ck:
	eG = m.Env.PyErr_Occurred(m)
	a = m.M
	if eG == 0 {
		goto co
	}
	lI = m.G15
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	lK = m.Env.PyErr_GivenExceptionMatches(m, eG, lJ)
	a = m.M
	if lK == 0 {
		goto ao
	}
	m.Env.PyErr_Clear(m)
	a = m.M
co:
	eH = Fn9486(m, c3)
	a = m.M
	if eH == 0 {
		goto ao
	}
	N = eH
	goto an
cl:
	lO = m.Env.PyObject_GetAttr(m, N, eI)
	a = m.M
	am = lO
	goto cm
cn:
	eK = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eK {
		goto ap
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eL
	if eL != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ap:
	c4 = 0
	eM = Fn9641(m, ak, am)
	a = m.M
	if !(c4 <= eM) {
		dx = am
		dy = 1259
		dz = d
		dA = c4
		goto B
	}
	eN = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eN {
		goto aq
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eO
	if eO != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aq:
	if eM == 0 {
		goto cp
	}
	eP = 0
	eQ = Fn9667(m, d, aC, eP)
	a = m.M
	if eQ != 0 {
		y = eQ
		goto i
	}
	F = eP
	G = 0
	H = 1260
	I = d
	goto b
cp:
	eR = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[118])))
	c5 = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[119])))
	lQ = *(*int32)(unsafe.Add(a, uint32(c5)+12))
	aQ = m.Env.X_PyDict_GetItem_KnownHash(m, lP, c5, lQ)
	a = m.M
	if aQ == 0 {
		goto cq
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eS {
		O = aQ
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eS + 1
	O = aQ
ar:
	lU = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[123])))
	lV = *(*int32)(unsafe.Add(a, uint32(O)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(lV)+72))
	if eW == 0 {
		goto cr
	}
	lW = m.T0[eW].(func(*base.Module, int32, int32) int32)(m, O, eV)
	a = m.M
	an = lW
cs:
	if an != 0 {
		goto ct
	}
	dx = O
	dy = 1261
	dz = d
	dA = c4
	goto B
as:
	fd = 0
	F = fd
	G = fd
	H = 1261
	I = d
	goto b
cq:
	eT = m.Env.PyErr_Occurred(m)
	a = m.M
	if eT == 0 {
		goto cu
	}
	lR = m.G15
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	lT = m.Env.PyErr_GivenExceptionMatches(m, eT, lS)
	a = m.M
	if lT == 0 {
		goto as
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cu:
	eU = Fn9486(m, c5)
	a = m.M
	if eU == 0 {
		goto as
	}
	O = eU
	goto ar
cr:
	lX = m.Env.PyObject_GetAttr(m, O, eV)
	a = m.M
	an = lX
	goto cs
ct:
	eX = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eX {
		goto at
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eY
	if eY != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
at:
	eZ = 0
	e0 = Fn9641(m, ak, an)
	a = m.M
	if !(eZ <= e0) {
		bU = an
		bV = 1261
		bW = eZ
		goto D
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < e1 {
		goto au
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = e2
	if e2 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
au:
	if e0 == 0 {
		goto cv
	}
	lY = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[121])))
	lZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(lZ)+72))
	if e4 == 0 {
		goto cw
	}
	l4 = m.T0[e4].(func(*base.Module, int32, int32) int32)(m, b, e3)
	a = m.M
	ao = l4
cx:
	if ao != 0 {
		goto cy
	}
	e5 = 0
	F = e5
	G = e5
	H = 1262
	I = d
	goto b
cv:
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = c6
	l6 = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = l7
	l8 = m.G38
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	aR = Fn9476(m, l9, c+68, -2147483647)
	a = m.M
	if aR == c6 {
		fc = c6
		goto av
	}
	bJ = 0
	Fn9517(m, aR, bJ, bJ, bJ)
	a = m.M
	e9 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < e9 {
		fc = bJ
		goto av
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fa
	fb = 1264
	P = 0
	if fa == P {
		cy = P
		cz = P
		cA = c
		cB = P
		cC = h
		cD = fb
		cE = d
		cF = aR
		cG = P
		goto l
	}
	i = P
	j = P
	k = c
	l = P
	n = h
	o = fb
	p = d
	q = P
	goto a
cw:
	l5 = m.Env.PyObject_GetAttr(m, b, e3)
	a = m.M
	ao = l5
	goto cx
cy:
	e6 = 0
	bI = Fn9667(m, ao, aC, e6)
	a = m.M
	if bI == 0 {
		bU = ao
		bV = 1262
		bW = e6
		goto D
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < e7 {
		y = bI
		goto i
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = e8
	if e8 != 0 {
		y = bI
		goto i
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	y = bI
	goto i
av:
	F = fc
	G = 0
	H = 1264
	I = d
	goto b
cg:
	md = m.Env.PyObject_GetAttr(m, b, ff)
	a = m.M
	ap = md
	goto ch
ci:
	fh = 0
	fi = Fn9677(m, y, ap)
	a = m.M
	if !(fh <= fi) {
		j7 = fh
		j8 = ap
		j9 = 1267
		ka = d
		kb = y
		goto aa
	}
	fj = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fj {
		goto aw
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fk
	if fk != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aw:
	if fi != 0 {
		goto cz
	}
	Q = y
E:
	fp = 0
	mi = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[125])))
	fq = Fn9673(m, Q, mj)
	a = m.M
	if fp <= fq {
		goto cA
	}
	F = Q
	G = fp
	H = 1270
	I = d
	goto b
cz:
	me = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[121])))
	mf = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(mf)+72))
	if fm == 0 {
		goto cB
	}
	mg = m.T0[fm].(func(*base.Module, int32, int32) int32)(m, b, fl)
	a = m.M
	aS = mg
cC:
	if aS != 0 {
		goto cD
	}
	j5 = 1268
	goto cj
cB:
	mh = m.Env.PyObject_GetAttr(m, b, fl)
	a = m.M
	aS = mh
	goto cC
cD:
	fn = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fn {
		Q = aS
		goto E
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fo
	if fo != 0 {
		Q = aS
		goto E
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	Q = aS
	goto E
cA:
	if fq != 0 {
		goto cE
	}
	e = Q
F:
	c8 = 0
	f = Fn9665(m, e, d, c8)
	a = m.M
	if f != 0 {
		goto cF
	}
	fu = 0
	i = e
	j = fu
	k = c
	l = fu
	n = h
	o = 1273
	p = d
	q = c8
	goto a
cE:
	mk = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[125])))
	fr = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < fr {
		bK = c7
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = fr + 1
	ml = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[125])))
	bK = mm
cG:
	fs = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fs {
		e = bK
		goto F
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ft
	if ft != 0 {
		e = bK
		goto F
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	e = bK
	goto F
cF:
	mn = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[126])))
	mo = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(mo)+72))
	if fw == 0 {
		goto cH
	}
	mp = m.T0[fw].(func(*base.Module, int32, int32) int32)(m, b, fv)
	a = m.M
	aq = mp
cI:
	if aq != 0 {
		goto cJ
	}
	i = e
	j = f
	k = c
	l = 0
	n = h
	o = 1274
	p = d
	q = c8
	goto a
cH:
	mq = m.Env.PyObject_GetAttr(m, b, fv)
	a = m.M
	aq = mq
	goto cI
cJ:
	fx = 0
	g = Fn9667(m, f, aq, fx)
	a = m.M
	if g == 0 {
		kc = f
		kd = aq
		ke = 1274
		kf = d
		kg = e
		kh = fx
		goto Z
	}
	fy = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fy {
		goto ax
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fz
	if fz != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ax:
	bL = 0
	fA = 1276
	mr = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[125])))
	fB = Fn9694(m, g, ms)
	a = m.M
	if !(bL <= fB) {
		i = e
		j = f
		k = c
		l = bL
		n = h
		o = fA
		p = d
		q = g
		goto a
	}
	if fB == 0 {
		goto ay
	}
	mt = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[127])))
	mu = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fD = *(*int32)(unsafe.Add(a, uint32(mu)+72))
	if fD == 0 {
		goto cK
	}
	mv = m.T0[fD].(func(*base.Module, int32, int32) int32)(m, b, fC)
	a = m.M
	ar = mv
cL:
	if ar != 0 {
		goto cM
	}
	i = e
	j = f
	k = c
	l = bL
	n = h
	o = fA
	p = d
	q = g
	goto a
az:
	j4 = 0
	bd = f
	be = j4
	bf = j2
	bg = j3
	bh = d
	bi = j4
	bj = g
	bk = e
	goto h
aA:
	j2 = ae
	j3 = 1281
	goto az
e:
	i = e
	j = f
	k = c
	l = 0
	n = h
	o = aB
	p = d
	q = g
	goto a
aB:
	j1 = 0
	cg = jY
	ch = f
	ci = j1
	cj = jZ
	ck = j1
	cl = j0
	cm = d
	cn = e
	co = g
	goto X
G:
	i = e
	j = z
	k = c
	l = ds
	n = h
	o = dt
	p = d
	q = g
	goto a
H:
	ds = 0
	dt = dr
	goto G
aC:
	jX = 0
	bY = t
	bZ = z
	b0 = t
	b1 = jX
	b2 = jX
	b3 = 1286
	b4 = d
	b5 = e
	b6 = g
	goto o
aD:
	bd = z
	be = 0
	bf = jU
	bg = jV
	bh = d
	bi = jW
	bj = g
	bk = e
	goto h
aE:
	jU = jS
	jV = jT
	jW = 0
	goto aD
I:
	U = z
	V = do
	W = dp
	X = dq
	Y = d
	Z = e
	aa = g
	goto c
aF:
	i = e
	j = f
	k = c
	l = jR
	n = h
	o = 1296
	p = d
	q = g
	goto a
aG:
	i = e
	j = e
	k = c
	l = jP
	n = h
	o = jQ
	p = d
	q = g
	goto a
d:
	ji = 0
	po = m.G1
	pp = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[125])))
	jj = Fn9666(m, J, pp)
	a = m.M
	if jj < ji {
		jN = J
		jO = ji
		goto aH
	}
	jk = jj
	r = J
	T = 0
cN:
	if jk == 0 {
		goto cO
	}
	jl = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < jl {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = jl + 1
cP:
	pq = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[128])))
	pr = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jn = *(*int32)(unsafe.Add(a, uint32(pr)+72))
	if jn == 0 {
		goto cQ
	}
	ps = m.T0[jn].(func(*base.Module, int32, int32) int32)(m, b, jm)
	a = m.M
	E = ps
cR:
	jo = 1310
	if E != 0 {
		goto cS
	}
	jp = 0
	bY = jp
	bZ = r
	b0 = r
	b1 = jp
	b2 = T
	b3 = jo
	b4 = d
	b5 = e
	b6 = g
	goto o
aI:
	m.Env.X_Py_Dealloc(m, jg)
	a = m.M
	J = jh
	goto d
ay:
	mE = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[129])))
	mF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fT = *(*int32)(unsafe.Add(a, uint32(mF)+72))
	if fT == 0 {
		goto cT
	}
	mG = m.T0[fT].(func(*base.Module, int32, int32) int32)(m, b, fS)
	a = m.M
	ae = mG
cU:
	if ae != 0 {
		goto cV
	}
	i = e
	j = f
	k = c
	l = bL
	n = h
	o = 1281
	p = d
	q = g
	goto a
cK:
	mw = m.Env.PyObject_GetAttr(m, b, fC)
	a = m.M
	ar = mw
	goto cL
cM:
	fE = m.Env.PyObject_Size(m, ar)
	a = m.M
	if fE == -1 {
		j2 = ar
		j3 = 1276
		goto az
	}
	fF = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fF {
		goto aJ
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fG
	if fG != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aJ:
	aE = m.Env.PyLong_FromSsize_t(m, fE)
	a = m.M
	if aE == 0 {
		aB = 1276
		goto e
	}
	fH = 0
	fI = Fn9673(m, g, aE)
	a = m.M
	if !(fH <= fI) {
		bd = f
		be = 0
		bf = aE
		bg = 1276
		bh = d
		bi = fH
		bj = g
		bk = e
		goto h
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fJ {
		goto aK
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fK
	if fK != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aK:
	if fI == 0 {
		goto ay
	}
	mx = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[126])))
	my = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(my)+76))
	if fM == 0 {
		goto cW
	}
	mz = m.T0[fM].(func(*base.Module, int32, int32, int32) int32)(m, b, fL, g)
	a = m.M
	fN = mz
cX:
	fO = 0
	if fO <= fN {
		goto cY
	}
	i = e
	j = f
	k = c
	l = fO
	n = h
	o = 1278
	p = d
	q = g
	goto a
cW:
	mA = m.Env.PyObject_SetAttr(m, b, fL, g)
	a = m.M
	fN = mA
	goto cX
cY:
	mB = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[125])))
	fP = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < fP {
		bM = c9
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = fP + 1
	mC = m.G1
	mD = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[125])))
	bM = mD
cZ:
	fQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fQ {
		J = bM
		goto d
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fR
	if fR == 0 {
		jg = f
		jh = bM
		goto aI
	}
	J = bM
	goto d
cT:
	mH = m.Env.PyObject_GetAttr(m, b, fS)
	a = m.M
	ae = mH
	goto cU
cV:
	fU = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[118])))
	da = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[130])))
	mJ = *(*int32)(unsafe.Add(a, uint32(da)+12))
	aT = m.Env.X_PyDict_GetItem_KnownHash(m, mI, da, mJ)
	a = m.M
	if aT == 0 {
		goto c0
	}
	fV = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fV {
		as = aT
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = fV + 1
	as = aT
aL:
	fY = 0
	fZ = Fn9641(m, ae, as)
	a = m.M
	if fY <= fZ {
		goto c1
	}
	gy = as
	gz = ae
	gA = fY
	gB = 1281
c2:
	gC = 0
	b7 = gC
	b8 = f
	aX = gy
	b9 = gC
	ca = gz
	cb = gA
	cc = gB
	cd = d
	ce = e
	cf = g
	goto A
c0:
	fW = m.Env.PyErr_Occurred(m)
	a = m.M
	if fW == 0 {
		goto c3
	}
	mK = m.G15
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	mM = m.Env.PyErr_GivenExceptionMatches(m, fW, mL)
	a = m.M
	if mM == 0 {
		goto aA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c3:
	fX = Fn9486(m, da)
	a = m.M
	if fX == 0 {
		goto aA
	}
	as = fX
	goto aL
c4:
	if gd != 0 {
		goto c5
	}
	J = f
	goto d
c6:
	gD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gD {
		goto aM
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gE
	if gE != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aM:
	gF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gF {
		goto aN
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gG
	if gG != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aN:
	z = Fn9665(m, f, v, 1)
	a = m.M
	if z != 0 {
		goto c7
	}
	jY = v
	jZ = 0
	j0 = 1285
	goto aB
c1:
	f0 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < f0 {
		goto aO
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = f1
	if f1 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aO:
	f2 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < f2 {
		goto aP
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = f3
	if f3 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aP:
	if fZ == 0 {
		goto J
	}
	mN = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[131])))
	mO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f5 = *(*int32)(unsafe.Add(a, uint32(mO)+72))
	if f5 == 0 {
		goto c8
	}
	mP = m.T0[f5].(func(*base.Module, int32, int32) int32)(m, b, f4)
	a = m.M
	aF = mP
c9:
	f6 = 1281
	if aF == 0 {
		aB = f6
		goto e
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < f7 {
		goto aQ
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = f8
	if f8 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aQ:
	mR = m.G5
	if aF != mR {
		goto J
	}
	mS = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[125])))
	if f == f9 {
		goto J
	}
	ga = *(*int32)(unsafe.Add(a, uint32(f)+4))
	mT = m.G26
	if ga != mT {
		goto da
	}
	mU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	db = (mU ^ -1) & 1
aR:
	if db != 0 {
		goto db
	}
J:
	dc = 0
	mX = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[125])))
	gd = Fn9673(m, f, mY)
	a = m.M
	if dc <= gd {
		goto c4
	}
	i = e
	j = f
	k = c
	l = dc
	n = h
	o = 1294
	p = d
	q = g
	goto a
db:
	mZ = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[132])))
	m0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gf = *(*int32)(unsafe.Add(a, uint32(m0)+76))
	if gf == 0 {
		goto dc
	}
	m1 = m.G5
	m2 = m.T0[gf].(func(*base.Module, int32, int32, int32) int32)(m, b, ge, m1)
	a = m.M
	gg = m2
dd:
	dd = 0
	if dd <= gg {
		goto de
	}
	i = e
	j = f
	k = c
	l = dd
	n = h
	o = 1283
	p = d
	q = g
	goto a
c8:
	mQ = m.Env.PyObject_GetAttr(m, b, f4)
	a = m.M
	aF = mQ
	goto c9
da:
	mV = m.G27
	if ga == mV {
		pG = *(*float64)(unsafe.Add(a, uint32(f)+8))
		db = base.F64_ne(pG, float64(0))
		goto aR
	}
	gb = 0
	mW = m.Env.PyObject_RichCompare(m, f, f9, int32(3))
	a = m.M
	gc = Fn9640(m, mW)
	a = m.M
	if gb <= gc {
		db = gc
		goto aR
	}
	i = e
	j = f
	k = c
	l = gb
	n = h
	o = f6
	p = d
	q = g
	goto a
dc:
	m3 = m.G5
	m4 = m.Env.PyObject_SetAttr(m, b, ge, m3)
	a = m.M
	gg = m4
	goto dd
de:
	m5 = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[127])))
	m6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gi = *(*int32)(unsafe.Add(a, uint32(m6)+72))
	if gi == 0 {
		goto df
	}
	m7 = m.T0[gi].(func(*base.Module, int32, int32) int32)(m, b, gh)
	a = m.M
	at = m7
dg:
	if at != 0 {
		goto dh
	}
	i = e
	j = f
	k = c
	l = dd
	n = h
	o = 1285
	p = d
	q = g
	goto a
df:
	m8 = m.Env.PyObject_GetAttr(m, b, gh)
	a = m.M
	at = m8
	goto dg
dh:
	gj = m.Env.PyObject_Size(m, at)
	a = m.M
	if gj == -1 {
		U = f
		V = at
		W = 0
		X = 1285
		Y = d
		Z = e
		aa = g
		goto c
	}
	gk = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gk {
		goto aS
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gl
	if gl != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aS:
	s = m.Env.PyLong_FromSsize_t(m, gj)
	a = m.M
	if s == 0 {
		aB = 1285
		goto e
	}
	m9 = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[126])))
	na = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gn = *(*int32)(unsafe.Add(a, uint32(na)+72))
	if gn == 0 {
		goto di
	}
	nb = m.T0[gn].(func(*base.Module, int32, int32) int32)(m, b, gm)
	a = m.M
	u = nb
dj:
	gp = 1285
	gq = 0
	if u != 0 {
		goto dk
	}
	U = f
	V = s
	W = gq
	X = gp
	Y = d
	Z = e
	aa = g
	goto c
di:
	nc = m.Env.PyObject_GetAttr(m, b, gm)
	a = m.M
	u = nc
	goto dj
dk:
	nd = m.G5
	if s == nd {
		goto dl
	}
	ne = *(*int32)(unsafe.Add(a, uint32(u)+4))
	nf = m.G26
	if ne != nf {
		goto K
	}
	gr = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if 15 < uint32(gr) {
		goto dm
	}
	gs = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 15 < uint32(gs) {
		goto aT
	}
	ng = *(*int32)(unsafe.Add(a, uint32(u)+12))
	gt = ng * (1 - gs&3)
	if gt != 0 {
		goto dn
	}
	gu = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gu {
		v = s
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = gu + 1
	v = s
f:
	if v != 0 {
		goto c6
	}
	gy = s
	gz = u
	gA = gq
	gB = gp
	goto c2
dl:
	nn = m.G5
	no = m.Env.PyNumber_Subtract(m, nn, u)
	a = m.M
	v = no
	goto f
K:
	nm = Fn9668(m, s, u, 0)
	a = m.M
	v = nm
	goto f
aT:
	nk = m.G26
	gw = *(*int32)(unsafe.Add(a, uint32(nk)+48))
	if gw == 0 {
		goto K
	}
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+4))
	if gx == 0 {
		goto K
	}
	nl = m.T0[gx].(func(*base.Module, int32, int32) int32)(m, s, u)
	a = m.M
	v = nl
	goto f
dm:
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if nj&1 == 0 {
		goto aT
	}
	gv = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gv {
		v = s
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = gv + 1
	v = s
	goto f
dn:
	nh = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ni = m.Env.PyLong_FromSsize_t(m, nh*(1-gr&3)-gt)
	a = m.M
	v = ni
	goto f
c7:
	gH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gH {
		goto aU
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gI
	if gI != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aU:
	gJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gJ {
		goto aV
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gK
	if gK != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aV:
	np = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[133])))
	nq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gM = *(*int32)(unsafe.Add(a, uint32(nq)+72))
	if gM == 0 {
		goto do
	}
	nr = m.T0[gM].(func(*base.Module, int32, int32) int32)(m, b, gL)
	a = m.M
	t = nr
dp:
	if t != 0 {
		goto dq
	}
	dr = 1286
	goto H
do:
	ns = m.Env.PyObject_GetAttr(m, b, gL)
	a = m.M
	t = ns
	goto dp
dq:
	gN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gN {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = gN + 1
dr:
	gO = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[118])))
	de = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[119])))
	nu = *(*int32)(unsafe.Add(a, uint32(de)+12))
	aU = m.Env.X_PyDict_GetItem_KnownHash(m, nt, de, nu)
	a = m.M
	if aU == 0 {
		goto ds
	}
	gP = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gP {
		R = aU
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = gP + 1
	R = aU
aW:
	ny = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[122])))
	nz = *(*int32)(unsafe.Add(a, uint32(R)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(nz)+72))
	if gT == 0 {
		goto dt
	}
	nA = m.T0[gT].(func(*base.Module, int32, int32) int32)(m, R, gS)
	a = m.M
	aG = nA
du:
	if aG != 0 {
		goto dv
	}
	bY = t
	bZ = z
	b0 = t
	b1 = R
	b2 = 0
	b3 = 1286
	b4 = d
	b5 = e
	b6 = g
	goto o
ds:
	gQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if gQ == 0 {
		goto dw
	}
	nv = m.G15
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	nx = m.Env.PyErr_GivenExceptionMatches(m, gQ, nw)
	a = m.M
	if nx == 0 {
		goto aC
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dw:
	gR = Fn9486(m, de)
	a = m.M
	if gR == 0 {
		goto aC
	}
	R = gR
	goto aW
dt:
	nB = m.Env.PyObject_GetAttr(m, R, gS)
	a = m.M
	aG = nB
	goto du
dv:
	gU = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gU {
		goto aX
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gV
	if gV != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aG
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = z
	nC = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = t
	bN = m.Env.PyObject_VectorcallMethod(m, nD, c+64, int32(-2147483645), int32(0))
	a = m.M
	gW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gW {
		goto aY
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gX
	if gX != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aY:
	gY = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < gY {
		goto aZ
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = gZ
	if gZ != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aZ:
	g0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < g0 {
		goto a0
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = g1
	if g1 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
a0:
	g2 = 0
	if bN == 0 {
		ds = g2
		dt = 1286
		goto G
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < g3 {
		goto a1
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = g4
	if g4 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
a1:
	nE = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[135])))
	nF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g6 = *(*int32)(unsafe.Add(a, uint32(nF)+72))
	if g6 == 0 {
		goto dx
	}
	nG = m.T0[g6].(func(*base.Module, int32, int32) int32)(m, b, g5)
	a = m.M
	au = nG
dy:
	if au != 0 {
		goto dz
	}
	ds = g2
	dt = 1287
	goto G
dx:
	nH = m.Env.PyObject_GetAttr(m, b, g5)
	a = m.M
	au = nH
	goto dy
dz:
	av = Fn9665(m, au, z, 1)
	a = m.M
	if av == 0 {
		jS = au
		jT = 1287
		goto aE
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < g7 {
		goto a2
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = g8
	if g8 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
a2:
	nI = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[135])))
	nJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ha = *(*int32)(unsafe.Add(a, uint32(nJ)+76))
	if ha == 0 {
		goto dA
	}
	nK = m.T0[ha].(func(*base.Module, int32, int32, int32) int32)(m, b, g9, av)
	a = m.M
	hb = nK
dB:
	hc = 0
	if hc <= hb {
		goto dC
	}
	do = av
	dp = hc
	dq = 1287
	goto I
dA:
	nL = m.Env.PyObject_SetAttr(m, b, g9, av)
	a = m.M
	hb = nL
	goto dB
dC:
	hd = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < hd {
		goto a3
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = he
	if he != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
a3:
	nM = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[136])))
	nN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hg = *(*int32)(unsafe.Add(a, uint32(nN)+72))
	if hg == 0 {
		goto dD
	}
	nO = m.T0[hg].(func(*base.Module, int32, int32) int32)(m, b, hf)
	a = m.M
	aw = nO
dE:
	if aw != 0 {
		goto dF
	}
	dr = 1288
	goto H
dD:
	nP = m.Env.PyObject_GetAttr(m, b, hf)
	a = m.M
	aw = nP
	goto dE
dF:
	ax = Fn9665(m, aw, z, 1)
	a = m.M
	if ax == 0 {
		do = aw
		dp = 0
		dq = 1288
		goto I
	}
	hh = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < hh {
		goto a4
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = hi
	if hi != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
a4:
	nQ = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[136])))
	nR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hk = *(*int32)(unsafe.Add(a, uint32(nR)+76))
	if hk == 0 {
		goto dG
	}
	nS = m.T0[hk].(func(*base.Module, int32, int32, int32) int32)(m, b, hj, ax)
	a = m.M
	hl = nS
dH:
	hm = 0
	if hm <= hl {
		goto dI
	}
	jU = ax
	jV = 1288
	jW = hm
	goto aD
dG:
	nT = m.Env.PyObject_SetAttr(m, b, hj, ax)
	a = m.M
	hl = nT
	goto dH
dI:
	hn = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hn {
		goto a5
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ho
	if ho != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
a5:
	nU = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[135])))
	nV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hq = *(*int32)(unsafe.Add(a, uint32(nV)+72))
	if hq == 0 {
		goto dJ
	}
	nW = m.T0[hq].(func(*base.Module, int32, int32) int32)(m, b, hp)
	a = m.M
	ay = nW
dK:
	if ay != 0 {
		goto dL
	}
	dr = 1289
	goto H
dJ:
	nX = m.Env.PyObject_GetAttr(m, b, hp)
	a = m.M
	ay = nX
	goto dK
dL:
	nY = m.G1
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[125])))
	az = Fn9769(m, ay, nZ)
	a = m.M
	if az == 0 {
		jS = ay
		jT = 1289
		goto aE
	}
	hr = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < hr {
		goto a6
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = hs
	if hs != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
a6:
	n0 = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[137])))
	n1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hu = *(*int32)(unsafe.Add(a, uint32(n1)+76))
	if hu == 0 {
		goto dM
	}
	n2 = m.T0[hu].(func(*base.Module, int32, int32, int32) int32)(m, b, ht, az)
	a = m.M
	hv = n2
dN:
	hw = 0
	if hw <= hv {
		goto dO
	}
	do = az
	dp = hw
	dq = 1289
	goto I
dM:
	n3 = m.Env.PyObject_SetAttr(m, b, ht, az)
	a = m.M
	hv = n3
	goto dN
dO:
	hx = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < hx {
		goto a7
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = hy
	if hy != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
a7:
	n4 = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[125])))
	hz = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < hz {
		bO = df
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = hz + 1
	n5 = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[125])))
	bO = n6
dP:
	hA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hA {
		goto a8
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hB
	if hB != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
a8:
	hC = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[138])))
	hE = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[127])))
	n7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hF = *(*int32)(unsafe.Add(a, uint32(n7)+76))
	if hF == 0 {
		goto dQ
	}
	n8 = m.T0[hF].(func(*base.Module, int32, int32, int32) int32)(m, b, hE, hD)
	a = m.M
	hG = n8
dR:
	hH = 0
	if hH <= hG {
		goto dS
	}
	i = e
	j = bO
	k = c
	l = hH
	n = h
	o = 1292
	p = d
	q = g
	goto a
dQ:
	n9 = m.Env.PyObject_SetAttr(m, b, hE, hD)
	a = m.M
	hG = n9
	goto dR
dS:
	hI = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[125])))
	hK = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[126])))
	oa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hL = *(*int32)(unsafe.Add(a, uint32(oa)+76))
	if hL == 0 {
		goto dT
	}
	ob = m.T0[hL].(func(*base.Module, int32, int32, int32) int32)(m, b, hK, hJ)
	a = m.M
	hM = ob
dU:
	hN = 0
	if hM < hN {
		goto dV
	}
	J = bO
	goto d
dT:
	oc = m.Env.PyObject_SetAttr(m, b, hK, hJ)
	a = m.M
	hM = oc
	goto dU
dV:
	i = e
	j = bO
	k = c
	l = hN
	n = h
	o = 1293
	p = d
	q = g
	goto a
c5:
	od = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[133])))
	oe = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hP = *(*int32)(unsafe.Add(a, uint32(oe)+72))
	if hP == 0 {
		goto dW
	}
	of = m.T0[hP].(func(*base.Module, int32, int32) int32)(m, b, hO)
	a = m.M
	w = of
dX:
	if w == 0 {
		jR = dc
		goto aF
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hQ {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = hQ + 1
dY:
	oh = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[139])))
	oi = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hS = *(*int32)(unsafe.Add(a, uint32(oi)+72))
	if hS == 0 {
		goto dZ
	}
	oj = m.T0[hS].(func(*base.Module, int32, int32) int32)(m, b, hR)
	a = m.M
	aH = oj
d0:
	if aH != 0 {
		goto d1
	}
	bd = f
	be = 0
	bf = w
	bg = 1296
	bh = d
	bi = w
	bj = g
	bk = e
	goto h
dW:
	og = m.Env.PyObject_GetAttr(m, b, hO)
	a = m.M
	w = og
	goto dX
dZ:
	ok = m.Env.PyObject_GetAttr(m, b, hR)
	a = m.M
	aH = ok
	goto d0
d1:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aH
	ol = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = w
	bP = m.Env.PyObject_VectorcallMethod(m, om, c+64, int32(-2147483646), int32(0))
	a = m.M
	hT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hT {
		goto a9
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = hU
	if hU != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
a9:
	hV = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < hV {
		goto ba
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = hW
	if hW != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ba:
	hX = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hX {
		goto bb
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = hY
	if hY != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bb:
	dg = 0
	if bP == dg {
		jR = dg
		goto aF
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hZ {
		goto bc
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = h0
	if h0 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
bc:
	on = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[140])))
	oo = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h2 = *(*int32)(unsafe.Add(a, uint32(oo)+72))
	if h2 == 0 {
		goto d2
	}
	op = m.T0[h2].(func(*base.Module, int32, int32) int32)(m, b, h1)
	a = m.M
	af = op
d3:
	if af != 0 {
		goto d4
	}
	i = e
	j = f
	k = c
	l = dg
	n = h
	o = 1297
	p = d
	q = g
	goto a
d2:
	oq = m.Env.PyObject_GetAttr(m, b, h1)
	a = m.M
	af = oq
	goto d3
d4:
	or = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[141])))
	os = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h4 = *(*int32)(unsafe.Add(a, uint32(os)+76))
	if h4 == 0 {
		goto d5
	}
	ot = m.T0[h4].(func(*base.Module, int32, int32, int32) int32)(m, b, h3, af)
	a = m.M
	h5 = ot
d6:
	h6 = 0
	if h6 <= h5 {
		goto d7
	}
	U = f
	V = af
	W = h6
	X = 1297
	Y = d
	Z = e
	aa = g
	goto c
d5:
	ou = m.Env.PyObject_SetAttr(m, b, h3, af)
	a = m.M
	h5 = ou
	goto d6
d7:
	h7 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < h7 {
		goto bd
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = h8
	if h8 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bd:
	ov = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[142])))
	ow = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ia = *(*int32)(unsafe.Add(a, uint32(ow)+72))
	if ia == 0 {
		goto d8
	}
	ox = m.T0[ia].(func(*base.Module, int32, int32) int32)(m, b, h9)
	a = m.M
	ag = ox
d9:
	if ag != 0 {
		goto ea
	}
	aB = 1298
	goto e
d8:
	oy = m.Env.PyObject_GetAttr(m, b, h9)
	a = m.M
	ag = oy
	goto d9
ea:
	oz = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[132])))
	oA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ic = *(*int32)(unsafe.Add(a, uint32(oA)+76))
	if ic == 0 {
		goto eb
	}
	oB = m.T0[ic].(func(*base.Module, int32, int32, int32) int32)(m, b, ib, ag)
	a = m.M
	id = oB
ec:
	ie = 0
	if ie <= id {
		goto ed
	}
	U = f
	V = ag
	W = ie
	X = 1298
	Y = d
	Z = e
	aa = g
	goto c
eb:
	oC = m.Env.PyObject_SetAttr(m, b, ib, ag)
	a = m.M
	id = oC
	goto ec
ed:
	ig = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ig {
		goto be
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ih
	if ih != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
be:
	oD = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[143])))
	oE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ij = *(*int32)(unsafe.Add(a, uint32(oE)+72))
	if ij == 0 {
		goto ee
	}
	oF = m.T0[ij].(func(*base.Module, int32, int32) int32)(m, b, ii)
	a = m.M
	ah = oF
ef:
	if ah != 0 {
		goto eg
	}
	aB = 1299
	goto e
ee:
	oG = m.Env.PyObject_GetAttr(m, b, ii)
	a = m.M
	ah = oG
	goto ef
eg:
	oH = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(oH)+uint32(_consts[136])))
	oI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	il = *(*int32)(unsafe.Add(a, uint32(oI)+76))
	if il == 0 {
		goto eh
	}
	oJ = m.T0[il].(func(*base.Module, int32, int32, int32) int32)(m, b, ik, ah)
	a = m.M
	im = oJ
ei:
	in = 0
	if in <= im {
		goto ej
	}
	U = f
	V = ah
	W = in
	X = 1299
	Y = d
	Z = e
	aa = g
	goto c
eh:
	oK = m.Env.PyObject_SetAttr(m, b, ik, ah)
	a = m.M
	im = oK
	goto ei
ej:
	io = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < io {
		goto bf
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ip
	if ip != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bf:
	oL = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[121])))
	oM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ir = *(*int32)(unsafe.Add(a, uint32(oM)+72))
	if ir == 0 {
		goto ek
	}
	oN = m.T0[ir].(func(*base.Module, int32, int32) int32)(m, b, iq)
	a = m.M
	ai = oN
el:
	if ai != 0 {
		goto em
	}
	aB = 1300
	goto e
ek:
	oO = m.Env.PyObject_GetAttr(m, b, iq)
	a = m.M
	ai = oO
	goto el
em:
	oP = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[135])))
	oQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	it = *(*int32)(unsafe.Add(a, uint32(oQ)+76))
	if it == 0 {
		goto en
	}
	oR = m.T0[it].(func(*base.Module, int32, int32, int32) int32)(m, b, is, ai)
	a = m.M
	iu = oR
eo:
	iv = 0
	if iv <= iu {
		goto ep
	}
	U = f
	V = ai
	W = iv
	X = 1300
	Y = d
	Z = e
	aa = g
	goto c
en:
	oS = m.Env.PyObject_SetAttr(m, b, is, ai)
	a = m.M
	iu = oS
	goto eo
ep:
	iw = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < iw {
		goto bg
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ix
	if ix != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bg:
	iy = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[138])))
	iA = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[127])))
	oT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iB = *(*int32)(unsafe.Add(a, uint32(oT)+76))
	if iB == 0 {
		goto eq
	}
	oU = m.T0[iB].(func(*base.Module, int32, int32, int32) int32)(m, b, iA, iz)
	a = m.M
	iC = oU
er:
	iD = 0
	if iD <= iC {
		goto es
	}
	i = e
	j = f
	k = c
	l = iD
	n = h
	o = 1301
	p = d
	q = g
	goto a
eq:
	oV = m.Env.PyObject_SetAttr(m, b, iA, iz)
	a = m.M
	iC = oV
	goto er
es:
	iE = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[125])))
	iG = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[126])))
	oW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iH = *(*int32)(unsafe.Add(a, uint32(oW)+76))
	if iH == 0 {
		goto et
	}
	oX = m.T0[iH].(func(*base.Module, int32, int32, int32) int32)(m, b, iG, iF)
	a = m.M
	iI = oX
eu:
	dh = 0
	if dh <= iI {
		goto ev
	}
	i = e
	j = f
	k = c
	l = dh
	n = h
	o = 1302
	p = d
	q = g
	goto a
et:
	oY = m.Env.PyObject_SetAttr(m, b, iG, iF)
	a = m.M
	iI = oY
	goto eu
ev:
	oZ = m.G1
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[144])))
	S = Fn9465(m, o0)
	a = m.M
	if S == 0 {
		i = e
		j = f
		k = c
		l = dh
		n = h
		o = 1303
		p = d
		q = g
		goto a
	}
	o1 = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[129])))
	o2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iK = *(*int32)(unsafe.Add(a, uint32(o2)+72))
	if iK == 0 {
		goto ew
	}
	o3 = m.T0[iK].(func(*base.Module, int32, int32) int32)(m, b, iJ)
	a = m.M
	aI = o3
ex:
	if aI != 0 {
		goto ey
	}
	jY = S
	jZ = 0
	j0 = 1303
	goto aB
ew:
	o4 = m.Env.PyObject_GetAttr(m, b, iJ)
	a = m.M
	aI = o4
	goto ex
ey:
	o5 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	o6 = m.G28
	if o5 == o6 {
		goto ez
	}
	aV = S
	iP = c + 68
	dk = 0
	iQ = -2147483647
eA:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = dk
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aI
	aA = Fn9476(m, aV, iP, iQ)
	a = m.M
	Fn9445(m, dk)
	a = m.M
	iR = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < iR {
		goto bh
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = iS
	if iS != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bh:
	iT = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < iT {
		goto bi
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = iU
	if iU != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bi:
	if aA != 0 {
		goto eB
	}
	aB = 1303
	goto e
ez:
	di = *(*int32)(unsafe.Add(a, uint32(S)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(S)+12))
	iL = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < iL {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = iL + 1
eC:
	iM = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < iM {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(di))) = iM + 1
eD:
	iN = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < iN {
		goto bj
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = iO
	if iO != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bj:
	aV = di
	iP = c + 64
	dk = dj
	iQ = 2
	goto eA
eB:
	o7 = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[145])))
	o8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iW = *(*int32)(unsafe.Add(a, uint32(o8)+76))
	if iW == 0 {
		goto eE
	}
	o9 = m.T0[iW].(func(*base.Module, int32, int32, int32) int32)(m, b, iV, aA)
	a = m.M
	iX = o9
eF:
	iY = 0
	if iY <= iX {
		goto eG
	}
	U = f
	V = aA
	W = iY
	X = 1303
	Y = d
	Z = e
	aa = g
	goto c
eE:
	pa = m.Env.PyObject_SetAttr(m, b, iV, aA)
	a = m.M
	iX = pa
	goto eF
eG:
	iZ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < iZ {
		goto bk
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = i0
	if i0 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bk:
	pb = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[137])))
	pc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i2 = *(*int32)(unsafe.Add(a, uint32(pc)+76))
	if i2 == 0 {
		goto eH
	}
	pd = m.G12
	pe = m.T0[i2].(func(*base.Module, int32, int32, int32) int32)(m, b, i1, pd)
	a = m.M
	i3 = pe
eI:
	dl = 0
	if dl <= i3 {
		goto eJ
	}
	i = e
	j = f
	k = c
	l = dl
	n = h
	o = 1304
	p = d
	q = g
	goto a
eH:
	pf = m.G12
	pg = m.Env.PyObject_SetAttr(m, b, i1, pf)
	a = m.M
	i3 = pg
	goto eI
eJ:
	i4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i4 {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = i4 + 1
eK:
	i5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < i5 {
		goto bl
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = i6
	if i6 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bl:
	ph = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[131])))
	pi = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i8 = *(*int32)(unsafe.Add(a, uint32(pi)+72))
	if i8 == 0 {
		goto eL
	}
	pj = m.T0[i8].(func(*base.Module, int32, int32) int32)(m, b, i7)
	a = m.M
	aJ = pj
eM:
	if aJ != 0 {
		goto eN
	}
	jP = dl
	jQ = 1306
	goto aG
eL:
	pk = m.Env.PyObject_GetAttr(m, b, i7)
	a = m.M
	aJ = pk
	goto eM
eN:
	i9 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < i9 {
		goto bm
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ja
	if ja != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bm:
	pl = m.G5
	if aJ == pl {
		J = e
		goto d
	}
	jb = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < jb {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = jb + 1
eO:
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = dm
	pm = m.G1
	pn = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = b
	bQ = m.Env.PyObject_VectorcallMethod(m, pn, c+64, int32(-2147483647), dm)
	a = m.M
	jc = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < jc {
		goto bn
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = jd
	if jd != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
bn:
	if bQ == 0 {
		jP = dm
		jQ = 1307
		goto aG
	}
	je = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < je {
		J = e
		goto d
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = jf
	if jf != 0 {
		J = e
		goto d
	}
	jg = bQ
	jh = e
	goto aI
aH:
	i = e
	j = jN
	k = c
	l = jO
	n = h
	o = 1309
	p = d
	q = g
	goto a
cO:
	jI = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < jI {
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = jI + 1
eP:
	jJ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = jJ
	pz = m.G1
	pA = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = b
	jK = m.Env.PyObject_VectorcallMethod(m, pA, c+64, int32(-2147483647), jJ)
	a = m.M
	jL = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < jL {
		goto bo
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = jM
	if jM != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
bo:
	if jK == 0 {
		goto eQ
	}
	bu = e
	bv = r
	aj = c
	bw = T
	bx = jK
	by = d
	bz = g
	goto bC
cQ:
	pt = m.Env.PyObject_GetAttr(m, b, jm)
	a = m.M
	E = pt
	goto cR
cS:
	jq = 0
	jr = Fn9771(m, r, E)
	a = m.M
	if !(jq <= jr) {
		b7 = E
		b8 = r
		aX = r
		b9 = 0
		ca = jq
		cb = T
		cc = jo
		cd = d
		ce = e
		cf = g
		goto A
	}
	if jr == 0 {
		goto eR
	}
	js = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < js {
		goto eS
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = js + 1
eS:
	pu = *(*int32)(unsafe.Add(a, uint32(E)))
	dn = pu
	bR = r
eT:
	if 1073741823 < dn {
		x = bR
		goto L
	}
	jv = dn + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = jv
	if jv != 0 {
		x = bR
		goto L
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	x = bR
L:
	jw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < jw {
		goto bp
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = jx
	if jx != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bp:
	aW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aW {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aW + 1
	if aW == 1073741823 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aW
	if aW != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
M:
	if T == 0 {
		goto N
	}
	jy = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < jy {
		goto N
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = jz
	if jz != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
N:
	jA = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < jA {
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = jA + 1
eU:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = x
	pv = m.G1
	pw = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = b
	bS = m.Env.PyObject_VectorcallMethod(m, pw, c+64, int32(-2147483646), int32(0))
	a = m.M
	jB = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < jB {
		goto bq
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = jC
	if jC != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
bq:
	if bS != 0 {
		goto eV
	}
	i = e
	j = r
	k = c
	l = x
	n = h
	o = 1311
	p = d
	q = g
	goto a
eR:
	jt = *(*int32)(unsafe.Add(a, uint32(E)))
	if !(jt <= 1073741823) {
		x = E
		goto L
	}
	ju = jt + 1
	*(*int32)(unsafe.Add(a, uint32(E))) = ju
	dn = ju
	bR = E
	goto eT
eV:
	jD = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < jD {
		goto br
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = jE
	if jE != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
br:
	bT = Fn9665(m, r, x, 1)
	a = m.M
	if bT == 0 {
		i = e
		j = r
		k = c
		l = x
		n = h
		o = 1312
		p = d
		q = g
		goto a
	}
	jF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < jF {
		goto bs
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = jG
	if jG != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bs:
	px = m.G1
	py = *(*int32)(unsafe.Add(a, uint32(px)+uint32(_consts[125])))
	jH = Fn9666(m, bT, py)
	a = m.M
	if jH < 0 {
		jN = bT
		jO = x
		goto aH
	}
	jk = jH
	r = bT
	T = x
	goto cN
eQ:
	i = e
	j = r
	k = c
	l = T
	n = h
	o = 1314
	p = d
	q = g
	goto a
bN:
	bd = a6
	be = a8
	bf = a7
	bg = a9
	bh = ba
	bi = 0
	bj = bc
	bk = bb
	goto h
}
