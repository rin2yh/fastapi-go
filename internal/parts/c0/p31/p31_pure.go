//go:build !arm64 && !amd64

package p31

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p30"
	"unsafe"
)

func Fn5636(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var I, ka, b, dT, dU, dV, dW, cj, kb, kc, q, dX, dY, kd, dZ, ke int32
	var kf, d0, bf, d1, d2, d3, d4, d5, u, kg, kh, y, d6, d7, ki, kj int32
	var kk, kl, d8, d9, ea, eb, ec, km, kn, ed, bg, ee, ef, eg, eh, ei int32
	var ej, ko, kp, kq, kr, ek, el, em, en, ks, bh, kt, ku, kv, eo, kw int32
	var ep, eq, kx, ky, kz, kA, er, es, kB, et, eu, kC, ev, kD, ew, kE int32
	var ex, kF, kG, kH, kI, kJ, kK, kL, kM, kN, kO, ck, kP, ey, ez, kQ int32
	var eA, eB, kR, kS, kT, eC, kU, eD, eE, kV, kW, eF, kX, kY, kZ, eG int32
	var eH, k0, eI, k1, eJ, k2, eK, k3, k4, k5, k6, k7, k8, k9, la, lb int32
	var lc, z, cl, e, eL, eM, ld, J, le, eN, lf, cm, lg, eO, K, lh int32
	var li, lj, lk, ll, bi, eP, eQ, lm, aF, cn, eR, co, eS, eT, eU, eV int32
	var aG, eW, cp, cq, cr, ln, lo, cs, eX, lp, lq, aH, eY, lr, ls, aI int32
	var eZ, bj, e0, e1, lt, lu, e2, bk, e3, e4, e5, e6, e7, lv, lw, e8 int32
	var bl, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn int32
	var c, fo, lx, ct, ly, aJ, fp, fq, lz, lA, lB, fr, L, lC, fs, lD int32
	var ft, lE, lF, f, X, fu, fv, lG, lH, lI, fw, cu, fx, fy, fz, fA int32
	var lJ, lK, lL, lM, lN, lO, fB, cv, fC, lP, aK, lQ, bm, cw, fD, j int32
	var fE, lR, lS, aL, cx, fF, fG, fH, lT, lU, lV, lW, lX, lY, lZ, l9 int32
	var fI, fJ, ma, ao, fK, fL, cy, fM, h, d, aM, mb, fN, mc, md, cz int32
	var me, fO, N, mf, mg, mh, mi, mj, bn, fP, fQ, mk, fR, ml, aN, cA int32
	var fS, cB, fT, fU, fV, fW, aO, fX, cC, cD, cE, mm, mn, cF, fY, mo int32
	var cG, mp, fZ, O, mq, mr, ms, mt, mu, bo, f0, f1, mv, mw, mx, f2 int32
	var my, mz, f3, mA, mB, mC, mD, mE, f4, mF, mG, mH, mI, P, mJ, mK int32
	var mL, mM, mN, bp, f5, f6, cH, cI, S, mO, mP, aP, f7, bq, Y, mQ int32
	var r, f8, mR, g, cJ, f9, cK, ga, gb, cL, gc, gd, A, aQ, ge, gf int32
	var v, mS, cM, Z, mT, gg, cN, gh, cO, gi, mU, br, aa, ab, gj, gk int32
	var mV, cP, mW, aR, gl, gm, mX, mY, mZ, gn, B, m0, gp, m1, gq, m2 int32
	var m3, C, bs, gr, m4, m5, ap, aq, gs, gt, cQ, cR, gu, gv, T, ac int32
	var bt, bu, gw, s, gx, gy, gz, gA, gB, m6, gC, gD, m7, m8, m9, gE int32
	var na, gF, gG, bv, gH, gI, gJ, gK, bw, gL, gM, gN, bx, gO, gP, cS int32
	var gQ, nb, k, nc, ad, nd, w, ne, nf, ng, aS, cT, cU, gR, gS, cV int32
	var cW, gT, cX, nh, cY, gU, ni, gV, cZ, gW, c0, c1, gX, gY, c2, gZ int32
	var nj, t, by, nk, nl, g0, g1, nm, g2, g3, nn, no, bz, g4, g5, g6 int32
	var np, g7, nq, g8, nr, ns, ar, g9, c3, nt, nu, ha, bA, hb, hc, hd int32
	var he, nv, c4, nw, nx, ny, nz, hf, i, hg, c5, nA, nB, hh, nC, hi int32
	var nD, nE, Q, bB, c6, c7, nF, nG, U, hj, nH, hk, nI, hl, nJ, nK int32
	var ae, hm, hn, ho, hp, hq, hr, hs, ht, c8, nL, nM, nN, nO, nP, V int32
	var nQ, hu, nR, hv, nS, nT, as, hw, hx, hy, hz, aT, nU, nV, nW, nX int32
	var D, hA, hB, c9, nY, hC, hD, nZ, hE, n0, n1, n2, n3, hF, hG, x int32
	var l, n4, n5, hH, da, n6, n7, W, n8, hI, n9, hJ, oa, ob, R, hK int32
	var hL, hM, oc, od, aU, aV, hN, hO, db, dc, hP, hQ, bC, af, aW, bD int32
	var oe, of, at, hR, hS, hT, hU, og, oh, bE, hV, hW, hX, hY, oi, oj int32
	var bF, hZ, h0, h1, h2, ok, ol, bG, h3, h4, h5, h6, om, on, bH, h7 int32
	var h8, h9, ia, ib, aX, ic, id, oo, op, ie, oq, ig, or, os, ot, ou int32
	var ov, ih, ii, ij, ik, ow, ox, oy, oz, il, oA, oB, oC, im, E, in int32
	var io, oD, oE, bI, ip, iq, ir, oF, oG, bJ, is, it, iu, iv, oH, dd int32
	var iw, bK, ix, iy, iz, oI, oJ, oK, oL, oM, oN, aY, de, bL, df, dg int32
	var dh, oO, iA, iB, iC, bM, bN, bO, bP, bQ, bR, bS, bT, bU, iD, au int32
	var av, aw, ax, ay, bV, bW, bX, bY, bZ, b0, az, b1, ag, iE, iF, oP int32
	var oQ, oR, oS, oT, oU, di, dj, dk, dl, dm, dn, do, aZ, dp, dq, dr int32
	var ds, iG, oV, oW, iH, a0, iI, iJ, iK, iL, iM, dt, oX, oY, a1, iN int32
	var iO, ah, iP, iQ, iR, ai, iS, iT, iU, oZ, iV, du, o0, o1, a2, iW int32
	var iX, iY, o2, iZ, o3, i0, o4, o5, aj, i1, o6, o7, dv, a3, i2, i3 int32
	var dw, dx, i4, i5, i6, i7, i8, i9, a4, a5, dy, ja, jb, jc, jd, je int32
	var jf, jg, jh, ji, jj, jk, jl, jm, jn, b2, b3, jo, a6, a7, a8, a9 int32
	var ba, bb, bc, jp, b4, jq, jr, js, jt, ju, jv, F, G, H, jw, jx int32
	var n, o, p, dz, dA, dB, dC, dD, dE, dF, dG, jy, jz, jA, jB, jC int32
	var bd, jD, jE, jF, jG, be, b5, jH, jI, b6, jJ, jK, b7, jL, jM, jN int32
	var jO, jP, dH, dI, dJ, dK, dL, dM, dN, dO, dP, b8, b9, ca, cb, cc int32
	var cd, ce, cf, cg, jQ, jR, ch, ak, aA, al, aB, ci, am, an, jS, jT int32
	var jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3 int32
	var o8, o9, j4, dQ, pa, j5, dR, pb, aC, pc, pd, pe, aD, aE, pf float64
	var pg, ph, j6, dS, j7, pi, pj, j8, j9 int64
	_, _, _ = kN, lb, n3
	I = 0
	ka = m.G0
	b = ka - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = I
	dT = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < dT {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = dT + 1
by:
	dU = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 1073741823 < dU {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = dU + 1
bz:
	dV = *(*int32)(unsafe.Add(a, uint32(l8)))
	if 1073741823 < dV {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(l8))) = dV + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l3
	dW = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < dW {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = dW + 1
bB:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cj
	kb = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l3
	q = m.Env.PyObject_VectorcallMethod(m, kc, b+48, int32(-2147483647), cj)
	a = m.M
	dX = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < dX {
		goto al
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = dY
	if dY != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, l3)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if q != 0 {
		goto bC
	}
	n = l7
	o = cj
	p = 380
b:
	dz = l5
	dA = n
	dB = l8
	dC = b
	dD = o
	dE = q
	dF = 0
	dG = p
am:
	jy = 0
	jz = jy
	jA = dz
	jB = dA
	jC = dB
	bd = dC
	jD = dD
	jE = dE
	jF = dF
	jG = dG
	be = jy
bD:
	b5 = *(*int32)(unsafe.Add(a, uint32(bd)+124))
	if b5 == 0 {
		goto D
	}
	jH = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < jH {
		goto D
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = jI
	if jI != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
D:
	b6 = *(*int32)(unsafe.Add(a, uint32(bd)+120))
	if b6 == 0 {
		goto E
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < jJ {
		goto E
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = jK
	if jK != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
E:
	b7 = *(*int32)(unsafe.Add(a, uint32(bd)+116))
	if b7 == 0 {
		goto F
	}
	jL = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < jL {
		goto F
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = jM
	if jM != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
F:
	if be == 0 {
		goto G
	}
	jN = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < jN {
		goto G
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = jO
	if jO != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
G:
	jP = m.G1
	Fn5456(m, jP+44861, jG, jP+939)
	a = m.M
	dH = 0
	dI = jz
	dJ = jA
	dK = jB
	dL = jC
	dM = bd
	dN = jD
	dO = jE
	dP = jF
bE:
	if dO == 0 {
		ch = dH
		ak = dI
		aA = dJ
		al = dK
		aB = dL
		ci = dM
		am = dN
		an = dP
		goto H
	}
	b8 = dH
	b9 = dI
	ca = dJ
	cb = dK
	cc = dL
	cd = dM
	ce = dN
	cf = dO
	cg = dP
bF:
	jQ = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < jQ {
		ch = b8
		ak = b9
		aA = ca
		al = cb
		aB = cc
		ci = cd
		am = ce
		an = cg
		goto H
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = jR
	if jR != 0 {
		ch = b8
		ak = b9
		aA = ca
		al = cb
		aB = cc
		ci = cd
		am = ce
		an = cg
		goto H
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
	ch = b8
	ak = b9
	aA = ca
	al = cb
	aB = cc
	ci = cd
	am = ce
	an = cg
H:
	if am == 0 {
		goto I
	}
	jS = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < jS {
		goto I
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = jT
	if jT != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
I:
	if an == 0 {
		goto J
	}
	jU = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < jU {
		goto J
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = jV
	if jV != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
J:
	if ak == 0 {
		goto K
	}
	jW = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < jW {
		goto K
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = jX
	if jX != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
K:
	jY = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < jY {
		goto an
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = jZ
	if jZ != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
an:
	if al == 0 {
		goto L
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < j0 {
		goto L
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = j1
	if j1 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
L:
	j2 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < j2 {
		goto ao
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = j3
	if j3 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ao:
	m.G0 = ci + 128
	return ch
bC:
	kd = m.G5
	if l2 == kd {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l0
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < dZ {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = dZ + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l2
	ke = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	d0 = 0
	bf = m.Env.PyObject_VectorcallMethod(m, kf, b+48, int32(-2147483646), d0)
	a = m.M
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < d1 {
		goto ap
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d2
	if d2 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if bf != 0 {
		goto bH
	}
	n = l7
	o = d0
	p = 386
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l1
	d5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < d5 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d5 + 1
bI:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	kg = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l1
	y = m.Env.PyObject_VectorcallMethod(m, kh, b+48, int32(-2147483647), u)
	a = m.M
	d6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < d6 {
		goto aq
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = d7
	if d7 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if y != 0 {
		goto bJ
	}
	n = l7
	o = u
	p = 387
	goto b
bH:
	d3 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < d3 {
		goto q
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = d4
	if d4 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	goto q
bJ:
	ki = m.G31
	if y == ki {
		goto ar
	}
	kj = m.G30
	if y == kj {
		goto ar
	}
	kk = m.G5
	if y != kk {
		goto bK
	}
ar:
	kl = m.G31
	d9 = base.B2i32(y == kl)
bL:
	ea = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ea {
		goto as
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eb
	if eb != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
as:
	if d9 == 0 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l0
	ec = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ec {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ec + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l4
	km = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	ed = 0
	bg = m.Env.PyObject_VectorcallMethod(m, kn, b+48, int32(-2147483645), ed)
	a = m.M
	ee = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ee {
		goto at
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ef
	if ef != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if bg != 0 {
		goto bO
	}
	n = l7
	o = ed
	p = 388
	goto b
e:
	jw = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < jw {
		n = F
		o = u
		p = H
		goto b
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = jx
	if jx != 0 {
		n = F
		o = u
		p = H
		goto b
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	n = F
	o = u
	p = H
	goto b
bK:
	d8 = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if 0 <= d8 {
		d9 = d8
		goto bL
	}
	F = l7
	G = y
	H = 387
	goto e
M:
	n = l7
	o = u
	p = 391
	goto b
au:
	fo = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[4])))
	ct = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[5])))
	ly = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	aJ = m.Env.X_PyDict_GetItem_KnownHash(m, lx, ct, ly)
	a = m.M
	if aJ == 0 {
		goto bP
	}
	fp = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fp {
		L = aJ
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fp + 1
	L = aJ
av:
	lC = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[6])))
	lD = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(lD)+72))
	if ft == 0 {
		goto bQ
	}
	lE = m.T0[ft].(func(*base.Module, int32, int32) int32)(m, L, fs)
	a = m.M
	f = lE
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f
	X = 398
	if f == 0 {
		F = c
		G = L
		H = X
		goto e
	}
	fu = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fu {
		goto aw
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fv
	if fv != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aw:
	lG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	lH = m.G36
	lI = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[7])))
	if lG != lH {
		goto bS
	}
	cu = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cu&1 == 0 {
		goto bT
	}
	fx = *(*int32)(unsafe.Add(a, uint32(f)))
	if fx <= 1073741823 {
		goto bU
	}
	j = f
N:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	fE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	lR = m.G36
	lS = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[8])))
	if fE != lR {
		goto bV
	}
	cx = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if cx&1 == 0 {
		goto bW
	}
	fF = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fF {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = fF + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aL
bY:
	fK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fK {
		goto ax
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fL
	if fL != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ax:
	cy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cy {
		h = cy
		goto bZ
	}
	fM = cy + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = fM
	h = fM
bZ:
	d = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mb = m.G35
	if aM != mb {
		goto b0
	}
	fN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mc = m.G35
	if fN != mc {
		goto b1
	}
	pd = *(*float64)(unsafe.Add(a, uint32(d)+8))
	pe = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_lt(pd, pe) != 0 {
		r = d
		goto d
	}
	g = h
a:
	if 1073741823 < g {
		cK = c
		goto ay
	}
	cJ = c
	f9 = g
b2:
	*(*int32)(unsafe.Add(a, uint32(cJ))) = f9 + 1
	cK = cJ
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cK
	ga = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ga {
		goto az
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gb
	if gb != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
az:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+124))
	gc = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < gc {
		goto aA
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = gd
	if gd != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
aA:
	A = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = A
	aQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aQ {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aQ + 1
	if aQ == 1073741823 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aQ
	if aQ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	ge = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ge {
		goto aB
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gf
	if gf != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	v = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	mS = *(*int32)(unsafe.Add(a, uint32(v)+92))
	cM = mS
b3:
	Z = *(*int32)(unsafe.Add(a, uint32(cM)))
	if Z == 0 {
		goto b4
	}
	mT = m.G5
	if Z != mT {
		goto b5
	}
b4:
	gg = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	if gg != 0 {
		cM = gg
		goto b3
	}
	cN = 0
	br = cN
	aa = cN
	ab = cN
b6:
	gj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gj
	gk = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[4])))
	cP = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[9])))
	mW = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, mV, cP, mW)
	a = m.M
	if aR == gj {
		goto b7
	}
	gl = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < gl {
		B = aR
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = gl + 1
	B = aR
aC:
	m0 = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[10])))
	m1 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	gq = *(*int32)(unsafe.Add(a, uint32(m1)+72))
	if gq == 0 {
		goto b8
	}
	m2 = m.T0[gq].(func(*base.Module, int32, int32) int32)(m, B, gp)
	a = m.M
	C = m2
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = C
	bs = *(*int32)(unsafe.Add(a, uint32(B)))
	if C == 0 {
		goto ca
	}
	if 1073741823 < bs {
		goto aD
	}
	gr = bs + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gr
	if gr != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aD:
	m4 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	m5 = m.G43
	if m4 == m5 {
		goto cb
	}
	T = 0
	ac = C
	bt = -2147483644
	bu = b + 48 | 4
P:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = T
	gw = 0
	s = Fn5445(m, ac, bu, bt, gw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = s
	if T == gw {
		goto Q
	}
	gx = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gx {
		goto Q
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gy
	if gy != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	gz = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gz {
		goto aE
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gA
	if gA != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aE:
	gB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gB
	if s == gB {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	m6 = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[11])))
	if s == gC {
		goto cd
	}
	gD = *(*int32)(unsafe.Add(a, uint32(s)+4))
	m7 = m.G36
	if gD != m7 {
		goto ce
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ds = m8 & 1
aF:
	if ds == 0 {
		goto cf
	}
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l0
	iG = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < iG {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = iG + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l4
	oV = m.G1
	oW = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	iH = 0
	a0 = m.Env.PyObject_VectorcallMethod(m, oW, b+48, int32(-2147483645), iH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a0
	iI = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < iI {
		goto aG
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = iJ
	if iJ != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if a0 != 0 {
		goto ch
	}
	b2 = 440
	b3 = iH
R:
	jo = 0
	a6 = jo
	a7 = l5
	a8 = l8
	a9 = s
	ba = jo
	bb = b2
	bc = b3
r:
	jp = *(*int32)(unsafe.Add(a, uint32(v)+92))
	b4 = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = br
	if b4 == 0 {
		goto S
	}
	jq = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < jq {
		goto S
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = jr
	if jr != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
S:
	if aa == 0 {
		goto T
	}
	js = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < js {
		goto T
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = jt
	if jt != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
T:
	if ab == 0 {
		goto U
	}
	ju = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ju {
		goto U
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = jv
	if jv != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
U:
	jz = a6
	jA = a7
	jB = A
	jC = a8
	bd = b
	jD = a9
	jE = q
	jF = ba
	jG = bb
	be = bc
	goto bD
m:
	c = e
	goto au
aH:
	fn = 0
	b8 = fk
	b9 = fn
	ca = l5
	cb = fl
	cc = l8
	cd = b
	ce = fm
	cf = q
	cg = fn
	goto bF
ci:
	fk = fd
	fl = e
	fm = 0
	goto aH
aI:
	fk = fi
	fl = fj
	fm = 0
	goto aH
aJ:
	fh = m.G5
	*(*int32)(unsafe.Add(a, uint32(fh))) = ff + 1
	fi = fh
	fj = fg
	goto aI
bM:
	ko = m.G31
	if l6 == ko {
		goto aK
	}
	kp = m.G30
	if l6 == kp {
		goto aK
	}
	kq = m.G5
	if l6 != kq {
		goto cj
	}
aK:
	kr = m.G31
	em = base.B2i32(l6 == kr)
ck:
	if em == 0 {
		c = l7
		goto au
	}
	en = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	ks = m.G35
	if en != ks {
		goto cl
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l8)+4))
	kt = m.G35
	if bh != kt {
		goto cm
	}
	o8 = *(*float64)(unsafe.Add(a, uint32(l6)+8))
	o9 = *(*float64)(unsafe.Add(a, uint32(l8)+8))
	ku = m.Env.PyFloat_FromDouble(m, base.F64_sub(o8, o9))
	a = m.M
	z = ku
f:
	if z == 0 {
		goto M
	}
	e = z
s:
	eL = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 1073741823 < eL {
		goto aL
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(l7))) = eM
	if eM != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, l7)
	a = m.M
aL:
	ld = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[11])))
	le = m.G5
	if J == le {
		goto aM
	}
	if e == J {
		goto g
	}
	eN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	lf = m.G35
	if eN != lf {
		goto cn
	}
	aC = *(*float64)(unsafe.Add(a, uint32(e)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if 15 < uint32(cm) {
		goto co
	}
	lg = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if base.F64_le(aC, base.F64_convert_i32_s(lg*(1-cm&3))) != 0 {
		goto g
	}
	goto m
bO:
	eg = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < eg {
		goto aN
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = eh
	if eh != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
aN:
	ei = m.G5
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	if ej < 1073741824 {
		ff = ej
		fg = l7
		goto aJ
	}
	fi = ei
	fj = l7
	goto aI
cj:
	ek = 0
	el = m.Env.PyObject_IsTrue(m, l6)
	a = m.M
	if ek <= el {
		em = el
		goto ck
	}
	dz = l5
	dA = l7
	dB = l8
	dC = b
	dD = 0
	dE = q
	dF = ek
	dG = 390
	goto am
V:
	*(*int32)(unsafe.Add(a, uint32(l6))) = cl + 1
	e = l6
	goto s
cl:
	kO = m.G36
	if en != kO {
		goto cp
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l8)+4))
	kP = m.G36
	if ck != kP {
		goto cq
	}
	ey = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if 15 < uint32(ey) {
		goto cr
	}
	ez = *(*int32)(unsafe.Add(a, uint32(l8)+8))
	if 15 < uint32(ez) {
		goto aO
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(l8)+12))
	eA = kQ * (1 - ez&3)
	if eA != 0 {
		goto cs
	}
	eB = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 1073741824 <= eB {
		e = l6
		goto s
	}
	cl = eB
	goto V
cm:
	kv = m.G36
	if bh != kv {
		goto ct
	}
	eo = *(*int32)(unsafe.Add(a, uint32(l8)+8))
	if 15 < uint32(eo) {
		goto cu
	}
	kw = *(*int32)(unsafe.Add(a, uint32(l8)+12))
	ep = kw * (1 - eo&3)
	if ep != 0 {
		goto cv
	}
	eq = *(*int32)(unsafe.Add(a, uint32(l6)))
	if eq < 1073741824 {
		cl = eq
		goto V
	}
	e = l6
	goto s
ct:
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+87)))
	if kz&1 == 0 {
		goto W
	}
	kA = m.G35
	er = *(*int32)(unsafe.Add(a, uint32(kA)+48))
	if er == 0 {
		goto W
	}
	es = *(*int32)(unsafe.Add(a, uint32(er)+4))
	if es == 0 {
		goto W
	}
	kB = m.T0[es].(func(*base.Module, int32, int32) int32)(m, l6, l8)
	a = m.M
	z = kB
	goto f
X:
	pa = *(*float64)(unsafe.Add(a, uint32(l6)+8))
	ky = m.Env.PyFloat_FromDouble(m, base.F64_sub(pa, dQ))
	a = m.M
	z = ky
	goto f
cv:
	dQ = base.F64_convert_i32_s(ep)
	goto X
cu:
	j4 = m.Env.PyLong_AsDouble(m, l8)
	a = m.M
	if base.F64_ne(j4, float64(-1)) != 0 {
		dQ = j4
		goto X
	}
	kx = m.Env.PyErr_Occurred(m)
	a = m.M
	if kx == 0 {
		dQ = float64(-1)
		goto X
	}
	goto M
W:
	et = *(*int32)(unsafe.Add(a, uint32(bh)+48))
	if et == 0 {
		goto t
	}
	eu = *(*int32)(unsafe.Add(a, uint32(et)+4))
	if eu == 0 {
		goto t
	}
	kC = m.G41
	ev = m.T0[eu].(func(*base.Module, int32, int32) int32)(m, l6, l8)
	a = m.M
	if kC != ev {
		z = ev
		goto f
	}
	kD = m.G41
	ew = *(*int32)(unsafe.Add(a, uint32(kD)))
	if 1073741823 < ew {
		goto t
	}
	kE = m.G41
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(kE))) = ex
	if ex != 0 {
		goto t
	}
	kF = m.G41
	m.Env.X_Py_Dealloc(m, kF)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 45
	kG = *(*int32)(unsafe.Add(a, uint32(l8)+4))
	kH = *(*int32)(unsafe.Add(a, uint32(kG)+12))
	kI = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = kJ
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = kH
	kK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 48
	kL = m.G10
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	kN = m.Env.PyErr_Format(m, kM, kK+98679, b+16)
	a = m.M
	n = l7
	o = u
	p = 391
	goto b
cp:
	lc = m.Env.PyNumber_Subtract(m, l6, l8)
	a = m.M
	z = lc
	goto f
Y:
	eG = *(*int32)(unsafe.Add(a, uint32(ck)+48))
	if eG == 0 {
		goto u
	}
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+4))
	if eH == 0 {
		goto u
	}
	k0 = m.G41
	eI = m.T0[eH].(func(*base.Module, int32, int32) int32)(m, l6, l8)
	a = m.M
	if k0 != eI {
		z = eI
		goto f
	}
	k1 = m.G41
	eJ = *(*int32)(unsafe.Add(a, uint32(k1)))
	if 1073741823 < eJ {
		goto u
	}
	k2 = m.G41
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(k2))) = eK
	if eK != 0 {
		goto u
	}
	k3 = m.G41
	m.Env.X_Py_Dealloc(m, k3)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 45
	k4 = *(*int32)(unsafe.Add(a, uint32(l8)+4))
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)+12))
	k6 = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k7
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k5
	k8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 48
	k9 = m.G10
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	lb = m.Env.PyErr_Format(m, la, k8+98679, b+32)
	a = m.M
	n = l7
	o = u
	p = 391
	goto b
cq:
	kW = m.G35
	if ck != kW {
		goto Y
	}
	eF = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if 15 < uint32(eF) {
		goto cw
	}
	kX = *(*int32)(unsafe.Add(a, uint32(l6)+12))
	dR = base.F64_convert_i32_s(kX * (1 - eF&3))
aP:
	pb = *(*float64)(unsafe.Add(a, uint32(l8)+8))
	kZ = m.Env.PyFloat_FromDouble(m, base.F64_sub(dR, pb))
	a = m.M
	z = kZ
	goto f
aO:
	kU = m.G36
	eD = *(*int32)(unsafe.Add(a, uint32(kU)+48))
	if eD == 0 {
		goto Y
	}
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+4))
	if eE == 0 {
		goto Y
	}
	kV = m.T0[eE].(func(*base.Module, int32, int32) int32)(m, l6, l8)
	a = m.M
	z = kV
	goto f
cr:
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(l8)+8)))
	if kT&1 == 0 {
		goto aO
	}
	eC = *(*int32)(unsafe.Add(a, uint32(l6)))
	if eC < 1073741824 {
		cl = eC
		goto V
	}
	e = l6
	goto s
cs:
	kR = *(*int32)(unsafe.Add(a, uint32(l6)+12))
	kS = m.Env.PyLong_FromSsize_t(m, kR*(1-ey&3)-eA)
	a = m.M
	z = kS
	goto f
cw:
	j5 = m.Env.PyLong_AsDouble(m, l6)
	a = m.M
	if base.F64_ne(j5, float64(-1)) != 0 {
		dR = j5
		goto aP
	}
	kY = m.Env.PyErr_Occurred(m)
	a = m.M
	if kY != 0 {
		goto M
	}
	dR = float64(-1)
	goto aP
g:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l0
	e1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < e1 {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = e1 + 1
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l4
	lt = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	e2 = 0
	bk = m.Env.PyObject_VectorcallMethod(m, lu, b+48, int32(-2147483645), e2)
	a = m.M
	e3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < e3 {
		goto aQ
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = e4
	if e4 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if bk != 0 {
		goto cy
	}
	n = e
	o = e2
	p = 393
	goto b
aR:
	if e0 == 0 {
		goto m
	}
	goto g
v:
	e0 = base.B2i32(bj < 1)
	goto aR
Z:
	if aI == 0 {
		goto g
	}
	if aF&2 != 0 {
		goto cz
	}
	eZ = aI
cA:
	bj = eZ
	goto v
cB:
	lr = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ls = *(*int32)(unsafe.Add(a, uint32(J)+12))
	aI = lr - ls
	goto Z
w:
	eY = 0
	if eY <= aH {
		e0 = aH
		goto aR
	}
	dz = l5
	dA = e
	dB = l8
	dC = b
	dD = 0
	dE = q
	dF = eY
	dG = 392
	goto am
aM:
	lp = m.Env.PyObject_RichCompare(m, e, J, int32(1))
	a = m.M
	lq = Fn5573(m, lp)
	a = m.M
	aH = lq
	goto w
cn:
	lm = m.G36
	if eN != lm {
		goto aM
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if aF != cn {
		goto cC
	}
	aG = int32(uint32(aF) >> 3)
cD:
	if aG == 0 {
		goto g
	}
	if aG == 1 {
		goto cB
	}
	eW = aG<<2 + 8
	cp = aG
	cq = e + eW
	cr = J + eW
cE:
	ln = *(*int32)(unsafe.Add(a, uint32(cq)))
	lo = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = ln - lo
	if uint32(cp) < 2 {
		aI = cs
		goto Z
	}
	eX = -4
	if cs == 0 {
		cp = cp + -1
		cq = cq + eX
		cr = cr + eX
		goto cE
	}
	aI = cs
	goto Z
co:
	if uint64(base.I64_reinterpret_f64(aC)<<1) < 18437736874454810624 {
		goto cF
	}
	if base.F64_le(aC, float64(0)) == 0 {
		goto m
	}
	goto g
cF:
	eO = cm & 3
	if base.F64_ge(aC, float64(0)) == 0 {
		goto cG
	}
	if 1 < uint32(eO) {
		goto m
	}
	if base.F64_lt(aC, float64(1.073741824e+09)) != 0 {
		goto g
	}
cH:
	K = m.Env.PyObject_RichCompare(m, e, J, int32(1))
	a = m.M
	if K != 0 {
		goto cI
	}
	n = e
	o = u
	p = 392
	goto b
cG:
	if eO == 0 {
		goto g
	}
	if base.F64_gt(aC, float64(-1.073741824e+09)) != 0 {
		goto m
	}
	goto cH
cI:
	lh = m.G31
	if K == lh {
		goto aS
	}
	li = m.G30
	if K == li {
		goto aS
	}
	lj = m.G5
	if K != lj {
		goto cJ
	}
aS:
	lk = m.G31
	bi = base.B2i32(K == lk)
cK:
	eP = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eP {
		aH = bi
		goto w
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eQ
	if eQ != 0 {
		aH = bi
		goto w
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	aH = bi
	goto w
cJ:
	ll = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	bi = ll
	goto cK
cC:
	eR = 3
	co = aF & eR
	eS = cn & eR
	if !(uint32(co) <= uint32(eS)) {
		bj = -1
		goto v
	}
	if !(uint32(eS) <= uint32(co)) {
		bj = 1
		goto v
	}
	eT = 3
	eU = int32(uint32(aF) >> (uint(eT) % 32))
	eV = (eU - int32(uint32(cn)>>(uint(eT)%32))) * (1 - co)
	if eV != 0 {
		bj = eV
		goto v
	}
	aG = eU
	goto cD
cz:
	eZ = 0 - aI
	goto cA
cy:
	e5 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < e5 {
		goto aT
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = e6
	if e6 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l1
	e7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < e7 {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = e7 + 1
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l8
	lv = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l1
	e8 = 0
	bl = m.Env.PyObject_VectorcallMethod(m, lw, b+48, int32(-2147483646), e8)
	a = m.M
	e9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < e9 {
		goto aU
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = fa
	if fa != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if bl == 0 {
		n = e
		o = e8
		p = 394
		goto b
	}
	fb = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fb {
		goto aV
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = fc
	if fc != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aV:
	fd = m.G5
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741824 <= fe {
		goto ci
	}
	ff = fe
	fg = e
	goto aJ
aa:
	n = c
	o = u
	p = 398
	goto b
bP:
	fq = m.Env.PyErr_Occurred(m)
	a = m.M
	if fq == 0 {
		goto cM
	}
	lz = m.G11
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	lB = m.Env.PyErr_GivenExceptionMatches(m, fq, lA)
	a = m.M
	if lB == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cM:
	fr = Fn5459(m, ct)
	a = m.M
	if fr == 0 {
		goto aa
	}
	L = fr
	goto av
bQ:
	lF = m.Env.PyObject_GetAttr(m, L, fs)
	a = m.M
	f = lF
	goto bR
aW:
	if 1073741823 < cw {
		j = bm
		goto N
	}
	fD = cw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fD
	if fD != 0 {
		j = bm
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = bm
	goto N
x:
	if aK == 0 {
		goto aa
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(f)))
	bm = aK
	cw = lQ
	goto aW
cN:
	fB = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if fz != 0 {
		goto cO
	}
	cv = fB
cP:
	fC = base.I32_div_s(cv, int32(2))
	lP = m.Env.PyLong_FromLong(m, fC-base.B2i32(cv < fC<<1))
	a = m.M
	aK = lP
	goto x
bS:
	lO = m.Env.PyNumber_FloorDivide(m, f, fw)
	a = m.M
	aK = lO
	goto x
bT:
	fz = cu & 2
	fA = int32(uint32(cu) >> 3)
	if fA == 1 {
		goto cN
	}
	if fA != 2 {
		goto cQ
	}
	pg = int64(*(*uint32)(unsafe.Add(a, uint32(f)+16)))
	ph = int64(*(*uint32)(unsafe.Add(a, uint32(f)+12)))
	j6 = pg<<30 | ph
	if fz != 0 {
		goto cR
	}
	dS = j6
cS:
	j7 = base.I64_div_s(dS, int64(2))
	lJ = m.Env.PyLong_FromLongLong(m, j7-base.I64_extend_i32_u(base.B2i32(dS < j7<<1)))
	a = m.M
	aK = lJ
	goto x
bU:
	fy = fx + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = fy
	bm = f
	cw = fy
	goto aW
cQ:
	lK = m.G36
	lL = *(*int32)(unsafe.Add(a, uint32(lK)+48))
	lM = *(*int32)(unsafe.Add(a, uint32(lL)+116))
	lN = m.T0[lM].(func(*base.Module, int32, int32) int32)(m, f, fw)
	a = m.M
	aK = lN
	goto x
cR:
	dS = 0 - j6
	goto cS
cO:
	cv = 0 - fB
	goto cP
n:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ao
	if ao == 0 {
		F = c
		G = j
		H = X
		goto e
	}
	goto bY
cT:
	fI = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if fG != 0 {
		goto cU
	}
	fJ = fI
cV:
	ma = m.Env.PyLong_FromLong(m, fJ+1)
	a = m.M
	ao = ma
	goto n
bV:
	lY = m.G35
	if fE != lY {
		goto cW
	}
	pc = *(*float64)(unsafe.Add(a, uint32(j)+8))
	lZ = m.Env.PyFloat_FromDouble(m, base.F64_add(pc, float64(1)))
	a = m.M
	ao = lZ
	goto n
bW:
	fG = cx & 2
	fH = int32(uint32(cx) >> 3)
	if fH == 1 {
		goto cT
	}
	if fH != 2 {
		goto cX
	}
	pi = int64(*(*uint32)(unsafe.Add(a, uint32(j)+16)))
	pj = int64(*(*uint32)(unsafe.Add(a, uint32(j)+12)))
	j8 = pi<<30 | pj
	if fG != 0 {
		goto cY
	}
	j9 = j8
cZ:
	lT = m.Env.PyLong_FromLongLong(m, j9+1)
	a = m.M
	ao = lT
	goto n
cX:
	lU = m.G36
	lV = *(*int32)(unsafe.Add(a, uint32(lU)+48))
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	lX = m.T0[lW].(func(*base.Module, int32, int32) int32)(m, j, aL)
	a = m.M
	ao = lX
	goto n
cY:
	j9 = 0 - j8
	goto cZ
cW:
	l9 = m.Env.PyNumber_Add(m, j, aL)
	a = m.M
	ao = l9
	goto n
cU:
	fJ = 0 - fI
	goto cV
c0:
	mR = *(*int32)(unsafe.Add(a, uint32(c)))
	g = mR
	goto a
d:
	f8 = *(*int32)(unsafe.Add(a, uint32(r)))
	if f8 < 1073741824 {
		cJ = r
		f9 = f8
		goto b2
	}
	cK = r
	goto ay
i:
	if Y == 0 {
		goto c0
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	r = mQ
	goto d
y:
	Y = int32(uint32(bq) >> 31)
	goto i
ab:
	if aP == 0 {
		g = h
		goto a
	}
	if aN&2 != 0 {
		goto c1
	}
	f7 = aP
c2:
	bq = f7
	goto y
c3:
	mO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	mP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aP = mO - mP
	goto ab
aX:
	Y = int32(uint32(f2) >> 31)
	goto i
j:
	if 0 <= S {
		Y = S
		goto i
	}
	F = c
	G = c
	H = X
	goto e
ac:
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
	S = cI
	goto j
k:
	P = m.Env.PyObject_RichCompare(m, d, c, int32(0))
	a = m.M
	if P != 0 {
		goto c4
	}
	F = c
	G = c
	H = X
	goto e
b0:
	mk = m.G36
	if aM != mk {
		goto c5
	}
	if d == c {
		g = h
		goto a
	}
	fR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ml = m.G36
	if fR != ml {
		goto c6
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aN != cA {
		goto c7
	}
	aO = int32(uint32(aN) >> 3)
c8:
	if aO == 0 {
		g = h
		goto a
	}
	if aO == 1 {
		goto c3
	}
	fX = aO<<2 + 8
	cC = aO
	cD = d + fX
	cE = c + fX
c9:
	mm = *(*int32)(unsafe.Add(a, uint32(cD)))
	mn = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = mm - mn
	if uint32(cC) < 2 {
		aP = cF
		goto ab
	}
	fY = -4
	if cF == 0 {
		cC = cC + -1
		cD = cD + fY
		cE = cE + fY
		goto c9
	}
	aP = cF
	goto ab
b1:
	md = m.G36
	if fN != md {
		goto k
	}
	aD = *(*float64)(unsafe.Add(a, uint32(d)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(cz) {
		goto da
	}
	me = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.F64_lt(aD, base.F64_convert_i32_s(me*(1-cz&3))) != 0 {
		r = d
		goto d
	}
	g = h
	goto a
da:
	if uint64(base.I64_reinterpret_f64(aD)<<1) < 18437736874454810624 {
		goto db
	}
	if base.F64_lt(aD, float64(0)) != 0 {
		r = d
		goto d
	}
	g = h
	goto a
db:
	fO = cz & 3
	if base.F64_ge(aD, float64(0)) == 0 {
		goto dc
	}
	if 1 < uint32(fO) {
		g = h
		goto a
	}
	if base.F64_lt(aD, float64(1.073741824e+09)) != 0 {
		r = d
		goto d
	}
dd:
	N = m.Env.PyObject_RichCompare(m, d, c, int32(0))
	a = m.M
	if N != 0 {
		goto de
	}
	F = c
	G = c
	H = X
	goto e
dc:
	if fO == 0 {
		r = d
		goto d
	}
	if base.F64_gt(aD, float64(-1.073741824e+09)) != 0 {
		g = h
		goto a
	}
	goto dd
de:
	mf = m.G31
	if N == mf {
		goto aY
	}
	mg = m.G30
	if N == mg {
		goto aY
	}
	mh = m.G5
	if N != mh {
		goto df
	}
aY:
	mi = m.G31
	bn = base.B2i32(N == mi)
dg:
	fP = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fP {
		S = bn
		goto j
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fQ
	if fQ == 0 {
		cH = N
		cI = bn
		goto ac
	}
	S = bn
	goto j
df:
	mj = m.Env.PyObject_IsTrue(m, N)
	a = m.M
	bn = mj
	goto dg
c5:
	mv = m.G17
	if aM != mv {
		goto dh
	}
	if d == c {
		g = h
		goto a
	}
	mw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mx = m.G17
	if mw != mx {
		goto k
	}
	f2 = m.Env.PyUnicode_Compare(m, d, c)
	a = m.M
	if f2 != -1 {
		goto aX
	}
	my = m.Env.PyErr_Occurred(m)
	a = m.M
	if my == 0 {
		goto aX
	}
	F = c
	G = c
	H = X
	goto e
c6:
	mo = m.G35
	if fR != mo {
		goto k
	}
	aE = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(cG) {
		goto di
	}
	mp = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.F64_gt(aE, base.F64_convert_i32_s(mp*(1-cG&3))) != 0 {
		r = d
		goto d
	}
	g = h
	goto a
c7:
	fS = 3
	cB = aN & fS
	fT = cA & fS
	if !(uint32(cB) <= uint32(fT)) {
		bq = -1
		goto y
	}
	if !(uint32(fT) <= uint32(cB)) {
		bq = 1
		goto y
	}
	fU = 3
	fV = int32(uint32(aN) >> (uint(fU) % 32))
	fW = (fV - int32(uint32(cA)>>(uint(fU)%32))) * (1 - cB)
	if fW != 0 {
		bq = fW
		goto y
	}
	aO = fV
	goto c8
di:
	if uint64(base.I64_reinterpret_f64(aE)<<1) < 18437736874454810624 {
		goto dj
	}
	if base.F64_gt(aE, float64(0)) != 0 {
		r = d
		goto d
	}
	g = h
	goto a
dj:
	fZ = cG & 3
	if base.F64_ge(aE, float64(0)) == 0 {
		goto dk
	}
	if 1 < uint32(fZ) {
		r = d
		goto d
	}
	if base.F64_lt(aE, float64(1.073741824e+09)) != 0 {
		g = h
		goto a
	}
dl:
	O = m.Env.PyObject_RichCompare(m, d, c, int32(0))
	a = m.M
	if O != 0 {
		goto dm
	}
	F = c
	G = c
	H = X
	goto e
dk:
	if fZ == 0 {
		g = h
		goto a
	}
	if base.F64_gt(aE, float64(-1.073741824e+09)) != 0 {
		r = d
		goto d
	}
	goto dl
dm:
	mq = m.G31
	if O == mq {
		goto aZ
	}
	mr = m.G30
	if O == mr {
		goto aZ
	}
	ms = m.G5
	if O != ms {
		goto dn
	}
aZ:
	mt = m.G31
	bo = base.B2i32(O == mt)
do:
	f0 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < f0 {
		S = bo
		goto j
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = f1
	if f1 == 0 {
		cH = O
		cI = bo
		goto ac
	}
	S = bo
	goto j
dn:
	mu = m.Env.PyObject_IsTrue(m, O)
	a = m.M
	bo = mu
	goto do
dh:
	mz = m.G37
	if aM != mz {
		goto dp
	}
	if d == c {
		g = h
		goto a
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mA = m.G37
	if f3 != mA {
		goto dq
	}
	mB = Fn5637(m, d, c)
	a = m.M
	Y = mB
	goto i
dp:
	mE = m.G38
	if aM != mE {
		goto k
	}
	if d == c {
		g = h
		goto a
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mF = m.G38
	if f4 != mF {
		goto dr
	}
	mG = Fn5639(m, d, c)
	a = m.M
	Y = mG
	goto i
dq:
	mC = m.G38
	if f3 != mC {
		goto k
	}
	mD = Fn5638(m, d, c)
	a = m.M
	Y = mD
	goto i
dr:
	mH = m.G37
	if f4 != mH {
		goto k
	}
	mI = Fn5640(m, d, c)
	a = m.M
	Y = mI
	goto i
c4:
	mJ = m.G31
	if P == mJ {
		goto a0
	}
	mK = m.G30
	if P == mK {
		goto a0
	}
	mL = m.G5
	if P != mL {
		goto ds
	}
a0:
	mM = m.G31
	bp = base.B2i32(P == mM)
dt:
	f5 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < f5 {
		S = bp
		goto j
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = f6
	if f6 != 0 {
		S = bp
		goto j
	}
	cH = P
	cI = bp
	goto ac
ds:
	mN = m.Env.PyObject_IsTrue(m, P)
	a = m.M
	bp = mN
	goto dt
c1:
	f7 = 0 - aP
	goto c2
b5:
	gh = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gh {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = gh + 1
du:
	cO = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	gi = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < gi {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = gi + 1
dv:
	mU = m.Env.PyException_GetTraceback(m, Z)
	a = m.M
	br = Z
	aa = cO
	ab = mU
	goto b6
a1:
	a6 = jj
	a7 = ah
	a8 = jk
	a9 = s
	ba = jl
	bb = jm
	bc = jn
	goto r
a2:
	jf = m.G5
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	if 1073741823 < jg {
		ji = jf
		goto dw
	}
	jh = m.G5
	*(*int32)(unsafe.Add(a, uint32(jh))) = jg + 1
	ji = jh
dw:
	dH = ji
	dI = ja
	dJ = jb
	dK = A
	dL = jc
	dM = b
	dN = jd
	dO = q
	dP = je
	goto bE
o:
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dy
	Fn5428(m, aa)
	a = m.M
	Fn5428(m, br)
	a = m.M
	Fn5428(m, ab)
	a = m.M
	ja = dy
	jb = a4
	jc = a5
	jd = s
	je = dy
	goto a2
a3:
	m.Env.X_Py_Dealloc(m, i7)
	a = m.M
	a4 = i8
	a5 = i9
	goto o
cf:
	ah = Fn5643(m, l5, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ah
	iP = 0
	if ah != 0 {
		goto dx
	}
	b2 = 443
	b3 = iP
	goto R
h:
	gK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gK
	bw = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bw == gK {
		goto ad
	}
	gL = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gL {
		goto ad
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = gM
	if gM != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
ad:
	gN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gN
	bx = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bx == gN {
		goto ae
	}
	gO = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gO {
		goto ae
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = gP
	if gP != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
ae:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cS
	gQ = *(*int32)(unsafe.Add(a, uint32(v)+88))
	if gQ == cS {
		k = cS
		goto dy
	}
	nb = *(*int32)(unsafe.Add(a, uint32(gQ)+4))
	k = nb
dy:
	nc = m.G77
	ad = *(*int32)(unsafe.Add(a, uint32(nc)))
	nd = m.G76
	if k == ad {
		goto af
	}
	w = *(*int32)(unsafe.Add(a, uint32(nd)))
	if k == w {
		goto af
	}
	ne = *(*int32)(unsafe.Add(a, uint32(k)+4))
	nf = *(*int32)(unsafe.Add(a, uint32(ne)+84))
	if -1 < nf {
		goto a4
	}
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if ng&64 == 0 {
		goto a4
	}
	if ad == 0 {
		goto dz
	}
	aS = 1
	if k == ad {
		t = aS
		goto c
	}
	if k == w {
		t = aS
		goto c
	}
	cT = *(*int32)(unsafe.Add(a, uint32(k)+172))
	if cT != 0 {
		goto dA
	}
	cU = k
dB:
	if cU == 0 {
		goto dC
	}
	gR = *(*int32)(unsafe.Add(a, uint32(cU)+128))
	if gR != ad {
		cU = gR
		goto dB
	}
	t = aS
c:
	by = t
ag:
	g0 = by
dD:
	if g0 == 0 {
		goto dE
	}
af:
	g1 = m.G1
	Fn5456(m, g1+44861, 401, g1+939)
	a = m.M
	Fn5593(m, v, b+124, b+120, b+116)
	a = m.M
	nm = m.G5
	if l2 != nm {
		goto z
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < g2 {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = g2 + 1
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	g3 = 0
	nn = m.G1
	no = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[13])))
	bz = m.Env.PyObject_VectorcallMethod(m, no, b+48, int32(-2147483645), g3)
	a = m.M
	Fn5428(m, l0)
	a = m.M
	if bz != 0 {
		goto dG
	}
	dp = 404
	dq = g3
a5:
	dr = 0
	a6 = dr
	a7 = l5
	a8 = l8
	a9 = dr
	ba = dr
	bb = dp
	bc = dq
	goto r
b7:
	gm = m.Env.PyErr_Occurred(m)
	a = m.M
	if gm == 0 {
		goto dH
	}
	mX = m.G11
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	mZ = m.Env.PyErr_GivenExceptionMatches(m, gm, mY)
	a = m.M
	if mZ == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dH:
	gn = Fn5459(m, cP)
	a = m.M
	if gn == 0 {
		goto h
	}
	B = gn
	goto aC
b8:
	m3 = m.Env.PyObject_GetAttr(m, B, gp)
	a = m.M
	C = m3
	goto b9
a6:
	m.Env.X_Py_Dealloc(m, gJ)
	a = m.M
	goto h
cc:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bv == 0 {
		goto h
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < gH {
		goto h
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = gI
	if gI != 0 {
		goto h
	}
	gJ = bv
	goto a6
ca:
	if 1073741823 < bs {
		goto h
	}
	gG = bs + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gG
	if gG == 0 {
		gJ = B
		goto a6
	}
	goto h
cb:
	ap = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(C)+8))
	gs = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gs {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = gs + 1
dI:
	gt = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gt {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = gt + 1
dJ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aq
	cQ = 5
	cR = b + 48
	gu = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gu {
		T = ap
		ac = aq
		bt = cQ
		bu = cR
		goto P
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gv
	if gv != 0 {
		T = ap
		ac = aq
		bt = cQ
		bu = cR
		goto P
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	T = ap
	ac = aq
	bt = cQ
	bu = cR
	goto P
ce:
	m9 = m.G35
	if gD == m9 {
		pf = *(*float64)(unsafe.Add(a, uint32(s)+8))
		ds = base.F64_eq(pf, float64(0))
		goto aF
	}
	gE = 0
	na = m.Env.PyObject_RichCompare(m, s, gC, int32(2))
	a = m.M
	gF = Fn5573(m, na)
	a = m.M
	if gE <= gF {
		ds = gF
		goto aF
	}
	b2 = 438
	b3 = gE
	goto R
ah:
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(dj))) = aZ
	*(*int32)(unsafe.Add(a, uint32(dm))) = aZ
	*(*int32)(unsafe.Add(a, uint32(dl))) = aZ
	a6 = dk
	a7 = l5
	a8 = l8
	a9 = aZ
	ba = dn
	bb = do
	bc = aZ
	goto r
A:
	b1 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ag
	Fn5428(m, bX)
	a = m.M
	Fn5428(m, bW)
	a = m.M
	Fn5428(m, bY)
	a = m.M
	Fn5428(m, ag)
	a = m.M
	Fn5594(m, b1, b+100, b+96, b+92)
	a = m.M
	Fn5593(m, b1, b+112, b+108, b+104)
	a = m.M
	iE = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < iE {
		goto a7
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = iF
	if iF != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
a7:
	oP = *(*int32)(unsafe.Add(a, uint32(b)+100))
	oQ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	oR = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn5585(m, b1, oP, oQ, oR)
	a = m.M
	oS = *(*int32)(unsafe.Add(a, uint32(b)+112))
	oT = *(*int32)(unsafe.Add(a, uint32(b)+108))
	oU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn5484(m, b1, oS, oT, oU)
	a = m.M
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = di
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = di
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = di
	dj = b + 96
	dk = bV
	dl = b + 92
	dm = b + 100
	dn = bZ
	do = b0
	goto ah
l:
	bV = au
	bW = av
	bX = aw
	bY = ax
	bZ = 0
	b0 = ay
	az = i
	goto A
B:
	iD = 0
	bV = iD
	bW = bQ
	bX = iD
	bY = bR
	bZ = bS
	b0 = bT
	az = bU
	goto A
C:
	bQ = 0
	bR = bM
	bS = bN
	bT = bO
	bU = bP
	goto B
a8:
	iC = 0
	bV = at
	bW = iC
	bX = iC
	bY = iA
	bZ = x
	b0 = iB
	az = l
	goto A
ai:
	Fn5428(m, df)
	a = m.M
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dh
	oO = *(*int32)(unsafe.Add(a, uint32(bL)))
	Fn5428(m, oO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bL))) = dh
	Fn5585(m, v, aa, br, ab)
	a = m.M
	ja = de
	jb = l5
	jc = l8
	jd = dh
	je = dg
	goto a2
dE:
	nx = m.G63
	ny = *(*int32)(unsafe.Add(a, uint32(nx)))
	nz = Fn5584(m, v, ny)
	a = m.M
	if nz == 0 {
		goto dK
	}
	hf = m.G1
	Fn5456(m, hf+44861, 401, hf+939)
	a = m.M
	Fn5593(m, v, b+116, b+120, b+124)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+120))
	hg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hg {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = hg + 1
dL:
	c5 = 0
	nA = m.G5
	if l2 != nA {
		goto dM
	}
	x = 0
	l = i
aj:
	n4 = m.G1
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[11])))
	hH = Fn5642(m, l8, n5)
	a = m.M
	if 0 <= hH {
		goto dN
	}
	bQ = c5
	bR = 0
	bS = x
	bT = 420
	bU = l
	goto B
a4:
	nk = m.Env.PyErr_GivenExceptionMatches(m, k, ad)
	a = m.M
	if nk != 0 {
		goto af
	}
	nl = m.Env.PyErr_GivenExceptionMatches(m, k, w)
	a = m.M
	g0 = nl
	goto dD
dz:
	gV = 1
	if k == w {
		t = gV
		goto c
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(k)+172))
	if cZ == 0 {
		goto dO
	}
	gW = *(*int32)(unsafe.Add(a, uint32(cZ)+8))
	if 1 <= gW {
		goto dP
	}
	by = 0
	goto ag
dC:
	nh = m.G14
	if ad == nh {
		t = aS
		goto c
	}
	cY = k
dQ:
	if cY == 0 {
		goto dR
	}
	gU = *(*int32)(unsafe.Add(a, uint32(cY)+128))
	if gU != w {
		cY = gU
		goto dQ
	}
	t = aS
	goto c
dA:
	gS = *(*int32)(unsafe.Add(a, uint32(cT)+8))
	if !(1 <= gS) {
		by = 0
		goto ag
	}
	cV = cT + 16
	cW = gS + -1
dS:
	gT = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = base.B2i32(gT == ad) | base.B2i32(gT == w)
	if cX != 0 {
		t = cX
		goto c
	}
	if cW != 0 {
		cV = cV + 4
		cW = cW + -1
		goto dS
	}
	t = cX
	goto c
dR:
	ni = m.G14
	by = base.B2i32(w == ni)
	goto ag
dO:
	c2 = k
dT:
	if c2 == 0 {
		goto dU
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(c2)+128))
	if gZ != w {
		c2 = gZ
		goto dT
	}
	t = gV
	goto c
dP:
	c0 = cZ + 16
	c1 = gW + -1
dV:
	gX = *(*int32)(unsafe.Add(a, uint32(c0)))
	gY = base.B2i32(gX == w)
	if gX == w {
		t = gY
		goto c
	}
	if c1 != 0 {
		c0 = c0 + 4
		c1 = c1 + -1
		goto dV
	}
	t = gY
	goto c
dU:
	nj = m.G14
	t = base.B2i32(w == nj)
	goto c
z:
	g6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < g6 {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = g6 + 1
dW:
	np = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[14])))
	nq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g8 = *(*int32)(unsafe.Add(a, uint32(nq)+72))
	if g8 == 0 {
		goto dX
	}
	nr = m.T0[g8].(func(*base.Module, int32, int32) int32)(m, l0, g7)
	a = m.M
	ar = nr
dY:
	g9 = 405
	if ar != 0 {
		goto dZ
	}
	c3 = 0
	a6 = c3
	a7 = l5
	a8 = l8
	a9 = c3
	ba = c3
	bb = g9
	bc = l0
	goto r
dG:
	g4 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < g4 {
		goto z
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = g5
	if g5 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	goto z
dX:
	ns = m.Env.PyObject_GetAttr(m, l0, g7)
	a = m.M
	ar = ns
	goto dY
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l8
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	nt = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ar
	ha = 0
	bA = m.Env.PyObject_VectorcallMethod(m, nu, b+48, int32(-2147483637), ha)
	a = m.M
	Fn5428(m, l0)
	a = m.M
	hb = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hb {
		goto a9
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hc
	if hc != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
a9:
	if bA == 0 {
		dp = g9
		dq = ha
		goto a5
	}
	hd = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hd {
		goto ba
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = he
	if he != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
ba:
	nv = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn5428(m, nv)
	a = m.M
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c4
	nw = *(*int32)(unsafe.Add(a, uint32(b)+120))
	de = c4
	bL = b + 116
	df = nw
	dg = c4
	goto ai
dK:
	ie = *(*int32)(unsafe.Add(a, uint32(v)+88))
	if ie != 0 {
		goto d0
	}
	ig = 0
d1:
	or = m.G65
	os = *(*int32)(unsafe.Add(a, uint32(or)))
	ot = m.G64
	ou = *(*int32)(unsafe.Add(a, uint32(ot)))
	ov = Fn5492(m, ig, ou, os)
	a = m.M
	if ov == 0 {
		goto d2
	}
	ih = m.G1
	Fn5456(m, ih+44861, 401, ih+939)
	a = m.M
	ii = b + 124
	ij = b + 120
	ik = b + 116
	Fn5593(m, v, ii, ij, ik)
	a = m.M
	ow = m.Env.PyThreadState_Get(m)
	a = m.M
	ox = *(*int32)(unsafe.Add(a, uint32(b)+124))
	oy = *(*int32)(unsafe.Add(a, uint32(b)+120))
	oz = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn5484(m, ow, ox, oy, oz)
	a = m.M
	il = 0
	dj = ij
	dk = il
	dl = ik
	dm = ii
	dn = il
	do = 433
	goto ah
dM:
	nB = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[16])))
	nC = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hi = *(*int32)(unsafe.Add(a, uint32(nC)+72))
	if hi == 0 {
		goto d3
	}
	nD = m.T0[hi].(func(*base.Module, int32, int32) int32)(m, i, hh)
	a = m.M
	Q = nD
d4:
	bB = 410
	c6 = 0
	if Q != 0 {
		goto d5
	}
	c7 = 0
	au = c6
	av = c7
	aw = c7
	ax = c7
	ay = bB
	goto l
d3:
	nE = m.Env.PyObject_GetAttr(m, i, hh)
	a = m.M
	Q = nE
	goto d4
d5:
	nF = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[16])))
	U = Fn5443(m, nG)
	a = m.M
	if U == 0 {
		hj = 0
		au = c6
		av = hj
		aw = Q
		ax = hj
		ay = bB
		goto l
	}
	nH = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[17])))
	nI = *(*int32)(unsafe.Add(a, uint32(U)+4))
	hl = *(*int32)(unsafe.Add(a, uint32(nI)+72))
	if hl == 0 {
		goto d6
	}
	nJ = m.T0[hl].(func(*base.Module, int32, int32) int32)(m, U, hk)
	a = m.M
	ae = nJ
d7:
	if ae != 0 {
		goto d8
	}
	au = c6
	av = 0
	aw = Q
	ax = U
	ay = bB
	goto l
d6:
	nK = m.Env.PyObject_GetAttr(m, U, hk)
	a = m.M
	ae = nK
	goto d7
d8:
	hm = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hm {
		goto bb
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hn
	if hn != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bb:
	ho = 0
	hp = Fn5595(m, Q, ae)
	a = m.M
	if !(ho <= hp) {
		au = 0
		av = ae
		aw = Q
		ax = ho
		ay = bB
		goto l
	}
	hq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < hq {
		goto bc
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = hr
	if hr != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bc:
	hs = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hs {
		goto bd
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ht
	if ht != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bd:
	c8 = 0
	if hp == c8 {
		x = c8
		l = i
		goto aj
	}
	nL = m.G66
	nM = *(*int32)(unsafe.Add(a, uint32(i)+4))
	nN = *(*int32)(unsafe.Add(a, uint32(nL)))
	if nM == nN {
		x = c8
		l = i
		goto aj
	}
	nO = m.G1
	nP = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[16])))
	V = Fn5443(m, nP)
	a = m.M
	if V != 0 {
		goto d9
	}
	hw = 0
ea:
	hx = 0
	au = hx
	av = hx
	aw = 0
	ax = hw
	ay = 417
	goto l
eb:
	hy = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hy {
		goto be
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hz
	if hz != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
be:
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aT
	nU = m.G1
	nV = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nV
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = as
	nW = m.G66
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	D = Fn5445(m, nX, b+52, -2147483646, aT)
	a = m.M
	hA = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hA {
		goto bf
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hB
	if hB != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bf:
	if D != 0 {
		goto ec
	}
	c9 = 0
	au = c9
	av = c9
	aw = c9
	ax = aT
	ay = 416
	goto l
d9:
	nQ = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[17])))
	nR = *(*int32)(unsafe.Add(a, uint32(V)+4))
	hv = *(*int32)(unsafe.Add(a, uint32(nR)+72))
	if hv == 0 {
		goto ed
	}
	nS = m.T0[hv].(func(*base.Module, int32, int32) int32)(m, V, hu)
	a = m.M
	as = nS
ee:
	if as != 0 {
		goto eb
	}
	hw = V
	goto ea
ed:
	nT = m.Env.PyObject_GetAttr(m, V, hu)
	a = m.M
	as = nT
	goto ee
ec:
	nY = Fn5641(m, D, i)
	a = m.M
	if nY == -1 {
		bM = aT
		bN = D
		bO = 418
		bP = i
		goto C
	}
	hC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hC {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = hC + 1
ef:
	hD = *(*int32)(unsafe.Add(a, uint32(D)+4))
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(hD)+87)))
	if nZ&64 == 0 {
		hE = m.G1
		n0 = *(*int32)(unsafe.Add(a, uint32(hD)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = hE + 41088
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = n0
		n1 = m.G10
		n2 = *(*int32)(unsafe.Add(a, uint32(n1)))
		n3 = m.Env.PyErr_Format(m, n2, hE+24481, b)
		a = m.M
		bQ = D
		bR = aT
		bS = D
		bT = 419
		bU = i
		goto B
	}
	hF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hF {
		goto bg
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hG
	if hG != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bg:
	x = D
	l = D
	goto aj
dN:
	if hH == 0 {
		goto eg
	}
	da = 425
	n6 = m.G1
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[19])))
	W = Fn5443(m, n7)
	a = m.M
	if W != 0 {
		goto eh
	}
	bQ = c5
	bR = 0
	bS = x
	bT = da
	bU = l
	goto B
p:
	ic = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ic {
		goto bh
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = id
	if id != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bh:
	oo = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn5428(m, oo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	op = *(*int32)(unsafe.Add(a, uint32(b)+120))
	de = aX
	bL = b + 124
	df = op
	dg = x
	goto ai
bi:
	m.Env.X_Py_Dealloc(m, ib)
	a = m.M
	aX = ia
	goto p
eg:
	h1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < h1 {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = h1 + 1
ei:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	h2 = 0
	ok = m.G1
	ol = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[3])))
	bG = m.Env.PyObject_VectorcallMethod(m, ol, b+48, int32(-2147483645), h2)
	a = m.M
	Fn5428(m, l0)
	a = m.M
	if bG != 0 {
		goto ej
	}
	bM = h2
	bN = x
	bO = 430
	bP = l
	goto C
eh:
	n8 = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[20])))
	n9 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	hJ = *(*int32)(unsafe.Add(a, uint32(n9)+72))
	if hJ == 0 {
		goto ek
	}
	oa = m.T0[hJ].(func(*base.Module, int32, int32) int32)(m, W, hI)
	a = m.M
	R = oa
el:
	if R != 0 {
		goto em
	}
	hK = 0
	bV = hK
	bW = c5
	bX = W
	bY = hK
	bZ = x
	b0 = da
	az = l
	goto A
ek:
	ob = m.Env.PyObject_GetAttr(m, W, hI)
	a = m.M
	R = ob
	goto el
em:
	hL = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hL {
		goto bj
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = hM
	if hM != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bj:
	oc = *(*int32)(unsafe.Add(a, uint32(R)+4))
	od = m.G43
	if oc == od {
		goto en
	}
	bC = -2147483647
	af = R
	aW = 0
	bD = b + 52
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aW
	oe = m.G1
	of = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = of
	at = Fn5445(m, af, bD, bC, 0)
	a = m.M
	Fn5428(m, aW)
	a = m.M
	hR = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hR {
		goto bk
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = hS
	if hS != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bk:
	if at != 0 {
		goto eo
	}
	bM = 0
	bN = x
	bO = da
	bP = l
	goto C
en:
	aU = *(*int32)(unsafe.Add(a, uint32(R)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(R)+12))
	hN = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < hN {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = hN + 1
ep:
	hO = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < hO {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = hO + 1
eq:
	db = 2
	dc = b + 48
	hP = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hP {
		bC = db
		af = aU
		aW = aV
		bD = dc
		goto ak
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hQ
	if hQ != 0 {
		bC = db
		af = aU
		aW = aV
		bD = dc
		goto ak
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	bC = db
	af = aU
	aW = aV
	bD = dc
	goto ak
eo:
	hT = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hT {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = hT + 1
er:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	hU = 0
	og = m.G1
	oh = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[3])))
	bE = m.Env.PyObject_VectorcallMethod(m, oh, b+48, int32(-2147483645), hU)
	a = m.M
	Fn5428(m, l0)
	a = m.M
	if bE == 0 {
		iA = hU
		iB = 427
		goto a8
	}
	hV = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < hV {
		goto bl
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = hW
	if hW != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
bl:
	hX = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < hX {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = hX + 1
es:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l1
	hY = 0
	oi = m.G1
	oj = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[22])))
	bF = m.Env.PyObject_VectorcallMethod(m, oj, b+48, int32(-2147483646), hY)
	a = m.M
	Fn5428(m, l1)
	a = m.M
	if bF == 0 {
		iA = hY
		iB = 428
		goto a8
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < hZ {
		aX = at
		goto p
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = h0
	if h0 == 0 {
		ia = at
		ib = bF
		goto bi
	}
	aX = at
	goto p
ej:
	h3 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < h3 {
		goto bm
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = h4
	if h4 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
bm:
	h5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < h5 {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = h5 + 1
et:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l1
	h6 = 0
	om = m.G1
	on = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[22])))
	bH = m.Env.PyObject_VectorcallMethod(m, on, b+48, int32(-2147483646), h6)
	a = m.M
	Fn5428(m, l1)
	a = m.M
	if bH == 0 {
		bM = h6
		bN = x
		bO = 431
		bP = l
		goto C
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < h7 {
		aX = 0
		goto p
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = h8
	h9 = 0
	if h8 != 0 {
		aX = h9
		goto p
	}
	ia = h9
	ib = bH
	goto bi
d0:
	oq = *(*int32)(unsafe.Add(a, uint32(ie)+4))
	ig = oq
	goto d1
d2:
	oA = m.G71
	oB = *(*int32)(unsafe.Add(a, uint32(oA)))
	oC = Fn5584(m, v, oB)
	a = m.M
	if oC == 0 {
		dp = 401
		dq = 0
		goto a5
	}
	im = m.G1
	Fn5456(m, im+44861, 401, im+939)
	a = m.M
	Fn5593(m, v, b+116, b+120, b+124)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+120))
	in = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < in {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = in + 1
eu:
	io = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < io {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = io + 1
ev:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	oD = m.G1
	oE = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[3])))
	bI = m.Env.PyObject_VectorcallMethod(m, oE, b+48, int32(-2147483645), int32(0))
	a = m.M
	Fn5428(m, l0)
	a = m.M
	if bI != 0 {
		goto ew
	}
	iw = 435
ex:
	bK = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ix = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ix
	Fn5428(m, ix)
	a = m.M
	Fn5594(m, bK, b+104, b+108, b+112)
	a = m.M
	Fn5593(m, bK, b+92, b+96, b+100)
	a = m.M
	iy = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < iy {
		goto bn
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = iz
	if iz != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bn:
	oI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	oJ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	oK = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn5585(m, bK, oI, oJ, oK)
	a = m.M
	oL = *(*int32)(unsafe.Add(a, uint32(b)+92))
	oM = *(*int32)(unsafe.Add(a, uint32(b)+96))
	oN = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn5484(m, bK, oL, oM, oN)
	a = m.M
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aY
	dj = b + 108
	dk = aY
	dl = b + 112
	dm = b + 104
	dn = aY
	do = iw
	goto ah
ew:
	ip = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < ip {
		goto bo
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = iq
	if iq != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
bo:
	ir = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ir {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ir + 1
ey:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l1
	oF = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[22])))
	bJ = m.Env.PyObject_VectorcallMethod(m, oG, b+48, int32(-2147483646), int32(0))
	a = m.M
	Fn5428(m, l1)
	a = m.M
	if bJ == 0 {
		iw = 436
		goto ex
	}
	is = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < is {
		goto bp
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = it
	if it != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
bp:
	iu = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < iu {
		goto bq
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = iv
	if iv != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bq:
	oH = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn5428(m, oH)
	a = m.M
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dd
	de = dd
	bL = b + 124
	df = E
	dg = dd
	goto ai
ch:
	iK = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < iK {
		goto br
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = iL
	if iL != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
br:
	iM = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < iM {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = iM + 1
ez:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l8
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l1
	dt = 0
	oX = m.G1
	oY = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[12])))
	a1 = m.Env.PyObject_VectorcallMethod(m, oY, b+48, int32(-2147483646), dt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a1
	Fn5428(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dt
	if a1 == 0 {
		b2 = 441
		b3 = dt
		goto R
	}
	iN = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < iN {
		a4 = l5
		a5 = l8
		goto o
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = iO
	if iO == 0 {
		i7 = a1
		i8 = l5
		i9 = l8
		goto a3
	}
	a4 = l5
	a5 = l8
	goto o
dx:
	iQ = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < iQ {
		goto bs
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = iR
	if iR != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, l5)
	a = m.M
bs:
	ai = Fn5643(m, l8, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ai
	if ai == 0 {
		iS = 0
		jj = iS
		jk = l8
		jl = iS
		jm = 444
		jn = iP
		goto a1
	}
	iT = *(*int32)(unsafe.Add(a, uint32(l8)))
	if 1073741823 < iT {
		goto bt
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(l8))) = iU
	if iU != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, l8)
	a = m.M
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	oZ = m.G5
	if l2 != oZ {
		goto bu
	}
	iV = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < iV {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = iV + 1
eA:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	du = 0
	o0 = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[13])))
	a2 = m.Env.PyObject_VectorcallMethod(m, o1, b+48, int32(-2147483645), du)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a2
	Fn5428(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = du
	if a2 != 0 {
		goto eB
	}
	dw = 446
	dx = du
bv:
	i4 = 0
	jj = i4
	jk = ai
	jl = i4
	jm = dw
	jn = dx
	goto a1
eC:
	i5 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if i5 <= 1073741823 {
		goto eD
	}
	a4 = ah
	a5 = ai
	goto o
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l0
	iY = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < iY {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = iY + 1
eE:
	o2 = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(o2)+uint32(_consts[14])))
	o3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i0 = *(*int32)(unsafe.Add(a, uint32(o3)+72))
	if i0 == 0 {
		goto eF
	}
	o4 = m.T0[i0].(func(*base.Module, int32, int32) int32)(m, l0, iZ)
	a = m.M
	aj = o4
eG:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aj
	i1 = 447
	if aj != 0 {
		goto eH
	}
	dw = i1
	dx = 0
	goto bv
eB:
	iW = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < iW {
		goto bw
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = iX
	if iX != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	goto bu
eF:
	o5 = m.Env.PyObject_GetAttr(m, l0, iZ)
	a = m.M
	aj = o5
	goto eG
eH:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	o6 = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aj
	dv = 0
	a3 = m.Env.PyObject_VectorcallMethod(m, o7, b+48, int32(-2147483637), dv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a3
	Fn5428(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dv
	i2 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < i2 {
		goto bx
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = i3
	if i3 != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if a3 != 0 {
		goto eC
	}
	dw = i1
	dx = dv
	goto bv
eD:
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = i6
	if i6 != 0 {
		a4 = ah
		a5 = ai
		goto o
	}
	i7 = a3
	i8 = ah
	i9 = ai
	goto a3
}
func Fn7306(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var mL, b, bB, mM, fe, dj, dk, ff, dl, fg, dm, fh, dn, fi, do, fj int32
	var dp, fk, dq, fl, dr, mN, mO, mP, mQ, fm, mR, mS, mT, mU, fn, mV int32
	var mW, mX, mY, fo, mZ, m0, fp, ca, fq, ba, m1, ds, m2, dt, m3, du int32
	var m4, dv, fr, dw, fs, dx, ft, dy, fu, dz, fv, dA, fw, dB, fx, m5 int32
	var m6, fy, m7, m8, m9, na, fz, nb, nc, nd, ne, fA, nf, ng, fB, cb int32
	var fC, bC, nh, fD, fE, ni, nj, nk, c, D, E, F, dC, S, nl, h int32
	var fF, fG, nm, nn, no, g, fH, np, nq, nr, ns, nt, fI, fJ, fK, bD int32
	var fL, cc, fM, nu, nv, fN, fO, dD, nw, fP, dE, T, ai, nx, ny, fQ int32
	var bb, nz, dF, fR, dG, fS, dH, fT, nA, dI, dJ, fU, fV, nB, nC, nD int32
	var fW, fX, fY, fZ, f0, nE, f1, f2, f3, bE, f4, f5, f6, nF, nG, bF int32
	var bG, f7, f8, dK, dL, f9, ga, aj, aH, cd, ce, gb, aI, gc, gd, ge int32
	var gf, bH, nH, dM, nI, dN, gg, gh, cf, bI, bJ, dO, gi, gj, cg, ch int32
	var e, nJ, nK, gk, dP, dQ, nL, gl, nM, nN, gm, nO, nP, nQ, nR, gn int32
	var gp, dR, d, dS, gq, gr, gs, nS, ci, nT, nU, bc, gt, gu, nV, gv int32
	var gw, gx, nW, gy, nX, nY, bd, bK, gz, gA, dT, dU, gB, gC, cj, aJ int32
	var ak, ck, gD, dV, gE, gF, gG, gH, gI, gJ, gK, nZ, dW, gL, gM, gN int32
	var al, dX, am, dY, f, aK, n0, n1, n2, gO, n3, n4, gP, bL, gQ, gR int32
	var gS, gT, cl, n5, n6, gU, aL, gV, n7, n8, gW, gX, cm, gY, n9, gZ int32
	var cn, g0, g1, bM, oa, ob, oc, od, dZ, g2, g3, g4, oe, of, og, co int32
	var g5, cp, g6, L, cq, oh, d0, cr, d1, g7, oi, oj, g8, g9, bN, bO int32
	var ha, hb, hc, hd, he, U, n, ok, ol, hf, om, hg, on, oo, N, hh int32
	var hi, op, oq, cs, hj, d2, hk, hl, hm, d3, hn, ho, hp, hq, hr, or int32
	var os, hs, ot, ht, hu, hv, hw, aM, hx, hy, ou, ov, d4, d5, hz, hA int32
	var ow, ct, cu, bP, d6, d7, aN, hB, hC, cv, aa, ab, hD, ox, d8, hE int32
	var hF, hG, d9, hH, hI, hJ, oy, hK, hL, hM, aO, aP, aQ, aR, oz, oA int32
	var an, ao, ap, aq, hN, oB, oC, hO, hP, cw, oD, hQ, hR, V, ea, hS int32
	var oE, oF, G, be, W, aS, oG, oH, hT, oI, eb, hU, ec, hV, ed, hW int32
	var ee, hX, ef, hY, oJ, oK, oL, hZ, h0, bf, bg, h1, h2, h3, oM, oN int32
	var bQ, bR, h4, h5, eg, eh, h6, h7, cx, aT, cy, ar, h8, O, h9, ia int32
	var ib, ic, id, ie, oO, oP, ig, cz, ih, oQ, ii, ei, oR, oS, oT, ij int32
	var cA, cB, ik, il, im, in, ej, as, at, au, av, io, oU, oV, ip, iq int32
	var cC, oW, ir, is, it, iu, iv, iw, ix, ek, iy, iz, iA, iB, iC, cD int32
	var iD, X, el, iE, oX, H, Y, bh, oY, oZ, iF, o0, em, iG, en, iH int32
	var eo, iI, ep, iJ, eq, iK, o1, o2, o3, iL, iM, P, bi, iN, iO, o4 int32
	var o5, iP, cE, iQ, o6, o7, o8, iR, cF, er, iS, iT, iU, o9, iV, iW int32
	var iX, iY, iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, aw, ax, ay int32
	var az, aA, pa, pb, A, cG, cH, B, C, ja, pc, pd, jb, jc, jd, cI int32
	var pe, je, jf, o, es, jg, aU, I, J, pf, pg, jh, ph, et, ji, eu int32
	var jj, ev, jk, cJ, ew, jl, pi, pj, pk, jm, jn, jo, y, jp, pl, pm int32
	var jq, jr, ex, js, pn, jt, ey, ju, jv, bS, po, pp, pq, pr, ez, jw int32
	var jx, jy, ps, pt, pu, cK, jz, eA, jA, eB, jB, jC, jD, Q, jE, jF int32
	var eC, pv, eD, bj, jG, jH, jI, jJ, eE, pw, px, py, jK, jL, aB, jM int32
	var jN, bk, jO, jP, jQ, pz, pA, bl, bT, jR, jS, eF, eG, jT, jU, aC int32
	var aV, cL, cM, jV, bm, jW, jX, jY, jZ, j0, j1, j2, j3, pB, pC, bn int32
	var bU, j4, j5, eH, eI, j6, j7, aD, cN, aW, cO, j8, bV, j9, ka, kb int32
	var kc, kd, ke, kf, eJ, pD, kg, kh, pE, pF, pG, aE, cP, cQ, aF, aG int32
	var ki, pH, pI, kj, kk, kl, cR, pJ, km, kn, Z, eK, aX, ac, ad, pK int32
	var pL, ko, pM, eL, kp, eM, kq, eN, kr, cS, eO, ks, pN, pO, pP, kt int32
	var ku, z, kv, kw, pQ, pR, kx, ky, eP, kz, pS, kA, eQ, kB, kC, bW int32
	var pT, pU, pV, pW, eR, kD, kE, kF, pX, pY, pZ, eS, kG, eT, kH, kI int32
	var eU, eV, kJ, kK, p0, cT, R, kL, kM, eW, p1, eX, bo, bX, kN, kO int32
	var kP, eY, p2, p3, p4, kQ, kR, bp, bq, kS, kT, kU, kV, kW, kX, p5 int32
	var kY, kZ, p6, p7, p8, k0, k1, k2, k3, k4, k5, eZ, e0, e1, e2, e3 int32
	var ae, br, bs, bt, bu, bv, bw, bx, by, k6, bz, bA, k7, k8, k9, e4 int32
	var e5, e6, e7, e8, e9, fa, fb, la, lb, aY, aZ, a0, a1, a2, a3, a4 int32
	var a5, a6, lc, ld, le, lf, lg, lh, fc, li, lj, lk, ll, lm, ln, lo int32
	var lp, cU, cV, bY, lq, lr, ls, fd, p9, lt, lu, qa, qb, qc, lv, lw int32
	var af, ag, ah, lx, ly, lz, lA, lB, lC, cW, a7, a8, a9, lD, lE, lF int32
	var lG, lH, lI, bZ, p, q, l, i, r, s, t, j, u, v, k, w int32
	var x, cX, lJ, lK, cY, lL, lM, lN, lO, lP, lQ, lR, lS, lT, b0, b1 int32
	var b2, K, b3, b4, b5, b6, cZ, b7, lU, lV, lW, lX, lY, lZ, l4, l5 int32
	var l6, l7, l8, l9, ma, mb, mc, md, c0, me, mf, c1, mg, mh, c2, mi int32
	var mj, c3, mk, ml, c4, mm, mn, c5, mo, mp, c6, mq, mr, c7, ms, mt int32
	var c8, c9, qd, qe, qf, da, mu, mv, db, mw, mx, dc, my, mz, dd, mA int32
	var mB, de, mC, mD, df, mE, mF, dg, mG, mH, dh, mI, mJ, mK, b8, b9 int32
	var di, qg, qh, qi, qj int64
	_, _, _, _, _, _, _, _, _, _, _, _ = nh, nk, od, og, pr, pu, pG, pW, pZ, p8, qc, qf
	mL = m.G0
	b = mL - 304
	m.G0 = b
	di = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = di
	bB = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = mM
	qg = *(*int64)(unsafe.Add(a, uint32(bB)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = qg
	qh = *(*int64)(unsafe.Add(a, uint32(bB)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = qh
	qi = *(*int64)(unsafe.Add(a, uint32(bB)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = qi
	qj = *(*int64)(unsafe.Add(a, uint32(bB)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = qj
	fe = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto aB
	}
	dj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dj < 0 {
		goto v
	}
	if dj == 0 {
		goto aB
	}
	switch l2 {
	case 0:
		goto aC
	case 1:
		goto aD
	case 2:
		goto aE
	case 3:
		goto aF
	case 4:
		goto aG
	case 5:
		goto aH
	case 6:
		goto aI
	case 7:
		goto bY
	default:
	}
bZ:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	bC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bC + 14793
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bC + 24710
	nh = base.B2i32(l2 < 4)
	if l2 < 4 {
		goto b0
	}
	fD = bC + 5792
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fD
	if l2 < 4 {
		goto b2
	}
	fE = 7
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fE
	ni = m.G10
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	nk = m.Env.PyErr_Format(m, nj, bC+98279, b)
	a = m.M
l:
	db = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if db == 0 {
		goto w
	}
	mw = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < mw {
		goto w
	}
	mx = mw + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = mx
	if mx != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
w:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if dc == 0 {
		goto x
	}
	my = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < my {
		goto x
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = mz
	if mz != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
x:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if dd == 0 {
		goto y
	}
	mA = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < mA {
		goto y
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = mB
	if mB != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
y:
	de = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if de == 0 {
		goto z
	}
	mC = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < mC {
		goto z
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = mD
	if mD != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
z:
	df = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if df == 0 {
		goto A
	}
	mE = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < mE {
		goto A
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = mF
	if mF != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
A:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if dg == 0 {
		goto B
	}
	mG = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < mG {
		goto B
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = mH
	if mH != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
B:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if dh == 0 {
		goto C
	}
	mI = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < mI {
		goto C
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = mJ
	if mJ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
C:
	mK = m.G1
	Fn7225(m, mK+14743, 242, mK+772)
	a = m.M
	b8 = 0
	b9 = b
m:
	m.G0 = b9 + 304
	return b8
v:
	da = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if da == 0 {
		goto l
	}
	mu = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < mu {
		goto l
	}
	mv = mu + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = mv
	if mv != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
	goto l
n:
	*(*int32)(unsafe.Add(a, uint32(b+192))) = c8
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 4
	c9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c9 + 14793
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = c9 + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c9 + 24710
	qd = m.G10
	qe = *(*int32)(unsafe.Add(a, uint32(qd)))
	qf = m.Env.PyErr_Format(m, qe, c9+98279, b+176)
	a = m.M
	goto v
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+280))
	E = *(*int32)(unsafe.Add(a, uint32(b)+276))
	F = *(*int32)(unsafe.Add(a, uint32(b)+272))
	dC = *(*int32)(unsafe.Add(a, uint32(b)+264))
	S = *(*int32)(unsafe.Add(a, uint32(b)+260))
	nl = *(*int32)(unsafe.Add(a, uint32(b)+256))
	h = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	fF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fF {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = fF + 1
b4:
	fG = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fG {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = fG + 1
b5:
	nm = m.G5
	nn = m.G31
	no = m.G30
	if S == nm {
		goto b6
	}
	g = nn
b7:
	fH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fH {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = fH + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	np = m.G5
	if S == np {
		e = h
		goto D
	}
	nq = m.G31
	if h == nq {
		goto aJ
	}
	nr = m.G30
	if h == nr {
		goto aJ
	}
	ns = m.G5
	if h != ns {
		goto b9
	}
aJ:
	nt = m.G31
	fK = base.B2i32(h == nt)
ca:
	if fK == 0 {
		e = h
		goto D
	}
	bD = 0
	fL = m.Env.PyList_New(m, bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = fL
	cc = 247
	if fL == bD {
		a7 = h
		a8 = bD
		a9 = cc
		goto d
	}
	fM = *(*int32)(unsafe.Add(a, uint32(h)+4))
	nu = m.G20
	if fM == nu {
		goto cb
	}
	nv = m.G21
	if fM != nv {
		goto cc
	}
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = h
	fN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fN {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = fN + 1
cd:
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fO
	dE = fO
ce:
	T = 0
cf:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if dE != 0 {
		goto cg
	}
	nx = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	ny = m.G20
	fQ = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if nx != ny {
		goto ch
	}
	if fQ <= bb {
		goto o
	}
	nz = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	dF = *(*int32)(unsafe.Add(a, uint32(nz+bb<<2)))
	fR = *(*int32)(unsafe.Add(a, uint32(dF)))
	if fR < 1073741824 {
		dH = dF
		fT = fR
		goto aK
	}
	dI = dF
	dJ = bb
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = dJ + 1
	bE = dI
ci:
	if T == 0 {
		goto E
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < f4 {
		goto E
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = f5
	if f5 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
E:
	f6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f6 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f6 + 1
cj:
	nF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nG = m.G43
	if nF == nG {
		goto ck
	}
	aj = 0
	aH = c
	cd = -2147483646
	ce = b + 212
F:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aj
	gb = 0
	aI = Fn7227(m, aH, ce, cd, gb)
	a = m.M
	if aj == gb {
		goto G
	}
	gc = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gc {
		goto G
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gd
	if gd != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
G:
	ge = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ge {
		goto aM
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gf
	if gf != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aM:
	if aI != 0 {
		goto cl
	}
	bI = bE
	bJ = 0
aN:
	dO = 0
	gi = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < gi {
		cg = bJ
		ch = dO
		goto H
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = gj
	if gj != 0 {
		cg = bJ
		ch = dO
		goto H
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
	cg = bJ
	ch = dO
H:
	lE = cg
	lF = 0
	lG = h
	lH = ch
	lI = cc
cm:
	bZ = 0
	p = bZ
	q = bZ
	l = b
	i = lE
	r = bZ
	s = bZ
	t = F
	j = lF
	u = lG
	v = g
	k = lH
	w = lI
	x = bZ
a:
	cX = *(*int32)(unsafe.Add(a, uint32(l)+300))
	if cX == 0 {
		goto I
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < lJ {
		goto I
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = lK
	if lK != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
I:
	cY = *(*int32)(unsafe.Add(a, uint32(l)+296))
	if cY == 0 {
		goto J
	}
	lL = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < lL {
		goto J
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = lM
	if lM != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
J:
	if i == 0 {
		goto K
	}
	lN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < lN {
		goto K
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = lO
	if lO != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
K:
	if j == 0 {
		goto L
	}
	lP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < lP {
		goto L
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = lQ
	if lQ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
L:
	if k == 0 {
		goto M
	}
	lR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < lR {
		goto M
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = lS
	if lS != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
M:
	lT = m.G1
	Fn7225(m, lT+14743, w, lT+772)
	a = m.M
	b0 = 0
	b1 = p
	b2 = q
	K = l
	b3 = r
	b4 = s
	b5 = t
	b6 = u
	cZ = v
	b7 = x
cn:
	lU = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < lU {
		goto aO
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = lV
	if lV != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
aO:
	if b1 == 0 {
		goto N
	}
	lW = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < lW {
		goto N
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = lX
	if lX != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
N:
	if b7 == 0 {
		goto O
	}
	lY = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < lY {
		goto O
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = lZ
	if lZ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
O:
	if b4 == 0 {
		goto P
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < l4 {
		goto P
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = l5
	if l5 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
P:
	if b3 == 0 {
		goto Q
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < l6 {
		goto Q
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = l7
	if l7 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
Q:
	if b2 == 0 {
		goto R
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < l8 {
		goto R
	}
	l9 = l8 + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = l9
	if l9 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
R:
	if b6 == 0 {
		goto S
	}
	ma = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < ma {
		goto S
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = mb
	if mb != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
S:
	if b5 == 0 {
		goto T
	}
	mc = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < mc {
		goto T
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = md
	if md != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
T:
	c0 = *(*int32)(unsafe.Add(a, uint32(K)+256))
	if c0 == 0 {
		goto U
	}
	me = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < me {
		goto U
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = mf
	if mf != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
U:
	c1 = *(*int32)(unsafe.Add(a, uint32(K)+260))
	if c1 == 0 {
		goto V
	}
	mg = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < mg {
		goto V
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = mh
	if mh != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
V:
	c2 = *(*int32)(unsafe.Add(a, uint32(K)+264))
	if c2 == 0 {
		goto W
	}
	mi = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < mi {
		goto W
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = mj
	if mj != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
W:
	c3 = *(*int32)(unsafe.Add(a, uint32(K)+268))
	if c3 == 0 {
		goto X
	}
	mk = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < mk {
		goto X
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = ml
	if ml != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
X:
	c4 = *(*int32)(unsafe.Add(a, uint32(K)+272))
	if c4 == 0 {
		goto Y
	}
	mm = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < mm {
		goto Y
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = mn
	if mn != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
Y:
	c5 = *(*int32)(unsafe.Add(a, uint32(K)+276))
	if c5 == 0 {
		goto Z
	}
	mo = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < mo {
		goto Z
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = mp
	if mp != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
Z:
	c6 = *(*int32)(unsafe.Add(a, uint32(K)+280))
	if c6 == 0 {
		goto aa
	}
	mq = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < mq {
		goto aa
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = mr
	if mr != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
aa:
	c7 = *(*int32)(unsafe.Add(a, uint32(K)+284))
	if c7 == 0 {
		b8 = b0
		b9 = K
		goto m
	}
	ms = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < ms {
		b8 = b0
		b9 = K
		goto m
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = mt
	if mt != 0 {
		b8 = b0
		b9 = K
		goto m
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
	b8 = b0
	b9 = K
	goto m
aB:
	switch l2 + -4 {
	case 0:
		goto aP
	case 1:
		goto aQ
	case 2:
		goto aR
	case 3:
		goto co
	default:
		goto bZ
	}
aC:
	dr = 0
	mN = m.G1
	mO = Fn7273(m, l3, l1+l2<<2, b+208, dr, b+256, l2, dj, mN+14793, dr)
	a = m.M
	if mO < dr {
		goto v
	}
	mP = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if mP != 0 {
		goto cp
	}
	mQ = m.G5
	fm = *(*int32)(unsafe.Add(a, uint32(mQ)))
	if 1073741823 < fm {
		goto cq
	}
	mR = m.G5
	*(*int32)(unsafe.Add(a, uint32(mR))) = fm + 1
cq:
	mS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = mS
cp:
	mT = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if mT != 0 {
		goto cr
	}
	mU = m.G5
	fn = *(*int32)(unsafe.Add(a, uint32(mU)))
	if 1073741823 < fn {
		goto cs
	}
	mV = m.G5
	*(*int32)(unsafe.Add(a, uint32(mV))) = fn + 1
cs:
	mW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = mW
cr:
	mX = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if mX != 0 {
		goto ct
	}
	mY = m.G5
	fo = *(*int32)(unsafe.Add(a, uint32(mY)))
	if 1073741823 < fo {
		goto cu
	}
	mZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(mZ))) = fo + 1
cu:
	m0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = m0
ct:
	fp = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if fp != 0 {
		ba = fp
		goto cv
	}
	ca = *(*int32)(unsafe.Add(a, uint32(fe)+8))
	fq = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < fq {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = fq + 1
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = ca
	ba = ca
cv:
	if 3 < uint32(l2) {
		c = ba
		goto c
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(b+256+l2<<2)))
	if m1 != 0 {
		goto cx
	}
	c8 = l2
	goto n
aD:
	dq = *(*int32)(unsafe.Add(a, uint32(l1)))
	fl = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < fl {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = fl + 1
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dq
	goto aC
aE:
	dp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < fk {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = fk + 1
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dp
	goto aD
aF:
	do = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fj = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < fj {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = fj + 1
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = do
	goto aE
aG:
	dn = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	fi = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < fi {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(dn))) = fi + 1
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = dn
	goto aF
aH:
	dm = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	fh = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < fh {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = fh + 1
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = dm
	goto aG
aI:
	dl = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	fg = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < fg {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = fg + 1
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = dl
	goto aH
bY:
	dk = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ff = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < ff {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = ff + 1
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = dk
	goto aI
cx:
	ds = l2 + 1
	if ds == 4 {
		c = ba
		goto c
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(b+256+ds<<2)))
	if m2 == 0 {
		c8 = ds
		goto n
	}
	dt = l2 + 2
	if dt == 4 {
		c = ba
		goto c
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(b+256+dt<<2)))
	if m3 == 0 {
		c8 = dt
		goto n
	}
	du = l2 + 3
	if du == 4 {
		c = ba
		goto c
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(b+256+du<<2)))
	if m4 == 0 {
		c8 = du
		goto n
	}
	c = ba
	goto c
aP:
	dy = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	fu = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < fu {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = fu + 1
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fv = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < fv {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = fv + 1
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < fw {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(dA))) = fw + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(l1)))
	fx = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < fx {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = fx + 1
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dB
	m5 = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if m5 != 0 {
		goto cJ
	}
	m6 = m.G5
	fy = *(*int32)(unsafe.Add(a, uint32(m6)))
	if 1073741823 < fy {
		goto cK
	}
	m7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(m7))) = fy + 1
cK:
	m8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = m8
cJ:
	m9 = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if m9 != 0 {
		goto cL
	}
	na = m.G5
	fz = *(*int32)(unsafe.Add(a, uint32(na)))
	if 1073741823 < fz {
		goto cM
	}
	nb = m.G5
	*(*int32)(unsafe.Add(a, uint32(nb))) = fz + 1
cM:
	nc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = nc
cL:
	nd = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if nd != 0 {
		goto cN
	}
	ne = m.G5
	fA = *(*int32)(unsafe.Add(a, uint32(ne)))
	if 1073741823 < fA {
		goto cO
	}
	nf = m.G5
	*(*int32)(unsafe.Add(a, uint32(nf))) = fA + 1
cO:
	ng = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = ng
cN:
	fB = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if fB != 0 {
		c = fB
		goto c
	}
	cb = *(*int32)(unsafe.Add(a, uint32(fe)+8))
	fC = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < fC {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = fC + 1
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = cb
	c = cb
	goto c
aQ:
	dx = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ft = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < ft {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = ft + 1
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = dx
	goto aP
aR:
	dw = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	fs = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < fs {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = fs + 1
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = dw
	goto aQ
co:
	dv = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	fr = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < fr {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = fr + 1
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = dv
	goto aR
b0:
	fD = bC + 6863
	goto b1
b2:
	fE = 4
	goto b3
b6:
	g = no
	goto b7
d:
	lD = 0
	lE = lD
	lF = lD
	lG = a7
	lH = a8
	lI = a9
	goto cm
D:
	nJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	nK = m.G21
	if nJ != nK {
		goto cT
	}
	gk = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gk {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = gk + 1
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = e
	dQ = e
cV:
	nL = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	gl = *(*int32)(unsafe.Add(a, uint32(nL)+64))
	if gl == 0 {
		goto cW
	}
	nM = m.G1
	nN = m.Env.Py_EnterRecursiveCall(m, nM+15237)
	a = m.M
	if nN != 0 {
		goto aS
	}
	gm = m.T0[gl].(func(*base.Module, int32, int32, int32) int32)(m, dC, dQ, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if gm != 0 {
		d = gm
		goto aT
	}
	nO = m.Env.PyErr_Occurred(m)
	a = m.M
	if nO != 0 {
		goto aS
	}
	nP = m.G1
	nQ = m.G12
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	m.Env.PyErr_SetString(m, nR, nP+46857)
	a = m.M
aS:
	gn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = gn
	a7 = e
	a8 = gn
	a9 = 248
	goto d
b9:
	fI = 0
	fJ = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if fI <= fJ {
		fK = fJ
		goto ca
	}
	a7 = h
	a8 = fI
	a9 = 246
	goto d
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = -1
	dD = m.Env.PyObject_GetIter(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = dD
	if dD == 0 {
		a7 = h
		a8 = bD
		a9 = cc
		goto d
	}
	nw = *(*int32)(unsafe.Add(a, uint32(dD)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(nw)+112))
	if fP == 0 {
		a7 = h
		a8 = bD
		a9 = cc
		goto d
	}
	dE = fP
	goto ce
cX:
	bI = bE
	bJ = aI
	goto aN
cY:
	f3 = 0
	if T != 0 {
		bI = T
		bJ = f3
		goto aN
	}
	cg = f3
	ch = 0
	goto H
o:
	fW = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fW {
		goto aU
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fX
	if fX != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aU:
	fY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = fY
	if T == fY {
		goto ab
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fZ {
		goto ab
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = f0
	if f0 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ab:
	nE = *(*int32)(unsafe.Add(a, uint32(b)+300))
	f1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < f1 {
		goto aV
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = f2
	if f2 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aV:
	e = nE
	goto D
cg:
	fU = m.T0[dE].(func(*base.Module, int32) int32)(m, ai)
	a = m.M
	if fU != 0 {
		bE = fU
		goto ci
	}
	fV = m.Env.PyErr_Occurred(m)
	a = m.M
	if fV == 0 {
		goto o
	}
	nB = m.G22
	nC = *(*int32)(unsafe.Add(a, uint32(nB)))
	nD = Fn7289(m, fV, nC)
	a = m.M
	if nD == 0 {
		goto cY
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
aK:
	*(*int32)(unsafe.Add(a, uint32(dH))) = fT + 1
	nA = *(*int32)(unsafe.Add(a, uint32(b)+292))
	dI = dH
	dJ = nA
	goto aL
ch:
	if fQ <= bb {
		goto o
	}
	dG = *(*int32)(unsafe.Add(a, uint32(ai+bb<<2+16)))
	fS = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < fS {
		dI = dG
		dJ = bb
		goto aL
	}
	dH = dG
	fT = fS
	goto aK
ck:
	bF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f7 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < f7 {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = f7 + 1
cZ:
	f8 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < f8 {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = f8 + 1
c0:
	dK = 3
	dL = b + 208
	f9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f9 {
		aj = bG
		aH = bF
		cd = dK
		ce = dL
		goto F
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ga
	if ga != 0 {
		aj = bG
		aH = bF
		cd = dK
		ce = dL
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aj = bG
	aH = bF
	cd = dK
	ce = dL
	goto F
cl:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+300))
	nH = *(*int32)(unsafe.Add(a, uint32(bH)+16))
	dM = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	if nH <= dM {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = dM + 1
	nI = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	*(*int32)(unsafe.Add(a, uint32(nI+dM<<2))) = aI
	cf = 0
ac:
	if cf == 0 {
		T = bE
		goto cf
	}
	goto cX
c1:
	dN = m.Env.PyList_Append(m, bH, aI)
	a = m.M
	gg = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gg {
		cf = dN
		goto ac
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = gh
	if gh != 0 {
		cf = dN
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	cf = dN
	goto ac
cT:
	dP = m.Env.PySequence_Tuple(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = dP
	if dP != 0 {
		dQ = dP
		goto cV
	}
	a7 = e
	a8 = 0
	a9 = 248
	goto d
aT:
	dS = *(*int32)(unsafe.Add(a, uint32(b)+300))
	gq = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < gq {
		goto aW
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = gr
	if gr != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
aW:
	gs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = gs
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = gs
	nS = m.G5
	if S == nS {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = nl
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ci
	nT = m.G1
	nU = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[28])))
	bc = Fn7227(m, nU, b+212, -2147483647, ci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = bc
	gt = 250
	if bc == ci {
		lv = F
		lw = gt
		goto aX
	}
	gu = 0
	nV = m.Env.PyObject_SetItem(m, S, bc, d)
	a = m.M
	if nV < gu {
		af = F
		ag = gu
		ah = gt
		goto b
	}
	gv = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gv {
		goto aY
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gw
	if gw != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aY:
	gx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = gx
	nW = m.G5
	if F == nW {
		goto c3
	}
	gy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gy {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gy + 1
c4:
	nX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nY = m.G43
	if nX == nY {
		goto c5
	}
	cj = b + 212
	aJ = c
	ak = 0
	ck = -2147483646
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ak
	gD = 0
	dV = Fn7227(m, aJ, cj, ck, gD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = dV
	if ak == gD {
		goto ae
	}
	gE = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gE {
		goto ae
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gF
	if gF != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ae:
	gG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < gH {
		goto aZ
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = gI
	if gI != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aZ:
	if dV != 0 {
		goto c6
	}
	af = F
	ag = gG
	ah = 254
b:
	lx = 0
	ly = lx
	lz = af
	lA = lx
	lB = ag
	lC = ah
c7:
	cW = 0
	p = d
	q = cW
	l = b
	i = ly
	r = cW
	s = cW
	t = lz
	j = lA
	u = e
	v = g
	k = lB
	w = lC
	x = cW
	goto a
cW:
	gp = 0
	dR = m.Env.PyObject_Call(m, dC, dQ, gp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = dR
	if dR != 0 {
		d = dR
		goto aT
	}
	a7 = e
	a8 = gp
	a9 = 248
	goto d
aX:
	af = lv
	ag = 0
	ah = lw
	goto b
a0:
	lr = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < lr {
		goto a1
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ls
	if ls != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
a1:
	fd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = fd
	p9 = Fn7295(m)
	a = m.M
	if p9 != 0 {
		af = f
		ag = fd
		ah = cq
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = lq
	lt = m.G1
	if cr != 0 {
		goto c8
	}
	lu = 24710
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = lt + lu
	qa = m.G25
	qb = *(*int32)(unsafe.Add(a, uint32(qa)))
	qc = m.Env.PyErr_Format(m, qb, lt+49421, b+160)
	a = m.M
	af = f
	ag = fd
	ah = cq
	goto b
p:
	bY = 0
	p = d
	q = bY
	l = b
	i = bY
	r = bY
	s = bY
	t = U
	j = bY
	u = e
	v = g
	k = cU
	w = cV
	x = n
	goto a
a2:
	p = d
	q = li
	l = b
	i = lj
	r = lk
	s = ll
	t = lm
	j = 0
	u = e
	v = g
	k = ln
	w = lo
	x = lp
	goto a
a3:
	fc = 0
	p = d
	q = lc
	l = b
	i = fc
	r = ld
	s = le
	t = lf
	j = fc
	u = e
	v = g
	k = fc
	w = lg
	x = lh
	goto a
e:
	p = d
	q = aY
	l = b
	i = a1
	r = aZ
	s = a0
	t = a2
	j = a3
	u = e
	v = g
	k = a4
	w = a5
	x = a6
	goto a
a4:
	lb = 0
	aY = A
	aZ = I
	a0 = J
	a1 = o
	a2 = B
	a3 = lb
	a4 = lb
	a5 = 278
	a6 = C
	goto e
af:
	la = 0
	aY = e5
	aZ = e6
	a0 = e7
	a1 = e8
	a2 = e9
	a3 = la
	a4 = la
	a5 = fa
	a6 = fb
	goto e
ag:
	aY = A
	aZ = I
	a0 = J
	a1 = o
	a2 = B
	a3 = e4
	a4 = bj
	a5 = jD
	a6 = C
	goto e
a5:
	p = d
	q = aE
	l = b
	i = Z
	r = ac
	s = ad
	t = aF
	j = k7
	u = e
	v = g
	k = k8
	w = k9
	x = aG
	goto a
f:
	k7 = 0
	k8 = bz
	k9 = bA
	goto a5
a6:
	bz = 0
	bA = 283
	goto f
g:
	k6 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < k6 {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = k6 + 1
da:
	b0 = ae
	b1 = ae
	b2 = br
	K = bs
	b3 = bx
	b4 = bu
	b5 = bt
	b6 = bv
	cZ = bw
	b7 = by
	goto cn
ah:
	ae = d
	br = eZ
	bs = b
	bt = e2
	bu = e1
	bv = e
	bw = g
	bx = e0
	by = e3
	goto g
a7:
	m.Env.X_Py_Dealloc(m, k3)
	a = m.M
	eZ = k0
	e0 = k1
	e1 = k2
	e2 = k4
	e3 = k5
	goto ah
a8:
	ki = *(*int32)(unsafe.Add(a, uint32(D)+4))
	pH = m.G20
	if ki == pH {
		goto db
	}
	pI = m.G21
	if ki != pI {
		goto dc
	}
db:
	kj = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < kj {
		kk = 0
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = kj + 1
	kk = 0
dd:
	kn = kk
	Z = D
	eK = 0
de:
	aX = kn
	ac = cP
	ad = cQ
df:
	if eK != 0 {
		goto dg
	}
	pK = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	pL = m.G20
	ko = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if pK != pL {
		goto dh
	}
	if ko <= aX {
		goto q
	}
	pM = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	eL = *(*int32)(unsafe.Add(a, uint32(pM+aX<<2)))
	kp = *(*int32)(unsafe.Add(a, uint32(eL)))
	if kp < 1073741824 {
		eN = eL
		kr = kp
		goto a9
	}
	cS = eL
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cS
	z = cS
	kv = aX + 1
di:
	kw = *(*int32)(unsafe.Add(a, uint32(z)+4))
	pQ = m.G21
	if kw == pQ {
		goto dj
	}
	pR = m.G20
	if kw != pR {
		goto dk
	}
	kx = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if kx != 2 {
		bW = kx
		goto bb
	}
	ky = *(*int32)(unsafe.Add(a, uint32(z)+12))
	eP = *(*int32)(unsafe.Add(a, uint32(ky)))
	kz = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < kz {
		kA = ky
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(eP))) = kz + 1
	pS = *(*int32)(unsafe.Add(a, uint32(z)+12))
	kA = pS
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(kA)+4))
	kB = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if kB <= 1073741823 {
		kI = kB
		eU = eQ
		goto bc
	}
	eV = eQ
bd:
	kJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < kJ {
		goto be
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = kK
	if kK != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
be:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	p0 = *(*int32)(unsafe.Add(a, uint32(b)+300))
	bp = eV
	bq = p0
ai:
	if ad == 0 {
		goto aj
	}
	kS = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < kS {
		goto aj
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = kT
	if kT != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aj:
	kU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = kU
	if ac == kU {
		goto ak
	}
	kV = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < kV {
		goto ak
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = kW
	if kW != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ak:
	kX = 0
	p5 = m.Env.PyObject_SetItem(m, d, bq, bp)
	a = m.M
	if kX <= p5 {
		aX = kv
		ac = bp
		ad = bq
		goto df
	}
	aY = aE
	aZ = bp
	a0 = bq
	a1 = Z
	a2 = aF
	a3 = 0
	a4 = kX
	a5 = 284
	a6 = aG
	goto e
bf:
	ja = *(*int32)(unsafe.Add(a, uint32(D)+4))
	pc = m.G20
	if ja == pc {
		goto dm
	}
	pd = m.G21
	if ja != pd {
		goto dn
	}
dm:
	jb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < jb {
		jc = 0
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = jb + 1
	jc = 0
do:
	jf = jc
	o = D
	es = 0
dp:
	jg = b + 212
	aU = jf
	I = cG
	J = cH
dq:
	if es != 0 {
		goto dr
	}
	pf = *(*int32)(unsafe.Add(a, uint32(o)+4))
	pg = m.G20
	jh = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if pf != pg {
		goto ds
	}
	if jh <= aU {
		goto r
	}
	ph = *(*int32)(unsafe.Add(a, uint32(o)+12))
	et = *(*int32)(unsafe.Add(a, uint32(ph+aU<<2)))
	ji = *(*int32)(unsafe.Add(a, uint32(et)))
	if ji < 1073741824 {
		ev = et
		jk = ji
		goto bg
	}
	cJ = et
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cJ
	jo = aU + 1
	y = cJ
dt:
	jp = *(*int32)(unsafe.Add(a, uint32(y)+4))
	pl = m.G21
	if jp == pl {
		goto du
	}
	pm = m.G20
	if jp != pm {
		goto dv
	}
	jq = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if jq != 2 {
		bS = jq
		goto bi
	}
	jr = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ex = *(*int32)(unsafe.Add(a, uint32(jr)))
	js = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < js {
		jt = jr
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(ex))) = js + 1
	pn = *(*int32)(unsafe.Add(a, uint32(y)+12))
	jt = pn
dw:
	ey = *(*int32)(unsafe.Add(a, uint32(jt)+4))
	ju = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < ju {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(ey))) = ju + 1
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ey
	eB = ex
bj:
	jB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < jB {
		goto bk
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = jC
	if jC != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	aB = eB
al:
	if J == 0 {
		goto am
	}
	jM = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < jM {
		goto am
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = jN
	if jN != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
am:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if I == 0 {
		goto an
	}
	jO = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < jO {
		goto an
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = jP
	if jP != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
an:
	jQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jQ {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = jQ + 1
dy:
	pz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pA = m.G43
	if pz == pA {
		goto dz
	}
	aC = 0
	aV = c
	cL = -2147483646
	cM = jg
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aC
	jV = 0
	bm = Fn7227(m, aV, cM, cL, jV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = bm
	if aC == jV {
		goto ap
	}
	jW = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < jW {
		goto ap
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = jX
	if jX != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	jY = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < jY {
		goto bl
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = jZ
	if jZ != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bl:
	if bm != 0 {
		goto dA
	}
	j0 = 0
	p = d
	q = A
	l = b
	i = o
	r = bk
	s = aB
	t = B
	j = j0
	u = e
	v = g
	k = j0
	w = 279
	x = C
	goto a
h:
	pa = m.G5
	if D == pa {
		eZ = aw
		e0 = ax
		e1 = ay
		e2 = az
		e3 = aA
		goto ah
	}
	pb = m.G5
	if S == pb {
		aE = aw
		cP = ax
		cQ = ay
		aF = az
		aG = aA
		goto a8
	}
	A = aw
	cG = ax
	cH = ay
	B = az
	C = aA
	goto bf
bm:
	m.Env.X_Py_Dealloc(m, i5)
	a = m.M
	aw = i4
	ax = i6
	ay = i7
	az = i8
	aA = i9
	goto h
bn:
	p = d
	q = iW
	l = b
	i = iX
	r = iY
	s = iZ
	t = i0
	j = 0
	u = e
	v = g
	k = i1
	w = i2
	x = i3
	goto a
bo:
	oX = *(*int32)(unsafe.Add(a, uint32(b)+296))
	H = 0
	Y = iE
	bh = oX
i:
	if el != 0 {
		goto dB
	}
	oY = *(*int32)(unsafe.Add(a, uint32(X)+4))
	oZ = m.G20
	iF = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if oY != oZ {
		goto dC
	}
	if iF <= Y {
		goto bp
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	em = *(*int32)(unsafe.Add(a, uint32(o0+Y<<2)))
	iG = *(*int32)(unsafe.Add(a, uint32(em)))
	if iG < 1073741824 {
		eo = em
		iI = iG
		goto bq
	}
	ep = em
br:
	P = ep
	bi = Y + 1
dD:
	if H == 0 {
		goto aq
	}
	iN = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < iN {
		goto aq
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = iO
	if iO != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aq:
	o4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o5 = m.G20
	if o4 != o5 {
		goto dE
	}
	iP = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if iP <= cE {
		goto bs
	}
	if cE <= iP>>1 {
		goto bs
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < iQ {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = iQ + 1
dF:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cE + 1
	o6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(o6+cE<<2))) = P
	H = P
	Y = bi
	bh = 0
	goto i
bt:
	X = E
	el = 0
	iE = iD
	goto bo
bu:
	cD = 0
	p = d
	q = cD
	l = b
	i = cD
	r = iy
	s = iz
	t = iA
	j = cD
	u = e
	v = g
	k = cD
	w = iB
	x = iC
	goto a
bv:
	ek = 0
	p = d
	q = ek
	l = b
	i = is
	r = it
	s = iu
	t = iv
	j = ek
	u = e
	v = g
	k = ek
	w = iw
	x = ix
	goto a
bw:
	io = *(*int32)(unsafe.Add(a, uint32(E)+4))
	oU = m.G20
	if io == oU {
		goto dG
	}
	oV = m.G21
	if io != oV {
		goto dH
	}
dG:
	ip = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ip {
		iD = 0
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ip + 1
	iD = 0
	goto bt
bx:
	hN = *(*int32)(unsafe.Add(a, uint32(E)+4))
	oB = m.G20
	if hN == oB {
		goto dI
	}
	oC = m.G21
	if hN != oC {
		goto dJ
	}
dI:
	hO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hO {
		hR = 0
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = hO + 1
	hR = 0
dK:
	V = E
	ea = 0
	hS = hR
dL:
	oE = *(*int32)(unsafe.Add(a, uint32(b)+300))
	oF = *(*int32)(unsafe.Add(a, uint32(b)+296))
	G = 0
	be = oF
	W = hS
	aS = oE
j:
	if ea != 0 {
		goto dM
	}
	oG = *(*int32)(unsafe.Add(a, uint32(V)+4))
	oH = m.G20
	hT = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if oG != oH {
		goto dN
	}
	if hT <= W {
		goto by
	}
	oI = *(*int32)(unsafe.Add(a, uint32(V)+12))
	eb = *(*int32)(unsafe.Add(a, uint32(oI+W<<2)))
	hU = *(*int32)(unsafe.Add(a, uint32(eb)))
	if hU < 1073741824 {
		ed = eb
		hW = hU
		goto bz
	}
	ee = eb
bA:
	bf = ee
	bg = W + 1
dO:
	if G == 0 {
		goto ar
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < h1 {
		goto ar
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = h2
	if h2 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ar:
	h3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h3 {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h3 + 1
dP:
	oM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oN = m.G43
	if oM == oN {
		goto dQ
	}
	cx = -2147483646
	aT = c
	cy = b + 212
	ar = 0
as:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ar
	h8 = 0
	O = Fn7227(m, aT, cy, cx, h8)
	a = m.M
	if ar == h8 {
		goto at
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < h9 {
		goto at
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ia
	if ia != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
at:
	ib = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ib {
		goto bB
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ic
	if ic != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bB:
	if O != 0 {
		goto dR
	}
	im = bf
	in = 271
dS:
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ej
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ej
	iW = im
	iX = V
	iY = an
	iZ = ao
	i0 = ap
	i1 = ej
	i2 = in
	i3 = aq
	goto bn
bC:
	aK = 0
	n0 = m.G1
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[29])))
	n2 = m.Env.PyObject_HasAttrWithError(m, d, n1)
	a = m.M
	switch n2 + 1 {
	case 0:
		p = d
		q = aK
		l = b
		i = aK
		r = aK
		s = aK
		t = f
		j = aK
		u = e
		v = g
		k = aK
		w = 255
		x = aK
		goto a
	case 1:
		goto dT
	default:
	}
	gO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gO {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gO + 1
dU:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = f
	n3 = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d
	gP = 0
	bL = m.Env.PyObject_VectorcallMethod(m, n4, b+208, int32(-2147483646), gP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = bL
	gQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gQ {
		goto bD
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gR
	if gR != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bD:
	if bL != 0 {
		goto dV
	}
	af = f
	ag = gP
	ah = 256
	goto b
dW:
	am = 0
	dY = m.G5
	if D == dY {
		ae = d
		br = am
		bs = b
		bt = dY
		bu = am
		bv = e
		bw = g
		bx = am
		by = am
		goto g
	}
	aE = am
	cP = am
	cQ = am
	aF = dY
	aG = am
	goto a8
c3:
	gM = 0
	gN = m.G5
	if E != gN {
		an = gx
		ao = gM
		ap = gN
		aq = gM
		goto bx
	}
	al = 0
	dX = m.G5
	if D == dX {
		ae = d
		br = al
		bs = b
		bt = dX
		bu = al
		bv = e
		bw = g
		bx = al
		by = al
		goto g
	}
	A = al
	cG = al
	cH = al
	B = dX
	C = al
	goto bf
c2:
	nZ = m.G5
	if F != nZ {
		f = F
		goto bC
	}
	dW = 0
	gL = m.G5
	if E == gL {
		goto dW
	}
	as = dW
	at = dW
	au = gL
	av = dW
	goto bw
c5:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = bd
	bK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gz = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gz {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = gz + 1
dX:
	gA = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < gA {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = gA + 1
dY:
	dT = 3
	dU = b + 208
	gB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gB {
		cj = dU
		aJ = bK
		ak = bd
		ck = dT
		goto ad
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gC
	if gC != 0 {
		cj = dU
		aJ = bK
		ak = bd
		ck = dT
		goto ad
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	cj = dU
	aJ = bK
	ak = bd
	ck = dT
	goto ad
c6:
	gJ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gJ {
		goto bE
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gK
	if gK != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	f = dV
	goto bC
k:
	oz = m.G5
	if E != oz {
		goto dZ
	}
	aw = 0
	ax = aO
	ay = aP
	az = aQ
	aA = aR
	goto h
dT:
	n5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(n5)+87)))
	if n6&4 == 0 {
		goto d0
	}
	gU = m.Env.PyObject_Size(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = gU
	aL = 0
	switch gU + 1 {
	case 0:
		p = d
		q = aL
		l = b
		i = aL
		r = aL
		s = aL
		t = f
		j = aL
		u = e
		v = g
		k = aL
		w = 258
		x = aL
		goto a
	default:
	case 3:
		goto d1
	}
d0:
	hc = m.G5
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	if 1073741823 < hd {
		U = f
		n = hc
		goto bF
	}
	he = m.G5
	*(*int32)(unsafe.Add(a, uint32(he))) = hd + 1
	U = f
	n = he
bF:
	ok = m.G5
	if U == ok {
		goto s
	}
	ol = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[30])))
	om = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hg = *(*int32)(unsafe.Add(a, uint32(om)+72))
	if hg == 0 {
		goto d2
	}
	on = m.T0[hg].(func(*base.Module, int32, int32) int32)(m, d, hf)
	a = m.M
	N = on
d3:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = N
	hh = 263
	if N != 0 {
		goto d4
	}
	cU = 0
	cV = hh
	goto p
dV:
	gS = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < gS {
		goto bG
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = gT
	if gT != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
bG:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cl
	aO = cl
	aP = cl
	aQ = f
	aR = cl
	goto k
d1:
	gV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	n7 = m.G21
	if gV == n7 {
		goto d5
	}
	n8 = m.G20
	if gV != n8 {
		goto d6
	}
	gW = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if gW != 2 {
		bM = gW
		goto bH
	}
	gX = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(gX)))
	gY = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < gY {
		gZ = gX
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = gY + 1
	n9 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	gZ = n9
d7:
	cn = *(*int32)(unsafe.Add(a, uint32(gZ)+4))
	g0 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < g0 {
		bN = cm
		bO = cn
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = g0 + 1
	bN = cm
	bO = cn
t:
	ha = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ha {
		goto bI
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = hb
	if hb != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	U = bN
	n = bO
	goto bF
d6:
	L = m.Env.PyObject_GetIter(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = L
	cq = 259
	if L == 0 {
		lv = f
		lw = cq
		goto aX
	}
	oh = *(*int32)(unsafe.Add(a, uint32(L)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(oh)+112))
	cr = m.T0[d0].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cr
	if cr != 0 {
		goto d8
	}
	lq = 0
	goto a0
d9:
	co = *(*int32)(unsafe.Add(a, uint32(f)+16))
	g5 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < g5 {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = g5 + 1
ea:
	cp = *(*int32)(unsafe.Add(a, uint32(f)+20))
	g6 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < g6 {
		bN = co
		bO = cp
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = g6 + 1
	bN = co
	bO = cp
	goto t
bH:
	if bM < 3 {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 2
	oa = m.G1
	ob = m.G25
	oc = *(*int32)(unsafe.Add(a, uint32(ob)))
	od = m.Env.PyErr_Format(m, oc, oa+98363, b+128)
	a = m.M
	af = f
	ag = 0
	ah = 259
	goto b
d5:
	g1 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g1 == 2 {
		goto d9
	}
	bM = g1
	goto bH
eb:
	dZ = 0
	g2 = 259
	if bM < dZ {
		af = f
		ag = dZ
		ah = g2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bM
	g3 = m.G1
	if bM == 1 {
		goto ec
	}
	g4 = 24710
ed:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = g3 + g4
	oe = m.G25
	of = *(*int32)(unsafe.Add(a, uint32(oe)))
	og = m.Env.PyErr_Format(m, of, g3+49421, b+144)
	a = m.M
	af = f
	ag = dZ
	ah = g2
	goto b
ec:
	g4 = 98896
	goto ed
d8:
	d1 = m.T0[d0].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	if d1 == 0 {
		lq = 1
		goto a0
	}
	g7 = 0
	oi = m.T0[d0].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	oj = Fn7294(m, oi)
	a = m.M
	if !(g7 <= oj) {
		ly = d1
		lz = f
		lA = 0
		lB = g7
		lC = cq
		goto c7
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < g8 {
		goto bJ
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = g9
	if g9 != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	bN = cr
	bO = d1
	goto t
s:
	hp = m.G5
	if n != hp {
		goto ee
	}
	hq = 0
	aO = hq
	aP = hq
	aQ = U
	aR = hp
	goto k
d2:
	oo = m.Env.PyObject_GetAttr(m, d, hf)
	a = m.M
	N = oo
	goto d3
d4:
	hi = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hi {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = hi + 1
ef:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = U
	op = m.G1
	oq = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = N
	cs = m.Env.PyObject_VectorcallMethod(m, oq, b+208, int32(-2147483646), int32(0))
	a = m.M
	hj = *(*int32)(unsafe.Add(a, uint32(N)))
	if hj < 1073741824 {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
au:
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = d3
	if cs == d3 {
		cU = d3
		cV = hh
		goto p
	}
	hn = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < hn {
		goto s
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = ho
	if ho != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
	goto s
eg:
	d2 = hj + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = d2
	if d2 == 0 {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	hl = d2
ei:
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = hm
	if hm != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto au
eh:
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	hk = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hk {
		goto au
	}
	hl = hk
	goto ei
ee:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	hr = *(*int32)(unsafe.Add(a, uint32(n)+4))
	or = m.G9
	os = m.G1
	if hr == or {
		goto ej
	}
	hs = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[32])))
	ot = m.G28
	if hr != ot {
		goto ek
	}
ej:
	ht = m.Env.PyDict_Size(m, n)
	a = m.M
	hu = *(*int32)(unsafe.Add(a, uint32(n)))
	if hu <= 1073741823 {
		goto el
	}
	bP = n
	d6 = 1
	d7 = ht
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = bP
	if bP != 0 {
		aN = bP
		hB = d6
		hC = d7
		goto bL
	}
	cU = 0
	cV = 265
	goto p
bL:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = cv
	aa = cv
	ab = cv
em:
	hD = 0
	ox = Fn7300(m, aN, hC, b+292, b+300, b+296, hB)
	a = m.M
	switch ox + 1 {
	case 0:
		p = d
		q = hD
		l = b
		i = aN
		r = aa
		s = ab
		t = U
		j = hD
		u = e
		v = g
		k = cv
		w = 265
		x = n
		goto a
	case 1:
		goto en
	default:
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if ab == 0 {
		goto av
	}
	hE = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < hE {
		goto av
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = hF
	if hF != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
av:
	hG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = hG
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if aa == hG {
		goto aw
	}
	hH = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hH {
		goto aw
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hI
	if hI != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aw:
	hJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = hJ
	oy = m.Env.PyObject_SetAttr(m, d, d8, d9)
	a = m.M
	if oy != -1 {
		aa = d9
		ab = d8
		goto em
	}
	hK = 0
	p = d
	q = hK
	l = b
	i = aN
	r = d9
	s = d8
	t = U
	j = hJ
	u = e
	v = g
	k = hK
	w = 266
	x = n
	goto a
bM:
	aN = aM
	hB = hw
	hC = 0
	goto bL
ek:
	if hs == 0 {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = n
	hw = 0
	aM = m.Env.PyObject_VectorcallMethod(m, hs, b+208, int32(-2147483647), hw)
	a = m.M
	if aM != 0 {
		goto ep
	}
	hx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = hx
	cU = hx
	cV = 265
	goto p
el:
	hv = 1
	*(*int32)(unsafe.Add(a, uint32(n))) = hu + hv
	bP = n
	d6 = hv
	d7 = ht
	goto bK
u:
	bP = ct
	d6 = 0
	d7 = cu
	goto bK
eo:
	ow = m.Env.PyObject_GetIter(m, n)
	a = m.M
	ct = ow
	cu = 0
	goto u
ep:
	hy = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	ou = m.G21
	if hy == ou {
		goto bM
	}
	ov = m.G20
	if hy == ov {
		goto bM
	}
	d4 = m.Env.PyObject_GetIter(m, aM)
	a = m.M
	d5 = 0
	hz = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < hz {
		ct = d4
		cu = d5
		goto u
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = hA
	if hA != 0 {
		ct = d4
		cu = d5
		goto u
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	ct = d4
	cu = d5
	goto u
en:
	hL = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < hL {
		aO = aa
		aP = ab
		aQ = U
		aR = n
		goto k
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = hM
	if hM != 0 {
		aO = aa
		aP = ab
		aQ = U
		aR = n
		goto k
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	aO = aa
	aP = ab
	aQ = U
	aR = n
	goto k
dZ:
	oA = m.G5
	if S == oA {
		as = aO
		at = aP
		au = aQ
		av = aR
		goto bw
	}
	an = aO
	ao = aP
	ap = aQ
	aq = aR
	goto bx
dJ:
	hP = 270
	cw = m.Env.PyObject_GetIter(m, E)
	a = m.M
	if cw == 0 {
		iy = an
		iz = ao
		iA = ap
		iB = hP
		iC = aq
		goto bu
	}
	oD = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	hQ = *(*int32)(unsafe.Add(a, uint32(oD)+112))
	if hQ != 0 {
		V = cw
		ea = hQ
		hS = -1
		goto dL
	}
	is = cw
	it = an
	iu = ao
	iv = ap
	iw = hP
	ix = aq
	goto bv
eq:
	im = O
	in = 272
	goto dS
ax:
	hZ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hZ {
		aw = G
		ax = an
		ay = ao
		az = ap
		aA = aq
		goto h
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = h0
	if h0 == 0 {
		i4 = G
		i5 = V
		i6 = an
		i7 = ao
		i8 = ap
		i9 = aq
		goto bm
	}
	aw = G
	ax = an
	ay = ao
	az = ap
	aA = aq
	goto h
by:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = be
	goto ax
dM:
	hX = m.T0[ea].(func(*base.Module, int32) int32)(m, V)
	a = m.M
	if hX != 0 {
		bf = hX
		bg = W
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = aS
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ef
	hY = m.Env.PyErr_Occurred(m)
	a = m.M
	if hY == ef {
		goto ax
	}
	oJ = m.G22
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	oL = Fn7289(m, hY, oK)
	a = m.M
	if oL != 0 {
		goto er
	}
	li = G
	lj = V
	lk = an
	ll = ao
	lm = ap
	ln = ef
	lo = 270
	lp = aq
	goto a2
bz:
	*(*int32)(unsafe.Add(a, uint32(ed))) = hW + 1
	ee = ed
	goto bA
dN:
	if hT <= W {
		goto by
	}
	ec = *(*int32)(unsafe.Add(a, uint32(V+16+W<<2)))
	hV = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < hV {
		ee = ec
		goto bA
	}
	ed = ec
	hW = hV
	goto bz
er:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ax
dQ:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h4 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < h4 {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = h4 + 1
es:
	h5 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < h5 {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = h5 + 1
et:
	eg = 3
	eh = b + 208
	h6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h6 {
		cx = eg
		aT = bQ
		cy = eh
		ar = bR
		goto as
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h7
	if h7 != 0 {
		cx = eg
		aT = bQ
		cy = eh
		ar = bR
		goto as
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	cx = eg
	aT = bQ
	cy = eh
	ar = bR
	goto as
dR:
	id = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < id {
		goto bN
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = ie
	if ie != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bN:
	oO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	oP = m.G20
	if oO != oP {
		goto eu
	}
	ig = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cz = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ig <= cz {
		goto bO
	}
	if cz <= ig>>1 {
		goto bO
	}
	ih = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ih {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ih + 1
ev:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cz + 1
	oQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(oQ+cz<<2))) = O
	ii = 0
	G = O
	be = ii
	W = bg
	aS = ii
	goto j
bP:
	goto eq
eu:
	oS = m.G1
	oT = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d
	ij = 0
	cA = m.Env.PyObject_VectorcallMethod(m, oT, b+208, int32(-2147483646), ij)
	a = m.M
	if cA == ij {
		goto bP
	}
	cB = 0
	ik = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < ik {
		G = O
		be = cB
		W = bg
		aS = cB
		goto j
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = il
	if il != 0 {
		G = O
		be = 0
		W = bg
		aS = cB
		goto j
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
	G = O
	be = 0
	W = bg
	aS = cB
	goto j
bO:
	ei = 0
	oR = m.Env.PyList_Append(m, d, O)
	a = m.M
	if ei <= oR {
		G = O
		be = ei
		W = bg
		aS = ei
		goto j
	}
	goto bP
dH:
	iq = 274
	cC = m.Env.PyObject_GetIter(m, E)
	a = m.M
	if cC == 0 {
		iy = as
		iz = at
		iA = au
		iB = iq
		iC = av
		goto bu
	}
	oW = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	ir = *(*int32)(unsafe.Add(a, uint32(oW)+112))
	if ir != 0 {
		X = cC
		el = ir
		iE = -1
		goto bo
	}
	is = cC
	it = as
	iu = at
	iv = au
	iw = iq
	ix = av
	goto bv
ew:
	iV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = iV
	iW = P
	iX = X
	iY = as
	iZ = at
	i0 = au
	i1 = iV
	i2 = 275
	i3 = av
	goto bn
ay:
	iL = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < iL {
		aw = H
		ax = as
		ay = at
		az = au
		aA = av
		goto h
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = iM
	if iM != 0 {
		aw = H
		ax = as
		ay = at
		az = au
		aA = av
		goto h
	}
	i4 = H
	i5 = X
	i6 = as
	i7 = at
	i8 = au
	i9 = av
	goto bm
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = bh
	goto ay
dB:
	iJ = m.T0[el].(func(*base.Module, int32) int32)(m, X)
	a = m.M
	if iJ != 0 {
		P = iJ
		bi = Y
		goto dD
	}
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = eq
	iK = m.Env.PyErr_Occurred(m)
	a = m.M
	if iK == eq {
		goto ay
	}
	o1 = m.G22
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)))
	o3 = Fn7289(m, iK, o2)
	a = m.M
	if o3 != 0 {
		goto ex
	}
	li = H
	lj = X
	lk = as
	ll = at
	lm = au
	ln = eq
	lo = 274
	lp = av
	goto a2
bq:
	*(*int32)(unsafe.Add(a, uint32(eo))) = iI + 1
	ep = eo
	goto br
dC:
	if iF <= Y {
		goto bp
	}
	en = *(*int32)(unsafe.Add(a, uint32(X+16+Y<<2)))
	iH = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < iH {
		ep = en
		goto br
	}
	eo = en
	iI = iH
	goto bq
ex:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ay
bQ:
	goto ew
bs:
	iU = 0
	o9 = m.Env.PyList_Append(m, d, P)
	a = m.M
	if iU <= o9 {
		H = P
		Y = bi
		bh = iU
		goto i
	}
	goto bQ
dE:
	o7 = m.G1
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d
	iR = 0
	cF = m.Env.PyObject_VectorcallMethod(m, o8, b+208, int32(-2147483646), iR)
	a = m.M
	if cF == iR {
		goto bQ
	}
	er = 0
	iS = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < iS {
		H = P
		Y = bi
		bh = er
		goto i
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = iT
	if iT != 0 {
		H = P
		Y = bi
		bh = er
		goto i
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
	H = P
	Y = bi
	bh = er
	goto i
dn:
	jd = 278
	cI = m.Env.PyObject_GetIter(m, D)
	a = m.M
	if cI == 0 {
		lc = A
		ld = cG
		le = cH
		lf = B
		lg = jd
		lh = C
		goto a3
	}
	pe = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	je = *(*int32)(unsafe.Add(a, uint32(pe)+112))
	if je == 0 {
		e5 = A
		e6 = cG
		e7 = cH
		e8 = cI
		e9 = B
		fa = jd
		fb = C
		goto af
	}
	jf = -1
	o = cI
	es = je
	goto dp
ey:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = jH
	kg = m.G1
	if bj != 0 {
		goto ez
	}
	kh = 24710
eA:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = kg + kh
	pE = m.G25
	pF = *(*int32)(unsafe.Add(a, uint32(pE)))
	pG = m.Env.PyErr_Format(m, pF, kg+49421, b+112)
	a = m.M
	e4 = eE
	goto ag
eB:
	aY = A
	aZ = bV
	a0 = bm
	a1 = o
	a2 = B
	a3 = 0
	a4 = eJ
	a5 = 281
	a6 = C
	goto e
r:
	jm = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < jm {
		eZ = A
		e0 = I
		e1 = J
		e2 = B
		e3 = C
		goto ah
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = jn
	if jn == 0 {
		k0 = A
		k1 = I
		k2 = J
		k3 = o
		k4 = B
		k5 = C
		goto a7
	}
	ae = d
	br = A
	bs = b
	bt = B
	bu = J
	bv = e
	bw = g
	bx = I
	by = C
	goto g
dr:
	ew = m.T0[es].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ew
	if ew != 0 {
		jo = aU
		y = ew
		goto dt
	}
	jl = m.Env.PyErr_Occurred(m)
	a = m.M
	if jl == 0 {
		goto r
	}
	pi = m.G22
	pj = *(*int32)(unsafe.Add(a, uint32(pi)))
	pk = Fn7289(m, jl, pj)
	a = m.M
	if pk == 0 {
		goto a4
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
bg:
	*(*int32)(unsafe.Add(a, uint32(ev))) = jk + 1
	cJ = ev
	goto bh
ds:
	if jh <= aU {
		goto r
	}
	eu = *(*int32)(unsafe.Add(a, uint32(o+16+aU<<2)))
	jj = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < jj {
		cJ = eu
		goto bh
	}
	ev = eu
	jk = jj
	goto bg
dv:
	jD = 278
	Q = m.Env.PyObject_GetIter(m, y)
	a = m.M
	if Q == 0 {
		e5 = A
		e6 = I
		e7 = J
		e8 = o
		e9 = B
		fa = jD
		fb = C
		goto af
	}
	jE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < jE {
		goto bR
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = jF
	if jF != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bR:
	eC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = eC
	pv = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(pv)+112))
	bj = m.T0[eD].(func(*base.Module, int32) int32)(m, Q)
	a = m.M
	if bj == eC {
		jH = eC
		goto eC
	}
	jG = m.T0[eD].(func(*base.Module, int32) int32)(m, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = jG
	if jG != 0 {
		goto eD
	}
	jH = 1
eC:
	jI = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < jI {
		goto bS
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = jJ
	if jJ != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bS:
	eE = 0
	pw = Fn7295(m)
	a = m.M
	if pw == eE {
		goto ey
	}
	e4 = eE
	goto ag
eE:
	cK = *(*int32)(unsafe.Add(a, uint32(y)+16))
	jz = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < jz {
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = jz + 1
eF:
	eA = *(*int32)(unsafe.Add(a, uint32(y)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = eA
	jA = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < jA {
		eB = cK
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(eA))) = jA + 1
	eB = cK
	goto bj
bi:
	if bS < 3 {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	po = m.G1
	pp = m.G25
	pq = *(*int32)(unsafe.Add(a, uint32(pp)))
	pr = m.Env.PyErr_Format(m, pq, po+98363, b+80)
	a = m.M
	goto a4
du:
	jv = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if jv == 2 {
		goto eE
	}
	bS = jv
	goto bi
eG:
	ez = 0
	jw = 278
	if !(ez <= bS) {
		aY = A
		aZ = I
		a0 = J
		a1 = o
		a2 = B
		a3 = 0
		a4 = ez
		a5 = jw
		a6 = C
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bS
	jx = m.G1
	if bS == 1 {
		goto eH
	}
	jy = 24710
eI:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = jx + jy
	ps = m.G25
	pt = *(*int32)(unsafe.Add(a, uint32(ps)))
	pu = m.Env.PyErr_Format(m, pt, jx+49421, b+96)
	a = m.M
	aY = A
	aZ = I
	a0 = J
	a1 = o
	a2 = B
	a3 = 0
	a4 = ez
	a5 = jw
	a6 = C
	goto e
eH:
	jy = 98896
	goto eI
eD:
	px = m.T0[eD].(func(*base.Module, int32) int32)(m, Q)
	a = m.M
	py = Fn7294(m, px)
	a = m.M
	if py < 0 {
		e4 = Q
		goto ag
	}
	jK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < jK {
		aB = bj
		goto al
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = jL
	if jL != 0 {
		aB = bj
		goto al
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	aB = bj
	goto al
dz:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = bl
	bT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	jR = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < jR {
		goto eJ
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = jR + 1
eJ:
	jS = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < jS {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = jS + 1
eK:
	eF = 3
	eG = b + 208
	jT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jT {
		aC = bl
		aV = bT
		cL = eF
		cM = eG
		goto ao
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = jU
	if jU != 0 {
		aC = bl
		aV = bT
		cL = eF
		cM = eG
		goto ao
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aC = bl
	aV = bT
	cL = eF
	cM = eG
	goto ao
dA:
	j1 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < j1 {
		goto bT
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = j2
	if j2 != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bT:
	j3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j3 {
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j3 + 1
eL:
	pB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pC = m.G43
	if pB == pC {
		goto eM
	}
	aD = 0
	cN = -2147483646
	aW = c
	cO = jg
az:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aD
	j8 = 0
	bV = Fn7227(m, aW, cO, cN, j8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = bV
	if aD == j8 {
		goto aA
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < j9 {
		goto aA
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ka
	if ka != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aA:
	kb = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < kb {
		goto bU
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = kc
	if kc != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bU:
	kd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = kd
	if bV != 0 {
		goto eN
	}
	p = d
	q = A
	l = b
	i = o
	r = bk
	s = bm
	t = B
	j = 0
	u = e
	v = g
	k = kd
	w = 280
	x = C
	goto a
eM:
	bn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j4 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < j4 {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = j4 + 1
eO:
	j5 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < j5 {
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = j5 + 1
eP:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = bn
	eH = 3
	eI = b + 208
	j6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j6 {
		aD = bU
		cN = eH
		aW = bn
		cO = eI
		goto az
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = j7
	if j7 != 0 {
		aD = bU
		cN = eH
		aW = bn
		cO = eI
		goto az
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aD = bU
	cN = eH
	aW = bn
	cO = eI
	goto az
eN:
	ke = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ke {
		goto bV
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = kf
	if kf != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bV:
	eJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = eJ
	pD = m.Env.PyObject_SetItem(m, d, bm, bV)
	a = m.M
	if eJ <= pD {
		aU = jo
		I = bV
		J = bm
		goto dq
	}
	goto eB
ez:
	kh = 98896
	goto eA
dc:
	kl = 283
	cR = m.Env.PyObject_GetIter(m, D)
	a = m.M
	if cR == 0 {
		lc = aE
		ld = cP
		le = cQ
		lf = aF
		lg = kl
		lh = aG
		goto a3
	}
	pJ = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	km = *(*int32)(unsafe.Add(a, uint32(pJ)+112))
	if km == 0 {
		e5 = aE
		e6 = cP
		e7 = cQ
		e8 = cR
		e9 = aF
		fa = kl
		fb = aG
		goto af
	}
	kn = -1
	Z = cR
	eK = km
	goto de
eQ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = kN
	kY = m.G1
	if bo != 0 {
		goto eR
	}
	kZ = 24710
eS:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kY + kZ
	p6 = m.G25
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)))
	p8 = m.Env.PyErr_Format(m, p7, kY+49421, b+64)
	a = m.M
	bz = eY
	bA = cT
	goto f
q:
	kt = *(*int32)(unsafe.Add(a, uint32(Z)))
	if kt <= 1073741823 {
		goto eT
	}
	ae = d
	br = aE
	bs = b
	bt = aF
	bu = ad
	bv = e
	bw = g
	bx = ac
	by = aG
	goto g
dg:
	eO = m.T0[eK].(func(*base.Module, int32) int32)(m, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = eO
	if eO != 0 {
		z = eO
		kv = aX
		goto di
	}
	ks = m.Env.PyErr_Occurred(m)
	a = m.M
	if ks == 0 {
		goto q
	}
	pN = m.G22
	pO = *(*int32)(unsafe.Add(a, uint32(pN)))
	pP = Fn7289(m, ks, pO)
	a = m.M
	if pP == 0 {
		goto a6
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
a9:
	*(*int32)(unsafe.Add(a, uint32(eN))) = kr + 1
	cS = eN
	goto ba
dh:
	if ko <= aX {
		goto q
	}
	eM = *(*int32)(unsafe.Add(a, uint32(Z+16+aX<<2)))
	kq = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < kq {
		cS = eM
		goto ba
	}
	eN = eM
	kr = kq
	goto a9
eT:
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ku
	if ku != 0 {
		ae = d
		br = aE
		bs = b
		bt = aF
		bu = ad
		bv = e
		bw = g
		bx = ac
		by = aG
		goto g
	}
	k0 = aE
	k1 = ac
	k2 = ad
	k3 = Z
	k4 = aF
	k5 = aG
	goto a7
dk:
	cT = 283
	R = m.Env.PyObject_GetIter(m, z)
	a = m.M
	if R != 0 {
		goto eU
	}
	bz = 0
	bA = cT
	goto f
bc:
	*(*int32)(unsafe.Add(a, uint32(eU))) = kI + 1
	eV = eU
	goto bd
eV:
	eS = *(*int32)(unsafe.Add(a, uint32(z)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = eS
	kG = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < kG {
		goto eW
	}
	*(*int32)(unsafe.Add(a, uint32(eS))) = kG + 1
eW:
	eT = *(*int32)(unsafe.Add(a, uint32(z)+20))
	kH = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741824 <= kH {
		eV = eT
		goto bd
	}
	kI = kH
	eU = eT
	goto bc
bb:
	if bW < 3 {
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	pT = m.G1
	pU = m.G25
	pV = *(*int32)(unsafe.Add(a, uint32(pU)))
	pW = m.Env.PyErr_Format(m, pV, pT+98363, b+32)
	a = m.M
	goto a6
dj:
	kC = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if kC == 2 {
		goto eV
	}
	bW = kC
	goto bb
eX:
	eR = 0
	kD = 283
	if bW < eR {
		bz = eR
		bA = kD
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bW
	kE = m.G1
	if bW == 1 {
		goto eY
	}
	kF = 24710
eZ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kE + kF
	pX = m.G25
	pY = *(*int32)(unsafe.Add(a, uint32(pX)))
	pZ = m.Env.PyErr_Format(m, pY, kE+49421, b+48)
	a = m.M
	bz = eR
	bA = kD
	goto f
eY:
	kF = 98896
	goto eZ
eU:
	kL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < kL {
		goto bW
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = kM
	if kM != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bW:
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = eW
	p1 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(p1)+112))
	bo = m.T0[eX].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = bo
	if bo == eW {
		kN = eW
		goto e0
	}
	bX = m.T0[eX].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	if bX != 0 {
		goto e1
	}
	kN = 1
e0:
	kO = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < kO {
		goto bX
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = kP
	if kP != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bX:
	eY = 0
	p2 = Fn7295(m)
	a = m.M
	if p2 == eY {
		goto eQ
	}
	bz = eY
	bA = cT
	goto f
e1:
	p3 = m.T0[eX].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	p4 = Fn7294(m, p3)
	a = m.M
	if !(0 <= p4) {
		k7 = R
		k8 = bX
		k9 = cT
		goto a5
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < kQ {
		bp = bX
		bq = bo
		goto ai
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = kR
	if kR != 0 {
		bp = bX
		bq = bo
		goto ai
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	bp = bX
	bq = bo
	goto ai
eR:
	kZ = 98896
	goto eS
c8:
	lu = 98896
	goto c9
}
func Fn7913(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, mp, b, eW, eX, bV, mq, mr, aw, ms, mt, c, c8, eY, mu, mv int32
	var eZ, e0, e1, mw, mx, my, mz, mA, mB, mC, mD, mE, c9, e2, mF, mG int32
	var e3, e4, mH, j, da, mI, mJ, mK, e5, e6, e7, e8, mL, bk, db, e9 int32
	var fa, aW, mM, bW, fb, fc, dc, mN, mO, dd, k, X, J, mP, de, ax int32
	var mQ, fd, df, fe, dg, ff, mR, bX, l, n, fg, fh, mS, dh, mT, bl int32
	var fi, fj, mU, mV, mW, di, ay, mX, fk, mY, fl, mZ, m0, u, fm, fn int32
	var aX, m1, m2, bY, bZ, fo, fp, fq, fr, aY, bm, fs, ft, m3, m4, Y int32
	var fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, m5, fE, fF, m6, dj, m7 int32
	var bn, fG, fH, m8, m9, na, dk, az, nb, fI, nc, fJ, nd, ne, v, dl int32
	var fK, fL, nf, ng, aZ, a0, fM, fN, dm, fO, fP, aA, Z, b0, b1, fQ int32
	var dn, fR, fS, fT, fU, fV, b2, nh, fW, do, dp, aa, ni, fX, b3, b4 int32
	var fY, fZ, f0, f1, f2, f3, w, b5, f4, f5, ab, f6, b6, f7, f8, f9 int32
	var b7, ga, gb, gc, b8, gd, ge, b9, gf, gg, ca, gh, gi, ac, cb, gj int32
	var a1, gk, a2, gl, K, d, gm, nj, dq, nk, bo, gn, gp, nl, nm, nn int32
	var gq, dr, aB, no, gr, np, gs, nq, nr, e, gt, gu, ns, nt, nu, nv int32
	var gv, nw, gw, ds, gx, dt, du, gy, gz, dv, gA, nx, bp, gB, dw, dx int32
	var gC, ny, gD, dy, a3, nz, nA, nB, cc, dz, gE, dA, gF, nC, gG, dB int32
	var gH, nD, gI, bq, dC, nE, cd, gJ, gK, gL, nF, nG, ce, gM, gN, gO int32
	var gP, gQ, gR, br, gS, L, nH, dD, aC, nI, gT, dE, gU, dF, gV, nJ int32
	var cf, o, r, gW, gX, nK, dG, nL, bs, gY, gZ, nM, nN, nO, dH, aD int32
	var nP, g0, nQ, g1, nR, nS, x, g2, g3, nT, nU, cg, ch, g4, g5, g6 int32
	var g7, bt, a4, g8, g9, nV, nW, ad, ha, hb, hc, hd, he, hf, hg, hh int32
	var hi, hj, hk, nX, dI, nY, bu, hl, hm, nZ, n0, n1, dJ, aE, n2, hn int32
	var n3, ho, n4, n5, y, dK, hp, hq, n6, n7, a5, a6, hr, hs, dL, ht int32
	var hu, ae, ci, aF, cj, hv, dM, hw, hx, hy, hz, hA, ck, n8, af, n9 int32
	var dN, dO, hB, hC, dP, hD, hE, dQ, hF, hG, hH, cl, hI, hJ, hK, hL int32
	var hM, hN, hO, N, cm, hP, hQ, hR, cn, hS, hT, hU, co, hV, hW, cp int32
	var hX, hY, cq, hZ, h0, ag, dR, h1, a7, h2, a8, h3, f, O, h4, oa int32
	var dS, ob, bv, h5, h6, oc, od, oe, h7, dT, aG, of, h8, og, h9, oh int32
	var oi, g, ia, ib, oj, ok, ol, om, ic, on, id, dU, ie, dV, dW, ig int32
	var ih, dX, ii, oo, bw, ij, dY, dZ, ik, op, il, d0, a9, oq, or, os int32
	var cr, d1, im, d2, in, ot, io, d3, ip, ou, iq, bx, d4, ov, cs, ir int32
	var is, it, ow, ox, ct, iu, iv, iw, ix, iy, iz, by, iA, P, oy, d5 int32
	var aH, oz, iB, d6, iC, d7, iD, oA, cu, z, A, iE, iF, oB, d8, oC int32
	var bz, iG, iH, oD, oE, oF, iI, Q, oG, iJ, oH, iK, oI, oJ, B, cv int32
	var iL, iM, oK, oL, ba, oM, oN, cw, d9, iN, iO, iP, iQ, bb, iR, iS int32
	var iT, oO, oP, aI, iU, oQ, cx, iV, iW, iX, iY, iZ, i0, i1, i2, oR int32
	var i3, oS, ea, oT, bA, i4, i5, oU, oV, oW, i6, R, oX, i7, oY, i8 int32
	var oZ, o0, C, i9, ja, o1, o2, bc, bB, jb, jc, eb, jd, je, ah, cy int32
	var aJ, cz, jf, aK, jg, jh, ji, jj, cA, jk, o3, ec, o4, bC, jl, jm int32
	var o5, o6, o7, jn, S, o8, jo, o9, jp, pa, pb, D, jq, jr, pc, pd int32
	var bd, bD, js, jt, ed, ju, jv, aL, ai, cB, cC, jw, ee, jx, jy, jz int32
	var jA, ef, cD, jB, bE, pe, eg, eh, jC, jD, ei, jE, jF, ej, jG, jH int32
	var ek, jI, jJ, el, jK, jL, em, jM, jN, cE, cF, p, s, q, cG, jO int32
	var jP, jQ, jR, jS, jT, jU, cH, jV, jW, cI, jX, jY, aj, en, jZ, be int32
	var j0, bf, j1, T, h, j2, pf, eo, pg, bF, j3, j4, ph, pi, pj, j5 int32
	var U, pk, j6, pl, j7, pm, pn, i, j8, j9, ka, po, pp, pq, pr, kb int32
	var ps, kc, ep, kd, eq, er, ke, kf, es, kg, pt, bG, kh, et, eu, ki int32
	var pu, kj, ev, bg, pv, pw, px, cJ, ew, kk, ex, kl, py, km, ey, kn int32
	var pz, ko, bH, ez, pA, cK, kp, kq, pB, pC, cL, kr, ks, kt, ku, kv int32
	var kw, aM, cM, pD, eA, pE, bI, kx, ky, pF, pG, pH, kz, V, pI, kA int32
	var pJ, kB, pK, pL, W, cN, kC, kD, kE, pM, pN, bJ, bK, kF, kG, eB int32
	var kH, kI, aN, ak, cO, cP, kJ, eC, kK, kL, kM, kN, eD, kO, cQ, pO int32
	var aO, kP, eE, kQ, kR, eF, kS, kT, eG, kU, kV, eH, kW, kX, eI, kY int32
	var kZ, eJ, k0, k1, eK, k2, k3, eL, k4, k5, eM, k6, k7, k8, cR, k9 int32
	var la, lb, lc, ld, le, lf, al, lg, cS, lh, li, lj, lk, ll, lm, ln int32
	var E, lo, cT, lp, lq, lr, ls, lt, lu, eN, eO, lv, bL, bM, bN, bO int32
	var bP, bQ, bR, bS, bT, lw, cU, lx, ly, lz, lA, lB, lC, eP, eQ, eR int32
	var am, an, ao, ap, aq, lD, cV, lE, lF, lG, lH, lI, lJ, eS, eT, eU int32
	var ar, as, at, au, av, lK, cW, lL, lM, lN, lO, lP, lQ, eV, cX, bU int32
	var F, aP, G, aQ, H, I, aR, cY, lR, lS, cZ, lT, lU, c0, lV, lW int32
	var c1, lX, lY, c2, lZ, l1, c3, l2, l3, c4, l4, l5, c5, l6, l7, l8 int32
	var l9, ma, mb, mc, md, c6, me, mf, mg, mh, mi, bh, bi, bj, aS, aT int32
	var aU, mj, mk, c7, aV, ml, mm int32
	var pP, pQ, mn, mo int64
	var pR float64
	_, _, _ = nG, ox, pC
	t = 0
	mp = m.G0
	b = mp - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	eW = 103
	eX = m.Env.PyObject_Size(m, l0)
	a = m.M
	if eX == -1 {
		goto a4
	}
	bV = m.Env.PyLong_FromSsize_t(m, eX&3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bV
	if bV == 0 {
		goto a4
	}
	mq = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	mr = m.G36
	if mq == mr {
		c = bV
		goto cn
	}
	aw = 0
	ms = Fn7914(m, b+44)
	a = m.M
	if ms < aw {
		F = aw
		aP = eW
		G = aw
		aQ = aw
		H = aw
		I = aw
		aR = aw
		goto c
	}
	mt = *(*int32)(unsafe.Add(a, uint32(b)+44))
	c = mt
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if c8&1 != 0 {
		goto co
	}
	eY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mu = m.G36
	mv = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[34])))
	if eY != mu {
		goto cp
	}
	e0 = c8 & 2
	e1 = int32(uint32(c8) >> 3)
	if e1 == 1 {
		goto cq
	}
	if e1 != 2 {
		goto cr
	}
	pP = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	pQ = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	mn = pP<<30 | pQ
	if e0 != 0 {
		goto cs
	}
	mo = 0 - mn
ct:
	mw = m.Env.PyLong_FromLongLong(m, mo+4)
	a = m.M
	j = mw
t:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	da = 0
	if j == da {
		eV = da
		goto z
	}
	mI = m.G5
	if j != mI {
		goto cu
	}
	bW = 2147483647
A:
	fb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fb {
		goto a5
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fc
	if fc != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
a5:
	dc = 0
	mN = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[35])))
	dd = m.Env.PySequence_GetSlice(m, mO, dc, bW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dd
	if dd == dc {
		eV = dc
		goto z
	}
	k = dd
a6:
	X = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	J = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	mP = *(*int32)(unsafe.Add(a, uint32(J)+92))
	de = mP
cv:
	ax = *(*int32)(unsafe.Add(a, uint32(de)))
	if ax == 0 {
		goto cw
	}
	mQ = m.G5
	if ax != mQ {
		goto cx
	}
cw:
	fd = *(*int32)(unsafe.Add(a, uint32(de)+4))
	if fd != 0 {
		de = fd
		goto cv
	}
	df = 0
	bX = df
	l = df
	n = df
cy:
	fg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fg
	fh = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[36])))
	dh = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[37])))
	mT = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	bl = m.Env.X_PyDict_GetItem_KnownHash(m, mS, dh, mT)
	a = m.M
	if bl == fg {
		goto cz
	}
	fi = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fi {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = fi + 1
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bl
	ay = bl
cB:
	mX = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[38])))
	mY = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(mY)+72))
	if fl == 0 {
		goto cC
	}
	mZ = m.T0[fl].(func(*base.Module, int32, int32) int32)(m, ay, fk)
	a = m.M
	u = mZ
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
	if u != 0 {
		goto cE
	}
	w = 107
d:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if b5 == 0 {
		ab = w
		goto e
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < f4 {
		ab = w
		goto e
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = f5
	if f5 != 0 {
		ab = w
		goto e
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
	ab = w
e:
	f6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f6
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if b6 == f6 {
		goto B
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < f7 {
		goto B
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = f8
	if f8 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
B:
	f9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f9
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if b7 == f9 {
		goto C
	}
	ga = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < ga {
		goto C
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = gb
	if gb != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
C:
	gc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = gc
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if b8 == gc {
		goto D
	}
	gd = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < gd {
		goto D
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = ge
	if ge != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
D:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if b9 == 0 {
		goto E
	}
	gf = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < gf {
		goto E
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = gg
	if gg != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
E:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ca == 0 {
		goto F
	}
	gh = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < gh {
		goto F
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = gi
	if gi != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
F:
	ac = *(*int32)(unsafe.Add(a, uint32(J)+88))
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(J)+88)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ac
	if ac != 0 {
		goto cF
	}
	gj = 0
	K = gj
	d = gj
G:
	gm = m.G1
	nj = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[36])))
	dq = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[39])))
	nk = *(*int32)(unsafe.Add(a, uint32(dq)+12))
	bo = m.Env.X_PyDict_GetItem_KnownHash(m, nj, dq, nk)
	a = m.M
	if bo == 0 {
		goto cG
	}
	gn = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gn {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = gn + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bo
	aB = bo
cI:
	no = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[40])))
	np = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	gs = *(*int32)(unsafe.Add(a, uint32(np)+72))
	if gs == 0 {
		goto cJ
	}
	nq = m.T0[gs].(func(*base.Module, int32, int32) int32)(m, aB, gr)
	a = m.M
	e = nq
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	if e == 0 {
		goto a7
	}
	gt = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gt {
		goto a8
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = gu
	if gu != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	if d == e {
		cd = 1
		goto H
	}
	ns = *(*int32)(unsafe.Add(a, uint32(d)+4))
	nt = *(*int32)(unsafe.Add(a, uint32(ns)+84))
	if -1 < nt {
		goto I
	}
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if nu&64 == 0 {
		goto I
	}
	nv = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gv = *(*int32)(unsafe.Add(a, uint32(nv)+84))
	if -1 < gv {
		goto a9
	}
	nw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if nw&64 == 0 {
		goto a9
	}
	gw = 1
	if d == e {
		bp = gw
		goto g
	}
	ds = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if ds == 0 {
		goto cL
	}
	gx = *(*int32)(unsafe.Add(a, uint32(ds)+8))
	if 1 <= gx {
		goto cM
	}
	gB = 0
cN:
	cd = gB
H:
	gJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gJ {
		goto ba
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gK
	if gK != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ba:
	gL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gL
	if ac == gL {
		goto bb
	}
	nF = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	if nF == K {
		goto bb
	}
	nG = m.Env.PyException_SetTraceback(m, ac, K)
	a = m.M
bb:
	ce = *(*int32)(unsafe.Add(a, uint32(J)+88))
	*(*int32)(unsafe.Add(a, uint32(J)+88)) = ac
	if ce == 0 {
		goto J
	}
	gM = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < gM {
		goto J
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = gN
	if gN != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
J:
	if d == 0 {
		goto K
	}
	gO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gO {
		goto K
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gP
	if gP != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	if K == 0 {
		goto L
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gQ {
		goto L
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gR
	if gR != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
L:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = br
	if cd == br {
		eS = br
		eT = ab
		goto M
	}
	gS = m.G1
	Fn7806(m, gS+75807, ab, gS+1614)
	a = m.M
	Fn7909(m, J, b+44, b+32, b+24)
	a = m.M
	L = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	nH = *(*int32)(unsafe.Add(a, uint32(L)+92))
	dD = nH
cO:
	aC = *(*int32)(unsafe.Add(a, uint32(dD)))
	if aC == 0 {
		goto cP
	}
	nI = m.G5
	if aC != nI {
		goto cQ
	}
cP:
	gT = *(*int32)(unsafe.Add(a, uint32(dD)+4))
	if gT != 0 {
		dD = gT
		goto cO
	}
	dE = 0
	cf = dE
	o = dE
	r = dE
cR:
	gW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = gW
	gX = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[36])))
	dG = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[37])))
	nL = *(*int32)(unsafe.Add(a, uint32(dG)+12))
	bs = m.Env.X_PyDict_GetItem_KnownHash(m, nK, dG, nL)
	a = m.M
	if bs == gW {
		goto cS
	}
	gY = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gY {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = gY + 1
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bs
	aD = bs
cU:
	nP = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[38])))
	nQ = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	g1 = *(*int32)(unsafe.Add(a, uint32(nQ)+72))
	if g1 == 0 {
		goto cV
	}
	nR = m.T0[g1].(func(*base.Module, int32, int32) int32)(m, aD, g0)
	a = m.M
	x = nR
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	if x == 0 {
		N = 118
		goto b
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < g2 {
		goto bc
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = g3
	if g3 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bc:
	nT = *(*int32)(unsafe.Add(a, uint32(x)+4))
	nU = m.G43
	if nT == nU {
		goto cX
	}
	bt = x
	a4 = 0
	g8 = X
	g9 = -2147483647
cY:
	nV = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = nV
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = a4
	nW = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ad
	if ad == 0 {
		goto u
	}
	ha = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ha {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ha + 1
cZ:
	hb = m.Env.PyObject_Vectorcall(m, bt, g8, g9, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hb
	if a4 == 0 {
		goto N
	}
	hc = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < hc {
		goto N
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = hd
	if hd != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	he = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < he {
		goto bd
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = hf
	if hf != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	hg = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < hg {
		goto be
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = hh
	if hh != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
be:
	hi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hi
	if hb == hi {
		goto u
	}
	hj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hj
	hk = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[36])))
	dI = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[42])))
	nY = *(*int32)(unsafe.Add(a, uint32(dI)+12))
	bu = m.Env.X_PyDict_GetItem_KnownHash(m, nX, dI, nY)
	a = m.M
	if bu == hj {
		goto c0
	}
	hl = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < hl {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = hl + 1
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bu
	aE = bu
c2:
	n2 = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[43])))
	n3 = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	ho = *(*int32)(unsafe.Add(a, uint32(n3)+72))
	if ho == 0 {
		goto c3
	}
	n4 = m.T0[ho].(func(*base.Module, int32, int32) int32)(m, aE, hn)
	a = m.M
	y = n4
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	dK = 119
	if y == 0 {
		N = dK
		goto b
	}
	hp = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < hp {
		goto bf
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = hq
	if hq != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	n6 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	n7 = m.G43
	if n6 == n7 {
		goto c5
	}
	ae = 0
	ci = -2147483648
	aF = y
	cj = X
O:
	hv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hv
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	dM = Fn7798(m, aF, cj, ci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dM
	if ae == hv {
		goto P
	}
	hw = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hw {
		goto P
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hx
	if hx != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	hy = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < hy {
		goto bg
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = hz
	if hz != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bg:
	hA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hA
	if dM == hA {
		N = dK
		goto b
	}
	ck = m.Env.PyList_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ck
	if ck == 0 {
		N = dK
		goto b
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	*(*int32)(unsafe.Add(a, uint32(n8))) = dM
	af = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = af
	if af == 0 {
		N = 118
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = ck
	n9 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = n9
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dN
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dN
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	hB = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < hB {
		goto bh
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = hC
	if hC != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	dP = *(*int32)(unsafe.Add(a, uint32(b)+32))
	hD = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < hD {
		goto bi
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = hE
	if hE != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	hF = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < hF {
		goto bj
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = hG
	if hG != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
bj:
	hH = *(*int32)(unsafe.Add(a, uint32(L)+92))
	cl = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = cf
	hI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = hI
	if cl == hI {
		goto Q
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < hJ {
		goto Q
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = hK
	if hK != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
Q:
	if o == 0 {
		goto R
	}
	hL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hL {
		goto R
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hM
	if hM != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
R:
	if r == 0 {
		E = af
		goto f
	}
	hN = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hN {
		E = af
		goto f
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = hO
	if hO == 0 {
		ln = af
		goto bk
	}
	E = af
f:
	lo = *(*int32)(unsafe.Add(a, uint32(J)+92))
	cT = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(lo))) = bX
	if cT == 0 {
		goto S
	}
	lp = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < lp {
		goto S
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = lq
	if lq != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
S:
	if l == 0 {
		goto T
	}
	lr = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < lr {
		goto T
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ls
	if ls != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
T:
	if n == 0 {
		bh = E
		bi = c
		bj = k
		goto v
	}
	lt = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < lt {
		bh = E
		bi = c
		bj = k
		goto v
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = lu
	if lu != 0 {
		bh = E
		bi = c
		bj = k
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	bh = E
	bi = c
	bj = k
v:
	if bi == 0 {
		c7 = bh
		aV = bj
		goto U
	}
	aS = bh
	aT = bi
	aU = bj
w:
	mj = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < mj {
		c7 = aS
		aV = aU
		goto U
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = mk
	if mk != 0 {
		c7 = aS
		aV = aU
		goto U
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	c7 = aS
	aV = aU
U:
	if aV == 0 {
		goto V
	}
	ml = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ml {
		goto V
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = mm
	if mm != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
V:
	m.G0 = b + 48
	return c7
c:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if cY == 0 {
		goto W
	}
	lR = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < lR {
		goto W
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = lS
	if lS != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
W:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if cZ == 0 {
		goto X
	}
	lT = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < lT {
		goto X
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = lU
	if lU != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
X:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if c0 == 0 {
		goto Y
	}
	lV = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < lV {
		goto Y
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = lW
	if lW != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
Y:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if c1 == 0 {
		goto Z
	}
	lX = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < lX {
		goto Z
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = lY
	if lY != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
Z:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if c2 == 0 {
		goto aa
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < lZ {
		goto aa
	}
	l1 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = l1
	if l1 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
aa:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if c3 == 0 {
		goto ab
	}
	l2 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < l2 {
		goto ab
	}
	l3 = l2 + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = l3
	if l3 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
ab:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if c4 == 0 {
		goto ac
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < l4 {
		goto ac
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = l5
	if l5 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
ac:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if c5 == 0 {
		goto ad
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < l6 {
		goto ad
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = l7
	if l7 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
ad:
	if G == 0 {
		goto ae
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < l8 {
		goto ae
	}
	l9 = l8 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = l9
	if l9 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ae:
	if I == 0 {
		goto af
	}
	ma = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ma {
		goto af
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = mb
	if mb != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
af:
	if H == 0 {
		goto ag
	}
	mc = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < mc {
		goto ag
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = md
	if md != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ag:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c6 == 0 {
		goto ah
	}
	me = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < me {
		goto ah
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = mf
	if mf != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
ah:
	if F == 0 {
		goto ai
	}
	mg = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < mg {
		goto ai
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = mh
	if mh != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ai:
	mi = m.G1
	Fn7806(m, mi+75807, aP, mi+1614)
	a = m.M
	bh = 0
	bi = aQ
	bj = aR
	goto v
a4:
	bU = 0
	F = t
	aP = eW
	G = bU
	aQ = bU
	H = bU
	I = bU
	aR = bU
	goto c
z:
	cX = 0
	F = eV
	aP = 104
	G = cX
	aQ = c
	H = cX
	I = cX
	aR = cX
	goto c
cq:
	e3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e0 != 0 {
		goto c6
	}
	e4 = 0 - e3
c7:
	mH = m.Env.PyLong_FromLong(m, e4+4)
	a = m.M
	j = mH
	goto t
co:
	mE = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[44])))
	e2 = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < e2 {
		k = c9
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = e2 + 1
	mF = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[44])))
	k = mG
	goto a6
cp:
	mB = m.G35
	if eY != mB {
		goto c8
	}
	pR = *(*float64)(unsafe.Add(a, uint32(c)+8))
	mC = m.Env.PyFloat_FromDouble(m, base.F64_sub(float64(4), pR))
	a = m.M
	j = mC
	goto t
cr:
	mx = m.G36
	my = *(*int32)(unsafe.Add(a, uint32(mx)+48))
	mz = *(*int32)(unsafe.Add(a, uint32(my)+4))
	mA = m.T0[mz].(func(*base.Module, int32, int32) int32)(m, eZ, c)
	a = m.M
	j = mA
	goto t
cs:
	mo = mn
	goto ct
c8:
	mD = m.Env.PyNumber_Subtract(m, eZ, c)
	a = m.M
	j = mD
	goto t
c6:
	e4 = e3
	goto c7
cu:
	mJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(mJ)+87)))
	if mK&1 == 0 {
		goto c9
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	e6 = int32(uint32(e5) >> 3)
	switch e6 {
	case 0:
		bW = e6
		goto A
	case 1:
		goto da
	default:
	}
	mL = m.Env.PyLong_AsSsize_t(m, j)
	a = m.M
	aW = mL
x:
	if aW != -1 {
		bW = aW
		goto A
	}
db:
	mM = m.Env.PyErr_Occurred(m)
	a = m.M
	if mM != 0 {
		eV = da
		goto z
	}
	bW = -1
	goto A
c9:
	bk = m.Env.PyNumber_Index(m, j)
	a = m.M
	if bk == 0 {
		goto db
	}
	db = Fn7902(m, bk)
	a = m.M
	e9 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < e9 {
		aW = db
		goto x
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fa
	if fa != 0 {
		aW = db
		goto x
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	aW = db
	goto x
da:
	e7 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if e5&2 != 0 {
		goto dc
	}
	e8 = e7
dd:
	aW = e8
	goto x
dc:
	e8 = 0 - e7
	goto dd
cx:
	fe = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fe {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = fe + 1
de:
	dg = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < ff {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = ff + 1
df:
	mR = m.Env.PyException_GetTraceback(m, ax)
	a = m.M
	bX = ax
	l = dg
	n = mR
	goto cy
cz:
	fj = m.Env.PyErr_Occurred(m)
	a = m.M
	if fj == 0 {
		goto bl
	}
	mU = m.G11
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	mW = m.Env.PyErr_GivenExceptionMatches(m, fj, mV)
	a = m.M
	if mW != 0 {
		goto dg
	}
	ab = 107
	goto e
bl:
	di = Fn7809(m, dh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = di
	if di != 0 {
		ay = di
		goto cB
	}
	ab = 107
	goto e
dg:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bl
cC:
	m0 = m.Env.PyObject_GetAttr(m, ay, fk)
	a = m.M
	u = m0
	goto cD
cE:
	fm = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fm {
		goto bm
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = fn
	if fn != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bm:
	aX = m.Env.PyNumber_Add(m, l0, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aX
	if aX == 0 {
		ab = 107
		goto e
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	m2 = m.G43
	if m1 == m2 {
		goto dh
	}
	aY = 0
	bm = u
	fs = X
	ft = -2147483647
di:
	m3 = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = m3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(b))) = aY
	m4 = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Y
	if Y == 0 {
		goto dj
	}
	fu = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fu {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = fu + 1
dk:
	fv = m.Env.PyObject_Vectorcall(m, bm, fs, ft, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fv
	if aY == 0 {
		goto aj
	}
	fw = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fw {
		goto aj
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fx
	if fx != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	fy = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fy {
		goto bn
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fz
	if fz != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	fA = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fA {
		goto bo
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fB
	if fB != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	fC = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fC {
		goto bp
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = fD
	if fD != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	if fv != 0 {
		goto dl
	}
dj:
	w = 107
	goto d
dh:
	bY = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	fo = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < fo {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = fo + 1
dm:
	fp = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < fp {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = fp + 1
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bZ
	fq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fq {
		goto bq
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fr
	if fr != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bq:
	aY = bY
	bm = bZ
	fs = b
	ft = 2
	goto di
dl:
	m5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if m5&1 != 0 {
		goto do
	}
	fE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fE
	fF = m.G1
	m6 = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[36])))
	dj = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[42])))
	m7 = *(*int32)(unsafe.Add(a, uint32(dj)+12))
	bn = m.Env.X_PyDict_GetItem_KnownHash(m, m6, dj, m7)
	a = m.M
	if bn == fE {
		goto dp
	}
	fG = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fG {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = fG + 1
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bn
	az = bn
dr:
	nb = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[45])))
	nc = *(*int32)(unsafe.Add(a, uint32(az)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(nc)+72))
	if fJ == 0 {
		goto ds
	}
	nd = m.T0[fJ].(func(*base.Module, int32, int32) int32)(m, az, fI)
	a = m.M
	v = nd
dt:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	dl = 108
	if v == 0 {
		w = dl
		goto d
	}
	fK = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fK {
		goto br
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fL
	if fL != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
br:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	nf = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ng = m.G43
	if nf == ng {
		goto du
	}
	aA = v
	Z = 0
	b0 = X
	b1 = -2147483648
ak:
	fQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fQ
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	dn = Fn7798(m, aA, b0, b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dn
	if Z == fQ {
		goto al
	}
	fR = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fR {
		goto al
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fS
	if fS != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	fT = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fT {
		goto bs
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fU
	if fU != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bs:
	fV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fV
	if dn == fV {
		w = dl
		goto d
	}
	b2 = m.Env.PyList_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b2
	if b2 == 0 {
		w = dl
		goto d
	}
	nh = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	*(*int32)(unsafe.Add(a, uint32(nh))) = dn
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	dp = b2
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dp
	aa = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aa
	if aa != 0 {
		goto dw
	}
	w = 107
	goto d
am:
	w = 108
	goto d
do:
	fW = 0
	do = m.Env.PyList_New(m, fW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = do
	if do == fW {
		goto am
	}
	dp = do
	goto dv
dp:
	fH = m.Env.PyErr_Occurred(m)
	a = m.M
	if fH == 0 {
		goto bt
	}
	m8 = m.G11
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	na = m.Env.PyErr_GivenExceptionMatches(m, fH, m9)
	a = m.M
	if na != 0 {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	goto am
bt:
	dk = Fn7809(m, dj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dk
	if dk == 0 {
		goto am
	}
	az = dk
	goto dr
dx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bt
ds:
	ne = m.Env.PyObject_GetAttr(m, az, fI)
	a = m.M
	v = ne
	goto dt
du:
	aZ = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	fM = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fM {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fM + 1
dy:
	fN = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fN {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = fN + 1
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a0
	dm = 1
	fO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fO {
		aA = a0
		Z = aZ
		b0 = b
		b1 = dm
		goto ak
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fP
	if fP != 0 {
		aA = a0
		Z = aZ
		b0 = b
		b1 = dm
		goto ak
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	aA = a0
	Z = aZ
	b0 = b
	b1 = dm
	goto ak
dw:
	*(*int32)(unsafe.Add(a, uint32(aa)+20)) = dp
	ni = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = ni
	fX = *(*int32)(unsafe.Add(a, uint32(J)+92))
	b3 = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = bX
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b4
	if b3 == b4 {
		goto an
	}
	fY = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < fY {
		goto an
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = fZ
	if fZ != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
an:
	if l == 0 {
		goto ao
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < f0 {
		goto ao
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = f1
	if f1 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ao:
	if n == 0 {
		aS = aa
		aT = c
		aU = k
		goto w
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < f2 {
		aS = aa
		aT = c
		aU = k
		goto w
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = f3
	if f3 != 0 {
		aS = aa
		aT = c
		aU = k
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	aS = aa
	aT = c
	aU = k
	goto w
cF:
	a1 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a1
	gk = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gk {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = gk + 1
dA:
	a2 = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a2
	if a2 == 0 {
		K = 0
		d = a1
		goto G
	}
	gl = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gl {
		K = a2
		d = a1
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = gl + 1
	K = a2
	d = a1
	goto G
h:
	lK = *(*int32)(unsafe.Add(a, uint32(J)+92))
	cW = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(lK))) = bX
	if cW == 0 {
		goto ap
	}
	lL = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < lL {
		goto ap
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = lM
	if lM != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
ap:
	if l == 0 {
		goto aq
	}
	lN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < lN {
		goto aq
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = lO
	if lO != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aq:
	if n == 0 {
		F = ar
		aP = as
		G = at
		aQ = c
		H = au
		I = av
		aR = k
		goto c
	}
	lP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < lP {
		F = ar
		aP = as
		G = at
		aQ = c
		H = au
		I = av
		aR = k
		goto c
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = lQ
	if lQ != 0 {
		F = ar
		aP = as
		G = at
		aQ = c
		H = au
		I = av
		aR = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	F = ar
	aP = as
	G = at
	aQ = c
	H = au
	I = av
	aR = k
	goto c
M:
	eU = 0
	ar = eS
	as = eT
	at = eU
	au = eU
	av = eU
	goto h
a7:
	eS = 0
	eT = 110
	goto M
cG:
	gp = m.Env.PyErr_Occurred(m)
	a = m.M
	if gp == 0 {
		goto bu
	}
	nl = m.G11
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	nn = m.Env.PyErr_GivenExceptionMatches(m, gp, nm)
	a = m.M
	if nn != 0 {
		goto dB
	}
	gq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = gq
	eS = gq
	eT = 110
	goto M
bu:
	dr = Fn7809(m, dq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dr
	if dr == 0 {
		goto a7
	}
	aB = dr
	goto cI
dB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bu
cJ:
	nr = m.Env.PyObject_GetAttr(m, aB, gr)
	a = m.M
	e = nr
	goto cK
I:
	nE = m.Env.PyErr_GivenExceptionMatches(m, d, e)
	a = m.M
	cd = nE
	goto H
a9:
	if gv&67108864 == 0 {
		goto I
	}
	dw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 <= dw {
		goto dC
	}
	dC = 0
bv:
	cd = dC
	goto H
g:
	gB = bp
	goto cN
cL:
	dv = d
dD:
	if dv == 0 {
		goto dE
	}
	gA = *(*int32)(unsafe.Add(a, uint32(dv)+128))
	if gA != e {
		dv = gA
		goto dD
	}
	bp = gw
	goto g
cM:
	dt = ds + 16
	du = gx + -1
dF:
	gy = *(*int32)(unsafe.Add(a, uint32(dt)))
	gz = base.B2i32(gy == e)
	if gy == e {
		bp = gz
		goto g
	}
	if du != 0 {
		dt = dt + 4
		du = du + -1
		goto dF
	}
	bp = gz
	goto g
dE:
	nx = m.G14
	bp = base.B2i32(e == nx)
	goto g
dC:
	dx = e + 16
	gC = dw
dG:
	ny = *(*int32)(unsafe.Add(a, uint32(dx)))
	if d == ny {
		goto dH
	}
	gD = gC + -1
	if gD != 0 {
		dx = dx + 4
		gC = gD
		goto dG
	}
	dy = 0
dI:
	a3 = *(*int32)(unsafe.Add(a, uint32(e+16+dy<<2)))
	nz = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	nA = *(*int32)(unsafe.Add(a, uint32(nz)+84))
	if -1 < nA {
		goto i
	}
	nB = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+87)))
	if nB&64 == 0 {
		goto i
	}
	cc = 1
	if d == a3 {
		bq = cc
		goto j
	}
	dz = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if dz == 0 {
		goto dJ
	}
	gE = *(*int32)(unsafe.Add(a, uint32(dz)+8))
	if gE < 1 {
		goto i
	}
	dA = dz + 16
	gF = gE
dK:
	nC = *(*int32)(unsafe.Add(a, uint32(dA)))
	if nC == a3 {
		bq = cc
		goto j
	}
	gG = gF + -1
	if gG == 0 {
		goto i
	}
	dA = dA + 4
	gF = gG
	goto dK
dH:
	dC = 1
	goto bv
j:
	dC = bq
	goto bv
dL:
	bq = 0
	goto j
i:
	gI = dy + 1
	if gI != dw {
		dy = gI
		goto dI
	}
	goto dL
dJ:
	dB = d
dM:
	if dB == 0 {
		goto dN
	}
	gH = *(*int32)(unsafe.Add(a, uint32(dB)+128))
	if gH != a3 {
		dB = gH
		goto dM
	}
	bq = cc
	goto j
dN:
	nD = m.G14
	if a3 == nD {
		bq = cc
		goto j
	}
	goto i
cQ:
	gU = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gU {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = gU + 1
dO:
	dF = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	gV = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < gV {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(dF))) = gV + 1
dP:
	nJ = m.Env.PyException_GetTraceback(m, aC)
	a = m.M
	cf = aC
	o = dF
	r = nJ
	goto cR
k:
	lD = *(*int32)(unsafe.Add(a, uint32(L)+92))
	cV = *(*int32)(unsafe.Add(a, uint32(lD)))
	*(*int32)(unsafe.Add(a, uint32(lD))) = cf
	if cV == 0 {
		goto ar
	}
	lE = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < lE {
		goto ar
	}
	lF = lE + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = lF
	if lF != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
ar:
	if o == 0 {
		goto as
	}
	lG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < lG {
		goto as
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = lH
	if lH != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
as:
	if r == 0 {
		ar = am
		as = an
		at = ao
		au = ap
		av = aq
		goto h
	}
	lI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < lI {
		ar = am
		as = an
		at = ao
		au = ap
		av = aq
		goto h
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = lJ
	if lJ != 0 {
		ar = am
		as = an
		at = ao
		au = ap
		av = aq
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	ar = am
	as = an
	at = ao
	au = ap
	av = aq
	goto h
at:
	eR = 0
	am = eP
	an = eQ
	ao = eR
	ap = eR
	aq = eR
	goto k
bw:
	eP = 0
	eQ = 121
	goto at
bx:
	lw = *(*int32)(unsafe.Add(a, uint32(P)+92))
	cU = *(*int32)(unsafe.Add(a, uint32(lw)))
	*(*int32)(unsafe.Add(a, uint32(lw))) = cu
	if cU == 0 {
		goto au
	}
	lx = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < lx {
		goto au
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = ly
	if ly != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
au:
	if z == 0 {
		goto av
	}
	lz = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < lz {
		goto av
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = lA
	if lA != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
av:
	if A == 0 {
		am = bP
		an = bQ
		ao = bR
		ap = bS
		aq = bT
		goto k
	}
	lB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < lB {
		am = bP
		an = bQ
		ao = bR
		ap = bS
		aq = bT
		goto k
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = lC
	if lC != 0 {
		am = bP
		an = bQ
		ao = bR
		ap = bS
		aq = bT
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	am = bP
	an = bQ
	ao = bR
	ap = bS
	aq = bT
	goto k
l:
	bP = bL
	bQ = bM
	bR = 0
	bS = bN
	bT = bO
	goto bx
aw:
	lv = 0
	bL = eN
	bM = eO
	bN = lv
	bO = lv
	goto l
by:
	eN = 0
	eO = 130
	goto aw
bz:
	eN = aM
	eO = 136
	goto aw
bk:
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	E = ln
	goto f
b:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if cm == 0 {
		goto ax
	}
	hP = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < hP {
		goto ax
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = hQ
	if hQ != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
ax:
	hR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hR
	cn = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if cn == hR {
		goto ay
	}
	hS = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < hS {
		goto ay
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = hT
	if hT != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
ay:
	hU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = hU
	co = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if co == hU {
		goto az
	}
	hV = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < hV {
		goto az
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = hW
	if hW != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
az:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if cp == 0 {
		goto aA
	}
	hX = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < hX {
		goto aA
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = hY
	if hY != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
aA:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if cq == 0 {
		goto aB
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < hZ {
		goto aB
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = h0
	if h0 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
aB:
	ag = *(*int32)(unsafe.Add(a, uint32(L)+88))
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(L)+88)) = dR
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dR
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dR
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ag
	if ag != 0 {
		goto dQ
	}
	h1 = 0
	f = h1
	O = h1
aC:
	h4 = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[36])))
	dS = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[39])))
	ob = *(*int32)(unsafe.Add(a, uint32(dS)+12))
	bv = m.Env.X_PyDict_GetItem_KnownHash(m, oa, dS, ob)
	a = m.M
	if bv == 0 {
		goto dR
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < h5 {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = h5 + 1
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bv
	aG = bv
dT:
	of = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[40])))
	og = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	h9 = *(*int32)(unsafe.Add(a, uint32(og)+72))
	if h9 == 0 {
		goto dU
	}
	oh = m.T0[h9].(func(*base.Module, int32, int32) int32)(m, aG, h8)
	a = m.M
	g = oh
dV:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto bw
	}
	ia = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ia {
		goto bA
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ib
	if ib != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	if f == g {
		cs = 1
		goto aD
	}
	oj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ok = *(*int32)(unsafe.Add(a, uint32(oj)+84))
	if -1 < ok {
		goto aE
	}
	ol = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if ol&64 == 0 {
		goto aE
	}
	om = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ic = *(*int32)(unsafe.Add(a, uint32(om)+84))
	if -1 < ic {
		goto bB
	}
	on = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if on&64 == 0 {
		goto bB
	}
	id = 1
	if f == g {
		bw = id
		goto m
	}
	dU = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if dU == 0 {
		goto dW
	}
	ie = *(*int32)(unsafe.Add(a, uint32(dU)+8))
	if 1 <= ie {
		goto dX
	}
	ij = 0
dY:
	cs = ij
aD:
	ir = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ir {
		goto bC
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = is
	if is != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bC:
	it = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = it
	if ag == it {
		goto bD
	}
	ow = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	if ow == O {
		goto bD
	}
	ox = m.Env.PyException_SetTraceback(m, ag, O)
	a = m.M
bD:
	ct = *(*int32)(unsafe.Add(a, uint32(L)+88))
	*(*int32)(unsafe.Add(a, uint32(L)+88)) = ag
	if ct == 0 {
		goto aF
	}
	iu = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < iu {
		goto aF
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = iv
	if iv != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
aF:
	if f == 0 {
		goto aG
	}
	iw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < iw {
		goto aG
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ix
	if ix != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aG:
	if O == 0 {
		goto aH
	}
	iy = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < iy {
		goto aH
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = iz
	if iz != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aH:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = by
	if cs == by {
		eP = by
		eQ = N
		goto at
	}
	iA = m.G1
	Fn7806(m, iA+75807, N, iA+1614)
	a = m.M
	Fn7909(m, L, b+36, b+16, b+20)
	a = m.M
	P = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	oy = *(*int32)(unsafe.Add(a, uint32(P)+92))
	d5 = oy
dZ:
	aH = *(*int32)(unsafe.Add(a, uint32(d5)))
	if aH == 0 {
		goto d0
	}
	oz = m.G5
	if aH != oz {
		goto d1
	}
d0:
	iB = *(*int32)(unsafe.Add(a, uint32(d5)+4))
	if iB != 0 {
		d5 = iB
		goto dZ
	}
	d6 = 0
	cu = d6
	z = d6
	A = d6
d2:
	iE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = iE
	iF = m.G1
	oB = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[36])))
	d8 = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[37])))
	oC = *(*int32)(unsafe.Add(a, uint32(d8)+12))
	bz = m.Env.X_PyDict_GetItem_KnownHash(m, oB, d8, oC)
	a = m.M
	if bz == iE {
		goto d3
	}
	iG = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < iG {
		Q = bz
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = iG + 1
	Q = bz
bE:
	oG = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[38])))
	oH = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	iK = *(*int32)(unsafe.Add(a, uint32(oH)+72))
	if iK == 0 {
		goto d4
	}
	oI = m.T0[iK].(func(*base.Module, int32, int32) int32)(m, Q, iJ)
	a = m.M
	B = oI
d5:
	cv = 126
	if B != 0 {
		goto d6
	}
	p = 0
	s = cv
	q = Q
a:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if cG == 0 {
		goto aI
	}
	jO = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < jO {
		goto aI
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = jP
	if jP != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
aI:
	jQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = jQ
	if q == jQ {
		goto aJ
	}
	jR = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < jR {
		goto aJ
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = jS
	if jS != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aJ:
	if p == 0 {
		goto aK
	}
	jT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < jT {
		goto aK
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = jU
	if jU != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aK:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if cH == 0 {
		goto aL
	}
	jV = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < jV {
		goto aL
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = jW
	if jW != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
aL:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if cI == 0 {
		goto aM
	}
	jX = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < jX {
		goto aM
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = jY
	if jY != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
aM:
	aj = *(*int32)(unsafe.Add(a, uint32(P)+88))
	en = 0
	*(*int32)(unsafe.Add(a, uint32(P)+88)) = en
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = en
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = en
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aj
	if aj != 0 {
		goto d7
	}
	jZ = 0
	T = jZ
	h = jZ
aN:
	j2 = m.G1
	pf = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[36])))
	eo = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[39])))
	pg = *(*int32)(unsafe.Add(a, uint32(eo)+12))
	bF = m.Env.X_PyDict_GetItem_KnownHash(m, pf, eo, pg)
	a = m.M
	if bF == 0 {
		goto d8
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < j3 {
		U = bF
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = j3 + 1
	U = bF
bF:
	pk = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[40])))
	pl = *(*int32)(unsafe.Add(a, uint32(U)+4))
	j7 = *(*int32)(unsafe.Add(a, uint32(pl)+72))
	if j7 == 0 {
		goto d9
	}
	pm = m.T0[j7].(func(*base.Module, int32, int32) int32)(m, U, j6)
	a = m.M
	i = pm
ea:
	if i != 0 {
		goto eb
	}
	j8 = 0
	bL = j8
	bM = 130
	bN = j8
	bO = U
	goto l
u:
	N = 118
	goto b
cS:
	gZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if gZ == 0 {
		goto bG
	}
	nM = m.G11
	nN = *(*int32)(unsafe.Add(a, uint32(nM)))
	nO = m.Env.PyErr_GivenExceptionMatches(m, gZ, nN)
	a = m.M
	if nO != 0 {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	goto u
bG:
	dH = Fn7809(m, dG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dH
	if dH == 0 {
		goto u
	}
	aD = dH
	goto cU
ec:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bG
cV:
	nS = m.Env.PyObject_GetAttr(m, aD, g0)
	a = m.M
	x = nS
	goto cW
cX:
	cg = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(x)+8))
	g4 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < g4 {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = g4 + 1
ed:
	g5 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < g5 {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = g5 + 1
ee:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ch
	g6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < g6 {
		goto bH
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = g7
	if g7 != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bH:
	bt = ch
	a4 = cg
	g8 = b
	g9 = 2
	goto cY
c0:
	hm = m.Env.PyErr_Occurred(m)
	a = m.M
	if hm == 0 {
		goto bI
	}
	nZ = m.G11
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)))
	n1 = m.Env.PyErr_GivenExceptionMatches(m, hm, n0)
	a = m.M
	if n1 != 0 {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	N = 119
	goto b
bI:
	dJ = Fn7809(m, dI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dJ
	if dJ != 0 {
		aE = dJ
		goto c2
	}
	N = 119
	goto b
ef:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bI
c3:
	n5 = m.Env.PyObject_GetAttr(m, aE, hn)
	a = m.M
	y = n5
	goto c4
c5:
	a5 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	hr = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < hr {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = hr + 1
eg:
	hs = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < hs {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = hs + 1
eh:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a6
	dL = 1
	ht = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ht {
		ae = a5
		ci = dL
		aF = a6
		cj = b
		goto O
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hu
	if hu != 0 {
		ae = a5
		ci = dL
		aF = a6
		cj = b
		goto O
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	ae = a5
	ci = dL
	aF = a6
	cj = b
	goto O
dQ:
	a7 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a7
	h2 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < h2 {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = h2 + 1
ei:
	a8 = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a8
	if a8 == 0 {
		f = a7
		O = 0
		goto aC
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < h3 {
		f = a7
		O = a8
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = h3 + 1
	f = a7
	O = a8
	goto aC
dR:
	h6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h6 == 0 {
		goto bJ
	}
	oc = m.G11
	od = *(*int32)(unsafe.Add(a, uint32(oc)))
	oe = m.Env.PyErr_GivenExceptionMatches(m, h6, od)
	a = m.M
	if oe != 0 {
		goto ej
	}
	h7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h7
	eP = h7
	eQ = 121
	goto at
bJ:
	dT = Fn7809(m, dS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dT
	if dT == 0 {
		goto bw
	}
	aG = dT
	goto dT
ej:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bJ
dU:
	oi = m.Env.PyObject_GetAttr(m, aG, h8)
	a = m.M
	g = oi
	goto dV
aE:
	ov = m.Env.PyErr_GivenExceptionMatches(m, f, g)
	a = m.M
	cs = ov
	goto aD
bB:
	if ic&67108864 == 0 {
		goto aE
	}
	dY = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 1 <= dY {
		goto ek
	}
	d4 = 0
bK:
	cs = d4
	goto aD
m:
	ij = bw
	goto dY
dW:
	dX = f
el:
	if dX == 0 {
		goto em
	}
	ii = *(*int32)(unsafe.Add(a, uint32(dX)+128))
	if ii != g {
		dX = ii
		goto el
	}
	bw = id
	goto m
dX:
	dV = dU + 16
	dW = ie + -1
en:
	ig = *(*int32)(unsafe.Add(a, uint32(dV)))
	ih = base.B2i32(ig == g)
	if ig == g {
		bw = ih
		goto m
	}
	if dW != 0 {
		dV = dV + 4
		dW = dW + -1
		goto en
	}
	bw = ih
	goto m
em:
	oo = m.G14
	bw = base.B2i32(g == oo)
	goto m
ek:
	dZ = g + 16
	ik = dY
eo:
	op = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if f == op {
		goto ep
	}
	il = ik + -1
	if il != 0 {
		dZ = dZ + 4
		ik = il
		goto eo
	}
	d0 = 0
eq:
	a9 = *(*int32)(unsafe.Add(a, uint32(g+16+d0<<2)))
	oq = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	or = *(*int32)(unsafe.Add(a, uint32(oq)+84))
	if -1 < or {
		goto n
	}
	os = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+87)))
	if os&64 == 0 {
		goto n
	}
	cr = 1
	if f == a9 {
		bx = cr
		goto o
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if d1 == 0 {
		goto er
	}
	im = *(*int32)(unsafe.Add(a, uint32(d1)+8))
	if im < 1 {
		goto n
	}
	d2 = d1 + 16
	in = im
es:
	ot = *(*int32)(unsafe.Add(a, uint32(d2)))
	if ot == a9 {
		bx = cr
		goto o
	}
	io = in + -1
	if io == 0 {
		goto n
	}
	d2 = d2 + 4
	in = io
	goto es
ep:
	d4 = 1
	goto bK
o:
	d4 = bx
	goto bK
et:
	bx = 0
	goto o
n:
	iq = d0 + 1
	if iq != dY {
		d0 = iq
		goto eq
	}
	goto et
er:
	d3 = f
eu:
	if d3 == 0 {
		goto ev
	}
	ip = *(*int32)(unsafe.Add(a, uint32(d3)+128))
	if ip != a9 {
		d3 = ip
		goto eu
	}
	bx = cr
	goto o
ev:
	ou = m.G14
	if a9 == ou {
		bx = cr
		goto o
	}
	goto n
d1:
	iC = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < iC {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = iC + 1
ew:
	d7 = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	iD = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < iD {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(d7))) = iD + 1
ex:
	oA = m.Env.PyException_GetTraceback(m, aH)
	a = m.M
	cu = aH
	z = d7
	A = oA
	goto d2
p:
	lg = *(*int32)(unsafe.Add(a, uint32(L)+92))
	cS = *(*int32)(unsafe.Add(a, uint32(lg)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = cf
	if cS == 0 {
		goto aO
	}
	lh = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < lh {
		goto aO
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = li
	if li != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
aO:
	if o == 0 {
		goto aP
	}
	lj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < lj {
		goto aP
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = lk
	if lk != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aP:
	if r == 0 {
		E = al
		goto f
	}
	ll = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ll {
		E = al
		goto f
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = lm
	if lm != 0 {
		E = al
		goto f
	}
	ln = al
	goto bk
y:
	p = cE
	s = cF
	q = 0
	goto a
bL:
	cE = 0
	cF = 126
	goto y
d3:
	iH = m.Env.PyErr_Occurred(m)
	a = m.M
	if iH == 0 {
		goto ey
	}
	oD = m.G11
	oE = *(*int32)(unsafe.Add(a, uint32(oD)))
	oF = m.Env.PyErr_GivenExceptionMatches(m, iH, oE)
	a = m.M
	if oF == 0 {
		goto bL
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ey:
	iI = Fn7809(m, d8)
	a = m.M
	if iI == 0 {
		goto bL
	}
	Q = iI
	goto bE
d4:
	oJ = m.Env.PyObject_GetAttr(m, Q, iJ)
	a = m.M
	B = oJ
	goto d5
d6:
	iL = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < iL {
		goto bM
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = iM
	if iM != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bM:
	oK = m.G1
	oL = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[46])))
	ba = m.Env.PyNumber_Add(m, l0, oL)
	a = m.M
	if ba == 0 {
		cE = B
		cF = cv
		goto y
	}
	oM = *(*int32)(unsafe.Add(a, uint32(B)+4))
	oN = m.G43
	if oM == oN {
		goto ez
	}
	bb = B
	iR = -2147483647
	iS = 0
	iT = X
eA:
	oO = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = oO
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(b))) = iS
	oP = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[41])))
	if aI == 0 {
		p = bb
		s = cv
		q = ba
		goto a
	}
	iU = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < iU {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = iU + 1
eB:
	oQ = m.Env.PyObject_Vectorcall(m, bb, iT, iR, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = oQ
	cx = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if cx == 0 {
		goto aQ
	}
	iV = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < iV {
		goto aQ
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = iW
	if iW != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	iX = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < iX {
		goto bN
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = iY
	if iY != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bN:
	iZ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < iZ {
		goto bO
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = i0
	if i0 != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bO:
	i1 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < i1 {
		goto bP
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = i2
	if i2 != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bP:
	oR = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if oR == 0 {
		goto bQ
	}
	i3 = m.G1
	oS = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[36])))
	ea = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[42])))
	oT = *(*int32)(unsafe.Add(a, uint32(ea)+12))
	bA = m.Env.X_PyDict_GetItem_KnownHash(m, oS, ea, oT)
	a = m.M
	if bA == 0 {
		goto eC
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < i4 {
		R = bA
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = i4 + 1
	R = bA
bR:
	oX = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[43])))
	oY = *(*int32)(unsafe.Add(a, uint32(R)+4))
	i8 = *(*int32)(unsafe.Add(a, uint32(oY)+72))
	if i8 == 0 {
		goto eD
	}
	oZ = m.T0[i8].(func(*base.Module, int32, int32) int32)(m, R, i7)
	a = m.M
	C = oZ
eE:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = C
	if C != 0 {
		goto eF
	}
	p = 0
	s = 127
	q = R
	goto a
ez:
	cw = *(*int32)(unsafe.Add(a, uint32(B)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cw
	d9 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	iN = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < iN {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = iN + 1
eG:
	iO = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < iO {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = iO + 1
eH:
	iP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < iP {
		goto bS
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = iQ
	if iQ != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bS:
	bb = d9
	iR = 2
	iS = cw
	iT = b
	goto eA
bQ:
	cE = 0
	cF = cv
	goto y
bT:
	cE = 0
	cF = 127
	goto y
eC:
	i5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i5 == 0 {
		goto eI
	}
	oU = m.G11
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	oW = m.Env.PyErr_GivenExceptionMatches(m, i5, oV)
	a = m.M
	if oW == 0 {
		goto bT
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eI:
	i6 = Fn7809(m, ea)
	a = m.M
	if i6 == 0 {
		goto bT
	}
	R = i6
	goto bR
eD:
	o0 = m.Env.PyObject_GetAttr(m, R, i7)
	a = m.M
	C = o0
	goto eE
eF:
	i9 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < i9 {
		goto bU
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ja
	if ja != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bU:
	o1 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	o2 = m.G43
	if o1 == o2 {
		goto eJ
	}
	ah = 0
	cy = -2147483648
	aJ = C
	cz = X
aR:
	jf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jf
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	aK = Fn7798(m, aJ, cz, cy)
	a = m.M
	if ah == jf {
		goto aS
	}
	jg = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < jg {
		goto aS
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = jh
	if jh != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aS:
	ji = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ji {
		goto bV
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = jj
	if jj != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bV:
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cA
	if aK != 0 {
		goto eK
	}
	p = 0
	s = 127
	q = cA
	goto a
eJ:
	bc = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(C)+12))
	jb = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < jb {
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = jb + 1
eL:
	jc = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < jc {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = jc + 1
eM:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bc
	eb = 1
	jd = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < jd {
		ah = bB
		cy = eb
		aJ = bc
		cz = b
		goto aR
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = je
	if je != 0 {
		ah = bB
		cy = eb
		aJ = bc
		cz = b
		goto aR
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	ah = bB
	cy = eb
	aJ = bc
	cz = b
	goto aR
eK:
	jk = m.G1
	o3 = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[36])))
	ec = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[42])))
	o4 = *(*int32)(unsafe.Add(a, uint32(ec)+12))
	bC = m.Env.X_PyDict_GetItem_KnownHash(m, o3, ec, o4)
	a = m.M
	if bC == 0 {
		goto eN
	}
	jl = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < jl {
		S = bC
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = jl + 1
	S = bC
bW:
	o8 = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[45])))
	o9 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	jp = *(*int32)(unsafe.Add(a, uint32(o9)+72))
	if jp == 0 {
		goto eO
	}
	pa = m.T0[jp].(func(*base.Module, int32, int32) int32)(m, S, jo)
	a = m.M
	D = pa
eP:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	if D != 0 {
		goto eQ
	}
	p = aK
	s = 128
	q = S
	goto a
eN:
	jm = m.Env.PyErr_Occurred(m)
	a = m.M
	if jm == 0 {
		goto bX
	}
	o5 = m.G11
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)))
	o7 = m.Env.PyErr_GivenExceptionMatches(m, jm, o6)
	a = m.M
	if o7 != 0 {
		goto eR
	}
	p = aK
	s = 128
	q = cA
	goto a
bX:
	jn = Fn7809(m, ec)
	a = m.M
	if jn != 0 {
		S = jn
		goto bW
	}
	p = aK
	s = 128
	q = cA
	goto a
eR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bX
eO:
	pb = m.Env.PyObject_GetAttr(m, S, jo)
	a = m.M
	D = pb
	goto eP
eQ:
	jq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < jq {
		goto bY
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = jr
	if jr != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bY:
	pc = *(*int32)(unsafe.Add(a, uint32(D)+4))
	pd = m.G43
	if pc == pd {
		goto eS
	}
	aL = D
	ai = 0
	cB = -2147483648
	cC = X
aT:
	jw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jw
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	ee = Fn7798(m, aL, cC, cB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ee
	if ai == jw {
		goto aU
	}
	jx = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < jx {
		goto aU
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = jy
	if jy != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aU:
	jz = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < jz {
		goto bZ
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = jA
	if jA != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bZ:
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ef
	if ee != 0 {
		goto eT
	}
	p = aK
	s = 128
	q = ef
	goto a
eS:
	bd = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(D)+12))
	js = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < js {
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = js + 1
eU:
	jt = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < jt {
		goto eV
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = jt + 1
eV:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bd
	ed = 1
	ju = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ju {
		aL = bd
		ai = bD
		cB = ed
		cC = b
		goto aT
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = jv
	if jv != 0 {
		aL = bd
		ai = bD
		cB = ed
		cC = b
		goto aT
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	aL = bd
	ai = bD
	cB = ed
	cC = b
	goto aT
eT:
	cD = m.Env.PyList_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cD
	if cD == 0 {
		p = aK
		s = 127
		q = ef
		goto a
	}
	jB = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	*(*int32)(unsafe.Add(a, uint32(jB)+4)) = ee
	*(*int32)(unsafe.Add(a, uint32(jB))) = aK
	bE = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bE
	if bE == 0 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bE)+20)) = cD
	pe = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(bE)+16)) = pe
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eg
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eg
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(b)+44))
	jC = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < jC {
		goto b0
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = jD
	if jD != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	ei = *(*int32)(unsafe.Add(a, uint32(b)+36))
	jE = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < jE {
		goto b1
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = jF
	if jF != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	ej = *(*int32)(unsafe.Add(a, uint32(b)+32))
	jG = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < jG {
		goto b2
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = jH
	if jH != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	ek = *(*int32)(unsafe.Add(a, uint32(b)+24))
	jI = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < jI {
		goto b3
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = jJ
	if jJ != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	el = *(*int32)(unsafe.Add(a, uint32(b)+20))
	jK = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < jK {
		goto b4
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = jL
	if jL != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	em = *(*int32)(unsafe.Add(a, uint32(b)+16))
	jM = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < jM {
		goto b5
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = jN
	if jN != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	Fn7915(m, P, z, cu, A)
	a = m.M
	al = bE
	goto p
d7:
	be = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = be
	j0 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < j0 {
		goto eW
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = j0 + 1
eW:
	bf = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bf
	if bf == 0 {
		T = 0
		h = be
		goto aN
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < j1 {
		T = bf
		h = be
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = j1 + 1
	T = bf
	h = be
	goto aN
d8:
	j4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j4 == 0 {
		goto eX
	}
	ph = m.G11
	pi = *(*int32)(unsafe.Add(a, uint32(ph)))
	pj = m.Env.PyErr_GivenExceptionMatches(m, j4, pi)
	a = m.M
	if pj == 0 {
		goto by
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eX:
	j5 = Fn7809(m, eo)
	a = m.M
	if j5 == 0 {
		goto by
	}
	U = j5
	goto bF
d9:
	pn = m.Env.PyObject_GetAttr(m, U, j6)
	a = m.M
	i = pn
	goto ea
eb:
	j9 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < j9 {
		goto b6
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ka
	if ka != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
b6:
	if h == i {
		cK = 1
		goto aV
	}
	po = *(*int32)(unsafe.Add(a, uint32(h)+4))
	pp = *(*int32)(unsafe.Add(a, uint32(po)+84))
	if -1 < pp {
		goto aW
	}
	pq = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if pq&64 == 0 {
		goto aW
	}
	pr = *(*int32)(unsafe.Add(a, uint32(i)+4))
	kb = *(*int32)(unsafe.Add(a, uint32(pr)+84))
	if -1 < kb {
		goto b7
	}
	ps = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if ps&64 == 0 {
		goto b7
	}
	kc = 1
	if h == i {
		bG = kc
		goto q
	}
	ep = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if ep == 0 {
		goto eY
	}
	kd = *(*int32)(unsafe.Add(a, uint32(ep)+8))
	if 1 <= kd {
		goto eZ
	}
	kh = 0
e0:
	cK = kh
aV:
	kp = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < kp {
		goto b8
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = kq
	if kq != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
b8:
	if aj == 0 {
		goto b9
	}
	pB = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	if pB == T {
		goto b9
	}
	pC = m.Env.PyException_SetTraceback(m, aj, T)
	a = m.M
b9:
	cL = *(*int32)(unsafe.Add(a, uint32(P)+88))
	*(*int32)(unsafe.Add(a, uint32(P)+88)) = aj
	if cL == 0 {
		goto aX
	}
	kr = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < kr {
		goto aX
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = ks
	if ks != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
aX:
	if h == 0 {
		goto aY
	}
	kt = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < kt {
		goto aY
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ku
	if ku != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aY:
	if T == 0 {
		goto aZ
	}
	kv = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < kv {
		goto aZ
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = kw
	if kw != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aZ:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aM
	if cK == aM {
		eN = aM
		eO = s
		goto aw
	}
	cM = m.G1
	Fn7806(m, cM+75807, s, cM+1614)
	a = m.M
	Fn7909(m, P, b+28, b+12, b+40)
	a = m.M
	pD = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[36])))
	eA = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[42])))
	pE = *(*int32)(unsafe.Add(a, uint32(eA)+12))
	bI = m.Env.X_PyDict_GetItem_KnownHash(m, pD, eA, pE)
	a = m.M
	if bI == 0 {
		goto e1
	}
	kx = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < kx {
		V = bI
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = kx + 1
	V = bI
ca:
	pI = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[47])))
	pJ = *(*int32)(unsafe.Add(a, uint32(V)+4))
	kB = *(*int32)(unsafe.Add(a, uint32(pJ)+72))
	if kB == 0 {
		goto e2
	}
	pK = m.T0[kB].(func(*base.Module, int32, int32) int32)(m, V, kA)
	a = m.M
	W = pK
e3:
	cN = 136
	if W != 0 {
		goto e4
	}
	kC = 0
	bP = aM
	bQ = cN
	bR = V
	bS = kC
	bT = kC
	goto bx
aW:
	pA = m.Env.PyErr_GivenExceptionMatches(m, h, i)
	a = m.M
	cK = pA
	goto aV
b7:
	if kb&67108864 == 0 {
		goto aW
	}
	et = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if 1 <= et {
		goto e5
	}
	ez = 0
cb:
	cK = ez
	goto aV
q:
	kh = bG
	goto e0
eY:
	es = h
e6:
	if es == 0 {
		goto e7
	}
	kg = *(*int32)(unsafe.Add(a, uint32(es)+128))
	if kg != i {
		es = kg
		goto e6
	}
	bG = kc
	goto q
eZ:
	eq = ep + 16
	er = kd + -1
e8:
	ke = *(*int32)(unsafe.Add(a, uint32(eq)))
	kf = base.B2i32(ke == i)
	if ke == i {
		bG = kf
		goto q
	}
	if er != 0 {
		eq = eq + 4
		er = er + -1
		goto e8
	}
	bG = kf
	goto q
e7:
	pt = m.G14
	bG = base.B2i32(i == pt)
	goto q
e5:
	eu = i + 16
	ki = et
e9:
	pu = *(*int32)(unsafe.Add(a, uint32(eu)))
	if h == pu {
		goto fa
	}
	kj = ki + -1
	if kj != 0 {
		eu = eu + 4
		ki = kj
		goto e9
	}
	ev = 0
fb:
	bg = *(*int32)(unsafe.Add(a, uint32(i+16+ev<<2)))
	pv = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	pw = *(*int32)(unsafe.Add(a, uint32(pv)+84))
	if -1 < pw {
		goto r
	}
	px = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+87)))
	if px&64 == 0 {
		goto r
	}
	cJ = 1
	if h == bg {
		bH = cJ
		goto s
	}
	ew = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if ew == 0 {
		goto fc
	}
	kk = *(*int32)(unsafe.Add(a, uint32(ew)+8))
	if kk < 1 {
		goto r
	}
	ex = ew + 16
	kl = kk
fd:
	py = *(*int32)(unsafe.Add(a, uint32(ex)))
	if py == bg {
		bH = cJ
		goto s
	}
	km = kl + -1
	if km == 0 {
		goto r
	}
	ex = ex + 4
	kl = km
	goto fd
fa:
	ez = 1
	goto cb
s:
	ez = bH
	goto cb
fe:
	bH = 0
	goto s
r:
	ko = ev + 1
	if ko != et {
		ev = ko
		goto fb
	}
	goto fe
fc:
	ey = h
ff:
	if ey == 0 {
		goto fg
	}
	kn = *(*int32)(unsafe.Add(a, uint32(ey)+128))
	if kn != bg {
		ey = kn
		goto ff
	}
	bH = cJ
	goto s
fg:
	pz = m.G14
	if bg == pz {
		bH = cJ
		goto s
	}
	goto r
e1:
	ky = m.Env.PyErr_Occurred(m)
	a = m.M
	if ky == 0 {
		goto fh
	}
	pF = m.G11
	pG = *(*int32)(unsafe.Add(a, uint32(pF)))
	pH = m.Env.PyErr_GivenExceptionMatches(m, ky, pG)
	a = m.M
	if pH == 0 {
		goto bz
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fh:
	kz = Fn7809(m, eA)
	a = m.M
	if kz == 0 {
		goto bz
	}
	V = kz
	goto ca
e2:
	pL = m.Env.PyObject_GetAttr(m, V, kA)
	a = m.M
	W = pL
	goto e3
e4:
	kD = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < kD {
		goto cc
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = kE
	if kE != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
cc:
	pM = *(*int32)(unsafe.Add(a, uint32(W)+4))
	pN = m.G43
	if pM == pN {
		goto fi
	}
	aN = W
	ak = 0
	cO = -2147483648
	cP = X
a0:
	kJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = kJ
	*(*int32)(unsafe.Add(a, uint32(b))) = ak
	eC = Fn7798(m, aN, cP, cO)
	a = m.M
	if ak == kJ {
		goto a1
	}
	kK = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < kK {
		goto a1
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = kL
	if kL != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
a1:
	kM = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < kM {
		goto cd
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = kN
	if kN != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
cd:
	eD = 0
	if eC != 0 {
		goto fj
	}
	kO = 0
	bL = kO
	bM = cN
	bN = kO
	bO = eD
	goto l
fi:
	bJ = *(*int32)(unsafe.Add(a, uint32(W)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(W)+12))
	kF = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < kF {
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = kF + 1
fk:
	kG = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < kG {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = kG + 1
fl:
	eB = 1
	kH = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < kH {
		aN = bJ
		ak = bK
		cO = eB
		cP = b
		goto a0
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = kI
	if kI != 0 {
		aN = bJ
		ak = bK
		cO = eB
		cP = b
		goto a0
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	aN = bJ
	ak = bK
	cO = eB
	cP = b
	goto a0
fj:
	cQ = m.Env.PyList_New(m, int32(1))
	a = m.M
	if cQ == 0 {
		bL = 0
		bM = cN
		bN = eC
		bO = eD
		goto l
	}
	pO = *(*int32)(unsafe.Add(a, uint32(cQ)+12))
	*(*int32)(unsafe.Add(a, uint32(pO))) = eC
	aO = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aO == 0 {
		bL = cQ
		bM = cN
		bN = 0
		bO = eD
		goto l
	}
	kP = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < kP {
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = kP + 1
fm:
	*(*int32)(unsafe.Add(a, uint32(aO)+20)) = cQ
	*(*int32)(unsafe.Add(a, uint32(aO)+16)) = l0
	eE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	kQ = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < kQ {
		goto ce
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = kR
	if kR != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	eF = *(*int32)(unsafe.Add(a, uint32(b)+40))
	kS = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < kS {
		goto cf
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(eF))) = kT
	if kT != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	eG = *(*int32)(unsafe.Add(a, uint32(b)+36))
	kU = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < kU {
		goto cg
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(eG))) = kV
	if kV != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, eG)
	a = m.M
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	eH = *(*int32)(unsafe.Add(a, uint32(b)+32))
	kW = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < kW {
		goto ch
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(eH))) = kX
	if kX != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	eI = *(*int32)(unsafe.Add(a, uint32(b)+28))
	kY = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < kY {
		goto ci
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(eI))) = kZ
	if kZ != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	k0 = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < k0 {
		goto cj
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = k1
	if k1 != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	eK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	k2 = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < k2 {
		goto ck
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = k3
	if k3 != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	eL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	k4 = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < k4 {
		goto cl
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = k5
	if k5 != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	eM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k6 = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < k6 {
		goto cm
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = k7
	if k7 != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
cm:
	k8 = *(*int32)(unsafe.Add(a, uint32(P)+92))
	cR = *(*int32)(unsafe.Add(a, uint32(k8)))
	*(*int32)(unsafe.Add(a, uint32(k8))) = cu
	k9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k9
	if cR == k9 {
		goto a2
	}
	la = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < la {
		goto a2
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = lb
	if lb != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
a2:
	if z == 0 {
		goto a3
	}
	lc = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < lc {
		goto a3
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ld
	if ld != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
a3:
	if A == 0 {
		al = aO
		goto p
	}
	le = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < le {
		al = aO
		goto p
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = lf
	if lf != 0 {
		al = aO
		goto p
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	al = aO
	goto p
}
func Fn8266(m *base.Module, l0 int32) int32 {
	a := m.M
	var nj, b, ff, fg, nk, dC, nl, bh, fh, fi, nm, nn, no, fj, Z, np int32
	var nq, dD, dE, fk, fl, fm, fn, bi, aB, fo, fp, fq, d, fr, fs, ft int32
	var fu, an, cr, c, f, g, h, e, nr, ns, nt, nu, fv, fw, fx, as int32
	var fy, nv, dF, nw, bj, fz, fA, nx, ny, nz, fB, at, fC, fD, fE, fF int32
	var fG, fH, fI, fJ, nA, dG, nB, bk, fK, fL, nC, nD, nE, fM, fN, fO int32
	var nF, nG, Q, fP, fQ, nH, nI, nJ, nK, fR, fS, fT, fU, fV, fW, fX int32
	var A, nL, dH, au, nM, fY, dI, fZ, dJ, f0, nN, cs, B, C, f1, nO int32
	var dK, nP, bl, f2, f3, nQ, nR, nS, f4, aa, nT, nU, dL, dM, f5, f6 int32
	var f7, f8, aC, bm, f9, ga, nV, nW, k, gb, gc, gd, ge, gf, nX, nY int32
	var gg, gh, ct, gi, nZ, gj, dN, gk, gl, bn, n0, n1, n2, n3, gm, gn int32
	var n4, n5, n6, cu, gp, dO, gq, dP, gr, gs, bo, bp, gt, gu, J, gv int32
	var gw, n7, dQ, ab, av, n8, n9, gx, gy, gz, gA, gB, R, y, gC, gD int32
	var gE, gF, ao, gG, cv, ap, oa, gH, ob, gI, oc, od, D, gJ, gK, oe int32
	var bq, of, og, dR, oh, oi, oj, ac, ok, ol, om, on, oo, dS, gL, gM int32
	var gN, op, br, gO, gP, oq, gQ, or, gR, os, ot, l, aD, gS, ou, dT int32
	var ov, bs, gT, gU, ow, ox, oy, gV, ad, oz, gW, oA, gX, oB, oC, ae int32
	var gY, gZ, oD, oE, dU, dV, g0, g1, g2, g3, g4, bt, aE, g5, oF, oG int32
	var S, g6, g7, g8, g9, ha, oH, oI, hb, cw, hc, oJ, hd, oK, oL, oM int32
	var he, cx, hf, hg, hh, hi, hj, hk, hl, hm, cy, aq, oN, hn, oO, ho int32
	var oP, oQ, E, hp, hq, oR, bu, oS, oT, dW, oU, oV, oW, af, oX, oY int32
	var oZ, o0, o1, dX, hr, hs, ht, o2, bv, hu, hv, hw, o3, dY, o4, bw int32
	var hx, hy, o5, o6, o7, hz, T, bx, o8, o9, dZ, d0, hA, hB, hC, hD int32
	var hE, aF, by, hF, pa, pb, aG, hG, hH, hI, hJ, hK, hL, hM, hN, pc int32
	var hO, hP, hQ, pd, pe, hR, cz, hS, pf, hT, pg, ph, pi, d1, cA, hU int32
	var hV, hW, cB, hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, cC int32
	var cD, h9, ia, ib, ic, id, ie, ig, ih, d2, aw, ax, ay, bz, bA, bB int32
	var bC, ii, ij, ik, il, im, in, io, ip, pj, iq, ir, pk, pl, pm, is int32
	var bD, it, iu, iv, iw, ix, iy, iz, ar, iA, bE, iB, bF, iC, U, j int32
	var iD, pn, d3, po, bG, iE, iF, pp, pq, pr, iG, n, ps, pt, pu, pv int32
	var iH, pw, iI, d4, iJ, d5, d6, iK, iL, d7, iM, px, bH, iN, d8, d9 int32
	var iO, py, iP, ea, aH, pz, pA, pB, cE, eb, iQ, ec, iR, pC, iS, ed int32
	var iT, pD, iU, bI, ee, pE, cF, iV, iW, pF, pG, cG, iX, iY, iZ, i0 int32
	var i1, i2, F, i3, ef, i4, i5, i6, i7, bJ, i8, bK, i9, i, N, ja int32
	var pH, eg, pI, bL, jb, jc, pJ, pK, pL, jd, ag, pM, je, pN, jf, pO int32
	var pP, o, jg, jh, pQ, pR, pS, pT, ji, pU, jj, eh, jk, ei, ej, jl int32
	var jm, ek, jn, pV, bM, jo, el, em, jp, pW, jq, en, aI, pX, pY, pZ int32
	var cH, eo, jr, ep, js, p0, jt, eq, ju, p1, jv, bN, er, p2, cI, jw int32
	var jx, p3, p4, cJ, jy, jz, jA, jB, jC, jD, bO, cK, jE, jF, jG, jH int32
	var jI, jJ, jK, jL, V, jM, cL, jN, jO, jP, jQ, jR, jS, bP, jT, p5 int32
	var es, p6, bQ, jU, jV, p7, p8, p9, jW, ah, qa, qb, et, eu, jX, jY int32
	var jZ, j0, j1, bR, aJ, j2, qc, qd, aK, j3, j4, j5, j6, O, j7, j8 int32
	var qe, qf, K, W, j9, ka, kb, ev, kc, kd, qg, qh, qi, cM, ke, kf int32
	var kg, kh, qj, qk, ql, ki, kj, kk, kl, km, kn, ko, qm, ew, qn, bS int32
	var kp, kq, qo, qp, qq, kr, ai, qr, ks, qs, kt, qt, qu, aj, ex, ku int32
	var kv, qv, qw, ey, ez, kw, kx, ky, kz, kA, bT, aL, kB, X, kC, kD int32
	var kE, kF, qx, qy, qz, qA, kG, kH, eA, kI, kJ, kK, kL, kM, qB, qC int32
	var aM, kN, kO, P, kP, kQ, kR, qD, qE, bU, cN, kS, kT, eB, kU, kV int32
	var qF, qG, qH, cO, kW, kX, kY, kZ, qI, qJ, qK, k0, k1, k2, k3, k4 int32
	var k5, eC, G, H, k6, qL, eD, qM, bV, k7, k8, qN, qO, qP, k9, ak int32
	var qQ, qR, eE, eF, la, lb, lc, ld, bW, le, aN, lf, qS, qT, I, lg int32
	var lh, li, lj, lk, ll, lm, qU, eG, qV, bX, ln, lo, qW, qX, qY, lp int32
	var al, qZ, q0, eH, eI, lq, lr, ls, lt, bY, aO, lu, lv, cP, lw, lx int32
	var ly, lz, lA, lB, q1, q2, lC, cQ, lD, q3, q4, q5, q6, lE, cR, lF int32
	var lG, q7, q8, cS, lH, lI, lJ, cT, cU, cV, cW, cX, cY, eJ, eK, eL int32
	var eM, eN, eO, eP, eQ, lK, cZ, lL, lM, lN, lO, lP, lQ, eR, eS, eT int32
	var eU, eV, eW, eX, eY, eZ, e0, am, q9, ra, e1, e2, lR, lS, lT, lU int32
	var bZ, lV, aP, lW, q, lX, lY, lZ, l1, l2, rb, rc, l3, l4, c0, l5 int32
	var rd, l6, e3, l7, l8, b0, re, rf, rg, rh, e4, l9, ma, mb, ri, rj int32
	var rk, c1, mc, e5, md, e6, me, mf, b1, b2, mg, mh, L, mi, mj, rl int32
	var e7, az, b3, mk, rm, rn, ml, mm, mn, mo, mp, Y, z, mq, mr, ms int32
	var mt, ro, rp, mu, c2, mv, rq, rr, rs, rt, mw, c3, mx, my, mz, mA int32
	var mB, mC, ru, mD, mE, rv, rw, rx, mF, e8, e9, mG, mH, mI, mJ, mK int32
	var mL, mM, mN, mO, mP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, mQ int32
	var mR, a0, a1, a2, a3, a4, a5, a6, a7, a8, b4, b5, b6, b7, b8, b9 int32
	var ca, cb, cc, mS, mT, a9, ba, bb, bc, bd, be, bf, bg, c4, c5, c6 int32
	var c7, c8, c9, da, db, dc, dd, de, mU, mV, cd, ce, cf, cg, ch, ci int32
	var cj, ck, cl, cm, df, dg, dh, di, dj, dk, dl, dm, dn, do, mW, mX int32
	var dp, dq, dr, aA, ds, dt, du, dv, dw, mY, mZ, r, s, p, t, u int32
	var v, w, x, m0, ry, fa, m1, m2, m3, fb, m4, m5, m6, m7, m8, fc int32
	var fd, fe, cn, co, cp, cq, m9, na, nb, nc, nd, ne, nf, ng, dx, dy int32
	var dz, nh, ni, dA, dB int32
	_, _, _, _, _, _, _, _, _, _ = n3, n6, pm, pG, p4, ql, qK, rh, rk, rx
	nj = m.G0
	b = nj - 144
	m.G0 = b
	ff = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ff {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ff + 1
cx:
	fg = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[48])))
	dC = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[49])))
	nl = *(*int32)(unsafe.Add(a, uint32(dC)+12))
	bh = m.Env.X_PyDict_GetItem_KnownHash(m, nk, dC, nl)
	a = m.M
	if bh == 0 {
		goto cy
	}
	fh = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fh {
		Z = bh
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = fh + 1
	Z = bh
aF:
	np = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	nq = m.G43
	if np == nq {
		goto cz
	}
	bi = Z
	aB = 0
	fo = b + 136
	fp = -2147483648
cA:
	fq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fq
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aB
	d = Fn7958(m, bi, fo, fp)
	a = m.M
	if aB == fq {
		goto J
	}
	fr = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fr {
		goto J
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fs
	if fs != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
J:
	ft = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ft {
		goto aG
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fu
	if fu != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
aG:
	if d == 0 {
		goto K
	}
	an = b + 136
	cr = 0
	c = l0
	f = cr
	g = cr
	h = cr
	e = cr
b:
	nr = m.G31
	if c == nr {
		goto aH
	}
	ns = m.G30
	if c == ns {
		goto aH
	}
	nt = m.G5
	if c != nt {
		goto cB
	}
aH:
	nu = m.G31
	fw = base.B2i32(c == nu)
cC:
	if fw == 0 {
		goto cD
	}
	fx = 0
	as = Fn8133(m, c, fx, fx)
	a = m.M
	if as != 0 {
		goto cE
	}
	r = b
	s = c
	p = d
	t = f
	u = g
	v = h
	w = e
	x = 1154
a:
	m0 = m.G1
	Fn7966(m, m0+73169, x, m0+1698)
	a = m.M
	ry = *(*int32)(unsafe.Add(a, uint32(p)))
	fa = ry
	m1 = r
	m2 = 0
	m3 = s
	fb = p
	m4 = t
	m5 = u
	m6 = v
	m7 = w
cF:
	if 1073741823 < fa {
		goto aI
	}
	m8 = fa + -1
	*(*int32)(unsafe.Add(a, uint32(fb))) = m8
	if m8 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, fb)
	a = m.M
aI:
	fc = m3
	fd = m1
	fe = m2
	cn = m4
	co = m5
	cp = m6
	cq = m7
cG:
	if cq == 0 {
		goto L
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < m9 {
		goto L
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = na
	if na != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
L:
	if cp == 0 {
		goto M
	}
	nb = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < nb {
		goto M
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = nc
	if nc != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
M:
	if co == 0 {
		goto N
	}
	nd = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < nd {
		goto N
	}
	ne = nd + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = ne
	if ne != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
N:
	if cn == 0 {
		goto O
	}
	nf = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < nf {
		goto O
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = ng
	if ng != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
O:
	if fc == 0 {
		dA = fd
		dB = fe
		goto P
	}
	dx = fc
	dy = fd
	dz = fe
cH:
	nh = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < nh {
		dA = dy
		dB = dz
		goto P
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = ni
	if ni != 0 {
		dA = dy
		dB = dz
		goto P
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
	dA = dy
	dB = dz
P:
	m.G0 = dA + 144
	return dB
r:
	if aA == 0 {
		goto Q
	}
	mY = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < mY {
		goto Q
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = mZ
	if mZ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
Q:
	r = dp
	s = dq
	p = dr
	t = ds
	u = dt
	v = dw
	w = du
	x = dv
	goto a
aJ:
	mW = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < mW {
		dp = df
		dq = dg
		dr = dh
		aA = di
		ds = dj
		dt = dk
		du = dl
		dv = dm
		dw = dn
		goto r
	}
	mX = mW + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = mX
	if mX != 0 {
		dp = df
		dq = dg
		dr = dh
		aA = di
		ds = dj
		dt = dk
		du = dl
		dv = dm
		dw = dn
		goto r
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
	dp = df
	dq = dg
	dr = dh
	aA = di
	ds = dj
	dt = dk
	du = dl
	dv = dm
	dw = dn
	goto r
s:
	if cm == 0 {
		dp = cd
		dq = ce
		dr = cf
		aA = cg
		ds = ch
		dt = ci
		du = cj
		dv = ck
		dw = cl
		goto r
	}
	df = cd
	dg = ce
	dh = cf
	di = cg
	dj = ch
	dk = ci
	dl = cj
	dm = ck
	dn = cl
	do = cm
	goto aJ
aK:
	mU = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < mU {
		cd = c4
		ce = c6
		cf = c7
		cg = c8
		ch = c9
		ci = da
		cj = db
		ck = dc
		cl = dd
		cm = de
		goto s
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = mV
	if mV != 0 {
		cd = c4
		ce = c6
		cf = c7
		cg = c8
		ch = c9
		ci = da
		cj = db
		ck = dc
		cl = dd
		cm = de
		goto s
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
	cd = c4
	ce = c6
	cf = c7
	cg = c8
	ch = c9
	ci = da
	cj = db
	ck = dc
	cl = dd
	cm = de
	goto s
g:
	if a9 == 0 {
		cd = b
		ce = ba
		cf = d
		cg = bb
		ch = f
		ci = bc
		cj = bd
		ck = be
		cl = bf
		cm = bg
		goto s
	}
	c4 = b
	c5 = a9
	c6 = ba
	c7 = d
	c8 = bb
	c9 = f
	da = bc
	db = bd
	dc = be
	dd = bf
	de = bg
	goto aK
R:
	mS = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < mS {
		a9 = b4
		ba = b5
		bb = b6
		bc = b8
		bd = b9
		be = ca
		bf = cb
		bg = cc
		goto g
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = mT
	if mT != 0 {
		a9 = b4
		ba = b5
		bb = b6
		bc = b8
		bd = b9
		be = ca
		bf = cb
		bg = cc
		goto g
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
	a9 = b4
	ba = b5
	bb = b6
	bc = b8
	bd = b9
	be = ca
	bf = cb
	bg = cc
	goto g
h:
	if a3 == 0 {
		a9 = a0
		ba = a1
		bb = a2
		bc = a4
		bd = a5
		be = a6
		bf = a7
		bg = a8
		goto g
	}
	b4 = a0
	b5 = a1
	b6 = a2
	b7 = a3
	b8 = a4
	b9 = a5
	ca = a6
	cb = a7
	cc = a8
	goto R
t:
	mQ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < mQ {
		a0 = aR
		a1 = aS
		a2 = aT
		a3 = aU
		a4 = aV
		a5 = aW
		a6 = aX
		a7 = aY
		a8 = aZ
		goto h
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = mR
	if mR != 0 {
		a0 = aR
		a1 = aS
		a2 = aT
		a3 = aU
		a4 = aV
		a5 = aW
		a6 = aX
		a7 = aY
		a8 = aZ
		goto h
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	a0 = aR
	a1 = aS
	a2 = aT
	a3 = aU
	a4 = aV
	a5 = aW
	a6 = aX
	a7 = aY
	a8 = aZ
	goto h
aL:
	mP = 0
	aQ = mJ
	aR = mP
	aS = c
	aT = mK
	aU = mL
	aV = mM
	aW = e
	aX = mN
	aY = mO
	aZ = mP
	goto t
aM:
	mI = 0
	mJ = mG
	mK = mI
	mL = mI
	mM = g
	mN = mH
	mO = h
	goto aL
aN:
	mG = as
	mH = 1154
	goto aM
S:
	c4 = b
	c5 = q
	c6 = c
	c7 = d
	c8 = e8
	c9 = f
	da = g
	db = e
	dc = e9
	dd = h
	de = 0
	goto aK
aO:
	mB = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < mB {
		goto aP
	}
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = mC
	if mC != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aP:
	ru = Fn8220(m)
	a = m.M
	if ru != 0 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = mA
	mD = m.G1
	if az != 0 {
		goto cJ
	}
	mE = 24710
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = mD + mE
	rv = m.G25
	rw = *(*int32)(unsafe.Add(a, uint32(rv)))
	rx = m.Env.PyErr_Format(m, rw, mD+49421, b+32)
	a = m.M
cI:
	mF = 0
	a0 = mF
	a1 = c
	a2 = 0
	a3 = az
	a4 = g
	a5 = e
	a6 = 1155
	a7 = h
	a8 = mF
	goto h
aQ:
	r = b
	s = Y
	p = d
	t = f
	u = g
	v = h
	w = z
	x = 1156
	goto a
K:
	mz = m.G1
	Fn7966(m, mz+73169, 1152, mz+1698)
	a = m.M
	dx = l0
	dy = b
	dz = 0
	goto cH
cy:
	fi = m.Env.PyErr_Occurred(m)
	a = m.M
	if fi == 0 {
		goto cL
	}
	nm = m.G11
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	no = m.Env.PyErr_GivenExceptionMatches(m, fi, nn)
	a = m.M
	if no == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cL:
	fj = Fn7969(m, dC)
	a = m.M
	if fj == 0 {
		goto K
	}
	Z = fj
	goto aF
cz:
	dD = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	dE = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	fk = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < fk {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(dE))) = fk + 1
cM:
	fl = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < fl {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = fl + 1
cN:
	fm = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fm {
		goto aR
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fn
	if fn != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aR:
	bi = dD
	aB = dE
	fo = b + 132
	fp = 1
	goto cA
cB:
	fv = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= fv {
		fw = fv
		goto cC
	}
	r = b
	s = c
	p = d
	t = f
	u = g
	v = h
	w = e
	x = 1153
	goto a
T:
	q9 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	ra = m.G43
	if q9 == ra {
		goto cO
	}
	bZ = am
	lV = -2147483647
	aP = 0
	lW = an
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aP
	q = Fn7958(m, bZ, lW, lV)
	a = m.M
	if aP == 0 {
		goto U
	}
	lX = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < lX {
		goto U
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = lY
	if lY != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
U:
	lZ = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < lZ {
		goto aS
	}
	l1 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = l1
	if l1 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
aS:
	if q != 0 {
		goto cQ
	}
	r = b
	s = c
	p = d
	t = f
	u = g
	v = h
	w = e
	x = 1155
	goto a
aT:
	fW = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fW {
		goto aU
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fX
	if fX != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aU:
	if fV != 0 {
		goto cR
	}
	bP = 1
u:
	jT = m.G1
	p5 = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[48])))
	es = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[50])))
	p6 = *(*int32)(unsafe.Add(a, uint32(es)+12))
	bQ = m.Env.X_PyDict_GetItem_KnownHash(m, p5, es, p6)
	a = m.M
	if bQ == 0 {
		goto cS
	}
	jU = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < jU {
		ah = bQ
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = jU + 1
	ah = bQ
aV:
	qa = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	qb = m.G43
	if qa == qb {
		goto cT
	}
	j1 = -2147483646
	bR = ah
	aJ = 0
	j2 = an
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aJ
	qc = m.G1
	qd = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = qd
	aK = Fn7958(m, bR, j2, j1)
	a = m.M
	if aJ == 0 {
		goto V
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < j3 {
		goto V
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = j4
	if j4 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
V:
	j5 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < j5 {
		goto aW
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = j6
	if j6 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
aW:
	if aK == 0 {
		goto i
	}
	O = m.Env.PyObject_GetIter(m, aK)
	a = m.M
	if O != 0 {
		goto cV
	}
	mG = aK
	mH = 1181
	goto aM
cD:
	fT = *(*int32)(unsafe.Add(a, uint32(d)))
	if fT <= 1073741823 {
		goto cW
	}
	fc = c
	fd = b
	fe = d
	cn = f
	co = g
	cp = h
	cq = e
	goto cG
cE:
	fy = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[48])))
	dF = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[52])))
	nw = *(*int32)(unsafe.Add(a, uint32(dF)+12))
	bj = m.Env.X_PyDict_GetItem_KnownHash(m, nv, dF, nw)
	a = m.M
	if bj == 0 {
		goto cX
	}
	fz = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fz {
		at = bj
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = fz + 1
	at = bj
aX:
	fC = 0
	fD = m.Env.PySequence_Contains(m, at, as)
	a = m.M
	if fC <= fD {
		goto cY
	}
	fE = 0
	aQ = as
	aR = at
	aS = c
	aT = fC
	aU = fE
	aV = g
	aW = e
	aX = 1154
	aY = h
	aZ = fE
	goto t
cX:
	fA = m.Env.PyErr_Occurred(m)
	a = m.M
	if fA == 0 {
		goto cZ
	}
	nx = m.G11
	ny = *(*int32)(unsafe.Add(a, uint32(nx)))
	nz = m.Env.PyErr_GivenExceptionMatches(m, fA, ny)
	a = m.M
	if nz == 0 {
		goto aN
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cZ:
	fB = Fn7969(m, dF)
	a = m.M
	if fB == 0 {
		goto aN
	}
	at = fB
	goto aX
cY:
	fF = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fF {
		goto aY
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fG
	if fG != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aY:
	fH = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fH {
		goto aZ
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fI
	if fI != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aZ:
	if fD != 1 {
		goto c0
	}
	fJ = m.G1
	nA = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[48])))
	dG = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[53])))
	nB = *(*int32)(unsafe.Add(a, uint32(dG)+12))
	bk = m.Env.X_PyDict_GetItem_KnownHash(m, nA, dG, nB)
	a = m.M
	if bk == 0 {
		goto c1
	}
	fK = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fK {
		am = bk
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = fK + 1
	am = bk
	goto T
c0:
	fN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fN {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fN + 1
c2:
	fO = m.G1
	nF = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = nF
	nG = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c
	Q = m.Env.PyObject_VectorcallMethod(m, nG, b+132, int32(-2147483646), int32(0))
	a = m.M
	fP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fP {
		goto a0
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fQ
	if fQ != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a0:
	if Q != 0 {
		goto c3
	}
	r = b
	s = c
	p = d
	t = f
	u = g
	v = h
	w = e
	x = 1159
	goto a
c1:
	fL = m.Env.PyErr_Occurred(m)
	a = m.M
	if fL == 0 {
		goto a1
	}
	nC = m.G11
	nD = *(*int32)(unsafe.Add(a, uint32(nC)))
	nE = m.Env.PyErr_GivenExceptionMatches(m, fL, nD)
	a = m.M
	if nE != 0 {
		goto c4
	}
	r = b
	s = c
	p = d
	t = f
	u = g
	v = h
	w = e
	x = 1155
	goto a
a1:
	fM = Fn7969(m, dG)
	a = m.M
	if fM != 0 {
		am = fM
		goto T
	}
	r = b
	s = c
	p = d
	t = f
	u = g
	v = h
	w = e
	x = 1155
	goto a
c4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a1
c3:
	nH = m.G31
	if Q == nH {
		goto a2
	}
	nI = m.G30
	if Q == nI {
		goto a2
	}
	nJ = m.G5
	if Q != nJ {
		goto c5
	}
a2:
	nK = m.G31
	fV = base.B2i32(Q == nK)
	goto aT
c5:
	fR = 0
	fS = m.Env.PyObject_IsTrue(m, Q)
	a = m.M
	if fR <= fS {
		fV = fS
		goto aT
	}
	a9 = Q
	ba = c
	bb = 0
	bc = g
	bd = e
	be = 1159
	bf = h
	bg = fR
	goto g
cW:
	fU = fT + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = fU
	fa = fU
	m1 = b
	m2 = d
	m3 = c
	fb = d
	m4 = f
	m5 = g
	m6 = h
	m7 = e
	goto cF
a3:
	if eR == 0 {
		a0 = eS
		a1 = eT
		a2 = eU
		a3 = eV
		a4 = eW
		a5 = eX
		a6 = eY
		a7 = eZ
		a8 = e0
		goto h
	}
	aQ = eR
	aR = eS
	aS = eT
	aT = eU
	aU = eV
	aV = eW
	aW = eX
	aX = eY
	aY = eZ
	aZ = e0
	goto t
W:
	lK = *(*int32)(unsafe.Add(a, uint32(A)+92))
	cZ = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(lK))) = cs
	if cZ == 0 {
		goto X
	}
	lL = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < lL {
		goto X
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = lM
	if lM != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
X:
	if B == 0 {
		goto Y
	}
	lN = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < lN {
		goto Y
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = lO
	if lO != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
Y:
	if C == 0 {
		goto Z
	}
	lP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < lP {
		goto Z
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = lQ
	if lQ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
Z:
	eR = eP
	eS = eJ
	eT = eK
	eU = eL
	eV = eM
	eW = g
	eX = eQ
	eY = eN
	eZ = h
	e0 = eO
	goto a3
v:
	eJ = cT
	eK = c
	eL = cU
	eM = cV
	eN = cW
	eO = cX
	eP = cY
	eQ = e
	goto W
a4:
	lJ = 0
	cT = lJ
	cU = ar
	cV = U
	cW = 1162
	cX = lJ
	cY = j
	goto v
cR:
	A = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	nL = *(*int32)(unsafe.Add(a, uint32(A)+92))
	dH = nL
c6:
	au = *(*int32)(unsafe.Add(a, uint32(dH)))
	if au == 0 {
		goto c7
	}
	nM = m.G5
	if au != nM {
		goto c8
	}
c7:
	fY = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	if fY != 0 {
		dH = fY
		goto c6
	}
	dI = 0
	cs = dI
	B = dI
	C = dI
c9:
	f1 = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[48])))
	dK = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[56])))
	nP = *(*int32)(unsafe.Add(a, uint32(dK)+12))
	bl = m.Env.X_PyDict_GetItem_KnownHash(m, nO, dK, nP)
	a = m.M
	if bl == 0 {
		goto da
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < f2 {
		aa = bl
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = f2 + 1
	aa = bl
a5:
	nT = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	nU = m.G43
	if nT == nU {
		goto db
	}
	aC = 0
	bm = aa
	f9 = -2147483646
	ga = an
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aC
	nV = m.G1
	nW = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = nW
	k = Fn7958(m, bm, ga, f9)
	a = m.M
	if aC == 0 {
		goto aa
	}
	gb = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gb {
		goto aa
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = gc
	if gc != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aa:
	gd = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gd {
		goto a6
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = ge
	if ge != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
a6:
	if k == 0 {
		goto c
	}
	gf = *(*int32)(unsafe.Add(a, uint32(k)+4))
	nX = m.G21
	if gf == nX {
		goto dd
	}
	nY = m.G20
	if gf != nY {
		goto de
	}
	gg = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if gg != 2 {
		bn = gg
		goto a7
	}
	gh = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(gh)))
	gi = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < gi {
		gj = gh
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = gi + 1
	nZ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	gj = nZ
df:
	dN = *(*int32)(unsafe.Add(a, uint32(gj)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(dN)))
	if gk <= 1073741823 {
		dP = dN
		gr = gk
		gs = ct
		goto a8
	}
	bo = dN
	bp = ct
a9:
	gt = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gt {
		R = bo
		y = bp
		goto w
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gu
	if gu == 0 {
		gz = bo
		gA = k
		gB = bp
		goto ba
	}
	R = bo
	y = bp
w:
	if e == 0 {
		goto ab
	}
	gC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gC {
		goto ab
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gD
	if gD != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ab:
	gE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gE {
		goto bb
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gF
	if gF != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bb:
	ao = 0
	gG = m.Env.PyObject_Size(m, d)
	a = m.M
	if gG != -1 {
		goto dg
	}
	aw = 0
	ax = ao
	ay = 1170
e:
	bz = aw
	bA = ax
	bB = ay
	bC = 0
x:
	ii = bz
	ij = bA
	ik = bB
	il = 0
	im = bC
dh:
	eJ = 0
	eK = R
	eL = ii
	eM = ij
	eN = ik
	eO = il
	eP = im
	eQ = y
	goto W
c8:
	fZ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fZ {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = fZ + 1
di:
	dJ = *(*int32)(unsafe.Add(a, uint32(au)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < f0 {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = f0 + 1
dj:
	nN = m.Env.PyException_GetTraceback(m, au)
	a = m.M
	cs = au
	B = dJ
	C = nN
	goto c9
c:
	ar = *(*int32)(unsafe.Add(a, uint32(A)+88))
	*(*int32)(unsafe.Add(a, uint32(A)+88)) = 0
	if ar != 0 {
		goto dk
	}
	iA = 0
	U = iA
	j = iA
ac:
	iD = m.G1
	pn = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[48])))
	d3 = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[58])))
	po = *(*int32)(unsafe.Add(a, uint32(d3)+12))
	bG = m.Env.X_PyDict_GetItem_KnownHash(m, pn, d3, po)
	a = m.M
	if bG == 0 {
		goto dl
	}
	iE = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < iE {
		n = bG
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = iE + 1
	n = bG
bc:
	if j == n {
		cF = 1
		goto ad
	}
	ps = *(*int32)(unsafe.Add(a, uint32(j)+4))
	pt = *(*int32)(unsafe.Add(a, uint32(ps)+84))
	if -1 < pt {
		goto ae
	}
	pu = int32(*(*uint8)(unsafe.Add(a, uint32(j)+87)))
	if pu&64 == 0 {
		goto ae
	}
	pv = *(*int32)(unsafe.Add(a, uint32(n)+4))
	iH = *(*int32)(unsafe.Add(a, uint32(pv)+84))
	if -1 < iH {
		goto bd
	}
	pw = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if pw&64 == 0 {
		goto bd
	}
	iI = 1
	if j == n {
		bH = iI
		goto j
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(j)+172))
	if d4 == 0 {
		goto dm
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(d4)+8))
	if 1 <= iJ {
		goto dn
	}
	iN = 0
do:
	cF = iN
ad:
	iV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < iV {
		goto be
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = iW
	if iW != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
be:
	if ar == 0 {
		goto bf
	}
	pF = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	if pF == U {
		goto bf
	}
	pG = m.Env.PyException_SetTraceback(m, ar, U)
	a = m.M
bf:
	cG = *(*int32)(unsafe.Add(a, uint32(A)+88))
	*(*int32)(unsafe.Add(a, uint32(A)+88)) = ar
	if cG == 0 {
		goto af
	}
	iX = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < iX {
		goto af
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = iY
	if iY != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
af:
	if j == 0 {
		goto ag
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < iZ {
		goto ag
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = i0
	if i0 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ag:
	if U == 0 {
		goto ah
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < i1 {
		goto ah
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = i2
	if i2 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ah:
	F = *(*int32)(unsafe.Add(a, uint32(A)+88))
	i3 = 0
	*(*int32)(unsafe.Add(a, uint32(A)+88)) = i3
	if cF == i3 {
		goto dp
	}
	ef = 0
	if F == ef {
		V = ef
		goto f
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < i4 {
		V = ef
		goto f
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = i5
	i6 = 0
	if i5 != 0 {
		V = i6
		goto f
	}
	jK = F
	jL = i6
dq:
	m.Env.X_Py_Dealloc(m, jK)
	a = m.M
	V = jL
f:
	jM = *(*int32)(unsafe.Add(a, uint32(A)+92))
	cL = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jM))) = cs
	if cL == 0 {
		goto ai
	}
	jN = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < jN {
		goto ai
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = jO
	if jO != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
ai:
	if B == 0 {
		goto aj
	}
	jP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < jP {
		goto aj
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = jQ
	if jQ != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aj:
	if C == 0 {
		bP = V
		goto u
	}
	jR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < jR {
		bP = V
		goto u
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = jS
	if jS != 0 {
		bP = V
		goto u
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	bP = V
	goto u
da:
	f3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f3 == 0 {
		goto dr
	}
	nQ = m.G11
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	nS = m.Env.PyErr_GivenExceptionMatches(m, f3, nR)
	a = m.M
	if nS == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dr:
	f4 = Fn7969(m, dK)
	a = m.M
	if f4 == 0 {
		goto c
	}
	aa = f4
	goto a5
db:
	dL = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	dM = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	f5 = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < f5 {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = f5 + 1
ds:
	f6 = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < f6 {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(dL))) = f6 + 1
dt:
	f7 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < f7 {
		goto bg
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = f8
	if f8 != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bg:
	aC = dM
	bm = dL
	f9 = 3
	ga = b + 132
	goto dc
bh:
	m.Env.X_Py_Dealloc(m, iz)
	a = m.M
	goto c
y:
	ix = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ix {
		goto c
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = iy
	if iy != 0 {
		goto c
	}
	iz = k
	goto bh
bi:
	it = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < it {
		goto bj
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = iu
	if iu != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bj:
	if bD == 0 {
		goto c
	}
	iv = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < iv {
		goto c
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = iw
	if iw != 0 {
		goto c
	}
	iz = bD
	goto bh
bk:
	io = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < io {
		goto bl
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ip
	if ip != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bl:
	pj = Fn8220(m)
	a = m.M
	if pj != 0 {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = in
	iq = m.G1
	if ab != 0 {
		goto dv
	}
	ir = 24710
dw:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = iq + ir
	pk = m.G25
	pl = *(*int32)(unsafe.Add(a, uint32(pk)))
	pm = m.Env.PyErr_Format(m, pl, iq+49421, b+112)
	a = m.M
du:
	is = 0
	if ab == is {
		goto c
	}
	bD = is
	goto bi
ak:
	aw = 0
	ax = ao
	ay = d2
	goto e
bm:
	eJ = ic
	eK = R
	eL = id
	eM = ie
	eN = ig
	eO = 0
	eP = ih
	eQ = y
	goto W
bn:
	ib = 0
	ic = h9
	id = ib
	ie = ao
	ig = ia
	ih = ib
	goto bm
z:
	bz = 0
	bA = ao
	bB = cC
	bC = cD
	goto x
bo:
	bz = h6
	bA = 0
	bB = h7
	bC = h8
	goto x
bp:
	aw = 0
	ax = ao
	ay = 1177
	goto e
bq:
	aw = h5
	ax = 0
	ay = 1179
	goto e
dx:
	h3 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < h3 {
		goto br
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = h4
	if h4 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
br:
	bD = J
	goto bi
ba:
	m.Env.X_Py_Dealloc(m, gA)
	a = m.M
	R = gz
	y = gB
	goto w
de:
	J = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if J == 0 {
		goto y
	}
	gv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gv {
		goto bs
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gw
	if gw != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bs:
	n7 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(n7)+112))
	ab = m.T0[dQ].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	if ab != 0 {
		goto dy
	}
	in = 0
	goto bk
a8:
	*(*int32)(unsafe.Add(a, uint32(dP))) = gr + 1
	bo = dP
	bp = gs
	goto a9
dz:
	cu = *(*int32)(unsafe.Add(a, uint32(k)+16))
	gp = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < gp {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = gp + 1
dA:
	dO = *(*int32)(unsafe.Add(a, uint32(k)+20))
	gq = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741824 <= gq {
		bo = dO
		bp = cu
		goto a9
	}
	dP = dO
	gr = gq
	gs = cu
	goto a8
a7:
	if bn < 3 {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	n0 = m.G1
	n1 = m.G25
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)))
	n3 = m.Env.PyErr_Format(m, n2, n0+98363, b+80)
	a = m.M
	goto y
dd:
	gl = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if gl == 2 {
		goto dz
	}
	bn = gl
	goto a7
dB:
	if bn < 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bn
	gm = m.G1
	if bn == 1 {
		goto dC
	}
	gn = 24710
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gm + gn
	n4 = m.G25
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	n6 = m.Env.PyErr_Format(m, n5, gm+49421, b+96)
	a = m.M
	goto y
dC:
	gn = 98896
	goto dD
dy:
	av = m.T0[dQ].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	if av == 0 {
		in = 1
		goto bk
	}
	n8 = m.T0[dQ].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	n9 = Fn8223(m, n8, 2)
	a = m.M
	if n9 < 0 {
		goto dx
	}
	gx = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gx {
		R = av
		y = ab
		goto w
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gy
	if gy != 0 {
		R = av
		y = ab
		goto w
	}
	gz = av
	gA = J
	gB = ab
	goto ba
dg:
	if gG < 1 {
		goto bt
	}
	cv = 1171
	ap = Fn8133(m, d, -1, 1)
	a = m.M
	if ap == 0 {
		d2 = cv
		goto ak
	}
	oa = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[59])))
	ob = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(ob)+72))
	if gI == 0 {
		goto dE
	}
	oc = m.T0[gI].(func(*base.Module, int32, int32) int32)(m, ap, gH)
	a = m.M
	D = oc
dF:
	if D == 0 {
		h9 = ap
		ia = cv
		goto bn
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gJ {
		goto bu
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gK
	if gK != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bu:
	oe = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[60])))
	of = m.G5
	if bq != of {
		goto dG
	}
	og = m.G5
	if D != og {
		goto A
	}
	br = 0
B:
	gO = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gO {
		goto bv
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gP
	if gP != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bv:
	if br == 0 {
		goto bt
	}
	oq = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[61])))
	or = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(or)+72))
	if gR == 0 {
		goto dH
	}
	os = m.T0[gR].(func(*base.Module, int32, int32) int32)(m, d, gQ)
	a = m.M
	l = os
dI:
	aD = 1172
	if l == 0 {
		d2 = aD
		goto ak
	}
	gS = m.G1
	ou = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[48])))
	dT = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[62])))
	ov = *(*int32)(unsafe.Add(a, uint32(dT)+12))
	bs = m.Env.X_PyDict_GetItem_KnownHash(m, ou, dT, ov)
	a = m.M
	if bs == 0 {
		goto dJ
	}
	gT = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gT {
		ad = bs
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = gT + 1
	ad = bs
bw:
	oz = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[63])))
	oA = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	gX = *(*int32)(unsafe.Add(a, uint32(oA)+72))
	if gX == 0 {
		goto dK
	}
	oB = m.T0[gX].(func(*base.Module, int32, int32) int32)(m, ad, gW)
	a = m.M
	ae = oB
dL:
	if ae != 0 {
		goto dM
	}
	ii = 0
	ij = ao
	ik = aD
	il = ad
	im = l
	goto dh
d:
	pd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	pe = m.G20
	if pd != pe {
		goto dN
	}
	hR = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cz = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if hR <= cz {
		goto bx
	}
	if cz <= hR>>1 {
		goto bx
	}
	hS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hS {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = hS + 1
dO:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cz + 1
	pf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(pf+cz<<2))) = y
C:
	hW = *(*int32)(unsafe.Add(a, uint32(A)+92))
	cB = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = cs
	if cB == 0 {
		goto al
	}
	hX = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < hX {
		goto al
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = hY
	if hY != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
al:
	if B == 0 {
		goto am
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hZ {
		goto am
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = h0
	if h0 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
am:
	if C == 0 {
		c = R
		e = y
		goto b
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < h1 {
		c = R
		e = y
		goto b
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = h2
	if h2 != 0 {
		c = R
		e = y
		goto b
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	c = R
	e = y
	goto b
by:
	m.Env.X_Py_Dealloc(m, hQ)
	a = m.M
	goto d
bt:
	hm = m.Env.PyObject_Size(m, d)
	a = m.M
	if hm != -1 {
		goto dP
	}
	aw = 0
	ax = ao
	ay = 1175
	goto e
dE:
	od = m.Env.PyObject_GetAttr(m, ap, gH)
	a = m.M
	D = od
	goto dF
dQ:
	op = m.Env.PyUnicode_Equal(m, D, bq)
	a = m.M
	br = base.B2i32(op == 0)
	goto B
A:
	ac = m.Env.PyObject_RichCompare(m, D, bq, int32(3))
	a = m.M
	if ac == 0 {
		cC = cv
		cD = D
		goto z
	}
	ok = m.G31
	if ac == ok {
		goto bz
	}
	ol = m.G30
	if ac == ol {
		goto bz
	}
	om = m.G5
	if ac != om {
		goto dR
	}
bz:
	on = m.G31
	dS = base.B2i32(ac == on)
dS:
	gL = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gL {
		goto bA
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gM
	if gM != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bA:
	gN = 0
	if gN <= dS {
		br = dS
		goto B
	}
	h6 = gN
	h7 = cv
	h8 = D
	goto bo
dG:
	dR = *(*int32)(unsafe.Add(a, uint32(D)+4))
	oh = m.G35
	if dR == oh {
		goto A
	}
	oi = m.G36
	if dR != oi {
		goto dT
	}
	if D != bq {
		goto A
	}
	br = 0
	goto B
dT:
	oj = m.G17
	if dR != oj {
		goto A
	}
	if D != bq {
		goto dQ
	}
	br = 0
	goto B
dR:
	oo = m.Env.PyObject_IsTrue(m, ac)
	a = m.M
	dS = oo
	goto dS
dH:
	ot = m.Env.PyObject_GetAttr(m, d, gQ)
	a = m.M
	l = ot
	goto dI
dJ:
	gU = m.Env.PyErr_Occurred(m)
	a = m.M
	if gU == 0 {
		goto dU
	}
	ow = m.G11
	ox = *(*int32)(unsafe.Add(a, uint32(ow)))
	oy = m.Env.PyErr_GivenExceptionMatches(m, gU, ox)
	a = m.M
	if oy == 0 {
		cC = aD
		cD = l
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dU:
	gV = Fn7969(m, dT)
	a = m.M
	if gV == 0 {
		cC = aD
		cD = l
		goto z
	}
	ad = gV
	goto bw
dK:
	oC = m.Env.PyObject_GetAttr(m, ad, gW)
	a = m.M
	ae = oC
	goto dL
dM:
	gY = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gY {
		goto bB
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gZ
	if gZ != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bB:
	oD = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	oE = m.G43
	if oD == oE {
		goto dV
	}
	g4 = -2147483647
	bt = ae
	aE = 0
	g5 = an
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aE
	oF = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = oG
	S = Fn7958(m, bt, g5, g4)
	a = m.M
	if aE == 0 {
		goto an
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < g6 {
		goto an
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = g7
	if g7 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
an:
	g8 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < g8 {
		goto bC
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = g9
	if g9 != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
bC:
	if S != 0 {
		goto dX
	}
	ha = 0
	bz = ha
	bA = ha
	bB = aD
	bC = l
	goto x
dV:
	dU = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	dV = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	g0 = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < g0 {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(dV))) = g0 + 1
dY:
	g1 = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < g1 {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = g1 + 1
dZ:
	g2 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < g2 {
		goto bD
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = g3
	if g3 != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bD:
	g4 = 2
	bt = dU
	aE = dV
	g5 = b + 132
	goto dW
dX:
	oH = *(*int32)(unsafe.Add(a, uint32(l)+4))
	oI = m.G20
	if oH != oI {
		goto d0
	}
	hb = *(*int32)(unsafe.Add(a, uint32(l)+16))
	cw = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if hb <= cw {
		goto bE
	}
	if cw <= hb>>1 {
		goto bE
	}
	hc = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hc {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = hc + 1
d1:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = cw + 1
	oJ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(oJ+cw<<2))) = S
D:
	hi = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < hi {
		goto bF
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hj
	if hj != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bF:
	hk = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hk {
		goto d
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = hl
	if hl == 0 {
		hQ = S
		goto by
	}
	goto d
d2:
	hg = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < hg {
		goto D
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = hh
	if hh != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
	goto D
bG:
	ic = S
	id = hf
	ie = 0
	ig = aD
	ih = l
	goto bm
d0:
	oL = m.G1
	oM = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l
	he = 0
	cx = m.Env.PyObject_VectorcallMethod(m, oM, b+132, int32(-2147483646), he)
	a = m.M
	if cx != 0 {
		goto d2
	}
	hf = he
	goto bG
bE:
	hd = 0
	oK = m.Env.PyList_Append(m, l, S)
	a = m.M
	if oK < hd {
		hf = hd
		goto bG
	}
	goto D
dP:
	if hm < 2 {
		goto d
	}
	cy = 1176
	aq = Fn8133(m, d, -2, 1)
	a = m.M
	if aq == 0 {
		d2 = cy
		goto ak
	}
	oN = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[59])))
	oO = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	ho = *(*int32)(unsafe.Add(a, uint32(oO)+72))
	if ho == 0 {
		goto d3
	}
	oP = m.T0[ho].(func(*base.Module, int32, int32) int32)(m, aq, hn)
	a = m.M
	E = oP
d4:
	if E == 0 {
		h9 = aq
		ia = cy
		goto bn
	}
	hp = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hp {
		goto bH
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hq
	if hq != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bH:
	oR = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[66])))
	oS = m.G5
	if bu != oS {
		goto d5
	}
	oT = m.G5
	if E != oT {
		goto E
	}
	bv = 1
F:
	hu = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hu {
		goto bI
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = hv
	if hv != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bI:
	if bv == 0 {
		goto d
	}
	hw = m.G1
	o3 = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[48])))
	dY = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[67])))
	o4 = *(*int32)(unsafe.Add(a, uint32(dY)+12))
	bw = m.Env.X_PyDict_GetItem_KnownHash(m, o3, dY, o4)
	a = m.M
	if bw == 0 {
		goto d6
	}
	hx = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < hx {
		T = bw
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = hx + 1
	T = bw
bJ:
	bx = Fn8133(m, d, -1, 1)
	a = m.M
	if bx != 0 {
		goto d7
	}
	aw = T
	ax = ao
	ay = 1178
	goto e
d3:
	oQ = m.Env.PyObject_GetAttr(m, aq, hn)
	a = m.M
	E = oQ
	goto d4
d8:
	o2 = m.Env.PyUnicode_Equal(m, E, bu)
	a = m.M
	bv = base.B2i32(o2 != 0)
	goto F
E:
	af = m.Env.PyObject_RichCompare(m, E, bu, int32(2))
	a = m.M
	if af == 0 {
		cC = cy
		cD = E
		goto z
	}
	oX = m.G31
	if af == oX {
		goto bK
	}
	oY = m.G30
	if af == oY {
		goto bK
	}
	oZ = m.G5
	if af != oZ {
		goto d9
	}
bK:
	o0 = m.G31
	dX = base.B2i32(af == o0)
ea:
	hr = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hr {
		goto bL
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = hs
	if hs != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bL:
	ht = 0
	if dX < ht {
		h6 = ht
		h7 = cy
		h8 = E
		goto bo
	}
	bv = dX
	goto F
d5:
	dW = *(*int32)(unsafe.Add(a, uint32(E)+4))
	oU = m.G35
	if dW == oU {
		goto E
	}
	oV = m.G36
	if dW != oV {
		goto eb
	}
	if E != bu {
		goto E
	}
	bv = 1
	goto F
eb:
	oW = m.G17
	if dW != oW {
		goto E
	}
	if E != bu {
		goto d8
	}
	bv = 1
	goto F
d9:
	o1 = m.Env.PyObject_IsTrue(m, af)
	a = m.M
	dX = o1
	goto ea
d6:
	hy = m.Env.PyErr_Occurred(m)
	a = m.M
	if hy == 0 {
		goto ec
	}
	o5 = m.G11
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)))
	o7 = m.Env.PyErr_GivenExceptionMatches(m, hy, o6)
	a = m.M
	if o7 == 0 {
		goto bp
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ec:
	hz = Fn7969(m, dY)
	a = m.M
	if hz == 0 {
		goto bp
	}
	T = hz
	goto bJ
d7:
	o8 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	o9 = m.G43
	if o8 == o9 {
		goto ed
	}
	hE = -2147483646
	aF = 0
	by = T
	hF = an
ee:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aF
	pa = m.G1
	pb = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = pb
	aG = Fn7958(m, by, hF, hE)
	a = m.M
	if aF == 0 {
		goto ao
	}
	hG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < hG {
		goto ao
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = hH
	if hH != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
ao:
	hI = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hI {
		goto bM
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = hJ
	if hJ != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
bM:
	hK = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < hK {
		goto bN
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = hL
	if hL != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
bN:
	hM = 1177
	hN = 0
	if aG != 0 {
		goto ef
	}
	aw = hN
	ax = 0
	ay = hM
	goto e
ed:
	dZ = *(*int32)(unsafe.Add(a, uint32(T)+8))
	d0 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	hA = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < hA {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(d0))) = hA + 1
eg:
	hB = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < hB {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(dZ))) = hB + 1
eh:
	hC = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < hC {
		goto bO
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = hD
	if hD != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bO:
	hE = 3
	aF = d0
	by = dZ
	hF = b + 132
	goto ee
ef:
	pc = Fn8201(m, d, -1, aG, 1)
	a = m.M
	if !(0 <= pc) {
		bz = hN
		bA = 0
		bB = hM
		bC = aG
		goto x
	}
	hO = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < hO {
		goto d
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = hP
	if hP != 0 {
		goto d
	}
	hQ = aG
	goto by
dN:
	ph = m.G1
	pi = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d
	d1 = 0
	cA = m.Env.PyObject_VectorcallMethod(m, pi, b+132, int32(-2147483646), d1)
	a = m.M
	if cA == d1 {
		h5 = d1
		goto bq
	}
	hU = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < hU {
		goto C
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = hV
	if hV != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
	goto C
bx:
	hT = 0
	pg = m.Env.PyList_Append(m, d, y)
	a = m.M
	if hT <= pg {
		goto C
	}
	h5 = hT
	goto bq
dv:
	ir = 98896
	goto dw
dk:
	bE = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	iB = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < iB {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = iB + 1
ei:
	bF = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	if bF == 0 {
		U = 0
		j = bE
		goto ac
	}
	iC = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < iC {
		U = bF
		j = bE
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = iC + 1
	U = bF
	j = bE
	goto ac
dl:
	iF = m.Env.PyErr_Occurred(m)
	a = m.M
	if iF == 0 {
		goto ej
	}
	pp = m.G11
	pq = *(*int32)(unsafe.Add(a, uint32(pp)))
	pr = m.Env.PyErr_GivenExceptionMatches(m, iF, pq)
	a = m.M
	if pr == 0 {
		goto a4
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ej:
	iG = Fn7969(m, d3)
	a = m.M
	if iG == 0 {
		goto a4
	}
	n = iG
	goto bc
ae:
	pE = m.Env.PyErr_GivenExceptionMatches(m, j, n)
	a = m.M
	cF = pE
	goto ad
bd:
	if iH&67108864 == 0 {
		goto ae
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if 1 <= d8 {
		goto ek
	}
	ee = 0
bP:
	cF = ee
	goto ad
j:
	iN = bH
	goto do
dm:
	d7 = j
el:
	if d7 == 0 {
		goto em
	}
	iM = *(*int32)(unsafe.Add(a, uint32(d7)+128))
	if iM != n {
		d7 = iM
		goto el
	}
	bH = iI
	goto j
dn:
	d5 = d4 + 16
	d6 = iJ + -1
en:
	iK = *(*int32)(unsafe.Add(a, uint32(d5)))
	iL = base.B2i32(iK == n)
	if iK == n {
		bH = iL
		goto j
	}
	if d6 != 0 {
		d5 = d5 + 4
		d6 = d6 + -1
		goto en
	}
	bH = iL
	goto j
em:
	px = m.G14
	bH = base.B2i32(n == px)
	goto j
ek:
	d9 = n + 16
	iO = d8
eo:
	py = *(*int32)(unsafe.Add(a, uint32(d9)))
	if j == py {
		goto ep
	}
	iP = iO + -1
	if iP != 0 {
		d9 = d9 + 4
		iO = iP
		goto eo
	}
	ea = 0
eq:
	aH = *(*int32)(unsafe.Add(a, uint32(n+16+ea<<2)))
	pz = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	pA = *(*int32)(unsafe.Add(a, uint32(pz)+84))
	if -1 < pA {
		goto k
	}
	pB = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+87)))
	if pB&64 == 0 {
		goto k
	}
	cE = 1
	if j == aH {
		bI = cE
		goto l
	}
	eb = *(*int32)(unsafe.Add(a, uint32(j)+172))
	if eb == 0 {
		goto er
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(eb)+8))
	if iQ < 1 {
		goto k
	}
	ec = eb + 16
	iR = iQ
es:
	pC = *(*int32)(unsafe.Add(a, uint32(ec)))
	if pC == aH {
		bI = cE
		goto l
	}
	iS = iR + -1
	if iS == 0 {
		goto k
	}
	ec = ec + 4
	iR = iS
	goto es
ep:
	ee = 1
	goto bP
l:
	ee = bI
	goto bP
et:
	bI = 0
	goto l
k:
	iU = ea + 1
	if iU != d8 {
		ea = iU
		goto eq
	}
	goto et
er:
	ed = j
eu:
	if ed == 0 {
		goto ev
	}
	iT = *(*int32)(unsafe.Add(a, uint32(ed)+128))
	if iT != aH {
		ed = iT
		goto eu
	}
	bI = cE
	goto l
ev:
	pD = m.G14
	if aH == pD {
		bI = cE
		goto l
	}
	goto k
dp:
	if F != 0 {
		goto ew
	}
	i7 = 0
	i = i7
	N = i7
ap:
	ja = m.G1
	pH = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[48])))
	eg = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[62])))
	pI = *(*int32)(unsafe.Add(a, uint32(eg)+12))
	bL = m.Env.X_PyDict_GetItem_KnownHash(m, pH, eg, pI)
	a = m.M
	if bL == 0 {
		goto ex
	}
	jb = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < jb {
		ag = bL
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = jb + 1
	ag = bL
bQ:
	pM = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[68])))
	pN = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	jf = *(*int32)(unsafe.Add(a, uint32(pN)+72))
	if jf == 0 {
		goto ey
	}
	pO = m.T0[jf].(func(*base.Module, int32, int32) int32)(m, ag, je)
	a = m.M
	o = pO
ez:
	if o != 0 {
		goto eA
	}
	cT = ag
	cU = F
	cV = i
	cW = 1164
	cX = 0
	cY = N
	goto v
ew:
	bJ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	i8 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < i8 {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = i8 + 1
eB:
	bK = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if bK == 0 {
		i = bJ
		N = 0
		goto ap
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < i9 {
		i = bJ
		N = bK
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = i9 + 1
	i = bJ
	N = bK
	goto ap
bR:
	jJ = 0
	cT = jJ
	cU = F
	cV = i
	cW = 1164
	cX = jJ
	cY = N
	goto v
ex:
	jc = m.Env.PyErr_Occurred(m)
	a = m.M
	if jc == 0 {
		goto eC
	}
	pJ = m.G11
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)))
	pL = m.Env.PyErr_GivenExceptionMatches(m, jc, pK)
	a = m.M
	if pL == 0 {
		goto bR
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eC:
	jd = Fn7969(m, eg)
	a = m.M
	if jd == 0 {
		goto bR
	}
	ag = jd
	goto bQ
ey:
	pP = m.Env.PyObject_GetAttr(m, ag, je)
	a = m.M
	o = pP
	goto ez
eA:
	jg = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < jg {
		goto bS
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = jh
	if jh != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bS:
	if i == o {
		cI = 1
		goto aq
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)+84))
	if -1 < pR {
		goto ar
	}
	pS = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if pS&64 == 0 {
		goto ar
	}
	pT = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ji = *(*int32)(unsafe.Add(a, uint32(pT)+84))
	if -1 < ji {
		goto bT
	}
	pU = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if pU&64 == 0 {
		goto bT
	}
	jj = 1
	if i == o {
		bM = jj
		goto m
	}
	eh = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if eh == 0 {
		goto eD
	}
	jk = *(*int32)(unsafe.Add(a, uint32(eh)+8))
	if 1 <= jk {
		goto eE
	}
	jo = 0
eF:
	cI = jo
aq:
	jw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < jw {
		goto bU
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = jx
	if jx != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bU:
	if F == 0 {
		goto bV
	}
	p3 = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if p3 == N {
		goto bV
	}
	p4 = m.Env.PyException_SetTraceback(m, F, N)
	a = m.M
bV:
	cJ = *(*int32)(unsafe.Add(a, uint32(A)+88))
	*(*int32)(unsafe.Add(a, uint32(A)+88)) = F
	if cJ == 0 {
		goto as
	}
	jy = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < jy {
		goto as
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = jz
	if jz != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
as:
	if i == 0 {
		goto at
	}
	jA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < jA {
		goto at
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = jB
	if jB != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
at:
	if N == 0 {
		goto au
	}
	jC = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < jC {
		goto au
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = jD
	if jD != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
au:
	if cI != 0 {
		goto eG
	}
	bO = 0
	cT = bO
	cU = bO
	cV = bO
	cW = 1161
	cX = bO
	cY = bO
	goto v
ar:
	p2 = m.Env.PyErr_GivenExceptionMatches(m, i, o)
	a = m.M
	cI = p2
	goto aq
bT:
	if ji&67108864 == 0 {
		goto ar
	}
	el = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if 1 <= el {
		goto eH
	}
	er = 0
bW:
	cI = er
	goto aq
m:
	jo = bM
	goto eF
eD:
	ek = i
eI:
	if ek == 0 {
		goto eJ
	}
	jn = *(*int32)(unsafe.Add(a, uint32(ek)+128))
	if jn != o {
		ek = jn
		goto eI
	}
	bM = jj
	goto m
eE:
	ei = eh + 16
	ej = jk + -1
eK:
	jl = *(*int32)(unsafe.Add(a, uint32(ei)))
	jm = base.B2i32(jl == o)
	if jl == o {
		bM = jm
		goto m
	}
	if ej != 0 {
		ei = ei + 4
		ej = ej + -1
		goto eK
	}
	bM = jm
	goto m
eJ:
	pV = m.G14
	bM = base.B2i32(o == pV)
	goto m
eH:
	em = o + 16
	jp = el
eL:
	pW = *(*int32)(unsafe.Add(a, uint32(em)))
	if i == pW {
		goto eM
	}
	jq = jp + -1
	if jq != 0 {
		em = em + 4
		jp = jq
		goto eL
	}
	en = 0
eN:
	aI = *(*int32)(unsafe.Add(a, uint32(o+16+en<<2)))
	pX = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	pY = *(*int32)(unsafe.Add(a, uint32(pX)+84))
	if -1 < pY {
		goto n
	}
	pZ = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+87)))
	if pZ&64 == 0 {
		goto n
	}
	cH = 1
	if i == aI {
		bN = cH
		goto o
	}
	eo = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if eo == 0 {
		goto eO
	}
	jr = *(*int32)(unsafe.Add(a, uint32(eo)+8))
	if jr < 1 {
		goto n
	}
	ep = eo + 16
	js = jr
eP:
	p0 = *(*int32)(unsafe.Add(a, uint32(ep)))
	if p0 == aI {
		bN = cH
		goto o
	}
	jt = js + -1
	if jt == 0 {
		goto n
	}
	ep = ep + 4
	js = jt
	goto eP
eM:
	er = 1
	goto bW
o:
	er = bN
	goto bW
eQ:
	bN = 0
	goto o
n:
	jv = en + 1
	if jv != el {
		en = jv
		goto eN
	}
	goto eQ
eO:
	eq = i
eR:
	if eq == 0 {
		goto eS
	}
	ju = *(*int32)(unsafe.Add(a, uint32(eq)+128))
	if ju != aI {
		eq = ju
		goto eR
	}
	bN = cH
	goto o
eS:
	p1 = m.G14
	if aI == p1 {
		bN = cH
		goto o
	}
	goto n
eG:
	cK = *(*int32)(unsafe.Add(a, uint32(A)+88))
	jE = 0
	*(*int32)(unsafe.Add(a, uint32(A)+88)) = jE
	jF = 1
	if cK == jE {
		V = jF
		goto f
	}
	jG = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < jG {
		V = jF
		goto f
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = jH
	jI = 1
	if jH == 0 {
		jK = cK
		jL = jI
		goto dq
	}
	V = jI
	goto f
eT:
	ki = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ki {
		goto bX
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = kj
	if kj != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bX:
	if h == 0 {
		goto av
	}
	kk = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < kk {
		goto av
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = kl
	if kl != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
av:
	if g == 0 {
		goto aw
	}
	km = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < km {
		goto aw
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = kn
	if kn != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aw:
	if bP == 0 {
		goto bY
	}
	ko = m.G1
	qm = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[48])))
	ew = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[69])))
	qn = *(*int32)(unsafe.Add(a, uint32(ew)+12))
	bS = m.Env.X_PyDict_GetItem_KnownHash(m, qm, ew, qn)
	a = m.M
	if bS == 0 {
		goto eU
	}
	kp = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < kp {
		ai = bS
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = kp + 1
	ai = bS
bZ:
	qr = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[70])))
	qs = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	kt = *(*int32)(unsafe.Add(a, uint32(qs)+72))
	if kt == 0 {
		goto eV
	}
	qt = m.T0[kt].(func(*base.Module, int32, int32) int32)(m, ai, ks)
	a = m.M
	aj = qt
eW:
	if aj != 0 {
		goto eX
	}
	ex = 0
	b4 = ex
	b5 = c
	b6 = ex
	b7 = ai
	b8 = W
	b9 = e
	ca = 1188
	cb = K
	cc = ex
	goto R
i:
	r = b
	s = c
	p = d
	t = f
	u = g
	v = h
	w = e
	x = 1181
	goto a
cS:
	jV = m.Env.PyErr_Occurred(m)
	a = m.M
	if jV == 0 {
		goto eY
	}
	p7 = m.G11
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)))
	p9 = m.Env.PyErr_GivenExceptionMatches(m, jV, p8)
	a = m.M
	if p9 == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eY:
	jW = Fn7969(m, es)
	a = m.M
	if jW == 0 {
		goto i
	}
	ah = jW
	goto aV
cT:
	et = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	eu = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	jX = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < jX {
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(eu))) = jX + 1
eZ:
	jY = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < jY {
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(et))) = jY + 1
e0:
	jZ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < jZ {
		goto b0
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = j0
	if j0 != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
b0:
	j1 = 3
	bR = et
	aJ = eu
	j2 = b + 132
	goto cU
cV:
	j7 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < j7 {
		goto b1
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = j8
	if j8 != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
b1:
	qe = *(*int32)(unsafe.Add(a, uint32(O)+4))
	qf = *(*int32)(unsafe.Add(a, uint32(qe)+112))
	K = m.T0[qf].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	if K == 0 {
		goto e1
	}
	W = m.Env.PySequence_List(m, O)
	a = m.M
	if W != 0 {
		goto eT
	}
	j9 = 0
	b4 = j9
	b5 = c
	b6 = O
	b7 = K
	b8 = g
	b9 = e
	ca = 1181
	cb = h
	cc = j9
	goto R
e1:
	ka = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ka {
		goto b2
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = kb
	if kb != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
b2:
	ev = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	kc = *(*int32)(unsafe.Add(a, uint32(ev)+88))
	if kc == 0 {
		goto p
	}
	kd = *(*int32)(unsafe.Add(a, uint32(kc)+4))
	if kd == 0 {
		goto p
	}
	qg = m.G22
	qh = *(*int32)(unsafe.Add(a, uint32(qg)))
	qi = Fn7990(m, kd, qh)
	a = m.M
	if qi == 0 {
		goto i
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ev)+88))
	ke = 0
	*(*int32)(unsafe.Add(a, uint32(ev)+88)) = ke
	if cM == ke {
		goto p
	}
	kf = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < kf {
		goto p
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = kg
	if kg != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	kh = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kh + 24710
	qj = m.G25
	qk = *(*int32)(unsafe.Add(a, uint32(qj)))
	ql = m.Env.PyErr_Format(m, qk, kh+49421, b+48)
	a = m.M
	goto i
G:
	k6 = m.G1
	qL = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[48])))
	eD = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[71])))
	qM = *(*int32)(unsafe.Add(a, uint32(eD)+12))
	bV = m.Env.X_PyDict_GetItem_KnownHash(m, qL, eD, qM)
	a = m.M
	if bV == 0 {
		goto e2
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < k7 {
		ak = bV
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = k7 + 1
	ak = bV
b3:
	qQ = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	qR = m.G43
	if qQ == qR {
		goto e3
	}
	bW = ak
	le = -2147483646
	aN = 0
	lf = an
e4:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aN
	qS = m.G1
	qT = *(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = qT
	I = Fn7958(m, bW, lf, le)
	a = m.M
	if aN == 0 {
		goto ax
	}
	lg = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < lg {
		goto ax
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = lh
	if lh != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
ax:
	li = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < li {
		goto b4
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = lj
	if lj != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
b4:
	if I != 0 {
		goto e5
	}
	r = b
	s = c
	p = d
	t = f
	u = G
	v = H
	w = e
	x = 1190
	goto a
bY:
	G = W
	H = K
	goto G
ay:
	r = b
	s = c
	p = d
	t = f
	u = W
	v = K
	w = e
	x = eC
	goto a
az:
	eC = 1188
	goto ay
eU:
	kq = m.Env.PyErr_Occurred(m)
	a = m.M
	if kq == 0 {
		goto e6
	}
	qo = m.G11
	qp = *(*int32)(unsafe.Add(a, uint32(qo)))
	qq = m.Env.PyErr_GivenExceptionMatches(m, kq, qp)
	a = m.M
	if qq == 0 {
		goto az
	}
	m.Env.PyErr_Clear(m)
	a = m.M
e6:
	kr = Fn7969(m, ew)
	a = m.M
	if kr == 0 {
		goto az
	}
	ai = kr
	goto bZ
eV:
	qu = m.Env.PyObject_GetAttr(m, ai, ks)
	a = m.M
	aj = qu
	goto eW
eX:
	ku = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ku {
		goto b5
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = kv
	if kv != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
b5:
	qv = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	qw = m.G43
	if qv == qw {
		goto e7
	}
	kA = -2147483647
	bT = aj
	aL = 0
	kB = an
e8:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aL
	X = Fn7958(m, bT, kB, kA)
	a = m.M
	if aL == 0 {
		goto aA
	}
	kC = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < kC {
		goto aA
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = kD
	if kD != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aA:
	kE = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < kE {
		goto b6
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = kF
	if kF != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
b6:
	if X == 0 {
		goto az
	}
	qx = m.G31
	if X == qx {
		goto b7
	}
	qy = m.G30
	if X == qy {
		goto b7
	}
	qz = m.G5
	if X != qz {
		goto e9
	}
b7:
	qA = m.G31
	kI = base.B2i32(X == qA)
fa:
	kJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < kJ {
		goto b8
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = kK
	if kK != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
b8:
	if kI == 0 {
		goto bY
	}
	kL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < kL {
		goto fb
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = kL + 1
fb:
	kM = m.G1
	qB = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = qB
	qC = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c
	aM = m.Env.PyObject_VectorcallMethod(m, qC, b+132, int32(-2147483646), int32(0))
	a = m.M
	kN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < kN {
		goto b9
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = kO
	if kO != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b9:
	if aM == 0 {
		goto ca
	}
	P = m.Env.PyObject_GetIter(m, aM)
	a = m.M
	if P != 0 {
		goto fc
	}
	kP = 0
	mJ = aM
	mK = kP
	mL = kP
	mM = W
	mN = 1189
	mO = K
	goto aL
e7:
	ey = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	ez = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	kw = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < kw {
		goto fd
	}
	*(*int32)(unsafe.Add(a, uint32(ez))) = kw + 1
fd:
	kx = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < kx {
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(ey))) = kx + 1
fe:
	ky = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ky {
		goto cb
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = kz
	if kz != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
cb:
	kA = 2
	bT = ey
	aL = ez
	kB = b + 132
	goto e8
e9:
	kG = 0
	kH = m.Env.PyObject_IsTrue(m, X)
	a = m.M
	if kG <= kH {
		kI = kH
		goto fa
	}
	eA = 0
	eR = X
	eS = eA
	eT = c
	eU = kG
	eV = eA
	eW = W
	eX = e
	eY = 1188
	eZ = K
	e0 = eA
	goto a3
ca:
	eC = 1189
	goto ay
fc:
	kQ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < kQ {
		goto cc
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = kR
	if kR != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
cc:
	qD = *(*int32)(unsafe.Add(a, uint32(P)+4))
	qE = *(*int32)(unsafe.Add(a, uint32(qD)+112))
	bU = m.T0[qE].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	if bU == 0 {
		goto ff
	}
	cN = m.Env.PySequence_List(m, P)
	a = m.M
	if cN == 0 {
		df = b
		dg = c
		dh = d
		di = bU
		dj = f
		dk = W
		dl = e
		dm = 1189
		dn = K
		do = P
		goto aJ
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < k0 {
		goto cd
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = k1
	if k1 != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
cd:
	k2 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < k2 {
		goto ce
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = k3
	if k3 != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ce:
	k4 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < k4 {
		G = cN
		H = bU
		goto G
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = k5
	if k5 != 0 {
		G = cN
		H = bU
		goto G
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	G = cN
	H = bU
	goto G
ff:
	kS = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < kS {
		goto cf
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = kT
	if kT != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
cf:
	eB = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	kU = *(*int32)(unsafe.Add(a, uint32(eB)+88))
	if kU == 0 {
		goto q
	}
	kV = *(*int32)(unsafe.Add(a, uint32(kU)+4))
	if kV == 0 {
		goto q
	}
	qF = m.G22
	qG = *(*int32)(unsafe.Add(a, uint32(qF)))
	qH = Fn7990(m, kV, qG)
	a = m.M
	if qH == 0 {
		goto ca
	}
	cO = *(*int32)(unsafe.Add(a, uint32(eB)+88))
	kW = 0
	*(*int32)(unsafe.Add(a, uint32(eB)+88)) = kW
	if cO == kW {
		goto q
	}
	kX = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < kX {
		goto q
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = kY
	if kY != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	kZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kZ + 24710
	qI = m.G25
	qJ = *(*int32)(unsafe.Add(a, uint32(qI)))
	qK = m.Env.PyErr_Format(m, qJ, kZ+49421, b+64)
	a = m.M
	eC = 1189
	goto ay
e2:
	k8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k8 == 0 {
		goto cg
	}
	qN = m.G11
	qO = *(*int32)(unsafe.Add(a, uint32(qN)))
	qP = m.Env.PyErr_GivenExceptionMatches(m, k8, qO)
	a = m.M
	if qP != 0 {
		goto fg
	}
	r = b
	s = c
	p = d
	t = f
	u = G
	v = H
	w = e
	x = 1190
	goto a
cg:
	k9 = Fn7969(m, eD)
	a = m.M
	if k9 != 0 {
		ak = k9
		goto b3
	}
	r = b
	s = c
	p = d
	t = f
	u = G
	v = H
	w = e
	x = 1190
	goto a
fg:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cg
e3:
	eE = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	eF = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	la = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < la {
		goto fh
	}
	*(*int32)(unsafe.Add(a, uint32(eF))) = la + 1
fh:
	lb = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < lb {
		goto fi
	}
	*(*int32)(unsafe.Add(a, uint32(eE))) = lb + 1
fi:
	lc = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < lc {
		goto ch
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ld
	if ld != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ch:
	bW = eE
	le = 3
	aN = eF
	lf = b + 132
	goto e4
e5:
	if f == 0 {
		goto aB
	}
	lk = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < lk {
		goto aB
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ll
	if ll != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aB:
	lm = m.G1
	qU = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[48])))
	eG = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[73])))
	qV = *(*int32)(unsafe.Add(a, uint32(eG)+12))
	bX = m.Env.X_PyDict_GetItem_KnownHash(m, qU, eG, qV)
	a = m.M
	if bX == 0 {
		goto fj
	}
	ln = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ln {
		al = bX
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = ln + 1
	al = bX
ci:
	qZ = *(*int32)(unsafe.Add(a, uint32(al)+4))
	q0 = m.G43
	if qZ == q0 {
		goto fk
	}
	bY = al
	aO = 0
	lu = -2147483647
	lv = an
fl:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aO
	cP = Fn7958(m, bY, lv, lu)
	a = m.M
	if aO == 0 {
		goto aC
	}
	lw = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < lw {
		goto aC
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = lx
	if lx != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aC:
	ly = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < ly {
		goto cj
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = lz
	if lz != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
cj:
	if cP == 0 {
		goto aD
	}
	lA = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < lA {
		goto ck
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = lB
	if lB != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
ck:
	q1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	q2 = m.G20
	if q1 != q2 {
		goto fm
	}
	lC = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if lC <= cQ {
		goto cl
	}
	if cQ <= lC>>1 {
		goto cl
	}
	lD = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < lD {
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = lD + 1
fn:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cQ + 1
	q3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(q3+cQ<<2))) = I
H:
	q7 = m.G1
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)+uint32(_consts[74])))
	cS = m.Env.PyUnicode_Join(m, q8, G)
	a = m.M
	if cS != 0 {
		goto fo
	}
	r = b
	s = c
	p = d
	t = I
	u = G
	v = H
	w = e
	x = 1193
	goto a
aD:
	r = b
	s = c
	p = d
	t = I
	u = G
	v = H
	w = e
	x = 1191
	goto a
fj:
	lo = m.Env.PyErr_Occurred(m)
	a = m.M
	if lo == 0 {
		goto fp
	}
	qW = m.G11
	qX = *(*int32)(unsafe.Add(a, uint32(qW)))
	qY = m.Env.PyErr_GivenExceptionMatches(m, lo, qX)
	a = m.M
	if qY == 0 {
		goto aD
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fp:
	lp = Fn7969(m, eG)
	a = m.M
	if lp == 0 {
		goto aD
	}
	al = lp
	goto ci
fk:
	eH = *(*int32)(unsafe.Add(a, uint32(al)+8))
	eI = *(*int32)(unsafe.Add(a, uint32(al)+12))
	lq = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < lq {
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(eI))) = lq + 1
fq:
	lr = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < lr {
		goto fr
	}
	*(*int32)(unsafe.Add(a, uint32(eH))) = lr + 1
fr:
	ls = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ls {
		goto cm
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = lt
	if lt != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
cm:
	bY = eH
	aO = eI
	lu = 2
	lv = b + 132
	goto fl
cn:
	r = b
	s = c
	p = d
	t = I
	u = G
	v = H
	w = e
	x = 1192
	goto a
fm:
	q5 = m.G1
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d
	lE = 0
	cR = m.Env.PyObject_VectorcallMethod(m, q6, b+132, int32(-2147483646), lE)
	a = m.M
	if cR == lE {
		goto cn
	}
	lF = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < lF {
		goto H
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = lG
	if lG != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
	goto H
cl:
	q4 = m.Env.PyList_Append(m, d, I)
	a = m.M
	if 0 <= q4 {
		goto H
	}
	goto cn
fo:
	lH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < lH {
		c = cS
		f = I
		g = G
		h = H
		goto b
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = lI
	if lI != 0 {
		c = cS
		f = I
		g = G
		h = H
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	c = cS
	f = I
	g = G
	h = H
	goto b
cO:
	e1 = *(*int32)(unsafe.Add(a, uint32(am)+8))
	e2 = *(*int32)(unsafe.Add(a, uint32(am)+12))
	lR = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < lR {
		goto fs
	}
	*(*int32)(unsafe.Add(a, uint32(e2))) = lR + 1
fs:
	lS = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < lS {
		goto ft
	}
	*(*int32)(unsafe.Add(a, uint32(e1))) = lS + 1
ft:
	lT = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < lT {
		goto co
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = lU
	if lU != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
co:
	bZ = e1
	lV = 2
	aP = e2
	lW = b + 132
	goto cP
cQ:
	l2 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	rb = m.G21
	if l2 == rb {
		goto fu
	}
	rc = m.G20
	if l2 != rc {
		goto fv
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if l3 != 2 {
		b0 = l3
		goto cp
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(l4)))
	l5 = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < l5 {
		l6 = l4
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = l5 + 1
	rd = *(*int32)(unsafe.Add(a, uint32(q)+12))
	l6 = rd
fw:
	e3 = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	l7 = *(*int32)(unsafe.Add(a, uint32(e3)))
	if l7 <= 1073741823 {
		e6 = e3
		me = l7
		mf = c0
		goto cq
	}
	b1 = e3
	b2 = c0
cr:
	mg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < mg {
		Y = b1
		z = b2
		goto I
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = mh
	if mh == 0 {
		mn = b1
		mo = q
		mp = b2
		goto cs
	}
	Y = b1
	z = b2
I:
	if e == 0 {
		goto aE
	}
	mq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < mq {
		goto aE
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = mr
	if mr != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aE:
	ms = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ms {
		goto ct
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = mt
	if mt != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ct:
	ro = *(*int32)(unsafe.Add(a, uint32(d)+4))
	rp = m.G20
	if ro != rp {
		goto fx
	}
	mu = *(*int32)(unsafe.Add(a, uint32(d)+16))
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if mu <= c2 {
		goto cu
	}
	if c2 <= mu>>1 {
		goto cu
	}
	mv = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < mv {
		goto fy
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = mv + 1
fy:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c2 + 1
	rq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(rq+c2<<2))) = z
	c = Y
	e = z
	goto b
cs:
	m.Env.X_Py_Dealloc(m, mo)
	a = m.M
	Y = mn
	z = mp
	goto I
fz:
	mi = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < mi {
		goto cv
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = mj
	if mj != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
cv:
	rl = *(*int32)(unsafe.Add(a, uint32(L)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(rl)+112))
	az = m.T0[e7].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	if az != 0 {
		goto fA
	}
	mA = 0
	goto aO
cw:
	e8 = 0
	e9 = 1155
	goto S
fv:
	L = m.Env.PyObject_GetIter(m, q)
	a = m.M
	if L != 0 {
		goto fz
	}
	goto cw
cq:
	*(*int32)(unsafe.Add(a, uint32(e6))) = me + 1
	b1 = e6
	b2 = mf
	goto cr
fB:
	c1 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	mc = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < mc {
		goto fC
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = mc + 1
fC:
	e5 = *(*int32)(unsafe.Add(a, uint32(q)+20))
	md = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741824 <= md {
		b1 = e5
		b2 = c1
		goto cr
	}
	e6 = e5
	me = md
	mf = c1
	goto cq
cp:
	if b0 < 3 {
		goto fD
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	re = m.G1
	rf = m.G25
	rg = *(*int32)(unsafe.Add(a, uint32(rf)))
	rh = m.Env.PyErr_Format(m, rg, re+98363, b)
	a = m.M
	goto cw
fu:
	l8 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if l8 == 2 {
		goto fB
	}
	b0 = l8
	goto cp
fD:
	e4 = 0
	l9 = 1155
	if b0 < e4 {
		e8 = e4
		e9 = l9
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b0
	ma = m.G1
	if b0 == 1 {
		goto fE
	}
	mb = 24710
fF:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ma + mb
	ri = m.G25
	rj = *(*int32)(unsafe.Add(a, uint32(ri)))
	rk = m.Env.PyErr_Format(m, rj, ma+49421, b+16)
	a = m.M
	e8 = e4
	e9 = l9
	goto S
fE:
	mb = 98896
	goto fF
fA:
	b3 = m.T0[e7].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	if b3 == 0 {
		mA = 1
		goto aO
	}
	mk = 0
	rm = m.T0[e7].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	rn = Fn8223(m, rm, 2)
	a = m.M
	if !(mk <= rn) {
		aQ = b3
		aR = 0
		aS = c
		aT = mk
		aU = az
		aV = g
		aW = e
		aX = 1155
		aY = h
		aZ = L
		goto t
	}
	ml = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ml {
		Y = b3
		z = az
		goto I
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = mm
	if mm != 0 {
		Y = b3
		z = az
		goto I
	}
	mn = b3
	mo = L
	mp = az
	goto cs
fx:
	rs = m.G1
	rt = *(*int32)(unsafe.Add(a, uint32(rs)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d
	mw = 0
	c3 = m.Env.PyObject_VectorcallMethod(m, rt, b+132, int32(-2147483646), mw)
	a = m.M
	if c3 == mw {
		goto aQ
	}
	mx = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < mx {
		c = Y
		e = z
		goto b
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = my
	if my != 0 {
		c = Y
		e = z
		goto b
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
	c = Y
	e = z
	goto b
cu:
	rr = m.Env.PyList_Append(m, d, z)
	a = m.M
	if 0 <= rr {
		c = Y
		e = z
		goto b
	}
	goto aQ
cJ:
	mE = 98896
	goto cK
}
func Fn8299(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c5, iR, b, iS, b0, b1, c6, b2, iT, iU, S, a8, iV, iW, iX, a9 int32
	var c7, k, ba, c8, c9, da, iY, b3, iZ, az, db, bb, i0, i1, i2, dc int32
	var dd, de, i3, i4, i5, df, b4, dg, E, i6, i7, bc, bd, dh, di, dj int32
	var dk, dl, aj, aA, dm, dn, c, do, dp, dq, dr, ds, b5, be, b6, F int32
	var i8, b7, T, i9, dt, b8, du, b9, dv, ja, U, l, o, dw, dx, jb int32
	var ca, jc, aB, dy, dz, jd, je, jf, dA, cb, dB, G, jg, jh, bf, bg int32
	var dC, dD, dE, dF, ak, aC, dG, dH, h, dI, dJ, bh, dK, dL, dM, ji int32
	var jj, dN, dO, bi, dP, jk, dQ, bj, dR, dS, aD, jl, jm, jn, jo, cc int32
	var dT, dU, jp, jq, jr, aE, dV, aF, dW, aG, aH, dX, p, dY, dZ, cd int32
	var js, ce, H, aI, d0, d1, d2, jt, d3, d4, ju, jv, jw, jx, jy, d5 int32
	var d6, d7, d8, d9, ea, eb, ec, ed, I, J, aJ, ee, ef, eg, eh, ei int32
	var ej, ek, el, em, en, n, bk, eo, ep, eq, er, bl, es, et, bm, eu int32
	var ev, K, cf, ew, al, ex, am, ey, w, d, ez, jz, cg, jA, aK, eA int32
	var eB, jB, jC, jD, eC, ch, V, jE, eD, jF, eE, jG, jH, e, eF, eG int32
	var jI, jJ, jK, jL, eH, jM, eI, ci, eJ, cj, ck, eK, eL, cl, eM, jN int32
	var aL, eN, cm, cn, eO, jO, eP, co, an, jP, jQ, jR, bn, cp, eQ, cq int32
	var eR, jS, eS, cr, eT, jT, eU, aM, cs, jU, bo, eV, eW, eX, jV, jW int32
	var bp, eY, eZ, e0, e1, e2, e3, bq, e4, W, jX, ct, X, jY, e5, cu int32
	var e6, cv, e7, jZ, ao, x, y, e8, e9, j0, cw, j1, aN, fa, fb, j2 int32
	var j3, j4, cx, cy, cz, L, j5, j6, br, bs, fc, fd, fe, ff, ap, aO int32
	var fg, fh, i, fi, fj, bt, fk, fl, fm, j7, j8, fn, fo, bu, fp, j9 int32
	var fq, bv, fr, fs, aP, ka, kb, kc, kd, cA, ft, fu, ke, kf, kg, cB int32
	var aQ, fv, aR, fw, cC, cD, fx, fy, fz, q, fA, fB, cE, kh, cF, N int32
	var aS, fC, fD, fE, fF, ki, fG, fH, kj, kk, kl, km, kn, fI, fJ, Y int32
	var Z, fK, fL, fM, fN, fO, fP, fQ, fR, fS, bw, fT, fU, fV, bx, fW int32
	var fX, fY, by, fZ, f0, f1, bz, f2, f3, f4, f5, f6, f7, f8, r, s int32
	var bA, f9, ga, gb, gc, gd, ge, bB, gf, gg, O, cG, gh, aq, gi, ar int32
	var gj, z, f, gk, ko, cH, kp, aT, gl, gm, kq, kr, ks, gn, A, kt int32
	var gp, ku, gq, kv, kw, g, gr, gs, gt, kx, ky, kz, kA, gu, kB, gv int32
	var cI, gw, cJ, cK, gx, gy, cL, gz, kC, aU, gA, cM, cN, gB, kD, gC int32
	var cO, as, kE, kF, kG, bC, cP, gD, cQ, gE, kH, gF, cR, gG, kI, gH int32
	var aV, cS, kJ, bD, gI, gJ, kK, kL, bE, gK, gL, gM, gN, gO, gP, aa int32
	var bF, kM, cT, kN, aW, gQ, gR, kO, kP, kQ, gS, B, kR, gT, kS, gU int32
	var kT, kU, t, gV, gW, kV, at, gX, kW, kX, cU, P, gY, gZ, g0, g1 int32
	var kY, kZ, g2, k0, k1, k2, k3, k4, k5, cV, cW, g3, g4, g5, g6, aX int32
	var au, g7, g8, aY, g9, ha, hb, hc, hd, he, aZ, hf, hg, hh, av, cX int32
	var cY, hi, hj, hk, ab, ac, ad, ae, hl, bG, hm, hn, ho, hp, hq, hr int32
	var hs, ht, hu, hv, a0, a1, a2, a3, hw, bH, hx, hy, hz, hA, hB, hC int32
	var hD, hE, hF, j, u, k6, hG, k7, hH, k8, k9, C, hI, bI, hJ, la int32
	var hK, hL, a4, lb, lc, hM, hN, hO, hP, af, hQ, ld, a5, le, lf, lg int32
	var lh, li, D, hR, hS, hT, hU, lj, lk, cZ, ll, lm, ln, a6, hV, hW int32
	var hX, hY, hZ, lo, lp, c0, v, h0, h1, h2, lq, lr, ls, lt, h3, h4 int32
	var h5, h6, h7, h8, h9, ia, ib, lu, ic, lv, lw, id, ie, lx, ly, ig int32
	var bJ, ih, lz, ii, lA, lB, lC, c1, bK, ij, ik, bL, il, im, lD, c2 int32
	var in, Q, R, io, bM, bN, bO, aw, c3, ax, ay, bP, ip, iq, bQ, ir int32
	var is, bR, it, iu, bS, iv, iw, bT, ix, iy, bU, iz, iA, iB, iC, iD int32
	var iE, iF, iG, iH, c4, bV, bW, bX, bY, iI, iJ, ag, ah, ai, iK, iL int32
	var iM, iN, bZ, iO, iP, a7 int32
	var lE, iQ int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = iX, i2, jo, jr, jw, jW, kd, kg, kl, kL, k3, lb, lp
	c5 = 0
	iR = m.G0
	b = iR - 208
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c5
	iS = m.G1
	lE = *(*int64)(unsafe.Add(a, uint32(iS)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = lE
	if l3 == c5 {
		goto ax
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b0 < 0 {
		goto d
	}
	if b0 == 0 {
		goto ax
	}
	switch l2 {
	case 0:
		goto ay
	case 1:
		goto bs
	default:
	}
bt:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	bb = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bb + 3511
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bb + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bb + 98896
	i0 = m.G10
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	i2 = m.Env.PyErr_Format(m, i1, bb+98279, b+112)
	a = m.M
d:
	dg = m.G1
	Fn7966(m, dg+3484, 1842, dg+1698)
	a = m.M
	a7 = 0
m:
	m.G0 = b + 208
	return a7
n:
	if ah == 0 {
		goto r
	}
	iK = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < iK {
		goto r
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = iL
	if iL != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
r:
	if ai == 0 {
		goto s
	}
	iM = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < iM {
		goto s
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = iN
	if iN != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
s:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bZ == 0 {
		a7 = ag
		goto m
	}
	iO = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < iO {
		a7 = ag
		goto m
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = iP
	if iP != 0 {
		a7 = ag
		goto m
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
	a7 = ag
	goto m
az:
	iI = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < iI {
		ag = bW
		ah = bX
		ai = bY
		goto n
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = iJ
	if iJ != 0 {
		ag = bW
		ah = bX
		ai = bY
		goto n
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	ag = bW
	ah = bX
	ai = bY
	goto n
t:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if bP == 0 {
		goto u
	}
	ip = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < ip {
		goto u
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = iq
	if iq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
u:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if bQ == 0 {
		goto v
	}
	ir = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < ir {
		goto v
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = is
	if is != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
v:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if bR == 0 {
		goto w
	}
	it = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < it {
		goto w
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = iu
	if iu != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
w:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bS == 0 {
		goto x
	}
	iv = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < iv {
		goto x
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = iw
	if iw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
x:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bT == 0 {
		goto y
	}
	ix = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < ix {
		goto y
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = iy
	if iy != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
y:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if bU == 0 {
		goto z
	}
	iz = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < iz {
		goto z
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = iA
	if iA != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
z:
	if ay == 0 {
		goto A
	}
	iB = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < iB {
		goto A
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = iC
	if iC != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
A:
	if ax == 0 {
		goto B
	}
	iD = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < iD {
		goto B
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = iE
	if iE != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
B:
	if aw == 0 {
		goto C
	}
	iF = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < iF {
		goto C
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = iG
	if iG != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
C:
	iH = m.G1
	Fn7966(m, iH+3484, c3, iH+1698)
	a = m.M
	c4 = 0
	if bM == c4 {
		ag = c4
		ah = bN
		ai = bO
		goto n
	}
	bV = bM
	bW = c4
	bX = bN
	bY = bO
	goto az
bu:
	b6 = b + 204
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	F = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	i8 = *(*int32)(unsafe.Add(a, uint32(F)+92))
	b7 = i8
bv:
	T = *(*int32)(unsafe.Add(a, uint32(b7)))
	if T == 0 {
		goto bw
	}
	i9 = m.G5
	if T != i9 {
		goto bx
	}
bw:
	dt = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	if dt != 0 {
		b7 = dt
		goto bv
	}
	b8 = 0
	U = b8
	l = b8
	o = b8
by:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dw
	dx = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[48])))
	ca = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[76])))
	jc = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	aB = m.Env.X_PyDict_GetItem_KnownHash(m, jb, ca, jc)
	a = m.M
	if aB == dw {
		goto bz
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dy {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = dy + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aB
	G = aB
bB:
	jg = *(*int32)(unsafe.Add(a, uint32(G)+4))
	jh = m.G43
	if jg == jh {
		goto bC
	}
	ak = 0
	aC = G
	dG = b6
	dH = -2147483647
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ak
	h = Fn7958(m, aC, dG, dH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = h
	if ak == 0 {
		goto D
	}
	dI = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dI {
		goto D
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dJ
	if dJ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
D:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bh
	dK = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dK {
		goto aA
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dL
	if dL != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aA:
	if h == 0 {
		n = bh
		goto a
	}
	dM = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ji = m.G21
	if dM == ji {
		goto bE
	}
	jj = m.G20
	if dM != jj {
		goto bF
	}
	dN = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dN != 2 {
		aD = dN
		goto aB
	}
	dO = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(dO)))
	dP = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < dP {
		dQ = dO
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = dP + 1
	jk = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dQ = jk
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(dQ)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < dR {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = dR + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bj
	aG = bi
	aH = bj
aC:
	dX = *(*int32)(unsafe.Add(a, uint32(h)))
	if dX <= 1073741823 {
		goto bI
	}
	I = aG
	J = aH
	aJ = b + 196
o:
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ef {
		goto aD
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eg
	if eg != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aD:
	eh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = eh
	if l == eh {
		goto E
	}
	ei = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ei {
		goto E
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ej
	if ej != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
E:
	if U == 0 {
		goto F
	}
	ek = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ek {
		goto F
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = el
	if el != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
F:
	if o == 0 {
		j = I
		u = J
		goto e
	}
	em = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < em {
		j = I
		u = J
		goto e
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = en
	if en != 0 {
		j = I
		u = J
		goto e
	}
	hE = I
	hF = J
bJ:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	j = hE
	u = hF
e:
	k6 = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[77])))
	k7 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	hH = *(*int32)(unsafe.Add(a, uint32(k7)+72))
	if hH == 0 {
		goto bK
	}
	k8 = m.T0[hH].(func(*base.Module, int32, int32) int32)(m, j, hG)
	a = m.M
	C = k8
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = C
	if C != 0 {
		goto bM
	}
	Q = 0
	R = 1858
c:
	io = 0
	bM = c
	bN = j
	bO = u
	aw = Q
	c3 = R
	ax = io
	ay = io
	goto t
G:
	be = 0
	bM = be
	bN = be
	bO = k
	aw = b5
	c3 = 1848
	ax = be
	ay = be
	goto t
aE:
	i6 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	i7 = m.G43
	if i6 == i7 {
		goto bN
	}
	dl = b + 204
	aj = 0
	aA = E
	dm = -2147483648
bO:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dn
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aj
	c = Fn7958(m, aA, dl, dm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c
	if aj == dn {
		goto H
	}
	do = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < do {
		goto H
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dp
	if dp != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
H:
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dr {
		goto aF
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ds
	if ds != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	if c != 0 {
		goto bu
	}
	b5 = dq
	goto G
bP:
	de = m.Env.PyErr_Occurred(m)
	a = m.M
	if de == 0 {
		goto aG
	}
	i3 = m.G11
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	i5 = m.Env.PyErr_GivenExceptionMatches(m, de, i4)
	a = m.M
	if i5 != 0 {
		goto bQ
	}
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = df
	b5 = df
	goto G
bR:
	if S == 0 {
		goto d
	}
	dc = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dc {
		goto d
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dd
	if dd != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto d
I:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ba
	c8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c8 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = c8 + 1
bS:
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = c9
	da = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[48])))
	b3 = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[78])))
	iZ = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, iY, b3, iZ)
	a = m.M
	if az == c9 {
		goto bP
	}
	db = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < db {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = db + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = az
	E = az
	goto aE
ax:
	if l2 != 1 {
		goto bt
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c7 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < c7 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = c7 + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a9
	k = a9
	goto I
ay:
	b2 = 0
	iT = m.G1
	iU = Fn8112(m, l3, l1+l2<<2, b+200, b2, b+172, l2, b0, iT+3511, b2)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if iU < b2 {
		goto bR
	}
	if l2 != 0 {
		k = S
		goto I
	}
	if S != 0 {
		k = S
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b+160))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 1
	a8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a8 + 3511
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a8 + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a8 + 98896
	iV = m.G10
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	iX = m.Env.PyErr_Format(m, iW, a8+98279, b+144)
	a = m.M
	goto d
bs:
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c6 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < c6 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = c6 + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b1
	goto ay
aG:
	b4 = Fn7969(m, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = b4
	if b4 != 0 {
		E = b4
		goto aE
	}
	b5 = 0
	goto G
bQ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aG
bN:
	bc = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(E)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < dh {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = dh + 1
bW:
	di = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < di {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = di + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bd
	dj = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dj {
		goto aH
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dk
	if dk != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aH:
	dl = b + 200
	aj = bc
	aA = bd
	dm = 1
	goto bO
bx:
	du = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < du {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = du + 1
bY:
	b9 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < dv {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = dv + 1
bZ:
	ja = m.Env.PyException_GetTraceback(m, T)
	a = m.M
	U = T
	l = b9
	o = ja
	goto by
a:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if bk == 0 {
		goto J
	}
	eo = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < eo {
		goto J
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = ep
	if ep != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
J:
	if n == 0 {
		goto K
	}
	eq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eq {
		goto K
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = er
	if er != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
K:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if bl == 0 {
		goto L
	}
	es = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < es {
		goto L
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = et
	if et != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
L:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bm == 0 {
		goto M
	}
	eu = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < eu {
		goto M
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = ev
	if ev != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
M:
	K = *(*int32)(unsafe.Add(a, uint32(F)+88))
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(F)+88)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = K
	if K != 0 {
		goto b0
	}
	ew = 0
	w = ew
	d = ew
N:
	ez = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[48])))
	cg = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[62])))
	jA = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	aK = m.Env.X_PyDict_GetItem_KnownHash(m, jz, cg, jA)
	a = m.M
	if aK == 0 {
		goto b1
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eA {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = eA + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aK
	V = aK
b3:
	jE = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[68])))
	jF = *(*int32)(unsafe.Add(a, uint32(V)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(jF)+72))
	if eE == 0 {
		goto b4
	}
	jG = m.T0[eE].(func(*base.Module, int32, int32) int32)(m, V, eD)
	a = m.M
	e = jG
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = e
	if e == 0 {
		goto aI
	}
	eF = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eF {
		goto aJ
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eG
	if eG != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	if d == e {
		bo = 1
		goto O
	}
	jI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)+84))
	if -1 < jJ {
		goto P
	}
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if jK&64 == 0 {
		goto P
	}
	jL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(jL)+84))
	if -1 < eH {
		goto aK
	}
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if jM&64 == 0 {
		goto aK
	}
	eI = 1
	if d == e {
		aL = eI
		goto g
	}
	ci = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if ci == 0 {
		goto b6
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(ci)+8))
	if 1 <= eJ {
		goto b7
	}
	eN = 0
b8:
	bo = eN
O:
	eV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eV {
		goto aL
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eW
	if eW != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aL:
	eX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eX
	if K == eX {
		goto aM
	}
	jV = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if jV == w {
		goto aM
	}
	jW = m.Env.PyException_SetTraceback(m, K, w)
	a = m.M
aM:
	bp = *(*int32)(unsafe.Add(a, uint32(F)+88))
	*(*int32)(unsafe.Add(a, uint32(F)+88)) = K
	if bp == 0 {
		goto Q
	}
	eY = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < eY {
		goto Q
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = eZ
	if eZ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
Q:
	if d == 0 {
		goto R
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e0 {
		goto R
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = e1
	if e1 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
R:
	if w == 0 {
		goto S
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < e2 {
		goto S
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = e3
	if e3 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
S:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bq
	if bo != 0 {
		goto b9
	}
	ht = bq
	hu = 1850
ca:
	hv = 0
	a0 = ht
	a1 = hu
	a2 = hv
	a3 = hv
p:
	hw = *(*int32)(unsafe.Add(a, uint32(F)+92))
	bH = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = U
	if bH == 0 {
		goto T
	}
	hx = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < hx {
		goto T
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = hy
	if hy != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
T:
	if l == 0 {
		goto U
	}
	hz = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < hz {
		goto U
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hA
	if hA != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
U:
	hB = 0
	if o == hB {
		goto V
	}
	hC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hC {
		goto V
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hD
	if hD != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
V:
	bM = c
	bN = hB
	bO = k
	aw = a0
	c3 = a1
	ax = a2
	ay = a3
	goto t
bz:
	dz = m.Env.PyErr_Occurred(m)
	a = m.M
	if dz == 0 {
		goto aN
	}
	jd = m.G11
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	jf = m.Env.PyErr_GivenExceptionMatches(m, dz, je)
	a = m.M
	if jf != 0 {
		goto cb
	}
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dA
	n = dA
	goto a
aN:
	cb = Fn7969(m, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cb
	dB = 0
	if cb == dB {
		n = dB
		goto a
	}
	G = cb
	goto bB
cb:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aN
bC:
	bf = *(*int32)(unsafe.Add(a, uint32(G)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(G)+8))
	dC = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < dC {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = dC + 1
cc:
	dD = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < dD {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = dD + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bg
	dE = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dE {
		goto aO
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dF
	if dF != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aO:
	ak = bf
	aC = bg
	dG = b + 200
	dH = 2
	goto bD
aP:
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
	I = ea
	J = eb
	aJ = ed
	goto o
bI:
	d8 = dX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = d8
	d9 = b + 196
	if d8 != 0 {
		I = aG
		J = aH
		aJ = d9
		goto o
	}
	ea = aG
	eb = aH
	ec = h
	ed = d9
	goto aP
bF:
	p = m.Env.PyObject_GetIter(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = p
	if p == 0 {
		n = bh
		goto a
	}
	dY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dY {
		goto aQ
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dZ
	if dZ != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aQ:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cd
	js = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(js)+112))
	H = m.T0[ce].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if H == cd {
		d0 = cd
		goto ce
	}
	aI = m.T0[ce].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aI
	if aI != 0 {
		goto cf
	}
	d0 = 1
ce:
	d1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d1 {
		goto aR
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = d2
	if d2 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	jt = Fn8220(m)
	a = m.M
	if jt != 0 {
		n = H
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d0
	d3 = m.G1
	if H != 0 {
		goto cg
	}
	d4 = 24710
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d3 + d4
	ju = m.G25
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	jw = m.Env.PyErr_Format(m, jv, d3+49421, b+96)
	a = m.M
	n = H
	goto a
ci:
	aE = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aE
	dV = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dV {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = dV + 1
cj:
	aF = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aF
	dW = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dW {
		aG = aE
		aH = aF
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = dW + 1
	aG = aE
	aH = aF
	goto aC
aB:
	if aD < 3 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	jl = m.G1
	jm = m.G25
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	jo = m.Env.PyErr_Format(m, jn, jl+98363, b+64)
	a = m.M
	n = bh
	goto a
bE:
	dS = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dS == 2 {
		goto ci
	}
	aD = dS
	goto aB
ck:
	cc = 0
	if aD < cc {
		n = cc
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aD
	dT = m.G1
	if aD == 1 {
		goto cl
	}
	dU = 24710
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dT + dU
	jp = m.G25
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	jr = m.Env.PyErr_Format(m, jq, dT+49421, b+80)
	a = m.M
	n = cc
	goto a
cl:
	dU = 98896
	goto cm
cf:
	jx = m.T0[ce].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	jy = Fn8223(m, jx, 2)
	a = m.M
	if jy < 0 {
		n = H
		goto a
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if d5 <= 1073741823 {
		goto cn
	}
	I = H
	J = aI
	aJ = b + 184
	goto o
cg:
	d4 = 98896
	goto ch
cn:
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = d6
	d7 = b + 184
	if d6 == 0 {
		ea = H
		eb = aI
		ec = p
		ed = d7
		goto aP
	}
	I = H
	J = aI
	aJ = d7
	goto o
b0:
	al = *(*int32)(unsafe.Add(a, uint32(K)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = al
	ex = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ex {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = ex + 1
co:
	am = *(*int32)(unsafe.Add(a, uint32(K)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = am
	if am == 0 {
		w = 0
		d = al
		goto N
	}
	ey = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ey {
		w = am
		d = al
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = ey + 1
	w = am
	d = al
	goto N
aS:
	ht = hs
	hu = 1851
	goto ca
aI:
	hs = 0
	goto aS
b1:
	eB = m.Env.PyErr_Occurred(m)
	a = m.M
	if eB == 0 {
		goto aT
	}
	jB = m.G11
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	jD = m.Env.PyErr_GivenExceptionMatches(m, eB, jC)
	a = m.M
	if jD != 0 {
		goto cp
	}
	eC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eC
	hs = eC
	goto aS
aT:
	ch = Fn7969(m, cg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ch
	if ch == 0 {
		goto aI
	}
	V = ch
	goto b3
cp:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aT
b4:
	jH = m.Env.PyObject_GetAttr(m, V, eD)
	a = m.M
	e = jH
	goto b5
P:
	jU = m.Env.PyErr_GivenExceptionMatches(m, d, e)
	a = m.M
	bo = jU
	goto O
aK:
	if eH&67108864 == 0 {
		goto P
	}
	cm = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 <= cm {
		goto cq
	}
	cs = 0
aU:
	bo = cs
	goto O
g:
	eN = aL
	goto b8
b6:
	cl = d
cr:
	if cl == 0 {
		goto cs
	}
	eM = *(*int32)(unsafe.Add(a, uint32(cl)+128))
	if eM != e {
		cl = eM
		goto cr
	}
	aL = eI
	goto g
b7:
	cj = ci + 16
	ck = eJ + -1
ct:
	eK = *(*int32)(unsafe.Add(a, uint32(cj)))
	eL = base.B2i32(eK == e)
	if eK == e {
		aL = eL
		goto g
	}
	if ck != 0 {
		cj = cj + 4
		ck = ck + -1
		goto ct
	}
	aL = eL
	goto g
cs:
	jN = m.G14
	aL = base.B2i32(e == jN)
	goto g
cq:
	cn = e + 16
	eO = cm
cu:
	jO = *(*int32)(unsafe.Add(a, uint32(cn)))
	if d == jO {
		goto cv
	}
	eP = eO + -1
	if eP != 0 {
		cn = cn + 4
		eO = eP
		goto cu
	}
	co = 0
cw:
	an = *(*int32)(unsafe.Add(a, uint32(e+16+co<<2)))
	jP = *(*int32)(unsafe.Add(a, uint32(an)+4))
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)+84))
	if -1 < jQ {
		goto h
	}
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(an)+87)))
	if jR&64 == 0 {
		goto h
	}
	bn = 1
	if d == an {
		aM = bn
		goto i
	}
	cp = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if cp == 0 {
		goto cx
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	if eQ < 1 {
		goto h
	}
	cq = cp + 16
	eR = eQ
cy:
	jS = *(*int32)(unsafe.Add(a, uint32(cq)))
	if jS == an {
		aM = bn
		goto i
	}
	eS = eR + -1
	if eS == 0 {
		goto h
	}
	cq = cq + 4
	eR = eS
	goto cy
cv:
	cs = 1
	goto aU
i:
	cs = aM
	goto aU
cz:
	aM = 0
	goto i
h:
	eU = co + 1
	if eU != cm {
		co = eU
		goto cw
	}
	goto cz
cx:
	cr = d
cA:
	if cr == 0 {
		goto cB
	}
	eT = *(*int32)(unsafe.Add(a, uint32(cr)+128))
	if eT != an {
		cr = eT
		goto cA
	}
	aM = bn
	goto i
cB:
	jT = m.G14
	if an == jT {
		aM = bn
		goto i
	}
	goto h
b9:
	e4 = m.G1
	Fn7966(m, e4+3484, 1850, e4+1698)
	a = m.M
	Fn8126(m, F, b+192, b+188, b+196)
	a = m.M
	W = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jX = *(*int32)(unsafe.Add(a, uint32(W)+92))
	ct = jX
cC:
	X = *(*int32)(unsafe.Add(a, uint32(ct)))
	if X == 0 {
		goto cD
	}
	jY = m.G5
	if X != jY {
		goto cE
	}
cD:
	e5 = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	if e5 != 0 {
		ct = e5
		goto cC
	}
	cu = 0
	ao = cu
	x = cu
	y = cu
cF:
	e8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = e8
	e9 = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[48])))
	cw = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[79])))
	j1 = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, j0, cw, j1)
	a = m.M
	if aN == e8 {
		goto cG
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fa {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = fa + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aN
	L = aN
cI:
	j5 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	j6 = m.G43
	if j5 == j6 {
		goto cJ
	}
	ap = 0
	aO = L
	fg = -2147483647
	fh = b6
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ap
	i = Fn7958(m, aO, fh, fg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = i
	if ap == 0 {
		goto W
	}
	fi = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fi {
		goto W
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fj
	if fj != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
W:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bt
	fk = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fk {
		goto aV
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fl
	if fl != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aV:
	if i == 0 {
		cB = bt
		goto X
	}
	fm = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j7 = m.G21
	if fm == j7 {
		goto cL
	}
	j8 = m.G20
	if fm != j8 {
		goto cM
	}
	fn = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if fn != 2 {
		aP = fn
		goto aW
	}
	fo = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(fo)))
	fp = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < fp {
		fq = fo
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = fp + 1
	j9 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	fq = j9
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(fq)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < fr {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = fr + 1
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bv
	cC = bu
	cD = bv
aX:
	fx = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fx {
		goto aY
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fy
	if fy != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	Y = cC
	Z = cD
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	fK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fK {
		goto aZ
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fL
	if fL != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aZ:
	fM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fM
	if x == fM {
		goto Z
	}
	fN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fN {
		goto Z
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fO
	if fO != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Z:
	if ao == 0 {
		goto aa
	}
	fP = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fP {
		goto aa
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fQ
	if fQ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aa:
	if y == 0 {
		goto ab
	}
	fR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fR {
		goto ab
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fS
	if fS != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ab:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if bw == 0 {
		goto ac
	}
	fT = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fT {
		goto ac
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = fU
	if fU != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
ac:
	fV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fV
	bx = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if bx == fV {
		goto ad
	}
	fW = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < fW {
		goto ad
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = fX
	if fX != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
ad:
	fY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fY
	by = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if by == fY {
		goto ae
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < fZ {
		goto ae
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = f0
	if f0 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
ae:
	f1 = *(*int32)(unsafe.Add(a, uint32(F)+92))
	bz = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = U
	f2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = f2
	if bz == f2 {
		goto af
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < f3 {
		goto af
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = f4
	if f4 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
af:
	if l == 0 {
		goto ag
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < f5 {
		goto ag
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = f6
	if f6 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ag:
	if o == 0 {
		j = Y
		u = Z
		goto e
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < f7 {
		j = Y
		u = Z
		goto e
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = f8
	if f8 == 0 {
		hE = Y
		hF = Z
		goto bJ
	}
	j = Y
	u = Z
	goto e
cE:
	e6 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < e6 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = e6 + 1
cP:
	cv = *(*int32)(unsafe.Add(a, uint32(X)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < e7 {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = e7 + 1
cQ:
	jZ = m.Env.PyException_GetTraceback(m, X)
	a = m.M
	ao = X
	x = cv
	y = jZ
	goto cF
b:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bA == 0 {
		goto ah
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < f9 {
		goto ah
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = ga
	if ga != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
ah:
	if r == 0 {
		goto ai
	}
	gb = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gb {
		goto ai
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gc
	if gc != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ai:
	if s == 0 {
		goto aj
	}
	gd = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gd {
		goto aj
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ge
	if ge != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aj:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bB == 0 {
		goto ak
	}
	gf = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gf {
		goto ak
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gg
	if gg != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
ak:
	O = *(*int32)(unsafe.Add(a, uint32(W)+88))
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(W)+88)) = cG
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cG
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cG
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = O
	if O != 0 {
		goto cR
	}
	gh = 0
	z = gh
	f = gh
al:
	gk = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[48])))
	cH = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[62])))
	kp = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	aT = m.Env.X_PyDict_GetItem_KnownHash(m, ko, cH, kp)
	a = m.M
	if aT == 0 {
		goto cS
	}
	gl = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < gl {
		A = aT
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = gl + 1
	A = aT
a0:
	kt = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[68])))
	ku = *(*int32)(unsafe.Add(a, uint32(A)+4))
	gq = *(*int32)(unsafe.Add(a, uint32(ku)+72))
	if gq == 0 {
		goto cT
	}
	kv = m.T0[gq].(func(*base.Module, int32, int32) int32)(m, A, gp)
	a = m.M
	g = kv
cU:
	if g != 0 {
		goto cV
	}
	gr = 0
	ab = gr
	ac = 1854
	ad = gr
	ae = A
am:
	hl = *(*int32)(unsafe.Add(a, uint32(W)+92))
	bG = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = ao
	if bG == 0 {
		goto an
	}
	hm = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < hm {
		goto an
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = hn
	if hn != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
an:
	if x == 0 {
		goto ao
	}
	ho = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ho {
		goto ao
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hp
	if hp != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ao:
	if y == 0 {
		a0 = ab
		a1 = ac
		a2 = ad
		a3 = ae
		goto p
	}
	hq = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hq {
		a0 = ab
		a1 = ac
		a2 = ad
		a3 = ae
		goto p
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hr
	if hr != 0 {
		a0 = ab
		a1 = ac
		a2 = ad
		a3 = ae
		goto p
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	a0 = ab
	a1 = ac
	a2 = ad
	a3 = ae
	goto p
cG:
	fb = m.Env.PyErr_Occurred(m)
	a = m.M
	if fb == 0 {
		goto a1
	}
	j2 = m.G11
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	j4 = m.Env.PyErr_GivenExceptionMatches(m, fb, j3)
	a = m.M
	if j4 != 0 {
		goto cW
	}
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cx
	r = cx
	s = cx
	goto b
a1:
	cy = Fn7969(m, cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cy
	cz = 0
	if cy == cz {
		r = cz
		s = cz
		goto b
	}
	L = cy
	goto cI
cW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a1
cJ:
	br = *(*int32)(unsafe.Add(a, uint32(L)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(L)+8))
	fc = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fc {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = fc + 1
cX:
	fd = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < fd {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = fd + 1
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bs
	fe = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fe {
		goto a2
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ff
	if ff != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
a2:
	ap = br
	aO = bs
	fg = 2
	fh = b + 200
	goto cK
cM:
	fz = 0
	q = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if q == fz {
		r = bt
		s = fz
		goto b
	}
	fA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fA {
		goto a3
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fB
	if fB != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a3:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cE
	kh = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(kh)+112))
	N = m.T0[cF].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if N == cE {
		fC = cE
		goto cZ
	}
	aS = m.T0[cF].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aS
	if aS != 0 {
		goto c0
	}
	fC = 1
cZ:
	fD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fD {
		goto a4
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fE
	if fE != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
a4:
	fF = 0
	ki = Fn8220(m)
	a = m.M
	if ki != 0 {
		r = N
		s = fF
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fC
	fG = m.G1
	if N != 0 {
		goto c1
	}
	fH = 24710
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fG + fH
	kj = m.G25
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	kl = m.Env.PyErr_Format(m, kk, fG+49421, b+48)
	a = m.M
	r = N
	s = fF
	goto b
c3:
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aQ
	fv = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fv {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fv + 1
c4:
	aR = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aR
	fw = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fw {
		cC = aQ
		cD = aR
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = fw + 1
	cC = aQ
	cD = aR
	goto aX
X:
	r = cB
	s = 0
	goto b
aW:
	if aP < 3 {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	ka = m.G1
	kb = m.G25
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	kd = m.Env.PyErr_Format(m, kc, ka+98363, b+16)
	a = m.M
	r = bt
	s = 0
	goto b
cL:
	fs = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if fs == 2 {
		goto c3
	}
	aP = fs
	goto aW
c5:
	cA = 0
	if aP < cA {
		cB = cA
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aP
	ft = m.G1
	if aP == 1 {
		goto c6
	}
	fu = 24710
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ft + fu
	ke = m.G25
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	kg = m.Env.PyErr_Format(m, kf, ft+49421, b+32)
	a = m.M
	cB = cA
	goto X
c6:
	fu = 98896
	goto c7
c0:
	km = m.T0[cF].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	kn = Fn8223(m, km, 2)
	a = m.M
	if 0 <= kn {
		goto c8
	}
	r = N
	s = q
	goto b
c1:
	fH = 98896
	goto c2
c8:
	fI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fI {
		Y = N
		Z = aS
		goto Y
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fJ
	if fJ != 0 {
		Y = N
		Z = aS
		goto Y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	Y = N
	Z = aS
	goto Y
cR:
	aq = *(*int32)(unsafe.Add(a, uint32(O)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aq
	gi = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gi {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = gi + 1
c9:
	ar = *(*int32)(unsafe.Add(a, uint32(O)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ar
	if ar == 0 {
		z = 0
		f = aq
		goto al
	}
	gj = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gj {
		z = ar
		f = aq
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = gj + 1
	z = ar
	f = aq
	goto al
a5:
	ab = hi
	ac = hj
	ad = hk
	ae = 0
	goto am
ap:
	hi = cX
	hj = cY
	hk = 0
	goto a5
a6:
	cX = 0
	cY = 1854
	goto ap
cS:
	gm = m.Env.PyErr_Occurred(m)
	a = m.M
	if gm == 0 {
		goto da
	}
	kq = m.G11
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	ks = m.Env.PyErr_GivenExceptionMatches(m, gm, kr)
	a = m.M
	if ks == 0 {
		goto a6
	}
	m.Env.PyErr_Clear(m)
	a = m.M
da:
	gn = Fn7969(m, cH)
	a = m.M
	if gn == 0 {
		goto a6
	}
	A = gn
	goto a0
cT:
	kw = m.Env.PyObject_GetAttr(m, A, gp)
	a = m.M
	g = kw
	goto cU
cV:
	gs = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gs {
		goto a7
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gt
	if gt != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
a7:
	if f == g {
		bD = 1
		goto aq
	}
	kx = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+84))
	if -1 < ky {
		goto ar
	}
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if kz&64 == 0 {
		goto ar
	}
	kA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gu = *(*int32)(unsafe.Add(a, uint32(kA)+84))
	if -1 < gu {
		goto a8
	}
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if kB&64 == 0 {
		goto a8
	}
	gv = 1
	if f == g {
		aU = gv
		goto j
	}
	cI = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if cI == 0 {
		goto db
	}
	gw = *(*int32)(unsafe.Add(a, uint32(cI)+8))
	if 1 <= gw {
		goto dc
	}
	gA = 0
dd:
	bD = gA
aq:
	gI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gI {
		goto a9
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gJ
	if gJ != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
a9:
	if O == 0 {
		goto ba
	}
	kK = *(*int32)(unsafe.Add(a, uint32(O)+20))
	if kK == z {
		goto ba
	}
	kL = m.Env.PyException_SetTraceback(m, O, z)
	a = m.M
ba:
	bE = *(*int32)(unsafe.Add(a, uint32(W)+88))
	*(*int32)(unsafe.Add(a, uint32(W)+88)) = O
	if bE == 0 {
		goto as
	}
	gK = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < gK {
		goto as
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = gL
	if gL != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
as:
	if f == 0 {
		goto at
	}
	gM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gM {
		goto at
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gN
	if gN != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
at:
	if z == 0 {
		goto au
	}
	gO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gO {
		goto au
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = gP
	if gP != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
au:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aa
	if bD != 0 {
		goto de
	}
	cX = aa
	cY = 1853
	goto ap
ar:
	kJ = m.Env.PyErr_GivenExceptionMatches(m, f, g)
	a = m.M
	bD = kJ
	goto aq
a8:
	if gu&67108864 == 0 {
		goto ar
	}
	cM = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 1 <= cM {
		goto df
	}
	cS = 0
bb:
	bD = cS
	goto aq
j:
	gA = aU
	goto dd
db:
	cL = f
dg:
	if cL == 0 {
		goto dh
	}
	gz = *(*int32)(unsafe.Add(a, uint32(cL)+128))
	if gz != g {
		cL = gz
		goto dg
	}
	aU = gv
	goto j
dc:
	cJ = cI + 16
	cK = gw + -1
di:
	gx = *(*int32)(unsafe.Add(a, uint32(cJ)))
	gy = base.B2i32(gx == g)
	if gx == g {
		aU = gy
		goto j
	}
	if cK != 0 {
		cJ = cJ + 4
		cK = cK + -1
		goto di
	}
	aU = gy
	goto j
dh:
	kC = m.G14
	aU = base.B2i32(g == kC)
	goto j
df:
	cN = g + 16
	gB = cM
dj:
	kD = *(*int32)(unsafe.Add(a, uint32(cN)))
	if f == kD {
		goto dk
	}
	gC = gB + -1
	if gC != 0 {
		cN = cN + 4
		gB = gC
		goto dj
	}
	cO = 0
dl:
	as = *(*int32)(unsafe.Add(a, uint32(g+16+cO<<2)))
	kE = *(*int32)(unsafe.Add(a, uint32(as)+4))
	kF = *(*int32)(unsafe.Add(a, uint32(kE)+84))
	if -1 < kF {
		goto k
	}
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(as)+87)))
	if kG&64 == 0 {
		goto k
	}
	bC = 1
	if f == as {
		aV = bC
		goto l
	}
	cP = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if cP == 0 {
		goto dm
	}
	gD = *(*int32)(unsafe.Add(a, uint32(cP)+8))
	if gD < 1 {
		goto k
	}
	cQ = cP + 16
	gE = gD
dn:
	kH = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if kH == as {
		aV = bC
		goto l
	}
	gF = gE + -1
	if gF == 0 {
		goto k
	}
	cQ = cQ + 4
	gE = gF
	goto dn
dk:
	cS = 1
	goto bb
l:
	cS = aV
	goto bb
do:
	aV = 0
	goto l
k:
	gH = cO + 1
	if gH != cM {
		cO = gH
		goto dl
	}
	goto do
dm:
	cR = f
dp:
	if cR == 0 {
		goto dq
	}
	gG = *(*int32)(unsafe.Add(a, uint32(cR)+128))
	if gG != as {
		cR = gG
		goto dp
	}
	aV = bC
	goto l
dq:
	kI = m.G14
	if as == kI {
		aV = bC
		goto l
	}
	goto k
de:
	bF = m.G1
	Fn7966(m, bF+3484, 1853, bF+1698)
	a = m.M
	Fn8126(m, W, b+176, b+184, b+180)
	a = m.M
	kM = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[48])))
	cT = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[62])))
	kN = *(*int32)(unsafe.Add(a, uint32(cT)+12))
	aW = m.Env.X_PyDict_GetItem_KnownHash(m, kM, cT, kN)
	a = m.M
	if aW == 0 {
		goto dr
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gQ {
		B = aW
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = gQ + 1
	B = aW
bc:
	kR = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[68])))
	kS = *(*int32)(unsafe.Add(a, uint32(B)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(kS)+72))
	if gU == 0 {
		goto ds
	}
	kT = m.T0[gU].(func(*base.Module, int32, int32) int32)(m, B, gT)
	a = m.M
	t = kT
dt:
	if t != 0 {
		goto du
	}
	hi = aa
	hj = 1855
	hk = B
	goto a5
f:
	cX = av
	cY = 1855
	goto ap
dr:
	gR = m.Env.PyErr_Occurred(m)
	a = m.M
	if gR == 0 {
		goto dv
	}
	kO = m.G11
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	kQ = m.Env.PyErr_GivenExceptionMatches(m, gR, kP)
	a = m.M
	if kQ == 0 {
		av = aa
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dv:
	gS = Fn7969(m, cT)
	a = m.M
	if gS == 0 {
		av = aa
		goto f
	}
	B = gS
	goto bc
ds:
	kU = m.Env.PyObject_GetAttr(m, B, gT)
	a = m.M
	t = kU
	goto dt
du:
	gV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gV {
		goto bd
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gW
	if gW != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bd:
	kV = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[80])))
	gX = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gX {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = gX + 1
dw:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = k
	kW = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = at
	cU = 0
	P = m.Env.PyObject_VectorcallMethod(m, kX, b+200, int32(-2147483646), cU)
	a = m.M
	gY = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gY {
		goto be
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gZ
	if gZ != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
be:
	g0 = 1856
	if P == 0 {
		ab = t
		ac = g0
		ad = 0
		ae = cU
		goto am
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	kY = m.G17
	if g1 == kY {
		goto dx
	}
	kZ = m.G5
	if P != kZ {
		g2 = m.G1
		k0 = *(*int32)(unsafe.Add(a, uint32(g1)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = g2 + 24846
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = k0
		k1 = m.G10
		k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
		k3 = m.Env.PyErr_Format(m, k2, g2+24481, b)
		a = m.M
		ab = t
		ac = g0
		ad = P
		ae = cU
		goto am
	}
dx:
	k4 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	k5 = m.G43
	if k4 == k5 {
		goto dy
	}
	aX = t
	au = 0
	g7 = -2147483647
	g8 = b6
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = au
	aY = Fn7958(m, aX, g8, g7)
	a = m.M
	if au == 0 {
		goto av
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < g9 {
		goto av
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ha
	if ha != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
av:
	hb = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hb {
		goto bf
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hc
	if hc != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bf:
	hd = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < hd {
		goto bg
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = he
	if he != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bg:
	aZ = 0
	if aY == aZ {
		av = aZ
		goto f
	}
	hf = 0
	Fn8001(m, aY, hf, hf)
	a = m.M
	hg = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < hg {
		av = aZ
		goto f
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = hh
	if hh != 0 {
		av = aZ
		goto f
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	av = aZ
	goto f
dy:
	cV = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(t)+12))
	g3 = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < g3 {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = g3 + 1
dA:
	g4 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < g4 {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = g4 + 1
dB:
	g5 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < g5 {
		goto bh
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = g6
	if g6 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bh:
	aX = cV
	au = cW
	g7 = 2
	g8 = b + 200
	goto dz
bK:
	k9 = m.Env.PyObject_GetAttr(m, j, hG)
	a = m.M
	C = k9
	goto bL
bM:
	hI = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[82])))
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[83])))
	if hJ < 1 {
		goto bi
	}
	la = *(*int32)(unsafe.Add(a, uint32(bI)+16))
	if la != 16 {
		goto bi
	}
	hK = m.G1
	hL = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[83]))) = hL
	a4 = *(*int32)(unsafe.Add(a, uint32(hK+835812+hL<<2)+uint32(_consts[84])))
	iQ = 0
	*(*int64)(unsafe.Add(a, uint32(a4)+8)) = iQ
	*(*int64)(unsafe.Add(a, uint32(a4))) = iQ
	lb = m.Env.PyObject_Init(m, a4, bI)
	a = m.M
	m.Env.PyObject_GC_Track(m, a4)
	a = m.M
	af = a4
dC:
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = C
	hQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hQ {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = hQ + 1
dD:
	ld = m.G2
	a5 = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[85])))
	lf = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[86])))
	lg = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[87])))
	lh = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[88])))
	li = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[89])))
	D = Fn8124(m, le, ld+4552, lf, af, lg, lh, li)
	a = m.M
	if D == 0 {
		a6 = af
		goto aw
	}
	hR = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hR {
		goto bj
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = hS
	if hS != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = D
	hT = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hT {
		goto bk
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = hU
	if hU != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bk:
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(D)+60)))
	lk = 1
	*(*uint8)(unsafe.Add(a, uint32(D)+60)) = uint8(lk)
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cZ
	if lj != cZ {
		ll = m.G1
		lm = m.G25
		ln = *(*int32)(unsafe.Add(a, uint32(lm)))
		m.Env.PyErr_SetString(m, ln, ll+51657)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
		Q = cZ
		R = 1857
		goto c
	}
	lo = m.G5
	lp = Fn7982(m, D, lo, b+200)
	a = m.M
	c0 = 0
	*(*uint8)(unsafe.Add(a, uint32(D)+60)) = uint8(c0)
	v = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = v
	h0 = 1857
	if v == c0 {
		Q = c0
		R = h0
		goto c
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < h1 {
		goto bl
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = h2
	if h2 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	lq = m.G31
	if v == lq {
		goto bm
	}
	lr = m.G30
	if v == lr {
		goto bm
	}
	ls = m.G5
	if v != ls {
		goto dE
	}
bm:
	lt = m.G31
	h5 = base.B2i32(v == lt)
dF:
	h6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < h6 {
		goto bn
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = h7
	if h7 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bn:
	h8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = h8
	if h5 == h8 {
		goto bo
	}
	h9 = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[90])))
	ib = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[59])))
	lu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ic = *(*int32)(unsafe.Add(a, uint32(lu)+76))
	if ic == 0 {
		goto dG
	}
	lv = m.T0[ic].(func(*base.Module, int32, int32, int32) int32)(m, c, ib, ia)
	a = m.M
	id = lv
dH:
	ie = 0
	if ie <= id {
		goto bo
	}
	Q = ie
	R = 1859
	goto c
aw:
	hV = 1857
	hW = m.G1
	Fn7966(m, hW+27324, hV, hW+1698)
	a = m.M
	hX = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < hX {
		goto bp
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = hY
	if hY != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bp:
	hZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = hZ
	Q = hZ
	R = hV
	goto c
bi:
	lc = *(*int32)(unsafe.Add(a, uint32(bI)+152))
	hM = m.T0[lc].(func(*base.Module, int32, int32) int32)(m, bI, 0)
	a = m.M
	if hM != 0 {
		af = hM
		goto dC
	}
	hN = m.G5
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	if 1073741823 < hO {
		a6 = hN
		goto aw
	}
	hP = m.G5
	*(*int32)(unsafe.Add(a, uint32(hP))) = hO + 1
	a6 = hP
	goto aw
dE:
	h3 = 0
	h4 = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if h4 < h3 {
		Q = h3
		R = h0
		goto c
	}
	h5 = h4
	goto dF
bo:
	lx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ly = m.G20
	if lx != ly {
		goto dI
	}
	ig = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ig <= bJ {
		goto bq
	}
	if bJ <= ig>>1 {
		goto bq
	}
	ih = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ih {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ih + 1
dJ:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bJ + 1
	lz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(lz+bJ<<2))) = j
q:
	bL = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bL
	if bL != 0 {
		goto dK
	}
	Q = 0
	R = 1861
	goto c
dG:
	lw = m.Env.PyObject_SetAttr(m, c, ib, ia)
	a = m.M
	id = lw
	goto dH
br:
	Q = in
	R = 1860
	goto c
dI:
	lB = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	c1 = 0
	bK = m.Env.PyObject_VectorcallMethod(m, lC, b+200, int32(-2147483646), c1)
	a = m.M
	if bK == c1 {
		in = c1
		goto br
	}
	ij = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < ij {
		goto q
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = ik
	if ik != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
	goto q
bq:
	ii = 0
	lA = m.Env.PyList_Append(m, c, j)
	a = m.M
	if ii <= lA {
		goto q
	}
	in = ii
	goto br
dK:
	il = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < il {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = il + 1
dL:
	*(*int32)(unsafe.Add(a, uint32(bL)+16)) = c
	im = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < im {
		c2 = bL
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = im + 1
	lD = *(*int32)(unsafe.Add(a, uint32(b)+196))
	c2 = lD
dM:
	*(*int32)(unsafe.Add(a, uint32(c2)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	bV = c
	bW = c2
	bX = j
	bY = u
	goto az
}
