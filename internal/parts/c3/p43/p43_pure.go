//go:build !arm64 && !amd64

package p43

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p42"
	"unsafe"
)

func Fn266(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn3854(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = cc + 58147
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cc + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cc + 21592
	mp = m.G15
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	mr = m.Env.PyErr_Format(m, mq, cc+102398, b)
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
	Fn3701(m, l9+58133, 365, l9+2189)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dy + 58147
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dy + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dy + 21592
	pR = m.G15
	pS = *(*int32)(unsafe.Add(a, uint32(pR)))
	pT = m.Env.PyErr_Format(m, pS, dy+102398, b+32)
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
	aR = Fn3687(m, mA, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aR
	fy = 419
	if aR == dQ {
		bh = dQ
		bi = fy
		goto l
	}
	cd = 0
	Fn3734(m, aR, cd, cd, cd)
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
	Fn3701(m, lo+58133, aF, lo+2189)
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
	mh = Fn3786(m, l3, l1+l2<<2, b+64, b+96, l2, dE, mg+58147, fi)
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
	mC = m.G25
	if mB == mC {
		c = ce
		goto b6
	}
	g = 0
	mD = Fn3853(m, b+124)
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
	mN = Fn3687(m, bB, fL, fK)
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
	mP = m.G12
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
	o6 = m.G35
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	b5 = Fn3687(m, o7, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cU
	cV = 425
	if b5 == cU {
		aA = cU
		aB = cV
		goto g
	}
	a8 = 0
	Fn3734(m, b5, a8, a8, a8)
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
	mu = m.G17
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
	dO = Fn3704(m, dN)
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
	hf = Fn3855(m, c, aY)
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
	bI = Fn3687(m, bH, gF, gG)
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
	mI = m.G17
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	mK = m.Env.PyErr_GivenExceptionMatches(m, fE, mJ)
	a = m.M
	if mK == 0 {
		goto aP
	}
	m.Env.PyErr_Clear(m)
	a = m.M
co:
	fF = Fn3704(m, dS)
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
	ga = Fn3855(m, m2, j)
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
	gb = Fn3835(m, j, c)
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
	m5 = m.G35
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	bD = Fn3687(m, m6, b+68, -2147483647)
	a = m.M
	if bD == d1 {
		ao = d1
		ap = cj
		goto c
	}
	aT = 0
	Fn3734(m, bD, aT, aT, aT)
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
	gk = Fn3833(m, j, nf)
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
	nq = m.G25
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
	ni = m.G17
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	nk = m.Env.PyErr_GivenExceptionMatches(m, gn, nj)
	a = m.M
	if nk == 0 {
		goto aT
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cD:
	gp = Fn3704(m, d4)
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
	nn = m.G17
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	np = m.Env.PyErr_GivenExceptionMatches(m, gt, no)
	a = m.M
	if np == 0 {
		goto aU
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cE:
	gu = Fn3704(m, d5)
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
	nx = m.G22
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
	nt = m.G25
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
	aW = Fn3687(m, bJ, gR, gS)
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
	nN = m.G25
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
	nU = Fn3804(m, h, l, 1)
	a = m.M
	U = nU
	goto b
ba:
	nS = m.G25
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
	o1 = m.G30
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)))
	o3 = Fn3723(m, jc, o2)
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
	nY = m.G51
	aZ = Fn3687(m, nY, b+68, -2147483647)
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
	n2 = m.G25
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
	n9 = Fn3830(m, c, e)
	a = m.M
	y = n9
	goto d
bj:
	n7 = m.G25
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
	s = Fn3687(m, aj, cp, co)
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
		og = Fn3848(m, n, s)
		a = m.M
		aa = og
		goto bl
	}
dd:
	oh = Fn3849(m, n, s)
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
	ol = m.G25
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
	os = Fn3830(m, c, e)
	a = m.M
	f = os
	goto e
bp:
	oq = m.G25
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
	ov = m.G25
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
	oD = m.G22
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
	oz = m.G25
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
		oJ = Fn3848(m, n, t)
		a = m.M
		ab = oJ
		goto bs
	}
dt:
	oK = Fn3849(m, n, t)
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
	oQ = m.G51
	al = Fn3687(m, oQ, b+68, -2147483647)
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
	oY = m.G30
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)))
	o0 = Fn3723(m, i7, oZ)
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
	iG = Fn3687(m, am, cs, cr)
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
	iQ = Fn3856(m, u, i)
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
	cw = Fn3687(m, an, cv, cu)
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
	a2 = Fn3850(m, Y, i)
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
	b6 = Fn3687(m, pk, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cX
	cY = 428
	if b6 == cX {
		H = cX
		I = cY
		goto a
	}
	a9 = 0
	Fn3734(m, b6, a9, a9, a9)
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
	pb = Fn3857(m, o)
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
	j9 = Fn3834(m, W, pm)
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
	pp = m.G35
	pq = *(*int32)(unsafe.Add(a, uint32(pp)))
	b7 = Fn3687(m, pq, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cZ
	c0 = 430
	if b7 == cZ {
		H = cZ
		I = c0
		goto a
	}
	ba = 0
	Fn3734(m, b7, ba, ba, ba)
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
	pr = m.G51
	bb = Fn3687(m, pr, b+68, -2147483647)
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
	px = m.G17
	py = *(*int32)(unsafe.Add(a, uint32(px)))
	pz = m.Env.PyErr_GivenExceptionMatches(m, ko, py)
	a = m.M
	if pz == 0 {
		goto bH
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d9:
	kp = Fn3704(m, eY)
	a = m.M
	if kp == 0 {
		goto bH
	}
	v = kp
	goto bG
d8:
	kq = *(*int32)(unsafe.Add(a, uint32(G)+4))
	pA = m.G12
	if kq == pA {
		goto ea
	}
	pB = m.G29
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
	pE = m.G12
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
	af = Fn3687(m, au, c7, c8)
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
	pG = m.G30
	pH = *(*int32)(unsafe.Add(a, uint32(pG)))
	pI = Fn3723(m, kB, pH)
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
		pN = Fn3848(m, Y, af)
		a = m.M
		X = pN
		goto bO
	}
eo:
	pO = Fn3849(m, Y, af)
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
func Fn8024(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn7754(m, l0)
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
	Fn7981(m, 1)
	a = m.M
	mO = m.G1
	Fn7741(m, mO+58697, ai, aj)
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
	mh = m.G66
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
	mj = Fn8002(m, ag, O)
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
	Fn7741(m, bU+58664, 447, bU+1683)
	a = m.M
	Fn7983(m, l1, b+104, b+100, b+96)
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
	u = mJ + 1683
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
	Fn7999(m, p, ma, mb, mc)
	a = m.M
	md = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn7703(m, md)
	a = m.M
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = af
	me = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn7703(m, me)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = af
	mf = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn7703(m, mf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	mg = m.G1
	d = p
	e = af
	f = 455
	g = mg + 1683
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
	Fn7703(m, cO)
	a = m.M
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cT
	Fn7703(m, cP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cT
	Fn7703(m, cQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cT
	l4 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	l5 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	l6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn7999(m, ac, l4, l5, l6)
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
	lW = m.Env.Py_EnterRecursiveCall(m, lV+10679)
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
	lZ = m.G16
	l3 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	m.Env.PyErr_SetString(m, l3, lY+42561)
	a = m.M
an:
	ad = 0
	goto G
H:
	a7 = 0
	Fn7703(m, a7)
	a = m.M
	Fn7703(m, a7)
	a = m.M
	Fn7703(m, a7)
	a = m.M
	Fn7703(m, a7)
	a = m.M
	ht = m.G1
	Fn7741(m, ht+58664, 456, ht+1683)
	a = m.M
	Fn7983(m, ac, b+100, b+104, b+92)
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
	B = Fn7781(m, au, av, 0)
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
	lM = m.G23
	if B == lM {
		goto aq
	}
	lN = m.G24
	if B == lN {
		goto aq
	}
	lO = m.G5
	if B != lO {
		goto bF
	}
aq:
	lP = m.G23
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
	Fn7772(m, lR, cO, cP, cQ)
	a = m.M
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cS
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cS
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cS
I:
	lS = *(*int32)(unsafe.Add(a, uint32(b)+64))
	lT = *(*int32)(unsafe.Add(a, uint32(b)+60))
	lU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn7999(m, ac, lS, lT, lU)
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
	lm = m.G28
	if ll == lm {
		goto bH
	}
	a1 = y
	cE = 0
	gN = -2147483648
	gO = b + 48
bI:
	ln = m.G23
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
	Fn7703(m, cE)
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
	K = Fn8000(m, a2, lq)
	a = m.M
	if K == 0 {
		p = k
		goto b
	}
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cF
	lr = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[30])))
	A = Fn8000(m, a2, ls)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = A
	if A == cF {
		goto ak
	}
	lt = *(*int32)(unsafe.Add(a, uint32(A)+4))
	lu = m.G28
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
	a4 = Fn7732(m, a3, g0, g1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a4
	Fn7703(m, cH)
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
	Fn7997(m, k, b+64, b+60, b+56)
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
	Fn7703(m, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cI
	hc = 452
	if a5 != 0 {
		goto bN
	}
	ac = k
	au = K
	cM = hc
	cN = hb + 1683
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
	gD = *(*int32)(unsafe.Add(a, uint32(gB+927092+gC<<2+2972)))
	m.Env.X_Py_NewReference(m, gD)
	a = m.M
	bQ = gD
	goto ai
aA:
	k = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	Fn7703(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	Fn7703(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	Fn7703(m, H)
	a = m.M
	Fn7703(m, gr)
	a = m.M
	Fn8020(m, k, b+84, b+72, b+68)
	a = m.M
	Fn7983(m, k, b+80, b+76, b+88)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = H
	la = m.G1
	lb = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[33])))
	I = Fn7734(m, lb)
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
	ku = m.G29
	if fj == ku {
		goto bT
	}
	kv = m.G12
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
	k1 = m.G28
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
	g = kd + 1683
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
	g = j8 + 1683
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
	g = j4 + 1683
	goto a
T:
	jN = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn7703(m, jN)
	a = m.M
	aM = 0
	Fn7703(m, aM)
	a = m.M
	Fn7703(m, aM)
	a = m.M
	Fn7703(m, aM)
	a = m.M
	ew = m.G1
	Fn7741(m, ew+58664, 456, ew+1683)
	a = m.M
	Fn7983(m, l1, b+96, b+92, b+100)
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
	w = Fn7781(m, br, ao, 0)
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
	jO = m.G23
	if w == jO {
		goto aL
	}
	jP = m.G24
	if w == jP {
		goto aL
	}
	jQ = m.G5
	if w != jQ {
		goto cg
	}
aL:
	jR = m.G23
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
	Fn7772(m, jT, ce, cf, cg)
	a = m.M
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ci
U:
	Fn7999(m, l1, bq, bo, bp)
	a = m.M
	jU = m.G1
	d = l1
	e = aM
	f = 455
	g = jU + 1683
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
	g = js + 1683
	goto a
cn:
	do = m.G1
	jm = m.G15
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	m.Env.PyErr_SetString(m, jn, do+26777)
	a = m.M
	d = l1
	e = c4
	f = c5
	g = do + 1683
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
	c3 = i3 + 1683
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
	g = iV + 1683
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
	iY = m.G17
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
	g = i1 + 1683
	goto a
aP:
	b6 = Fn7748(m, b5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b6
	i2 = m.G1
	if b6 != 0 {
		X = b6
		goto aE
	}
	c3 = i2 + 1683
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
	i8 = m.G17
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
	aj = jb + 1683
	goto e
aQ:
	b9 = Fn7748(m, b8)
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
	aj = jc + 1683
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
	ju = m.G28
	if jt == ju {
		goto cx
	}
	aF = v
	al = 0
	dx = b + 48
	dy = -2147483648
cy:
	jv = m.G23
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
	g = jx + 1683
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
	jG = m.G28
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
	aH = Fn7732(m, aG, dX, dY)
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
	eh = Fn7980(m, l0, an, b+108)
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
	g = jD + 1683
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
	g = jA + 1683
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
	Fn7703(m, ce)
	a = m.M
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cj
	Fn7703(m, cf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cj
	Fn7703(m, cg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cj
	Fn7999(m, l1, bq, bo, bp)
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
	jZ = m.Env.Py_EnterRecursiveCall(m, jY+10679)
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
	j2 = m.G16
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	m.Env.PyErr_SetString(m, j3, j1+42561)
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
	u = kp + 1683
	goto c
cX:
	eZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eZ == 0 {
		goto a4
	}
	kg = m.G17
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
	u = kj + 1683
	goto c
a4:
	cm = Fn7748(m, cl)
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
	u = kk + 1683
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
		g = ks + 1683
		goto a
	}
	fc = Fn7980(m, l0, ap, b+108)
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
		aj = kt + 1683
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
	g = kE + 1683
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
	kx = m.G35
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	kz = m.Env.PyErr_Format(m, ky, fq+102482, b)
	a = m.M
	c3 = fq + 1683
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
		g = kA + 1683
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aQ
	cp = m.G1
	if aQ == 1 {
		goto c9
	}
	fs = 21592
da:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cp + fs
	kB = m.G35
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	kD = m.Env.PyErr_Format(m, kC, cp+44210, b+16)
	a = m.M
	d = l1
	e = co
	f = fr
	g = cp + 1683
	goto a
c9:
	fs = 102944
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
	kH = Fn7958(m)
	a = m.M
	if kH != bw {
		d = l1
		e = bw
		f = bv
		g = kG + 1683
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fy
	cs = m.G1
	if aq != 0 {
		goto dd
	}
	fF = 21592
de:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cs + fF
	kL = m.G35
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	kN = m.Env.PyErr_Format(m, kM, cs+44210, b+32)
	a = m.M
	d = l1
	e = bw
	f = bv
	g = cs + 1683
	goto a
dc:
	kI = m.G1
	fB = 0
	kJ = m.T0[cr].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	kK = Fn7969(m, kJ)
	a = m.M
	if !(fB <= kK) {
		d = l1
		e = fB
		f = bv
		g = kI + 1683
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
	fF = 102944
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
	kT = m.G17
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	kV = m.Env.PyErr_GivenExceptionMatches(m, fS, kU)
	a = m.M
	if kV != 0 {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	goto i
bd:
	cy = Fn7748(m, cx)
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
	gc = Fn7980(m, l0, a0, b+108)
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
	hd = Fn7980(m, l0, a5, b+108)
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
		cN = lw + 1683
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
	cL = lH + 1683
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
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = lE + 1683
	lF = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = lF
	lG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = lG
	Fn7765(m, l0+16)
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
	mp = m.G20
	cZ = base.B2i32(O == mp)
	goto af
by:
	id = m.Env.PyErr_Occurred(m)
	a = m.M
	if id == 0 {
		goto bm
	}
	mt = m.G17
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
	ie = Fn7748(m, c0)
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
	mB = m.G28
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
	mD = Fn7732(m, bb, ip, iq)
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
	Fn7772(m, mE, mF, mG, mH)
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
		u = mK + 1683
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
		u = mL + 1683
		goto c
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
	mM = m.G1
	q = l1
	r = bZ
	s = n
	t = o
	u = mM + 1683
	goto c
}
func Fn9699(m *base.Module) int32 {
	a := m.M
	var dH, b, bq, c, br, be, dI, dJ, dK, dL, bs, r, dM, dN, dO, dP int32
	var dQ, dR, dS, bt, e, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, bu int32
	var bv, bf, d3, d4, d5, d6, bw, ai, d7, d8, d9, ea, eb, bx, aj, ec int32
	var ed, ee, ef, eg, by, bz, bg, eh, ei, ej, ek, bA, ak, el, em, en int32
	var eo, ep, bB, al, eq, er, es, et, eu, bC, bD, bh, ev, ew, ex, ey int32
	var bE, bF, bi, ez, eA, eB, eC, bG, am, eD, eE, eF, eG, eH, bH, D int32
	var eI, eJ, eK, eL, eM, eN, bI, an, eO, eP, eQ, eR, eS, bJ, g, eT int32
	var eU, eV, eW, eX, eY, eZ, e0, e1, bK, E, e2, e3, e4, e5, e6, e7 int32
	var bL, n, e8, e9, fa, fb, fc, fd, fe, ff, bM, ao, fg, fh, fi, fj int32
	var fk, bN, F, fl, fm, fn, fo, fp, fq, bO, s, fr, fs, ft, fu, fv int32
	var fw, fx, bP, ap, fy, fz, fA, fB, fC, bQ, aq, fD, fE, fF, fG, fH int32
	var bR, G, fI, fJ, fK, fL, fM, fN, bS, ar, fO, fP, fQ, fR, fS, bT int32
	var as, fT, fU, fV, fW, fX, bU, H, fY, fZ, f0, f1, f2, f3, bV, at int32
	var f4, f5, f6, f7, f8, bW, au, f9, ga, gb, gc, gd, bX, I, ge, gf int32
	var gg, gh, gi, gj, bY, av, gk, gl, gm, gn, gp, bZ, h, gq, gr, gs int32
	var gt, gu, gv, gw, gx, gy, b0, f, gz, gA, gB, gC, gD, gE, gF, gG int32
	var gH, gI, b1, t, gJ, gK, gL, gM, gN, gO, b2, aw, gP, gQ, gR, gS int32
	var gT, b3, J, gU, gV, gW, gX, gY, gZ, b4, K, g0, g1, g2, g3, g4 int32
	var g5, b5, L, g6, g7, g8, g9, ha, hb, b6, i, hc, hd, he, hf, hg int32
	var hh, hi, hj, hk, b7, N, hl, hm, hn, ho, hp, hq, b8, o, hr, hs int32
	var ht, hu, hv, hw, hx, hy, b9, O, hz, hA, hB, hC, hD, hE, ca, P int32
	var hF, hG, hH, hI, hJ, hK, cb, Q, hL, hM, hN, hO, hP, hQ, cc, ax int32
	var hR, hS, hT, hU, hV, cd, u, hW, hX, hY, hZ, h0, h1, h2, ce, ay int32
	var h3, h4, h5, h6, h7, cf, az, h8, h9, ia, ib, ic, cg, R, id, ie int32
	var ig, ih, ii, ij, ch, aA, ik, il, im, in, io, ci, aB, ip, iq, ir int32
	var is, it, cj, v, iu, iv, iw, ix, iy, iz, iA, ck, p, iB, iC, iD int32
	var iE, iF, iG, iH, iI, cl, S, iJ, iK, iL, iM, iN, iO, cm, w, iP int32
	var iQ, iR, iS, iT, iU, iV, cn, aC, iW, iX, iY, iZ, i0, co, aD, i1 int32
	var i2, i3, i4, i5, cp, T, i6, i7, i8, i9, ja, jb, cq, aE, jc, jd int32
	var je, jf, jg, cr, aF, jh, ji, jj, jk, jl, cs, aG, jm, jn, jo, jp int32
	var jq, ct, aH, jr, js, jt, ju, jv, cu, aI, jw, jx, jy, jz, jA, cv int32
	var aJ, jB, jC, jD, jE, jF, cw, aK, jG, jH, jI, jJ, jK, cx, U, jL int32
	var jM, jN, jO, jP, jQ, cy, aL, jR, jS, jT, jU, jV, cz, aM, jW, jX int32
	var jY, jZ, j0, cA, V, j1, j2, j3, j4, j5, j6, cB, W, j7, j8, j9 int32
	var ka, kb, kc, cC, aN, kd, ke, kf, kg, kh, cD, x, ki, kj, cE, kk int32
	var kl, km, kn, cF, j, ko, kp, kq, kr, ks, kt, ku, kv, kw, cG, X int32
	var kx, ky, kz, kA, kB, kC, cH, aO, kD, kE, kF, kG, kH, cI, y, kI int32
	var kJ, kK, kL, kM, kN, kO, cJ, aP, kP, kQ, kR, kS, kT, cK, d, kU int32
	var kV, kW, kX, kY, kZ, k0, k1, k2, k3, k4, k5, k6, cL, Y, k7, k8 int32
	var k9, la, lb, lc, cM, Z, ld, le, lf, lg, lh, li, cN, aQ, lj, lk int32
	var ll, lm, ln, cO, aR, lo, lp, lq, lr, ls, cP, aS, lt, lu, lv, lw int32
	var lx, cQ, aT, ly, lz, lA, lB, lC, cR, aU, lD, lE, lF, lG, lH, cS int32
	var aV, lI, lJ, lK, lL, lM, cT, aW, lN, lO, lP, lQ, lR, cU, aX, lS int32
	var lT, lU, lV, lW, cV, aa, lX, lY, lZ, l0, l1, l2, cW, aY, l3, l4 int32
	var l5, l6, l7, cX, aZ, l8, cY, l9, ma, mb, cZ, a0, mc, md, me, mf int32
	var mg, c0, a1, mh, mi, mj, mk, ml, c1, a2, mm, mn, mo, mp, mq, c2 int32
	var a3, mr, ms, mt, mu, mv, c3, ab, mw, mx, my, mz, mA, mB, c4, ac int32
	var mC, mD, mE, mF, mG, mH, c5, z, mI, mJ, mK, mL, mM, mN, mO, c6 int32
	var ad, mP, mQ, mR, mS, mT, mU, c7, A, mV, mW, mX, mY, mZ, m0, m1 int32
	var c8, a4, m2, m3, m4, m5, m6, c9, B, m7, m8, m9, na, nb, nc, nd int32
	var da, q, ne, db, nf, ng, nh, ni, dc, k, nj, nk, nl, nm, nn, no int32
	var np, nq, nr, dd, a5, ns, nt, nu, nv, nw, de, a6, nx, ny, nz, nA int32
	var nB, df, a7, nC, nD, nE, nF, nG, dg, ae, nH, nI, nJ, nK, nL, nM int32
	var dh, af, nN, nO, nP, nQ, nR, di, a8, nS, nT, nU, nV, nW, dj, a9 int32
	var nX, nY, nZ, n0, n1, dk, ag, n2, n3, n4, n5, n6, n7, dl, ah, n8 int32
	var n9, oa, ob, oc, od, dm, dn, bj, oe, of, og, oh, do, ba, oi, oj int32
	var ok, ol, om, dp, dq, bk, on, oo, op, oq, dr, bb, or, os, ot, ou int32
	var ov, ds, dt, bl, ow, ox, oy, oz, du, dv, bm, oA, oB, oC, oD, dw int32
	var C, oE, oF, oG, oH, oI, oJ, oK, dx, bc, oL, oM, oN, oO, oP, dy int32
	var dz, bn, oQ, oR, oS, oT, dA, l, oU, oV, oW, oX, oY, oZ, o0, o1 int32
	var o2, dB, dC, dD, bo, dE, bp, dF, dG, bd int32
	var o3, o4, o5, o6 int64
	dH = m.G0
	b = dH - 544
	m.G0 = b
	bq = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		bd = bq
		goto b
	}
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = br
	be = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[44])))
	dK = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[45])))
	dL = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[46])))
	bs = Fn9725(m, b+492, b+496, dJ, dK, dL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[47]))) = bs
	if bs == br {
		goto a
	}
	r = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[44])))
	dR = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[52])))
	dS = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[53])))
	bt = Fn9725(m, b+488, b+496, dQ, dR, dS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[54]))) = bt
	if bt == 0 {
		goto a
	}
	e = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[44])))
	d1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[61])))
	d2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[62])))
	bu = Fn9725(m, b+484, b+496, d0, d1, d2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[63]))) = bu
	if bu == 0 {
		goto a
	}
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = bv
	bf = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[44])))
	d5 = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[45])))
	d6 = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[65])))
	bw = Fn9725(m, b+480, b+496, d4, d5, d6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[66]))) = bw
	if bw == bv {
		goto a
	}
	ai = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[44])))
	ea = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[69])))
	eb = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[70])))
	bx = Fn9725(m, b+476, b+496, d9, ea, eb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[71]))) = bx
	if bx == 0 {
		goto a
	}
	aj = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[44])))
	ef = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[73])))
	eg = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[74])))
	by = Fn9725(m, b+472, b+496, ee, ef, eg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[75]))) = by
	if by == 0 {
		goto a
	}
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = bz
	bg = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[44])))
	ej = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[77])))
	ek = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[78])))
	bA = Fn9725(m, b+468, b+496, ei, ej, ek, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[79]))) = bA
	if bA == bz {
		goto a
	}
	ak = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = el
	em = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = em
	en = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[44])))
	eo = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[81])))
	ep = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[82])))
	bB = Fn9725(m, b+464, b+496, en, eo, ep, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[83]))) = bB
	if bB == 0 {
		goto a
	}
	al = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = er
	es = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[44])))
	et = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[85])))
	eu = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[86])))
	bC = Fn9725(m, b+460, b+496, es, et, eu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[87]))) = bC
	if bC == 0 {
		goto a
	}
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = bD
	bh = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[44])))
	ex = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[89])))
	ey = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[78])))
	bE = Fn9725(m, b+456, b+496, ew, ex, ey, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[90]))) = bE
	if bE == bD {
		goto a
	}
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = bF
	bi = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[44])))
	eB = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[92])))
	eC = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[93])))
	bG = Fn9725(m, b+452, b+496, eA, eB, eC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[94]))) = bG
	if bG == bF {
		goto a
	}
	am = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[44])))
	eG = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[97])))
	eH = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[98])))
	bH = Fn9725(m, b+448, b+496, eF, eG, eH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[99]))) = bH
	if bH == 0 {
		goto a
	}
	D = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[44])))
	eM = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[102])))
	eN = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[103])))
	bI = Fn9725(m, b+444, b+496, eL, eM, eN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[104]))) = bI
	if bI == 0 {
		goto a
	}
	an = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[44])))
	eR = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[106])))
	eS = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[107])))
	bJ = Fn9725(m, b+440, b+496, eQ, eR, eS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[108]))) = bJ
	if bJ == 0 {
		goto a
	}
	g = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[44])))
	e0 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[114])))
	e1 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[115])))
	bK = Fn9725(m, b+436, b+496, eZ, e0, e1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[116]))) = bK
	if bK == 0 {
		goto a
	}
	E = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[44])))
	e6 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[119])))
	e7 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[120])))
	bL = Fn9725(m, b+432, b+496, e5, e6, e7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[121]))) = bL
	if bL == 0 {
		goto a
	}
	n = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[44])))
	fe = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[126])))
	ff = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[127])))
	bM = Fn9725(m, b+428, b+496, fd, fe, ff, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[128]))) = bM
	if bM == 0 {
		goto a
	}
	ao = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[44])))
	fj = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[130])))
	fk = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[131])))
	bN = Fn9725(m, b+424, b+496, fi, fj, fk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[132]))) = bN
	if bN == 0 {
		goto a
	}
	F = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[44])))
	fp = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[135])))
	fq = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[136])))
	bO = Fn9725(m, b+420, b+496, fo, fp, fq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[137]))) = bO
	if bO == 0 {
		goto a
	}
	s = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[44])))
	fw = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[139])))
	fx = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[140])))
	bP = Fn9725(m, b+416, b+496, fv, fw, fx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[141]))) = bP
	if bP == 0 {
		goto a
	}
	ap = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[44])))
	fB = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[143])))
	fC = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[144])))
	bQ = Fn9725(m, b+412, b+496, fA, fB, fC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[145]))) = bQ
	if bQ == 0 {
		goto a
	}
	aq = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[44])))
	fG = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[147])))
	fH = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[148])))
	bR = Fn9725(m, b+408, b+496, fF, fG, fH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[149]))) = bR
	if bR == 0 {
		goto a
	}
	G = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[44])))
	fM = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[97])))
	fN = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[152])))
	bS = Fn9725(m, b+404, b+496, fL, fM, fN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[153]))) = bS
	if bS == 0 {
		goto a
	}
	ar = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[44])))
	fR = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[106])))
	fS = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[155])))
	bT = Fn9725(m, b+400, b+496, fQ, fR, fS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[156]))) = bT
	if bT == 0 {
		goto a
	}
	as = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[44])))
	fW = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[158])))
	fX = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[159])))
	bU = Fn9725(m, b+396, b+496, fV, fW, fX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[160]))) = bU
	if bU == 0 {
		goto a
	}
	H = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[44])))
	f2 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[126])))
	f3 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[162])))
	bV = Fn9725(m, b+392, b+496, f1, f2, f3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[163]))) = bV
	if bV == 0 {
		goto a
	}
	at = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[44])))
	f7 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[102])))
	f8 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[165])))
	bW = Fn9725(m, b+388, b+496, f6, f7, f8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[166]))) = bW
	if bW == 0 {
		goto a
	}
	au = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[44])))
	gc = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[139])))
	gd = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[168])))
	bX = Fn9725(m, b+384, b+496, gb, gc, gd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[169]))) = bX
	if bX == 0 {
		goto a
	}
	I = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[44])))
	gi = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[135])))
	gj = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[168])))
	bY = Fn9725(m, b+380, b+496, gh, gi, gj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[172]))) = bY
	if bY == 0 {
		goto a
	}
	av = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[44])))
	gn = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[143])))
	gp = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[174])))
	bZ = Fn9725(m, b+376, b+496, gm, gn, gp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[175]))) = bZ
	if bZ == 0 {
		goto a
	}
	h = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = gu
	gv = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = gv
	gw = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[44])))
	gx = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[180])))
	gy = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[181])))
	b0 = Fn9725(m, b+372, b+496, gw, gx, gy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[182]))) = b0
	if b0 == 0 {
		goto a
	}
	f = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = gD
	gE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = gE
	gF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[44])))
	gH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[188])))
	gI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[189])))
	b1 = Fn9725(m, b+368, b+496, gG, gH, gI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[190]))) = b1
	if b1 == 0 {
		goto a
	}
	t = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = gJ
	gK = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = gL
	o3 = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = base.I64_rotl(o3, int64(32))
	gM = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[44])))
	gN = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[193])))
	gO = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[194])))
	b2 = Fn9725(m, b+364, b+496, gM, gN, gO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[195]))) = b2
	if b2 == 0 {
		goto a
	}
	aw = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = gP
	gQ = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = gQ
	gR = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[44])))
	gS = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[197])))
	gT = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[198])))
	b3 = Fn9725(m, b+360, b+496, gR, gS, gT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[199]))) = b3
	if b3 == 0 {
		goto a
	}
	J = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[44])))
	gY = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[202])))
	gZ = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[203])))
	b4 = Fn9725(m, b+356, b+496, gX, gY, gZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[204]))) = b4
	if b4 == 0 {
		goto a
	}
	K = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[44])))
	g4 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[97])))
	g5 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[207])))
	b5 = Fn9725(m, b+352, b+496, g3, g4, g5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[208]))) = b5
	if b5 == 0 {
		goto a
	}
	L = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = g6
	g7 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[44])))
	ha = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[102])))
	hb = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[211])))
	b6 = Fn9725(m, b+348, b+496, g9, ha, hb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[212]))) = b6
	if b6 == 0 {
		goto a
	}
	i = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = he
	hf = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[44])))
	hj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[114])))
	hk = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[214])))
	b7 = Fn9725(m, b+344, b+496, hi, hj, hk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[215]))) = b7
	if b7 == 0 {
		goto a
	}
	N = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = hl
	hm = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = hm
	hn = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = hn
	ho = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[44])))
	hp = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[119])))
	hq = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[217])))
	b8 = Fn9725(m, b+340, b+496, ho, hp, hq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[218]))) = b8
	if b8 == 0 {
		goto a
	}
	o = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = hr
	hs = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = hs
	ht = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = ht
	hu = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = hv
	hw = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[44])))
	hx = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[126])))
	hy = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[127])))
	b9 = Fn9725(m, b+336, b+496, hw, hx, hy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[220]))) = b9
	if b9 == 0 {
		goto a
	}
	O = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = hz
	hA = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = hA
	hB = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[44])))
	hD = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[97])))
	hE = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[222])))
	ca = Fn9725(m, b+332, b+496, hC, hD, hE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[223]))) = ca
	if ca == 0 {
		goto a
	}
	P = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = hF
	hG = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = hG
	hH = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = hH
	hI = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[44])))
	hJ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[102])))
	hK = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[225])))
	cb = Fn9725(m, b+328, b+496, hI, hJ, hK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[226]))) = cb
	if cb == 0 {
		goto a
	}
	Q = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = hN
	hO = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[44])))
	hP = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[119])))
	hQ = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[228])))
	cc = Fn9725(m, b+324, b+496, hO, hP, hQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[229]))) = cc
	if cc == 0 {
		goto a
	}
	ax = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = hR
	hS = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[44])))
	hU = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[97])))
	hV = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[231])))
	cd = Fn9725(m, b+320, b+496, hT, hU, hV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[232]))) = cd
	if cd == 0 {
		goto a
	}
	u = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = hW
	hX = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = hX
	hY = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = hZ
	h0 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[44])))
	h1 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[102])))
	h2 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[235])))
	ce = Fn9725(m, b+316, b+496, h0, h1, h2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[236]))) = ce
	if ce == 0 {
		goto a
	}
	ay = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = h3
	h4 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = h4
	h5 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[44])))
	h6 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[106])))
	h7 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[238])))
	cf = Fn9725(m, b+312, b+496, h5, h6, h7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[239]))) = cf
	if cf == 0 {
		goto a
	}
	az = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = h8
	h9 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = h9
	ia = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[44])))
	ib = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[241])))
	ic = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[242])))
	cg = Fn9725(m, b+308, b+496, ia, ib, ic, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[243]))) = cg
	if cg == 0 {
		goto a
	}
	R = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = id
	ie = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = ie
	ig = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ig
	ih = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[44])))
	ii = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[245])))
	ij = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[246])))
	ch = Fn9725(m, b+304, b+496, ih, ii, ij, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[247]))) = ch
	if ch == 0 {
		goto a
	}
	aA = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = ik
	il = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = il
	im = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[44])))
	in = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[249])))
	io = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[250])))
	ci = Fn9725(m, b+300, b+496, im, in, io, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[251]))) = ci
	if ci == 0 {
		goto a
	}
	aB = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = ip
	iq = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = iq
	ir = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[44])))
	is = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[253])))
	it = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[254])))
	cj = Fn9725(m, b+296, b+496, ir, is, it, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[255]))) = cj
	if cj == 0 {
		goto a
	}
	v = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = iu
	iv = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = iv
	iw = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = iw
	ix = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ix
	iy = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[44])))
	iz = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[180])))
	iA = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[258])))
	ck = Fn9725(m, b+292, b+496, iy, iz, iA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[259]))) = ck
	if ck == 0 {
		goto a
	}
	p = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = iB
	iC = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = iC
	iD = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = iD
	iE = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = iE
	iF = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = iF
	iG = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[44])))
	iH = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[97])))
	iI = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[263])))
	cl = Fn9725(m, b+288, b+496, iG, iH, iI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[264]))) = cl
	if cl == 0 {
		goto a
	}
	S = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = iJ
	iK = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = iK
	iL = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = iL
	iM = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[44])))
	iN = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[102])))
	iO = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[266])))
	cm = Fn9725(m, b+284, b+496, iM, iN, iO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[267]))) = cm
	if cm == 0 {
		goto a
	}
	w = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = iP
	iQ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = iQ
	iR = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = iR
	iS = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = iS
	iT = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[44])))
	iU = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[180])))
	iV = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[270])))
	cn = Fn9725(m, b+280, b+496, iT, iU, iV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[271]))) = cn
	if cn == 0 {
		goto a
	}
	aC = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = iW
	iX = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = iX
	iY = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[44])))
	iZ = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[273])))
	i0 = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[274])))
	co = Fn9725(m, b+276, b+496, iY, iZ, i0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[275]))) = co
	if co == 0 {
		goto a
	}
	aD = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = i1
	i2 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = i2
	i3 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[44])))
	i4 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[277])))
	i5 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[278])))
	cp = Fn9725(m, b+272, b+496, i3, i4, i5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[279]))) = cp
	if cp == 0 {
		goto a
	}
	T = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = i6
	i7 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = i7
	i8 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = i8
	i9 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[44])))
	ja = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[281])))
	jb = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[282])))
	cq = Fn9725(m, b+268, b+496, i9, ja, jb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[283]))) = cq
	if cq == 0 {
		goto a
	}
	aE = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = jc
	jd = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = jd
	je = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[44])))
	jf = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[285])))
	jg = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[286])))
	cr = Fn9725(m, b+264, b+496, je, jf, jg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[287]))) = cr
	if cr == 0 {
		goto a
	}
	aF = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = jh
	ji = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ji
	jj = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[44])))
	jk = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[289])))
	jl = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[290])))
	cs = Fn9725(m, b+260, b+496, jj, jk, jl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[291]))) = cs
	if cs == 0 {
		goto a
	}
	aG = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = jm
	jn = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = jn
	jo = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[44])))
	jp = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[293])))
	jq = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[294])))
	ct = Fn9725(m, b+256, b+496, jo, jp, jq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[295]))) = ct
	if ct == 0 {
		goto a
	}
	aH = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = jr
	js = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = js
	jt = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[44])))
	ju = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[297])))
	jv = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[298])))
	cu = Fn9725(m, b+252, b+496, jt, ju, jv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[299]))) = cu
	if cu == 0 {
		goto a
	}
	aI = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = jw
	jx = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = jx
	jy = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[44])))
	jz = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[260])))
	jA = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[301])))
	cv = Fn9725(m, b+248, b+496, jy, jz, jA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[302]))) = cv
	if cv == 0 {
		goto a
	}
	aJ = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = jB
	jC = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = jC
	jD = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[44])))
	jE = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[304])))
	jF = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[305])))
	cw = Fn9725(m, b+244, b+496, jD, jE, jF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[306]))) = cw
	if cw == 0 {
		goto a
	}
	aK = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = jG
	jH = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = jH
	jI = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[44])))
	jJ = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[308])))
	jK = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[309])))
	cx = Fn9725(m, b+240, b+496, jI, jJ, jK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[310]))) = cx
	if cx == 0 {
		goto a
	}
	U = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = jL
	jM = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = jM
	jN = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = jN
	jO = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[44])))
	jP = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[97])))
	jQ = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[313])))
	cy = Fn9725(m, b+236, b+496, jO, jP, jQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[314]))) = cy
	if cy == 0 {
		goto a
	}
	aL = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = jR
	jS = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = jS
	jT = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[44])))
	jU = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[316])))
	jV = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[317])))
	cz = Fn9725(m, b+232, b+496, jT, jU, jV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[318]))) = cz
	if cz == 0 {
		goto a
	}
	aM = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = jW
	jX = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = jX
	jY = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[44])))
	jZ = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[320])))
	j0 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[321])))
	cA = Fn9725(m, b+228, b+496, jY, jZ, j0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[322]))) = cA
	if cA == 0 {
		goto a
	}
	V = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = j1
	j2 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = j2
	j3 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = j3
	j4 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[44])))
	j5 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[324])))
	j6 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[325])))
	cB = Fn9725(m, b+224, b+496, j4, j5, j6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[326]))) = cB
	if cB == 0 {
		goto a
	}
	W = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = j7
	j8 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = j8
	j9 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = j9
	ka = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[44])))
	kb = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[328])))
	kc = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[329])))
	cC = Fn9725(m, b+220, b+496, ka, kb, kc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[330]))) = cC
	if cC == 0 {
		goto a
	}
	aN = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = kd
	ke = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ke
	kf = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[44])))
	kg = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[332])))
	kh = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[333])))
	cD = Fn9725(m, b+216, b+496, kf, kg, kh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[334]))) = cD
	if cD == 0 {
		goto a
	}
	x = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = ki
	kj = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = kj
	cE = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = cE
	kk = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = kk
	kl = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[44])))
	km = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[337])))
	kn = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[338])))
	cF = Fn9725(m, b+212, b+496, kl, km, kn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[339]))) = cF
	if cF == 0 {
		goto a
	}
	j = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = ko
	kp = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = kp
	kq = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = kq
	kr = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = kr
	ks = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = ks
	kt = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = kt
	ku = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[44])))
	kv = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[342])))
	kw = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[343])))
	cG = Fn9725(m, b+208, b+496, ku, kv, kw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[344]))) = cG
	if cG == 0 {
		goto a
	}
	X = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = kx
	ky = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = ky
	kz = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = kz
	kA = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[44])))
	kB = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[97])))
	kC = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[346])))
	cH = Fn9725(m, b+204, b+496, kA, kB, kC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[347]))) = cH
	if cH == 0 {
		goto a
	}
	aO = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = kD
	kE = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = kE
	kF = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[44])))
	kG = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[316])))
	kH = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[317])))
	cI = Fn9725(m, b+200, b+496, kF, kG, kH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[349]))) = cI
	if cI == 0 {
		goto a
	}
	y = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = kI
	kJ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = kJ
	kK = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = kK
	kL = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = kL
	kM = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[44])))
	kN = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[320])))
	kO = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[352])))
	cJ = Fn9725(m, b+196, b+496, kM, kN, kO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[353]))) = cJ
	if cJ == 0 {
		goto a
	}
	aP = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = kP
	kQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = kQ
	kR = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[44])))
	kS = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[356])))
	kT = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[357])))
	cK = Fn9725(m, b+192, b+496, kR, kS, kT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[358]))) = cK
	if cK == 0 {
		goto a
	}
	d = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = kU
	kV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[359])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = kV
	kW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = kW
	kX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = kX
	kY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = kY
	kZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = kZ
	k0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = k0
	k1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = k1
	k2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = k2
	k3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = k3
	k4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[44])))
	k5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[97])))
	k6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[366])))
	cL = Fn9725(m, b+188, b+496, k4, k5, k6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[367]))) = cL
	if cL == 0 {
		goto a
	}
	Y = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = k7
	k8 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = k8
	k9 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = k9
	la = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[44])))
	lb = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[370])))
	lc = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[371])))
	cM = Fn9725(m, b+184, b+496, la, lb, lc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[372]))) = cM
	if cM == 0 {
		goto a
	}
	Z = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = ld
	le = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = le
	lf = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = lf
	lg = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[44])))
	lh = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[102])))
	li = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[374])))
	cN = Fn9725(m, b+180, b+496, lg, lh, li, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[375]))) = cN
	if cN == 0 {
		goto a
	}
	aQ = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = lj
	lk = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = lk
	ll = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[44])))
	lm = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[377])))
	ln = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[378])))
	cO = Fn9725(m, b+176, b+496, ll, lm, ln, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[379]))) = cO
	if cO == 0 {
		goto a
	}
	aR = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = lo
	lp = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = lp
	lq = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[44])))
	lr = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[381])))
	ls = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[382])))
	cP = Fn9725(m, b+172, b+496, lq, lr, ls, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[383]))) = cP
	if cP == 0 {
		goto a
	}
	aS = m.G1
	lt = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = lt
	lu = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = lu
	lv = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[44])))
	lw = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[385])))
	lx = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[386])))
	cQ = Fn9725(m, b+168, b+496, lv, lw, lx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[387]))) = cQ
	if cQ == 0 {
		goto a
	}
	aT = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = ly
	lz = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[388])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = lz
	lA = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[44])))
	lB = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[389])))
	lC = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[390])))
	cR = Fn9725(m, b+164, b+496, lA, lB, lC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[391]))) = cR
	if cR == 0 {
		goto a
	}
	aU = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = lD
	lE = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[392])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = lE
	lF = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[44])))
	lG = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[393])))
	lH = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[394])))
	cS = Fn9725(m, b+160, b+496, lF, lG, lH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[395]))) = cS
	if cS == 0 {
		goto a
	}
	aV = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = lI
	lJ = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[396])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = lJ
	lK = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[44])))
	lL = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[397])))
	lM = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[398])))
	cT = Fn9725(m, b+156, b+496, lK, lL, lM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[399]))) = cT
	if cT == 0 {
		goto a
	}
	aW = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = lN
	lO = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[400])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = lO
	lP = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[44])))
	lQ = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[401])))
	lR = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[402])))
	cU = Fn9725(m, b+152, b+496, lP, lQ, lR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[403]))) = cU
	if cU == 0 {
		goto a
	}
	aX = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = lS
	lT = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[404])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = lT
	lU = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[44])))
	lV = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[405])))
	lW = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[406])))
	cV = Fn9725(m, b+148, b+496, lU, lV, lW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[407]))) = cV
	if cV == 0 {
		goto a
	}
	aa = m.G1
	lX = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = lX
	lY = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = lY
	lZ = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[408])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = lZ
	l0 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[44])))
	l1 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[409])))
	l2 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[410])))
	cW = Fn9725(m, b+144, b+496, l0, l1, l2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[411]))) = cW
	if cW == 0 {
		goto a
	}
	aY = m.G1
	l3 = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = l3
	l4 = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[412])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l4
	l5 = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[44])))
	l6 = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[361])))
	l7 = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[413])))
	cX = Fn9725(m, b+140, b+496, l5, l6, l7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[414]))) = cX
	if cX == 0 {
		goto a
	}
	aZ = m.G1
	l8 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = l8
	cY = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = cY
	l9 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[415])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l9
	ma = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[44])))
	mb = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[416])))
	cZ = Fn9725(m, b+136, b+496, ma, cY, mb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[417]))) = cZ
	if cZ == 0 {
		goto a
	}
	a0 = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = mc
	md = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = md
	me = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[44])))
	mf = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[419])))
	mg = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[420])))
	c0 = Fn9725(m, b+132, b+496, me, mf, mg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[421]))) = c0
	if c0 == 0 {
		goto a
	}
	a1 = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = mh
	mi = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[422])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = mi
	mj = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[44])))
	mk = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[423])))
	ml = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[424])))
	c1 = Fn9725(m, b+128, b+496, mj, mk, ml, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[425]))) = c1
	if c1 == 0 {
		goto a
	}
	a2 = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = mm
	mn = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[426])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = mn
	mo = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[44])))
	mp = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[427])))
	mq = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[428])))
	c2 = Fn9725(m, b+124, b+496, mo, mp, mq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[429]))) = c2
	if c2 == 0 {
		goto a
	}
	a3 = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = mr
	ms = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[430])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ms
	mt = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[44])))
	mu = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[362])))
	mv = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[431])))
	c3 = Fn9725(m, b+120, b+496, mt, mu, mv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[432]))) = c3
	if c3 == 0 {
		goto a
	}
	ab = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = mw
	mx = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[433])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = mx
	my = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[434])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = my
	mz = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[44])))
	mA = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[362])))
	mB = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[435])))
	c4 = Fn9725(m, b+116, b+496, mz, mA, mB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[436]))) = c4
	if c4 == 0 {
		goto a
	}
	ac = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = mC
	mD = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = mD
	mE = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[437])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = mE
	mF = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[44])))
	mG = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[438])))
	mH = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[439])))
	c5 = Fn9725(m, b+112, b+496, mF, mG, mH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[440]))) = c5
	if c5 == 0 {
		goto a
	}
	z = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = mI
	mJ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[433])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = mJ
	mK = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = mK
	mL = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[441])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = mL
	mM = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[44])))
	mN = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[442])))
	mO = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[443])))
	c6 = Fn9725(m, b+108, b+496, mM, mN, mO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[444]))) = c6
	if c6 == 0 {
		goto a
	}
	ad = m.G1
	mP = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = mP
	mQ = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = mQ
	mR = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[445])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = mR
	mS = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[44])))
	mT = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[446])))
	mU = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[439])))
	c7 = Fn9725(m, b+104, b+496, mS, mT, mU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[447]))) = c7
	if c7 == 0 {
		goto a
	}
	A = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = mV
	mW = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = mW
	mX = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = mX
	mY = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[448])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = mY
	mZ = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[44])))
	m0 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[449])))
	m1 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[450])))
	c8 = Fn9725(m, b+100, b+496, mZ, m0, m1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[451]))) = c8
	if c8 == 0 {
		goto a
	}
	a4 = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = m2
	m3 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[452])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = m3
	m4 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[44])))
	m5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[453])))
	m6 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[454])))
	c9 = Fn9725(m, b+96, b+496, m4, m5, m6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[455]))) = c9
	if c9 == 0 {
		goto a
	}
	B = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = m7
	m8 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = m8
	m9 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = m9
	na = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[456])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = na
	nb = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[44])))
	nc = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[457])))
	nd = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[458])))
	da = Fn9725(m, b+92, b+496, nb, nc, nd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[459]))) = da
	if da == 0 {
		goto a
	}
	q = m.G1
	o4 = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[460])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = o4
	ne = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[461])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = ne
	o5 = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[462])))
	*(*int64)(unsafe.Add(a, uint32(b)+508)) = o5
	db = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = db
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = db
	nf = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[463])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = nf
	ng = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[44])))
	nh = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[464])))
	ni = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[465])))
	dc = Fn9725(m, b+88, b+496, ng, nh, ni, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[466]))) = dc
	if dc == 0 {
		goto a
	}
	k = m.G1
	nj = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = nj
	nk = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[467])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = nk
	nl = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[468])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = nl
	nm = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = nm
	nn = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = nn
	no = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[469])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = no
	np = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[44])))
	nq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[97])))
	nr = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[470])))
	dd = Fn9725(m, b+84, b+496, np, nq, nr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[471]))) = dd
	if dd == 0 {
		goto a
	}
	a5 = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = ns
	nt = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[472])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = nt
	nu = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[44])))
	nv = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[473])))
	nw = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[474])))
	de = Fn9725(m, b+80, b+496, nu, nv, nw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[475]))) = de
	if de == 0 {
		goto a
	}
	a6 = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = nx
	ny = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[476])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ny
	nz = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[44])))
	nA = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[381])))
	nB = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[477])))
	df = Fn9725(m, b+76, b+496, nz, nA, nB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[478]))) = df
	if df == 0 {
		goto a
	}
	a7 = m.G1
	nC = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = nC
	nD = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[479])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = nD
	nE = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[44])))
	nF = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[97])))
	nG = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[480])))
	dg = Fn9725(m, b+72, b+496, nE, nF, nG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[481]))) = dg
	if dg == 0 {
		goto a
	}
	ae = m.G1
	nH = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = nH
	nI = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[482])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = nI
	nJ = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[483])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = nJ
	nK = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[44])))
	nL = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[97])))
	nM = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[484])))
	dh = Fn9725(m, b+68, b+496, nK, nL, nM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[485]))) = dh
	if dh == 0 {
		goto a
	}
	af = m.G1
	nN = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = nN
	nO = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[486])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = nO
	o6 = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[487])))
	*(*int64)(unsafe.Add(a, uint32(b)+500)) = base.I64_rotl(o6, int64(32))
	nP = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[44])))
	nQ = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[488])))
	nR = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[489])))
	di = Fn9725(m, b+64, b+496, nP, nQ, nR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[490]))) = di
	if di == 0 {
		goto a
	}
	a8 = m.G1
	nS = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = nS
	nT = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[491])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = nT
	nU = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[44])))
	nV = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[97])))
	nW = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[492])))
	dj = Fn9725(m, b+60, b+496, nU, nV, nW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[493]))) = dj
	if dj == 0 {
		goto a
	}
	a9 = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = nX
	nY = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[494])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nY
	nZ = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[44])))
	n0 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[427])))
	n1 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[495])))
	dk = Fn9725(m, b+56, b+496, nZ, n0, n1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[496]))) = dk
	if dk == 0 {
		goto a
	}
	ag = m.G1
	n2 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = n2
	n3 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = n3
	n4 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[497])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n4
	n5 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[44])))
	n6 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[409])))
	n7 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[498])))
	dl = Fn9725(m, b+52, b+496, n5, n6, n7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[499]))) = dl
	if dl == 0 {
		goto a
	}
	ah = m.G1
	n8 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = n8
	n9 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = n9
	oa = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[500])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = oa
	ob = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[44])))
	oc = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[370])))
	od = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[501])))
	dm = Fn9725(m, b+48, b+496, ob, oc, od, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[502]))) = dm
	if dm == 0 {
		goto a
	}
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = dn
	bj = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[503])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = oe
	of = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[44])))
	og = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[504])))
	oh = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[505])))
	do = Fn9725(m, b+44, b+496, of, og, oh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[506]))) = do
	if do == dn {
		goto a
	}
	ba = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = oi
	oj = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[507])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = oj
	ok = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[44])))
	ol = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[508])))
	om = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[509])))
	dp = Fn9725(m, b+40, b+496, ok, ol, om, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[510]))) = dp
	if dp == 0 {
		goto a
	}
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = dq
	bk = m.G1
	on = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[511])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = on
	oo = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[44])))
	op = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[512])))
	oq = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[513])))
	dr = Fn9725(m, b+36, b+496, oo, op, oq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[514]))) = dr
	if dr == dq {
		goto a
	}
	bb = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = or
	os = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[515])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = os
	ot = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[44])))
	ou = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[516])))
	ov = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[517])))
	ds = Fn9725(m, b+32, b+496, ot, ou, ov, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[518]))) = ds
	if ds == 0 {
		goto a
	}
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = dt
	bl = m.G1
	ow = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[519])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ow
	ox = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[44])))
	oy = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[520])))
	oz = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[521])))
	du = Fn9725(m, b+28, b+496, ox, oy, oz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[522]))) = du
	if du == dt {
		goto a
	}
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = dv
	bm = m.G1
	oA = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[523])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = oA
	oB = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[44])))
	oC = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[524])))
	oD = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[525])))
	dw = Fn9725(m, b+24, b+496, oB, oC, oD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[526]))) = dw
	if dw == dv {
		goto a
	}
	C = m.G1
	oE = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = oE
	oF = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[527])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = oF
	oG = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = oG
	oH = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[528])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = oH
	oI = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[44])))
	oJ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[529])))
	oK = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[530])))
	dx = Fn9725(m, b+20, b+496, oI, oJ, oK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[531]))) = dx
	if dx == 0 {
		goto a
	}
	bc = m.G1
	oL = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[532])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = oL
	oM = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[533])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = oM
	oN = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[44])))
	oO = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[534])))
	oP = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[535])))
	dy = Fn9725(m, b+16, b+496, oN, oO, oP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[536]))) = dy
	if dy == 0 {
		goto a
	}
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = dz
	bn = m.G1
	oQ = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[537])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = oQ
	oR = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[44])))
	oS = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[538])))
	oT = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[539])))
	dA = Fn9725(m, b+12, b+496, oR, oS, oT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[540]))) = dA
	if dA == dz {
		goto a
	}
	l = m.G1
	oU = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[541])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = oU
	oV = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[542])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = oV
	oW = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[543])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = oW
	oX = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = oX
	oY = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[419])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = oY
	oZ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[544])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = oZ
	o0 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[44])))
	o1 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[370])))
	o2 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[545])))
	dB = Fn9725(m, b+8, b+496, o0, o1, o2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[546]))) = dB
	if dB == 0 {
		goto a
	}
	dC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dC {
		bd = 0
		goto b
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dD
	bo = 0
	if dD == bo {
		dG = bo
		goto c
	}
	bd = bo
b:
	m.G0 = b + 544
	return bd
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bd = dG
	goto b
a:
	dE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dE {
		bd = bq
		goto b
	}
	bp = -1
	dF = dE + bp
	*(*int32)(unsafe.Add(a, uint32(c))) = dF
	if dF != 0 {
		bd = bp
		goto b
	}
	dG = bp
	goto c
}
func Fn10579(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	kt = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[547])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = kt
	km = *(*int64)(unsafe.Add(a, uint32(bc)+uint32(_consts[548])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(bc)+uint32(_consts[549])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(bc)+uint32(_consts[550])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(bc)+uint32(_consts[551])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aG + 41511
	le = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto bR
	}
	eQ = aG + 4913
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
	eS = aG + 21592
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eS
	lf = m.G15
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	lh = m.Env.PyErr_Format(m, lg, aG+102398, b)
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
	Fn10340(m, e7+41498, 902, e7+2409)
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
	Fn10340(m, jJ+41498, J, jJ+2409)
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
	lj = m.G23
	if f == lj {
		goto aE
	}
	lk = m.G24
	if f == lk {
		goto aE
	}
	ll = m.G5
	if f != ll {
		goto b1
	}
aE:
	lm = m.G23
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
	lp = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[552])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = lp
	lq = m.G35
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	aH = Fn10330(m, lr, b+116, -2147483647)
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
	Fn10373(m, aH, b2, b2, b2)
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
	bT = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[553])))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[554])))
	if eN < 1 {
		goto aG
	}
	lc = *(*int32)(unsafe.Add(a, uint32(bT)+16))
	if lc != 16 {
		goto aG
	}
	eO = m.G1
	eP = eN + -1
	*(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[554]))) = eP
	be = *(*int32)(unsafe.Add(a, uint32(eO+952324+eP<<2)+3156))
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
	kv = Fn10470(m, l3, l1+l2<<2, b+112, c0, b+160, l2, cS, ku+41511, c0)
	a = m.M
	if kv < c0 {
		goto s
	}
	kw = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if kw != 0 {
		goto b7
	}
	kx = m.G24
	ek = *(*int32)(unsafe.Add(a, uint32(kx)))
	if 1073741823 < ek {
		goto b8
	}
	ky = m.G24
	*(*int32)(unsafe.Add(a, uint32(ky))) = ek + 1
b8:
	kz = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = kz
b7:
	kA = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if kA != 0 {
		goto b9
	}
	kB = m.G24
	el = *(*int32)(unsafe.Add(a, uint32(kB)))
	if 1073741823 < el {
		goto ca
	}
	kC = m.G24
	*(*int32)(unsafe.Add(a, uint32(kC))) = el + 1
ca:
	kD = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = kD
b9:
	kE = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if kE != 0 {
		goto cb
	}
	kF = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[555])))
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
	c2 = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[556])))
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
	c3 = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[557])))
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
	bM = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[558])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bN + 41511
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bN + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bN + 102944
	kQ = m.G15
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	kS = m.Env.PyErr_Format(m, kR, bN+102398, b+80)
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
	kU = m.G24
	eD = *(*int32)(unsafe.Add(a, uint32(kU)))
	if 1073741823 < eD {
		goto cu
	}
	kV = m.G24
	*(*int32)(unsafe.Add(a, uint32(kV))) = eD + 1
cu:
	kW = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = kW
ct:
	kX = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if kX != 0 {
		goto cv
	}
	kY = m.G24
	eE = *(*int32)(unsafe.Add(a, uint32(kY)))
	if 1073741823 < eE {
		goto cw
	}
	kZ = m.G24
	*(*int32)(unsafe.Add(a, uint32(kZ))) = eE + 1
cw:
	k0 = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = k0
cv:
	k1 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if k1 != 0 {
		goto cx
	}
	k2 = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[555])))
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
	dc = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[556])))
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
	dd = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[557])))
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
	bQ = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[558])))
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
	eQ = aG + 5666
	goto bS
bT:
	eR = 1
	goto bU
bV:
	eS = aG + 102944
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
	nO = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[559])))
	ao = Fn10323(m, nO)
	a = m.M
	if ao == 0 {
		bz = ax
		goto f
	}
	nP = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[560])))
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
	mu = m.G23
	if c == mu {
		goto aQ
	}
	mv = m.G24
	if c == mv {
		goto aQ
	}
	mw = m.G5
	if c != mw {
		goto cU
	}
aQ:
	mx = m.G23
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
	di = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[561])))
	fw = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < fw {
		dj = di
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(di))) = fw + 1
	lH = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[561])))
	dj = lI
cY:
	bg = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[562])))
	lK = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[563])))
	lL = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[564])))
	lM = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[565])))
	dk = Fn10322(m, bg+834756, lJ, d, lK, lL, lM)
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
	lw = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[566])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = lw
	fq = b + 116
	lx = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[567])))
	ly = m.G11
	dh = *(*int32)(unsafe.Add(a, uint32(ly)+4))
	if lx != dh {
		goto c0
	}
	fr = 24
c1:
	lB = m.G11
	fs = *(*int32)(unsafe.Add(a, uint32(lB+fr)))
	if fs == 0 {
		goto aS
	}
	lC = m.G11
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
	lE = m.G11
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
	lT = m.G10
	b3 = Fn10330(m, lT, b+116, -2147483647)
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
	du = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[568])))
	f4 = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < f4 {
		dv = du
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = f4 + 1
	mo = m.G1
	mp = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[568])))
	dv = mp
c9:
	dw = 0
	bk = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[562])))
	mr = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[563])))
	ms = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[564])))
	mt = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[569])))
	dx = Fn10322(m, bk+834772, mq, dw, mr, ms, mt)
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
	md = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[566])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = md
	fY = b + 116
	me = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[567])))
	mf = m.G10
	dt = *(*int32)(unsafe.Add(a, uint32(mf)+4))
	if me != dt {
		goto dc
	}
	fZ = 24
dd:
	mi = m.G10
	f0 = *(*int32)(unsafe.Add(a, uint32(mi+fZ)))
	if f0 == 0 {
		goto aW
	}
	mj = m.G10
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
	lW = m.G15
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
	lY = Fn10487(m, ar, al)
	a = m.M
	ds = lY
aX:
	if ds == 0 {
		bz = b4
		goto f
	}
af:
	fU = m.G1
	Fn10340(m, fU+41498, 945, fU+2409)
	a = m.M
	Fn10481(m, bh, b+220, b+212, b+216)
	a = m.M
	ma = m.G23
	if e == ma {
		goto dh
	}
	mb = m.G24
	if e != mb {
		goto di
	}
dh:
	mc = m.G23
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
	l8 = m.G20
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
	ml = m.G10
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
	mA = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[570])))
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
	mB = m.G25
	mC = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[558])))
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
	gp = Fn10533(m, eL, bl)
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
	mI = m.G22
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
	mE = m.G25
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
	mN = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[571])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = mN
	mO = m.G35
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	aL = Fn10330(m, mP, b+116, -2147483647)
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
	Fn10373(m, aL, b7, b7, b7)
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
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[572])))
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
	mS = m.G12
	if gz == mS {
		goto dB
	}
	mT = m.G29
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
	gG = m.G24
	gH = m.G23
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
	mX = m.G12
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
	m2 = m.G23
	if g == m2 {
		goto a7
	}
	m3 = m.G24
	if g == m3 {
		goto a7
	}
	m4 = m.G5
	if g != m4 {
		goto dI
	}
a7:
	m5 = m.G23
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
	nI = Fn10502(m)
	a = m.M
	if nI != 0 {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dX
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dV
	nJ = m.G1
	nK = m.G35
	nL = *(*int32)(unsafe.Add(a, uint32(nK)))
	nM = m.Env.PyErr_Format(m, nL, nJ+44210, b+64)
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
	mZ = m.G30
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	m1 = Fn10362(m, gP, m0)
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
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[573])))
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
	m8 = m.G29
	if g6 == m8 {
		goto dQ
	}
	m9 = m.G12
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
	np = m.G23
	if u == np {
		goto bn
	}
	nq = m.G24
	if u == nq {
		goto bn
	}
	nr = m.G5
	if u != nr {
		goto dU
	}
bn:
	ns = m.G23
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
	dV = nk + 21592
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
	nd = m.G35
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	nf = m.Env.PyErr_Format(m, ne, nc+102482, b+32)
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
	hf = 21592
d4:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = he + hf
	ng = m.G35
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	ni = m.Env.PyErr_Format(m, nh, he+44210, b+48)
	a = m.M
	by = dJ
	goto h
d3:
	hf = 102944
	goto d4
dY:
	nl = m.G1
	aN = m.T0[ch].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if aN == 0 {
		dV = nl + 102944
		dW = 0
		dX = 1
		goto aj
	}
	nm = m.G1
	bs = m.T0[ch].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if bs == 0 {
		dV = nm + 21592
		dW = aN
		dX = 2
		goto aj
	}
	hr = 0
	nn = m.T0[ch].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	no = Fn10500(m, nn, 3)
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
	nB = m.G23
	if j == nB {
		goto br
	}
	nC = m.G24
	if j == nC {
		goto br
	}
	nD = m.G5
	if j != nD {
		goto d5
	}
br:
	nE = m.G23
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
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[574])))
	nv = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	nw = m.G11
	if nv == nw {
		aO = ci
		goto d8
	}
	hI = Fn10505(m, ci, nu)
	a = m.M
	if hI == 0 {
		dU = am
		goto ak
	}
	aO = hI
d8:
	nx = m.G1
	ny = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[575])))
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
	nz = m.G35
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	aQ = Fn10330(m, nA, b+116, -2147483647)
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
	Fn10373(m, aQ, ck, ck, ck)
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
	an = Fn10330(m, t, gK, -2147483647)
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
	aw = Fn10330(m, t, gK, -2147483647)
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
	iE = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[576])))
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
	nX = m.G11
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
	oa = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[577])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = oa
	ob = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[578])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ob
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ad
	oc = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	iL = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	ay = Fn10546(m, b+200, oc+88, iL<<25>>31+int32(uint32(iL)>>2)&7)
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
	nY = m.G25
	if d1 != nY {
		goto el
	}
	nZ = m.G25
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
	n2 = m.G22
	if d1 == n2 {
		n3 = m.G22
		n4 = *(*int32)(unsafe.Add(a, uint32(n3)+44))
		n5 = m.T0[n4].(func(*base.Module, int32) int32)(m, v)
		a = m.M
		cq = n5
		goto bE
	}
	n6 = m.G1
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[574])))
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
	oe = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[558])))
	aR = Fn10531(m, bR, oe)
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
	oh = m.G45
	oi = *(*int32)(unsafe.Add(a, uint32(oh)))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = oi
	oj = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[579])))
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
	Fn10302(m, cs)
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
	Fn10490(m, bh, Y, aq, Z)
	a = m.M
	a6 = b
	a7 = f
	a8 = e
	a9 = d
	ba = i6
	goto d
}
func Fn11564(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	pE = *(*int64)(unsafe.Add(a, uint32(dB)+uint32(_consts[580])))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = pE
	pF = *(*int64)(unsafe.Add(a, uint32(dB)+uint32(_consts[581])))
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
	*(*int32)(unsafe.Add(a, uint32(c))) = aK + 43861
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aK + 21592
	kX = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto bv
	}
	dM = aK + 4913
bw:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dM
	if l2 < 2 {
		goto bx
	}
	dN = 3
by:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dN
	kY = m.G15
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	k0 = m.Env.PyErr_Format(m, kZ, aK+102398, c)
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
	Fn11252(m, kR+43776, 1251, kR+2891)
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
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cK + 43861
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cK + 5666
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = cK + 21592
	pB = m.G15
	pC = *(*int32)(unsafe.Add(a, uint32(pB)))
	pD = m.Env.PyErr_Format(m, pC, cK+102398, c+32)
	a = m.M
	goto p
g:
	k1 = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[582])))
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
	Fn11252(m, kt+43776, o, kt+2891)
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
	kU = Fn11405(m, l3, l1+l2<<2, c+64, c+80, l2, cP, kT+43861)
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
	dM = aK + 5666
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
	lw = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[583])))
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
	Fn11302(m, aN, ad, ad, ad)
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
	k5 = m.G23
	if A == k5 {
		goto ac
	}
	k6 = m.G24
	if A == k6 {
		goto ac
	}
	k7 = m.G5
	if A != k7 {
		goto bS
	}
ac:
	k8 = m.G23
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
	la = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[584])))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = la
	dW = 1253
	lb = m.G35
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	aL = Fn11261(m, lc, c+68, -2147483647)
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
	d1 = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[585])))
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
	Fn11302(m, aL, ab, ab, ab)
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
	lh = m.G23
	if C == lh {
		goto ae
	}
	li = m.G24
	if C == li {
		goto ae
	}
	lj = m.G5
	if C != lj {
		goto bZ
	}
ae:
	lk = m.G23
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
	lm = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[586])))
	ac = Fn11250(m, lm)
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
	d8 = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[587])))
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
	lu = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[588])))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = lu
	aN = Fn11261(m, aM, eh, eg)
	a = m.M
	Fn11230(m, cZ)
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
	lx = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[589])))
	c1 = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[590])))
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
	ew = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[591])))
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
	lz = m.G17
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	lB = m.Env.PyErr_GivenExceptionMatches(m, eu, lA)
	a = m.M
	if lB == 0 {
		goto ak
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cd:
	ev = Fn11271(m, c1)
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
	eA = Fn11426(m, ak, al)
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
	ff = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[592])))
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
	lG = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[589])))
	c3 = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[590])))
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
	eI = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[593])))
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
	lI = m.G17
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	lK = m.Env.PyErr_GivenExceptionMatches(m, eG, lJ)
	a = m.M
	if lK == 0 {
		goto ao
	}
	m.Env.PyErr_Clear(m)
	a = m.M
co:
	eH = Fn11271(m, c3)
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
	eM = Fn11426(m, ak, am)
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
	eQ = Fn11452(m, d, aC, eP)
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
	lP = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[589])))
	c5 = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[590])))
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
	eV = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[594])))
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
	lR = m.G17
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	lT = m.Env.PyErr_GivenExceptionMatches(m, eT, lS)
	a = m.M
	if lT == 0 {
		goto as
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cu:
	eU = Fn11271(m, c5)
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
	e0 = Fn11426(m, ak, an)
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
	e3 = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[592])))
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
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[595])))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = l7
	l8 = m.G35
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	aR = Fn11261(m, l9, c+68, -2147483647)
	a = m.M
	if aR == c6 {
		fc = c6
		goto av
	}
	bJ = 0
	Fn11302(m, aR, bJ, bJ, bJ)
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
	bI = Fn11452(m, ao, aC, e6)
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
	fi = Fn11462(m, y, ap)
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
	mj = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[596])))
	fq = Fn11458(m, Q, mj)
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
	fl = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[592])))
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
	f = Fn11450(m, e, d, c8)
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
	c7 = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[596])))
	fr = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < fr {
		bK = c7
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = fr + 1
	ml = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[596])))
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
	fv = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[597])))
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
	g = Fn11452(m, f, aq, fx)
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
	ms = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[596])))
	fB = Fn11479(m, g, ms)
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
	fC = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[598])))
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
	pp = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[596])))
	jj = Fn11451(m, J, pp)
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
	jm = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[599])))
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
	fS = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[600])))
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
	fI = Fn11458(m, g, aE)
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
	fL = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[597])))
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
	c9 = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[596])))
	fP = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < fP {
		bM = c9
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = fP + 1
	mC = m.G1
	mD = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[596])))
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
	mI = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[589])))
	da = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[601])))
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
	fZ = Fn11426(m, ae, as)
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
	mK = m.G17
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	mM = m.Env.PyErr_GivenExceptionMatches(m, fW, mL)
	a = m.M
	if mM == 0 {
		goto aA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c3:
	fX = Fn11271(m, da)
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
	z = Fn11450(m, f, v, 1)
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
	f4 = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[602])))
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
	f9 = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[596])))
	if f == f9 {
		goto J
	}
	ga = *(*int32)(unsafe.Add(a, uint32(f)+4))
	mT = m.G25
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
	mY = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[596])))
	gd = Fn11458(m, f, mY)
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
	ge = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[603])))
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
	mV = m.G22
	if ga == mV {
		pG = *(*float64)(unsafe.Add(a, uint32(f)+8))
		db = base.F64_ne(pG, float64(0))
		goto aR
	}
	gb = 0
	mW = m.Env.PyObject_RichCompare(m, f, f9, int32(3))
	a = m.M
	gc = Fn11425(m, mW)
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
	gh = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[598])))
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
	gm = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[597])))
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
	nf = m.G25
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
	nm = Fn11453(m, s, u, 0)
	a = m.M
	v = nm
	goto f
aT:
	nk = m.G25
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
	gL = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[604])))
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
	nt = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[589])))
	de = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[590])))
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
	gS = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[593])))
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
	nv = m.G17
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	nx = m.Env.PyErr_GivenExceptionMatches(m, gQ, nw)
	a = m.M
	if nx == 0 {
		goto aC
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dw:
	gR = Fn11271(m, de)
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
	nD = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[605])))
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
	g5 = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[606])))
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
	av = Fn11450(m, au, z, 1)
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
	g9 = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[606])))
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
	hf = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[607])))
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
	ax = Fn11450(m, aw, z, 1)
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
	hj = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[607])))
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
	hp = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[606])))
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
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[596])))
	az = Fn11554(m, ay, nZ)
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
	ht = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[608])))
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
	df = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[596])))
	hz = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < hz {
		bO = df
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = hz + 1
	n5 = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[596])))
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
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[609])))
	hE = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[598])))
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
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[596])))
	hK = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[597])))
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
	hO = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[604])))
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
	hR = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[610])))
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
	om = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[605])))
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
	h1 = *(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[611])))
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
	h3 = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[612])))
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
	h9 = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[613])))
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
	ib = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[603])))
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
	ii = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[614])))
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
	ik = *(*int32)(unsafe.Add(a, uint32(oH)+uint32(_consts[607])))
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
	iq = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[592])))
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
	is = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[606])))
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
	iz = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[609])))
	iA = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[598])))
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
	iF = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[596])))
	iG = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[597])))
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
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[615])))
	S = Fn11250(m, o0)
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
	iJ = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[600])))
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
	aA = Fn11261(m, aV, iP, iQ)
	a = m.M
	Fn11230(m, dk)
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
	iV = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[616])))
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
	i1 = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[608])))
	pc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i2 = *(*int32)(unsafe.Add(a, uint32(pc)+76))
	if i2 == 0 {
		goto eH
	}
	pd = m.G24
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
	pf = m.G24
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
	i7 = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[602])))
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
	pn = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[617])))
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
	pA = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[583])))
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
	jr = Fn11556(m, r, E)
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
	pw = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[618])))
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
	bT = Fn11450(m, r, x, 1)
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
	py = *(*int32)(unsafe.Add(a, uint32(px)+uint32(_consts[596])))
	jH = Fn11451(m, bT, py)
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
