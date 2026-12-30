//go:build !arm64 && !amd64

package p28

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p27"
	"unsafe"
)

func Fn3230(m *base.Module, l0 int32) int32 {
	a := m.M
	var ae, jO, b, jP, c5, jQ, jR, jS, c6, c7, bT, af, c8, c9, da, db int32
	var dc, dd, ck, jT, jU, jV, jW, cl, de, cm, df, jX, cn, jY, co, cp int32
	var jZ, dg, cq, dh, di, cr, dj, dk, cs, t, bl, dl, dm, ct, j0, j1 int32
	var aS, bU, ay, j2, j3, dn, do, j4, dp, dq, cu, bm, j5, j6, cv, bV int32
	var cw, cx, bW, bX, cy, bY, cz, cA, j7, j8, dr, ds, bZ, j9, b0, dt int32
	var du, ka, dv, dw, kb, b1, dx, kc, dy, dz, kd, dA, ke, dB, dC, dD int32
	var cB, dE, kf, kg, kh, dF, ki, dG, dH, kj, bn, bo, dI, dJ, dK, dL int32
	var dM, kk, dN, kl, km, kn, dO, bp, dP, dQ, dR, dS, ko, kp, dT, kq int32
	var dU, kr, ks, kt, dV, cC, ku, kv, kw, kx, cD, ky, kz, dW, dX, kA int32
	var kB, N, cE, dY, kC, dZ, kD, d0, kE, b2, kF, kG, az, d1, d2, kH int32
	var kI, kJ, d3, d4, b3, kK, kL, kM, kN, o, cF, d5, d6, aT, d7, aU int32
	var kO, kP, kQ, d8, d9, aV, kR, kS, kT, ea, eb, aW, kU, kV, kW, ec int32
	var ed, ee, ef, eg, kX, eh, kY, ag, ei, kZ, ej, aX, k0, k1, k2, ek int32
	var el, em, en, eo, k3, ep, k4, ah, eq, k5, er, aY, k6, k7, k8, es int32
	var et, eu, ev, ew, k9, ex, la, ai, ey, lb, ez, aZ, lc, ld, le, eA int32
	var eB, eC, eD, eE, lf, eF, lg, aj, eG, lh, eH, a0, li, lj, lk, eI int32
	var eJ, eK, eL, eM, ll, eN, lm, ak, eO, ln, eP, a1, lo, lp, lq, eQ int32
	var eR, eS, eT, eU, lr, eV, ls, al, eW, lt, eX, a2, lu, lv, lw, eY int32
	var eZ, e0, e1, e2, lx, e3, ly, am, e4, lz, e5, a3, lA, lB, lC, e6 int32
	var e7, e8, e9, fa, lD, fb, lE, an, fc, lF, fd, a4, lG, lH, lI, fe int32
	var ff, fg, fh, fi, lJ, fj, lK, ao, fk, lL, fl, a5, lM, lN, lO, fm int32
	var fn, fo, fp, fq, lP, cG, lQ, ap, fr, lR, fs, a6, lS, lT, lU, ft int32
	var fu, fv, fw, lV, lW, a7, fx, l, fy, fz, fA, O, fB, fC, k, fD int32
	var fE, fF, lX, I, lY, lZ, fG, fH, aq, p, l1, l2, l3, l4, y, fI int32
	var l5, l6, l7, fJ, l8, l9, ma, fK, mb, mc, md, bq, me, mf, mg, mh int32
	var J, mi, fL, fM, fN, fO, fP, fQ, mj, mk, ml, fR, mm, mn, fS, cH int32
	var fT, fU, mo, mp, aA, mq, fV, fW, mr, ms, mt, fX, fY, fZ, f0, f1 int32
	var f2, f3, f4, mu, mv, a8, br, n, f5, f6, f7, P, b4, cI, f8, f9 int32
	var aB, cJ, ga, gb, mw, u, gc, mx, my, gd, ge, z, gf, cK, gg, mz int32
	var mA, mB, gh, gi, mC, mD, mE, mF, mG, mH, gj, mI, mJ, gk, gl, gm int32
	var gn, q, cL, a9, mK, mL, mM, mN, A, gp, gq, mO, mP, mQ, gr, gs int32
	var mR, mS, mT, gt, mU, mV, mW, bs, mX, mY, mZ, m0, K, m1, gu, gv int32
	var gw, gx, gy, gz, m2, m3, m4, gA, m5, m6, gB, gC, gD, gE, m7, m8 int32
	var aC, m9, gF, gG, na, nb, nc, gH, gI, gJ, gK, gL, gM, gN, gO, bt int32
	var bu, nd, ne, ar, nf, ng, aD, nh, ni, as, nj, gP, nk, gQ, nl, nm int32
	var ba, gR, gS, gT, nn, no, bb, gU, gV, cM, aE, gW, gX, gY, gZ, g0 int32
	var g1, g2, bv, g3, g4, np, nq, nr, g5, g6, g7, g8, g9, b5, ns, nt int32
	var nu, ha, bw, bx, by, bz, aF, nv, nw, nx, b6, ny, nz, nA, nB, hb int32
	var nC, nD, nE, nF, cN, nG, nH, nI, nJ, nK, bA, bB, nL, nM, at, nN int32
	var nO, aG, nP, nQ, au, nR, hc, nS, hd, nT, nU, bc, he, hf, hg, nV int32
	var nW, bd, hh, hi, hj, cO, aH, hk, hl, hm, hn, ho, hp, hq, bC, hr int32
	var hs, nX, nY, nZ, ht, hu, hv, hw, hx, b7, n0, n1, n2, bD, bE, bF int32
	var bG, aI, n3, n4, n5, b8, n6, n7, n8, n9, hy, oa, ob, oc, od, hz int32
	var oe, of, og, oh, oi, oj, ok, be, cP, r, hA, cQ, hB, hC, hD, Q int32
	var cR, hE, hF, aJ, hG, cS, hH, ol, om, i, hI, on, oo, hJ, hK, R int32
	var bH, hL, hM, hN, op, oq, or, cT, hO, os, ot, ou, bI, ov, ow, ox int32
	var oy, S, oz, bJ, oA, oB, oC, hP, oD, oE, hQ, b9, hR, hS, oF, oG int32
	var aK, oH, ca, oI, oJ, aL, oK, oL, bf, cU, cV, oM, oN, aM, hT, bK int32
	var hU, hV, hW, hX, hY, hZ, h0, h1, bg, h2, h3, h4, h5, oO, oP, oQ int32
	var h6, h7, h8, h9, ia, ib, ic, id, ie, ig, ih, oR, oS, bh, ii, s int32
	var ij, ik, il, j, im, in, aN, cb, cW, io, oT, oU, L, ip, oV, oW int32
	var iq, ir, T, bL, is, it, oX, oY, oZ, cX, iu, o0, o1, o2, bM, o3 int32
	var o4, o5, o6, U, o7, bN, o8, o9, pa, iv, pb, pc, iw, bO, ix, iy int32
	var pd, pe, aO, pf, cc, pg, ph, aP, pi, pj, bi, cd, cY, pk, pl, aQ int32
	var iz, bP, iA, iB, iC, iD, iE, iF, iG, bj, iH, iI, iJ, iK, pm, pn int32
	var po, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, bk, iV, iW, pp, pq int32
	var pr, iX, iY, ce, iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, d int32
	var c, e, ja, jb, jc, f, g, h, jd, v, w, x, V, W, X, Y int32
	var Z, aa, ab, ac, ad, cZ, je, jf, c0, aR, jg, jh, ji, jj, jk, c1 int32
	var jl, jm, jn, ps, pt, pu, c2, jo, jp, jq, bQ, B, C, jr, js, jt int32
	var ju, D, E, F, G, H, cf, jv, jw, av, bR, aw, ax, bS, cg, jx int32
	var jy, ch, jz, jA, ci, jB, jC, jD, jE, jF, jG, jH, jI, pv, jJ, pw int32
	var px, c3, jK, cj, py, jL, jM, pz, pA, pB, pC, pD, pE, jN, c4 int32
	_, _, _, _, _, _, _, _, _ = jX, mi, mq, m1, m9, oz, oH, o7, pf
	ae = 0
	jO = m.G0
	b = jO - 288
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae
	jP = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[0])))
	if c5 == ae {
		goto bp
	}
	if c5 == l0 {
		c4 = ae
		goto A
	}
	jQ = m.G1
	jR = m.G6
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	m.Env.PyErr_SetString(m, jS, jQ+90301)
	a = m.M
	c4 = -1
A:
	m.G0 = b + 288
	return c4
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l0
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c6 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c6 + 1
bq:
	c7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[0]))) = l0
	bT = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[1]))) = bT
	af = 1
	if bT == 0 {
		bQ = af
		goto j
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < c8 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = c8 + 1
br:
	c9 = m.G1
	da = m.Env.PyImport_AddModuleRef(m, c9+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[2]))) = da
	if da == 0 {
		bQ = af
		goto j
	}
	db = m.G1
	dc = m.Env.PyImport_AddModuleRef(m, db+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[3]))) = dc
	if dc == 0 {
		bQ = af
		goto j
	}
	dd = 0
	ck = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[0])))
	jU = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[2])))
	jV = m.Env.PyObject_SetAttrString(m, jT, ck+76223, jU)
	a = m.M
	if jV < dd {
		B = dd
		C = af
		goto d
	}
	jW = m.G7
	cl = *(*int32)(unsafe.Add(a, uint32(jW)))
	if cl&-65536 == 51314688 {
		goto B
	}
	de = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(cl) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(cl)>>(uint(de)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	cm = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cm + 21260
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cm + 49329
	df = b + 80
	jX = m.Env.PyOS_snprintf(m, df, int32(200), cm+66380, b+de)
	a = m.M
	cn = 0
	jY = m.Env.PyErr_WarnEx(m, cn, df, int32(1))
	a = m.M
	if cn <= jY {
		goto B
	}
	co = 0
	D = cn
	E = 1
	F = co
	G = co
	H = co
g:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cf == 0 {
		av = D
		bR = E
		aw = F
		ax = G
		bS = H
		goto k
	}
	jv = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < jv {
		av = D
		bR = E
		aw = F
		ax = G
		bS = H
		goto k
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = jw
	if jw != 0 {
		av = D
		bR = E
		aw = F
		ax = G
		bS = H
		goto k
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
	av = D
	bR = E
	aw = F
	ax = G
	bS = H
k:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cg == 0 {
		goto q
	}
	jx = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < jx {
		goto q
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = jy
	if jy != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
q:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ch == 0 {
		goto r
	}
	jz = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < jz {
		goto r
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = jA
	if jA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
r:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ci == 0 {
		goto s
	}
	jB = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < jB {
		goto s
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = jC
	if jC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
s:
	if av == 0 {
		goto t
	}
	jD = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < jD {
		goto t
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = jE
	if jE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
t:
	if aw == 0 {
		goto u
	}
	jF = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < jF {
		goto u
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = jG
	if jG != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
u:
	if ax == 0 {
		goto v
	}
	jH = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < jH {
		goto v
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = jI
	if jI != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
v:
	pv = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[0])))
	if jJ == 0 {
		goto bs
	}
	pw = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[1])))
	if bS^1|base.B2i32(px == 0) != 0 {
		cj = jJ
		goto bt
	}
	c3 = m.G1
	Fn3246(m, c3+21255, bR, c3+2279)
	a = m.M
	jK = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[0])))
	if jK == 0 {
		goto f
	}
	cj = jK
bt:
	py = m.G1
	*(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[0]))) = 0
	jL = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < jL {
		goto f
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = jM
	if jM != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
f:
	pD = m.G1
	pE = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[0])))
	if pE != 0 {
		goto bu
	}
	jN = -1
bv:
	c4 = jN
	goto A
C:
	ju = 0
	D = jr
	E = js
	F = jt
	G = ju
	H = ju
	goto g
d:
	jr = B
	js = C
	jt = 0
	goto C
j:
	B = 0
	C = bQ
	goto d
B:
	cp = 0
	jZ = m.G1
	dg = m.Env.PyTuple_New(m, cp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[4]))) = dg
	if dg == cp {
		B = cp
		C = af
		goto d
	}
	cq = 0
	dh = m.G1
	di = m.Env.PyBytes_FromStringAndSize(m, dh+95378, cq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[5]))) = di
	if di == cq {
		B = cq
		C = af
		goto d
	}
	cr = 0
	dj = m.G1
	dk = m.Env.PyUnicode_FromStringAndSize(m, dj+95378, cr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[6]))) = dk
	if dk == cr {
		B = cr
		C = af
		goto d
	}
	cs = 0
	t = m.Env.PyBytes_FromStringAndSize(m, cs, int32(3075))
	a = m.M
	if t == cs {
		B = cs
		C = af
		goto d
	}
	bl = t + 16
	dl = 0
	dm = dl
	ct = dl
bw:
	j0 = m.G1
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(j0+192992+ct))))
	aS = dm
	bU = j1 | 65280
	ay = ct + 1
bx:
	if bU&1 == 0 {
		goto by
	}
	j2 = m.G1
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(j2+192992+ay))))
	*(*uint8)(unsafe.Add(a, uint32(bl+aS))) = uint8(j3)
	dn = 1
	bW = aS + dn
	bX = ay + dn
bz:
	if 3075 <= uint32(bW) {
		goto bA
	}
	if bU&512 == 0 {
		dm = bW
		ct = bX
		goto bw
	}
	aS = bW
	bU = int32(uint32(bU) >> 1)
	ay = bX
	goto bx
bA:
	if bX != 1239 {
		goto bB
	}
	cy = 0
	bY = cy
	cz = cy
	cA = cy
bC:
	j7 = m.G1
	j8 = int32(*(*uint16)(unsafe.Add(a, uint32(j7+192672+bY))))
	dr = j8 & 1023
	ds = 0
	bZ = m.Env.PyUnicode_DecodeUTF8(m, bl+cz, dr, ds)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bZ
	if bZ == ds {
		b0 = bZ
		goto D
	}
	if uint32(cA) < 10 {
		b0 = bZ
		goto D
	}
	m.Env.PyUnicode_InternInPlace(m, b+80)
	a = m.M
	j9 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	b0 = j9
D:
	if b0 != 0 {
		goto bD
	}
	dt = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dt {
		goto E
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = du
	if du != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
E:
	B = 0
	C = 1
	goto d
by:
	do = ay + 2
	j4 = m.G1
	dp = j4 + 192992 + ay
	dq = int32(*(*int8)(unsafe.Add(a, uint32(dp))))
	cu = dq & 255
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(dp+1))))
	if dq <= -1 {
		goto bE
	}
	cv = do
	bV = bm
	cw = cu
F:
	cx = bV + 3
	if cx == 0 {
		goto bF
	}
	base.MemoryCopy(m, bl+aS, bl+(aS-(cw+bV))+-3, cx)
bF:
	bW = cx + aS
	bX = cv
	goto bz
bE:
	if !(base.I32_extend8_s(bm) < 0) {
		cv = do
		bV = bm & 31
		cw = bm<<2&384 + cu
		goto F
	}
	j5 = m.G1
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(j5+192992+ay+2))))
	cv = ay + 3
	bV = j6
	cw = bm<<7&16256 + cu
	goto F
G:
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	B = 0
	C = jq
	goto d
bB:
	ps = m.G1
	pt = m.G6
	pu = *(*int32)(unsafe.Add(a, uint32(pt)))
	m.Env.PyErr_SetString(m, pu, ps+64509)
	a = m.M
	c2 = 1
	jo = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < jo {
		B = 0
		C = c2
		goto d
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = jp
	if jp != 0 {
		B = 0
		C = c2
		goto d
	}
	jq = c2
	goto G
bG:
	kb = m.G1
	b1 = bl + dv
	dx = m.Env.PyBytes_FromStringAndSize(m, b1, int32(11))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[7]))) = dx
	if dx == 0 {
		goto l
	}
	kc = m.G1
	dy = 11
	dz = m.Env.PyBytes_FromStringAndSize(m, b1+dy, dy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[8]))) = dz
	if dz == 0 {
		goto l
	}
	kd = m.G1
	dA = m.Env.PyBytes_FromStringAndSize(m, b1+22, int32(39))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[9]))) = dA
	if dA == 0 {
		goto l
	}
	ke = m.G1
	dB = m.Env.PyBytes_FromStringAndSize(m, b1+61, int32(43))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[10]))) = dB
	if dB == 0 {
		goto l
	}
	dC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dC {
		goto H
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dD
	if dD != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
H:
	cB = 112
bH:
	dE = 1
	kf = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(kf+841044+cB)))
	kh = m.Env.PyObject_Hash(m, kg)
	a = m.M
	if kh == -1 {
		bQ = dE
		goto j
	}
	dF = cB + 4
	if dF != 448 {
		cB = dF
		goto bH
	}
	ki = m.G1
	dG = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[11]))) = dG
	if dG == 0 {
		bQ = dE
		goto j
	}
	dH = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if dH == 0 {
		goto m
	}
	kj = m.G1
	bn = m.Env.PyUnicode_FromStringAndSize(m, kj+82819, int32(9))
	a = m.M
	if bn == 0 {
		goto m
	}
	bo = m.Env.PyObject_GetItem(m, dH, bn)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < dI {
		goto I
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = dJ
	if dJ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
I:
	if bo == 0 {
		goto m
	}
	dK = m.Env.PyObject_IsTrue(m, bo)
	a = m.M
	dL = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < dL {
		goto J
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = dM
	if dM != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
J:
	if dK == -1 {
		goto m
	}
	kk = m.G1
	*(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[12]))) = dK
bI:
	kn = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = kn
	dO = 1
	bp = m.Env.PyTuple_Pack(m, dO, b)
	a = m.M
	if bp == 0 {
		goto bJ
	}
	dP = m.G1
	dQ = Fn3231(m, 0, dP+681936, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[13]))) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < dR {
		dT = dQ
		goto bK
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = dS
	if dS != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
bL:
	ko = m.G1
	kp = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[13])))
	dT = kp
bK:
	if dT != 0 {
		goto bM
	}
bJ:
	kq = m.Env.PyErr_Occurred(m)
	a = m.M
	if kq != 0 {
		c0 = dO
		goto w
	}
bM:
	dU = 0
	kr = m.Env.PyErr_Occurred(m)
	a = m.M
	if kr != 0 {
		aR = dU
		goto h
	}
	ks = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[14])))
	if kt == 0 {
		goto K
	}
	dV = 0
	cC = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[0])))
	kv = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[15])))
	kw = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[16])))
	kx = m.Env.PyObject_SetAttr(m, ku, kv, kw)
	a = m.M
	if dV <= kx {
		goto K
	}
	ji = 0
	jj = 1
	jk = dV
bN:
	D = ji
	E = jj
	F = jk
	G = 0
	H = 1
	goto g
bD:
	ka = m.G1
	*(*int32)(unsafe.Add(a, uint32(ka+841044+bY+112))) = b0
	dv = cz + dr
	dw = cA + 1
	if dw != 80 {
		bY = bY + 4
		cz = dv
		cA = dw
		goto bC
	}
	goto bG
l:
	c1 = 1
	jl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < jl {
		B = 0
		C = c1
		goto d
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = jm
	jn = 0
	if jm == jn {
		jq = c1
		goto G
	}
	jr = 0
	js = c1
	jt = jn
	goto C
L:
	ji = jg
	jj = jh
	jk = 0
	goto bN
h:
	jg = aR
	jh = 1
	goto L
w:
	jg = 0
	jh = c0
	goto L
m:
	dN = 1
	kl = m.G1
	*(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[12]))) = dN
	km = m.Env.PyErr_Occurred(m)
	a = m.M
	if km != 0 {
		c0 = dN
		goto w
	}
	goto bI
K:
	cD = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if cD == 0 {
		aR = dU
		goto h
	}
	ky = m.G1
	kz = m.Env.PyDict_GetItemString(m, cD, ky+21260)
	a = m.M
	if kz != 0 {
		goto bO
	}
	dW = 0
	dX = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[0])))
	kB = m.Env.PyDict_SetItemString(m, cD, dX+21260, kA)
	a = m.M
	if kB < dW {
		aR = dW
		goto h
	}
bO:
	N = m.G1
	cE = m.G9
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[17]))) = cE
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[18]))) = cE
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[19]))) = cE
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[20]))) = N + 841472
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[21]))) = N + 841428
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[22]))) = N + 841416
	dY = 0
	kC = Fn3232(m)
	a = m.M
	if kC < dY {
		aR = dY
		goto h
	}
	dZ = 0
	kD = Fn3233(m)
	a = m.M
	if kD < dZ {
		aR = dZ
		goto h
	}
	d0 = 0
	kE = Fn3234(m)
	a = m.M
	if kE < d0 {
		aR = d0
		goto h
	}
	b2 = 0
	kF = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[23])))
	az = Fn3235(m, kG, b2, b2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = az
	if az == b2 {
		aR = b2
		goto h
	}
	d1 = 0
	d2 = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[1])))
	kI = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[23])))
	kJ = m.Env.PyDict_SetItem(m, kH, kI, az)
	a = m.M
	if d1 <= kJ {
		goto bP
	}
	d = 1
	c = az
	e = d1
a:
	ja = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ja {
		goto M
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = jb
	if jb != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	jc = 0
	if e != 0 {
		v = jc
		w = d
		x = e
		goto c
	}
	f = jc
	g = d
	h = 1
b:
	jd = 0
	D = f
	E = g
	F = jd
	G = jd
	H = h
	goto g
i:
	cZ = 1
	je = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < je {
		D = Z
		E = aa
		F = ab
		G = ac
		H = cZ
		goto g
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = jf
	if jf != 0 {
		D = Z
		E = aa
		F = ab
		G = ac
		H = cZ
		goto g
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	D = Z
	E = aa
	F = ab
	G = ac
	H = cZ
	goto g
e:
	Z = V
	aa = W
	ab = X
	ac = 0
	ad = Y
	goto i
c:
	V = v
	W = w
	X = 0
	Y = x
	goto e
bP:
	d3 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < d3 {
		goto N
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = d4
	if d4 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
N:
	b3 = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = kK
	kL = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = kL
	kM = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = kM
	kN = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[27])))
	o = Fn3235(m, kN, b+80, 3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	if o == 0 {
		f = 0
		g = 2
		h = 1
		goto b
	}
	cF = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[26])))
	d6 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[25])))
	aT = 2
	d7 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[24])))
	aU = Fn3236(m, o, d7)
	a = m.M
	if aU == 0 {
		d = aT
		c = o
		e = 0
		goto a
	}
	kO = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[1])))
	kQ = m.Env.PyDict_SetItem(m, kP, d7, aU)
	a = m.M
	if kQ < 0 {
		d = aT
		c = o
		e = aU
		goto a
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < d8 {
		goto O
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = d9
	if d9 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
O:
	aV = Fn3236(m, o, d6)
	a = m.M
	if aV == 0 {
		d = aT
		c = o
		e = 0
		goto a
	}
	kR = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[1])))
	kT = m.Env.PyDict_SetItem(m, kS, d6, aV)
	a = m.M
	if kT < 0 {
		d = aT
		c = o
		e = aV
		goto a
	}
	ea = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ea {
		goto P
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eb
	if eb != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
P:
	aW = Fn3236(m, o, d5)
	a = m.M
	if aW == 0 {
		d = aT
		c = o
		e = 0
		goto a
	}
	kU = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[1])))
	kW = m.Env.PyDict_SetItem(m, kV, d5, aW)
	a = m.M
	if kW < 0 {
		d = aT
		c = o
		e = aW
		goto a
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ec {
		goto Q
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ed
	if ed != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
Q:
	ee = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ee {
		goto R
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ef
	if ef != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
R:
	eg = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = kX
	eh = 1
	kY = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[29])))
	ag = Fn3235(m, kY, b+80, eh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ag
	if ag == 0 {
		f = 0
		g = 4
		h = eh
		goto b
	}
	ei = 4
	kZ = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[28])))
	aX = Fn3236(m, ag, ej)
	a = m.M
	if aX == 0 {
		d = ei
		c = ag
		e = 0
		goto a
	}
	k0 = m.G1
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[1])))
	k2 = m.Env.PyDict_SetItem(m, k1, ej, aX)
	a = m.M
	if k2 < 0 {
		d = ei
		c = ag
		e = aX
		goto a
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ek {
		goto S
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = el
	if el != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
S:
	em = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < em {
		goto T
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = en
	if en != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
T:
	eo = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k3
	ep = 1
	k4 = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[31])))
	ah = Fn3235(m, k4, b+80, ep)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ah
	if ah == 0 {
		f = 0
		g = 5
		h = ep
		goto b
	}
	eq = 5
	k5 = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[30])))
	aY = Fn3236(m, ah, er)
	a = m.M
	if aY == 0 {
		d = eq
		c = ah
		e = 0
		goto a
	}
	k6 = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[1])))
	k8 = m.Env.PyDict_SetItem(m, k7, er, aY)
	a = m.M
	if k8 < 0 {
		d = eq
		c = ah
		e = aY
		goto a
	}
	es = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < es {
		goto U
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = et
	if et != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
U:
	eu = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eu {
		goto V
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ev
	if ev != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
V:
	ew = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k9
	ex = 1
	la = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[33])))
	ai = Fn3235(m, la, b+80, ex)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ai
	if ai == 0 {
		f = 0
		g = 6
		h = ex
		goto b
	}
	ey = 6
	lb = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[32])))
	aZ = Fn3236(m, ai, ez)
	a = m.M
	if aZ == 0 {
		d = ey
		c = ai
		e = 0
		goto a
	}
	lc = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[1])))
	le = m.Env.PyDict_SetItem(m, ld, ez, aZ)
	a = m.M
	if le < 0 {
		d = ey
		c = ai
		e = aZ
		goto a
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eA {
		goto W
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eB
	if eB != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
W:
	eC = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eC {
		goto X
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eD
	if eD != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
X:
	eE = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = lf
	eF = 1
	lg = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[33])))
	aj = Fn3235(m, lg, b+80, eF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aj
	if aj == 0 {
		f = 0
		g = 7
		h = eF
		goto b
	}
	eG = 7
	lh = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[34])))
	a0 = Fn3236(m, aj, eH)
	a = m.M
	if a0 == 0 {
		d = eG
		c = aj
		e = 0
		goto a
	}
	li = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[1])))
	lk = m.Env.PyDict_SetItem(m, lj, eH, a0)
	a = m.M
	if lk < 0 {
		d = eG
		c = aj
		e = a0
		goto a
	}
	eI = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eI {
		goto Y
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = eJ
	if eJ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
Y:
	eK = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eK {
		goto Z
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eL
	if eL != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
Z:
	eM = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ll
	eN = 1
	lm = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[33])))
	ak = Fn3235(m, lm, b+80, eN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ak
	if ak == 0 {
		f = 0
		g = 8
		h = eN
		goto b
	}
	eO = 8
	ln = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[35])))
	a1 = Fn3236(m, ak, eP)
	a = m.M
	if a1 == 0 {
		d = eO
		c = ak
		e = 0
		goto a
	}
	lo = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[1])))
	lq = m.Env.PyDict_SetItem(m, lp, eP, a1)
	a = m.M
	if lq < 0 {
		d = eO
		c = ak
		e = a1
		goto a
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < eQ {
		goto aa
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = eR
	if eR != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aa:
	eS = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eS {
		goto ab
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eT
	if eT != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ab:
	eU = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = lr
	eV = 1
	ls = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[33])))
	al = Fn3235(m, ls, b+80, eV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = al
	if al == 0 {
		f = 0
		g = 9
		h = eV
		goto b
	}
	eW = 9
	lt = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[36])))
	a2 = Fn3236(m, al, eX)
	a = m.M
	if a2 == 0 {
		d = eW
		c = al
		e = 0
		goto a
	}
	lu = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[1])))
	lw = m.Env.PyDict_SetItem(m, lv, eX, a2)
	a = m.M
	if lw < 0 {
		d = eW
		c = al
		e = a2
		goto a
	}
	eY = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < eY {
		goto ac
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = eZ
	if eZ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
ac:
	e0 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < e0 {
		goto ad
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = e1
	if e1 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ad:
	e2 = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = lx
	e3 = 1
	ly = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[33])))
	am = Fn3235(m, ly, b+80, e3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = am
	if am == 0 {
		f = 0
		g = 10
		h = e3
		goto b
	}
	e4 = 10
	lz = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[37])))
	a3 = Fn3236(m, am, e5)
	a = m.M
	if a3 == 0 {
		d = e4
		c = am
		e = 0
		goto a
	}
	lA = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[1])))
	lC = m.Env.PyDict_SetItem(m, lB, e5, a3)
	a = m.M
	if lC < 0 {
		d = e4
		c = am
		e = a3
		goto a
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < e6 {
		goto ae
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = e7
	if e7 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
ae:
	e8 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < e8 {
		goto af
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = e9
	if e9 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
af:
	fa = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = lD
	fb = 1
	lE = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[33])))
	an = Fn3235(m, lE, b+80, fb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = an
	if an == 0 {
		f = 0
		g = 11
		h = fb
		goto b
	}
	fc = 11
	lF = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[38])))
	a4 = Fn3236(m, an, fd)
	a = m.M
	if a4 == 0 {
		d = fc
		c = an
		e = 0
		goto a
	}
	lG = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[1])))
	lI = m.Env.PyDict_SetItem(m, lH, fd, a4)
	a = m.M
	if lI < 0 {
		d = fc
		c = an
		e = a4
		goto a
	}
	fe = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fe {
		goto ag
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = ff
	if ff != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
ag:
	fg = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fg {
		goto ah
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fh
	if fh != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ah:
	fi = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = lJ
	fj = 1
	lK = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[33])))
	ao = Fn3235(m, lK, b+80, fj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ao
	if ao == 0 {
		f = 0
		g = 12
		h = fj
		goto b
	}
	fk = 12
	lL = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[39])))
	a5 = Fn3236(m, ao, fl)
	a = m.M
	if a5 == 0 {
		d = fk
		c = ao
		e = 0
		goto a
	}
	lM = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[1])))
	lO = m.Env.PyDict_SetItem(m, lN, fl, a5)
	a = m.M
	if lO < 0 {
		d = fk
		c = ao
		e = a5
		goto a
	}
	fm = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fm {
		goto ai
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fn
	if fn != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
ai:
	fo = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fo {
		goto aj
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fp
	if fp != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aj:
	fq = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = lP
	cG = 1
	lQ = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[41])))
	ap = Fn3235(m, lQ, b+80, cG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ap
	if ap == 0 {
		f = 0
		g = 13
		h = cG
		goto b
	}
	fr = 13
	lR = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[40])))
	a6 = Fn3236(m, ap, fs)
	a = m.M
	if a6 == 0 {
		d = fr
		c = ap
		e = 0
		goto a
	}
	lS = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[1])))
	lU = m.Env.PyDict_SetItem(m, lT, fs, a6)
	a = m.M
	if lU < 0 {
		d = fr
		c = ap
		e = a6
		goto a
	}
	ft = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ft {
		goto ak
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fu
	if fu != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
ak:
	fv = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fv {
		goto al
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fw
	if fw != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
al:
	lV = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[25])))
	a7 = Fn3237(m, lW)
	a = m.M
	if a7 == 0 {
		f = 0
		g = 16
		h = cG
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a7
	fx = 16
	l = m.Env.PyTuple_FromArray(m, b+80, int32(1))
	a = m.M
	if l == 0 {
		d = fx
		c = a7
		e = 0
		goto a
	}
	fy = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fy {
		goto am
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fz
	if fz != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
am:
	fA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fA {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = fA + 1
bQ:
	O = Fn3238(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	if O == 0 {
		d = fx
		c = l
		e = l
		goto a
	}
	fB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fB {
		goto an
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fC
	if fC != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
an:
	k = Fn3239(m, O)
	a = m.M
	if k == 0 {
		fD = 0
		V = fD
		W = 16
		X = fD
		Y = l
		goto e
	}
	fE = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[42])))
	lX = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[43])))
	I = Fn3240(m, k, O, fF, fF, lX, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	if I == 0 {
		d = 16
		c = k
		e = l
		goto a
	}
	if O == l {
		goto bR
	}
	lY = m.G1
	lZ = m.Env.PyDict_SetItemString(m, I, lY+76538, l)
	a = m.M
	if !(0 <= lZ) {
		d = 16
		c = k
		e = l
		goto a
	}
bR:
	fG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fG {
		goto ao
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fH
	if fH != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ao:
	aq = 17
	p = m.Env.PyDict_New(m)
	a = m.M
	if p == 0 {
		d = aq
		c = k
		e = 0
		goto a
	}
	l1 = m.G1
	l2 = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[44])))
	l3 = m.G50
	l4 = m.Env.PyDict_SetItem(m, p, l2, l3)
	a = m.M
	if l4 < 0 {
		d = aq
		c = k
		e = p
		goto a
	}
	y = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	if y == 0 {
		d = aq
		c = k
		e = p
		goto a
	}
	fI = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[45])))
	l6 = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[24])))
	l7 = m.Env.PyDict_SetItem(m, y, l5, l6)
	a = m.M
	if l7 < 0 {
		d = aq
		c = k
		e = p
		goto a
	}
	fJ = m.G1
	l8 = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[44])))
	l9 = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[46])))
	ma = m.Env.PyDict_SetItem(m, y, l8, l9)
	a = m.M
	if ma < 0 {
		d = aq
		c = k
		e = p
		goto a
	}
	fK = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[47])))
	mc = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[48])))
	md = m.Env.PyDict_SetItem(m, y, mb, mc)
	a = m.M
	if md < 0 {
		d = aq
		c = k
		e = p
		goto a
	}
	bq = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[49])))
	mf = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[43])))
	mg = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[1])))
	mh = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[50])))
	J = Fn3241(m, bq+681872, me, mf, mg, mh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	if J == 0 {
		d = aq
		c = k
		e = p
		goto a
	}
	mi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+68)) = p
	fL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fL {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = fL + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(J)+76)) = y
	fM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fM {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = fM + 1
bT:
	fN = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fN {
		goto ap
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fO
	if fO != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ap:
	fP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fP {
		goto aq
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fQ
	if fQ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	mj = *(*int32)(unsafe.Add(a, uint32(I)+4))
	mk = m.G9
	ml = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[51])))
	if mj != mk {
		goto bU
	}
	mm = m.Env.PyDict_SetItem(m, I, fR, J)
	a = m.M
	fS = mm
bV:
	cH = 0
	if fS < cH {
		d = aq
		c = k
		e = cH
		goto a
	}
	fT = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fT {
		goto ar
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fU
	if fU != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ar:
	mo = m.G1
	mp = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[42])))
	aA = Fn3242(m, k, mp, O, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aA
	if aA != 0 {
		goto bW
	}
	d = 16
	c = k
	e = cH
	goto a
bU:
	mn = m.Env.PyObject_SetItem(m, I, fR, J)
	a = m.M
	fS = mn
	goto bV
bW:
	mq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aA)
	a = m.M
	fV = 0
	fW = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[1])))
	ms = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[42])))
	mt = m.Env.PyDict_SetItem(m, mr, ms, aA)
	a = m.M
	if !(fV <= mt) {
		d = 16
		c = k
		e = fV
		goto a
	}
	fX = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fX {
		goto as
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fY
	if fY != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	fZ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fZ {
		goto at
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = f0
	if f0 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	f1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < f1 {
		goto au
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = f2
	if f2 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
au:
	f3 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < f3 {
		goto av
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = f4
	if f4 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
av:
	mu = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[25])))
	a8 = Fn3237(m, mv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a8
	if a8 != 0 {
		goto bX
	}
	i4 = 20
	i5 = 0
bY:
	i6 = i4
	i7 = i5
	i8 = 1
bZ:
	i9 = 0
	av = i9
	bR = i6
	aw = i9
	ax = i7
	bS = i8
	goto k
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a8
	br = 1
	n = m.Env.PyTuple_FromArray(m, b+80, br)
	a = m.M
	if n == 0 {
		goto x
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < f5 {
		goto aw
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = f6
	if f6 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	f7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < f7 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = f7 + 1
b0:
	P = Fn3238(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	b4 = 20
	cI = 0
	if P == cI {
		d = b4
		c = n
		e = cI
		goto a
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < f8 {
		goto ax
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = f9
	if f9 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ax:
	aB = Fn3239(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aB
	if aB == 0 {
		d = b4
		c = n
		e = cI
		goto a
	}
	cJ = 0
	ga = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[52])))
	mw = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[43])))
	u = Fn3240(m, aB, P, gb, gb, mw, cJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	if u == cJ {
		d = b4
		c = n
		e = cJ
		goto a
	}
	if P == n {
		goto b1
	}
	gc = 0
	mx = m.G1
	my = m.Env.PyDict_SetItemString(m, u, mx+76538, n)
	a = m.M
	if my < gc {
		d = b4
		c = n
		e = gc
		goto a
	}
b1:
	gd = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gd {
		goto ay
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ge
	if ge != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ay:
	z = m.Env.PyDict_New(m)
	a = m.M
	if z == 0 {
		goto x
	}
	gf = 0
	cK = 20
	gg = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[53])))
	mA = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[54])))
	mB = m.Env.PyDict_SetItem(m, z, mz, mA)
	a = m.M
	if mB < gf {
		d = cK
		c = z
		e = gf
		goto a
	}
	gh = 0
	gi = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[55])))
	mD = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[54])))
	mE = m.Env.PyDict_SetItem(m, z, mC, mD)
	a = m.M
	if mE < gh {
		d = cK
		c = z
		e = gh
		goto a
	}
	mF = *(*int32)(unsafe.Add(a, uint32(u)+4))
	mG = m.G9
	mH = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[56])))
	if mF != mG {
		goto b2
	}
	mI = m.Env.PyDict_SetItem(m, u, gj, z)
	a = m.M
	gk = mI
b3:
	gl = 0
	if gk < gl {
		d = cK
		c = z
		e = gl
		goto a
	}
	gm = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gm {
		goto az
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = gn
	if gn != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
az:
	q = m.Env.PyDict_New(m)
	a = m.M
	if q != 0 {
		goto b4
	}
	f = 0
	g = 24
	h = br
	goto b
x:
	f = 0
	g = 20
	h = br
	goto b
b2:
	mJ = m.Env.PyObject_SetItem(m, u, gj, z)
	a = m.M
	gk = mJ
	goto b3
b4:
	cL = 0
	a9 = 24
	mK = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[57])))
	mM = m.G50
	mN = m.Env.PyDict_SetItem(m, q, mL, mM)
	a = m.M
	if mN < cL {
		d = a9
		c = q
		e = cL
		goto a
	}
	A = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	if A == 0 {
		d = a9
		c = q
		e = cL
		goto a
	}
	gp = 0
	gq = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[45])))
	mP = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[24])))
	mQ = m.Env.PyDict_SetItem(m, A, mO, mP)
	a = m.M
	if mQ < gp {
		d = a9
		c = q
		e = gp
		goto a
	}
	gr = 0
	gs = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[57])))
	mS = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[54])))
	mT = m.Env.PyDict_SetItem(m, A, mR, mS)
	a = m.M
	if mT < gr {
		d = a9
		c = q
		e = gr
		goto a
	}
	gt = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[47])))
	mV = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[58])))
	mW = m.Env.PyDict_SetItem(m, A, mU, mV)
	a = m.M
	if !(0 <= mW) {
		d = a9
		c = q
		e = 0
		goto a
	}
	bs = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[59])))
	mY = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[43])))
	mZ = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[1])))
	m0 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[60])))
	K = Fn3241(m, bs+681888, mX, mY, mZ, m0)
	a = m.M
	if K == 0 {
		d = a9
		c = q
		e = 0
		goto a
	}
	m1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+68)) = q
	gu = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gu {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = gu + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(K)+76)) = A
	gv = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gv {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = gv + 1
b6:
	gw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gw {
		goto aA
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gx
	if gx != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aA:
	gy = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gy {
		goto aB
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gz
	if gz != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	m2 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	m3 = m.G9
	m4 = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[51])))
	if m2 != m3 {
		goto b7
	}
	m5 = m.Env.PyDict_SetItem(m, u, gA, K)
	a = m.M
	gB = m5
b8:
	gC = 0
	if gC <= gB {
		goto b9
	}
	V = gC
	W = 24
	X = 0
	Y = K
	goto e
b7:
	m6 = m.Env.PyObject_SetItem(m, u, gA, K)
	a = m.M
	gB = m6
	goto b8
b9:
	gD = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gD {
		goto aC
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gE
	if gE != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aC:
	m7 = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[52])))
	aC = Fn3242(m, aB, m8, P, u)
	a = m.M
	if aC == 0 {
		goto x
	}
	m9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aC)
	a = m.M
	gF = 0
	gG = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[1])))
	nb = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[52])))
	nc = m.Env.PyDict_SetItem(m, na, nb, aC)
	a = m.M
	if !(gF <= nc) {
		V = gF
		W = 20
		X = 0
		Y = aC
		goto e
	}
	gH = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gH {
		goto aD
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = gI
	if gI != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aD:
	gJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gJ {
		goto aE
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gK
	if gK != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	gL = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gL {
		goto aF
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = gM
	if gM != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	gN = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gN {
		goto aG
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gO
	if gO != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aG:
	bt = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn3243(m, bt, b+76, b+56, b+52)
	a = m.M
	bu = 0
	nd = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[26])))
	ar = Fn3237(m, ne)
	a = m.M
	if ar == bu {
		bw = bu
		bx = bu
		by = bu
		bz = bu
		goto n
	}
	nf = m.G1
	ng = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[42])))
	aD = Fn3237(m, ng)
	a = m.M
	if aD != 0 {
		goto ca
	}
	g5 = ar
	g6 = 0
cb:
	g7 = 0
	bw = g7
	bx = g7
	by = g5
	bz = g6
n:
	Fn3229(m, bw)
	a = m.M
	aF = 0
	Fn3229(m, aF)
	a = m.M
	Fn3229(m, bx)
	a = m.M
	Fn3229(m, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aF
	Fn3229(m, bz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aF
	Fn3229(m, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aF
	Fn3229(m, by)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aF
	nv = m.G58
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	nx = Fn3245(m, bt, nw)
	a = m.M
	if nx != 0 {
		goto cc
	}
	hb = 28
cd:
	nC = *(*int32)(unsafe.Add(a, uint32(b)+76))
	nD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	nE = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn3248(m, bt, nC, nD, nE)
	a = m.M
	f = 0
	g = hb
	h = br
	goto b
aH:
	bA = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn3243(m, bA, b+52, b+56, b+76)
	a = m.M
	bB = 0
	nL = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[26])))
	at = Fn3237(m, nM)
	a = m.M
	if at == bB {
		bD = bB
		bE = bB
		bF = bB
		bG = bB
		goto o
	}
	nN = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[52])))
	aG = Fn3237(m, nO)
	a = m.M
	if aG != 0 {
		goto ce
	}
	ht = at
	hu = 0
cf:
	hv = 0
	bD = hv
	bE = hv
	bF = ht
	bG = hu
o:
	aI = 0
	Fn3229(m, aI)
	a = m.M
	Fn3229(m, bD)
	a = m.M
	Fn3229(m, bE)
	a = m.M
	Fn3229(m, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aI
	Fn3229(m, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aI
	Fn3229(m, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aI
	Fn3229(m, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aI
	n3 = m.G58
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	n5 = Fn3245(m, bA, n4)
	a = m.M
	if n5 != 0 {
		goto cg
	}
	hy = 34
ch:
	oa = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ob = *(*int32)(unsafe.Add(a, uint32(b)+56))
	oc = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn3248(m, bA, oa, ob, oc)
	a = m.M
	f = 0
	g = hy
	h = br
	goto b
aI:
	bw = 0
	bx = aD
	by = ar
	bz = ha
	goto n
ci:
	g8 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < g8 {
		goto aJ
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = g9
	if g9 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aJ:
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b5
	ns = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn3229(m, ns)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b5
	nt = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn3229(m, nt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b5
	nu = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn3229(m, nu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b5
	goto aH
ca:
	nh = m.G1
	ni = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[23])))
	as = Fn3237(m, ni)
	a = m.M
	if as == 0 {
		ha = 0
		goto aI
	}
	nj = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[61])))
	nk = *(*int32)(unsafe.Add(a, uint32(as)+4))
	gQ = *(*int32)(unsafe.Add(a, uint32(nk)+72))
	if gQ == 0 {
		goto cj
	}
	nl = m.T0[gQ].(func(*base.Module, int32, int32) int32)(m, as, gP)
	a = m.M
	ba = nl
ck:
	if ba != 0 {
		goto cl
	}
	bw = as
	bx = aD
	by = ar
	bz = 0
	goto n
cj:
	nm = m.Env.PyObject_GetAttr(m, as, gP)
	a = m.M
	ba = nm
	goto ck
cl:
	gR = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gR {
		goto aK
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gS
	if gS != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aK:
	gT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gT
	nn = m.G1
	no = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = no
	bb = Fn3244(m, ba, b+84, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bb
	gU = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gU {
		goto aL
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = gV
	if gV != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aL:
	if bb == 0 {
		ha = gT
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bb
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aD
	aE = Fn3244(m, ar, b+84, -2147483646)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aE
	Fn3229(m, cM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cM
	gW = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gW {
		goto aM
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = gX
	if gX != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aM:
	gY = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gY {
		goto aN
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = gZ
	if gZ != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aN:
	g0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < g1 {
		goto aO
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = g2
	if g2 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aO:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bv
	if aE == bv {
		bw = bv
		bx = bv
		by = g0
		bz = bv
		goto n
	}
	g3 = 0
	g4 = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[1])))
	nq = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[62])))
	nr = m.Env.PyDict_SetItem(m, np, nq, aE)
	a = m.M
	if g3 <= nr {
		goto ci
	}
	g5 = g3
	g6 = aE
	goto cb
cm:
	nF = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn3229(m, nF)
	a = m.M
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cN
	nG = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn3229(m, nG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cN
	nH = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn3229(m, nH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cN
	nI = *(*int32)(unsafe.Add(a, uint32(b)+76))
	nJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	nK = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn3248(m, bt, nI, nJ, nK)
	a = m.M
	goto aH
cc:
	b6 = m.G1
	Fn3246(m, b6+21260, 28, b6+2279)
	a = m.M
	Fn3247(m, bt, b+68, b+60, b+64)
	a = m.M
	ny = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[1])))
	nz = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[62])))
	nA = m.G5
	nB = m.Env.PyDict_SetItem(m, ny, nz, nA)
	a = m.M
	if 0 <= nB {
		goto cm
	}
	hb = 30
	goto cd
aP:
	oj = m.G1
	ok = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[35])))
	be = Fn3237(m, ok)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = be
	if be == 0 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = be
	cP = 1
	r = m.Env.PyTuple_FromArray(m, b+80, cP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	hA = 48
	cQ = 0
	if r == cQ {
		f = cQ
		g = hA
		h = cP
		goto b
	}
	hB = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < hB {
		goto aR
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = hC
	if hC != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	hD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hD {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = hD + 1
cn:
	Q = Fn3238(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	cR = 0
	if Q == cR {
		D = cQ
		E = hA
		F = cR
		G = cR
		H = cP
		goto g
	}
	hE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hE {
		goto aS
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = hF
	if hF != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aS:
	aJ = Fn3239(m, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aJ
	if aJ == 0 {
		goto aQ
	}
	hG = 1
	cS = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[63])))
	ol = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[43])))
	om = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[64])))
	i = Fn3240(m, aJ, Q, hH, hH, ol, om)
	a = m.M
	if i != 0 {
		goto co
	}
	f = 0
	g = 48
	h = hG
	goto b
cp:
	hw = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < hw {
		goto aT
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = hx
	if hx != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aT:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b7
	n0 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn3229(m, n0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b7
	n1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn3229(m, n1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b7
	n2 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn3229(m, n2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b7
	goto aP
ce:
	nP = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[23])))
	au = Fn3237(m, nQ)
	a = m.M
	if au != 0 {
		goto cq
	}
	hj = 0
cr:
	bD = 0
	bE = aG
	bF = at
	bG = hj
	goto o
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bd
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cO
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aG
	aH = Fn3244(m, at, b+84, -2147483646)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aH
	Fn3229(m, cO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cO
	hk = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < hk {
		goto aU
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = hl
	if hl != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aU:
	hm = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < hm {
		goto aV
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = hn
	if hn != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aV:
	ho = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ho
	hp = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hp {
		goto aW
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = hq
	if hq != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aW:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bC
	if aH == bC {
		bD = bC
		bE = bC
		bF = bC
		bG = ho
		goto o
	}
	hr = 0
	hs = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[1])))
	nY = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[65])))
	nZ = m.Env.PyDict_SetItem(m, nX, nY, aH)
	a = m.M
	if hr <= nZ {
		goto cp
	}
	ht = hr
	hu = aH
	goto cf
cq:
	nR = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[61])))
	nS = *(*int32)(unsafe.Add(a, uint32(au)+4))
	hd = *(*int32)(unsafe.Add(a, uint32(nS)+72))
	if hd == 0 {
		goto ct
	}
	nT = m.T0[hd].(func(*base.Module, int32, int32) int32)(m, au, hc)
	a = m.M
	bc = nT
cu:
	if bc != 0 {
		goto cv
	}
	bD = au
	bE = aG
	bF = at
	bG = 0
	goto o
ct:
	nU = m.Env.PyObject_GetAttr(m, au, hc)
	a = m.M
	bc = nU
	goto cu
cv:
	he = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < he {
		goto aX
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = hf
	if hf != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aX:
	hg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hg
	nV = m.G1
	nW = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = nW
	bd = Fn3244(m, bc, b+84, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bd
	hh = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < hh {
		goto aY
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = hi
	if hi != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aY:
	if bd != 0 {
		goto cs
	}
	hj = hg
	goto cr
cw:
	od = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn3229(m, od)
	a = m.M
	hz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hz
	oe = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn3229(m, oe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hz
	of = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn3229(m, of)
	a = m.M
	og = *(*int32)(unsafe.Add(a, uint32(b)+52))
	oh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	oi = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn3248(m, bA, og, oh, oi)
	a = m.M
	goto aP
cg:
	b8 = m.G1
	Fn3246(m, b8+21260, 34, b8+2279)
	a = m.M
	Fn3247(m, bA, b+64, b+68, b+72)
	a = m.M
	n6 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[1])))
	n7 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[65])))
	n8 = m.G5
	n9 = m.Env.PyDict_SetItem(m, n6, n7, n8)
	a = m.M
	if 0 <= n9 {
		goto cw
	}
	hy = 36
	goto ch
aQ:
	i4 = 48
	i5 = 0
	goto bY
co:
	if Q == r {
		goto cx
	}
	hI = 0
	on = m.G1
	oo = m.Env.PyDict_SetItemString(m, i, on+76538, r)
	a = m.M
	if !(hI <= oo) {
		V = hI
		W = 48
		X = 0
		Y = i
		goto e
	}
cx:
	hJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hJ {
		goto aZ
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = hK
	if hK != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aZ:
	R = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	bH = 64
	if R == 0 {
		hL = 0
		V = hL
		W = bH
		X = hL
		Y = i
		goto e
	}
	hM = 0
	hN = m.G1
	op = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[66])))
	oq = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[24])))
	or = m.Env.PyDict_SetItem(m, R, op, oq)
	a = m.M
	if or < hM {
		v = hM
		w = bH
		x = i
		goto c
	}
	cT = 0
	hO = m.G1
	os = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[47])))
	ot = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[58])))
	ou = m.Env.PyDict_SetItem(m, R, os, ot)
	a = m.M
	if ou < cT {
		v = cT
		w = bH
		x = i
		goto c
	}
	bI = m.G1
	ov = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[67])))
	ow = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[43])))
	ox = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[1])))
	oy = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[68])))
	S = Fn3241(m, bI+681904, ov, ow, ox, oy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	if S == 0 {
		v = cT
		w = bH
		x = i
		goto c
	}
	oz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+76)) = R
	bJ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bJ {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bJ + 1
	if bJ == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bJ
	if bJ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	oA = *(*int32)(unsafe.Add(a, uint32(i)+4))
	oB = m.G9
	oC = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[69])))
	if oA != oB {
		goto cy
	}
	oD = m.Env.PyDict_SetItem(m, i, hP, S)
	a = m.M
	hQ = oD
cz:
	b9 = 0
	if hQ < b9 {
		i3 = bH
		goto a0
	}
	hR = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hR {
		goto a1
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = hS
	if hS != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
a1:
	oF = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[63])))
	aK = Fn3242(m, aJ, oG, Q, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aK
	if aK != 0 {
		goto cA
	}
	i1 = 0
	i2 = b9
cB:
	Z = i1
	aa = 48
	ab = i2
	ac = 0
	ad = i
	goto i
cy:
	oE = m.Env.PyObject_SetItem(m, i, hP, S)
	a = m.M
	hQ = oE
	goto cz
a0:
	V = 0
	W = i3
	X = b9
	Y = i
	goto e
cA:
	oH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aK)
	a = m.M
	ca = 39
	oI = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[40])))
	aL = Fn3237(m, oJ)
	a = m.M
	if aL == 0 {
		i3 = ca
		goto a0
	}
	oK = m.G1
	oL = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[28])))
	bf = Fn3237(m, oL)
	a = m.M
	if bf == 0 {
		V = aL
		W = 45
		X = b9
		Y = i
		goto e
	}
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bf
	cV = m.G1
	oM = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = oM
	oN = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = oN
	aM = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[71])))
	if aM == 0 {
		Z = aL
		aa = ca
		ab = bf
		ac = cU
		ad = i
		goto i
	}
	hT = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < hT {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = hT + 1
cC:
	bK = m.Env.PyObject_Vectorcall(m, aL, b+80|4, int32(-2147483647), aM)
	a = m.M
	hU = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < hU {
		goto a2
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = hV
	if hV != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
a2:
	hW = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < hW {
		goto a3
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = hX
	if hX != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
a3:
	hY = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < hY {
		goto a4
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = hZ
	if hZ != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
a4:
	if bK == 0 {
		h0 = 0
		Z = h0
		aa = ca
		ab = h0
		ac = cU
		ad = i
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aK
	h1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h1
	bg = Fn3244(m, bK, b+84, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bg
	h2 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < h2 {
		goto a5
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = h3
	if h3 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
a5:
	if bg == 0 {
		v = h1
		w = ca
		x = i
		goto c
	}
	h4 = 0
	h5 = m.G1
	oO = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[1])))
	oP = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[63])))
	oQ = m.Env.PyDict_SetItem(m, oO, oP, bg)
	a = m.M
	if !(h4 <= oQ) {
		i1 = h4
		i2 = 0
		goto cB
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < h6 {
		goto a6
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = h7
	if h7 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	h8 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < h8 {
		goto a7
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = h9
	if h9 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	ia = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ia {
		goto a8
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ib
	if ib != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a8:
	ic = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ic {
		goto a9
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = id
	if id != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
a9:
	ie = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ie
	ig = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ig {
		goto ba
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ih
	if ih != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ba:
	oR = m.G1
	oS = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[35])))
	bh = Fn3237(m, oS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bh
	if bh == 0 {
		f = ie
		g = 78
		h = hG
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bh
	ii = 1
	s = m.Env.PyTuple_FromArray(m, b+80, ii)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	if s == 0 {
		i6 = 78
		i7 = 0
		i8 = ii
		goto bZ
	}
	ij = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ij {
		goto bb
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = ik
	if ik != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	il = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < il {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = il + 1
cD:
	j = Fn3238(m, s)
	a = m.M
	if j == 0 {
		f = 0
		g = 78
		h = 1
		goto b
	}
	im = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < im {
		goto bc
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = in
	if in != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bc:
	aN = Fn3239(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aN
	cb = 0
	if aN == cb {
		ce = cb
		goto p
	}
	cW = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[72])))
	oT = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[43])))
	oU = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[73])))
	L = Fn3240(m, aN, j, io, io, oT, oU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	if L == 0 {
		ce = cb
		goto p
	}
	if j == s {
		goto bd
	}
	ip = 0
	oV = m.G1
	oW = m.Env.PyDict_SetItemString(m, L, oV+76538, s)
	a = m.M
	if ip <= oW {
		goto bd
	}
	iZ = 0
	i0 = ip
cE:
	Z = iZ
	aa = 78
	ab = i0
	ac = 0
	ad = j
	goto i
p:
	iZ = ce
	i0 = 0
	goto cE
bd:
	iq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < iq {
		goto be
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ir
	if ir != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
be:
	T = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T
	bL = 94
	if T == 0 {
		v = cb
		w = bL
		x = j
		goto c
	}
	is = 0
	it = m.G1
	oX = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[66])))
	oY = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[24])))
	oZ = m.Env.PyDict_SetItem(m, T, oX, oY)
	a = m.M
	if oZ < is {
		v = is
		w = bL
		x = j
		goto c
	}
	cX = 0
	iu = m.G1
	o0 = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[47])))
	o1 = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[58])))
	o2 = m.Env.PyDict_SetItem(m, T, o0, o1)
	a = m.M
	if o2 < cX {
		v = cX
		w = bL
		x = j
		goto c
	}
	bM = m.G1
	o3 = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[74])))
	o4 = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[43])))
	o5 = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[1])))
	o6 = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[75])))
	U = Fn3241(m, bM+681920, o3, o4, o5, o6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	if U == 0 {
		v = cX
		w = bL
		x = j
		goto c
	}
	o7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+76)) = T
	bN = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bN {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bN + 1
	if bN == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bN
	if bN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	o8 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	o9 = m.G9
	pa = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[69])))
	if o8 != o9 {
		goto cF
	}
	pb = m.Env.PyDict_SetItem(m, L, iv, U)
	a = m.M
	iw = pb
cG:
	bO = 0
	if iw < bO {
		v = bO
		w = bL
		x = j
		goto c
	}
	ix = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ix {
		goto bf
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = iy
	if iy != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bf:
	pd = m.G1
	pe = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[72])))
	aO = Fn3242(m, aN, pe, j, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aO
	if aO == 0 {
		ce = bO
		goto p
	}
	pf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aO)
	a = m.M
	cc = 69
	pg = m.G1
	ph = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[40])))
	aP = Fn3237(m, ph)
	a = m.M
	if aP == 0 {
		v = bO
		w = cc
		x = j
		goto c
	}
	pi = m.G1
	pj = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[28])))
	bi = Fn3237(m, pj)
	a = m.M
	if bi != 0 {
		goto cH
	}
	Z = bO
	aa = 75
	ab = 0
	ac = aP
	ad = j
	goto i
cF:
	pc = m.Env.PyObject_SetItem(m, L, iv, U)
	a = m.M
	iw = pc
	goto cG
cH:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bi
	cY = m.G1
	pk = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = pk
	pl = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = pl
	aQ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[71])))
	if aQ == cd {
		Z = cd
		aa = cc
		ab = bi
		ac = aP
		ad = j
		goto i
	}
	iz = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < iz {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = iz + 1
cI:
	bP = m.Env.PyObject_Vectorcall(m, aP, b+80|4, int32(-2147483647), aQ)
	a = m.M
	iA = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < iA {
		goto bg
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = iB
	if iB != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
bg:
	iC = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < iC {
		goto bh
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = iD
	if iD != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bh:
	iE = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < iE {
		goto bi
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = iF
	if iF != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bi:
	if bP == 0 {
		v = cd
		w = cc
		x = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aO
	iG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = iG
	bj = Fn3244(m, bP, b+84, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bj
	iH = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < iH {
		goto bj
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = iI
	if iI != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
bj:
	if bj == 0 {
		v = iG
		w = cc
		x = j
		goto c
	}
	iJ = 0
	iK = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[1])))
	pn = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[72])))
	po = m.Env.PyDict_SetItem(m, pm, pn, bj)
	a = m.M
	if po < iJ {
		ce = iJ
		goto p
	}
	iL = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < iL {
		goto bk
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = iM
	if iM != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	iN = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < iN {
		goto bl
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = iO
	if iO != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	iP = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < iP {
		goto bm
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = iQ
	if iQ != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	iR = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < iR {
		goto bn
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = iS
	if iS != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	iT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < iT {
		goto bo
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = iU
	if iU != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bo:
	bk = m.Env.PyDict_New(m)
	a = m.M
	if bk == 0 {
		c0 = 1
		goto w
	}
	iV = 0
	iW = m.G1
	pp = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[1])))
	pq = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[77])))
	pr = m.Env.PyDict_SetItem(m, pp, pq, bk)
	a = m.M
	if !(iV <= pr) {
		V = iV
		W = 1
		X = 0
		Y = bk
		goto e
	}
	iX = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < iX {
		goto f
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = iY
	if iY != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	goto f
bs:
	pz = m.Env.PyErr_Occurred(m)
	a = m.M
	if pz != 0 {
		goto f
	}
	pA = m.G1
	pB = m.G3
	pC = *(*int32)(unsafe.Add(a, uint32(pB)))
	m.Env.PyErr_SetString(m, pC, pA+21255)
	a = m.M
	goto f
bu:
	jN = 0
	goto bv
}
func Fn3608(m *base.Module, l0 int32) int32 {
	a := m.M
	var kA, i, kB, dj, kC, kD, kE, dk, dl, b4, cl, dm, dn, do, dp, dq int32
	var dr, cm, kF, kG, kH, kI, cn, ds, co, dt, kJ, du, cp, kK, dv, kL int32
	var dw, dx, dy, dz, dA, dB, dC, cq, aa, bp, dD, dE, cr, kM, kN, a0 int32
	var b5, aM, kO, kP, dF, dG, kQ, dH, dI, cs, bq, kR, kS, ct, b6, cu int32
	var cv, b7, b8, cw, b9, cx, cy, kT, kU, dJ, dK, ca, kV, cb, dL, dM int32
	var kW, dN, dO, kX, az, dP, kY, dQ, kZ, dR, k0, dS, k1, dT, k2, dU int32
	var k3, dV, k4, dW, dX, dY, cz, k5, k6, k7, dZ, k8, d0, br, d1, d2 int32
	var d3, d4, k9, la, d5, lb, lc, cA, ld, d6, d7, d8, d9, ea, le, lf int32
	var lg, cB, lh, li, lj, lk, cC, ll, lm, eb, ln, lo, lp, lq, lr, ls int32
	var lt, lu, lv, lw, cD, lx, ly, ab, cE, ec, ed, a1, ee, a2, ef, lz int32
	var lA, lB, eg, eh, a3, ei, lC, lD, lE, ej, ek, a4, el, lF, lG, lH int32
	var em, en, eo, ep, eq, lI, er, lJ, aN, es, lK, et, a5, eu, lL, lM int32
	var lN, ev, ew, ex, ey, ez, lO, eA, lP, aO, eB, lQ, eC, a6, eD, lR int32
	var lS, lT, eE, eF, eG, eH, eI, lU, eJ, lV, aP, eK, lW, lX, a7, eL int32
	var eM, lY, lZ, l1, eN, eO, eP, eQ, eR, l2, eS, l3, aQ, eT, l4, l5 int32
	var a8, eU, eV, l6, l7, l8, eW, eX, eY, eZ, e0, l9, e1, ma, aR, e2 int32
	var mb, e3, a9, e4, mc, md, me, e5, e6, e7, e8, e9, mf, fa, mg, aS int32
	var fb, mh, fc, ba, fd, mi, mj, mk, fe, ff, fg, fh, fi, ml, fj, mm int32
	var aT, fk, mn, fl, bb, fm, mo, mp, mq, fn, fo, fp, fq, fr, mr, fs int32
	var ms, aU, ft, mt, fu, bc, fv, mu, mv, mw, fw, fx, fy, fz, fA, mx int32
	var cc, my, aV, fB, mz, fC, bd, fD, mA, mB, mC, fE, fF, fG, fH, fI int32
	var cd, mD, fJ, mE, mF, v, Y, w, fK, mG, mH, mI, mJ, fL, fM, mK int32
	var mL, mM, fN, mN, mO, mP, mQ, cF, mR, mS, mT, mU, I, fO, fP, mV int32
	var mW, mX, fQ, fR, mY, mZ, m0, fS, fT, m1, m2, m3, fU, fV, m4, m5 int32
	var m6, fW, fX, m7, m8, m9, fY, fZ, na, nb, nc, cG, bs, nd, ne, nf int32
	var ng, ak, nh, f0, f1, f2, f3, f4, f5, ni, nj, nk, f6, nl, nm, f7 int32
	var f8, f9, ga, gb, nn, no, gc, np, aW, nq, gd, ge, nr, ns, nt, gf int32
	var gg, gh, gi, nu, nv, be, cH, gj, O, gk, gl, gm, x, gn, gp, gq int32
	var J, gr, bt, cI, gs, nw, nx, y, gt, gu, ny, nz, gv, gw, ce, W int32
	var K, gx, gy, nA, nB, nC, gz, gA, nD, nE, nF, gB, gC, nG, nH, nI int32
	var gD, gE, nJ, nK, nL, gF, gG, nM, nN, nO, gH, gI, nP, nQ, nR, gJ int32
	var bu, nS, nT, nU, nV, ae, nW, nX, nY, cJ, gK, bv, nZ, n0, n1, gL int32
	var n2, n3, gM, gN, gO, gP, n4, n5, aA, gQ, n6, gR, gS, gT, gU, n7 int32
	var n8, n9, gV, gW, gX, gY, gZ, g0, g1, g2, oa, ob, bf, P, cK, g3 int32
	var g4, g5, cf, n, cL, g6, g7, g8, q, cM, g9, oc, od, j, ha, hb int32
	var oe, of, hc, hd, N, he, bg, hf, og, oh, oi, hg, hh, oj, ok, ol int32
	var hi, hj, om, on, oo, hk, hl, op, oq, or, hm, bw, os, ot, ou, ov int32
	var X, ow, bx, ox, oy, hn, ho, oz, oA, by, hp, hq, hr, oB, oC, bz int32
	var oD, oE, oF, hs, oG, oH, ht, hu, hv, hw, cN, an, hx, hy, oI, oJ int32
	var oK, cO, bA, oL, oM, oN, oO, ao, oP, bB, oQ, oR, oS, hz, oT, oU int32
	var hA, hB, hC, hD, af, hE, cP, hF, oV, oW, oX, cQ, hG, oY, oZ, o0 int32
	var bC, o1, o2, o3, o4, ap, o5, bD, o6, o7, o8, hH, o9, pa, hI, hJ int32
	var hK, hL, hM, pb, pc, aX, pd, hN, hO, pe, pf, pg, hP, hQ, hR, hS int32
	var hT, hU, hV, hW, ph, pi, bh, hX, hY, Q, hZ, h0, h1, r, h2, h3 int32
	var t, h4, cg, cR, h5, pj, pk, o, h6, pl, pm, h7, h8, cS, A, L int32
	var h9, ia, pn, po, pp, ib, ic, pq, pr, ps, id, ie, pt, pu, pv, ig int32
	var ih, pw, px, py, ii, ij, pz, pA, pB, ik, il, pC, pD, pE, bE, pF int32
	var pG, pH, pI, ag, pJ, pK, pL, cT, im, bF, pM, pN, pO, in, pP, pQ int32
	var io, ip, iq, ah, ir, pR, pS, pT, is, pU, pV, pW, bG, pX, pY, pZ int32
	var p0, aq, p1, bH, p2, p3, p4, it, p5, p6, iu, iv, iw, ix, p7, p8 int32
	var aB, p9, iy, iz, iA, iB, qa, qb, qc, iC, iD, iE, iF, iG, iH, iI int32
	var iJ, qd, qe, bi, R, iK, iL, iM, cU, s, cV, iN, iO, iP, u, cW int32
	var cX, cY, cZ, iQ, c0, iR, qf, qg, p, iS, qh, qi, iT, iU, c1, z int32
	var al, B, iV, iW, qj, qk, ql, iX, iY, qm, qn, qo, iZ, i0, qp, qq int32
	var qr, i1, i2, qs, qt, qu, i3, i4, qv, qw, qx, i5, i6, qy, qz, qA int32
	var i7, i8, qB, qC, qD, c2, bI, qE, qF, qG, qH, ai, qI, qJ, qK, c3 int32
	var i9, bJ, qL, qM, qN, ja, qO, qP, jb, jc, jd, je, bK, aj, jf, jg int32
	var jh, qQ, qR, qS, c4, ji, qT, qU, qV, bL, qW, qX, qY, qZ, ar, q0 int32
	var bM, q1, q2, q3, jj, q4, q5, jk, jl, jm, jn, q6, q7, aC, q8, jo int32
	var jp, jq, jr, q9, ra, rb, js, jt, ju, jv, jw, jx, jy, jz, jA, ch int32
	var rc, jB, rd, re, Z, c5, as, jC, jD, rf, rg, rh, c6, bN, ri, rj int32
	var rk, rl, am, rm, rn, c7, jE, bO, ro, rp, rq, jF, rr, rs, jG, jH int32
	var jI, jJ, jK, jL, rt, ru, rv, aY, jM, rw, jN, jO, rx, ry, rz, jP int32
	var jQ, jR, jS, jT, bj, jU, jV, rA, rB, rC, jW, jX, jY, jZ, bP, bQ int32
	var bR, bS, j0, j1, j2, j3, j4, aD, aE, aF, aG, aH, j5, S, T, U int32
	var V, j6, j7, j8, j9, ka, kb, ac, ad, c8, c9, da, db, at, au, av int32
	var aw, ax, ay, c, d, e, f, b, g, h, kc, kd, C, D, E, F int32
	var G, H, ke, kf, bT, bU, bV, bW, bX, bk, bl, bm, bn, bo, kg, kh int32
	var bY, bZ, b0, b1, aI, aJ, aK, aL, ki, kj, aZ, b2, b3, kk, kl, ci int32
	var cj, dc, km, kn, ko, dd, de, kp, kq, rD, rE, rF, df, dg, kr, ks int32
	var kt, ku, k, l, rG, kv, rH, rI, dh, kw, ck, rJ, kx, ky, rK, rL int32
	var rM, rN, rO, rP, kz, di int32
	var rQ int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = kJ, nh, nq, nW, nX, n6, ow, oP, o5, pd, pJ, pK, p1, p9, qI, qJ
	_, _, _, _ = q0, q8, rm, rw
	kA = m.G0
	i = kA - 256
	m.G0 = i
	kB = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[78])))
	if dj == 0 {
		goto a6
	}
	if dj != l0 {
		goto a7
	}
	di = 0
C:
	m.G0 = i + 256
	return di
a6:
	dk = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < dk {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = dk + 1
a8:
	dl = m.G1
	*(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[78]))) = l0
	b4 = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[79]))) = b4
	cl = 0
	if b4 != 0 {
		goto a9
	}
	k = cl
	l = 1
b:
	rG = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(rG)+uint32(_consts[78])))
	if kv == 0 {
		goto ba
	}
	rH = m.G1
	rI = *(*int32)(unsafe.Add(a, uint32(rH)+uint32(_consts[79])))
	if k^1|base.B2i32(rI == 0) != 0 {
		ck = kv
		goto bb
	}
	dh = m.G1
	Fn3629(m, dh+85188, l, dh+4345)
	a = m.M
	kw = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[78])))
	if kw == 0 {
		goto h
	}
	ck = kw
bb:
	rJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(rJ)+uint32(_consts[78]))) = 0
	kx = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < kx {
		goto h
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = ky
	if ky != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
h:
	rO = m.G1
	rP = *(*int32)(unsafe.Add(a, uint32(rO)+uint32(_consts[78])))
	if rP != 0 {
		goto bc
	}
	kz = -1
bd:
	di = kz
	goto C
a7:
	kC = m.G1
	kD = m.G6
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	m.Env.PyErr_SetString(m, kE, kC+94630)
	a = m.M
	di = -1
	goto C
a9:
	dm = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < dm {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = dm + 1
be:
	dn = m.G1
	do = m.Env.PyImport_AddModuleRef(m, dn+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[80]))) = do
	if do == 0 {
		k = cl
		l = 1
		goto b
	}
	dp = m.G1
	dq = m.Env.PyImport_AddModuleRef(m, dp+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[81]))) = dq
	if dq == 0 {
		k = cl
		l = 1
		goto b
	}
	dr = 0
	cm = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[78])))
	kG = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[80])))
	kH = m.Env.PyObject_SetAttrString(m, kF, cm+76223, kG)
	a = m.M
	if !(dr <= kH) {
		k = dr
		l = 1
		goto b
	}
	kI = m.G7
	cn = *(*int32)(unsafe.Add(a, uint32(kI)))
	if cn&-65536 == 51314688 {
		goto bf
	}
	ds = 16
	*(*int32)(unsafe.Add(a, uint32(i+32))) = int32(uint32(cn) >> 24)
	*(*int32)(unsafe.Add(a, uint32(i+36))) = int32(uint32(cn)>>(uint(ds)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = 64424509443
	co = m.G1
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = co + 85193
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = co + 49329
	dt = i + 48
	kJ = m.Env.PyOS_snprintf(m, dt, int32(200), co+66380, i+ds)
	a = m.M
	du = 1
	cp = 0
	kK = m.Env.PyErr_WarnEx(m, cp, dt, du)
	a = m.M
	if kK < cp {
		k = cp
		l = du
		goto b
	}
bf:
	dv = 0
	kL = m.G1
	dw = m.Env.PyTuple_New(m, dv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[82]))) = dw
	if dw == 0 {
		k = dv
		l = 1
		goto b
	}
	dx = 0
	dy = m.G1
	dz = m.Env.PyBytes_FromStringAndSize(m, dy+95378, dx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[83]))) = dz
	if dz == 0 {
		k = dx
		l = 1
		goto b
	}
	dA = 0
	dB = m.G1
	dC = m.Env.PyUnicode_FromStringAndSize(m, dB+95378, dA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[84]))) = dC
	if dC == 0 {
		k = dA
		l = 1
		goto b
	}
	cq = 0
	aa = m.Env.PyBytes_FromStringAndSize(m, cq, int32(14303))
	a = m.M
	if aa == cq {
		k = cq
		l = 1
		goto b
	}
	bp = aa + 16
	dD = 0
	dE = dD
	cr = dD
bg:
	kM = m.G1
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(kM+202272+cr))))
	a0 = dE
	b5 = kN | 65280
	aM = cr + 1
bh:
	if b5&1 == 0 {
		goto bi
	}
	kO = m.G1
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(kO+202272+aM))))
	*(*uint8)(unsafe.Add(a, uint32(bp+a0))) = uint8(kP)
	dF = 1
	b7 = a0 + dF
	b8 = aM + dF
bj:
	if 14303 <= uint32(b7) {
		goto bk
	}
	if b5&512 == 0 {
		dE = b7
		cr = b8
		goto bg
	}
	a0 = b7
	b5 = int32(uint32(b5) >> 1)
	aM = b8
	goto bh
bk:
	if b8 != 4594 {
		goto bl
	}
	cw = 0
	b9 = cw
	cx = cw
	cy = cw
bm:
	kT = m.G1
	kU = int32(*(*uint16)(unsafe.Add(a, uint32(kT+201712+b9))))
	dJ = kU & 4095
	dK = 0
	ca = m.Env.PyUnicode_DecodeUTF8(m, bp+cx, dJ, dK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = ca
	if ca == dK {
		cb = ca
		goto D
	}
	if uint32(cy) < 37 {
		cb = ca
		goto D
	}
	m.Env.PyUnicode_InternInPlace(m, i+48)
	a = m.M
	kV = *(*int32)(unsafe.Add(a, uint32(i)+48))
	cb = kV
D:
	if cb != 0 {
		goto bn
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dL {
		goto q
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dM
	if dM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
q:
	k = 0
	l = 1
	goto b
bi:
	dG = aM + 2
	kQ = m.G1
	dH = kQ + 202272 + aM
	dI = int32(*(*int8)(unsafe.Add(a, uint32(dH))))
	cs = dI & 255
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(dH+1))))
	if dI <= -1 {
		goto bo
	}
	ct = dG
	b6 = bq
	cu = cs
E:
	cv = b6 + 3
	if cv == 0 {
		goto bp
	}
	base.MemoryCopy(m, bp+a0, bp+(a0-(cu+b6))+-3, cv)
bp:
	b7 = cv + a0
	b8 = ct
	goto bj
bo:
	if !(base.I32_extend8_s(bq) < 0) {
		ct = dG
		b6 = bq & 31
		cu = bq<<2&384 + cs
		goto E
	}
	kR = m.G1
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(kR+202272+aM+2))))
	ct = aM + 3
	b6 = kS
	cu = bq<<7&16256 + cs
	goto E
F:
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	k = kt
	l = ku
	goto b
bl:
	rD = m.G1
	rE = m.G6
	rF = *(*int32)(unsafe.Add(a, uint32(rE)))
	m.Env.PyErr_SetString(m, rF, rD+64509)
	a = m.M
	df = 0
	dg = 1
	kr = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < kr {
		k = df
		l = dg
		goto b
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ks
	if ks != 0 {
		k = df
		l = dg
		goto b
	}
	kt = df
	ku = dg
	goto F
bq:
	kX = m.G1
	az = bp + dN
	dP = m.Env.PyBytes_FromStringAndSize(m, az, int32(41))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[85]))) = dP
	if dP == 0 {
		goto i
	}
	kY = m.G1
	dQ = m.Env.PyBytes_FromStringAndSize(m, az+41, int32(117))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[86]))) = dQ
	if dQ == 0 {
		goto i
	}
	kZ = m.G1
	dR = m.Env.PyBytes_FromStringAndSize(m, az+158, int32(77))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[87]))) = dR
	if dR == 0 {
		goto i
	}
	k0 = m.G1
	dS = m.Env.PyBytes_FromStringAndSize(m, az+235, int32(125))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[88]))) = dS
	if dS == 0 {
		goto i
	}
	k1 = m.G1
	dT = m.Env.PyBytes_FromStringAndSize(m, az+360, int32(89))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[89]))) = dT
	if dT == 0 {
		goto i
	}
	k2 = m.G1
	dU = m.Env.PyBytes_FromStringAndSize(m, az+449, int32(82))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[90]))) = dU
	if dU == 0 {
		goto i
	}
	k3 = m.G1
	dV = m.Env.PyBytes_FromStringAndSize(m, az+531, int32(32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[91]))) = dV
	if dV == 0 {
		goto i
	}
	k4 = m.G1
	dW = m.Env.PyBytes_FromStringAndSize(m, az+563, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[92]))) = dW
	if dW == 0 {
		goto i
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dX {
		goto G
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dY
	if dY != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
G:
	cz = 196
br:
	k5 = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(k5+843620+cz)))
	k7 = m.Env.PyObject_Hash(m, k6)
	a = m.M
	if k7 == -1 {
		goto q
	}
	dZ = cz + 4
	if dZ != 780 {
		cz = dZ
		goto br
	}
	k8 = m.G8
	*(*int32)(unsafe.Add(a, uint32(i))) = k8
	d0 = 1
	br = m.Env.PyTuple_Pack(m, d0, i)
	a = m.M
	if br == 0 {
		goto bs
	}
	d1 = m.G1
	d2 = Fn3609(m, 0, d1+687920, br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[93]))) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < d3 {
		d5 = d2
		goto bt
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = d4
	if d4 != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
bu:
	k9 = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[93])))
	d5 = la
bt:
	if d5 != 0 {
		goto H
	}
bs:
	lb = m.Env.PyErr_Occurred(m)
	a = m.M
	if lb == 0 {
		goto H
	}
	k = 1
	l = d0
	goto b
bn:
	kW = m.G1
	*(*int32)(unsafe.Add(a, uint32(kW+843620+b9+196))) = cb
	dN = cx + dJ
	dO = cy + 1
	if dO != 138 {
		b9 = b9 + 4
		cx = dN
		cy = dO
		goto bm
	}
	goto bq
i:
	dd = 0
	de = 1
	kp = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < kp {
		k = dd
		l = de
		goto b
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = kq
	if kq == 0 {
		kt = dd
		ku = de
		goto F
	}
	k = dd
	l = de
	goto b
H:
	lc = m.Env.PyErr_Occurred(m)
	a = m.M
	if lc != 0 {
		goto e
	}
	cA = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[93])))
	d6 = 0
	d7 = Fn3609(m, ld, cA+688008, d6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[94]))) = d7
	if d7 == d6 {
		goto bv
	}
	d8 = m.G1
	d9 = 0
	ea = Fn3609(m, d9, d8+688028, d9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[95]))) = ea
	if ea != 0 {
		goto bw
	}
bv:
	le = m.Env.PyErr_Occurred(m)
	a = m.M
	if le != 0 {
		goto e
	}
bw:
	lf = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[96])))
	if lg == 0 {
		goto bx
	}
	cB = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[78])))
	li = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[97])))
	lj = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[98])))
	lk = m.Env.PyObject_SetAttr(m, lh, li, lj)
	a = m.M
	if lk < 0 {
		goto e
	}
bx:
	cC = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if cC == 0 {
		goto e
	}
	ll = m.G1
	lm = m.Env.PyDict_GetItemString(m, cC, ll+85193)
	a = m.M
	if lm != 0 {
		goto by
	}
	eb = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[78])))
	lo = m.Env.PyDict_SetItemString(m, cC, eb+85193, ln)
	a = m.M
	if lo < 0 {
		goto e
	}
by:
	lp = Fn3610(m)
	a = m.M
	if lp < 0 {
		goto e
	}
	lq = Fn3611(m)
	a = m.M
	if lq < 0 {
		goto e
	}
	lr = Fn3612(m)
	a = m.M
	if lr < 0 {
		goto e
	}
	ls = Fn3613(m)
	a = m.M
	if ls < 0 {
		goto e
	}
	lt = Fn3614(m)
	a = m.M
	if lt < 0 {
		goto e
	}
	lu = Fn3615(m)
	a = m.M
	if lu < 0 {
		goto e
	}
	lv = Fn3616(m)
	a = m.M
	if lv < 0 {
		goto e
	}
	lw = Fn3617(m)
	a = m.M
	if lw < 0 {
		goto e
	}
	cD = m.G1
	rQ = *(*int64)(unsafe.Add(a, uint32(cD)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = rQ
	lx = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = lx
	ly = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[101])))
	ab = Fn3618(m, ly, i+48, 3)
	a = m.M
	if ab == 0 {
		goto e
	}
	cE = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[100])))
	ed = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[102])))
	a1 = 1
	ee = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[99])))
	a2 = Fn3619(m, ab, ee)
	a = m.M
	if a2 == 0 {
		ac = a1
		ad = ab
		goto f
	}
	ef = 0
	lz = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[79])))
	lB = m.Env.PyDict_SetItem(m, lA, ee, a2)
	a = m.M
	if lB < ef {
		S = a1
		T = a2
		U = ef
		V = ab
		goto d
	}
	eg = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < eg {
		goto I
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = eh
	if eh != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
I:
	a3 = Fn3619(m, ab, ed)
	a = m.M
	if a3 == 0 {
		ac = a1
		ad = ab
		goto f
	}
	ei = 0
	lC = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[79])))
	lE = m.Env.PyDict_SetItem(m, lD, ed, a3)
	a = m.M
	if lE < ei {
		S = a1
		T = a3
		U = ei
		V = ab
		goto d
	}
	ej = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ej {
		goto J
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = ek
	if ek != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
J:
	a4 = Fn3619(m, ab, ec)
	a = m.M
	if a4 == 0 {
		ac = a1
		ad = ab
		goto f
	}
	el = 0
	lF = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[79])))
	lH = m.Env.PyDict_SetItem(m, lG, ec, a4)
	a = m.M
	if lH < el {
		S = a1
		T = a4
		U = el
		V = ab
		goto d
	}
	em = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < em {
		goto K
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = en
	if en != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
K:
	eo = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eo {
		goto L
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ep
	if ep != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
L:
	eq = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = lI
	er = 1
	lJ = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[104])))
	aN = Fn3618(m, lJ, i+48, er)
	a = m.M
	if aN != 0 {
		goto bz
	}
	k = er
	l = 3
	goto b
e:
	ko = 1
	k = ko
	l = ko
	goto b
M:
	dc = 1
	km = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < km {
		k = dc
		l = ci
		goto b
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = kn
	if kn != 0 {
		k = dc
		l = ci
		goto b
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
	k = dc
	l = ci
	goto b
l:
	if aZ == 0 {
		goto r
	}
	kk = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < kk {
		goto r
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = kl
	if kl != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
r:
	if b3 != 0 {
		ci = b2
		cj = b3
		goto M
	}
	k = 1
	l = b2
	goto b
k:
	ki = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ki {
		aZ = aI
		b2 = aJ
		b3 = aK
		goto l
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = kj
	if kj != 0 {
		aZ = aI
		b2 = aJ
		b3 = aK
		goto l
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	aZ = aI
	b2 = aJ
	b3 = aK
	goto l
m:
	if b1 == 0 {
		aZ = bY
		b2 = bZ
		b3 = b0
		goto l
	}
	aI = bY
	aJ = bZ
	aK = b0
	aL = b1
	goto k
n:
	kg = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < kg {
		bY = bk
		bZ = bl
		b0 = bm
		b1 = bo
		goto m
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = kh
	if kh != 0 {
		bY = bk
		bZ = bl
		b0 = bm
		b1 = bo
		goto m
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
	bY = bk
	bZ = bl
	b0 = bm
	b1 = bo
	goto m
o:
	if bW == 0 {
		bY = bT
		bZ = bU
		b0 = bV
		b1 = bX
		goto m
	}
	bk = bT
	bl = bU
	bm = bV
	bn = bW
	bo = bX
	goto n
c:
	ke = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ke {
		bT = C
		bU = D
		bV = F
		bW = G
		bX = H
		goto o
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = kf
	if kf != 0 {
		bT = C
		bU = D
		bV = F
		bW = G
		bX = H
		goto o
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	bT = C
	bU = D
	bV = F
	bW = G
	bX = H
	goto o
a:
	kc = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < kc {
		goto N
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = kd
	if kd != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
N:
	if e == 0 {
		bT = c
		bU = d
		bV = f
		bW = g
		bX = h
		goto o
	}
	C = c
	D = d
	E = e
	F = f
	G = g
	H = h
	goto c
g:
	c = at
	d = au
	e = 0
	f = av
	b = aw
	g = ax
	h = ay
	goto a
s:
	db = 0
	at = db
	au = c8
	av = c9
	aw = da
	ax = db
	ay = db
	goto g
f:
	c8 = ac
	c9 = 0
	da = ad
	goto s
O:
	kb = 0
	c = j6
	d = j7
	e = j8
	f = j9
	b = ka
	g = kb
	h = kb
	goto a
d:
	j6 = 0
	j7 = S
	j8 = T
	j9 = U
	ka = V
	goto O
bz:
	es = 3
	lK = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[103])))
	a5 = Fn3619(m, aN, et)
	a = m.M
	if a5 == 0 {
		ac = es
		ad = aN
		goto f
	}
	eu = 0
	lL = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[79])))
	lN = m.Env.PyDict_SetItem(m, lM, et, a5)
	a = m.M
	if lN < eu {
		S = es
		T = a5
		U = eu
		V = aN
		goto d
	}
	ev = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ev {
		goto P
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = ew
	if ew != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
P:
	ex = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ex {
		goto Q
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ey
	if ey != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
Q:
	ez = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = lO
	eA = 1
	lP = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[106])))
	aO = Fn3618(m, lP, i+48, eA)
	a = m.M
	if aO == 0 {
		k = eA
		l = 4
		goto b
	}
	eB = 4
	lQ = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[105])))
	a6 = Fn3619(m, aO, eC)
	a = m.M
	if a6 == 0 {
		ac = eB
		ad = aO
		goto f
	}
	eD = 0
	lR = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[79])))
	lT = m.Env.PyDict_SetItem(m, lS, eC, a6)
	a = m.M
	if lT < eD {
		S = eB
		T = a6
		U = eD
		V = aO
		goto d
	}
	eE = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eE {
		goto R
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = eF
	if eF != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
R:
	eG = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eG {
		goto S
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eH
	if eH != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
S:
	eI = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = lU
	eJ = 1
	lV = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[108])))
	aP = Fn3618(m, lV, i+48, eJ)
	a = m.M
	if aP == 0 {
		k = eJ
		l = 5
		goto b
	}
	eK = 5
	lW = m.G1
	lX = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[107])))
	a7 = Fn3619(m, aP, lX)
	a = m.M
	if a7 == 0 {
		ac = eK
		ad = aP
		goto f
	}
	eL = 0
	eM = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[79])))
	lZ = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[109])))
	l1 = m.Env.PyDict_SetItem(m, lY, lZ, a7)
	a = m.M
	if l1 < eL {
		S = eK
		T = a7
		U = eL
		V = aP
		goto d
	}
	eN = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < eN {
		goto T
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = eO
	if eO != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
T:
	eP = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eP {
		goto U
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eQ
	if eQ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
U:
	eR = m.G1
	l2 = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = l2
	eS = 1
	l3 = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[108])))
	aQ = Fn3618(m, l3, i+48, eS)
	a = m.M
	if aQ == 0 {
		k = eS
		l = 6
		goto b
	}
	eT = 6
	l4 = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[110])))
	a8 = Fn3619(m, aQ, l5)
	a = m.M
	if a8 == 0 {
		ac = eT
		ad = aQ
		goto f
	}
	eU = 0
	eV = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[79])))
	l7 = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[111])))
	l8 = m.Env.PyDict_SetItem(m, l6, l7, a8)
	a = m.M
	if l8 < eU {
		S = eT
		T = a8
		U = eU
		V = aQ
		goto d
	}
	eW = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < eW {
		goto V
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = eX
	if eX != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
V:
	eY = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eY {
		goto W
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eZ
	if eZ != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
W:
	e0 = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = l9
	e1 = 1
	ma = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[113])))
	aR = Fn3618(m, ma, i+48, e1)
	a = m.M
	if aR == 0 {
		k = e1
		l = 7
		goto b
	}
	e2 = 7
	mb = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[112])))
	a9 = Fn3619(m, aR, e3)
	a = m.M
	if a9 == 0 {
		ac = e2
		ad = aR
		goto f
	}
	e4 = 0
	mc = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[79])))
	me = m.Env.PyDict_SetItem(m, md, e3, a9)
	a = m.M
	if me < e4 {
		S = e2
		T = a9
		U = e4
		V = aR
		goto d
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < e5 {
		goto X
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = e6
	if e6 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
X:
	e7 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < e7 {
		goto Y
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = e8
	if e8 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
Y:
	e9 = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = mf
	fa = 1
	mg = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[115])))
	aS = Fn3618(m, mg, i+48, fa)
	a = m.M
	if aS == 0 {
		k = fa
		l = 8
		goto b
	}
	fb = 8
	mh = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[114])))
	ba = Fn3619(m, aS, fc)
	a = m.M
	if ba == 0 {
		ac = fb
		ad = aS
		goto f
	}
	fd = 0
	mi = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[79])))
	mk = m.Env.PyDict_SetItem(m, mj, fc, ba)
	a = m.M
	if mk < fd {
		S = fb
		T = ba
		U = fd
		V = aS
		goto d
	}
	fe = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fe {
		goto Z
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = ff
	if ff != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
Z:
	fg = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fg {
		goto aa
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fh
	if fh != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aa:
	fi = m.G1
	ml = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = ml
	fj = 1
	mm = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[117])))
	aT = Fn3618(m, mm, i+48, fj)
	a = m.M
	if aT == 0 {
		k = fj
		l = 9
		goto b
	}
	fk = 9
	mn = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[116])))
	bb = Fn3619(m, aT, fl)
	a = m.M
	if bb == 0 {
		ac = fk
		ad = aT
		goto f
	}
	fm = 0
	mo = m.G1
	mp = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[79])))
	mq = m.Env.PyDict_SetItem(m, mp, fl, bb)
	a = m.M
	if mq < fm {
		S = fk
		T = bb
		U = fm
		V = aT
		goto d
	}
	fn = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fn {
		goto ab
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fo
	if fo != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
ab:
	fp = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fp {
		goto ac
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fq
	if fq != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
ac:
	fr = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = mr
	fs = 1
	ms = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[119])))
	aU = Fn3618(m, ms, i+48, fs)
	a = m.M
	if aU == 0 {
		k = fs
		l = 10
		goto b
	}
	ft = 10
	mt = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[118])))
	bc = Fn3619(m, aU, fu)
	a = m.M
	if bc == 0 {
		ac = ft
		ad = aU
		goto f
	}
	fv = 0
	mu = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[79])))
	mw = m.Env.PyDict_SetItem(m, mv, fu, bc)
	a = m.M
	if mw < fv {
		S = ft
		T = bc
		U = fv
		V = aU
		goto d
	}
	fw = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fw {
		goto ad
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fx
	if fx != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
ad:
	fy = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fy {
		goto ae
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fz
	if fz != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
ae:
	fA = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = mx
	cc = 1
	my = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[121])))
	aV = Fn3618(m, my, i+48, cc)
	a = m.M
	if aV == 0 {
		k = cc
		l = 11
		goto b
	}
	fB = 11
	mz = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[120])))
	bd = Fn3619(m, aV, fC)
	a = m.M
	if bd == 0 {
		ac = fB
		ad = aV
		goto f
	}
	fD = 0
	mA = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[79])))
	mC = m.Env.PyDict_SetItem(m, mB, fC, bd)
	a = m.M
	if mC < fD {
		S = fB
		T = bd
		U = fD
		V = aV
		goto d
	}
	fE = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fE {
		goto af
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fF
	if fF != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
af:
	fG = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fG {
		goto ag
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fH
	if fH != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
ag:
	fI = 0
	cd = m.G1
	mD = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[82])))
	fJ = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[122])))
	mE = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[123])))
	mF = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[124])))
	v = Fn3620(m, fI, mD, fJ, fJ, mE, mF)
	a = m.M
	if v == 0 {
		k = cc
		l = 14
		goto b
	}
	Y = 59
	w = m.Env.PyDict_New(m)
	a = m.M
	if w == 0 {
		c8 = Y
		c9 = fI
		da = v
		goto s
	}
	fK = 0
	mG = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[125])))
	mI = m.G5
	mJ = m.Env.PyDict_SetItem(m, w, mH, mI)
	a = m.M
	if mJ < fK {
		S = Y
		T = w
		U = fK
		V = v
		goto d
	}
	fL = 0
	fM = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[126])))
	mL = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[127])))
	mM = m.Env.PyDict_SetItem(m, w, mK, mL)
	a = m.M
	if mM < fL {
		S = Y
		T = w
		U = fL
		V = v
		goto d
	}
	fN = 0
	mN = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[128])))
	mP = m.G5
	mQ = m.Env.PyDict_SetItem(m, w, mO, mP)
	a = m.M
	if mQ < fN {
		S = Y
		T = w
		U = fN
		V = v
		goto d
	}
	cF = 0
	mR = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[129])))
	mT = m.G5
	mU = m.Env.PyDict_SetItem(m, w, mS, mT)
	a = m.M
	if mU < cF {
		S = Y
		T = w
		U = cF
		V = v
		goto d
	}
	I = m.Env.PyDict_New(m)
	a = m.M
	if I == 0 {
		S = Y
		T = w
		U = cF
		V = v
		goto d
	}
	fO = 0
	fP = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[125])))
	mW = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[130])))
	mX = m.Env.PyDict_SetItem(m, I, mV, mW)
	a = m.M
	if mX < fO {
		aD = Y
		aE = w
		aF = fO
		aG = v
		aH = I
		goto j
	}
	fQ = 0
	fR = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[131])))
	mZ = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[132])))
	m0 = m.Env.PyDict_SetItem(m, I, mY, mZ)
	a = m.M
	if m0 < fQ {
		aD = Y
		aE = w
		aF = fQ
		aG = v
		aH = I
		goto j
	}
	fS = 0
	fT = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[133])))
	m2 = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[134])))
	m3 = m.Env.PyDict_SetItem(m, I, m1, m2)
	a = m.M
	if m3 < fS {
		aD = Y
		aE = w
		aF = fS
		aG = v
		aH = I
		goto j
	}
	fU = 0
	fV = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[126])))
	m5 = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[135])))
	m6 = m.Env.PyDict_SetItem(m, I, m4, m5)
	a = m.M
	if m6 < fU {
		aD = Y
		aE = w
		aF = fU
		aG = v
		aH = I
		goto j
	}
	fW = 0
	fX = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[128])))
	m8 = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[136])))
	m9 = m.Env.PyDict_SetItem(m, I, m7, m8)
	a = m.M
	if m9 < fW {
		aD = Y
		aE = w
		aF = fW
		aG = v
		aH = I
		goto j
	}
	fY = 0
	fZ = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[129])))
	nb = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[137])))
	nc = m.Env.PyDict_SetItem(m, I, na, nb)
	a = m.M
	if nc < fY {
		aD = Y
		aE = w
		aF = fY
		aG = v
		aH = I
		goto j
	}
	cG = 0
	bs = m.G1
	nd = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[138])))
	ne = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[123])))
	nf = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[79])))
	ng = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[139])))
	ak = Fn3621(m, bs+687760, cG, nd, ne, nf, ng)
	a = m.M
	if ak == cG {
		aD = Y
		aE = w
		aF = cG
		aG = v
		aH = I
		goto j
	}
	nh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+68)) = w
	f0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < f0 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = f0 + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(ak)+76)) = I
	f1 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < f1 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = f1 + 1
bB:
	f2 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < f2 {
		goto ah
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = f3
	if f3 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ah:
	f4 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < f4 {
		goto ai
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = f5
	if f5 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ai:
	ni = *(*int32)(unsafe.Add(a, uint32(v)+4))
	nj = m.G9
	nk = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[140])))
	if ni != nj {
		goto bC
	}
	nl = m.Env.PyDict_SetItem(m, v, f6, ak)
	a = m.M
	f7 = nl
bD:
	f8 = 0
	if f7 < f8 {
		j1 = Y
		j2 = f8
		j3 = ak
		goto aj
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < f9 {
		goto ak
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ga
	if ga != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ak:
	gb = m.G1
	nn = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[82])))
	no = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[122])))
	gc = 14
	np = m.G8
	aW = Fn3622(m, np, no, nn, v)
	a = m.M
	if aW == 0 {
		ac = gc
		ad = v
		goto f
	}
	nq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aW)
	a = m.M
	gd = 0
	ge = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[79])))
	ns = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[122])))
	nt = m.Env.PyDict_SetItem(m, nr, ns, aW)
	a = m.M
	if nt < gd {
		j1 = gc
		j2 = gd
		j3 = aW
		goto aj
	}
	gf = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gf {
		goto al
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = gg
	if gg != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
al:
	gh = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gh {
		goto am
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gi
	if gi != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
am:
	nu = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[122])))
	be = Fn3623(m, nv)
	a = m.M
	if be != 0 {
		goto bE
	}
	k = cc
	l = 162
	goto b
j:
	j5 = 0
	c = j5
	d = aD
	e = aE
	f = aF
	b = aG
	g = aH
	h = j5
	goto a
bC:
	nm = m.Env.PyObject_SetItem(m, v, f6, ak)
	a = m.M
	f7 = nm
	goto bD
aj:
	j4 = 0
	at = j4
	au = j1
	av = j2
	aw = v
	ax = j4
	ay = j3
	goto g
bE:
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = be
	cH = 0
	gj = 162
	O = m.Env.PyTuple_FromArray(m, i+48, int32(1))
	a = m.M
	if O == cH {
		c8 = gj
		c9 = cH
		da = be
		goto s
	}
	gk = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gk {
		goto an
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gl
	if gl != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
an:
	gm = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gm {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = gm + 1
bF:
	x = Fn3624(m, O)
	a = m.M
	if x == 0 {
		gn = 0
		at = gn
		au = gj
		av = cH
		aw = O
		ax = gn
		ay = O
		goto g
	}
	gp = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gp {
		goto ao
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gq
	if gq != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ao:
	J = Fn3625(m, x)
	a = m.M
	if J == 0 {
		gr = 0
		bk = gr
		bl = 162
		bm = gr
		bn = x
		bo = O
		goto n
	}
	bt = 162
	cI = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[141])))
	nw = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[123])))
	nx = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[142])))
	y = Fn3620(m, J, x, gs, gs, nw, nx)
	a = m.M
	if y == 0 {
		gt = 0
		at = gt
		au = bt
		av = gt
		aw = J
		ax = x
		ay = O
		goto g
	}
	if x == O {
		goto bG
	}
	gu = 0
	ny = m.G1
	nz = m.Env.PyDict_SetItemString(m, y, ny+76538, O)
	a = m.M
	if !(gu <= nz) {
		c = 0
		d = bt
		e = y
		f = gu
		b = J
		g = x
		h = O
		goto a
	}
bG:
	gv = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gv {
		goto ap
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gw
	if gw != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ap:
	ce = 0
	W = m.Env.PyList_New(m, ce)
	a = m.M
	if W == ce {
		aD = bt
		aE = y
		aF = ce
		aG = J
		aH = x
		goto j
	}
	K = m.Env.PyDict_New(m)
	a = m.M
	if K == 0 {
		c = 0
		d = 226
		e = y
		f = ce
		b = J
		g = x
		h = W
		goto a
	}
	gx = 0
	gy = m.G1
	nA = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[125])))
	nB = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[143])))
	nC = m.Env.PyDict_SetItem(m, K, nA, nB)
	a = m.M
	if !(gx <= nC) {
		c = K
		d = 226
		e = y
		f = gx
		b = J
		g = x
		h = W
		goto a
	}
	gz = 0
	gA = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[131])))
	nE = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[132])))
	nF = m.Env.PyDict_SetItem(m, K, nD, nE)
	a = m.M
	if !(gz <= nF) {
		c = K
		d = 226
		e = y
		f = gz
		b = J
		g = x
		h = W
		goto a
	}
	gB = 0
	gC = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[133])))
	nH = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[144])))
	nI = m.Env.PyDict_SetItem(m, K, nG, nH)
	a = m.M
	if !(gB <= nI) {
		c = K
		d = 226
		e = y
		f = gB
		b = J
		g = x
		h = W
		goto a
	}
	gD = 0
	gE = m.G1
	nJ = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[126])))
	nK = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[135])))
	nL = m.Env.PyDict_SetItem(m, K, nJ, nK)
	a = m.M
	if !(gD <= nL) {
		c = K
		d = 226
		e = y
		f = gD
		b = J
		g = x
		h = W
		goto a
	}
	gF = 0
	gG = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[128])))
	nN = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[136])))
	nO = m.Env.PyDict_SetItem(m, K, nM, nN)
	a = m.M
	if !(gF <= nO) {
		c = K
		d = 226
		e = y
		f = gF
		b = J
		g = x
		h = W
		goto a
	}
	gH = 0
	gI = m.G1
	nP = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[129])))
	nQ = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[145])))
	nR = m.Env.PyDict_SetItem(m, K, nP, nQ)
	a = m.M
	if !(gH <= nR) {
		c = K
		d = 226
		e = y
		f = gH
		b = J
		g = x
		h = W
		goto a
	}
	gJ = 0
	bu = m.G1
	nS = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[146])))
	nT = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[123])))
	nU = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[79])))
	nV = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[147])))
	ae = Fn3621(m, bu+687776, gJ, nS, nT, nU, nV)
	a = m.M
	if ae == 0 {
		c = K
		d = 226
		e = y
		f = gJ
		b = J
		g = x
		h = W
		goto a
	}
	nW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	nX = m.Env.PyList_Append(m, W, ae)
	a = m.M
	nY = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(ae)+64)) = cJ
	gK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < gK {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = gK + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(ae)+76)) = K
	bv = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bv {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bv + 1
	if bv == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bv
	if bv != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
t:
	nZ = *(*int32)(unsafe.Add(a, uint32(y)+4))
	n0 = m.G9
	n1 = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[140])))
	if nZ != n0 {
		goto bI
	}
	n2 = m.Env.PyDict_SetItem(m, y, gL, ae)
	a = m.M
	gM = n2
bJ:
	gN = 0
	if gN <= gM {
		goto bK
	}
	c = gN
	d = 226
	e = y
	f = ae
	b = J
	g = x
	h = W
	goto a
bI:
	n3 = m.Env.PyObject_SetItem(m, y, gL, ae)
	a = m.M
	gM = n3
	goto bJ
bK:
	gO = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gO {
		goto aq
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gP
	if gP != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aq:
	n4 = m.G1
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[141])))
	aA = Fn3622(m, J, n5, x, y)
	a = m.M
	if aA == 0 {
		gQ = 0
		c = gQ
		d = bt
		e = y
		f = gQ
		b = J
		g = x
		h = W
		goto a
	}
	n6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aA)
	a = m.M
	Fn3626(m, W, aA)
	a = m.M
	gR = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gR {
		goto ar
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gS
	if gS != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ar:
	gT = 0
	gU = m.G1
	n7 = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[79])))
	n8 = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[141])))
	n9 = m.Env.PyDict_SetItem(m, n7, n8, aA)
	a = m.M
	if !(gT <= n9) {
		c = gT
		d = bt
		e = y
		f = aA
		b = J
		g = x
		h = 0
		goto a
	}
	gV = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gV {
		goto as
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = gW
	if gW != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
as:
	gX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gX {
		goto at
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gY
	if gY != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
at:
	gZ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gZ {
		goto au
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = g0
	if g0 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
au:
	g1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < g1 {
		goto av
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = g2
	if g2 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
av:
	oa = m.G1
	ob = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[114])))
	bf = Fn3623(m, ob)
	a = m.M
	if bf == 0 {
		k = 1
		l = 330
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = bf
	P = m.Env.PyTuple_FromArray(m, i+48, int32(1))
	a = m.M
	if P == 0 {
		cK = 0
		bk = cK
		bl = 330
		bm = cK
		bn = bf
		bo = cK
		goto n
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < g3 {
		goto aw
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = g4
	if g4 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aw:
	g5 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < g5 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = g5 + 1
bL:
	cf = 330
	n = Fn3624(m, P)
	a = m.M
	if n == 0 {
		cL = 0
		at = cL
		au = cf
		av = cL
		aw = P
		ax = P
		ay = cL
		goto g
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < g6 {
		goto ax
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = g7
	if g7 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ax:
	g8 = 0
	q = Fn3625(m, n)
	a = m.M
	if q == 0 {
		j6 = g8
		j7 = cf
		j8 = n
		j9 = 0
		ka = P
		goto O
	}
	cM = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[107])))
	oc = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[123])))
	od = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[149])))
	j = Fn3620(m, q, n, g9, g9, oc, od)
	a = m.M
	if j == 0 {
		ha = 0
		c = g8
		d = cf
		e = n
		f = ha
		b = P
		g = q
		h = ha
		goto a
	}
	if n == P {
		goto bM
	}
	hb = 0
	oe = m.G1
	of = m.Env.PyDict_SetItemString(m, j, oe+76538, P)
	a = m.M
	if !(hb <= of) {
		c = hb
		d = cf
		e = n
		f = j
		b = P
		g = q
		h = 0
		goto a
	}
bM:
	hc = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hc {
		goto ay
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hd
	if hd != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ay:
	N = m.Env.PyDict_New(m)
	a = m.M
	if N != 0 {
		goto bN
	}
	bP = 343
	bQ = n
	bR = j
	bS = q
p:
	j0 = 0
	C = j0
	D = bP
	E = bQ
	F = bR
	G = bS
	H = j0
	goto c
bN:
	he = 0
	bg = 343
	hf = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[150])))
	oh = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[151])))
	oi = m.Env.PyDict_SetItem(m, N, og, oh)
	a = m.M
	if !(he <= oi) {
		c = he
		d = bg
		e = n
		f = j
		b = N
		g = q
		h = 0
		goto a
	}
	hg = 0
	hh = m.G1
	oj = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[152])))
	ok = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[153])))
	ol = m.Env.PyDict_SetItem(m, N, oj, ok)
	a = m.M
	if !(hg <= ol) {
		c = hg
		d = bg
		e = n
		f = j
		b = N
		g = q
		h = 0
		goto a
	}
	hi = 0
	hj = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[154])))
	on = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[155])))
	oo = m.Env.PyDict_SetItem(m, N, om, on)
	a = m.M
	if !(hi <= oo) {
		c = hi
		d = bg
		e = n
		f = j
		b = N
		g = q
		h = 0
		goto a
	}
	hk = 0
	hl = m.G1
	op = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[156])))
	oq = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[157])))
	or = m.Env.PyDict_SetItem(m, N, op, oq)
	a = m.M
	if !(hk <= or) {
		c = hk
		d = bg
		e = n
		f = j
		b = N
		g = q
		h = 0
		goto a
	}
	hm = 0
	bw = m.G1
	os = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[158])))
	ot = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[123])))
	ou = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[79])))
	ov = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[159])))
	X = Fn3621(m, bw+687792, hm, os, ot, ou, ov)
	a = m.M
	if X == 0 {
		c = hm
		d = bg
		e = n
		f = j
		b = N
		g = q
		h = 0
		goto a
	}
	ow = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	bx = 0
	ox = m.G1
	oy = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[160])))
	hn = m.Env.PyObject_CallObject(m, oy, bx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+56)) = hn
	if hn == bx {
		c = bx
		d = bg
		e = n
		f = j
		b = N
		g = q
		h = X
		goto a
	}
	ho = 353
	oz = m.G1
	oA = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[111])))
	by = Fn3623(m, oA)
	a = m.M
	if by == 0 {
		c = bx
		d = ho
		e = n
		f = j
		b = N
		g = q
		h = X
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = 0
	hp = Fn3627(m, by, i+52, -2147483648)
	a = m.M
	hq = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < hq {
		goto az
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = hr
	if hr != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
az:
	if hp == 0 {
		c = bx
		d = ho
		e = n
		f = j
		b = N
		g = q
		h = X
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(X)+76)) = N
	oB = *(*int32)(unsafe.Add(a, uint32(X)+56))
	*(*int32)(unsafe.Add(a, uint32(oB)+8)) = hp
	oC = m.G2
	*(*int32)(unsafe.Add(a, uint32(X)+72)) = oC + 1914
	bz = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bz {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bz + 1
	if bz == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bz
	if bz != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
u:
	oD = *(*int32)(unsafe.Add(a, uint32(j)+4))
	oE = m.G9
	oF = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[140])))
	if oD != oE {
		goto bO
	}
	oG = m.Env.PyDict_SetItem(m, j, hs, X)
	a = m.M
	ht = oG
bP:
	hu = 0
	if hu <= ht {
		goto bQ
	}
	C = hu
	D = 343
	E = n
	F = j
	G = q
	H = X
	goto c
bO:
	oH = m.Env.PyObject_SetItem(m, j, hs, X)
	a = m.M
	ht = oH
	goto bP
bQ:
	hv = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hv {
		goto aA
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hw
	if hw != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aA:
	cN = 401
	an = m.Env.PyDict_New(m)
	a = m.M
	if an == 0 {
		bP = cN
		bQ = n
		bR = j
		bS = q
		goto p
	}
	hx = 0
	hy = m.G1
	oI = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[161])))
	oJ = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[105])))
	oK = m.Env.PyDict_SetItem(m, an, oI, oJ)
	a = m.M
	if oK < hx {
		C = hx
		D = cN
		E = n
		F = j
		G = q
		H = an
		goto c
	}
	cO = 0
	bA = m.G1
	oL = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[162])))
	oM = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[123])))
	oN = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[79])))
	oO = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[163])))
	ao = Fn3621(m, bA+687808, cO, oL, oM, oN, oO)
	a = m.M
	if ao == cO {
		C = cO
		D = cN
		E = n
		F = j
		G = q
		H = an
		goto c
	}
	oP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+76)) = an
	bB = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bB {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bB + 1
	if bB == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bB
	if bB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
v:
	oQ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	oR = m.G9
	oS = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[164])))
	if oQ != oR {
		goto bR
	}
	oT = m.Env.PyDict_SetItem(m, j, hz, ao)
	a = m.M
	hA = oT
bS:
	hB = 0
	if hB <= hA {
		goto bT
	}
	c = hB
	d = 401
	e = n
	f = j
	b = ao
	g = q
	h = 0
	goto a
bR:
	oU = m.Env.PyObject_SetItem(m, j, hz, ao)
	a = m.M
	hA = oU
	goto bS
bT:
	hC = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < hC {
		goto aB
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = hD
	if hD != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aB:
	af = m.Env.PyDict_New(m)
	a = m.M
	if af == 0 {
		bP = 423
		bQ = n
		bR = j
		bS = q
		goto p
	}
	hE = 0
	cP = 423
	hF = m.G1
	oV = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[165])))
	oW = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[118])))
	oX = m.Env.PyDict_SetItem(m, af, oV, oW)
	a = m.M
	if !(hE <= oX) {
		c = hE
		d = cP
		e = n
		f = j
		b = af
		g = q
		h = 0
		goto a
	}
	cQ = 0
	hG = m.G1
	oY = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[161])))
	oZ = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[166])))
	o0 = m.Env.PyDict_SetItem(m, af, oY, oZ)
	a = m.M
	if !(cQ <= o0) {
		c = cQ
		d = cP
		e = n
		f = j
		b = af
		g = q
		h = 0
		goto a
	}
	bC = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[167])))
	o2 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[123])))
	o3 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[79])))
	o4 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[168])))
	ap = Fn3621(m, bC+687824, 8, o1, o2, o3, o4)
	a = m.M
	if ap == 0 {
		c = cQ
		d = cP
		e = n
		f = j
		b = af
		g = q
		h = 0
		goto a
	}
	o5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+76)) = af
	bD = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bD {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bD + 1
	if bD == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bD
	if bD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
w:
	o6 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	o7 = m.G9
	o8 = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[169])))
	if o6 != o7 {
		goto bU
	}
	o9 = m.Env.PyDict_SetItem(m, j, hH, ap)
	a = m.M
	hI = o9
bV:
	hJ = 0
	if hJ <= hI {
		goto bW
	}
	C = hJ
	D = 423
	E = n
	F = j
	G = q
	H = ap
	goto c
bU:
	pa = m.Env.PyObject_SetItem(m, j, hH, ap)
	a = m.M
	hI = pa
	goto bV
bW:
	hK = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hK {
		goto aC
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hL
	if hL != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aC:
	hM = 330
	pb = m.G1
	pc = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[107])))
	aX = Fn3622(m, q, pc, n, j)
	a = m.M
	if aX == 0 {
		bP = hM
		bQ = n
		bR = j
		bS = q
		goto p
	}
	pd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aX)
	a = m.M
	hN = 0
	hO = m.G1
	pe = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[79])))
	pf = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[107])))
	pg = m.Env.PyDict_SetItem(m, pe, pf, aX)
	a = m.M
	if pg < hN {
		C = hN
		D = hM
		E = n
		F = j
		G = q
		H = aX
		goto c
	}
	hP = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < hP {
		goto aD
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = hQ
	if hQ != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aD:
	hR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hR {
		goto aE
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = hS
	if hS != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aE:
	hT = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hT {
		goto aF
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hU
	if hU != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aF:
	hV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hV {
		goto aG
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = hW
	if hW != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aG:
	ph = m.G1
	pi = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[107])))
	bh = Fn3623(m, pi)
	a = m.M
	if bh == 0 {
		k = 1
		l = 433
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = bh
	hX = 433
	hY = 0
	Q = m.Env.PyTuple_FromArray(m, i+48, int32(1))
	a = m.M
	if Q != 0 {
		goto bX
	}
	cW = hX
	cX = bh
	cY = 0
	cZ = hY
aH:
	iQ = 0
	C = iQ
	D = cW
	E = cX
	F = iQ
	G = cY
	H = cZ
	goto c
bY:
	c0 = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[170])))
	qf = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[123])))
	qg = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[171])))
	p = Fn3620(m, u, s, iR, iR, qf, qg)
	a = m.M
	if p != 0 {
		goto bZ
	}
	C = 0
	D = cU
	E = R
	F = u
	G = iP
	H = s
	goto c
bX:
	hZ = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < hZ {
		goto aI
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = h0
	if h0 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
aI:
	h1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < h1 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = h1 + 1
b0:
	r = Fn3624(m, Q)
	a = m.M
	if r == 0 {
		cW = hX
		cX = Q
		cY = Q
		cZ = hY
		goto aH
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < h2 {
		goto aJ
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = h3
	if h3 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aJ:
	t = Fn3625(m, r)
	a = m.M
	if t == 0 {
		h4 = 0
		bk = h4
		bl = 433
		bm = r
		bn = Q
		bo = h4
		goto n
	}
	cg = 433
	cR = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[172])))
	pj = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[123])))
	pk = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[173])))
	o = Fn3620(m, t, r, h5, h5, pj, pk)
	a = m.M
	if o == 0 {
		bP = cg
		bQ = t
		bR = r
		bS = Q
		goto p
	}
	if r == Q {
		goto b1
	}
	h6 = 0
	pl = m.G1
	pm = m.Env.PyDict_SetItemString(m, o, pl+76538, Q)
	a = m.M
	if pm < h6 {
		C = h6
		D = cg
		E = t
		F = r
		G = Q
		H = o
		goto c
	}
b1:
	h7 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < h7 {
		goto aK
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = h8
	if h8 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aK:
	cS = 0
	A = m.Env.PyList_New(m, cS)
	a = m.M
	if A == 0 {
		C = cS
		D = cg
		E = t
		F = r
		G = 0
		H = o
		goto c
	}
	L = m.Env.PyDict_New(m)
	a = m.M
	if L == 0 {
		C = cS
		D = 442
		E = t
		F = r
		G = A
		H = o
		goto c
	}
	h9 = 0
	ia = m.G1
	pn = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[174])))
	po = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[175])))
	pp = m.Env.PyDict_SetItem(m, L, pn, po)
	a = m.M
	if !(h9 <= pp) {
		c = h9
		d = 442
		e = t
		f = r
		b = L
		g = A
		h = o
		goto a
	}
	ib = 0
	ic = m.G1
	pq = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[152])))
	pr = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[153])))
	ps = m.Env.PyDict_SetItem(m, L, pq, pr)
	a = m.M
	if !(ib <= ps) {
		c = ib
		d = 442
		e = t
		f = r
		b = L
		g = A
		h = o
		goto a
	}
	id = 0
	ie = m.G1
	pt = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[176])))
	pu = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[177])))
	pv = m.Env.PyDict_SetItem(m, L, pt, pu)
	a = m.M
	if !(id <= pv) {
		c = id
		d = 442
		e = t
		f = r
		b = L
		g = A
		h = o
		goto a
	}
	ig = 0
	ih = m.G1
	pw = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[154])))
	px = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[155])))
	py = m.Env.PyDict_SetItem(m, L, pw, px)
	a = m.M
	if !(ig <= py) {
		c = ig
		d = 442
		e = t
		f = r
		b = L
		g = A
		h = o
		goto a
	}
	ii = 0
	ij = m.G1
	pz = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[156])))
	pA = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[157])))
	pB = m.Env.PyDict_SetItem(m, L, pz, pA)
	a = m.M
	if !(ii <= pB) {
		c = ii
		d = 442
		e = t
		f = r
		b = L
		g = A
		h = o
		goto a
	}
	ik = 0
	il = m.G1
	pC = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[178])))
	pD = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[179])))
	pE = m.Env.PyDict_SetItem(m, L, pC, pD)
	a = m.M
	if !(ik <= pE) {
		c = ik
		d = 442
		e = t
		f = r
		b = L
		g = A
		h = o
		goto a
	}
	bE = m.G1
	pF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[180])))
	pG = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[123])))
	pH = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[79])))
	pI = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[181])))
	ag = Fn3621(m, bE+687840, 0, pF, pG, pH, pI)
	a = m.M
	if ag == 0 {
		c = 0
		d = 442
		e = t
		f = r
		b = L
		g = A
		h = o
		goto a
	}
	pJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	pK = m.Env.PyList_Append(m, A, ag)
	a = m.M
	pL = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(ag)+64)) = cT
	im = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < im {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = im + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(ag)+76)) = L
	bF = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bF {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bF + 1
	if bF == 1073741823 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bF
	if bF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
x:
	pM = *(*int32)(unsafe.Add(a, uint32(o)+4))
	pN = m.G9
	pO = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[140])))
	if pM != pN {
		goto b3
	}
	pP = m.Env.PyDict_SetItem(m, o, in, ag)
	a = m.M
	io = pP
b4:
	if 0 <= io {
		goto b5
	}
	C = ag
	D = 442
	E = t
	F = r
	G = A
	H = o
	goto c
b3:
	pQ = m.Env.PyObject_SetItem(m, o, in, ag)
	a = m.M
	io = pQ
	goto b4
b5:
	ip = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ip {
		goto aL
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = iq
	if iq != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aL:
	ah = m.Env.PyDict_New(m)
	a = m.M
	if ah == 0 {
		C = 0
		D = 536
		E = t
		F = r
		G = A
		H = o
		goto c
	}
	ir = m.G1
	pR = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[165])))
	pS = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[118])))
	pT = m.Env.PyDict_SetItem(m, ah, pR, pS)
	a = m.M
	if !(0 <= pT) {
		C = ah
		D = 536
		E = t
		F = r
		G = A
		H = o
		goto c
	}
	is = m.G1
	pU = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[161])))
	pV = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[166])))
	pW = m.Env.PyDict_SetItem(m, ah, pU, pV)
	a = m.M
	if !(0 <= pW) {
		C = ah
		D = 536
		E = t
		F = r
		G = A
		H = o
		goto c
	}
	bG = m.G1
	pX = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[183])))
	pY = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[123])))
	pZ = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[79])))
	p0 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[184])))
	aq = Fn3621(m, bG+687856, 8, pX, pY, pZ, p0)
	a = m.M
	if aq == 0 {
		C = ah
		D = 536
		E = t
		F = r
		G = A
		H = o
		goto c
	}
	p1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+76)) = ah
	bH = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bH {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bH + 1
	if bH == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bH
	if bH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
y:
	p2 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	p3 = m.G9
	p4 = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(p4)+uint32(_consts[169])))
	if p2 != p3 {
		goto b6
	}
	p5 = m.Env.PyDict_SetItem(m, o, it, aq)
	a = m.M
	iu = p5
b7:
	iv = 0
	if iv <= iu {
		goto b8
	}
	c = iv
	d = 536
	e = t
	f = r
	b = aq
	g = A
	h = o
	goto a
b6:
	p6 = m.Env.PyObject_SetItem(m, o, it, aq)
	a = m.M
	iu = p6
	goto b7
b8:
	iw = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < iw {
		goto aM
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ix
	if ix != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aM:
	p7 = m.G1
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)+uint32(_consts[172])))
	aB = Fn3622(m, t, p8, r, o)
	a = m.M
	if aB == 0 {
		C = 0
		D = cg
		E = t
		F = r
		G = A
		H = o
		goto c
	}
	p9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aB)
	a = m.M
	Fn3626(m, A, aB)
	a = m.M
	iy = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < iy {
		goto aN
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = iz
	if iz != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aN:
	iA = 0
	iB = m.G1
	qa = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[79])))
	qb = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[172])))
	qc = m.Env.PyDict_SetItem(m, qa, qb, aB)
	a = m.M
	if !(iA <= qc) {
		c = iA
		d = 433
		e = t
		f = r
		b = aB
		g = 0
		h = o
		goto a
	}
	iC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < iC {
		goto aO
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = iD
	if iD != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aO:
	iE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < iE {
		goto aP
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = iF
	if iF != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aP:
	iG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < iG {
		goto aQ
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = iH
	if iH != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aQ:
	iI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < iI {
		goto aR
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = iJ
	if iJ != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aR:
	qd = m.G1
	qe = *(*int32)(unsafe.Add(a, uint32(qd)+uint32(_consts[107])))
	bi = Fn3623(m, qe)
	a = m.M
	if bi == 0 {
		k = 1
		l = 547
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = bi
	R = m.Env.PyTuple_FromArray(m, i+48, int32(1))
	a = m.M
	if R == 0 {
		ci = 547
		cj = bi
		goto M
	}
	iK = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < iK {
		goto aS
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = iL
	if iL != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
aS:
	iM = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < iM {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = iM + 1
b9:
	cU = 547
	s = Fn3624(m, R)
	a = m.M
	if s == 0 {
		cV = 0
		C = cV
		D = cU
		E = R
		F = R
		G = cV
		H = cV
		goto c
	}
	iN = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < iN {
		goto aT
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = iO
	if iO != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aT:
	iP = 0
	u = Fn3625(m, s)
	a = m.M
	if u != 0 {
		goto bY
	}
	cW = cU
	cX = R
	cY = iP
	cZ = s
	goto aH
bZ:
	if s == R {
		goto ca
	}
	iS = 0
	qh = m.G1
	qi = m.Env.PyDict_SetItemString(m, p, qh+76538, R)
	a = m.M
	if qi < iS {
		jY = iS
		jZ = R
		goto aU
	}
ca:
	iT = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < iT {
		goto aV
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = iU
	if iU != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aV:
	c1 = 0
	z = m.Env.PyList_New(m, c1)
	a = m.M
	if z != 0 {
		goto cb
	}
	at = c1
	au = 547
	av = u
	aw = p
	ax = 0
	ay = s
	goto g
aU:
	c = jY
	d = 547
	e = jZ
	f = u
	b = p
	g = 0
	h = s
	goto a
cb:
	al = 553
	B = m.Env.PyDict_New(m)
	a = m.M
	if B == 0 {
		c = c1
		d = al
		e = z
		f = u
		b = p
		g = 0
		h = s
		goto a
	}
	iV = 0
	iW = m.G1
	qj = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[185])))
	qk = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[186])))
	ql = m.Env.PyDict_SetItem(m, B, qj, qk)
	a = m.M
	if ql < iV {
		c = iV
		d = al
		e = z
		f = u
		b = p
		g = B
		h = s
		goto a
	}
	iX = 0
	iY = m.G1
	qm = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[174])))
	qn = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[187])))
	qo = m.Env.PyDict_SetItem(m, B, qm, qn)
	a = m.M
	if qo < iX {
		c = iX
		d = al
		e = z
		f = u
		b = p
		g = B
		h = s
		goto a
	}
	iZ = 0
	i0 = m.G1
	qp = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[178])))
	qq = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[179])))
	qr = m.Env.PyDict_SetItem(m, B, qp, qq)
	a = m.M
	if qr < iZ {
		c = iZ
		d = al
		e = z
		f = u
		b = p
		g = B
		h = s
		goto a
	}
	i1 = 0
	i2 = m.G1
	qs = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[152])))
	qt = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[153])))
	qu = m.Env.PyDict_SetItem(m, B, qs, qt)
	a = m.M
	if qu < i1 {
		c = i1
		d = al
		e = z
		f = u
		b = p
		g = B
		h = s
		goto a
	}
	i3 = 0
	i4 = m.G1
	qv = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[176])))
	qw = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[188])))
	qx = m.Env.PyDict_SetItem(m, B, qv, qw)
	a = m.M
	if qx < i3 {
		c = i3
		d = al
		e = z
		f = u
		b = p
		g = B
		h = s
		goto a
	}
	i5 = 0
	i6 = m.G1
	qy = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[154])))
	qz = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[155])))
	qA = m.Env.PyDict_SetItem(m, B, qy, qz)
	a = m.M
	if qA < i5 {
		c = i5
		d = al
		e = z
		f = u
		b = p
		g = B
		h = s
		goto a
	}
	i7 = 0
	i8 = m.G1
	qB = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[156])))
	qC = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[157])))
	qD = m.Env.PyDict_SetItem(m, B, qB, qC)
	a = m.M
	if qD < i7 {
		c = i7
		d = al
		e = z
		f = u
		b = p
		g = B
		h = s
		goto a
	}
	c2 = 0
	bI = m.G1
	qE = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[189])))
	qF = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[123])))
	qG = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[79])))
	qH = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[190])))
	ai = Fn3621(m, bI+687872, c2, qE, qF, qG, qH)
	a = m.M
	if ai == c2 {
		c = c2
		d = al
		e = z
		f = u
		b = p
		g = B
		h = s
		goto a
	}
	qI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ai)
	a = m.M
	qJ = m.Env.PyList_Append(m, z, ai)
	a = m.M
	qK = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(qK)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(ai)+64)) = c3
	i9 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < i9 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = i9 + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(ai)+76)) = B
	bJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bJ {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bJ + 1
	if bJ == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bJ
	if bJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
z:
	qL = *(*int32)(unsafe.Add(a, uint32(p)+4))
	qM = m.G9
	qN = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(qN)+uint32(_consts[140])))
	if qL != qM {
		goto cd
	}
	qO = m.Env.PyDict_SetItem(m, p, ja, ai)
	a = m.M
	jb = qO
ce:
	jc = 0
	if jc <= jb {
		goto cf
	}
	c = ai
	d = al
	e = z
	f = u
	b = p
	g = jc
	h = s
	goto a
cd:
	qP = m.Env.PyObject_SetItem(m, p, ja, ai)
	a = m.M
	jb = qP
	goto ce
cf:
	jd = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < jd {
		goto aW
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = je
	if je != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aW:
	bK = 642
	aj = m.Env.PyDict_New(m)
	a = m.M
	if aj == 0 {
		jf = 0
		c = jf
		d = bK
		e = z
		f = u
		b = p
		g = jf
		h = s
		goto a
	}
	jg = 0
	jh = m.G1
	qQ = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[165])))
	qR = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[118])))
	qS = m.Env.PyDict_SetItem(m, aj, qQ, qR)
	a = m.M
	if qS < jg {
		c = aj
		d = bK
		e = z
		f = u
		b = p
		g = jg
		h = s
		goto a
	}
	c4 = 0
	ji = m.G1
	qT = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[161])))
	qU = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[166])))
	qV = m.Env.PyDict_SetItem(m, aj, qT, qU)
	a = m.M
	if qV < c4 {
		c = aj
		d = bK
		e = z
		f = u
		b = p
		g = c4
		h = s
		goto a
	}
	bL = m.G1
	qW = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[192])))
	qX = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[123])))
	qY = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[79])))
	qZ = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[193])))
	ar = Fn3621(m, bL+687888, 8, qW, qX, qY, qZ)
	a = m.M
	if ar == 0 {
		c = aj
		d = bK
		e = z
		f = u
		b = p
		g = c4
		h = s
		goto a
	}
	q0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+76)) = aj
	bM = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bM {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bM + 1
	if bM == 1073741823 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bM
	if bM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
A:
	q1 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q2 = m.G9
	q3 = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[169])))
	if q1 != q2 {
		goto cg
	}
	q4 = m.Env.PyDict_SetItem(m, p, jj, ar)
	a = m.M
	jk = q4
ch:
	jl = 0
	if jl <= jk {
		goto ci
	}
	c = jl
	d = bK
	e = z
	f = u
	b = p
	g = ar
	h = s
	goto a
cg:
	q5 = m.Env.PyObject_SetItem(m, p, jj, ar)
	a = m.M
	jk = q5
	goto ch
ci:
	jm = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < jm {
		goto aX
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = jn
	if jn != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aX:
	q6 = m.G1
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[170])))
	aC = Fn3622(m, u, q7, s, p)
	a = m.M
	if aC == 0 {
		jY = 0
		jZ = z
		goto aU
	}
	q8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aC)
	a = m.M
	Fn3626(m, z, aC)
	a = m.M
	jo = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < jo {
		goto aY
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = jp
	if jp != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aY:
	jq = 0
	jr = m.G1
	q9 = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[79])))
	ra = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[170])))
	rb = m.Env.PyDict_SetItem(m, q9, ra, aC)
	a = m.M
	if !(jq <= rb) {
		at = jq
		au = 547
		av = u
		aw = p
		ax = aC
		ay = s
		goto g
	}
	js = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < js {
		goto aZ
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = jt
	if jt != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aZ:
	ju = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ju {
		goto a0
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = jv
	if jv != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
a0:
	jw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < jw {
		goto a1
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = jx
	if jx != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
a1:
	jy = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < jy {
		goto a2
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = jz
	if jz != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
a2:
	jA = 0
	ch = m.G1
	rc = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[82])))
	jB = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[194])))
	rd = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[123])))
	re = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[195])))
	Z = Fn3620(m, jA, rc, jB, jB, rd, re)
	a = m.M
	if Z == 0 {
		k = 1
		l = 653
		goto b
	}
	c5 = 666
	as = m.Env.PyDict_New(m)
	a = m.M
	if as == 0 {
		aI = jA
		aJ = c5
		aK = 0
		aL = Z
		goto k
	}
	jC = 0
	jD = m.G1
	rf = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[176])))
	rg = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[196])))
	rh = m.Env.PyDict_SetItem(m, as, rf, rg)
	a = m.M
	if rh < jC {
		aI = jC
		aJ = c5
		aK = as
		aL = Z
		goto k
	}
	c6 = 0
	bN = m.G1
	ri = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[197])))
	rj = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[123])))
	rk = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[79])))
	rl = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[198])))
	am = Fn3621(m, bN+687904, c6, ri, rj, rk, rl)
	a = m.M
	if am == c6 {
		aI = c6
		aJ = c5
		aK = as
		aL = Z
		goto k
	}
	rm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	rn = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(rn)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(am)+64)) = c7
	jE = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < jE {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = jE + 1
cj:
	*(*int32)(unsafe.Add(a, uint32(am)+76)) = as
	bO = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bO {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bO + 1
	if bO == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bO
	if bO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
B:
	ro = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	rp = m.G9
	rq = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[140])))
	if ro != rp {
		goto ck
	}
	rr = m.Env.PyDict_SetItem(m, Z, jF, am)
	a = m.M
	jG = rr
cl:
	jH = 0
	if jH <= jG {
		goto cm
	}
	jI = 0
	at = jI
	au = 666
	av = jH
	aw = am
	ax = jI
	ay = Z
	goto g
ck:
	rs = m.Env.PyObject_SetItem(m, Z, jF, am)
	a = m.M
	jG = rs
	goto cl
cm:
	jJ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < jJ {
		goto a3
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = jK
	if jK != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
a3:
	jL = m.G1
	rt = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[82])))
	ru = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[194])))
	rv = m.G8
	aY = Fn3622(m, rv, ru, rt, Z)
	a = m.M
	if aY == 0 {
		jM = 0
		aI = jM
		aJ = 653
		aK = jM
		aL = Z
		goto k
	}
	rw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aY)
	a = m.M
	jN = 0
	jO = m.G1
	rx = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[79])))
	ry = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[194])))
	rz = m.Env.PyDict_SetItem(m, rx, ry, aY)
	a = m.M
	if !(jN <= rz) {
		jP = 0
		at = jP
		au = 653
		av = jN
		aw = aY
		ax = jP
		ay = Z
		goto g
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < jQ {
		goto a4
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = jR
	if jR != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
a4:
	jS = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < jS {
		goto a5
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = jT
	if jT != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
a5:
	bj = m.Env.PyDict_New(m)
	a = m.M
	if bj == 0 {
		goto e
	}
	jU = 0
	jV = m.G1
	rA = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[79])))
	rB = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[200])))
	rC = m.Env.PyDict_SetItem(m, rA, rB, bj)
	a = m.M
	if !(jU <= rC) {
		aI = jU
		aJ = 1
		aK = 0
		aL = bj
		goto k
	}
	jW = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < jW {
		goto h
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = jX
	if jX != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	goto h
ba:
	rK = m.Env.PyErr_Occurred(m)
	a = m.M
	if rK != 0 {
		goto h
	}
	rL = m.G1
	rM = m.G3
	rN = *(*int32)(unsafe.Add(a, uint32(rM)))
	m.Env.PyErr_SetString(m, rN, rL+85188)
	a = m.M
	goto h
bc:
	kz = 0
	goto bd
}
func Fn4700(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var pd, b, gf, dk, gg, pe, gh, gi, cb, pf, pg, gj, gk, gl, gm, gn int32
	var n, gp, ph, gq, pi, gr, pj, pk, aZ, d8, pl, gs, gt, gu, pm, dl int32
	var pn, gv, po, pp, as, d9, gw, gx, gy, gz, pq, pr, ps, pt, bN, gA int32
	var gB, pu, gC, pv, pw, az, gD, px, py, gE, pz, pA, pB, at, q, gF int32
	var gG, ea, gH, gI, gJ, gK, pC, pD, pE, pF, h, gL, gM, cc, pG, pH int32
	var pI, pJ, f, gN, j, gO, gP, a0, pK, eb, gQ, pL, pM, cd, gR, pN int32
	var pO, gS, pP, pQ, pR, C, aA, gT, pS, pT, gU, gV, gW, gX, gY, dm int32
	var a1, pU, gZ, bO, pV, ec, dn, do, dp, g0, k, dq, ce, g1, dr, a2 int32
	var c, a3, e, a4, D, a5, aB, a6, t, a7, r, a8, i, a9, A, ba int32
	var E, bb, pW, pX, g2, pY, ed, g3, ee, g4, g5, ef, eg, g6, g7, pZ int32
	var p0, p1, g8, g9, ha, hb, hc, p2, eh, p3, cf, hd, he, p4, p5, p6 int32
	var hf, aC, p7, hg, p8, hh, p9, qa, aD, hi, hj, qb, qc, cg, ch, hk int32
	var hl, ei, hm, hn, aT, bc, ds, dt, ho, bd, hp, hq, hr, hs, qd, ht int32
	var qe, hu, qf, qg, hv, hw, hx, hy, hz, qh, qi, hA, qj, qk, ql, aU int32
	var qm, hB, qn, hC, qo, qp, hD, hE, hF, hG, hH, hI, qq, qr, be, qs int32
	var hJ, qt, hK, qu, qv, hL, hM, hN, hO, qw, hP, qx, hQ, qy, qz, bf int32
	var hR, qA, qB, hS, hT, hU, ej, du, dv, dw, bg, d, dx, hV, hW, hX int32
	var hY, hZ, h0, qC, qD, bP, ek, h1, h2, h3, qE, qF, qG, qH, qI, qJ int32
	var qK, qL, h4, h5, qM, bQ, bh, o, h6, h7, h8, qN, qO, h9, qP, qQ int32
	var qR, bR, el, ia, qS, l, ib, ic, id, ie, ig, qT, em, qU, ci, ih int32
	var ii, qV, qW, qX, ij, aE, qY, ik, qZ, il, q0, q1, aF, im, in, q2 int32
	var io, q3, ip, q4, q5, aG, cj, iq, ir, q6, q7, q8, is, it, u, iu int32
	var iv, iw, ix, iy, q9, ra, iz, rb, rc, rd, g, p, bS, iA, iB, re int32
	var ck, rf, rg, en, rh, ri, rj, rk, iC, aH, rl, rm, rn, ro, rp, eo int32
	var iD, iE, iF, iG, rq, cl, rr, rs, ep, rt, ru, rv, rw, iH, aI, rx int32
	var ry, rz, rA, rB, eq, iI, iJ, iK, iL, rC, iM, rD, iN, rE, rF, ag int32
	var er, iO, rG, rH, iP, rI, rJ, rK, aJ, iQ, iR, iS, iT, rL, rM, rN int32
	var rO, F, iU, iV, iW, iX, iY, iZ, i0, rP, es, rQ, cm, i1, i2, rR int32
	var rS, rT, i3, v, i4, rU, et, rV, cn, i5, i6, rW, rX, rY, i7, J int32
	var i8, rZ, eu, r0, co, i9, ja, r1, r2, r3, jb, aK, r4, jc, r5, jd int32
	var r6, r7, G, bi, je, jf, jg, jh, r8, r9, w, ji, jj, sa, sb, sc int32
	var sd, jk, jl, jm, se, cp, sf, sg, ev, sh, si, sj, sk, jn, aL, sl int32
	var sm, sn, so, sp, ew, jo, jp, jq, jr, js, sq, sr, ss, st, jt, su int32
	var ex, sv, cq, ju, jv, sw, sx, sy, jw, s, jx, jy, sz, sA, jz, sB int32
	var sC, sD, bT, aV, dy, sE, sF, bj, jA, jB, jC, jD, jE, jF, jG, sG int32
	var ey, sH, cr, jH, jI, sI, sJ, sK, jJ, au, jK, jL, jM, jN, sL, sM int32
	var sN, sO, H, jO, jP, K, ez, jQ, sP, sQ, jR, sR, sS, sT, bk, jS int32
	var jT, sU, sV, sW, jU, jV, eA, sX, sY, sZ, s0, s1, s2, jW, jX, s3 int32
	var jY, s4, jZ, s5, s6, j0, s7, s8, s9, ta, j1, eB, j2, j3, j4, j5 int32
	var av, j6, j7, j8, j9, ka, tb, tc, td, te, bl, kb, kc, kd, ke, kf int32
	var kg, kh, ki, kj, kk, kl, km, kn, bm, ko, kp, aW, kq, cs, eC, I int32
	var tf, tg, dz, ct, kr, ks, kt, ku, th, kv, eD, ti, kw, kx, cu, bn int32
	var ky, cv, kz, eE, kA, kB, kC, kD, kE, kF, kG, kH, aw, eF, kI, kJ int32
	var kK, kL, tj, tk, tl, tm, bo, kM, kN, kO, kP, kQ, kR, kS, kT, kU int32
	var kV, eG, eH, kW, kX, kY, kZ, k0, cw, cx, cy, cz, cA, cB, cC, cD int32
	var eI, eJ, eK, eL, dA, eM, eN, k1, tn, eO, to, cE, k2, k3, tp, tq int32
	var tr, k4, x, k5, ts, eP, tt, cF, k6, k7, tu, tv, tw, k8, aM, k9 int32
	var tx, eQ, ty, cG, la, lb, tz, tA, tB, lc, aN, tC, ld, tD, le, tE int32
	var tF, ah, cH, lf, lg, lh, li, lj, tG, tH, lk, tI, tJ, tK, bU, eR int32
	var tL, tM, cI, ll, lm, ln, lo, eS, tN, tO, eT, eU, lp, lq, lr, ls int32
	var lt, cJ, bV, lu, lv, eV, lw, lx, ly, lz, lA, lB, lC, ax, lD, lE int32
	var lF, lG, tP, tQ, tR, tS, bp, lH, lI, lJ, lK, lL, lM, eW, eX, z int32
	var y, lN, tT, eY, tU, cK, lO, lP, tV, tW, tX, lQ, aO, tY, lR, tZ int32
	var lS, t0, t1, B, cL, dB, lT, lU, eZ, t2, lV, t3, t4, t5, t6, t7 int32
	var t8, t9, ua, ub, uc, ud, dC, e0, lW, lX, lY, lZ, l2, l3, l4, l5 int32
	var bq, ue, uf, aP, e1, l6, l7, l8, l9, ma, mb, mc, md, ug, e2, uh int32
	var cM, me, mf, ui, uj, uk, mg, aQ, ul, mh, um, mi, un, uo, aR, mj int32
	var mk, up, ml, uq, mm, ur, us, br, mn, mo, mp, ut, uu, e3, e4, mq int32
	var mr, ms, mt, bs, mu, bW, mv, uv, bt, mw, aS, mx, my, mz, mA, mB int32
	var mC, mD, mE, mF, mG, dD, mH, mI, mJ, mK, mL, mM, mN, mO, mP, mQ int32
	var mR, dE, mS, uw, ux, mT, mU, mV, mW, mX, mY, mZ, m0, m1, m2, m3 int32
	var m4, m5, e5, m6, m7, m8, m9, na, nb, nc, nd, ne, nf, ng, nh, e6 int32
	var e7, e8, e9, fa, fb, fc, ni, nj, nk, fd, bX, fe, ff, fg, dF, nl int32
	var nm, nn, no, np, nq, nr, ai, aj, ak, al, am, an, ao, ap, aq, ns int32
	var cN, nt, nu, nv, nw, nx, ny, nz, bY, nA, nB, nC, nD, nE, nF, nG int32
	var nH, nI, nJ, nK, nL, nM, nN, nO, nP, nQ, nR, nS, cO, fh, fi, fj int32
	var ar, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, nT int32
	var nU, nV, nW, nX, nY, nZ, n0, n1, n2, n3, n4, n5, n6, n7, n8, n9 int32
	var fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz int32
	var fA, oa, ob, oc, od, oe, of, og, oh, oi, oj, ok, ol, om, on, oo int32
	var op, oq, or, os, fB, fC, fD, cP, fE, fF, fG, fH, fI, fJ, fK, fL int32
	var fM, fN, fO, fP, fQ, fR, fS, fT, ot, ou, fU, fV, fW, fX, fY, fZ int32
	var f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, L, N int32
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ov, ow, bu, cQ, bv, cR, bw, cS, cT, cU, bx, by, bz, bA int32
	var cV, cW, cX, cY, cZ, c0, c1, c2, c3, ox, oy, oz, oA, oB, oC, oD int32
	var oE, oF, oG, oH, oI, oJ, oK, dU, dV, dW, dX, dY, dZ, d0, d1, d2 int32
	var d3, d4, d5, d6, d7, oL, oM, bZ, b0, b1, c4, b2, b3, b4, b5, b6 int32
	var b7, b8, b9, ca, oN, ge, c5, c6, c7, c8, c9, da, db, dc, dd, de int32
	var df, dg, dh, oO, oP, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var bM, oQ, oR, oS, oT, oU, oV, oW, oX, oY, oZ, o0, o1, o2, o3, o4 int32
	var o5, o6, o7, di, dj, o8, aX, ay, aY, o9, pa int32
	var uy, uz, pb, pc int64
	var uA float64
	_ = pf
	pd = m.G0
	b = pd - 32
	m.G0 = b
	gf = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[201])))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[202])))
	if gg < 1 {
		goto ag
	}
	pe = *(*int32)(unsafe.Add(a, uint32(dk)+16))
	if pe != 12 {
		goto ag
	}
	gh = m.G1
	gi = gg + -1
	*(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[202]))) = gi
	cb = *(*int32)(unsafe.Add(a, uint32(gh+850452+gi<<2)+2300))
	*(*int32)(unsafe.Add(a, uint32(cb)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(cb))) = 0
	pf = m.Env.PyObject_Init(m, cb, dk)
	a = m.M
	m.Env.PyObject_GC_Track(m, cb)
	a = m.M
	n = cb
cp:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = l1
	gp = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < gp {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = gp + 1
cq:
	ph = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[203])))
	pi = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(pi)+72))
	if gr == 0 {
		goto cr
	}
	pj = m.T0[gr].(func(*base.Module, int32, int32) int32)(m, l0, gq)
	a = m.M
	aZ = pj
cs:
	if aZ != 0 {
		goto ct
	}
	di = 314
	dj = n
h:
	o8 = m.G1
	Fn4470(m, o8+42117, di, o8+1187)
	a = m.M
	aX = b
	ay = dj
	aY = 0
d:
	o9 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < o9 {
		goto ah
	}
	pa = o9 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = pa
	if pa != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ah:
	m.G0 = aX + 32
	return aY
ag:
	pg = *(*int32)(unsafe.Add(a, uint32(dk)+152))
	gj = m.T0[pg].(func(*base.Module, int32, int32) int32)(m, dk, 0)
	a = m.M
	if gj != 0 {
		n = gj
		goto cp
	}
	gk = 312
	gl = m.G5
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	if 1073741823 < gm {
		di = gk
		dj = gl
		goto h
	}
	gn = m.G5
	*(*int32)(unsafe.Add(a, uint32(gn))) = gm + 1
	di = gk
	dj = gn
	goto h
cr:
	pk = m.Env.PyObject_GetAttr(m, l0, gq)
	a = m.M
	aZ = pk
	goto cs
ct:
	d8 = 0
	pl = *(*int32)(unsafe.Add(a, uint32(n)+8))
	gs = m.Env.PySequence_Contains(m, aZ, pl)
	a = m.M
	if d8 <= gs {
		goto cu
	}
	fh = aZ
	fi = d8
	fj = 314
ai:
	ar = 0
	dG = fh
	dH = fi
	dI = fj
	dJ = ar
	dK = ar
	dL = ar
	dM = ar
	dN = ar
	dO = ar
	dP = ar
	dQ = ar
	dR = ar
	dS = ar
	dT = ar
p:
	nT = 0
	nU = nT
	nV = dG
	nW = nT
	nX = dH
	nY = dI
	nZ = dJ
	n0 = dK
	n1 = dL
	n2 = dM
	n3 = dN
	n4 = dO
	n5 = dP
	n6 = dQ
	n7 = dR
	n8 = dS
	n9 = dT
cv:
	fk = nU
	fl = nV
	fm = nW
	fn = nX
	fo = nY
	fp = nZ
	fq = n0
	fr = n1
	fs = n2
	ft = n3
	fu = n4
	fv = n5
	fw = n6
	fx = n7
	fy = n8
	fz = n9
	fA = 0
aj:
	oa = fk
	ob = fl
	oc = fm
	od = fn
	oe = fo
	of = fp
	og = 0
	oh = fq
	oi = fr
	oj = fs
	ok = ft
	ol = fu
	om = fv
	on = fw
	oo = fx
	op = fy
	oq = fz
	or = fA
cw:
	os = 0
	fB = os
	fC = oa
	fD = os
	cP = ob
	fE = oc
	fF = od
	fG = oe
	fH = of
	fI = og
	fJ = oh
	fK = oi
	fL = oj
	fM = ok
	fN = ol
	fO = om
	fP = on
	fQ = oo
	fR = op
	fS = oq
	fT = or
ak:
	ot = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < ot {
		goto al
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = ou
	if ou != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
al:
	fU = fC
	fV = fD
	fW = fE
	fX = fF
	fY = fG
	fZ = fH
	f0 = fB
	f1 = fI
	f2 = fT
	f3 = fJ
	f4 = fK
	f5 = fS
	f6 = fR
	f7 = fQ
	f8 = fL
	f9 = fM
	ga = fP
	gb = fN
	gc = fO
cx:
	gd = 0
	if fZ == gd {
		bu = fU
		cQ = b
		bv = fV
		cR = gd
		bw = fW
		cS = n
		cT = fX
		cU = fY
		bx = f0
		by = f1
		bz = f2
		bA = f3
		cV = f4
		cW = f5
		cX = f6
		cY = f7
		cZ = f8
		c0 = f9
		c1 = ga
		c2 = gb
		c3 = gc
		goto q
	}
	L = fU
	N = fV
	O = gd
	P = fW
	Q = fX
	R = fY
	S = fZ
	T = f0
	U = f1
	V = f2
	W = f3
	X = f4
	Y = f5
	Z = f6
	aa = f7
	ab = f8
	ac = f9
	ad = ga
	ae = gb
	af = gc
c:
	ov = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ov {
		bu = L
		cQ = b
		bv = N
		cR = O
		bw = P
		cS = n
		cT = Q
		cU = R
		bx = T
		by = U
		bz = V
		bA = W
		cV = X
		cW = Y
		cX = Z
		cY = aa
		cZ = ab
		c0 = ac
		c1 = ad
		c2 = ae
		c3 = af
		goto q
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ow
	if ow != 0 {
		bu = L
		cQ = b
		bv = N
		cR = O
		bw = P
		cS = n
		cT = Q
		cU = R
		bx = T
		by = U
		bz = V
		bA = W
		cV = X
		cW = Y
		cX = Z
		cY = aa
		cZ = ab
		c0 = ac
		c1 = ad
		c2 = ae
		c3 = af
		goto q
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	bu = L
	cQ = b
	bv = N
	cR = O
	bw = P
	cS = n
	cT = Q
	cU = R
	bx = T
	by = U
	bz = V
	bA = W
	cV = X
	cW = Y
	cX = Z
	cY = aa
	cZ = ab
	c0 = ac
	c1 = ad
	c2 = ae
	c3 = af
q:
	if bA == 0 {
		goto r
	}
	ox = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ox {
		goto r
	}
	oy = ox + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = oy
	if oy != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
r:
	if bu == 0 {
		goto s
	}
	oz = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < oz {
		goto s
	}
	oA = oz + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = oA
	if oA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
s:
	if bw == 0 {
		goto t
	}
	oB = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < oB {
		goto t
	}
	oC = oB + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = oC
	if oC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
t:
	if bz == 0 {
		goto u
	}
	oD = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < oD {
		goto u
	}
	oE = oD + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = oE
	if oE != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
u:
	if by == 0 {
		goto v
	}
	oF = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < oF {
		goto v
	}
	oG = oF + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = oG
	if oG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
v:
	if bv == 0 {
		goto w
	}
	oH = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < oH {
		goto w
	}
	oI = oH + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = oI
	if oI != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
w:
	if bx == 0 {
		goto x
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < oJ {
		goto x
	}
	oK = oJ + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = oK
	if oK != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
x:
	if cR == 0 {
		bZ = cQ
		b0 = cS
		b1 = cT
		c4 = cU
		b2 = cV
		b3 = cW
		b4 = cX
		b5 = cY
		b6 = cZ
		b7 = c0
		b8 = c1
		b9 = c2
		ca = c3
		goto i
	}
	dU = cQ
	dV = cR
	dW = cS
	dX = cT
	dY = cU
	dZ = cV
	d0 = cW
	d1 = cX
	d2 = cY
	d3 = cZ
	d4 = c0
	d5 = c1
	d6 = c2
	d7 = c3
cy:
	oL = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < oL {
		bZ = dU
		b0 = dW
		b1 = dX
		c4 = dY
		b2 = dZ
		b3 = d0
		b4 = d1
		b5 = d2
		b6 = d3
		b7 = d4
		b8 = d5
		b9 = d6
		ca = d7
		goto i
	}
	oM = oL + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = oM
	if oM != 0 {
		bZ = dU
		b0 = dW
		b1 = dX
		c4 = dY
		b2 = dZ
		b3 = d0
		b4 = d1
		b5 = d2
		b6 = d3
		b7 = d4
		b8 = d5
		b9 = d6
		ca = d7
		goto i
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
	bZ = dU
	b0 = dW
	b1 = dX
	c4 = dY
	b2 = dZ
	b3 = d0
	b4 = d1
	b5 = d2
	b6 = d3
	b7 = d4
	b8 = d5
	b9 = d6
	ca = d7
i:
	oN = m.G1
	Fn4470(m, oN+42117, c4, oN+1187)
	a = m.M
	ge = 0
	if b1 == ge {
		bB = bZ
		bC = b0
		bD = ge
		bE = b2
		bF = b3
		bG = b4
		bH = b5
		bI = b6
		bJ = b7
		bK = b8
		bL = b9
		bM = ca
		goto y
	}
	c5 = bZ
	c6 = b0
	c7 = b1
	c8 = ge
	c9 = b2
	da = b3
	db = b4
	dc = b5
	dd = b6
	de = b7
	df = b8
	dg = b9
	dh = ca
am:
	oO = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < oO {
		bB = c5
		bC = c6
		bD = c8
		bE = c9
		bF = da
		bG = db
		bH = dc
		bI = dd
		bJ = de
		bK = df
		bL = dg
		bM = dh
		goto y
	}
	oP = oO + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = oP
	if oP != 0 {
		bB = c5
		bC = c6
		bD = c8
		bE = c9
		bF = da
		bG = db
		bH = dc
		bI = dd
		bJ = de
		bK = df
		bL = dg
		bM = dh
		goto y
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
	bB = c5
	bC = c6
	bD = c8
	bE = c9
	bF = da
	bG = db
	bH = dc
	bI = dd
	bJ = de
	bK = df
	bL = dg
	bM = dh
y:
	if bM == 0 {
		goto z
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < oQ {
		goto z
	}
	oR = oQ + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = oR
	if oR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
z:
	if bL == 0 {
		goto A
	}
	oS = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < oS {
		goto A
	}
	oT = oS + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = oT
	if oT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
A:
	if bK == 0 {
		goto B
	}
	oU = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < oU {
		goto B
	}
	oV = oU + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = oV
	if oV != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
B:
	if bJ == 0 {
		goto C
	}
	oW = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < oW {
		goto C
	}
	oX = oW + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = oX
	if oX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
C:
	if bI == 0 {
		goto D
	}
	oY = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < oY {
		goto D
	}
	oZ = oY + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = oZ
	if oZ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
D:
	if bH == 0 {
		goto E
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < o0 {
		goto E
	}
	o1 = o0 + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = o1
	if o1 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
E:
	if bG == 0 {
		goto F
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < o2 {
		goto F
	}
	o3 = o2 + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = o3
	if o3 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
F:
	if bF == 0 {
		goto G
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < o4 {
		goto G
	}
	o5 = o4 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = o5
	if o5 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
G:
	if bE == 0 {
		aX = bB
		ay = bC
		aY = bD
		goto d
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < o6 {
		aX = bB
		ay = bC
		aY = bD
		goto d
	}
	o7 = o6 + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = o7
	if o7 != 0 {
		aX = bB
		ay = bC
		aY = bD
		goto d
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	aX = bB
	ay = bC
	aY = bD
	goto d
cu:
	gt = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < gt {
		goto an
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gu
	if gu != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
an:
	pm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(pm)+72))
	if gs != 1 {
		goto cz
	}
	pn = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[203])))
	if dl == 0 {
		goto cA
	}
	po = m.T0[dl].(func(*base.Module, int32, int32) int32)(m, l0, gv)
	a = m.M
	as = po
cB:
	if as != 0 {
		goto cC
	}
	di = 315
	dj = n
	goto h
cz:
	pu = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[204])))
	if dl == 0 {
		goto cD
	}
	pv = m.T0[dl].(func(*base.Module, int32, int32) int32)(m, l0, gC)
	a = m.M
	az = pv
cE:
	if az != 0 {
		goto cF
	}
	di = 316
	dj = n
	goto h
cA:
	pp = m.Env.PyObject_GetAttr(m, l0, gv)
	a = m.M
	as = pp
	goto cB
cC:
	d9 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	gw = *(*int32)(unsafe.Add(a, uint32(as)+4))
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+52))
	gy = *(*int32)(unsafe.Add(a, uint32(gw)+56))
	if gy == 0 {
		goto ao
	}
	gz = *(*int32)(unsafe.Add(a, uint32(gy)+4))
	if gz == 0 {
		goto ao
	}
	pq = m.T0[gz].(func(*base.Module, int32, int32) int32)(m, as, d9)
	a = m.M
	bN = pq
ap:
	if bN != 0 {
		goto cG
	}
	fh = as
	fi = d8
	fj = 315
	goto ai
ao:
	if gx == 0 {
		goto cH
	}
	pr = *(*int32)(unsafe.Add(a, uint32(gx)+12))
	if pr != 0 {
		ps = Fn4683(m, as, d9)
		a = m.M
		bN = ps
		goto ap
	}
cH:
	pt = Fn4684(m, as, d9)
	a = m.M
	bN = pt
	goto ap
cG:
	gA = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gA {
		aX = b
		ay = n
		aY = bN
		goto d
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gB
	if gB != 0 {
		aX = b
		ay = n
		aY = bN
		goto d
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	aX = b
	ay = n
	aY = bN
	goto d
cD:
	pw = m.Env.PyObject_GetAttr(m, l0, gC)
	a = m.M
	az = pw
	goto cE
cF:
	gD = *(*int32)(unsafe.Add(a, uint32(az)+4))
	px = m.G9
	py = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[203])))
	if gD == px {
		goto cI
	}
	pz = m.G32
	if gD != pz {
		goto cJ
	}
cI:
	pA = Fn4655(m, az, gE)
	a = m.M
	at = pA
cK:
	if at != 0 {
		goto cL
	}
	q = 0
	L = q
	N = q
	O = q
	P = q
	Q = q
	R = 316
	S = az
	T = q
	U = q
	V = q
	W = q
	X = q
	Y = q
	Z = q
	aa = q
	ab = q
	ac = q
	ad = q
	ae = q
	af = q
	goto c
cJ:
	pB = m.Env.PyObject_GetItem(m, az, gE)
	a = m.M
	at = pB
	goto cK
cL:
	gF = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gF {
		goto aq
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = gG
	if gG != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aq:
	ea = *(*int32)(unsafe.Add(a, uint32(n)+8))
	gH = *(*int32)(unsafe.Add(a, uint32(at)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+52))
	gJ = *(*int32)(unsafe.Add(a, uint32(gH)+56))
	if gJ == 0 {
		goto ar
	}
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+4))
	if gK == 0 {
		goto ar
	}
	pC = m.T0[gK].(func(*base.Module, int32, int32) int32)(m, at, ea)
	a = m.M
	h = pC
as:
	if h != 0 {
		goto cM
	}
	fh = at
	fi = 0
	fj = 316
	goto ai
ar:
	if gI == 0 {
		goto cN
	}
	pD = *(*int32)(unsafe.Add(a, uint32(gI)+12))
	if pD != 0 {
		pE = Fn4683(m, at, ea)
		a = m.M
		h = pE
		goto as
	}
cN:
	pF = Fn4684(m, at, ea)
	a = m.M
	h = pF
	goto as
cM:
	gL = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gL {
		goto at
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gM
	if gM != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
at:
	cc = m.G1
	pG = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[205])))
	pH = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[206])))
	pI = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[207])))
	pJ = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[208])))
	f = Fn4464(m, cc+705840, 8, pG, n, pH, pI, pJ)
	a = m.M
	if f != 0 {
		goto cO
	}
	gO = 318
	gP = 0
cP:
	a0 = 0
	mW = gO
	mX = gP
	mY = a0
	mZ = a0
	m0 = a0
	m1 = a0
	m2 = a0
	m3 = a0
	m4 = a0
cQ:
	m5 = m.G1
	Fn4470(m, m5+42117, mW, m5+1187)
	a = m.M
	c5 = b
	c6 = n
	c7 = h
	c8 = 0
	c9 = mX
	da = mY
	db = mZ
	dc = m0
	dd = m1
	de = m2
	df = m3
	dg = m4
	dh = f
	goto am
au:
	cO = 0
	fU = nJ
	fV = cO
	fW = cO
	fX = h
	fY = 322
	fZ = nK
	f0 = cO
	f1 = cO
	f2 = cO
	f3 = nL
	f4 = nM
	f5 = nN
	f6 = nO
	f7 = nP
	f8 = nQ
	f9 = nR
	ga = nS
	gb = j
	gc = f
	goto cx
av:
	L = nA
	N = nB
	O = nC
	P = nD
	Q = h
	R = nE
	S = nF
	T = nG
	U = nH
	V = nI
	W = k
	X = e
	Y = i
	Z = r
	aa = t
	ab = A
	ac = d
	ad = c
	ae = j
	af = f
	goto c
aw:
	bY = 0
	nA = bY
	nB = el
	nC = bY
	nD = bY
	nE = 323
	nF = o
	nG = bY
	nH = bY
	nI = bY
	goto av
ax:
	L = 0
	N = nt
	O = nu
	P = nv
	Q = h
	R = nw
	S = o
	T = nx
	U = ny
	V = nz
	W = k
	X = e
	Y = i
	Z = r
	aa = t
	ab = l
	ac = d
	ad = c
	ae = j
	af = f
	goto c
ay:
	cN = 0
	nt = el
	nu = cN
	nv = cN
	nw = 324
	nx = cN
	ny = cN
	nz = cN
	goto ax
az:
	dG = ns
	dH = h
	dI = 324
	dJ = o
	dK = k
	dL = e
	dM = l
	dN = d
	dO = j
	dP = f
	dQ = c
	dR = t
	dS = r
	dT = i
	goto p
a:
	L = ai
	N = aj
	O = ak
	P = al
	Q = h
	R = am
	S = o
	T = an
	U = ao
	V = ap
	W = k
	X = aq
	Y = i
	Z = g
	aa = u
	ab = l
	ac = d
	ad = c
	ae = j
	af = f
	goto c
aA:
	ai = 0
	aj = nl
	ak = nm
	al = nn
	am = no
	an = np
	ao = nq
	ap = nr
	aq = e
	goto a
H:
	dF = 0
	nl = fe
	nm = dF
	nn = dF
	no = ff
	np = fg
	nq = dF
	nr = dF
	goto aA
f:
	fe = 0
	ff = bX
	fg = p
	goto H
aB:
	bX = 327
	goto f
aC:
	fd = 0
	nl = ni
	nm = fd
	nn = x
	no = nj
	np = nk
	nq = fd
	nr = fd
	goto aA
aD:
	ni = 0
	nj = 327
	nk = p
	goto aC
aE:
	nU = 0
	nV = aM
	nW = x
	nX = h
	nY = 327
	nZ = o
	n0 = k
	n1 = e
	n2 = l
	n3 = d
	n4 = j
	n5 = f
	n6 = c
	n7 = u
	n8 = g
	n9 = i
	goto cv
I:
	L = 0
	N = e6
	O = e7
	P = e8
	Q = h
	R = e9
	S = o
	T = fa
	U = fb
	V = fc
	W = k
	X = z
	Y = y
	Z = g
	aa = u
	ab = l
	ac = d
	ad = c
	ae = j
	af = f
	goto c
aF:
	e6 = nc
	e7 = nd
	e8 = 0
	e9 = ne
	fa = nf
	fb = ng
	fc = nh
	goto I
aG:
	nb = 0
	nc = m7
	nd = m8
	ne = m9
	nf = na
	ng = nb
	nh = nb
	goto aF
aH:
	m6 = 0
	m7 = m6
	m8 = m6
	m9 = 336
	na = p
	goto aG
aI:
	e5 = 0
	e6 = e5
	e7 = e5
	e8 = aP
	e9 = cL
	fa = p
	fb = e5
	fc = B
	goto I
cR:
	pK = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[209])))
	gQ = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < gQ {
		cd = eb
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(eb))) = gQ + 1
	pL = m.G1
	pM = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[209])))
	cd = pM
cS:
	gR = *(*int32)(unsafe.Add(a, uint32(h)+4))
	pN = m.G9
	pO = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[210])))
	if gR == pN {
		goto cT
	}
	pP = m.G32
	if gR != pP {
		goto cU
	}
cT:
	pQ = Fn4655(m, h, gS)
	a = m.M
	C = pQ
cV:
	if C != 0 {
		goto cW
	}
	aA = 0
	nJ = aA
	nK = cd
	nL = aA
	nM = aA
	nN = aA
	nO = aA
	nP = aA
	nQ = aA
	nR = aA
	nS = aA
	goto au
cO:
	gN = 0
	j = m.Env.PyList_New(m, gN)
	a = m.M
	if j != 0 {
		goto cR
	}
	gO = 321
	gP = gN
	goto cP
cU:
	pR = m.Env.PyObject_GetItem(m, h, gS)
	a = m.M
	C = pR
	goto cV
cW:
	gT = *(*int32)(unsafe.Add(a, uint32(C)+4))
	pS = m.G30
	if gT == pS {
		goto cX
	}
	pT = m.G31
	if gT != pT {
		goto cY
	}
cX:
	gU = *(*int32)(unsafe.Add(a, uint32(C)))
	if gU <= 1073741823 {
		goto cZ
	}
	k = C
	dq = 0
	ce = 0
J:
	g1 = 4
	dr = b + g1
	a2 = 0
	a3 = cd
	a4 = a2
	a5 = a2
	a6 = dq
	a7 = a2
	a8 = a2
	a9 = a2
	ba = a2
	bb = a2
	c = a3
	e = a4
	D = a5
	aB = a6
	t = a7
	r = a8
	i = a9
	A = ba
	E = bb
K:
	if ce != 0 {
		goto c0
	}
	pW = *(*int32)(unsafe.Add(a, uint32(k)+4))
	pX = m.G30
	g2 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if pW != pX {
		goto c1
	}
	if g2 <= aB {
		goto j
	}
	pY = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ed = *(*int32)(unsafe.Add(a, uint32(pY+aB<<2)))
	g3 = *(*int32)(unsafe.Add(a, uint32(ed)))
	if g3 < 1073741824 {
		g5 = g3
		ef = ed
		goto aJ
	}
	eg = ed
aK:
	d = eg
	dx = aB + 1
c2:
	if E == 0 {
		goto L
	}
	hV = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hV {
		goto L
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = hW
	if hW != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
L:
	hX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hX {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hX + 1
c3:
	if D == 0 {
		goto M
	}
	hY = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hY {
		goto M
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hZ
	if hZ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
M:
	h0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	qC = m.G34
	qD = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(qD)+uint32(_consts[211])))
	if h0 != qC {
		goto c4
	}
	ek = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ek&1 == 0 {
		goto c5
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < h1 {
		o = bP
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = h1 + 1
	o = bP
aL:
	h6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h6 {
		goto aM
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h7
	if h7 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aM:
	h8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	qN = m.G9
	qO = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(qO)+uint32(_consts[212])))
	if h8 == qN {
		goto c6
	}
	qP = m.G32
	if h8 != qP {
		goto c7
	}
c6:
	qQ = Fn4655(m, d, h9)
	a = m.M
	bR = qQ
c8:
	el = 0
	if bR == el {
		goto aw
	}
	ia = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = ia
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bR
	qS = m.G9
	l = Fn4463(m, qS, dr, -2147483647, ia)
	a = m.M
	ib = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < ib {
		goto aN
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = ic
	if ic != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
aN:
	if l == 0 {
		goto aw
	}
	if A == 0 {
		goto N
	}
	id = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < id {
		goto N
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ie
	if ie != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
N:
	ig = m.G1
	qT = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[207])))
	em = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[213])))
	qU = *(*int32)(unsafe.Add(a, uint32(em)+12))
	ci = m.Env.X_PyDict_GetItem_KnownHash(m, qT, em, qU)
	a = m.M
	if ci == 0 {
		goto c9
	}
	ih = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < ih {
		aE = ci
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = ih + 1
	aE = ci
aO:
	qY = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(qY)+uint32(_consts[214])))
	qZ = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	il = *(*int32)(unsafe.Add(a, uint32(qZ)+72))
	if il == 0 {
		goto da
	}
	q0 = m.T0[il].(func(*base.Module, int32, int32) int32)(m, aE, ik)
	a = m.M
	aF = q0
db:
	if aF == 0 {
		ns = aE
		goto az
	}
	im = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < im {
		goto aP
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = in
	if in != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aP:
	q2 = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(q2)+uint32(_consts[215])))
	q3 = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	ip = *(*int32)(unsafe.Add(a, uint32(q3)+72))
	if ip == 0 {
		goto dc
	}
	q4 = m.T0[ip].(func(*base.Module, int32, int32) int32)(m, aF, io)
	a = m.M
	aG = q4
dd:
	if aG != 0 {
		goto de
	}
	cj = 0
	nt = cj
	nu = cj
	nv = aF
	nw = 324
	nx = cj
	ny = cj
	nz = cj
	goto ax
aQ:
	if 1073741823 < ec {
		k = dn
		dq = do
		ce = dp
		goto J
	}
	g0 = ec + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = g0
	if g0 != 0 {
		k = dn
		dq = do
		ce = dp
		goto J
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	k = dn
	dq = do
	ce = dp
	goto J
cY:
	gX = 322
	gY = 0
	dm = m.Env.PyObject_GetIter(m, C)
	a = m.M
	if dm != 0 {
		goto df
	}
	a1 = 0
	dG = C
	dH = h
	dI = gX
	dJ = cd
	dK = a1
	dL = a1
	dM = a1
	dN = a1
	dO = j
	dP = f
	dQ = gY
	dR = a1
	dS = a1
	dT = a1
	goto p
cZ:
	gV = gU + 1
	*(*int32)(unsafe.Add(a, uint32(C))) = gV
	gW = 0
	ec = gV
	dn = C
	do = gW
	dp = gW
	goto aQ
df:
	pU = *(*int32)(unsafe.Add(a, uint32(dm)+4))
	gZ = *(*int32)(unsafe.Add(a, uint32(pU)+112))
	if gZ == 0 {
		bO = 0
		dG = C
		dH = h
		dI = gX
		dJ = cd
		dK = dm
		dL = bO
		dM = bO
		dN = bO
		dO = j
		dP = f
		dQ = gY
		dR = bO
		dS = bO
		dT = bO
		goto p
	}
	pV = *(*int32)(unsafe.Add(a, uint32(C)))
	ec = pV
	dn = dm
	do = -1
	dp = gZ
	goto aQ
j:
	g8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < g8 {
		goto aR
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = g9
	if g9 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aR:
	ha = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ha {
		goto aS
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hb
	if hb != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aS:
	hc = m.G1
	p2 = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[207])))
	eh = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[213])))
	p3 = *(*int32)(unsafe.Add(a, uint32(eh)+12))
	cf = m.Env.X_PyDict_GetItem_KnownHash(m, p2, eh, p3)
	a = m.M
	if cf == 0 {
		goto dg
	}
	hd = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < hd {
		aC = cf
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = hd + 1
	aC = cf
aT:
	p7 = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(p7)+uint32(_consts[216])))
	p8 = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	hh = *(*int32)(unsafe.Add(a, uint32(p8)+72))
	if hh == 0 {
		goto dh
	}
	p9 = m.T0[hh].(func(*base.Module, int32, int32) int32)(m, aC, hg)
	a = m.M
	aD = p9
di:
	if aD != 0 {
		goto dj
	}
	dU = b
	dV = aC
	dW = n
	dX = h
	dY = 338
	dZ = e
	d0 = i
	d1 = r
	d2 = t
	d3 = A
	d4 = E
	d5 = D
	d6 = j
	d7 = f
	goto cy
c0:
	g6 = m.T0[ce].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if g6 != 0 {
		d = g6
		dx = aB
		goto c2
	}
	g7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g7 == 0 {
		goto j
	}
	pZ = m.G25
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)))
	p1 = Fn4504(m, g7, p0)
	a = m.M
	if p1 != 0 {
		goto dk
	}
	nJ = 0
	nK = c
	nL = k
	nM = e
	nN = i
	nO = r
	nP = t
	nQ = A
	nR = E
	nS = D
	goto au
aJ:
	*(*int32)(unsafe.Add(a, uint32(ef))) = g5 + 1
	eg = ef
	goto aK
c1:
	if g2 <= aB {
		goto j
	}
	ee = *(*int32)(unsafe.Add(a, uint32(k+16+aB<<2)))
	g4 = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < g4 {
		eg = ee
		goto aK
	}
	g5 = g4
	ef = ee
	goto aJ
dk:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
O:
	bZ = b
	b0 = n
	b1 = h
	c4 = 338
	b2 = e
	b3 = i
	b4 = r
	b5 = t
	b6 = A
	b7 = E
	b8 = D
	b9 = j
	ca = f
	goto i
dg:
	he = m.Env.PyErr_Occurred(m)
	a = m.M
	if he == 0 {
		goto dl
	}
	p4 = m.G15
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)))
	p6 = m.Env.PyErr_GivenExceptionMatches(m, he, p5)
	a = m.M
	if p6 == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dl:
	hf = Fn4473(m, eh)
	a = m.M
	if hf == 0 {
		goto O
	}
	aC = hf
	goto aT
dh:
	qa = m.Env.PyObject_GetAttr(m, aC, hg)
	a = m.M
	aD = qa
	goto di
dj:
	hi = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < hi {
		goto aU
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = hj
	if hj != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aU:
	qb = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	qc = m.G21
	if qb == qc {
		goto dm
	}
	aT = 0
	bc = aD
	ds = -2147483647
	dt = dr
P:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = aT
	ho = 0
	bd = Fn4463(m, bc, dt, ds, ho)
	a = m.M
	if aT == ho {
		goto Q
	}
	hp = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < hp {
		goto Q
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = hq
	if hq != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
Q:
	hr = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < hr {
		goto aV
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = hs
	if hs != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aV:
	if bd == 0 {
		goto O
	}
	qd = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(qd)+uint32(_consts[217])))
	qe = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hu = *(*int32)(unsafe.Add(a, uint32(qe)+76))
	if hu == 0 {
		goto dn
	}
	qf = m.T0[hu].(func(*base.Module, int32, int32, int32) int32)(m, f, ht, bd)
	a = m.M
	hv = qf
do:
	hw = 0
	if hw <= hv {
		goto dp
	}
	du = hw
	dv = 338
	dw = bd
R:
	bg = 0
	L = bg
	N = du
	O = bg
	P = bg
	Q = h
	R = dv
	S = dw
	T = bg
	U = bg
	V = bg
	W = bg
	X = e
	Y = i
	Z = r
	aa = t
	ab = A
	ac = E
	ad = D
	ae = j
	af = f
	goto c
dm:
	cg = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	hk = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < hk {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = hk + 1
dq:
	hl = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < hl {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = hl + 1
dr:
	ei = 2
	hm = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < hm {
		aT = ch
		bc = cg
		ds = ei
		dt = b
		goto P
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = hn
	if hn != 0 {
		aT = ch
		bc = cg
		ds = ei
		dt = b
		goto P
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	aT = ch
	bc = cg
	ds = ei
	dt = b
	goto P
dn:
	qg = m.Env.PyObject_SetAttr(m, f, ht, bd)
	a = m.M
	hv = qg
	goto do
dp:
	hx = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < hx {
		goto aW
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = hy
	if hy != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aW:
	hz = *(*int32)(unsafe.Add(a, uint32(h)+4))
	qh = m.G9
	qi = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[218])))
	if hz == qh {
		goto ds
	}
	qj = m.G32
	if hz != qj {
		goto dt
	}
ds:
	qk = Fn4655(m, h, hA)
	a = m.M
	aU = qk
du:
	if aU != 0 {
		goto dv
	}
	ej = 339
aX:
	mW = ej
	mX = e
	mY = i
	mZ = r
	m0 = t
	m1 = A
	m2 = E
	m3 = D
	m4 = j
	goto cQ
dt:
	ql = m.Env.PyObject_GetItem(m, h, hA)
	a = m.M
	aU = ql
	goto du
dv:
	qm = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(qm)+uint32(_consts[219])))
	qn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hC = *(*int32)(unsafe.Add(a, uint32(qn)+76))
	if hC == 0 {
		goto dw
	}
	qo = m.T0[hC].(func(*base.Module, int32, int32, int32) int32)(m, f, hB, aU)
	a = m.M
	hD = qo
dx:
	hE = 0
	if hE <= hD {
		goto dy
	}
	du = hE
	dv = 339
	dw = aU
	goto R
dw:
	qp = m.Env.PyObject_SetAttr(m, f, hB, aU)
	a = m.M
	hD = qp
	goto dx
dy:
	hF = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < hF {
		goto aY
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = hG
	if hG != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aY:
	hH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < hH {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = hH + 1
dz:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	hI = m.G1
	qq = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = qq
	qr = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[221])))
	be = m.Env.PyObject_VectorcallMethod(m, qr, b, int32(-2147483646), int32(0))
	a = m.M
	Fn4440(m, h)
	a = m.M
	if be == 0 {
		ej = 340
		goto aX
	}
	qs = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(qs)+uint32(_consts[222])))
	qt = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hK = *(*int32)(unsafe.Add(a, uint32(qt)+76))
	if hK == 0 {
		goto dA
	}
	qu = m.T0[hK].(func(*base.Module, int32, int32, int32) int32)(m, f, hJ, be)
	a = m.M
	hL = qu
dB:
	hM = 0
	if hM <= hL {
		goto dC
	}
	du = hM
	dv = 340
	dw = be
	goto R
dA:
	qv = m.Env.PyObject_SetAttr(m, f, hJ, be)
	a = m.M
	hL = qv
	goto dB
dC:
	hN = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < hN {
		goto aZ
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = hO
	if hO != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aZ:
	qw = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(qw)+uint32(_consts[203])))
	qx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hQ = *(*int32)(unsafe.Add(a, uint32(qx)+72))
	if hQ == 0 {
		goto dD
	}
	qy = m.T0[hQ].(func(*base.Module, int32, int32) int32)(m, l0, hP)
	a = m.M
	bf = qy
dE:
	if bf != 0 {
		goto dF
	}
	ej = 341
	goto aX
dD:
	qz = m.Env.PyObject_GetAttr(m, l0, hP)
	a = m.M
	bf = qz
	goto dE
dF:
	hR = 0
	qA = *(*int32)(unsafe.Add(a, uint32(n)+8))
	qB = m.Env.PyObject_SetItem(m, bf, qA, f)
	a = m.M
	if !(hR <= qB) {
		du = hR
		dv = 341
		dw = bf
		goto R
	}
	hS = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < hS {
		goto a0
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = hT
	if hT != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
a0:
	hU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hU {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = hU + 1
dG:
	c5 = b
	c6 = n
	c7 = h
	c8 = f
	c9 = e
	da = i
	db = r
	dc = t
	dd = A
	de = E
	df = D
	dg = j
	dh = f
	goto am
g:
	if bQ != 0 {
		o = bQ
		goto aL
	}
	bh = 0
	nA = bh
	nB = bh
	nC = bh
	nD = bh
	nE = 322
	nF = c
	nG = bh
	nH = bh
	nI = bh
	goto av
dH:
	h4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h2 != 0 {
		goto dI
	}
	h5 = h4
dJ:
	qM = m.Env.PyLong_FromLong(m, h5+1)
	a = m.M
	bQ = qM
	goto g
c4:
	qJ = m.G33
	if h0 != qJ {
		goto dK
	}
	uA = *(*float64)(unsafe.Add(a, uint32(c)+8))
	qK = m.Env.PyFloat_FromDouble(m, base.F64_add(uA, float64(1)))
	a = m.M
	bQ = qK
	goto g
c5:
	h2 = ek & 2
	h3 = int32(uint32(ek) >> 3)
	if h3 == 1 {
		goto dH
	}
	if h3 != 2 {
		goto dL
	}
	uy = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	uz = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	pb = uy<<30 | uz
	if h2 != 0 {
		goto dM
	}
	pc = pb
dN:
	qE = m.Env.PyLong_FromLongLong(m, pc+1)
	a = m.M
	bQ = qE
	goto g
dL:
	qF = m.G34
	qG = *(*int32)(unsafe.Add(a, uint32(qF)+48))
	qH = *(*int32)(unsafe.Add(a, uint32(qG)))
	qI = m.T0[qH].(func(*base.Module, int32, int32) int32)(m, c, bP)
	a = m.M
	bQ = qI
	goto g
dM:
	pc = 0 - pb
	goto dN
dK:
	qL = m.Env.PyNumber_Add(m, c, bP)
	a = m.M
	bQ = qL
	goto g
dI:
	h5 = 0 - h4
	goto dJ
c7:
	qR = m.Env.PyObject_GetItem(m, d, h9)
	a = m.M
	bR = qR
	goto c8
c9:
	ii = m.Env.PyErr_Occurred(m)
	a = m.M
	if ii == 0 {
		goto dO
	}
	qV = m.G15
	qW = *(*int32)(unsafe.Add(a, uint32(qV)))
	qX = m.Env.PyErr_GivenExceptionMatches(m, ii, qW)
	a = m.M
	if qX == 0 {
		goto ay
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dO:
	ij = Fn4473(m, em)
	a = m.M
	if ij == 0 {
		goto ay
	}
	aE = ij
	goto aO
da:
	q1 = m.Env.PyObject_GetAttr(m, aE, ik)
	a = m.M
	aF = q1
	goto db
dc:
	q5 = m.Env.PyObject_GetAttr(m, aF, io)
	a = m.M
	aG = q5
	goto dd
de:
	iq = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < iq {
		goto a1
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ir
	if ir != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
a1:
	q6 = m.G1
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[223])))
	q8 = m.Env.PyDict_Pop(m, l, q7, b)
	a = m.M
	if q8 != 0 {
		goto dP
	}
	is = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < is {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = is + 1
dQ:
	u = aG
dR:
	iu = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < iu {
		goto a2
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = iv
	if iv != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
a2:
	if t == 0 {
		goto S
	}
	iw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < iw {
		goto S
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ix
	if ix != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
S:
	iy = *(*int32)(unsafe.Add(a, uint32(d)+4))
	q9 = m.G9
	ra = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(ra)+uint32(_consts[224])))
	if iy == q9 {
		goto dS
	}
	rb = m.G32
	if iy != rb {
		goto dT
	}
dS:
	rc = Fn4655(m, d, iz)
	a = m.M
	g = rc
dU:
	p = 0
	if g != 0 {
		goto dV
	}
	bS = 0
	L = bS
	N = bS
	O = bS
	P = bS
	Q = h
	R = 325
	S = o
	T = p
	U = bS
	V = bS
	W = k
	X = e
	Y = i
	Z = r
	aa = u
	ab = l
	ac = d
	ad = c
	ae = j
	af = f
	goto c
dP:
	it = *(*int32)(unsafe.Add(a, uint32(b)))
	if it == 0 {
		ns = aG
		goto az
	}
	u = it
	goto dR
dT:
	rd = m.Env.PyObject_GetItem(m, d, iz)
	a = m.M
	g = rd
	goto dU
dV:
	if r == 0 {
		goto T
	}
	iA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < iA {
		goto T
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = iB
	if iB != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
T:
	re = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[225])))
	rf = m.G5
	if ck != rf {
		goto dW
	}
	rg = m.G5
	if g != rg {
		goto k
	}
U:
	k1 = m.G1
	tn = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[207])))
	eO = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[226])))
	to = *(*int32)(unsafe.Add(a, uint32(eO)+12))
	cE = m.Env.X_PyDict_GetItem_KnownHash(m, tn, eO, to)
	a = m.M
	if cE == 0 {
		goto dX
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < k2 {
		x = cE
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = k2 + 1
	x = cE
a3:
	k5 = m.G1
	ts = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[207])))
	eP = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[227])))
	tt = *(*int32)(unsafe.Add(a, uint32(eP)+12))
	cF = m.Env.X_PyDict_GetItem_KnownHash(m, ts, eP, tt)
	a = m.M
	if cF == 0 {
		goto dY
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < k6 {
		aM = cF
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = k6 + 1
	aM = cF
a4:
	k9 = m.G1
	tx = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[207])))
	eQ = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[228])))
	ty = *(*int32)(unsafe.Add(a, uint32(eQ)+12))
	cG = m.Env.X_PyDict_GetItem_KnownHash(m, tx, eQ, ty)
	a = m.M
	if cG == 0 {
		goto dZ
	}
	la = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < la {
		aN = cG
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = la + 1
	aN = cG
a5:
	tC = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(tC)+uint32(_consts[229])))
	tD = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	le = *(*int32)(unsafe.Add(a, uint32(tD)+72))
	if le == 0 {
		goto d0
	}
	tE = m.T0[le].(func(*base.Module, int32, int32) int32)(m, aN, ld)
	a = m.M
	ah = tE
d1:
	cH = 327
	if ah != 0 {
		goto d2
	}
	lf = 0
	oa = lf
	ob = aM
	oc = x
	od = h
	oe = cH
	of = o
	og = aN
	oh = k
	oi = e
	oj = l
	ok = d
	ol = j
	om = f
	on = c
	oo = u
	op = g
	oq = i
	or = lf
	goto cw
d3:
	mb = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < mb {
		goto a6
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = mc
	if mc != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
a6:
	md = m.G1
	ug = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[207])))
	e2 = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[213])))
	uh = *(*int32)(unsafe.Add(a, uint32(e2)+12))
	cM = m.Env.X_PyDict_GetItem_KnownHash(m, ug, e2, uh)
	a = m.M
	if cM == 0 {
		goto d4
	}
	me = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < me {
		aQ = cM
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = me + 1
	aQ = cM
a7:
	ul = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[214])))
	um = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	mi = *(*int32)(unsafe.Add(a, uint32(um)+72))
	if mi == 0 {
		goto d5
	}
	un = m.T0[mi].(func(*base.Module, int32, int32) int32)(m, aQ, mh)
	a = m.M
	aR = un
d6:
	if aR != 0 {
		goto d7
	}
	mL = aQ
	mM = 0
	mN = aP
	mO = p
	mP = B
d8:
	mQ = 0
	L = mL
	N = mM
	O = mQ
	P = mN
	Q = h
	R = cL
	S = o
	T = mO
	U = mQ
	V = mP
	W = k
	X = z
	Y = y
	Z = g
	aa = u
	ab = l
	ac = d
	ad = c
	ae = j
	af = f
	goto c
a8:
	L = l6
	N = l7
	O = l8
	P = 0
	Q = h
	R = cL
	S = o
	T = p
	U = l9
	V = ma
	W = k
	X = z
	Y = y
	Z = g
	aa = u
	ab = l
	ac = d
	ad = c
	ae = j
	af = f
	goto c
V:
	ue = m.G1
	uf = *(*int32)(unsafe.Add(a, uint32(ue)+uint32(_consts[230])))
	aP = m.Env.PyUnicode_Concat(m, uf, bq)
	a = m.M
	if aP != 0 {
		goto d3
	}
	e1 = 0
	l6 = bq
	l7 = e1
	l8 = e1
	l9 = e1
	ma = B
	goto a8
a9:
	fB = 0
	fC = lW
	fD = lX
	cP = lY
	fE = lZ
	fF = h
	fG = l2
	fH = o
	fI = l3
	fJ = k
	fK = l4
	fL = l
	fM = d
	fN = j
	fO = f
	fP = c
	fQ = u
	fR = g
	fS = i
	fT = l5
	goto ak
b:
	lN = m.G1
	tT = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[207])))
	eY = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[213])))
	tU = *(*int32)(unsafe.Add(a, uint32(eY)+12))
	cK = m.Env.X_PyDict_GetItem_KnownHash(m, tT, eY, tU)
	a = m.M
	if cK == 0 {
		goto d9
	}
	lO = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < lO {
		aO = cK
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = lO + 1
	aO = cK
ba:
	tY = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(tY)+uint32(_consts[214])))
	tZ = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	lS = *(*int32)(unsafe.Add(a, uint32(tZ)+72))
	if lS == 0 {
		goto ea
	}
	t0 = m.T0[lS].(func(*base.Module, int32, int32) int32)(m, aO, lR)
	a = m.M
	B = t0
eb:
	cL = 336
	if B != 0 {
		goto ec
	}
	dB = 0
	l6 = aO
	l7 = dB
	l8 = dB
	l9 = dB
	ma = dB
	goto a8
W:
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	z = eW
	y = eX
	goto b
X:
	fe = eM
	ff = eN
	fg = 0
	goto H
bb:
	if iG != 0 {
		goto U
	}
	rq = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[231])))
	rr = m.G5
	if cl != rr {
		goto ed
	}
	rs = m.G5
	if g != rs {
		goto l
	}
Y:
	rC = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(rC)+uint32(_consts[232])))
	rD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iN = *(*int32)(unsafe.Add(a, uint32(rD)+72))
	if iN == 0 {
		goto ee
	}
	rE = m.T0[iN].(func(*base.Module, int32, int32) int32)(m, l0, iM)
	a = m.M
	ag = rE
ef:
	er = 329
	if ag == 0 {
		bX = er
		goto f
	}
	iO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	rG = m.G9
	rH = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(rH)+uint32(_consts[233])))
	if iO == rG {
		goto eg
	}
	rI = m.G32
	if iO != rI {
		goto eh
	}
eg:
	rJ = Fn4655(m, d, iP)
	a = m.M
	aJ = rJ
ei:
	if aJ == 0 {
		jE = ag
		jF = er
		goto bc
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)+52))
	iS = *(*int32)(unsafe.Add(a, uint32(iQ)+56))
	if iS == 0 {
		goto bd
	}
	iT = *(*int32)(unsafe.Add(a, uint32(iS)+4))
	if iT == 0 {
		goto bd
	}
	rL = m.T0[iT].(func(*base.Module, int32, int32) int32)(m, ag, aJ)
	a = m.M
	F = rL
be:
	if F == 0 {
		eI = ag
		eJ = aJ
		eK = er
		eL = p
		goto Z
	}
	iU = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < iU {
		goto bf
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = iV
	if iV != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bf:
	iW = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < iW {
		goto bg
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = iX
	if iX != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bg:
	if e == 0 {
		goto aa
	}
	iY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < iY {
		goto aa
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = iZ
	if iZ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aa:
	i0 = m.G1
	rP = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[207])))
	es = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[226])))
	rQ = *(*int32)(unsafe.Add(a, uint32(es)+12))
	cm = m.Env.X_PyDict_GetItem_KnownHash(m, rP, es, rQ)
	a = m.M
	if cm == 0 {
		goto ej
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < i1 {
		v = cm
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = i1 + 1
	v = cm
bh:
	i4 = m.G1
	rU = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[207])))
	et = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[227])))
	rV = *(*int32)(unsafe.Add(a, uint32(et)+12))
	cn = m.Env.X_PyDict_GetItem_KnownHash(m, rU, et, rV)
	a = m.M
	if cn == 0 {
		goto ek
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < i5 {
		J = cn
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = i5 + 1
	J = cn
bi:
	i8 = m.G1
	rZ = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[207])))
	eu = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[228])))
	r0 = *(*int32)(unsafe.Add(a, uint32(eu)+12))
	co = m.Env.X_PyDict_GetItem_KnownHash(m, rZ, eu, r0)
	a = m.M
	if co == 0 {
		goto el
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < i9 {
		aK = co
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = i9 + 1
	aK = co
bj:
	r4 = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(r4)+uint32(_consts[234])))
	r5 = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	jd = *(*int32)(unsafe.Add(a, uint32(r5)+72))
	if jd == 0 {
		goto em
	}
	r6 = m.T0[jd].(func(*base.Module, int32, int32) int32)(m, aK, jc)
	a = m.M
	G = r6
en:
	bi = 330
	if G != 0 {
		goto eo
	}
	kX = J
	kY = 0
	kZ = bi
	k0 = aK
ep:
	cx = kX
	cy = kY
	cz = v
	cA = kZ
	cB = p
	cC = k0
	cD = 0
m:
	ai = 0
	aj = cx
	ak = cy
	al = cz
	am = cA
	an = cB
	ao = cC
	ap = cD
	aq = F
	goto a
k:
	iC = 326
	aH = m.Env.PyObject_RichCompare(m, g, ck, int32(2))
	a = m.M
	if aH == 0 {
		bX = iC
		goto f
	}
	rl = m.G12
	if aH == rl {
		goto bk
	}
	rm = m.G11
	if aH == rm {
		goto bk
	}
	rn = m.G5
	if aH != rn {
		goto eq
	}
bk:
	ro = m.G12
	eo = base.B2i32(aH == ro)
er:
	iD = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < iD {
		goto bl
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = iE
	if iE != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bl:
	iF = 0
	if eo < iF {
		eM = iF
		eN = iC
		goto X
	}
	iG = eo
	goto bb
dW:
	en = *(*int32)(unsafe.Add(a, uint32(g)+4))
	rh = m.G33
	if en == rh {
		goto k
	}
	ri = m.G34
	if en != ri {
		goto es
	}
	if g == ck {
		goto U
	}
	goto k
es:
	rj = m.G20
	if en != rj {
		goto k
	}
	if g == ck {
		goto U
	}
	rk = m.Env.PyUnicode_Equal(m, g, ck)
	a = m.M
	iG = base.B2i32(rk != 0)
	goto bb
eq:
	rp = m.Env.PyObject_IsTrue(m, aH)
	a = m.M
	eo = rp
	goto er
Z:
	dA = 0
	ai = eI
	aj = eJ
	ak = dA
	al = dA
	am = eK
	an = eL
	ao = dA
	ap = dA
	aq = e
	goto a
bm:
	cw = 0
	cx = cw
	cy = cw
	cz = cw
	cA = 330
	cB = p
	cC = cw
	cD = cw
	goto m
ab:
	kW = 0
	kX = eG
	kY = kW
	kZ = eH
	k0 = kW
	goto ep
bn:
	eG = 0
	eH = 330
	goto ab
bo:
	eG = J
	eH = 330
	goto ab
bp:
	kV = 0
	cx = kT
	cy = kV
	cz = v
	cA = bi
	cB = p
	cC = kV
	cD = kU
	goto m
bq:
	bm = *(*int32)(unsafe.Add(a, uint32(w)))
	if kn != 0 {
		goto et
	}
	if 1073741823 < bm {
		goto br
	}
	ko = bm + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ko
	if ko != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
br:
	kp = 0
	aW = m.Env.PyList_New(m, kp)
	a = m.M
	if aW != 0 {
		goto eu
	}
	kq = 0
	cx = J
	cy = kp
	cz = v
	cA = bi
	cB = kq
	cC = kq
	cD = G
	goto m
bs:
	bX = 334
	goto f
ev:
	jG = m.G1
	sG = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[207])))
	ey = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[235])))
	sH = *(*int32)(unsafe.Add(a, uint32(ey)+12))
	cr = m.Env.X_PyDict_GetItem_KnownHash(m, sG, ey, sH)
	a = m.M
	if cr == 0 {
		goto ew
	}
	jH = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < jH {
		au = cr
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = jH + 1
	au = cr
bt:
	jK = *(*int32)(unsafe.Add(a, uint32(au)+4))
	jL = *(*int32)(unsafe.Add(a, uint32(jK)+52))
	jM = *(*int32)(unsafe.Add(a, uint32(jK)+56))
	if jM == 0 {
		goto bu
	}
	jN = *(*int32)(unsafe.Add(a, uint32(jM)+4))
	if jN == 0 {
		goto bu
	}
	sL = m.T0[jN].(func(*base.Module, int32, int32) int32)(m, au, g)
	a = m.M
	H = sL
bv:
	if H == 0 {
		ki = au
		goto bw
	}
	jO = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < jO {
		goto bx
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = jP
	if jP != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bx:
	K = m.Env.PyDict_New(m)
	a = m.M
	if K != 0 {
		goto ex
	}
	ez = 0
	ai = s
	aj = ez
	ak = ez
	al = H
	am = aV
	an = p
	ao = ez
	ap = bj
	aq = e
	goto a
bc:
	eI = jE
	eJ = 0
	eK = jF
	eL = p
	goto Z
ey:
	se = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(se)+uint32(_consts[236])))
	sf = m.G5
	if cp != sf {
		goto ez
	}
	sg = m.G5
	if g != sg {
		goto n
	}
ac:
	js = 0
	sq = m.G1
	sr = *(*int32)(unsafe.Add(a, uint32(sq)+uint32(_consts[237])))
	ss = m.G11
	st = m.Env.PyDict_SetItem(m, l, sr, ss)
	a = m.M
	if js <= st {
		goto by
	}
	fe = js
	ff = 333
	fg = 0
	goto H
bz:
	if iL == 0 {
		goto ey
	}
	goto Y
l:
	iH = 328
	aI = m.Env.PyObject_RichCompare(m, g, cl, int32(2))
	a = m.M
	if aI == 0 {
		bX = iH
		goto f
	}
	rx = m.G12
	if aI == rx {
		goto bA
	}
	ry = m.G11
	if aI == ry {
		goto bA
	}
	rz = m.G5
	if aI != rz {
		goto eA
	}
bA:
	rA = m.G12
	eq = base.B2i32(aI == rA)
eB:
	iI = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < iI {
		goto bB
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = iJ
	if iJ != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bB:
	iK = 0
	if eq < iK {
		eM = iK
		eN = iH
		goto X
	}
	iL = eq
	goto bz
ed:
	ep = *(*int32)(unsafe.Add(a, uint32(g)+4))
	rt = m.G33
	if ep == rt {
		goto l
	}
	ru = m.G34
	if ep != ru {
		goto eC
	}
	if g == cl {
		goto Y
	}
	goto l
eC:
	rv = m.G20
	if ep != rv {
		goto l
	}
	if g == cl {
		goto Y
	}
	rw = m.Env.PyUnicode_Equal(m, g, cl)
	a = m.M
	iL = base.B2i32(rw != 0)
	goto bz
eA:
	rB = m.Env.PyObject_IsTrue(m, aI)
	a = m.M
	eq = rB
	goto eB
ee:
	rF = m.Env.PyObject_GetAttr(m, l0, iM)
	a = m.M
	ag = rF
	goto ef
eh:
	rK = m.Env.PyObject_GetItem(m, d, iP)
	a = m.M
	aJ = rK
	goto ei
bd:
	if iR == 0 {
		goto eD
	}
	rM = *(*int32)(unsafe.Add(a, uint32(iR)+12))
	if rM != 0 {
		rN = Fn4683(m, ag, aJ)
		a = m.M
		F = rN
		goto be
	}
eD:
	rO = Fn4684(m, ag, aJ)
	a = m.M
	F = rO
	goto be
ej:
	i2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i2 == 0 {
		goto eE
	}
	rR = m.G15
	rS = *(*int32)(unsafe.Add(a, uint32(rR)))
	rT = m.Env.PyErr_GivenExceptionMatches(m, i2, rS)
	a = m.M
	if rT == 0 {
		goto bm
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eE:
	i3 = Fn4473(m, es)
	a = m.M
	if i3 == 0 {
		goto bm
	}
	v = i3
	goto bh
ek:
	i6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i6 == 0 {
		goto eF
	}
	rW = m.G15
	rX = *(*int32)(unsafe.Add(a, uint32(rW)))
	rY = m.Env.PyErr_GivenExceptionMatches(m, i6, rX)
	a = m.M
	if rY == 0 {
		goto bn
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eF:
	i7 = Fn4473(m, et)
	a = m.M
	if i7 == 0 {
		goto bn
	}
	J = i7
	goto bi
el:
	ja = m.Env.PyErr_Occurred(m)
	a = m.M
	if ja == 0 {
		goto eG
	}
	r1 = m.G15
	r2 = *(*int32)(unsafe.Add(a, uint32(r1)))
	r3 = m.Env.PyErr_GivenExceptionMatches(m, ja, r2)
	a = m.M
	if r3 == 0 {
		goto bo
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eG:
	jb = Fn4473(m, eu)
	a = m.M
	if jb == 0 {
		goto bo
	}
	aK = jb
	goto bj
em:
	r7 = m.Env.PyObject_GetAttr(m, aK, jc)
	a = m.M
	G = r7
	goto en
eo:
	je = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < je {
		goto bC
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = jf
	if jf != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bC:
	jg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jg {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = jg + 1
eH:
	jh = m.G1
	r8 = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r8
	r9 = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	w = m.Env.PyObject_VectorcallMethod(m, r9, b, int32(-2147483646), int32(0))
	a = m.M
	ji = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ji {
		goto bD
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = jj
	if jj != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bD:
	if w == 0 {
		kT = J
		kU = G
		goto bp
	}
	sa = m.G12
	if w == sa {
		goto bE
	}
	sb = m.G11
	if w == sb {
		goto bE
	}
	sc = m.G5
	if w != sc {
		goto eI
	}
bE:
	sd = m.G12
	kn = base.B2i32(w == sd)
	goto bq
eI:
	jk = 0
	jl = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if jk <= jl {
		kn = jl
		goto bq
	}
	jm = 0
	ai = jk
	aj = J
	ak = w
	al = v
	am = bi
	an = jm
	ao = jm
	ap = G
	aq = F
	goto a
by:
	jt = m.G1
	su = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[207])))
	ex = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[226])))
	sv = *(*int32)(unsafe.Add(a, uint32(ex)+12))
	cq = m.Env.X_PyDict_GetItem_KnownHash(m, su, ex, sv)
	a = m.M
	if cq == 0 {
		goto eJ
	}
	ju = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < ju {
		s = cq
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = ju + 1
	s = cq
bF:
	jx = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < jx {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = jx + 1
eK:
	jy = *(*int32)(unsafe.Add(a, uint32(d)+4))
	sz = m.G9
	sA = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(sA)+uint32(_consts[239])))
	if jy == sz {
		goto eL
	}
	sB = m.G32
	if jy != sB {
		goto eM
	}
eL:
	sC = Fn4655(m, d, jz)
	a = m.M
	bT = sC
eN:
	aV = 334
	if bT != 0 {
		goto eO
	}
	dy = 0
	ai = s
	aj = dy
	ak = dy
	al = l0
	am = aV
	an = p
	ao = dy
	ap = dy
	aq = e
	goto a
bG:
	if jr == 0 {
		goto by
	}
	goto ac
n:
	jn = 332
	aL = m.Env.PyObject_RichCompare(m, g, cp, int32(2))
	a = m.M
	if aL == 0 {
		bX = jn
		goto f
	}
	sl = m.G12
	if aL == sl {
		goto bH
	}
	sm = m.G11
	if aL == sm {
		goto bH
	}
	sn = m.G5
	if aL != sn {
		goto eP
	}
bH:
	so = m.G12
	ew = base.B2i32(aL == so)
eQ:
	jo = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < jo {
		goto bI
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = jp
	if jp != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bI:
	jq = 0
	if ew < jq {
		eM = jq
		eN = jn
		goto X
	}
	jr = ew
	goto bG
ez:
	ev = *(*int32)(unsafe.Add(a, uint32(g)+4))
	sh = m.G33
	if ev == sh {
		goto n
	}
	si = m.G34
	if ev != si {
		goto eR
	}
	if g == cp {
		goto ac
	}
	goto n
eR:
	sj = m.G20
	if ev != sj {
		goto n
	}
	if g == cp {
		goto ac
	}
	sk = m.Env.PyUnicode_Equal(m, g, cp)
	a = m.M
	jr = base.B2i32(sk != 0)
	goto bG
eP:
	sp = m.Env.PyObject_IsTrue(m, aL)
	a = m.M
	ew = sp
	goto eQ
eJ:
	jv = m.Env.PyErr_Occurred(m)
	a = m.M
	if jv == 0 {
		goto eS
	}
	sw = m.G15
	sx = *(*int32)(unsafe.Add(a, uint32(sw)))
	sy = m.Env.PyErr_GivenExceptionMatches(m, jv, sx)
	a = m.M
	if sy == 0 {
		goto bs
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eS:
	jw = Fn4473(m, ex)
	a = m.M
	if jw == 0 {
		goto bs
	}
	s = jw
	goto bF
eM:
	sD = m.Env.PyObject_GetItem(m, d, jz)
	a = m.M
	bT = sD
	goto eN
eO:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bT
	sE = m.G1
	sF = *(*int32)(unsafe.Add(a, uint32(sE)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	bj = m.Env.PyObject_VectorcallMethod(m, sF, b, int32(-2147483646), int32(0))
	a = m.M
	jA = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < jA {
		goto bJ
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = jB
	if jB != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
bJ:
	jC = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < jC {
		goto bK
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = jD
	if jD != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
bK:
	if bj != 0 {
		goto ev
	}
	jE = s
	jF = aV
	goto bc
bL:
	km = 0
	ai = s
	aj = kj
	ak = kk
	al = km
	am = aV
	an = kl
	ao = km
	ap = bj
	aq = e
	goto a
bw:
	kj = ki
	kk = 0
	kl = p
	goto bL
bM:
	ki = 0
	goto bw
ew:
	jI = m.Env.PyErr_Occurred(m)
	a = m.M
	if jI == 0 {
		goto eT
	}
	sI = m.G15
	sJ = *(*int32)(unsafe.Add(a, uint32(sI)))
	sK = m.Env.PyErr_GivenExceptionMatches(m, jI, sJ)
	a = m.M
	if sK == 0 {
		goto bM
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eT:
	jJ = Fn4473(m, ey)
	a = m.M
	if jJ == 0 {
		goto bM
	}
	au = jJ
	goto bt
bu:
	if jL == 0 {
		goto eU
	}
	sM = *(*int32)(unsafe.Add(a, uint32(jL)+12))
	if sM != 0 {
		sN = Fn4683(m, au, g)
		a = m.M
		H = sN
		goto bv
	}
eU:
	sO = Fn4684(m, au, g)
	a = m.M
	H = sO
	goto bv
ex:
	jQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	sP = m.G9
	sQ = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[218])))
	if jQ == sP {
		goto eV
	}
	sR = m.G32
	if jQ != sR {
		goto eW
	}
eV:
	sS = Fn4655(m, d, jR)
	a = m.M
	bk = sS
eX:
	if bk != 0 {
		goto eY
	}
	jS = 0
	ai = s
	aj = jS
	ak = K
	al = H
	am = aV
	an = p
	ao = jS
	ap = bj
	aq = e
	goto a
eW:
	sT = m.Env.PyObject_GetItem(m, d, jR)
	a = m.M
	bk = sT
	goto eX
eY:
	jT = 0
	sU = m.G1
	sV = *(*int32)(unsafe.Add(a, uint32(sU)+uint32(_consts[240])))
	sW = m.Env.PyDict_SetItem(m, K, sV, bk)
	a = m.M
	if !(jT <= sW) {
		ai = s
		aj = jT
		ak = K
		al = H
		am = aV
		an = 0
		ao = bk
		ap = bj
		aq = e
		goto a
	}
	jU = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < jU {
		goto bN
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = jV
	if jV != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bN:
	eA = *(*int32)(unsafe.Add(a, uint32(l)+4))
	sX = *(*int32)(unsafe.Add(a, uint32(eA)+84))
	sY = m.G32
	if eA == sY {
		goto bO
	}
	if sX&536870912 != 0 {
		goto bO
	}
	sZ = m.G32
	s0 = m.Env.PyType_IsSubtype(m, eA, sZ)
	a = m.M
	if s0 == 0 {
		goto eZ
	}
bO:
	s1 = Fn4693(m, K, l)
	a = m.M
	jW = s1
e0:
	jX = 0
	if jW < jX {
		goto o
	}
	s3 = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[241])))
	s4 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	jZ = *(*int32)(unsafe.Add(a, uint32(s4)+64))
	if jZ == 0 {
		goto e1
	}
	s5 = m.G1
	s6 = m.Env.Py_EnterRecursiveCall(m, s5+12646)
	a = m.M
	if s6 != 0 {
		goto o
	}
	j0 = m.T0[jZ].(func(*base.Module, int32, int32, int32) int32)(m, H, jY, K)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if j0 != 0 {
		eB = j0
		goto bP
	}
	s7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if s7 != 0 {
		goto o
	}
	s8 = m.G1
	s9 = m.G14
	ta = *(*int32)(unsafe.Add(a, uint32(s9)))
	m.Env.PyErr_SetString(m, ta, s8+45831)
	a = m.M
o:
	kh = 0
	ai = s
	aj = K
	ak = jX
	al = H
	am = aV
	an = kh
	ao = kh
	ap = bj
	aq = e
	goto a
eZ:
	s2 = Fn4694(m, K, l)
	a = m.M
	jW = s2
	goto e0
bP:
	j2 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < j2 {
		goto bQ
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = j3
	if j3 != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bQ:
	j4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < j4 {
		goto bR
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = j5
	if j5 != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bR:
	av = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if av != 0 {
		goto e2
	}
	j6 = 0
	kj = j6
	kk = eB
	kl = j6
	goto bL
e1:
	j1 = m.Env.PyObject_Call(m, H, jY, K)
	a = m.M
	if j1 == 0 {
		goto o
	}
	eB = j1
	goto bP
e2:
	*(*int32)(unsafe.Add(a, uint32(av)+20)) = eB
	*(*int32)(unsafe.Add(a, uint32(av)+16)) = bj
	j7 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)+52))
	j9 = *(*int32)(unsafe.Add(a, uint32(j7)+56))
	if j9 == 0 {
		goto bS
	}
	ka = *(*int32)(unsafe.Add(a, uint32(j9)+4))
	if ka == 0 {
		goto bS
	}
	tb = m.T0[ka].(func(*base.Module, int32, int32) int32)(m, s, av)
	a = m.M
	bl = tb
bT:
	if bl != 0 {
		goto e3
	}
	eI = s
	eJ = av
	eK = aV
	eL = 0
	goto Z
bS:
	if j8 == 0 {
		goto e4
	}
	tc = *(*int32)(unsafe.Add(a, uint32(j8)+12))
	if tc != 0 {
		td = Fn4683(m, s, av)
		a = m.M
		bl = td
		goto bT
	}
e4:
	te = Fn4684(m, s, av)
	a = m.M
	bl = te
	goto bT
e3:
	kb = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < kb {
		goto bU
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = kc
	if kc != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bU:
	kd = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < kd {
		goto bV
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ke
	if ke != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bV:
	if i == 0 {
		z = e
		y = bl
		goto b
	}
	kf = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < kf {
		z = e
		y = bl
		goto b
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = kg
	if kg != 0 {
		z = e
		y = bl
		goto b
	}
	eW = e
	eX = bl
	goto W
e:
	tf = *(*int32)(unsafe.Add(a, uint32(G)+4))
	tg = m.G21
	if tf != tg {
		goto e5
	}
	dz = *(*int32)(unsafe.Add(a, uint32(G)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(G)+12))
	kr = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < kr {
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = kr + 1
e6:
	ks = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < ks {
		goto e7
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = ks + 1
e7:
	kt = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < kt {
		goto bW
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ku
	if ku != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(b))) = ct
	th = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(th)+uint32(_consts[242])))
	if kv == 0 {
		goto e8
	}
	kx = b
	cu = ct
	bn = kv
	ky = 2
	cv = dz
e9:
	kz = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < kz {
		goto fa
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = kz + 1
fa:
	eE = m.Env.PyObject_Vectorcall(m, cv, kx, ky, bn)
	a = m.M
	if cu == 0 {
		goto ad
	}
	kA = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < kA {
		goto ad
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = kB
	if kB != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
ad:
	kC = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < kC {
		goto bX
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = kD
	if kD != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bX:
	kE = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < kE {
		goto bY
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = kF
	if kF != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bY:
	kG = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < kG {
		goto bZ
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = kH
	if kH != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
bZ:
	if eE == 0 {
		eG = J
		eH = bi
		goto ab
	}
	aw = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aw != 0 {
		goto fb
	}
	eF = 0
	ai = eE
	aj = J
	ak = eF
	al = v
	am = bi
	an = p
	ao = eF
	ap = eF
	aq = F
	goto a
b0:
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
	I = eC
	goto e
eu:
	cs = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cs {
		I = aW
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cs + 1
	if cs == 1073741823 {
		I = aW
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cs
	if cs != 0 {
		I = aW
		goto e
	}
	eC = aW
	goto b0
et:
	if 1073741823 < bm {
		I = w
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bm + 1
	if bm == 1073741823 {
		I = w
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bm
	if bm == 0 {
		eC = w
		goto b0
	}
	I = w
	goto e
fc:
	kS = 0
	cx = J
	cy = kS
	cz = v
	cA = bi
	cB = kS
	cC = I
	cD = G
	goto m
e8:
	lW = 0
	lX = J
	lY = ct
	lZ = v
	l2 = 330
	l3 = I
	l4 = F
	l5 = dz
	goto a9
e5:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = eD
	ti = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(ti)+uint32(_consts[242])))
	if kw == eD {
		goto fc
	}
	kx = dr
	cu = eD
	bn = kw
	ky = -2147483647
	cv = G
	goto e9
fb:
	*(*int32)(unsafe.Add(a, uint32(aw)+20)) = eE
	*(*int32)(unsafe.Add(a, uint32(aw)+16)) = J
	kI = *(*int32)(unsafe.Add(a, uint32(v)+4))
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)+52))
	kK = *(*int32)(unsafe.Add(a, uint32(kI)+56))
	if kK == 0 {
		goto b1
	}
	kL = *(*int32)(unsafe.Add(a, uint32(kK)+4))
	if kL == 0 {
		goto b1
	}
	tj = m.T0[kL].(func(*base.Module, int32, int32) int32)(m, v, aw)
	a = m.M
	bo = tj
b2:
	if bo != 0 {
		goto fd
	}
	kT = 0
	kU = aw
	goto bp
b1:
	if kJ == 0 {
		goto fe
	}
	tk = *(*int32)(unsafe.Add(a, uint32(kJ)+12))
	if tk != 0 {
		tl = Fn4683(m, v, aw)
		a = m.M
		bo = tl
		goto b2
	}
fe:
	tm = Fn4684(m, v, aw)
	a = m.M
	bo = tm
	goto b2
fd:
	kM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < kM {
		goto b3
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = kN
	if kN != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
b3:
	kO = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < kO {
		goto b4
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = kP
	if kP != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
b4:
	if i == 0 {
		z = F
		y = bo
		goto b
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if !(kQ <= 1073741823) {
		z = F
		y = bo
		goto b
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = kR
	if kR == 0 {
		eW = F
		eX = bo
		goto W
	}
	z = F
	y = bo
	goto b
dX:
	k3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k3 == 0 {
		goto ff
	}
	tp = m.G15
	tq = *(*int32)(unsafe.Add(a, uint32(tp)))
	tr = m.Env.PyErr_GivenExceptionMatches(m, k3, tq)
	a = m.M
	if tr == 0 {
		goto aB
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ff:
	k4 = Fn4473(m, eO)
	a = m.M
	if k4 == 0 {
		goto aB
	}
	x = k4
	goto a3
dY:
	k7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k7 == 0 {
		goto fg
	}
	tu = m.G15
	tv = *(*int32)(unsafe.Add(a, uint32(tu)))
	tw = m.Env.PyErr_GivenExceptionMatches(m, k7, tv)
	a = m.M
	if tw == 0 {
		goto aD
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fg:
	k8 = Fn4473(m, eP)
	a = m.M
	if k8 == 0 {
		goto aD
	}
	aM = k8
	goto a4
dZ:
	lb = m.Env.PyErr_Occurred(m)
	a = m.M
	if lb == 0 {
		goto fh
	}
	tz = m.G15
	tA = *(*int32)(unsafe.Add(a, uint32(tz)))
	tB = m.Env.PyErr_GivenExceptionMatches(m, lb, tA)
	a = m.M
	if tB == 0 {
		goto aE
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fh:
	lc = Fn4473(m, eQ)
	a = m.M
	if lc == 0 {
		goto aE
	}
	aN = lc
	goto a5
d0:
	tF = m.Env.PyObject_GetAttr(m, aN, ld)
	a = m.M
	ah = tF
	goto d1
d2:
	lg = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < lg {
		goto b5
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = lh
	if lh != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
b5:
	li = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < li {
		goto fi
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = li + 1
fi:
	lj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	tG = m.G9
	tH = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(tH)+uint32(_consts[243])))
	if lj == tG {
		goto fj
	}
	tI = m.G32
	if lj != tI {
		goto fk
	}
fj:
	tJ = Fn4655(m, d, lk)
	a = m.M
	bU = tJ
fl:
	if bU != 0 {
		goto fm
	}
	eR = 0
	fB = l0
	fC = eR
	fD = ah
	cP = aM
	fE = x
	fF = h
	fG = cH
	fH = o
	fI = eR
	fJ = k
	fK = e
	fL = l
	fM = d
	fN = j
	fO = f
	fP = c
	fQ = u
	fR = g
	fS = i
	fT = eR
	goto ak
fk:
	tK = m.Env.PyObject_GetItem(m, d, lk)
	a = m.M
	bU = tK
	goto fl
fm:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bU
	tL = m.G1
	tM = *(*int32)(unsafe.Add(a, uint32(tL)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	cI = m.Env.PyObject_VectorcallMethod(m, tM, b, int32(-2147483646), int32(0))
	a = m.M
	ll = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ll {
		goto b6
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = lm
	if lm != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
b6:
	ln = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < ln {
		goto b7
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = lo
	if lo != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
b7:
	if cI == 0 {
		eS = 0
		lW = eS
		lX = ah
		lY = aM
		lZ = x
		l2 = cH
		l3 = eS
		l4 = e
		l5 = eS
		goto a9
	}
	tN = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	tO = m.G21
	if tN == tO {
		goto fn
	}
	lt = -2147483647
	cJ = ah
	bV = 0
	lu = dr
fo:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cI
	*(*int32)(unsafe.Add(a, uint32(b))) = bV
	lv = 0
	eV = Fn4463(m, cJ, lu, lt, lv)
	a = m.M
	if bV == lv {
		goto ae
	}
	lw = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < lw {
		goto ae
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = lx
	if lx != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
ae:
	ly = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < ly {
		goto b8
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = lz
	if lz != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
b8:
	lA = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < lA {
		goto b9
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = lB
	if lB != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
b9:
	lC = 0
	if eV != 0 {
		goto fp
	}
	fk = 0
	fl = aM
	fm = x
	fn = h
	fo = cH
	fp = o
	fq = k
	fr = e
	fs = l
	ft = d
	fu = j
	fv = f
	fw = c
	fx = u
	fy = g
	fz = i
	fA = lC
	goto aj
fn:
	eT = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	eU = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	lp = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < lp {
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(eU))) = lp + 1
fq:
	lq = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < lq {
		goto fr
	}
	*(*int32)(unsafe.Add(a, uint32(eT))) = lq + 1
fr:
	lr = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < lr {
		goto ca
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ls
	if ls != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ca:
	lt = 2
	cJ = eT
	bV = eU
	lu = b
	goto fo
fp:
	ax = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if ax == 0 {
		fk = eV
		fl = aM
		fm = x
		fn = h
		fo = cH
		fp = o
		fq = k
		fr = e
		fs = l
		ft = d
		fu = j
		fv = f
		fw = c
		fx = u
		fy = g
		fz = i
		fA = lC
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ax)+20)) = eV
	*(*int32)(unsafe.Add(a, uint32(ax)+16)) = aM
	lD = *(*int32)(unsafe.Add(a, uint32(x)+4))
	lE = *(*int32)(unsafe.Add(a, uint32(lD)+52))
	lF = *(*int32)(unsafe.Add(a, uint32(lD)+56))
	if lF == 0 {
		goto cb
	}
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+4))
	if lG == 0 {
		goto cb
	}
	tP = m.T0[lG].(func(*base.Module, int32, int32) int32)(m, x, ax)
	a = m.M
	bp = tP
cc:
	if bp != 0 {
		goto fs
	}
	ni = ax
	nj = 327
	nk = 0
	goto aC
cb:
	if lE == 0 {
		goto ft
	}
	tQ = *(*int32)(unsafe.Add(a, uint32(lE)+12))
	if tQ != 0 {
		tR = Fn4683(m, x, ax)
		a = m.M
		bp = tR
		goto cc
	}
ft:
	tS = Fn4684(m, x, ax)
	a = m.M
	bp = tS
	goto cc
fs:
	lH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < lH {
		goto cd
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = lI
	if lI != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
cd:
	lJ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < lJ {
		goto ce
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = lK
	if lK != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ce:
	if i == 0 {
		z = e
		y = bp
		goto b
	}
	lL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < lL {
		z = e
		y = bp
		goto b
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = lM
	if lM != 0 {
		z = e
		y = bp
		goto b
	}
	eW = e
	eX = bp
	goto W
d9:
	lP = m.Env.PyErr_Occurred(m)
	a = m.M
	if lP == 0 {
		goto fu
	}
	tV = m.G15
	tW = *(*int32)(unsafe.Add(a, uint32(tV)))
	tX = m.Env.PyErr_GivenExceptionMatches(m, lP, tW)
	a = m.M
	if tX == 0 {
		goto aH
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fu:
	lQ = Fn4473(m, eY)
	a = m.M
	if lQ == 0 {
		goto aH
	}
	aO = lQ
	goto ba
ea:
	t1 = m.Env.PyObject_GetAttr(m, aO, lR)
	a = m.M
	B = t1
	goto eb
ec:
	lT = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < lT {
		goto cf
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = lU
	if lU != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
cf:
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t2 = m.G20
	if eZ != t2 {
		goto fv
	}
	lV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < lV {
		bq = c
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = lV + 1
	bq = c
	goto V
fv:
	t3 = m.G34
	if eZ != t3 {
		goto fw
	}
	t4 = m.G34
	t5 = *(*int32)(unsafe.Add(a, uint32(t4)+44))
	t6 = m.T0[t5].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	dC = t6
cg:
	if dC != 0 {
		bq = dC
		goto V
	}
	e0 = 0
	nc = e0
	nd = e0
	ne = cL
	nf = p
	ng = e0
	nh = B
	goto aF
fw:
	t7 = m.G33
	if eZ == t7 {
		t8 = m.G33
		t9 = *(*int32)(unsafe.Add(a, uint32(t8)+44))
		ua = m.T0[t9].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		dC = ua
		goto cg
	}
	ub = m.G1
	uc = *(*int32)(unsafe.Add(a, uint32(ub)+uint32(_consts[245])))
	ud = m.Env.PyObject_Format(m, c, uc)
	a = m.M
	dC = ud
	goto cg
d4:
	mf = m.Env.PyErr_Occurred(m)
	a = m.M
	if mf == 0 {
		goto fx
	}
	ui = m.G15
	uj = *(*int32)(unsafe.Add(a, uint32(ui)))
	uk = m.Env.PyErr_GivenExceptionMatches(m, mf, uj)
	a = m.M
	if uk == 0 {
		goto aI
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fx:
	mg = Fn4473(m, e2)
	a = m.M
	if mg == 0 {
		goto aI
	}
	aQ = mg
	goto a7
d5:
	uo = m.Env.PyObject_GetAttr(m, aQ, mh)
	a = m.M
	aR = uo
	goto d6
fy:
	mR = *(*int32)(unsafe.Add(a, uint32(j)+16))
	dE = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if mR <= dE {
		goto ch
	}
	if dE <= mR>>1 {
		goto ch
	}
	mS = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < mS {
		goto fz
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = mS + 1
fz:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = dE + 1
	uw = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(uw+dE<<2))) = aS
fA:
	mU = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < mU {
		a3 = o
		a4 = z
		a5 = c
		a6 = dx
		a7 = u
		a8 = g
		a9 = y
		ba = l
		bb = d
		c = a3
		e = a4
		D = a5
		aB = a6
		t = a7
		r = a8
		i = a9
		A = ba
		E = bb
		goto K
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = mV
	if mV != 0 {
		a3 = o
		a4 = z
		a5 = c
		a6 = dx
		a7 = u
		a8 = g
		a9 = y
		ba = l
		bb = d
		c = a3
		e = a4
		D = a5
		aB = a6
		t = a7
		r = a8
		i = a9
		A = ba
		E = bb
		goto K
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	a3 = o
	a4 = z
	a5 = c
	a6 = dx
	a7 = u
	a8 = g
	a9 = y
	ba = l
	bb = d
	c = a3
	e = a4
	D = a5
	aB = a6
	t = a7
	r = a8
	i = a9
	A = ba
	E = bb
	goto K
d7:
	mj = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < mj {
		goto ci
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = mk
	if mk != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ci:
	up = m.G1
	ml = *(*int32)(unsafe.Add(a, uint32(up)+uint32(_consts[246])))
	uq = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	mm = *(*int32)(unsafe.Add(a, uint32(uq)+72))
	if mm == 0 {
		goto fB
	}
	ur = m.T0[mm].(func(*base.Module, int32, int32) int32)(m, aR, ml)
	a = m.M
	br = ur
fC:
	if br != 0 {
		goto fD
	}
	mn = 0
	e6 = mn
	e7 = mn
	e8 = aP
	e9 = cL
	fa = p
	fb = aR
	fc = B
	goto I
fB:
	us = m.Env.PyObject_GetAttr(m, aR, ml)
	a = m.M
	br = us
	goto fC
fD:
	mo = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < mo {
		goto cj
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = mp
	if mp != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
cj:
	ut = *(*int32)(unsafe.Add(a, uint32(B)+4))
	uu = m.G21
	if ut == uu {
		goto fE
	}
	bs = 0
	mu = -2147483646
	bW = B
	mv = b | g1
fF:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(b))) = bs
	uv = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[247])))
	if bt == 0 {
		mH = br
		mI = bs
		mJ = aP
		mK = bW
		goto fG
	}
	mw = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < mw {
		goto fH
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = mw + 1
fH:
	aS = m.Env.PyObject_Vectorcall(m, bW, mv, mu, bt)
	a = m.M
	if bs == 0 {
		goto af
	}
	mx = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < mx {
		goto af
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = my
	if my != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
af:
	mz = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < mz {
		goto ck
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = mA
	if mA != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
ck:
	mB = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < mB {
		goto cl
	}
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = mC
	if mC != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
cl:
	mD = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < mD {
		goto cm
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = mE
	if mE != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
cm:
	mF = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < mF {
		goto cn
	}
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = mG
	if mG != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
cn:
	if aS != 0 {
		goto fy
	}
	dD = 0
	mH = dD
	mI = dD
	mJ = dD
	mK = dD
fG:
	mL = mH
	mM = mI
	mN = mJ
	mO = 0
	mP = mK
	goto d8
fE:
	e3 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	e4 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	mq = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < mq {
		goto fI
	}
	*(*int32)(unsafe.Add(a, uint32(e4))) = mq + 1
fI:
	mr = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < mr {
		goto fJ
	}
	*(*int32)(unsafe.Add(a, uint32(e3))) = mr + 1
fJ:
	ms = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ms {
		goto co
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = mt
	if mt != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
co:
	bs = e4
	mu = 3
	bW = e3
	mv = b
	goto fF
ch:
	ux = m.Env.PyList_Append(m, j, aS)
	a = m.M
	if ux != -1 {
		goto fA
	}
	mT = 0
	m7 = mT
	m8 = aS
	m9 = 335
	na = mT
	goto aG
}
func Fn6528(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b6, lI, b, df, dg, dh, e9, di, fa, dj, fb, dk, fc, dl, fd, dm int32
	var lJ, lK, fe, lL, ff, lM, fg, bk, fh, lN, fi, lO, fj, bl, lP, dn int32
	var lQ, do, lR, b7, fk, fl, b8, fm, dp, dq, dr, fn, ds, fo, dt, fp int32
	var lS, fq, lT, fr, du, lU, fs, lV, ft, bm, lW, fu, fv, lX, lY, lZ int32
	var P, Q, b9, c, g, aQ, fw, l4, fx, l5, fy, l6, l7, D, dv, fz int32
	var l8, l9, ma, mb, fA, fB, fC, fD, fE, mc, fF, md, fG, me, mf, E int32
	var fH, dw, mg, mh, R, fI, dx, fJ, fK, fL, mi, mj, mk, ml, fM, fN int32
	var fO, fP, fQ, mm, fR, mn, fS, mo, mp, mq, mr, fT, fU, ms, fV, mt int32
	var fW, mu, mv, Y, fX, mw, dy, mx, bn, fY, fZ, my, mz, mA, f0, ay int32
	var f1, f2, dz, f3, f4, f5, f6, f7, mB, dA, mC, bo, f8, f9, mD, mE int32
	var mF, ga, Z, mG, gb, mH, gc, mI, mJ, gd, ge, gf, gg, gh, mK, mL int32
	var gi, ca, gj, gk, mM, mN, T, mO, gl, mP, gm, mQ, mR, az, gn, mS int32
	var mT, dB, dC, gp, gq, gr, gs, gt, dD, gu, bp, bq, gv, gw, gx, gy int32
	var gz, cb, aR, gA, gB, gC, gD, mU, gE, mV, gF, mW, mX, gG, gH, mY int32
	var mZ, m0, m1, gI, gJ, gK, gL, gM, m2, dE, gN, m3, m4, gO, m5, gP int32
	var dF, gQ, d, gR, m6, m7, cc, cd, gS, gT, gU, gV, m8, gW, ce, m9 int32
	var na, nb, gX, o, nc, gY, dG, cf, nd, ne, nf, gZ, F, ng, g0, nh int32
	var g1, ni, nj, aA, cg, dH, nk, ch, nl, nm, nn, g2, aa, g3, g4, no int32
	var g5, g6, g7, np, nq, nr, ci, dI, dJ, dK, g8, f, dL, g9, ha, hb int32
	var hc, hd, he, cj, ns, nt, br, hf, hg, ck, nu, nv, bs, hh, hi, hj int32
	var hk, hl, hm, hn, nw, ho, nx, hp, ny, nz, p, hq, nA, hr, hs, nB int32
	var nC, nD, ht, nE, hu, nF, bt, hv, hw, ab, nG, nH, nI, nJ, hx, hy int32
	var hz, aS, nK, dM, hA, nL, nM, ac, hB, hC, nN, nO, hD, S, hE, hF int32
	var hG, nP, nQ, nR, nS, hH, hI, hJ, hK, hL, hM, aT, nT, nU, ad, nV int32
	var nW, dN, dO, hN, hO, hP, hQ, bu, dP, hR, hS, i, hT, hU, cl, hV int32
	var nX, nY, hW, hX, dQ, hY, nZ, dR, dS, hZ, n0, dT, dU, h0, n1, dV int32
	var dW, h1, n2, h2, dX, h3, h4, bv, n3, n4, n5, n6, dY, h5, h6, n7 int32
	var n8, n9, cm, h7, cn, h8, co, h9, dZ, ia, d0, ib, d1, d2, d3, ic int32
	var id, n, ie, ig, ih, oa, ob, aU, cp, ii, oc, ij, aV, od, bw, oe int32
	var ik, of, il, og, oh, im, in, cq, cr, io, ip, iq, ir, is, d4, it int32
	var iu, oi, iv, iw, j, e, oj, ok, ol, om, ix, iy, iz, bx, iA, on int32
	var d5, iB, oo, op, iC, d6, cs, oq, or, os, ot, d7, ou, ov, ow, ox int32
	var iD, iE, iF, oy, oz, iG, iH, iI, iJ, oA, oB, oC, iK, oD, iL, oE int32
	var oF, oG, oH, oI, ae, iM, d8, oJ, oK, af, oL, oM, d9, ea, iN, iO int32
	var iP, iQ, by, iR, eb, iS, aW, iT, iU, iV, oN, oO, bz, iW, iX, iY int32
	var iZ, ec, i0, ed, i1, i2, aB, oP, i3, oQ, i4, oR, oS, G, i5, aX int32
	var oT, oU, oV, oW, i6, i7, i8, i9, ja, oX, ct, oY, jb, oZ, o0, bA int32
	var o1, jc, o2, jd, o3, o4, cu, o5, je, o6, o7, bB, o8, jf, o9, jg int32
	var pa, pb, cv, h, k, bC, jh, pc, ee, ji, pd, pe, jj, pf, jk, cw int32
	var pg, ph, pi, pj, ef, pk, pl, pm, jl, jm, jn, pn, po, jo, jp, jq int32
	var jr, pp, pq, pr, ps, pt, pu, pv, pw, px, aY, js, py, pz, jt, U int32
	var ju, jv, jw, jx, cx, pA, pB, jy, eg, pC, pD, V, pE, pF, cy, eh int32
	var jz, jA, jB, jC, jD, bD, ei, jE, jF, bE, jG, jH, ej, jI, jJ, l int32
	var pG, jK, pH, jL, pI, pJ, cz, jM, jN, jO, ek, jP, jQ, jR, jS, pK int32
	var pL, jT, bF, jU, jV, jW, jX, jY, el, jZ, j0, pM, pN, j1, W, j2 int32
	var j3, j4, j5, j6, pO, cA, j7, pP, pQ, pR, j8, pS, j9, em, cB, pT int32
	var pU, pV, ka, ag, aZ, pW, pX, kb, pY, pZ, kc, kd, ke, kf, kg, bG int32
	var kh, ki, kj, kk, kl, km, kn, p0, p1, ko, bH, kp, kq, kr, ks, kt int32
	var ku, en, eo, ep, eq, er, es, aC, aD, aE, aF, aG, ah, ai, aj, ak int32
	var al, am, p2, p3, p4, p5, kv, kw, kx, p6, ky, p7, kz, p8, p9, aH int32
	var kA, et, qa, qb, cC, kB, kC, kD, kE, a0, a1, a2, a3, a4, a5, kF int32
	var kG, kH, eu, ev, kI, ew, ex, bI, bJ, bK, bL, kJ, kK, qc, qd, qe int32
	var qf, qg, an, ao, kL, cD, cE, cF, cG, cH, a6, ey, ez, eA, eB, a7 int32
	var kM, kN, bM, a8, a9, ba, q, r, s, t, eC, H, I, J, K, L int32
	var N, O, kO, kP, kQ, eD, eE, eF, eG, eH, eI, eJ, eK, eL, ap, aq int32
	var ar, as, at, au, av, aw, kR, kS, bN, bO, bP, bQ, bR, bS, bT, X int32
	var eM, eN, eO, eP, eQ, eR, bU, eS, eT, eU, eV, kT, kU, eW, eX, eY int32
	var eZ, e0, e1, e2, e3, e4, e5, cI, cJ, cK, cL, cM, cN, cO, cP, cQ int32
	var cR, kV, kW, cS, cT, cU, cV, cW, cX, cY, cZ, c0, e6, bb, u, v int32
	var w, x, y, z, A, B, C, bc, bd, be, bf, bg, bh, bV, bi, ax int32
	var bj, c1, kX, kY, c2, kZ, k0, c3, k1, k2, k3, k4, k5, e7, bW, bX int32
	var bY, bZ, b0, b1, b2, b3, b4, k6, k7, aI, aJ, aK, aL, aM, aN, aO int32
	var aP, k8, k9, la, lb, lc, ld, le, lf, lg, lh, li, lj, lk, ll, c4 int32
	var lm, ln, c5, lo, lp, c6, lq, lr, c7, ls, lt, c8, lu, lv, e8, c9 int32
	var qh, qi, qj, da, lw, lx, db, ly, lz, dc, lA, lB, dd, lC, lD, de int32
	var lE, lF, lG, b5 int32
	var lH, qk, ql, qm int64
	var qn float64
	_, _, _, _, _, _ = lW, lZ, n6, n9, qg, qj
	b6 = 0
	lI = m.G0
	b = lI - 224
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b6
	lH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = lH
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = lH
	df = m.G1
	qk = *(*int64)(unsafe.Add(a, uint32(df)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = qk
	ql = *(*int64)(unsafe.Add(a, uint32(df)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ql
	qm = *(*int64)(unsafe.Add(a, uint32(df)+uint32(_consts[250])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = qm
	if l3 == b6 {
		goto V
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dg < 0 {
		goto r
	}
	if dg == 0 {
		goto V
	}
	switch l2 {
	case 0:
		goto W
	case 1:
		goto X
	case 2:
		goto Y
	case 3:
		goto Z
	case 4:
		goto aa
	case 5:
		goto bu
	default:
	}
bv:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	bm = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bm + 7411
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bm + 24961
	lW = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto bw
	}
	fu = bm + 7248
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fu
	if l2 < 3 {
		goto by
	}
	fv = 5
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fv
	lX = m.G10
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	lZ = m.Env.PyErr_Format(m, lY, bm+94797, b)
	a = m.M
j:
	db = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if db == 0 {
		goto s
	}
	ly = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < ly {
		goto s
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = lz
	if lz != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
s:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if dc == 0 {
		goto t
	}
	lA = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < lA {
		goto t
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = lB
	if lB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
t:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if dd == 0 {
		goto u
	}
	lC = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < lC {
		goto u
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = lD
	if lD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
u:
	de = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if de == 0 {
		goto v
	}
	lE = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < lE {
		goto v
	}
	lF = lE + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = lF
	if lF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
v:
	lG = m.G1
	Fn6298(m, lG+7384, 1198, lG+1266)
	a = m.M
	b5 = 0
k:
	m.G0 = b + 224
	return b5
r:
	da = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if da == 0 {
		goto j
	}
	lw = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < lw {
		goto j
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = lx
	if lx != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
	goto j
w:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = e8
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3
	c9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c9 + 7411
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c9 + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c9 + 24961
	qh = m.G10
	qi = *(*int32)(unsafe.Add(a, uint32(qh)))
	qj = m.Env.PyErr_Format(m, qi, c9+94797, b+80)
	a = m.M
	goto r
e:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	c = *(*int32)(unsafe.Add(a, uint32(b)+144))
	g = *(*int32)(unsafe.Add(a, uint32(b)+152))
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aQ
	fw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fw {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = fw + 1
bA:
	l4 = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[251])))
	l5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(l5)+72))
	if fy == 0 {
		goto bB
	}
	l6 = m.T0[fy].(func(*base.Module, int32, int32) int32)(m, c, fx)
	a = m.M
	D = l6
bC:
	dv = 1210
	fz = 0
	if D == fz {
		e6 = dv
		goto x
	}
	l8 = m.G12
	if D == l8 {
		goto ab
	}
	l9 = m.G11
	if D == l9 {
		goto ab
	}
	ma = m.G5
	if D != ma {
		goto bD
	}
ab:
	mb = m.G12
	fC = base.B2i32(D == mb)
bE:
	fD = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fD {
		goto ac
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fE
	if fE != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ac:
	if fC == 0 {
		goto y
	}
	mc = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[251])))
	md = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(md)+72))
	if fG == 0 {
		goto bF
	}
	me = m.T0[fG].(func(*base.Module, int32, int32) int32)(m, c, fF)
	a = m.M
	E = me
bG:
	if E == 0 {
		e6 = dv
		goto x
	}
	fH = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fH {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = fH + 1
bH:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dw
	mg = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = E
	R = m.Env.PyObject_VectorcallMethod(m, mh, b+112, int32(-2147483647), dw)
	a = m.M
	fI = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fI {
		goto z
	}
	dx = fI + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dx
	if dx != 0 {
		fK = dx
		goto bI
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	fJ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fJ {
		goto z
	}
	fK = fJ
bI:
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fL
	if fL != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
z:
	if R == 0 {
		a8 = g
		a9 = dw
		ba = dv
		goto f
	}
	mi = m.G12
	if R == mi {
		goto ad
	}
	mj = m.G11
	if R == mj {
		goto ad
	}
	mk = m.G5
	if R != mk {
		goto bJ
	}
ad:
	ml = m.G12
	fO = base.B2i32(R == ml)
bK:
	fP = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fP {
		goto ae
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fQ
	if fQ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ae:
	if fO == 0 {
		goto y
	}
	mm = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[251])))
	mn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(mn)+76))
	if fS == 0 {
		goto bL
	}
	mo = m.G5
	mp = m.T0[fS].(func(*base.Module, int32, int32, int32) int32)(m, c, fR, mo)
	a = m.M
	fT = mp
bM:
	fU = 0
	if fU <= fT {
		goto y
	}
	q = g
	r = fU
	s = 0
	t = 1211
a:
	eC = 0
	H = eC
	I = q
	J = eC
	K = r
	L = s
	N = t
	O = eC
c:
	kO = 0
	u = H
	v = I
	w = J
	x = K
	y = kO
	z = L
	A = N
	B = O
	C = kO
b:
	bc = u
	bd = v
	be = w
	bf = x
	bg = y
	bh = z
	bV = A
	bi = B
	ax = 0
	bj = C
l:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if c1 == 0 {
		goto A
	}
	kX = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < kX {
		goto A
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = kY
	if kY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
A:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if c2 == 0 {
		goto B
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < kZ {
		goto B
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = k0
	if k0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
B:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if c3 == 0 {
		goto C
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < k1 {
		goto C
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = k2
	if k2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
C:
	if ax == 0 {
		goto D
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < k3 {
		goto D
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = k4
	if k4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
D:
	k5 = m.G1
	Fn6298(m, k5+7384, bV, k5+1266)
	a = m.M
	e7 = 0
	if bf == e7 {
		aI = bc
		aJ = e7
		aK = bd
		aL = be
		aM = bg
		aN = bh
		aO = bi
		aP = bj
		goto E
	}
	bW = bc
	bX = e7
	bY = bd
	bZ = be
	b0 = bf
	b1 = bg
	b2 = bh
	b3 = bi
	b4 = bj
af:
	k6 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < k6 {
		aI = bW
		aJ = bX
		aK = bY
		aL = bZ
		aM = b1
		aN = b2
		aO = b3
		aP = b4
		goto E
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = k7
	if k7 != 0 {
		aI = bW
		aJ = bX
		aK = bY
		aL = bZ
		aM = b1
		aN = b2
		aO = b3
		aP = b4
		goto E
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
	aI = bW
	aJ = bX
	aK = bY
	aL = bZ
	aM = b1
	aN = b2
	aO = b3
	aP = b4
E:
	if aN == 0 {
		goto F
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < k8 {
		goto F
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = k9
	if k9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
F:
	if aI == 0 {
		goto G
	}
	la = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < la {
		goto G
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = lb
	if lb != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
G:
	if aL == 0 {
		goto H
	}
	lc = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < lc {
		goto H
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ld
	if ld != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
H:
	if aO == 0 {
		goto I
	}
	le = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < le {
		goto I
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = lf
	if lf != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
I:
	if aP == 0 {
		goto J
	}
	lg = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < lg {
		goto J
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = lh
	if lh != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
J:
	if aM == 0 {
		goto K
	}
	li = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < li {
		goto K
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = lj
	if lj != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
K:
	if aK == 0 {
		goto L
	}
	lk = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < lk {
		goto L
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ll
	if ll != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
L:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if c4 == 0 {
		goto M
	}
	lm = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < lm {
		goto M
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = ln
	if ln != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
M:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if c5 == 0 {
		goto N
	}
	lo = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < lo {
		goto N
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = lp
	if lp != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
N:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if c6 == 0 {
		goto O
	}
	lq = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < lq {
		goto O
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = lr
	if lr != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
O:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if c7 == 0 {
		goto P
	}
	ls = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < ls {
		goto P
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = lt
	if lt != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
P:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if c8 == 0 {
		b5 = aJ
		goto k
	}
	lu = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < lu {
		b5 = aJ
		goto k
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = lv
	if lv != 0 {
		b5 = aJ
		goto k
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
	b5 = aJ
	goto k
V:
	switch l2 + -3 {
	case 0:
		dp = b6
		dq = 0
		goto ag
	case 1:
		fl = b6
		goto ah
	case 2:
		goto bN
	default:
		goto bv
	}
W:
	dm = 0
	lJ = m.G1
	lK = Fn6398(m, l3, l1+l2<<2, b+112, dm, b+144, l2, dg, lJ+7411, dm)
	a = m.M
	if lK < dm {
		goto r
	}
	fe = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if fe != 0 {
		bk = fe
		goto bO
	}
	lL = m.G11
	ff = *(*int32)(unsafe.Add(a, uint32(lL)))
	if 1073741823 < ff {
		goto bP
	}
	lM = m.G11
	*(*int32)(unsafe.Add(a, uint32(lM))) = ff + 1
bP:
	fg = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fg
	bk = fg
bO:
	fh = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if fh != 0 {
		bl = fh
		goto bQ
	}
	lN = m.G11
	fi = *(*int32)(unsafe.Add(a, uint32(lN)))
	if 1073741823 < fi {
		goto bR
	}
	lO = m.G11
	*(*int32)(unsafe.Add(a, uint32(lO))) = fi + 1
bR:
	fj = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fj
	bl = fj
bQ:
	if 2 < uint32(l2) {
		P = bl
		Q = bk
		goto e
	}
	lP = *(*int32)(unsafe.Add(a, uint32(b+144+l2<<2)))
	if lP != 0 {
		goto bS
	}
	e8 = l2
	goto w
X:
	dl = *(*int32)(unsafe.Add(a, uint32(l1)))
	fd = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < fd {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = fd + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dl
	goto W
Y:
	dk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < fc {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = fc + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dk
	goto X
Z:
	dj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fb = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < fb {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = fb + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dj
	goto Y
aa:
	di = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	fa = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < fa {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(di))) = fa + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = di
	goto Z
bu:
	dh = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	e9 = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < e9 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = e9 + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dh
	goto aa
bS:
	dn = l2 + 1
	if dn == 3 {
		P = bl
		Q = bk
		goto e
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(b+144+dn<<2)))
	if lQ == 0 {
		e8 = dn
		goto w
	}
	do = l2 + 2
	if do == 3 {
		P = bl
		Q = bk
		goto e
	}
	lR = *(*int32)(unsafe.Add(a, uint32(b+144+do<<2)))
	if lR == 0 {
		e8 = do
		goto w
	}
	P = bl
	Q = bk
	goto e
ag:
	dr = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fn = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < fn {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = fn + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < fo {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = fo + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(l1)))
	fp = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < fp {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = fp + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dt
	if dq != 0 {
		du = dq
		goto b1
	}
	lS = m.G11
	fq = *(*int32)(unsafe.Add(a, uint32(lS)))
	if 1073741823 < fq {
		goto b2
	}
	lT = m.G11
	*(*int32)(unsafe.Add(a, uint32(lT))) = fq + 1
b2:
	fr = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fr
	du = fr
b1:
	if dp != 0 {
		P = dp
		Q = du
		goto e
	}
	lU = m.G11
	fs = *(*int32)(unsafe.Add(a, uint32(lU)))
	if 1073741823 < fs {
		goto b3
	}
	lV = m.G11
	*(*int32)(unsafe.Add(a, uint32(lV))) = fs + 1
b3:
	ft = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ft
	P = ft
	Q = du
	goto e
ah:
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	fm = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < fm {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = fm + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b8
	dp = fl
	dq = b8
	goto ag
bN:
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	fk = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < fk {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = fk + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b7
	fl = b7
	goto ah
bw:
	fu = bm + 7675
	goto bx
by:
	fv = 3
	goto bz
bB:
	l7 = m.Env.PyObject_GetAttr(m, c, fx)
	a = m.M
	D = l7
	goto bC
x:
	bb = 0
	u = bb
	v = g
	w = bb
	x = bb
	y = fz
	z = bb
	A = e6
	B = bb
	C = bb
	goto b
m:
	bc = cU
	bd = cT
	be = 0
	bf = cV
	bg = c0
	bh = cW
	bV = cY
	bi = cX
	ax = cZ
	bj = cS
	goto l
ai:
	kV = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < kV {
		cS = cI
		cT = cJ
		cU = cK
		cV = cM
		cW = cN
		cX = cO
		cY = cP
		cZ = cQ
		c0 = cR
		goto m
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = kW
	if kW != 0 {
		cS = cI
		cT = cJ
		cU = cK
		cV = cM
		cW = cN
		cX = cO
		cY = cP
		cZ = cQ
		c0 = cR
		goto m
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
	cS = cI
	cT = cJ
	cU = cK
	cV = cM
	cW = cN
	cX = cO
	cY = cP
	cZ = cQ
	c0 = cR
	goto m
aj:
	if eZ == 0 {
		cS = eW
		cT = eX
		cU = eY
		cV = e0
		cW = e1
		cX = e2
		cY = e3
		cZ = e4
		c0 = e5
		goto m
	}
	cI = eW
	cJ = eX
	cK = eY
	cL = eZ
	cM = e0
	cN = e1
	cO = e2
	cP = e3
	cQ = e4
	cR = e5
	goto ai
Q:
	kT = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < kT {
		goto ak
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = kU
	if kU != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
ak:
	eW = eU
	eX = eN
	eY = eM
	eZ = eO
	e0 = eP
	e1 = eQ
	e2 = eS
	e3 = eR
	e4 = eT
	e5 = eV
	goto aj
n:
	X = 0
	if bS == X {
		eW = X
		eX = bN
		eY = X
		eZ = bO
		e0 = bP
		e1 = bQ
		e2 = X
		e3 = bR
		e4 = bT
		e5 = X
		goto aj
	}
	eM = X
	eN = bN
	eO = bO
	eP = bP
	eQ = bQ
	eR = bR
	bU = bS
	eS = X
	eT = bT
	eU = X
	eV = X
	goto Q
g:
	kR = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < kR {
		bN = aq
		bO = ar
		bP = as
		bQ = at
		bR = au
		bS = av
		bT = aw
		goto n
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = kS
	if kS != 0 {
		bN = aq
		bO = ar
		bP = as
		bQ = at
		bR = au
		bS = av
		bT = aw
		goto n
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	bN = aq
	bO = ar
	bP = as
	bQ = at
	bR = au
	bS = av
	bT = aw
	goto n
al:
	eL = 0
	if eE == eL {
		bN = eF
		bO = eG
		bP = eH
		bQ = eI
		bR = eJ
		bS = eK
		bT = eL
		goto n
	}
	ap = eE
	aq = eF
	ar = eG
	as = eH
	at = eI
	au = eJ
	av = eK
	aw = eL
	goto g
am:
	eD = 0
	eE = kP
	eF = g
	eG = eD
	eH = eD
	eI = eD
	eJ = 1210
	eK = kQ
	goto al
bD:
	fA = 0
	fB = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	if fB < fA {
		kP = D
		kQ = fA
		goto am
	}
	fC = fB
	goto bE
f:
	q = a8
	r = a9
	s = 0
	t = ba
	goto a
y:
	ms = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[252])))
	mt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(mt)+72))
	if fW == 0 {
		goto b6
	}
	mu = m.T0[fW].(func(*base.Module, int32, int32) int32)(m, c, fV)
	a = m.M
	Y = mu
b7:
	if Y != 0 {
		goto b8
	}
	e6 = 1232
	goto x
bF:
	mf = m.Env.PyObject_GetAttr(m, c, fF)
	a = m.M
	E = mf
	goto bG
bJ:
	fM = 0
	fN = m.Env.PyObject_IsTrue(m, R)
	a = m.M
	if fN < fM {
		kP = R
		kQ = fM
		goto am
	}
	fO = fN
	goto bK
bL:
	mq = m.G5
	mr = m.Env.PyObject_SetAttr(m, c, fR, mq)
	a = m.M
	fT = mr
	goto bM
b6:
	mv = m.Env.PyObject_GetAttr(m, c, fV)
	a = m.M
	Y = mv
	goto b7
b8:
	fX = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[253])))
	dy = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[254])))
	mx = *(*int32)(unsafe.Add(a, uint32(dy)+12))
	bn = m.Env.X_PyDict_GetItem_KnownHash(m, mw, dy, mx)
	a = m.M
	if bn == 0 {
		goto b9
	}
	fY = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fY {
		ay = bn
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = fY + 1
	ay = bn
an:
	f1 = 0
	f2 = Fn6411(m, Y, ay)
	a = m.M
	if f1 <= f2 {
		goto ca
	}
	dz = 0
	ap = Y
	aq = g
	ar = ay
	as = f1
	at = dz
	au = 1232
	av = dz
	aw = dz
	goto g
ao:
	bM = 0
	ap = Y
	aq = g
	ar = bM
	as = bM
	at = bM
	au = 1232
	av = bM
	aw = bM
	goto g
b9:
	fZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if fZ == 0 {
		goto cb
	}
	my = m.G15
	mz = *(*int32)(unsafe.Add(a, uint32(my)))
	mA = m.Env.PyErr_GivenExceptionMatches(m, fZ, mz)
	a = m.M
	if mA == 0 {
		goto ao
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cb:
	f0 = Fn6301(m, dy)
	a = m.M
	if f0 == 0 {
		goto ao
	}
	ay = f0
	goto an
ca:
	f3 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < f3 {
		goto ap
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = f4
	if f4 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ap:
	f5 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < f5 {
		goto aq
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = f6
	if f6 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aq:
	if f2 == 0 {
		goto cc
	}
	f7 = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[253])))
	dA = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[256])))
	mC = *(*int32)(unsafe.Add(a, uint32(dA)+12))
	bo = m.Env.X_PyDict_GetItem_KnownHash(m, mB, dA, mC)
	a = m.M
	if bo == 0 {
		goto cd
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < f8 {
		Z = bo
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = f8 + 1
	Z = bo
ar:
	mG = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[252])))
	mH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(mH)+76))
	if gc == 0 {
		goto ce
	}
	mI = m.T0[gc].(func(*base.Module, int32, int32, int32) int32)(m, c, gb, Z)
	a = m.M
	gd = mI
cf:
	ge = 0
	if ge <= gd {
		goto cg
	}
	ey = g
	ez = Z
	eA = ge
	eB = 1233
as:
	a7 = 0
	cI = a7
	cJ = ey
	cK = a7
	cL = ez
	cM = eA
	cN = a7
	cO = a7
	cP = eB
	cQ = a7
	cR = a7
	goto ai
at:
	kN = 0
	q = g
	r = kN
	s = kN
	t = kM
	goto a
au:
	kM = 1233
	goto at
o:
	a6 = 0
	eM = a6
	eN = cD
	eO = cE
	eP = a6
	eQ = a6
	eR = cF
	bU = cG
	eS = a6
	eT = cH
	eU = a6
	eV = a6
	goto Q
ch:
	gC = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < gC {
		goto av
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = gD
	if gD != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
av:
	mU = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[257])))
	mV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gF = *(*int32)(unsafe.Add(a, uint32(mV)+76))
	if gF == 0 {
		goto ci
	}
	mW = m.T0[gF].(func(*base.Module, int32, int32, int32) int32)(m, c, gE, b9)
	a = m.M
	gG = mW
cj:
	gH = 0
	if gH <= gG {
		goto ck
	}
	q = g
	r = gH
	s = 0
	t = 1240
	goto a
cc:
	mM = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[258])))
	T = Fn6279(m, mN)
	a = m.M
	if T != 0 {
		goto cl
	}
	kM = 1235
	goto at
cd:
	f9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f9 == 0 {
		goto cm
	}
	mD = m.G15
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	mF = m.Env.PyErr_GivenExceptionMatches(m, f9, mE)
	a = m.M
	if mF == 0 {
		goto au
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cm:
	ga = Fn6301(m, dA)
	a = m.M
	if ga == 0 {
		goto au
	}
	Z = ga
	goto ar
ce:
	mJ = m.Env.PyObject_SetAttr(m, c, gb, Z)
	a = m.M
	gd = mJ
	goto cf
cg:
	gf = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gf {
		goto aw
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gg
	if gg != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aw:
	gh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gh {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gh + 1
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b9
	mK = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	gi = 0
	ca = m.Env.PyObject_VectorcallMethod(m, mL, b+112, int32(-2147483646), gi)
	a = m.M
	gj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gj {
		goto ax
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gk
	if gk != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ax:
	if ca != 0 {
		goto ch
	}
	q = g
	r = gi
	s = 0
	t = 1237
	goto a
cl:
	mO = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[252])))
	mP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gm = *(*int32)(unsafe.Add(a, uint32(mP)+72))
	if gm == 0 {
		goto co
	}
	mQ = m.T0[gm].(func(*base.Module, int32, int32) int32)(m, c, gl)
	a = m.M
	az = mQ
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = az
	if az != 0 {
		goto cq
	}
	gn = 0
	cD = g
	cE = gn
	cF = 1235
	cG = T
	cH = gn
	goto o
co:
	mR = m.Env.PyObject_GetAttr(m, c, gl)
	a = m.M
	az = mR
	goto cp
cq:
	mS = *(*int32)(unsafe.Add(a, uint32(T)+4))
	mT = m.G21
	if mS == mT {
		goto cr
	}
	gt = b + 116
	dD = 0
	gu = -2147483647
	bp = T
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dD
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = az
	bq = Fn6282(m, bp, gt, gu, 0)
	a = m.M
	Fn6265(m, dD)
	a = m.M
	gv = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gv {
		goto ay
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = gw
	if gw != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ay:
	gx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = gx
	gy = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gy {
		goto az
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gz
	if gz != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
az:
	cb = 1235
	if bq == 0 {
		a8 = g
		a9 = gx
		ba = cb
		goto f
	}
	aR = 0
	Fn6335(m, bq, aR, aR, aR)
	a = m.M
	gA = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gA {
		a8 = g
		a9 = aR
		ba = cb
		goto f
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gB
	if gB != 0 {
		a8 = g
		a9 = aR
		ba = cb
		goto f
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	q = g
	r = aR
	s = 0
	t = cb
	goto a
cr:
	dB = *(*int32)(unsafe.Add(a, uint32(T)+8))
	dC = *(*int32)(unsafe.Add(a, uint32(T)+12))
	gp = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < gp {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = gp + 1
ct:
	gq = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < gq {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = gq + 1
cu:
	gr = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gr {
		goto aA
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gs
	if gs != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aA:
	gt = b + 112
	dD = dC
	gu = 2
	bp = dB
	goto cs
ci:
	mX = m.Env.PyObject_SetAttr(m, c, gE, b9)
	a = m.M
	gG = mX
	goto cj
ck:
	mY = m.G12
	if g == mY {
		goto aB
	}
	mZ = m.G11
	if g == mZ {
		goto aB
	}
	m0 = m.G5
	if g != m0 {
		goto cv
	}
aB:
	m1 = m.G12
	gK = base.B2i32(g == m1)
cw:
	if gK == 0 {
		goto cx
	}
	gL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gL {
		d = g
		goto cy
	}
	gM = gL + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = gM
	gP = g
	dF = gM
cz:
	if 1073741823 < dF {
		goto aC
	}
	gQ = dF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gQ
	if gQ != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aC:
	d = gP
cy:
	gR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gR {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gR + 1
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	m6 = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	cc = 0
	cd = m.Env.PyObject_VectorcallMethod(m, m7, b+112, int32(-2147483646), cc)
	a = m.M
	gS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gS {
		goto aD
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gT
	if gT != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aD:
	if cd != 0 {
		goto cB
	}
	q = d
	r = cc
	s = 0
	t = 1243
	goto a
cv:
	gI = 0
	gJ = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if gI <= gJ {
		gK = gJ
		goto cw
	}
	q = g
	r = gI
	s = 0
	t = 1242
	goto a
cx:
	m2 = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[261])))
	gN = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < gN {
		gO = dE
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(dE))) = gN + 1
	m3 = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[261])))
	gO = m4
cC:
	m5 = *(*int32)(unsafe.Add(a, uint32(g)))
	gP = gO
	dF = m5
	goto cz
cB:
	gU = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < gU {
		goto aE
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = gV
	if gV != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
aE:
	m8 = m.G1
	gW = 1245
	ce = m.Env.PyObject_Str(m, b9)
	a = m.M
	if ce == 0 {
		a8 = d
		a9 = cc
		ba = gW
		goto f
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[262])))
	na = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	nb = m.G20
	if na == nb {
		o = ce
		goto cD
	}
	gX = Fn6400(m, ce, m9)
	a = m.M
	if gX == 0 {
		a8 = d
		a9 = cc
		ba = gW
		goto f
	}
	o = gX
cD:
	nc = m.G1
	gY = 1245
	dG = 0
	cf = m.Env.PyObject_Str(m, d)
	a = m.M
	if cf == dG {
		ey = d
		ez = o
		eA = dG
		eB = gY
		goto as
	}
	nd = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[262])))
	ne = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	nf = m.G20
	if ne == nf {
		F = cf
		goto cE
	}
	gZ = Fn6400(m, cf, nd)
	a = m.M
	if gZ == 0 {
		ey = d
		ez = o
		eA = dG
		eB = gY
		goto as
	}
	F = gZ
cE:
	ng = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[263])))
	nh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g1 = *(*int32)(unsafe.Add(a, uint32(nh)+72))
	if g1 == 0 {
		goto cF
	}
	ni = m.T0[g1].(func(*base.Module, int32, int32) int32)(m, c, g0)
	a = m.M
	aA = ni
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = aA
	cg = 0
	dH = 1245
	if aA == cg {
		cD = d
		cE = o
		cF = dH
		cG = F
		cH = cg
		goto o
	}
	nk = m.G1
	ch = m.Env.PyObject_Str(m, aA)
	a = m.M
	if ch == 0 {
		cD = d
		cE = o
		cF = dH
		cG = F
		cH = cg
		goto o
	}
	nl = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[262])))
	nm = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	nn = m.G20
	if nm == nn {
		aa = ch
		goto cH
	}
	g2 = Fn6400(m, ch, nl)
	a = m.M
	if g2 == 0 {
		cD = d
		cE = o
		cF = dH
		cG = F
		cH = cg
		goto o
	}
	aa = g2
cH:
	g3 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < g3 {
		goto aF
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = g4
	if g4 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aF:
	no = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = o
	g6 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = F
	g7 = *(*int32)(unsafe.Add(a, uint32(F)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aa
	np = *(*int32)(unsafe.Add(a, uint32(o)+8))
	nq = *(*int32)(unsafe.Add(a, uint32(F)+8))
	nr = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	ci = 2
	dI = 25
	dJ = 31
	dK = 7
	g8 = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	f = Fn6401(m, b+112, 5, np+nq+nr+ci, g7<<(uint(dI)%32)>>(uint(dJ)%32)+int32(uint32(g7)>>(uint(ci)%32))&dK|(g6<<(uint(dI)%32)>>(uint(dJ)%32)+int32(uint32(g6)>>(uint(ci)%32))&dK)|(g8<<(uint(dI)%32)>>(uint(dJ)%32)+int32(uint32(g8)>>(uint(ci)%32))&dK))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	if f != 0 {
		goto cI
	}
	dL = 0
	ap = aa
	aq = d
	ar = o
	as = dL
	at = dL
	au = 1245
	av = F
	aw = dL
	goto g
cF:
	nj = m.Env.PyObject_GetAttr(m, c, g0)
	a = m.M
	aA = nj
	goto cG
cI:
	g9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < g9 {
		goto aG
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ha
	if ha != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aG:
	hb = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hb {
		goto aH
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hc
	if hc != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aH:
	hd = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hd {
		goto aI
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = he
	if he != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cj {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cj + 1
	if cj == 1073741823 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cj + 2
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = f
	ns = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c
	br = m.Env.PyObject_VectorcallMethod(m, nt, b+188, int32(-2147483646), int32(0))
	a = m.M
	hf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hf {
		goto aK
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hg
	if hg != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aK:
	if br == 0 {
		ck = 0
		ap = c
		aq = d
		ar = ck
		as = f
		at = ck
		au = 1247
		av = ck
		aw = ck
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = br
	nu = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c
	bs = m.Env.PyObject_VectorcallMethod(m, nv, b+188, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bs
	hh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hh {
		goto aL
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hi
	if hi != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aL:
	hj = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < hj {
		goto aM
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = hk
	if hk != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aM:
	hl = 0
	if bs == 0 {
		q = d
		r = f
		s = hl
		t = 1247
		goto a
	}
	hm = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < hm {
		goto aN
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = hn
	if hn != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
aN:
	nw = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[267])))
	nx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hp = *(*int32)(unsafe.Add(a, uint32(nx)+72))
	if hp == 0 {
		goto cJ
	}
	ny = m.T0[hp].(func(*base.Module, int32, int32) int32)(m, c, ho)
	a = m.M
	p = ny
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = p
	hq = 1249
	if p == 0 {
		q = d
		r = f
		s = hl
		t = hq
		goto a
	}
	nA = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[268])))
	if p != hr {
		goto cL
	}
	bt = 1
p:
	hv = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < hv {
		goto aO
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = hw
	if hw != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aO:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ab
	if bt == ab {
		a0 = ab
		a1 = ab
		a2 = ab
		a3 = ab
		a4 = ab
		a5 = ab
		goto q
	}
	nG = m.G12
	if Q == nG {
		goto aP
	}
	nH = m.G11
	if Q == nH {
		goto aP
	}
	nI = m.G5
	if Q != nI {
		goto cM
	}
aP:
	nJ = m.G12
	hz = base.B2i32(Q == nJ)
cN:
	aS = 0
	if hz != 0 {
		ah = aS
		ai = aS
		aj = aS
		ak = aS
		al = aS
		am = aS
		goto cO
	}
	nK = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[269])))
	hA = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < hA {
		ac = dM
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = hA + 1
	nL = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[269])))
	ac = nM
cP:
	hB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hB {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = hB + 1
cQ:
	hC = m.G1
	nN = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = nN
	nO = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d
	hD = 0
	S = m.Env.PyObject_VectorcallMethod(m, nO, b+188, int32(-2147483646), hD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = S
	hE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hE {
		goto aQ
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hF
	if hF != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aQ:
	hG = 1268
	if S == 0 {
		an = hD
		ao = hG
		goto d
	}
	nP = m.G12
	if S == nP {
		goto aR
	}
	nQ = m.G11
	if S == nQ {
		goto aR
	}
	nR = m.G5
	if S != nR {
		goto cR
	}
aR:
	nS = m.G12
	hJ = base.B2i32(S == nS)
cS:
	hK = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hK {
		goto aS
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = hL
	if hL != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aS:
	hM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = hM
	if hJ != 0 {
		goto cT
	}
	j = hM
	e = ac
cU:
	oj = m.G12
	if e == oj {
		goto aT
	}
	ok = m.G11
	if e == ok {
		goto aT
	}
	ol = m.G5
	if e != ol {
		goto cV
	}
aT:
	om = m.G12
	iz = base.B2i32(e == om)
cW:
	if iz == 0 {
		goto cX
	}
	bx = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn6293(m, bx, b+208, b+204, b+200)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = e
	iA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < iA {
		d5 = e
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = iA + 1
	on = *(*int32)(unsafe.Add(a, uint32(b)+212))
	d5 = on
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d5
	iB = m.G1
	oo = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = oo
	op = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[273])))
	iC = 0
	d6 = m.Env.PyObject_VectorcallMethod(m, op, b+188, int32(-2147483646), iC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d6
	Fn6265(m, d5)
	a = m.M
	if d6 == iC {
		goto cZ
	}
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cs
	oq = *(*int32)(unsafe.Add(a, uint32(b)+208))
	Fn6265(m, oq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cs
	or = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn6265(m, or)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cs
	os = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn6265(m, os)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cs
	ae = d6
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	iM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iM {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = iM + 1
c1:
	d8 = 1276
	oJ = m.G1
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[274])))
	af = Fn6279(m, oK)
	a = m.M
	if af == 0 {
		ew = ae
		ex = d8
		goto R
	}
	oL = *(*int32)(unsafe.Add(a, uint32(af)+4))
	oM = m.G21
	if oL == oM {
		goto c2
	}
	by = af
	iR = b + 192
	eb = 0
	iS = -2147483647
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = eb
	aW = Fn6282(m, by, iR, iS, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = aW
	Fn6265(m, eb)
	a = m.M
	iT = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < iT {
		goto aU
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = iU
	if iU != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
aU:
	if aW == 0 {
		ew = ae
		ex = d8
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aW
	iV = m.G1
	oN = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = oN
	oO = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c
	bz = m.Env.PyObject_VectorcallMethod(m, oO, b+188, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bz
	iW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iW {
		goto aV
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = iX
	if iX != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	iY = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < iY {
		goto aW
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = iZ
	if iZ != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aW:
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ec
	if bz == ec {
		H = j
		I = d
		J = ae
		K = f
		L = e
		N = d8
		O = ec
		goto c
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if i0 <= 1073741823 {
		goto c4
	}
	ed = 0
	aC = ae
	aD = ed
	aE = b + 216
	aF = ed
	aG = ed
h:
	*(*int32)(unsafe.Add(a, uint32(aE))) = 0
	ah = j
	ai = aC
	aj = aD
	ak = e
	al = aF
	am = aG
cO:
	p2 = m.G12
	if P == p2 {
		goto aX
	}
	p3 = m.G11
	if P == p3 {
		goto aX
	}
	p4 = m.G5
	if P != p4 {
		goto c5
	}
aX:
	p5 = m.G12
	kx = base.B2i32(P == p5)
c6:
	if kx != 0 {
		a0 = ah
		a1 = ai
		a2 = aj
		a3 = ak
		a4 = al
		a5 = am
		goto q
	}
	p6 = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(p6)+uint32(_consts[276])))
	p7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kz = *(*int32)(unsafe.Add(a, uint32(p7)+72))
	if kz == 0 {
		goto c7
	}
	p8 = m.T0[kz].(func(*base.Module, int32, int32) int32)(m, c, ky)
	a = m.M
	aH = p8
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aH
	kA = 1311
	if aH == 0 {
		u = ah
		v = d
		w = ai
		x = f
		y = aj
		z = ak
		A = kA
		B = al
		C = am
		goto b
	}
	et = 0
	qa = m.G1
	qb = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[277])))
	cC = Fn6336(m, aH, qb, et)
	a = m.M
	if cC == et {
		bc = ah
		bd = d
		be = ai
		bf = f
		bg = aj
		bh = ak
		bV = kA
		bi = al
		ax = et
		bj = am
		goto l
	}
	kB = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < kB {
		goto aY
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = kC
	if kC != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	kD = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < kD {
		a0 = ah
		a1 = ai
		a2 = aj
		a3 = ak
		a4 = al
		a5 = am
		goto q
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = kE
	if kE != 0 {
		a0 = ah
		a1 = ai
		a2 = aj
		a3 = ak
		a4 = al
		a5 = am
		goto q
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
	a0 = ah
	a1 = ai
	a2 = aj
	a3 = ak
	a4 = al
	a5 = am
q:
	kF = m.G5
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	if 1073741823 < kG {
		bW = a0
		bX = kF
		bY = d
		bZ = a1
		b0 = f
		b1 = a2
		b2 = a3
		b3 = a4
		b4 = a5
		goto af
	}
	kH = m.G5
	*(*int32)(unsafe.Add(a, uint32(kH))) = kG + 1
	bW = a0
	bX = kH
	bY = d
	bZ = a1
	b0 = f
	b1 = a2
	b2 = a3
	b3 = a4
	b4 = a5
	goto af
cJ:
	nz = m.Env.PyObject_GetAttr(m, c, ho)
	a = m.M
	p = nz
	goto cK
cL:
	hs = *(*int32)(unsafe.Add(a, uint32(p)+4))
	nB = m.G34
	if hs != nB {
		goto c9
	}
	nC = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if nC&-6 != 8 {
		bt = 0
		goto p
	}
	nF = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bt = base.B2i32(nF == 11)
	goto p
c9:
	nD = m.G33
	if hs == nD {
		qn = *(*float64)(unsafe.Add(a, uint32(p)+8))
		bt = base.F64_eq(qn, float64(11))
		goto p
	}
	ht = 0
	nE = m.Env.PyObject_RichCompare(m, p, hr, int32(2))
	a = m.M
	hu = Fn6417(m, nE)
	a = m.M
	if hu < ht {
		q = d
		r = f
		s = ht
		t = hq
		goto a
	}
	bt = hu
	goto p
d:
	kL = 0
	H = an
	I = d
	J = kL
	K = f
	L = ac
	N = ao
	O = kL
	goto c
i:
	kJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < kJ {
		goto aZ
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = kK
	if kK != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aZ:
	qc = Fn6302(m)
	a = m.M
	if qc != 0 {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bJ
	qd = m.G1
	qe = m.G24
	qf = *(*int32)(unsafe.Add(a, uint32(qe)))
	qg = m.Env.PyErr_Format(m, qf, qd+48057, b+64)
	a = m.M
da:
	eE = cp
	eF = d
	eG = bK
	eH = f
	eI = ac
	eJ = 1269
	eK = bL
	goto al
R:
	H = j
	I = d
	J = ew
	K = f
	L = e
	N = ex
	O = 0
	goto c
a0:
	bc = j
	bd = d
	be = 0
	bf = f
	bg = U
	bh = e
	bV = 1294
	bi = h
	ax = kI
	bj = k
	goto l
S:
	u = j
	v = d
	w = eu
	x = f
	y = W
	z = e
	A = ev
	B = h
	C = k
	goto b
a1:
	eu = 0
	ev = 1300
	goto S
cM:
	hx = 0
	hy = m.Env.PyObject_IsTrue(m, Q)
	a = m.M
	if hx <= hy {
		hz = hy
		goto cN
	}
	q = d
	r = f
	s = hx
	t = 1252
	goto a
cR:
	hH = 0
	hI = m.Env.PyObject_IsTrue(m, S)
	a = m.M
	if hI < hH {
		an = hH
		ao = hG
		goto d
	}
	hJ = hI
	goto cS
cT:
	aT = 1269
	nT = m.G1
	nU = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[278])))
	ad = Fn6279(m, nU)
	a = m.M
	if ad == 0 {
		an = 0
		ao = aT
		goto d
	}
	nV = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	nW = m.G21
	if nV == nW {
		goto db
	}
	bu = ad
	dP = 0
	hR = b + 192
	hS = -2147483647
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dP
	i = Fn6282(m, bu, hR, hS, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = i
	Fn6265(m, dP)
	a = m.M
	hT = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < hT {
		goto a2
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = hU
	if hU != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
a2:
	cl = 0
	if i == cl {
		an = cl
		ao = aT
		goto d
	}
	hV = *(*int32)(unsafe.Add(a, uint32(i)+4))
	nX = m.G31
	if hV == nX {
		goto dd
	}
	nY = m.G30
	if hV != nY {
		goto de
	}
	hW = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if hW != 5 {
		bv = hW
		goto a3
	}
	hX = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dQ = *(*int32)(unsafe.Add(a, uint32(hX)))
	hY = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < hY {
		dR = hX
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(dQ))) = hY + 1
	nZ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dR = nZ
df:
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+4))
	hZ = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < hZ {
		dT = dR
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(dS))) = hZ + 1
	n0 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dT = n0
dg:
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+8))
	h0 = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < h0 {
		dV = dT
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = h0 + 1
	n1 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dV = n1
dh:
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+12))
	h1 = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < h1 {
		h2 = dV
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(dW))) = h1 + 1
	n2 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	h2 = n2
di:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(h2)+16))
	h3 = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < h3 {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(dX))) = h3 + 1
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dX
	d1 = dQ
	d2 = dU
	d3 = dS
a4:
	ic = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ic {
		goto a5
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = id
	if id != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	cq = d1
	cr = d2
	io = d3
dk:
	ip = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ip {
		goto a6
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = iq
	if iq != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
a6:
	ir = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < ir {
		goto a7
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = is
	if is != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
a7:
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	it = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < it {
		goto a8
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = iu
	if iu != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	oi = *(*int32)(unsafe.Add(a, uint32(b)+212))
	iv = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < iv {
		goto a9
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = iw
	if iw != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	j = oi
	e = io
	goto cU
db:
	dN = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	dO = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	hN = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < hN {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(dO))) = hN + 1
dl:
	hO = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < hO {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(dN))) = hO + 1
dm:
	hP = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hP {
		goto ba
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = hQ
	if hQ != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ba:
	bu = dN
	dP = dO
	hR = b + 188
	hS = 2
	goto dc
de:
	n = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if n == 0 {
		an = cl
		ao = aT
		goto d
	}
	ie = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ie {
		goto bb
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ig
	if ig != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bb:
	ih = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ih
	oa = m.G1
	ob = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(ob)+112))
	cp = m.T0[aU].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if cp != 0 {
		goto dn
	}
	ii = 0
	bI = ii
	bJ = oa + 24961
	bK = ii
	bL = ih
	goto i
do:
	cm = *(*int32)(unsafe.Add(a, uint32(i)+16))
	h7 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < h7 {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = h7 + 1
dp:
	cn = *(*int32)(unsafe.Add(a, uint32(i)+20))
	h8 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < h8 {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = h8 + 1
dq:
	co = *(*int32)(unsafe.Add(a, uint32(i)+24))
	h9 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < h9 {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = h9 + 1
dr:
	dZ = *(*int32)(unsafe.Add(a, uint32(i)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dZ
	ia = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < ia {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(dZ))) = ia + 1
ds:
	d0 = *(*int32)(unsafe.Add(a, uint32(i)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = d0
	ib = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < ib {
		d1 = cm
		d2 = co
		d3 = cn
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(d0))) = ib + 1
	d1 = cm
	d2 = co
	d3 = cn
	goto a4
a3:
	if bv < 6 {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 5
	n3 = m.G1
	n4 = m.G24
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	n6 = m.Env.PyErr_Format(m, n5, n3+94881, b+32)
	a = m.M
	an = cl
	ao = aT
	goto d
dd:
	h4 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if h4 == 5 {
		goto do
	}
	bv = h4
	goto a3
dt:
	dY = 0
	if bv < dY {
		an = dY
		ao = aT
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bv
	h5 = m.G1
	if bv == 1 {
		goto du
	}
	h6 = 24961
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h5 + h6
	n7 = m.G24
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	n9 = m.Env.PyErr_Format(m, n8, h5+48057, b+48)
	a = m.M
	an = dY
	ao = aT
	goto d
du:
	h6 = 95378
	goto dv
dn:
	oc = m.G1
	ij = 0
	aV = m.T0[aU].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if aV == 0 {
		bI = 1
		bJ = oc + 95378
		bK = ij
		bL = 0
		goto i
	}
	od = m.G1
	bw = m.T0[aU].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if bw == 0 {
		bI = 2
		bJ = od + 24961
		bK = ij
		bL = aV
		goto i
	}
	oe = m.G1
	ik = m.T0[aU].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if ik == 0 {
		bI = 3
		bJ = oe + 24961
		bK = bw
		bL = aV
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ik
	of = m.G1
	il = m.T0[aU].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if il == 0 {
		bI = 4
		bJ = of + 24961
		bK = bw
		bL = aV
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = il
	og = m.T0[aU].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	oh = Fn6396(m, og, 5)
	a = m.M
	if !(0 <= oh) {
		ap = cp
		aq = d
		ar = bw
		as = f
		at = ac
		au = 1269
		av = aV
		aw = n
		goto g
	}
	im = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < im {
		goto bc
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = in
	if in != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bc:
	cq = cp
	cr = bw
	io = aV
	goto dk
cV:
	ix = 0
	iy = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if ix <= iy {
		iz = iy
		goto cW
	}
	H = j
	I = d
	J = ix
	K = f
	L = e
	N = 1271
	O = 0
	goto c
T:
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
	aC = en
	aD = eo
	aE = ep
	aF = eq
	aG = es
	goto h
cX:
	oP = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[279])))
	oQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i4 = *(*int32)(unsafe.Add(a, uint32(oQ)+72))
	if i4 == 0 {
		goto dw
	}
	oR = m.T0[i4].(func(*base.Module, int32, int32) int32)(m, c, i3)
	a = m.M
	G = oR
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = G
	i5 = 1278
	aX = 0
	if G == aX {
		ew = aX
		ex = i5
		goto R
	}
	oT = m.G12
	if G == oT {
		goto bd
	}
	oU = m.G11
	if G == oU {
		goto bd
	}
	oV = m.G5
	if G != oV {
		goto dy
	}
bd:
	oW = m.G12
	i8 = base.B2i32(G == oW)
dz:
	i9 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < i9 {
		goto be
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ja
	if ja != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
be:
	oX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(oX)+72))
	if i8 == 0 {
		goto dA
	}
	oY = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[279])))
	if ct == 0 {
		goto dB
	}
	oZ = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, c, jb)
	a = m.M
	bA = oZ
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bA
	if bA != 0 {
		goto dD
	}
	H = j
	I = d
	J = aX
	K = f
	L = e
	N = 1279
	O = 0
	goto c
cZ:
	ot = *(*int32)(unsafe.Add(a, uint32(b)+216))
	Fn6265(m, ot)
	a = m.M
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = d7
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = d7
	ou = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Fn6265(m, ou)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d7
	ov = m.G40
	ow = *(*int32)(unsafe.Add(a, uint32(ov)))
	ox = Fn6296(m, bx, ow)
	a = m.M
	if ox != 0 {
		goto dE
	}
	iJ = 1273
dF:
	oA = *(*int32)(unsafe.Add(a, uint32(b)+208))
	oB = *(*int32)(unsafe.Add(a, uint32(b)+204))
	oC = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn6297(m, bx, oA, oB, oC)
	a = m.M
	iK = 0
	H = j
	I = d
	J = iK
	K = f
	L = e
	N = iJ
	O = iK
	goto c
dG:
	oD = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Fn6265(m, oD)
	a = m.M
	iL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = iL
	oE = *(*int32)(unsafe.Add(a, uint32(b)+212))
	Fn6265(m, oE)
	a = m.M
	oF = *(*int32)(unsafe.Add(a, uint32(b)+216))
	Fn6265(m, oF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = iL
	oG = *(*int32)(unsafe.Add(a, uint32(b)+208))
	oH = *(*int32)(unsafe.Add(a, uint32(b)+204))
	oI = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn6297(m, bx, oG, oH, oI)
	a = m.M
	ae = iG
	goto c0
dE:
	iD = m.G1
	Fn6298(m, iD+7384, 1273, iD+1266)
	a = m.M
	Fn6399(m, bx, b+220, b+212, b+216)
	a = m.M
	iE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < iE {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = iE + 1
dH:
	iF = m.G1
	oy = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = oy
	oz = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = e
	iG = m.Env.PyObject_VectorcallMethod(m, oz, b+188, int32(-2147483646), int32(0))
	a = m.M
	iH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < iH {
		goto bf
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = iI
	if iI != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bf:
	if iG != 0 {
		goto dG
	}
	iJ = 1275
	goto dF
c2:
	d9 = *(*int32)(unsafe.Add(a, uint32(af)+8))
	ea = *(*int32)(unsafe.Add(a, uint32(af)+12))
	iN = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < iN {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(ea))) = iN + 1
dI:
	iO = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < iO {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = iO + 1
dJ:
	iP = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < iP {
		goto bg
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = iQ
	if iQ != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bg:
	by = d9
	iR = b + 188
	eb = ea
	iS = 2
	goto c3
c4:
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = i1
	i2 = b + 216
	aB = 0
	if i1 == aB {
		en = ae
		eo = aB
		ep = i2
		eq = aB
		er = bz
		es = aB
		goto T
	}
	aC = ae
	aD = aB
	aE = i2
	aF = aB
	aG = aB
	goto h
dw:
	oS = m.Env.PyObject_GetAttr(m, c, i3)
	a = m.M
	G = oS
	goto dx
dy:
	i6 = 0
	i7 = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	if i6 <= i7 {
		i8 = i7
		goto dz
	}
	H = j
	I = d
	J = 0
	K = f
	L = e
	N = i5
	O = i6
	goto c
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	bC = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn6293(m, bC, b+200, b+204, b+208)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = h
	jh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < jh {
		ee = h
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = jh + 1
	pc = *(*int32)(unsafe.Add(a, uint32(b)+220))
	ee = pc
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ee
	ji = m.G1
	pd = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = pd
	pe = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[273])))
	jj = 0
	pf = m.Env.PyObject_VectorcallMethod(m, pe, b+188, int32(-2147483646), jj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = pf
	Fn6265(m, ee)
	a = m.M
	jk = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if jk == jj {
		goto dL
	}
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cw
	pg = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn6265(m, pg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cw
	ph = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn6265(m, ph)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cw
	pi = *(*int32)(unsafe.Add(a, uint32(b)+208))
	Fn6265(m, pi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cw
	aY = jk
dM:
	js = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < js {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = js + 1
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aY
	py = m.G1
	pz = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c
	jt = 0
	U = m.Env.PyObject_VectorcallMethod(m, pz, b+188, int32(-2147483646), jt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = U
	ju = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ju {
		goto bi
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = jv
	if jv != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	if U != 0 {
		goto dO
	}
	u = j
	v = d
	w = jt
	x = f
	y = aY
	z = e
	A = 1292
	B = h
	C = k
	goto b
dA:
	o5 = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[282])))
	if ct == 0 {
		goto dP
	}
	o6 = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, c, je)
	a = m.M
	bB = o6
dQ:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bB
	if bB != 0 {
		goto dR
	}
	H = j
	I = d
	J = aX
	K = f
	L = e
	N = 1282
	O = 0
	goto c
dB:
	o0 = m.Env.PyObject_GetAttr(m, c, jb)
	a = m.M
	bA = o0
	goto dC
dD:
	o1 = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[283])))
	o2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jd = *(*int32)(unsafe.Add(a, uint32(o2)+72))
	if jd == 0 {
		goto dS
	}
	o3 = m.T0[jd].(func(*base.Module, int32, int32) int32)(m, c, jc)
	a = m.M
	cu = o3
dT:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cu
	if cu != 0 {
		h = bA
		k = cu
		goto bh
	}
	H = j
	I = d
	J = aX
	K = f
	L = e
	N = 1280
	O = bA
	goto c
dS:
	o4 = m.Env.PyObject_GetAttr(m, c, jc)
	a = m.M
	cu = o4
	goto dT
dP:
	o7 = m.Env.PyObject_GetAttr(m, c, je)
	a = m.M
	bB = o7
	goto dQ
dR:
	o8 = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[284])))
	o9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jg = *(*int32)(unsafe.Add(a, uint32(o9)+72))
	if jg == 0 {
		goto dU
	}
	pa = m.T0[jg].(func(*base.Module, int32, int32) int32)(m, c, jf)
	a = m.M
	cv = pa
dV:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cv
	if cv != 0 {
		h = bB
		k = cv
		goto bh
	}
	H = j
	I = d
	J = aX
	K = f
	L = e
	N = 1283
	O = bB
	goto c
dU:
	pb = m.Env.PyObject_GetAttr(m, c, jf)
	a = m.M
	cv = pb
	goto dV
dL:
	pj = *(*int32)(unsafe.Add(a, uint32(b)+212))
	Fn6265(m, pj)
	a = m.M
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ef
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ef
	pk = m.G40
	pl = *(*int32)(unsafe.Add(a, uint32(pk)))
	pm = Fn6296(m, bC, pl)
	a = m.M
	if pm != 0 {
		goto dW
	}
	jr = 1286
dX:
	pp = *(*int32)(unsafe.Add(a, uint32(b)+200))
	pq = *(*int32)(unsafe.Add(a, uint32(b)+204))
	pr = *(*int32)(unsafe.Add(a, uint32(b)+208))
	Fn6297(m, bC, pp, pq, pr)
	a = m.M
	u = j
	v = d
	w = ef
	x = f
	y = 0
	z = e
	A = jr
	B = h
	C = k
	goto b
dY:
	ps = *(*int32)(unsafe.Add(a, uint32(b)+216))
	Fn6265(m, ps)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	pt = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Fn6265(m, pt)
	a = m.M
	pu = *(*int32)(unsafe.Add(a, uint32(b)+212))
	Fn6265(m, pu)
	a = m.M
	pv = *(*int32)(unsafe.Add(a, uint32(b)+200))
	pw = *(*int32)(unsafe.Add(a, uint32(b)+204))
	px = *(*int32)(unsafe.Add(a, uint32(b)+208))
	Fn6297(m, bC, pv, pw, px)
	a = m.M
	aY = jo
	goto dM
dW:
	jl = m.G1
	Fn6298(m, jl+7384, 1286, jl+1266)
	a = m.M
	Fn6399(m, bC, b+216, b+220, b+212)
	a = m.M
	jm = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < jm {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = jm + 1
dZ:
	jn = m.G1
	pn = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = pn
	po = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = h
	jo = m.Env.PyObject_VectorcallMethod(m, po, b+188, int32(-2147483646), int32(0))
	a = m.M
	jp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < jp {
		goto bj
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = jq
	if jq != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bj:
	if jo != 0 {
		goto dY
	}
	jr = 1288
	goto dX
dO:
	jw = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < jw {
		goto bk
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = jx
	if jx != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bk:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cx
	pA = m.G1
	pB = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[285])))
	jy = m.Env.PySequence_Contains(m, h, pB)
	a = m.M
	if !(cx <= jy) {
		u = j
		v = d
		w = cx
		x = f
		y = U
		z = e
		A = 1293
		B = h
		C = k
		goto b
	}
	if jy == 1 {
		goto d0
	}
	l = U
U:
	pG = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[286])))
	pH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jL = *(*int32)(unsafe.Add(a, uint32(pH)+72))
	if jL == 0 {
		goto d1
	}
	pI = m.T0[jL].(func(*base.Module, int32, int32) int32)(m, c, jK)
	a = m.M
	cz = pI
d2:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cz
	jM = 1296
	if cz == 0 {
		u = j
		v = d
		w = cx
		x = f
		y = l
		z = e
		A = jM
		B = h
		C = k
		goto b
	}
	jN = 0
	jO = Fn6411(m, k, cz)
	a = m.M
	if jO < jN {
		u = j
		v = d
		w = jN
		x = f
		y = l
		z = e
		A = jM
		B = h
		C = k
		goto b
	}
	ek = *(*int32)(unsafe.Add(a, uint32(b)+212))
	jP = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < jP {
		goto bl
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = jQ
	if jQ != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
bl:
	if jO == 0 {
		goto d3
	}
	jR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jR {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = jR + 1
d4:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = l
	jS = m.G1
	pK = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = pK
	pL = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c
	jT = 0
	bF = m.Env.PyObject_VectorcallMethod(m, pL, b+188, int32(-2147483645), jT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bF
	jU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jU {
		goto bm
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = jV
	if jV != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	if bF != 0 {
		goto d5
	}
	u = j
	v = d
	w = jT
	x = f
	y = l
	z = e
	A = 1297
	B = h
	C = k
	goto b
d0:
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = eg
	pC = m.G1
	pD = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[274])))
	V = Fn6279(m, pD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = V
	if V == eg {
		kI = eg
		goto a0
	}
	pE = *(*int32)(unsafe.Add(a, uint32(V)+4))
	pF = m.G21
	if pE == pF {
		goto d6
	}
	jD = b + 192
	bD = V
	ei = 0
	jE = -2147483647
d7:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ei
	jF = 0
	bE = Fn6282(m, bD, jD, jE, jF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bE
	Fn6265(m, ei)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = jF
	jG = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < jG {
		goto bn
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = jH
	if jH != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
bn:
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ej
	if bE == ej {
		kI = ej
		goto a0
	}
	jI = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < jI {
		l = bE
		goto U
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = jJ
	if jJ != 0 {
		l = bE
		goto U
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	l = bE
	goto U
d6:
	cy = *(*int32)(unsafe.Add(a, uint32(V)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(V)+12))
	jz = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < jz {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(eh))) = jz + 1
d8:
	jA = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < jA {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = jA + 1
d9:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cy
	jB = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < jB {
		goto bo
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = jC
	if jC != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bo:
	jD = b + 188
	bD = cy
	ei = eh
	jE = 2
	goto d7
d1:
	pJ = m.Env.PyObject_GetAttr(m, c, jK)
	a = m.M
	cz = pJ
	goto d2
d3:
	jZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < jZ {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = jZ + 1
ea:
	j0 = m.G1
	pM = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = pM
	pN = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = l
	j1 = 0
	W = m.Env.PyObject_VectorcallMethod(m, pN, b+188, int32(-2147483646), j1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = W
	j2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < j2 {
		goto bp
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = j3
	if j3 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	if W != 0 {
		goto eb
	}
	u = j
	v = d
	w = j1
	x = f
	y = l
	z = e
	A = 1299
	B = h
	C = k
	goto b
d5:
	jW = *(*int32)(unsafe.Add(a, uint32(bF)))
	if !(jW <= 1073741823) {
		aC = 0
		aD = l
		aE = b + 212
		aF = h
		aG = k
		goto h
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = jX
	jY = b + 212
	el = 0
	if jX == el {
		en = el
		eo = l
		ep = jY
		eq = h
		er = bF
		es = k
		goto T
	}
	aC = el
	aD = l
	aE = jY
	aF = h
	aG = k
	goto h
eb:
	j4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < j4 {
		goto bq
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = j5
	if j5 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = c
	j6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j6 {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j6 + 1
ec:
	pO = m.G1
	cA = m.Env.PyObject_Str(m, W)
	a = m.M
	if cA == 0 {
		j7 = 0
		*(*int32)(unsafe.Add(a, uint32(b)+220)) = j7
		u = j
		v = d
		w = j7
		x = f
		y = W
		z = e
		A = 1300
		B = h
		C = k
		goto b
	}
	pP = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[262])))
	pQ = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	pR = m.G20
	if pQ != pR {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cA
ee:
	pS = m.G1
	j9 = 1300
	em = 0
	cB = m.Env.PyObject_Str(m, k)
	a = m.M
	if cB == em {
		eu = em
		ev = j9
		goto S
	}
	pT = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[262])))
	pU = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	pV = m.G20
	if pU == pV {
		ag = cB
		goto ef
	}
	ka = Fn6400(m, cB, pT)
	a = m.M
	if ka == 0 {
		eu = em
		ev = j9
		goto S
	}
	ag = ka
ef:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aZ
	pW = m.G1
	pX = *(*int32)(unsafe.Add(a, uint32(pW)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = pX
	kb = *(*int32)(unsafe.Add(a, uint32(aZ)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ag
	pY = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	pZ = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	kc = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	kd = 25
	ke = 31
	kf = 2
	kg = 7
	bG = Fn6401(m, b+188, 3, pY+pZ+1, kc<<(uint(kd)%32)>>(uint(ke)%32)+int32(uint32(kc)>>(uint(kf)%32))&kg|(kb<<(uint(kd)%32)>>(uint(ke)%32)+int32(uint32(kb)>>(uint(kf)%32))&kg))
	a = m.M
	if bG != 0 {
		goto eg
	}
	kh = 0
	eM = j
	eN = d
	eO = kh
	eP = f
	eQ = e
	eR = 1300
	bU = ag
	eS = h
	eT = kh
	eU = k
	eV = W
	goto Q
ed:
	j8 = Fn6400(m, cA, pP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = j8
	if j8 == 0 {
		goto a1
	}
	goto ee
eg:
	ki = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ki {
		goto br
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = kj
	if kj != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
br:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	kk = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < kk {
		goto bs
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = kl
	if kl != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bs:
	km = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = km
	kn = m.G1
	p0 = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = p0
	p1 = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bG
	ko = 0
	bH = m.Env.PyObject_VectorcallMethod(m, p1, b+176, int32(-2147483645), ko)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bH
	Fn6265(m, km)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ko
	kp = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < kp {
		goto bt
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = kq
	if kq != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
bt:
	if bH == 0 {
		goto a1
	}
	kr = *(*int32)(unsafe.Add(a, uint32(bH)))
	if !(kr <= 1073741823) {
		aC = 0
		aD = W
		aE = b + 212
		aF = h
		aG = k
		goto h
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = ks
	kt = b + 212
	ku = 0
	if ks != 0 {
		aC = ku
		aD = W
		aE = kt
		aF = h
		aG = k
		goto h
	}
	en = ku
	eo = W
	ep = kt
	eq = h
	er = bH
	es = k
	goto T
c5:
	kv = 0
	kw = m.Env.PyObject_IsTrue(m, P)
	a = m.M
	if kv <= kw {
		kx = kw
		goto c6
	}
	bc = ah
	bd = d
	be = ai
	bf = f
	bg = aj
	bh = ak
	bV = 1310
	bi = al
	ax = kv
	bj = am
	goto l
c7:
	p9 = m.Env.PyObject_GetAttr(m, c, ky)
	a = m.M
	aH = p9
	goto c8
}
func Fn9175(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	a = Fn9176(m)
	return a
}
func Fn9445(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fT, b, cb, fU, aH, cc, a9, cd, ba, ce, fV, fW, bb, cf, bc, cg int32
	var aI, fX, fY, fZ, f0, f1, ch, bd, be, ci, f2, cj, ck, bf, T, U int32
	var f3, f4, f5, f6, cl, bg, c, cm, cn, aJ, co, f7, cp, cq, al, f8 int32
	var f9, cr, cs, ct, cu, cv, cw, d, cx, cy, cz, ga, bh, gb, am, cA int32
	var cB, gc, gd, ge, cC, bi, cD, t, gf, aK, gg, gh, gi, gj, gk, cE int32
	var cF, cG, cH, an, bj, cI, gl, gm, gn, gp, gq, cJ, cK, cL, bk, cM int32
	var bl, V, cN, gr, cO, cP, cQ, bm, gs, gt, z, bn, gu, cR, gv, cS int32
	var gw, gx, u, cT, cU, bo, gy, gz, gA, gB, cV, bp, cW, cX, bq, cY int32
	var cZ, c0, c1, gC, aL, gD, gE, br, bs, c2, c3, c4, c5, ao, bt, c6 int32
	var c7, gF, gG, gH, gI, bu, c8, c9, bv, da, db, aM, dc, dd, bw, de int32
	var df, j, dg, gJ, gK, gL, bx, gM, dh, aN, di, by, gN, gO, W, bz int32
	var dj, dk, dl, dm, ap, i, dn, gP, gQ, do, dp, dq, gR, aO, bA, dr int32
	var aP, ds, gS, gT, X, dt, du, dv, k, dw, gU, dx, gV, gW, gX, gY int32
	var gZ, g0, A, dy, dz, dA, bB, bC, Y, Z, aa, g1, g2, g3, e, dB int32
	var aQ, g4, g5, g6, g7, dC, dD, dE, dF, dG, dH, g8, g9, B, ha, dI int32
	var hb, dJ, hc, hd, v, dK, dL, he, hf, aR, bD, dM, dN, dO, dP, aq int32
	var dQ, dR, dS, hg, hh, hi, hj, dT, dU, aS, dV, dW, hk, hl, hm, hn int32
	var C, ho, dX, hp, dY, hq, hr, w, dZ, d0, d1, hs, ht, ar, as, d2 int32
	var d3, bE, bF, d4, d5, aT, N, at, aU, hu, hv, hw, d6, d7, d8, hx int32
	var au, d9, ea, eb, hy, hz, D, hA, hB, bG, bH, ec, ed, ee, ef, eg int32
	var av, bI, eh, l, ei, ej, hC, hD, hE, hF, ek, el, em, en, eo, hG int32
	var hH, ep, eq, bJ, hI, bK, er, es, et, E, hJ, hK, F, hL, hM, bL int32
	var bM, eu, ev, ew, ex, aw, bN, ey, ez, hN, bO, eA, eB, hO, bP, eC int32
	var eD, eE, eF, bQ, bR, eG, hP, hQ, n, hR, hS, hT, hU, eH, eI, eJ int32
	var eK, eL, bS, eM, hV, hW, G, hX, hY, bT, bU, eN, eO, eP, eQ, eR int32
	var ax, bV, eS, aV, eT, eU, eV, eW, eX, hZ, h0, H, bW, h1, eY, h2 int32
	var eZ, h3, h4, x, e0, e1, e2, h5, h6, bX, bY, e3, e4, e5, e6, e7 int32
	var ay, bZ, e8, h7, h8, h9, aW, e9, fa, b0, fb, fc, b1, ia, ib, I int32
	var ic, id, b2, b3, fd, fe, ff, fg, az, fh, b4, fi, o, fj, fk, b5 int32
	var ie, ig, ih, ii, fl, fm, fn, fo, fp, ij, ik, fq, fr, fs, ft, fu int32
	var aA, aB, O, P, Q, ab, b6, f, g, h, p, q, r, s, fv, fw int32
	var fx, fy, fz, fA, ac, ad, aC, ae, aD, aE, af, R, il, im, fB, in int32
	var aX, b7, aY, aZ, a0, a1, b8, fC, ag, ah, ai, J, K, fD, fE, fF int32
	var fG, aj, S, ak, io, a2, b9, ca, a3, fH, L, y, fI, fJ, a4, fK int32
	var fL, a5, fM, fN, aF, a6, ip, iq, ir, a7, fO, fP, a8, fQ, fR, fS int32
	var aG int32
	var is int64
	_, _, _, _ = fZ, f8, gX, ir
	fT = m.G0
	b = fT - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	cb = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fU
	is = *(*int64)(unsafe.Add(a, uint32(cb)+uint32(_consts[289])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = is
	if l3 == 0 {
		goto B
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aH < 0 {
		goto i
	}
	if aH == 0 {
		goto B
	}
	cc = l1 + l2<<2
	switch l2 {
	case 0:
		goto aF
	case 1:
		goto C
	case 2:
		goto aG
	default:
	}
aH:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aI + 52195
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aI + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aI + 24961
	fX = m.G10
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	fZ = m.Env.PyErr_Format(m, fY, aI+94797, b+16)
	a = m.M
j:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if a8 == 0 {
		goto p
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fQ {
		goto p
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fR
	if fR != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
p:
	fS = m.G1
	Fn9351(m, fS+52170, 41, fS+3646)
	a = m.M
	aG = 0
k:
	m.G0 = b + 128
	return aG
i:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a7 == 0 {
		goto j
	}
	fO = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fO {
		goto j
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fP
	if fP != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	goto j
e:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	a6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a6 + 52195
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a6 + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a6 + 24961
	ip = m.G10
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ir = m.Env.PyErr_Format(m, iq, a6+94797, b+48)
	a = m.M
	goto i
aI:
	aF = T + 2
	goto e
aJ:
	aF = T + 3
	goto e
l:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cm
	cn = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[290])))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[291])))
	if co < 1 {
		goto D
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(aJ)+16))
	if f7 != 12 {
		goto D
	}
	cp = m.G1
	cq = co + -1
	*(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[291]))) = cq
	al = *(*int32)(unsafe.Add(a, uint32(cp+917684+cq<<2)+808))
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(al))) = 0
	f8 = m.Env.PyObject_Init(m, al, aJ)
	a = m.M
	m.Env.PyObject_GC_Track(m, al)
	a = m.M
	d = al
aK:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bg
	cx = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cx {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = cx + 1
aL:
	cy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cy {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cy + 1
aM:
	cz = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[292])))
	bh = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[293])))
	gb = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, ga, bh, gb)
	a = m.M
	if am == 0 {
		goto aN
	}
	cA = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cA {
		t = am
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = cA + 1
	t = am
E:
	gf = m.Env.PyObject_IsInstance(m, c, t)
	a = m.M
	if gf != 0 {
		goto q
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gg = m.G43
	if aK == gg {
		goto q
	}
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+87)))
	if gh&1 != 0 {
		goto q
	}
	gi = m.G33
	if aK != gi {
		goto aO
	}
	cE = 0
aP:
	cF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cF {
		goto F
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cG
	if cG != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
F:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cH
	if cE == cH {
		goto G
	}
	an = d + 8
	bj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(bj)+84))
	if cI&268435456 != 0 {
		goto r
	}
	gl = m.G36
	if bj == gl {
		goto r
	}
	if cI&134217728 != 0 {
		goto r
	}
	gm = m.G36
	gn = m.Env.PyType_IsSubtype(m, bj, gm)
	a = m.M
	if gn == 0 {
		goto aQ
	}
r:
	gp = *(*int32)(unsafe.Add(a, uint32(an)))
	gq = m.G5
	if gp != gq {
		goto aR
	}
	j = c
H:
	dg = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gJ = m.G36
	if dg == gJ {
		goto aS
	}
	gK = m.G36
	gL = m.Env.PyType_IsSubtype(m, dg, gK)
	a = m.M
	if gL == 0 {
		goto aT
	}
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bx
	gM = m.G35
	dh = Fn9344(m, gM, b+84, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bx
	if dh != 0 {
		by = dh
		goto s
	}
	aN = 0
	ac = d
	ad = j
	aC = bx
	ae = aN
	aD = 65
	aE = aN
	af = aN
	R = aN
m:
	il = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn9332(m, il)
	a = m.M
	Fn9332(m, aE)
	a = m.M
	im = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn9332(m, im)
	a = m.M
	Fn9332(m, aC)
	a = m.M
	fB = m.G1
	Fn9351(m, fB+52170, aD, fB+3646)
	a = m.M
	if R != 0 {
		goto aU
	}
	ag = ac
	ah = ad
	ai = 0
	J = ae
	K = af
n:
	if K == 0 {
		goto t
	}
	fD = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fD {
		goto t
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fE
	if fE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
t:
	if J == 0 {
		goto u
	}
	fF = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fF {
		goto u
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fG
	if fG != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
u:
	if ah == 0 {
		L = ag
		y = ai
		goto f
	}
	aj = ag
	S = ah
	ak = ai
g:
	io = *(*int32)(unsafe.Add(a, uint32(S)))
	a2 = aj
	b9 = io
	ca = S
	a3 = ak
aV:
	if 1073741823 < b9 {
		L = a2
		y = a3
		goto f
	}
	fH = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = fH
	if fH != 0 {
		L = a2
		y = a3
		goto f
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
	L = a2
	y = a3
f:
	fI = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fI {
		goto I
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fJ
	if fJ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
I:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a4 == 0 {
		goto v
	}
	fK = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fK {
		goto v
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fL
	if fL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
v:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if a5 == 0 {
		aG = y
		goto k
	}
	fM = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fM {
		aG = y
		goto k
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fN
	if fN != 0 {
		aG = y
		goto k
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	aG = y
	goto k
J:
	ch = (2 - l2) & 3
	if ch == 0 {
		bf = l2
		goto aW
	}
	bd = l2
	be = b + 72 + l2<<2
	ci = ch
aX:
	f2 = *(*int32)(unsafe.Add(a, uint32(be)))
	if f2 == 0 {
		aF = bd
		goto e
	}
	cj = bd + 1
	ck = ci + -1
	if ck != 0 {
		bd = cj
		be = be + 4
		ci = ck
		goto aX
	}
	bf = cj
aW:
	if uint32(l2+1) < 3 {
		goto l
	}
	T = bf
	U = b + 72 + bf<<2
aY:
	f3 = *(*int32)(unsafe.Add(a, uint32(U)))
	if f3 == 0 {
		aF = T
		goto e
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(U+4)))
	if f4 != 0 {
		goto aZ
	}
	aF = T + 1
	goto e
aF:
	f0 = m.G1
	f1 = Fn9438(m, l3, cc, b+80, b+72, l2, aH, f0+52195)
	a = m.M
	if f1 < 0 {
		goto i
	}
	goto J
B:
	if l2 != 2 {
		goto aH
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l1)))
	cf = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cf {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cf + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < cg {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = cg + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bc
	goto l
C:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)))
	ce = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ce {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = ce + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ba
	fV = m.G1
	fW = Fn9438(m, l3, cc, b+80, b+72, l2, aH, fV+52195)
	a = m.M
	if fW < 0 {
		goto i
	}
	if 1 < uint32(l2) {
		goto l
	}
	goto J
aG:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cd {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cd + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a9
	goto C
aZ:
	f5 = *(*int32)(unsafe.Add(a, uint32(U+8)))
	if f5 == 0 {
		goto aI
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(U+12)))
	if f6 == 0 {
		goto aJ
	}
	cl = T + 4
	if cl != 2 {
		T = cl
		U = U + 16
		goto aY
	}
	goto l
K:
	if 1073741823 < b7 {
		ag = aX
		ah = aY
		ai = aZ
		J = a0
		K = a1
		goto n
	}
	fC = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = fC
	if fC != 0 {
		ag = aX
		ah = aY
		ai = aZ
		J = a0
		K = a1
		goto n
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
	ag = aX
	ah = aY
	ai = aZ
	J = a0
	K = a1
	goto n
L:
	fA = 0
	ac = fv
	ad = c
	aC = fw
	ae = fx
	aD = fy
	aE = fz
	af = fA
	R = fA
	goto m
b:
	fv = p
	fw = q
	fx = 0
	fy = r
	fz = s
	goto L
a:
	p = f
	q = g
	r = h
	s = 0
	goto b
D:
	f9 = *(*int32)(unsafe.Add(a, uint32(aJ)+152))
	cr = m.T0[f9].(func(*base.Module, int32, int32) int32)(m, aJ, 0)
	a = m.M
	if cr != 0 {
		d = cr
		goto aK
	}
	cs = 0
	ct = 41
	cu = m.G5
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < cv {
		f = cu
		g = cs
		h = ct
		goto a
	}
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(cw))) = cv + 1
	p = cw
	q = cs
	r = ct
	s = 0
	goto b
aN:
	cB = m.Env.PyErr_Occurred(m)
	a = m.M
	if cB == 0 {
		goto M
	}
	gc = m.G15
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = m.Env.PyErr_GivenExceptionMatches(m, cB, gd)
	a = m.M
	if ge != 0 {
		goto a4
	}
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cC
	cD = cC
a5:
	p = d
	q = cD
	r = 55
	s = 0
	goto b
M:
	bi = Fn9354(m, bh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bi
	if bi != 0 {
		t = bi
		goto E
	}
	cD = 0
	goto a5
a4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(c))) = b6
	a2 = d
	b9 = b6
	ca = c
	a3 = c
	goto aV
aQ:
	gN = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[294])))
	W = Fn9343(m, gO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = W
	bz = 0
	dj = 66
	if W == bz {
		f = d
		g = bz
		h = dj
		goto a
	}
	dk = m.Env.PyObject_IsInstance(m, c, W)
	a = m.M
	if dk == -1 {
		f = d
		g = bz
		h = dj
		goto a
	}
	dl = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dl {
		goto O
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dm
	if dm != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
O:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ap
	if dk == ap {
		goto a6
	}
	i = Fn9448(m, d, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = i
	dn = 67
	if i == 0 {
		ab = dn
		goto d
	}
	gP = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gQ = m.G31
	if gP != gQ {
		goto a7
	}
	do = *(*int32)(unsafe.Add(a, uint32(i)))
	if do <= 1073741823 {
		goto a8
	}
	aP = i
w:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	aj = d
	S = c
	ak = aP
	goto g
aR:
	bk = m.Env.PyObject_Size(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bk
	cM = 0
	bl = 58
	if bk == -1 {
		f = d
		g = cM
		h = bl
		goto a
	}
	V = m.Env.PyLong_FromSsize_t(m, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = V
	if V == 0 {
		f = d
		g = cM
		h = bl
		goto a
	}
	cN = 0
	gr = *(*int32)(unsafe.Add(a, uint32(an)))
	cO = Fn9446(m, V, gr)
	a = m.M
	if cO < cN {
		f = d
		g = cN
		h = bl
		goto a
	}
	cP = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cP {
		goto P
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cQ
	if cQ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
P:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bm
	if cO != 0 {
		goto a9
	}
	j = c
	goto H
G:
	cL = *(*int32)(unsafe.Add(a, uint32(c)))
	if cL <= 1073741823 {
		goto ba
	}
	L = d
	y = c
	goto f
q:
	cJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cJ {
		goto Q
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cK
	if cK != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	goto G
aO:
	gj = m.G33
	gk = m.Env.PyType_IsSubtype(m, aK, gj)
	a = m.M
	cE = base.B2i32(gk == 0)
	goto aP
ba:
	b6 = cL + 1
	goto N
a9:
	gs = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[295])))
	z = Fn9343(m, gt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = z
	bn = 59
	if z == 0 {
		f = d
		g = bm
		h = bn
		goto a
	}
	gu = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[296])))
	gv = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(gv)+72))
	if cS == 0 {
		goto bb
	}
	gw = m.T0[cS].(func(*base.Module, int32, int32) int32)(m, z, cR)
	a = m.M
	u = gw
bc:
	if u == 0 {
		f = d
		g = bm
		h = bn
		goto a
	}
	cT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cT {
		goto R
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cU
	if cU != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
R:
	bo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gy = *(*int32)(unsafe.Add(a, uint32(bo)+84))
	gz = m.G36
	if bo == gz {
		goto S
	}
	if gy&134217728 != 0 {
		goto S
	}
	gA = m.G36
	gB = m.Env.PyType_IsSubtype(m, bo, gA)
	a = m.M
	if gB == 0 {
		goto bd
	}
S:
	cV = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[297])))
	cW = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741824 <= cW {
		aL = bp
		goto T
	}
	cZ = bp
	c0 = cW
	c1 = cV + 917900
be:
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c0 + 1
	gC = *(*int32)(unsafe.Add(a, uint32(c1)))
	aL = gC
T:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aL
	gD = *(*int32)(unsafe.Add(a, uint32(u)+4))
	gE = m.G21
	if gD == gE {
		goto bf
	}
	ao = u
	bt = 0
	c6 = b + 80 | 4
	c7 = -2147483645
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bt
	gF = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gH
	gI = Fn9344(m, ao, c6, c7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gI
	Fn9332(m, bt)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(b)+116))
	c8 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < c8 {
		goto U
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = c9
	if c9 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
U:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bv
	da = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < da {
		goto V
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = db
	if db != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
V:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aM == 0 {
		f = d
		g = bv
		h = bn
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dc {
		goto W
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dd
	if dd != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
W:
	bw = Fn9447(m, c, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bw
	if bw != 0 {
		goto bh
	}
	p = d
	q = bv
	r = 64
	s = 0
	goto b
bb:
	gx = m.Env.PyObject_GetAttr(m, z, cR)
	a = m.M
	u = gx
	goto bc
bd:
	cX = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[299])))
	cY = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cY {
		aL = bq
		goto T
	}
	cZ = bq
	c0 = cY
	c1 = cX + 918064
	goto be
bf:
	br = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(u)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < c2 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = c2 + 1
bi:
	c3 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < c3 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = c3 + 1
bj:
	c4 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c4 {
		goto X
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c5
	if c5 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
X:
	ao = br
	bt = bs
	c6 = b + 80
	c7 = 4
	goto bg
bh:
	de = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < de {
		goto Y
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = df
	if df != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	j = bw
	goto H
s:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	aj = d
	S = j
	ak = by
	goto g
aT:
	di = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < di {
		by = j
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = di + 1
	by = j
	goto s
d:
	p = d
	q = 0
	r = ab
	s = ap
	goto b
a6:
	ds = 68
	gS = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[300])))
	X = Fn9343(m, gT)
	a = m.M
	if X == 0 {
		ab = ds
		goto d
	}
	dt = m.Env.PyObject_IsInstance(m, c, X)
	a = m.M
	if dt == -1 {
		p = d
		q = X
		r = ds
		s = ap
		goto b
	}
	du = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < du {
		goto Z
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dv
	if dv != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
Z:
	if dt == 0 {
		goto bk
	}
	k = m.Env.PyDict_New(m)
	a = m.M
	if k != 0 {
		goto bl
	}
	p = d
	q = 0
	r = 69
	s = ap
	goto b
aa:
	if 1073741823 < bA {
		aP = aO
		goto w
	}
	dr = bA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dr
	if dr != 0 {
		aP = aO
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	aP = aO
	goto w
a7:
	dq = m.Env.PySequence_Tuple(m, i)
	a = m.M
	if dq == 0 {
		ab = dn
		goto d
	}
	gR = *(*int32)(unsafe.Add(a, uint32(i)))
	aO = dq
	bA = gR
	goto aa
a8:
	dp = do + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = dp
	aO = i
	bA = dp
	goto aa
c:
	ac = d
	ad = c
	aC = A
	ae = aQ
	aD = P
	aE = Q
	af = O
	R = k
	goto m
h:
	O = aA
	P = aB
	Q = 0
	goto c
ab:
	O = e
	P = 79
	Q = Y
	goto c
x:
	aA = e
	aB = 84
	goto h
bk:
	eG = 90
	hP = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[301])))
	n = Fn9343(m, hQ)
	a = m.M
	if n == 0 {
		ab = eG
		goto d
	}
	hR = m.G12
	if n == hR {
		goto ac
	}
	hS = m.G11
	if n == hS {
		goto ac
	}
	hT = m.G5
	if n != hT {
		goto bm
	}
ac:
	hU = m.G12
	eJ = base.B2i32(n == hU)
bn:
	eK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eK {
		goto ad
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eL
	if eL != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ad:
	if eJ == 0 {
		goto o
	}
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bS
	eM = 91
	hV = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[302])))
	G = Fn9343(m, hW)
	a = m.M
	if G == bS {
		f = d
		g = bS
		h = eM
		goto a
	}
	hX = *(*int32)(unsafe.Add(a, uint32(G)+4))
	hY = m.G21
	if hX == hY {
		goto bo
	}
	eR = b + 84
	ax = G
	bV = 0
	eS = -2147483647
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bV
	aV = Fn9344(m, ax, eR, eS)
	a = m.M
	Fn9332(m, bV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	eT = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eT {
		goto ae
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = eU
	if eU != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ae:
	if aV != 0 {
		goto bq
	}
	eV = 0
	p = d
	q = eV
	r = eM
	s = eV
	goto b
bl:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dw
	gU = m.G5
	if c != gU {
		goto br
	}
	dx = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = dx + 18391
	gV = m.G4
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = m.Env.PyErr_Format(m, gW, dx+95018, b)
	a = m.M
	gY = m.G5
	dz = gY
	dA = 70
bs:
	bB = 0
	ac = d
	ad = dz
	aC = bB
	ae = bB
	aD = dA
	aE = dw
	af = bB
	R = k
	goto m
bt:
	bC = b + 84
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Y
	Z = Y
	aa = Y
af:
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	g3 = Fn9450(m, A, g1, b+120, b+124, b+116, g2)
	a = m.M
	switch g3 + 1 {
	case 0:
		ac = d
		ad = c
		aC = A
		ae = Z
		aD = dy
		aE = Y
		af = aa
		R = k
		goto m
	case 1:
		goto bu
	default:
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn9332(m, aa)
	a = m.M
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dB
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn9332(m, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dB
	g4 = m.G12
	if e == g4 {
		goto ag
	}
	g5 = m.G11
	if e == g5 {
		goto ag
	}
	g6 = m.G5
	if e != g6 {
		goto bv
	}
ag:
	g7 = m.G12
	dH = base.B2i32(e == g7)
bw:
	if dH != 0 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	g8 = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[295])))
	B = Fn9343(m, g9)
	a = m.M
	if B != 0 {
		goto by
	}
	aA = e
	aB = 72
	goto h
br:
	gZ = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[303])))
	A = Fn9449(m, c, g0, b+112, b+108)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = A
	dy = 70
	if A != 0 {
		goto bt
	}
	dz = c
	dA = dy
	goto bs
bu:
	dD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dD {
		goto ah
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dE
	if dE != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ah:
	dF = *(*int32)(unsafe.Add(a, uint32(k)))
	if dF <= 1073741823 {
		goto bz
	}
	ag = d
	ah = c
	ai = k
	J = Z
	K = aa
	goto n
bv:
	dC = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= dC {
		dH = dC
		goto bw
	}
	aA = e
	aB = 71
	goto h
bz:
	dG = dF + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = dG
	aX = d
	b7 = dG
	aY = c
	aZ = k
	a0 = Z
	a1 = aa
	b8 = k
	goto K
y:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	Z = aQ
	aa = bR
	goto af
z:
	bR = bQ
	goto y
ai:
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
	bQ = eE
	goto z
bx:
	hk = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(hk)+87)))
	if hl&16 != 0 {
		E = e
		goto aj
	}
	hm = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[295])))
	C = Fn9343(m, hn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = C
	if C == 0 {
		goto ab
	}
	ho = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[296])))
	hp = *(*int32)(unsafe.Add(a, uint32(C)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(hp)+72))
	if dY == 0 {
		goto bA
	}
	hq = m.T0[dY].(func(*base.Module, int32, int32) int32)(m, C, dX)
	a = m.M
	w = hq
bB:
	if w == 0 {
		goto ab
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dZ {
		goto ak
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = d0
	if d0 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ak:
	d1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d1
	hs = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ht = m.G21
	if hs == ht {
		goto bC
	}
	aT = -2147483645
	N = w
	at = d1
	aU = b + 80 | 4
A:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = at
	hu = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hv
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
	hw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hw
	d6 = Fn9344(m, N, aU, aT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d6
	Fn9332(m, at)
	a = m.M
	d7 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < d7 {
		au = d6
		goto bD
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = d8
	if d8 != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bE:
	hx = *(*int32)(unsafe.Add(a, uint32(b)+116))
	au = hx
bD:
	if au != 0 {
		goto bF
	}
	O = e
	P = 79
	Q = 0
	goto c
by:
	ha = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[296])))
	hb = *(*int32)(unsafe.Add(a, uint32(B)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(hb)+72))
	if dJ == 0 {
		goto bG
	}
	hc = m.T0[dJ].(func(*base.Module, int32, int32) int32)(m, B, dI)
	a = m.M
	v = hc
bH:
	if v != 0 {
		goto bI
	}
	O = e
	P = 72
	Q = B
	goto c
bG:
	hd = m.Env.PyObject_GetAttr(m, B, dI)
	a = m.M
	v = hd
	goto bH
bI:
	dK = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dK {
		goto al
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dL
	if dL != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
al:
	he = *(*int32)(unsafe.Add(a, uint32(v)+4))
	hf = m.G21
	if he == hf {
		goto bJ
	}
	aq = v
	dQ = 0
	dR = -2147483646
	dS = bC
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dQ
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	hg = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hh
	hi = Fn9344(m, aq, dS, dR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hi
	hj = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn9332(m, hj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	dT = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dT {
		goto am
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dU
	if dU != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
am:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aS != 0 {
		goto bL
	}
	O = e
	P = 72
	Q = 0
	goto c
bJ:
	aR = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aR
	bD = *(*int32)(unsafe.Add(a, uint32(v)+8))
	dM = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dM {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = dM + 1
bM:
	dN = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < dN {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = dN + 1
bN:
	dO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dO {
		goto an
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dP
	if dP != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
an:
	aq = bD
	dQ = aR
	dR = 3
	dS = b + 80
	goto bK
bL:
	dV = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dV {
		bQ = e
		goto z
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = dW
	if dW == 0 {
		eE = e
		eF = aS
		goto ai
	}
	bR = e
	goto y
aj:
	hJ = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[306])))
	F = Fn9343(m, hK)
	a = m.M
	if F != 0 {
		goto bO
	}
	O = E
	P = 88
	Q = Y
	goto c
bA:
	hr = m.Env.PyObject_GetAttr(m, C, dX)
	a = m.M
	w = hr
	goto bB
bC:
	ar = *(*int32)(unsafe.Add(a, uint32(w)+8))
	as = *(*int32)(unsafe.Add(a, uint32(w)+12))
	d2 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < d2 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = d2 + 1
bP:
	d3 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < d3 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = d3 + 1
bQ:
	bE = 4
	bF = b + 80
	d4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < d4 {
		aT = bE
		N = ar
		at = as
		aU = bF
		goto A
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = d5
	if d5 != 0 {
		aT = bE
		N = ar
		at = as
		aU = bF
		goto A
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	aT = bE
	N = ar
	at = as
	aU = bF
	goto A
bF:
	d9 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < d9 {
		goto ao
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ea
	if ea != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ao:
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eb
	hy = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[307])))
	D = Fn9343(m, hz)
	a = m.M
	if D == eb {
		goto x
	}
	hA = *(*int32)(unsafe.Add(a, uint32(D)+4))
	hB = m.G21
	if hA == hB {
		goto bR
	}
	eg = -2147483647
	av = D
	bI = 0
	eh = bC
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bI
	l = Fn9344(m, av, eh, eg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l
	Fn9332(m, bI)
	a = m.M
	ei = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ei {
		goto ap
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ej
	if ej != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ap:
	if l == 0 {
		goto x
	}
	hC = m.G12
	if l == hC {
		goto aq
	}
	hD = m.G11
	if l == hD {
		goto aq
	}
	hE = m.G5
	if l != hE {
		goto bT
	}
aq:
	hF = m.G12
	el = base.B2i32(l == hF)
bU:
	em = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < em {
		goto ar
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = en
	if en != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ar:
	eo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eo
	if el == eo {
		Z = aQ
		aa = e
		goto af
	}
	hG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hH = m.G20
	if hG != hH {
		goto bV
	}
	ep = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ep {
		et = e
		goto bW
	}
	eq = ep + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = eq
	bK = eq
	er = e
bX:
	if 1073741823 < bK {
		goto as
	}
	es = bK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = es
	if es != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
as:
	et = er
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	E = et
	goto aj
bR:
	bG = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(D)+12))
	ec = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < ec {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = ec + 1
bY:
	ed = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < ed {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = ed + 1
bZ:
	ee = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ee {
		goto at
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ef
	if ef != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
at:
	eg = 2
	av = bG
	bI = bH
	eh = b + 80
	goto bS
bT:
	ek = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if ek < 0 {
		goto x
	}
	el = ek
	goto bU
bV:
	bJ = m.Env.PyObject_Str(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bJ
	if bJ == 0 {
		aA = e
		aB = 85
		goto h
	}
	hI = *(*int32)(unsafe.Add(a, uint32(e)))
	bK = hI
	er = bJ
	goto bX
bO:
	hL = *(*int32)(unsafe.Add(a, uint32(F)+4))
	hM = m.G21
	if hL == hM {
		goto b0
	}
	aw = F
	bN = 0
	ey = -2147483646
	ez = bC
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bN
	hN = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hN
	bO = Fn9344(m, aw, ez, ey)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bO
	Fn9332(m, bN)
	a = m.M
	eA = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eA {
		goto au
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eB
	if eB != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
au:
	if bO != 0 {
		goto b2
	}
	O = E
	P = 88
	Q = 0
	goto c
b0:
	bL = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(F)+12))
	eu = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < eu {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = eu + 1
b3:
	ev = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < ev {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = ev + 1
b4:
	ew = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ew {
		goto av
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ex
	if ex != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
av:
	aw = bL
	bN = bM
	ey = 3
	ez = b + 80
	goto b1
b2:
	hO = m.Env.PyDict_SetItem(m, k, E, bO)
	a = m.M
	if !(0 <= hO) {
		aA = E
		aB = 88
		goto h
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b)+116))
	eC = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < eC {
		bQ = E
		goto z
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = eD
	if eD != 0 {
		bR = E
		goto y
	}
	eE = E
	eF = bP
	goto ai
bm:
	eH = 0
	eI = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if eH <= eI {
		eJ = eI
		goto bn
	}
	fv = d
	fw = n
	fx = eH
	fy = eG
	fz = 0
	goto L
o:
	hZ = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[295])))
	H = Fn9343(m, h0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = H
	bW = 92
	if H == 0 {
		ab = bW
		goto d
	}
	h1 = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[296])))
	h2 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(h2)+72))
	if eZ == 0 {
		goto b5
	}
	h3 = m.T0[eZ].(func(*base.Module, int32, int32) int32)(m, H, eY)
	a = m.M
	x = h3
b6:
	if x == 0 {
		ab = bW
		goto d
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < e0 {
		goto aw
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = e1
	if e1 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aw:
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e2
	h5 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	h6 = m.G21
	if h5 == h6 {
		goto b7
	}
	e7 = b + 84
	ay = x
	bZ = e2
	e8 = -2147483646
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bZ
	h7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h7
	h8 = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h9
	aW = Fn9344(m, ay, e7, e8)
	a = m.M
	Fn9332(m, bZ)
	a = m.M
	e9 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < e9 {
		goto ax
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = fa
	if fa != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ax:
	b0 = 0
	if aW == b0 {
		f = d
		g = b0
		h = bW
		goto a
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fb {
		goto ay
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fc
	if fc != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
ay:
	b1 = 97
	ia = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[307])))
	I = Fn9343(m, ib)
	a = m.M
	if I == 0 {
		f = d
		g = b0
		h = b1
		goto a
	}
	ic = *(*int32)(unsafe.Add(a, uint32(I)+4))
	id = m.G21
	if ic == id {
		goto b9
	}
	az = I
	fh = b + 84
	b4 = 0
	fi = -2147483647
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b4
	o = Fn9344(m, az, fh, fi)
	a = m.M
	Fn9332(m, b4)
	a = m.M
	fj = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fj {
		goto az
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fk
	if fk != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
az:
	b5 = 0
	if o == b5 {
		f = d
		g = b5
		h = b1
		goto a
	}
	ie = m.G12
	if o == ie {
		goto aA
	}
	ig = m.G11
	if o == ig {
		goto aA
	}
	ih = m.G5
	if o != ih {
		goto cb
	}
aA:
	ii = m.G12
	fn = base.B2i32(o == ii)
cc:
	fo = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fo {
		goto aB
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fp
	if fp != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aB:
	if fn == 0 {
		goto cd
	}
	ij = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ik = m.G20
	if ij != ik {
		goto ce
	}
	fq = *(*int32)(unsafe.Add(a, uint32(c)))
	if fq <= 1073741823 {
		goto cf
	}
	L = d
	y = c
	goto f
bo:
	bT = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(G)+12))
	eN = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < eN {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = eN + 1
cg:
	eO = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < eO {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = eO + 1
ch:
	eP = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eP {
		goto aC
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eQ
	if eQ != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aC:
	eR = b + 80
	ax = bT
	bV = bU
	eS = 2
	goto bp
bq:
	eW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eW {
		goto o
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eX
	if eX != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	goto o
b5:
	h4 = m.Env.PyObject_GetAttr(m, H, eY)
	a = m.M
	x = h4
	goto b6
b7:
	bX = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(x)+12))
	e3 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < e3 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = e3 + 1
ci:
	e4 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < e4 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = e4 + 1
cj:
	e5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < e5 {
		goto aD
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = e6
	if e6 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aD:
	e7 = b + 80
	ay = bX
	bZ = bY
	e8 = 3
	goto b8
b9:
	b2 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	fd = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < fd {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = fd + 1
ck:
	fe = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < fe {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = fe + 1
cl:
	ff = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ff {
		goto aE
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fg
	if fg != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aE:
	az = b2
	fh = b + 80
	b4 = b3
	fi = 2
	goto ca
cb:
	fl = 0
	fm = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if fl <= fm {
		fn = fm
		goto cc
	}
	p = d
	q = o
	r = b1
	s = fl
	goto b
cd:
	fs = m.G5
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < ft {
		aj = d
		S = c
		ak = fs
		goto g
	}
	fu = m.G5
	*(*int32)(unsafe.Add(a, uint32(fu))) = ft + 1
	aj = d
	S = c
	ak = fu
	goto g
ce:
	fr = m.Env.PyObject_Str(m, c)
	a = m.M
	if fr != 0 {
		aj = d
		S = c
		ak = fr
		goto g
	}
	p = d
	q = b5
	r = 98
	s = 0
	goto b
cf:
	b6 = fq + 1
	goto N
aU:
	in = *(*int32)(unsafe.Add(a, uint32(R)))
	aX = ac
	b7 = in
	aY = ad
	aZ = 0
	a0 = ae
	a1 = af
	b8 = R
	goto K
}
