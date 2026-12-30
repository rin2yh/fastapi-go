//go:build !arm64 && !amd64

package p46

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p45"
	"unsafe"
)

func Fn601(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G11
	d = m.G12
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn2759(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l7, b, fa, l8, c6, fb, dN, fc, dO, fd, l9, ma, dP, fe, dQ, ff int32
	var c7, mb, mc, md, me, mf, fg, dR, dS, fh, mg, fi, fj, dT, a4, a5 int32
	var mh, mi, mj, mk, fk, fl, c8, c9, dU, fm, ml, fn, fo, ab, mm, mn int32
	var fp, fq, fr, fs, ft, c, fu, mo, da, mp, fv, mq, fw, mr, ms, o int32
	var fx, fy, fz, mt, mu, k, fA, dV, fB, fC, fD, mv, mw, mx, fE, fF int32
	var fG, a6, my, db, dW, fH, dc, fI, mz, dX, mA, bS, fJ, fK, mB, mC int32
	var mD, fL, z, mE, fM, mF, fN, mG, mH, A, fO, fP, mI, mJ, dY, dZ int32
	var fQ, fR, fS, fT, bT, fU, a7, fV, mK, fW, fX, fY, fZ, f0, mL, f1 int32
	var d0, mM, f2, mN, mO, p, d1, mP, mQ, mR, mS, f3, f4, dd, f5, f6 int32
	var f7, f8, f9, ga, gb, mT, d2, mU, bU, gc, gd, mV, mW, mX, ge, B int32
	var mY, gf, mZ, gg, m0, m1, v, gh, gi, m2, gj, d3, m3, gk, m4, m5 int32
	var a8, m6, m7, d4, d5, gl, gm, gn, gp, a9, gq, bV, gr, gs, gt, gu int32
	var gv, gw, gx, gy, h, m8, bW, m9, na, d6, nb, nc, nd, ne, C, nf int32
	var ng, nh, ni, nj, d7, gz, gA, gB, gC, d8, gD, nk, gE, nl, gF, nm int32
	var gG, nn, no, d, ac, np, gH, d9, nq, gI, nr, ns, ad, ea, gJ, gK int32
	var nt, nu, nv, bX, gL, gM, gN, nw, nx, ny, ba, gO, l, gP, gQ, nz int32
	var bb, gR, gS, D, E, nA, eb, gT, nB, bY, ec, gU, nC, bc, gV, gW int32
	var gX, gY, nD, nE, nF, gZ, g0, nG, nH, nI, bZ, b0, g1, g2, g3, g4 int32
	var g5, g6, g7, g8, ed, g9, ha, nJ, hb, nK, nL, ae, hc, ee, nM, hd int32
	var he, hf, i, hg, hh, hi, nN, ef, hj, nO, nP, hk, eg, hl, hm, hn int32
	var nQ, eh, nR, b1, ho, hp, nS, nT, nU, hq, F, nV, hr, nW, hs, nX int32
	var nY, G, ht, hu, nZ, n0, ei, ej, hv, hw, hx, hy, b2, bd, hz, hA int32
	var n1, n2, hB, hC, hD, hE, hF, af, hG, n3, hH, hI, hJ, n4, ek, hK int32
	var n5, n6, hL, el, hM, hN, n7, n8, R, n9, hO, oa, hP, ob, oc, H int32
	var be, hQ, hR, od, oe, em, en, hS, hT, hU, hV, eo, b3, hW, hX, of int32
	var og, hY, hZ, h0, ag, h1, oh, h2, h3, h4, oi, ep, h5, oj, ok, h6 int32
	var eq, h7, h8, ol, om, S, on, h9, oo, ia, op, oq, I, ib, ic, id int32
	var ie, ig, or, os, er, es, ih, ii, ij, ik, et, b4, il, im, ot, ou int32
	var in, io, ip, ov, ow, T, ox, iq, oy, ir, oz, oA, w, is, it, eu int32
	var b5, oB, oC, oD, oE, b6, oF, oG, ev, ew, iu, iv, iw, ix, ex, iy int32
	var b7, iz, iA, iB, iC, iD, iE, e, oH, oI, f, iF, de, iG, oJ, oK int32
	var oL, iH, iI, oM, oN, oO, iJ, iK, oP, oQ, oR, ey, b8, oS, oT, oU int32
	var oV, g, b9, oW, oX, U, iL, oY, iM, oZ, iN, o0, o1, n, iO, iP int32
	var iQ, J, df, ah, iR, iS, iT, iU, dg, iV, o2, iW, o3, o4, o5, iX int32
	var iY, iZ, o6, o7, ez, eA, i0, i1, i2, i3, i4, bf, dh, i5, o8, o9 int32
	var pa, pb, pc, ai, i6, j, i7, i8, i9, ja, jb, jc, eB, jd, je, jf int32
	var di, pd, jg, pe, jh, pf, pg, K, ph, ji, pi, jj, pj, pk, q, jk int32
	var jl, pl, pm, pn, po, jm, jn, jo, jp, jq, jr, js, jt, ju, jv, jw int32
	var jx, pp, pq, pr, jy, jz, ps, pt, pu, jA, ca, pv, pw, px, py, r int32
	var jB, cb, pz, pA, V, jC, pB, jD, pC, jE, pD, pE, s, jF, jG, jH int32
	var jI, jJ, W, dj, aj, jK, pF, jL, pG, pH, pI, jM, jN, eC, jO, jP int32
	var pJ, pK, eD, eE, jQ, jR, jS, jT, bg, jU, dk, jV, pL, pM, ak, jW int32
	var jX, jY, jZ, j0, j1, j2, j3, eF, j4, j5, j6, dl, j7, j8, j9, ka int32
	var kb, kc, kd, ke, kf, kg, pN, pO, X, pP, kh, pQ, ki, pR, pS, x int32
	var kj, kk, kl, km, kn, ko, kp, kq, kr, ks, kt, ku, pT, pU, Y, pV int32
	var pW, eG, eH, kv, kw, kx, ky, kz, cc, eI, kA, pX, pY, bh, kB, kC int32
	var pZ, p0, eJ, eK, kD, kE, kF, kG, kH, bi, dm, kI, p1, al, kJ, dn int32
	var kK, kL, kM, kN, kO, kP, eL, kQ, kR, kS, eM, kT, kU, L, kV, kW int32
	var eN, eO, eP, eQ, eR, eS, eT, eU, eV, cd, eW, eX, eY, eZ, e0, e1 int32
	var e2, e3, e4, e5, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, e6 int32
	var kX, kY, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, N, O, P int32
	var Q, cp, kZ, k0, k1, k2, k3, k4, k5, k6, k7, k8, k9, la, lb, lc int32
	var ld, le, lf, lg, am, cq, bu, bv, e7, an, ao, ap, aq, ar, as, lh int32
	var li, lj, lk, Z, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, ll int32
	var lm, ln, lo, lp, lq, lr, ls, lt, lu, lv, lw, lx, aE, aF, aG, aH int32
	var aI, aJ, aK, aL, aM, aN, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA int32
	var cB, cC, ly, lz, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH int32
	var bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, lA, lB, cD, cE, cF, cG int32
	var cH, cI, cJ, cK, cL, cM, do, dp, dq, dr, ds, dt, du, dv, dw, dx int32
	var lC, lD, cN, cO, cP, cQ, cR, cS, cT, cU, cV, dy, dz, dA, dB, dC int32
	var dD, dE, dF, dG, lE, lF, dH, cW, cX, cY, cZ, c0, c1, c2, lG, e8 int32
	var aO, aP, aQ, aR, aS, aT, aU, aV, lH, lI, aW, aX, aY, aZ, a0, a1 int32
	var a2, lJ, lK, lL, lM, lN, lO, lP, lQ, t, u, lR, aa, y, a3, lS int32
	var lT, dI, lU, lV, dJ, lW, lX, c3, dK, p2, p3, p4, dL, lY, lZ, dM int32
	var l4, l5, l6, c4, c5 int32
	var p5, e9 int64
	_, _, _ = md, mm, p4
	l7 = m.G0
	b = l7 - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	fa = m.G1
	l8 = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l8
	p5 = *(*int64)(unsafe.Add(a, uint32(fa)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p5
	if l3 == 0 {
		goto T
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if c6 < 0 {
		goto h
	}
	if c6 == 0 {
		goto T
	}
	fb = l1 + l2<<2
	switch l2 {
	case 0:
		goto bp
	case 1:
		goto U
	case 2:
		goto bq
	default:
	}
br:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	c7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = c7 + 65515
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c7 + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c7 + 21106
	mb = m.G13
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	md = m.Env.PyErr_Format(m, mc, c7+104387, b)
	a = m.M
i:
	dM = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if dM == 0 {
		goto s
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < l4 {
		goto s
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = l5
	if l5 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
s:
	l6 = m.G1
	Fn2460(m, l6+65464, 569, l6+2690)
	a = m.M
	c4 = 0
	c5 = b
j:
	m.G0 = c5 + 96
	return c4
h:
	dL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if dL == 0 {
		goto i
	}
	lY = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < lY {
		goto i
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = lZ
	if lZ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
	goto i
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	dK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dK + 65515
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dK + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dK + 21106
	p2 = m.G13
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)))
	p4 = m.Env.PyErr_Format(m, p3, dK+104387, b+32)
	a = m.M
	goto h
bs:
	c3 = a4 + 2
	goto e
bt:
	c3 = a4 + 3
	goto e
k:
	fl = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[2])))
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	dU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[3])))
	if fm < 1 {
		goto V
	}
	ml = *(*int32)(unsafe.Add(a, uint32(c8)+16))
	if ml != 28 {
		goto V
	}
	fn = m.G1
	fo = fm + -1
	*(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[3]))) = fo
	ab = *(*int32)(unsafe.Add(a, uint32(fn+805924+fo<<2)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(ab)+24)) = 0
	e9 = 0
	*(*int64)(unsafe.Add(a, uint32(ab)+16)) = e9
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = e9
	*(*int64)(unsafe.Add(a, uint32(ab))) = e9
	mm = m.Env.PyObject_Init(m, ab, c8)
	a = m.M
	m.Env.PyObject_GC_Track(m, ab)
	a = m.M
	c = ab
bu:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c9
	fu = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < fu {
		da = c9
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = fu + 1
	mo = *(*int32)(unsafe.Add(a, uint32(c)+16))
	da = mo
bv:
	mp = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[5])))
	mq = *(*int32)(unsafe.Add(a, uint32(da)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(mq)+72))
	if fw == 0 {
		goto bw
	}
	mr = m.T0[fw].(func(*base.Module, int32, int32) int32)(m, da, fv)
	a = m.M
	o = mr
bx:
	fx = 570
	if o == 0 {
		t = fx
		u = c
		goto a
	}
	fy = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fy {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = fy + 1
by:
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fz
	mt = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	k = m.Env.PyObject_VectorcallMethod(m, mu, b+64, int32(-2147483647), fz)
	a = m.M
	fA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fA {
		goto t
	}
	dV = fA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dV
	if dV != 0 {
		fC = dV
		goto bz
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	fB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fB {
		goto t
	}
	fC = fB
bz:
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fD
	if fD != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
t:
	if k == 0 {
		t = fx
		u = c
		goto a
	}
	mv = *(*int32)(unsafe.Add(a, uint32(k)+4))
	mw = m.G37
	if mv != mw {
		goto W
	}
	mx = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, k)
	a = m.M
	if mx == 0 {
		goto W
	}
	fE = *(*int32)(unsafe.Add(a, uint32(k)))
	if fE <= 1073741823 {
		goto bA
	}
	dc = k
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dc
	fI = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[7])))
	dX = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[8])))
	mA = *(*int32)(unsafe.Add(a, uint32(dX)+12))
	bS = m.Env.X_PyDict_GetItem_KnownHash(m, mz, dX, mA)
	a = m.M
	if bS == 0 {
		goto bB
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < fJ {
		z = bS
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = fJ + 1
	z = bS
X:
	mE = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[9])))
	mF = *(*int32)(unsafe.Add(a, uint32(z)+4))
	fN = *(*int32)(unsafe.Add(a, uint32(mF)+72))
	if fN == 0 {
		goto bC
	}
	mG = m.T0[fN].(func(*base.Module, int32, int32) int32)(m, z, fM)
	a = m.M
	A = mG
bD:
	if A != 0 {
		goto bE
	}
	li = 572
	lj = z
	lk = 0
bF:
	Z = 0
	at = li
	au = lj
	av = Z
	aw = Z
	ax = Z
	ay = Z
	az = lk
	aA = Z
	aB = Z
	aC = Z
	aD = Z
l:
	ll = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ll {
		aE = at
		aF = av
		aG = aw
		aH = ax
		aI = ay
		aJ = az
		aK = aA
		aL = aB
		aM = aC
		aN = aD
		goto f
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = lm
	if lm != 0 {
		aE = at
		aF = av
		aG = aw
		aH = ax
		aI = ay
		aJ = az
		aK = aA
		aL = aB
		aM = aC
		aN = aD
		goto f
	}
	ln = at
	lo = au
	lp = aw
	lq = az
	lr = aA
	ls = aD
	lt = ax
	lu = ay
	lv = aC
	lw = av
	lx = aB
bG:
	m.Env.X_Py_Dealloc(m, lo)
	a = m.M
	aE = ln
	aF = lw
	aG = lp
	aH = lt
	aI = lu
	aJ = lq
	aK = lr
	aL = lx
	aM = lv
	aN = ls
f:
	if aN == 0 {
		bw = aE
		bx = b
		by = aF
		bz = aG
		bA = aH
		bB = aI
		bC = aJ
		bD = c
		bE = aK
		bF = aL
		bG = aM
		goto m
	}
	cr = aE
	cs = b
	ct = aF
	cu = aG
	cv = aH
	cw = aI
	cx = aJ
	cy = c
	cz = aK
	cA = aL
	cB = aM
	cC = aN
Y:
	ly = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < ly {
		bw = cr
		bx = cs
		by = ct
		bz = cu
		bA = cv
		bB = cw
		bC = cx
		bD = cy
		bE = cz
		bF = cA
		bG = cB
		goto m
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = lz
	if lz != 0 {
		bw = cr
		bx = cs
		by = ct
		bz = cu
		bA = cv
		bB = cw
		bC = cx
		bD = cy
		bE = cz
		bF = cA
		bG = cB
		goto m
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
	bw = cr
	bx = cs
	by = ct
	bz = cu
	bA = cv
	bB = cw
	bC = cx
	bD = cy
	bE = cz
	bF = cA
	bG = cB
m:
	if bz == 0 {
		cD = bw
		cE = bx
		cF = by
		cG = bA
		cH = bB
		cI = bC
		cJ = bD
		cK = bE
		cL = bF
		cM = bG
		goto v
	}
	bH = bw
	bI = bx
	bJ = by
	bK = bz
	bL = bA
	bM = bB
	bN = bC
	bO = bD
	bP = bE
	bQ = bF
	bR = bG
w:
	lA = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < lA {
		cD = bH
		cE = bI
		cF = bJ
		cG = bL
		cH = bM
		cI = bN
		cJ = bO
		cK = bP
		cL = bQ
		cM = bR
		goto v
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = lB
	if lB != 0 {
		cD = bH
		cE = bI
		cF = bJ
		cG = bL
		cH = bM
		cI = bN
		cJ = bO
		cK = bP
		cL = bQ
		cM = bR
		goto v
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
	cD = bH
	cE = bI
	cF = bJ
	cG = bL
	cH = bM
	cI = bN
	cJ = bO
	cK = bP
	cL = bQ
	cM = bR
v:
	if cF == 0 {
		cN = cD
		cO = cE
		cP = cG
		cQ = cH
		cR = cI
		cS = cJ
		cT = cK
		cU = cL
		cV = cM
		goto x
	}
	do = cD
	dp = cE
	dq = cF
	dr = cG
	ds = cH
	dt = cI
	du = cJ
	dv = cK
	dw = cL
	dx = cM
bH:
	lC = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < lC {
		cN = do
		cO = dp
		cP = dr
		cQ = ds
		cR = dt
		cS = du
		cT = dv
		cU = dw
		cV = dx
		goto x
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = lD
	if lD != 0 {
		cN = do
		cO = dp
		cP = dr
		cQ = ds
		cR = dt
		cS = du
		cT = dv
		cU = dw
		cV = dx
		goto x
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
	cN = do
	cO = dp
	cP = dr
	cQ = ds
	cR = dt
	cS = du
	cT = dv
	cU = dw
	cV = dx
x:
	if cR == 0 {
		dH = cN
		cW = cO
		cX = cP
		cY = cQ
		cZ = cS
		c0 = cT
		c1 = cU
		c2 = cV
		goto y
	}
	dy = cN
	dz = cO
	dA = cP
	dB = cQ
	dC = cR
	dD = cS
	dE = cT
	dF = cU
	dG = cV
bI:
	lE = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < lE {
		dH = dy
		cW = dz
		cX = dA
		cY = dB
		cZ = dD
		c0 = dE
		c1 = dF
		c2 = dG
		goto y
	}
	lF = lE + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = lF
	if lF != 0 {
		dH = dy
		cW = dz
		cX = dA
		cY = dB
		cZ = dD
		c0 = dE
		c1 = dF
		c2 = dG
		goto y
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
	dH = dy
	cW = dz
	cX = dA
	cY = dB
	cZ = dD
	c0 = dE
	c1 = dF
	c2 = dG
y:
	lG = m.G1
	Fn2460(m, lG+65464, dH, lG+2690)
	a = m.M
	e8 = 0
	if c0 == e8 {
		aW = e8
		aX = cW
		aY = cX
		aZ = cY
		a0 = cZ
		a1 = c1
		a2 = c2
		goto z
	}
	aO = e8
	aP = cW
	aQ = cX
	aR = cY
	aS = cZ
	aT = c0
	aU = c1
	aV = c2
n:
	lH = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < lH {
		aW = aO
		aX = aP
		aY = aQ
		aZ = aR
		a0 = aS
		a1 = aU
		a2 = aV
		goto z
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = lI
	if lI != 0 {
		aW = aO
		aX = aP
		aY = aQ
		aZ = aR
		a0 = aS
		a1 = aU
		a2 = aV
		goto z
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	aW = aO
	aX = aP
	aY = aQ
	aZ = aR
	a0 = aS
	a1 = aU
	a2 = aV
z:
	if aZ == 0 {
		goto A
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < lJ {
		goto A
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = lK
	if lK != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
A:
	if a1 == 0 {
		goto B
	}
	lL = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < lL {
		goto B
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = lM
	if lM != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
B:
	if a2 == 0 {
		goto C
	}
	lN = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < lN {
		goto C
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = lO
	if lO != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
C:
	if aY == 0 {
		aa = aW
		y = aX
		a3 = a0
		goto o
	}
	lP = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < lP {
		aa = aW
		y = aX
		a3 = a0
		goto o
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = lQ
	if lQ != 0 {
		aa = aW
		y = aX
		a3 = a0
		goto o
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	aa = aW
	y = aX
	a3 = a0
o:
	lS = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < lS {
		goto Z
	}
	lT = lS + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = lT
	if lT != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
Z:
	dI = *(*int32)(unsafe.Add(a, uint32(y)+56))
	if dI == 0 {
		goto D
	}
	lU = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < lU {
		goto D
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = lV
	if lV != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
D:
	dJ = *(*int32)(unsafe.Add(a, uint32(y)+60))
	if dJ == 0 {
		c4 = aa
		c5 = y
		goto j
	}
	lW = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < lW {
		c4 = aa
		c5 = y
		goto j
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = lX
	if lX != 0 {
		c4 = aa
		c5 = y
		goto j
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
	c4 = aa
	c5 = y
	goto j
aa:
	fg = (2 - l2) & 3
	if fg == 0 {
		dT = l2
		goto bJ
	}
	dR = l2
	dS = b + 56 + l2<<2
	fh = fg
bK:
	mg = *(*int32)(unsafe.Add(a, uint32(dS)))
	if mg == 0 {
		c3 = dR
		goto e
	}
	fi = dR + 1
	fj = fh + -1
	if fj != 0 {
		dR = fi
		dS = dS + 4
		fh = fj
		goto bK
	}
	dT = fi
bJ:
	if uint32(l2+1) < 3 {
		goto k
	}
	a4 = dT
	a5 = b + 56 + dT<<2
bL:
	mh = *(*int32)(unsafe.Add(a, uint32(a5)))
	if mh == 0 {
		c3 = a4
		goto e
	}
	mi = *(*int32)(unsafe.Add(a, uint32(a5+4)))
	if mi != 0 {
		goto bM
	}
	c3 = a4 + 1
	goto e
bp:
	me = m.G1
	mf = Fn2662(m, l3, fb, b+64, b+56, l2, c6, me+65515)
	a = m.M
	if mf < 0 {
		goto h
	}
	goto aa
T:
	if l2 != 2 {
		goto br
	}
	dP = *(*int32)(unsafe.Add(a, uint32(l1)))
	fe = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < fe {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(dP))) = fe + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < ff {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(dQ))) = ff + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dQ
	goto k
U:
	dO = *(*int32)(unsafe.Add(a, uint32(l1)))
	fd = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < fd {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(dO))) = fd + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dO
	l9 = m.G1
	ma = Fn2662(m, l3, fb, b+64, b+56, l2, c6, l9+65515)
	a = m.M
	if ma < 0 {
		goto h
	}
	if 1 < uint32(l2) {
		goto k
	}
	goto aa
bq:
	dN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < fc {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(dN))) = fc + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dN
	goto U
bM:
	mj = *(*int32)(unsafe.Add(a, uint32(a5+8)))
	if mj == 0 {
		goto bs
	}
	mk = *(*int32)(unsafe.Add(a, uint32(a5+12)))
	if mk == 0 {
		goto bt
	}
	fk = a4 + 4
	if fk != 2 {
		a4 = fk
		a5 = a5 + 16
		goto bL
	}
	goto k
a:
	lR = m.G1
	Fn2460(m, lR+65464, t, lR+2690)
	a = m.M
	aa = 0
	y = b
	a3 = u
	goto o
V:
	mn = *(*int32)(unsafe.Add(a, uint32(c8)+152))
	fp = m.T0[mn].(func(*base.Module, int32, int32) int32)(m, c8, 0)
	a = m.M
	if fp != 0 {
		c = fp
		goto bu
	}
	fq = 569
	fr = m.G5
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < fs {
		t = fq
		u = fr
		goto a
	}
	ft = m.G5
	*(*int32)(unsafe.Add(a, uint32(ft))) = fs + 1
	t = fq
	u = ft
	goto a
bw:
	ms = m.Env.PyObject_GetAttr(m, da, fv)
	a = m.M
	o = ms
	goto bx
c:
	lh = m.G1
	Fn2460(m, lh+65464, an, lh+2690)
	a = m.M
	aO = 0
	aP = b
	aQ = ao
	aR = ap
	aS = c
	aT = aq
	aU = ar
	aV = as
	goto n
d:
	e7 = 0
	an = bu
	ao = bv
	ap = e7
	aq = d
	ar = e7
	as = e7
	goto c
ab:
	cq = 0
	aE = 579
	aF = cq
	aG = l
	aH = cq
	aI = cq
	aJ = 0
	aK = d
	aL = cq
	aM = cq
	aN = ba
	goto f
E:
	bu = 584
	bv = 0
	goto d
ac:
	am = 0
	at = le
	au = lf
	av = am
	aw = am
	ax = am
	ay = am
	az = lg
	aA = d
	aB = am
	aC = am
	aD = am
	goto l
ad:
	bu = 588
	bv = 0
	goto d
ae:
	bu = 591
	bv = 0
	goto d
af:
	ld = 0
	do = k7
	dp = b
	dq = k8
	dr = ld
	ds = k9
	dt = ld
	du = c
	dv = la
	dw = lb
	dx = lc
	goto bH
ag:
	k6 = 0
	k7 = k2
	k8 = k3
	k9 = k4
	la = k5
	lb = k6
	lc = k6
	goto af
ah:
	bu = 594
	bv = 0
	goto d
ai:
	k1 = 0
	an = kZ
	ao = k0
	ap = e
	aq = d
	ar = k1
	as = k1
	goto c
b:
	cp = 0
	cr = N
	cs = b
	ct = O
	cu = cp
	cv = cp
	cw = P
	cx = cp
	cy = c
	cz = d
	cA = cp
	cB = cp
	cC = Q
	goto Y
g:
	if bk == 0 {
		aE = bj
		aF = bl
		aG = bm
		aH = bn
		aI = bo
		aJ = bp
		aK = bq
		aL = br
		aM = bs
		aN = bt
		goto f
	}
	at = bj
	au = bk
	av = bl
	aw = bm
	ax = bn
	ay = bo
	az = bp
	aA = bq
	aB = br
	aC = bs
	aD = bt
	goto l
F:
	e6 = 0
	kX = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < kX {
		bj = cf
		bk = cg
		bl = ch
		bm = ci
		bn = cj
		bo = ck
		bp = cl
		bq = cm
		br = cn
		bs = co
		bt = e6
		goto g
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = kY
	if kY != 0 {
		bj = cf
		bk = cg
		bl = ch
		bm = ci
		bn = cj
		bo = ck
		bp = cl
		bq = cm
		br = cn
		bs = co
		bt = e6
		goto g
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
	bj = cf
	bk = cg
	bl = ch
	bm = ci
	bn = cj
	bo = ck
	bp = cl
	bq = cm
	br = cn
	bs = co
	bt = e6
	goto g
G:
	ce = eW
	cf = eX
	cg = eY
	ch = eZ
	ci = e0
	cj = e1
	ck = e2
	cl = 0
	cm = e3
	cn = e4
	co = e5
	goto F
aj:
	cd = 0
	at = 614
	au = x
	av = cd
	aw = cd
	ax = cd
	ay = e
	az = cd
	aA = d
	aB = g
	aC = j
	aD = cd
	goto l
ak:
	if eN != 0 {
		ce = eN
		cf = eO
		cg = eP
		ch = eQ
		ci = eR
		cj = eS
		ck = e
		cl = eT
		cm = d
		cn = eU
		co = eV
		goto F
	}
	bj = eO
	bk = eP
	bl = eQ
	bm = eR
	bn = eS
	bo = e
	bp = eT
	bq = d
	br = eU
	bs = eV
	bt = 0
	goto g
p:
	kV = 0
	kW = *(*int32)(unsafe.Add(a, uint32(L)))
	if kW <= 1073741823 {
		goto bR
	}
	aO = L
	aP = b
	aQ = kV
	aR = e
	aS = c
	aT = d
	aU = g
	aV = L
	goto n
bS:
	kt = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < kt {
		goto al
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ku
	if ku != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
al:
	pT = m.G1
	pU = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[10])))
	Y = Fn2441(m, pU)
	a = m.M
	if Y == 0 {
		goto aj
	}
	pV = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	pW = m.G22
	if pV == pW {
		goto bT
	}
	kz = -2147483647
	cc = Y
	eI = 0
	kA = bb
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eI
	pX = m.G1
	pY = *(*int32)(unsafe.Add(a, uint32(pX)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = pY
	bh = Fn2447(m, cc, kA, kz)
	a = m.M
	Fn2410(m, eI)
	a = m.M
	kB = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < kB {
		goto am
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = kC
	if kC != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
am:
	if bh == 0 {
		goto aj
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	p0 = m.G22
	if pZ == p0 {
		goto bV
	}
	kH = -2147483646
	bi = x
	dm = 0
	kI = gR
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dm
	p1 = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[12])))
	if al == 0 {
		kQ = bh
		kR = bi
		kS = dm
		goto bX
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < kJ {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = kJ + 1
bY:
	dn = m.Env.PyObject_Vectorcall(m, bi, kI, kH, al)
	a = m.M
	Fn2410(m, dm)
	a = m.M
	kK = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < kK {
		goto an
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = kL
	if kL != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
an:
	kM = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < kM {
		goto ao
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = kN
	if kN != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ao:
	kO = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < kO {
		goto ap
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = kP
	if kP != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
ap:
	if dn != 0 {
		goto bZ
	}
	eL = 0
	kQ = eL
	kR = eL
	kS = eL
bX:
	eM = 0
	eN = kQ
	eO = 613
	eP = kR
	eQ = kS
	eR = eM
	eS = eM
	eT = eM
	eU = g
	eV = j
	goto ak
aq:
	ks = 0
	eW = kk
	eX = kl
	eY = km
	eZ = kn
	e0 = ks
	e1 = ks
	e2 = ko
	e3 = kp
	e4 = kq
	e5 = kr
	goto G
ar:
	if 1073741823 < dW {
		dc = db
		goto u
	}
	fH = dW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fH
	if fH != 0 {
		dc = db
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	dc = db
	goto u
W:
	fG = m.Env.PySequence_List(m, k)
	a = m.M
	if fG != 0 {
		goto b0
	}
	a6 = 0
	kk = k
	kl = 570
	km = a6
	kn = a6
	ko = a6
	kp = a6
	kq = a6
	kr = a6
	goto aq
bA:
	fF = fE + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = fF
	db = k
	dW = fF
	goto ar
b0:
	my = *(*int32)(unsafe.Add(a, uint32(k)))
	db = fG
	dW = my
	goto ar
bB:
	fK = m.Env.PyErr_Occurred(m)
	a = m.M
	if fK == 0 {
		goto as
	}
	mB = m.G17
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	mD = m.Env.PyErr_GivenExceptionMatches(m, fK, mC)
	a = m.M
	if mD != 0 {
		goto b1
	}
	t = 572
	u = c
	goto a
as:
	fL = Fn2463(m, dX)
	a = m.M
	if fL != 0 {
		z = fL
		goto X
	}
	t = 572
	u = c
	goto a
b1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto as
bC:
	mH = m.Env.PyObject_GetAttr(m, z, fM)
	a = m.M
	A = mH
	goto bD
bE:
	fO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fO {
		goto at
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fP
	if fP != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
at:
	mI = *(*int32)(unsafe.Add(a, uint32(A)+4))
	mJ = m.G22
	if mI == mJ {
		goto b2
	}
	bT = A
	fU = -2147483647
	a7 = 0
	fV = b + 68
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a7
	mK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mK
	fW = Fn2447(m, bT, fV, fU)
	a = m.M
	if a7 == 0 {
		goto H
	}
	fX = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fX {
		goto H
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fY
	if fY != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
H:
	fZ = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < fZ {
		goto au
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = f0
	if f0 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
au:
	if fW != 0 {
		goto b4
	}
	t = 572
	u = c
	goto a
b2:
	dY = *(*int32)(unsafe.Add(a, uint32(A)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(A)+12))
	fQ = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < fQ {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(dZ))) = fQ + 1
b5:
	fR = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < fR {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(dY))) = fR + 1
b6:
	fS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fS {
		goto av
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fT
	if fT != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
av:
	bT = dY
	fU = 2
	a7 = dZ
	fV = b + 64
	goto b3
b4:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = fW
	mL = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[13])))
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	mM = *(*int32)(unsafe.Add(a, uint32(d0)+4))
	f2 = *(*int32)(unsafe.Add(a, uint32(mM)+72))
	if f2 == 0 {
		goto b7
	}
	mN = m.T0[f2].(func(*base.Module, int32, int32) int32)(m, d0, f1)
	a = m.M
	p = mN
b8:
	d1 = 573
	if p == 0 {
		t = d1
		u = c
		goto a
	}
	mP = m.G12
	if p == mP {
		goto aw
	}
	mQ = m.G11
	if p == mQ {
		goto aw
	}
	mR = m.G5
	if p != mR {
		goto b9
	}
aw:
	mS = m.G12
	f5 = base.B2i32(p == mS)
ca:
	f6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < f6 {
		goto ax
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = f7
	if f7 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ax:
	if f5 != 0 {
		goto cb
	}
	f8 = m.G5
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	if 1073741823 < f9 {
		h = f8
		goto ay
	}
	ga = m.G5
	*(*int32)(unsafe.Add(a, uint32(ga))) = f9 + 1
	h = ga
ay:
	m8 = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[14])))
	m9 = m.G5
	if bW != m9 {
		goto cc
	}
	na = m.G5
	if h != na {
		goto q
	}
I:
	nk = m.G5
	gE = *(*int32)(unsafe.Add(a, uint32(nk)))
	if 1073741823 < gE {
		goto cd
	}
	nl = m.G5
	*(*int32)(unsafe.Add(a, uint32(nl))) = gE + 1
cd:
	gF = *(*int32)(unsafe.Add(a, uint32(h)))
	nm = m.G5
	if 1073741823 < gF {
		d = nm
		goto J
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gG
	nn = m.G5
	if gG != 0 {
		d = nn
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	no = m.G5
	d = no
J:
	ac = m.Env.PyDict_New(m)
	a = m.M
	if ac != 0 {
		goto ce
	}
	bu = 578
	bv = 0
	goto d
b7:
	mO = m.Env.PyObject_GetAttr(m, d0, f1)
	a = m.M
	p = mO
	goto b8
az:
	kf = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < kf {
		goto aA
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = kg
	if kg != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aA:
	if ke != 0 {
		goto cf
	}
	L = j
	goto p
cg:
	if f != 0 {
		goto ch
	}
	kZ = 621
	k0 = 0
	goto ai
aB:
	jv = 0
	bw = jo
	bx = b
	by = jp
	bz = jq
	bA = jv
	bB = jr
	bC = jv
	bD = c
	bE = js
	bF = jt
	bG = ju
	goto m
b9:
	f3 = 0
	f4 = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if f3 <= f4 {
		f5 = f4
		goto ca
	}
	dd = 0
	jo = 573
	jp = f3
	jq = p
	jr = dd
	js = dd
	jt = dd
	ju = dd
	goto aB
r:
	oH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	oI = *(*int32)(unsafe.Add(a, uint32(oH)+8))
	f = m.Env.PyDict_New(m)
	a = m.M
	if oI == 0 {
		goto cg
	}
	if f != 0 {
		goto ci
	}
	kZ = 598
	k0 = 0
	goto ai
cj:
	ov = m.G1
	ow = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[15])))
	T = Fn2441(m, ow)
	a = m.M
	if T == 0 {
		goto ah
	}
	ox = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[16])))
	oy = *(*int32)(unsafe.Add(a, uint32(T)+4))
	ir = *(*int32)(unsafe.Add(a, uint32(oy)+72))
	if ir == 0 {
		goto ck
	}
	oz = m.T0[ir].(func(*base.Module, int32, int32) int32)(m, T, iq)
	a = m.M
	w = oz
cl:
	if w != 0 {
		goto cm
	}
	le = 594
	lf = T
	lg = 0
	goto ac
cn:
	ie = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ie {
		goto aC
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ig
	if ig != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aC:
	or = *(*int32)(unsafe.Add(a, uint32(I)+4))
	os = m.G22
	if or == os {
		goto co
	}
	et = 0
	b4 = I
	il = -2147483647
	im = bb
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = et
	ot = m.G1
	ou = *(*int32)(unsafe.Add(a, uint32(ot)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ou
	in = Fn2447(m, b4, im, il)
	a = m.M
	Fn2410(m, et)
	a = m.M
	io = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < io {
		goto aD
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = ip
	if ip != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
aD:
	if in == 0 {
		goto ae
	}
	e = in
	goto r
aE:
	k2 = ib
	k3 = ic
	k4 = 0
	k5 = id
	goto ag
cb:
	gb = m.G1
	mT = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[7])))
	d2 = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[18])))
	mU = *(*int32)(unsafe.Add(a, uint32(d2)+12))
	bU = m.Env.X_PyDict_GetItem_KnownHash(m, mT, d2, mU)
	a = m.M
	if bU == 0 {
		goto cq
	}
	gc = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < gc {
		B = bU
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = gc + 1
	B = bU
aF:
	mY = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[19])))
	mZ = *(*int32)(unsafe.Add(a, uint32(B)+4))
	gg = *(*int32)(unsafe.Add(a, uint32(mZ)+72))
	if gg == 0 {
		goto cr
	}
	m0 = m.T0[gg].(func(*base.Module, int32, int32) int32)(m, B, gf)
	a = m.M
	v = m0
cs:
	if v != 0 {
		goto ct
	}
	li = 573
	lj = B
	lk = 0
	goto bF
cq:
	gd = m.Env.PyErr_Occurred(m)
	a = m.M
	if gd == 0 {
		goto cu
	}
	mV = m.G17
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	mX = m.Env.PyErr_GivenExceptionMatches(m, gd, mW)
	a = m.M
	if mX == 0 {
		t = d1
		u = c
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cu:
	ge = Fn2463(m, d2)
	a = m.M
	if ge == 0 {
		t = d1
		u = c
		goto a
	}
	B = ge
	goto aF
cr:
	m1 = m.Env.PyObject_GetAttr(m, B, gf)
	a = m.M
	v = m1
	goto cs
ct:
	gh = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gh {
		goto aG
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gi
	if gi != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aG:
	m2 = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[13])))
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m3 = *(*int32)(unsafe.Add(a, uint32(d3)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(m3)+72))
	if gk == 0 {
		goto cv
	}
	m4 = m.T0[gk].(func(*base.Module, int32, int32) int32)(m, d3, gj)
	a = m.M
	a8 = m4
cw:
	if a8 != 0 {
		goto cx
	}
	ib = 573
	ic = v
	id = 0
	goto aE
cv:
	m5 = m.Env.PyObject_GetAttr(m, d3, gj)
	a = m.M
	a8 = m5
	goto cw
cx:
	m6 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	m7 = m.G22
	if m6 == m7 {
		goto cy
	}
	a9 = 0
	gq = b + 68
	bV = v
	gr = -2147483647
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a9
	gs = Fn2447(m, bV, gq, gr)
	a = m.M
	if a9 == 0 {
		goto K
	}
	gt = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gt {
		goto K
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = gu
	if gu != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
K:
	gv = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gv {
		goto aH
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = gw
	if gw != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
aH:
	gx = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < gx {
		goto aI
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = gy
	if gy != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
aI:
	if gs != 0 {
		h = gs
		goto ay
	}
	t = 573
	u = c
	goto a
cy:
	d4 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	d5 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	gl = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < gl {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(d5))) = gl + 1
cA:
	gm = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < gm {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(d4))) = gm + 1
cB:
	gn = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gn {
		goto aJ
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gp
	if gp != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aJ:
	a9 = d5
	gq = b + 64
	bV = d4
	gr = 2
	goto cz
aK:
	if gD != 0 {
		goto I
	}
	d = h
	goto J
q:
	C = m.Env.PyObject_RichCompare(m, h, bW, int32(2))
	a = m.M
	if C != 0 {
		goto cC
	}
	gC = 0
cD:
	d8 = 0
	an = 575
	ao = gC
	ap = d8
	aq = h
	ar = d8
	as = d8
	goto c
cc:
	d6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	nb = m.G23
	if d6 == nb {
		goto q
	}
	nc = m.G24
	if d6 != nc {
		goto cE
	}
	if h == bW {
		goto I
	}
	goto q
cE:
	nd = m.G25
	if d6 != nd {
		goto q
	}
	if h == bW {
		goto I
	}
	ne = m.Env.PyUnicode_Equal(m, h, bW)
	a = m.M
	gD = base.B2i32(ne != 0)
	goto aK
cC:
	nf = m.G12
	if C == nf {
		goto aL
	}
	ng = m.G11
	if C == ng {
		goto aL
	}
	nh = m.G5
	if C != nh {
		goto cF
	}
aL:
	ni = m.G12
	d7 = base.B2i32(C == ni)
cG:
	gz = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gz {
		goto aM
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gA
	if gA != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aM:
	gB = 0
	if gB <= d7 {
		gD = d7
		goto aK
	}
	gC = gB
	goto cD
cF:
	nj = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	d7 = nj
	goto cG
ce:
	np = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[20])))
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	nq = *(*int32)(unsafe.Add(a, uint32(d9)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(nq)+72))
	if gI == 0 {
		goto cH
	}
	nr = m.T0[gI].(func(*base.Module, int32, int32) int32)(m, d9, gH)
	a = m.M
	ad = nr
cI:
	ea = 578
	if ad != 0 {
		goto cJ
	}
	gJ = 0
	N = ea
	O = gJ
	P = gJ
	Q = ac
	goto b
cH:
	ns = m.Env.PyObject_GetAttr(m, d9, gH)
	a = m.M
	ad = ns
	goto cI
cJ:
	gK = 0
	nt = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[21])))
	nv = m.Env.PyDict_SetItem(m, ac, nu, ad)
	a = m.M
	if !(gK <= nv) {
		bX = 0
		cr = ea
		cs = b
		ct = gK
		cu = ad
		cv = bX
		cw = bX
		cx = bX
		cy = c
		cz = d
		cA = bX
		cB = bX
		cC = ac
		goto Y
	}
	gL = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gL {
		goto aN
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gM
	if gM != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aN:
	gN = 0
	nw = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[22])))
	ny = m.Env.PyDict_SetItem(m, ac, nx, d)
	a = m.M
	if !(gN <= ny) {
		N = ea
		O = gN
		P = 0
		Q = ac
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ac
	ba = m.Env.PyDict_New(m)
	a = m.M
	if ba == 0 {
		bu = 579
		bv = 0
		goto d
	}
	gO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gO
	l = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gP = m.Env.PyDict_Size(m, l)
	a = m.M
	gQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gQ {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = gQ + 1
cK:
	nz = m.Env.PyDict_Size(m, l)
	a = m.M
	if gP != nz {
		gZ = 0
		g0 = gO
		goto cL
	}
	bb = b + 68
	gR = b + 64 | 4
	gS = 0
	D = gS
	E = gS
cM:
	nA = m.Env.PyDict_Next(m, l, b+88, b+64, b+92)
	a = m.M
	if nA == 0 {
		goto cN
	}
	eb = *(*int32)(unsafe.Add(a, uint32(b)+64))
	gT = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < gT {
		bY = eb
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(eb))) = gT + 1
	nB = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bY = nB
cO:
	ec = *(*int32)(unsafe.Add(a, uint32(b)+92))
	gU = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < gU {
		bc = ec
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(ec))) = gU + 1
	nC = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bc = nC
cP:
	if E == 0 {
		goto L
	}
	gV = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gV {
		goto L
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gW
	if gW != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
L:
	if D == 0 {
		goto M
	}
	gX = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gX {
		goto M
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gY
	if gY != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
M:
	nD = m.G5
	if bc == nD {
		goto cQ
	}
	nE = m.Env.PyDict_SetItem(m, ba, bY, bc)
	a = m.M
	if nE != 0 {
		bZ = bY
		b0 = bc
		goto cR
	}
cQ:
	nF = m.Env.PyDict_Size(m, l)
	a = m.M
	if gP == nF {
		D = bc
		E = bY
		goto cM
	}
	gZ = bY
	g0 = bc
cL:
	nG = m.G1
	nH = m.G6
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	m.Env.PyErr_SetString(m, nI, nG+38454)
	a = m.M
	bZ = gZ
	b0 = g0
cR:
	if bZ == 0 {
		goto N
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < g1 {
		goto N
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = g2
	if g2 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
N:
	if b0 != 0 {
		goto cS
	}
	goto ab
cT:
	hh = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hh {
		goto aO
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hi
	if hi != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aO:
	if hd == 0 {
		goto cU
	}
	nN = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[23])))
	hj = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < hj {
		hk = ef
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(ef))) = hj + 1
	nO = m.G1
	nP = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[23])))
	hk = nP
cV:
	eg = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < hl {
		goto aP
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = hm
	if hm != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
aP:
	hn = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[7])))
	eh = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[15])))
	nR = *(*int32)(unsafe.Add(a, uint32(eh)+12))
	b1 = m.Env.X_PyDict_GetItem_KnownHash(m, nQ, eh, nR)
	a = m.M
	if b1 == 0 {
		goto cW
	}
	ho = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < ho {
		F = b1
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = ho + 1
	F = b1
aQ:
	nV = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[24])))
	nW = *(*int32)(unsafe.Add(a, uint32(F)+4))
	hs = *(*int32)(unsafe.Add(a, uint32(nW)+72))
	if hs == 0 {
		goto cX
	}
	nX = m.T0[hs].(func(*base.Module, int32, int32) int32)(m, F, hr)
	a = m.M
	G = nX
cY:
	if G != 0 {
		goto cZ
	}
	le = 584
	lf = F
	lg = 0
	goto ac
cS:
	he = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < he {
		goto ab
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = hf
	i = 0
	hg = 579
	if hf == i {
		ln = hg
		lo = b0
		lp = l
		lq = i
		lr = d
		ls = ba
		lt = i
		lu = i
		lv = i
		lw = i
		lx = i
		goto bG
	}
	aE = hg
	aF = i
	aG = l
	aH = i
	aI = i
	aJ = i
	aK = d
	aL = i
	aM = i
	aN = ba
	goto f
cN:
	g3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < g3 {
		goto aR
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = g4
	if g4 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aR:
	if E == 0 {
		goto O
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < g5 {
		goto O
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = g6
	if g6 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
O:
	if D == 0 {
		goto P
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < g7 {
		goto P
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = g8
	if g8 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
P:
	ed = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ba
	g9 = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < g9 {
		goto aS
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = ha
	if ha != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
aS:
	nJ = m.G5
	hb = *(*int32)(unsafe.Add(a, uint32(nJ)))
	if 1073741823 < hb {
		goto c0
	}
	nK = m.G5
	*(*int32)(unsafe.Add(a, uint32(nK))) = hb + 1
c0:
	nL = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = nL
	ae = *(*int32)(unsafe.Add(a, uint32(c)+16))
	hc = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hc {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = hc + 1
c1:
	ee = 0
	nM = m.G24
	hd = m.Env.PyObject_IsSubclass(m, ae, nM)
	a = m.M
	if hd != -1 {
		goto cT
	}
	N = 582
	O = ee
	P = 0
	Q = ae
	goto b
cU:
	af = *(*int32)(unsafe.Add(a, uint32(c)+16))
	hG = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hG {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = hG + 1
c2:
	n3 = m.G25
	hH = m.Env.PyObject_IsSubclass(m, af, n3)
	a = m.M
	if hH != -1 {
		goto c3
	}
	N = 585
	O = ee
	P = 0
	Q = af
	goto b
cW:
	hp = m.Env.PyErr_Occurred(m)
	a = m.M
	if hp == 0 {
		goto c4
	}
	nS = m.G17
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	nU = m.Env.PyErr_GivenExceptionMatches(m, hp, nT)
	a = m.M
	if nU == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c4:
	hq = Fn2463(m, eh)
	a = m.M
	if hq == 0 {
		goto E
	}
	F = hq
	goto aQ
cX:
	nY = m.Env.PyObject_GetAttr(m, F, hr)
	a = m.M
	G = nY
	goto cY
cZ:
	ht = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ht {
		goto aT
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hu
	if hu != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aT:
	nZ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	n0 = m.G22
	if nZ == n0 {
		goto c5
	}
	b2 = G
	bd = 0
	hz = -2147483647
	hA = bb
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bd
	n1 = m.G1
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n2
	hB = Fn2447(m, b2, hA, hz)
	a = m.M
	if bd == 0 {
		goto Q
	}
	hC = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < hC {
		goto Q
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = hD
	if hD != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
Q:
	hE = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < hE {
		goto aU
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = hF
	if hF != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
aU:
	if hB == 0 {
		goto E
	}
	e = hB
	goto r
c5:
	ei = *(*int32)(unsafe.Add(a, uint32(G)+8))
	ej = *(*int32)(unsafe.Add(a, uint32(G)+12))
	hv = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < hv {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(ej))) = hv + 1
c7:
	hw = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < hw {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(ei))) = hw + 1
c8:
	hx = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hx {
		goto aV
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = hy
	if hy != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aV:
	b2 = ei
	bd = ej
	hz = 2
	hA = b + 64
	goto c6
c3:
	hI = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hI {
		goto aW
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = hJ
	if hJ != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aW:
	if hH == 0 {
		goto c9
	}
	n4 = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[25])))
	hK = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < hK {
		hL = ek
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(ek))) = hK + 1
	n5 = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[25])))
	hL = n6
da:
	el = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < hM {
		goto aX
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = hN
	if hN != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
aX:
	n7 = m.G1
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[15])))
	R = Fn2441(m, n8)
	a = m.M
	if R == 0 {
		goto ad
	}
	n9 = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[24])))
	oa = *(*int32)(unsafe.Add(a, uint32(R)+4))
	hP = *(*int32)(unsafe.Add(a, uint32(oa)+72))
	if hP == 0 {
		goto db
	}
	ob = m.T0[hP].(func(*base.Module, int32, int32) int32)(m, R, hO)
	a = m.M
	H = ob
dc:
	if H != 0 {
		goto dd
	}
	be = 0
	bH = 588
	bI = b
	bJ = be
	bK = R
	bL = be
	bM = be
	bN = be
	bO = c
	bP = d
	bQ = be
	bR = be
	goto w
c9:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+16))
	h1 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < h1 {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = h1 + 1
de:
	oh = m.G23
	h2 = m.Env.PyObject_IsSubclass(m, ag, oh)
	a = m.M
	if h2 != -1 {
		goto df
	}
	N = 589
	O = ee
	P = 0
	Q = ag
	goto b
db:
	oc = m.Env.PyObject_GetAttr(m, R, hO)
	a = m.M
	H = oc
	goto dc
dd:
	hQ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hQ {
		goto aY
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hR
	if hR != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aY:
	od = *(*int32)(unsafe.Add(a, uint32(H)+4))
	oe = m.G22
	if od == oe {
		goto dg
	}
	eo = 0
	b3 = H
	hW = -2147483647
	hX = bb
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eo
	of = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = og
	hY = Fn2447(m, b3, hX, hW)
	a = m.M
	Fn2410(m, eo)
	a = m.M
	hZ = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < hZ {
		goto aZ
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = h0
	if h0 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
aZ:
	if hY == 0 {
		goto ad
	}
	e = hY
	goto r
dg:
	em = *(*int32)(unsafe.Add(a, uint32(H)+8))
	en = *(*int32)(unsafe.Add(a, uint32(H)+12))
	hS = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < hS {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(en))) = hS + 1
di:
	hT = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < hT {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(em))) = hT + 1
dj:
	hU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hU {
		goto a0
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = hV
	if hV != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
a0:
	eo = en
	b3 = em
	hW = 2
	hX = b + 64
	goto dh
df:
	h3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < h3 {
		goto a1
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = h4
	if h4 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
a1:
	if h2 == 0 {
		goto cj
	}
	oi = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[17])))
	h5 = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < h5 {
		h6 = ep
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(ep))) = h5 + 1
	oj = m.G1
	ok = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[17])))
	h6 = ok
dk:
	eq = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h6
	h7 = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < h7 {
		goto a2
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = h8
	if h8 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
a2:
	ol = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[15])))
	S = Fn2441(m, om)
	a = m.M
	if S == 0 {
		goto ae
	}
	on = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[24])))
	oo = *(*int32)(unsafe.Add(a, uint32(S)+4))
	ia = *(*int32)(unsafe.Add(a, uint32(oo)+72))
	if ia == 0 {
		goto dl
	}
	op = m.T0[ia].(func(*base.Module, int32, int32) int32)(m, S, h9)
	a = m.M
	I = op
dm:
	if I != 0 {
		goto cn
	}
	ib = 591
	ic = S
	id = d
	goto aE
dl:
	oq = m.Env.PyObject_GetAttr(m, S, h9)
	a = m.M
	I = oq
	goto dm
co:
	er = *(*int32)(unsafe.Add(a, uint32(I)+8))
	es = *(*int32)(unsafe.Add(a, uint32(I)+12))
	ih = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < ih {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(es))) = ih + 1
dn:
	ii = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < ii {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(er))) = ii + 1
do:
	ij = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ij {
		goto a3
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ik
	if ik != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
a3:
	et = es
	b4 = er
	il = 2
	im = b + 64
	goto cp
ck:
	oA = m.Env.PyObject_GetAttr(m, T, iq)
	a = m.M
	w = oA
	goto cl
cm:
	is = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < is {
		goto a4
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = it
	if it != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
a4:
	eu = 0
	b5 = m.G1
	oB = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[26])))
	oC = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[27])))
	oD = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[7])))
	oE = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[28])))
	b6 = Fn2448(m, b5+682168, eu, oB, eu, oC, oD, oE)
	a = m.M
	if b6 == 0 {
		k2 = 594
		k3 = w
		k4 = eu
		k5 = d
		goto ag
	}
	oF = *(*int32)(unsafe.Add(a, uint32(w)+4))
	oG = m.G22
	if oF == oG {
		goto dp
	}
	ex = 0
	iy = -2147483647
	b7 = w
	iz = bb
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ex
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b6
	iA = Fn2447(m, b7, iz, iy)
	a = m.M
	Fn2410(m, ex)
	a = m.M
	iB = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < iB {
		goto a5
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = iC
	if iC != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
a5:
	iD = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < iD {
		goto a6
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = iE
	if iE != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
a6:
	if iA == 0 {
		goto ah
	}
	e = iA
	goto r
dp:
	ev = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ew = *(*int32)(unsafe.Add(a, uint32(w)+12))
	iu = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < iu {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(ew))) = iu + 1
dr:
	iv = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < iv {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(ev))) = iv + 1
ds:
	iw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < iw {
		goto a7
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ix
	if ix != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
a7:
	ex = ew
	iy = 2
	b7 = ev
	iz = b + 64
	goto dq
ci:
	iF = 0
	de = 598
	iG = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[29])))
	oK = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[30])))
	oL = m.Env.PyDict_SetItem(m, f, oJ, oK)
	a = m.M
	if oL < iF {
		N = de
		O = iF
		P = e
		Q = f
		goto b
	}
	iH = 0
	iI = m.G1
	oM = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[31])))
	oN = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[32])))
	oO = m.Env.PyDict_SetItem(m, f, oM, oN)
	a = m.M
	if oO < iH {
		N = de
		O = iH
		P = e
		Q = f
		goto b
	}
	iJ = 0
	iK = m.G1
	oP = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[33])))
	oQ = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[34])))
	oR = m.Env.PyDict_SetItem(m, f, oP, oQ)
	a = m.M
	if oR < iJ {
		N = de
		O = iJ
		P = e
		Q = f
		goto b
	}
	ey = 0
	b8 = m.G1
	oS = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[35])))
	oT = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[27])))
	oU = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[7])))
	oV = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[36])))
	g = Fn2448(m, b8+682184, ey, oS, c, oT, oU, oV)
	a = m.M
	if g == ey {
		N = de
		O = ey
		P = e
		Q = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+76)) = f
	b9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b9 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b9 + 1
	if b9 == 1073741823 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b9
	if b9 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
R:
	oW = m.G1
	oX = *(*int32)(unsafe.Add(a, uint32(oW)+uint32(_consts[15])))
	U = Fn2441(m, oX)
	a = m.M
	if U == 0 {
		iL = 0
		an = 604
		ao = iL
		ap = e
		aq = d
		ar = g
		as = iL
		goto c
	}
	oY = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[37])))
	oZ = *(*int32)(unsafe.Add(a, uint32(U)+4))
	iN = *(*int32)(unsafe.Add(a, uint32(oZ)+72))
	if iN == 0 {
		goto dt
	}
	o0 = m.T0[iN].(func(*base.Module, int32, int32) int32)(m, U, iM)
	a = m.M
	n = o0
du:
	if n != 0 {
		goto dv
	}
	iO = 0
	iR = 604
	iS = U
	iT = iO
	iU = iO
dw:
	dg = 0
	at = iR
	au = iS
	av = dg
	aw = iT
	ax = dg
	ay = e
	az = iU
	aA = d
	aB = g
	aC = dg
	aD = dg
	goto l
dt:
	o1 = m.Env.PyObject_GetAttr(m, U, iM)
	a = m.M
	n = o1
	goto du
dx:
	iV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < iV {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = iV + 1
dy:
	o2 = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	*(*int32)(unsafe.Add(a, uint32(o2))) = g
	iW = 0
	o3 = m.G1
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[38])))
	o5 = m.Env.PyDict_SetItem(m, J, o4, ah)
	a = m.M
	if iW <= o5 {
		goto dz
	}
	iX = 0
	eW = ah
	eX = 609
	eY = J
	eZ = iW
	e0 = n
	e1 = iX
	e2 = e
	e3 = d
	e4 = g
	e5 = iX
	goto G
dv:
	iP = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < iP {
		goto a8
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = iQ
	if iQ != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
a8:
	J = m.Env.PyDict_New(m)
	a = m.M
	if J == 0 {
		df = 0
		bH = 609
		bI = b
		bJ = df
		bK = n
		bL = df
		bM = e
		bN = df
		bO = c
		bP = d
		bQ = g
		bR = df
		goto w
	}
	ah = m.Env.PyList_New(m, int32(1))
	a = m.M
	if ah != 0 {
		goto dx
	}
	iR = 609
	iS = J
	iT = n
	iU = 0
	goto dw
dz:
	iY = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < iY {
		goto a9
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = iZ
	if iZ != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
a9:
	o6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o7 = m.G22
	if o6 == o7 {
		goto dA
	}
	i4 = -2147483646
	bf = n
	dh = 0
	i5 = gR
dB:
	o8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o9 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o9
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dh
	pa = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = pa
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o8
	pb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = pb
	pc = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[39])))
	if ai == 0 {
		jd = J
		je = bf
		jf = dh
		goto dC
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < i6 {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = i6 + 1
dD:
	j = m.Env.PyObject_Vectorcall(m, bf, i5, i4, ai)
	a = m.M
	Fn2410(m, dh)
	a = m.M
	i7 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < i7 {
		goto ba
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = i8
	if i8 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ba:
	i9 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < i9 {
		goto bb
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ja
	if ja != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bb:
	jb = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < jb {
		goto bc
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = jc
	if jc != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bc:
	if j != 0 {
		goto dE
	}
	eB = 0
	jd = eB
	je = eB
	jf = eB
dC:
	di = 0
	bj = 604
	bk = jd
	bl = di
	bm = je
	bn = di
	bo = e
	bp = di
	bq = d
	br = g
	bs = di
	bt = jf
	goto g
dA:
	ez = *(*int32)(unsafe.Add(a, uint32(n)+8))
	eA = *(*int32)(unsafe.Add(a, uint32(n)+12))
	i0 = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < i0 {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(eA))) = i0 + 1
dF:
	i1 = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < i1 {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(ez))) = i1 + 1
dG:
	i2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < i2 {
		goto bd
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = i3
	if i3 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bd:
	i4 = 3
	bf = ez
	dh = eA
	i5 = b + 64
	goto dB
dE:
	pd = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[40])))
	pe = *(*int32)(unsafe.Add(a, uint32(dU)+4))
	jh = *(*int32)(unsafe.Add(a, uint32(pe)+72))
	if jh == 0 {
		goto dH
	}
	pf = m.T0[jh].(func(*base.Module, int32, int32) int32)(m, dU, jg)
	a = m.M
	K = pf
dI:
	if K != 0 {
		goto dJ
	}
	an = 612
	ao = 0
	ap = e
	aq = d
	ar = g
	as = j
	goto c
dH:
	pg = m.Env.PyObject_GetAttr(m, dU, jg)
	a = m.M
	K = pg
	goto dI
dJ:
	ph = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[41])))
	pi = *(*int32)(unsafe.Add(a, uint32(K)+4))
	jj = *(*int32)(unsafe.Add(a, uint32(pi)+72))
	if jj == 0 {
		goto dK
	}
	pj = m.T0[jj].(func(*base.Module, int32, int32) int32)(m, K, ji)
	a = m.M
	q = pj
dL:
	if q != 0 {
		goto dM
	}
	k7 = 612
	k8 = K
	k9 = e
	la = d
	lb = g
	lc = j
	goto af
dK:
	pk = m.Env.PyObject_GetAttr(m, K, ji)
	a = m.M
	q = pk
	goto dL
dM:
	jk = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < jk {
		goto be
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = jl
	if jl != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
be:
	pl = m.G12
	if q == pl {
		goto bf
	}
	pm = m.G11
	if q == pm {
		goto bf
	}
	pn = m.G5
	if q != pn {
		goto dN
	}
bf:
	po = m.G12
	ke = base.B2i32(q == po)
	goto az
dN:
	jm = 0
	jn = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if jm <= jn {
		ke = jn
		goto az
	}
	jo = 612
	jp = jm
	jq = q
	jr = e
	js = d
	jt = g
	ju = j
	goto aB
ch:
	jw = 0
	jx = m.G1
	pp = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[31])))
	pq = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[32])))
	pr = m.Env.PyDict_SetItem(m, f, pp, pq)
	a = m.M
	if pr < jw {
		j8 = jw
		goto bg
	}
	jy = 0
	jz = m.G1
	ps = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[33])))
	pt = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[34])))
	pu = m.Env.PyDict_SetItem(m, f, ps, pt)
	a = m.M
	if pu < jy {
		j8 = jy
		goto bg
	}
	jA = 0
	ca = m.G1
	pv = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[42])))
	pw = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[27])))
	px = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[7])))
	py = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[43])))
	r = Fn2448(m, ca+682200, jA, pv, c, pw, px, py)
	a = m.M
	if r != 0 {
		goto dO
	}
	jB = 0
	ka = jB
	kb = jB
	kc = jA
dP:
	kd = 0
	bH = 621
	bI = b
	bJ = kd
	bK = f
	bL = ka
	bM = e
	bN = kb
	bO = c
	bP = d
	bQ = kd
	bR = kc
	goto w
bg:
	j9 = 0
	ka = j9
	kb = j8
	kc = j9
	goto dP
dO:
	*(*int32)(unsafe.Add(a, uint32(r)+76)) = f
	cb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cb {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cb + 1
	if cb == 1073741823 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cb
	if cb != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
S:
	pz = m.G1
	pA = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[15])))
	V = Fn2441(m, pA)
	a = m.M
	if V == 0 {
		jC = 0
		an = 633
		ao = r
		ap = e
		aq = d
		ar = jC
		as = jC
		goto c
	}
	pB = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[44])))
	pC = *(*int32)(unsafe.Add(a, uint32(V)+4))
	jE = *(*int32)(unsafe.Add(a, uint32(pC)+72))
	if jE == 0 {
		goto dQ
	}
	pD = m.T0[jE].(func(*base.Module, int32, int32) int32)(m, V, jD)
	a = m.M
	s = pD
dR:
	if s != 0 {
		goto dS
	}
	jF = 0
	dy = 633
	dz = b
	dA = r
	dB = e
	dC = V
	dD = c
	dE = d
	dF = jF
	dG = jF
	goto bI
dQ:
	pE = m.Env.PyObject_GetAttr(m, V, jD)
	a = m.M
	s = pE
	goto dR
dS:
	jG = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < jG {
		goto bh
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = jH
	if jH != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bh:
	jI = 635
	jJ = 0
	W = m.Env.PyDict_New(m)
	a = m.M
	if W == 0 {
		dj = 0
		eW = s
		eX = jI
		eY = jJ
		eZ = dj
		e0 = dj
		e1 = r
		e2 = e
		e3 = d
		e4 = dj
		e5 = dj
		goto G
	}
	aj = m.Env.PyList_New(m, int32(1))
	a = m.M
	if aj != 0 {
		goto dT
	}
	jM = jJ
	jN = 0
dU:
	eC = 0
	ce = s
	cf = jI
	cg = jM
	ch = jN
	ci = eC
	cj = r
	ck = e
	cl = W
	cm = d
	cn = eC
	co = eC
	goto F
dV:
	jO = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < jO {
		goto bi
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = jP
	if jP != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bi:
	pJ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	pK = m.G22
	if pJ == pK {
		goto dW
	}
	bg = s
	jU = -2147483647
	dk = 0
	jV = bb
dX:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dk
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	pL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = pL
	pM = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[45])))
	if ak == 0 {
		j4 = bg
		j5 = dk
		j6 = W
		goto dY
	}
	jW = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < jW {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = jW + 1
dZ:
	jX = m.Env.PyObject_Vectorcall(m, bg, jV, jU, ak)
	a = m.M
	Fn2410(m, dk)
	a = m.M
	jY = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < jY {
		goto bj
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = jZ
	if jZ != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bj:
	j0 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < j0 {
		goto bk
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = j1
	if j1 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bk:
	j2 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < j2 {
		goto bl
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = j3
	if j3 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
bl:
	if jX != 0 {
		goto d0
	}
	eF = 0
	j4 = eF
	j5 = eF
	j6 = eF
dY:
	dl = 0
	eN = j4
	eO = 633
	eP = dl
	eQ = dl
	eR = j5
	eS = r
	eT = j6
	eU = dl
	eV = dl
	goto ak
dT:
	jK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < jK {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = jK + 1
d1:
	pF = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	*(*int32)(unsafe.Add(a, uint32(pF))) = r
	jL = 0
	pG = m.G1
	pH = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[38])))
	pI = m.Env.PyDict_SetItem(m, W, pH, aj)
	a = m.M
	if jL <= pI {
		goto dV
	}
	jM = jL
	jN = aj
	goto dU
dW:
	eD = *(*int32)(unsafe.Add(a, uint32(s)+8))
	eE = *(*int32)(unsafe.Add(a, uint32(s)+12))
	jQ = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < jQ {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(eE))) = jQ + 1
d2:
	jR = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < jR {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(eD))) = jR + 1
d3:
	jS = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < jS {
		goto bm
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = jT
	if jT != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bm:
	bg = eD
	jU = 2
	dk = eE
	jV = b + 64
	goto dX
d0:
	j7 = 0
	aO = jX
	aP = b
	aQ = r
	aR = e
	aS = c
	aT = d
	aU = j7
	aV = j7
	goto n
cf:
	pN = m.G1
	pO = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[15])))
	X = Fn2441(m, pO)
	a = m.M
	if X == 0 {
		an = 613
		ao = 0
		ap = e
		aq = d
		ar = g
		as = j
		goto c
	}
	pP = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(pP)+uint32(_consts[46])))
	pQ = *(*int32)(unsafe.Add(a, uint32(X)+4))
	ki = *(*int32)(unsafe.Add(a, uint32(pQ)+72))
	if ki == 0 {
		goto d4
	}
	pR = m.T0[ki].(func(*base.Module, int32, int32) int32)(m, X, kh)
	a = m.M
	x = pR
d5:
	if x != 0 {
		goto bS
	}
	kj = 0
	kk = X
	kl = 613
	km = kj
	kn = kj
	ko = e
	kp = d
	kq = g
	kr = j
	goto aq
d4:
	pS = m.Env.PyObject_GetAttr(m, X, kh)
	a = m.M
	x = pS
	goto d5
bT:
	eG = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	eH = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	kv = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < kv {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(eH))) = kv + 1
d6:
	kw = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < kw {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(eG))) = kw + 1
d7:
	kx = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < kx {
		goto bn
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ky
	if ky != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bn:
	kz = 2
	cc = eG
	eI = eH
	kA = b + 64
	goto bU
bV:
	eJ = *(*int32)(unsafe.Add(a, uint32(x)+8))
	eK = *(*int32)(unsafe.Add(a, uint32(x)+12))
	kD = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < kD {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(eK))) = kD + 1
d8:
	kE = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < kE {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(eJ))) = kE + 1
d9:
	kF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < kF {
		goto bo
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = kG
	if kG != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bo:
	kH = 3
	bi = eJ
	dm = eK
	kI = b + 64
	goto bW
bZ:
	kT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < kT {
		L = dn
		goto p
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = kU
	if kU != 0 {
		L = dn
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	L = dn
	goto p
bR:
	*(*int32)(unsafe.Add(a, uint32(L))) = kW + 1
	aO = L
	aP = b
	aQ = kV
	aR = e
	aS = c
	aT = d
	aU = g
	aV = L
	goto n
}
func Fn2767(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var nh, b, fO, db, fP, ni, fQ, fR, a6, nj, nk, fS, fT, fU, fV, fW int32
	var c, fX, fY, fZ, nl, eP, nm, bI, f0, f1, nn, no, np, f2, B, nq int32
	var f3, nr, f4, ns, nt, a7, f5, f6, nu, f7, f8, eQ, f9, nv, n, nw int32
	var C, nx, ny, nz, nA, nB, eR, ga, gb, nC, D, nD, nE, nF, nG, nH int32
	var eS, gc, gd, ge, gf, gg, nI, eT, nJ, bJ, gh, gi, gj, gk, nK, nL int32
	var nM, gl, E, nN, gm, nO, gn, nP, nQ, F, gp, gq, nR, nS, eU, eV int32
	var gr, gs, gt, gu, a8, bK, gv, gw, nT, t, gx, gy, gz, gA, nU, nV int32
	var nW, nX, gB, gC, gD, gE, dc, nY, nZ, Z, n0, n1, eW, eX, gF, gG int32
	var gH, gI, a9, dd, gJ, gK, eY, n2, n3, aI, gL, bL, gM, gN, gO, gP int32
	var gQ, gR, gS, G, eZ, gT, gU, ba, gV, gW, gX, n4, e0, n5, bM, gY int32
	var gZ, n6, n7, n8, g0, H, n9, g1, oa, g2, ob, oc, bb, g3, g4, od int32
	var g5, g6, g7, oe, e1, of, bN, g8, g9, og, oh, oi, ha, e2, hb, oj int32
	var I, ok, hc, ol, hd, om, on, bO, he, hf, bP, oo, op, hg, oq, de int32
	var or, u, hh, hi, os, ot, ou, hj, hk, hl, ov, ow, ox, hm, J, oy int32
	var hn, oz, ho, oA, oB, K, hp, hq, oC, oD, e3, e4, hr, hs, ht, hu int32
	var hv, bc, hw, aJ, oE, oF, aK, hx, hy, hz, hA, hB, hC, hD, hE, L int32
	var oG, hF, oH, hG, oI, oJ, N, hH, r, hI, hJ, oK, oL, e5, e6, hK int32
	var hL, hM, hN, hO, aL, hP, bd, oM, oN, aM, hQ, hR, hS, hT, hU, hV int32
	var hW, hX, hY, e7, e8, v, d, oO, oP, hZ, oQ, df, oR, w, h0, h1 int32
	var oS, oT, oU, h2, O, oV, h3, oW, h4, oX, oY, P, x, h5, h6, oZ int32
	var o0, e9, fa, h7, h8, h9, ia, bQ, be, ib, ic, id, ie, ig, ih, ii int32
	var ij, ik, il, o1, o2, o3, im, Q, o4, in, o5, io, o6, o7, R, dg int32
	var ip, iq, o8, o9, fb, fc, ir, is, it, iu, bR, bf, iv, iw, ix, iy int32
	var iz, iA, iB, iC, e, s, fd, fe, iD, pa, pb, pc, iE, pd, pe, pf int32
	var bS, iF, pg, ph, pi, pj, f, bT, o, iG, iH, dh, iI, pk, pl, pm int32
	var iJ, iK, pn, po, pp, iL, iM, pq, pr, ps, iN, bU, pt, pu, pv, pw int32
	var g, bV, iO, px, ff, py, bW, iP, iQ, pz, pA, pB, iR, S, pC, iS int32
	var pD, iT, pE, pF, q, aN, iU, iV, iW, pG, fg, pH, bX, iX, iY, pI int32
	var pJ, pK, iZ, T, pL, i0, pM, i1, pN, pO, U, i2, i3, i4, pP, pQ int32
	var fh, fi, i5, i6, i7, i8, bY, i9, bg, ja, aa, jb, jc, jd, je, fj int32
	var jf, pR, pS, ab, pT, jg, pU, jh, pV, pW, V, di, ji, jj, pX, pY int32
	var fk, fl, jk, jl, jm, jn, bZ, fm, jo, jp, pZ, bh, jq, jr, p0, p1 int32
	var fn, fo, js, jt, ju, jv, dj, jw, bi, jx, p2, aO, jy, h, jz, jA int32
	var jB, jC, jD, jE, jF, jG, dk, jH, jI, jJ, jK, fp, p3, p4, ac, p5 int32
	var jL, p6, jM, p7, p8, i, jN, jO, jP, p9, qa, ad, qb, jQ, qc, jR int32
	var qd, qe, l, jS, jT, jU, jV, fq, qf, qg, ae, qh, jW, qi, jX, qj int32
	var qk, W, dl, jY, jZ, ql, qm, fr, fs, j0, j1, j2, j3, j4, ft, b0 int32
	var j5, fu, j6, j7, dm, X, j8, j9, ka, kb, kc, kd, aP, fv, qn, ke int32
	var qo, qp, qq, qr, qs, qt, qu, qv, qw, qx, qy, qz, b1, b2, bj, qA int32
	var qB, bk, kf, kg, kh, qC, qD, fw, fx, ki, kj, kk, kl, dn, bl, km int32
	var kn, ko, qE, aQ, kp, p, kq, kr, ks, kt, ku, kv, kw, kx, do, ky int32
	var kz, kA, kB, kC, qF, qG, af, kD, kE, kF, qH, kG, qI, kH, qJ, qK int32
	var Y, kI, kJ, kK, qL, qM, fy, fz, kL, kM, kN, kO, dp, kP, bm, kQ int32
	var qN, kR, qO, aR, kS, y, kT, kU, kV, kW, kX, kY, kZ, k0, fA, z int32
	var fB, dq, b3, qP, qQ, qR, qS, fC, fD, aS, k1, qT, k2, qU, qV, qW int32
	var k3, k4, qX, qY, fE, fF, k5, k6, k7, k8, k9, la, dr, bn, qZ, aT int32
	var lb, ds, lc, ld, le, lf, lg, lh, li, lj, lk, ll, b4, lm, ln, lo int32
	var lp, lq, lr, ls, bo, bp, bq, br, lt, lu, lv, bs, lw, lx, ly, b5 int32
	var lz, lA, lB, lC, lD, dt, lE, lF, du, dv, dw, dx, dy, dz, lG, dA int32
	var dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, lH, lI, b6, lJ int32
	var lK, lL, lM, lN, lO, lP, dN, lQ, lR, lS, lT, lU, lV, lW, lX, lY int32
	var lZ, l2, l3, l4, l5, l6, l7, l8, l9, ma, mb, mc, md, me, mf, mg int32
	var mh, dO, dP, dQ, dR, dS, dT, dU, mi, mj, mk, ml, mm, mn, mo, dV int32
	var mp, mq, mr, ms, mt, mu, mv, mw, mx, my, mz, mA, bt, dW, dX, dY int32
	var dZ, d0, d1, d2, d3, d4, d5, d6, d7, mB, mC, b7, b8, b9, ca, cb int32
	var cc, cd, ce, cf, cg, ch, ci, cj, fG, ag, ah, ai, aj, ak, al, am int32
	var an, ao, ap, aq, ar, as, at, mD, mE, bu, bv, bw, bx, by, bz, bA int32
	var bB, bC, bD, bE, bF, bG, au, av, aw, ax, ay, az, aA, aB, aC, aD int32
	var aE, aF, aG, mF, mG, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu int32
	var cv, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, mH, mI, cw int32
	var cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, ek, el, em, en, eo, ep int32
	var eq, er, es, et, eu, mJ, mK, cH, cI, cJ, cK, cL, cM, cN, cO, cP int32
	var cQ, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, mL, mM, cR, cS, cT int32
	var cU, cV, cW, cX, cY, cZ, eF, eG, eH, eI, eJ, eK, eL, eM, eN, mN int32
	var mO, aU, aV, aW, aX, aY, aZ, a0, a1, mP, mQ, mR, mS, mT, mU, mV int32
	var mW, mX, mY, mZ, fH, fI, fJ, fK, fL, fM, c0, c1, eO, c2, c3, c4 int32
	var m0, fN, c5, c6, c7, c8, c9, da, m1, m2, a2, A, a3, a4, a5, m3 int32
	var m4, m5, m6, m7, m8, m9, na, nb, nc, j, k, nd, bH, aH, ne, nf int32
	var ng int64
	_ = nj
	nh = m.G0
	b = nh - 32
	m.G0 = b
	fO = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[47])))
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[48])))
	if fP < 1 {
		goto L
	}
	ni = *(*int32)(unsafe.Add(a, uint32(db)+16))
	if ni != 20 {
		goto L
	}
	fQ = m.G1
	fR = fP + -1
	*(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[48]))) = fR
	a6 = *(*int32)(unsafe.Add(a, uint32(fQ+805924+fR<<2)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(a6)+16)) = 0
	ng = 0
	*(*int64)(unsafe.Add(a, uint32(a6)+8)) = ng
	*(*int64)(unsafe.Add(a, uint32(a6))) = ng
	nj = m.Env.PyObject_Init(m, a6, db)
	a = m.M
	m.Env.PyObject_GC_Track(m, a6)
	a = m.M
	c = a6
bv:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0
	fX = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fX {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fX + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	fY = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < fY {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = fY + 1
bx:
	fZ = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[7])))
	eP = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[49])))
	nm = *(*int32)(unsafe.Add(a, uint32(eP)+12))
	bI = m.Env.X_PyDict_GetItem_KnownHash(m, nl, eP, nm)
	a = m.M
	if bI == 0 {
		goto by
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < f0 {
		B = bI
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = f0 + 1
	B = bI
M:
	nq = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[50])))
	nr = *(*int32)(unsafe.Add(a, uint32(B)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(nr)+72))
	if f4 == 0 {
		goto bz
	}
	ns = m.T0[f4].(func(*base.Module, int32, int32) int32)(m, B, f3)
	a = m.M
	a7 = ns
bA:
	if a7 != 0 {
		goto bB
	}
	mg = B
	mh = 672
bC:
	dO = 0
	dP = mg
	dQ = mh
	dR = dO
	dS = dO
	dT = dO
	dU = dO
l:
	mi = dP
	mj = dQ
	mk = dR
	ml = dS
	mm = 0
	mn = dT
	mo = dU
bD:
	dV = 0
	mp = mi
	mq = dV
	mr = mj
	ms = dV
	mt = mk
	mu = ml
	mv = dV
	mw = mm
	mx = mn
	my = mo
	mz = dV
bE:
	mA = 0
	bt = mp
	dW = mq
	dX = mA
	dY = mr
	dZ = ms
	d0 = mt
	d1 = mu
	d2 = mA
	d3 = mv
	d4 = mw
	d5 = mx
	d6 = my
	d7 = mz
m:
	mB = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < mB {
		goto N
	}
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = mC
	if mC != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
N:
	b7 = dW
	b8 = d7
	b9 = dX
	ca = dY
	cb = dZ
	cc = d0
	cd = d1
	ce = d2
	cf = d3
	cg = d4
	ch = d5
	ci = d6
	cj = 0
n:
	fG = 0
	if b8 == fG {
		bu = b7
		bv = b9
		bw = ca
		bx = cb
		by = cc
		bz = cd
		bA = ce
		bB = cf
		bC = cg
		bD = ch
		bE = ci
		bF = fG
		bG = cj
		goto i
	}
	ag = b7
	ah = b8
	ai = b9
	aj = ca
	ak = cb
	al = cc
	am = cd
	an = ce
	ao = cf
	ap = cg
	aq = ch
	ar = ci
	as = fG
	at = cj
d:
	mD = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < mD {
		bu = ag
		bv = ai
		bw = aj
		bx = ak
		by = al
		bz = am
		bA = an
		bB = ao
		bC = ap
		bD = aq
		bE = ar
		bF = as
		bG = at
		goto i
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = mE
	if mE != 0 {
		bu = ag
		bv = ai
		bw = aj
		bx = ak
		by = al
		bz = am
		bA = an
		bB = ao
		bC = ap
		bD = aq
		bE = ar
		bF = as
		bG = at
		goto i
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	bu = ag
	bv = ai
	bw = aj
	bx = ak
	by = al
	bz = am
	bA = an
	bB = ao
	bC = ap
	bD = aq
	bE = ar
	bF = as
	bG = at
i:
	if bu == 0 {
		ck = bv
		cl = bw
		cm = bx
		cn = by
		co = bz
		cp = bA
		cq = bB
		cr = bC
		cs = bD
		ct = bE
		cu = bF
		cv = bG
		goto o
	}
	au = bu
	av = bv
	aw = bw
	ax = bx
	ay = by
	az = bz
	aA = bA
	aB = bB
	aC = bC
	aD = bD
	aE = bE
	aF = bF
	aG = bG
e:
	mF = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < mF {
		ck = av
		cl = aw
		cm = ax
		cn = ay
		co = az
		cp = aA
		cq = aB
		cr = aC
		cs = aD
		ct = aE
		cu = aF
		cv = aG
		goto o
	}
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = mG
	if mG != 0 {
		ck = av
		cl = aw
		cm = ax
		cn = ay
		co = az
		cp = aA
		cq = aB
		cr = aC
		cs = aD
		ct = aE
		cu = aF
		cv = aG
		goto o
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	ck = av
	cl = aw
	cm = ax
	cn = ay
	co = az
	cp = aA
	cq = aB
	cr = aC
	cs = aD
	ct = aE
	cu = aF
	cv = aG
o:
	if cm == 0 {
		cw = ck
		cx = cl
		cy = cn
		cz = co
		cA = cp
		cB = cq
		cC = cr
		cD = cs
		cE = ct
		cF = cu
		cG = cv
		goto p
	}
	d8 = ck
	d9 = cl
	ea = cm
	eb = cn
	ec = co
	ed = cp
	ee = cq
	ef = cr
	eg = cs
	eh = ct
	ei = cu
	ej = cv
bF:
	mH = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < mH {
		cw = d8
		cx = d9
		cy = eb
		cz = ec
		cA = ed
		cB = ee
		cC = ef
		cD = eg
		cE = eh
		cF = ei
		cG = ej
		goto p
	}
	mI = mH + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = mI
	if mI != 0 {
		cw = d8
		cx = d9
		cy = eb
		cz = ec
		cA = ed
		cB = ee
		cC = ef
		cD = eg
		cE = eh
		cF = ei
		cG = ej
		goto p
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
	cw = d8
	cx = d9
	cy = eb
	cz = ec
	cA = ed
	cB = ee
	cC = ef
	cD = eg
	cE = eh
	cF = ei
	cG = ej
p:
	if cG == 0 {
		cH = cw
		cI = cx
		cJ = cy
		cK = cz
		cL = cA
		cM = cB
		cN = cC
		cO = cD
		cP = cE
		cQ = cF
		goto q
	}
	ek = cw
	el = cx
	em = cy
	en = cz
	eo = cA
	ep = cB
	eq = cC
	er = cD
	es = cE
	et = cF
	eu = cG
bG:
	mJ = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < mJ {
		cH = ek
		cI = el
		cJ = em
		cK = en
		cL = eo
		cM = ep
		cN = eq
		cO = er
		cP = es
		cQ = et
		goto q
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = mK
	if mK != 0 {
		cH = ek
		cI = el
		cJ = em
		cK = en
		cL = eo
		cM = ep
		cN = eq
		cO = er
		cP = es
		cQ = et
		goto q
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
	cH = ek
	cI = el
	cJ = em
	cK = en
	cL = eo
	cM = ep
	cN = eq
	cO = er
	cP = es
	cQ = et
q:
	if cM == 0 {
		cR = cH
		cS = cI
		cT = cJ
		cU = cK
		cV = cL
		cW = cN
		cX = cO
		cY = cP
		cZ = cQ
		goto r
	}
	ev = cH
	ew = cI
	ex = cJ
	ey = cK
	ez = cL
	eA = cM
	eB = cN
	eC = cO
	eD = cP
	eE = cQ
bH:
	mL = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < mL {
		cR = ev
		cS = ew
		cT = ex
		cU = ey
		cV = ez
		cW = eB
		cX = eC
		cY = eD
		cZ = eE
		goto r
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = mM
	if mM != 0 {
		cR = ev
		cS = ew
		cT = ex
		cU = ey
		cV = ez
		cW = eB
		cX = eC
		cY = eD
		cZ = eE
		goto r
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
	cR = ev
	cS = ew
	cT = ex
	cU = ey
	cV = ez
	cW = eB
	cX = eC
	cY = eD
	cZ = eE
r:
	if cV == 0 {
		aU = cR
		aV = cS
		aW = cT
		aX = cU
		aY = cW
		aZ = cX
		a0 = cY
		a1 = cZ
		goto s
	}
	eF = cR
	eG = cS
	eH = cT
	eI = cU
	eJ = cV
	eK = cW
	eL = cX
	eM = cY
	eN = cZ
bI:
	mN = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < mN {
		aU = eF
		aV = eG
		aW = eH
		aX = eI
		aY = eK
		aZ = eL
		a0 = eM
		a1 = eN
		goto s
	}
	mO = mN + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = mO
	if mO != 0 {
		aU = eF
		aV = eG
		aW = eH
		aX = eI
		aY = eK
		aZ = eL
		a0 = eM
		a1 = eN
		goto s
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
	aU = eF
	aV = eG
	aW = eH
	aX = eI
	aY = eK
	aZ = eL
	a0 = eM
	a1 = eN
s:
	if a1 == 0 {
		goto t
	}
	mP = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < mP {
		goto t
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = mQ
	if mQ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
t:
	if aU == 0 {
		fH = aV
		fI = aW
		fJ = aX
		fK = aY
		fL = aZ
		fM = a0
		goto O
	}
	mR = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < mR {
		fH = aV
		fI = aW
		fJ = aX
		fK = aY
		fL = aZ
		fM = a0
		goto O
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = mS
	if mS != 0 {
		c0 = aZ
		c1 = a0
		eO = aV
		c2 = aW
		c3 = aX
		c4 = aY
		goto u
	}
	mT = aU
	mU = aV
	mV = aW
	mW = aX
	mX = aY
	mY = aZ
	mZ = a0
bJ:
	m.Env.X_Py_Dealloc(m, mT)
	a = m.M
	fH = mU
	fI = mV
	fJ = mW
	fK = mX
	fL = mY
	fM = mZ
O:
	c0 = fL
	c1 = fM
	eO = fH
	c2 = fI
	c3 = fJ
	c4 = fK
u:
	m0 = m.G1
	Fn2460(m, m0+66510, eO, m0+2690)
	a = m.M
	fN = 0
	if c3 == fN {
		a2 = c0
		A = fN
		a3 = c1
		a4 = c2
		a5 = c4
		goto v
	}
	c5 = c0
	c6 = fN
	c7 = c1
	c8 = c2
	c9 = c3
	da = c4
P:
	m1 = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < m1 {
		a2 = c5
		A = c6
		a3 = c7
		a4 = c8
		a5 = da
		goto v
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = m2
	if m2 != 0 {
		a2 = c5
		A = c6
		a3 = c7
		a4 = c8
		a5 = da
		goto v
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
	a2 = c5
	A = c6
	a3 = c7
	a4 = c8
	a5 = da
v:
	if a4 == 0 {
		goto w
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < m3 {
		goto w
	}
	m4 = m3 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = m4
	if m4 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
w:
	if a3 == 0 {
		goto x
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < m5 {
		goto x
	}
	m6 = m5 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = m6
	if m6 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
x:
	if a2 == 0 {
		goto y
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < m7 {
		goto y
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = m8
	if m8 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
y:
	if a5 == 0 {
		goto z
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < m9 {
		goto z
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = na
	if na != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
z:
	if A != 0 {
		goto bK
	}
	bH = 0
	aH = c
f:
	ne = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ne {
		goto Q
	}
	nf = ne + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = nf
	if nf != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
Q:
	m.G0 = b + 32
	return bH
a:
	nd = m.G1
	Fn2460(m, nd+66510, k, nd+2690)
	a = m.M
	bH = 0
	aH = j
	goto f
L:
	nk = *(*int32)(unsafe.Add(a, uint32(db)+152))
	fS = m.T0[nk].(func(*base.Module, int32, int32) int32)(m, db, 0)
	a = m.M
	if fS != 0 {
		c = fS
		goto bv
	}
	fT = 671
	fU = m.G5
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < fV {
		j = fU
		k = fT
		goto a
	}
	fW = m.G5
	*(*int32)(unsafe.Add(a, uint32(fW))) = fV + 1
	j = fW
	k = fT
	goto a
by:
	f1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f1 == 0 {
		goto R
	}
	nn = m.G17
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	np = m.Env.PyErr_GivenExceptionMatches(m, f1, no)
	a = m.M
	if np != 0 {
		goto bL
	}
	j = c
	k = 672
	goto a
R:
	f2 = Fn2463(m, eP)
	a = m.M
	if f2 != 0 {
		B = f2
		goto M
	}
	j = c
	k = 672
	goto a
bL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto R
bz:
	nt = m.Env.PyObject_GetAttr(m, B, f3)
	a = m.M
	a7 = nt
	goto bA
bB:
	f5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < f5 {
		goto S
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = f6
	if f6 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
S:
	nu = *(*int32)(unsafe.Add(a, uint32(c)+16))
	f7 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < f7 {
		goto T
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = f8
	if f8 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
T:
	if nu != a7 {
		goto b
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f9 = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < f9 {
		n = eQ
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(eQ))) = f9 + 1
	nv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = nv
bM:
	nw = m.G25
	C = m.Env.PyObject_RichCompare(m, n, nw, int32(3))
	a = m.M
	if C == 0 {
		ba = n
		goto g
	}
	nx = m.G12
	if C == nx {
		goto U
	}
	ny = m.G11
	if C == ny {
		goto U
	}
	nz = m.G5
	if C != nz {
		goto bN
	}
U:
	nA = m.G12
	eR = base.B2i32(C == nA)
bO:
	ga = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ga {
		goto V
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gb
	if gb != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
V:
	if eR < 0 {
		ba = n
		goto g
	}
	if eR == 0 {
		goto bP
	}
	nC = m.G39
	D = m.Env.PyObject_RichCompare(m, n, nC, int32(3))
	a = m.M
	if D == 0 {
		ba = n
		goto g
	}
	nD = m.G12
	if D == nD {
		goto W
	}
	nE = m.G11
	if D == nE {
		goto W
	}
	nF = m.G5
	if D != nF {
		goto bQ
	}
W:
	nG = m.G12
	eS = base.B2i32(D == nG)
bR:
	gc = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gc {
		goto X
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gd
	if gd != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
X:
	if eS < 0 {
		ba = n
		goto g
	}
	ge = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ge {
		goto Y
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gf
	if gf != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Y:
	if eS == 0 {
		goto b
	}
	gg = m.G1
	nI = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[7])))
	eT = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[53])))
	nJ = *(*int32)(unsafe.Add(a, uint32(eT)+12))
	bJ = m.Env.X_PyDict_GetItem_KnownHash(m, nI, eT, nJ)
	a = m.M
	if bJ == 0 {
		goto bS
	}
	gh = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < gh {
		E = bJ
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = gh + 1
	E = bJ
Z:
	nN = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[54])))
	nO = *(*int32)(unsafe.Add(a, uint32(E)+4))
	gn = *(*int32)(unsafe.Add(a, uint32(nO)+72))
	if gn == 0 {
		goto bT
	}
	nP = m.T0[gn].(func(*base.Module, int32, int32) int32)(m, E, gm)
	a = m.M
	F = nP
bU:
	if F != 0 {
		goto bV
	}
	lH = E
	lI = 672
bW:
	b6 = 0
	lJ = lH
	lK = lI
	lL = b6
	lM = b6
	lN = b6
	lO = b6
	lP = b6
bX:
	dN = 0
	lQ = dN
	lR = lJ
	lS = lK
	lT = dN
	lU = lL
	lV = lM
	lW = dN
	lX = lN
	lY = lO
	lZ = lP
	l2 = dN
bY:
	l3 = lQ
	l4 = lR
	l5 = lS
	l6 = lT
	l7 = lU
	l8 = lV
	l9 = 0
	ma = lW
	mb = lX
	mc = lY
	md = lZ
	me = l2
bZ:
	mf = 0
	ag = l3
	ah = l4
	ai = mf
	aj = l5
	ak = l6
	al = l7
	am = l8
	an = l9
	ao = ma
	ap = mb
	aq = mc
	ar = md
	as = mf
	at = me
	goto d
A:
	dM = 0
	if dA == dM {
		bu = dB
		bv = dC
		bw = dD
		bx = dE
		by = dF
		bz = dG
		bA = dH
		bB = dI
		bC = dJ
		bD = dK
		bE = dL
		bF = dM
		bG = dM
		goto i
	}
	bt = dA
	dW = dB
	dX = dC
	dY = dD
	dZ = dE
	d0 = dF
	d1 = dG
	d2 = dH
	d3 = dI
	d4 = dJ
	d5 = dK
	d6 = dL
	d7 = dM
	goto m
j:
	lG = m.G1
	Fn2460(m, lG+66510, dw, lG+2690)
	a = m.M
	c5 = dv
	c6 = 0
	c7 = dx
	c8 = dy
	c9 = d
	da = dz
	goto P
c:
	du = 0
	dv = du
	dw = 681
	dx = du
	dy = du
	dz = du
	goto j
aa:
	dv = g
	dw = lE
	dx = f
	dy = e
	dz = lF
	goto j
ab:
	lE = 709
	lF = 0
	goto aa
ac:
	dt = 0
	d8 = dt
	d9 = lB
	ea = q
	eb = e
	ec = d
	ed = dt
	ee = dt
	ef = lC
	eg = g
	eh = f
	ei = dt
	ej = lD
	goto bF
ad:
	lA = 0
	lB = lz
	lC = lA
	lD = lA
	goto ac
ae:
	lz = 710
	goto ad
af:
	b5 = 0
	au = aa
	av = ly
	aw = jf
	ax = q
	ay = e
	az = d
	aA = b5
	aB = b5
	aC = b5
	aD = g
	aE = f
	aF = b5
	aG = b5
	goto e
ag:
	lx = 0
	lQ = lw
	lR = l
	lS = jV
	lT = lx
	lU = e
	lV = d
	lW = i
	lX = h
	lY = g
	lZ = f
	l2 = lx
	goto bY
ah:
	c5 = g
	c6 = ds
	c7 = f
	c8 = e
	c9 = d
	da = h
	goto P
k:
	lt = *(*int32)(unsafe.Add(a, uint32(bo)))
	if lt <= 1073741823 {
		goto b0
	}
	lu = 0
	c0 = 0
	c1 = lu
	eO = bp
	c2 = bq
	c3 = br
	c4 = lu
	goto u
b:
	gX = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[7])))
	e0 = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[49])))
	n5 = *(*int32)(unsafe.Add(a, uint32(e0)+12))
	bM = m.Env.X_PyDict_GetItem_KnownHash(m, n4, e0, n5)
	a = m.M
	if bM == 0 {
		goto b1
	}
	gY = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < gY {
		H = bM
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = gY + 1
	H = bM
ai:
	n9 = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[50])))
	oa = *(*int32)(unsafe.Add(a, uint32(H)+4))
	g2 = *(*int32)(unsafe.Add(a, uint32(oa)+72))
	if g2 == 0 {
		goto b2
	}
	ob = m.T0[g2].(func(*base.Module, int32, int32) int32)(m, H, g1)
	a = m.M
	bb = ob
b3:
	if bb != 0 {
		goto b4
	}
	mg = H
	mh = 677
	goto bC
g:
	if ba == 0 {
		goto b5
	}
	gV = 0
	bo = ba
	bp = 672
	bq = gV
	br = gV
	goto k
bN:
	nB = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	eR = nB
	goto bO
bS:
	gk = m.Env.PyErr_Occurred(m)
	a = m.M
	if gk == 0 {
		goto aj
	}
	nK = m.G17
	nL = *(*int32)(unsafe.Add(a, uint32(nK)))
	nM = m.Env.PyErr_GivenExceptionMatches(m, gk, nL)
	a = m.M
	if nM != 0 {
		goto b6
	}
	j = c
	k = 672
	goto a
bP:
	gi = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gi {
		goto b
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gj
	if gj != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
bQ:
	nH = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	eS = nH
	goto bR
aj:
	gl = Fn2463(m, eT)
	a = m.M
	if gl != 0 {
		E = gl
		goto Z
	}
	j = c
	k = 672
	goto a
b6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aj
bT:
	nQ = m.Env.PyObject_GetAttr(m, E, gm)
	a = m.M
	F = nQ
	goto bU
bV:
	gp = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gp {
		goto ak
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gq
	if gq != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ak:
	nR = *(*int32)(unsafe.Add(a, uint32(F)+4))
	nS = m.G22
	if nR == nS {
		goto b7
	}
	a8 = 0
	bK = F
	gv = b + 4
	gw = -2147483647
b8:
	*(*int32)(unsafe.Add(a, uint32(b))) = a8
	nT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = nT
	t = Fn2447(m, bK, gv, gw)
	a = m.M
	if a8 == 0 {
		goto B
	}
	gx = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gx {
		goto B
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = gy
	if gy != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
B:
	gz = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < gz {
		goto al
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = gA
	if gA != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
al:
	if t != 0 {
		goto b9
	}
	j = c
	k = 672
	goto a
b7:
	eU = *(*int32)(unsafe.Add(a, uint32(F)+8))
	eV = *(*int32)(unsafe.Add(a, uint32(F)+12))
	gr = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < gr {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(eV))) = gr + 1
ca:
	gs = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < gs {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(eU))) = gs + 1
cb:
	gt = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gt {
		goto am
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gu
	if gu != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
am:
	a8 = eV
	bK = eU
	gv = b
	gw = 2
	goto b8
b9:
	nU = m.G12
	if t == nU {
		goto an
	}
	nV = m.G11
	if t == nV {
		goto an
	}
	nW = m.G5
	if t != nW {
		goto cc
	}
an:
	nX = m.G12
	gC = base.B2i32(t == nX)
cd:
	gD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gD {
		goto ao
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gE
	if gE != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ao:
	if gC != 0 {
		goto b
	}
	dc = 673
	nY = m.G1
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[55])))
	Z = Fn2441(m, nZ)
	a = m.M
	if Z == 0 {
		j = c
		k = dc
		goto a
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	n1 = m.G22
	if n0 == n1 {
		goto ce
	}
	a9 = Z
	dd = 0
	gJ = b + 4
	gK = -2147483647
cf:
	*(*int32)(unsafe.Add(a, uint32(b))) = dd
	eY = m.G1
	n2 = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n2
	n3 = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n3
	aI = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[58])))
	if aI == 0 {
		gR = a9
		gS = dd
		goto cg
	}
	gL = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gL {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = gL + 1
ch:
	bL = m.Env.PyObject_Vectorcall(m, a9, gJ, gK, aI)
	a = m.M
	Fn2410(m, dd)
	a = m.M
	gM = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gM {
		goto ap
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = gN
	if gN != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
ap:
	gO = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gO {
		goto aq
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = gP
	if gP != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aq:
	if bL != 0 {
		goto ci
	}
	gQ = 0
	gR = gQ
	gS = gQ
cg:
	G = 0
	dA = gR
	dB = gS
	dC = G
	dD = 673
	dE = G
	dF = G
	dG = G
	dH = G
	dI = G
	dJ = G
	dK = G
	dL = G
	goto A
cc:
	gB = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if gB < 0 {
		ba = t
		goto g
	}
	gC = gB
	goto cd
ce:
	eW = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	eX = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	gF = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < gF {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(eX))) = gF + 1
cj:
	gG = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < gG {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(eW))) = gG + 1
ck:
	gH = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gH {
		goto ar
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gI
	if gI != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ar:
	a9 = eW
	dd = eX
	gJ = b
	gK = 2
	goto cf
ci:
	eZ = 0
	Fn2495(m, bL, eZ, eZ, eZ)
	a = m.M
	gT = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < gT {
		j = c
		k = dc
		goto a
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = gU
	if gU != 0 {
		j = c
		k = dc
		goto a
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
	j = c
	k = dc
	goto a
b5:
	gW = m.G1
	Fn2460(m, gW+66510, 672, gW+2690)
	a = m.M
	bH = 0
	aH = c
	goto f
b1:
	gZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if gZ == 0 {
		goto as
	}
	n6 = m.G17
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	n8 = m.Env.PyErr_GivenExceptionMatches(m, gZ, n7)
	a = m.M
	if n8 != 0 {
		goto cl
	}
	j = c
	k = 677
	goto a
as:
	g0 = Fn2463(m, e0)
	a = m.M
	if g0 != 0 {
		H = g0
		goto ai
	}
	j = c
	k = 677
	goto a
cl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto as
b2:
	oc = m.Env.PyObject_GetAttr(m, H, g1)
	a = m.M
	bb = oc
	goto b3
b4:
	g3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < g3 {
		goto at
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = g4
	if g4 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
at:
	od = *(*int32)(unsafe.Add(a, uint32(c)+16))
	g5 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < g5 {
		goto au
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = g6
	if g6 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
au:
	if od != bb {
		goto cm
	}
	g7 = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[7])))
	e1 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[59])))
	of = *(*int32)(unsafe.Add(a, uint32(e1)+12))
	bN = m.Env.X_PyDict_GetItem_KnownHash(m, oe, e1, of)
	a = m.M
	if bN == 0 {
		goto cn
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < g8 {
		I = bN
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = g8 + 1
	I = bN
av:
	ok = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[60])))
	ol = *(*int32)(unsafe.Add(a, uint32(I)+4))
	hd = *(*int32)(unsafe.Add(a, uint32(ol)+72))
	if hd == 0 {
		goto co
	}
	om = m.T0[hd].(func(*base.Module, int32, int32) int32)(m, I, hc)
	a = m.M
	bO = om
cp:
	if bO != 0 {
		goto cq
	}
	lH = I
	lI = 677
	goto bW
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bP
	oo = *(*int32)(unsafe.Add(a, uint32(c)+12))
	op = m.G39
	hg = m.G1
	oq = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[7])))
	de = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[15])))
	or = *(*int32)(unsafe.Add(a, uint32(de)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, oq, de, or)
	a = m.M
	if oo != op {
		goto cr
	}
	if u == 0 {
		goto cs
	}
	hh = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hh {
		L = u
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = hh + 1
	L = u
aw:
	oG = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[61])))
	oH = *(*int32)(unsafe.Add(a, uint32(L)+4))
	hG = *(*int32)(unsafe.Add(a, uint32(oH)+72))
	if hG == 0 {
		goto ct
	}
	oI = m.T0[hG].(func(*base.Module, int32, int32) int32)(m, L, hF)
	a = m.M
	N = oI
cu:
	if N != 0 {
		goto cv
	}
	hH = L
cw:
	r = 0
	au = hH
	av = r
	aw = 679
	ax = r
	ay = r
	az = r
	aA = r
	aB = r
	aC = r
	aD = r
	aE = r
	aF = r
	aG = r
	goto e
cm:
	e2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	hb = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < hb {
		bP = e2
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e2))) = hb + 1
	oj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bP = oj
	goto h
cn:
	g9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g9 == 0 {
		goto ax
	}
	og = m.G17
	oh = *(*int32)(unsafe.Add(a, uint32(og)))
	oi = m.Env.PyErr_GivenExceptionMatches(m, g9, oh)
	a = m.M
	if oi != 0 {
		goto cx
	}
	j = c
	k = 677
	goto a
ax:
	ha = Fn2463(m, e1)
	a = m.M
	if ha != 0 {
		I = ha
		goto av
	}
	j = c
	k = 677
	goto a
cx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ax
co:
	on = m.Env.PyObject_GetAttr(m, I, hc)
	a = m.M
	bO = on
	goto cp
cq:
	he = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < he {
		bP = bO
		goto h
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = hf
	if hf != 0 {
		bP = bO
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	bP = bO
	goto h
ay:
	oO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	oP = m.G39
	hZ = m.G1
	oQ = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[7])))
	df = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[15])))
	oR = *(*int32)(unsafe.Add(a, uint32(df)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, oQ, df, oR)
	a = m.M
	if oO != oP {
		goto cy
	}
	if w == 0 {
		goto cz
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < h0 {
		O = w
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = h0 + 1
	O = w
az:
	oV = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[61])))
	oW = *(*int32)(unsafe.Add(a, uint32(O)+4))
	h4 = *(*int32)(unsafe.Add(a, uint32(oW)+72))
	if h4 == 0 {
		goto cA
	}
	oX = m.T0[h4].(func(*base.Module, int32, int32) int32)(m, O, h3)
	a = m.M
	P = oX
cB:
	if P != 0 {
		goto cC
	}
	x = 0
	au = O
	av = x
	aw = 681
	ax = x
	ay = x
	az = d
	aA = x
	aB = x
	aC = x
	aD = x
	aE = x
	aF = x
	aG = x
	goto e
C:
	v = 0
	b7 = v
	b8 = e7
	b9 = v
	ca = 679
	cb = e8
	cc = v
	cd = v
	ce = v
	cf = v
	cg = v
	ch = v
	ci = v
	cj = v
	goto n
aA:
	hY = 0
	e7 = hY
	e8 = hY
	goto C
cv:
	hI = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hI {
		goto aB
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = hJ
	if hJ != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aB:
	oK = *(*int32)(unsafe.Add(a, uint32(N)+4))
	oL = m.G22
	if oK == oL {
		goto cD
	}
	hO = b + 4
	aL = 0
	hP = -2147483648
	bd = N
cE:
	oM = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = oM
	*(*int32)(unsafe.Add(a, uint32(b))) = aL
	oN = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[62])))
	if aM == 0 {
		e7 = aL
		e8 = bd
		goto C
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < hQ {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = hQ + 1
cF:
	hR = m.Env.PyObject_Vectorcall(m, bd, hO, hP, aM)
	a = m.M
	if aL == 0 {
		goto D
	}
	hS = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < hS {
		goto D
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = hT
	if hT != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
D:
	hU = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < hU {
		goto aC
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = hV
	if hV != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aC:
	hW = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < hW {
		goto aD
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = hX
	if hX != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aD:
	if hR != 0 {
		d = hR
		goto ay
	}
	goto aA
cr:
	if u == 0 {
		goto cG
	}
	hk = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hk {
		J = u
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = hk + 1
	J = u
aE:
	oy = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[51])))
	oz = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ho = *(*int32)(unsafe.Add(a, uint32(oz)+72))
	if ho == 0 {
		goto cH
	}
	oA = m.T0[ho].(func(*base.Module, int32, int32) int32)(m, J, hn)
	a = m.M
	K = oA
cI:
	if K == 0 {
		hH = J
		goto cw
	}
	hp = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hp {
		goto aF
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hq
	if hq != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aF:
	oC = *(*int32)(unsafe.Add(a, uint32(K)+4))
	oD = m.G22
	if oC == oD {
		goto cJ
	}
	hv = b + 4
	bc = K
	hw = -2147483648
	aJ = 0
cK:
	oE = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = oE
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ
	oF = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[62])))
	if aK == 0 {
		e7 = bc
		e8 = aJ
		goto C
	}
	hx = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < hx {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = hx + 1
cL:
	hy = m.Env.PyObject_Vectorcall(m, bc, hv, hw, aK)
	a = m.M
	if aJ == 0 {
		goto E
	}
	hz = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < hz {
		goto E
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = hA
	if hA != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
E:
	hB = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < hB {
		goto aG
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = hC
	if hC != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aG:
	hD = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < hD {
		goto aH
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = hE
	if hE != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aH:
	if hy == 0 {
		goto aA
	}
	d = hy
	goto ay
cs:
	hi = m.Env.PyErr_Occurred(m)
	a = m.M
	if hi == 0 {
		goto aI
	}
	os = m.G17
	ot = *(*int32)(unsafe.Add(a, uint32(os)))
	ou = m.Env.PyErr_GivenExceptionMatches(m, hi, ot)
	a = m.M
	if ou != 0 {
		goto cM
	}
	j = c
	k = 679
	goto a
aI:
	hj = Fn2463(m, de)
	a = m.M
	if hj != 0 {
		L = hj
		goto aw
	}
	j = c
	k = 679
	goto a
cM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aI
cG:
	hl = m.Env.PyErr_Occurred(m)
	a = m.M
	if hl == 0 {
		goto aJ
	}
	ov = m.G17
	ow = *(*int32)(unsafe.Add(a, uint32(ov)))
	ox = m.Env.PyErr_GivenExceptionMatches(m, hl, ow)
	a = m.M
	if ox != 0 {
		goto cN
	}
	j = c
	k = 679
	goto a
aJ:
	hm = Fn2463(m, de)
	a = m.M
	if hm != 0 {
		J = hm
		goto aE
	}
	j = c
	k = 679
	goto a
cN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aJ
cH:
	oB = m.Env.PyObject_GetAttr(m, J, hn)
	a = m.M
	K = oB
	goto cI
cJ:
	e3 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	e4 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	hr = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < hr {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(e4))) = hr + 1
cO:
	hs = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < hs {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(e3))) = hs + 1
cP:
	ht = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ht {
		goto aK
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = hu
	if hu != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aK:
	hv = b
	bc = e3
	hw = 1
	aJ = e4
	goto cK
ct:
	oJ = m.Env.PyObject_GetAttr(m, L, hF)
	a = m.M
	N = oJ
	goto cu
cD:
	e5 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	e6 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	hK = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < hK {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(e6))) = hK + 1
cQ:
	hL = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < hL {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(e5))) = hL + 1
cR:
	hM = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hM {
		goto aL
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = hN
	if hN != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aL:
	hO = b
	aL = e6
	hP = 1
	bd = e5
	goto cE
aM:
	s = m.Env.PyDict_New(m)
	a = m.M
	if s != 0 {
		goto cS
	}
	fd = 0
	dv = fd
	dw = 683
	dx = fd
	dy = e
	dz = fd
	goto j
cy:
	if w == 0 {
		goto cT
	}
	ik = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ik {
		Q = w
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ik + 1
	Q = w
aN:
	o4 = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[51])))
	o5 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	io = *(*int32)(unsafe.Add(a, uint32(o5)+72))
	if io == 0 {
		goto cU
	}
	o6 = m.T0[io].(func(*base.Module, int32, int32) int32)(m, Q, in)
	a = m.M
	R = o6
cV:
	if R != 0 {
		goto cW
	}
	dg = 0
	lJ = Q
	lK = 681
	lL = dg
	lM = d
	lN = dg
	lO = dg
	lP = dg
	goto bX
cz:
	h1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h1 == 0 {
		goto cX
	}
	oS = m.G17
	oT = *(*int32)(unsafe.Add(a, uint32(oS)))
	oU = m.Env.PyErr_GivenExceptionMatches(m, h1, oT)
	a = m.M
	if oU == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cX:
	h2 = Fn2463(m, df)
	a = m.M
	if h2 == 0 {
		goto c
	}
	O = h2
	goto az
cA:
	oY = m.Env.PyObject_GetAttr(m, O, h3)
	a = m.M
	P = oY
	goto cB
cC:
	h5 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < h5 {
		goto aO
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = h6
	if h6 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aO:
	oZ = *(*int32)(unsafe.Add(a, uint32(P)+4))
	o0 = m.G22
	if oZ == o0 {
		goto cY
	}
	bQ = P
	be = 0
	ib = b + 4
	ic = -2147483648
cZ:
	id = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = id
	*(*int32)(unsafe.Add(a, uint32(b))) = be
	ie = Fn2447(m, bQ, ib, ic)
	a = m.M
	if be == id {
		goto F
	}
	ig = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ig {
		goto F
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = ih
	if ih != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
F:
	ii = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < ii {
		goto aP
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ij
	if ij != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
aP:
	if ie == 0 {
		goto c
	}
	e = ie
	goto aM
cY:
	e9 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	fa = *(*int32)(unsafe.Add(a, uint32(P)+12))
	h7 = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < h7 {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(fa))) = h7 + 1
c0:
	h8 = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < h8 {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(e9))) = h8 + 1
c1:
	h9 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < h9 {
		goto aQ
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ia
	if ia != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aQ:
	bQ = e9
	be = fa
	ib = b
	ic = 1
	goto cZ
cT:
	il = m.Env.PyErr_Occurred(m)
	a = m.M
	if il == 0 {
		goto c2
	}
	o1 = m.G17
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)))
	o3 = m.Env.PyErr_GivenExceptionMatches(m, il, o2)
	a = m.M
	if o3 == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c2:
	im = Fn2463(m, df)
	a = m.M
	if im == 0 {
		goto c
	}
	Q = im
	goto aN
cU:
	o7 = m.Env.PyObject_GetAttr(m, Q, in)
	a = m.M
	R = o7
	goto cV
cW:
	ip = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ip {
		goto aR
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = iq
	if iq != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aR:
	o8 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	o9 = m.G22
	if o8 == o9 {
		goto c3
	}
	bR = R
	bf = 0
	iv = b + 4
	iw = -2147483648
c4:
	ix = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ix
	*(*int32)(unsafe.Add(a, uint32(b))) = bf
	iy = Fn2447(m, bR, iv, iw)
	a = m.M
	if bf == ix {
		goto G
	}
	iz = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < iz {
		goto G
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = iA
	if iA != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
G:
	iB = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < iB {
		goto aS
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = iC
	if iC != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
aS:
	if iy == 0 {
		goto c
	}
	e = iy
	goto aM
c3:
	fb = *(*int32)(unsafe.Add(a, uint32(R)+8))
	fc = *(*int32)(unsafe.Add(a, uint32(R)+12))
	ir = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < ir {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(fc))) = ir + 1
c5:
	is = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < is {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(fb))) = is + 1
c6:
	it = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < it {
		goto aT
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = iu
	if iu != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aT:
	bR = fb
	bf = fc
	iv = b
	iw = 1
	goto c4
cS:
	fe = 683
	iD = m.G1
	pa = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[63])))
	pb = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[64])))
	pc = m.Env.PyDict_SetItem(m, s, pa, pb)
	a = m.M
	if pc < 0 {
		bo = s
		bp = fe
		bq = e
		br = d
		goto k
	}
	iE = m.G1
	pd = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[33])))
	pe = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[65])))
	pf = m.Env.PyDict_SetItem(m, s, pd, pe)
	a = m.M
	if pf < 0 {
		bo = s
		bp = fe
		bq = e
		br = d
		goto k
	}
	bS = m.G1
	iF = 0
	pg = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[66])))
	ph = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[27])))
	pi = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[7])))
	pj = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[67])))
	f = Fn2448(m, bS+682304, iF, pg, c, ph, pi, pj)
	a = m.M
	if f == iF {
		bo = s
		bp = fe
		bq = e
		br = d
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = s
	bT = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bT {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bT + 1
	if bT == 1073741823 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bT
	if bT != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
H:
	o = m.Env.PyDict_New(m)
	a = m.M
	if o == 0 {
		iG = 0
		dv = iG
		dw = 700
		dx = f
		dy = e
		dz = iG
		goto j
	}
	iH = 0
	dh = 700
	iI = m.G1
	pk = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[68])))
	pl = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[69])))
	pm = m.Env.PyDict_SetItem(m, o, pk, pl)
	a = m.M
	if pm < iH {
		dP = o
		dQ = dh
		dR = e
		dS = d
		dT = iH
		dU = f
		goto l
	}
	iJ = 0
	iK = m.G1
	pn = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[70])))
	po = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[71])))
	pp = m.Env.PyDict_SetItem(m, o, pn, po)
	a = m.M
	if pp < iJ {
		dP = o
		dQ = dh
		dR = e
		dS = d
		dT = iJ
		dU = f
		goto l
	}
	iL = 0
	iM = m.G1
	pq = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[33])))
	pr = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[72])))
	ps = m.Env.PyDict_SetItem(m, o, pq, pr)
	a = m.M
	if ps < iL {
		dP = o
		dQ = dh
		dR = e
		dS = d
		dT = iL
		dU = f
		goto l
	}
	iN = 0
	bU = m.G1
	pt = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[73])))
	pu = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[27])))
	pv = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[7])))
	pw = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[74])))
	g = Fn2448(m, bU+682320, iN, pt, c, pu, pv, pw)
	a = m.M
	if g == 0 {
		mi = o
		mj = dh
		mk = e
		ml = d
		mm = iN
		mn = 0
		mo = f
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(g)+76)) = o
	bV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bV {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bV + 1
	if bV == 1073741823 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bV
	if bV != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
I:
	iO = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[7])))
	ff = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[15])))
	py = *(*int32)(unsafe.Add(a, uint32(ff)+12))
	bW = m.Env.X_PyDict_GetItem_KnownHash(m, px, ff, py)
	a = m.M
	if bW == 0 {
		goto c7
	}
	iP = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < iP {
		S = bW
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = iP + 1
	S = bW
aU:
	pC = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[75])))
	pD = *(*int32)(unsafe.Add(a, uint32(S)+4))
	iT = *(*int32)(unsafe.Add(a, uint32(pD)+72))
	if iT == 0 {
		goto c8
	}
	pE = m.T0[iT].(func(*base.Module, int32, int32) int32)(m, S, iS)
	a = m.M
	q = pE
c9:
	if q != 0 {
		goto da
	}
	aN = 0
	au = S
	av = aN
	aw = 709
	ax = aN
	ay = e
	az = d
	aA = aN
	aB = aN
	aC = aN
	aD = g
	aE = f
	aF = aN
	aG = aN
	goto e
c7:
	iQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if iQ == 0 {
		goto db
	}
	pz = m.G17
	pA = *(*int32)(unsafe.Add(a, uint32(pz)))
	pB = m.Env.PyErr_GivenExceptionMatches(m, iQ, pA)
	a = m.M
	if pB == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
db:
	iR = Fn2463(m, ff)
	a = m.M
	if iR == 0 {
		goto ab
	}
	S = iR
	goto aU
c8:
	pF = m.Env.PyObject_GetAttr(m, S, iS)
	a = m.M
	q = pF
	goto c9
da:
	iU = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < iU {
		goto aV
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = iV
	if iV != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aV:
	iW = m.G1
	pG = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[7])))
	fg = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[15])))
	pH = *(*int32)(unsafe.Add(a, uint32(fg)+12))
	bX = m.Env.X_PyDict_GetItem_KnownHash(m, pG, fg, pH)
	a = m.M
	if bX == 0 {
		goto dc
	}
	iX = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < iX {
		T = bX
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = iX + 1
	T = bX
aW:
	pL = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[46])))
	pM = *(*int32)(unsafe.Add(a, uint32(T)+4))
	i1 = *(*int32)(unsafe.Add(a, uint32(pM)+72))
	if i1 == 0 {
		goto dd
	}
	pN = m.T0[i1].(func(*base.Module, int32, int32) int32)(m, T, i0)
	a = m.M
	U = pN
de:
	i2 = 710
	if U != 0 {
		goto df
	}
	lB = i2
	lC = 0
	lD = T
	goto ac
dc:
	iY = m.Env.PyErr_Occurred(m)
	a = m.M
	if iY == 0 {
		goto dg
	}
	pI = m.G17
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)))
	pK = m.Env.PyErr_GivenExceptionMatches(m, iY, pJ)
	a = m.M
	if pK == 0 {
		goto ae
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dg:
	iZ = Fn2463(m, fg)
	a = m.M
	if iZ == 0 {
		goto ae
	}
	T = iZ
	goto aW
dd:
	pO = m.Env.PyObject_GetAttr(m, T, i0)
	a = m.M
	U = pO
	goto de
df:
	i3 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < i3 {
		goto aX
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = i4
	if i4 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aX:
	pP = *(*int32)(unsafe.Add(a, uint32(U)+4))
	pQ = m.G22
	if pP == pQ {
		goto dh
	}
	bY = U
	i9 = b + 4
	bg = 0
	ja = -2147483646
di:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = bg
	aa = Fn2447(m, bY, i9, ja)
	a = m.M
	if bg == 0 {
		goto J
	}
	jb = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < jb {
		goto J
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = jc
	if jc != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
J:
	jd = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < jd {
		goto aY
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = je
	if je != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
aY:
	if aa == 0 {
		lz = i2
		goto ad
	}
	fj = 0
	jf = 711
	pR = m.G1
	pS = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[15])))
	ab = Fn2441(m, pS)
	a = m.M
	if ab == fj {
		ly = fj
		goto af
	}
	pT = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[44])))
	pU = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	jh = *(*int32)(unsafe.Add(a, uint32(pU)+72))
	if jh == 0 {
		goto dj
	}
	pV = m.T0[jh].(func(*base.Module, int32, int32) int32)(m, ab, jg)
	a = m.M
	V = pV
dk:
	if V != 0 {
		goto dl
	}
	di = 0
	au = aa
	av = fj
	aw = jf
	ax = q
	ay = e
	az = d
	aA = di
	aB = di
	aC = di
	aD = g
	aE = f
	aF = di
	aG = ab
	goto e
dh:
	fh = *(*int32)(unsafe.Add(a, uint32(U)+8))
	fi = *(*int32)(unsafe.Add(a, uint32(U)+12))
	i5 = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < i5 {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(fi))) = i5 + 1
dm:
	i6 = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < i6 {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(fh))) = i6 + 1
dn:
	i7 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < i7 {
		goto aZ
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = i8
	if i8 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aZ:
	bY = fh
	i9 = b
	bg = fi
	ja = 3
	goto di
dj:
	pW = m.Env.PyObject_GetAttr(m, ab, jg)
	a = m.M
	V = pW
	goto dk
dl:
	ji = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ji {
		goto a0
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = jj
	if jj != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
a0:
	pX = *(*int32)(unsafe.Add(a, uint32(V)+4))
	pY = m.G22
	if pX == pY {
		goto do
	}
	bZ = V
	fm = 0
	jo = b + 4
	jp = -2147483647
dp:
	*(*int32)(unsafe.Add(a, uint32(b))) = fm
	pZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = pZ
	bh = Fn2447(m, bZ, jo, jp)
	a = m.M
	Fn2410(m, fm)
	a = m.M
	jq = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < jq {
		goto a1
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = jr
	if jr != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
a1:
	if bh != 0 {
		goto dq
	}
	ly = 0
	goto af
do:
	fk = *(*int32)(unsafe.Add(a, uint32(V)+8))
	fl = *(*int32)(unsafe.Add(a, uint32(V)+12))
	jk = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < jk {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(fl))) = jk + 1
dr:
	jl = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < jl {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(fk))) = jl + 1
ds:
	jm = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < jm {
		goto a2
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = jn
	if jn != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
a2:
	bZ = fk
	fm = fl
	jo = b
	jp = 2
	goto dp
dq:
	p0 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	p1 = m.G22
	if p0 == p1 {
		goto dt
	}
	dj = 0
	jw = b + 4
	bi = q
	jx = -2147483648
du:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(b))) = dj
	p2 = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(p2)+uint32(_consts[76])))
	if aO == 0 {
		jH = dj
		jI = aa
		jJ = bi
		jK = bh
		goto dv
	}
	jy = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < jy {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = jy + 1
dw:
	h = m.Env.PyObject_Vectorcall(m, bi, jw, jx, aO)
	a = m.M
	Fn2410(m, dj)
	a = m.M
	jz = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < jz {
		goto a3
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = jA
	if jA != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
a3:
	jB = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < jB {
		goto a4
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = jC
	if jC != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
a4:
	jD = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < jD {
		goto a5
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = jE
	if jE != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
a5:
	jF = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < jF {
		goto a6
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = jG
	if jG != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
a6:
	if h != 0 {
		goto dx
	}
	dk = 0
	jH = dk
	jI = dk
	jJ = dk
	jK = dk
dv:
	fp = 0
	dA = jH
	dB = jI
	dC = fp
	dD = 709
	dE = jJ
	dF = e
	dG = d
	dH = fp
	dI = jK
	dJ = fp
	dK = g
	dL = f
	goto A
dt:
	fn = *(*int32)(unsafe.Add(a, uint32(q)+8))
	fo = *(*int32)(unsafe.Add(a, uint32(q)+12))
	js = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < js {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(fo))) = js + 1
dy:
	jt = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < jt {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(fn))) = jt + 1
dz:
	ju = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ju {
		goto a7
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = jv
	if jv != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
a7:
	dj = fo
	jw = b
	bi = fn
	jx = 1
	goto du
dx:
	p3 = m.G1
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[15])))
	ac = Fn2441(m, p4)
	a = m.M
	if ac == 0 {
		lE = 714
		lF = h
		goto aa
	}
	p5 = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[77])))
	p6 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	jM = *(*int32)(unsafe.Add(a, uint32(p6)+72))
	if jM == 0 {
		goto dA
	}
	p7 = m.T0[jM].(func(*base.Module, int32, int32) int32)(m, ac, jL)
	a = m.M
	i = p7
dB:
	if i != 0 {
		goto dC
	}
	jN = 0
	eF = jN
	eG = 714
	eH = e
	eI = d
	eJ = ac
	eK = h
	eL = g
	eM = f
	eN = jN
	goto bI
dA:
	p8 = m.Env.PyObject_GetAttr(m, ac, jL)
	a = m.M
	i = p8
	goto dB
dC:
	jO = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < jO {
		goto a8
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = jP
	if jP != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
a8:
	p9 = m.G1
	qa = *(*int32)(unsafe.Add(a, uint32(p9)+uint32(_consts[15])))
	ad = Fn2441(m, qa)
	a = m.M
	if ad != 0 {
		goto dD
	}
	kD = 715
	kE = 0
dE:
	kF = 0
	ev = kF
	ew = kD
	ex = e
	ey = d
	ez = kE
	eA = i
	eB = h
	eC = g
	eD = f
	eE = kF
	goto bH
dF:
	qH = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(qH)+uint32(_consts[16])))
	qI = *(*int32)(unsafe.Add(a, uint32(af)+4))
	kH = *(*int32)(unsafe.Add(a, uint32(qI)+72))
	if kH == 0 {
		goto dG
	}
	qJ = m.T0[kH].(func(*base.Module, int32, int32) int32)(m, af, kG)
	a = m.M
	Y = qJ
dH:
	if Y != 0 {
		goto dI
	}
	kI = 0
	ek = kI
	el = 724
	em = e
	en = d
	eo = p
	ep = i
	eq = h
	er = g
	es = f
	et = kI
	eu = af
	goto bG
dD:
	qb = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[78])))
	qc = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	jR = *(*int32)(unsafe.Add(a, uint32(qc)+72))
	if jR == 0 {
		goto dJ
	}
	qd = m.T0[jR].(func(*base.Module, int32, int32) int32)(m, ad, jQ)
	a = m.M
	l = qd
dK:
	if l != 0 {
		goto dL
	}
	jS = 0
	j8 = ad
	j9 = jS
	ka = 715
	kb = jS
dM:
	mp = j8
	mq = j9
	mr = ka
	ms = 0
	mt = e
	mu = d
	mv = i
	mw = h
	mx = g
	my = f
	mz = kb
	goto bE
dJ:
	qe = m.Env.PyObject_GetAttr(m, ad, jQ)
	a = m.M
	l = qe
	goto dK
dN:
	kc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < kc {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = kc + 1
dO:
	kd = *(*int32)(unsafe.Add(a, uint32(X)+12))
	*(*int32)(unsafe.Add(a, uint32(kd)+4)) = fu
	*(*int32)(unsafe.Add(a, uint32(kd))) = h
	aP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fv = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	qn = m.G25
	if fv != qn {
		goto dP
	}
	ke = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ke {
		bj = aP
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = ke + 1
	qo = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b1 = qo
K:
	if b1 != 0 {
		bj = b1
		goto a9
	}
	b2 = 0
	ag = b2
	ah = l
	ai = X
	aj = 721
	ak = b2
	al = e
	am = d
	an = b2
	ao = i
	ap = h
	aq = g
	ar = f
	as = b2
	at = b2
	goto d
dL:
	jT = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < jT {
		goto ba
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = jU
	if jU != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ba:
	jV = 718
	fq = 0
	qf = m.G1
	qg = *(*int32)(unsafe.Add(a, uint32(qf)+uint32(_consts[15])))
	ae = Fn2441(m, qg)
	a = m.M
	if ae == fq {
		lw = fq
		goto ag
	}
	qh = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[46])))
	qi = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	jX = *(*int32)(unsafe.Add(a, uint32(qi)+72))
	if jX == 0 {
		goto dQ
	}
	qj = m.T0[jX].(func(*base.Module, int32, int32) int32)(m, ae, jW)
	a = m.M
	W = qj
dR:
	if W != 0 {
		goto dS
	}
	dl = 0
	ag = fq
	ah = l
	ai = dl
	aj = jV
	ak = dl
	al = e
	am = d
	an = dl
	ao = i
	ap = h
	aq = g
	ar = f
	as = ae
	at = dl
	goto d
dQ:
	qk = m.Env.PyObject_GetAttr(m, ae, jW)
	a = m.M
	W = qk
	goto dR
dS:
	jY = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < jY {
		goto bb
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = jZ
	if jZ != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bb:
	ql = *(*int32)(unsafe.Add(a, uint32(W)+4))
	qm = m.G22
	if ql == qm {
		goto dT
	}
	j4 = b + 4
	ft = 0
	b0 = W
	j5 = -2147483646
dU:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = ft
	fu = Fn2447(m, b0, j4, j5)
	a = m.M
	Fn2410(m, ft)
	a = m.M
	j6 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < j6 {
		goto bc
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = j7
	if j7 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
bc:
	dm = 0
	if fu == dm {
		lw = dm
		goto ag
	}
	X = m.Env.PyList_New(m, int32(2))
	a = m.M
	if X != 0 {
		goto dN
	}
	j8 = fu
	j9 = dm
	ka = 716
	kb = l
	goto dM
dT:
	fr = *(*int32)(unsafe.Add(a, uint32(W)+8))
	fs = *(*int32)(unsafe.Add(a, uint32(W)+12))
	j0 = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < j0 {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(fs))) = j0 + 1
dV:
	j1 = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < j1 {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(fr))) = j1 + 1
dW:
	j2 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < j2 {
		goto bd
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = j3
	if j3 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bd:
	j4 = b
	ft = fs
	b0 = fr
	j5 = 3
	goto dU
a9:
	qA = m.G1
	qB = *(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[79])))
	bk = m.Env.PyUnicode_Concat(m, qB, bj)
	a = m.M
	if bk != 0 {
		goto dX
	}
	kf = 0
	bt = bj
	dW = dm
	dX = X
	dY = 721
	dZ = kf
	d0 = e
	d1 = d
	d2 = kf
	d3 = i
	d4 = h
	d5 = g
	d6 = f
	d7 = l
	goto m
dP:
	qp = m.G24
	if fv == qp {
		qq = m.G24
		qr = *(*int32)(unsafe.Add(a, uint32(qq)+44))
		qs = m.T0[qr].(func(*base.Module, int32) int32)(m, aP)
		a = m.M
		b1 = qs
		goto K
	}
	qt = m.G23
	if fv == qt {
		qu = m.G23
		qv = *(*int32)(unsafe.Add(a, uint32(qu)+44))
		qw = m.T0[qv].(func(*base.Module, int32) int32)(m, aP)
		a = m.M
		b1 = qw
		goto K
	}
	qx = m.G1
	qy = *(*int32)(unsafe.Add(a, uint32(qx)+uint32(_consts[80])))
	qz = m.Env.PyObject_Format(m, aP, qy)
	a = m.M
	b1 = qz
	goto K
dX:
	kg = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < kg {
		goto be
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = kh
	if kh != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
be:
	qC = *(*int32)(unsafe.Add(a, uint32(l)+4))
	qD = m.G22
	if qC == qD {
		goto dY
	}
	dn = 0
	bl = l
	km = -2147483647
	kn = b | 4
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(b))) = dn
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bk
	ko = m.G1
	qE = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = qE
	aQ = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[82])))
	if aQ == 0 {
		ky = dn
		kz = bl
		kA = X
		kB = bk
		goto d0
	}
	kp = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < kp {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = kp + 1
d1:
	p = m.Env.PyObject_Vectorcall(m, bl, kn, km, aQ)
	a = m.M
	Fn2410(m, dn)
	a = m.M
	kq = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < kq {
		goto bf
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = kr
	if kr != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bf:
	ks = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ks {
		goto bg
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = kt
	if kt != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bg:
	ku = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ku {
		goto bh
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = kv
	if kv != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bh:
	kw = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < kw {
		goto bi
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = kx
	if kx != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bi:
	if p != 0 {
		goto d2
	}
	do = 0
	ky = do
	kz = do
	kA = do
	kB = do
d0:
	kC = 0
	b7 = ky
	b8 = kz
	b9 = kA
	ca = 715
	cb = kC
	cc = e
	cd = d
	ce = kC
	cf = i
	cg = h
	ch = g
	ci = f
	cj = kB
	goto n
dY:
	fw = *(*int32)(unsafe.Add(a, uint32(l)+8))
	fx = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ki = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < ki {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(fx))) = ki + 1
d3:
	kj = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < kj {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(fw))) = kj + 1
d4:
	kk = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < kk {
		goto bj
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = kl
	if kl != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bj:
	dn = fx
	bl = fw
	km = 2
	kn = b
	goto dZ
d2:
	qF = m.G1
	qG = *(*int32)(unsafe.Add(a, uint32(qF)+uint32(_consts[15])))
	af = Fn2441(m, qG)
	a = m.M
	if af != 0 {
		goto dF
	}
	kD = 724
	kE = p
	goto dE
dG:
	qK = m.Env.PyObject_GetAttr(m, af, kG)
	a = m.M
	Y = qK
	goto dH
dI:
	kJ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < kJ {
		goto bk
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = kK
	if kK != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bk:
	qL = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	qM = m.G22
	if qL == qM {
		goto d5
	}
	dp = 0
	kP = b | 4
	bm = Y
	kQ = -2147483647
d6:
	qN = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = qN
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(b))) = dp
	kR = m.G1
	qO = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = qO
	aR = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[84])))
	if aR == 0 {
		kY = dp
		kZ = bm
		goto d7
	}
	kS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < kS {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = kS + 1
d8:
	y = m.Env.PyObject_Vectorcall(m, bm, kP, kQ, aR)
	a = m.M
	Fn2410(m, dp)
	a = m.M
	kT = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < kT {
		goto bl
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = kU
	if kU != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bl:
	kV = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < kV {
		goto bm
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = kW
	if kW != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
bm:
	if y != 0 {
		goto d9
	}
	kX = 0
	kY = kX
	kZ = kX
d7:
	k0 = 0
	dA = kY
	dB = k0
	dC = kZ
	dD = 724
	dE = k0
	dF = e
	dG = d
	dH = p
	dI = i
	dJ = h
	dK = g
	dL = f
	goto A
d5:
	fy = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	fz = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	kL = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < kL {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(fz))) = kL + 1
ea:
	kM = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < kM {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(fy))) = kM + 1
eb:
	kN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < kN {
		goto bn
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = kO
	if kO != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bn:
	dp = fz
	kP = b
	bm = fy
	kQ = 2
	goto d6
d9:
	fA = 725
	z = m.Env.PyDict_New(m)
	a = m.M
	if z == 0 {
		fB = 0
		l3 = fB
		l4 = y
		l5 = fA
		l6 = fB
		l7 = e
		l8 = d
		l9 = p
		ma = i
		mb = h
		mc = g
		md = f
		me = fB
		goto bZ
	}
	dq = 0
	b3 = m.G1
	qP = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[85])))
	qQ = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[27])))
	qR = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[7])))
	qS = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[86])))
	fC = Fn2448(m, b3+682336, dq, qP, dq, qQ, qR, qS)
	a = m.M
	if fC == 0 {
		fD = 0
		ag = dq
		ah = y
		ai = z
		aj = fA
		ak = fD
		al = e
		am = d
		an = p
		ao = i
		ap = h
		aq = g
		ar = f
		as = fD
		at = fD
		goto d
	}
	aS = m.Env.PyList_New(m, int32(1))
	a = m.M
	if aS == 0 {
		k1 = 0
		ag = dq
		ah = y
		ai = z
		aj = fA
		ak = k1
		al = e
		am = d
		an = p
		ao = i
		ap = h
		aq = g
		ar = f
		as = k1
		at = fC
		goto d
	}
	qT = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	*(*int32)(unsafe.Add(a, uint32(qT))) = fC
	k2 = 0
	qU = m.G1
	qV = *(*int32)(unsafe.Add(a, uint32(qU)+uint32(_consts[38])))
	qW = m.Env.PyDict_SetItem(m, z, qV, aS)
	a = m.M
	if !(k2 <= qW) {
		bt = aS
		dW = k2
		dX = z
		dY = 725
		dZ = 0
		d0 = e
		d1 = d
		d2 = p
		d3 = i
		d4 = h
		d5 = g
		d6 = f
		d7 = y
		goto m
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < k3 {
		goto bo
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = k4
	if k4 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bo:
	qX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	qY = m.G22
	if qX == qY {
		goto ec
	}
	k9 = b | 4
	la = -2147483648
	dr = 0
	bn = i
ed:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(b))) = dr
	qZ = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[87])))
	if aT == 0 {
		lm = y
		ln = z
		lo = dr
		lp = p
		lq = bn
		goto ee
	}
	lb = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < lb {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = lb + 1
ef:
	ds = m.Env.PyObject_Vectorcall(m, bn, k9, la, aT)
	a = m.M
	Fn2410(m, dr)
	a = m.M
	lc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < lc {
		goto bp
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ld
	if ld != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bp:
	le = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < le {
		goto bq
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = lf
	if lf != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bq:
	lg = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < lg {
		goto br
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = lh
	if lh != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
br:
	li = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < li {
		goto bs
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = lj
	if lj != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bs:
	lk = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < lk {
		goto bt
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = ll
	if ll != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bt:
	if ds != 0 {
		goto eg
	}
	b4 = 0
	lm = b4
	ln = b4
	lo = b4
	lp = b4
	lq = b4
ee:
	lr = 0
	b7 = lr
	b8 = lm
	b9 = ln
	ca = 714
	cb = lo
	cc = e
	cd = d
	ce = lp
	cf = lq
	cg = h
	ch = g
	ci = f
	cj = lr
	goto n
ec:
	fE = *(*int32)(unsafe.Add(a, uint32(i)+8))
	fF = *(*int32)(unsafe.Add(a, uint32(i)+12))
	k5 = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < k5 {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(fF))) = k5 + 1
eh:
	k6 = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < k6 {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(fE))) = k6 + 1
ei:
	k7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < k7 {
		goto bu
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = k8
	if k8 != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bu:
	k9 = b
	la = 1
	dr = fF
	bn = fE
	goto ed
eg:
	ls = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < ls {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = ls + 1
	goto ah
b0:
	lv = lt + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = lv
	bs = 0
	if lv != 0 {
		c0 = bs
		c1 = bs
		eO = bp
		c2 = bq
		c3 = br
		c4 = bs
		goto u
	}
	mT = bo
	mU = bp
	mV = bq
	mW = br
	mX = bs
	mY = bs
	mZ = bs
	goto bJ
bK:
	nb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < nb {
		bH = A
		aH = c
		goto f
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = nc
	if nc != 0 {
		bH = A
		aH = c
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	bH = A
	aH = c
	goto f
}
func Fn5872(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dV, jk, b, dW, bT, dX, cM, dY, cN, dZ, cO, d0, jl, jm, cP, d1 int32
	var cQ, d2, cR, d3, bU, jn, jo, jp, jq, jr, d4, d5, cS, cT, js, cU int32
	var cV, aJ, aK, jt, ju, jv, jw, d6, q, jx, l, cW, jy, d7, jz, d8 int32
	var jA, jB, p, d9, ea, eb, jC, jD, jE, jF, ec, ed, bd, ee, al, ef int32
	var jG, eg, jH, eh, jI, jJ, C, cX, be, cY, bf, e, ei, jK, jL, bg int32
	var bh, ej, ek, cZ, c0, el, em, U, bV, am, bW, d, en, eo, ep, eq int32
	var er, jM, es, jN, et, jO, jP, an, eu, ev, ew, ex, bX, ey, ez, jQ int32
	var jR, c, eA, eB, jS, eC, jT, c1, jU, bi, eD, eE, jV, jW, jX, jY int32
	var jZ, eF, v, j0, eG, j1, eH, j2, j3, aL, j4, eI, j5, j6, c2, c3 int32
	var eJ, eK, eL, eM, bj, eN, aM, eO, aN, eP, eQ, eR, eS, eT, eU, j7 int32
	var j8, j9, ka, kb, eV, eW, kc, kd, ke, eX, kf, eY, kg, kh, aO, ki int32
	var kj, eZ, e0, kk, e1, kl, c4, km, bk, e2, e3, kn, ko, kp, e4, kq int32
	var c5, kr, bl, e5, e6, ks, kt, ku, c6, V, kv, kw, kx, ky, kz, kA int32
	var kB, e7, kC, e8, w, kD, e9, kE, fa, kF, kG, x, bY, bZ, kH, kI int32
	var kJ, kK, kL, kM, kN, kO, kP, kQ, kR, kS, kT, kU, kV, fb, fc, kW int32
	var kX, b0, c7, fd, fe, ff, fg, bm, fh, aP, fi, aQ, fj, fk, fl, fm int32
	var fn, fo, fp, kY, kZ, k0, fq, fr, D, k1, fs, k2, ft, k3, k4, E int32
	var fu, fv, k5, k6, c8, c9, fw, fx, fy, fz, bn, aR, fA, fB, k7, k8 int32
	var k9, la, b1, fC, fD, fE, fF, fG, fH, fI, lb, da, lc, bo, fJ, fK int32
	var ld, le, lf, fL, n, b2, fM, o, fN, lg, fO, lh, li, lj, lk, db int32
	var ll, lm, fP, fQ, ln, dc, ao, fR, lo, fS, fT, fU, lp, lq, dd, de int32
	var fV, fW, lr, aS, W, fX, F, fY, fZ, ap, aT, f0, ls, lt, G, f1 int32
	var f2, f3, lu, lv, f4, f5, f6, b3, lw, f7, df, dg, b4, H, aq, ar int32
	var lx, ly, f8, lz, dh, f9, di, ga, dj, gb, b5, dk, gc, lA, lB, lC int32
	var gd, ge, lD, as, gf, gg, gh, lE, dl, gi, lF, lG, lH, gj, gk, lI int32
	var gl, lJ, gm, lK, lL, at, gn, gp, dm, gq, gr, gs, gt, lM, lN, dn int32
	var do, gu, gv, gw, gx, bp, dp, gy, gz, aU, dq, gA, gB, gC, gD, lO int32
	var lP, lQ, gE, gF, gG, lR, lS, lT, gH, lU, gI, lV, lW, aV, lX, lY int32
	var gJ, gK, gL, gM, lZ, dr, l4, bq, gN, gO, l5, l6, l7, gP, l8, gQ int32
	var l9, gR, ma, mb, aW, mc, md, gS, gT, me, mf, X, mg, gU, mh, gV int32
	var mi, mj, y, gW, gX, mk, ml, b6, ds, gY, gZ, g0, g1, br, g2, dt int32
	var g3, mm, mn, mo, mp, b7, g4, g5, g6, g7, g8, mq, mr, z, bs, s int32
	var g9, ms, ha, mt, hb, mu, mv, Y, hc, hd, mw, he, mx, my, mz, mA int32
	var hf, mB, mC, t, du, dv, dw, hg, hh, au, I, Z, hi, mD, mE, mF int32
	var r, hj, hk, hl, mG, mH, hm, hn, ho, b8, mI, hp, hq, hr, bt, hs int32
	var ht, mJ, mK, mL, b9, dx, hu, hv, hw, hx, hy, dy, bu, hz, aX, hA int32
	var hB, hC, hD, mM, mN, mO, hE, hF, dz, dA, ca, J, av, K, mP, mQ int32
	var hG, mR, dB, hH, dC, hI, dD, hJ, dE, hK, hL, mS, mT, mU, hM, hN int32
	var aw, hO, hP, hQ, mV, dF, hR, mW, mX, mY, ax, ay, az, aA, u, mZ int32
	var hS, m0, hT, m1, m2, k, hU, hV, m3, cb, m4, m5, m6, hW, m7, hX int32
	var hY, m8, m9, na, nb, hZ, h0, nc, h1, h2, nd, h3, ne, h4, nf, h5 int32
	var ng, nh, ni, nj, nk, nl, nm, nn, no, np, dG, nq, h6, nr, h7, h8 int32
	var h9, ns, ia, ib, nt, nu, ic, nv, id, ie, nw, nx, ig, ny, ih, ii int32
	var nz, nA, ij, ik, nB, il, nC, im, nD, in, nE, nF, nG, nH, nI, nJ int32
	var nK, nL, nM, nN, A, dH, bv, nO, dI, dJ, cc, io, aa, nP, nQ, cd int32
	var dK, ip, iq, ir, is, it, iu, iv, bw, aY, ce, iw, ix, iy, iz, iA int32
	var iB, nR, nS, nT, iC, iD, iE, iF, dL, dM, dN, cf, cg, iG, iH, aB int32
	var bx, ch, iI, iJ, L, N, O, P, Q, R, S, T, aZ, a0, a1, a2 int32
	var a3, ci, cj, ck, cl, cm, cn, co, cp, iK, iL, a4, a5, a6, a7, a8 int32
	var a9, ba, ab, ac, ad, ae, af, ag, ah, ai, iM, iN, by, bz, bA, bB int32
	var bC, bD, bE, cq, cr, cs, ct, cu, cv, cw, iO, iP, bF, bG, bH, bI int32
	var bJ, bK, cx, cy, cz, cA, cB, cC, iQ, iR, bb, aj, bc, iS, iT, g int32
	var f, h, i, j, cD, iU, iV, aC, ak, aD, aE, aF, cE, iW, iX, iY int32
	var dO, dP, dQ, dR, dS, bL, bM, bN, bO, bP, iZ, i0, aG, aH, B, aI int32
	var i1, i2, i3, i4, cF, i5, i6, cG, i7, i8, cH, i9, ja, bQ, cI, nU int32
	var nV, nW, cJ, jb, jc, cK, jd, je, cL, jf, jg, jh, bR, bS int32
	var nX, nY int64
	var nZ, n0, ji, dT, n1, jj, dU, n2 float64
	_, _, _, _, _, _, _ = jp, kV, lj, mz, no, nM, nW
	dV = 0
	jk = m.G0
	b = jk - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 0
	dW = m.G1
	nX = *(*int64)(unsafe.Add(a, uint32(dW)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = nX
	nY = *(*int64)(unsafe.Add(a, uint32(dW)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = nY
	if l3 == dV {
		goto ad
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bT < 0 {
		goto p
	}
	if bT == 0 {
		goto ad
	}
	dX = l1 + l2<<2
	switch l2 {
	case 0:
		goto br
	case 1:
		goto ae
	case 2:
		goto af
	case 3:
		goto bs
	default:
	}
bt:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3
	bU = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bU + 89259
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bU + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bU + 21106
	jn = m.G13
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	jp = m.Env.PyErr_Format(m, jo, bU+104387, b+80)
	a = m.M
q:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if cK == 0 {
		goto D
	}
	jd = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < jd {
		goto D
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = je
	if je != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
D:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if cL == 0 {
		goto E
	}
	jf = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < jf {
		goto E
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = jg
	if jg != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
E:
	jh = m.G1
	Fn5516(m, jh+88470, 3102, jh+2659)
	a = m.M
	bR = 0
	bS = b
r:
	m.G0 = bS + 192
	return bR
p:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if cJ == 0 {
		goto q
	}
	jb = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < jb {
		goto q
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = jc
	if jc != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
	goto q
l:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 3
	cI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cI + 89259
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cI + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cI + 21106
	nU = m.G13
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	nW = m.Env.PyErr_Format(m, nV, cI+104387, b+112)
	a = m.M
	goto p
bu:
	bQ = aK + 2
	goto l
bv:
	bQ = aK + 3
	goto l
bw:
	bQ = l2 + cT
	goto l
s:
	q = *(*int32)(unsafe.Add(a, uint32(b)+168))
	jx = *(*int32)(unsafe.Add(a, uint32(b)+164))
	l = *(*int32)(unsafe.Add(a, uint32(b)+160))
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cW
	jy = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[90])))
	jz = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(jz)+72))
	if d8 == cW {
		goto bx
	}
	jA = m.T0[d8].(func(*base.Module, int32, int32) int32)(m, l, d7)
	a = m.M
	p = jA
by:
	d9 = 3105
	ea = 0
	if p != 0 {
		goto bz
	}
	eb = 0
	g = eb
	f = b
	h = eb
	i = ea
	j = d9
a:
	cD = *(*int32)(unsafe.Add(a, uint32(f)+176))
	if cD == 0 {
		aC = g
		ak = f
		aD = h
		aE = i
		aF = j
		goto e
	}
	iU = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < iU {
		aC = g
		ak = f
		aD = h
		aE = i
		aF = j
		goto e
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = iV
	if iV != 0 {
		aC = g
		ak = f
		aD = h
		aE = i
		aF = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
	aC = g
	ak = f
	aD = h
	aE = i
	aF = j
e:
	cE = *(*int32)(unsafe.Add(a, uint32(ak)+172))
	if cE == 0 {
		goto F
	}
	iW = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < iW {
		goto F
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = iX
	if iX != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
F:
	iY = m.G1
	Fn5516(m, iY+88470, aF, iY+2659)
	a = m.M
	dO = 0
	dP = aC
	dQ = ak
	dR = aD
	dS = aE
bA:
	if dS == 0 {
		aG = dO
		aH = dP
		B = dQ
		aI = dR
		goto G
	}
	bL = dO
	bM = dP
	bN = dQ
	bO = dR
	bP = dS
ag:
	iZ = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < iZ {
		aG = bL
		aH = bM
		B = bN
		aI = bO
		goto G
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = i0
	if i0 != 0 {
		aG = bL
		aH = bM
		B = bN
		aI = bO
		goto G
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	aG = bL
	aH = bM
	B = bN
	aI = bO
G:
	if aH == 0 {
		goto H
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < i1 {
		goto H
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = i2
	if i2 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
H:
	if aI == 0 {
		goto I
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < i3 {
		goto I
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = i4
	if i4 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
I:
	cF = *(*int32)(unsafe.Add(a, uint32(B)+160))
	if cF == 0 {
		goto J
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < i5 {
		goto J
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = i6
	if i6 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
J:
	cG = *(*int32)(unsafe.Add(a, uint32(B)+164))
	if cG == 0 {
		goto K
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < i7 {
		goto K
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = i8
	if i8 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
K:
	cH = *(*int32)(unsafe.Add(a, uint32(B)+168))
	if cH == 0 {
		bR = aG
		bS = B
		goto r
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < i9 {
		bR = aG
		bS = B
		goto r
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = ja
	if ja != 0 {
		bR = aG
		bS = B
		goto r
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
	bR = aG
	bS = B
	goto r
ah:
	d4 = 3
	d5 = l2 & d4
	if d5 == d4 {
		cV = l2
		goto bB
	}
	cS = b + 160 + l2<<2
	cT = 0
bC:
	js = *(*int32)(unsafe.Add(a, uint32(cS)))
	if js == 0 {
		goto bw
	}
	cU = cT + 1
	if d5^cU != 3 {
		cS = cS + 4
		cT = cU
		goto bC
	}
	cV = l2 + cU
bB:
	if uint32(l2) < 3 {
		goto s
	}
	aJ = b + 160 + cV<<2
	aK = cV
bD:
	jt = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if jt == 0 {
		bQ = aK
		goto l
	}
	ju = *(*int32)(unsafe.Add(a, uint32(aJ+4)))
	if ju != 0 {
		goto bE
	}
	bQ = aK + 1
	goto l
br:
	jq = m.G1
	jr = Fn5653(m, l3, dX, b+144, b+160, l2, bT, jq+89259)
	a = m.M
	if jr < 0 {
		goto p
	}
	goto ah
ad:
	if l2 != 3 {
		goto bt
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l1)))
	d1 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < d1 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = d1 + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < d2 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = d2 + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d3 = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < d3 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = d3 + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cR
	goto s
ae:
	cO = *(*int32)(unsafe.Add(a, uint32(l1)))
	d0 = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < d0 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = d0 + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cO
	jl = m.G1
	jm = Fn5653(m, l3, dX, b+144, b+160, l2, bT, jl+89259)
	a = m.M
	if jm < 0 {
		goto p
	}
	if 2 < uint32(l2) {
		goto s
	}
	goto ah
af:
	cN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < dZ {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = dZ + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cN
	goto ae
bs:
	cM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dY = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < dY {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = dY + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cM
	goto af
bE:
	jv = *(*int32)(unsafe.Add(a, uint32(aJ+8)))
	if jv == 0 {
		goto bu
	}
	jw = *(*int32)(unsafe.Add(a, uint32(aJ+12)))
	if jw == 0 {
		goto bv
	}
	d6 = aK + 4
	if d6 != 3 {
		aJ = aJ + 16
		aK = d6
		goto bD
	}
	goto s
bx:
	jB = m.Env.PyObject_GetAttr(m, l, d7)
	a = m.M
	p = jB
	goto by
bz:
	jC = m.G12
	if p == jC {
		goto ai
	}
	jD = m.G11
	if p == jD {
		goto ai
	}
	jE = m.G5
	if p != jE {
		goto bL
	}
ai:
	jF = m.G12
	ee = base.B2i32(p == jF)
bM:
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if ee != 0 {
		goto bN
	}
	if 1073741823 < al {
		goto aj
	}
	ef = al + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ef
	if ef != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aj:
	jG = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[90])))
	jH = *(*int32)(unsafe.Add(a, uint32(q)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(jH)+72))
	if eh == 0 {
		goto bO
	}
	jI = m.T0[eh].(func(*base.Module, int32, int32) int32)(m, q, eg)
	a = m.M
	C = jI
bP:
	cX = 0
	if C == cX {
		g = cX
		f = b
		h = cX
		i = ea
		j = d9
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < be {
		bf = C
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = be + 1
	if be == 1073741823 {
		bf = C
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = be
	if be == 0 {
		cY = C
		goto ak
	}
	e = C
al:
	ei = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ei {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ei + 1
bQ:
	jK = *(*int32)(unsafe.Add(a, uint32(q)+4))
	jL = m.G22
	if jK == jL {
		goto bR
	}
	U = 0
	bV = b + 148
	am = q
	bW = -2147483647
L:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = jx
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = U
	d = Fn5509(m, am, bV, bW)
	a = m.M
	if U == 0 {
		goto M
	}
	en = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < en {
		goto M
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eo
	if eo != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
M:
	ep = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ep {
		goto am
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eq
	if eq != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
am:
	er = 0
	if d != 0 {
		goto bS
	}
	g = 0
	f = b
	h = er
	i = e
	j = 3106
	goto a
f:
	iS = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < iS {
		goto an
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = iT
	if iT != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
an:
	g = d
	f = b
	h = bb
	i = e
	j = bc
	goto a
ao:
	iQ = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < iQ {
		g = cx
		f = cy
		h = cz
		i = cA
		j = cB
		goto a
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = iR
	if iR != 0 {
		g = cx
		f = cy
		h = cz
		i = cA
		j = cB
		goto a
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
	g = cx
	f = cy
	h = cz
	i = cA
	j = cB
	goto a
t:
	if bK == 0 {
		g = bF
		f = bG
		h = bH
		i = bI
		j = bJ
		goto a
	}
	cx = bF
	cy = bG
	cz = bH
	cA = bI
	cB = bJ
	cC = bK
	goto ao
ap:
	iO = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < iO {
		bF = cq
		bG = cr
		bH = cs
		bI = ct
		bJ = cv
		bK = cw
		goto t
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = iP
	if iP != 0 {
		bF = cq
		bG = cr
		bH = cs
		bI = ct
		bJ = cv
		bK = cw
		goto t
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
	bF = cq
	bG = cr
	bH = cs
	bI = ct
	bJ = cv
	bK = cw
	goto t
u:
	if bC == 0 {
		bF = by
		bG = bz
		bH = bA
		bI = bB
		bJ = bD
		bK = bE
		goto t
	}
	cq = by
	cr = bz
	cs = bA
	ct = bB
	cu = bC
	cv = bD
	cw = bE
	goto ap
g:
	iM = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < iM {
		by = ab
		bz = ac
		bA = ad
		bB = ae
		bC = af
		bD = ag
		bE = ah
		goto u
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = iN
	if iN != 0 {
		by = ab
		bz = ac
		bA = ad
		bB = ae
		bC = af
		bD = ag
		bE = ah
		goto u
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	by = ab
	bz = ac
	bA = ad
	bB = ae
	bC = af
	bD = ag
	bE = ah
	goto u
n:
	if ba == 0 {
		by = a4
		bz = b
		bA = a5
		bB = a6
		bC = a7
		bD = a8
		bE = a9
		goto u
	}
	ab = a4
	ac = b
	ad = a5
	ae = a6
	af = a7
	ag = a8
	ah = a9
	ai = ba
	goto g
aq:
	iK = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < iK {
		a4 = cj
		a5 = ck
		a6 = cl
		a7 = cm
		a8 = cn
		a9 = co
		ba = cp
		goto n
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = iL
	if iL != 0 {
		a4 = cj
		a5 = ck
		a6 = cl
		a7 = cm
		a8 = cn
		a9 = co
		ba = cp
		goto n
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
	a4 = cj
	a5 = ck
	a6 = cl
	a7 = cm
	a8 = cn
	a9 = co
	ba = cp
	goto n
h:
	ci = aZ
	cj = d
	ck = a0
	cl = e
	cm = a1
	cn = a2
	co = 0
	cp = a3
	goto aq
b:
	if L != 0 {
		ci = L
		cj = N
		ck = O
		cl = P
		cm = Q
		cn = R
		co = S
		cp = T
		goto aq
	}
	a4 = N
	a5 = O
	a6 = P
	a7 = Q
	a8 = R
	a9 = S
	ba = T
	goto n
bL:
	ec = 0
	ed = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if ec <= ed {
		ee = ed
		goto bM
	}
	bd = 0
	L = p
	N = bd
	O = bd
	P = bd
	Q = bd
	R = 3105
	S = ec
	T = bd
	goto b
m:
	e = bf
	goto al
ak:
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
	bf = cY
	goto m
bN:
	if 1073741823 < al {
		bf = p
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = al + 1
	if al == 1073741823 {
		bf = p
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = al
	if al != 0 {
		e = p
		goto al
	}
	cY = p
	goto ak
bO:
	jJ = m.Env.PyObject_GetAttr(m, q, eg)
	a = m.M
	C = jJ
	goto bP
bR:
	bg = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ej = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ej {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = ej + 1
bT:
	ek = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ek {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = ek + 1
bU:
	cZ = 2
	c0 = b + 144
	el = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < el {
		U = bh
		bV = c0
		am = bg
		bW = cZ
		goto L
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = em
	if em != 0 {
		U = bh
		bV = c0
		am = bg
		bW = cZ
		goto L
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	U = bh
	bV = c0
	am = bg
	bW = cZ
	goto L
bS:
	jM = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[90])))
	jN = *(*int32)(unsafe.Add(a, uint32(q)+4))
	et = *(*int32)(unsafe.Add(a, uint32(jN)+72))
	if et == 0 {
		goto bV
	}
	jO = m.T0[et].(func(*base.Module, int32, int32) int32)(m, q, es)
	a = m.M
	an = jO
bW:
	if an != 0 {
		goto bX
	}
	g = d
	f = b
	h = er
	i = e
	j = 3107
	goto a
bV:
	jP = m.Env.PyObject_GetAttr(m, q, es)
	a = m.M
	an = jP
	goto bW
bX:
	eu = 0
	ev = Fn5703(m, e, an)
	a = m.M
	if !(eu <= ev) {
		bb = eu
		aj = an
		bc = 3107
		goto f
	}
	ew = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ew {
		goto ar
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ex
	if ex != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ar:
	bX = *(*int32)(unsafe.Add(a, uint32(d)))
	if ev == 0 {
		goto bY
	}
	ey = 0
	if bX <= 1073741823 {
		goto bZ
	}
	bL = d
	bM = d
	bN = b
	bO = ey
	bP = e
	goto ag
bY:
	if 1073741823 < bX {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bX + 1
b0:
	ez = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = jQ
	jR = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d
	c = m.Env.PyObject_VectorcallMethod(m, jR, b+144, int32(-2147483646), int32(0))
	a = m.M
	eA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eA {
		goto as
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eB
	if eB != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
as:
	if c != 0 {
		goto b1
	}
	g = d
	f = b
	h = 0
	i = e
	j = 3109
	goto a
bZ:
	*(*int32)(unsafe.Add(a, uint32(d))) = bX + 1
	bL = d
	bM = d
	bN = b
	bO = ey
	bP = e
	goto ag
b1:
	jS = m.G5
	if c != jS {
		goto v
	}
	eC = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[93])))
	c1 = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[94])))
	jU = *(*int32)(unsafe.Add(a, uint32(c1)+12))
	bi = m.Env.X_PyDict_GetItem_KnownHash(m, jT, c1, jU)
	a = m.M
	if bi == 0 {
		goto b2
	}
	eD = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < eD {
		v = bi
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = eD + 1
	v = bi
at:
	j0 = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[91])))
	j1 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(j1)+72))
	if eH == 0 {
		goto b3
	}
	j2 = m.T0[eH].(func(*base.Module, int32, int32) int32)(m, l, eG)
	a = m.M
	aL = j2
b4:
	j4 = m.G5
	if aL != 0 {
		goto b5
	}
	eI = 0
	aZ = v
	a0 = j4
	a1 = eI
	a2 = 3111
	a3 = eI
	goto h
v:
	kc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kd = int32(*(*uint8)(unsafe.Add(a, uint32(kc)+87)))
	if kd&32 == 0 {
		goto i
	}
	ke = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[91])))
	kf = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(kf)+72))
	if eY == 0 {
		goto b6
	}
	kg = m.T0[eY].(func(*base.Module, int32, int32) int32)(m, l, eX)
	a = m.M
	aO = kg
b7:
	if aO != 0 {
		goto b8
	}
	g = d
	f = b
	h = c
	i = e
	j = 3113
	goto a
b2:
	eE = m.Env.PyErr_Occurred(m)
	a = m.M
	if eE == 0 {
		goto au
	}
	jV = m.G17
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	jX = m.G5
	jY = m.Env.PyErr_GivenExceptionMatches(m, eE, jW)
	a = m.M
	if jY != 0 {
		goto b9
	}
	g = d
	f = b
	h = jX
	i = e
	j = 3111
	goto a
au:
	jZ = m.G5
	eF = Fn5519(m, c1)
	a = m.M
	if eF != 0 {
		v = eF
		goto at
	}
	g = d
	f = b
	h = jZ
	i = e
	j = 3111
	goto a
b9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto au
b3:
	j3 = m.Env.PyObject_GetAttr(m, l, eG)
	a = m.M
	aL = j3
	goto b4
b5:
	j5 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	j6 = m.G22
	if j5 == j6 {
		goto ca
	}
	bj = v
	eN = b + 148
	aM = 0
	eO = -2147483647
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aM
	aN = Fn5509(m, bj, eN, eO)
	a = m.M
	if aM == 0 {
		goto N
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eP {
		goto N
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eQ
	if eQ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
N:
	eR = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eR {
		goto av
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eS
	if eS != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
av:
	eT = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < eT {
		goto aw
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = eU
	if eU != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aw:
	j7 = m.G5
	if aN != 0 {
		goto cc
	}
	g = d
	f = b
	h = j7
	i = e
	j = 3111
	goto a
ca:
	c2 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	eJ = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < eJ {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = eJ + 1
cd:
	eK = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < eK {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = eK + 1
ce:
	eL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eL {
		goto ax
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eM
	if eM != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ax:
	bj = c2
	eN = b + 144
	aM = c3
	eO = 2
	goto cb
cc:
	j8 = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[91])))
	ka = m.Env.PyObject_SetItem(m, d, j9, aN)
	a = m.M
	kb = m.G5
	if !(0 <= ka) {
		bb = kb
		aj = aN
		bc = 3111
		goto f
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eV {
		goto v
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eW
	if eW != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	goto v
w:
	bx = 0
	ch = 3121
	if aB == bx {
		L = n
		N = d
		O = c
		P = e
		Q = o
		R = ch
		S = F
		T = bx
		goto b
	}
	iI = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < iI {
		L = n
		N = d
		O = c
		P = e
		Q = o
		R = ch
		S = F
		T = bx
		goto b
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = iJ
	if iJ != 0 {
		L = n
		N = d
		O = c
		P = e
		Q = o
		R = ch
		S = F
		T = bx
		goto b
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	L = n
	N = d
	O = c
	P = e
	Q = o
	R = ch
	S = F
	T = bx
	goto b
ay:
	iG = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < iG {
		aB = cf
		goto w
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = iH
	if iH != 0 {
		aB = cf
		goto w
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
	aB = cf
	goto w
az:
	if dN == 0 {
		aB = dM
		goto w
	}
	cf = dM
	cg = dN
	goto ay
O:
	dM = G
	dN = dL
	goto az
i:
	lR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(lR)+87)))
	if lS&2 == 0 {
		goto d
	}
	lT = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[91])))
	lU = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(lU)+72))
	if gI == 0 {
		goto cf
	}
	lV = m.T0[gI].(func(*base.Module, int32, int32) int32)(m, l, gH)
	a = m.M
	aV = lV
cg:
	if aV != 0 {
		goto ch
	}
	g = d
	f = b
	h = c
	i = e
	j = 3126
	goto a
b6:
	kh = m.Env.PyObject_GetAttr(m, l, eX)
	a = m.M
	aO = kh
	goto b7
b8:
	ki = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	kj = *(*int32)(unsafe.Add(a, uint32(ki)+84))
	eZ = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eZ {
		goto aA
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = e0
	if e0 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aA:
	kk = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[93])))
	if kj&33554432 == 0 {
		goto ci
	}
	kl = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[95])))
	km = *(*int32)(unsafe.Add(a, uint32(c4)+12))
	bk = m.Env.X_PyDict_GetItem_KnownHash(m, e1, c4, km)
	a = m.M
	if bk == 0 {
		goto cj
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < e2 {
		D = bk
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = e2 + 1
	D = bk
aB:
	k1 = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[96])))
	k2 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(k2)+72))
	if ft == 0 {
		goto ck
	}
	k3 = m.T0[ft].(func(*base.Module, int32, int32) int32)(m, D, fs)
	a = m.M
	E = k3
cl:
	if E != 0 {
		goto cm
	}
	cq = d
	cr = b
	cs = c
	ct = e
	cu = D
	cv = 3114
	cw = 0
	goto ap
aC:
	m.Env.X_Py_Dealloc(m, gG)
	a = m.M
	goto i
ci:
	kq = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[94])))
	kr = *(*int32)(unsafe.Add(a, uint32(c5)+12))
	bl = m.Env.X_PyDict_GetItem_KnownHash(m, e1, c5, kr)
	a = m.M
	if bl == 0 {
		goto cn
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < e5 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = e5 + 1
co:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bl
	V = bl
cp:
	kv = m.G5
	if c != kv {
		goto cq
	}
	kw = m.G1
	kx = m.G13
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	m.Env.PyErr_SetString(m, ky, kw+49899)
	a = m.M
	kz = m.G5
	g = d
	f = b
	h = kz
	i = e
	j = 3124
	goto a
cj:
	e3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e3 == 0 {
		goto aD
	}
	kn = m.G17
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	kp = m.Env.PyErr_GivenExceptionMatches(m, e3, ko)
	a = m.M
	if kp != 0 {
		goto cr
	}
	g = d
	f = b
	h = c
	i = e
	j = 3114
	goto a
aD:
	e4 = Fn5519(m, c4)
	a = m.M
	if e4 != 0 {
		D = e4
		goto aB
	}
	g = d
	f = b
	h = c
	i = e
	j = 3114
	goto a
cr:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aD
P:
	aC = d
	ak = b
	aD = c
	aE = e
	aF = 3124
	goto e
cn:
	e6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e6 == 0 {
		goto aE
	}
	ks = m.G17
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	ku = m.Env.PyErr_GivenExceptionMatches(m, e6, kt)
	a = m.M
	if ku != 0 {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	goto P
aE:
	c6 = Fn5519(m, c5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c6
	if c6 == 0 {
		goto P
	}
	V = c6
	goto cp
cs:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aE
cq:
	kA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kB = m.G10
	if kA != kB {
		goto ct
	}
	e7 = m.Env.PyDict_Copy(m, c)
	a = m.M
	if e7 != 0 {
		w = e7
		goto aF
	}
	g = d
	f = b
	h = c
	i = e
	j = 3124
	goto a
aF:
	kD = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[91])))
	kE = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fa = *(*int32)(unsafe.Add(a, uint32(kE)+72))
	if fa == 0 {
		goto cu
	}
	kF = m.T0[fa].(func(*base.Module, int32, int32) int32)(m, l, e9)
	a = m.M
	x = kF
cv:
	bY = 3124
	bZ = 0
	if x != 0 {
		goto cw
	}
	ab = d
	ac = b
	ad = c
	ae = e
	af = bZ
	ag = bY
	ah = 0
	ai = w
	goto g
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	kC = m.G10
	e8 = Fn5509(m, kC, b+148, -2147483647)
	a = m.M
	if e8 != 0 {
		w = e8
		goto aF
	}
	g = d
	f = b
	h = c
	i = e
	j = 3124
	goto a
cu:
	kG = m.Env.PyObject_GetAttr(m, l, e9)
	a = m.M
	x = kG
	goto cv
cw:
	kH = m.G5
	if x == kH {
		kI = m.G1
		kJ = m.G13
		kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
		m.Env.PyErr_SetString(m, kK, kI+49899)
		a = m.M
		kL = m.G5
		ab = d
		ac = b
		ad = c
		ae = e
		af = bZ
		ag = bY
		ah = kL
		ai = w
		goto g
	}
	kM = m.Env.PyDict_Update(m, w, x)
	a = m.M
	if -1 < kM {
		goto cx
	}
	kN = m.G4
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	kP = m.Env.PyErr_ExceptionMatches(m, kO)
	a = m.M
	if kP == 0 {
		ab = d
		ac = b
		ad = c
		ae = e
		af = bZ
		ag = bY
		ah = x
		ai = w
		goto g
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kR
	kS = m.G1
	kT = m.G13
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	kV = m.Env.PyErr_Format(m, kU, kS+43708, b+48)
	a = m.M
	ab = d
	ac = b
	ad = c
	ae = e
	af = bZ
	ag = bY
	ah = x
	ai = w
	goto g
cx:
	fb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fb {
		goto aG
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fc
	if fc != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aG:
	kW = *(*int32)(unsafe.Add(a, uint32(V)+4))
	kX = m.G22
	if kW == kX {
		goto cy
	}
	bm = V
	fh = b + 148
	aP = 0
	fi = -2147483647
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aP
	aQ = Fn5509(m, bm, fh, fi)
	a = m.M
	if aP == 0 {
		goto Q
	}
	fj = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fj {
		goto Q
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fk
	if fk != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
Q:
	fl = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fl {
		goto aH
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fm
	if fm != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aH:
	fn = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fn {
		goto aI
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = fo
	if fo != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
aI:
	fp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fp
	if aQ == fp {
		goto P
	}
	kY = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[91])))
	k0 = m.Env.PyObject_SetItem(m, d, kZ, aQ)
	a = m.M
	if 0 <= k0 {
		goto cA
	}
	bb = c
	aj = aQ
	bc = 3124
	goto f
cy:
	b0 = *(*int32)(unsafe.Add(a, uint32(V)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	fd = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < fd {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = fd + 1
cB:
	fe = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < fe {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = fe + 1
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b0
	ff = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ff {
		goto aJ
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fg
	if fg != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aJ:
	bm = b0
	fh = b + 144
	aP = c7
	fi = 2
	goto cz
cA:
	fq = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fq {
		goto i
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fr
	if fr != 0 {
		goto i
	}
	gG = aQ
	goto aC
ck:
	k4 = m.Env.PyObject_GetAttr(m, D, fs)
	a = m.M
	E = k4
	goto cl
cm:
	fu = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fu {
		goto aK
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fv
	if fv != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aK:
	k5 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	k6 = m.G22
	if k5 == k6 {
		goto cD
	}
	bn = E
	aR = 0
	fA = b + 148
	fB = -2147483646
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aR
	k7 = m.G57
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = k8
	k9 = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = la
	b1 = Fn5509(m, bn, fA, fB)
	a = m.M
	if aR == 0 {
		goto R
	}
	fC = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fC {
		goto R
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fD
	if fD != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
R:
	fE = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fE {
		goto aL
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = fF
	if fF != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
aL:
	if b1 != 0 {
		goto cF
	}
	g = d
	f = b
	h = c
	i = e
	j = 3114
	goto a
cD:
	c8 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	fw = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < fw {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = fw + 1
cG:
	fx = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < fx {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = fx + 1
cH:
	fy = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fy {
		goto aM
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fz
	if fz != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aM:
	bn = c8
	aR = c9
	fA = b + 144
	fB = 3
	goto cE
cF:
	fG = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < fG {
		goto aN
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = fH
	if fH != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
aN:
	fI = m.G1
	lb = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[93])))
	da = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[94])))
	lc = *(*int32)(unsafe.Add(a, uint32(da)+12))
	bo = m.Env.X_PyDict_GetItem_KnownHash(m, lb, da, lc)
	a = m.M
	if bo == 0 {
		goto cI
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fJ {
		n = bo
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = fJ + 1
	n = bo
aO:
	b2 = 3121
	fM = 0
	o = m.Env.PyList_New(m, fM)
	a = m.M
	if o != 0 {
		goto cJ
	}
	aZ = n
	a0 = c
	a1 = 0
	a2 = b2
	a3 = fM
	goto h
cI:
	fK = m.Env.PyErr_Occurred(m)
	a = m.M
	if fK == 0 {
		goto aP
	}
	ld = m.G17
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	lf = m.Env.PyErr_GivenExceptionMatches(m, fK, le)
	a = m.M
	if lf != 0 {
		goto cK
	}
	g = d
	f = b
	h = c
	i = e
	j = 3120
	goto a
aP:
	fL = Fn5519(m, da)
	a = m.M
	if fL != 0 {
		n = fL
		goto aO
	}
	g = d
	f = b
	h = c
	i = e
	j = 3120
	goto a
cK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aP
cJ:
	fN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fN
	lg = m.G5
	if c == lg {
		fO = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = fO + 17717
		lh = m.G4
		li = *(*int32)(unsafe.Add(a, uint32(lh)))
		lj = m.Env.PyErr_Format(m, li, fO+104551, b+64)
		a = m.M
		lk = m.G5
		aZ = n
		a0 = lk
		a1 = o
		a2 = b2
		a3 = fN
		goto h
	}
	db = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ll = m.G10
	lm = m.G1
	if db == ll {
		goto cL
	}
	fP = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[98])))
	fQ = m.G38
	ln = base.B2i32(db == fQ)
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ln
	if db == fQ {
		goto aQ
	}
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dc
	if fP == dc {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	ao = m.Env.PyObject_VectorcallMethod(m, fP, b+144, int32(-2147483647), int32(0))
	a = m.M
	if ao != 0 {
		goto cN
	}
	fR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fR
	aZ = n
	a0 = c
	a1 = o
	a2 = b2
	a3 = fR
	goto h
aR:
	fY = 0
	fZ = fX
	ap = fY
	aT = fY
cO:
	f0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = f0
	ls = *(*int32)(unsafe.Add(a, uint32(b)+184))
	lt = Fn5673(m, F, ls, b+188, f0, b+176, fZ)
	a = m.M
	switch lt + 1 {
	case 0:
		dM = ap
		dN = aT
		goto az
	case 1:
		goto cP
	default:
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if ap == 0 {
		goto S
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < f1 {
		goto S
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = f2
	if f2 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
S:
	f3 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	lu = m.G37
	if f3 == lu {
		goto cQ
	}
	lv = m.G32
	if f3 != lv {
		goto cR
	}
cQ:
	f4 = 0
	f5 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < f5 {
		df = G
		dg = f4
		b4 = f4
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = f5 + 1
	f6 = 0
	df = G
	dg = f6
	b4 = f6
aS:
	H = df
	aq = dg
	ar = aT
cS:
	if b4 != 0 {
		goto cT
	}
	lx = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ly = m.G37
	f8 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if lx != ly {
		goto cU
	}
	if f8 <= aq {
		goto x
	}
	lz = *(*int32)(unsafe.Add(a, uint32(H)+12))
	dh = *(*int32)(unsafe.Add(a, uint32(lz+aq<<2)))
	f9 = *(*int32)(unsafe.Add(a, uint32(dh)))
	if f9 < 1073741824 {
		dj = dh
		gb = f9
		goto aT
	}
	b5 = dh
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b5
	as = b5
	gf = aq + 1
cV:
	if ar == 0 {
		goto T
	}
	gg = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gg {
		goto T
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = gh
	if gh != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	lE = *(*int32)(unsafe.Add(a, uint32(o)+16))
	dl = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if lE <= dl {
		goto cW
	}
	gi = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gi {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = gi + 1
cX:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = dl + 1
	lF = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(lF+dl<<2))) = as
cY:
	lH = *(*int32)(unsafe.Add(a, uint32(b)+176))
	H = lH
	aq = gf
	ar = as
	goto cS
aV:
	fX = 0
	F = ao
	goto aR
j:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = W
	if W != 0 {
		fX = aS
		F = W
		goto aR
	}
	aZ = n
	a0 = c
	a1 = o
	a2 = b2
	a3 = 0
	goto h
cM:
	lr = m.Env.PyObject_GetIter(m, c)
	a = m.M
	aS = dc
	W = lr
	goto j
cN:
	fU = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	lp = m.G32
	if fU == lp {
		goto aV
	}
	lq = m.G37
	if fU == lq {
		goto aV
	}
	dd = m.Env.PyObject_GetIter(m, ao)
	a = m.M
	de = 0
	fV = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fV {
		aS = de
		W = dd
		goto j
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fW
	if fW != 0 {
		aS = de
		W = dd
		goto j
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	aS = de
	W = dd
	goto j
aQ:
	lo = m.Env.PyDict_Size(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = lo
	fS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fS {
		aS = 1
		W = c
		goto j
	}
	fT = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = fS + fT
	aS = fT
	W = c
	goto j
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 1
	goto aQ
cP:
	gj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gj {
		goto aW
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gk
	if gk != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aW:
	Fn5484(m, aT)
	a = m.M
	Fn5484(m, ap)
	a = m.M
	lI = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[91])))
	lJ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gm = *(*int32)(unsafe.Add(a, uint32(lJ)+72))
	if gm == 0 {
		goto cZ
	}
	lK = m.T0[gm].(func(*base.Module, int32, int32) int32)(m, l, gl)
	a = m.M
	at = lK
c0:
	gn = 0
	gp = 3121
	if at != 0 {
		goto c1
	}
	L = n
	N = d
	O = c
	P = e
	Q = o
	R = gp
	S = 0
	T = gn
	goto b
cR:
	b3 = m.Env.PyObject_GetIter(m, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b3
	if b3 == 0 {
		dL = aT
		goto O
	}
	lw = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	f7 = *(*int32)(unsafe.Add(a, uint32(lw)+112))
	if f7 == 0 {
		dL = aT
		goto O
	}
	df = b3
	dg = -1
	b4 = f7
	goto aS
x:
	gd = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gd {
		goto aX
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ge
	if ge != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aX:
	lD = *(*int32)(unsafe.Add(a, uint32(b)+180))
	fZ = lD
	ap = G
	aT = ar
	goto cO
cT:
	dk = m.T0[b4].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dk
	if dk != 0 {
		as = dk
		gf = aq
		goto cV
	}
	gc = m.Env.PyErr_Occurred(m)
	a = m.M
	if gc == 0 {
		goto x
	}
	lA = m.G27
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	lC = Fn5540(m, gc, lB)
	a = m.M
	if lC == 0 {
		dL = ar
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
aT:
	*(*int32)(unsafe.Add(a, uint32(dj))) = gb + 1
	b5 = dj
	goto aU
cU:
	if f8 <= aq {
		goto x
	}
	di = *(*int32)(unsafe.Add(a, uint32(H+aq<<2+16)))
	ga = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < ga {
		b5 = di
		goto aU
	}
	dj = di
	gb = ga
	goto aT
cW:
	lG = m.Env.PyList_Append(m, o, as)
	a = m.M
	if lG == 0 {
		goto cY
	}
	cf = G
	cg = as
	goto ay
cZ:
	lL = m.Env.PyObject_GetAttr(m, l, gl)
	a = m.M
	at = lL
	goto c0
c1:
	dm = m.Env.PyNumber_Add(m, o, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dm
	if dm == 0 {
		L = n
		N = d
		O = c
		P = e
		Q = o
		R = gp
		S = at
		T = gn
		goto b
	}
	gq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gq {
		goto aY
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gr
	if gr != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aY:
	gs = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gs {
		goto aZ
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gt
	if gt != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aZ:
	lM = *(*int32)(unsafe.Add(a, uint32(n)+4))
	lN = m.G22
	if lM == lN {
		goto c2
	}
	bp = n
	dp = 0
	gy = -2147483647
	gz = b + 148
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dm
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dp
	aU = Fn5509(m, bp, gz, gy)
	a = m.M
	Fn5484(m, dp)
	a = m.M
	dq = *(*int32)(unsafe.Add(a, uint32(b)+176))
	gA = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < gA {
		goto a0
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = gB
	if gB != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	gC = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gC {
		goto a1
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gD
	if gD != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
a1:
	if aU != 0 {
		goto c4
	}
	g = d
	f = b
	h = c
	i = e
	j = 3120
	goto a
c2:
	dn = *(*int32)(unsafe.Add(a, uint32(n)+8))
	do = *(*int32)(unsafe.Add(a, uint32(n)+12))
	gu = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < gu {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = gu + 1
c5:
	gv = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < gv {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(dn))) = gv + 1
c6:
	gw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gw {
		goto a2
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gx
	if gx != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
a2:
	bp = dn
	dp = do
	gy = 2
	gz = b + 144
	goto c3
c4:
	lO = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[91])))
	lQ = m.Env.PyObject_SetItem(m, d, lP, aU)
	a = m.M
	if !(0 <= lQ) {
		bb = c
		aj = aU
		bc = 3120
		goto f
	}
	gE = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gE {
		goto i
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = gF
	if gF != 0 {
		goto i
	}
	gG = aU
	goto aC
o:
	aZ = k
	a0 = c
	a1 = 0
	a2 = 3127
	a3 = u
	goto h
d:
	iF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iF {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = iF + 1
c7:
	dO = d
	dP = d
	dQ = b
	dR = c
	dS = e
	goto bA
cf:
	lW = m.Env.PyObject_GetAttr(m, l, gH)
	a = m.M
	aV = lW
	goto cg
ch:
	lX = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	lY = *(*int32)(unsafe.Add(a, uint32(lX)+84))
	gJ = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < gJ {
		goto a3
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = gK
	if gK != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
a3:
	if lY&33554432 == 0 {
		goto c8
	}
	gL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = gL
	gM = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[93])))
	dr = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[94])))
	l4 = *(*int32)(unsafe.Add(a, uint32(dr)+12))
	bq = m.Env.X_PyDict_GetItem_KnownHash(m, lZ, dr, l4)
	a = m.M
	if bq == gL {
		goto c9
	}
	gN = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gN {
		u = bq
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = gN + 1
	u = bq
a4:
	mZ = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[91])))
	m0 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hT = *(*int32)(unsafe.Add(a, uint32(m0)+72))
	if hT == 0 {
		goto da
	}
	m1 = m.T0[hT].(func(*base.Module, int32, int32) int32)(m, l, hS)
	a = m.M
	k = m1
db:
	if k != 0 {
		goto dc
	}
	hU = 0
	ab = d
	ac = b
	ad = c
	ae = e
	af = hU
	ag = 3127
	ah = hU
	ai = u
	goto g
a5:
	m.Env.X_Py_Dealloc(m, iE)
	a = m.M
	goto d
c8:
	l8 = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[91])))
	l9 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(l9)+72))
	if gR == 0 {
		goto dd
	}
	ma = m.T0[gR].(func(*base.Module, int32, int32) int32)(m, l, gQ)
	a = m.M
	aW = ma
de:
	if aW != 0 {
		goto df
	}
	g = d
	f = b
	h = c
	i = e
	j = 3128
	goto a
c9:
	gO = m.Env.PyErr_Occurred(m)
	a = m.M
	if gO == 0 {
		goto a6
	}
	l5 = m.G17
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	l7 = m.Env.PyErr_GivenExceptionMatches(m, gO, l6)
	a = m.M
	if l7 != 0 {
		goto dg
	}
	g = d
	f = b
	h = c
	i = e
	j = 3127
	goto a
a6:
	gP = Fn5519(m, dr)
	a = m.M
	if gP != 0 {
		u = gP
		goto a4
	}
	g = d
	f = b
	h = c
	i = e
	j = 3127
	goto a
dg:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a6
dd:
	mb = m.Env.PyObject_GetAttr(m, l, gQ)
	a = m.M
	aW = mb
	goto de
df:
	mc = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	md = *(*int32)(unsafe.Add(a, uint32(mc)+84))
	gS = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gS {
		goto a7
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = gT
	if gT != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
a7:
	if md&536870912 == 0 {
		goto d
	}
	me = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[95])))
	X = Fn5503(m, mf)
	a = m.M
	if X == 0 {
		g = d
		f = b
		h = c
		i = e
		j = 3129
		goto a
	}
	mg = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[96])))
	mh = *(*int32)(unsafe.Add(a, uint32(X)+4))
	gV = *(*int32)(unsafe.Add(a, uint32(mh)+72))
	if gV == 0 {
		goto dh
	}
	mi = m.T0[gV].(func(*base.Module, int32, int32) int32)(m, X, gU)
	a = m.M
	y = mi
di:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = y
	if y != 0 {
		goto dj
	}
	cx = d
	cy = b
	cz = c
	cA = e
	cB = 3129
	cC = X
	goto ao
dh:
	mj = m.Env.PyObject_GetAttr(m, X, gU)
	a = m.M
	y = mj
	goto di
dj:
	gW = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gW {
		goto a8
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gX
	if gX != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
a8:
	mk = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ml = m.G22
	if mk == ml {
		goto dk
	}
	br = y
	g2 = b + 148
	dt = 0
	g3 = -2147483646
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dt
	mm = m.G57
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = mn
	mo = m.G1
	mp = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = mp
	b7 = Fn5509(m, br, g2, g3)
	a = m.M
	Fn5484(m, dt)
	a = m.M
	g4 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < g4 {
		goto a9
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = g5
	if g5 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	if b7 != 0 {
		goto dm
	}
	aC = d
	ak = b
	aD = c
	aE = e
	aF = 3129
	goto e
dk:
	b6 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(y)+12))
	gY = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < gY {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = gY + 1
dn:
	gZ = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < gZ {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = gZ + 1
do:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b6
	g0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < g0 {
		goto ba
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = g1
	if g1 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ba:
	br = b6
	g2 = b + 144
	dt = ds
	g3 = 3
	goto dl
dm:
	g6 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < g6 {
		goto bb
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = g7
	if g7 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
bb:
	g8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = g8
	mq = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[94])))
	z = Fn5503(m, mr)
	a = m.M
	if z == 0 {
		aC = d
		ak = b
		aD = c
		aE = e
		aF = 3135
		goto e
	}
	bs = 0
	s = m.Env.PyList_New(m, bs)
	a = m.M
	if s == bs {
		ax = bs
		ay = bs
		az = g8
		aA = bs
		goto k
	}
	g9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = g9
	ms = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[91])))
	mt = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hb = *(*int32)(unsafe.Add(a, uint32(mt)+72))
	if hb == g9 {
		goto dp
	}
	mu = m.T0[hb].(func(*base.Module, int32, int32) int32)(m, l, ha)
	a = m.M
	Y = mu
dq:
	hc = 0
	if Y != 0 {
		goto dr
	}
	hd = 0
	du = hc
	dv = hd
	dw = hd
bc:
	ax = du
	ay = 0
	az = dv
	aA = dw
k:
	Fn5484(m, aA)
	a = m.M
	Fn5484(m, ay)
	a = m.M
	L = ax
	N = d
	O = c
	P = e
	Q = az
	R = 3136
	S = s
	T = z
	goto b
dp:
	mv = m.Env.PyObject_GetAttr(m, l, ha)
	a = m.M
	Y = mv
	goto dq
ds:
	hg = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hg {
		goto bd
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hh
	if hh != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bd:
	au = 0
	I = au
	Z = au
U:
	hi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = hi
	mD = *(*int32)(unsafe.Add(a, uint32(b)+188))
	mE = *(*int32)(unsafe.Add(a, uint32(b)+180))
	mF = Fn5673(m, t, mD, b+184, hi, b+172, mE)
	a = m.M
	switch mF + 1 {
	case 0:
		ax = t
		ay = I
		az = au
		aA = Z
		goto k
	case 1:
		goto dt
	default:
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if I == 0 {
		goto V
	}
	hj = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hj {
		goto V
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = hk
	if hk != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
V:
	hl = *(*int32)(unsafe.Add(a, uint32(r)+4))
	mG = m.G37
	if hl == mG {
		goto du
	}
	mH = m.G32
	if hl != mH {
		goto dv
	}
du:
	hm = 0
	hn = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hn {
		dz = r
		dA = hm
		ca = hm
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = hn + 1
	ho = 0
	dz = r
	dA = ho
	ca = ho
be:
	J = dz
	av = dA
	K = Z
dw:
	if ca != 0 {
		goto dx
	}
	mP = *(*int32)(unsafe.Add(a, uint32(J)+4))
	mQ = m.G37
	hG = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if mP != mQ {
		goto dy
	}
	if hG <= av {
		goto y
	}
	mR = *(*int32)(unsafe.Add(a, uint32(J)+12))
	dB = *(*int32)(unsafe.Add(a, uint32(mR+av<<2)))
	hH = *(*int32)(unsafe.Add(a, uint32(dB)))
	if hH < 1073741824 {
		dD = dB
		hJ = hH
		goto bf
	}
	dE = dB
bg:
	aw = dE
	hO = av + 1
dz:
	if K == 0 {
		goto W
	}
	hP = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < hP {
		goto W
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = hQ
	if hQ != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
W:
	mV = *(*int32)(unsafe.Add(a, uint32(s)+16))
	dF = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if mV <= dF {
		goto dA
	}
	hR = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < hR {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = hR + 1
dB:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = dF + 1
	mW = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(mW+dF<<2))) = aw
dC:
	mY = *(*int32)(unsafe.Add(a, uint32(b)+172))
	J = mY
	av = hO
	K = aw
	goto dw
dr:
	mw = m.G5
	if Y == mw {
		he = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = he + 17717
		mx = m.G4
		my = *(*int32)(unsafe.Add(a, uint32(mx)))
		mz = m.Env.PyErr_Format(m, my, he+104551, b)
		a = m.M
		mA = m.G5
		du = hc
		dv = mA
		dw = 0
		goto bc
	}
	hf = 0
	mB = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[98])))
	t = Fn5675(m, Y, hf, mC, b+188, b+180)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = t
	if t != 0 {
		goto ds
	}
	du = 0
	dv = Y
	dw = hf
	goto bc
dt:
	hq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hq {
		goto bh
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hr
	if hr != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bh:
	Fn5484(m, Z)
	a = m.M
	Fn5484(m, I)
	a = m.M
	bt = m.Env.PyNumber_Add(m, c, s)
	a = m.M
	if bt != 0 {
		goto dD
	}
	a4 = d
	a5 = c
	a6 = e
	a7 = 0
	a8 = 3136
	a9 = s
	ba = z
	goto n
dv:
	b8 = m.Env.PyObject_GetIter(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b8
	if b8 == 0 {
		ax = t
		ay = r
		az = au
		aA = Z
		goto k
	}
	mI = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	hp = *(*int32)(unsafe.Add(a, uint32(mI)+112))
	if hp != 0 {
		dz = b8
		dA = -1
		ca = hp
		goto be
	}
	ax = t
	ay = r
	az = au
	aA = Z
	goto k
dD:
	hs = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hs {
		goto bi
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ht
	if ht != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bi:
	mJ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	mK = m.G22
	if mJ == mK {
		goto dE
	}
	mL = *(*int32)(unsafe.Add(a, uint32(b)+176))
	hy = -2147483647
	dy = mL
	bu = z
	hz = b + 148
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dy
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bt
	aX = Fn5509(m, bu, hz, hy)
	a = m.M
	Fn5484(m, dy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	hA = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < hA {
		goto bj
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = hB
	if hB != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
bj:
	hC = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < hC {
		goto bk
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = hD
	if hD != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
bk:
	if aX != 0 {
		goto dG
	}
	g = d
	f = b
	h = c
	i = e
	j = 3135
	goto a
dE:
	b9 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b9
	dx = *(*int32)(unsafe.Add(a, uint32(z)+8))
	hu = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < hu {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = hu + 1
dH:
	hv = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < hv {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = hv + 1
dI:
	hw = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hw {
		goto bl
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hx
	if hx != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bl:
	hy = 2
	dy = b9
	bu = dx
	hz = b + 144
	goto dF
dG:
	mM = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[91])))
	mO = m.Env.PyObject_SetItem(m, d, mN, aX)
	a = m.M
	if !(0 <= mO) {
		bb = c
		aj = aX
		bc = 3135
		goto f
	}
	hE = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < hE {
		goto d
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = hF
	if hF != 0 {
		goto d
	}
	iE = aX
	goto a5
y:
	hM = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hM {
		I = r
		Z = K
		goto U
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hN
	if hN != 0 {
		I = r
		Z = K
		goto U
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	I = r
	Z = K
	goto U
dx:
	hK = m.T0[ca].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	if hK != 0 {
		aw = hK
		hO = av
		goto dz
	}
	hL = m.Env.PyErr_Occurred(m)
	a = m.M
	if hL == 0 {
		goto y
	}
	mS = m.G27
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	mU = Fn5540(m, hL, mT)
	a = m.M
	if mU != 0 {
		goto dJ
	}
	ax = t
	ay = r
	az = au
	aA = K
	goto k
bf:
	*(*int32)(unsafe.Add(a, uint32(dD))) = hJ + 1
	dE = dD
	goto bg
dy:
	if hG <= av {
		goto y
	}
	dC = *(*int32)(unsafe.Add(a, uint32(J+av<<2+16)))
	hI = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < hI {
		dE = dC
		goto bg
	}
	dD = dC
	hJ = hI
	goto bf
dJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
dA:
	mX = m.Env.PyList_Append(m, s, aw)
	a = m.M
	if mX == 0 {
		goto dC
	}
	ax = t
	ay = r
	az = au
	aA = aw
	goto k
da:
	m2 = m.Env.PyObject_GetAttr(m, l, hS)
	a = m.M
	k = m2
	goto db
dc:
	hV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m3 = m.G23
	if hV != m3 {
		goto dK
	}
	cb = *(*int32)(unsafe.Add(a, uint32(k)+4))
	m4 = m.G23
	if cb != m4 {
		goto dL
	}
	nZ = *(*float64)(unsafe.Add(a, uint32(k)+8))
	n0 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	m5 = m.Env.PyFloat_FromDouble(m, base.F64_add(nZ, n0))
	a = m.M
	A = m5
c:
	if A == 0 {
		goto o
	}
	bv = A
z:
	nO = *(*int32)(unsafe.Add(a, uint32(k)))
	dJ = nO
	cc = bv
dM:
	if 1073741823 < dJ {
		aa = cc
		goto A
	}
	io = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = io
	if io != 0 {
		aa = cc
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	aa = cc
A:
	nP = *(*int32)(unsafe.Add(a, uint32(u)+4))
	nQ = m.G22
	if nP == nQ {
		goto dN
	}
	it = 0
	iu = b + 148
	iv = -2147483647
	bw = u
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = it
	aY = Fn5509(m, bw, iu, iv)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if ce == 0 {
		goto X
	}
	iw = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < iw {
		goto X
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = ix
	if ix != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	iy = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < iy {
		goto bm
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = iz
	if iz != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bm:
	iA = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < iA {
		goto bn
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = iB
	if iB != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
bn:
	if aY != 0 {
		goto dP
	}
	g = d
	f = b
	h = c
	i = e
	j = 3127
	goto a
bo:
	*(*int32)(unsafe.Add(a, uint32(k))) = dI
	dJ = dI
	cc = k
	goto dM
Y:
	*(*int32)(unsafe.Add(a, uint32(c))) = dH + 1
	bv = c
	goto z
dK:
	np = m.G24
	if hV != np {
		goto dQ
	}
	dG = *(*int32)(unsafe.Add(a, uint32(k)+4))
	nq = m.G24
	if dG != nq {
		goto dR
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(h6) {
		goto dS
	}
	nr = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h7 = nr * (1 - h6&3)
	if h7 != 0 {
		goto dT
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if h8 <= 1073741823 {
		goto dU
	}
	aa = k
	goto A
dL:
	m6 = m.G24
	if cb != m6 {
		goto dV
	}
	hW = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if 15 < uint32(hW) {
		goto dW
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	hX = m7 * (1 - hW&3)
	if hX != 0 {
		goto dX
	}
	hY = *(*int32)(unsafe.Add(a, uint32(c)))
	if hY < 1073741824 {
		dH = hY
		goto Y
	}
	bv = c
	goto z
dV:
	na = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+87)))
	if na&1 == 0 {
		goto Z
	}
	nb = m.G23
	hZ = *(*int32)(unsafe.Add(a, uint32(nb)+48))
	if hZ == 0 {
		goto Z
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	if h0 == 0 {
		goto Z
	}
	nc = m.T0[h0].(func(*base.Module, int32, int32) int32)(m, c, k)
	a = m.M
	A = nc
	goto c
aa:
	n1 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	m9 = m.Env.PyFloat_FromDouble(m, base.F64_add(dT, n1))
	a = m.M
	A = m9
	goto c
dX:
	dT = base.F64_convert_i32_s(hX)
	goto aa
dW:
	ji = m.Env.PyLong_AsDouble(m, k)
	a = m.M
	if base.F64_ne(ji, float64(-1)) != 0 {
		dT = ji
		goto aa
	}
	m8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if m8 == 0 {
		dT = float64(-1)
		goto aa
	}
	goto o
Z:
	h1 = *(*int32)(unsafe.Add(a, uint32(cb)+48))
	if h1 == 0 {
		goto B
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	if h2 == 0 {
		goto B
	}
	nd = m.G34
	h3 = m.T0[h2].(func(*base.Module, int32, int32) int32)(m, c, k)
	a = m.M
	if nd != h3 {
		A = h3
		goto c
	}
	ne = m.G34
	h4 = *(*int32)(unsafe.Add(a, uint32(ne)))
	if 1073741823 < h4 {
		goto B
	}
	nf = m.G34
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(nf))) = h5
	if h5 != 0 {
		goto B
	}
	ng = m.G34
	m.Env.X_Py_Dealloc(m, ng)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 43
	nh = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ni = *(*int32)(unsafe.Add(a, uint32(nh)+12))
	nj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nk = *(*int32)(unsafe.Add(a, uint32(nj)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = nk
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ni
	nl = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 144
	nm = m.G13
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	no = m.Env.PyErr_Format(m, nn, nl+104640, b+16)
	a = m.M
	goto o
dQ:
	nN = m.Env.PyNumber_Add(m, c, k)
	a = m.M
	A = nN
	goto c
ab:
	ij = *(*int32)(unsafe.Add(a, uint32(dG)+48))
	if ij == 0 {
		goto C
	}
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	if ik == 0 {
		goto C
	}
	nB = m.G34
	il = m.T0[ik].(func(*base.Module, int32, int32) int32)(m, c, k)
	a = m.M
	if nB != il {
		A = il
		goto c
	}
	nC = m.G34
	im = *(*int32)(unsafe.Add(a, uint32(nC)))
	if 1073741823 < im {
		goto C
	}
	nD = m.G34
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(nD))) = in
	if in != 0 {
		goto C
	}
	nE = m.G34
	m.Env.X_Py_Dealloc(m, nE)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 43
	nF = *(*int32)(unsafe.Add(a, uint32(k)+4))
	nG = *(*int32)(unsafe.Add(a, uint32(nF)+12))
	nH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nI = *(*int32)(unsafe.Add(a, uint32(nH)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = nI
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = nG
	nJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 144
	nK = m.G13
	nL = *(*int32)(unsafe.Add(a, uint32(nK)))
	nM = m.Env.PyErr_Format(m, nL, nJ+104640, b+32)
	a = m.M
	goto o
dR:
	nx = m.G23
	if dG != nx {
		goto ab
	}
	ig = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(ig) {
		goto dY
	}
	ny = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ih = ny * (1 - ig&3)
	if ih != 0 {
		goto dZ
	}
	ii = *(*int32)(unsafe.Add(a, uint32(k)))
	if ii <= 1073741823 {
		goto d0
	}
	aa = k
	goto A
bp:
	nv = m.G24
	id = *(*int32)(unsafe.Add(a, uint32(nv)+48))
	if id == 0 {
		goto ab
	}
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	if ie == 0 {
		goto ab
	}
	nw = m.T0[ie].(func(*base.Module, int32, int32) int32)(m, c, k)
	a = m.M
	A = nw
	goto c
dS:
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if nu&1 == 0 {
		goto bp
	}
	ic = *(*int32)(unsafe.Add(a, uint32(c)))
	if ic < 1073741824 {
		dH = ic
		goto Y
	}
	bv = c
	goto z
dT:
	h9 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if 15 < uint32(h9) {
		goto bp
	}
	ns = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ia = ns * (1 - h9&3)
	if ia != 0 {
		goto d1
	}
	ib = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= ib {
		bv = c
		goto z
	}
	dH = ib
	goto Y
dU:
	dI = h8 + 1
	goto bo
d1:
	nt = m.Env.PyLong_FromSsize_t(m, ia+h7)
	a = m.M
	A = nt
	goto c
ac:
	n2 = *(*float64)(unsafe.Add(a, uint32(k)+8))
	nA = m.Env.PyFloat_FromDouble(m, base.F64_add(dU, n2))
	a = m.M
	A = nA
	goto c
dZ:
	dU = base.F64_convert_i32_s(ih)
	goto ac
dY:
	jj = m.Env.PyLong_AsDouble(m, c)
	a = m.M
	if base.F64_ne(jj, float64(-1)) != 0 {
		dU = jj
		goto ac
	}
	nz = m.Env.PyErr_Occurred(m)
	a = m.M
	if nz != 0 {
		goto o
	}
	dU = float64(-1)
	goto ac
d0:
	dI = ii + 1
	goto bo
dN:
	cd = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cd
	dK = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ip = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < ip {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = ip + 1
d2:
	iq = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < iq {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = iq + 1
d3:
	ir = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ir {
		goto bq
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = is
	if is != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bq:
	it = cd
	iu = b + 144
	iv = 2
	bw = dK
	goto dO
dP:
	nR = m.G1
	nS = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[91])))
	nT = m.Env.PyObject_SetItem(m, d, nS, aY)
	a = m.M
	if !(0 <= nT) {
		bb = c
		aj = aY
		bc = 3127
		goto f
	}
	iC = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < iC {
		goto d
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = iD
	if iD != 0 {
		goto d
	}
	iE = aY
	goto a5
}
func Fn6086(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d8, kd, b, ke, cp, cq, d9, kf, kg, aa, bH, kh, ki, kj, bI, ea int32
	var f, au, eb, ec, kk, cr, kl, aQ, ed, km, bJ, kn, ko, kp, ee, ef int32
	var eg, eh, kq, kr, ks, cs, kt, ct, aR, ei, ku, kv, ej, ek, kw, cu int32
	var kx, aS, el, em, ky, kz, kA, en, cv, T, kB, kC, bK, bL, eo, ep int32
	var eq, er, aT, av, es, et, eu, bM, ev, ew, ex, ey, ez, eA, eB, eC int32
	var k, eD, kD, cw, kE, aU, eE, eF, kF, kG, kH, eG, cx, r, kI, cy int32
	var eH, kJ, aV, cz, eI, cA, eJ, eK, eL, eM, aW, eN, cB, cC, cD, kK int32
	var kL, cE, eO, kM, kN, kO, kP, cF, eP, bN, kQ, kR, aX, eQ, bO, aY int32
	var eR, eS, eT, eU, aw, kS, kT, U, aZ, ab, kU, kV, o, cG, kW, eV int32
	var eW, kX, kY, kZ, k0, k1, k2, k3, k4, k5, k6, k7, bP, k8, cH, bQ int32
	var eX, v, eY, k9, la, lb, eZ, ax, ay, e0, e1, e2, lc, ld, le, e3 int32
	var e4, lf, lg, lh, az, a0, e5, e6, cI, cJ, e7, e8, a1, ac, bR, bS int32
	var e9, li, lj, aA, fa, fb, fc, fd, fe, ff, bT, fg, fh, fi, fj, lk int32
	var ll, fk, fl, lm, ln, fm, fn, fo, lo, cK, lp, a2, fp, fq, lq, lr int32
	var ls, fr, cL, fs, ft, lt, cM, lu, a3, fu, fv, lv, lw, lx, fw, I int32
	var ly, fx, lz, fy, lA, lB, w, fz, fA, lC, lD, bU, bV, fB, fC, fD int32
	var fE, aB, fF, fG, a4, c, fH, fI, fJ, fK, fL, lE, fM, lF, lG, lH int32
	var lI, lJ, fN, fO, lK, fP, lL, fQ, fR, a5, lM, lN, d, fS, fT, fU int32
	var ad, lO, fV, lP, lQ, fW, fX, a6, fY, lR, cN, a7, fZ, lS, f0, cO int32
	var f1, f2, a8, lT, lU, lV, lW, lX, cP, lY, f3, f4, lZ, l4, l5, l6 int32
	var a9, f5, ba, f6, cQ, f7, f8, f9, ga, cR, cS, cT, cU, gb, gc, l7 int32
	var p, gd, ge, gf, l8, bW, cV, l9, cW, ma, mb, cX, gg, mc, md, me int32
	var gh, gi, gj, cY, cZ, gk, gl, gm, mf, mg, mh, mi, mj, mk, ml, s int32
	var aC, c0, gn, gp, gq, mm, mn, mo, mp, gr, gs, mq, gt, gu, gv, gw int32
	var c1, c2, mr, gx, ms, gy, mt, ae, af, g, q, gz, c3, mu, mv, gA int32
	var gB, gC, mw, V, ag, mx, c4, ah, my, gD, c5, gE, c6, gF, mz, aD int32
	var J, K, gG, mA, c7, mB, bb, gH, gI, mC, mD, mE, c8, ai, mF, gJ int32
	var mG, gK, mH, mI, x, gL, gM, mJ, mK, bX, c9, gN, gO, gP, gQ, bc int32
	var y, gR, gS, mL, mM, W, gT, gU, gV, gW, gX, gY, gZ, g0, g1, l int32
	var g2, g3, g4, g5, g6, g7, mN, g8, mO, g9, mP, ha, hb, bY, hc, hd int32
	var he, hf, hg, bZ, hh, hi, X, da, hj, aE, hk, aF, hl, L, e, hm int32
	var mQ, db, mR, bd, hn, ho, mS, mT, mU, hp, N, mV, hq, mW, hr, mX int32
	var mY, h, hs, ht, mZ, m0, m1, m2, hu, m3, hv, dc, hw, hx, dd, hy int32
	var m4, hz, de, hA, m5, be, hB, df, dg, hC, m6, hD, dh, aG, m7, m8 int32
	var m9, b0, di, hE, dj, hF, na, hG, dk, hH, nb, hI, bf, dl, nc, b1 int32
	var hJ, hK, nd, ne, b2, hL, hM, hN, hO, hP, hQ, b3, hR, z, hS, hT int32
	var nf, dm, ng, bg, hU, hV, nh, ni, nj, hW, n, bh, hX, A, hY, aH int32
	var nk, nl, nm, nn, no, b4, hZ, np, h0, h1, nq, nr, dn, ns, t, h2 int32
	var h3, h4, h5, nt, nu, nv, h6, nw, nx, ny, nz, nA, nB, nC, h7, h8 int32
	var h9, ia, nD, ib, nE, ic, nF, nG, B, bi, aI, id, ie, bj, ig, ih int32
	var ii, do, dp, dq, aj, ij, u, ik, il, nH, nI, im, in, io, nJ, b5 int32
	var dr, ip, Y, iq, nK, nL, nM, ir, is, nN, nO, ds, dt, it, iu, iv int32
	var iw, ix, du, bk, iy, iz, nP, nQ, bl, iA, iB, iC, iD, b6, bm, iE int32
	var iF, bn, bo, dv, O, P, Q, aJ, R, bp, b7, iG, iH, iI, iJ, iK int32
	var iL, iM, iN, iO, S, dw, nR, iP, iQ, dx, iR, bq, iS, dy, iT, br int32
	var bs, iU, iV, iW, iX, b8, iY, iZ, i0, i1, i2, i3, aK, b9, ca, nS int32
	var nT, cb, i4, i5, i6, i7, i8, i9, cc, cd, ce, ja, cf, jb, jc, jd int32
	var je, jf, jg, dz, dA, dB, dC, dD, dE, dF, dG, bt, Z, ak, jh, ji int32
	var nU, nV, nW, nX, nY, cg, ch, jj, jk, jl, jm, aL, bu, jn, jo, jp int32
	var nZ, n0, aM, jq, jr, js, jt, ju, jv, jw, ci, jx, jy, jz, cj, jA int32
	var jB, aN, bv, jC, jD, aO, al, dH, dI, dJ, dK, dL, dM, dN, dO, jE int32
	var jF, dP, dQ, dR, bw, dS, bx, dT, dU, dV, dW, dX, dY, dZ, jG, jH int32
	var jI, i, j, jJ, C, D, E, F, jK, d0, d1, d2, d3, d4, d5, d6 int32
	var d7, am, an, ao, ap, aq, ar, as, at, G, H, ck, jL, jM, cl, jN int32
	var jO, cm, jP, jQ, jR, jS, jT, jU, jV, cn, by, bz, aP, bA, bB, bC int32
	var bD, bE, jW, jX, jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7, j8, j9 int32
	var co, ka, kb, kc, bF, bG int32
	var n1 int64
	_, _, _, _, _, _, _ = kj, kp, lW, l5, mk, ne, nT
	d8 = 0
	kd = m.G0
	b = kd - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d8
	ke = m.G1
	n1 = *(*int64)(unsafe.Add(a, uint32(ke)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = n1
	if l3 == d8 {
		goto ap
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cp < 0 {
		goto e
	}
	if cp == 0 {
		goto ap
	}
	switch l2 {
	case 0:
		goto aq
	case 1:
		goto bM
	default:
	}
bN:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	bJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bJ + 40421
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bJ + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bJ + 104795
	kn = m.G13
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	kp = m.Env.PyErr_Format(m, ko, bJ+104387, b+48)
	a = m.M
e:
	kc = m.G1
	Fn5905(m, kc+40367, 1358, kc+1278)
	a = m.M
	bF = 0
	bG = b
n:
	m.G0 = bG + 176
	return bF
ar:
	if bz == 0 {
		goto s
	}
	jW = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < jW {
		goto s
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = jX
	if jX != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
s:
	if bA == 0 {
		goto t
	}
	jY = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < jY {
		goto t
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = jZ
	if jZ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
t:
	if bB == 0 {
		goto u
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < j0 {
		goto u
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = j1
	if j1 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
u:
	if bE == 0 {
		goto v
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < j2 {
		goto v
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = j3
	if j3 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
v:
	if bD == 0 {
		goto w
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < j4 {
		goto w
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = j5
	if j5 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
w:
	if bC == 0 {
		goto x
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < j6 {
		goto x
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = j7
	if j7 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
x:
	j8 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < j8 {
		goto as
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = j9
	if j9 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
as:
	co = *(*int32)(unsafe.Add(a, uint32(aP)+108))
	if co == 0 {
		bF = by
		bG = aP
		goto n
	}
	ka = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < ka {
		bF = by
		bG = aP
		goto n
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = kb
	if kb != 0 {
		bF = by
		bG = aP
		goto n
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
	bF = by
	bG = aP
	goto n
d:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if ck == 0 {
		goto y
	}
	jL = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < jL {
		goto y
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = jM
	if jM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
y:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if cl == 0 {
		goto z
	}
	jN = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < jN {
		goto z
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = jO
	if jO != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
z:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if cm == 0 {
		goto A
	}
	jP = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < jP {
		goto A
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = jQ
	if jQ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
A:
	if G == 0 {
		goto B
	}
	jR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < jR {
		goto B
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = jS
	if jS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
B:
	if H == 0 {
		goto C
	}
	jT = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < jT {
		goto C
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = jU
	if jU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
C:
	jV = m.G1
	Fn5905(m, jV+40367, ar, jV+1278)
	a = m.M
	cn = am
	by = 0
	bz = an
	aP = b
	bA = ao
	bB = ap
	bC = aq
	bD = as
	bE = at
	goto ar
D:
	d7 = 0
	am = d0
	an = d1
	ao = d2
	ap = d3
	aq = d7
	ar = d4
	as = d5
	at = d6
	G = d7
	H = d7
	goto d
b:
	jK = 0
	d0 = f
	d1 = C
	d2 = D
	d3 = E
	d4 = F
	d5 = jK
	d6 = jK
	goto D
a:
	jJ = 0
	C = i
	D = jJ
	E = jJ
	F = j
	goto b
at:
	i = 0
	j = 1375
	goto a
f:
	eC = m.Env.PyObject_Size(m, f)
	a = m.M
	if eC == -1 {
		goto au
	}
	k = m.Env.PyLong_FromSsize_t(m, eC)
	a = m.M
	if k == 0 {
		goto au
	}
	eD = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[101])))
	cw = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[102])))
	kE = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	aU = m.Env.X_PyDict_GetItem_KnownHash(m, kD, cw, kE)
	a = m.M
	if aU == 0 {
		goto bO
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eE {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = eE + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aU
	r = aU
bQ:
	kI = m.G5
	if k == kI {
		goto av
	}
	cy = 0
	if k == r {
		aY = cy
		goto o
	}
	eH = *(*int32)(unsafe.Add(a, uint32(r)+4))
	kJ = m.G24
	if eH != kJ {
		goto bR
	}
	aV = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if aV != cz {
		goto bS
	}
	aW = int32(uint32(aV) >> 3)
bT:
	if aW == 0 {
		aY = cy
		goto o
	}
	if aW == 1 {
		goto bU
	}
	eN = aW<<2 + 8
	cB = aW
	cC = k + eN
	cD = r + eN
bV:
	kK = *(*int32)(unsafe.Add(a, uint32(cC)))
	kL = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = kK - kL
	if uint32(cB) < 2 {
		aX = cE
		goto aw
	}
	eO = -4
	if cE == 0 {
		cB = cB + -1
		cC = cC + eO
		cD = cD + eO
		goto bV
	}
	aX = cE
aw:
	if aX == 0 {
		aY = cy
		goto o
	}
	if aV&2 != 0 {
		goto bW
	}
	eQ = aX
bX:
	bO = eQ
E:
	aY = base.B2i32(0 < bO)
o:
	eR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eR {
		goto ax
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eS
	if eS != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ax:
	eT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eT {
		goto ay
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eU
	if eU != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ay:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aw
	if aY == aw {
		goto bY
	}
	kS = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[103])))
	U = Fn5894(m, kT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = U
	aZ = 1379
	if U == 0 {
		i = aw
		j = aZ
		goto a
	}
	ab = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ab
	if ab == 0 {
		goto az
	}
	kU = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[102])))
	o = Fn5894(m, kV)
	a = m.M
	if o == 0 {
		goto az
	}
	cG = *(*int32)(unsafe.Add(a, uint32(o)+4))
	kW = m.G25
	if cG != kW {
		goto bZ
	}
	eV = *(*int32)(unsafe.Add(a, uint32(o)))
	if eV <= 1073741823 {
		goto b0
	}
	v = o
F:
	eY = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = k9
	la = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = la
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = v
	lb = *(*int32)(unsafe.Add(a, uint32(v)+8))
	eZ = *(*int32)(unsafe.Add(a, uint32(v)+16))
	ax = Fn5973(m, b+152, 3, lb+34, eZ<<25>>31+int32(uint32(eZ)>>2)&7)
	a = m.M
	if ax != 0 {
		goto b1
	}
	ay = 0
	dH = aw
	dI = ay
	dJ = ay
	dK = ay
	dL = ay
	dM = ay
	dN = ay
	dO = v
aA:
	am = f
	an = dH
	ao = dI
	ap = dJ
	aq = dK
	ar = 1382
	as = dL
	at = dM
	G = dN
	H = dO
	goto d
G:
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ej
	ek = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[101])))
	cu = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[106])))
	kx = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	aS = m.Env.X_PyDict_GetItem_KnownHash(m, kw, cu, kx)
	a = m.M
	if aS == ej {
		goto b2
	}
	el = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < el {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = el + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aS
	T = aS
b4:
	kB = *(*int32)(unsafe.Add(a, uint32(T)+4))
	kC = m.G22
	if kB == kC {
		goto b5
	}
	aT = T
	av = 0
	es = b + 116
	et = -2147483648
b6:
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eu
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = av
	bM = Fn5898(m, aT, es, et)
	a = m.M
	if av == eu {
		goto H
	}
	ev = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ev {
		goto H
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ew
	if ew != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
H:
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ey {
		goto aB
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ez
	if ez != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	if bM != 0 {
		goto b7
	}
	i = ex
	j = 1376
	goto a
aC:
	if 1073741823 < ct {
		goto aD
	}
	ei = ct + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ei
	if ei != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	ku = m.G5
	if aR == ku {
		goto G
	}
	goto f
b8:
	eh = m.Env.PyErr_Occurred(m)
	a = m.M
	if eh == 0 {
		goto b9
	}
	kq = m.G17
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	ks = m.Env.PyErr_GivenExceptionMatches(m, eh, kr)
	a = m.M
	if ks == 0 {
		goto at
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b9:
	cs = Fn5908(m, cr)
	a = m.M
	if cs == 0 {
		goto at
	}
	kt = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = kt
	aR = cs
	goto aC
ca:
	eg = ed + 1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eg
	ct = eg
	aR = aQ
	goto aC
cb:
	if aa == 0 {
		goto e
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ee {
		goto e
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ef
	if ef != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto e
I:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = au
	eb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eb {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = eb + 1
cc:
	ec = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[101])))
	cr = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[107])))
	kl = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	aQ = m.Env.X_PyDict_GetItem_KnownHash(m, kk, cr, kl)
	a = m.M
	if aQ == 0 {
		goto b8
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if ed < 1073741824 {
		goto ca
	}
	km = m.G5
	if aQ == km {
		goto G
	}
	goto f
ap:
	if l2 != 1 {
		goto bN
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l1)))
	ea = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < ea {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = ea + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bI
	f = bI
	goto I
aq:
	kf = m.G1
	kg = Fn5962(m, l3, l1+l2<<2, b+112, b+108, l2, cp, kf+40421)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if kg < 0 {
		goto cb
	}
	if l2 != 0 {
		f = aa
		goto I
	}
	if aa != 0 {
		f = aa
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	bH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bH + 40421
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bH + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bH + 104795
	kh = m.G13
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	kj = m.Env.PyErr_Format(m, ki, bH+104387, b+80)
	a = m.M
	goto e
bM:
	cq = *(*int32)(unsafe.Add(a, uint32(l1)))
	d9 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < d9 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = d9 + 1
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cq
	goto aq
aD:
	kv = m.G5
	if aR != kv {
		goto f
	}
	goto G
b2:
	em = m.Env.PyErr_Occurred(m)
	a = m.M
	if em == 0 {
		goto aE
	}
	ky = m.G17
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	kA = m.Env.PyErr_GivenExceptionMatches(m, em, kz)
	a = m.M
	if kA != 0 {
		goto cf
	}
	en = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = en
	i = en
	j = 1376
	goto a
aE:
	cv = Fn5908(m, cu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cv
	if cv != 0 {
		T = cv
		goto b4
	}
	i = 0
	j = 1376
	goto a
cf:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aE
b5:
	bK = *(*int32)(unsafe.Add(a, uint32(T)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(T)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < eo {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = eo + 1
cg:
	ep = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < ep {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = ep + 1
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bL
	eq = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eq {
		goto aF
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = er
	if er != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aF:
	aT = bL
	av = bK
	es = b + 112
	et = 1
	goto b6
b7:
	eA = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < eA {
		goto f
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = eB
	if eB != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
	goto f
au:
	i = 0
	j = 1378
	goto a
J:
	jG = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < jG {
		goto aG
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = jH
	if jH != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
aG:
	jI = 0
	am = dS
	an = dT
	ao = dU
	ap = dV
	aq = jI
	ar = dW
	as = dX
	at = dY
	G = dZ
	H = jI
	goto d
K:
	bw = 0
	dS = f
	bx = dP
	dT = dQ
	dU = bw
	dV = bw
	dW = dR
	dX = bw
	dY = bw
	dZ = bw
	goto J
aH:
	dP = jE
	dQ = 0
	dR = jF
	goto K
bO:
	eF = m.Env.PyErr_Occurred(m)
	a = m.M
	if eF == 0 {
		goto aI
	}
	kF = m.G17
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	kH = m.Env.PyErr_GivenExceptionMatches(m, eF, kG)
	a = m.M
	if kH != 0 {
		goto ci
	}
	eG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eG
	dP = k
	dQ = eG
	dR = 1378
	goto K
aI:
	cx = Fn5908(m, cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cx
	if cx != 0 {
		r = cx
		goto bQ
	}
	jE = k
	jF = 1378
	goto aH
ci:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aI
az:
	al = 0
	dH = aw
	dI = al
	dJ = al
	dK = al
	dL = al
	dM = al
	dN = al
	dO = al
	goto aA
aJ:
	aO = 0
	dH = jC
	dI = aO
	dJ = aO
	dK = aO
	dL = aO
	dM = aO
	dN = jD
	dO = aO
	goto aA
i:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aN
	i = aN
	j = bv
	goto a
cj:
	cj = 0
	Fn5974(m, aM, cj)
	a = m.M
	jA = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < jA {
		aN = cj
		bv = ci
		goto i
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = jB
	if jB != 0 {
		aN = cj
		bv = ci
		goto i
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	i = cj
	j = ci
	goto a
aK:
	jz = 0
	C = jz
	D = jx
	E = jz
	F = jy
	goto b
aL:
	ak = m.Env.PyDict_New(m)
	a = m.M
	if ak != 0 {
		goto ck
	}
	i = 0
	j = 1393
	goto a
aM:
	i = 0
	j = 1396
	goto a
aN:
	bt = 0
	if dA == bt {
		am = dz
		an = dB
		ao = dC
		ap = dD
		aq = bt
		ar = dE
		as = dF
		at = dG
		G = bt
		H = bt
		goto d
	}
	dS = dz
	bx = dA
	dT = dB
	dU = dC
	dV = dD
	dW = dE
	dX = dF
	dY = dG
	dZ = bt
	goto J
bU:
	kQ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	kR = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aX = kQ - kR
	goto aw
aO:
	eP = 0
	if eP <= cF {
		aY = cF
		goto o
	}
	bN = 0
	dz = f
	dA = k
	dB = bN
	dC = bN
	dD = bN
	dE = 1378
	dF = eP
	dG = bN
	goto aN
av:
	kO = m.Env.PyObject_RichCompare(m, k, r, int32(4))
	a = m.M
	kP = Fn5977(m, kO)
	a = m.M
	cF = kP
	goto aO
bR:
	kM = m.G23
	if eH != kM {
		goto av
	}
	kN = Fn6087(m, k, r)
	a = m.M
	cF = kN
	goto aO
bS:
	eI = 3
	cA = aV & eI
	eJ = cz & eI
	if !(uint32(cA) <= uint32(eJ)) {
		bO = -1
		goto E
	}
	if !(uint32(eJ) <= uint32(cA)) {
		bO = 1
		goto E
	}
	eK = 3
	eL = int32(uint32(aV) >> (uint(eK) % 32))
	eM = (eL - int32(uint32(cz)>>(uint(eK)%32))) * (1 - cA)
	if eM != 0 {
		bO = eM
		goto E
	}
	aW = eL
	goto bT
bW:
	eQ = 0 - aX
	goto bX
bY:
	fi = 0
	fj = 1389
	lk = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[108])))
	fk = m.Env.PySequence_Contains(m, f, ll)
	a = m.M
	if fk < fi {
		i = fi
		j = fj
		goto a
	}
	if fk == 1 {
		goto cl
	}
	fl = 0
	lm = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[109])))
	fm = m.Env.PySequence_Contains(m, f, ln)
	a = m.M
	if fm < fl {
		i = fl
		j = fj
		goto a
	}
	if fm != 1 {
		goto cm
	}
cl:
	fn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fn
	fo = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[101])))
	cK = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[103])))
	lp = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	a2 = m.Env.X_PyDict_GetItem_KnownHash(m, lo, cK, lp)
	a = m.M
	if a2 == fn {
		goto cn
	}
	fp = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fp {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = fp + 1
co:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a2
	Z = a2
	goto aL
aP:
	if 1073741823 < cH {
		v = bQ
		goto F
	}
	eX = cH + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eX
	if eX != 0 {
		v = bQ
		goto F
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	v = bQ
	goto F
bZ:
	kX = m.G24
	if cG != kX {
		goto cp
	}
	kY = m.G24
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)+44))
	k0 = m.T0[kZ].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	bP = k0
aQ:
	if bP == 0 {
		jC = aw
		jD = o
		goto aJ
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(o)))
	cH = k8
	bQ = bP
	goto aP
b0:
	eW = eV + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = eW
	cH = eW
	bQ = o
	goto aP
cp:
	k1 = m.G23
	if cG == k1 {
		k2 = m.G23
		k3 = *(*int32)(unsafe.Add(a, uint32(k2)+44))
		k4 = m.T0[k3].(func(*base.Module, int32) int32)(m, o)
		a = m.M
		bP = k4
		goto aQ
	}
	k5 = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[110])))
	k7 = m.Env.PyObject_Format(m, o, k6)
	a = m.M
	bP = k7
	goto aQ
b1:
	e0 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < e0 {
		goto aR
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = e1
	if e1 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aR:
	e2 = 0
	lc = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[111])))
	le = m.Env.PyDict_SetItem(m, ab, ld, ax)
	a = m.M
	if le < e2 {
		jC = e2
		jD = ax
		goto aJ
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < e3 {
		goto aS
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = e4
	if e4 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aS:
	lf = *(*int32)(unsafe.Add(a, uint32(U)+4))
	lg = m.G22
	if lf == lg {
		goto cq
	}
	lh = *(*int32)(unsafe.Add(a, uint32(b)+172))
	a1 = 0
	ac = lh
	bR = b + 112 | 4
	bS = -2147483645
L:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a1
	e9 = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = li
	lj = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = lj
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ab
	aA = Fn5898(m, ac, bR, bS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aA
	Fn5883(m, a1)
	a = m.M
	fa = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fa {
		goto aT
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fb
	if fb != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aT:
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fd {
		goto aU
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fe
	if fe != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aU:
	ff = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ff
	if aA == ff {
		i = fc
		j = aZ
		goto a
	}
	bT = 0
	Fn5974(m, aA, bT)
	a = m.M
	fg = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fg {
		aN = bT
		bv = aZ
		goto i
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fh
	if fh != 0 {
		aN = bT
		bv = aZ
		goto i
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	aN = bT
	bv = aZ
	goto i
cq:
	az = *(*int32)(unsafe.Add(a, uint32(U)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	e5 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < e5 {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = e5 + 1
cr:
	e6 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < e6 {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = e6 + 1
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = az
	cI = 4
	cJ = b + 112
	e7 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < e7 {
		a1 = a0
		ac = az
		bR = cJ
		bS = cI
		goto L
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = e8
	if e8 != 0 {
		a1 = a0
		ac = az
		bR = cJ
		bS = cI
		goto L
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	a1 = a0
	ac = az
	bR = cJ
	bS = cI
	goto L
cm:
	fs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fs
	ft = m.G1
	lt = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[101])))
	cM = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[114])))
	lu = *(*int32)(unsafe.Add(a, uint32(cM)+12))
	a3 = m.Env.X_PyDict_GetItem_KnownHash(m, lt, cM, lu)
	a = m.M
	if a3 == fs {
		goto ct
	}
	fu = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fu {
		I = a3
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = fu + 1
	I = a3
aV:
	ly = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[115])))
	lz = *(*int32)(unsafe.Add(a, uint32(I)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(lz)+72))
	if fy == 0 {
		goto cu
	}
	lA = m.T0[fy].(func(*base.Module, int32, int32) int32)(m, I, fx)
	a = m.M
	w = lA
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = w
	if w != 0 {
		goto cw
	}
	jE = I
	jF = 1396
	goto aH
cn:
	fq = m.Env.PyErr_Occurred(m)
	a = m.M
	if fq == 0 {
		goto aW
	}
	lq = m.G17
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	ls = m.Env.PyErr_GivenExceptionMatches(m, fq, lr)
	a = m.M
	if ls != 0 {
		goto cx
	}
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fr
	i = fr
	j = 1390
	goto a
aW:
	cL = Fn5908(m, cK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cL
	if cL != 0 {
		Z = cL
		goto aL
	}
	i = 0
	j = 1390
	goto a
cx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aW
ct:
	fv = m.Env.PyErr_Occurred(m)
	a = m.M
	if fv == 0 {
		goto cy
	}
	lv = m.G17
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	lx = m.Env.PyErr_GivenExceptionMatches(m, fv, lw)
	a = m.M
	if lx == 0 {
		goto aM
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cy:
	fw = Fn5908(m, cM)
	a = m.M
	if fw == 0 {
		goto aM
	}
	I = fw
	goto aV
cu:
	lB = m.Env.PyObject_GetAttr(m, I, fx)
	a = m.M
	w = lB
	goto cv
cw:
	fz = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fz {
		goto aX
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fA
	if fA != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aX:
	lC = *(*int32)(unsafe.Add(a, uint32(w)+4))
	lD = m.G22
	if lC == lD {
		goto cz
	}
	aB = 0
	fF = b + 116
	fG = -2147483647
	a4 = w
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aB
	c = Fn5898(m, a4, fF, fG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c
	if aB == 0 {
		goto M
	}
	fH = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fH {
		goto M
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fI
	if fI != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
M:
	fJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fK {
		goto aY
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fL
	if fL != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	if c != 0 {
		goto cB
	}
	jx = fJ
	jy = 1396
	goto aK
cz:
	bU = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(w)+8))
	fB = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < fB {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = fB + 1
cC:
	fC = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < fC {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = fC + 1
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bV
	fD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fD {
		goto aZ
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fE
	if fE != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aZ:
	aB = bU
	fF = b + 112
	fG = 2
	a4 = bV
	goto cA
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	lE = m.G5
	fM = *(*int32)(unsafe.Add(a, uint32(lE)))
	if 1073741823 < fM {
		goto cE
	}
	lF = m.G5
	*(*int32)(unsafe.Add(a, uint32(lF))) = fM + 1
cE:
	lG = m.G12
	if c == lG {
		goto a0
	}
	lH = m.G11
	if c == lH {
		goto a0
	}
	lI = m.G5
	if c != lI {
		goto cF
	}
a0:
	lJ = m.G12
	fP = base.B2i32(c == lJ)
cG:
	lL = m.G5
	if fP != 0 {
		goto cH
	}
	fQ = 0
	ae = fQ
	af = fQ
	g = lL
	q = f
cI:
	gz = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gz {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = gz + 1
cJ:
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c3
	mu = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = q
	gA = m.Env.PyObject_VectorcallMethod(m, mv, b+112, int32(-2147483647), c3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gB {
		V = gA
		goto cK
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gC
	if gC != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
cL:
	mw = *(*int32)(unsafe.Add(a, uint32(b)+168))
	V = mw
cK:
	if V != 0 {
		goto cM
	}
	d0 = q
	d1 = c
	d2 = g
	d3 = ae
	d4 = 1402
	d5 = c3
	d6 = af
	goto D
cF:
	fN = 0
	fO = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	lK = m.G5
	if fN <= fO {
		fP = fO
		goto cG
	}
	C = c
	D = lK
	E = fN
	F = 1398
	goto b
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c
	fR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fR {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fR + 1
cN:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a5
	lM = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	d = m.Env.PyObject_VectorcallMethod(m, lN, b+112, int32(-2147483647), a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d
	fS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fS {
		goto a1
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fT
	if fT != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a1:
	fU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fU
	ad = 1399
	lO = m.G5
	if d == fU {
		C = c
		D = lO
		E = a5
		F = ad
		goto b
	}
	fV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	lP = m.G32
	if fV == lP {
		goto cO
	}
	lQ = m.G37
	if fV != lQ {
		goto cP
	}
	fW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fW != 3 {
		a8 = fW
		goto a2
	}
	fX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(fX)))
	fY = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fY {
		cN = fX
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = fY + 1
	lR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cN = lR
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	fZ = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fZ {
		f0 = cN
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = fZ + 1
	lS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f0 = lS
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a7
	cO = *(*int32)(unsafe.Add(a, uint32(f0)+8))
	f1 = *(*int32)(unsafe.Add(a, uint32(cO)))
	if f1 <= 1073741823 {
		f8 = f1
		f9 = a6
		ga = a7
		cR = cO
		goto a3
	}
	cS = a6
	cT = a7
	cU = cO
a4:
	gb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gb {
		goto a5
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gc
	if gc != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	s = cS
	aC = cT
	c0 = cU
cS:
	gn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gn
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gn
	gp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gp {
		goto a6
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gq
	if gq != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a6:
	mm = m.G12
	if s == mm {
		goto a7
	}
	mn = m.G11
	if s == mn {
		goto a7
	}
	mo = m.G5
	if s != mo {
		goto cT
	}
a7:
	mp = m.G12
	gt = base.B2i32(s == mp)
cU:
	if gt == 0 {
		goto cV
	}
	gu = *(*int32)(unsafe.Add(a, uint32(s)))
	if gu < 1073741824 {
		gw = gu
		c1 = s
		goto a8
	}
	c2 = s
a9:
	mr = m.G5
	gx = *(*int32)(unsafe.Add(a, uint32(mr)))
	if 1073741823 < gx {
		goto ba
	}
	ms = m.G5
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(ms))) = gy
	if gy != 0 {
		goto ba
	}
	mt = m.G5
	m.Env.X_Py_Dealloc(m, mt)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	ae = s
	af = aC
	g = c2
	q = c0
	goto cI
cP:
	l7 = m.G5
	p = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if p == 0 {
		C = c
		D = l7
		E = a5
		F = ad
		goto b
	}
	gd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gd {
		goto bb
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ge
	if ge != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bb:
	gf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gf
	l8 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(l8)+112))
	cV = m.T0[bW].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cV
	l9 = m.G1
	if cV != 0 {
		goto cW
	}
	cY = gf
	cZ = l9 + 21106
bc:
	gk = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gk {
		goto bd
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gl
	if gl != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bd:
	gm = 0
	mf = m.G5
	mg = Fn5975(m)
	a = m.M
	if mg != 0 {
		C = c
		D = mf
		E = gm
		F = ad
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cY
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cZ
	mh = m.G1
	mi = m.G26
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	mk = m.Env.PyErr_Format(m, mj, mh+41674, b+32)
	a = m.M
	ml = m.G5
	C = c
	D = ml
	E = gm
	F = ad
	goto b
a3:
	*(*int32)(unsafe.Add(a, uint32(cR))) = f8 + 1
	cS = f9
	cT = ga
	cU = cR
	goto a4
cX:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a9
	f5 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < f5 {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = f5 + 1
cY:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ba
	f6 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < f6 {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = f6 + 1
cZ:
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	f7 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741824 <= f7 {
		cS = a9
		cT = ba
		cU = cQ
		goto a4
	}
	f8 = f7
	f9 = a9
	ga = ba
	cR = cQ
	goto a3
a2:
	if a8 < 4 {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	lT = m.G1
	lU = m.G26
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	lW = m.Env.PyErr_Format(m, lV, lT+104471, b)
	a = m.M
	lX = m.G5
	C = c
	D = lX
	E = a5
	F = ad
	goto b
cO:
	f2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f2 == 3 {
		goto cX
	}
	a8 = f2
	goto a2
c0:
	cP = 0
	lY = m.G5
	if a8 < cP {
		C = c
		D = lY
		E = cP
		F = ad
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a8
	f3 = m.G1
	if a8 == 1 {
		goto c1
	}
	f4 = 21106
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f3 + f4
	lZ = m.G26
	l4 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	l5 = m.Env.PyErr_Format(m, l4, f3+41674, b+16)
	a = m.M
	l6 = m.G5
	C = c
	D = l6
	E = cP
	F = ad
	goto b
c1:
	f4 = 104795
	goto c2
cW:
	cW = m.T0[bW].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cW
	ma = m.G1
	if cW == 0 {
		cY = 1
		cZ = ma + 104795
		goto bc
	}
	mb = m.G1
	cX = m.T0[bW].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if cX == 0 {
		cY = 2
		cZ = mb + 21106
		goto bc
	}
	gg = 0
	mc = m.T0[bW].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	md = Fn5976(m, mc, 3)
	a = m.M
	me = m.G5
	if !(gg <= md) {
		gh = 0
		dS = f
		bx = cX
		dT = c
		dU = me
		dV = gg
		dW = 1399
		dX = gh
		dY = gh
		dZ = p
		goto J
	}
	gi = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gi {
		goto be
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gj
	if gj != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
be:
	s = cV
	aC = cW
	c0 = cX
	goto cS
cT:
	gr = 0
	gs = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	mq = m.G5
	if gr <= gs {
		gt = gs
		goto cU
	}
	d0 = c0
	d1 = c
	d2 = mq
	d3 = s
	d4 = 1400
	d5 = gr
	d6 = aC
	goto D
a8:
	*(*int32)(unsafe.Add(a, uint32(c1))) = gw + 1
	c2 = c1
	goto a9
cV:
	gv = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gv {
		c2 = aC
		goto a9
	}
	gw = gv
	c1 = aC
	goto a8
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	ag = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	mx = *(*int32)(unsafe.Add(a, uint32(ag)+92))
	c4 = mx
c3:
	ah = *(*int32)(unsafe.Add(a, uint32(c4)))
	if ah == 0 {
		goto c4
	}
	my = m.G5
	if ah != my {
		goto c5
	}
c4:
	gD = *(*int32)(unsafe.Add(a, uint32(c4)+4))
	if gD != 0 {
		c4 = gD
		goto c3
	}
	c5 = 0
	aD = c5
	J = c5
	K = c5
c6:
	gG = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[101])))
	c7 = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[107])))
	mB = *(*int32)(unsafe.Add(a, uint32(c7)+12))
	bb = m.Env.X_PyDict_GetItem_KnownHash(m, mA, c7, mB)
	a = m.M
	if bb == 0 {
		goto c7
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gH {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = gH + 1
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bb
	ai = bb
c9:
	mF = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[118])))
	mG = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	gK = *(*int32)(unsafe.Add(a, uint32(mG)+72))
	if gK == 0 {
		goto da
	}
	mH = m.T0[gK].(func(*base.Module, int32, int32) int32)(m, ai, gJ)
	a = m.M
	x = mH
db:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = x
	if x == 0 {
		goto c
	}
	gL = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gL {
		goto bf
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gM
	if gM != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bf:
	mJ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	mK = m.G22
	if mJ == mK {
		goto dc
	}
	bc = x
	y = 0
	gR = b + 116
	gS = -2147483647
dd:
	mL = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = mL
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	mM = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = W
	if W == 0 {
		goto de
	}
	gT = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gT {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = gT + 1
df:
	gU = m.Env.PyObject_Vectorcall(m, bc, gR, gS, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gU
	if y == 0 {
		goto N
	}
	gV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gV {
		goto N
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gW
	if gW != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
N:
	gX = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gX {
		goto bg
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gY
	if gY != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	gZ = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gZ {
		goto bh
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = g0
	if g0 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bh:
	g1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = g1
	l = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if gU == g1 {
		goto dg
	}
	if J == 0 {
		goto O
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < g2 {
		goto O
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = g3
	if g3 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
O:
	if aD == 0 {
		goto P
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < g4 {
		goto P
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = g5
	if g5 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
P:
	if K == 0 {
		goto Q
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < g6 {
		goto Q
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = g7
	if g7 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
Q:
	mN = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[120])))
	mO = *(*int32)(unsafe.Add(a, uint32(l)+4))
	g9 = *(*int32)(unsafe.Add(a, uint32(mO)+72))
	if g9 == 0 {
		goto dh
	}
	mP = m.T0[g9].(func(*base.Module, int32, int32) int32)(m, l, g8)
	a = m.M
	t = mP
di:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = t
	if t != 0 {
		goto dj
	}
	h2 = 0
	am = q
	an = c
	ao = g
	ap = ae
	aq = l
	ar = 1411
	as = V
	at = af
	G = h2
	H = h2
	goto d
c5:
	gE = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gE {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = gE + 1
dk:
	c6 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	gF = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < gF {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = gF + 1
dl:
	mz = m.Env.PyException_GetTraceback(m, ah)
	a = m.M
	aD = ah
	J = c6
	K = mz
	goto c6
p:
	ja = *(*int32)(unsafe.Add(a, uint32(ag)+92))
	cf = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = aD
	if cf == 0 {
		goto R
	}
	jb = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < jb {
		goto R
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = jc
	if jc != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
R:
	if J == 0 {
		goto S
	}
	jd = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < jd {
		goto S
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = je
	if je != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
S:
	if K == 0 {
		goto T
	}
	jf = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < jf {
		goto T
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = jg
	if jg != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
T:
	dz = q
	dA = cd
	dB = c
	dC = g
	dD = ae
	dE = ce
	dF = V
	dG = af
	goto aN
bi:
	cd = 0
	ce = 1406
	goto p
g:
	bp = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b7
	if R == b7 {
		goto U
	}
	iG = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < iG {
		goto U
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = iH
	if iH != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
U:
	if O == 0 {
		goto V
	}
	iI = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < iI {
		goto V
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = iJ
	if iJ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
V:
	if P == 0 {
		goto W
	}
	iK = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < iK {
		goto W
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = iL
	if iL != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
W:
	if Q == 0 {
		goto X
	}
	iM = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < iM {
		goto X
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = iN
	if iN != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
X:
	iO = *(*int32)(unsafe.Add(a, uint32(bp)+92))
	S = *(*int32)(unsafe.Add(a, uint32(iO)))
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(iO))) = dw
	if S == dw {
		goto dm
	}
	nR = m.G5
	if S != nR {
		goto dn
	}
dm:
	if S == 0 {
		goto Y
	}
	iP = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < iP {
		goto Y
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = iQ
	if iQ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
Y:
	iT = 0
	br = iT
	bs = iT
	iU = dw
do:
	Fn6057(m, bp, b+148, b+144, b+140)
	a = m.M
	iV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < iV {
		goto bj
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = iW
	if iW != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bj:
	iX = *(*int32)(unsafe.Add(a, uint32(bp)+92))
	b8 = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = iU
	if b8 == 0 {
		goto Z
	}
	iY = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < iY {
		goto Z
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = iZ
	if iZ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
Z:
	if bs == 0 {
		goto aa
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < i0 {
		goto aa
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = i1
	if i1 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
aa:
	if br == 0 {
		goto ab
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < i2 {
		goto ab
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = i3
	if i3 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
ab:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+140))
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ca == 0 {
		goto bk
	}
	nS = *(*int32)(unsafe.Add(a, uint32(ca)+20))
	if nS == aK {
		goto bk
	}
	nT = m.Env.PyException_SetTraceback(m, ca, aK)
	a = m.M
bk:
	cb = *(*int32)(unsafe.Add(a, uint32(bp)+88))
	*(*int32)(unsafe.Add(a, uint32(bp)+88)) = ca
	if cb == 0 {
		goto ac
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < i4 {
		goto ac
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = i5
	if i5 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
ac:
	if b9 == 0 {
		goto ad
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < i6 {
		goto ad
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = i7
	if i7 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
ad:
	if aK == 0 {
		goto ae
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < i8 {
		goto ae
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = i9
	if i9 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
ae:
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cc
	cd = cc
	ce = aJ
	goto p
j:
	dv = 0
	O = dv
	P = bn
	Q = dv
	aJ = bo
	R = dv
	goto g
bl:
	bn = 0
	bo = 1407
	goto j
af:
	ij = 0
	u = Fn6058(m, aj, ij, ij)
	a = m.M
	if u != 0 {
		goto dp
	}
	O = aj
	P = 0
	Q = n
	aJ = bh
	R = A
	goto g
dh:
	ns = m.Env.PyObject_GetAttr(m, l, g8)
	a = m.M
	t = ns
	goto di
c:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bZ == 0 {
		goto ag
	}
	hh = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < hh {
		goto ag
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = hi
	if hi != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
ag:
	X = *(*int32)(unsafe.Add(a, uint32(ag)+88))
	da = 0
	*(*int32)(unsafe.Add(a, uint32(ag)+88)) = da
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = da
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = da
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = X
	if X != 0 {
		goto dq
	}
	hj = 0
	L = hj
	e = hj
ah:
	hm = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[101])))
	db = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[107])))
	mR = *(*int32)(unsafe.Add(a, uint32(db)+12))
	bd = m.Env.X_PyDict_GetItem_KnownHash(m, mQ, db, mR)
	a = m.M
	if bd == 0 {
		goto dr
	}
	hn = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < hn {
		N = bd
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = hn + 1
	N = bd
bm:
	mV = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[121])))
	mW = *(*int32)(unsafe.Add(a, uint32(N)+4))
	hr = *(*int32)(unsafe.Add(a, uint32(mW)+72))
	if hr == 0 {
		goto ds
	}
	mX = m.T0[hr].(func(*base.Module, int32, int32) int32)(m, N, hq)
	a = m.M
	h = mX
dt:
	if h != 0 {
		goto du
	}
	cd = N
	ce = 1406
	goto p
bn:
	m.Env.X_Py_Dealloc(m, hg)
	a = m.M
	goto c
dg:
	if l == 0 {
		goto c
	}
	he = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < he {
		goto c
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hf
	if hf != 0 {
		goto c
	}
	hg = l
	goto bn
h:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bY == 0 {
		goto c
	}
	hc = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < hc {
		goto c
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = hd
	if hd == 0 {
		hg = bY
		goto bn
	}
	goto c
c7:
	gI = m.Env.PyErr_Occurred(m)
	a = m.M
	if gI == 0 {
		goto bo
	}
	mC = m.G17
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	mE = m.Env.PyErr_GivenExceptionMatches(m, gI, mD)
	a = m.M
	if mE != 0 {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	goto h
bo:
	c8 = Fn5908(m, c7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c8
	if c8 == 0 {
		goto h
	}
	ai = c8
	goto c9
dv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bo
da:
	mI = m.Env.PyObject_GetAttr(m, ai, gJ)
	a = m.M
	x = mI
	goto db
dc:
	bX = *(*int32)(unsafe.Add(a, uint32(x)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	gN = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < gN {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = gN + 1
dw:
	gO = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < gO {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = gO + 1
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bX
	gP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gP {
		goto bp
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gQ
	if gQ != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bp:
	bc = bX
	y = c9
	gR = b + 112
	gS = 2
	goto dd
de:
	if y == 0 {
		goto h
	}
	ha = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ha {
		goto h
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hb
	if hb != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto h
dq:
	aE = *(*int32)(unsafe.Add(a, uint32(X)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aE
	hk = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < hk {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = hk + 1
dy:
	aF = *(*int32)(unsafe.Add(a, uint32(X)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aF
	if aF == 0 {
		L = 0
		e = aE
		goto ah
	}
	hl = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < hl {
		L = aF
		e = aE
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = hl + 1
	L = aF
	e = aE
	goto ah
dr:
	ho = m.Env.PyErr_Occurred(m)
	a = m.M
	if ho == 0 {
		goto dz
	}
	mS = m.G17
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	mU = m.Env.PyErr_GivenExceptionMatches(m, ho, mT)
	a = m.M
	if mU == 0 {
		goto bi
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dz:
	hp = Fn5908(m, db)
	a = m.M
	if hp == 0 {
		goto bi
	}
	N = hp
	goto bm
ds:
	mY = m.Env.PyObject_GetAttr(m, N, hq)
	a = m.M
	h = mY
	goto dt
du:
	hs = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hs {
		goto bq
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ht
	if ht != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bq:
	if e == h {
		b1 = 1
		goto q
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)+84))
	if -1 < m0 {
		goto ai
	}
	m1 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if m1&64 == 0 {
		goto ai
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	hu = *(*int32)(unsafe.Add(a, uint32(m2)+84))
	if -1 < hu {
		goto br
	}
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if m3&64 == 0 {
		goto br
	}
	hv = 1
	if e == h {
		be = hv
		goto k
	}
	dc = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if dc == 0 {
		goto dA
	}
	hw = 0
	hx = *(*int32)(unsafe.Add(a, uint32(dc)+8))
	if hx < 1 {
		be = hw
		goto k
	}
	dd = dc + 16
	hy = hx
dB:
	m4 = *(*int32)(unsafe.Add(a, uint32(dd)))
	if m4 == h {
		goto dC
	}
	hz = hy + -1
	if hz == 0 {
		be = hw
		goto k
	}
	dd = dd + 4
	hy = hz
	goto dB
q:
	hJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < hJ {
		goto bs
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = hK
	if hK != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bs:
	if X == 0 {
		goto bt
	}
	nd = *(*int32)(unsafe.Add(a, uint32(X)+20))
	if nd == L {
		goto bt
	}
	ne = m.Env.PyException_SetTraceback(m, X, L)
	a = m.M
bt:
	b2 = *(*int32)(unsafe.Add(a, uint32(ag)+88))
	*(*int32)(unsafe.Add(a, uint32(ag)+88)) = X
	if b2 == 0 {
		goto aj
	}
	hL = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < hL {
		goto aj
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = hM
	if hM != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
aj:
	if e == 0 {
		goto ak
	}
	hN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hN {
		goto ak
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hO
	if hO != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ak:
	if L == 0 {
		goto al
	}
	hP = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hP {
		goto al
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = hQ
	if hQ != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
al:
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b3
	if b1 != 0 {
		goto dD
	}
	cd = b3
	ce = 1405
	goto p
ai:
	nc = m.Env.PyErr_GivenExceptionMatches(m, e, h)
	a = m.M
	b1 = nc
	goto q
br:
	if hu&67108864 == 0 {
		goto ai
	}
	df = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 1 <= df {
		goto dE
	}
	dl = 0
bu:
	b1 = dl
	goto q
bv:
	b1 = hB
	goto q
k:
	hB = be
	goto bv
dA:
	de = e
dF:
	if de == 0 {
		goto dG
	}
	hA = *(*int32)(unsafe.Add(a, uint32(de)+128))
	if hA != h {
		de = hA
		goto dF
	}
	be = hv
	goto k
dC:
	hB = 1
	goto bv
dG:
	m5 = m.G19
	be = base.B2i32(h == m5)
	goto k
dE:
	dg = h + 16
	hC = df
dH:
	m6 = *(*int32)(unsafe.Add(a, uint32(dg)))
	if e == m6 {
		goto dI
	}
	hD = hC + -1
	if hD != 0 {
		dg = dg + 4
		hC = hD
		goto dH
	}
	dh = 0
dJ:
	aG = *(*int32)(unsafe.Add(a, uint32(h+16+dh<<2)))
	m7 = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)+84))
	if -1 < m8 {
		goto l
	}
	m9 = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+87)))
	if m9&64 == 0 {
		goto l
	}
	b0 = 1
	if e == aG {
		bf = b0
		goto m
	}
	di = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if di == 0 {
		goto dK
	}
	hE = *(*int32)(unsafe.Add(a, uint32(di)+8))
	if hE < 1 {
		goto l
	}
	dj = di + 16
	hF = hE
dL:
	na = *(*int32)(unsafe.Add(a, uint32(dj)))
	if na == aG {
		bf = b0
		goto m
	}
	hG = hF + -1
	if hG == 0 {
		goto l
	}
	dj = dj + 4
	hF = hG
	goto dL
dI:
	dl = 1
	goto bu
m:
	dl = bf
	goto bu
dM:
	bf = 0
	goto m
l:
	hI = dh + 1
	if hI != df {
		dh = hI
		goto dJ
	}
	goto dM
dK:
	dk = e
dN:
	if dk == 0 {
		goto dO
	}
	hH = *(*int32)(unsafe.Add(a, uint32(dk)+128))
	if hH != aG {
		dk = hH
		goto dN
	}
	bf = b0
	goto m
dO:
	nb = m.G19
	if aG == nb {
		bf = b0
		goto m
	}
	goto l
dD:
	hR = m.G1
	Fn5905(m, hR+40367, 1405, hR+1278)
	a = m.M
	Fn6057(m, ag, b+164, b+172, b+168)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+172))
	hS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hS {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = hS + 1
dP:
	hT = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[101])))
	dm = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[103])))
	ng = *(*int32)(unsafe.Add(a, uint32(dm)+12))
	bg = m.Env.X_PyDict_GetItem_KnownHash(m, nf, dm, ng)
	a = m.M
	if bg == 0 {
		goto dQ
	}
	hU = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < hU {
		n = bg
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = hU + 1
	n = bg
bw:
	bh = 1408
	hX = 0
	A = m.Env.PyDict_New(m)
	a = m.M
	if A != 0 {
		goto dR
	}
	hY = 0
	O = hY
	P = hX
	Q = n
	aJ = bh
	R = hY
	goto g
dQ:
	hV = m.Env.PyErr_Occurred(m)
	a = m.M
	if hV == 0 {
		goto dS
	}
	nh = m.G17
	ni = *(*int32)(unsafe.Add(a, uint32(nh)))
	nj = m.Env.PyErr_GivenExceptionMatches(m, hV, ni)
	a = m.M
	if nj == 0 {
		goto bl
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dS:
	hW = Fn5908(m, dm)
	a = m.M
	if hW == 0 {
		goto bl
	}
	n = hW
	goto bw
dR:
	aH = *(*int32)(unsafe.Add(a, uint32(z)+4))
	nk = m.G58
	if aH == nk {
		goto r
	}
	nl = m.G59
	if aH == nl {
		goto r
	}
	nm = m.G28
	if aH == nm {
		goto r
	}
	nn = m.G53
	if aH == nn {
		goto r
	}
	no = m.G17
	if aH != no {
		goto dT
	}
r:
	b4 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	hZ = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < hZ {
		aj = b4
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = hZ + 1
	aj = b4
	goto af
dT:
	np = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[122])))
	h1 = *(*int32)(unsafe.Add(a, uint32(aH)+72))
	if h1 == 0 {
		goto dU
	}
	nq = m.T0[h1].(func(*base.Module, int32, int32) int32)(m, z, h0)
	a = m.M
	dn = nq
dV:
	if dn != 0 {
		aj = dn
		goto af
	}
	O = 0
	P = hX
	Q = n
	aJ = bh
	R = A
	goto g
dU:
	nr = m.Env.PyObject_GetAttr(m, z, h0)
	a = m.M
	dn = nr
	goto dV
dj:
	h3 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < h3 {
		goto bx
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = h4
	if h4 != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bx:
	h5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = h5
	nt = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[123])))
	if nu == h5 {
		goto by
	}
	nv = m.G5
	if t != nv {
		goto by
	}
	h6 = 0
	nw = m.G52
	nx = *(*int32)(unsafe.Add(a, uint32(nw)))
	Fn5974(m, nx, h6)
	a = m.M
	ny = m.G5
	do = 1412
	dp = ny
	dq = h6
bz:
	am = q
	an = c
	ao = g
	ap = ae
	aq = l
	ar = do
	as = dp
	at = af
	G = dq
	H = 0
	goto d
by:
	nz = m.G12
	if g == nz {
		goto bA
	}
	nA = m.G11
	if g == nA {
		goto bA
	}
	nB = m.G5
	if g != nB {
		goto dW
	}
bA:
	nC = m.G12
	h9 = base.B2i32(g == nC)
dX:
	if h9 == 0 {
		goto dY
	}
	ia = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ia {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ia + 1
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = g
	aI = g
d0:
	id = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < id {
		goto bB
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ie
	if ie != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bB:
	bj = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bj
	if bj != 0 {
		goto d1
	}
	ig = 0
	am = q
	an = c
	ao = aI
	ap = ae
	aq = l
	ar = 1414
	as = t
	at = af
	G = ig
	H = ig
	goto d
dW:
	h7 = 0
	h8 = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if h7 <= h8 {
		h9 = h8
		goto dX
	}
	do = 1413
	dp = t
	dq = h7
	goto bz
dY:
	nD = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[124])))
	nE = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ic = *(*int32)(unsafe.Add(a, uint32(nE)+72))
	if ic == 0 {
		goto d2
	}
	nF = m.T0[ic].(func(*base.Module, int32, int32) int32)(m, l, ib)
	a = m.M
	B = nF
d3:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = B
	if B != 0 {
		goto d4
	}
	do = 1413
	dp = t
	dq = 0
	goto bz
d2:
	nG = m.Env.PyObject_GetAttr(m, l, ib)
	a = m.M
	B = nG
	goto d3
d4:
	bi = *(*int32)(unsafe.Add(a, uint32(B)))
	if bi < 1073741824 {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = B
am:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	aI = B
	goto d0
d5:
	*(*int32)(unsafe.Add(a, uint32(B))) = bi + 1
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = B
	if bi == 1073741823 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bi
	if bi != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto am
d1:
	ih = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ih {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = ih + 1
d6:
	*(*int32)(unsafe.Add(a, uint32(bj)+16)) = aI
	ii = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ii {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ii + 1
d7:
	*(*int32)(unsafe.Add(a, uint32(bj)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	cn = q
	by = bj
	bz = c
	aP = b
	bA = aI
	bB = ae
	bC = l
	bD = t
	bE = af
	goto ar
dp:
	ik = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ik {
		goto bC
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = il
	if il != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bC:
	nH = *(*int32)(unsafe.Add(a, uint32(u)+4))
	nI = m.G25
	if nH != nI {
		goto d8
	}
	im = *(*int32)(unsafe.Add(a, uint32(u)))
	if im <= 1073741823 {
		goto d9
	}
	Y = u
an:
	iq = 0
	nK = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[111])))
	nM = m.Env.PyDict_SetItem(m, A, nL, Y)
	a = m.M
	if nM < iq {
		O = Y
		P = iq
		Q = n
		aJ = bh
		R = A
		goto g
	}
	ir = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ir {
		goto bD
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = is
	if is != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bD:
	nN = *(*int32)(unsafe.Add(a, uint32(n)+4))
	nO = m.G22
	if nN == nO {
		goto ea
	}
	ix = -2147483645
	du = 0
	bk = n
	iy = b + 112 | 4
eb:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = du
	iz = m.G1
	nP = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = nP
	nQ = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = nQ
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = A
	bl = Fn5898(m, bk, iy, ix)
	a = m.M
	Fn5883(m, du)
	a = m.M
	iA = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < iA {
		goto bE
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = iB
	if iB != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bE:
	iC = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < iC {
		goto bF
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = iD
	if iD != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bF:
	b6 = 1407
	bm = 0
	if bl == bm {
		bn = bm
		bo = b6
		goto j
	}
	Fn5974(m, bl, z)
	a = m.M
	iE = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < iE {
		bn = bm
		bo = b6
		goto j
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = iF
	if iF != 0 {
		bn = bm
		bo = b6
		goto j
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	bn = bm
	bo = b6
	goto j
bG:
	if 1073741823 < dr {
		Y = b5
		goto an
	}
	ip = dr + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ip
	if ip != 0 {
		Y = b5
		goto an
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	Y = b5
	goto an
d8:
	io = m.Env.PyObject_Str(m, u)
	a = m.M
	if io != 0 {
		goto ec
	}
	O = 0
	P = u
	Q = n
	aJ = bh
	R = A
	goto g
d9:
	in = im + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = in
	b5 = u
	dr = in
	goto bG
ec:
	nJ = *(*int32)(unsafe.Add(a, uint32(u)))
	b5 = io
	dr = nJ
	goto bG
ea:
	ds = *(*int32)(unsafe.Add(a, uint32(n)+8))
	dt = *(*int32)(unsafe.Add(a, uint32(n)+12))
	it = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < it {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = it + 1
ed:
	iu = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < iu {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = iu + 1
ee:
	iv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < iv {
		goto bH
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = iw
	if iw != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bH:
	ix = 4
	du = dt
	bk = ds
	iy = b + 112
	goto eb
dn:
	dx = *(*int32)(unsafe.Add(a, uint32(S)+4))
	iR = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < iR {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = iR + 1
ef:
	bq = *(*int32)(unsafe.Add(a, uint32(S)+20))
	if bq != 0 {
		goto eg
	}
	dy = 0
bI:
	br = dy
	bs = dx
	iU = S
	goto do
eg:
	iS = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < iS {
		dy = bq
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = iS + 1
	dy = bq
	goto bI
ck:
	jh = 0
	ji = m.G1
	nU = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[111])))
	nV = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[125])))
	nW = m.Env.PyDict_SetItem(m, ak, nU, nV)
	a = m.M
	if !(jh <= nW) {
		dP = ak
		dQ = jh
		dR = 1393
		goto K
	}
	nX = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	nY = m.G22
	if nX == nY {
		goto eh
	}
	aL = 0
	bu = Z
	jn = b + 112 | 4
	jo = -2147483645
ei:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ak
	jp = m.G1
	nZ = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = nZ
	n0 = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = n0
	aM = Fn5898(m, bu, jn, jo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aM
	if aL == 0 {
		goto ao
	}
	jq = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < jq {
		goto ao
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = jr
	if jr != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	js = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < js {
		goto bJ
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = jt
	if jt != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bJ:
	ju = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ju {
		goto bK
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = jv
	if jv != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
bK:
	jw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = jw
	ci = 1390
	if aM != 0 {
		goto cj
	}
	jx = jw
	jy = ci
	goto aK
eh:
	cg = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	jj = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < jj {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = jj + 1
ej:
	jk = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < jk {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = jk + 1
ek:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ch
	jl = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < jl {
		goto bL
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = jm
	if jm != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bL:
	aL = cg
	bu = ch
	jn = b + 112
	jo = 4
	goto ei
}
func Fn7308(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, b5, b, g, aD, b6, J, aE, ai, aF, aj, aG, b7, b8, ak, aH int32
	var al, aI, K, b9, ca, cb, cc, cd, aJ, am, an, aK, ce, aL, aM, ao int32
	var t, u, cf, cg, ch, ci, aN, cj, d, c, ck, cl, cm, aO, aP, ap int32
	var aQ, B, cn, aR, co, cp, aq, cq, aS, i, cr, cs, ct, cu, cv, L int32
	var aT, aU, cw, aV, cx, N, ar, aW, aX, aY, aZ, C, a0, as, at, au int32
	var cy, cz, a1, a2, cA, av, cB, a3, j, cC, cD, cE, cF, cG, O, a4 int32
	var a5, cH, cI, cJ, cK, cL, a6, cM, cN, cO, cP, cQ, a7, cR, cS, cT int32
	var cU, k, cV, cW, cX, cY, cZ, P, a8, a9, aw, ax, n, c0, c1, ba int32
	var Q, bb, bc, ay, bd, v, o, c2, c3, c4, be, bf, e, bg, bh, c5 int32
	var c6, c7, c8, c9, da, db, dc, R, bi, bj, bk, dd, S, bl, bm, bn int32
	var f, D, p, de, df, dg, bo, bp, l, bq, br, dh, di, dj, dk, dl int32
	var dm, dn, do, dp, dq, dr, ds, dt, du, dv, bs, bt, E, w, dw, dx int32
	var bu, dy, h, bv, bw, bx, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI int32
	var dJ, dK, dL, dM, dN, by, bz, bA, dO, dP, dQ, bB, bC, bD, dR, bE int32
	var dS, dT, az, dU, dV, bF, dW, bG, dX, dY, dZ, d0, aA, aB, aC, bH int32
	var x, y, T, U, V, bI, bJ, W, X, Y, bK, bL, r, s, Z, aa int32
	var bM, bN, z, bO, ab, bP, bQ, q, bR, A, ac, bS, bT, ad, bU, bV int32
	var bW, bX, F, ae, d1, d2, d3, af, bY, bZ, ag, b0, b1, b2, b3, b4 int32
	var G int32
	var d4 int64
	var d5, d6, H, I float64
	_, _, _, _ = cb, dv, dN, d3
	ah = 0
	b5 = m.G0
	b = b5 - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	g = m.Env.PyDict_New(m)
	a = m.M
	if g == ah {
		G = ah
		goto k
	}
	aD = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b6
	d4 = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d4
	if l3 == 0 {
		goto u
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto l
	}
	if J == 0 {
		goto u
	}
	aE = l1 + l2<<2
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto v
	case 2:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 44119
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 21106
	b9 = m.G13
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, K+104387, b+32)
	a = m.M
m:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ag == 0 {
		goto o
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < b0 {
		goto o
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = b1
	if b1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
o:
	b2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741824 <= b2 {
		goto w
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b3
	if b3 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	b4 = m.G1
	Fn7247(m, b4+44100, 169, b4+2271)
	a = m.M
	G = ah
k:
	m.G0 = b + 112
	return G
l:
	af = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if af == 0 {
		goto m
	}
	bY = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bY {
		goto m
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bZ
	if bZ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	goto m
h:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae + 44119
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ae + 21106
	d1 = m.G13
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_Format(m, d2, ae+104387, b+64)
	a = m.M
	goto l
T:
	F = t + 2
	goto h
U:
	F = t + 3
	goto h
n:
	cj = m.G12
	d = *(*int32)(unsafe.Add(a, uint32(b)+92))
	c = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cj == c {
		goto x
	}
	ck = m.G11
	if c == ck {
		goto x
	}
	cl = m.G5
	if c != cl {
		goto V
	}
x:
	cm = m.G12
	aP = base.B2i32(c == cm)
W:
	if aP != 0 {
		goto X
	}
	ap = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if ap != 0 {
		goto Y
	}
	q = 171
c:
	bR = m.G1
	Fn7247(m, bR+44100, q, bR+2271)
	a = m.M
	A = 0
p:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ac == 0 {
		goto q
	}
	bS = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bS {
		goto q
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bT
	if bT != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
q:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ad == 0 {
		goto r
	}
	bU = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bU {
		goto r
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bV
	if bV != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
r:
	bW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741824 <= bW {
		G = A
		goto k
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bX
	if bX != 0 {
		G = A
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	G = A
	goto k
y:
	aJ = (2 - l2) & 3
	if aJ == 0 {
		ao = l2
		goto Z
	}
	am = l2
	an = b + 88 + l2<<2
	aK = aJ
aa:
	ce = *(*int32)(unsafe.Add(a, uint32(an)))
	if ce == 0 {
		F = am
		goto h
	}
	aL = am + 1
	aM = aK + -1
	if aM != 0 {
		am = aL
		an = an + 4
		aK = aM
		goto aa
	}
	ao = aL
Z:
	if uint32(l2+1) < 3 {
		goto n
	}
	t = ao
	u = b + 88 + ao<<2
ab:
	cf = *(*int32)(unsafe.Add(a, uint32(u)))
	if cf == 0 {
		F = t
		goto h
	}
	cg = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if cg != 0 {
		goto ac
	}
	F = t + 1
	goto h
Q:
	cc = m.G1
	cd = Fn7289(m, l3, aE, b+96, g, b+88, l2, J, cc+44119, 1)
	a = m.M
	if cd < 0 {
		goto l
	}
	goto y
u:
	if l2 != 2 {
		goto S
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aH {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aH + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aI {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aI + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = al
	goto n
v:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aG {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aG + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aj
	b7 = m.G1
	b8 = Fn7289(m, l3, aE, b+96, g, b+88, l2, J, b7+44119, 1)
	a = m.M
	if b8 < 0 {
		goto l
	}
	if 1 < uint32(l2) {
		goto n
	}
	goto y
R:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aF {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aF + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ai
	goto v
ac:
	ch = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if ch == 0 {
		goto T
	}
	ci = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if ci == 0 {
		goto U
	}
	aN = t + 4
	if aN != 2 {
		t = aN
		u = u + 16
		goto ab
	}
	goto n
V:
	aO = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= aO {
		aP = aO
		goto W
	}
	q = 170
	goto c
s:
	o = m.Env.PyDict_New(m)
	a = m.M
	if o != 0 {
		goto ah
	}
	z = 178
i:
	bO = m.G1
	Fn7247(m, bO+44100, z, bO+2271)
	a = m.M
	ab = 0
ai:
	bP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bP {
		A = ab
		goto p
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bQ
	if bQ != 0 {
		A = ab
		goto p
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	A = ab
	goto p
X:
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cn = m.G23
	if B != cn {
		goto aj
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	co = m.G23
	if aR != co {
		goto ak
	}
	d5 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	d6 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	if base.F64_eq(d5, d6) != 0 {
		goto b
	}
a:
	Q = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if Q != 0 {
		goto al
	}
	q = 175
	goto c
Y:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ + 1
am:
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = d
	v = ap
	goto s
b:
	ay = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if ay != 0 {
		goto an
	}
	q = 173
	goto c
z:
	if ba != 0 {
		goto b
	}
	goto a
ao:
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if c0-c1 == 0 {
		goto b
	}
	goto a
d:
	if 0 <= n {
		ba = n
		goto z
	}
	q = 172
	goto c
t:
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	n = ax
	goto d
e:
	k = m.Env.PyObject_RichCompare(m, c, d, int32(2))
	a = m.M
	if k != 0 {
		goto ap
	}
	q = 172
	goto c
aj:
	cw = m.G24
	if B != cw {
		goto aq
	}
	if c == d {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cx = m.G24
	if aV != cx {
		goto ar
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if N != ar {
		goto as
	}
	C = int32(uint32(N) >> 3)
at:
	if C == 0 {
		goto b
	}
	if C == 1 {
		goto ao
	}
	a0 = C<<2 + 8
	as = C
	at = d + a0
	au = c + a0
au:
	cy = *(*int32)(unsafe.Add(a, uint32(au)))
	cz = *(*int32)(unsafe.Add(a, uint32(at)))
	a1 = cy - cz
	if uint32(as) < 2 {
		goto av
	}
	a2 = -4
	if a1 == 0 {
		as = as + -1
		at = at + a2
		au = au + a2
		goto au
	}
av:
	if a1 == 0 {
		goto b
	}
	goto a
ak:
	cp = m.G24
	if aR != cp {
		goto e
	}
	H = *(*float64)(unsafe.Add(a, uint32(c)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(aq) {
		goto aw
	}
	cq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.F64_eq(H, base.F64_convert_i32_s(cq*(1-aq&3))) != 0 {
		goto b
	}
	goto a
aw:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(H)<<1) {
		goto a
	}
	aS = aq & 3
	if base.F64_ge(H, float64(0)) == 0 {
		goto ax
	}
	if 1 < uint32(aS) {
		goto a
	}
	if base.F64_lt(H, float64(1.073741824e+09)) != 0 {
		goto a
	}
ay:
	i = m.Env.PyObject_RichCompare(m, c, d, int32(2))
	a = m.M
	if i != 0 {
		goto az
	}
	q = 172
	goto c
ax:
	if aS == 0 {
		goto a
	}
	if base.F64_gt(H, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto ay
az:
	cr = m.G12
	if i == cr {
		goto A
	}
	cs = m.G11
	if i == cs {
		goto A
	}
	ct = m.G5
	if i != ct {
		goto aA
	}
A:
	cu = m.G12
	L = base.B2i32(i == cu)
aB:
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aT {
		n = L
		goto d
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aU
	if aU == 0 {
		aw = i
		ax = L
		goto t
	}
	n = L
	goto d
aA:
	cv = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	L = cv
	goto aB
aq:
	cH = m.G25
	if B != cH {
		goto aC
	}
	if c == d {
		goto b
	}
	cI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cJ = m.G25
	if cI != cJ {
		goto e
	}
	cK = m.Env.PyUnicode_Equal(m, c, d)
	a = m.M
	if cK != 0 {
		goto b
	}
	goto a
ar:
	cA = m.G23
	if aV != cA {
		goto e
	}
	I = *(*float64)(unsafe.Add(a, uint32(d)+8))
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(av) {
		goto aD
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.F64_ne(I, base.F64_convert_i32_s(cB*(1-av&3))) != 0 {
		goto a
	}
	goto b
as:
	aW = 3
	aX = N & aW
	if aX != ar&aW {
		goto a
	}
	aY = 3
	aZ = int32(uint32(N) >> (uint(aY) % 32))
	if base.B2i32(aZ-int32(uint32(ar)>>(uint(aY)%32)) != 0)&base.B2i32(aX != 1) != 0 {
		goto a
	}
	C = aZ
	goto at
aD:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(I)<<1) {
		goto a
	}
	a3 = av & 3
	if base.F64_ge(I, float64(0)) == 0 {
		goto aE
	}
	if 1 < uint32(a3) {
		goto a
	}
	if base.F64_lt(I, float64(1.073741824e+09)) != 0 {
		goto a
	}
aF:
	j = m.Env.PyObject_RichCompare(m, c, d, int32(2))
	a = m.M
	if j != 0 {
		goto aG
	}
	q = 172
	goto c
aE:
	if a3 == 0 {
		goto a
	}
	if base.F64_gt(I, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto aF
aG:
	cC = m.G12
	if j == cC {
		goto B
	}
	cD = m.G11
	if j == cD {
		goto B
	}
	cE = m.G5
	if j != cE {
		goto aH
	}
B:
	cF = m.G12
	O = base.B2i32(j == cF)
aI:
	a4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a4 {
		n = O
		goto d
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a5
	if a5 == 0 {
		aw = j
		ax = O
		goto t
	}
	n = O
	goto d
aH:
	cG = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	O = cG
	goto aI
aC:
	cL = m.G39
	if B != cL {
		goto aJ
	}
	if c == d {
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cM = m.G39
	if a6 != cM {
		goto aK
	}
	cN = Fn7309(m, c, d)
	a = m.M
	if cN != 0 {
		goto b
	}
	goto a
aJ:
	cQ = m.G40
	if B != cQ {
		goto e
	}
	if c == d {
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cR = m.G40
	if a7 != cR {
		goto aL
	}
	cS = Fn7311(m, c, d)
	a = m.M
	if cS != 0 {
		goto b
	}
	goto a
aK:
	cO = m.G40
	if a6 != cO {
		goto e
	}
	cP = Fn7310(m, c, d)
	a = m.M
	if cP != 0 {
		goto b
	}
	goto a
aL:
	cT = m.G39
	if a7 != cT {
		goto e
	}
	cU = Fn7312(m, c, d)
	a = m.M
	ba = cU
	goto z
ap:
	cV = m.G12
	if k == cV {
		goto C
	}
	cW = m.G11
	if k == cW {
		goto C
	}
	cX = m.G5
	if k != cX {
		goto aM
	}
C:
	cY = m.G12
	P = base.B2i32(k == cY)
aN:
	a8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a8 {
		n = P
		goto d
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a9
	if a9 != 0 {
		n = P
		goto d
	}
	aw = k
	ax = P
	goto t
aM:
	cZ = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	P = cZ
	goto aN
al:
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bb + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = c
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bc {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bc + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = d
	v = Q
	goto s
an:
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bd {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bd + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(ay)+16)) = c
	v = ay
	goto s
ah:
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[128])))
	c4 = m.Env.PyObject_GetOptionalAttr(m, d, c3, b+96)
	a = m.M
	if c4 != 0 {
		goto aR
	}
	be = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < be {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = be + 1
aS:
	e = o
aT:
	bg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bg {
		goto D
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bh
	if bh != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
D:
	c5 = m.G5
	if e != c5 {
		goto aU
	}
	c6 = m.G1
	c7 = m.G13
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	m.Env.PyErr_SetString(m, c8, c6+49899)
	a = m.M
	c9 = m.G5
	Z = c9
	aa = 178
aV:
	bM = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bM {
		z = aa
		goto i
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bN
	if bN != 0 {
		z = aa
		goto i
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	z = aa
	goto i
f:
	if r == 0 {
		z = s
		goto i
	}
	Z = r
	aa = s
	goto aV
E:
	bK = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bK {
		r = X
		s = Y
		goto f
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bL
	if bL != 0 {
		r = X
		s = Y
		goto f
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	r = X
	s = Y
	goto f
aR:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bf != 0 {
		e = bf
		goto aT
	}
	W = o
	X = 0
	Y = 178
	goto E
aU:
	da = *(*int32)(unsafe.Add(a, uint32(e)+4))
	db = m.G10
	if da != db {
		goto aW
	}
	dc = *(*int32)(unsafe.Add(a, uint32(e)))
	if dc != 1 {
		goto aX
	}
	f = e
j:
	D = 179
	p = m.Env.PyDict_New(m)
	a = m.M
	if p == 0 {
		bH = D
		goto F
	}
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[128])))
	dg = m.Env.PyObject_GetOptionalAttr(m, c, df, b+96)
	a = m.M
	if dg != 0 {
		goto aY
	}
	bo = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bo {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bo + 1
aZ:
	l = p
a0:
	bq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bq {
		goto G
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = br
	if br != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
G:
	dh = m.G5
	if l != dh {
		goto a1
	}
	di = m.G1
	dj = m.G13
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	m.Env.PyErr_SetString(m, dk, di+49899)
	a = m.M
	dl = m.G5
	T = dl
	U = 0
	V = D
H:
	bI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bI {
		goto I
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bJ
	if bJ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	if T == 0 {
		r = U
		s = V
		goto f
	}
	W = T
	X = U
	Y = V
	goto E
J:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = bn
	goto j
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bk
	dd = m.G10
	S = Fn7242(m, dd, b+100, -2147483647, bk)
	a = m.M
	if S != 0 {
		goto a2
	}
	r = e
	s = 177
	goto f
aX:
	R = m.Env.PyDict_Copy(m, e)
	a = m.M
	if R == 0 {
		r = e
		s = 178
		goto f
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bi {
		f = R
		goto j
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bj
	if bj == 0 {
		bn = R
		goto J
	}
	f = R
	goto j
a2:
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bl {
		f = S
		goto j
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bm
	if bm != 0 {
		f = S
		goto j
	}
	bn = S
	goto J
g:
	T = 0
	U = x
	V = y
	goto H
F:
	x = 0
	y = bH
	goto g
aY:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bp == 0 {
		x = p
		y = D
		goto g
	}
	l = bp
	goto a0
a1:
	dm = m.Env.PyDict_Update(m, f, l)
	a = m.M
	if -1 < dm {
		goto a3
	}
	dn = m.G4
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = m.Env.PyErr_ExceptionMatches(m, do)
	a = m.M
	if dp == 0 {
		aB = l
		aC = D
		goto K
	}
	dq = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = dr
	ds = m.G1
	dt = m.G13
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = m.Env.PyErr_Format(m, du, ds+43708, b)
	a = m.M
	aB = l
	aC = D
K:
	T = aB
	U = 0
	V = aC
	goto H
a3:
	bs = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bs {
		goto L
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bt
	if bt != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
L:
	E = 180
	w = m.Env.PyDict_New(m)
	a = m.M
	if w == 0 {
		bH = E
		goto F
	}
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[128])))
	bu = m.Env.PyDict_GetItemWithError(m, g, dx)
	a = m.M
	if bu != 0 {
		h = bu
		goto a4
	}
	dy = m.Env.PyErr_Occurred(m)
	a = m.M
	if dy != 0 {
		aB = w
		aC = E
		goto K
	}
	h = w
a4:
	bv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bv {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bv + 1
a5:
	bw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bw {
		goto M
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bx
	if bx != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
M:
	dz = m.G5
	if h == dz {
		dA = m.G1
		dB = m.G13
		dC = *(*int32)(unsafe.Add(a, uint32(dB)))
		m.Env.PyErr_SetString(m, dC, dA+49899)
		a = m.M
		dD = m.G5
		x = dD
		y = E
		goto g
	}
	dE = m.Env.PyDict_Update(m, f, h)
	a = m.M
	if -1 < dE {
		goto a6
	}
	dF = m.G4
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = m.Env.PyErr_ExceptionMatches(m, dG)
	a = m.M
	if dH == 0 {
		x = h
		y = E
		goto g
	}
	dI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dJ
	dK = m.G1
	dL = m.G13
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = m.Env.PyErr_Format(m, dM, dK+43708, b+16)
	a = m.M
	x = h
	y = E
	goto g
a6:
	by = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < by {
		goto N
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bz
	if bz != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
N:
	bA = 0
	dO = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[128])))
	dQ = m.Env.PyDict_SetItem(m, g, dP, f)
	a = m.M
	if !(bA <= dQ) {
		x = bA
		y = 177
		goto g
	}
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bB {
		goto O
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bC
	if bC != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	bD = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dR
	bE = b + 96 | 4
	dS = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[130])))
	dT = m.G8
	az = *(*int32)(unsafe.Add(a, uint32(dT)+4))
	if dS != az {
		goto a7
	}
	bF = 24
a8:
	dW = m.G8
	bG = *(*int32)(unsafe.Add(a, uint32(dW+bF)))
	if bG == 0 {
		goto P
	}
	dX = m.G8
	dY = m.T0[bG].(func(*base.Module, int32, int32, int32, int32) int32)(m, dX, bE, -2147483645, 0)
	a = m.M
	aA = dY
a9:
	if aA != 0 {
		ab = aA
		goto ai
	}
	z = 183
	goto i
P:
	dZ = m.G8
	d0 = m.Env.PyObject_VectorcallDict(m, dZ, bE, int32(-2147483645), int32(0))
	a = m.M
	aA = d0
	goto a9
a7:
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(az)+85)))
	if dU&8 == 0 {
		goto P
	}
	dV = *(*int32)(unsafe.Add(a, uint32(az)+28))
	bF = dV
	goto a8
}
func Fn8853(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var di, jA, b, au, bo, dj, b5, dk, b6, dl, b7, dm, b8, dn, b9, do int32
	var ca, dp, cb, dq, cc, dr, cd, ds, ce, jB, jC, cf, dt, cg, du, ch int32
	var dv, ci, dw, cj, dx, ck, dy, cl, dz, cm, dA, cn, dB, bp, jD, jE int32
	var jF, co, jG, jH, dC, cp, dD, cq, jI, dE, dF, cr, ah, ai, jJ, jK int32
	var jL, jM, dG, cs, ct, cu, z, A, cv, cw, d, cx, dH, dI, bq, dJ int32
	var jN, dK, dL, B, jO, jP, dM, dN, dO, dP, dQ, dR, c, dS, dT, dU int32
	var dV, dW, dX, dY, jQ, cy, jR, av, dZ, d0, jS, jT, jU, d1, cz, aw int32
	var d2, d3, d4, d5, ax, jV, jW, jX, jY, d6, d7, jZ, j0, j1, j2, d8 int32
	var d9, ea, eb, ec, j3, cA, j4, ay, ed, ee, j5, j6, j7, ef, cB, eg int32
	var eh, ei, C, j8, j9, br, bs, ej, ek, el, em, en, az, aj, eo, ep int32
	var eq, er, es, et, eu, ev, ew, cC, ka, kb, kc, kd, ex, ey, ez, eA int32
	var eB, ke, cD, kf, aA, eC, eD, kg, kh, ki, eE, cE, eF, eG, eH, D int32
	var kj, kk, bt, bu, eI, eJ, eK, eL, eM, aB, ak, eN, eO, eP, eQ, eR int32
	var eS, eT, eU, eV, cF, kl, km, aC, eW, kn, eX, ko, kp, kq, eY, kr int32
	var ks, eZ, kt, e0, e1, e2, e3, P, e4, e5, ku, kv, cG, cH, e6, e7 int32
	var kw, bv, bw, aD, cI, cJ, cK, cL, e8, kx, cM, ky, aE, e9, fa, kz int32
	var kA, kB, fb, cN, E, kC, kD, bx, cO, fc, fd, fe, ff, al, aF, fg int32
	var fh, fi, n, fj, fk, fl, fm, F, fn, kE, kF, kG, kH, fo, fp, fq int32
	var fr, fs, ft, by, fu, kI, fv, fw, G, kJ, kK, fx, fy, fz, fA, bz int32
	var kL, kM, am, fB, fC, fD, kN, fE, cP, kO, fF, kP, kQ, Q, kR, kS int32
	var kT, o, fG, fH, kU, kV, kW, kX, fI, fJ, fK, fL, fM, fN, kY, fO int32
	var kZ, fP, k0, k1, cQ, fQ, fR, fS, fT, fU, fV, H, fW, fX, k2, aG int32
	var k3, k4, k5, k6, k7, h, fY, fZ, f0, k8, cR, k9, aH, f1, aI, bA int32
	var f2, f3, f4, f5, la, lb, lc, f6, p, ld, f7, le, f8, lf, lg, an int32
	var aJ, lh, li, cS, cT, f9, ga, gb, gc, ao, aK, gd, ge, gf, lj, gg int32
	var gh, gi, gj, gk, gl, t, gm, lk, ll, lm, ln, gn, gp, gq, gr, gs int32
	var gt, lo, gu, lp, gv, lq, lr, R, cU, ls, lt, gw, gx, S, gy, bB int32
	var gz, gA, gB, gC, gD, lu, lv, gE, gF, gG, gH, aL, cV, aM, aN, aO int32
	var bC, aP, ap, gI, gJ, aq, u, v, lw, w, gK, gL, gM, aQ, gN, gO int32
	var aR, lx, ly, lz, lA, gP, gQ, gR, gS, gT, T, gU, lB, lC, q, gV int32
	var gW, cW, gX, lD, lE, lF, lG, gY, gZ, g0, g1, g2, aS, lH, lI, lJ int32
	var lK, g3, g4, g5, U, g6, lL, lM, r, g7, g8, cX, g9, lN, lO, lP int32
	var lQ, ha, hb, hc, hd, he, hf, V, hg, W, lR, lS, lT, cY, hh, hi int32
	var hj, hk, cZ, c0, hl, c1, hm, hn, lU, ar, ho, hp, lV, lW, x, hq int32
	var hr, aT, k, X, lX, lY, lZ, c2, hs, ht, hu, c3, c4, hv, c5, hw int32
	var hx, l4, as, hy, hz, l5, l6, y, hA, hB, aU, s, l7, l8, l9, ma int32
	var mb, mc, Y, hC, md, me, at, hD, hE, hF, hG, hH, hI, hJ, hK, hL int32
	var mf, hM, hN, hO, hP, aV, aW, I, J, K, aX, aY, hQ, hR, hS, hT int32
	var hU, hV, hW, hX, hY, hZ, h0, h1, mg, mh, mi, mj, mk, Z, h2, ml int32
	var mm, i, h3, h4, h5, h6, h7, bD, h8, mn, c6, mo, aZ, h9, ia, mp int32
	var mq, mr, ib, c7, ic, ms, aa, id, mt, mu, ie, ig, ih, ii, ij, a0 int32
	var ik, il, im, in, io, mv, c8, mw, a1, ip, c9, iq, mx, my, mz, ir int32
	var da, is, it, ab, iu, iv, iw, ix, mA, mB, mC, mD, bE, iy, iz, iA int32
	var db, dc, a2, e, f, g, a3, a4, a5, a6, dd, a7, a8, a9, ba, bb int32
	var bc, bd, iB, be, bf, ac, ad, bg, ae, af, ag, bF, bG, iC, iD, iE int32
	var iF, iG, iH, bH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, de, iR, iS int32
	var df, iT, mE, bh, bi, dg, dh, bj, iU, bI, bJ, bK, L, N, O, iV int32
	var iW, l, j, iX, iY, bL, iZ, i0, bM, i1, i2, bN, i3, i4, bO, i5 int32
	var i6, bP, i7, i8, bQ, i9, ja, bR, jb, jc, bS, jd, je, bT, jf, jg int32
	var bk, bU, mF, mG, mH, bV, jh, ji, bW, jj, jk, bX, jl, jm, bY, jn int32
	var jo, bZ, jp, jq, b0, jr, js, b1, jt, ju, b2, jv, jw, b3, jx, jy int32
	var jz, bl int32
	var b4, mI, mJ, mK, mL, mM, bm, bn int64
	_, _, _, _, _ = jF, jO, kq, kJ, mH
	di = 0
	jA = m.G0
	b = jA - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = di
	b4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b4
	au = m.G1
	mI = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = mI
	mJ = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = mK
	mL = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = mM
	if l3 == di {
		goto ad
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bo < 0 {
		goto k
	}
	if bo == 0 {
		goto ad
	}
	dj = l1 + l2<<2
	switch l2 {
	case 0:
		goto bD
	case 1:
		goto ae
	case 2:
		goto af
	case 3:
		goto ag
	case 4:
		goto ah
	case 5:
		goto ai
	case 6:
		goto aj
	case 7:
		goto ak
	case 8:
		goto al
	case 9:
		goto bE
	default:
	}
bF:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9
	bp = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bp + 46773
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bp + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bp + 21106
	jD = m.G13
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	jF = m.Env.PyErr_Format(m, jE, bp+104387, b+16)
	a = m.M
l:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bW == 0 {
		goto r
	}
	jj = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < jj {
		goto r
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = jk
	if jk != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
r:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bX == 0 {
		goto s
	}
	jl = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < jl {
		goto s
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = jm
	if jm != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
s:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bY == 0 {
		goto t
	}
	jn = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < jn {
		goto t
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = jo
	if jo != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
t:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bZ == 0 {
		goto u
	}
	jp = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < jp {
		goto u
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = jq
	if jq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
u:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if b0 == 0 {
		goto v
	}
	jr = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < jr {
		goto v
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = js
	if js != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
v:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if b1 == 0 {
		goto w
	}
	jt = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < jt {
		goto w
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = ju
	if ju != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
w:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if b2 == 0 {
		goto x
	}
	jv = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < jv {
		goto x
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = jw
	if jw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
x:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if b3 == 0 {
		goto y
	}
	jx = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < jx {
		goto y
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = jy
	if jy != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
y:
	jz = m.G1
	Fn8637(m, jz+46746, 750, jz+2181)
	a = m.M
	bl = 0
m:
	m.G0 = b + 176
	return bl
k:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bV == 0 {
		goto l
	}
	jh = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < jh {
		goto l
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = ji
	if ji != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	goto l
f:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 9
	bU = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bU + 46773
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bU + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bU + 21106
	mF = m.G13
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	mH = m.Env.PyErr_Format(m, mG, bU+104387, b+48)
	a = m.M
	goto k
bG:
	bk = ai + 2
	goto f
bH:
	bk = ai + 3
	goto f
n:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+160))
	ct = *(*int32)(unsafe.Add(a, uint32(b)+156))
	cu = *(*int32)(unsafe.Add(a, uint32(b)+152))
	z = *(*int32)(unsafe.Add(a, uint32(b)+148))
	A = *(*int32)(unsafe.Add(a, uint32(b)+144))
	cv = *(*int32)(unsafe.Add(a, uint32(b)+140))
	cw = *(*int32)(unsafe.Add(a, uint32(b)+136))
	d = *(*int32)(unsafe.Add(a, uint32(b)+132))
	cx = *(*int32)(unsafe.Add(a, uint32(b)+128))
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dH
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dH
	dI = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[136])))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[137])))
	if dJ < 1 {
		goto am
	}
	jN = *(*int32)(unsafe.Add(a, uint32(bq)+16))
	if jN != 40 {
		goto am
	}
	dK = m.G1
	dL = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[137]))) = dL
	B = *(*int32)(unsafe.Add(a, uint32(dK+873060+dL<<2)+2988))
	bm = 0
	*(*int64)(unsafe.Add(a, uint32(B)+32)) = bm
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = bm
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = bm
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = bm
	*(*int64)(unsafe.Add(a, uint32(B))) = bm
	jO = m.Env.PyObject_Init(m, B, bq)
	a = m.M
	m.Env.PyObject_GC_Track(m, B)
	a = m.M
	c = B
bI:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cx
	dS = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < dS {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = dS + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cw
	dT = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < dT {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = dT + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cv
	dU = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < dU {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = dU + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cu
	dV = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < dV {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = dV + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ct
	dW = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < dW {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = dW + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cs
	dX = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < dX {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = dX + 1
bO:
	dY = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[138])))
	cy = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[139])))
	jR = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, jQ, cy, jR)
	a = m.M
	if av == 0 {
		goto bP
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dZ {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = dZ + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = av
	aw = av
bR:
	d2 = m.Env.PyObject_IsInstance(m, d, aw)
	a = m.M
	if d2 == -1 {
		goto an
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < d3 {
		goto ao
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = d4
	if d4 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ao:
	d5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d5
	if d2 == d5 {
		goto bS
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+28))
	jV = m.G12
	if ax == jV {
		goto ap
	}
	jW = m.G11
	if ax == jW {
		goto ap
	}
	jX = m.G5
	if ax != jX {
		goto bT
	}
ap:
	jY = m.G12
	h0 = base.B2i32(ax == jY)
bU:
	if h0 == 0 {
		goto bV
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h1 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = h1 + 1
bW:
	mg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	mh = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = mh
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
	mi = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = mi
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = mg
	mj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = mj
	mk = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[140])))
	if Z == 0 {
		h7 = d
		goto bX
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < h2 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = h2 + 1
bY:
	ml = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[141])))
	i = m.Env.PyObject_VectorcallMethod(m, mm, b+80, int32(-2147483647), Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = i
	h3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h3 {
		goto aq
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = h4
	if h4 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aq:
	h5 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < h5 {
		goto ar
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = h6
	if h6 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ar:
	if i != 0 {
		goto bZ
	}
	h7 = 0
bX:
	bD = 0
	a7 = c
	a8 = h7
	a9 = bD
	ba = bD
	bb = bD
	bc = bD
	bd = 765
o:
	iB = 0
	be = a7
	bf = iB
	ac = a8
	ad = a9
	bg = iB
	ae = ba
	af = bb
	ag = bc
	bF = bd
z:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bG == 0 {
		goto A
	}
	iC = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < iC {
		goto A
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = iD
	if iD != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
A:
	if ac == 0 {
		goto B
	}
	iE = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < iE {
		goto B
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = iF
	if iF != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
B:
	if ae == 0 {
		goto C
	}
	iG = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < iG {
		goto C
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = iH
	if iH != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
C:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bH == 0 {
		goto D
	}
	iI = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < iI {
		goto D
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = iJ
	if iJ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
D:
	if ag == 0 {
		goto E
	}
	iK = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < iK {
		goto E
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = iL
	if iL != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
E:
	if af == 0 {
		goto F
	}
	iM = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < iM {
		goto F
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = iN
	if iN != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
F:
	if ad == 0 {
		goto G
	}
	iO = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < iO {
		goto G
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = iP
	if iP != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
G:
	iQ = m.G1
	Fn8637(m, iQ+46746, bF, iQ+2181)
	a = m.M
	de = 0
	if bf == de {
		bI = be
		bJ = de
		bK = bg
		goto H
	}
	iR = be
	iS = de
	df = bf
	iT = bg
b0:
	mE = *(*int32)(unsafe.Add(a, uint32(df)))
	bh = iR
	bi = iS
	dg = df
	dh = mE
	bj = iT
b1:
	if 1073741823 < dh {
		bI = bh
		bJ = bi
		bK = bj
		goto H
	}
	iU = dh + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = iU
	if iU != 0 {
		bI = bh
		bJ = bi
		bK = bj
		goto H
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
	if bj == 0 {
		l = bh
		j = bi
		goto b
	}
	L = bh
	N = bi
	O = bj
g:
	iV = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < iV {
		l = L
		j = N
		goto b
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = iW
	if iW != 0 {
		l = L
		j = N
		goto b
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	l = L
	j = N
b:
	iX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < iX {
		goto as
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = iY
	if iY != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
as:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bL == 0 {
		goto I
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < iZ {
		goto I
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = i0
	if i0 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
I:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bM == 0 {
		goto J
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < i1 {
		goto J
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = i2
	if i2 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
J:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bN == 0 {
		goto K
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < i3 {
		goto K
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = i4
	if i4 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
K:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bO == 0 {
		goto L
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < i5 {
		goto L
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = i6
	if i6 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
L:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bP == 0 {
		goto M
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < i7 {
		goto M
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = i8
	if i8 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
M:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bQ == 0 {
		goto N
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < i9 {
		goto N
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ja
	if ja != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
N:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bR == 0 {
		goto O
	}
	jb = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < jb {
		goto O
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = jc
	if jc != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
O:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bS == 0 {
		goto P
	}
	jd = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < jd {
		goto P
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = je
	if je != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
P:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bT == 0 {
		bl = j
		goto m
	}
	jf = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < jf {
		bl = j
		goto m
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = jg
	if jg != 0 {
		bl = j
		goto m
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
	bl = j
	goto m
at:
	dC = (1 - l2) & 3
	if dC == 0 {
		cr = l2
		goto b2
	}
	cp = b + 128 + l2<<2
	dD = dC
	cq = l2
b3:
	jI = *(*int32)(unsafe.Add(a, uint32(cp)))
	if jI == 0 {
		bk = cq
		goto f
	}
	dE = cq + 1
	dF = dD + -1
	if dF != 0 {
		cp = cp + 4
		dD = dF
		cq = dE
		goto b3
	}
	cr = dE
b2:
	if uint32(l2+-6) < 3 {
		goto n
	}
	ah = b + 128 + cr<<2
	ai = cr
b4:
	jJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if jJ == 0 {
		bk = ai
		goto f
	}
	jK = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	if jK != 0 {
		goto b5
	}
	bk = ai + 1
	goto f
bD:
	co = 0
	jG = m.G1
	jH = Fn8768(m, l3, dj, b+80, co, b+128, l2, bo, jG+46773, co)
	a = m.M
	if jH < co {
		goto k
	}
	goto at
ad:
	if l2 != 9 {
		goto bF
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l1)))
	dt = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < dt {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = dt + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	du = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < du {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = du + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < dv {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = dv + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < dw {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = dw + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	dx = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < dx {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = dx + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	dy = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < dy {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = dy + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	dz = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < dz {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = dz + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	dA = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < dA {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = dA + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	dB = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < dB {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = dB + 1
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cn
	goto n
ae:
	cd = *(*int32)(unsafe.Add(a, uint32(l1)))
	ds = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < ds {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = ds + 1
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cd
	ce = 0
	jB = m.G1
	jC = Fn8768(m, l3, dj, b+80, ce, b+128, l2, bo, jB+46773, ce)
	a = m.M
	if jC < ce {
		goto k
	}
	if 8 < uint32(l2) {
		goto n
	}
	goto at
af:
	cc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < dr {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = dr + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cc
	goto ae
ag:
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < dq {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = dq + 1
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cb
	goto af
ah:
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dp = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < dp {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = dp + 1
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ca
	goto ag
ai:
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	do = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < do {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = do + 1
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b9
	goto ah
aj:
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	dn = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < dn {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = dn + 1
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b8
	goto ai
ak:
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	dm = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < dm {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = dm + 1
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b7
	goto aj
al:
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	dl = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < dl {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = dl + 1
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b6
	goto ak
bE:
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	dk = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < dk {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = dk + 1
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b5
	goto al
b5:
	jL = *(*int32)(unsafe.Add(a, uint32(ah+8)))
	if jL == 0 {
		goto bG
	}
	jM = *(*int32)(unsafe.Add(a, uint32(ah+12)))
	if jM == 0 {
		goto bH
	}
	dG = ai + 4
	if dG != 9 {
		ah = ah + 16
		ai = dG
		goto b4
	}
	goto n
H:
	if bK == 0 {
		l = bI
		j = bJ
		goto b
	}
	L = bI
	N = bJ
	O = bK
	goto g
h:
	dd = 0
	a7 = a3
	a8 = dd
	a9 = a4
	ba = dd
	bb = a5
	bc = dd
	bd = a6
	goto o
a:
	a3 = e
	a4 = f
	a5 = 0
	a6 = g
	goto h
am:
	jP = *(*int32)(unsafe.Add(a, uint32(bq)+152))
	dM = m.T0[jP].(func(*base.Module, int32, int32) int32)(m, bq, 0)
	a = m.M
	if dM != 0 {
		c = dM
		goto bI
	}
	dN = 0
	dO = 750
	dP = m.G5
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < dQ {
		e = dP
		f = dN
		g = dO
		goto a
	}
	dR = m.G5
	*(*int32)(unsafe.Add(a, uint32(dR))) = dQ + 1
	e = dR
	f = dN
	g = dO
	goto a
bS:
	jZ = m.G12
	if z == jZ {
		goto au
	}
	j0 = m.G11
	if z == j0 {
		goto au
	}
	j1 = m.G5
	if z != j1 {
		goto co
	}
au:
	j2 = m.G12
	ea = base.B2i32(z == j2)
cp:
	if ea == 0 {
		goto cq
	}
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eb
	ec = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[138])))
	cA = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[142])))
	j4 = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, j3, cA, j4)
	a = m.M
	if ay == eb {
		goto cr
	}
	ed = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ed {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = ed + 1
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ay
	C = ay
ct:
	j8 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	j9 = m.G22
	if j8 == j9 {
		goto cu
	}
	en = b + 84
	az = C
	aj = 0
	eo = -2147483646
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aj
	ep = 0
	eq = Fn8623(m, az, en, eo, ep)
	a = m.M
	if aj == ep {
		goto Q
	}
	er = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < er {
		goto Q
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = es
	if es != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
Q:
	et = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eu {
		goto av
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ev
	if ev != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
av:
	ew = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ew
	if eq == ew {
		hZ = et
		goto aw
	}
	cC = eq
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cC
	ka = m.G12
	if A == ka {
		goto ay
	}
	kb = m.G11
	if A == kb {
		goto ay
	}
	kc = m.G5
	if A != kc {
		goto cw
	}
ay:
	kd = m.G12
	ez = base.B2i32(A == kd)
cx:
	if ez == 0 {
		goto cy
	}
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eA
	eB = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[138])))
	cD = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[142])))
	kf = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, ke, cD, kf)
	a = m.M
	if aA == eA {
		goto cz
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eC {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = eC + 1
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aA
	D = aA
cB:
	kj = *(*int32)(unsafe.Add(a, uint32(D)+4))
	kk = m.G22
	if kj == kk {
		goto cC
	}
	eM = b + 84
	aB = D
	ak = 0
	eN = -2147483646
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ak
	eO = 0
	eP = Fn8623(m, aB, eM, eN, eO)
	a = m.M
	if ak == eO {
		goto R
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eQ {
		goto R
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eR
	if eR != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
R:
	eS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < eT {
		goto az
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eU
	if eU != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
az:
	eV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eV
	if eP == eV {
		hY = eS
		goto aA
	}
	cF = eP
aB:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cF
	kl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	km = int32(*(*uint8)(unsafe.Add(a, uint32(kl)+87)))
	if km&32 == 0 {
		goto cE
	}
	aC = m.Env.PyDict_New(m)
	a = m.M
	if aC != 0 {
		goto cF
	}
	e = c
	f = 0
	g = 783
	goto a
bT:
	d6 = 0
	d7 = m.Env.PyObject_IsTrue(m, ax)
	a = m.M
	if d6 <= d7 {
		h0 = d7
		goto bU
	}
	e = c
	f = d6
	g = 764
	goto a
an:
	e = c
	f = 0
	g = 763
	goto a
bP:
	d0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d0 == 0 {
		goto aC
	}
	jS = m.G17
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	jU = m.Env.PyErr_GivenExceptionMatches(m, d0, jT)
	a = m.M
	if jU != 0 {
		goto cG
	}
	d1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d1
	e = c
	f = d1
	g = 763
	goto a
aC:
	cz = Fn8640(m, cy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cz
	if cz == 0 {
		goto an
	}
	aw = cz
	goto bR
cG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aC
aw:
	e = c
	f = hZ
	g = 779
	goto a
co:
	d8 = 0
	d9 = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if d9 < d8 {
		hZ = d8
		goto aw
	}
	ea = d9
	goto cp
cq:
	eg = m.G5
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < eh {
		cC = eg
		goto ax
	}
	ei = m.G5
	*(*int32)(unsafe.Add(a, uint32(ei))) = eh + 1
	cC = ei
	goto ax
cr:
	ee = m.Env.PyErr_Occurred(m)
	a = m.M
	if ee == 0 {
		goto aD
	}
	j5 = m.G17
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	j7 = m.Env.PyErr_GivenExceptionMatches(m, ee, j6)
	a = m.M
	if j7 != 0 {
		goto cH
	}
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ef
	e = c
	f = ef
	g = 779
	goto a
aD:
	cB = Fn8640(m, cA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cB
	if cB != 0 {
		C = cB
		goto ct
	}
	e = c
	f = 0
	g = 779
	goto a
cH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aD
cu:
	br = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(C)+8))
	ej = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ej {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = ej + 1
cI:
	ek = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ek {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = ek + 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bs
	el = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < el {
		goto aE
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = em
	if em != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aE:
	en = b + 80
	az = bs
	aj = br
	eo = 3
	goto cv
aA:
	e = c
	f = hY
	g = 780
	goto a
cw:
	ex = 0
	ey = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if ey < ex {
		hY = ex
		goto aA
	}
	ez = ey
	goto cx
cy:
	eF = m.G5
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < eG {
		cF = eF
		goto aB
	}
	eH = m.G5
	*(*int32)(unsafe.Add(a, uint32(eH))) = eG + 1
	cF = eH
	goto aB
cz:
	eD = m.Env.PyErr_Occurred(m)
	a = m.M
	if eD == 0 {
		goto aF
	}
	kg = m.G17
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	ki = m.Env.PyErr_GivenExceptionMatches(m, eD, kh)
	a = m.M
	if ki != 0 {
		goto cK
	}
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eE
	e = c
	f = eE
	g = 780
	goto a
aF:
	cE = Fn8640(m, cD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cE
	if cE != 0 {
		D = cE
		goto cB
	}
	e = c
	f = 0
	g = 780
	goto a
cK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aF
cC:
	bt = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(D)+8))
	eI = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < eI {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = eI + 1
cL:
	eJ = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < eJ {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = eJ + 1
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bu
	eK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eK {
		goto aG
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eL
	if eL != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aG:
	eM = b + 80
	aB = bu
	ak = bt
	eN = 3
	goto cD
aH:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aq
	u = aq
	v = aq
S:
	lw = Fn8780(m, ap, gJ, b+164, b+172, b+168, gI)
	a = m.M
	switch lw + 1 {
	case 0:
		aX = u
		aY = v
		hQ = aq
		hR = 0
		hS = 794
		goto cN
	case 1:
		goto cO
	default:
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if v == 0 {
		goto T
	}
	gK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gK {
		goto T
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gL
	if gL != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
T:
	gM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gM
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if u == gM {
		goto U
	}
	gN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gN {
		goto U
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gO
	if gO != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	aR = *(*int32)(unsafe.Add(a, uint32(c)+32))
	lx = m.G12
	if aR == lx {
		goto aI
	}
	ly = m.G11
	if aR == ly {
		goto aI
	}
	lz = m.G5
	if aR != lz {
		goto cP
	}
aI:
	lA = m.G12
	gT = base.B2i32(aR == lA)
cQ:
	if gT == 0 {
		goto cR
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = T
	gU = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gU {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = gU + 1
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	lB = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = T
	q = m.Env.PyObject_VectorcallMethod(m, lC, b+80, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = q
	gV = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gV {
		goto aJ
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gW
	if gW != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aJ:
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cW
	gX = 795
	if q == cW {
		aV = cW
		aW = gX
		goto i
	}
	lD = m.G12
	if q == lD {
		goto aK
	}
	lE = m.G11
	if q == lE {
		goto aK
	}
	lF = m.G5
	if q != lF {
		goto cT
	}
aK:
	lG = m.G12
	g0 = base.B2i32(q == lG)
cU:
	g1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < g1 {
		goto aL
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = g2
	if g2 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	if g0 != 0 {
		u = aQ
		v = w
		goto S
	}
cR:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+36))
	lH = m.G12
	if aS == lH {
		goto aM
	}
	lI = m.G11
	if aS == lI {
		goto aM
	}
	lJ = m.G5
	if aS != lJ {
		goto cV
	}
aM:
	lK = m.G12
	g5 = base.B2i32(aS == lK)
cW:
	if g5 == 0 {
		goto cX
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = U
	g6 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < g6 {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = g6 + 1
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	lL = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = U
	r = m.Env.PyObject_VectorcallMethod(m, lM, b+80, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = r
	g7 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < g7 {
		goto aN
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = g8
	if g8 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aN:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cX
	g9 = 796
	if r == cX {
		aV = cX
		aW = g9
		goto i
	}
	lN = m.G12
	if r == lN {
		goto aO
	}
	lO = m.G11
	if r == lO {
		goto aO
	}
	lP = m.G5
	if r != lP {
		goto cZ
	}
aO:
	lQ = m.G12
	hc = base.B2i32(r == lQ)
c0:
	hd = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hd {
		goto aP
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = he
	if he != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aP:
	hf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = hf
	if hc == hf {
		u = aQ
		v = w
		goto S
	}
cX:
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = V
	hg = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hg {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = hg + 1
c1:
	W = *(*int32)(unsafe.Add(a, uint32(c)+36))
	lR = m.G12
	if W == lR {
		goto aQ
	}
	lS = m.G11
	if W == lS {
		goto aQ
	}
	lT = m.G5
	if W != lT {
		goto c2
	}
aQ:
	cY = *(*int32)(unsafe.Add(a, uint32(W)))
	hh = base.B2i32(cY < 1073741824)
	hi = m.G12
	if W != hi {
		c1 = W
		hm = hh
		hn = cY
		goto aR
	}
	ar = hi
	ho = hh
	hp = cY
c3:
	if ho == 0 {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = hp + 1
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	lV = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ar
	x = m.Env.PyObject_VectorcallMethod(m, lW, b+80, int32(-2147483646), int32(0))
	a = m.M
	hq = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hq {
		goto aS
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hr
	if hr != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aS:
	if x != 0 {
		goto c5
	}
	hO = aq
	hP = 790
c6:
	I = hO
	J = 0
	K = hP
c:
	aX = aQ
	aY = w
	hQ = I
	hR = J
	hS = K
cN:
	if aY == 0 {
		goto V
	}
	hT = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < hT {
		goto V
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = hU
	if hU != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
V:
	hV = 0
	if aX == hV {
		goto W
	}
	hW = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < hW {
		goto W
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = hX
	if hX != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
W:
	a7 = c
	a8 = ap
	a9 = hV
	ba = aC
	bb = hQ
	bc = hR
	bd = hS
	goto o
aT:
	ap = P
	gI = e3
	gJ = 0
	goto aH
cE:
	e8 = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[138])))
	cM = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[146])))
	ky = *(*int32)(unsafe.Add(a, uint32(cM)+12))
	aE = m.Env.X_PyDict_GetItem_KnownHash(m, kx, cM, ky)
	a = m.M
	if aE == 0 {
		goto c7
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < e9 {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = e9 + 1
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aE
	E = aE
c9:
	kC = *(*int32)(unsafe.Add(a, uint32(E)+4))
	kD = m.G22
	if kC == kD {
		goto da
	}
	al = 0
	aF = E
	fg = b + 84
	fh = -2147483647
db:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = al
	fi = 0
	n = Fn8623(m, aF, fg, fh, fi)
	a = m.M
	if al == fi {
		goto X
	}
	fj = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fj {
		goto X
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fk
	if fk != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
X:
	fl = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fl {
		goto aU
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fm
	if fm != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aU:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = F
	fn = 799
	if n == F {
		aP = fn
		goto j
	}
	kE = m.G12
	if n == kE {
		goto aV
	}
	kF = m.G11
	if n == kF {
		goto aV
	}
	kG = m.G5
	if n != kG {
		goto dc
	}
aV:
	kH = m.G12
	fq = base.B2i32(n == kH)
dd:
	fr = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fr {
		goto aW
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fs
	if fs != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aW:
	if fq == 0 {
		goto de
	}
	ft = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[147])))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[148])))
	if fu < 1 {
		goto aX
	}
	kI = *(*int32)(unsafe.Add(a, uint32(by)+16))
	if kI != 40 {
		goto aX
	}
	fv = m.G1
	fw = fu + -1
	*(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[148]))) = fw
	G = *(*int32)(unsafe.Add(a, uint32(fv+873060+fw<<2)+3024))
	bn = 0
	*(*int64)(unsafe.Add(a, uint32(G)+32)) = bn
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = bn
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = bn
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = bn
	*(*int64)(unsafe.Add(a, uint32(G))) = bn
	kJ = m.Env.PyObject_Init(m, G, by)
	a = m.M
	m.Env.PyObject_GC_Track(m, G)
	a = m.M
	H = G
df:
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = c
	fW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fW {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fW + 1
dg:
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = d
	fX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fX {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fX + 1
dh:
	k2 = m.G2
	aG = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[149])))
	k4 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[150])))
	k5 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[151])))
	k6 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[152])))
	k7 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[153])))
	h = Fn8804(m, k3, k2+4723, k4, H, k5, k6, k7)
	a = m.M
	if h == 0 {
		aI = H
		goto Y
	}
	fY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fY {
		goto aY
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fZ
	if fZ != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aY:
	f0 = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[138])))
	cR = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[154])))
	k9 = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	aH = m.Env.X_PyDict_GetItem_KnownHash(m, k8, cR, k9)
	a = m.M
	if aH == 0 {
		goto di
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < f1 {
		p = aH
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = f1 + 1
	p = aH
aZ:
	ld = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[155])))
	le = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f8 = *(*int32)(unsafe.Add(a, uint32(le)+72))
	if f8 == 0 {
		goto dj
	}
	lf = m.T0[f8].(func(*base.Module, int32, int32) int32)(m, d, f7)
	a = m.M
	an = lf
dk:
	aJ = 816
	if an == 0 {
		aM = p
		aN = F
		aO = aJ
		goto p
	}
	lh = *(*int32)(unsafe.Add(a, uint32(p)+4))
	li = m.G22
	if lh == li {
		goto dl
	}
	ao = 0
	aK = p
	gd = b + 84
	ge = -2147483647
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ao
	gf = 0
	lj = Fn8623(m, aK, gd, ge, gf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = lj
	if ao == gf {
		goto Z
	}
	gg = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gg {
		goto Z
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gh
	if gh != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
Z:
	gi = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gi {
		goto a0
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gj
	if gj != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
a0:
	gk = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gk {
		goto a1
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gl
	if gl != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
a1:
	t = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if t != 0 {
		goto dn
	}
	gm = 0
	aM = gm
	aN = gm
	aO = aJ
p:
	bC = 0
	be = c
	bf = bC
	ac = bC
	ad = aM
	bg = h
	ae = bC
	af = aN
	ag = bC
	bF = aO
	goto z
cF:
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eW
	kn = m.G5
	if d != kn {
		goto do
	}
	eX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = eX + 14935
	ko = m.G4
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	kq = m.Env.PyErr_Format(m, kp, eX+104551, b)
	a = m.M
	cK = eW
a2:
	cL = 0
	a7 = c
	a8 = cL
	a9 = cK
	ba = aC
	bb = cL
	bc = cL
	bd = 794
	goto o
do:
	eY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	kr = m.G10
	ks = m.G1
	if eY == kr {
		goto dp
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[156])))
	kt = m.G38
	if eY != kt {
		goto dq
	}
dp:
	e0 = m.Env.PyDict_Size(m, d)
	a = m.M
	e1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e1 {
		aD = d
		cI = 1
		cJ = e0
		goto a3
	}
	e2 = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = e1 + e2
	aD = d
	cI = e2
	cJ = e0
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aD
	if aD != 0 {
		ap = aD
		gI = cI
		gJ = cJ
		goto aH
	}
	cK = 0
	goto a2
dq:
	if eZ == 0 {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	e3 = 0
	P = m.Env.PyObject_VectorcallMethod(m, eZ, b+80, int32(-2147483647), e3)
	a = m.M
	if P != 0 {
		goto ds
	}
	e4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = e4
	cK = e4
	goto a2
q:
	aD = bv
	cI = 0
	cJ = bw
	goto a3
dr:
	kw = m.Env.PyObject_GetIter(m, d)
	a = m.M
	bv = kw
	bw = 0
	goto q
ds:
	e5 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	ku = m.G32
	if e5 == ku {
		goto aT
	}
	kv = m.G37
	if e5 == kv {
		goto aT
	}
	cG = m.Env.PyObject_GetIter(m, P)
	a = m.M
	cH = 0
	e6 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < e6 {
		bv = cG
		bw = cH
		goto q
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = e7
	if e7 != 0 {
		bv = cG
		bw = cH
		goto q
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	bv = cG
	bw = cH
	goto q
c7:
	fa = m.Env.PyErr_Occurred(m)
	a = m.M
	if fa == 0 {
		goto a4
	}
	kz = m.G17
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	kB = m.Env.PyErr_GivenExceptionMatches(m, fa, kA)
	a = m.M
	if kB != 0 {
		goto dt
	}
	fb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fb
	e = c
	f = fb
	g = 799
	goto a
a4:
	cN = Fn8640(m, cM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cN
	if cN != 0 {
		E = cN
		goto c9
	}
	e = c
	f = 0
	g = 799
	goto a
dt:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a4
da:
	bx = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(E)+12))
	fc = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < fc {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = fc + 1
du:
	fd = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < fd {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = fd + 1
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bx
	fe = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fe {
		goto a5
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ff
	if ff != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
a5:
	al = cO
	aF = bx
	fg = b + 80
	fh = 2
	goto db
j:
	a3 = c
	a4 = 0
	a5 = F
	a6 = aP
	goto h
a6:
	aM = 0
	aN = F
	aO = 816
	goto p
di:
	f5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f5 == 0 {
		goto dw
	}
	la = m.G17
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	lc = m.Env.PyErr_GivenExceptionMatches(m, f5, lb)
	a = m.M
	if lc == 0 {
		goto a6
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dw:
	f6 = Fn8640(m, cR)
	a = m.M
	if f6 == 0 {
		goto a6
	}
	p = f6
	goto aZ
Y:
	bA = 801
	f2 = m.G1
	Fn8637(m, f2+27328, bA, f2+2181)
	a = m.M
	f3 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < f3 {
		aP = bA
		goto j
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = f4
	if f4 != 0 {
		aP = bA
		goto j
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	a3 = c
	a4 = 0
	a5 = F
	a6 = bA
	goto h
a7:
	fV = 0
	a7 = c
	a8 = fV
	a9 = fR
	ba = fS
	bb = fT
	bc = fV
	bd = fU
	goto o
dc:
	fo = 0
	fp = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if fo <= fp {
		fq = fp
		goto dd
	}
	fR = fo
	fS = n
	fT = 0
	fU = fn
	goto a7
de:
	bz = 818
	kL = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[157])))
	am = Fn8622(m, kM)
	a = m.M
	if am == 0 {
		aP = bz
		goto j
	}
	fB = m.Env.PyObject_IsInstance(m, d, am)
	a = m.M
	if fB == -1 {
		fQ = am
		goto a8
	}
	fC = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fC {
		goto a9
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fD
	if fD != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
a9:
	if fB == 0 {
		goto dx
	}
	kN = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[158])))
	cP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	kO = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(kO)+72))
	if fF == 0 {
		goto dy
	}
	kP = m.T0[fF].(func(*base.Module, int32, int32) int32)(m, cP, fE)
	a = m.M
	Q = kP
dz:
	if Q == 0 {
		aP = bz
		goto j
	}
	kR = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[159])))
	kT = m.G11
	o = Fn8794(m, Q, kS, kT)
	a = m.M
	if o == 0 {
		fQ = Q
		goto a8
	}
	fG = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fG {
		goto ba
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fH
	if fH != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ba:
	kU = m.G12
	if o == kU {
		goto bb
	}
	kV = m.G11
	if o == kV {
		goto bb
	}
	kW = m.G5
	if o != kW {
		goto dA
	}
bb:
	kX = m.G12
	fK = base.B2i32(o == kX)
dB:
	fL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fL {
		goto bc
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fM
	if fM != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bc:
	if fK != 0 {
		goto dC
	}
dx:
	fN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fN {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fN + 1
dD:
	l = c
	j = d
	goto b
aX:
	kK = *(*int32)(unsafe.Add(a, uint32(by)+152))
	fx = m.T0[kK].(func(*base.Module, int32, int32) int32)(m, by, 0)
	a = m.M
	if fx != 0 {
		H = fx
		goto df
	}
	fy = m.G5
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < fz {
		aI = fy
		goto Y
	}
	fA = m.G5
	*(*int32)(unsafe.Add(a, uint32(fA))) = fz + 1
	aI = fA
	goto Y
a8:
	fR = 0
	fS = fQ
	fT = F
	fU = bz
	goto a7
dC:
	kY = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[160])))
	kZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(kZ)+72))
	if fP == 0 {
		goto dE
	}
	k0 = m.T0[fP].(func(*base.Module, int32, int32) int32)(m, d, fO)
	a = m.M
	cQ = k0
dF:
	if cQ != 0 {
		l = c
		j = cQ
		goto b
	}
	a3 = c
	a4 = 0
	a5 = F
	a6 = 819
	goto h
dy:
	kQ = m.Env.PyObject_GetAttr(m, cP, fE)
	a = m.M
	Q = kQ
	goto dz
dA:
	fI = 0
	fJ = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if fI <= fJ {
		fK = fJ
		goto dB
	}
	a3 = c
	a4 = fI
	a5 = o
	a6 = bz
	goto h
dE:
	k1 = m.Env.PyObject_GetAttr(m, d, fO)
	a = m.M
	cQ = k1
	goto dF
dj:
	lg = m.Env.PyObject_GetAttr(m, d, f7)
	a = m.M
	an = lg
	goto dk
dl:
	cS = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(p)+12))
	f9 = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < f9 {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = f9 + 1
dG:
	ga = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < ga {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = ga + 1
dH:
	gb = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gb {
		goto bd
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gc
	if gc != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bd:
	ao = cT
	aK = cS
	gd = b + 80
	ge = 2
	goto dm
dn:
	lk = m.G12
	if t == lk {
		goto be
	}
	ll = m.G11
	if t == ll {
		goto be
	}
	lm = m.G5
	if t != lm {
		goto dI
	}
be:
	ln = m.G12
	gq = base.B2i32(t == ln)
dJ:
	gr = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gr {
		goto bf
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gs
	if gs != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bf:
	gt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gt
	if gq == gt {
		goto dK
	}
	lo = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[155])))
	lp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gv = *(*int32)(unsafe.Add(a, uint32(lp)+72))
	if gv == 0 {
		goto dL
	}
	lq = m.T0[gv].(func(*base.Module, int32, int32) int32)(m, d, gu)
	a = m.M
	R = lq
dM:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = R
	cU = 0
	if R == cU {
		cV = cU
		goto aa
	}
	ls = *(*int32)(unsafe.Add(a, uint32(h)+4))
	lt = m.G32
	if ls != lt {
		goto dN
	}
	gw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gw {
		S = h
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = gw + 1
	S = h
bg:
	gy = 0
	bB = Fn8673(m, R, S, gy)
	a = m.M
	if bB != 0 {
		goto dO
	}
	aM = S
	aN = gy
	aO = aJ
	goto p
aa:
	aM = cV
	aN = 0
	aO = aJ
	goto p
dI:
	gn = 0
	gp = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if gp < gn {
		cV = gn
		goto aa
	}
	gq = gp
	goto dJ
dK:
	gD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gD {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gD + 1
dP:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	lu = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	gE = 0
	gF = m.Env.PyObject_VectorcallMethod(m, lv, b+80, int32(-2147483646), gE)
	a = m.M
	gG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gG {
		goto bh
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gH
	if gH != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bh:
	aL = 0
	if gF != 0 {
		L = c
		N = gF
		O = h
		goto g
	}
	be = c
	bf = aL
	ac = aL
	ad = gE
	bg = h
	ae = aL
	af = aL
	ag = aL
	bF = aJ
	goto z
dL:
	lr = m.Env.PyObject_GetAttr(m, d, gu)
	a = m.M
	R = lr
	goto dM
dN:
	gx = m.Env.PySequence_Tuple(m, h)
	a = m.M
	if gx == 0 {
		cV = cU
		goto aa
	}
	S = gx
	goto bg
dO:
	gz = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gz {
		goto bi
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gA
	if gA != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	gB = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gB {
		L = c
		N = bB
		O = h
		goto g
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gC
	if gC != 0 {
		L = c
		N = bB
		O = h
		goto g
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	L = c
	N = bB
	O = h
	goto g
i:
	I = 0
	J = aV
	K = aW
	goto c
cO:
	gR = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gR {
		goto bj
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gS
	if gS != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bj:
	Fn8603(m, v)
	a = m.M
	Fn8603(m, u)
	a = m.M
	l = c
	j = aC
	goto b
cP:
	gP = 0
	gQ = m.Env.PyObject_IsTrue(m, aR)
	a = m.M
	if gP <= gQ {
		gT = gQ
		goto cQ
	}
	aV = gP
	aW = 795
	goto i
cT:
	gY = 0
	gZ = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if gZ < gY {
		aV = gY
		aW = gX
		goto i
	}
	g0 = gZ
	goto cU
cV:
	g3 = 0
	g4 = m.Env.PyObject_IsTrue(m, aS)
	a = m.M
	if g3 <= g4 {
		g5 = g4
		goto cW
	}
	I = 0
	J = g3
	K = 796
	goto c
cZ:
	ha = 0
	hb = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if hb < ha {
		aV = ha
		aW = g9
		goto i
	}
	hc = hb
	goto c0
d:
	X = *(*int32)(unsafe.Add(a, uint32(c)+32))
	lX = m.G12
	if X == lX {
		goto bk
	}
	lY = m.G11
	if X == lY {
		goto bk
	}
	lZ = m.G5
	if X != lZ {
		goto dQ
	}
bk:
	c2 = *(*int32)(unsafe.Add(a, uint32(X)))
	hs = base.B2i32(c2 < 1073741824)
	ht = m.G12
	if X != ht {
		c5 = X
		hw = hs
		hx = c2
		goto bl
	}
	as = ht
	hy = hs
	hz = c2
dR:
	if hy == 0 {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = hz + 1
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	l5 = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = as
	y = m.Env.PyObject_VectorcallMethod(m, l6, b+80, int32(-2147483646), int32(0))
	a = m.M
	hA = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hA {
		goto bm
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hB
	if hB != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bm:
	if y != 0 {
		goto dT
	}
	I = aq
	J = k
	K = 791
	goto c
aR:
	if hm == 0 {
		k = c1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = hn + 1
	lU = *(*int32)(unsafe.Add(a, uint32(c)+36))
	k = lU
	goto d
c2:
	hj = 0
	hk = m.Env.PyObject_IsTrue(m, W)
	a = m.M
	if !(hj <= hk) {
		I = 0
		J = hj
		K = 790
		goto c
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	hl = base.B2i32(c0 < 1073741824)
	if hk != 0 {
		ar = cZ
		ho = hl
		hp = c0
		goto c3
	}
	c1 = cZ
	hm = hl
	hn = c0
	goto aR
c5:
	aT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aT {
		k = x
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aT + 1
	if aT == 1073741823 {
		k = x
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aT
	if aT != 0 {
		k = x
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	k = x
	goto d
e:
	l7 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l7
	l8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l9 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l9
	ma = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ma
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l8
	mb = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = mb
	mc = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[161])))
	if Y != 0 {
		goto dU
	}
	I = s
	J = k
	K = 784
	goto c
bl:
	if hw == 0 {
		s = c5
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = hx + 1
	l4 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	s = l4
	goto e
dQ:
	hu = m.Env.PyObject_IsTrue(m, X)
	a = m.M
	if !(0 <= hu) {
		I = 0
		J = k
		K = 791
		goto c
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	hv = base.B2i32(c4 < 1073741824)
	if hu != 0 {
		as = c3
		hy = hv
		hz = c4
		goto dR
	}
	c5 = c3
	hw = hv
	hx = c4
	goto bl
dT:
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aU {
		s = y
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aU + 1
	if aU == 1073741823 {
		s = y
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aU
	if aU != 0 {
		s = y
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	s = y
	goto e
dU:
	hC = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hC {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = hC + 1
dV:
	md = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[162])))
	at = m.Env.PyObject_VectorcallMethod(m, me, b+80, int32(-2147483646), Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = at
	hD = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hD {
		goto bn
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hE
	if hE != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	hF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hF {
		goto bo
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hG
	if hG != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bo:
	hH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hH {
		goto bp
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hI
	if hI != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bp:
	hJ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hJ {
		goto bq
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hK
	if hK != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bq:
	if at == 0 {
		hL = 0
		I = hL
		J = hL
		K = 784
		goto c
	}
	mf = m.Env.PyDict_SetItem(m, aC, w, at)
	a = m.M
	if mf != 0 {
		hO = 0
		hP = 784
		goto c6
	}
	hM = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hM {
		goto br
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = hN
	if hN != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
br:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	u = aQ
	v = w
	goto S
ab:
	a2 = 0
	be = c
	bf = i
	ac = a2
	ad = db
	bg = a2
	ae = a2
	af = a2
	ag = a2
	bF = dc
	goto z
bs:
	db = 0
	dc = 774
	goto ab
bt:
	iu = *(*int32)(unsafe.Add(a, uint32(i)+4))
	iv = *(*int32)(unsafe.Add(a, uint32(iu)+52))
	iw = *(*int32)(unsafe.Add(a, uint32(iu)+56))
	if iw == 0 {
		goto bu
	}
	ix = *(*int32)(unsafe.Add(a, uint32(iw)+4))
	if ix == 0 {
		goto bu
	}
	mA = m.T0[ix].(func(*base.Module, int32, int32) int32)(m, i, ab)
	a = m.M
	bE = mA
bv:
	if bE == 0 {
		goto bs
	}
	iy = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < iy {
		goto bw
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = iz
	if iz != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bw:
	iA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = iA
	iR = c
	iS = bE
	df = i
	iT = iA
	goto b0
dW:
	is = *(*int32)(unsafe.Add(a, uint32(i)))
	if is <= 1073741823 {
		goto dX
	}
	l = c
	j = i
	goto b
dY:
	iq = m.Env.PyErr_Occurred(m)
	a = m.M
	if iq == 0 {
		goto bx
	}
	mx = m.G17
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	mz = m.Env.PyErr_GivenExceptionMatches(m, iq, my)
	a = m.M
	if mz != 0 {
		goto dZ
	}
	ir = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ir
	db = ir
	dc = 774
	goto ab
ac:
	db = c9
	dc = 773
	goto ab
by:
	ik = 0
	il = m.Env.PySequence_Contains(m, i, a0)
	a = m.M
	if il < ik {
		c9 = ik
		goto ac
	}
	im = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < im {
		goto bz
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = in
	if in != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	if il != 1 {
		goto dW
	}
	io = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[138])))
	c8 = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[163])))
	mw = *(*int32)(unsafe.Add(a, uint32(c8)+12))
	a1 = m.Env.X_PyDict_GetItem_KnownHash(m, mv, c8, mw)
	a = m.M
	if a1 == 0 {
		goto dY
	}
	ip = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ip {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = ip + 1
d0:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a1
	ab = a1
	goto bt
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d
	ic = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ic {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ic + 1
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	ms = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[164])))
	if aa == 0 {
		goto d2
	}
	id = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < id {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = id + 1
d3:
	mt = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[165])))
	ie = m.Env.PyObject_VectorcallMethod(m, mu, b+80, int32(-2147483647), aa)
	a = m.M
	ig = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ig {
		goto bA
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ih
	if ih != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	ii = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ii {
		goto bB
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ij
	if ij != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bB:
	if ie != 0 {
		l = c
		j = ie
		goto b
	}
d2:
	e = c
	f = 0
	g = 777
	goto a
bZ:
	h8 = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[138])))
	c6 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[163])))
	mo = *(*int32)(unsafe.Add(a, uint32(c6)+12))
	aZ = m.Env.X_PyDict_GetItem_KnownHash(m, mn, c6, mo)
	a = m.M
	if aZ == 0 {
		goto d4
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < h9 {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = h9 + 1
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aZ
	a0 = aZ
	goto by
d4:
	ia = m.Env.PyErr_Occurred(m)
	a = m.M
	if ia == 0 {
		goto bC
	}
	mp = m.G17
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	mr = m.Env.PyErr_GivenExceptionMatches(m, ia, mq)
	a = m.M
	if mr != 0 {
		goto d6
	}
	ib = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ib
	c9 = ib
	goto ac
bC:
	c7 = Fn8640(m, c6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c7
	if c7 != 0 {
		a0 = c7
		goto by
	}
	c9 = 0
	goto ac
d6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bC
bx:
	da = Fn8640(m, c8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = da
	if da != 0 {
		ab = da
		goto bt
	}
	goto bs
dZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bx
dX:
	it = is + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = it
	bh = c
	bi = i
	dg = i
	dh = it
	bj = 0
	goto b1
bu:
	if iv == 0 {
		goto d7
	}
	mB = *(*int32)(unsafe.Add(a, uint32(iv)+12))
	if mB != 0 {
		mC = Fn8826(m, i, ab)
		a = m.M
		bE = mC
		goto bv
	}
d7:
	mD = Fn8827(m, i, ab)
	a = m.M
	bE = mD
	goto bv
}
