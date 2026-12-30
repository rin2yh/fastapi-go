//go:build !arm64 && !amd64

package p18

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p17"
	"unsafe"
)

func Fn268(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn269(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn913(m *base.Module, l0 int32) int32 {
	a := m.M
	var gT, k, gU, bx, gV, gW, gX, by, bz, aR, a4, bA, bB, bC, bD, bE int32
	var bF, a5, gY, gZ, g0, g1, a6, bG, a7, bH, g2, bI, a8, g3, bJ, g4 int32
	var bK, bL, bM, bN, bO, bP, bQ, a9, l, ak, bR, bS, ba, g5, g6, ae int32
	var aS, S, g7, g8, bT, bU, g9, bV, bW, bb, al, ha, hb, bc, aT, bd int32
	var be, aU, aV, bf, bg, aW, bh, hc, hd, bX, bY, aX, he, aY, bZ, b0 int32
	var hf, b1, b2, bi, aZ, b3, hg, b4, b5, bj, bk, b6, b7, b8, b9, ca int32
	var bl, hh, hi, hj, cb, hk, cc, am, cd, ce, cf, cg, hl, hm, ch, hn int32
	var ho, bm, hp, ci, hq, hr, hs, bn, ht, hu, hv, hw, bo, hx, hy, cj int32
	var hz, hA, hB, hC, ck, hD, cl, hE, hF, hG, hH, hI, hJ, hK, hL, hM int32
	var hN, hO, hP, hQ, cm, hR, af, hS, T, cn, hT, co, ag, cp, hU, hV int32
	var hW, cq, cr, cs, ct, cu, hX, hY, U, cv, hZ, cw, ah, cx, h0, h1 int32
	var h2, cy, cz, cA, cB, h3, bp, V, h4, cC, bq, cD, h5, h6, h7, cE int32
	var cF, cG, h8, h9, b, cH, an, ia, ib, ic, id, n, ie, ig, br, cI int32
	var ih, ii, ij, cJ, ik, il, cK, cL, cM, cN, cO, ao, im, in, io, ip int32
	var o, iq, ir, is, it, cP, iu, iv, cQ, cR, cS, cT, cU, ap, iw, ix int32
	var iy, iz, p, iA, iB, iC, iD, cV, iE, iF, cW, cX, cY, cZ, c0, aq int32
	var iG, iH, iI, iJ, q, iK, iL, iM, iN, c1, iO, iP, c2, c3, c4, c5 int32
	var c6, ar, iQ, iR, iS, iT, r, iU, iV, iW, iX, c7, iY, iZ, c8, c9 int32
	var da, db, dc, as, i0, i1, i2, i3, s, i4, i5, i6, i7, dd, i8, i9 int32
	var de, df, dg, dh, di, at, ja, jb, jc, jd, t, je, jf, jg, jh, dj int32
	var ji, jj, dk, dl, dm, dn, do, au, jk, jl, jm, jn, u, jo, jp, jq int32
	var jr, dp, js, jt, dq, dr, ds, dt, du, av, ju, jv, jw, jx, v, jy int32
	var jz, jA, jB, dv, jC, jD, dw, dx, dy, dz, dA, aw, jE, jF, jG, jH int32
	var w, jI, jJ, jK, jL, dB, jM, jN, dC, dD, dE, dF, dG, ax, jO, jP int32
	var jQ, jR, x, jS, jT, jU, jV, dH, jW, jX, dI, dJ, dK, dL, dM, ay int32
	var jY, jZ, j0, j1, y, j2, j3, j4, j5, dN, j6, j7, dO, dP, dQ, dR int32
	var dS, az, j8, j9, ka, kb, z, kc, kd, ke, kf, dT, kg, kh, dU, dV int32
	var dW, dX, dY, aA, ki, kj, kk, kl, A, km, kn, ko, kp, dZ, kq, kr int32
	var d0, d1, d2, d3, ks, kt, d4, ku, kv, d5, W, kw, kx, ky, d6, kz int32
	var kA, d7, d8, d9, ea, eb, aB, kB, kC, kD, kE, B, kF, kG, kH, kI int32
	var ec, kJ, kK, ed, ee, ef, eg, eh, aC, kL, kM, kN, kO, C, kP, kQ int32
	var kR, kS, ei, kT, kU, ej, ek, el, em, en, aD, kV, kW, kX, kY, D int32
	var kZ, k0, k1, k2, eo, k3, k4, ep, eq, er, es, k5, k6, et, k7, k8 int32
	var eu, X, k9, la, lb, ev, lc, ld, ew, ex, ey, ez, eA, aE, le, lf int32
	var lg, lh, E, li, lj, lk, ll, eB, lm, ln, eC, eD, eE, eF, eG, aF int32
	var lo, lp, lq, lr, F, ls, lt, lu, lv, eH, lw, lx, eI, eJ, eK, eL int32
	var eM, aG, ly, lz, lA, lB, G, lC, lD, lE, lF, eN, lG, lH, eO, eP int32
	var eQ, eR, lI, lJ, eS, lK, lL, eT, Y, lM, lN, lO, eU, lP, lQ, eV int32
	var eW, eX, eY, eZ, aH, lR, lS, lT, lU, H, lV, lW, lX, lY, e0, lZ int32
	var l1, e1, e2, e3, e4, e5, aI, l2, l3, l4, l5, I, l6, l7, l8, l9 int32
	var e6, ma, mb, e7, e8, e9, fa, mc, md, fb, me, mf, fc, Z, mg, mh int32
	var mi, fd, mj, mk, fe, ff, fg, fh, fi, aJ, ml, mm, mn, mo, J, mp int32
	var mq, mr, ms, fj, mt, mu, fk, fl, fm, fn, fo, aK, mv, mw, mx, my int32
	var K, mz, mA, mB, mC, fp, mD, mE, fq, fr, fs, ft, fu, aL, mF, mG int32
	var mH, mI, L, mJ, mK, mL, mM, fv, mN, mO, fw, fx, fy, fz, mP, mQ int32
	var fA, mR, mS, fB, aa, mT, mU, mV, fC, mW, mX, fD, fE, fF, fG, fH int32
	var aM, mY, mZ, m0, m1, N, m2, m3, m4, m5, fI, m6, m7, fJ, fK, fL int32
	var fM, fN, aN, m8, m9, na, nb, O, nc, nd, ne, nf, fO, ng, nh, fP int32
	var fQ, fR, fS, fT, aO, ni, nj, nk, nl, P, nm, nn, no, np, fU, nq int32
	var nr, fV, fW, fX, fY, ns, nt, fZ, nu, nv, f0, ab, nw, nx, ny, f1 int32
	var nz, nA, f2, f3, f4, f5, f6, aP, nB, nC, nD, nE, Q, nF, nG, nH int32
	var nI, f7, nJ, nK, f8, f9, ga, gb, gc, aQ, nL, nM, nN, nO, R, nP int32
	var nQ, nR, nS, gd, nT, nU, ge, gf, gg, gh, bs, gi, nV, nW, ai, ac int32
	var gj, gk, nX, nY, nZ, gl, n0, n1, gm, gn, gp, gq, gr, gs, n2, n3 int32
	var ad, n4, gt, gu, n5, n6, n7, gv, gw, gx, gy, aj, gz, gA, n8, n9 int32
	var oa, gB, gC, g, h, a0, a1, a2, f, c, d, e, gD, gE, gF, gG int32
	var gH, gI, gJ, ob, oc, od, bt, bu, gK, gL, gM, gN, i, j, oe, gO int32
	var of, og, bv, gP, a3, oh, gQ, gR, oi, oj, ok, ol, om, on, gS, bw int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = g2, ie, iq, iA, iK, iU, i4, je, jo, jy, jI, jS, j2, kc, km, kF
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = kP, kZ, li, ls, lC, lV, l6, mp, mz, mJ, m2, nc, nm, nF, nP, n4
	gT = m.G0
	k = gT - 256
	m.G0 = k
	gU = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[0])))
	if bx == 0 {
		goto ao
	}
	if bx != l0 {
		goto ap
	}
	bw = 0
i:
	m.G0 = k + 256
	return bw
ao:
	by = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < by {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = by + 1
aq:
	bz = m.G1
	*(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[0]))) = l0
	aR = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[1]))) = aR
	a4 = 0
	if aR != 0 {
		goto ar
	}
	i = a4
	j = 1
c:
	oe = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[0])))
	if gO == 0 {
		goto as
	}
	of = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[1])))
	if i^1|base.B2i32(og == 0) != 0 {
		a3 = gO
		goto at
	}
	bv = m.G1
	Fn936(m, bv+14570, j, bv+789)
	a = m.M
	gP = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[0])))
	if gP == 0 {
		goto e
	}
	a3 = gP
at:
	oh = m.G1
	*(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[0]))) = 0
	gQ = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gQ {
		goto e
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gR
	if gR != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
e:
	om = m.G1
	on = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[0])))
	if on != 0 {
		goto au
	}
	gS = -1
av:
	bw = gS
	goto i
ap:
	gV = m.G1
	gW = m.G6
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	m.Env.PyErr_SetString(m, gX, gV+117449)
	a = m.M
	bw = -1
	goto i
ar:
	bA = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bA {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bA + 1
aw:
	bB = m.G1
	bC = m.Env.PyImport_AddModuleRef(m, bB+24715)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[2]))) = bC
	if bC == 0 {
		i = a4
		j = 1
		goto c
	}
	bD = m.G1
	bE = m.Env.PyImport_AddModuleRef(m, bD+78811)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[3]))) = bE
	if bE == 0 {
		i = a4
		j = 1
		goto c
	}
	bF = 0
	a5 = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[0])))
	gZ = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[2])))
	g0 = m.Env.PyObject_SetAttrString(m, gY, a5+104650, gZ)
	a = m.M
	if !(bF <= g0) {
		i = bF
		j = 1
		goto c
	}
	g1 = m.G7
	a6 = *(*int32)(unsafe.Add(a, uint32(g1)))
	if a6&-65536 == 51314688 {
		goto ax
	}
	bG = 16
	*(*int32)(unsafe.Add(a, uint32(k+32))) = int32(uint32(a6) >> 24)
	*(*int32)(unsafe.Add(a, uint32(k+36))) = int32(uint32(a6)>>(uint(bG)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = 64424509443
	a7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = a7 + 14575
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = a7 + 61061
	bH = k + 48
	g2 = m.Env.PyOS_snprintf(m, bH, int32(200), a7+91543, k+bG)
	a = m.M
	bI = 1
	a8 = 0
	g3 = m.Env.PyErr_WarnEx(m, a8, bH, bI)
	a = m.M
	if g3 < a8 {
		i = a8
		j = bI
		goto c
	}
ax:
	bJ = 0
	g4 = m.G1
	bK = m.Env.PyTuple_New(m, bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[4]))) = bK
	if bK == 0 {
		i = bJ
		j = 1
		goto c
	}
	bL = 0
	bM = m.G1
	bN = m.Env.PyBytes_FromStringAndSize(m, bM+123923, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[5]))) = bN
	if bN == 0 {
		i = bL
		j = 1
		goto c
	}
	bO = 0
	bP = m.G1
	bQ = m.Env.PyUnicode_FromStringAndSize(m, bP+123923, bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[6]))) = bQ
	if bQ == 0 {
		i = bO
		j = 1
		goto c
	}
	a9 = 0
	l = m.Env.PyBytes_FromStringAndSize(m, a9, int32(2156))
	a = m.M
	if l == a9 {
		i = a9
		j = 1
		goto c
	}
	ak = l + 16
	bR = 0
	bS = bR
	ba = bR
ay:
	g5 = m.G1
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(g5+253152+ba))))
	ae = bS
	aS = g6 | 65280
	S = ba + 1
az:
	if aS&1 == 0 {
		goto aA
	}
	g7 = m.G1
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(g7+253152+S))))
	*(*uint8)(unsafe.Add(a, uint32(ak+ae))) = uint8(g8)
	bT = 1
	aU = ae + bT
	aV = S + bT
aB:
	if 2156 <= uint32(aU) {
		goto aC
	}
	if aS&512 == 0 {
		bS = aU
		ba = aV
		goto ay
	}
	ae = aU
	aS = int32(uint32(aS) >> 1)
	S = aV
	goto az
aC:
	if aV != 1217 {
		goto aD
	}
	bf = 0
	bg = bf
	aW = bf
	bh = bf
aE:
	hc = m.G1
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(hc+252496+aW))))
	bX = hd & 63
	bY = 0
	aX = m.Env.PyUnicode_DecodeUTF8(m, ak+bg, bX, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = aX
	if aX == bY {
		aY = aX
		goto j
	}
	if uint32(bh) < 8 {
		aY = aX
		goto j
	}
	m.Env.PyUnicode_InternInPlace(m, k+48)
	a = m.M
	he = *(*int32)(unsafe.Add(a, uint32(k)+48))
	aY = he
j:
	if aY != 0 {
		goto aF
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bZ {
		goto g
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b0
	if b0 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	i = 0
	j = 1
	goto c
aA:
	bU = S + 2
	g9 = m.G1
	bV = g9 + 253152 + S
	bW = int32(*(*int8)(unsafe.Add(a, uint32(bV))))
	bb = bW & 255
	al = int32(*(*uint8)(unsafe.Add(a, uint32(bV+1))))
	if bW <= -1 {
		goto aG
	}
	bc = bU
	aT = al
	bd = bb
k:
	be = aT + 3
	if be == 0 {
		goto aH
	}
	base.MemoryCopy(m, ak+ae, ak+(ae-(bd+aT))+-3, be)
aH:
	aU = be + ae
	aV = bc
	goto aB
aG:
	if !(base.I32_extend8_s(al) < 0) {
		bc = bU
		aT = al & 31
		bd = al<<2&384 + bb
		goto k
	}
	ha = m.G1
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(ha+253152+S+2))))
	bc = S + 3
	aT = hb
	bd = al<<7&16256 + bb
	goto k
l:
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	i = gM
	j = gN
	goto c
aD:
	ob = m.G1
	oc = m.G6
	od = *(*int32)(unsafe.Add(a, uint32(oc)))
	m.Env.PyErr_SetString(m, od, ob+89834)
	a = m.M
	bt = 1
	bu = 0
	gK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gK {
		i = bu
		j = bt
		goto c
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gL
	if gL != 0 {
		i = bu
		j = bt
		goto c
	}
	gM = bu
	gN = bt
	goto l
aI:
	bi = b1
	aZ = -128
aJ:
	b3 = m.G1
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(b3+253024+aZ+128))))
	b4 = hg & 63
	b5 = m.Env.PyBytes_FromStringAndSize(m, ak+bi, b4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b3+907492+aZ+992))) = b5
	if b5 != 0 {
		goto aK
	}
	bj = 1
	bk = 0
	b6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b6 {
		i = bk
		j = bj
		goto c
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b7
	if b7 == 0 {
		gM = bk
		gN = bj
		goto l
	}
	i = bk
	j = bj
	goto c
aF:
	hf = m.G1
	*(*int32)(unsafe.Add(a, uint32(hf+907492+aW+348))) = aY
	b1 = bg + bX
	b2 = bh + 1
	if b2 != 129 {
		bg = b1
		aW = aW + 4
		bh = b2
		goto aE
	}
	goto aI
aL:
	b9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b9 {
		goto m
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ca
	if ca != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	bl = 348
aM:
	hh = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(hh+907492+bl)))
	hj = m.Env.PyObject_Hash(m, hi)
	a = m.M
	if hj == -1 {
		goto g
	}
	cb = bl + 4
	if cb != 992 {
		bl = cb
		goto aM
	}
	hk = m.G8
	*(*int32)(unsafe.Add(a, uint32(k))) = hk
	cc = 1
	am = m.Env.PyTuple_Pack(m, cc, k)
	a = m.M
	if am == 0 {
		goto aN
	}
	cd = m.G1
	ce = Fn914(m, 0, cd+653456, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[7]))) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cf {
		ch = ce
		goto aO
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cg
	if cg != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aP:
	hl = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[7])))
	ch = hm
aO:
	if ch != 0 {
		goto n
	}
aN:
	hn = m.Env.PyErr_Occurred(m)
	a = m.M
	if hn == 0 {
		goto n
	}
	i = cc
	j = 1
	goto c
aK:
	b8 = aZ + 4
	if b8 != 0 {
		bi = bi + b4
		aZ = b8
		goto aJ
	}
	goto aL
n:
	ho = m.Env.PyErr_Occurred(m)
	a = m.M
	if ho != 0 {
		goto d
	}
	bm = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[7])))
	ci = Fn914(m, hp, bm+653544, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[8]))) = ci
	if ci != 0 {
		goto aQ
	}
	hq = m.Env.PyErr_Occurred(m)
	a = m.M
	if hq != 0 {
		goto d
	}
aQ:
	hr = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[9])))
	if hs == 0 {
		goto aR
	}
	bn = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[0])))
	hu = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[10])))
	hv = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[11])))
	hw = m.Env.PyObject_SetAttr(m, ht, hu, hv)
	a = m.M
	if hw < 0 {
		goto d
	}
aR:
	bo = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bo == 0 {
		goto d
	}
	hx = m.G1
	hy = m.Env.PyDict_GetItemString(m, bo, hx+14575)
	a = m.M
	if hy != 0 {
		goto aS
	}
	cj = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[0])))
	hA = m.Env.PyDict_SetItemString(m, bo, cj+14575, hz)
	a = m.M
	if hA < 0 {
		goto d
	}
aS:
	hB = Fn915(m)
	a = m.M
	if hB < 0 {
		goto d
	}
	hC = m.G5
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = hC
	ck = 1
	hD = m.G1
	cl = m.Env.PyTuple_FromArray(m, k+48, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[12]))) = cl
	if cl != 0 {
		goto aT
	}
	i = ck
	j = 1
	goto c
d:
	gJ = 1
	i = gJ
	j = gJ
	goto c
aT:
	hE = Fn916(m)
	a = m.M
	if hE < 0 {
		goto d
	}
	hF = Fn917(m)
	a = m.M
	if hF < 0 {
		goto d
	}
	hG = Fn918(m)
	a = m.M
	if hG < 0 {
		goto d
	}
	hH = Fn919(m)
	a = m.M
	if hH < 0 {
		goto d
	}
	hI = Fn920(m)
	a = m.M
	if hI < 0 {
		goto d
	}
	hJ = Fn921(m)
	a = m.M
	if hJ < 0 {
		goto d
	}
	hK = Fn922(m)
	a = m.M
	if hK < 0 {
		goto d
	}
	hL = Fn923(m)
	a = m.M
	if hL < 0 {
		goto d
	}
	hM = Fn924(m)
	a = m.M
	if hM < 0 {
		goto d
	}
	hN = Fn925(m)
	a = m.M
	if hN < 0 {
		goto d
	}
	hO = Fn926(m)
	a = m.M
	if hO < 0 {
		goto d
	}
	hP = Fn927(m)
	a = m.M
	if hP < 0 {
		goto d
	}
	hQ = Fn928(m)
	a = m.M
	if hQ < 0 {
		goto d
	}
	cm = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = hR
	af = 1
	hS = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[14])))
	T = Fn929(m, hS, k+48)
	a = m.M
	if T == 0 {
		i = af
		j = 5
		goto c
	}
	cn = 5
	hT = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[13])))
	ag = Fn930(m, T, co)
	a = m.M
	if ag == 0 {
		g = T
		h = cn
		goto b
	}
	cp = 0
	hU = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[1])))
	hW = m.Env.PyDict_SetItem(m, hV, co, ag)
	a = m.M
	if hW < cp {
		f = T
		c = cn
		d = ag
		e = cp
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cq {
		goto o
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cr
	if cr != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
o:
	cs = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cs {
		goto p
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ct
	if ct != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
p:
	cu = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = hX
	hY = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[16])))
	U = Fn929(m, hY, k+48)
	a = m.M
	if U != 0 {
		goto aU
	}
	i = af
	j = 6
	goto c
a:
	gD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gD {
		goto q
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gE
	if gE != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if d == 0 {
		goto h
	}
	gF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gF {
		goto h
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gG
	if gG != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	if e == 0 {
		i = af
		j = c
		goto c
	}
	gH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gH {
		i = af
		j = c
		goto c
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gI
	if gI != 0 {
		i = af
		j = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = af
	j = c
	goto c
f:
	f = a0
	c = a1
	d = a2
	e = 0
	goto a
b:
	a0 = g
	a1 = h
	a2 = 0
	goto f
aU:
	cv = 6
	hZ = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[15])))
	ah = Fn930(m, U, cw)
	a = m.M
	if ah == 0 {
		g = U
		h = cv
		goto b
	}
	cx = 0
	h0 = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[1])))
	h2 = m.Env.PyDict_SetItem(m, h1, cw, ah)
	a = m.M
	if h2 < cx {
		f = U
		c = cv
		d = ah
		e = cx
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cy {
		goto r
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cz
	if cz != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
r:
	cA = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cA {
		goto s
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cB
	if cB != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
s:
	h3 = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[17])))
	V = m.Env.PyList_New(m, int32(1))
	a = m.M
	if V == 0 {
		i = 1
		j = 8
		goto c
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	*(*int32)(unsafe.Add(a, uint32(h4))) = bp
	cC = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cC {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cC + 1
aV:
	bq = 0
	cD = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[1])))
	h6 = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[18])))
	h7 = m.Env.PyDict_SetItem(m, h5, h6, V)
	a = m.M
	if !(bq <= h7) {
		a0 = V
		a1 = 8
		a2 = bq
		goto f
	}
	cE = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cE {
		goto t
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cF
	if cF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
t:
	cG = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[17])))
	h9 = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[19])))
	b = Fn931(m, h8, h9)
	a = m.M
	if b == 0 {
		i = 1
		j = 11
		goto c
	}
	cH = 12
	an = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[20])))
	ib = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[19])))
	ic = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[1])))
	id = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[21])))
	n = Fn932(m, an+652976, ia, ib, ic, id)
	a = m.M
	if n == 0 {
		a0 = b
		a1 = cH
		a2 = bq
		goto f
	}
	ie = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, n)
	a = m.M
	ig = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = br
	cI = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < cI {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = cI + 1
aW:
	ih = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ii = m.G9
	ij = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[22])))
	if ih != ii {
		goto aX
	}
	ik = m.Env.PyDict_SetItem(m, b, cJ, n)
	a = m.M
	cK = ik
aY:
	cL = 0
	if cL <= cK {
		goto aZ
	}
	f = b
	c = cH
	d = n
	e = cL
	goto a
aX:
	il = m.Env.PyObject_SetItem(m, b, cJ, n)
	a = m.M
	cK = il
	goto aY
aZ:
	cM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cM {
		goto u
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cN
	if cN != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	cO = 24
	ao = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[23])))
	in = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[19])))
	io = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[1])))
	ip = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[24])))
	o = Fn932(m, ao+652992, im, in, io, ip)
	a = m.M
	if o == 0 {
		g = b
		h = cO
		goto b
	}
	iq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, o)
	a = m.M
	ir = *(*int32)(unsafe.Add(a, uint32(b)+4))
	is = m.G9
	it = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[25])))
	if ir != is {
		goto a0
	}
	iu = m.Env.PyDict_SetItem(m, b, cP, o)
	a = m.M
	cQ = iu
a1:
	cR = 0
	if cQ < cR {
		f = b
		c = cO
		d = o
		e = cR
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cS {
		goto v
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cT
	if cT != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	cU = 32
	ap = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[26])))
	ix = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[19])))
	iy = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[1])))
	iz = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[27])))
	p = Fn932(m, ap+653008, iw, ix, iy, iz)
	a = m.M
	if p == 0 {
		g = b
		h = cU
		goto b
	}
	iA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, p)
	a = m.M
	iB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iC = m.G9
	iD = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[28])))
	if iB != iC {
		goto a2
	}
	iE = m.Env.PyDict_SetItem(m, b, cV, p)
	a = m.M
	cW = iE
a3:
	cX = 0
	if cW < cX {
		f = b
		c = cU
		d = p
		e = cX
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cY {
		goto w
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cZ
	if cZ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	c0 = 35
	aq = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[29])))
	iH = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[19])))
	iI = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[1])))
	iJ = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[30])))
	q = Fn932(m, aq+653024, iG, iH, iI, iJ)
	a = m.M
	if q == 0 {
		g = b
		h = c0
		goto b
	}
	iK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, q)
	a = m.M
	iL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iM = m.G9
	iN = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[31])))
	if iL != iM {
		goto a4
	}
	iO = m.Env.PyDict_SetItem(m, b, c1, q)
	a = m.M
	c2 = iO
a5:
	c3 = 0
	if c2 < c3 {
		f = b
		c = c0
		d = q
		e = c3
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c4 {
		goto x
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c5
	if c5 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	c6 = 42
	ar = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[32])))
	iR = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[19])))
	iS = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[1])))
	iT = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[33])))
	r = Fn932(m, ar+653040, iQ, iR, iS, iT)
	a = m.M
	if r == 0 {
		g = b
		h = c6
		goto b
	}
	iU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, r)
	a = m.M
	iV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iW = m.G9
	iX = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[34])))
	if iV != iW {
		goto a6
	}
	iY = m.Env.PyDict_SetItem(m, b, c7, r)
	a = m.M
	c8 = iY
a7:
	c9 = 0
	if c8 < c9 {
		f = b
		c = c6
		d = r
		e = c9
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < da {
		goto y
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = db
	if db != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	dc = 45
	as = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[35])))
	i1 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[19])))
	i2 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[1])))
	i3 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[36])))
	s = Fn932(m, as+653056, i0, i1, i2, i3)
	a = m.M
	if s == 0 {
		g = b
		h = dc
		goto b
	}
	i4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, s)
	a = m.M
	i5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i6 = m.G9
	i7 = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[37])))
	if i5 != i6 {
		goto a8
	}
	i8 = m.Env.PyDict_SetItem(m, b, dd, s)
	a = m.M
	de = i8
a9:
	df = 0
	if de < df {
		f = b
		c = dc
		d = s
		e = df
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dg {
		goto z
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dh
	if dh != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
z:
	di = 48
	at = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[38])))
	jb = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[19])))
	jc = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[1])))
	jd = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[39])))
	t = Fn932(m, at+653072, ja, jb, jc, jd)
	a = m.M
	if t == 0 {
		g = b
		h = di
		goto b
	}
	je = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, t)
	a = m.M
	jf = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jg = m.G9
	jh = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[40])))
	if jf != jg {
		goto ba
	}
	ji = m.Env.PyDict_SetItem(m, b, dj, t)
	a = m.M
	dk = ji
bb:
	dl = 0
	if dk < dl {
		f = b
		c = di
		d = t
		e = dl
		goto a
	}
	dm = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dm {
		goto A
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dn
	if dn != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
A:
	do = 51
	au = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[41])))
	jl = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[19])))
	jm = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[1])))
	jn = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[42])))
	u = Fn932(m, au+653088, jk, jl, jm, jn)
	a = m.M
	if u == 0 {
		g = b
		h = do
		goto b
	}
	jo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, u)
	a = m.M
	jp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jq = m.G9
	jr = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[43])))
	if jp != jq {
		goto bc
	}
	js = m.Env.PyDict_SetItem(m, b, dp, u)
	a = m.M
	dq = js
bd:
	dr = 0
	if dq < dr {
		f = b
		c = do
		d = u
		e = dr
		goto a
	}
	ds = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ds {
		goto B
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dt
	if dt != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
B:
	du = 54
	av = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[44])))
	jv = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[19])))
	jw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[1])))
	jx = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[45])))
	v = Fn932(m, av+653104, ju, jv, jw, jx)
	a = m.M
	if v == 0 {
		g = b
		h = du
		goto b
	}
	jy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, v)
	a = m.M
	jz = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jA = m.G9
	jB = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[46])))
	if jz != jA {
		goto be
	}
	jC = m.Env.PyDict_SetItem(m, b, dv, v)
	a = m.M
	dw = jC
bf:
	dx = 0
	if dw < dx {
		f = b
		c = du
		d = v
		e = dx
		goto a
	}
	dy = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dy {
		goto C
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dz
	if dz != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
C:
	dA = 64
	aw = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[47])))
	jF = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[19])))
	jG = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[1])))
	jH = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[48])))
	w = Fn932(m, aw+653120, jE, jF, jG, jH)
	a = m.M
	if w == 0 {
		g = b
		h = dA
		goto b
	}
	jI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, w)
	a = m.M
	jJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jK = m.G9
	jL = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[49])))
	if jJ != jK {
		goto bg
	}
	jM = m.Env.PyDict_SetItem(m, b, dB, w)
	a = m.M
	dC = jM
bh:
	dD = 0
	if dC < dD {
		f = b
		c = dA
		d = w
		e = dD
		goto a
	}
	dE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dE {
		goto D
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dF
	if dF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
D:
	dG = 67
	ax = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[50])))
	jP = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[19])))
	jQ = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[1])))
	jR = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[51])))
	x = Fn932(m, ax+653136, jO, jP, jQ, jR)
	a = m.M
	if x == 0 {
		g = b
		h = dG
		goto b
	}
	jS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, x)
	a = m.M
	jT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jU = m.G9
	jV = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[52])))
	if jT != jU {
		goto bi
	}
	jW = m.Env.PyDict_SetItem(m, b, dH, x)
	a = m.M
	dI = jW
bj:
	dJ = 0
	if dI < dJ {
		f = b
		c = dG
		d = x
		e = dJ
		goto a
	}
	dK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dK {
		goto E
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dL
	if dL != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
E:
	dM = 70
	ay = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[53])))
	jZ = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[19])))
	j0 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[1])))
	j1 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[54])))
	y = Fn932(m, ay+653152, jY, jZ, j0, j1)
	a = m.M
	if y == 0 {
		g = b
		h = dM
		goto b
	}
	j2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, y)
	a = m.M
	j3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j4 = m.G9
	j5 = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[55])))
	if j3 != j4 {
		goto bk
	}
	j6 = m.Env.PyDict_SetItem(m, b, dN, y)
	a = m.M
	dO = j6
bl:
	dP = 0
	if dO < dP {
		f = b
		c = dM
		d = y
		e = dP
		goto a
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dQ {
		goto F
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dR
	if dR != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
F:
	dS = 74
	az = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[56])))
	j9 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[19])))
	ka = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[1])))
	kb = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[57])))
	z = Fn932(m, az+653168, j8, j9, ka, kb)
	a = m.M
	if z == 0 {
		g = b
		h = dS
		goto b
	}
	kc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, z)
	a = m.M
	kd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ke = m.G9
	kf = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[58])))
	if kd != ke {
		goto bm
	}
	kg = m.Env.PyDict_SetItem(m, b, dT, z)
	a = m.M
	dU = kg
bn:
	dV = 0
	if dU < dV {
		f = b
		c = dS
		d = z
		e = dV
		goto a
	}
	dW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dW {
		goto G
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dX
	if dX != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
G:
	dY = 78
	aA = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[59])))
	kj = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[19])))
	kk = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[1])))
	kl = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[60])))
	A = Fn932(m, aA+653184, ki, kj, kk, kl)
	a = m.M
	if A == 0 {
		g = b
		h = dY
		goto b
	}
	km = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, A)
	a = m.M
	kn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ko = m.G9
	kp = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[61])))
	if kn != ko {
		goto bo
	}
	kq = m.Env.PyDict_SetItem(m, b, dZ, A)
	a = m.M
	d0 = kq
bp:
	d1 = 0
	if d0 < d1 {
		f = b
		c = dY
		d = A
		e = d1
		goto a
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < d2 {
		goto H
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = d3
	if d3 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
H:
	ks = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[61])))
	d4 = m.Env.PyObject_GetItem(m, b, kt)
	a = m.M
	if d4 != 0 {
		W = d4
		goto I
	}
	ku = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	kv = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[61])))
	d5 = Fn933(m, kv)
	a = m.M
	if d5 != 0 {
		W = d5
		goto I
	}
	g = b
	h = 82
	goto b
a0:
	iv = m.Env.PyObject_SetItem(m, b, cP, o)
	a = m.M
	cQ = iv
	goto a1
a2:
	iF = m.Env.PyObject_SetItem(m, b, cV, p)
	a = m.M
	cW = iF
	goto a3
a4:
	iP = m.Env.PyObject_SetItem(m, b, c1, q)
	a = m.M
	c2 = iP
	goto a5
a6:
	iZ = m.Env.PyObject_SetItem(m, b, c7, r)
	a = m.M
	c8 = iZ
	goto a7
a8:
	i9 = m.Env.PyObject_SetItem(m, b, dd, s)
	a = m.M
	de = i9
	goto a9
ba:
	jj = m.Env.PyObject_SetItem(m, b, dj, t)
	a = m.M
	dk = jj
	goto bb
bc:
	jt = m.Env.PyObject_SetItem(m, b, dp, u)
	a = m.M
	dq = jt
	goto bd
be:
	jD = m.Env.PyObject_SetItem(m, b, dv, v)
	a = m.M
	dw = jD
	goto bf
bg:
	jN = m.Env.PyObject_SetItem(m, b, dB, w)
	a = m.M
	dC = jN
	goto bh
bi:
	jX = m.Env.PyObject_SetItem(m, b, dH, x)
	a = m.M
	dI = jX
	goto bj
bk:
	j7 = m.Env.PyObject_SetItem(m, b, dN, y)
	a = m.M
	dO = j7
	goto bl
bm:
	kh = m.Env.PyObject_SetItem(m, b, dT, z)
	a = m.M
	dU = kh
	goto bn
bo:
	kr = m.Env.PyObject_SetItem(m, b, dZ, A)
	a = m.M
	d0 = kr
	goto bp
I:
	kw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kx = m.G9
	ky = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[62])))
	if kw != kx {
		goto bq
	}
	kz = m.Env.PyDict_SetItem(m, b, d6, W)
	a = m.M
	d7 = kz
br:
	d8 = 0
	if d8 <= d7 {
		goto bs
	}
	f = b
	c = 82
	d = W
	e = d8
	goto a
bq:
	kA = m.Env.PyObject_SetItem(m, b, d6, W)
	a = m.M
	d7 = kA
	goto br
bs:
	d9 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < d9 {
		goto J
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ea
	if ea != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
J:
	eb = 84
	aB = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[63])))
	kC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[19])))
	kD = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[1])))
	kE = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[64])))
	B = Fn932(m, aB+653200, kB, kC, kD, kE)
	a = m.M
	if B == 0 {
		g = b
		h = eb
		goto b
	}
	kF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	kG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kH = m.G9
	kI = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[65])))
	if kG != kH {
		goto bt
	}
	kJ = m.Env.PyDict_SetItem(m, b, ec, B)
	a = m.M
	ed = kJ
bu:
	ee = 0
	if ed < ee {
		f = b
		c = eb
		d = B
		e = ee
		goto a
	}
	ef = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ef {
		goto K
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eg
	if eg != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
K:
	eh = 86
	aC = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[66])))
	kM = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[19])))
	kN = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[1])))
	kO = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[67])))
	C = Fn932(m, aC+653216, kL, kM, kN, kO)
	a = m.M
	if C == 0 {
		g = b
		h = eh
		goto b
	}
	kP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, C)
	a = m.M
	kQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kR = m.G9
	kS = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[68])))
	if kQ != kR {
		goto bv
	}
	kT = m.Env.PyDict_SetItem(m, b, ei, C)
	a = m.M
	ej = kT
bw:
	ek = 0
	if ej < ek {
		f = b
		c = eh
		d = C
		e = ek
		goto a
	}
	el = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < el {
		goto L
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = em
	if em != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
L:
	en = 93
	aD = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[69])))
	kW = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[19])))
	kX = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[1])))
	kY = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[70])))
	D = Fn932(m, aD+653232, kV, kW, kX, kY)
	a = m.M
	if D == 0 {
		g = b
		h = en
		goto b
	}
	kZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	k0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k1 = m.G9
	k2 = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[71])))
	if k0 != k1 {
		goto bx
	}
	k3 = m.Env.PyDict_SetItem(m, b, eo, D)
	a = m.M
	ep = k3
by:
	eq = 0
	if ep < eq {
		f = b
		c = en
		d = D
		e = eq
		goto a
	}
	er = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < er {
		goto M
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = es
	if es != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
M:
	k5 = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[71])))
	et = m.Env.PyObject_GetItem(m, b, k6)
	a = m.M
	if et != 0 {
		X = et
		goto N
	}
	k7 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[71])))
	eu = Fn933(m, k8)
	a = m.M
	if eu != 0 {
		X = eu
		goto N
	}
	g = b
	h = 95
	goto b
bt:
	kK = m.Env.PyObject_SetItem(m, b, ec, B)
	a = m.M
	ed = kK
	goto bu
bv:
	kU = m.Env.PyObject_SetItem(m, b, ei, C)
	a = m.M
	ej = kU
	goto bw
bx:
	k4 = m.Env.PyObject_SetItem(m, b, eo, D)
	a = m.M
	ep = k4
	goto by
N:
	k9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	la = m.G9
	lb = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[72])))
	if k9 != la {
		goto bz
	}
	lc = m.Env.PyDict_SetItem(m, b, ev, X)
	a = m.M
	ew = lc
bA:
	ex = 0
	if ex <= ew {
		goto bB
	}
	f = b
	c = 95
	d = X
	e = ex
	goto a
bz:
	ld = m.Env.PyObject_SetItem(m, b, ev, X)
	a = m.M
	ew = ld
	goto bA
bB:
	ey = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ey {
		goto O
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ez
	if ez != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
O:
	eA = 97
	aE = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[73])))
	lf = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[19])))
	lg = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[1])))
	lh = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[74])))
	E = Fn932(m, aE+653248, le, lf, lg, lh)
	a = m.M
	if E == 0 {
		g = b
		h = eA
		goto b
	}
	li = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, E)
	a = m.M
	lj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lk = m.G9
	ll = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[75])))
	if lj != lk {
		goto bC
	}
	lm = m.Env.PyDict_SetItem(m, b, eB, E)
	a = m.M
	eC = lm
bD:
	eD = 0
	if eC < eD {
		f = b
		c = eA
		d = E
		e = eD
		goto a
	}
	eE = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eE {
		goto P
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eF
	if eF != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
P:
	eG = 99
	aF = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[76])))
	lp = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[19])))
	lq = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[1])))
	lr = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[77])))
	F = Fn932(m, aF+653264, lo, lp, lq, lr)
	a = m.M
	if F == 0 {
		g = b
		h = eG
		goto b
	}
	ls = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, F)
	a = m.M
	lt = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lu = m.G9
	lv = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[78])))
	if lt != lu {
		goto bE
	}
	lw = m.Env.PyDict_SetItem(m, b, eH, F)
	a = m.M
	eI = lw
bF:
	eJ = 0
	if eI < eJ {
		f = b
		c = eG
		d = F
		e = eJ
		goto a
	}
	eK = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eK {
		goto Q
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eL
	if eL != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
Q:
	eM = 103
	aG = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[79])))
	lz = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[19])))
	lA = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[1])))
	lB = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[80])))
	G = Fn932(m, aG+653280, ly, lz, lA, lB)
	a = m.M
	if G == 0 {
		g = b
		h = eM
		goto b
	}
	lC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, G)
	a = m.M
	lD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lE = m.G9
	lF = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[81])))
	if lD != lE {
		goto bG
	}
	lG = m.Env.PyDict_SetItem(m, b, eN, G)
	a = m.M
	eO = lG
bH:
	eP = 0
	if eO < eP {
		f = b
		c = eM
		d = G
		e = eP
		goto a
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eQ {
		goto R
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eR
	if eR != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
R:
	lI = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[81])))
	eS = m.Env.PyObject_GetItem(m, b, lJ)
	a = m.M
	if eS != 0 {
		Y = eS
		goto S
	}
	lK = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	lL = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[81])))
	eT = Fn933(m, lL)
	a = m.M
	if eT != 0 {
		Y = eT
		goto S
	}
	g = b
	h = 105
	goto b
bC:
	ln = m.Env.PyObject_SetItem(m, b, eB, E)
	a = m.M
	eC = ln
	goto bD
bE:
	lx = m.Env.PyObject_SetItem(m, b, eH, F)
	a = m.M
	eI = lx
	goto bF
bG:
	lH = m.Env.PyObject_SetItem(m, b, eN, G)
	a = m.M
	eO = lH
	goto bH
S:
	lM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lN = m.G9
	lO = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[82])))
	if lM != lN {
		goto bI
	}
	lP = m.Env.PyDict_SetItem(m, b, eU, Y)
	a = m.M
	eV = lP
bJ:
	eW = 0
	if eW <= eV {
		goto bK
	}
	f = b
	c = 105
	d = Y
	e = eW
	goto a
bI:
	lQ = m.Env.PyObject_SetItem(m, b, eU, Y)
	a = m.M
	eV = lQ
	goto bJ
bK:
	eX = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eX {
		goto T
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eY
	if eY != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
T:
	eZ = 107
	aH = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[83])))
	lS = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[19])))
	lT = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[1])))
	lU = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[84])))
	H = Fn932(m, aH+653296, lR, lS, lT, lU)
	a = m.M
	if H == 0 {
		g = b
		h = eZ
		goto b
	}
	lV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, H)
	a = m.M
	lW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lX = m.G9
	lY = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[85])))
	if lW != lX {
		goto bL
	}
	lZ = m.Env.PyDict_SetItem(m, b, e0, H)
	a = m.M
	e1 = lZ
bM:
	e2 = 0
	if e1 < e2 {
		f = b
		c = eZ
		d = H
		e = e2
		goto a
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < e3 {
		goto U
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = e4
	if e4 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
U:
	e5 = 110
	aI = m.G1
	l2 = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[86])))
	l3 = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[19])))
	l4 = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[1])))
	l5 = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[87])))
	I = Fn932(m, aI+653312, l2, l3, l4, l5)
	a = m.M
	if I == 0 {
		g = b
		h = e5
		goto b
	}
	l6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, I)
	a = m.M
	l7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	l8 = m.G9
	l9 = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[88])))
	if l7 != l8 {
		goto bN
	}
	ma = m.Env.PyDict_SetItem(m, b, e6, I)
	a = m.M
	e7 = ma
bO:
	e8 = 0
	if e7 < e8 {
		f = b
		c = e5
		d = I
		e = e8
		goto a
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < e9 {
		goto V
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fa
	if fa != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
V:
	mc = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[88])))
	fb = m.Env.PyObject_GetItem(m, b, md)
	a = m.M
	if fb != 0 {
		Z = fb
		goto W
	}
	me = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	mf = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[88])))
	fc = Fn933(m, mf)
	a = m.M
	if fc != 0 {
		Z = fc
		goto W
	}
	g = b
	h = 112
	goto b
bL:
	l1 = m.Env.PyObject_SetItem(m, b, e0, H)
	a = m.M
	e1 = l1
	goto bM
bN:
	mb = m.Env.PyObject_SetItem(m, b, e6, I)
	a = m.M
	e7 = mb
	goto bO
W:
	mg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mh = m.G9
	mi = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[89])))
	if mg != mh {
		goto bP
	}
	mj = m.Env.PyDict_SetItem(m, b, fd, Z)
	a = m.M
	fe = mj
bQ:
	ff = 0
	if ff <= fe {
		goto bR
	}
	f = b
	c = 112
	d = Z
	e = ff
	goto a
bP:
	mk = m.Env.PyObject_SetItem(m, b, fd, Z)
	a = m.M
	fe = mk
	goto bQ
bR:
	fg = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fg {
		goto X
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fh
	if fh != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
X:
	fi = 114
	aJ = m.G1
	ml = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[90])))
	mm = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[19])))
	mn = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[1])))
	mo = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[91])))
	J = Fn932(m, aJ+653328, ml, mm, mn, mo)
	a = m.M
	if J == 0 {
		g = b
		h = fi
		goto b
	}
	mp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, J)
	a = m.M
	mq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mr = m.G9
	ms = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[92])))
	if mq != mr {
		goto bS
	}
	mt = m.Env.PyDict_SetItem(m, b, fj, J)
	a = m.M
	fk = mt
bT:
	fl = 0
	if fk < fl {
		f = b
		c = fi
		d = J
		e = fl
		goto a
	}
	fm = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fm {
		goto Y
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fn
	if fn != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Y:
	fo = 117
	aK = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[93])))
	mw = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[19])))
	mx = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[1])))
	my = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[94])))
	K = Fn932(m, aK+653344, mv, mw, mx, my)
	a = m.M
	if K == 0 {
		g = b
		h = fo
		goto b
	}
	mz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, K)
	a = m.M
	mA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mB = m.G9
	mC = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[95])))
	if mA != mB {
		goto bU
	}
	mD = m.Env.PyDict_SetItem(m, b, fp, K)
	a = m.M
	fq = mD
bV:
	fr = 0
	if fq < fr {
		f = b
		c = fo
		d = K
		e = fr
		goto a
	}
	fs = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fs {
		goto Z
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ft
	if ft != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
Z:
	fu = 122
	aL = m.G1
	mF = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[96])))
	mG = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[19])))
	mH = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[1])))
	mI = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[97])))
	L = Fn932(m, aL+653360, mF, mG, mH, mI)
	a = m.M
	if L == 0 {
		g = b
		h = fu
		goto b
	}
	mJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, L)
	a = m.M
	mK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mL = m.G9
	mM = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[98])))
	if mK != mL {
		goto bW
	}
	mN = m.Env.PyDict_SetItem(m, b, fv, L)
	a = m.M
	fw = mN
bX:
	fx = 0
	if fw < fx {
		f = b
		c = fu
		d = L
		e = fx
		goto a
	}
	fy = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fy {
		goto aa
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fz
	if fz != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aa:
	mP = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[98])))
	fA = m.Env.PyObject_GetItem(m, b, mQ)
	a = m.M
	if fA != 0 {
		aa = fA
		goto ab
	}
	mR = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	mS = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[98])))
	fB = Fn933(m, mS)
	a = m.M
	if fB != 0 {
		aa = fB
		goto ab
	}
	g = b
	h = 126
	goto b
bS:
	mu = m.Env.PyObject_SetItem(m, b, fj, J)
	a = m.M
	fk = mu
	goto bT
bU:
	mE = m.Env.PyObject_SetItem(m, b, fp, K)
	a = m.M
	fq = mE
	goto bV
bW:
	mO = m.Env.PyObject_SetItem(m, b, fv, L)
	a = m.M
	fw = mO
	goto bX
ab:
	mT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mU = m.G9
	mV = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[99])))
	if mT != mU {
		goto bY
	}
	mW = m.Env.PyDict_SetItem(m, b, fC, aa)
	a = m.M
	fD = mW
bZ:
	fE = 0
	if fE <= fD {
		goto b0
	}
	f = b
	c = 126
	d = aa
	e = fE
	goto a
bY:
	mX = m.Env.PyObject_SetItem(m, b, fC, aa)
	a = m.M
	fD = mX
	goto bZ
b0:
	fF = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fF {
		goto ac
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fG
	if fG != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ac:
	fH = 128
	aM = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[100])))
	mZ = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[19])))
	m0 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[1])))
	m1 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[101])))
	N = Fn932(m, aM+653376, mY, mZ, m0, m1)
	a = m.M
	if N == 0 {
		g = b
		h = fH
		goto b
	}
	m2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, N)
	a = m.M
	m3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m4 = m.G9
	m5 = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[102])))
	if m3 != m4 {
		goto b1
	}
	m6 = m.Env.PyDict_SetItem(m, b, fI, N)
	a = m.M
	fJ = m6
b2:
	fK = 0
	if fJ < fK {
		f = b
		c = fH
		d = N
		e = fK
		goto a
	}
	fL = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fL {
		goto ad
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fM
	if fM != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ad:
	fN = 130
	aN = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[103])))
	m9 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[19])))
	na = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[1])))
	nb = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[104])))
	O = Fn932(m, aN+653392, m8, m9, na, nb)
	a = m.M
	if O == 0 {
		g = b
		h = fN
		goto b
	}
	nc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, O)
	a = m.M
	nd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ne = m.G9
	nf = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[105])))
	if nd != ne {
		goto b3
	}
	ng = m.Env.PyDict_SetItem(m, b, fO, O)
	a = m.M
	fP = ng
b4:
	fQ = 0
	if fP < fQ {
		f = b
		c = fN
		d = O
		e = fQ
		goto a
	}
	fR = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fR {
		goto ae
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fS
	if fS != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ae:
	fT = 137
	aO = m.G1
	ni = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[106])))
	nj = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[19])))
	nk = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[1])))
	nl = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[107])))
	P = Fn932(m, aO+653408, ni, nj, nk, nl)
	a = m.M
	if P == 0 {
		g = b
		h = fT
		goto b
	}
	nm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	nn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	no = m.G9
	np = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[108])))
	if nn != no {
		goto b5
	}
	nq = m.Env.PyDict_SetItem(m, b, fU, P)
	a = m.M
	fV = nq
b6:
	fW = 0
	if fV < fW {
		f = b
		c = fT
		d = P
		e = fW
		goto a
	}
	fX = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fX {
		goto af
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fY
	if fY != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
af:
	ns = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[108])))
	fZ = m.Env.PyObject_GetItem(m, b, nt)
	a = m.M
	if fZ != 0 {
		ab = fZ
		goto ag
	}
	nu = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	nv = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[108])))
	f0 = Fn933(m, nv)
	a = m.M
	if f0 != 0 {
		ab = f0
		goto ag
	}
	g = b
	h = 139
	goto b
b1:
	m7 = m.Env.PyObject_SetItem(m, b, fI, N)
	a = m.M
	fJ = m7
	goto b2
b3:
	nh = m.Env.PyObject_SetItem(m, b, fO, O)
	a = m.M
	fP = nh
	goto b4
b5:
	nr = m.Env.PyObject_SetItem(m, b, fU, P)
	a = m.M
	fV = nr
	goto b6
ag:
	nw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nx = m.G9
	ny = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[109])))
	if nw != nx {
		goto b7
	}
	nz = m.Env.PyDict_SetItem(m, b, f1, ab)
	a = m.M
	f2 = nz
b8:
	f3 = 0
	if f3 <= f2 {
		goto b9
	}
	f = b
	c = 139
	d = ab
	e = f3
	goto a
b7:
	nA = m.Env.PyObject_SetItem(m, b, f1, ab)
	a = m.M
	f2 = nA
	goto b8
b9:
	f4 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < f4 {
		goto ah
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = f5
	if f5 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ah:
	f6 = 141
	aP = m.G1
	nB = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[110])))
	nC = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[19])))
	nD = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[1])))
	nE = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[111])))
	Q = Fn932(m, aP+653424, nB, nC, nD, nE)
	a = m.M
	if Q == 0 {
		g = b
		h = f6
		goto b
	}
	nF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Q)
	a = m.M
	nG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nH = m.G9
	nI = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[112])))
	if nG != nH {
		goto ca
	}
	nJ = m.Env.PyDict_SetItem(m, b, f7, Q)
	a = m.M
	f8 = nJ
cb:
	f9 = 0
	if f8 < f9 {
		f = b
		c = f6
		d = Q
		e = f9
		goto a
	}
	ga = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ga {
		goto ai
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gb
	if gb != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ai:
	gc = 144
	aQ = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[113])))
	nM = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[19])))
	nN = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[1])))
	nO = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[114])))
	R = Fn932(m, aQ+653440, nL, nM, nN, nO)
	a = m.M
	if R == 0 {
		g = b
		h = gc
		goto b
	}
	nP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	nQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nR = m.G9
	nS = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[115])))
	if nQ != nR {
		goto cc
	}
	nT = m.Env.PyDict_SetItem(m, b, gd, R)
	a = m.M
	ge = nT
cd:
	gf = 0
	if ge < gf {
		f = b
		c = gc
		d = R
		e = gf
		goto a
	}
	gg = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gg {
		goto aj
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gh
	if gh != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aj:
	bs = 147
	gi = 0
	nV = m.G1
	nW = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[15])))
	ai = Fn933(m, nW)
	a = m.M
	if ai != 0 {
		goto ce
	}
	f = b
	c = bs
	d = 0
	e = gi
	goto a
ca:
	nK = m.Env.PyObject_SetItem(m, b, f7, Q)
	a = m.M
	f8 = nK
	goto cb
cc:
	nU = m.Env.PyObject_SetItem(m, b, gd, R)
	a = m.M
	ge = nU
	goto cd
ce:
	ac = Fn934(m, ai)
	a = m.M
	if ac == 0 {
		f = b
		c = bs
		d = ai
		e = gi
		goto a
	}
	gj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gj {
		goto ak
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gk
	if gk != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ak:
	nX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nY = m.G9
	nZ = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[116])))
	if nX != nY {
		goto cf
	}
	n0 = m.Env.PyDict_SetItem(m, b, gl, ac)
	a = m.M
	gm = n0
cg:
	gn = 0
	if gn <= gm {
		goto ch
	}
	f = b
	c = bs
	d = gn
	e = ac
	goto a
cf:
	n1 = m.Env.PyObject_SetItem(m, b, gl, ac)
	a = m.M
	gm = n1
	goto cg
ch:
	gp = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gp {
		goto al
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gq
	if gq != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
al:
	gr = 11
	gs = m.G1
	n2 = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[17])))
	n3 = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[4])))
	ad = Fn935(m, n2, n3, b)
	a = m.M
	if ad == 0 {
		g = b
		h = gr
		goto b
	}
	n4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	gt = 0
	gu = m.G1
	n5 = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[1])))
	n6 = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[17])))
	n7 = m.Env.PyDict_SetItem(m, n5, n6, ad)
	a = m.M
	if n7 < gt {
		f = b
		c = gr
		d = gt
		e = ad
		goto a
	}
	gv = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gv {
		goto am
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gw
	if gw != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
am:
	gx = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < gx {
		goto an
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = gy
	if gy != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
an:
	aj = m.Env.PyDict_New(m)
	a = m.M
	if aj == 0 {
		goto d
	}
	gz = 0
	gA = m.G1
	n8 = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[1])))
	n9 = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[117])))
	oa = m.Env.PyDict_SetItem(m, n8, n9, aj)
	a = m.M
	if !(gz <= oa) {
		a0 = aj
		a1 = 1
		a2 = gz
		goto f
	}
	gB = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gB {
		goto e
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gC
	if gC != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	goto e
as:
	oi = m.Env.PyErr_Occurred(m)
	a = m.M
	if oi != 0 {
		goto e
	}
	oj = m.G1
	ok = m.G3
	ol = *(*int32)(unsafe.Add(a, uint32(ok)))
	m.Env.PyErr_SetString(m, ol, oj+14570)
	a = m.M
	goto e
au:
	gS = 0
	goto av
}
func Fn3654(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, wV, b, c, fw, wW, wX, fx, jn, wY, wZ, w0, w1, jo, w2, w3 int32
	var aI, jp, dn, jq, w4, w5, w6, jr, js, w7, w8, w9, fy, jt, xa, xb int32
	var xc, ca, xd, xe, xf, xg, do, ju, fz, jv, jw, fA, jx, xh, fB, xi int32
	var cb, jy, jz, xj, xk, xl, jA, fC, jB, jC, fD, jD, xm, xn, fE, xo int32
	var jE, xp, bc, xq, xr, jF, xs, jG, jH, jI, jJ, jK, jL, jM, jN, xt int32
	var bz, xu, xv, xw, xx, xy, jO, fF, fG, fH, jP, xz, xA, xB, jQ, xC int32
	var jR, xD, xE, jS, jT, jU, fI, fJ, fK, jV, jW, jX, jY, jZ, xF, j0 int32
	var j1, j2, dp, xG, xH, fL, fM, j3, j4, fN, fO, fP, j5, j6, dq, dr int32
	var j7, cc, xI, fQ, j8, j9, fR, ka, kb, ds, xJ, kc, xK, xL, xM, xN int32
	var aJ, kd, xO, ke, xP, kf, xQ, xR, fS, kg, kh, xS, ki, cd, xT, xU int32
	var xV, xW, kj, kk, kl, km, xX, xY, kn, bA, xZ, x0, ko, kp, bB, fT int32
	var x1, x2, bC, fU, kq, kr, fV, fW, fX, ks, kt, ce, dt, du, x3, x4 int32
	var x5, ku, kv, fY, kw, kx, ky, kz, kA, fZ, kB, kC, kD, x6, dv, f0 int32
	var f1, dw, N, f2, kE, kF, kG, x7, x8, f3, bD, kH, kI, f4, kJ, kK int32
	var x9, ya, yb, dx, kL, kM, kN, kO, kP, yc, yd, ye, kQ, kR, kS, cf int32
	var kT, kU, yf, yg, yh, yi, yj, f5, yk, kV, kW, f6, kX, kY, kZ, bE int32
	var yl, ym, k0, f7, f8, yn, f9, bd, yo, k1, ga, k2, gb, k3, yp, aK int32
	var k4, yq, gc, yr, cg, k5, k6, ys, yt, yu, gd, aL, yv, yw, dy, ge int32
	var k7, k8, k9, la, bF, lb, lc, ld, yx, yy, le, lf, gf, lg, lh, li int32
	var lj, lk, dz, ll, lm, ln, dA, lo, lp, lq, lr, ls, yz, be, yA, yB int32
	var yC, yD, yE, dB, lt, lu, lv, yF, lw, yG, yH, yI, yJ, yK, yL, yM int32
	var lx, yN, gg, yO, ch, ly, lz, yP, yQ, yR, lA, gh, dC, yS, yT, ad int32
	var yU, yV, ci, yW, lB, yX, lC, yY, yZ, gi, gj, lD, lE, y0, y1, bG int32
	var cj, lF, lG, gk, gl, lH, lI, aM, ck, dD, dE, y2, y3, y4, y5, y6 int32
	var cl, lJ, y7, lK, y8, gm, lL, lM, gn, lN, lO, lP, lQ, lR, lS, lT int32
	var gp, lU, lV, lW, lX, gq, dF, lY, lZ, gr, gs, l3, cm, l4, y9, za int32
	var l5, l6, gt, gu, l7, zb, l8, gv, dG, H, cn, zc, zd, l9, ze, gw int32
	var ma, gx, mb, mc, gy, gz, md, me, zf, zg, zh, gA, mf, mg, bH, aN int32
	var mh, gB, mi, mj, mk, zi, zj, gC, zk, bI, gD, ml, mm, gE, gF, mn int32
	var mo, zl, zm, zn, dH, mp, mq, mr, ms, zo, zp, zq, gG, mt, mu, mv int32
	var co, mw, mx, zr, zs, zt, zu, zv, dI, zw, my, mz, dJ, mA, mB, mC int32
	var dK, zx, mD, mE, mF, mG, mH, zy, gH, zz, cp, mI, mJ, zA, zB, zC int32
	var mK, an, zD, mL, zE, mM, zF, zG, gI, mN, mO, mP, dL, zH, zI, mQ int32
	var gJ, mR, mS, mT, zJ, cq, zK, mU, gK, aO, gL, mV, zL, mW, zM, mX int32
	var zN, zO, mY, mZ, m0, zP, gM, zQ, cr, m1, m2, zR, zS, zT, m3, ao int32
	var zU, m4, zV, m5, zW, zX, gN, m6, m7, m8, m9, zY, zZ, na, gO, nb int32
	var nc, nd, z0, z1, cs, z2, ne, gP, aP, gQ, nf, z3, ng, z4, z5, z6 int32
	var nh, ni, ct, gR, z7, gS, gT, gU, nj, z8, z9, bf, nk, cu, nl, dM int32
	var nm, Aa, Ab, gV, nn, no, Ac, Ad, np, Ae, nq, gW, nr, ns, bJ, Af int32
	var Ag, ap, cv, Ah, nt, Ai, nu, Aj, Ak, dN, gX, nv, nw, nx, Al, ny int32
	var gY, Am, nz, An, Ao, gZ, g0, cw, Ap, nA, g1, Aq, Ar, cx, As, nB int32
	var At, nC, Au, Av, cy, g2, nD, nE, nF, Aw, nG, g3, Ax, nH, Ay, Az int32
	var g4, cz, AA, g5, g6, AB, AC, g7, g8, nI, AD, g9, bg, AE, nJ, ha int32
	var nK, hb, nL, AF, nM, nN, nO, AG, hc, AH, cA, nP, nQ, AI, AJ, AK int32
	var nR, aq, AL, AM, hd, cB, nS, nT, he, hf, nU, nV, bh, dO, dP, nW int32
	var AN, AO, dQ, nX, nY, nZ, n0, hg, hh, AP, n1, n2, bi, AQ, n3, n4 int32
	var n5, aQ, n6, AR, n7, n8, n9, bj, oa, ob, oc, dR, AS, od, bk, AT int32
	var hi, dS, oe, of, og, oh, oi, oj, ok, ol, AU, cC, dT, om, on, hj int32
	var oo, op, oq, or, os, ot, AV, AW, AX, AY, AZ, A0, dU, ou, ov, hk int32
	var cD, hl, ow, ox, A1, hm, bl, A2, oy, hn, oz, ho, oA, A3, oB, oC int32
	var oD, dV, oE, A4, A5, bm, hp, oF, oG, A6, A7, hq, ar, hr, ae, hs int32
	var ht, hu, as, at, hv, hw, dW, bK, cE, cF, E, aR, I, A8, A9, O int32
	var oH, hx, oI, Ba, Bb, oJ, oK, hy, oL, Bc, oM, hz, oN, oO, cG, Bd int32
	var Be, Bf, Bg, hA, oP, oQ, oR, Bh, Bi, Bj, dX, oS, hB, oT, cH, hC int32
	var oU, oV, oW, oX, oY, hD, oZ, o0, hE, o1, Bk, hF, aS, Bl, o2, o3 int32
	var hG, o4, o5, Bm, o6, o7, Bn, Bo, Bp, o8, Bq, Br, hH, o9, pa, pb int32
	var pc, pd, pe, cI, cJ, pf, dY, pg, ph, dZ, Bs, pi, pj, pk, pl, Bt int32
	var hI, Bu, cK, pm, pn, Bv, Bw, Bx, po, au, By, Bz, hJ, cL, pp, pq int32
	var hK, hL, pr, ps, bn, d0, d1, pt, BA, BB, d2, pu, pv, pw, px, py int32
	var d3, pz, pA, bL, pB, BC, BD, BE, BF, BG, pC, pD, pE, BH, cM, pF int32
	var pG, pH, pI, BI, hM, BJ, cN, pJ, pK, BK, BL, BM, pL, hN, d4, BN int32
	var BO, hO, cO, pM, pN, hP, hQ, hR, pO, pP, aT, d5, d6, BP, BQ, BR int32
	var pQ, pR, hS, pS, pT, aU, bM, hT, BS, pU, pV, bo, BT, pW, pX, pY int32
	var aV, BU, pZ, p0, p1, bp, p2, p3, p4, d7, BV, hU, p5, BW, hV, cP int32
	var p6, p7, hW, hX, hY, p8, p9, aW, d8, d9, qa, BX, BY, qb, qc, hZ int32
	var qd, qe, qf, ea, qg, qh, h0, qi, qj, BZ, h1, bq, B0, qk, h2, ql int32
	var h3, qm, B1, eb, ec, ed, ee, qn, B2, qo, h4, B3, B4, qp, ef, qq int32
	var qr, B5, h5, qs, qt, h6, qu, qv, h7, qw, qx, B6, B7, B8, B9, eg int32
	var qy, qz, eh, qA, qB, qC, ei, qD, qE, qF, ej, qG, qH, qI, ek, qJ int32
	var qK, qL, qM, Ca, Cb, Cc, bN, Cd, qN, Ce, Cf, Cg, qO, Ch, Ci, Cj int32
	var Ck, K, qP, qQ, qR, qS, Cl, Cm, Cn, Co, Cp, h8, qT, qU, Cq, Cr int32
	var Cs, Ct, h9, el, qV, qW, qX, em, qY, qZ, q0, en, q1, q2, q3, eo int32
	var q4, q5, q6, q7, q8, q9, ra, Cu, rb, Cv, rc, Cw, Cx, Cy, rd, Cz int32
	var CA, CB, CC, av, re, rf, rg, rh, bO, CD, ia, CE, CF, CG, ri, rj int32
	var rk, rl, CH, CI, rm, rn, F, G, CJ, cQ, cR, cS, ro, rp, aw, bP int32
	var rq, ep, rr, rs, rt, eq, ru, rv, rw, er, rx, ry, rz, es, rA, rB int32
	var rC, rD, rE, rF, CK, CL, CM, et, CN, rG, CO, CP, CQ, rH, CR, CS int32
	var CT, CU, br, rI, rJ, ib, rK, rL, rM, rN, rO, rP, CV, rQ, CW, CX int32
	var CY, CZ, C0, rR, C1, af, cT, bQ, aX, aY, C2, C3, C4, C5, C6, ic int32
	var rS, rT, C7, C8, C9, Da, id, bR, ax, ay, rU, eu, rV, rW, rX, rY int32
	var ev, rZ, r0, ew, r1, r2, r3, ex, r4, r5, r6, ey, r7, r8, r9, sa int32
	var ez, sb, sc, sd, se, sf, sg, P, Db, sh, Dc, si, Dd, De, Df, sj int32
	var Dg, Dh, Di, Dj, bs, sk, sl, sm, sn, so, sp, Dk, Dl, Dm, Dn, eA int32
	var sq, sr, cU, ss, st, o, p, d, l, Do, Dp, eB, su, Dq, bS, sv int32
	var sw, sx, ie, Dr, Ds, eC, sy, sz, Dt, Du, cV, Dv, Dw, ig, cW, sA int32
	var sB, ih, ii, ij, sC, sD, eD, cX, eE, Dx, Dy, Dz, DA, DB, ik, sE int32
	var sF, sG, eF, sH, sI, sJ, eG, sK, sL, sM, eH, sN, sO, sP, DC, bT int32
	var bU, DD, il, DE, sQ, DF, im, DG, DH, DI, DJ, DK, DL, DM, DN, cY int32
	var DO, sR, sS, DP, DQ, DR, sT, DS, sU, ag, sV, sW, cZ, DT, DU, DV int32
	var DW, sX, sY, sZ, c0, DX, DY, DZ, D0, s0, s1, s2, c1, D1, D2, D3 int32
	var D4, s3, s4, s5, D5, in, bt, D6, s6, io, s7, ip, s8, D7, Q, R int32
	var S, s9, ta, D8, iq, D9, c2, tb, tc, Ea, Eb, Ec, ir, eI, Ed, td int32
	var Ee, te, Ef, Eg, ah, eJ, is, tf, tg, c3, Eh, Ei, Ej, Ek, th, El int32
	var it, ti, Em, tj, tk, iu, tl, En, tm, bV, Eo, Ep, iv, tn, to, eK int32
	var Eq, bW, iw, tp, tq, Er, Es, ix, bX, tr, ts, iy, iz, tt, tu, eL int32
	var bu, eM, Et, Eu, Ev, Ew, Ex, Ey, Ez, aZ, tv, EA, eN, tw, tx, iA int32
	var ty, tz, tA, tB, tC, tD, tE, tF, tG, iB, tH, tI, EB, eO, tJ, tK int32
	var bY, iC, iD, a0, bZ, iE, b0, tL, tM, eP, tN, tO, tP, tQ, tR, tS int32
	var iF, iG, iH, iI, iJ, iK, iL, w, x, j, J, z, T, A, B, eQ int32
	var tT, tU, tV, eR, tW, tX, tY, eS, tZ, t0, t1, eT, t2, t3, t4, eU int32
	var t5, t6, t7, t8, EC, bv, a1, ED, t9, EE, EF, EG, EH, EI, iM, ua int32
	var iN, ub, EJ, uc, iO, ud, EK, EL, iP, eV, ue, EM, iQ, EN, c4, uf int32
	var ug, EO, EP, EQ, uh, iR, iS, iT, iU, iV, iW, az, ER, ES, iX, iY int32
	var ui, uj, uk, ul, c5, um, un, ET, EU, EV, eW, uo, up, uq, ur, us int32
	var ut, uu, iZ, uv, uw, i0, ux, uy, EW, EX, uz, uA, b1, uB, bw, uC int32
	var c6, uD, uE, eX, EY, EZ, eY, uF, uG, uH, uI, uJ, uK, i1, E0, E1 int32
	var E2, U, L, V, W, X, a2, Y, uL, eZ, uM, uN, uO, uP, c7, uQ int32
	var uR, e0, e1, E3, E4, E5, E6, E7, E8, uS, uT, E9, i2, uU, uV, s int32
	var t, r, u, v, uW, e2, e3, e4, e5, e6, e7, uX, uY, aA, aB, Z int32
	var aC, aD, uZ, e8, u0, u1, C, D, k, q, aE, u2, e9, u3, u4, u5 int32
	var fa, u6, u7, u8, fb, u9, va, vb, vc, Fa, bx, a3, Fb, vd, Fc, Fd int32
	var Fe, Ff, Fg, i3, ve, vf, i4, Fh, vg, i5, vh, Fi, Fj, i6, vi, Fk int32
	var Fl, vj, Fm, i7, Fn, c8, vk, vl, Fo, Fp, Fq, i8, a4, Fr, Fs, fc int32
	var i9, vm, vn, vo, vp, b2, c9, vq, vr, Ft, Fu, vs, vt, vu, vv, vw int32
	var vx, da, vy, vz, vA, ja, vB, vC, jb, jc, aF, jd, vD, b3, fd, fe int32
	var Fv, Fw, ff, vE, vF, vG, vH, vI, vJ, vK, vL, vM, vN, vO, vP, vQ int32
	var a5, a6, aa, a7, a8, Fx, Fy, Fz, FA, FB, FC, FD, FE, FF, je, vR int32
	var n, vS, db, vT, dc, vU, vV, fg, vW, vX, vY, vZ, v0, v1, a9, fh int32
	var fi, v2, v3, v4, fj, v5, v6, fk, fl, v7, v8, jf, v9, aG, FG, wa int32
	var wb, wc, jg, wd, dd, we, jh, wf, b4, b5, ji, FH, b6, b7, FI, jj int32
	var FJ, wg, FK, jk, FL, FM, FN, FO, FP, FQ, FR, FS, de, FT, wh, wi int32
	var FU, FV, FW, wj, FX, wk, ai, FY, fm, FZ, F0, wl, wm, wn, wo, fn int32
	var wp, wq, wr, ws, wt, wu, b8, fo, fp, F1, F2, fq, wv, ww, wx, wy int32
	var wz, wA, fr, f, g, e, h, i, wB, df, dg, dh, di, dj, dk, wC int32
	var wD, aj, ak, ab, al, am, fs, wE, wF, b9, dl, aH, ba, dm, ft, wG int32
	var wH, wI, wJ, fu, wK, wL, fv, wM, wN, F3, wO, bb, by, ac, F4, wP int32
	var wQ int32
	var wR, jl, jm, wS, wT, wU int64
	_, _, _, _, _, _, _, _, _, _ = ye, yh, zq, zt, Bg, Bj, Bp, EZ, Fw, F2
	y = 0
	wV = m.G0
	b = wV - 176
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = y
	fw = b + 116
	wW = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch wW {
	case 0:
		goto dN
	case 1:
		goto dO
	case 2:
		goto dP
	case 3:
		goto dQ
	case 4:
		goto dR
	case 5:
		goto dS
	case 6:
		goto dT
	case 7:
		goto dU
	case 8:
		goto dV
	case 9:
		goto dW
	default:
		wP = b
		wQ = y
	}
dX:
	m.G0 = wP + 176
	return wQ
d:
	F4 = *(*int32)(unsafe.Add(a, uint32(ac)+172))
	wP = ac
	wQ = F4
	goto dX
g:
	*(*int32)(unsafe.Add(a, uint32(bb)+56)) = -1
	Fn3450(m, bb)
	a = m.M
	ac = by
	goto d
p:
	ft = *(*int32)(unsafe.Add(a, uint32(aH)+160))
	if ft == 0 {
		goto E
	}
	wG = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < wG {
		goto E
	}
	wH = wG + -1
	*(*int32)(unsafe.Add(a, uint32(ft))) = wH
	if wH != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ft)
	a = m.M
E:
	if ba == 0 {
		goto F
	}
	wI = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < wI {
		goto F
	}
	wJ = wI + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = wJ
	if wJ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
F:
	fu = *(*int32)(unsafe.Add(a, uint32(aH)+156))
	if fu == 0 {
		goto G
	}
	wK = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < wK {
		goto G
	}
	wL = wK + -1
	*(*int32)(unsafe.Add(a, uint32(fu))) = wL
	if wL != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, fu)
	a = m.M
G:
	fv = *(*int32)(unsafe.Add(a, uint32(aH)+140))
	if fv == 0 {
		goto H
	}
	wM = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < wM {
		goto H
	}
	wN = wM + -1
	*(*int32)(unsafe.Add(a, uint32(fv))) = wN
	if wN != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, fv)
	a = m.M
H:
	F3 = *(*int32)(unsafe.Add(a, uint32(dl)+88))
	if F3 == 0 {
		bb = b9
		by = aH
		goto g
	}
	wO = m.G1
	Fn3644(m)
	a = m.M
	Fn3437(m, wO+44857, dm, wO+1025)
	a = m.M
	bb = b9
	by = aH
	goto g
h:
	fs = *(*int32)(unsafe.Add(a, uint32(ab)+164))
	if fs == 0 {
		b9 = aj
		dl = ak
		aH = ab
		ba = al
		dm = am
		goto p
	}
	wE = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < wE {
		b9 = aj
		dl = ak
		aH = ab
		ba = al
		dm = am
		goto p
	}
	wF = wE + -1
	*(*int32)(unsafe.Add(a, uint32(fs))) = wF
	if wF != 0 {
		b9 = aj
		dl = ak
		aH = ab
		ba = al
		dm = am
		goto p
	}
	m.Env.X_Py_Dealloc(m, fs)
	a = m.M
	b9 = aj
	dl = ak
	aH = ab
	ba = al
	dm = am
	goto p
I:
	wC = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < wC {
		aj = df
		ak = dg
		ab = di
		al = dj
		am = dk
		goto h
	}
	wD = wC + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = wD
	if wD != 0 {
		aj = df
		ak = dg
		ab = di
		al = dj
		am = dk
		goto h
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
	aj = df
	ak = dg
	ab = di
	al = dj
	am = dk
	goto h
a:
	wB = *(*int32)(unsafe.Add(a, uint32(e)+168))
	if wB == 0 {
		aj = f
		ak = g
		ab = e
		al = h
		am = i
		goto h
	}
	df = f
	dg = g
	dh = wB
	di = e
	dj = h
	dk = i
	goto I
bJ:
	vV = *(*int32)(unsafe.Add(a, uint32(vR)+92))
	fg = *(*int32)(unsafe.Add(a, uint32(vV)))
	*(*int32)(unsafe.Add(a, uint32(vV))) = vU
	if fg == 0 {
		goto J
	}
	vW = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < vW {
		goto J
	}
	vX = vW + -1
	*(*int32)(unsafe.Add(a, uint32(fg))) = vX
	if vX != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, fg)
	a = m.M
J:
	if dc == 0 {
		goto K
	}
	vY = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < vY {
		goto K
	}
	vZ = vY + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = vZ
	if vZ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
K:
	if db == 0 {
		goto L
	}
	v0 = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < v0 {
		goto L
	}
	v1 = v0 + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = v1
	if v1 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
L:
	a9 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fh = 0
	*(*int32)(unsafe.Add(a, uint32(n)+148)) = fh
	*(*int32)(unsafe.Add(a, uint32(n)+152)) = fh
	*(*int32)(unsafe.Add(a, uint32(n)+144)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(n)+168))
	if fi == fh {
		goto M
	}
	v2 = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < v2 {
		goto M
	}
	v3 = v2 + -1
	*(*int32)(unsafe.Add(a, uint32(fi))) = v3
	if v3 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, fi)
	a = m.M
M:
	v4 = 0
	*(*int32)(unsafe.Add(a, uint32(n)+168)) = v4
	fj = *(*int32)(unsafe.Add(a, uint32(n)+156))
	if fj == v4 {
		goto N
	}
	v5 = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < v5 {
		goto N
	}
	v6 = v5 + -1
	*(*int32)(unsafe.Add(a, uint32(fj))) = v6
	if v6 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, fj)
	a = m.M
N:
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(n)+140)) = fk
	*(*int32)(unsafe.Add(a, uint32(n)+156)) = fk
	*(*int32)(unsafe.Add(a, uint32(n)+164)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(n)+160))
	if fl == fk {
		goto O
	}
	v7 = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < v7 {
		goto O
	}
	v8 = v7 + -1
	*(*int32)(unsafe.Add(a, uint32(fl))) = v8
	if v8 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, fl)
	a = m.M
O:
	jf = 0
	*(*int32)(unsafe.Add(a, uint32(n)+160)) = jf
	v9 = *(*int32)(unsafe.Add(a, uint32(a9)+92))
	aG = *(*int32)(unsafe.Add(a, uint32(v9)))
	*(*int32)(unsafe.Add(a, uint32(v9))) = jf
	if aG == jf {
		goto dY
	}
	FG = m.G5
	if aG != FG {
		goto dZ
	}
dY:
	wa = 0
	if aG == wa {
		goto P
	}
	wb = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < wb {
		goto P
	}
	wc = wb + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = wc
	if wc != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
P:
	wf = 0
	b4 = wf
	b5 = wf
	ji = wa
d0:
	Fn3634(m, a9, n+152, n+148, n+144)
	a = m.M
	FH = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(vS)+68))
	b7 = *(*int32)(unsafe.Add(a, uint32(FH)+uint32(_consts[118])))
	if b7 == 0 {
		goto bK
	}
	FI = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(FI)+uint32(_consts[119])))
	if jj == 4 {
		goto d1
	}
	switch jj + -128 {
	case 0:
		goto d2
	case 1:
		goto bK
	case 2:
		goto d3
	default:
	}
	switch jj + -1 {
	case 0:
		goto d4
	default:
	case 2:
		goto d5
	}
bK:
	FS = m.G0
	de = FS - 16
	m.G0 = de
	FT = m.G1
	wh = *(*int32)(unsafe.Add(a, uint32(FT)+uint32(_consts[120])))
	if wh != 0 {
		wj = wh
		goto d6
	}
	wi = 0
	FU = Fn3668(m)
	a = m.M
	if FU < wi {
		wk = wi
		goto d7
	}
	FV = m.G1
	FW = *(*int32)(unsafe.Add(a, uint32(FV)+uint32(_consts[120])))
	wj = FW
d6:
	*(*int32)(unsafe.Add(a, uint32(de)+12)) = b6
	*(*int32)(unsafe.Add(a, uint32(de)+8)) = 0
	FX = Fn3427(m, wj, de+12, -2147483647)
	a = m.M
	wk = FX
d7:
	m.G0 = de + 16
	ai = wk
q:
	*(*int32)(unsafe.Add(a, uint32(n)+160)) = ai
	if ai != 0 {
		goto d8
	}
	Fn3640(m, a9, b5, ji, b4)
	a = m.M
	FY = *(*int32)(unsafe.Add(a, uint32(n)+152))
	Fn3393(m, FY)
	a = m.M
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(n)+152)) = fm
	FZ = *(*int32)(unsafe.Add(a, uint32(n)+148))
	Fn3393(m, FZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+148)) = fm
	F0 = *(*int32)(unsafe.Add(a, uint32(n)+144))
	Fn3393(m, F0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+144)) = fm
	f = je
	g = a9
	e = n
	h = fm
	i = 272
	goto a
d9:
	FA = *(*int32)(unsafe.Add(a, uint32(k)+168))
	*(*int32)(unsafe.Add(a, uint32(q)+124)) = FA
	FB = *(*int32)(unsafe.Add(a, uint32(k)+160))
	*(*int32)(unsafe.Add(a, uint32(q)+128)) = FB
	FC = *(*int32)(unsafe.Add(a, uint32(k)+156))
	*(*int32)(unsafe.Add(a, uint32(q)+132)) = FC
	FD = *(*int32)(unsafe.Add(a, uint32(k)+152))
	*(*int32)(unsafe.Add(a, uint32(q)+136)) = FD
	FE = *(*int32)(unsafe.Add(a, uint32(k)+148))
	*(*int32)(unsafe.Add(a, uint32(q)+140)) = FE
	FF = *(*int32)(unsafe.Add(a, uint32(k)+144))
	*(*int32)(unsafe.Add(a, uint32(q)+148)) = FF
	*(*int32)(unsafe.Add(a, uint32(C)+56)) = 7
	ac = k
	goto d
e:
	Fx = *(*int32)(unsafe.Add(a, uint32(aa)+152))
	Fy = *(*int32)(unsafe.Add(a, uint32(aa)+148))
	Fz = *(*int32)(unsafe.Add(a, uint32(aa)+144))
	je = a5
	vR = a6
	n = aa
	vS = a7
	db = Fx
	vT = a8
	dc = Fz
	vU = Fy
	goto bJ
bL:
	*(*int32)(unsafe.Add(a, uint32(vP))) = 0
	a5 = vL
	a6 = vM
	aa = vN
	a7 = vO
	a8 = vQ
	goto e
Q:
	vD = m.Env.PyThreadState_Get(m)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(aF)+160))
	fd = *(*int32)(unsafe.Add(a, uint32(aF)+156))
	fe = *(*int32)(unsafe.Add(a, uint32(aF)+168))
	if fe == 0 {
		goto bM
	}
	Fv = *(*int32)(unsafe.Add(a, uint32(fe)+20))
	if Fv == b3 {
		goto bM
	}
	Fw = m.Env.PyException_SetTraceback(m, fe, b3)
	a = m.M
bM:
	ff = *(*int32)(unsafe.Add(a, uint32(vD)+88))
	*(*int32)(unsafe.Add(a, uint32(vD)+88)) = fe
	if ff == 0 {
		goto R
	}
	vE = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < vE {
		goto R
	}
	vF = vE + -1
	*(*int32)(unsafe.Add(a, uint32(ff))) = vF
	if vF != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ff)
	a = m.M
R:
	if fd == 0 {
		goto S
	}
	vG = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < vG {
		goto S
	}
	vH = vG + -1
	*(*int32)(unsafe.Add(a, uint32(fd))) = vH
	if vH != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, fd)
	a = m.M
S:
	if b3 == 0 {
		goto T
	}
	vI = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < vI {
		goto T
	}
	vJ = vI + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = vJ
	if vJ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
T:
	vK = 0
	*(*int32)(unsafe.Add(a, uint32(aF)+168)) = vK
	*(*int32)(unsafe.Add(a, uint32(aF)+156)) = vK
	vL = jb
	vM = jc
	vN = aF
	vO = jd
	vP = aF + 160
	vQ = 270
	goto bL
r:
	u2 = 0
	*(*int32)(unsafe.Add(a, uint32(k)+156)) = u2
	e9 = *(*int32)(unsafe.Add(a, uint32(k)+140))
	if e9 == u2 {
		goto U
	}
	u3 = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < u3 {
		goto U
	}
	u4 = u3 + -1
	*(*int32)(unsafe.Add(a, uint32(e9))) = u4
	if u4 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, e9)
	a = m.M
U:
	u5 = 0
	*(*int32)(unsafe.Add(a, uint32(k)+140)) = u5
	fa = *(*int32)(unsafe.Add(a, uint32(k)+164))
	if fa == u5 {
		goto V
	}
	u6 = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < u6 {
		goto V
	}
	u7 = u6 + -1
	*(*int32)(unsafe.Add(a, uint32(fa))) = u7
	if u7 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, fa)
	a = m.M
V:
	u8 = 0
	*(*int32)(unsafe.Add(a, uint32(k)+164)) = u8
	fb = *(*int32)(unsafe.Add(a, uint32(k)+160))
	if fb == u8 {
		goto W
	}
	u9 = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < u9 {
		goto W
	}
	va = u9 + -1
	*(*int32)(unsafe.Add(a, uint32(fb))) = va
	if va != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, fb)
	a = m.M
W:
	vb = 0
	*(*int32)(unsafe.Add(a, uint32(k)+160)) = vb
	vc = *(*int32)(unsafe.Add(a, uint32(D)+88))
	Fa = m.G70
	if vc == vb {
		a5 = C
		a6 = D
		aa = k
		a7 = q
		a8 = aE
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, uint32(vc)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(Fa)))
	if bx == a3 {
		goto X
	}
	Fb = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	vd = *(*int32)(unsafe.Add(a, uint32(Fb)+84))
	if vd&67108864 == 0 {
		goto ea
	}
	Fc = Fn3633(m, bx, a3)
	a = m.M
	i6 = Fc
bN:
	if i6 == 0 {
		a5 = C
		a6 = D
		aa = k
		a7 = q
		a8 = aE
		goto e
	}
X:
	vi = m.G1
	Fn3437(m, vi+44790, aE, vi+1025)
	a = m.M
	Fn3634(m, D, k+156, k+168, k+160)
	a = m.M
	Fk = *(*int32)(unsafe.Add(a, uint32(q)+36))
	Fl = m.G5
	if Fk == Fl {
		jb = C
		jc = D
		aF = k
		jd = q
		goto Q
	}
	vj = m.G1
	Fm = *(*int32)(unsafe.Add(a, uint32(vj)+uint32(_consts[121])))
	i7 = *(*int32)(unsafe.Add(a, uint32(vj)+uint32(_consts[122])))
	Fn = *(*int32)(unsafe.Add(a, uint32(i7)+12))
	c8 = m.Env.X_PyDict_GetItem_KnownHash(m, Fm, i7, Fn)
	a = m.M
	if c8 == 0 {
		goto eb
	}
	vk = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < vk {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = vk + 1
ec:
	*(*int32)(unsafe.Add(a, uint32(k)+140)) = c8
	a4 = c8
ed:
	Fr = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	Fs = m.G43
	if Fr == Fs {
		goto ee
	}
	b2 = 0
	c9 = a4
	vq = k + 116
	vr = -2147483647
ef:
	*(*int32)(unsafe.Add(a, uint32(k)+112)) = b2
	Ft = *(*int32)(unsafe.Add(a, uint32(q)+36))
	*(*int32)(unsafe.Add(a, uint32(k)+116)) = Ft
	Fu = Fn3427(m, c9, vq, vr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+164)) = Fu
	if b2 == 0 {
		goto Y
	}
	vs = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < vs {
		goto Y
	}
	vt = vs + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = vt
	if vt != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
Y:
	vu = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < vu {
		goto bO
	}
	vv = vu + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = vv
	if vv != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
bO:
	vw = 0
	*(*int32)(unsafe.Add(a, uint32(k)+140)) = vw
	vx = 268
	da = *(*int32)(unsafe.Add(a, uint32(k)+164))
	if da == vw {
		a5 = C
		a6 = D
		aa = k
		a7 = q
		a8 = vx
		goto e
	}
	vy = Fn3655(m, C, da, k+172)
	a = m.M
	vz = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < vz {
		goto bP
	}
	vA = vz + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = vA
	if vA != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
bP:
	*(*int32)(unsafe.Add(a, uint32(k)+164)) = 0
	if vy == 1 {
		goto d9
	}
	if vy != 0 {
		a5 = C
		a6 = D
		aa = k
		a7 = q
		a8 = vx
		goto e
	}
	ja = *(*int32)(unsafe.Add(a, uint32(k)+172))
	vB = *(*int32)(unsafe.Add(a, uint32(ja)))
	if 1073741823 < vB {
		goto bQ
	}
	vC = vB + -1
	*(*int32)(unsafe.Add(a, uint32(ja))) = vC
	if vC != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, ja)
	a = m.M
bQ:
	*(*int32)(unsafe.Add(a, uint32(k)+172)) = 0
	jb = C
	jc = D
	aF = k
	jd = q
	goto Q
k:
	uZ = 0
	*(*int32)(unsafe.Add(a, uint32(Z)+168)) = uZ
	e8 = *(*int32)(unsafe.Add(a, uint32(Z)+156))
	if e8 == uZ {
		C = aA
		D = aB
		k = Z
		q = aC
		aE = aD
		goto r
	}
	u0 = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < u0 {
		C = aA
		D = aB
		k = Z
		q = aC
		aE = aD
		goto r
	}
	u1 = u0 + -1
	*(*int32)(unsafe.Add(a, uint32(e8))) = u1
	if u1 != 0 {
		C = aA
		D = aB
		k = Z
		q = aC
		aE = aD
		goto r
	}
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
	C = aA
	D = aB
	k = Z
	q = aC
	aE = aD
	goto r
bR:
	uX = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < uX {
		aA = e2
		aB = e3
		Z = e4
		aC = e5
		aD = e7
		goto k
	}
	uY = uX + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = uY
	if uY != 0 {
		aA = e2
		aB = e3
		Z = e4
		aC = e5
		aD = e7
		goto k
	}
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
	aA = e2
	aB = e3
	Z = e4
	aC = e5
	aD = e7
	goto k
b:
	uW = *(*int32)(unsafe.Add(a, uint32(r)+168))
	if uW == 0 {
		aA = s
		aB = t
		Z = r
		aC = u
		aD = v
		goto k
	}
	e2 = s
	e3 = t
	e4 = r
	e5 = u
	e6 = uW
	e7 = v
	goto bR
x:
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = e0
	e1 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = e1
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = e1
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = e1
	E3 = m.G1
	E4 = *(*int32)(unsafe.Add(a, uint32(E3)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = E4
	E5 = m.G67
	E6 = *(*int32)(unsafe.Add(a, uint32(E5)))
	E7 = Fn3427(m, E6, d+116, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = E7
	E8 = *(*int32)(unsafe.Add(a, uint32(d)+168))
	Fn3393(m, E8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = e1
	uS = *(*int32)(unsafe.Add(a, uint32(d)+156))
	if uS != 0 {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = 0
	C = o
	D = p
	k = d
	q = l
	aE = 265
	goto r
f:
	uL = *(*int32)(unsafe.Add(a, uint32(L)+92))
	eZ = *(*int32)(unsafe.Add(a, uint32(uL)))
	*(*int32)(unsafe.Add(a, uint32(uL))) = a2
	if eZ == 0 {
		goto Z
	}
	uM = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < uM {
		goto Z
	}
	uN = uM + -1
	*(*int32)(unsafe.Add(a, uint32(eZ))) = uN
	if uN != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, eZ)
	a = m.M
Z:
	if W == 0 {
		goto aa
	}
	uO = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < uO {
		goto aa
	}
	uP = uO + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = uP
	if uP != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aa:
	c7 = 0
	if Y == c7 {
		f = U
		g = L
		e = V
		h = c7
		i = X
		goto a
	}
	uQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < uQ {
		f = U
		g = L
		e = V
		h = c7
		i = X
		goto a
	}
	uR = uQ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = uR
	if uR != 0 {
		f = U
		g = L
		e = V
		h = c7
		i = X
		goto a
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	f = U
	g = L
	e = V
	h = c7
	i = X
	goto a
eh:
	E0 = *(*int32)(unsafe.Add(a, uint32(j)+164))
	*(*int32)(unsafe.Add(a, uint32(J)+124)) = E0
	E1 = *(*int32)(unsafe.Add(a, uint32(j)+160))
	*(*int32)(unsafe.Add(a, uint32(J)+128)) = E1
	*(*int32)(unsafe.Add(a, uint32(J)+148)) = A
	*(*int32)(unsafe.Add(a, uint32(J)+140)) = z
	*(*int32)(unsafe.Add(a, uint32(J)+136)) = B
	E2 = *(*int32)(unsafe.Add(a, uint32(j)+140))
	*(*int32)(unsafe.Add(a, uint32(J)+132)) = E2
	*(*int32)(unsafe.Add(a, uint32(w)+56)) = 9
	ac = j
	goto d
bS:
	uE = m.Env.PyThreadState_Get(m)
	a = m.M
	eX = *(*int32)(unsafe.Add(a, uint32(b1)+160))
	if c6 == 0 {
		goto bT
	}
	EY = *(*int32)(unsafe.Add(a, uint32(c6)+20))
	if EY == bw {
		goto bT
	}
	EZ = m.Env.PyException_SetTraceback(m, c6, bw)
	a = m.M
bT:
	eY = *(*int32)(unsafe.Add(a, uint32(uE)+88))
	*(*int32)(unsafe.Add(a, uint32(uE)+88)) = c6
	if eY == 0 {
		goto ab
	}
	uF = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < uF {
		goto ab
	}
	uG = uF + -1
	*(*int32)(unsafe.Add(a, uint32(eY))) = uG
	if uG != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, eY)
	a = m.M
ab:
	if eX == 0 {
		goto ac
	}
	uH = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < uH {
		goto ac
	}
	uI = uH + -1
	*(*int32)(unsafe.Add(a, uint32(eX))) = uI
	if uI != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
ac:
	if bw == 0 {
		goto ad
	}
	uJ = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < uJ {
		goto ad
	}
	uK = uJ + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = uK
	if uK != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
ad:
	i1 = 0
	*(*int32)(unsafe.Add(a, uint32(b1)+164)) = i1
	*(*int32)(unsafe.Add(a, uint32(b1)+160)) = i1
	*(*int32)(unsafe.Add(a, uint32(b1)+140)) = i1
	U = uz
	L = uA
	V = b1
	W = uB
	X = 285
	a2 = uC
	Y = uD
	goto f
ae:
	ER = *(*int32)(unsafe.Add(a, uint32(az)+4))
	ES = m.G43
	if ER == ES {
		goto ei
	}
	c5 = az
	um = j + 116
	un = -2147483647
ej:
	ET = *(*int32)(unsafe.Add(a, uint32(j)+168))
	*(*int32)(unsafe.Add(a, uint32(j)+112)) = ET
	EU = *(*int32)(unsafe.Add(a, uint32(J)+36))
	*(*int32)(unsafe.Add(a, uint32(j)+116)) = EU
	EV = Fn3427(m, c5, um, un)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+156)) = EV
	eW = *(*int32)(unsafe.Add(a, uint32(j)+168))
	if eW == 0 {
		goto af
	}
	uo = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < uo {
		goto af
	}
	up = uo + -1
	*(*int32)(unsafe.Add(a, uint32(eW))) = up
	if up != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, eW)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(j)+168)) = 0
	uq = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < uq {
		goto bU
	}
	ur = uq + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = ur
	if ur != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
bU:
	us = 284
	ut = *(*int32)(unsafe.Add(a, uint32(j)+156))
	if ut == 0 {
		U = w
		L = x
		V = j
		W = z
		X = us
		a2 = A
		Y = B
		goto f
	}
	uu = Fn3655(m, w, ut, j+172)
	a = m.M
	iZ = *(*int32)(unsafe.Add(a, uint32(j)+156))
	uv = *(*int32)(unsafe.Add(a, uint32(iZ)))
	if 1073741823 < uv {
		goto bV
	}
	uw = uv + -1
	*(*int32)(unsafe.Add(a, uint32(iZ))) = uw
	if uw != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, iZ)
	a = m.M
bV:
	*(*int32)(unsafe.Add(a, uint32(j)+156)) = 0
	if uu == 1 {
		goto eh
	}
	if uu != 0 {
		U = w
		L = x
		V = j
		W = z
		X = us
		a2 = A
		Y = B
		goto f
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(j)+172))
	ux = *(*int32)(unsafe.Add(a, uint32(i0)))
	if 1073741823 < ux {
		goto bW
	}
	uy = ux + -1
	*(*int32)(unsafe.Add(a, uint32(i0))) = uy
	if uy != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, i0)
	a = m.M
bW:
	*(*int32)(unsafe.Add(a, uint32(j)+172)) = 0
	EW = *(*int32)(unsafe.Add(a, uint32(j)+140))
	EX = *(*int32)(unsafe.Add(a, uint32(j)+164))
	uz = w
	uA = x
	b1 = j
	uB = z
	bw = EW
	uC = A
	c6 = EX
	uD = B
	goto bS
ag:
	U = iR
	L = iS
	V = iT
	W = iU
	X = 284
	a2 = iV
	Y = iW
	goto f
i:
	eQ = *(*int32)(unsafe.Add(a, uint32(j)+168))
	if eQ == 0 {
		goto ah
	}
	tT = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < tT {
		goto ah
	}
	tU = tT + -1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = tU
	if tU != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
ah:
	tV = 0
	*(*int32)(unsafe.Add(a, uint32(j)+168)) = tV
	eR = *(*int32)(unsafe.Add(a, uint32(j)+156))
	if eR == tV {
		goto ai
	}
	tW = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < tW {
		goto ai
	}
	tX = tW + -1
	*(*int32)(unsafe.Add(a, uint32(eR))) = tX
	if tX != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, eR)
	a = m.M
ai:
	tY = 0
	*(*int32)(unsafe.Add(a, uint32(j)+156)) = tY
	eS = *(*int32)(unsafe.Add(a, uint32(j)+140))
	if eS == tY {
		goto aj
	}
	tZ = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < tZ {
		goto aj
	}
	t0 = tZ + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = t0
	if t0 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
aj:
	t1 = 0
	*(*int32)(unsafe.Add(a, uint32(j)+140)) = t1
	eT = *(*int32)(unsafe.Add(a, uint32(j)+164))
	if eT == t1 {
		goto ak
	}
	t2 = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < t2 {
		goto ak
	}
	t3 = t2 + -1
	*(*int32)(unsafe.Add(a, uint32(eT))) = t3
	if t3 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
ak:
	t4 = 0
	*(*int32)(unsafe.Add(a, uint32(j)+164)) = t4
	eU = *(*int32)(unsafe.Add(a, uint32(j)+160))
	if eU == t4 {
		goto al
	}
	t5 = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < t5 {
		goto al
	}
	t6 = t5 + -1
	*(*int32)(unsafe.Add(a, uint32(eU))) = t6
	if t6 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, eU)
	a = m.M
al:
	t7 = 0
	*(*int32)(unsafe.Add(a, uint32(j)+160)) = t7
	t8 = *(*int32)(unsafe.Add(a, uint32(x)+88))
	EC = m.G70
	if t8 == t7 {
		U = w
		L = x
		V = j
		W = z
		X = T
		a2 = A
		Y = B
		goto f
	}
	bv = *(*int32)(unsafe.Add(a, uint32(t8)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(EC)))
	if bv == a1 {
		goto am
	}
	ED = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	t9 = *(*int32)(unsafe.Add(a, uint32(ED)+84))
	if t9&67108864 == 0 {
		goto ek
	}
	EE = Fn3633(m, bv, a1)
	a = m.M
	iP = EE
bX:
	if iP == 0 {
		U = w
		L = x
		V = j
		W = z
		X = T
		a2 = A
		Y = B
		goto f
	}
am:
	eV = m.G1
	Fn3437(m, eV+44790, T, eV+1025)
	a = m.M
	Fn3634(m, x, j+160, j+164, j+140)
	a = m.M
	ue = 0
	*(*int32)(unsafe.Add(a, uint32(j)+168)) = ue
	EM = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[121])))
	iQ = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[122])))
	EN = *(*int32)(unsafe.Add(a, uint32(iQ)+12))
	c4 = m.Env.X_PyDict_GetItem_KnownHash(m, EM, iQ, EN)
	a = m.M
	if c4 == ue {
		goto el
	}
	uf = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < uf {
		az = c4
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = uf + 1
	az = c4
	goto ae
an:
	w = iF
	x = iG
	j = iH
	J = iI
	z = iJ
	T = 276
	A = iK
	B = iL
	goto i
ao:
	tL = 0
	*(*int32)(unsafe.Add(a, uint32(a0)+160)) = tL
	tM = *(*int32)(unsafe.Add(a, uint32(iC)+92))
	eP = *(*int32)(unsafe.Add(a, uint32(tM)))
	*(*int32)(unsafe.Add(a, uint32(tM))) = iE
	*(*int32)(unsafe.Add(a, uint32(a0)+172)) = iD
	if eP == tL {
		goto ap
	}
	tN = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < tN {
		goto ap
	}
	tO = tN + -1
	*(*int32)(unsafe.Add(a, uint32(eP))) = tO
	if tO != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, eP)
	a = m.M
ap:
	if bZ == 0 {
		goto aq
	}
	tP = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < tP {
		goto aq
	}
	tQ = tP + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = tQ
	if tQ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
aq:
	if b0 == 0 {
		bb = bY
		by = a0
		goto g
	}
	tR = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < tR {
		bb = bY
		by = a0
		goto g
	}
	tS = tR + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = tS
	if tS != 0 {
		bb = bY
		by = a0
		goto g
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
	bb = bY
	by = a0
	goto g
y:
	Do = *(*int32)(unsafe.Add(a, uint32(l)+36))
	Dp = m.G5
	if Do != Dp {
		goto em
	}
	eB = *(*int32)(unsafe.Add(a, uint32(l)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = eB
	su = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < su {
		bS = eB
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(eB))) = su + 1
	Dq = *(*int32)(unsafe.Add(a, uint32(d)+168))
	bS = Dq
en:
	sv = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	if sv != -1 {
		goto eo
	}
	e2 = o
	e3 = p
	e4 = d
	e5 = l
	e6 = bS
	e7 = 262
	goto bR
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	ss = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < ss {
		o = l0
		p = l1
		d = b
		l = c
		goto y
	}
	st = ss + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = st
	if st != 0 {
		o = l0
		p = l1
		d = b
		l = c
		goto y
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
	o = l0
	p = l1
	d = b
	l = c
	goto y
s:
	if P == 0 {
		o = l0
		p = l1
		d = b
		l = c
		goto y
	}
	Db = m.G1
	sh = *(*int32)(unsafe.Add(a, uint32(Db)+uint32(_consts[124])))
	Dc = *(*int32)(unsafe.Add(a, uint32(P)+4))
	si = *(*int32)(unsafe.Add(a, uint32(Dc)+64))
	if si != 0 {
		goto ep
	}
	Dd = m.Env.PyObject_Call(m, P, sh, int32(0))
	a = m.M
	bs = Dd
bY:
	sk = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < sk {
		goto bZ
	}
	sl = sk + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = sl
	if sl != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bZ:
	sm = 252
	if bs == 0 {
		s = l0
		t = l1
		r = b
		u = c
		v = sm
		goto b
	}
	sn = Fn3655(m, l0, bs, b+172)
	a = m.M
	so = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < so {
		goto b0
	}
	sp = so + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = sp
	if sp != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
b0:
	if sn == 1 {
		goto eq
	}
	if sn != 0 {
		s = l0
		t = l1
		r = b
		u = c
		v = sm
		goto b
	}
	Dk = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	cU = Dk
	goto ar
er:
	ew = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ew == 0 {
		goto as
	}
	r1 = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < r1 {
		goto as
	}
	r2 = r1 + -1
	*(*int32)(unsafe.Add(a, uint32(ew))) = r2
	if r2 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
as:
	r3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = r3
	ex = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if ex == r3 {
		goto at
	}
	r4 = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < r4 {
		goto at
	}
	r5 = r4 + -1
	*(*int32)(unsafe.Add(a, uint32(ex))) = r5
	if r5 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
at:
	r6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = r6
	ey = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if ey == r6 {
		goto au
	}
	r7 = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < r7 {
		goto au
	}
	r8 = r7 + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = r8
	if r8 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
au:
	r9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = r9
	sa = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	ez = *(*int32)(unsafe.Add(a, uint32(sa)))
	*(*int32)(unsafe.Add(a, uint32(sa))) = cT
	if ez == r9 {
		goto av
	}
	sb = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < sb {
		goto av
	}
	sc = sb + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = sc
	if sc != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
av:
	if aX == 0 {
		goto aw
	}
	sd = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < sd {
		goto aw
	}
	se = sd + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = se
	if se != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aw:
	if aY == 0 {
		P = bQ
		goto s
	}
	sf = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < sf {
		P = bQ
		goto s
	}
	sg = sf + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = sg
	if sg != 0 {
		P = bQ
		goto s
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	P = bQ
	goto s
l:
	rU = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	eu = *(*int32)(unsafe.Add(a, uint32(rU)))
	*(*int32)(unsafe.Add(a, uint32(rU))) = bR
	if eu == 0 {
		goto ax
	}
	rV = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < rV {
		goto ax
	}
	rW = rV + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = rW
	if rW != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
ax:
	if ax == 0 {
		goto ay
	}
	rX = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < rX {
		goto ay
	}
	rY = rX + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = rY
	if rY != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ay:
	ev = 252
	if ay == 0 {
		s = l0
		t = l1
		r = b
		u = c
		v = ev
		goto b
	}
	rZ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < rZ {
		s = l0
		t = l1
		r = b
		u = c
		v = ev
		goto b
	}
	r0 = rZ + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = r0
	if r0 != 0 {
		s = l0
		t = l1
		r = b
		u = c
		v = ev
		goto b
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	s = l0
	t = l1
	r = b
	u = c
	v = ev
	goto b
az:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	C2 = m.G31
	if af == C2 {
		goto b1
	}
	C3 = m.G30
	if af == C3 {
		goto b1
	}
	C4 = m.G5
	if af != C4 {
		goto es
	}
b1:
	C5 = m.G31
	ic = base.B2i32(af == C5)
et:
	rS = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < rS {
		goto b2
	}
	rT = rS + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = rT
	if rT != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
b2:
	if ic < 0 {
		bR = cT
		ax = aX
		ay = aY
		goto l
	}
	if ic != 0 {
		goto er
	}
	C7 = m.Env.PyThreadState_Get(m)
	a = m.M
	C8 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	C9 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Da = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn3467(m, C7, C8, C9, Da)
	a = m.M
	id = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = id
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = id
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = id
	bR = cT
	ax = aX
	ay = aY
	goto l
aA:
	dW = hq
	bK = hr
	cE = hs
	cF = ht
	E = hu
	aR = hv
	I = hw
aB:
	switch dW {
	case 0:
		goto eu
	case 1:
		goto ev
	default:
	}
	Fn3393(m, aR)
	a = m.M
	Fn3393(m, cF)
	a = m.M
	Fn3393(m, I)
	a = m.M
	if E == 0 {
		bO = I
		goto t
	}
	Cu = m.G1
	rb = *(*int32)(unsafe.Add(a, uint32(Cu)+uint32(_consts[124])))
	Cv = *(*int32)(unsafe.Add(a, uint32(E)+4))
	rc = *(*int32)(unsafe.Add(a, uint32(Cv)+64))
	if rc != 0 {
		goto ew
	}
	Cw = m.Env.PyObject_Call(m, E, rb, int32(0))
	a = m.M
	av = Cw
aC:
	re = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < re {
		goto b3
	}
	rf = re + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = rf
	if rf != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
b3:
	if av == 0 {
		goto aD
	}
	rg = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < rg {
		bO = av
		goto t
	}
	rh = rg + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = rh
	if rh == 0 {
		ia = av
		goto b4
	}
	bO = av
t:
	CD = *(*int32)(unsafe.Add(a, uint32(b)+164))
	rm = CD
	rn = bO
ex:
	dW = 0
	bK = rm
	I = rn
	goto aB
ey:
	A6 = m.G4
	A7 = *(*int32)(unsafe.Add(a, uint32(A6)))
	m.Env.PyErr_SetObject(m, A7, n2)
	a = m.M
	s = l0
	t = l1
	r = b
	u = c
	v = hg
	goto b
u:
	hp = 252
	oF = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < oF {
		s = l0
		t = l1
		r = b
		u = c
		v = hp
		goto b
	}
	oG = oF + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = oG
	if oG != 0 {
		s = l0
		t = l1
		r = b
		u = c
		v = hp
		goto b
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	s = l0
	t = l1
	r = b
	u = c
	v = hp
	goto b
ez:
	A4 = m.G4
	A5 = *(*int32)(unsafe.Add(a, uint32(A4)))
	m.Env.PyErr_SetObject(m, A5, n9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	bm = aQ
	goto u
aE:
	ow = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < ow {
		goto b5
	}
	ox = ow + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = ox
	if ox != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	A1 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	hm = A1
eA:
	bl = *(*int32)(unsafe.Add(a, uint32(hm)))
	if bl == 0 {
		goto eB
	}
	A2 = m.G5
	if bl != A2 {
		goto eC
	}
eB:
	oy = *(*int32)(unsafe.Add(a, uint32(hm)+4))
	if oy != 0 {
		hm = oy
		goto eA
	}
	hn = 0
	oB = hn
	oC = hn
	oD = hn
eD:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = hk
	dV = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dV
	oE = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < oE {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(dV))) = oE + 1
eE:
	hq = 0
	ar = oB
	hr = dV
	ae = hl
	hs = 0
	ht = y
	hu = y
	as = oC
	at = oD
	hv = y
	hw = y
	goto aA
v:
	g7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = g7
	g8 = m.Env.PyList_New(m, g7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = g8
	if g8 != 0 {
		goto eF
	}
	f = l0
	g = l1
	e = b
	h = g7
	i = 250
	goto a
eG:
	cx = 229
	if ap == 0 {
		f = l0
		g = l1
		e = b
		h = bJ
		i = cx
		goto a
	}
	As = m.G1
	nB = *(*int32)(unsafe.Add(a, uint32(As)+uint32(_consts[125])))
	At = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	nC = *(*int32)(unsafe.Add(a, uint32(At)+72))
	if nC == 0 {
		goto eH
	}
	Au = m.T0[nC].(func(*base.Module, int32, int32) int32)(m, ap, nB)
	a = m.M
	cy = Au
eI:
	if cy == 0 {
		f = l0
		g = l1
		e = b
		h = bJ
		i = cx
		goto a
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	nD = *(*int32)(unsafe.Add(a, uint32(g2)))
	if 1073741823 < nD {
		goto b6
	}
	nE = nD + -1
	*(*int32)(unsafe.Add(a, uint32(g2))) = nE
	if nE != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, g2)
	a = m.M
b6:
	nF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = nF
	Aw = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(Aw)+uint32(_consts[126])))
	g3 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Ax = *(*int32)(unsafe.Add(a, uint32(g3)+4))
	nH = *(*int32)(unsafe.Add(a, uint32(Ax)+72))
	if nH == nF {
		goto eJ
	}
	Ay = m.T0[nH].(func(*base.Module, int32, int32) int32)(m, g3, nG)
	a = m.M
	g4 = Ay
eK:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = g4
	if g4 != 0 {
		goto eL
	}
	f = l0
	g = l1
	e = b
	h = cy
	i = cx
	goto a
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dN
	if dN == 0 {
		f = l0
		g = l1
		e = b
		h = bJ
		i = cv
		goto a
	}
	gX = *(*int32)(unsafe.Add(a, uint32(b)+160))
	nv = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741823 < nv {
		goto b8
	}
	nw = nv + -1
	*(*int32)(unsafe.Add(a, uint32(gX))) = nw
	if nw != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, gX)
	a = m.M
b8:
	nx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = nx
	Al = m.G1
	ny = *(*int32)(unsafe.Add(a, uint32(Al)+uint32(_consts[126])))
	gY = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Am = *(*int32)(unsafe.Add(a, uint32(gY)+4))
	nz = *(*int32)(unsafe.Add(a, uint32(Am)+72))
	if nz == nx {
		goto eM
	}
	An = m.T0[nz].(func(*base.Module, int32, int32) int32)(m, gY, ny)
	a = m.M
	gZ = An
eN:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = gZ
	g0 = 0
	if gZ == g0 {
		f = l0
		g = l1
		e = b
		h = g0
		i = cv
		goto a
	}
	cw = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if cw == 0 {
		f = l0
		g = l1
		e = b
		h = g0
		i = cv
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(cw)+16)) = dN
	Ap = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(cw)+20)) = Ap
	nA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = nA
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = nA
	g1 = m.Env.PyList_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = g1
	if g1 != 0 {
		goto eO
	}
	f = l0
	g = l1
	e = b
	h = cw
	i = cv
	goto a
eP:
	Ak = m.Env.PyObject_GetAttr(m, ap, nt)
	a = m.M
	dN = Ak
	goto b7
b9:
	f = l0
	g = l1
	e = b
	h = 0
	i = 226
	goto a
ca:
	Ae = *(*int32)(unsafe.Add(a, uint32(c)+20))
	nq = m.Env.PyObject_IsInstance(m, Ae, np)
	a = m.M
	if nq == -1 {
		goto b9
	}
	gW = *(*int32)(unsafe.Add(a, uint32(b)+160))
	nr = *(*int32)(unsafe.Add(a, uint32(gW)))
	if 1073741823 < nr {
		goto cb
	}
	ns = nr + -1
	*(*int32)(unsafe.Add(a, uint32(gW))) = ns
	if ns != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, gW)
	a = m.M
cb:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bJ
	Af = m.G1
	Ag = *(*int32)(unsafe.Add(a, uint32(Af)+uint32(_consts[127])))
	ap = Fn3422(m, Ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ap
	if nq == bJ {
		goto eG
	}
	cv = 227
	if ap == 0 {
		f = l0
		g = l1
		e = b
		h = bJ
		i = cv
		goto a
	}
	Ah = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(Ah)+uint32(_consts[128])))
	Ai = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	nu = *(*int32)(unsafe.Add(a, uint32(Ai)+72))
	if nu == 0 {
		goto eP
	}
	Aj = m.T0[nu].(func(*base.Module, int32, int32) int32)(m, ap, nt)
	a = m.M
	dN = Aj
	goto b7
cc:
	f = l0
	g = l1
	e = b
	h = 0
	i = 240
	goto a
cd:
	f = l0
	g = l1
	e = b
	h = 0
	i = 241
	goto a
eQ:
	Ac = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Ad = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn3640(m, l1, Ac, Ad, aK)
	a = m.M
	f = l0
	g = l1
	e = b
	h = be
	i = 221
	goto a
aF:
	dF = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = gq
	if dF == 0 {
		goto aG
	}
	lY = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < lY {
		goto aG
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = lZ
	if lZ != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
aG:
	*(*int64)(unsafe.Add(a, uint32(c)+116)) = 0
	gr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = gr
	gs = m.Env.PyList_New(m, gr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = gs
	if gs != 0 {
		goto eR
	}
	f = l0
	g = l1
	e = b
	h = gr
	i = 239
	goto a
z:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+72))
	yl = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	ym = m.G17
	if yl != ym {
		goto eS
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < k0 {
		f8 = bE
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = k0 + 1
	f8 = bE
ce:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = f8
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	yn = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	f9 = yn
eT:
	bd = *(*int32)(unsafe.Add(a, uint32(f9)))
	if bd == 0 {
		goto eU
	}
	yo = m.G5
	if bd != yo {
		goto eV
	}
eU:
	k1 = *(*int32)(unsafe.Add(a, uint32(f9)+4))
	if k1 != 0 {
		f9 = k1
		goto eT
	}
	ga = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ga
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ga
	aK = ga
eW:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aK
	k4 = m.G1
	yq = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[121])))
	gc = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[129])))
	yr = *(*int32)(unsafe.Add(a, uint32(gc)+12))
	cg = m.Env.X_PyDict_GetItem_KnownHash(m, yq, gc, yr)
	a = m.M
	if cg == 0 {
		goto eX
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < k5 {
		goto eY
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = k5 + 1
eY:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cg
	aL = cg
eZ:
	yv = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	yw = m.G43
	if yv == yw {
		goto e0
	}
	bF = 0
	lb = aL
	lc = b + 116
	ld = -2147483647
e1:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bF
	yx = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = yx
	yy = Fn3427(m, lb, lc, ld)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = yy
	if bF == 0 {
		goto aH
	}
	le = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < le {
		goto aH
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = lf
	if lf != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
aH:
	gf = *(*int32)(unsafe.Add(a, uint32(b)+164))
	lg = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < lg {
		goto cf
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(gf))) = lh
	if lh != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, gf)
	a = m.M
cf:
	li = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = li
	lj = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if lj == li {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = lj
	lk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = lk
	dz = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if dz == lk {
		goto aJ
	}
	ll = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < ll {
		goto aJ
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = lm
	if lm != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
aJ:
	ln = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ln
	dA = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if dA == ln {
		goto aK
	}
	lo = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < lo {
		goto aK
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = lp
	if lp != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
aK:
	lq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = lq
	if aK == lq {
		goto aL
	}
	lr = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < lr {
		goto aL
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ls
	if ls != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
e2:
	yL = *(*int32)(unsafe.Add(a, uint32(c)+20))
	yM = m.G5
	if yL == yM {
		goto e3
	}
	lx = m.G1
	yN = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[121])))
	gg = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[130])))
	yO = *(*int32)(unsafe.Add(a, uint32(gg)+12))
	ch = m.Env.X_PyDict_GetItem_KnownHash(m, yN, gg, yO)
	a = m.M
	if ch == 0 {
		goto e4
	}
	ly = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < ly {
		goto e5
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = ly + 1
e5:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ch
	np = ch
	goto ca
aM:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dv
	f0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = f0
	f1 = Fn3627(m, dv, f0, f0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = f1
	dw = 217
	if f1 != 0 {
		goto e6
	}
	f = l0
	g = l1
	e = b
	h = 0
	i = dw
	goto a
aN:
	fT = *(*int32)(unsafe.Add(a, uint32(b)+168))
	x1 = *(*int32)(unsafe.Add(a, uint32(fT)+4))
	x2 = m.G43
	if x1 == x2 {
		goto e7
	}
	ce = 0
	dt = b + 116
	du = -2147483646
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ce
	x3 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = x3
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bB
	x4 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	x5 = Fn3427(m, x4, dt, du)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = x5
	Fn3393(m, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	ku = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ku {
		goto cg
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = kv
	if kv != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
cg:
	fY = *(*int32)(unsafe.Add(a, uint32(b)+168))
	kw = *(*int32)(unsafe.Add(a, uint32(fY)))
	if 1073741823 < kw {
		goto ch
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(fY))) = kx
	if kx != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, fY)
	a = m.M
ch:
	ky = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ky
	kz = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if kz != 0 {
		goto e8
	}
	aj = l0
	ak = l1
	ab = b
	al = ky
	am = 216
	goto h
ci:
	f = l0
	g = l1
	e = b
	h = 0
	i = 216
	goto a
cj:
	xG = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	xH = m.G43
	if xG == xH {
		goto e9
	}
	dq = b + 116
	dr = -2147483648
aP:
	j7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = j7
	cc = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cc
	xI = *(*int32)(unsafe.Add(a, uint32(b)+160))
	fQ = Fn3427(m, xI, dq, dr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fQ
	if cc == j7 {
		goto aQ
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < j8 {
		goto aQ
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = j9
	if j9 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	fR = *(*int32)(unsafe.Add(a, uint32(b)+160))
	ka = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < ka {
		goto ck
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(fR))) = kb
	if kb != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, fR)
	a = m.M
ck:
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ds
	if fQ != 0 {
		goto fa
	}
	f = l0
	g = l1
	e = b
	h = ds
	i = 212
	goto a
fb:
	hq = 1
	ar = jG
	hr = y
	ae = jF
	hs = jI
	ht = jM
	hu = jK
	as = jH
	at = jJ
	hv = jL
	hw = jN
	goto aA
dW:
	jX = *(*int32)(unsafe.Add(a, uint32(c)+124))
	jY = 0
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = jY
	jZ = *(*int32)(unsafe.Add(a, uint32(c)+132))
	xF = *(*int32)(unsafe.Add(a, uint32(c)+128))
	wU = 0
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = wU
	j0 = *(*int32)(unsafe.Add(a, uint32(c)+140))
	j1 = *(*int32)(unsafe.Add(a, uint32(c)+136))
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = wU
	j2 = *(*int32)(unsafe.Add(a, uint32(c)+148))
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = jY
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = jX
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = xF
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = jZ
	if l2 != 0 {
		uz = l0
		uA = l1
		b1 = b
		uB = j0
		bw = jZ
		uC = j2
		c6 = jX
		uD = j1
		goto bS
	}
	iR = l0
	iS = l1
	iT = b
	iU = j0
	iV = j2
	iW = j1
	goto ag
dV:
	fI = *(*int32)(unsafe.Add(a, uint32(c)+128))
	fJ = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int64)(unsafe.Add(a, uint32(c)+124)) = 0
	fK = *(*int32)(unsafe.Add(a, uint32(c)+132))
	jV = 0
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = jV
	if l2 == jV {
		iF = l0
		iG = l1
		iH = b
		iI = c
		iJ = fI
		iK = fK
		iL = fJ
		goto an
	}
	jW = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < jW {
		bY = l0
		iC = l1
		iD = l2
		a0 = b
		bZ = fI
		iE = fK
		b0 = fJ
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = jW + 1
	bY = l0
	iC = l1
	iD = l2
	a0 = b
	bZ = fI
	iE = fK
	b0 = fJ
	goto ao
dU:
	xC = *(*int32)(unsafe.Add(a, uint32(c)+124))
	jR = 0
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = jR
	xD = *(*int32)(unsafe.Add(a, uint32(c)+132))
	xE = *(*int32)(unsafe.Add(a, uint32(c)+128))
	wT = 0
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = wT
	jS = *(*int32)(unsafe.Add(a, uint32(c)+140))
	jT = *(*int32)(unsafe.Add(a, uint32(c)+136))
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = wT
	jU = *(*int32)(unsafe.Add(a, uint32(c)+148))
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = jR
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = xC
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = xE
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = xD
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = jT
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = jS
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = jU
	if l2 != 0 {
		jb = l0
		jc = l1
		aF = b
		jd = c
		goto Q
	}
	je = l0
	vR = l1
	n = b
	vS = c
	db = jT
	vT = 268
	dc = jU
	vU = jS
	goto bJ
dT:
	wS = 0
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = wS
	xz = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = 0
	xA = *(*int32)(unsafe.Add(a, uint32(c)+132))
	xB = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = wS
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = xz
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = xB
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = xA
	if l2 != 0 {
		goto fc
	}
	s = l0
	t = l1
	r = b
	u = c
	v = 252
	goto b
dS:
	xt = *(*int32)(unsafe.Add(a, uint32(c)+124))
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = bz
	xu = *(*int32)(unsafe.Add(a, uint32(c)+132))
	xv = *(*int32)(unsafe.Add(a, uint32(c)+128))
	jm = 0
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = jm
	xw = *(*int32)(unsafe.Add(a, uint32(c)+140))
	xx = *(*int32)(unsafe.Add(a, uint32(c)+136))
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = jm
	xy = *(*int32)(unsafe.Add(a, uint32(c)+148))
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = xt
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = xv
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = xu
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = xx
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = xw
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = xy
	jO = *(*int32)(unsafe.Add(a, uint32(c)+152))
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = bz
	fF = *(*int32)(unsafe.Add(a, uint32(c)+156))
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = bz
	fG = *(*int32)(unsafe.Add(a, uint32(c)+160))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = bz
	fH = *(*int32)(unsafe.Add(a, uint32(c)+164))
	*(*int64)(unsafe.Add(a, uint32(c)+164)) = jm
	if l2 == bz {
		bR = fG
		ax = fF
		ay = fH
		goto l
	}
	jP = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < jP {
		af = l2
		cT = fG
		bQ = jO
		aX = fF
		aY = fH
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = jP + 1
	af = l2
	cT = fG
	bQ = jO
	aX = fF
	aY = fH
	goto az
dR:
	xp = *(*int32)(unsafe.Add(a, uint32(c)+124))
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = bc
	xq = *(*int32)(unsafe.Add(a, uint32(c)+132))
	xr = *(*int32)(unsafe.Add(a, uint32(c)+128))
	jl = 0
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = jl
	jF = *(*int32)(unsafe.Add(a, uint32(c)+140))
	xs = *(*int32)(unsafe.Add(a, uint32(c)+136))
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = jl
	jG = *(*int32)(unsafe.Add(a, uint32(c)+152))
	jH = *(*int32)(unsafe.Add(a, uint32(c)+148))
	*(*int64)(unsafe.Add(a, uint32(c)+148)) = jl
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = xp
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = xr
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = xq
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = xs
	jI = *(*int32)(unsafe.Add(a, uint32(c)+144))
	jJ = *(*int32)(unsafe.Add(a, uint32(c)+156))
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = bc
	jK = *(*int32)(unsafe.Add(a, uint32(c)+160))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = bc
	jL = *(*int32)(unsafe.Add(a, uint32(c)+164))
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = bc
	jM = *(*int32)(unsafe.Add(a, uint32(c)+168))
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = bc
	jN = *(*int32)(unsafe.Add(a, uint32(c)+172))
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = bc
	if l2 == bc {
		goto fb
	}
	hq = 2
	ar = jG
	hr = y
	ae = jF
	hs = jI
	ht = jM
	hu = jK
	as = jH
	at = jJ
	hv = jL
	hw = jN
	goto aA
dQ:
	fD = *(*int32)(unsafe.Add(a, uint32(c)+124))
	jD = 0
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = jD
	xm = *(*int32)(unsafe.Add(a, uint32(c)+132))
	xn = *(*int32)(unsafe.Add(a, uint32(c)+128))
	wR = 0
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = wR
	fE = *(*int32)(unsafe.Add(a, uint32(c)+140))
	xo = *(*int32)(unsafe.Add(a, uint32(c)+136))
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = wR
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fD
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = xn
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = xm
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = xo
	if l2 == jD {
		bm = fE
		goto u
	}
	jE = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < jE {
		hk = l2
		cD = fD
		hl = fE
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = jE + 1
	hk = l2
	cD = fD
	hl = fE
	goto aE
dP:
	if l2 != 0 {
		goto fd
	}
	f = l0
	g = l1
	e = b
	h = 0
	i = 232
	goto a
dO:
	if l2 == 0 {
		goto ci
	}
	jB = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < jB {
		dv = l2
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = jB + 1
	dv = l2
	goto aM
dN:
	wX = m.G5
	if l2 == wX {
		goto fe
	}
	fx = 0
	jn = 145
	if l2 == fx {
		f = l0
		g = l1
		e = b
		h = fx
		i = jn
		goto a
	}
	wY = m.G1
	wZ = m.G10
	w0 = *(*int32)(unsafe.Add(a, uint32(wZ)))
	m.Env.PyErr_SetString(m, w0, wY+78268)
	a = m.M
	f = l0
	g = l1
	e = b
	h = fx
	i = jn
	goto a
fe:
	w1 = m.G5
	jo = *(*int32)(unsafe.Add(a, uint32(w1)))
	if 1073741823 < jo {
		goto ff
	}
	w2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(w2))) = jo + 1
ff:
	w3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = w3
	aI = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aI
	if aI == 0 {
		aj = l0
		ak = l1
		ab = b
		al = 0
		am = 196
		goto h
	}
	jp = 0
	dn = 196
	jq = m.G1
	w4 = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[131])))
	w5 = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[132])))
	w6 = m.Env.PyDict_SetItem(m, aI, w4, w5)
	a = m.M
	if w6 < jp {
		f = l0
		g = l1
		e = b
		h = jp
		i = dn
		goto a
	}
	jr = 0
	js = m.G1
	w7 = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[133])))
	w8 = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[134])))
	w9 = m.Env.PyDict_SetItem(m, aI, w7, w8)
	a = m.M
	if w9 < jr {
		f = l0
		g = l1
		e = b
		h = jr
		i = dn
		goto a
	}
	fy = 0
	jt = m.G1
	xa = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[135])))
	xb = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[136])))
	xc = m.Env.PyDict_SetItem(m, aI, xa, xb)
	a = m.M
	if xc < fy {
		f = l0
		g = l1
		e = b
		h = fy
		i = dn
		goto a
	}
	ca = m.G1
	xd = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[137])))
	xe = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[138])))
	xf = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[121])))
	xg = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[139])))
	do = Fn3426(m, ca+709096, 8, xd, c, xe, xf, xg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = do
	if do == 0 {
		f = l0
		g = l1
		e = b
		h = fy
		i = dn
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(do)+76)) = aI
	ju = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ju {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = ju + 1
	fz = *(*int32)(unsafe.Add(a, uint32(b)+168))
	jv = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < jv {
		goto aR
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(fz))) = jw
	if jw != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, fz)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = do
	fA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fA
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fA
	jx = m.G1
	xh = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[121])))
	fB = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[140])))
	xi = *(*int32)(unsafe.Add(a, uint32(fB)+12))
	cb = m.Env.X_PyDict_GetItem_KnownHash(m, xh, fB, xi)
	a = m.M
	if cb == fA {
		goto fg
	}
	jy = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < jy {
		goto fh
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = jy + 1
fh:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cb
	dp = cb
	goto cj
fg:
	jz = m.Env.PyErr_Occurred(m)
	a = m.M
	if jz == 0 {
		goto cl
	}
	xj = m.G11
	xk = *(*int32)(unsafe.Add(a, uint32(xj)))
	xl = m.Env.PyErr_GivenExceptionMatches(m, jz, xk)
	a = m.M
	if xl != 0 {
		goto fi
	}
	jA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = jA
	f = l0
	g = l1
	e = b
	h = jA
	i = 212
	goto a
cl:
	fC = Fn3440(m, fB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fC
	if fC != 0 {
		dp = fC
		goto cj
	}
	f = l0
	g = l1
	e = b
	h = 0
	i = 212
	goto a
fi:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cl
fd:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = l2
	jC = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < jC {
		gq = l2
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = jC + 1
	gq = l2
	goto aF
fc:
	jQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < jQ {
		cU = l2
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = jQ + 1
	cU = l2
	goto ar
e9:
	fL = *(*int32)(unsafe.Add(a, uint32(dp)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(dp)+8))
	j3 = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < j3 {
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(fL))) = j3 + 1
fj:
	j4 = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < j4 {
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(fM))) = j4 + 1
fk:
	fN = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fM
	fO = 1
	fP = b + 112
	j5 = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < j5 {
		dq = fP
		dr = fO
		goto aP
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = j6
	if j6 != 0 {
		dq = fP
		dr = fO
		goto aP
	}
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
	dq = fP
	dr = fO
	goto aP
fa:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = fQ
	xJ = m.G5
	kc = *(*int32)(unsafe.Add(a, uint32(xJ)))
	if 1073741823 < kc {
		goto fl
	}
	xK = m.G5
	*(*int32)(unsafe.Add(a, uint32(xK))) = kc + 1
fl:
	xL = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = xL
	xM = m.G1
	xN = *(*int32)(unsafe.Add(a, uint32(xM)+uint32(_consts[127])))
	aJ = Fn3422(m, xN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aJ
	kd = 214
	if aJ == 0 {
		f = l0
		g = l1
		e = b
		h = ds
		i = kd
		goto a
	}
	xO = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(xO)+uint32(_consts[141])))
	xP = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	kf = *(*int32)(unsafe.Add(a, uint32(xP)+72))
	if kf == 0 {
		goto fm
	}
	xQ = m.T0[kf].(func(*base.Module, int32, int32) int32)(m, aJ, ke)
	a = m.M
	fS = xQ
fn:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fS
	if fS == 0 {
		f = l0
		g = l1
		e = b
		h = ds
		i = kd
		goto a
	}
	kg = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < kg {
		goto cm
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = kh
	if kh != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
cm:
	xS = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = xS
	ki = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ki
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ki
	cd = *(*int32)(unsafe.Add(a, uint32(c)+60))
	xT = m.G31
	if cd == xT {
		goto cn
	}
	xU = m.G30
	if cd == xU {
		goto cn
	}
	xV = m.G5
	if cd != xV {
		goto fo
	}
cn:
	xW = m.G31
	kl = base.B2i32(cd == xW)
fp:
	if kl == 0 {
		goto z
	}
	km = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = km
	xX = m.G1
	xY = *(*int32)(unsafe.Add(a, uint32(xX)+uint32(_consts[142])))
	kn = Fn3422(m, xY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = kn
	if kn != 0 {
		goto fq
	}
	b9 = l0
	dl = l1
	aH = b
	ba = km
	dm = 216
	goto p
fm:
	xR = m.Env.PyObject_GetAttr(m, aJ, ke)
	a = m.M
	fS = xR
	goto fn
fo:
	kj = 0
	kk = m.Env.PyObject_IsTrue(m, cd)
	a = m.M
	if kj <= kk {
		kl = kk
		goto fp
	}
	f = l0
	g = l1
	e = b
	h = kj
	i = 215
	goto a
fq:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+60))
	xZ = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	x0 = m.G17
	if xZ != x0 {
		goto fr
	}
	ko = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ko {
		bB = bA
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = ko + 1
	bB = bA
	goto aN
fr:
	kp = m.Env.PyObject_Str(m, bA)
	a = m.M
	if kp != 0 {
		bB = kp
		goto aN
	}
	goto ci
e7:
	bC = *(*int32)(unsafe.Add(a, uint32(fT)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bC
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+8))
	kq = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < kq {
		goto fs
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = kq + 1
fs:
	kr = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < kr {
		goto ft
	}
	*(*int32)(unsafe.Add(a, uint32(fU))) = kr + 1
ft:
	fV = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fU
	fW = 3
	fX = b + 112
	ks = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < ks {
		ce = bC
		dt = fX
		du = fW
		goto aO
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(fV))) = kt
	if kt != 0 {
		ce = bC
		dt = fX
		du = fW
		goto aO
	}
	m.Env.X_Py_Dealloc(m, fV)
	a = m.M
	ce = bC
	dt = fX
	du = fW
	goto aO
e8:
	kA = Fn3655(m, l0, kz, b+172)
	a = m.M
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+160))
	kB = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < kB {
		goto co
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(fZ))) = kC
	if kC != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, fZ)
	a = m.M
co:
	kD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = kD
	if kA == 1 {
		goto fu
	}
	if kA != 0 {
		f = l0
		g = l1
		e = b
		h = kD
		i = 216
		goto a
	}
	x6 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	dv = x6
	goto aM
fu:
	Fn3460(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	ac = b
	goto d
e6:
	N = m.Env.PyObject_GetIter(m, f1)
	a = m.M
	if N == 0 {
		f = l0
		g = l1
		e = b
		h = 0
		i = dw
		goto a
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	kE = *(*int32)(unsafe.Add(a, uint32(f2)))
	if 1073741823 < kE {
		goto cp
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(f2))) = kF
	if kF != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, f2)
	a = m.M
cp:
	kG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = kG
	x7 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	x8 = *(*int32)(unsafe.Add(a, uint32(x7)+112))
	f3 = m.T0[x8].(func(*base.Module, int32) int32)(m, N)
	a = m.M
	if f3 == kG {
		goto fv
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = f3
	bD = m.Env.PySequence_List(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bD
	if bD == 0 {
		df = l0
		dg = l1
		dh = f3
		di = b
		dj = N
		dk = 217
		goto I
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < kQ {
		goto cq
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = kR
	if kR != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
cq:
	kS = 0
	cf = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	if kS < cf {
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cf + 1
	kT = m.G1
	if cf != 0 {
		goto fx
	}
	kU = 123923
fy:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = kT + kU
	yf = m.G25
	yg = *(*int32)(unsafe.Add(a, uint32(yf)))
	yh = m.Env.PyErr_Format(m, yg, kT+59554, b+96)
	a = m.M
	f = l0
	g = l1
	e = b
	h = kS
	i = 217
	goto a
fv:
	kH = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < kH {
		goto cr
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = kI
	if kI != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
cr:
	f4 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	kJ = *(*int32)(unsafe.Add(a, uint32(f4)+88))
	if kJ == 0 {
		goto m
	}
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)+4))
	if kK == 0 {
		goto m
	}
	x9 = m.G22
	ya = *(*int32)(unsafe.Add(a, uint32(x9)))
	yb = Fn3473(m, kK, ya)
	a = m.M
	if yb != 0 {
		goto fz
	}
	f = l0
	g = l1
	e = b
	h = 0
	i = dw
	goto a
m:
	kO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = kO
	kP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = kP + 30434
	yc = m.G25
	yd = *(*int32)(unsafe.Add(a, uint32(yc)))
	ye = m.Env.PyErr_Format(m, yd, kP+59554, b+80)
	a = m.M
	f = l0
	g = l1
	e = b
	h = kO
	i = dw
	goto a
fz:
	dx = *(*int32)(unsafe.Add(a, uint32(f4)+88))
	kL = 0
	*(*int32)(unsafe.Add(a, uint32(f4)+88)) = kL
	if dx == kL {
		goto m
	}
	kM = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < kM {
		goto m
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = kN
	if kN != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
	goto m
fw:
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = cf + -1
	yi = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	yj = *(*int32)(unsafe.Add(a, uint32(yi+cf<<2+-4)))
	f5 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	yk = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = yk
	kV = *(*int32)(unsafe.Add(a, uint32(f5)))
	if 1073741823 < kV {
		goto cs
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(f5))) = kW
	if kW != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, f5)
	a = m.M
cs:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bD
	f6 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = yj
	kX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = kX
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = kX
	kY = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < kY {
		goto z
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(f6))) = kZ
	if kZ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f6)
	a = m.M
	goto z
fx:
	kU = 30434
	goto fy
eS:
	f7 = m.Env.PyObject_Str(m, bE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = f7
	if f7 != 0 {
		f8 = f7
		goto ce
	}
	f = l0
	g = l1
	e = b
	h = 0
	i = 219
	goto a
eV:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bd
	k2 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < k2 {
		goto fA
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = k2 + 1
fA:
	gb = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = gb
	k3 = *(*int32)(unsafe.Add(a, uint32(gb)))
	if 1073741823 < k3 {
		goto fB
	}
	*(*int32)(unsafe.Add(a, uint32(gb))) = k3 + 1
fB:
	yp = m.Env.PyException_GetTraceback(m, bd)
	a = m.M
	aK = yp
	goto eW
aI:
	yz = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn3393(m, yz)
	a = m.M
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = be
	yA = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn3393(m, yA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = be
	Fn3393(m, be)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = be
	yB = *(*int32)(unsafe.Add(a, uint32(b)+160))
	Fn3393(m, yB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = be
	yC = m.G25
	yD = *(*int32)(unsafe.Add(a, uint32(yC)))
	yE = Fn3639(m, l1, yD)
	a = m.M
	if yE == be {
		goto eQ
	}
	dB = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	lt = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = lt
	if dB == lt {
		goto aS
	}
	lu = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < lu {
		goto aS
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = lv
	if lv != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
aS:
	yF = m.G5
	lw = *(*int32)(unsafe.Add(a, uint32(yF)))
	if 1073741823 < lw {
		goto fC
	}
	yG = m.G5
	*(*int32)(unsafe.Add(a, uint32(yG))) = lw + 1
fC:
	yH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	yI = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = yI
	Fn3393(m, yH)
	a = m.M
	yJ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	yK = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn3640(m, l1, yJ, yK, aK)
	a = m.M
	goto e2
eX:
	k6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k6 == 0 {
		goto fD
	}
	ys = m.G11
	yt = *(*int32)(unsafe.Add(a, uint32(ys)))
	yu = m.Env.PyErr_GivenExceptionMatches(m, k6, yt)
	a = m.M
	if yu == 0 {
		goto aI
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fD:
	gd = Fn3440(m, gc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gd
	if gd == 0 {
		goto aI
	}
	aL = gd
	goto eZ
e0:
	dy = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	ge = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	k7 = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1073741823 < k7 {
		goto fE
	}
	*(*int32)(unsafe.Add(a, uint32(ge))) = k7 + 1
fE:
	k8 = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < k8 {
		goto fF
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = k8 + 1
fF:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dy
	k9 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < k9 {
		goto ct
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = la
	if la != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ct:
	bF = ge
	lb = dy
	lc = b + 112
	ld = 2
	goto e1
e3:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	dC = 232
	yS = m.G1
	yT = *(*int32)(unsafe.Add(a, uint32(yS)+uint32(_consts[142])))
	ad = Fn3422(m, yT)
	a = m.M
	if ad != 0 {
		goto fG
	}
	f = l0
	g = l1
	e = b
	h = 0
	i = dC
	goto a
e4:
	lz = m.Env.PyErr_Occurred(m)
	a = m.M
	if lz == 0 {
		goto cu
	}
	yP = m.G11
	yQ = *(*int32)(unsafe.Add(a, uint32(yP)))
	yR = m.Env.PyErr_GivenExceptionMatches(m, lz, yQ)
	a = m.M
	if yR != 0 {
		goto fH
	}
	lA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = lA
	f = l0
	g = l1
	e = b
	h = lA
	i = 226
	goto a
cu:
	gh = Fn3440(m, gg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = gh
	if gh != 0 {
		np = gh
		goto ca
	}
	goto b9
fH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cu
fG:
	yU = m.G1
	yV = *(*int32)(unsafe.Add(a, uint32(yU)+uint32(_consts[127])))
	ci = Fn3422(m, yV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ci
	if ci == 0 {
		aj = l0
		ak = l1
		ab = b
		al = ad
		am = 233
		goto h
	}
	yW = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(yW)+uint32(_consts[143])))
	yX = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	lC = *(*int32)(unsafe.Add(a, uint32(yX)+72))
	if lC == 0 {
		goto fI
	}
	yY = m.T0[lC].(func(*base.Module, int32, int32) int32)(m, ci, lB)
	a = m.M
	gi = yY
fJ:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gi
	if gi != 0 {
		goto fK
	}
	f = l0
	g = l1
	e = b
	h = ad
	i = 233
	goto a
fI:
	yZ = m.Env.PyObject_GetAttr(m, ci, lB)
	a = m.M
	gi = yZ
	goto fJ
fK:
	gj = *(*int32)(unsafe.Add(a, uint32(b)+168))
	lD = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < lD {
		goto cv
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(gj))) = lE
	if lE != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, gj)
	a = m.M
cv:
	y0 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	y1 = m.G43
	if y0 == y1 {
		goto fL
	}
	aM = ad
	ck = 0
	dD = b + 112 | 4
	dE = -2147483646
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ck
	y2 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = y2
	y3 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = y3
	y4 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = y4
	y5 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = y5
	y6 = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(y6)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cl
	if cl != 0 {
		goto fM
	}
	f = l0
	g = l1
	e = b
	h = aM
	i = dC
	goto a
fL:
	bG = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bG
	cj = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	lF = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < lF {
		goto fN
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = lF + 1
fN:
	lG = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < lG {
		goto fO
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = lG + 1
fO:
	gk = 3
	gl = b + 112
	lH = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < lH {
		aM = cj
		ck = bG
		dD = gl
		dE = gk
		goto aT
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = lI
	if lI != 0 {
		aM = cj
		ck = bG
		dD = gl
		dE = gk
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	aM = cj
	ck = bG
	dD = gl
	dE = gk
	goto aT
fM:
	lJ = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < lJ {
		lK = cl
		goto fP
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = lJ + 1
	y7 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	lK = y7
fP:
	y8 = m.Env.PyObject_Vectorcall(m, aM, dD, dE, lK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = y8
	Fn3393(m, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	gm = *(*int32)(unsafe.Add(a, uint32(b)+156))
	lL = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < lL {
		goto cw
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(gm))) = lM
	if lM != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, gm)
	a = m.M
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	gn = *(*int32)(unsafe.Add(a, uint32(b)+168))
	lN = *(*int32)(unsafe.Add(a, uint32(gn)))
	if 1073741823 < lN {
		goto cx
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(gn))) = lO
	if lO != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, gn)
	a = m.M
cx:
	lP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = lP
	lQ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < lQ {
		goto cy
	}
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = lR
	if lR != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
cy:
	lS = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if lS == 0 {
		f = l0
		g = l1
		e = b
		h = lP
		i = dC
		goto a
	}
	lT = Fn3655(m, l0, lS, b+172)
	a = m.M
	gp = *(*int32)(unsafe.Add(a, uint32(b)+160))
	lU = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < lU {
		goto cz
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(gp))) = lV
	if lV != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, gp)
	a = m.M
cz:
	lW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = lW
	if lT == 1 {
		goto fQ
	}
	if lT != 0 {
		f = l0
		g = l1
		e = b
		h = lW
		i = dC
		goto a
	}
	lX = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = lX
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	gq = lX
	goto aF
fQ:
	Fn3460(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	ac = b
	goto d
eR:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = gs
	l3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = l3
	cm = *(*int32)(unsafe.Add(a, uint32(c)+48))
	l4 = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	y9 = m.G20
	if l4 == y9 {
		goto fR
	}
	za = m.G21
	if l4 != za {
		goto fS
	}
fR:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cm
	l5 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < l5 {
		gv = 0
		dG = l3
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = l5 + 1
	l6 = 0
	gv = l6
	dG = l6
cA:
	H = gv
j:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if dG != 0 {
		goto fT
	}
	zc = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	zd = m.G20
	l9 = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	if zc != zd {
		goto fU
	}
	if l9 <= H {
		goto A
	}
	ze = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	gw = *(*int32)(unsafe.Add(a, uint32(ze+H<<2)))
	ma = *(*int32)(unsafe.Add(a, uint32(gw)))
	if ma < 1073741824 {
		mc = ma
		gy = gw
		goto cB
	}
	gz = gw
cC:
	bH = gz
	aN = H + 1
fV:
	mh = m.Env.PyObject_GetIter(m, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = mh
	gB = 240
	if mh == 0 {
		f = l0
		g = l1
		e = b
		h = bH
		i = gB
		goto a
	}
	mi = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < mi {
		goto cD
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = mj
	if mj != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
cD:
	mk = *(*int32)(unsafe.Add(a, uint32(b)+156))
	zi = *(*int32)(unsafe.Add(a, uint32(mk)+4))
	zj = *(*int32)(unsafe.Add(a, uint32(zi)+112))
	gC = m.T0[zj].(func(*base.Module, int32) int32)(m, mk)
	a = m.M
	if gC == 0 {
		goto fW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gC
	zk = *(*int32)(unsafe.Add(a, uint32(b)+156))
	bI = m.Env.PySequence_List(m, zk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bI
	if bI != 0 {
		goto fX
	}
	df = l0
	dg = l1
	dh = gC
	di = b
	dj = 0
	dk = 240
	goto I
fS:
	gt = m.Env.PyObject_GetIter(m, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = gt
	gu = 0
	l7 = 240
	if gt == gu {
		f = l0
		g = l1
		e = b
		h = gu
		i = l7
		goto a
	}
	zb = *(*int32)(unsafe.Add(a, uint32(gt)+4))
	l8 = *(*int32)(unsafe.Add(a, uint32(zb)+112))
	if l8 == 0 {
		f = l0
		g = l1
		e = b
		h = gu
		i = l7
		goto a
	}
	gv = -1
	dG = l8
	goto cA
A:
	gA = *(*int32)(unsafe.Add(a, uint32(b)+160))
	mf = *(*int32)(unsafe.Add(a, uint32(gA)))
	if 1073741823 < mf {
		goto v
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(gA))) = mg
	if mg != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, gA)
	a = m.M
	goto v
fT:
	md = m.T0[dG].(func(*base.Module, int32) int32)(m, cn)
	a = m.M
	if md != 0 {
		bH = md
		aN = H
		goto fV
	}
	me = m.Env.PyErr_Occurred(m)
	a = m.M
	if me == 0 {
		goto A
	}
	zf = m.G22
	zg = *(*int32)(unsafe.Add(a, uint32(zf)))
	zh = Fn3473(m, me, zg)
	a = m.M
	if zh == 0 {
		goto cc
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
cB:
	*(*int32)(unsafe.Add(a, uint32(gy))) = mc + 1
	gz = gy
	goto cC
fU:
	if l9 <= H {
		goto A
	}
	gx = *(*int32)(unsafe.Add(a, uint32(cn+H<<2+16)))
	mb = *(*int32)(unsafe.Add(a, uint32(gx)))
	if 1073741823 < mb {
		gz = gx
		goto cC
	}
	mc = mb
	gy = gx
	goto cB
fX:
	gG = *(*int32)(unsafe.Add(a, uint32(b)+156))
	mt = *(*int32)(unsafe.Add(a, uint32(gG)))
	if 1073741823 < mt {
		goto cE
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(gG))) = mu
	if mu != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, gG)
	a = m.M
cE:
	mv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = mv
	co = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	if mv < co {
		goto fY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = co + 1
	mw = m.G1
	if co != 0 {
		goto fZ
	}
	mx = 123923
f0:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = mw + mx
	zr = m.G25
	zs = *(*int32)(unsafe.Add(a, uint32(zr)))
	zt = m.Env.PyErr_Format(m, zs, mw+59554, b+16)
	a = m.M
	goto cc
fW:
	gD = *(*int32)(unsafe.Add(a, uint32(b)+156))
	ml = *(*int32)(unsafe.Add(a, uint32(gD)))
	if 1073741823 < ml {
		goto cF
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(gD))) = mm
	if mm != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, gD)
	a = m.M
cF:
	gE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gE
	gF = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	mn = *(*int32)(unsafe.Add(a, uint32(gF)+88))
	if mn == gE {
		goto n
	}
	mo = *(*int32)(unsafe.Add(a, uint32(mn)+4))
	if mo == 0 {
		goto n
	}
	zl = m.G22
	zm = *(*int32)(unsafe.Add(a, uint32(zl)))
	zn = Fn3473(m, mo, zm)
	a = m.M
	if zn != 0 {
		goto f1
	}
	f = l0
	g = l1
	e = b
	h = 0
	i = gB
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	ms = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ms + 30434
	zo = m.G25
	zp = *(*int32)(unsafe.Add(a, uint32(zo)))
	zq = m.Env.PyErr_Format(m, zp, ms+59554, b)
	a = m.M
	f = l0
	g = l1
	e = b
	h = gE
	i = gB
	goto a
f1:
	dH = *(*int32)(unsafe.Add(a, uint32(gF)+88))
	mp = 0
	*(*int32)(unsafe.Add(a, uint32(gF)+88)) = mp
	if dH == mp {
		goto n
	}
	mq = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < mq {
		goto n
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = mr
	if mr != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
	goto n
fY:
	*(*int32)(unsafe.Add(a, uint32(bI)+8)) = co + -1
	zu = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	zv = *(*int32)(unsafe.Add(a, uint32(zu+co<<2+-4)))
	dI = *(*int32)(unsafe.Add(a, uint32(c)+24))
	zw = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = zw
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = zv
	if dI == 0 {
		goto aU
	}
	my = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < my {
		goto aU
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = mz
	if mz != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
aU:
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bI
	mA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = mA
	if dJ == mA {
		goto aV
	}
	mB = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < mB {
		goto aV
	}
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = mC
	if mC != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
aV:
	dK = *(*int32)(unsafe.Add(a, uint32(c)+80))
	zx = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = zx
	mD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = mD
	if dK == mD {
		goto aW
	}
	mE = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < mE {
		goto aW
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = mF
	if mF != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
aW:
	mG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = mG
	mH = m.G1
	zy = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[121])))
	gH = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[127])))
	zz = *(*int32)(unsafe.Add(a, uint32(gH)+12))
	cp = m.Env.X_PyDict_GetItem_KnownHash(m, zy, gH, zz)
	a = m.M
	if cp == mG {
		goto f2
	}
	mI = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < mI {
		an = cp
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = mI + 1
	an = cp
cG:
	zD = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(zD)+uint32(_consts[128])))
	zE = *(*int32)(unsafe.Add(a, uint32(an)+4))
	mM = *(*int32)(unsafe.Add(a, uint32(zE)+72))
	if mM == 0 {
		goto f3
	}
	zF = m.T0[mM].(func(*base.Module, int32, int32) int32)(m, an, mL)
	a = m.M
	gI = zF
f4:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gI
	mN = 241
	if gI == 0 {
		f = l0
		g = l1
		e = b
		h = an
		i = mN
		goto a
	}
	mO = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < mO {
		goto cH
	}
	mP = mO + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = mP
	if mP != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
cH:
	dL = 0
	zH = *(*int32)(unsafe.Add(a, uint32(c)+24))
	zI = *(*int32)(unsafe.Add(a, uint32(b)+156))
	mQ = Fn3656(m, zH, zI)
	a = m.M
	if mQ < dL {
		f = l0
		g = l1
		e = b
		h = dL
		i = mN
		goto a
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	mR = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < mR {
		goto cI
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(gJ))) = mS
	if mS != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, gJ)
	a = m.M
cI:
	mT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = mT
	if mQ == mT {
		goto cJ
	}
	zJ = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if zJ != 0 {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = 1
	cq = 0
	zK = *(*int32)(unsafe.Add(a, uint32(c)+80))
	mU = Fn3627(m, zK, cq, cq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = mU
	gK = 243
	if mU == cq {
		f = l0
		g = l1
		e = b
		h = cq
		i = gK
		goto a
	}
	aO = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aO == 0 {
		f = l0
		g = l1
		e = b
		h = cq
		i = gK
		goto a
	}
	gL = *(*int32)(unsafe.Add(a, uint32(c)+24))
	mV = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < mV {
		mW = gL
		goto f5
	}
	*(*int32)(unsafe.Add(a, uint32(gL))) = mV + 1
	zL = *(*int32)(unsafe.Add(a, uint32(c)+24))
	mW = zL
f5:
	zM = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(aO)+20)) = zM
	*(*int32)(unsafe.Add(a, uint32(aO)+16)) = mW
	mX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = mX
	zN = *(*int32)(unsafe.Add(a, uint32(c)+88))
	zO = m.Env.PyList_Insert(m, zN, mX, aO)
	a = m.M
	if zO != -1 {
		goto f6
	}
	f = l0
	g = l1
	e = b
	h = aO
	i = gK
	goto a
fZ:
	mx = 30434
	goto f0
f2:
	mJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if mJ == 0 {
		goto f7
	}
	zA = m.G11
	zB = *(*int32)(unsafe.Add(a, uint32(zA)))
	zC = m.Env.PyErr_GivenExceptionMatches(m, mJ, zB)
	a = m.M
	if zC == 0 {
		goto cd
	}
	m.Env.PyErr_Clear(m)
	a = m.M
f7:
	mK = Fn3440(m, gH)
	a = m.M
	if mK == 0 {
		goto cd
	}
	an = mK
	goto cG
f3:
	zG = m.Env.PyObject_GetAttr(m, an, mL)
	a = m.M
	gI = zG
	goto f4
cJ:
	m0 = m.G1
	zP = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[121])))
	gM = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[127])))
	zQ = *(*int32)(unsafe.Add(a, uint32(gM)+12))
	cr = m.Env.X_PyDict_GetItem_KnownHash(m, zP, gM, zQ)
	a = m.M
	if cr == 0 {
		goto f8
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < m1 {
		ao = cr
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = m1 + 1
	ao = cr
cK:
	zU = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(zU)+uint32(_consts[125])))
	zV = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	m5 = *(*int32)(unsafe.Add(a, uint32(zV)+72))
	if m5 == 0 {
		goto f9
	}
	zW = m.T0[m5].(func(*base.Module, int32, int32) int32)(m, ao, m4)
	a = m.M
	gN = zW
ga:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gN
	m6 = 244
	if gN != 0 {
		goto gb
	}
	f = l0
	g = l1
	e = b
	h = ao
	i = m6
	goto a
f6:
	mY = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < mY {
		H = aN
		goto j
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = mZ
	if mZ != 0 {
		H = aN
		goto j
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	H = aN
	goto j
f8:
	m2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if m2 == 0 {
		goto cL
	}
	zR = m.G11
	zS = *(*int32)(unsafe.Add(a, uint32(zR)))
	zT = m.Env.PyErr_GivenExceptionMatches(m, m2, zS)
	a = m.M
	if zT != 0 {
		goto gc
	}
	f = l0
	g = l1
	e = b
	h = dL
	i = 244
	goto a
cL:
	m3 = Fn3440(m, gM)
	a = m.M
	if m3 != 0 {
		ao = m3
		goto cK
	}
	f = l0
	g = l1
	e = b
	h = dL
	i = 244
	goto a
gc:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cL
f9:
	zX = m.Env.PyObject_GetAttr(m, ao, m4)
	a = m.M
	gN = zX
	goto ga
gb:
	m7 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < m7 {
		goto cM
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = m8
	if m8 != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
cM:
	m9 = 0
	zY = *(*int32)(unsafe.Add(a, uint32(c)+24))
	zZ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	na = Fn3656(m, zY, zZ)
	a = m.M
	if na < m9 {
		f = l0
		g = l1
		e = b
		h = m9
		i = m6
		goto a
	}
	gO = *(*int32)(unsafe.Add(a, uint32(b)+156))
	nb = *(*int32)(unsafe.Add(a, uint32(gO)))
	if 1073741823 < nb {
		goto cN
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(gO))) = nc
	if nc != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, gO)
	a = m.M
cN:
	nd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = nd
	if na == nd {
		goto aX
	}
	z0 = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if z0 != 0 {
		goto aX
	}
	z1 = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if z1 == 0 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = 1
	cs = 0
	z2 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	ne = Fn3627(m, z2, cs, cs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ne
	gP = 246
	if ne == cs {
		f = l0
		g = l1
		e = b
		h = cs
		i = gP
		goto a
	}
	aP = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aP == 0 {
		f = l0
		g = l1
		e = b
		h = cs
		i = gP
		goto a
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	nf = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if 1073741823 < nf {
		ng = gQ
		goto gd
	}
	*(*int32)(unsafe.Add(a, uint32(gQ))) = nf + 1
	z3 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ng = z3
gd:
	z4 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(aP)+20)) = z4
	*(*int32)(unsafe.Add(a, uint32(aP)+16)) = ng
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	z5 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	z6 = m.Env.PyList_Insert(m, z5, int32(1), aP)
	a = m.M
	if z6 != -1 {
		goto ge
	}
	f = l0
	g = l1
	e = b
	h = aP
	i = gP
	goto a
aX:
	ct = 0
	gR = 248
	z7 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	gS = Fn3627(m, z7, ct, ct)
	a = m.M
	if gS == ct {
		f = l0
		g = l1
		e = b
		h = ct
		i = gR
		goto a
	}
	gT = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gT
	if gT != 0 {
		goto gf
	}
	f = l0
	g = l1
	e = b
	h = gS
	i = gR
	goto a
ge:
	nh = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < nh {
		H = aN
		goto j
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ni
	if ni != 0 {
		H = aN
		goto j
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	H = aN
	goto j
gf:
	gU = *(*int32)(unsafe.Add(a, uint32(c)+24))
	nj = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < nj {
		bf = gT
		nk = gU
		goto gg
	}
	*(*int32)(unsafe.Add(a, uint32(gU))) = nj + 1
	z8 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	z9 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	bf = z9
	nk = z8
gg:
	*(*int32)(unsafe.Add(a, uint32(bf)+20)) = gS
	*(*int32)(unsafe.Add(a, uint32(bf)+16)) = nk
	cu = *(*int32)(unsafe.Add(a, uint32(c)+88))
	nl = *(*int32)(unsafe.Add(a, uint32(cu)+16))
	dM = *(*int32)(unsafe.Add(a, uint32(cu)+8))
	if nl <= dM {
		goto cO
	}
	if dM <= nl>>1 {
		goto cO
	}
	nm = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < nm {
		goto gh
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = nm + 1
gh:
	*(*int32)(unsafe.Add(a, uint32(cu)+8)) = dM + 1
	Aa = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	*(*int32)(unsafe.Add(a, uint32(Aa+dM<<2))) = bf
gi:
	gV = *(*int32)(unsafe.Add(a, uint32(b)+156))
	nn = *(*int32)(unsafe.Add(a, uint32(gV)))
	if 1073741823 < nn {
		goto cP
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(gV))) = no
	if no != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, gV)
	a = m.M
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	H = aN
	goto j
cO:
	Ab = m.Env.PyList_Append(m, cu, bf)
	a = m.M
	if Ab == -1 {
		f = l0
		g = l1
		e = b
		h = ct
		i = gR
		goto a
	}
	goto gi
eM:
	Ao = m.Env.PyObject_GetAttr(m, gY, ny)
	a = m.M
	gZ = Ao
	goto eN
eO:
	Aq = *(*int32)(unsafe.Add(a, uint32(g1)+12))
	*(*int32)(unsafe.Add(a, uint32(Aq))) = cw
	Ar = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = Ar
	goto v
eH:
	Av = m.Env.PyObject_GetAttr(m, ap, nB)
	a = m.M
	cy = Av
	goto eI
eJ:
	Az = m.Env.PyObject_GetAttr(m, g3, nG)
	a = m.M
	g4 = Az
	goto eK
eL:
	cz = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cz
	if cz == 0 {
		f = l0
		g = l1
		e = b
		h = cy
		i = cx
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(cz)+16)) = cy
	AA = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(cz)+20)) = AA
	g5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = g5
	g6 = m.Env.PyList_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = g6
	if g6 == g5 {
		f = l0
		g = l1
		e = b
		h = g5
		i = cx
		goto a
	}
	AB = *(*int32)(unsafe.Add(a, uint32(g6)+12))
	*(*int32)(unsafe.Add(a, uint32(AB))) = cz
	AC = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = AC
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	goto v
eF:
	nI = b + 116
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = g8
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	AD = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	g9 = AD
gj:
	bg = *(*int32)(unsafe.Add(a, uint32(g9)))
	if bg == 0 {
		goto gk
	}
	AE = m.G5
	if bg != AE {
		goto gl
	}
gk:
	nJ = *(*int32)(unsafe.Add(a, uint32(g9)+4))
	if nJ != 0 {
		g9 = nJ
		goto gj
	}
	ha = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ha
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ha
	nM = ha
gm:
	nN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = nN
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = nM
	nO = m.G1
	AG = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[121])))
	hc = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[145])))
	AH = *(*int32)(unsafe.Add(a, uint32(hc)+12))
	cA = m.Env.X_PyDict_GetItem_KnownHash(m, AG, hc, AH)
	a = m.M
	if cA == nN {
		goto gn
	}
	nP = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < nP {
		aq = cA
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = nP + 1
	aq = cA
cQ:
	AL = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	AM = m.G43
	if AL == AM {
		goto gp
	}
	bh = aq
	dO = nI
	dP = -2147483648
aY:
	nW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = nW
	AN = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = AN
	AO = Fn3427(m, bh, dO, dP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = AO
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if dQ == nW {
		goto aZ
	}
	nX = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < nX {
		goto aZ
	}
	nY = nX + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = nY
	if nY != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	nZ = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < nZ {
		goto cR
	}
	n0 = nZ + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = n0
	if n0 != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
cR:
	hg = 252
	hh = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if hh == 0 {
		s = l0
		t = l1
		r = b
		u = c
		v = hg
		goto b
	}
	AP = m.G1
	n1 = *(*int32)(unsafe.Add(a, uint32(hh)+4))
	n2 = *(*int32)(unsafe.Add(a, uint32(AP)+uint32(_consts[146])))
	bi = m.Env.X_PyType_Lookup(m, n1, n2)
	a = m.M
	if bi == 0 {
		goto ey
	}
	AQ = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	n3 = *(*int32)(unsafe.Add(a, uint32(AQ)+136))
	if n3 != 0 {
		goto gq
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < n4 {
		aQ = bi
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = n4 + 1
	aQ = bi
cS:
	n6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = n6
	AR = m.G1
	n7 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)+4))
	n9 = *(*int32)(unsafe.Add(a, uint32(AR)+uint32(_consts[147])))
	bj = m.Env.X_PyType_Lookup(m, n8, n9)
	a = m.M
	if bj == n6 {
		goto ez
	}
	oa = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	ob = *(*int32)(unsafe.Add(a, uint32(oa)+136))
	if ob != 0 {
		goto gr
	}
	oc = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < oc {
		goto gs
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = oc + 1
gs:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bj
	od = oa
	bk = bj
gt:
	AT = m.G43
	if od == AT {
		goto gu
	}
	oi = bk
	oj = -2147483648
	ok = nI
gv:
	ol = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ol
	AU = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = AU
	cC = Fn3427(m, oi, ok, oj)
	a = m.M
	dT = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if dT == ol {
		goto a0
	}
	om = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < om {
		goto a0
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = on
	if on != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	hj = *(*int32)(unsafe.Add(a, uint32(b)+164))
	oo = *(*int32)(unsafe.Add(a, uint32(hj)))
	if 1073741823 < oo {
		goto cT
	}
	op = oo + -1
	*(*int32)(unsafe.Add(a, uint32(hj))) = op
	if op != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, hj)
	a = m.M
cT:
	oq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = oq
	if cC == oq {
		bm = aQ
		goto u
	}
	or = Fn3655(m, l0, cC, b+172)
	a = m.M
	os = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < os {
		goto cU
	}
	ot = os + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = ot
	if ot != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
cU:
	if or == 1 {
		goto gw
	}
	if or != 0 {
		bm = aQ
		goto u
	}
	AV = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	AW = *(*int32)(unsafe.Add(a, uint32(b)+160))
	hk = AV
	cD = AW
	hl = aQ
	goto aE
gl:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bg
	nK = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < nK {
		goto gx
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = nK + 1
gx:
	hb = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = hb
	nL = *(*int32)(unsafe.Add(a, uint32(hb)))
	if 1073741823 < nL {
		goto gy
	}
	*(*int32)(unsafe.Add(a, uint32(hb))) = nL + 1
gy:
	AF = m.Env.PyException_GetTraceback(m, bg)
	a = m.M
	nM = AF
	goto gm
gn:
	nQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if nQ == 0 {
		goto cV
	}
	AI = m.G11
	AJ = *(*int32)(unsafe.Add(a, uint32(AI)))
	AK = m.Env.PyErr_GivenExceptionMatches(m, nQ, AJ)
	a = m.M
	if AK != 0 {
		goto gz
	}
	s = l0
	t = l1
	r = b
	u = c
	v = 252
	goto b
cV:
	nR = Fn3440(m, hc)
	a = m.M
	if nR != 0 {
		aq = nR
		goto cQ
	}
	s = l0
	t = l1
	r = b
	u = c
	v = 252
	goto b
gz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cV
gp:
	hd = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hd
	cB = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	nS = *(*int32)(unsafe.Add(a, uint32(hd)))
	if 1073741823 < nS {
		goto gA
	}
	*(*int32)(unsafe.Add(a, uint32(hd))) = nS + 1
gA:
	nT = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < nT {
		goto gB
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = nT + 1
gB:
	he = 1
	hf = b + 112
	nU = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < nU {
		bh = cB
		dO = hf
		dP = he
		goto aY
	}
	nV = nU + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = nV
	if nV != 0 {
		bh = cB
		dO = hf
		dP = he
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	bh = cB
	dO = hf
	dP = he
	goto aY
gq:
	n5 = m.T0[n3].(func(*base.Module, int32, int32, int32) int32)(m, bi, hh, n1)
	a = m.M
	if n5 == 0 {
		s = l0
		t = l1
		r = b
		u = c
		v = hg
		goto b
	}
	aQ = n5
	goto cS
gr:
	dR = m.T0[ob].(func(*base.Module, int32, int32, int32) int32)(m, bj, n7, n8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dR
	if dR == 0 {
		bm = aQ
		goto u
	}
	AS = *(*int32)(unsafe.Add(a, uint32(dR)+4))
	od = AS
	bk = dR
	goto gt
gu:
	hi = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hi
	dS = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	oe = *(*int32)(unsafe.Add(a, uint32(hi)))
	if 1073741823 < oe {
		goto gC
	}
	*(*int32)(unsafe.Add(a, uint32(hi))) = oe + 1
gC:
	of = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < of {
		goto gD
	}
	*(*int32)(unsafe.Add(a, uint32(dS))) = of + 1
gD:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dS
	og = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < og {
		goto cW
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = oh
	if oh != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
cW:
	oi = dS
	oj = 1
	ok = b + 112
	goto gv
gw:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = aQ
	AX = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = AX
	AY = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = AY
	AZ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = AZ
	A0 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = A0
	dU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if dU == 0 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ou = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < ou {
		goto a1
	}
	ov = ou + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = ov
	if ov != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	ac = b
	goto d
eC:
	oz = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < oz {
		goto gE
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = oz + 1
gE:
	ho = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	oA = *(*int32)(unsafe.Add(a, uint32(ho)))
	if 1073741823 < oA {
		goto gF
	}
	*(*int32)(unsafe.Add(a, uint32(ho))) = oA + 1
gF:
	A3 = m.Env.PyException_GetTraceback(m, bl)
	a = m.M
	oB = bl
	oC = ho
	oD = A3
	goto eD
o:
	rq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = rq
	ep = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if ep == rq {
		goto a2
	}
	rr = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < rr {
		goto a2
	}
	rs = rr + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = rs
	if rs != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
a2:
	rt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = rt
	eq = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if eq == rt {
		goto a3
	}
	ru = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < ru {
		goto a3
	}
	rv = ru + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = rv
	if rv != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
a3:
	rw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = rw
	er = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if er == rw {
		goto a4
	}
	rx = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < rx {
		goto a4
	}
	ry = rx + -1
	*(*int32)(unsafe.Add(a, uint32(er))) = ry
	if ry != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
a4:
	rz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = rz
	es = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if es == rz {
		goto a5
	}
	rA = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < rA {
		goto a5
	}
	rB = rA + -1
	*(*int32)(unsafe.Add(a, uint32(es))) = rB
	if rB != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
a5:
	rC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = rC
	if aw == rC {
		goto a6
	}
	rD = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < rD {
		goto a6
	}
	rE = rD + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = rE
	if rE != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
a6:
	rF = m.G1
	Fn3437(m, rF+44790, bP, rF+1025)
	a = m.M
	Fn3634(m, l1, b+164, b+168, b+156)
	a = m.M
	CK = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = CK
	CL = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = CL
	CM = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = CM
	et = m.Env.PyTuple_FromArray(m, b+112, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = et
	if et == 0 {
		bR = ar
		ax = as
		ay = at
		goto l
	}
	CN = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	rG = *(*int32)(unsafe.Add(a, uint32(CN)+64))
	if rG != 0 {
		goto gG
	}
	CO = m.Env.PyObject_Call(m, ae, et, int32(0))
	a = m.M
	br = CO
cX:
	rI = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < rI {
		goto cY
	}
	rJ = rI + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = rJ
	if rJ != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
cY:
	ib = *(*int32)(unsafe.Add(a, uint32(b)+160))
	rK = *(*int32)(unsafe.Add(a, uint32(ib)))
	if 1073741823 < rK {
		goto cZ
	}
	rL = rK + -1
	*(*int32)(unsafe.Add(a, uint32(ib))) = rL
	if rL != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, ib)
	a = m.M
cZ:
	rM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = rM
	if br == rM {
		bR = ar
		ax = as
		ay = at
		goto l
	}
	rN = Fn3655(m, l0, br, b+172)
	a = m.M
	rO = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < rO {
		goto c0
	}
	rP = rO + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = rP
	if rP != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
c0:
	if rN == 1 {
		goto gH
	}
	if rN != 0 {
		bR = ar
		ax = as
		ay = at
		goto l
	}
	CV = *(*int32)(unsafe.Add(a, uint32(b)+172))
	rQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = rQ
	af = CV
	cT = ar
	bQ = rQ
	aX = as
	aY = at
	goto az
c1:
	if cQ == 0 {
		aw = cR
		bP = cS
		goto o
	}
	ro = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < ro {
		aw = cR
		bP = cS
		goto o
	}
	rp = ro + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = rp
	if rp != 0 {
		aw = cR
		bP = cS
		goto o
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
	aw = cR
	bP = cS
	goto o
c:
	CJ = *(*int32)(unsafe.Add(a, uint32(b)+168))
	cQ = CJ
	cR = F
	cS = G
	goto c1
a7:
	F = 0
	G = 254
	goto c
aD:
	F = 0
	G = 256
	goto c
gI:
	dW = 2
	cE = hx
	cF = eb
	E = aV
	aR = ec
	I = ed
	goto aB
c2:
	dW = 1
	cE = hx
	cF = eb
	E = aV
	aR = ec
	I = ed
	goto aB
gJ:
	CH = m.G4
	CI = *(*int32)(unsafe.Add(a, uint32(CH)))
	m.Env.PyErr_SetObject(m, CI, pV)
	a = m.M
	F = aU
	G = bM
	goto c
gK:
	rk = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < rk {
		goto c3
	}
	rl = rk + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = rl
	if rl != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	Fn3393(m, as)
	a = m.M
	Fn3393(m, ar)
	a = m.M
	Fn3393(m, at)
	a = m.M
	P = ae
	goto s
a8:
	ri = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ri {
		F = aU
		G = bM
		goto c
	}
	rj = ri + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = rj
	if rj != 0 {
		F = aU
		G = bM
		goto c
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	F = aU
	G = bM
	goto c
gL:
	CF = m.G4
	CG = *(*int32)(unsafe.Add(a, uint32(CF)))
	m.Env.PyErr_SetObject(m, CG, p1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	goto a8
b4:
	m.Env.X_Py_Dealloc(m, ia)
	a = m.M
	CE = *(*int32)(unsafe.Add(a, uint32(b)+164))
	rm = CE
	rn = ia
	goto ex
ev:
	eh = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if eh == 0 {
		goto a9
	}
	qA = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < qA {
		goto a9
	}
	qB = qA + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = qB
	if qB != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
a9:
	qC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = qC
	ei = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if ei == qC {
		goto ba
	}
	qD = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < qD {
		goto ba
	}
	qE = qD + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = qE
	if qE != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
ba:
	qF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = qF
	ej = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ej == qF {
		goto bb
	}
	qG = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < qG {
		goto bb
	}
	qH = qG + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = qH
	if qH != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
bb:
	qI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = qI
	ek = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if ek == qI {
		goto bc
	}
	qJ = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < qJ {
		goto bc
	}
	qK = qJ + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = qK
	if qK != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
bc:
	qL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = qL
	qM = m.G1
	Fn3437(m, qM+44790, 257, qM+1025)
	a = m.M
	Fn3634(m, l1, b+160, b+156, b+168)
	a = m.M
	Ca = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Ca
	Cb = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Cb
	Cc = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Cc
	bN = m.Env.PyTuple_FromArray(m, b+112, int32(3))
	a = m.M
	if bN == qL {
		goto bd
	}
	Cd = *(*int32)(unsafe.Add(a, uint32(E)+4))
	qN = *(*int32)(unsafe.Add(a, uint32(Cd)+64))
	if qN != 0 {
		goto gM
	}
	Ce = m.Env.PyObject_Call(m, E, bN, int32(0))
	a = m.M
	K = Ce
be:
	qP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < qP {
		goto c4
	}
	qQ = qP + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = qQ
	if qQ != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
c4:
	qR = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < qR {
		goto c5
	}
	qS = qR + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = qS
	if qS != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
c5:
	if K == 0 {
		goto bd
	}
	Cl = m.G31
	if K == Cl {
		goto c6
	}
	Cm = m.G30
	if K == Cm {
		goto c6
	}
	Cn = m.G5
	if K != Cn {
		goto gN
	}
c6:
	Co = m.G31
	h8 = base.B2i32(K == Co)
gO:
	qT = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < qT {
		goto c7
	}
	qU = qT + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = qU
	if qU != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
c7:
	if h8 < 0 {
		goto bd
	}
	if h8 != 0 {
		goto gP
	}
	Cq = m.Env.PyThreadState_Get(m)
	a = m.M
	Cr = *(*int32)(unsafe.Add(a, uint32(b)+160))
	Cs = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Ct = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn3467(m, Cq, Cr, Cs, Ct)
	a = m.M
	h9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = h9
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = h9
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = h9
bd:
	Fn3640(m, l1, aR, cF, I)
	a = m.M
	goto aD
eu:
	A8 = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	if A8 <= cE {
		goto gK
	}
	A9 = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	O = *(*int32)(unsafe.Add(a, uint32(A9+cE<<2)))
	oH = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < oH {
		goto gQ
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = oH + 1
gQ:
	hx = cE + 1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = O
	oI = *(*int32)(unsafe.Add(a, uint32(O)+4))
	Ba = m.G21
	if oI == Ba {
		goto gR
	}
	Bb = m.G20
	if oI != Bb {
		goto gS
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if oJ != 2 {
		cG = oJ
		goto c8
	}
	oK = *(*int32)(unsafe.Add(a, uint32(O)+12))
	hy = *(*int32)(unsafe.Add(a, uint32(oK)))
	oL = *(*int32)(unsafe.Add(a, uint32(hy)))
	if 1073741823 < oL {
		oM = oK
		goto gT
	}
	*(*int32)(unsafe.Add(a, uint32(hy))) = oL + 1
	Bc = *(*int32)(unsafe.Add(a, uint32(O)+12))
	oM = Bc
gT:
	hz = *(*int32)(unsafe.Add(a, uint32(oM)+4))
	oN = *(*int32)(unsafe.Add(a, uint32(hz)))
	if 1073741823 < oN {
		goto gU
	}
	*(*int32)(unsafe.Add(a, uint32(hz))) = oN + 1
gU:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hz
	cH = hy
c9:
	hC = *(*int32)(unsafe.Add(a, uint32(b)+160))
	oU = *(*int32)(unsafe.Add(a, uint32(hC)))
	if 1073741823 < oU {
		cI = b + 160
		cJ = cH
		goto B
	}
	oV = oU + -1
	*(*int32)(unsafe.Add(a, uint32(hC))) = oV
	oW = b + 160
	if oV == 0 {
		pc = hC
		pd = oW
		pe = cH
		goto da
	}
	cI = oW
	cJ = cH
B:
	pf = 0
	*(*int32)(unsafe.Add(a, uint32(cI))) = pf
	dY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cJ
	if dY == pf {
		goto bf
	}
	pg = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < pg {
		goto bf
	}
	ph = pg + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = ph
	if ph != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
bf:
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Bs = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Bs
	if dZ == 0 {
		goto bg
	}
	pi = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < pi {
		goto bg
	}
	pj = pi + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = pj
	if pj != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
bg:
	pk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = pk
	pl = m.G1
	Bt = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[121])))
	hI = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[134])))
	Bu = *(*int32)(unsafe.Add(a, uint32(hI)+12))
	cK = m.Env.X_PyDict_GetItem_KnownHash(m, Bt, hI, Bu)
	a = m.M
	if cK == pk {
		goto gV
	}
	pm = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < pm {
		au = cK
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = pm + 1
	au = cK
db:
	By = *(*int32)(unsafe.Add(a, uint32(au)+4))
	Bz = m.G43
	if By == Bz {
		goto gW
	}
	bn = au
	d0 = -2147483648
	d1 = fw
bh:
	pt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = pt
	BA = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = BA
	BB = Fn3427(m, bn, d1, d0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = BB
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if d2 == pt {
		goto bi
	}
	pu = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < pu {
		goto bi
	}
	pv = pu + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = pv
	if pv != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	pw = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < pw {
		goto dc
	}
	px = pw + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = px
	if px != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
dc:
	py = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if py == 0 {
		goto a7
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = py
	if d3 == 0 {
		goto bj
	}
	pz = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < pz {
		goto bj
	}
	pA = pz + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = pA
	if pA != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	bL = *(*int32)(unsafe.Add(a, uint32(c)+96))
	pB = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < pB {
		goto gX
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = pB + 1
gX:
	BC = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = BC
	BD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = BD
	BE = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = BE
	BF = m.G1
	BG = *(*int32)(unsafe.Add(a, uint32(BF)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bL
	pC = m.Env.PyObject_VectorcallMethod(m, BG, b+112, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = pC
	pD = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < pD {
		cM = pC
		goto gY
	}
	pE = pD + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = pE
	if pE != 0 {
		goto gZ
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
gZ:
	BH = *(*int32)(unsafe.Add(a, uint32(b)+160))
	cM = BH
gY:
	if cM != 0 {
		goto g0
	}
	F = 0
	G = 255
	goto c
da:
	m.Env.X_Py_Dealloc(m, pc)
	a = m.M
	cI = pd
	cJ = pe
	goto B
gS:
	oX = m.Env.PyObject_GetIter(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = oX
	oY = 253
	if oX != 0 {
		goto g1
	}
	aw = 0
	bP = oY
	goto o
g2:
	dX = *(*int32)(unsafe.Add(a, uint32(O)+16))
	oS = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < oS {
		goto g3
	}
	*(*int32)(unsafe.Add(a, uint32(dX))) = oS + 1
g3:
	hB = *(*int32)(unsafe.Add(a, uint32(O)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hB
	oT = *(*int32)(unsafe.Add(a, uint32(hB)))
	if 1073741823 < oT {
		cH = dX
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(hB))) = oT + 1
	cH = dX
	goto c9
c8:
	if cG < 3 {
		goto g4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	Bd = m.G1
	Be = m.G25
	Bf = *(*int32)(unsafe.Add(a, uint32(Be)))
	Bg = m.Env.PyErr_Format(m, Bf, Bd+123429, b+32)
	a = m.M
	F = 0
	G = 253
	goto c
gR:
	oO = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if oO == 2 {
		goto g2
	}
	cG = oO
	goto c8
g4:
	hA = 0
	oP = 253
	if cG < hA {
		F = hA
		G = oP
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cG
	oQ = m.G1
	if cG == 1 {
		goto g5
	}
	oR = 30434
g6:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = oQ + oR
	Bh = m.G25
	Bi = *(*int32)(unsafe.Add(a, uint32(Bh)))
	Bj = m.Env.PyErr_Format(m, Bi, oQ+59554, b+48)
	a = m.M
	F = hA
	G = oP
	goto c
g5:
	oR = 123923
	goto g6
g1:
	hD = *(*int32)(unsafe.Add(a, uint32(b)+160))
	oZ = *(*int32)(unsafe.Add(a, uint32(hD)))
	if 1073741823 < oZ {
		goto dd
	}
	o0 = oZ + -1
	*(*int32)(unsafe.Add(a, uint32(hD))) = o0
	if o0 != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, hD)
	a = m.M
dd:
	hE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = hE
	o1 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Bk = *(*int32)(unsafe.Add(a, uint32(o1)+4))
	hF = *(*int32)(unsafe.Add(a, uint32(Bk)+112))
	aS = m.T0[hF].(func(*base.Module, int32) int32)(m, o1)
	a = m.M
	if aS == hE {
		o3 = hE
		goto g7
	}
	Bl = *(*int32)(unsafe.Add(a, uint32(b)+168))
	o2 = m.T0[hF].(func(*base.Module, int32) int32)(m, Bl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = o2
	if o2 != 0 {
		goto g8
	}
	o3 = 1
g7:
	hG = *(*int32)(unsafe.Add(a, uint32(b)+168))
	o4 = *(*int32)(unsafe.Add(a, uint32(hG)))
	if 1073741823 < o4 {
		goto de
	}
	o5 = o4 + -1
	*(*int32)(unsafe.Add(a, uint32(hG))) = o5
	if o5 != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, hG)
	a = m.M
de:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	Bm = Fn3657(m)
	a = m.M
	if Bm != 0 {
		aw = aS
		bP = oY
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o3
	o6 = m.G1
	if aS != 0 {
		goto g9
	}
	o7 = 30434
ha:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o6 + o7
	Bn = m.G25
	Bo = *(*int32)(unsafe.Add(a, uint32(Bn)))
	Bp = m.Env.PyErr_Format(m, Bo, o6+59554, b+64)
	a = m.M
	F = aS
	G = 253
	goto c
g8:
	o8 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Bq = m.T0[hF].(func(*base.Module, int32) int32)(m, o8)
	a = m.M
	Br = Fn3658(m, Bq, 2)
	a = m.M
	if 0 <= Br {
		goto hb
	}
	cQ = o8
	cR = aS
	cS = 253
	goto c1
g9:
	o7 = 123923
	goto ha
hb:
	hH = *(*int32)(unsafe.Add(a, uint32(b)+168))
	o9 = *(*int32)(unsafe.Add(a, uint32(hH)))
	if 1073741823 < o9 {
		cI = b + 168
		cJ = aS
		goto B
	}
	pa = o9 + -1
	*(*int32)(unsafe.Add(a, uint32(hH))) = pa
	pb = b + 168
	if pa != 0 {
		cI = pb
		cJ = aS
		goto B
	}
	pc = hH
	pd = pb
	pe = aS
	goto da
gV:
	pn = m.Env.PyErr_Occurred(m)
	a = m.M
	if pn == 0 {
		goto hc
	}
	Bv = m.G11
	Bw = *(*int32)(unsafe.Add(a, uint32(Bv)))
	Bx = m.Env.PyErr_GivenExceptionMatches(m, pn, Bw)
	a = m.M
	if Bx == 0 {
		goto a7
	}
	m.Env.PyErr_Clear(m)
	a = m.M
hc:
	po = Fn3440(m, hI)
	a = m.M
	if po == 0 {
		goto a7
	}
	au = po
	goto db
gW:
	hJ = *(*int32)(unsafe.Add(a, uint32(au)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hJ
	cL = *(*int32)(unsafe.Add(a, uint32(au)+8))
	pp = *(*int32)(unsafe.Add(a, uint32(hJ)))
	if 1073741823 < pp {
		goto hd
	}
	*(*int32)(unsafe.Add(a, uint32(hJ))) = pp + 1
hd:
	pq = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < pq {
		goto he
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = pq + 1
he:
	hK = 1
	hL = b + 112
	pr = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < pr {
		bn = cL
		d0 = hK
		d1 = hL
		goto bh
	}
	ps = pr + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ps
	if ps != 0 {
		bn = cL
		d0 = hK
		d1 = hL
		goto bh
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	bn = cL
	d0 = hK
	d1 = hL
	goto bh
g0:
	pF = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < pF {
		goto df
	}
	pG = pF + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = pG
	if pG != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
df:
	pH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = pH
	pI = m.G1
	BI = *(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[121])))
	hM = *(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[149])))
	BJ = *(*int32)(unsafe.Add(a, uint32(hM)+12))
	cN = m.Env.X_PyDict_GetItem_KnownHash(m, BI, hM, BJ)
	a = m.M
	if cN == pH {
		goto hf
	}
	pJ = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < pJ {
		goto hg
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = pJ + 1
hg:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cN
	d4 = cN
hh:
	BN = *(*int32)(unsafe.Add(a, uint32(d4)+4))
	BO = m.G43
	if BN != BO {
		aT = 0
		d5 = -2147483647
		d6 = fw
		goto bk
	}
	hO = *(*int32)(unsafe.Add(a, uint32(d4)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(d4)+12))
	pM = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < pM {
		goto hi
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = pM + 1
hi:
	pN = *(*int32)(unsafe.Add(a, uint32(hO)))
	if 1073741823 < pN {
		goto hj
	}
	*(*int32)(unsafe.Add(a, uint32(hO))) = pN + 1
hj:
	hP = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hO
	hQ = 2
	hR = b + 112
	pO = *(*int32)(unsafe.Add(a, uint32(hP)))
	if 1073741823 < pO {
		aT = cO
		d5 = hQ
		d6 = hR
		goto bk
	}
	pP = pO + -1
	*(*int32)(unsafe.Add(a, uint32(hP))) = pP
	if pP != 0 {
		aT = cO
		d5 = hQ
		d6 = hR
		goto bk
	}
	m.Env.X_Py_Dealloc(m, hP)
	a = m.M
	aT = cO
	d5 = hQ
	d6 = hR
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aT
	BP = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = BP
	BQ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	BR = Fn3427(m, BQ, d6, d5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = BR
	if aT == 0 {
		goto bl
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < pQ {
		goto bl
	}
	pR = pQ + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = pR
	if pR != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bl:
	hS = *(*int32)(unsafe.Add(a, uint32(b)+156))
	pS = *(*int32)(unsafe.Add(a, uint32(hS)))
	if 1073741823 < pS {
		goto dg
	}
	pT = pS + -1
	*(*int32)(unsafe.Add(a, uint32(hS))) = pT
	if pT != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, hS)
	a = m.M
dg:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aU
	bM = 256
	hT = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if hT == aU {
		F = aU
		G = bM
		goto c
	}
	BS = m.G1
	pU = *(*int32)(unsafe.Add(a, uint32(hT)+4))
	pV = *(*int32)(unsafe.Add(a, uint32(BS)+uint32(_consts[150])))
	bo = m.Env.X_PyType_Lookup(m, pU, pV)
	a = m.M
	if bo == 0 {
		goto gJ
	}
	BT = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	pW = *(*int32)(unsafe.Add(a, uint32(BT)+136))
	if pW != 0 {
		goto hk
	}
	pX = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < pX {
		aV = bo
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = pX + 1
	aV = bo
dh:
	BU = m.G1
	pZ = *(*int32)(unsafe.Add(a, uint32(b)+160))
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)+4))
	p1 = *(*int32)(unsafe.Add(a, uint32(BU)+uint32(_consts[151])))
	bp = m.Env.X_PyType_Lookup(m, p0, p1)
	a = m.M
	if bp == 0 {
		goto gL
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)+136))
	if p3 != 0 {
		goto hl
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < p4 {
		goto hm
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = p4 + 1
hm:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bp
	hU = bp
	p5 = p2
hn:
	BW = m.G43
	if p5 != BW {
		aW = 0
		d8 = fw
		d9 = -2147483648
		goto bm
	}
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(hU)+12))
	p6 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < p6 {
		goto ho
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = p6 + 1
ho:
	p7 = *(*int32)(unsafe.Add(a, uint32(hV)))
	if 1073741823 < p7 {
		goto hp
	}
	*(*int32)(unsafe.Add(a, uint32(hV))) = p7 + 1
hp:
	hW = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = hV
	hX = 1
	hY = b + 112
	p8 = *(*int32)(unsafe.Add(a, uint32(hW)))
	if 1073741823 < p8 {
		aW = cP
		d8 = hY
		d9 = hX
		goto bm
	}
	p9 = p8 + -1
	*(*int32)(unsafe.Add(a, uint32(hW))) = p9
	if p9 != 0 {
		aW = cP
		d8 = hY
		d9 = hX
		goto bm
	}
	m.Env.X_Py_Dealloc(m, hW)
	a = m.M
	aW = cP
	d8 = hY
	d9 = hX
bm:
	qa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = qa
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aW
	BX = *(*int32)(unsafe.Add(a, uint32(b)+168))
	BY = Fn3427(m, BX, d8, d9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = BY
	if aW == qa {
		goto bn
	}
	qb = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < qb {
		goto bn
	}
	qc = qb + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = qc
	if qc != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bn:
	hZ = *(*int32)(unsafe.Add(a, uint32(b)+168))
	qd = *(*int32)(unsafe.Add(a, uint32(hZ)))
	if 1073741823 < qd {
		goto di
	}
	qe = qd + -1
	*(*int32)(unsafe.Add(a, uint32(hZ))) = qe
	if qe != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, hZ)
	a = m.M
di:
	qf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = qf
	ea = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if ea == qf {
		goto a8
	}
	qg = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < qg {
		goto dj
	}
	qh = qg + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = qh
	if qh != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	qi = *(*int32)(unsafe.Add(a, uint32(h0)))
	if 1073741823 < qi {
		goto dk
	}
	qj = qi + -1
	*(*int32)(unsafe.Add(a, uint32(h0))) = qj
	if qj != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, h0)
	a = m.M
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	BZ = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	h1 = BZ
hq:
	bq = *(*int32)(unsafe.Add(a, uint32(h1)))
	if bq == 0 {
		goto hr
	}
	B0 = m.G5
	if bq != B0 {
		goto hs
	}
hr:
	qk = *(*int32)(unsafe.Add(a, uint32(h1)+4))
	if qk != 0 {
		h1 = qk
		goto hq
	}
	h2 = 0
	eb = h2
	ec = h2
	ed = h2
ht:
	ee = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ee
	qn = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < qn {
		qo = ee
		goto hu
	}
	*(*int32)(unsafe.Add(a, uint32(ee))) = qn + 1
	B2 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	qo = B2
hu:
	h4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h4
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = qo
	B3 = m.G1
	B4 = *(*int32)(unsafe.Add(a, uint32(B3)+uint32(_consts[152])))
	qp = m.Env.PyObject_VectorcallMethod(m, B4, b+112, int32(-2147483647), h4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = qp
	ef = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if ef == h4 {
		h5 = qp
		goto hv
	}
	qq = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < qq {
		goto dl
	}
	qr = qq + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = qr
	if qr != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
dl:
	B5 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	h5 = B5
hv:
	qs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = qs
	if h5 == qs {
		goto c2
	}
	qt = Fn3655(m, l0, h5, b+172)
	a = m.M
	h6 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	qu = *(*int32)(unsafe.Add(a, uint32(h6)))
	if 1073741823 < qu {
		goto dm
	}
	qv = qu + -1
	*(*int32)(unsafe.Add(a, uint32(h6))) = qv
	if qv != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, h6)
	a = m.M
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	if qt == 1 {
		goto hw
	}
	if qt != 0 {
		goto c2
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	qw = *(*int32)(unsafe.Add(a, uint32(h7)))
	if 1073741823 < qw {
		goto dn
	}
	qx = qw + -1
	*(*int32)(unsafe.Add(a, uint32(h7))) = qx
	if qx != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, h7)
	a = m.M
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	goto gI
hf:
	pK = m.Env.PyErr_Occurred(m)
	a = m.M
	if pK == 0 {
		goto do
	}
	BK = m.G11
	BL = *(*int32)(unsafe.Add(a, uint32(BK)))
	BM = m.Env.PyErr_GivenExceptionMatches(m, pK, BL)
	a = m.M
	if BM != 0 {
		goto hx
	}
	pL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = pL
	F = pL
	G = 256
	goto c
do:
	hN = Fn3440(m, hM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hN
	if hN == 0 {
		goto aD
	}
	d4 = hN
	goto hh
hx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto do
hk:
	pY = m.T0[pW].(func(*base.Module, int32, int32, int32) int32)(m, bo, hT, pU)
	a = m.M
	if pY == 0 {
		F = aU
		G = bM
		goto c
	}
	aV = pY
	goto dh
hl:
	d7 = m.T0[p3].(func(*base.Module, int32, int32, int32) int32)(m, bp, pZ, p0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d7
	if d7 == 0 {
		goto a8
	}
	BV = *(*int32)(unsafe.Add(a, uint32(d7)+4))
	hU = d7
	p5 = BV
	goto hn
hs:
	ql = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ql {
		goto hy
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = ql + 1
hy:
	h3 = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	qm = *(*int32)(unsafe.Add(a, uint32(h3)))
	if 1073741823 < qm {
		goto hz
	}
	*(*int32)(unsafe.Add(a, uint32(h3))) = qm + 1
hz:
	B1 = m.Env.PyException_GetTraceback(m, bq)
	a = m.M
	eb = bq
	ec = h3
	ed = B1
	goto ht
hw:
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = ed
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = eb
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = ec
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = aV
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = at
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = ar
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = as
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = ae
	B6 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = B6
	B7 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = B7
	B8 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = B8
	B9 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = B9
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = hx
	eg = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if eg == 0 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	qy = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < qy {
		goto bo
	}
	qz = qy + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = qz
	if qz != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
bo:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	ac = b
	goto d
gP:
	el = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if el == 0 {
		goto bp
	}
	qV = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < qV {
		goto bp
	}
	qW = qV + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = qW
	if qW != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
bp:
	qX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = qX
	em = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if em == qX {
		goto bq
	}
	qY = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < qY {
		goto bq
	}
	qZ = qY + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = qZ
	if qZ != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
bq:
	q0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = q0
	en = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if en == q0 {
		goto br
	}
	q1 = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < q1 {
		goto br
	}
	q2 = q1 + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = q2
	if q2 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
br:
	q3 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	eo = *(*int32)(unsafe.Add(a, uint32(q3)))
	*(*int32)(unsafe.Add(a, uint32(q3))) = cF
	q4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = q4
	if eo == q4 {
		goto bs
	}
	q5 = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < q5 {
		goto bs
	}
	q6 = q5 + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = q6
	if q6 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
bs:
	if aR == 0 {
		goto bt
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < q7 {
		goto bt
	}
	q8 = q7 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = q8
	if q8 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bt:
	if I == 0 {
		bO = I
		goto t
	}
	q9 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < q9 {
		bO = I
		goto t
	}
	ra = q9 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ra
	if ra == 0 {
		ia = I
		goto b4
	}
	bO = I
	goto t
gM:
	Cf = m.G1
	Cg = m.Env.Py_EnterRecursiveCall(m, Cf+19374)
	a = m.M
	if Cg != 0 {
		K = 0
		goto be
	}
	qO = m.T0[qN].(func(*base.Module, int32, int32, int32) int32)(m, E, bN, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if qO != 0 {
		K = qO
		goto be
	}
	Ch = m.Env.PyErr_Occurred(m)
	a = m.M
	if Ch != 0 {
		goto hA
	}
	Ci = m.G1
	Cj = m.G12
	Ck = *(*int32)(unsafe.Add(a, uint32(Cj)))
	m.Env.PyErr_SetString(m, Ck, Ci+55649)
	a = m.M
hA:
	K = 0
	goto be
gN:
	Cp = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	h8 = Cp
	goto gO
ew:
	Cx = m.G1
	Cy = m.Env.Py_EnterRecursiveCall(m, Cx+19374)
	a = m.M
	if Cy != 0 {
		av = 0
		goto aC
	}
	rd = m.T0[rc].(func(*base.Module, int32, int32, int32) int32)(m, E, rb, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if rd != 0 {
		av = rd
		goto aC
	}
	Cz = m.Env.PyErr_Occurred(m)
	a = m.M
	if Cz != 0 {
		goto hB
	}
	CA = m.G1
	CB = m.G12
	CC = *(*int32)(unsafe.Add(a, uint32(CB)))
	m.Env.PyErr_SetString(m, CC, CA+55649)
	a = m.M
hB:
	av = 0
	goto aC
gG:
	CP = m.G1
	CQ = m.Env.Py_EnterRecursiveCall(m, CP+19374)
	a = m.M
	if CQ != 0 {
		goto dp
	}
	rH = m.T0[rG].(func(*base.Module, int32, int32, int32) int32)(m, ae, et, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if rH != 0 {
		br = rH
		goto cX
	}
	CR = m.Env.PyErr_Occurred(m)
	a = m.M
	if CR != 0 {
		goto dp
	}
	CS = m.G1
	CT = m.G12
	CU = *(*int32)(unsafe.Add(a, uint32(CT)))
	m.Env.PyErr_SetString(m, CU, CS+55649)
	a = m.M
dp:
	br = 0
	goto cX
gH:
	CW = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = CW
	CX = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = CX
	CY = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = CY
	CZ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = CZ
	C0 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = C0
	rR = 0
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = rR
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = at
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = ar
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = as
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = rR
	C1 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = C1
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	ac = b
	goto d
es:
	C6 = m.Env.PyObject_IsTrue(m, af)
	a = m.M
	ic = C6
	goto et
ep:
	De = m.G1
	Df = m.Env.Py_EnterRecursiveCall(m, De+19374)
	a = m.M
	if Df != 0 {
		goto dq
	}
	sj = m.T0[si].(func(*base.Module, int32, int32, int32) int32)(m, P, sh, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if sj != 0 {
		bs = sj
		goto bY
	}
	Dg = m.Env.PyErr_Occurred(m)
	a = m.M
	if Dg != 0 {
		goto dq
	}
	Dh = m.G1
	Di = m.G12
	Dj = *(*int32)(unsafe.Add(a, uint32(Di)))
	m.Env.PyErr_SetString(m, Dj, Dh+55649)
	a = m.M
dq:
	bs = 0
	goto bY
eq:
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = 0
	Dl = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = Dl
	Dm = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = Dm
	Dn = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = Dn
	eA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if eA == 0 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	sq = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < sq {
		goto bu
	}
	sr = sq + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = sr
	if sr != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
bu:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 6
	ac = b
	goto d
em:
	eF = *(*int32)(unsafe.Add(a, uint32(d)+144))
	if eF == 0 {
		goto bv
	}
	sH = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < sH {
		goto bv
	}
	sI = sH + -1
	*(*int32)(unsafe.Add(a, uint32(eF))) = sI
	if sI != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
bv:
	sJ = 0
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = sJ
	eG = *(*int32)(unsafe.Add(a, uint32(d)+148))
	if eG == sJ {
		goto bw
	}
	sK = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < sK {
		goto bw
	}
	sL = sK + -1
	*(*int32)(unsafe.Add(a, uint32(eG))) = sL
	if sL != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, eG)
	a = m.M
bw:
	sM = 0
	*(*int32)(unsafe.Add(a, uint32(d)+148)) = sM
	eH = *(*int32)(unsafe.Add(a, uint32(d)+152))
	if eH == sM {
		goto bx
	}
	sN = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < sN {
		goto bx
	}
	sO = sN + -1
	*(*int32)(unsafe.Add(a, uint32(eH))) = sO
	if sO != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
bx:
	sP = 0
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = sP
	DC = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(l)+68))
	bU = *(*int32)(unsafe.Add(a, uint32(DC)+uint32(_consts[118])))
	if bU == sP {
		goto dr
	}
	DD = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(DD)+uint32(_consts[119])))
	if il == 4 {
		goto hC
	}
	switch il + -128 {
	case 0:
		goto hD
	case 1:
		goto dr
	case 2:
		goto hE
	default:
	}
	switch il + -1 {
	case 0:
		goto hF
	default:
	case 2:
		goto hG
	}
dr:
	DN = m.G0
	cY = DN - 16
	m.G0 = cY
	DO = m.G1
	sR = *(*int32)(unsafe.Add(a, uint32(DO)+uint32(_consts[120])))
	if sR != 0 {
		sT = sR
		goto hH
	}
	sS = 0
	DP = Fn3668(m)
	a = m.M
	if DP < sS {
		sU = sS
		goto hI
	}
	DQ = m.G1
	DR = *(*int32)(unsafe.Add(a, uint32(DQ)+uint32(_consts[120])))
	sT = DR
hH:
	*(*int32)(unsafe.Add(a, uint32(cY)+12)) = bT
	*(*int32)(unsafe.Add(a, uint32(cY)+8)) = 0
	DS = Fn3427(m, sT, cY+12, -2147483647)
	a = m.M
	sU = DS
hI:
	m.G0 = cY + 16
	ag = sU
w:
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = ag
	if ag != 0 {
		goto hJ
	}
	f = o
	g = p
	e = d
	h = 0
	i = 272
	goto a
eo:
	sw = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < sw {
		goto ds
	}
	sx = sw + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = sx
	if sx != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
ds:
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = 0
	if sv != 1 {
		goto hK
	}
	ie = *(*int32)(unsafe.Add(a, uint32(l)+68))
	Dr = *(*int32)(unsafe.Add(a, uint32(ie)+8))
	if Dr == 0 {
		goto hL
	}
	Ds = *(*int32)(unsafe.Add(a, uint32(ie)+12))
	eC = *(*int32)(unsafe.Add(a, uint32(Ds)))
	sy = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < sy {
		e0 = eC
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(eC))) = sy + 1
	e0 = eC
	goto x
hK:
	*(*int32)(unsafe.Add(a, uint32(d)+164)) = 0
	Dt = m.G1
	Du = *(*int32)(unsafe.Add(a, uint32(Dt)+uint32(_consts[153])))
	cV = Fn3422(m, Du)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = cV
	if cV != 0 {
		goto hM
	}
	s = o
	t = p
	r = d
	u = l
	v = 263
	goto b
hL:
	sz = Fn3630(m, ie, 0)
	a = m.M
	if sz != 0 {
		e0 = sz
		goto x
	}
	aA = o
	aB = p
	Z = d
	aC = l
	aD = 261
	goto k
hM:
	Dv = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	Dw = m.G43
	if Dv == Dw {
		goto hN
	}
	eD = d + 116
	cX = 0
	eE = -2147483646
by:
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = cX
	Dx = *(*int32)(unsafe.Add(a, uint32(l)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = Dx
	Dy = m.G1
	Dz = *(*int32)(unsafe.Add(a, uint32(Dy)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = Dz
	DA = *(*int32)(unsafe.Add(a, uint32(d)+160))
	DB = Fn3427(m, DA, eD, eE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = DB
	Fn3393(m, cX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+164)) = 0
	ik = *(*int32)(unsafe.Add(a, uint32(d)+160))
	sE = *(*int32)(unsafe.Add(a, uint32(ik)))
	if 1073741823 < sE {
		goto dt
	}
	sF = sE + -1
	*(*int32)(unsafe.Add(a, uint32(ik))) = sF
	if sF != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, ik)
	a = m.M
dt:
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = 0
	sG = *(*int32)(unsafe.Add(a, uint32(d)+168))
	if sG != 0 {
		e0 = sG
		goto x
	}
	aA = o
	aB = p
	Z = d
	aC = l
	aD = 263
	goto k
hN:
	ig = *(*int32)(unsafe.Add(a, uint32(cV)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	sA = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < sA {
		goto hO
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = sA + 1
hO:
	sB = *(*int32)(unsafe.Add(a, uint32(ig)))
	if 1073741823 < sB {
		goto hP
	}
	*(*int32)(unsafe.Add(a, uint32(ig))) = sB + 1
hP:
	ih = *(*int32)(unsafe.Add(a, uint32(d)+160))
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = ig
	ii = 3
	ij = d + 112
	sC = *(*int32)(unsafe.Add(a, uint32(ih)))
	if 1073741823 < sC {
		eD = ij
		cX = cW
		eE = ii
		goto by
	}
	sD = sC + -1
	*(*int32)(unsafe.Add(a, uint32(ih))) = sD
	if sD != 0 {
		eD = ij
		cX = cW
		eE = ii
		goto by
	}
	m.Env.X_Py_Dealloc(m, ih)
	a = m.M
	eD = ij
	cX = cW
	eE = ii
	goto by
hF:
	DK = m.G1
	DL = *(*int32)(unsafe.Add(a, uint32(DK)+uint32(_consts[155])))
	DM = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, bT, DL)
	a = m.M
	ag = DM
	goto w
hG:
	DH = m.G1
	DI = *(*int32)(unsafe.Add(a, uint32(DH)+uint32(_consts[155])))
	DJ = m.T0[bU].(func(*base.Module, int32, int32, int32) int32)(m, bT, DI, 0)
	a = m.M
	ag = DJ
	goto w
hE:
	im = 0
	DG = m.T0[bU].(func(*base.Module, int32, int32, int32, int32) int32)(m, bT, im, im, im)
	a = m.M
	ag = DG
	goto w
hD:
	sQ = 0
	DF = m.T0[bU].(func(*base.Module, int32, int32, int32) int32)(m, bT, sQ, sQ)
	a = m.M
	ag = DF
	goto w
hC:
	DE = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, bT, 0)
	a = m.M
	ag = DE
	goto w
hJ:
	sV = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < sV {
		goto du
	}
	sW = sV + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = sW
	if sW != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
du:
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = 0
	cZ = *(*int32)(unsafe.Add(a, uint32(l)+100))
	DT = m.G31
	if cZ == DT {
		goto dv
	}
	DU = m.G30
	if cZ == DU {
		goto dv
	}
	DV = m.G5
	if cZ != DV {
		goto hQ
	}
dv:
	DW = m.G31
	sZ = base.B2i32(cZ == DW)
hR:
	if sZ != 0 {
		goto dw
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(l)+104))
	DX = m.G31
	if c0 == DX {
		goto dx
	}
	DY = m.G30
	if c0 == DY {
		goto dx
	}
	DZ = m.G5
	if c0 != DZ {
		goto hS
	}
dx:
	D0 = m.G31
	s2 = base.B2i32(c0 == D0)
hT:
	if s2 != 0 {
		goto dw
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(l)+84))
	D1 = m.G31
	if c1 == D1 {
		goto dy
	}
	D2 = m.G30
	if c1 == D2 {
		goto dy
	}
	D3 = m.G5
	if c1 != D3 {
		goto hU
	}
dy:
	D4 = m.G31
	s5 = base.B2i32(c1 == D4)
hV:
	if s5 == 0 {
		goto hW
	}
dw:
	D5 = *(*int32)(unsafe.Add(a, uint32(p)+92))
	in = D5
hX:
	bt = *(*int32)(unsafe.Add(a, uint32(in)))
	if bt == 0 {
		goto hY
	}
	D6 = m.G5
	if bt != D6 {
		goto hZ
	}
hY:
	s6 = *(*int32)(unsafe.Add(a, uint32(in)+4))
	if s6 != 0 {
		in = s6
		goto hX
	}
	io = 0
	Q = io
	R = io
	S = io
h0:
	s9 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = s9
	ta = m.G1
	D8 = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[121])))
	iq = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[156])))
	D9 = *(*int32)(unsafe.Add(a, uint32(iq)+12))
	c2 = m.Env.X_PyDict_GetItem_KnownHash(m, D8, iq, D9)
	a = m.M
	if c2 == s9 {
		goto h1
	}
	tb = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < tb {
		goto h2
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = tb + 1
h2:
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = c2
	eI = c2
h3:
	Ed = m.G1
	td = *(*int32)(unsafe.Add(a, uint32(Ed)+uint32(_consts[157])))
	Ee = *(*int32)(unsafe.Add(a, uint32(eI)+4))
	te = *(*int32)(unsafe.Add(a, uint32(Ee)+72))
	if te == 0 {
		goto h4
	}
	Ef = m.T0[te].(func(*base.Module, int32, int32) int32)(m, eI, td)
	a = m.M
	ah = Ef
h5:
	*(*int32)(unsafe.Add(a, uint32(d)+164)) = ah
	eJ = 276
	if ah == 0 {
		w = o
		x = p
		j = d
		J = l
		z = Q
		T = eJ
		A = R
		B = S
		goto i
	}
	is = *(*int32)(unsafe.Add(a, uint32(d)+156))
	tf = *(*int32)(unsafe.Add(a, uint32(is)))
	if 1073741823 < tf {
		goto dz
	}
	tg = tf + -1
	*(*int32)(unsafe.Add(a, uint32(is))) = tg
	if tg != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, is)
	a = m.M
dz:
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = 0
	c3 = *(*int32)(unsafe.Add(a, uint32(l)+104))
	Eh = m.G31
	if c3 == Eh {
		goto dA
	}
	Ei = m.G30
	if c3 == Ei {
		goto dA
	}
	Ej = m.G5
	if c3 != Ej {
		goto h6
	}
dA:
	Ek = m.G31
	tk = base.B2i32(c3 == Ek)
h7:
	if tk == 0 {
		goto h8
	}
	iu = *(*int32)(unsafe.Add(a, uint32(l)+104))
	tl = *(*int32)(unsafe.Add(a, uint32(iu)))
	if 1073741823 < tl {
		tm = iu
		goto h9
	}
	*(*int32)(unsafe.Add(a, uint32(iu))) = tl + 1
	En = *(*int32)(unsafe.Add(a, uint32(l)+104))
	tm = En
h9:
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = tm
bz:
	Er = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	Es = m.G43
	if Er == Es {
		goto ia
	}
	eL = d + 112 | 4
	bu = ah
	eM = -2147483647
bA:
	Et = *(*int32)(unsafe.Add(a, uint32(d)+168))
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = Et
	Eu = m.G30
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = Eu
	Ev = *(*int32)(unsafe.Add(a, uint32(d)+156))
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = Ev
	Ew = *(*int32)(unsafe.Add(a, uint32(l)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = Ew
	Ex = *(*int32)(unsafe.Add(a, uint32(l)+84))
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = Ex
	Ey = *(*int32)(unsafe.Add(a, uint32(l)+108))
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = Ey
	Ez = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(Ez)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = aZ
	if aZ == 0 {
		w = o
		x = p
		j = d
		J = l
		z = Q
		T = eJ
		A = R
		B = S
		goto i
	}
	tv = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < tv {
		goto ib
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = tv + 1
ib:
	EA = m.Env.PyObject_Vectorcall(m, bu, eL, eM, aZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = EA
	eN = *(*int32)(unsafe.Add(a, uint32(d)+168))
	if eN == 0 {
		goto bB
	}
	tw = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < tw {
		goto bB
	}
	tx = tw + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = tx
	if tx != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
bB:
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = 0
	iA = *(*int32)(unsafe.Add(a, uint32(d)+156))
	ty = *(*int32)(unsafe.Add(a, uint32(iA)))
	if 1073741823 < ty {
		goto dB
	}
	tz = ty + -1
	*(*int32)(unsafe.Add(a, uint32(iA))) = tz
	if tz != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, iA)
	a = m.M
dB:
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = 0
	tA = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < tA {
		goto dC
	}
	tB = tA + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = tB
	if tB != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
dC:
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = 0
	tC = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < tC {
		goto dD
	}
	tD = tC + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = tD
	if tD != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
dD:
	tE = 0
	*(*int32)(unsafe.Add(a, uint32(d)+164)) = tE
	tF = *(*int32)(unsafe.Add(a, uint32(d)+160))
	if tF == tE {
		w = o
		x = p
		j = d
		J = l
		z = Q
		T = eJ
		A = R
		B = S
		goto i
	}
	tG = Fn3655(m, o, tF, d+172)
	a = m.M
	iB = *(*int32)(unsafe.Add(a, uint32(d)+160))
	tH = *(*int32)(unsafe.Add(a, uint32(iB)))
	if 1073741823 < tH {
		goto dE
	}
	tI = tH + -1
	*(*int32)(unsafe.Add(a, uint32(iB))) = tI
	if tI != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, iB)
	a = m.M
dE:
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = 0
	if tG == 1 {
		goto ic
	}
	if tG != 0 {
		w = o
		x = p
		j = d
		J = l
		z = Q
		T = eJ
		A = R
		B = S
		goto i
	}
	EB = *(*int32)(unsafe.Add(a, uint32(d)+172))
	bY = o
	iC = p
	iD = EB
	a0 = d
	bZ = Q
	iE = R
	b0 = S
	goto ao
hQ:
	sX = 0
	sY = m.Env.PyObject_IsTrue(m, cZ)
	a = m.M
	if sX <= sY {
		sZ = sY
		goto hR
	}
	f = o
	g = p
	e = d
	h = sX
	i = 274
	goto a
hW:
	El = *(*int32)(unsafe.Add(a, uint32(d)+172))
	it = *(*int32)(unsafe.Add(a, uint32(l)+36))
	ti = *(*int32)(unsafe.Add(a, uint32(it)))
	if 1073741823 < ti {
		tj = it
		goto id
	}
	*(*int32)(unsafe.Add(a, uint32(it))) = ti + 1
	Em = *(*int32)(unsafe.Add(a, uint32(l)+36))
	tj = Em
id:
	*(*int32)(unsafe.Add(a, uint32(d)+172)) = tj
	Fn3393(m, El)
	a = m.M
	bb = o
	by = d
	goto g
hS:
	s0 = 0
	s1 = m.Env.PyObject_IsTrue(m, c0)
	a = m.M
	if s0 <= s1 {
		s2 = s1
		goto hT
	}
	f = o
	g = p
	e = d
	h = s0
	i = 274
	goto a
hU:
	s3 = 0
	s4 = m.Env.PyObject_IsTrue(m, c1)
	a = m.M
	if s3 <= s4 {
		s5 = s4
		goto hV
	}
	f = o
	g = p
	e = d
	h = s3
	i = 274
	goto a
hZ:
	s7 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < s7 {
		goto ie
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = s7 + 1
ie:
	ip = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	s8 = *(*int32)(unsafe.Add(a, uint32(ip)))
	if 1073741823 < s8 {
		goto ig
	}
	*(*int32)(unsafe.Add(a, uint32(ip))) = s8 + 1
ig:
	D7 = m.Env.PyException_GetTraceback(m, bt)
	a = m.M
	Q = ip
	R = bt
	S = D7
	goto h0
h1:
	tc = m.Env.PyErr_Occurred(m)
	a = m.M
	if tc == 0 {
		goto dF
	}
	Ea = m.G11
	Eb = *(*int32)(unsafe.Add(a, uint32(Ea)))
	Ec = m.Env.PyErr_GivenExceptionMatches(m, tc, Eb)
	a = m.M
	if Ec != 0 {
		goto ih
	}
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = 0
	iF = o
	iG = p
	iH = d
	iI = l
	iJ = Q
	iK = R
	iL = S
	goto an
dF:
	ir = Fn3440(m, iq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = ir
	if ir == 0 {
		iF = o
		iG = p
		iH = d
		iI = l
		iJ = Q
		iK = R
		iL = S
		goto an
	}
	eI = ir
	goto h3
ih:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto dF
h4:
	Eg = m.Env.PyObject_GetAttr(m, eI, td)
	a = m.M
	ah = Eg
	goto h5
h6:
	th = m.Env.PyObject_IsTrue(m, c3)
	a = m.M
	if 0 <= th {
		tk = th
		goto h7
	}
	w = o
	x = p
	j = d
	J = l
	z = Q
	T = 279
	A = R
	B = S
	goto i
h8:
	bV = *(*int32)(unsafe.Add(a, uint32(l)+72))
	Eo = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	Ep = m.G17
	if Eo != Ep {
		goto ii
	}
	iv = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < iv {
		to = iv
		goto ij
	}
	tn = iv + 1
	*(*int32)(unsafe.Add(a, uint32(bV))) = tn
	to = tn
ij:
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = bV
	bW = bV
	iw = to
ik:
	if 1073741823 < iw {
		goto il
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = iw + 1
il:
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = bW
	tp = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < tp {
		goto bz
	}
	tq = tp + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = tq
	if tq != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
	goto bz
ii:
	eK = m.Env.PyObject_Str(m, bV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = eK
	if eK == 0 {
		w = o
		x = p
		j = d
		J = l
		z = Q
		T = 279
		A = R
		B = S
		goto i
	}
	Eq = *(*int32)(unsafe.Add(a, uint32(eK)))
	bW = eK
	iw = Eq
	goto ik
ia:
	ix = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = ix
	bX = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	tr = *(*int32)(unsafe.Add(a, uint32(ix)))
	if 1073741823 < tr {
		goto im
	}
	*(*int32)(unsafe.Add(a, uint32(ix))) = tr + 1
im:
	ts = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ts {
		goto in
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = ts + 1
in:
	*(*int32)(unsafe.Add(a, uint32(d)+164)) = bX
	iy = 2
	iz = d + 112
	tt = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < tt {
		eL = iz
		bu = bX
		eM = iy
		goto bA
	}
	tu = tt + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = tu
	if tu != 0 {
		eL = iz
		bu = bX
		eM = iy
		goto bA
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	eL = iz
	bu = bX
	eM = iy
	goto bA
ic:
	*(*int32)(unsafe.Add(a, uint32(l)+132)) = R
	*(*int32)(unsafe.Add(a, uint32(l)+128)) = Q
	*(*int32)(unsafe.Add(a, uint32(l)+124)) = S
	eO = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if eO == 0 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 0
	tJ = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < tJ {
		goto bC
	}
	tK = tJ + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = tK
	if tK != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
bC:
	*(*int32)(unsafe.Add(a, uint32(o)+56)) = 8
	ac = d
	goto d
ek:
	EF = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	EG = *(*int32)(unsafe.Add(a, uint32(EF)+84))
	if -1 < EG {
		goto C
	}
	if -1 < t9 {
		goto C
	}
	EH = *(*int32)(unsafe.Add(a, uint32(bv)+84))
	if EH&1073741824 == 0 {
		goto C
	}
	EI = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+87)))
	if EI&64 == 0 {
		goto C
	}
	iM = *(*int32)(unsafe.Add(a, uint32(bv)+172))
	if iM == 0 {
		goto io
	}
	ua = *(*int32)(unsafe.Add(a, uint32(iM)+8))
	if ua < 1 {
		U = w
		L = x
		V = j
		W = z
		X = T
		a2 = A
		Y = B
		goto f
	}
	iN = iM + 16
	ub = ua
ip:
	EJ = *(*int32)(unsafe.Add(a, uint32(iN)))
	if EJ == a1 {
		goto am
	}
	uc = ub + -1
	if uc == 0 {
		U = w
		L = x
		V = j
		W = z
		X = T
		a2 = A
		Y = B
		goto f
	}
	iN = iN + 4
	ub = uc
	goto ip
C:
	EL = m.Env.PyErr_GivenExceptionMatches(m, bv, a1)
	a = m.M
	iP = EL
	goto bX
io:
	iO = bv
iq:
	if iO == 0 {
		goto ir
	}
	ud = *(*int32)(unsafe.Add(a, uint32(iO)+128))
	if ud != a1 {
		iO = ud
		goto iq
	}
	goto am
ir:
	EK = m.G14
	iP = base.B2i32(a1 == EK)
	goto bX
el:
	ug = m.Env.PyErr_Occurred(m)
	a = m.M
	if ug == 0 {
		goto is
	}
	EO = m.G11
	EP = *(*int32)(unsafe.Add(a, uint32(EO)))
	EQ = m.Env.PyErr_GivenExceptionMatches(m, ug, EP)
	a = m.M
	if EQ == 0 {
		iR = w
		iS = x
		iT = j
		iU = z
		iV = A
		iW = B
		goto ag
	}
	m.Env.PyErr_Clear(m)
	a = m.M
is:
	uh = Fn3440(m, iQ)
	a = m.M
	if uh != 0 {
		az = uh
		goto ae
	}
	iR = w
	iS = x
	iT = j
	iU = z
	iV = A
	iW = B
	goto ag
ei:
	iX = *(*int32)(unsafe.Add(a, uint32(az)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+168)) = iX
	iY = *(*int32)(unsafe.Add(a, uint32(az)+8))
	ui = *(*int32)(unsafe.Add(a, uint32(iX)))
	if 1073741823 < ui {
		goto it
	}
	*(*int32)(unsafe.Add(a, uint32(iX))) = ui + 1
it:
	uj = *(*int32)(unsafe.Add(a, uint32(iY)))
	if 1073741823 < uj {
		goto iu
	}
	*(*int32)(unsafe.Add(a, uint32(iY))) = uj + 1
iu:
	uk = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < uk {
		goto dG
	}
	ul = uk + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ul
	if ul != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
dG:
	c5 = iY
	um = j + 112
	un = 2
	goto ej
eg:
	uT = 0
	E9 = *(*int32)(unsafe.Add(a, uint32(l)+32))
	Fn3472(m, uS, uT, uT, E9)
	a = m.M
	i2 = *(*int32)(unsafe.Add(a, uint32(d)+156))
	uU = *(*int32)(unsafe.Add(a, uint32(i2)))
	if 1073741823 < uU {
		goto dH
	}
	uV = uU + -1
	*(*int32)(unsafe.Add(a, uint32(i2))) = uV
	if uV != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, i2)
	a = m.M
dH:
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = 0
	s = o
	t = p
	r = d
	u = l
	v = 265
	goto b
ea:
	Fd = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	Fe = *(*int32)(unsafe.Add(a, uint32(Fd)+84))
	if -1 < Fe {
		goto D
	}
	if -1 < vd {
		goto D
	}
	Ff = *(*int32)(unsafe.Add(a, uint32(bx)+84))
	if Ff&1073741824 == 0 {
		goto D
	}
	Fg = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+87)))
	if Fg&64 == 0 {
		goto D
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(bx)+172))
	if i3 == 0 {
		goto iv
	}
	ve = *(*int32)(unsafe.Add(a, uint32(i3)+8))
	if ve < 1 {
		a5 = C
		a6 = D
		aa = k
		a7 = q
		a8 = aE
		goto e
	}
	vf = ve
	i4 = i3 + 16
iw:
	Fh = *(*int32)(unsafe.Add(a, uint32(i4)))
	if Fh == a3 {
		goto X
	}
	vg = vf + -1
	if vg == 0 {
		a5 = C
		a6 = D
		aa = k
		a7 = q
		a8 = aE
		goto e
	}
	vf = vg
	i4 = i4 + 4
	goto iw
D:
	Fj = m.Env.PyErr_GivenExceptionMatches(m, bx, a3)
	a = m.M
	i6 = Fj
	goto bN
iv:
	i5 = bx
ix:
	if i5 == 0 {
		goto iy
	}
	vh = *(*int32)(unsafe.Add(a, uint32(i5)+128))
	if vh != a3 {
		i5 = vh
		goto ix
	}
	goto X
iy:
	Fi = m.G14
	i6 = base.B2i32(a3 == Fi)
	goto bN
eb:
	vl = m.Env.PyErr_Occurred(m)
	a = m.M
	if vl == 0 {
		goto dI
	}
	Fo = m.G11
	Fp = *(*int32)(unsafe.Add(a, uint32(Fo)))
	Fq = m.Env.PyErr_GivenExceptionMatches(m, vl, Fp)
	a = m.M
	if Fq != 0 {
		goto iz
	}
	vL = C
	vM = D
	vN = k
	vO = q
	vP = k + 140
	vQ = 268
	goto bL
dI:
	i8 = Fn3440(m, i7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+140)) = i8
	if i8 == 0 {
		a5 = C
		a6 = D
		aa = k
		a7 = q
		a8 = 268
		goto e
	}
	a4 = i8
	goto ed
iz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto dI
ee:
	fc = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	i9 = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	vm = *(*int32)(unsafe.Add(a, uint32(i9)))
	if 1073741823 < vm {
		goto iA
	}
	*(*int32)(unsafe.Add(a, uint32(i9))) = vm + 1
iA:
	vn = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < vn {
		goto iB
	}
	*(*int32)(unsafe.Add(a, uint32(fc))) = vn + 1
iB:
	*(*int32)(unsafe.Add(a, uint32(k)+140)) = fc
	vo = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < vo {
		goto dJ
	}
	vp = vo + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = vp
	if vp != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
dJ:
	b2 = i9
	c9 = fc
	vq = k + 112
	vr = 2
	goto ef
dZ:
	jg = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	wd = *(*int32)(unsafe.Add(a, uint32(jg)))
	if 1073741823 < wd {
		goto iC
	}
	*(*int32)(unsafe.Add(a, uint32(jg))) = wd + 1
iC:
	dd = *(*int32)(unsafe.Add(a, uint32(aG)+20))
	if dd != 0 {
		goto iD
	}
	jh = 0
dK:
	b4 = jh
	b5 = jg
	ji = aG
	goto d0
iD:
	we = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < we {
		jh = dd
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = we + 1
	jh = dd
	goto dK
d4:
	FP = m.G1
	FQ = *(*int32)(unsafe.Add(a, uint32(FP)+uint32(_consts[155])))
	FR = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, b6, FQ)
	a = m.M
	ai = FR
	goto q
d5:
	FM = m.G1
	FN = *(*int32)(unsafe.Add(a, uint32(FM)+uint32(_consts[155])))
	FO = m.T0[b7].(func(*base.Module, int32, int32, int32) int32)(m, b6, FN, 0)
	a = m.M
	ai = FO
	goto q
d3:
	jk = 0
	FL = m.T0[b7].(func(*base.Module, int32, int32, int32, int32) int32)(m, b6, jk, jk, jk)
	a = m.M
	ai = FL
	goto q
d2:
	wg = 0
	FK = m.T0[b7].(func(*base.Module, int32, int32, int32) int32)(m, b6, wg, wg)
	a = m.M
	ai = FK
	goto q
d1:
	FJ = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, b6, 0)
	a = m.M
	ai = FJ
	goto q
d8:
	wl = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < wl {
		goto dL
	}
	wm = wl + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = wm
	if wm != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
dL:
	wn = 0
	*(*int32)(unsafe.Add(a, uint32(n)+160)) = wn
	wo = *(*int32)(unsafe.Add(a, uint32(a9)+92))
	fn = *(*int32)(unsafe.Add(a, uint32(wo)))
	*(*int32)(unsafe.Add(a, uint32(wo))) = ji
	if fn == wn {
		goto bD
	}
	wp = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < wp {
		goto bD
	}
	wq = wp + -1
	*(*int32)(unsafe.Add(a, uint32(fn))) = wq
	if wq != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, fn)
	a = m.M
bD:
	if b5 == 0 {
		goto bE
	}
	wr = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < wr {
		goto bE
	}
	ws = wr + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = ws
	if ws != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
bE:
	if b4 == 0 {
		goto bF
	}
	wt = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < wt {
		goto bF
	}
	wu = wt + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = wu
	if wu != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
bF:
	b8 = *(*int32)(unsafe.Add(a, uint32(n)+144))
	fo = *(*int32)(unsafe.Add(a, uint32(n)+152))
	fp = *(*int32)(unsafe.Add(a, uint32(n)+148))
	if fp == 0 {
		goto dM
	}
	F1 = *(*int32)(unsafe.Add(a, uint32(fp)+20))
	if F1 == b8 {
		goto dM
	}
	F2 = m.Env.PyException_SetTraceback(m, fp, b8)
	a = m.M
dM:
	fq = *(*int32)(unsafe.Add(a, uint32(a9)+88))
	*(*int32)(unsafe.Add(a, uint32(a9)+88)) = fp
	if fq == 0 {
		goto bG
	}
	wv = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < wv {
		goto bG
	}
	ww = wv + -1
	*(*int32)(unsafe.Add(a, uint32(fq))) = ww
	if ww != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, fq)
	a = m.M
bG:
	if fo == 0 {
		goto bH
	}
	wx = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < wx {
		goto bH
	}
	wy = wx + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = wy
	if wy != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
bH:
	if b8 == 0 {
		goto bI
	}
	wz = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < wz {
		goto bI
	}
	wA = wz + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = wA
	if wA != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
bI:
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(n)+148)) = fr
	*(*int32)(unsafe.Add(a, uint32(n)+152)) = fr
	*(*int32)(unsafe.Add(a, uint32(n)+144)) = fr
	f = je
	g = a9
	e = n
	h = fr
	i = vT
	goto a
}
func Fn5726(m *base.Module, l0 int32) int32 {
	a := m.M
	var wU, b, wV, jH, wW, wX, wY, jI, jJ, gr, g6, jK, jL, jM, jN, jO int32
	var jP, g7, wZ, w0, w1, w2, g8, jQ, g9, jR, w3, jS, ha, w4, jT, w5 int32
	var jU, jV, jW, jX, jY, jZ, j0, hb, aj, e5, j1, j2, hc, w6, w7, dJ int32
	var gs, cd, w8, w9, j3, j4, xa, j5, j6, hd, e6, xb, xc, he, gt, hf int32
	var hg, gu, gv, hh, gw, hi, hj, xd, xe, j7, j8, gx, xf, gy, j9, ka int32
	var xg, kb, kc, xh, bK, kd, xi, ke, xj, kf, xk, kg, xl, kh, xm, ki int32
	var xn, kj, xo, kk, kl, km, hk, kn, ko, xp, xq, xr, kp, xs, kq, xt int32
	var kr, e7, ks, kt, ku, kv, xu, xv, hl, xw, xx, xy, kw, kx, ky, kz int32
	var kA, kB, kC, xz, xA, xB, xC, xD, xE, hm, xF, xG, xH, xI, hn, xJ int32
	var xK, kD, xL, xM, ba, ho, xN, xO, xP, xQ, xR, xS, xT, xU, xV, xW int32
	var xX, xY, xZ, x0, hp, x1, x2, hq, x3, aR, kE, kF, gz, kG, dK, kH int32
	var x4, x5, x6, kI, kJ, dL, kK, x7, x8, x9, kL, kM, kN, kO, kP, ya int32
	var hr, hs, yb, ce, kQ, yc, kR, dM, kS, yd, ye, yf, kT, kU, kV, kW int32
	var e8, yg, yh, yi, gA, kX, yj, u, e9, kY, kZ, k0, k1, aS, k2, dN int32
	var k3, yk, yl, ym, k4, k5, dO, k6, yn, yo, yp, k7, k8, dP, k9, yq int32
	var yr, ys, la, lb, dQ, lc, yt, yu, yv, ld, le, dR, lf, yw, yx, yy int32
	var lg, lh, li, lj, ht, yz, lk, yA, yB, cf, ll, yC, lm, dS, ln, yD int32
	var yE, yF, lo, lp, lq, lr, hu, yG, ls, yH, yI, cg, lt, yJ, lu, dT int32
	var lv, yK, yL, yM, lw, lx, ly, lz, hv, yN, aw, yO, yP, ch, lA, yQ int32
	var lB, dU, lC, yR, yS, yT, lD, lE, lF, lG, yU, yV, aT, yW, yX, yY int32
	var yZ, lH, lI, lJ, lK, lL, hw, y0, y1, lM, y2, ci, lN, y3, lO, dV int32
	var lP, y4, y5, y6, lQ, lR, lS, lT, lU, y7, y8, fa, lV, y9, za, dW int32
	var lW, lX, lY, lZ, zb, zc, zd, l1, l2, ze, zf, dX, hx, zg, l3, zh int32
	var cj, l4, dY, l5, l6, l7, l8, l9, fb, ma, mb, zi, zj, zk, mc, md int32
	var zl, zm, dZ, hy, zn, me, zo, ck, mf, d0, mg, mh, mi, mj, mk, gB int32
	var cl, ml, zp, zq, zr, mm, mn, zs, zt, aU, gC, zu, zv, bb, zw, zx int32
	var cm, gD, zy, zz, d1, hz, d2, hA, mo, mp, mq, mr, H, ms, mt, mu int32
	var mv, mw, mx, my, hB, i, hC, mz, mA, hD, r, hE, hF, mB, zA, zB int32
	var f, mC, zC, zD, mD, mE, gE, bc, mF, mG, zE, zF, zG, hG, fc, zH int32
	var zI, zJ, zK, bd, zL, fd, zM, zN, zO, mH, zP, zQ, mI, mJ, mK, mL int32
	var gF, be, hH, mM, zR, zS, zT, fe, zU, zV, zW, zX, bf, zY, ff, zZ int32
	var z0, z1, mN, z2, z3, mO, mP, mQ, mR, hI, d3, z4, z5, bL, bg, mS int32
	var hJ, mT, z6, z7, z8, fg, z9, Aa, Ab, Ac, cn, Ad, fh, mU, co, mV int32
	var mW, mX, mY, Ae, Af, Ag, mZ, Ah, Ai, m0, m1, m2, m3, gG, m4, Aj int32
	var Ak, cp, Al, m5, m6, Am, An, Ao, m7, m8, m9, na, nb, nc, nd, ne int32
	var Ap, Aq, aV, nf, hK, Ar, As, bh, At, Au, cq, hL, ng, Av, Aw, d4 int32
	var d5, nh, ni, nj, nk, P, nl, nm, nn, no, np, nq, nr, gH, D, ns int32
	var nt, hM, Y, nu, hN, nv, Ax, Ay, I, nw, Az, AA, nx, ny, nz, hO int32
	var AB, AC, cr, bi, nA, nB, AD, AE, AF, hP, nC, AG, AH, AI, fi, AJ int32
	var AK, AL, AM, cs, AN, fj, nD, ct, nE, nF, nG, nH, AO, AP, AQ, nI int32
	var AR, AS, nJ, nK, nL, nM, hQ, AT, AU, cu, AV, nN, nO, AW, AX, AY int32
	var nP, nQ, nR, nS, nT, nU, nV, nW, AZ, A0, cv, hR, nX, A1, A2, d6 int32
	var bj, nY, nZ, n0, n1, hS, hT, A3, A4, cw, n2, A5, A6, d7, d8, n3 int32
	var n4, n5, n6, n7, J, n8, n9, oa, ob, oc, ak, od, oe, of, aW, gI int32
	var hU, hV, og, A7, A8, bk, oh, A9, Ba, oi, oj, gJ, Bb, Bc, cx, Bd int32
	var ok, ol, Be, Bf, Bg, om, on, oo, op, oq, or, os, ot, Bh, Bi, cy int32
	var Bj, Bk, d9, ea, ou, ov, ow, ox, Q, oy, oz, oA, gK, al, oB, oC int32
	var hW, aX, hX, hY, oD, Bl, Bm, bl, oE, Bn, Bo, oF, oG, hZ, Bp, Bq int32
	var cz, Br, oH, oI, Bs, Bt, Bu, oJ, oK, oL, oM, oN, oO, oP, oQ, Bv int32
	var Bw, cA, oR, oS, Bx, By, eb, oT, oU, oV, oW, ec, oX, oY, oZ, o0 int32
	var o1, o2, K, h0, o3, o4, o5, am, o6, o7, o8, o9, h1, aY, h2, h3 int32
	var pa, Bz, BA, bm, pb, BB, BC, pc, pd, pe, gL, BD, BE, cB, BF, pf int32
	var pg, BG, BH, BI, ph, pi, pj, pk, pl, pm, pn, po, ax, BJ, BK, cC int32
	var pp, h4, BL, BM, ed, ay, pq, pr, ps, pt, h5, bM, BN, BO, cD, BP int32
	var BQ, ee, bn, pu, pv, pw, px, h6, BR, BS, cE, BT, BU, ef, eg, py int32
	var pz, pA, pB, R, pC, pD, pE, pF, pG, pH, pI, h7, v, pJ, pK, h8 int32
	var S, pL, h9, pM, BV, BW, E, pN, BX, BY, pO, pP, pQ, ia, BZ, B0 int32
	var bN, bo, ib, pR, pS, B1, B2, B3, fk, B4, B5, B6, B7, cF, B8, fl int32
	var pT, cG, pU, pV, pW, pX, pY, B9, Ca, Cb, pZ, Cc, Cd, p0, p1, p2 int32
	var p3, p4, gM, Ce, Cf, cH, Cg, p5, p6, Ch, Ci, Cj, p7, p8, p9, qa int32
	var qb, qc, qd, qe, Ck, Cl, cI, qf, ic, Cm, Cn, eh, T, qg, qh, qi int32
	var qj, qk, gN, g, ql, qm, id, h, ie, ig, qn, Co, Cp, e, qo, Cq int32
	var Cr, qp, qq, bp, qr, qs, qt, qu, Cs, Ct, Cu, ih, fm, Cv, Cw, Cx int32
	var Cy, bq, Cz, fn, CA, CB, CC, qv, CD, CE, qw, qx, qy, qz, ii, br int32
	var qA, ij, qB, CF, CG, CH, fo, CI, CJ, CK, CL, bs, CM, fp, CN, CO int32
	var CP, qC, CQ, CR, qD, qE, qF, qG, CS, CT, bt, gO, aP, ik, qH, qI int32
	var CU, CV, CW, il, qJ, CX, CY, CZ, fq, C0, C1, C2, C3, bO, C4, C5 int32
	var im, qK, fr, qL, cJ, qM, qN, qO, qP, C6, C7, C8, qQ, C9, Da, qR int32
	var qS, qT, qU, in, Db, Dc, cK, Dd, qV, qW, De, Df, Dg, qX, qY, qZ int32
	var q0, q1, q2, q3, q4, Dh, Di, cL, q5, io, Dj, Dk, ei, U, q6, q7 int32
	var q8, q9, ra, ip, s, rb, rc, iq, L, rd, ir, re, Dl, Dm, w, rf int32
	var Dn, Do, rg, rh, Dp, Dq, bu, gP, aQ, ri, rj, rk, Dr, Ds, Dt, is int32
	var rl, Du, Dv, Dw, fs, Dx, Dy, Dz, DA, cM, DB, ft, rm, cN, rn, ro int32
	var rp, rq, rr, DC, DD, DE, rs, DF, DG, rt, ru, rv, rw, rx, gQ, DH int32
	var DI, cO, DJ, ry, rz, DK, DL, DM, rA, rB, rC, rD, rE, rF, rG, rH int32
	var DN, DO, cP, rI, it, DP, DQ, ej, V, rJ, rK, rL, rM, rN, gR, N int32
	var rO, rP, iu, ac, iv, iw, rQ, DR, DS, W, rR, DT, DU, rS, rT, DV int32
	var DW, cQ, bP, rU, rV, DX, DY, DZ, fu, D0, D1, D2, D3, cR, D4, fv int32
	var rW, cS, rX, rY, rZ, r0, D5, D6, D7, r1, D8, D9, r2, r3, r4, r5 int32
	var ix, Ea, Eb, cT, Ec, r6, r7, Ed, Ee, Ef, r8, r9, sa, sb, sc, sd int32
	var se, sf, Eg, Eh, ek, Ei, cU, sg, sh, Ej, Ek, el, em, si, sj, sk int32
	var sl, iy, sm, El, Em, En, sn, so, Eo, Ep, en, Eq, cV, sp, sq, Er int32
	var Es, eo, ep, sr, ss, st, su, iz, sv, Et, Eu, Ev, sw, sx, Ew, Ex int32
	var eq, Ey, cW, sy, sz, iA, sA, Ez, EA, er, es, sB, sC, sD, sE, iB int32
	var sF, EB, EC, ED, sG, sH, EE, EF, et, EG, cX, sI, sJ, EH, EI, eu int32
	var ev, sK, sL, sM, sN, iC, sO, EJ, EK, EL, sP, sQ, EM, EN, ew, EO int32
	var cY, sR, sS, EP, EQ, ex, ey, sT, sU, sV, sW, iD, sX, ER, ES, ET int32
	var sY, sZ, EU, EV, ez, EW, cZ, s0, s1, iE, s2, EX, EY, eA, eB, s3 int32
	var s4, s5, s6, gS, s7, EZ, E0, E1, s8, s9, E2, E3, aZ, ta, E4, E5 int32
	var bv, E6, E7, c0, E8, E9, eC, tb, eD, tc, td, te, tf, tg, O, th int32
	var ti, tj, tk, tl, tm, tn, gT, j, iF, to, tp, tq, F, iG, tr, iH int32
	var ts, Fa, Fb, t, tt, tu, Fc, Fd, tv, tw, tx, iI, Fe, Ff, a0, an int32
	var ty, gU, tz, Fg, Fh, Fi, tA, tB, Fj, Fk, Fl, iJ, tC, Fm, Fn, Fo int32
	var fw, Fp, Fq, Fr, Fs, bQ, Ft, Fu, iK, tD, fx, tE, c1, tF, tG, tH int32
	var tI, Fv, Fw, Fx, tJ, Fy, Fz, tK, tL, tM, tN, iL, FA, FB, c2, FC int32
	var tO, tP, FD, FE, FF, tQ, tR, tS, tT, tU, tV, tW, tX, FG, FH, c3 int32
	var FI, FJ, eE, eF, tY, tZ, t0, t1, t2, G, t3, t4, t5, iM, Z, t6 int32
	var t7, t8, t9, ao, FK, FL, az, ua, ub, uc, FM, X, ud, ue, FN, FO int32
	var uf, ug, uh, iN, FP, FQ, bR, bw, iO, ui, uj, FR, FS, FT, fy, FU int32
	var FV, FW, FX, c4, FY, fz, uk, c5, ul, um, un, uo, up, FZ, F0, F1 int32
	var uq, F2, F3, ur, us, ut, uu, F4, F5, c6, iP, F6, uv, uw, F7, F8 int32
	var F9, ux, uy, uz, uA, uB, uC, uD, uE, uF, uG, aa, Ga, Gb, ad, uH int32
	var iQ, Gc, uI, Gd, ab, fA, uJ, Ge, Gf, c7, bS, uK, uL, Gg, Gh, Gi int32
	var fB, Gj, Gk, Gl, Gm, c8, Gn, fC, uM, c9, uN, uO, uP, uQ, Go, Gp int32
	var Gq, uR, Gr, Gs, uS, uT, uU, uV, uW, uX, Gt, Gu, da, Gv, uY, uZ int32
	var Gw, Gx, Gy, u0, u1, u2, u3, u4, u5, u6, u7, Gz, GA, eG, GB, db int32
	var u8, u9, va, vb, GC, GD, eH, vc, eI, vd, ve, vf, vg, vh, vi, GE int32
	var GF, GG, vj, vk, eJ, vl, vm, GH, GI, GJ, vn, vo, vp, vq, vr, vs int32
	var vt, iR, iS, iT, iU, iV, iW, vu, vv, iX, iY, iZ, i0, bT, bU, bV int32
	var bW, bX, vw, vx, vy, vz, vA, vB, vC, vD, vE, vF, vG, vH, vI, i1 int32
	var vJ, eK, aA, aB, aC, vK, bY, bZ, b0, b1, b2, b3, fD, fE, fF, fG int32
	var vL, vM, vN, vO, vP, vQ, vR, vS, vT, vU, vV, vW, vX, vY, vZ, fH int32
	var fI, fJ, fK, fL, eL, eM, eN, eO, eP, eQ, ap, aq, ar, as, at, au int32
	var av, v0, fM, fN, fO, fP, v1, v2, i2, i3, i4, i5, i6, v3, i7, i8 int32
	var i9, ja, jb, jc, jd, je, jf, v4, v5, v6, jg, v7, v8, v9, wa, dc int32
	var dd, de, gV, gW, gX, gY, wb, jh, ji, jj, jk, jl, wc, jm, wd, jn int32
	var jo, jp, jq, jr, we, wf, wg, wh, ae, af, ag, ah, ai, wi, eR, eS int32
	var eT, eU, eV, eW, eX, js, jt, ju, wj, df, dg, dh, di, dj, dk, jv int32
	var jw, fQ, fR, fS, fT, fU, jx, gZ, g0, g1, g2, g3, wk, wl, wm, wn int32
	var wo, k, l, n, o, p, q, jy, bx, by, aD, aE, aF, aG, jz, dl int32
	var dm, dn, do, dp, dq, dr, wp, bz, bA, bB, fV, ds, dt, du, dv, dw int32
	var dx, dy, dz, b4, b5, b6, b7, b8, b9, ca, cb, cc, wq, wr, fW, fX int32
	var fY, fZ, f0, f1, f2, f3, jA, a1, a2, a3, a4, a5, a6, a7, a8, a9 int32
	var ws, wt, f4, f5, f6, f7, f8, f9, ga, gb, bC, bD, bE, bF, bG, bH int32
	var bI, bJ, wu, wv, eY, eZ, e0, e1, e2, e3, e4, dA, dB, dC, dD, dE int32
	var dF, dG, ww, wx, gc, gd, ge, gf, gg, gh, x, y, z, A, B, C int32
	var wy, wz, gi, gj, gk, gl, gm, aH, aI, aJ, aK, aL, wA, wB, gn, gp int32
	var gq, dH, wC, wD, aM, aN, aO, wE, wF, g4, dI, wG, wH, wI, jB, jC int32
	var wJ, wK, GK, GL, GM, jD, jE, wL, wM, wN, wO, c, d, GN, wP, GO int32
	var GP, jF, wQ, g5, GQ, wR, wS, GR, GS, GT, GU, GV, GW, wT, jG int32
	var GX int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = w3, zL, zY, Ad, Al, AN, AV, Bd, Br, BF, B8, Cg, Cz, CM, C4, Dd
	_, _, _, _, _, _, _, _, _, _ = DB, DJ, D4, Ec, Ft, FC, FY, F6, Gn, Gv
	wU = m.G0
	b = wU - 256
	m.G0 = b
	wV = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(wV)+uint32(_consts[159])))
	if jH == 0 {
		goto d3
	}
	if jH != l0 {
		goto d4
	}
	jG = 0
am:
	m.G0 = b + 256
	return jG
d3:
	jI = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < jI {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = jI + 1
d5:
	jJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[159]))) = l0
	gr = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[160]))) = gr
	g6 = 0
	if gr != 0 {
		goto d6
	}
	c = g6
	d = 1
a:
	GN = m.G1
	wP = *(*int32)(unsafe.Add(a, uint32(GN)+uint32(_consts[159])))
	if wP == 0 {
		goto d7
	}
	GO = m.G1
	GP = *(*int32)(unsafe.Add(a, uint32(GO)+uint32(_consts[160])))
	if c^1|base.B2i32(GP == 0) != 0 {
		g5 = wP
		goto d8
	}
	jF = m.G1
	Fn5753(m, jF+25458, d, jF+1449)
	a = m.M
	wQ = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[159])))
	if wQ == 0 {
		goto m
	}
	g5 = wQ
d8:
	GQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(GQ)+uint32(_consts[159]))) = 0
	wR = *(*int32)(unsafe.Add(a, uint32(g5)))
	if 1073741823 < wR {
		goto m
	}
	wS = wR + -1
	*(*int32)(unsafe.Add(a, uint32(g5))) = wS
	if wS != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g5)
	a = m.M
m:
	GV = m.G1
	GW = *(*int32)(unsafe.Add(a, uint32(GV)+uint32(_consts[159])))
	if GW != 0 {
		goto d9
	}
	wT = -1
ea:
	jG = wT
	goto am
d4:
	wW = m.G1
	wX = m.G6
	wY = *(*int32)(unsafe.Add(a, uint32(wX)))
	m.Env.PyErr_SetString(m, wY, wW+119197)
	a = m.M
	jG = -1
	goto am
d6:
	jK = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < jK {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(gr))) = jK + 1
eb:
	jL = m.G1
	jM = m.Env.PyImport_AddModuleRef(m, jL+24715)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[161]))) = jM
	if jM == 0 {
		c = g6
		d = 1
		goto a
	}
	jN = m.G1
	jO = m.Env.PyImport_AddModuleRef(m, jN+78811)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[162]))) = jO
	if jO == 0 {
		c = g6
		d = 1
		goto a
	}
	jP = 0
	g7 = m.G1
	wZ = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[159])))
	w0 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[161])))
	w1 = m.Env.PyObject_SetAttrString(m, wZ, g7+104650, w0)
	a = m.M
	if !(jP <= w1) {
		c = jP
		d = 1
		goto a
	}
	w2 = m.G7
	g8 = *(*int32)(unsafe.Add(a, uint32(w2)))
	if g8&-65536 == 51314688 {
		goto ec
	}
	jQ = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(g8) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(g8)>>(uint(jQ)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	g9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g9 + 25463
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g9 + 61061
	jR = b + 48
	w3 = m.Env.PyOS_snprintf(m, jR, int32(200), g9+91543, b+jQ)
	a = m.M
	jS = 1
	ha = 0
	w4 = m.Env.PyErr_WarnEx(m, ha, jR, jS)
	a = m.M
	if w4 < ha {
		c = ha
		d = jS
		goto a
	}
ec:
	jT = 0
	w5 = m.G1
	jU = m.Env.PyTuple_New(m, jT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w5)+uint32(_consts[163]))) = jU
	if jU == 0 {
		c = jT
		d = 1
		goto a
	}
	jV = 0
	jW = m.G1
	jX = m.Env.PyBytes_FromStringAndSize(m, jW+123923, jV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[164]))) = jX
	if jX == 0 {
		c = jV
		d = 1
		goto a
	}
	jY = 0
	jZ = m.G1
	j0 = m.Env.PyUnicode_FromStringAndSize(m, jZ+123923, jY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[165]))) = j0
	if j0 == 0 {
		c = jY
		d = 1
		goto a
	}
	hb = 0
	aj = m.Env.PyBytes_FromStringAndSize(m, hb, int32(2983))
	a = m.M
	if aj == hb {
		c = hb
		d = 1
		goto a
	}
	e5 = aj + 16
	j1 = 0
	j2 = j1
	hc = j1
ed:
	w6 = m.G1
	w7 = int32(*(*uint8)(unsafe.Add(a, uint32(w6+365824+hc))))
	dJ = j2
	gs = w7 | 65280
	cd = hc + 1
ee:
	if gs&1 == 0 {
		goto ef
	}
	w8 = m.G1
	w9 = int32(*(*uint8)(unsafe.Add(a, uint32(w8+365824+cd))))
	*(*uint8)(unsafe.Add(a, uint32(e5+dJ))) = uint8(w9)
	j3 = 1
	gu = dJ + j3
	gv = cd + j3
eg:
	if 2983 <= uint32(gu) {
		goto eh
	}
	if gs&512 == 0 {
		j2 = gu
		hc = gv
		goto ed
	}
	dJ = gu
	gs = int32(uint32(gs) >> 1)
	cd = gv
	goto ee
eh:
	if gv != 1530 {
		goto ei
	}
	hh = 0
	gw = hh
	hi = hh
	hj = hh
ej:
	xd = m.G1
	xe = int32(*(*uint16)(unsafe.Add(a, uint32(xd+365328+gw))))
	j7 = xe & 511
	j8 = 0
	gx = m.Env.PyUnicode_DecodeUTF8(m, e5+hi, j7, j8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gx
	if gx == j8 {
		gy = gx
		goto an
	}
	if uint32(hj) < 25 {
		gy = gx
		goto an
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	xf = *(*int32)(unsafe.Add(a, uint32(b)+48))
	gy = xf
an:
	if gy != 0 {
		goto ek
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < j9 {
		goto ao
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ka
	if ka != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ao:
	c = 0
	d = 1
	goto a
ef:
	j4 = cd + 2
	xa = m.G1
	j5 = xa + 365824 + cd
	j6 = int32(*(*int8)(unsafe.Add(a, uint32(j5))))
	hd = j6 & 255
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(j5+1))))
	if j6 <= -1 {
		goto el
	}
	he = j4
	gt = e6
	hf = hd
ap:
	hg = gt + 3
	if hg == 0 {
		goto em
	}
	base.MemoryCopy(m, e5+dJ, e5+(dJ-(hf+gt))+-3, hg)
em:
	gu = hg + dJ
	gv = he
	goto eg
el:
	if !(base.I32_extend8_s(e6) < 0) {
		he = j4
		gt = e6 & 31
		hf = e6<<2&384 + hd
		goto ap
	}
	xb = m.G1
	xc = int32(*(*uint8)(unsafe.Add(a, uint32(xb+365824+cd+2))))
	he = cd + 3
	gt = xc
	hf = e6<<7&16256 + hd
	goto ap
aq:
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	c = wN
	d = wO
	goto a
ei:
	GK = m.G1
	GL = m.G6
	GM = *(*int32)(unsafe.Add(a, uint32(GL)))
	m.Env.PyErr_SetString(m, GM, GK+89834)
	a = m.M
	jD = 1
	jE = 0
	wL = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < wL {
		c = jE
		d = jD
		goto a
	}
	wM = wL + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = wM
	if wM != 0 {
		c = jE
		d = jD
		goto a
	}
	wN = jE
	wO = jD
	goto aq
en:
	xh = m.G1
	bK = e5 + kb
	kd = m.Env.PyBytes_FromStringAndSize(m, bK, int32(10))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(xh)+uint32(_consts[166]))) = kd
	if kd == 0 {
		goto n
	}
	xi = m.G1
	ke = m.Env.PyBytes_FromStringAndSize(m, bK+10, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(xi)+uint32(_consts[167]))) = ke
	if ke == 0 {
		goto n
	}
	xj = m.G1
	kf = m.Env.PyBytes_FromStringAndSize(m, bK+15, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(xj)+uint32(_consts[168]))) = kf
	if kf == 0 {
		goto n
	}
	xk = m.G1
	kg = m.Env.PyBytes_FromStringAndSize(m, bK+22, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(xk)+uint32(_consts[169]))) = kg
	if kg == 0 {
		goto n
	}
	xl = m.G1
	kh = m.Env.PyBytes_FromStringAndSize(m, bK+29, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(xl)+uint32(_consts[170]))) = kh
	if kh == 0 {
		goto n
	}
	xm = m.G1
	ki = m.Env.PyBytes_FromStringAndSize(m, bK+34, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(xm)+uint32(_consts[171]))) = ki
	if ki == 0 {
		goto n
	}
	xn = m.G1
	kj = m.Env.PyBytes_FromStringAndSize(m, bK+46, int32(10))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(xn)+uint32(_consts[172]))) = kj
	if kj == 0 {
		goto n
	}
	xo = m.G1
	kk = m.Env.PyBytes_FromStringAndSize(m, bK+56, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(xo)+uint32(_consts[173]))) = kk
	if kk == 0 {
		goto n
	}
	kl = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < kl {
		goto ar
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = km
	if km != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ar:
	hk = 240
eo:
	kn = 1
	ko = 0
	xp = m.G1
	xq = *(*int32)(unsafe.Add(a, uint32(xp+941956+hk)))
	xr = m.Env.PyObject_Hash(m, xq)
	a = m.M
	if xr == -1 {
		c = ko
		d = kn
		goto a
	}
	kp = hk + 4
	if kp != 764 {
		hk = kp
		goto eo
	}
	xs = m.G1
	kq = m.Env.PyLong_FromLong(m, int32(65536))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(xs)+uint32(_consts[174]))) = kq
	if kq == 0 {
		c = ko
		d = kn
		goto a
	}
	xt = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = xt
	kr = 1
	e7 = m.Env.PyTuple_Pack(m, kr, b)
	a = m.M
	if e7 == 0 {
		goto ep
	}
	ks = m.G1
	kt = Fn5727(m, 0, ks+749520, e7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[175]))) = kt
	ku = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < ku {
		hl = kt
		goto eq
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(e7))) = kv
	if kv != 0 {
		goto er
	}
	m.Env.X_Py_Dealloc(m, e7)
	a = m.M
er:
	xu = m.G1
	xv = *(*int32)(unsafe.Add(a, uint32(xu)+uint32(_consts[175])))
	hl = xv
eq:
	if hl != 0 {
		kw = hl
		goto as
	}
ep:
	xw = m.Env.PyErr_Occurred(m)
	a = m.M
	if xw == 0 {
		goto es
	}
	c = kr
	d = 1
	goto a
ek:
	xg = m.G1
	*(*int32)(unsafe.Add(a, uint32(xg+941956+gw+240))) = gy
	kb = hi + j7
	kc = hj + 1
	if kc != 123 {
		gw = gw + 4
		hi = kb
		hj = kc
		goto ej
	}
	goto en
n:
	jB = 1
	jC = 0
	wJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < wJ {
		c = jC
		d = jB
		goto a
	}
	wK = wJ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = wK
	if wK == 0 {
		wN = jC
		wO = jB
		goto aq
	}
	c = jC
	d = jB
	goto a
as:
	kx = m.G1
	ky = 0
	kz = Fn5727(m, kw, kx+749608, ky)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[176]))) = kz
	if kz == ky {
		goto et
	}
	kA = m.G1
	kB = 0
	kC = Fn5727(m, kB, kA+749628, kB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[177]))) = kC
	if kC != 0 {
		goto eu
	}
et:
	xz = m.Env.PyErr_Occurred(m)
	a = m.M
	if xz != 0 {
		goto b
	}
eu:
	xA = m.Env.PyErr_Occurred(m)
	a = m.M
	if xA != 0 {
		goto b
	}
	xB = m.Env.PyErr_Occurred(m)
	a = m.M
	if xB != 0 {
		goto b
	}
	xC = m.Env.PyErr_Occurred(m)
	a = m.M
	if xC != 0 {
		goto b
	}
	xD = m.G1
	xE = *(*int32)(unsafe.Add(a, uint32(xD)+uint32(_consts[178])))
	if xE == 0 {
		goto ev
	}
	hm = m.G1
	xF = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[159])))
	xG = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[179])))
	xH = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[180])))
	xI = m.Env.PyObject_SetAttr(m, xF, xG, xH)
	a = m.M
	if xI < 0 {
		goto b
	}
ev:
	hn = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if hn == 0 {
		goto b
	}
	xJ = m.G1
	xK = m.Env.PyDict_GetItemString(m, hn, xJ+25463)
	a = m.M
	if xK != 0 {
		goto ew
	}
	kD = m.G1
	xL = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[159])))
	xM = m.Env.PyDict_SetItemString(m, hn, kD+25463, xL)
	a = m.M
	if xM < 0 {
		goto b
	}
ew:
	ba = m.G1
	ho = m.G9
	*(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[181]))) = ho
	*(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[182]))) = ho
	*(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[183]))) = ho
	*(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[184]))) = ba + 942684
	*(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[185]))) = ba + 942636
	*(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[186]))) = ba + 942624
	xN = Fn5728(m)
	a = m.M
	if xN < 0 {
		goto b
	}
	xO = Fn5729(m)
	a = m.M
	if xO < 0 {
		goto b
	}
	xP = Fn5730(m)
	a = m.M
	if xP < 0 {
		goto b
	}
	xQ = Fn5731(m)
	a = m.M
	if xQ < 0 {
		goto b
	}
	xR = Fn5732(m)
	a = m.M
	if xR < 0 {
		goto b
	}
	xS = Fn5733(m)
	a = m.M
	if xS < 0 {
		goto b
	}
	xT = Fn5734(m)
	a = m.M
	if xT < 0 {
		goto b
	}
	xU = Fn5735(m)
	a = m.M
	if xU < 0 {
		goto b
	}
	xV = Fn5736(m)
	a = m.M
	if xV < 0 {
		goto b
	}
	xW = Fn5737(m)
	a = m.M
	if xW < 0 {
		goto b
	}
	xX = Fn5738(m)
	a = m.M
	if xX < 0 {
		goto b
	}
	xY = Fn5739(m)
	a = m.M
	if xY < 0 {
		goto b
	}
	xZ = Fn5740(m)
	a = m.M
	if xZ < 0 {
		goto b
	}
	x0 = Fn5741(m)
	a = m.M
	if x0 < 0 {
		goto b
	}
	hp = m.G1
	x1 = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = x1
	x2 = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x2
	hq = 0
	x3 = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[189])))
	aR = Fn5742(m, x3, b+48, 2, hq, hq)
	a = m.M
	if aR != 0 {
		goto ex
	}
	c = 1
	d = 3
	goto a
es:
	xx = m.G1
	xy = *(*int32)(unsafe.Add(a, uint32(xx)+uint32(_consts[175])))
	kw = xy
	goto as
b:
	wI = 1
	c = wI
	d = wI
	goto a
ex:
	kE = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[188])))
	gz = 3
	kG = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[187])))
	dK = Fn5743(m, aR, kG)
	a = m.M
	if dK == 0 {
		bz = gz
		bA = hq
		bB = aR
		goto k
	}
	kH = 0
	x4 = m.G1
	x5 = *(*int32)(unsafe.Add(a, uint32(x4)+uint32(_consts[160])))
	x6 = m.Env.PyDict_SetItem(m, x5, kG, dK)
	a = m.M
	if x6 < kH {
		aD = dK
		aE = gz
		aF = kH
		aG = aR
		goto g
	}
	kI = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < kI {
		goto at
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = kJ
	if kJ != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
at:
	dL = Fn5743(m, aR, kF)
	a = m.M
	if dL == 0 {
		bx = gz
		by = aR
		goto l
	}
	kK = 0
	x7 = m.G1
	x8 = *(*int32)(unsafe.Add(a, uint32(x7)+uint32(_consts[160])))
	x9 = m.Env.PyDict_SetItem(m, x8, kF, dL)
	a = m.M
	if x9 < kK {
		aD = dL
		aE = gz
		aF = kK
		aG = aR
		goto g
	}
	kL = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < kL {
		goto au
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = kM
	if kM != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
au:
	kN = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < kN {
		goto av
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = kO
	if kO != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
av:
	kP = m.G1
	ya = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ya
	hr = 0
	hs = 1
	yb = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[191])))
	ce = Fn5742(m, yb, b+48, hs, hr, hr)
	a = m.M
	if ce != 0 {
		goto ey
	}
	c = hs
	d = 4
	goto a
E:
	if dI == 0 {
		goto O
	}
	wG = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < wG {
		goto O
	}
	wH = wG + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = wH
	if wH != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
O:
	c = 1
	d = g4
	goto a
i:
	wE = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < wE {
		g4 = aM
		dI = aN
		goto E
	}
	wF = wE + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = wF
	if wF != 0 {
		g4 = aM
		dI = aN
		goto E
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	g4 = aM
	dI = aN
	goto E
F:
	if dH == 0 {
		goto P
	}
	wC = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < wC {
		goto P
	}
	wD = wC + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = wD
	if wD != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
P:
	if gq == 0 {
		g4 = gn
		dI = gp
		goto E
	}
	aM = gn
	aN = gp
	aO = gq
	goto i
j:
	wA = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < wA {
		gn = aH
		gp = aI
		gq = aJ
		dH = aK
		goto F
	}
	wB = wA + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = wB
	if wB != 0 {
		gn = aH
		gp = aI
		gq = aJ
		dH = aK
		goto F
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	gn = aH
	gp = aI
	gq = aJ
	dH = aK
	goto F
G:
	if gm == 0 {
		gn = gi
		gp = gj
		gq = gk
		dH = gl
		goto F
	}
	aH = gi
	aI = gj
	aJ = gk
	aK = gl
	aL = gm
	goto j
d:
	wy = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < wy {
		gi = x
		gj = y
		gk = z
		gl = B
		gm = C
		goto G
	}
	wz = wy + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = wz
	if wz != 0 {
		gi = x
		gj = y
		gk = z
		gl = B
		gm = C
		goto G
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	gi = x
	gj = y
	gk = z
	gl = B
	gm = C
	goto G
H:
	if gf == 0 {
		gi = gc
		gj = gd
		gk = ge
		gl = gg
		gm = gh
		goto G
	}
	x = gc
	y = gd
	z = ge
	A = gf
	B = gg
	C = gh
	goto d
z:
	ww = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < ww {
		gc = dA
		gd = dB
		ge = dC
		gf = dD
		gg = dF
		gh = dG
		goto H
	}
	wx = ww + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = wx
	if wx != 0 {
		gc = dA
		gd = dB
		ge = dC
		gf = dD
		gg = dF
		gh = dG
		goto H
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
	gc = dA
	gd = dB
	ge = dC
	gf = dD
	gg = dF
	gh = dG
	goto H
A:
	if e2 == 0 {
		gc = eY
		gd = eZ
		ge = e0
		gf = e1
		gg = e3
		gh = e4
		goto H
	}
	dA = eY
	dB = eZ
	dC = e0
	dD = e1
	dE = e2
	dF = e3
	dG = e4
	goto z
q:
	wu = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < wu {
		eY = bC
		eZ = bD
		e0 = bE
		e1 = bF
		e2 = bG
		e3 = bI
		e4 = bJ
		goto A
	}
	wv = wu + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = wv
	if wv != 0 {
		eY = bC
		eZ = bD
		e0 = bE
		e1 = bF
		e2 = bG
		e3 = bI
		e4 = bJ
		goto A
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
	eY = bC
	eZ = bD
	e0 = bE
	e1 = bF
	e2 = bG
	e3 = bI
	e4 = bJ
	goto A
I:
	if f9 == 0 {
		eY = f4
		eZ = f5
		e0 = f6
		e1 = f7
		e2 = f8
		e3 = ga
		e4 = gb
		goto A
	}
	bC = f4
	bD = f5
	bE = f6
	bF = f7
	bG = f8
	bH = f9
	bI = ga
	bJ = gb
	goto q
o:
	ws = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ws {
		f4 = a2
		f5 = a3
		f6 = a4
		f7 = a5
		f8 = a6
		f9 = a7
		ga = a8
		gb = a9
		goto I
	}
	wt = ws + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = wt
	if wt != 0 {
		f4 = a2
		f5 = a3
		f6 = a4
		f7 = a5
		f8 = a6
		f9 = a7
		ga = a8
		gb = a9
		goto I
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	f4 = a2
	f5 = a3
	f6 = a4
	f7 = a5
	f8 = a6
	f9 = a7
	ga = a8
	gb = a9
	goto I
J:
	jA = 0
	if fW == jA {
		f4 = fX
		f5 = jA
		f6 = fY
		f7 = fZ
		f8 = f0
		f9 = f1
		ga = f2
		gb = f3
		goto I
	}
	a1 = fW
	a2 = fX
	a3 = jA
	a4 = fY
	a5 = fZ
	a6 = f0
	a7 = f1
	a8 = f2
	a9 = f3
	goto o
v:
	wq = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < wq {
		fW = b4
		fX = b5
		fY = b6
		fZ = b7
		f0 = b9
		f1 = ca
		f2 = cb
		f3 = cc
		goto J
	}
	wr = wq + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = wr
	if wr != 0 {
		fW = b4
		fX = b5
		fY = b6
		fZ = b7
		f0 = b9
		f1 = ca
		f2 = cb
		f3 = cc
		goto J
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
	fW = b4
	fX = b5
	fY = b6
	fZ = b7
	f0 = b9
	f1 = ca
	f2 = cb
	f3 = cc
	goto J
r:
	b4 = 0
	b5 = ds
	b6 = dt
	b7 = du
	b8 = dv
	b9 = dw
	ca = dx
	cb = dy
	cc = dz
	goto v
k:
	fV = 0
	ds = bz
	dt = bA
	du = fV
	dv = bB
	dw = fV
	dx = fV
	dy = fV
	dz = fV
	goto r
s:
	wp = 0
	b4 = dl
	b5 = dm
	b6 = dn
	b7 = do
	b8 = dp
	b9 = wp
	ca = wp
	cb = dq
	cc = dr
	goto v
g:
	jz = 0
	dl = aD
	dm = aE
	dn = aF
	do = jz
	dp = aG
	dq = jz
	dr = jz
	goto s
l:
	bz = bx
	bA = 0
	bB = by
	goto k
ey:
	kQ = 4
	yc = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(yc)+uint32(_consts[190])))
	dM = Fn5743(m, ce, kR)
	a = m.M
	if dM == 0 {
		bz = kQ
		bA = hr
		bB = ce
		goto k
	}
	kS = 0
	yd = m.G1
	ye = *(*int32)(unsafe.Add(a, uint32(yd)+uint32(_consts[160])))
	yf = m.Env.PyDict_SetItem(m, ye, kR, dM)
	a = m.M
	if yf < kS {
		aD = dM
		aE = kQ
		aF = kS
		aG = ce
		goto g
	}
	kT = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < kT {
		goto aw
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = kU
	if kU != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
aw:
	kV = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < kV {
		goto ax
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = kW
	if kW != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
ax:
	e8 = m.G1
	yg = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = yg
	yh = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = yh
	yi = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = yi
	GX = *(*int64)(unsafe.Add(a, uint32(e8)+uint32(_consts[195])))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = GX
	gA = 0
	kX = 5
	yj = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[196])))
	u = Fn5742(m, yj, b+48, kX, gA, gA)
	a = m.M
	if u == gA {
		c = hs
		d = kX
		goto a
	}
	e9 = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[197])))
	kZ = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[195])))
	k0 = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[194])))
	k1 = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[193])))
	aS = 5
	k2 = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[192])))
	dN = Fn5743(m, u, k2)
	a = m.M
	if dN == 0 {
		bz = aS
		bA = gA
		bB = u
		goto k
	}
	k3 = 0
	yk = m.G1
	yl = *(*int32)(unsafe.Add(a, uint32(yk)+uint32(_consts[160])))
	ym = m.Env.PyDict_SetItem(m, yl, k2, dN)
	a = m.M
	if ym < k3 {
		aD = dN
		aE = aS
		aF = k3
		aG = u
		goto g
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < k4 {
		goto ay
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = k5
	if k5 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
ay:
	dO = Fn5743(m, u, k1)
	a = m.M
	if dO == 0 {
		bx = aS
		by = u
		goto l
	}
	k6 = 0
	yn = m.G1
	yo = *(*int32)(unsafe.Add(a, uint32(yn)+uint32(_consts[160])))
	yp = m.Env.PyDict_SetItem(m, yo, k1, dO)
	a = m.M
	if yp < k6 {
		aD = dO
		aE = aS
		aF = k6
		aG = u
		goto g
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < k7 {
		goto az
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = k8
	if k8 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
az:
	dP = Fn5743(m, u, k0)
	a = m.M
	if dP == 0 {
		bx = aS
		by = u
		goto l
	}
	k9 = 0
	yq = m.G1
	yr = *(*int32)(unsafe.Add(a, uint32(yq)+uint32(_consts[160])))
	ys = m.Env.PyDict_SetItem(m, yr, k0, dP)
	a = m.M
	if ys < k9 {
		aD = dP
		aE = aS
		aF = k9
		aG = u
		goto g
	}
	la = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < la {
		goto aA
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = lb
	if lb != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
aA:
	dQ = Fn5743(m, u, kZ)
	a = m.M
	if dQ == 0 {
		bx = aS
		by = u
		goto l
	}
	lc = 0
	yt = m.G1
	yu = *(*int32)(unsafe.Add(a, uint32(yt)+uint32(_consts[160])))
	yv = m.Env.PyDict_SetItem(m, yu, kZ, dQ)
	a = m.M
	if yv < lc {
		aD = dQ
		aE = aS
		aF = lc
		aG = u
		goto g
	}
	ld = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < ld {
		goto aB
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = le
	if le != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
aB:
	dR = Fn5743(m, u, kY)
	a = m.M
	if dR == 0 {
		bx = aS
		by = u
		goto l
	}
	lf = 0
	yw = m.G1
	yx = *(*int32)(unsafe.Add(a, uint32(yw)+uint32(_consts[160])))
	yy = m.Env.PyDict_SetItem(m, yx, kY, dR)
	a = m.M
	if yy < lf {
		aD = dR
		aE = aS
		aF = lf
		aG = u
		goto g
	}
	lg = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < lg {
		goto aC
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = lh
	if lh != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
aC:
	li = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < li {
		goto aD
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = lj
	if lj != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aD:
	ht = m.G1
	yz = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = yz
	lk = 1
	yA = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[199])))
	yB = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[200])))
	cf = Fn5742(m, yA, b+48, lk, yB, 2)
	a = m.M
	if cf == 0 {
		c = lk
		d = 7
		goto a
	}
	ll = 7
	yC = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(yC)+uint32(_consts[198])))
	dS = Fn5743(m, cf, lm)
	a = m.M
	if dS == 0 {
		bx = ll
		by = cf
		goto l
	}
	ln = 0
	yD = m.G1
	yE = *(*int32)(unsafe.Add(a, uint32(yD)+uint32(_consts[160])))
	yF = m.Env.PyDict_SetItem(m, yE, lm, dS)
	a = m.M
	if yF < ln {
		aD = dS
		aE = ll
		aF = ln
		aG = cf
		goto g
	}
	lo = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < lo {
		goto aE
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = lp
	if lp != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
aE:
	lq = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < lq {
		goto aF
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = lr
	if lr != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
aF:
	hu = m.G1
	yG = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = yG
	ls = 1
	yH = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[202])))
	yI = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[203])))
	cg = Fn5742(m, yH, b+48, ls, yI, 2)
	a = m.M
	if cg == 0 {
		c = ls
		d = 8
		goto a
	}
	lt = 8
	yJ = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(yJ)+uint32(_consts[201])))
	dT = Fn5743(m, cg, lu)
	a = m.M
	if dT == 0 {
		bx = lt
		by = cg
		goto l
	}
	lv = 0
	yK = m.G1
	yL = *(*int32)(unsafe.Add(a, uint32(yK)+uint32(_consts[160])))
	yM = m.Env.PyDict_SetItem(m, yL, lu, dT)
	a = m.M
	if yM < lv {
		aD = dT
		aE = lt
		aF = lv
		aG = cg
		goto g
	}
	lw = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < lw {
		goto aG
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = lx
	if lx != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
aG:
	ly = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < ly {
		goto aH
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = lz
	if lz != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
aH:
	hv = m.G1
	yN = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = yN
	aw = 1
	yO = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[205])))
	yP = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[206])))
	ch = Fn5742(m, yO, b+48, aw, yP, aw)
	a = m.M
	if ch == 0 {
		c = aw
		d = 9
		goto a
	}
	lA = 9
	yQ = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(yQ)+uint32(_consts[204])))
	dU = Fn5743(m, ch, lB)
	a = m.M
	if dU == 0 {
		bx = lA
		by = ch
		goto l
	}
	lC = 0
	yR = m.G1
	yS = *(*int32)(unsafe.Add(a, uint32(yR)+uint32(_consts[160])))
	yT = m.Env.PyDict_SetItem(m, yS, lB, dU)
	a = m.M
	if yT < lC {
		aD = dU
		aE = lA
		aF = lC
		aG = ch
		goto g
	}
	lD = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < lD {
		goto aI
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = lE
	if lE != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
aI:
	lF = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < lF {
		goto aJ
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = lG
	if lG != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
aJ:
	yU = m.G1
	yV = *(*int32)(unsafe.Add(a, uint32(yU)+uint32(_consts[192])))
	aT = Fn5744(m, yV)
	a = m.M
	if aT == 0 {
		c = aw
		d = 11
		goto a
	}
	yW = m.G31
	if aT == yW {
		goto aK
	}
	yX = m.G30
	if aT == yX {
		goto aK
	}
	yY = m.G5
	if aT != yY {
		goto ez
	}
aK:
	yZ = m.G31
	lJ = base.B2i32(aT == yZ)
eA:
	lK = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < lK {
		goto aL
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = lL
	if lL != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aL:
	if lJ == 0 {
		goto K
	}
	hw = m.G1
	y0 = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y0
	y1 = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[208])))
	lM = 1
	y2 = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[209])))
	ci = Fn5742(m, y1, b+48, lM, y2, lM)
	a = m.M
	if ci != 0 {
		goto eB
	}
	c = 1
	d = 12
	goto a
ez:
	lH = 0
	lI = m.Env.PyObject_IsTrue(m, aT)
	a = m.M
	if lH <= lI {
		lJ = lI
		goto eA
	}
	bz = 11
	bA = lH
	bB = aT
	goto k
K:
	lU = 14
	y7 = m.G1
	y8 = *(*int32)(unsafe.Add(a, uint32(y7)+uint32(_consts[197])))
	fa = Fn5744(m, y8)
	a = m.M
	if fa == 0 {
		c = aw
		d = lU
		goto a
	}
	lV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lV
	y9 = m.G1
	za = *(*int32)(unsafe.Add(a, uint32(y9)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = za
	dW = Fn5745(m, fa, b+52, -2147483647, lV)
	a = m.M
	lW = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < lW {
		goto aM
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(fa))) = lX
	if lX != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, fa)
	a = m.M
aM:
	if dW == 0 {
		c = aw
		d = lU
		goto a
	}
	lY = 0
	lZ = m.G1
	zb = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[160])))
	zc = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[210])))
	zd = m.Env.PyDict_SetItem(m, zb, zc, dW)
	a = m.M
	if lY <= zd {
		goto eC
	}
	bz = 14
	bA = lY
	bB = dW
	goto k
eB:
	lN = 12
	y3 = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(y3)+uint32(_consts[207])))
	dV = Fn5743(m, ci, lO)
	a = m.M
	if dV == 0 {
		bx = lN
		by = ci
		goto l
	}
	lP = 0
	y4 = m.G1
	y5 = *(*int32)(unsafe.Add(a, uint32(y4)+uint32(_consts[160])))
	y6 = m.Env.PyDict_SetItem(m, y5, lO, dV)
	a = m.M
	if y6 < lP {
		aD = dV
		aE = lN
		aF = lP
		aG = ci
		goto g
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < lQ {
		goto aN
	}
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = lR
	if lR != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
aN:
	lS = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < lS {
		goto K
	}
	lT = lS + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = lT
	if lT != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
	goto K
eC:
	l1 = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < l1 {
		goto aO
	}
	l2 = l1 + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = l2
	if l2 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
aO:
	ze = m.G1
	zf = *(*int32)(unsafe.Add(a, uint32(ze)+uint32(_consts[197])))
	dX = Fn5744(m, zf)
	a = m.M
	if dX == 0 {
		c = aw
		d = 15
		goto a
	}
	hx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hx
	zg = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = zg
	l3 = m.G1
	zh = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = zh
	cj = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[212])))
	if cj == hx {
		l9 = dX
		goto eD
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < l4 {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = l4 + 1
eE:
	dY = m.Env.PyObject_Vectorcall(m, dX, b+52, int32(-2147483647), cj)
	a = m.M
	l5 = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < l5 {
		goto aP
	}
	l6 = l5 + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = l6
	if l6 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
aP:
	l7 = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < l7 {
		goto aQ
	}
	l8 = l7 + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = l8
	if l8 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
aQ:
	if dY != 0 {
		goto eF
	}
	l9 = 0
eD:
	fb = 0
	fW = l9
	fX = 15
	fY = hx
	fZ = fb
	f0 = fb
	f1 = fb
	f2 = fb
	f3 = fb
	goto J
eF:
	ma = 0
	mb = m.G1
	zi = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[160])))
	zj = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[211])))
	zk = m.Env.PyDict_SetItem(m, zi, zj, dY)
	a = m.M
	if !(ma <= zk) {
		bz = 15
		bA = ma
		bB = dY
		goto k
	}
	mc = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < mc {
		goto aR
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = md
	if md != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
aR:
	zl = m.G1
	zm = *(*int32)(unsafe.Add(a, uint32(zl)+uint32(_consts[197])))
	dZ = Fn5744(m, zm)
	a = m.M
	if dZ == 0 {
		c = aw
		d = 16
		goto a
	}
	hy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hy
	zn = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = zn
	me = m.G1
	zo = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = zo
	ck = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[214])))
	if ck == hy {
		mk = dZ
		goto eG
	}
	mf = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < mf {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = mf + 1
eH:
	d0 = m.Env.PyObject_Vectorcall(m, dZ, b+52, int32(-2147483647), ck)
	a = m.M
	mg = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < mg {
		goto aS
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = mh
	if mh != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
aS:
	mi = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < mi {
		goto aT
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = mj
	if mj != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
aT:
	if d0 != 0 {
		goto eI
	}
	mk = 0
eG:
	gB = 0
	eY = 16
	eZ = hy
	e0 = gB
	e1 = gB
	e2 = mk
	e3 = gB
	e4 = gB
	goto A
eI:
	cl = 0
	ml = m.G1
	zp = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[160])))
	zq = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[213])))
	zr = m.Env.PyDict_SetItem(m, zp, zq, d0)
	a = m.M
	if !(cl <= zr) {
		bz = 16
		bA = cl
		bB = d0
		goto k
	}
	mm = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < mm {
		goto aU
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = mn
	if mn != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
aU:
	zs = m.G1
	zt = *(*int32)(unsafe.Add(a, uint32(zs)+uint32(_consts[204])))
	aU = Fn5744(m, zt)
	a = m.M
	if aU == 0 {
		c = aw
		d = 20
		goto a
	}
	gC = 20
	zu = m.G1
	zv = *(*int32)(unsafe.Add(a, uint32(zu)+uint32(_consts[201])))
	bb = Fn5744(m, zv)
	a = m.M
	if bb == 0 {
		bz = gC
		bA = cl
		bB = aU
		goto k
	}
	zw = m.G1
	zx = *(*int32)(unsafe.Add(a, uint32(zw)+uint32(_consts[194])))
	cm = Fn5744(m, zx)
	a = m.M
	if cm == 0 {
		gD = 0
		ds = gC
		dt = cl
		du = gD
		dv = aU
		dw = bb
		dx = gD
		dy = gD
		dz = gD
		goto r
	}
	zy = m.G1
	zz = *(*int32)(unsafe.Add(a, uint32(zy)+uint32(_consts[211])))
	d1 = Fn5744(m, zz)
	a = m.M
	if d1 == 0 {
		hz = 0
		ds = gC
		dt = cl
		du = hz
		dv = aU
		dw = bb
		dx = cm
		dy = hz
		dz = hz
		goto r
	}
	d2 = Fn5746(m, cm, d1)
	a = m.M
	if d2 == 0 {
		hA = 0
		b4 = d1
		b5 = gC
		b6 = cl
		b7 = hA
		b8 = aU
		b9 = bb
		ca = cm
		cb = hA
		cc = hA
		goto v
	}
	mo = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < mo {
		goto aV
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = mp
	if mp != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
aV:
	mq = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < mq {
		goto aW
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = mr
	if mr != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d2
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aU
	H = m.Env.PyTuple_FromArray(m, b+48, int32(3))
	a = m.M
	if H != 0 {
		goto eJ
	}
	fQ = 19
	fR = cl
	fS = d2
	fT = aU
	fU = bb
L:
	jx = 0
	ds = fQ
	dt = fR
	du = fS
	dv = fT
	dw = fU
	dx = jx
	dy = jx
	dz = jx
	goto r
c:
	jy = 0
	a1 = k
	a2 = l
	a3 = jy
	a4 = jy
	a5 = n
	a6 = o
	a7 = p
	a8 = jy
	a9 = q
	goto o
aX:
	wo = 0
	k = wk
	l = wl
	n = wo
	o = wm
	p = wn
	q = wo
	goto c
M:
	k = gZ
	l = g0
	n = g1
	o = g2
	p = g3
	q = 0
	goto c
eJ:
	ms = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ms {
		goto aY
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = mt
	if mt != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aY:
	mu = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < mu {
		goto aZ
	}
	mv = mu + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = mv
	if mv != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aZ:
	mw = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < mw {
		goto a0
	}
	mx = mw + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = mx
	if mx != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
a0:
	my = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < my {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = my + 1
eK:
	hB = 19
	i = Fn5747(m, H)
	a = m.M
	if i == 0 {
		hC = 0
		k = H
		l = hB
		n = H
		o = hC
		p = hC
		q = hC
		goto c
	}
	mz = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < mz {
		goto a1
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = mA
	if mA != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
a1:
	hD = 0
	r = Fn5748(m, hD, i)
	a = m.M
	if r == hD {
		wk = H
		wl = hB
		wm = i
		wn = hD
		goto aX
	}
	hE = 0
	hF = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[215])))
	zA = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[216])))
	zB = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[217])))
	f = Fn5749(m, r, i, mB, mB, hE, zA, zB)
	a = m.M
	if f == hE {
		gZ = H
		g0 = hB
		g1 = r
		g2 = i
		g3 = hE
		goto M
	}
	if i == H {
		goto a2
	}
	mC = 0
	zC = m.G1
	zD = m.Env.PyDict_SetItemString(m, f, zC+104743, H)
	a = m.M
	if mC <= zD {
		goto a2
	}
	df = H
	dg = 19
	dh = mC
	di = r
	dj = f
	dk = i
w:
	jv = 0
	b4 = df
	b5 = dg
	b6 = dh
	b7 = di
	b8 = dj
	b9 = dk
	ca = jv
	cb = jv
	cc = jv
	goto v
Q:
	fQ = jw
	fR = 0
	fS = r
	fT = f
	fU = i
	goto L
a2:
	mD = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < mD {
		goto a3
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = mE
	if mE != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
a3:
	gE = 32
	bc = m.Env.PyDict_New(m)
	a = m.M
	if bc == 0 {
		jw = gE
		goto Q
	}
	mF = 0
	mG = m.G1
	zE = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[218])))
	zF = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[219])))
	zG = m.Env.PyDict_SetItem(m, bc, zE, zF)
	a = m.M
	if zG < mF {
		df = bc
		dg = gE
		dh = mF
		di = r
		dj = f
		dk = i
		goto w
	}
	hG = 0
	fc = m.G1
	zH = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[220])))
	zI = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[216])))
	zJ = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[160])))
	zK = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[221])))
	bd = Fn5750(m, fc+749312, hG, zH, zI, zJ, zK)
	a = m.M
	if bd == hG {
		df = bc
		dg = gE
		dh = hG
		di = r
		dj = f
		dk = i
		goto w
	}
	zL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bd)+76)) = bc
	fd = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fd {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = fd + 1
	if fd == 1073741823 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = fd
	if fd != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
R:
	zM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	zN = m.G9
	zO = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(zO)+uint32(_consts[222])))
	if zM != zN {
		goto eL
	}
	zP = m.Env.PyDict_SetItem(m, f, mH, bd)
	a = m.M
	mI = zP
eM:
	mJ = 0
	if mI < mJ {
		js = gE
		jt = mJ
		ju = bd
		goto S
	}
	mK = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < mK {
		goto a4
	}
	mL = mK + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = mL
	if mL != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
a4:
	gF = 35
	be = m.Env.PyDict_New(m)
	a = m.M
	if be == 0 {
		jw = gF
		goto Q
	}
	hH = 0
	mM = m.G1
	zR = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[218])))
	zS = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[211])))
	zT = m.Env.PyDict_SetItem(m, be, zR, zS)
	a = m.M
	if zT < hH {
		js = gF
		jt = hH
		ju = be
		goto S
	}
	fe = m.G1
	zU = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[223])))
	zV = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[216])))
	zW = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[160])))
	zX = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[224])))
	bf = Fn5750(m, fe+749328, 8, zU, zV, zW, zX)
	a = m.M
	if bf == 0 {
		js = gF
		jt = hH
		ju = be
		goto S
	}
	zY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bf)+76)) = be
	ff = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ff {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = ff + 1
	if ff == 1073741823 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = ff
	if ff != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
T:
	zZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	z0 = m.G9
	z1 = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(z1)+uint32(_consts[225])))
	if zZ != z0 {
		goto eN
	}
	z2 = m.Env.PyDict_SetItem(m, f, mN, bf)
	a = m.M
	mO = z2
eO:
	mP = 0
	if mO < mP {
		df = bf
		dg = gF
		dh = mP
		di = r
		dj = f
		dk = i
		goto w
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < mQ {
		goto a5
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = mR
	if mR != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
a5:
	hI = 0
	d3 = 41
	z4 = m.G1
	z5 = *(*int32)(unsafe.Add(a, uint32(z4)+uint32(_consts[188])))
	bL = Fn5744(m, z5)
	a = m.M
	if bL == hI {
		fQ = d3
		fR = hI
		fS = r
		fT = f
		fU = i
		goto L
	}
	bg = m.Env.PyDict_New(m)
	a = m.M
	if bg != 0 {
		goto eP
	}
	mS = 0
	ds = d3
	dt = hI
	du = r
	dv = f
	dw = i
	dx = mS
	dy = mS
	dz = bL
	goto r
eL:
	zQ = m.Env.PyObject_SetItem(m, f, mH, bd)
	a = m.M
	mI = zQ
	goto eM
S:
	wj = 0
	ds = js
	dt = jt
	du = r
	dv = f
	dw = i
	dx = ju
	dy = wj
	dz = wj
	goto r
eN:
	z3 = m.Env.PyObject_SetItem(m, f, mN, bf)
	a = m.M
	mO = z3
	goto eO
eP:
	hJ = 0
	mT = m.G1
	z6 = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[218])))
	z7 = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[211])))
	z8 = m.Env.PyDict_SetItem(m, bg, z6, z7)
	a = m.M
	if z8 < hJ {
		eR = d3
		eS = hJ
		eT = r
		eU = f
		eV = i
		eW = bg
		eX = bL
		goto x
	}
	fg = m.G1
	z9 = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[226])))
	Aa = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[216])))
	Ab = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[160])))
	Ac = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[227])))
	cn = Fn5750(m, fg+749344, 8, z9, Aa, Ab, Ac)
	a = m.M
	if cn == 0 {
		eR = d3
		eS = hJ
		eT = r
		eU = f
		eV = i
		eW = bg
		eX = bL
		goto x
	}
	Ad = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cn)+76)) = bg
	fh = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fh {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = fh + 1
	if fh == 1073741823 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = fh
	if fh != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
U:
	mU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mU
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cn
	co = Fn5745(m, bL, b+52, -2147483647, mU)
	a = m.M
	mV = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < mV {
		goto a6
	}
	mW = mV + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = mW
	if mW != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
a6:
	mX = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < mX {
		goto a7
	}
	mY = mX + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = mY
	if mY != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
a7:
	if co == 0 {
		jw = d3
		goto Q
	}
	Ae = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Af = m.G9
	Ag = m.G1
	mZ = *(*int32)(unsafe.Add(a, uint32(Ag)+uint32(_consts[228])))
	if Ae != Af {
		goto eQ
	}
	Ah = m.Env.PyDict_SetItem(m, f, mZ, co)
	a = m.M
	m0 = Ah
eR:
	m1 = 0
	if m0 < m1 {
		df = co
		dg = d3
		dh = m1
		di = r
		dj = f
		dk = i
		goto w
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < m2 {
		goto a8
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = m3
	if m3 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
a8:
	gG = 0
	m4 = 19
	Aj = m.G1
	Ak = *(*int32)(unsafe.Add(a, uint32(Aj)+uint32(_consts[215])))
	cp = Fn5751(m, r, Ak, i, f, gG, gG)
	a = m.M
	if cp == gG {
		fQ = m4
		fR = gG
		fS = r
		fT = f
		fU = i
		goto L
	}
	Al = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cp)
	a = m.M
	m5 = 0
	m6 = m.G1
	Am = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[160])))
	An = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[215])))
	Ao = m.Env.PyDict_SetItem(m, Am, An, cp)
	a = m.M
	if Ao < m5 {
		df = cp
		dg = m4
		dh = m5
		di = r
		dj = f
		dk = i
		goto w
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < m7 {
		goto a9
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = m8
	if m8 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
a9:
	m9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < m9 {
		goto ba
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = na
	if na != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ba:
	nb = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < nb {
		goto bb
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = nc
	if nc != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bb:
	nd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < nd {
		goto bc
	}
	ne = nd + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ne
	if ne != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bc:
	Ap = m.G1
	Aq = *(*int32)(unsafe.Add(a, uint32(Ap)+uint32(_consts[204])))
	aV = Fn5744(m, Aq)
	a = m.M
	if aV != 0 {
		goto eS
	}
	c = aw
	d = 55
	goto a
x:
	ds = eR
	dt = eS
	du = eT
	dv = eU
	dw = eV
	dx = 0
	dy = eW
	dz = eX
	goto r
eQ:
	Ai = m.Env.PyObject_SetItem(m, f, mZ, co)
	a = m.M
	m0 = Ai
	goto eR
eS:
	nf = 55
	hK = 0
	Ar = m.G1
	As = *(*int32)(unsafe.Add(a, uint32(Ar)+uint32(_consts[201])))
	bh = Fn5744(m, As)
	a = m.M
	if bh == hK {
		we = nf
		wf = aV
		wg = hK
		goto bd
	}
	At = m.G1
	Au = *(*int32)(unsafe.Add(a, uint32(At)+uint32(_consts[194])))
	cq = Fn5744(m, Au)
	a = m.M
	if cq == 0 {
		jo = nf
		jp = bh
		jq = aV
		jr = hK
		goto V
	}
	hL = 0
	ng = 55
	Av = m.G1
	Aw = *(*int32)(unsafe.Add(a, uint32(Av)+uint32(_consts[213])))
	d4 = Fn5744(m, Aw)
	a = m.M
	if d4 == hL {
		fQ = ng
		fR = hL
		fS = bh
		fT = cq
		fU = aV
		goto L
	}
	d5 = Fn5746(m, cq, d4)
	a = m.M
	if d5 == 0 {
		df = d4
		dg = ng
		dh = hL
		di = bh
		dj = cq
		dk = aV
		goto w
	}
	nh = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < nh {
		goto be
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = ni
	if ni != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
be:
	nj = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < nj {
		goto bf
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = nk
	if nk != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aV
	P = m.Env.PyTuple_FromArray(m, b+48, int32(3))
	a = m.M
	if P != 0 {
		goto eT
	}
	ae = 54
	af = bh
	ag = aV
	ah = 0
	ai = d5
e:
	wi = 0
	dA = ae
	dB = wi
	dC = wi
	dD = af
	dE = ag
	dF = ah
	dG = ai
	goto z
bd:
	wh = 0
	ae = we
	af = wh
	ag = wf
	ah = wh
	ai = wg
	goto e
V:
	ae = jo
	af = jp
	ag = jq
	ah = 0
	ai = jr
	goto e
eT:
	nl = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < nl {
		goto bg
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = nm
	if nm != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bg:
	nn = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < nn {
		goto bh
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = no
	if no != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
bh:
	np = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < np {
		goto bi
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = nq
	if nq != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
bi:
	nr = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < nr {
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = nr + 1
eU:
	gH = 54
	D = Fn5747(m, P)
	a = m.M
	if D == 0 {
		jm = P
		wd = gH
		goto bj
	}
	ns = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ns {
		goto bk
	}
	nt = ns + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = nt
	if nt != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bk:
	hM = 0
	Y = Fn5748(m, hM, D)
	a = m.M
	if Y == hM {
		ji = P
		jj = gH
		jk = D
		jl = hM
		goto W
	}
	nu = 0
	hN = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[229])))
	Ax = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[216])))
	Ay = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[230])))
	I = Fn5749(m, Y, D, nv, nv, nu, Ax, Ay)
	a = m.M
	if I != 0 {
		goto eV
	}
	k = P
	l = gH
	n = D
	o = 0
	p = nu
	q = Y
	goto c
bj:
	jn = 0
	k = jm
	l = wd
	n = jn
	o = jn
	p = jn
	q = jm
	goto c
W:
	wc = 0
	k = ji
	l = jj
	n = jk
	o = wc
	p = jl
	q = wc
	goto c
eV:
	if D == P {
		goto eW
	}
	nw = 0
	Az = m.G1
	AA = m.Env.PyDict_SetItemString(m, I, Az+104743, P)
	a = m.M
	if AA < nw {
		k = P
		l = gH
		n = D
		o = I
		p = nw
		q = Y
		goto c
	}
eW:
	nx = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < nx {
		goto bl
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ny
	if ny != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bl:
	nz = 64
	hO = 0
	AB = m.G1
	AC = *(*int32)(unsafe.Add(a, uint32(AB)+uint32(_consts[188])))
	cr = Fn5744(m, AC)
	a = m.M
	if cr == hO {
		ae = nz
		af = D
		ag = I
		ah = hO
		ai = Y
		goto e
	}
	bi = m.Env.PyDict_New(m)
	a = m.M
	if bi == 0 {
		dA = nz
		dB = 0
		dC = cr
		dD = D
		dE = I
		dF = hO
		dG = Y
		goto z
	}
	nA = 0
	nB = m.G1
	AD = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[231])))
	AE = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[213])))
	AF = m.Env.PyDict_SetItem(m, bi, AD, AE)
	a = m.M
	if AF < nA {
		jh = nA
		goto X
	}
	hP = 0
	nC = m.G1
	AG = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[218])))
	AH = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[232])))
	AI = m.Env.PyDict_SetItem(m, bi, AG, AH)
	a = m.M
	if AI < hP {
		jh = hP
		goto X
	}
	fi = m.G1
	AJ = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[233])))
	AK = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[216])))
	AL = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[160])))
	AM = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[234])))
	cs = Fn5750(m, fi+749360, 8, AJ, AK, AL, AM)
	a = m.M
	if cs == 0 {
		jh = hP
		goto X
	}
	AN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cs)+76)) = bi
	fj = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fj {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = fj + 1
	if fj == 1073741823 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = fj
	if fj != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
Y:
	nD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nD
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cs
	ct = Fn5745(m, cr, b+52, -2147483647, nD)
	a = m.M
	nE = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < nE {
		goto bm
	}
	nF = nE + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = nF
	if nF != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
bm:
	nG = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < nG {
		goto bn
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = nH
	if nH != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
bn:
	if ct != 0 {
		goto eX
	}
	ae = 64
	af = D
	ag = I
	ah = 0
	ai = Y
	goto e
X:
	bC = 64
	bD = jh
	bE = cr
	bF = D
	bG = I
	bH = bi
	bI = 0
	bJ = Y
	goto q
eX:
	AO = *(*int32)(unsafe.Add(a, uint32(I)+4))
	AP = m.G9
	AQ = m.G1
	nI = *(*int32)(unsafe.Add(a, uint32(AQ)+uint32(_consts[235])))
	if AO != AP {
		goto eY
	}
	AR = m.Env.PyDict_SetItem(m, I, nI, ct)
	a = m.M
	nJ = AR
eZ:
	nK = 0
	if nK <= nJ {
		goto e0
	}
	k = ct
	l = 64
	n = D
	o = I
	p = nK
	q = Y
	goto c
eY:
	AS = m.Env.PyObject_SetItem(m, I, nI, ct)
	a = m.M
	nJ = AS
	goto eZ
e0:
	nL = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < nL {
		goto bo
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = nM
	if nM != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
bo:
	hQ = 0
	AT = m.G1
	AU = *(*int32)(unsafe.Add(a, uint32(AT)+uint32(_consts[229])))
	cu = Fn5751(m, Y, AU, D, I, hQ, hQ)
	a = m.M
	if cu == 0 {
		ae = 54
		af = D
		ag = I
		ah = hQ
		ai = Y
		goto e
	}
	AV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cu)
	a = m.M
	nN = 0
	nO = m.G1
	AW = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[160])))
	AX = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[229])))
	AY = m.Env.PyDict_SetItem(m, AW, AX, cu)
	a = m.M
	if !(nN <= AY) {
		k = cu
		l = 54
		n = D
		o = I
		p = nN
		q = Y
		goto c
	}
	nP = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < nP {
		goto bp
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = nQ
	if nQ != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
bp:
	nR = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < nR {
		goto bq
	}
	nS = nR + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = nS
	if nS != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bq:
	nT = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < nT {
		goto br
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = nU
	if nU != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
br:
	nV = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < nV {
		goto bs
	}
	nW = nV + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = nW
	if nW != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bs:
	AZ = m.G1
	A0 = *(*int32)(unsafe.Add(a, uint32(AZ)+uint32(_consts[215])))
	cv = Fn5744(m, A0)
	a = m.M
	if cv == 0 {
		c = aw
		d = 78
		goto a
	}
	hR = 0
	nX = 78
	A1 = m.G1
	A2 = *(*int32)(unsafe.Add(a, uint32(A1)+uint32(_consts[210])))
	d6 = Fn5744(m, A2)
	a = m.M
	if d6 == hR {
		dc = nX
		dd = hR
		de = cv
		goto t
	}
	bj = Fn5746(m, cv, d6)
	a = m.M
	if bj == 0 {
		fM = nX
		fN = hR
		fO = cv
		fP = d6
		goto B
	}
	nY = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < nY {
		goto bt
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = nZ
	if nZ != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
bt:
	n0 = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < n0 {
		goto bu
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = n1
	if n1 != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
bu:
	hS = 78
	hT = 0
	A3 = m.G1
	A4 = *(*int32)(unsafe.Add(a, uint32(A3)+uint32(_consts[229])))
	cw = Fn5744(m, A4)
	a = m.M
	if cw != 0 {
		goto e1
	}
	n2 = 0
	ae = hS
	af = n2
	ag = bj
	ah = hT
	ai = n2
	goto e
N:
	wb = 0
	x = gV
	y = gW
	z = gX
	A = gY
	B = wb
	C = wb
	goto d
t:
	gV = dc
	gW = dd
	gX = 0
	gY = de
	goto N
bv:
	ae = v7
	af = 0
	ag = v8
	ah = v9
	ai = wa
	goto e
bw:
	jg = 0
	k = v4
	l = v5
	n = jg
	o = v6
	p = jg
	q = jg
	goto c
Z:
	k = jb
	l = jc
	n = 0
	o = jd
	p = je
	q = jf
	goto c
aa:
	ja = 0
	k = i7
	l = i8
	n = ja
	o = ja
	p = i9
	q = ja
	goto c
ab:
	v3 = 0
	k = i3
	l = i4
	n = v3
	o = v3
	p = i5
	q = i6
	goto c
bx:
	gV = v2
	gW = 0
	gX = i2
	gY = i2
	goto N
B:
	v1 = 0
	x = fM
	y = fN
	z = v1
	A = fO
	B = v1
	C = fP
	goto d
e1:
	A5 = m.G1
	A6 = *(*int32)(unsafe.Add(a, uint32(A5)+uint32(_consts[210])))
	d7 = Fn5744(m, A6)
	a = m.M
	if d7 == 0 {
		v7 = hS
		v8 = bj
		v9 = hT
		wa = cw
		goto bv
	}
	d8 = Fn5746(m, cw, d7)
	a = m.M
	if d8 == 0 {
		ae = hS
		af = d7
		ag = bj
		ah = hT
		ai = cw
		goto e
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < n3 {
		goto by
	}
	n4 = n3 + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = n4
	if n4 != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
by:
	n5 = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < n5 {
		goto bz
	}
	n6 = n5 + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = n6
	if n6 != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d8
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bj
	n7 = 77
	J = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if J == 0 {
		v4 = d8
		v5 = n7
		v6 = bj
		goto bw
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < n8 {
		goto bA
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = n9
	if n9 != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bA:
	oa = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < oa {
		goto bB
	}
	ob = oa + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = ob
	if ob != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
bB:
	oc = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < oc {
		goto e2
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = oc + 1
e2:
	ak = Fn5747(m, J)
	a = m.M
	if ak == 0 {
		ji = J
		jj = n7
		jk = J
		jl = 0
		goto W
	}
	od = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < od {
		goto bC
	}
	oe = od + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = oe
	if oe != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bC:
	of = 0
	aW = Fn5748(m, of, ak)
	a = m.M
	if aW == 0 {
		ae = 77
		af = J
		ag = ak
		ah = 0
		ai = of
		goto e
	}
	gI = 77
	hU = 0
	hV = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[236])))
	A7 = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[216])))
	A8 = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[237])))
	bk = Fn5749(m, aW, ak, og, og, hU, A7, A8)
	a = m.M
	if bk == hU {
		gZ = aW
		g0 = gI
		g1 = J
		g2 = ak
		g3 = hU
		goto M
	}
	if ak == J {
		goto e3
	}
	oh = 0
	A9 = m.G1
	Ba = m.Env.PyDict_SetItemString(m, bk, A9+104743, J)
	a = m.M
	if Ba < oh {
		k = aW
		l = gI
		n = J
		o = ak
		p = oh
		q = bk
		goto c
	}
e3:
	oi = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < oi {
		goto bD
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = oj
	if oj != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bD:
	gJ = 0
	Bb = m.G1
	Bc = *(*int32)(unsafe.Add(a, uint32(Bb)+uint32(_consts[236])))
	cx = Fn5751(m, aW, Bc, ak, bk, gJ, gJ)
	a = m.M
	if cx == gJ {
		jb = aW
		jc = gI
		jd = ak
		je = gJ
		jf = bk
		goto Z
	}
	Bd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cx)
	a = m.M
	ok = 0
	ol = m.G1
	Be = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[160])))
	Bf = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[236])))
	Bg = m.Env.PyDict_SetItem(m, Be, Bf, cx)
	a = m.M
	if Bg < ok {
		k = aW
		l = gI
		n = cx
		o = ak
		p = ok
		q = bk
		goto c
	}
	om = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < om {
		goto bE
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = on
	if on != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
bE:
	oo = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < oo {
		goto bF
	}
	op = oo + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = op
	if op != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bF:
	oq = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < oq {
		goto bG
	}
	or = oq + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = or
	if or != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bG:
	os = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < os {
		goto bH
	}
	ot = os + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ot
	if ot != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bH:
	Bh = m.G1
	Bi = *(*int32)(unsafe.Add(a, uint32(Bh)+uint32(_consts[215])))
	cy = Fn5744(m, Bi)
	a = m.M
	if cy == 0 {
		c = aw
		d = 86
		goto a
	}
	Bj = m.G1
	Bk = *(*int32)(unsafe.Add(a, uint32(Bj)+uint32(_consts[211])))
	d9 = Fn5744(m, Bk)
	a = m.M
	if d9 != 0 {
		goto e4
	}
	oT = 86
	oU = 0
	oV = cy
e5:
	oW = 0
	ae = oT
	af = oU
	ag = oV
	ah = oW
	ai = oW
	goto e
f:
	v0 = 0
	a1 = ap
	a2 = aq
	a3 = v0
	a4 = ar
	a5 = as
	a6 = at
	a7 = au
	a8 = v0
	a9 = av
	goto o
y:
	ap = eL
	aq = eM
	ar = eN
	as = 0
	at = eO
	au = eP
	av = eQ
	goto f
C:
	eL = fH
	eM = fI
	eN = fJ
	eO = 0
	eP = fK
	eQ = fL
	goto y
bI:
	vZ = 0
	a1 = vS
	a2 = vT
	a3 = vZ
	a4 = vU
	a5 = vZ
	a6 = vV
	a7 = vW
	a8 = vX
	a9 = vY
	goto o
bJ:
	vS = vM
	vT = vN
	vU = vO
	vV = 0
	vW = vP
	vX = vQ
	vY = vR
	goto bI
D:
	vL = 0
	eL = fD
	eM = fE
	eN = fF
	eO = vL
	eP = vL
	eQ = fG
	goto y
p:
	ap = bY
	aq = bZ
	ar = b0
	as = b1
	at = 0
	au = b2
	av = b3
	goto f
h:
	vK = 0
	aH = aA
	aI = vK
	aJ = vK
	aK = aB
	aL = aC
	goto j
e6:
	ec = Fn5746(m, cA, eb)
	a = m.M
	if ec == 0 {
		jo = oR
		jp = oS
		jq = cA
		jr = eb
		goto V
	}
	oX = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < oX {
		goto bK
	}
	oY = oX + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = oY
	if oY != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
bK:
	oZ = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < oZ {
		goto bL
	}
	o0 = oZ + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = o0
	if o0 != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ec
	o1 = 0
	o2 = 93
	K = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if K != 0 {
		goto e7
	}
	h0 = 0
	x = o2
	y = o1
	z = h0
	A = ec
	B = h0
	C = h0
	goto d
e4:
	ea = Fn5746(m, cy, d9)
	a = m.M
	if ea == 0 {
		v4 = d9
		v5 = 86
		v6 = cy
		goto bw
	}
	ou = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < ou {
		goto bM
	}
	ov = ou + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = ov
	if ov != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
bM:
	ow = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < ow {
		goto bN
	}
	ox = ow + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = ox
	if ox != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ea
	Q = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if Q == 0 {
		aA = 86
		aB = 0
		aC = ea
		goto h
	}
	oy = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < oy {
		goto bO
	}
	oz = oy + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = oz
	if oz != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
bO:
	oA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < oA {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = oA + 1
e8:
	gK = 86
	al = Fn5747(m, Q)
	a = m.M
	if al == 0 {
		jm = Q
		wd = gK
		goto bj
	}
	oB = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < oB {
		goto bP
	}
	oC = oB + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = oC
	if oC != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bP:
	hW = 0
	aX = Fn5748(m, hW, al)
	a = m.M
	if aX == hW {
		wk = Q
		wl = gK
		wm = al
		wn = hW
		goto aX
	}
	hX = 0
	hY = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[238])))
	Bl = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[216])))
	Bm = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[239])))
	bl = Fn5749(m, aX, al, oD, oD, hX, Bl, Bm)
	a = m.M
	if bl == hX {
		jb = Q
		jc = gK
		jd = al
		je = hX
		jf = aX
		goto Z
	}
	if al == Q {
		goto e9
	}
	oE = 0
	Bn = m.G1
	Bo = m.Env.PyDict_SetItemString(m, bl, Bn+104743, Q)
	a = m.M
	if Bo < oE {
		k = Q
		l = gK
		n = bl
		o = al
		p = oE
		q = aX
		goto c
	}
e9:
	oF = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < oF {
		goto bQ
	}
	oG = oF + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = oG
	if oG != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bQ:
	hZ = 0
	Bp = m.G1
	Bq = *(*int32)(unsafe.Add(a, uint32(Bp)+uint32(_consts[238])))
	cz = Fn5751(m, aX, Bq, al, bl, hZ, hZ)
	a = m.M
	if cz == 0 {
		ae = 86
		af = bl
		ag = al
		ah = hZ
		ai = aX
		goto e
	}
	Br = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cz)
	a = m.M
	oH = 0
	oI = m.G1
	Bs = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[160])))
	Bt = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[238])))
	Bu = m.Env.PyDict_SetItem(m, Bs, Bt, cz)
	a = m.M
	if !(oH <= Bu) {
		k = cz
		l = 86
		n = bl
		o = al
		p = oH
		q = aX
		goto c
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < oJ {
		goto bR
	}
	oK = oJ + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = oK
	if oK != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
bR:
	oL = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < oL {
		goto bS
	}
	oM = oL + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = oM
	if oM != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bS:
	oN = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < oN {
		goto bT
	}
	oO = oN + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = oO
	if oO != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bT:
	oP = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < oP {
		goto bU
	}
	oQ = oP + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = oQ
	if oQ != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
bU:
	Bv = m.G1
	Bw = *(*int32)(unsafe.Add(a, uint32(Bv)+uint32(_consts[229])))
	cA = Fn5744(m, Bw)
	a = m.M
	if cA == 0 {
		c = 1
		d = 93
		goto a
	}
	oR = 93
	oS = 0
	Bx = m.G1
	By = *(*int32)(unsafe.Add(a, uint32(Bx)+uint32(_consts[213])))
	eb = Fn5744(m, By)
	a = m.M
	if eb != 0 {
		goto e6
	}
	oT = oR
	oU = oS
	oV = cA
	goto e5
e7:
	o3 = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < o3 {
		goto bV
	}
	o4 = o3 + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = o4
	if o4 != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
bV:
	o5 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < o5 {
		goto fa
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = o5 + 1
fa:
	am = Fn5747(m, K)
	a = m.M
	if am == 0 {
		o6 = 0
		x = o2
		y = o1
		z = o6
		A = K
		B = o6
		C = K
		goto d
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < o7 {
		goto bW
	}
	o8 = o7 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = o8
	if o8 != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bW:
	o9 = 93
	h1 = 0
	aY = Fn5748(m, h1, am)
	a = m.M
	if aY == h1 {
		v7 = o9
		v8 = am
		v9 = h1
		wa = K
		goto bv
	}
	h2 = 0
	h3 = m.G1
	pa = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[240])))
	Bz = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[216])))
	BA = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[241])))
	bm = Fn5749(m, aY, am, pa, pa, h2, Bz, BA)
	a = m.M
	if bm == h2 {
		ae = o9
		af = aY
		ag = am
		ah = h2
		ai = K
		goto e
	}
	if am == K {
		goto fb
	}
	pb = 0
	BB = m.G1
	BC = m.Env.PyDict_SetItemString(m, bm, BB+104743, K)
	a = m.M
	if !(pb <= BC) {
		k = bm
		l = 93
		n = aY
		o = am
		p = pb
		q = K
		goto c
	}
fb:
	pc = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < pc {
		goto bX
	}
	pd = pc + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = pd
	if pd != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bX:
	pe = 93
	gL = 0
	BD = m.G1
	BE = *(*int32)(unsafe.Add(a, uint32(BD)+uint32(_consts[240])))
	cB = Fn5751(m, aY, BE, am, bm, gL, gL)
	a = m.M
	if cB == gL {
		gZ = bm
		g0 = pe
		g1 = aY
		g2 = am
		g3 = gL
		goto M
	}
	BF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cB)
	a = m.M
	pf = 0
	pg = m.G1
	BG = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[160])))
	BH = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[240])))
	BI = m.Env.PyDict_SetItem(m, BG, BH, cB)
	a = m.M
	if BI < pf {
		k = bm
		l = pe
		n = aY
		o = am
		p = pf
		q = cB
		goto c
	}
	ph = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < ph {
		goto bY
	}
	pi = ph + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = pi
	if pi != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
bY:
	pj = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < pj {
		goto bZ
	}
	pk = pj + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = pk
	if pk != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
bZ:
	pl = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < pl {
		goto b0
	}
	pm = pl + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = pm
	if pm != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
b0:
	pn = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < pn {
		goto b1
	}
	po = pn + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = po
	if po != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
b1:
	ax = 1
	BJ = m.G1
	BK = *(*int32)(unsafe.Add(a, uint32(BJ)+uint32(_consts[238])))
	cC = Fn5744(m, BK)
	a = m.M
	if cC == 0 {
		c = ax
		d = 101
		goto a
	}
	pp = 101
	h4 = 0
	BL = m.G1
	BM = *(*int32)(unsafe.Add(a, uint32(BL)+uint32(_consts[210])))
	ed = Fn5744(m, BM)
	a = m.M
	if ed == h4 {
		we = pp
		wf = cC
		wg = h4
		goto bd
	}
	ay = Fn5746(m, cC, ed)
	a = m.M
	if ay == 0 {
		jo = pp
		jp = ed
		jq = cC
		jr = h4
		goto V
	}
	pq = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < pq {
		goto b2
	}
	pr = pq + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = pr
	if pr != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
b2:
	ps = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < ps {
		goto b3
	}
	pt = ps + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = pt
	if pt != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
b3:
	h5 = 102
	bM = 0
	BN = m.G1
	BO = *(*int32)(unsafe.Add(a, uint32(BN)+uint32(_consts[240])))
	cD = Fn5744(m, BO)
	a = m.M
	if cD == bM {
		i7 = ay
		i8 = h5
		i9 = bM
		goto aa
	}
	BP = m.G1
	BQ = *(*int32)(unsafe.Add(a, uint32(BP)+uint32(_consts[210])))
	ee = Fn5744(m, BQ)
	a = m.M
	if ee == 0 {
		ji = ay
		jj = h5
		jk = cD
		jl = bM
		goto W
	}
	bn = Fn5746(m, cD, ee)
	a = m.M
	if bn == 0 {
		gZ = ay
		g0 = h5
		g1 = cD
		g2 = ee
		g3 = bM
		goto M
	}
	pu = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < pu {
		goto b4
	}
	pv = pu + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = pv
	if pv != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
b4:
	pw = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < pw {
		goto b5
	}
	px = pw + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = px
	if px != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
b5:
	h6 = 103
	BR = m.G1
	BS = *(*int32)(unsafe.Add(a, uint32(BR)+uint32(_consts[236])))
	cE = Fn5744(m, BS)
	a = m.M
	if cE == 0 {
		i3 = ay
		i4 = h6
		i5 = bM
		i6 = bn
		goto ab
	}
	BT = m.G1
	BU = *(*int32)(unsafe.Add(a, uint32(BT)+uint32(_consts[210])))
	ef = Fn5744(m, BU)
	a = m.M
	if ef == 0 {
		jb = ay
		jc = h6
		jd = cE
		je = bM
		jf = bn
		goto Z
	}
	eg = Fn5746(m, cE, ef)
	a = m.M
	if eg == 0 {
		k = ay
		l = h6
		n = ef
		o = cE
		p = bM
		q = bn
		goto c
	}
	py = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < py {
		goto b6
	}
	pz = py + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = pz
	if pz != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
b6:
	pA = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < pA {
		goto b7
	}
	pB = pA + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = pB
	if pB != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eg
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ay
	R = m.Env.PyTuple_FromArray(m, b+48, int32(3))
	a = m.M
	if R == 0 {
		eL = ay
		eM = 100
		eN = eg
		eO = 0
		eP = bM
		eQ = bn
		goto y
	}
	pC = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < pC {
		goto b8
	}
	pD = pC + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = pD
	if pD != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
b8:
	pE = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < pE {
		goto b9
	}
	pF = pE + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = pF
	if pF != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
b9:
	pG = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < pG {
		goto ca
	}
	pH = pG + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = pH
	if pH != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
ca:
	pI = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < pI {
		goto fc
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = pI + 1
fc:
	h7 = 100
	v = Fn5747(m, R)
	a = m.M
	if v == 0 {
		v2 = h7
		i2 = R
		goto bx
	}
	pJ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < pJ {
		goto cb
	}
	pK = pJ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = pK
	if pK != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
cb:
	h8 = 0
	S = Fn5748(m, h8, v)
	a = m.M
	if S == h8 {
		fM = h7
		fN = h8
		fO = R
		fP = v
		goto B
	}
	pL = 0
	h9 = m.G1
	pM = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[242])))
	BV = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[216])))
	BW = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[243])))
	E = Fn5749(m, S, v, pM, pM, pL, BV, BW)
	a = m.M
	if E == 0 {
		x = h7
		y = pL
		z = S
		A = R
		B = 0
		C = v
		goto d
	}
	if v == R {
		goto fd
	}
	pN = 0
	BX = m.G1
	BY = m.Env.PyDict_SetItemString(m, E, BX+104743, R)
	a = m.M
	if !(pN <= BY) {
		ap = E
		aq = 100
		ar = S
		as = R
		at = 0
		au = pN
		av = v
		goto f
	}
fd:
	pO = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < pO {
		goto cc
	}
	pP = pO + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = pP
	if pP != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
cc:
	pQ = 110
	ia = 0
	BZ = m.G1
	B0 = *(*int32)(unsafe.Add(a, uint32(BZ)+uint32(_consts[188])))
	bN = Fn5744(m, B0)
	a = m.M
	if bN == ia {
		fH = E
		fI = pQ
		fJ = S
		fK = ia
		fL = v
		goto C
	}
	bo = m.Env.PyDict_New(m)
	a = m.M
	if bo == 0 {
		vM = E
		vN = pQ
		vO = S
		vP = ia
		vQ = bN
		vR = v
		goto bJ
	}
	ib = 0
	pR = 110
	pS = m.G1
	B1 = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[218])))
	B2 = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[232])))
	B3 = m.Env.PyDict_SetItem(m, bo, B1, B2)
	a = m.M
	if B3 < ib {
		dl = E
		dm = pR
		dn = S
		do = ib
		dp = bo
		dq = bN
		dr = v
		goto s
	}
	fk = m.G1
	B4 = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[244])))
	B5 = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[216])))
	B6 = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[160])))
	B7 = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[245])))
	cF = Fn5750(m, fk+749376, 8, B4, B5, B6, B7)
	a = m.M
	if cF == 0 {
		dl = E
		dm = pR
		dn = S
		do = ib
		dp = bo
		dq = bN
		dr = v
		goto s
	}
	B8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cF)+76)) = bo
	fl = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fl {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = fl + 1
	if fl == 1073741823 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = fl
	if fl != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
ac:
	pT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pT
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cF
	cG = Fn5745(m, bN, b+52, -2147483647, pT)
	a = m.M
	pU = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < pU {
		goto cd
	}
	pV = pU + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = pV
	if pV != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
cd:
	pW = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < pW {
		goto ce
	}
	pX = pW + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = pX
	if pX != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
ce:
	pY = 110
	if cG == 0 {
		fD = E
		fE = pY
		fF = S
		fG = v
		goto D
	}
	B9 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	Ca = m.G9
	Cb = m.G1
	pZ = *(*int32)(unsafe.Add(a, uint32(Cb)+uint32(_consts[246])))
	if B9 != Ca {
		goto fe
	}
	Cc = m.Env.PyDict_SetItem(m, E, pZ, cG)
	a = m.M
	p0 = Cc
ff:
	p1 = 0
	if p0 < p1 {
		bY = E
		bZ = pY
		b0 = S
		b1 = cG
		b2 = p1
		b3 = v
		goto p
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < p2 {
		goto cf
	}
	p3 = p2 + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = p3
	if p3 != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
cf:
	p4 = 100
	gM = 0
	Ce = m.G1
	Cf = *(*int32)(unsafe.Add(a, uint32(Ce)+uint32(_consts[242])))
	cH = Fn5751(m, S, Cf, v, E, gM, gM)
	a = m.M
	if cH == gM {
		fH = E
		fI = p4
		fJ = S
		fK = gM
		fL = v
		goto C
	}
	Cg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cH)
	a = m.M
	p5 = 0
	p6 = m.G1
	Ch = *(*int32)(unsafe.Add(a, uint32(p6)+uint32(_consts[160])))
	Ci = *(*int32)(unsafe.Add(a, uint32(p6)+uint32(_consts[242])))
	Cj = m.Env.PyDict_SetItem(m, Ch, Ci, cH)
	a = m.M
	if Cj < p5 {
		bY = E
		bZ = p4
		b0 = S
		b1 = cH
		b2 = p5
		b3 = v
		goto p
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < p7 {
		goto cg
	}
	p8 = p7 + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = p8
	if p8 != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
cg:
	p9 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < p9 {
		goto ch
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = qa
	if qa != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ch:
	qb = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < qb {
		goto ci
	}
	qc = qb + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = qc
	if qc != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ci:
	qd = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < qd {
		goto cj
	}
	qe = qd + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = qe
	if qe != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
cj:
	Ck = m.G1
	Cl = *(*int32)(unsafe.Add(a, uint32(Ck)+uint32(_consts[204])))
	cI = Fn5744(m, Cl)
	a = m.M
	if cI != 0 {
		goto fg
	}
	c = ax
	d = 120
	goto a
fe:
	Cd = m.Env.PyObject_SetItem(m, E, pZ, cG)
	a = m.M
	p0 = Cd
	goto ff
fg:
	qf = 120
	ic = 0
	Cm = m.G1
	Cn = *(*int32)(unsafe.Add(a, uint32(Cm)+uint32(_consts[201])))
	eh = Fn5744(m, Cn)
	a = m.M
	if eh == ic {
		aA = qf
		aB = ic
		aC = cI
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eh
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cI
	T = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if T == 0 {
		aH = qf
		aI = 0
		aJ = eh
		aK = ic
		aL = cI
		goto j
	}
	qg = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < qg {
		goto ck
	}
	qh = qg + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = qh
	if qh != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
ck:
	qi = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < qi {
		goto cl
	}
	qj = qi + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = qj
	if qj != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
cl:
	qk = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < qk {
		goto fh
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = qk + 1
fh:
	gN = 120
	g = Fn5747(m, T)
	a = m.M
	if g == 0 {
		i1 = T
		vJ = gN
		goto cm
	}
	ql = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ql {
		goto cn
	}
	qm = ql + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = qm
	if qm != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
cn:
	id = 0
	h = Fn5748(m, id, g)
	a = m.M
	if h == id {
		i3 = T
		i4 = gN
		i5 = id
		i6 = g
		goto ab
	}
	ie = 0
	ig = m.G1
	qn = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[247])))
	Co = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[216])))
	Cp = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[248])))
	e = Fn5749(m, h, g, qn, qn, ie, Co, Cp)
	a = m.M
	if e == ie {
		fH = T
		fI = gN
		fJ = h
		fK = ie
		fL = g
		goto C
	}
	if g == T {
		goto fi
	}
	qo = 0
	Cq = m.G1
	Cr = m.Env.PyDict_SetItemString(m, e, Cq+104743, T)
	a = m.M
	if Cr < qo {
		bY = T
		bZ = gN
		b0 = h
		b1 = e
		b2 = qo
		b3 = g
		goto p
	}
fi:
	qp = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < qp {
		goto co
	}
	qq = qp + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = qq
	if qq != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
co:
	bp = m.Env.PyDict_New(m)
	a = m.M
	if bp != 0 {
		goto fj
	}
	qr = 0
	x = 128
	y = qr
	z = h
	A = e
	B = qr
	C = g
	goto d
cm:
	eK = 0
	a1 = i1
	a2 = vJ
	a3 = eK
	a4 = i1
	a5 = eK
	a6 = eK
	a7 = eK
	a8 = eK
	a9 = eK
	goto o
fj:
	qs = 0
	qt = 128
	qu = m.G1
	Cs = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[218])))
	Ct = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[247])))
	Cu = m.Env.PyDict_SetItem(m, bp, Cs, Ct)
	a = m.M
	if Cu < qs {
		bY = bp
		bZ = qt
		b0 = h
		b1 = e
		b2 = qs
		b3 = g
		goto p
	}
	ih = 0
	fm = m.G1
	Cv = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[249])))
	Cw = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[216])))
	Cx = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[160])))
	Cy = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[250])))
	bq = Fn5750(m, fm+749392, ih, Cv, Cw, Cx, Cy)
	a = m.M
	if bq == ih {
		bY = bp
		bZ = qt
		b0 = h
		b1 = e
		b2 = ih
		b3 = g
		goto p
	}
	Cz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bq)+76)) = bp
	fn = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fn {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = fn + 1
	if fn == 1073741823 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = fn
	if fn != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
ad:
	CA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	CB = m.G9
	CC = m.G1
	qv = *(*int32)(unsafe.Add(a, uint32(CC)+uint32(_consts[222])))
	if CA != CB {
		goto fk
	}
	CD = m.Env.PyDict_SetItem(m, e, qv, bq)
	a = m.M
	qw = CD
fl:
	qx = 0
	if qx <= qw {
		goto fm
	}
	x = 128
	y = qx
	z = h
	A = e
	B = bq
	C = g
	goto d
fk:
	CE = m.Env.PyObject_SetItem(m, e, qv, bq)
	a = m.M
	qw = CE
	goto fl
fm:
	qy = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < qy {
		goto cp
	}
	qz = qy + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = qz
	if qz != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
cp:
	ii = 131
	br = m.Env.PyDict_New(m)
	a = m.M
	if br == 0 {
		qA = 0
		x = ii
		y = qA
		z = h
		A = e
		B = qA
		C = g
		goto d
	}
	ij = 0
	qB = m.G1
	CF = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[218])))
	CG = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[251])))
	CH = m.Env.PyDict_SetItem(m, br, CF, CG)
	a = m.M
	if CH < ij {
		x = ii
		y = ij
		z = h
		A = e
		B = br
		C = g
		goto d
	}
	fo = m.G1
	CI = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[252])))
	CJ = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[216])))
	CK = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[160])))
	CL = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[253])))
	bs = Fn5750(m, fo+749408, 8, CI, CJ, CK, CL)
	a = m.M
	if bs == 0 {
		x = ii
		y = ij
		z = h
		A = e
		B = br
		C = g
		goto d
	}
	CM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bs)+76)) = br
	fp = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fp {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = fp + 1
	if fp == 1073741823 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = fp
	if fp != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
ae:
	CN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	CO = m.G9
	CP = m.G1
	qC = *(*int32)(unsafe.Add(a, uint32(CP)+uint32(_consts[225])))
	if CN != CO {
		goto fn
	}
	CQ = m.Env.PyDict_SetItem(m, e, qC, bs)
	a = m.M
	qD = CQ
fo:
	qE = 0
	if qE <= qD {
		goto fp
	}
	ap = bs
	aq = 131
	ar = h
	as = e
	at = 0
	au = qE
	av = g
	goto f
fn:
	CR = m.Env.PyObject_SetItem(m, e, qC, bs)
	a = m.M
	qD = CR
	goto fo
fp:
	qF = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < qF {
		goto cq
	}
	qG = qF + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = qG
	if qG != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
cq:
	CS = m.G1
	CT = *(*int32)(unsafe.Add(a, uint32(CS)+uint32(_consts[188])))
	bt = Fn5744(m, CT)
	a = m.M
	if bt == 0 {
		goto cr
	}
	gO = 137
	aP = m.Env.PyDict_New(m)
	a = m.M
	if aP != 0 {
		goto fq
	}
	ik = 0
	bC = gO
	bD = ik
	bE = h
	bF = e
	bG = ik
	bH = bt
	bI = ik
	bJ = g
	goto q
cr:
	vI = 0
	x = 137
	y = vI
	z = h
	A = e
	B = vI
	C = g
	goto d
fq:
	qH = 0
	qI = m.G1
	CU = *(*int32)(unsafe.Add(a, uint32(qI)+uint32(_consts[254])))
	CV = *(*int32)(unsafe.Add(a, uint32(qI)+uint32(_consts[255])))
	CW = m.Env.PyDict_SetItem(m, aP, CU, CV)
	a = m.M
	if !(qH <= CW) {
		bC = gO
		bD = qH
		bE = h
		bF = e
		bG = aP
		bH = bt
		bI = 0
		bJ = g
		goto q
	}
	il = 0
	qJ = m.G1
	CX = *(*int32)(unsafe.Add(a, uint32(qJ)+uint32(_consts[218])))
	CY = *(*int32)(unsafe.Add(a, uint32(qJ)+uint32(_consts[251])))
	CZ = m.Env.PyDict_SetItem(m, aP, CX, CY)
	a = m.M
	if !(il <= CZ) {
		bC = gO
		bD = il
		bE = h
		bF = e
		bG = aP
		bH = bt
		bI = 0
		bJ = g
		goto q
	}
	fq = m.G1
	C0 = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[256])))
	C1 = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[216])))
	C2 = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[160])))
	C3 = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[257])))
	bO = Fn5750(m, fq+749424, 8, C0, C1, C2, C3)
	a = m.M
	if bO == 0 {
		bC = gO
		bD = il
		bE = h
		bF = e
		bG = aP
		bH = bt
		bI = 0
		bJ = g
		goto q
	}
	C4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bO)
	a = m.M
	C5 = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(C5)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(bO)+64)) = im
	qK = *(*int32)(unsafe.Add(a, uint32(im)))
	if 1073741823 < qK {
		goto fr
	}
	*(*int32)(unsafe.Add(a, uint32(im))) = qK + 1
fr:
	*(*int32)(unsafe.Add(a, uint32(bO)+76)) = aP
	fr = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fr {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = fr + 1
	if fr == 1073741823 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = fr
	if fr != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
af:
	qL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = qL
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bO
	cJ = Fn5745(m, bt, b+52, -2147483647, qL)
	a = m.M
	qM = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < qM {
		goto cs
	}
	qN = qM + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = qN
	if qN != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
cs:
	qO = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < qO {
		goto ct
	}
	qP = qO + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = qP
	if qP != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
ct:
	if cJ == 0 {
		goto cr
	}
	C6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	C7 = m.G9
	C8 = m.G1
	qQ = *(*int32)(unsafe.Add(a, uint32(C8)+uint32(_consts[228])))
	if C6 != C7 {
		goto fs
	}
	C9 = m.Env.PyDict_SetItem(m, e, qQ, cJ)
	a = m.M
	qR = C9
ft:
	qS = 0
	if qS <= qR {
		goto fu
	}
	ap = cJ
	aq = 137
	ar = h
	as = e
	at = 0
	au = qS
	av = g
	goto f
fs:
	Da = m.Env.PyObject_SetItem(m, e, qQ, cJ)
	a = m.M
	qR = Da
	goto ft
fu:
	qT = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < qT {
		goto cu
	}
	qU = qT + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = qU
	if qU != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
cu:
	in = 0
	Db = m.G1
	Dc = *(*int32)(unsafe.Add(a, uint32(Db)+uint32(_consts[247])))
	cK = Fn5751(m, h, Dc, g, e, in, in)
	a = m.M
	if cK == 0 {
		x = 120
		y = in
		z = h
		A = e
		B = 0
		C = g
		goto d
	}
	Dd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cK)
	a = m.M
	qV = 0
	qW = m.G1
	De = *(*int32)(unsafe.Add(a, uint32(qW)+uint32(_consts[160])))
	Df = *(*int32)(unsafe.Add(a, uint32(qW)+uint32(_consts[247])))
	Dg = m.Env.PyDict_SetItem(m, De, Df, cK)
	a = m.M
	if !(qV <= Dg) {
		ap = cK
		aq = 120
		ar = h
		as = e
		at = 0
		au = qV
		av = g
		goto f
	}
	qX = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < qX {
		goto cv
	}
	qY = qX + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = qY
	if qY != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
cv:
	qZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < qZ {
		goto cw
	}
	q0 = qZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = q0
	if q0 != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
cw:
	q1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < q1 {
		goto cx
	}
	q2 = q1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = q2
	if q2 != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
cx:
	q3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < q3 {
		goto cy
	}
	q4 = q3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = q4
	if q4 != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
cy:
	Dh = m.G1
	Di = *(*int32)(unsafe.Add(a, uint32(Dh)+uint32(_consts[204])))
	cL = Fn5744(m, Di)
	a = m.M
	if cL == 0 {
		c = ax
		d = 153
		goto a
	}
	q5 = 153
	io = 0
	Dj = m.G1
	Dk = *(*int32)(unsafe.Add(a, uint32(Dj)+uint32(_consts[201])))
	ei = Fn5744(m, Dk)
	a = m.M
	if ei == io {
		aA = q5
		aB = io
		aC = cL
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ei
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cL
	U = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if U == 0 {
		aH = q5
		aI = 0
		aJ = ei
		aK = io
		aL = cL
		goto j
	}
	q6 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < q6 {
		goto cz
	}
	q7 = q6 + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = q7
	if q7 != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
cz:
	q8 = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < q8 {
		goto cA
	}
	q9 = q8 + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = q9
	if q9 != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
cA:
	ra = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ra {
		goto fv
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ra + 1
fv:
	ip = 153
	s = Fn5747(m, U)
	a = m.M
	if s == 0 {
		v2 = ip
		i2 = U
		goto bx
	}
	rb = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < rb {
		goto cB
	}
	rc = rb + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = rc
	if rc != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
cB:
	iq = 0
	L = Fn5748(m, iq, s)
	a = m.M
	if L == iq {
		fM = ip
		fN = iq
		fO = U
		fP = s
		goto B
	}
	rd = 0
	ir = m.G1
	re = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[259])))
	Dl = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[216])))
	Dm = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[260])))
	w = Fn5749(m, L, s, re, re, rd, Dl, Dm)
	a = m.M
	if w == 0 {
		x = ip
		y = rd
		z = L
		A = U
		B = 0
		C = s
		goto d
	}
	if s == U {
		goto fw
	}
	rf = 0
	Dn = m.G1
	Do = m.Env.PyDict_SetItemString(m, w, Dn+104743, U)
	a = m.M
	if !(rf <= Do) {
		ap = w
		aq = 153
		ar = L
		as = U
		at = 0
		au = rf
		av = s
		goto f
	}
fw:
	rg = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < rg {
		goto cC
	}
	rh = rg + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = rh
	if rh != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
cC:
	Dp = m.G1
	Dq = *(*int32)(unsafe.Add(a, uint32(Dp)+uint32(_consts[188])))
	bu = Fn5744(m, Dq)
	a = m.M
	if bu == 0 {
		fD = w
		fE = 156
		fF = L
		fG = s
		goto D
	}
	gP = 156
	aQ = m.Env.PyDict_New(m)
	a = m.M
	if aQ == 0 {
		ri = 0
		dl = w
		dm = gP
		dn = L
		do = ri
		dp = bu
		dq = ri
		dr = s
		goto s
	}
	rj = 0
	rk = m.G1
	Dr = *(*int32)(unsafe.Add(a, uint32(rk)+uint32(_consts[231])))
	Ds = *(*int32)(unsafe.Add(a, uint32(rk)+uint32(_consts[251])))
	Dt = m.Env.PyDict_SetItem(m, aQ, Dr, Ds)
	a = m.M
	if Dt < rj {
		dl = w
		dm = gP
		dn = L
		do = rj
		dp = bu
		dq = aQ
		dr = s
		goto s
	}
	is = 0
	rl = m.G1
	Du = *(*int32)(unsafe.Add(a, uint32(rl)+uint32(_consts[218])))
	Dv = *(*int32)(unsafe.Add(a, uint32(rl)+uint32(_consts[232])))
	Dw = m.Env.PyDict_SetItem(m, aQ, Du, Dv)
	a = m.M
	if Dw < is {
		dl = w
		dm = gP
		dn = L
		do = is
		dp = bu
		dq = aQ
		dr = s
		goto s
	}
	fs = m.G1
	Dx = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[261])))
	Dy = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[216])))
	Dz = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[160])))
	DA = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[262])))
	cM = Fn5750(m, fs+749440, 8, Dx, Dy, Dz, DA)
	a = m.M
	if cM == 0 {
		dl = w
		dm = gP
		dn = L
		do = is
		dp = bu
		dq = aQ
		dr = s
		goto s
	}
	DB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cM)+76)) = aQ
	ft = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ft {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ft + 1
	if ft == 1073741823 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ft
	if ft != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ag:
	rm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rm
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cM
	cN = Fn5745(m, bu, b+52, -2147483647, rm)
	a = m.M
	rn = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < rn {
		goto cD
	}
	ro = rn + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = ro
	if ro != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
cD:
	rp = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < rp {
		goto cE
	}
	rq = rp + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = rq
	if rq != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
cE:
	rr = 156
	if cN == 0 {
		fD = w
		fE = rr
		fF = L
		fG = s
		goto D
	}
	DC = *(*int32)(unsafe.Add(a, uint32(w)+4))
	DD = m.G9
	DE = m.G1
	rs = *(*int32)(unsafe.Add(a, uint32(DE)+uint32(_consts[235])))
	if DC != DD {
		goto fx
	}
	DF = m.Env.PyDict_SetItem(m, w, rs, cN)
	a = m.M
	rt = DF
fy:
	ru = 0
	if rt < ru {
		bY = w
		bZ = rr
		b0 = L
		b1 = cN
		b2 = ru
		b3 = s
		goto p
	}
	rv = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < rv {
		goto cF
	}
	rw = rv + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = rw
	if rw != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
cF:
	rx = 153
	gQ = 0
	DH = m.G1
	DI = *(*int32)(unsafe.Add(a, uint32(DH)+uint32(_consts[259])))
	cO = Fn5751(m, L, DI, s, w, gQ, gQ)
	a = m.M
	if cO == gQ {
		fH = w
		fI = rx
		fJ = L
		fK = gQ
		fL = s
		goto C
	}
	DJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cO)
	a = m.M
	ry = 0
	rz = m.G1
	DK = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[160])))
	DL = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[259])))
	DM = m.Env.PyDict_SetItem(m, DK, DL, cO)
	a = m.M
	if DM < ry {
		bY = w
		bZ = rx
		b0 = L
		b1 = cO
		b2 = ry
		b3 = s
		goto p
	}
	rA = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < rA {
		goto cG
	}
	rB = rA + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = rB
	if rB != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
cG:
	rC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < rC {
		goto cH
	}
	rD = rC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = rD
	if rD != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
cH:
	rE = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < rE {
		goto cI
	}
	rF = rE + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = rF
	if rF != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
cI:
	rG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < rG {
		goto cJ
	}
	rH = rG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = rH
	if rH != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
cJ:
	DN = m.G1
	DO = *(*int32)(unsafe.Add(a, uint32(DN)+uint32(_consts[247])))
	cP = Fn5744(m, DO)
	a = m.M
	if cP != 0 {
		goto fz
	}
	c = ax
	d = 165
	goto a
fx:
	DG = m.Env.PyObject_SetItem(m, w, rs, cN)
	a = m.M
	rt = DG
	goto fy
fz:
	rI = 165
	it = 0
	DP = m.G1
	DQ = *(*int32)(unsafe.Add(a, uint32(DP)+uint32(_consts[259])))
	ej = Fn5744(m, DQ)
	a = m.M
	if ej == it {
		aA = rI
		aB = it
		aC = cP
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ej
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cP
	V = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if V == 0 {
		aH = rI
		aI = 0
		aJ = ej
		aK = it
		aL = cP
		goto j
	}
	rJ = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < rJ {
		goto cK
	}
	rK = rJ + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = rK
	if rK != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
cK:
	rL = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < rL {
		goto cL
	}
	rM = rL + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = rM
	if rM != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
cL:
	rN = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < rN {
		goto fA
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = rN + 1
fA:
	gR = 165
	N = Fn5747(m, V)
	a = m.M
	if N == 0 {
		i1 = V
		vJ = gR
		goto cm
	}
	rO = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < rO {
		goto cM
	}
	rP = rO + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = rP
	if rP != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
cM:
	iu = 0
	ac = Fn5748(m, iu, N)
	a = m.M
	if ac == iu {
		i3 = V
		i4 = gR
		i5 = iu
		i6 = N
		goto ab
	}
	iv = 0
	iw = m.G1
	rQ = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[263])))
	DR = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[216])))
	DS = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[264])))
	W = Fn5749(m, ac, N, rQ, rQ, iv, DR, DS)
	a = m.M
	if W == iv {
		fH = V
		fI = gR
		fJ = ac
		fK = iv
		fL = N
		goto C
	}
	if N == V {
		goto fB
	}
	rR = 0
	DT = m.G1
	DU = m.Env.PyDict_SetItemString(m, W, DT+104743, V)
	a = m.M
	if DU < rR {
		bY = V
		bZ = gR
		b0 = ac
		b1 = W
		b2 = rR
		b3 = N
		goto p
	}
fB:
	rS = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < rS {
		goto cN
	}
	rT = rS + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = rT
	if rT != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
cN:
	DV = m.G1
	DW = *(*int32)(unsafe.Add(a, uint32(DV)+uint32(_consts[188])))
	cQ = Fn5744(m, DW)
	a = m.M
	if cQ == 0 {
		goto cO
	}
	bP = m.Env.PyDict_New(m)
	a = m.M
	if bP != 0 {
		goto fC
	}
	bT = 168
	bU = ac
	bV = W
	bW = cQ
	bX = N
u:
	vw = 0
	dA = bT
	dB = vw
	dC = bU
	dD = bV
	dE = bW
	dF = vw
	dG = bX
	goto z
cO:
	vH = 0
	x = 168
	y = vH
	z = ac
	A = W
	B = vH
	C = N
	goto d
cP:
	bC = 168
	bD = rU
	bE = ac
	bF = W
	bG = cQ
	bH = bP
	bI = 0
	bJ = N
	goto q
cQ:
	vG = 0
	aH = vD
	aI = vG
	aJ = vE
	aK = vG
	aL = vF
	goto j
cR:
	ap = vx
	aq = vy
	ar = vz
	as = vA
	at = vB
	au = 0
	av = vC
	goto f
fC:
	rU = 0
	rV = m.G1
	DX = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[218])))
	DY = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[232])))
	DZ = m.Env.PyDict_SetItem(m, bP, DX, DY)
	a = m.M
	if DZ < rU {
		goto cP
	}
	fu = m.G1
	D0 = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[265])))
	D1 = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[216])))
	D2 = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[160])))
	D3 = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[266])))
	cR = Fn5750(m, fu+749456, 8, D0, D1, D2, D3)
	a = m.M
	if cR == 0 {
		goto cP
	}
	D4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cR)+76)) = bP
	fv = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < fv {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = fv + 1
	if fv == 1073741823 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = fv
	if fv != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
ah:
	rW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rW
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cR
	cS = Fn5745(m, cQ, b+52, -2147483647, rW)
	a = m.M
	rX = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < rX {
		goto cS
	}
	rY = rX + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = rY
	if rY != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
cS:
	rZ = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < rZ {
		goto cT
	}
	r0 = rZ + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = r0
	if r0 != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
cT:
	if cS == 0 {
		goto cO
	}
	D5 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	D6 = m.G9
	D7 = m.G1
	r1 = *(*int32)(unsafe.Add(a, uint32(D7)+uint32(_consts[246])))
	if D5 != D6 {
		goto fD
	}
	D8 = m.Env.PyDict_SetItem(m, W, r1, cS)
	a = m.M
	r2 = D8
fE:
	r3 = 0
	if r3 <= r2 {
		goto fF
	}
	ap = cS
	aq = 168
	ar = ac
	as = W
	at = 0
	au = r3
	av = N
	goto f
fD:
	D9 = m.Env.PyObject_SetItem(m, W, r1, cS)
	a = m.M
	r2 = D9
	goto fE
fF:
	r4 = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < r4 {
		goto cU
	}
	r5 = r4 + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = r5
	if r5 != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
cU:
	ix = 0
	Ea = m.G1
	Eb = *(*int32)(unsafe.Add(a, uint32(Ea)+uint32(_consts[263])))
	cT = Fn5751(m, ac, Eb, N, W, ix, ix)
	a = m.M
	if cT == 0 {
		x = 165
		y = ix
		z = ac
		A = W
		B = 0
		C = N
		goto d
	}
	Ec = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cT)
	a = m.M
	r6 = 0
	r7 = m.G1
	Ed = *(*int32)(unsafe.Add(a, uint32(r7)+uint32(_consts[160])))
	Ee = *(*int32)(unsafe.Add(a, uint32(r7)+uint32(_consts[263])))
	Ef = m.Env.PyDict_SetItem(m, Ed, Ee, cT)
	a = m.M
	if !(r6 <= Ef) {
		ap = cT
		aq = 165
		ar = ac
		as = W
		at = 0
		au = r6
		av = N
		goto f
	}
	r8 = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < r8 {
		goto cV
	}
	r9 = r8 + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = r9
	if r9 != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
cV:
	sa = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < sa {
		goto cW
	}
	sb = sa + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = sb
	if sb != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
cW:
	sc = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < sc {
		goto cX
	}
	sd = sc + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = sd
	if sd != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
cX:
	se = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < se {
		goto cY
	}
	sf = se + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = sf
	if sf != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
cY:
	Eg = m.G1
	Eh = *(*int32)(unsafe.Add(a, uint32(Eg)+uint32(_consts[215])))
	ek = Fn5744(m, Eh)
	a = m.M
	if ek == 0 {
		c = ax
		d = 180
		goto a
	}
	Ei = m.G37
	cU = Fn5746(m, ek, Ei)
	a = m.M
	if cU == 0 {
		aA = 180
		aB = 0
		aC = ek
		goto h
	}
	sg = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < sg {
		goto cZ
	}
	sh = sg + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = sh
	if sh != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
cZ:
	Ej = m.G1
	Ek = *(*int32)(unsafe.Add(a, uint32(Ej)+uint32(_consts[247])))
	el = Fn5744(m, Ek)
	a = m.M
	if el == 0 {
		aM = 180
		aN = 0
		aO = cU
		goto i
	}
	em = Fn5752(m, cU, el)
	a = m.M
	if em == 0 {
		vD = 180
		vE = cU
		vF = el
		goto cQ
	}
	si = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < si {
		goto c0
	}
	sj = si + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = sj
	if sj != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
c0:
	sk = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < sk {
		goto c1
	}
	sl = sk + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = sl
	if sl != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
c1:
	iy = 0
	sm = m.G1
	El = *(*int32)(unsafe.Add(a, uint32(sm)+uint32(_consts[160])))
	Em = *(*int32)(unsafe.Add(a, uint32(sm)+uint32(_consts[267])))
	En = m.Env.PyDict_SetItem(m, El, Em, em)
	a = m.M
	if !(iy <= En) {
		dc = 179
		dd = iy
		de = em
		goto t
	}
	sn = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < sn {
		goto c2
	}
	so = sn + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = so
	if so != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
c2:
	Eo = m.G1
	Ep = *(*int32)(unsafe.Add(a, uint32(Eo)+uint32(_consts[229])))
	en = Fn5744(m, Ep)
	a = m.M
	if en == 0 {
		c = ax
		d = 184
		goto a
	}
	Eq = m.G37
	cV = Fn5746(m, en, Eq)
	a = m.M
	if cV == 0 {
		dc = 184
		dd = iy
		de = en
		goto t
	}
	sp = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < sp {
		goto c3
	}
	sq = sp + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = sq
	if sq != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
c3:
	Er = m.G1
	Es = *(*int32)(unsafe.Add(a, uint32(Er)+uint32(_consts[259])))
	eo = Fn5744(m, Es)
	a = m.M
	if eo == 0 {
		aA = 184
		aB = 0
		aC = cV
		goto h
	}
	ep = Fn5752(m, cV, eo)
	a = m.M
	if ep == 0 {
		fM = 184
		fN = 0
		fO = eo
		fP = cV
		goto B
	}
	sr = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < sr {
		goto c4
	}
	ss = sr + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = ss
	if ss != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
c4:
	st = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < st {
		goto c5
	}
	su = st + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = su
	if su != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
c5:
	iz = 0
	sv = m.G1
	Et = *(*int32)(unsafe.Add(a, uint32(sv)+uint32(_consts[160])))
	Eu = *(*int32)(unsafe.Add(a, uint32(sv)+uint32(_consts[268])))
	Ev = m.Env.PyDict_SetItem(m, Et, Eu, ep)
	a = m.M
	if !(iz <= Ev) {
		aM = 183
		aN = iz
		aO = ep
		goto i
	}
	sw = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < sw {
		goto c6
	}
	sx = sw + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = sx
	if sx != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
c6:
	Ew = m.G1
	Ex = *(*int32)(unsafe.Add(a, uint32(Ew)+uint32(_consts[236])))
	eq = Fn5744(m, Ex)
	a = m.M
	if eq == 0 {
		c = ax
		d = 187
		goto a
	}
	Ey = m.G37
	cW = Fn5746(m, eq, Ey)
	a = m.M
	if cW == 0 {
		aM = 187
		aN = iz
		aO = eq
		goto i
	}
	sy = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < sy {
		goto c7
	}
	sz = sy + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = sz
	if sz != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
c7:
	iA = 0
	sA = 187
	Ez = m.G1
	EA = *(*int32)(unsafe.Add(a, uint32(Ez)+uint32(_consts[263])))
	er = Fn5744(m, EA)
	a = m.M
	if er == iA {
		dc = sA
		dd = iA
		de = cW
		goto t
	}
	es = Fn5752(m, cW, er)
	a = m.M
	if es == 0 {
		gV = sA
		gW = iA
		gX = er
		gY = cW
		goto N
	}
	sB = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < sB {
		goto c8
	}
	sC = sB + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = sC
	if sC != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
c8:
	sD = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < sD {
		goto c9
	}
	sE = sD + -1
	*(*int32)(unsafe.Add(a, uint32(er))) = sE
	if sE != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
c9:
	iB = 0
	sF = m.G1
	EB = *(*int32)(unsafe.Add(a, uint32(sF)+uint32(_consts[160])))
	EC = *(*int32)(unsafe.Add(a, uint32(sF)+uint32(_consts[269])))
	ED = m.Env.PyDict_SetItem(m, EB, EC, es)
	a = m.M
	if !(iB <= ED) {
		aA = 187
		aB = iB
		aC = es
		goto h
	}
	sG = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < sG {
		goto da
	}
	sH = sG + -1
	*(*int32)(unsafe.Add(a, uint32(es))) = sH
	if sH != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
da:
	EE = m.G1
	EF = *(*int32)(unsafe.Add(a, uint32(EE)+uint32(_consts[238])))
	et = Fn5744(m, EF)
	a = m.M
	if et == 0 {
		c = ax
		d = 189
		goto a
	}
	EG = m.G37
	cX = Fn5746(m, et, EG)
	a = m.M
	if cX == 0 {
		aA = 189
		aB = iB
		aC = et
		goto h
	}
	sI = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < sI {
		goto db
	}
	sJ = sI + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = sJ
	if sJ != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
db:
	EH = m.G1
	EI = *(*int32)(unsafe.Add(a, uint32(EH)+uint32(_consts[247])))
	eu = Fn5744(m, EI)
	a = m.M
	if eu == 0 {
		aM = 189
		aN = 0
		aO = cX
		goto i
	}
	ev = Fn5752(m, cX, eu)
	a = m.M
	if ev == 0 {
		vD = 189
		vE = cX
		vF = eu
		goto cQ
	}
	sK = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < sK {
		goto dc
	}
	sL = sK + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = sL
	if sL != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
dc:
	sM = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < sM {
		goto dd
	}
	sN = sM + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = sN
	if sN != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
dd:
	iC = 0
	sO = m.G1
	EJ = *(*int32)(unsafe.Add(a, uint32(sO)+uint32(_consts[160])))
	EK = *(*int32)(unsafe.Add(a, uint32(sO)+uint32(_consts[270])))
	EL = m.Env.PyDict_SetItem(m, EJ, EK, ev)
	a = m.M
	if !(iC <= EL) {
		dc = 189
		dd = iC
		de = ev
		goto t
	}
	sP = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < sP {
		goto de
	}
	sQ = sP + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = sQ
	if sQ != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
de:
	EM = m.G1
	EN = *(*int32)(unsafe.Add(a, uint32(EM)+uint32(_consts[240])))
	ew = Fn5744(m, EN)
	a = m.M
	if ew == 0 {
		c = ax
		d = 191
		goto a
	}
	EO = m.G37
	cY = Fn5746(m, ew, EO)
	a = m.M
	if cY == 0 {
		dc = 191
		dd = iC
		de = ew
		goto t
	}
	sR = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < sR {
		goto df
	}
	sS = sR + -1
	*(*int32)(unsafe.Add(a, uint32(ew))) = sS
	if sS != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
df:
	EP = m.G1
	EQ = *(*int32)(unsafe.Add(a, uint32(EP)+uint32(_consts[259])))
	ex = Fn5744(m, EQ)
	a = m.M
	if ex == 0 {
		aA = 191
		aB = 0
		aC = cY
		goto h
	}
	ey = Fn5752(m, cY, ex)
	a = m.M
	if ey == 0 {
		fM = 191
		fN = 0
		fO = ex
		fP = cY
		goto B
	}
	sT = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < sT {
		goto dg
	}
	sU = sT + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = sU
	if sU != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
dg:
	sV = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < sV {
		goto dh
	}
	sW = sV + -1
	*(*int32)(unsafe.Add(a, uint32(ex))) = sW
	if sW != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
dh:
	iD = 0
	sX = m.G1
	ER = *(*int32)(unsafe.Add(a, uint32(sX)+uint32(_consts[160])))
	ES = *(*int32)(unsafe.Add(a, uint32(sX)+uint32(_consts[271])))
	ET = m.Env.PyDict_SetItem(m, ER, ES, ey)
	a = m.M
	if !(iD <= ET) {
		aM = 191
		aN = iD
		aO = ey
		goto i
	}
	sY = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < sY {
		goto di
	}
	sZ = sY + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = sZ
	if sZ != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
di:
	EU = m.G1
	EV = *(*int32)(unsafe.Add(a, uint32(EU)+uint32(_consts[242])))
	ez = Fn5744(m, EV)
	a = m.M
	if ez == 0 {
		c = ax
		d = 193
		goto a
	}
	EW = m.G37
	cZ = Fn5746(m, ez, EW)
	a = m.M
	if cZ == 0 {
		aM = 193
		aN = iD
		aO = ez
		goto i
	}
	s0 = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < s0 {
		goto dj
	}
	s1 = s0 + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = s1
	if s1 != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
dj:
	iE = 0
	s2 = 193
	EX = m.G1
	EY = *(*int32)(unsafe.Add(a, uint32(EX)+uint32(_consts[263])))
	eA = Fn5744(m, EY)
	a = m.M
	if eA == iE {
		dc = s2
		dd = iE
		de = cZ
		goto t
	}
	eB = Fn5752(m, cZ, eA)
	a = m.M
	if eB == 0 {
		gV = s2
		gW = iE
		gX = eA
		gY = cZ
		goto N
	}
	s3 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < s3 {
		goto dk
	}
	s4 = s3 + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = s4
	if s4 != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
dk:
	s5 = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < s5 {
		goto dl
	}
	s6 = s5 + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = s6
	if s6 != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
dl:
	gS = 0
	s7 = m.G1
	EZ = *(*int32)(unsafe.Add(a, uint32(s7)+uint32(_consts[160])))
	E0 = *(*int32)(unsafe.Add(a, uint32(s7)+uint32(_consts[272])))
	E1 = m.Env.PyDict_SetItem(m, EZ, E0, eB)
	a = m.M
	if !(gS <= E1) {
		aA = 193
		aB = gS
		aC = eB
		goto h
	}
	s8 = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < s8 {
		goto dm
	}
	s9 = s8 + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = s9
	if s9 != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
dm:
	E2 = m.G1
	E3 = *(*int32)(unsafe.Add(a, uint32(E2)+uint32(_consts[204])))
	aZ = Fn5744(m, E3)
	a = m.M
	if aZ == 0 {
		c = ax
		d = 196
		goto a
	}
	ta = 196
	E4 = m.G1
	E5 = *(*int32)(unsafe.Add(a, uint32(E4)+uint32(_consts[201])))
	bv = Fn5744(m, E5)
	a = m.M
	if bv == 0 {
		aA = ta
		aB = gS
		aC = aZ
		goto h
	}
	E6 = m.G1
	E7 = *(*int32)(unsafe.Add(a, uint32(E6)+uint32(_consts[194])))
	c0 = Fn5744(m, E7)
	a = m.M
	if c0 == 0 {
		aH = ta
		aI = 0
		aJ = bv
		aK = gS
		aL = aZ
		goto j
	}
	E8 = m.G1
	E9 = *(*int32)(unsafe.Add(a, uint32(E8)+uint32(_consts[211])))
	eC = Fn5744(m, E9)
	a = m.M
	if eC == 0 {
		tb = 0
		x = 196
		y = tb
		z = bv
		A = c0
		B = tb
		C = aZ
		goto d
	}
	eD = Fn5746(m, c0, eC)
	a = m.M
	if eD == 0 {
		tc = 0
		ap = eC
		aq = 196
		ar = bv
		as = c0
		at = tc
		au = tc
		av = aZ
		goto f
	}
	td = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < td {
		goto dn
	}
	te = td + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = te
	if te != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
dn:
	tf = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < tf {
		goto do
	}
	tg = tf + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = tg
	if tg != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
do:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eD
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aZ
	O = m.Env.PyTuple_FromArray(m, b+48, int32(3))
	a = m.M
	if O == 0 {
		bT = 196
		bU = bv
		bV = 0
		bW = eD
		bX = aZ
		goto u
	}
	th = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < th {
		goto dp
	}
	ti = th + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ti
	if ti != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
dp:
	tj = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < tj {
		goto dq
	}
	tk = tj + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = tk
	if tk != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
dq:
	tl = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < tl {
		goto dr
	}
	tm = tl + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = tm
	if tm != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
dr:
	tn = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < tn {
		goto fG
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = tn + 1
fG:
	gT = 196
	j = Fn5747(m, O)
	a = m.M
	if j == 0 {
		iF = 0
		k = O
		l = gT
		n = iF
		o = O
		p = iF
		q = iF
		goto c
	}
	to = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < to {
		goto ds
	}
	tp = to + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = tp
	if tp != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ds:
	tq = 0
	F = Fn5748(m, tq, j)
	a = m.M
	if F == 0 {
		iG = 0
		ap = O
		aq = gT
		ar = j
		as = tq
		at = iG
		au = iG
		av = iG
		goto f
	}
	tr = 0
	iH = m.G1
	ts = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[273])))
	Fa = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[216])))
	Fb = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[274])))
	t = Fn5749(m, F, j, ts, ts, tr, Fa, Fb)
	a = m.M
	if t == 0 {
		tt = 0
		ap = O
		aq = gT
		ar = j
		as = tr
		at = F
		au = tt
		av = tt
		goto f
	}
	if j == O {
		goto fH
	}
	tu = 0
	Fc = m.G1
	Fd = m.Env.PyDict_SetItemString(m, t, Fc+104743, O)
	a = m.M
	if Fd < tu {
		vx = O
		vy = gT
		vz = j
		vA = tu
		vB = F
		vC = t
		goto cR
	}
fH:
	tv = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < tv {
		goto dt
	}
	tw = tv + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = tw
	if tw != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
dt:
	tx = 199
	iI = 0
	Fe = m.G1
	Ff = *(*int32)(unsafe.Add(a, uint32(Fe)+uint32(_consts[188])))
	a0 = Fn5744(m, Ff)
	a = m.M
	if a0 == iI {
		bT = tx
		bU = j
		bV = iI
		bW = F
		bX = t
		goto u
	}
	an = m.Env.PyDict_New(m)
	a = m.M
	if an == 0 {
		dA = tx
		dB = 0
		dC = j
		dD = iI
		dE = F
		dF = a0
		dG = t
		goto z
	}
	ty = 0
	gU = 199
	tz = m.G1
	Fg = *(*int32)(unsafe.Add(a, uint32(tz)+uint32(_consts[275])))
	Fh = *(*int32)(unsafe.Add(a, uint32(tz)+uint32(_consts[276])))
	Fi = m.Env.PyDict_SetItem(m, an, Fg, Fh)
	a = m.M
	if Fi < ty {
		eR = gU
		eS = j
		eT = ty
		eU = an
		eV = F
		eW = a0
		eX = t
		goto x
	}
	tA = 0
	tB = m.G1
	Fj = *(*int32)(unsafe.Add(a, uint32(tB)+uint32(_consts[277])))
	Fk = *(*int32)(unsafe.Add(a, uint32(tB)+uint32(_consts[278])))
	Fl = m.Env.PyDict_SetItem(m, an, Fj, Fk)
	a = m.M
	if Fl < tA {
		eR = gU
		eS = j
		eT = tA
		eU = an
		eV = F
		eW = a0
		eX = t
		goto x
	}
	iJ = 0
	tC = m.G1
	Fm = *(*int32)(unsafe.Add(a, uint32(tC)+uint32(_consts[218])))
	Fn = *(*int32)(unsafe.Add(a, uint32(tC)+uint32(_consts[232])))
	Fo = m.Env.PyDict_SetItem(m, an, Fm, Fn)
	a = m.M
	if Fo < iJ {
		eR = gU
		eS = j
		eT = iJ
		eU = an
		eV = F
		eW = a0
		eX = t
		goto x
	}
	fw = m.G1
	Fp = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[279])))
	Fq = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[216])))
	Fr = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[160])))
	Fs = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[280])))
	bQ = Fn5750(m, fw+749472, 8, Fp, Fq, Fr, Fs)
	a = m.M
	if bQ == 0 {
		eR = gU
		eS = j
		eT = iJ
		eU = an
		eV = F
		eW = a0
		eX = t
		goto x
	}
	Ft = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bQ)
	a = m.M
	Fu = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(Fu)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(bQ)+64)) = iK
	tD = *(*int32)(unsafe.Add(a, uint32(iK)))
	if 1073741823 < tD {
		goto fI
	}
	*(*int32)(unsafe.Add(a, uint32(iK))) = tD + 1
fI:
	*(*int32)(unsafe.Add(a, uint32(bQ)+76)) = an
	fx = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fx {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = fx + 1
	if fx == 1073741823 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = fx
	if fx != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ai:
	tE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = tE
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bQ
	c1 = Fn5745(m, a0, b+52, -2147483647, tE)
	a = m.M
	tF = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < tF {
		goto du
	}
	tG = tF + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = tG
	if tG != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
du:
	tH = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < tH {
		goto dv
	}
	tI = tH + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = tI
	if tI != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
dv:
	if c1 == 0 {
		bT = 199
		bU = j
		bV = 0
		bW = F
		bX = t
		goto u
	}
	Fv = *(*int32)(unsafe.Add(a, uint32(t)+4))
	Fw = m.G9
	Fx = m.G1
	tJ = *(*int32)(unsafe.Add(a, uint32(Fx)+uint32(_consts[282])))
	if Fv != Fw {
		goto fJ
	}
	Fy = m.Env.PyDict_SetItem(m, t, tJ, c1)
	a = m.M
	tK = Fy
fK:
	tL = 0
	if tL <= tK {
		goto fL
	}
	eL = c1
	eM = 199
	eN = j
	eO = F
	eP = tL
	eQ = t
	goto y
fJ:
	Fz = m.Env.PyObject_SetItem(m, t, tJ, c1)
	a = m.M
	tK = Fz
	goto fK
fL:
	tM = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < tM {
		goto dw
	}
	tN = tM + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = tN
	if tN != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
dw:
	iL = 0
	FA = m.G1
	FB = *(*int32)(unsafe.Add(a, uint32(FA)+uint32(_consts[273])))
	c2 = Fn5751(m, F, FB, j, t, iL, iL)
	a = m.M
	if c2 == 0 {
		bT = 196
		bU = j
		bV = iL
		bW = F
		bX = t
		goto u
	}
	FC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c2)
	a = m.M
	tO = 0
	tP = m.G1
	FD = *(*int32)(unsafe.Add(a, uint32(tP)+uint32(_consts[160])))
	FE = *(*int32)(unsafe.Add(a, uint32(tP)+uint32(_consts[273])))
	FF = m.Env.PyDict_SetItem(m, FD, FE, c2)
	a = m.M
	if !(tO <= FF) {
		eL = c2
		eM = 196
		eN = j
		eO = F
		eP = tO
		eQ = t
		goto y
	}
	tQ = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < tQ {
		goto dx
	}
	tR = tQ + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = tR
	if tR != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
dx:
	tS = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < tS {
		goto dy
	}
	tT = tS + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = tT
	if tT != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
dy:
	tU = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < tU {
		goto dz
	}
	tV = tU + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = tV
	if tV != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
dz:
	tW = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < tW {
		goto dA
	}
	tX = tW + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = tX
	if tX != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
dA:
	FG = m.G1
	FH = *(*int32)(unsafe.Add(a, uint32(FG)+uint32(_consts[194])))
	c3 = Fn5744(m, FH)
	a = m.M
	if c3 == 0 {
		c = ax
		d = 212
		goto a
	}
	FI = m.G1
	FJ = *(*int32)(unsafe.Add(a, uint32(FI)+uint32(_consts[211])))
	eE = Fn5744(m, FJ)
	a = m.M
	if eE == 0 {
		aM = 212
		aN = 0
		aO = c3
		goto i
	}
	eF = Fn5746(m, c3, eE)
	a = m.M
	if eF == 0 {
		tY = 0
		bT = 212
		bU = c3
		bV = tY
		bW = eE
		bX = tY
		goto u
	}
	tZ = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < tZ {
		goto dB
	}
	t0 = tZ + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = t0
	if t0 != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
dB:
	t1 = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < t1 {
		goto dC
	}
	t2 = t1 + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = t2
	if t2 != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eF
	G = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if G == 0 {
		aA = 212
		aB = 0
		aC = eF
		goto h
	}
	t3 = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < t3 {
		goto dD
	}
	t4 = t3 + -1
	*(*int32)(unsafe.Add(a, uint32(eF))) = t4
	if t4 != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
dD:
	t5 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < t5 {
		goto fM
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = t5 + 1
fM:
	iM = 212
	Z = Fn5747(m, G)
	a = m.M
	if Z == 0 {
		t6 = 0
		ae = iM
		af = t6
		ag = G
		ah = t6
		ai = G
		goto e
	}
	t7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < t7 {
		goto dE
	}
	t8 = t7 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = t8
	if t8 != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
dE:
	t9 = 0
	ao = m.Env.PyDict_New(m)
	a = m.M
	if ao == 0 {
		bT = iM
		bU = Z
		bV = t9
		bW = G
		bX = 0
		goto u
	}
	FK = m.G1
	FL = *(*int32)(unsafe.Add(a, uint32(FK)+uint32(_consts[187])))
	az = Fn5744(m, FL)
	a = m.M
	if az == 0 {
		bT = iM
		bU = Z
		bV = t9
		bW = G
		bX = ao
		goto u
	}
	ua = 0
	ub = m.G1
	uc = *(*int32)(unsafe.Add(a, uint32(ub)+uint32(_consts[283])))
	FM = *(*int32)(unsafe.Add(a, uint32(ub)+uint32(_consts[216])))
	X = Fn5749(m, az, Z, uc, uc, ao, FM, ua)
	a = m.M
	if X != 0 {
		goto fN
	}
	ud = 0
	iX = ua
	iY = G
	iZ = ud
	i0 = ud
dF:
	a1 = az
	a2 = 212
	a3 = 0
	a4 = Z
	a5 = iX
	a6 = iY
	a7 = iZ
	a8 = i0
	a9 = ao
	goto o
fN:
	if Z == G {
		goto fO
	}
	ue = 0
	FN = m.G1
	FO = m.Env.PyDict_SetItemString(m, X, FN+104743, G)
	a = m.M
	if FO < ue {
		vu = ue
		vv = G
		goto dG
	}
fO:
	uf = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < uf {
		goto dH
	}
	ug = uf + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ug
	if ug != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
dH:
	uh = 213
	iN = 0
	FP = m.G1
	FQ = *(*int32)(unsafe.Add(a, uint32(FP)+uint32(_consts[188])))
	bR = Fn5744(m, FQ)
	a = m.M
	if bR == iN {
		iR = az
		iS = uh
		iT = Z
		iU = iN
		iV = X
		iW = ao
		goto aj
	}
	bw = m.Env.PyDict_New(m)
	a = m.M
	if bw == 0 {
		vq = uh
		vr = bR
		vs = iN
		goto dI
	}
	iO = 0
	ui = 213
	uj = m.G1
	FR = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[218])))
	FS = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[284])))
	FT = m.Env.PyDict_SetItem(m, bw, FR, FS)
	a = m.M
	if iO <= FT {
		goto fP
	}
	b4 = az
	b5 = ui
	b6 = Z
	b7 = bR
	b8 = bw
	b9 = iO
	ca = 0
	cb = X
	cc = ao
	goto v
dG:
	iX = vu
	iY = vv
	iZ = 0
	i0 = X
	goto dF
aj:
	vS = iR
	vT = iS
	vU = iT
	vV = iU
	vW = 0
	vX = iV
	vY = iW
	goto bI
dI:
	vt = 0
	a1 = az
	a2 = vq
	a3 = vt
	a4 = Z
	a5 = vr
	a6 = vs
	a7 = vt
	a8 = X
	a9 = ao
	goto o
fP:
	fy = m.G1
	FU = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[285])))
	FV = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[216])))
	FW = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[160])))
	FX = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[286])))
	c4 = Fn5750(m, fy+749488, 8, FU, FV, FW, FX)
	a = m.M
	if c4 == 0 {
		b4 = az
		b5 = ui
		b6 = Z
		b7 = bR
		b8 = bw
		b9 = iO
		ca = 0
		cb = X
		cc = ao
		goto v
	}
	FY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c4)+76)) = bw
	fz = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fz {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = fz + 1
	if fz == 1073741823 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = fz
	if fz != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
ak:
	uk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = uk
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c4
	c5 = Fn5745(m, bR, b+52, -2147483647, uk)
	a = m.M
	ul = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < ul {
		goto dJ
	}
	um = ul + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = um
	if um != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
dJ:
	un = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < un {
		goto dK
	}
	uo = un + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = uo
	if uo != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
dK:
	up = 213
	if c5 == 0 {
		vM = az
		vN = up
		vO = Z
		vP = 0
		vQ = X
		vR = ao
		goto bJ
	}
	FZ = *(*int32)(unsafe.Add(a, uint32(X)+4))
	F0 = m.G9
	F1 = m.G1
	uq = *(*int32)(unsafe.Add(a, uint32(F1)+uint32(_consts[287])))
	if FZ != F0 {
		goto fQ
	}
	F2 = m.Env.PyDict_SetItem(m, X, uq, c5)
	a = m.M
	ur = F2
fR:
	us = 0
	if ur < us {
		vq = up
		vr = us
		vs = c5
		goto dI
	}
	ut = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < ut {
		goto dL
	}
	uu = ut + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = uu
	if uu != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
dL:
	F4 = m.G1
	F5 = *(*int32)(unsafe.Add(a, uint32(F4)+uint32(_consts[283])))
	c6 = Fn5751(m, az, F5, Z, X, ao, 1)
	a = m.M
	if c6 != 0 {
		goto fS
	}
	iP = 0
	iX = iP
	iY = iP
	iZ = iP
	i0 = X
	goto dF
fQ:
	F3 = m.Env.PyObject_SetItem(m, X, uq, c5)
	a = m.M
	ur = F3
	goto fR
fS:
	F6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c6)
	a = m.M
	uv = 0
	uw = m.G1
	F7 = *(*int32)(unsafe.Add(a, uint32(uw)+uint32(_consts[160])))
	F8 = *(*int32)(unsafe.Add(a, uint32(uw)+uint32(_consts[283])))
	F9 = m.Env.PyDict_SetItem(m, F7, F8, c6)
	a = m.M
	if F9 < uv {
		vu = uv
		vv = c6
		goto dG
	}
	ux = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < ux {
		goto dM
	}
	uy = ux + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = uy
	if uy != 0 {
		goto dM
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
dM:
	uz = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < uz {
		goto dN
	}
	uA = uz + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = uA
	if uA != 0 {
		goto dN
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
dN:
	uB = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < uB {
		goto dO
	}
	uC = uB + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = uC
	if uC != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
dO:
	uD = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < uD {
		goto dP
	}
	uE = uD + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = uE
	if uE != 0 {
		goto dP
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
dP:
	uF = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < uF {
		goto dQ
	}
	uG = uF + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = uG
	if uG != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
dQ:
	aa = m.Env.PyDict_New(m)
	a = m.M
	if aa == 0 {
		c = 1
		d = 223
		goto a
	}
	Ga = m.G1
	Gb = *(*int32)(unsafe.Add(a, uint32(Ga)+uint32(_consts[187])))
	ad = Fn5744(m, Gb)
	a = m.M
	if ad == 0 {
		aM = 223
		aN = 0
		aO = aa
		goto i
	}
	uH = 0
	iQ = m.G1
	Gc = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[163])))
	uI = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[288])))
	Gd = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[216])))
	ab = Fn5749(m, ad, Gc, uI, uI, aa, Gd, uH)
	a = m.M
	if ab == 0 {
		aH = 223
		aI = 0
		aJ = aa
		aK = uH
		aL = ad
		goto j
	}
	fA = 224
	uJ = 0
	Ge = m.G1
	Gf = *(*int32)(unsafe.Add(a, uint32(Ge)+uint32(_consts[188])))
	c7 = Fn5744(m, Gf)
	a = m.M
	if c7 == 0 {
		eL = ab
		eM = fA
		eN = aa
		eO = uJ
		eP = 0
		eQ = ad
		goto y
	}
	bS = m.Env.PyDict_New(m)
	a = m.M
	if bS == 0 {
		vx = ab
		vy = fA
		vz = aa
		vA = c7
		vB = uJ
		vC = ad
		goto cR
	}
	uK = 0
	uL = m.G1
	Gg = *(*int32)(unsafe.Add(a, uint32(uL)+uint32(_consts[218])))
	Gh = *(*int32)(unsafe.Add(a, uint32(uL)+uint32(_consts[263])))
	Gi = m.Env.PyDict_SetItem(m, bS, Gg, Gh)
	a = m.M
	if Gi < uK {
		goto dR
	}
	fB = m.G1
	Gj = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[289])))
	Gk = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[216])))
	Gl = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[160])))
	Gm = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[290])))
	c8 = Fn5750(m, fB+749504, 8, Gj, Gk, Gl, Gm)
	a = m.M
	if c8 == 0 {
		goto dR
	}
	Gn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c8)+76)) = bS
	fC = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < fC {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = fC + 1
	if fC == 1073741823 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = fC
	if fC != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
al:
	uM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = uM
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c8
	c9 = Fn5745(m, c7, b+52, -2147483647, uM)
	a = m.M
	uN = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < uN {
		goto dS
	}
	uO = uN + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = uO
	if uO != 0 {
		goto dS
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
dS:
	uP = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < uP {
		goto dT
	}
	uQ = uP + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = uQ
	if uQ != 0 {
		goto dT
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
dT:
	if c9 == 0 {
		fD = ab
		fE = fA
		fF = aa
		fG = ad
		goto D
	}
	Go = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	Gp = m.G9
	Gq = m.G1
	uR = *(*int32)(unsafe.Add(a, uint32(Gq)+uint32(_consts[287])))
	if Go != Gp {
		goto fT
	}
	Gr = m.Env.PyDict_SetItem(m, ab, uR, c9)
	a = m.M
	uS = Gr
fU:
	uT = 0
	if uS < uT {
		iR = ab
		iS = fA
		iT = aa
		iU = uT
		iV = c9
		iW = ad
		goto aj
	}
	uU = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < uU {
		goto dU
	}
	uV = uU + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = uV
	if uV != 0 {
		goto dU
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
dU:
	uW = 223
	uX = m.G1
	Gt = *(*int32)(unsafe.Add(a, uint32(uX)+uint32(_consts[288])))
	Gu = *(*int32)(unsafe.Add(a, uint32(uX)+uint32(_consts[163])))
	da = Fn5751(m, ad, Gt, Gu, ab, aa, 1)
	a = m.M
	if da == 0 {
		fD = ab
		fE = uW
		fF = aa
		fG = ad
		goto D
	}
	Gv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, da)
	a = m.M
	uY = 0
	uZ = m.G1
	Gw = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[160])))
	Gx = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[288])))
	Gy = m.Env.PyDict_SetItem(m, Gw, Gx, da)
	a = m.M
	if Gy < uY {
		iR = ab
		iS = uW
		iT = aa
		iU = uY
		iV = da
		iW = ad
		goto aj
	}
	u0 = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < u0 {
		goto dV
	}
	u1 = u0 + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = u1
	if u1 != 0 {
		goto dV
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
dV:
	u2 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < u2 {
		goto dW
	}
	u3 = u2 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = u3
	if u3 != 0 {
		goto dW
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
dW:
	u4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < u4 {
		goto dX
	}
	u5 = u4 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = u5
	if u5 != 0 {
		goto dX
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
dX:
	u6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < u6 {
		goto dY
	}
	u7 = u6 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = u7
	if u7 != 0 {
		goto dY
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
dY:
	Gz = m.G1
	GA = *(*int32)(unsafe.Add(a, uint32(Gz)+uint32(_consts[283])))
	eG = Fn5744(m, GA)
	a = m.M
	if eG != 0 {
		goto fV
	}
	c = 1
	d = 236
	goto a
dR:
	vp = 0
	a1 = ab
	a2 = fA
	a3 = bS
	a4 = aa
	a5 = c7
	a6 = uK
	a7 = vp
	a8 = vp
	a9 = ad
	goto o
fT:
	Gs = m.Env.PyObject_SetItem(m, ab, uR, c9)
	a = m.M
	uS = Gs
	goto fU
fV:
	GB = m.G37
	db = Fn5746(m, eG, GB)
	a = m.M
	if db == 0 {
		aM = 236
		aN = 0
		aO = eG
		goto i
	}
	u8 = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < u8 {
		goto dZ
	}
	u9 = u8 + -1
	*(*int32)(unsafe.Add(a, uint32(eG))) = u9
	if u9 != 0 {
		goto dZ
	}
	m.Env.X_Py_Dealloc(m, eG)
	a = m.M
dZ:
	va = 236
	vb = 0
	GC = m.G1
	GD = *(*int32)(unsafe.Add(a, uint32(GC)+uint32(_consts[288])))
	eH = Fn5744(m, GD)
	a = m.M
	if eH == 0 {
		vc = 0
		aH = va
		aI = vb
		aJ = vc
		aK = vc
		aL = db
		goto j
	}
	eI = Fn5752(m, db, eH)
	a = m.M
	if eI == 0 {
		aH = va
		aI = vb
		aJ = eH
		aK = 0
		aL = db
		goto j
	}
	vd = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < vd {
		goto d0
	}
	ve = vd + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = ve
	if ve != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
d0:
	vf = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < vf {
		goto d1
	}
	vg = vf + -1
	*(*int32)(unsafe.Add(a, uint32(eH))) = vg
	if vg != 0 {
		goto d1
	}
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
d1:
	vh = 0
	vi = m.G1
	GE = *(*int32)(unsafe.Add(a, uint32(vi)+uint32(_consts[160])))
	GF = *(*int32)(unsafe.Add(a, uint32(vi)+uint32(_consts[291])))
	GG = m.Env.PyDict_SetItem(m, GE, GF, eI)
	a = m.M
	if !(vh <= GG) {
		i7 = eI
		i8 = 235
		i9 = vh
		goto aa
	}
	vj = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < vj {
		goto d2
	}
	vk = vj + -1
	*(*int32)(unsafe.Add(a, uint32(eI))) = vk
	if vk != 0 {
		goto d2
	}
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
d2:
	eJ = m.Env.PyDict_New(m)
	a = m.M
	if eJ == 0 {
		goto b
	}
	vl = 0
	vm = m.G1
	GH = *(*int32)(unsafe.Add(a, uint32(vm)+uint32(_consts[160])))
	GI = *(*int32)(unsafe.Add(a, uint32(vm)+uint32(_consts[292])))
	GJ = m.Env.PyDict_SetItem(m, GH, GI, eJ)
	a = m.M
	if !(vl <= GJ) {
		i7 = eJ
		i8 = 1
		i9 = vl
		goto aa
	}
	vn = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < vn {
		goto m
	}
	vo = vn + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = vo
	if vo != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
	goto m
d7:
	GR = m.Env.PyErr_Occurred(m)
	a = m.M
	if GR != 0 {
		goto m
	}
	GS = m.G1
	GT = m.G3
	GU = *(*int32)(unsafe.Add(a, uint32(GT)))
	m.Env.PyErr_SetString(m, GU, GS+25458)
	a = m.M
	goto m
d9:
	wT = 0
	goto ea
}
