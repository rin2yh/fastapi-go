//go:build !arm64 && !amd64

package p45

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p44"
	"unsafe"
)

func Fn408(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, f, h, i, d int32
	b = 0
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == b {
		d = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		d = b
		goto a
	}
	g = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[0])))
	if l1 == 0 {
		goto b
	}
	h = m.Env.PyDict_SetItem(m, c, f, l1)
	a = m.M
	return h
a:
	return d
b:
	i = m.Env.PyDict_Pop(m, c, f, int32(0))
	a = m.M
	d = i
	goto a
}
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
	lr = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = lr
	pG = *(*int64)(unsafe.Add(a, uint32(eo)+uint32(_consts[2])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bK + 19645
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bK + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bK + 29040
	lu = m.G16
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	lw = m.Env.PyErr_Format(m, lv, bK+106044, b+32)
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
	Fn1914(m, ln+19617, 472, ln+2217)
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cS + 19645
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cS + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cS + 29040
	pD = m.G16
	pE = *(*int32)(unsafe.Add(a, uint32(pD)))
	pF = m.Env.PyErr_Format(m, pE, cS+106044, b+64)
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
	c2 = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[3])))
	ez = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < ez {
		bL = c2
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = ez + 1
	lF = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[3])))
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
	Fn1914(m, k0+19617, ej, k0+2217)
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
	ly = Fn2001(m, l3, ep, b+96, b+88, l2, bJ, lx+19645)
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
	lt = Fn2001(m, l3, ep, b+96, b+88, l2, bJ, ls+19645)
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
	c4 = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[4])))
	eA = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < eA {
		c5 = c4
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = eA + 1
	lI = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[4])))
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
	aX = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[5])))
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
	fF = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[6])))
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
	pg = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[7])))
	dL = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[8])))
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
	j1 = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[9])))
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
	eT = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[10])))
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
	eV = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[11])))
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
	e0 = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[12])))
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
	me = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[13])))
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
	m.Env.PyErr_SetString(m, mo, mm+52899)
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
	m5 = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = m5
	m6 = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[15])))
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
	gz = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[4])))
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
	in = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[16])))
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
	oA = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[17])))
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
	fR = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[10])))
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
	fT = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[11])))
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
	fX = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[12])))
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
	mT = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[13])))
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
	m.Env.PyErr_SetString(m, m3, m1+52899)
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
	a0 = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[3])))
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
	pf = m.Env.PyErr_Format(m, pe, pc+71107, b+16)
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
	jv = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[10])))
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
	pa = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[18])))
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
	n2 = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[7])))
	dv = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[19])))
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
	hL = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[20])))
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
	ng = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ng
	nh = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[22])))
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
	gJ = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[4])))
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
	no = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[23])))
	if no == 0 {
		goto bc
	}
	gN = 0
	gO = 524
	np = m.G1
	nq = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[4])))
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
	nP = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[24])))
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
	nr = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[7])))
	dk = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[8])))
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
	gU = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[25])))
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
	nD = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[26])))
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
	hb = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[12])))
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
	hf = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[10])))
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
	nN = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[27])))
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
	nZ = m.Env.PyErr_Format(m, nY, nW+71107, b)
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
	oG = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[7])))
	dF = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[8])))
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
	iH = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[28])))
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
	iY = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[12])))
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
	i2 = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[10])))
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
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[27])))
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
	o1 = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = o1
	o2 = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[29])))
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
	ki = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[12])))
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
	km = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[10])))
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
	pA = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[27])))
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
	c3 = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[30])))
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
	*(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[30]))) = l0
	bG = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[31]))) = bG
	bY = 0
	if bG != 0 {
		goto aU
	}
	c = b
	d = bY
	e = 1
a:
	pn = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[30])))
	if iy == 0 {
		goto aV
	}
	po = m.G1
	pp = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[31])))
	if d^1|base.B2i32(pp == 0) != 0 {
		bX = iy
		goto aW
	}
	c0 = m.G1
	Fn3396(m, c0+76976, e, c0+2957)
	a = m.M
	iz = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[30])))
	if iz == 0 {
		T = c
		goto g
	}
	bX = iz
aW:
	pq = m.G1
	*(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[30]))) = 0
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
	pw = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[30])))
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
	m.Env.PyErr_SetString(m, iH, iF+105095)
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
	c8 = m.Env.PyImport_AddModuleRef(m, c7+20925)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[32]))) = c8
	if c8 == 0 {
		c = b
		d = bY
		e = 1
		goto a
	}
	c9 = m.G1
	da = m.Env.PyImport_AddModuleRef(m, c9+68205)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[33]))) = da
	if da == 0 {
		c = b
		d = bY
		e = 1
		goto a
	}
	db = 0
	bZ = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[30])))
	iJ = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[32])))
	iK = m.Env.PyObject_SetAttrString(m, iI, bZ+87812, iJ)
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
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b1 + 76981
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b1 + 57452
	dc = b + 64
	iM = m.Env.PyOS_snprintf(m, dc, int32(200), b1+78831, b+32)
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
	*(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[34]))) = df
	if df == 0 {
		c = b
		d = de
		e = 1
		goto a
	}
	dg = 0
	dh = m.G1
	di = m.Env.PyBytes_FromStringAndSize(m, dh+106664, dg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[35]))) = di
	if di == 0 {
		c = b
		d = dg
		e = 1
		goto a
	}
	dj = 0
	dk = m.G1
	dl = m.Env.PyUnicode_FromStringAndSize(m, dk+106664, dj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[36]))) = dl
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
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(iP+275824+b4))))
	aI = dn
	bH = iQ | 65280
	av = b4 + 1
a2:
	if bH&1 == 0 {
		goto a3
	}
	iR = m.G1
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(iR+275824+av))))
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
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(iW+275312+bL))))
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
	dq = iT + 275824 + av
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
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(iU+275824+av+2))))
	b6 = av + 3
	bI = iV
	b7 = a5<<7&16256 + b5
	goto G
a6:
	pk = m.G1
	pl = m.G6
	pm = *(*int32)(unsafe.Add(a, uint32(pl)))
	m.Env.PyErr_SetString(m, pm, pk+77335)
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
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(dy+275744+bO+80))))
	dA = m.Env.PyBytes_FromStringAndSize(m, a4+cc, dz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dy+931892+bO+720))) = dA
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
	*(*int32)(unsafe.Add(a, uint32(iZ+931892+bL+212))) = bN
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
	i1 = *(*int32)(unsafe.Add(a, uint32(i0+931892+cf)))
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
	*(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[37]))) = dJ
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
	dM = Fn3380(m, 0, dL+750608, a6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[38]))) = dM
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
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[38])))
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
	ja = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[38])))
	dQ = Fn3380(m, ja, cg+750696, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[39]))) = dQ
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
	jd = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[40])))
	if jd == 0 {
		goto bk
	}
	ch = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[30])))
	jf = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[41])))
	jg = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[42])))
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
	jj = m.Env.PyDict_GetItemString(m, ci, ji+76981)
	a = m.M
	if jj != 0 {
		goto bl
	}
	dR = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[30])))
	jl = m.Env.PyDict_SetItemString(m, ci, dR+76981, jk)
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
	jw = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[43])))
	cj = 0
	aJ = Fn3390(m, jw, cj, cj)
	a = m.M
	if aJ == cj {
		goto d
	}
	dS = 0
	dT = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[31])))
	jy = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[43])))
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
	jB = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[44])))
	aK = Fn3390(m, jB, ck, ck)
	a = m.M
	if aK == 0 {
		c = b
		d = dW
		e = 2
		goto a
	}
	dX = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[31])))
	jD = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[44])))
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
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[45])))
	aL = Fn3390(m, jG, bP, bP)
	a = m.M
	if aL == 0 {
		c = b
		d = dW
		e = 3
		goto a
	}
	d0 = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[31])))
	jI = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[45])))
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
	jK = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jK
	cl = 1
	jL = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[47])))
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
	d5 = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[46])))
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
	jO = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[31])))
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
	jQ = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jQ
	jR = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jR
	jS = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[50])))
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
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[49])))
	bQ = 5
	ed = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[48])))
	aN = Fn3391(m, I, ed)
	a = m.M
	if aN == 0 {
		aE = I
		aF = bQ
		goto h
	}
	ee = 0
	jT = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[31])))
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
	jX = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[31])))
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
	jZ = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jZ
	cn = 1
	j0 = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[52])))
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
	eo = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[51])))
	aP = Fn3391(m, ax, eo)
	a = m.M
	if aP == 0 {
		aE = ax
		aF = en
		goto h
	}
	ep = 0
	j2 = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[31])))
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
	px = *(*int64)(unsafe.Add(a, uint32(a7)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = px
	j5 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j5
	py = *(*int64)(unsafe.Add(a, uint32(a7)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = py
	pz = *(*int64)(unsafe.Add(a, uint32(a7)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = pz
	eu = 7
	j6 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[44])))
	aQ = Fn3390(m, j6, b+64, eu)
	a = m.M
	if aQ == 0 {
		c = b
		d = cn
		e = eu
		goto a
	}
	bR = m.G1
	pA = *(*int64)(unsafe.Add(a, uint32(bR)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = pA
	j7 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j7
	pB = *(*int64)(unsafe.Add(a, uint32(bR)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = pB
	pC = *(*int64)(unsafe.Add(a, uint32(bR)+uint32(_consts[56])))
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
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[31])))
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
	kb = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = kb
	eC = 1
	kc = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[58])))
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
	eE = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[57])))
	aS = Fn3391(m, ay, eE)
	a = m.M
	if aS == 0 {
		aE = ay
		aF = eD
		goto h
	}
	eF = 0
	ke = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[31])))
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
	kh = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = kh
	eL = 1
	ki = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[60])))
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
	eN = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[59])))
	aT = Fn3391(m, az, eN)
	a = m.M
	if aT == 0 {
		aE = az
		aF = eM
		goto h
	}
	eO = 0
	kk = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[31])))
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
	kn = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = kn
	eU = 1
	ko = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[62])))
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
	kq = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[61])))
	aU = Fn3391(m, aA, kq)
	a = m.M
	if aU == 0 {
		aE = aA
		aF = eV
		goto h
	}
	eW = 0
	eX = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[31])))
	ks = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[63])))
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
	ku = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ku
	n = 1
	kv = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[65])))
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
	e4 = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[64])))
	aV = Fn3391(m, aB, e4)
	a = m.M
	if aV == 0 {
		aE = aB
		aF = e3
		goto h
	}
	e5 = 0
	kx = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[31])))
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
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[55])))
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
	kD = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[66])))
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
	kE = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[31])))
	kF = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[66])))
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
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[44])))
	U = Fn3392(m, kI)
	a = m.M
	if U == 0 {
		c = b
		d = n
		e = 26
		goto a
	}
	kJ = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[67])))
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
	kO = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[43])))
	V = Fn3392(m, kO)
	a = m.M
	if V == 0 {
		f = 27
		g = 0
		h = r
		goto b
	}
	kP = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[68])))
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
	kU = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[43])))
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
	fp = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[57])))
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
	kZ = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[31])))
	k0 = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[69])))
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
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[63])))
	X = Fn3392(m, k3)
	a = m.M
	if X == 0 {
		c = b
		d = n
		e = 31
		goto a
	}
	k4 = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[70])))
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
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[71])))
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
	le = m.Env.PyErr_Format(m, ld, lb+71107, b)
	a = m.M
	cX = Y
	goto l
bD:
	lf = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[72])))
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
	lk = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[31])))
	ll = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[73])))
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
	lo = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[49])))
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
	lw = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[46])))
	aD = Fn3392(m, lw)
	a = m.M
	if aD == 0 {
		f = 40
		g = cs
		h = o
		goto b
	}
	lx = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[46])))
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
	lA = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[31])))
	lB = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[74])))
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
	lE = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[74])))
	aa = Fn3392(m, lE)
	a = m.M
	if aa == 0 {
		c = b
		d = n
		e = 43
		goto a
	}
	lF = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[75])))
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
	lM = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[31])))
	lN = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[76])))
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
	lP = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[77])))
	lQ = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[78])))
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
	lS = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[79])))
	lT = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[80])))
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
	lV = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[81])))
	lW = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[82])))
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
	lY = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[83])))
	lZ = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[84])))
	l1 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[31])))
	l2 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[85])))
	ac = Fn3395(m, a9+750368, lY, lZ, l1, l2)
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
	l4 = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[31])))
	l5 = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[83])))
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
	l7 = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[86])))
	l8 = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[87])))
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
	ma = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[81])))
	mb = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[88])))
	mc = m.Env.PyDict_SetItem(m, u, ma, mb)
	a = m.M
	if mc < cw {
		f = cv
		g = cw
		h = u
		goto b
	}
	bb = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[89])))
	me = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[84])))
	mf = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[31])))
	mg = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[90])))
	ad = Fn3395(m, bb+750384, md, me, mf, mg)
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
	mi = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[31])))
	mj = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[89])))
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
	ml = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[86])))
	mm = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[87])))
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
	mo = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[81])))
	mp = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[88])))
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
	mr = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[91])))
	ms = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[84])))
	mt = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[31])))
	mu = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[92])))
	ae = Fn3395(m, bd+750400, mr, ms, mt, mu)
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
	mw = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[31])))
	mx = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[91])))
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
	mz = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[93])))
	mA = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[78])))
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
	mC = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[81])))
	mD = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[88])))
	mE = m.Env.PyDict_SetItem(m, w, mC, mD)
	a = m.M
	if mE < cA {
		f = cz
		g = cA
		h = w
		goto b
	}
	bf = m.G1
	mF = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[94])))
	mG = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[84])))
	mH = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[31])))
	mI = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[95])))
	af = Fn3395(m, bf+750416, mF, mG, mH, mI)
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
	mK = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[31])))
	mL = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[94])))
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
	mN = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[86])))
	mO = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[87])))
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
	mQ = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[81])))
	mR = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[88])))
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
	mT = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[96])))
	mU = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[84])))
	mV = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[31])))
	mW = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[97])))
	ag = Fn3395(m, bh+750432, mT, mU, mV, mW)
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
	mY = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[31])))
	mZ = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[96])))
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
	m1 = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[86])))
	m2 = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[87])))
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
	m4 = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[81])))
	m5 = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[88])))
	m6 = m.Env.PyDict_SetItem(m, y, m4, m5)
	a = m.M
	if m6 < cE {
		f = cD
		g = cE
		h = y
		goto b
	}
	bj = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[98])))
	m8 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[84])))
	m9 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[31])))
	na = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[99])))
	ah = Fn3395(m, bj+750448, m7, m8, m9, na)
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
	nc = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[31])))
	nd = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[98])))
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
	nf = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[86])))
	ng = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[78])))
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
	ni = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[81])))
	nj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[88])))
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
	nl = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[100])))
	nm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[84])))
	nn = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[31])))
	no = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[101])))
	ai = Fn3395(m, bl+750464, nl, nm, nn, no)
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
	nq = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[31])))
	nr = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[100])))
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
	nt = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[86])))
	nu = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[87])))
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
	nw = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[81])))
	nx = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[88])))
	ny = m.Env.PyDict_SetItem(m, A, nw, nx)
	a = m.M
	if ny < cI {
		f = cH
		g = cI
		h = A
		goto b
	}
	bn = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[102])))
	nA = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[84])))
	nB = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[31])))
	nC = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[103])))
	aj = Fn3395(m, bn+750480, nz, nA, nB, nC)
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
	nE = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[31])))
	nF = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[102])))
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
	nH = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[86])))
	nI = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[78])))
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
	nK = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[81])))
	nL = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[88])))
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
	nN = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[104])))
	nO = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[84])))
	nP = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[31])))
	nQ = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[105])))
	ak = Fn3395(m, bp+750496, nN, nO, nP, nQ)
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
	nS = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[31])))
	nT = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[104])))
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
	nV = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[86])))
	nW = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[78])))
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
	nY = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[81])))
	nZ = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[88])))
	n0 = m.Env.PyDict_SetItem(m, C, nY, nZ)
	a = m.M
	if n0 < cM {
		f = cL
		g = cM
		h = C
		goto b
	}
	br = m.G1
	n1 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[106])))
	n2 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[84])))
	n3 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[31])))
	n4 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[107])))
	al = Fn3395(m, br+750512, n1, n2, n3, n4)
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
	n6 = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[31])))
	n7 = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[106])))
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
	n9 = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[86])))
	oa = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[78])))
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
	oc = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[81])))
	od = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[88])))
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
	of = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[108])))
	og = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[84])))
	oh = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[31])))
	oi = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[109])))
	am = Fn3395(m, bt+750528, of, og, oh, oi)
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
	ok = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[31])))
	ol = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[108])))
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
	on = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[86])))
	oo = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[78])))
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
	oq = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[81])))
	or = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[88])))
	os = m.Env.PyDict_SetItem(m, E, oq, or)
	a = m.M
	if os < cQ {
		f = cP
		g = cQ
		h = E
		goto b
	}
	bv = m.G1
	ot = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[110])))
	ou = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[84])))
	ov = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[31])))
	ow = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[111])))
	an = Fn3395(m, bv+750544, ot, ou, ov, ow)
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
	oy = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[31])))
	oz = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[110])))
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
	oB = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[112])))
	oC = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[78])))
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
	oE = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[81])))
	oF = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[88])))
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
	oH = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[113])))
	oI = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[84])))
	oJ = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[31])))
	oK = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[114])))
	ao = Fn3395(m, bx+750560, oH, oI, oJ, oK)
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
	oM = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[31])))
	oN = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[113])))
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
	oP = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[77])))
	oQ = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[78])))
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
	oS = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[81])))
	oT = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[88])))
	oU = m.Env.PyDict_SetItem(m, G, oS, oT)
	a = m.M
	if oU < cU {
		f = cT
		g = cU
		h = G
		goto b
	}
	bz = m.G1
	oV = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[115])))
	oW = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[84])))
	oX = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[31])))
	oY = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[116])))
	ap = Fn3395(m, bz+750576, oV, oW, oX, oY)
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
	o0 = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[31])))
	o1 = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[115])))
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
	o3 = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[86])))
	o4 = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[78])))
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
	o6 = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[81])))
	o7 = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[88])))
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
	o9 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[117])))
	pa = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[84])))
	pb = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[31])))
	pc = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[118])))
	aq = Fn3395(m, bB+750592, o9, pa, pb, pc)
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
	pe = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[31])))
	pf = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[117])))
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
	ph = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[31])))
	pi = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[119])))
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
	m.Env.PyErr_SetString(m, pu, ps+76976)
	a = m.M
	T = c
	goto g
aX:
	iC = 0
	goto aY
}
func Fn6926(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aT, jP, b, c, jQ, jR, cd, du, jS, jT, jU, dv, jV, ce, jW, aU int32
	var dw, dx, jX, jY, jZ, dy, cf, cg, ch, dz, ci, cj, ck, cl, dA, dB int32
	var dC, dD, dE, j0, j1, dF, j2, cm, cn, co, dG, dH, dI, W, j3, j4 int32
	var bu, cp, dJ, dK, dL, dM, dN, aV, ax, dO, j5, dP, dQ, dR, dS, dT int32
	var dU, dV, dW, dX, j6, cq, j7, aW, dY, dZ, j8, j9, ka, d0, ag, kb int32
	var d1, d2, d3, kc, d4, cr, kd, d5, ke, kf, ay, aX, kg, d6, d7, kh int32
	var d8, cs, ki, d9, kj, kk, ct, kl, ea, cu, km, eb, kn, ko, cv, kp int32
	var ec, cw, kq, ed, kr, ks, cx, kt, ee, cy, ku, ef, kv, kw, cz, kx int32
	var cA, eg, ky, kz, eh, kA, ei, cB, kB, ej, kC, kD, cC, cD, kE, ek int32
	var cE, kF, el, kG, kH, cF, kI, em, cG, kJ, en, kK, kL, cH, eo, ah int32
	var ep, kM, kN, kO, ai, eq, kP, kQ, j, er, es, et, eu, ev, kR, kS int32
	var ew, ex, cI, ey, kT, cJ, bv, ez, kU, eA, bw, eB, eC, aY, kV, kW int32
	var kX, kY, eD, eE, eF, kZ, k0, k1, bx, eG, aZ, eH, a0, eI, a1, a2 int32
	var a3, eJ, eK, r, eL, eM, k2, k3, by, aj, a4, k4, a5, k5, k6, k7 int32
	var eN, eO, eP, eQ, eR, eS, a6, a7, a8, bz, k8, k9, X, la, eT, lb int32
	var eU, lc, ld, ak, eV, eW, eX, le, eY, eZ, e0, e1, lf, lg, lh, li int32
	var H, e2, lj, lk, bA, a9, e3, e4, e5, e6, e7, ll, e8, cK, e9, lm int32
	var fa, fb, ln, lo, Y, lp, lq, cL, cM, fc, fd, fe, ff, cN, ba, fg int32
	var fh, lr, ls, fi, bb, fj, fk, fl, fm, fn, lt, lu, I, fo, bB, lv int32
	var lw, J, lx, fp, cO, ly, fq, lz, lA, az, lB, lC, cP, cQ, fr, fs int32
	var ft, fu, fv, bc, cR, fw, lD, K, fx, fy, fz, fA, fB, fC, lE, fD int32
	var lF, aA, fE, fF, cS, lG, lH, aB, fG, fH, lI, lJ, bC, cT, fI, fJ int32
	var fK, fL, fM, fN, bd, bD, lK, lL, al, fO, be, fP, fQ, fR, fS, fT int32
	var fU, fV, fW, fX, fY, lM, lN, Z, lO, fZ, lP, f0, lQ, lR, am, f1 int32
	var f2, cU, f3, lS, f4, f5, f6, f7, bf, lT, lU, lV, lW, cV, f8, f9 int32
	var lX, ga, cW, lY, gb, lZ, l3, z, l4, l5, l6, l7, gc, gd, E, F int32
	var cX, ge, gf, gg, gh, gi, gj, bg, gk, l8, l9, ma, mb, mc, md, me int32
	var an, gl, mf, mg, ao, gm, gn, mh, mi, aC, gp, cY, mj, mk, L, ml int32
	var mm, bE, cZ, gq, gr, gs, gt, c0, bh, gu, gv, c1, bi, gw, gx, gy int32
	var gz, gA, gB, mn, c2, bj, ap, gC, gD, mo, c3, aq, mp, gE, c4, gF int32
	var c5, gG, mq, aD, aE, aF, gH, mr, gI, c6, ms, gJ, mt, mu, A, c7 int32
	var gK, mv, mw, mx, aG, gL, c8, gM, gN, gO, gP, gQ, gR, my, bF, gS int32
	var gT, aH, l, n, o, p, mz, gU, mA, gV, mB, mC, ar, gW, gX, mD int32
	var mE, gY, c9, mF, gZ, mG, mH, N, mI, g0, da, mJ, g1, mK, mL, g2 int32
	var g3, g4, mM, g5, db, mN, g6, mO, mP, O, bk, mQ, g7, mR, g8, mS int32
	var mT, q, g9, ha, hb, mU, hc, dc, mV, hd, mW, mX, P, dd, mY, he int32
	var mZ, hf, m0, m1, Q, hg, hh, m2, hi, m3, hj, m4, m5, as, aI, hk int32
	var hl, hm, hn, ho, hp, hq, hr, m6, m7, bl, hs, ht, hu, hv, hw, hx int32
	var hy, hz, hA, de, df, hB, m8, R, m9, na, bG, bH, hC, hD, hE, hF int32
	var bm, aJ, hG, hH, nb, nc, nd, hI, aK, hJ, hK, hL, hM, hN, hO, hP int32
	var hQ, bI, hR, hS, dg, hT, hU, bn, bo, bp, bq, hV, hW, hX, hY, hZ int32
	var h0, h1, h2, bJ, bK, h3, h4, h5, h6, g, h, f, i, k, bL, h7 int32
	var h8, bM, h9, ia, ib, ne, nf, ng, aL, nh, ic, ni, nj, nk, id, nl int32
	var nm, nn, no, at, ie, ig, ih, ii, ij, ik, il, np, im, nq, nr, in int32
	var ns, G, aa, br, aM, ab, nt, nu, nv, nw, nx, dh, io, ip, ny, nz int32
	var nA, nB, di, S, aN, T, iq, bN, ir, is, it, iu, bs, bO, iv, iw int32
	var bP, ix, iy, iz, bQ, iA, iB, iC, bR, iD, iE, iF, bS, iG, iH, iI int32
	var iJ, iK, iL, iM, aO, dj, dk, iN, iO, bT, iP, nC, nD, nE, dl, nF int32
	var nG, aP, iQ, iR, iS, iT, dm, iU, iV, iW, iX, nH, iY, iZ, s, nI int32
	var nJ, i0, nK, i1, nL, nM, nN, i2, nO, nP, nQ, nR, au, i3, i4, dn int32
	var i5, i6, i7, i8, i9, nS, bU, ja, jb, do, dp, dq, jc, ac, jd, je int32
	var nT, jf, jg, bt, av, jh, ji, jj, jk, aQ, jl, jm, jn, jo, bV, bW int32
	var jp, jq, jr, dr, ds, js, jt, ju, nU, nV, nW, nX, nY, bX, bY, bZ int32
	var b0, b1, b2, dt, jv, jw, d, e, B, C, D, jx, b3, b4, b5, b6 int32
	var b7, b8, b9, jy, jz, jA, jB, u, v, w, t, x, y, ca, jC, jD int32
	var jE, jF, aw, aR, ad, U, aS, cb, jG, jH, jI, jJ, nZ, jK, V, ae int32
	var af, n0, jL, jM int32
	var jN, jO, cc int64
	_, _, _ = kY, k1, nY
	aT = 0
	jP = m.G0
	b = jP - 96
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aT
	jQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch jQ {
	case 0:
		goto bp
	case 1:
		goto bq
	case 2:
		goto br
	case 3:
		goto bs
	case 4:
		goto bt
	case 5:
		goto bu
	case 6:
		goto bv
	default:
		jL = b
		jM = aT
	}
bw:
	m.G0 = jL + 96
	return jM
f:
	n0 = *(*int32)(unsafe.Add(a, uint32(af)+92))
	jL = af
	jM = n0
	goto bw
e:
	*(*int32)(unsafe.Add(a, uint32(V)+56)) = -1
	Fn6268(m, V)
	a = m.M
	af = ae
	goto f
i:
	cb = *(*int32)(unsafe.Add(a, uint32(ad)+80))
	if cb == 0 {
		goto o
	}
	jG = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < jG {
		goto o
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = jH
	if jH != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
o:
	if U == 0 {
		goto p
	}
	jI = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < jI {
		goto p
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = jJ
	if jJ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
p:
	nZ = *(*int32)(unsafe.Add(a, uint32(aR)+88))
	if nZ == 0 {
		V = aw
		ae = ad
		goto e
	}
	Fn6696(m, 0)
	a = m.M
	jK = m.G1
	Fn6255(m, jK+70674, aS, jK+2714)
	a = m.M
	V = aw
	ae = ad
	goto e
d:
	ca = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if ca == 0 {
		goto q
	}
	jC = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < jC {
		goto q
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = jD
	if jD != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
q:
	if w == 0 {
		aw = u
		aR = v
		ad = t
		U = x
		aS = y
		goto i
	}
	jE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < jE {
		aw = u
		aR = v
		ad = t
		U = x
		aS = y
		goto i
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = jF
	if jF != 0 {
		aw = u
		aR = v
		ad = t
		U = x
		aS = y
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	aw = u
	aR = v
	ad = t
	U = x
	aS = y
	goto i
P:
	jB = 0
	u = l0
	v = l1
	w = jB
	t = b
	x = jB
	y = jA
	goto d
Q:
	jy = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < jy {
		u = b3
		v = b4
		w = b5
		t = b6
		x = b8
		y = b9
		goto d
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = jz
	if jz != 0 {
		u = b3
		v = b4
		w = b5
		t = b6
		x = b8
		y = b9
		goto d
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
	u = b3
	v = b4
	w = b5
	t = b6
	x = b8
	y = b9
	goto d
c:
	jx = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if jx == 0 {
		u = l0
		v = l1
		w = B
		t = b
		x = C
		y = D
		goto d
	}
	b3 = l0
	b4 = l1
	b5 = B
	b6 = b
	b7 = jx
	b8 = C
	b9 = D
	goto Q
a:
	B = 0
	C = d
	D = e
	goto c
R:
	d = 0
	e = 2550
	goto a
S:
	dt = 0
	jv = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < jv {
		B = b0
		C = dt
		D = b1
		goto c
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = jw
	if jw != 0 {
		B = b0
		C = dt
		D = b1
		goto c
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	B = b0
	C = dt
	D = b1
	goto c
r:
	bZ = 0
	if bY == bZ {
		B = bZ
		C = bZ
		D = bX
		goto c
	}
	b0 = bZ
	b1 = bX
	b2 = bY
	goto S
s:
	js = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < js {
		goto T
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = jt
	if jt != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
T:
	ju = 2564
	nU = Fn6738(m)
	a = m.M
	if nU != 0 {
		bX = ju
		bY = aj
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dr
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ds
	nV = m.G1
	nW = m.G34
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	nY = m.Env.PyErr_Format(m, nX, nV+55209, b+32)
	a = m.M
	bX = ju
	bY = aj
	goto r
U:
	d = jr
	e = 2565
	goto a
V:
	jk = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < jk {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = jk + 1
bx:
	aQ = m.Env.PyObject_Vectorcall(m, bt, ji, jj, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aQ
	Fn6160(m, jh)
	a = m.M
	jl = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < jl {
		goto W
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = jm
	if jm != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
W:
	jn = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < jn {
		goto X
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = jo
	if jo != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
X:
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bV
	if aQ == bV {
		u = l0
		v = l1
		w = bV
		t = b
		x = bV
		y = e2
		goto d
	}
	bW = 0
	Fn6291(m, aQ, bW, bW, bW)
	a = m.M
	jp = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < jp {
		goto Y
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = jq
	if jq != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	d = bW
	e = 2566
	goto a
Z:
	jA = 2572
	goto P
k:
	jd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = jd
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	if 1073741823 < je {
		goto by
	}
	nT = m.G5
	*(*int32)(unsafe.Add(a, uint32(nT))) = je + 1
by:
	if ac == 0 {
		V = l0
		ae = b
		goto e
	}
	jf = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < jf {
		V = l0
		ae = b
		goto e
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = jg
	if jg != 0 {
		V = l0
		ae = b
		goto e
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	V = l0
	ae = b
	goto e
aa:
	dq = 0
	if 1073741823 < dp {
		ac = dq
		goto k
	}
	jc = dp + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = jc
	if jc != 0 {
		ac = dq
		goto k
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
	ac = dq
	goto k
g:
	if s != 0 {
		goto bz
	}
	nI = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ac = nI
	goto k
ab:
	m.Env.X_Py_Dealloc(m, iZ)
	a = m.M
	s = iY
	goto g
l:
	iW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = iW
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	if 1073741823 < iX {
		V = l0
		ae = b
		goto e
	}
	nH = m.G5
	*(*int32)(unsafe.Add(a, uint32(nH))) = iX + 1
	V = l0
	ae = b
	goto e
t:
	bT = *(*int32)(unsafe.Add(a, uint32(c)+44))
	iP = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < iP {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = iP + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bT
	nC = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nC
	nD = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nD
	nE = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = nE
	dl = 0
	nF = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[120])))
	aP = m.Env.PyObject_VectorcallMethod(m, nG, b+48, int32(-2147483644), dl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aP
	Fn6160(m, bT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dl
	if aP != 0 {
		goto bB
	}
	aw = l0
	aR = l1
	ad = b
	U = dl
	aS = 2587
	goto i
m:
	dj = 0
	dk = 2573
	iN = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < iN {
		d = dj
		e = dk
		goto a
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = iO
	if iO != 0 {
		d = dj
		e = dk
		goto a
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	d = dj
	e = dk
	goto a
bC:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bP == 0 {
		goto u
	}
	ix = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < ix {
		goto u
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = iy
	if iy != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
u:
	iz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = iz
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bQ == iz {
		goto v
	}
	iA = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < iA {
		goto v
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = iB
	if iB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
v:
	iC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = iC
	bR = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bR == iC {
		goto w
	}
	iD = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < iD {
		goto w
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = iE
	if iE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
w:
	iF = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bS = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = br
	iG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iG
	if bS == iG {
		goto x
	}
	iH = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < iH {
		goto x
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = iI
	if iI != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
x:
	if aa == 0 {
		goto y
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < iJ {
		goto y
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = iK
	if iK != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
y:
	if ab == 0 {
		s = aM
		goto g
	}
	iL = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < iL {
		s = aM
		goto g
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = iM
	if iM == 0 {
		iY = aM
		iZ = ab
		goto ab
	}
	s = aM
	goto g
j:
	iq = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bN = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = aN
	if bN == 0 {
		goto z
	}
	ir = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < ir {
		goto z
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = is
	if is != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
z:
	if S == 0 {
		goto A
	}
	it = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < it {
		goto A
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = iu
	if iu != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
A:
	bs = 0
	bO = 2573
	if T == bs {
		d = bs
		e = bO
		goto a
	}
	iv = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < iv {
		d = bs
		e = bO
		goto a
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = iw
	if iw != 0 {
		d = bs
		e = bO
		goto a
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	d = bs
	e = bO
	goto a
B:
	nt = m.G26
	if G == nt {
		goto ac
	}
	nu = m.G14
	if G == nu {
		goto ac
	}
	nv = m.G5
	if G != nv {
		goto bD
	}
ac:
	nw = m.G26
	dh = base.B2i32(G == nw)
bE:
	io = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < io {
		goto ad
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ip
	if ip != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ad:
	if dh < 0 {
		S = aa
		aN = br
		T = ab
		goto j
	}
	if dh != 0 {
		goto bC
	}
	ny = m.Env.PyThreadState_Get(m)
	a = m.M
	nz = *(*int32)(unsafe.Add(a, uint32(b)+80))
	nA = *(*int32)(unsafe.Add(a, uint32(b)+88))
	nB = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn6286(m, ny, nz, nA, nB)
	a = m.M
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = di
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = di
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = di
	S = aa
	aN = br
	T = ab
	goto j
b:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bL == 0 {
		goto C
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < h7 {
		goto C
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = h8
	if h8 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
C:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bM == 0 {
		goto D
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < h9 {
		goto D
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = ia
	if ia != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
D:
	ib = m.G1
	Fn6255(m, ib+70568, k, ib+2714)
	a = m.M
	Fn6697(m, l1, b+80, b+88, b+84)
	a = m.M
	ne = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ne
	nf = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nf
	ng = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ng
	aL = m.Env.PyTuple_FromArray(m, b+48, int32(3))
	a = m.M
	if aL == 0 {
		S = g
		aN = h
		T = i
		goto j
	}
	nh = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ic = *(*int32)(unsafe.Add(a, uint32(nh)+64))
	if ic != 0 {
		goto bF
	}
	ni = m.Env.PyObject_Call(m, f, aL, int32(0))
	a = m.M
	at = ni
ae:
	ie = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ie {
		goto af
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ig
	if ig != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
af:
	ih = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ih {
		goto ag
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ii
	if ii != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ag:
	if at == 0 {
		S = g
		aN = h
		T = i
		goto j
	}
	ij = Fn6701(m, l0, at, b+92)
	a = m.M
	ik = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ik {
		goto ah
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = il
	if il != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ah:
	if ij == 1 {
		goto bG
	}
	if ij != 0 {
		S = g
		aN = h
		T = i
		goto j
	}
	np = *(*int32)(unsafe.Add(a, uint32(b)+92))
	im = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = im
	G = np
	aa = g
	br = h
	aM = im
	ab = i
	goto B
ai:
	m.Env.X_Py_Dealloc(m, h6)
	a = m.M
	g = l
	h = n
	f = o
	i = p
	k = h5
	goto b
aj:
	h3 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < h3 {
		g = l
		h = n
		f = o
		i = p
		k = bJ
		goto b
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = h4
	if h4 != 0 {
		g = l
		h = n
		f = o
		i = p
		k = bJ
		goto b
	}
	h5 = bJ
	h6 = bK
	goto ai
bH:
	h1 = 2585
	h2 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if h2 == 0 {
		g = l
		h = n
		f = o
		i = p
		k = h1
		goto b
	}
	bJ = h1
	bK = h2
	goto aj
ak:
	if bn == 0 {
		goto E
	}
	hV = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < hV {
		goto E
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = hW
	if hW != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
E:
	if bo == 0 {
		goto F
	}
	hX = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < hX {
		goto F
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = hY
	if hY != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
F:
	if bq == 0 {
		s = bp
		goto g
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < hZ {
		s = bp
		goto g
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = h0
	if h0 != 0 {
		s = bp
		goto g
	}
	iY = bp
	iZ = bq
	goto ab
G:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aH
	mz = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[121])))
	mA = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	gV = *(*int32)(unsafe.Add(a, uint32(mA)+72))
	if gV == 0 {
		goto bI
	}
	mB = m.T0[gV].(func(*base.Module, int32, int32) int32)(m, aH, gU)
	a = m.M
	ar = mB
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ar
	if ar != 0 {
		goto bK
	}
	g = l
	h = n
	f = o
	i = p
	k = 2582
	goto b
H:
	gC = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gC {
		goto al
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gD
	if gD != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	mo = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	c3 = mo
bL:
	aq = *(*int32)(unsafe.Add(a, uint32(c3)))
	if aq == 0 {
		goto bM
	}
	mp = m.G5
	if aq != mp {
		goto bN
	}
bM:
	gE = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	if gE != 0 {
		c3 = gE
		goto bL
	}
	c4 = 0
	aD = c4
	aE = c4
	aF = c4
bO:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = c2
	gH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gH
	mr = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[122])))
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ms = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	gJ = *(*int32)(unsafe.Add(a, uint32(ms)+72))
	if gJ == gH {
		goto bP
	}
	mt = m.T0[gJ].(func(*base.Module, int32, int32) int32)(m, c6, gI)
	a = m.M
	A = mt
bQ:
	c7 = 2581
	if A == 0 {
		g = aD
		h = aE
		f = ap
		i = aF
		k = c7
		goto b
	}
	gK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gK {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = gK + 1
bR:
	mv = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mv
	mw = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = A
	aG = m.Env.PyObject_VectorcallMethod(m, mx, b+48, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aG
	gL = *(*int32)(unsafe.Add(a, uint32(A)))
	if gL < 1073741824 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
I:
	if aG == 0 {
		g = aD
		h = aE
		f = ap
		i = aF
		k = c7
		goto b
	}
	gP = Fn6701(m, l0, aG, b+92)
	a = m.M
	gQ = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < gQ {
		goto am
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = gR
	if gR != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	if gP == 1 {
		goto bT
	}
	if gP != 0 {
		g = aD
		h = aE
		f = ap
		i = aF
		k = c7
		goto b
	}
	my = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aH = my
	l = aD
	n = aE
	o = ap
	p = aF
	goto G
bU:
	mh = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[124])))
	aC = Fn6705(m, ao, mi)
	a = m.M
	if aC != 0 {
		goto bV
	}
	gp = 0
	b3 = l0
	b4 = l1
	b5 = gp
	b6 = b
	b7 = ao
	b8 = gp
	b9 = 2573
	goto Q
J:
	d = 0
	e = 2573
	goto a
bW:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dQ
	dX = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[125])))
	cq = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[126])))
	j7 = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	aW = m.Env.X_PyDict_GetItem_KnownHash(m, j6, cq, j7)
	a = m.M
	if aW == 0 {
		goto bX
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dY {
		ag = aW
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = dY + 1
	ag = aW
an:
	kb = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d1 = m.Env.PyObject_IsInstance(m, kb, ag)
	a = m.M
	if d1 != -1 {
		goto bY
	}
	E = ag
	F = 2550
h:
	cX = 0
	ge = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ge {
		d = cX
		e = F
		goto a
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gf
	if gf != 0 {
		d = cX
		e = F
		goto a
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	d = cX
	e = F
	goto a
ao:
	u = l0
	v = l1
	w = dW
	t = b
	x = 0
	y = 2548
	goto d
ap:
	j3 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	j4 = m.G32
	if j3 == j4 {
		goto bZ
	}
	dN = b + 52
	aV = W
	ax = 0
	dO = -2147483647
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ax
	j5 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j5
	dP = 0
	dQ = Fn6235(m, aV, dN, dO, dP)
	a = m.M
	if ax == dP {
		goto K
	}
	dR = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dR {
		goto K
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dS
	if dS != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
K:
	dT = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dT {
		goto aq
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = dU
	if dU != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aq:
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dV
	if dQ != 0 {
		goto bW
	}
	dW = dV
	goto ao
bv:
	if l2 != 0 {
		goto l
	}
	d = 0
	e = 2587
	goto a
bu:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	if l2 == 0 {
		goto J
	}
	dH = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < dH {
		ac = 0
		goto k
	}
	dI = dH + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = dI
	do = l2
	dp = dI
	goto aa
bt:
	j0 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	j1 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	cc = 0
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = cc
	dF = *(*int32)(unsafe.Add(a, uint32(c)+76))
	j2 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = cc
	cm = *(*int32)(unsafe.Add(a, uint32(c)+84))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = cc
	co = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j2
	if l2 == 0 {
		S = cn
		aN = cm
		T = co
		goto j
	}
	dG = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < dG {
		G = l2
		aa = cn
		br = cm
		aM = dF
		ab = co
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = dG + 1
	G = l2
	aa = cn
	br = cm
	aM = dF
	ab = co
	goto B
bs:
	dB = *(*int32)(unsafe.Add(a, uint32(c)+68))
	dC = *(*int32)(unsafe.Add(a, uint32(c)+64))
	jO = 0
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = jO
	dD = *(*int32)(unsafe.Add(a, uint32(c)+76))
	dE = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = jO
	if l2 != 0 {
		bn = dB
		bo = dE
		bp = dC
		bq = dD
		goto ak
	}
	g = dB
	h = dE
	f = dC
	i = dD
	k = 2585
	goto b
br:
	ci = *(*int32)(unsafe.Add(a, uint32(c)+68))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+64))
	jN = 0
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = jN
	ck = *(*int32)(unsafe.Add(a, uint32(c)+76))
	cl = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = jN
	if l2 != 0 {
		goto b1
	}
	g = ci
	h = cl
	f = cj
	i = ck
	k = 2581
	goto b
bq:
	cg = *(*int32)(unsafe.Add(a, uint32(c)+68))
	ch = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ch
	if l2 == 0 {
		aO = cg
		goto m
	}
	dz = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < dz {
		c2 = l2
		bj = ch
		ap = cg
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = dz + 1
	c2 = l2
	bj = ch
	ap = cg
	goto H
bp:
	jR = m.G5
	if l2 == jR {
		goto b2
	}
	cd = 0
	du = 2547
	if l2 == cd {
		d = cd
		e = du
		goto a
	}
	jS = m.G1
	jT = m.G16
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	m.Env.PyErr_SetString(m, jU, jS+67737)
	a = m.M
	d = cd
	e = du
	goto a
b2:
	dv = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[125])))
	ce = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[127])))
	jW = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	aU = m.Env.X_PyDict_GetItem_KnownHash(m, jV, ce, jW)
	a = m.M
	if aU == 0 {
		goto b3
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dw {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = dw + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aU
	W = aU
	goto ap
b3:
	dx = m.Env.PyErr_Occurred(m)
	a = m.M
	if dx == 0 {
		goto ar
	}
	jX = m.G20
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	jZ = m.Env.PyErr_GivenExceptionMatches(m, dx, jY)
	a = m.M
	if jZ != 0 {
		goto b5
	}
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dy
	dW = dy
	goto ao
ar:
	cf = Fn6258(m, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cf
	if cf != 0 {
		W = cf
		goto ap
	}
	jA = 2548
	goto P
b5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ar
b1:
	dA = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < dA {
		aH = l2
		l = ci
		n = cl
		o = cj
		p = ck
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = dA + 1
	aH = l2
	l = ci
	n = cl
	o = cj
	p = ck
	goto G
bZ:
	bu = *(*int32)(unsafe.Add(a, uint32(W)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(W)+12))
	dJ = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < dJ {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = dJ + 1
b6:
	dK = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dK {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = dK + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bu
	dL = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dL {
		goto as
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dM
	if dM != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
as:
	dN = b + 48
	aV = bu
	ax = cp
	dO = 2
	goto b0
bX:
	dZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dZ == 0 {
		goto b8
	}
	j8 = m.G20
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	ka = m.Env.PyErr_GivenExceptionMatches(m, dZ, j9)
	a = m.M
	if ka == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b8:
	d0 = Fn6258(m, cq)
	a = m.M
	if d0 == 0 {
		goto R
	}
	ag = d0
	goto an
at:
	gh = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gh {
		goto au
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = gi
	if gi != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
au:
	gj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gj
	if gg == gj {
		goto t
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bg
	gk = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gk {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = gk + 1
b9:
	l8 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l8
	l9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l9
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bg
	ma = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ma
	mb = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mb
	mc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	md = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = md
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mc
	me = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[128])))
	if an == 0 {
		goto J
	}
	gl = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gl {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = gl + 1
ca:
	mf = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[129])))
	ao = m.Env.PyObject_VectorcallMethod(m, mg, b+48, int32(-2147483644), an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ao
	Fn6160(m, bg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	gm = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gm {
		goto av
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gn
	if gn != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
av:
	if ao != 0 {
		goto bU
	}
	goto J
bY:
	d2 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < d2 {
		goto aw
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = d3
	if d3 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aw:
	if d1 == 0 {
		goto ax
	}
	kc = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[130])))
	cr = *(*int32)(unsafe.Add(a, uint32(c)+20))
	kd = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(kd)+72))
	if d5 == 0 {
		goto cb
	}
	ke = m.T0[d5].(func(*base.Module, int32, int32) int32)(m, cr, d4)
	a = m.M
	ay = ke
cc:
	aX = 0
	if ay != 0 {
		goto cd
	}
	d = aX
	e = 2551
	goto a
ay:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = eo
	ah = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ah
	ep = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ep {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = ep + 1
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ah
	kM = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kM
	kN = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kN
	kO = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[131])))
	if ai == 0 {
		goto cf
	}
	eq = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eq {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = eq + 1
cg:
	kP = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[132])))
	j = m.Env.PyObject_VectorcallMethod(m, kQ, b+48, int32(-2147483646), ai)
	a = m.M
	er = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < er {
		goto az
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = es
	if es != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	et = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < et {
		goto aA
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eu
	if eu != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aA:
	if j != 0 {
		goto ch
	}
cf:
	d = 0
	e = 2564
	goto a
ax:
	kx = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[133])))
	eg = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < eg {
		eh = cA
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = eg + 1
	ky = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[133])))
	eh = kz
ci:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = eh
	kA = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[134])))
	cB = *(*int32)(unsafe.Add(a, uint32(c)+52))
	kB = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(kB)+72))
	if ej == 0 {
		goto cj
	}
	kC = m.T0[ej].(func(*base.Module, int32, int32) int32)(m, cB, ei)
	a = m.M
	cC = kC
ck:
	cD = 0
	if cC != 0 {
		goto cl
	}
	d = cD
	e = 2561
	goto a
cb:
	kf = m.Env.PyObject_GetAttr(m, cr, d4)
	a = m.M
	ay = kf
	goto cc
cd:
	kg = *(*int32)(unsafe.Add(a, uint32(c)+52))
	d6 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < d6 {
		goto aB
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = d7
	if d7 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aB:
	if ay != kg {
		goto ax
	}
	kh = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[135])))
	cs = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ki = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(ki)+72))
	if d9 == 0 {
		goto cm
	}
	kj = m.T0[d9].(func(*base.Module, int32, int32) int32)(m, cs, d8)
	a = m.M
	ct = kj
cn:
	if ct != 0 {
		goto co
	}
	d = aX
	e = 2553
	goto a
cm:
	kk = m.Env.PyObject_GetAttr(m, cs, d8)
	a = m.M
	ct = kk
	goto cn
co:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ct
	kl = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[134])))
	cu = *(*int32)(unsafe.Add(a, uint32(c)+20))
	km = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(km)+72))
	if eb == 0 {
		goto cp
	}
	kn = m.T0[eb].(func(*base.Module, int32, int32) int32)(m, cu, ea)
	a = m.M
	cv = kn
cq:
	if cv != 0 {
		goto cr
	}
	d = aX
	e = 2554
	goto a
cp:
	ko = m.Env.PyObject_GetAttr(m, cu, ea)
	a = m.M
	cv = ko
	goto cq
cr:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cv
	kp = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[136])))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+20))
	kq = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(kq)+72))
	if ed == 0 {
		goto cs
	}
	kr = m.T0[ed].(func(*base.Module, int32, int32) int32)(m, cw, ec)
	a = m.M
	cx = kr
ct:
	if cx != 0 {
		goto cu
	}
	d = aX
	e = 2556
	goto a
cs:
	ks = m.Env.PyObject_GetAttr(m, cw, ec)
	a = m.M
	cx = ks
	goto ct
cu:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cx
	kt = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[137])))
	cy = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ku = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(ku)+72))
	if ef == 0 {
		goto cv
	}
	kv = m.T0[ef].(func(*base.Module, int32, int32) int32)(m, cy, ee)
	a = m.M
	cz = kv
cw:
	if cz != 0 {
		eo = cz
		goto ay
	}
	d = aX
	e = 2558
	goto a
cv:
	kw = m.Env.PyObject_GetAttr(m, cy, ee)
	a = m.M
	cz = kw
	goto cw
cj:
	kD = m.Env.PyObject_GetAttr(m, cB, ei)
	a = m.M
	cC = kD
	goto ck
cl:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cC
	kE = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[136])))
	cE = *(*int32)(unsafe.Add(a, uint32(c)+52))
	kF = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	el = *(*int32)(unsafe.Add(a, uint32(kF)+72))
	if el == 0 {
		goto cx
	}
	kG = m.T0[el].(func(*base.Module, int32, int32) int32)(m, cE, ek)
	a = m.M
	cF = kG
cy:
	if cF != 0 {
		goto cz
	}
	d = cD
	e = 2562
	goto a
cx:
	kH = m.Env.PyObject_GetAttr(m, cE, ek)
	a = m.M
	cF = kH
	goto cy
cz:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cF
	kI = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[137])))
	cG = *(*int32)(unsafe.Add(a, uint32(c)+52))
	kJ = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	en = *(*int32)(unsafe.Add(a, uint32(kJ)+72))
	if en == 0 {
		goto cA
	}
	kK = m.T0[en].(func(*base.Module, int32, int32) int32)(m, cG, em)
	a = m.M
	cH = kK
cB:
	if cH != 0 {
		eo = cH
		goto ay
	}
	d = cD
	e = 2563
	goto a
cA:
	kL = m.Env.PyObject_GetAttr(m, cG, em)
	a = m.M
	cH = kL
	goto cB
ch:
	ev = *(*int32)(unsafe.Add(a, uint32(j)+4))
	kR = m.G13
	if ev == kR {
		goto cC
	}
	kS = m.G11
	if ev != kS {
		goto cD
	}
	ew = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ew != 3 {
		aY = ew
		goto aC
	}
	ex = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(ex)))
	ey = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < ey {
		cJ = ex
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = ey + 1
	kT = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cJ = kT
cE:
	bv = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ez {
		eA = cJ
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = ez + 1
	kU = *(*int32)(unsafe.Add(a, uint32(j)+12))
	eA = kU
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(eA)+8))
	eB = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < eB {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = eB + 1
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bw
	a1 = bv
	a2 = bw
	a3 = cI
aD:
	eJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eJ {
		a6 = a1
		a7 = a2
		a8 = a3
		goto n
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eK
	if eK == 0 {
		eP = a1
		eQ = j
		eR = a2
		eS = a3
		goto aE
	}
	a6 = a1
	a7 = a2
	a8 = a3
n:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = a8
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = a7
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bz
	k8 = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[138])))
	X = Fn6228(m, k9)
	a = m.M
	if X == bz {
		jr = bz
		goto U
	}
	la = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[139])))
	lb = *(*int32)(unsafe.Add(a, uint32(X)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(lb)+72))
	if eU == 0 {
		goto cH
	}
	lc = m.T0[eU].(func(*base.Module, int32, int32) int32)(m, X, eT)
	a = m.M
	ak = lc
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ak
	if ak != 0 {
		goto cJ
	}
	E = X
	F = 2565
	goto h
aE:
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
	a6 = eP
	a7 = eR
	a8 = eS
	goto n
cD:
	r = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if r != 0 {
		goto cK
	}
	E = j
	F = 2564
	goto h
cL:
	bx = *(*int32)(unsafe.Add(a, uint32(j)+16))
	eG = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < eG {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = eG + 1
cM:
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aZ
	eH = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eH {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eH + 1
cN:
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a0
	eI = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eI {
		a1 = aZ
		a2 = a0
		a3 = bx
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = eI + 1
	a1 = aZ
	a2 = a0
	a3 = bx
	goto aD
aC:
	if aY < 4 {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	kV = m.G1
	kW = m.G34
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	kY = m.Env.PyErr_Format(m, kX, kV+106128, b)
	a = m.M
	E = j
	F = 2564
	goto h
cC:
	eC = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if eC == 3 {
		goto cL
	}
	aY = eC
	goto aC
cO:
	eD = 2564
	if aY < 0 {
		E = j
		F = eD
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aY
	eE = m.G1
	if aY == 1 {
		goto cP
	}
	eF = 29040
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eE + eF
	kZ = m.G34
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	k1 = m.Env.PyErr_Format(m, k0, eE+55209, b+16)
	a = m.M
	E = j
	F = eD
	goto h
cP:
	eF = 106664
	goto cQ
cK:
	eL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eL {
		goto aF
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eM
	if eM != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aF:
	k2 = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	by = *(*int32)(unsafe.Add(a, uint32(k3)+112))
	aj = m.T0[by].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if aj == 0 {
		dr = 0
		ds = k2 + 29040
		goto s
	}
	a4 = m.T0[by].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a4
	k4 = m.G1
	if a4 == 0 {
		dr = 1
		ds = k4 + 106664
		goto s
	}
	a5 = m.T0[by].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a5
	k5 = m.G1
	if a5 == 0 {
		dr = 2
		ds = k5 + 29040
		goto s
	}
	k6 = m.T0[by].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	k7 = Fn6741(m, k6, 3)
	a = m.M
	if !(0 <= k7) {
		b0 = r
		b1 = 2564
		b2 = aj
		goto S
	}
	eN = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eN {
		a6 = a4
		a7 = a5
		a8 = aj
		goto n
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eO
	if eO != 0 {
		a6 = a4
		a7 = a5
		a8 = aj
		goto n
	}
	eP = a4
	eQ = r
	eR = a5
	eS = aj
	goto aE
cH:
	ld = m.Env.PyObject_GetAttr(m, X, eT)
	a = m.M
	ak = ld
	goto cI
cJ:
	eV = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eV {
		goto aG
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eW
	if eW != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aG:
	eX = 0
	le = *(*int32)(unsafe.Add(a, uint32(c)+28))
	eY = Fn6847(m, le, ak)
	a = m.M
	if eY < eX {
		jr = eX
		goto U
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eZ {
		goto aH
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = e0
	if e0 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aH:
	e1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e1
	if eY != 0 {
		goto cR
	}
	lf = *(*int32)(unsafe.Add(a, uint32(c)+44))
	lg = m.G5
	if lf != lg {
		goto cS
	}
cR:
	lh = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[140])))
	H = Fn6228(m, li)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	e2 = 2566
	if H != 0 {
		goto cT
	}
	u = l0
	v = l1
	w = e1
	t = b
	x = 0
	y = e2
	goto d
cU:
	E = a9
	F = 2566
	goto h
cS:
	fb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fb
	ln = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[141])))
	Y = Fn6228(m, lo)
	a = m.M
	if Y != 0 {
		goto cV
	}
	u = l0
	v = l1
	w = fb
	t = b
	x = 0
	y = 2567
	goto d
cT:
	lj = *(*int32)(unsafe.Add(a, uint32(H)+4))
	lk = m.G32
	if lj != lk {
		goto cW
	}
	bA = *(*int32)(unsafe.Add(a, uint32(H)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	e3 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < e3 {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = e3 + 1
cX:
	e4 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < e4 {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = e4 + 1
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bA
	e5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < e5 {
		goto aI
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = e6
	if e6 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a9
	e7 = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ll
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[143])))
	if e8 == 0 {
		goto cU
	}
	bt = bA
	av = e8
	jh = a9
	ji = b + 48
	jj = 1
	goto V
cW:
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cK
	e9 = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lm
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[143])))
	if fa != cK {
		bt = H
		av = fa
		jh = cK
		ji = b + 52
		jj = -2147483648
		goto V
	}
	d = 0
	e = 2566
	goto a
cV:
	lp = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	lq = m.G32
	if lp == lq {
		goto cZ
	}
	cN = 0
	ba = Y
	fg = b + 52
	fh = -2147483646
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cN
	lr = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lr
	ls = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ls
	fi = 0
	bb = Fn6235(m, ba, fg, fh, fi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bb
	Fn6160(m, cN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fj {
		goto aJ
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fk
	if fk != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aJ:
	if bb != 0 {
		goto c1
	}
	d = 0
	e = 2567
	goto a
cZ:
	cL = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	fc = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < fc {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = fc + 1
c2:
	fd = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < fd {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = fd + 1
c3:
	fe = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fe {
		goto aK
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ff
	if ff != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aK:
	cN = cM
	ba = cL
	fg = b + 48
	fh = 3
	goto c0
c1:
	fl = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fl {
		goto aL
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fm
	if fm != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aL:
	fn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fn
	lt = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[144])))
	I = Fn6228(m, lu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = I
	if I == 0 {
		aw = l0
		aR = l1
		ad = b
		U = fn
		aS = 2568
		goto i
	}
	fo = 0
	bB = 2570
	lv = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[145])))
	J = Fn6228(m, lw)
	a = m.M
	if J == 0 {
		B = fo
		C = 0
		D = bB
		goto c
	}
	lx = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[146])))
	cO = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ly = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	fq = *(*int32)(unsafe.Add(a, uint32(ly)+72))
	if fq == 0 {
		goto c4
	}
	lz = m.T0[fq].(func(*base.Module, int32, int32) int32)(m, cO, fp)
	a = m.M
	az = lz
c5:
	if az == 0 {
		B = fo
		C = J
		D = bB
		goto c
	}
	lB = *(*int32)(unsafe.Add(a, uint32(J)+4))
	lC = m.G32
	if lB == lC {
		goto c6
	}
	fv = b + 52
	bc = J
	cR = 0
	fw = -2147483646
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cR
	lD = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lD
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = az
	K = Fn6235(m, bc, fv, fw, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = K
	Fn6160(m, cR)
	a = m.M
	fx = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fx {
		goto aM
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fy
	if fy != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aM:
	fz = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fz {
		goto aN
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fA
	if fA != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aN:
	if K != 0 {
		goto c8
	}
	d = 0
	e = bB
	goto a
c4:
	lA = m.Env.PyObject_GetAttr(m, cO, fp)
	a = m.M
	az = lA
	goto c5
c6:
	cP = *(*int32)(unsafe.Add(a, uint32(J)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(J)+12))
	fr = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < fr {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = fr + 1
c9:
	fs = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < fs {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = fs + 1
da:
	ft = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ft {
		goto aO
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fu
	if fu != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aO:
	fv = b + 48
	bc = cP
	cR = cQ
	fw = 3
	goto c7
c8:
	fB = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fB {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = fB + 1
db:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K
	fC = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lE
	fD = 0
	lF = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[148])))
	aA = m.Env.PyObject_VectorcallMethod(m, lF, b+48, int32(-2147483646), fD)
	a = m.M
	Fn6160(m, K)
	a = m.M
	fE = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fE {
		goto aP
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fF
	if fF != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aP:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cS
	if aA == cS {
		B = cS
		C = fD
		D = bB
		goto c
	}
	lG = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[149])))
	aB = m.Env.PyNumber_Add(m, aA, lH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aB
	if aB == 0 {
		E = aA
		F = 2570
		goto h
	}
	fG = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fG {
		goto aQ
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fH
	if fH != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aQ:
	lI = *(*int32)(unsafe.Add(a, uint32(I)+4))
	lJ = m.G32
	if lI == lJ {
		goto dc
	}
	fM = b + 52
	fN = -2147483648
	bd = I
	bD = 0
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aB
	lK = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lK
	lL = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[150])))
	if al == 0 {
		fW = bD
		goto de
	}
	fO = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fO {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = fO + 1
df:
	be = m.Env.PyObject_Vectorcall(m, bd, fM, fN, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = be
	Fn6160(m, bD)
	a = m.M
	fP = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fP {
		goto aR
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fQ
	if fQ != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	fR = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fR {
		goto aS
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fS
	if fS != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aS:
	fT = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fT {
		goto aT
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fU
	if fU != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aT:
	fV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fV
	if be != 0 {
		goto dg
	}
	fW = fV
de:
	bX = 2568
	bY = fW
	goto r
dc:
	bC = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(I)+12))
	fI = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < fI {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = fI + 1
dh:
	fJ = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < fJ {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = fJ + 1
di:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bC
	fK = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fK {
		goto aU
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fL
	if fL != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aU:
	fM = b + 48
	fN = 1
	bd = bC
	bD = cT
	goto dd
dg:
	fX = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fX {
		goto aV
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fY
	if fY != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aV:
	lM = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[138])))
	Z = Fn6228(m, lN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Z
	if Z == 0 {
		d = 0
		e = 2572
		goto a
	}
	lO = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[151])))
	lP = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(lP)+72))
	if f0 == 0 {
		goto dj
	}
	lQ = m.T0[f0].(func(*base.Module, int32, int32) int32)(m, Z, fZ)
	a = m.M
	am = lQ
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = am
	if am == 0 {
		goto Z
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < f1 {
		goto aW
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = f2
	if f2 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aW:
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cU
	f3 = 2572
	lS = *(*int32)(unsafe.Add(a, uint32(c)+28))
	f4 = Fn6847(m, lS, am)
	a = m.M
	if f4 < cU {
		d = cU
		e = f3
		goto a
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < f5 {
		goto aX
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = f6
	if f6 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aX:
	f7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f7
	if f4 == f7 {
		goto t
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	lT = m.G26
	if bf == lT {
		goto aY
	}
	lU = m.G14
	if bf == lU {
		goto aY
	}
	lV = m.G5
	if bf != lV {
		goto dl
	}
aY:
	lW = m.G26
	f9 = base.B2i32(bf == lW)
dm:
	if f9 == 0 {
		goto t
	}
	lX = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[152])))
	cW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	lY = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(lY)+72))
	if gb == 0 {
		goto dn
	}
	lZ = m.T0[gb].(func(*base.Module, int32, int32) int32)(m, cW, ga)
	a = m.M
	z = lZ
do:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	if z == 0 {
		goto Z
	}
	l4 = m.G26
	if z == l4 {
		goto aZ
	}
	l5 = m.G14
	if z == l5 {
		goto aZ
	}
	l6 = m.G5
	if z != l6 {
		goto dp
	}
aZ:
	l7 = m.G26
	gg = base.B2i32(z == l7)
	goto at
dj:
	lR = m.Env.PyObject_GetAttr(m, Z, fZ)
	a = m.M
	am = lR
	goto dk
dl:
	cV = 0
	f8 = m.Env.PyObject_IsTrue(m, bf)
	a = m.M
	if f8 < cV {
		B = cV
		C = cV
		D = f3
		goto c
	}
	f9 = f8
	goto dm
dn:
	l3 = m.Env.PyObject_GetAttr(m, cW, ga)
	a = m.M
	z = l3
	goto do
dp:
	gc = 0
	gd = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if gc <= gd {
		gg = gd
		goto at
	}
	d = gc
	e = 2572
	goto a
bV:
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cY
	mj = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[153])))
	L = Fn6705(m, ao, mk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	if L == cY {
		aO = aC
		goto m
	}
	ml = *(*int32)(unsafe.Add(a, uint32(L)+4))
	mm = m.G32
	if ml == mm {
		goto dq
	}
	c0 = cY
	bh = L
	gu = b + 52
	gv = -2147483648
dr:
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c0
	bi = Fn6235(m, bh, gu, gv, c1)
	a = m.M
	Fn6160(m, c0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c1
	gw = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gw {
		goto a0
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = gx
	if gx != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
a0:
	gy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gy
	if bi == gy {
		aO = aC
		goto m
	}
	gz = Fn6701(m, l0, bi, b+92)
	a = m.M
	gA = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < gA {
		goto a1
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = gB
	if gB != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
a1:
	if gz == 1 {
		goto ds
	}
	if gz != 0 {
		aO = aC
		goto m
	}
	mn = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	c2 = mn
	bj = ao
	ap = aC
	goto H
dq:
	bE = *(*int32)(unsafe.Add(a, uint32(L)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(L)+12))
	gq = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < gq {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = gq + 1
dt:
	gr = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < gr {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = gr + 1
du:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bE
	gs = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gs {
		goto a2
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gt
	if gt != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
a2:
	c0 = cZ
	bh = bE
	gu = b + 48
	gv = 1
	goto dr
ds:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aC
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ao
	Fn6279(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	af = b
	goto f
bN:
	gF = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gF {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = gF + 1
dv:
	c5 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	gG = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < gG {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = gG + 1
dw:
	mq = m.Env.PyException_GetTraceback(m, aq)
	a = m.M
	aD = c5
	aE = aq
	aF = mq
	goto bO
bP:
	mu = m.Env.PyObject_GetAttr(m, c6, gI)
	a = m.M
	A = mu
	goto bQ
bS:
	c8 = gL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = c8
	if c8 == 0 {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	gN = c8
dy:
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gO
	if gO != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto I
dx:
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	gM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gM {
		goto I
	}
	gN = gM
	goto dy
bT:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aF
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aE
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ap
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bF == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	gS = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < gS {
		goto L
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = gT
	if gT != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	af = b
	goto f
bI:
	mC = m.Env.PyObject_GetAttr(m, aH, gU)
	a = m.M
	ar = mC
	goto bJ
bK:
	gW = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gW {
		goto a3
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = gX
	if gX != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	mD = m.G5
	if ar != mD {
		goto a4
	}
	mE = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[154])))
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	mF = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	gZ = *(*int32)(unsafe.Add(a, uint32(mF)+72))
	if gZ == 0 {
		goto dz
	}
	mG = m.T0[gZ].(func(*base.Module, int32, int32) int32)(m, c9, gY)
	a = m.M
	N = mG
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N
	if N != 0 {
		goto dB
	}
	g = l
	h = n
	f = o
	i = p
	k = 2583
	goto b
a4:
	mM = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[155])))
	db = *(*int32)(unsafe.Add(a, uint32(c)+40))
	mN = *(*int32)(unsafe.Add(a, uint32(db)+4))
	g6 = *(*int32)(unsafe.Add(a, uint32(mN)+72))
	if g6 == 0 {
		goto dC
	}
	mO = m.T0[g6].(func(*base.Module, int32, int32) int32)(m, db, g5)
	a = m.M
	O = mO
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	bk = 2584
	if O == 0 {
		g = l
		h = n
		f = o
		i = p
		k = bk
		goto b
	}
	mQ = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[156])))
	mR = *(*int32)(unsafe.Add(a, uint32(O)+4))
	g8 = *(*int32)(unsafe.Add(a, uint32(mR)+72))
	if g8 == 0 {
		goto dE
	}
	mS = m.T0[g8].(func(*base.Module, int32, int32) int32)(m, O, g7)
	a = m.M
	q = mS
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	if q == 0 {
		g = l
		h = n
		f = o
		i = p
		k = bk
		goto b
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < g9 {
		goto a5
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ha
	if ha != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
a5:
	hb = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hb {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = hb + 1
dG:
	mU = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[157])))
	dc = *(*int32)(unsafe.Add(a, uint32(c)+60))
	mV = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	hd = *(*int32)(unsafe.Add(a, uint32(mV)+72))
	if hd == 0 {
		goto dH
	}
	mW = m.T0[hd].(func(*base.Module, int32, int32) int32)(m, dc, hc)
	a = m.M
	P = mW
dI:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	dd = 0
	if P == dd {
		aI = dd
		goto a6
	}
	mY = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[155])))
	mZ = *(*int32)(unsafe.Add(a, uint32(P)+4))
	hf = *(*int32)(unsafe.Add(a, uint32(mZ)+72))
	if hf == 0 {
		goto dJ
	}
	m0 = m.T0[hf].(func(*base.Module, int32, int32) int32)(m, P, he)
	a = m.M
	Q = m0
dK:
	if Q == 0 {
		aI = dd
		goto a6
	}
	hg = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hg {
		goto a7
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hh
	if hh != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
a7:
	m2 = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[156])))
	m3 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	hj = *(*int32)(unsafe.Add(a, uint32(m3)+72))
	if hj == 0 {
		goto dL
	}
	m4 = m.T0[hj].(func(*base.Module, int32, int32) int32)(m, Q, hi)
	a = m.M
	as = m4
dM:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = as
	if as != 0 {
		goto dN
	}
	aI = Q
a6:
	hk = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hk {
		goto a8
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hl
	if hl != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
a8:
	hm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hm
	if aI == hm {
		g = l
		h = n
		f = o
		i = p
		k = bk
		goto b
	}
	hn = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < hn {
		g = l
		h = n
		f = o
		i = p
		k = bk
		goto b
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ho
	hp = 2584
	if ho == 0 {
		h5 = hp
		h6 = aI
		goto ai
	}
	g = l
	h = n
	f = o
	i = p
	k = hp
	goto b
dz:
	mH = m.Env.PyObject_GetAttr(m, c9, gY)
	a = m.M
	N = mH
	goto dA
dB:
	mI = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[121])))
	da = *(*int32)(unsafe.Add(a, uint32(c)+40))
	mJ = *(*int32)(unsafe.Add(a, uint32(da)+4))
	g1 = *(*int32)(unsafe.Add(a, uint32(mJ)+76))
	if g1 == 0 {
		goto dO
	}
	mK = m.T0[g1].(func(*base.Module, int32, int32, int32) int32)(m, da, g0, N)
	a = m.M
	g2 = mK
dP:
	if 0 <= g2 {
		goto dQ
	}
	bJ = 2583
	bK = N
	goto aj
dO:
	mL = m.Env.PyObject_SetAttr(m, da, g0, N)
	a = m.M
	g2 = mL
	goto dP
dQ:
	g3 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < g3 {
		goto a9
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = g4
	if g4 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	goto a4
dC:
	mP = m.Env.PyObject_GetAttr(m, db, g5)
	a = m.M
	O = mP
	goto dD
dE:
	mT = m.Env.PyObject_GetAttr(m, O, g7)
	a = m.M
	q = mT
	goto dF
dH:
	mX = m.Env.PyObject_GetAttr(m, dc, hc)
	a = m.M
	P = mX
	goto dI
dN:
	hq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < hq {
		goto ba
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = hr
	if hr != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = as
	m6 = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = q
	bl = m.Env.PyObject_VectorcallMethod(m, m7, b+48, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bl
	hs = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hs {
		goto bb
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ht
	if ht != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bb:
	hu = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hu {
		goto bc
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hv
	if hv != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	hw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hw {
		goto bd
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hx
	if hx != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bd:
	hy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hy
	if bl == hy {
		g = l
		h = n
		f = o
		i = p
		k = bk
		goto b
	}
	hz = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < hz {
		goto be
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = hA
	if hA != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
be:
	de = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = de
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = de
	df = *(*int32)(unsafe.Add(a, uint32(c)+40))
	hB = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < hB {
		R = df
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = hB + 1
	m8 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	R = m8
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = R
	m9 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	na = m.G32
	if m9 == na {
		goto dS
	}
	bm = R
	aJ = de
	hG = b + 48 | 4
	hH = -2147483645
dT:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aJ
	nb = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nb
	nc = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nc
	nd = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = nd
	hI = 0
	aK = Fn6235(m, bm, hG, hH, hI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aK
	if aJ == hI {
		goto M
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < hJ {
		goto M
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = hK
	if hK != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	hL = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < hL {
		goto bf
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = hM
	if hM != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
bf:
	hN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hN
	if aK == hN {
		goto bH
	}
	hO = Fn6701(m, l0, aK, b+92)
	a = m.M
	hP = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < hP {
		goto bg
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = hQ
	if hQ != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	if hO == 1 {
		goto dU
	}
	if hO == 0 {
		goto dV
	}
	g = l
	h = n
	f = o
	i = p
	k = 2585
	goto b
dJ:
	m1 = m.Env.PyObject_GetAttr(m, P, he)
	a = m.M
	Q = m1
	goto dK
dL:
	m5 = m.Env.PyObject_GetAttr(m, Q, hi)
	a = m.M
	as = m5
	goto dM
dS:
	bG = *(*int32)(unsafe.Add(a, uint32(R)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(R)+8))
	hC = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < hC {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = hC + 1
dW:
	hD = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < hD {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = hD + 1
dX:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bH
	hE = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hE {
		goto bh
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hF
	if hF != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bh:
	bm = bH
	aJ = bG
	hG = b + 48
	hH = 4
	goto dT
dV:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+92))
	hT = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < hT {
		goto bi
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = hU
	if hU != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	bn = l
	bo = n
	bp = o
	bq = p
	goto ak
dU:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = o
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bI == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	hR = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < hR {
		goto N
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = hS
	if hS != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	af = b
	goto f
bF:
	nj = m.G1
	nk = m.Env.Py_EnterRecursiveCall(m, nj+14034)
	a = m.M
	if nk != 0 {
		goto bj
	}
	id = m.T0[ic].(func(*base.Module, int32, int32, int32) int32)(m, f, aL, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if id != 0 {
		at = id
		goto ae
	}
	nl = m.Env.PyErr_Occurred(m)
	a = m.M
	if nl != 0 {
		goto bj
	}
	nm = m.G1
	nn = m.G24
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	m.Env.PyErr_SetString(m, no, nm+52899)
	a = m.M
bj:
	at = 0
	goto ae
bG:
	nq = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = nq
	nr = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = nr
	in = 0
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = in
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = in
	ns = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ns
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	af = b
	goto f
bD:
	nx = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	dh = nx
	goto bE
bB:
	iQ = Fn6701(m, l0, aP, b+92)
	a = m.M
	iR = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < iR {
		goto bk
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = iS
	if iS != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bk:
	iT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iT
	if iQ == 1 {
		goto dY
	}
	if iQ != 0 {
		d = iT
		e = 2587
		goto a
	}
	dm = *(*int32)(unsafe.Add(a, uint32(b)+92))
	iU = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < iU {
		goto l
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = iV
	if iV != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
	goto l
dY:
	Fn6279(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 6
	af = b
	goto f
bz:
	nJ = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[159])))
	nK = *(*int32)(unsafe.Add(a, uint32(s)+4))
	i1 = *(*int32)(unsafe.Add(a, uint32(nK)+64))
	if i1 != 0 {
		goto dZ
	}
	nL = m.Env.PyObject_Call(m, s, i0, int32(0))
	a = m.M
	au = nL
bl:
	i3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < i3 {
		goto bm
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = i4
	if i4 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bm:
	dn = 0
	i5 = 2573
	if au == dn {
		d = dn
		e = i5
		goto a
	}
	i6 = Fn6701(m, l0, au, b+92)
	a = m.M
	i7 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < i7 {
		goto bn
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = i8
	if i8 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bn:
	if i6 == 1 {
		goto d0
	}
	if i6 != 0 {
		B = 0
		C = dn
		D = i5
		goto c
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	nS = *(*int32)(unsafe.Add(a, uint32(i9)))
	do = i9
	dp = nS
	goto aa
dZ:
	nM = m.G1
	nN = m.Env.Py_EnterRecursiveCall(m, nM+14034)
	a = m.M
	if nN != 0 {
		goto bo
	}
	i2 = m.T0[i1].(func(*base.Module, int32, int32, int32) int32)(m, s, i0, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if i2 != 0 {
		au = i2
		goto bl
	}
	nO = m.Env.PyErr_Occurred(m)
	a = m.M
	if nO != 0 {
		goto bo
	}
	nP = m.G1
	nQ = m.G24
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	m.Env.PyErr_SetString(m, nR, nP+52899)
	a = m.M
bo:
	au = 0
	goto bl
d0:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bU == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ja = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < ja {
		goto O
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = jb
	if jb != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	af = b
	goto f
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
	qI = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = qI
	qJ = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = qJ
	qK = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = qK
	qL = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = qL
	qM = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = qM
	qN = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = qN
	qO = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[166])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cN + 40445
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cN + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cN + 29040
	mQ = m.G16
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	mS = m.Env.PyErr_Format(m, mR, cN+106044, b+48)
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
	Fn6255(m, lE+40375, 3701, lE+2714)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dO + 40445
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dO + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dO + 29040
	qF = m.G16
	qG = *(*int32)(unsafe.Add(a, uint32(qF)))
	qH = m.Env.PyErr_Format(m, qG, dO+106044, b+80)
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
	m1 = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[167])))
	if m1 == 0 {
		goto ag
	}
	if c != o {
		goto bA
	}
	m2 = m.G1
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[168])))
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
	Fn6255(m, lk+40375, E, lk+2714)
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
	dZ = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[133])))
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
	lJ = Fn6687(m, l3, l1+l2<<2, b+176, dT, b+112, l2, dQ, lI+40445, dT)
	a = m.M
	if lJ < dT {
		goto t
	}
	lK = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if lK != 0 {
		goto bZ
	}
	lL = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[133])))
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
	pP = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[169])))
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
	pk = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[125])))
	ex = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[170])))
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
	iN = *(*int32)(unsafe.Add(a, uint32(pp)+uint32(_consts[171])))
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
	nl = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[167])))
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
	nm = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = nm
	nn = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[172])))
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
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[173])))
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
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[174])))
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
	nd = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[175])))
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
	ns = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[125])))
	d5 = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[176])))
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
	gi = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[177])))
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
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[146])))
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
	cZ = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[178])))
	oA = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[179])))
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
	oI = *(*int32)(unsafe.Add(a, uint32(oH)+uint32(_consts[180])))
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
	oV = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = oV
	oW = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[182])))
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
	ig = 29040
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ie + ig
	o1 = m.G34
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)))
	o3 = m.Env.PyErr_Format(m, o2, ie+55209, b+32)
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
	nT = m.Env.PyErr_Format(m, nS, nQ+106128, b)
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
	gX = 29040
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gW + gX
	nU = m.G34
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	nW = m.Env.PyErr_Format(m, nV, gW+55209, b+16)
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
	gX = 106664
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
	hj = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[183])))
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
	hn = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[183])))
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
	hC = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[183])))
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
	hr = *(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[146])))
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
	oi = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[146])))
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
	hu = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[179])))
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
	cY = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[178])))
	oy = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[179])))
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
	oT = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[184])))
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
	ig = 106664
	goto dd
cC:
	o8 = m.G1
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[167])))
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
	pa = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = pa
	pb = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[185])))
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
	ph = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[186])))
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
	av = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[187])))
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
	i7 = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[177])))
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
	pA = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[125])))
	eB = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[188])))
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
	ax = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[189])))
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
	pN = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[190])))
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
	jH = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[191])))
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
	qD = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = qD
	qE = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[193])))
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
	jX = *(*int32)(unsafe.Add(a, uint32(p4)+uint32(_consts[194])))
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
	qB = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = qB
	qC = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[193])))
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
	qi = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[125])))
	eQ = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[196])))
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
	ki = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[197])))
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
	kl = *(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[197])))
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
	kA = *(*int32)(unsafe.Add(a, uint32(qx)+uint32(_consts[197])))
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
func Fn8392(m *base.Module, l0 int32) int32 {
	a := m.M
	var d7, ll, b, d8, d9, lm, ln, b3, ea, eb, ec, ed, ee, l, ef, lo int32
	var eg, lp, eh, lq, lr, Z, be, cG, ei, ls, lt, ej, lu, lv, lw, j int32
	var ek, el, em, lx, en, ly, lz, lA, eo, lB, lC, ep, lD, eq, er, es int32
	var et, aE, eu, ev, lE, lF, cH, cI, ew, ex, lG, b4, b5, bq, cJ, cK int32
	var bf, ey, ez, eA, eB, b6, aF, r, s, lH, br, eC, eD, eE, R, eF int32
	var eG, eH, lI, b7, lJ, bs, eI, eJ, lK, lL, lM, lN, lO, lP, eK, lQ int32
	var lR, lS, lT, lU, eL, eM, eN, eO, eP, eQ, eR, lV, eS, lW, eT, lX int32
	var lY, eU, cL, eV, eW, eX, lZ, cM, l1, bt, eY, eZ, l2, l3, l4, e0 int32
	var aa, l5, e1, l6, e2, l7, l8, S, e3, e4, l9, e5, ma, e6, mb, mc int32
	var ab, cN, e7, md, me, e8, mf, mg, mh, n, e9, fa, fb, mi, mj, mk int32
	var ml, mm, mn, mo, b8, fc, fd, b9, mp, ca, fe, ff, fg, w, cO, mq int32
	var fh, mr, fi, ms, mt, cP, mu, mv, mw, mx, fj, cQ, fk, bu, d, fl int32
	var fm, fn, fo, my, fp, mz, fq, mA, mB, ac, fr, fs, ft, mC, mD, fu int32
	var mE, mF, mG, x, fv, fw, fx, mH, mI, fy, fz, fA, fB, cR, fC, mJ int32
	var fD, mK, cS, cb, cc, fE, bv, cd, cT, e, f, g, ad, ar, mL, mM int32
	var fF, mN, cU, fG, cV, fH, fI, cW, cX, fJ, fK, mO, mP, mQ, fL, fM int32
	var mR, fN, mS, fO, mT, mU, ae, cY, cZ, fP, mV, mW, fQ, mX, mY, mZ int32
	var y, fR, fS, fT, m0, m1, fU, fV, fW, fX, c0, fY, m2, fZ, m3, ce int32
	var c1, cf, f0, cg, bw, f1, af, aG, o, as, m4, m5, f2, m6, c2, f3 int32
	var c3, f4, f5, c4, c5, f6, f7, m7, m8, m9, bg, f8, f9, ga, gb, ch int32
	var h, t, bh, ci, na, nb, at, nc, gc, nd, gd, ne, nf, ag, ge, gf int32
	var ng, gg, nh, gh, ni, nj, ah, gi, gj, nk, gk, nl, gl, nm, nn, aH int32
	var gm, gn, gp, no, np, nq, gq, gr, gs, nr, ns, au, nt, gt, nu, gu int32
	var nv, nw, ai, gv, gw, nx, gx, ny, gy, nz, nA, aj, gz, c6, gA, gB int32
	var nB, gC, nC, gD, nD, nE, aI, gE, gF, gG, nF, nG, nH, gH, gI, gJ int32
	var nI, nJ, gK, nK, nL, nM, aJ, aK, gL, c7, gM, gN, gO, gP, nN, gQ int32
	var nO, gR, nP, nQ, T, gS, nR, nS, gT, nT, nU, nV, k, c8, c9, nW int32
	var nX, nY, nZ, n0, n1, n2, n3, cj, gU, gV, da, n4, ck, db, dc, gW int32
	var gX, gY, gZ, g0, g1, g2, g3, ak, n5, n6, dd, de, g4, g5, g6, g7 int32
	var g8, bx, g9, df, cl, ha, hb, hc, hd, he, hf, bi, hg, dg, hh, hi int32
	var hj, hk, dh, di, hl, hm, dj, bj, dk, dl, aL, cm, c, hn, ho, hp int32
	var n7, n8, hq, n9, oa, ob, aM, hr, oc, z, hs, ht, hu, hv, aN, hw int32
	var hx, hy, od, bk, hz, oe, of, hA, U, hB, hC, dm, og, oh, oi, oj int32
	var hD, hE, hF, hG, hH, hI, hJ, ok, ol, hK, om, on, oo, bl, by, op int32
	var oq, hL, bm, hM, hN, hO, hP, hQ, or, os, ot, hR, hS, hT, ou, ov int32
	var ow, ox, hU, p, hV, oy, oz, hW, oA, oB, oC, A, hX, hY, hZ, oD int32
	var oE, h0, h1, dn, oF, h2, do, h3, h4, av, aw, oG, oH, h5, cn, oI int32
	var dp, h6, dq, h7, h8, dr, ds, oJ, h9, ia, oK, oL, oM, ib, ic, dt int32
	var oN, id, oO, ie, oP, oQ, V, co, ig, oR, oS, ih, oT, oU, oV, q int32
	var bz, du, ii, ij, oW, oX, ik, oY, oZ, o0, bn, dv, o1, o2, W, il int32
	var im, in, io, ip, iq, ir, u, is, it, o3, o4, iu, o5, o6, o7, cp int32
	var aO, o8, iv, o9, pa, pb, iw, ix, iy, pc, pd, pe, iz, pf, pg, ph int32
	var pi, cq, dw, iA, iB, iC, iD, iE, bA, iF, iG, cr, pj, iH, iI, iJ int32
	var iK, iL, iM, iN, iO, iP, iQ, iR, iS, dx, dy, dz, dA, dB, dC, bB int32
	var bC, bD, bE, bF, bG, bH, iT, ax, aP, iU, iV, iW, pk, dD, pl, bI int32
	var iX, iY, pm, pn, po, iZ, al, pp, i0, pq, i1, pr, ps, X, i2, i3 int32
	var i4, pt, pu, bJ, i5, i6, i7, pv, pw, dE, dF, i8, i9, ja, jb, bK int32
	var bo, jc, jd, je, aQ, jf, jg, jh, ji, jj, jk, dG, px, dH, py, dI int32
	var jl, jm, cs, jn, jo, jp, dJ, bL, bM, aR, bN, jq, jr, js, jt, ju int32
	var jv, jw, jx, dK, jy, jz, jA, jB, jC, jD, jE, jF, jG, ct, cu, aS int32
	var jH, jI, jJ, jK, jL, jM, jN, jO, jP, jQ, am, Y, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, bO, B, an, pz, jR, pA, jS, pB int32
	var pC, ao, jT, jU, jV, pD, pE, jW, pF, pG, pH, ap, pI, pJ, pK, jX int32
	var pL, pM, C, jY, jZ, j0, j1, j2, pN, pO, j3, pP, pQ, pR, i, pS int32
	var pT, pU, pV, pW, pX, pY, bP, j4, j5, dL, pZ, dM, j6, j7, aq, j8 int32
	var p0, j9, p1, ka, p2, p3, dN, p4, p5, p6, p7, dO, bQ, kb, kc, kd int32
	var ke, kf, p8, kg, kh, ay, bR, bS, ki, kj, kk, kl, km, kn, bT, a5 int32
	var a6, a7, cv, ko, kp, kq, kr, ks, kt, ku, kv, kw, kx, ky, kz, kA int32
	var kB, kC, kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN, kO, dP, D int32
	var E, F, v, G, H, I, J, K, L, N, O, P, kP, kQ, bU, dQ int32
	var dR, dS, dT, dU, bV, dV, dW, dX, dY, dZ, d0, d1, d2, kR, kS, d3 int32
	var d4, Q, a8, a9, ba, bb, cw, bp, bW, bX, bY, bc, bZ, b0, bd, cx int32
	var kT, kU, cy, kV, kW, kX, kY, kZ, k0, k1, k2, k3, k4, k5, k6, k7 int32
	var k8, k9, p9, cz, cA, d5, cB, cC, cD, cE, cF, d6, la, b1, b2, az int32
	var aA, aB, aC, aD, lb, lc, ld, le, lf, lg, lh, li, lj, lk int32
	_, _, _ = lA, lP, lU
	d7 = 0
	ll = m.G0
	b = ll - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d7
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < d8 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d8 + 1
bJ:
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d9
	lm = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	b3 = m.Env.PyObject_VectorcallMethod(m, ln, b+24, int32(-2147483647), d9)
	a = m.M
	ea = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ea {
		goto ac
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = eb
	if eb != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
ac:
	ec = 0
	if b3 != 0 {
		goto bK
	}
	d3 = ec
	d4 = 345
ad:
	Q = 0
	a8 = Q
	a9 = Q
	ba = Q
	bb = d3
	cw = d4
	bp = Q
	bW = Q
	bX = Q
	bY = Q
	bc = Q
	bZ = Q
	b0 = Q
	bd = Q
s:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if cx == 0 {
		goto t
	}
	kT = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < kT {
		goto t
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = kU
	if kU != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
t:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if cy == 0 {
		goto u
	}
	kV = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < kV {
		goto u
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = kW
	if kW != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
u:
	if bc == 0 {
		goto v
	}
	kX = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < kX {
		goto v
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = kY
	if kY != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
v:
	if a9 == 0 {
		goto w
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < kZ {
		goto w
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = k0
	if k0 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
w:
	if ba == 0 {
		goto x
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < k1 {
		goto x
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = k2
	if k2 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
x:
	if bd == 0 {
		goto y
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < k3 {
		goto y
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = k4
	if k4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
y:
	if a8 == 0 {
		goto z
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < k5 {
		goto z
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = k6
	if k6 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
z:
	if bb == 0 {
		goto A
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < k7 {
		goto A
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = k8
	if k8 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
A:
	k9 = m.G1
	Fn8157(m, k9+75407, cw, k9+1010)
	a = m.M
	if bp != 0 {
		goto bL
	}
	b1 = b
	b2 = 0
	az = bW
	aA = bX
	aB = bY
	aC = bZ
	aD = b0
h:
	if aD == 0 {
		goto B
	}
	lb = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < lb {
		goto B
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = lc
	if lc != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
B:
	if aA == 0 {
		goto C
	}
	ld = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ld {
		goto C
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = le
	if le != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
C:
	if aC == 0 {
		goto D
	}
	lf = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < lf {
		goto D
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = lg
	if lg != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
D:
	if az == 0 {
		goto E
	}
	lh = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < lh {
		goto E
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = li
	if li != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
E:
	if aB == 0 {
		goto F
	}
	lj = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < lj {
		goto F
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = lk
	if lk != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
F:
	m.G0 = b1 + 48
	return b2
ae:
	if 1073741823 < d5 {
		b1 = cz
		b2 = cA
		az = cB
		aA = cC
		aB = cD
		aC = cE
		aD = cF
		goto h
	}
	la = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = la
	if la != 0 {
		b1 = cz
		b2 = cA
		az = cB
		aA = cC
		aB = cD
		aC = cE
		aD = cF
		goto h
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
	b1 = cz
	b2 = cA
	az = cB
	aA = cC
	aB = cD
	aC = cE
	aD = cF
	goto h
bK:
	ed = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < ed {
		goto af
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = ee
	if ee != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
af:
	l = m.Env.PyDict_New(m)
	a = m.M
	if l == 0 {
		d3 = ec
		d4 = 346
		goto ad
	}
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ef
	lo = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[199])))
	lp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(lp)+72))
	if eh == ef {
		goto bM
	}
	lq = m.T0[eh].(func(*base.Module, int32, int32) int32)(m, l0, eg)
	a = m.M
	Z = lq
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Z
	be = 347
	cG = 0
	if Z == cG {
		a5 = be
		a6 = l
		a7 = cG
		goto c
	}
	ei = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	ls = m.G9
	lt = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[200])))
	if ei == ls {
		goto bO
	}
	lu = m.G10
	if ei != lu {
		goto bP
	}
bO:
	lv = Fn8343(m, Z, ej)
	a = m.M
	j = lv
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	if j == 0 {
		a5 = be
		a6 = l
		a7 = cG
		goto c
	}
	ek = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ek {
		goto ag
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = el
	if el != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ag:
	em = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = em
	lx = m.G5
	if j != lx {
		goto bR
	}
	en = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = en + 21148
	ly = m.G4
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	lA = m.Env.PyErr_Format(m, lz, en+106304, b)
	a = m.M
	a5 = be
	a6 = l
	a7 = em
c:
	cv = 0
	ko = a5
	kp = a6
	kq = a7
	kr = cv
	ks = cv
	kt = cv
	ku = cv
bS:
	kv = 0
	kw = ko
	kx = kp
	ky = kq
	kz = kv
	kA = kr
	kB = ks
	kC = kv
	kD = kt
	kE = ku
bT:
	kF = kw
	kG = kx
	kH = ky
	kI = kz
	kJ = kA
	kK = kB
	kL = kC
	kM = 0
	kN = kD
	kO = kE
bU:
	dP = 0
	D = dP
	E = dP
	F = kF
	v = kG
	G = kH
	H = kI
	I = kJ
	J = kK
	K = kL
	L = kM
	N = kN
	O = kO
	P = dP
a:
	kP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < kP {
		goto ah
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = kQ
	if kQ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ah:
	bU = 0
	if H == bU {
		a8 = bU
		a9 = D
		ba = E
		bb = bU
		cw = F
		bp = G
		bW = I
		bX = J
		bY = K
		bc = L
		bZ = N
		b0 = O
		bd = P
		goto s
	}
	dQ = D
	dR = E
	dS = bU
	dT = F
	dU = G
	bV = H
	dV = I
	dW = J
	dX = K
	dY = L
	dZ = N
	d0 = O
	d1 = P
	d2 = bU
ai:
	kR = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < kR {
		goto aj
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = kS
	if kS != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
aj:
	a8 = d2
	a9 = dQ
	ba = dR
	bb = dS
	cw = dT
	bp = dU
	bW = dV
	bX = dW
	bY = dX
	bc = dY
	bZ = dZ
	b0 = d0
	bd = d1
	goto s
bM:
	lr = m.Env.PyObject_GetAttr(m, l0, eg)
	a = m.M
	Z = lr
	goto bN
bP:
	lw = m.Env.PyObject_GetItem(m, Z, ej)
	a = m.M
	j = lw
	goto bQ
bR:
	eo = *(*int32)(unsafe.Add(a, uint32(j)+4))
	lB = m.G9
	lC = m.G1
	if eo == lB {
		goto bV
	}
	ep = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[201])))
	lD = m.G10
	if eo != lD {
		goto bW
	}
bV:
	eq = m.Env.PyDict_Size(m, j)
	a = m.M
	er = *(*int32)(unsafe.Add(a, uint32(j)))
	if er <= 1073741823 {
		goto bX
	}
	bq = j
	cJ = eq
	cK = 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bq
	if bq != 0 {
		bf = bq
		ey = cJ
		ez = cK
		goto al
	}
	a5 = be
	a6 = l
	a7 = 0
	goto c
al:
	eA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eA {
		goto am
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eB
	if eB != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
am:
	b6 = b + 28
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aF
	r = aF
	s = aF
G:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	lH = Fn8380(m, bf, ey, b+44, b+40, b+36, ez)
	a = m.M
	switch lH + 1 {
	case 0:
		bR = r
		bS = s
		ki = aF
		goto bY
	case 1:
		goto bZ
	default:
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if s == 0 {
		goto H
	}
	eC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eC {
		goto H
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eD
	if eD != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
H:
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eE
	R = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if r == eE {
		goto I
	}
	eF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eF {
		goto I
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eG
	if eG != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
I:
	eH = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[202])))
	b7 = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[203])))
	lJ = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	bs = m.Env.X_PyDict_GetItem_KnownHash(m, lI, b7, lJ)
	a = m.M
	if bs == 0 {
		goto b0
	}
	eI = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < eI {
		an = bs
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = eI + 1
	an = bs
an:
	pz = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = an
	pA = *(*int32)(unsafe.Add(a, uint32(an)+4))
	jS = *(*int32)(unsafe.Add(a, uint32(pA)+72))
	if jS == 0 {
		goto b1
	}
	pB = m.T0[jS].(func(*base.Module, int32, int32) int32)(m, an, jR)
	a = m.M
	ao = pB
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ao
	if ao == 0 {
		ay = aF
		goto b
	}
	jT = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < jT {
		goto ao
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = jU
	if jU != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ao:
	jV = *(*int32)(unsafe.Add(a, uint32(R)+4))
	pD = m.G9
	pE = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[205])))
	if jV == pD {
		goto b3
	}
	pF = m.G10
	if jV != pF {
		goto b4
	}
b3:
	pG = Fn8343(m, R, jW)
	a = m.M
	ap = pG
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ap
	if ap == 0 {
		ay = aF
		goto b
	}
	pI = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	pJ = int32(*(*uint8)(unsafe.Add(a, uint32(pI)+87)))
	if pJ&16 == 0 {
		goto ap
	}
	pK = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	jX = *(*int32)(unsafe.Add(a, uint32(pK)+72))
	if jX == 0 {
		goto ap
	}
	pL = m.T0[jX].(func(*base.Module, int32, int32) int32)(m, ao, ap)
	a = m.M
	C = pL
b6:
	if C == 0 {
		ay = aF
		goto b
	}
	jY = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < jY {
		goto aq
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = jZ
	if jZ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aq:
	j0 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < j0 {
		goto ar
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = j1
	if j1 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	j2 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	pN = m.G9
	pO = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[206])))
	if j2 == pN {
		goto b7
	}
	pP = m.G10
	if j2 != pP {
		goto b8
	}
b7:
	pQ = Fn8343(m, R, j3)
	a = m.M
	i = pQ
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	if i == 0 {
		goto i
	}
	pS = m.G5
	if i != pS {
		goto ca
	}
	pT = m.G1
	pU = m.G16
	pV = *(*int32)(unsafe.Add(a, uint32(pU)))
	m.Env.PyErr_SetString(m, pV, pT+66863)
	a = m.M
	ay = C
b:
	bR = R
	bS = br
	ki = ay
bY:
	if bS == 0 {
		goto J
	}
	kj = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < kj {
		goto J
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = kk
	if kk != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
J:
	kl = 0
	if bR == kl {
		goto K
	}
	km = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < km {
		goto K
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = kn
	if kn != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
K:
	bT = 0
	kF = be
	kG = l
	kH = kl
	kI = bf
	kJ = bT
	kK = bT
	kL = bT
	kM = ki
	kN = bT
	kO = bT
	goto bU
as:
	bf = aE
	ey = 0
	ez = et
	goto al
bW:
	if ep == 0 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	et = 0
	aE = m.Env.PyObject_VectorcallMethod(m, ep, b+24, int32(-2147483647), et)
	a = m.M
	if aE != 0 {
		goto cc
	}
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eu
	a5 = be
	a6 = l
	a7 = eu
	goto c
bX:
	es = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = er + es
	bq = j
	cJ = eq
	cK = es
	goto ak
j:
	bq = b4
	cJ = b5
	cK = 0
	goto ak
cb:
	lG = m.Env.PyObject_GetIter(m, j)
	a = m.M
	b4 = lG
	b5 = 0
	goto j
cc:
	ev = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	lE = m.G13
	if ev == lE {
		goto as
	}
	lF = m.G11
	if ev == lF {
		goto as
	}
	cH = m.Env.PyObject_GetIter(m, aE)
	a = m.M
	cI = 0
	ew = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ew {
		b4 = cH
		b5 = cI
		goto j
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ex
	if ex != 0 {
		b4 = cH
		b5 = cI
		goto j
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	b4 = cH
	b5 = cI
	goto j
cd:
	ay = C
	goto b
bZ:
	eM = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < eM {
		goto at
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = eN
	if eN != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
at:
	if s == 0 {
		goto L
	}
	eO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eO {
		goto L
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eP
	if eP != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
L:
	if r == 0 {
		goto M
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eQ {
		goto M
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eR
	if eR != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
M:
	lV = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[200])))
	lW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(lW)+76))
	if eT == 0 {
		goto ce
	}
	lX = m.T0[eT].(func(*base.Module, int32, int32, int32) int32)(m, l0, eS, l)
	a = m.M
	eU = lX
cf:
	cL = 0
	if cL <= eU {
		goto cg
	}
	a5 = 346
	a6 = l
	a7 = cL
	goto c
b0:
	eJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eJ == 0 {
		goto ch
	}
	lK = m.G20
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	lM = m.Env.PyErr_GivenExceptionMatches(m, eJ, lL)
	a = m.M
	if lM == 0 {
		goto au
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ch:
	lN = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[207])))
	lP = m.Env.PyObject_GetOptionalAttr(m, lO, b7, b+24)
	a = m.M
	eK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if eK != 0 {
		an = eK
		goto an
	}
	lQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if lQ != 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b7
	lR = m.G1
	lS = m.G17
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	lU = m.Env.PyErr_Format(m, lT, lR+77078, b+16)
	a = m.M
au:
	eL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eL
	ay = eL
	goto b
ce:
	lY = m.Env.PyObject_SetAttr(m, l0, eS, l)
	a = m.M
	eU = lY
	goto cf
cg:
	eV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eV {
		goto av
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eW
	if eW != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
av:
	eX = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[202])))
	cM = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[203])))
	l1 = *(*int32)(unsafe.Add(a, uint32(cM)+12))
	bt = m.Env.X_PyDict_GetItem_KnownHash(m, lZ, cM, l1)
	a = m.M
	if bt == 0 {
		goto ci
	}
	eY = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < eY {
		aa = bt
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = eY + 1
	aa = bt
aw:
	l5 = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[208])))
	l6 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(l6)+72))
	if e2 == 0 {
		goto cj
	}
	l7 = m.T0[e2].(func(*base.Module, int32, int32) int32)(m, aa, e1)
	a = m.M
	S = l7
ck:
	if S != 0 {
		goto cl
	}
	a5 = 349
	a6 = aa
	a7 = cL
	goto c
ax:
	d3 = 0
	d4 = 349
	goto ad
ci:
	eZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eZ == 0 {
		goto cm
	}
	l2 = m.G20
	l3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	l4 = m.Env.PyErr_GivenExceptionMatches(m, eZ, l3)
	a = m.M
	if l4 == 0 {
		goto ax
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cm:
	e0 = Fn8160(m, cM)
	a = m.M
	if e0 == 0 {
		goto ax
	}
	aa = e0
	goto aw
cj:
	l8 = m.Env.PyObject_GetAttr(m, aa, e1)
	a = m.M
	S = l8
	goto ck
cl:
	e3 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < e3 {
		goto ay
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = e4
	if e4 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ay:
	l9 = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[199])))
	ma = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(ma)+72))
	if e6 == 0 {
		goto cn
	}
	mb = m.T0[e6].(func(*base.Module, int32, int32) int32)(m, l0, e5)
	a = m.M
	ab = mb
co:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ab
	cN = 0
	if ab == cN {
		bO = cN
		goto k
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	md = m.G9
	me = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[209])))
	if e7 == md {
		goto cp
	}
	mf = m.G10
	if e7 != mf {
		goto cq
	}
cp:
	mg = Fn8343(m, ab, e8)
	a = m.M
	n = mg
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	if n == 0 {
		bO = cN
		goto k
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < e9 {
		goto az
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fa
	if fa != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
az:
	fb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fb
	mi = m.G5
	if n != mi {
		goto cs
	}
	mj = m.G1
	mk = m.G16
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	m.Env.PyErr_SetString(m, ml, mj+66863)
	a = m.M
	bO = fb
k:
	B = 0
	dQ = B
	dR = B
	dS = bO
	dT = 349
	dU = B
	bV = S
	dV = B
	dW = B
	dX = B
	dY = B
	dZ = B
	d0 = B
	d1 = B
	d2 = B
	goto ai
cn:
	mc = m.Env.PyObject_GetAttr(m, l0, e5)
	a = m.M
	ab = mc
	goto co
cq:
	mh = m.Env.PyObject_GetItem(m, ab, e8)
	a = m.M
	n = mh
	goto cr
cs:
	mm = *(*int32)(unsafe.Add(a, uint32(n)+4))
	mn = m.G9
	if mm != mn {
		goto ct
	}
	mo = *(*int32)(unsafe.Add(a, uint32(n)))
	if mo != 1 {
		goto cu
	}
	w = n
f:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cO
	mq = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[210])))
	mr = *(*int32)(unsafe.Add(a, uint32(S)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(mr)+64))
	if fi == cO {
		goto cv
	}
	ms = m.G1
	mt = m.Env.Py_EnterRecursiveCall(m, ms+14034)
	a = m.M
	if mt != 0 {
		goto N
	}
	cP = m.T0[fi].(func(*base.Module, int32, int32, int32) int32)(m, S, fh, w)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cP == 0 {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cP
	d = cP
cx:
	fl = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fl {
		goto aA
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fm
	if fm != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aA:
	fn = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fn {
		goto aB
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fo
	if fo != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aB:
	my = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[199])))
	mz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fq = *(*int32)(unsafe.Add(a, uint32(mz)+72))
	if fq == 0 {
		goto cy
	}
	mA = m.T0[fq].(func(*base.Module, int32, int32) int32)(m, l0, fp)
	a = m.M
	ac = mA
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ac
	fr = 0
	fs = 350
	if ac == fr {
		goto aC
	}
	ft = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	mC = m.G9
	mD = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[211])))
	if ft == mC {
		goto cA
	}
	mE = m.G10
	if ft != mE {
		goto cB
	}
cA:
	mF = Fn8343(m, ac, fu)
	a = m.M
	x = mF
cC:
	if x == 0 {
		goto aC
	}
	fv = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fv {
		goto aD
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fw
	if fw != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aD:
	fx = *(*int32)(unsafe.Add(a, uint32(x)+4))
	mH = m.G11
	if fx == mH {
		goto cD
	}
	mI = m.G13
	if fx != mI {
		goto cE
	}
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x
	fy = 0
	fz = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fz {
		bv = fy
		cd = fy
		goto O
	}
	fA = fz + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = fA
	fB = 0
	cS = fA
	cb = fB
	cc = fB
cF:
	if 1073741823 < cS {
		bv = cb
		cd = cc
		goto O
	}
	fE = cS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fE
	if fE != 0 {
		bv = cb
		cd = cc
		goto O
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	bv = cb
	cd = cc
O:
	cT = 0
	e = cT
	f = cT
	g = cT
	ad = cd
P:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bv != 0 {
		goto cG
	}
	mL = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	mM = m.G11
	fF = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	if mL != mM {
		goto cH
	}
	if fF <= ad {
		goto l
	}
	mN = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(mN+ad<<2)))
	fG = *(*int32)(unsafe.Add(a, uint32(cU)))
	if fG < 1073741824 {
		fI = fG
		cW = cU
		goto aE
	}
	cX = cU
aF:
	cm = ad + 1
	c = cX
cI:
	if g == 0 {
		goto Q
	}
	hn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hn {
		goto Q
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ho
	if ho != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Q:
	hp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n7 = m.G9
	n8 = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[212])))
	if hp == n7 {
		goto cJ
	}
	n9 = m.G10
	if hp != n9 {
		goto cK
	}
cJ:
	oa = Fn8343(m, c, hq)
	a = m.M
	aM = oa
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aM
	if aM != 0 {
		goto cM
	}
	hv = 0
cN:
	aN = 0
	aT = aN
	aU = aN
	aV = aN
	aW = hv
	aX = 351
	aY = aN
	aZ = e
	a0 = aN
	a1 = aN
	a2 = f
	a3 = c
	a4 = aN
d:
	a8 = aT
	a9 = aU
	ba = aV
	bb = aW
	cw = aX
	bp = d
	bW = aY
	bX = aZ
	bY = a0
	bc = a1
	bZ = a2
	b0 = a3
	bd = a4
	goto s
aG:
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	w = fg
	goto f
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b9
	mp = m.G9
	ca = Fn8150(m, mp, b+28, -2147483647, b9)
	a = m.M
	if ca == b9 {
		bO = b9
		goto k
	}
	fe = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fe {
		w = ca
		goto f
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ff
	if ff != 0 {
		w = ca
		goto f
	}
	fg = ca
	goto aG
cu:
	b8 = m.Env.PyDict_Copy(m, n)
	a = m.M
	if b8 == 0 {
		bO = 0
		goto k
	}
	fc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fc {
		w = b8
		goto f
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fd
	if fd == 0 {
		fg = b8
		goto aG
	}
	w = b8
	goto f
aH:
	bu = 0
	kw = 349
	kx = w
	ky = fk
	kz = S
	kA = bu
	kB = bu
	kC = bu
	kD = bu
	kE = bu
	goto bT
cv:
	cQ = m.Env.PyObject_Call(m, S, fh, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cQ
	if cQ != 0 {
		d = cQ
		goto cx
	}
	fk = cO
	goto aH
N:
	fj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fj
	fk = fj
	goto aH
cw:
	mu = m.Env.PyErr_Occurred(m)
	a = m.M
	if mu != 0 {
		goto N
	}
	mv = m.G1
	mw = m.G24
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	m.Env.PyErr_SetString(m, mx, mv+52899)
	a = m.M
	goto N
cy:
	mB = m.Env.PyObject_GetAttr(m, l0, fp)
	a = m.M
	ac = mB
	goto cz
aC:
	Y = 0
	aT = Y
	aU = Y
	aV = Y
	aW = fr
	aX = fs
	aY = Y
	aZ = Y
	a0 = Y
	a1 = Y
	a2 = Y
	a3 = Y
	a4 = Y
	goto d
cB:
	mG = m.Env.PyObject_GetItem(m, ac, fu)
	a = m.M
	x = mG
	goto cC
aI:
	am = 0
	D = am
	E = am
	F = 350
	v = x
	G = d
	H = am
	I = am
	J = am
	K = am
	L = am
	N = am
	O = fC
	P = am
	goto a
cE:
	cR = m.Env.PyObject_GetIter(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cR
	fC = 0
	if cR == fC {
		goto aI
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	fD = *(*int32)(unsafe.Add(a, uint32(mJ)+112))
	if fD == 0 {
		goto aI
	}
	mK = *(*int32)(unsafe.Add(a, uint32(x)))
	cS = mK
	cb = fD
	cc = -1
	goto cF
aJ:
	aT = jH
	aU = jI
	aV = jJ
	aW = jK
	aX = jL
	aY = jM
	aZ = z
	a0 = jN
	a1 = jO
	a2 = jP
	a3 = c
	a4 = jQ
	goto d
m:
	aS = 0
	jH = aS
	jI = aS
	jJ = aS
	jK = ct
	jL = cu
	jM = aS
	jN = aS
	jO = aS
	jP = f
	jQ = aS
	goto aJ
aK:
	ko = jE
	kp = jF
	kq = d
	kr = jG
	ks = z
	kt = f
	ku = c
	goto bS
aL:
	ct = dm
	cu = 353
	goto m
aM:
	D = jy
	E = jz
	F = 356
	v = p
	G = d
	H = jA
	I = jB
	J = z
	K = jC
	L = jD
	N = f
	O = c
	P = 0
	goto a
aN:
	dK = 0
	jy = dK
	jz = dK
	jA = jv
	jB = jw
	jC = jx
	jD = dK
	goto aM
aO:
	jv = jt
	jw = ju
	jx = 0
	goto aN
aP:
	jt = A
	ju = hX
	goto aO
g:
	jq = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < jq {
		goto aQ
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = jr
	if jr != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aQ:
	js = 0
	jy = bL
	jz = bM
	jA = bN
	jB = 0
	jC = js
	jD = js
	goto aM
aR:
	dJ = 0
	bL = dJ
	bM = dJ
	aR = aP
	bN = dJ
	goto g
cO:
	jp = 0
	bL = jo
	bM = jp
	aR = aP
	bN = jp
	goto g
R:
	aL = 0
	aT = aL
	aU = aL
	aV = aL
	aW = dk
	aX = dl
	aY = aL
	aZ = e
	a0 = aL
	a1 = aL
	a2 = f
	a3 = g
	a4 = aL
	goto d
l:
	fL = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fL {
		goto aS
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fM
	if fM != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aS:
	mR = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[199])))
	mS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(mS)+72))
	if fO == 0 {
		goto cP
	}
	mT = m.T0[fO].(func(*base.Module, int32, int32) int32)(m, l0, fN)
	a = m.M
	ae = mT
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ae
	cY = 0
	cZ = 358
	if ae == cY {
		dk = cY
		dl = cZ
		goto R
	}
	fP = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	mV = m.G9
	mW = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[213])))
	if fP == mV {
		goto cR
	}
	mX = m.G10
	if fP != mX {
		goto cS
	}
cR:
	mY = Fn8343(m, ae, fQ)
	a = m.M
	y = mY
cT:
	if y == 0 {
		dk = cY
		dl = cZ
		goto R
	}
	fR = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fR {
		goto aT
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fS
	if fS != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aT:
	fT = *(*int32)(unsafe.Add(a, uint32(y)+4))
	m0 = m.G11
	if fT == m0 {
		goto cU
	}
	m1 = m.G13
	if fT != m1 {
		goto cV
	}
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	fU = 0
	fV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fV {
		cg = fU
		bw = fU
		goto S
	}
	fW = fV + 1
	*(*int32)(unsafe.Add(a, uint32(y))) = fW
	fX = 0
	ce = fX
	c1 = fW
	cf = fX
cW:
	if 1073741823 < c1 {
		cg = ce
		bw = cf
		goto S
	}
	f0 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = f0
	if f0 != 0 {
		cg = ce
		bw = cf
		goto S
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	cg = ce
	bw = cf
S:
	f1 = 0
	af = cg
	aG = f1
	o = f1
T:
	as = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bw != 0 {
		goto cX
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	m5 = m.G11
	f2 = *(*int32)(unsafe.Add(a, uint32(as)+8))
	if m4 != m5 {
		goto cY
	}
	if f2 <= af {
		goto n
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(as)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(m6+af<<2)))
	f3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	if f3 < 1073741824 {
		f5 = f3
		c4 = c2
		goto aU
	}
	c5 = c2
aV:
	ch = af + 1
	h = c5
cZ:
	Fn8127(m, aG)
	a = m.M
	t = m.Env.PyDict_New(m)
	a = m.M
	if t != 0 {
		goto c0
	}
	bh = 0
	aT = bh
	aU = bh
	aV = bh
	aW = bh
	aX = 360
	aY = h
	aZ = e
	a0 = o
	a1 = bh
	a2 = f
	a3 = g
	a4 = bh
	goto d
cG:
	fJ = m.T0[bv].(func(*base.Module, int32) int32)(m, ar)
	a = m.M
	if fJ != 0 {
		cm = ad
		c = fJ
		goto cI
	}
	fK = m.Env.PyErr_Occurred(m)
	a = m.M
	if fK == 0 {
		goto l
	}
	mO = m.G15
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	mQ = Fn8191(m, fK, mP)
	a = m.M
	if mQ != 0 {
		goto c1
	}
	dk = 0
	dl = fs
	goto R
aE:
	*(*int32)(unsafe.Add(a, uint32(cW))) = fI + 1
	cX = cW
	goto aF
cH:
	if fF <= ad {
		goto l
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ar+ad<<2+16)))
	fH = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < fH {
		cX = cV
		goto aF
	}
	fI = fH
	cW = cV
	goto aE
c1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
cP:
	mU = m.Env.PyObject_GetAttr(m, l0, fN)
	a = m.M
	ae = mU
	goto cQ
cS:
	mZ = m.Env.PyObject_GetItem(m, ae, fQ)
	a = m.M
	y = mZ
	goto cT
aW:
	bj = 0
	D = bj
	E = bj
	F = 358
	v = y
	G = d
	H = bj
	I = fY
	J = e
	K = bj
	L = bj
	N = f
	O = g
	P = bj
	goto a
cV:
	c0 = m.Env.PyObject_GetIter(m, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c0
	fY = 0
	if c0 == fY {
		goto aW
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	fZ = *(*int32)(unsafe.Add(a, uint32(m2)+112))
	if fZ == 0 {
		goto aW
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(y)))
	ce = -1
	c1 = m3
	cf = fZ
	goto cW
aX:
	dj = 0
	D = dj
	E = dj
	F = 360
	v = t
	G = d
	H = hl
	I = h
	J = e
	K = o
	L = hm
	N = f
	O = g
	P = dj
	goto a
U:
	hl = dh
	hm = di
	goto aX
aY:
	hk = 0
	D = hk
	E = hk
	F = 360
	v = t
	G = d
	H = hh
	I = h
	J = e
	K = o
	L = hi
	N = f
	O = g
	P = hj
	goto a
aZ:
	dg = 0
	D = dg
	E = dg
	F = 361
	v = t
	G = d
	H = dg
	I = h
	J = e
	K = o
	L = gs
	N = f
	O = g
	P = hg
	goto a
c2:
	bi = 0
	aT = bi
	aU = bi
	aV = bi
	aW = bi
	aX = 363
	aY = h
	aZ = e
	a0 = aK
	a1 = bi
	a2 = f
	a3 = g
	a4 = bi
	goto d
n:
	f8 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < f8 {
		goto a0
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = f9
	if f9 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	ga = *(*int32)(unsafe.Add(a, uint32(d)))
	if ga <= 1073741823 {
		goto c3
	}
	b1 = b
	b2 = d
	az = aG
	aA = e
	aB = o
	aC = f
	aD = g
	goto h
cX:
	f6 = m.T0[bw].(func(*base.Module, int32) int32)(m, as)
	a = m.M
	if f6 != 0 {
		ch = af
		h = f6
		goto cZ
	}
	f7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f7 == 0 {
		goto n
	}
	m7 = m.G15
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	m9 = Fn8191(m, f7, m8)
	a = m.M
	if m9 != 0 {
		goto c4
	}
	bg = 0
	aT = bg
	aU = bg
	aV = bg
	aW = bg
	aX = cZ
	aY = aG
	aZ = e
	a0 = o
	a1 = bg
	a2 = f
	a3 = g
	a4 = bg
	goto d
aU:
	*(*int32)(unsafe.Add(a, uint32(c4))) = f5 + 1
	c5 = c4
	goto aV
cY:
	if f2 <= af {
		goto n
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(as+af<<2+16)))
	f4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < f4 {
		c5 = c3
		goto aV
	}
	f5 = f4
	c4 = c3
	goto aU
c4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
c3:
	gb = ga + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = gb
	cz = b
	cA = d
	d5 = gb
	cB = aG
	cC = e
	cD = o
	cE = f
	cF = g
	d6 = d
	goto ae
c0:
	ci = 0
	na = m.G1
	nb = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[203])))
	at = Fn8149(m, nb)
	a = m.M
	if at == 0 {
		hl = 0
		hm = ci
		goto aX
	}
	nc = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[213])))
	nd = *(*int32)(unsafe.Add(a, uint32(at)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(nd)+72))
	if gd == 0 {
		goto c5
	}
	ne = m.T0[gd].(func(*base.Module, int32, int32) int32)(m, at, gc)
	a = m.M
	ag = ne
c6:
	if ag == 0 {
		dh = at
		di = ci
		goto U
	}
	ge = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ge {
		goto a1
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gf
	if gf != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
a1:
	ng = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[214])))
	nh = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	gh = *(*int32)(unsafe.Add(a, uint32(nh)+72))
	if gh == 0 {
		goto c7
	}
	ni = m.T0[gh].(func(*base.Module, int32, int32) int32)(m, ag, gg)
	a = m.M
	ah = ni
c8:
	if ah != 0 {
		goto c9
	}
	hh = 0
	hi = ci
	hj = ag
	goto aY
c5:
	nf = m.Env.PyObject_GetAttr(m, at, gc)
	a = m.M
	ag = nf
	goto c6
c7:
	nj = m.Env.PyObject_GetAttr(m, ag, gg)
	a = m.M
	ah = nj
	goto c8
c9:
	gi = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gi {
		goto a2
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gj
	if gj != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
a2:
	nk = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[215])))
	nl = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	gl = *(*int32)(unsafe.Add(a, uint32(nl)+72))
	if gl == 0 {
		goto da
	}
	nm = m.T0[gl].(func(*base.Module, int32, int32) int32)(m, ah, gk)
	a = m.M
	aH = nm
db:
	if aH == 0 {
		dh = ah
		di = ci
		goto U
	}
	gm = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gm {
		goto a3
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gn
	if gn != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
a3:
	gp = 0
	no = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[214])))
	nq = m.Env.PyDict_SetItem(m, t, np, aH)
	a = m.M
	if gp <= nq {
		goto dc
	}
	hh = gp
	hi = 0
	hj = aH
	goto aY
da:
	nn = m.Env.PyObject_GetAttr(m, ah, gk)
	a = m.M
	aH = nn
	goto db
dc:
	gq = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gq {
		goto a4
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gr
	if gr != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
a4:
	gs = 0
	nr = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[203])))
	au = Fn8149(m, ns)
	a = m.M
	if au != 0 {
		goto dd
	}
	gz = 0
de:
	c6 = 0
	D = c6
	E = c6
	F = 361
	v = t
	G = d
	H = gz
	I = h
	J = e
	K = o
	L = gs
	N = f
	O = g
	P = c6
	goto a
df:
	gA = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gA {
		goto a5
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gB
	if gB != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
a5:
	nB = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[216])))
	nC = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	gD = *(*int32)(unsafe.Add(a, uint32(nC)+72))
	if gD == 0 {
		goto dg
	}
	nD = m.T0[gD].(func(*base.Module, int32, int32) int32)(m, aj, gC)
	a = m.M
	aI = nD
dh:
	if aI == 0 {
		hg = aj
		goto aZ
	}
	gE = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gE {
		goto a6
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gF
	if gF != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
a6:
	gG = 0
	nF = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[217])))
	nH = m.Env.PyDict_SetItem(m, t, nG, aI)
	a = m.M
	if nH < gG {
		dh = aI
		di = gG
		goto U
	}
	gH = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gH {
		goto a7
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = gI
	if gI != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
a7:
	gJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	nI = m.G9
	nJ = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[218])))
	if gJ == nI {
		goto di
	}
	nK = m.G10
	if gJ != nK {
		goto dj
	}
di:
	nL = Fn8343(m, h, gK)
	a = m.M
	aJ = nL
dk:
	if aJ != 0 {
		goto dl
	}
	gL = 0
dm:
	c7 = 0
	D = c7
	E = c7
	F = 362
	v = t
	G = d
	H = gL
	I = h
	J = e
	K = o
	L = 0
	N = f
	O = g
	P = c7
	goto a
dd:
	nt = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[213])))
	nu = *(*int32)(unsafe.Add(a, uint32(au)+4))
	gu = *(*int32)(unsafe.Add(a, uint32(nu)+72))
	if gu == 0 {
		goto dn
	}
	nv = m.T0[gu].(func(*base.Module, int32, int32) int32)(m, au, gt)
	a = m.M
	ai = nv
do:
	if ai == 0 {
		hg = au
		goto aZ
	}
	gv = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gv {
		goto a8
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gw
	if gw != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
a8:
	nx = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[217])))
	ny = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	gy = *(*int32)(unsafe.Add(a, uint32(ny)+72))
	if gy == 0 {
		goto dp
	}
	nz = m.T0[gy].(func(*base.Module, int32, int32) int32)(m, ai, gx)
	a = m.M
	aj = nz
dq:
	if aj != 0 {
		goto df
	}
	gz = ai
	goto de
dn:
	nw = m.Env.PyObject_GetAttr(m, au, gt)
	a = m.M
	ai = nw
	goto do
dp:
	nA = m.Env.PyObject_GetAttr(m, ai, gx)
	a = m.M
	aj = nA
	goto dq
dg:
	nE = m.Env.PyObject_GetAttr(m, aj, gC)
	a = m.M
	aI = nE
	goto dh
dj:
	nM = m.Env.PyObject_GetItem(m, h, gK)
	a = m.M
	aJ = nM
	goto dk
dr:
	gM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gM {
		goto a9
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gN
	if gN != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
a9:
	gO = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < gO {
		goto ba
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = gP
	if gP != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ba:
	Fn8127(m, o)
	a = m.M
	nN = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[219])))
	nO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(nO)+72))
	if gR == 0 {
		goto ds
	}
	nP = m.T0[gR].(func(*base.Module, int32, int32) int32)(m, d, gQ)
	a = m.M
	T = nP
dt:
	if T == 0 {
		goto bb
	}
	gS = *(*int32)(unsafe.Add(a, uint32(h)+4))
	nR = m.G9
	nS = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[206])))
	if gS == nR {
		goto du
	}
	nT = m.G10
	if gS != nT {
		goto dv
	}
du:
	nU = Fn8343(m, h, gT)
	a = m.M
	k = nU
dw:
	c8 = 0
	if k != 0 {
		goto dx
	}
	c9 = 0
	gX = c9
	gY = c9
	gZ = c8
	g0 = c9
dy:
	D = gX
	E = gY
	F = 363
	v = T
	G = d
	H = gZ
	I = h
	J = e
	K = aK
	L = g0
	N = f
	O = g
	P = 0
	goto a
dl:
	aK = Fn8343(m, t, aJ)
	a = m.M
	if aK != 0 {
		goto dr
	}
	gL = aJ
	goto dm
ds:
	nQ = m.Env.PyObject_GetAttr(m, d, gQ)
	a = m.M
	T = nQ
	goto dt
bb:
	goto c2
dv:
	nV = m.Env.PyObject_GetItem(m, h, gT)
	a = m.M
	k = nV
	goto dw
e:
	n5 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	n6 = m.G32
	if n5 == n6 {
		goto dz
	}
	g8 = -2147483647
	bx = T
	g9 = b6
	df = 0
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = df
	cl = Fn8150(m, bx, g9, g8, ak)
	a = m.M
	Fn8127(m, df)
	a = m.M
	ha = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ha {
		goto bc
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hb
	if hb != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bc:
	hc = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hc {
		goto bd
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = hd
	if hd != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
bd:
	if cl == 0 {
		goto bb
	}
	he = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < he {
		af = ch
		aG = h
		o = aK
		goto T
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = hf
	if hf != 0 {
		af = ch
		aG = h
		o = aK
		goto T
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
	af = ch
	aG = h
	o = aK
	goto T
be:
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	ak = g3
	goto e
dB:
	g1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < g1 {
		ak = ck
		goto e
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = g2
	if g2 != 0 {
		ak = ck
		goto e
	}
	g3 = ck
	goto be
dx:
	nW = m.G5
	if k != nW {
		goto dC
	}
	nX = m.G1
	nY = m.G16
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)))
	m.Env.PyErr_SetString(m, nZ, nX+66863)
	a = m.M
	n0 = m.G5
	db = n0
	dc = c8
bf:
	gW = 0
	gX = gW
	gY = db
	gZ = dc
	g0 = gW
	goto dy
dC:
	n1 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	n2 = m.G9
	if n1 != n2 {
		goto dD
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if n3 != 1 {
		goto dE
	}
	ak = k
	goto e
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	da = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = da
	n4 = m.G9
	ck = Fn8150(m, n4, b+28, -2147483647, da)
	a = m.M
	if ck != 0 {
		goto dB
	}
	db = k
	dc = da
	goto bf
dE:
	cj = m.Env.PyDict_Copy(m, k)
	a = m.M
	if cj == 0 {
		db = k
		dc = c8
		goto bf
	}
	gU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gU {
		ak = cj
		goto e
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gV
	if gV == 0 {
		g3 = cj
		goto be
	}
	ak = cj
	goto e
dz:
	dd = *(*int32)(unsafe.Add(a, uint32(T)+8))
	de = *(*int32)(unsafe.Add(a, uint32(T)+12))
	g4 = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < g4 {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = g4 + 1
dF:
	g5 = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < g5 {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = g5 + 1
dG:
	g6 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < g6 {
		goto bg
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = g7
	if g7 != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bg:
	g8 = 2
	bx = dd
	g9 = b + 24
	df = de
	goto dA
cK:
	ob = m.Env.PyObject_GetItem(m, c, hq)
	a = m.M
	aM = ob
	goto cL
dH:
	if e == 0 {
		goto V
	}
	hw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hw {
		goto V
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hx
	if hx != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	hy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hy {
		bk = c
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hy + 1
	od = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bk = od
dI:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bk
	hz = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = oe
	of = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[221])))
	hA = 0
	U = m.Env.PyObject_VectorcallMethod(m, of, b+24, int32(-2147483646), hA)
	a = m.M
	if bk == hA {
		goto W
	}
	hB = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < hB {
		goto W
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = hC
	if hC != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
W:
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dm
	if U != 0 {
		goto dJ
	}
	ct = dm
	cu = 352
	goto m
cM:
	hr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = hr
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aM
	oc = m.G9
	z = Fn8150(m, oc, b+28, -2147483647, hr)
	a = m.M
	hs = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < hs {
		goto bh
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ht
	if ht != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bh:
	hu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hu
	if z != 0 {
		goto dH
	}
	hv = hu
	goto cN
dJ:
	og = m.G26
	if U == og {
		goto bi
	}
	oh = m.G14
	if U == oh {
		goto bi
	}
	oi = m.G5
	if U != oi {
		goto dK
	}
bi:
	oj = m.G26
	hF = base.B2i32(U == oj)
dL:
	hG = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hG {
		goto bj
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hH
	if hH != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bj:
	if hF == 0 {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l0
	hI = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hI {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = hI + 1
dN:
	hJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ok = m.G9
	ol = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[220])))
	if hJ == ok {
		goto dO
	}
	om = m.G10
	if hJ != om {
		goto dP
	}
dO:
	on = Fn8343(m, c, hK)
	a = m.M
	bl = on
dQ:
	if bl == 0 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bl
	by = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = by
	op = m.G1
	oq = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[222])))
	hL = 0
	bm = m.Env.PyObject_VectorcallMethod(m, oq, b+24, int32(-2147483646), hL)
	a = m.M
	if by == hL {
		goto X
	}
	hM = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < hM {
		goto X
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = hN
	if hN != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	hO = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < hO {
		goto bk
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = hP
	if hP != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bk:
	if bm == 0 {
		goto aL
	}
	hQ = 0
	or = m.G1
	os = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[223])))
	ot = m.Env.PyDict_SetItem(m, z, os, bm)
	a = m.M
	if hQ <= ot {
		goto dR
	}
	jE = 353
	jF = bm
	jG = hQ
	goto aK
dK:
	hD = 0
	hE = m.Env.PyObject_IsTrue(m, U)
	a = m.M
	if hD <= hE {
		hF = hE
		goto dL
	}
	jE = 352
	jF = U
	jG = hD
	goto aK
o:
	hU = 0
	p = m.Env.PyList_New(m, hU)
	a = m.M
	if p != 0 {
		goto dS
	}
	ct = hU
	cu = 356
	goto m
dM:
	hT = 0
	ou = m.G1
	ov = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[223])))
	ow = m.G5
	ox = m.Env.PyDict_SetItem(m, z, ov, ow)
	a = m.M
	if hT <= ox {
		goto o
	}
	ct = hT
	cu = 355
	goto m
dP:
	oo = m.Env.PyObject_GetItem(m, c, hK)
	a = m.M
	bl = oo
	goto dQ
dR:
	hR = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < hR {
		goto o
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = hS
	if hS != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	goto o
dS:
	hV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oy = m.G9
	oz = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[224])))
	if hV == oy {
		goto dT
	}
	oA = m.G10
	if hV != oA {
		goto dU
	}
dT:
	oB = Fn8343(m, c, hW)
	a = m.M
	A = oB
dV:
	hX = 0
	if A != 0 {
		goto dW
	}
	hY = 0
	jv = hY
	jw = hX
	jx = hY
	goto aN
dU:
	oC = m.Env.PyObject_GetItem(m, c, hW)
	a = m.M
	A = oC
	goto dV
dW:
	hZ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	oD = m.G11
	if hZ == oD {
		goto dX
	}
	oE = m.G13
	if hZ != oE {
		goto dY
	}
dX:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	h0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < h0 {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = h0 + 1
dZ:
	h1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h1
	do = h1
d0:
	h3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < h3 {
		goto bl
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = h4
	if h4 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bl:
	av = 0
d1:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if do != 0 {
		goto d2
	}
	oG = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	oH = m.G11
	h5 = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if oG != oH {
		goto d3
	}
	if h5 <= cn {
		goto p
	}
	oI = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	dp = *(*int32)(unsafe.Add(a, uint32(oI+cn<<2)))
	h6 = *(*int32)(unsafe.Add(a, uint32(dp)))
	if h6 < 1073741824 {
		h8 = h6
		dr = dp
		goto bm
	}
	ds = dp
bn:
	oJ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = oJ + 1
	aP = ds
d4:
	if av == 0 {
		goto Y
	}
	iU = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < iU {
		goto Y
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = iV
	if iV != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
Y:
	iW = m.G1
	pk = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[202])))
	dD = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[203])))
	pl = *(*int32)(unsafe.Add(a, uint32(dD)+12))
	bI = m.Env.X_PyDict_GetItem_KnownHash(m, pk, dD, pl)
	a = m.M
	if bI == 0 {
		goto d5
	}
	iX = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < iX {
		al = bI
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = iX + 1
	al = bI
bo:
	pp = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(pp)+uint32(_consts[225])))
	pq = *(*int32)(unsafe.Add(a, uint32(al)+4))
	i1 = *(*int32)(unsafe.Add(a, uint32(pq)+72))
	if i1 == 0 {
		goto d6
	}
	pr = m.T0[i1].(func(*base.Module, int32, int32) int32)(m, al, i0)
	a = m.M
	X = pr
d7:
	if X == 0 {
		jo = al
		goto bp
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < i2 {
		goto bq
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = i3
	if i3 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
bq:
	i4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < i4 {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = i4 + 1
d8:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aP
	pt = m.G1
	pu = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	bJ = m.Env.PyObject_VectorcallMethod(m, pu, b+24, int32(-2147483646), int32(0))
	a = m.M
	i5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < i5 {
		goto br
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = i6
	if i6 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
br:
	if bJ != 0 {
		goto d9
	}
	i7 = 0
	bL = i7
	bM = X
	aR = aP
	bN = i7
	goto g
dY:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = -1
	dn = m.Env.PyObject_GetIter(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dn
	if dn == 0 {
		goto aP
	}
	oF = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	h2 = *(*int32)(unsafe.Add(a, uint32(oF)+112))
	if h2 == 0 {
		goto aP
	}
	do = h2
	goto d0
bs:
	ax = 0
	jH = ax
	jI = ax
	jJ = ax
	jK = ax
	jL = 357
	jM = ax
	jN = ax
	jO = ax
	jP = p
	jQ = ax
	goto aJ
ea:
	ig = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oR = m.G9
	oS = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[227])))
	if ig == oR {
		goto eb
	}
	oT = m.G10
	if ig != oT {
		goto ec
	}
eb:
	oU = Fn8343(m, c, ih)
	a = m.M
	q = oU
ed:
	bz = 0
	if q != 0 {
		goto ee
	}
	du = 0
	io = du
	ip = 357
	iq = du
	ir = du
ef:
	dx = 0
	dy = io
	dz = bz
	dA = ip
	dB = iq
	dC = ir
bt:
	bB = dx
	bC = dy
	bD = dz
	bE = dA
	bF = 0
	bG = dB
	bH = dC
q:
	iT = 0
	dQ = bB
	dR = bC
	dS = bD
	dT = bE
	dU = d
	bV = V
	dV = iT
	dW = z
	dX = iT
	dY = bF
	dZ = p
	d0 = c
	d1 = bG
	d2 = bH
	goto ai
eg:
	co = 0
	if av != 0 {
		bL = co
		bM = co
		aR = av
		bN = co
		goto g
	}
	jt = co
	ju = 0
	goto aO
p:
	ib = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ib {
		goto bu
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ic
	if ic != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bu:
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dt
	Fn8127(m, av)
	a = m.M
	Fn8127(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dt
	oN = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[228])))
	oO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ie = *(*int32)(unsafe.Add(a, uint32(oO)+72))
	if ie == dt {
		goto eh
	}
	oP = m.T0[ie].(func(*base.Module, int32, int32) int32)(m, d, id)
	a = m.M
	V = oP
ei:
	if V != 0 {
		goto ea
	}
	goto bs
d2:
	h9 = m.T0[do].(func(*base.Module, int32) int32)(m, aw)
	a = m.M
	if h9 != 0 {
		aP = h9
		goto d4
	}
	ia = m.Env.PyErr_Occurred(m)
	a = m.M
	if ia == 0 {
		goto p
	}
	oK = m.G15
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	oM = Fn8191(m, ia, oL)
	a = m.M
	if oM == 0 {
		goto eg
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
bm:
	*(*int32)(unsafe.Add(a, uint32(dr))) = h8 + 1
	ds = dr
	goto bn
d3:
	if h5 <= cn {
		goto p
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aw+cn<<2+16)))
	h7 = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < h7 {
		ds = dq
		goto bn
	}
	h8 = h7
	dr = dq
	goto bm
eh:
	oQ = m.Env.PyObject_GetAttr(m, d, id)
	a = m.M
	V = oQ
	goto ei
ec:
	oV = m.Env.PyObject_GetItem(m, c, ih)
	a = m.M
	q = oV
	goto ed
ej:
	u = m.Env.PyDict_New(m)
	a = m.M
	if u != 0 {
		goto ek
	}
	is = 0
	dx = W
	dy = q
	dz = bz
	dA = 357
	dB = is
	dC = is
	goto bt
ee:
	ii = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ii {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ii + 1
el:
	ij = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oW = m.G9
	oX = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[229])))
	if ij == oW {
		goto em
	}
	oY = m.G10
	if ij != oY {
		goto en
	}
em:
	oZ = Fn8343(m, c, ik)
	a = m.M
	bn = oZ
eo:
	if bn != 0 {
		goto ep
	}
	dv = 0
	bB = dv
	bC = q
	bD = bz
	bE = 357
	bF = l0
	bG = dv
	bH = dv
	goto q
en:
	o0 = m.Env.PyObject_GetItem(m, c, ik)
	a = m.M
	bn = o0
	goto eo
ep:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	o1 = m.G1
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bn
	W = m.Env.PyObject_VectorcallMethod(m, o2, b+24, int32(-2147483646), int32(0))
	a = m.M
	Fn8127(m, l0)
	a = m.M
	il = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < il {
		goto bv
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = im
	if im != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bv:
	if W != 0 {
		goto ej
	}
	in = 0
	io = q
	ip = 357
	iq = in
	ir = in
	goto ef
ek:
	it = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o3 = m.G9
	o4 = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[230])))
	if it == o3 {
		goto eq
	}
	o5 = m.G10
	if it != o5 {
		goto er
	}
eq:
	o6 = Fn8343(m, c, iu)
	a = m.M
	cp = o6
es:
	if cp == 0 {
		iR = bz
		goto bw
	}
	aO = m.Env.PyList_New(m, int32(1))
	a = m.M
	if aO != 0 {
		goto et
	}
	bB = W
	bC = q
	bD = bz
	bE = 357
	bF = u
	bG = 0
	bH = cp
	goto q
er:
	o7 = m.Env.PyObject_GetItem(m, c, iu)
	a = m.M
	cp = o7
	goto es
bw:
	iS = 0
	bB = W
	bC = q
	bD = iR
	bE = 357
	bF = u
	bG = iS
	bH = iS
	goto q
et:
	o8 = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	*(*int32)(unsafe.Add(a, uint32(o8))) = cp
	iv = 0
	o9 = m.G1
	pa = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[231])))
	pb = m.Env.PyDict_SetItem(m, u, pa, aO)
	a = m.M
	if !(iv <= pb) {
		bB = W
		bC = q
		bD = aO
		bE = 357
		bF = u
		bG = 0
		bH = iv
		goto q
	}
	iw = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < iw {
		goto bx
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ix
	if ix != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bx:
	iy = 0
	pc = m.G1
	pd = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[224])))
	pe = m.Env.PyDict_SetItem(m, u, pd, p)
	a = m.M
	if pe < iy {
		iR = iy
		goto bw
	}
	iz = 0
	pf = Fn8386(m, u, z)
	a = m.M
	if !(iz <= pf) {
		dx = W
		dy = q
		dz = iz
		dA = 357
		dB = u
		dC = 0
		goto bt
	}
	pg = *(*int32)(unsafe.Add(a, uint32(V)+4))
	ph = m.G32
	if pg == ph {
		goto eu
	}
	pi = *(*int32)(unsafe.Add(a, uint32(b)+40))
	iE = pi
	bA = V
	iF = b6
	iG = -2147483646
ev:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = iE
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	cr = Fn8150(m, bA, iF, iG, u)
	a = m.M
	pj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn8127(m, pj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	iH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < iH {
		goto by
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = iI
	if iI != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
by:
	iJ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < iJ {
		goto bz
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = iK
	if iK != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bz:
	iL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < iL {
		goto bA
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = iM
	if iM != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bA:
	iN = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < iN {
		goto bB
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = iO
	if iO != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
bB:
	if cr == 0 {
		goto bs
	}
	iP = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < iP {
		e = z
		f = p
		g = c
		ad = cm
		goto P
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = iQ
	if iQ != 0 {
		e = z
		f = p
		g = c
		ad = cm
		goto P
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
	e = z
	f = p
	g = c
	ad = cm
	goto P
eu:
	cq = *(*int32)(unsafe.Add(a, uint32(V)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cq
	dw = *(*int32)(unsafe.Add(a, uint32(V)+8))
	iA = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < iA {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = iA + 1
ew:
	iB = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < iB {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = iB + 1
ex:
	iC = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < iC {
		goto bC
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = iD
	if iD != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bC:
	iE = cq
	bA = dw
	iF = b + 24
	iG = 3
	goto ev
d5:
	iY = m.Env.PyErr_Occurred(m)
	a = m.M
	if iY == 0 {
		goto ey
	}
	pm = m.G20
	pn = *(*int32)(unsafe.Add(a, uint32(pm)))
	po = m.Env.PyErr_GivenExceptionMatches(m, iY, pn)
	a = m.M
	if po == 0 {
		goto aR
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ey:
	iZ = Fn8160(m, dD)
	a = m.M
	if iZ == 0 {
		goto aR
	}
	al = iZ
	goto bo
d6:
	ps = m.Env.PyObject_GetAttr(m, al, i0)
	a = m.M
	X = ps
	goto d7
bp:
	goto cO
d9:
	pv = *(*int32)(unsafe.Add(a, uint32(X)+4))
	pw = m.G32
	if pv == pw {
		goto ez
	}
	bK = X
	bo = 0
	jc = -2147483647
	jd = b6
eA:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bo
	je = 0
	aQ = Fn8150(m, bK, jd, jc, je)
	a = m.M
	if bo == je {
		goto Z
	}
	jf = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < jf {
		goto Z
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = jg
	if jg != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
Z:
	jh = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < jh {
		goto bD
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ji
	if ji != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
bD:
	jj = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < jj {
		goto bE
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = jk
	if jk != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
bE:
	dG = 0
	if aQ == dG {
		jo = dG
		goto bp
	}
	px = *(*int32)(unsafe.Add(a, uint32(p)+16))
	dH = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if px <= dH {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = dH + 1
	py = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(py+dH<<2))) = aQ
	cs = 0
aa:
	jn = 0
	if cs == jn {
		av = aP
		goto d1
	}
	bL = dG
	bM = jn
	aR = aP
	bN = aQ
	goto g
ez:
	dE = *(*int32)(unsafe.Add(a, uint32(X)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(X)+12))
	i8 = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < i8 {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(dF))) = i8 + 1
eC:
	i9 = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < i9 {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(dE))) = i9 + 1
eD:
	ja = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ja {
		goto bF
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = jb
	if jb != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bF:
	bK = dE
	bo = dF
	jc = 2
	jd = b + 24
	goto eA
eB:
	dI = m.Env.PyList_Append(m, p, aQ)
	a = m.M
	jl = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < jl {
		cs = dI
		goto aa
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = jm
	if jm != 0 {
		cs = dI
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	cs = dI
	goto aa
b1:
	pC = m.Env.PyObject_GetAttr(m, an, jR)
	a = m.M
	ao = pC
	goto b2
b4:
	pH = m.Env.PyObject_GetItem(m, R, jW)
	a = m.M
	ap = pH
	goto b5
ap:
	pM = m.Env.PyObject_GetAttr(m, ao, ap)
	a = m.M
	C = pM
	goto b6
b8:
	pR = m.Env.PyObject_GetItem(m, R, j3)
	a = m.M
	i = pR
	goto b9
i:
	goto cd
ca:
	pW = *(*int32)(unsafe.Add(a, uint32(i)+4))
	pX = m.G9
	if pW != pX {
		goto eE
	}
	pY = *(*int32)(unsafe.Add(a, uint32(i)))
	if pY != 1 {
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	aq = i
r:
	j8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j8
	p0 = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[210])))
	p1 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ka = *(*int32)(unsafe.Add(a, uint32(p1)+64))
	if ka == j8 {
		goto eG
	}
	p2 = m.G1
	p3 = m.Env.Py_EnterRecursiveCall(m, p2+14034)
	a = m.M
	if p3 != 0 {
		goto ab
	}
	dN = m.T0[ka].(func(*base.Module, int32, int32, int32) int32)(m, C, j9, aq)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dN == 0 {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dN
	bQ = dN
eI:
	kb = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < kb {
		goto bG
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = kc
	if kc != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bG:
	kd = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < kd {
		goto bH
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ke
	if ke != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bH:
	kf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = kf
	p8 = m.Env.PyDict_SetItem(m, l, br, bQ)
	a = m.M
	if p8 == kf {
		goto eJ
	}
	ay = 0
	goto b
eE:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	dL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dL
	pZ = m.G9
	dM = Fn8150(m, pZ, b6, -2147483647, dL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dM
	if dM == dL {
		goto i
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < j6 {
		goto bI
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = j7
	if j7 != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bI:
	aq = dM
	goto r
eF:
	bP = m.Env.PyDict_Copy(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bP
	if bP == 0 {
		goto i
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if !(j4 <= 1073741823) {
		aq = bP
		goto r
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = j5
	if j5 != 0 {
		aq = bP
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	aq = bP
	goto r
eG:
	dO = m.Env.PyObject_Call(m, C, j9, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dO
	if dO == 0 {
		goto i
	}
	bQ = dO
	goto eI
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	ay = C
	goto b
eH:
	p4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if p4 != 0 {
		goto ab
	}
	p5 = m.G1
	p6 = m.G24
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)))
	m.Env.PyErr_SetString(m, p7, p5+52899)
	a = m.M
	goto ab
eJ:
	kg = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < kg {
		r = R
		s = br
		goto G
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = kh
	if kh != 0 {
		r = R
		s = br
		goto G
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
	r = R
	s = br
	goto G
bL:
	p9 = *(*int32)(unsafe.Add(a, uint32(bp)))
	cz = b
	cA = 0
	d5 = p9
	cB = bW
	cC = bX
	cD = bY
	cE = bZ
	cF = b0
	d6 = bp
	goto ae
}
