//go:build !arm64 && !amd64

package p41

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p40"
	"unsafe"
)

func Fn648(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var lB, c, fj, lC, cG, fk, dY, fl, dZ, fm, lD, lE, d0, fn, d1, fo int32
	var cH, lF, lG, lH, lI, lJ, fp, d2, d3, fq, lK, fr, fs, d4, aG, aH int32
	var lL, lM, lN, lO, ft, u, h, cI, G, lP, d5, W, lQ, fu, d6, fv int32
	var d7, fw, lR, X, w, x, fx, fy, lS, lT, bF, fz, fA, fB, fC, fD int32
	var fE, fF, fG, L, fH, bG, fI, bH, fJ, C, s, fK, lU, d8, lV, bI int32
	var fL, fM, lW, lX, lY, fN, t, lZ, l4, l5, l6, fO, l7, fP, d9, fQ int32
	var ea, eb, fR, fS, ec, fT, l8, bJ, fU, ed, ee, fV, l9, fW, ef, aI int32
	var ma, mb, mc, cJ, eg, fX, eh, fY, md, fZ, ei, f0, me, f1, bK, ej int32
	var mf, cK, f2, f3, mg, mh, cL, f4, f5, f6, f7, f8, f9, ek, cM, ga int32
	var gb, gc, gd, ge, cN, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq int32
	var cO, gr, gs, gt, gu, gv, gw, gx, N, gy, i, gz, el, mi, mj, O int32
	var gA, gB, bL, gC, gD, gE, mk, ml, mm, mn, mo, em, gF, mp, mq, v int32
	var gG, gH, gI, gJ, mr, ms, gK, gL, cP, gM, mt, gN, en, gO, gP, bM int32
	var mu, mv, mw, mx, eo, gQ, gR, gS, my, mz, mA, cQ, gT, ep, gU, eq int32
	var gV, gW, bN, bO, gX, gY, y, gZ, g0, mB, er, Y, bP, g1, mC, mD int32
	var Z, g2, g3, g4, g5, g6, b, d, g7, mE, g8, mF, mG, mH, mI, bQ int32
	var es, g9, ha, mJ, hb, mK, mL, mM, mN, mO, hc, mP, hd, mQ, bR, he int32
	var mR, hf, mS, hg, mT, mU, mV, bS, et, hh, hi, mW, hj, mX, mY, mZ int32
	var m0, m1, hk, m2, hl, m3, bT, hm, m4, hn, m5, ho, m6, m7, m8, bU int32
	var eu, hp, hq, m9, hr, na, nb, nc, nd, ne, hs, nf, ht, ng, bV, hu int32
	var hv, nh, hw, ni, nj, nk, hx, hy, nl, nm, nn, cR, hz, hA, no, aa int32
	var np, hB, nq, ev, nr, bW, hC, hD, ns, nt, nu, hE, H, nv, hF, nw int32
	var hG, nx, ny, I, ew, ex, ey, ez, eA, hH, hI, hJ, nz, nA, bX, bY int32
	var hK, hL, eB, eC, hM, hN, ab, P, cS, cT, eD, bZ, hO, hP, hQ, hR int32
	var hS, eE, hT, hU, hV, b0, hW, hX, nB, nC, nD, b1, eF, hY, eG, hZ int32
	var h0, h1, h2, b2, h3, eH, eI, eJ, nE, nF, eK, h4, nG, nH, eL, h5 int32
	var nI, nJ, b3, h6, cU, h7, nK, nL, nM, h8, nN, nO, eM, Q, h9, aJ int32
	var ia, ib, ic, id, ie, ig, nP, nQ, nR, ih, ii, nS, nT, cV, nU, aK int32
	var ac, eN, eO, ij, ik, b4, nV, nW, nX, il, nY, nZ, eP, im, cW, in int32
	var io, ip, j, n0, eQ, n1, iq, n2, ir, is, z, A, eR, it, n3, iu int32
	var iv, n4, n5, iw, n6, ix, iy, n7, n8, iz, n9, iA, iB, iC, oa, ob int32
	var iD, iE, oc, iF, od, iG, oe, iH, of, og, oh, oi, oj, ok, ol, om int32
	var on, oo, op, D, b5, iI, iJ, oq, eS, iK, or, os, e, f, aL, g int32
	var ot, iL, ou, iM, ov, ow, aM, iN, iO, iP, ox, oy, iQ, oz, iR, oA int32
	var oB, ad, iS, iT, iU, iV, oC, oD, R, oE, iW, oF, iX, oG, oH, E int32
	var iY, iZ, oI, i0, oJ, i1, oK, oL, ae, i2, i3, i4, i5, i6, i7, i8 int32
	var eT, oM, oN, eU, eV, i9, ja, jb, jc, aN, jd, je, cX, oO, af, jf int32
	var b6, jg, jh, ji, jj, jk, jl, eW, jm, jn, jo, jp, eX, jq, jr, eY int32
	var js, oP, jt, oQ, ju, oR, oS, aO, jv, jw, jx, oT, oU, jy, oV, jz int32
	var oW, oX, ag, jA, jB, jC, jD, oY, oZ, S, o0, jE, o1, jF, o2, o3 int32
	var F, jG, jH, o4, jI, o5, jJ, o6, o7, ah, o8, o9, eZ, e0, jK, jL int32
	var jM, jN, cY, jO, jP, aP, pa, ai, jQ, b7, jR, jS, jT, jU, jV, jW int32
	var e1, jX, jY, jZ, j0, e2, j1, j2, e3, j3, pb, j4, pc, j5, pd, pe int32
	var aQ, j6, j7, j8, pf, pg, j9, ph, ka, pi, pj, aR, kb, kc, pk, pl int32
	var kd, pm, ke, pn, po, T, pp, kf, pq, kg, pr, ps, aj, B, cZ, kh int32
	var ki, kj, kk, kl, pt, pu, U, pv, km, pw, kn, px, py, J, e4, ko int32
	var kp, pz, pA, e5, e6, kq, kr, ks, kt, ku, kv, c0, aS, pB, ak, kw int32
	var b8, kx, ky, kz, kA, kB, kC, kD, e7, kE, kF, kG, kH, c1, c2, c3 int32
	var c4, c5, c6, k, l, n, o, p, q, r, kI, e8, kJ, kK, kL, kM int32
	var kN, kO, kP, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj int32
	var kQ, kR, b9, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int32
	var kS, kT, e9, fa, fb, fc, fd, kU, kV, kW, kX, kY, dk, fe, a6, a7 int32
	var a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, kZ, k0, k1, pC int32
	var k2, k3, pD, pE, pF, al, ff, fg, V, am, an, ao, ap, aq, ar, as int32
	var at, au, av, aw, ax, ay, k4, k5, bk, bl, bm, bn, bo, bp, bq, br int32
	var bs, bt, bu, bv, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw int32
	var k6, k7, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, dx, dy, dz int32
	var dA, dB, dC, dD, dE, dF, dG, dH, k8, k9, cl, cm, cn, co, cp, cq int32
	var cr, cs, ct, cu, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, la, lb int32
	var cv, cw, cx, cy, cz, cA, cB, cC, dS, lc, fh, bw, bx, by, bz, bA int32
	var bB, bC, bD, bE, ld, le, az, K, aA, aB, aC, aD, aE, aF, lf, lg int32
	var lh, li, lj, lk, ll, lm, ln, lo, lp, lq, dT, lr, ls, dU, lt, lu int32
	var cD, dV, pG, pH, pI, dW, lv, lw, dX, lx, ly, lz, cE, cF int32
	var pJ int64
	var lA, fi, pK float64
	_, _, _, _, _, _, _, _ = lH, mh, mo, mx, mA, on, pF, pI
	lB = m.G0
	c = lB - 160
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = 0
	fj = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = lC
	pJ = *(*int64)(unsafe.Add(a, uint32(fj)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = pJ
	if l3 == 0 {
		goto ar
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cG < 0 {
		goto n
	}
	if cG == 0 {
		goto ar
	}
	fk = l1 + l2<<2
	switch l2 {
	case 0:
		goto bz
	case 1:
		goto as
	case 2:
		goto bA
	default:
	}
bB:
	*(*int32)(unsafe.Add(a, uint32(c+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 2
	cH = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = cH + 44600
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = cH + 2681
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = cH + 18628
	lF = m.G13
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	lH = m.Env.PyErr_Format(m, lG, cH+88888, c+80)
	a = m.M
o:
	dX = *(*int32)(unsafe.Add(a, uint32(c)+156))
	if dX == 0 {
		goto G
	}
	lx = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < lx {
		goto G
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = ly
	if ly != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
G:
	lz = m.G1
	Fn363(m, lz+44376, 702, lz+1587)
	a = m.M
	cE = c
	cF = 0
p:
	m.G0 = cE + 160
	return cF
n:
	dW = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if dW == 0 {
		goto o
	}
	lv = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < lv {
		goto o
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = lw
	if lw != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
	goto o
g:
	*(*int32)(unsafe.Add(a, uint32(c+128))) = cD
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = 2
	dV = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = dV + 44600
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = dV + 2681
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = dV + 18628
	pG = m.G13
	pH = *(*int32)(unsafe.Add(a, uint32(pG)))
	pI = m.Env.PyErr_Format(m, pH, dV+88888, c+112)
	a = m.M
	goto n
bC:
	cD = aG + 2
	goto g
bD:
	cD = aG + 3
	goto g
q:
	u = *(*int32)(unsafe.Add(a, uint32(c)+156))
	h = *(*int32)(unsafe.Add(a, uint32(c)+152))
	cI = c + 140
	G = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	lP = *(*int32)(unsafe.Add(a, uint32(G)+92))
	d5 = lP
bE:
	W = *(*int32)(unsafe.Add(a, uint32(d5)))
	if W == 0 {
		goto bF
	}
	lQ = m.G5
	if W != lQ {
		goto bG
	}
bF:
	fu = *(*int32)(unsafe.Add(a, uint32(d5)+4))
	if fu != 0 {
		d5 = fu
		goto bE
	}
	d6 = 0
	X = d6
	w = d6
	x = d6
bH:
	fx = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fx {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = fx + 1
bI:
	fy = 0
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = fy
	lS = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = u
	bF = m.Env.PyObject_VectorcallMethod(m, lT, c+136, int32(-2147483647), fy)
	a = m.M
	fz = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fz {
		goto at
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fA
	if fA != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
at:
	if bF == 0 {
		goto bJ
	}
	if w == 0 {
		goto H
	}
	fB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fB {
		goto H
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fC
	if fC != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
H:
	if X == 0 {
		goto I
	}
	fD = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fD {
		goto I
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fE
	if fE != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
I:
	if x == 0 {
		i = bF
		goto e
	}
	fF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fF {
		i = bF
		goto e
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fG
	if fG != 0 {
		i = bF
		goto e
	}
	gy = bF
bK:
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	i = gy
e:
	gz = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gz {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = gz + 1
bL:
	el = 0
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = el
	mi = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = i
	O = m.Env.PyObject_VectorcallMethod(m, mj, c+136, int32(-2147483647), el)
	a = m.M
	gA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gA {
		goto au
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gB
	if gB != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
au:
	if O != 0 {
		goto bM
	}
	bL = 0
	k = bL
	l = 708
	n = el
	o = bL
	p = bL
	q = bL
	r = bL
a:
	kI = m.G1
	Fn363(m, kI+44376, l, kI+1587)
	a = m.M
	bw = k
	bx = c
	by = 0
	bz = i
	bA = n
	bB = o
	bC = p
	bD = q
	bE = r
J:
	ld = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < ld {
		az = bw
		K = bx
		aA = by
		aB = bA
		aC = bB
		aD = bC
		aE = bD
		aF = bE
		goto K
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = le
	if le != 0 {
		az = bw
		K = bx
		aA = by
		aB = bA
		aC = bB
		aD = bC
		aE = bD
		aF = bE
		goto K
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	az = bw
	K = bx
	aA = by
	aB = bA
	aC = bB
	aD = bC
	aE = bD
	aF = bE
K:
	if aF == 0 {
		goto L
	}
	lf = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < lf {
		goto L
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = lg
	if lg != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
L:
	if az == 0 {
		goto M
	}
	lh = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < lh {
		goto M
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = li
	if li != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
M:
	if aC == 0 {
		goto N
	}
	lj = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < lj {
		goto N
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = lk
	if lk != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
N:
	if aE == 0 {
		goto O
	}
	ll = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ll {
		goto O
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = lm
	if lm != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
O:
	if aD == 0 {
		goto P
	}
	ln = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ln {
		goto P
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = lo
	if lo != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
P:
	if aB == 0 {
		goto Q
	}
	lp = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < lp {
		goto Q
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = lq
	if lq != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
Q:
	dT = *(*int32)(unsafe.Add(a, uint32(K)+152))
	if dT == 0 {
		goto R
	}
	lr = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < lr {
		goto R
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = ls
	if ls != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
R:
	dU = *(*int32)(unsafe.Add(a, uint32(K)+156))
	if dU == 0 {
		cE = K
		cF = aA
		goto p
	}
	lt = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < lt {
		cE = K
		cF = aA
		goto p
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = lu
	if lu != 0 {
		cE = K
		cF = aA
		goto p
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
	cE = K
	cF = aA
	goto p
av:
	fp = (2 - l2) & 3
	if fp == 0 {
		d4 = l2
		goto bN
	}
	d2 = l2
	d3 = c + 152 + l2<<2
	fq = fp
bO:
	lK = *(*int32)(unsafe.Add(a, uint32(d3)))
	if lK == 0 {
		cD = d2
		goto g
	}
	fr = d2 + 1
	fs = fq + -1
	if fs != 0 {
		d2 = fr
		d3 = d3 + 4
		fq = fs
		goto bO
	}
	d4 = fr
bN:
	if uint32(l2+1) < 3 {
		goto q
	}
	aG = d4
	aH = c + 152 + d4<<2
bP:
	lL = *(*int32)(unsafe.Add(a, uint32(aH)))
	if lL == 0 {
		cD = aG
		goto g
	}
	lM = *(*int32)(unsafe.Add(a, uint32(aH+4)))
	if lM != 0 {
		goto bQ
	}
	cD = aG + 1
	goto g
bz:
	lI = m.G1
	lJ = Fn574(m, l3, fk, c+136, c+152, l2, cG, lI+44600)
	a = m.M
	if lJ < 0 {
		goto n
	}
	goto av
ar:
	if l2 != 2 {
		goto bB
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	fn = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < fn {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(d0))) = fn + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < fo {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(d1))) = fo + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = d1
	goto q
as:
	dZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	fm = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < fm {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(dZ))) = fm + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = dZ
	lD = m.G1
	lE = Fn574(m, l3, fk, c+136, c+152, l2, cG, lD+44600)
	a = m.M
	if lE < 0 {
		goto n
	}
	if 1 < uint32(l2) {
		goto q
	}
	goto av
bA:
	dY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < fl {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(dY))) = fl + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = dY
	goto as
bQ:
	lN = *(*int32)(unsafe.Add(a, uint32(aH+8)))
	if lN == 0 {
		goto bC
	}
	lO = *(*int32)(unsafe.Add(a, uint32(aH+12)))
	if lO == 0 {
		goto bD
	}
	ft = aG + 4
	if ft != 2 {
		aG = ft
		aH = aH + 16
		goto bP
	}
	goto q
bG:
	fv = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fv {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = fv + 1
bV:
	d7 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < fw {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(d7))) = fw + 1
bW:
	lR = m.Env.PyException_GetTraceback(m, W)
	a = m.M
	X = W
	w = d7
	x = lR
	goto bH
r:
	lc = m.G1
	Fn363(m, lc+44376, dS, lc+1587)
	a = m.M
	fh = 0
	if cx == fh {
		az = cv
		K = cw
		aA = fh
		aB = cy
		aC = cz
		aD = cA
		aE = cB
		aF = cC
		goto K
	}
	bw = cv
	bx = cw
	by = fh
	bz = cx
	bA = cy
	bB = cz
	bC = cA
	bD = cB
	bE = cC
	goto J
aw:
	la = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < la {
		cv = dI
		cw = dJ
		cx = dK
		cy = dL
		cz = dM
		cA = dN
		cB = dO
		cC = dP
		dS = dQ
		goto r
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = lb
	if lb != 0 {
		cv = dI
		cw = dJ
		cx = dK
		cy = dL
		cz = dM
		cA = dN
		cB = dO
		cC = dP
		dS = dQ
		goto r
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
	cv = dI
	cw = dJ
	cx = dK
	cy = dL
	cz = dM
	cA = dN
	cB = dO
	cC = dP
	dS = dQ
	goto r
s:
	if cu == 0 {
		cv = cl
		cw = cm
		cx = cn
		cy = co
		cz = cp
		cA = cq
		cB = cr
		cC = cs
		dS = ct
		goto r
	}
	dI = cl
	dJ = cm
	dK = cn
	dL = co
	dM = cp
	dN = cq
	dO = cr
	dP = cs
	dQ = ct
	dR = cu
	goto aw
ax:
	k8 = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < k8 {
		cl = dx
		cm = dy
		cn = dz
		co = dA
		cp = dB
		cq = dC
		cr = dD
		cs = dE
		ct = dF
		cu = dH
		goto s
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = k9
	if k9 != 0 {
		cl = dx
		cm = dy
		cn = dz
		co = dA
		cp = dB
		cq = dC
		cr = dD
		cs = dE
		ct = dF
		cu = dH
		goto s
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
	cl = dx
	cm = dy
	cn = dz
	co = dA
	cp = dB
	cq = dC
	cr = dD
	cs = dE
	ct = dF
	cu = dH
	goto s
t:
	if cj == 0 {
		cl = ca
		cm = cb
		cn = cc
		co = cd
		cp = ce
		cq = cf
		cr = cg
		cs = ch
		ct = ci
		cu = ck
		goto s
	}
	dx = ca
	dy = cb
	dz = cc
	dA = cd
	dB = ce
	dC = cf
	dD = cg
	dE = ch
	dF = ci
	dG = cj
	dH = ck
	goto ax
ay:
	k6 = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < k6 {
		ca = dl
		cb = dn
		cc = do
		cd = dp
		ce = dq
		cf = dr
		cg = ds
		ch = dt
		ci = du
		cj = dv
		ck = dw
		goto t
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = k7
	if k7 != 0 {
		ca = dl
		cb = dn
		cc = do
		cd = dp
		ce = dq
		cf = dr
		cg = ds
		ch = dt
		ci = du
		cj = dv
		ck = dw
		goto t
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
	ca = dl
	cb = dn
	cc = do
	cd = dp
	ce = dq
	cf = dr
	cg = ds
	ch = dt
	ci = du
	cj = dv
	ck = dw
	goto t
h:
	if bl == 0 {
		ca = bk
		cb = bm
		cc = bn
		cd = bo
		ce = bp
		cf = bq
		cg = br
		ch = bs
		ci = bt
		cj = bu
		ck = bv
		goto t
	}
	dl = bk
	dm = bl
	dn = bm
	do = bn
	dp = bo
	dq = bp
	dr = bq
	ds = br
	dt = bs
	du = bt
	dv = bu
	dw = bv
	goto ay
i:
	k4 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < k4 {
		bk = am
		bl = ao
		bm = ap
		bn = aq
		bo = ar
		bp = as
		bq = at
		br = au
		bs = av
		bt = aw
		bu = ax
		bv = ay
		goto h
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = k5
	if k5 != 0 {
		bk = am
		bl = ao
		bm = ap
		bn = aq
		bo = ar
		bp = as
		bq = at
		br = au
		bs = av
		bt = aw
		bu = ax
		bv = ay
		goto h
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	bk = am
	bl = ao
	bm = ap
	bn = aq
	bo = ar
	bp = as
	bq = at
	br = au
	bs = av
	bt = aw
	bu = ax
	bv = ay
	goto h
S:
	V = 0
	am = V
	an = v
	ao = ff
	ap = c
	aq = i
	ar = V
	as = V
	at = V
	au = V
	av = V
	aw = fg
	ax = V
	ay = V
	goto i
az:
	k0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < k0 {
		goto aA
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = k1
	if k1 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aA:
	pC = Fn373(m)
	a = m.M
	if pC != 0 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = kZ
	k2 = m.G1
	if Y != 0 {
		goto bY
	}
	k3 = 18628
bZ:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = k2 + k3
	pD = m.G38
	pE = *(*int32)(unsafe.Add(a, uint32(pD)))
	pF = m.Env.PyErr_Format(m, pE, k2+37992, c+64)
	a = m.M
bX:
	al = 0
	bk = al
	bl = Y
	bm = c
	bn = i
	bo = al
	bp = al
	bq = al
	br = al
	bs = al
	bt = 708
	bu = al
	bv = 0
	goto h
j:
	if a8 == 0 {
		bk = a7
		bl = a9
		bm = ba
		bn = bb
		bo = bc
		bp = bd
		bq = be
		br = bf
		bs = bg
		bt = bh
		bu = bi
		bv = bj
		goto h
	}
	am = a7
	an = a8
	ao = a9
	ap = ba
	aq = bb
	ar = bc
	as = bd
	at = be
	au = bf
	av = bg
	aw = bh
	ax = bi
	ay = bj
	goto i
T:
	a6 = 0
	a7 = b
	a8 = b
	a9 = a6
	ba = c
	bb = i
	bc = a6
	bd = a6
	be = a6
	bf = fe
	bg = d
	bh = 709
	bi = a6
	bj = a6
	goto j
aB:
	dk = 0
	am = b
	an = kU
	ao = kV
	ap = c
	aq = i
	ar = dk
	as = dk
	at = dk
	au = dk
	av = d
	aw = kW
	ax = kX
	ay = kY
	goto i
U:
	fd = 0
	kU = j
	kV = fd
	kW = 714
	kX = fd
	kY = fd
	goto aB
V:
	fc = 0
	am = b
	an = e9
	ao = fa
	ap = c
	aq = i
	ar = fc
	as = e
	at = g
	au = f
	av = d
	aw = fb
	ax = fc
	ay = fc
	goto i
u:
	kS = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < kS {
		a7 = aT
		a8 = aU
		a9 = aV
		ba = c
		bb = aW
		bc = aX
		bd = aY
		be = aZ
		bf = a0
		bg = a2
		bh = a3
		bi = a4
		bj = a5
		goto j
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = kT
	if kT != 0 {
		a7 = aT
		a8 = aU
		a9 = aV
		ba = c
		bb = aW
		bc = aX
		bd = aY
		be = aZ
		bf = a0
		bg = a2
		bh = a3
		bi = a4
		bj = a5
		goto j
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	a7 = aT
	a8 = aU
	a9 = aV
	ba = c
	bb = aW
	bc = aX
	bd = aY
	be = aZ
	bf = a0
	bg = a2
	bh = a3
	bi = a4
	bj = a5
	goto j
aC:
	b9 = 0
	aT = b
	aU = b9
	aV = b9
	aW = i
	aX = b9
	aY = e
	aZ = g
	a0 = f
	a1 = kQ
	a2 = d
	a3 = kR
	a4 = b9
	a5 = b9
	goto u
W:
	if df == 0 {
		a7 = c7
		a8 = c8
		a9 = c9
		ba = c
		bb = da
		bc = db
		bd = dc
		be = dd
		bf = de
		bg = dg
		bh = dh
		bi = di
		bj = dj
		goto j
	}
	aT = c7
	aU = c8
	aV = c9
	aW = da
	aX = db
	aY = dc
	aZ = dd
	a0 = de
	a1 = df
	a2 = dg
	a3 = dh
	a4 = di
	a5 = dj
	goto u
bJ:
	L = *(*int32)(unsafe.Add(a, uint32(G)+88))
	*(*int32)(unsafe.Add(a, uint32(G)+88)) = 0
	if L != 0 {
		goto b0
	}
	fH = 0
	C = fH
	s = fH
X:
	fK = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[4])))
	d8 = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[5])))
	lV = *(*int32)(unsafe.Add(a, uint32(d8)+12))
	bI = m.Env.X_PyDict_GetItem_KnownHash(m, lU, d8, lV)
	a = m.M
	if bI == 0 {
		goto b1
	}
	fL = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < fL {
		t = bI
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = fL + 1
	t = bI
aD:
	if s == t {
		cK = 1
		goto Y
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	l4 = *(*int32)(unsafe.Add(a, uint32(lZ)+84))
	if -1 < l4 {
		goto Z
	}
	l5 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+87)))
	if l5&64 == 0 {
		goto Z
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(l6)+84))
	if -1 < fO {
		goto aE
	}
	l7 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+87)))
	if l7&64 == 0 {
		goto aE
	}
	fP = 1
	if s == t {
		bJ = fP
		goto k
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(s)+172))
	if d9 == 0 {
		goto b2
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(d9)+8))
	if 1 <= fQ {
		goto b3
	}
	fU = 0
b4:
	cK = fU
Y:
	f2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < f2 {
		goto aF
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = f3
	if f3 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aF:
	if L == 0 {
		goto aG
	}
	mg = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if mg == C {
		goto aG
	}
	mh = m.Env.PyException_SetTraceback(m, L, C)
	a = m.M
aG:
	cL = *(*int32)(unsafe.Add(a, uint32(G)+88))
	*(*int32)(unsafe.Add(a, uint32(G)+88)) = L
	if cL == 0 {
		goto aa
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < f4 {
		goto aa
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = f5
	if f5 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
aa:
	if s == 0 {
		goto ab
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < f6 {
		goto ab
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = f7
	if f7 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ab:
	if C == 0 {
		goto ac
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < f8 {
		goto ac
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = f9
	if f9 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ac:
	if cK != 0 {
		goto b5
	}
	ek = 0
	gl = ek
	gm = ek
	gn = ek
	gp = 705
b6:
	gq = *(*int32)(unsafe.Add(a, uint32(G)+92))
	cO = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = X
	if cO == 0 {
		goto ad
	}
	gr = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < gr {
		goto ad
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = gs
	if gs != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
ad:
	if w == 0 {
		goto ae
	}
	gt = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gt {
		goto ae
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gu
	if gu != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ae:
	gv = 0
	if x == gv {
		goto af
	}
	gw = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gw {
		goto af
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gx
	if gx != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
af:
	N = 0
	c7 = N
	c8 = gl
	c9 = gm
	da = gv
	db = N
	dc = N
	dd = N
	de = N
	df = gn
	dg = N
	dh = gp
	di = N
	dj = N
	goto W
b0:
	bG = *(*int32)(unsafe.Add(a, uint32(L)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < fI {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = fI + 1
b7:
	bH = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if bH == 0 {
		C = 0
		s = bG
		goto X
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < fJ {
		C = bH
		s = bG
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = fJ + 1
	C = bH
	s = bG
	goto X
b1:
	fM = m.Env.PyErr_Occurred(m)
	a = m.M
	if fM == 0 {
		goto b8
	}
	lW = m.G15
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	lY = m.Env.PyErr_GivenExceptionMatches(m, fM, lX)
	a = m.M
	if lY == 0 {
		goto b9
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b8:
	fN = Fn366(m, d8)
	a = m.M
	if fN != 0 {
		t = fN
		goto aD
	}
b9:
	gl = L
	gm = C
	gn = s
	gp = 706
	goto b6
Z:
	mf = m.Env.PyErr_GivenExceptionMatches(m, s, t)
	a = m.M
	cK = mf
	goto Y
aE:
	if fO&67108864 == 0 {
		goto Z
	}
	ed = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if 1 <= ed {
		goto ca
	}
	ej = 0
aH:
	cK = ej
	goto Y
k:
	fU = bJ
	goto b4
b2:
	ec = s
cb:
	if ec == 0 {
		goto cc
	}
	fT = *(*int32)(unsafe.Add(a, uint32(ec)+128))
	if fT != t {
		ec = fT
		goto cb
	}
	bJ = fP
	goto k
b3:
	ea = d9 + 16
	eb = fQ + -1
cd:
	fR = *(*int32)(unsafe.Add(a, uint32(ea)))
	fS = base.B2i32(fR == t)
	if fR == t {
		bJ = fS
		goto k
	}
	if eb != 0 {
		ea = ea + 4
		eb = eb + -1
		goto cd
	}
	bJ = fS
	goto k
cc:
	l8 = m.G18
	bJ = base.B2i32(t == l8)
	goto k
ca:
	ee = t + 16
	fV = ed
ce:
	l9 = *(*int32)(unsafe.Add(a, uint32(ee)))
	if s == l9 {
		goto cf
	}
	fW = fV + -1
	if fW != 0 {
		ee = ee + 4
		fV = fW
		goto ce
	}
	ef = 0
cg:
	aI = *(*int32)(unsafe.Add(a, uint32(t+16+ef<<2)))
	ma = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	mb = *(*int32)(unsafe.Add(a, uint32(ma)+84))
	if -1 < mb {
		goto l
	}
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+87)))
	if mc&64 == 0 {
		goto l
	}
	cJ = 1
	if s == aI {
		bK = cJ
		goto m
	}
	eg = *(*int32)(unsafe.Add(a, uint32(s)+172))
	if eg == 0 {
		goto ch
	}
	fX = *(*int32)(unsafe.Add(a, uint32(eg)+8))
	if fX < 1 {
		goto l
	}
	eh = eg + 16
	fY = fX
ci:
	md = *(*int32)(unsafe.Add(a, uint32(eh)))
	if md == aI {
		bK = cJ
		goto m
	}
	fZ = fY + -1
	if fZ == 0 {
		goto l
	}
	eh = eh + 4
	fY = fZ
	goto ci
cf:
	ej = 1
	goto aH
m:
	ej = bK
	goto aH
cj:
	bK = 0
	goto m
l:
	f1 = ef + 1
	if f1 != ed {
		ef = f1
		goto cg
	}
	goto cj
ch:
	ei = s
ck:
	if ei == 0 {
		goto cl
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(ei)+128))
	if f0 != aI {
		ei = f0
		goto ck
	}
	bK = cJ
	goto m
cl:
	me = m.G18
	if aI == me {
		bK = cJ
		goto m
	}
	goto l
b5:
	cM = *(*int32)(unsafe.Add(a, uint32(G)+88))
	ga = 0
	*(*int32)(unsafe.Add(a, uint32(G)+88)) = ga
	if cM == ga {
		goto ag
	}
	gb = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < gb {
		goto ag
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = gc
	if gc != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
ag:
	gd = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gd {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = gd + 1
cm:
	ge = *(*int32)(unsafe.Add(a, uint32(G)+92))
	cN = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = X
	if cN == 0 {
		goto ah
	}
	gf = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < gf {
		goto ah
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = gg
	if gg != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
ah:
	if w == 0 {
		goto ai
	}
	gh = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gh {
		goto ai
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gi
	if gi != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ai:
	if x == 0 {
		i = u
		goto e
	}
	gj = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gj {
		i = u
		goto e
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gk
	if gk == 0 {
		gy = u
		goto bK
	}
	i = u
	goto e
aI:
	c7 = b
	c8 = kK
	c9 = kL
	da = i
	db = 0
	dc = e
	dd = g
	de = f
	df = kM
	dg = d
	dh = kN
	di = kO
	dj = kP
	goto W
aJ:
	kJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < kJ {
		bw = b
		bx = c
		by = u
		bz = i
		bA = e8
		bB = e
		bC = g
		bD = f
		bE = d
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = kJ + 1
	bw = b
	bx = c
	by = u
	bz = i
	bA = e8
	bB = e
	bC = g
	bD = f
	bE = d
	goto J
aK:
	e8 = 0
	goto aJ
bM:
	gC = *(*int32)(unsafe.Add(a, uint32(O)+4))
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+56))
	if gD == 0 {
		goto cn
	}
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+4))
	if gE != 0 {
		goto co
	}
cn:
	mk = *(*int32)(unsafe.Add(a, uint32(gC)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = mk
	ml = m.G1
	mm = m.G13
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	mo = m.Env.PyErr_Format(m, mn, ml+52105, c)
	a = m.M
	em = 0
	ew = em
	ex = O
	ey = em
	ez = em
	eA = 708
aL:
	hH = 0
	i2 = ew
	i3 = ex
	i4 = ey
	i5 = hH
	i6 = hH
	i7 = ez
	i8 = eA
cp:
	eT = 0
	dl = i2
	dm = i3
	dn = c
	do = i
	dp = eT
	dq = i4
	dr = i5
	ds = i6
	dt = i7
	du = i8
	dv = eT
	dw = eT
	goto ay
v:
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
	k = b
	l = c1
	n = c3
	o = c4
	p = c5
	q = c6
	r = d
	goto a
aM:
	oP = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[6])))
	oQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ju = *(*int32)(unsafe.Add(a, uint32(oQ)+72))
	if ju == 0 {
		goto cq
	}
	oR = m.T0[ju].(func(*base.Module, int32, int32) int32)(m, h, jt)
	a = m.M
	aO = oR
cr:
	jv = 732
	if aO == 0 {
		k = b
		l = jv
		n = aL
		o = e
		p = g
		q = f
		r = d
		goto a
	}
	jw = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < jw {
		goto aN
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = jx
	if jx != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aN:
	oT = m.G5
	if aO == oT {
		goto aO
	}
	oU = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[6])))
	oV = *(*int32)(unsafe.Add(a, uint32(h)+4))
	jz = *(*int32)(unsafe.Add(a, uint32(oV)+72))
	if jz == 0 {
		goto cs
	}
	oW = m.T0[jz].(func(*base.Module, int32, int32) int32)(m, h, jy)
	a = m.M
	ag = oW
ct:
	if ag == 0 {
		k = b
		l = jv
		n = aL
		o = e
		p = g
		q = f
		r = d
		goto a
	}
	jA = 0
	jB = Fn654(m, f, ag)
	a = m.M
	if jA <= jB {
		goto cu
	}
	e9 = ag
	fa = jA
	fb = 732
	goto V
cv:
	oM = *(*int32)(unsafe.Add(a, uint32(E)+4))
	oN = m.G28
	if oM == oN {
		goto cw
	}
	aN = E
	jd = -2147483648
	je = cI
	cX = 0
cx:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = cX
	oO = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[7])))
	if af == 0 {
		jm = aN
		jn = ae
		jo = cX
		goto cy
	}
	jf = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < jf {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = jf + 1
cz:
	b6 = m.Env.PyObject_Vectorcall(m, aN, je, jd, af)
	a = m.M
	Fn315(m, cX)
	a = m.M
	jg = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < jg {
		goto aP
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = jh
	if jh != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aP:
	ji = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ji {
		goto aQ
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = jj
	if jj != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aQ:
	jk = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < jk {
		goto aR
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = jl
	if jl != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aR:
	if b6 != 0 {
		goto cA
	}
	eW = 0
	jm = eW
	jn = eW
	jo = eW
cy:
	jp = 0
	kK = jp
	kL = jm
	kM = jn
	kN = 730
	kO = jo
	kP = jp
	goto aI
d:
	aL = 0
	g = Fn653(m, e, f)
	a = m.M
	if g != 0 {
		goto cB
	}
	k = b
	l = 727
	n = aL
	o = e
	p = 0
	q = f
	r = d
	goto a
w:
	iI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < iI {
		goto aS
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = iJ
	if iJ != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aS:
	oq = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[8])))
	iK = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < iK {
		e = b5
		f = eS
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(eS))) = iK + 1
	or = m.G1
	os = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[8])))
	e = b5
	f = os
	goto d
c:
	if D == 0 {
		goto U
	}
	b5 = D
	goto w
cC:
	oo = m.G5
	op = m.Env.PyNumber_Add(m, oo, b)
	a = m.M
	D = op
	goto c
aj:
	iD = *(*int32)(unsafe.Add(a, uint32(eQ)+48))
	if iD == 0 {
		goto x
	}
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	if iE == 0 {
		goto x
	}
	oc = m.G43
	iF = m.T0[iE].(func(*base.Module, int32, int32) int32)(m, j, b)
	a = m.M
	if oc != iF {
		D = iF
		goto c
	}
	od = m.G43
	iG = *(*int32)(unsafe.Add(a, uint32(od)))
	if 1073741823 < iG {
		goto x
	}
	oe = m.G43
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(oe))) = iH
	if iH != 0 {
		goto x
	}
	of = m.G43
	m.Env.X_Py_Dealloc(m, of)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = 43
	og = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oh = *(*int32)(unsafe.Add(a, uint32(og)+12))
	oi = *(*int32)(unsafe.Add(a, uint32(j)+4))
	oj = *(*int32)(unsafe.Add(a, uint32(oi)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = oj
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = oh
	ok = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 136
	ol = m.G13
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	on = m.Env.PyErr_Format(m, om, ok+89279, c+16)
	a = m.M
	goto U
ak:
	pK = *(*float64)(unsafe.Add(a, uint32(b)+8))
	ob = m.Env.PyFloat_FromDouble(m, base.F64_add(fi, pK))
	a = m.M
	D = ob
	goto c
cD:
	fi = base.F64_convert_i32_s(iA)
	goto ak
cE:
	lA = m.Env.PyLong_AsDouble(m, j)
	a = m.M
	if base.F64_ne(lA, float64(-1)) != 0 {
		fi = lA
		goto ak
	}
	oa = m.Env.PyErr_Occurred(m)
	a = m.M
	if oa == 0 {
		fi = float64(-1)
		goto ak
	}
	goto U
aT:
	*(*int32)(unsafe.Add(a, uint32(b))) = iC + 1
	b5 = b
	goto w
cF:
	n8 = m.G27
	if eQ != n8 {
		goto aj
	}
	iz = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 15 < uint32(iz) {
		goto cE
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	iA = n9 * (1 - iz&3)
	if iA != 0 {
		goto cD
	}
	iB = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741824 <= iB {
		b5 = b
		goto w
	}
	iC = iB
	goto aT
aU:
	n6 = m.G26
	ix = *(*int32)(unsafe.Add(a, uint32(n6)+48))
	if ix == 0 {
		goto aj
	}
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	if iy == 0 {
		goto aj
	}
	n7 = m.T0[iy].(func(*base.Module, int32, int32) int32)(m, j, b)
	a = m.M
	D = n7
	goto c
cG:
	n5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if n5&1 == 0 {
		goto aU
	}
	iw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < iw {
		D = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = iw + 1
	D = j
	goto c
cH:
	it = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(it) {
		goto aU
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	iu = n3 * (1 - it&3)
	if iu != 0 {
		goto cI
	}
	iv = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < iv {
		D = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = iv + 1
	D = j
	goto c
b:
	eR = 0
	k = b
	l = z
	n = A
	o = eR
	p = eR
	q = eR
	r = d
	goto a
y:
	in = 0
	io = 714
	ip = m.Env.PyObject_Size(m, d)
	a = m.M
	if ip == -1 {
		z = io
		A = in
		goto b
	}
	j = m.Env.PyLong_FromSsize_t(m, ip)
	a = m.M
	if j == 0 {
		z = io
		A = in
		goto b
	}
	n0 = m.G5
	if j == n0 {
		goto cC
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n1 = m.G26
	if eQ != n1 {
		goto cF
	}
	iq = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 15 < uint32(iq) {
		goto cG
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ir = n2 * (1 - iq&3)
	if ir != 0 {
		goto cH
	}
	is = *(*int32)(unsafe.Add(a, uint32(b)))
	if is < 1073741824 {
		iC = is
		goto aT
	}
	b5 = b
	goto w
aV:
	z = 710
	A = 0
	goto b
aW:
	if h7 != 0 {
		goto y
	}
	nK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nL = m.G26
	if nK != nL {
		goto cJ
	}
	nM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if nM&2 != 0 {
		goto cK
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h8 {
		Q = b
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = h8 + 1
	Q = b
aX:
	h9 = m.Env.PyObject_Size(m, d)
	a = m.M
	if h9 == -1 {
		goto aY
	}
	aJ = m.Env.PyLong_FromSsize_t(m, h9)
	a = m.M
	if aJ == 0 {
		goto aY
	}
	ia = 0
	ib = Fn652(m, Q, aJ)
	a = m.M
	if ia <= ib {
		goto cL
	}
	kU = aJ
	kV = ia
	kW = 722
	kX = Q
	kY = 0
	goto aB
z:
	h7 = int32(uint32(cU^-1) >> 31)
	goto aW
al:
	if b3 == 0 {
		goto y
	}
	if b1&2 != 0 {
		goto cM
	}
	h6 = b3
cN:
	cU = h6
	goto z
cO:
	nI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	nJ = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	b3 = nI - nJ
	goto al
aZ:
	h5 = 0
	if h5 <= eL {
		h7 = eL
		goto aW
	}
	z = 712
	A = h5
	goto b
a0:
	nG = m.Env.PyObject_RichCompare(m, b, aa, int32(5))
	a = m.M
	nH = Fn599(m, nG)
	a = m.M
	eL = nH
	goto aZ
cP:
	hX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nB = m.G27
	if hX != nB {
		goto cQ
	}
	nC = Fn650(m, b, aa)
	a = m.M
	eL = nC
	goto aZ
cR:
	hI = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hI {
		goto a1
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = hJ
	if hJ != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
a1:
	nz = *(*int32)(unsafe.Add(a, uint32(I)+4))
	nA = m.G28
	if nz == nA {
		goto cS
	}
	ab = I
	P = 0
	cS = -2147483648
	cT = cI
am:
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = eD
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = P
	bZ = Fn352(m, ab, cT, cS, eD)
	a = m.M
	if P == eD {
		goto an
	}
	hO = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hO {
		goto an
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hP
	if hP != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
an:
	hQ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < hQ {
		goto a2
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = hR
	if hR != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
a2:
	hS = 710
	eE = 0
	if bZ == eE {
		z = hS
		A = eE
		goto b
	}
	hT = 0
	Fn404(m, bZ, hT, hT)
	a = m.M
	hU = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < hU {
		z = hS
		A = eE
		goto b
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = hV
	b0 = 0
	hW = 710
	if hV != 0 {
		z = hW
		A = b0
		goto b
	}
	c1 = hW
	c2 = bZ
	c3 = b0
	c4 = b0
	c5 = b0
	c6 = b0
	goto v
co:
	gF = 0
	mp = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[9])))
	v = m.T0[gE].(func(*base.Module, int32, int32) int32)(m, O, mq)
	a = m.M
	if v == 0 {
		gG = 0
		ew = gG
		ex = O
		ey = gF
		ez = gG
		eA = 708
		goto aL
	}
	gH = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gH {
		goto a3
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gI
	if gI != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
a3:
	gJ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	mr = m.G21
	if gJ == mr {
		goto cT
	}
	ms = m.G20
	if gJ != ms {
		goto cU
	}
	gK = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if gK != 2 {
		bM = gK
		goto a4
	}
	gL = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(gL)))
	gM = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < gM {
		gN = gL
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = gM + 1
	mt = *(*int32)(unsafe.Add(a, uint32(v)+12))
	gN = mt
cV:
	en = *(*int32)(unsafe.Add(a, uint32(gN)+4))
	gO = *(*int32)(unsafe.Add(a, uint32(en)))
	if gO <= 1073741823 {
		eq = en
		gV = gO
		gW = cP
		goto a5
	}
	bN = en
	bO = cP
a6:
	gX = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gX {
		b = bN
		d = bO
		goto A
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gY
	if gY == 0 {
		g4 = bN
		g5 = v
		g6 = bO
		goto a7
	}
	b = bN
	d = bO
A:
	g7 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < g7 {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g7 + 1
cW:
	mE = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[10])))
	if b == g8 {
		goto f
	}
	mF = m.G5
	if b == mF {
		goto cX
	}
	mG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mH = m.G10
	if mG != mH {
		goto cY
	}
	mI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if mI != 1 {
		goto ao
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	es = bQ & 32
	g9 = int32(uint32(bQ)>>2) & 7
	if g9 == 1 {
		goto cZ
	}
	if g9 != 2 {
		goto c0
	}
	if es == 0 {
		goto c1
	}
	if bQ&64 != 0 {
		goto c2
	}
	ha = 28
c3:
	mJ = int32(*(*uint16)(unsafe.Add(a, uint32(b+ha))))
	bR = mJ
B:
	if bR != 70 {
		goto ao
	}
f:
	hx = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < hx {
		goto ap
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = hy
	if hy != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
ap:
	hB = m.G1
	nq = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[4])))
	ev = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[11])))
	nr = *(*int32)(unsafe.Add(a, uint32(ev)+12))
	bW = m.Env.X_PyDict_GetItem_KnownHash(m, nq, ev, nr)
	a = m.M
	if bW == 0 {
		goto c4
	}
	hC = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < hC {
		H = bW
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = hC + 1
	H = bW
a8:
	nv = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[12])))
	nw = *(*int32)(unsafe.Add(a, uint32(H)+4))
	hG = *(*int32)(unsafe.Add(a, uint32(nw)+72))
	if hG == 0 {
		goto c5
	}
	nx = m.T0[hG].(func(*base.Module, int32, int32) int32)(m, H, hF)
	a = m.M
	I = nx
c6:
	if I != 0 {
		goto cR
	}
	ew = b
	ex = H
	ey = gF
	ez = d
	eA = 710
	goto aL
a7:
	m.Env.X_Py_Dealloc(m, g5)
	a = m.M
	b = g4
	d = g6
	goto A
c7:
	gZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gZ {
		goto a9
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = g0
	if g0 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
a9:
	mB = *(*int32)(unsafe.Add(a, uint32(y)+4))
	er = *(*int32)(unsafe.Add(a, uint32(mB)+112))
	Y = m.T0[er].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if Y != 0 {
		goto c8
	}
	kZ = 0
	goto az
ba:
	ff = 0
	fg = 708
	goto S
cU:
	y = m.Env.PyObject_GetIter(m, v)
	a = m.M
	if y != 0 {
		goto c7
	}
	goto ba
a5:
	*(*int32)(unsafe.Add(a, uint32(eq))) = gV + 1
	bN = eq
	bO = gW
	goto a6
c9:
	cQ = *(*int32)(unsafe.Add(a, uint32(v)+16))
	gT = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < gT {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = gT + 1
da:
	ep = *(*int32)(unsafe.Add(a, uint32(v)+20))
	gU = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741824 <= gU {
		bN = ep
		bO = cQ
		goto a6
	}
	eq = ep
	gV = gU
	gW = cQ
	goto a5
a4:
	if bM < 3 {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 2
	mu = m.G1
	mv = m.G38
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	mx = m.Env.PyErr_Format(m, mw, mu+88972, c+32)
	a = m.M
	goto ba
cT:
	gP = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if gP == 2 {
		goto c9
	}
	bM = gP
	goto a4
db:
	eo = 0
	gQ = 708
	if bM < eo {
		ff = eo
		fg = gQ
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bM
	gR = m.G1
	if bM == 1 {
		goto dc
	}
	gS = 18628
dd:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = gR + gS
	my = m.G38
	mz = *(*int32)(unsafe.Add(a, uint32(my)))
	mA = m.Env.PyErr_Format(m, mz, gR+37992, c+48)
	a = m.M
	ff = eo
	fg = gQ
	goto S
dc:
	gS = 89434
	goto dd
c8:
	bP = m.T0[er].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if bP == 0 {
		kZ = 1
		goto az
	}
	g1 = 0
	mC = m.T0[er].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	mD = Fn636(m, mC)
	a = m.M
	if !(g1 <= mD) {
		Z = 0
		aT = Z
		aU = Z
		aV = Y
		aW = i
		aX = Z
		aY = Z
		aZ = Z
		a0 = Z
		a1 = bP
		a2 = g1
		a3 = 708
		a4 = y
		a5 = Z
		goto u
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if !(g2 <= 1073741823) {
		b = bP
		d = Y
		goto A
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = g3
	if g3 != 0 {
		b = bP
		d = Y
		goto A
	}
	g4 = bP
	g5 = y
	g6 = Y
	goto a7
C:
	hz = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < hz {
		goto bb
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = hA
	if hA != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
bb:
	if cR != 0 {
		goto ap
	}
	no = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[8])))
	np = m.G5
	if aa == np {
		goto a0
	}
	if b != aa {
		goto cP
	}
	goto y
de:
	nl = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[13])))
	nn = m.G5
	cR = base.B2i32(nm == nn)
	goto C
cX:
	ni = m.G1
	nj = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[14])))
	nk = m.G5
	if nj != nk {
		goto de
	}
	goto f
ao:
	mS = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[14])))
	if b == hg {
		goto f
	}
	mT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mU = m.G10
	if mT != mU {
		goto df
	}
	mV = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if mV != 1 {
		goto aq
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b)+16))
	et = bS & 32
	hh = int32(uint32(bS)>>2) & 7
	if hh == 1 {
		goto dg
	}
	if hh != 2 {
		goto dh
	}
	if et == 0 {
		goto di
	}
	if bS&64 != 0 {
		goto dj
	}
	hi = 28
dk:
	mW = int32(*(*uint16)(unsafe.Add(a, uint32(b+hi))))
	bT = mW
D:
	if bT != 110 {
		goto aq
	}
	goto f
cY:
	he = 0
	mR = m.Env.PyObject_RichCompare(m, b, g8, int32(2))
	a = m.M
	hf = Fn599(m, mR)
	a = m.M
	if hf < he {
		fe = he
		goto T
	}
	if hf != 0 {
		goto f
	}
	goto ao
c0:
	if es == 0 {
		goto dl
	}
	if bQ&64 != 0 {
		goto dm
	}
	hc = 28
dn:
	hd = b + hc
do:
	mQ = *(*int32)(unsafe.Add(a, uint32(hd)))
	bR = mQ
	goto B
c1:
	mN = *(*int32)(unsafe.Add(a, uint32(b)+28))
	mO = int32(*(*uint16)(unsafe.Add(a, uint32(mN))))
	bR = mO
	goto B
cZ:
	if es == 0 {
		goto dp
	}
	if bQ&64 != 0 {
		goto dq
	}
	hb = 28
dr:
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(b+hb))))
	bR = mK
	goto B
c2:
	ha = 20
	goto c3
dp:
	mL = *(*int32)(unsafe.Add(a, uint32(b)+28))
	mM = int32(*(*uint8)(unsafe.Add(a, uint32(mL))))
	bR = mM
	goto B
dq:
	hb = 20
	goto dr
dl:
	mP = *(*int32)(unsafe.Add(a, uint32(b)+28))
	hd = mP
	goto do
dm:
	hc = 20
	goto dn
aq:
	m5 = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[13])))
	if b != ho {
		goto ds
	}
	cR = 1
	goto C
df:
	hm = 0
	m4 = m.Env.PyObject_RichCompare(m, b, hg, int32(2))
	a = m.M
	hn = Fn599(m, m4)
	a = m.M
	if hn < hm {
		fe = hm
		goto T
	}
	if hn != 0 {
		goto f
	}
	goto aq
dh:
	if et == 0 {
		goto dt
	}
	if bS&64 != 0 {
		goto du
	}
	hk = 28
dv:
	hl = b + hk
dw:
	m3 = *(*int32)(unsafe.Add(a, uint32(hl)))
	bT = m3
	goto D
di:
	m0 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	m1 = int32(*(*uint16)(unsafe.Add(a, uint32(m0))))
	bT = m1
	goto D
dg:
	if et == 0 {
		goto dx
	}
	if bS&64 != 0 {
		goto dy
	}
	hj = 28
dz:
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(b+hj))))
	bT = mX
	goto D
dj:
	hi = 20
	goto dk
dx:
	mY = *(*int32)(unsafe.Add(a, uint32(b)+28))
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(mY))))
	bT = mZ
	goto D
dy:
	hj = 20
	goto dz
dt:
	m2 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	hl = m2
	goto dw
du:
	hk = 20
	goto dv
ds:
	m6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m7 = m.G10
	if m6 != m7 {
		goto dA
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if m8 != 1 {
		goto dB
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eu = bU & 32
	hp = int32(uint32(bU)>>2) & 7
	if hp == 1 {
		goto dC
	}
	if hp != 2 {
		goto dD
	}
	if eu == 0 {
		goto dE
	}
	if bU&64 != 0 {
		goto dF
	}
	hq = 28
dG:
	m9 = int32(*(*uint16)(unsafe.Add(a, uint32(b+hq))))
	bV = m9
E:
	if bV == 78 {
		hu = 1
		goto dH
	}
dB:
	hu = 0
dH:
	cR = hu
	goto C
dA:
	hv = 0
	nh = m.Env.PyObject_RichCompare(m, b, ho, int32(2))
	a = m.M
	hw = Fn599(m, nh)
	a = m.M
	if hw < hv {
		fe = hv
		goto T
	}
	cR = hw
	goto C
dD:
	if eu == 0 {
		goto dI
	}
	if bU&64 != 0 {
		goto dJ
	}
	hs = 28
dK:
	ht = b + hs
dL:
	ng = *(*int32)(unsafe.Add(a, uint32(ht)))
	bV = ng
	goto E
dE:
	nd = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ne = int32(*(*uint16)(unsafe.Add(a, uint32(nd))))
	bV = ne
	goto E
dC:
	if eu == 0 {
		goto dM
	}
	if bU&64 != 0 {
		goto dN
	}
	hr = 28
dO:
	na = int32(*(*uint8)(unsafe.Add(a, uint32(b+hr))))
	bV = na
	goto E
dF:
	hq = 20
	goto dG
dM:
	nb = *(*int32)(unsafe.Add(a, uint32(b)+28))
	nc = int32(*(*uint8)(unsafe.Add(a, uint32(nb))))
	bV = nc
	goto E
dN:
	hr = 20
	goto dO
dI:
	nf = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ht = nf
	goto dL
dJ:
	hs = 20
	goto dK
c4:
	hD = m.Env.PyErr_Occurred(m)
	a = m.M
	if hD == 0 {
		goto dP
	}
	ns = m.G15
	nt = *(*int32)(unsafe.Add(a, uint32(ns)))
	nu = m.Env.PyErr_GivenExceptionMatches(m, hD, nt)
	a = m.M
	if nu == 0 {
		goto aV
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dP:
	hE = Fn366(m, ev)
	a = m.M
	if hE == 0 {
		goto aV
	}
	H = hE
	goto a8
c5:
	ny = m.Env.PyObject_GetAttr(m, H, hF)
	a = m.M
	I = ny
	goto c6
cS:
	bX = *(*int32)(unsafe.Add(a, uint32(I)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(I)+12))
	hK = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < hK {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = hK + 1
dQ:
	hL = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < hL {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = hL + 1
dR:
	eB = 1
	eC = c + 136
	hM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hM {
		ab = bX
		P = bY
		cS = eB
		cT = eC
		goto am
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = hN
	if hN != 0 {
		ab = bX
		P = bY
		cS = eB
		cT = eC
		goto am
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	ab = bX
	P = bY
	cS = eB
	cT = eC
	goto am
cQ:
	nD = m.G26
	if hX != nD {
		goto a0
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eF = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if b1 != eF {
		goto dS
	}
	b2 = int32(uint32(b1) >> 3)
dT:
	if b2 == 0 {
		goto y
	}
	if b2 == 1 {
		goto cO
	}
	h3 = b2<<2 + 8
	eH = b + h3
	eI = b2
	eJ = aa + h3
dU:
	nE = *(*int32)(unsafe.Add(a, uint32(eH)))
	nF = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eK = nE - nF
	if uint32(eI) < 2 {
		b3 = eK
		goto al
	}
	h4 = -4
	if eK == 0 {
		eH = eH + h4
		eI = eI + -1
		eJ = eJ + h4
		goto dU
	}
	b3 = eK
	goto al
dS:
	hY = 3
	eG = b1 & hY
	hZ = eF & hY
	if !(uint32(eG) <= uint32(hZ)) {
		cU = -1
		goto z
	}
	if !(uint32(hZ) <= uint32(eG)) {
		cU = 1
		goto z
	}
	h0 = 3
	h1 = int32(uint32(b1) >> (uint(h0) % 32))
	h2 = (h1 - int32(uint32(eF)>>(uint(h0)%32))) * (1 - eG)
	if h2 != 0 {
		cU = h2
		goto z
	}
	b2 = h1
	goto dT
cM:
	h6 = 0 - b3
	goto cN
bc:
	if eM != 0 {
		Q = eM
		goto aX
	}
	z = 722
	A = 0
	goto b
cJ:
	nO = m.Env.PyNumber_Absolute(m, b)
	a = m.M
	eM = nO
	goto bc
cK:
	nN = Fn651(m, b)
	a = m.M
	eM = nN
	goto bc
aY:
	cW = 0
	dx = b
	dy = c
	dz = i
	dA = cW
	dB = cW
	dC = cW
	dD = cW
	dE = d
	dF = 722
	dG = Q
	dH = 0
	goto ax
cL:
	ic = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ic {
		goto bd
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = id
	if id != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bd:
	ie = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ie {
		goto be
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ig
	if ig != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
be:
	if ib == 0 {
		goto dV
	}
	nP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nQ = m.G26
	if nP != nQ {
		goto dW
	}
	nR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if nR&2 != 0 {
		goto dX
	}
	ih = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ih {
		e = b
		f = b
		goto d
	}
	ii = ih + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = ii
	aK = ii
	ac = b
dY:
	if 1073741823 < aK {
		goto F
	}
	eN = aK + 1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eN
	if aK == 1073741823 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aK + 2
	if 1073741821 < aK {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = eN
	if eN != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
F:
	e = ac
	f = ac
	goto d
dV:
	eO = 0
	ij = 725
	ik = m.Env.PyObject_Size(m, d)
	a = m.M
	if ik == -1 {
		z = ij
		A = eO
		goto b
	}
	b4 = m.Env.PyLong_FromSsize_t(m, ik)
	a = m.M
	if b4 == 0 {
		z = ij
		A = eO
		goto b
	}
	nV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nW = m.G26
	if nV != nW {
		goto dZ
	}
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if nX&2 != 0 {
		goto d0
	}
	il = *(*int32)(unsafe.Add(a, uint32(b)))
	if il <= 1073741823 {
		goto d1
	}
	e = b4
	f = b
	goto d
bf:
	if cV != 0 {
		goto d2
	}
	z = 723
	A = 0
	goto b
dW:
	nT = m.Env.PyNumber_Absolute(m, b)
	a = m.M
	cV = nT
	goto bf
dX:
	nS = Fn651(m, b)
	a = m.M
	cV = nS
	goto bf
d2:
	nU = *(*int32)(unsafe.Add(a, uint32(cV)))
	aK = nU
	ac = cV
	goto dY
bg:
	if eP != 0 {
		e = b4
		f = eP
		goto d
	}
	im = 0
	k = b
	l = 726
	n = eO
	o = b4
	p = im
	q = im
	r = d
	goto a
dZ:
	nZ = m.Env.PyNumber_Absolute(m, b)
	a = m.M
	eP = nZ
	goto bg
d0:
	nY = Fn651(m, b)
	a = m.M
	eP = nY
	goto bg
d1:
	*(*int32)(unsafe.Add(a, uint32(b))) = il + 1
	e = b4
	f = b
	goto d
cI:
	n4 = m.Env.PyLong_FromSsize_t(m, iu+ir)
	a = m.M
	D = n4
	goto c
cB:
	ot = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(ot)+uint32(_consts[15])))
	ou = *(*int32)(unsafe.Add(a, uint32(h)+4))
	iM = *(*int32)(unsafe.Add(a, uint32(ou)+72))
	if iM == 0 {
		goto d3
	}
	ov = m.T0[iM].(func(*base.Module, int32, int32) int32)(m, h, iL)
	a = m.M
	aM = ov
d4:
	iN = 729
	if aM == 0 {
		k = b
		l = iN
		n = aL
		o = e
		p = g
		q = f
		r = d
		goto a
	}
	iO = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < iO {
		goto bh
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = iP
	if iP != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bh:
	ox = m.G5
	if aM == ox {
		goto aM
	}
	oy = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[15])))
	oz = *(*int32)(unsafe.Add(a, uint32(h)+4))
	iR = *(*int32)(unsafe.Add(a, uint32(oz)+72))
	if iR == 0 {
		goto d5
	}
	oA = m.T0[iR].(func(*base.Module, int32, int32) int32)(m, h, iQ)
	a = m.M
	ad = oA
d6:
	if ad == 0 {
		k = b
		l = iN
		n = aL
		o = e
		p = g
		q = f
		r = d
		goto a
	}
	iS = 0
	iT = Fn654(m, e, ad)
	a = m.M
	if iS <= iT {
		goto d7
	}
	e9 = ad
	fa = iS
	fb = 729
	goto V
d3:
	ow = m.Env.PyObject_GetAttr(m, h, iL)
	a = m.M
	aM = ow
	goto d4
d5:
	oB = m.Env.PyObject_GetAttr(m, h, iQ)
	a = m.M
	ad = oB
	goto d6
d7:
	iU = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < iU {
		goto bi
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = iV
	if iV != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bi:
	if iT == 0 {
		goto aM
	}
	oC = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[11])))
	R = Fn350(m, oD)
	a = m.M
	if R == 0 {
		k = b
		l = 730
		n = 0
		o = e
		p = g
		q = f
		r = d
		goto a
	}
	oE = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[16])))
	oF = *(*int32)(unsafe.Add(a, uint32(R)+4))
	iX = *(*int32)(unsafe.Add(a, uint32(oF)+72))
	if iX == 0 {
		goto d8
	}
	oG = m.T0[iX].(func(*base.Module, int32, int32) int32)(m, R, iW)
	a = m.M
	E = oG
d9:
	if E != 0 {
		goto ea
	}
	kQ = R
	kR = 730
	goto aC
d8:
	oH = m.Env.PyObject_GetAttr(m, R, iW)
	a = m.M
	E = oH
	goto d9
ea:
	iY = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < iY {
		goto bj
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = iZ
	if iZ != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bj:
	oI = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[15])))
	oJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i1 = *(*int32)(unsafe.Add(a, uint32(oJ)+72))
	if i1 == 0 {
		goto eb
	}
	oK = m.T0[i1].(func(*base.Module, int32, int32) int32)(m, h, i0)
	a = m.M
	ae = oK
ec:
	if ae != 0 {
		goto cv
	}
	i2 = b
	i3 = E
	i4 = e
	i5 = g
	i6 = f
	i7 = d
	i8 = 730
	goto cp
eb:
	oL = m.Env.PyObject_GetAttr(m, h, i0)
	a = m.M
	ae = oL
	goto ec
cw:
	eU = *(*int32)(unsafe.Add(a, uint32(E)+8))
	eV = *(*int32)(unsafe.Add(a, uint32(E)+12))
	i9 = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < i9 {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(eV))) = i9 + 1
ed:
	ja = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < ja {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(eU))) = ja + 1
ee:
	jb = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < jb {
		goto bk
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = jc
	if jc != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bk:
	aN = eU
	jd = 1
	je = c + 136
	cX = eV
	goto cx
cA:
	eX = 0
	Fn404(m, b6, eX, eX)
	a = m.M
	jq = *(*int32)(unsafe.Add(a, uint32(b6)))
	if !(jq <= 1073741823) {
		k = b
		l = 730
		n = eX
		o = e
		p = g
		q = f
		r = d
		goto a
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = jr
	eY = 0
	js = 730
	if jr == eY {
		c1 = js
		c2 = b6
		c3 = eY
		c4 = e
		c5 = g
		c6 = f
		goto v
	}
	k = b
	l = js
	n = eY
	o = e
	p = g
	q = f
	r = d
	goto a
cq:
	oS = m.Env.PyObject_GetAttr(m, h, jt)
	a = m.M
	aO = oS
	goto cr
aO:
	pb = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[15])))
	pc = *(*int32)(unsafe.Add(a, uint32(h)+4))
	j5 = *(*int32)(unsafe.Add(a, uint32(pc)+72))
	if j5 == 0 {
		goto ef
	}
	pd = m.T0[j5].(func(*base.Module, int32, int32) int32)(m, h, j4)
	a = m.M
	aQ = pd
eg:
	j6 = 735
	if aQ == 0 {
		k = b
		l = j6
		n = aL
		o = e
		p = g
		q = f
		r = d
		goto a
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < j7 {
		goto bl
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = j8
	if j8 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bl:
	pf = m.G5
	if aQ == pf {
		goto aK
	}
	pg = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[6])))
	ph = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ka = *(*int32)(unsafe.Add(a, uint32(ph)+72))
	if ka == 0 {
		goto eh
	}
	pi = m.T0[ka].(func(*base.Module, int32, int32) int32)(m, h, j9)
	a = m.M
	aR = pi
ei:
	if aR != 0 {
		goto ej
	}
	k = b
	l = j6
	n = 0
	o = e
	p = g
	q = f
	r = d
	goto a
cs:
	oX = m.Env.PyObject_GetAttr(m, h, jy)
	a = m.M
	ag = oX
	goto ct
cu:
	jC = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < jC {
		goto bm
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = jD
	if jD != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bm:
	if jB == 0 {
		goto aO
	}
	oY = m.G1
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[11])))
	S = Fn350(m, oZ)
	a = m.M
	if S == 0 {
		k = b
		l = 733
		n = 0
		o = e
		p = g
		q = f
		r = d
		goto a
	}
	o0 = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[17])))
	o1 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	jF = *(*int32)(unsafe.Add(a, uint32(o1)+72))
	if jF == 0 {
		goto ek
	}
	o2 = m.T0[jF].(func(*base.Module, int32, int32) int32)(m, S, jE)
	a = m.M
	F = o2
el:
	if F != 0 {
		goto em
	}
	dI = b
	dJ = c
	dK = i
	dL = 0
	dM = e
	dN = g
	dO = f
	dP = d
	dQ = 733
	dR = S
	goto aw
ek:
	o3 = m.Env.PyObject_GetAttr(m, S, jE)
	a = m.M
	F = o3
	goto el
em:
	jG = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < jG {
		goto bn
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = jH
	if jH != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bn:
	o4 = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[6])))
	o5 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	jJ = *(*int32)(unsafe.Add(a, uint32(o5)+72))
	if jJ == 0 {
		goto en
	}
	o6 = m.T0[jJ].(func(*base.Module, int32, int32) int32)(m, h, jI)
	a = m.M
	ah = o6
eo:
	if ah != 0 {
		goto ep
	}
	kQ = F
	kR = 733
	goto aC
en:
	o7 = m.Env.PyObject_GetAttr(m, h, jI)
	a = m.M
	ah = o7
	goto eo
ep:
	o8 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	o9 = m.G28
	if o8 == o9 {
		goto eq
	}
	cY = 0
	jO = -2147483648
	jP = cI
	aP = F
er:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = cY
	pa = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[18])))
	if ai == 0 {
		jX = cY
		jY = aP
		jZ = ah
		goto es
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < jQ {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = jQ + 1
et:
	b7 = m.Env.PyObject_Vectorcall(m, aP, jP, jO, ai)
	a = m.M
	Fn315(m, cY)
	a = m.M
	jR = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < jR {
		goto bo
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = jS
	if jS != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bo:
	jT = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < jT {
		goto bp
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = jU
	if jU != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bp:
	jV = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < jV {
		goto bq
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = jW
	if jW != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bq:
	if b7 != 0 {
		goto eu
	}
	e1 = 0
	jX = e1
	jY = e1
	jZ = e1
es:
	j0 = 0
	kK = j0
	kL = jX
	kM = jY
	kN = 733
	kO = j0
	kP = jZ
	goto aI
eq:
	eZ = *(*int32)(unsafe.Add(a, uint32(F)+8))
	e0 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	jK = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < jK {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(e0))) = jK + 1
ev:
	jL = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < jL {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(eZ))) = jL + 1
ew:
	jM = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < jM {
		goto br
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = jN
	if jN != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
br:
	cY = e0
	jO = 1
	jP = c + 136
	aP = eZ
	goto er
eu:
	e2 = 0
	Fn404(m, b7, e2, e2)
	a = m.M
	j1 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if !(j1 <= 1073741823) {
		k = b
		l = 733
		n = e2
		o = e
		p = g
		q = f
		r = d
		goto a
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = j2
	e3 = 0
	j3 = 733
	if j2 == e3 {
		c1 = j3
		c2 = b7
		c3 = e3
		c4 = e
		c5 = g
		c6 = f
		goto v
	}
	k = b
	l = j3
	n = e3
	o = e
	p = g
	q = f
	r = d
	goto a
ef:
	pe = m.Env.PyObject_GetAttr(m, h, j4)
	a = m.M
	aQ = pe
	goto eg
eh:
	pj = m.Env.PyObject_GetAttr(m, h, j9)
	a = m.M
	aR = pj
	goto ei
ej:
	kb = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < kb {
		goto bs
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = kc
	if kc != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bs:
	pk = m.G5
	if aR == pk {
		goto aK
	}
	pl = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[15])))
	pm = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ke = *(*int32)(unsafe.Add(a, uint32(pm)+72))
	if ke == 0 {
		goto ex
	}
	pn = m.T0[ke].(func(*base.Module, int32, int32) int32)(m, h, kd)
	a = m.M
	T = pn
ey:
	if T != 0 {
		goto ez
	}
	k = b
	l = 736
	n = 0
	o = e
	p = g
	q = f
	r = d
	goto a
ex:
	po = m.Env.PyObject_GetAttr(m, h, kd)
	a = m.M
	T = po
	goto ey
ez:
	pp = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(pp)+uint32(_consts[6])))
	pq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	kg = *(*int32)(unsafe.Add(a, uint32(pq)+72))
	if kg == 0 {
		goto eA
	}
	pr = m.T0[kg].(func(*base.Module, int32, int32) int32)(m, h, kf)
	a = m.M
	aj = pr
eB:
	if aj != 0 {
		goto eC
	}
	e9 = T
	fa = 0
	fb = 736
	goto V
eA:
	ps = m.Env.PyObject_GetAttr(m, h, kf)
	a = m.M
	aj = ps
	goto eB
eC:
	B = Fn653(m, T, aj)
	a = m.M
	if B == 0 {
		cZ = 0
		aT = b
		aU = T
		aV = cZ
		aW = i
		aX = cZ
		aY = e
		aZ = g
		a0 = f
		a1 = aj
		a2 = d
		a3 = 736
		a4 = cZ
		a5 = cZ
		goto u
	}
	kh = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < kh {
		goto bt
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ki
	if ki != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bt:
	kj = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < kj {
		goto bu
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = kk
	if kk != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bu:
	kl = Fn654(m, g, B)
	a = m.M
	if !(0 <= kl) {
		k = b
		l = 737
		n = B
		o = e
		p = g
		q = f
		r = d
		goto a
	}
	if kl == 0 {
		e8 = B
		goto aJ
	}
	pt = m.G1
	pu = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[11])))
	U = Fn350(m, pu)
	a = m.M
	if U == 0 {
		k = b
		l = 738
		n = B
		o = e
		p = g
		q = f
		r = d
		goto a
	}
	pv = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[19])))
	pw = *(*int32)(unsafe.Add(a, uint32(U)+4))
	kn = *(*int32)(unsafe.Add(a, uint32(pw)+72))
	if kn == 0 {
		goto eD
	}
	px = m.T0[kn].(func(*base.Module, int32, int32) int32)(m, U, km)
	a = m.M
	J = px
eE:
	if J != 0 {
		goto eF
	}
	e4 = 0
	am = b
	an = U
	ao = e4
	ap = c
	aq = i
	ar = B
	as = e
	at = g
	au = f
	av = d
	aw = 738
	ax = e4
	ay = e4
	goto i
eD:
	py = m.Env.PyObject_GetAttr(m, U, km)
	a = m.M
	J = py
	goto eE
eF:
	ko = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ko {
		goto bv
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = kp
	if kp != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bv:
	pz = *(*int32)(unsafe.Add(a, uint32(J)+4))
	pA = m.G28
	if pz == pA {
		goto eG
	}
	ku = -2147483648
	kv = cI
	c0 = 0
	aS = J
eH:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = c0
	pB = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[20])))
	if ak == 0 {
		kC = c0
		kD = aS
		goto eI
	}
	kw = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < kw {
		goto eJ
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = kw + 1
eJ:
	b8 = m.Env.PyObject_Vectorcall(m, aS, kv, ku, ak)
	a = m.M
	Fn315(m, c0)
	a = m.M
	kx = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < kx {
		goto bw
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ky
	if ky != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bw:
	kz = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < kz {
		goto bx
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = kA
	if kA != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bx:
	if b8 != 0 {
		goto eK
	}
	kB = 0
	kC = kB
	kD = kB
eI:
	e7 = 0
	c7 = b
	c8 = e7
	c9 = e7
	da = i
	db = B
	dc = e
	dd = g
	de = f
	df = kC
	dg = d
	dh = 738
	di = e7
	dj = kD
	goto W
eG:
	e5 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	e6 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	kq = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < kq {
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(e6))) = kq + 1
eL:
	kr = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < kr {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(e5))) = kr + 1
eM:
	ks = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ks {
		goto by
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = kt
	if kt != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
by:
	ku = 1
	kv = c + 136
	c0 = e6
	aS = e5
	goto eH
eK:
	kE = 0
	Fn404(m, b8, kE, kE)
	a = m.M
	kF = *(*int32)(unsafe.Add(a, uint32(b8)))
	if !(kF <= 1073741823) {
		k = b
		l = 738
		n = B
		o = e
		p = g
		q = f
		r = d
		goto a
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = kG
	kH = 738
	if kG != 0 {
		k = b
		l = kH
		n = B
		o = e
		p = g
		q = f
		r = d
		goto a
	}
	c1 = kH
	c2 = b8
	c3 = B
	c4 = e
	c5 = g
	c6 = f
	goto v
bY:
	k3 = 89434
	goto bZ
}
func Fn3639(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var iV, b, dd, iW, bj, de, b8, df, b9, dg, iX, dh, iY, ca, di, cb int32
	var dj, bk, iZ, i0, i1, i2, dk, i3, dl, cc, cd, dm, i4, dn, do, ce int32
	var am, an, i5, i6, i7, i8, dp, o, p, q, bl, dq, bm, i9, cf, V int32
	var ja, dr, cg, ds, ch, dt, jb, ao, v, w, du, dv, jc, jd, W, dw int32
	var dx, dy, dz, je, jf, r, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ int32
	var dK, jg, ci, jh, aQ, dL, dM, ji, jj, jk, dN, cj, E, jl, jm, ap int32
	var aq, dO, dP, ck, cl, dQ, dR, F, bn, X, bo, dS, x, dT, dU, dV int32
	var dW, dX, dY, dZ, d0, d1, jn, cm, d2, jo, jp, d3, c, h, ar, jq int32
	var cn, Y, jr, d4, co, d5, cp, d6, js, Z, i, j, d7, d8, jt, cq int32
	var ju, aR, d9, ea, jv, jw, jx, cr, aa, jy, eb, jz, ec, jA, jB, s int32
	var ed, ee, jC, jD, bp, bq, ef, eg, eh, ei, aS, ab, ej, ek, jE, G int32
	var el, em, en, eo, ep, eq, er, es, jF, aT, et, eu, ev, br, ew, ex int32
	var f, ey, ez, jG, cs, eA, jH, jI, jJ, jK, eB, eC, bs, eD, eE, eF int32
	var bt, eG, eH, aU, eI, eJ, jL, bu, ac, H, jM, eK, jN, jO, jP, jQ int32
	var jR, ct, eL, cu, eM, jS, eN, cv, eO, jT, jU, cw, eP, g, eQ, jV int32
	var eR, jW, eS, jX, jY, I, eT, jZ, eU, j0, eV, j1, j2, eW, cx, eX int32
	var eY, j3, eZ, j4, e0, j5, j6, J, e1, j7, e2, j8, e3, j9, ka, e4 int32
	var as, e5, e6, kb, e7, kc, e8, kd, ke, ad, aV, e9, kf, cy, kg, aW int32
	var fa, fb, kh, ki, kj, fc, y, kk, fd, kl, fe, km, kn, ae, ff, fg int32
	var fh, fi, fj, fk, fl, fm, cz, ko, kp, fn, fo, kq, kr, ks, fp, kt int32
	var fq, cA, fr, fs, ku, cB, kv, aX, ft, fu, kw, kx, ky, fv, z, kz int32
	var fw, kA, fx, kB, kC, n, fy, at, fz, fA, fB, kD, cC, kE, aY, fC int32
	var fD, kF, kG, kH, fE, A, kI, fF, kJ, fG, kK, kL, au, fH, fI, kM int32
	var kN, av, aZ, fJ, fK, cD, cE, fL, fM, af, bv, bw, bx, kO, kP, fN int32
	var t, by, fO, fP, fQ, fR, fS, fT, cF, kQ, fU, fV, kR, kS, kT, fW int32
	var kU, fX, bz, fY, fZ, a0, kV, kW, K, kX, kY, a1, a2, f0, f1, cG int32
	var cH, f2, f3, ag, a3, bA, bB, a4, f4, f5, f6, aw, f7, f8, bC, d int32
	var e, f9, ga, gb, L, a5, N, O, a6, ah, gc, gd, ge, gf, gg, gh int32
	var bD, gi, gj, gk, B, kZ, cI, k0, gl, gm, cJ, gn, a7, gp, cK, gq int32
	var cL, ax, ay, gr, gs, gt, bE, gu, gv, gw, gx, gy, gz, az, bF, bG int32
	var k1, k2, bH, gA, gB, gC, gD, gE, gF, aA, cM, k3, k4, cN, aB, gG int32
	var k5, k6, k7, k8, gH, aC, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR int32
	var cO, gS, bI, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, k9, cP, la int32
	var a8, g3, g4, lb, lc, ld, cQ, g5, P, le, lf, aD, a9, g6, g7, cR int32
	var cS, g8, g9, Q, bJ, ai, bK, cT, aE, ha, hb, hc, hd, he, hf, cU int32
	var hg, hh, hi, hj, k, u, l, hk, bL, hl, hm, hn, ho, hp, hq, aF int32
	var cV, hr, lg, aj, R, lh, hs, li, lj, lk, ll, lm, cW, ht, cX, hu int32
	var ln, hv, cY, hw, lo, lp, cZ, hx, aG, hy, hz, lq, c0, lr, ba, hA int32
	var hB, ls, lt, lu, hC, C, lv, lw, bb, bc, hD, hE, c1, c2, hF, hG int32
	var ak, S, bM, bN, hH, lx, hI, hJ, hK, hL, bd, c3, hM, hN, be, hO int32
	var D, bO, ly, hP, hQ, c4, hR, bf, hS, c5, hT, aH, aI, c6, hU, hV int32
	var hW, bP, hX, hY, hZ, h0, h1, h2, aJ, bQ, bR, lz, lA, bS, h3, h4 int32
	var h5, h6, h7, h8, aK, al, h9, bT, ia, ib, ic, id, ie, ig, ih, T int32
	var ii, ij, ik, il, im, in, c7, c8, c9, da, db, dc, bU, bV, bW, bX int32
	var bY, bZ, io, ip, iq, ir, is, it, iu, b0, iv, iw, b1, ix, iy, b2 int32
	var iz, iA, iB, aL, aM, aN, U, aO, aP, iC, iD, iE, iF, iG, iH, iI int32
	var iJ, iK, iL, b3, iM, iN, b4, iO, iP, bg, b5, lB, lC, lD, b6, iQ int32
	var iR, b7, iS, iT, iU, bh, bi int32
	var lE int64
	var lF, lG, lH, lI float64
	_, _, _, _ = i1, k2, lA, lD
	iV = m.G0
	b = iV - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	dd = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = iW
	lE = *(*int64)(unsafe.Add(a, uint32(dd)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = lE
	if l3 == 0 {
		goto ax
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bj < 0 {
		goto e
	}
	if bj == 0 {
		goto ax
	}
	de = l1 + l2<<2
	switch l2 {
	case 0:
		goto bo
	case 1:
		goto ay
	case 2:
		goto bp
	default:
	}
bq:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	bk = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bk + 52444
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bk + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bk + 18628
	iZ = m.G13
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	i1 = m.Env.PyErr_Format(m, i0, bk+88888, b)
	a = m.M
f:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if b7 == 0 {
		goto p
	}
	iS = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < iS {
		goto p
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = iT
	if iT != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
p:
	iU = m.G1
	Fn3477(m, iU+52437, 137, iU+1979)
	a = m.M
	bh = b
	bi = 0
g:
	m.G0 = bh + 128
	return bi
e:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if b6 == 0 {
		goto f
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < iQ {
		goto f
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = iR
	if iR != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	b5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b5 + 52444
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b5 + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b5 + 18628
	lB = m.G13
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	lD = m.Env.PyErr_Format(m, lC, b5+88888, b+32)
	a = m.M
	goto e
br:
	bg = am + 2
	goto c
bs:
	bg = am + 3
	goto c
h:
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	bl = b + 68
	dq = b + 64 | 4
	bm = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	i9 = *(*int32)(unsafe.Add(a, uint32(bm)+92))
	cf = i9
bt:
	V = *(*int32)(unsafe.Add(a, uint32(cf)))
	if V == 0 {
		goto bu
	}
	ja = m.G5
	if V != ja {
		goto bv
	}
bu:
	dr = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	if dr != 0 {
		cf = dr
		goto bt
	}
	cg = 0
	ao = cg
	v = cg
	w = cg
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = p
	du = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < du {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = du + 1
bx:
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dv
	jc = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	W = m.Env.PyObject_VectorcallMethod(m, jd, b+64, int32(-2147483647), dv)
	a = m.M
	dw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dw {
		goto az
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dx
	if dx != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
az:
	if W != 0 {
		goto by
	}
	aF = 145
bz:
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cV
	hr = *(*int32)(unsafe.Add(a, uint32(bm)+88))
	lg = m.G15
	if hr == cV {
		al = aF
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(hr)+4))
	R = *(*int32)(unsafe.Add(a, uint32(lg)))
	if aj == R {
		goto q
	}
	lh = *(*int32)(unsafe.Add(a, uint32(R)+4))
	hs = *(*int32)(unsafe.Add(a, uint32(lh)+84))
	if hs&67108864 == 0 {
		goto bA
	}
	li = Fn3499(m, aj, R)
	a = m.M
	cZ = li
aA:
	if cZ == 0 {
		al = aF
		goto i
	}
q:
	hx = m.G1
	Fn3477(m, hx+52437, aF, hx+1979)
	a = m.M
	Fn3478(m, bm, b+124, b+120, b+116)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(b)+120))
	hy = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < hy {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = hy + 1
bB:
	hz = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[24])))
	c0 = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[25])))
	lr = *(*int32)(unsafe.Add(a, uint32(c0)+12))
	ba = m.Env.X_PyDict_GetItem_KnownHash(m, lq, c0, lr)
	a = m.M
	if ba == 0 {
		goto bC
	}
	hA = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < hA {
		C = ba
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = hA + 1
	C = ba
aB:
	lv = *(*int32)(unsafe.Add(a, uint32(C)+4))
	lw = m.G28
	if lv == lw {
		goto bD
	}
	ak = C
	S = 0
	bM = bl
	bN = -2147483647
r:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	hH = 0
	lx = Fn3502(m, ak, bM, bN, hH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = lx
	if S == hH {
		goto s
	}
	hI = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hI {
		goto s
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = hJ
	if hJ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
s:
	hK = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hK {
		goto aC
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hL
	if hL != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aC:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bd == 0 {
		goto d
	}
	c3 = 0
	Fn3531(m, bd, c3, c3, c3)
	a = m.M
	hM = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < hM {
		goto d
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = hN
	if hN != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
d:
	be = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hO = *(*int32)(unsafe.Add(a, uint32(be)+92))
	D = *(*int32)(unsafe.Add(a, uint32(hO)))
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(hO))) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bO
	if D == bO {
		goto bE
	}
	ly = m.G5
	if D != ly {
		goto bF
	}
bE:
	if D == 0 {
		goto t
	}
	hP = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hP {
		goto t
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hQ
	if hQ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
t:
	hT = 0
	aH = hT
	aI = hT
	c6 = bO
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c6
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aH
	Fn3478(m, be, b+108, b+104, b+100)
	a = m.M
	hU = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < hU {
		goto aD
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = hV
	if hV != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aD:
	hW = *(*int32)(unsafe.Add(a, uint32(be)+92))
	bP = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = c6
	if bP == 0 {
		goto u
	}
	hX = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hX {
		goto u
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = hY
	if hY != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
u:
	if aI == 0 {
		goto v
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < hZ {
		goto v
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = h0
	if h0 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
v:
	if aH == 0 {
		goto w
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < h1 {
		goto w
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = h2
	if h2 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
w:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bR == 0 {
		goto aE
	}
	lz = *(*int32)(unsafe.Add(a, uint32(bR)+20))
	if lz == aJ {
		goto aE
	}
	lA = m.Env.PyException_SetTraceback(m, bR, aJ)
	a = m.M
aE:
	bS = *(*int32)(unsafe.Add(a, uint32(be)+88))
	*(*int32)(unsafe.Add(a, uint32(be)+88)) = bR
	if bS == 0 {
		goto x
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < h3 {
		goto x
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = h4
	if h4 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
x:
	if bQ == 0 {
		goto y
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < h5 {
		goto y
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = h6
	if h6 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
y:
	if aJ == 0 {
		goto z
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < h7 {
		goto z
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = h8
	if h8 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
z:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aK
	al = 148
i:
	h9 = *(*int32)(unsafe.Add(a, uint32(bm)+92))
	bT = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ao
	if bT == 0 {
		goto A
	}
	ia = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < ia {
		goto A
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = ib
	if ib != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
A:
	if v == 0 {
		goto B
	}
	ic = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ic {
		goto B
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = id
	if id != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
B:
	ie = 0
	if w == ie {
		goto aF
	}
	ig = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ig {
		goto aF
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ih
	T = 0
	if ih != 0 {
		bU = T
		bV = T
		bW = T
		bX = al
		bY = T
		goto C
	}
	ii = T
	ij = T
	ik = w
	il = al
	im = T
	in = T
bH:
	m.Env.X_Py_Dealloc(m, ik)
	a = m.M
	c7 = ii
	c8 = ij
	c9 = il
	da = im
	db = in
aG:
	bU = db
	bV = c8
	bW = c7
	bX = c9
	bY = da
C:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bZ == 0 {
		goto D
	}
	io = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < io {
		goto D
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ip
	if ip != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
D:
	iq = bU
	ir = bW
	is = bV
	it = bX
	iu = bY
bI:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if b0 == 0 {
		goto E
	}
	iv = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < iv {
		goto E
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = iw
	if iw != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
E:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if b1 == 0 {
		goto F
	}
	ix = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < ix {
		goto F
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = iy
	if iy != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
F:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if b2 == 0 {
		goto G
	}
	iz = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < iz {
		goto G
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = iA
	if iA != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
G:
	iB = m.G1
	Fn3477(m, iB+52437, it, iB+1979)
	a = m.M
	aL = iq
	aM = ir
	aN = is
	U = b
	aO = 0
	aP = iu
aH:
	if W == 0 {
		goto H
	}
	iC = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < iC {
		goto H
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = iD
	if iD != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
H:
	if aP == 0 {
		goto I
	}
	iE = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < iE {
		goto I
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = iF
	if iF != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
I:
	if aL == 0 {
		goto J
	}
	iG = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < iG {
		goto J
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = iH
	if iH != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
J:
	if aM == 0 {
		goto K
	}
	iI = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < iI {
		goto K
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = iJ
	if iJ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
K:
	if aN == 0 {
		goto L
	}
	iK = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < iK {
		goto L
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = iL
	if iL != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
L:
	b3 = *(*int32)(unsafe.Add(a, uint32(U)+56))
	if b3 == 0 {
		goto M
	}
	iM = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < iM {
		goto M
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = iN
	if iN != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
M:
	b4 = *(*int32)(unsafe.Add(a, uint32(U)+60))
	if b4 == 0 {
		bh = U
		bi = aO
		goto g
	}
	iO = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < iO {
		bh = U
		bi = aO
		goto g
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = iP
	if iP != 0 {
		bh = U
		bi = aO
		goto g
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
	bh = U
	bi = aO
	goto g
aI:
	dl = (2 - l2) & 3
	if dl == 0 {
		ce = l2
		goto bJ
	}
	cc = l2
	cd = b + 56 + l2<<2
	dm = dl
bK:
	i4 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if i4 == 0 {
		bg = cc
		goto c
	}
	dn = cc + 1
	do = dm + -1
	if do != 0 {
		cc = dn
		cd = cd + 4
		dm = do
		goto bK
	}
	ce = dn
bJ:
	if uint32(l2+1) < 3 {
		goto h
	}
	am = ce
	an = b + 56 + ce<<2
bL:
	i5 = *(*int32)(unsafe.Add(a, uint32(an)))
	if i5 == 0 {
		bg = am
		goto c
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(an+4)))
	if i6 != 0 {
		goto bM
	}
	bg = am + 1
	goto c
bo:
	i2 = m.G1
	dk = 0
	i3 = Fn3620(m, l3, de, b+64, b+56, l2, bj, i2+52444, dk)
	a = m.M
	if i3 < dk {
		goto e
	}
	goto aI
ax:
	if l2 != 2 {
		goto bq
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l1)))
	di = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < di {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = di + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < dj {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = dj + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cb
	goto h
ay:
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	dg = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < dg {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = dg + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b9
	iX = m.G1
	dh = 0
	iY = Fn3620(m, l3, de, b+64, b+56, l2, bj, iX+52444, dh)
	a = m.M
	if iY < dh {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto aI
bp:
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	df = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < df {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = df + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b8
	goto ay
bM:
	i7 = *(*int32)(unsafe.Add(a, uint32(an+8)))
	if i7 == 0 {
		goto br
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(an+12)))
	if i8 == 0 {
		goto bs
	}
	dp = am + 4
	if dp != 2 {
		am = dp
		an = an + 16
		goto bL
	}
	goto h
bv:
	ds = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ds {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ds + 1
bR:
	ch = *(*int32)(unsafe.Add(a, uint32(V)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < dt {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = dt + 1
bS:
	jb = m.Env.PyException_GetTraceback(m, V)
	a = m.M
	ao = V
	v = ch
	w = jb
	goto bw
aF:
	dc = 0
	bU = dc
	bV = dc
	bW = dc
	bX = al
	bY = ie
	goto C
by:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = o
	dy = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dy {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = dy + 1
bT:
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dz
	je = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	r = m.Env.PyObject_VectorcallMethod(m, jf, b+64, int32(-2147483647), dz)
	a = m.M
	dA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dA {
		goto aJ
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dB
	if dB != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aJ:
	if r == 0 {
		aF = 146
		goto bz
	}
	dC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dC
	if v == dC {
		goto N
	}
	dD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dD {
		goto N
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dE
	if dE != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
N:
	if ao == 0 {
		goto O
	}
	dF = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dF {
		goto O
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dG
	if dG != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
O:
	if w == 0 {
		goto P
	}
	dH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dH {
		goto P
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dI
	if dI != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
P:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dJ
	dK = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[24])))
	ci = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[26])))
	jh = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	aQ = m.Env.X_PyDict_GetItem_KnownHash(m, jg, ci, jh)
	a = m.M
	if aQ == dJ {
		goto bU
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dL {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dL + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aQ
	E = aQ
bW:
	jl = *(*int32)(unsafe.Add(a, uint32(E)+4))
	jm = m.G28
	if jl == jm {
		goto bX
	}
	F = 0
	bn = bl
	X = E
	bo = -2147483647
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	dS = 0
	x = Fn3502(m, X, bn, bo, dS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = x
	if F == dS {
		goto R
	}
	dT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dT {
		goto R
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dU
	if dU != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
R:
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dW {
		goto aK
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dX
	if dX != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if x != 0 {
		goto bY
	}
	dY = dV
bZ:
	dZ = dY
	d0 = 150
b0:
	d1 = 0
	iq = dZ
	ir = d1
	is = d1
	it = d0
	iu = r
	goto bI
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	jn = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[27])))
	d2 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < d2 {
		d3 = cm
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = d2 + 1
	jo = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[27])))
	d3 = jp
b1:
	c = d3
	h = 0
j:
	ar = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jq = *(*int32)(unsafe.Add(a, uint32(ar)+92))
	cn = jq
b2:
	Y = *(*int32)(unsafe.Add(a, uint32(cn)))
	if Y == 0 {
		goto b3
	}
	jr = m.G5
	if Y != jr {
		goto b4
	}
b3:
	d4 = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	if d4 != 0 {
		cn = d4
		goto b2
	}
	co = 0
	Z = co
	i = co
	j = co
b5:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d7
	d8 = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[24])))
	cq = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[28])))
	ju = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, jt, cq, ju)
	a = m.M
	if aR == d7 {
		goto b6
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < d9 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = d9 + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aR
	aa = aR
b8:
	jy = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[29])))
	jz = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(jz)+72))
	if ec == 0 {
		goto b9
	}
	jA = m.T0[ec].(func(*base.Module, int32, int32) int32)(m, aa, eb)
	a = m.M
	s = jA
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	if s == 0 {
		goto k
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ed {
		goto aL
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ee
	if ee != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aL:
	jC = *(*int32)(unsafe.Add(a, uint32(s)+4))
	jD = m.G28
	if jC == jD {
		goto cb
	}
	aS = s
	ab = 0
	ej = -2147483645
	ek = dq
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	jE = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = G
	if G == 0 {
		aT = ab
		goto cd
	}
	el = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < el {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = el + 1
ce:
	em = m.Env.PyObject_Vectorcall(m, aS, ek, ej, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = em
	if ab == 0 {
		goto S
	}
	en = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < en {
		goto S
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eo
	if eo != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	ep = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ep {
		goto aM
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eq
	if eq != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	er = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < er {
		goto aN
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = es
	if es != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	if em != 0 {
		goto cf
	}
	jF = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aT = jF
cd:
	if aT == 0 {
		goto k
	}
	et = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < et {
		goto k
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eu
	if eu != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
k:
	ev = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ev
	br = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if br == ev {
		goto l
	}
	ew = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ew {
		goto l
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = ex
	if ex != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
l:
	eC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eC
	bs = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bs == eC {
		goto T
	}
	eD = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < eD {
		goto T
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = eE
	if eE != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
T:
	eF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eF
	bt = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bt == eF {
		goto U
	}
	eG = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < eG {
		goto U
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = eH
	if eH != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
U:
	aU = ar + 92
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(ar)+88))
	jL = m.G54
	bu = 154
	if eJ == eI {
		k = h
		u = aU
		l = bu
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(eJ)+4))
	H = *(*int32)(unsafe.Add(a, uint32(jL)))
	if ac == H {
		goto V
	}
	jM = *(*int32)(unsafe.Add(a, uint32(H)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(jM)+84))
	if eK&67108864 == 0 {
		goto cg
	}
	jN = Fn3499(m, ac, H)
	a = m.M
	cw = jN
aO:
	if cw == 0 {
		k = h
		u = aU
		l = bu
		goto b
	}
V:
	eP = m.G1
	Fn3477(m, eP+52437, 154, eP+1979)
	a = m.M
	Fn3478(m, ar, b+116, b+120, b+112)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+120))
	eQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eQ {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = eQ + 1
ch:
	jV = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[31])))
	jW = *(*int32)(unsafe.Add(a, uint32(p)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(jW)+72))
	if eS == 0 {
		goto ci
	}
	jX = m.T0[eS].(func(*base.Module, int32, int32) int32)(m, p, eR)
	a = m.M
	I = jX
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = I
	eT = 157
	if I == 0 {
		f6 = eT
		goto aP
	}
	jZ = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[32])))
	j0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(j0)+76))
	if eV == 0 {
		goto ck
	}
	j1 = m.T0[eV].(func(*base.Module, int32, int32, int32) int32)(m, g, eU, I)
	a = m.M
	eW = j1
cl:
	cx = 0
	if eW < cx {
		d = eT
		e = cx
		goto a
	}
	eX = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eX {
		goto aQ
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eY
	if eY != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aQ:
	j3 = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[31])))
	j4 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(j4)+72))
	if e0 == 0 {
		goto cm
	}
	j5 = m.T0[e0].(func(*base.Module, int32, int32) int32)(m, o, eZ)
	a = m.M
	J = j5
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = J
	e1 = 158
	if J == 0 {
		d = e1
		e = cx
		goto a
	}
	j7 = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[33])))
	j8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(j8)+76))
	if e3 == 0 {
		goto co
	}
	j9 = m.T0[e3].(func(*base.Module, int32, int32, int32) int32)(m, g, e2, J)
	a = m.M
	e4 = j9
cp:
	as = 0
	if e4 < as {
		d = e1
		e = as
		goto a
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e5 {
		goto aR
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e6
	if e6 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aR:
	kb = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[34])))
	kc = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e8 = *(*int32)(unsafe.Add(a, uint32(kc)+72))
	if e8 == 0 {
		goto cq
	}
	kd = m.T0[e8].(func(*base.Module, int32, int32) int32)(m, g, e7)
	a = m.M
	ad = kd
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ad
	aV = 160
	if ad == 0 {
		d = aV
		e = as
		goto a
	}
	e9 = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[24])))
	cy = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[34])))
	kg = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	aW = m.Env.X_PyDict_GetItem_KnownHash(m, kf, cy, kg)
	a = m.M
	if aW == 0 {
		goto cs
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fa {
		y = aW
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = fa + 1
	y = aW
aS:
	kk = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[35])))
	kl = *(*int32)(unsafe.Add(a, uint32(y)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(kl)+72))
	if fe == 0 {
		goto ct
	}
	km = m.T0[fe].(func(*base.Module, int32, int32) int32)(m, y, fd)
	a = m.M
	ae = km
cu:
	if ae == 0 {
		f9 = y
		ga = aV
		gb = as
		goto aT
	}
	ff = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ff {
		goto aU
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fg
	if fg != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aU:
	fh = 0
	fi = Fn3621(m, ad, ae)
	a = m.M
	if fh <= fi {
		goto cv
	}
	L = 0
	a5 = aV
	N = ae
	O = fh
m:
	a6 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ah
	if N == ah {
		goto W
	}
	gc = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gc {
		goto W
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gd
	if gd != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
W:
	if L == 0 {
		goto X
	}
	ge = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ge {
		goto X
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gf
	if gf != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
X:
	if O == 0 {
		goto Y
	}
	gg = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gg {
		goto Y
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gh
	if gh != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
Y:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bD == 0 {
		goto Z
	}
	gi = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gi {
		goto Z
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = gj
	if gj != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
Z:
	gk = *(*int32)(unsafe.Add(a, uint32(a6)+92))
	B = *(*int32)(unsafe.Add(a, uint32(gk)))
	kZ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(gk))) = kZ
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cI
	if B == cI {
		goto cw
	}
	k0 = m.G5
	if B != k0 {
		goto cx
	}
cw:
	if B == 0 {
		goto aa
	}
	gl = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gl {
		goto aa
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gm
	if gm != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aa:
	gq = 0
	cL = cI
	ax = gq
	ay = gq
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ax
	Fn3478(m, a6, b+88, b+92, b+96)
	a = m.M
	gr = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gr {
		goto aV
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gs
	if gs != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aV:
	gt = *(*int32)(unsafe.Add(a, uint32(a6)+92))
	bE = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = cL
	if bE == 0 {
		goto ab
	}
	gu = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < gu {
		goto ab
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = gv
	if gv != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
ab:
	if ay == 0 {
		goto ac
	}
	gw = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gw {
		goto ac
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gx
	if gx != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ac:
	if ax == 0 {
		goto ad
	}
	gy = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gy {
		goto ad
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gz
	if gz != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ad:
	az = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bG = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bG == 0 {
		goto aW
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(bG)+20))
	if k1 == az {
		goto aW
	}
	k2 = m.Env.PyException_SetTraceback(m, bG, az)
	a = m.M
aW:
	bH = *(*int32)(unsafe.Add(a, uint32(a6)+88))
	*(*int32)(unsafe.Add(a, uint32(a6)+88)) = bG
	if bH == 0 {
		goto ae
	}
	gA = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gA {
		goto ae
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = gB
	if gB != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
ae:
	if bF == 0 {
		goto af
	}
	gC = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < gC {
		goto af
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = gD
	if gD != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
af:
	if az == 0 {
		goto ag
	}
	gE = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gE {
		goto ag
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = gF
	if gF != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ag:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
	k = h
	u = aU
	l = a5
b:
	hk = *(*int32)(unsafe.Add(a, uint32(u)))
	bL = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = Z
	if bL == 0 {
		goto ah
	}
	hl = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < hl {
		goto ah
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = hm
	if hm != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
ah:
	if j == 0 {
		goto ai
	}
	hn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hn {
		goto ai
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ho
	if ho != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ai:
	if i == 0 {
		c7 = c
		c8 = k
		c9 = l
		da = r
		db = x
		goto aG
	}
	hp = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hp {
		c7 = c
		c8 = k
		c9 = l
		da = r
		db = x
		goto aG
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hq
	if hq != 0 {
		bU = x
		bV = k
		bW = c
		bX = l
		bY = r
		goto C
	}
	ii = c
	ij = k
	ik = i
	il = l
	im = r
	in = x
	goto bH
bU:
	dM = m.Env.PyErr_Occurred(m)
	a = m.M
	if dM == 0 {
		goto aX
	}
	ji = m.G15
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	jk = m.Env.PyErr_GivenExceptionMatches(m, dM, jj)
	a = m.M
	if jk != 0 {
		goto cz
	}
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dN
	dY = dN
	goto bZ
aX:
	cj = Fn3501(m, ci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cj
	if cj != 0 {
		E = cj
		goto bW
	}
	dZ = 0
	d0 = 150
	goto b0
cz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aX
bX:
	ap = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(E)+8))
	dO = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dO {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = dO + 1
cA:
	dP = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dP {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = dP + 1
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aq
	ck = 2
	cl = b + 64
	dQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dQ {
		F = ap
		bn = cl
		X = aq
		bo = ck
		goto Q
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dR
	if dR != 0 {
		F = ap
		bn = cl
		X = aq
		bo = ck
		goto Q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	F = ap
	bn = cl
	X = aq
	bo = ck
	goto Q
aY:
	k = f
	u = hi
	l = hj
	goto b
aZ:
	le = *(*int32)(unsafe.Add(a, uint32(P)+4))
	lf = m.G28
	if le == lf {
		goto cC
	}
	Q = 0
	bJ = bl
	ai = P
	bK = -2147483648
aj:
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cT
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	aE = Fn3502(m, ai, bJ, bK, cT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aE
	if Q == cT {
		goto ak
	}
	ha = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ha {
		goto ak
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = hb
	if hb != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	hc = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hc {
		goto a0
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hd
	if hd != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
a0:
	he = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = he
	hf = 174
	if aE == he {
		hi = aB
		hj = hf
		goto aY
	}
	cU = 0
	Fn3531(m, aE, cU, cU, cU)
	a = m.M
	hg = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < hg {
		goto a1
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = hh
	if hh != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	k = f
	u = aB
	l = hf
	goto b
cD:
	g5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(g5))) = g0 + 1
	aL = x
	aM = c
	aN = f
	U = b
	aO = g5
	aP = r
	goto aH
a2:
	g1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = g1
	g2 = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[24])))
	cP = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[25])))
	la = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	a8 = m.Env.X_PyDict_GetItem_KnownHash(m, k9, cP, la)
	a = m.M
	if a8 == g1 {
		goto cE
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < g3 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = g3 + 1
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a8
	P = a8
	goto aZ
cG:
	if cO != 0 {
		goto a2
	}
	gS = *(*int32)(unsafe.Add(a, uint32(aB)))
	bI = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = Z
	if bI == 0 {
		goto al
	}
	gT = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < gT {
		goto al
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = gU
	if gU != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
al:
	if j == 0 {
		goto am
	}
	gV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gV {
		goto am
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gW
	if gW != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
am:
	if i == 0 {
		goto an
	}
	gX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gX {
		goto an
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gY
	if gY != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
an:
	gZ = m.G5
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if g0 <= 1073741823 {
		goto cD
	}
	aL = x
	aM = c
	aN = f
	U = b
	aO = gZ
	aP = r
	goto aH
b4:
	d5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < d5 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = d5 + 1
cH:
	cp = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < d6 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = d6 + 1
cI:
	js = m.Env.PyException_GetTraceback(m, Y)
	a = m.M
	Z = Y
	i = js
	j = cp
	goto b5
ao:
	goto cG
cJ:
	gJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gJ {
		goto a3
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gK
	if gK != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a3:
	gL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gL
	if j == gL {
		goto ap
	}
	gM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gM {
		goto ap
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gN
	if gN != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ap:
	if Z == 0 {
		goto aq
	}
	gO = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gO {
		goto aq
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gP
	if gP != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aq:
	if i == 0 {
		c = aC
		h = f
		goto j
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gQ {
		c = aC
		h = f
		goto j
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gR
	if gR != 0 {
		c = aC
		h = f
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	c = aC
	h = f
	goto j
a4:
	hi = ar + 92
	hj = gI
	goto aY
cK:
	aC = Fn3640(m, c, f, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aC
	if aC != 0 {
		goto cJ
	}
	gI = 176
	goto a4
a5:
	aB = ar + 92
	if c == cN {
		goto a2
	}
	gG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k5 = m.G26
	if gG != k5 {
		goto cL
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cO = k6 & 1
	goto ao
ar:
	if cM == 0 {
		goto cK
	}
	k3 = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[27])))
	cN = k4
	goto a5
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	goto l
b6:
	ea = m.Env.PyErr_Occurred(m)
	a = m.M
	if ea == 0 {
		goto cM
	}
	jv = m.G15
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	jx = m.Env.PyErr_GivenExceptionMatches(m, ea, jw)
	a = m.M
	if jx == 0 {
		goto a6
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cM:
	cr = Fn3501(m, cq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cr
	if cr == 0 {
		goto a6
	}
	aa = cr
	goto b8
b9:
	jB = m.Env.PyObject_GetAttr(m, aa, eb)
	a = m.M
	s = jB
	goto ca
cf:
	f = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if h == 0 {
		goto as
	}
	ey = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ey {
		goto as
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ez
	if ez != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	jG = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[27])))
	if f == cs {
		cN = cs
		goto a5
	}
	eA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	jH = m.G26
	if eA != jH {
		goto cN
	}
	jI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cM = jI & 1
	goto ar
cb:
	bp = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ef = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ef {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = ef + 1
cO:
	eg = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < eg {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = eg + 1
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bq
	eh = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eh {
		goto a7
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ei
	if ei != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
a7:
	aS = bq
	ab = bp
	ej = 4
	ek = b + 64
	goto cc
cN:
	jJ = m.G27
	if eA == jJ {
		lF = *(*float64)(unsafe.Add(a, uint32(f)+8))
		cM = base.F64_eq(lF, float64(0))
		goto ar
	}
	jK = m.Env.PyObject_RichCompare(m, f, cs, int32(2))
	a = m.M
	eB = Fn3618(m, jK)
	a = m.M
	if 0 <= eB {
		cM = eB
		goto ar
	}
	gI = 169
	goto a4
cg:
	jO = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+84))
	if -1 < jP {
		goto n
	}
	if -1 < eK {
		goto n
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(ac)+84))
	if jQ&1073741824 == 0 {
		goto n
	}
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(H)+87)))
	if jR&64 == 0 {
		goto n
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ac)+172))
	if ct == 0 {
		goto cQ
	}
	eL = *(*int32)(unsafe.Add(a, uint32(ct)+8))
	if eL < 1 {
		k = h
		u = aU
		l = bu
		goto b
	}
	cu = ct + 16
	eM = eL
cR:
	jS = *(*int32)(unsafe.Add(a, uint32(cu)))
	if jS == H {
		goto V
	}
	eN = eM + -1
	if eN == 0 {
		k = h
		u = aU
		l = bu
		goto b
	}
	cu = cu + 4
	eM = eN
	goto cR
n:
	jU = m.Env.PyErr_GivenExceptionMatches(m, ac, H)
	a = m.M
	cw = jU
	goto aO
cQ:
	cv = ac
cS:
	if cv == 0 {
		goto cT
	}
	eO = *(*int32)(unsafe.Add(a, uint32(cv)+128))
	if eO != H {
		cv = eO
		goto cS
	}
	goto V
cT:
	jT = m.G18
	cw = base.B2i32(H == jT)
	goto aO
ci:
	jY = m.Env.PyObject_GetAttr(m, p, eR)
	a = m.M
	I = jY
	goto cj
aT:
	L = f9
	a5 = ga
	N = 0
	O = gb
	goto m
a:
	f9 = 0
	ga = d
	gb = e
	goto aT
a8:
	bC = 0
	Fn3531(m, g, bC, bC, bC)
	a = m.M
	d = 167
	e = bC
	goto a
a9:
	d = 164
	e = 0
	goto a
cU:
	aw = 0
	Fn3531(m, a4, aw, aw, aw)
	a = m.M
	f7 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < f7 {
		d = a0
		e = aw
		goto a
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = f8
	if f8 != 0 {
		d = a0
		e = aw
		goto a
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	d = a0
	e = aw
	goto a
aP:
	d = f6
	e = 0
	goto a
ck:
	j2 = m.Env.PyObject_SetAttr(m, g, eU, I)
	a = m.M
	eW = j2
	goto cl
cm:
	j6 = m.Env.PyObject_GetAttr(m, o, eZ)
	a = m.M
	J = j6
	goto cn
co:
	ka = m.Env.PyObject_SetAttr(m, g, e2, J)
	a = m.M
	e4 = ka
	goto cp
cq:
	ke = m.Env.PyObject_GetAttr(m, g, e7)
	a = m.M
	ad = ke
	goto cr
cs:
	fb = m.Env.PyErr_Occurred(m)
	a = m.M
	if fb == 0 {
		goto cV
	}
	kh = m.G15
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	kj = m.Env.PyErr_GivenExceptionMatches(m, fb, ki)
	a = m.M
	if kj == 0 {
		d = aV
		e = as
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cV:
	fc = Fn3501(m, cy)
	a = m.M
	if fc == 0 {
		d = aV
		e = as
		goto a
	}
	y = fc
	goto aS
ct:
	kn = m.Env.PyObject_GetAttr(m, y, fd)
	a = m.M
	ae = kn
	goto cu
cv:
	fj = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fj {
		goto ba
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fk
	if fk != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	fl = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fl {
		goto bb
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fm
	if fm != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bb:
	if fi != 0 {
		cz = 0
		ko = m.G5
		Fn3531(m, g, cz, cz, ko)
		a = m.M
		d = 161
		e = cz
		goto a
	}
	kp = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[27])))
	if c == fn {
		goto cW
	}
	fo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kq = m.G26
	if fo != kq {
		goto cX
	}
	kr = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cA = kr & 1
bc:
	if cA == 0 {
		goto a8
	}
cW:
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fr
	fs = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[24])))
	cB = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[28])))
	kv = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	aX = m.Env.X_PyDict_GetItem_KnownHash(m, ku, cB, kv)
	a = m.M
	if aX == fr {
		goto cY
	}
	ft = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ft {
		z = aX
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = ft + 1
	z = aX
bd:
	kz = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[36])))
	kA = *(*int32)(unsafe.Add(a, uint32(z)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(kA)+72))
	if fx == 0 {
		goto cZ
	}
	kB = m.T0[fx].(func(*base.Module, int32, int32) int32)(m, z, fw)
	a = m.M
	n = kB
c0:
	fy = 0
	at = 164
	if n != 0 {
		goto c1
	}
	L = z
	a5 = at
	N = fy
	O = 0
	goto m
cX:
	ks = m.G27
	if fo == ks {
		lG = *(*float64)(unsafe.Add(a, uint32(c)+8))
		cA = base.F64_eq(lG, float64(0))
		goto bc
	}
	fp = 0
	kt = m.Env.PyObject_RichCompare(m, c, fn, int32(2))
	a = m.M
	fq = Fn3618(m, kt)
	a = m.M
	if fp <= fq {
		cA = fq
		goto bc
	}
	d = 164
	e = fp
	goto a
cY:
	fu = m.Env.PyErr_Occurred(m)
	a = m.M
	if fu == 0 {
		goto c2
	}
	kw = m.G15
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	ky = m.Env.PyErr_GivenExceptionMatches(m, fu, kx)
	a = m.M
	if ky == 0 {
		goto a9
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c2:
	fv = Fn3501(m, cB)
	a = m.M
	if fv == 0 {
		goto a9
	}
	z = fv
	goto bd
cZ:
	kC = m.Env.PyObject_GetAttr(m, z, fw)
	a = m.M
	n = kC
	goto c0
c1:
	fz = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fz {
		goto be
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fA
	if fA != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
be:
	fB = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[24])))
	cC = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[28])))
	kE = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	aY = m.Env.X_PyDict_GetItem_KnownHash(m, kD, cC, kE)
	a = m.M
	if aY == 0 {
		goto c3
	}
	fC = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fC {
		A = aY
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = fC + 1
	A = aY
bf:
	kI = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[37])))
	kJ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(kJ)+72))
	if fG == 0 {
		goto c4
	}
	kK = m.T0[fG].(func(*base.Module, int32, int32) int32)(m, A, fF)
	a = m.M
	au = kK
c5:
	if au == 0 {
		L = A
		a5 = at
		N = fy
		O = n
		goto m
	}
	fH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fH {
		goto bg
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fI
	if fI != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bg:
	kM = *(*int32)(unsafe.Add(a, uint32(n)+4))
	kN = m.G28
	if kM == kN {
		goto c6
	}
	af = n
	bv = -2147483645
	bw = dq
	bx = 0
at:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au
	kO = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = kP
	fN = 0
	t = Fn3502(m, af, bw, bv, fN)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if by == fN {
		goto au
	}
	fO = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < fO {
		goto au
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = fP
	if fP != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	fQ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fQ {
		goto bh
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fR
	if fR != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bh:
	fS = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fS {
		goto bi
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fT
	if fT != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bi:
	cF = 0
	if t == cF {
		d = at
		e = cF
		goto a
	}
	kQ = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[27])))
	if t != fU {
		goto c7
	}
	bz = 1
av:
	fY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fY {
		goto bj
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fZ
	if fZ != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bj:
	if bz == 0 {
		goto a8
	}
	a0 = 165
	kV = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[25])))
	K = Fn3481(m, kW)
	a = m.M
	if K == 0 {
		d = a0
		e = cF
		goto a
	}
	kX = *(*int32)(unsafe.Add(a, uint32(K)+4))
	kY = m.G28
	if kX == kY {
		goto c8
	}
	ag = K
	a3 = 0
	bA = bl
	bB = -2147483647
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a3
	a4 = Fn3502(m, ag, bA, bB, 0)
	a = m.M
	Fn3459(m, a3)
	a = m.M
	f4 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < f4 {
		goto bk
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = f5
	if f5 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bk:
	if a4 != 0 {
		goto cU
	}
	f6 = a0
	goto aP
c3:
	fD = m.Env.PyErr_Occurred(m)
	a = m.M
	if fD == 0 {
		goto c9
	}
	kF = m.G15
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	kH = m.Env.PyErr_GivenExceptionMatches(m, fD, kG)
	a = m.M
	if kH == 0 {
		d = at
		e = n
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c9:
	fE = Fn3501(m, cC)
	a = m.M
	if fE == 0 {
		d = at
		e = n
		goto a
	}
	A = fE
	goto bf
c4:
	kL = m.Env.PyObject_GetAttr(m, A, fF)
	a = m.M
	au = kL
	goto c5
c6:
	av = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = av
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	fJ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fJ {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = fJ + 1
da:
	fK = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fK {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fK + 1
db:
	cD = 4
	cE = b + 64
	fL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fL {
		af = aZ
		bv = cD
		bw = cE
		bx = av
		goto at
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fM
	if fM != 0 {
		af = aZ
		bv = cD
		bw = cE
		bx = av
		goto at
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	af = aZ
	bv = cD
	bw = cE
	bx = av
	goto at
c7:
	fV = *(*int32)(unsafe.Add(a, uint32(t)+4))
	kR = m.G26
	if fV == kR {
		kS = *(*int32)(unsafe.Add(a, uint32(t)+8))
		bz = kS & 1
		goto av
	}
	kT = m.G27
	if fV == kT {
		lH = *(*float64)(unsafe.Add(a, uint32(t)+8))
		bz = base.F64_eq(lH, float64(0))
		goto av
	}
	fW = 0
	kU = m.Env.PyObject_RichCompare(m, t, fU, int32(2))
	a = m.M
	fX = Fn3618(m, kU)
	a = m.M
	if fW <= fX {
		bz = fX
		goto av
	}
	L = fW
	a5 = at
	N = t
	O = 0
	goto m
c8:
	a1 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	f0 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < f0 {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = f0 + 1
dc:
	f1 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < f1 {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = f1 + 1
dd:
	cG = 2
	cH = b + 64
	f2 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < f2 {
		ag = a1
		a3 = a2
		bA = cH
		bB = cG
		goto aw
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = f3
	if f3 != 0 {
		ag = a1
		a3 = a2
		bA = cH
		bB = cG
		goto aw
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	ag = a1
	a3 = a2
	bA = cH
	bB = cG
	goto aw
cx:
	cJ = *(*int32)(unsafe.Add(a, uint32(B)+4))
	gn = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < gn {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = gn + 1
de:
	a7 = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if a7 != 0 {
		goto df
	}
	cK = 0
bl:
	cL = B
	ax = cK
	ay = cJ
	goto cy
df:
	gp = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gp {
		cK = a7
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = gp + 1
	cK = a7
	goto bl
cL:
	k7 = m.G27
	if gG == k7 {
		lI = *(*float64)(unsafe.Add(a, uint32(c)+8))
		cO = base.F64_eq(lI, float64(0))
		goto ao
	}
	k8 = m.Env.PyObject_RichCompare(m, c, cN, int32(2))
	a = m.M
	gH = Fn3618(m, k8)
	a = m.M
	if 0 <= gH {
		cO = gH
		goto ao
	}
	k = f
	u = aB
	l = 173
	goto b
cE:
	g4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g4 == 0 {
		goto bm
	}
	lb = m.G15
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	ld = m.Env.PyErr_GivenExceptionMatches(m, g4, lc)
	a = m.M
	if ld != 0 {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	k = f
	u = aB
	l = 174
	goto b
bm:
	cQ = Fn3501(m, cP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cQ
	if cQ != 0 {
		P = cQ
		goto aZ
	}
	k = f
	u = aB
	l = 174
	goto b
dg:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bm
cC:
	aD = *(*int32)(unsafe.Add(a, uint32(P)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	g6 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < g6 {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = g6 + 1
dh:
	g7 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < g7 {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = g7 + 1
di:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aD
	cR = 1
	cS = b + 64
	g8 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < g8 {
		Q = a9
		bJ = cS
		ai = aD
		bK = cR
		goto aj
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = g9
	if g9 != 0 {
		Q = a9
		bJ = cS
		ai = aD
		bK = cR
		goto aj
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	Q = a9
	bJ = cS
	ai = aD
	bK = cR
	goto aj
bA:
	lj = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	lk = *(*int32)(unsafe.Add(a, uint32(lj)+84))
	if -1 < lk {
		goto o
	}
	if -1 < hs {
		goto o
	}
	ll = *(*int32)(unsafe.Add(a, uint32(aj)+84))
	if ll&1073741824 == 0 {
		goto o
	}
	lm = int32(*(*uint8)(unsafe.Add(a, uint32(R)+87)))
	if lm&64 == 0 {
		goto o
	}
	cW = *(*int32)(unsafe.Add(a, uint32(aj)+172))
	if cW == 0 {
		goto dj
	}
	ht = *(*int32)(unsafe.Add(a, uint32(cW)+8))
	if ht < 1 {
		al = aF
		goto i
	}
	cX = cW + 16
	hu = ht
dk:
	ln = *(*int32)(unsafe.Add(a, uint32(cX)))
	if ln == R {
		goto q
	}
	hv = hu + -1
	if hv == 0 {
		al = aF
		goto i
	}
	cX = cX + 4
	hu = hv
	goto dk
o:
	lp = m.Env.PyErr_GivenExceptionMatches(m, aj, R)
	a = m.M
	cZ = lp
	goto aA
dj:
	cY = aj
dl:
	if cY == 0 {
		goto dm
	}
	hw = *(*int32)(unsafe.Add(a, uint32(cY)+128))
	if hw != R {
		cY = hw
		goto dl
	}
	goto q
dm:
	lo = m.G18
	cZ = base.B2i32(R == lo)
	goto aA
bC:
	hB = m.Env.PyErr_Occurred(m)
	a = m.M
	if hB == 0 {
		goto dn
	}
	ls = m.G15
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	lu = m.Env.PyErr_GivenExceptionMatches(m, hB, lt)
	a = m.M
	if lu == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dn:
	hC = Fn3501(m, c0)
	a = m.M
	if hC == 0 {
		goto d
	}
	C = hC
	goto aB
bD:
	bb = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(C)+12))
	hD = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < hD {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = hD + 1
do:
	hE = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < hE {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = hE + 1
dp:
	c1 = 2
	c2 = b + 64
	hF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hF {
		ak = bb
		S = bc
		bM = c2
		bN = c1
		goto r
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = hG
	if hG != 0 {
		ak = bb
		S = bc
		bM = c2
		bN = c1
		goto r
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	ak = bb
	S = bc
	bM = c2
	bN = c1
	goto r
bF:
	c4 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	hR = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < hR {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = hR + 1
dq:
	bf = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if bf != 0 {
		goto dr
	}
	c5 = 0
bn:
	aH = c5
	aI = c4
	c6 = D
	goto bG
dr:
	hS = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < hS {
		c5 = bf
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = hS + 1
	c5 = bf
	goto bn
}
func Fn3642(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i2, b, dg, i3, bn, dh, ce, di, cf, dj, i4, dk, i5, cg, dl, ch int32
	var dm, bo, i6, i7, i8, i9, dn, ja, do, ci, cj, dp, jb, dq, dr, ck int32
	var aq, ar, jc, jd, je, jf, ds, q, r, s, bp, dt, bq, jg, cl, W int32
	var jh, du, cm, dv, cn, dw, ji, as, x, y, dx, dy, jj, jk, X, dz int32
	var dA, dB, dC, jl, jm, z, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM int32
	var dN, jn, co, jo, aN, dO, dP, jp, jq, jr, dQ, cp, I, js, jt, at int32
	var au, dR, dS, cq, cr, dT, dU, J, br, Y, bs, dV, K, dW, dX, dY int32
	var dZ, d0, d1, d2, d3, d4, ju, cs, d5, jv, jw, d6, d, k, aO, jx int32
	var ct, Z, jy, d7, cu, d8, cv, d9, jz, aa, l, n, ea, eb, jA, cw int32
	var jB, aP, ec, ed, jC, jD, jE, cx, ab, jF, ee, jG, ef, jH, jI, t int32
	var eg, eh, ei, jJ, jK, av, aw, ej, ek, cy, cz, el, em, bt, L, bu int32
	var ac, en, g, eo, ep, eq, er, es, et, eu, jL, ev, ew, jM, jN, jO int32
	var jP, ex, bv, ey, ez, eA, bw, eB, eC, eD, bx, eE, eF, eG, by, eH int32
	var eI, eJ, eK, jQ, bz, ad, N, jR, eL, jS, jT, jU, jV, jW, cA, eM int32
	var eN, cB, jX, eO, cC, eP, jY, jZ, cD, eQ, c, eR, j0, eS, j1, eT int32
	var j2, j3, O, eU, j4, eV, j5, eW, j6, j7, eX, cE, eY, eZ, j8, e0 int32
	var j9, e1, ka, kb, P, e2, kc, e3, kd, e4, ke, kf, e5, ax, e6, e7 int32
	var kg, e8, kh, e9, ki, kj, ae, aQ, fa, kk, cF, kl, aR, fb, fc, km int32
	var kn, ko, fd, A, kp, fe, kq, ff, kr, ks, af, fg, fh, fi, fj, fk int32
	var fl, fm, fn, fo, fp, kt, ku, kv, kw, cG, aS, kx, ky, Q, kz, kA int32
	var aT, aU, fq, fr, cH, cI, fs, ft, ag, aV, bA, bB, fu, aW, fv, fw int32
	var ay, fx, fy, kB, fz, kC, fA, kD, kE, u, aX, aY, fB, kF, cJ, kG int32
	var aZ, fC, fD, kH, kI, kJ, fE, B, kK, fF, kL, fG, kM, kN, ah, fH int32
	var fI, fJ, fK, fL, fM, fN, fO, ai, fP, kO, kP, fQ, fR, kQ, kR, kS int32
	var fS, kT, fT, cK, fU, kU, cL, kV, a0, fV, fW, kW, kX, kY, fX, C int32
	var kZ, fY, k0, fZ, k1, k2, o, az, f0, f1, f2, k3, cM, k4, a1, f3 int32
	var f4, k5, k6, k7, f5, D, k8, f6, k9, f7, la, lb, aA, f8, f9, lc int32
	var ld, a2, a3, ga, gb, cN, cO, gc, gd, R, aj, bC, bD, le, lf, ge int32
	var lg, gf, gg, gh, gi, gj, gk, E, lh, gl, gm, li, lj, lk, bE, ll int32
	var gn, bF, gp, gq, cP, cQ, lm, ln, S, lo, lp, a4, a5, gr, gs, cR int32
	var cS, gt, gu, ak, a6, bG, bH, aB, gv, gw, bI, gx, gy, gz, gA, bJ int32
	var bK, e, f, gB, gC, gD, h, i, j, p, a7, al, gE, gF, gG, gH int32
	var gI, gJ, bL, gK, gL, gM, F, lq, cT, lr, gN, gO, cU, gP, a8, gQ int32
	var cV, gR, aC, cW, aD, gS, gT, gU, bM, gV, gW, gX, gY, gZ, g0, aE int32
	var bN, bO, ls, lt, bP, g1, g2, g3, g4, g5, g6, aF, cX, aG, g7, g8 int32
	var g9, ha, hb, hc, hd, he, hf, v, w, hg, bQ, hh, hi, hj, hk, hl int32
	var hm, hn, bR, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx, aH, cY, hy int32
	var lu, am, T, lv, hz, lw, lx, ly, lz, lA, cZ, hA, c0, hB, lB, hC int32
	var c1, hD, lC, lD, c2, hE, aI, hF, hG, lE, c3, lF, a9, hH, hI, lG int32
	var lH, lI, hJ, G, lJ, lK, ba, bb, hK, hL, c4, c5, hM, hN, an, U int32
	var bS, bT, hO, lL, hP, hQ, hR, hS, bc, c6, hT, hU, bd, hV, H, bU int32
	var lM, hW, hX, c7, hY, be, hZ, c8, h0, aJ, aK, c9, h1, h2, h3, bV int32
	var h4, h5, h6, h7, h8, h9, aL, bW, bX, lN, lO, bY, ia, ib, ic, id int32
	var ie, ig, aM, ao, ih, bZ, ii, ij, ik, il, im, in, io, V, ip, iq int32
	var ir, is, it, iu, da, db, dc, dd, de, df, b0, b1, b2, b3, b4, b5 int32
	var iv, iw, ix, iy, iz, iA, iB, b6, iC, iD, b7, iE, iF, b8, iG, iH int32
	var iI, bf, bg, bh, ap, bi, bj, iJ, iK, iL, iM, iN, iO, iP, iQ, iR int32
	var iS, b9, iT, iU, ca, iV, iW, bk, cb, lP, lQ, lR, cc, iX, iY, cd int32
	var iZ, i0, i1, bl, bm int32
	var lS int64
	var lT, lU, lV float64
	_, _, _, _ = i8, lt, lO, lR
	i2 = m.G0
	b = i2 - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	dg = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i3
	lS = *(*int64)(unsafe.Add(a, uint32(dg)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = lS
	if l3 == 0 {
		goto aw
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bn < 0 {
		goto h
	}
	if bn == 0 {
		goto aw
	}
	dh = l1 + l2<<2
	switch l2 {
	case 0:
		goto bl
	case 1:
		goto ax
	case 2:
		goto bm
	default:
	}
bn:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	bo = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bo + 50891
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bo + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bo + 18628
	i6 = m.G13
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	i8 = m.Env.PyErr_Format(m, i7, bo+88888, b)
	a = m.M
i:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cd == 0 {
		goto q
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < iZ {
		goto q
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = i0
	if i0 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
q:
	i1 = m.G1
	Fn3477(m, i1+50884, 178, i1+1979)
	a = m.M
	bl = 0
	bm = b
j:
	m.G0 = bm + 128
	return bl
h:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cc == 0 {
		goto i
	}
	iX = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < iX {
		goto i
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = iY
	if iY != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
	goto i
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	cb = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cb + 50891
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cb + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cb + 18628
	lP = m.G13
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	lR = m.Env.PyErr_Format(m, lQ, cb+88888, b+32)
	a = m.M
	goto h
bo:
	bk = aq + 2
	goto d
bp:
	bk = aq + 3
	goto d
k:
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	r = *(*int32)(unsafe.Add(a, uint32(b)+56))
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	bp = b + 68
	dt = b + 64 | 4
	bq = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jg = *(*int32)(unsafe.Add(a, uint32(bq)+92))
	cl = jg
bq:
	W = *(*int32)(unsafe.Add(a, uint32(cl)))
	if W == 0 {
		goto br
	}
	jh = m.G5
	if W != jh {
		goto bs
	}
br:
	du = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	if du != 0 {
		cl = du
		goto bq
	}
	cm = 0
	as = cm
	x = cm
	y = cm
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = r
	dx = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dx {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = dx + 1
bu:
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dy
	jj = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	X = m.Env.PyObject_VectorcallMethod(m, jk, b+64, int32(-2147483647), dy)
	a = m.M
	dz = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dz {
		goto ay
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dA
	if dA != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ay:
	if X != 0 {
		goto bv
	}
	aH = 194
bw:
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cY
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cY
	hy = *(*int32)(unsafe.Add(a, uint32(bq)+88))
	lu = m.G15
	if hy == cY {
		ao = aH
		goto l
	}
	am = *(*int32)(unsafe.Add(a, uint32(hy)+4))
	T = *(*int32)(unsafe.Add(a, uint32(lu)))
	if am == T {
		goto r
	}
	lv = *(*int32)(unsafe.Add(a, uint32(T)+4))
	hz = *(*int32)(unsafe.Add(a, uint32(lv)+84))
	if hz&67108864 == 0 {
		goto bx
	}
	lw = Fn3499(m, am, T)
	a = m.M
	c2 = lw
az:
	if c2 == 0 {
		ao = aH
		goto l
	}
r:
	hE = m.G1
	Fn3477(m, hE+50884, aH, hE+1979)
	a = m.M
	Fn3478(m, bq, b+124, b+120, b+116)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(b)+120))
	hF = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < hF {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = hF + 1
by:
	hG = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[24])))
	c3 = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[25])))
	lF = *(*int32)(unsafe.Add(a, uint32(c3)+12))
	a9 = m.Env.X_PyDict_GetItem_KnownHash(m, lE, c3, lF)
	a = m.M
	if a9 == 0 {
		goto bz
	}
	hH = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < hH {
		G = a9
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = hH + 1
	G = a9
aA:
	lJ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	lK = m.G28
	if lJ == lK {
		goto bA
	}
	an = G
	U = 0
	bS = bp
	bT = -2147483647
s:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	hO = 0
	lL = Fn3502(m, an, bS, bT, hO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = lL
	if U == hO {
		goto t
	}
	hP = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hP {
		goto t
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hQ
	if hQ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
t:
	hR = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hR {
		goto aB
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = hS
	if hS != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aB:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bc == 0 {
		goto e
	}
	c6 = 0
	Fn3531(m, bc, c6, c6, c6)
	a = m.M
	hT = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < hT {
		goto e
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = hU
	if hU != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
e:
	bd = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hV = *(*int32)(unsafe.Add(a, uint32(bd)+92))
	H = *(*int32)(unsafe.Add(a, uint32(hV)))
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(hV))) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bU
	if H == bU {
		goto bB
	}
	lM = m.G5
	if H != lM {
		goto bC
	}
bB:
	if H == 0 {
		goto u
	}
	hW = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hW {
		goto u
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = hX
	if hX != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
u:
	h0 = 0
	aJ = h0
	aK = h0
	c9 = bU
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c9
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aJ
	Fn3478(m, bd, b+108, b+104, b+100)
	a = m.M
	h1 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < h1 {
		goto aC
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = h2
	if h2 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aC:
	h3 = *(*int32)(unsafe.Add(a, uint32(bd)+92))
	bV = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = c9
	if bV == 0 {
		goto v
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < h4 {
		goto v
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = h5
	if h5 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
v:
	if aK == 0 {
		goto w
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < h6 {
		goto w
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = h7
	if h7 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
w:
	if aJ == 0 {
		goto x
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < h8 {
		goto x
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = h9
	if h9 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
x:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bW = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bX = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bX == 0 {
		goto aD
	}
	lN = *(*int32)(unsafe.Add(a, uint32(bX)+20))
	if lN == aL {
		goto aD
	}
	lO = m.Env.PyException_SetTraceback(m, bX, aL)
	a = m.M
aD:
	bY = *(*int32)(unsafe.Add(a, uint32(bd)+88))
	*(*int32)(unsafe.Add(a, uint32(bd)+88)) = bX
	if bY == 0 {
		goto y
	}
	ia = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < ia {
		goto y
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = ib
	if ib != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
y:
	if bW == 0 {
		goto z
	}
	ic = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < ic {
		goto z
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = id
	if id != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
z:
	if aL == 0 {
		goto A
	}
	ie = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ie {
		goto A
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ig
	if ig != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
A:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aM
	ao = 197
l:
	ih = *(*int32)(unsafe.Add(a, uint32(bq)+92))
	bZ = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = as
	if bZ == 0 {
		goto B
	}
	ii = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < ii {
		goto B
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ij
	if ij != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
B:
	if y == 0 {
		goto C
	}
	ik = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ik {
		goto C
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = il
	if il != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
C:
	im = 0
	if x == im {
		goto aE
	}
	in = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < in {
		goto aE
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = io
	V = 0
	if io != 0 {
		b0 = V
		b1 = V
		b2 = V
		b3 = ao
		b4 = V
		goto D
	}
	ip = V
	iq = x
	ir = V
	is = ao
	it = V
	iu = V
bE:
	m.Env.X_Py_Dealloc(m, iq)
	a = m.M
	da = ip
	db = ir
	dc = is
	dd = it
	de = iu
aF:
	b0 = de
	b1 = da
	b2 = db
	b3 = dc
	b4 = dd
D:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if b5 == 0 {
		goto E
	}
	iv = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < iv {
		goto E
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = iw
	if iw != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
E:
	ix = b0
	iy = b2
	iz = b1
	iA = b3
	iB = b4
bF:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if b6 == 0 {
		goto F
	}
	iC = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < iC {
		goto F
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = iD
	if iD != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
F:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if b7 == 0 {
		goto G
	}
	iE = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < iE {
		goto G
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = iF
	if iF != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
G:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if b8 == 0 {
		goto H
	}
	iG = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < iG {
		goto H
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = iH
	if iH != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
H:
	iI = m.G1
	Fn3477(m, iI+50884, iA, iI+1979)
	a = m.M
	bf = ix
	bg = 0
	bh = iy
	ap = b
	bi = iz
	bj = iB
bG:
	if X == 0 {
		goto I
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < iJ {
		goto I
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = iK
	if iK != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
I:
	if bj == 0 {
		goto J
	}
	iL = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < iL {
		goto J
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = iM
	if iM != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
J:
	if bf == 0 {
		goto K
	}
	iN = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < iN {
		goto K
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = iO
	if iO != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
K:
	if bi == 0 {
		goto L
	}
	iP = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < iP {
		goto L
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = iQ
	if iQ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
L:
	if bh == 0 {
		goto M
	}
	iR = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < iR {
		goto M
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = iS
	if iS != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
M:
	b9 = *(*int32)(unsafe.Add(a, uint32(ap)+56))
	if b9 == 0 {
		goto N
	}
	iT = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < iT {
		goto N
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = iU
	if iU != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
N:
	ca = *(*int32)(unsafe.Add(a, uint32(ap)+60))
	if ca == 0 {
		bl = bg
		bm = ap
		goto j
	}
	iV = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < iV {
		bl = bg
		bm = ap
		goto j
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = iW
	if iW != 0 {
		bl = bg
		bm = ap
		goto j
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
	bl = bg
	bm = ap
	goto j
aG:
	do = (2 - l2) & 3
	if do == 0 {
		ck = l2
		goto bH
	}
	ci = l2
	cj = b + 56 + l2<<2
	dp = do
bI:
	jb = *(*int32)(unsafe.Add(a, uint32(cj)))
	if jb == 0 {
		bk = ci
		goto d
	}
	dq = ci + 1
	dr = dp + -1
	if dr != 0 {
		ci = dq
		cj = cj + 4
		dp = dr
		goto bI
	}
	ck = dq
bH:
	if uint32(l2+1) < 3 {
		goto k
	}
	aq = ck
	ar = b + 56 + ck<<2
bJ:
	jc = *(*int32)(unsafe.Add(a, uint32(ar)))
	if jc == 0 {
		bk = aq
		goto d
	}
	jd = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	if jd != 0 {
		goto bK
	}
	bk = aq + 1
	goto d
bl:
	i9 = m.G1
	dn = 0
	ja = Fn3620(m, l3, dh, b+64, b+56, l2, bn, i9+50891, dn)
	a = m.M
	if ja < dn {
		goto h
	}
	goto aG
aw:
	if l2 != 2 {
		goto bn
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l1)))
	dl = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < dl {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = dl + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < dm {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = dm + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ch
	goto k
ax:
	cf = *(*int32)(unsafe.Add(a, uint32(l1)))
	dj = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < dj {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = dj + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cf
	i4 = m.G1
	dk = 0
	i5 = Fn3620(m, l3, dh, b+64, b+56, l2, bn, i4+50891, dk)
	a = m.M
	if i5 < dk {
		goto h
	}
	if 1 < uint32(l2) {
		goto k
	}
	goto aG
bm:
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	di = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < di {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = di + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ce
	goto ax
bK:
	je = *(*int32)(unsafe.Add(a, uint32(ar+8)))
	if je == 0 {
		goto bo
	}
	jf = *(*int32)(unsafe.Add(a, uint32(ar+12)))
	if jf == 0 {
		goto bp
	}
	ds = aq + 4
	if ds != 2 {
		aq = ds
		ar = ar + 16
		goto bJ
	}
	goto k
bs:
	dv = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dv {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = dv + 1
bP:
	cn = *(*int32)(unsafe.Add(a, uint32(W)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < dw {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = dw + 1
bQ:
	ji = m.Env.PyException_GetTraceback(m, W)
	a = m.M
	as = W
	x = ji
	y = cn
	goto bt
aE:
	df = 0
	b0 = df
	b1 = df
	b2 = df
	b3 = ao
	b4 = im
	goto D
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = q
	dB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dB {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = dB + 1
bR:
	dC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dC
	jl = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	z = m.Env.PyObject_VectorcallMethod(m, jm, b+64, int32(-2147483647), dC)
	a = m.M
	dD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dD {
		goto aH
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dE
	if dE != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aH:
	if z == 0 {
		aH = 195
		goto bw
	}
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dF
	if y == dF {
		goto O
	}
	dG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dG {
		goto O
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dH
	if dH != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
O:
	if as == 0 {
		goto P
	}
	dI = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dI {
		goto P
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dJ
	if dJ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
P:
	if x == 0 {
		goto Q
	}
	dK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dK {
		goto Q
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dL
	if dL != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Q:
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dM
	dN = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[24])))
	co = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[26])))
	jo = *(*int32)(unsafe.Add(a, uint32(co)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, jn, co, jo)
	a = m.M
	if aN == dM {
		goto bS
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dO {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = dO + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aN
	I = aN
bU:
	js = *(*int32)(unsafe.Add(a, uint32(I)+4))
	jt = m.G28
	if js == jt {
		goto bV
	}
	J = 0
	br = bp
	Y = I
	bs = -2147483647
R:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	dV = 0
	K = Fn3502(m, Y, br, bs, dV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = K
	if J == dV {
		goto S
	}
	dW = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dW {
		goto S
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dX
	if dX != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
S:
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dZ {
		goto aI
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = d0
	if d0 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if K != 0 {
		goto bW
	}
	d1 = dY
bX:
	d2 = d1
	d3 = 199
bY:
	d4 = 0
	ix = d2
	iy = d4
	iz = d4
	iA = d3
	iB = z
	goto bF
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	ju = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[27])))
	d5 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < d5 {
		d6 = cs
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = d5 + 1
	jv = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[27])))
	d6 = jw
bZ:
	d = d6
	k = 0
m:
	aO = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jx = *(*int32)(unsafe.Add(a, uint32(aO)+92))
	ct = jx
b0:
	Z = *(*int32)(unsafe.Add(a, uint32(ct)))
	if Z == 0 {
		goto b1
	}
	jy = m.G5
	if Z != jy {
		goto b2
	}
b1:
	d7 = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	if d7 != 0 {
		ct = d7
		goto b0
	}
	cu = 0
	aa = cu
	l = cu
	n = cu
b3:
	ea = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ea
	eb = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[24])))
	cw = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[28])))
	jB = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, jA, cw, jB)
	a = m.M
	if aP == ea {
		goto b4
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ec {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = ec + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aP
	ab = aP
b6:
	jF = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[38])))
	jG = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(jG)+72))
	if ef == 0 {
		goto b7
	}
	jH = m.T0[ef].(func(*base.Module, int32, int32) int32)(m, ab, ee)
	a = m.M
	t = jH
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = t
	if t == 0 {
		goto f
	}
	eg = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eg {
		goto aJ
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eh
	if eh != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aJ:
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ei
	jJ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	jK = m.G28
	if jJ == jK {
		goto b9
	}
	bt = -2147483644
	L = ei
	bu = dt
	ac = t
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	en = 0
	g = Fn3502(m, ac, bu, bt, en)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	if L == en {
		goto U
	}
	eo = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eo {
		goto U
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ep
	if ep != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	eq = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eq {
		goto aK
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = er
	if er != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aK:
	es = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = es
	if g == es {
		goto ca
	}
	if k == 0 {
		goto V
	}
	et = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < et {
		goto V
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eu
	if eu != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	jL = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[27])))
	if g == ev {
		goto aL
	}
	ew = *(*int32)(unsafe.Add(a, uint32(g)+4))
	jM = m.G26
	if ew != jM {
		goto cb
	}
	jN = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cX = jN & 1
aM:
	if cX != 0 {
		goto aL
	}
	aG = Fn3640(m, d, g, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aG
	if aG != 0 {
		goto cc
	}
	v = g
	w = 227
c:
	hg = *(*int32)(unsafe.Add(a, uint32(aO)+92))
	bQ = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = aa
	if bQ == 0 {
		goto W
	}
	hh = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < hh {
		goto W
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = hi
	if hi != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
W:
	if n == 0 {
		goto X
	}
	hj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hj {
		goto X
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = hk
	if hk != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
X:
	if l == 0 {
		da = d
		db = v
		dc = w
		dd = z
		de = K
		goto aF
	}
	hl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < hl {
		da = d
		db = v
		dc = w
		dd = z
		de = K
		goto aF
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hm
	if hm != 0 {
		b0 = K
		b1 = d
		b2 = v
		b3 = w
		b4 = z
		goto D
	}
	ip = d
	iq = l
	ir = v
	is = w
	it = z
	iu = K
	goto bE
bS:
	dP = m.Env.PyErr_Occurred(m)
	a = m.M
	if dP == 0 {
		goto aN
	}
	jp = m.G15
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	jr = m.Env.PyErr_GivenExceptionMatches(m, dP, jq)
	a = m.M
	if jr != 0 {
		goto cd
	}
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dQ
	d1 = dQ
	goto bX
aN:
	cp = Fn3501(m, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cp
	if cp != 0 {
		I = cp
		goto bU
	}
	d2 = 0
	d3 = 199
	goto bY
cd:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aN
bV:
	at = *(*int32)(unsafe.Add(a, uint32(I)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = at
	au = *(*int32)(unsafe.Add(a, uint32(I)+8))
	dR = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dR {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = dR + 1
ce:
	dS = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dS {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = dS + 1
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = au
	cq = 2
	cr = b + 64
	dT = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dT {
		J = at
		br = cr
		Y = au
		bs = cq
		goto R
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dU
	if dU != 0 {
		J = at
		br = cr
		Y = au
		bs = cq
		goto R
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	J = at
	br = cr
	Y = au
	bs = cq
	goto R
aL:
	hn = *(*int32)(unsafe.Add(a, uint32(aO)+92))
	bR = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = aa
	if bR == 0 {
		goto Y
	}
	ho = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < ho {
		goto Y
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = hp
	if hp != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
Y:
	if n == 0 {
		goto Z
	}
	hq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hq {
		goto Z
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = hr
	if hr != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Z:
	if l == 0 {
		goto aa
	}
	hs = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < hs {
		goto aa
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ht
	if ht != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aa:
	hu = m.G5
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	if 1073741823 < hv {
		hx = hu
		goto cg
	}
	hw = m.G5
	*(*int32)(unsafe.Add(a, uint32(hw))) = hv + 1
	hx = hw
cg:
	bf = K
	bg = hx
	bh = g
	ap = b
	bi = d
	bj = z
	goto bG
b2:
	d8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < d8 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = d8 + 1
ch:
	cv = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < d9 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = d9 + 1
ci:
	jz = m.Env.PyException_GetTraceback(m, Z)
	a = m.M
	aa = Z
	l = jz
	n = cv
	goto b3
g:
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eD
	bx = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bx == eD {
		goto ab
	}
	eE = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < eE {
		goto ab
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = eF
	if eF != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
ab:
	eG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eG
	by = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if by == eG {
		goto ac
	}
	eH = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < eH {
		goto ac
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = eI
	if eI != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
ac:
	eJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(aO)+88))
	jQ = m.G54
	bz = 203
	if eK == eJ {
		v = k
		w = bz
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(eK)+4))
	N = *(*int32)(unsafe.Add(a, uint32(jQ)))
	if ad == N {
		goto ad
	}
	jR = *(*int32)(unsafe.Add(a, uint32(N)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(jR)+84))
	if eL&67108864 == 0 {
		goto cj
	}
	jS = Fn3499(m, ad, N)
	a = m.M
	cD = jS
aO:
	if cD == 0 {
		v = k
		w = bz
		goto c
	}
ad:
	eQ = m.G1
	Fn3477(m, eQ+50884, 203, eQ+1979)
	a = m.M
	Fn3478(m, aO, b+116, b+112, b+124)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+112))
	eR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eR {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eR + 1
ck:
	j0 = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[31])))
	j1 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(j1)+72))
	if eT == 0 {
		goto cl
	}
	j2 = m.T0[eT].(func(*base.Module, int32, int32) int32)(m, r, eS)
	a = m.M
	O = j2
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = O
	eU = 206
	if O == 0 {
		bK = eU
		goto n
	}
	j4 = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[32])))
	j5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(j5)+76))
	if eW == 0 {
		goto cn
	}
	j6 = m.T0[eW].(func(*base.Module, int32, int32, int32) int32)(m, c, eV, O)
	a = m.M
	eX = j6
co:
	cE = 0
	if eX < cE {
		e = cE
		f = eU
		goto a
	}
	eY = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eY {
		goto aP
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eZ
	if eZ != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aP:
	j8 = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[31])))
	j9 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(j9)+72))
	if e1 == 0 {
		goto cp
	}
	ka = m.T0[e1].(func(*base.Module, int32, int32) int32)(m, q, e0)
	a = m.M
	P = ka
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = P
	e2 = 207
	if P == 0 {
		e = cE
		f = e2
		goto a
	}
	kc = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[33])))
	kd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(kd)+76))
	if e4 == 0 {
		goto cr
	}
	ke = m.T0[e4].(func(*base.Module, int32, int32, int32) int32)(m, c, e3, P)
	a = m.M
	e5 = ke
cs:
	ax = 0
	if e5 < ax {
		e = ax
		f = e2
		goto a
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < e6 {
		goto aQ
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = e7
	if e7 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aQ:
	kg = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[34])))
	kh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e9 = *(*int32)(unsafe.Add(a, uint32(kh)+72))
	if e9 == 0 {
		goto ct
	}
	ki = m.T0[e9].(func(*base.Module, int32, int32) int32)(m, c, e8)
	a = m.M
	ae = ki
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ae
	aQ = 209
	if ae == 0 {
		e = ax
		f = aQ
		goto a
	}
	fa = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[24])))
	cF = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[34])))
	kl = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, kk, cF, kl)
	a = m.M
	if aR == 0 {
		goto cv
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fb {
		A = aR
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = fb + 1
	A = aR
aR:
	kp = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[39])))
	kq = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(kq)+72))
	if ff == 0 {
		goto cw
	}
	kr = m.T0[ff].(func(*base.Module, int32, int32) int32)(m, A, fe)
	a = m.M
	af = kr
cx:
	if af == 0 {
		gB = A
		gC = ax
		gD = aQ
		goto aS
	}
	fg = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fg {
		goto aT
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fh
	if fh != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aT:
	fi = 0
	fj = Fn3621(m, ae, af)
	a = m.M
	if fi <= fj {
		goto cy
	}
	h = 0
	i = af
	j = fi
	p = aQ
b:
	a7 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = al
	if i == al {
		goto ae
	}
	gE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gE {
		goto ae
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gF
	if gF != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ae:
	if h == 0 {
		goto af
	}
	gG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gG {
		goto af
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gH
	if gH != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
af:
	if j == 0 {
		goto ag
	}
	gI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gI {
		goto ag
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gJ
	if gJ != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ag:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bL == 0 {
		goto ah
	}
	gK = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < gK {
		goto ah
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = gL
	if gL != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
ah:
	gM = *(*int32)(unsafe.Add(a, uint32(a7)+92))
	F = *(*int32)(unsafe.Add(a, uint32(gM)))
	lq = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(gM))) = lq
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cT
	if F == cT {
		goto cz
	}
	lr = m.G5
	if F != lr {
		goto cA
	}
cz:
	if F == 0 {
		goto ai
	}
	gN = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gN {
		goto ai
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gO
	if gO != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ai:
	gR = 0
	aC = gR
	cW = cT
	aD = gR
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aC
	Fn3478(m, a7, b+88, b+92, b+96)
	a = m.M
	gS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gS {
		goto aU
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gT
	if gT != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aU:
	gU = *(*int32)(unsafe.Add(a, uint32(a7)+92))
	bM = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = cW
	if bM == 0 {
		goto aj
	}
	gV = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < gV {
		goto aj
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = gW
	if gW != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
aj:
	if aD == 0 {
		goto ak
	}
	gX = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gX {
		goto ak
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = gY
	if gY != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ak:
	if aC == 0 {
		goto al
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gZ {
		goto al
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = g0
	if g0 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
al:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bN = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bO == 0 {
		goto aV
	}
	ls = *(*int32)(unsafe.Add(a, uint32(bO)+20))
	if ls == aE {
		goto aV
	}
	lt = m.Env.PyException_SetTraceback(m, bO, aE)
	a = m.M
aV:
	bP = *(*int32)(unsafe.Add(a, uint32(a7)+88))
	*(*int32)(unsafe.Add(a, uint32(a7)+88)) = bO
	if bP == 0 {
		goto am
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < g1 {
		goto am
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = g2
	if g2 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
am:
	if bN == 0 {
		goto an
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < g3 {
		goto an
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = g4
	if g4 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
an:
	if aE == 0 {
		goto ao
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < g5 {
		goto ao
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = g6
	if g6 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
ao:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aF
	v = k
	w = p
	goto c
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	goto g
b4:
	ed = m.Env.PyErr_Occurred(m)
	a = m.M
	if ed == 0 {
		goto cC
	}
	jC = m.G15
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	jE = m.Env.PyErr_GivenExceptionMatches(m, ed, jD)
	a = m.M
	if jE == 0 {
		goto aW
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cC:
	cx = Fn3501(m, cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cx
	if cx == 0 {
		goto aW
	}
	ab = cx
	goto b6
b7:
	jI = m.Env.PyObject_GetAttr(m, ab, ee)
	a = m.M
	t = jI
	goto b8
f:
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eA
	bw = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bw == eA {
		goto g
	}
	eB = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < eB {
		goto g
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = eC
	if eC != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	goto g
b9:
	av = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ej = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ej {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = ej + 1
cD:
	ek = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ek {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = ek + 1
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aw
	cy = 5
	cz = b + 64
	el = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < el {
		bt = cy
		L = av
		bu = cz
		ac = aw
		goto T
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = em
	if em != 0 {
		bt = cy
		L = av
		bu = cz
		ac = aw
		goto T
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	bt = cy
	L = av
	bu = cz
	ac = aw
	goto T
ca:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bv == 0 {
		goto f
	}
	ey = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ey {
		goto f
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = ez
	if ez != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
	goto f
cb:
	jO = m.G27
	if ew == jO {
		lT = *(*float64)(unsafe.Add(a, uint32(g)+8))
		cX = base.F64_eq(lT, float64(0))
		goto aM
	}
	jP = m.Env.PyObject_RichCompare(m, g, ev, int32(2))
	a = m.M
	ex = Fn3618(m, jP)
	a = m.M
	if 0 <= ex {
		cX = ex
		goto aM
	}
	v = g
	w = 225
	goto c
cj:
	jT = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+84))
	if -1 < jU {
		goto o
	}
	if -1 < eL {
		goto o
	}
	jV = *(*int32)(unsafe.Add(a, uint32(ad)+84))
	if jV&1073741824 == 0 {
		goto o
	}
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(N)+87)))
	if jW&64 == 0 {
		goto o
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ad)+172))
	if cA == 0 {
		goto cF
	}
	eM = *(*int32)(unsafe.Add(a, uint32(cA)+8))
	if eM < 1 {
		v = k
		w = bz
		goto c
	}
	eN = eM
	cB = cA + 16
cG:
	jX = *(*int32)(unsafe.Add(a, uint32(cB)))
	if jX == N {
		goto ad
	}
	eO = eN + -1
	if eO == 0 {
		v = k
		w = bz
		goto c
	}
	eN = eO
	cB = cB + 4
	goto cG
o:
	jZ = m.Env.PyErr_GivenExceptionMatches(m, ad, N)
	a = m.M
	cD = jZ
	goto aO
cF:
	cC = ad
cH:
	if cC == 0 {
		goto cI
	}
	eP = *(*int32)(unsafe.Add(a, uint32(cC)+128))
	if eP != N {
		cC = eP
		goto cH
	}
	goto ad
cI:
	jY = m.G18
	cD = base.B2i32(N == jY)
	goto aO
cl:
	j3 = m.Env.PyObject_GetAttr(m, r, eS)
	a = m.M
	O = j3
	goto cm
aS:
	h = gB
	i = 0
	j = gC
	p = gD
	goto b
a:
	gB = 0
	gC = e
	gD = f
	goto aS
n:
	e = 0
	f = bK
	goto a
cn:
	j7 = m.Env.PyObject_SetAttr(m, c, eV, O)
	a = m.M
	eX = j7
	goto co
cp:
	kb = m.Env.PyObject_GetAttr(m, q, e0)
	a = m.M
	P = kb
	goto cq
cr:
	kf = m.Env.PyObject_SetAttr(m, c, e3, P)
	a = m.M
	e5 = kf
	goto cs
ct:
	kj = m.Env.PyObject_GetAttr(m, c, e8)
	a = m.M
	ae = kj
	goto cu
cv:
	fc = m.Env.PyErr_Occurred(m)
	a = m.M
	if fc == 0 {
		goto cJ
	}
	km = m.G15
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	ko = m.Env.PyErr_GivenExceptionMatches(m, fc, kn)
	a = m.M
	if ko == 0 {
		e = ax
		f = aQ
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cJ:
	fd = Fn3501(m, cF)
	a = m.M
	if fd == 0 {
		e = ax
		f = aQ
		goto a
	}
	A = fd
	goto aR
cw:
	ks = m.Env.PyObject_GetAttr(m, A, fe)
	a = m.M
	af = ks
	goto cx
cy:
	fk = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fk {
		goto aX
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fl
	if fl != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	fm = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fm {
		goto aY
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fn
	if fn != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aY:
	if fj == 0 {
		goto cK
	}
	fo = 0
	fp = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[24])))
	ku = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[40])))
	kv = m.G12
	kw = m.Env.PyDict_SetItem(m, kt, ku, kv)
	a = m.M
	if fo <= kw {
		goto cL
	}
	e = fo
	f = 213
	goto a
cK:
	kB = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[34])))
	kC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(kC)+72))
	if fA == 0 {
		goto cM
	}
	kD = m.T0[fA].(func(*base.Module, int32, int32) int32)(m, c, fz)
	a = m.M
	u = kD
cN:
	aX = 0
	aY = 216
	if u == aX {
		e = aX
		f = aY
		goto a
	}
	fB = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[24])))
	cJ = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[34])))
	kG = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
	aZ = m.Env.X_PyDict_GetItem_KnownHash(m, kF, cJ, kG)
	a = m.M
	if aZ == 0 {
		goto cO
	}
	fC = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fC {
		B = aZ
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fC + 1
	B = aZ
aZ:
	kK = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[35])))
	kL = *(*int32)(unsafe.Add(a, uint32(B)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(kL)+72))
	if fG == 0 {
		goto cP
	}
	kM = m.T0[fG].(func(*base.Module, int32, int32) int32)(m, B, fF)
	a = m.M
	ah = kM
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ah
	if ah == 0 {
		h = B
		i = u
		j = aX
		p = aY
		goto b
	}
	fH = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fH {
		goto a0
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fI
	if fI != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
a0:
	fJ = 0
	fK = Fn3621(m, u, ah)
	a = m.M
	if fJ <= fK {
		goto cR
	}
	h = 0
	i = u
	j = fJ
	p = aY
	goto b
cL:
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cG
	aS = 214
	kx = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[25])))
	Q = Fn3481(m, ky)
	a = m.M
	if Q == cG {
		e = cG
		f = aS
		goto a
	}
	kz = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	kA = m.G28
	if kz == kA {
		goto cS
	}
	ag = Q
	aV = 0
	bA = -2147483647
	bB = bp
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aV
	fu = 0
	aW = Fn3502(m, ag, bB, bA, fu)
	a = m.M
	Fn3459(m, aV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fv {
		goto a1
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fw
	if fw != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
a1:
	if aW == 0 {
		bK = aS
		goto n
	}
	ay = 0
	Fn3531(m, aW, ay, ay, ay)
	a = m.M
	fx = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fx {
		e = ay
		f = aS
		goto a
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fy
	if fy != 0 {
		e = ay
		f = aS
		goto a
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	e = ay
	f = aS
	goto a
cS:
	aT = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	fq = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fq {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = fq + 1
cT:
	fr = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fr {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = fr + 1
cU:
	cH = 2
	cI = b + 64
	fs = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fs {
		ag = aT
		aV = aU
		bA = cH
		bB = cI
		goto ap
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ft
	if ft != 0 {
		ag = aT
		aV = aU
		bA = cH
		bB = cI
		goto ap
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	ag = aT
	aV = aU
	bA = cH
	bB = cI
	goto ap
cM:
	kE = m.Env.PyObject_GetAttr(m, c, fz)
	a = m.M
	u = kE
	goto cN
cO:
	fD = m.Env.PyErr_Occurred(m)
	a = m.M
	if fD == 0 {
		goto a2
	}
	kH = m.G15
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	kJ = m.Env.PyErr_GivenExceptionMatches(m, fD, kI)
	a = m.M
	if kJ != 0 {
		goto cV
	}
	h = 0
	i = u
	j = aX
	p = aY
	goto b
a2:
	fE = Fn3501(m, cJ)
	a = m.M
	if fE != 0 {
		B = fE
		goto aZ
	}
	h = 0
	i = u
	j = aX
	p = aY
	goto b
cV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a2
cP:
	kN = m.Env.PyObject_GetAttr(m, B, fF)
	a = m.M
	ah = kN
	goto cQ
cR:
	fL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fL {
		goto a3
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fM
	if fM != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
a3:
	fN = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fN {
		goto a4
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fO
	if fO != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
a4:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ai
	if fK == ai {
		goto cW
	}
	fP = 0
	kO = m.G5
	Fn3531(m, c, fP, fP, kO)
	a = m.M
	gz = 217
cX:
	gA = 0
	h = gA
	i = ai
	j = gA
	p = gz
	goto b
a5:
	bJ = 0
	Fn3531(m, c, bJ, bJ, bJ)
	a = m.M
	e = bJ
	f = 223
	goto a
cW:
	kP = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[27])))
	if d == fQ {
		goto cY
	}
	fR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	kQ = m.G26
	if fR != kQ {
		goto cZ
	}
	kR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cK = kR & 1
a6:
	if cK == 0 {
		goto a5
	}
cY:
	fU = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[24])))
	cL = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[28])))
	kV = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	a0 = m.Env.X_PyDict_GetItem_KnownHash(m, kU, cL, kV)
	a = m.M
	if a0 == 0 {
		goto c0
	}
	fV = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fV {
		C = a0
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = fV + 1
	C = a0
a7:
	kZ = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[36])))
	k0 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	fZ = *(*int32)(unsafe.Add(a, uint32(k0)+72))
	if fZ == 0 {
		goto c1
	}
	k1 = m.T0[fZ].(func(*base.Module, int32, int32) int32)(m, C, fY)
	a = m.M
	o = k1
c2:
	az = 220
	if o != 0 {
		goto c3
	}
	h = C
	i = ai
	j = 0
	p = az
	goto b
cZ:
	kS = m.G27
	if fR == kS {
		lU = *(*float64)(unsafe.Add(a, uint32(d)+8))
		cK = base.F64_eq(lU, float64(0))
		goto a6
	}
	fS = 0
	kT = m.Env.PyObject_RichCompare(m, d, fQ, int32(2))
	a = m.M
	fT = Fn3618(m, kT)
	a = m.M
	if fS <= fT {
		cK = fT
		goto a6
	}
	e = fS
	f = 220
	goto a
a8:
	gz = 220
	goto cX
c0:
	fW = m.Env.PyErr_Occurred(m)
	a = m.M
	if fW == 0 {
		goto c4
	}
	kW = m.G15
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	kY = m.Env.PyErr_GivenExceptionMatches(m, fW, kX)
	a = m.M
	if kY == 0 {
		goto a8
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c4:
	fX = Fn3501(m, cL)
	a = m.M
	if fX == 0 {
		goto a8
	}
	C = fX
	goto a7
c1:
	k2 = m.Env.PyObject_GetAttr(m, C, fY)
	a = m.M
	o = k2
	goto c2
c3:
	f0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < f0 {
		goto a9
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = f1
	if f1 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
a9:
	f2 = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[24])))
	cM = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[28])))
	k4 = *(*int32)(unsafe.Add(a, uint32(cM)+12))
	a1 = m.Env.X_PyDict_GetItem_KnownHash(m, k3, cM, k4)
	a = m.M
	if a1 == 0 {
		goto c5
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < f3 {
		D = a1
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = f3 + 1
	D = a1
ba:
	k8 = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[37])))
	k9 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	f7 = *(*int32)(unsafe.Add(a, uint32(k9)+72))
	if f7 == 0 {
		goto c6
	}
	la = m.T0[f7].(func(*base.Module, int32, int32) int32)(m, D, f6)
	a = m.M
	aA = la
c7:
	if aA == 0 {
		h = D
		i = ai
		j = o
		p = az
		goto b
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < f8 {
		goto bb
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = f9
	if f9 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bb:
	lc = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ld = m.G28
	if lc == ld {
		goto c8
	}
	R = 0
	aj = o
	bC = -2147483645
	bD = dt
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aA
	le = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = lf
	ge = 0
	lg = Fn3502(m, aj, bD, bC, ge)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = lg
	if R == ge {
		goto ar
	}
	gf = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gf {
		goto ar
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gg
	if gg != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ar:
	gh = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gh {
		goto bc
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = gi
	if gi != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bc:
	gj = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gj {
		goto bd
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gk
	if gk != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bd:
	E = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if E == 0 {
		bK = az
		goto n
	}
	lh = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[27])))
	if E != gl {
		goto c9
	}
	bF = 1
as:
	gp = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gp {
		goto be
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gq
	if gq != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
be:
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cP
	if bF == cP {
		goto a5
	}
	cQ = 221
	lm = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[25])))
	S = Fn3481(m, ln)
	a = m.M
	if S == 0 {
		e = cP
		f = cQ
		goto a
	}
	lo = *(*int32)(unsafe.Add(a, uint32(S)+4))
	lp = m.G28
	if lo == lp {
		goto da
	}
	ak = S
	a6 = 0
	bG = -2147483647
	bH = bp
at:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a6
	aB = Fn3502(m, ak, bH, bG, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aB
	Fn3459(m, a6)
	a = m.M
	gv = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gv {
		goto bf
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gw
	if gw != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bf:
	if aB == 0 {
		bK = cQ
		goto n
	}
	bI = 0
	Fn3531(m, aB, bI, bI, bI)
	a = m.M
	gx = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gx {
		goto bg
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = gy
	if gy != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	e = bI
	f = cQ
	goto a
c5:
	f4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f4 == 0 {
		goto bh
	}
	k5 = m.G15
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	k7 = m.Env.PyErr_GivenExceptionMatches(m, f4, k6)
	a = m.M
	if k7 != 0 {
		goto db
	}
	h = 0
	i = ai
	j = o
	p = az
	goto b
bh:
	f5 = Fn3501(m, cM)
	a = m.M
	if f5 != 0 {
		D = f5
		goto ba
	}
	h = 0
	i = ai
	j = o
	p = az
	goto b
db:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bh
c6:
	lb = m.Env.PyObject_GetAttr(m, D, f6)
	a = m.M
	aA = lb
	goto c7
c8:
	a2 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ga = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ga {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = ga + 1
dc:
	gb = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gb {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = gb + 1
dd:
	cN = 4
	cO = b + 64
	gc = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gc {
		R = a3
		aj = a2
		bC = cN
		bD = cO
		goto aq
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gd
	if gd != 0 {
		R = a3
		aj = a2
		bC = cN
		bD = cO
		goto aq
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	R = a3
	aj = a2
	bC = cN
	bD = cO
	goto aq
c9:
	gm = *(*int32)(unsafe.Add(a, uint32(E)+4))
	li = m.G26
	if gm == li {
		lj = *(*int32)(unsafe.Add(a, uint32(E)+8))
		bF = lj & 1
		goto as
	}
	lk = m.G27
	if gm == lk {
		lV = *(*float64)(unsafe.Add(a, uint32(E)+8))
		bF = base.F64_eq(lV, float64(0))
		goto as
	}
	bE = 0
	ll = m.Env.PyObject_RichCompare(m, E, gl, int32(2))
	a = m.M
	gn = Fn3618(m, ll)
	a = m.M
	if gn < bE {
		h = bE
		i = bE
		j = bE
		p = az
		goto b
	}
	bF = gn
	goto as
da:
	a4 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	gr = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gr {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = gr + 1
de:
	gs = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < gs {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = gs + 1
df:
	cR = 2
	cS = b + 64
	gt = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gt {
		ak = a4
		a6 = a5
		bG = cR
		bH = cS
		goto at
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gu
	if gu != 0 {
		ak = a4
		a6 = a5
		bG = cR
		bH = cS
		goto at
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	ak = a4
	a6 = a5
	bG = cR
	bH = cS
	goto at
cA:
	cU = *(*int32)(unsafe.Add(a, uint32(F)+4))
	gP = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < gP {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = gP + 1
dg:
	a8 = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if a8 != 0 {
		goto dh
	}
	cV = 0
bi:
	aC = cV
	cW = F
	aD = cU
	goto cB
dh:
	gQ = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gQ {
		cV = a8
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = gQ + 1
	cV = a8
	goto bi
cc:
	g7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < g7 {
		goto bj
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = g8
	if g8 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bj:
	g9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g9
	if n == g9 {
		goto au
	}
	ha = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ha {
		goto au
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = hb
	if hb != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
au:
	if aa == 0 {
		goto av
	}
	hc = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hc {
		goto av
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hd
	if hd != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
av:
	if l == 0 {
		d = aG
		k = g
		goto m
	}
	he = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < he {
		d = aG
		k = g
		goto m
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hf
	if hf != 0 {
		d = aG
		k = g
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	d = aG
	k = g
	goto m
bx:
	lx = *(*int32)(unsafe.Add(a, uint32(am)+4))
	ly = *(*int32)(unsafe.Add(a, uint32(lx)+84))
	if -1 < ly {
		goto p
	}
	if -1 < hz {
		goto p
	}
	lz = *(*int32)(unsafe.Add(a, uint32(am)+84))
	if lz&1073741824 == 0 {
		goto p
	}
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(T)+87)))
	if lA&64 == 0 {
		goto p
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(am)+172))
	if cZ == 0 {
		goto di
	}
	hA = *(*int32)(unsafe.Add(a, uint32(cZ)+8))
	if hA < 1 {
		ao = aH
		goto l
	}
	c0 = cZ + 16
	hB = hA
dj:
	lB = *(*int32)(unsafe.Add(a, uint32(c0)))
	if lB == T {
		goto r
	}
	hC = hB + -1
	if hC == 0 {
		ao = aH
		goto l
	}
	c0 = c0 + 4
	hB = hC
	goto dj
p:
	lD = m.Env.PyErr_GivenExceptionMatches(m, am, T)
	a = m.M
	c2 = lD
	goto az
di:
	c1 = am
dk:
	if c1 == 0 {
		goto dl
	}
	hD = *(*int32)(unsafe.Add(a, uint32(c1)+128))
	if hD != T {
		c1 = hD
		goto dk
	}
	goto r
dl:
	lC = m.G18
	c2 = base.B2i32(T == lC)
	goto az
bz:
	hI = m.Env.PyErr_Occurred(m)
	a = m.M
	if hI == 0 {
		goto dm
	}
	lG = m.G15
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	lI = m.Env.PyErr_GivenExceptionMatches(m, hI, lH)
	a = m.M
	if lI == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dm:
	hJ = Fn3501(m, c3)
	a = m.M
	if hJ == 0 {
		goto e
	}
	G = hJ
	goto aA
bA:
	ba = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(G)+12))
	hK = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < hK {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = hK + 1
dn:
	hL = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < hL {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = hL + 1
do:
	c4 = 2
	c5 = b + 64
	hM = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hM {
		an = ba
		U = bb
		bS = c5
		bT = c4
		goto s
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = hN
	if hN != 0 {
		an = ba
		U = bb
		bS = c5
		bT = c4
		goto s
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	an = ba
	U = bb
	bS = c5
	bT = c4
	goto s
bC:
	c7 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	hY = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < hY {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = hY + 1
dp:
	be = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if be != 0 {
		goto dq
	}
	c8 = 0
bk:
	aJ = c8
	aK = c7
	c9 = H
	goto bD
dq:
	hZ = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < hZ {
		c8 = be
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = hZ + 1
	c8 = be
	goto bk
}
func Fn3660(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cL, iG, b, cM, bM, bN, cN, bO, cO, iH, cP, iI, cQ, iJ, cR, iK int32
	var cS, ba, iL, bP, iM, bQ, cT, bR, cU, iN, cV, iO, cW, bb, iP, iQ int32
	var iR, ay, iS, cX, u, cY, aO, iT, bS, T, iU, cZ, bT, c0, bU, c1 int32
	var iV, U, h, i, c2, c3, iW, bV, iX, aP, c4, c5, iY, iZ, i0, c6 int32
	var bW, V, i1, c7, i2, c8, i3, i4, v, c9, da, i5, i6, bc, bd, db int32
	var dc, dd, de, az, aA, df, dg, i7, L, dh, di, dj, dk, dl, dm, dn int32
	var do, aB, d, dp, dq, dr, ds, dt, du, dv, dw, i8, i9, dx, dy, dz int32
	var dA, dB, o, dC, be, dD, dE, dF, bf, dG, dH, dI, dJ, dK, dL, dM int32
	var ja, bg, W, N, jb, dN, jc, jd, je, jf, jg, bX, dO, dP, bY, jh int32
	var dQ, bZ, dR, ji, jj, b0, dS, e, dT, jk, dU, jl, dV, jm, jn, l int32
	var X, dW, jo, b1, jp, aQ, dX, dY, jq, jr, js, dZ, z, jt, d0, ju int32
	var d1, jv, jw, Y, d2, d3, b2, d4, d5, d6, d7, jx, b3, jy, aR, d8 int32
	var d9, jz, jA, jB, ea, A, jC, eb, jD, ec, jE, jF, Z, ed, ee, b4 int32
	var ef, eg, eh, ei, jG, b5, jH, aS, ej, ek, jI, jJ, jK, el, B, jL int32
	var em, jM, en, jN, jO, aa, eo, ep, eq, er, es, et, eu, ev, b6, jP int32
	var jQ, jR, b7, ew, ex, jS, ey, jT, b8, ez, eA, b9, eB, eC, eD, ca int32
	var eE, eF, eG, eH, bh, eI, eJ, eK, eL, jU, eM, jV, eN, eO, bi, eP int32
	var eQ, jW, eR, eS, eT, ab, ac, ad, bj, ae, jX, eU, eV, jY, jZ, j0 int32
	var j1, j2, j3, aC, af, eW, bk, eX, eY, eZ, e0, e1, e2, e3, ag, e4 int32
	var cb, cc, bl, e5, C, w, O, ah, j4, j5, e6, j6, cd, e7, ce, e8 int32
	var e9, cf, bm, cg, fa, j7, j8, j9, fb, fc, fd, fe, ff, P, fg, fh int32
	var fi, aT, ka, ch, ai, kb, fj, ci, fk, cj, fl, kc, aj, n, j, fm int32
	var fn, kd, ck, ke, aU, fo, fp, kf, kg, kh, cl, ak, ki, fq, kj, fr int32
	var kk, kl, D, fs, ft, km, kn, bn, cm, fu, fv, fw, fx, fy, aD, fz int32
	var fA, ko, aV, fB, kp, bo, fC, fD, cn, fE, fF, fG, fH, E, fI, fJ int32
	var fK, fL, fM, kq, co, kr, aW, fN, fO, ks, kt, ku, cp, al, kv, fP int32
	var kw, fQ, kx, ky, x, fR, fS, kz, kA, bp, cq, fT, fU, fV, fW, aX int32
	var am, fX, fY, kB, Q, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, aY int32
	var aZ, a0, f9, ga, cr, gb, gc, gd, ge, gf, gg, gh, gi, gj, aE, aF int32
	var bq, gk, gl, F, aG, gm, br, gn, gp, gq, bs, gr, gs, gt, gu, kC int32
	var an, R, kD, gv, kE, kF, kG, kH, kI, cs, gw, gx, ct, kJ, gy, cu int32
	var gz, kK, kL, cv, gA, f, gB, kM, gC, kN, gD, kO, kP, c, g, gE int32
	var gF, kQ, cw, kR, a1, gG, gH, kS, kT, kU, gI, G, kV, gJ, kW, gK int32
	var kX, kY, ao, gL, gM, cx, gN, gO, gP, gQ, kZ, cy, k0, a2, gR, gS int32
	var k1, k2, k3, gT, H, k4, gU, k5, gV, k6, k7, ap, gW, gX, cz, gY int32
	var gZ, g0, g1, k8, cA, k9, a3, g2, g3, la, lb, lc, g4, I, ld, g5 int32
	var le, g6, lf, lg, aq, g7, g8, cB, g9, ha, hb, hc, lh, cC, li, a4 int32
	var hd, he, lj, lk, ll, hf, J, lm, hg, ln, hh, lo, lp, ar, hi, hj int32
	var cD, hk, hl, hm, hn, lq, cE, lr, a5, ho, hp, ls, lt, lu, hq, K int32
	var lv, hr, lw, hs, lx, ly, as, ht, hu, hv, hw, hx, hy, hz, hA, lz int32
	var lA, lB, a6, hB, hC, hD, hE, bt, hF, hG, hH, hI, hJ, bu, hK, hL int32
	var hM, bv, hN, hO, hP, hQ, hR, hS, hT, hU, a7, cF, lC, at, bw, bx int32
	var by, p, q, r, s, bz, aH, hV, hW, lD, lE, lF, lG, lH, lI, aI int32
	var S, hX, bA, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, cG, cH int32
	var cI, cJ, cK, au, t, av, aw, ax, bB, h9, ia, bC, ib, ic, bD, id int32
	var ie, bE, ig, ih, ii, aJ, aK, aL, aM, aN, ij, ik, il, im, in, io int32
	var ip, iq, ir, y, k, bF, is, it, bG, iu, iv, bH, iw, ix, iy, bI int32
	var lJ, lK, lL, bJ, iz, iA, bK, iB, iC, bL, iD, iE, iF, a8, a9 int32
	var lM, lN int64
	_, _ = iR, lL
	cL = 0
	iG = m.G0
	b = iG - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	cM = m.G1
	lM = *(*int64)(unsafe.Add(a, uint32(cM)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(cM)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = lN
	if l3 == cL {
		goto an
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bM < 0 {
		goto u
	}
	if bM == 0 {
		goto an
	}
	switch l2 {
	case 0:
		goto ao
	case 1:
		goto ap
	case 2:
		goto bq
	default:
	}
br:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	bb = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bb + 18645
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bb + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bb + 18628
	iP = m.G13
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	iR = m.Env.PyErr_Format(m, iQ, bb+88888, b)
	a = m.M
j:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bK == 0 {
		goto v
	}
	iB = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < iB {
		goto v
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = iC
	if iC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
v:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bL == 0 {
		goto w
	}
	iD = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < iD {
		goto w
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = iE
	if iE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
w:
	iF = m.G1
	Fn3477(m, iF+18638, 382, iF+1979)
	a = m.M
	a8 = 0
	a9 = b
k:
	m.G0 = a9 + 144
	return a8
u:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bJ == 0 {
		goto j
	}
	iz = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < iz {
		goto j
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = iA
	if iA != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
	goto j
aq:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = iy
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	bI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bI + 18645
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bI + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bI + 18628
	lJ = m.G13
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	lL = m.Env.PyErr_Format(m, lK, bI+88888, b+32)
	a = m.M
	goto u
l:
	iS = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cX = *(*int32)(unsafe.Add(a, uint32(b)+64))
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u
	cY = b + 80 | 4
	aO = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	iT = *(*int32)(unsafe.Add(a, uint32(aO)+92))
	bS = iT
bs:
	T = *(*int32)(unsafe.Add(a, uint32(bS)))
	if T == 0 {
		goto bt
	}
	iU = m.G5
	if T != iU {
		goto bu
	}
bt:
	cZ = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	if cZ != 0 {
		bS = cZ
		goto bs
	}
	bT = 0
	U = bT
	h = bT
	i = bT
bv:
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c2
	c3 = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[24])))
	bV = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[28])))
	iX = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, iW, bV, iX)
	a = m.M
	if aP == c2 {
		goto bw
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < c4 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = c4 + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aP
	V = aP
by:
	i1 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[43])))
	i2 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(i2)+72))
	if c8 == 0 {
		goto bz
	}
	i3 = m.T0[c8].(func(*base.Module, int32, int32) int32)(m, V, c7)
	a = m.M
	v = i3
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = v
	if v != 0 {
		goto bB
	}
	o = 0
b:
	dC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dC
	be = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if be == dC {
		goto x
	}
	dD = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < dD {
		goto x
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = dE
	if dE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
x:
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dF
	bf = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bf == dF {
		goto y
	}
	dG = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < dG {
		goto y
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = dH
	if dH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
y:
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dI
	if o == dI {
		goto z
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dJ {
		goto z
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dK
	if dK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
z:
	dL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(aO)+88))
	ja = m.G54
	bg = 392
	if dM == dL {
		af = bg
		goto m
	}
	W = *(*int32)(unsafe.Add(a, uint32(dM)+4))
	N = *(*int32)(unsafe.Add(a, uint32(ja)))
	if W == N {
		goto A
	}
	jb = *(*int32)(unsafe.Add(a, uint32(N)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(jb)+84))
	if dN&67108864 == 0 {
		goto bC
	}
	jc = Fn3499(m, W, N)
	a = m.M
	b0 = jc
ar:
	if b0 == 0 {
		af = bg
		goto m
	}
A:
	dS = m.G1
	Fn3477(m, dS+18638, 392, dS+1979)
	a = m.M
	Fn3478(m, aO, b+140, b+128, b+132)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+128))
	dT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dT {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dT + 1
bD:
	jk = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[34])))
	jl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(jl)+72))
	if dV == 0 {
		goto bE
	}
	jm = m.T0[dV].(func(*base.Module, int32, int32) int32)(m, e, dU)
	a = m.M
	l = jm
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l
	X = 394
	if l == 0 {
		goto c
	}
	dW = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[24])))
	b1 = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[34])))
	jp = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	aQ = m.Env.X_PyDict_GetItem_KnownHash(m, jo, b1, jp)
	a = m.M
	if aQ == 0 {
		goto bG
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dX {
		z = aQ
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dX + 1
	z = aQ
as:
	jt = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[44])))
	ju = *(*int32)(unsafe.Add(a, uint32(z)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(ju)+72))
	if d1 == 0 {
		goto bH
	}
	jv = m.T0[d1].(func(*base.Module, int32, int32) int32)(m, z, d0)
	a = m.M
	Y = jv
bI:
	if Y != 0 {
		goto bJ
	}
	ab = 0
	ac = z
	ad = X
e:
	bj = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ae
	Fn3459(m, ac)
	a = m.M
	Fn3459(m, ab)
	a = m.M
	jX = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn3459(m, jX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ae
	Fn3626(m, bj, b+112, b+108, b+104)
	a = m.M
	Fn3478(m, bj, b+124, b+120, b+116)
	a = m.M
	eU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eU {
		goto at
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eV
	if eV != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
at:
	jY = *(*int32)(unsafe.Add(a, uint32(b)+112))
	jZ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	j0 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn3479(m, bj, jY, jZ, j0)
	a = m.M
	j1 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	j3 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn3522(m, bj, j1, j2, j3)
	a = m.M
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aC
	af = ad
m:
	eW = *(*int32)(unsafe.Add(a, uint32(aO)+92))
	bk = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = U
	if bk == 0 {
		goto B
	}
	eX = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < eX {
		goto B
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = eY
	if eY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
B:
	if h == 0 {
		goto C
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eZ {
		goto C
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = e0
	if e0 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
C:
	e1 = 0
	if i == e1 {
		goto au
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < e2 {
		goto au
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = e3
	ag = 0
	if e3 == ag {
		h4 = ag
		h5 = i
		h6 = ag
		h7 = ag
		h8 = af
		goto av
	}
	au = ag
	t = b
	av = ag
	aw = ag
	ax = af
f:
	bB = *(*int32)(unsafe.Add(a, uint32(t)+140))
	if bB == 0 {
		goto D
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < h9 {
		goto D
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = ia
	if ia != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
D:
	bC = *(*int32)(unsafe.Add(a, uint32(t)+136))
	if bC == 0 {
		goto E
	}
	ib = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < ib {
		goto E
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = ic
	if ic != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
E:
	bD = *(*int32)(unsafe.Add(a, uint32(t)+132))
	if bD == 0 {
		goto F
	}
	id = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < id {
		goto F
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = ie
	if ie != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
F:
	bE = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if bE == 0 {
		goto G
	}
	ig = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < ig {
		goto G
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = ih
	if ih != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
G:
	ii = m.G1
	Fn3477(m, ii+18638, ax, ii+1979)
	a = m.M
	aJ = 0
	aK = au
	aL = t
	aM = av
	aN = aw
aw:
	if aN == 0 {
		goto H
	}
	ij = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ij {
		goto H
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ik
	if ik != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
H:
	if aK == 0 {
		goto I
	}
	il = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < il {
		goto I
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = im
	if im != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
I:
	if aM == 0 {
		y = aJ
		k = aL
		goto g
	}
	in = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < in {
		y = aJ
		k = aL
		goto g
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = io
	if io != 0 {
		y = aJ
		k = aL
		goto g
	}
	ip = aJ
	iq = aL
	ir = aM
bK:
	m.Env.X_Py_Dealloc(m, ir)
	a = m.M
	y = ip
	k = iq
g:
	bF = *(*int32)(unsafe.Add(a, uint32(k)+64))
	if bF == 0 {
		goto J
	}
	is = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < is {
		goto J
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = it
	if it != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
J:
	bG = *(*int32)(unsafe.Add(a, uint32(k)+68))
	if bG == 0 {
		goto K
	}
	iu = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < iu {
		goto K
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = iv
	if iv != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
K:
	bH = *(*int32)(unsafe.Add(a, uint32(k)+72))
	if bH == 0 {
		a8 = y
		a9 = k
		goto k
	}
	iw = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < iw {
		a8 = y
		a9 = k
		goto k
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = ix
	if ix != 0 {
		a8 = y
		a9 = k
		goto k
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
	a8 = y
	a9 = k
	goto k
an:
	if l2 != 2 {
		goto br
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	cT = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < cT {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = cT + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < cU {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = cU + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bR
	iN = m.G11
	cV = *(*int32)(unsafe.Add(a, uint32(iN)))
	if 1073741823 < cV {
		goto bN
	}
	iO = m.G11
	*(*int32)(unsafe.Add(a, uint32(iO))) = cV + 1
bN:
	cW = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cW
	ay = cW
	goto l
ao:
	iH = m.G1
	cP = 0
	iI = Fn3620(m, l3, l1+l2<<2, b+80, b+64, l2, bM, iH+18645, cP)
	a = m.M
	if iI < cP {
		goto u
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cQ != 0 {
		ba = cQ
		goto bO
	}
	iJ = m.G11
	cR = *(*int32)(unsafe.Add(a, uint32(iJ)))
	if 1073741823 < cR {
		goto bP
	}
	iK = m.G11
	*(*int32)(unsafe.Add(a, uint32(iK))) = cR + 1
bP:
	cS = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cS
	ba = cS
bO:
	if 1 < uint32(l2) {
		ay = ba
		goto l
	}
	iL = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if iL == 0 {
		iy = l2
		goto aq
	}
	bP = l2 + 1
	if bP == 2 {
		ay = ba
		goto l
	}
	iM = *(*int32)(unsafe.Add(a, uint32(b+64+bP<<2)))
	if iM == 0 {
		iy = bP
		goto aq
	}
	ay = ba
	goto l
ap:
	bO = *(*int32)(unsafe.Add(a, uint32(l1)))
	cO = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < cO {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = cO + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bO
	goto ao
bq:
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < cN {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = cN + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bN
	goto ap
bu:
	c0 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c0 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = c0 + 1
bS:
	bU = *(*int32)(unsafe.Add(a, uint32(T)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < c1 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = c1 + 1
bT:
	iV = m.Env.PyException_GetTraceback(m, T)
	a = m.M
	U = T
	h = bU
	i = iV
	goto bv
L:
	au = cH
	t = cG
	av = cI
	aw = cJ
	ax = cK
	goto f
av:
	m.Env.X_Py_Dealloc(m, h5)
	a = m.M
	cG = b
	cH = h4
	cI = h6
	cJ = h7
	cK = h8
	goto L
M:
	e5 = 0
	C = cb
	w = e5
	O = e5
	ah = cc
bU:
	if bl != 0 {
		goto bV
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	j5 = m.G20
	e6 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if j4 != j5 {
		goto bW
	}
	if e6 <= ah {
		goto n
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(j6+ah<<2)))
	e7 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if e7 < 1073741824 {
		e9 = e7
		cf = cd
		goto ax
	}
	bm = cd
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bm
	P = bm
	fg = ah + 1
bX:
	if O == 0 {
		goto N
	}
	fh = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fh {
		goto N
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fi
	if fi != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	aT = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ka = *(*int32)(unsafe.Add(a, uint32(aT)+92))
	ch = ka
bY:
	ai = *(*int32)(unsafe.Add(a, uint32(ch)))
	if ai == 0 {
		goto bZ
	}
	kb = m.G5
	if ai != kb {
		goto b0
	}
bZ:
	fj = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	if fj != 0 {
		ch = fj
		goto bY
	}
	ci = 0
	aj = ci
	n = ci
	j = ci
b1:
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fm
	fn = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[24])))
	ck = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[28])))
	ke = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	aU = m.Env.X_PyDict_GetItem_KnownHash(m, kd, ck, ke)
	a = m.M
	if aU == fm {
		goto b2
	}
	fo = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fo {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = fo + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aU
	ak = aU
b4:
	ki = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[45])))
	kj = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(kj)+72))
	if fr == 0 {
		goto b5
	}
	kk = m.T0[fr].(func(*base.Module, int32, int32) int32)(m, ak, fq)
	a = m.M
	D = kk
b6:
	if D == 0 {
		goto O
	}
	fs = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fs {
		goto az
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ft
	if ft != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
az:
	km = *(*int32)(unsafe.Add(a, uint32(D)+4))
	kn = m.G28
	if km == kn {
		goto b7
	}
	fy = 0
	aD = D
	fz = cY
	fA = -2147483646
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cX
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fy
	ko = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aV
	if aV == 0 {
		fI = aD
		goto b9
	}
	fB = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fB {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = fB + 1
ca:
	kp = m.Env.PyObject_Vectorcall(m, aD, fz, fA, aV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = kp
	bo = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bo == 0 {
		goto P
	}
	fC = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fC {
		goto P
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = fD
	if fD != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	cn = *(*int32)(unsafe.Add(a, uint32(b)+136))
	fE = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < fE {
		goto aA
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = fF
	if fF != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	fG = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fG {
		goto aB
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = fH
	if fH != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aB:
	E = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if E != 0 {
		goto cb
	}
	fI = 0
b9:
	aY = fI
	aZ = w
	a0 = 399
cc:
	if aY == 0 {
		aE = aZ
		aF = a0
		goto h
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < f9 {
		aE = aZ
		aF = a0
		goto h
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = ga
	if ga != 0 {
		aE = aZ
		aF = a0
		goto h
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	aE = aZ
	aF = a0
h:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bq == 0 {
		goto Q
	}
	gk = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gk {
		goto Q
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gl
	if gl != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
Q:
	F = aE
	aG = aF
cd:
	gm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = gm
	br = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if br == gm {
		goto R
	}
	gn = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < gn {
		goto R
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = gp
	if gp != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
R:
	gq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = gq
	bs = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bs == gq {
		goto S
	}
	gr = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gr {
		goto S
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = gs
	if gs != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
S:
	gt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(aT)+88))
	kC = m.G54
	if gu == gt {
		S = aG
		goto o
	}
	an = *(*int32)(unsafe.Add(a, uint32(gu)+4))
	R = *(*int32)(unsafe.Add(a, uint32(kC)))
	if an == R {
		goto T
	}
	kD = *(*int32)(unsafe.Add(a, uint32(R)+4))
	gv = *(*int32)(unsafe.Add(a, uint32(kD)+84))
	if gv&67108864 == 0 {
		goto ce
	}
	kE = Fn3499(m, an, R)
	a = m.M
	cv = kE
aC:
	if cv == 0 {
		S = aG
		goto o
	}
T:
	gA = m.G1
	Fn3477(m, gA+18638, aG, gA+1979)
	a = m.M
	Fn3478(m, aT, b+128, b+140, b+136)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+140))
	gB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gB {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = gB + 1
cf:
	kM = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[34])))
	kN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gD = *(*int32)(unsafe.Add(a, uint32(kN)+72))
	if gD == 0 {
		goto cg
	}
	kO = m.T0[gD].(func(*base.Module, int32, int32) int32)(m, f, gC)
	a = m.M
	c = kO
ch:
	g = 402
	if c != 0 {
		goto ci
	}
	gE = 0
	bw = gE
	bx = gE
	by = g
U:
	p = bw
	q = 0
	r = bx
	s = by
a:
	bz = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aH
	Fn3459(m, q)
	a = m.M
	Fn3459(m, r)
	a = m.M
	Fn3459(m, p)
	a = m.M
	Fn3626(m, bz, b+116, b+120, b+124)
	a = m.M
	Fn3478(m, bz, b+104, b+108, b+112)
	a = m.M
	hV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hV {
		goto aD
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = hW
	if hW != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aD:
	lD = *(*int32)(unsafe.Add(a, uint32(b)+116))
	lE = *(*int32)(unsafe.Add(a, uint32(b)+120))
	lF = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn3479(m, bz, lD, lE, lF)
	a = m.M
	lG = *(*int32)(unsafe.Add(a, uint32(b)+104))
	lH = *(*int32)(unsafe.Add(a, uint32(b)+108))
	lI = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn3522(m, bz, lG, lH, lI)
	a = m.M
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aI
	S = s
o:
	hX = *(*int32)(unsafe.Add(a, uint32(aT)+92))
	bA = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = aj
	if bA == 0 {
		goto V
	}
	hY = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hY {
		goto V
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = hZ
	if hZ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
V:
	if j == 0 {
		goto W
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < h0 {
		goto W
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = h1
	if h1 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
W:
	if n == 0 {
		cG = b
		cH = P
		cI = F
		cJ = d
		cK = S
		goto L
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < h2 {
		cG = b
		cH = P
		cI = F
		cJ = d
		cK = S
		goto L
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = h3
	if h3 != 0 {
		au = P
		t = b
		av = F
		aw = d
		ax = S
		goto f
	}
	h4 = P
	h5 = n
	h6 = F
	h7 = d
	h8 = S
	goto av
aE:
	ab = eS
	ac = 0
	ad = eT
	goto e
c:
	eS = 0
	eT = X
	goto aE
cj:
	bi = m.Env.PyObject_GetIter(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bi
	eP = 0
	eQ = 397
	if bi != 0 {
		goto ck
	}
	au = 0
	t = b
	av = eP
	aw = d
	ax = eQ
	goto f
bw:
	c5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c5 == 0 {
		goto aF
	}
	iY = m.G15
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	i0 = m.Env.PyErr_GivenExceptionMatches(m, c5, iZ)
	a = m.M
	if i0 != 0 {
		goto cl
	}
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c6
	o = c6
	goto b
aF:
	bW = Fn3501(m, bV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bW
	if bW != 0 {
		V = bW
		goto by
	}
	o = 0
	goto b
cl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aF
bz:
	i4 = m.Env.PyObject_GetAttr(m, V, c7)
	a = m.M
	v = i4
	goto bA
bB:
	c9 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < c9 {
		goto aG
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = da
	if da != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aG:
	i5 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	i6 = m.G28
	if i5 == i6 {
		goto cm
	}
	az = v
	aA = 0
	df = b + 84
	dg = -2147483647
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cX
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aA
	i7 = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = L
	if L == 0 {
		o = az
		goto b
	}
	dh = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dh {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = dh + 1
co:
	di = m.Env.PyObject_Vectorcall(m, az, df, dg, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = di
	if aA == 0 {
		goto X
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dj {
		goto X
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dk
	if dk != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	dl = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dl {
		goto aH
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dm
	if dm != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	dn = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dn {
		goto aI
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = do
	if do != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aI:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aB
	d = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if di == aB {
		goto cp
	}
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dp
	if h == dp {
		goto Y
	}
	dq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dq {
		goto Y
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dr
	if dr != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Y:
	if U == 0 {
		goto Z
	}
	ds = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ds {
		goto Z
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dt
	if dt != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
Z:
	if i == 0 {
		goto aa
	}
	du = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < du {
		goto aa
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dv
	if dv != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aa:
	dw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i8 = m.G20
	if dw == i8 {
		goto cq
	}
	i9 = m.G21
	if dw != i9 {
		goto cj
	}
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d
	dx = 0
	dy = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dy {
		cb = d
		cc = dx
		bl = dx
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dy + 1
	dz = 0
	cb = d
	cc = dz
	bl = dz
	goto M
cm:
	bc = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(v)+8))
	db = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < db {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = db + 1
cr:
	dc = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < dc {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = dc + 1
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bd
	dd = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dd {
		goto aJ
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = de
	if de != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aJ:
	az = bd
	aA = bc
	df = b + 80
	dg = 2
	goto cn
cp:
	if d == 0 {
		o = aB
		goto b
	}
	dA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dA {
		o = aB
		goto b
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dB
	if dB != 0 {
		o = aB
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	o = aB
	goto b
bC:
	jd = *(*int32)(unsafe.Add(a, uint32(W)+4))
	je = *(*int32)(unsafe.Add(a, uint32(jd)+84))
	if -1 < je {
		goto p
	}
	if -1 < dN {
		goto p
	}
	jf = *(*int32)(unsafe.Add(a, uint32(W)+84))
	if jf&1073741824 == 0 {
		goto p
	}
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(N)+87)))
	if jg&64 == 0 {
		goto p
	}
	bX = *(*int32)(unsafe.Add(a, uint32(W)+172))
	if bX == 0 {
		goto ct
	}
	dO = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	if dO < 1 {
		af = bg
		goto m
	}
	dP = dO
	bY = bX + 16
cu:
	jh = *(*int32)(unsafe.Add(a, uint32(bY)))
	if jh == N {
		goto A
	}
	dQ = dP + -1
	if dQ == 0 {
		af = bg
		goto m
	}
	dP = dQ
	bY = bY + 4
	goto cu
p:
	jj = m.Env.PyErr_GivenExceptionMatches(m, W, N)
	a = m.M
	b0 = jj
	goto ar
ct:
	bZ = W
cv:
	if bZ == 0 {
		goto cw
	}
	dR = *(*int32)(unsafe.Add(a, uint32(bZ)+128))
	if dR != N {
		bZ = dR
		goto cv
	}
	goto A
cw:
	ji = m.G18
	b0 = base.B2i32(N == ji)
	goto ar
bE:
	jn = m.Env.PyObject_GetAttr(m, e, dU)
	a = m.M
	l = jn
	goto bF
bG:
	dY = m.Env.PyErr_Occurred(m)
	a = m.M
	if dY == 0 {
		goto cx
	}
	jq = m.G15
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	js = m.Env.PyErr_GivenExceptionMatches(m, dY, jr)
	a = m.M
	if js == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cx:
	dZ = Fn3501(m, b1)
	a = m.M
	if dZ == 0 {
		goto c
	}
	z = dZ
	goto as
bH:
	jw = m.Env.PyObject_GetAttr(m, z, d0)
	a = m.M
	Y = jw
	goto bI
bJ:
	d2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d2 {
		goto aK
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = d3
	if d3 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aK:
	b2 = 0
	d4 = Fn3661(m, l, Y)
	a = m.M
	if d4 < b2 {
		ab = Y
		ac = b2
		ad = X
		goto e
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < d5 {
		goto aL
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = d6
	if d6 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aL:
	if d4 == 0 {
		goto aM
	}
	d7 = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[24])))
	b3 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[34])))
	jy = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, jx, b3, jy)
	a = m.M
	if aR == 0 {
		goto cy
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < d8 {
		A = aR
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = d8 + 1
	A = aR
aN:
	jC = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[47])))
	jD = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(jD)+72))
	if ec == 0 {
		goto cz
	}
	jE = m.T0[ec].(func(*base.Module, int32, int32) int32)(m, A, eb)
	a = m.M
	Z = jE
cA:
	if Z == 0 {
		ab = A
		ac = b2
		ad = X
		goto e
	}
	ed = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ed {
		goto aO
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ee
	if ee != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aO:
	b4 = 0
	ef = Fn3661(m, l, Z)
	a = m.M
	if b4 <= ef {
		goto cB
	}
	ab = b4
	ac = Z
	ad = X
	goto e
q:
	jS = m.G5
	ey = *(*int32)(unsafe.Add(a, uint32(jS)))
	if 1073741823 < ey {
		goto cC
	}
	jT = m.G5
	*(*int32)(unsafe.Add(a, uint32(jT))) = ey + 1
cC:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ez = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < ez {
		goto aP
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = eA
	if eA != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
aP:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	eB = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < eB {
		goto aQ
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = eC
	if eC != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
aQ:
	eD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eD {
		goto ab
	}
	ca = eD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ca
	if ca != 0 {
		eF = ca
		goto cD
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	eE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eE {
		goto ab
	}
	eF = eE
cD:
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eG
	if eG != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ab:
	eH = *(*int32)(unsafe.Add(a, uint32(aO)+92))
	bh = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = U
	if bh == 0 {
		goto ac
	}
	eI = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < eI {
		goto ac
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = eJ
	if eJ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
ac:
	if h == 0 {
		goto ad
	}
	eK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eK {
		goto ad
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eL
	if eL != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ad:
	jU = m.G5
	if i == 0 {
		y = jU
		k = b
		goto g
	}
	eM = *(*int32)(unsafe.Add(a, uint32(i)))
	jV = m.G5
	if 1073741823 < eM {
		y = jV
		k = b
		goto g
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eN
	eO = m.G5
	if eN == 0 {
		ip = eO
		iq = b
		ir = i
		goto bK
	}
	y = eO
	k = b
	goto g
aM:
	ew = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ew {
		goto q
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ex
	if ex != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto q
cy:
	d9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d9 == 0 {
		goto cE
	}
	jz = m.G15
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	jB = m.Env.PyErr_GivenExceptionMatches(m, d9, jA)
	a = m.M
	if jB == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cE:
	ea = Fn3501(m, b3)
	a = m.M
	if ea == 0 {
		goto c
	}
	A = ea
	goto aN
cz:
	jF = m.Env.PyObject_GetAttr(m, A, eb)
	a = m.M
	Z = jF
	goto cA
cB:
	eg = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eg {
		goto aR
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eh
	if eh != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aR:
	if ef == 0 {
		goto aM
	}
	ei = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[24])))
	b5 = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[34])))
	jH = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	aS = m.Env.X_PyDict_GetItem_KnownHash(m, jG, b5, jH)
	a = m.M
	if aS == 0 {
		goto cF
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ej {
		B = aS
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = ej + 1
	B = aS
aS:
	jL = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[48])))
	jM = *(*int32)(unsafe.Add(a, uint32(B)+4))
	en = *(*int32)(unsafe.Add(a, uint32(jM)+72))
	if en == 0 {
		goto cG
	}
	jN = m.T0[en].(func(*base.Module, int32, int32) int32)(m, B, em)
	a = m.M
	aa = jN
cH:
	if aa == 0 {
		ab = b4
		ac = B
		ad = X
		goto e
	}
	eo = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eo {
		goto aT
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ep
	if ep != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aT:
	eq = 0
	er = Fn3661(m, l, aa)
	a = m.M
	if eq <= er {
		goto cI
	}
	ab = aa
	ac = eq
	ad = X
	goto e
cF:
	ek = m.Env.PyErr_Occurred(m)
	a = m.M
	if ek == 0 {
		goto cJ
	}
	jI = m.G15
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	jK = m.Env.PyErr_GivenExceptionMatches(m, ek, jJ)
	a = m.M
	if jK == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cJ:
	el = Fn3501(m, b5)
	a = m.M
	if el == 0 {
		goto c
	}
	B = el
	goto aS
cG:
	jO = m.Env.PyObject_GetAttr(m, B, em)
	a = m.M
	aa = jO
	goto cH
cI:
	es = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < es {
		goto aU
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = et
	if et != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aU:
	eu = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eu {
		goto aV
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ev
	if ev != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aV:
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b6
	if er == b6 {
		goto q
	}
	jP = m.Env.PyThreadState_Get(m)
	a = m.M
	jQ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	jR = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn3522(m, jP, jQ, e, jR)
	a = m.M
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b7
	eS = b6
	eT = 395
	goto aE
ck:
	jW = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(jW)+112))
	if eR != 0 {
		cb = bi
		cc = -1
		bl = eR
		goto M
	}
	au = 0
	t = b
	av = eP
	aw = d
	ax = eQ
	goto f
au:
	e4 = 0
	au = e4
	t = b
	av = e4
	aw = e1
	ax = af
	goto f
d:
	bw = 0
	bx = c
	by = at
	goto U
aW:
	at = 403
	goto d
cK:
	bw = 0
	bx = c
	by = 403
	goto U
n:
	fb = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fb {
		goto aX
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fc
	if fc != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	fd = m.G5
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < fe {
		aJ = fd
		aK = O
		aL = b
		aM = w
		aN = d
		goto aw
	}
	ff = m.G5
	*(*int32)(unsafe.Add(a, uint32(ff))) = fe + 1
	aJ = ff
	aK = O
	aL = b
	aM = w
	aN = d
	goto aw
bV:
	cg = m.T0[bl].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cg
	if cg != 0 {
		P = cg
		fg = ah
		goto bX
	}
	fa = m.Env.PyErr_Occurred(m)
	a = m.M
	if fa == 0 {
		goto n
	}
	j7 = m.G37
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	j9 = Fn3521(m, fa, j8)
	a = m.M
	if j9 != 0 {
		goto cL
	}
	au = O
	t = b
	av = w
	aw = d
	ax = 397
	goto f
ax:
	*(*int32)(unsafe.Add(a, uint32(cf))) = e9 + 1
	bm = cf
	goto ay
bW:
	if e6 <= ah {
		goto n
	}
	ce = *(*int32)(unsafe.Add(a, uint32(C+ah<<2+16)))
	e8 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < e8 {
		bm = ce
		goto ay
	}
	e9 = e8
	cf = ce
	goto ax
cL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
b0:
	fk = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fk {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = fk + 1
cM:
	cj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < fl {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = fl + 1
cN:
	kc = m.Env.PyException_GetTraceback(m, ai)
	a = m.M
	aj = ai
	n = kc
	j = cj
	goto b1
aY:
	goto cK
ae:
	lC = *(*int32)(unsafe.Add(a, uint32(b)+132))
	C = lC
	w = cF
	O = P
	ah = fg
	goto bU
i:
	cF = a7
	goto ae
aZ:
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	a7 = hU
	goto i
O:
	aE = w
	aF = 399
	goto h
b2:
	fp = m.Env.PyErr_Occurred(m)
	a = m.M
	if fp == 0 {
		goto a0
	}
	kf = m.G15
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	kh = m.Env.PyErr_GivenExceptionMatches(m, fp, kg)
	a = m.M
	if kh != 0 {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	goto O
a0:
	cl = Fn3501(m, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cl
	if cl == 0 {
		goto O
	}
	ak = cl
	goto b4
cO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a0
b5:
	kl = m.Env.PyObject_GetAttr(m, ak, fq)
	a = m.M
	D = kl
	goto b6
b7:
	bn = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bn
	cm = *(*int32)(unsafe.Add(a, uint32(D)+8))
	fu = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fu {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = fu + 1
cP:
	fv = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < fv {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = fv + 1
cQ:
	fw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fw {
		goto a1
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fx
	if fx != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
a1:
	fy = bn
	aD = cm
	fz = b + 80
	fA = 3
	goto b8
cR:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+128))
	gb = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < gb {
		goto a2
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = gc
	if gc != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
a2:
	gd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = gd
	if j == gd {
		goto af
	}
	ge = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ge {
		goto af
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gf
	if gf != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
af:
	if aj == 0 {
		goto ag
	}
	gg = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gg {
		goto ag
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gh
	if gh != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ag:
	if n == 0 {
		a7 = E
		goto i
	}
	gi = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gi {
		a7 = E
		goto i
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gj
	if gj == 0 {
		hU = E
		goto aZ
	}
	cF = E
	goto ae
cb:
	if w == 0 {
		goto ah
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fJ {
		goto ah
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fK
	if fK != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ah:
	fL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = fL
	fM = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[24])))
	co = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[28])))
	kr = *(*int32)(unsafe.Add(a, uint32(co)+12))
	aW = m.Env.X_PyDict_GetItem_KnownHash(m, kq, co, kr)
	a = m.M
	if aW == fL {
		goto cS
	}
	fN = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fN {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = fN + 1
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aW
	al = aW
cU:
	kv = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[49])))
	kw = *(*int32)(unsafe.Add(a, uint32(al)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(kw)+72))
	if fQ == 0 {
		goto cV
	}
	kx = m.T0[fQ].(func(*base.Module, int32, int32) int32)(m, al, fP)
	a = m.M
	x = kx
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = x
	if x != 0 {
		goto cX
	}
	F = E
	aG = 400
	goto cd
cS:
	fO = m.Env.PyErr_Occurred(m)
	a = m.M
	if fO == 0 {
		goto a3
	}
	ks = m.G15
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	ku = m.Env.PyErr_GivenExceptionMatches(m, fO, kt)
	a = m.M
	if ku != 0 {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
cZ:
	aE = E
	aF = 400
	goto h
a3:
	cp = Fn3501(m, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cp
	if cp != 0 {
		al = cp
		goto cU
	}
	goto cZ
cY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a3
cV:
	ky = m.Env.PyObject_GetAttr(m, al, fP)
	a = m.M
	x = ky
	goto cW
cX:
	fR = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fR {
		goto a4
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fS
	if fS != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
a4:
	kz = *(*int32)(unsafe.Add(a, uint32(x)+4))
	kA = m.G28
	if kz == kA {
		goto c0
	}
	aX = x
	am = 0
	fX = -2147483645
	fY = cY
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iS
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = am
	kB = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Q
	if Q == 0 {
		f8 = am
		goto c2
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fZ {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = fZ + 1
c3:
	f0 = m.Env.PyObject_Vectorcall(m, aX, fY, fX, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = f0
	if am == 0 {
		goto ai
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < f1 {
		goto ai
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = f2
	if f2 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ai:
	f3 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < f3 {
		goto a5
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = f4
	if f4 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	f5 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < f5 {
		goto a6
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = f6
	if f6 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
a6:
	f7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f7
	if f0 != 0 {
		goto cR
	}
	f8 = f7
c2:
	aY = f8
	aZ = E
	a0 = 400
	goto cc
c0:
	bp = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(x)+12))
	fT = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < fT {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = fT + 1
c4:
	fU = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fU {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = fU + 1
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bp
	fV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fV {
		goto a7
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fW
	if fW != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
a7:
	aX = bp
	am = cq
	fX = 4
	fY = b + 80
	goto c1
ce:
	kF = *(*int32)(unsafe.Add(a, uint32(an)+4))
	kG = *(*int32)(unsafe.Add(a, uint32(kF)+84))
	if -1 < kG {
		goto r
	}
	if -1 < gv {
		goto r
	}
	kH = *(*int32)(unsafe.Add(a, uint32(an)+84))
	if kH&1073741824 == 0 {
		goto r
	}
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(R)+87)))
	if kI&64 == 0 {
		goto r
	}
	cs = *(*int32)(unsafe.Add(a, uint32(an)+172))
	if cs == 0 {
		goto c6
	}
	gw = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	if gw < 1 {
		S = aG
		goto o
	}
	gx = gw
	ct = cs + 16
c7:
	kJ = *(*int32)(unsafe.Add(a, uint32(ct)))
	if kJ == R {
		goto T
	}
	gy = gx + -1
	if gy == 0 {
		S = aG
		goto o
	}
	gx = gy
	ct = ct + 4
	goto c7
r:
	kL = m.Env.PyErr_GivenExceptionMatches(m, an, R)
	a = m.M
	cv = kL
	goto aC
c6:
	cu = an
c8:
	if cu == 0 {
		goto c9
	}
	gz = *(*int32)(unsafe.Add(a, uint32(cu)+128))
	if gz != R {
		cu = gz
		goto c8
	}
	goto T
c9:
	kK = m.G18
	cv = base.B2i32(R == kK)
	goto aC
cg:
	kP = m.Env.PyObject_GetAttr(m, f, gC)
	a = m.M
	c = kP
	goto ch
ci:
	gF = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[24])))
	cw = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[34])))
	kR = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	a1 = m.Env.X_PyDict_GetItem_KnownHash(m, kQ, cw, kR)
	a = m.M
	if a1 == 0 {
		goto da
	}
	gG = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gG {
		G = a1
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = gG + 1
	G = a1
a8:
	kV = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[50])))
	kW = *(*int32)(unsafe.Add(a, uint32(G)+4))
	gK = *(*int32)(unsafe.Add(a, uint32(kW)+72))
	if gK == 0 {
		goto db
	}
	kX = m.T0[gK].(func(*base.Module, int32, int32) int32)(m, G, gJ)
	a = m.M
	ao = kX
dc:
	if ao != 0 {
		goto dd
	}
	p = 0
	q = G
	r = c
	s = g
	goto a
da:
	gH = m.Env.PyErr_Occurred(m)
	a = m.M
	if gH == 0 {
		goto de
	}
	kS = m.G15
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	kU = m.Env.PyErr_GivenExceptionMatches(m, gH, kT)
	a = m.M
	if kU == 0 {
		at = g
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
de:
	gI = Fn3501(m, cw)
	a = m.M
	if gI == 0 {
		at = g
		goto d
	}
	G = gI
	goto a8
db:
	kY = m.Env.PyObject_GetAttr(m, G, gJ)
	a = m.M
	ao = kY
	goto dc
dd:
	gL = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gL {
		goto a9
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gM
	if gM != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
a9:
	cx = 0
	gN = Fn3661(m, c, ao)
	a = m.M
	if gN < cx {
		p = ao
		q = cx
		r = c
		s = g
		goto a
	}
	gO = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gO {
		goto ba
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gP
	if gP != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ba:
	if gN == 0 {
		goto s
	}
	gQ = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[24])))
	cy = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[34])))
	k0 = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	a2 = m.Env.X_PyDict_GetItem_KnownHash(m, kZ, cy, k0)
	a = m.M
	if a2 == 0 {
		goto df
	}
	gR = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gR {
		H = a2
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = gR + 1
	H = a2
bb:
	k4 = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[44])))
	k5 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	gV = *(*int32)(unsafe.Add(a, uint32(k5)+72))
	if gV == 0 {
		goto dg
	}
	k6 = m.T0[gV].(func(*base.Module, int32, int32) int32)(m, H, gU)
	a = m.M
	ap = k6
dh:
	if ap == 0 {
		p = H
		q = cx
		r = c
		s = g
		goto a
	}
	gW = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gW {
		goto bc
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gX
	if gX != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bc:
	cz = 0
	gY = Fn3661(m, c, ap)
	a = m.M
	if cz <= gY {
		goto di
	}
	p = cz
	q = ap
	r = c
	s = g
	goto a
t:
	hD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hD {
		goto bd
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = hE
	if hE != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bd:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bt == 0 {
		goto aj
	}
	hF = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < hF {
		goto aj
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = hG
	if hG != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	hH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hH {
		goto be
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = hI
	if hI != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
be:
	hJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = hJ
	bu = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bu == hJ {
		goto ak
	}
	hK = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < hK {
		goto ak
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = hL
	if hL != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
ak:
	hM = *(*int32)(unsafe.Add(a, uint32(aT)+92))
	bv = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = aj
	hN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = hN
	if bv == hN {
		goto al
	}
	hO = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < hO {
		goto al
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = hP
	if hP != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
al:
	if j == 0 {
		goto am
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hQ {
		goto am
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = hR
	if hR != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
am:
	if n == 0 {
		a7 = F
		goto i
	}
	hS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hS {
		a7 = F
		goto i
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = hT
	if hT != 0 {
		cF = F
		goto ae
	}
	hU = F
	goto aZ
s:
	hB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hB {
		goto t
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hC
	if hC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto t
df:
	gS = m.Env.PyErr_Occurred(m)
	a = m.M
	if gS == 0 {
		goto dj
	}
	k1 = m.G15
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	k3 = m.Env.PyErr_GivenExceptionMatches(m, gS, k2)
	a = m.M
	if k3 == 0 {
		at = g
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dj:
	gT = Fn3501(m, cy)
	a = m.M
	if gT == 0 {
		at = g
		goto d
	}
	H = gT
	goto bb
dg:
	k7 = m.Env.PyObject_GetAttr(m, H, gU)
	a = m.M
	ap = k7
	goto dh
di:
	gZ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gZ {
		goto bf
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = g0
	if g0 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bf:
	if gY == 0 {
		goto s
	}
	g1 = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[24])))
	cA = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[34])))
	k9 = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	a3 = m.Env.X_PyDict_GetItem_KnownHash(m, k8, cA, k9)
	a = m.M
	if a3 == 0 {
		goto dk
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < g2 {
		I = a3
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = g2 + 1
	I = a3
bg:
	ld = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[47])))
	le = *(*int32)(unsafe.Add(a, uint32(I)+4))
	g6 = *(*int32)(unsafe.Add(a, uint32(le)+72))
	if g6 == 0 {
		goto dl
	}
	lf = m.T0[g6].(func(*base.Module, int32, int32) int32)(m, I, g5)
	a = m.M
	aq = lf
dm:
	if aq == 0 {
		p = cz
		q = I
		r = c
		s = g
		goto a
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < g7 {
		goto bh
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = g8
	if g8 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bh:
	cB = 0
	g9 = Fn3661(m, c, aq)
	a = m.M
	if cB <= g9 {
		goto dn
	}
	p = aq
	q = cB
	r = c
	s = g
	goto a
dk:
	g3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g3 == 0 {
		goto do
	}
	la = m.G15
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	lc = m.Env.PyErr_GivenExceptionMatches(m, g3, lb)
	a = m.M
	if lc == 0 {
		at = g
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
do:
	g4 = Fn3501(m, cA)
	a = m.M
	if g4 == 0 {
		at = g
		goto d
	}
	I = g4
	goto bg
dl:
	lg = m.Env.PyObject_GetAttr(m, I, g5)
	a = m.M
	aq = lg
	goto dm
dn:
	ha = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ha {
		goto bi
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hb
	if hb != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bi:
	if g9 == 0 {
		goto s
	}
	hc = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[24])))
	cC = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[34])))
	li = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	a4 = m.Env.X_PyDict_GetItem_KnownHash(m, lh, cC, li)
	a = m.M
	if a4 == 0 {
		goto dp
	}
	hd = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < hd {
		J = a4
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = hd + 1
	J = a4
bj:
	lm = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[48])))
	ln = *(*int32)(unsafe.Add(a, uint32(J)+4))
	hh = *(*int32)(unsafe.Add(a, uint32(ln)+72))
	if hh == 0 {
		goto dq
	}
	lo = m.T0[hh].(func(*base.Module, int32, int32) int32)(m, J, hg)
	a = m.M
	ar = lo
dr:
	if ar != 0 {
		goto ds
	}
	p = J
	q = cB
	r = c
	s = 403
	goto a
dp:
	he = m.Env.PyErr_Occurred(m)
	a = m.M
	if he == 0 {
		goto dt
	}
	lj = m.G15
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	ll = m.Env.PyErr_GivenExceptionMatches(m, he, lk)
	a = m.M
	if ll == 0 {
		goto aW
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dt:
	hf = Fn3501(m, cC)
	a = m.M
	if hf == 0 {
		goto aW
	}
	J = hf
	goto bj
dq:
	lp = m.Env.PyObject_GetAttr(m, J, hg)
	a = m.M
	ar = lp
	goto dr
ds:
	hi = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hi {
		goto bk
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hj
	if hj != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bk:
	cD = 0
	hk = Fn3661(m, c, ar)
	a = m.M
	if !(cD <= hk) {
		p = cD
		q = ar
		r = c
		s = g
		goto a
	}
	hl = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hl {
		goto bl
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hm
	if hm != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bl:
	if hk == 0 {
		goto s
	}
	hn = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[24])))
	cE = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[34])))
	lr = *(*int32)(unsafe.Add(a, uint32(cE)+12))
	a5 = m.Env.X_PyDict_GetItem_KnownHash(m, lq, cE, lr)
	a = m.M
	if a5 == 0 {
		goto du
	}
	ho = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ho {
		K = a5
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = ho + 1
	K = a5
bm:
	lv = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[51])))
	lw = *(*int32)(unsafe.Add(a, uint32(K)+4))
	hs = *(*int32)(unsafe.Add(a, uint32(lw)+72))
	if hs == 0 {
		goto dv
	}
	lx = m.T0[hs].(func(*base.Module, int32, int32) int32)(m, K, hr)
	a = m.M
	as = lx
dw:
	if as != 0 {
		goto dx
	}
	p = cD
	q = K
	r = c
	s = 403
	goto a
du:
	hp = m.Env.PyErr_Occurred(m)
	a = m.M
	if hp == 0 {
		goto dy
	}
	ls = m.G15
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	lu = m.Env.PyErr_GivenExceptionMatches(m, hp, lt)
	a = m.M
	if lu == 0 {
		goto aY
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dy:
	hq = Fn3501(m, cE)
	a = m.M
	if hq == 0 {
		goto aY
	}
	K = hq
	goto bm
dv:
	ly = m.Env.PyObject_GetAttr(m, K, hr)
	a = m.M
	as = ly
	goto dw
dx:
	ht = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ht {
		goto bn
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = hu
	if hu != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bn:
	hv = 0
	hw = Fn3661(m, c, as)
	a = m.M
	if !(hv <= hw) {
		p = as
		q = hv
		r = c
		s = g
		goto a
	}
	hx = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hx {
		goto bo
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hy
	if hy != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bo:
	hz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hz {
		goto bp
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hA
	if hA != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bp:
	if hw == 0 {
		goto t
	}
	lz = m.Env.PyThreadState_Get(m)
	a = m.M
	lA = *(*int32)(unsafe.Add(a, uint32(b)+128))
	lB = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn3522(m, lz, lA, f, lB)
	a = m.M
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a6
	bw = a6
	bx = a6
	by = 404
	goto U
}
func Fn7006(m *base.Module, l0 int32) int32 {
	var a, b int32
	a = m.G5
	b = Fn7007(m, l0, a, 1)
	return b
}
func Fn7462(m *base.Module, l0 int32) int32 {
	a := m.M
	var be, iI, b, da, iJ, b0, iK, aG, db, dc, iL, iM, iN, bf, b1, b2 int32
	var z, iO, iP, iQ, iR, dd, de, df, dg, dh, di, iS, dj, iT, b3, iU int32
	var aH, dk, dl, iV, iW, iX, dm, b4, iY, b5, iZ, aI, dn, do, i0, i1 int32
	var i2, dp, b6, D, i3, dq, dr, P, i4, ds, dt, i5, i6, du, g, dv int32
	var i7, dw, dx, Q, dy, dz, dA, bg, i8, R, dB, i9, bh, bi, dC, dD int32
	var dE, dF, aJ, dG, dH, ap, dI, aK, dJ, dK, dL, dM, dN, dO, dP, dQ int32
	var dR, bj, ja, b7, S, jb, dS, b8, dT, b9, dU, jc, T, w, x, dV int32
	var jd, ca, je, aL, cb, dW, dX, jf, jg, jh, bk, ji, aM, bl, dY, jj int32
	var dZ, d0, jk, cc, jl, aN, d1, d2, jm, jn, jo, cd, jp, jq, ce, cf int32
	var d3, d4, E, jr, js, aq, ar, d5, d6, cg, ch, d7, d8, U, F, bm int32
	var bn, d9, aO, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, jt int32
	var em, ju, en, jv, jw, jx, eo, jy, jz, jA, jB, as, ep, eq, ci, er int32
	var es, et, eu, bo, bp, ev, ew, bq, ex, ey, br, ez, eA, eB, cj, ck int32
	var cl, V, jC, eC, jD, jE, jF, eD, jG, jH, jI, jJ, u, eE, eF, eG int32
	var eH, eI, jK, jL, jM, jN, jO, cm, eJ, eK, jP, cn, eL, bs, eM, eN int32
	var eO, eP, aP, bt, eQ, eR, co, bu, W, jQ, eS, jR, eT, jS, jT, q int32
	var bv, aQ, eU, eV, eW, eX, jU, cp, jV, aR, eY, eZ, jW, jX, jY, e0 int32
	var cq, X, jZ, e1, j0, e2, j1, j2, at, e3, e4, e5, j3, j4, c, e6 int32
	var e7, e8, e9, fa, fb, Y, fc, fd, j5, cr, j6, aS, fe, ff, j7, j8 int32
	var j9, fg, A, ka, fh, kb, fi, kc, kd, r, cs, bw, fj, fk, fl, fm int32
	var ke, ct, kf, aT, fn, fo, kg, kh, ki, fp, B, kj, fq, kk, fr, kl int32
	var km, Z, fs, ft, kn, ko, d, fu, fv, fw, fx, cu, fy, fz, fA, kp int32
	var cv, kq, aU, fB, fC, kr, ks, kt, fD, cw, aa, fE, ku, kv, fF, kw int32
	var kx, ky, ab, fG, fH, cx, fI, fJ, fK, fL, fM, kz, cy, kA, aV, fN int32
	var fO, kB, kC, kD, fP, cz, ac, fQ, kE, kF, fR, kG, kH, kI, ad, fS int32
	var fT, cA, fU, fV, fW, fX, fY, kJ, cB, kK, aW, fZ, f0, kL, kM, kN int32
	var f1, cC, G, kO, f2, f3, ae, kP, f4, f5, kQ, kR, f6, h, f7, kS int32
	var f8, f9, af, ga, gb, gc, bx, kT, ag, gd, kU, by, bz, ge, gf, gg int32
	var gh, aX, gi, au, gj, gk, aY, gl, gm, gn, gp, gq, gr, gs, gt, gu int32
	var bA, kV, cD, ah, kW, gv, cE, gw, cF, gx, kX, ai, s, t, gy, kY int32
	var kZ, k0, k1, gz, gA, k2, cG, k3, aZ, gB, gC, k4, k5, k6, cH, k7 int32
	var k8, cI, cJ, gD, gE, H, k9, la, av, aw, gF, gG, cK, cL, gH, gI int32
	var I, aj, bB, bC, gJ, a0, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT int32
	var gU, gV, gW, gX, lb, gY, lc, gZ, ld, bD, bE, g0, g1, ak, bF, g2 int32
	var g3, g4, ax, ay, az, al, le, g5, lf, lg, lh, g6, li, lj, lk, ll int32
	var v, g7, g8, g9, ha, hb, lm, ln, lo, lp, lq, cM, hc, hd, lr, cN int32
	var he, bG, hf, hg, hh, hi, bH, bI, hj, hk, hl, hm, hn, ho, hp, hq int32
	var hr, bJ, hs, ht, hu, hv, hw, hx, hy, hz, hA, ls, lt, hB, lu, lv int32
	var lw, lx, aA, hC, hD, hE, hF, e, f, ly, hG, i, cO, hH, hI, lz int32
	var hJ, hK, a1, cP, hL, y, hM, hN, hO, cQ, hP, lA, cR, lB, a2, hQ int32
	var hR, lC, lD, lE, hS, cS, am, lF, hT, lG, hU, lH, lI, C, cT, hV int32
	var hW, hX, lJ, lK, aB, a3, hY, hZ, cU, cV, h0, h1, an, bK, bL, bM int32
	var lL, bN, h2, h3, h4, h5, cW, J, h6, bO, h7, lM, lN, h8, h9, ia int32
	var bP, lO, lP, cX, cY, ib, ic, id, ie, lQ, cZ, lR, a4, ig, ih, lS int32
	var lT, lU, ii, c0, c1, c2, K, L, N, O, ij, ik, l, n, o, p int32
	var il, im, in, a5, a6, a7, io, a8, a9, ba, bb, bc, bd, j, k, bQ int32
	var c3, c4, c5, c6, c7, c8, bR, ip, iq, ao, bS, bT, bU, bV, bW, bX int32
	var ir, is, bY, it, iu, bZ, iv, iw, ix, iy, iz, c9, aC, aD, aE, aF int32
	var iA, iB, iC, iD, iE, iF, iG, iH int32
	be = 0
	iI = m.G0
	b = iI - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = be
	da = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[52])))
	b0 = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[53])))
	iK = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	aG = m.Env.X_PyDict_GetItem_KnownHash(m, iJ, b0, iK)
	a = m.M
	if aG == be {
		goto bs
	}
	db = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < db {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = db + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aG
	z = aG
bu:
	iO = m.G11
	if z == iO {
		goto ac
	}
	iP = m.G12
	if z == iP {
		goto ac
	}
	iQ = m.G5
	if z != iQ {
		goto bv
	}
ac:
	iR = m.G11
	df = base.B2i32(z == iR)
bw:
	dg = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dg {
		goto ad
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dh
	if dh != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ad:
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = di
	iS = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[52])))
	if df == di {
		goto bx
	}
	iT = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[54])))
	iU = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	aH = m.Env.X_PyDict_GetItem_KnownHash(m, dj, b3, iU)
	a = m.M
	if aH == 0 {
		goto by
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dk {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = dk + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aH
	W = aH
bA:
	jQ = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[55])))
	jR = *(*int32)(unsafe.Add(a, uint32(W)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(jR)+72))
	if eT == 0 {
		goto bB
	}
	jS = m.T0[eT].(func(*base.Module, int32, int32) int32)(m, W, eS)
	a = m.M
	q = jS
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	bv = 0
	aQ = 608
	if q == bv {
		j = bv
		k = aQ
		goto a
	}
	eU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eU {
		goto ae
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eV
	if eV != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	eW = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eW {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = eW + 1
bD:
	eX = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[52])))
	cp = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[56])))
	jV = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, jU, cp, jV)
	a = m.M
	if aR == 0 {
		goto bE
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eY {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = eY + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aR
	X = aR
bG:
	jZ = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[57])))
	j0 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(j0)+72))
	if e2 == 0 {
		goto bH
	}
	j1 = m.T0[e2].(func(*base.Module, int32, int32) int32)(m, X, e1)
	a = m.M
	at = j1
bI:
	if at == 0 {
		j = bv
		k = aQ
		goto a
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < e3 {
		goto af
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = e4
	if e4 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
af:
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = at
	j3 = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	c = m.Env.PyObject_VectorcallMethod(m, j4, b+4, int32(-2147483646), e5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	e6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < e6 {
		goto ag
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = e7
	if e7 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	e8 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < e8 {
		goto ah
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = e9
	if e9 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ah:
	fa = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fa {
		goto ai
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fb
	if fb != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ai:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Y
	if c == Y {
		c3 = Y
		c4 = Y
		c5 = aQ
		c6 = Y
		c7 = Y
		c8 = Y
		goto aj
	}
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fc
	fd = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[52])))
	cr = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[54])))
	j6 = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	aS = m.Env.X_PyDict_GetItem_KnownHash(m, j5, cr, j6)
	a = m.M
	if aS == fc {
		goto bJ
	}
	fe = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fe {
		A = aS
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = fe + 1
	A = aS
ak:
	ka = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[55])))
	kb = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(kb)+72))
	if fi == 0 {
		goto bK
	}
	kc = m.T0[fi].(func(*base.Module, int32, int32) int32)(m, A, fh)
	a = m.M
	r = kc
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	cs = 0
	bw = 609
	if r == cs {
		a5 = A
		a6 = bw
		a7 = cs
		goto f
	}
	fj = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fj {
		goto al
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fk
	if fk != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	fl = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fl {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = fl + 1
bM:
	fm = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[52])))
	ct = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[56])))
	kf = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	aT = m.Env.X_PyDict_GetItem_KnownHash(m, ke, ct, kf)
	a = m.M
	if aT == 0 {
		goto bN
	}
	fn = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fn {
		B = aT
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = fn + 1
	B = aT
am:
	kj = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[59])))
	kk = *(*int32)(unsafe.Add(a, uint32(B)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(kk)+72))
	if fr == 0 {
		goto bO
	}
	kl = m.T0[fr].(func(*base.Module, int32, int32) int32)(m, B, fq)
	a = m.M
	Z = kl
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Z
	if Z == 0 {
		a5 = B
		a6 = bw
		a7 = cs
		goto f
	}
	fs = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fs {
		goto an
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ft
	if ft != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Z
	kn = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	d = m.Env.PyObject_VectorcallMethod(m, ko, b+4, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	fu = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fu {
		goto ao
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fv
	if fv != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	fw = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fw {
		goto ap
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fx
	if fx != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ap:
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cu
	fy = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fy {
		goto aq
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fz
	if fz != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	if d != 0 {
		goto bQ
	}
	a5 = cu
	a6 = bw
	a7 = 0
f:
	io = 0
	a8 = a5
	a9 = io
	ba = c
	bb = a6
	bc = io
	bd = a7
g:
	c3 = a8
	c4 = a9
	c5 = bb
	c6 = bc
	c7 = bd
	c8 = ba
aj:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bR == 0 {
		goto j
	}
	ip = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < ip {
		goto j
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = iq
	if iq != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
j:
	ao = c3
	bS = c4
	bT = c8
	bU = c5
	bV = c6
	bW = c7
k:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bX == 0 {
		goto l
	}
	ir = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ir {
		goto l
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = is
	if is != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
l:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bY == 0 {
		goto m
	}
	it = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < it {
		goto m
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = iu
	if iu != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
m:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bZ == 0 {
		goto n
	}
	iv = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < iv {
		goto n
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = iw
	if iw != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
n:
	if ao == 0 {
		goto o
	}
	ix = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ix {
		goto o
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = iy
	if iy != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
o:
	iz = m.G1
	Fn7350(m, iz+12675, bU, iz+2462)
	a = m.M
	c9 = 0
	aC = bS
	aD = bT
	aE = bV
	aF = bW
ar:
	if aD == 0 {
		goto p
	}
	iA = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < iA {
		goto p
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = iB
	if iB != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
p:
	if aE == 0 {
		goto q
	}
	iC = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < iC {
		goto q
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = iD
	if iD != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
q:
	if aC == 0 {
		goto r
	}
	iE = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < iE {
		goto r
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = iF
	if iF != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
r:
	if aF == 0 {
		goto s
	}
	iG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < iG {
		goto s
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = iH
	if iH != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
s:
	m.G0 = b + 32
	return c9
a:
	bQ = 0
	c3 = j
	c4 = bQ
	c5 = k
	c6 = bQ
	c7 = bQ
	c8 = bQ
	goto aj
as:
	in = 0
	a5 = in
	a6 = 609
	a7 = in
	goto f
at:
	im = 0
	a5 = im
	a6 = bw
	a7 = im
	goto f
b:
	il = 0
	a8 = l
	a9 = il
	ba = n
	bb = o
	bc = p
	bd = il
	goto g
au:
	l = ik
	n = c
	o = 610
	p = d
	goto b
d:
	ij = 0
	ao = ij
	bS = K
	bT = L
	bU = N
	bV = O
	bW = ij
	goto k
bs:
	dc = m.Env.PyErr_Occurred(m)
	a = m.M
	if dc == 0 {
		goto av
	}
	iL = m.G15
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	iN = m.Env.PyErr_GivenExceptionMatches(m, dc, iM)
	a = m.M
	if iN != 0 {
		goto bR
	}
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bf
	K = bf
	L = bf
	N = 606
	O = bf
	goto d
av:
	b1 = Fn7352(m, b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b1
	if b1 != 0 {
		z = b1
		goto bu
	}
	b2 = 0
	K = b2
	L = b2
	N = 606
	O = b2
	goto d
bR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto av
bv:
	dd = 0
	de = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if dd <= de {
		df = de
		goto bw
	}
	j = dd
	k = 606
	goto a
t:
	l = 0
	n = c
	o = 611
	p = d
	goto b
c:
	ly = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ly == 0 {
		goto bS
	}
	hG = 0
	i = m.Env.PyList_New(m, hG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	if i != 0 {
		goto bT
	}
	l = hG
	n = e
	o = 625
	p = f
	goto b
bx:
	iY = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[60])))
	iZ = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	aI = m.Env.X_PyDict_GetItem_KnownHash(m, dj, b5, iZ)
	a = m.M
	if aI == 0 {
		goto bU
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dn {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = dn + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aI
	D = aI
bW:
	i3 = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(D)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[61])))
	P = m.Env.X_PyType_Lookup(m, dq, dr)
	a = m.M
	if P == 0 {
		goto bX
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(i4)+136))
	if ds != 0 {
		goto bY
	}
	dt = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dt {
		g = P
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = dt + 1
	g = P
aw:
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dv
	i7 = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(D)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[62])))
	Q = m.Env.X_PyType_Lookup(m, dw, dx)
	a = m.M
	if Q == dv {
		goto bZ
	}
	dy = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+136))
	if dz != 0 {
		goto b0
	}
	dA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dA {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = dA + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Q
	R = Q
	dB = dy
b2:
	i9 = m.G28
	if dB == i9 {
		goto b3
	}
	aJ = R
	dG = b + 8
	dH = -2147483648
	ap = 0
b4:
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dI
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	aK = Fn7342(m, aJ, dG, dH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aK
	if ap == dI {
		goto u
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dJ {
		goto u
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dK
	if dK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	dL = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dL {
		goto ax
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dM
	if dM != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ax:
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dN
	if aK == dN {
		goto v
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dO {
		goto ay
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dP
	if dP != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	dQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dQ {
		goto az
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dR
	if dR != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
az:
	bj = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ja = *(*int32)(unsafe.Add(a, uint32(bj)+92))
	b7 = ja
b5:
	S = *(*int32)(unsafe.Add(a, uint32(b7)))
	if S == 0 {
		goto b6
	}
	jb = m.G5
	if S != jb {
		goto b7
	}
b6:
	dS = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	if dS != 0 {
		b7 = dS
		goto b5
	}
	b8 = 0
	T = b8
	w = b8
	x = b8
b8:
	dV = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[52])))
	ca = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[63])))
	je = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	aL = m.Env.X_PyDict_GetItem_KnownHash(m, jd, ca, je)
	a = m.M
	if aL == 0 {
		goto b9
	}
	cb = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cb {
		aM = aL
		bl = cb
		goto aA
	}
	dW = cb + 1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dW
	aM = aL
	bl = dW
aA:
	if 1073741823 < bl {
		goto aB
	}
	dY = bl + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dY
	if dY != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	jj = m.G5
	if aM != jj {
		goto aC
	}
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dZ
	d0 = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[52])))
	cc = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[64])))
	jl = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, jk, cc, jl)
	a = m.M
	if aN == dZ {
		goto ca
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < d1 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = d1 + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aN
	E = aN
cc:
	jr = *(*int32)(unsafe.Add(a, uint32(E)+4))
	js = m.G28
	if jr == js {
		goto cd
	}
	U = E
	F = 0
	bm = b + 8
	bn = -2147483648
w:
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d9
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	aO = Fn7342(m, U, bm, bn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aO
	if F == d9 {
		goto x
	}
	ea = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ea {
		goto x
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eb
	if eb != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	ec = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ec {
		goto aD
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ed
	if ed != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	if aO != 0 {
		goto ce
	}
	bo = 622
y:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bp == 0 {
		goto z
	}
	ev = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ev {
		goto z
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = ew
	if ew != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
z:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bq == 0 {
		goto A
	}
	ex = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ex {
		goto A
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = ey
	if ey != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
A:
	br = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if br == 0 {
		goto B
	}
	ez = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ez {
		goto B
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = eA
	if eA != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
B:
	eB = m.G1
	Fn7350(m, eB+12675, bo, eB+2462)
	a = m.M
	Fn7422(m, bj, b+24, b+20, b+16)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cl
	V = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = V
	if V == 0 {
		goto C
	}
	jC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(jC)+64))
	if eC != 0 {
		goto cf
	}
	jD = m.Env.PyObject_Call(m, g, V, int32(0))
	a = m.M
	u = jD
aE:
	eE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eE {
		goto aF
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eF
	if eF != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aF:
	eG = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eG {
		goto aG
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eH
	if eH != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aG:
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eI
	if u == eI {
		goto C
	}
	jK = m.G11
	if u == jK {
		goto aH
	}
	jL = m.G12
	if u == jL {
		goto aH
	}
	jM = m.G5
	if u != jM {
		goto cg
	}
aH:
	jN = m.G11
	cm = base.B2i32(u == jN)
ch:
	eJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eJ {
		goto aI
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eK
	if eK != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aI:
	if cm < 0 {
		goto C
	}
	if cm != 0 {
		goto ci
	}
	jP = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn7415(m, jP, cj, ck, cl)
	a = m.M
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cn
C:
	eL = *(*int32)(unsafe.Add(a, uint32(bj)+92))
	bs = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = T
	if bs == 0 {
		goto D
	}
	eM = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < eM {
		goto D
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = eN
	if eN != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
D:
	if x == 0 {
		goto E
	}
	eO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eO {
		goto E
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eP
	if eP != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
E:
	aP = 0
	bt = 616
	if w == aP {
		j = aP
		k = bt
		goto a
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eQ {
		j = aP
		k = bt
		goto a
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eR
	if eR != 0 {
		j = aP
		k = bt
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	j = aP
	k = bt
	goto a
by:
	dl = m.Env.PyErr_Occurred(m)
	a = m.M
	if dl == 0 {
		goto aJ
	}
	iV = m.G15
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	iX = m.Env.PyErr_GivenExceptionMatches(m, dl, iW)
	a = m.M
	if iX != 0 {
		goto cj
	}
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dm
	j = dm
	k = 608
	goto a
aJ:
	b4 = Fn7352(m, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b4
	if b4 != 0 {
		W = b4
		goto bA
	}
	j = 0
	k = 608
	goto a
cj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aJ
h:
	j = 0
	k = 616
	goto a
bU:
	do = m.Env.PyErr_Occurred(m)
	a = m.M
	if do == 0 {
		goto aK
	}
	i0 = m.G15
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	i2 = m.Env.PyErr_GivenExceptionMatches(m, do, i1)
	a = m.M
	if i2 != 0 {
		goto ck
	}
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dp
	j = dp
	k = 616
	goto a
aK:
	b6 = Fn7352(m, b5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b6
	if b6 == 0 {
		goto h
	}
	D = b6
	goto bW
ck:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aK
bY:
	du = m.T0[ds].(func(*base.Module, int32, int32, int32) int32)(m, P, D, dq)
	a = m.M
	if du == 0 {
		goto h
	}
	g = du
	goto aw
bX:
	i5 = m.G4
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	m.Env.PyErr_SetObject(m, i6, dr)
	a = m.M
	goto h
i:
	e = 0
	f = bu
	goto c
aL:
	*(*int32)(unsafe.Add(a, uint32(et))) = 0
	bo = eu
	goto y
aC:
	if x == 0 {
		goto F
	}
	eg = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eg {
		goto F
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eh
	if eh != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
F:
	if T == 0 {
		goto G
	}
	ei = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ei {
		goto G
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ej
	if ej != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
G:
	if w == 0 {
		goto H
	}
	ek = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ek {
		goto H
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = el
	if el != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
H:
	jt = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[65])))
	ju = *(*int32)(unsafe.Add(a, uint32(g)+4))
	en = *(*int32)(unsafe.Add(a, uint32(ju)+64))
	if en != 0 {
		goto cl
	}
	jv = m.Env.PyObject_Call(m, g, em, int32(0))
	a = m.M
	as = jv
aM:
	ep = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ep {
		goto aN
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eq
	if eq != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aN:
	if as == 0 {
		goto h
	}
	ci = 0
	er = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < er {
		bu = ci
		goto i
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = es
	if es != 0 {
		bu = ci
		goto i
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	bu = ci
	goto i
v:
	ce = 0
	cf = 616
	d3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d3 {
		j = ce
		k = cf
		goto a
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = d4
	if d4 != 0 {
		j = ce
		k = cf
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = ce
	k = cf
	goto a
bZ:
	jp = m.G4
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	m.Env.PyErr_SetObject(m, jq, dx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	goto v
b0:
	bg = m.T0[dz].(func(*base.Module, int32, int32, int32) int32)(m, Q, D, dw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bg
	if bg == 0 {
		goto v
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	R = bg
	dB = i8
	goto b2
b3:
	bh = *(*int32)(unsafe.Add(a, uint32(R)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(R)+8))
	dC = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < dC {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = dC + 1
cm:
	dD = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < dD {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = dD + 1
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bi
	dE = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dE {
		goto aO
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dF
	if dF != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aO:
	aJ = bi
	dG = b + 4
	dH = 1
	ap = bh
	goto b4
b7:
	dT = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dT {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = dT + 1
co:
	b9 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < dU {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = dU + 1
cp:
	jc = m.Env.PyException_GetTraceback(m, S)
	a = m.M
	T = S
	w = jc
	x = b9
	goto b8
b9:
	dX = m.Env.PyErr_Occurred(m)
	a = m.M
	if dX == 0 {
		goto aP
	}
	jf = m.G15
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	jh = m.Env.PyErr_GivenExceptionMatches(m, dX, jg)
	a = m.M
	if jh != 0 {
		goto cq
	}
	et = b + 24
	eu = 621
	goto aL
aP:
	bk = Fn7352(m, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bk
	if bk != 0 {
		goto cr
	}
	bo = 621
	goto y
cq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aP
cr:
	ji = *(*int32)(unsafe.Add(a, uint32(bk)))
	aM = bk
	bl = ji
	goto aA
ca:
	d2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d2 == 0 {
		goto aQ
	}
	jm = m.G15
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	jo = m.Env.PyErr_GivenExceptionMatches(m, d2, jn)
	a = m.M
	if jo != 0 {
		goto cs
	}
	et = b + 20
	eu = 622
	goto aL
aQ:
	cd = Fn7352(m, cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cd
	if cd != 0 {
		E = cd
		goto cc
	}
	bo = 622
	goto y
cs:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aQ
cd:
	aq = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(E)+8))
	d5 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < d5 {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = d5 + 1
ct:
	d6 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < d6 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = d6 + 1
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ar
	cg = 1
	ch = b + 4
	d7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < d7 {
		U = ar
		F = aq
		bm = ch
		bn = cg
		goto w
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = d8
	if d8 != 0 {
		U = ar
		F = aq
		bm = ch
		bn = cg
		goto w
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	U = ar
	F = aq
	bm = ch
	bn = cg
	goto w
ce:
	ee = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ee {
		goto aR
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ef
	if ef != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	goto aC
cl:
	jw = m.G1
	jx = m.Env.Py_EnterRecursiveCall(m, jw+9520)
	a = m.M
	if jx != 0 {
		goto aS
	}
	eo = m.T0[en].(func(*base.Module, int32, int32, int32) int32)(m, g, em, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eo != 0 {
		as = eo
		goto aM
	}
	jy = m.Env.PyErr_Occurred(m)
	a = m.M
	if jy != 0 {
		goto aS
	}
	jz = m.G1
	jA = m.G16
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	m.Env.PyErr_SetString(m, jB, jz+36487)
	a = m.M
aS:
	as = 0
	goto aM
ci:
	Fn7327(m, cj)
	a = m.M
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = co
	Fn7327(m, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = co
	Fn7327(m, cl)
	a = m.M
	Fn7416(m, bj, x, T, w)
	a = m.M
	bu = co
	goto i
cf:
	jE = m.G1
	jF = m.Env.Py_EnterRecursiveCall(m, jE+9520)
	a = m.M
	if jF != 0 {
		goto aT
	}
	eD = m.T0[eC].(func(*base.Module, int32, int32, int32) int32)(m, g, V, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eD != 0 {
		u = eD
		goto aE
	}
	jG = m.Env.PyErr_Occurred(m)
	a = m.M
	if jG != 0 {
		goto aT
	}
	jH = m.G1
	jI = m.G16
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	m.Env.PyErr_SetString(m, jJ, jH+36487)
	a = m.M
aT:
	u = 0
	goto aE
cg:
	jO = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	cm = jO
	goto ch
bB:
	jT = m.Env.PyObject_GetAttr(m, W, eS)
	a = m.M
	q = jT
	goto bC
bE:
	eZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eZ == 0 {
		goto aU
	}
	jW = m.G15
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	jY = m.Env.PyErr_GivenExceptionMatches(m, eZ, jX)
	a = m.M
	if jY != 0 {
		goto cv
	}
	e0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e0
	j = e0
	k = aQ
	goto a
aU:
	cq = Fn7352(m, cp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cq
	if cq == 0 {
		j = bv
		k = aQ
		goto a
	}
	X = cq
	goto bG
cv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aU
bH:
	j2 = m.Env.PyObject_GetAttr(m, X, e1)
	a = m.M
	at = j2
	goto bI
bJ:
	ff = m.Env.PyErr_Occurred(m)
	a = m.M
	if ff == 0 {
		goto cw
	}
	j7 = m.G15
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	j9 = m.Env.PyErr_GivenExceptionMatches(m, ff, j8)
	a = m.M
	if j9 == 0 {
		goto as
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cw:
	fg = Fn7352(m, cr)
	a = m.M
	if fg == 0 {
		goto as
	}
	A = fg
	goto ak
bK:
	kd = m.Env.PyObject_GetAttr(m, A, fh)
	a = m.M
	r = kd
	goto bL
bN:
	fo = m.Env.PyErr_Occurred(m)
	a = m.M
	if fo == 0 {
		goto cx
	}
	kg = m.G15
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	ki = m.Env.PyErr_GivenExceptionMatches(m, fo, kh)
	a = m.M
	if ki == 0 {
		goto at
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cx:
	fp = Fn7352(m, ct)
	a = m.M
	if fp == 0 {
		goto at
	}
	B = fp
	goto am
bO:
	km = m.Env.PyObject_GetAttr(m, B, fq)
	a = m.M
	Z = km
	goto bP
bQ:
	fA = m.G1
	kp = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[52])))
	cv = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[63])))
	kq = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	aU = m.Env.X_PyDict_GetItem_KnownHash(m, kp, cv, kq)
	a = m.M
	if aU == 0 {
		goto cy
	}
	fB = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fB {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = fB + 1
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aU
	aa = aU
cA:
	fE = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ku = m.G9
	kv = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[57])))
	if fE == ku {
		goto cB
	}
	kw = m.G22
	if fE != kw {
		goto cC
	}
cB:
	kx = Fn7340(m, aa, fF)
	a = m.M
	ab = kx
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ab
	if ab == 0 {
		ik = cu
		goto au
	}
	fG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fG {
		goto aV
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fH
	if fH != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aV:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cx
	fI = 610
	fJ = Fn7434(m, ab, c)
	a = m.M
	if fJ < cx {
		K = cx
		L = c
		N = fI
		O = d
		goto d
	}
	fK = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fK {
		goto aW
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fL
	if fL != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	if fJ != 0 {
		goto aX
	}
	fM = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[52])))
	cy = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[63])))
	kA = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	aV = m.Env.X_PyDict_GetItem_KnownHash(m, kz, cy, kA)
	a = m.M
	if aV == 0 {
		goto cE
	}
	fN = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fN {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = fN + 1
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aV
	ac = aV
cG:
	fQ = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	kE = m.G9
	kF = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[59])))
	if fQ == kE {
		goto cH
	}
	kG = m.G22
	if fQ != kG {
		goto cI
	}
cH:
	kH = Fn7340(m, ac, fR)
	a = m.M
	ad = kH
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ad
	if ad != 0 {
		goto cK
	}
	K = 0
	L = c
	N = fI
	O = d
	goto d
cy:
	fC = m.Env.PyErr_Occurred(m)
	a = m.M
	if fC == 0 {
		goto aY
	}
	kr = m.G15
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	kt = m.Env.PyErr_GivenExceptionMatches(m, fC, ks)
	a = m.M
	if kt != 0 {
		goto cL
	}
	fD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fD
	K = fD
	L = c
	N = 610
	O = d
	goto d
aY:
	cw = Fn7352(m, cv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cw
	if cw != 0 {
		aa = cw
		goto cA
	}
	K = 0
	L = c
	N = 610
	O = d
	goto d
cL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aY
cC:
	ky = m.Env.PyObject_GetItem(m, aa, fF)
	a = m.M
	ab = ky
	goto cD
aX:
	fY = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[52])))
	cB = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[60])))
	kK = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	aW = m.Env.X_PyDict_GetItem_KnownHash(m, kJ, cB, kK)
	a = m.M
	if aW == 0 {
		goto cM
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fZ {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = fZ + 1
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aW
	G = aW
cO:
	kO = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	f3 = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[61])))
	ae = m.Env.X_PyType_Lookup(m, f2, f3)
	a = m.M
	if ae == 0 {
		goto cP
	}
	kP = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(kP)+136))
	if f4 != 0 {
		goto cQ
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < f5 {
		h = ae
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = f5 + 1
	h = ae
aZ:
	f7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f7
	kS = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	f9 = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[62])))
	af = m.Env.X_PyType_Lookup(m, f8, f9)
	a = m.M
	if af == f7 {
		goto cR
	}
	ga = *(*int32)(unsafe.Add(a, uint32(af)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+136))
	if gb != 0 {
		goto cS
	}
	gc = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gc {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = gc + 1
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = af
	ag = af
	gd = ga
cU:
	kU = m.G28
	if gd == kU {
		goto cV
	}
	aX = ag
	gi = b + 8
	au = 0
	gj = -2147483648
cW:
	gk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gk
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = au
	aY = Fn7342(m, aX, gi, gj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aY
	if au == gk {
		goto I
	}
	gl = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gl {
		goto I
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gm
	if gm != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	gn = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < gn {
		goto a0
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = gp
	if gp != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
a0:
	gq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gq
	if aY == gq {
		goto J
	}
	gr = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < gr {
		goto a1
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = gs
	if gs != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	gt = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gt {
		goto a2
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gu
	if gu != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	bA = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	kV = *(*int32)(unsafe.Add(a, uint32(bA)+92))
	cD = kV
cX:
	ah = *(*int32)(unsafe.Add(a, uint32(cD)))
	if ah == 0 {
		goto cY
	}
	kW = m.G5
	if ah != kW {
		goto cZ
	}
cY:
	gv = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	if gv != 0 {
		cD = gv
		goto cX
	}
	cE = 0
	ai = cE
	s = cE
	t = cE
c0:
	gy = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[52])))
	kZ = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[53])))
	k0 = m.G12
	k1 = m.Env.PyDict_SetItem(m, kY, kZ, k0)
	a = m.M
	if 0 <= k1 {
		goto c1
	}
	ak = 612
e:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bF == 0 {
		goto K
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < g2 {
		goto K
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = g3
	if g3 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
K:
	g4 = m.G1
	Fn7350(m, g4+12675, ak, g4+2462)
	a = m.M
	Fn7422(m, bA, b+28, b+16, b+24)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = az
	al = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = al
	if al == 0 {
		goto L
	}
	le = *(*int32)(unsafe.Add(a, uint32(h)+4))
	g5 = *(*int32)(unsafe.Add(a, uint32(le)+64))
	if g5 != 0 {
		goto c2
	}
	lf = m.Env.PyObject_Call(m, h, al, int32(0))
	a = m.M
	v = lf
a3:
	g7 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < g7 {
		goto a4
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = g8
	if g8 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
a4:
	g9 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < g9 {
		goto a5
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ha
	if ha != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
a5:
	hb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hb
	if v == hb {
		goto L
	}
	lm = m.G11
	if v == lm {
		goto a6
	}
	ln = m.G12
	if v == ln {
		goto a6
	}
	lo = m.G5
	if v != lo {
		goto c3
	}
a6:
	lp = m.G11
	cM = base.B2i32(v == lp)
c4:
	hc = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hc {
		goto a7
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hd
	if hd != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
a7:
	if cM < 0 {
		goto L
	}
	if cM != 0 {
		goto c5
	}
	lr = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn7415(m, lr, ax, ay, az)
	a = m.M
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cN
L:
	he = *(*int32)(unsafe.Add(a, uint32(bA)+92))
	bG = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(he))) = ai
	if bG == 0 {
		goto M
	}
	hf = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < hf {
		goto M
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = hg
	if hg != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
M:
	if s == 0 {
		goto N
	}
	hh = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hh {
		goto N
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hi
	if hi != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
N:
	bH = 0
	bI = 611
	if t != 0 {
		goto c6
	}
	l = bH
	n = c
	o = bI
	p = d
	goto b
cE:
	fO = m.Env.PyErr_Occurred(m)
	a = m.M
	if fO == 0 {
		goto a8
	}
	kB = m.G15
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	kD = m.Env.PyErr_GivenExceptionMatches(m, fO, kC)
	a = m.M
	if kD != 0 {
		goto c7
	}
	fP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fP
	l = fP
	n = c
	o = 610
	p = d
	goto b
a8:
	cz = Fn7352(m, cy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cz
	if cz != 0 {
		ac = cz
		goto cG
	}
	l = 0
	n = c
	o = 610
	p = d
	goto b
c7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a8
cI:
	kI = m.Env.PyObject_GetItem(m, ac, fR)
	a = m.M
	ad = kI
	goto cJ
cK:
	fS = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fS {
		goto a9
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fT
	if fT != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
a9:
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cA
	fU = Fn7434(m, ad, d)
	a = m.M
	if fU < cA {
		ik = cA
		goto au
	}
	fV = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fV {
		goto ba
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fW
	if fW != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ba:
	fX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fX
	if fU == fX {
		e = c
		f = d
		goto c
	}
	goto aX
cM:
	f0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f0 == 0 {
		goto bb
	}
	kL = m.G15
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	kN = m.Env.PyErr_GivenExceptionMatches(m, f0, kM)
	a = m.M
	if kN != 0 {
		goto c8
	}
	f1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f1
	K = f1
	L = c
	N = 611
	O = d
	goto d
bb:
	cC = Fn7352(m, cB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cC
	if cC != 0 {
		G = cC
		goto cO
	}
	K = 0
	L = c
	N = 611
	O = d
	goto d
c8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bb
cQ:
	f6 = m.T0[f4].(func(*base.Module, int32, int32, int32) int32)(m, ae, G, f2)
	a = m.M
	if f6 == 0 {
		goto t
	}
	h = f6
	goto aZ
cP:
	kQ = m.G4
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	m.Env.PyErr_SetObject(m, kR, f3)
	a = m.M
	goto t
O:
	hC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < hC {
		goto bc
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = hD
	if hD != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bc:
	if aA == 0 {
		goto t
	}
	hE = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < hE {
		e = c
		f = d
		goto c
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = hF
	if hF != 0 {
		e = c
		f = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	e = c
	f = d
	goto c
c9:
	ls = m.G1
	lt = m.Env.Py_EnterRecursiveCall(m, ls+9520)
	a = m.M
	if lt != 0 {
		goto bd
	}
	hB = m.T0[gZ].(func(*base.Module, int32, int32, int32) int32)(m, h, gY, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if hB != 0 {
		aA = hB
		goto O
	}
	lu = m.Env.PyErr_Occurred(m)
	a = m.M
	if lu != 0 {
		goto bd
	}
	lv = m.G1
	lw = m.G16
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	m.Env.PyErr_SetString(m, lx, lv+36487)
	a = m.M
bd:
	aA = 0
	goto O
be:
	k9 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	la = m.G28
	if k9 == la {
		goto da
	}
	I = 0
	aj = H
	bB = b + 8
	bC = -2147483648
P:
	gJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gJ
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I
	a0 = Fn7342(m, aj, bB, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a0
	if I == gJ {
		goto Q
	}
	gK = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gK {
		goto Q
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gL
	if gL != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	gM = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gM {
		goto bf
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gN
	if gN != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bf:
	gO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gO
	if a0 == gO {
		goto db
	}
	gP = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gP {
		goto bg
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gQ
	if gQ != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bg:
	gR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = gR
	if s == gR {
		goto R
	}
	gS = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gS {
		goto R
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gT
	if gT != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
R:
	if ai == 0 {
		goto S
	}
	gU = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gU {
		goto S
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gV
	if gV != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
S:
	if t == 0 {
		goto T
	}
	gW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gW {
		goto T
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gX
	if gX != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
T:
	lb = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[65])))
	lc = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gZ = *(*int32)(unsafe.Add(a, uint32(lc)+64))
	if gZ != 0 {
		goto c9
	}
	ld = m.Env.PyObject_Call(m, h, gY, int32(0))
	a = m.M
	aA = ld
	goto O
J:
	cI = 0
	cJ = 611
	gD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gD {
		l = cI
		n = c
		o = cJ
		p = d
		goto b
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gE
	if gE != 0 {
		l = cI
		n = c
		o = cJ
		p = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	l = cI
	n = c
	o = cJ
	p = d
	goto b
cR:
	k7 = m.G4
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	m.Env.PyErr_SetObject(m, k8, f9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	goto J
cS:
	bx = m.T0[gb].(func(*base.Module, int32, int32, int32) int32)(m, af, G, f8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bx
	if bx == 0 {
		goto J
	}
	kT = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	ag = bx
	gd = kT
	goto cU
cV:
	by = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	ge = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ge {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = ge + 1
dc:
	gf = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gf {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = gf + 1
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bz
	gg = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gg {
		goto bh
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gh
	if gh != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bh:
	aX = bz
	gi = b + 4
	au = by
	gj = 1
	goto cW
cZ:
	gw = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gw {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = gw + 1
de:
	cF = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	gx = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < gx {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = gx + 1
df:
	kX = m.Env.PyException_GetTraceback(m, ah)
	a = m.M
	ai = ah
	s = cF
	t = kX
	goto c0
c1:
	gz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gz
	gA = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[52])))
	cG = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[64])))
	k3 = *(*int32)(unsafe.Add(a, uint32(cG)+12))
	aZ = m.Env.X_PyDict_GetItem_KnownHash(m, k2, cG, k3)
	a = m.M
	if aZ == gz {
		goto dg
	}
	gB = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < gB {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gB + 1
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aZ
	H = aZ
	goto be
dg:
	gC = m.Env.PyErr_Occurred(m)
	a = m.M
	if gC == 0 {
		goto bi
	}
	k4 = m.G15
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	k6 = m.Env.PyErr_GivenExceptionMatches(m, gC, k5)
	a = m.M
	if k6 != 0 {
		goto di
	}
	ak = 613
	goto e
bi:
	cH = Fn7352(m, cG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cH
	if cH != 0 {
		H = cH
		goto be
	}
	ak = 613
	goto e
di:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bi
da:
	av = *(*int32)(unsafe.Add(a, uint32(H)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(H)+8))
	gF = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gF {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = gF + 1
dj:
	gG = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < gG {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = gG + 1
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aw
	cK = 1
	cL = b + 4
	gH = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gH {
		I = av
		aj = aw
		bB = cL
		bC = cK
		goto P
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gI
	if gI != 0 {
		I = av
		aj = aw
		bB = cL
		bC = cK
		goto P
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	I = av
	aj = aw
	bB = cL
	bC = cK
	goto P
db:
	bD = 613
	bE = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bE == 0 {
		ak = bD
		goto e
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < g0 {
		ak = bD
		goto e
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = g1
	if g1 != 0 {
		ak = bD
		goto e
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	ak = bD
	goto e
c6:
	hz = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hz {
		l = bH
		n = c
		o = bI
		p = d
		goto b
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hA
	if hA != 0 {
		l = bH
		n = c
		o = bI
		p = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	l = bH
	n = c
	o = bI
	p = d
	goto b
c5:
	if ax == 0 {
		goto U
	}
	hj = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hj {
		goto U
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hk
	if hk != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
U:
	hl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = hl
	if ay == hl {
		goto V
	}
	hm = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < hm {
		goto V
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = hn
	if hn != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
V:
	ho = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ho
	if az == ho {
		goto W
	}
	hp = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < hp {
		goto W
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = hq
	if hq != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
W:
	hr = *(*int32)(unsafe.Add(a, uint32(bA)+92))
	bJ = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ai
	hs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = hs
	if bJ == hs {
		goto X
	}
	ht = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < ht {
		goto X
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = hu
	if hu != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
X:
	if s == 0 {
		goto Y
	}
	hv = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hv {
		goto Y
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hw
	if hw != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Y:
	if t == 0 {
		e = c
		f = d
		goto c
	}
	hx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hx {
		e = c
		f = d
		goto c
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hy
	if hy != 0 {
		e = c
		f = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	e = c
	f = d
	goto c
c2:
	lg = m.G1
	lh = m.Env.Py_EnterRecursiveCall(m, lg+9520)
	a = m.M
	if lh != 0 {
		goto bj
	}
	g6 = m.T0[g5].(func(*base.Module, int32, int32, int32) int32)(m, h, al, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if g6 != 0 {
		v = g6
		goto a3
	}
	li = m.Env.PyErr_Occurred(m)
	a = m.M
	if li != 0 {
		goto bj
	}
	lj = m.G1
	lk = m.G16
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	m.Env.PyErr_SetString(m, ll, lj+36487)
	a = m.M
bj:
	v = 0
	goto a3
c3:
	lq = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	cM = lq
	goto c4
bS:
	ie = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[52])))
	cZ = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[63])))
	lR = *(*int32)(unsafe.Add(a, uint32(cZ)+12))
	a4 = m.Env.X_PyDict_GetItem_KnownHash(m, lQ, cZ, lR)
	a = m.M
	if a4 == 0 {
		goto dl
	}
	ig = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ig {
		c1 = a4
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = ig + 1
	c1 = a4
bk:
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c2
	c9 = c1
	aC = c2
	aD = e
	aE = f
	aF = c2
	goto ar
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	cO = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cO {
		hI = cO
		goto dm
	}
	hH = cO + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = hH
	hI = hH
dm:
	lz = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 1 <= lz {
		goto dn
	}
	cX = l0
	cY = hI
	ib = 0
do:
	if 1073741823 < cY {
		goto bl
	}
	ic = cY + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = ic
	if ic != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	id = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < id {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = id + 1
dp:
	c9 = i
	aC = i
	aD = e
	aE = f
	aF = ib
	goto ar
dn:
	hJ = 0
	hK = l0
	a1 = hJ
	cP = 16
	hL = hJ
dq:
	y = *(*int32)(unsafe.Add(a, uint32(hK+cP)))
	hM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hM {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = hM + 1
dr:
	if a1 == 0 {
		goto Z
	}
	hN = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < hN {
		goto Z
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = hO
	if hO != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
Z:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cQ
	hP = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[52])))
	cR = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[63])))
	lB = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	a2 = m.Env.X_PyDict_GetItem_KnownHash(m, lA, cR, lB)
	a = m.M
	if a2 == cQ {
		goto ds
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < hQ {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = hQ + 1
dt:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a2
	am = a2
du:
	lF = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[66])))
	lG = *(*int32)(unsafe.Add(a, uint32(am)+4))
	hU = *(*int32)(unsafe.Add(a, uint32(lG)+72))
	if hU == 0 {
		goto dv
	}
	lH = m.T0[hU].(func(*base.Module, int32, int32) int32)(m, am, hT)
	a = m.M
	C = lH
dw:
	cT = 627
	if C != 0 {
		goto dx
	}
	a8 = 0
	a9 = i
	ba = e
	bb = cT
	bc = f
	bd = y
	goto g
dy:
	lP = *(*int32)(unsafe.Add(a, uint32(bP)))
	cX = bP
	cY = lP
	ib = y
	goto do
ds:
	hR = m.Env.PyErr_Occurred(m)
	a = m.M
	if hR == 0 {
		goto bm
	}
	lC = m.G15
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	lE = m.Env.PyErr_GivenExceptionMatches(m, hR, lD)
	a = m.M
	if lE != 0 {
		goto dz
	}
	hS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = hS
	ao = hS
	bS = i
	bT = e
	bU = 627
	bV = f
	bW = y
	goto k
bm:
	cS = Fn7352(m, cR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cS
	if cS != 0 {
		am = cS
		goto du
	}
	ao = 0
	bS = i
	bT = e
	bU = 627
	bV = f
	bW = y
	goto k
dz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bm
dv:
	lI = m.Env.PyObject_GetAttr(m, am, hT)
	a = m.M
	C = lI
	goto dw
dx:
	hV = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hV {
		goto bn
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = hW
	if hW != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bn:
	hX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = hX
	lJ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	lK = m.G28
	if lJ == lK {
		goto dA
	}
	an = C
	bK = hX
	bL = -2147483647
	bM = b + 8
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bK
	lL = Fn7342(m, an, bM, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = lL
	bN = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bN == 0 {
		goto ab
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < h2 {
		goto ab
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = h3
	if h3 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	h4 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < h4 {
		goto bo
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = h5
	if h5 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bo:
	cW = 0
	J = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if J == cW {
		a8 = cW
		a9 = i
		ba = e
		bb = cT
		bc = f
		bd = y
		goto g
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if h6 <= bO {
		goto bp
	}
	if bO <= h6>>1 {
		goto bp
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < h7 {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = h7 + 1
dB:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bO + 1
	lM = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(lM+bO<<2))) = J
dC:
	h8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < h8 {
		goto bq
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = h9
	if h9 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	ia = hL + 1
	bP = *(*int32)(unsafe.Add(a, uint32(b)+16))
	lO = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	if ia < lO {
		hK = bP
		a1 = y
		cP = cP + 4
		hL = ia
		goto dq
	}
	goto dy
dA:
	aB = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aB
	a3 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	hY = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < hY {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = hY + 1
dD:
	hZ = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < hZ {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = hZ + 1
dE:
	cU = 2
	cV = b + 4
	h0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < h0 {
		an = a3
		bK = aB
		bL = cU
		bM = cV
		goto aa
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = h1
	if h1 != 0 {
		an = a3
		bK = aB
		bL = cU
		bM = cV
		goto aa
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	an = a3
	bK = aB
	bL = cU
	bM = cV
	goto aa
bp:
	lN = m.Env.PyList_Append(m, i, J)
	a = m.M
	if lN == -1 {
		a8 = cW
		a9 = i
		ba = e
		bb = cT
		bc = f
		bd = y
		goto g
	}
	goto dC
dl:
	ih = m.Env.PyErr_Occurred(m)
	a = m.M
	if ih == 0 {
		goto br
	}
	lS = m.G15
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	lU = m.Env.PyErr_GivenExceptionMatches(m, ih, lT)
	a = m.M
	if lU != 0 {
		goto dF
	}
	ii = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ii
	l = ii
	n = e
	o = 630
	p = f
	goto b
br:
	c0 = Fn7352(m, cZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c0
	if c0 != 0 {
		c1 = c0
		goto bk
	}
	l = 0
	n = e
	o = 630
	p = f
	goto b
dF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto br
}
func Fn9826(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, gb, b, bd, be, bf, b0, bg, b1, bh, b2, bi, b3, bj, b4, gc int32
	var gd, b5, ge, b6, gf, b7, aA, b8, gg, b9, gh, ca, aB, cb, gi, cc int32
	var gj, cd, aC, gk, bk, gl, bl, aD, ce, cf, aE, cg, ch, ci, aF, cj int32
	var bm, bn, bo, bp, ck, bq, cl, gm, cm, gn, cn, br, gp, co, gq, cp int32
	var bs, gr, cq, gs, cr, ae, gt, cs, ct, gu, gv, gw, G, af, H, cu int32
	var d, o, gx, cv, gy, cw, gz, gA, j, gB, gC, gD, gE, cx, cy, cz int32
	var cA, cB, bt, gF, gG, aG, gH, gI, ag, T, cC, cD, gJ, cE, gK, cF int32
	var gL, gM, k, gN, gO, gP, gQ, cG, cH, cI, cJ, cK, bu, gR, gS, aH int32
	var gT, gU, ah, U, cL, cM, cN, gV, bv, gW, ai, cO, cP, gX, gY, gZ int32
	var cQ, bw, I, g0, cR, g1, cS, g2, g3, p, V, cT, cU, g4, cV, g5 int32
	var cW, g6, g7, J, g8, g9, aI, bx, cX, cY, cZ, c0, c1, aj, q, c2 int32
	var ha, B, c3, c, c4, c5, c6, c7, c8, c9, da, db, ak, dc, al, hb int32
	var hc, r, dd, de, hd, he, hf, hg, df, am, dg, dh, e, f, di, dj int32
	var dk, dl, dm, dn, do, hh, dp, hi, hj, dq, dr, ds, dt, du, hk, dv int32
	var hl, hm, dw, dx, dy, hn, ho, dz, aJ, dA, dB, dC, dD, hp, hq, dE int32
	var hr, dF, hs, ht, dG, dH, hu, dI, hv, dJ, hw, hx, C, hy, dK, hz int32
	var dL, hA, hB, dM, dN, dO, hC, hD, dP, hE, dQ, hF, hG, dR, dS, hH int32
	var dT, hI, dU, hJ, hK, D, hL, dV, hM, dW, hN, hO, dX, dY, dZ, by int32
	var hP, d0, aK, bz, hQ, hR, hS, d1, d2, hT, hU, g, bA, d3, hV, d4 int32
	var d5, K, hW, d6, d7, d8, h, d9, hX, ea, eb, L, ec, ed, ee, aL int32
	var hY, N, ef, hZ, aM, aN, eg, eh, ei, ej, an, ek, el, W, em, O int32
	var en, eo, ep, eq, er, es, et, aO, eu, ev, h0, h1, bB, l, ew, ex int32
	var h2, h3, i, bC, h4, h5, y, h6, h7, aP, bD, ey, ez, eA, eB, ao int32
	var bE, eC, eD, eE, X, eF, eG, eH, eI, eJ, aQ, aR, h8, h9, E, eK int32
	var ia, eL, ib, eM, ic, id, s, eN, eO, ie, ig, aS, aT, eP, eQ, eR int32
	var eS, ap, bF, eT, eU, ih, ii, aq, eV, eW, eX, ij, ik, bG, bH, bI int32
	var eY, bJ, bK, Y, ar, z, eZ, e0, e1, e2, il, im, in, io, e3, e4 int32
	var aU, ip, iq, ir, is, it, as, e5, e6, iu, iv, bL, e7, e8, iw, aV int32
	var aW, ix, iy, iz, e9, fa, bM, fb, fc, F, P, iA, iB, fd, fe, bN int32
	var bO, bP, at, A, ff, fg, fh, fi, iC, iD, iE, iF, iG, bQ, fj, fk int32
	var iH, bR, iI, iJ, iK, bS, iL, iM, iN, iO, bT, iP, iQ, iR, iS, au int32
	var fl, fm, fn, fo, iT, iU, bU, fp, fq, iV, iW, n, t, u, fr, fs int32
	var bV, iX, iY, iZ, aX, aY, ft, fu, fv, v, w, x, Z, aa, ab, ac int32
	var aZ, fw, fx, fy, fz, fA, fB, bW, bX, bY, fC, a0, fD, fE, a1, fF int32
	var fG, fH, bZ, av, aw, ax, ay, fI, fJ, Q, R, S, fK, fL, fM, fN int32
	var a2, fO, fP, a3, fQ, fR, a4, fS, fT, a5, fU, fV, a6, fW, fX, fY int32
	var a7, i0, i1, i2, a8, fZ, f0, a9, f1, f2, ba, f3, f4, bb, f5, f6 int32
	var bc, f7, f8, f9, az int32
	var ga, i3, i4, i5 int64
	_, _, _ = gt, gw, i2
	ad = 0
	gb = m.G0
	b = gb - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ad
	ga = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ga
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ga
	bd = m.G1
	i3 = *(*int64)(unsafe.Add(a, uint32(bd)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(bd)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(bd)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i5
	if l3 == ad {
		goto F
	}
	be = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if be < 0 {
		goto k
	}
	if be == 0 {
		goto F
	}
	switch l2 {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		goto I
	case 3:
		goto J
	case 4:
		goto K
	case 5:
		goto aM
	default:
	}
aN:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ae + 43508
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ae + 18628
	gt = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aO
	}
	cs = ae + 4318
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cs
	if l2 < 2 {
		goto aQ
	}
	ct = 5
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ct
	gu = m.G13
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = m.Env.PyErr_Format(m, gv, ae+88888, b)
	a = m.M
g:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a9 == 0 {
		goto l
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < f1 {
		goto l
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = f2
	if f2 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
l:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ba == 0 {
		goto m
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < f3 {
		goto m
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = f4
	if f4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
m:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bb == 0 {
		goto n
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < f5 {
		goto n
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = f6
	if f6 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
n:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bc == 0 {
		goto o
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < f7 {
		goto o
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = f8
	if f8 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
o:
	f9 = m.G1
	Fn9467(m, f9+43279, 2000, f9+2593)
	a = m.M
	az = 0
h:
	m.G0 = b + 160
	return az
k:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if a8 == 0 {
		goto g
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fZ {
		goto g
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = f0
	if f0 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	goto g
L:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = fY
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	a7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a7 + 43508
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a7 + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a7 + 18628
	i0 = m.G13
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	i2 = m.Env.PyErr_Format(m, i1, a7+88888, b+32)
	a = m.M
	goto k
e:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+100))
	d = *(*int32)(unsafe.Add(a, uint32(b)+96))
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = o
	gx = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[70])))
	gy = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(gy)+72))
	if cw == o {
		goto aS
	}
	gz = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, d, cv)
	a = m.M
	j = gz
aT:
	if j != 0 {
		goto aU
	}
	e = 0
	f = 2004
a:
	di = 0
	Z = di
	aa = e
	ab = di
	ac = f
f:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aZ == 0 {
		goto p
	}
	fw = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fw {
		goto p
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fx
	if fx != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
p:
	bW = Z
	bX = aa
	bY = ab
	fC = ac
aV:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if a0 == 0 {
		goto q
	}
	fD = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fD {
		goto q
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fE
	if fE != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
q:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if a1 == 0 {
		goto r
	}
	fF = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fF {
		goto r
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fG
	if fG != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
r:
	fH = m.G1
	Fn9467(m, fH+43279, fC, fH+2593)
	a = m.M
	bZ = 0
	if bW == bZ {
		Q = bZ
		R = bX
		S = bY
		goto s
	}
	av = bZ
	aw = bW
	ax = bX
	ay = bY
M:
	fI = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fI {
		Q = av
		R = ax
		S = ay
		goto s
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fJ
	if fJ != 0 {
		Q = av
		R = ax
		S = ay
		goto s
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	Q = av
	R = ax
	S = ay
s:
	if S == 0 {
		goto t
	}
	fK = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fK {
		goto t
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fL
	if fL != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
t:
	if R == 0 {
		goto u
	}
	fM = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fM {
		goto u
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fN
	if fN != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
u:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if a2 == 0 {
		goto v
	}
	fO = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fO {
		goto v
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fP
	if fP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
v:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a3 == 0 {
		goto w
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fQ {
		goto w
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fR
	if fR != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
w:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a4 == 0 {
		goto x
	}
	fS = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fS {
		goto x
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fT
	if fT != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
x:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a5 == 0 {
		goto y
	}
	fU = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fU {
		goto y
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fV
	if fV != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
y:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a6 == 0 {
		az = Q
		goto h
	}
	fW = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fW {
		az = Q
		goto h
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fX
	if fX != 0 {
		az = Q
		goto h
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	az = Q
	goto h
F:
	bl = 0
	switch l2 + -2 {
	case 0:
		bm = ad
		bn = bl
		bo = bl
		goto N
	case 1:
		ch = ad
		ci = bl
		goto O
	case 2:
		cf = ad
		goto P
	case 3:
		goto aW
	default:
		goto aN
	}
G:
	gc = m.G1
	gd = Fn9620(m, l3, l1+l2<<2, b+64, b+96, l2, be, gc+43508)
	a = m.M
	if gd < 0 {
		goto k
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if b5 != 0 {
		aA = b5
		goto aX
	}
	ge = m.G5
	b6 = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1073741823 < b6 {
		goto aY
	}
	gf = m.G5
	*(*int32)(unsafe.Add(a, uint32(gf))) = b6 + 1
aY:
	b7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b7
	aA = b7
aX:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if b8 != 0 {
		aB = b8
		goto aZ
	}
	gg = m.G5
	b9 = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < b9 {
		goto a0
	}
	gh = m.G5
	*(*int32)(unsafe.Add(a, uint32(gh))) = b9 + 1
a0:
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ca
	aB = ca
aZ:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cb != 0 {
		aC = cb
		goto a1
	}
	gi = m.G5
	cc = *(*int32)(unsafe.Add(a, uint32(gi)))
	if 1073741823 < cc {
		goto a2
	}
	gj = m.G5
	*(*int32)(unsafe.Add(a, uint32(gj))) = cc + 1
a2:
	cd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cd
	aC = cd
a1:
	if 1 < uint32(l2) {
		G = aC
		af = aA
		H = aB
		goto e
	}
	gk = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if gk == 0 {
		fY = l2
		goto L
	}
	bk = l2 + 1
	if bk == 2 {
		G = aC
		af = aA
		H = aB
		goto e
	}
	gl = *(*int32)(unsafe.Add(a, uint32(b+96+bk<<2)))
	if gl == 0 {
		fY = bk
		goto L
	}
	G = aC
	af = aA
	H = aB
	goto e
H:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)))
	b4 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < b4 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = b4 + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bj
	goto G
I:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < b3 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = b3 + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bi
	goto H
J:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < b2 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = b2 + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bh
	goto I
K:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < b1 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = b1 + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bg
	goto J
aM:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < b0 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = b0 + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bf
	goto K
N:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ck {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = ck + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(l1)))
	cl = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cl {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cl + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bq
	if bn != 0 {
		br = bn
		goto ba
	}
	gm = m.G5
	cm = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < cm {
		goto bb
	}
	gn = m.G5
	*(*int32)(unsafe.Add(a, uint32(gn))) = cm + 1
bb:
	cn = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cn
	br = cn
ba:
	if bo != 0 {
		bs = bo
		goto bc
	}
	gp = m.G5
	co = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < co {
		goto bd
	}
	gq = m.G5
	*(*int32)(unsafe.Add(a, uint32(gq))) = co + 1
bd:
	cp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cp
	bs = cp
bc:
	if bm != 0 {
		G = bm
		af = br
		H = bs
		goto e
	}
	gr = m.G5
	cq = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < cq {
		goto be
	}
	gs = m.G5
	*(*int32)(unsafe.Add(a, uint32(gs))) = cq + 1
be:
	cr = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cr
	G = cr
	af = br
	H = bs
	goto e
O:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cj {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cj + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aF
	bm = ch
	bn = aF
	bo = ci
	goto N
P:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cg {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = cg + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aE
	ch = cf
	ci = aE
	goto O
aW:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ce {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = ce + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aD
	cf = aD
	goto P
aO:
	cs = ae + 5029
	goto aP
aQ:
	ct = 2
	goto aR
aS:
	gA = m.Env.PyObject_GetAttr(m, d, cv)
	a = m.M
	j = gA
	goto aT
Q:
	fB = 0
	bW = fz
	bX = fB
	bY = fB
	fC = fA
	goto aV
R:
	fz = 0
	fA = fy
	goto Q
b:
	Z = v
	aa = w
	ab = 0
	ac = x
	goto f
z:
	ft = m.G5
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < fu {
		av = ft
		aw = c
		ax = aX
		ay = aY
		goto M
	}
	fv = m.G5
	*(*int32)(unsafe.Add(a, uint32(fv))) = fu + 1
	av = fv
	aw = c
	ax = aX
	ay = aY
	goto M
S:
	v = t
	w = 0
	x = u
	goto b
bi:
	Fn9445(m, bN)
	a = m.M
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bV
	Fn9445(m, bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bV
	Fn9445(m, bP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bV
	iX = *(*int32)(unsafe.Add(a, uint32(b)+144))
	iY = *(*int32)(unsafe.Add(a, uint32(b)+140))
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn9469(m, aO, iX, iY, iZ)
	a = m.M
	aX = F
	aY = O
	goto z
c:
	fr = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fr {
		goto S
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fs
	if fs != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	v = t
	w = 0
	x = u
	goto b
T:
	dk = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dk {
		goto U
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dl
	if dl != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
U:
	if dj == 0 {
		goto bj
	}
	dm = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[77])))
	do = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[78])))
	hh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(hh)+76))
	if dp == 0 {
		goto bk
	}
	hi = m.T0[dp].(func(*base.Module, int32, int32, int32) int32)(m, c, do, dn)
	a = m.M
	dq = hi
bl:
	dr = 0
	if dr <= dq {
		goto bm
	}
	v = c
	w = dr
	x = 2016
	goto b
aU:
	gB = m.G11
	if j == gB {
		goto V
	}
	gC = m.G12
	if j == gC {
		goto V
	}
	gD = m.G5
	if j != gD {
		goto bn
	}
V:
	gE = m.G11
	cz = base.B2i32(j == gE)
bo:
	cA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cA {
		goto W
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cB
	if cB != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
W:
	if cz != 0 {
		goto bp
	}
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bt
	gF = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gG
	aG = 2005
	gH = m.G38
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	ag = Fn9476(m, gI, b+68, -2147483647)
	a = m.M
	if ag == bt {
		e = bt
		f = aG
		goto a
	}
	T = 0
	Fn9517(m, ag, T, T, T)
	a = m.M
	cC = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cC {
		e = T
		f = aG
		goto a
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cD
	if cD != 0 {
		e = T
		f = aG
		goto a
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	e = T
	f = aG
	goto a
bn:
	cx = 0
	cy = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if cx <= cy {
		cz = cy
		goto bo
	}
	n = j
	t = cx
	u = 2004
	goto c
bp:
	gJ = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[71])))
	gK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(gK)+72))
	if cF == 0 {
		goto bq
	}
	gL = m.T0[cF].(func(*base.Module, int32, int32) int32)(m, d, cE)
	a = m.M
	k = gL
br:
	if k != 0 {
		goto bs
	}
	e = 0
	f = 2007
	goto a
bq:
	gM = m.Env.PyObject_GetAttr(m, d, cE)
	a = m.M
	k = gM
	goto br
bs:
	gN = m.G11
	if k == gN {
		goto X
	}
	gO = m.G12
	if k == gO {
		goto X
	}
	gP = m.G5
	if k != gP {
		goto bt
	}
X:
	gQ = m.G11
	cI = base.B2i32(k == gQ)
bu:
	cJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cJ {
		goto Y
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cK
	if cK != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Y:
	if cI == 0 {
		goto bv
	}
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bu
	gR = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gS
	aH = 2008
	gT = m.G38
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	ah = Fn9476(m, gU, b+68, -2147483647)
	a = m.M
	if ah == bu {
		e = bu
		f = aH
		goto a
	}
	U = 0
	Fn9517(m, ah, U, U, U)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cL {
		e = U
		f = aH
		goto a
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cM
	if cM != 0 {
		e = U
		f = aH
		goto a
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	e = U
	f = aH
	goto a
bt:
	cG = 0
	cH = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if cG <= cH {
		cI = cH
		goto bu
	}
	n = k
	t = cG
	u = 2007
	goto c
bv:
	cN = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[72])))
	bv = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[73])))
	gW = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, gV, bv, gW)
	a = m.M
	if ai == 0 {
		goto bw
	}
	cO = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cO {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = cO + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ai
	I = ai
by:
	g0 = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[74])))
	g1 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(g1)+72))
	if cS == 0 {
		goto bz
	}
	g2 = m.T0[cS].(func(*base.Module, int32, int32) int32)(m, I, cR)
	a = m.M
	p = g2
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = p
	V = 2012
	if p != 0 {
		goto bB
	}
	e = 0
	f = V
	goto a
bw:
	cP = m.Env.PyErr_Occurred(m)
	a = m.M
	if cP == 0 {
		goto Z
	}
	gX = m.G15
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = m.Env.PyErr_GivenExceptionMatches(m, cP, gY)
	a = m.M
	if gZ != 0 {
		goto bC
	}
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cQ
	fz = cQ
	fA = 2012
	goto Q
Z:
	bw = Fn9486(m, bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bw
	if bw != 0 {
		I = bw
		goto by
	}
	fy = 2012
	goto R
bC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Z
bz:
	g3 = m.Env.PyObject_GetAttr(m, I, cR)
	a = m.M
	p = g3
	goto bA
bB:
	cT = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cT {
		goto aa
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cU
	if cU != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aa:
	g4 = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[75])))
	g5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(g5)+72))
	if cW == 0 {
		goto bD
	}
	g6 = m.T0[cW].(func(*base.Module, int32, int32) int32)(m, d, cV)
	a = m.M
	J = g6
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = J
	if J != 0 {
		goto bF
	}
	fy = 2013
	goto R
bD:
	g7 = m.Env.PyObject_GetAttr(m, d, cV)
	a = m.M
	J = g7
	goto bE
bF:
	g8 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	g9 = m.G28
	if g8 == g9 {
		goto bG
	}
	c1 = b + 64 | 4
	aj = p
	q = 0
	c2 = -2147483646
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	ha = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = B
	if B == 0 {
		goto bI
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < c3 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = c3 + 1
bJ:
	c = m.Env.PyObject_Vectorcall(m, aj, c1, c2, B)
	a = m.M
	if q == 0 {
		goto A
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c4 {
		goto A
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c5
	if c5 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
A:
	c6 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c6 {
		goto ab
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = c7
	if c7 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	c8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < c8 {
		goto ac
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = c9
	if c9 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	da = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < da {
		goto ad
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = db
	if db != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ad:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ak
	if c == ak {
		Z = ak
		aa = ak
		ab = ak
		ac = V
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c
	dc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dc {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dc + 1
bK:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = al
	hb = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	r = m.Env.PyObject_VectorcallMethod(m, hc, b+64, int32(-2147483647), al)
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dd {
		goto ae
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = de
	if de != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	if r != 0 {
		goto bL
	}
	v = c
	w = al
	x = 2015
	goto b
bG:
	aI = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < cX {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = cX + 1
bM:
	cY = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cY {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = cY + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aI
	cZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cZ {
		goto af
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c0
	if c0 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
af:
	c1 = b + 64
	aj = aI
	q = bx
	c2 = 3
	goto bH
bI:
	am = 0
	if q == am {
		e = am
		f = V
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dg {
		e = am
		f = V
		goto a
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dh
	if dh != 0 {
		e = am
		f = V
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	e = am
	f = V
	goto a
bL:
	hd = m.G11
	if r == hd {
		goto ag
	}
	he = m.G12
	if r == he {
		goto ag
	}
	hf = m.G5
	if r != hf {
		goto bO
	}
ag:
	hg = m.G11
	dj = base.B2i32(r == hg)
	goto T
bO:
	df = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if 0 <= df {
		dj = df
		goto T
	}
	n = r
	t = c
	u = 2015
	goto c
bj:
	hp = m.G5
	if H == hp {
		goto bP
	}
	hq = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[82])))
	hr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(hr)+76))
	if dF == 0 {
		goto bQ
	}
	hs = m.T0[dF].(func(*base.Module, int32, int32, int32) int32)(m, c, dE, H)
	a = m.M
	dG = hs
bR:
	dH = 0
	if dH <= dG {
		goto i
	}
	Z = c
	aa = 0
	ab = dH
	ac = 2021
	goto f
bk:
	hj = m.Env.PyObject_SetAttr(m, c, do, dn)
	a = m.M
	dq = hj
	goto bl
bm:
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[77])))
	du = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[83])))
	hk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(hk)+76))
	if dv == 0 {
		goto bS
	}
	hl = m.T0[dv].(func(*base.Module, int32, int32, int32) int32)(m, c, du, dt)
	a = m.M
	dw = hl
bT:
	dx = 0
	if dx <= dw {
		goto bU
	}
	v = c
	w = dx
	x = 2017
	goto b
bS:
	hm = m.Env.PyObject_SetAttr(m, c, du, dt)
	a = m.M
	dw = hm
	goto bT
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d
	dy = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dy {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dy + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	hn = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	dz = 0
	aJ = m.Env.PyObject_VectorcallMethod(m, ho, b+64, int32(-2147483646), dz)
	a = m.M
	dA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dA {
		goto ah
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dB
	if dB != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	if aJ == 0 {
		v = c
		w = dz
		x = 2018
		goto b
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dC {
		goto ai
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dD
	if dD != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ai:
	aX = 0
	aY = 0
	goto z
i:
	hC = m.G5
	if G == hC {
		goto bW
	}
	hD = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[85])))
	hE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(hE)+76))
	if dQ == 0 {
		goto bX
	}
	hF = m.T0[dQ].(func(*base.Module, int32, int32, int32) int32)(m, c, dP, G)
	a = m.M
	dR = hF
bY:
	dS = 0
	if dS <= dR {
		goto j
	}
	v = c
	w = dS
	x = 2026
	goto b
bP:
	hu = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[86])))
	hv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(hv)+72))
	if dJ == 0 {
		goto bZ
	}
	hw = m.T0[dJ].(func(*base.Module, int32, int32) int32)(m, d, dI)
	a = m.M
	C = hw
b0:
	if C != 0 {
		goto b1
	}
	v = c
	w = al
	x = 2023
	goto b
bQ:
	ht = m.Env.PyObject_SetAttr(m, c, dE, H)
	a = m.M
	dG = ht
	goto bR
bZ:
	hx = m.Env.PyObject_GetAttr(m, d, dI)
	a = m.M
	C = hx
	goto b0
b1:
	hy = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[82])))
	hz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(hz)+76))
	if dL == 0 {
		goto b2
	}
	hA = m.T0[dL].(func(*base.Module, int32, int32, int32) int32)(m, c, dK, C)
	a = m.M
	dM = hA
b3:
	if 0 <= dM {
		goto b4
	}
	n = C
	t = c
	u = 2023
	goto c
b2:
	hB = m.Env.PyObject_SetAttr(m, c, dK, C)
	a = m.M
	dM = hB
	goto b3
b4:
	dN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dN {
		goto i
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dO
	if dO != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	by = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hP
	d0 = b + 68
	aK = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[88])))
	bz = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	hQ = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[89])))
	if bz != hQ {
		goto b5
	}
	d1 = 24
b6:
	d2 = *(*int32)(unsafe.Add(a, uint32(aK+d1)))
	if d2 == 0 {
		goto aj
	}
	hT = m.T0[d2].(func(*base.Module, int32, int32, int32, int32) int32)(m, aK, d0, -2147483646, 0)
	a = m.M
	g = hT
b7:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bA
	d3 = 2030
	if g == bA {
		v = c
		w = bA
		x = d3
		goto b
	}
	hV = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[90])))
	K = m.Env.X_PyType_Lookup(m, d4, d5)
	a = m.M
	if K == 0 {
		goto b8
	}
	hW = *(*int32)(unsafe.Add(a, uint32(K)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(hW)+136))
	if d6 != 0 {
		goto b9
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < d7 {
		h = K
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = d7 + 1
	h = K
ak:
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d9
	hX = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[91])))
	L = m.Env.X_PyType_Lookup(m, ea, eb)
	a = m.M
	if L == d9 {
		goto ca
	}
	ec = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+136))
	if ed != 0 {
		goto cb
	}
	ee = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ee {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ee + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = L
	N = L
	ef = ec
cd:
	hZ = m.G28
	if ef == hZ {
		goto ce
	}
	an = N
	ek = b + 68
	el = -2147483648
	W = 0
cf:
	em = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	O = Fn9476(m, an, ek, el)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = O
	if W == em {
		goto B
	}
	en = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < en {
		goto B
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eo
	if eo != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	ep = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ep {
		goto al
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = eq
	if eq != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
al:
	er = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = er
	if O == er {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	es = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < es {
		goto am
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = et
	if et != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
am:
	aO = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn9464(m, aO, b+144, b+140, b+136)
	a = m.M
	eu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eu {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eu + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	ev = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h0
	h1 = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bB = 0
	l = m.Env.PyObject_VectorcallMethod(m, h1, b+64, int32(-2147483645), bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = l
	ew = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ew {
		goto an
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ex
	if ex != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
an:
	if l != 0 {
		goto ch
	}
	F = bB
	P = 0
d:
	Fn9445(m, P)
	a = m.M
	iA = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn9445(m, iA)
	a = m.M
	iB = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn9445(m, iB)
	a = m.M
	fd = 2030
	fe = m.G1
	Fn9467(m, fe+43279, fd, fe+2593)
	a = m.M
	Fn9468(m, aO, b+156, b+152, b+148)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bP
	at = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if at == 0 {
		goto D
	}
	A = Fn9518(m, h, at, 0)
	a = m.M
	ff = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ff {
		goto ao
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fg
	if fg != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ao:
	fh = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fh {
		goto ap
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fi
	if fi != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ap:
	if A == 0 {
		goto D
	}
	iC = m.G11
	if A == iC {
		goto aq
	}
	iD = m.G12
	if A == iD {
		goto aq
	}
	iE = m.G5
	if A != iE {
		goto ci
	}
aq:
	iF = m.G11
	bQ = base.B2i32(A == iF)
cj:
	fj = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fj {
		goto ar
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fk
	if fk != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ar:
	if bQ < 0 {
		goto D
	}
	if bQ != 0 {
		goto bi
	}
	iH = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn9508(m, iH, bN, bO, bP)
	a = m.M
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bR
D:
	iI = *(*int32)(unsafe.Add(a, uint32(b)+144))
	iJ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	iK = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn9469(m, aO, iI, iJ, iK)
	a = m.M
	Z = c
	aa = F
	ab = O
	ac = fd
	goto f
bW:
	hH = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[94])))
	hI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(hI)+72))
	if dU == 0 {
		goto ck
	}
	hJ = m.T0[dU].(func(*base.Module, int32, int32) int32)(m, d, dT)
	a = m.M
	D = hJ
cl:
	if D != 0 {
		goto cm
	}
	v = c
	w = al
	x = 2028
	goto b
bX:
	hG = m.Env.PyObject_SetAttr(m, c, dP, G)
	a = m.M
	dR = hG
	goto bY
ck:
	hK = m.Env.PyObject_GetAttr(m, d, dT)
	a = m.M
	D = hK
	goto cl
cm:
	hL = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[85])))
	hM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(hM)+76))
	if dW == 0 {
		goto cn
	}
	hN = m.T0[dW].(func(*base.Module, int32, int32, int32) int32)(m, c, dV, D)
	a = m.M
	dX = hN
co:
	if 0 <= dX {
		goto cp
	}
	n = D
	t = c
	u = 2028
	goto c
cn:
	hO = m.Env.PyObject_SetAttr(m, c, dV, D)
	a = m.M
	dX = hO
	goto co
cp:
	dY = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dY {
		goto j
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dZ
	if dZ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto j
aj:
	hU = m.Env.PyObject_VectorcallDict(m, aK, d0, int32(-2147483646), int32(0))
	a = m.M
	g = hU
	goto b7
b5:
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+85)))
	if hR&8 == 0 {
		goto aj
	}
	hS = *(*int32)(unsafe.Add(a, uint32(bz)+28))
	d1 = hS
	goto b6
as:
	n = g
	t = c
	u = 2030
	goto c
b8:
	iV = m.G4
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	m.Env.PyErr_SetObject(m, iW, d5)
	a = m.M
	goto as
b9:
	d8 = m.T0[d6].(func(*base.Module, int32, int32, int32) int32)(m, K, g, d4)
	a = m.M
	if d8 == 0 {
		goto as
	}
	h = d8
	goto ak
C:
	bU = 2030
	fp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fp {
		n = g
		t = c
		u = bU
		goto c
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fq
	if fq != 0 {
		n = g
		t = c
		u = bU
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	n = g
	t = c
	u = bU
	goto c
ca:
	iT = m.G4
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	m.Env.PyErr_SetObject(m, iU, eb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	goto C
cb:
	aL = m.T0[ed].(func(*base.Module, int32, int32, int32) int32)(m, L, g, ea)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aL
	if aL == 0 {
		goto C
	}
	hY = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	N = aL
	ef = hY
	goto cd
ce:
	aM = *(*int32)(unsafe.Add(a, uint32(N)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(N)+8))
	eg = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eg {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = eg + 1
cq:
	eh = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eh {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = eh + 1
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aN
	ei = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ei {
		goto at
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ej
	if ej != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
at:
	an = aN
	ek = b + 64
	el = 1
	W = aM
	goto cf
au:
	iO = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn9445(m, iO)
	a = m.M
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bT
	iP = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn9445(m, iP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bT
	iQ = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn9445(m, iQ)
	a = m.M
	iR = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[95])))
	au = Fn9518(m, h, iS, bT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = au
	fl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fl {
		goto av
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fm
	if fm != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
av:
	if au != 0 {
		goto cs
	}
	Z = c
	aa = X
	ab = O
	ac = d3
	goto f
ct:
	Fn9445(m, bJ)
	a = m.M
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bS
	Fn9445(m, bK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bS
	Fn9445(m, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bS
	iL = *(*int32)(unsafe.Add(a, uint32(b)+132))
	iM = *(*int32)(unsafe.Add(a, uint32(b)+128))
	iN = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn9469(m, aQ, iL, iM, iN)
	a = m.M
	goto au
ch:
	h2 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[90])))
	i = Fn9663(m, l, h3)
	a = m.M
	if i == 0 {
		F = bB
		P = l
		goto d
	}
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bC
	h4 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[91])))
	y = Fn9663(m, l, h5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = y
	if y == bC {
		goto aw
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	h7 = m.G28
	if h6 == h7 {
		goto cu
	}
	ao = y
	bE = bC
	eC = b + 68
	eD = -2147483648
cv:
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eE
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bE
	X = Fn9476(m, ao, eC, eD)
	a = m.M
	Fn9445(m, bE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eF {
		goto ax
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = eG
	if eG != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ax:
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eH
	if X == eH {
		goto aw
	}
	eI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eI {
		goto ay
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eJ
	if eJ != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ay:
	aQ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn9464(m, aQ, b+132, b+128, b+124)
	a = m.M
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aR
	h8 = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[96])))
	E = Fn9465(m, h9)
	a = m.M
	if E != 0 {
		goto cw
	}
	eK = 0
	bG = eK
	bH = eK
	bI = aR
az:
	Fn9445(m, bH)
	a = m.M
	Fn9445(m, bG)
	a = m.M
	Fn9445(m, bI)
	a = m.M
	eY = m.G1
	Fn9467(m, eY+43279, 2031, eY+2593)
	a = m.M
	Fn9468(m, aQ, b+148, b+152, b+156)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bK
	Y = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Y
	ar = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if ar == 0 {
		aW = Y
		goto E
	}
	z = Fn9518(m, i, ar, 0)
	a = m.M
	eZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eZ {
		goto aA
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = e0
	if e0 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aA:
	e1 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < e1 {
		goto aB
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = e2
	if e2 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aB:
	if z == 0 {
		aW = Y
		goto E
	}
	il = m.G11
	if z == il {
		goto aC
	}
	im = m.G12
	if z == im {
		goto aC
	}
	in = m.G5
	if z != in {
		goto cx
	}
aC:
	io = m.G11
	bL = base.B2i32(z == io)
cy:
	e7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < e7 {
		goto aD
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = e8
	if e8 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aD:
	if bL < 0 {
		aW = Y
		goto E
	}
	if bL != 0 {
		goto ct
	}
	iw = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn9508(m, iw, bJ, bK, Y)
	a = m.M
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aV
	aW = aV
E:
	ix = *(*int32)(unsafe.Add(a, uint32(b)+132))
	iy = *(*int32)(unsafe.Add(a, uint32(b)+128))
	iz = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn9469(m, aQ, ix, iy, iz)
	a = m.M
	F = X
	P = aW
	goto d
aw:
	bM = 0
	fb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fb {
		F = bM
		P = l
		goto d
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fc
	if fc != 0 {
		F = bM
		P = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	F = bM
	P = l
	goto d
cu:
	aP = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ey = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ey {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = ey + 1
cz:
	ez = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ez {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = ez + 1
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aP
	eA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eA {
		goto aE
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eB
	if eB != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aE:
	ao = aP
	bE = bD
	eC = b + 64
	eD = 1
	goto cv
cB:
	e9 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < e9 {
		goto aF
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fa
	if fa != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	goto au
cx:
	iv = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	bL = iv
	goto cy
cC:
	e3 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < e3 {
		goto aG
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = e4
	if e4 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aG:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aU
	ip = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn9445(m, ip)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aU
	iq = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Fn9445(m, iq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aU
	ir = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn9445(m, ir)
	a = m.M
	is = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[95])))
	as = Fn9518(m, i, it, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = as
	e5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < e5 {
		goto aH
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = e6
	if e6 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aH:
	if as != 0 {
		goto cB
	}
	iu = *(*int32)(unsafe.Add(a, uint32(b)+156))
	F = X
	P = iu
	goto d
cw:
	ia = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[97])))
	ib = *(*int32)(unsafe.Add(a, uint32(E)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(ib)+72))
	if eM == 0 {
		goto cD
	}
	ic = m.T0[eM].(func(*base.Module, int32, int32) int32)(m, E, eL)
	a = m.M
	s = ic
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = s
	if s != 0 {
		goto cF
	}
	bG = 0
	bH = E
	bI = aR
	goto az
cD:
	id = m.Env.PyObject_GetAttr(m, E, eL)
	a = m.M
	s = id
	goto cE
cF:
	eN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eN {
		goto aI
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eO
	if eO != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aI:
	ie = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ig = m.G28
	if ie == ig {
		goto cG
	}
	ap = s
	bF = 0
	eT = -2147483645
	eU = b + 64 | 4
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bF
	ih = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ii
	aq = Fn9476(m, ap, eU, eT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aq
	Fn9445(m, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	eV = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eV {
		goto aJ
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eW
	if eW != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aJ:
	eX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eX
	if aq != 0 {
		goto cC
	}
	ij = *(*int32)(unsafe.Add(a, uint32(b)+148))
	ik = *(*int32)(unsafe.Add(a, uint32(b)+156))
	bG = ik
	bH = eX
	bI = ij
	goto az
cG:
	aS = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(s)+8))
	eP = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eP {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = eP + 1
cI:
	eQ = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eQ {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = eQ + 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aT
	eR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eR {
		goto aK
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eS
	if eS != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aK:
	ap = aT
	bF = aS
	eT = 4
	eU = b + 64
	goto cH
ci:
	iG = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	bQ = iG
	goto cj
cs:
	fn = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fn {
		goto aL
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fo
	if fo != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	aX = X
	aY = O
	goto z
}
