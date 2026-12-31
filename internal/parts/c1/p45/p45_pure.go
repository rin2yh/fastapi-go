//go:build !arm64 && !amd64

package p45

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p44"
	"unsafe"
)

func Fn2044(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var lq, b, eo, lr, bJ, ep, cV, eq, cW, er, ls, lt, cX, es, cY, et int32
	var bK, lu, lv, lw, lx, ly, eu, cZ, c0, ev, lz, ew, ex, c1, aR, aS int32
	var lA, lB, lC, lD, ey, lE, aH, i, c2, ez, lF, lG, bL, aT, c3, aU int32
	var lH, c4, eA, lI, lJ, c5, eB, lK, lL, eC, eD, eE, bM, lM, eF, eG int32
	var bN, bO, c6, j, bP, bk, t, p, f, v, u, q, c, r, g, w int32
	var o, E, l, aI, e, z, y, s, lN, lO, eH, lP, c7, eI, c8, eJ int32
	var c9, eK, da, eL, eM, lQ, lR, lS, eN, eO, eP, eQ, lT, lU, lV, lW int32
	var eR, eS, lX, eT, lY, eU, lZ, l4, as, l5, eV, l6, eW, l7, l8, ae int32
	var eX, eY, eZ, l9, e0, ma, e1, mb, mc, Y, e2, e3, md, me, db, Z int32
	var e4, dc, e5, e6, e7, mf, mg, e8, e9, fa, mh, dd, bQ, fb, I, mi int32
	var fc, mj, mk, de, fd, ml, mm, mn, mo, df, fe, bR, ff, fg, fh, fi int32
	var fj, fk, fl, fm, fn, fo, aV, aW, fp, fq, d, C, fr, fs, ft, fu int32
	var fv, fw, mp, mq, aX, dg, fx, fy, fz, mr, ms, mt, mu, mv, mw, mx int32
	var my, fA, fB, mz, aY, h, fC, fD, fE, bS, aJ, mA, fF, fG, fH, fI int32
	var fJ, fK, mB, mC, mD, fL, mE, fM, fN, mF, fO, fP, fQ, mG, fR, mH int32
	var fS, mI, mJ, at, aZ, bl, mK, fT, mL, fU, mM, mN, J, fV, fW, mO int32
	var fX, mP, fY, mQ, mR, aa, fZ, mS, mT, ab, f0, dh, f1, f2, f3, mU int32
	var mV, f4, f5, f6, mW, bT, di, f7, af, mX, f8, mY, mZ, f9, m0, m1 int32
	var m2, m3, ga, gb, bU, gc, gd, ge, gf, gg, gh, m4, a0, gi, gj, bV int32
	var gk, gl, gm, gn, n, k, gp, gq, m5, m6, ag, gr, gs, gt, au, m7 int32
	var m8, m9, na, gu, gv, gw, gx, gy, nb, gz, gA, nc, nd, ne, gB, nf int32
	var gC, gD, gE, ng, nh, A, gF, gG, gH, gI, ni, gJ, gK, nj, nk, nl int32
	var gL, nm, gM, dj, nn, no, gN, gO, np, nq, gP, gQ, nr, dk, ns, bm int32
	var gR, gS, nt, nu, nv, gT, av, nw, gU, nx, gV, ny, nz, aw, gW, gX int32
	var gY, nA, nB, dl, dm, gZ, g0, g1, g2, bn, a1, g3, g4, nC, nD, aK int32
	var g5, g6, g7, g8, bW, g9, ha, nE, hb, nF, hc, nG, nH, F, hd, he int32
	var nI, hf, nJ, hg, nK, nL, a2, nM, nN, bX, hh, hi, hj, hk, hl, hm int32
	var hn, ho, nO, nP, hp, nQ, nR, hq, dn, nS, hr, bo, nT, bp, hs, ht int32
	var hu, hv, bq, hw, nU, hx, hy, nV, nW, nX, nY, nZ, bY, bZ, hz, hA int32
	var hB, b0, b1, hC, hD, hE, hF, do, dp, dq, dr, ds, dt, du, b2, hG int32
	var B, n0, n1, hH, n2, dv, n3, br, hI, hJ, n4, n5, n6, hK, ax, n7 int32
	var hL, n8, hM, n9, oa, ay, hN, hO, hP, ob, oc, dw, dx, hQ, hR, hS int32
	var hT, a3, bs, hU, hV, x, hW, hX, hY, hZ, a4, h0, h1, od, oe, of int32
	var og, h2, h3, h4, oh, dy, h5, oi, h6, az, h7, oj, ok, ol, om, on int32
	var b3, h8, h9, oo, b4, dz, ia, ib, ic, id, ie, bt, ig, ih, dA, dB int32
	var dC, op, oq, ii, ij, or, os, bu, ik, ot, ou, ah, il, im, ov, in int32
	var ow, io, ox, oy, ac, ip, iq, oz, oA, ir, b5, is, dD, it, iu, iv int32
	var iw, ix, oB, iy, oC, iz, iA, iB, oD, iC, oE, oF, dE, iD, oG, dF int32
	var oH, bv, iE, iF, oI, oJ, oK, iG, aA, oL, iH, oM, iI, oN, oO, aB int32
	var iJ, iK, iL, oP, oQ, dG, dH, iM, iN, iO, iP, bw, a5, iQ, iR, aL int32
	var iS, iT, iU, iV, b6, iW, iX, oR, iY, oS, iZ, oT, oU, G, i0, i1 int32
	var oV, i2, oW, i3, oX, oY, a6, oZ, o0, b7, i4, i5, i6, i7, i8, i9 int32
	var ja, jb, jc, jd, b8, b9, je, jf, jg, o1, o2, a7, jh, ji, dI, jj int32
	var jk, jl, jm, dJ, o3, jn, bx, jo, by, jp, jq, o4, ca, jr, js, jt int32
	var ju, aF, o5, jv, o6, jw, o7, o8, ad, jx, o9, pa, cb, jy, dK, jz int32
	var jA, jB, jC, jD, jE, jF, jG, jH, pb, pc, pd, pe, pf, jI, jJ, jK int32
	var jL, jM, jN, jO, jP, cc, jQ, jR, jS, jT, jU, jV, bz, bA, bB, bC int32
	var jW, jX, pg, dL, ph, bD, jY, jZ, pi, pj, pk, j0, aC, pl, j1, pm int32
	var j2, pn, po, aD, j3, j4, j5, pp, pq, dM, dN, j6, j7, j8, j9, a8 int32
	var bE, ka, kb, aM, kc, kd, ke, kf, cd, kg, kh, pr, ki, ps, kj, pt int32
	var pu, H, kk, kl, pv, km, pw, kn, px, py, a9, pz, pA, ce, ko, kp int32
	var kq, kr, ks, kt, ku, kv, kw, cf, kx, pB, dO, dP, dQ, dR, pC, ky int32
	var kz, kA, kB, kC, kD, kE, kF, kG, kH, kI, kJ, kK, kL, dS, dT, dU int32
	var dV, dW, dX, dY, dZ, d0, kM, aE, ba, bb, ai, aj, ak, al, am, an int32
	var ao, ap, aq, ar, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, kN int32
	var K, L, N, O, P, Q, D, R, S, T, U, V, W, X, kO, kP int32
	var d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, cr, cs, ct int32
	var cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, kQ, kR, cG, cH int32
	var cI, aN, cJ, aO, cK, cL, cM, cN, cO, aP, cP, aQ, kS, kT, kU, kV int32
	var kW, kX, kY, kZ, ee, ef, eg, eh, ei, ej, ek, el, em, en, k0, bc int32
	var bd, aG, be, bf, bg, bh, bi, bj, k1, k2, k3, k4, k5, k6, k7, k8 int32
	var k9, la, lb, lc, ld, le, cQ, lf, lg, cR, lh, li, bF, cS, pD, pE int32
	var pF, cT, lj, lk, cU, ll, lm, ln, bG, bH int32
	var pG, pH, pI, lo, lp int64
	var pJ, pK, pL, bI float64
	_, _, _, _ = lw, nZ, pf, pF
	lq = m.G0
	b = lq - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	eo = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = lr
	pG = *(*int64)(unsafe.Add(a, uint32(eo)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = pG
	if l3 == 0 {
		goto ag
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bJ < 0 {
		goto k
	}
	if bJ == 0 {
		goto ag
	}
	ep = l1 + l2<<2
	switch l2 {
	case 0:
		goto bO
	case 1:
		goto ah
	case 2:
		goto bP
	default:
	}
bQ:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	bK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bK + 19665
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bK + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bK + 29060
	lu = m.G16
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	lw = m.Env.PyErr_Format(m, lv, bK+106803, b+32)
	a = m.M
l:
	cU = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cU == 0 {
		goto w
	}
	ll = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < ll {
		goto w
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = lm
	if lm != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
w:
	ln = m.G1
	Fn1914(m, ln+19637, 472, ln+2217)
	a = m.M
	bG = b
	bH = 0
m:
	m.G0 = bG + 112
	return bH
k:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cT == 0 {
		goto l
	}
	lj = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < lj {
		goto l
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = lk
	if lk != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
	goto l
h:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	cS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cS + 19665
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cS + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cS + 29060
	pD = m.G16
	pE = *(*int32)(unsafe.Add(a, uint32(pD)))
	pF = m.Env.PyErr_Format(m, pE, cS+106803, b+64)
	a = m.M
	goto k
bR:
	bF = aR + 2
	goto h
bS:
	bF = aR + 3
	goto h
n:
	lE = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(b)+92))
	i = *(*int32)(unsafe.Add(a, uint32(b)+88))
	c2 = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[2])))
	ez = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < ez {
		bL = c2
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = ez + 1
	lF = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[2])))
	bL = lG
bT:
	aT = 0
	c3 = m.Env.PyList_New(m, aT)
	a = m.M
	if c3 != 0 {
		goto bU
	}
	aU = 0
	ee = aU
	ef = aU
	eg = b
	eh = bL
	ei = aT
	ej = 475
	ek = aU
	el = aU
	em = aU
	en = aU
ai:
	k0 = m.G1
	Fn1914(m, k0+19637, ej, k0+2217)
	a = m.M
	bc = ee
	bd = ef
	aG = eg
	be = eh
	bf = ei
	bg = ek
	bh = el
	bi = em
	bj = en
aj:
	if be == 0 {
		goto x
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < k1 {
		goto x
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = k2
	if k2 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
x:
	if bj == 0 {
		goto y
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < k3 {
		goto y
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = k4
	if k4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
y:
	if bd == 0 {
		goto z
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < k5 {
		goto z
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = k6
	if k6 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
z:
	if bc == 0 {
		goto A
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < k7 {
		goto A
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = k8
	if k8 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
A:
	if bi == 0 {
		goto B
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < k9 {
		goto B
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = la
	if la != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
B:
	if bh == 0 {
		goto C
	}
	lb = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < lb {
		goto C
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = lc
	if lc != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
C:
	if bg == 0 {
		goto D
	}
	ld = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ld {
		goto D
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = le
	if le != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
D:
	cQ = *(*int32)(unsafe.Add(a, uint32(aG)+88))
	if cQ == 0 {
		goto E
	}
	lf = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < lf {
		goto E
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = lg
	if lg != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
E:
	cR = *(*int32)(unsafe.Add(a, uint32(aG)+92))
	if cR == 0 {
		bG = aG
		bH = bf
		goto m
	}
	lh = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < lh {
		bG = aG
		bH = bf
		goto m
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = li
	if li != 0 {
		bG = aG
		bH = bf
		goto m
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
	bG = aG
	bH = bf
	goto m
ak:
	eu = (2 - l2) & 3
	if eu == 0 {
		c1 = l2
		goto bV
	}
	cZ = l2
	c0 = b + 88 + l2<<2
	ev = eu
bW:
	lz = *(*int32)(unsafe.Add(a, uint32(c0)))
	if lz == 0 {
		bF = cZ
		goto h
	}
	ew = cZ + 1
	ex = ev + -1
	if ex != 0 {
		cZ = ew
		c0 = c0 + 4
		ev = ex
		goto bW
	}
	c1 = ew
bV:
	if uint32(l2+1) < 3 {
		goto n
	}
	aR = c1
	aS = b + 88 + c1<<2
bX:
	lA = *(*int32)(unsafe.Add(a, uint32(aS)))
	if lA == 0 {
		bF = aR
		goto h
	}
	lB = *(*int32)(unsafe.Add(a, uint32(aS+4)))
	if lB != 0 {
		goto bY
	}
	bF = aR + 1
	goto h
bO:
	lx = m.G1
	ly = Fn2001(m, l3, ep, b+96, b+88, l2, bJ, lx+19665)
	a = m.M
	if ly < 0 {
		goto k
	}
	goto ak
ag:
	if l2 != 2 {
		goto bQ
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l1)))
	es = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < es {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = es + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	et = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < et {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = et + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cY
	goto n
ah:
	cW = *(*int32)(unsafe.Add(a, uint32(l1)))
	er = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < er {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = er + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cW
	ls = m.G1
	lt = Fn2001(m, l3, ep, b+96, b+88, l2, bJ, ls+19665)
	a = m.M
	if lt < 0 {
		goto k
	}
	if 1 < uint32(l2) {
		goto n
	}
	goto ak
bP:
	cV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < eq {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = eq + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cV
	goto ah
bY:
	lC = *(*int32)(unsafe.Add(a, uint32(aS+8)))
	if lC == 0 {
		goto bR
	}
	lD = *(*int32)(unsafe.Add(a, uint32(aS+12)))
	if lD == 0 {
		goto bS
	}
	ey = aR + 4
	if ey != 2 {
		aR = ey
		aS = aS + 16
		goto bX
	}
	goto n
bU:
	lH = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[3])))
	eA = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < eA {
		c5 = c4
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = eA + 1
	lI = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[3])))
	c5 = lJ
b3:
	eB = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	lK = m.G11
	if eB == lK {
		goto b4
	}
	lL = m.G13
	if eB != lL {
		goto b5
	}
b4:
	eC = 0
	eD = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eD {
		bO = eC
		c6 = eC
		j = aH
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = eD + 1
	eE = 0
	bO = eE
	c6 = eE
	j = aH
al:
	bP = b + 100
	bk = 0
	p = bk
	v = bL
	q = bk
	r = c5
	w = c3
	E = bk
	aI = bk
	z = bk
	s = c6
	t = p
	f = v
	u = q
	c = r
	g = w
	o = E
	l = aI
	e = z
	y = s
a:
	if bO != 0 {
		goto b6
	}
	lN = *(*int32)(unsafe.Add(a, uint32(j)+4))
	lO = m.G11
	eH = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if lN != lO {
		goto b7
	}
	if eH <= y {
		goto o
	}
	lP = *(*int32)(unsafe.Add(a, uint32(j)+12))
	c7 = *(*int32)(unsafe.Add(a, uint32(lP+y<<2)))
	eI = *(*int32)(unsafe.Add(a, uint32(c7)))
	if eI < 1073741824 {
		c9 = c7
		eK = eI
		goto am
	}
	da = c7
an:
	d = da
	C = y + 1
b8:
	if t == 0 {
		goto F
	}
	fr = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fr {
		goto F
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fs
	if fs != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
F:
	ft = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ft {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ft + 1
b9:
	if u == 0 {
		goto G
	}
	fu = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fu {
		goto G
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fv
	if fv != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
G:
	fw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mp = m.G27
	mq = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[4])))
	if fw != mp {
		goto ca
	}
	dg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dg&1 == 0 {
		goto cb
	}
	fx = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fx {
		h = aX
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = fx + 1
	h = aX
ao:
	fC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fC {
		goto ap
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fD
	if fD != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ap:
	fE = 478
	bS = 0
	aJ = Fn2018(m, d, bS, bS)
	a = m.M
	if aJ == bS {
		ba = bS
		bb = fE
		goto e
	}
	mA = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[5])))
	if aJ != fF {
		goto cc
	}
	fI = 0
cd:
	fJ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fJ {
		goto aq
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fK
	if fK != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aq:
	mB = m.G5
	mC = m.G14
	mD = m.G26
	fL = base.B2i32(f == mD) | (base.B2i32(f == mC) | base.B2i32(f == mB))
	if fI != 0 {
		goto ce
	}
	if fL == 0 {
		goto cf
	}
	mE = m.G26
	jW = base.B2i32(f == mE)
cg:
	if jW != 0 {
		goto ch
	}
	jX = m.G1
	pg = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[6])))
	dL = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[7])))
	ph = *(*int32)(unsafe.Add(a, uint32(dL)+12))
	bD = m.Env.X_PyDict_GetItem_KnownHash(m, pg, dL, ph)
	a = m.M
	if bD == 0 {
		goto ci
	}
	jY = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < jY {
		aC = bD
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = jY + 1
	aC = bD
ar:
	pl = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[8])))
	pm = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	j2 = *(*int32)(unsafe.Add(a, uint32(pm)+72))
	if j2 == 0 {
		goto cj
	}
	pn = m.T0[j2].(func(*base.Module, int32, int32) int32)(m, aC, j1)
	a = m.M
	aD = pn
ck:
	j3 = 483
	if aD != 0 {
		goto cl
	}
	ky = 0
	kz = j3
	kA = aC
cm:
	kB = ky
	kC = f
	kD = kz
	kE = g
	kF = kA
cn:
	kG = kB
	kH = kC
	kI = kD
	kJ = kE
	kK = kF
co:
	kL = 0
	K = d
	L = kL
	N = c
	O = kG
	P = kH
	Q = kL
	D = h
	R = kI
	S = o
	T = e
	U = kJ
	V = j
	W = l
	X = kK
b:
	kO = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < kO {
		goto as
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = kP
	if kP != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
as:
	d1 = K
	d2 = N
	d3 = O
	d4 = P
	d5 = Q
	d6 = R
	d7 = S
	d8 = T
	d9 = U
	ea = X
	eb = V
	ec = W
	ed = L
cp:
	if eb == 0 {
		cG = d1
		cH = d2
		cI = b
		aN = d3
		cJ = d4
		aO = d5
		cK = aT
		cL = d6
		cM = d7
		cN = d8
		cO = d9
		aP = ea
		cP = ec
		aQ = ed
		goto H
	}
	cr = d1
	cs = d2
	ct = b
	cu = d3
	cv = d4
	cw = d5
	cx = aT
	cy = d6
	cz = d7
	cA = d8
	cB = d9
	cC = ea
	cD = eb
	cE = ec
	cF = ed
cq:
	kQ = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < kQ {
		cG = cr
		cH = cs
		cI = ct
		aN = cu
		cJ = cv
		aO = cw
		cK = cx
		cL = cy
		cM = cz
		cN = cA
		cO = cB
		aP = cC
		cP = cE
		aQ = cF
		goto H
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = kR
	if kR != 0 {
		cG = cr
		cH = cs
		cI = ct
		aN = cu
		cJ = cv
		aO = cw
		cK = cx
		cL = cy
		cM = cz
		cN = cA
		cO = cB
		aP = cC
		cP = cE
		aQ = cF
		goto H
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
	cG = cr
	cH = cs
	cI = ct
	aN = cu
	cJ = cv
	aO = cw
	cK = cx
	cL = cy
	cM = cz
	cN = cA
	cO = cB
	aP = cC
	cP = cE
	aQ = cF
H:
	if aN == 0 {
		goto I
	}
	kS = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < kS {
		goto I
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = kT
	if kT != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
I:
	if aQ == 0 {
		goto J
	}
	kU = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < kU {
		goto J
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = kV
	if kV != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
J:
	if aP == 0 {
		goto K
	}
	kW = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < kW {
		goto K
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = kX
	if kX != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
K:
	if aO == 0 {
		goto L
	}
	kY = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < kY {
		goto L
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = kZ
	if kZ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
L:
	ee = cG
	ef = cH
	eg = cI
	eh = cJ
	ei = cK
	ej = cL
	ek = cM
	el = cP
	em = cN
	en = cO
	goto ai
p:
	kN = 0
	K = cg
	L = ch
	N = ci
	O = cj
	P = ck
	Q = kN
	D = cl
	R = cm
	S = o
	T = cn
	U = co
	V = cp
	W = cq
	X = kN
	goto b
c:
	cg = ai
	ch = 0
	ci = aj
	cj = ak
	ck = al
	cl = am
	cm = an
	cn = ao
	co = ap
	cp = aq
	cq = ar
	goto p
e:
	ai = d
	aj = c
	ak = ba
	al = f
	am = h
	an = bb
	ao = e
	ap = g
	aq = j
	ar = l
	goto c
at:
	kM = 476
	aE = 0
	if dV == aE {
		d1 = dS
		d2 = dT
		d3 = aE
		d4 = dU
		d5 = aE
		d6 = kM
		d7 = dX
		d8 = dY
		d9 = dW
		ea = aE
		eb = dZ
		ec = d0
		ed = aE
		goto cp
	}
	K = dS
	L = aE
	N = dT
	O = aE
	P = dU
	Q = aE
	D = dV
	R = kM
	S = dX
	T = dY
	U = dW
	V = dZ
	W = d0
	X = aE
	goto b
b5:
	bM = m.Env.PyObject_GetIter(m, aH)
	a = m.M
	if bM != 0 {
		goto cr
	}
	eG = 0
cs:
	bN = 0
	dS = bN
	dT = bN
	dU = bL
	dV = c5
	dW = c3
	dX = 0
	dY = bN
	dZ = eG
	d0 = bN
	goto at
cr:
	lM = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(lM)+112))
	if eF != 0 {
		bO = eF
		c6 = -1
		j = bM
		goto al
	}
	eG = bM
	goto cs
au:
	ba = 0
	bb = 483
	goto e
av:
	ai = d
	aj = c
	ak = cd
	al = f
	am = h
	an = kk
	ao = aM
	ap = g
	aq = j
	ar = l
	goto c
ct:
	ba = 0
	bb = 486
	goto e
o:
	eN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eN {
		goto aw
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eO
	if eO != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aw:
	eP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eP {
		goto ax
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eQ
	if eQ != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ax:
	lT = m.G26
	if f == lT {
		goto ay
	}
	lU = m.G14
	if f == lU {
		goto ay
	}
	lV = m.G5
	if f != lV {
		goto cu
	}
ay:
	lW = m.G26
	eS = base.B2i32(f == lW)
cv:
	if eS == 0 {
		goto q
	}
	lX = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[9])))
	lY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(lY)+72))
	if eU == 0 {
		goto cw
	}
	lZ = m.T0[eU].(func(*base.Module, int32, int32) int32)(m, i, eT)
	a = m.M
	as = lZ
cx:
	if as != 0 {
		goto cy
	}
	fq = 529
cz:
	ee = t
	ef = u
	eg = b
	eh = f
	ei = aT
	ej = fq
	ek = o
	el = l
	em = e
	en = g
	goto ai
b6:
	eL = m.T0[bO].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if eL != 0 {
		d = eL
		C = y
		goto b8
	}
	eM = m.Env.PyErr_Occurred(m)
	a = m.M
	if eM == 0 {
		goto o
	}
	lQ = m.G15
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	lS = Fn1937(m, eM, lR)
	a = m.M
	if lS != 0 {
		goto cA
	}
	dS = t
	dT = u
	dU = f
	dV = c
	dW = g
	dX = o
	dY = e
	dZ = j
	d0 = l
	goto at
am:
	*(*int32)(unsafe.Add(a, uint32(c9))) = eK + 1
	da = c9
	goto an
b7:
	if eH <= y {
		goto o
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(j+16+y<<2)))
	eJ = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < eJ {
		da = c8
		goto an
	}
	c9 = c8
	eK = eJ
	goto am
cA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
cu:
	eR = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= eR {
		eS = eR
		goto cv
	}
	fq = 528
	goto cz
f:
	fp = 0
	cr = t
	cs = u
	ct = b
	cu = fp
	cv = f
	cw = aV
	cx = aT
	cy = 529
	cz = o
	cA = e
	cB = g
	cC = aW
	cD = ae
	cE = l
	cF = fp
	goto cq
q:
	fl = m.G5
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < fm {
		fo = fl
		goto cB
	}
	fn = m.G5
	*(*int32)(unsafe.Add(a, uint32(fn))) = fm + 1
	fo = fn
cB:
	bc = t
	bd = u
	aG = b
	be = f
	bf = fo
	bg = o
	bh = l
	bi = e
	bj = g
	goto aj
cw:
	l4 = m.Env.PyObject_GetAttr(m, i, eT)
	a = m.M
	as = l4
	goto cx
cy:
	l5 = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[10])))
	l6 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(l6)+72))
	if eW == 0 {
		goto cC
	}
	l7 = m.T0[eW].(func(*base.Module, int32, int32) int32)(m, as, eV)
	a = m.M
	ae = l7
cD:
	if ae != 0 {
		goto cE
	}
	eX = 0
	ai = t
	aj = u
	ak = eX
	al = f
	am = as
	an = 529
	ao = e
	ap = g
	aq = eX
	ar = l
	goto c
cC:
	l8 = m.Env.PyObject_GetAttr(m, as, eV)
	a = m.M
	ae = l8
	goto cD
cE:
	eY = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eY {
		goto az
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eZ
	if eZ != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
az:
	l9 = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[11])))
	ma = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(ma)+72))
	if e1 == 0 {
		goto cF
	}
	mb = m.T0[e1].(func(*base.Module, int32, int32) int32)(m, i, e0)
	a = m.M
	Y = mb
cG:
	if Y != 0 {
		goto cH
	}
	e2 = 0
	aV = e2
	aW = e2
	goto f
cF:
	mc = m.Env.PyObject_GetAttr(m, i, e0)
	a = m.M
	Y = mc
	goto cG
cH:
	e3 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < e3 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = e3 + 1
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
	md = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Y
	db = 0
	Z = m.Env.PyObject_VectorcallMethod(m, me, b+96, int32(-2147483646), db)
	a = m.M
	e4 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < e4 {
		goto M
	}
	dc = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dc
	if dc != 0 {
		e6 = dc
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	e5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < e5 {
		goto M
	}
	e6 = e5
cJ:
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = e7
	if e7 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
M:
	if Z == 0 {
		aV = db
		aW = 0
		goto f
	}
	mf = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	mg = m.G13
	if mf != mg {
		goto cK
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if e8 <= 1073741823 {
		goto cL
	}
	I = Z
N:
	mi = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(mi)+64))
	if fc == 0 {
		goto cM
	}
	mj = m.G1
	mk = m.Env.Py_EnterRecursiveCall(m, mj+14034)
	a = m.M
	if mk != 0 {
		aV = db
		aW = I
		goto f
	}
	de = 0
	fd = m.T0[fc].(func(*base.Module, int32, int32, int32) int32)(m, ae, I, de)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fd != 0 {
		bR = fd
		goto aA
	}
	ml = m.Env.PyErr_Occurred(m)
	a = m.M
	if ml != 0 {
		aV = de
		aW = I
		goto f
	}
	mm = m.G1
	mn = m.G24
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	m.Env.PyErr_SetString(m, mo, mm+53319)
	a = m.M
	aV = de
	aW = I
	goto f
aB:
	if 1073741823 < dd {
		I = bQ
		goto N
	}
	fb = dd + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fb
	if fb != 0 {
		I = bQ
		goto N
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	I = bQ
	goto N
cK:
	fa = m.Env.PySequence_Tuple(m, Z)
	a = m.M
	if fa != 0 {
		goto cN
	}
	ai = t
	aj = u
	ak = 0
	al = f
	am = Z
	an = 529
	ao = e
	ap = g
	aq = ae
	ar = l
	goto c
cL:
	e9 = e8 + 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = e9
	dd = e9
	bQ = Z
	goto aB
cN:
	mh = *(*int32)(unsafe.Add(a, uint32(Z)))
	dd = mh
	bQ = fa
	goto aB
aA:
	ff = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ff {
		goto aC
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fg
	if fg != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aC:
	fh = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fh {
		goto aD
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fi
	if fi != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aD:
	fj = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < fj {
		goto q
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = fk
	if fk != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
	goto q
cM:
	df = 0
	fe = m.Env.PyObject_Call(m, ae, I, df)
	a = m.M
	if fe == df {
		aV = df
		aW = I
		goto f
	}
	bR = fe
	goto aA
i:
	if aY != 0 {
		h = aY
		goto ao
	}
	ai = d
	aj = c
	ak = 0
	al = f
	am = c
	an = 476
	ao = e
	ap = g
	aq = j
	ar = l
	goto c
cO:
	fA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if fy != 0 {
		goto cP
	}
	fB = fA
cQ:
	mz = m.Env.PyLong_FromLong(m, fB+1)
	a = m.M
	aY = mz
	goto i
ca:
	mw = m.G25
	if fw != mw {
		goto cR
	}
	pJ = *(*float64)(unsafe.Add(a, uint32(c)+8))
	mx = m.Env.PyFloat_FromDouble(m, base.F64_add(pJ, float64(1)))
	a = m.M
	aY = mx
	goto i
cb:
	fy = dg & 2
	fz = int32(uint32(dg) >> 3)
	if fz == 1 {
		goto cO
	}
	if fz != 2 {
		goto cS
	}
	pH = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	pI = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	lo = pH<<30 | pI
	if fy != 0 {
		goto cT
	}
	lp = lo
cU:
	mr = m.Env.PyLong_FromLongLong(m, lp+1)
	a = m.M
	aY = mr
	goto i
cS:
	ms = m.G27
	mt = *(*int32)(unsafe.Add(a, uint32(ms)+48))
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	mv = m.T0[mu].(func(*base.Module, int32, int32) int32)(m, c, aX)
	a = m.M
	aY = mv
	goto i
cT:
	lp = 0 - lo
	goto cU
cR:
	my = m.Env.PyNumber_Add(m, c, aX)
	a = m.M
	aY = my
	goto i
cP:
	fB = 0 - fA
	goto cQ
cc:
	fG = 0
	fH = m.Env.PyUnicode_Contains(m, fF, aJ)
	a = m.M
	if !(fG <= fH) {
		cg = d
		ch = fG
		ci = c
		cj = aJ
		ck = f
		cl = h
		cm = fE
		cn = e
		co = g
		cp = j
		cq = l
		goto p
	}
	fI = base.B2i32(fH != 1)
	goto cd
aE:
	pC = m.Env.PyList_Append(m, g, d)
	a = m.M
	if pC != -1 {
		p = d
		q = c
		r = h
		s = C
		t = p
		u = q
		c = r
		y = s
		goto a
	}
	goto ct
O:
	p = d
	v = dO
	q = c
	r = h
	w = dP
	E = dQ
	z = dR
	s = C
	t = p
	f = v
	u = q
	c = r
	g = w
	o = E
	e = z
	y = s
	goto a
ce:
	if fL == 0 {
		goto cV
	}
	mF = m.G26
	fQ = base.B2i32(f == mF)
cW:
	if fQ != 0 {
		goto cX
	}
	n = g
	k = f
P:
	gp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gp {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gp + 1
cY:
	gq = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = m5
	m6 = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	ag = m.Env.PyObject_VectorcallMethod(m, m6, b+96, int32(-2147483646), int32(0))
	a = m.M
	gr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gr {
		goto aF
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gs
	if gs != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aF:
	gt = 492
	au = 0
	if ag == au {
		cc = gt
		goto r
	}
	m7 = m.G26
	if ag == m7 {
		goto aG
	}
	m8 = m.G14
	if ag == m8 {
		goto aG
	}
	m9 = m.G5
	if ag != m9 {
		goto cZ
	}
aG:
	na = m.G26
	gw = base.B2i32(ag == na)
c0:
	gx = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gx {
		goto aH
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gy
	if gy != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aH:
	if gw == 0 {
		goto c1
	}
	nb = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[3])))
	if c == gz {
		goto aI
	}
	gA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nc = m.G27
	if gA != nc {
		goto c2
	}
	nd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	du = nd & 1
aJ:
	if du != 0 {
		goto aI
	}
	b2 = 500
	hG = m.Env.PyObject_Size(m, aH)
	a = m.M
	if hG == -1 {
		cc = b2
		goto r
	}
	B = m.Env.PyLong_FromSsize_t(m, hG+-1)
	a = m.M
	if B == 0 {
		cc = b2
		goto r
	}
	n0 = m.G5
	if B != n0 {
		goto c3
	}
	n1 = m.G5
	if c != n1 {
		goto aK
	}
	ah = 1
d:
	il = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < il {
		goto aL
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = im
	if im != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aL:
	if ah == 0 {
		goto c4
	}
	ov = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[15])))
	ow = *(*int32)(unsafe.Add(a, uint32(i)+4))
	io = *(*int32)(unsafe.Add(a, uint32(ow)+72))
	if io == 0 {
		goto c5
	}
	ox = m.T0[io].(func(*base.Module, int32, int32) int32)(m, i, in)
	a = m.M
	ac = ox
c6:
	ip = 504
	if ac == 0 {
		cc = ip
		goto r
	}
	iq = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < iq {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = iq + 1
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	oz = m.G1
	oA = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ac
	ir = 0
	b5 = m.Env.PyObject_VectorcallMethod(m, oA, b+96, int32(-2147483646), ir)
	a = m.M
	is = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < is {
		goto Q
	}
	dD = is + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dD
	if dD != 0 {
		iu = dD
		goto c8
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	it = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < it {
		goto Q
	}
	iu = it
c8:
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = iv
	if iv != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
Q:
	if b5 == 0 {
		b8 = ir
		b9 = ip
		goto s
	}
	iw = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < iw {
		goto aM
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = ix
	if ix != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
aM:
	oB = m.G5
	iy = *(*int32)(unsafe.Add(a, uint32(oB)))
	if 1073741823 < iy {
		goto c9
	}
	oC = m.G5
	*(*int32)(unsafe.Add(a, uint32(oC))) = iy + 1
c9:
	iz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < iz {
		goto aN
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = iA
	if iA != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aN:
	iB = *(*int32)(unsafe.Add(a, uint32(j)))
	oD = m.G5
	if 1073741823 < iB {
		dE = oD
		goto aO
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = iC
	oE = m.G5
	if iC != 0 {
		dE = oE
		goto aO
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	oF = m.G5
	dE = oF
aO:
	bc = d
	bd = c
	aG = b
	be = k
	bf = dE
	bg = o
	bh = l
	bi = e
	bj = n
	goto aj
cf:
	fM = 0
	fN = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if fM <= fN {
		jW = fN
		goto cg
	}
	ba = fM
	bb = 479
	goto e
cV:
	fO = 0
	fP = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if fO <= fP {
		fQ = fP
		goto cW
	}
	ba = fO
	bb = 488
	goto e
j:
	kG = 0
	kH = bz
	kI = bA
	kJ = bB
	kK = bC
	goto co
aP:
	jV = 0
	K = d
	L = jQ
	N = c
	O = jV
	P = jR
	Q = jV
	D = h
	R = jS
	S = o
	T = e
	U = jT
	V = j
	W = l
	X = jU
	goto b
aQ:
	jQ = J
	jR = f
	jS = aZ
	jT = g
	jU = bl
	goto aP
R:
	K = d
	L = J
	N = c
	O = 0
	P = f
	Q = af
	D = h
	R = aZ
	S = o
	T = e
	U = g
	V = j
	W = l
	X = bl
	goto b
cX:
	mG = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[9])))
	mH = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(mH)+72))
	if fS == 0 {
		goto da
	}
	mI = m.T0[fS].(func(*base.Module, int32, int32) int32)(m, i, fR)
	a = m.M
	at = mI
db:
	aZ = 489
	bl = 0
	if at != 0 {
		goto dc
	}
	bz = f
	bA = aZ
	bB = g
	bC = bl
	goto j
da:
	mJ = m.Env.PyObject_GetAttr(m, i, fR)
	a = m.M
	at = mJ
	goto db
dc:
	mK = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[10])))
	mL = *(*int32)(unsafe.Add(a, uint32(at)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(mL)+72))
	if fU == 0 {
		goto dd
	}
	mM = m.T0[fU].(func(*base.Module, int32, int32) int32)(m, at, fT)
	a = m.M
	J = mM
de:
	if J == 0 {
		ky = at
		kz = aZ
		kA = bl
		goto cm
	}
	fV = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fV {
		goto aR
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fW
	if fW != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aR:
	mO = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[11])))
	mP = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(mP)+72))
	if fY == 0 {
		goto df
	}
	mQ = m.T0[fY].(func(*base.Module, int32, int32) int32)(m, i, fX)
	a = m.M
	aa = mQ
dg:
	if aa == 0 {
		goto aQ
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fZ {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = fZ + 1
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
	mS = m.G1
	mT = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aa
	ab = m.Env.PyObject_VectorcallMethod(m, mT, b+96, int32(-2147483646), int32(0))
	a = m.M
	f0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < f0 {
		goto S
	}
	dh = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dh
	if dh != 0 {
		f2 = dh
		goto di
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	f1 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < f1 {
		goto S
	}
	f2 = f1
di:
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = f3
	if f3 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
S:
	if ab == 0 {
		goto aQ
	}
	mU = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	mV = m.G13
	if mU != mV {
		goto dj
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if f4 <= 1073741823 {
		goto dk
	}
	af = ab
T:
	mX = *(*int32)(unsafe.Add(a, uint32(J)+4))
	f8 = *(*int32)(unsafe.Add(a, uint32(mX)+64))
	if f8 == 0 {
		goto dl
	}
	mY = m.G1
	mZ = m.Env.Py_EnterRecursiveCall(m, mY+14034)
	a = m.M
	if mZ != 0 {
		goto R
	}
	f9 = m.T0[f8].(func(*base.Module, int32, int32, int32) int32)(m, J, af, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if f9 != 0 {
		bU = f9
		goto aS
	}
	m0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if m0 != 0 {
		goto R
	}
	m1 = m.G1
	m2 = m.G24
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	m.Env.PyErr_SetString(m, m3, m1+53319)
	a = m.M
	goto R
dd:
	mN = m.Env.PyObject_GetAttr(m, at, fT)
	a = m.M
	J = mN
	goto de
df:
	mR = m.Env.PyObject_GetAttr(m, i, fX)
	a = m.M
	aa = mR
	goto dg
aT:
	if 1073741823 < di {
		af = bT
		goto T
	}
	f7 = di + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = f7
	if f7 != 0 {
		af = bT
		goto T
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	af = bT
	goto T
dj:
	f6 = m.Env.PySequence_Tuple(m, ab)
	a = m.M
	if f6 != 0 {
		goto dm
	}
	K = d
	L = J
	N = c
	O = ab
	P = f
	Q = 0
	D = h
	R = aZ
	S = o
	T = e
	U = g
	V = j
	W = l
	X = bl
	goto b
dk:
	f5 = f4 + 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = f5
	bT = ab
	di = f5
	goto aT
dm:
	mW = *(*int32)(unsafe.Add(a, uint32(ab)))
	bT = f6
	di = mW
	goto aT
aS:
	gc = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gc {
		goto aU
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gd
	if gd != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aU:
	ge = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ge {
		goto aV
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gf
	if gf != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aV:
	gg = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < gg {
		goto aW
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = gh
	if gh != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
aW:
	m4 = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[2])))
	gi = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gi {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = gi + 1
dn:
	gj = 0
	bV = m.Env.PyList_New(m, gj)
	a = m.M
	if bV != 0 {
		goto do
	}
	cg = d
	ch = gj
	ci = c
	cj = a0
	ck = f
	cl = h
	cm = 490
	cn = e
	co = g
	cp = j
	cq = l
	goto p
dl:
	ga = 0
	gb = m.Env.PyObject_Call(m, J, af, ga)
	a = m.M
	if gb != 0 {
		bU = gb
		goto aS
	}
	K = d
	L = J
	N = c
	O = ga
	P = f
	Q = af
	D = h
	R = aZ
	S = o
	T = e
	U = g
	V = j
	W = l
	X = 0
	goto b
do:
	gk = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gk {
		goto aX
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gl
	if gl != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aX:
	gm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gm {
		n = bV
		k = a0
		goto P
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gn
	if gn != 0 {
		n = bV
		k = a0
		goto P
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = bV
	k = a0
	goto P
r:
	bz = k
	bA = cc
	bB = n
	bC = au
	goto j
aY:
	jP = 0
	K = d
	L = jP
	N = c
	O = jL
	P = k
	Q = jM
	D = h
	R = jN
	S = o
	T = e
	U = n
	V = j
	W = jO
	X = jP
	goto b
aZ:
	jL = jI
	jM = jJ
	jN = jK
	jO = l
	goto aY
cZ:
	gu = 0
	gv = m.Env.PyObject_IsTrue(m, ag)
	a = m.M
	if gv < gu {
		jI = gu
		jJ = ag
		jK = gt
		goto aZ
	}
	gw = gv
	goto c0
a0:
	bz = k
	bA = 495
	bB = n
	bC = au
	goto j
t:
	ai = d
	aj = c
	ak = a4
	al = k
	am = h
	an = dI
	ao = e
	ap = n
	aq = j
	ar = x
	goto c
a1:
	ai = aF
	aj = c
	ak = a4
	al = k
	am = h
	an = 498
	ao = e
	ap = n
	aq = j
	ar = x
	goto c
a2:
	pb = *(*int32)(unsafe.Add(a, uint32(jm)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = pb
	pc = m.G1
	pd = m.G16
	pe = *(*int32)(unsafe.Add(a, uint32(pd)))
	pf = m.Env.PyErr_Format(m, pe, pc+71830, b+16)
	a = m.M
	ai = d
	aj = c
	ak = a4
	al = k
	am = h
	an = dI
	ao = e
	ap = n
	aq = j
	ar = x
	goto c
a3:
	p = jE
	v = k
	q = c
	r = h
	w = n
	E = jF
	aI = jG
	z = jH
	s = C
	t = p
	f = v
	u = q
	c = r
	g = w
	o = E
	l = aI
	e = z
	y = s
	goto a
a4:
	if je != 0 {
		goto dp
	}
	aF = d
U:
	o5 = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[9])))
	o6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	jw = *(*int32)(unsafe.Add(a, uint32(o6)+72))
	if jw == 0 {
		goto dq
	}
	o7 = m.T0[jw].(func(*base.Module, int32, int32) int32)(m, i, jv)
	a = m.M
	ad = o7
dr:
	if ad == 0 {
		goto a1
	}
	jx = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < jx {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = jx + 1
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aF
	o9 = m.G1
	pa = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ad
	cb = m.Env.PyObject_VectorcallMethod(m, pa, b+96, int32(-2147483646), int32(0))
	a = m.M
	jy = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < jy {
		goto V
	}
	dK = jy + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dK
	if dK != 0 {
		jA = dK
		goto dt
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	jz = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < jz {
		goto V
	}
	jA = jz
dt:
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = jB
	if jB != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
V:
	if cb == 0 {
		goto a1
	}
	jC = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < jC {
		p = aF
		v = k
		q = c
		r = h
		w = n
		aI = x
		s = C
		t = p
		f = v
		u = q
		c = r
		g = w
		l = aI
		y = s
		goto a
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = jD
	if jD != 0 {
		p = aF
		v = k
		q = c
		r = h
		w = n
		aI = x
		s = C
		t = p
		f = v
		u = q
		c = r
		g = w
		l = aI
		y = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
	jE = aF
	jF = o
	jG = x
	jH = e
	goto a3
s:
	ai = d
	aj = c
	ak = b8
	al = k
	am = h
	an = b9
	ao = e
	ap = n
	aq = j
	ar = l
	goto c
a5:
	bz = k
	bA = 508
	bB = n
	bC = au
	goto j
a6:
	ai = d
	aj = c
	ak = b6
	al = k
	am = h
	an = i0
	ao = aL
	ap = n
	aq = j
	ar = l
	goto c
a7:
	jE = d
	jF = jc
	jG = l
	jH = jd
	goto a3
g:
	ah = 0
	goto d
du:
	ot = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ou = *(*int32)(unsafe.Add(a, uint32(B)+12))
	ah = base.B2i32(ot-ou == 0)
	goto d
u:
	ik = 0
	if bu < ik {
		jI = ik
		jJ = B
		jK = b2
		goto aZ
	}
	ah = bu
	goto d
aK:
	or = m.Env.PyObject_RichCompare(m, c, B, int32(2))
	a = m.M
	os = Fn2026(m, or)
	a = m.M
	bu = os
	goto u
c3:
	if c == B {
		ah = 1
		goto d
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oh = m.G25
	if h4 != oh {
		goto dv
	}
	bI = *(*float64)(unsafe.Add(a, uint32(c)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if 15 < uint32(dy) {
		goto dw
	}
	h5 = 1
	oi = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if base.F64_eq(bI, base.F64_convert_i32_s(oi*(h5-dy&3))) != 0 {
		ah = h5
		goto d
	}
	goto g
aI:
	hH = m.G1
	n2 = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[6])))
	dv = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[18])))
	n3 = *(*int32)(unsafe.Add(a, uint32(dv)+12))
	br = m.Env.X_PyDict_GetItem_KnownHash(m, n2, dv, n3)
	a = m.M
	if br == 0 {
		goto dx
	}
	hI = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < hI {
		ax = br
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = hI + 1
	ax = br
a8:
	n7 = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[19])))
	n8 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	hM = *(*int32)(unsafe.Add(a, uint32(n8)+72))
	if hM == 0 {
		goto dy
	}
	n9 = m.T0[hM].(func(*base.Module, int32, int32) int32)(m, ax, hL)
	a = m.M
	ay = n9
dz:
	hN = 495
	if ay != 0 {
		goto dA
	}
	jQ = ax
	jR = k
	jS = hN
	jT = n
	jU = au
	goto aP
c1:
	gD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gD {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gD + 1
dB:
	gE = m.G1
	ng = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ng
	nh = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	A = m.Env.PyObject_VectorcallMethod(m, nh, b+96, int32(-2147483646), int32(0))
	a = m.M
	gF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gF {
		goto a9
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gG
	if gG != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a9:
	if A != 0 {
		goto dC
	}
	bz = k
	bA = 514
	bB = n
	bC = au
	goto j
c2:
	ne = m.G25
	if gA == ne {
		pK = *(*float64)(unsafe.Add(a, uint32(c)+8))
		du = base.F64_eq(pK, float64(0))
		goto aJ
	}
	gB = 0
	nf = m.Env.PyObject_RichCompare(m, c, gz, int32(2))
	a = m.M
	gC = Fn2026(m, nf)
	a = m.M
	if gB <= gC {
		du = gC
		goto aJ
	}
	b8 = gB
	b9 = 493
	goto s
dC:
	if o == 0 {
		goto W
	}
	gH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gH {
		goto W
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gI
	if gI != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
W:
	ni = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[3])))
	if A == gJ {
		goto ba
	}
	gK = *(*int32)(unsafe.Add(a, uint32(A)+4))
	nj = m.G27
	if gK != nj {
		goto dD
	}
	nk = *(*int32)(unsafe.Add(a, uint32(A)+8))
	dj = nk & 1
bb:
	if dj != 0 {
		goto ba
	}
	nn = m.G1
	no = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[22])))
	if no == 0 {
		goto bc
	}
	gN = 0
	gO = 524
	np = m.G1
	nq = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[3])))
	gP = Fn2045(m, A, nq)
	a = m.M
	if gN <= gP {
		goto dE
	}
	b0 = gN
	b1 = gO
X:
	hC = b0
	hD = b1
	hE = e
dF:
	hF = 0
	do = hF
	dp = hC
	dq = k
	dr = hD
	ds = hE
	dt = hF
bd:
	K = d
	L = do
	N = c
	O = dp
	P = dq
	Q = 0
	D = h
	R = dr
	S = A
	T = ds
	U = n
	V = j
	W = l
	X = dt
	goto b
be:
	do = 0
	dp = hz
	dq = hA
	dr = hB
	ds = e
	dt = au
	goto bd
v:
	hz = 0
	hA = bY
	hB = bZ
	goto be
bf:
	bY = k
	bZ = 520
	goto v
bg:
	hC = bW
	hD = hd
	hE = aK
	goto dF
bc:
	hq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(hq)+56))
	if dn == 0 {
		goto bh
	}
	nS = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	if nS == 0 {
		goto bh
	}
	hr = m.G5
	bo = m.Env.PySlice_New(m, hr, A, hr)
	a = m.M
	if bo == 0 {
		goto bi
	}
	nT = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	bp = m.T0[nT].(func(*base.Module, int32, int32) int32)(m, d, bo)
	a = m.M
	hs = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < hs {
		goto bj
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = ht
	if ht != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
bj:
	if bp == 0 {
		goto bi
	}
	hu = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hu {
		goto bk
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hv
	if hv != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bk:
	bq = m.Env.PyList_New(m, int32(1))
	a = m.M
	if bq != 0 {
		goto dG
	}
	bY = bp
	bZ = 526
	goto v
dE:
	if gP != 0 {
		goto bc
	}
	nO = m.G1
	nP = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[23])))
	hp = 0
	nQ = m.G12
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	Fn1948(m, nR, nP, hp)
	a = m.M
	b0 = hp
	b1 = gO
	goto X
ba:
	gQ = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[6])))
	dk = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[7])))
	ns = *(*int32)(unsafe.Add(a, uint32(dk)+12))
	bm = m.Env.X_PyDict_GetItem_KnownHash(m, nr, dk, ns)
	a = m.M
	if bm == 0 {
		goto dH
	}
	gR = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gR {
		av = bm
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = gR + 1
	av = bm
bl:
	nw = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[24])))
	nx = *(*int32)(unsafe.Add(a, uint32(av)+4))
	gV = *(*int32)(unsafe.Add(a, uint32(nx)+72))
	if gV == 0 {
		goto dI
	}
	ny = m.T0[gV].(func(*base.Module, int32, int32) int32)(m, av, gU)
	a = m.M
	aw = ny
dJ:
	gW = 520
	if aw != 0 {
		goto dK
	}
	hz = av
	hA = k
	hB = gW
	goto be
dD:
	nl = m.G25
	if gK == nl {
		pL = *(*float64)(unsafe.Add(a, uint32(A)+8))
		dj = base.F64_eq(pL, float64(0))
		goto bb
	}
	gL = 0
	nm = m.Env.PyObject_RichCompare(m, A, gJ, int32(2))
	a = m.M
	gM = Fn2026(m, nm)
	a = m.M
	if gL <= gM {
		dj = gM
		goto bb
	}
	b0 = gL
	b1 = 519
	goto X
dH:
	gS = m.Env.PyErr_Occurred(m)
	a = m.M
	if gS == 0 {
		goto dL
	}
	nt = m.G20
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	nv = m.Env.PyErr_GivenExceptionMatches(m, gS, nu)
	a = m.M
	if nv == 0 {
		goto bf
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dL:
	gT = Fn1917(m, dk)
	a = m.M
	if gT == 0 {
		goto bf
	}
	av = gT
	goto bl
dI:
	nz = m.Env.PyObject_GetAttr(m, av, gU)
	a = m.M
	aw = nz
	goto dJ
dK:
	gX = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gX {
		goto bm
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = gY
	if gY != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bm:
	nA = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	nB = m.G32
	if nA == nB {
		goto dM
	}
	bn = aw
	a1 = 0
	g3 = -2147483647
	g4 = bP
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a1
	nC = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = nD
	aK = Fn1906(m, bn, g4, g3)
	a = m.M
	if a1 == 0 {
		goto Y
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < g5 {
		goto Y
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = g6
	if g6 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
Y:
	g7 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < g7 {
		goto bn
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = g8
	if g8 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bn:
	bW = 0
	if aK == bW {
		b0 = bW
		b1 = gW
		goto X
	}
	if e == 0 {
		goto Z
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < g9 {
		goto Z
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ha
	if ha != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Z:
	nE = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[11])))
	nF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hc = *(*int32)(unsafe.Add(a, uint32(nF)+72))
	if hc == 0 {
		goto dO
	}
	nG = m.T0[hc].(func(*base.Module, int32, int32) int32)(m, i, hb)
	a = m.M
	F = nG
dP:
	hd = 521
	if F == 0 {
		goto bg
	}
	he = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < he {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = he + 1
dQ:
	nI = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[9])))
	nJ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hg = *(*int32)(unsafe.Add(a, uint32(nJ)+72))
	if hg == 0 {
		goto dR
	}
	nK = m.T0[hg].(func(*base.Module, int32, int32) int32)(m, i, hf)
	a = m.M
	a2 = nK
dS:
	if a2 != 0 {
		goto dT
	}
	do = F
	dp = bW
	dq = k
	dr = hd
	ds = aK
	dt = F
	goto bd
dM:
	dl = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	gZ = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < gZ {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = gZ + 1
dU:
	g0 = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < g0 {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = g0 + 1
dV:
	g1 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < g1 {
		goto bo
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = g2
	if g2 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bo:
	bn = dl
	a1 = dm
	g3 = 2
	g4 = b + 96
	goto dN
dO:
	nH = m.Env.PyObject_GetAttr(m, i, hb)
	a = m.M
	F = nH
	goto dP
dR:
	nL = m.Env.PyObject_GetAttr(m, i, hf)
	a = m.M
	a2 = nL
	goto dS
dT:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a2
	nM = m.G1
	nN = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	bX = m.Env.PyObject_VectorcallMethod(m, nN, b+96, int32(-2147483645), int32(0))
	a = m.M
	hh = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hh {
		goto bp
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hi
	if hi != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bp:
	hj = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < hj {
		goto bq
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = hk
	if hk != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bq:
	hl = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hl {
		goto br
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hm
	if hm != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
br:
	if bX == 0 {
		goto bg
	}
	hn = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < hn {
		p = d
		v = k
		q = c
		r = h
		w = n
		E = A
		z = aK
		s = C
		t = p
		f = v
		u = q
		c = r
		g = w
		o = E
		e = z
		y = s
		goto a
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = ho
	if ho != 0 {
		p = d
		v = k
		q = c
		r = h
		w = n
		E = A
		z = aK
		s = C
		t = p
		f = v
		u = q
		c = r
		g = w
		o = E
		e = z
		y = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
	jc = A
	jd = aK
	goto a7
bi:
	bY = k
	bZ = 525
	goto v
bh:
	nV = *(*int32)(unsafe.Add(a, uint32(hq)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = nV
	nW = m.G1
	nX = m.G16
	nY = *(*int32)(unsafe.Add(a, uint32(nX)))
	nZ = m.Env.PyErr_Format(m, nY, nW+71830, b)
	a = m.M
	bY = k
	bZ = 525
	goto v
dG:
	hw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hw {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = hw + 1
dW:
	nU = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	*(*int32)(unsafe.Add(a, uint32(nU))) = d
	hx = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hx {
		p = d
		v = bp
		q = c
		r = h
		w = bq
		E = A
		s = C
		t = p
		f = v
		u = q
		c = r
		g = w
		o = E
		y = s
		goto a
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = hy
	if hy != 0 {
		p = d
		v = bp
		q = c
		r = h
		w = bq
		E = A
		s = C
		t = p
		f = v
		u = q
		c = r
		g = w
		o = E
		y = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	dO = bp
	dP = bq
	dQ = A
	dR = e
	goto O
dx:
	hJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if hJ == 0 {
		goto dX
	}
	n4 = m.G20
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	n6 = m.Env.PyErr_GivenExceptionMatches(m, hJ, n5)
	a = m.M
	if n6 == 0 {
		goto a0
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dX:
	hK = Fn1917(m, dv)
	a = m.M
	if hK == 0 {
		goto a0
	}
	ax = hK
	goto a8
dy:
	oa = m.Env.PyObject_GetAttr(m, ax, hL)
	a = m.M
	ay = oa
	goto dz
dA:
	hO = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hO {
		goto bs
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hP
	if hP != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bs:
	ob = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	oc = m.G32
	if ob == oc {
		goto dY
	}
	a3 = 0
	bs = ay
	hU = -2147483647
	hV = bP
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a3
	x = Fn1906(m, bs, hV, hU)
	a = m.M
	if a3 == 0 {
		goto aa
	}
	hW = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < hW {
		goto aa
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = hX
	if hX != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aa:
	hY = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < hY {
		goto bt
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = hZ
	if hZ != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
bt:
	a4 = 0
	if x == a4 {
		b8 = a4
		b9 = hN
		goto s
	}
	if l == 0 {
		goto ab
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < h0 {
		goto ab
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = h1
	if h1 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ab:
	od = m.G26
	if x == od {
		goto bu
	}
	oe = m.G14
	if x == oe {
		goto bu
	}
	of = m.G5
	if x != of {
		goto d0
	}
bu:
	og = m.G26
	je = base.B2i32(x == og)
	goto a4
dY:
	dw = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	hQ = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < hQ {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = hQ + 1
d1:
	hR = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < hR {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = hR + 1
d2:
	hS = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < hS {
		goto bv
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = hT
	if hT != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bv:
	a3 = dx
	bs = dw
	hU = 2
	hV = b + 96
	goto dZ
d0:
	h2 = 0
	h3 = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if h2 <= h3 {
		je = h3
		goto a4
	}
	cg = d
	ch = h2
	ci = c
	cj = 0
	ck = k
	cl = h
	cm = 496
	cn = e
	co = n
	cp = j
	cq = x
	goto p
dv:
	oo = m.G27
	if h4 != oo {
		goto aK
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if b4 != dz {
		goto d3
	}
	bt = int32(uint32(b4) >> 3)
d4:
	if bt == 0 {
		ah = 1
		goto d
	}
	if bt == 1 {
		goto du
	}
	ig = bt << 2
	ih = 8
	dA = c + ig + ih
	dB = bt
	dC = B + ig + ih
d5:
	op = *(*int32)(unsafe.Add(a, uint32(dA)))
	oq = *(*int32)(unsafe.Add(a, uint32(dC)))
	ii = op - oq
	if uint32(dB) < 2 {
		goto d6
	}
	ij = -4
	if ii == 0 {
		dA = dA + ij
		dB = dB + -1
		dC = dC + ij
		goto d5
	}
d6:
	ah = base.B2i32(ii == 0)
	goto d
dw:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(bI)<<1) {
		goto g
	}
	h6 = dy & 3
	if base.F64_ge(bI, float64(0)) == 0 {
		goto d7
	}
	if 1 < uint32(h6) {
		goto g
	}
	if base.F64_lt(bI, float64(1.073741824e+09)) != 0 {
		goto g
	}
d8:
	az = m.Env.PyObject_RichCompare(m, c, B, int32(2))
	a = m.M
	if az != 0 {
		goto d9
	}
	h7 = 0
	K = d
	L = h7
	N = c
	O = h7
	P = k
	Q = B
	D = h
	R = b2
	S = o
	T = e
	U = n
	V = j
	W = l
	X = au
	goto b
d7:
	if h6 == 0 {
		goto g
	}
	if base.F64_gt(bI, float64(-1.073741824e+09)) != 0 {
		goto g
	}
	goto d8
d9:
	oj = m.G26
	if az == oj {
		goto bw
	}
	ok = m.G14
	if az == ok {
		goto bw
	}
	ol = m.G5
	if az != ol {
		goto ea
	}
bw:
	om = m.G26
	b3 = base.B2i32(az == om)
eb:
	h8 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < h8 {
		bu = b3
		goto u
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = h9
	if h9 != 0 {
		bu = b3
		goto u
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	bu = b3
	goto u
ea:
	on = m.Env.PyObject_IsTrue(m, az)
	a = m.M
	b3 = on
	goto eb
d3:
	ia = 3
	ib = b4 & ia
	if ib != dz&ia {
		ah = 0
		goto d
	}
	ic = 0
	id = 3
	ie = int32(uint32(b4) >> (uint(id) % 32))
	if base.B2i32(ie-int32(uint32(dz)>>(uint(id)%32)) != ic)&base.B2i32(ib != 1) != 0 {
		ah = ic
		goto d
	}
	bt = ie
	goto d4
c4:
	iD = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[6])))
	dF = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[7])))
	oH = *(*int32)(unsafe.Add(a, uint32(dF)+12))
	bv = m.Env.X_PyDict_GetItem_KnownHash(m, oG, dF, oH)
	a = m.M
	if bv == 0 {
		goto ec
	}
	iE = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < iE {
		aA = bv
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = iE + 1
	aA = bv
bx:
	oL = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[27])))
	oM = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	iI = *(*int32)(unsafe.Add(a, uint32(oM)+72))
	if iI == 0 {
		goto ed
	}
	oN = m.T0[iI].(func(*base.Module, int32, int32) int32)(m, aA, iH)
	a = m.M
	aB = oN
ee:
	iJ = 508
	if aB != 0 {
		goto ef
	}
	kB = aA
	kC = k
	kD = iJ
	kE = n
	kF = au
	goto cn
c5:
	oy = m.Env.PyObject_GetAttr(m, i, in)
	a = m.M
	ac = oy
	goto c6
ec:
	iF = m.Env.PyErr_Occurred(m)
	a = m.M
	if iF == 0 {
		goto eg
	}
	oI = m.G20
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)))
	oK = m.Env.PyErr_GivenExceptionMatches(m, iF, oJ)
	a = m.M
	if oK == 0 {
		goto a5
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eg:
	iG = Fn1917(m, dF)
	a = m.M
	if iG == 0 {
		goto a5
	}
	aA = iG
	goto bx
ed:
	oO = m.Env.PyObject_GetAttr(m, aA, iH)
	a = m.M
	aB = oO
	goto ee
ef:
	iK = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < iK {
		goto by
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = iL
	if iL != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
by:
	oP = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	oQ = m.G32
	if oP == oQ {
		goto eh
	}
	bw = aB
	a5 = 0
	iQ = -2147483647
	iR = bP
ei:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a5
	aL = Fn1906(m, bw, iR, iQ)
	a = m.M
	if a5 == 0 {
		goto ac
	}
	iS = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < iS {
		goto ac
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = iT
	if iT != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
ac:
	iU = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < iU {
		goto bz
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = iV
	if iV != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
bz:
	b6 = 0
	if aL == b6 {
		b8 = b6
		b9 = iJ
		goto s
	}
	if e == 0 {
		goto ad
	}
	iW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < iW {
		goto ad
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = iX
	if iX != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ad:
	oR = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[11])))
	oS = *(*int32)(unsafe.Add(a, uint32(i)+4))
	iZ = *(*int32)(unsafe.Add(a, uint32(oS)+72))
	if iZ == 0 {
		goto ej
	}
	oT = m.T0[iZ].(func(*base.Module, int32, int32) int32)(m, i, iY)
	a = m.M
	G = oT
ek:
	i0 = 509
	if G == 0 {
		goto a6
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < i1 {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = i1 + 1
el:
	oV = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[9])))
	oW = *(*int32)(unsafe.Add(a, uint32(i)+4))
	i3 = *(*int32)(unsafe.Add(a, uint32(oW)+72))
	if i3 == 0 {
		goto em
	}
	oX = m.T0[i3].(func(*base.Module, int32, int32) int32)(m, i, i2)
	a = m.M
	a6 = oX
en:
	if a6 != 0 {
		goto eo
	}
	K = d
	L = G
	N = c
	O = b6
	P = k
	Q = 0
	D = h
	R = i0
	S = o
	T = aL
	U = n
	V = j
	W = l
	X = G
	goto b
eh:
	dG = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	dH = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	iM = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < iM {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = iM + 1
ep:
	iN = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < iN {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(dG))) = iN + 1
eq:
	iO = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < iO {
		goto bA
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = iP
	if iP != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bA:
	bw = dG
	a5 = dH
	iQ = 2
	iR = b + 96
	goto ei
ej:
	oU = m.Env.PyObject_GetAttr(m, i, iY)
	a = m.M
	G = oU
	goto ek
em:
	oY = m.Env.PyObject_GetAttr(m, i, i2)
	a = m.M
	a6 = oY
	goto en
eo:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a6
	oZ = m.G1
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	b7 = m.Env.PyObject_VectorcallMethod(m, o0, b+96, int32(-2147483645), int32(0))
	a = m.M
	i4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < i4 {
		goto bB
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = i5
	if i5 != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bB:
	i6 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < i6 {
		goto bC
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = i7
	if i7 != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bC:
	i8 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < i8 {
		goto bD
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = i9
	if i9 != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bD:
	if b7 == 0 {
		goto a6
	}
	ja = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < ja {
		p = d
		v = k
		q = c
		r = h
		w = n
		z = aL
		s = C
		t = p
		f = v
		u = q
		c = r
		g = w
		e = z
		y = s
		goto a
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = jb
	if jb != 0 {
		p = d
		v = k
		q = c
		r = h
		w = n
		z = aL
		s = C
		t = p
		f = v
		u = q
		c = r
		g = w
		e = z
		y = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
	jc = o
	jd = aL
	goto a7
dp:
	jf = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jf {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = jf + 1
er:
	jg = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = o1
	o2 = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = x
	a7 = m.Env.PyObject_VectorcallMethod(m, o2, b+96, int32(-2147483646), int32(0))
	a = m.M
	jh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jh {
		goto bE
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ji
	if ji != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bE:
	dI = 497
	if a7 == 0 {
		goto t
	}
	jj = m.Env.PyObject_Size(m, a7)
	a = m.M
	if jj == -1 {
		jL = a4
		jM = a7
		jN = dI
		jO = x
		goto aY
	}
	jk = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < jk {
		goto bF
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = jl
	if jl != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bF:
	jm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(jm)+56))
	if dJ == 0 {
		goto a2
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	if o3 == 0 {
		goto a2
	}
	jn = 0
	bx = m.Env.PyLong_FromSsize_t(m, jn-jj)
	a = m.M
	if bx == jn {
		goto t
	}
	jo = m.G5
	by = m.Env.PySlice_New(m, jo, bx, jo)
	a = m.M
	jp = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < jp {
		goto bG
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = jq
	if jq != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
bG:
	if by == 0 {
		goto t
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	ca = m.T0[o4].(func(*base.Module, int32, int32) int32)(m, d, by)
	a = m.M
	jr = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < jr {
		goto bH
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = js
	if js != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
bH:
	if ca == 0 {
		goto t
	}
	jt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jt {
		aF = ca
		goto U
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ju
	if ju != 0 {
		aF = ca
		goto U
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aF = ca
	goto U
dq:
	o8 = m.Env.PyObject_GetAttr(m, i, jv)
	a = m.M
	ad = o8
	goto dr
ch:
	kw = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cf = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if kw <= cf {
		goto aE
	}
	if cf <= kw>>1 {
		goto aE
	}
	kx = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < kx {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = kx + 1
es:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = cf + 1
	pB = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(pB+cf<<2))) = d
	dO = f
	dP = g
	dQ = o
	dR = e
	goto O
ci:
	jZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if jZ == 0 {
		goto et
	}
	pi = m.G20
	pj = *(*int32)(unsafe.Add(a, uint32(pi)))
	pk = m.Env.PyErr_GivenExceptionMatches(m, jZ, pj)
	a = m.M
	if pk == 0 {
		goto au
	}
	m.Env.PyErr_Clear(m)
	a = m.M
et:
	j0 = Fn1917(m, dL)
	a = m.M
	if j0 == 0 {
		goto au
	}
	aC = j0
	goto ar
cj:
	po = m.Env.PyObject_GetAttr(m, aC, j1)
	a = m.M
	aD = po
	goto ck
cl:
	j4 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < j4 {
		goto bI
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = j5
	if j5 != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bI:
	pp = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	pq = m.G32
	if pp == pq {
		goto eu
	}
	a8 = 0
	bE = aD
	ka = -2147483647
	kb = bP
ev:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a8
	aM = Fn1906(m, bE, kb, ka)
	a = m.M
	if a8 == 0 {
		goto ae
	}
	kc = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < kc {
		goto ae
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = kd
	if kd != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
ae:
	ke = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < ke {
		goto bJ
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = kf
	if kf != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
bJ:
	cd = 0
	if aM == cd {
		ba = cd
		bb = j3
		goto e
	}
	if e == 0 {
		goto af
	}
	kg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < kg {
		goto af
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = kh
	if kh != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
af:
	pr = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[11])))
	ps = *(*int32)(unsafe.Add(a, uint32(i)+4))
	kj = *(*int32)(unsafe.Add(a, uint32(ps)+72))
	if kj == 0 {
		goto ew
	}
	pt = m.T0[kj].(func(*base.Module, int32, int32) int32)(m, i, ki)
	a = m.M
	H = pt
ex:
	kk = 484
	if H == 0 {
		goto av
	}
	kl = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < kl {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = kl + 1
ey:
	pv = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[9])))
	pw = *(*int32)(unsafe.Add(a, uint32(i)+4))
	kn = *(*int32)(unsafe.Add(a, uint32(pw)+72))
	if kn == 0 {
		goto ez
	}
	px = m.T0[kn].(func(*base.Module, int32, int32) int32)(m, i, km)
	a = m.M
	a9 = px
eA:
	if a9 != 0 {
		goto eB
	}
	K = d
	L = H
	N = c
	O = cd
	P = f
	Q = H
	D = h
	R = kk
	S = o
	T = aM
	U = g
	V = j
	W = l
	X = 0
	goto b
eu:
	dM = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	j6 = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < j6 {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(dN))) = j6 + 1
eC:
	j7 = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < j7 {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = j7 + 1
eD:
	j8 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < j8 {
		goto bK
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = j9
	if j9 != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bK:
	a8 = dN
	bE = dM
	ka = 2
	kb = b + 96
	goto ev
ew:
	pu = m.Env.PyObject_GetAttr(m, i, ki)
	a = m.M
	H = pu
	goto ex
ez:
	py = m.Env.PyObject_GetAttr(m, i, km)
	a = m.M
	a9 = py
	goto eA
eB:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a9
	pz = m.G1
	pA = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	ce = m.Env.PyObject_VectorcallMethod(m, pA, b+96, int32(-2147483645), int32(0))
	a = m.M
	ko = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ko {
		goto bL
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = kp
	if kp != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bL:
	kq = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < kq {
		goto bM
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = kr
	if kr != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
bM:
	ks = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ks {
		goto bN
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = kt
	if kt != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bN:
	if ce == 0 {
		goto av
	}
	ku = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < ku {
		p = d
		q = c
		r = h
		z = aM
		s = C
		t = p
		u = q
		c = r
		e = z
		y = s
		goto a
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = kv
	if kv != 0 {
		p = d
		q = c
		r = h
		z = aM
		s = C
		t = p
		u = q
		c = r
		e = z
		y = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
	dO = f
	dP = g
	dQ = o
	dR = aM
	goto O
}
func Fn2739(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bu, jw, b, dj, cc, cd, dk, ce, dl, cf, dm, cg, jx, jy, dn, jz int32
	var do, jA, dp, ch, dq, jB, dr, jC, ds, ci, jD, bv, jE, jF, jG, bw int32
	var dt, du, bx, dv, dw, by, dx, cj, ck, cl, dy, jH, dz, jI, dA, cm int32
	var jJ, dB, jK, dC, o, S, e, D, dD, dE, jL, jM, v, dF, dG, dH int32
	var dI, ax, jN, dJ, dK, dL, jO, jP, jQ, bz, dM, dN, bA, dO, dP, dQ int32
	var jR, jS, jT, jU, E, dR, dS, dT, dU, dV, jV, jW, jX, jY, dW, dX int32
	var jZ, j0, dY, j1, dZ, j2, j3, ay, d0, j4, j5, d1, d2, d3, j6, d4 int32
	var j7, d5, j8, j9, Y, d6, az, ka, cn, kb, co, d7, kc, kd, ke, kf int32
	var Z, d8, d9, cp, kg, kh, aS, ea, eb, ec, aT, ed, ee, ki, ef, kj int32
	var eg, kk, kl, d, eh, km, ei, kn, ej, ko, kp, w, kq, ek, kr, el int32
	var ks, kt, em, ku, kv, kw, kx, en, eo, cq, cr, cs, aU, j, ep, eq int32
	var F, ky, kz, kA, kB, er, kC, es, kD, kE, aA, et, eu, kF, kG, ct int32
	var ev, ew, bB, kH, aB, cu, ex, kI, kJ, kK, ey, ez, cv, eA, eB, bC int32
	var bD, q, eC, kL, kM, eD, kN, kO, kP, kQ, eE, bE, kR, kS, aa, eF int32
	var cw, eG, eH, eI, eJ, eK, kT, kU, eL, kV, kW, kX, kY, eM, eN, eO int32
	var f, kZ, k0, k1, k2, eP, eQ, eR, k3, k4, eS, eT, eU, eV, k5, cx int32
	var k6, aV, eW, eX, k7, k8, k9, eY, G, la, eZ, lb, e0, lc, ld, x int32
	var e1, e2, e3, le, lf, bF, bG, e4, e5, e6, e7, aC, e8, aW, e9, y int32
	var fa, fb, fc, fd, fe, ff, lg, lh, li, lj, fg, fh, fi, fj, fk, cy int32
	var aD, lk, fl, ll, fm, lm, ln, ab, fn, fo, bH, lo, lp, n, fp, fq int32
	var aX, fr, fs, ft, lq, lr, aY, fu, fv, fw, ls, lt, fx, fy, fz, fA int32
	var fB, cz, fC, fD, bI, lu, lv, lw, fE, aZ, lx, ly, lz, cA, fF, lA int32
	var fG, lB, lC, ac, fH, lD, lE, fI, fJ, fK, fL, fM, lF, cB, lG, lH int32
	var lI, lJ, lK, fN, lL, cC, lM, lN, a0, lO, cD, T, lP, fO, a1, fP int32
	var bJ, fQ, lQ, U, ad, ae, lR, fR, lS, fS, lT, lU, H, lV, fT, lW int32
	var fU, lX, lY, fV, lZ, l4, l5, l6, fW, fX, fY, fZ, f0, cE, f1, f2 int32
	var f3, f4, f5, f6, f7, f8, f9, bK, l7, l8, l9, ga, gb, gc, ma, mb int32
	var gd, ge, gf, gg, mc, cF, md, me, c, mf, a2, mg, mh, cG, mi, mj int32
	var mk, ml, gh, I, mm, mn, mo, mp, mq, cH, gi, gj, gk, gl, gm, gn int32
	var mr, cI, ms, a3, gp, gq, mt, mu, mv, gr, cJ, mw, a4, mx, my, cK int32
	var mz, mA, mB, mC, gs, J, mD, mE, mF, mG, mH, cL, gt, gu, gv, gw int32
	var mI, mJ, gx, t, gy, bL, mK, mL, gz, gA, gB, mM, aE, mN, mO, a5 int32
	var gC, gD, gE, af, mP, mQ, bM, cM, gF, gG, gH, gI, a6, gJ, cN, gK int32
	var k, gL, gM, gN, gO, a7, gP, mR, mS, gQ, gR, a8, gS, mT, gT, cO int32
	var gU, gV, a9, mU, mV, mW, mX, cP, gW, gX, mY, mZ, m0, ba, gY, cQ int32
	var gZ, g0, cR, g1, cS, cT, g2, g3, r, g4, g5, cU, m1, cV, aF, bb int32
	var g6, g7, g8, g9, m2, ha, hb, m3, m4, m5, hc, m6, m7, hd, he, s int32
	var z, hf, hg, m8, m9, hh, hi, cW, hj, na, hk, cX, bN, K, L, V int32
	var nb, nc, hl, nd, cY, hm, cZ, hn, c0, ho, c1, hp, hq, ne, nf, ng int32
	var hr, hs, ht, hu, bO, aG, hv, hw, nh, hx, ni, hy, nj, nk, u, hz int32
	var hA, nl, nm, bP, hB, c2, hC, hD, hE, hF, hG, hH, hI, bQ, nn, no int32
	var hJ, N, hK, np, nq, hL, hM, nr, ns, hN, hO, nt, nu, hP, hQ, hR int32
	var nv, nw, hS, hT, hU, hV, ag, nx, ny, W, nz, nA, c3, c4, hW, hX int32
	var hY, hZ, h0, c5, bc, h1, h2, h3, h4, h5, nB, nC, nD, nE, bd, nF int32
	var nG, nH, nI, bR, h6, h7, h8, h9, nJ, nK, nL, nM, nN, nO, ia, ib int32
	var c6, ic, id, ah, nP, ie, nQ, ig, nR, nS, O, ih, ii, ij, ik, nT int32
	var nU, bS, c7, il, im, in, io, ip, iq, ir, be, nV, bT, is, it, iu int32
	var iv, iw, ix, iy, iz, iA, iB, bU, c8, c9, nW, nX, nY, da, db, bV int32
	var nZ, bW, n0, n1, n2, n3, n4, bX, iC, iD, iE, n5, n6, n7, bf, ai int32
	var iF, bY, bZ, bg, iG, n8, n9, oa, g, h, i, iH, iI, iJ, iK, iL int32
	var iM, iN, iO, iP, bh, bi, bj, b0, bk, bl, bm, bn, bo, bp, bq, aH int32
	var aI, br, iQ, iR, iS, iT, ob, oc, b1, od, b2, oe, of, b3, iU, og int32
	var oh, A, iV, iW, b4, b5, iX, iY, iZ, i0, oi, oj, ok, ol, aJ, X int32
	var i1, i2, P, Q, R, aK, aj, B, ak, C, al, am, an, ao, ap, b6 int32
	var i3, i4, i5, i6, i7, i8, b7, i9, ja, b8, jb, jc, jd, dc, dd, de int32
	var df, dg, dh, di, aL, aM, aN, aO, aP, aQ, aR, je, jf, aq, ar, as int32
	var at, au, av, aw, jg, jh, ji, jj, jk, jl, jm, jn, jo, jp, p, l int32
	var b9, jq, jr, ca, js, jt, cb, ju, jv, bs, bt int32
	var om, on int64
	_, _, _, _, _, _, _, _ = jG, jN, jQ, kQ, kY, mX, m0, m5
	bu = 0
	jw = m.G0
	b = jw - 208
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 0
	dj = m.G1
	om = *(*int64)(unsafe.Add(a, uint32(dj)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = om
	on = *(*int64)(unsafe.Add(a, uint32(dj)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = on
	if l3 == bu {
		goto ac
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cc < 0 {
		goto v
	}
	if cc == 0 {
		goto ac
	}
	switch l2 {
	case 0:
		goto ad
	case 1:
		goto ae
	case 2:
		goto af
	case 3:
		goto bs
	default:
	}
bt:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ax + 79134
	jN = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto bu
	}
	dJ = ax + 7696
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dJ
	if l2 < 1 {
		goto bw
	}
	dK = 3
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dK
	if l2 < 1 {
		goto by
	}
	dL = ax + 29060
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dL
	jO = m.G16
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	jQ = m.Env.PyErr_Format(m, jP, ax+106803, b)
	a = m.M
i:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bz == 0 {
		goto w
	}
	dM = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < dM {
		goto w
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = dN
	if dN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
w:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bA == 0 {
		goto x
	}
	dO = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < dO {
		goto x
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = dP
	if dP != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
x:
	dQ = m.G1
	Fn2591(m, dQ+79112, 249, dQ+2886)
	a = m.M
	bs = 0
	bt = b
j:
	m.G0 = bt + 208
	return bs
b:
	b9 = *(*int32)(unsafe.Add(a, uint32(l)+160))
	if b9 == 0 {
		goto y
	}
	jq = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < jq {
		goto y
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = jr
	if jr != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
y:
	ca = *(*int32)(unsafe.Add(a, uint32(l)+164))
	if ca == 0 {
		goto z
	}
	js = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < js {
		goto z
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = jt
	if jt != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
z:
	cb = *(*int32)(unsafe.Add(a, uint32(l)+168))
	if cb == 0 {
		bs = p
		bt = l
		goto j
	}
	ju = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < ju {
		bs = p
		bt = l
		goto j
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = jv
	if jv != 0 {
		bs = p
		bt = l
		goto j
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
	bs = p
	bt = l
	goto j
k:
	if aq == 0 {
		goto A
	}
	jg = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < jg {
		goto A
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = jh
	if jh != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
A:
	if aw == 0 {
		goto B
	}
	ji = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ji {
		goto B
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = jj
	if jj != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
B:
	if av == 0 {
		goto C
	}
	jk = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < jk {
		goto C
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = jl
	if jl != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
C:
	if au == 0 {
		goto D
	}
	jm = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < jm {
		goto D
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = jn
	if jn != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
D:
	if at == 0 {
		p = ar
		l = as
		goto b
	}
	jo = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < jo {
		p = ar
		l = as
		goto b
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = jp
	if jp != 0 {
		p = ar
		l = as
		goto b
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	p = ar
	l = as
	goto b
l:
	je = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < je {
		aq = aL
		ar = aM
		as = b
		at = aN
		au = aO
		av = aP
		aw = aQ
		goto k
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = jf
	if jf != 0 {
		aq = aL
		ar = aM
		as = b
		at = aN
		au = aO
		av = aP
		aw = aQ
		goto k
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	aq = aL
	ar = aM
	as = b
	at = aN
	au = aO
	av = aP
	aw = aQ
	goto k
ag:
	if di == 0 {
		aq = dc
		ar = dd
		as = b
		at = de
		au = df
		av = dg
		aw = dh
		goto k
	}
	aL = dc
	aM = dd
	aN = de
	aO = df
	aP = dg
	aQ = dh
	aR = di
	goto l
d:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if b6 == 0 {
		goto E
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < i3 {
		goto E
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = i4
	if i4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
E:
	if B == 0 {
		goto F
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < i5 {
		goto F
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = i6
	if i6 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
F:
	if C == 0 {
		goto G
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < i7 {
		goto G
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = i8
	if i8 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
G:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if b7 == 0 {
		goto H
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < i9 {
		goto H
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = ja
	if ja != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
H:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if b8 == 0 {
		goto I
	}
	jb = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < jb {
		goto I
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = jc
	if jc != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
I:
	jd = m.G1
	Fn2591(m, jd+79112, ak, jd+2886)
	a = m.M
	dc = aj
	dd = 0
	de = al
	df = am
	dg = an
	dh = ao
	di = ap
	goto ag
c:
	aK = 0
	aj = aK
	B = P
	ak = Q
	C = R
	al = aK
	am = aK
	an = aK
	ao = aK
	ap = aK
	goto d
bA:
	jR = m.G26
	if v == jR {
		goto ah
	}
	jS = m.G14
	if v == jS {
		goto ah
	}
	jT = m.G5
	if v != jT {
		goto bB
	}
ah:
	jU = m.G26
	dS = base.B2i32(v == jU)
bC:
	dT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dT {
		goto ai
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dU
	if dU != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ai:
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dV
	if dS == dV {
		goto bD
	}
	jV = m.G26
	if o == jV {
		goto aj
	}
	jW = m.G14
	if o == jW {
		goto aj
	}
	jX = m.G5
	if o != jX {
		goto bE
	}
aj:
	jY = m.G26
	iQ = base.B2i32(o == jY)
bF:
	if iQ == 0 {
		goto bG
	}
	iR = m.G5
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	if 1073741823 < iS {
		p = iR
		l = b
		goto b
	}
	iT = m.G5
	*(*int32)(unsafe.Add(a, uint32(iT))) = iS + 1
	p = iT
	l = b
	goto b
m:
	e = *(*int32)(unsafe.Add(a, uint32(b)+160))
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = D
	dD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dD {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dD + 1
bH:
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dE
	jL = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = e
	v = m.Env.PyObject_VectorcallMethod(m, jM, b+144, int32(-2147483647), dE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = v
	dF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dF {
		goto ak
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dG
	if dG != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ak:
	dH = 283
	if v != 0 {
		goto bA
	}
	dI = 0
	P = dI
	Q = dH
	R = dI
	goto c
ac:
	switch l2 + -1 {
	case 0:
		cj = bu
		ck = 0
		goto al
	case 1:
		dw = bu
		goto am
	case 2:
		goto bI
	default:
		goto bt
	}
v:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bw == 0 {
		goto i
	}
	dt = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < dt {
		goto i
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = du
	if du != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	goto i
ad:
	cg = 0
	jx = m.G1
	jy = Fn2694(m, l3, l1+l2<<2, b+144, cg, b+160, l2, cc, jx+79134, cg)
	a = m.M
	if jy < cg {
		goto v
	}
	dn = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if dn != 0 {
		ch = dn
		goto bJ
	}
	jz = m.G5
	do = *(*int32)(unsafe.Add(a, uint32(jz)))
	if 1073741823 < do {
		goto bK
	}
	jA = m.G5
	*(*int32)(unsafe.Add(a, uint32(jA))) = do + 1
bK:
	dp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dp
	ch = dp
bJ:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if dq != 0 {
		ci = dq
		goto bL
	}
	jB = m.G14
	dr = *(*int32)(unsafe.Add(a, uint32(jB)))
	if 1073741823 < dr {
		goto bM
	}
	jC = m.G14
	*(*int32)(unsafe.Add(a, uint32(jC))) = dr + 1
bM:
	ds = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ds
	ci = ds
bL:
	if l2 != 0 {
		o = ci
		S = ch
		goto m
	}
	jD = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if jD != 0 {
		o = ci
		S = ch
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+128))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	bv = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bv + 79134
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bv + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bv + 107423
	jE = m.G16
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	jG = m.Env.PyErr_Format(m, jF, bv+106803, b+112)
	a = m.M
	goto v
ae:
	cf = *(*int32)(unsafe.Add(a, uint32(l1)))
	dm = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < dm {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = dm + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cf
	goto ad
af:
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < dl {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = dl + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ce
	goto ae
bs:
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < dk {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = dk + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cd
	goto af
al:
	cl = *(*int32)(unsafe.Add(a, uint32(l1)))
	dy = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < dy {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = dy + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cl
	if ck != 0 {
		cm = ck
		goto bR
	}
	jH = m.G5
	dz = *(*int32)(unsafe.Add(a, uint32(jH)))
	if 1073741823 < dz {
		goto bS
	}
	jI = m.G5
	*(*int32)(unsafe.Add(a, uint32(jI))) = dz + 1
bS:
	dA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dA
	cm = dA
bR:
	if cj != 0 {
		o = cj
		S = cm
		goto m
	}
	jJ = m.G14
	dB = *(*int32)(unsafe.Add(a, uint32(jJ)))
	if 1073741823 < dB {
		goto bT
	}
	jK = m.G14
	*(*int32)(unsafe.Add(a, uint32(jK))) = dB + 1
bT:
	dC = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dC
	o = dC
	S = cm
	goto m
am:
	by = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < dx {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = dx + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = by
	cj = dw
	ck = by
	goto al
bI:
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < dv {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = dv + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bx
	dw = bx
	goto am
bu:
	dJ = ax + 8377
	goto bv
bw:
	dK = 1
	goto bx
by:
	dL = ax + 107423
	goto bz
bB:
	E = 0
	dR = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if dR < E {
		aj = E
		B = E
		ak = dH
		C = E
		al = E
		am = E
		an = E
		ao = E
		ap = E
		goto d
	}
	dS = dR
	goto bC
bW:
	iX = *(*int32)(unsafe.Add(a, uint32(A)+4))
	iY = *(*int32)(unsafe.Add(a, uint32(iX)+52))
	iZ = *(*int32)(unsafe.Add(a, uint32(iX)+56))
	if iZ == 0 {
		goto an
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)+4))
	if i0 == 0 {
		goto an
	}
	oi = m.T0[i0].(func(*base.Module, int32, int32) int32)(m, A, S)
	a = m.M
	aJ = oi
ao:
	X = 0
	if aJ == X {
		aj = X
		B = X
		ak = iW
		C = iV
		al = X
		am = X
		an = X
		ao = X
		ap = X
		goto d
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < i1 {
		p = aJ
		l = b
		goto b
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = i2
	if i2 != 0 {
		p = aJ
		l = b
		goto b
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	p = aJ
	l = b
	goto b
n:
	P = 0
	Q = b4
	R = b5
	goto c
bD:
	jZ = m.G5
	if S == jZ {
		goto ap
	}
	j0 = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[32])))
	j1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(j1)+72))
	if dZ == 0 {
		goto bX
	}
	j2 = m.T0[dZ].(func(*base.Module, int32, int32) int32)(m, e, dY)
	a = m.M
	ay = j2
bY:
	if ay != 0 {
		goto bZ
	}
	d0 = 0
	P = d0
	Q = 292
	R = d0
	goto c
bE:
	dW = 0
	dX = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if dW <= dX {
		iQ = dX
		goto bF
	}
	P = 0
	Q = 284
	R = dW
	goto c
ap:
	ki = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[32])))
	kj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(kj)+72))
	if eg == 0 {
		goto b0
	}
	kk = m.T0[eg].(func(*base.Module, int32, int32) int32)(m, e, ef)
	a = m.M
	d = kk
b1:
	eh = 0
	if d != 0 {
		goto b2
	}
	P = 0
	Q = 294
	R = eh
	goto c
bX:
	j3 = m.Env.PyObject_GetAttr(m, e, dY)
	a = m.M
	ay = j3
	goto bY
bZ:
	j4 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+84))
	d1 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < d1 {
		goto aq
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = d2
	if d2 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aq:
	if j5&33554432 != 0 {
		goto ap
	}
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d3
	j6 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[32])))
	j7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(j7)+72))
	if d5 == d3 {
		goto b3
	}
	j8 = m.T0[d5].(func(*base.Module, int32, int32) int32)(m, e, d4)
	a = m.M
	Y = j8
b4:
	d6 = 0
	az = 293
	if Y != 0 {
		goto b5
	}
	P = d6
	Q = az
	R = 0
	goto c
b3:
	j9 = m.Env.PyObject_GetAttr(m, e, d4)
	a = m.M
	Y = j9
	goto b4
b5:
	ka = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[33])))
	kb = m.G5
	co = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if cn == kb {
		goto b6
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(co)+4))
	kc = *(*int32)(unsafe.Add(a, uint32(d7)+84))
	kd = m.G33
	if d7 == kd {
		goto ar
	}
	if kc&268435456 == 0 {
		goto ar
	}
b6:
	ke = m.Env.PyNumber_Remainder(m, cn, co)
	a = m.M
	Z = ke
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = Z
	if Z == 0 {
		P = d6
		Q = az
		R = Y
		goto c
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < d8 {
		goto as
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = d9
	if d9 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
as:
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = Z
	kg = m.G16
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	aS = Fn2583(m, kh, b+148, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cp
	ea = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ea {
		goto at
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eb
	if eb != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
at:
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ec
	if aS == ec {
		b4 = az
		b5 = cp
		goto n
	}
	aT = 0
	Fn2626(m, aS, aT, aT)
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ed {
		b4 = az
		b5 = aT
		goto n
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ee
	if ee != 0 {
		b4 = az
		b5 = aT
		goto n
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	P = 0
	Q = az
	R = aT
	goto c
ar:
	kf = m.Env.PyUnicode_Format(m, cn, co)
	a = m.M
	Z = kf
	goto b7
b0:
	kl = m.Env.PyObject_GetAttr(m, e, ef)
	a = m.M
	d = kl
	goto b1
b2:
	km = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[34])))
	kn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(kn)+72))
	if ej == 0 {
		goto b8
	}
	ko = m.T0[ej].(func(*base.Module, int32, int32) int32)(m, e, ei)
	a = m.M
	w = ko
b9:
	if w != 0 {
		goto ca
	}
	cr = 0
	cs = eh
au:
	aU = 0
	aj = aU
	B = cr
	ak = 295
	C = cs
	al = aU
	am = aU
	an = aU
	ao = aU
	ap = d
	goto d
b8:
	kp = m.Env.PyObject_GetAttr(m, e, ei)
	a = m.M
	w = kp
	goto b9
av:
	ep = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ep {
		goto aw
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eq
	if eq != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aw:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = F
	ky = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[35])))
	kA = m.Env.PyObject_HasAttrWithError(m, j, kz)
	a = m.M
	switch kA + 1 {
	case 0:
		aj = j
		B = F
		ak = 296
		C = F
		al = F
		am = F
		an = F
		ao = F
		ap = d
		goto d
	case 1:
		goto cb
	default:
	}
	kB = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[35])))
	kC = *(*int32)(unsafe.Add(a, uint32(j)+4))
	es = *(*int32)(unsafe.Add(a, uint32(kC)+72))
	if es == 0 {
		goto cc
	}
	kD = m.T0[es].(func(*base.Module, int32, int32) int32)(m, j, er)
	a = m.M
	aA = kD
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aA
	if aA != 0 {
		goto ce
	}
	aH = 297
	aI = F
e:
	br = 0
	aj = j
	B = br
	ak = aH
	C = aI
	al = br
	am = br
	an = br
	ao = br
	ap = d
	goto d
ca:
	kq = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[36])))
	kr = *(*int32)(unsafe.Add(a, uint32(w)+4))
	el = *(*int32)(unsafe.Add(a, uint32(kr)+64))
	if el == 0 {
		goto cf
	}
	ks = m.G1
	kt = m.Env.Py_EnterRecursiveCall(m, ks+14034)
	a = m.M
	if kt != 0 {
		goto ax
	}
	em = m.T0[el].(func(*base.Module, int32, int32, int32) int32)(m, w, ek, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if em != 0 {
		j = em
		goto av
	}
	ku = m.Env.PyErr_Occurred(m)
	a = m.M
	if ku != 0 {
		goto ax
	}
	kv = m.G1
	kw = m.G24
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	m.Env.PyErr_SetString(m, kx, kv+53319)
	a = m.M
ax:
	en = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = en
	cr = w
	cs = en
	goto au
cf:
	eo = 0
	cq = m.Env.PyObject_Call(m, w, ek, eo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cq
	if cq != 0 {
		j = cq
		goto av
	}
	cr = w
	cs = eo
	goto au
f:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	kZ = m.G26
	if o == kZ {
		goto ay
	}
	k0 = m.G14
	if o == k0 {
		goto ay
	}
	k1 = m.G5
	if o != k1 {
		goto cg
	}
ay:
	k2 = m.G26
	eR = base.B2i32(o == k2)
ch:
	k3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)+84))
	eS = k4 & 268435456
	if eR != 0 {
		goto ci
	}
	eT = 0
	if eS != 0 {
		goto cj
	}
	bf = 0
	ai = d
J:
	iF = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < iF {
		bY = eT
		bZ = bf
		bg = ai
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = iF + 1
	bY = eT
	bZ = bf
	bg = ai
K:
	iG = 0
	aL = f
	aM = bg
	aN = iG
	aO = iG
	aP = bY
	aQ = bZ
	aR = bg
	goto l
az:
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = eO
	goto f
cb:
	kF = *(*int32)(unsafe.Add(a, uint32(j)+4))
	kG = m.G33
	if kF != kG {
		goto ck
	}
	ct = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ct {
		ew = ct
		goto cl
	}
	ev = ct + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = ev
	ew = ev
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = j
	aB = j
	cu = ew
cm:
	if 1073741823 < cu {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cu + 1
cn:
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ex
	kI = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aB
	kK = m.Env.PyObject_VectorcallMethod(m, kJ, b+144, int32(-2147483647), ex)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = kK
	ey = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ey {
		goto aA
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ez
	if ez != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aA:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+196))
	eA = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < eA {
		goto aB
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = eB
	if eB != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
aB:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bC
	bD = 300
	q = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if q == bC {
		aH = bD
		aI = bC
		goto e
	}
	eC = *(*int32)(unsafe.Add(a, uint32(q)+4))
	kL = m.G33
	if eC == kL {
		goto aC
	}
	kM = m.G5
	if q == kM {
		goto aC
	}
	eD = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(eC)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eD + 29334
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = kN
	kO = m.G16
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	kQ = m.Env.PyErr_Format(m, kP, eD+28825, b+96)
	a = m.M
	aH = bD
	aI = bC
	goto e
cc:
	kE = m.Env.PyObject_GetAttr(m, j, er)
	a = m.M
	aA = kE
	goto cd
ce:
	et = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < et {
		f = aA
		goto f
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eu
	if eu == 0 {
		eO = aA
		goto az
	}
	f = aA
	goto f
ck:
	bB = m.Env.PyObject_Str(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bB
	if bB == 0 {
		aH = 300
		aI = F
		goto e
	}
	kH = *(*int32)(unsafe.Add(a, uint32(bB)))
	aB = bB
	cu = kH
	goto cm
aC:
	eE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eE {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = eE + 1
co:
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bE
	kR = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = q
	aa = m.Env.PyObject_VectorcallMethod(m, kS, b+144, int32(-2147483647), bE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aa
	eF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eF {
		goto L
	}
	cw = eF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cw
	if cw != 0 {
		eH = cw
		goto cp
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	eG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eG {
		goto L
	}
	eH = eG
cp:
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eI
	if eI != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
L:
	eJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eJ
	if aa == eJ {
		aH = bD
		aI = bE
		goto e
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	kT = m.G33
	if eK == kT {
		goto cq
	}
	kU = m.G5
	if aa != kU {
		eL = m.G1
		kV = *(*int32)(unsafe.Add(a, uint32(eK)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+80)) = eL + 29334
		*(*int32)(unsafe.Add(a, uint32(b)+84)) = kV
		kW = m.G16
		kX = *(*int32)(unsafe.Add(a, uint32(kW)))
		kY = m.Env.PyErr_Format(m, kX, eL+28825, b+80)
		a = m.M
		aH = bD
		aI = bE
		goto e
	}
cq:
	eM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eM {
		f = aa
		goto f
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eN
	if eN != 0 {
		f = aa
		goto f
	}
	eO = aa
	goto az
g:
	aj = f
	B = bk
	ak = bl
	C = bm
	al = bn
	am = bo
	an = bp
	ao = bq
	ap = d
	goto d
h:
	b0 = 0
	bk = bh
	bl = bi
	bm = bj
	bn = b0
	bo = b0
	bp = b0
	bq = b0
	goto g
cg:
	eP = 0
	eQ = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if eP <= eQ {
		eR = eQ
		goto ch
	}
	bh = 0
	bi = 302
	bj = eP
	goto h
aD:
	iP = 0
	bh = iP
	bi = 303
	bj = iP
	goto h
aE:
	bh = 0
	bi = e1
	bj = iO
	goto h
aF:
	iN = 0
	bk = iI
	bl = iJ
	bm = iK
	bn = iL
	bo = iN
	bp = iN
	bq = iM
	goto g
a:
	iH = 0
	iI = iH
	iJ = g
	iK = h
	iL = iH
	iM = i
	goto aF
cr:
	n8 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	n9 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	oa = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn2714(m, aD, n8, n9, oa)
	a = m.M
	g = da
	h = 0
	i = bV
	goto a
M:
	nZ = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn2567(m, nZ)
	a = m.M
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bW
	Fn2567(m, db)
	a = m.M
	n0 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn2567(m, n0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bW
	n1 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn2567(m, n1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bW
	n2 = m.G51
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)))
	n4 = Fn2713(m, aD, n3)
	a = m.M
	if n4 == bW {
		goto cr
	}
	bX = *(*int32)(unsafe.Add(a, uint32(aD)+88))
	iC = 0
	*(*int32)(unsafe.Add(a, uint32(aD)+88)) = iC
	if bX == iC {
		goto N
	}
	iD = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < iD {
		goto N
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = iE
	if iE != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
N:
	n5 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	n6 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	n7 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn2714(m, aD, n5, n6, n7)
	a = m.M
	bf = bV
	ai = d
	goto J
O:
	nW = *(*int32)(unsafe.Add(a, uint32(b)+180))
	nX = *(*int32)(unsafe.Add(a, uint32(b)+176))
	nY = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn2714(m, aX, nW, nX, nY)
	a = m.M
	da = c8
	db = c9
	bV = n
	goto M
ci:
	if eS == 0 {
		goto cs
	}
	a0 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	lO = *(*int32)(unsafe.Add(a, uint32(a0)+92))
	cD = lO
ct:
	T = *(*int32)(unsafe.Add(a, uint32(cD)))
	if T == 0 {
		goto cu
	}
	lP = m.G5
	if T != lP {
		goto cv
	}
cu:
	fO = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	if fO != 0 {
		cD = fO
		goto ct
	}
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = a1
	U = a1
	ad = a1
	ae = a1
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = U
	lR = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[39])))
	lS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(lS)+72))
	if fS == 0 {
		goto cx
	}
	lT = m.T0[fS].(func(*base.Module, int32, int32) int32)(m, d, fR)
	a = m.M
	H = lT
cy:
	if H == 0 {
		goto o
	}
	lV = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[40])))
	lW = *(*int32)(unsafe.Add(a, uint32(H)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(lW)+64))
	if fU == 0 {
		goto cz
	}
	lX = m.G1
	lY = m.Env.Py_EnterRecursiveCall(m, lX+14034)
	a = m.M
	if lY != 0 {
		goto o
	}
	fV = m.T0[fU].(func(*base.Module, int32, int32, int32) int32)(m, H, fT, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fV != 0 {
		fY = fV
		goto aG
	}
	lZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if lZ != 0 {
		goto o
	}
	l4 = m.G1
	l5 = m.G24
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	m.Env.PyErr_SetString(m, l6, l4+53319)
	a = m.M
o:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bK
	Fn2567(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bK
	l7 = m.G51
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	l9 = Fn2713(m, a0, l8)
	a = m.M
	if l9 != 0 {
		goto cA
	}
	gg = 315
cB:
	Fn2714(m, a0, ae, ad, U)
	a = m.M
	bh = 0
	bi = gg
	bj = bK
	goto h
cj:
	eU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eU
	eV = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[41])))
	cx = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[42])))
	k6 = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	aV = m.Env.X_PyDict_GetItem_KnownHash(m, k5, cx, k6)
	a = m.M
	if aV == eU {
		goto cC
	}
	eW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eW {
		G = aV
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = eW + 1
	G = aV
aH:
	la = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[43])))
	lb = *(*int32)(unsafe.Add(a, uint32(G)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(lb)+72))
	if e0 == 0 {
		goto cD
	}
	lc = m.T0[e0].(func(*base.Module, int32, int32) int32)(m, G, eZ)
	a = m.M
	x = lc
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = x
	e1 = 303
	if x != 0 {
		goto cF
	}
	bh = G
	bi = e1
	bj = 0
	goto h
cC:
	eX = m.Env.PyErr_Occurred(m)
	a = m.M
	if eX == 0 {
		goto cG
	}
	k7 = m.G20
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	k9 = m.Env.PyErr_GivenExceptionMatches(m, eX, k8)
	a = m.M
	if k9 == 0 {
		goto aD
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cG:
	eY = Fn2594(m, cx)
	a = m.M
	if eY == 0 {
		goto aD
	}
	G = eY
	goto aH
cD:
	ld = m.Env.PyObject_GetAttr(m, G, eZ)
	a = m.M
	x = ld
	goto cE
cF:
	e2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < e2 {
		goto aI
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = e3
	if e3 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aI:
	le = *(*int32)(unsafe.Add(a, uint32(x)+4))
	lf = m.G32
	if le == lf {
		goto cH
	}
	aC = 0
	e8 = b + 148
	aW = x
	e9 = -2147483647
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aC
	y = Fn2583(m, aW, e8, e9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = y
	if aC == 0 {
		goto P
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fa {
		goto P
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fb
	if fb != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
P:
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fd {
		goto aJ
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fe
	if fe != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aJ:
	ff = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ff
	if y == ff {
		iO = fc
		goto aE
	}
	lg = m.G26
	if y == lg {
		goto aK
	}
	lh = m.G14
	if y == lh {
		goto aK
	}
	li = m.G5
	if y != li {
		goto cJ
	}
aK:
	lj = m.G26
	fi = base.B2i32(y == lj)
cK:
	fj = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fj {
		goto aL
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fk
	if fk != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aL:
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cy
	if fi == cy {
		bf = cy
		ai = d
		goto J
	}
	aD = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn2712(m, aD, b+192, b+188, b+184)
	a = m.M
	lk = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[39])))
	ll = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(ll)+72))
	if fm == 0 {
		goto cL
	}
	lm = m.T0[fm].(func(*base.Module, int32, int32) int32)(m, d, fl)
	a = m.M
	ab = lm
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ab
	fn = 305
	if ab != 0 {
		goto cN
	}
	fo = 0
	da = fn
	db = fo
	bV = fo
	goto M
cH:
	bF = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(x)+8))
	e4 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < e4 {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = e4 + 1
cO:
	e5 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < e5 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = e5 + 1
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bG
	e6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < e6 {
		goto aM
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = e7
	if e7 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aM:
	aC = bF
	e8 = b + 144
	aW = bG
	e9 = 2
	goto cI
cJ:
	fg = 0
	fh = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if fh < fg {
		iO = fg
		goto aE
	}
	fi = fh
	goto cK
cL:
	ln = m.Env.PyObject_GetAttr(m, d, fl)
	a = m.M
	ab = ln
	goto cM
cN:
	bH = 0
	lo = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[40])))
	n = Fn2627(m, ab, lp, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = n
	if n == bH {
		da = fn
		db = bH
		bV = bH
		goto M
	}
	fp = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fp {
		goto aN
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fq
	if fq != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	aX = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn2712(m, aX, b+180, b+176, b+172)
	a = m.M
	fr = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fr {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = fr + 1
cQ:
	fs = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fs {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fs + 1
cR:
	ft = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = lq
	lr = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = e
	aY = m.Env.PyObject_VectorcallMethod(m, lr, b+144, int32(-2147483646), int32(0))
	a = m.M
	fu = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fu {
		goto aO
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fv
	if fv != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aO:
	if aY == 0 {
		fE = n
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aY
	fw = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ls
	lt = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = n
	fx = m.Env.PyObject_VectorcallMethod(m, lt, b+144, int32(-2147483645), int32(0))
	a = m.M
	fy = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fy {
		goto aQ
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fz
	if fz != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	fA = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fA {
		goto aR
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fB
	if fB != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aR:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cz
	if fx == cz {
		fE = cz
		goto aP
	}
	fC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fC {
		goto aS
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fD
	if fD != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aS:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bI
	lu = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Fn2567(m, lu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bI
	lv = *(*int32)(unsafe.Add(a, uint32(b)+176))
	Fn2567(m, lv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bI
	lw = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn2567(m, lw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bI
	fN = fx
cS:
	lL = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn2567(m, lL)
	a = m.M
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cC
	lM = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Fn2567(m, lM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cC
	lN = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn2567(m, lN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cC
	bf = n
	ai = fN
	goto J
aP:
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aZ
	Fn2567(m, fE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aZ
	lx = m.G52
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	lz = Fn2713(m, aX, ly)
	a = m.M
	if lz == 0 {
		c8 = 307
		c9 = aZ
		goto O
	}
	cA = m.G1
	Fn2591(m, cA+79112, 307, cA+2886)
	a = m.M
	Fn2705(m, aX, b+196, b+204, b+200)
	a = m.M
	fF = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[47])))
	lA = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(lA)+72))
	if fG == 0 {
		goto cT
	}
	lB = m.T0[fG].(func(*base.Module, int32, int32) int32)(m, n, fF)
	a = m.M
	ac = lB
cU:
	fH = 309
	if ac == 0 {
		c8 = fH
		c9 = aZ
		goto O
	}
	lD = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[48])))
	fI = Fn2627(m, ac, lE, 0)
	a = m.M
	if fI != 0 {
		goto cV
	}
	c8 = fH
	c9 = ac
	goto O
cT:
	lC = m.Env.PyObject_GetAttr(m, n, fF)
	a = m.M
	ac = lC
	goto cU
cV:
	fJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fJ {
		goto aT
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fK
	if fK != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aT:
	fL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fL {
		goto aU
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fM
	if fM != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aU:
	lF = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn2567(m, lF)
	a = m.M
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cB
	lG = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn2567(m, lG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cB
	lH = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn2567(m, lH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cB
	lI = *(*int32)(unsafe.Add(a, uint32(b)+180))
	lJ = *(*int32)(unsafe.Add(a, uint32(b)+176))
	lK = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn2714(m, aX, lI, lJ, lK)
	a = m.M
	fN = fI
	goto cS
p:
	mf = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[49])))
	mg = m.G5
	if a2 != mg {
		goto cW
	}
	mh = m.G5
	if f != mh {
		goto q
	}
Q:
	gm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = gm
	gn = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[41])))
	cI = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[50])))
	ms = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	a3 = m.Env.X_PyDict_GetItem_KnownHash(m, mr, cI, ms)
	a = m.M
	if a3 == gm {
		goto cX
	}
	gp = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gp {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = gp + 1
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = a3
	ah = a3
cZ:
	nP = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[51])))
	nQ = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	ig = *(*int32)(unsafe.Add(a, uint32(nQ)+72))
	if ig == 0 {
		goto c0
	}
	nR = m.T0[ig].(func(*base.Module, int32, int32) int32)(m, ah, ie)
	a = m.M
	O = nR
c1:
	ih = 325
	if O == 0 {
		bU = ih
		goto r
	}
	ii = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ii {
		goto aV
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ij
	if ij != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aV:
	ik = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ik
	nT = *(*int32)(unsafe.Add(a, uint32(O)+4))
	nU = m.G32
	if nT == nU {
		goto c2
	}
	ip = -2147483647
	iq = ik
	ir = b + 148
	be = O
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = iq
	nV = Fn2583(m, be, ir, ip)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = nV
	bT = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if bT == 0 {
		goto R
	}
	is = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < is {
		goto R
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = it
	if it != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
R:
	iu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = iu
	iv = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < iv {
		goto aW
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = iw
	if iw != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aW:
	ix = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if ix == 0 {
		g = ih
		h = iu
		i = c
		goto a
	}
	iy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = iy
	iz = ix
	iA = iy
c4:
	iB = 0
	aL = f
	aM = iz
	aN = iB
	aO = iB
	aP = iA
	aQ = c
	aR = d
	goto l
cs:
	f9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < f9 {
		c = d
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = f9 + 1
	c = d
	goto p
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = T
	fP = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fP {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = fP + 1
c5:
	bJ = *(*int32)(unsafe.Add(a, uint32(T)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bJ
	fQ = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < fQ {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = fQ + 1
c6:
	lQ = m.Env.PyException_GetTraceback(m, T)
	a = m.M
	U = lQ
	ad = T
	ae = bJ
	goto cw
cx:
	lU = m.Env.PyObject_GetAttr(m, d, fR)
	a = m.M
	H = lU
	goto cy
aG:
	fZ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fZ {
		goto aX
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = f0
	if f0 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aX:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cE
	if ae == cE {
		goto S
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < f1 {
		goto S
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = f2
	if f2 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
S:
	f3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = f3
	if ad == f3 {
		goto T
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < f4 {
		goto T
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = f5
	if f5 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
T:
	f6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = f6
	if U == f6 {
		goto U
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < f7 {
		goto U
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = f8
	if f8 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	c = fY
	goto p
cz:
	fW = 0
	fX = m.Env.PyObject_Call(m, H, fT, fW)
	a = m.M
	if fX == fW {
		goto o
	}
	fY = fX
	goto aG
c7:
	mc = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn2567(m, mc)
	a = m.M
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cF
	md = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn2567(m, md)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cF
	me = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn2567(m, me)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cF
	Fn2714(m, a0, ae, ad, U)
	a = m.M
	c = gd
	goto p
cA:
	ga = m.G1
	Fn2591(m, ga+79112, 315, ga+2886)
	a = m.M
	Fn2705(m, a0, b+204, b+200, b+196)
	a = m.M
	gb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gb {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gb + 1
c8:
	gc = m.G1
	ma = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ma
	mb = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d
	gd = m.Env.PyObject_VectorcallMethod(m, mb, b+144, int32(-2147483646), int32(0))
	a = m.M
	ge = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ge {
		goto aY
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gf
	if gf != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aY:
	if gd != 0 {
		goto c7
	}
	gg = 321
	goto cB
r:
	g = bU
	h = 0
	i = c
	goto a
c9:
	mw = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[53])))
	mx = m.G5
	if a4 != mx {
		goto da
	}
	my = m.G5
	if f != my {
		goto s
	}
V:
	mI = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[54])))
	gx = Fn2582(m, mJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = gx
	t = 329
	if gx == 0 {
		bU = t
		goto r
	}
	gy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gy {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gy + 1
db:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bL
	mK = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	gz = m.Env.PyObject_VectorcallMethod(m, mL, b+144, int32(-2147483647), bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gA {
		aE = gz
		goto dc
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gB
	if gB != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
dd:
	mM = *(*int32)(unsafe.Add(a, uint32(b)+204))
	aE = mM
dc:
	if aE == 0 {
		g = t
		h = bL
		i = c
		goto a
	}
	mN = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[56])))
	a5 = m.Env.PyBytes_Join(m, mO, aE)
	a = m.M
	if a5 == 0 {
		g = t
		h = bL
		i = c
		goto a
	}
	gC = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gC {
		goto aZ
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gD
	if gD != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aZ:
	gE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gE
	af = *(*int32)(unsafe.Add(a, uint32(b)+200))
	mP = *(*int32)(unsafe.Add(a, uint32(af)+4))
	mQ = m.G32
	if mP == mQ {
		goto de
	}
	a6 = af
	gJ = b + 148
	cN = gE
	gK = -2147483647
df:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a5
	k = Fn2583(m, a6, gJ, gK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = k
	Fn2567(m, cN)
	a = m.M
	gL = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gL {
		goto a0
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = gM
	if gM != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
a0:
	gN = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gN {
		goto a1
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gO
	if gO != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
a1:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = a7
	if k == a7 {
		g = t
		h = a7
		i = c
		goto a
	}
	gP = *(*int32)(unsafe.Add(a, uint32(k)+4))
	mR = m.G13
	if gP == mR {
		goto dg
	}
	mS = m.G11
	if gP != mS {
		goto dh
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if gQ != 2 {
		a9 = gQ
		goto a2
	}
	gR = *(*int32)(unsafe.Add(a, uint32(k)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(gR)))
	gS = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gS {
		gT = gR
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = gS + 1
	mT = *(*int32)(unsafe.Add(a, uint32(k)+12))
	gT = mT
di:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = a8
	cO = *(*int32)(unsafe.Add(a, uint32(gT)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(cO)))
	if gU <= 1073741823 {
		g0 = gU
		cR = cO
		g1 = a8
		goto a3
	}
	cS = cO
	cT = a8
a4:
	g2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < g2 {
		goto a5
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = g3
	if g3 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	s = cS
	z = cT
W:
	hf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(s)+4))
	m8 = m.G11
	if hg == m8 {
		goto dj
	}
	m9 = m.G13
	if hg != m9 {
		goto dk
	}
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = s
	hh = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hh {
		cX = 0
		bN = hf
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = hh + 1
	hi = 0
	cX = hi
	bN = hi
a6:
	K = cX
	L = 0
X:
	V = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if bN != 0 {
		goto dl
	}
	nb = *(*int32)(unsafe.Add(a, uint32(V)+4))
	nc = m.G11
	hl = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if nb != nc {
		goto dm
	}
	if hl <= K {
		goto t
	}
	nd = *(*int32)(unsafe.Add(a, uint32(V)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(nd+K<<2)))
	hm = *(*int32)(unsafe.Add(a, uint32(cY)))
	if hm < 1073741824 {
		c0 = cY
		ho = hm
		goto a7
	}
	c1 = cY
a8:
	bO = K + 1
	aG = c1
dn:
	if L == 0 {
		goto Y
	}
	hv = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hv {
		goto Y
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = hw
	if hw != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
Y:
	nh = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[57])))
	ni = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hy = *(*int32)(unsafe.Add(a, uint32(ni)+72))
	if hy == 0 {
		goto do
	}
	nj = m.T0[hy].(func(*base.Module, int32, int32) int32)(m, e, hx)
	a = m.M
	u = nj
dp:
	hz = 0
	if u == hz {
		goto a9
	}
	hA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hA {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = hA + 1
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = e
	nl = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = u
	bP = m.Env.PyObject_VectorcallMethod(m, nm, b+144, int32(-2147483645), int32(0))
	a = m.M
	hB = *(*int32)(unsafe.Add(a, uint32(u)))
	if hB < 1073741824 {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
Z:
	if bP == 0 {
		goto a9
	}
	hF = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hF {
		K = bO
		L = aG
		goto X
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = hG
	if hG != 0 {
		K = bO
		L = aG
		goto X
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	K = bO
	L = aG
	goto X
ba:
	if gl == 0 {
		goto c9
	}
	goto Q
q:
	gh = 324
	I = m.Env.PyObject_RichCompare(m, f, a2, int32(2))
	a = m.M
	if I == 0 {
		bU = gh
		goto r
	}
	mm = m.G26
	if I == mm {
		goto bb
	}
	mn = m.G14
	if I == mn {
		goto bb
	}
	mo = m.G5
	if I != mo {
		goto ds
	}
bb:
	mp = m.G26
	cH = base.B2i32(I == mp)
dt:
	gi = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gi {
		goto bc
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gj
	if gj != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bc:
	gk = 0
	if cH < gk {
		g = gh
		h = gk
		i = c
		goto a
	}
	gl = cH
	goto ba
cW:
	cG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	mi = m.G25
	if cG == mi {
		goto q
	}
	mj = m.G27
	if cG != mj {
		goto du
	}
	if f == a2 {
		goto Q
	}
	goto q
du:
	mk = m.G33
	if cG != mk {
		goto q
	}
	if f == a2 {
		goto Q
	}
	ml = m.Env.PyUnicode_Equal(m, f, a2)
	a = m.M
	gl = base.B2i32(ml != 0)
	goto ba
ds:
	mq = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	cH = mq
	goto dt
cX:
	gq = m.Env.PyErr_Occurred(m)
	a = m.M
	if gq == 0 {
		goto bd
	}
	mt = m.G20
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	mv = m.Env.PyErr_GivenExceptionMatches(m, gq, mu)
	a = m.M
	if mv != 0 {
		goto dv
	}
	gr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gr
	g = 325
	h = gr
	i = c
	goto a
bd:
	cJ = Fn2594(m, cI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cJ
	if cJ != 0 {
		ah = cJ
		goto cZ
	}
	g = 325
	h = 0
	i = c
	goto a
dv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bd
be:
	id = 0
	bk = id
	bl = 330
	bm = hj
	bn = id
	bo = s
	bp = z
	bq = c
	goto g
a9:
	bk = 0
	bl = 331
	bm = hz
	bn = aG
	bo = s
	bp = z
	bq = c
	goto g
dw:
	hH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hH {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = hH + 1
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = f
	hI = 0
	bQ = 333
	nn = m.G1
	no = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[59])))
	hJ = Fn2740(m, f, no)
	a = m.M
	if hJ < hI {
		g = bQ
		h = hI
		i = c
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if hJ != 0 {
		goto aa
	}
	hK = 0
	np = m.G1
	nq = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[60])))
	hL = Fn2740(m, N, nq)
	a = m.M
	if hL < hK {
		g = bQ
		h = hK
		i = c
		goto a
	}
	if hL != 0 {
		goto aa
	}
	hM = 0
	nr = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[61])))
	hN = Fn2740(m, N, ns)
	a = m.M
	if hN < hM {
		g = bQ
		h = hM
		i = c
		goto a
	}
	if hN != 0 {
		goto aa
	}
	hO = 0
	nt = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[62])))
	hP = Fn2740(m, N, nu)
	a = m.M
	if hP < hO {
		g = bQ
		h = hO
		i = c
		goto a
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hQ {
		goto bf
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = hR
	if hR != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	if hP != 0 {
		goto u
	}
	nv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	nw = int32(*(*uint8)(unsafe.Add(a, uint32(nv)+87)))
	if nw&16 == 0 {
		goto dy
	}
	hS = 0
	hT = *(*int32)(unsafe.Add(a, uint32(c)))
	if hT <= 1073741823 {
		goto dz
	}
	c6 = hS
bg:
	ic = 0
	aL = f
	aM = c
	aN = ic
	aO = ic
	aP = c6
	aQ = c
	aR = d
	goto l
bh:
	if gw == 0 {
		goto dw
	}
	goto V
s:
	gs = 326
	J = m.Env.PyObject_RichCompare(m, f, a4, int32(2))
	a = m.M
	if J == 0 {
		bU = gs
		goto r
	}
	mD = m.G26
	if J == mD {
		goto bi
	}
	mE = m.G14
	if J == mE {
		goto bi
	}
	mF = m.G5
	if J != mF {
		goto dA
	}
bi:
	mG = m.G26
	cL = base.B2i32(J == mG)
dB:
	gt = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gt {
		goto bj
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gu
	if gu != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bj:
	gv = 0
	if cL < gv {
		g = gs
		h = gv
		i = c
		goto a
	}
	gw = cL
	goto bh
da:
	cK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	mz = m.G25
	if cK == mz {
		goto s
	}
	mA = m.G27
	if cK != mA {
		goto dC
	}
	if f == a4 {
		goto V
	}
	goto s
dC:
	mB = m.G33
	if cK != mB {
		goto s
	}
	if f == a4 {
		goto V
	}
	mC = m.Env.PyUnicode_Equal(m, f, a4)
	a = m.M
	gw = base.B2i32(mC != 0)
	goto bh
dA:
	mH = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	cL = mH
	goto dB
de:
	bM = *(*int32)(unsafe.Add(a, uint32(af)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(af)+12))
	gF = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < gF {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = gF + 1
dD:
	gG = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < gG {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = gG + 1
dE:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bM
	gH = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gH {
		goto bk
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gI
	if gI != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bk:
	a6 = bM
	gJ = b + 144
	cN = cM
	gK = 2
	goto df
dh:
	r = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if r == 0 {
		g = t
		h = a7
		i = c
		goto a
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < g4 {
		goto bl
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = g5
	if g5 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bl:
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cU
	m1 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(m1)+112))
	aF = m.T0[cV].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aF
	if aF == cU {
		g6 = cU
		goto dF
	}
	bb = m.T0[cV].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if bb != 0 {
		goto dG
	}
	g6 = 1
dF:
	g7 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < g7 {
		goto bm
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = g8
	if g8 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bm:
	g9 = 0
	m2 = Fn2729(m)
	a = m.M
	if m2 != 0 {
		g = t
		h = g9
		i = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g6
	ha = m.G1
	if aF != 0 {
		goto dH
	}
	hb = 29060
dI:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ha + hb
	m3 = m.G34
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	m5 = m.Env.PyErr_Format(m, m4, ha+55889, b+64)
	a = m.M
	g = t
	h = g9
	i = c
	goto a
a3:
	*(*int32)(unsafe.Add(a, uint32(cR))) = g0 + 1
	cS = cR
	cT = g1
	goto a4
dJ:
	ba = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ba
	gY = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gY {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = gY + 1
dK:
	cQ = *(*int32)(unsafe.Add(a, uint32(k)+20))
	gZ = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741824 <= gZ {
		cS = cQ
		cT = ba
		goto a4
	}
	g0 = gZ
	cR = cQ
	g1 = ba
	goto a3
a2:
	if a9 < 3 {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	mU = m.G1
	mV = m.G34
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	mX = m.Env.PyErr_Format(m, mW, mU+106887, b+32)
	a = m.M
	g = t
	h = a7
	i = c
	goto a
dg:
	gV = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if gV == 2 {
		goto dJ
	}
	a9 = gV
	goto a2
dL:
	cP = 0
	if a9 < cP {
		g = t
		h = cP
		i = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a9
	gW = m.G1
	if a9 == 1 {
		goto dM
	}
	gX = 29060
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gW + gX
	mY = m.G34
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	m0 = m.Env.PyErr_Format(m, mZ, gW+55889, b+48)
	a = m.M
	g = t
	h = cP
	i = c
	goto a
dM:
	gX = 107423
	goto dN
dG:
	hc = 0
	m6 = m.T0[cV].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	m7 = Fn2728(m, m6, 2)
	a = m.M
	if hc <= m7 {
		goto dO
	}
	iI = bb
	iJ = t
	iK = r
	iL = hc
	iM = c
	goto aF
dH:
	hb = 107423
	goto dI
dO:
	hd = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hd {
		s = bb
		z = aF
		goto W
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = he
	if he != 0 {
		s = bb
		z = aF
		goto W
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	s = bb
	z = aF
	goto W
dk:
	cW = m.Env.PyObject_GetIter(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cW
	hj = 0
	if cW == hj {
		goto be
	}
	na = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	hk = *(*int32)(unsafe.Add(a, uint32(na)+112))
	if hk == 0 {
		goto be
	}
	cX = -1
	bN = hk
	goto a6
t:
	hs = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hs {
		goto bn
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ht
	if ht != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	hu = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hu {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = hu + 1
dP:
	dc = f
	dd = z
	de = L
	df = s
	dg = z
	dh = c
	di = d
	goto ag
dl:
	hp = m.T0[bN].(func(*base.Module, int32) int32)(m, V)
	a = m.M
	if hp != 0 {
		bO = K
		aG = hp
		goto dn
	}
	hq = m.Env.PyErr_Occurred(m)
	a = m.M
	if hq == 0 {
		goto t
	}
	ne = m.G15
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	ng = Fn2615(m, hq, nf)
	a = m.M
	if ng != 0 {
		goto dQ
	}
	hr = 0
	bk = hr
	bl = 330
	bm = hr
	bn = L
	bo = s
	bp = z
	bq = c
	goto g
a7:
	*(*int32)(unsafe.Add(a, uint32(c0))) = ho + 1
	c1 = c0
	goto a8
dm:
	if hl <= K {
		goto t
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(V+K<<2+16)))
	hn = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < hn {
		c1 = cZ
		goto a8
	}
	c0 = cZ
	ho = hn
	goto a7
dQ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
do:
	nk = m.Env.PyObject_GetAttr(m, e, hx)
	a = m.M
	u = nk
	goto dp
dr:
	c2 = hB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c2
	if c2 == 0 {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	hD = c2
dS:
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hE
	if hE != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto Z
dR:
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	hC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hC {
		goto Z
	}
	hD = hC
	goto dS
dy:
	ia = 0
	ib = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ib {
		bY = ia
		bZ = c
		bg = d
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ib + 1
	bY = ia
	bZ = c
	bg = d
	goto K
dz:
	*(*int32)(unsafe.Add(a, uint32(c))) = hT + 1
	c6 = hS
	goto bg
u:
	ag = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn2712(m, ag, b+192, b+188, b+184)
	a = m.M
	nx = m.G1
	ny = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[63])))
	W = Fn2582(m, ny)
	a = m.M
	if W == 0 {
		goto bo
	}
	nz = *(*int32)(unsafe.Add(a, uint32(W)+4))
	nA = m.G32
	if nz == nA {
		goto dT
	}
	h0 = b + 148
	c5 = 0
	bc = W
	h1 = -2147483647
dU:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c5
	h2 = Fn2583(m, bc, h0, h1)
	a = m.M
	Fn2567(m, c5)
	a = m.M
	h3 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < h3 {
		goto bp
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = h4
	if h4 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bp:
	if h2 == 0 {
		goto bo
	}
	h5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = h5
	nB = *(*int32)(unsafe.Add(a, uint32(b)+192))
	nC = *(*int32)(unsafe.Add(a, uint32(b)+188))
	nD = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn2714(m, ag, nB, nC, nD)
	a = m.M
	iz = h2
	iA = h5
	goto c4
aa:
	hU = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hU {
		goto u
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = hV
	if hV != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto u
bo:
	nE = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn2567(m, nE)
	a = m.M
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bd
	nF = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn2567(m, nF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bd
	nG = m.G34
	nH = *(*int32)(unsafe.Add(a, uint32(nG)))
	nI = Fn2713(m, ag, nH)
	a = m.M
	if nI == bd {
		goto dV
	}
	bR = *(*int32)(unsafe.Add(a, uint32(ag)+88))
	h6 = 0
	*(*int32)(unsafe.Add(a, uint32(ag)+88)) = h6
	if bR == h6 {
		goto ab
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < h7 {
		goto ab
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = h8
	if h8 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
ab:
	h9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h9 {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h9 + 1
dW:
	nJ = *(*int32)(unsafe.Add(a, uint32(b)+192))
	nK = *(*int32)(unsafe.Add(a, uint32(b)+188))
	nL = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn2714(m, ag, nJ, nK, nL)
	a = m.M
	c6 = 0
	goto bg
dT:
	c3 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	hW = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < hW {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = hW + 1
dX:
	hX = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < hX {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = hX + 1
dY:
	hY = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hY {
		goto bq
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = hZ
	if hZ != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bq:
	h0 = b + 144
	c5 = c4
	bc = c3
	h1 = 2
	goto dU
dV:
	nM = *(*int32)(unsafe.Add(a, uint32(b)+192))
	nN = *(*int32)(unsafe.Add(a, uint32(b)+188))
	nO = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn2714(m, ag, nM, nN, nO)
	a = m.M
	g = 335
	h = bd
	i = c
	goto a
c0:
	nS = m.Env.PyObject_GetAttr(m, ah, ie)
	a = m.M
	O = nS
	goto c1
c2:
	bS = *(*int32)(unsafe.Add(a, uint32(O)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bS
	c7 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	il = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < il {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = il + 1
dZ:
	im = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < im {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = im + 1
d0:
	in = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < in {
		goto br
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = io
	if io != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
br:
	ip = 2
	iq = bS
	ir = b + 144
	be = c7
	goto c3
bG:
	ob = m.G5
	oc = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[32])))
	od = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(od)+72))
	if S != ob {
		goto d1
	}
	if b2 == 0 {
		goto d2
	}
	oe = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, e, b1)
	a = m.M
	b3 = oe
d3:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = b3
	if b3 != 0 {
		p = b3
		l = b
		goto b
	}
	iU = 0
	P = iU
	Q = 287
	R = iU
	goto c
d1:
	if b2 == 0 {
		goto d4
	}
	og = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, e, b1)
	a = m.M
	A = og
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = A
	iV = 0
	iW = 289
	if A != 0 {
		goto bW
	}
	b4 = iW
	b5 = iV
	goto n
d2:
	of = m.Env.PyObject_GetAttr(m, e, b1)
	a = m.M
	b3 = of
	goto d3
d4:
	oh = m.Env.PyObject_GetAttr(m, e, b1)
	a = m.M
	A = oh
	goto d5
an:
	if iY == 0 {
		goto d6
	}
	oj = *(*int32)(unsafe.Add(a, uint32(iY)+12))
	if oj != 0 {
		ok = Fn2741(m, A, S)
		a = m.M
		aJ = ok
		goto ao
	}
d6:
	ol = Fn2742(m, A, S)
	a = m.M
	aJ = ol
	goto ao
}
func Fn3379(m *base.Module, l0 int32) int32 {
	a := m.M
	var iD, b, iE, c3, iF, iG, iH, c4, c5, bG, bY, c6, c7, c8, c9, da int32
	var db, bZ, iI, iJ, iK, iL, b0, b1, dc, iM, dd, b2, iN, de, iO, df int32
	var dg, dh, di, dj, dk, dl, b3, p, a4, dm, dn, b4, iP, iQ, aI, bH int32
	var av, iR, iS, do, dp, iT, dq, dr, b5, a5, iU, iV, b6, bI, b7, b8 int32
	var bJ, bK, b9, ca, bL, cb, iW, iX, ds, dt, bM, iY, bN, du, dv, iZ int32
	var dw, dx, cc, bO, dy, dz, dA, cd, ce, dB, dC, dD, dE, dF, cf, dG int32
	var dH, i0, i1, i2, dI, i3, dJ, i4, i5, dK, a6, dL, dM, dN, dO, i6 int32
	var i7, dP, i8, i9, cg, ja, dQ, jb, jc, jd, ch, je, jf, jg, jh, ci int32
	var ji, jj, dR, jk, jl, jm, jn, jo, jp, jq, jr, js, jt, ju, jv, jw int32
	var cj, aJ, dS, dT, jx, jy, jz, dU, dV, dW, ck, jA, jB, aK, dX, jC int32
	var jD, jE, dY, dZ, bP, jF, jG, aL, d0, jH, jI, jJ, d1, d2, d3, jK int32
	var cl, jL, aw, d4, jM, d5, aM, d6, jN, jO, jP, d7, d8, d9, ea, cm int32
	var jQ, jR, jS, I, eb, ec, bQ, ed, aN, ee, jT, jU, jV, ef, eg, aO int32
	var eh, jW, jX, jY, ei, ej, ek, el, em, jZ, cn, j0, ax, en, j1, eo int32
	var aP, ep, j2, j3, j4, eq, er, es, et, a7, j5, eu, j6, aQ, bR, j7 int32
	var co, ev, aR, j8, j9, ka, ew, ex, ey, ez, eA, eB, kb, eC, kc, ay int32
	var eD, kd, eE, aS, eF, ke, kf, kg, eG, eH, eI, eJ, eK, kh, eL, ki int32
	var az, eM, kj, eN, aT, eO, kk, kl, km, eP, eQ, eR, eS, eT, kn, eU int32
	var ko, aA, eV, kp, kq, aU, eW, eX, kr, ks, kt, eY, eZ, e0, e1, e2 int32
	var ku, n, kv, aB, e3, kw, e4, aV, e5, kx, ky, kz, e6, e7, e8, e9 int32
	var fa, kA, kB, a8, kC, kD, aW, fb, fc, cp, fd, kE, kF, kG, fe, ff int32
	var kH, kI, U, kJ, fg, kK, fh, kL, kM, r, fi, fj, kN, kO, V, kP int32
	var fk, kQ, fl, kR, kS, N, fm, fn, fo, kT, kU, W, kV, fp, kW, fq int32
	var kX, kY, aC, fr, fs, aX, ft, fu, fv, fw, fx, fy, fz, fA, kZ, k0 int32
	var k1, fB, fC, k2, k3, X, k4, fD, k5, fE, k6, k7, aY, fF, fG, fH int32
	var k8, k9, Y, fI, fJ, fK, fL, fM, la, lb, lc, ld, le, lf, lg, aZ int32
	var fN, fO, fP, s, fQ, fR, lh, li, fS, fT, fU, lj, cq, bS, fV, Z int32
	var cr, fW, lk, ll, lm, fX, fY, o, ln, lo, a0, fZ, lp, lq, f0, f1 int32
	var f2, bT, f3, lr, f4, f5, ls, f6, f7, lt, cs, f8, lu, lv, lw, aD int32
	var lx, ly, a1, f9, ga, lz, gb, gc, gd, ge, gf, gg, lA, lB, lC, gh int32
	var gi, lD, lE, aa, lF, gj, lG, gk, lH, lI, a2, gl, gm, t, gn, gp int32
	var lJ, lK, gq, gr, gs, lL, ct, bU, gt, ab, gu, gv, lM, lN, lO, gw int32
	var gx, q, gy, bV, gz, lP, lQ, lR, gA, gB, lS, lT, lU, cu, gC, lV int32
	var lW, lX, a9, lY, lZ, l1, l2, ac, l3, ba, gD, gE, l4, l5, l6, gF int32
	var gG, u, gH, cv, gI, l7, l8, l9, cw, gJ, ma, mb, mc, bb, md, me int32
	var mf, mg, ad, mh, bc, gK, gL, mi, mj, mk, gM, gN, v, gO, cx, gP int32
	var ml, mm, mn, cy, gQ, mo, mp, mq, bd, mr, ms, mt, mu, ae, mv, be int32
	var gR, gS, mw, mx, my, gT, gU, w, gV, cz, gW, mz, mA, mB, cA, gX int32
	var mC, mD, mE, bf, mF, mG, mH, mI, af, mJ, bg, gY, gZ, mK, mL, mM int32
	var g0, g1, x, g2, cB, g3, mN, mO, mP, cC, g4, mQ, mR, mS, bh, mT int32
	var mU, mV, mW, ag, mX, bi, g5, g6, mY, mZ, m0, g7, g8, y, g9, cD int32
	var ha, m1, m2, m3, cE, hb, m4, m5, m6, bj, m7, m8, m9, na, ah, nb int32
	var bk, hc, hd, nc, nd, ne, he, hf, z, hg, cF, hh, nf, ng, nh, cG int32
	var hi, ni, nj, nk, bl, nl, nm, nn, no, ai, np, bm, hj, hk, nq, nr int32
	var ns, hl, hm, A, hn, cH, ho, nt, nu, nv, cI, hp, nw, nx, ny, bn int32
	var nz, nA, nB, nC, aj, nD, bo, hq, hr, nE, nF, nG, hs, ht, B, hu int32
	var cJ, hv, nH, nI, nJ, cK, hw, nK, nL, nM, bp, nN, nO, nP, nQ, ak int32
	var nR, bq, hx, hy, nS, nT, nU, hz, hA, C, hB, cL, hC, nV, nW, nX int32
	var cM, hD, nY, nZ, n0, br, n1, n2, n3, n4, al, n5, bs, hE, hF, n6 int32
	var n7, n8, hG, hH, D, hI, cN, hJ, n9, oa, ob, cO, hK, oc, od, oe int32
	var bt, of, og, oh, oi, am, oj, bu, hL, hM, ok, ol, om, hN, hO, E int32
	var hP, cP, hQ, on, oo, op, cQ, hR, oq, or, os, bv, ot, ou, ov, ow int32
	var an, ox, bw, hS, hT, oy, oz, oA, hU, hV, F, hW, cR, hX, oB, oC int32
	var oD, cS, hY, oE, oF, oG, bx, oH, oI, oJ, oK, ao, oL, by, hZ, h0 int32
	var oM, oN, oO, h1, h2, G, h3, cT, h4, oP, oQ, oR, cU, h5, oS, oT int32
	var oU, bz, oV, oW, oX, oY, ap, oZ, bA, h6, h7, o0, o1, o2, h8, h9 int32
	var H, ia, cV, ib, o3, o4, o5, cW, ic, o6, o7, o8, bB, o9, pa, pb int32
	var pc, aq, pd, bC, id, ie, pe, pf, pg, ig, ih, a3, ii, ij, ph, pi int32
	var pj, ik, il, O, P, Q, R, cX, aE, aF, J, K, L, im, S, ar int32
	var as, at, au, in, io, i, j, k, l, ip, iq, bD, bE, bF, f, g int32
	var h, ir, is, aG, aH, bW, it, iu, iv, pk, pl, pm, cY, cZ, iw, ix int32
	var c, d, e, pn, iy, po, pp, c0, iz, bX, pq, iA, iB, pr, ps, pt int32
	var pu, T, pv, pw, iC, c1, c2 int32
	var px, py, pz, pA, pB, pC int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = iM, le, l3, mh, mv, mJ, mX, nb, np, nD, nR, n5, oj, ox, oL, oZ
	_ = pd
	iD = m.G0
	b = iD - 272
	m.G0 = b
	iE = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[64])))
	if c3 == 0 {
		goto aR
	}
	if c3 != l0 {
		goto aS
	}
	c1 = 0
	c2 = b
D:
	m.G0 = c2 + 272
	return c1
aR:
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c4 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c4 + 1
aT:
	c5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[64]))) = l0
	bG = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[65]))) = bG
	bY = 0
	if bG != 0 {
		goto aU
	}
	c = b
	d = bY
	e = 1
a:
	pn = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[64])))
	if iy == 0 {
		goto aV
	}
	po = m.G1
	pp = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[65])))
	if d^1|base.B2i32(pp == 0) != 0 {
		bX = iy
		goto aW
	}
	c0 = m.G1
	Fn3396(m, c0+77735, e, c0+2957)
	a = m.M
	iz = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[64])))
	if iz == 0 {
		T = c
		goto g
	}
	bX = iz
aW:
	pq = m.G1
	*(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[64]))) = 0
	iA = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < iA {
		T = c
		goto g
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = iB
	if iB != 0 {
		T = c
		goto g
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
	T = c
g:
	pv = m.G1
	pw = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[64])))
	if pw != 0 {
		goto aX
	}
	iC = -1
aY:
	c1 = iC
	c2 = T
	goto D
aS:
	iF = m.G1
	iG = m.G6
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	m.Env.PyErr_SetString(m, iH, iF+105854)
	a = m.M
	c1 = -1
	c2 = b
	goto D
aU:
	c6 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < c6 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = c6 + 1
aZ:
	c7 = m.G1
	c8 = m.Env.PyImport_AddModuleRef(m, c7+20945)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[66]))) = c8
	if c8 == 0 {
		c = b
		d = bY
		e = 1
		goto a
	}
	c9 = m.G1
	da = m.Env.PyImport_AddModuleRef(m, c9+68928)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[67]))) = da
	if da == 0 {
		c = b
		d = bY
		e = 1
		goto a
	}
	db = 0
	bZ = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[64])))
	iJ = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[66])))
	iK = m.Env.PyObject_SetAttrString(m, iI, bZ+88571, iJ)
	a = m.M
	if !(db <= iK) {
		c = b
		d = db
		e = 1
		goto a
	}
	iL = m.G7
	b0 = *(*int32)(unsafe.Add(a, uint32(iL)))
	if b0&-65536 == 51314688 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = int32(uint32(b0) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+52))) = int32(uint32(b0)>>16) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 64424509443
	b1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b1 + 77740
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b1 + 58132
	dc = b + 64
	iM = m.Env.PyOS_snprintf(m, dc, int32(200), b1+79590, b+32)
	a = m.M
	dd = 1
	b2 = 0
	iN = m.Env.PyErr_WarnEx(m, b2, dc, dd)
	a = m.M
	if iN < b2 {
		c = b
		d = b2
		e = dd
		goto a
	}
a0:
	de = 0
	iO = m.G1
	df = m.Env.PyTuple_New(m, de)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[68]))) = df
	if df == 0 {
		c = b
		d = de
		e = 1
		goto a
	}
	dg = 0
	dh = m.G1
	di = m.Env.PyBytes_FromStringAndSize(m, dh+107423, dg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[69]))) = di
	if di == 0 {
		c = b
		d = dg
		e = 1
		goto a
	}
	dj = 0
	dk = m.G1
	dl = m.Env.PyUnicode_FromStringAndSize(m, dk+107423, dj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[70]))) = dl
	if dl == 0 {
		c = b
		d = dj
		e = 1
		goto a
	}
	b3 = 0
	p = m.Env.PyBytes_FromStringAndSize(m, b3, int32(2658))
	a = m.M
	if p == b3 {
		c = b
		d = b3
		e = 1
		goto a
	}
	a4 = p + 16
	dm = 0
	dn = dm
	b4 = dm
a1:
	iP = m.G1
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(iP+276576+b4))))
	aI = dn
	bH = iQ | 65280
	av = b4 + 1
a2:
	if bH&1 == 0 {
		goto a3
	}
	iR = m.G1
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(iR+276576+av))))
	*(*uint8)(unsafe.Add(a, uint32(a4+aI))) = uint8(iS)
	do = 1
	bJ = aI + do
	bK = av + do
a4:
	if 2658 <= uint32(bJ) {
		goto a5
	}
	if bH&512 == 0 {
		dn = bJ
		b4 = bK
		goto a1
	}
	aI = bJ
	bH = int32(uint32(bH) >> 1)
	av = bK
	goto a2
a5:
	if bK != 1527 {
		goto a6
	}
	b9 = 0
	ca = b9
	bL = b9
	cb = b9
a7:
	iW = m.G1
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(iW+276064+bL))))
	ds = iX & 63
	dt = 0
	bM = m.Env.PyUnicode_DecodeUTF8(m, a4+ca, ds, dt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bM
	if bM == dt {
		bN = bM
		goto E
	}
	if uint32(cb) < 9 {
		bN = bM
		goto E
	}
	m.Env.PyUnicode_InternInPlace(m, b+64)
	a = m.M
	iY = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bN = iY
E:
	if bN != 0 {
		goto a8
	}
	du = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < du {
		goto F
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dv
	if dv != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
F:
	c = b
	d = 0
	e = 1
	goto a
a3:
	dp = av + 2
	iT = m.G1
	dq = iT + 276576 + av
	dr = int32(*(*int8)(unsafe.Add(a, uint32(dq))))
	b5 = dr & 255
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(dq+1))))
	if dr <= -1 {
		goto a9
	}
	b6 = dp
	bI = a5
	b7 = b5
G:
	b8 = bI + 3
	if b8 == 0 {
		goto ba
	}
	base.MemoryCopy(m, a4+aI, a4+(aI-(b7+bI))+-3, b8)
ba:
	bJ = b8 + aI
	bK = b6
	goto a4
a9:
	if !(base.I32_extend8_s(a5) < 0) {
		b6 = dp
		bI = a5 & 31
		b7 = a5<<2&384 + b5
		goto G
	}
	iU = m.G1
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(iU+276576+av+2))))
	b6 = av + 3
	bI = iV
	b7 = a5<<7&16256 + b5
	goto G
a6:
	pk = m.G1
	pl = m.G6
	pm = *(*int32)(unsafe.Add(a, uint32(pl)))
	m.Env.PyErr_SetString(m, pm, pk+78094)
	a = m.M
	cY = 0
	cZ = 1
	iw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < iw {
		c = b
		d = cY
		e = cZ
		goto a
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ix
	if ix != 0 {
		c = b
		d = cY
		e = cZ
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	c = b
	d = cY
	e = cZ
	goto a
bb:
	cc = dw
	bO = -80
bc:
	dy = m.G1
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(dy+276496+bO+80))))
	dA = m.Env.PyBytes_FromStringAndSize(m, a4+cc, dz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dy+936228+bO+720))) = dA
	if dA != 0 {
		goto bd
	}
	cd = 0
	ce = 1
	dB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dB {
		c = b
		d = cd
		e = ce
		goto a
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dC
	if dC != 0 {
		c = b
		d = cd
		e = ce
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	c = b
	d = cd
	e = ce
	goto a
a8:
	iZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(iZ+936228+bL+212))) = bN
	dw = ca + ds
	dx = cb + 1
	if dx != 107 {
		ca = dw
		bL = bL + 4
		cb = dx
		goto a7
	}
	goto bb
be:
	dE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dE {
		goto H
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dF
	if dF != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
H:
	cf = 212
bf:
	dG = 0
	dH = 1
	i0 = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(i0+936228+cf)))
	i2 = m.Env.PyObject_Hash(m, i1)
	a = m.M
	if i2 == -1 {
		c = b
		d = dG
		e = dH
		goto a
	}
	dI = cf + 4
	if dI != 720 {
		cf = dI
		goto bf
	}
	i3 = m.G1
	dJ = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[71]))) = dJ
	if dJ == 0 {
		c = b
		d = dG
		e = dH
		goto a
	}
	i4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i4 != 0 {
		goto d
	}
	i5 = m.G8
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i5
	dK = 1
	a6 = m.Env.PyTuple_Pack(m, dK, b+16)
	a = m.M
	if a6 == 0 {
		goto bg
	}
	dL = m.G1
	dM = Fn3380(m, 0, dL+753360, a6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[72]))) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < dN {
		dP = dM
		goto bh
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = dO
	if dO != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bi:
	i6 = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[72])))
	dP = i7
bh:
	if dP != 0 {
		goto I
	}
bg:
	i8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i8 == 0 {
		goto I
	}
	c = b
	d = 1
	e = dK
	goto a
bd:
	dD = bO + 4
	if dD != 0 {
		cc = cc + dz
		bO = dD
		goto bc
	}
	goto be
d:
	iv = 1
	c = b
	d = iv
	e = iv
	goto a
I:
	i9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i9 != 0 {
		goto d
	}
	cg = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[72])))
	dQ = Fn3380(m, ja, cg+753448, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[73]))) = dQ
	if dQ != 0 {
		goto bj
	}
	jb = m.Env.PyErr_Occurred(m)
	a = m.M
	if jb != 0 {
		goto d
	}
bj:
	jc = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[74])))
	if jd == 0 {
		goto bk
	}
	ch = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[64])))
	jf = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[75])))
	jg = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[76])))
	jh = m.Env.PyObject_SetAttr(m, je, jf, jg)
	a = m.M
	if jh < 0 {
		goto d
	}
bk:
	ci = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if ci == 0 {
		goto d
	}
	ji = m.G1
	jj = m.Env.PyDict_GetItemString(m, ci, ji+77740)
	a = m.M
	if jj != 0 {
		goto bl
	}
	dR = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[64])))
	jl = m.Env.PyDict_SetItemString(m, ci, dR+77740, jk)
	a = m.M
	if jl < 0 {
		goto d
	}
bl:
	jm = Fn3381(m)
	a = m.M
	if jm < 0 {
		goto d
	}
	jn = Fn3382(m)
	a = m.M
	if jn < 0 {
		goto d
	}
	jo = Fn3383(m)
	a = m.M
	if jo < 0 {
		goto d
	}
	jp = Fn3384(m)
	a = m.M
	if jp < 0 {
		goto d
	}
	jq = Fn3385(m)
	a = m.M
	if jq < 0 {
		goto d
	}
	jr = Fn3386(m)
	a = m.M
	if jr < 0 {
		goto d
	}
	js = Fn3387(m)
	a = m.M
	if js < 0 {
		goto d
	}
	jt = Fn3388(m)
	a = m.M
	if jt < 0 {
		goto d
	}
	ju = Fn3389(m)
	a = m.M
	if ju < 0 {
		goto d
	}
	jv = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[77])))
	cj = 0
	aJ = Fn3390(m, jw, cj, cj)
	a = m.M
	if aJ == cj {
		goto d
	}
	dS = 0
	dT = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[65])))
	jy = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[77])))
	jz = m.Env.PyDict_SetItem(m, jx, jy, aJ)
	a = m.M
	if dS <= jz {
		goto bm
	}
	J = aJ
	K = 1
	L = dS
e:
	im = 0
	S = J
	ar = K
	as = L
	at = im
	au = im
i:
	in = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < in {
		goto J
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = io
	if io != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
J:
	if at == 0 {
		bD = ar
		bE = as
		bF = au
		goto j
	}
	i = ar
	j = as
	k = at
	l = au
c:
	ip = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ip {
		bD = i
		bE = j
		bF = l
		goto j
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = iq
	if iq != 0 {
		bD = i
		bE = j
		bF = l
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	bD = i
	bE = j
	bF = l
j:
	if bF == 0 {
		aG = bD
		aH = bE
		goto k
	}
	f = bD
	g = bE
	h = bF
b:
	ir = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ir {
		aG = f
		aH = g
		goto k
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = is
	if is != 0 {
		aG = f
		aH = g
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	aG = f
	aH = g
k:
	bW = 1
	if aH == 0 {
		c = b
		d = bW
		e = aG
		goto a
	}
	it = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < it {
		c = b
		d = bW
		e = aG
		goto a
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = iu
	if iu != 0 {
		c = b
		d = bW
		e = aG
		goto a
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	c = b
	d = bW
	e = aG
	goto a
bm:
	dU = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dU {
		goto K
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dV
	if dV != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
K:
	dW = 1
	ck = 0
	jA = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[78])))
	aK = Fn3390(m, jB, ck, ck)
	a = m.M
	if aK == 0 {
		c = b
		d = dW
		e = 2
		goto a
	}
	dX = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[65])))
	jD = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[78])))
	jE = m.Env.PyDict_SetItem(m, jC, jD, aK)
	a = m.M
	if !(0 <= jE) {
		J = aK
		K = 2
		L = ck
		goto e
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dY {
		goto L
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dZ
	if dZ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
L:
	bP = 0
	jF = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[79])))
	aL = Fn3390(m, jG, bP, bP)
	a = m.M
	if aL == 0 {
		c = b
		d = dW
		e = 3
		goto a
	}
	d0 = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[65])))
	jI = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[79])))
	jJ = m.Env.PyDict_SetItem(m, jH, jI, aL)
	a = m.M
	if !(0 <= jJ) {
		J = aL
		K = 3
		L = bP
		goto e
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < d1 {
		goto M
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = d2
	if d2 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
M:
	d3 = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jK
	cl = 1
	jL = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[81])))
	aw = Fn3390(m, jL, b+64, cl)
	a = m.M
	if aw == 0 {
		c = b
		d = cl
		e = 4
		goto a
	}
	d4 = 4
	jM = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[80])))
	aM = Fn3391(m, aw, d5)
	a = m.M
	if aM == 0 {
		J = aw
		K = d4
		L = bP
		goto e
	}
	d6 = 0
	jN = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[65])))
	jP = m.Env.PyDict_SetItem(m, jO, d5, aM)
	a = m.M
	if jP < d6 {
		O = aw
		P = d4
		Q = d6
		R = aM
		goto f
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < d7 {
		goto N
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = d8
	if d8 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
N:
	d9 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < d9 {
		goto O
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ea
	if ea != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
O:
	cm = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jQ
	jR = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jR
	jS = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[84])))
	I = Fn3390(m, jS, b+64, 2)
	a = m.M
	if I != 0 {
		goto bn
	}
	c = b
	d = cl
	e = 5
	goto a
h:
	J = aE
	K = aF
	L = 0
	goto e
l:
	J = cX
	K = 31
	L = 0
	goto e
f:
	S = O
	ar = P
	as = Q
	at = R
	au = 0
	goto i
bn:
	eb = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[83])))
	bQ = 5
	ed = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[82])))
	aN = Fn3391(m, I, ed)
	a = m.M
	if aN == 0 {
		aE = I
		aF = bQ
		goto h
	}
	ee = 0
	jT = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[65])))
	jV = m.Env.PyDict_SetItem(m, jU, ed, aN)
	a = m.M
	if jV < ee {
		O = I
		P = bQ
		Q = ee
		R = aN
		goto f
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ef {
		goto P
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eg
	if eg != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
P:
	aO = Fn3391(m, I, ec)
	a = m.M
	if aO == 0 {
		aE = I
		aF = bQ
		goto h
	}
	eh = 0
	jW = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[65])))
	jY = m.Env.PyDict_SetItem(m, jX, ec, aO)
	a = m.M
	if jY < eh {
		O = I
		P = bQ
		Q = eh
		R = aO
		goto f
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ei {
		goto Q
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ej
	if ej != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
Q:
	ek = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ek {
		goto R
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = el
	if el != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
R:
	em = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jZ
	cn = 1
	j0 = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[86])))
	ax = Fn3390(m, j0, b+64, cn)
	a = m.M
	if ax == 0 {
		c = b
		d = cn
		e = 6
		goto a
	}
	en = 6
	j1 = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[85])))
	aP = Fn3391(m, ax, eo)
	a = m.M
	if aP == 0 {
		aE = ax
		aF = en
		goto h
	}
	ep = 0
	j2 = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[65])))
	j4 = m.Env.PyDict_SetItem(m, j3, eo, aP)
	a = m.M
	if j4 < ep {
		O = ax
		P = en
		Q = ep
		R = aP
		goto f
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eq {
		goto S
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = er
	if er != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
S:
	es = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < es {
		goto T
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = et
	if et != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
T:
	a7 = m.G1
	px = *(*int64)(unsafe.Add(a, uint32(a7)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = px
	j5 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j5
	py = *(*int64)(unsafe.Add(a, uint32(a7)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = py
	pz = *(*int64)(unsafe.Add(a, uint32(a7)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = pz
	eu = 7
	j6 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[78])))
	aQ = Fn3390(m, j6, b+64, eu)
	a = m.M
	if aQ == 0 {
		c = b
		d = cn
		e = eu
		goto a
	}
	bR = m.G1
	pA = *(*int64)(unsafe.Add(a, uint32(bR)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = pA
	j7 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j7
	pB = *(*int64)(unsafe.Add(a, uint32(bR)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = pB
	pC = *(*int64)(unsafe.Add(a, uint32(bR)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = pC
	co = 0
bo:
	ev = *(*int32)(unsafe.Add(a, uint32(b+64+co)))
	aR = Fn3391(m, aQ, ev)
	a = m.M
	if aR == 0 {
		goto U
	}
	j8 = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[65])))
	ka = m.Env.PyDict_SetItem(m, j9, ev, aR)
	a = m.M
	if ka < 0 {
		goto U
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ew {
		goto V
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ex
	if ex != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
V:
	ey = co + 4
	if ey != 28 {
		co = ey
		goto bo
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ez {
		goto W
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eA
	if eA != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
W:
	eB = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = kb
	eC = 1
	kc = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[92])))
	ay = Fn3390(m, kc, b+64, eC)
	a = m.M
	if ay != 0 {
		goto bp
	}
	c = b
	d = eC
	e = 17
	goto a
U:
	O = aQ
	P = 7
	Q = 0
	R = aR
	goto f
bp:
	eD = 17
	kd = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[91])))
	aS = Fn3391(m, ay, eE)
	a = m.M
	if aS == 0 {
		aE = ay
		aF = eD
		goto h
	}
	eF = 0
	ke = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[65])))
	kg = m.Env.PyDict_SetItem(m, kf, eE, aS)
	a = m.M
	if kg < eF {
		O = ay
		P = eD
		Q = eF
		R = aS
		goto f
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eG {
		goto X
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eH
	if eH != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
X:
	eI = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eI {
		goto Y
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eJ
	if eJ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
Y:
	eK = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = kh
	eL = 1
	ki = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[94])))
	az = Fn3390(m, ki, b+64, eL)
	a = m.M
	if az == 0 {
		c = b
		d = eL
		e = 18
		goto a
	}
	eM = 18
	kj = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[93])))
	aT = Fn3391(m, az, eN)
	a = m.M
	if aT == 0 {
		aE = az
		aF = eM
		goto h
	}
	eO = 0
	kk = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[65])))
	km = m.Env.PyDict_SetItem(m, kl, eN, aT)
	a = m.M
	if km < eO {
		O = az
		P = eM
		Q = eO
		R = aT
		goto f
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eP {
		goto Z
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eQ
	if eQ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
Z:
	eR = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eR {
		goto aa
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eS
	if eS != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aa:
	eT = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = kn
	eU = 1
	ko = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[96])))
	aA = Fn3390(m, ko, b+64, eU)
	a = m.M
	if aA == 0 {
		c = b
		d = eU
		e = 19
		goto a
	}
	eV = 19
	kp = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[95])))
	aU = Fn3391(m, aA, kq)
	a = m.M
	if aU == 0 {
		aE = aA
		aF = eV
		goto h
	}
	eW = 0
	eX = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[65])))
	ks = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[97])))
	kt = m.Env.PyDict_SetItem(m, kr, ks, aU)
	a = m.M
	if kt < eW {
		O = aA
		P = eV
		Q = eW
		R = aU
		goto f
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eY {
		goto ab
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eZ
	if eZ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
ab:
	e0 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < e0 {
		goto ac
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = e1
	if e1 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ac:
	e2 = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ku
	n = 1
	kv = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[99])))
	aB = Fn3390(m, kv, b+64, n)
	a = m.M
	if aB == 0 {
		c = b
		d = n
		e = 20
		goto a
	}
	e3 = 20
	kw = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[98])))
	aV = Fn3391(m, aB, e4)
	a = m.M
	if aV == 0 {
		aE = aB
		aF = e3
		goto h
	}
	e5 = 0
	kx = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[65])))
	kz = m.Env.PyDict_SetItem(m, ky, e4, aV)
	a = m.M
	if kz < e5 {
		O = aB
		P = e3
		Q = e5
		R = aV
		goto f
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < e6 {
		goto ad
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = e7
	if e7 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
ad:
	e8 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < e8 {
		goto ae
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = e9
	if e9 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ae:
	fa = 22
	kA = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[89])))
	a8 = Fn3392(m, kB)
	a = m.M
	if a8 == 0 {
		c = b
		d = n
		e = fa
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	kC = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kD
	aW = Fn3393(m, a8, b+68, -2147483647)
	a = m.M
	fb = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fb {
		goto af
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fc
	if fc != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
af:
	if aW == 0 {
		c = b
		d = n
		e = fa
		goto a
	}
	cp = 0
	fd = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[65])))
	kF = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[100])))
	kG = m.Env.PyDict_SetItem(m, kE, kF, aW)
	a = m.M
	if !(cp <= kG) {
		J = aW
		K = 22
		L = cp
		goto e
	}
	fe = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fe {
		goto ag
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ff
	if ff != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
ag:
	kH = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[78])))
	U = Fn3392(m, kI)
	a = m.M
	if U == 0 {
		c = b
		d = n
		e = 26
		goto a
	}
	kJ = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[101])))
	kK = *(*int32)(unsafe.Add(a, uint32(U)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(kK)+72))
	if fh == 0 {
		goto bq
	}
	kL = m.T0[fh].(func(*base.Module, int32, int32) int32)(m, U, fg)
	a = m.M
	r = kL
br:
	if r != 0 {
		goto bs
	}
	J = U
	K = 26
	L = cp
	goto e
bq:
	kM = m.Env.PyObject_GetAttr(m, U, fg)
	a = m.M
	r = kM
	goto br
bs:
	fi = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fi {
		goto ah
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fj
	if fj != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ah:
	kN = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[77])))
	V = Fn3392(m, kO)
	a = m.M
	if V == 0 {
		f = 27
		g = 0
		h = r
		goto b
	}
	kP = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[102])))
	kQ = *(*int32)(unsafe.Add(a, uint32(V)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(kQ)+72))
	if fl == 0 {
		goto bt
	}
	kR = m.T0[fl].(func(*base.Module, int32, int32) int32)(m, V, fk)
	a = m.M
	N = kR
bu:
	if N != 0 {
		goto bv
	}
	fm = 0
	S = V
	ar = 27
	as = fm
	at = fm
	au = r
	goto i
bt:
	kS = m.Env.PyObject_GetAttr(m, V, fk)
	a = m.M
	N = kS
	goto bu
bv:
	fn = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fn {
		goto ai
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fo
	if fo != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ai:
	kT = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[77])))
	W = Fn3392(m, kU)
	a = m.M
	if W == 0 {
		i = 28
		j = 0
		k = N
		l = r
		goto c
	}
	kV = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[91])))
	kW = *(*int32)(unsafe.Add(a, uint32(W)+4))
	fq = *(*int32)(unsafe.Add(a, uint32(kW)+72))
	if fq == 0 {
		goto bw
	}
	kX = m.T0[fq].(func(*base.Module, int32, int32) int32)(m, W, fp)
	a = m.M
	aC = kX
bx:
	if aC != 0 {
		goto by
	}
	S = W
	ar = 28
	as = 0
	at = N
	au = r
	goto i
bw:
	kY = m.Env.PyObject_GetAttr(m, W, fp)
	a = m.M
	aC = kY
	goto bx
by:
	fr = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fr {
		goto aj
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fs
	if fs != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	aX = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if aX == 0 {
		i = 26
		j = aC
		k = N
		l = r
		goto c
	}
	ft = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ft {
		goto ak
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fu
	if fu != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ak:
	fv = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fv {
		goto al
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fw
	if fw != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
al:
	fx = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fx {
		goto am
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fy
	if fy != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
am:
	fz = 0
	fA = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[65])))
	k0 = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[103])))
	k1 = m.Env.PyDict_SetItem(m, kZ, k0, aX)
	a = m.M
	if !(fz <= k1) {
		J = aX
		K = 25
		L = fz
		goto e
	}
	fB = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fB {
		goto an
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fC
	if fC != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
an:
	k2 = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[97])))
	X = Fn3392(m, k3)
	a = m.M
	if X == 0 {
		c = b
		d = n
		e = 31
		goto a
	}
	k4 = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[104])))
	k5 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	fE = *(*int32)(unsafe.Add(a, uint32(k5)+72))
	if fE == 0 {
		goto bz
	}
	k6 = m.T0[fE].(func(*base.Module, int32, int32) int32)(m, X, fD)
	a = m.M
	aY = k6
bA:
	if aY != 0 {
		goto bB
	}
	fF = 0
	i = 31
	j = fF
	k = X
	l = fF
	goto c
bz:
	k7 = m.Env.PyObject_GetAttr(m, X, fD)
	a = m.M
	aY = k7
	goto bA
bB:
	fG = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fG {
		goto ao
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fH
	if fH != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	k8 = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k9
	Y = Fn3393(m, aY, b+68, -2147483647)
	a = m.M
	fI = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fI {
		goto ap
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fJ
	if fJ != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
ap:
	if Y == 0 {
		c = b
		d = n
		e = 31
		goto a
	}
	fK = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+56))
	if fL == 0 {
		goto bC
	}
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+4))
	if fM != 0 {
		goto bD
	}
bC:
	la = *(*int32)(unsafe.Add(a, uint32(fK)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = la
	lb = m.G1
	lc = m.G16
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	le = m.Env.PyErr_Format(m, ld, lb+71830, b)
	a = m.M
	cX = Y
	goto l
bD:
	lf = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[106])))
	aZ = m.T0[fM].(func(*base.Module, int32, int32) int32)(m, Y, lg)
	a = m.M
	if aZ == 0 {
		cX = Y
		goto l
	}
	fN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fN {
		goto aq
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fO
	if fO != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aq:
	fP = 31
	s = Fn3394(m, aZ)
	a = m.M
	if s == 0 {
		f = fP
		g = 0
		h = aZ
		goto b
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fQ {
		goto ar
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fR
	if fR != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
ar:
	lh = *(*int32)(unsafe.Add(a, uint32(s)+4))
	li = m.G13
	if lh != li {
		goto bE
	}
	fS = *(*int32)(unsafe.Add(a, uint32(s)))
	if fS <= 1073741823 {
		goto bF
	}
	Z = s
m:
	cr = 0
	fW = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[65])))
	ll = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[107])))
	lm = m.Env.PyDict_SetItem(m, lk, ll, Z)
	a = m.M
	if lm < cr {
		f = fP
		g = cr
		h = Z
		goto b
	}
	fX = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fX {
		goto as
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fY
	if fY != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
as:
	o = m.Env.PyDict_New(m)
	a = m.M
	if o != 0 {
		goto bG
	}
	c = b
	d = n
	e = 35
	goto a
at:
	if 1073741823 < cq {
		Z = bS
		goto m
	}
	fV = cq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fV
	if fV != 0 {
		Z = bS
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	Z = bS
	goto m
bE:
	fU = m.Env.PySequence_Tuple(m, s)
	a = m.M
	if fU == 0 {
		cX = s
		goto l
	}
	lj = *(*int32)(unsafe.Add(a, uint32(s)))
	cq = lj
	bS = fU
	goto at
bF:
	fT = fS + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = fT
	cq = fT
	bS = s
	goto at
bG:
	ln = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[83])))
	a0 = Fn3392(m, lo)
	a = m.M
	if a0 == 0 {
		f = 35
		g = cr
		h = o
		goto b
	}
	fZ = 0
	lp = m.G11
	lq = m.Env.PyDict_SetItem(m, o, a0, lp)
	a = m.M
	if !(fZ <= lq) {
		S = a0
		ar = 35
		as = fZ
		at = 0
		au = o
		goto i
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < f0 {
		goto au
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = f1
	if f1 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
au:
	f2 = 0
	bT = 35
	f3 = m.G11
	lr = m.Env.PyDict_SetItem(m, o, f3, f3)
	a = m.M
	if lr < f2 {
		f = bT
		g = f2
		h = o
		goto b
	}
	f4 = 0
	f5 = m.G13
	ls = m.Env.PyDict_SetItem(m, o, f5, f5)
	a = m.M
	if ls < f4 {
		f = bT
		g = f4
		h = o
		goto b
	}
	f6 = 0
	f7 = m.G44
	lt = m.Env.PyDict_SetItem(m, o, f7, f7)
	a = m.M
	if lt < f6 {
		f = bT
		g = f6
		h = o
		goto b
	}
	cs = 0
	f8 = m.G45
	lu = m.Env.PyDict_SetItem(m, o, f8, f8)
	a = m.M
	if lu < cs {
		f = bT
		g = cs
		h = o
		goto b
	}
	lv = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[80])))
	aD = Fn3392(m, lw)
	a = m.M
	if aD == 0 {
		f = 40
		g = cs
		h = o
		goto b
	}
	lx = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[80])))
	a1 = Fn3392(m, ly)
	a = m.M
	if a1 == 0 {
		f9 = 0
		S = aD
		ar = 40
		as = f9
		at = f9
		au = o
		goto i
	}
	ga = 0
	lz = m.Env.PyDict_SetItem(m, o, aD, a1)
	a = m.M
	if !(ga <= lz) {
		S = aD
		ar = 35
		as = a1
		at = ga
		au = o
		goto i
	}
	gb = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gb {
		goto av
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = gc
	if gc != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
av:
	gd = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gd {
		goto aw
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = ge
	if ge != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aw:
	gf = 0
	gg = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[65])))
	lB = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[108])))
	lC = m.Env.PyDict_SetItem(m, lA, lB, o)
	a = m.M
	if !(gf <= lC) {
		f = 34
		g = gf
		h = o
		goto b
	}
	gh = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gh {
		goto ax
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gi
	if gi != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ax:
	lD = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[108])))
	aa = Fn3392(m, lE)
	a = m.M
	if aa == 0 {
		c = b
		d = n
		e = 43
		goto a
	}
	lF = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[109])))
	lG = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(lG)+72))
	if gk == 0 {
		goto bH
	}
	lH = m.T0[gk].(func(*base.Module, int32, int32) int32)(m, aa, gj)
	a = m.M
	a2 = lH
bI:
	if a2 != 0 {
		goto bJ
	}
	J = aa
	K = 43
	L = 0
	goto e
bH:
	lI = m.Env.PyObject_GetAttr(m, aa, gj)
	a = m.M
	a2 = lI
	goto bI
bJ:
	gl = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gl {
		goto ay
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gm
	if gm != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ay:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	t = Fn3393(m, a2, b+68, -2147483648)
	a = m.M
	gn = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gn {
		goto az
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = gp
	if gp != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
az:
	if t == 0 {
		c = b
		d = n
		e = 43
		goto a
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	lK = m.G13
	if lJ != lK {
		goto bK
	}
	gq = *(*int32)(unsafe.Add(a, uint32(t)))
	if gq <= 1073741823 {
		goto bL
	}
	ab = t
n:
	gu = 0
	gv = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[65])))
	lN = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[110])))
	lO = m.Env.PyDict_SetItem(m, lM, lN, ab)
	a = m.M
	if gu <= lO {
		goto bM
	}
	i = 43
	j = 0
	k = ab
	l = gu
	goto c
aA:
	if 1073741823 < ct {
		ab = bU
		goto n
	}
	gt = ct + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gt
	if gt != 0 {
		ab = bU
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	ab = bU
	goto n
bK:
	gs = m.Env.PySequence_Tuple(m, t)
	a = m.M
	if gs != 0 {
		goto bN
	}
	f = 43
	g = 0
	h = t
	goto b
bL:
	gr = gq + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = gr
	ct = gr
	bU = t
	goto aA
bN:
	lL = *(*int32)(unsafe.Add(a, uint32(t)))
	ct = lL
	bU = gs
	goto aA
bM:
	gw = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gw {
		goto aB
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gx
	if gx != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aB:
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		c = b
		d = n
		e = 47
		goto a
	}
	gy = 0
	bV = 47
	gz = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[111])))
	lQ = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[112])))
	lR = m.Env.PyDict_SetItem(m, q, lP, lQ)
	a = m.M
	if !(gy <= lR) {
		i = bV
		j = 0
		k = q
		l = gy
		goto c
	}
	gA = 0
	gB = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[113])))
	lT = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[114])))
	lU = m.Env.PyDict_SetItem(m, q, lS, lT)
	a = m.M
	if !(gA <= lU) {
		i = bV
		j = 0
		k = q
		l = gA
		goto c
	}
	cu = 0
	gC = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[115])))
	lW = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[116])))
	lX = m.Env.PyDict_SetItem(m, q, lV, lW)
	a = m.M
	if !(cu <= lX) {
		i = bV
		j = cu
		k = q
		l = 0
		goto c
	}
	a9 = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[117])))
	lZ = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[118])))
	l1 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[65])))
	l2 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[119])))
	ac = Fn3395(m, a9+753120, lY, lZ, l1, l2)
	a = m.M
	if ac == 0 {
		i = bV
		j = cu
		k = q
		l = 0
		goto c
	}
	l3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+76)) = q
	ba = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ba {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ba + 1
	if ba == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ba
	if ba != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	gD = 0
	gE = m.G1
	l4 = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[65])))
	l5 = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[117])))
	l6 = m.Env.PyDict_SetItem(m, l4, l5, ac)
	a = m.M
	if !(gD <= l6) {
		f = 47
		g = gD
		h = ac
		goto b
	}
	gF = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gF {
		goto aC
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gG
	if gG != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aC:
	u = m.Env.PyDict_New(m)
	a = m.M
	if u == 0 {
		c = b
		d = n
		e = 58
		goto a
	}
	gH = 0
	cv = 58
	gI = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[120])))
	l8 = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[121])))
	l9 = m.Env.PyDict_SetItem(m, u, l7, l8)
	a = m.M
	if l9 < gH {
		f = cv
		g = gH
		h = u
		goto b
	}
	cw = 0
	gJ = m.G1
	ma = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[115])))
	mb = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[122])))
	mc = m.Env.PyDict_SetItem(m, u, ma, mb)
	a = m.M
	if mc < cw {
		f = cv
		g = cw
		h = u
		goto b
	}
	bb = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[123])))
	me = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[118])))
	mf = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[65])))
	mg = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[124])))
	ad = Fn3395(m, bb+753136, md, me, mf, mg)
	a = m.M
	if ad == 0 {
		f = cv
		g = cw
		h = u
		goto b
	}
	mh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+76)) = u
	bc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bc {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bc + 1
	if bc == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bc
	if bc != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
p:
	gK = 0
	gL = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[65])))
	mj = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[123])))
	mk = m.Env.PyDict_SetItem(m, mi, mj, ad)
	a = m.M
	if !(gK <= mk) {
		i = 58
		j = 0
		k = ad
		l = gK
		goto c
	}
	gM = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gM {
		goto aD
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gN
	if gN != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aD:
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == 0 {
		c = b
		d = n
		e = 64
		goto a
	}
	gO = 0
	cx = 64
	gP = m.G1
	ml = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[120])))
	mm = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[121])))
	mn = m.Env.PyDict_SetItem(m, v, ml, mm)
	a = m.M
	if !(gO <= mn) {
		i = cx
		j = 0
		k = v
		l = gO
		goto c
	}
	cy = 0
	gQ = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[115])))
	mp = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[122])))
	mq = m.Env.PyDict_SetItem(m, v, mo, mp)
	a = m.M
	if !(cy <= mq) {
		i = cx
		j = cy
		k = v
		l = 0
		goto c
	}
	bd = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[125])))
	ms = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[118])))
	mt = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[65])))
	mu = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[126])))
	ae = Fn3395(m, bd+753152, mr, ms, mt, mu)
	a = m.M
	if ae == 0 {
		i = cx
		j = cy
		k = v
		l = 0
		goto c
	}
	mv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+76)) = v
	be = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < be {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = be + 1
	if be == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = be
	if be != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	gR = 0
	gS = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[65])))
	mx = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[125])))
	my = m.Env.PyDict_SetItem(m, mw, mx, ae)
	a = m.M
	if !(gR <= my) {
		f = 64
		g = gR
		h = ae
		goto b
	}
	gT = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gT {
		goto aE
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gU
	if gU != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aE:
	w = m.Env.PyDict_New(m)
	a = m.M
	if w == 0 {
		c = b
		d = n
		e = 80
		goto a
	}
	gV = 0
	cz = 80
	gW = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[127])))
	mA = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[112])))
	mB = m.Env.PyDict_SetItem(m, w, mz, mA)
	a = m.M
	if mB < gV {
		f = cz
		g = gV
		h = w
		goto b
	}
	cA = 0
	gX = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[115])))
	mD = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[122])))
	mE = m.Env.PyDict_SetItem(m, w, mC, mD)
	a = m.M
	if mE < cA {
		f = cz
		g = cA
		h = w
		goto b
	}
	bf = m.G1
	mF = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[128])))
	mG = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[118])))
	mH = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[65])))
	mI = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[129])))
	af = Fn3395(m, bf+753168, mF, mG, mH, mI)
	a = m.M
	if af == 0 {
		f = cz
		g = cA
		h = w
		goto b
	}
	mJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+76)) = w
	bg = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bg {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bg + 1
	if bg == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bg
	if bg != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	gY = 0
	gZ = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[65])))
	mL = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[128])))
	mM = m.Env.PyDict_SetItem(m, mK, mL, af)
	a = m.M
	if !(gY <= mM) {
		i = 80
		j = 0
		k = af
		l = gY
		goto c
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < g0 {
		goto aF
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = g1
	if g1 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aF:
	x = m.Env.PyDict_New(m)
	a = m.M
	if x == 0 {
		c = b
		d = n
		e = 84
		goto a
	}
	g2 = 0
	cB = 84
	g3 = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[120])))
	mO = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[121])))
	mP = m.Env.PyDict_SetItem(m, x, mN, mO)
	a = m.M
	if !(g2 <= mP) {
		i = cB
		j = 0
		k = x
		l = g2
		goto c
	}
	cC = 0
	g4 = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[115])))
	mR = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[122])))
	mS = m.Env.PyDict_SetItem(m, x, mQ, mR)
	a = m.M
	if !(cC <= mS) {
		i = cB
		j = cC
		k = x
		l = 0
		goto c
	}
	bh = m.G1
	mT = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[130])))
	mU = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[118])))
	mV = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[65])))
	mW = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[131])))
	ag = Fn3395(m, bh+753184, mT, mU, mV, mW)
	a = m.M
	if ag == 0 {
		i = cB
		j = cC
		k = x
		l = 0
		goto c
	}
	mX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+76)) = x
	bi = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bi {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bi + 1
	if bi == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bi
	if bi != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
s:
	g5 = 0
	g6 = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[65])))
	mZ = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[130])))
	m0 = m.Env.PyDict_SetItem(m, mY, mZ, ag)
	a = m.M
	if !(g5 <= m0) {
		f = 84
		g = g5
		h = ag
		goto b
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < g7 {
		goto aG
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = g8
	if g8 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aG:
	y = m.Env.PyDict_New(m)
	a = m.M
	if y == 0 {
		c = b
		d = n
		e = 92
		goto a
	}
	g9 = 0
	cD = 92
	ha = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[120])))
	m2 = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[121])))
	m3 = m.Env.PyDict_SetItem(m, y, m1, m2)
	a = m.M
	if m3 < g9 {
		f = cD
		g = g9
		h = y
		goto b
	}
	cE = 0
	hb = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[115])))
	m5 = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[122])))
	m6 = m.Env.PyDict_SetItem(m, y, m4, m5)
	a = m.M
	if m6 < cE {
		f = cD
		g = cE
		h = y
		goto b
	}
	bj = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[132])))
	m8 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[118])))
	m9 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[65])))
	na = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[133])))
	ah = Fn3395(m, bj+753200, m7, m8, m9, na)
	a = m.M
	if ah == 0 {
		f = cD
		g = cE
		h = y
		goto b
	}
	nb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+76)) = y
	bk = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bk {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bk + 1
	if bk == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bk
	if bk != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
t:
	hc = 0
	hd = m.G1
	nc = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[65])))
	nd = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[132])))
	ne = m.Env.PyDict_SetItem(m, nc, nd, ah)
	a = m.M
	if !(hc <= ne) {
		i = 92
		j = 0
		k = ah
		l = hc
		goto c
	}
	he = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < he {
		goto aH
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = hf
	if hf != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aH:
	z = m.Env.PyDict_New(m)
	a = m.M
	if z == 0 {
		c = b
		d = n
		e = 108
		goto a
	}
	hg = 0
	cF = 108
	hh = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[120])))
	ng = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[112])))
	nh = m.Env.PyDict_SetItem(m, z, nf, ng)
	a = m.M
	if !(hg <= nh) {
		i = cF
		j = 0
		k = z
		l = hg
		goto c
	}
	cG = 0
	hi = m.G1
	ni = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[115])))
	nj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[122])))
	nk = m.Env.PyDict_SetItem(m, z, ni, nj)
	a = m.M
	if !(cG <= nk) {
		i = cF
		j = cG
		k = z
		l = 0
		goto c
	}
	bl = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[134])))
	nm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[118])))
	nn = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[65])))
	no = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[135])))
	ai = Fn3395(m, bl+753216, nl, nm, nn, no)
	a = m.M
	if ai == 0 {
		i = cF
		j = cG
		k = z
		l = 0
		goto c
	}
	np = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+76)) = z
	bm = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bm {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bm + 1
	if bm == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bm
	if bm != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
u:
	hj = 0
	hk = m.G1
	nq = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[65])))
	nr = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[134])))
	ns = m.Env.PyDict_SetItem(m, nq, nr, ai)
	a = m.M
	if !(hj <= ns) {
		f = 108
		g = hj
		h = ai
		goto b
	}
	hl = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hl {
		goto aI
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hm
	if hm != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aI:
	A = m.Env.PyDict_New(m)
	a = m.M
	if A == 0 {
		c = b
		d = n
		e = 113
		goto a
	}
	hn = 0
	cH = 113
	ho = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[120])))
	nu = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[121])))
	nv = m.Env.PyDict_SetItem(m, A, nt, nu)
	a = m.M
	if nv < hn {
		f = cH
		g = hn
		h = A
		goto b
	}
	cI = 0
	hp = m.G1
	nw = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[115])))
	nx = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[122])))
	ny = m.Env.PyDict_SetItem(m, A, nw, nx)
	a = m.M
	if ny < cI {
		f = cH
		g = cI
		h = A
		goto b
	}
	bn = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[136])))
	nA = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[118])))
	nB = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[65])))
	nC = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[137])))
	aj = Fn3395(m, bn+753232, nz, nA, nB, nC)
	a = m.M
	if aj == 0 {
		f = cH
		g = cI
		h = A
		goto b
	}
	nD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+76)) = A
	bo = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bo {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bo + 1
	if bo == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bo
	if bo != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
v:
	hq = 0
	hr = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[65])))
	nF = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[136])))
	nG = m.Env.PyDict_SetItem(m, nE, nF, aj)
	a = m.M
	if !(hq <= nG) {
		i = 113
		j = 0
		k = aj
		l = hq
		goto c
	}
	hs = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hs {
		goto aJ
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ht
	if ht != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aJ:
	B = m.Env.PyDict_New(m)
	a = m.M
	if B == 0 {
		c = b
		d = n
		e = 134
		goto a
	}
	hu = 0
	cJ = 134
	hv = m.G1
	nH = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[120])))
	nI = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[112])))
	nJ = m.Env.PyDict_SetItem(m, B, nH, nI)
	a = m.M
	if !(hu <= nJ) {
		i = cJ
		j = 0
		k = B
		l = hu
		goto c
	}
	cK = 0
	hw = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[115])))
	nL = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[122])))
	nM = m.Env.PyDict_SetItem(m, B, nK, nL)
	a = m.M
	if !(cK <= nM) {
		i = cJ
		j = cK
		k = B
		l = 0
		goto c
	}
	bp = m.G1
	nN = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[138])))
	nO = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[118])))
	nP = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[65])))
	nQ = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[139])))
	ak = Fn3395(m, bp+753248, nN, nO, nP, nQ)
	a = m.M
	if ak == 0 {
		i = cJ
		j = cK
		k = B
		l = 0
		goto c
	}
	nR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+76)) = B
	bq = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bq {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bq + 1
	if bq == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bq
	if bq != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
w:
	hx = 0
	hy = m.G1
	nS = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[65])))
	nT = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[138])))
	nU = m.Env.PyDict_SetItem(m, nS, nT, ak)
	a = m.M
	if !(hx <= nU) {
		f = 134
		g = hx
		h = ak
		goto b
	}
	hz = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hz {
		goto aK
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hA
	if hA != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aK:
	C = m.Env.PyDict_New(m)
	a = m.M
	if C == 0 {
		c = b
		d = n
		e = 145
		goto a
	}
	hB = 0
	cL = 145
	hC = m.G1
	nV = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[120])))
	nW = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[112])))
	nX = m.Env.PyDict_SetItem(m, C, nV, nW)
	a = m.M
	if nX < hB {
		f = cL
		g = hB
		h = C
		goto b
	}
	cM = 0
	hD = m.G1
	nY = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[115])))
	nZ = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[122])))
	n0 = m.Env.PyDict_SetItem(m, C, nY, nZ)
	a = m.M
	if n0 < cM {
		f = cL
		g = cM
		h = C
		goto b
	}
	br = m.G1
	n1 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[140])))
	n2 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[118])))
	n3 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[65])))
	n4 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[141])))
	al = Fn3395(m, br+753264, n1, n2, n3, n4)
	a = m.M
	if al == 0 {
		f = cL
		g = cM
		h = C
		goto b
	}
	n5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+76)) = C
	bs = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bs {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bs + 1
	if bs == 1073741823 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bs
	if bs != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
x:
	hE = 0
	hF = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[65])))
	n7 = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[140])))
	n8 = m.Env.PyDict_SetItem(m, n6, n7, al)
	a = m.M
	if !(hE <= n8) {
		i = 145
		j = 0
		k = al
		l = hE
		goto c
	}
	hG = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < hG {
		goto aL
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = hH
	if hH != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aL:
	D = m.Env.PyDict_New(m)
	a = m.M
	if D == 0 {
		c = b
		d = n
		e = 156
		goto a
	}
	hI = 0
	cN = 156
	hJ = m.G1
	n9 = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[120])))
	oa = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[112])))
	ob = m.Env.PyDict_SetItem(m, D, n9, oa)
	a = m.M
	if !(hI <= ob) {
		i = cN
		j = 0
		k = D
		l = hI
		goto c
	}
	cO = 0
	hK = m.G1
	oc = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[115])))
	od = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[122])))
	oe = m.Env.PyDict_SetItem(m, D, oc, od)
	a = m.M
	if !(cO <= oe) {
		i = cN
		j = cO
		k = D
		l = 0
		goto c
	}
	bt = m.G1
	of = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[142])))
	og = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[118])))
	oh = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[65])))
	oi = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[143])))
	am = Fn3395(m, bt+753280, of, og, oh, oi)
	a = m.M
	if am == 0 {
		i = cN
		j = cO
		k = D
		l = 0
		goto c
	}
	oj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+76)) = D
	bu = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bu {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bu + 1
	if bu == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bu
	if bu != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
y:
	hL = 0
	hM = m.G1
	ok = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[65])))
	ol = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[142])))
	om = m.Env.PyDict_SetItem(m, ok, ol, am)
	a = m.M
	if !(hL <= om) {
		f = 156
		g = hL
		h = am
		goto b
	}
	hN = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hN {
		goto aM
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = hO
	if hO != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aM:
	E = m.Env.PyDict_New(m)
	a = m.M
	if E == 0 {
		c = b
		d = n
		e = 171
		goto a
	}
	hP = 0
	cP = 171
	hQ = m.G1
	on = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[120])))
	oo = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[112])))
	op = m.Env.PyDict_SetItem(m, E, on, oo)
	a = m.M
	if op < hP {
		f = cP
		g = hP
		h = E
		goto b
	}
	cQ = 0
	hR = m.G1
	oq = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[115])))
	or = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[122])))
	os = m.Env.PyDict_SetItem(m, E, oq, or)
	a = m.M
	if os < cQ {
		f = cP
		g = cQ
		h = E
		goto b
	}
	bv = m.G1
	ot = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[144])))
	ou = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[118])))
	ov = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[65])))
	ow = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[145])))
	an = Fn3395(m, bv+753296, ot, ou, ov, ow)
	a = m.M
	if an == 0 {
		f = cP
		g = cQ
		h = E
		goto b
	}
	ox = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+76)) = E
	bw = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bw {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bw + 1
	if bw == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bw
	if bw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
z:
	hS = 0
	hT = m.G1
	oy = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[65])))
	oz = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[144])))
	oA = m.Env.PyDict_SetItem(m, oy, oz, an)
	a = m.M
	if !(hS <= oA) {
		i = 171
		j = 0
		k = an
		l = hS
		goto c
	}
	hU = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hU {
		goto aN
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = hV
	if hV != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aN:
	F = m.Env.PyDict_New(m)
	a = m.M
	if F == 0 {
		c = b
		d = n
		e = 186
		goto a
	}
	hW = 0
	cR = 186
	hX = m.G1
	oB = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[146])))
	oC = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[112])))
	oD = m.Env.PyDict_SetItem(m, F, oB, oC)
	a = m.M
	if !(hW <= oD) {
		i = cR
		j = 0
		k = F
		l = hW
		goto c
	}
	cS = 0
	hY = m.G1
	oE = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[115])))
	oF = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[122])))
	oG = m.Env.PyDict_SetItem(m, F, oE, oF)
	a = m.M
	if !(cS <= oG) {
		i = cR
		j = cS
		k = F
		l = 0
		goto c
	}
	bx = m.G1
	oH = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[147])))
	oI = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[118])))
	oJ = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[65])))
	oK = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[148])))
	ao = Fn3395(m, bx+753312, oH, oI, oJ, oK)
	a = m.M
	if ao == 0 {
		i = cR
		j = cS
		k = F
		l = 0
		goto c
	}
	oL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+76)) = F
	by = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < by {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = by + 1
	if by == 1073741823 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = by
	if by != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
A:
	hZ = 0
	h0 = m.G1
	oM = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[65])))
	oN = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[147])))
	oO = m.Env.PyDict_SetItem(m, oM, oN, ao)
	a = m.M
	if !(hZ <= oO) {
		f = 186
		g = hZ
		h = ao
		goto b
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < h1 {
		goto aO
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = h2
	if h2 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aO:
	G = m.Env.PyDict_New(m)
	a = m.M
	if G == 0 {
		c = b
		d = n
		e = 198
		goto a
	}
	h3 = 0
	cT = 198
	h4 = m.G1
	oP = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[111])))
	oQ = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[112])))
	oR = m.Env.PyDict_SetItem(m, G, oP, oQ)
	a = m.M
	if oR < h3 {
		f = cT
		g = h3
		h = G
		goto b
	}
	cU = 0
	h5 = m.G1
	oS = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[115])))
	oT = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[122])))
	oU = m.Env.PyDict_SetItem(m, G, oS, oT)
	a = m.M
	if oU < cU {
		f = cT
		g = cU
		h = G
		goto b
	}
	bz = m.G1
	oV = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[149])))
	oW = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[118])))
	oX = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[65])))
	oY = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[150])))
	ap = Fn3395(m, bz+753328, oV, oW, oX, oY)
	a = m.M
	if ap == 0 {
		f = cT
		g = cU
		h = G
		goto b
	}
	oZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+76)) = G
	bA = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bA {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bA + 1
	if bA == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bA
	if bA != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
B:
	h6 = 0
	h7 = m.G1
	o0 = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[65])))
	o1 = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[149])))
	o2 = m.Env.PyDict_SetItem(m, o0, o1, ap)
	a = m.M
	if !(h6 <= o2) {
		i = 198
		j = 0
		k = ap
		l = h6
		goto c
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < h8 {
		goto aP
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = h9
	if h9 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aP:
	H = m.Env.PyDict_New(m)
	a = m.M
	if H == 0 {
		c = b
		d = n
		e = 210
		goto a
	}
	ia = 0
	cV = 210
	ib = m.G1
	o3 = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[120])))
	o4 = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[112])))
	o5 = m.Env.PyDict_SetItem(m, H, o3, o4)
	a = m.M
	if !(ia <= o5) {
		i = cV
		j = 0
		k = H
		l = ia
		goto c
	}
	cW = 0
	ic = m.G1
	o6 = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[115])))
	o7 = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[122])))
	o8 = m.Env.PyDict_SetItem(m, H, o6, o7)
	a = m.M
	if !(cW <= o8) {
		i = cV
		j = cW
		k = H
		l = 0
		goto c
	}
	bB = m.G1
	o9 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[151])))
	pa = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[118])))
	pb = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[65])))
	pc = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[152])))
	aq = Fn3395(m, bB+753344, o9, pa, pb, pc)
	a = m.M
	if aq == 0 {
		i = cV
		j = cW
		k = H
		l = 0
		goto c
	}
	pd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+76)) = H
	bC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bC {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bC + 1
	if bC == 1073741823 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bC
	if bC != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
C:
	id = 0
	ie = m.G1
	pe = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[65])))
	pf = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[151])))
	pg = m.Env.PyDict_SetItem(m, pe, pf, aq)
	a = m.M
	if !(id <= pg) {
		f = 210
		g = id
		h = aq
		goto b
	}
	ig = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ig {
		goto aQ
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ih
	if ih != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aQ:
	a3 = m.Env.PyDict_New(m)
	a = m.M
	if a3 == 0 {
		goto d
	}
	ii = 0
	ij = m.G1
	ph = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[65])))
	pi = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[153])))
	pj = m.Env.PyDict_SetItem(m, ph, pi, a3)
	a = m.M
	if !(ii <= pj) {
		f = 1
		g = ii
		h = a3
		goto b
	}
	ik = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ik {
		T = b
		goto g
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = il
	if il != 0 {
		T = b
		goto g
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	T = b
	goto g
aV:
	pr = m.Env.PyErr_Occurred(m)
	a = m.M
	if pr != 0 {
		T = c
		goto g
	}
	ps = m.G1
	pt = m.G3
	pu = *(*int32)(unsafe.Add(a, uint32(pt)))
	m.Env.PyErr_SetString(m, pu, ps+77735)
	a = m.M
	T = c
	goto g
aX:
	iC = 0
	goto aY
}
func Fn6930(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ch, iP, b, iQ, N, bq, br, ci, bs, iR, iS, iT, iU, bt, cj, iV int32
	var iW, ck, iX, iY, iZ, i0, cl, i1, i2, i3, bu, cm, i4, i5, cn, i6 int32
	var i7, i8, i9, co, ja, jb, jc, jd, cp, je, jf, jg, jh, cq, ji, jj int32
	var jk, jl, cr, jm, jn, jo, jp, cs, jq, jr, js, bv, ct, jt, ju, cu int32
	var jv, jw, jx, jy, cv, jz, jA, jB, jC, cw, jD, jE, jF, jG, cx, jH int32
	var jI, jJ, jK, cy, jL, jM, jN, bw, cz, cA, a0, cB, bx, cC, jO, cD int32
	var jP, cE, by, cF, jQ, cG, jR, cH, bz, jS, a1, jT, jU, jV, a2, cI int32
	var jW, jX, bA, cJ, jY, jZ, cK, j0, j1, j2, j3, cL, j4, j5, j6, bB int32
	var cM, j7, j8, cN, j9, ka, kb, kc, cO, kd, ke, kf, kg, cP, kh, ki int32
	var kj, kk, cQ, kl, km, kn, ko, cR, kp, kq, kr, ks, cS, kt, ku, kv int32
	var bC, cT, kw, kx, cU, ky, kz, kA, kB, cV, kC, kD, kE, kF, cW, kG int32
	var kH, kI, kJ, cX, kK, kL, kM, kN, cY, kO, kP, kQ, bD, cZ, c0, a3 int32
	var c1, bE, c2, kR, c3, kS, c4, bF, c5, kT, c6, kU, c7, O, ax, a4 int32
	var c8, c9, da, db, P, dc, dd, de, df, kV, kW, kX, v, w, dg, x int32
	var y, f, c, kY, bG, kZ, ay, dh, a5, k0, k1, k2, bH, a6, di, dj int32
	var dk, dl, dm, k3, k4, k5, dn, z, k6, k7, bI, bJ, do, dp, dq, dr int32
	var ai, az, ds, dt, du, a7, dv, dw, dx, dy, dz, dA, k8, k9, dB, la int32
	var bK, lb, aA, dC, dD, lc, ld, le, dE, lf, bL, lg, aB, dF, dG, lh int32
	var li, lj, dH, A, lk, dI, ll, dJ, lm, ln, B, dK, dL, dM, lo, lp int32
	var bM, bN, dN, dO, dP, dQ, aj, dR, aC, dS, dT, n, dU, dV, dW, dX int32
	var lq, lr, ls, lt, dY, dZ, d0, d1, d2, lu, d3, lv, bO, lw, aD, d4 int32
	var d5, lx, ly, lz, d6, lA, bP, lB, aE, d7, d8, lC, lD, lE, d9, C int32
	var lF, ea, lG, eb, lH, lI, D, aF, ec, ed, lJ, lK, bQ, bR, ee, ef int32
	var eg, eh, aG, ei, ak, ej, ek, o, el, em, en, eo, lL, lM, lN, lO int32
	var ep, eq, er, es, et, eu, lP, bS, lQ, aH, ev, ew, lR, lS, lT, ex int32
	var ey, E, lU, lV, bT, bU, ez, eA, eB, eC, al, aI, eD, eE, eF, eG int32
	var eH, eI, eJ, eK, F, lW, lX, bV, bW, eL, eM, eN, eO, am, aJ, eP int32
	var eQ, eR, eS, eT, eU, eV, eW, G, lY, lZ, bX, bY, eX, eY, eZ, e0 int32
	var e1, an, aK, e2, e3, e4, e5, e6, e7, e8, e, l4, e9, l5, fa, l6 int32
	var l7, fb, fc, R, l8, l9, ma, fd, fe, ff, a8, bZ, mb, mc, md, fg int32
	var fh, me, mf, g, fi, fj, fk, fl, mg, fm, mh, b0, mi, aL, fn, fo int32
	var mj, mk, ml, fp, p, fq, mm, b1, mn, aM, fr, fs, mo, mp, mq, ft int32
	var S, mr, ms, b2, b3, fu, fv, fw, fx, fy, ao, T, fz, mt, U, fA int32
	var b4, fB, fC, fD, fE, fF, fG, fH, fI, b5, fJ, fK, fL, fM, b6, mu int32
	var fN, fO, fP, V, mv, W, fQ, mw, mx, a9, fR, fS, fT, fU, fV, fW int32
	var fX, fY, fZ, f0, my, mz, mA, mB, f1, f2, mC, mD, f3, f4, mE, mF int32
	var q, f5, f6, f7, mG, mH, mI, mJ, f8, f9, ga, gb, mK, mL, mM, mN int32
	var gc, mO, mP, gd, ge, mQ, mR, r, gf, gg, gh, mS, mT, mU, mV, gi int32
	var gj, gk, gl, mW, mX, mY, mZ, gm, m0, gn, gp, X, m1, gq, m2, gr int32
	var m3, m4, gs, gt, gu, m5, gv, gw, Y, m6, gx, m7, gy, m8, m9, gz int32
	var gA, gB, na, gC, nb, gD, nc, nd, gE, ne, nf, ng, nh, gF, gG, gH int32
	var H, aN, j, ni, gI, nj, gJ, nk, nl, gK, gL, gM, nm, nn, no, np int32
	var gN, gO, gP, I, aO, h, nq, nr, ns, gQ, gR, gS, nt, ba, b7, gT int32
	var J, nu, gU, nv, gV, nw, nx, gW, gX, gY, gZ, ny, g0, nz, g1, nA int32
	var nB, g2, nC, g3, nD, g4, nE, nF, g5, nG, nH, nI, nJ, g6, g7, g8 int32
	var K, aP, k, nK, g9, nL, ha, nM, nN, hb, hc, hd, he, nO, nP, nQ int32
	var nR, hf, hg, hh, L, aQ, l, nS, hi, nT, hj, nU, nV, hk, hl, hm int32
	var hn, nW, ho, nX, hp, nY, nZ, hq, n0, hr, n1, hs, n2, n3, ht, n4 int32
	var hu, n5, hv, n6, n7, hw, n8, hx, n9, hy, oa, ob, hz, hA, oc, od int32
	var Q, oe, of, b8, b9, hB, hC, hD, hE, hF, aR, ca, hG, Z, hH, hI int32
	var og, hJ, oh, hK, oi, oj, hL, hM, hN, hO, ok, hP, ol, hQ, om, on int32
	var hR, oo, hS, op, hT, oq, or, hU, hV, hW, hX, os, hY, ot, ou, hZ int32
	var ov, h0, ow, h1, ox, oy, oz, oA, h2, aa, oB, h3, oC, h4, oD, oE int32
	var h5, h6, h7, h8, oF, h9, oG, ia, oH, oI, oJ, oK, ib, ic, id, ie int32
	var ap, aq, ar, as, bb, d, ig, cb, ih, cc, cd, ce, ii, ij, ik, il int32
	var im, in, bc, bd, be, bf, bg, bh, io, ip, aS, at, aT, aU, aV, aW int32
	var aX, aY, iq, ir, bi, bj, bk, bl, bm, bn, bo, is, it, ab, ac, ad int32
	var ae, af, ag, iu, iv, iw, ix, iy, iz, iA, iB, s, t, u, iC, iD int32
	var iE, iF, iG, au, ah, iH, cf, av, aw, iI, iJ, i, iK, aZ, cg, bp int32
	var iL, iM, iN, iO int32
	_, _ = jV, k2
	ch = 0
	iP = m.G0
	b = iP - 256
	m.G0 = b
	base.MemoryFill(m, b+160, ch, int32(84))
	iQ = m.G1
	base.MemoryCopy(m, b+64, iQ+819456, int32(88))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == ch {
		goto I
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bq < 0 {
		goto q
	}
	if bq == 0 {
		goto I
	}
	switch l2 {
	case 0:
		goto J
	case 1:
		goto a6
	default:
	}
a7:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a5 + 87280
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a5 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a5 + 107423
	k0 = m.G16
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	k2 = m.Env.PyErr_Format(m, k1, a5+106803, b)
	a = m.M
q:
	bH = 0
a8:
	a6 = *(*int32)(unsafe.Add(a, uint32(b+160+bH)))
	if a6 == 0 {
		goto r
	}
	di = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < di {
		goto r
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = dj
	if dj != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
r:
	dk = bH + 4
	if dk != 84 {
		bH = dk
		goto a8
	}
	dl = m.G1
	Fn6255(m, dl+84448, 2662, dl+2714)
	a = m.M
	iO = 0
a9:
	m.G0 = b + 256
	return iO
f:
	cg = 0
ba:
	bp = *(*int32)(unsafe.Add(a, uint32(b+160+cg)))
	if bp == 0 {
		goto s
	}
	iL = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < iL {
		goto s
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = iM
	if iM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
s:
	iN = cg + 4
	if iN != 84 {
		cg = iN
		goto ba
	}
	iO = aZ
	goto a9
b:
	iK = m.G1
	Fn6255(m, iK+84448, i, iK+2714)
	a = m.M
	aZ = 0
	goto f
t:
	i = 2918
	goto b
u:
	k6 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	k7 = m.G32
	if k6 == k7 {
		goto bb
	}
	ai = 0
	az = z
	ds = b + 68
	dt = -2147483647
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	du = 0
	a7 = Fn6235(m, az, ds, dt, du)
	a = m.M
	if ai == du {
		goto v
	}
	dv = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dv {
		goto v
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dw
	if dw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
v:
	dx = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dx {
		goto K
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dy
	if dy != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
K:
	if a7 == 0 {
		goto t
	}
	dz = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < dz {
		goto L
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = dA
	if dA != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
L:
	k8 = m.G5
	k9 = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[155])))
	if P != k8 {
		goto bd
	}
	la = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[156])))
	lb = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, dB, bK, lb)
	a = m.M
	if aA == 0 {
		goto be
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dC {
		G = aA
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = dC + 1
	G = aA
M:
	lY = *(*int32)(unsafe.Add(a, uint32(G)+4))
	lZ = m.G32
	if lY == lZ {
		goto bf
	}
	e1 = -2147483647
	an = 0
	aK = G
	e2 = b + 68
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = an
	e3 = 0
	e4 = Fn6235(m, aK, e2, e1, e3)
	a = m.M
	if an == e3 {
		goto w
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < e5 {
		goto w
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = e6
	if e6 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
w:
	e7 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < e7 {
		goto N
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = e8
	if e8 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
N:
	if e4 != 0 {
		e = e4
		goto k
	}
	i = 2922
	goto b
bh:
	dm = m.Env.PyErr_Occurred(m)
	a = m.M
	if dm == 0 {
		goto bi
	}
	k3 = m.G20
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	k5 = m.Env.PyErr_GivenExceptionMatches(m, dm, k4)
	a = m.M
	if k5 == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bi:
	dn = Fn6258(m, bG)
	a = m.M
	if dn == 0 {
		goto t
	}
	z = dn
	goto u
l:
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	da = *(*int32)(unsafe.Add(a, uint32(b)+224))
	db = *(*int32)(unsafe.Add(a, uint32(b)+220))
	P = *(*int32)(unsafe.Add(a, uint32(b)+216))
	dc = *(*int32)(unsafe.Add(a, uint32(b)+212))
	dd = *(*int32)(unsafe.Add(a, uint32(b)+208))
	de = *(*int32)(unsafe.Add(a, uint32(b)+204))
	df = *(*int32)(unsafe.Add(a, uint32(b)+200))
	kV = *(*int32)(unsafe.Add(a, uint32(b)+196))
	kW = *(*int32)(unsafe.Add(a, uint32(b)+192))
	kX = *(*int32)(unsafe.Add(a, uint32(b)+188))
	v = *(*int32)(unsafe.Add(a, uint32(b)+184))
	w = *(*int32)(unsafe.Add(a, uint32(b)+180))
	dg = *(*int32)(unsafe.Add(a, uint32(b)+176))
	x = *(*int32)(unsafe.Add(a, uint32(b)+172))
	y = *(*int32)(unsafe.Add(a, uint32(b)+168))
	f = *(*int32)(unsafe.Add(a, uint32(b)+164))
	c = *(*int32)(unsafe.Add(a, uint32(b)+160))
	kY = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[155])))
	bG = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[157])))
	kZ = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, kY, bG, kZ)
	a = m.M
	if ay == 0 {
		goto bh
	}
	dh = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dh {
		z = ay
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = dh + 1
	z = ay
	goto u
I:
	if l2 != 1 {
		goto a7
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cI = *(*int32)(unsafe.Add(a, uint32(a2)))
	if cI < 1073741824 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a2
bk:
	jX = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[154])))
	cJ = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < cJ {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = cJ + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bA
bm:
	jY = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if jY != 0 {
		goto bn
	}
	jZ = m.G5
	cK = *(*int32)(unsafe.Add(a, uint32(jZ)))
	if 1073741823 < cK {
		goto bo
	}
	j0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(j0))) = cK + 1
bo:
	j1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = j1
bn:
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if j2 != 0 {
		goto bp
	}
	j3 = m.G5
	cL = *(*int32)(unsafe.Add(a, uint32(j3)))
	if 1073741823 < cL {
		goto bq
	}
	j4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(j4))) = cL + 1
bq:
	j5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = j5
bp:
	j6 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if j6 != 0 {
		goto br
	}
	bB = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < cM {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = cM + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bB
br:
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if j7 != 0 {
		goto bt
	}
	j8 = m.G5
	cN = *(*int32)(unsafe.Add(a, uint32(j8)))
	if 1073741823 < cN {
		goto bu
	}
	j9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(j9))) = cN + 1
bu:
	ka = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ka
bt:
	kb = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if kb != 0 {
		goto bv
	}
	kc = m.G5
	cO = *(*int32)(unsafe.Add(a, uint32(kc)))
	if 1073741823 < cO {
		goto bw
	}
	kd = m.G5
	*(*int32)(unsafe.Add(a, uint32(kd))) = cO + 1
bw:
	ke = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ke
bv:
	kf = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if kf != 0 {
		goto bx
	}
	kg = m.G5
	cP = *(*int32)(unsafe.Add(a, uint32(kg)))
	if 1073741823 < cP {
		goto by
	}
	kh = m.G5
	*(*int32)(unsafe.Add(a, uint32(kh))) = cP + 1
by:
	ki = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ki
bx:
	kj = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if kj != 0 {
		goto bz
	}
	kk = m.G26
	cQ = *(*int32)(unsafe.Add(a, uint32(kk)))
	if 1073741823 < cQ {
		goto bA
	}
	kl = m.G26
	*(*int32)(unsafe.Add(a, uint32(kl))) = cQ + 1
bA:
	km = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = km
bz:
	kn = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if kn != 0 {
		goto bB
	}
	ko = m.G5
	cR = *(*int32)(unsafe.Add(a, uint32(ko)))
	if 1073741823 < cR {
		goto bC
	}
	kp = m.G5
	*(*int32)(unsafe.Add(a, uint32(kp))) = cR + 1
bC:
	kq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = kq
bB:
	kr = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if kr != 0 {
		goto bD
	}
	ks = m.G5
	cS = *(*int32)(unsafe.Add(a, uint32(ks)))
	if 1073741823 < cS {
		goto bE
	}
	kt = m.G5
	*(*int32)(unsafe.Add(a, uint32(kt))) = cS + 1
bE:
	ku = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ku
bD:
	kv = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if kv != 0 {
		goto bF
	}
	bC = *(*int32)(unsafe.Add(a, uint32(N)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < cT {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = cT + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bC
bF:
	kw = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if kw != 0 {
		goto bH
	}
	kx = m.G5
	cU = *(*int32)(unsafe.Add(a, uint32(kx)))
	if 1073741823 < cU {
		goto bI
	}
	ky = m.G5
	*(*int32)(unsafe.Add(a, uint32(ky))) = cU + 1
bI:
	kz = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = kz
bH:
	kA = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if kA != 0 {
		goto bJ
	}
	kB = m.G5
	cV = *(*int32)(unsafe.Add(a, uint32(kB)))
	if 1073741823 < cV {
		goto bK
	}
	kC = m.G5
	*(*int32)(unsafe.Add(a, uint32(kC))) = cV + 1
bK:
	kD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = kD
bJ:
	kE = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if kE != 0 {
		goto bL
	}
	kF = m.G5
	cW = *(*int32)(unsafe.Add(a, uint32(kF)))
	if 1073741823 < cW {
		goto bM
	}
	kG = m.G5
	*(*int32)(unsafe.Add(a, uint32(kG))) = cW + 1
bM:
	kH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = kH
bL:
	kI = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if kI != 0 {
		goto bN
	}
	kJ = m.G5
	cX = *(*int32)(unsafe.Add(a, uint32(kJ)))
	if 1073741823 < cX {
		goto bO
	}
	kK = m.G5
	*(*int32)(unsafe.Add(a, uint32(kK))) = cX + 1
bO:
	kL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = kL
bN:
	kM = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if kM != 0 {
		goto bP
	}
	kN = m.G26
	cY = *(*int32)(unsafe.Add(a, uint32(kN)))
	if 1073741823 < cY {
		goto bQ
	}
	kO = m.G26
	*(*int32)(unsafe.Add(a, uint32(kO))) = cY + 1
bQ:
	kP = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = kP
bP:
	kQ = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if kQ != 0 {
		goto bR
	}
	bD = *(*int32)(unsafe.Add(a, uint32(N)+16))
	cZ = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cZ {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = cZ + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bD
bR:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if c0 != 0 {
		bE = c0
		goto bT
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(N)+20))
	c1 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < c1 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = c1 + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = a3
	bE = a3
bT:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if c2 != 0 {
		bF = c2
		goto bV
	}
	kR = m.G5
	c3 = *(*int32)(unsafe.Add(a, uint32(kR)))
	if 1073741823 < c3 {
		goto bW
	}
	kS = m.G5
	*(*int32)(unsafe.Add(a, uint32(kS))) = c3 + 1
bW:
	c4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = c4
	bF = c4
bV:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if c5 != 0 {
		O = bF
		ax = bE
		a4 = c5
		goto l
	}
	kT = m.G5
	c6 = *(*int32)(unsafe.Add(a, uint32(kT)))
	if 1073741823 < c6 {
		goto bX
	}
	kU = m.G5
	*(*int32)(unsafe.Add(a, uint32(kU))) = c6 + 1
bX:
	c7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = c7
	O = bF
	ax = bE
	a4 = c7
	goto l
J:
	bs = 0
	iR = m.G1
	iS = Fn6687(m, l3, l1+l2<<2, b+64, bs, b+160, l2, bq, iR+87280, bs)
	a = m.M
	if iS < bs {
		goto q
	}
	iT = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if iT != 0 {
		goto bY
	}
	iU = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[154])))
	cj = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cj {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = cj + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bt
bY:
	iV = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if iV != 0 {
		goto b0
	}
	iW = m.G5
	ck = *(*int32)(unsafe.Add(a, uint32(iW)))
	if 1073741823 < ck {
		goto b1
	}
	iX = m.G5
	*(*int32)(unsafe.Add(a, uint32(iX))) = ck + 1
b1:
	iY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = iY
b0:
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if iZ != 0 {
		goto b2
	}
	i0 = m.G5
	cl = *(*int32)(unsafe.Add(a, uint32(i0)))
	if 1073741823 < cl {
		goto b3
	}
	i1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(i1))) = cl + 1
b3:
	i2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = i2
b2:
	i3 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if i3 != 0 {
		goto b4
	}
	bu = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cm {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cm + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bu
b4:
	i4 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if i4 != 0 {
		goto b6
	}
	i5 = m.G5
	cn = *(*int32)(unsafe.Add(a, uint32(i5)))
	if 1073741823 < cn {
		goto b7
	}
	i6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(i6))) = cn + 1
b7:
	i7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = i7
b6:
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if i8 != 0 {
		goto b8
	}
	i9 = m.G5
	co = *(*int32)(unsafe.Add(a, uint32(i9)))
	if 1073741823 < co {
		goto b9
	}
	ja = m.G5
	*(*int32)(unsafe.Add(a, uint32(ja))) = co + 1
b9:
	jb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = jb
b8:
	jc = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if jc != 0 {
		goto ca
	}
	jd = m.G5
	cp = *(*int32)(unsafe.Add(a, uint32(jd)))
	if 1073741823 < cp {
		goto cb
	}
	je = m.G5
	*(*int32)(unsafe.Add(a, uint32(je))) = cp + 1
cb:
	jf = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = jf
ca:
	jg = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if jg != 0 {
		goto cc
	}
	jh = m.G26
	cq = *(*int32)(unsafe.Add(a, uint32(jh)))
	if 1073741823 < cq {
		goto cd
	}
	ji = m.G26
	*(*int32)(unsafe.Add(a, uint32(ji))) = cq + 1
cd:
	jj = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = jj
cc:
	jk = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if jk != 0 {
		goto ce
	}
	jl = m.G5
	cr = *(*int32)(unsafe.Add(a, uint32(jl)))
	if 1073741823 < cr {
		goto cf
	}
	jm = m.G5
	*(*int32)(unsafe.Add(a, uint32(jm))) = cr + 1
cf:
	jn = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = jn
ce:
	jo = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if jo != 0 {
		goto cg
	}
	jp = m.G5
	cs = *(*int32)(unsafe.Add(a, uint32(jp)))
	if 1073741823 < cs {
		goto ch
	}
	jq = m.G5
	*(*int32)(unsafe.Add(a, uint32(jq))) = cs + 1
ch:
	jr = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = jr
cg:
	js = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if js != 0 {
		goto ci
	}
	bv = *(*int32)(unsafe.Add(a, uint32(N)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ct {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = ct + 1
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bv
ci:
	jt = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if jt != 0 {
		goto ck
	}
	ju = m.G5
	cu = *(*int32)(unsafe.Add(a, uint32(ju)))
	if 1073741823 < cu {
		goto cl
	}
	jv = m.G5
	*(*int32)(unsafe.Add(a, uint32(jv))) = cu + 1
cl:
	jw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = jw
ck:
	jx = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if jx != 0 {
		goto cm
	}
	jy = m.G5
	cv = *(*int32)(unsafe.Add(a, uint32(jy)))
	if 1073741823 < cv {
		goto cn
	}
	jz = m.G5
	*(*int32)(unsafe.Add(a, uint32(jz))) = cv + 1
cn:
	jA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = jA
cm:
	jB = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if jB != 0 {
		goto co
	}
	jC = m.G5
	cw = *(*int32)(unsafe.Add(a, uint32(jC)))
	if 1073741823 < cw {
		goto cp
	}
	jD = m.G5
	*(*int32)(unsafe.Add(a, uint32(jD))) = cw + 1
cp:
	jE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = jE
co:
	jF = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if jF != 0 {
		goto cq
	}
	jG = m.G5
	cx = *(*int32)(unsafe.Add(a, uint32(jG)))
	if 1073741823 < cx {
		goto cr
	}
	jH = m.G5
	*(*int32)(unsafe.Add(a, uint32(jH))) = cx + 1
cr:
	jI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = jI
cq:
	jJ = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if jJ != 0 {
		goto cs
	}
	jK = m.G26
	cy = *(*int32)(unsafe.Add(a, uint32(jK)))
	if 1073741823 < cy {
		goto ct
	}
	jL = m.G26
	*(*int32)(unsafe.Add(a, uint32(jL))) = cy + 1
ct:
	jM = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = jM
cs:
	jN = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if jN != 0 {
		goto cu
	}
	bw = *(*int32)(unsafe.Add(a, uint32(N)+16))
	cz = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < cz {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = cz + 1
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bw
cu:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if cA != 0 {
		bx = cA
		goto cw
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(N)+20))
	cB = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < cB {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = cB + 1
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = a0
	bx = a0
cw:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if cC != 0 {
		by = cC
		goto cy
	}
	jO = m.G5
	cD = *(*int32)(unsafe.Add(a, uint32(jO)))
	if 1073741823 < cD {
		goto cz
	}
	jP = m.G5
	*(*int32)(unsafe.Add(a, uint32(jP))) = cD + 1
cz:
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cE
	by = cE
cy:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if cF != 0 {
		bz = cF
		goto cA
	}
	jQ = m.G5
	cG = *(*int32)(unsafe.Add(a, uint32(jQ)))
	if 1073741823 < cG {
		goto cB
	}
	jR = m.G5
	*(*int32)(unsafe.Add(a, uint32(jR))) = cG + 1
cB:
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cH
	bz = cH
cA:
	if l2 != 0 {
		O = by
		ax = bx
		a4 = bz
		goto l
	}
	jS = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if jS != 0 {
		O = by
		ax = bx
		a4 = bz
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	a1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a1 + 87280
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a1 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a1 + 107423
	jT = m.G16
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	jV = m.Env.PyErr_Format(m, jU, a1+106803, b+32)
	a = m.M
	goto q
a6:
	br = *(*int32)(unsafe.Add(a, uint32(l1)))
	ci = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ci {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = ci + 1
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = br
	goto J
bj:
	*(*int32)(unsafe.Add(a, uint32(a2))) = cI + 1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a2
	jW = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if jW != 0 {
		goto bm
	}
	goto bk
bb:
	bI = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(z)+12))
	do = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < do {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = do + 1
cD:
	dp = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < dp {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = dp + 1
cE:
	dq = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dq {
		goto O
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dr
	if dr != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
O:
	ai = bJ
	az = bI
	ds = b + 64
	dt = 2
	goto bc
m:
	iI = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < iI {
		aZ = av
		goto f
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = iJ
	if iJ != 0 {
		aZ = av
		goto f
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	aZ = av
	goto f
d:
	iH = m.G1
	Fn6255(m, iH+84448, au, iH+2714)
	a = m.M
	cf = 0
	if ah == cf {
		aZ = cf
		goto f
	}
	av = cf
	aw = ah
	goto m
P:
	m.Env.X_Py_Dealloc(m, iF)
	a = m.M
	au = iE
	ah = iG
	goto d
c:
	iC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < iC {
		au = s
		ah = u
		goto d
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = iD
	if iD != 0 {
		au = s
		ah = u
		goto d
	}
	iE = s
	iF = t
	iG = u
	goto P
n:
	if ae == 0 {
		goto x
	}
	iu = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < iu {
		goto x
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = iv
	if iv != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
x:
	if ag == 0 {
		goto y
	}
	iw = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < iw {
		goto y
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ix
	if ix != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
y:
	if af == 0 {
		goto z
	}
	iy = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < iy {
		goto z
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = iz
	if iz != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
z:
	if ac == 0 {
		au = ab
		ah = ad
		goto d
	}
	iA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < iA {
		au = ab
		ah = ad
		goto d
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = iB
	if iB != 0 {
		au = ab
		ah = ad
		goto d
	}
	iE = ab
	iF = ac
	iG = ad
	goto P
Q:
	is = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < is {
		ab = bi
		ac = bj
		ad = bk
		ae = bm
		af = bn
		ag = bo
		goto n
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = it
	if it != 0 {
		ab = bi
		ac = bj
		ad = bk
		ae = bm
		af = bn
		ag = bo
		goto n
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	ab = bi
	ac = bj
	ad = bk
	ae = bm
	af = bn
	ag = bo
	goto n
o:
	iq = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < iq {
		goto R
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ir
	if ir != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
R:
	if aV == 0 {
		ab = aS
		ac = aT
		ad = aU
		ae = aW
		af = aX
		ag = aY
		goto n
	}
	bi = aS
	bj = aT
	bk = aU
	bl = aV
	bm = aW
	bn = aX
	bo = aY
	goto Q
S:
	io = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < io {
		aS = bc
		at = g
		aT = bd
		aU = e
		aV = be
		aW = bf
		aX = bg
		aY = bh
		goto o
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ip
	if ip != 0 {
		aS = bc
		at = g
		aT = bd
		aU = e
		aV = be
		aW = bf
		aX = bg
		aY = bh
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aS = bc
	at = g
	aT = bd
	aU = e
	aV = be
	aW = bf
	aX = bg
	aY = bh
	goto o
T:
	bc = ij
	bd = 0
	be = ik
	bf = il
	bg = im
	bh = in
	goto S
A:
	ii = 0
	ij = cc
	ik = cd
	il = ce
	im = ii
	in = ii
	goto T
U:
	ih = 0
	cc = 2937
	cd = ih
	ce = ih
	goto A
V:
	cb = 0
	ij = 2937
	ik = cb
	il = cb
	im = p
	in = cb
	goto T
a:
	ig = m.G1
	Fn6255(m, ig+84448, d, ig+2714)
	a = m.M
	av = fc
	aw = e
	goto m
e:
	bb = 0
	aS = ap
	at = aq
	aT = bb
	aU = ar
	aV = as
	aW = bb
	aX = bb
	aY = bb
	goto o
k:
	l4 = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[158])))
	l5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fa = *(*int32)(unsafe.Add(a, uint32(l5)+76))
	if fa == 0 {
		goto cF
	}
	l6 = m.T0[fa].(func(*base.Module, int32, int32, int32) int32)(m, c, e9, e)
	a = m.M
	fb = l6
cG:
	fc = 0
	if fc <= fb {
		goto cH
	}
	d = 2929
	goto a
bd:
	lf = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[159])))
	lg = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	aB = m.Env.X_PyDict_GetItem_KnownHash(m, dB, bL, lg)
	a = m.M
	if aB == 0 {
		goto cI
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dF {
		A = aB
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = dF + 1
	A = aB
W:
	lk = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[160])))
	ll = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(ll)+72))
	if dJ == 0 {
		goto cJ
	}
	lm = m.T0[dJ].(func(*base.Module, int32, int32) int32)(m, A, dI)
	a = m.M
	B = lm
cK:
	if B != 0 {
		goto cL
	}
	dK = 0
	ap = 2923
	aq = A
	ar = dK
	as = dK
	goto e
be:
	dD = m.Env.PyErr_Occurred(m)
	a = m.M
	if dD == 0 {
		goto X
	}
	lc = m.G20
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	le = m.Env.PyErr_GivenExceptionMatches(m, dD, ld)
	a = m.M
	if le != 0 {
		goto cM
	}
	i = 2922
	goto b
X:
	dE = Fn6258(m, bK)
	a = m.M
	if dE != 0 {
		G = dE
		goto M
	}
	i = 2922
	goto b
cM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto X
cI:
	dG = m.Env.PyErr_Occurred(m)
	a = m.M
	if dG == 0 {
		goto Y
	}
	lh = m.G20
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	lj = m.Env.PyErr_GivenExceptionMatches(m, dG, li)
	a = m.M
	if lj != 0 {
		goto cN
	}
	i = 2923
	goto b
Y:
	dH = Fn6258(m, bL)
	a = m.M
	if dH != 0 {
		A = dH
		goto W
	}
	i = 2923
	goto b
cN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Y
cJ:
	ln = m.Env.PyObject_GetAttr(m, A, dI)
	a = m.M
	B = ln
	goto cK
cL:
	dL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dL {
		goto Z
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dM
	if dM != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Z:
	lo = *(*int32)(unsafe.Add(a, uint32(B)+4))
	lp = m.G32
	if lo == lp {
		goto cO
	}
	aj = 0
	dR = b + 68
	aC = B
	dS = -2147483647
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj
	dT = 0
	n = Fn6235(m, aC, dR, dS, dT)
	a = m.M
	if aj == dT {
		goto B
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dU {
		goto B
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dV
	if dV != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
B:
	dW = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dW {
		goto aa
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dX
	if dX != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aa:
	if n != 0 {
		goto cQ
	}
	i = 2923
	goto b
cO:
	bM = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(B)+12))
	dN = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < dN {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = dN + 1
cR:
	dO = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < dO {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = dO + 1
cS:
	dP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dP {
		goto ab
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dQ
	if dQ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ab:
	aj = bN
	dR = b + 64
	aC = bM
	dS = 2
	goto cP
cQ:
	lq = m.G26
	if n == lq {
		goto ac
	}
	lr = m.G14
	if n == lr {
		goto ac
	}
	ls = m.G5
	if n != ls {
		goto cT
	}
ac:
	lt = m.G26
	d0 = base.B2i32(n == lt)
cU:
	d1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < d1 {
		goto ad
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = d2
	if d2 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ad:
	lu = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[155])))
	if d0 == 0 {
		goto cV
	}
	lv = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[161])))
	lw = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, d3, bO, lw)
	a = m.M
	if aD == 0 {
		goto cW
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < d4 {
		F = aD
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = d4 + 1
	F = aD
ae:
	lW = *(*int32)(unsafe.Add(a, uint32(F)+4))
	lX = m.G32
	if lW == lX {
		goto cX
	}
	am = 0
	aJ = F
	eP = b + 68
	eQ = -2147483647
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am
	eR = 0
	eS = Fn6235(m, aJ, eP, eQ, eR)
	a = m.M
	if am == eR {
		goto C
	}
	eT = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eT {
		goto C
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eU
	if eU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
C:
	eV = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eV {
		goto af
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eW
	if eW != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
af:
	if eS != 0 {
		e = eS
		goto k
	}
	i = 2924
	goto b
cT:
	dY = 0
	dZ = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if dY <= dZ {
		d0 = dZ
		goto cU
	}
	s = 2923
	t = n
	u = dY
	goto c
cV:
	lA = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[159])))
	lB = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	aE = m.Env.X_PyDict_GetItem_KnownHash(m, d3, bP, lB)
	a = m.M
	if aE == 0 {
		goto cZ
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < d7 {
		C = aE
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = d7 + 1
	C = aE
ag:
	lF = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[162])))
	lG = *(*int32)(unsafe.Add(a, uint32(C)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(lG)+72))
	if eb == 0 {
		goto c0
	}
	lH = m.T0[eb].(func(*base.Module, int32, int32) int32)(m, C, ea)
	a = m.M
	D = lH
c1:
	if D != 0 {
		goto c2
	}
	aF = 0
	bi = 2925
	bj = aF
	bk = aF
	bl = C
	bm = aF
	bn = aF
	bo = aF
	goto Q
cW:
	d5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d5 == 0 {
		goto ah
	}
	lx = m.G20
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	lz = m.Env.PyErr_GivenExceptionMatches(m, d5, ly)
	a = m.M
	if lz != 0 {
		goto c3
	}
	i = 2924
	goto b
ah:
	d6 = Fn6258(m, bO)
	a = m.M
	if d6 != 0 {
		F = d6
		goto ae
	}
	i = 2924
	goto b
c3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ah
cZ:
	d8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d8 == 0 {
		goto ai
	}
	lC = m.G20
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	lE = m.Env.PyErr_GivenExceptionMatches(m, d8, lD)
	a = m.M
	if lE != 0 {
		goto c4
	}
	i = 2925
	goto b
ai:
	d9 = Fn6258(m, bP)
	a = m.M
	if d9 != 0 {
		C = d9
		goto ag
	}
	i = 2925
	goto b
c4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ai
c0:
	lI = m.Env.PyObject_GetAttr(m, C, ea)
	a = m.M
	D = lI
	goto c1
c2:
	ec = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ec {
		goto aj
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ed
	if ed != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aj:
	lJ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	lK = m.G32
	if lJ == lK {
		goto c5
	}
	aG = D
	ei = b + 68
	ak = 0
	ej = -2147483647
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	ek = 0
	o = Fn6235(m, aG, ei, ej, ek)
	a = m.M
	if ak == ek {
		goto D
	}
	el = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < el {
		goto D
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = em
	if em != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
D:
	en = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < en {
		goto ak
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eo
	if eo != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ak:
	if o != 0 {
		goto c7
	}
	i = 2925
	goto b
c5:
	bQ = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(D)+12))
	ee = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < ee {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = ee + 1
c8:
	ef = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < ef {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ef + 1
c9:
	eg = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eg {
		goto al
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eh
	if eh != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
al:
	aG = bQ
	ei = b + 64
	ak = bR
	ej = 2
	goto c6
c7:
	lL = m.G26
	if o == lL {
		goto am
	}
	lM = m.G14
	if o == lM {
		goto am
	}
	lN = m.G5
	if o != lN {
		goto da
	}
am:
	lO = m.G26
	er = base.B2i32(o == lO)
db:
	es = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < es {
		goto an
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = et
	if et != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
an:
	if er == 0 {
		goto dc
	}
	eu = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[155])))
	bS = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[163])))
	lQ = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	aH = m.Env.X_PyDict_GetItem_KnownHash(m, lP, bS, lQ)
	a = m.M
	if aH == 0 {
		goto dd
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ev {
		E = aH
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = ev + 1
	E = aH
ao:
	lU = *(*int32)(unsafe.Add(a, uint32(E)+4))
	lV = m.G32
	if lU == lV {
		goto de
	}
	al = 0
	aI = E
	eD = b + 68
	eE = -2147483647
df:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = al
	eF = 0
	eG = Fn6235(m, aI, eD, eE, eF)
	a = m.M
	if al == eF {
		goto E
	}
	eH = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eH {
		goto E
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eI
	if eI != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
E:
	eJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eJ {
		goto ap
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eK
	if eK != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
ap:
	if eG != 0 {
		e = eG
		goto k
	}
	i = 2926
	goto b
da:
	ep = 0
	eq = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if ep <= eq {
		er = eq
		goto db
	}
	s = 2925
	t = o
	u = ep
	goto c
dc:
	ey = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ey {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ey + 1
dg:
	e = P
	goto k
dd:
	ew = m.Env.PyErr_Occurred(m)
	a = m.M
	if ew == 0 {
		goto aq
	}
	lR = m.G20
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	lT = m.Env.PyErr_GivenExceptionMatches(m, ew, lS)
	a = m.M
	if lT != 0 {
		goto dh
	}
	i = 2926
	goto b
aq:
	ex = Fn6258(m, bS)
	a = m.M
	if ex != 0 {
		E = ex
		goto ao
	}
	i = 2926
	goto b
dh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aq
de:
	bT = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ez = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < ez {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = ez + 1
di:
	eA = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < eA {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = eA + 1
dj:
	eB = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eB {
		goto ar
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eC
	if eC != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ar:
	al = bU
	aI = bT
	eD = b + 64
	eE = 2
	goto df
cX:
	bV = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(F)+12))
	eL = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < eL {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = eL + 1
dk:
	eM = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < eM {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = eM + 1
dl:
	eN = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eN {
		goto as
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eO
	if eO != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
as:
	am = bW
	aJ = bV
	eP = b + 64
	eQ = 2
	goto cY
bf:
	bX = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(G)+12))
	eX = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < eX {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = eX + 1
dm:
	eY = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < eY {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = eY + 1
dn:
	eZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eZ {
		goto at
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = e0
	if e0 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
at:
	e1 = 2
	an = bY
	aK = bX
	e2 = b + 64
	goto bg
cF:
	l7 = m.Env.PyObject_SetAttr(m, c, e9, e)
	a = m.M
	fb = l7
	goto cG
cH:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if R == 0 {
		l8 = m.G1
		l9 = m.G6
		ma = *(*int32)(unsafe.Add(a, uint32(l9)))
		m.Env.PyErr_SetString(m, ma, l8+53166)
		a = m.M
		d = 2931
		goto a
	}
	fd = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fd {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = fd + 1
do:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	fe = b + 68
	ff = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[164])))
	bZ = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	mb = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[165])))
	if bZ != mb {
		goto dp
	}
	fg = 24
dq:
	fh = *(*int32)(unsafe.Add(a, uint32(a8+fg)))
	if fh == 0 {
		goto au
	}
	me = m.T0[fh].(func(*base.Module, int32, int32, int32, int32) int32)(m, a8, fe, -2147483646, 0)
	a = m.M
	g = me
dr:
	fi = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fi {
		goto av
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fj
	if fj != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
av:
	fk = 2931
	if g == 0 {
		d = fk
		goto a
	}
	fl = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fl {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = fl + 1
ds:
	mg = m.G5
	if O == mg {
		goto dt
	}
	fm = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[155])))
	b0 = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[166])))
	mi = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	aL = m.Env.X_PyDict_GetItem_KnownHash(m, mh, b0, mi)
	a = m.M
	if aL == 0 {
		goto du
	}
	fn = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fn {
		p = aL
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = fn + 1
	p = aL
aw:
	fq = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[155])))
	b1 = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[167])))
	mn = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	aM = m.Env.X_PyDict_GetItem_KnownHash(m, mm, b1, mn)
	a = m.M
	if aM == 0 {
		goto dv
	}
	fr = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fr {
		S = aM
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = fr + 1
	S = aM
ax:
	mr = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ms = m.G32
	if mr == ms {
		goto dw
	}
	fy = b + 68
	ao = p
	T = 0
	fz = -2147483647
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	mt = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[168])))
	if U == 0 {
		fJ = S
		fK = ao
		fL = T
		goto dy
	}
	fA = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fA {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = fA + 1
dz:
	b4 = m.Env.PyObject_Vectorcall(m, ao, fy, fz, U)
	a = m.M
	if T == 0 {
		goto F
	}
	fB = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fB {
		goto F
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fC
	if fC != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
F:
	fD = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fD {
		goto ay
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fE
	if fE != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ay:
	fF = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fF {
		goto az
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fG
	if fG != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
az:
	fH = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fH {
		goto aA
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fI
	if fI != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aA:
	if b4 != 0 {
		goto dA
	}
	b5 = 0
	fJ = b5
	fK = b5
	fL = b5
dy:
	fM = 0
	bc = 2937
	bd = fJ
	be = fM
	bf = fM
	bg = fK
	bh = fL
	goto S
au:
	mf = m.Env.PyObject_VectorcallDict(m, a8, fe, int32(-2147483646), int32(0))
	a = m.M
	g = mf
	goto dr
dp:
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(bZ)+85)))
	if mc&8 == 0 {
		goto au
	}
	md = *(*int32)(unsafe.Add(a, uint32(bZ)+28))
	fg = md
	goto dq
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = kV
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = kW
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kX
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	mv = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[169])))
	if W == 0 {
		goto dB
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fQ {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = fQ + 1
dC:
	mw = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[170])))
	a9 = m.Env.PyObject_VectorcallMethod(m, mx, b+64, int32(-2147483647), W)
	a = m.M
	fR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fR {
		goto aB
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fS
	if fS != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aB:
	fT = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fT {
		goto aC
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fU
	if fU != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aC:
	fV = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fV {
		goto aD
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fW
	if fW != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aD:
	fX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fX {
		goto aE
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fY
	if fY != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aE:
	if a9 == 0 {
		d = fk
		goto a
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fZ {
		goto aF
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = f0
	if f0 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aF:
	my = m.G26
	if f == my {
		goto aG
	}
	mz = m.G14
	if f == mz {
		goto aG
	}
	mA = m.G5
	if f != mA {
		goto dD
	}
aG:
	mB = m.G26
	f2 = base.B2i32(f == mB)
dE:
	mC = m.G1
	if f2 == 0 {
		goto p
	}
	mD = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[171])))
	if mD == 0 {
		goto p
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < f3 {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = f3 + 1
dF:
	f4 = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mE
	mF = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	q = m.Env.PyObject_VectorcallMethod(m, mF, b+64, int32(-2147483646), int32(0))
	a = m.M
	f5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < f5 {
		goto aH
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = f6
	if f6 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aH:
	f7 = 2943
	if q == 0 {
		d = f7
		goto a
	}
	mG = m.G26
	if q == mG {
		goto aI
	}
	mH = m.G14
	if q == mH {
		goto aI
	}
	mI = m.G5
	if q != mI {
		goto dG
	}
aI:
	mJ = m.G26
	f9 = base.B2i32(q == mJ)
dH:
	ga = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ga {
		goto aJ
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gb
	if gb != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aJ:
	if f9 != 0 {
		goto dI
	}
	mK = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[174])))
	mM = m.G12
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	gc = 0
	Fn6291(m, mN, mL, gc, gc)
	a = m.M
	d = f7
	goto a
dt:
	fN = m.G5
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < fO {
		V = fN
		goto G
	}
	fP = m.G5
	*(*int32)(unsafe.Add(a, uint32(fP))) = fO + 1
	V = fP
	goto G
du:
	fo = m.Env.PyErr_Occurred(m)
	a = m.M
	if fo == 0 {
		goto dJ
	}
	mj = m.G20
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	ml = m.Env.PyErr_GivenExceptionMatches(m, fo, mk)
	a = m.M
	if ml == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dJ:
	fp = Fn6258(m, b0)
	a = m.M
	if fp == 0 {
		goto U
	}
	p = fp
	goto aw
dv:
	fs = m.Env.PyErr_Occurred(m)
	a = m.M
	if fs == 0 {
		goto dK
	}
	mo = m.G20
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	mq = m.Env.PyErr_GivenExceptionMatches(m, fs, mp)
	a = m.M
	if mq == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dK:
	ft = Fn6258(m, b1)
	a = m.M
	if ft == 0 {
		goto V
	}
	S = ft
	goto ax
dw:
	b2 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	fu = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < fu {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = fu + 1
dL:
	fv = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < fv {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = fv + 1
dM:
	fw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fw {
		goto aK
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fx
	if fx != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aK:
	fy = b + 64
	ao = b2
	T = b3
	fz = 2
	goto dx
dA:
	b6 = m.Env.PyList_New(m, int32(1))
	a = m.M
	if b6 == 0 {
		cc = 2937
		cd = b4
		ce = 0
		goto A
	}
	mu = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	*(*int32)(unsafe.Add(a, uint32(mu))) = b4
	V = b6
	goto G
dB:
	cc = 2931
	cd = 0
	ce = V
	goto A
dD:
	f1 = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= f1 {
		f2 = f1
		goto dE
	}
	d = 2942
	goto a
p:
	m0 = m.G5
	if dd != m0 {
		goto dN
	}
	gn = m.Env.PyList_New(m, int32(0))
	a = m.M
	if gn != 0 {
		X = gn
		goto aL
	}
	d = 2952
	goto a
dG:
	f8 = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if 0 <= f8 {
		f9 = f8
		goto dH
	}
	s = 2943
	t = q
	u = e
	goto c
dI:
	mO = m.G1
	mP = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[171])))
	if mP == 0 {
		goto p
	}
	gd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gd {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = gd + 1
dO:
	ge = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mQ
	mR = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	r = m.Env.PyObject_VectorcallMethod(m, mR, b+64, int32(-2147483646), int32(0))
	a = m.M
	gf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gf {
		goto aM
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gg
	if gg != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aM:
	gh = 2944
	if r == 0 {
		d = gh
		goto a
	}
	mS = m.G26
	if r == mS {
		goto aN
	}
	mT = m.G14
	if r == mT {
		goto aN
	}
	mU = m.G5
	if r != mU {
		goto dP
	}
aN:
	mV = m.G26
	gj = base.B2i32(r == mV)
dQ:
	gk = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gk {
		goto aO
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gl
	if gl != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aO:
	if gj == 0 {
		goto p
	}
	mW = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[176])))
	mY = m.G12
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	gm = 0
	Fn6291(m, mZ, mX, gm, gm)
	a = m.M
	d = gh
	goto a
dP:
	gi = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if 0 <= gi {
		gj = gi
		goto dQ
	}
	s = 2944
	t = r
	u = e
	goto c
aL:
	m1 = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[177])))
	m2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(m2)+76))
	if gr == 0 {
		goto dR
	}
	m3 = m.T0[gr].(func(*base.Module, int32, int32, int32) int32)(m, c, gq, X)
	a = m.M
	gs = m3
dS:
	if 0 <= gs {
		goto dT
	}
	s = 2951
	t = X
	u = e
	goto c
dN:
	gp = m.Env.PySequence_List(m, dd)
	a = m.M
	if gp != 0 {
		X = gp
		goto aL
	}
	d = 2952
	goto a
dR:
	m4 = m.Env.PyObject_SetAttr(m, c, gq, X)
	a = m.M
	gs = m4
	goto dS
dT:
	gt = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gt {
		goto aP
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gu
	if gu != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aP:
	m5 = m.G5
	if dc != m5 {
		goto dU
	}
	gv = m.Env.PyList_New(m, int32(0))
	a = m.M
	if gv != 0 {
		Y = gv
		goto aQ
	}
	d = 2955
	goto a
aQ:
	m6 = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[178])))
	m7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gy = *(*int32)(unsafe.Add(a, uint32(m7)+76))
	if gy == 0 {
		goto dV
	}
	m8 = m.T0[gy].(func(*base.Module, int32, int32, int32) int32)(m, c, gx, Y)
	a = m.M
	gz = m8
dW:
	if 0 <= gz {
		goto dX
	}
	s = 2954
	t = Y
	u = e
	goto c
dU:
	gw = m.Env.PySequence_List(m, dc)
	a = m.M
	if gw != 0 {
		Y = gw
		goto aQ
	}
	d = 2955
	goto a
dV:
	m9 = m.Env.PyObject_SetAttr(m, c, gx, Y)
	a = m.M
	gz = m9
	goto dW
dX:
	gA = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gA {
		goto aR
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gB
	if gB != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aR:
	na = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[179])))
	nb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gD = *(*int32)(unsafe.Add(a, uint32(nb)+76))
	if gD == 0 {
		goto dY
	}
	nc = m.T0[gD].(func(*base.Module, int32, int32, int32) int32)(m, c, gC, f)
	a = m.M
	gE = nc
dZ:
	if 0 <= gE {
		goto d0
	}
	d = 2958
	goto a
dY:
	nd = m.Env.PyObject_SetAttr(m, c, gC, f)
	a = m.M
	gE = nd
	goto dZ
d0:
	ne = m.G26
	if y == ne {
		goto aS
	}
	nf = m.G14
	if y == nf {
		goto aS
	}
	ng = m.G5
	if y != ng {
		goto d1
	}
aS:
	nh = m.G26
	gG = base.B2i32(y == nh)
d2:
	if gG == 0 {
		goto d3
	}
	gH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gH {
		j = y
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = gH + 1
	j = y
g:
	ni = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[180])))
	nj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gJ = *(*int32)(unsafe.Add(a, uint32(nj)+76))
	if gJ == 0 {
		goto d4
	}
	nk = m.T0[gJ].(func(*base.Module, int32, int32, int32) int32)(m, c, gI, j)
	a = m.M
	gK = nk
d5:
	if 0 <= gK {
		goto d6
	}
	s = 2959
	t = j
	u = e
	goto c
d1:
	gF = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if 0 <= gF {
		gG = gF
		goto d2
	}
	d = 2959
	goto a
d3:
	H = m.Env.PyList_New(m, int32(0))
	a = m.M
	if H == 0 {
		d = 2959
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aN {
		j = H
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aN + 1
	if aN == 1073741823 {
		j = H
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aN
	if aN != 0 {
		j = H
		goto g
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	j = H
	goto g
d4:
	nl = m.Env.PyObject_SetAttr(m, c, gI, j)
	a = m.M
	gK = nl
	goto d5
d6:
	gL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gL {
		goto aT
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gM
	if gM != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aT:
	nm = m.G26
	if x == nm {
		goto aU
	}
	nn = m.G14
	if x == nn {
		goto aU
	}
	no = m.G5
	if x != no {
		goto d7
	}
aU:
	np = m.G26
	gO = base.B2i32(x == np)
d8:
	if gO == 0 {
		goto d9
	}
	gP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gP {
		h = x
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = gP + 1
	h = x
h:
	nq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	nr = m.G11
	if nq != nr {
		goto aV
	}
	ns = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, h)
	a = m.M
	if ns == 0 {
		goto aV
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if gQ <= 1073741823 {
		goto ea
	}
	J = h
H:
	nu = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[181])))
	nv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gV = *(*int32)(unsafe.Add(a, uint32(nv)+76))
	if gV == 0 {
		goto eb
	}
	nw = m.T0[gV].(func(*base.Module, int32, int32, int32) int32)(m, c, gU, J)
	a = m.M
	gW = nw
ec:
	gX = 0
	if gX <= gW {
		goto ed
	}
	ap = 2960
	aq = J
	ar = e
	as = gX
	goto e
d7:
	gN = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if 0 <= gN {
		gO = gN
		goto d8
	}
	d = 2960
	goto a
d9:
	I = m.Env.PyList_New(m, int32(0))
	a = m.M
	if I == 0 {
		d = 2960
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aO {
		h = I
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aO + 1
	if aO == 1073741823 {
		h = I
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aO
	if aO != 0 {
		h = I
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	h = I
	goto h
aW:
	if 1073741823 < b7 {
		J = ba
		goto H
	}
	gT = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gT
	if gT != 0 {
		J = ba
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	J = ba
	goto H
aV:
	gS = m.Env.PySequence_List(m, h)
	a = m.M
	if gS != 0 {
		goto ee
	}
	s = 2960
	t = h
	u = e
	goto c
ea:
	gR = gQ + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = gR
	ba = h
	b7 = gR
	goto aW
ee:
	nt = *(*int32)(unsafe.Add(a, uint32(h)))
	ba = gS
	b7 = nt
	goto aW
eb:
	nx = m.Env.PyObject_SetAttr(m, c, gU, J)
	a = m.M
	gW = nx
	goto ec
ed:
	gY = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gY {
		goto aX
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gZ
	if gZ != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aX:
	ny = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[182])))
	nz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g1 = *(*int32)(unsafe.Add(a, uint32(nz)+76))
	if g1 == 0 {
		goto ef
	}
	nA = m.T0[g1].(func(*base.Module, int32, int32, int32) int32)(m, c, g0, db)
	a = m.M
	g2 = nA
eg:
	if 0 <= g2 {
		goto eh
	}
	d = 2961
	goto a
ef:
	nB = m.Env.PyObject_SetAttr(m, c, g0, db)
	a = m.M
	g2 = nB
	goto eg
eh:
	nC = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[183])))
	nD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g4 = *(*int32)(unsafe.Add(a, uint32(nD)+76))
	if g4 == 0 {
		goto ei
	}
	nE = m.T0[g4].(func(*base.Module, int32, int32, int32) int32)(m, c, g3, da)
	a = m.M
	g5 = nE
ej:
	if 0 <= g5 {
		goto ek
	}
	d = 2962
	goto a
ei:
	nF = m.Env.PyObject_SetAttr(m, c, g3, da)
	a = m.M
	g5 = nF
	goto ej
ek:
	nG = m.G26
	if w == nG {
		goto aY
	}
	nH = m.G14
	if w == nH {
		goto aY
	}
	nI = m.G5
	if w != nI {
		goto el
	}
aY:
	nJ = m.G26
	g7 = base.B2i32(w == nJ)
em:
	if g7 == 0 {
		goto en
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < g8 {
		k = w
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = g8 + 1
	k = w
i:
	nK = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[184])))
	nL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ha = *(*int32)(unsafe.Add(a, uint32(nL)+76))
	if ha == 0 {
		goto eo
	}
	nM = m.T0[ha].(func(*base.Module, int32, int32, int32) int32)(m, c, g9, k)
	a = m.M
	hb = nM
ep:
	hc = 0
	if hc <= hb {
		goto eq
	}
	ap = 2963
	aq = k
	ar = e
	as = hc
	goto e
el:
	g6 = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if 0 <= g6 {
		g7 = g6
		goto em
	}
	d = 2963
	goto a
en:
	K = m.Env.PyDict_New(m)
	a = m.M
	if K == 0 {
		d = 2963
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aP {
		k = K
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aP + 1
	if aP == 1073741823 {
		k = K
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aP
	if aP != 0 {
		k = K
		goto i
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	k = K
	goto i
eo:
	nN = m.Env.PyObject_SetAttr(m, c, g9, k)
	a = m.M
	hb = nN
	goto ep
eq:
	hd = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hd {
		goto aZ
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = he
	if he != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aZ:
	nO = m.G26
	if v == nO {
		goto a0
	}
	nP = m.G14
	if v == nP {
		goto a0
	}
	nQ = m.G5
	if v != nQ {
		goto er
	}
a0:
	nR = m.G26
	hg = base.B2i32(v == nR)
es:
	if hg == 0 {
		goto et
	}
	hh = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hh {
		l = v
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = hh + 1
	l = v
j:
	nS = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[185])))
	nT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hj = *(*int32)(unsafe.Add(a, uint32(nT)+76))
	if hj == 0 {
		goto eu
	}
	nU = m.T0[hj].(func(*base.Module, int32, int32, int32) int32)(m, c, hi, l)
	a = m.M
	hk = nU
ev:
	hl = 0
	if hl <= hk {
		goto ew
	}
	ap = 2964
	aq = l
	ar = e
	as = hl
	goto e
er:
	hf = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if 0 <= hf {
		hg = hf
		goto es
	}
	d = 2964
	goto a
et:
	L = m.Env.PyList_New(m, int32(0))
	a = m.M
	if L == 0 {
		d = 2964
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aQ {
		l = L
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aQ + 1
	if aQ == 1073741823 {
		l = L
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aQ
	if aQ != 0 {
		l = L
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	l = L
	goto j
eu:
	nV = m.Env.PyObject_SetAttr(m, c, hi, l)
	a = m.M
	hk = nV
	goto ev
ew:
	hm = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < hm {
		goto a1
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hn
	if hn != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
a1:
	nW = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[186])))
	nX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hp = *(*int32)(unsafe.Add(a, uint32(nX)+76))
	if hp == 0 {
		goto ex
	}
	nY = m.T0[hp].(func(*base.Module, int32, int32, int32) int32)(m, c, ho, df)
	a = m.M
	hq = nY
ey:
	if 0 <= hq {
		goto ez
	}
	d = 2965
	goto a
ex:
	nZ = m.Env.PyObject_SetAttr(m, c, ho, df)
	a = m.M
	hq = nZ
	goto ey
ez:
	n0 = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[187])))
	n1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hs = *(*int32)(unsafe.Add(a, uint32(n1)+76))
	if hs == 0 {
		goto eA
	}
	n2 = m.T0[hs].(func(*base.Module, int32, int32, int32) int32)(m, c, hr, de)
	a = m.M
	ht = n2
eB:
	if 0 <= ht {
		goto eC
	}
	d = 2966
	goto a
eA:
	n3 = m.Env.PyObject_SetAttr(m, c, hr, de)
	a = m.M
	ht = n3
	goto eB
eC:
	n4 = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[188])))
	n5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hv = *(*int32)(unsafe.Add(a, uint32(n5)+76))
	if hv == 0 {
		goto eD
	}
	n6 = m.T0[hv].(func(*base.Module, int32, int32, int32) int32)(m, c, hu, dg)
	a = m.M
	hw = n6
eE:
	if 0 <= hw {
		goto eF
	}
	d = 2967
	goto a
eD:
	n7 = m.Env.PyObject_SetAttr(m, c, hu, dg)
	a = m.M
	hw = n7
	goto eE
eF:
	n8 = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[189])))
	n9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hy = *(*int32)(unsafe.Add(a, uint32(n9)+76))
	if hy == 0 {
		goto eG
	}
	oa = m.T0[hy].(func(*base.Module, int32, int32, int32) int32)(m, c, hx, c9)
	a = m.M
	hz = oa
eH:
	if 0 <= hz {
		goto eI
	}
	d = 2968
	goto a
eG:
	ob = m.Env.PyObject_SetAttr(m, c, hx, c9)
	a = m.M
	hz = ob
	goto eH
eI:
	hA = 2969
	oc = m.G1
	od = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[190])))
	Q = Fn6228(m, od)
	a = m.M
	if Q == 0 {
		d = hA
		goto a
	}
	oe = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	of = m.G32
	if oe == of {
		goto eJ
	}
	hF = b + 68
	aR = Q
	ca = 0
	hG = -2147483647
eK:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ca
	Z = Fn6235(m, aR, hF, hG, 0)
	a = m.M
	Fn6160(m, ca)
	a = m.M
	hH = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < hH {
		goto a2
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = hI
	if hI != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
a2:
	if Z == 0 {
		d = hA
		goto a
	}
	og = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[191])))
	oh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hK = *(*int32)(unsafe.Add(a, uint32(oh)+76))
	if hK == 0 {
		goto eL
	}
	oi = m.T0[hK].(func(*base.Module, int32, int32, int32) int32)(m, c, hJ, Z)
	a = m.M
	hL = oi
eM:
	hM = 0
	if hM <= hL {
		goto eN
	}
	ap = 2969
	aq = Z
	ar = e
	as = hM
	goto e
eJ:
	b8 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	hB = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < hB {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = hB + 1
eO:
	hC = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < hC {
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = hC + 1
eP:
	hD = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < hD {
		goto a3
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = hE
	if hE != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
a3:
	hF = b + 64
	aR = b8
	ca = b9
	hG = 2
	goto eK
eL:
	oj = m.Env.PyObject_SetAttr(m, c, hJ, Z)
	a = m.M
	hL = oj
	goto eM
eN:
	hN = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hN {
		goto a4
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hO
	if hO != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
a4:
	ok = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[192])))
	ol = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hQ = *(*int32)(unsafe.Add(a, uint32(ol)+76))
	if hQ == 0 {
		goto eQ
	}
	om = m.T0[hQ].(func(*base.Module, int32, int32, int32) int32)(m, c, hP, ax)
	a = m.M
	hR = om
eR:
	if 0 <= hR {
		goto eS
	}
	d = 2970
	goto a
eQ:
	on = m.Env.PyObject_SetAttr(m, c, hP, ax)
	a = m.M
	hR = on
	goto eR
eS:
	oo = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[193])))
	op = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hT = *(*int32)(unsafe.Add(a, uint32(op)+76))
	if hT == 0 {
		goto eT
	}
	oq = m.T0[hT].(func(*base.Module, int32, int32, int32) int32)(m, c, hS, O)
	a = m.M
	hU = oq
eU:
	if 0 <= hU {
		goto eV
	}
	d = 2971
	goto a
eT:
	or = m.Env.PyObject_SetAttr(m, c, hS, O)
	a = m.M
	hU = or
	goto eU
eV:
	hV = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[194])))
	hX = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[195])))
	os = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hY = *(*int32)(unsafe.Add(a, uint32(os)+76))
	if hY == 0 {
		goto eW
	}
	ot = m.T0[hY].(func(*base.Module, int32, int32, int32) int32)(m, c, hX, hW)
	a = m.M
	hZ = ot
eX:
	if 0 <= hZ {
		goto eY
	}
	d = 2972
	goto a
eW:
	ou = m.Env.PyObject_SetAttr(m, c, hX, hW)
	a = m.M
	hZ = ou
	goto eX
eY:
	ov = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[196])))
	ow = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h1 = *(*int32)(unsafe.Add(a, uint32(ow)+76))
	if h1 == 0 {
		goto eZ
	}
	ox = m.G5
	oy = m.T0[h1].(func(*base.Module, int32, int32, int32) int32)(m, c, h0, ox)
	a = m.M
	h2 = oy
e0:
	if 0 <= h2 {
		goto e1
	}
	d = 2973
	goto a
eZ:
	oz = m.G5
	oA = m.Env.PyObject_SetAttr(m, c, h0, oz)
	a = m.M
	h2 = oA
	goto e0
e1:
	aa = m.Env.PyList_New(m, int32(0))
	a = m.M
	if aa == 0 {
		d = 2974
		goto a
	}
	oB = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[197])))
	oC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h4 = *(*int32)(unsafe.Add(a, uint32(oC)+76))
	if h4 == 0 {
		goto e2
	}
	oD = m.T0[h4].(func(*base.Module, int32, int32, int32) int32)(m, c, h3, aa)
	a = m.M
	h5 = oD
e3:
	h6 = 0
	if h6 <= h5 {
		goto e4
	}
	ap = 2974
	aq = aa
	ar = e
	as = h6
	goto e
e2:
	oE = m.Env.PyObject_SetAttr(m, c, h3, aa)
	a = m.M
	h5 = oE
	goto e3
e4:
	h7 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < h7 {
		goto a5
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = h8
	if h8 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
a5:
	oF = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[198])))
	oG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ia = *(*int32)(unsafe.Add(a, uint32(oG)+76))
	if ia == 0 {
		goto e5
	}
	oH = m.G5
	oI = m.T0[ia].(func(*base.Module, int32, int32, int32) int32)(m, c, h9, oH)
	a = m.M
	ib = oI
e6:
	if 0 <= ib {
		goto e7
	}
	d = 2975
	goto a
e5:
	oJ = m.G5
	oK = m.Env.PyObject_SetAttr(m, c, h9, oJ)
	a = m.M
	ib = oK
	goto e6
e7:
	ic = m.G5
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	if 1073741823 < id {
		av = ic
		aw = e
		goto m
	}
	ie = m.G5
	*(*int32)(unsafe.Add(a, uint32(ie))) = id + 1
	av = ie
	aw = e
	goto m
}
func Fn6965(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fi, lH, b, al, cH, dQ, dR, fj, dS, fk, dT, lI, lJ, lK, lL, dU int32
	var fl, lM, lN, fm, lO, lP, lQ, lR, fn, lS, lT, lU, dV, fo, lV, lW int32
	var fp, lX, lY, lZ, l4, fq, l5, l6, l7, l8, fr, l9, ma, mb, mc, fs int32
	var md, me, ft, cI, fu, cJ, fv, mf, fw, mg, fx, cK, fy, mh, fz, mi int32
	var fA, cL, mj, dW, mk, dX, fB, dY, fC, ml, mm, dZ, fD, mn, mo, fE int32
	var mp, mq, mr, ms, fF, mt, mu, mv, d0, fG, mw, mx, fH, my, mz, mA int32
	var mB, fI, mC, mD, mE, mF, fJ, mG, mH, mI, mJ, fK, mK, mL, fL, cM int32
	var fM, d1, fN, mM, fO, mN, fP, d2, fQ, mO, fR, mP, fS, cN, mQ, mR int32
	var mS, bB, bC, bD, mT, mU, mV, mW, mX, mY, mZ, m0, q, o, c, m1 int32
	var m2, m3, d3, m4, m5, fT, m6, m7, fU, O, fV, fW, fX, m8, m9, na int32
	var nb, fY, fZ, f0, f1, f2, nc, nd, d4, ne, nf, ng, nh, ni, nj, f3 int32
	var f4, f5, nk, nl, f6, f7, nm, nn, f8, P, f9, ga, gb, no, np, nq int32
	var nr, gc, gd, ge, ns, d5, nt, bE, gf, gg, nu, nv, nw, gh, Q, nx int32
	var gi, ny, gj, nz, nA, aW, cO, nB, nC, d6, d7, gk, gl, gm, gn, aX int32
	var bF, gp, gq, gr, J, gs, gt, gu, gv, gw, gx, gy, nD, nE, gz, gA int32
	var gB, gC, gD, cP, am, nF, gE, d8, nG, d9, cQ, cR, cS, gF, cT, j int32
	var bG, cU, u, ac, e, k, v, nH, nI, gG, nJ, ea, gH, eb, gI, gJ int32
	var ec, ed, gK, gL, nK, nL, nM, gM, gN, ee, r, gO, nN, nO, gP, gQ int32
	var cV, gR, nP, gS, ef, gT, gU, bH, nQ, nR, nS, nT, eg, gV, gW, gX int32
	var nU, nV, nW, cW, gY, eh, gZ, ei, g0, g1, bI, bJ, g2, g3, K, g4 int32
	var g5, nX, ej, an, bK, g6, nY, nZ, g7, g8, g9, ha, hb, hc, d, s int32
	var hd, he, hf, hg, n0, n1, n2, n3, n4, hh, n5, n6, hi, n7, n8, hj int32
	var n9, hk, oa, ob, aY, ek, hl, hm, oc, od, cX, oe, hn, of, og, ao int32
	var oh, oi, oj, ok, ho, ol, om, hp, hq, on, hr, oo, op, ap, hs, ht int32
	var oq, hu, or, hv, os, ot, aZ, hw, hx, aq, hy, hz, hA, hB, ou, hC int32
	var ov, hD, ow, ox, ar, hE, cY, oy, oz, hF, hG, bL, a0, hH, hI, hJ int32
	var hK, el, a1, hL, hM, hN, cZ, oA, oB, hO, hP, oC, a2, hQ, hR, em int32
	var en, n, p, oD, oE, oF, oG, hS, hT, hU, bM, c0, oH, oI, R, eo int32
	var oJ, hV, oK, oL, oM, oN, oO, oP, oQ, oR, oS, oT, oU, c1, U, hW int32
	var oV, oW, oX, hX, bN, hY, hZ, h0, oY, oZ, bO, bP, h1, h2, ep, eq int32
	var h3, h4, as, c2, bQ, c3, bR, h5, h6, h7, h8, bS, er, h9, ia, a3 int32
	var a4, ib, ic, id, o0, ie, ig, o1, o2, o3, ih, ii, ij, ik, il, im int32
	var in, io, ip, iq, ir, is, it, iu, iv, iw, ix, o4, o5, es, o6, o7 int32
	var o8, o9, iy, iz, pa, pb, iA, S, iB, iC, iD, pc, pd, pe, pf, iE int32
	var iF, iG, iH, iI, pg, ph, et, pi, pj, eu, ev, ew, at, V, W, bT int32
	var c4, f, g, h, i, iJ, pk, ex, pl, bU, iK, iL, pm, pn, po, iM int32
	var X, pp, iN, pq, iO, pr, ps, Y, c5, iP, iQ, pt, pu, ey, ez, iR int32
	var iS, iT, iU, iV, iW, au, a5, pv, av, iX, l, iY, iZ, i0, i1, i2 int32
	var i3, i4, i5, i6, eA, pw, i7, px, i8, py, pz, w, i9, pA, eB, pB int32
	var bV, ja, jb, pC, pD, pE, jc, Z, pF, pG, eC, eD, jd, je, jf, jg int32
	var jh, a6, ji, aw, pH, ax, jj, T, jk, jl, jm, jn, jo, jp, jq, jr int32
	var js, c6, c7, c8, c9, da, db, dc, dd, de, df, bW, pI, pJ, jt, dg int32
	var ju, pK, jv, pL, pM, pN, eE, dh, jw, jx, jy, jz, jA, jB, jC, di int32
	var pO, pP, dj, jD, jE, jF, jG, pQ, jH, pR, jI, pS, pT, x, jJ, pU int32
	var pV, jK, jL, jM, dk, pW, jN, pX, dl, dm, eF, dn, jO, do, y, bX int32
	var aa, L, pY, pZ, jP, p0, eG, jQ, eH, jR, eI, jS, eJ, jT, jU, p1 int32
	var p2, p3, jV, jW, p4, jX, p5, jY, p6, p7, z, jZ, p8, p9, j0, j1 int32
	var j2, j3, eK, dp, qa, j4, qb, dq, eL, dr, ds, j5, dt, A, bY, ab int32
	var t, qc, qd, j6, qe, eM, j7, eN, j8, j9, eO, eP, ka, kb, qf, qg int32
	var qh, kc, kd, ke, qi, eQ, qj, bZ, kf, kg, qk, ql, qm, kh, N, qn int32
	var ki, qo, kj, qp, qq, ay, kk, qr, kl, qs, km, qt, qu, a7, qv, qw int32
	var b0, b1, kn, ko, eR, eS, kp, kq, ad, du, dv, az, kr, aA, ks, kt int32
	var ku, kv, kw, kx, ky, kz, qx, kA, qy, kB, qz, qA, kC, kD, kE, kF int32
	var kG, kH, dw, a8, kI, kJ, kK, kL, qB, qC, dx, kM, kN, kO, kP, dy int32
	var a9, kQ, kR, kS, kT, qD, qE, dz, kU, kV, kW, kX, b2, b3, b4, b5 int32
	var b6, b7, b8, b9, ca, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, kY int32
	var kZ, k0, k1, k2, k3, k4, e3, e4, dA, e5, e6, e7, e8, e9, fa, fb int32
	var fc, fd, k5, k6, fe, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl int32
	var cm, k7, k8, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, k9, ae int32
	var af, ag, ah, ai, aj, ak, la, bl, bm, bn, bo, bp, bq, br, bs, bt int32
	var lb, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, lc, ld, cn, co int32
	var cp, cq, cr, cs, ct, cu, cv, cw, cx, dB, dC, dD, dE, dF, dG, dH int32
	var dI, dJ, dK, dL, le, lf, cy, cz, cA, cB, cC, cD, cE, cF, cG, aM int32
	var lg, lh, aN, aO, aP, aQ, aR, aS, aT, aU, aV, li, lj, B, C, D int32
	var E, F, G, H, I, lk, ff, bu, dM, bv, bw, bx, by, bz, ll, lm int32
	var ln, lo, lp, lq, lr, ls, lt, lu, lv, lw, fg, dN, lx, ly, lz, lA int32
	var dO, qF, qG, qH, fh, dP, lB, lC, lD, lE, lF, lG int32
	var bA, qI, qJ, qK, qL, qM, qN, qO int64
	_, _, _, _, _ = mS, nT, nW, o3, qH
	fi = 0
	lH = m.G0
	b = lH - 240
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fi
	bA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bA
	al = m.G1
	qI = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = qI
	qJ = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[200])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = qJ
	qK = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[201])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = qK
	qL = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[202])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = qL
	qM = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = qM
	qN = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = qN
	qO = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[205])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = qO
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == fi {
		goto ac
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dQ < 0 {
		goto t
	}
	if dQ == 0 {
		goto ac
	}
	switch l2 {
	case 0:
		goto ad
	case 1:
		goto ae
	case 2:
		goto bw
	default:
	}
bx:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	cN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cN + 40549
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cN + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cN + 29060
	mQ = m.G16
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	mS = m.Env.PyErr_Format(m, mR, cN+106803, b+48)
	a = m.M
t:
	fh = 0
by:
	dP = *(*int32)(unsafe.Add(a, uint32(b+112+fh)))
	if dP == 0 {
		goto u
	}
	lB = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < lB {
		goto u
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = lC
	if lC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
u:
	lD = fh + 4
	if lD != 52 {
		fh = lD
		goto by
	}
	lE = m.G1
	Fn6255(m, lE+40479, 3701, lE+2714)
	a = m.M
	lF = 0
	lG = b
bz:
	m.G0 = lG + 240
	return lF
af:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = lA
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	dO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dO + 40549
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dO + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dO + 29060
	qF = m.G16
	qG = *(*int32)(unsafe.Add(a, uint32(qF)))
	qH = m.Env.PyErr_Format(m, qG, dO+106803, b+80)
	a = m.M
	goto t
g:
	mT = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(b)+148))
	mV = *(*int32)(unsafe.Add(a, uint32(b)+144))
	mW = *(*int32)(unsafe.Add(a, uint32(b)+140))
	mX = *(*int32)(unsafe.Add(a, uint32(b)+136))
	mY = *(*int32)(unsafe.Add(a, uint32(b)+132))
	mZ = *(*int32)(unsafe.Add(a, uint32(b)+128))
	m0 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	q = *(*int32)(unsafe.Add(a, uint32(b)+120))
	o = *(*int32)(unsafe.Add(a, uint32(b)+116))
	c = *(*int32)(unsafe.Add(a, uint32(b)+112))
	m1 = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[171])))
	if m1 == 0 {
		goto ag
	}
	if c != o {
		goto bA
	}
	m2 = m.G1
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[206])))
	d3 = 0
	m4 = m.G12
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	Fn6291(m, m5, m3, d3, d3)
	a = m.M
	V = d3
	W = 3860
c:
	bT = 0
	B = V
	C = b
	D = bT
	E = W
	F = bT
	G = bT
	H = bT
	I = bT
a:
	lk = m.G1
	Fn6255(m, lk+40479, E, lk+2714)
	a = m.M
	ff = 0
	bu = B
	dM = C
	bv = D
	bw = F
	bx = G
	by = H
	bz = I
ah:
	if bw == 0 {
		goto v
	}
	ll = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ll {
		goto v
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = lm
	if lm != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
v:
	if bx == 0 {
		goto w
	}
	ln = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ln {
		goto w
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = lo
	if lo != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
w:
	if bv == 0 {
		goto x
	}
	lp = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < lp {
		goto x
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = lq
	if lq != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
x:
	if by == 0 {
		goto y
	}
	lr = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < lr {
		goto y
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = ls
	if ls != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
y:
	if bz == 0 {
		goto z
	}
	lt = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < lt {
		goto z
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = lu
	if lu != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
z:
	if bu == 0 {
		goto A
	}
	lv = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < lv {
		goto A
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = lw
	if lw != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
A:
	fg = 0
bB:
	dN = *(*int32)(unsafe.Add(a, uint32(dM+112+fg)))
	if dN == 0 {
		goto B
	}
	lx = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < lx {
		goto B
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = ly
	if ly != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
B:
	lz = fg + 4
	if lz != 52 {
		fg = lz
		goto bB
	}
	lF = ff
	lG = dM
	goto bz
ac:
	if l2 != 2 {
		goto bx
	}
	dX = *(*int32)(unsafe.Add(a, uint32(l1)))
	fB = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < fB {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(dX))) = fB + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < fC {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(dY))) = fC + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dY
	ml = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ml != 0 {
		goto bE
	}
	mm = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[154])))
	fD = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < fD {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(dZ))) = fD + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dZ
bE:
	mn = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if mn != 0 {
		goto bG
	}
	mo = m.G5
	fE = *(*int32)(unsafe.Add(a, uint32(mo)))
	if 1073741823 < fE {
		goto bH
	}
	mp = m.G5
	*(*int32)(unsafe.Add(a, uint32(mp))) = fE + 1
bH:
	mq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = mq
bG:
	mr = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if mr != 0 {
		goto bI
	}
	ms = m.G5
	fF = *(*int32)(unsafe.Add(a, uint32(ms)))
	if 1073741823 < fF {
		goto bJ
	}
	mt = m.G5
	*(*int32)(unsafe.Add(a, uint32(mt))) = fF + 1
bJ:
	mu = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = mu
bI:
	mv = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if mv != 0 {
		goto bK
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(cH)+8))
	fG = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < fG {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(d0))) = fG + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d0
bK:
	mw = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if mw != 0 {
		goto bM
	}
	mx = m.G5
	fH = *(*int32)(unsafe.Add(a, uint32(mx)))
	if 1073741823 < fH {
		goto bN
	}
	my = m.G5
	*(*int32)(unsafe.Add(a, uint32(my))) = fH + 1
bN:
	mz = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = mz
bM:
	mA = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if mA != 0 {
		goto bO
	}
	mB = m.G5
	fI = *(*int32)(unsafe.Add(a, uint32(mB)))
	if 1073741823 < fI {
		goto bP
	}
	mC = m.G5
	*(*int32)(unsafe.Add(a, uint32(mC))) = fI + 1
bP:
	mD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = mD
bO:
	mE = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if mE != 0 {
		goto bQ
	}
	mF = m.G5
	fJ = *(*int32)(unsafe.Add(a, uint32(mF)))
	if 1073741823 < fJ {
		goto bR
	}
	mG = m.G5
	*(*int32)(unsafe.Add(a, uint32(mG))) = fJ + 1
bR:
	mH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = mH
bQ:
	mI = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if mI != 0 {
		goto bS
	}
	mJ = m.G26
	fK = *(*int32)(unsafe.Add(a, uint32(mJ)))
	if 1073741823 < fK {
		goto bT
	}
	mK = m.G26
	*(*int32)(unsafe.Add(a, uint32(mK))) = fK + 1
bT:
	mL = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = mL
bS:
	fL = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if fL != 0 {
		d1 = fL
		goto bU
	}
	cM = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	fM = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < fM {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = fM + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cM
	d1 = cM
bU:
	fN = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if fN != 0 {
		d2 = fN
		goto bW
	}
	mM = m.G5
	fO = *(*int32)(unsafe.Add(a, uint32(mM)))
	if 1073741823 < fO {
		goto bX
	}
	mN = m.G5
	*(*int32)(unsafe.Add(a, uint32(mN))) = fO + 1
bX:
	fP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fP
	d2 = fP
bW:
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if fQ != 0 {
		bB = d1
		bC = d2
		bD = fQ
		goto g
	}
	mO = m.G5
	fR = *(*int32)(unsafe.Add(a, uint32(mO)))
	if 1073741823 < fR {
		goto bY
	}
	mP = m.G5
	*(*int32)(unsafe.Add(a, uint32(mP))) = fR + 1
bY:
	fS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fS
	bB = d1
	bC = d2
	bD = fS
	goto g
ad:
	dT = 0
	lI = m.G1
	lJ = Fn6687(m, l3, l1+l2<<2, b+176, dT, b+112, l2, dQ, lI+40549, dT)
	a = m.M
	if lJ < dT {
		goto t
	}
	lK = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if lK != 0 {
		goto bZ
	}
	lL = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[154])))
	fl = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < fl {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = fl + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dU
bZ:
	lM = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if lM != 0 {
		goto b1
	}
	lN = m.G5
	fm = *(*int32)(unsafe.Add(a, uint32(lN)))
	if 1073741823 < fm {
		goto b2
	}
	lO = m.G5
	*(*int32)(unsafe.Add(a, uint32(lO))) = fm + 1
b2:
	lP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = lP
b1:
	lQ = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if lQ != 0 {
		goto b3
	}
	lR = m.G5
	fn = *(*int32)(unsafe.Add(a, uint32(lR)))
	if 1073741823 < fn {
		goto b4
	}
	lS = m.G5
	*(*int32)(unsafe.Add(a, uint32(lS))) = fn + 1
b4:
	lT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = lT
b3:
	lU = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if lU != 0 {
		goto b5
	}
	dV = *(*int32)(unsafe.Add(a, uint32(cH)+8))
	fo = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < fo {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(dV))) = fo + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dV
b5:
	lV = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if lV != 0 {
		goto b7
	}
	lW = m.G5
	fp = *(*int32)(unsafe.Add(a, uint32(lW)))
	if 1073741823 < fp {
		goto b8
	}
	lX = m.G5
	*(*int32)(unsafe.Add(a, uint32(lX))) = fp + 1
b8:
	lY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = lY
b7:
	lZ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if lZ != 0 {
		goto b9
	}
	l4 = m.G5
	fq = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < fq {
		goto ca
	}
	l5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(l5))) = fq + 1
ca:
	l6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l6
b9:
	l7 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if l7 != 0 {
		goto cb
	}
	l8 = m.G5
	fr = *(*int32)(unsafe.Add(a, uint32(l8)))
	if 1073741823 < fr {
		goto cc
	}
	l9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(l9))) = fr + 1
cc:
	ma = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ma
cb:
	mb = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if mb != 0 {
		goto cd
	}
	mc = m.G26
	fs = *(*int32)(unsafe.Add(a, uint32(mc)))
	if 1073741823 < fs {
		goto ce
	}
	md = m.G26
	*(*int32)(unsafe.Add(a, uint32(md))) = fs + 1
ce:
	me = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = me
cd:
	ft = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ft != 0 {
		cJ = ft
		goto cf
	}
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	fu = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < fu {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = fu + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cI
	cJ = cI
cf:
	fv = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if fv != 0 {
		cK = fv
		goto ch
	}
	mf = m.G5
	fw = *(*int32)(unsafe.Add(a, uint32(mf)))
	if 1073741823 < fw {
		goto ci
	}
	mg = m.G5
	*(*int32)(unsafe.Add(a, uint32(mg))) = fw + 1
ci:
	fx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fx
	cK = fx
ch:
	fy = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if fy != 0 {
		cL = fy
		goto cj
	}
	mh = m.G5
	fz = *(*int32)(unsafe.Add(a, uint32(mh)))
	if 1073741823 < fz {
		goto ck
	}
	mi = m.G5
	*(*int32)(unsafe.Add(a, uint32(mi))) = fz + 1
ck:
	fA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fA
	cL = fA
cj:
	if 1 < uint32(l2) {
		bB = cJ
		bC = cK
		bD = cL
		goto g
	}
	mj = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if mj == 0 {
		lA = l2
		goto af
	}
	dW = l2 + 1
	if dW == 2 {
		bB = cJ
		bC = cK
		bD = cL
		goto g
	}
	mk = *(*int32)(unsafe.Add(a, uint32(b+112+dW<<2)))
	if mk == 0 {
		lA = dW
		goto af
	}
	bB = cJ
	bC = cK
	bD = cL
	goto g
ae:
	dS = *(*int32)(unsafe.Add(a, uint32(l1)))
	fk = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < fk {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(dS))) = fk + 1
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dS
	goto ad
bw:
	dR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < fj {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(dR))) = fj + 1
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dR
	goto ae
h:
	li = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < li {
		B = aN
		C = aO
		D = aP
		E = aR
		F = aS
		G = aT
		H = aU
		I = aV
		goto a
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = lj
	if lj != 0 {
		B = aN
		C = aO
		D = aP
		E = aR
		F = aS
		G = aT
		H = aU
		I = aV
		goto a
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	B = aN
	C = aO
	D = aP
	E = aR
	F = aS
	G = aT
	H = aU
	I = aV
	goto a
l:
	if aM == 0 {
		goto C
	}
	lg = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < lg {
		goto C
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = lh
	if lh != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
C:
	if cB == 0 {
		B = cy
		C = cz
		D = cA
		E = cC
		F = cD
		G = cE
		H = cF
		I = cG
		goto a
	}
	aN = cy
	aO = cz
	aP = cA
	aQ = cB
	aR = cC
	aS = cD
	aT = cE
	aU = cF
	aV = cG
	goto h
ai:
	le = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < le {
		cy = dB
		cz = dC
		cA = dD
		cB = dE
		cC = dF
		cD = dG
		cE = dH
		cF = dI
		cG = dK
		aM = dL
		goto l
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = lf
	if lf != 0 {
		cy = dB
		cz = dC
		cA = dD
		cB = dE
		cC = dF
		cD = dG
		cE = dH
		cF = dI
		cG = dK
		aM = dL
		goto l
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
	cy = dB
	cz = dC
	cA = dD
	cB = dE
	cC = dF
	cD = dG
	cE = dH
	cF = dI
	cG = dK
	aM = dL
	goto l
m:
	if cv == 0 {
		cy = cn
		cz = co
		cA = cp
		cB = cq
		cC = cr
		cD = cs
		cE = ct
		cF = cu
		cG = cw
		aM = cx
		goto l
	}
	dB = cn
	dC = co
	dD = cp
	dE = cq
	dF = cr
	dG = cs
	dH = ct
	dI = cu
	dJ = cv
	dK = cw
	dL = cx
	goto ai
i:
	lc = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < lc {
		cn = aB
		co = b
		cp = aD
		cq = aE
		cr = aF
		cs = aG
		ct = aH
		cu = aI
		cv = aJ
		cw = aK
		cx = aL
		goto m
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ld
	if ld != 0 {
		cn = aB
		co = b
		cp = aD
		cq = aE
		cr = aF
		cs = aG
		ct = aH
		cu = aI
		cv = aJ
		cw = aK
		cx = aL
		goto m
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	cn = aB
	co = b
	cp = aD
	cq = aE
	cr = aF
	cs = aG
	ct = aH
	cu = aI
	cv = aJ
	cw = aK
	cx = aL
	goto m
e:
	lb = 0
	aB = bl
	aC = bm
	aD = bn
	aE = lb
	aF = bo
	aG = bp
	aH = bq
	aI = br
	aJ = bs
	aK = bt
	aL = lb
	goto i
d:
	la = 0
	bl = la
	bm = ae
	bn = af
	bo = ag
	bp = ah
	bq = ai
	br = aj
	bs = la
	bt = ak
	goto e
aj:
	k9 = 0
	B = k9
	C = b
	D = f
	E = 3888
	F = g
	G = h
	H = i
	I = k9
	goto a
ak:
	ae = w
	af = f
	ag = 3904
	ah = g
	ai = h
	aj = i
	ak = l
	goto d
j:
	if bb == 0 {
		cn = ba
		co = b
		cp = bc
		cq = bd
		cr = be
		cs = bf
		ct = bg
		cu = bh
		cv = bi
		cw = bj
		cx = bk
		goto m
	}
	aB = ba
	aC = bb
	aD = bc
	aE = bd
	aF = be
	aG = bf
	aH = bg
	aI = bh
	aJ = bi
	aK = bj
	aL = bk
	goto i
D:
	k7 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < k7 {
		ba = cb
		bb = cc
		bc = cd
		bd = ce
		be = cf
		bf = cg
		bg = ch
		bh = ci
		bi = cj
		bj = ck
		bk = cm
		goto j
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = k8
	if k8 != 0 {
		ba = cb
		bb = cc
		bc = cd
		bd = ce
		be = cf
		bf = cg
		bg = ch
		bh = ci
		bi = cj
		bj = ck
		bk = cm
		goto j
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
	ba = cb
	bb = cc
	bc = cd
	bd = ce
	be = cf
	bf = cg
	bg = ch
	bh = ci
	bi = cj
	bj = ck
	bk = cm
	goto j
al:
	k5 = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < k5 {
		goto am
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = k6
	if k6 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
am:
	fe = 0
	if fd == fe {
		ba = e3
		bb = e4
		bc = e5
		bd = e6
		be = e7
		bf = e8
		bg = e9
		bh = fa
		bi = fb
		bj = fc
		bk = fe
		goto j
	}
	cb = e3
	cc = e4
	cd = e5
	ce = e6
	cf = e7
	cg = e8
	ch = e9
	ci = fa
	cj = fb
	ck = fc
	cl = fd
	cm = fe
	goto D
an:
	k4 = 0
	aB = k0
	aC = k1
	aD = f
	aE = k2
	aF = k3
	aG = g
	aH = h
	aI = i
	aJ = k4
	aK = l
	aL = k4
	goto i
ao:
	k0 = kZ
	k1 = w
	k2 = T
	k3 = 3903
	goto an
E:
	kY = 0
	e3 = eT
	e4 = eU
	dA = eV
	e5 = eW
	e6 = kY
	e7 = eX
	e8 = eY
	e9 = eZ
	fa = e0
	fb = kY
	fc = e1
	fd = e2
	goto al
k:
	eT = b2
	eU = b3
	eV = b4
	eW = b5
	eX = b6
	eY = b7
	eZ = b8
	e0 = b9
	e1 = ca
	e2 = 0
	goto E
cn:
	pI = *(*int32)(unsafe.Add(a, uint32(w)+4))
	pJ = m.G11
	if pI != pJ {
		goto co
	}
	jt = *(*int32)(unsafe.Add(a, uint32(w)+16))
	dg = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if jt <= dg {
		goto ap
	}
	if dg <= jt>>1 {
		goto ap
	}
	ju = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ju {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ju + 1
cp:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = dg + 1
	pK = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(pK+dg<<2))) = T
n:
	jy = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < jy {
		goto aq
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = jz
	if jz != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aq:
	jA = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < jA {
		goto ar
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = jB
	if jB != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ar:
	jC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jC {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = jC + 1
cq:
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = di
	pO = m.G1
	pP = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c
	dj = m.Env.PyObject_VectorcallMethod(m, pP, b+176, int32(-2147483647), di)
	a = m.M
	jD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jD {
		goto as
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = jE
	if jE != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
as:
	if dj != 0 {
		goto cr
	}
	B = di
	C = b
	D = f
	E = 3906
	F = g
	G = h
	H = i
	I = l
	goto a
F:
	bW = 0
	if c7 == bW {
		ba = bW
		bb = c6
		bc = c8
		bd = c9
		be = da
		bf = db
		bg = dc
		bh = dd
		bi = de
		bj = df
		bk = bW
		goto j
	}
	e3 = bW
	e4 = c6
	dA = c7
	e5 = c8
	e6 = c9
	e7 = da
	e8 = db
	e9 = dc
	fa = dd
	fb = de
	fc = df
	fd = bW
	goto al
o:
	iJ = m.G1
	pk = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[155])))
	ex = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[208])))
	pl = *(*int32)(unsafe.Add(a, uint32(ex)+12))
	bU = m.Env.X_PyDict_GetItem_KnownHash(m, pk, ex, pl)
	a = m.M
	if bU == 0 {
		goto cs
	}
	iK = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < iK {
		X = bU
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = iK + 1
	X = bU
at:
	pp = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(pp)+uint32(_consts[209])))
	pq = *(*int32)(unsafe.Add(a, uint32(X)+4))
	iO = *(*int32)(unsafe.Add(a, uint32(pq)+72))
	if iO == 0 {
		goto ct
	}
	pr = m.T0[iO].(func(*base.Module, int32, int32) int32)(m, X, iN)
	a = m.M
	Y = pr
cu:
	if Y != 0 {
		goto cv
	}
	c5 = 0
	dB = c5
	dC = b
	dD = f
	dE = c5
	dF = 3888
	dG = g
	dH = h
	dI = i
	dJ = X
	dK = c5
	dL = c5
	goto ai
G:
	c4 = 0
	f = c4
	g = c4
	h = c4
	i = c4
	goto o
H:
	at = 0
	c6 = at
	c7 = eu
	c8 = at
	c9 = ev
	da = ew
	db = at
	dc = at
	dd = at
	de = at
	df = at
	goto F
ag:
	ng = m.G26
	if q == ng {
		goto au
	}
	nh = m.G14
	if q == nh {
		goto au
	}
	ni = m.G5
	if q != ni {
		goto cw
	}
au:
	nj = m.G26
	f5 = base.B2i32(q == nj)
cx:
	if f5 == 0 {
		goto cy
	}
	nk = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[171])))
	if nl == 0 {
		goto G
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < f6 {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = f6 + 1
cz:
	f7 = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = nm
	nn = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = q
	f8 = 0
	P = m.Env.PyObject_VectorcallMethod(m, nn, b+176, int32(-2147483646), f8)
	a = m.M
	f9 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < f9 {
		goto av
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ga
	if ga != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
av:
	gb = 3869
	if P == 0 {
		V = f8
		W = gb
		goto c
	}
	no = m.G26
	if P == no {
		goto aw
	}
	np = m.G14
	if P == np {
		goto aw
	}
	nq = m.G5
	if P != nq {
		goto cA
	}
aw:
	nr = m.G26
	iv = base.B2i32(P == nr)
cB:
	iw = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < iw {
		goto ax
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ix
	if ix != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ax:
	if iv != 0 {
		goto cC
	}
	o4 = m.G1
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[174])))
	es = 0
	o6 = m.G12
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	Fn6291(m, o7, o5, es, es)
	a = m.M
	V = es
	W = gb
	goto c
bA:
	fT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fT {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = fT + 1
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = c
	m6 = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = o
	fU = 0
	O = m.Env.PyObject_VectorcallMethod(m, m7, b+176, int32(-2147483646), fU)
	a = m.M
	fV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fV {
		goto ay
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fW
	if fW != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ay:
	fX = 3864
	if O == 0 {
		V = fU
		W = fX
		goto c
	}
	m8 = m.G26
	if O == m8 {
		goto az
	}
	m9 = m.G14
	if O == m9 {
		goto az
	}
	na = m.G5
	if O != na {
		goto cE
	}
az:
	nb = m.G26
	f0 = base.B2i32(O == nb)
cF:
	f1 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < f1 {
		goto aA
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = f2
	if f2 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aA:
	if f0 == 0 {
		goto ag
	}
	nc = m.G1
	nd = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[211])))
	d4 = 0
	ne = m.G12
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	Fn6291(m, nf, nd, d4, d4)
	a = m.M
	V = d4
	W = fX
	goto c
cE:
	fY = 0
	fZ = m.Env.PyObject_IsTrue(m, O)
	a = m.M
	if fY <= fZ {
		f0 = fZ
		goto cF
	}
	eu = O
	ev = fY
	ew = 3864
	goto H
cw:
	f3 = 0
	f4 = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if f3 <= f4 {
		f5 = f4
		goto cx
	}
	V = f3
	W = 3868
	goto c
cy:
	ge = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[155])))
	d5 = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[212])))
	nt = *(*int32)(unsafe.Add(a, uint32(d5)+12))
	bE = m.Env.X_PyDict_GetItem_KnownHash(m, ns, d5, nt)
	a = m.M
	if bE == 0 {
		goto cG
	}
	gf = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < gf {
		Q = bE
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = gf + 1
	Q = bE
aB:
	nx = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[213])))
	ny = *(*int32)(unsafe.Add(a, uint32(o)+4))
	gj = *(*int32)(unsafe.Add(a, uint32(ny)+72))
	if gj == 0 {
		goto cH
	}
	nz = m.T0[gj].(func(*base.Module, int32, int32) int32)(m, o, gi)
	a = m.M
	aW = nz
cI:
	if aW != 0 {
		goto cJ
	}
	cO = 0
	ip = Q
	iq = cO
	ir = 3874
	is = cO
	it = cO
	iu = cO
cK:
	ae = ip
	af = iq
	ag = ir
	ah = is
	ai = it
	aj = iu
	ak = 0
	goto d
cA:
	gc = 0
	gd = m.Env.PyObject_IsTrue(m, P)
	a = m.M
	if gc <= gd {
		iv = gd
		goto cB
	}
	eu = P
	ev = gc
	ew = 3869
	goto H
I:
	V = 0
	W = 3874
	goto c
cG:
	gg = m.Env.PyErr_Occurred(m)
	a = m.M
	if gg == 0 {
		goto cL
	}
	nu = m.G20
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	nw = m.Env.PyErr_GivenExceptionMatches(m, gg, nv)
	a = m.M
	if nw == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cL:
	gh = Fn6258(m, d5)
	a = m.M
	if gh == 0 {
		goto I
	}
	Q = gh
	goto aB
cH:
	nA = m.Env.PyObject_GetAttr(m, o, gi)
	a = m.M
	aW = nA
	goto cI
cJ:
	nB = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	nC = m.G32
	if nB == nC {
		goto cM
	}
	aX = 0
	bF = Q
	gp = b + 180
	gq = -2147483647
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aX
	gr = 0
	J = Fn6235(m, bF, gp, gq, gr)
	a = m.M
	if aX == gr {
		goto J
	}
	gs = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < gs {
		goto J
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = gt
	if gt != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
J:
	gu = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gu {
		goto aC
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = gv
	if gv != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aC:
	gw = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < gw {
		goto aD
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = gx
	if gx != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
aD:
	if J == 0 {
		goto I
	}
	gy = *(*int32)(unsafe.Add(a, uint32(J)+4))
	nD = m.G11
	if gy == nD {
		goto cO
	}
	nE = m.G13
	if gy != nE {
		goto cP
	}
cO:
	gz = *(*int32)(unsafe.Add(a, uint32(J)))
	if gz <= 1073741823 {
		goto cQ
	}
	cT = 0
	j = J
	bG = 0
K:
	cU = 0
	u = cU
	ac = cT
	e = cU
	k = cU
	v = cU
aE:
	if bG != 0 {
		goto cR
	}
	nH = *(*int32)(unsafe.Add(a, uint32(j)+4))
	nI = m.G11
	gG = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if nH != nI {
		goto cS
	}
	if gG <= ac {
		goto p
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ea = *(*int32)(unsafe.Add(a, uint32(nJ+ac<<2)))
	gH = *(*int32)(unsafe.Add(a, uint32(ea)))
	if gH < 1073741824 {
		gJ = gH
		ec = ea
		goto aF
	}
	ed = ea
aG:
	ee = ac + 1
	r = ed
cT:
	gO = *(*int32)(unsafe.Add(a, uint32(r)+4))
	nN = m.G13
	if gO == nN {
		goto cU
	}
	nO = m.G11
	if gO != nO {
		goto cV
	}
	gP = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if gP != 2 {
		bH = gP
		goto aH
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cV = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gR = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < gR {
		gS = gQ
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = gR + 1
	nP = *(*int32)(unsafe.Add(a, uint32(r)+12))
	gS = nP
cW:
	ef = *(*int32)(unsafe.Add(a, uint32(gS)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(ef)))
	if gT <= 1073741823 {
		ei = ef
		g0 = gT
		g1 = cV
		goto aI
	}
	bI = ef
	bJ = cV
aJ:
	g2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < g2 {
		d = bI
		s = bJ
		goto q
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = g3
	if g3 == 0 {
		ha = bI
		hb = r
		hc = bJ
		goto aK
	}
	d = bI
	s = bJ
q:
	if v == 0 {
		goto L
	}
	hd = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hd {
		goto L
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = he
	if he != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
L:
	if u == 0 {
		goto M
	}
	hf = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hf {
		goto M
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hg
	if hg != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
M:
	n0 = m.G5
	if d != n0 {
		goto cX
	}
	n1 = m.G1
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[214])))
	n3 = m.Env.PyObject_GetOptionalAttr(m, s, n2, b+176)
	a = m.M
	if n3 != 0 {
		goto cY
	}
	n4 = m.G5
	hh = *(*int32)(unsafe.Add(a, uint32(n4)))
	if 1073741823 < hh {
		goto cZ
	}
	n5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(n5))) = hh + 1
cZ:
	n6 = m.G5
	a1 = n6
c0:
	if k == 0 {
		goto N
	}
	hL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hL {
		goto N
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hM
	if hM != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
N:
	hN = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[215])))
	oA = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[216])))
	oB = m.Env.PyObject_GetOptionalAttr(m, s, oA, b+176)
	a = m.M
	if oB != 0 {
		goto c1
	}
	hO = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < hO {
		a2 = cZ
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = hO + 1
	a2 = cZ
aL:
	if e != 0 {
		goto c2
	}
	n = a2
	p = a1
b:
	oD = m.G5
	if p == oD {
		u = d
		ac = ee
		e = n
		k = p
		v = s
		goto aE
	}
	oE = m.G26
	if p == oE {
		goto c3
	}
	oF = m.G14
	if p != oF {
		goto c4
	}
c3:
	oG = m.G26
	hU = base.B2i32(p == oG)
c5:
	if hU != 0 {
		u = d
		ac = ee
		e = n
		k = p
		v = s
		goto aE
	}
	bM = 3885
	c0 = 0
	oH = m.G1
	oI = *(*int32)(unsafe.Add(a, uint32(oH)+uint32(_consts[217])))
	R = Fn6228(m, oI)
	a = m.M
	if R == c0 {
		a3 = bM
		a4 = c0
		goto f
	}
	eo = *(*int32)(unsafe.Add(a, uint32(n)+4))
	oJ = m.G33
	if eo != oJ {
		goto c6
	}
	hV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hV {
		U = n
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = hV + 1
	U = n
aM:
	hW = m.G1
	oV = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = oV
	oW = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = oW
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = U
	oX = *(*int32)(unsafe.Add(a, uint32(U)+8))
	hX = *(*int32)(unsafe.Add(a, uint32(U)+16))
	bN = Fn6750(m, b+176, 3, oX+55, hX<<25>>31+int32(uint32(hX)>>2)&7)
	a = m.M
	if bN != 0 {
		goto c7
	}
	hY = 0
	aB = hY
	aC = j
	aD = p
	aE = hY
	aF = 3886
	aG = s
	aH = d
	aI = n
	aJ = R
	aK = c0
	aL = U
	goto i
cM:
	d6 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	d7 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	gk = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < gk {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(d7))) = gk + 1
c8:
	gl = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < gl {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(d6))) = gl + 1
c9:
	gm = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gm {
		goto aN
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gn
	if gn != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aN:
	aX = d7
	bF = d6
	gp = b + 176
	gq = 2
	goto cN
aO:
	io = 0
	b2 = io
	b3 = ih
	b4 = ii
	b5 = ij
	b6 = ik
	b7 = il
	b8 = im
	b9 = in
	ca = io
	goto k
aP:
	if 1073741823 < d9 {
		cT = cQ
		j = cR
		bG = cS
		goto K
	}
	gF = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gF
	if gF != 0 {
		cT = cQ
		j = cR
		bG = cS
		goto K
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	cT = cQ
	j = cR
	bG = cS
	goto K
cP:
	gC = 3874
	gD = 0
	cP = m.Env.PyObject_GetIter(m, J)
	a = m.M
	if cP != 0 {
		goto da
	}
	am = 0
	eT = am
	eU = am
	eV = J
	eW = am
	eX = gC
	eY = gD
	eZ = am
	e0 = am
	e1 = am
	e2 = am
	goto E
cQ:
	gA = gz + 1
	*(*int32)(unsafe.Add(a, uint32(J))) = gA
	gB = 0
	d9 = gA
	cQ = gB
	cR = J
	cS = gB
	goto aP
da:
	nF = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	gE = *(*int32)(unsafe.Add(a, uint32(nF)+112))
	if gE == 0 {
		d8 = 0
		ih = cP
		ii = J
		ij = d8
		ik = gC
		il = gD
		im = d8
		in = d8
		goto aO
	}
	nG = *(*int32)(unsafe.Add(a, uint32(J)))
	d9 = nG
	cQ = -1
	cR = cP
	cS = gE
	goto aP
aQ:
	ic = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ic {
		goto aR
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = id
	if id != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aR:
	o0 = Fn6738(m)
	a = m.M
	if o0 != 0 {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ib
	ie = m.G1
	if an != 0 {
		goto dc
	}
	ig = 29060
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ie + ig
	o1 = m.G34
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)))
	o3 = m.Env.PyErr_Format(m, o2, ie+55889, b+32)
	a = m.M
db:
	bl = 0
	bm = j
	bn = k
	bo = 3874
	bp = v
	bq = u
	br = e
	bs = an
	bt = 0
	goto e
f:
	ae = j
	af = p
	ag = a3
	ah = s
	ai = d
	aj = n
	ak = a4
	goto d
p:
	gM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gM {
		f = k
		g = v
		h = u
		i = e
		goto o
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gN
	if gN != 0 {
		f = k
		g = v
		h = u
		i = e
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = k
	g = v
	h = u
	i = e
	goto o
cR:
	gK = m.T0[bG].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if gK != 0 {
		ee = ac
		r = gK
		goto cT
	}
	gL = m.Env.PyErr_Occurred(m)
	a = m.M
	if gL == 0 {
		goto p
	}
	nK = m.G15
	nL = *(*int32)(unsafe.Add(a, uint32(nK)))
	nM = Fn6292(m, gL, nL)
	a = m.M
	if nM != 0 {
		goto de
	}
	ip = j
	iq = k
	ir = 3874
	is = v
	it = u
	iu = e
	goto cK
aF:
	*(*int32)(unsafe.Add(a, uint32(ec))) = gJ + 1
	ed = ec
	goto aG
cS:
	if gG <= ac {
		goto p
	}
	eb = *(*int32)(unsafe.Add(a, uint32(j+16+ac<<2)))
	gI = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < gI {
		ed = eb
		goto aG
	}
	gJ = gI
	ec = eb
	goto aF
de:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
aK:
	m.Env.X_Py_Dealloc(m, hb)
	a = m.M
	d = ha
	s = hc
	goto q
df:
	g4 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < g4 {
		goto aS
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = g5
	if g5 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aS:
	nX = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(nX)+112))
	an = m.T0[ej].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	if an != 0 {
		goto dg
	}
	ib = 0
	goto aQ
aT:
	ih = j
	ii = r
	ij = k
	ik = 3874
	il = v
	im = u
	in = e
	goto aO
cV:
	K = m.Env.PyObject_GetIter(m, r)
	a = m.M
	if K != 0 {
		goto df
	}
	goto aT
aI:
	*(*int32)(unsafe.Add(a, uint32(ei))) = g0 + 1
	bI = ei
	bJ = g1
	goto aJ
dh:
	cW = *(*int32)(unsafe.Add(a, uint32(r)+16))
	gY = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < gY {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = gY + 1
di:
	eh = *(*int32)(unsafe.Add(a, uint32(r)+20))
	gZ = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741824 <= gZ {
		bI = eh
		bJ = cW
		goto aJ
	}
	ei = eh
	g0 = gZ
	g1 = cW
	goto aI
aH:
	if bH < 3 {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	nQ = m.G1
	nR = m.G34
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	nT = m.Env.PyErr_Format(m, nS, nQ+106887, b)
	a = m.M
	goto aT
cU:
	gU = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if gU == 2 {
		goto dh
	}
	bH = gU
	goto aH
dj:
	eg = 0
	gV = 3874
	if !(eg <= bH) {
		b2 = 0
		b3 = j
		b4 = r
		b5 = k
		b6 = gV
		b7 = v
		b8 = u
		b9 = e
		ca = eg
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bH
	gW = m.G1
	if bH == 1 {
		goto dk
	}
	gX = 29060
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gW + gX
	nU = m.G34
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	nW = m.Env.PyErr_Format(m, nV, gW+55889, b+16)
	a = m.M
	b2 = 0
	b3 = j
	b4 = r
	b5 = k
	b6 = gV
	b7 = v
	b8 = u
	b9 = e
	ca = eg
	goto k
dk:
	gX = 107423
	goto dl
dg:
	bK = m.T0[ej].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	if bK == 0 {
		ib = 1
		goto aQ
	}
	g6 = 0
	nY = m.T0[ej].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	nZ = Fn6741(m, nY, 2)
	a = m.M
	if !(g6 <= nZ) {
		g7 = 0
		cb = g7
		cc = j
		cd = k
		ce = g6
		cf = 3874
		cg = v
		ch = u
		ci = e
		cj = an
		ck = g7
		cl = bK
		cm = K
		goto D
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < g8 {
		d = bK
		s = an
		goto q
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = g9
	if g9 != 0 {
		d = bK
		s = an
		goto q
	}
	ha = bK
	hb = K
	hc = an
	goto aK
O:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	n = em
	p = en
	goto b
cX:
	n8 = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[220])))
	n9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hk = *(*int32)(unsafe.Add(a, uint32(n9)+72))
	if hk == 0 {
		goto dm
	}
	oa = m.T0[hk].(func(*base.Module, int32, int32) int32)(m, d, hj)
	a = m.M
	aY = oa
dn:
	ek = 0
	if aY != 0 {
		goto do
	}
	el = 3878
aU:
	ae = j
	af = k
	ag = el
	ah = s
	ai = d
	aj = e
	ak = ek
	goto d
cY:
	hi = *(*int32)(unsafe.Add(a, uint32(b)+176))
	n7 = m.G5
	if hi != 0 {
		a1 = hi
		goto c0
	}
	ae = j
	af = k
	ag = 3876
	ah = s
	ai = n7
	aj = e
	ak = 0
	goto d
dm:
	ob = m.Env.PyObject_GetAttr(m, d, hj)
	a = m.M
	aY = ob
	goto dn
do:
	hl = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < hl {
		goto aV
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = hm
	if hm != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aV:
	oc = m.G5
	od = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(od)+72))
	if aY == oc {
		goto dp
	}
	oe = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[220])))
	if cX == 0 {
		goto dq
	}
	of = m.T0[cX].(func(*base.Module, int32, int32) int32)(m, d, hn)
	a = m.M
	ao = of
dr:
	if ao != 0 {
		goto ds
	}
	el = 3879
	goto aU
aW:
	hy = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < hy {
		goto aX
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = hz
	if hz != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aX:
	if k == 0 {
		goto P
	}
	hA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hA {
		goto P
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hB
	if hB != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
P:
	ou = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[220])))
	ov = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hD = *(*int32)(unsafe.Add(a, uint32(ov)+72))
	if hD == 0 {
		goto dt
	}
	ow = m.T0[hD].(func(*base.Module, int32, int32) int32)(m, d, hC)
	a = m.M
	ar = ow
du:
	if ar != 0 {
		goto dv
	}
	ae = j
	af = aq
	ag = 3880
	ah = s
	ai = d
	aj = e
	ak = ek
	goto d
dp:
	on = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[214])))
	if cX == 0 {
		goto dw
	}
	oo = m.T0[cX].(func(*base.Module, int32, int32) int32)(m, d, hr)
	a = m.M
	ap = oo
dx:
	if ap != 0 {
		goto dy
	}
	el = 3882
	goto aU
dq:
	og = m.Env.PyObject_GetAttr(m, d, hn)
	a = m.M
	ao = og
	goto dr
ds:
	oh = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[214])))
	oj = m.Env.PyObject_GetOptionalAttr(m, ao, oi, b+176)
	a = m.M
	if oj != 0 {
		goto dz
	}
	ok = m.G5
	ho = *(*int32)(unsafe.Add(a, uint32(ok)))
	if 1073741823 < ho {
		goto dA
	}
	ol = m.G5
	*(*int32)(unsafe.Add(a, uint32(ol))) = ho + 1
dA:
	om = m.G5
	aq = om
	goto aW
dz:
	hp = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if hp != 0 {
		aq = hp
		goto aW
	}
	hq = 0
	b2 = hq
	b3 = j
	b4 = ao
	b5 = k
	b6 = 3879
	b7 = s
	b8 = d
	b9 = e
	ca = hq
	goto k
dw:
	op = m.Env.PyObject_GetAttr(m, d, hr)
	a = m.M
	ap = op
	goto dx
dy:
	if k == 0 {
		goto Q
	}
	hs = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hs {
		goto Q
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ht
	if ht != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Q:
	oq = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[216])))
	or = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hv = *(*int32)(unsafe.Add(a, uint32(or)+72))
	if hv == 0 {
		goto dB
	}
	os = m.T0[hv].(func(*base.Module, int32, int32) int32)(m, d, hu)
	a = m.M
	aZ = os
dC:
	if aZ != 0 {
		goto dD
	}
	ae = j
	af = ap
	ag = 3883
	ah = s
	ai = d
	aj = e
	ak = ek
	goto d
dB:
	ot = m.Env.PyObject_GetAttr(m, d, hu)
	a = m.M
	aZ = ot
	goto dC
dD:
	if e == 0 {
		n = aZ
		p = ap
		goto b
	}
	hw = *(*int32)(unsafe.Add(a, uint32(e)))
	if !(hw <= 1073741823) {
		n = aZ
		p = ap
		goto b
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hx
	if hx != 0 {
		n = aZ
		p = ap
		goto b
	}
	em = aZ
	en = ap
	goto O
dt:
	ox = m.Env.PyObject_GetAttr(m, d, hC)
	a = m.M
	ar = ox
	goto du
dv:
	hE = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[215])))
	oy = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[216])))
	oz = m.Env.PyObject_GetOptionalAttr(m, ar, oy, b+176)
	a = m.M
	if oz != 0 {
		goto dE
	}
	hF = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < hF {
		a0 = cY
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = hF + 1
	a0 = cY
aY:
	hH = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hH {
		goto aZ
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hI
	if hI != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aZ:
	if e != 0 {
		goto dF
	}
	n = a0
	p = aq
	goto b
dE:
	hG = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if hG != 0 {
		a0 = hG
		goto aY
	}
	bL = 0
	cb = bL
	cc = j
	cd = aq
	ce = bL
	cf = 3880
	cg = s
	ch = d
	ci = e
	cj = bL
	ck = bL
	cl = ar
	cm = bL
	goto D
dF:
	hJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if !(hJ <= 1073741823) {
		n = a0
		p = aq
		goto b
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hK
	if hK == 0 {
		em = a0
		en = aq
		goto O
	}
	n = a0
	p = aq
	goto b
c1:
	hP = *(*int32)(unsafe.Add(a, uint32(b)+176))
	oC = m.G5
	if hP != 0 {
		a2 = hP
		goto aL
	}
	ae = j
	af = a1
	ag = 3877
	ah = s
	ai = oC
	aj = e
	ak = 0
	goto d
c2:
	hQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if !(hQ <= 1073741823) {
		n = a2
		p = a1
		goto b
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hR
	if hR != 0 {
		n = a2
		p = a1
		goto b
	}
	em = a2
	en = a1
	goto O
c4:
	hS = 0
	hT = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if hS <= hT {
		hU = hT
		goto c5
	}
	a3 = 3884
	a4 = hS
	goto f
c6:
	oK = m.G27
	if eo != oK {
		goto dG
	}
	oL = m.G27
	oM = *(*int32)(unsafe.Add(a, uint32(oL)+44))
	oN = m.T0[oM].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	c1 = oN
a0:
	if c1 != 0 {
		U = c1
		goto aM
	}
	bl = 0
	bm = j
	bn = p
	bo = 3886
	bp = s
	bq = d
	br = n
	bs = R
	bt = c0
	goto e
dG:
	oO = m.G25
	if eo == oO {
		oP = m.G25
		oQ = *(*int32)(unsafe.Add(a, uint32(oP)+44))
		oR = m.T0[oQ].(func(*base.Module, int32) int32)(m, n)
		a = m.M
		c1 = oR
		goto a0
	}
	oS = m.G1
	oT = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[221])))
	oU = m.Env.PyObject_Format(m, n, oT)
	a = m.M
	c1 = oU
	goto a0
c7:
	hZ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hZ {
		goto a1
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = h0
	if h0 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
a1:
	oY = *(*int32)(unsafe.Add(a, uint32(R)+4))
	oZ = m.G32
	if oY == oZ {
		goto dH
	}
	as = R
	c2 = -2147483647
	bQ = 0
	c3 = b + 236
R:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bN
	bR = Fn6235(m, as, c3, c2, 0)
	a = m.M
	Fn6160(m, bQ)
	a = m.M
	h5 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < h5 {
		goto a2
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = h6
	if h6 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
a2:
	h7 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < h7 {
		goto a3
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = h8
	if h8 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
a3:
	bS = 0
	if bR == bS {
		a3 = bM
		a4 = bS
		goto f
	}
	er = 0
	Fn6291(m, bR, er, er, er)
	a = m.M
	h9 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < h9 {
		a3 = bM
		a4 = bS
		goto f
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = ia
	if ia != 0 {
		a3 = bM
		a4 = bS
		goto f
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
	a3 = bM
	a4 = bS
	goto f
dH:
	bO = *(*int32)(unsafe.Add(a, uint32(R)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(R)+12))
	h1 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < h1 {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = h1 + 1
dI:
	h2 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < h2 {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = h2 + 1
dJ:
	ep = 2
	eq = b + 232
	h3 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < h3 {
		as = bO
		c2 = ep
		bQ = bP
		c3 = eq
		goto R
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = h4
	if h4 != 0 {
		as = bO
		c2 = ep
		bQ = bP
		c3 = eq
		goto R
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	as = bO
	c2 = ep
	bQ = bP
	c3 = eq
	goto R
dc:
	ig = 107423
	goto dd
cC:
	o8 = m.G1
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[171])))
	if o9 == 0 {
		goto G
	}
	iy = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < iy {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = iy + 1
dK:
	iz = m.G1
	pa = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = pa
	pb = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = q
	iA = 0
	S = m.Env.PyObject_VectorcallMethod(m, pb, b+176, int32(-2147483646), iA)
	a = m.M
	iB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < iB {
		goto a4
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = iC
	if iC != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
a4:
	iD = 3870
	if S == 0 {
		V = iA
		W = iD
		goto c
	}
	pc = m.G26
	if S == pc {
		goto a5
	}
	pd = m.G14
	if S == pd {
		goto a5
	}
	pe = m.G5
	if S != pe {
		goto dL
	}
a5:
	pf = m.G26
	iG = base.B2i32(S == pf)
dM:
	iH = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < iH {
		goto a6
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = iI
	if iI != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
a6:
	if iG == 0 {
		goto G
	}
	pg = m.G1
	ph = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[176])))
	et = 0
	pi = m.G12
	pj = *(*int32)(unsafe.Add(a, uint32(pi)))
	Fn6291(m, pj, ph, et, et)
	a = m.M
	V = et
	W = iD
	goto c
dL:
	iE = 0
	iF = m.Env.PyObject_IsTrue(m, S)
	a = m.M
	if iE <= iF {
		iG = iF
		goto dM
	}
	eu = S
	ev = iE
	ew = 3870
	goto H
cs:
	iL = m.Env.PyErr_Occurred(m)
	a = m.M
	if iL == 0 {
		goto dN
	}
	pm = m.G20
	pn = *(*int32)(unsafe.Add(a, uint32(pm)))
	po = m.Env.PyErr_GivenExceptionMatches(m, iL, pn)
	a = m.M
	if po == 0 {
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dN:
	iM = Fn6258(m, ex)
	a = m.M
	if iM == 0 {
		goto aj
	}
	X = iM
	goto at
ct:
	ps = m.Env.PyObject_GetAttr(m, X, iN)
	a = m.M
	Y = ps
	goto cu
cv:
	iP = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < iP {
		goto a7
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = iQ
	if iQ != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
a7:
	pt = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	pu = m.G32
	if pt == pu {
		goto dO
	}
	iV = -2147483648
	iW = b + 176 | 4
	au = 0
	a5 = Y
dP:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = mU
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = mV
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = mW
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = mX
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = mY
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = mZ
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = m0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = au
	pv = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[222])))
	if av == 0 {
		i5 = au
		i6 = a5
		goto dQ
	}
	iX = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < iX {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = iX + 1
dR:
	l = m.Env.PyObject_Vectorcall(m, a5, iW, iV, av)
	a = m.M
	if au == 0 {
		goto S
	}
	iY = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < iY {
		goto S
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = iZ
	if iZ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
S:
	i0 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < i0 {
		goto a8
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = i1
	if i1 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
a8:
	i2 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < i2 {
		goto a9
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = i3
	if i3 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
a9:
	if l != 0 {
		goto dS
	}
	i4 = 0
	i5 = i4
	i6 = i4
dQ:
	eA = 0
	c6 = eA
	c7 = i5
	c8 = f
	c9 = i6
	da = 3888
	db = g
	dc = h
	dd = i
	de = eA
	df = eA
	goto F
dO:
	ey = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	ez = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	iR = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < iR {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(ez))) = iR + 1
dT:
	iS = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < iS {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(ey))) = iS + 1
dU:
	iT = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < iT {
		goto ba
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = iU
	if iU != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ba:
	iV = 1
	iW = b + 176
	au = ez
	a5 = ey
	goto dP
dS:
	pw = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[213])))
	px = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i8 = *(*int32)(unsafe.Add(a, uint32(px)+72))
	if i8 == 0 {
		goto dV
	}
	py = m.T0[i8].(func(*base.Module, int32, int32) int32)(m, c, i7)
	a = m.M
	w = py
dW:
	if w != 0 {
		goto dX
	}
	B = 0
	C = b
	D = f
	E = 3903
	F = g
	G = h
	H = i
	I = l
	goto a
dV:
	pz = m.Env.PyObject_GetAttr(m, c, i7)
	a = m.M
	w = pz
	goto dW
dX:
	i9 = m.G1
	pA = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[155])))
	eB = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[223])))
	pB = *(*int32)(unsafe.Add(a, uint32(eB)+12))
	bV = m.Env.X_PyDict_GetItem_KnownHash(m, pA, eB, pB)
	a = m.M
	if bV == 0 {
		goto dY
	}
	ja = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < ja {
		Z = bV
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = ja + 1
	Z = bV
bb:
	pF = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	pG = m.G32
	if pF == pG {
		goto dZ
	}
	jh = b + 180
	a6 = Z
	ji = -2147483648
	aw = 0
d0:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aw
	pH = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[224])))
	if ax == 0 {
		jr = a6
		js = aw
		goto d1
	}
	jj = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < jj {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = jj + 1
d2:
	T = m.Env.PyObject_Vectorcall(m, a6, jh, ji, ax)
	a = m.M
	if aw == 0 {
		goto T
	}
	jk = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < jk {
		goto T
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = jl
	if jl != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
T:
	jm = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < jm {
		goto bc
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = jn
	if jn != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bc:
	jo = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < jo {
		goto bd
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = jp
	if jp != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bd:
	if T != 0 {
		goto cn
	}
	jq = 0
	jr = jq
	js = jq
d1:
	c6 = w
	c7 = jr
	c8 = f
	c9 = 0
	da = 3904
	db = g
	dc = h
	dd = i
	de = js
	df = l
	goto F
dY:
	jb = m.Env.PyErr_Occurred(m)
	a = m.M
	if jb == 0 {
		goto d3
	}
	pC = m.G20
	pD = *(*int32)(unsafe.Add(a, uint32(pC)))
	pE = m.Env.PyErr_GivenExceptionMatches(m, jb, pD)
	a = m.M
	if pE == 0 {
		goto ak
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d3:
	jc = Fn6258(m, eB)
	a = m.M
	if jc == 0 {
		goto ak
	}
	Z = jc
	goto bb
dZ:
	eC = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	eD = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	jd = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < jd {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(eD))) = jd + 1
d4:
	je = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < je {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(eC))) = je + 1
d5:
	jf = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < jf {
		goto be
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = jg
	if jg != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
be:
	jh = b + 176
	a6 = eC
	ji = 1
	aw = eD
	goto d0
co:
	pM = m.G1
	pN = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = w
	eE = 0
	dh = m.Env.PyObject_VectorcallMethod(m, pN, b+176, int32(-2147483646), eE)
	a = m.M
	if dh == eE {
		kZ = eE
		goto ao
	}
	jw = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < jw {
		goto n
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = jx
	if jx != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
	goto n
ap:
	jv = 0
	pL = m.Env.PyList_Append(m, w, T)
	a = m.M
	if jv <= pL {
		goto n
	}
	kZ = jv
	goto ao
cr:
	jF = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < jF {
		goto bf
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = jG
	if jG != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
bf:
	pQ = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[177])))
	pR = *(*int32)(unsafe.Add(a, uint32(o)+4))
	jI = *(*int32)(unsafe.Add(a, uint32(pR)+72))
	if jI == 0 {
		goto d6
	}
	pS = m.T0[jI].(func(*base.Module, int32, int32) int32)(m, o, jH)
	a = m.M
	x = pS
d7:
	if x != 0 {
		goto d8
	}
	B = di
	C = b
	D = f
	E = 3907
	F = g
	G = h
	H = i
	I = l
	goto a
d6:
	pT = m.Env.PyObject_GetAttr(m, o, jH)
	a = m.M
	x = pT
	goto d7
d8:
	jJ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	pU = m.G11
	if jJ == pU {
		goto d9
	}
	pV = m.G13
	if jJ != pV {
		goto ea
	}
d9:
	jK = *(*int32)(unsafe.Add(a, uint32(x)))
	if jK <= 1073741823 {
		goto eb
	}
	do = 0
	y = x
	bX = 0
U:
	aa = do
	L = 0
V:
	if bX != 0 {
		goto ec
	}
	pY = *(*int32)(unsafe.Add(a, uint32(y)+4))
	pZ = m.G11
	jP = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if pY != pZ {
		goto ed
	}
	if jP <= aa {
		goto r
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	eG = *(*int32)(unsafe.Add(a, uint32(p0+aa<<2)))
	jQ = *(*int32)(unsafe.Add(a, uint32(eG)))
	if jQ < 1073741824 {
		eI = eG
		jS = jQ
		goto bg
	}
	eJ = eG
bh:
	dy = aa + 1
	a9 = eJ
ee:
	if L == 0 {
		goto W
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < kQ {
		goto W
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = kR
	if kR != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
W:
	kS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < kS {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = kS + 1
ef:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = a9
	kT = m.G1
	qD = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = qD
	qE = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c
	dz = m.Env.PyObject_VectorcallMethod(m, qE, b+176, int32(-2147483645), int32(0))
	a = m.M
	kU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < kU {
		goto bi
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = kV
	if kV != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bi:
	if dz != 0 {
		goto eg
	}
	bl = a9
	bm = y
	bn = f
	bo = 3908
	bp = g
	bq = h
	br = i
	bs = 0
	bt = l
	goto e
bj:
	if 1073741823 < eF {
		do = dl
		y = dm
		bX = dn
		goto U
	}
	jO = eF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = jO
	if jO != 0 {
		do = dl
		y = dm
		bX = dn
		goto U
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	do = dl
	y = dm
	bX = dn
	goto U
ea:
	dk = m.Env.PyObject_GetIter(m, x)
	a = m.M
	if dk != 0 {
		goto eh
	}
	aN = 0
	aO = b
	aP = f
	aQ = x
	aR = 3907
	aS = g
	aT = h
	aU = i
	aV = l
	goto h
eb:
	jL = jK + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = jL
	jM = 0
	dl = jM
	dm = x
	eF = jL
	dn = jM
	goto bj
eh:
	pW = *(*int32)(unsafe.Add(a, uint32(dk)+4))
	jN = *(*int32)(unsafe.Add(a, uint32(pW)+112))
	if jN == 0 {
		k0 = 0
		k1 = dk
		k2 = x
		k3 = 3907
		goto an
	}
	pX = *(*int32)(unsafe.Add(a, uint32(x)))
	dl = -1
	dm = dk
	eF = pX
	dn = jN
	goto bj
r:
	jV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < jV {
		goto bk
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = jW
	if jW != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bk:
	p4 = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(p4)+uint32(_consts[178])))
	p5 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	jY = *(*int32)(unsafe.Add(a, uint32(p5)+72))
	if jY == 0 {
		goto ei
	}
	p6 = m.T0[jY].(func(*base.Module, int32, int32) int32)(m, o, jX)
	a = m.M
	z = p6
ej:
	if z != 0 {
		goto ek
	}
	B = L
	C = b
	D = f
	E = 3909
	F = g
	G = h
	H = i
	I = l
	goto a
ec:
	jT = m.T0[bX].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if jT != 0 {
		dy = aa
		a9 = jT
		goto ee
	}
	jU = m.Env.PyErr_Occurred(m)
	a = m.M
	if jU == 0 {
		goto r
	}
	p1 = m.G15
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)))
	p3 = Fn6292(m, jU, p2)
	a = m.M
	if p3 != 0 {
		goto el
	}
	bl = L
	bm = y
	bn = f
	bo = 3907
	bp = g
	bq = h
	br = i
	bs = 0
	bt = l
	goto e
bg:
	*(*int32)(unsafe.Add(a, uint32(eI))) = jS + 1
	eJ = eI
	goto bh
ed:
	if jP <= aa {
		goto r
	}
	eH = *(*int32)(unsafe.Add(a, uint32(y+16+aa<<2)))
	jR = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < jR {
		eJ = eH
		goto bh
	}
	eI = eH
	jS = jR
	goto bg
el:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
ei:
	p7 = m.Env.PyObject_GetAttr(m, o, jX)
	a = m.M
	z = p7
	goto ej
ek:
	jZ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	p8 = m.G11
	if jZ == p8 {
		goto em
	}
	p9 = m.G13
	if jZ != p9 {
		goto en
	}
em:
	j0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if j0 <= 1073741823 {
		goto eo
	}
	dt = 0
	A = z
	bY = 0
X:
	ab = dt
	t = L
Y:
	if bY != 0 {
		goto ep
	}
	qc = *(*int32)(unsafe.Add(a, uint32(A)+4))
	qd = m.G11
	j6 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if qc != qd {
		goto eq
	}
	if j6 <= ab {
		goto s
	}
	qe = *(*int32)(unsafe.Add(a, uint32(A)+12))
	eM = *(*int32)(unsafe.Add(a, uint32(qe+ab<<2)))
	j7 = *(*int32)(unsafe.Add(a, uint32(eM)))
	if j7 < 1073741824 {
		j9 = j7
		eO = eM
		goto bl
	}
	eP = eM
bm:
	dw = ab + 1
	a8 = eP
er:
	if t == 0 {
		goto Z
	}
	kI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < kI {
		goto Z
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = kJ
	if kJ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Z:
	kK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < kK {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = kK + 1
es:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = a8
	kL = m.G1
	qB = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = qB
	qC = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c
	dx = m.Env.PyObject_VectorcallMethod(m, qC, b+176, int32(-2147483645), int32(0))
	a = m.M
	kM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < kM {
		goto bn
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = kN
	if kN != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bn:
	if dx != 0 {
		goto et
	}
	aN = a8
	aO = b
	aP = f
	aQ = A
	aR = 3910
	aS = g
	aT = h
	aU = i
	aV = l
	goto h
bo:
	if 1073741823 < eL {
		dt = dq
		A = dr
		bY = ds
		goto X
	}
	j5 = eL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = j5
	if j5 != 0 {
		dt = dq
		A = dr
		bY = ds
		goto X
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	dt = dq
	A = dr
	bY = ds
	goto X
en:
	j3 = 3909
	eK = 0
	dp = m.Env.PyObject_GetIter(m, z)
	a = m.M
	if dp == eK {
		bl = L
		bm = z
		bn = f
		bo = j3
		bp = g
		bq = h
		br = i
		bs = eK
		bt = l
		goto e
	}
	qa = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	j4 = *(*int32)(unsafe.Add(a, uint32(qa)+112))
	if j4 != 0 {
		goto eu
	}
	aB = L
	aC = z
	aD = f
	aE = dp
	aF = j3
	aG = g
	aH = h
	aI = i
	aJ = eK
	aK = l
	aL = 0
	goto i
eo:
	j1 = j0 + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = j1
	j2 = 0
	dq = j2
	eL = j1
	dr = z
	ds = j2
	goto bo
eu:
	qb = *(*int32)(unsafe.Add(a, uint32(z)))
	dq = -1
	eL = qb
	dr = dp
	ds = j4
	goto bo
s:
	kc = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < kc {
		goto bp
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = kd
	if kd != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bp:
	ke = m.G1
	qi = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[155])))
	eQ = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[229])))
	qj = *(*int32)(unsafe.Add(a, uint32(eQ)+12))
	bZ = m.Env.X_PyDict_GetItem_KnownHash(m, qi, eQ, qj)
	a = m.M
	if bZ == 0 {
		goto ev
	}
	kf = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < kf {
		N = bZ
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = kf + 1
	N = bZ
bq:
	qn = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[158])))
	qo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kj = *(*int32)(unsafe.Add(a, uint32(qo)+72))
	if kj == 0 {
		goto ew
	}
	qp = m.T0[kj].(func(*base.Module, int32, int32) int32)(m, c, ki)
	a = m.M
	ay = qp
ex:
	kk = 0
	if ay != 0 {
		goto ey
	}
	b2 = t
	b3 = kk
	b4 = N
	b5 = f
	b6 = 3912
	b7 = g
	b8 = h
	b9 = i
	ca = l
	goto k
ep:
	ka = m.T0[bY].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if ka != 0 {
		dw = ab
		a8 = ka
		goto er
	}
	kb = m.Env.PyErr_Occurred(m)
	a = m.M
	if kb == 0 {
		goto s
	}
	qf = m.G15
	qg = *(*int32)(unsafe.Add(a, uint32(qf)))
	qh = Fn6292(m, kb, qg)
	a = m.M
	if qh != 0 {
		goto ez
	}
	aN = t
	aO = b
	aP = f
	aQ = A
	aR = 3909
	aS = g
	aT = h
	aU = i
	aV = l
	goto h
bl:
	*(*int32)(unsafe.Add(a, uint32(eO))) = j9 + 1
	eP = eO
	goto bm
eq:
	if j6 <= ab {
		goto s
	}
	eN = *(*int32)(unsafe.Add(a, uint32(A+16+ab<<2)))
	j8 = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < j8 {
		eP = eN
		goto bm
	}
	j9 = j8
	eO = eN
	goto bl
ez:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
ev:
	kg = m.Env.PyErr_Occurred(m)
	a = m.M
	if kg == 0 {
		goto br
	}
	qk = m.G20
	ql = *(*int32)(unsafe.Add(a, uint32(qk)))
	qm = m.Env.PyErr_GivenExceptionMatches(m, kg, ql)
	a = m.M
	if qm != 0 {
		goto eA
	}
	B = t
	C = b
	D = f
	E = 3911
	F = g
	G = h
	H = i
	I = l
	goto a
br:
	kh = Fn6258(m, eQ)
	a = m.M
	if kh != 0 {
		N = kh
		goto bq
	}
	B = t
	C = b
	D = f
	E = 3911
	F = g
	G = h
	H = i
	I = l
	goto a
eA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto br
ew:
	qq = m.Env.PyObject_GetAttr(m, c, ki)
	a = m.M
	ay = qq
	goto ex
ey:
	qr = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[158])))
	qs = *(*int32)(unsafe.Add(a, uint32(o)+4))
	km = *(*int32)(unsafe.Add(a, uint32(qs)+72))
	if km == 0 {
		goto eB
	}
	qt = m.T0[km].(func(*base.Module, int32, int32) int32)(m, o, kl)
	a = m.M
	a7 = qt
eC:
	if a7 != 0 {
		goto eD
	}
	eT = t
	eU = kk
	eV = N
	eW = f
	eX = 3913
	eY = g
	eZ = h
	e0 = i
	e1 = l
	e2 = ay
	goto E
eB:
	qu = m.Env.PyObject_GetAttr(m, o, kl)
	a = m.M
	a7 = qu
	goto eC
eD:
	qv = *(*int32)(unsafe.Add(a, uint32(N)+4))
	qw = m.G32
	if qv == qw {
		goto eE
	}
	ad = 0
	du = -2147483646
	dv = b + 180
	az = N
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ad
	kr = 0
	aA = Fn6235(m, az, dv, du, kr)
	a = m.M
	if ad == kr {
		goto ab
	}
	ks = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ks {
		goto ab
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = kt
	if kt != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ab:
	ku = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ku {
		goto bs
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = kv
	if kv != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bs:
	kw = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < kw {
		goto bt
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = kx
	if kx != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bt:
	ky = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ky {
		goto bu
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = kz
	if kz != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bu:
	if aA != 0 {
		goto eF
	}
	B = t
	C = b
	D = f
	E = 3911
	F = g
	G = h
	H = i
	I = l
	goto a
eE:
	b0 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	kn = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < kn {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = kn + 1
eG:
	ko = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < ko {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = ko + 1
eH:
	eR = 3
	eS = b + 176
	kp = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < kp {
		ad = b1
		du = eR
		dv = eS
		az = b0
		goto aa
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = kq
	if kq != 0 {
		ad = b1
		du = eR
		dv = eS
		az = b0
		goto aa
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	ad = b1
	du = eR
	dv = eS
	az = b0
	goto aa
eF:
	qx = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(qx)+uint32(_consts[158])))
	qy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kB = *(*int32)(unsafe.Add(a, uint32(qy)+76))
	if kB == 0 {
		goto eI
	}
	qz = m.T0[kB].(func(*base.Module, int32, int32, int32) int32)(m, c, kA, aA)
	a = m.M
	kC = qz
eJ:
	if 0 <= kC {
		goto eK
	}
	aN = t
	aO = b
	aP = f
	aQ = aA
	aR = 3911
	aS = g
	aT = h
	aU = i
	aV = l
	goto h
eI:
	qA = m.Env.PyObject_SetAttr(m, c, kA, aA)
	a = m.M
	kC = qA
	goto eJ
eK:
	kD = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < kD {
		goto bv
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = kE
	if kE != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bv:
	kF = m.G5
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	if 1073741823 < kG {
		ff = kF
		bu = t
		dM = b
		bv = f
		bw = g
		bx = h
		by = i
		bz = l
		goto ah
	}
	kH = m.G5
	*(*int32)(unsafe.Add(a, uint32(kH))) = kG + 1
	ff = kH
	bu = t
	dM = b
	bv = f
	bw = g
	bx = h
	by = i
	bz = l
	goto ah
et:
	kO = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < kO {
		ab = dw
		t = a8
		goto Y
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = kP
	if kP != 0 {
		ab = dw
		t = a8
		goto Y
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
	ab = dw
	t = a8
	goto Y
eg:
	kW = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < kW {
		aa = dy
		L = a9
		goto V
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = kX
	if kX != 0 {
		aa = dy
		L = a9
		goto V
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
	aa = dy
	L = a9
	goto V
}
func Fn9916(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if d&1 == 0 {
		g = Fn9920(m, l0)
		a = m.M
		return g
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(b) {
		f = m.Env.PyLong_AsLong(m, l0)
		a = m.M
		return f
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	return e * (1 - b&3)
}
