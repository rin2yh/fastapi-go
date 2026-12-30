//go:build !arm64 && !amd64

package p40

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p39"
	"unsafe"
)

func Fn1752(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn4120(m *base.Module, l0 int32) int32 {
	a := m.M
	var jW, b, jX, dh, jY, jZ, j0, di, dj, bZ, b0, dk, dl, dm, dn, do int32
	var dp, cl, j1, j2, j3, j4, cm, dq, cn, dr, j5, ds, co, j6, cp, j7 int32
	var dt, cq, du, dv, cr, dw, dx, cs, x, by, dy, dz, ct, j8, j9, aU int32
	var b1, at, ka, kb, dA, dB, kc, dC, dD, cu, bz, kd, ke, cv, b2, cw int32
	var cx, b3, b4, cy, b5, cz, cA, kf, kg, dE, dF, b6, kh, b7, dG, dH int32
	var ki, dI, dJ, kj, au, dK, kk, dL, kl, dM, km, dN, kn, dO, ko, dP int32
	var kp, dQ, dR, dS, cB, b8, kq, kr, ks, dT, b9, kt, dU, ku, dV, kv int32
	var dW, kw, dX, bA, dY, dZ, d0, d1, kx, ky, d2, kz, kA, kB, cC, kC int32
	var d3, kD, kE, kF, cD, kG, kH, kI, kJ, cE, kK, kL, d4, kM, kN, ad int32
	var cF, kO, kP, kQ, kR, am, bB, kS, kT, aV, d5, kU, kV, kW, d6, d7 int32
	var bC, kX, kY, aW, d8, kZ, k0, k1, d9, ea, bD, k2, k3, aX, eb, k4 int32
	var k5, k6, ec, ed, bE, k7, k8, aY, ee, k9, la, lb, ef, eg, eh, lc int32
	var cG, ld, av, ei, le, ej, aZ, ek, lf, lg, lh, el, em, en, eo, ep int32
	var li, cH, lj, aw, eq, lk, er, a0, es, ll, lm, ln, et, eu, ev, ew int32
	var ax, lo, lp, lq, lr, ls, lt, lu, ex, a1, a2, lv, lw, lx, ly, lz int32
	var lA, cI, ey, a3, lB, lC, lD, ez, eA, eB, eC, eD, ca, lE, lF, cJ int32
	var lG, r, cb, eE, eF, eG, an, eH, a4, eI, lH, lI, lJ, eJ, eK, a5 int32
	var eL, lK, lL, lM, eM, eN, a6, eO, lN, lO, lP, eP, eQ, a7, eR, lQ int32
	var lR, lS, eS, eT, eU, eV, eW, lT, cK, lU, ay, eX, lV, eY, a8, eZ int32
	var lW, lX, lY, e0, e1, e2, e3, cL, lZ, l1, l2, az, e4, l3, e5, a9 int32
	var e6, l4, l5, l6, e7, e8, e9, fa, cM, l7, l8, l9, aA, fb, ma, fc int32
	var ba, fd, mb, mc, md, fe, ff, fg, fh, cc, me, mf, mg, fi, mh, K int32
	var fj, fk, cd, fl, bb, fm, mi, mj, mk, fn, fo, bc, fp, ml, mm, mn int32
	var fq, fr, fs, ft, cN, mo, mp, mq, aB, fu, mr, fv, bd, fw, ms, mt int32
	var mu, fx, fy, fz, fA, ce, mv, mw, mx, my, L, fB, fC, cf, fD, be int32
	var fE, mz, mA, mB, fF, fG, bf, fH, mC, mD, mE, fI, fJ, fK, fL, cO int32
	var mF, mG, fM, mH, aC, fN, mI, fO, bg, fP, mJ, mK, mL, fQ, fR, fS int32
	var fT, cP, mM, mN, fU, mO, aD, fV, mP, fW, bh, fX, mQ, mR, mS, fY int32
	var fZ, f0, f1, cg, mT, mU, mV, mW, N, f2, f3, ch, f4, bi, f5, mX int32
	var mY, mZ, f6, f7, bj, f8, m0, m1, m2, f9, ga, gb, gc, cQ, m3, m4 int32
	var gd, m5, aE, ge, m6, gf, bk, gg, m7, m8, m9, gh, gi, gj, gk, cR int32
	var na, nb, gl, nc, aF, gm, nd, gn, bl, gp, ne, nf, ng, gq, gr, gs int32
	var gt, cS, nh, ni, gu, nj, aG, gv, nk, gw, bm, gx, nl, nm, nn, gy int32
	var gz, gA, gB, cT, no, np, gC, nq, aH, gD, nr, gE, bn, gF, ns, nt int32
	var nu, gG, gH, gI, gJ, cU, nv, nw, gK, nx, aI, gL, ny, gM, bo, gN int32
	var nz, nA, nB, gO, gP, gQ, gR, nC, nD, O, nE, nF, nG, nH, gS, gT int32
	var gU, gV, gW, gX, nI, cV, nJ, aJ, gY, nK, nL, bp, gZ, g0, nM, nN int32
	var nO, g1, g2, g3, g4, cW, nP, nQ, nR, aK, g5, nS, g6, bq, g7, nT int32
	var nU, nV, g8, g9, ha, hb, nW, nX, aL, cX, hc, nY, nZ, br, q, hd int32
	var he, hf, hg, hh, hi, P, hj, hk, hl, hm, y, aM, hn, cY, ho, n0 int32
	var n1, f, hp, n2, n3, hq, hr, g, hs, ht, n4, n5, n6, hu, hv, n7 int32
	var n8, n9, hw, hx, oa, ob, oc, hy, hz, od, oe, of, hA, hB, og, oh int32
	var oi, hC, hD, oj, ok, ol, hE, hF, om, on, oo, op, oq, or, hG, os int32
	var ot, hH, hI, hJ, hK, ae, hL, hM, ou, ov, ow, bF, ox, oy, oz, oA int32
	var ao, oB, bG, aN, hN, hO, oC, oD, oE, hP, oF, oG, hQ, hR, hS, oH int32
	var oI, aO, oJ, hT, oK, oL, oM, hU, hV, hW, hX, hY, hZ, h0, h1, s int32
	var h2, bH, h3, oN, oO, oP, h4, h5, oQ, oR, oS, h6, h7, oT, oU, oV int32
	var h8, h9, oW, oX, oY, ia, bI, oZ, o0, o1, o2, af, o3, o4, cZ, ib int32
	var bJ, ic, id, o5, o6, o7, ie, ig, h, ih, ci, o8, o9, pa, pb, ii int32
	var pc, pd, pe, pf, c0, pg, ph, pi, pj, k, ij, aP, ik, pk, pl, pm int32
	var il, im, pn, po, pp, in, io, pq, pr, ps, ip, iq, pt, pu, pv, ir int32
	var is, pw, px, py, it, iu, pz, pA, pB, iv, bK, pC, pD, pE, pF, ag int32
	var iw, pG, ix, iy, iz, iA, iB, iC, iD, iE, pH, pI, pJ, iF, iG, G int32
	var c1, iH, pK, pL, pM, iI, pN, pO, pP, bL, pQ, pR, pS, pT, ap, pU int32
	var bM, iJ, iK, pV, pW, pX, iL, iM, H, iN, c2, iO, pY, pZ, p0, iP int32
	var iQ, p1, p2, p3, iR, bN, p4, p5, p6, p7, aq, p8, bO, c3, iS, p9 int32
	var qa, qb, iT, iU, qc, qd, ar, qe, iV, qf, iW, qg, qh, as, iX, iY int32
	var c4, iZ, qi, qj, bs, bt, i0, i1, i2, i3, qk, bu, i4, i5, ql, bv int32
	var i6, i7, i8, i9, qm, qn, qo, ja, jb, qp, qq, ah, cj, I, jc, jd int32
	var qr, qs, qt, je, jf, qu, qv, qw, jg, bP, qx, qy, qz, qA, aQ, jh int32
	var qB, bQ, bw, ji, jj, jk, jl, jm, jn, qC, qD, qE, jo, jp, bx, jq int32
	var jr, qF, qG, qH, js, jt, c5, c6, c7, c8, ju, ai, aj, ak, jv, c9 int32
	var jw, t, u, v, w, z, A, B, C, jx, i, j, jy, l, n, o int32
	var p, jz, D, E, F, Q, R, S, T, jA, U, J, V, W, X, Y int32
	var jB, jC, bR, bS, bT, bU, bV, jD, jE, bW, bX, bY, aR, jF, jG, Z int32
	var aa, ab, jH, jI, aS, aT, jJ, jK, ac, da, db, jL, jM, qI, qJ, qK int32
	var dc, dd, jN, jO, jP, jQ, d, c, e, qL, jR, qM, qN, de, jS, ck int32
	var qO, jT, jU, qP, qQ, qR, qS, al, qT, qU, jV, df, dg int32
	var qV int64
	_, _, _, _, _, _, _, _ = j5, oB, oJ, o3, pG, pU, p8, qB
	jW = m.G0
	b = jW - 256
	m.G0 = b
	jX = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[0])))
	if dh == 0 {
		goto ba
	}
	if dh != l0 {
		goto bb
	}
	df = 0
	dg = b
y:
	m.G0 = dg + 256
	return df
ba:
	di = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < di {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = di + 1
bc:
	dj = m.G1
	*(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[0]))) = l0
	bZ = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[1]))) = bZ
	b0 = 0
	if bZ == b0 {
		ac = b0
		goto h
	}
	dk = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < dk {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = dk + 1
bd:
	dl = m.G1
	dm = m.Env.PyImport_AddModuleRef(m, dl+19450)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[2]))) = dm
	if dm == 0 {
		ac = b0
		goto h
	}
	dn = m.G1
	do = m.Env.PyImport_AddModuleRef(m, dn+62459)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[3]))) = do
	if do == 0 {
		ac = b0
		goto h
	}
	dp = 0
	cl = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[0])))
	j2 = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[2])))
	j3 = m.Env.PyObject_SetAttrString(m, j1, cl+93996, j2)
	a = m.M
	if j3 < dp {
		ac = dp
		goto h
	}
	j4 = m.G7
	cm = *(*int32)(unsafe.Add(a, uint32(j4)))
	if cm&-65536 == 51314688 {
		goto be
	}
	dq = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(cm) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(cm)>>(uint(dq)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	cn = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cn + 23715
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cn + 53884
	dr = b + 48
	j5 = m.Env.PyOS_snprintf(m, dr, int32(200), cn+71310, b+dq)
	a = m.M
	ds = 1
	co = 0
	j6 = m.Env.PyErr_WarnEx(m, co, dr, ds)
	a = m.M
	if j6 < co {
		d = ds
		c = b
		e = co
		goto a
	}
be:
	cp = 0
	j7 = m.G1
	dt = m.Env.PyTuple_New(m, cp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[4]))) = dt
	if dt == cp {
		ac = cp
		goto h
	}
	cq = 0
	du = m.G1
	dv = m.Env.PyBytes_FromStringAndSize(m, du+122704, cq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[5]))) = dv
	if dv == cq {
		ac = cq
		goto h
	}
	cr = 0
	dw = m.G1
	dx = m.Env.PyUnicode_FromStringAndSize(m, dw+122704, cr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[6]))) = dx
	if dx == cr {
		ac = cr
		goto h
	}
	cs = 0
	x = m.Env.PyBytes_FromStringAndSize(m, cs, int32(4430))
	a = m.M
	if x == cs {
		d = 1
		c = b
		e = cs
		goto a
	}
	by = x + 16
	dy = 0
	dz = dy
	ct = dy
bf:
	j8 = m.G1
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(j8+297968+ct))))
	aU = dz
	b1 = j9 | 65280
	at = ct + 1
bg:
	if b1&1 == 0 {
		goto bh
	}
	ka = m.G1
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(ka+297968+at))))
	*(*uint8)(unsafe.Add(a, uint32(by+aU))) = uint8(kb)
	dA = 1
	b3 = aU + dA
	b4 = at + dA
bi:
	if 4430 <= uint32(b3) {
		goto bj
	}
	if b1&512 == 0 {
		dz = b3
		ct = b4
		goto bf
	}
	aU = b3
	b1 = int32(uint32(b1) >> 1)
	at = b4
	goto bg
bb:
	jY = m.G1
	jZ = m.G6
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	m.Env.PyErr_SetString(m, j0, jY+118117)
	a = m.M
	df = -1
	dg = b
	goto y
i:
	qT = m.G1
	qU = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[0])))
	if qU != 0 {
		goto bk
	}
	jV = -1
bl:
	df = jV
	dg = al
	goto y
a:
	qL = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(qL)+uint32(_consts[0])))
	if jR == 0 {
		goto bm
	}
	qM = m.G1
	qN = *(*int32)(unsafe.Add(a, uint32(qM)+uint32(_consts[1])))
	if e^1|base.B2i32(qN == 0) != 0 {
		ck = jR
		goto bn
	}
	de = m.G1
	Fn4137(m, de+23710, d, de+2021)
	a = m.M
	jS = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[0])))
	if jS == 0 {
		al = c
		goto i
	}
	ck = jS
bn:
	qO = m.G1
	*(*int32)(unsafe.Add(a, uint32(qO)+uint32(_consts[0]))) = 0
	jT = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < jT {
		al = c
		goto i
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = jU
	if jU != 0 {
		al = c
		goto i
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
	al = c
	goto i
z:
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	d = jP
	c = b
	e = jQ
	goto a
bo:
	qI = m.G1
	qJ = m.G6
	qK = *(*int32)(unsafe.Add(a, uint32(qJ)))
	m.Env.PyErr_SetString(m, qK, qI+70322)
	a = m.M
	dc = 1
	dd = 0
	jN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jN {
		d = dc
		c = b
		e = dd
		goto a
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = jO
	if jO != 0 {
		d = dc
		c = b
		e = dd
		goto a
	}
	jP = dc
	jQ = dd
	goto z
m:
	da = 1
	db = 0
	jL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jL {
		d = da
		c = b
		e = db
		goto a
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = jM
	if jM == 0 {
		jP = da
		jQ = db
		goto z
	}
	d = da
	c = b
	e = db
	goto a
h:
	d = 1
	c = b
	e = ac
	goto a
bj:
	if b4 != 2561 {
		goto bo
	}
	cy = 0
	b5 = cy
	cz = cy
	cA = cy
bp:
	kf = m.G1
	kg = int32(*(*uint16)(unsafe.Add(a, uint32(kf+297168+b5))))
	dE = kg & 1023
	dF = 0
	b6 = m.Env.PyUnicode_DecodeUTF8(m, by+cz, dE, dF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b6
	if b6 == dF {
		b7 = b6
		goto A
	}
	if uint32(cA) < 40 {
		b7 = b6
		goto A
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	kh = *(*int32)(unsafe.Add(a, uint32(b)+48))
	b7 = kh
A:
	if b7 != 0 {
		goto bq
	}
	dG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dG {
		goto B
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dH
	if dH != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
B:
	d = 1
	c = b
	e = 0
	goto a
bh:
	dB = at + 2
	kc = m.G1
	dC = kc + 297968 + at
	dD = int32(*(*int8)(unsafe.Add(a, uint32(dC))))
	cu = dD & 255
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(dC+1))))
	if dD <= -1 {
		goto br
	}
	cv = dB
	b2 = bz
	cw = cu
C:
	cx = b2 + 3
	if cx == 0 {
		goto bs
	}
	base.MemoryCopy(m, by+aU, by+(aU-(cw+b2))+-3, cx)
bs:
	b3 = cx + aU
	b4 = cv
	goto bi
br:
	if !(base.I32_extend8_s(bz) < 0) {
		cv = dB
		b2 = bz & 31
		cw = bz<<2&384 + cu
		goto C
	}
	kd = m.G1
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(kd+297968+at+2))))
	cv = at + 3
	b2 = ke
	cw = bz<<7&16256 + cu
	goto C
bt:
	kj = m.G1
	au = by + dI
	dK = m.Env.PyBytes_FromStringAndSize(m, au, int32(62))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[7]))) = dK
	if dK == 0 {
		goto m
	}
	kk = m.G1
	dL = m.Env.PyBytes_FromStringAndSize(m, au+62, int32(435))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[8]))) = dL
	if dL == 0 {
		goto m
	}
	kl = m.G1
	dM = m.Env.PyBytes_FromStringAndSize(m, au+497, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[9]))) = dM
	if dM == 0 {
		goto m
	}
	km = m.G1
	dN = m.Env.PyBytes_FromStringAndSize(m, au+504, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[10]))) = dN
	if dN == 0 {
		goto m
	}
	kn = m.G1
	dO = m.Env.PyBytes_FromStringAndSize(m, au+509, int32(34))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[11]))) = dO
	if dO == 0 {
		goto m
	}
	ko = m.G1
	dP = m.Env.PyBytes_FromStringAndSize(m, au+543, int32(131))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[12]))) = dP
	if dP == 0 {
		goto m
	}
	kp = m.G1
	dQ = m.Env.PyBytes_FromStringAndSize(m, au+674, int32(43))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[13]))) = dQ
	if dQ == 0 {
		goto m
	}
	dR = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dR {
		goto D
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dS
	if dS != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
D:
	cB = 156
bu:
	b8 = 0
	kq = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(kq+932756+cB)))
	ks = m.Env.PyObject_Hash(m, kr)
	a = m.M
	if ks == -1 {
		ac = b8
		goto h
	}
	dT = cB + 4
	if dT != 976 {
		cB = dT
		goto bu
	}
	b9 = 1
	kt = m.G1
	dU = m.Env.PyLong_FromLong(m, b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[14]))) = dU
	if dU == 0 {
		d = b9
		c = b
		e = b8
		goto a
	}
	ku = m.G1
	dV = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[15]))) = dV
	if dV == 0 {
		d = b9
		c = b
		e = b8
		goto a
	}
	kv = m.G1
	dW = m.Env.PyLong_FromLong(m, int32(14))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[16]))) = dW
	if dW == 0 {
		d = b9
		c = b
		e = b8
		goto a
	}
	kw = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = kw
	dX = 1
	bA = m.Env.PyTuple_Pack(m, dX, b)
	a = m.M
	if bA == 0 {
		goto bv
	}
	dY = m.G1
	dZ = Fn4121(m, 0, dY+788960, bA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[17]))) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < d0 {
		d2 = dZ
		goto bw
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = d1
	if d1 != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
bx:
	kx = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[17])))
	d2 = ky
bw:
	if d2 != 0 {
		goto by
	}
bv:
	kz = m.Env.PyErr_Occurred(m)
	a = m.M
	if kz != 0 {
		ac = dX
		goto h
	}
by:
	kA = m.Env.PyErr_Occurred(m)
	a = m.M
	if kA != 0 {
		goto g
	}
	kB = m.Env.PyErr_Occurred(m)
	a = m.M
	if kB != 0 {
		goto g
	}
	cC = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[17])))
	d3 = Fn4121(m, kC, cC+789048, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[18]))) = d3
	if d3 != 0 {
		goto bz
	}
	kD = m.Env.PyErr_Occurred(m)
	a = m.M
	if kD != 0 {
		goto g
	}
bz:
	kE = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[19])))
	if kF == 0 {
		goto bA
	}
	cD = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[0])))
	kH = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[20])))
	kI = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[21])))
	kJ = m.Env.PyObject_SetAttr(m, kG, kH, kI)
	a = m.M
	if kJ < 0 {
		goto g
	}
bA:
	cE = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if cE == 0 {
		goto g
	}
	kK = m.G1
	kL = m.Env.PyDict_GetItemString(m, cE, kK+23715)
	a = m.M
	if kL != 0 {
		goto bB
	}
	d4 = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[0])))
	kN = m.Env.PyDict_SetItemString(m, cE, d4+23715, kM)
	a = m.M
	if kN < 0 {
		goto g
	}
bB:
	ad = m.G1
	cF = m.G9
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[22]))) = cF
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[23]))) = cF
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[24]))) = cF
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[25]))) = ad + 933688
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[26]))) = ad + 933596
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[27]))) = ad + 933536
	kO = Fn4122(m)
	a = m.M
	if kO < 0 {
		goto g
	}
	kP = Fn4123(m)
	a = m.M
	if kP < 0 {
		goto g
	}
	kQ = Fn4124(m)
	a = m.M
	if kQ < 0 {
		goto g
	}
	kR = Fn4125(m)
	a = m.M
	if kR < 0 {
		goto g
	}
	am = 1
	bB = 0
	kS = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[28])))
	aV = Fn4126(m, kT, bB, bB, bB, bB)
	a = m.M
	if aV != 0 {
		goto bC
	}
	d = 5
	c = b
	e = am
	goto a
bq:
	ki = m.G1
	*(*int32)(unsafe.Add(a, uint32(ki+932756+b5+156))) = b7
	dI = cz + dE
	dJ = cA + 1
	if dJ != 198 {
		b5 = b5 + 4
		cz = dI
		cA = dJ
		goto bp
	}
	goto bt
g:
	ac = 1
	goto h
bC:
	d5 = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[1])))
	kV = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[28])))
	kW = m.Env.PyDict_SetItem(m, kU, kV, aV)
	a = m.M
	if 0 <= kW {
		goto bD
	}
	Q = 5
	R = aV
	S = bB
	T = 0
j:
	jA = 0
	U = Q
	J = R
	V = jA
	W = S
	X = T
	Y = jA
k:
	jB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < jB {
		goto E
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = jC
	if jC != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
E:
	if V == 0 {
		bW = U
		bX = W
		bY = X
		aR = Y
		goto p
	}
	bR = U
	bS = V
	bT = W
	bU = X
	bV = Y
F:
	jD = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < jD {
		bW = bR
		bX = bT
		bY = bU
		aR = bV
		goto p
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = jE
	if jE != 0 {
		bW = bR
		bX = bT
		bY = bU
		aR = bV
		goto p
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
	bW = bR
	bX = bT
	bY = bU
	aR = bV
p:
	if aR == 0 {
		goto q
	}
	jF = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < jF {
		goto q
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = jG
	if jG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
q:
	if bY == 0 {
		aS = bW
		aT = bX
		goto r
	}
	Z = bW
	aa = bX
	ab = bY
n:
	jH = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < jH {
		aS = Z
		aT = aa
		goto r
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = jI
	if jI != 0 {
		aS = Z
		aT = aa
		goto r
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	aS = Z
	aT = aa
r:
	if aT == 0 {
		d = aS
		c = b
		e = am
		goto a
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < jJ {
		d = aS
		c = b
		e = am
		goto a
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = jK
	if jK != 0 {
		d = aS
		c = b
		e = am
		goto a
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	d = aS
	c = b
	e = am
	goto a
bD:
	d6 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < d6 {
		goto G
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = d7
	if d7 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
G:
	bC = 0
	kX = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[29])))
	aW = Fn4126(m, kY, bC, bC, bC, bC)
	a = m.M
	if aW == 0 {
		d = 6
		c = b
		e = am
		goto a
	}
	d8 = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[1])))
	k0 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[29])))
	k1 = m.Env.PyDict_SetItem(m, kZ, k0, aW)
	a = m.M
	if !(0 <= k1) {
		Q = 6
		R = aW
		S = bC
		T = 0
		goto j
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < d9 {
		goto H
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ea
	if ea != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
H:
	bD = 0
	k2 = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[30])))
	aX = Fn4126(m, k3, bD, bD, bD, bD)
	a = m.M
	if aX == 0 {
		d = 7
		c = b
		e = am
		goto a
	}
	eb = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[1])))
	k5 = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[30])))
	k6 = m.Env.PyDict_SetItem(m, k4, k5, aX)
	a = m.M
	if !(0 <= k6) {
		Q = 7
		R = aX
		S = bD
		T = 0
		goto j
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ec {
		goto I
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = ed
	if ed != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
I:
	bE = 0
	k7 = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[31])))
	aY = Fn4126(m, k8, bE, bE, bE, bE)
	a = m.M
	if aY == 0 {
		d = 8
		c = b
		e = am
		goto a
	}
	ee = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[1])))
	la = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[31])))
	lb = m.Env.PyDict_SetItem(m, k9, la, aY)
	a = m.M
	if !(0 <= lb) {
		Q = 8
		R = aY
		S = bE
		T = 0
		goto j
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ef {
		goto J
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = eg
	if eg != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
J:
	eh = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lc
	cG = 0
	ld = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[33])))
	av = Fn4126(m, ld, b+48, 1, cG, cG)
	a = m.M
	if av == 0 {
		d = 9
		c = b
		e = 1
		goto a
	}
	ei = 9
	le = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[32])))
	aZ = Fn4127(m, av, ej)
	a = m.M
	if aZ == 0 {
		D = ei
		E = av
		F = cG
		goto e
	}
	ek = 0
	lf = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[1])))
	lh = m.Env.PyDict_SetItem(m, lg, ej, aZ)
	a = m.M
	if lh < ek {
		l = ei
		n = av
		o = aZ
		p = ek
		goto c
	}
	el = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < el {
		goto K
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = em
	if em != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
K:
	en = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < en {
		goto L
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = eo
	if eo != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
L:
	ep = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = li
	cH = 0
	lj = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[35])))
	aw = Fn4126(m, lj, b+48, 1, cH, cH)
	a = m.M
	if aw != 0 {
		goto bE
	}
	d = 10
	c = b
	e = 1
	goto a
e:
	Q = D
	R = E
	S = F
	T = 0
	goto j
c:
	jz = 0
	U = l
	J = n
	V = o
	W = p
	X = jz
	Y = jz
	goto k
bE:
	eq = 10
	lk = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[34])))
	a0 = Fn4127(m, aw, er)
	a = m.M
	if a0 == 0 {
		D = eq
		E = aw
		F = cH
		goto e
	}
	es = 0
	ll = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[1])))
	ln = m.Env.PyDict_SetItem(m, lm, er, a0)
	a = m.M
	if ln < es {
		l = eq
		n = aw
		o = a0
		p = es
		goto c
	}
	et = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < et {
		goto M
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = eu
	if eu != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
M:
	ev = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ev {
		goto N
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ew
	if ew != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
N:
	ax = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lo
	lp = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lp
	lq = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = lq
	lr = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = lr
	ls = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ls
	lt = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lt
	lu = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[42])))
	ex = 0
	a1 = Fn4126(m, lu, b+48, 6, ex, ex)
	a = m.M
	if a1 == 0 {
		d = 11
		c = b
		e = 1
		goto a
	}
	a2 = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lv
	lw = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lw
	lx = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = lx
	ly = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ly
	lz = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = lz
	lA = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lA
	cI = 0
bF:
	ey = *(*int32)(unsafe.Add(a, uint32(b+48+cI)))
	a3 = Fn4127(m, a1, ey)
	a = m.M
	if a3 == 0 {
		goto O
	}
	lB = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[1])))
	lD = m.Env.PyDict_SetItem(m, lC, ey, a3)
	a = m.M
	if lD < 0 {
		goto O
	}
	ez = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ez {
		goto P
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = eA
	if eA != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
P:
	eB = cI + 4
	if eB != 24 {
		cI = eB
		goto bF
	}
	eC = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < eC {
		goto Q
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = eD
	if eD != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
Q:
	ca = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lE
	qV = *(*int64)(unsafe.Add(a, uint32(ca)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = qV
	lF = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = lF
	cJ = 0
	lG = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[46])))
	r = Fn4126(m, lG, b+48, 4, cJ, cJ)
	a = m.M
	if r != 0 {
		goto bG
	}
	d = 13
	c = b
	e = 1
	goto a
b:
	jy = 0
	Q = i
	R = j
	S = jy
	T = jy
	goto j
f:
	jx = 0
	U = z
	J = A
	V = B
	W = jx
	X = C
	Y = jx
	goto k
R:
	gV = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gV {
		goto S
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gW
	if gW != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
S:
	if gU == 0 {
		goto o
	}
	gX = m.G1
	nI = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nI
	cV = 0
	nJ = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[48])))
	aJ = Fn4126(m, nJ, b+48, 1, cV, cV)
	a = m.M
	if aJ != 0 {
		goto bH
	}
	d = 36
	c = b
	e = 1
	goto a
O:
	l = 11
	n = a1
	o = a3
	p = 0
	goto c
bG:
	cb = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[45])))
	eF = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[49])))
	eG = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[44])))
	an = 13
	eH = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[43])))
	a4 = Fn4127(m, r, eH)
	a = m.M
	if a4 == 0 {
		D = an
		E = r
		F = cJ
		goto e
	}
	eI = 0
	lH = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[1])))
	lJ = m.Env.PyDict_SetItem(m, lI, eH, a4)
	a = m.M
	if lJ < eI {
		l = an
		n = r
		o = a4
		p = eI
		goto c
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eJ {
		goto T
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eK
	if eK != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
T:
	a5 = Fn4127(m, r, eG)
	a = m.M
	if a5 == 0 {
		i = an
		j = r
		goto b
	}
	eL = 0
	lK = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[1])))
	lM = m.Env.PyDict_SetItem(m, lL, eG, a5)
	a = m.M
	if lM < eL {
		l = an
		n = r
		o = a5
		p = eL
		goto c
	}
	eM = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eM {
		goto U
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = eN
	if eN != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
U:
	a6 = Fn4127(m, r, eF)
	a = m.M
	if a6 == 0 {
		i = an
		j = r
		goto b
	}
	eO = 0
	lN = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[1])))
	lP = m.Env.PyDict_SetItem(m, lO, eF, a6)
	a = m.M
	if lP < eO {
		l = an
		n = r
		o = a6
		p = eO
		goto c
	}
	eP = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eP {
		goto V
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = eQ
	if eQ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
V:
	a7 = Fn4127(m, r, eE)
	a = m.M
	if a7 == 0 {
		i = an
		j = r
		goto b
	}
	eR = 0
	lQ = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[1])))
	lS = m.Env.PyDict_SetItem(m, lR, eE, a7)
	a = m.M
	if lS < eR {
		l = an
		n = r
		o = a7
		p = eR
		goto c
	}
	eS = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < eS {
		goto W
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = eT
	if eT != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
W:
	eU = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eU {
		goto X
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eV
	if eV != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
X:
	eW = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lT
	cK = 0
	lU = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[51])))
	ay = Fn4126(m, lU, b+48, 1, cK, cK)
	a = m.M
	if ay == 0 {
		d = 19
		c = b
		e = 1
		goto a
	}
	eX = 19
	lV = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[50])))
	a8 = Fn4127(m, ay, eY)
	a = m.M
	if a8 == 0 {
		D = eX
		E = ay
		F = cK
		goto e
	}
	eZ = 0
	lW = m.G1
	lX = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[1])))
	lY = m.Env.PyDict_SetItem(m, lX, eY, a8)
	a = m.M
	if lY < eZ {
		l = eX
		n = ay
		o = a8
		p = eZ
		goto c
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < e0 {
		goto Y
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = e1
	if e1 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
Y:
	e2 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < e2 {
		goto Z
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = e3
	if e3 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
Z:
	cL = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lZ
	l1 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[53])))
	l2 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[54])))
	az = Fn4126(m, l1, b+48, 1, l2, 2)
	a = m.M
	if az == 0 {
		d = 21
		c = b
		e = 1
		goto a
	}
	e4 = 21
	l3 = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[52])))
	a9 = Fn4127(m, az, e5)
	a = m.M
	if a9 == 0 {
		i = e4
		j = az
		goto b
	}
	e6 = 0
	l4 = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[1])))
	l6 = m.Env.PyDict_SetItem(m, l5, e5, a9)
	a = m.M
	if l6 < e6 {
		l = e4
		n = az
		o = a9
		p = e6
		goto c
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < e7 {
		goto aa
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = e8
	if e8 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aa:
	e9 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < e9 {
		goto ab
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fa
	if fa != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ab:
	cM = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l7
	l8 = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[56])))
	l9 = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[57])))
	aA = Fn4126(m, l8, b+48, 1, l9, 2)
	a = m.M
	if aA == 0 {
		d = 22
		c = b
		e = 1
		goto a
	}
	fb = 22
	ma = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[55])))
	ba = Fn4127(m, aA, fc)
	a = m.M
	if ba == 0 {
		i = fb
		j = aA
		goto b
	}
	fd = 0
	mb = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[1])))
	md = m.Env.PyDict_SetItem(m, mc, fc, ba)
	a = m.M
	if md < fd {
		l = fb
		n = aA
		o = ba
		p = fd
		goto c
	}
	fe = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fe {
		goto ac
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = ff
	if ff != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
ac:
	fg = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fg {
		goto ad
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fh
	if fh != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ad:
	cc = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = me
	mf = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mf
	mg = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[60])))
	fi = 2
	mh = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[61])))
	K = Fn4126(m, mg, b+48, fi, mh, fi)
	a = m.M
	if K == 0 {
		d = 23
		c = b
		e = 1
		goto a
	}
	fj = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[59])))
	cd = 23
	fl = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[58])))
	bb = Fn4127(m, K, fl)
	a = m.M
	if bb == 0 {
		i = cd
		j = K
		goto b
	}
	fm = 0
	mi = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[1])))
	mk = m.Env.PyDict_SetItem(m, mj, fl, bb)
	a = m.M
	if mk < fm {
		l = cd
		n = K
		o = bb
		p = fm
		goto c
	}
	fn = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fn {
		goto ae
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fo
	if fo != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
ae:
	bc = Fn4127(m, K, fk)
	a = m.M
	if bc == 0 {
		i = cd
		j = K
		goto b
	}
	fp = 0
	ml = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[1])))
	mn = m.Env.PyDict_SetItem(m, mm, fk, bc)
	a = m.M
	if mn < fp {
		z = cd
		A = K
		B = bc
		C = fp
		goto f
	}
	fq = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fq {
		goto af
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fr
	if fr != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
af:
	fs = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fs {
		goto ag
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ft
	if ft != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ag:
	cN = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mo
	mp = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[31])))
	mq = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[63])))
	aB = Fn4126(m, mp, b+48, 1, mq, 2)
	a = m.M
	if aB == 0 {
		d = 24
		c = b
		e = 1
		goto a
	}
	fu = 24
	mr = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[62])))
	bd = Fn4127(m, aB, fv)
	a = m.M
	if bd == 0 {
		i = fu
		j = aB
		goto b
	}
	fw = 0
	ms = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[1])))
	mu = m.Env.PyDict_SetItem(m, mt, fv, bd)
	a = m.M
	if mu < fw {
		z = fu
		A = aB
		B = bd
		C = fw
		goto f
	}
	fx = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fx {
		goto ah
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fy
	if fy != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
ah:
	fz = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fz {
		goto ai
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fA
	if fA != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ai:
	ce = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mv
	mw = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mw
	mx = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[66])))
	my = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[67])))
	L = Fn4126(m, mx, b+48, 2, my, 1)
	a = m.M
	if L == 0 {
		d = 25
		c = b
		e = 1
		goto a
	}
	fB = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[65])))
	cf = 25
	fD = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[64])))
	be = Fn4127(m, L, fD)
	a = m.M
	if be == 0 {
		i = cf
		j = L
		goto b
	}
	fE = 0
	mz = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[1])))
	mB = m.Env.PyDict_SetItem(m, mA, fD, be)
	a = m.M
	if mB < fE {
		l = cf
		n = L
		o = be
		p = fE
		goto c
	}
	fF = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fF {
		goto aj
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fG
	if fG != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aj:
	bf = Fn4127(m, L, fC)
	a = m.M
	if bf == 0 {
		i = cf
		j = L
		goto b
	}
	fH = 0
	mC = m.G1
	mD = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[1])))
	mE = m.Env.PyDict_SetItem(m, mD, fC, bf)
	a = m.M
	if mE < fH {
		z = cf
		A = L
		B = bf
		C = fH
		goto f
	}
	fI = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fI {
		goto ak
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fJ
	if fJ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
ak:
	fK = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fK {
		goto al
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fL
	if fL != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
al:
	cO = m.G1
	mF = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mF
	mG = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[69])))
	fM = 1
	mH = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[70])))
	aC = Fn4126(m, mG, b+48, fM, mH, fM)
	a = m.M
	if aC == 0 {
		d = 26
		c = b
		e = 1
		goto a
	}
	fN = 26
	mI = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[68])))
	bg = Fn4127(m, aC, fO)
	a = m.M
	if bg == 0 {
		i = fN
		j = aC
		goto b
	}
	fP = 0
	mJ = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[1])))
	mL = m.Env.PyDict_SetItem(m, mK, fO, bg)
	a = m.M
	if mL < fP {
		z = fN
		A = aC
		B = bg
		C = fP
		goto f
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fQ {
		goto am
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fR
	if fR != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
am:
	fS = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fS {
		goto an
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fT
	if fT != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
an:
	cP = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mM
	mN = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[72])))
	fU = 1
	mO = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[73])))
	aD = Fn4126(m, mN, b+48, fU, mO, fU)
	a = m.M
	if aD == 0 {
		d = 27
		c = b
		e = 1
		goto a
	}
	fV = 27
	mP = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[71])))
	bh = Fn4127(m, aD, fW)
	a = m.M
	if bh == 0 {
		i = fV
		j = aD
		goto b
	}
	fX = 0
	mQ = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[1])))
	mS = m.Env.PyDict_SetItem(m, mR, fW, bh)
	a = m.M
	if mS < fX {
		z = fV
		A = aD
		B = bh
		C = fX
		goto f
	}
	fY = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fY {
		goto ao
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fZ
	if fZ != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
ao:
	f0 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < f0 {
		goto ap
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = f1
	if f1 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ap:
	cg = m.G1
	mT = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mT
	mU = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mU
	mV = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[76])))
	mW = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[77])))
	N = Fn4126(m, mV, b+48, 2, mW, 1)
	a = m.M
	if N == 0 {
		d = 28
		c = b
		e = 1
		goto a
	}
	f2 = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[75])))
	ch = 28
	f4 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[74])))
	bi = Fn4127(m, N, f4)
	a = m.M
	if bi == 0 {
		i = ch
		j = N
		goto b
	}
	f5 = 0
	mX = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[1])))
	mZ = m.Env.PyDict_SetItem(m, mY, f4, bi)
	a = m.M
	if mZ < f5 {
		l = ch
		n = N
		o = bi
		p = f5
		goto c
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < f6 {
		goto aq
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = f7
	if f7 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
aq:
	bj = Fn4127(m, N, f3)
	a = m.M
	if bj == 0 {
		i = ch
		j = N
		goto b
	}
	f8 = 0
	m0 = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[1])))
	m2 = m.Env.PyDict_SetItem(m, m1, f3, bj)
	a = m.M
	if m2 < f8 {
		z = ch
		A = N
		B = bj
		C = f8
		goto f
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < f9 {
		goto ar
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = ga
	if ga != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
ar:
	gb = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gb {
		goto as
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gc
	if gc != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
as:
	cQ = m.G1
	m3 = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = m3
	m4 = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[79])))
	gd = 1
	m5 = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[80])))
	aE = Fn4126(m, m4, b+48, gd, m5, gd)
	a = m.M
	if aE == 0 {
		d = 29
		c = b
		e = 1
		goto a
	}
	ge = 29
	m6 = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[78])))
	bk = Fn4127(m, aE, gf)
	a = m.M
	if bk == 0 {
		i = ge
		j = aE
		goto b
	}
	gg = 0
	m7 = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[1])))
	m9 = m.Env.PyDict_SetItem(m, m8, gf, bk)
	a = m.M
	if m9 < gg {
		z = ge
		A = aE
		B = bk
		C = gg
		goto f
	}
	gh = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gh {
		goto at
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gi
	if gi != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
at:
	gj = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gj {
		goto au
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gk
	if gk != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
au:
	cR = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = na
	nb = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[82])))
	gl = 1
	nc = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[83])))
	aF = Fn4126(m, nb, b+48, gl, nc, gl)
	a = m.M
	if aF == 0 {
		d = 30
		c = b
		e = 1
		goto a
	}
	gm = 30
	nd = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[81])))
	bl = Fn4127(m, aF, gn)
	a = m.M
	if bl == 0 {
		i = gm
		j = aF
		goto b
	}
	gp = 0
	ne = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[1])))
	ng = m.Env.PyDict_SetItem(m, nf, gn, bl)
	a = m.M
	if ng < gp {
		z = gm
		A = aF
		B = bl
		C = gp
		goto f
	}
	gq = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gq {
		goto av
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = gr
	if gr != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
av:
	gs = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < gs {
		goto aw
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = gt
	if gt != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aw:
	cS = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nh
	ni = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[85])))
	gu = 1
	nj = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[86])))
	aG = Fn4126(m, ni, b+48, gu, nj, gu)
	a = m.M
	if aG == 0 {
		d = 31
		c = b
		e = 1
		goto a
	}
	gv = 31
	nk = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[84])))
	bm = Fn4127(m, aG, gw)
	a = m.M
	if bm == 0 {
		i = gv
		j = aG
		goto b
	}
	gx = 0
	nl = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[1])))
	nn = m.Env.PyDict_SetItem(m, nm, gw, bm)
	a = m.M
	if nn < gx {
		z = gv
		A = aG
		B = bm
		C = gx
		goto f
	}
	gy = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gy {
		goto ax
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = gz
	if gz != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
ax:
	gA = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < gA {
		goto ay
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = gB
	if gB != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ay:
	cT = m.G1
	no = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = no
	np = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[88])))
	gC = 1
	nq = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[89])))
	aH = Fn4126(m, np, b+48, gC, nq, gC)
	a = m.M
	if aH == 0 {
		d = 32
		c = b
		e = 1
		goto a
	}
	gD = 32
	nr = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[87])))
	bn = Fn4127(m, aH, gE)
	a = m.M
	if bn == 0 {
		i = gD
		j = aH
		goto b
	}
	gF = 0
	ns = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[1])))
	nu = m.Env.PyDict_SetItem(m, nt, gE, bn)
	a = m.M
	if nu < gF {
		z = gD
		A = aH
		B = bn
		C = gF
		goto f
	}
	gG = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gG {
		goto az
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = gH
	if gH != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
az:
	gI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gI {
		goto aA
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gJ
	if gJ != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aA:
	cU = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nv
	nw = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[91])))
	gK = 1
	nx = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[92])))
	aI = Fn4126(m, nw, b+48, gK, nx, gK)
	a = m.M
	if aI == 0 {
		d = 33
		c = b
		e = 1
		goto a
	}
	gL = 33
	ny = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[90])))
	bo = Fn4127(m, aI, gM)
	a = m.M
	if bo == 0 {
		i = gL
		j = aI
		goto b
	}
	gN = 0
	nz = m.G1
	nA = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[1])))
	nB = m.Env.PyDict_SetItem(m, nA, gM, bo)
	a = m.M
	if nB < gN {
		z = gL
		A = aI
		B = bo
		C = gN
		goto f
	}
	gO = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gO {
		goto aB
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gP
	if gP != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
aB:
	gQ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gQ {
		goto aC
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = gR
	if gR != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aC:
	nC = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[36])))
	O = Fn4128(m, nD)
	a = m.M
	if O == 0 {
		d = 35
		c = b
		e = 1
		goto a
	}
	nE = m.G22
	if O == nE {
		goto aD
	}
	nF = m.G21
	if O == nF {
		goto aD
	}
	nG = m.G5
	if O != nG {
		goto bI
	}
aD:
	nH = m.G22
	gU = base.B2i32(O == nH)
	goto R
bI:
	gS = 0
	gT = m.Env.PyObject_IsTrue(m, O)
	a = m.M
	if gS <= gT {
		gU = gT
		goto R
	}
	Q = 35
	R = O
	S = gS
	T = 0
	goto j
d:
	U = t
	J = P
	V = aM
	W = u
	X = v
	Y = w
	goto k
aE:
	jw = 0
	t = y
	u = jw
	v = f
	w = jw
	goto d
s:
	t = 61
	u = 0
	v = f
	w = c9
	goto d
o:
	s = m.Env.PyDict_New(m)
	a = m.M
	if s != 0 {
		goto bJ
	}
	d = 65
	c = b
	e = 1
	goto a
bH:
	gY = 36
	nK = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[47])))
	bp = Fn4127(m, aJ, nL)
	a = m.M
	if bp == 0 {
		D = gY
		E = aJ
		F = cV
		goto e
	}
	gZ = 0
	g0 = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[1])))
	nN = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[93])))
	nO = m.Env.PyDict_SetItem(m, nM, nN, bp)
	a = m.M
	if nO < gZ {
		z = gY
		A = aJ
		B = bp
		C = gZ
		goto f
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < g1 {
		goto aF
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = g2
	if g2 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
aF:
	g3 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < g3 {
		goto aG
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = g4
	if g4 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aG:
	cW = m.G1
	nP = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nP
	nQ = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[95])))
	nR = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[96])))
	aK = Fn4126(m, nQ, b+48, 1, nR, 2)
	a = m.M
	if aK == 0 {
		d = 38
		c = b
		e = 1
		goto a
	}
	g5 = 38
	nS = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[94])))
	bq = Fn4127(m, aK, g6)
	a = m.M
	if bq == 0 {
		i = g5
		j = aK
		goto b
	}
	g7 = 0
	nT = m.G1
	nU = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[1])))
	nV = m.Env.PyDict_SetItem(m, nU, g6, bq)
	a = m.M
	if nV < g7 {
		z = g5
		A = aK
		B = bq
		C = g7
		goto f
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < g8 {
		goto aH
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = g9
	if g9 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
aH:
	ha = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ha {
		goto aI
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = hb
	if hb != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aI:
	nW = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[93])))
	aL = Fn4128(m, nX)
	a = m.M
	if aL == 0 {
		d = 40
		c = b
		e = 1
		goto a
	}
	cX = 0
	hc = 40
	nY = m.G1
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[39])))
	br = Fn4128(m, nZ)
	a = m.M
	if br == cX {
		D = hc
		E = aL
		F = cX
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aL
	q = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if q == 0 {
		hd = 0
		U = hc
		J = aL
		V = br
		W = cX
		X = hd
		Y = hd
		goto k
	}
	he = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < he {
		goto aJ
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = hf
	if hf != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aJ:
	hg = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < hg {
		goto aK
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = hh
	if hh != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aK:
	hi = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hi {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = hi + 1
bK:
	P = Fn4129(m, q)
	a = m.M
	if P == 0 {
		hj = 0
		bR = 40
		bS = q
		bT = hj
		bU = hj
		bV = q
		goto F
	}
	hk = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hk {
		goto aL
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hl
	if hl != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aL:
	hm = 0
	y = 40
	aM = Fn4130(m, P)
	a = m.M
	if aM == 0 {
		hn = 0
		U = y
		J = P
		V = hn
		W = hm
		X = hn
		Y = q
		goto k
	}
	cY = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[97])))
	n0 = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[98])))
	n1 = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[99])))
	f = Fn4131(m, aM, P, ho, ho, n0, n1)
	a = m.M
	if f == 0 {
		t = y
		u = hm
		v = 0
		w = q
		goto d
	}
	if P == q {
		goto bL
	}
	hp = 0
	n2 = m.G1
	n3 = m.Env.PyDict_SetItemString(m, f, n2+95045, q)
	a = m.M
	if !(hp <= n3) {
		t = y
		u = hp
		v = f
		w = q
		goto d
	}
bL:
	hq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hq {
		goto aM
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hr
	if hr != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aM:
	g = m.Env.PyDict_New(m)
	a = m.M
	if g == 0 {
		goto aE
	}
	hs = 0
	ht = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[100])))
	n5 = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[101])))
	n6 = m.Env.PyDict_SetItem(m, g, n4, n5)
	a = m.M
	if n6 < hs {
		t = y
		u = hs
		v = f
		w = g
		goto d
	}
	hu = 0
	hv = m.G1
	n7 = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[102])))
	n8 = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[103])))
	n9 = m.Env.PyDict_SetItem(m, g, n7, n8)
	a = m.M
	if n9 < hu {
		t = y
		u = hu
		v = f
		w = g
		goto d
	}
	hw = 0
	hx = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[104])))
	ob = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[105])))
	oc = m.Env.PyDict_SetItem(m, g, oa, ob)
	a = m.M
	if oc < hw {
		t = y
		u = hw
		v = f
		w = g
		goto d
	}
	hy = 0
	hz = m.G1
	od = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[106])))
	oe = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[107])))
	of = m.Env.PyDict_SetItem(m, g, od, oe)
	a = m.M
	if of < hy {
		t = y
		u = hy
		v = f
		w = g
		goto d
	}
	hA = 0
	hB = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[108])))
	oh = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[109])))
	oi = m.Env.PyDict_SetItem(m, g, og, oh)
	a = m.M
	if oi < hA {
		t = y
		u = hA
		v = f
		w = g
		goto d
	}
	hC = 0
	hD = m.G1
	oj = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[110])))
	ok = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[111])))
	ol = m.Env.PyDict_SetItem(m, g, oj, ok)
	a = m.M
	if ol < hC {
		t = y
		u = hC
		v = f
		w = g
		goto d
	}
	hE = 0
	hF = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[112])))
	on = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[113])))
	oo = m.Env.PyDict_SetItem(m, g, om, on)
	a = m.M
	if oo < hE {
		t = y
		u = hE
		v = f
		w = g
		goto d
	}
	op = *(*int32)(unsafe.Add(a, uint32(f)+4))
	oq = m.G9
	or = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[114])))
	if op != oq {
		goto bM
	}
	os = m.Env.PyDict_SetItem(m, f, hG, g)
	a = m.M
	hH = os
bN:
	hI = 0
	if hH < hI {
		t = y
		u = hI
		v = f
		w = g
		goto d
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hJ {
		goto aN
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = hK
	if hK != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aN:
	ae = m.Env.PyDict_New(m)
	a = m.M
	if ae != 0 {
		goto bO
	}
	hL = 0
	t = 61
	u = hL
	v = f
	w = hL
	goto d
bM:
	ot = m.Env.PyObject_SetItem(m, f, hG, g)
	a = m.M
	hH = ot
	goto bN
bO:
	hM = m.G1
	ou = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[115])))
	ov = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[116])))
	ow = m.Env.PyDict_SetItem(m, ae, ou, ov)
	a = m.M
	if ow < 0 {
		c9 = ae
		goto s
	}
	bF = m.G1
	ox = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[117])))
	oy = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[98])))
	oz = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[1])))
	oA = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[118])))
	ao = Fn4132(m, bF+788864, 2, ox, oy, oz, oA)
	a = m.M
	if ao == 0 {
		c9 = ae
		goto s
	}
	oB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+76)) = ae
	bG = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bG {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bG + 1
	if bG == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bG
	if bG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
t:
	aN = Fn4133(m, ao)
	a = m.M
	if aN == 0 {
		t = 61
		u = ao
		v = f
		w = 0
		goto d
	}
	hN = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < hN {
		goto aO
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = hO
	if hO != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aO:
	oC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	oD = m.G9
	oE = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[119])))
	if oC != oD {
		goto bP
	}
	oF = m.Env.PyDict_SetItem(m, f, hP, aN)
	a = m.M
	hQ = oF
bQ:
	if hQ < 0 {
		c9 = aN
		goto s
	}
	hR = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < hR {
		goto aP
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = hS
	if hS != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aP:
	oH = m.G1
	oI = *(*int32)(unsafe.Add(a, uint32(oH)+uint32(_consts[97])))
	aO = Fn4134(m, aM, oI, P, f)
	a = m.M
	if aO == 0 {
		goto aE
	}
	oJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aO)
	a = m.M
	hT = m.G1
	oK = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[1])))
	oL = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[97])))
	oM = m.Env.PyDict_SetItem(m, oK, oL, aO)
	a = m.M
	if 0 <= oM {
		goto bR
	}
	t = y
	u = 0
	v = f
	w = aO
	goto d
bP:
	oG = m.Env.PyObject_SetItem(m, f, hP, aN)
	a = m.M
	hQ = oG
	goto bQ
bR:
	hU = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < hU {
		goto aQ
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = hV
	if hV != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aQ:
	hW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hW {
		goto aR
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = hX
	if hX != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aR:
	hY = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < hY {
		goto aS
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = hZ
	if hZ != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aS:
	h0 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < h0 {
		goto o
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = h1
	if h1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto o
bJ:
	h2 = 0
	bH = 65
	h3 = m.G1
	oN = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[120])))
	oO = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[121])))
	oP = m.Env.PyDict_SetItem(m, s, oN, oO)
	a = m.M
	if oP < h2 {
		D = bH
		E = s
		F = h2
		goto e
	}
	h4 = 0
	h5 = m.G1
	oQ = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[122])))
	oR = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[123])))
	oS = m.Env.PyDict_SetItem(m, s, oQ, oR)
	a = m.M
	if oS < h4 {
		D = bH
		E = s
		F = h4
		goto e
	}
	h6 = 0
	h7 = m.G1
	oT = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[124])))
	oU = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[125])))
	oV = m.Env.PyDict_SetItem(m, s, oT, oU)
	a = m.M
	if oV < h6 {
		D = bH
		E = s
		F = h6
		goto e
	}
	h8 = 0
	h9 = m.G1
	oW = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[115])))
	oX = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[126])))
	oY = m.Env.PyDict_SetItem(m, s, oW, oX)
	a = m.M
	if oY < h8 {
		D = bH
		E = s
		F = h8
		goto e
	}
	ia = 0
	bI = m.G1
	oZ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[127])))
	o0 = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[98])))
	o1 = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[1])))
	o2 = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[128])))
	af = Fn4132(m, bI+788880, ia, oZ, o0, o1, o2)
	a = m.M
	if af == 0 {
		Q = bH
		R = s
		S = 0
		T = ia
		goto j
	}
	o3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	o4 = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(af)+64)) = cZ
	ib = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < ib {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = ib + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(af)+76)) = s
	bJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bJ {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bJ + 1
	if bJ == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bJ
	if bJ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
u:
	ic = 0
	id = m.G1
	o5 = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[1])))
	o6 = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[127])))
	o7 = m.Env.PyDict_SetItem(m, o5, o6, af)
	a = m.M
	if ic <= o7 {
		goto bT
	}
	ai = 65
	aj = af
	ak = ic
l:
	jv = 0
	bR = ai
	bS = aj
	bT = jv
	bU = jv
	bV = ak
	goto F
bT:
	ie = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ie {
		goto aT
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ig
	if ig != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aT:
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == 0 {
		d = 85
		c = b
		e = 1
		goto a
	}
	ih = 0
	ci = 85
	o8 = m.G1
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[130])))
	pa = m.G22
	pb = m.Env.PyDict_SetItem(m, h, o9, pa)
	a = m.M
	if pb < ih {
		ai = ci
		aj = h
		ak = ih
		goto l
	}
	ii = 0
	pc = m.G1
	pd = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[124])))
	pe = m.G5
	pf = m.Env.PyDict_SetItem(m, h, pd, pe)
	a = m.M
	if pf < ii {
		ai = ci
		aj = h
		ak = ii
		goto l
	}
	c0 = 0
	pg = m.G1
	ph = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[131])))
	pi = m.G21
	pj = m.Env.PyDict_SetItem(m, h, ph, pi)
	a = m.M
	if pj < c0 {
		ai = ci
		aj = h
		ak = c0
		goto l
	}
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		ai = ci
		aj = h
		ak = c0
		goto l
	}
	ij = 0
	aP = 85
	ik = m.G1
	pk = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[120])))
	pl = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[132])))
	pm = m.Env.PyDict_SetItem(m, k, pk, pl)
	a = m.M
	if pm < ij {
		l = aP
		n = k
		o = h
		p = ij
		goto c
	}
	il = 0
	im = m.G1
	pn = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[122])))
	po = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[123])))
	pp = m.Env.PyDict_SetItem(m, k, pn, po)
	a = m.M
	if pp < il {
		l = aP
		n = k
		o = h
		p = il
		goto c
	}
	in = 0
	io = m.G1
	pq = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[130])))
	pr = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[116])))
	ps = m.Env.PyDict_SetItem(m, k, pq, pr)
	a = m.M
	if ps < in {
		l = aP
		n = k
		o = h
		p = in
		goto c
	}
	ip = 0
	iq = m.G1
	pt = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[124])))
	pu = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[125])))
	pv = m.Env.PyDict_SetItem(m, k, pt, pu)
	a = m.M
	if pv < ip {
		l = aP
		n = k
		o = h
		p = ip
		goto c
	}
	ir = 0
	is = m.G1
	pw = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[131])))
	px = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[116])))
	py = m.Env.PyDict_SetItem(m, k, pw, px)
	a = m.M
	if py < ir {
		l = aP
		n = k
		o = h
		p = ir
		goto c
	}
	it = 0
	iu = m.G1
	pz = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[115])))
	pA = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[116])))
	pB = m.Env.PyDict_SetItem(m, k, pz, pA)
	a = m.M
	if pB < it {
		l = aP
		n = k
		o = h
		p = it
		goto c
	}
	iv = 0
	bK = m.G1
	pC = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[133])))
	pD = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[98])))
	pE = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[1])))
	pF = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[134])))
	ag = Fn4132(m, bK+788896, iv, pC, pD, pE, pF)
	a = m.M
	if ag == 0 {
		iw = 0
		U = aP
		J = k
		V = h
		W = iw
		X = iw
		Y = iv
		goto k
	}
	pG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+68)) = h
	ix = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ix {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ix + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(ag)+76)) = k
	iy = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < iy {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = iy + 1
bV:
	iz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < iz {
		goto aU
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = iA
	if iA != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aU:
	iB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < iB {
		goto aV
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = iC
	if iC != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aV:
	iD = 0
	iE = m.G1
	pH = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[1])))
	pI = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[133])))
	pJ = m.Env.PyDict_SetItem(m, pH, pI, ag)
	a = m.M
	if !(iD <= pJ) {
		Z = 85
		aa = iD
		ab = ag
		goto n
	}
	iF = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < iF {
		goto aW
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = iG
	if iG != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aW:
	G = m.Env.PyDict_New(m)
	a = m.M
	if G == 0 {
		d = 193
		c = b
		e = 1
		goto a
	}
	c1 = 193
	iH = m.G1
	pK = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[120])))
	pL = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[132])))
	pM = m.Env.PyDict_SetItem(m, G, pK, pL)
	a = m.M
	if !(0 <= pM) {
		Z = c1
		aa = 0
		ab = G
		goto n
	}
	iI = m.G1
	pN = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[115])))
	pO = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[135])))
	pP = m.Env.PyDict_SetItem(m, G, pN, pO)
	a = m.M
	if !(0 <= pP) {
		Z = c1
		aa = 0
		ab = G
		goto n
	}
	bL = m.G1
	pQ = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[136])))
	pR = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[98])))
	pS = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[1])))
	pT = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[137])))
	ap = Fn4132(m, bL+788912, 0, pQ, pR, pS, pT)
	a = m.M
	if ap == 0 {
		Z = c1
		aa = 0
		ab = G
		goto n
	}
	pU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+76)) = G
	bM = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bM {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bM + 1
	if bM == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bM
	if bM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
v:
	iJ = 0
	iK = m.G1
	pV = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[1])))
	pW = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[136])))
	pX = m.Env.PyDict_SetItem(m, pV, pW, ap)
	a = m.M
	if !(iJ <= pX) {
		Q = 193
		R = ap
		S = iJ
		T = 0
		goto j
	}
	iL = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < iL {
		goto aX
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = iM
	if iM != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aX:
	H = m.Env.PyDict_New(m)
	a = m.M
	if H == 0 {
		d = 208
		c = b
		e = 1
		goto a
	}
	iN = 0
	c2 = 208
	iO = m.G1
	pY = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[138])))
	pZ = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[55])))
	p0 = m.Env.PyDict_SetItem(m, H, pY, pZ)
	a = m.M
	if p0 < iN {
		D = c2
		E = H
		F = iN
		goto e
	}
	iP = 0
	iQ = m.G1
	p1 = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[115])))
	p2 = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[139])))
	p3 = m.Env.PyDict_SetItem(m, H, p1, p2)
	a = m.M
	if p3 < iP {
		D = c2
		E = H
		F = iP
		goto e
	}
	iR = 0
	bN = m.G1
	p4 = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[140])))
	p5 = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[98])))
	p6 = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[1])))
	p7 = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[141])))
	aq = Fn4132(m, bN+788928, iR, p4, p5, p6, p7)
	a = m.M
	if aq != 0 {
		goto bW
	}
	c5 = c2
	c6 = H
	c7 = 0
	c8 = iR
aY:
	ju = 0
	U = c5
	J = c6
	V = ju
	W = c7
	X = ju
	Y = c8
	goto k
aZ:
	d = 234
	c = b
	e = 1
	goto a
bW:
	p8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+76)) = H
	bO = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bO {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bO + 1
	if bO == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bO
	if bO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
w:
	c3 = 0
	iS = m.G1
	p9 = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[1])))
	qa = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[140])))
	qb = m.Env.PyDict_SetItem(m, p9, qa, aq)
	a = m.M
	if !(c3 <= qb) {
		Z = 208
		aa = c3
		ab = aq
		goto n
	}
	iT = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < iT {
		goto a0
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = iU
	if iU != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
a0:
	qc = m.G1
	qd = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[29])))
	ar = Fn4128(m, qd)
	a = m.M
	if ar == 0 {
		d = 231
		c = b
		e = 1
		goto a
	}
	qe = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[142])))
	qf = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	iW = *(*int32)(unsafe.Add(a, uint32(qf)+72))
	if iW == 0 {
		goto bX
	}
	qg = m.T0[iW].(func(*base.Module, int32, int32) int32)(m, ar, iV)
	a = m.M
	as = qg
bY:
	if as != 0 {
		goto bZ
	}
	Z = 231
	aa = c3
	ab = ar
	goto n
bX:
	qh = m.Env.PyObject_GetAttr(m, ar, iV)
	a = m.M
	as = qh
	goto bY
bZ:
	iX = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < iX {
		goto a1
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = iY
	if iY != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
a1:
	c4 = 0
	iZ = 231
	qi = m.G1
	qj = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[37])))
	bs = Fn4128(m, qj)
	a = m.M
	if bs == c4 {
		D = iZ
		E = as
		F = c4
		goto e
	}
	bt = Fn4135(m, as, bs)
	a = m.M
	if bt == 0 {
		Q = iZ
		R = as
		S = c4
		T = bs
		goto j
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < i0 {
		goto a2
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = i1
	if i1 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
a2:
	i2 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < i2 {
		goto a3
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = i3
	if i3 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bt
	qk = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = qk
	bu = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if bu == 0 {
		ai = 231
		aj = bt
		ak = 0
		goto l
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < i4 {
		goto a4
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = i5
	if i5 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
a4:
	ql = m.G9
	bv = Fn4135(m, ql, bu)
	a = m.M
	if bv == 0 {
		Z = 231
		aa = 0
		ab = bu
		goto n
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < i6 {
		goto a5
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = i7
	if i7 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
a5:
	i8 = 0
	i9 = m.G1
	qm = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[1])))
	qn = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[143])))
	qo = m.Env.PyDict_SetItem(m, qm, qn, bv)
	a = m.M
	if !(i8 <= qo) {
		ai = 231
		aj = bv
		ak = i8
		goto l
	}
	ja = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ja {
		goto a6
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = jb
	if jb != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
a6:
	qp = m.G1
	qq = *(*int32)(unsafe.Add(a, uint32(qp)+uint32(_consts[68])))
	ah = Fn4128(m, qq)
	a = m.M
	if ah == 0 {
		goto aZ
	}
	cj = 234
	I = m.Env.PyDict_New(m)
	a = m.M
	if I == 0 {
		i = cj
		j = ah
		goto b
	}
	jc = 0
	jd = m.G1
	qr = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[120])))
	qs = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[132])))
	qt = m.Env.PyDict_SetItem(m, I, qr, qs)
	a = m.M
	if qt < jc {
		c5 = cj
		c6 = ah
		c7 = jc
		c8 = I
		goto aY
	}
	je = 0
	jf = m.G1
	qu = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[115])))
	qv = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[144])))
	qw = m.Env.PyDict_SetItem(m, I, qu, qv)
	a = m.M
	if qw < je {
		c5 = cj
		c6 = ah
		c7 = je
		c8 = I
		goto aY
	}
	jg = 0
	bP = m.G1
	qx = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[145])))
	qy = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[98])))
	qz = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[1])))
	qA = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[146])))
	aQ = Fn4132(m, bP+788944, jg, qx, qy, qz, qA)
	a = m.M
	if aQ == 0 {
		jh = 0
		U = cj
		J = ah
		V = jh
		W = jh
		X = jg
		Y = I
		goto k
	}
	qB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aQ)+76)) = I
	bQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bQ {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bQ + 1
	if bQ == 1073741823 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bQ
	if bQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aQ
	bw = Fn4136(m, ah, b+52, -2147483647)
	a = m.M
	ji = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ji {
		goto a7
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = jj
	if jj != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
a7:
	jk = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < jk {
		goto a8
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = jl
	if jl != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
a8:
	if bw == 0 {
		goto aZ
	}
	jm = 0
	jn = m.G1
	qC = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[1])))
	qD = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[145])))
	qE = m.Env.PyDict_SetItem(m, qC, qD, bw)
	a = m.M
	if !(jm <= qE) {
		ai = 234
		aj = bw
		ak = jm
		goto l
	}
	jo = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < jo {
		goto a9
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = jp
	if jp != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
a9:
	bx = m.Env.PyDict_New(m)
	a = m.M
	if bx == 0 {
		goto g
	}
	jq = 0
	jr = m.G1
	qF = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[1])))
	qG = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[147])))
	qH = m.Env.PyDict_SetItem(m, qF, qG, bx)
	a = m.M
	if !(jq <= qH) {
		ai = 1
		aj = bx
		ak = jq
		goto l
	}
	js = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < js {
		al = b
		goto i
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = jt
	if jt != 0 {
		al = b
		goto i
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
	al = b
	goto i
bm:
	qP = m.Env.PyErr_Occurred(m)
	a = m.M
	if qP != 0 {
		al = c
		goto i
	}
	qQ = m.G1
	qR = m.G3
	qS = *(*int32)(unsafe.Add(a, uint32(qR)))
	m.Env.PyErr_SetString(m, qS, qQ+23710)
	a = m.M
	al = c
	goto i
bk:
	jV = 0
	goto bl
}
func Fn4222(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, jM, b, dz, jN, dA, jO, dB, jP, jQ, U, dC, I, aH, dD, dE int32
	var jR, jS, jT, dF, dG, jU, jV, jW, dH, dI, jX, jY, jZ, dJ, dK, j0 int32
	var j1, j2, cm, a1, j3, j4, j5, j6, f, dL, cn, dM, dN, dO, j7, dP int32
	var j8, dQ, j9, ka, n, bB, a2, co, kb, dR, kc, kd, ke, kf, kg, kh int32
	var ki, kj, kk, kl, km, bC, dS, dT, kn, J, x, bD, dU, bE, dV, dW int32
	var cp, ko, kp, kq, kr, ks, kt, ku, cq, kv, kw, dX, dY, dZ, kx, ky int32
	var d0, kz, cr, d1, d2, kA, bF, d3, d4, a3, kB, aI, bG, d5, d6, d7 int32
	var kC, d8, kD, d9, kE, kF, ea, eb, ec, ed, ee, kG, ef, kH, eg, kI int32
	var kJ, eh, cs, kK, ei, kL, ej, kM, kN, V, ek, kO, el, kP, em, kQ int32
	var kR, en, eo, ep, eq, ct, er, kS, cu, kT, a4, es, et, kU, kV, kW int32
	var eu, cv, W, kX, kY, cw, bH, ev, ew, ex, ey, a5, ez, eA, kZ, k0 int32
	var X, eB, eC, bI, eD, eE, eF, eG, eH, eI, eJ, cx, eK, eL, k1, k2 int32
	var k3, k4, eM, eN, eO, k5, eP, k6, eQ, k7, k8, y, eR, k9, la, lb int32
	var lc, eS, eT, eU, eV, eW, cy, eX, ld, le, K, eY, lf, lg, bJ, cz int32
	var eZ, e0, e1, e2, e3, cA, a6, e4, a7, e5, e6, cB, e7, e8, e9, fa int32
	var fb, fc, fd, cC, z, lh, li, lj, a8, lk, ll, Y, cD, lm, fe, ln int32
	var ff, lo, lp, cE, fg, fh, lq, lr, aJ, cF, ls, lt, aK, cG, fi, fj int32
	var cH, cI, fk, fl, bK, a9, bL, lu, lv, lw, ba, fm, fn, fo, cJ, fp int32
	var fq, fr, fs, ft, cK, lx, ly, L, fu, lz, lA, cL, bM, fv, fw, fx int32
	var fy, fz, fA, bb, lB, o, lC, fB, fC, fD, fE, bN, lD, lE, bc, lF int32
	var lG, aL, cM, fF, fG, cN, cO, fH, fI, bd, bO, bP, lH, Z, fJ, lI int32
	var g, fK, fL, cP, fM, fN, ah, cQ, lJ, lK, N, cR, lL, lM, p, lN int32
	var lO, O, cS, lP, fO, lQ, fP, lR, lS, P, fQ, lT, fR, lU, fS, lV int32
	var lW, aa, lX, fT, lY, fU, lZ, l5, ai, l6, l7, cT, cU, fV, fW, fX int32
	var fY, fZ, aM, bQ, f0, l8, l9, aj, f1, aN, f2, f3, f4, f5, f6, f7 int32
	var f8, f9, ga, gb, gc, gd, ma, mb, cV, bR, ge, gf, gg, gh, gi, gj int32
	var be, mc, md, me, ak, mf, gk, gl, gm, gn, cW, mg, gp, mh, gq, mi int32
	var mj, gr, gs, gt, gu, al, gv, mk, ml, ab, mm, j, bf, gw, aO, gx int32
	var aP, gy, bg, bS, mn, mo, cX, mp, cY, gz, gA, bT, gB, h, gC, mq int32
	var mr, ms, mt, gD, gE, bU, mu, mv, mw, gF, mx, gG, my, gH, mz, mA int32
	var am, gI, mB, bh, gJ, mC, gK, mD, mE, Q, gL, gM, cZ, gN, gO, aQ int32
	var an, gP, mF, gQ, mG, mH, c0, ac, mI, gR, gS, aR, mJ, mK, mL, mM int32
	var mN, R, i, bV, gT, aS, gU, aT, gV, bi, bW, mO, mP, aU, mQ, gW int32
	var gX, bX, mR, c1, gY, mS, ad, mT, mU, c2, c3, gZ, g0, g1, g2, g3 int32
	var bj, c4, g4, bk, g5, g6, g7, g8, mV, g9, mW, c5, ha, hb, c6, hc int32
	var hd, c7, he, hf, mX, mY, mZ, m0, m1, m2, c8, bY, hg, hh, hi, hj int32
	var hk, hl, bl, m3, m4, m5, c, m6, hm, hn, ho, hp, hq, hr, hs, m7 int32
	var ht, m8, hu, m9, na, hv, hw, bZ, nb, nc, hx, c9, nd, hy, ne, hz int32
	var nf, ng, ao, nh, hA, ni, hB, nj, nk, ap, nl, hC, nm, hD, nn, no int32
	var aV, da, np, nq, aW, db, hE, hF, dc, dd, hG, hH, b0, bm, b1, nr int32
	var ns, nt, aq, hI, hJ, hK, hL, hM, hN, de, hO, hP, df, nu, hQ, nv int32
	var hR, nw, nx, hS, hT, hU, hV, b2, dg, ny, nz, ae, nA, nB, dh, di int32
	var hW, hX, hY, hZ, bn, h0, h1, nC, ar, nD, h2, h3, h4, nE, h5, nF int32
	var h6, nG, nH, h7, h8, h9, ia, ib, nI, ic, nJ, id, nK, nL, nM, nN int32
	var ie, ig, nO, ih, nP, nQ, bo, bp, ii, bq, br, bs, b3, b4, nR, nS int32
	var nT, aX, ij, bt, ik, nU, nV, nW, b5, il, b6, nX, nY, q, nZ, im int32
	var n0, in, n1, n2, aY, io, ip, n3, n4, iq, n5, ir, n6, n7, k, dj int32
	var n8, is, it, n9, oa, ob, oc, od, oe, of, og, oh, oi, oj, b7, ok int32
	var b8, dk, iu, A, ol, iv, om, iw, ix, b9, iy, iz, iA, iB, iC, af int32
	var on, oo, dl, dm, iD, iE, iF, iG, bu, dn, iH, iI, op, iJ, iK, iL int32
	var iM, ca, iN, iO, oq, iP, or, do, iQ, iR, dp, iS, iT, dq, iU, iV int32
	var iW, iX, iY, iZ, os, ot, ou, ov, dr, ds, dt, i0, cb, cc, cd, ce int32
	var cf, as, ow, i1, i2, ox, oy, oz, oA, oB, oC, aZ, du, oD, oE, oF int32
	var i3, dv, dw, dx, cg, bv, bw, bx, by, bz, bA, i4, i5, i6, i7, i8 int32
	var i9, ja, jb, jc, ag, d, e, S, at, au, B, C, r, s, T, t int32
	var D, u, E, F, v, w, G, H, ch, jd, je, ci, jf, jg, cj, jh int32
	var ji, ck, jj, jk, jl, jm, jn, jo, jp, jq, jr, js, jt, ju, jv, jw int32
	var jx, dy, av, aw, ax, ay, az, aA, aB, jy, jz, a0, cl, aC, aD, aE int32
	var aF, aG, jA, jB, jC, jD, jE, jF, jG, jH, jI, jJ, jK, jL int32
	l = 0
	jM = m.G0
	b = jM - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	dz = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < dz {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = dz + 1
bh:
	jN = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[148])))
	jO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(jO)+72))
	if dB == 0 {
		goto bi
	}
	jP = m.T0[dB].(func(*base.Module, int32, int32) int32)(m, l0, dA)
	a = m.M
	U = jP
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = U
	dC = 0
	if U != 0 {
		goto bk
	}
	at = dC
	au = 114
d:
	B = 0
	C = l0
	r = B
	s = at
	T = au
	t = B
	D = B
	u = B
	E = B
	F = B
	v = B
	w = B
	G = B
	H = B
b:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ch == 0 {
		goto l
	}
	jd = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < jd {
		goto l
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = je
	if je != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
l:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ci == 0 {
		goto m
	}
	jf = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < jf {
		goto m
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = jg
	if jg != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
m:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cj == 0 {
		goto n
	}
	jh = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < jh {
		goto n
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = ji
	if ji != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
n:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ck == 0 {
		goto o
	}
	jj = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < jj {
		goto o
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = jk
	if jk != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
o:
	if w == 0 {
		goto p
	}
	jl = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < jl {
		goto p
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = jm
	if jm != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
p:
	if r == 0 {
		goto q
	}
	jn = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < jn {
		goto q
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = jo
	if jo != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	if v == 0 {
		goto r
	}
	jp = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < jp {
		goto r
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = jq
	if jq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
r:
	if u == 0 {
		goto s
	}
	jr = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < jr {
		goto s
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = js
	if js != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
s:
	if t == 0 {
		goto t
	}
	jt = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < jt {
		goto t
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ju
	if ju != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
t:
	if s == 0 {
		goto u
	}
	jv = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < jv {
		goto u
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = jw
	if jw != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
u:
	jx = m.G1
	Fn4137(m, jx+16198, T, jx+2021)
	a = m.M
	dy = 0
	if U == dy {
		a0 = C
		cl = dy
		aC = D
		aD = E
		aE = F
		aF = G
		aG = H
		goto v
	}
	av = C
	aw = dy
	ax = D
	ay = E
	az = F
	aA = G
	aB = H
g:
	jy = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < jy {
		a0 = av
		cl = aw
		aC = ax
		aD = ay
		aE = az
		aF = aA
		aG = aB
		goto v
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = jz
	if jz != 0 {
		a0 = av
		cl = aw
		aC = ax
		aD = ay
		aE = az
		aF = aA
		aG = aB
		goto v
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	a0 = av
	cl = aw
	aC = ax
	aD = ay
	aE = az
	aF = aA
	aG = aB
v:
	if aC == 0 {
		goto w
	}
	jA = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < jA {
		goto w
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = jB
	if jB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
w:
	if aE == 0 {
		goto x
	}
	jC = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < jC {
		goto x
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = jD
	if jD != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
x:
	if aD == 0 {
		goto y
	}
	jE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < jE {
		goto y
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = jF
	if jF != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
y:
	if aF == 0 {
		goto z
	}
	jG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < jG {
		goto z
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = jH
	if jH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
z:
	if aG == 0 {
		goto A
	}
	jI = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < jI {
		goto A
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = jJ
	if jJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
A:
	jK = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < jK {
		goto O
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = jL
	if jL != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
O:
	m.G0 = b + 96
	return cl
bi:
	jQ = m.Env.PyObject_GetAttr(m, l0, dA)
	a = m.M
	U = jQ
	goto bj
bk:
	I = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = I
	aH = 118
	if I == 0 {
		at = dC
		au = aH
		goto d
	}
	dD = 0
	dE = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[149])))
	jS = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[97])))
	jT = m.Env.PyDict_SetItem(m, I, jR, jS)
	a = m.M
	if jT < dD {
		at = dD
		au = aH
		goto d
	}
	dF = 0
	dG = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[150])))
	jV = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[37])))
	jW = m.Env.PyDict_SetItem(m, I, jU, jV)
	a = m.M
	if jW < dF {
		at = dF
		au = aH
		goto d
	}
	dH = 0
	dI = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[151])))
	jY = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[37])))
	jZ = m.Env.PyDict_SetItem(m, I, jX, jY)
	a = m.M
	if jZ < dH {
		at = dH
		au = aH
		goto d
	}
	dJ = 0
	dK = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[115])))
	j1 = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[126])))
	j2 = m.Env.PyDict_SetItem(m, I, j0, j1)
	a = m.M
	if j2 < dJ {
		at = dJ
		au = aH
		goto d
	}
	cm = 0
	a1 = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[152])))
	j4 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[98])))
	j5 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[1])))
	j6 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[153])))
	f = Fn4132(m, a1+790312, cm, j3, j4, j5, j6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	if f == cm {
		at = cm
		au = aH
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = I
	dL = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dL {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = dL + 1
	cn = *(*int32)(unsafe.Add(a, uint32(b)+92))
	dM = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < dM {
		goto B
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = dN
	if dN != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
B:
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dO
	j7 = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[154])))
	j8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(j8)+72))
	if dQ == dO {
		goto bl
	}
	j9 = m.T0[dQ].(func(*base.Module, int32, int32) int32)(m, l0, dP)
	a = m.M
	n = j9
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	bB = 0
	a2 = 123
	if n == bB {
		d = bB
		e = a2
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(n)+4))
	kb = m.G26
	if co != kb {
		goto bn
	}
	dR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dR {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = dR + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
bp:
	dS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dS {
		goto P
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dT
	if dT != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
P:
	kn = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[155])))
	x = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bD = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if bD != 0 {
		goto bq
	}
	dU = *(*int32)(unsafe.Add(a, uint32(J)))
	if dU < 1073741824 {
		dW = dU
		cp = J
		goto Q
	}
	a3 = J
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a3
	kB = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aI = a3
	bG = kB
br:
	d5 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < d5 {
		goto R
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = d6
	if d6 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
R:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d7
	kC = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[154])))
	kD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(kD)+76))
	if d9 == d7 {
		goto bs
	}
	kE = m.T0[d9].(func(*base.Module, int32, int32, int32) int32)(m, f, d8, aI)
	a = m.M
	ea = kE
bt:
	eb = 0
	if ea < eb {
		d = eb
		e = a2
		goto a
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ec {
		goto S
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ed
	if ed != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
S:
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ee
	kG = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[148])))
	kH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(kH)+76))
	if eg == ee {
		goto bu
	}
	kI = m.T0[eg].(func(*base.Module, int32, int32, int32) int32)(m, l0, ef, f)
	a = m.M
	eh = kI
bv:
	cs = 0
	if cs <= eh {
		goto bw
	}
	d = cs
	e = 125
a:
	S = 0
	C = l0
	r = S
	s = d
	T = e
	t = S
	D = f
	u = S
	E = S
	F = S
	v = S
	w = S
	G = S
	H = S
	goto b
bl:
	ka = m.Env.PyObject_GetAttr(m, l0, dP)
	a = m.M
	n = ka
	goto bm
bn:
	kc = m.G24
	if co != kc {
		goto bx
	}
	kd = m.G24
	ke = *(*int32)(unsafe.Add(a, uint32(kd)+44))
	kf = m.T0[ke].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	bC = kf
T:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bC
	if bC == 0 {
		d = bB
		e = a2
		goto a
	}
	goto bp
bx:
	kg = m.G25
	if co == kg {
		kh = m.G25
		ki = *(*int32)(unsafe.Add(a, uint32(kh)+44))
		kj = m.T0[ki].(func(*base.Module, int32) int32)(m, n)
		a = m.M
		bC = kj
		goto T
	}
	kk = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[6])))
	km = m.Env.PyObject_Format(m, n, kl)
	a = m.M
	bC = km
	goto T
by:
	if bD <= bE^2147483647 {
		goto bz
	}
	ko = m.G1
	kp = m.G34
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	m.Env.PyErr_SetString(m, kq, ko+13639)
	a = m.M
U:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d4
	d = d4
	e = a2
	goto a
Q:
	*(*int32)(unsafe.Add(a, uint32(cp))) = dW + 1
	a3 = cp
	goto C
bq:
	bE = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if bE != 0 {
		goto by
	}
	dV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741824 <= dV {
		a3 = x
		goto C
	}
	dW = dV
	cp = x
	goto Q
bz:
	if x == J {
		goto c
	}
	kr = *(*int32)(unsafe.Add(a, uint32(x)))
	if kr != 1 {
		goto c
	}
	ks = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if ks != -1 {
		goto c
	}
	kt = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ku = m.G26
	if kt != ku {
		goto c
	}
	cq = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if cq&3 != 0 {
		goto c
	}
	kv = *(*int32)(unsafe.Add(a, uint32(J)+4))
	kw = m.G26
	if kv != kw {
		goto c
	}
	dX = *(*int32)(unsafe.Add(a, uint32(J)+16))
	dY = 2
	dZ = 7
	if uint32(int32(uint32(cq)>>(uint(dY)%32))&dZ) < uint32(int32(uint32(dX)>>(uint(dY)%32))&dZ) {
		goto c
	}
	if cq&64 == 0 {
		goto bA
	}
	if dX&64 == 0 {
		goto c
	}
bA:
	kx = m.Env.PyUnicode_Resize(m, b+92, bE+bD)
	a = m.M
	if kx != 0 {
		goto U
	}
	ky = *(*int32)(unsafe.Add(a, uint32(b)+92))
	d0 = 0
	kz = m.Env.PyUnicode_CopyCharacters(m, ky, bD, J, d0, bE)
	a = m.M
	if kz < d0 {
		goto U
	}
	cr = *(*int32)(unsafe.Add(a, uint32(b)+92))
	d1 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < d1 {
		a3 = cr
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = d1 + 1
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bF = d2
	d3 = d2
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bF
	if bF == 0 {
		d = bB
		e = a2
		goto a
	}
	aI = bF
	bG = d3
	goto br
c:
	kA = m.Env.PyUnicode_Concat(m, x, J)
	a = m.M
	bF = kA
	d3 = x
	goto bB
bs:
	kF = m.Env.PyObject_SetAttr(m, f, d8, aI)
	a = m.M
	ea = kF
	goto bt
bu:
	kJ = m.Env.PyObject_SetAttr(m, l0, ef, f)
	a = m.M
	eh = kJ
	goto bv
bw:
	kK = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[156])))
	kL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(kL)+72))
	if ej == 0 {
		goto bC
	}
	kM = m.T0[ej].(func(*base.Module, int32, int32) int32)(m, l1, ei)
	a = m.M
	V = kM
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = V
	ek = 126
	if V == 0 {
		d = cs
		e = ek
		goto a
	}
	kO = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[100])))
	kP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	em = *(*int32)(unsafe.Add(a, uint32(kP)+76))
	if em == 0 {
		goto bE
	}
	kQ = m.T0[em].(func(*base.Module, int32, int32, int32) int32)(m, l0, el, V)
	a = m.M
	en = kQ
bF:
	eo = 0
	if en < eo {
		d = eo
		e = ek
		goto a
	}
	ep = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ep {
		goto V
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eq
	if eq != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
V:
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ct
	er = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[1])))
	cu = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[127])))
	kT = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	a4 = m.Env.X_PyDict_GetItem_KnownHash(m, kS, cu, kT)
	a = m.M
	if a4 == ct {
		goto bG
	}
	es = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < es {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = es + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a4
	W = a4
bI:
	kX = *(*int32)(unsafe.Add(a, uint32(W)+4))
	kY = m.G27
	if kX == kY {
		goto bJ
	}
	a5 = W
	ez = b | 4
	eA = -2147483647
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	kZ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b))) = kZ
	k0 = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = X
	if X == 0 {
		goto D
	}
	eB = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eB {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = eB + 1
bL:
	eC = m.Env.PyObject_Vectorcall(m, a5, ez, eA, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eC
	bI = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bI == 0 {
		goto E
	}
	eD = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < eD {
		goto E
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = eE
	if eE != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	eF = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eF {
		goto W
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eG
	if eG != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	eH = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eH {
		goto X
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = eI
	if eI != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
X:
	eJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eJ
	if eC == eJ {
		goto D
	}
	cx = *(*int32)(unsafe.Add(a, uint32(b)+88))
	eK = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < eK {
		goto Y
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = eL
	if eL != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	k1 = m.G22
	if l4 == k1 {
		goto Z
	}
	k2 = m.G21
	if l4 == k2 {
		goto Z
	}
	k3 = m.G5
	if l4 != k3 {
		goto bM
	}
Z:
	k4 = m.G22
	eO = base.B2i32(l4 == k4)
bN:
	if eO != 0 {
		goto aa
	}
	k5 = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[158])))
	k6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(k6)+72))
	if eQ == 0 {
		goto bO
	}
	k7 = m.T0[eQ].(func(*base.Module, int32, int32) int32)(m, l1, eP)
	a = m.M
	y = k7
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	eR = 130
	if y != 0 {
		goto bQ
	}
	d = 0
	e = eR
	goto a
bC:
	kN = m.Env.PyObject_GetAttr(m, l1, ei)
	a = m.M
	V = kN
	goto bD
bE:
	kR = m.Env.PyObject_SetAttr(m, l0, el, V)
	a = m.M
	en = kR
	goto bF
D:
	d = 0
	e = 128
	goto a
bG:
	et = m.Env.PyErr_Occurred(m)
	a = m.M
	if et == 0 {
		goto ab
	}
	kU = m.G13
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	kW = m.Env.PyErr_GivenExceptionMatches(m, et, kV)
	a = m.M
	if kW != 0 {
		goto bR
	}
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eu
	d = eu
	e = 128
	goto a
ab:
	cv = Fn4139(m, cu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cv
	if cv == 0 {
		goto D
	}
	W = cv
	goto bI
bR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ab
bJ:
	cw = *(*int32)(unsafe.Add(a, uint32(W)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cw
	bH = *(*int32)(unsafe.Add(a, uint32(W)+8))
	ev = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < ev {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = ev + 1
bS:
	ew = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < ew {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = ew + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bH
	ex = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ex {
		goto ac
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ey
	if ey != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ac:
	a5 = bH
	ez = b
	eA = 2
	goto bK
bM:
	eM = 0
	eN = m.Env.PyObject_IsTrue(m, l4)
	a = m.M
	if eM <= eN {
		eO = eN
		goto bN
	}
	d = eM
	e = 130
	goto a
aa:
	z = 0
	lh = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[159])))
	lj = m.Env.PyObject_HasAttrWithError(m, l0, li)
	a = m.M
	switch lj + 1 {
	case 0:
		C = l0
		r = z
		s = z
		T = 134
		t = z
		D = f
		u = z
		E = z
		F = z
		v = z
		w = z
		G = z
		H = z
		goto b
	case 1:
		goto ad
	default:
	}
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a8
	lk = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[31])))
	Y = Fn4128(m, ll)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Y
	cD = 135
	if Y == a8 {
		d = a8
		e = cD
		goto a
	}
	lm = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[160])))
	ln = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(ln)+72))
	if ff == 0 {
		goto bU
	}
	lo = m.T0[ff].(func(*base.Module, int32, int32) int32)(m, Y, fe)
	a = m.M
	cE = lo
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cE
	if cE == 0 {
		d = a8
		e = cD
		goto a
	}
	fg = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fg {
		goto ae
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fh
	if fh != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ae:
	lq = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[62])))
	aJ = Fn4128(m, lr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aJ
	if aJ != 0 {
		goto bW
	}
	d = a8
	e = 137
	goto a
bO:
	k8 = m.Env.PyObject_GetAttr(m, l1, eP)
	a = m.M
	y = k8
	goto bP
bQ:
	k9 = m.G22
	if y == k9 {
		goto af
	}
	la = m.G21
	if y == la {
		goto af
	}
	lb = m.G5
	if y != lb {
		goto bX
	}
af:
	lc = m.G22
	eU = base.B2i32(y == lc)
bY:
	eV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eV {
		goto ag
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eW
	if eW != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ag:
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cy
	if eU == cy {
		goto aa
	}
	eX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eX
	ld = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[81])))
	K = Fn4128(m, le)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = K
	eY = 131
	if K == eX {
		d = cy
		e = eY
		goto a
	}
	lf = *(*int32)(unsafe.Add(a, uint32(K)+4))
	lg = m.G27
	if lf == lg {
		goto bZ
	}
	e3 = b + 4
	cA = 0
	a6 = K
	e4 = -2147483647
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = cA
	a7 = Fn4136(m, a6, e3, e4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a7
	Fn4119(m, cA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	e5 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < e5 {
		goto ah
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = e6
	if e6 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
ah:
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cB
	if a7 == cB {
		d = cB
		e = eY
		goto a
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < e7 {
		goto ai
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = e8
	if e8 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
ai:
	e9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e9
	fa = m.G21
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < fb {
		fd = fa
		goto b1
	}
	fc = m.G21
	*(*int32)(unsafe.Add(a, uint32(fc))) = fb + 1
	fd = fc
b1:
	cC = 0
	av = l0
	aw = fd
	ax = f
	ay = cC
	az = e9
	aA = cC
	aB = cC
	goto g
bX:
	eS = 0
	eT = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if eT < eS {
		d = eS
		e = eR
		goto a
	}
	eU = eT
	goto bY
bZ:
	bJ = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(K)+12))
	eZ = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < eZ {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = eZ + 1
b2:
	e0 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < e0 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = e0 + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bJ
	e1 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < e1 {
		goto aj
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = e2
	if e2 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aj:
	e3 = b
	cA = cz
	a6 = bJ
	e4 = 2
	goto b0
ad:
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cK
	lx = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[78])))
	L = Fn4128(m, ly)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	fu = 140
	if L == cK {
		d = cK
		e = fu
		goto a
	}
	lz = *(*int32)(unsafe.Add(a, uint32(L)+4))
	lA = m.G27
	if lz == lA {
		goto b4
	}
	fz = -2147483647
	fA = b + 4
	bb = L
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	lB = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b))) = lB
	o = Fn4136(m, bb, fA, fz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	lC = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn4119(m, lC)
	a = m.M
	fB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fC {
		goto ak
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fD
	if fD != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
ak:
	fE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fE
	if o == fE {
		d = fB
		e = fu
		goto a
	}
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bN
	lD = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[74])))
	bc = Fn4128(m, lE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bc
	if bc == bN {
		jc = bN
		goto b6
	}
	lF = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	lG = m.G27
	if lF == lG {
		goto b7
	}
	bd = 0
	bO = b | 4
	bP = -2147483647
F:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = bd
	lH = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Z
	if Z == 0 {
		goto b8
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fJ {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = fJ + 1
b9:
	lI = *(*int32)(unsafe.Add(a, uint32(b)+92))
	g = m.Env.PyObject_Vectorcall(m, lI, bO, bP, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	Fn4119(m, bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	fK = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fK {
		goto al
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fL
	if fL != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	cP = *(*int32)(unsafe.Add(a, uint32(b)+92))
	fM = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < fM {
		goto am
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = fN
	if fN != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
am:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ah
	if g != 0 {
		goto ca
	}
b8:
	jc = 0
b6:
	ag = 0
	C = l0
	r = ag
	s = jc
	T = 141
	t = ag
	D = f
	u = ag
	E = ag
	F = o
	v = ag
	w = ag
	G = ag
	H = ag
	goto b
bU:
	lp = m.Env.PyObject_GetAttr(m, Y, fe)
	a = m.M
	cE = lp
	goto bV
bW:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ls = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	lt = m.G27
	if ls == lt {
		goto cb
	}
	bK = b + 4
	a9 = 0
	bL = -2147483646
G:
	*(*int32)(unsafe.Add(a, uint32(b))) = a9
	lu = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = lv
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aJ
	lw = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ba = Fn4136(m, lw, bK, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ba
	Fn4119(m, a9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	fm = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fm {
		goto an
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fn
	if fn != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
an:
	fo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fo
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	fp = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < fp {
		goto ao
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = fq
	if fq != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
ao:
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fr
	if ba == fr {
		d = fo
		e = cD
		goto a
	}
	fs = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fs {
		goto ap
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = ft
	if ft != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	goto ad
cb:
	aK = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aK
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+8))
	fi = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fi {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = fi + 1
cc:
	fj = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < fj {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = fj + 1
cd:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cG
	cI = 3
	fk = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < fk {
		bK = b
		a9 = aK
		bL = cI
		goto G
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = fl
	if fl != 0 {
		bK = b
		a9 = aK
		bL = cI
		goto G
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
	bK = b
	a9 = aK
	bL = cI
	goto G
b4:
	cL = *(*int32)(unsafe.Add(a, uint32(L)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cL
	bM = *(*int32)(unsafe.Add(a, uint32(L)+8))
	fv = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < fv {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = fv + 1
ce:
	fw = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < fw {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = fw + 1
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bM
	fx = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fx {
		goto aq
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fy
	if fy != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aq:
	fz = 2
	fA = b
	bb = bM
	goto b5
b7:
	aL = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aL
	cM = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	fF = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fF {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = fF + 1
cg:
	fG = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < fG {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = fG + 1
ch:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cM
	cO = 2
	fH = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < fH {
		bd = aL
		bO = b
		bP = cO
		goto F
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = fI
	if fI != 0 {
		bd = aL
		bO = b
		bP = cO
		goto F
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
	bd = aL
	bO = b
	bP = cO
	goto F
ca:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cQ
	lJ = m.G1
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[90])))
	N = Fn4128(m, lK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N
	if N == cQ {
		dv = ah
		goto H
	}
	cR = 152
	lL = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[34])))
	p = Fn4128(m, lM)
	a = m.M
	if p == 0 {
		dw = ah
		dx = cR
		goto I
	}
	lN = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[87])))
	O = Fn4128(m, lO)
	a = m.M
	if O != 0 {
		goto ci
	}
	cS = 0
	bv = p
	bw = ah
	bx = 153
	by = cS
	bz = cS
	bA = cS
h:
	i4 = bv
	i5 = bw
	i6 = bx
	i7 = by
	i8 = bz
	i9 = bA
	ja = 0
cj:
	jb = 0
	C = l0
	r = i4
	s = i5
	T = i6
	t = i7
	D = f
	u = i8
	E = g
	F = o
	v = i9
	w = ja
	G = jb
	H = jb
	goto b
I:
	cg = 0
	bv = cg
	bw = dw
	bx = dx
	by = cg
	bz = cg
	bA = cg
	goto h
H:
	dw = dv
	dx = 150
	goto I
ci:
	lP = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[108])))
	lQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(lQ)+72))
	if fP == 0 {
		goto ck
	}
	lR = m.T0[fP].(func(*base.Module, int32, int32) int32)(m, l0, fO)
	a = m.M
	P = lR
cl:
	if P != 0 {
		goto cm
	}
	fQ = 0
	bv = p
	bw = ah
	bx = 157
	by = fQ
	bz = fQ
	bA = O
	goto h
ck:
	lS = m.Env.PyObject_GetAttr(m, l0, fO)
	a = m.M
	P = lS
	goto cl
cm:
	lT = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[163])))
	lU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(lU)+72))
	if fS == 0 {
		goto cn
	}
	lV = m.T0[fS].(func(*base.Module, int32, int32) int32)(m, l1, fR)
	a = m.M
	aa = lV
co:
	if aa != 0 {
		goto cp
	}
	bv = p
	bw = ah
	bx = 158
	by = 0
	bz = P
	bA = O
	goto h
cn:
	lW = m.Env.PyObject_GetAttr(m, l1, fR)
	a = m.M
	aa = lW
	goto co
cp:
	lX = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[164])))
	lY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(lY)+72))
	if fU == 0 {
		goto cq
	}
	lZ = m.T0[fU].(func(*base.Module, int32, int32) int32)(m, l1, fT)
	a = m.M
	ai = lZ
cr:
	if ai != 0 {
		goto cs
	}
	bv = p
	bw = ah
	bx = 159
	by = aa
	bz = P
	bA = O
	goto h
cq:
	l5 = m.Env.PyObject_GetAttr(m, l1, fT)
	a = m.M
	ai = l5
	goto cr
cs:
	l6 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	l7 = m.G27
	if l6 == l7 {
		goto ct
	}
	fZ = b | 4
	aM = p
	bQ = 0
	f0 = -2147483647
cu:
	l8 = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l8
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(b))) = bQ
	l9 = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[165])))
	if aj != 0 {
		goto cv
	}
	i4 = aM
	i5 = ai
	i6 = cR
	i7 = aa
	i8 = P
	i9 = O
	ja = bQ
	goto cj
ct:
	cT = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(p)+12))
	fV = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < fV {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = fV + 1
cw:
	fW = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < fW {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = fW + 1
cx:
	fX = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fX {
		goto ar
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fY
	if fY != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ar:
	fZ = b
	aM = cT
	bQ = cU
	f0 = 2
	goto cu
cv:
	f1 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < f1 {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = f1 + 1
cy:
	aN = m.Env.PyObject_Vectorcall(m, aM, fZ, f0, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aN
	Fn4119(m, bQ)
	a = m.M
	f2 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < f2 {
		goto as
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = f3
	if f3 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
as:
	f4 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < f4 {
		goto at
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = f5
	if f5 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
at:
	f6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < f6 {
		goto au
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = f7
	if f7 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
au:
	f8 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < f8 {
		goto av
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = f9
	if f9 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
av:
	ga = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ga {
		goto aw
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gb
	if gb != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aw:
	gc = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gc {
		goto ax
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gd
	if gd != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ax:
	if aN == 0 {
		i3 = cR
		goto cz
	}
	ma = *(*int32)(unsafe.Add(a, uint32(N)+4))
	mb = m.G27
	if ma == mb {
		goto cA
	}
	gi = b + 4
	gj = -2147483646
	be = N
cB:
	mc = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b))) = mc
	md = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = me
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aN
	ak = Fn4136(m, be, gi, gj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ak
	mf = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn4119(m, mf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	gk = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gk {
		goto ay
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gl
	if gl != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	gm = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gm {
		goto az
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gn
	if gn != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
az:
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cW
	if ak == cW {
		dv = cW
		goto H
	}
	mg = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[166])))
	mh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gq = *(*int32)(unsafe.Add(a, uint32(mh)+76))
	if gq == 0 {
		goto cC
	}
	mi = m.T0[gq].(func(*base.Module, int32, int32, int32) int32)(m, l0, gp, ak)
	a = m.M
	gr = mi
cD:
	gs = 0
	if gr < gs {
		dv = gs
		goto H
	}
	gt = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gt {
		goto aA
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gu
	if gu != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aA:
	al = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn4223(m, al, b+76, b+72, b+68)
	a = m.M
	gv = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gv {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = gv + 1
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	mk = m.G1
	ml = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[167])))
	ab = m.Env.PyObject_VectorcallMethod(m, ml, b, int32(-2147483646), int32(0))
	a = m.M
	Fn4119(m, g)
	a = m.M
	if ab != 0 {
		goto cF
	}
	mm = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn4119(m, mm)
	a = m.M
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	Fn4119(m, j)
	a = m.M
	Fn4119(m, j)
	a = m.M
	Fn4119(m, j)
	a = m.M
	Fn4119(m, j)
	a = m.M
	Fn4119(m, j)
	a = m.M
	Fn4119(m, j)
	a = m.M
	Fn4119(m, j)
	a = m.M
	Fn4119(m, j)
	a = m.M
	Fn4119(m, j)
	a = m.M
	Fn4119(m, j)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(al)+88))
	*(*int32)(unsafe.Add(a, uint32(al)+88)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bf
	if bf != 0 {
		goto cG
	}
	gw = 0
	bg = gw
	bS = gw
J:
	mn = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[52])))
	cX = Fn4128(m, mo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cX
	if cX != 0 {
		goto cH
	}
	du = 166
aB:
	oD = *(*int32)(unsafe.Add(a, uint32(b)+76))
	oE = *(*int32)(unsafe.Add(a, uint32(b)+72))
	oF = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn4225(m, al, oD, oE, oF)
	a = m.M
	i3 = du
cz:
	dw = 0
	dx = i3
	goto I
cA:
	cV = *(*int32)(unsafe.Add(a, uint32(N)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cV
	bR = *(*int32)(unsafe.Add(a, uint32(N)+8))
	ge = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < ge {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = ge + 1
cI:
	gf = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < gf {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = gf + 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bR
	gg = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gg {
		goto aC
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gh
	if gh != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aC:
	gi = b
	gj = 3
	be = bR
	goto cB
cC:
	mj = m.Env.PyObject_SetAttr(m, l0, gp, ak)
	a = m.M
	gr = mj
	goto cD
i:
	cf = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = as
	ow = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn4119(m, ow)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = as
	Fn4119(m, ce)
	a = m.M
	Fn4119(m, cd)
	a = m.M
	Fn4119(m, cb)
	a = m.M
	Fn4227(m, cf, b+52, b+48, b+44)
	a = m.M
	Fn4224(m, cf, b+64, b+60, b+56)
	a = m.M
	i1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < i1 {
		goto aD
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = i2
	if i2 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aD:
	ox = *(*int32)(unsafe.Add(a, uint32(b)+52))
	oy = *(*int32)(unsafe.Add(a, uint32(b)+48))
	oz = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn4225(m, cf, ox, oy, oz)
	a = m.M
	oA = *(*int32)(unsafe.Add(a, uint32(b)+64))
	oB = *(*int32)(unsafe.Add(a, uint32(b)+60))
	oC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn4162(m, cf, oA, oB, oC)
	a = m.M
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aZ
	du = cc
	goto aB
K:
	i0 = 0
	cb = ds
	cc = dt
	cd = i0
	ce = i0
	goto i
aE:
	if ik == 0 {
		goto cK
	}
	nU = m.Env.PyThreadState_Get(m)
	a = m.M
	nV = *(*int32)(unsafe.Add(a, uint32(b)+84))
	nW = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn4162(m, nU, nV, h, nW)
	a = m.M
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b5
	ds = b5
	dt = 168
	goto K
cF:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bU
	mu = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn4119(m, mu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bU
	mv = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn4119(m, mv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bU
	mw = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn4119(m, mw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l1
	gF = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < gF {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = gF + 1
cL:
	mx = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[20])))
	my = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gH = *(*int32)(unsafe.Add(a, uint32(my)+72))
	if gH == 0 {
		goto cM
	}
	mz = m.T0[gH].(func(*base.Module, int32, int32) int32)(m, l0, gG)
	a = m.M
	am = mz
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = am
	gI = 0
	if am == gI {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	mB = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bh
	if bh == 0 {
		goto aF
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gJ {
		gK = bh
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = gJ + 1
	mC = *(*int32)(unsafe.Add(a, uint32(b)+92))
	gK = mC
cO:
	mD = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[169])))
	Q = m.Env.PyObject_VectorcallMethod(m, mE, b, int32(-2147483647), gK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	Fn4119(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	gL = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gL {
		goto aG
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gM
	if gM != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	gN = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < gN {
		goto aH
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = gO
	if gO != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	if Q != 0 {
		goto cP
	}
aF:
	aQ = 0
	C = l0
	r = aQ
	s = gI
	T = 172
	t = aQ
	D = f
	u = aQ
	E = g
	F = o
	v = aQ
	w = aQ
	G = ab
	H = aQ
	goto b
cG:
	aO = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aO
	gx = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gx {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = gx + 1
cQ:
	aP = *(*int32)(unsafe.Add(a, uint32(bf)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aP
	if aP == 0 {
		bg = aO
		bS = 0
		goto J
	}
	gy = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gy {
		bg = aO
		bS = aP
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = gy + 1
	bg = aO
	bS = aP
	goto J
cH:
	mp = Fn4161(m, bg, cX)
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(b)+92))
	gz = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < gz {
		goto aI
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = gA
	if gA != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
aI:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bT
	Fn4162(m, al, bg, bf, bS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bT
	if mp == 0 {
		du = 165
		goto aB
	}
	gB = m.G1
	Fn4137(m, gB+16198, 165, gB+2021)
	a = m.M
	Fn4224(m, al, b+84, b+80, b+88)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+80))
	gC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gC {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = gC + 1
cR:
	mq = m.G22
	if l2 == mq {
		goto aJ
	}
	mr = m.G21
	if l2 == mr {
		goto aJ
	}
	ms = m.G5
	if l2 != ms {
		goto cS
	}
aJ:
	mt = m.G22
	ik = base.B2i32(l2 == mt)
	goto aE
cS:
	gD = 0
	gE = m.Env.PyObject_IsTrue(m, l2)
	a = m.M
	if gD <= gE {
		ik = gE
		goto aE
	}
	ds = gD
	dt = 167
	goto K
cM:
	mA = m.Env.PyObject_GetAttr(m, l0, gG)
	a = m.M
	am = mA
	goto cN
cP:
	an = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn4223(m, an, b+68, b+72, b+76)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	gP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gP {
		gQ = g
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = gP + 1
	mF = *(*int32)(unsafe.Add(a, uint32(b)+92))
	gQ = mF
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(b))) = gQ
	mG = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[170])))
	c0 = 0
	ac = m.Env.PyObject_VectorcallMethod(m, mH, b, int32(-2147483646), c0)
	a = m.M
	mI = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn4119(m, mI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c0
	if ac == c0 {
		goto cU
	}
	gR = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gR {
		goto aK
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gS
	if gS != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aK:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aR
	mJ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn4119(m, mJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aR
	mK = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn4119(m, mK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aR
	mL = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn4119(m, mL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aR
	mM = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[41])))
	R = Fn4128(m, mN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R
	if R != 0 {
		goto cV
	}
	ij = aR
cW:
	bt = 0
	C = l0
	r = bt
	s = ij
	T = 182
	t = bt
	D = f
	u = bt
	E = g
	F = o
	v = bt
	w = bt
	G = ac
	H = Q
	goto b
j:
	nR = *(*int32)(unsafe.Add(a, uint32(b)+68))
	nS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	nT = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn4225(m, an, nR, nS, nT)
	a = m.M
	aX = 0
	C = l0
	r = aX
	s = aX
	T = b4
	t = aX
	D = f
	u = aX
	E = g
	F = o
	v = aX
	w = aX
	G = ab
	H = Q
	goto b
cV:
	m1 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	m2 = m.G27
	if m1 == m2 {
		goto cX
	}
	hk = -2147483646
	hl = b + 4
	bl = R
cY:
	m3 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b))) = m3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	m4 = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = m5
	c = Fn4136(m, bl, hl, hk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	m6 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn4119(m, m6)
	a = m.M
	hm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = hm
	hn = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < hn {
		goto aL
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = ho
	if ho != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aL:
	hp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hp
	if c == hp {
		ij = hm
		goto cW
	}
	hq = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hq {
		goto aM
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = hr
	if hr != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aM:
	hs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hs
	m7 = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[104])))
	m8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hu = *(*int32)(unsafe.Add(a, uint32(m8)+76))
	if hu == hs {
		goto cZ
	}
	m9 = m.T0[hu].(func(*base.Module, int32, int32, int32) int32)(m, c, ht, ac)
	a = m.M
	hv = m9
c0:
	hw = 0
	if hw <= hv {
		goto c1
	}
	bq = hw
	br = 184
	bs = 0
k:
	b3 = 0
	C = c
	r = b3
	s = bq
	T = br
	t = bs
	D = f
	u = b3
	E = g
	F = o
	v = b3
	w = b3
	G = ac
	H = Q
	goto b
cU:
	i = 0
	Fn4119(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i
	Fn4119(m, i)
	a = m.M
	Fn4119(m, i)
	a = m.M
	Fn4119(m, i)
	a = m.M
	Fn4119(m, i)
	a = m.M
	Fn4119(m, i)
	a = m.M
	Fn4119(m, i)
	a = m.M
	Fn4119(m, i)
	a = m.M
	Fn4119(m, i)
	a = m.M
	Fn4119(m, i)
	a = m.M
	Fn4119(m, i)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(an)+88))
	*(*int32)(unsafe.Add(a, uint32(an)+88)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bV
	if bV != 0 {
		goto c2
	}
	gT = 0
	bi = gT
	bW = gT
L:
	mO = m.G1
	mP = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[75])))
	aU = Fn4128(m, mP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aU
	if aU != 0 {
		goto c3
	}
	b4 = 176
	goto j
c2:
	aS = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aS
	gU = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < gU {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = gU + 1
c4:
	aT = *(*int32)(unsafe.Add(a, uint32(bV)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aT
	if aT == 0 {
		bi = aS
		bW = 0
		goto L
	}
	gV = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < gV {
		bi = aS
		bW = aT
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = gV + 1
	bi = aS
	bW = aT
	goto L
c3:
	mQ = Fn4161(m, bi, aU)
	a = m.M
	gW = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gW {
		goto aN
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = gX
	if gX != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aN:
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bX
	mR = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn4162(m, an, bi, mR, bW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bX
	if mQ == 0 {
		b4 = 175
		goto j
	}
	c1 = m.G1
	Fn4137(m, c1+16198, 175, c1+2021)
	a = m.M
	Fn4224(m, an, b+84, b+92, b+88)
	a = m.M
	gY = 177
	mS = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[81])))
	ad = Fn4128(m, mS)
	a = m.M
	if ad == 0 {
		b4 = gY
		goto j
	}
	mT = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	mU = m.G27
	if mT == mU {
		goto c5
	}
	g3 = b + 4
	bj = ad
	c4 = 0
	g4 = -2147483647
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = c4
	bk = Fn4136(m, bj, g3, g4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bk
	Fn4119(m, c4)
	a = m.M
	g5 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < g5 {
		goto aO
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = g6
	if g6 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aO:
	if bk == 0 {
		b4 = gY
		goto j
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < g7 {
		goto aP
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = g8
	if g8 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	mV = m.G21
	g9 = *(*int32)(unsafe.Add(a, uint32(mV)))
	if 1073741823 < g9 {
		goto c7
	}
	mW = m.G21
	*(*int32)(unsafe.Add(a, uint32(mW))) = g9 + 1
c7:
	Fn4119(m, 0)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ha = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < ha {
		goto aQ
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = hb
	if hb != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	hc = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < hc {
		goto aR
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = hd
	if hd != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	he = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < he {
		goto aS
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = hf
	if hf != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	mX = *(*int32)(unsafe.Add(a, uint32(b)+68))
	mY = *(*int32)(unsafe.Add(a, uint32(b)+72))
	mZ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn4225(m, an, mX, mY, mZ)
	a = m.M
	m0 = m.G21
	av = l0
	aw = m0
	ax = f
	ay = g
	az = o
	aA = ab
	aB = Q
	goto g
c5:
	c2 = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	gZ = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < gZ {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = gZ + 1
c8:
	g0 = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < g0 {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = g0 + 1
c9:
	g1 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < g1 {
		goto aT
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = g2
	if g2 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aT:
	g3 = b
	bj = c2
	c4 = c3
	g4 = 2
	goto c6
cX:
	c8 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c8
	bY = *(*int32)(unsafe.Add(a, uint32(R)+8))
	hg = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < hg {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = hg + 1
da:
	hh = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < hh {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = hh + 1
db:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bY
	hi = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hi {
		goto aU
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hj
	if hj != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aU:
	hk = 3
	hl = b
	bl = bY
	goto cY
cZ:
	na = m.Env.PyObject_SetAttr(m, c, ht, ac)
	a = m.M
	hv = na
	goto c0
c1:
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bZ
	nb = m.G1
	nc = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[59])))
	hx = Fn4128(m, nc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = hx
	c9 = 185
	if hx == bZ {
		ii = c9
		goto aV
	}
	nd = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[172])))
	ne = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hz = *(*int32)(unsafe.Add(a, uint32(ne)+72))
	if hz == 0 {
		goto dc
	}
	nf = m.T0[hz].(func(*base.Module, int32, int32) int32)(m, c, hy)
	a = m.M
	ao = nf
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ao
	if ao == 0 {
		goto aW
	}
	nh = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[154])))
	ni = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hB = *(*int32)(unsafe.Add(a, uint32(ni)+72))
	if hB == 0 {
		goto de
	}
	nj = m.T0[hB].(func(*base.Module, int32, int32) int32)(m, c, hA)
	a = m.M
	ap = nj
df:
	if ap == 0 {
		goto aW
	}
	nl = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[173])))
	nm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	hD = *(*int32)(unsafe.Add(a, uint32(nm)+72))
	if hD == 0 {
		goto dg
	}
	nn = m.T0[hD].(func(*base.Module, int32, int32) int32)(m, l1, hC)
	a = m.M
	aV = nn
dh:
	if aV != 0 {
		goto di
	}
	bq = ap
	br = 186
	bs = bZ
	goto k
aV:
	bq = 0
	br = ii
	bs = bZ
	goto k
dc:
	ng = m.Env.PyObject_GetAttr(m, c, hy)
	a = m.M
	ao = ng
	goto dd
aW:
	ii = 186
	goto aV
de:
	nk = m.Env.PyObject_GetAttr(m, c, hA)
	a = m.M
	ap = nk
	goto df
dg:
	no = m.Env.PyObject_GetAttr(m, l1, hC)
	a = m.M
	aV = no
	goto dh
di:
	da = *(*int32)(unsafe.Add(a, uint32(b)+92))
	np = *(*int32)(unsafe.Add(a, uint32(da)+4))
	nq = m.G27
	if np == nq {
		goto dj
	}
	b0 = b | 4
	bm = 0
	b1 = -2147483641
M:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(b))) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Q
	nr = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ns
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao
	nt = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aq = Fn4136(m, nt, b0, b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aq
	Fn4119(m, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	hI = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < hI {
		goto aX
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = hJ
	if hJ != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	hK = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hK {
		goto aY
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hL
	if hL != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aY:
	hM = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < hM {
		goto aZ
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = hN
	if hN != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aZ:
	de = *(*int32)(unsafe.Add(a, uint32(b)+92))
	hO = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < hO {
		goto a0
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = hP
	if hP != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
a0:
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = df
	if aq == df {
		bo = df
		bp = c9
		goto e
	}
	nu = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[112])))
	nv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hR = *(*int32)(unsafe.Add(a, uint32(nv)+76))
	if hR == 0 {
		goto dk
	}
	nw = m.T0[hR].(func(*base.Module, int32, int32, int32) int32)(m, c, hQ, aq)
	a = m.M
	hS = nw
dl:
	hT = 0
	if hS < hT {
		bo = hT
		bp = c9
		goto e
	}
	hU = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hU {
		goto a1
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hV
	if hV != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
a1:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b2
	dg = 188
	ny = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[44])))
	ae = Fn4128(m, nz)
	a = m.M
	if ae == b2 {
		bo = b2
		bp = dg
		goto e
	}
	nA = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	nB = m.G27
	if nA == nB {
		goto dm
	}
	bn = ae
	h0 = b + 4
	h1 = -2147483646
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac
	nC = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b))) = nC
	ar = Fn4136(m, bn, h0, h1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ar
	nD = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn4119(m, nD)
	a = m.M
	h2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h2
	h3 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < h3 {
		goto a2
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = h4
	if h4 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
a2:
	if ar == 0 {
		bo = h2
		bp = dg
		goto e
	}
	nE = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[110])))
	nF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h6 = *(*int32)(unsafe.Add(a, uint32(nF)+76))
	if h6 == 0 {
		goto do
	}
	nG = m.T0[h6].(func(*base.Module, int32, int32, int32) int32)(m, c, h5, ar)
	a = m.M
	h7 = nG
dp:
	h8 = 0
	if h7 < h8 {
		bo = h8
		bp = dg
		goto e
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < h9 {
		goto a3
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ia
	if ia != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
a3:
	ib = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ib
	nI = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[102])))
	nJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	id = *(*int32)(unsafe.Add(a, uint32(nJ)+76))
	if id == ib {
		goto dq
	}
	nK = m.G22
	nL = m.T0[id].(func(*base.Module, int32, int32, int32) int32)(m, c, ic, nK)
	a = m.M
	ie = nL
dr:
	ig = 0
	if ig <= ie {
		goto ds
	}
	bq = ig
	br = 189
	bs = 0
	goto k
dj:
	aW = *(*int32)(unsafe.Add(a, uint32(da)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aW
	db = *(*int32)(unsafe.Add(a, uint32(da)+8))
	hE = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < hE {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = hE + 1
dt:
	hF = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < hF {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = hF + 1
du:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = db
	dd = 8
	hG = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < hG {
		b0 = b
		bm = aW
		b1 = dd
		goto M
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = hH
	if hH != 0 {
		b0 = b
		bm = aW
		b1 = dd
		goto M
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
	b0 = b
	bm = aW
	b1 = dd
	goto M
e:
	bq = bo
	br = bp
	bs = 0
	goto k
dk:
	nx = m.Env.PyObject_SetAttr(m, c, hQ, aq)
	a = m.M
	hS = nx
	goto dl
dm:
	dh = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	hW = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < hW {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = hW + 1
dv:
	hX = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < hX {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(di))) = hX + 1
dw:
	hY = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hY {
		goto a4
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hZ
	if hZ != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
a4:
	bn = di
	h0 = b
	h1 = 3
	goto dn
do:
	nH = m.Env.PyObject_SetAttr(m, c, h5, ar)
	a = m.M
	h7 = nH
	goto dp
dq:
	nM = m.G22
	nN = m.Env.PyObject_SetAttr(m, c, ic, nM)
	a = m.M
	ie = nN
	goto dr
ds:
	nO = m.G22
	ih = *(*int32)(unsafe.Add(a, uint32(nO)))
	if 1073741823 < ih {
		goto dx
	}
	nP = m.G22
	*(*int32)(unsafe.Add(a, uint32(nP))) = ih + 1
dx:
	Fn4119(m, 0)
	a = m.M
	nQ = m.G22
	av = c
	aw = nQ
	ax = f
	ay = g
	az = o
	aA = ac
	aB = Q
	goto g
cK:
	il = 0
	b6 = 169
	nX = m.G1
	nY = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[81])))
	q = Fn4128(m, nY)
	a = m.M
	if q != 0 {
		goto dy
	}
	dr = 0
a5:
	cb = dr
	cc = b6
	cd = 0
	ce = il
	goto i
dy:
	nZ = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[175])))
	n0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	in = *(*int32)(unsafe.Add(a, uint32(n0)+72))
	if in == 0 {
		goto dz
	}
	n1 = m.T0[in].(func(*base.Module, int32, int32) int32)(m, h, im)
	a = m.M
	aY = n1
dA:
	if aY == 0 {
		dr = q
		goto a5
	}
	io = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < io {
		goto a6
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = ip
	if ip != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
a6:
	n3 = m.G5
	if aY == n3 {
		goto dB
	}
	n4 = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[175])))
	n5 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ir = *(*int32)(unsafe.Add(a, uint32(n5)+72))
	if ir == 0 {
		goto dC
	}
	n6 = m.T0[ir].(func(*base.Module, int32, int32) int32)(m, h, iq)
	a = m.M
	k = n6
dD:
	if k == 0 {
		dr = q
		goto a5
	}
	dj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	n8 = m.G26
	if dj != n8 {
		goto dE
	}
	is = *(*int32)(unsafe.Add(a, uint32(k)))
	if is <= 1073741823 {
		goto dF
	}
	A = k
N:
	ol = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iv
	*(*int32)(unsafe.Add(a, uint32(b))) = iv
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	om = *(*int32)(unsafe.Add(a, uint32(A)+8))
	iw = 2
	ix = *(*int32)(unsafe.Add(a, uint32(A)+16))
	b9 = Fn4226(m, b, om+iw, ix<<25>>31+int32(uint32(ix)>>(uint(iw)%32))&7)
	a = m.M
	if b9 != 0 {
		goto dG
	}
	cb = q
	cc = b6
	cd = 0
	ce = A
	goto i
dz:
	n2 = m.Env.PyObject_GetAttr(m, h, im)
	a = m.M
	aY = n2
	goto dA
f:
	on = *(*int32)(unsafe.Add(a, uint32(q)+4))
	oo = m.G27
	if on == oo {
		goto dH
	}
	bu = q
	dn = 0
	iH = b + 36
	iI = -2147483646
dI:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dn
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = af
	op = Fn4136(m, bu, iH, iI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = op
	Fn4119(m, dn)
	a = m.M
	iJ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < iJ {
		goto a7
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = iK
	if iK != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
a7:
	iL = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < iL {
		goto a8
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = iM
	if iM != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
a8:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ca != 0 {
		goto dJ
	}
	ds = 0
	dt = b6
	goto K
dB:
	iA = m.G5
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	if 1073741823 < iB {
		af = iA
		goto f
	}
	iC = m.G5
	*(*int32)(unsafe.Add(a, uint32(iC))) = iB + 1
	af = iC
	goto f
dC:
	n7 = m.Env.PyObject_GetAttr(m, h, iq)
	a = m.M
	k = n7
	goto dD
a9:
	if 1073741823 < dk {
		A = b8
		goto N
	}
	iu = dk + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = iu
	if iu != 0 {
		A = b8
		goto N
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	A = b8
	goto N
dE:
	n9 = m.G24
	if dj != n9 {
		goto dK
	}
	oa = m.G24
	ob = *(*int32)(unsafe.Add(a, uint32(oa)+44))
	oc = m.T0[ob].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	b7 = oc
ba:
	if b7 == 0 {
		cb = q
		cc = b6
		cd = k
		ce = il
		goto i
	}
	ok = *(*int32)(unsafe.Add(a, uint32(k)))
	b8 = b7
	dk = ok
	goto a9
dF:
	it = is + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = it
	b8 = k
	dk = it
	goto a9
dK:
	od = m.G25
	if dj == od {
		oe = m.G25
		of = *(*int32)(unsafe.Add(a, uint32(oe)+44))
		og = m.T0[of].(func(*base.Module, int32) int32)(m, k)
		a = m.M
		b7 = og
		goto ba
	}
	oh = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[6])))
	oj = m.Env.PyObject_Format(m, k, oi)
	a = m.M
	b7 = oj
	goto ba
dG:
	iy = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < iy {
		af = b9
		goto f
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = iz
	if iz != 0 {
		af = b9
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	af = b9
	goto f
dH:
	dl = *(*int32)(unsafe.Add(a, uint32(q)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(q)+12))
	iD = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < iD {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = iD + 1
dL:
	iE = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < iE {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = iE + 1
dM:
	iF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < iF {
		goto bb
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = iG
	if iG != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bb:
	bu = dl
	dn = dm
	iH = b + 32
	iI = 3
	goto dI
dJ:
	iN = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < iN {
		goto bc
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = iO
	if iO != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	oq = m.G21
	iP = *(*int32)(unsafe.Add(a, uint32(oq)))
	if 1073741823 < iP {
		goto dN
	}
	or = m.G21
	*(*int32)(unsafe.Add(a, uint32(or))) = iP + 1
dN:
	do = *(*int32)(unsafe.Add(a, uint32(b)+88))
	iQ = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < iQ {
		goto bd
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = iR
	if iR != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	dp = *(*int32)(unsafe.Add(a, uint32(b)+84))
	iS = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < iS {
		goto be
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = iT
	if iT != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
be:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	dq = *(*int32)(unsafe.Add(a, uint32(b)+80))
	iU = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < iU {
		goto bf
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = iV
	if iV != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
bf:
	iW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = iW
	iX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < iX {
		goto bg
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = iY
	if iY != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bg:
	iZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = iZ
	os = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ot = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ou = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn4225(m, al, os, ot, ou)
	a = m.M
	ov = m.G21
	av = l0
	aw = ov
	ax = f
	ay = g
	az = o
	aA = iW
	aB = iZ
	goto g
}
func Fn7523(m *base.Module) int32 {
	a := m.M
	var ba, b, af, c, z, bb, bc, bd, be, bf, bg, ag, S, bh, bi, bj int32
	var bk, ah, T, bl, bm, bn, bo, ai, x, bp, bq, br, bs, bt, bu, bv int32
	var aj, e, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ int32
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ int32
	var b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, ak, H, cd int32
	var ce, cf, cg, ch, al, r, ci, cj, ck, cl, cm, cn, co, cp, cq, cr int32
	var cs, ct, am, l, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF int32
	var cG, cH, cI, cJ, cK, cL, cM, cN, an, p, cO, cP, cQ, cR, cS, cT int32
	var cU, cV, cW, cX, cY, cZ, c0, c1, ao, o, c2, c3, c4, c5, c6, c7 int32
	var c8, c9, da, db, dc, dd, de, df, dg, ap, s, dh, di, dj, dk, dl int32
	var dm, dn, do, dp, aq, t, dq, dr, ds, dt, du, dv, dw, dx, dy, ar int32
	var U, dz, dA, dB, dC, as, V, dD, dE, dF, dG, at, A, dH, dI, dJ int32
	var dK, dL, dM, au, I, dN, dO, dP, dQ, dR, av, B, dS, dT, dU, dV int32
	var dW, dX, aw, W, dY, dZ, d0, d1, ax, X, d2, d3, d4, d5, ay, u int32
	var d6, d7, d8, d9, ea, eb, ec, ed, ee, az, J, ef, eg, eh, ei, ej int32
	var aA, C, ek, el, em, en, eo, ep, aB, f, eq, er, es, et, eu, ev int32
	var ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL int32
	var eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, aC int32
	var g, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff int32
	var fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv int32
	var fw, fx, fy, fz, fA, fB, aD, h, fC, fD, fE, fF, fG, fH, fI, fJ int32
	var fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ int32
	var f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, aE, i, gd int32
	var ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu int32
	var gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK int32
	var gL, gM, gN, gO, aF, j, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY int32
	var gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he int32
	var hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, aG, k, hq, hr, hs int32
	var ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI int32
	var hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, aH int32
	var d, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic int32
	var id, ie, ig, ih, ii, ij, ik, il, im, in, io, ip, iq, ir, is, it int32
	var iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, aI, iF, iG, iH, aJ int32
	var D, iI, iJ, iK, iL, iM, iN, aK, K, iO, iP, iQ, iR, iS, aL, w int32
	var iT, iU, iV, iW, iX, iY, iZ, i0, aM, L, i1, i2, i3, i4, i5, aN int32
	var E, i6, i7, i8, i9, ja, jb, aO, N, jc, jd, je, jf, jg, aP, F int32
	var jh, ji, jj, jk, jl, jm, aQ, O, jn, jo, jp, jq, jr, aR, P, js int32
	var jt, ju, jv, jw, aS, Q, jx, jy, jz, jA, jB, aT, Y, jC, jD, jE int32
	var jF, aU, G, jG, jH, jI, jJ, jK, jL, aV, Z, jM, jN, jO, jP, aW int32
	var aa, jQ, jR, jS, jT, aX, y, jU, jV, jW, jX, jY, jZ, j0, aY, v int32
	var j1, j2, j3, j4, j5, j6, j7, j8, j9, aZ, R, ka, kb, kc, kd, ke int32
	var a0, ab, kf, kg, kh, ki, a1, q, kj, kk, kl, km, kn, ko, kp, kq int32
	var kr, ks, kt, ku, kv, kw, a2, n, kx, ky, kz, kA, kB, kC, kD, kE int32
	var kF, kG, kH, kI, a3, kJ, kK, kL, a4, a5, a6, ad, a7, ae, a8, a9 int32
	var ac int32
	var kM, kN, kO, kP, kQ, kR, kS, kT, kU, kV, kW, kX, kY, kZ, k0, k1 int64
	var k2, k3, k4, k5, k6, k7, k8, k9, la, lb, lc, ld, le, lf, lg, lh int64
	var li, lj, lk, ll, lm, ln, lo, lp, lq, lr, ls, lt, lu, lv, lw, lx int64
	var ly, lz, lA, lB, lC, lD, lE, lF, lG, lH, lI int64
	ba = m.G0
	b = ba - 592
	m.G0 = b
	af = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		ac = af
		goto b
	}
	z = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = bd
	kM = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = kM
	be = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[181])))
	bf = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[182])))
	bg = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[183])))
	ag = Fn7563(m, b+392, b+400, be, bf, bg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[184]))) = ag
	if ag == 0 {
		goto a
	}
	S = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = bh
	kN = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[186])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = kN
	bi = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[181])))
	bj = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[187])))
	bk = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[188])))
	ah = Fn7563(m, b+384, b+400, bi, bj, bk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[189]))) = ah
	if ah == 0 {
		goto a
	}
	T = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = bl
	kO = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[190])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = kO
	bm = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[181])))
	bn = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[182])))
	bo = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[183])))
	ai = Fn7563(m, b+376, b+400, bm, bn, bo, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[191]))) = ai
	if ai == 0 {
		goto a
	}
	x = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = bs
	kP = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = kP
	bt = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[181])))
	bu = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[197])))
	bv = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[198])))
	aj = Fn7563(m, b+368, b+400, bt, bu, bv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[199]))) = aj
	if aj == 0 {
		goto a
	}
	e = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = bH
	kQ = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = kQ
	bI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = bN
	kR = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = kR
	bO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[240])))
	cb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[241])))
	cc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[181])))
	kS = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[242])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = kS
	ak = Fn7563(m, b+360, b+400, cc, cb, ca, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[243]))) = ak
	if ak == 0 {
		goto a
	}
	H = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = ce
	kT = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[244])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = kT
	cf = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[181])))
	cg = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[245])))
	ch = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[246])))
	al = Fn7563(m, b+352, b+400, cf, cg, ch, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[247]))) = al
	if al == 0 {
		goto a
	}
	r = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = cq
	kU = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[256])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = kU
	cr = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[181])))
	cs = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[257])))
	ct = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[258])))
	am = Fn7563(m, b+344, b+400, cr, cs, ct, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[259]))) = am
	if am == 0 {
		goto a
	}
	l = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[181])))
	cM = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[263])))
	cN = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[264])))
	kV = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[265])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = kV
	an = Fn7563(m, b+336, b+400, cL, cM, cN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[266]))) = an
	if an == 0 {
		goto a
	}
	p = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = cY
	kW = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[276])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = kW
	cZ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[181])))
	c0 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[277])))
	c1 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[278])))
	ao = Fn7563(m, b+328, b+400, cZ, c0, c1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[279]))) = ao
	if ao == 0 {
		goto a
	}
	o = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = da
	db = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = dd
	kX = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = kX
	de = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[181])))
	df = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[287])))
	dg = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[288])))
	ap = Fn7563(m, b+320, b+400, de, df, dg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[289]))) = ap
	if ap == 0 {
		goto a
	}
	s = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = dm
	kY = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = kY
	dn = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[181])))
	do = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[293])))
	dp = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[294])))
	aq = Fn7563(m, b+312, b+400, dn, do, dp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[295]))) = aq
	if aq == 0 {
		goto a
	}
	t = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = dv
	kZ = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = kZ
	dw = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[181])))
	dx = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[299])))
	dy = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[300])))
	ar = Fn7563(m, b+304, b+400, dw, dx, dy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[301]))) = ar
	if ar == 0 {
		goto a
	}
	U = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = dz
	k0 = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[302])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = k0
	dA = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[181])))
	dB = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[303])))
	dC = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[304])))
	as = Fn7563(m, b+296, b+400, dA, dB, dC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[305]))) = as
	if as == 0 {
		goto a
	}
	V = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = dD
	k1 = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[306])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = k1
	dE = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[181])))
	dF = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[307])))
	dG = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[308])))
	at = Fn7563(m, b+288, b+400, dE, dF, dG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[309]))) = at
	if at == 0 {
		goto a
	}
	A = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = dJ
	k2 = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[312])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = k2
	dK = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[181])))
	dL = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[313])))
	dM = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[314])))
	au = Fn7563(m, b+280, b+400, dK, dL, dM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[315]))) = au
	if au == 0 {
		goto a
	}
	I = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = dO
	k3 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = k3
	dP = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[181])))
	dQ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[313])))
	dR = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[317])))
	av = Fn7563(m, b+272, b+400, dP, dQ, dR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[318]))) = av
	if av == 0 {
		goto a
	}
	B = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = dU
	k4 = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = k4
	dV = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[181])))
	dW = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[313])))
	dX = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[320])))
	aw = Fn7563(m, b+264, b+400, dV, dW, dX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[321]))) = aw
	if aw == 0 {
		goto a
	}
	W = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = dY
	k5 = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[322])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k5
	dZ = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[181])))
	d0 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[323])))
	d1 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[324])))
	ax = Fn7563(m, b+256, b+400, dZ, d0, d1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[325]))) = ax
	if ax == 0 {
		goto a
	}
	X = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = d2
	k6 = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[326])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = k6
	d3 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[181])))
	d4 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[327])))
	d5 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[328])))
	ay = Fn7563(m, b+248, b+400, d3, d4, d5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[329]))) = ay
	if ay == 0 {
		goto a
	}
	u = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = eb
	k7 = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[334])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = k7
	ec = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[181])))
	ed = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[335])))
	ee = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[336])))
	az = Fn7563(m, b+240, b+400, ec, ed, ee, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[337]))) = az
	if az == 0 {
		goto a
	}
	J = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = eg
	k8 = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = k8
	eh = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[181])))
	ei = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[339])))
	ej = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[340])))
	aA = Fn7563(m, b+232, b+400, eh, ei, ej, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[341]))) = aA
	if aA == 0 {
		goto a
	}
	C = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = el
	em = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = em
	k9 = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[344])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = k9
	en = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[181])))
	eo = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[345])))
	ep = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[346])))
	aB = Fn7563(m, b+224, b+400, en, eo, ep, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[347]))) = aB
	if aB == 0 {
		goto a
	}
	f = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = er
	es = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = es
	et = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = ey
	la = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+436)) = la
	ez = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[350])))
	eZ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[351])))
	e0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[181])))
	lb = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = lb
	aC = Fn7563(m, b+216, b+400, e0, eZ, eY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[353]))) = aC
	if aC == 0 {
		goto a
	}
	g = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = e9
	lc = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+436)) = lc
	fa = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[354])))
	fA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[351])))
	fB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[181])))
	ld = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[355])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ld
	aD = Fn7563(m, b+208, b+400, fB, fA, fz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[356]))) = aD
	if aD == 0 {
		goto a
	}
	h = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = fK
	le = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+436)) = le
	fL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[357])))
	gb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[351])))
	gc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[181])))
	lf = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[358])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = lf
	aE = Fn7563(m, b+200, b+400, gc, gb, ga, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[359]))) = aE
	if aE == 0 {
		goto a
	}
	i = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = gh
	gi = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = gl
	lg = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+436)) = lg
	gm = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = gm
	gn = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = gn
	gp = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = gu
	gv = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = gv
	gw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = gw
	gx = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = gx
	gy = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = gD
	gE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = gE
	gF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = gJ
	gK = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = gL
	gM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[360])))
	gN = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[351])))
	gO = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[181])))
	lh = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[361])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = lh
	aF = Fn7563(m, b+192, b+400, gO, gN, gM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[362]))) = aF
	if aF == 0 {
		goto a
	}
	j = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = gP
	gQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = gQ
	gR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = gR
	gS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = gX
	li = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+436)) = li
	gY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = gY
	gZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = g3
	g4 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = g6
	g7 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = ha
	hb = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = hb
	hc = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = he
	hf = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = hi
	hj = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = hj
	hk = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = hl
	hm = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = hm
	hn = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[363])))
	ho = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[351])))
	hp = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[181])))
	lj = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = lj
	aG = Fn7563(m, b+184, b+400, hp, ho, hn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[365]))) = aG
	if aG == 0 {
		goto a
	}
	k = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = hq
	hr = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = hr
	hs = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = hs
	ht = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = ht
	hu = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = hv
	hw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = hw
	lk = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[210])))
	*(*int64)(unsafe.Add(a, uint32(b)+428)) = lk
	hx = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = hy
	hz = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = hz
	hA = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = hA
	hB = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = hC
	hD = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = hD
	ll = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ll
	hE = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = hE
	hF = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = hF
	hG = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = hG
	hH = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = hH
	hI = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = hI
	hJ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = hJ
	hK = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = hK
	hL = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = hN
	hO = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = hP
	hQ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = hQ
	hR = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = hR
	hS = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = hT
	hU = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = hU
	hV = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[367])))
	hW = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[351])))
	hX = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[181])))
	lm = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[368])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = lm
	aH = Fn7563(m, b+176, b+400, hX, hW, hV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[369]))) = aH
	if aH == 0 {
		goto a
	}
	d = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = hZ
	h0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = h0
	h1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = h1
	h2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = h2
	h3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = h3
	h4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = h4
	h5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = h5
	h6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = h6
	h7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = h7
	ln = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ln
	h8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = h8
	h9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = h9
	ia = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = ia
	ib = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = ib
	ic = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = ic
	id = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = id
	ie = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = ie
	ig = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = ig
	ih = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = ih
	ii = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = ii
	ij = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = ij
	ik = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = ik
	il = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = il
	im = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = im
	in = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = in
	io = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = io
	ip = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = ip
	iq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = iq
	ir = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = ir
	is = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = is
	it = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = it
	iu = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = iu
	iv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = iv
	iw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = iw
	ix = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = ix
	iy = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = iy
	iz = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = iz
	iA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = iA
	iB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = iB
	iC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = iC
	iD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = iD
	iE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = iE
	aI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = aI
	iF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[377])))
	iG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[351])))
	iH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[181])))
	lo = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[378])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = lo
	aJ = Fn7563(m, b+168, b+400, iH, iG, iF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[379]))) = aJ
	if aJ == 0 {
		goto a
	}
	D = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = iI
	iJ = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = iJ
	iK = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = iK
	lp = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[380])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = lp
	iL = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[181])))
	iM = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[241])))
	iN = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[381])))
	aK = Fn7563(m, b+160, b+400, iL, iM, iN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[382]))) = aK
	if aK == 0 {
		goto a
	}
	K = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = iO
	iP = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = iP
	lq = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[384])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = lq
	iQ = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[181])))
	iR = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[385])))
	iS = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[386])))
	aL = Fn7563(m, b+152, b+400, iQ, iR, iS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[387]))) = aL
	if aL == 0 {
		goto a
	}
	w = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = iT
	iU = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = iU
	iV = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[388])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = iV
	iW = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = iW
	iX = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = iX
	lr = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[390])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = lr
	iY = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[181])))
	iZ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[391])))
	i0 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[392])))
	aM = Fn7563(m, b+144, b+400, iY, iZ, i0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[393]))) = aM
	if aM == 0 {
		goto a
	}
	L = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = i1
	i2 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = i2
	ls = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[394])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ls
	i3 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[181])))
	i4 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[307])))
	i5 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[395])))
	aN = Fn7563(m, b+136, b+400, i3, i4, i5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[396]))) = aN
	if aN == 0 {
		goto a
	}
	E = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = i6
	i7 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = i7
	i8 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = i8
	lt = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[397])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = lt
	i9 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[181])))
	ja = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[313])))
	jb = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[314])))
	aO = Fn7563(m, b+128, b+400, i9, ja, jb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[398]))) = aO
	if aO == 0 {
		goto a
	}
	N = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = jc
	jd = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = jd
	lu = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[399])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = lu
	je = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[181])))
	jf = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[313])))
	jg = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[317])))
	aP = Fn7563(m, b+120, b+400, je, jf, jg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[400]))) = aP
	if aP == 0 {
		goto a
	}
	F = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = jh
	ji = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = ji
	jj = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = jj
	lv = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[401])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = lv
	jk = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[181])))
	jl = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[313])))
	jm = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[320])))
	aQ = Fn7563(m, b+112, b+400, jk, jl, jm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[402]))) = aQ
	if aQ == 0 {
		goto a
	}
	O = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = jn
	jo = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[403])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = jo
	lw = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[404])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = lw
	jp = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[181])))
	jq = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[405])))
	jr = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[406])))
	aR = Fn7563(m, b+104, b+400, jp, jq, jr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[407]))) = aR
	if aR == 0 {
		goto a
	}
	P = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = js
	jt = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = jt
	lx = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = lx
	ju = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[181])))
	jv = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[409])))
	jw = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[410])))
	aS = Fn7563(m, b+96, b+400, ju, jv, jw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[411]))) = aS
	if aS == 0 {
		goto a
	}
	Q = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = jx
	jy = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = jy
	ly = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[412])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ly
	jz = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[181])))
	jA = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[409])))
	jB = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[413])))
	aT = Fn7563(m, b+88, b+400, jz, jA, jB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[414]))) = aT
	if aT == 0 {
		goto a
	}
	Y = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = jC
	lz = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[415])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = lz
	jD = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[181])))
	jE = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[409])))
	jF = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[416])))
	aU = Fn7563(m, b+80, b+400, jD, jE, jF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[417]))) = aU
	if aU == 0 {
		goto a
	}
	G = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = jG
	jH = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = jH
	jI = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = jI
	lA = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[418])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = lA
	jJ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[181])))
	jK = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[409])))
	jL = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[419])))
	aV = Fn7563(m, b+72, b+400, jJ, jK, jL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[420]))) = aV
	if aV == 0 {
		goto a
	}
	Z = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = jM
	lB = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[421])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = lB
	jN = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[181])))
	jO = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[422])))
	jP = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[423])))
	aW = Fn7563(m, b+64, b+400, jN, jO, jP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[424]))) = aW
	if aW == 0 {
		goto a
	}
	aa = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = jQ
	lC = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[425])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = lC
	jR = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[181])))
	jS = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[303])))
	jT = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[304])))
	aX = Fn7563(m, b+56, b+400, jR, jS, jT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[426]))) = aX
	if aX == 0 {
		goto a
	}
	y = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = jU
	jV = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[427])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = jV
	jW = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[388])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = jW
	jX = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[428])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = jX
	lD = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = lD
	jY = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[181])))
	jZ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[430])))
	j0 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[431])))
	aY = Fn7563(m, b+48, b+400, jY, jZ, j0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[432]))) = aY
	if aY == 0 {
		goto a
	}
	v = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = j1
	j2 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[433])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = j2
	j3 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[388])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = j3
	j4 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = j4
	j5 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[434])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = j5
	j6 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = j6
	lE = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = lE
	j7 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[181])))
	j8 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[436])))
	j9 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[437])))
	aZ = Fn7563(m, b+40, b+400, j7, j8, j9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[438]))) = aZ
	if aZ == 0 {
		goto a
	}
	R = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[439])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = ka
	kb = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[440])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = kb
	lF = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[441])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = lF
	kc = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[181])))
	kd = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[442])))
	ke = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[443])))
	a0 = Fn7563(m, b+32, b+400, kc, kd, ke, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[444]))) = a0
	if a0 == 0 {
		goto a
	}
	ab = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[445])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = kf
	lG = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[446])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = lG
	kg = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[181])))
	kh = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[447])))
	ki = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[448])))
	a1 = Fn7563(m, b+24, b+400, kg, kh, ki, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[449]))) = a1
	if a1 == 0 {
		goto a
	}
	q = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = kj
	kk = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = kk
	kl = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = kl
	km = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = km
	kn = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = kn
	ko = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = ko
	kp = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = kp
	kq = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = kq
	kr = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = kr
	ks = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = ks
	kt = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[450])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = kt
	lH = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[451])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = lH
	ku = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[181])))
	kv = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[447])))
	kw = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[452])))
	a2 = Fn7563(m, b+16, b+400, ku, kv, kw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[453]))) = a2
	if a2 == 0 {
		goto a
	}
	n = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[445])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = kx
	ky = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = ky
	kz = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = kz
	kA = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = kA
	kB = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = kB
	kC = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = kC
	kD = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = kD
	kE = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = kE
	kF = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = kF
	kG = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = kG
	kH = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = kH
	kI = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[450])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = kI
	a3 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = a3
	lI = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[454])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = lI
	kJ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[181])))
	kK = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[447])))
	kL = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[455])))
	a4 = Fn7563(m, b+8, b+400, kJ, kK, kL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[456]))) = a4
	if a4 == 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		ac = 0
		goto b
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	ad = 0
	if a6 == ad {
		a9 = ad
		goto c
	}
	ac = ad
b:
	m.G0 = b + 592
	return ac
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ac = a9
	goto b
a:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		ac = af
		goto b
	}
	ae = -1
	a8 = a7 + ae
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		ac = ae
		goto b
	}
	a9 = ae
	goto c
}
func Fn7751(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32, l15 int32, l16 int32, l17 int32, l18 int32, l19 int32, l20 int32, l21 int32, l22 int32, l23 int32, l24 int32, l25 int32, l26 int32, l27 int32, l28 int32, l29 int32, l30 int32, l31 int32, l32 int32, l33 int32, l34 int32, l35 int32, l36 int32) int32 {
	a := m.M
	var pB, b, hb, hc, hd, he, hf, hg, pC, pD, pE, pF, hh, pG, an, hi int32
	var pH, hj, pI, pJ, P, pK, pL, fW, fX, hk, hl, hm, hn, eM, bt, ho int32
	var hp, fY, pM, pN, ao, hq, cq, hr, hs, ht, hu, hv, hw, hx, I, fZ int32
	var hy, hz, ap, hA, pO, pP, pQ, pR, hB, pS, pT, j, pU, hC, hD, hE int32
	var pV, f0, pW, cr, hF, hG, pX, pY, pZ, p0, p1, hH, C, hI, p2, f1 int32
	var p3, cs, hJ, hK, p4, p5, p6, p7, p8, hL, aq, p9, qa, f2, f3, hM int32
	var hN, hO, hP, hQ, ar, hR, bu, f4, qb, qc, as, hS, eN, hT, hU, hV int32
	var hW, hX, hY, hZ, h0, f5, h1, h2, h3, qd, at, h4, h5, h6, h7, h8 int32
	var qe, h9, ia, qf, f6, qg, ct, ib, ic, qh, qi, qj, id, au, ie, ig int32
	var ih, ii, ij, ik, il, im, in, io, ip, c, d, qk, ql, qm, qn, iq int32
	var qo, qp, k, qq, ir, is, it, qr, f7, qs, cu, iu, iv, qt, qu, qv int32
	var qw, qx, iw, D, ix, qy, f8, qz, cv, iy, iz, qA, qB, qC, qD, qE int32
	var iA, av, qF, qG, f9, ga, iB, iC, iD, iE, iF, iG, aw, bv, gb, qH int32
	var qI, ax, iH, eO, iI, iJ, iK, iL, iM, iN, iO, iP, gc, iQ, iR, iS int32
	var qJ, bw, iT, iU, iV, iW, iX, qK, iY, iZ, qL, gd, qM, cw, i0, i1 int32
	var qN, qO, qP, i2, ay, i3, i4, i5, i6, i7, i8, i9, ja, jb, jc, jd int32
	var e, f, qQ, qR, qS, qT, je, qU, bx, qV, jf, qW, qX, qY, qZ, Q int32
	var q0, q1, ge, gf, jg, jh, ji, jj, by, jk, jl, eP, gg, q2, q3, az int32
	var jm, cx, jn, jo, jp, jq, jr, js, jt, q4, cy, gh, ju, q5, jv, jw int32
	var eQ, jx, jy, jz, jA, jB, q6, q7, q8, q9, jC, ra, rb, aA, jD, jE int32
	var jF, jG, jH, rc, gi, rd, cz, jI, jJ, re, rf, rg, rh, ri, jK, E int32
	var jL, rj, gj, rk, cA, jM, jN, rl, rm, rn, ro, rp, jO, aB, rq, rr int32
	var gk, gl, jP, jQ, jR, jS, bz, jT, aC, jU, gm, rs, rt, aD, jV, eR int32
	var jW, jX, jY, jZ, j0, j1, j2, j3, gn, j4, j5, j6, eS, j7, j8, j9 int32
	var ru, rv, ka, rw, kb, rx, ry, kc, rz, rA, rB, rC, h, g, rD, rE int32
	var rF, rG, kd, rH, aE, rI, ke, rJ, rK, rL, rM, kf, R, rN, rO, gp int32
	var gq, kg, kh, ki, kj, eT, kk, kl, bA, gr, rP, rQ, aF, km, cB, kn int32
	var ko, kp, kq, kr, ks, kt, eU, ku, eV, kv, rR, kw, kx, gs, eW, eX int32
	var cC, eY, rS, ky, rT, gt, rU, cD, kz, kA, rV, rW, rX, rY, rZ, kB int32
	var l, kC, eZ, kD, r0, kE, kF, cE, r1, r2, kG, kH, kI, kJ, aG, kK int32
	var r3, cF, r4, r5, r6, r7, r8, F, kL, kM, r9, sa, gu, sb, sc, sd int32
	var se, cG, kN, kO, kP, sf, kQ, sg, sh, kR, si, kS, bB, kT, kU, sj int32
	var sk, sl, S, kV, kW, kX, sm, sn, kY, so, sp, aH, kZ, k0, k1, sq int32
	var gv, sr, cH, k2, k3, ss, st, su, sv, sw, k4, aI, sx, sy, gw, gx int32
	var k5, k6, k7, k8, k9, aJ, bC, la, lb, sz, aK, lc, e0, ld, le, lf int32
	var lg, lh, li, lj, lk, ll, lm, e1, ln, lo, lp, lq, lr, gy, ls, lt int32
	var sA, sB, sC, sD, lu, lv, sE, lw, lx, sF, gz, sG, cI, ly, lz, lA int32
	var sH, sI, sJ, sK, sL, gA, sM, cJ, gB, lB, lC, lD, lE, lF, lG, lH int32
	var i, sN, sO, sP, sQ, lI, lJ, sR, lK, lL, sS, gC, sT, cK, lM, lN int32
	var lO, sU, sV, sW, sX, sY, gD, sZ, cL, gE, lP, lQ, s0, gF, s1, cM int32
	var lR, lS, s2, s3, s4, s5, s6, lT, G, lU, s7, gG, s8, cN, lV, lW int32
	var s9, ta, tb, tc, td, lX, J, te, tf, tg, th, lY, lZ, ma, mb, e2 int32
	var ti, tj, tk, tl, cO, tm, mc, e3, md, tn, me, mf, e4, mg, mh, mi int32
	var mj, mk, ml, to, gH, tp, cP, mm, mn, tq, tr, ts, tt, tu, mo, aL int32
	var mp, mq, mr, tv, ms, mt, mu, mv, mw, mx, my, mz, mA, tw, tx, mB int32
	var mC, mD, n, mE, mF, ty, gI, tz, cQ, mG, mH, tA, tB, tC, tD, tE int32
	var mI, aM, mJ, mK, mL, tF, mM, mN, mO, mP, mQ, mR, mS, mT, mU, mV int32
	var mW, mX, K, tG, tH, tI, tJ, mY, tK, tL, bD, tM, mZ, m0, tN, gJ int32
	var tO, cR, m1, m2, tP, tQ, tR, tS, tT, m3, H, m4, tU, gK, tV, cS int32
	var m5, m6, tW, tX, tY, tZ, t0, m7, aN, t1, t2, gL, gM, m8, m9, na int32
	var nb, nc, bE, nd, aO, gN, t3, t4, aP, ne, e5, nf, ng, nh, ni, nj int32
	var nk, nl, nm, gO, nn, no, np, t5, nq, nr, ns, bF, nt, t6, gP, t7 int32
	var cT, nu, nv, t8, t9, ua, ub, uc, nw, L, ud, nx, ue, ny, uf, ug int32
	var N, gQ, gR, nz, nA, uh, ui, gS, gT, nB, nC, nD, nE, nF, aQ, bG int32
	var nG, uj, aR, nH, nI, nJ, nK, nL, nM, nN, nO, nP, nQ, nR, uk, gU int32
	var gV, nS, nT, nU, nV, nW, nX, nY, nZ, e6, e7, n0, gW, gX, cU, n1 int32
	var n2, n3, n4, n5, n6, n7, n8, n9, oa, ob, bH, bI, T, oc, e8, od int32
	var oe, gY, gZ, cV, g0, g1, g2, cW, of, og, oh, e9, fa, fb, fc, fd int32
	var fe, ff, fg, fh, fi, fj, fk, fl, g3, bJ, g4, oi, oj, ok, cX, ol int32
	var om, on, oo, op, oq, g5, or, g6, bK, bL, bM, bN, bO, bP, bQ, bR int32
	var bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, O, b4, b5, b6 int32
	var b7, os, ul, ot, fm, ou, ov, aS, ow, ox, oy, oz, oA, oB, fn, g7 int32
	var g8, g9, oC, oD, oE, oF, fo, o, p, q, r, s, t, u, v, w int32
	var x, y, z, A, B, oG, U, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, cY, cZ, c0, c1, c2, c3, c4 int32
	var c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, oH, oI, b8, b9 int32
	var ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp int32
	var dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw int32
	var dx, dy, oJ, oK, oL, oM, oN, oO, oP, oQ, oR, oS, oT, oU, oV, oW int32
	var oX, oY, oZ, o0, o1, o2, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, a5, a6, a7, a8, a9, fp, fq, fr, fs, ft, fu, fv, fw, fx int32
	var fy, fz, fA, fB, fC, fD, fE, fF, o3, o4, dz, dA, dB, dC, dD, dE int32
	var dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU int32
	var dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, o5, o6, d5, d6, d7, d8 int32
	var d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, fG, fH, fI, fJ, fK int32
	var fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, o7, o8, ek, el, em, en int32
	var eo, ep, eq, er, es, fV, et, eu, ev, ew, o9, ha, ex, ey, ez, eA int32
	var eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, pa, pb, ba, bb, bc, bd int32
	var be, bf, bg, bh, bi, bj, bk, bl, bm, pc, pd, pe, pf, pg, ph, pi int32
	var pj, pk, pl, pm, pn, bn, bo, bp, bq, br, bs, eL, po, pp, pq, pr int32
	var ps, pt, pu, pv, pw, px, py, pz int32
	var pA int64
	_, _ = r1, si
	pB = m.G0
	b = pB - 160
	m.G0 = b
	hb = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < hb {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = hb + 1
b4:
	hc = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < hc {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = hc + 1
b5:
	hd = *(*int32)(unsafe.Add(a, uint32(l14)))
	if 1073741823 < hd {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(l14))) = hd + 1
b6:
	he = *(*int32)(unsafe.Add(a, uint32(l15)))
	if 1073741823 < he {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(l15))) = he + 1
b7:
	hf = *(*int32)(unsafe.Add(a, uint32(l32)))
	if 1073741823 < hf {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(l32))) = hf + 1
b8:
	hg = *(*int32)(unsafe.Add(a, uint32(l33)))
	if 1073741823 < hg {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(l33))) = hg + 1
b9:
	pC = m.G1
	pD = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[370])))
	pE = m.Env.PyDict_Pop(m, l36, pD, b)
	a = m.M
	if pE != 0 {
		goto ca
	}
	pF = m.G5
	hh = *(*int32)(unsafe.Add(a, uint32(pF)))
	if 1073741823 < hh {
		goto P
	}
	pG = m.G5
	*(*int32)(unsafe.Add(a, uint32(pG))) = hh + 1
P:
	pO = m.G1
	pP = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[371])))
	pQ = m.Env.PyDict_Pop(m, l36, pP, b)
	a = m.M
	if pQ != 0 {
		goto cb
	}
	pR = m.G5
	hB = *(*int32)(unsafe.Add(a, uint32(pR)))
	if 1073741823 < hB {
		goto cc
	}
	pS = m.G5
	*(*int32)(unsafe.Add(a, uint32(pS))) = hB + 1
cc:
	pT = m.G5
	c = l32
	d = pT
r:
	qk = m.G1
	ql = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[372])))
	qm = m.Env.PyDict_Pop(m, l36, ql, b)
	a = m.M
	if qm != 0 {
		goto cd
	}
	qn = m.G5
	iq = *(*int32)(unsafe.Add(a, uint32(qn)))
	if 1073741823 < iq {
		goto ce
	}
	qo = m.G5
	*(*int32)(unsafe.Add(a, uint32(qo))) = iq + 1
ce:
	qp = m.G5
	e = l33
	f = qp
s:
	qQ = m.G1
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)+uint32(_consts[373])))
	qS = m.Env.PyDict_Pop(m, l36, qR, b)
	a = m.M
	if qS != 0 {
		goto cf
	}
	qT = m.G5
	je = *(*int32)(unsafe.Add(a, uint32(qT)))
	if 1073741823 < je {
		goto Q
	}
	qU = m.G5
	*(*int32)(unsafe.Add(a, uint32(qU))) = je + 1
Q:
	q6 = m.G1
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[374])))
	q8 = m.Env.PyDict_Pop(m, l36, q7, b)
	a = m.M
	if q8 != 0 {
		goto cg
	}
	q9 = m.G5
	jC = *(*int32)(unsafe.Add(a, uint32(q9)))
	if 1073741823 < jC {
		goto ch
	}
	ra = m.G5
	*(*int32)(unsafe.Add(a, uint32(ra))) = jC + 1
ch:
	rb = m.G5
	h = rb
	g = l15
f:
	rD = m.G1
	rE = *(*int32)(unsafe.Add(a, uint32(rD)+uint32(_consts[375])))
	rF = m.Env.PyDict_Pop(m, l36, rE, b)
	a = m.M
	if rF != 0 {
		goto ci
	}
	rG = m.G5
	kd = *(*int32)(unsafe.Add(a, uint32(rG)))
	if 1073741823 < kd {
		goto R
	}
	rH = m.G5
	*(*int32)(unsafe.Add(a, uint32(rH))) = kd + 1
R:
	rS = *(*int32)(unsafe.Add(a, uint32(l36)+8))
	if rS == 0 {
		goto h
	}
	ky = m.G1
	rT = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[457])))
	gt = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[458])))
	rU = *(*int32)(unsafe.Add(a, uint32(gt)+12))
	cD = m.Env.X_PyDict_GetItem_KnownHash(m, rT, gt, rU)
	a = m.M
	if cD == 0 {
		goto cj
	}
	kz = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < kz {
		l = cD
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = kz + 1
	l = cD
S:
	kC = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[460])))
	kD = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[461])))
	if kD < 1 {
		goto T
	}
	r0 = *(*int32)(unsafe.Add(a, uint32(eZ)+16))
	if r0 != 16 {
		goto T
	}
	kE = m.G1
	kF = kD + -1
	*(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[461]))) = kF
	cE = *(*int32)(unsafe.Add(a, uint32(kE+968836+kF<<2)+2472))
	pA = 0
	*(*int64)(unsafe.Add(a, uint32(cE)+8)) = pA
	*(*int64)(unsafe.Add(a, uint32(cE))) = pA
	r1 = m.Env.PyObject_Init(m, cE, eZ)
	a = m.M
	m.Env.PyObject_GC_Track(m, cE)
	a = m.M
	aG = cE
ck:
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = l36
	kK = *(*int32)(unsafe.Add(a, uint32(l36)))
	if 1073741823 < kK {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(l36))) = kK + 1
cl:
	r3 = m.G2
	cF = m.G1
	r4 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[462])))
	r5 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[189])))
	r6 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[187])))
	r7 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[463])))
	r8 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[464])))
	F = Fn7736(m, r4, r3+4093, r5, aG, r6, r7, r8)
	a = m.M
	if F == 0 {
		cG = aG
		goto t
	}
	kL = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < kL {
		goto U
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = kM
	if kM != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
U:
	r9 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+60)))
	sa = 1
	*(*uint8)(unsafe.Add(a, uint32(F)+60)) = uint8(sa)
	gu = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = gu
	if r9 == gu {
		goto cm
	}
	sb = m.G1
	sc = m.G17
	sd = *(*int32)(unsafe.Add(a, uint32(sc)))
	m.Env.PyErr_SetString(m, sd, sb+54409)
	a = m.M
	se = m.G5
	gZ = F
	cV = se
	g0 = gu
	g1 = 1487
V:
	g2 = 0
	cY = l4
	cZ = l5
	c0 = l14
	c1 = g
	c2 = c
	c3 = e
	c4 = g2
	c5 = gZ
	c6 = cV
	c7 = g2
	c8 = g0
	c9 = g2
	da = l
	db = cV
	dc = g1
	dd = cV
	de = h
	df = f
	dg = d
W:
	oH = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < oH {
		b8 = cY
		b9 = cZ
		ca = c0
		cb = c1
		cc = c2
		cd = c3
		ce = c4
		cf = c6
		cg = c7
		ch = c8
		ci = c9
		cj = da
		ck = db
		cl = dc
		cm = dd
		cn = de
		co = df
		cp = dg
		goto i
	}
	oI = oH + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = oI
	if oI != 0 {
		b8 = cY
		b9 = cZ
		ca = c0
		cb = c1
		cc = c2
		cd = c3
		ce = c4
		cf = c6
		cg = c7
		ch = c8
		ci = c9
		cj = da
		ck = db
		cl = dc
		cm = dd
		cn = de
		co = df
		cp = dg
		goto i
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
	b8 = cY
	b9 = cZ
	ca = c0
	cb = c1
	cc = c2
	cd = c3
	ce = c4
	cf = c6
	cg = c7
	ch = c8
	ci = c9
	cj = da
	ck = db
	cl = dc
	cm = dd
	cn = de
	co = df
	cp = dg
i:
	if cg == 0 {
		aT = b8
		aU = b9
		aV = ca
		aW = cb
		aX = cc
		aY = cd
		aZ = ce
		a0 = cf
		a1 = ch
		a2 = ci
		a3 = cj
		a4 = ck
		a5 = cl
		a6 = cm
		a7 = cn
		a8 = co
		a9 = cp
		goto g
	}
	dh = b8
	di = b9
	dj = ca
	dk = cb
	dl = cc
	dm = cd
	dn = ce
	do = cf
	dp = cg
	dq = ch
	dr = ci
	ds = cj
	dt = ck
	du = cl
	dv = cm
	dw = cn
	dx = co
	dy = cp
X:
	oJ = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < oJ {
		aT = dh
		aU = di
		aV = dj
		aW = dk
		aX = dl
		aY = dm
		aZ = dn
		a0 = do
		a1 = dq
		a2 = dr
		a3 = ds
		a4 = dt
		a5 = du
		a6 = dv
		a7 = dw
		a8 = dx
		a9 = dy
		goto g
	}
	oK = oJ + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = oK
	if oK != 0 {
		aT = dh
		aU = di
		aV = dj
		aW = dk
		aX = dl
		aY = dm
		aZ = dn
		a0 = do
		a1 = dq
		a2 = dr
		a3 = ds
		a4 = dt
		a5 = du
		a6 = dv
		a7 = dw
		a8 = dx
		a9 = dy
		goto g
	}
	oL = dh
	oM = di
	oN = dj
	oO = dk
	oP = dl
	oQ = dm
	oR = dn
	oS = do
	oT = dp
	oU = dq
	oV = dr
	oW = ds
	oX = dt
	oY = du
	oZ = dv
	o0 = dw
	o1 = dx
	o2 = dy
cn:
	m.Env.X_Py_Dealloc(m, oT)
	a = m.M
	aT = oL
	aU = oM
	aV = oN
	aW = oO
	aX = oP
	aY = oQ
	aZ = oR
	a0 = oS
	a1 = oU
	a2 = oV
	a3 = oW
	a4 = oX
	a5 = oY
	a6 = oZ
	a7 = o0
	a8 = o1
	a9 = o2
g:
	if a2 == 0 {
		dz = aT
		dA = aU
		dB = aV
		dC = aW
		dD = aX
		dE = aY
		dF = aZ
		dG = a0
		dH = a1
		dI = a3
		dJ = a4
		dK = a5
		dL = a6
		dM = a7
		dN = a8
		dO = a9
		goto u
	}
	fp = aT
	fq = aU
	fr = aV
	fs = aW
	ft = aX
	fu = aY
	fv = aZ
	fw = a0
	fx = a1
	fy = a2
	fz = a3
	fA = a4
	fB = a5
	fC = a6
	fD = a7
	fE = a8
	fF = a9
co:
	o3 = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < o3 {
		dz = fp
		dA = fq
		dB = fr
		dC = fs
		dD = ft
		dE = fu
		dF = fv
		dG = fw
		dH = fx
		dI = fz
		dJ = fA
		dK = fB
		dL = fC
		dM = fD
		dN = fE
		dO = fF
		goto u
	}
	o4 = o3 + -1
	*(*int32)(unsafe.Add(a, uint32(fy))) = o4
	if o4 != 0 {
		dz = fp
		dA = fq
		dB = fr
		dC = fs
		dD = ft
		dE = fu
		dF = fv
		dG = fw
		dH = fx
		dI = fz
		dJ = fA
		dK = fB
		dL = fC
		dM = fD
		dN = fE
		dO = fF
		goto u
	}
	m.Env.X_Py_Dealloc(m, fy)
	a = m.M
	dz = fp
	dA = fq
	dB = fr
	dC = fs
	dD = ft
	dE = fu
	dF = fv
	dG = fw
	dH = fx
	dI = fz
	dJ = fA
	dK = fB
	dL = fC
	dM = fD
	dN = fE
	dO = fF
u:
	if dI == 0 {
		d5 = dz
		d6 = dA
		d7 = dB
		d8 = dC
		d9 = dD
		ea = dE
		eb = dF
		ec = dG
		ed = dH
		ee = dJ
		ef = dK
		eg = dL
		eh = dM
		ei = dN
		ej = dO
		goto v
	}
	dP = dz
	dQ = dA
	dR = dB
	dS = dC
	dT = dD
	dU = dE
	dV = dF
	dW = dG
	dX = dH
	dY = dI
	dZ = dJ
	d0 = dK
	d1 = dL
	d2 = dM
	d3 = dN
	d4 = dO
Y:
	o5 = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < o5 {
		d5 = dP
		d6 = dQ
		d7 = dR
		d8 = dS
		d9 = dT
		ea = dU
		eb = dV
		ec = dW
		ed = dX
		ee = dZ
		ef = d0
		eg = d1
		eh = d2
		ei = d3
		ej = d4
		goto v
	}
	o6 = o5 + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = o6
	if o6 != 0 {
		d5 = dP
		d6 = dQ
		d7 = dR
		d8 = dS
		d9 = dT
		ea = dU
		eb = dV
		ec = dW
		ed = dX
		ee = dZ
		ef = d0
		eg = d1
		eh = d2
		ei = d3
		ej = d4
		goto v
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
	d5 = dP
	d6 = dQ
	d7 = dR
	d8 = dS
	d9 = dT
	ea = dU
	eb = dV
	ec = dW
	ed = dX
	ee = dZ
	ef = d0
	eg = d1
	eh = d2
	ei = d3
	ej = d4
v:
	if eb == 0 {
		ek = d5
		el = d6
		em = d7
		en = d8
		eo = d9
		ep = ea
		eq = ec
		er = ed
		es = ee
		fV = ef
		et = eg
		eu = eh
		ev = ei
		ew = ej
		goto w
	}
	fG = d5
	fH = d6
	fI = d7
	fJ = d8
	fK = d9
	fL = ea
	fM = eb
	fN = ec
	fO = ed
	fP = ee
	fQ = ef
	fR = eg
	fS = eh
	fT = ei
	fU = ej
cp:
	o7 = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < o7 {
		ek = fG
		el = fH
		em = fI
		en = fJ
		eo = fK
		ep = fL
		eq = fN
		er = fO
		es = fP
		fV = fQ
		et = fR
		eu = fS
		ev = fT
		ew = fU
		goto w
	}
	o8 = o7 + -1
	*(*int32)(unsafe.Add(a, uint32(fM))) = o8
	if o8 != 0 {
		ek = fG
		el = fH
		em = fI
		en = fJ
		eo = fK
		ep = fL
		eq = fN
		er = fO
		es = fP
		fV = fQ
		et = fR
		eu = fS
		ev = fT
		ew = fU
		goto w
	}
	m.Env.X_Py_Dealloc(m, fM)
	a = m.M
	ek = fG
	el = fH
	em = fI
	en = fJ
	eo = fK
	ep = fL
	eq = fN
	er = fO
	es = fP
	fV = fQ
	et = fR
	eu = fS
	ev = fT
	ew = fU
w:
	o9 = m.G1
	Fn7562(m, o9+69279, fV, o9+2283)
	a = m.M
	ha = 0
	if eq == ha {
		ba = ek
		bb = el
		bc = em
		bd = en
		be = eo
		bf = ep
		bg = ha
		bh = er
		bi = es
		bj = et
		bk = eu
		bl = ev
		bm = ew
		goto x
	}
	ex = ek
	ey = el
	ez = em
	eA = en
	eB = eo
	eC = ep
	eD = eq
	eE = ha
	eF = er
	eG = es
	eH = et
	eI = eu
	eJ = ev
	eK = ew
Z:
	pa = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < pa {
		ba = ex
		bb = ey
		bc = ez
		bd = eA
		be = eB
		bf = eC
		bg = eE
		bh = eF
		bi = eG
		bj = eH
		bk = eI
		bl = eJ
		bm = eK
		goto x
	}
	pb = pa + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = pb
	if pb != 0 {
		ba = ex
		bb = ey
		bc = ez
		bd = eA
		be = eB
		bf = eC
		bg = eE
		bh = eF
		bi = eG
		bj = eH
		bk = eI
		bl = eJ
		bm = eK
		goto x
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
	ba = ex
	bb = ey
	bc = ez
	bd = eA
	be = eB
	bf = eC
	bg = eE
	bh = eF
	bi = eG
	bj = eH
	bk = eI
	bl = eJ
	bm = eK
x:
	if bm == 0 {
		goto y
	}
	pc = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < pc {
		goto y
	}
	pd = pc + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = pd
	if pd != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
y:
	if bl == 0 {
		goto z
	}
	pe = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < pe {
		goto z
	}
	pf = pe + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = pf
	if pf != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
z:
	if bi == 0 {
		goto A
	}
	pg = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < pg {
		goto A
	}
	ph = pg + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = ph
	if ph != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
A:
	if bk == 0 {
		goto B
	}
	pi = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < pi {
		goto B
	}
	pj = pi + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = pj
	if pj != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
B:
	if bj == 0 {
		goto C
	}
	pk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < pk {
		goto C
	}
	pl = pk + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = pl
	if pl != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
C:
	if bh == 0 {
		bn = ba
		bo = bb
		bp = bc
		bq = bd
		br = be
		bs = bf
		eL = bg
		goto j
	}
	pm = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < pm {
		bn = ba
		bo = bb
		bp = bc
		bq = bd
		br = be
		bs = bf
		eL = bg
		goto j
	}
	pn = pm + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = pn
	if pn != 0 {
		bn = ba
		bo = bb
		bp = bc
		bq = bd
		br = be
		bs = bf
		eL = bg
		goto j
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	bn = ba
	bo = bb
	bp = bc
	bq = bd
	br = be
	bs = bf
	eL = bg
j:
	po = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < po {
		goto aa
	}
	pp = po + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = pp
	if pp != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
aa:
	pq = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < pq {
		goto ab
	}
	pr = pq + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = pr
	if pr != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
ab:
	ps = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ps {
		goto ac
	}
	pt = ps + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = pt
	if pt != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
ac:
	pu = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < pu {
		goto ad
	}
	pv = pu + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = pv
	if pv != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
ad:
	pw = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < pw {
		goto ae
	}
	px = pw + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = px
	if px != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
ae:
	py = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < py {
		goto af
	}
	pz = py + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = pz
	if pz != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
af:
	m.G0 = b + 160
	return eL
b:
	if ab == 0 {
		b8 = U
		b9 = V
		ca = W
		cb = X
		cc = Y
		cd = Z
		ce = aa
		cf = ac
		cg = ad
		ch = ae
		ci = af
		cj = ag
		ck = ah
		cl = ai
		cm = aj
		cn = ak
		co = al
		cp = am
		goto i
	}
	cY = U
	cZ = V
	c0 = W
	c1 = X
	c2 = Y
	c3 = Z
	c4 = aa
	c5 = ab
	c6 = ac
	c7 = ad
	c8 = ae
	c9 = af
	da = ag
	db = ah
	dc = ai
	dd = aj
	de = ak
	df = al
	dg = am
	goto W
a:
	oG = m.G1
	Fn7562(m, oG+69279, u, oG+2283)
	a = m.M
	ex = o
	ey = p
	ez = q
	eA = r
	eB = s
	eC = t
	eD = v
	eE = 0
	eF = w
	eG = x
	eH = y
	eI = z
	eJ = A
	eK = B
	goto Z
ag:
	fo = 0
	o = l4
	p = l5
	q = l14
	r = l15
	s = l32
	t = l33
	u = oC
	v = oD
	w = oE
	x = fo
	y = oF
	z = fo
	A = fo
	B = fo
	goto a
D:
	oC = g7
	oD = g8
	oE = g9
	oF = 0
	goto ag
ah:
	fn = 0
	o = l4
	p = l5
	q = l14
	r = l15
	s = ox
	t = l33
	u = oy
	v = oz
	w = oA
	x = fn
	y = fn
	z = fn
	A = fn
	B = oB
	goto a
ai:
	ox = l32
	oy = 1441
	oz = ow
	oA = hC
	oB = j
	goto ah
aj:
	aS = 0
	fp = l4
	fq = l5
	fr = l14
	fs = l15
	ft = l32
	fu = l33
	fv = aS
	fw = ov
	fx = aS
	fy = C
	fz = aS
	fA = aS
	fB = 1443
	fC = aS
	fD = aS
	fE = aS
	fF = j
	goto co
k:
	os = *(*int32)(unsafe.Add(a, uint32(b1)))
	ul = m.G5
	if os <= 1073741823 {
		goto cq
	}
	aT = l4
	aU = bW
	aV = bX
	aW = bY
	aX = bZ
	aY = b0
	aZ = 0
	a0 = ul
	a1 = 0
	a2 = b2
	a3 = b3
	a4 = O
	a5 = b4
	a6 = O
	a7 = b5
	a8 = b6
	a9 = b7
	goto g
d:
	bW = bK
	bX = bL
	bY = bM
	bZ = bN
	b0 = bO
	b1 = bP
	b2 = bQ
	b3 = 0
	O = bR
	b4 = bS
	b5 = bT
	b6 = bU
	b7 = bV
	goto k
ak:
	g6 = 0
	bK = l5
	bL = l14
	bM = l15
	bN = l32
	bO = l33
	bP = l32
	bQ = g6
	bR = g6
	bS = h8
	bT = g6
	bU = or
	bV = j
	goto d
al:
	or = 0
	goto ak
am:
	g5 = 0
	o = l4
	p = l5
	q = l14
	r = l15
	s = c
	t = om
	u = on
	v = oo
	w = op
	x = g5
	y = g5
	z = g5
	A = oq
	B = d
	goto a
an:
	om = l33
	on = 1451
	oo = ol
	op = ir
	oq = k
	goto am
ao:
	cX = 0
	dP = l4
	dQ = l5
	dR = l14
	dS = l15
	dT = c
	dU = l33
	dV = cX
	dW = ok
	dX = cX
	dY = D
	dZ = cX
	d0 = 1453
	d1 = cX
	d2 = cX
	d3 = k
	d4 = d
	goto Y
ap:
	oj = 0
	bK = l5
	bL = l14
	bM = l15
	bN = c
	bO = l33
	bP = l33
	bQ = oj
	bR = oi
	bS = iX
	bT = oj
	bU = k
	bV = d
	goto d
aq:
	oi = 0
	goto ap
ar:
	o = l4
	p = l5
	q = l14
	r = l15
	s = c
	t = e
	u = 1471
	v = g4
	w = jE
	x = g4
	y = 0
	z = aA
	A = f
	B = d
	goto a
as:
	bJ = 0
	cY = l4
	cZ = l5
	c0 = l14
	c1 = l15
	c2 = c
	c3 = e
	c4 = bJ
	c5 = E
	c6 = g3
	c7 = bJ
	c8 = bJ
	c9 = bJ
	da = bJ
	db = g3
	dc = 1473
	dd = bJ
	de = aA
	df = f
	dg = d
	goto W
l:
	m.Env.X_Py_Dealloc(m, fa)
	a = m.M
	o = l4
	p = l5
	q = fb
	r = fc
	s = fd
	t = fe
	u = ff
	v = fg
	w = 0
	x = fh
	y = fi
	z = fj
	A = fk
	B = fl
	goto a
ca:
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	if an == 0 {
		hi = m.G1
		Fn7562(m, hi+69279, 1435, hi+2283)
		a = m.M
		bn = l4
		bo = l5
		bp = l14
		bq = l15
		br = l32
		bs = l33
		eL = 0
		goto j
	}
	pH = m.G5
	if an == pH {
		goto P
	}
	hj = 1437
	pI = m.G1
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[465])))
	P = Fn7536(m, pJ)
	a = m.M
	if P == 0 {
		g7 = hj
		g8 = an
		g9 = 0
		goto D
	}
	pK = *(*int32)(unsafe.Add(a, uint32(P)+4))
	pL = m.G27
	if pK == pL {
		goto cr
	}
	eM = 0
	bt = P
	ho = b + 4
	hp = -2147483647
cs:
	*(*int32)(unsafe.Add(a, uint32(b))) = eM
	fY = m.G1
	pM = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[466])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = pM
	pN = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[467])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = pN
	ao = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[468])))
	if ao == 0 {
		hw = eM
		hx = bt
		goto ct
	}
	hq = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < hq {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = hq + 1
cu:
	cq = m.Env.PyObject_Vectorcall(m, bt, ho, hp, ao)
	a = m.M
	Fn7518(m, eM)
	a = m.M
	hr = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < hr {
		goto at
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = hs
	if hs != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
at:
	ht = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ht {
		goto au
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = hu
	if hu != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
au:
	if cq != 0 {
		goto cv
	}
	hv = 0
	hw = hv
	hx = hv
ct:
	I = 0
	U = l4
	V = l5
	W = l14
	X = l15
	Y = l32
	Z = l33
	aa = I
	ab = hw
	ac = an
	ad = hx
	ae = I
	af = I
	ag = I
	ah = I
	ai = 1437
	aj = I
	ak = I
	al = I
	am = I
	goto b
cr:
	fW = *(*int32)(unsafe.Add(a, uint32(P)+8))
	fX = *(*int32)(unsafe.Add(a, uint32(P)+12))
	hk = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < hk {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(fX))) = hk + 1
cw:
	hl = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741823 < hl {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(fW))) = hl + 1
cx:
	hm = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hm {
		goto av
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hn
	if hn != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
av:
	eM = fX
	bt = fW
	ho = b
	hp = 2
	goto cs
cv:
	fZ = 0
	Fn7596(m, cq, fZ, fZ)
	a = m.M
	hy = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < hy {
		g7 = hj
		g8 = an
		g9 = fZ
		goto D
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = hz
	ap = 0
	hA = 1437
	if hz == ap {
		fa = cq
		fb = l14
		fc = l15
		fd = l32
		fe = l33
		ff = hA
		fg = an
		fh = ap
		fi = ap
		fj = ap
		fk = ap
		fl = ap
		goto l
	}
	oC = hA
	oD = an
	oE = 0
	oF = ap
	goto ag
cb:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	pU = m.G5
	hC = 0
	if j == 0 {
		g7 = 1439
		g8 = pU
		g9 = hC
		goto D
	}
	hD = m.G5
	if j == hD {
		c = l32
		d = hD
		goto r
	}
	hE = m.G1
	pV = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[457])))
	f0 = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[458])))
	pW = *(*int32)(unsafe.Add(a, uint32(f0)+12))
	cr = m.Env.X_PyDict_GetItem_KnownHash(m, pV, f0, pW)
	a = m.M
	if cr == 0 {
		goto cy
	}
	hF = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < hF {
		C = cr
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = hF + 1
	C = cr
aw:
	hI = m.G1
	p2 = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[457])))
	f1 = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[459])))
	p3 = *(*int32)(unsafe.Add(a, uint32(f1)+12))
	cs = m.Env.X_PyDict_GetItem_KnownHash(m, p2, f1, p3)
	a = m.M
	if cs == 0 {
		goto cz
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < hJ {
		aq = cs
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = hJ + 1
	aq = cs
ax:
	p9 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	qa = m.G27
	if p9 == qa {
		goto cA
	}
	hQ = -2147483646
	ar = 0
	hR = b | 4
	bu = C
cB:
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aq
	f4 = m.G1
	qb = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[469])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = qb
	qc = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[470])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = qc
	as = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[471])))
	if as == 0 {
		h1 = aq
		h2 = ar
		h3 = bu
		goto cC
	}
	hS = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hS {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = hS + 1
cD:
	eN = m.Env.PyObject_Vectorcall(m, bu, hR, hQ, as)
	a = m.M
	if ar == 0 {
		goto E
	}
	hT = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hT {
		goto E
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hU
	if hU != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
E:
	hV = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hV {
		goto ay
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hW
	if hW != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ay:
	hX = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hX {
		goto az
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hY
	if hY != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
az:
	hZ = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < hZ {
		goto aA
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = h0
	if h0 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
aA:
	if eN != 0 {
		goto cE
	}
	f5 = 0
	h1 = f5
	h2 = f5
	h3 = f5
cC:
	qd = m.G5
	at = 0
	U = l4
	V = l5
	W = l14
	X = l15
	Y = l32
	Z = l33
	aa = at
	ab = h1
	ac = qd
	ad = h2
	ae = at
	af = h3
	ag = at
	ah = at
	ai = 1441
	aj = at
	ak = at
	al = at
	am = j
	goto b
cy:
	hG = m.Env.PyErr_Occurred(m)
	a = m.M
	if hG == 0 {
		goto cF
	}
	pX = m.G13
	pY = *(*int32)(unsafe.Add(a, uint32(pX)))
	pZ = m.G5
	p0 = m.Env.PyErr_GivenExceptionMatches(m, hG, pY)
	a = m.M
	if p0 == 0 {
		ow = pZ
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cF:
	p1 = m.G5
	hH = Fn7565(m, f0)
	a = m.M
	if hH == 0 {
		ow = p1
		goto ai
	}
	C = hH
	goto aw
cz:
	hK = m.Env.PyErr_Occurred(m)
	a = m.M
	if hK == 0 {
		goto cG
	}
	p4 = m.G13
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)))
	p6 = m.G5
	p7 = m.Env.PyErr_GivenExceptionMatches(m, hK, p5)
	a = m.M
	if p7 == 0 {
		ov = p6
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cG:
	p8 = m.G5
	hL = Fn7565(m, f1)
	a = m.M
	if hL == 0 {
		ov = p8
		goto aj
	}
	aq = hL
	goto ax
cA:
	f2 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	f3 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	hM = *(*int32)(unsafe.Add(a, uint32(f3)))
	if 1073741823 < hM {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(f3))) = hM + 1
cH:
	hN = *(*int32)(unsafe.Add(a, uint32(f2)))
	if 1073741823 < hN {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(f2))) = hN + 1
cI:
	hO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hO {
		goto aB
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = hP
	if hP != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aB:
	hQ = 3
	ar = f3
	hR = b
	bu = f2
	goto cB
cE:
	h4 = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < h4 {
		goto aC
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = h5
	if h5 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
aC:
	h6 = *(*int32)(unsafe.Add(a, uint32(l32)))
	if 1073741823 < h6 {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(l32))) = h6 + 1
cJ:
	h7 = 0
	h8 = 1446
	qe = m.G5
	h9 = Fn7738(m, l32, qe)
	a = m.M
	if h9 < h7 {
		or = h7
		goto ak
	}
	if h9 != 0 {
		ik = 0
		goto aD
	}
	ia = m.G1
	qf = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[457])))
	f6 = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[472])))
	qg = *(*int32)(unsafe.Add(a, uint32(f6)+12))
	ct = m.Env.X_PyDict_GetItem_KnownHash(m, qf, f6, qg)
	a = m.M
	if ct == 0 {
		goto cK
	}
	ib = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < ib {
		au = ct
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = ib + 1
	au = ct
aE:
	ie = 0
	ig = Fn7738(m, l32, au)
	a = m.M
	if ie <= ig {
		goto cL
	}
	ih = 0
	bK = l5
	bL = l14
	bM = l15
	bN = l32
	bO = l33
	bP = l32
	bQ = au
	bR = ih
	bS = h8
	bT = ih
	bU = ie
	bV = j
	goto d
aD:
	il = *(*int32)(unsafe.Add(a, uint32(l32)))
	if 1073741823 < il {
		goto aF
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(l32))) = im
	if im != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, l32)
	a = m.M
aF:
	if ik != 0 {
		c = l32
		d = j
		goto r
	}
	in = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < in {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = in + 1
cM:
	io = *(*int32)(unsafe.Add(a, uint32(l32)))
	if 1073741823 < io {
		goto aG
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(l32))) = ip
	if ip != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, l32)
	a = m.M
aG:
	c = j
	d = j
	goto r
cK:
	ic = m.Env.PyErr_Occurred(m)
	a = m.M
	if ic == 0 {
		goto cN
	}
	qh = m.G13
	qi = *(*int32)(unsafe.Add(a, uint32(qh)))
	qj = m.Env.PyErr_GivenExceptionMatches(m, ic, qi)
	a = m.M
	if qj == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cN:
	id = Fn7565(m, f6)
	a = m.M
	if id == 0 {
		goto al
	}
	au = id
	goto aE
cL:
	ii = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ii {
		goto aH
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ij
	if ij != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aH:
	ik = base.B2i32(ig == 0)
	goto aD
cd:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	qq = m.G5
	ir = 0
	if k == 0 {
		ox = c
		oy = 1449
		oz = qq
		oA = ir
		oB = d
		goto ah
	}
	is = m.G5
	if k == is {
		e = l33
		f = is
		goto s
	}
	it = m.G1
	qr = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[457])))
	f7 = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[458])))
	qs = *(*int32)(unsafe.Add(a, uint32(f7)+12))
	cu = m.Env.X_PyDict_GetItem_KnownHash(m, qr, f7, qs)
	a = m.M
	if cu == 0 {
		goto cO
	}
	iu = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < iu {
		D = cu
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = iu + 1
	D = cu
aI:
	ix = m.G1
	qy = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[457])))
	f8 = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[459])))
	qz = *(*int32)(unsafe.Add(a, uint32(f8)+12))
	cv = m.Env.X_PyDict_GetItem_KnownHash(m, qy, f8, qz)
	a = m.M
	if cv == 0 {
		goto cP
	}
	iy = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < iy {
		av = cv
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = iy + 1
	av = cv
aJ:
	qF = *(*int32)(unsafe.Add(a, uint32(D)+4))
	qG = m.G27
	if qF == qG {
		goto cQ
	}
	iF = -2147483646
	iG = b | 4
	aw = 0
	bv = D
cR:
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = av
	gb = m.G1
	qH = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[473])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = qH
	qI = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[470])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = qI
	ax = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[471])))
	if ax == 0 {
		iQ = av
		iR = aw
		iS = bv
		goto cS
	}
	iH = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < iH {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = iH + 1
cT:
	eO = m.Env.PyObject_Vectorcall(m, bv, iG, iF, ax)
	a = m.M
	if aw == 0 {
		goto F
	}
	iI = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < iI {
		goto F
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = iJ
	if iJ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
F:
	iK = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < iK {
		goto aK
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = iL
	if iL != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aK:
	iM = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < iM {
		goto aL
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = iN
	if iN != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aL:
	iO = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < iO {
		goto aM
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = iP
	if iP != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
aM:
	if eO != 0 {
		goto cU
	}
	gc = 0
	iQ = gc
	iR = gc
	iS = gc
cS:
	qJ = m.G5
	bw = 0
	U = l4
	V = l5
	W = l14
	X = l15
	Y = c
	Z = l33
	aa = bw
	ab = iQ
	ac = qJ
	ad = bw
	ae = bw
	af = iR
	ag = iS
	ah = bw
	ai = 1451
	aj = bw
	ak = bw
	al = k
	am = d
	goto b
cO:
	iv = m.Env.PyErr_Occurred(m)
	a = m.M
	if iv == 0 {
		goto cV
	}
	qt = m.G13
	qu = *(*int32)(unsafe.Add(a, uint32(qt)))
	qv = m.G5
	qw = m.Env.PyErr_GivenExceptionMatches(m, iv, qu)
	a = m.M
	if qw == 0 {
		ol = qv
		goto an
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cV:
	qx = m.G5
	iw = Fn7565(m, f7)
	a = m.M
	if iw == 0 {
		ol = qx
		goto an
	}
	D = iw
	goto aI
cP:
	iz = m.Env.PyErr_Occurred(m)
	a = m.M
	if iz == 0 {
		goto cW
	}
	qA = m.G13
	qB = *(*int32)(unsafe.Add(a, uint32(qA)))
	qC = m.G5
	qD = m.Env.PyErr_GivenExceptionMatches(m, iz, qB)
	a = m.M
	if qD == 0 {
		ok = qC
		goto ao
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cW:
	qE = m.G5
	iA = Fn7565(m, f8)
	a = m.M
	if iA == 0 {
		ok = qE
		goto ao
	}
	av = iA
	goto aJ
cQ:
	f9 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	ga = *(*int32)(unsafe.Add(a, uint32(D)+12))
	iB = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < iB {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(ga))) = iB + 1
cX:
	iC = *(*int32)(unsafe.Add(a, uint32(f9)))
	if 1073741823 < iC {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(f9))) = iC + 1
cY:
	iD = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < iD {
		goto aN
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = iE
	if iE != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aN:
	iF = 3
	iG = b
	aw = ga
	bv = f9
	goto cR
cU:
	iT = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < iT {
		goto aO
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = iU
	if iU != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
aO:
	iV = *(*int32)(unsafe.Add(a, uint32(l33)))
	if 1073741823 < iV {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(l33))) = iV + 1
cZ:
	iW = 0
	iX = 1456
	qK = m.G5
	iY = Fn7738(m, l33, qK)
	a = m.M
	if iY < iW {
		oi = iW
		goto ap
	}
	if iY != 0 {
		i8 = 0
		goto aP
	}
	iZ = m.G1
	qL = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[457])))
	gd = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[472])))
	qM = *(*int32)(unsafe.Add(a, uint32(gd)+12))
	cw = m.Env.X_PyDict_GetItem_KnownHash(m, qL, gd, qM)
	a = m.M
	if cw == 0 {
		goto c0
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < i0 {
		ay = cw
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = i0 + 1
	ay = cw
aQ:
	i3 = 0
	i4 = Fn7738(m, l33, ay)
	a = m.M
	if i3 <= i4 {
		goto c1
	}
	i5 = 0
	bW = l5
	bX = l14
	bY = l15
	bZ = c
	b0 = l33
	b1 = l33
	b2 = i5
	b3 = ay
	O = i3
	b4 = iX
	b5 = i5
	b6 = k
	b7 = d
	goto k
aP:
	i9 = *(*int32)(unsafe.Add(a, uint32(l33)))
	if 1073741823 < i9 {
		goto aR
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(l33))) = ja
	if ja != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, l33)
	a = m.M
aR:
	if i8 != 0 {
		e = l33
		f = k
		goto s
	}
	jb = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < jb {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = jb + 1
c2:
	jc = *(*int32)(unsafe.Add(a, uint32(l33)))
	if 1073741823 < jc {
		goto aS
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(l33))) = jd
	if jd != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, l33)
	a = m.M
aS:
	e = k
	f = k
	goto s
c0:
	i1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i1 == 0 {
		goto c3
	}
	qN = m.G13
	qO = *(*int32)(unsafe.Add(a, uint32(qN)))
	qP = m.Env.PyErr_GivenExceptionMatches(m, i1, qO)
	a = m.M
	if qP == 0 {
		goto aq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c3:
	i2 = Fn7565(m, gd)
	a = m.M
	if i2 == 0 {
		goto aq
	}
	ay = i2
	goto aQ
c1:
	i6 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < i6 {
		goto aT
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = i7
	if i7 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aT:
	i8 = base.B2i32(i4 == 0)
	goto aP
cf:
	bx = *(*int32)(unsafe.Add(a, uint32(b)))
	qV = m.G5
	jf = 0
	if bx == 0 {
		om = e
		on = 1459
		oo = qV
		op = jf
		oq = f
		goto am
	}
	qW = m.G5
	if bx == qW {
		goto Q
	}
	qX = m.G1
	qY = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[465])))
	qZ = m.G5
	Q = Fn7536(m, qY)
	a = m.M
	if Q == 0 {
		jz = qZ
		jA = jf
		goto aU
	}
	q0 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	q1 = m.G27
	if q0 == q1 {
		goto c4
	}
	by = Q
	jk = b + 4
	jl = -2147483647
	eP = 0
c5:
	*(*int32)(unsafe.Add(a, uint32(b))) = eP
	gg = m.G1
	q2 = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[474])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q2
	q3 = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[467])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q3
	az = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[468])))
	if az == 0 {
		js = by
		jt = eP
		goto c6
	}
	jm = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < jm {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = jm + 1
c7:
	cx = m.Env.PyObject_Vectorcall(m, by, jk, jl, az)
	a = m.M
	Fn7518(m, eP)
	a = m.M
	jn = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < jn {
		goto aV
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = jo
	if jo != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aV:
	jp = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < jp {
		goto aW
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = jq
	if jq != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
aW:
	if cx != 0 {
		goto c8
	}
	jr = 0
	js = jr
	jt = jr
c6:
	q4 = m.G5
	cy = 0
	b8 = l4
	b9 = l5
	ca = l14
	cb = l15
	cc = c
	cd = e
	ce = cy
	cf = q4
	cg = js
	ch = cy
	ci = cy
	cj = jt
	ck = bx
	cl = 1461
	cm = cy
	cn = cy
	co = f
	cp = d
	goto i
aU:
	jB = 0
	o = l4
	p = l5
	q = l14
	r = l15
	s = c
	t = e
	u = 1461
	v = jz
	w = jA
	x = bx
	y = jB
	z = jB
	A = f
	B = d
	goto a
c4:
	ge = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	gf = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	jg = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < jg {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(gf))) = jg + 1
c9:
	jh = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1073741823 < jh {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(ge))) = jh + 1
da:
	ji = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ji {
		goto aX
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = jj
	if jj != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aX:
	by = ge
	jk = b
	jl = 2
	eP = gf
	goto c5
c8:
	gh = 0
	Fn7596(m, cx, gh, gh)
	a = m.M
	ju = *(*int32)(unsafe.Add(a, uint32(cx)))
	q5 = m.G5
	if 1073741823 < ju {
		jz = q5
		jA = gh
		goto aU
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = jv
	jw = m.G5
	eQ = 0
	jx = 1461
	if jv == eQ {
		fa = cx
		fb = l14
		fc = l15
		fd = c
		fe = e
		ff = jx
		fg = jw
		fh = bx
		fi = eQ
		fj = eQ
		fk = f
		fl = d
		goto l
	}
	jy = 0
	o = l4
	p = l5
	q = l14
	r = l15
	s = c
	t = e
	u = jx
	v = jw
	w = jy
	x = bx
	y = eQ
	z = jy
	A = f
	B = d
	goto a
cg:
	aA = *(*int32)(unsafe.Add(a, uint32(b)))
	jD = m.G5
	jE = 0
	if aA == 0 {
		jF = 0
		o = l4
		p = l5
		q = l14
		r = l15
		s = c
		t = e
		u = 1469
		v = jD
		w = jE
		x = jD
		y = jF
		z = jF
		A = f
		B = d
		goto a
	}
	jG = m.G5
	if aA == jG {
		h = jG
		g = l15
		goto f
	}
	jH = m.G1
	rc = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[457])))
	gi = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[458])))
	rd = *(*int32)(unsafe.Add(a, uint32(gi)+12))
	cz = m.Env.X_PyDict_GetItem_KnownHash(m, rc, gi, rd)
	a = m.M
	if cz == 0 {
		goto db
	}
	jI = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < jI {
		E = cz
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = jI + 1
	E = cz
aY:
	jL = m.G1
	rj = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[457])))
	gj = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[459])))
	rk = *(*int32)(unsafe.Add(a, uint32(gj)+12))
	cA = m.Env.X_PyDict_GetItem_KnownHash(m, rj, gj, rk)
	a = m.M
	if cA == 0 {
		goto dc
	}
	jM = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < jM {
		aB = cA
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = jM + 1
	aB = cA
aZ:
	rq = *(*int32)(unsafe.Add(a, uint32(E)+4))
	rr = m.G27
	if rq == rr {
		goto dd
	}
	bz = E
	jT = -2147483646
	aC = 0
	jU = b | 4
de:
	*(*int32)(unsafe.Add(a, uint32(b))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aB
	gm = m.G1
	rs = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[475])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = rs
	rt = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[470])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = rt
	aD = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[471])))
	if aD == 0 {
		j4 = bz
		j5 = aC
		j6 = aB
		goto df
	}
	jV = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < jV {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = jV + 1
dg:
	eR = m.Env.PyObject_Vectorcall(m, bz, jU, jT, aD)
	a = m.M
	if aC == 0 {
		goto G
	}
	jW = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < jW {
		goto G
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = jX
	if jX != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
G:
	jY = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < jY {
		goto a0
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = jZ
	if jZ != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
a0:
	j0 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < j0 {
		goto a1
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = j1
	if j1 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
a1:
	j2 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < j2 {
		goto a2
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = j3
	if j3 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
a2:
	if eR != 0 {
		goto dh
	}
	gn = 0
	j4 = gn
	j5 = gn
	j6 = gn
df:
	eS = 0
	j7 = m.G5
	U = l4
	V = l5
	W = l14
	X = l15
	Y = c
	Z = e
	aa = eS
	ab = j4
	ac = j7
	ad = j5
	ae = eS
	af = eS
	ag = j6
	ah = j7
	ai = 1471
	aj = eS
	ak = aA
	al = f
	am = d
	goto b
db:
	jJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if jJ == 0 {
		goto di
	}
	re = m.G13
	rf = *(*int32)(unsafe.Add(a, uint32(re)))
	rg = m.G5
	rh = m.Env.PyErr_GivenExceptionMatches(m, jJ, rf)
	a = m.M
	if rh == 0 {
		g4 = rg
		goto ar
	}
	m.Env.PyErr_Clear(m)
	a = m.M
di:
	ri = m.G5
	jK = Fn7565(m, gi)
	a = m.M
	if jK == 0 {
		g4 = ri
		goto ar
	}
	E = jK
	goto aY
dc:
	jN = m.Env.PyErr_Occurred(m)
	a = m.M
	if jN == 0 {
		goto dj
	}
	rl = m.G13
	rm = *(*int32)(unsafe.Add(a, uint32(rl)))
	rn = m.G5
	ro = m.Env.PyErr_GivenExceptionMatches(m, jN, rm)
	a = m.M
	if ro == 0 {
		g3 = rn
		goto as
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dj:
	rp = m.G5
	jO = Fn7565(m, gj)
	a = m.M
	if jO == 0 {
		g3 = rp
		goto as
	}
	aB = jO
	goto aZ
dd:
	gk = *(*int32)(unsafe.Add(a, uint32(E)+8))
	gl = *(*int32)(unsafe.Add(a, uint32(E)+12))
	jP = *(*int32)(unsafe.Add(a, uint32(gl)))
	if 1073741823 < jP {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(gl))) = jP + 1
dk:
	jQ = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < jQ {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(gk))) = jQ + 1
dl:
	jR = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < jR {
		goto a3
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = jS
	if jS != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
a3:
	bz = gk
	jT = 3
	aC = gl
	jU = b
	goto de
dh:
	j8 = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < j8 {
		goto a4
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(eR))) = j9
	if j9 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, eR)
	a = m.M
a4:
	ru = m.G21
	if aA != ru {
		h = aA
		g = l15
		goto f
	}
	rv = m.G22
	ka = *(*int32)(unsafe.Add(a, uint32(rv)))
	if 1073741823 < ka {
		goto dm
	}
	rw = m.G22
	*(*int32)(unsafe.Add(a, uint32(rw))) = ka + 1
dm:
	kb = *(*int32)(unsafe.Add(a, uint32(l15)))
	rx = m.G22
	ry = m.G21
	if 1073741823 < kb {
		h = ry
		g = rx
		goto f
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(l15))) = kc
	rz = m.G22
	rA = m.G21
	if kc != 0 {
		h = rA
		g = rz
		goto f
	}
	m.Env.X_Py_Dealloc(m, l15)
	a = m.M
	rB = m.G22
	rC = m.G21
	h = rC
	g = rB
	goto f
ci:
	aE = *(*int32)(unsafe.Add(a, uint32(b)))
	rI = m.G5
	ke = 0
	if aE != 0 {
		goto dn
	}
	eW = 1479
	eX = ke
	cC = rI
	eY = 0
H:
	o = l4
	p = l5
	q = l14
	r = g
	s = c
	t = e
	u = eW
	v = cC
	w = eX
	x = cC
	y = eY
	z = h
	A = f
	B = d
	goto a
dn:
	rJ = m.G5
	if aE == rJ {
		goto R
	}
	rK = m.G1
	rL = *(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[465])))
	rM = m.G5
	kf = 1481
	R = Fn7536(m, rL)
	a = m.M
	if R == 0 {
		eW = kf
		eX = ke
		cC = rM
		eY = aE
		goto H
	}
	rN = *(*int32)(unsafe.Add(a, uint32(R)+4))
	rO = m.G27
	if rN == rO {
		goto do
	}
	eT = 0
	kk = b + 4
	kl = -2147483647
	bA = R
dp:
	*(*int32)(unsafe.Add(a, uint32(b))) = eT
	gr = m.G1
	rP = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[476])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = rP
	rQ = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[467])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = rQ
	aF = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[468])))
	if aF == 0 {
		ks = eT
		kt = bA
		goto dq
	}
	km = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < km {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = km + 1
dr:
	cB = m.Env.PyObject_Vectorcall(m, bA, kk, kl, aF)
	a = m.M
	Fn7518(m, eT)
	a = m.M
	kn = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < kn {
		goto a5
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ko
	if ko != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
a5:
	kp = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < kp {
		goto a6
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = kq
	if kq != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
a6:
	if cB != 0 {
		goto ds
	}
	kr = 0
	ks = kr
	kt = kr
dq:
	eU = 0
	ku = m.G5
	U = l4
	V = l5
	W = l14
	X = g
	Y = c
	Z = e
	aa = eU
	ab = ks
	ac = ku
	ad = eU
	ae = eU
	af = kt
	ag = eU
	ah = ku
	ai = 1481
	aj = aE
	ak = h
	al = f
	am = d
	goto b
do:
	gp = *(*int32)(unsafe.Add(a, uint32(R)+8))
	gq = *(*int32)(unsafe.Add(a, uint32(R)+12))
	kg = *(*int32)(unsafe.Add(a, uint32(gq)))
	if 1073741823 < kg {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(gq))) = kg + 1
dt:
	kh = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < kh {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(gp))) = kh + 1
du:
	ki = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ki {
		goto a7
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = kj
	if kj != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
a7:
	eT = gq
	kk = b
	kl = 2
	bA = gp
	goto dp
ds:
	eV = 0
	Fn7596(m, cB, eV, eV)
	a = m.M
	kv = *(*int32)(unsafe.Add(a, uint32(cB)))
	rR = m.G5
	if 1073741823 < kv {
		eW = kf
		eX = eV
		cC = rR
		eY = aE
		goto H
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = kw
	kx = 1481
	gs = m.G5
	if kw == 0 {
		fa = cB
		fb = l14
		fc = g
		fd = c
		fe = e
		ff = kx
		fg = gs
		fh = gs
		fi = aE
		fj = h
		fk = f
		fl = d
		goto l
	}
	eW = kx
	eX = eV
	cC = gs
	eY = aE
	goto H
a8:
	o = l4
	p = l5
	q = l14
	r = g
	s = c
	t = e
	u = og
	v = e9
	w = oh
	x = e9
	y = e9
	z = h
	A = f
	B = d
	goto a
a9:
	og = 1484
	oh = 0
	e9 = of
	goto a8
I:
	dP = l4
	dQ = l5
	dR = l14
	dS = g
	dT = c
	dU = e
	dV = 0
	dW = cW
	dX = 0
	dY = l
	dZ = cW
	d0 = kN
	d1 = cW
	d2 = h
	d3 = f
	d4 = d
	goto Y
ba:
	gY = 0
	dh = l4
	di = l5
	dj = l14
	dk = g
	dl = c
	dm = e
	dn = gY
	do = e8
	dp = od
	dq = gY
	dr = gY
	ds = l
	dt = e8
	du = oe
	dv = e8
	dw = h
	dx = f
	dy = d
	goto X
bb:
	e8 = oc
	od = aH
	oe = 1488
	goto ba
m:
	sN = m.G22
	if l4 == sN {
		goto bc
	}
	sO = m.G21
	if l4 == sO {
		goto bc
	}
	sP = m.G5
	if l4 != sP {
		goto dv
	}
bc:
	sQ = m.G22
	lK = base.B2i32(l4 == sQ)
dw:
	if lK == 0 {
		goto c
	}
	lL = m.G1
	sS = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[457])))
	gC = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[472])))
	sT = *(*int32)(unsafe.Add(a, uint32(gC)+12))
	cK = m.Env.X_PyDict_GetItem_KnownHash(m, sS, gC, sT)
	a = m.M
	if cK == 0 {
		goto dx
	}
	lM = *(*int32)(unsafe.Add(a, uint32(cK)))
	if lM < 1073741824 {
		goto dy
	}
	if l4 != cK {
		goto J
	}
c:
	mk = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < mk {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = mk + 1
dz:
	ml = m.G1
	to = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[457])))
	gH = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[472])))
	tp = *(*int32)(unsafe.Add(a, uint32(gH)+12))
	cP = m.Env.X_PyDict_GetItem_KnownHash(m, to, gH, tp)
	a = m.M
	if cP == 0 {
		goto dA
	}
	mm = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < mm {
		aL = cP
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = mm + 1
	aL = cP
bd:
	mp = 0
	mq = Fn7738(m, l5, aL)
	a = m.M
	mr = 1501
	tv = m.G5
	if mp <= mq {
		goto dB
	}
	bW = l5
	bX = i
	bY = g
	bZ = c
	b0 = e
	b1 = l5
	b2 = mp
	b3 = aL
	O = tv
	b4 = mr
	b5 = h
	b6 = f
	b7 = d
	goto k
n:
	lF = *(*int32)(unsafe.Add(a, uint32(l36)))
	if 1073741823 < lF {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(l36))) = lF + 1
dC:
	lG = *(*int32)(unsafe.Add(a, uint32(l14)))
	if 1073741823 < lG {
		i = l36
		goto m
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(l14))) = lH
	if lH != 0 {
		i = l36
		goto m
	}
	m.Env.X_Py_Dealloc(m, l14)
	a = m.M
	i = l36
	goto m
be:
	og = 1491
	oh = lD
	e9 = lE
	goto a8
bf:
	lD = 0
	lE = lC
	goto be
h:
	i = l14
	goto m
cj:
	kA = m.Env.PyErr_Occurred(m)
	a = m.M
	if kA == 0 {
		goto dD
	}
	rV = m.G13
	rW = *(*int32)(unsafe.Add(a, uint32(rV)))
	rX = m.G5
	rY = m.Env.PyErr_GivenExceptionMatches(m, kA, rW)
	a = m.M
	if rY == 0 {
		of = rX
		goto a9
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dD:
	rZ = m.G5
	kB = Fn7565(m, gt)
	a = m.M
	if kB == 0 {
		of = rZ
		goto a9
	}
	l = kB
	goto S
cm:
	kR = m.G5
	si = Fn7578(m, F, kR, b)
	a = m.M
	kS = 0
	*(*uint8)(unsafe.Add(a, uint32(F)+60)) = uint8(kS)
	bB = *(*int32)(unsafe.Add(a, uint32(b)))
	if bB != 0 {
		goto dE
	}
	gZ = F
	cV = kR
	g0 = kS
	g1 = 1487
	goto V
t:
	kN = 1487
	kO = m.G1
	Fn7562(m, kO+34133, kN, kO+2283)
	a = m.M
	kP = *(*int32)(unsafe.Add(a, uint32(cG)))
	sf = m.G5
	if 1073741823 < kP {
		cW = sf
		goto I
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = kQ
	sg = m.G5
	if kQ != 0 {
		cW = sg
		goto I
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
	sh = m.G5
	cW = sh
	goto I
T:
	r2 = *(*int32)(unsafe.Add(a, uint32(eZ)+152))
	kG = m.T0[r2].(func(*base.Module, int32, int32) int32)(m, eZ, 0)
	a = m.M
	if kG != 0 {
		aG = kG
		goto ck
	}
	kH = m.G5
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	if 1073741823 < kI {
		cG = kH
		goto t
	}
	kJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(kJ))) = kI + 1
	cG = kJ
	goto t
dE:
	kT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < kT {
		goto bg
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = kU
	if kU != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bg:
	sj = m.G1
	sk = *(*int32)(unsafe.Add(a, uint32(sj)+uint32(_consts[477])))
	sl = m.G5
	S = m.Env.PyUnicode_Join(m, sk, bB)
	a = m.M
	if S == 0 {
		e8 = sl
		od = bB
		oe = 1487
		goto ba
	}
	kV = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < kV {
		goto bh
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = kW
	if kW != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
bh:
	kX = m.G1
	sm = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[478])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = sm
	sn = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[479])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = sn
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = S
	kY = *(*int32)(unsafe.Add(a, uint32(S)+16))
	so = *(*int32)(unsafe.Add(a, uint32(S)+8))
	sp = m.G5
	aH = Fn7753(m, b+148, so+123, kY<<25>>31+int32(uint32(kY)>>2)&7)
	a = m.M
	if aH == 0 {
		gZ = S
		cV = sp
		g0 = 0
		g1 = 1485
		goto V
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < kZ {
		goto bi
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = k0
	if k0 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bi:
	k1 = m.G1
	sq = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[457])))
	gv = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[459])))
	sr = *(*int32)(unsafe.Add(a, uint32(gv)+12))
	cH = m.Env.X_PyDict_GetItem_KnownHash(m, sq, gv, sr)
	a = m.M
	if cH == 0 {
		goto dF
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < k2 {
		aI = cH
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = k2 + 1
	aI = cH
bj:
	sx = *(*int32)(unsafe.Add(a, uint32(l)+4))
	sy = m.G27
	if sx == sy {
		goto dG
	}
	k9 = b | 4
	aJ = 0
	bC = l
	la = -2147483646
dH:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ
	lb = m.G1
	sz = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[470])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = sz
	aK = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[471])))
	if aK == 0 {
		ln = aI
		lo = aH
		lp = aJ
		lq = bC
		goto dI
	}
	lc = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < lc {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = lc + 1
dJ:
	e0 = m.Env.PyObject_Vectorcall(m, bC, k9, la, aK)
	a = m.M
	if aJ == 0 {
		goto K
	}
	ld = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ld {
		goto K
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = le
	if le != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
K:
	lf = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < lf {
		goto bk
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = lg
	if lg != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bk:
	lh = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < lh {
		goto bl
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = li
	if li != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bl:
	lj = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < lj {
		goto bm
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = lk
	if lk != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bm:
	ll = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < ll {
		goto bn
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = lm
	if lm != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
bn:
	if e0 != 0 {
		goto dK
	}
	e1 = 0
	ln = e1
	lo = e1
	lp = e1
	lq = e1
dI:
	lr = 0
	gy = m.G5
	U = l4
	V = l5
	W = l14
	X = g
	Y = c
	Z = e
	aa = lr
	ab = ln
	ac = gy
	ad = lo
	ae = lr
	af = lp
	ag = lq
	ah = gy
	ai = 1484
	aj = gy
	ak = h
	al = f
	am = d
	goto b
dF:
	k3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k3 == 0 {
		goto dL
	}
	ss = m.G13
	st = *(*int32)(unsafe.Add(a, uint32(ss)))
	su = m.G5
	sv = m.Env.PyErr_GivenExceptionMatches(m, k3, st)
	a = m.M
	if sv == 0 {
		oc = su
		goto bb
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dL:
	sw = m.G5
	k4 = Fn7565(m, gv)
	a = m.M
	if k4 == 0 {
		oc = sw
		goto bb
	}
	aI = k4
	goto bj
dG:
	gw = *(*int32)(unsafe.Add(a, uint32(l)+8))
	gx = *(*int32)(unsafe.Add(a, uint32(l)+12))
	k5 = *(*int32)(unsafe.Add(a, uint32(gx)))
	if 1073741823 < k5 {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(gx))) = k5 + 1
dM:
	k6 = *(*int32)(unsafe.Add(a, uint32(gw)))
	if 1073741823 < k6 {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(gw))) = k6 + 1
dN:
	k7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < k7 {
		goto bo
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = k8
	if k8 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bo:
	k9 = b
	aJ = gx
	bC = gw
	la = 3
	goto dH
dK:
	ls = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < ls {
		goto bp
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(e0))) = lt
	if lt != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, e0)
	a = m.M
bp:
	sA = m.G22
	if l14 == sA {
		goto bq
	}
	sB = m.G21
	if l14 == sB {
		goto bq
	}
	sC = m.G5
	if l14 != sC {
		goto dO
	}
bq:
	sD = m.G22
	lw = base.B2i32(l14 == sD)
dP:
	if lw == 0 {
		goto n
	}
	lx = m.G1
	sF = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[457])))
	gz = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[472])))
	sG = *(*int32)(unsafe.Add(a, uint32(gz)+12))
	cI = m.Env.X_PyDict_GetItem_KnownHash(m, sF, gz, sG)
	a = m.M
	if cI == 0 {
		goto dQ
	}
	ly = *(*int32)(unsafe.Add(a, uint32(cI)))
	if ly < 1073741824 {
		goto dR
	}
	if l14 == cI {
		goto n
	}
	goto h
dO:
	lu = 0
	lv = m.Env.PyObject_IsTrue(m, l14)
	a = m.M
	sE = m.G5
	if lv < lu {
		lD = lu
		lE = sE
		goto be
	}
	lw = lv
	goto dP
br:
	if 1073741823 < gB {
		goto bs
	}
	lB = gB + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = lB
	if lB != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
	if l14 == cJ {
		goto n
	}
	goto h
dQ:
	lA = m.Env.PyErr_Occurred(m)
	a = m.M
	if lA == 0 {
		goto dS
	}
	sH = m.G13
	sI = *(*int32)(unsafe.Add(a, uint32(sH)))
	sJ = m.G5
	sK = m.Env.PyErr_GivenExceptionMatches(m, lA, sI)
	a = m.M
	if sK == 0 {
		lC = sJ
		goto bf
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dS:
	sL = m.G5
	gA = Fn7565(m, gz)
	a = m.M
	if gA == 0 {
		lC = sL
		goto bf
	}
	sM = *(*int32)(unsafe.Add(a, uint32(gA)))
	cJ = gA
	gB = sM
	goto br
dR:
	lz = ly + 1
	*(*int32)(unsafe.Add(a, uint32(cI))) = lz
	cJ = cI
	gB = lz
	goto br
bs:
	if l14 == cJ {
		goto n
	}
	goto h
e:
	o = l4
	p = l5
	q = i
	r = g
	s = c
	t = e
	u = bH
	v = T
	w = bI
	x = T
	y = T
	z = h
	A = f
	B = d
	goto a
dv:
	lI = 0
	lJ = m.Env.PyObject_IsTrue(m, l4)
	a = m.M
	sR = m.G5
	if lI <= lJ {
		lK = lJ
		goto dw
	}
	bH = 1495
	bI = lI
	T = sR
	goto e
bt:
	bH = 1496
	bI = 0
	T = ob
	goto e
bu:
	bH = 1497
	bI = 0
	T = oa
	goto e
bv:
	bK = l5
	bL = i
	bM = g
	bN = c
	bO = e
	bP = G
	bQ = 0
	bR = n9
	bS = 1497
	bT = h
	bU = f
	bV = d
	goto d
J:
	lQ = m.G1
	s0 = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[457])))
	gF = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[480])))
	s1 = *(*int32)(unsafe.Add(a, uint32(gF)+12))
	cM = m.Env.X_PyDict_GetItem_KnownHash(m, s0, gF, s1)
	a = m.M
	if cM == 0 {
		goto dT
	}
	lR = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < lR {
		G = cM
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = lR + 1
	G = cM
bw:
	lU = m.G1
	s7 = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[457])))
	gG = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[481])))
	s8 = *(*int32)(unsafe.Add(a, uint32(gG)+12))
	cN = m.Env.X_PyDict_GetItem_KnownHash(m, s7, gG, s8)
	a = m.M
	if cN == 0 {
		goto dU
	}
	lV = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < lV {
		J = cN
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = lV + 1
	J = cN
bx:
	te = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	tf = int32(*(*uint8)(unsafe.Add(a, uint32(te)+87)))
	if tf&16 != 0 {
		goto by
	}
	tg = m.Env.PyObject_IsInstance(m, l4, G)
	a = m.M
	if tg != 0 {
		goto by
	}
	th = m.Env.PyObject_IsInstance(m, l4, J)
	a = m.M
	lY = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < lY {
		goto bz
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = lZ
	if lZ != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bz:
	ma = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ma {
		goto bA
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = mb
	if mb != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bA:
	if th != 0 {
		goto c
	}
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = e2
	ti = m.G1
	tj = *(*int32)(unsafe.Add(a, uint32(ti)+uint32(_consts[482])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = tj
	tk = m.G10
	tl = *(*int32)(unsafe.Add(a, uint32(tk)))
	cO = Fn7547(m, tl, b+4, -2147483647, e2)
	a = m.M
	tm = m.G5
	mc = 1499
	if cO == e2 {
		bH = mc
		bI = e2
		T = tm
		goto e
	}
	e3 = 0
	Fn7596(m, cO, e3, e3)
	a = m.M
	md = *(*int32)(unsafe.Add(a, uint32(cO)))
	tn = m.G5
	if 1073741823 < md {
		bH = mc
		bI = e3
		T = tn
		goto e
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = me
	mf = 1499
	e4 = m.G5
	if me == 0 {
		fa = cO
		fb = i
		fc = g
		fd = c
		fe = e
		ff = mf
		fg = e4
		fh = e4
		fi = e4
		fj = h
		fk = f
		fl = d
		goto l
	}
	bH = mf
	bI = e3
	T = e4
	goto e
bB:
	if 1073741823 < gE {
		goto bC
	}
	lP = gE + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = lP
	if lP != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
	if l4 != cL {
		goto J
	}
	goto c
dx:
	lO = m.Env.PyErr_Occurred(m)
	a = m.M
	if lO == 0 {
		goto dV
	}
	sU = m.G13
	sV = *(*int32)(unsafe.Add(a, uint32(sU)))
	sW = m.G5
	sX = m.Env.PyErr_GivenExceptionMatches(m, lO, sV)
	a = m.M
	if sX == 0 {
		ob = sW
		goto bt
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dV:
	sY = m.G5
	gD = Fn7565(m, gC)
	a = m.M
	if gD == 0 {
		ob = sY
		goto bt
	}
	sZ = *(*int32)(unsafe.Add(a, uint32(gD)))
	cL = gD
	gE = sZ
	goto bB
dy:
	lN = lM + 1
	*(*int32)(unsafe.Add(a, uint32(cK))) = lN
	cL = cK
	gE = lN
	goto bB
bC:
	if l4 == cL {
		goto c
	}
	goto J
dT:
	lS = m.Env.PyErr_Occurred(m)
	a = m.M
	if lS == 0 {
		goto dW
	}
	s2 = m.G13
	s3 = *(*int32)(unsafe.Add(a, uint32(s2)))
	s4 = m.G5
	s5 = m.Env.PyErr_GivenExceptionMatches(m, lS, s3)
	a = m.M
	if s5 == 0 {
		oa = s4
		goto bu
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dW:
	s6 = m.G5
	lT = Fn7565(m, gF)
	a = m.M
	if lT == 0 {
		oa = s6
		goto bu
	}
	G = lT
	goto bw
dU:
	lW = m.Env.PyErr_Occurred(m)
	a = m.M
	if lW == 0 {
		goto dX
	}
	s9 = m.G13
	ta = *(*int32)(unsafe.Add(a, uint32(s9)))
	tb = m.G5
	tc = m.Env.PyErr_GivenExceptionMatches(m, lW, ta)
	a = m.M
	if tc == 0 {
		n9 = tb
		goto bv
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dX:
	td = m.G5
	lX = Fn7565(m, gG)
	a = m.M
	if lX == 0 {
		n9 = td
		goto bv
	}
	J = lX
	goto bx
by:
	mg = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < mg {
		goto bD
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = mh
	if mh != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bD:
	mi = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < mi {
		goto c
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = mj
	if mj != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto c
bE:
	bK = l5
	bL = i
	bM = g
	bN = c
	bO = e
	bP = l5
	bQ = n6
	bR = n7
	bS = n8
	bT = h
	bU = f
	bV = d
	goto d
bF:
	n6 = 0
	n7 = n5
	n8 = 1501
	goto bE
dA:
	mn = m.Env.PyErr_Occurred(m)
	a = m.M
	if mn == 0 {
		goto dY
	}
	tq = m.G13
	tr = *(*int32)(unsafe.Add(a, uint32(tq)))
	ts = m.G5
	tt = m.Env.PyErr_GivenExceptionMatches(m, mn, tr)
	a = m.M
	if tt == 0 {
		n5 = ts
		goto bF
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dY:
	tu = m.G5
	mo = Fn7565(m, gH)
	a = m.M
	if mo == 0 {
		n5 = tu
		goto bF
	}
	aL = mo
	goto bd
dB:
	ms = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ms {
		goto bG
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = mt
	if mt != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bG:
	if mq != 0 {
		goto dZ
	}
	mu = 0
	mv = m.G5
	mw = Fn7738(m, l5, mv)
	a = m.M
	if mw < mu {
		n6 = mu
		n7 = mv
		n8 = mr
		goto bE
	}
	mx = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < mx {
		goto bH
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = my
	if my != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, l5)
	a = m.M
bH:
	if mw != 0 {
		goto o
	}
	n = l5
p:
	mE = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < mE {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = mE + 1
d0:
	mF = m.G1
	ty = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[457])))
	gI = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[472])))
	tz = *(*int32)(unsafe.Add(a, uint32(gI)+12))
	cQ = m.Env.X_PyDict_GetItem_KnownHash(m, ty, gI, tz)
	a = m.M
	if cQ == 0 {
		goto d1
	}
	mG = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < mG {
		aM = cQ
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = mG + 1
	aM = cQ
bI:
	mJ = 0
	mK = Fn7738(m, l4, aM)
	a = m.M
	mL = 1504
	tF = m.G5
	if mJ <= mK {
		goto d2
	}
	bW = n
	bX = i
	bY = g
	bZ = c
	b0 = e
	b1 = l4
	b2 = mJ
	b3 = aM
	O = tF
	b4 = mL
	b5 = h
	b6 = f
	b7 = d
	goto k
o:
	tw = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	tx = int32(*(*uint8)(unsafe.Add(a, uint32(tw)+87)))
	if tx&16 != 0 {
		goto d3
	}
	n = l5
	goto p
dZ:
	mz = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < mz {
		goto o
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = mA
	if mA != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l5)
	a = m.M
	goto o
d3:
	mB = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < mB {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = mB + 1
d4:
	mC = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < mC {
		n = l2
		goto p
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = mD
	if mD != 0 {
		n = l2
		goto p
	}
	m.Env.X_Py_Dealloc(m, l5)
	a = m.M
	n = l2
	goto p
bJ:
	bK = n
	bL = i
	bM = g
	bN = c
	bO = e
	bP = l4
	bQ = n2
	bR = n3
	bS = n4
	bT = h
	bU = f
	bV = d
	goto d
bK:
	n2 = 0
	n3 = n1
	n4 = 1504
	goto bJ
d1:
	mH = m.Env.PyErr_Occurred(m)
	a = m.M
	if mH == 0 {
		goto d5
	}
	tA = m.G13
	tB = *(*int32)(unsafe.Add(a, uint32(tA)))
	tC = m.G5
	tD = m.Env.PyErr_GivenExceptionMatches(m, mH, tB)
	a = m.M
	if tD == 0 {
		n1 = tC
		goto bK
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d5:
	tE = m.G5
	mI = Fn7565(m, gI)
	a = m.M
	if mI == 0 {
		n1 = tE
		goto bK
	}
	aM = mI
	goto bI
d2:
	mM = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < mM {
		goto bL
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = mN
	if mN != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bL:
	if mK != 0 {
		goto d6
	}
	mO = 0
	mP = m.G5
	mQ = Fn7738(m, l4, mP)
	a = m.M
	if mQ < mO {
		n2 = mO
		n3 = mP
		n4 = mL
		goto bJ
	}
	mR = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < mR {
		goto bM
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(l4))) = mS
	if mS != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, l4)
	a = m.M
bM:
	if mQ != 0 {
		goto q
	}
	K = l4
L:
	tG = m.G1
	tH = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[376])))
	tI = m.Env.PyDict_Pop(m, l36, tH, b)
	a = m.M
	if tI != 0 {
		goto d7
	}
	tJ = m.G5
	mY = *(*int32)(unsafe.Add(a, uint32(tJ)))
	if 1073741823 < mY {
		goto d8
	}
	tK = m.G5
	*(*int32)(unsafe.Add(a, uint32(tK))) = mY + 1
d8:
	tL = m.G5
	bF = tL
bN:
	nt = m.G1
	t6 = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[457])))
	gP = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[483])))
	t7 = *(*int32)(unsafe.Add(a, uint32(gP)+12))
	cT = m.Env.X_PyDict_GetItem_KnownHash(m, t6, gP, t7)
	a = m.M
	if cT == 0 {
		goto d9
	}
	nu = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < nu {
		L = cT
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = nu + 1
	L = cT
bO:
	ud = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(ud)+uint32(_consts[245])))
	ue = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ny = *(*int32)(unsafe.Add(a, uint32(ue)+72))
	if ny == 0 {
		goto ea
	}
	uf = m.T0[ny].(func(*base.Module, int32, int32) int32)(m, L, nx)
	a = m.M
	N = uf
eb:
	gQ = m.G5
	if N != 0 {
		goto ec
	}
	gR = 0
	dh = K
	di = n
	dj = i
	dk = g
	dl = c
	dm = e
	dn = gR
	do = gQ
	dp = L
	dq = bF
	dr = gR
	ds = gR
	dt = gQ
	du = 1515
	dv = gQ
	dw = h
	dx = f
	dy = d
	goto X
q:
	mV = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < mV {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = mV + 1
ed:
	mW = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < mW {
		K = l2
		goto L
	}
	mX = mW + -1
	*(*int32)(unsafe.Add(a, uint32(l4))) = mX
	if mX != 0 {
		K = l2
		goto L
	}
	m.Env.X_Py_Dealloc(m, l4)
	a = m.M
	K = l2
	goto L
d6:
	mT = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < mT {
		goto q
	}
	mU = mT + -1
	*(*int32)(unsafe.Add(a, uint32(l4))) = mU
	if mU != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l4)
	a = m.M
	goto q
M:
	o = K
	p = n
	q = i
	r = g
	s = c
	t = e
	u = gW
	v = cU
	w = gX
	x = cU
	y = cU
	z = h
	A = f
	B = d
	goto a
bP:
	gW = 1509
	gX = bD
	cU = n0
	goto M
bQ:
	fG = K
	fH = n
	fI = i
	fJ = g
	fK = c
	fL = e
	fM = H
	fN = e7
	fO = bD
	fP = e7
	fQ = 1511
	fR = e7
	fS = h
	fT = f
	fU = d
	goto cp
bR:
	U = K
	V = n
	W = i
	X = g
	Y = c
	Z = e
	aa = nT
	ab = nU
	ac = e6
	ad = nV
	ae = nW
	af = nX
	ag = nY
	ah = e6
	ai = nZ
	aj = e6
	ak = h
	al = f
	am = d
	goto b
d7:
	bD = *(*int32)(unsafe.Add(a, uint32(b)))
	tM = m.G5
	if bD == 0 {
		gW = 1507
		gX = 0
		cU = tM
		goto M
	}
	mZ = m.G5
	if bD == mZ {
		bF = mZ
		goto bN
	}
	m0 = m.G1
	tN = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[457])))
	gJ = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[458])))
	tO = *(*int32)(unsafe.Add(a, uint32(gJ)+12))
	cR = m.Env.X_PyDict_GetItem_KnownHash(m, tN, gJ, tO)
	a = m.M
	if cR == 0 {
		goto ee
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < m1 {
		H = cR
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = m1 + 1
	H = cR
bS:
	m4 = m.G1
	tU = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[457])))
	gK = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[459])))
	tV = *(*int32)(unsafe.Add(a, uint32(gK)+12))
	cS = m.Env.X_PyDict_GetItem_KnownHash(m, tU, gK, tV)
	a = m.M
	if cS == 0 {
		goto ef
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < m5 {
		aN = cS
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = m5 + 1
	aN = cS
bT:
	t1 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	t2 = m.G27
	if t1 == t2 {
		goto eg
	}
	nc = -2147483646
	bE = H
	nd = b | 4
	aO = 0
eh:
	*(*int32)(unsafe.Add(a, uint32(b))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aN
	gN = m.G1
	t3 = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[484])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t3
	t4 = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[470])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t4
	aP = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[471])))
	if aP == 0 {
		nn = bE
		no = aN
		np = aO
		goto ei
	}
	ne = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ne {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = ne + 1
ej:
	e5 = m.Env.PyObject_Vectorcall(m, bE, nd, nc, aP)
	a = m.M
	if aO == 0 {
		goto N
	}
	nf = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < nf {
		goto N
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ng
	if ng != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
N:
	nh = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < nh {
		goto bU
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ni
	if ni != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bU:
	nj = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < nj {
		goto bV
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = nk
	if nk != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bV:
	nl = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < nl {
		goto bW
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = nm
	if nm != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
bW:
	if e5 != 0 {
		goto ek
	}
	gO = 0
	nn = gO
	no = gO
	np = gO
ei:
	t5 = m.G5
	nq = 0
	nT = nn
	nU = no
	nV = nq
	nW = bD
	nX = nq
	nY = np
	nZ = 1509
	e6 = t5
	goto bR
ee:
	m2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if m2 == 0 {
		goto el
	}
	tP = m.G13
	tQ = *(*int32)(unsafe.Add(a, uint32(tP)))
	tR = m.G5
	tS = m.Env.PyErr_GivenExceptionMatches(m, m2, tQ)
	a = m.M
	if tS == 0 {
		n0 = tR
		goto bP
	}
	m.Env.PyErr_Clear(m)
	a = m.M
el:
	tT = m.G5
	m3 = Fn7565(m, gJ)
	a = m.M
	if m3 == 0 {
		n0 = tT
		goto bP
	}
	H = m3
	goto bS
ef:
	m6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if m6 == 0 {
		goto em
	}
	tW = m.G13
	tX = *(*int32)(unsafe.Add(a, uint32(tW)))
	tY = m.G5
	tZ = m.Env.PyErr_GivenExceptionMatches(m, m6, tX)
	a = m.M
	if tZ == 0 {
		e7 = tY
		goto bQ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
em:
	t0 = m.G5
	m7 = Fn7565(m, gK)
	a = m.M
	if m7 == 0 {
		e7 = t0
		goto bQ
	}
	aN = m7
	goto bT
eg:
	gL = *(*int32)(unsafe.Add(a, uint32(H)+8))
	gM = *(*int32)(unsafe.Add(a, uint32(H)+12))
	m8 = *(*int32)(unsafe.Add(a, uint32(gM)))
	if 1073741823 < m8 {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(gM))) = m8 + 1
en:
	m9 = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < m9 {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(gL))) = m9 + 1
eo:
	na = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < na {
		goto bX
	}
	nb = na + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = nb
	if nb != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bX:
	nc = 3
	bE = gL
	nd = b
	aO = gM
	goto eh
ek:
	nr = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < nr {
		goto bY
	}
	ns = nr + -1
	*(*int32)(unsafe.Add(a, uint32(e5))) = ns
	if ns != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, e5)
	a = m.M
bY:
	bF = bD
	goto bN
bZ:
	gW = 1515
	gX = bF
	cU = nS
	goto M
d9:
	nv = m.Env.PyErr_Occurred(m)
	a = m.M
	if nv == 0 {
		goto ep
	}
	t8 = m.G13
	t9 = *(*int32)(unsafe.Add(a, uint32(t8)))
	ua = m.G5
	ub = m.Env.PyErr_GivenExceptionMatches(m, nv, t9)
	a = m.M
	if ub == 0 {
		nS = ua
		goto bZ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ep:
	uc = m.G5
	nw = Fn7565(m, gP)
	a = m.M
	if nw == 0 {
		nS = uc
		goto bZ
	}
	L = nw
	goto bO
ea:
	ug = m.Env.PyObject_GetAttr(m, L, nx)
	a = m.M
	N = ug
	goto eb
ec:
	nz = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < nz {
		goto b0
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = nA
	if nA != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
b0:
	uh = *(*int32)(unsafe.Add(a, uint32(N)+4))
	ui = m.G27
	if uh == ui {
		goto eq
	}
	nF = b | 4
	aQ = 0
	bG = N
	nG = -2147483647
er:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l35
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l34
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l31
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l30
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l29
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l28
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l27
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l26
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l25
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l24
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l22
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l23
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l20
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l19
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l18
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l17
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l16
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l21
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l13
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l12
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l11
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l10
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l9
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l8
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = aQ
	uj = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[485])))
	if aR == 0 {
		nQ = aQ
		nR = bG
		goto es
	}
	nH = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < nH {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = nH + 1
et:
	nI = m.Env.PyObject_Vectorcall(m, bG, nF, nG, aR)
	a = m.M
	if aQ == 0 {
		goto O
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < nJ {
		goto O
	}
	nK = nJ + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = nK
	if nK != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
O:
	nL = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < nL {
		goto b1
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = nM
	if nM != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
b1:
	nN = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < nN {
		goto b2
	}
	nO = nN + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = nO
	if nO != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
b2:
	if nI != 0 {
		goto eu
	}
	nP = 0
	nQ = nP
	nR = nP
es:
	uk = m.G5
	gU = 0
	nT = nQ
	nU = nR
	nV = gU
	nW = bF
	nX = gU
	nY = gU
	nZ = 1515
	e6 = uk
	goto bR
eq:
	gS = *(*int32)(unsafe.Add(a, uint32(N)+8))
	gT = *(*int32)(unsafe.Add(a, uint32(N)+12))
	nB = *(*int32)(unsafe.Add(a, uint32(gT)))
	if 1073741823 < nB {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(gT))) = nB + 1
ev:
	nC = *(*int32)(unsafe.Add(a, uint32(gS)))
	if 1073741823 < nC {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(gS))) = nC + 1
ew:
	nD = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < nD {
		goto b3
	}
	nE = nD + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = nE
	if nE != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
b3:
	nF = b
	aQ = gT
	bG = gS
	nG = 2
	goto er
eu:
	gV = m.G5
	ex = K
	ey = n
	ez = i
	eA = g
	eB = c
	eC = e
	eD = gV
	eE = nI
	eF = bF
	eG = gV
	eH = gV
	eI = h
	eJ = f
	eK = d
	goto Z
cq:
	ot = os + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = ot
	fm = 0
	ou = m.G5
	if ot != 0 {
		aT = l4
		aU = bW
		aV = bX
		aW = bY
		aX = bZ
		aY = b0
		aZ = fm
		a0 = ou
		a1 = fm
		a2 = b2
		a3 = b3
		a4 = O
		a5 = b4
		a6 = O
		a7 = b5
		a8 = b6
		a9 = b7
		goto g
	}
	oL = l4
	oM = bW
	oN = bX
	oO = bY
	oP = bZ
	oQ = b0
	oR = fm
	oS = ou
	oT = b1
	oU = fm
	oV = b2
	oW = b3
	oX = O
	oY = b4
	oZ = O
	o0 = b5
	o1 = b6
	o2 = b7
	goto cn
}
func Fn8277(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var mK, b, dY, mL, cF, fA, dZ, fB, d0, fC, d1, fD, d2, fE, mM, mN int32
	var d3, fF, d4, fG, d5, fH, d6, fI, cG, mO, mP, mQ, mR, mS, fJ, fK int32
	var d7, fL, d8, mT, fM, fN, d9, bq, br, mU, mV, mW, mX, fO, fP, t int32
	var p, n, fQ, ea, mY, mZ, fR, m0, bs, m1, m2, bO, fS, bt, fT, fU int32
	var d, fV, fW, fX, eb, m3, m4, fY, m5, bu, fZ, f0, f1, m6, m7, bP int32
	var f2, f3, f4, aq, f5, bv, f6, f7, g, f8, f9, ga, gb, m8, ec, m9 int32
	var c, cH, gc, gd, bQ, na, nb, nc, ge, gf, nd, ed, ne, cI, cJ, gg int32
	var gh, bR, gi, gj, gk, bS, gl, gm, nf, ee, ng, l, cK, gn, gp, nh int32
	var bT, ef, gq, gr, ni, nj, nk, nl, gs, gt, nm, bU, nn, eg, gu, gv int32
	var gw, no, np, eh, bV, gx, gy, ei, ej, gz, gA, aM, cL, cM, nq, I int32
	var nr, bw, gB, gC, ns, aN, nt, nu, ek, nv, gD, nw, nx, ny, nz, nA int32
	var nB, nC, nD, nE, nF, nG, cN, nH, gE, gF, nI, nJ, gG, cO, gH, gI int32
	var nK, bx, gJ, gK, gL, gM, gN, e, f, cP, nL, nM, gO, nN, gP, nO int32
	var gQ, nP, nQ, aO, gR, nR, nS, nT, gS, gT, el, gU, gV, gW, nU, nV int32
	var bW, bX, gX, gY, em, en, gZ, g0, cQ, ay, aP, cR, am, g1, g2, g3 int32
	var g4, cS, nW, nX, nY, nZ, g5, g6, g7, g8, g9, n0, cT, n1, cU, n2 int32
	var n3, s, n4, ha, n5, hb, n6, hc, n7, n8, ad, cV, eo, n9, hd, oa int32
	var ob, oc, od, oe, of, og, oh, oi, oj, ok, cW, cX, ol, om, ep, he int32
	var hf, hg, on, oo, bY, eq, hh, hi, hj, op, oq, an, hk, hl, hm, hn int32
	var or, os, ot, ou, ho, hp, cY, hq, hr, hs, ht, hu, hv, hw, hx, hy int32
	var ai, by, hz, er, ov, ow, hA, hB, cZ, aQ, h, i, hC, ox, oy, bZ int32
	var hD, oz, hE, oA, hF, oB, oC, ar, es, hG, hH, hI, oD, oE, et, eu int32
	var hJ, hK, hL, hM, b0, hN, ev, hO, b1, hP, hQ, hR, oF, oG, c0, hS int32
	var hT, hU, hV, hW, hX, hY, hZ, oH, oI, h0, j, h1, h2, h3, oJ, oK int32
	var h4, h5, oL, oM, h6, h7, oN, oO, oP, oQ, h8, oR, oS, h9, ia, oT int32
	var oU, oV, oW, ib, ic, oX, oY, id, q, ie, ig, ew, ih, ae, oZ, o0 int32
	var ii, o1, ij, o2, o3, aj, o4, o5, o6, o7, ik, il, im, in, io, o8 int32
	var ip, o9, iq, pa, pb, as, ir, pc, pd, is, pe, pf, pg, at, it, iu int32
	var ph, iv, pi, iw, pj, pk, r, ix, iy, pl, pm, pn, po, iz, iA, iB int32
	var pp, pq, pr, ps, iC, iD, iE, ex, pt, pu, pv, pw, b2, c1, iF, iG int32
	var iH, au, px, py, pz, pA, iI, iJ, iK, iL, iM, iN, iO, iP, J, o int32
	var pB, pC, pD, pE, pF, pG, iQ, pH, pI, iR, c2, iS, iT, iU, iV, k int32
	var b3, pJ, iW, pK, pL, iX, c3, iY, iZ, i0, pM, ey, pN, pO, az, pP int32
	var i1, pQ, i2, pR, pS, av, i3, i4, pT, pU, ez, eA, i5, i6, i7, i8 int32
	var i9, b4, eB, ja, aA, jb, jc, pV, jd, pW, je, pX, pY, aR, jf, jg int32
	var jh, c4, ji, jj, aB, c5, pZ, p0, Q, c6, p1, p2, ao, p3, p4, c7 int32
	var p5, p6, eC, p7, eD, eE, jk, jl, jm, eF, p8, p9, qa, aC, qb, qc int32
	var jn, qd, qe, jo, jp, jq, jr, js, jt, qf, qg, eG, eH, ju, jv, jw int32
	var jx, eI, jy, b5, jz, qh, ak, eJ, jA, jB, jC, jD, jE, jF, jG, jH int32
	var qi, qj, eK, b6, jI, jJ, eL, eM, eN, jK, jL, c8, b7, c9, qk, da int32
	var eO, jM, jN, jO, jP, jQ, db, jR, ql, qm, af, qn, qo, aw, dc, jS int32
	var qp, qq, eP, dd, qr, aD, qs, jT, qt, qu, b8, jU, jV, jW, jX, qv int32
	var qw, eQ, eR, jY, jZ, j0, j1, j2, j3, b9, qx, R, qy, j4, j5, j6 int32
	var j7, j8, j9, ka, qz, qA, ca, cb, kb, kc, eS, eT, kd, ke, de, df int32
	var aS, cc, dg, kf, kg, kh, ki, kj, kk, qB, kl, qC, qD, qE, qF, qG int32
	var qH, qI, qJ, qK, qL, qM, ah, km, kn, qN, qO, qP, ko, kp, kq, kr int32
	var ks, qQ, qR, qS, cd, eU, kt, ku, kv, kw, dh, kx, ky, kz, ax, kA int32
	var eV, eW, al, di, qT, qU, qV, kB, qW, qX, qY, qZ, kC, kD, kE, aT int32
	var aU, kF, kG, kH, kI, kJ, eX, eY, kK, kL, kM, kN, eZ, ce, cf, cg int32
	var ch, ci, cj, ck, cl, cm, cn, co, cp, kO, kP, kQ, kR, kS, kT, kU int32
	var kV, kW, kX, kY, kZ, k0, k1, aV, aW, aX, aY, aZ, a0, a1, a2, a3 int32
	var a4, a5, a6, a7, a8, a9, k2, k3, e0, k4, e1, q0, k5, q1, k6, q2 int32
	var q3, S, e2, q4, e3, q5, k7, k8, q6, q7, q8, q9, ra, rb, rc, rd int32
	var re, rf, rg, dj, rh, e4, ri, e5, dk, k9, ap, e6, la, rj, rk, lb int32
	var lc, rl, rm, rn, ld, le, lf, lg, cq, e7, e8, lh, li, lj, lk, ro int32
	var rp, cr, ll, lm, rq, e9, fa, ln, rr, lo, lp, lq, u, dl, dm, dn int32
	var do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD int32
	var dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, lr, fb, fc, fd, fe, ff int32
	var fg, fh, fi, fj, ls, lt, lu, lv, lw, lx, ly, lz, lA, lB, lC, lD int32
	var lE, lF, lG, lH, lI, lJ, lK, fk, fl, fm, ba, bb, bc, bd, be, bf int32
	var lL, aE, aF, aG, aH, aI, aJ, aK, aL, fn, lM, lN, lO, lP, bz, fo int32
	var fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, v, w, x, y, z, A int32
	var B, C, D, E, F, G, H, bA, bB, bC, bD, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, bM, bN, lQ, T, U, V, W, X, Y, K, ag, Z, aa int32
	var ab, ac, L, N, O, P, dO, lR, lS, lT, lU, lV, lW, lX, lY, lZ int32
	var l4, l5, l6, l7, fz, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC int32
	var l8, l9, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, ma, mb, mc, md int32
	var me, mf, mg, mh, mi, mj, mk, ml, mm, mn, mo, mp, mq, mr, dP, ms int32
	var mt, dQ, mu, mv, dR, mw, mx, dS, my, mz, cD, dT, rs, rt, ru, dU int32
	var mA, mB, dV, mC, mD, dW, mE, mF, dX, mG, mH, mI, cE int32
	var mJ, rv, rw int64
	_, _ = mQ, ru
	mK = m.G0
	b = mK - 128
	m.G0 = b
	mJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = mJ
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = mJ
	dY = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[486])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = mL
	rv = *(*int64)(unsafe.Add(a, uint32(dY)+uint32(_consts[487])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = rv
	rw = *(*int64)(unsafe.Add(a, uint32(dY)+uint32(_consts[488])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = rw
	if l3 == 0 {
		goto aj
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cF < 0 {
		goto m
	}
	if cF == 0 {
		goto aj
	}
	fA = l1 + l2<<2
	switch l2 {
	case 0:
		goto bN
	case 1:
		goto ak
	case 2:
		goto al
	case 3:
		goto am
	case 4:
		goto bO
	default:
	}
bP:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	cG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cG + 76173
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cG + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cG + 27185
	mO = m.G10
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	mQ = m.Env.PyErr_Format(m, mP, cG+122245, b)
	a = m.M
n:
	dV = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if dV == 0 {
		goto w
	}
	mC = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < mC {
		goto w
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = mD
	if mD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
w:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if dW == 0 {
		goto x
	}
	mE = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < mE {
		goto x
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = mF
	if mF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
x:
	dX = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if dX == 0 {
		goto y
	}
	mG = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < mG {
		goto y
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = mH
	if mH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
y:
	mI = m.G1
	Fn8000(m, mI+76133, 1775, mI+3548)
	a = m.M
	cE = 0
o:
	m.G0 = b + 128
	return cE
m:
	dU = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if dU == 0 {
		goto n
	}
	mA = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < mA {
		goto n
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = mB
	if mB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
	goto n
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	dT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dT + 76173
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dT + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dT + 27185
	rs = m.G10
	rt = *(*int32)(unsafe.Add(a, uint32(rs)))
	ru = m.Env.PyErr_Format(m, rt, dT+122245, b+32)
	a = m.M
	goto m
bQ:
	cD = br + 2
	goto i
bR:
	cD = br + 3
	goto i
p:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	p = *(*int32)(unsafe.Add(a, uint32(b)+104))
	n = *(*int32)(unsafe.Add(a, uint32(b)+100))
	fQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fQ
	ea = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[489])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = mY
	mZ = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[490])))
	fR = 1
	m0 = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[491])))
	bs = Fn7985(m, mZ, b+64, fR, m0, fR)
	a = m.M
	if bs != 0 {
		goto bS
	}
	fZ = fQ
	f0 = 0
	f1 = 1787
bT:
	lM = fZ
	lN = f0
	lO = 0
	lP = f1
bU:
	bz = 0
	fo = lM
	fp = bz
	fq = lN
	fr = lO
	fs = bz
	ft = lP
	fu = bz
	fv = bz
	fw = bz
	fx = bz
an:
	fy = 0
	v = fo
	w = fp
	x = fq
	y = fy
	z = fr
	A = fs
	B = ft
	C = fu
	D = fv
	E = fw
	F = fx
	G = fy
	H = fy
a:
	bA = v
	bB = w
	bC = x
	bD = y
	bE = z
	bF = A
	bG = B
	bH = C
	bI = D
	bJ = E
	bK = F
	bL = 0
	bM = G
	bN = H
j:
	lQ = 0
	T = bA
	U = bB
	V = bC
	W = bD
	X = bE
	Y = bF
	K = lQ
	ag = bG
	Z = bH
	aa = bI
	ab = bJ
	ac = bK
	L = bL
	N = bM
	O = bN
	P = lQ
b:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if dO == 0 {
		goto z
	}
	lR = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < lR {
		goto z
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = lS
	if lS != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
z:
	if N == 0 {
		goto A
	}
	lT = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < lT {
		goto A
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = lU
	if lU != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
A:
	if O == 0 {
		goto B
	}
	lV = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < lV {
		goto B
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = lW
	if lW != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
B:
	if L == 0 {
		goto C
	}
	lX = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < lX {
		goto C
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = lY
	if lY != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
C:
	if K == 0 {
		goto D
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < lZ {
		goto D
	}
	l4 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = l4
	if l4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
D:
	if P == 0 {
		goto E
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < l5 {
		goto E
	}
	l6 = l5 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = l6
	if l6 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
E:
	l7 = m.G1
	Fn8000(m, l7+76133, ag, l7+3548)
	a = m.M
	fz = 0
	if T == fz {
		bg = U
		bh = V
		bi = fz
		bj = W
		bk = X
		bl = Y
		bm = Z
		bn = aa
		bo = ab
		bp = ac
		goto F
	}
	cs = T
	ct = U
	cu = V
	cv = fz
	cw = W
	cx = X
	cy = Y
	cz = Z
	cA = aa
	cB = ab
	cC = ac
ao:
	l8 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < l8 {
		bg = ct
		bh = cu
		bi = cv
		bj = cw
		bk = cx
		bl = cy
		bm = cz
		bn = cA
		bo = cB
		bp = cC
		goto F
	}
	l9 = l8 + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = l9
	if l9 != 0 {
		bg = ct
		bh = cu
		bi = cv
		bj = cw
		bk = cx
		bl = cy
		bm = cz
		bn = cA
		bo = cB
		bp = cC
		goto F
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
	bg = ct
	bh = cu
	bi = cv
	bj = cw
	bk = cx
	bl = cy
	bm = cz
	bn = cA
	bo = cB
	bp = cC
F:
	if bh == 0 {
		goto G
	}
	ma = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ma {
		goto G
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = mb
	if mb != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
G:
	if bk == 0 {
		goto H
	}
	mc = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < mc {
		goto H
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = md
	if md != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
H:
	if bm == 0 {
		goto I
	}
	me = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < me {
		goto I
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = mf
	if mf != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
I:
	if bn == 0 {
		goto J
	}
	mg = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < mg {
		goto J
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = mh
	if mh != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
J:
	if bo == 0 {
		goto K
	}
	mi = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < mi {
		goto K
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = mj
	if mj != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
K:
	if bl == 0 {
		goto L
	}
	mk = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < mk {
		goto L
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = ml
	if ml != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
L:
	if bp == 0 {
		goto M
	}
	mm = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < mm {
		goto M
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = mn
	if mn != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
M:
	if bg == 0 {
		goto N
	}
	mo = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < mo {
		goto N
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = mp
	if mp != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
N:
	if bj == 0 {
		goto O
	}
	mq = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < mq {
		goto O
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = mr
	if mr != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
O:
	dP = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if dP == 0 {
		goto P
	}
	ms = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < ms {
		goto P
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = mt
	if mt != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
P:
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if dQ == 0 {
		goto Q
	}
	mu = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < mu {
		goto Q
	}
	mv = mu + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = mv
	if mv != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
Q:
	dR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if dR == 0 {
		goto R
	}
	mw = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < mw {
		goto R
	}
	mx = mw + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = mx
	if mx != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
R:
	dS = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if dS == 0 {
		cE = bi
		goto o
	}
	my = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < my {
		cE = bi
		goto o
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = mz
	if mz != 0 {
		cE = bi
		goto o
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
	cE = bi
	goto o
ap:
	fJ = 0
	fK = (fJ - l2) & 3
	if fK == fJ {
		d9 = l2
		goto bV
	}
	d7 = b + 96 + l2<<2
	fL = fK
	d8 = l2
bW:
	mT = *(*int32)(unsafe.Add(a, uint32(d7)))
	if mT == 0 {
		cD = d8
		goto i
	}
	fM = d8 + 1
	fN = fL + -1
	if fN != 0 {
		d7 = d7 + 4
		fL = fN
		d8 = fM
		goto bW
	}
	d9 = fM
bV:
	if uint32(l2+-1) < 3 {
		goto p
	}
	bq = b + 96 + d9<<2
	br = d9
bX:
	mU = *(*int32)(unsafe.Add(a, uint32(bq)))
	if mU == 0 {
		cD = br
		goto i
	}
	mV = *(*int32)(unsafe.Add(a, uint32(bq+4)))
	if mV != 0 {
		goto bY
	}
	cD = br + 1
	goto i
bN:
	mR = m.G1
	mS = Fn8137(m, l3, fA, b+64, b+96, l2, cF, mR+76173)
	a = m.M
	if mS < 0 {
		goto m
	}
	goto ap
aj:
	if l2 != 4 {
		goto bP
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	fF = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < fF {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(d3))) = fF + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < fG {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(d4))) = fG + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fH = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < fH {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(d5))) = fH + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	fI = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < fI {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(d6))) = fI + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d6
	goto p
ak:
	d2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	fE = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < fE {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(d2))) = fE + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d2
	mM = m.G1
	mN = Fn8137(m, l3, fA, b+64, b+96, l2, cF, mM+76173)
	a = m.M
	if mN < 0 {
		goto m
	}
	if 3 < uint32(l2) {
		goto p
	}
	goto ap
al:
	d1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fD = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < fD {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(d1))) = fD + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d1
	goto ak
am:
	d0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fC = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < fC {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(d0))) = fC + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d0
	goto al
bO:
	dZ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	fB = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < fB {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(dZ))) = fB + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dZ
	goto am
bY:
	mW = *(*int32)(unsafe.Add(a, uint32(bq+8)))
	if mW == 0 {
		goto bQ
	}
	mX = *(*int32)(unsafe.Add(a, uint32(bq+12)))
	if mX == 0 {
		goto bR
	}
	fO = 4
	fP = br + fO
	if fP != fO {
		bq = bq + 16
		br = fP
		goto bX
	}
	goto p
c:
	fn = 0
	v = d
	w = aE
	x = g
	y = aF
	z = aG
	A = aH
	B = aI
	C = aJ
	D = aK
	E = aL
	F = fn
	G = fn
	H = fn
	goto a
e:
	lL = 0
	aE = ba
	aF = bb
	aG = bc
	aH = lL
	aI = bd
	aJ = be
	aK = bf
	aL = lL
	goto c
S:
	ba = fl
	bb = l
	bc = I
	bd = e2
	be = fm
	bf = 0
	goto e
aq:
	fk = 0
	bA = d
	bB = lC
	bC = g
	bD = lD
	bE = lE
	bF = lF
	bG = lG
	bH = lH
	bI = lI
	bJ = lJ
	bK = fk
	bL = lK
	bM = fk
	bN = fk
	goto j
ar:
	v = d
	w = ls
	x = g
	y = lt
	z = lu
	A = lv
	B = lw
	C = lx
	D = ly
	E = lz
	F = lA
	G = 0
	H = lB
	goto a
T:
	ls = fb
	lt = fc
	lu = fd
	lv = fe
	lw = ff
	lx = fg
	ly = fh
	lz = fi
	lA = 0
	lB = fj
	goto ar
q:
	lr = 0
	T = dA
	U = dB
	V = dC
	W = dD
	X = dE
	Y = dF
	K = lr
	ag = dG
	Z = dH
	aa = dI
	ab = dJ
	ac = dK
	L = dL
	N = dM
	O = lr
	P = dN
	goto b
r:
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
	dA = dl
	dB = dm
	dC = dn
	dD = dp
	dE = dq
	dF = dr
	dG = ds
	dH = dt
	dI = du
	dJ = dv
	dK = dw
	dL = dx
	dM = dy
	dN = dz
	goto q
as:
	q0 = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(q0)+uint32(_consts[492])))
	q1 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	k6 = *(*int32)(unsafe.Add(a, uint32(q1)+72))
	if k6 == 0 {
		goto b7
	}
	q2 = m.T0[k6].(func(*base.Module, int32, int32) int32)(m, I, k5)
	a = m.M
	S = q2
b8:
	e2 = 1795
	q4 = m.G5
	if S == 0 {
		fl = q4
		fm = bw
		goto S
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	q5 = m.G26
	if e3 != q5 {
		goto b9
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(S)))
	if k7 <= 1073741823 {
		goto ca
	}
	ap = S
U:
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e6
	la = m.G1
	rj = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[493])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = rj
	rk = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[494])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = rk
	lb = *(*int32)(unsafe.Add(a, uint32(e6)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ap
	lc = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	rl = *(*int32)(unsafe.Add(a, uint32(e6)+8))
	rm = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	rn = m.G5
	ld = 25
	le = 31
	lf = 2
	lg = 7
	cq = Fn8172(m, b+64, 4, rl+rm+44, lc<<(uint(ld)%32)>>(uint(le)%32)+int32(uint32(lc)>>(uint(lf)%32))&lg|(lb<<(uint(ld)%32)>>(uint(le)%32)+int32(uint32(lb)>>(uint(lf)%32))&lg))
	a = m.M
	if cq != 0 {
		goto cb
	}
	e7 = 0
	lC = rn
	lD = l
	lE = I
	lF = e7
	lG = e2
	lH = bw
	lI = e7
	lJ = e7
	lK = ap
	goto aq
at:
	e1 = 0
	aE = c
	aF = e
	aG = f
	aH = e1
	aI = k4
	aJ = e1
	aK = e1
	aL = cP
	goto c
k:
	k2 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < k2 {
		dA = aV
		dB = aW
		dC = aX
		dD = aZ
		dE = a0
		dF = a1
		dG = a2
		dH = a3
		dI = a4
		dJ = a5
		dK = a6
		dL = a7
		dM = a8
		dN = a9
		goto q
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = k3
	e0 = 0
	if k3 == e0 {
		dl = aV
		dm = aW
		dn = aX
		do = aY
		dp = aZ
		dq = a0
		dr = a1
		ds = a2
		dt = a3
		du = a4
		dv = a5
		dw = a6
		dx = a7
		dy = a8
		dz = a9
		goto r
	}
	T = aV
	U = aW
	V = aX
	W = aZ
	X = a0
	Y = a1
	K = e0
	ag = a2
	Z = a3
	aa = a4
	ab = a5
	ac = a6
	L = a7
	N = a8
	O = e0
	P = a9
	goto b
au:
	k1 = 0
	aV = kO
	aW = kP
	aX = kQ
	aY = kR
	aZ = kS
	a0 = kT
	a1 = kU
	a2 = kV
	a3 = kW
	a4 = kX
	a5 = kY
	a6 = kZ
	a7 = k1
	a8 = k0
	a9 = k1
	goto k
l:
	kO = ce
	kP = cf
	kQ = cg
	kR = ch
	kS = ci
	kT = cj
	kU = ck
	kV = cl
	kW = cm
	kX = cn
	kY = co
	kZ = cp
	k0 = 0
	goto au
cc:
	f5 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < f5 {
		g = bP
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = f5 + 1
	bv = *(*int32)(unsafe.Add(a, uint32(b)+124))
	f6 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < f6 {
		g = bv
		goto V
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = f7
	if f7 != 0 {
		g = bv
		goto V
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
	g = bv
V:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	f8 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < f8 {
		goto av
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = f9
	if f9 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = t
	ga = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ga {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ga + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	gb = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[495])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = m8
	ec = 0
	m9 = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[496])))
	c = m.Env.PyObject_VectorcallMethod(m, m9, b+64, int32(-2147483646), ec)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if cH == ec {
		goto W
	}
	gc = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < gc {
		goto W
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = gd
	if gd != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if c != 0 {
		goto ce
	}
	lM = d
	lN = g
	lO = ec
	lP = 1790
	goto bU
aw:
	aq = 0
	ce = f2
	cf = aq
	cg = aq
	ch = f3
	ci = aq
	cj = aq
	ck = aq
	cl = f4
	cm = aq
	cn = aq
	co = aq
	cp = aq
	goto l
cf:
	m6 = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[497])))
	bP = Fn7986(m, bu, m7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bP
	if bP != 0 {
		goto cc
	}
	f2 = d
	f3 = bu
	f4 = 1788
	goto aw
bS:
	m1 = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[489])))
	bO = Fn7986(m, bs, m2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bO
	if bO == 0 {
		f2 = 0
		f3 = bs
		f4 = 1787
		goto aw
	}
	fS = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < fS {
		d = bO
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = fS + 1
	bt = *(*int32)(unsafe.Add(a, uint32(b)+124))
	fT = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < fT {
		d = bt
		goto X
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = fU
	if fU != 0 {
		d = bt
		goto X
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	d = bt
X:
	fV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < fW {
		goto ax
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = fX
	if fX != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
ax:
	eb = m.G1
	m3 = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[497])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = m3
	m4 = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[498])))
	fY = 1
	m5 = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[499])))
	bu = Fn7985(m, m4, b+64, fY, m5, fY)
	a = m.M
	if bu != 0 {
		goto cf
	}
	fZ = d
	f0 = fV
	f1 = 1788
	goto bT
ce:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if bQ < 1073741824 {
		goto cg
	}
	na = m.G5
	if c != na {
		goto Y
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = t
	gl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gl {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = gl + 1
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	gm = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[500])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = nf
	ee = 0
	ng = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[496])))
	l = m.Env.PyObject_VectorcallMethod(m, ng, b+64, int32(-2147483646), ee)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if cK == ee {
		goto Z
	}
	gn = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < gn {
		goto Z
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = gp
	if gp != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	nh = m.G5
	if l != 0 {
		goto ci
	}
	bT = 0
	fo = d
	fp = nh
	fq = g
	fr = ee
	fs = bT
	ft = 1792
	fu = bT
	fv = bT
	fw = bT
	fx = bT
	goto an
f:
	cP = 0
	nL = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[495])))
	gO = m.Env.PySequence_Contains(m, n, nM)
	a = m.M
	if cP <= gO {
		goto cj
	}
	k4 = 1797
	goto at
az:
	m.Env.X_Py_Dealloc(m, gL)
	a = m.M
	e = gM
	f = gN
	goto f
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = n
	ge = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ge {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ge + 1
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	gf = m.G1
	nd = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[495])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = nd
	ed = 0
	ne = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[501])))
	cI = m.Env.PyObject_VectorcallMethod(m, ne, b+64, int32(-2147483645), ed)
	a = m.M
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if cJ == ed {
		goto aa
	}
	gg = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < gg {
		goto aa
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = gh
	if gh != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if cI != 0 {
		goto cl
	}
	bR = 0
	fo = d
	fp = c
	fq = g
	fr = ed
	fs = bR
	ft = 1791
	fu = bR
	fv = bR
	fw = bR
	fx = bR
	goto an
cg:
	*(*int32)(unsafe.Add(a, uint32(c))) = bQ + 1
	if bQ == 1073741823 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bQ
	if bQ != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	nb = m.G5
	if c == nb {
		goto ay
	}
	goto Y
aA:
	nc = m.G5
	if c == nc {
		goto ay
	}
	goto Y
cl:
	gi = *(*int32)(unsafe.Add(a, uint32(cI)))
	if !(gi <= 1073741823) {
		gj = 0
		e = gj
		f = gj
		goto f
	}
	gk = gi + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = gk
	bS = 0
	if gk == bS {
		gL = cI
		gM = bS
		gN = bS
		goto az
	}
	e = bS
	f = bS
	goto f
ci:
	ef = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ef {
		gr = ef
		goto cm
	}
	gq = ef + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = gq
	gr = gq
cm:
	ni = m.G22
	if l == ni {
		goto aB
	}
	nj = m.G21
	if l == nj {
		goto aB
	}
	nk = m.G5
	if l != nk {
		goto cn
	}
aB:
	nl = m.G22
	eg = gr
	gu = base.B2i32(l != nl)
co:
	if 1073741823 < eg {
		goto aC
	}
	gv = eg + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gv
	if gv != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aC:
	if gu == 0 {
		goto cp
	}
	e = l
	f = 0
	goto f
cn:
	gs = 0
	gt = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	nm = m.G5
	if !(gs <= gt) {
		bU = 0
		ce = d
		cf = nm
		cg = g
		ch = l
		ci = l
		cj = gs
		ck = bU
		cl = 1792
		cm = bU
		cn = bU
		co = bU
		cp = bU
		goto l
	}
	nn = *(*int32)(unsafe.Add(a, uint32(l)))
	eg = nn
	gu = base.B2i32(gt == 0)
	goto co
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	gw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gw {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = gw + 1
cq:
	no = *(*int32)(unsafe.Add(a, uint32(l)+4))
	np = m.G27
	if no == np {
		goto cr
	}
	aM = l
	cL = b + 68
	cM = -2147483647
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	nq = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = nq
	I = Fn7993(m, aM, cL, cM)
	a = m.M
	nr = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn7968(m, nr)
	a = m.M
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bw
	gB = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gB {
		goto aD
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gC
	if gC != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aD:
	ns = m.G5
	if I != 0 {
		goto cs
	}
	aN = 0
	v = d
	w = ns
	x = g
	y = l
	z = aN
	A = aN
	B = 1793
	C = bw
	D = aN
	E = aN
	F = aN
	G = aN
	H = aN
	goto a
cr:
	eh = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eh
	bV = *(*int32)(unsafe.Add(a, uint32(l)+8))
	gx = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < gx {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(eh))) = gx + 1
ct:
	gy = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < gy {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = gy + 1
cu:
	ei = 2
	ej = b + 64
	gz = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gz {
		aM = bV
		cL = ej
		cM = ei
		goto ab
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gA
	if gA != 0 {
		aM = bV
		cL = ej
		cM = ei
		goto ab
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	aM = bV
	cL = ej
	cM = ei
	goto ab
cs:
	nt = *(*int32)(unsafe.Add(a, uint32(I)+4))
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(nt)+87)))
	if nu&16 != 0 {
		goto cv
	}
	ek = *(*int32)(unsafe.Add(a, uint32(l)+4))
	nv = m.G26
	if ek != nv {
		goto cw
	}
	gD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gD {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = gD + 1
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l
	goto as
cv:
	gE = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gE {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = gE + 1
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	gF = m.G1
	nI = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[495])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = nI
	nJ = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[501])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	gG = 0
	cO = m.Env.PyObject_VectorcallMethod(m, nJ, b+64, int32(-2147483645), gG)
	a = m.M
	gH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gH {
		goto aE
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gI
	if gI != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aE:
	nK = m.G5
	if cO != 0 {
		goto cz
	}
	bx = 0
	v = d
	w = nK
	x = g
	y = l
	z = I
	A = bx
	B = 1796
	C = gG
	D = bx
	E = bx
	F = bx
	G = bx
	H = bx
	goto a
cw:
	nw = m.G24
	if ek != nw {
		goto cA
	}
	nx = m.G24
	ny = *(*int32)(unsafe.Add(a, uint32(nx)+44))
	nz = m.T0[ny].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	cN = nz
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cN
	nH = m.G5
	if cN != 0 {
		goto as
	}
	ba = nH
	bb = l
	bc = I
	bd = 1795
	be = bw
	bf = 0
	goto e
cA:
	nA = m.G25
	if ek == nA {
		nB = m.G25
		nC = *(*int32)(unsafe.Add(a, uint32(nB)+44))
		nD = m.T0[nC].(func(*base.Module, int32) int32)(m, l)
		a = m.M
		cN = nD
		goto aF
	}
	nE = m.G1
	nF = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[502])))
	nG = m.Env.PyObject_Format(m, l, nF)
	a = m.M
	cN = nG
	goto aF
cz:
	gJ = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < gJ {
		e = l
		f = I
		goto f
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = gK
	if gK != 0 {
		e = l
		f = I
		goto f
	}
	gL = cO
	gM = l
	gN = I
	goto az
cj:
	if gO != 0 {
		goto s
	}
	nN = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[503])))
	nO = *(*int32)(unsafe.Add(a, uint32(p)+4))
	gQ = *(*int32)(unsafe.Add(a, uint32(nO)+72))
	if gQ == 0 {
		goto cB
	}
	nP = m.T0[gQ].(func(*base.Module, int32, int32) int32)(m, p, gP)
	a = m.M
	aO = nP
cC:
	if aO != 0 {
		goto cD
	}
	k4 = 1798
	goto at
aG:
	eZ = 0
	ce = d
	cf = c
	cg = g
	ch = kK
	ci = e
	cj = f
	ck = eZ
	cl = kL
	cm = kM
	cn = kN
	co = eZ
	cp = eZ
	goto l
s:
	if p != g {
		goto cE
	}
	el = 0
	gU = m.G5
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	if gV < 1073741824 {
		hv = gV
		hw = el
		goto aH
	}
	aQ = el
	h = gU
	i = el
g:
	if aQ == 0 {
		goto t
	}
	hC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hC {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = hC + 1
cF:
	ox = m.G1
	oy = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[504])))
	bZ = Fn7987(m, oy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bZ
	hD = 1815
	if bZ == 0 {
		eX = cP
		goto aI
	}
	oz = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[505])))
	oA = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	hF = *(*int32)(unsafe.Add(a, uint32(oA)+72))
	if hF == 0 {
		goto cG
	}
	oB = m.T0[hF].(func(*base.Module, int32, int32) int32)(m, bZ, hE)
	a = m.M
	ar = oB
cH:
	if ar == 0 {
		eX = cP
		goto aI
	}
	es = *(*int32)(unsafe.Add(a, uint32(b)+124))
	hG = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < hG {
		goto aJ
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(es))) = hH
	if hH != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
aJ:
	hI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = hI
	oD = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	oE = m.G27
	if oD == oE {
		goto cI
	}
	b0 = ar
	hN = b + 68
	ev = hI
	hO = -2147483647
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ev
	b1 = Fn7993(m, b0, hN, hO)
	a = m.M
	Fn7968(m, ev)
	a = m.M
	hP = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < hP {
		goto aK
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = hQ
	if hQ != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
aK:
	if b1 != 0 {
		goto cK
	}
	eX = 0
aI:
	eY = 0
	v = d
	w = c
	x = g
	y = e
	z = f
	A = eY
	B = hD
	C = h
	D = i
	E = eX
	F = eY
	G = n
	H = eY
	goto a
cB:
	nQ = m.Env.PyObject_GetAttr(m, p, gP)
	a = m.M
	aO = nQ
	goto cC
cD:
	gR = 0
	nR = m.G1
	nS = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[495])))
	nT = m.Env.PyObject_SetItem(m, n, nS, aO)
	a = m.M
	if !(gR <= nT) {
		kK = aO
		kL = 1798
		kM = gR
		kN = 0
		goto aG
	}
	gS = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gS {
		goto s
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gT
	if gT != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	goto s
aL:
	aE = c
	aF = e
	aG = f
	aH = kG
	aI = kH
	aJ = kI
	aK = kJ
	aL = 0
	goto c
aM:
	cZ = 0
	v = d
	w = c
	x = g
	y = e
	z = f
	A = cZ
	B = cV
	C = cS
	D = s
	E = cZ
	F = cZ
	G = cZ
	H = s
	goto a
aN:
	hz = m.G22
	er = base.B2i32(ai == hz)
	if ai == hz {
		aQ = er
		h = ai
		i = by
		goto g
	}
	ov = m.G21
	if ai == ov {
		aQ = er
		h = ai
		i = by
		goto g
	}
	ow = m.G5
	if ai == ow {
		aQ = er
		h = ai
		i = by
		goto g
	}
	hA = 0
	hB = m.Env.PyObject_IsTrue(m, ai)
	a = m.M
	if hA <= hB {
		aQ = hB
		h = ai
		i = by
		goto g
	}
	kG = hA
	kH = 1814
	kI = ai
	kJ = by
	goto aL
cL:
	hy = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hy {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = hy + 1
cM:
	ai = s
	by = s
	goto aN
aH:
	hx = m.G5
	*(*int32)(unsafe.Add(a, uint32(hx))) = hv + 1
	aQ = 0
	h = hx
	i = hw
	goto g
cE:
	gW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gW {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gW + 1
cN:
	nU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	nV = m.G27
	if nU == nV {
		goto cO
	}
	cQ = b + 68
	ay = 0
	aP = d
	cR = -2147483647
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ay
	am = Fn7993(m, aP, cQ, cR)
	a = m.M
	if ay == 0 {
		goto ad
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < g1 {
		goto ad
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = g2
	if g2 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ad:
	g3 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < g3 {
		goto aO
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = g4
	if g4 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aO:
	cS = 0
	if am != 0 {
		goto cP
	}
	ba = c
	bb = e
	bc = f
	bd = 1803
	be = cS
	bf = 0
	goto e
cO:
	bW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	gX = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < gX {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = gX + 1
cQ:
	gY = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < gY {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = gY + 1
cR:
	em = 2
	en = b + 64
	gZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gZ {
		cQ = en
		ay = bX
		aP = bW
		cR = em
		goto ac
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = g0
	if g0 != 0 {
		cQ = en
		ay = bX
		aP = bW
		cR = em
		goto ac
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	cQ = en
	ay = bX
	aP = bW
	cR = em
	goto ac
cP:
	nW = m.G22
	if am == nW {
		goto aP
	}
	nX = m.G21
	if am == nX {
		goto aP
	}
	nY = m.G5
	if am != nY {
		goto cS
	}
aP:
	nZ = m.G22
	g7 = base.B2i32(am == nZ)
cT:
	g8 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < g8 {
		goto aQ
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = g9
	if g9 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aQ:
	n0 = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[506])))
	n1 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(n1)+72))
	if g7 == 0 {
		goto cU
	}
	if cU == 0 {
		goto cV
	}
	n2 = m.T0[cU].(func(*base.Module, int32, int32) int32)(m, p, cT)
	a = m.M
	s = n2
cW:
	if s != 0 {
		goto cX
	}
	ba = c
	bb = e
	bc = f
	bd = 1809
	be = cS
	bf = 0
	goto e
cS:
	g5 = 0
	g6 = m.Env.PyObject_IsTrue(m, am)
	a = m.M
	if g5 <= g6 {
		g7 = g6
		goto cT
	}
	kK = am
	kL = 1803
	kM = 0
	kN = g5
	goto aG
aR:
	ht = m.G5
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	if 1073741824 <= hu {
		aQ = 0
		h = ht
		i = s
		goto g
	}
	hv = hu
	hw = s
	goto aH
aS:
	hf = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hf {
		goto aT
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = hg
	if hg != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aT:
	on = m.G1
	oo = *(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[507])))
	bY = Fn8169(m, b+124, oo)
	a = m.M
	if bY == 0 {
		goto aM
	}
	eq = *(*int32)(unsafe.Add(a, uint32(b)+124))
	hh = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < hh {
		goto aU
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = hi
	if hi != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
aU:
	hj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = hj
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bY
	op = m.G1
	oq = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[508])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	an = m.Env.PyObject_VectorcallMethod(m, oq, b+64, int32(-2147483646), hj)
	a = m.M
	hk = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hk {
		goto aV
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hl
	if hl != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aV:
	hm = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < hm {
		goto aW
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = hn
	if hn != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
aW:
	if an != 0 {
		goto cY
	}
	ba = c
	bb = e
	bc = f
	bd = cV
	be = 0
	bf = s
	goto e
cU:
	if cU == 0 {
		goto cZ
	}
	ol = m.T0[cU].(func(*base.Module, int32, int32) int32)(m, p, cT)
	a = m.M
	ep = ol
c0:
	he = 0
	if ep == he {
		goto c1
	}
	ai = ep
	by = 0
	goto aN
cV:
	n3 = m.Env.PyObject_GetAttr(m, p, cT)
	a = m.M
	s = n3
	goto cW
cX:
	n4 = m.G5
	if s == n4 {
		goto aR
	}
	ha = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ha {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ha + 1
c2:
	n5 = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[503])))
	n6 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	hc = *(*int32)(unsafe.Add(a, uint32(n6)+72))
	if hc == 0 {
		goto c3
	}
	n7 = m.T0[hc].(func(*base.Module, int32, int32) int32)(m, p, hb)
	a = m.M
	ad = n7
c4:
	cV = 1810
	if ad == 0 {
		goto aM
	}
	eo = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	n9 = m.G26
	if eo != n9 {
		goto c5
	}
	hd = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hd {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = hd + 1
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ad
	goto aS
c3:
	n8 = m.Env.PyObject_GetAttr(m, p, hb)
	a = m.M
	ad = n8
	goto c4
c5:
	oa = m.G24
	if eo != oa {
		goto c7
	}
	ob = m.G24
	oc = *(*int32)(unsafe.Add(a, uint32(ob)+44))
	od = m.T0[oc].(func(*base.Module, int32) int32)(m, ad)
	a = m.M
	cW = od
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cW
	if cW != 0 {
		goto aS
	}
	cX = 0
	bA = d
	bB = c
	bC = g
	bD = e
	bE = f
	bF = cX
	bG = cV
	bH = cS
	bI = s
	bJ = cX
	bK = cX
	bL = ad
	bM = cX
	bN = s
	goto j
c7:
	oe = m.G25
	if eo == oe {
		of = m.G25
		og = *(*int32)(unsafe.Add(a, uint32(of)+44))
		oh = m.T0[og].(func(*base.Module, int32) int32)(m, ad)
		a = m.M
		cW = oh
		goto aX
	}
	oi = m.G1
	oj = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[502])))
	ok = m.Env.PyObject_Format(m, ad, oj)
	a = m.M
	cW = ok
	goto aX
cZ:
	om = m.Env.PyObject_GetAttr(m, p, cT)
	a = m.M
	ep = om
	goto c0
c1:
	ba = c
	bb = e
	bc = f
	bd = 1812
	be = he
	bf = 0
	goto e
cY:
	or = m.G22
	if an == or {
		goto aY
	}
	os = m.G21
	if an == os {
		goto aY
	}
	ot = m.G5
	if an != ot {
		goto c8
	}
aY:
	ou = m.G22
	hq = base.B2i32(an == ou)
c9:
	hr = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hr {
		goto aZ
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = hs
	if hs != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aZ:
	if hq == 0 {
		goto cL
	}
	goto aR
c8:
	ho = 0
	hp = m.Env.PyObject_IsTrue(m, an)
	a = m.M
	if ho <= hp {
		hq = hp
		goto c9
	}
	cY = 0
	v = d
	w = c
	x = g
	y = e
	z = f
	A = cY
	B = cV
	C = ho
	D = s
	E = cY
	F = cY
	G = an
	H = cY
	goto a
t:
	hY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hY {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = hY + 1
da:
	hZ = m.G1
	oH = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[509])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = oH
	oI = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[496])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	h0 = 0
	j = m.Env.PyObject_VectorcallMethod(m, oI, b+64, int32(-2147483646), h0)
	a = m.M
	h1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < h1 {
		goto a0
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = h2
	if h2 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
a0:
	if j != 0 {
		goto db
	}
	kG = h0
	kH = 1817
	kI = h
	kJ = i
	goto aL
cG:
	oC = m.Env.PyObject_GetAttr(m, bZ, hE)
	a = m.M
	ar = oC
	goto cH
cI:
	et = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	eu = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	hJ = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < hJ {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(eu))) = hJ + 1
dc:
	hK = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < hK {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(et))) = hK + 1
dd:
	hL = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hL {
		goto a1
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hM
	if hM != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
a1:
	b0 = et
	hN = b + 64
	ev = eu
	hO = 2
	goto cJ
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b1
	hR = m.G1
	oF = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[510])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = oF
	oG = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[501])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	c0 = m.Env.PyObject_VectorcallMethod(m, oG, b+64, int32(-2147483645), int32(0))
	a = m.M
	hS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hS {
		goto a2
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = hT
	if hT != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
a2:
	hU = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < hU {
		goto a3
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = hV
	if hV != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
a3:
	if c0 == 0 {
		ba = c
		bb = e
		bc = f
		bd = hD
		be = h
		bf = i
		goto e
	}
	hW = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < hW {
		goto t
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = hX
	if hX != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
	goto t
db:
	h3 = 0
	oJ = m.G1
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[511])))
	h4 = m.Env.PySequence_Contains(m, n, oK)
	a = m.M
	if !(h3 <= h4) {
		aE = c
		aF = e
		aG = f
		aH = h3
		aI = 1818
		aJ = h
		aK = i
		aL = j
		goto c
	}
	if h4 != 0 {
		goto u
	}
	h5 = 0
	oL = m.G1
	oM = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[512])))
	h6 = Fn8163(m, j, oM)
	a = m.M
	if h5 <= h6 {
		goto de
	}
	aE = c
	aF = e
	aG = f
	aH = h5
	aI = 1819
	aJ = h
	aK = i
	aL = j
	goto c
u:
	ib = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ib {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ib + 1
df:
	ic = m.G1
	oX = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[513])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = oX
	oY = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[496])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	id = 0
	q = m.Env.PyObject_VectorcallMethod(m, oY, b+64, int32(-2147483646), id)
	a = m.M
	ie = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ie {
		goto a4
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ig
	if ig != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
a4:
	if q != 0 {
		goto dg
	}
	ew = 0
	v = d
	w = c
	x = g
	y = e
	z = f
	A = ew
	B = 1824
	C = h
	D = i
	E = j
	F = id
	G = ew
	H = ew
	goto a
de:
	if h6 == 0 {
		goto dh
	}
	h7 = 0
	oN = m.G1
	oO = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[511])))
	oP = m.G22
	oQ = m.Env.PyObject_SetItem(m, n, oO, oP)
	a = m.M
	if h7 <= oQ {
		goto u
	}
	aE = c
	aF = e
	aG = f
	aH = h7
	aI = 1820
	aJ = h
	aK = i
	aL = j
	goto c
dh:
	h8 = 0
	oR = m.G1
	oS = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[514])))
	h9 = Fn8163(m, j, oS)
	a = m.M
	if !(h8 <= h9) {
		aE = c
		aF = e
		aG = f
		aH = h8
		aI = 1821
		aJ = h
		aK = i
		aL = j
		goto c
	}
	if h9 == 0 {
		goto u
	}
	ia = 0
	oT = m.G1
	oU = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[511])))
	oV = m.G21
	oW = m.Env.PyObject_SetItem(m, n, oU, oV)
	a = m.M
	if ia <= oW {
		goto u
	}
	aE = c
	aF = e
	aG = f
	aH = ia
	aI = 1822
	aJ = h
	aK = i
	aL = j
	goto c
dg:
	ih = 1825
	ae = 0
	oZ = m.Env.PyObject_IsSubclass(m, p, g)
	a = m.M
	switch oZ + 1 {
	case 0:
		T = d
		U = c
		V = g
		W = e
		X = f
		Y = q
		K = ae
		ag = ih
		Z = h
		aa = i
		ab = j
		ac = ae
		L = ae
		N = ae
		O = ae
		P = ae
		goto b
	case 1:
		J = q
		o = ae
		goto ae
	default:
	}
	o0 = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[515])))
	o1 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ij = *(*int32)(unsafe.Add(a, uint32(o1)+72))
	if ij == 0 {
		goto di
	}
	o2 = m.T0[ij].(func(*base.Module, int32, int32) int32)(m, p, ii)
	a = m.M
	aj = o2
dj:
	if aj == 0 {
		fb = c
		fc = e
		fd = f
		fe = q
		ff = ih
		fg = h
		fh = i
		fi = j
		fj = ae
		goto T
	}
	o4 = m.G22
	if aj == o4 {
		goto a5
	}
	o5 = m.G21
	if aj == o5 {
		goto a5
	}
	o6 = m.G5
	if aj != o6 {
		goto dk
	}
a5:
	o7 = m.G22
	im = base.B2i32(aj == o7)
dl:
	in = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < in {
		goto a6
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = io
	if io != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
a6:
	if im != 0 {
		goto dm
	}
	J = q
	o = 0
ae:
	pB = m.G1
	pC = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[516])))
	pD = m.Env.PyObject_IsInstance(m, J, pC)
	a = m.M
	if pD != 0 {
		goto a7
	}
	pE = m.G1
	pF = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[517])))
	pG = m.Env.PyObject_IsInstance(m, J, pF)
	a = m.M
	if pG != 0 {
		goto a7
	}
	k = J
af:
	b3 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	pJ = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+87)))
	if pJ&32 == 0 {
		goto dn
	}
	iW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < iW {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = iW + 1
do:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	pK = m.G1
	pL = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[518])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	iX = 0
	c3 = m.Env.PyObject_VectorcallMethod(m, pL, b+64, int32(-2147483646), iX)
	a = m.M
	iY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < iY {
		goto a8
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = iZ
	if iZ != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
a8:
	if c3 != 0 {
		goto dp
	}
	aT = 1840
	aU = iX
h:
	v = d
	w = c
	x = g
	y = e
	z = f
	A = k
	B = aT
	C = h
	D = i
	E = j
	F = o
	G = aU
	H = 0
	goto a
di:
	o3 = m.Env.PyObject_GetAttr(m, p, ii)
	a = m.M
	aj = o3
	goto dj
dk:
	ik = 0
	il = m.Env.PyObject_IsTrue(m, aj)
	a = m.M
	if ik <= il {
		im = il
		goto dl
	}
	ce = d
	cf = c
	cg = g
	ch = aj
	ci = e
	cj = f
	ck = q
	cl = 1825
	cm = h
	cn = i
	co = j
	cp = ik
	goto l
dm:
	o8 = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[519])))
	o9 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	iq = *(*int32)(unsafe.Add(a, uint32(o9)+72))
	if iq == 0 {
		goto dq
	}
	pa = m.T0[iq].(func(*base.Module, int32, int32) int32)(m, p, ip)
	a = m.M
	as = pa
dr:
	if as != 0 {
		goto ds
	}
	fb = c
	fc = e
	fd = f
	fe = q
	ff = 1826
	fg = h
	fh = i
	fi = j
	fj = ae
	goto T
dq:
	pb = m.Env.PyObject_GetAttr(m, p, ip)
	a = m.M
	as = pb
	goto dr
ds:
	ir = *(*int32)(unsafe.Add(a, uint32(as)+4))
	pc = m.G9
	pd = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[520])))
	if ir == pc {
		goto dt
	}
	pe = m.G33
	if ir != pe {
		goto du
	}
dt:
	pf = Fn8158(m, as, is)
	a = m.M
	at = pf
dv:
	if at != 0 {
		goto dw
	}
	ce = d
	cf = c
	cg = g
	ch = as
	ci = e
	cj = f
	ck = q
	cl = 1826
	cm = h
	cn = i
	co = j
	cp = 0
	goto l
du:
	pg = m.Env.PyObject_GetItem(m, as, is)
	a = m.M
	at = pg
	goto dv
dw:
	it = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < it {
		goto a9
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = iu
	if iu != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
a9:
	ph = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[513])))
	pi = *(*int32)(unsafe.Add(a, uint32(at)+4))
	iw = *(*int32)(unsafe.Add(a, uint32(pi)+72))
	if iw == 0 {
		goto dx
	}
	pj = m.T0[iw].(func(*base.Module, int32, int32) int32)(m, at, iv)
	a = m.M
	r = pj
dy:
	if r != 0 {
		goto dz
	}
	lC = c
	lD = e
	lE = f
	lF = q
	lG = 1826
	lH = h
	lI = i
	lJ = j
	lK = at
	goto aq
dx:
	pk = m.Env.PyObject_GetAttr(m, at, iv)
	a = m.M
	r = pk
	goto dy
dz:
	ix = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ix {
		goto ba
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = iy
	if iy != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ba:
	pl = m.G22
	if q == pl {
		goto bb
	}
	pm = m.G21
	if q == pm {
		goto bb
	}
	pn = m.G5
	if q != pn {
		goto dA
	}
bb:
	po = m.G22
	iB = base.B2i32(q == po)
dB:
	if iB == 0 {
		goto bc
	}
	pp = m.G22
	if r == pp {
		goto bd
	}
	pq = m.G21
	if r == pq {
		goto bd
	}
	pr = m.G5
	if r != pr {
		goto dC
	}
bd:
	ps = m.G22
	iE = base.B2i32(r == ps)
dD:
	if iE == 0 {
		goto bc
	}
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ex
	pt = m.G1
	pu = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[521])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = pu
	pv = m.G17
	pw = *(*int32)(unsafe.Add(a, uint32(pv)))
	b2 = Fn7993(m, pw, b+68, -2147483647)
	a = m.M
	if b2 == ex {
		iO = ex
		goto be
	}
	c1 = 0
	Fn8035(m, b2, c1, c1, c1)
	a = m.M
	iF = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < iF {
		iO = c1
		goto be
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = iG
	iH = 1828
	au = 0
	if iG == au {
		dl = d
		dm = c
		dn = g
		do = b2
		dp = e
		dq = f
		dr = q
		ds = iH
		dt = h
		du = i
		dv = j
		dw = r
		dx = au
		dy = au
		dz = au
		goto r
	}
	T = d
	U = c
	V = g
	W = e
	X = f
	Y = q
	K = au
	ag = iH
	Z = h
	aa = i
	ab = j
	ac = r
	L = au
	N = au
	O = au
	P = au
	goto b
bf:
	v = d
	w = c
	x = g
	y = e
	z = f
	A = q
	B = 1827
	C = h
	D = i
	E = j
	F = r
	G = iP
	H = 0
	goto a
dA:
	iz = 0
	iA = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if iA < iz {
		iP = iz
		goto bf
	}
	iB = iA
	goto dB
be:
	v = d
	w = c
	x = g
	y = e
	z = f
	A = q
	B = 1828
	C = h
	D = i
	E = j
	F = r
	G = iO
	H = 0
	goto a
bc:
	px = m.G22
	if r == px {
		goto bg
	}
	py = m.G21
	if r == py {
		goto bg
	}
	pz = m.G5
	if r != pz {
		goto dE
	}
bg:
	pA = m.G22
	iK = base.B2i32(r == pA)
dF:
	if iK == 0 {
		J = q
		o = r
		goto ae
	}
	iL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < iL {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = iL + 1
dG:
	iM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < iM {
		goto bh
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = iN
	if iN != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bh:
	J = r
	o = r
	goto ae
dC:
	iC = 0
	iD = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if iD < iC {
		iP = iC
		goto bf
	}
	iE = iD
	goto dD
dE:
	iI = 0
	iJ = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if iI <= iJ {
		iK = iJ
		goto dF
	}
	v = d
	w = c
	x = g
	y = e
	z = f
	A = q
	B = 1832
	C = h
	D = i
	E = j
	F = r
	G = iI
	H = 0
	goto a
a7:
	iQ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < iQ {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = iQ + 1
dH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	pH = m.G1
	pI = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[522])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	iR = 0
	c2 = m.Env.PyObject_VectorcallMethod(m, pI, b+64, int32(-2147483646), iR)
	a = m.M
	iS = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < iS {
		goto bi
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = iT
	if iT != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bi:
	if c2 == 0 {
		v = d
		w = c
		x = g
		y = e
		z = f
		A = J
		B = 1837
		C = h
		D = i
		E = j
		F = o
		G = iR
		H = 0
		goto a
	}
	iU = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < iU {
		k = c2
		goto af
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = iV
	if iV != 0 {
		k = c2
		goto af
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	k = c2
	goto af
bj:
	ls = c
	lt = e
	lu = f
	lv = k
	lw = kF
	lx = h
	ly = i
	lz = j
	lA = o
	lB = ae
	goto ar
bk:
	T = d
	U = c
	V = g
	W = e
	X = f
	Y = k
	K = 0
	ag = aB
	Z = h
	aa = i
	ab = j
	ac = o
	L = Q
	N = ao
	O = c7
	P = c5
	goto b
d:
	di = 0
	qT = m.G1
	qU = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[523])))
	qV = m.Env.PyObject_HasAttrWithError(m, p, qU)
	a = m.M
	switch qV + 1 {
	case 0:
		T = d
		U = c
		V = g
		W = e
		X = f
		Y = al
		K = di
		ag = 1853
		Z = h
		aa = i
		ab = j
		ac = o
		L = di
		N = di
		O = ae
		P = di
		goto b
	case 1:
		goto bl
	default:
	}
	kB = 0
	qW = m.G1
	qX = *(*int32)(unsafe.Add(a, uint32(qW)+uint32(_consts[524])))
	qY = m.G22
	qZ = m.Env.PyObject_SetItem(m, n, qX, qY)
	a = m.M
	if kB <= qZ {
		goto bl
	}
	v = d
	w = c
	x = g
	y = e
	z = f
	A = al
	B = 1854
	C = h
	D = i
	E = j
	F = o
	G = kB
	H = 0
	goto a
ag:
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
	al = eW
	goto d
dI:
	kA = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = kA
	if kA != 0 {
		al = k
		goto d
	}
	eV = c3
	eW = k
	goto ag
dn:
	pM = *(*int32)(unsafe.Add(a, uint32(b3)+64))
	if pM == 0 {
		goto dJ
	}
	ey = 1842
	pN = m.G1
	pO = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[525])))
	az = Fn7987(m, pO)
	a = m.M
	if az == 0 {
		kF = ey
		goto bj
	}
	pP = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(pP)+uint32(_consts[526])))
	pQ = *(*int32)(unsafe.Add(a, uint32(az)+4))
	i2 = *(*int32)(unsafe.Add(a, uint32(pQ)+72))
	if i2 == 0 {
		goto dK
	}
	pR = m.T0[i2].(func(*base.Module, int32, int32) int32)(m, az, i1)
	a = m.M
	av = pR
dL:
	if av != 0 {
		goto dM
	}
	v = d
	w = c
	x = g
	y = e
	z = f
	A = k
	B = ey
	C = h
	D = i
	E = j
	F = o
	G = az
	H = ae
	goto a
dp:
	i0 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if i0 <= 1073741823 {
		goto dI
	}
	al = k
	goto d
dJ:
	kk = m.G5
	if k == kk {
		al = kk
		goto d
	}
	qB = m.G26
	if b3 != qB {
		goto dN
	}
	kl = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < kl {
		ah = k
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = kl + 1
	ah = k
v:
	km = 1850
	if ah == 0 {
		kF = km
		goto bj
	}
	kn = m.G1
	qN = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[527])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = qN
	qO = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[528])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = qO
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ah
	qP = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	ko = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	kp = Fn8172(m, b+64, 3, qP+70, ko<<25>>31+int32(uint32(ko)>>2)&7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = kp
	if kp != 0 {
		goto dO
	}
	bA = d
	bB = c
	bC = g
	bD = e
	bE = f
	bF = k
	bG = km
	bH = h
	bI = i
	bJ = j
	bK = o
	bL = ah
	bM = 0
	bN = ae
	goto j
dK:
	pS = m.Env.PyObject_GetAttr(m, az, i1)
	a = m.M
	av = pS
	goto dL
dM:
	i3 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < i3 {
		goto bm
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = i4
	if i4 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bm:
	pT = *(*int32)(unsafe.Add(a, uint32(av)+4))
	pU = m.G27
	if pT == pU {
		goto dP
	}
	i9 = b + 68
	b4 = av
	eB = 0
	ja = -2147483647
dQ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eB
	aA = Fn7993(m, b4, i9, ja)
	a = m.M
	Fn7968(m, eB)
	a = m.M
	jb = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < jb {
		goto bn
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = jc
	if jc != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
bn:
	if aA != 0 {
		goto dR
	}
	aT = ey
	aU = 0
	goto h
dP:
	ez = *(*int32)(unsafe.Add(a, uint32(av)+8))
	eA = *(*int32)(unsafe.Add(a, uint32(av)+12))
	i5 = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < i5 {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(eA))) = i5 + 1
dS:
	i6 = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < i6 {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(ez))) = i6 + 1
dT:
	i7 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < i7 {
		goto bo
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = i8
	if i8 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bo:
	i9 = b + 64
	b4 = ez
	eB = eA
	ja = 2
	goto dQ
dR:
	pV = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[529])))
	pW = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	je = *(*int32)(unsafe.Add(a, uint32(pW)+72))
	if je == 0 {
		goto dU
	}
	pX = m.T0[je].(func(*base.Module, int32, int32) int32)(m, aA, jd)
	a = m.M
	aR = pX
dV:
	if aR != 0 {
		goto dW
	}
	kO = d
	kP = c
	kQ = g
	kR = aA
	kS = e
	kT = f
	kU = k
	kV = 1842
	kW = h
	kX = i
	kY = j
	kZ = o
	k0 = 0
	goto au
dU:
	pY = m.Env.PyObject_GetAttr(m, aA, jd)
	a = m.M
	aR = pY
	goto dV
dW:
	jf = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < jf {
		goto bp
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = jg
	if jg != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bp:
	jh = m.Env.PyObject_Size(m, aR)
	a = m.M
	if jh == -1 {
		c4 = 0
		T = d
		U = c
		V = g
		W = e
		X = f
		Y = k
		K = aR
		ag = 1842
		Z = h
		aa = i
		ab = j
		ac = o
		L = c4
		N = c4
		O = c4
		P = c4
		goto b
	}
	ji = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ji {
		goto bq
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = jj
	if jj != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bq:
	if jh < 2 {
		goto dX
	}
	aB = 1843
	c5 = 0
	pZ = m.G1
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[530])))
	Q = Fn7987(m, p0)
	a = m.M
	if Q != 0 {
		goto dY
	}
	c6 = 0
	T = d
	U = c
	V = g
	W = e
	X = f
	Y = k
	K = c6
	ag = aB
	Z = h
	aa = i
	ab = j
	ac = o
	L = c6
	N = c6
	O = c6
	P = c5
	goto b
dX:
	db = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = db
	jR = 1846
	ql = m.G1
	qm = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[530])))
	af = Fn7987(m, qm)
	a = m.M
	if af == db {
		aT = jR
		aU = db
		goto h
	}
	qn = m.G1
	qo = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[531])))
	aw = Fn7987(m, qo)
	a = m.M
	if aw != 0 {
		goto dZ
	}
	bA = d
	bB = c
	bC = g
	bD = e
	bE = f
	bF = k
	bG = jR
	bH = h
	bI = i
	bJ = j
	bK = o
	bL = af
	bM = db
	bN = 0
	goto j
dY:
	p1 = m.G1
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[531])))
	ao = Fn7987(m, p2)
	a = m.M
	if ao == 0 {
		dA = d
		dB = c
		dC = g
		dD = e
		dE = f
		dF = k
		dG = aB
		dH = h
		dI = i
		dJ = j
		dK = o
		dL = Q
		dM = 0
		dN = c5
		goto q
	}
	p3 = m.G1
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[532])))
	c7 = Fn7987(m, p4)
	a = m.M
	if c7 == 0 {
		dA = d
		dB = c
		dC = g
		dD = e
		dE = f
		dF = k
		dG = aB
		dH = h
		dI = i
		dJ = j
		dK = o
		dL = Q
		dM = ao
		dN = c5
		goto q
	}
	p5 = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[533])))
	eC = Fn7987(m, p6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eC
	if eC == 0 {
		goto bk
	}
	p7 = m.G8
	eD = Fn7988(m, p7, eC)
	a = m.M
	if eD == 0 {
		goto bk
	}
	eE = *(*int32)(unsafe.Add(a, uint32(b)+124))
	jk = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < jk {
		goto br
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = jl
	if jl != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
br:
	jm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = jm
	eF = m.Env.PyList_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eF
	if eF == 0 {
		T = d
		U = c
		V = g
		W = e
		X = f
		Y = k
		K = jm
		ag = aB
		Z = h
		aa = i
		ab = j
		ac = o
		L = Q
		N = ao
		O = c7
		P = eD
		goto b
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(eF)+12))
	*(*int32)(unsafe.Add(a, uint32(p8))) = c7
	p9 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	qa = *(*int32)(unsafe.Add(a, uint32(p9)+12))
	*(*int32)(unsafe.Add(a, uint32(qa)+4)) = eD
	aC = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aC == 0 {
		bA = d
		bB = c
		bC = g
		bD = e
		bE = f
		bF = k
		bG = aB
		bH = h
		bI = i
		bJ = j
		bK = o
		bL = Q
		bM = ao
		bN = 0
		goto j
	}
	qb = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(aC)+16)) = qb
	qc = m.G5
	jn = *(*int32)(unsafe.Add(a, uint32(qc)))
	if 1073741823 < jn {
		goto d0
	}
	qd = m.G5
	*(*int32)(unsafe.Add(a, uint32(qd))) = jn + 1
d0:
	qe = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC)+20)) = qe
	jo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = jo
	jp = Fn7988(m, ao, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = jp
	if jp == 0 {
		T = d
		U = c
		V = g
		W = e
		X = f
		Y = k
		K = jo
		ag = aB
		Z = h
		aa = i
		ab = j
		ac = o
		L = Q
		N = ao
		O = 0
		P = aC
		goto b
	}
	jq = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < jq {
		goto bs
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = jr
	if jr != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bs:
	js = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < js {
		goto bt
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = jt
	if jt != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bt:
	qf = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	qg = m.G27
	if qf == qg {
		goto d1
	}
	eI = 0
	jy = b + 68
	b5 = Q
	jz = -2147483646
d2:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eI
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	qh = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = qh
	ak = Fn7993(m, b5, jy, jz)
	a = m.M
	Fn7968(m, eI)
	a = m.M
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	jA = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < jA {
		goto bu
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = jB
	if jB != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
bu:
	jC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = jC
	jD = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < jD {
		goto bv
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = jE
	if jE != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
bv:
	if ak == 0 {
		aT = aB
		aU = jC
		goto h
	}
	jF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < jF {
		goto bw
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = jG
	if jG != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bw:
	jH = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < jH {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = jH + 1
d3:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ak
	qi = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	qj = m.G27
	if qi == qj {
		goto d4
	}
	c8 = b + 68
	b7 = 0
	c9 = -2147483646
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b7
	qk = *(*int32)(unsafe.Add(a, uint32(b)+124))
	da = Fn7993(m, qk, c8, c9)
	a = m.M
	Fn7968(m, b7)
	a = m.M
	eO = *(*int32)(unsafe.Add(a, uint32(b)+124))
	jM = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < jM {
		goto bx
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = jN
	if jN != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
bx:
	jO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = jO
	if da != 0 {
		goto d5
	}
	v = d
	w = c
	x = g
	y = e
	z = f
	A = ak
	B = 1844
	C = h
	D = i
	E = j
	F = o
	G = jO
	H = 0
	goto a
d1:
	eG = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	eH = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	ju = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < ju {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(eH))) = ju + 1
d6:
	jv = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < jv {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(eG))) = jv + 1
d7:
	jw = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < jw {
		goto by
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = jx
	if jx != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
by:
	eI = eH
	jy = b + 64
	b5 = eG
	jz = 3
	goto d2
d4:
	eK = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	jI = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < jI {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = jI + 1
d8:
	jJ = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < jJ {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(eK))) = jJ + 1
d9:
	eL = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eK
	eM = 3
	eN = b + 64
	jK = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < jK {
		c8 = eN
		b7 = b6
		c9 = eM
		goto ah
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = jL
	if jL != 0 {
		c8 = eN
		b7 = b6
		c9 = eM
		goto ah
	}
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
	c8 = eN
	b7 = b6
	c9 = eM
	goto ah
d5:
	jP = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < jP {
		al = ak
		goto d
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = jQ
	if jQ == 0 {
		eV = da
		eW = ak
		goto ag
	}
	al = ak
	goto d
dZ:
	dc = 1846
	jS = 0
	qp = m.G1
	qq = *(*int32)(unsafe.Add(a, uint32(qp)+uint32(_consts[532])))
	eP = Fn7987(m, qq)
	a = m.M
	if eP == 0 {
		aV = d
		aW = c
		aX = g
		aY = aw
		aZ = e
		a0 = f
		a1 = k
		a2 = dc
		a3 = h
		a4 = i
		a5 = j
		a6 = o
		a7 = af
		a8 = 0
		a9 = jS
		goto k
	}
	dd = m.Env.PyList_New(m, int32(1))
	a = m.M
	if dd == 0 {
		aV = d
		aW = c
		aX = g
		aY = aw
		aZ = e
		a0 = f
		a1 = k
		a2 = dc
		a3 = h
		a4 = i
		a5 = j
		a6 = o
		a7 = af
		a8 = 0
		a9 = eP
		goto k
	}
	qr = *(*int32)(unsafe.Add(a, uint32(dd)+12))
	*(*int32)(unsafe.Add(a, uint32(qr))) = eP
	aD = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aD == 0 {
		aV = d
		aW = c
		aX = g
		aY = aw
		aZ = e
		a0 = f
		a1 = k
		a2 = dc
		a3 = h
		a4 = i
		a5 = j
		a6 = o
		a7 = af
		a8 = dd
		a9 = jS
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(aD)+16)) = dd
	qs = m.G5
	jT = *(*int32)(unsafe.Add(a, uint32(qs)))
	if 1073741823 < jT {
		goto ea
	}
	qt = m.G5
	*(*int32)(unsafe.Add(a, uint32(qt))) = jT + 1
ea:
	qu = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD)+20)) = qu
	b8 = Fn7988(m, aw, aD)
	a = m.M
	if b8 == 0 {
		aV = d
		aW = c
		aX = g
		aY = aw
		aZ = e
		a0 = f
		a1 = k
		a2 = dc
		a3 = h
		a4 = i
		a5 = j
		a6 = o
		a7 = af
		a8 = 0
		a9 = aD
		goto k
	}
	jU = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < jU {
		goto bz
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = jV
	if jV != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bz:
	jW = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < jW {
		goto bA
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = jX
	if jX != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bA:
	qv = *(*int32)(unsafe.Add(a, uint32(af)+4))
	qw = m.G27
	if qv == qw {
		goto eb
	}
	j2 = b + 68
	j3 = -2147483646
	b9 = af
ec:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	qx = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = qx
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b8
	R = Fn7993(m, b9, j2, j3)
	a = m.M
	qy = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn7968(m, qy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	j4 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < j4 {
		goto bB
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = j5
	if j5 != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
bB:
	j6 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < j6 {
		goto bC
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = j7
	if j7 != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
bC:
	if R != 0 {
		goto ed
	}
	aT = 1846
	aU = 0
	goto h
eb:
	eQ = *(*int32)(unsafe.Add(a, uint32(af)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(af)+8))
	jY = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < jY {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(eQ))) = jY + 1
ee:
	jZ = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < jZ {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(eR))) = jZ + 1
ef:
	j0 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < j0 {
		goto bD
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = j1
	if j1 != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bD:
	j2 = b + 64
	j3 = 3
	b9 = eR
	goto ec
ed:
	j8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < j8 {
		goto bE
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = j9
	if j9 != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bE:
	ka = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ka {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ka + 1
eg:
	qz = *(*int32)(unsafe.Add(a, uint32(R)+4))
	qA = m.G27
	if qz == qA {
		goto eh
	}
	de = b + 68
	df = -2147483647
	aS = R
	cc = 0
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cc
	dg = Fn7993(m, aS, de, df)
	a = m.M
	Fn7968(m, cc)
	a = m.M
	kf = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < kf {
		goto bF
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = kg
	if kg != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bF:
	if dg != 0 {
		goto ei
	}
	kh = 0
	v = d
	w = c
	x = g
	y = e
	z = f
	A = R
	B = 1847
	C = h
	D = i
	E = j
	F = o
	G = kh
	H = kh
	goto a
eh:
	ca = *(*int32)(unsafe.Add(a, uint32(R)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(R)+12))
	kb = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < kb {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = kb + 1
ej:
	kc = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < kc {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = kc + 1
ek:
	eS = 2
	eT = b + 64
	kd = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < kd {
		de = eT
		df = eS
		aS = ca
		cc = cb
		goto ai
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ke
	if ke != 0 {
		de = eT
		df = eS
		aS = ca
		cc = cb
		goto ai
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	de = eT
	df = eS
	aS = ca
	cc = cb
	goto ai
ei:
	ki = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < ki {
		al = R
		goto d
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = kj
	if kj == 0 {
		eV = dg
		eW = R
		goto ag
	}
	al = R
	goto d
dN:
	qC = m.G24
	if b3 == qC {
		qD = m.G24
		qE = *(*int32)(unsafe.Add(a, uint32(qD)+44))
		qF = m.T0[qE].(func(*base.Module, int32) int32)(m, k)
		a = m.M
		ah = qF
		goto v
	}
	qG = m.G25
	if b3 == qG {
		qH = m.G25
		qI = *(*int32)(unsafe.Add(a, uint32(qH)+44))
		qJ = m.T0[qI].(func(*base.Module, int32) int32)(m, k)
		a = m.M
		ah = qJ
		goto v
	}
	qK = m.G1
	qL = *(*int32)(unsafe.Add(a, uint32(qK)+uint32(_consts[502])))
	qM = m.Env.PyObject_Format(m, k, qL)
	a = m.M
	ah = qM
	goto v
dO:
	kq = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < kq {
		goto bG
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = kr
	if kr != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bG:
	ks = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ks
	qQ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = qQ
	qR = m.G17
	qS = *(*int32)(unsafe.Add(a, uint32(qR)))
	cd = Fn7993(m, qS, b+120, -2147483647)
	a = m.M
	eU = *(*int32)(unsafe.Add(a, uint32(b)+124))
	kt = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < kt {
		goto bH
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(eU))) = ku
	if ku != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, eU)
	a = m.M
bH:
	kv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = kv
	kw = 1849
	if cd == kv {
		aT = kw
		aU = ks
		goto h
	}
	dh = 0
	Fn8035(m, cd, dh, dh, dh)
	a = m.M
	kx = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < kx {
		aT = kw
		aU = dh
		goto h
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = ky
	kz = 1849
	ax = 0
	if ky == ax {
		dl = d
		dm = c
		dn = g
		do = cd
		dp = e
		dq = f
		dr = k
		ds = kz
		dt = h
		du = i
		dv = j
		dw = o
		dx = ax
		dy = ax
		dz = ax
		goto r
	}
	T = d
	U = c
	V = g
	W = e
	X = f
	Y = k
	K = ax
	ag = kz
	Z = h
	aa = i
	ab = j
	ac = o
	L = ax
	N = ax
	O = ax
	P = ax
	goto b
bl:
	kC = m.G5
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	if 1073741823 < kD {
		cs = d
		ct = c
		cu = g
		cv = kC
		cw = e
		cx = f
		cy = al
		cz = h
		cA = i
		cB = j
		cC = o
		goto ao
	}
	kE = m.G5
	*(*int32)(unsafe.Add(a, uint32(kE))) = kD + 1
	cs = d
	ct = c
	cu = g
	cv = kE
	cw = e
	cx = f
	cy = al
	cz = h
	cA = i
	cB = j
	cC = o
	goto ao
b7:
	q3 = m.Env.PyObject_GetAttr(m, I, k5)
	a = m.M
	S = q3
	goto b8
bI:
	if 1073741823 < e5 {
		ap = dk
		goto U
	}
	k9 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = k9
	if k9 != 0 {
		ap = dk
		goto U
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	ap = dk
	goto U
b9:
	q6 = m.G24
	if e3 != q6 {
		goto el
	}
	q7 = m.G24
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)+44))
	q9 = m.T0[q8].(func(*base.Module, int32) int32)(m, S)
	a = m.M
	dj = q9
bJ:
	rh = m.G5
	if dj != 0 {
		goto em
	}
	e4 = 0
	fb = rh
	fc = l
	fd = I
	fe = e4
	ff = e2
	fg = bw
	fh = e4
	fi = e4
	fj = S
	goto T
ca:
	k8 = k7 + 1
	*(*int32)(unsafe.Add(a, uint32(S))) = k8
	e5 = k8
	dk = S
	goto bI
el:
	ra = m.G25
	if e3 == ra {
		rb = m.G25
		rc = *(*int32)(unsafe.Add(a, uint32(rb)+44))
		rd = m.T0[rc].(func(*base.Module, int32) int32)(m, S)
		a = m.M
		dj = rd
		goto bJ
	}
	re = m.G1
	rf = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[502])))
	rg = m.Env.PyObject_Format(m, S, rf)
	a = m.M
	dj = rg
	goto bJ
em:
	ri = *(*int32)(unsafe.Add(a, uint32(S)))
	e5 = ri
	dk = dj
	goto bI
cb:
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	lh = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < lh {
		goto bK
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(e8))) = li
	if li != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	lj = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < lj {
		goto bL
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = lk
	if lk != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cq
	ro = m.G10
	rp = *(*int32)(unsafe.Add(a, uint32(ro)))
	cr = Fn7993(m, rp, b+120, -2147483647)
	a = m.M
	ll = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < ll {
		goto bM
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = lm
	if lm != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
bM:
	rq = m.G5
	e9 = 0
	if cr == e9 {
		fl = rq
		fm = e9
		goto S
	}
	fa = 0
	Fn8035(m, cr, fa, fa, fa)
	a = m.M
	ln = *(*int32)(unsafe.Add(a, uint32(cr)))
	rr = m.G5
	if 1073741823 < ln {
		fl = rr
		fm = e9
		goto S
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = lo
	lp = 1795
	lq = m.G5
	u = 0
	if lo != 0 {
		T = d
		U = lq
		V = g
		W = l
		X = I
		Y = u
		K = u
		ag = lp
		Z = u
		aa = u
		ab = u
		ac = u
		L = u
		N = u
		O = u
		P = u
		goto b
	}
	dl = d
	dm = lq
	dn = g
	do = cr
	dp = l
	dq = I
	dr = u
	ds = lp
	dt = u
	du = u
	dv = u
	dw = u
	dx = u
	dy = u
	dz = u
	goto r
}
