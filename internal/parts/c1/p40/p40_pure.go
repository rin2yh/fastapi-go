//go:build !arm64 && !amd64

package p40

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p39"
	"unsafe"
)

func Fn2050(m *base.Module, l0 int32) int32 {
	a := m.M
	var jn, g, jo, cO, jp, jq, jr, cP, cQ, bN, bY, cR, cS, cT, cU, cV int32
	var cW, bZ, js, jt, ju, jv, b0, cX, b1, cY, jw, cZ, b2, jx, c0, jy int32
	var c1, c2, c3, c4, c5, c6, c7, b3, E, a8, c8, c9, b4, jz, jA, aN int32
	var bO, aw, jB, jC, da, db, jD, dc, dd, b5, a9, jE, jF, b6, bP, b7 int32
	var b8, bQ, bR, b9, ca, bS, cb, jG, jH, de, df, bT, jI, bU, dg, dh int32
	var jJ, di, dj, cc, bV, dk, jK, dl, dm, cd, ce, dn, do, dp, dq, dr int32
	var cf, cg, jL, jM, jN, ds, L, jO, dt, jP, du, aO, jQ, dv, jR, dw int32
	var jS, dx, jT, dy, jU, dz, jV, jW, dA, ba, dB, dC, dD, dE, jX, jY int32
	var dF, jZ, j0, ch, j1, dG, j2, j3, j4, ci, j5, j6, j7, j8, cj, j9 int32
	var ka, dH, kb, kc, kd, ke, kf, kg, kh, ki, J, kj, ck, kk, kl, km int32
	var aP, dI, dJ, kn, ko, kp, dK, dL, dM, cl, kq, kr, aQ, dN, ks, kt int32
	var ku, dO, dP, dQ, cm, kv, kw, aR, dR, kx, ky, kz, dS, dT, dU, cn int32
	var kA, kB, aS, dV, kC, kD, kE, dW, dX, dY, bW, kF, kG, aT, dZ, kH int32
	var kI, kJ, d0, d1, d2, d3, kK, kL, ax, d4, kM, d5, aU, d6, d7, kN int32
	var kO, kP, d8, d9, ea, eb, ec, kQ, kR, ay, ed, kS, kT, aV, ee, ef int32
	var kU, kV, kW, eg, eh, ei, ej, kX, kY, W, kZ, ek, k0, el, k1, k2 int32
	var az, em, en, eo, ep, k3, k4, k5, eq, er, co, k6, k7, k8, k9, cp int32
	var la, lb, lc, ld, cq, le, lf, lg, lh, cr, li, lj, lk, ll, cs, lm int32
	var ln, lo, lp, ct, lq, lr, ls, lt, cu, lu, lv, lw, lx, es, ly, lz int32
	var bb, lA, lB, aW, et, eu, ev, ew, lC, lD, lE, ex, ey, ez, lF, lG int32
	var bc, lH, lI, aX, eA, eB, eC, eD, lJ, lK, lL, eE, eF, lM, lN, X int32
	var lO, eG, lP, eH, lQ, lR, I, eI, eJ, lS, lT, Y, lU, eK, lV, eL int32
	var lW, lX, N, eM, eN, eO, lY, lZ, Z, l1, eP, l2, eQ, l3, l4, aA int32
	var eR, eS, bd, eT, eU, eV, eW, l5, l6, aY, eX, eY, eZ, e0, e1, e2 int32
	var l7, l8, l9, e3, e4, ma, mb, aa, mc, e5, md, e6, me, mf, aZ, e7 int32
	var e8, mg, mh, a0, e9, fa, fb, fc, mi, mj, mk, fd, fe, ml, mm, ab int32
	var mn, ff, mo, fg, mp, mq, a1, fh, fi, mr, ms, a2, fj, fk, cv, fl int32
	var mt, mu, mv, fm, fn, mw, mx, ac, my, fo, mz, fp, mA, mB, O, fq int32
	var fr, mC, fs, mD, ft, mE, mF, aB, cw, fu, fv, fw, fx, mG, mH, mI int32
	var fy, fz, be, mJ, mK, mL, mM, aC, mN, fA, fB, mO, mP, mQ, fC, fD int32
	var bf, mR, mS, mT, mU, ad, mV, mW, cx, fE, fF, fG, mX, mY, mZ, fH int32
	var fI, fJ, cy, m0, fK, m1, f, fL, bg, m2, m3, m4, m5, P, m6, m7 int32
	var cz, fM, m8, m9, na, fN, nb, nc, fO, fP, fQ, fR, fS, bh, nd, ne int32
	var nf, ng, ae, nh, ni, nj, nk, fT, nl, nm, fU, fV, fW, fX, fY, bi int32
	var nn, no, np, nq, af, nr, ns, nt, nu, fZ, nv, nw, f0, f1, f2, f3 int32
	var f4, bj, nx, ny, nz, nA, Q, nB, nC, cA, f5, nD, nE, nF, f6, nG int32
	var nH, f7, f8, f9, ga, gb, bk, nI, nJ, nK, nL, ag, nM, nN, nO, nP int32
	var gc, nQ, nR, gd, ge, gf, gg, gh, bl, nS, nT, nU, nV, R, nW, nX int32
	var cB, gi, nY, nZ, n0, gj, n1, n2, gk, gl, gm, gn, gp, bm, n3, n4 int32
	var n5, n6, ah, n7, n8, n9, oa, gq, ob, oc, gr, gs, gt, gu, gv, od int32
	var oe, gw, of, aD, og, gx, gy, oh, oi, oj, gz, gA, gB, gC, gD, cC int32
	var ok, gE, ol, e, gF, bn, om, on, oo, op, ai, oq, or, os, ot, gG int32
	var ou, ov, gH, gI, gJ, gK, gL, bo, ow, ox, oy, oz, aj, oA, oB, oC int32
	var oD, gM, oE, oF, gN, gO, gP, gQ, gR, bp, oG, oH, oI, oJ, ak, oK int32
	var oL, oM, oN, gS, oO, oP, gT, gU, gV, gW, gX, bq, oQ, oR, oS, oT int32
	var al, oU, oV, oW, oX, gY, oY, oZ, gZ, g0, g1, g2, g3, br, o0, o1 int32
	var o2, o3, am, o4, o5, o6, o7, g4, o8, o9, g5, g6, g7, g8, g9, bs int32
	var pa, pb, pc, pd, an, pe, pf, pg, ph, ha, pi, pj, hb, hc, hd, he int32
	var hf, bt, pk, pl, pm, pn, ao, po, pp, pq, pr, hg, ps, pt, hh, hi int32
	var hj, hk, hl, bu, pu, pv, pw, px, ap, py, pz, pA, pB, hm, pC, pD int32
	var hn, ho, hp, hq, hr, bv, pE, pF, pG, pH, aq, pI, pJ, pK, pL, hs int32
	var pM, pN, ht, hu, hv, hw, hx, pO, pP, hy, pQ, aE, pR, cD, hz, pS int32
	var pT, pU, hA, hB, hC, hD, pV, B, hE, h, hF, hG, i, hH, hI, pW int32
	var d, hJ, hK, pX, pY, hL, hM, cE, j, hN, bw, pZ, p0, p1, p2, K int32
	var p3, p4, p5, cF, hO, p6, p7, p8, hP, p9, qa, hQ, hR, hS, hT, bx int32
	var qb, qc, qd, qe, ar, qf, qg, qh, qi, hU, qj, qk, hV, hW, hX, hY int32
	var by, ql, qm, qn, qo, S, qp, qq, cG, hZ, qr, qs, qt, h0, qu, qv int32
	var h1, h2, h3, h4, bz, qw, qx, qy, qz, T, qA, qB, qC, qD, qE, h5 int32
	var qF, qG, h6, h7, h8, h9, bA, qH, qI, qJ, qK, as, qL, qM, qN, qO int32
	var ia, qP, qQ, ib, ic, id, ie, bB, qR, qS, qT, qU, at, qV, qW, qX int32
	var qY, ig, qZ, q0, ih, ii, ij, ik, bC, q1, q2, q3, q4, U, q5, q6 int32
	var cH, il, q7, q8, q9, im, ra, rb, in, io, ip, iq, bD, rc, rd, re int32
	var rf, au, rg, rh, ri, rj, ir, rk, rl, is, it, iu, iv, bE, rm, rn int32
	var ro, rp, V, rq, rr, rs, rt, ru, iw, rv, rw, ix, iy, iz, rx, ry int32
	var av, rz, iA, iB, iC, iD, rA, rB, rC, iE, iF, iG, iH, iI, iJ, iK int32
	var iL, a3, iM, iN, rD, rE, rF, iO, iP, iQ, C, D, iR, iS, F, G int32
	var H, iT, iU, iV, iW, iX, iY, iZ, i0, i1, i2, cI, q, r, s, t int32
	var u, w, v, x, y, z, A, i3, i4, k, l, n, o, p, i5, i6 int32
	var bF, bG, bH, bI, cJ, aF, aG, aH, aI, aJ, i7, i8, bJ, bK, bL, bM int32
	var a4, a5, a6, a7, i9, ja, aK, aL, aM, jb, jc, jd, je, jf, rG, rH int32
	var rI, cK, cL, jg, jh, b, c, rJ, ji, rK, rL, cM, jj, bX, rM, jk int32
	var jl, rN, rO, rP, rQ, rR, rS, jm, cN int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = jw, mN, mV, m6, nh, nr, nB, nM, nW, n7, og, oq, oA, oK, oU, o4
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = pe, po, py, pI, pR, p3, p4, qf, qp, qA, qB, qL, qV, q5, rg, rq
	_, _ = rr, rz
	jn = m.G0
	g = jn - 256
	m.G0 = g
	jo = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[0])))
	if cO == 0 {
		goto aV
	}
	if cO != l0 {
		goto aW
	}
	cN = 0
o:
	m.G0 = g + 256
	return cN
aV:
	cP = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cP {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cP + 1
aX:
	cQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[0]))) = l0
	bN = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[1]))) = bN
	bY = 0
	if bN != 0 {
		goto aY
	}
	b = bY
	c = 1
a:
	rJ = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(rJ)+uint32(_consts[0])))
	if ji == 0 {
		goto aZ
	}
	rK = m.G1
	rL = *(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[1])))
	if b^1|base.B2i32(rL == 0) != 0 {
		bX = ji
		goto a0
	}
	cM = m.G1
	Fn2071(m, cM+44481, c, cM+2406)
	a = m.M
	jj = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[0])))
	if jj == 0 {
		goto h
	}
	bX = jj
a0:
	rM = m.G1
	*(*int32)(unsafe.Add(a, uint32(rM)+uint32(_consts[0]))) = 0
	jk = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < jk {
		goto h
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = jl
	if jl != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
h:
	rR = m.G1
	rS = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[0])))
	if rS != 0 {
		goto a1
	}
	jm = -1
a2:
	cN = jm
	goto o
aW:
	jp = m.G1
	jq = m.G6
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	m.Env.PyErr_SetString(m, jr, jp+104404)
	a = m.M
	cN = -1
	goto o
aY:
	cR = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < cR {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = cR + 1
a3:
	cS = m.G1
	cT = m.Env.PyImport_AddModuleRef(m, cS+21141)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[2]))) = cT
	if cT == 0 {
		b = bY
		c = 1
		goto a
	}
	cU = m.G1
	cV = m.Env.PyImport_AddModuleRef(m, cU+69297)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[3]))) = cV
	if cV == 0 {
		b = bY
		c = 1
		goto a
	}
	cW = 0
	bZ = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[0])))
	jt = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[2])))
	ju = m.Env.PyObject_SetAttrString(m, js, bZ+89047, jt)
	a = m.M
	if !(cW <= ju) {
		b = cW
		c = 1
		goto a
	}
	jv = m.G7
	b0 = *(*int32)(unsafe.Add(a, uint32(jv)))
	if b0&-65536 == 51314688 {
		goto a4
	}
	cX = 16
	*(*int32)(unsafe.Add(a, uint32(g+32))) = int32(uint32(b0) >> 24)
	*(*int32)(unsafe.Add(a, uint32(g+36))) = int32(uint32(b0)>>(uint(cX)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 64424509443
	b1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = b1 + 44486
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = b1 + 58501
	cY = g + 48
	jw = m.Env.PyOS_snprintf(m, cY, int32(200), b1+80033, g+cX)
	a = m.M
	cZ = 1
	b2 = 0
	jx = m.Env.PyErr_WarnEx(m, b2, cY, cZ)
	a = m.M
	if jx < b2 {
		b = b2
		c = cZ
		goto a
	}
a4:
	c0 = 0
	jy = m.G1
	c1 = m.Env.PyTuple_New(m, c0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[4]))) = c1
	if c1 == 0 {
		b = c0
		c = 1
		goto a
	}
	c2 = 0
	c3 = m.G1
	c4 = m.Env.PyBytes_FromStringAndSize(m, c3+107899, c2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[5]))) = c4
	if c4 == 0 {
		b = c2
		c = 1
		goto a
	}
	c5 = 0
	c6 = m.G1
	c7 = m.Env.PyUnicode_FromStringAndSize(m, c6+107899, c5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[6]))) = c7
	if c7 == 0 {
		b = c5
		c = 1
		goto a
	}
	b3 = 0
	E = m.Env.PyBytes_FromStringAndSize(m, b3, int32(5425))
	a = m.M
	if E == b3 {
		b = b3
		c = 1
		goto a
	}
	a8 = E + 16
	c8 = 0
	c9 = c8
	b4 = c8
a5:
	jz = m.G1
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(jz+208192+b4))))
	aN = c9
	bO = jA | 65280
	aw = b4 + 1
a6:
	if bO&1 == 0 {
		goto a7
	}
	jB = m.G1
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(jB+208192+aw))))
	*(*uint8)(unsafe.Add(a, uint32(a8+aN))) = uint8(jC)
	da = 1
	bQ = aN + da
	bR = aw + da
a8:
	if 5425 <= uint32(bQ) {
		goto a9
	}
	if bO&512 == 0 {
		c9 = bQ
		b4 = bR
		goto a5
	}
	aN = bQ
	bO = int32(uint32(bO) >> 1)
	aw = bR
	goto a6
a9:
	if bR != 3897 {
		goto ba
	}
	b9 = 0
	ca = b9
	bS = b9
	cb = b9
bb:
	jG = m.G1
	jH = int32(*(*uint16)(unsafe.Add(a, uint32(jG+207120+bS))))
	de = jH & 511
	df = 0
	bT = m.Env.PyUnicode_DecodeUTF8(m, a8+ca, de, df)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = bT
	if bT == df {
		bU = bT
		goto p
	}
	if uint32(cb) < 28 {
		bU = bT
		goto p
	}
	m.Env.PyUnicode_InternInPlace(m, g+48)
	a = m.M
	jI = *(*int32)(unsafe.Add(a, uint32(g)+48))
	bU = jI
p:
	if bU != 0 {
		goto bc
	}
	dg = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dg {
		goto q
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dh
	if dh != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
q:
	b = 0
	c = 1
	goto a
a7:
	db = aw + 2
	jD = m.G1
	dc = jD + 208192 + aw
	dd = int32(*(*int8)(unsafe.Add(a, uint32(dc))))
	b5 = dd & 255
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(dc+1))))
	if dd <= -1 {
		goto bd
	}
	b6 = db
	bP = a9
	b7 = b5
r:
	b8 = bP + 3
	if b8 == 0 {
		goto be
	}
	base.MemoryCopy(m, a8+aN, a8+(aN-(b7+bP))+-3, b8)
be:
	bQ = b8 + aN
	bR = b6
	goto a8
bd:
	if !(base.I32_extend8_s(a9) < 0) {
		b6 = db
		bP = a9 & 31
		b7 = a9<<2&384 + b5
		goto r
	}
	jE = m.G1
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(jE+208192+aw+2))))
	b6 = aw + 3
	bP = jF
	b7 = a9<<7&16256 + b5
	goto r
ba:
	rG = m.G1
	rH = m.G6
	rI = *(*int32)(unsafe.Add(a, uint32(rH)))
	m.Env.PyErr_SetString(m, rI, rG+78537)
	a = m.M
	cK = 0
	cL = 1
	jg = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < jg {
		b = cK
		c = cL
		goto a
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = jh
	if jh != 0 {
		b = cK
		c = cL
		goto a
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	b = cK
	c = cL
	goto a
bf:
	cc = di
	bV = -120
bg:
	dk = m.G1
	jK = int32(*(*uint16)(unsafe.Add(a, uint32(dk+208064+bV+120))))
	dl = jK & 1023
	dm = m.Env.PyBytes_FromStringAndSize(m, a8+cc, dl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dk+929636+bV+1356))) = dm
	if dm != 0 {
		goto bh
	}
	cd = 0
	ce = 1
	dn = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dn {
		b = cd
		c = ce
		goto a
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = do
	if do != 0 {
		b = cd
		c = ce
		goto a
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	b = cd
	c = ce
	goto a
bc:
	jJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(jJ+929636+bS+304))) = bU
	di = ca + de
	dj = cb + 1
	if dj != 233 {
		ca = di
		bS = bS + 4
		cb = dj
		goto bb
	}
	goto bf
bi:
	dq = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dq {
		goto s
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dr
	if dr != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
s:
	cf = 304
bj:
	cg = 1
	jL = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(jL+929636+cf)))
	jN = m.Env.PyObject_Hash(m, jM)
	a = m.M
	if jN == -1 {
		goto bk
	}
	ds = cf + 4
	if ds == 1356 {
		goto bl
	}
	cf = ds
	goto bj
bh:
	dp = bV + 4
	if dp != 0 {
		cc = cc + dl
		bV = dp
		goto bg
	}
	goto bi
bl:
	L = 0
	jO = m.G1
	dt = m.Env.PyLong_FromLong(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[7]))) = dt
	if dt == L {
		b = L
		c = cg
		goto a
	}
	jP = m.G1
	du = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[8]))) = du
	if du == 0 {
		b = L
		c = cg
		goto a
	}
	aO = 1
	jQ = m.G1
	dv = m.Env.PyLong_FromLong(m, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[9]))) = dv
	if dv == 0 {
		b = L
		c = aO
		goto a
	}
	jR = m.G1
	dw = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[10]))) = dw
	if dw == 0 {
		b = L
		c = aO
		goto a
	}
	jS = m.G1
	dx = m.Env.PyLong_FromLong(m, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[11]))) = dx
	if dx == 0 {
		b = L
		c = aO
		goto a
	}
	jT = m.G1
	dy = m.Env.PyLong_FromLong(m, int32(78))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[12]))) = dy
	if dy == 0 {
		b = L
		c = aO
		goto a
	}
	jU = m.G1
	dz = m.Env.PyLong_FromLong(m, int32(1000000))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[13]))) = dz
	if dz == 0 {
		b = L
		c = aO
		goto a
	}
	jV = m.Env.PyErr_Occurred(m)
	a = m.M
	if jV != 0 {
		goto f
	}
	jW = m.G8
	*(*int32)(unsafe.Add(a, uint32(g))) = jW
	dA = 1
	ba = m.Env.PyTuple_Pack(m, dA, g)
	a = m.M
	if ba == 0 {
		goto bm
	}
	dB = m.G1
	dC = Fn2051(m, 0, dB+735712, ba)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[14]))) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dD {
		dF = dC
		goto bn
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = dE
	if dE != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bo:
	jX = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[14])))
	dF = jY
bn:
	if dF != 0 {
		goto t
	}
bm:
	jZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if jZ == 0 {
		goto t
	}
	b = 1
	c = dA
	goto a
bk:
	b = 0
	c = cg
	goto a
f:
	jf = 1
	b = jf
	c = jf
	goto a
t:
	j0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j0 != 0 {
		goto f
	}
	ch = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[14])))
	dG = Fn2051(m, j1, ch+735800, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[15]))) = dG
	if dG != 0 {
		goto bp
	}
	j2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j2 != 0 {
		goto f
	}
bp:
	j3 = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[16])))
	if j4 == 0 {
		goto bq
	}
	ci = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[0])))
	j6 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[17])))
	j7 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[18])))
	j8 = m.Env.PyObject_SetAttr(m, j5, j6, j7)
	a = m.M
	if j8 < 0 {
		goto f
	}
bq:
	cj = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if cj == 0 {
		goto f
	}
	j9 = m.G1
	ka = m.Env.PyDict_GetItemString(m, cj, j9+44486)
	a = m.M
	if ka != 0 {
		goto br
	}
	dH = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[0])))
	kc = m.Env.PyDict_SetItemString(m, cj, dH+44486, kb)
	a = m.M
	if kc < 0 {
		goto f
	}
br:
	kd = Fn2052(m)
	a = m.M
	if kd < 0 {
		goto f
	}
	ke = Fn2053(m)
	a = m.M
	if ke < 0 {
		goto f
	}
	kf = Fn2054(m)
	a = m.M
	if kf < 0 {
		goto f
	}
	kg = Fn2055(m)
	a = m.M
	if kg < 0 {
		goto f
	}
	kh = Fn2056(m)
	a = m.M
	if kh < 0 {
		goto f
	}
	ki = Fn2057(m)
	a = m.M
	if ki < 0 {
		goto f
	}
	J = 1
	kj = Fn2058(m)
	a = m.M
	if !(0 <= kj) {
		b = J
		c = 1
		goto a
	}
	ck = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = kk
	kl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = kl
	km = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = km
	aP = Fn2059(m, g+48, 3)
	a = m.M
	if aP == 0 {
		b = J
		c = 7
		goto a
	}
	dI = 0
	dJ = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[1])))
	ko = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[22])))
	kp = m.Env.PyDict_SetItem(m, kn, ko, aP)
	a = m.M
	if dI <= kp {
		goto bs
	}
	dK = 0
	q = 7
	r = aP
	s = dI
	t = dK
	u = dK
c:
	w = q
	v = r
	x = s
	y = t
	z = u
	A = 0
e:
	i3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < i3 {
		goto u
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = i4
	if i4 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	if x == 0 {
		bF = w
		bG = y
		bH = z
		bI = A
		goto j
	}
	k = w
	l = x
	n = y
	o = z
	p = A
b:
	i5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < i5 {
		bF = k
		bG = n
		bH = o
		bI = p
		goto j
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = i6
	if i6 != 0 {
		bF = k
		bG = n
		bH = o
		bI = p
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	bF = k
	bG = n
	bH = o
	bI = p
j:
	cJ = 0
	if bG == cJ {
		bJ = bF
		bK = cJ
		bL = bH
		bM = bI
		goto k
	}
	aF = bF
	aG = cJ
	aH = bG
	aI = bH
	aJ = bI
i:
	i7 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < i7 {
		bJ = aF
		bK = aG
		bL = aI
		bM = aJ
		goto k
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = i8
	if i8 != 0 {
		bJ = aF
		bK = aG
		bL = aI
		bM = aJ
		goto k
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	bJ = aF
	bK = aG
	bL = aI
	bM = aJ
k:
	if bL == 0 {
		aK = bJ
		aL = bK
		aM = bM
		goto l
	}
	a4 = bJ
	a5 = bK
	a6 = bL
	a7 = bM
m:
	i9 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < i9 {
		aK = a4
		aL = a5
		aM = a7
		goto l
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = ja
	if ja != 0 {
		aK = a4
		aL = a5
		aM = a7
		goto l
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	aK = a4
	aL = a5
	aM = a7
l:
	if aL == 0 {
		goto n
	}
	jb = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < jb {
		goto n
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = jc
	if jc != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
n:
	if aM == 0 {
		b = J
		c = aK
		goto a
	}
	jd = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < jd {
		b = J
		c = aK
		goto a
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = je
	if je != 0 {
		b = J
		c = aK
		goto a
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	b = J
	c = aK
	goto a
bs:
	dL = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dL {
		goto v
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dM
	if dM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
v:
	cl = 0
	kq = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[23])))
	aQ = Fn2060(m, kr, cl, cl)
	a = m.M
	if aQ == 0 {
		b = J
		c = 13
		goto a
	}
	dN = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[1])))
	kt = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[23])))
	ku = m.Env.PyDict_SetItem(m, ks, kt, aQ)
	a = m.M
	if !(0 <= ku) {
		dO = 0
		q = 13
		r = aQ
		s = cl
		t = dO
		u = dO
		goto c
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dP {
		goto w
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dQ
	if dQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
w:
	cm = 0
	kv = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[24])))
	aR = Fn2060(m, kw, cm, cm)
	a = m.M
	if aR == 0 {
		b = J
		c = 14
		goto a
	}
	dR = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[1])))
	ky = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[24])))
	kz = m.Env.PyDict_SetItem(m, kx, ky, aR)
	a = m.M
	if !(0 <= kz) {
		dS = 0
		q = 14
		r = aR
		s = cm
		t = dS
		u = dS
		goto c
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dT {
		goto x
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = dU
	if dU != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
x:
	cn = 0
	kA = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[25])))
	aS = Fn2060(m, kB, cn, cn)
	a = m.M
	if aS == 0 {
		b = J
		c = 16
		goto a
	}
	dV = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[1])))
	kD = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[26])))
	kE = m.Env.PyDict_SetItem(m, kC, kD, aS)
	a = m.M
	if !(0 <= kE) {
		dW = 0
		q = 16
		r = aS
		s = cn
		t = dW
		u = dW
		goto c
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dX {
		goto y
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = dY
	if dY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
y:
	bW = 0
	kF = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[27])))
	aT = Fn2060(m, kG, bW, bW)
	a = m.M
	if aT == 0 {
		b = J
		c = 17
		goto a
	}
	dZ = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[1])))
	kI = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[26])))
	kJ = m.Env.PyDict_SetItem(m, kH, kI, aT)
	a = m.M
	if !(0 <= kJ) {
		d0 = 0
		q = 17
		r = aT
		s = bW
		t = d0
		u = d0
		goto c
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < d1 {
		goto z
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = d2
	if d2 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
z:
	d3 = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = kK
	kL = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[29])))
	ax = Fn2060(m, kL, g+48, 1)
	a = m.M
	if ax == 0 {
		b = 1
		c = 19
		goto a
	}
	d4 = 19
	kM = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[28])))
	aU = Fn2061(m, ax, d5)
	a = m.M
	if aU == 0 {
		d6 = 0
		q = d4
		r = ax
		s = bW
		t = d6
		u = d6
		goto c
	}
	d7 = 0
	kN = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[1])))
	kP = m.Env.PyDict_SetItem(m, kO, d5, aU)
	a = m.M
	if !(d7 <= kP) {
		q = d4
		r = ax
		s = aU
		t = d7
		u = 0
		goto c
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < d8 {
		goto A
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = d9
	if d9 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
A:
	ea = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ea {
		goto B
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = eb
	if eb != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
B:
	ec = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = kQ
	kR = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[26])))
	ay = Fn2060(m, kR, g+48, 1)
	a = m.M
	if ay == 0 {
		b = 1
		c = 20
		goto a
	}
	ed = 20
	kS = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[30])))
	aV = Fn2061(m, ay, kT)
	a = m.M
	if aV == 0 {
		i1 = ed
		i2 = ay
		goto C
	}
	ee = 0
	ef = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[1])))
	kV = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[31])))
	kW = m.Env.PyDict_SetItem(m, kU, kV, aV)
	a = m.M
	if ee <= kW {
		goto bt
	}
	q = ed
	r = ay
	s = aV
	t = ee
	u = 0
	goto c
C:
	cI = 0
	q = i1
	r = i2
	s = cI
	t = cI
	u = cI
	goto c
bt:
	eg = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eg {
		goto D
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eh
	if eh != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
D:
	ei = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ei {
		goto E
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ej
	if ej != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
E:
	kX = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[31])))
	W = Fn2062(m, kY)
	a = m.M
	if W == 0 {
		b = 1
		c = 21
		goto a
	}
	kZ = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[32])))
	k0 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	el = *(*int32)(unsafe.Add(a, uint32(k0)+72))
	if el == 0 {
		goto bu
	}
	k1 = m.T0[el].(func(*base.Module, int32, int32) int32)(m, W, ek)
	a = m.M
	az = k1
bv:
	if az != 0 {
		goto bw
	}
	i1 = 21
	i2 = W
	goto C
bu:
	k2 = m.Env.PyObject_GetAttr(m, W, ek)
	a = m.M
	az = k2
	goto bv
bw:
	em = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < em {
		goto F
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = en
	if en != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
F:
	eo = 0
	ep = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[1])))
	k4 = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[32])))
	k5 = m.Env.PyDict_SetItem(m, k3, k4, az)
	a = m.M
	if eo <= k5 {
		goto bx
	}
	F = 21
	G = az
	H = eo
g:
	iT = 0
	k = F
	l = G
	n = H
	o = iT
	p = iT
	goto b
G:
	b = 1
	c = 35
	goto a
H:
	i0 = 0
	aF = iX
	aG = i0
	aH = iY
	aI = i0
	aJ = iZ
	goto i
I:
	iW = 0
	a4 = iU
	a5 = iW
	a6 = iV
	a7 = iW
	goto m
J:
	b = 1
	c = 48
	goto a
K:
	b = 1
	c = 52
	goto a
bx:
	eq = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eq {
		goto L
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = er
	if er != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
L:
	co = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[1])))
	k7 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[33])))
	k8 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[34])))
	k9 = m.Env.PyDict_SetItem(m, k6, k7, k8)
	a = m.M
	if !(0 <= k9) {
		b = 1
		c = 23
		goto a
	}
	cp = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[1])))
	lb = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[35])))
	lc = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[36])))
	ld = m.Env.PyDict_SetItem(m, la, lb, lc)
	a = m.M
	if !(0 <= ld) {
		b = 1
		c = 24
		goto a
	}
	cq = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[1])))
	lf = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[37])))
	lg = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[38])))
	lh = m.Env.PyDict_SetItem(m, le, lf, lg)
	a = m.M
	if !(0 <= lh) {
		b = 1
		c = 25
		goto a
	}
	cr = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[1])))
	lj = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[39])))
	lk = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[40])))
	ll = m.Env.PyDict_SetItem(m, li, lj, lk)
	a = m.M
	if !(0 <= ll) {
		b = 1
		c = 26
		goto a
	}
	cs = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[1])))
	ln = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[41])))
	lo = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[42])))
	lp = m.Env.PyDict_SetItem(m, lm, ln, lo)
	a = m.M
	if !(0 <= lp) {
		b = 1
		c = 27
		goto a
	}
	ct = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[1])))
	lr = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[43])))
	ls = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[12])))
	lt = m.Env.PyDict_SetItem(m, lq, lr, ls)
	a = m.M
	if !(0 <= lt) {
		b = 1
		c = 28
		goto a
	}
	cu = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[1])))
	lv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[44])))
	lw = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[45])))
	lx = m.Env.PyDict_SetItem(m, lu, lv, lw)
	a = m.M
	if !(0 <= lx) {
		b = 1
		c = 29
		goto a
	}
	es = 31
	ly = m.G1
	lz = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[32])))
	bb = Fn2062(m, lz)
	a = m.M
	if bb == 0 {
		b = 1
		c = es
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = 0
	lA = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = lB
	aW = Fn2063(m, bb, g+52, -2147483647)
	a = m.M
	et = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < et {
		goto M
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = eu
	if eu != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
M:
	if aW == 0 {
		b = 1
		c = es
		goto a
	}
	ev = 0
	ew = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[1])))
	lD = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[47])))
	lE = m.Env.PyDict_SetItem(m, lC, lD, aW)
	a = m.M
	if !(ev <= lE) {
		F = 31
		G = aW
		H = ev
		goto g
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ex {
		goto N
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ey
	if ey != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
N:
	ez = 32
	lF = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[32])))
	bc = Fn2062(m, lG)
	a = m.M
	if bc == 0 {
		b = 1
		c = ez
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = 0
	lH = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = lI
	aX = Fn2063(m, bc, g+52, -2147483647)
	a = m.M
	eA = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < eA {
		goto O
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = eB
	if eB != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
O:
	if aX == 0 {
		b = 1
		c = ez
		goto a
	}
	eC = 0
	eD = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[1])))
	lK = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[49])))
	lL = m.Env.PyDict_SetItem(m, lJ, lK, aX)
	a = m.M
	if !(eC <= lL) {
		F = 32
		G = aX
		H = eC
		goto g
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eE {
		goto P
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eF
	if eF != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
P:
	lM = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[23])))
	X = Fn2062(m, lN)
	a = m.M
	if X == 0 {
		goto G
	}
	lO = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[50])))
	lP = *(*int32)(unsafe.Add(a, uint32(X)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(lP)+72))
	if eH == 0 {
		goto by
	}
	lQ = m.T0[eH].(func(*base.Module, int32, int32) int32)(m, X, eG)
	a = m.M
	I = lQ
bz:
	if I != 0 {
		goto bA
	}
	iX = 35
	iY = X
	iZ = 0
	goto H
by:
	lR = m.Env.PyObject_GetAttr(m, X, eG)
	a = m.M
	I = lR
	goto bz
bA:
	eI = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eI {
		goto Q
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eJ
	if eJ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
Q:
	lS = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[23])))
	Y = Fn2062(m, lT)
	a = m.M
	if Y == 0 {
		iU = 43
		iV = I
		goto I
	}
	lU = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[51])))
	lV = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(lV)+72))
	if eL == 0 {
		goto bB
	}
	lW = m.T0[eL].(func(*base.Module, int32, int32) int32)(m, Y, eK)
	a = m.M
	N = lW
bC:
	if N != 0 {
		goto bD
	}
	eM = 0
	aF = 43
	aG = eM
	aH = Y
	aI = I
	aJ = eM
	goto i
bB:
	lX = m.Env.PyObject_GetAttr(m, Y, eK)
	a = m.M
	N = lX
	goto bC
bD:
	eN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eN {
		goto R
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eO
	if eO != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
R:
	lY = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[23])))
	Z = Fn2062(m, lZ)
	a = m.M
	if Z == 0 {
		a4 = 43
		a5 = N
		a6 = I
		a7 = 0
		goto m
	}
	l1 = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[52])))
	l2 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if eQ == 0 {
		goto bE
	}
	l3 = m.T0[eQ].(func(*base.Module, int32, int32) int32)(m, Z, eP)
	a = m.M
	aA = l3
bF:
	if aA != 0 {
		goto bG
	}
	aF = 43
	aG = N
	aH = Z
	aI = I
	aJ = 0
	goto i
bE:
	l4 = m.Env.PyObject_GetAttr(m, Z, eP)
	a = m.M
	aA = l4
	goto bF
bG:
	eR = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eR {
		goto S
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eS
	if eS != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
S:
	bd = Fn2064(m, N, aA)
	a = m.M
	if bd == 0 {
		a4 = 43
		a5 = N
		a6 = I
		a7 = aA
		goto m
	}
	eT = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eT {
		goto T
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eU
	if eU != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
T:
	eV = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eV {
		goto U
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eW
	if eW != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = 0
	l5 = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = l6
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = bd
	aY = Fn2063(m, I, g+52, -2147483646)
	a = m.M
	eX = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < eX {
		goto V
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = eY
	if eY != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
V:
	eZ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eZ {
		goto W
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = e0
	if e0 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
W:
	if aY == 0 {
		goto G
	}
	e1 = 0
	e2 = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[1])))
	l8 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[54])))
	l9 = m.Env.PyDict_SetItem(m, l7, l8, aY)
	a = m.M
	if !(e1 <= l9) {
		F = 35
		G = aY
		H = e1
		goto g
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < e3 {
		goto X
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = e4
	if e4 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
X:
	ma = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[23])))
	aa = Fn2062(m, mb)
	a = m.M
	if aa == 0 {
		goto J
	}
	mc = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[50])))
	md = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(md)+72))
	if e6 == 0 {
		goto bH
	}
	me = m.T0[e6].(func(*base.Module, int32, int32) int32)(m, aa, e5)
	a = m.M
	aZ = me
bI:
	if aZ != 0 {
		goto bJ
	}
	iX = 48
	iY = aa
	iZ = 0
	goto H
bH:
	mf = m.Env.PyObject_GetAttr(m, aa, e5)
	a = m.M
	aZ = mf
	goto bI
bJ:
	e7 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < e7 {
		goto Y
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = e8
	if e8 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = 0
	mg = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = mh
	a0 = Fn2063(m, aZ, g+52, -2147483647)
	a = m.M
	e9 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < e9 {
		goto Z
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fa
	if fa != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
Z:
	if a0 == 0 {
		goto J
	}
	fb = 0
	fc = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[1])))
	mj = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[56])))
	mk = m.Env.PyDict_SetItem(m, mi, mj, a0)
	a = m.M
	if !(fb <= mk) {
		F = 48
		G = a0
		H = fb
		goto g
	}
	fd = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fd {
		goto aa
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fe
	if fe != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aa:
	ml = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[23])))
	ab = Fn2062(m, mm)
	a = m.M
	if ab == 0 {
		goto K
	}
	mn = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[50])))
	mo = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(mo)+72))
	if fg == 0 {
		goto bK
	}
	mp = m.T0[fg].(func(*base.Module, int32, int32) int32)(m, ab, ff)
	a = m.M
	a1 = mp
bL:
	if a1 != 0 {
		goto bM
	}
	iU = 52
	iV = ab
	goto I
bK:
	mq = m.Env.PyObject_GetAttr(m, ab, ff)
	a = m.M
	a1 = mq
	goto bL
bM:
	fh = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fh {
		goto ab
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fi
	if fi != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = 0
	mr = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = ms
	a2 = Fn2063(m, a1, g+52, -2147483647)
	a = m.M
	fj = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fj {
		goto ac
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fk
	if fk != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
ac:
	if a2 == 0 {
		goto K
	}
	cv = 0
	fl = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[1])))
	mu = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[58])))
	mv = m.Env.PyDict_SetItem(m, mt, mu, a2)
	a = m.M
	if !(cv <= mv) {
		F = 52
		G = a2
		H = cv
		goto g
	}
	fm = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fm {
		goto ad
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fn
	if fn != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
ad:
	mw = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[26])))
	ac = Fn2062(m, mx)
	a = m.M
	if ac == 0 {
		b = 1
		c = 56
		goto a
	}
	my = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[59])))
	mz = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(mz)+72))
	if fp == 0 {
		goto bN
	}
	mA = m.T0[fp].(func(*base.Module, int32, int32) int32)(m, ac, fo)
	a = m.M
	O = mA
bO:
	if O == 0 {
		iR = ac
		iS = cv
		goto ae
	}
	fq = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fq {
		goto af
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fr
	if fr != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
af:
	mC = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[60])))
	mD = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(mD)+72))
	if ft == 0 {
		goto bP
	}
	mE = m.T0[ft].(func(*base.Module, int32, int32) int32)(m, O, fs)
	a = m.M
	aB = mE
bQ:
	if aB != 0 {
		goto bR
	}
	cw = 0
	aF = 56
	aG = cw
	aH = O
	aI = cw
	aJ = cw
	goto i
bN:
	mB = m.Env.PyObject_GetAttr(m, ac, fo)
	a = m.M
	O = mB
	goto bO
ae:
	F = 56
	G = iR
	H = iS
	goto g
bP:
	mF = m.Env.PyObject_GetAttr(m, O, fs)
	a = m.M
	aB = mF
	goto bQ
bR:
	fu = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fu {
		goto ag
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fv
	if fv != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ag:
	fw = 0
	fx = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[1])))
	mH = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[60])))
	mI = m.Env.PyDict_SetItem(m, mG, mH, aB)
	a = m.M
	if mI < fw {
		iR = aB
		iS = fw
		goto ae
	}
	fy = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fy {
		goto ah
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fz
	if fz != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ah:
	be = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[20])))
	mK = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[61])))
	mL = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[1])))
	mM = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[62])))
	aC = Fn2065(m, be+735280, mJ, mK, mL, mM)
	a = m.M
	if aC == 0 {
		b = 1
		c = 59
		goto a
	}
	mN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aC)
	a = m.M
	fA = 0
	fB = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[1])))
	mP = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[20])))
	mQ = m.Env.PyDict_SetItem(m, mO, mP, aC)
	a = m.M
	if !(fA <= mQ) {
		F = 59
		G = aC
		H = fA
		goto g
	}
	fC = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fC {
		goto ai
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fD
	if fD != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ai:
	bf = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[21])))
	mS = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[61])))
	mT = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[1])))
	mU = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[63])))
	ad = Fn2065(m, bf+735296, mR, mS, mT, mU)
	a = m.M
	if ad == 0 {
		b = 1
		c = 159
		goto a
	}
	mV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	mW = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(ad)+64)) = cx
	fE = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < fE {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = fE + 1
bS:
	fF = 0
	fG = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[1])))
	mY = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[21])))
	mZ = m.Env.PyDict_SetItem(m, mX, mY, ad)
	a = m.M
	if !(fF <= mZ) {
		F = 159
		G = ad
		H = fF
		goto g
	}
	fH = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fH {
		goto aj
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fI
	if fI != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aj:
	fJ = 0
	cy = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[4])))
	fK = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[19])))
	m1 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[61])))
	f = Fn2066(m, fJ, m0, fK, fK, m1)
	a = m.M
	if f == 0 {
		b = 1
		c = 184
		goto a
	}
	fL = 185
	bg = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[65])))
	m3 = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[61])))
	m4 = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[1])))
	m5 = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[66])))
	P = Fn2065(m, bg+735312, m2, m3, m4, m5)
	a = m.M
	if P == 0 {
		F = fL
		G = f
		H = fJ
		goto g
	}
	m6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	m7 = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(P)+64)) = cz
	fM = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < fM {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = fM + 1
bT:
	m8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m9 = m.G9
	na = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[68])))
	if m8 != m9 {
		goto bU
	}
	nb = m.Env.PyDict_SetItem(m, f, fN, P)
	a = m.M
	fO = nb
bV:
	fP = 0
	if fP <= fO {
		goto bW
	}
	k = fL
	l = f
	n = P
	o = fP
	p = 0
	goto b
bU:
	nc = m.Env.PyObject_SetItem(m, f, fN, P)
	a = m.M
	fO = nc
	goto bV
bW:
	fQ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fQ {
		goto ak
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fR
	if fR != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ak:
	fS = 232
	bh = m.G1
	nd = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[69])))
	ne = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[61])))
	nf = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[1])))
	ng = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[70])))
	ae = Fn2065(m, bh+735328, nd, ne, nf, ng)
	a = m.M
	if ae == 0 {
		C = fS
		D = f
		goto d
	}
	nh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	ni = *(*int32)(unsafe.Add(a, uint32(f)+4))
	nj = m.G9
	nk = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[71])))
	if ni != nj {
		goto bX
	}
	nl = m.Env.PyDict_SetItem(m, f, fT, ae)
	a = m.M
	fU = nl
bY:
	fV = 0
	if fV <= fU {
		goto bZ
	}
	k = fS
	l = f
	n = ae
	o = fV
	p = 0
	goto b
d:
	F = C
	G = D
	H = 0
	goto g
bX:
	nm = m.Env.PyObject_SetItem(m, f, fT, ae)
	a = m.M
	fU = nm
	goto bY
bZ:
	fW = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fW {
		goto al
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fX
	if fX != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
al:
	fY = 264
	bi = m.G1
	nn = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[72])))
	no = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[61])))
	np = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[1])))
	nq = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[73])))
	af = Fn2065(m, bi+735344, nn, no, np, nq)
	a = m.M
	if af == 0 {
		C = fY
		D = f
		goto d
	}
	nr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	ns = *(*int32)(unsafe.Add(a, uint32(f)+4))
	nt = m.G9
	nu = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[74])))
	if ns != nt {
		goto b0
	}
	nv = m.Env.PyDict_SetItem(m, f, fZ, af)
	a = m.M
	f0 = nv
b1:
	f1 = 0
	if f1 <= f0 {
		goto b2
	}
	k = fY
	l = f
	n = af
	o = f1
	p = 0
	goto b
b0:
	nw = m.Env.PyObject_SetItem(m, f, fZ, af)
	a = m.M
	f0 = nw
	goto b1
b2:
	f2 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < f2 {
		goto am
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = f3
	if f3 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
am:
	f4 = 270
	bj = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[75])))
	ny = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[61])))
	nz = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[1])))
	nA = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[76])))
	Q = Fn2065(m, bj+735360, nx, ny, nz, nA)
	a = m.M
	if Q == 0 {
		C = f4
		D = f
		goto d
	}
	nB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Q)
	a = m.M
	nC = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(Q)+64)) = cA
	f5 = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < f5 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = f5 + 1
b3:
	nD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	nE = m.G9
	nF = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[78])))
	if nD != nE {
		goto b4
	}
	nG = m.Env.PyDict_SetItem(m, f, f6, Q)
	a = m.M
	f7 = nG
b5:
	f8 = 0
	if f8 <= f7 {
		goto b6
	}
	k = f4
	l = f
	n = Q
	o = f8
	p = 0
	goto b
b4:
	nH = m.Env.PyObject_SetItem(m, f, f6, Q)
	a = m.M
	f7 = nH
	goto b5
b6:
	f9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < f9 {
		goto an
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ga
	if ga != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
an:
	gb = 313
	bk = m.G1
	nI = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[79])))
	nJ = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[61])))
	nK = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[1])))
	nL = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[80])))
	ag = Fn2065(m, bk+735376, nI, nJ, nK, nL)
	a = m.M
	if ag == 0 {
		C = gb
		D = f
		goto d
	}
	nM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	nN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	nO = m.G9
	nP = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[81])))
	if nN != nO {
		goto b7
	}
	nQ = m.Env.PyDict_SetItem(m, f, gc, ag)
	a = m.M
	gd = nQ
b8:
	ge = 0
	if ge <= gd {
		goto b9
	}
	k = gb
	l = f
	n = ag
	o = ge
	p = 0
	goto b
b7:
	nR = m.Env.PyObject_SetItem(m, f, gc, ag)
	a = m.M
	gd = nR
	goto b8
b9:
	gf = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gf {
		goto ao
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gg
	if gg != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ao:
	gh = 318
	bl = m.G1
	nS = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[82])))
	nT = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[61])))
	nU = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[1])))
	nV = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[83])))
	R = Fn2065(m, bl+735392, nS, nT, nU, nV)
	a = m.M
	if R == 0 {
		C = gh
		D = f
		goto d
	}
	nW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	nX = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(R)+64)) = cB
	gi = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < gi {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = gi + 1
ca:
	nY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	nZ = m.G9
	n0 = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[85])))
	if nY != nZ {
		goto cb
	}
	n1 = m.Env.PyDict_SetItem(m, f, gj, R)
	a = m.M
	gk = n1
cc:
	gl = 0
	if gl <= gk {
		goto cd
	}
	k = gh
	l = f
	n = R
	o = gl
	p = 0
	goto b
cb:
	n2 = m.Env.PyObject_SetItem(m, f, gj, R)
	a = m.M
	gk = n2
	goto cc
cd:
	gm = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gm {
		goto ap
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gn
	if gn != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ap:
	gp = 398
	bm = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[86])))
	n4 = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[61])))
	n5 = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[1])))
	n6 = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[87])))
	ah = Fn2065(m, bm+735408, n3, n4, n5, n6)
	a = m.M
	if ah == 0 {
		C = gp
		D = f
		goto d
	}
	n7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ah)
	a = m.M
	n8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	n9 = m.G9
	oa = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[88])))
	if n8 != n9 {
		goto ce
	}
	ob = m.Env.PyDict_SetItem(m, f, gq, ah)
	a = m.M
	gr = ob
cf:
	gs = 0
	if gs <= gr {
		goto cg
	}
	k = gp
	l = f
	n = ah
	o = gs
	p = 0
	goto b
ce:
	oc = m.Env.PyObject_SetItem(m, f, gq, ah)
	a = m.M
	gr = oc
	goto cf
cg:
	gt = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gt {
		goto aq
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gu
	if gu != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aq:
	gv = m.G1
	od = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[4])))
	oe = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[19])))
	gw = 184
	of = m.G8
	aD = Fn2067(m, of, oe, od, f)
	a = m.M
	if aD == 0 {
		C = gw
		D = f
		goto d
	}
	og = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aD)
	a = m.M
	gx = 0
	gy = m.G1
	oh = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[1])))
	oi = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[19])))
	oj = m.Env.PyDict_SetItem(m, oh, oi, aD)
	a = m.M
	if !(gx <= oj) {
		k = gw
		l = f
		n = aD
		o = gx
		p = 0
		goto b
	}
	gz = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gz {
		goto ar
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = gA
	if gA != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ar:
	gB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gB {
		goto as
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gC
	if gC != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
as:
	gD = 0
	cC = m.G1
	ok = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[4])))
	gE = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[89])))
	ol = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[61])))
	e = Fn2066(m, gD, ok, gE, gE, ol)
	a = m.M
	if e == 0 {
		b = 1
		c = 417
		goto a
	}
	gF = 418
	bn = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[90])))
	on = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[61])))
	oo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[1])))
	op = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[91])))
	ai = Fn2065(m, bn+735424, om, on, oo, op)
	a = m.M
	if ai == 0 {
		F = gF
		G = e
		H = gD
		goto g
	}
	oq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ai)
	a = m.M
	or = *(*int32)(unsafe.Add(a, uint32(e)+4))
	os = m.G9
	ot = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(ot)+uint32(_consts[68])))
	if or != os {
		goto ch
	}
	ou = m.Env.PyDict_SetItem(m, e, gG, ai)
	a = m.M
	gH = ou
ci:
	gI = 0
	if gI <= gH {
		goto cj
	}
	k = gF
	l = e
	n = ai
	o = gI
	p = 0
	goto b
ch:
	ov = m.Env.PyObject_SetItem(m, e, gG, ai)
	a = m.M
	gH = ov
	goto ci
cj:
	gJ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gJ {
		goto at
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gK
	if gK != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
at:
	gL = 426
	bo = m.G1
	ow = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[92])))
	ox = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[61])))
	oy = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[1])))
	oz = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[93])))
	aj = Fn2065(m, bo+735440, ow, ox, oy, oz)
	a = m.M
	if aj == 0 {
		C = gL
		D = e
		goto d
	}
	oA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aj)
	a = m.M
	oB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	oC = m.G9
	oD = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[94])))
	if oB != oC {
		goto ck
	}
	oE = m.Env.PyDict_SetItem(m, e, gM, aj)
	a = m.M
	gN = oE
cl:
	gO = 0
	if gO <= gN {
		goto cm
	}
	k = gL
	l = e
	n = aj
	o = gO
	p = 0
	goto b
ck:
	oF = m.Env.PyObject_SetItem(m, e, gM, aj)
	a = m.M
	gN = oF
	goto cl
cm:
	gP = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gP {
		goto au
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gQ
	if gQ != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
au:
	gR = 430
	bp = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[95])))
	oH = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[61])))
	oI = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[1])))
	oJ = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[96])))
	ak = Fn2065(m, bp+735456, oG, oH, oI, oJ)
	a = m.M
	if ak == 0 {
		C = gR
		D = e
		goto d
	}
	oK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ak)
	a = m.M
	oL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	oM = m.G9
	oN = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[71])))
	if oL != oM {
		goto cn
	}
	oO = m.Env.PyDict_SetItem(m, e, gS, ak)
	a = m.M
	gT = oO
co:
	gU = 0
	if gU <= gT {
		goto cp
	}
	k = gR
	l = e
	n = ak
	o = gU
	p = 0
	goto b
cn:
	oP = m.Env.PyObject_SetItem(m, e, gS, ak)
	a = m.M
	gT = oP
	goto co
cp:
	gV = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gV {
		goto av
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gW
	if gW != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
av:
	gX = 433
	bq = m.G1
	oQ = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[97])))
	oR = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[61])))
	oS = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[1])))
	oT = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[98])))
	al = Fn2065(m, bq+735472, oQ, oR, oS, oT)
	a = m.M
	if al == 0 {
		C = gX
		D = e
		goto d
	}
	oU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, al)
	a = m.M
	oV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	oW = m.G9
	oX = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[99])))
	if oV != oW {
		goto cq
	}
	oY = m.Env.PyDict_SetItem(m, e, gY, al)
	a = m.M
	gZ = oY
cr:
	g0 = 0
	if g0 <= gZ {
		goto cs
	}
	k = gX
	l = e
	n = al
	o = g0
	p = 0
	goto b
cq:
	oZ = m.Env.PyObject_SetItem(m, e, gY, al)
	a = m.M
	gZ = oZ
	goto cr
cs:
	g1 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < g1 {
		goto aw
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = g2
	if g2 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aw:
	g3 = 444
	br = m.G1
	o0 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[100])))
	o1 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[61])))
	o2 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[1])))
	o3 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[101])))
	am = Fn2065(m, br+735488, o0, o1, o2, o3)
	a = m.M
	if am == 0 {
		C = g3
		D = e
		goto d
	}
	o4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	o5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	o6 = m.G9
	o7 = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[102])))
	if o5 != o6 {
		goto ct
	}
	o8 = m.Env.PyDict_SetItem(m, e, g4, am)
	a = m.M
	g5 = o8
cu:
	g6 = 0
	if g6 <= g5 {
		goto cv
	}
	k = g3
	l = e
	n = am
	o = g6
	p = 0
	goto b
ct:
	o9 = m.Env.PyObject_SetItem(m, e, g4, am)
	a = m.M
	g5 = o9
	goto cu
cv:
	g7 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < g7 {
		goto ax
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = g8
	if g8 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ax:
	g9 = 447
	bs = m.G1
	pa = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[103])))
	pb = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[61])))
	pc = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[1])))
	pd = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[104])))
	an = Fn2065(m, bs+735504, pa, pb, pc, pd)
	a = m.M
	if an == 0 {
		C = g9
		D = e
		goto d
	}
	pe = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	pf = *(*int32)(unsafe.Add(a, uint32(e)+4))
	pg = m.G9
	ph = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[105])))
	if pf != pg {
		goto cw
	}
	pi = m.Env.PyDict_SetItem(m, e, ha, an)
	a = m.M
	hb = pi
cx:
	hc = 0
	if hc <= hb {
		goto cy
	}
	k = g9
	l = e
	n = an
	o = hc
	p = 0
	goto b
cw:
	pj = m.Env.PyObject_SetItem(m, e, ha, an)
	a = m.M
	hb = pj
	goto cx
cy:
	hd = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hd {
		goto ay
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = he
	if he != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ay:
	hf = 484
	bt = m.G1
	pk = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[106])))
	pl = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[61])))
	pm = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[1])))
	pn = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[107])))
	ao = Fn2065(m, bt+735520, pk, pl, pm, pn)
	a = m.M
	if ao == 0 {
		C = hf
		D = e
		goto d
	}
	po = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ao)
	a = m.M
	pp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	pq = m.G9
	pr = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[108])))
	if pp != pq {
		goto cz
	}
	ps = m.Env.PyDict_SetItem(m, e, hg, ao)
	a = m.M
	hh = ps
cA:
	hi = 0
	if hi <= hh {
		goto cB
	}
	k = hf
	l = e
	n = ao
	o = hi
	p = 0
	goto b
cz:
	pt = m.Env.PyObject_SetItem(m, e, hg, ao)
	a = m.M
	hh = pt
	goto cA
cB:
	hj = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < hj {
		goto az
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = hk
	if hk != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
az:
	hl = 490
	bu = m.G1
	pu = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[109])))
	pv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[61])))
	pw = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[1])))
	px = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[110])))
	ap = Fn2065(m, bu+735536, pu, pv, pw, px)
	a = m.M
	if ap == 0 {
		C = hl
		D = e
		goto d
	}
	py = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	pz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	pA = m.G9
	pB = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[111])))
	if pz != pA {
		goto cC
	}
	pC = m.Env.PyDict_SetItem(m, e, hm, ap)
	a = m.M
	hn = pC
cD:
	ho = 0
	if ho <= hn {
		goto cE
	}
	k = hl
	l = e
	n = ap
	o = ho
	p = 0
	goto b
cC:
	pD = m.Env.PyObject_SetItem(m, e, hm, ap)
	a = m.M
	hn = pD
	goto cD
cE:
	hp = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hp {
		goto aA
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hq
	if hq != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aA:
	hr = 512
	bv = m.G1
	pE = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[112])))
	pF = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[61])))
	pG = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[1])))
	pH = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[113])))
	aq = Fn2065(m, bv+735552, pE, pF, pG, pH)
	a = m.M
	if aq == 0 {
		C = hr
		D = e
		goto d
	}
	pI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	pJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	pK = m.G9
	pL = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[114])))
	if pJ != pK {
		goto cF
	}
	pM = m.Env.PyDict_SetItem(m, e, hs, aq)
	a = m.M
	ht = pM
cG:
	hu = 0
	if hu <= ht {
		goto cH
	}
	k = hr
	l = e
	n = aq
	o = hu
	p = 0
	goto b
cF:
	pN = m.Env.PyObject_SetItem(m, e, hs, aq)
	a = m.M
	ht = pN
	goto cG
cH:
	hv = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hv {
		goto aB
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hw
	if hw != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aB:
	hx = m.G1
	pO = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[4])))
	pP = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[89])))
	hy = 417
	pQ = m.G8
	aE = Fn2067(m, pQ, pP, pO, e)
	a = m.M
	if aE == 0 {
		C = hy
		D = e
		goto d
	}
	pR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aE)
	a = m.M
	cD = 0
	hz = m.G1
	pS = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[1])))
	pT = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[89])))
	pU = m.Env.PyDict_SetItem(m, pS, pT, aE)
	a = m.M
	if !(cD <= pU) {
		k = hy
		l = e
		n = aE
		o = cD
		p = 0
		goto b
	}
	hA = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < hA {
		goto aC
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = hB
	if hB != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aC:
	hC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hC {
		goto aD
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hD
	if hD != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aD:
	pV = m.G11
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = pV
	B = m.Env.PyTuple_FromArray(m, g+48, int32(1))
	a = m.M
	if B == 0 {
		b = 1
		c = 545
		goto a
	}
	hE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hE {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = hE + 1
cI:
	h = Fn2068(m, B)
	a = m.M
	if h == 0 {
		k = 545
		l = B
		n = B
		o = cD
		p = 0
		goto b
	}
	hF = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hF {
		goto aE
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hG
	if hG != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aE:
	i = Fn2069(m, h)
	a = m.M
	if i != 0 {
		goto cJ
	}
	hJ = 0
cK:
	w = 545
	v = h
	x = B
	y = hJ
	z = 0
	A = 0
	goto e
cL:
	if h == B {
		goto aF
	}
	hK = 0
	pX = m.G1
	pY = m.Env.PyDict_SetItemString(m, d, pX+89379, B)
	a = m.M
	if hK <= pY {
		goto aF
	}
	w = 545
	v = h
	x = B
	y = i
	z = d
	A = hK
	goto e
cJ:
	hH = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[115])))
	pW = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[61])))
	d = Fn2066(m, i, h, hI, hI, pW)
	a = m.M
	if d != 0 {
		goto cL
	}
	hJ = i
	goto cK
aF:
	hL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hL {
		goto aG
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hM
	if hM != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aG:
	cE = 0
	j = m.Env.PyList_New(m, cE)
	a = m.M
	if j == 0 {
		w = 545
		v = h
		x = 0
		y = i
		z = d
		A = cE
		goto e
	}
	hN = 547
	bw = m.G1
	pZ = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[116])))
	p0 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[61])))
	p1 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[1])))
	p2 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[117])))
	K = Fn2065(m, bw+735568, pZ, p0, p1, p2)
	a = m.M
	if K == 0 {
		w = hN
		v = h
		x = j
		y = i
		z = d
		A = cE
		goto e
	}
	p3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, K)
	a = m.M
	p4 = m.Env.PyList_Append(m, j, K)
	a = m.M
	p5 = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(K)+64)) = cF
	hO = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < hO {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = hO + 1
cM:
	p6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	p7 = m.G9
	p8 = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(p8)+uint32(_consts[68])))
	if p6 != p7 {
		goto cN
	}
	p9 = m.Env.PyDict_SetItem(m, d, hP, K)
	a = m.M
	hQ = p9
cO:
	if 0 <= hQ {
		goto cP
	}
	w = hN
	v = h
	x = j
	y = i
	z = d
	A = K
	goto e
cN:
	qa = m.Env.PyObject_SetItem(m, d, hP, K)
	a = m.M
	hQ = qa
	goto cO
cP:
	hR = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < hR {
		goto aH
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = hS
	if hS != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aH:
	hT = 551
	bx = m.G1
	qb = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[119])))
	qc = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[61])))
	qd = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[1])))
	qe = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[120])))
	ar = Fn2065(m, bx+735584, qb, qc, qd, qe)
	a = m.M
	if ar == 0 {
		q = hT
		r = h
		s = j
		t = i
		u = d
		goto c
	}
	qf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ar)
	a = m.M
	qg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	qh = m.G9
	qi = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[121])))
	if qg != qh {
		goto cQ
	}
	qj = m.Env.PyDict_SetItem(m, d, hU, ar)
	a = m.M
	hV = qj
cR:
	if hV < 0 {
		w = hT
		v = h
		x = j
		y = i
		z = d
		A = ar
		goto e
	}
	hW = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hW {
		goto aI
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hX
	if hX != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aI:
	hY = 554
	by = m.G1
	ql = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[122])))
	qm = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[61])))
	qn = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[1])))
	qo = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[123])))
	S = Fn2065(m, by+735600, ql, qm, qn, qo)
	a = m.M
	if S == 0 {
		q = hY
		r = h
		s = j
		t = i
		u = d
		goto c
	}
	qp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	qq = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(qq)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(S)+64)) = cG
	hZ = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < hZ {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = hZ + 1
cS:
	qr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	qs = m.G9
	qt = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(qt)+uint32(_consts[124])))
	if qr != qs {
		goto cT
	}
	qu = m.Env.PyDict_SetItem(m, d, h0, S)
	a = m.M
	h1 = qu
cU:
	if h1 < 0 {
		w = hY
		v = h
		x = j
		y = i
		z = d
		A = S
		goto e
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < h2 {
		goto aJ
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = h3
	if h3 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aJ:
	h4 = 559
	bz = m.G1
	qw = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[125])))
	qx = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[61])))
	qy = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[1])))
	qz = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[126])))
	T = Fn2065(m, bz+735616, qw, qx, qy, qz)
	a = m.M
	if T == 0 {
		q = h4
		r = h
		s = j
		t = i
		u = d
		goto c
	}
	qA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, T)
	a = m.M
	qB = m.Env.PyList_Append(m, j, T)
	a = m.M
	qC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	qD = m.G9
	qE = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(qE)+uint32(_consts[127])))
	if qC != qD {
		goto cV
	}
	qF = m.Env.PyDict_SetItem(m, d, h5, T)
	a = m.M
	h6 = qF
cW:
	if h6 < 0 {
		w = h4
		v = h
		x = j
		y = i
		z = d
		A = T
		goto e
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < h7 {
		goto aK
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = h8
	if h8 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aK:
	h9 = 564
	bA = m.G1
	qH = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[128])))
	qI = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[61])))
	qJ = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[1])))
	qK = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[129])))
	as = Fn2065(m, bA+735632, qH, qI, qJ, qK)
	a = m.M
	if as == 0 {
		q = h9
		r = h
		s = j
		t = i
		u = d
		goto c
	}
	qL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, as)
	a = m.M
	qM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	qN = m.G9
	qO = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(qO)+uint32(_consts[130])))
	if qM != qN {
		goto cX
	}
	qP = m.Env.PyDict_SetItem(m, d, ia, as)
	a = m.M
	ib = qP
cY:
	if ib < 0 {
		w = h9
		v = h
		x = j
		y = i
		z = d
		A = as
		goto e
	}
	ic = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ic {
		goto aL
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = id
	if id != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aL:
	ie = 568
	bB = m.G1
	qR = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[131])))
	qS = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[61])))
	qT = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[1])))
	qU = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[132])))
	at = Fn2065(m, bB+735648, qR, qS, qT, qU)
	a = m.M
	if at == 0 {
		q = ie
		r = h
		s = j
		t = i
		u = d
		goto c
	}
	qV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, at)
	a = m.M
	qW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	qX = m.G9
	qY = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(qY)+uint32(_consts[71])))
	if qW != qX {
		goto cZ
	}
	qZ = m.Env.PyDict_SetItem(m, d, ig, at)
	a = m.M
	ih = qZ
c0:
	if ih < 0 {
		w = ie
		v = h
		x = j
		y = i
		z = d
		A = at
		goto e
	}
	ii = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ii {
		goto aM
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ij
	if ij != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aM:
	ik = 572
	bC = m.G1
	q1 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[133])))
	q2 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[61])))
	q3 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[1])))
	q4 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[134])))
	U = Fn2065(m, bC+735664, q1, q2, q3, q4)
	a = m.M
	if U == 0 {
		q = ik
		r = h
		s = j
		t = i
		u = d
		goto c
	}
	q5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, U)
	a = m.M
	q6 = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(U)+64)) = cH
	il = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < il {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = il + 1
c1:
	q7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	q8 = m.G9
	q9 = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(q9)+uint32(_consts[136])))
	if q7 != q8 {
		goto c2
	}
	ra = m.Env.PyDict_SetItem(m, d, im, U)
	a = m.M
	in = ra
c3:
	if in < 0 {
		w = ik
		v = h
		x = j
		y = i
		z = d
		A = U
		goto e
	}
	io = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < io {
		goto aN
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ip
	if ip != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aN:
	iq = 578
	bD = m.G1
	rc = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[137])))
	rd = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[61])))
	re = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[1])))
	rf = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[138])))
	au = Fn2065(m, bD+735680, rc, rd, re, rf)
	a = m.M
	if au == 0 {
		q = iq
		r = h
		s = j
		t = i
		u = d
		goto c
	}
	rg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, au)
	a = m.M
	rh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ri = m.G9
	rj = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(rj)+uint32(_consts[139])))
	if rh != ri {
		goto c4
	}
	rk = m.Env.PyDict_SetItem(m, d, ir, au)
	a = m.M
	is = rk
c5:
	if is < 0 {
		w = iq
		v = h
		x = j
		y = i
		z = d
		A = au
		goto e
	}
	it = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < it {
		goto aO
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = iu
	if iu != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aO:
	iv = 581
	bE = m.G1
	rm = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[140])))
	rn = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[61])))
	ro = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[1])))
	rp = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[141])))
	V = Fn2065(m, bE+735696, rm, rn, ro, rp)
	a = m.M
	if V == 0 {
		q = iv
		r = h
		s = j
		t = i
		u = d
		goto c
	}
	rq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	rr = m.Env.PyList_Append(m, j, V)
	a = m.M
	rs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	rt = m.G9
	ru = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(ru)+uint32(_consts[142])))
	if rs != rt {
		goto c6
	}
	rv = m.Env.PyDict_SetItem(m, d, iw, V)
	a = m.M
	ix = rv
c7:
	if ix < 0 {
		w = iv
		v = h
		x = j
		y = i
		z = d
		A = V
		goto e
	}
	iy = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < iy {
		goto aP
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = iz
	if iz != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aP:
	rx = m.G1
	ry = *(*int32)(unsafe.Add(a, uint32(rx)+uint32(_consts[115])))
	av = Fn2067(m, i, ry, h, d)
	a = m.M
	if av != 0 {
		goto c8
	}
	w = 545
	v = h
	x = j
	y = i
	z = d
	A = 0
	goto e
cQ:
	qk = m.Env.PyObject_SetItem(m, d, hU, ar)
	a = m.M
	hV = qk
	goto cR
cT:
	qv = m.Env.PyObject_SetItem(m, d, h0, S)
	a = m.M
	h1 = qv
	goto cU
cV:
	qG = m.Env.PyObject_SetItem(m, d, h5, T)
	a = m.M
	h6 = qG
	goto cW
cX:
	qQ = m.Env.PyObject_SetItem(m, d, ia, as)
	a = m.M
	ib = qQ
	goto cY
cZ:
	q0 = m.Env.PyObject_SetItem(m, d, ig, at)
	a = m.M
	ih = q0
	goto c0
c2:
	rb = m.Env.PyObject_SetItem(m, d, im, U)
	a = m.M
	in = rb
	goto c3
c4:
	rl = m.Env.PyObject_SetItem(m, d, ir, au)
	a = m.M
	is = rl
	goto c5
c6:
	rw = m.Env.PyObject_SetItem(m, d, iw, V)
	a = m.M
	ix = rw
	goto c7
c8:
	rz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, av)
	a = m.M
	Fn2070(m, j, av)
	a = m.M
	iA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < iA {
		goto aQ
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = iB
	if iB != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aQ:
	iC = 0
	iD = m.G1
	rA = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[1])))
	rB = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[115])))
	rC = m.Env.PyDict_SetItem(m, rA, rB, av)
	a = m.M
	if !(iC <= rC) {
		w = 545
		v = h
		x = iC
		y = i
		z = d
		A = av
		goto e
	}
	iE = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < iE {
		goto aR
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = iF
	if iF != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aR:
	iG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iG {
		goto aS
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = iH
	if iH != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aS:
	iI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < iI {
		goto aT
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = iJ
	if iJ != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aT:
	iK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < iK {
		goto aU
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = iL
	if iL != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aU:
	a3 = m.Env.PyDict_New(m)
	a = m.M
	if a3 == 0 {
		goto f
	}
	iM = 0
	iN = m.G1
	rD = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[1])))
	rE = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[143])))
	rF = m.Env.PyDict_SetItem(m, rD, rE, a3)
	a = m.M
	if !(iM <= rF) {
		iO = 0
		q = 1
		r = a3
		s = iM
		t = iO
		u = iO
		goto c
	}
	iP = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < iP {
		goto h
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = iQ
	if iQ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	goto h
aZ:
	rN = m.Env.PyErr_Occurred(m)
	a = m.M
	if rN != 0 {
		goto h
	}
	rO = m.G1
	rP = m.G3
	rQ = *(*int32)(unsafe.Add(a, uint32(rP)))
	m.Env.PyErr_SetString(m, rQ, rO+44481)
	a = m.M
	goto h
a1:
	jm = 0
	goto a2
}
func Fn3284(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn3248(m, b, l1, l2)
	a = m.M
	return c
}
func Fn6088(m *base.Module, l0 int32) int32 {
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
	c5 = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[144])))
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
	m.Env.PyErr_SetString(m, jS, jQ+103251)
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
	*(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[144]))) = l0
	bT = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[145]))) = bT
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
	da = m.Env.PyImport_AddModuleRef(m, c9+21141)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[146]))) = da
	if da == 0 {
		bQ = af
		goto j
	}
	db = m.G1
	dc = m.Env.PyImport_AddModuleRef(m, db+69297)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[147]))) = dc
	if dc == 0 {
		bQ = af
		goto j
	}
	dd = 0
	ck = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[144])))
	jU = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[146])))
	jV = m.Env.PyObject_SetAttrString(m, jT, ck+89047, jU)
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cm + 25384
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cm + 58501
	df = b + 80
	jX = m.Env.PyOS_snprintf(m, df, int32(200), cm+80033, b+de)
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
	jJ = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[144])))
	if jJ == 0 {
		goto bs
	}
	pw = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[145])))
	if bS^1|base.B2i32(px == 0) != 0 {
		cj = jJ
		goto bt
	}
	c3 = m.G1
	Fn6104(m, c3+25379, bR, c3+2023)
	a = m.M
	jK = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[144])))
	if jK == 0 {
		goto f
	}
	cj = jK
bt:
	py = m.G1
	*(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[144]))) = 0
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
	pE = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[144])))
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
	*(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[148]))) = dg
	if dg == cp {
		B = cp
		C = af
		goto d
	}
	cq = 0
	dh = m.G1
	di = m.Env.PyBytes_FromStringAndSize(m, dh+107899, cq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[149]))) = di
	if di == cq {
		B = cq
		C = af
		goto d
	}
	cr = 0
	dj = m.G1
	dk = m.Env.PyUnicode_FromStringAndSize(m, dj+107899, cr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[150]))) = dk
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
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(j0+378736+ct))))
	aS = dm
	bU = j1 | 65280
	ay = ct + 1
bx:
	if bU&1 == 0 {
		goto by
	}
	j2 = m.G1
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(j2+378736+ay))))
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
	j8 = int32(*(*uint16)(unsafe.Add(a, uint32(j7+378416+bY))))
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
	dp = j4 + 378736 + ay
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
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(j5+378736+ay+2))))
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
	m.Env.PyErr_SetString(m, pu, ps+78537)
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
	*(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[151]))) = dx
	if dx == 0 {
		goto l
	}
	kc = m.G1
	dy = 11
	dz = m.Env.PyBytes_FromStringAndSize(m, b1+dy, dy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[152]))) = dz
	if dz == 0 {
		goto l
	}
	kd = m.G1
	dA = m.Env.PyBytes_FromStringAndSize(m, b1+22, int32(39))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[153]))) = dA
	if dA == 0 {
		goto l
	}
	ke = m.G1
	dB = m.Env.PyBytes_FromStringAndSize(m, b1+61, int32(43))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[154]))) = dB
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
	kg = *(*int32)(unsafe.Add(a, uint32(kf+965412+cB)))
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
	*(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[155]))) = dG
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
	bn = m.Env.PyUnicode_FromStringAndSize(m, kj+95848, int32(9))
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
	*(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[156]))) = dK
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
	dQ = Fn6089(m, 0, dP+802128, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[157]))) = dQ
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
	kp = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[157])))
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
	kt = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[158])))
	if kt == 0 {
		goto K
	}
	dV = 0
	cC = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[144])))
	kv = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[159])))
	kw = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[160])))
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
	*(*int32)(unsafe.Add(a, uint32(ka+965412+bY+112))) = b0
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
	*(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[156]))) = dN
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
	kz = m.Env.PyDict_GetItemString(m, cD, ky+25384)
	a = m.M
	if kz != 0 {
		goto bO
	}
	dW = 0
	dX = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[144])))
	kB = m.Env.PyDict_SetItemString(m, cD, dX+25384, kA)
	a = m.M
	if kB < dW {
		aR = dW
		goto h
	}
bO:
	N = m.G1
	cE = m.G9
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[161]))) = cE
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[162]))) = cE
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[163]))) = cE
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[164]))) = N + 965840
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[165]))) = N + 965796
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[166]))) = N + 965784
	dY = 0
	kC = Fn6090(m)
	a = m.M
	if kC < dY {
		aR = dY
		goto h
	}
	dZ = 0
	kD = Fn6091(m)
	a = m.M
	if kD < dZ {
		aR = dZ
		goto h
	}
	d0 = 0
	kE = Fn6092(m)
	a = m.M
	if kE < d0 {
		aR = d0
		goto h
	}
	b2 = 0
	kF = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[167])))
	az = Fn6093(m, kG, b2, b2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = az
	if az == b2 {
		aR = b2
		goto h
	}
	d1 = 0
	d2 = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[145])))
	kI = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[167])))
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
	kK = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = kK
	kL = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = kL
	kM = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = kM
	kN = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[171])))
	o = Fn6093(m, kN, b+80, 3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	if o == 0 {
		f = 0
		g = 2
		h = 1
		goto b
	}
	cF = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[170])))
	d6 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[169])))
	aT = 2
	d7 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[168])))
	aU = Fn6094(m, o, d7)
	a = m.M
	if aU == 0 {
		d = aT
		c = o
		e = 0
		goto a
	}
	kO = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[145])))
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
	aV = Fn6094(m, o, d6)
	a = m.M
	if aV == 0 {
		d = aT
		c = o
		e = 0
		goto a
	}
	kR = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[145])))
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
	aW = Fn6094(m, o, d5)
	a = m.M
	if aW == 0 {
		d = aT
		c = o
		e = 0
		goto a
	}
	kU = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[145])))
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
	kX = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = kX
	eh = 1
	kY = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[173])))
	ag = Fn6093(m, kY, b+80, eh)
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
	ej = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[172])))
	aX = Fn6094(m, ag, ej)
	a = m.M
	if aX == 0 {
		d = ei
		c = ag
		e = 0
		goto a
	}
	k0 = m.G1
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[145])))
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
	k3 = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k3
	ep = 1
	k4 = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[175])))
	ah = Fn6093(m, k4, b+80, ep)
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
	er = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[174])))
	aY = Fn6094(m, ah, er)
	a = m.M
	if aY == 0 {
		d = eq
		c = ah
		e = 0
		goto a
	}
	k6 = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[145])))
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
	k9 = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k9
	ex = 1
	la = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[177])))
	ai = Fn6093(m, la, b+80, ex)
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
	ez = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[176])))
	aZ = Fn6094(m, ai, ez)
	a = m.M
	if aZ == 0 {
		d = ey
		c = ai
		e = 0
		goto a
	}
	lc = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[145])))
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
	lf = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = lf
	eF = 1
	lg = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[177])))
	aj = Fn6093(m, lg, b+80, eF)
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
	eH = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[178])))
	a0 = Fn6094(m, aj, eH)
	a = m.M
	if a0 == 0 {
		d = eG
		c = aj
		e = 0
		goto a
	}
	li = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[145])))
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
	ll = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ll
	eN = 1
	lm = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[177])))
	ak = Fn6093(m, lm, b+80, eN)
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
	eP = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[179])))
	a1 = Fn6094(m, ak, eP)
	a = m.M
	if a1 == 0 {
		d = eO
		c = ak
		e = 0
		goto a
	}
	lo = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[145])))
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
	lr = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = lr
	eV = 1
	ls = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[177])))
	al = Fn6093(m, ls, b+80, eV)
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
	eX = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[180])))
	a2 = Fn6094(m, al, eX)
	a = m.M
	if a2 == 0 {
		d = eW
		c = al
		e = 0
		goto a
	}
	lu = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[145])))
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
	lx = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = lx
	e3 = 1
	ly = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[177])))
	am = Fn6093(m, ly, b+80, e3)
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
	e5 = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[181])))
	a3 = Fn6094(m, am, e5)
	a = m.M
	if a3 == 0 {
		d = e4
		c = am
		e = 0
		goto a
	}
	lA = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[145])))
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
	lD = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = lD
	fb = 1
	lE = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[177])))
	an = Fn6093(m, lE, b+80, fb)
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
	fd = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[182])))
	a4 = Fn6094(m, an, fd)
	a = m.M
	if a4 == 0 {
		d = fc
		c = an
		e = 0
		goto a
	}
	lG = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[145])))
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
	lJ = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = lJ
	fj = 1
	lK = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[177])))
	ao = Fn6093(m, lK, b+80, fj)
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
	fl = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[183])))
	a5 = Fn6094(m, ao, fl)
	a = m.M
	if a5 == 0 {
		d = fk
		c = ao
		e = 0
		goto a
	}
	lM = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[145])))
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
	lP = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = lP
	cG = 1
	lQ = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[185])))
	ap = Fn6093(m, lQ, b+80, cG)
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
	fs = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[184])))
	a6 = Fn6094(m, ap, fs)
	a = m.M
	if a6 == 0 {
		d = fr
		c = ap
		e = 0
		goto a
	}
	lS = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[145])))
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
	lW = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[169])))
	a7 = Fn6095(m, lW)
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
	O = Fn6096(m, l)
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
	k = Fn6097(m, O)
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
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[186])))
	lX = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[187])))
	I = Fn6098(m, k, O, fF, fF, lX, 0)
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
	lZ = m.Env.PyDict_SetItemString(m, I, lY+89379, l)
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
	l2 = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[188])))
	l3 = m.G62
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
	l5 = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[189])))
	l6 = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[168])))
	l7 = m.Env.PyDict_SetItem(m, y, l5, l6)
	a = m.M
	if l7 < 0 {
		d = aq
		c = k
		e = p
		goto a
	}
	fJ = m.G1
	l8 = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[188])))
	l9 = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[190])))
	ma = m.Env.PyDict_SetItem(m, y, l8, l9)
	a = m.M
	if ma < 0 {
		d = aq
		c = k
		e = p
		goto a
	}
	fK = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[191])))
	mc = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[192])))
	md = m.Env.PyDict_SetItem(m, y, mb, mc)
	a = m.M
	if md < 0 {
		d = aq
		c = k
		e = p
		goto a
	}
	bq = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[193])))
	mf = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[187])))
	mg = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[145])))
	mh = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[194])))
	J = Fn6099(m, bq+802064, me, mf, mg, mh)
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
	fR = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[195])))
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
	mp = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[186])))
	aA = Fn6100(m, k, mp, O, I)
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
	mr = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[145])))
	ms = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[186])))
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
	mv = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[169])))
	a8 = Fn6095(m, mv)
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
	P = Fn6096(m, n)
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
	aB = Fn6097(m, P)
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
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[196])))
	mw = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[187])))
	u = Fn6098(m, aB, P, gb, gb, mw, cJ)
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
	my = m.Env.PyDict_SetItemString(m, u, mx+89379, n)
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
	mz = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[197])))
	mA = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[198])))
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
	mC = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[199])))
	mD = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[198])))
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
	gj = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[200])))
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
	mL = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[201])))
	mM = m.G62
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
	mO = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[189])))
	mP = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[168])))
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
	mR = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[201])))
	mS = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[198])))
	mT = m.Env.PyDict_SetItem(m, A, mR, mS)
	a = m.M
	if mT < gr {
		d = a9
		c = q
		e = gr
		goto a
	}
	gt = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[191])))
	mV = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[202])))
	mW = m.Env.PyDict_SetItem(m, A, mU, mV)
	a = m.M
	if !(0 <= mW) {
		d = a9
		c = q
		e = 0
		goto a
	}
	bs = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[203])))
	mY = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[187])))
	mZ = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[145])))
	m0 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[204])))
	K = Fn6099(m, bs+802080, mX, mY, mZ, m0)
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
	gA = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[195])))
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
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[196])))
	aC = Fn6100(m, aB, m8, P, u)
	a = m.M
	if aC == 0 {
		goto x
	}
	m9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aC)
	a = m.M
	gF = 0
	gG = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[145])))
	nb = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[196])))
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
	Fn6101(m, bt, b+76, b+56, b+52)
	a = m.M
	bu = 0
	nd = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[170])))
	ar = Fn6095(m, ne)
	a = m.M
	if ar == bu {
		bw = bu
		bx = bu
		by = bu
		bz = bu
		goto n
	}
	nf = m.G1
	ng = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[186])))
	aD = Fn6095(m, ng)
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
	Fn6087(m, bw)
	a = m.M
	aF = 0
	Fn6087(m, aF)
	a = m.M
	Fn6087(m, bx)
	a = m.M
	Fn6087(m, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aF
	Fn6087(m, bz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aF
	Fn6087(m, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aF
	Fn6087(m, by)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aF
	nv = m.G68
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	nx = Fn6103(m, bt, nw)
	a = m.M
	if nx != 0 {
		goto cc
	}
	hb = 28
cd:
	nC = *(*int32)(unsafe.Add(a, uint32(b)+76))
	nD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	nE = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn6106(m, bt, nC, nD, nE)
	a = m.M
	f = 0
	g = hb
	h = br
	goto b
aH:
	bA = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn6101(m, bA, b+52, b+56, b+76)
	a = m.M
	bB = 0
	nL = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[170])))
	at = Fn6095(m, nM)
	a = m.M
	if at == bB {
		bD = bB
		bE = bB
		bF = bB
		bG = bB
		goto o
	}
	nN = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[196])))
	aG = Fn6095(m, nO)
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
	Fn6087(m, aI)
	a = m.M
	Fn6087(m, bD)
	a = m.M
	Fn6087(m, bE)
	a = m.M
	Fn6087(m, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aI
	Fn6087(m, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aI
	Fn6087(m, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aI
	Fn6087(m, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aI
	n3 = m.G68
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	n5 = Fn6103(m, bA, n4)
	a = m.M
	if n5 != 0 {
		goto cg
	}
	hy = 34
ch:
	oa = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ob = *(*int32)(unsafe.Add(a, uint32(b)+56))
	oc = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn6106(m, bA, oa, ob, oc)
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
	Fn6087(m, ns)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b5
	nt = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn6087(m, nt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b5
	nu = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn6087(m, nu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b5
	goto aH
ca:
	nh = m.G1
	ni = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[167])))
	as = Fn6095(m, ni)
	a = m.M
	if as == 0 {
		ha = 0
		goto aI
	}
	nj = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[205])))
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
	no = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = no
	bb = Fn6102(m, ba, b+84, -2147483647)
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
	aE = Fn6102(m, ar, b+84, -2147483646)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aE
	Fn6087(m, cM)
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
	np = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[145])))
	nq = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[206])))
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
	Fn6087(m, nF)
	a = m.M
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cN
	nG = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn6087(m, nG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cN
	nH = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn6087(m, nH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cN
	nI = *(*int32)(unsafe.Add(a, uint32(b)+76))
	nJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	nK = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn6106(m, bt, nI, nJ, nK)
	a = m.M
	goto aH
cc:
	b6 = m.G1
	Fn6104(m, b6+25384, 28, b6+2023)
	a = m.M
	Fn6105(m, bt, b+68, b+60, b+64)
	a = m.M
	ny = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[145])))
	nz = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[206])))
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
	ok = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[179])))
	be = Fn6095(m, ok)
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
	Q = Fn6096(m, r)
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
	aJ = Fn6097(m, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aJ
	if aJ == 0 {
		goto aQ
	}
	hG = 1
	cS = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[207])))
	ol = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[187])))
	om = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[208])))
	i = Fn6098(m, aJ, Q, hH, hH, ol, om)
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
	Fn6087(m, n0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b7
	n1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn6087(m, n1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b7
	n2 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn6087(m, n2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b7
	goto aP
ce:
	nP = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[167])))
	au = Fn6095(m, nQ)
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
	aH = Fn6102(m, at, b+84, -2147483646)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aH
	Fn6087(m, cO)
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
	nX = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[145])))
	nY = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[209])))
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
	hc = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[205])))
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
	nW = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = nW
	bd = Fn6102(m, bc, b+84, -2147483647)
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
	Fn6087(m, od)
	a = m.M
	hz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hz
	oe = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn6087(m, oe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hz
	of = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn6087(m, of)
	a = m.M
	og = *(*int32)(unsafe.Add(a, uint32(b)+52))
	oh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	oi = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn6106(m, bA, og, oh, oi)
	a = m.M
	goto aP
cg:
	b8 = m.G1
	Fn6104(m, b8+25384, 34, b8+2023)
	a = m.M
	Fn6105(m, bA, b+64, b+68, b+72)
	a = m.M
	n6 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[145])))
	n7 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[209])))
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
	oo = m.Env.PyDict_SetItemString(m, i, on+89379, r)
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
	op = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[210])))
	oq = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[168])))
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
	os = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[191])))
	ot = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[202])))
	ou = m.Env.PyDict_SetItem(m, R, os, ot)
	a = m.M
	if ou < cT {
		v = cT
		w = bH
		x = i
		goto c
	}
	bI = m.G1
	ov = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[211])))
	ow = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[187])))
	ox = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[145])))
	oy = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[212])))
	S = Fn6099(m, bI+802096, ov, ow, ox, oy)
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
	hP = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[213])))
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
	oG = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[207])))
	aK = Fn6100(m, aJ, oG, Q, i)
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
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[184])))
	aL = Fn6095(m, oJ)
	a = m.M
	if aL == 0 {
		i3 = ca
		goto a0
	}
	oK = m.G1
	oL = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[172])))
	bf = Fn6095(m, oL)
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
	oM = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = oM
	oN = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = oN
	aM = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[215])))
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
	bg = Fn6102(m, bK, b+84, -2147483647)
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
	oO = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[145])))
	oP = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[207])))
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
	oS = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[179])))
	bh = Fn6095(m, oS)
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
	j = Fn6096(m, s)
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
	aN = Fn6097(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aN
	cb = 0
	if aN == cb {
		ce = cb
		goto p
	}
	cW = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[216])))
	oT = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[187])))
	oU = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[217])))
	L = Fn6098(m, aN, j, io, io, oT, oU)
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
	oW = m.Env.PyDict_SetItemString(m, L, oV+89379, s)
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
	oX = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[210])))
	oY = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[168])))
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
	o0 = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[191])))
	o1 = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[202])))
	o2 = m.Env.PyDict_SetItem(m, T, o0, o1)
	a = m.M
	if o2 < cX {
		v = cX
		w = bL
		x = j
		goto c
	}
	bM = m.G1
	o3 = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[218])))
	o4 = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[187])))
	o5 = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[145])))
	o6 = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[219])))
	U = Fn6099(m, bM+802112, o3, o4, o5, o6)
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
	iv = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[213])))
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
	pe = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[216])))
	aO = Fn6100(m, aN, pe, j, L)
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
	ph = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[184])))
	aP = Fn6095(m, ph)
	a = m.M
	if aP == 0 {
		v = bO
		w = cc
		x = j
		goto c
	}
	pi = m.G1
	pj = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[172])))
	bi = Fn6095(m, pj)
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
	pk = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = pk
	pl = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = pl
	aQ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[215])))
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
	bj = Fn6102(m, bP, b+84, -2147483647)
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
	pm = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[145])))
	pn = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[216])))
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
	pp = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[145])))
	pq = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[221])))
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
	m.Env.PyErr_SetString(m, pC, pA+25379)
	a = m.M
	goto f
bu:
	jN = 0
	goto bv
}
func Fn7291(m *base.Module, l0 int32) int32 {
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
	dj = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[222])))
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
	*(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[222]))) = l0
	b4 = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[223]))) = b4
	cl = 0
	if b4 != 0 {
		goto a9
	}
	k = cl
	l = 1
b:
	rG = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(rG)+uint32(_consts[222])))
	if kv == 0 {
		goto ba
	}
	rH = m.G1
	rI = *(*int32)(unsafe.Add(a, uint32(rH)+uint32(_consts[223])))
	if k^1|base.B2i32(rI == 0) != 0 {
		ck = kv
		goto bb
	}
	dh = m.G1
	Fn7312(m, dh+98310, l, dh+3488)
	a = m.M
	kw = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[222])))
	if kw == 0 {
		goto h
	}
	ck = kw
bb:
	rJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(rJ)+uint32(_consts[222]))) = 0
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
	rP = *(*int32)(unsafe.Add(a, uint32(rO)+uint32(_consts[222])))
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
	m.Env.PyErr_SetString(m, kE, kC+107112)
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
	do = m.Env.PyImport_AddModuleRef(m, dn+21141)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[224]))) = do
	if do == 0 {
		k = cl
		l = 1
		goto b
	}
	dp = m.G1
	dq = m.Env.PyImport_AddModuleRef(m, dp+69297)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[225]))) = dq
	if dq == 0 {
		k = cl
		l = 1
		goto b
	}
	dr = 0
	cm = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[222])))
	kG = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[224])))
	kH = m.Env.PyObject_SetAttrString(m, kF, cm+89047, kG)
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
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = co + 98315
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = co + 58501
	dt = i + 48
	kJ = m.Env.PyOS_snprintf(m, dt, int32(200), co+80033, i+ds)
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
	*(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[226]))) = dw
	if dw == 0 {
		k = dv
		l = 1
		goto b
	}
	dx = 0
	dy = m.G1
	dz = m.Env.PyBytes_FromStringAndSize(m, dy+107899, dx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[227]))) = dz
	if dz == 0 {
		k = dx
		l = 1
		goto b
	}
	dA = 0
	dB = m.G1
	dC = m.Env.PyUnicode_FromStringAndSize(m, dB+107899, dA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[228]))) = dC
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
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(kM+426336+cr))))
	a0 = dE
	b5 = kN | 65280
	aM = cr + 1
bh:
	if b5&1 == 0 {
		goto bi
	}
	kO = m.G1
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(kO+426336+aM))))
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
	kU = int32(*(*uint16)(unsafe.Add(a, uint32(kT+425776+b9))))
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
	dH = kQ + 426336 + aM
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
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(kR+426336+aM+2))))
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
	m.Env.PyErr_SetString(m, rF, rD+78537)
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
	*(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[229]))) = dP
	if dP == 0 {
		goto i
	}
	kY = m.G1
	dQ = m.Env.PyBytes_FromStringAndSize(m, az+41, int32(117))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[230]))) = dQ
	if dQ == 0 {
		goto i
	}
	kZ = m.G1
	dR = m.Env.PyBytes_FromStringAndSize(m, az+158, int32(77))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[231]))) = dR
	if dR == 0 {
		goto i
	}
	k0 = m.G1
	dS = m.Env.PyBytes_FromStringAndSize(m, az+235, int32(125))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[232]))) = dS
	if dS == 0 {
		goto i
	}
	k1 = m.G1
	dT = m.Env.PyBytes_FromStringAndSize(m, az+360, int32(89))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[233]))) = dT
	if dT == 0 {
		goto i
	}
	k2 = m.G1
	dU = m.Env.PyBytes_FromStringAndSize(m, az+449, int32(82))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[234]))) = dU
	if dU == 0 {
		goto i
	}
	k3 = m.G1
	dV = m.Env.PyBytes_FromStringAndSize(m, az+531, int32(32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[235]))) = dV
	if dV == 0 {
		goto i
	}
	k4 = m.G1
	dW = m.Env.PyBytes_FromStringAndSize(m, az+563, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[236]))) = dW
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
	k6 = *(*int32)(unsafe.Add(a, uint32(k5+977444+cz)))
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
	d2 = Fn7292(m, 0, d1+828096, br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[237]))) = d2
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
	la = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[237])))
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
	*(*int32)(unsafe.Add(a, uint32(kW+977444+b9+196))) = cb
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
	ld = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[237])))
	d6 = 0
	d7 = Fn7292(m, ld, cA+828184, d6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[238]))) = d7
	if d7 == d6 {
		goto bv
	}
	d8 = m.G1
	d9 = 0
	ea = Fn7292(m, d9, d8+828204, d9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[239]))) = ea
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
	lg = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[240])))
	if lg == 0 {
		goto bx
	}
	cB = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[222])))
	li = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[241])))
	lj = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[242])))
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
	lm = m.Env.PyDict_GetItemString(m, cC, ll+98315)
	a = m.M
	if lm != 0 {
		goto by
	}
	eb = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[222])))
	lo = m.Env.PyDict_SetItemString(m, cC, eb+98315, ln)
	a = m.M
	if lo < 0 {
		goto e
	}
by:
	lp = Fn7293(m)
	a = m.M
	if lp < 0 {
		goto e
	}
	lq = Fn7294(m)
	a = m.M
	if lq < 0 {
		goto e
	}
	lr = Fn7295(m)
	a = m.M
	if lr < 0 {
		goto e
	}
	ls = Fn7296(m)
	a = m.M
	if ls < 0 {
		goto e
	}
	lt = Fn7297(m)
	a = m.M
	if lt < 0 {
		goto e
	}
	lu = Fn7298(m)
	a = m.M
	if lu < 0 {
		goto e
	}
	lv = Fn7299(m)
	a = m.M
	if lv < 0 {
		goto e
	}
	lw = Fn7300(m)
	a = m.M
	if lw < 0 {
		goto e
	}
	cD = m.G1
	rQ = *(*int64)(unsafe.Add(a, uint32(cD)+uint32(_consts[243])))
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = rQ
	lx = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = lx
	ly = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[245])))
	ab = Fn7301(m, ly, i+48, 3)
	a = m.M
	if ab == 0 {
		goto e
	}
	cE = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[244])))
	ed = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[246])))
	a1 = 1
	ee = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[243])))
	a2 = Fn7302(m, ab, ee)
	a = m.M
	if a2 == 0 {
		ac = a1
		ad = ab
		goto f
	}
	ef = 0
	lz = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[223])))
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
	a3 = Fn7302(m, ab, ed)
	a = m.M
	if a3 == 0 {
		ac = a1
		ad = ab
		goto f
	}
	ei = 0
	lC = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[223])))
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
	a4 = Fn7302(m, ab, ec)
	a = m.M
	if a4 == 0 {
		ac = a1
		ad = ab
		goto f
	}
	el = 0
	lF = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[223])))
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
	lI = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = lI
	er = 1
	lJ = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[248])))
	aN = Fn7301(m, lJ, i+48, er)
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
	et = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[247])))
	a5 = Fn7302(m, aN, et)
	a = m.M
	if a5 == 0 {
		ac = es
		ad = aN
		goto f
	}
	eu = 0
	lL = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[223])))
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
	lO = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = lO
	eA = 1
	lP = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[250])))
	aO = Fn7301(m, lP, i+48, eA)
	a = m.M
	if aO == 0 {
		k = eA
		l = 4
		goto b
	}
	eB = 4
	lQ = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[249])))
	a6 = Fn7302(m, aO, eC)
	a = m.M
	if a6 == 0 {
		ac = eB
		ad = aO
		goto f
	}
	eD = 0
	lR = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[223])))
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
	lU = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = lU
	eJ = 1
	lV = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[252])))
	aP = Fn7301(m, lV, i+48, eJ)
	a = m.M
	if aP == 0 {
		k = eJ
		l = 5
		goto b
	}
	eK = 5
	lW = m.G1
	lX = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[251])))
	a7 = Fn7302(m, aP, lX)
	a = m.M
	if a7 == 0 {
		ac = eK
		ad = aP
		goto f
	}
	eL = 0
	eM = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[223])))
	lZ = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[253])))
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
	l2 = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = l2
	eS = 1
	l3 = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[252])))
	aQ = Fn7301(m, l3, i+48, eS)
	a = m.M
	if aQ == 0 {
		k = eS
		l = 6
		goto b
	}
	eT = 6
	l4 = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[254])))
	a8 = Fn7302(m, aQ, l5)
	a = m.M
	if a8 == 0 {
		ac = eT
		ad = aQ
		goto f
	}
	eU = 0
	eV = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[223])))
	l7 = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[255])))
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
	l9 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = l9
	e1 = 1
	ma = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[257])))
	aR = Fn7301(m, ma, i+48, e1)
	a = m.M
	if aR == 0 {
		k = e1
		l = 7
		goto b
	}
	e2 = 7
	mb = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[256])))
	a9 = Fn7302(m, aR, e3)
	a = m.M
	if a9 == 0 {
		ac = e2
		ad = aR
		goto f
	}
	e4 = 0
	mc = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[223])))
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
	mf = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = mf
	fa = 1
	mg = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[259])))
	aS = Fn7301(m, mg, i+48, fa)
	a = m.M
	if aS == 0 {
		k = fa
		l = 8
		goto b
	}
	fb = 8
	mh = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[258])))
	ba = Fn7302(m, aS, fc)
	a = m.M
	if ba == 0 {
		ac = fb
		ad = aS
		goto f
	}
	fd = 0
	mi = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[223])))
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
	ml = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = ml
	fj = 1
	mm = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[261])))
	aT = Fn7301(m, mm, i+48, fj)
	a = m.M
	if aT == 0 {
		k = fj
		l = 9
		goto b
	}
	fk = 9
	mn = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[260])))
	bb = Fn7302(m, aT, fl)
	a = m.M
	if bb == 0 {
		ac = fk
		ad = aT
		goto f
	}
	fm = 0
	mo = m.G1
	mp = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[223])))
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
	mr = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = mr
	fs = 1
	ms = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[263])))
	aU = Fn7301(m, ms, i+48, fs)
	a = m.M
	if aU == 0 {
		k = fs
		l = 10
		goto b
	}
	ft = 10
	mt = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[262])))
	bc = Fn7302(m, aU, fu)
	a = m.M
	if bc == 0 {
		ac = ft
		ad = aU
		goto f
	}
	fv = 0
	mu = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[223])))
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
	mx = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = mx
	cc = 1
	my = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[265])))
	aV = Fn7301(m, my, i+48, cc)
	a = m.M
	if aV == 0 {
		k = cc
		l = 11
		goto b
	}
	fB = 11
	mz = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[264])))
	bd = Fn7302(m, aV, fC)
	a = m.M
	if bd == 0 {
		ac = fB
		ad = aV
		goto f
	}
	fD = 0
	mA = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[223])))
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
	mD = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[226])))
	fJ = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[266])))
	mE = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[267])))
	mF = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[268])))
	v = Fn7303(m, fI, mD, fJ, fJ, mE, mF)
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
	mH = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[269])))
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
	mK = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[270])))
	mL = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[271])))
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
	mO = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[272])))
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
	mS = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[273])))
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
	mV = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[269])))
	mW = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[274])))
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
	mY = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[275])))
	mZ = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[276])))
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
	m1 = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[277])))
	m2 = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[278])))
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
	m4 = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[270])))
	m5 = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[279])))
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
	m7 = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[272])))
	m8 = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[280])))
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
	na = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[273])))
	nb = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[281])))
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
	nd = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[282])))
	ne = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[267])))
	nf = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[223])))
	ng = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[283])))
	ak = Fn7304(m, bs+827936, cG, nd, ne, nf, ng)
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
	f6 = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[284])))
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
	nn = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[226])))
	no = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[266])))
	gc = 14
	np = m.G8
	aW = Fn7305(m, np, no, nn, v)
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
	nr = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[223])))
	ns = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[266])))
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
	nv = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[266])))
	be = Fn7306(m, nv)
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
	x = Fn7307(m, O)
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
	J = Fn7308(m, x)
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
	gs = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[285])))
	nw = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[267])))
	nx = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[286])))
	y = Fn7303(m, J, x, gs, gs, nw, nx)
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
	nz = m.Env.PyDict_SetItemString(m, y, ny+89379, O)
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
	nA = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[269])))
	nB = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[287])))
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
	nD = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[275])))
	nE = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[276])))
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
	nG = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[277])))
	nH = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[288])))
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
	nJ = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[270])))
	nK = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[279])))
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
	nM = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[272])))
	nN = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[280])))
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
	nP = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[273])))
	nQ = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[289])))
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
	nS = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[290])))
	nT = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[267])))
	nU = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[223])))
	nV = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[291])))
	ae = Fn7304(m, bu+827952, gJ, nS, nT, nU, nV)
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
	cJ = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[292])))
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
	gL = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[284])))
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
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[285])))
	aA = Fn7305(m, J, n5, x, y)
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
	Fn7309(m, W, aA)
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
	n7 = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[223])))
	n8 = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[285])))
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
	ob = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[258])))
	bf = Fn7306(m, ob)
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
	n = Fn7307(m, P)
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
	q = Fn7308(m, n)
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
	g9 = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[251])))
	oc = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[267])))
	od = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[293])))
	j = Fn7303(m, q, n, g9, g9, oc, od)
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
	of = m.Env.PyDict_SetItemString(m, j, oe+89379, P)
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
	og = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[294])))
	oh = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[295])))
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
	oj = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[296])))
	ok = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[297])))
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
	om = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[298])))
	on = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[299])))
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
	op = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[300])))
	oq = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[301])))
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
	os = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[302])))
	ot = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[267])))
	ou = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[223])))
	ov = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[303])))
	X = Fn7304(m, bw+827968, hm, os, ot, ou, ov)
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
	oy = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[304])))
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
	oA = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[255])))
	by = Fn7306(m, oA)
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
	hp = Fn7310(m, by, i+52, -2147483648)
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
	*(*int32)(unsafe.Add(a, uint32(X)+72)) = oC + 4170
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
	hs = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[284])))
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
	oI = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[305])))
	oJ = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[249])))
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
	oL = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[306])))
	oM = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[267])))
	oN = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[223])))
	oO = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[307])))
	ao = Fn7304(m, bA+827984, cO, oL, oM, oN, oO)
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
	hz = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[308])))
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
	oV = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[309])))
	oW = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[262])))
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
	oY = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[305])))
	oZ = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[310])))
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
	o1 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[311])))
	o2 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[267])))
	o3 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[223])))
	o4 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[312])))
	ap = Fn7304(m, bC+828000, 8, o1, o2, o3, o4)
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
	hH = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[313])))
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
	pc = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[251])))
	aX = Fn7305(m, q, pc, n, j)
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
	pe = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[223])))
	pf = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[251])))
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
	pi = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[251])))
	bh = Fn7306(m, pi)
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
	iR = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[314])))
	qf = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[267])))
	qg = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[315])))
	p = Fn7303(m, u, s, iR, iR, qf, qg)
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
	r = Fn7307(m, Q)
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
	t = Fn7308(m, r)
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
	h5 = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[316])))
	pj = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[267])))
	pk = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[317])))
	o = Fn7303(m, t, r, h5, h5, pj, pk)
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
	pm = m.Env.PyDict_SetItemString(m, o, pl+89379, Q)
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
	pn = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[318])))
	po = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[319])))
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
	pq = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[296])))
	pr = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[297])))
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
	pt = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[320])))
	pu = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[321])))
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
	pw = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[298])))
	px = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[299])))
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
	pz = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[300])))
	pA = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[301])))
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
	pC = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[322])))
	pD = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[323])))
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
	pF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[324])))
	pG = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[267])))
	pH = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[223])))
	pI = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[325])))
	ag = Fn7304(m, bE+828016, 0, pF, pG, pH, pI)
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
	cT = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[326])))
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
	in = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[284])))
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
	pR = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[309])))
	pS = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[262])))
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
	pU = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[305])))
	pV = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[310])))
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
	pX = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[327])))
	pY = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[267])))
	pZ = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[223])))
	p0 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[328])))
	aq = Fn7304(m, bG+828032, 8, pX, pY, pZ, p0)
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
	it = *(*int32)(unsafe.Add(a, uint32(p4)+uint32(_consts[313])))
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
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)+uint32(_consts[316])))
	aB = Fn7305(m, t, p8, r, o)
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
	Fn7309(m, A, aB)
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
	qa = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[223])))
	qb = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[316])))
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
	qe = *(*int32)(unsafe.Add(a, uint32(qd)+uint32(_consts[251])))
	bi = Fn7306(m, qe)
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
	s = Fn7307(m, R)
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
	u = Fn7308(m, s)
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
	qi = m.Env.PyDict_SetItemString(m, p, qh+89379, R)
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
	qj = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[329])))
	qk = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[330])))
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
	qm = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[318])))
	qn = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[331])))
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
	qp = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[322])))
	qq = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[323])))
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
	qs = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[296])))
	qt = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[297])))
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
	qv = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[320])))
	qw = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[332])))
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
	qy = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[298])))
	qz = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[299])))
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
	qB = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[300])))
	qC = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[301])))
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
	qE = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[333])))
	qF = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[267])))
	qG = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[223])))
	qH = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[334])))
	ai = Fn7304(m, bI+828048, c2, qE, qF, qG, qH)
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
	c3 = *(*int32)(unsafe.Add(a, uint32(qK)+uint32(_consts[335])))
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
	ja = *(*int32)(unsafe.Add(a, uint32(qN)+uint32(_consts[284])))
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
	qQ = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[309])))
	qR = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[262])))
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
	qT = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[305])))
	qU = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[310])))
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
	qW = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[336])))
	qX = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[267])))
	qY = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[223])))
	qZ = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[337])))
	ar = Fn7304(m, bL+828064, 8, qW, qX, qY, qZ)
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
	jj = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[313])))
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
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[314])))
	aC = Fn7305(m, u, q7, s, p)
	a = m.M
	if aC == 0 {
		jY = 0
		jZ = z
		goto aU
	}
	q8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aC)
	a = m.M
	Fn7309(m, z, aC)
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
	q9 = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[223])))
	ra = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[314])))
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
	rc = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[226])))
	jB = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[338])))
	rd = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[267])))
	re = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[339])))
	Z = Fn7303(m, jA, rc, jB, jB, rd, re)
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
	rf = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[320])))
	rg = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[340])))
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
	ri = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[341])))
	rj = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[267])))
	rk = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[223])))
	rl = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[342])))
	am = Fn7304(m, bN+828080, c6, ri, rj, rk, rl)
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
	c7 = *(*int32)(unsafe.Add(a, uint32(rn)+uint32(_consts[343])))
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
	jF = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[284])))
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
	rt = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[226])))
	ru = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[338])))
	rv = m.G8
	aY = Fn7305(m, rv, ru, rt, Z)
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
	rx = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[223])))
	ry = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[338])))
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
	rA = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[223])))
	rB = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[344])))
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
	m.Env.PyErr_SetString(m, rN, rL+98310)
	a = m.M
	goto h
bc:
	kz = 0
	goto bd
}
func Fn7972(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fv, b, bM, fw, bh, bN, fx, fy, g, aN, bO, aO, bP, fz, bQ, bR int32
	var at, fA, bi, fB, fC, fD, fE, bj, fF, bS, bT, bU, bV, bW, aP, fG int32
	var fH, fI, e, bX, bY, fJ, fK, bZ, fL, fM, fN, o, aQ, aR, fO, au int32
	var fP, fQ, bk, fR, fS, fT, b0, F, bl, fU, fV, fW, fX, fY, bm, b1 int32
	var b2, b3, b4, fZ, av, b5, b6, b7, f0, bn, f1, aw, b8, b9, f2, f3 int32
	var f4, ca, G, f5, f6, bo, bp, cb, cc, cd, ce, ax, cf, ai, cg, f7 int32
	var s, ch, ci, cj, ck, f8, f9, ga, gb, cl, cm, R, cn, co, cp, cq int32
	var cr, cs, ct, cu, gc, gd, bq, c, cv, cw, cx, ge, br, gf, ay, cy int32
	var cz, gg, gh, gi, cA, S, cB, cC, cD, cE, cF, gj, cG, gk, cH, gl int32
	var gm, d, aS, cI, aT, cJ, gn, cK, cL, aj, gp, gq, cM, cN, cO, cP int32
	var K, cQ, cR, gr, az, gs, gt, gu, gv, gw, t, cS, cT, gx, gy, bs int32
	var cU, gz, gA, gB, gC, cV, aA, aU, cW, cX, cY, bt, gD, gE, p, cZ int32
	var c0, c1, gF, gG, gH, gI, aV, c2, c3, c4, c5, gJ, gK, aB, c6, aW int32
	var c7, gL, c8, gM, gN, gO, c9, aX, da, db, gP, dc, gQ, dd, gR, gS int32
	var ak, de, df, gT, aC, bu, dg, bv, gU, dh, bw, aD, bx, di, dj, by int32
	var bz, dk, dl, bA, dm, gV, al, dn, gW, do, gX, dp, gY, gZ, q, dq int32
	var g0, g1, g2, g3, dr, ds, aE, bB, dt, du, dv, dw, dx, T, g4, dy int32
	var g5, dz, g6, g7, U, dA, dB, g8, g9, ha, aF, dC, dD, dE, dF, dG int32
	var n, hb, dH, hc, dI, hd, he, f, dJ, dK, hf, hg, dL, hh, hi, hj int32
	var V, aY, dM, hk, hl, dN, dO, dP, dQ, dR, dS, dT, dU, dV, bC, dW int32
	var dX, bD, dY, dZ, d0, d1, hm, r, hn, ho, L, hp, hq, bE, bF, d2 int32
	var d3, d4, d5, aG, d6, d7, bG, H, d8, d9, bH, ea, bI, hr, hs, N int32
	var ht, eb, hu, ec, hv, hw, I, ed, ee, ef, eg, hx, hy, eh, hz, hA int32
	var hB, W, ei, ej, hC, hD, ek, el, em, en, bJ, eo, ep, bK, eq, er int32
	var es, et, hE, X, hF, eu, hG, Y, ev, hH, hI, aZ, ew, ex, ey, ez int32
	var eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, am, eK, eL, eM, eN, eO int32
	var eP, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, bL, eQ, eR, O, P int32
	var eS, eT, eU, aH, aI, aJ, aK, aL, an, u, v, w, x, y, z, A int32
	var B, C, D, E, eV, eW, ba, bb, Z, bc, bd, aa, ab, ac, ad, ae int32
	var eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, af, ag, ah, e9 int32
	var h, i, j, k, l, fa, ao, ap, aq, ar, as, fb, fc, fd, fe, ff int32
	var fg, J, Q, fh, fi, be, fj, fk, bf, fl, fm, fn, fo, hJ, hK, hL int32
	var hM, hN, fp, fq, bg, fr, fs, ft, aM int32
	var hO, fu int64
	_, _, _, _, _, _ = fA, fE, fI, gp, gE, hN
	fv = m.G0
	b = fv - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bM = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fw
	hO = *(*int64)(unsafe.Add(a, uint32(bM)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hO
	if l3 == 0 {
		goto C
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bh < 0 {
		goto e
	}
	if bh == 0 {
		goto C
	}
	if l2 != 0 {
		goto D
	}
	bN = 0
	fx = m.G1
	fy = Fn7962(m, l3, l1+l2<<2, b+64, b+56, bN, bh, fx+48308)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if fy < bN {
		goto at
	}
	if g != 0 {
		goto au
	}
	fn = b + 64
av:
	fo = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(fn)))
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fo + 48308
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hK
	hL = m.G16
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	hN = m.Env.PyErr_Format(m, hM, fo+97391, b+48)
	a = m.M
at:
	if g == 0 {
		goto e
	}
	fp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fp {
		goto e
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fq
	if fq != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
e:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bg == 0 {
		goto o
	}
	fr = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fr {
		goto o
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fs
	if fs != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
o:
	ft = m.G1
	Fn7830(m, ft+48284, 100, ft+2662)
	a = m.M
	aM = 0
j:
	m.G0 = b + 96
	return aM
f:
	fh = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fh {
		goto E
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fi
	if fi != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
E:
	be = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if be == 0 {
		goto p
	}
	fj = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fj {
		goto p
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fk
	if fk != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
p:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bf == 0 {
		aM = J
		goto j
	}
	fl = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fl {
		aM = J
		goto j
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fm
	if fm != 0 {
		aM = J
		goto j
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	aM = J
	goto j
q:
	if ao == 0 {
		goto r
	}
	fb = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fb {
		goto r
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fc
	if fc != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
r:
	if as == 0 {
		goto s
	}
	fd = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fd {
		goto s
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fe
	if fe != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
s:
	if ar == 0 {
		J = ap
		Q = aq
		goto f
	}
	ff = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ff {
		J = ap
		Q = aq
		goto f
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fg
	if fg != 0 {
		J = ap
		Q = aq
		goto f
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	J = ap
	Q = aq
	goto f
a:
	fa = m.G1
	Fn7830(m, fa+48284, k, fa+2662)
	a = m.M
	ao = h
	ap = 0
	aq = i
	ar = j
	as = l
	goto q
c:
	e9 = 0
	h = e9
	i = af
	j = ag
	k = ah
	l = e9
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aN
	bX = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bX {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bX + 1
aw:
	bY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fJ = m.G9
	fK = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[347])))
	if bY == fJ {
		goto ax
	}
	fL = m.G10
	if bY != fL {
		goto ay
	}
ax:
	fM = Fn7973(m, g, bZ)
	a = m.M
	o = fM
az:
	aQ = 0
	aR = 101
	if o == aQ {
		af = e
		ag = aQ
		ah = aR
		goto c
	}
	fO = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[348])))
	fP = m.G5
	if au != fP {
		goto aA
	}
	fQ = m.G5
	if o != fQ {
		goto k
	}
	av = 1
l:
	b5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b5 {
		goto G
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b6
	if b6 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
G:
	if av == 0 {
		goto H
	}
	b7 = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[349])))
	bn = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[350])))
	f1 = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, f0, bn, f1)
	a = m.M
	if aw == 0 {
		goto aB
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < b8 {
		G = aw
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = b8 + 1
	G = aw
I:
	f5 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	f6 = m.G32
	if f5 == f6 {
		goto aC
	}
	ax = G
	cf = b + 68
	ai = 0
	cg = -2147483647
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	f7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f7
	s = Fn7829(m, ax, cf, cg)
	a = m.M
	if ai == 0 {
		goto t
	}
	ch = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ch {
		goto t
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ci
	if ci != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
t:
	cj = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cj {
		goto J
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ck
	if ck != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
J:
	if s != 0 {
		goto aE
	}
	af = e
	ag = 0
	ah = aR
	goto c
D:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	aP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aP + 48308
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aP + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aP + 29282
	fG = m.G16
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = m.Env.PyErr_Format(m, fH, aP+107279, b+16)
	a = m.M
	goto e
K:
	bj = 0
	fF = *(*int32)(unsafe.Add(a, uint32(aO)+152))
	bS = m.T0[fF].(func(*base.Module, int32, int32) int32)(m, aO, bj)
	a = m.M
	if bS != 0 {
		e = bS
		goto F
	}
	bT = 100
	bU = m.G5
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < bV {
		af = bU
		ag = bj
		ah = bT
		goto c
	}
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(bW))) = bV + 1
	af = bW
	ag = bj
	ah = bT
	goto c
C:
	if l2 != 0 {
		goto D
	}
	bi = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bi + 48308
	fB = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fB
	fC = m.G16
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = m.Env.PyErr_Format(m, fD, bi+97391, b)
	a = m.M
	goto e
au:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aN == 0 {
		fn = b + 64 | 4
		goto av
	}
	bO = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[352])))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[353])))
	if bP < 1 {
		goto K
	}
	fz = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	if fz != 12 {
		goto K
	}
	bQ = m.G1
	bR = bP + -1
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[353]))) = bR
	at = *(*int32)(unsafe.Add(a, uint32(bQ+981204+bR<<2)+1768))
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(at))) = 0
	fA = m.Env.PyObject_Init(m, at, aO)
	a = m.M
	m.Env.PyObject_GC_Track(m, at)
	a = m.M
	e = at
	goto F
ay:
	fN = m.Env.PyObject_GetItem(m, g, bZ)
	a = m.M
	o = fN
	goto az
L:
	h = c
	i = e
	j = bq
	k = 104
	l = 0
	goto a
m:
	if aa == 0 {
		goto u
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eX {
		goto u
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eY
	if eY != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
u:
	if ab == 0 {
		goto v
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eZ {
		goto v
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = e0
	if e0 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
v:
	if Z == 0 {
		goto w
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < e1 {
		goto w
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = e2
	if e2 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
w:
	if ac == 0 {
		goto x
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < e3 {
		goto x
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = e4
	if e4 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
x:
	if ad == 0 {
		goto y
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < e5 {
		goto y
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = e6
	if e6 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
y:
	if ae == 0 {
		goto z
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < e7 {
		goto z
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = e8
	if e8 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
z:
	h = ba
	i = e
	j = bb
	k = bd
	l = bc
	goto a
b:
	eV = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eV {
		ba = u
		bb = w
		Z = x
		bc = y
		bd = z
		aa = A
		ab = B
		ac = C
		ad = D
		ae = E
		goto m
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eW
	if eW != 0 {
		ba = u
		bb = w
		Z = x
		bc = y
		bd = z
		aa = A
		ab = B
		ac = C
		ad = D
		ae = E
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	ba = u
	bb = w
	Z = x
	bc = y
	bd = z
	aa = A
	ab = B
	ac = C
	ad = D
	ae = E
	goto m
g:
	an = 0
	u = aH
	v = aI
	w = aJ
	x = an
	y = aK
	z = aL
	A = an
	B = an
	C = an
	D = an
	E = an
	goto b
aF:
	fZ = m.Env.PyUnicode_Equal(m, o, au)
	a = m.M
	av = base.B2i32(fZ != 0)
	goto l
k:
	b0 = 101
	F = m.Env.PyObject_RichCompare(m, o, au, int32(2))
	a = m.M
	if F != 0 {
		goto aG
	}
	bl = 0
	aH = bl
	aI = o
	aJ = bl
	aK = bl
	aL = b0
	goto g
aA:
	bk = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fR = m.G25
	if bk == fR {
		goto k
	}
	fS = m.G27
	if bk != fS {
		goto aH
	}
	if o != au {
		goto k
	}
	av = 1
	goto l
aH:
	fT = m.G33
	if bk != fT {
		goto k
	}
	if o != au {
		goto aF
	}
	av = 1
	goto l
aG:
	fU = m.G26
	if F == fU {
		goto M
	}
	fV = m.G14
	if F == fV {
		goto M
	}
	fW = m.G5
	if F != fW {
		goto aI
	}
M:
	fX = m.G26
	bm = base.B2i32(F == fX)
aJ:
	b1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b1 {
		goto N
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b2
	if b2 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
N:
	b3 = 0
	if b3 <= bm {
		av = bm
		goto l
	}
	b4 = 0
	aH = b3
	aI = o
	aJ = b4
	aK = b4
	aL = b0
	goto g
aI:
	fY = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	bm = fY
	goto aJ
d:
	eS = m.G5
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < eT {
		ao = c
		ap = eS
		aq = e
		ar = O
		as = P
		goto q
	}
	eU = m.G5
	*(*int32)(unsafe.Add(a, uint32(eU))) = eT + 1
	ao = c
	ap = eU
	aq = e
	ar = O
	as = P
	goto q
aK:
	eQ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eQ {
		O = n
		P = d
		goto d
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eR
	if eR != 0 {
		O = n
		P = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	O = n
	P = d
	goto d
A:
	bL = 0
	if a1 == bL {
		ba = a0
		bb = a2
		Z = a3
		bc = a4
		bd = a5
		aa = a6
		ab = a7
		ac = a8
		ad = a9
		ae = bL
		goto m
	}
	u = a0
	v = a1
	w = a2
	x = a3
	y = a4
	z = a5
	A = a6
	B = a7
	C = a8
	D = a9
	E = bL
	goto b
H:
	ct = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ct {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ct + 1
aL:
	cu = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	bq = 0
	c = m.Env.PyObject_VectorcallMethod(m, gd, b+64, int32(-2147483646), bq)
	a = m.M
	cv = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cv {
		goto O
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cw
	if cw != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
O:
	if c != 0 {
		goto aM
	}
	af = e
	ag = bq
	ah = 103
	goto c
aB:
	b9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b9 == 0 {
		goto aN
	}
	f2 = m.G20
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = m.Env.PyErr_GivenExceptionMatches(m, b9, f3)
	a = m.M
	if f4 == 0 {
		af = e
		ag = aQ
		ah = aR
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aN:
	ca = Fn7833(m, bn)
	a = m.M
	if ca == 0 {
		af = e
		ag = aQ
		ah = aR
		goto c
	}
	G = ca
	goto I
aC:
	bo = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(G)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cb {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cb + 1
aO:
	cc = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < cc {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = cc + 1
aP:
	cd = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cd {
		goto P
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ce
	if ce != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
P:
	ax = bo
	cf = b + 64
	ai = bp
	cg = 2
	goto aD
aE:
	f8 = m.G26
	if s == f8 {
		goto Q
	}
	f9 = m.G14
	if s == f9 {
		goto Q
	}
	ga = m.G5
	if s != ga {
		goto aQ
	}
Q:
	gb = m.G26
	cn = base.B2i32(s == gb)
aR:
	co = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < co {
		goto R
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cp
	if cp != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
R:
	if cn == 0 {
		goto H
	}
	cq = m.G5
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < cr {
		J = cq
		Q = e
		goto f
	}
	cs = m.G5
	*(*int32)(unsafe.Add(a, uint32(cs))) = cr + 1
	J = cs
	Q = e
	goto f
aQ:
	cl = 0
	cm = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if cl <= cm {
		cn = cm
		goto aR
	}
	R = 0
	a0 = R
	a1 = s
	a2 = R
	a3 = R
	a4 = R
	a5 = 101
	a6 = cl
	a7 = R
	a8 = R
	a9 = R
	goto A
aM:
	cx = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[349])))
	br = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[356])))
	gf = *(*int32)(unsafe.Add(a, uint32(br)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, ge, br, gf)
	a = m.M
	if ay == 0 {
		goto aS
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cy {
		S = ay
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = cy + 1
	S = ay
S:
	cB = m.Env.PyObject_IsInstance(m, c, S)
	a = m.M
	if cB != -1 {
		goto aT
	}
	cC = 0
	aH = c
	aI = S
	aJ = cC
	aK = cC
	aL = 104
	goto g
aS:
	cz = m.Env.PyErr_Occurred(m)
	a = m.M
	if cz == 0 {
		goto aU
	}
	gg = m.G20
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	gi = m.Env.PyErr_GivenExceptionMatches(m, cz, gh)
	a = m.M
	if gi == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aU:
	cA = Fn7833(m, br)
	a = m.M
	if cA == 0 {
		goto L
	}
	S = cA
	goto S
aT:
	cD = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cD {
		goto T
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cE
	if cE != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
T:
	if cB == 0 {
		cF = 0
		O = cF
		P = cF
		goto d
	}
	gj = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[357])))
	gk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(gk)+72))
	if cH == 0 {
		goto aV
	}
	gl = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, c, cG)
	a = m.M
	d = gl
aW:
	aS = 0
	if d != 0 {
		goto aX
	}
	h = c
	i = e
	j = aS
	k = 105
	l = 0
	goto a
aV:
	gm = m.Env.PyObject_GetAttr(m, c, cG)
	a = m.M
	d = gm
	goto aW
aX:
	cI = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[358])))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[359])))
	if cJ < 1 {
		goto U
	}
	gn = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	if gn != 20 {
		goto U
	}
	cK = m.G1
	cL = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[359]))) = cL
	aj = *(*int32)(unsafe.Add(a, uint32(cK+981204+cL<<2)+1804))
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = 0
	fu = 0
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = fu
	*(*int64)(unsafe.Add(a, uint32(aj))) = fu
	gp = m.Env.PyObject_Init(m, aj, aT)
	a = m.M
	m.Env.PyObject_GC_Track(m, aj)
	a = m.M
	K = aj
aY:
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = e
	cQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cQ {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cQ + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = d
	cR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cR {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cR + 1
a0:
	gr = m.G2
	az = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[360])))
	gt = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[361])))
	gu = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[362])))
	gv = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[363])))
	gw = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[364])))
	t = Fn7975(m, gs, gr+4484, gt, K, gu, gv, gw)
	a = m.M
	if t == 0 {
		aA = K
		goto B
	}
	cS = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cS {
		goto V
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cT
	if cT != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
V:
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(t)+60)))
	gy = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+60)) = uint8(gy)
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bs
	if gx == bs {
		goto a1
	}
	cU = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[365])))
	gA = *(*int32)(unsafe.Add(a, uint32(t)+4))
	gB = m.G34
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	if gA == gz {
		goto a2
	}
	cV = 58699
a3:
	m.Env.PyErr_SetString(m, gC, cU+cV)
	a = m.M
	cZ = bs
a4:
	aH = c
	aI = t
	aJ = cZ
	aK = d
	aL = 106
	goto g
a5:
	c0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c0 {
		goto W
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c1
	if c1 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
W:
	gF = m.G26
	if p == gF {
		goto X
	}
	gG = m.G14
	if p == gG {
		goto X
	}
	gH = m.G5
	if p != gH {
		goto a6
	}
X:
	gI = m.G26
	c3 = base.B2i32(p == gI)
a7:
	c4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c4 {
		goto Y
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c5
	if c5 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Y:
	if c3 == 0 {
		goto a8
	}
	O = 0
	P = d
	goto d
a1:
	bt = 0
	gD = m.G5
	gE = Fn7851(m, t, gD, b+64, bt)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(t)+60)) = uint8(bt)
	p = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if p != 0 {
		goto a5
	}
	cZ = bt
	goto a4
B:
	aU = 106
	cW = m.G1
	Fn7830(m, cW+35567, aU, cW+2662)
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cX {
		h = c
		i = e
		j = aS
		k = aU
		l = d
		goto a
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cY
	if cY != 0 {
		h = c
		i = e
		j = aS
		k = aU
		l = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	h = c
	i = e
	j = aS
	k = aU
	l = d
	goto a
U:
	gq = *(*int32)(unsafe.Add(a, uint32(aT)+152))
	cM = m.T0[gq].(func(*base.Module, int32, int32) int32)(m, aT, 0)
	a = m.M
	if cM != 0 {
		K = cM
		goto aY
	}
	cN = m.G5
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < cO {
		aA = cN
		goto B
	}
	cP = m.G5
	*(*int32)(unsafe.Add(a, uint32(cP))) = cO + 1
	aA = cP
	goto B
a2:
	cV = 58727
	goto a3
Z:
	dw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dw {
		goto aa
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dx
	if dx != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aa:
	if dv == 0 {
		goto a9
	}
	T = m.Env.PyDict_New(m)
	a = m.M
	if T != 0 {
		goto ba
	}
	h = c
	i = e
	j = dq
	k = 110
	l = d
	goto a
bb:
	bB = 106
	dt = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dt {
		h = c
		i = e
		j = aV
		k = bB
		l = d
		goto a
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = du
	if du != 0 {
		h = c
		i = e
		j = aV
		k = bB
		l = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	h = c
	i = e
	j = aV
	k = bB
	l = d
	goto a
a6:
	aV = 0
	c2 = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if c2 < aV {
		goto bb
	}
	c3 = c2
	goto a7
a8:
	gJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gK = m.G11
	aB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if gJ != gK {
		goto bc
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if c6 <= aW {
		goto ab
	}
	if aW <= c6>>1 {
		goto ab
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < c7 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = c7 + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aW + 1
	gL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(gL+aW<<2))) = aB
n:
	gP = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[366])))
	gQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(gQ)+72))
	if dd == 0 {
		goto be
	}
	gR = m.T0[dd].(func(*base.Module, int32, int32) int32)(m, c, dc)
	a = m.M
	ak = gR
bf:
	if ak != 0 {
		goto bg
	}
	h = c
	i = e
	j = 0
	k = 108
	l = d
	goto a
bc:
	gN = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	c9 = 0
	aX = m.Env.PyObject_VectorcallMethod(m, gO, b+64, int32(-2147483646), c9)
	a = m.M
	if aX != 0 {
		goto bh
	}
	h = c
	i = e
	j = c9
	k = 107
	l = d
	goto a
ab:
	c8 = 0
	gM = m.Env.PyList_Append(m, d, aB)
	a = m.M
	if c8 <= gM {
		goto n
	}
	h = c
	i = e
	j = c8
	k = 107
	l = d
	goto a
bh:
	da = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < da {
		goto n
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = db
	if db != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	goto n
be:
	gS = m.Env.PyObject_GetAttr(m, c, dc)
	a = m.M
	ak = gS
	goto bf
bg:
	de = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < de {
		goto ac
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = df
	if df != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ac:
	gT = m.G5
	if ak == gT {
		O = 0
		P = d
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bu {
		bv = bu
		goto bi
	}
	dg = bu + 1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dg
	bv = dg
bi:
	gU = m.G20
	dh = 0
	bw = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(gU)))
	if bw == aD {
		al = dh
		goto h
	}
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+172))
	if bx == 0 {
		goto bj
	}
	di = 1
	dj = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	if dj < di {
		al = di
		goto h
	}
	by = bx + 16
	bz = dj + -1
bk:
	dk = *(*int32)(unsafe.Add(a, uint32(by)))
	dl = base.B2i32(dk != aD)
	if dk == aD {
		al = dl
		goto h
	}
	if bz != 0 {
		by = by + 4
		bz = bz + -1
		goto bk
	}
	al = dl
h:
	if 1073741823 < bv {
		goto ad
	}
	dn = bv + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dn
	if dn != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ad:
	if al == 0 {
		goto bl
	}
	O = 0
	P = d
	goto d
bj:
	bA = bw
bm:
	if bA == 0 {
		goto bn
	}
	dm = *(*int32)(unsafe.Add(a, uint32(bA)+128))
	if dm != aD {
		bA = dm
		goto bm
	}
	al = dh
	goto h
bn:
	gV = m.G23
	al = base.B2i32(aD != gV)
	goto h
bl:
	gW = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[368])))
	gX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(gX)+72))
	if dp == 0 {
		goto bo
	}
	gY = m.T0[dp].(func(*base.Module, int32, int32) int32)(m, c, do)
	a = m.M
	q = gY
bp:
	dq = 0
	if q != 0 {
		goto bq
	}
	h = c
	i = e
	j = dq
	k = 111
	l = d
	goto a
bo:
	gZ = m.Env.PyObject_GetAttr(m, c, do)
	a = m.M
	q = gZ
	goto bp
bq:
	g0 = m.G26
	if q == g0 {
		goto ae
	}
	g1 = m.G14
	if q == g1 {
		goto ae
	}
	g2 = m.G5
	if q != g2 {
		goto br
	}
ae:
	g3 = m.G26
	dv = base.B2i32(q == g3)
	goto Z
br:
	dr = 0
	ds = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if dr <= ds {
		dv = ds
		goto Z
	}
	aE = 0
	a0 = c
	a1 = q
	a2 = aE
	a3 = aE
	a4 = d
	a5 = 111
	a6 = dr
	a7 = aE
	a8 = aE
	a9 = aE
	goto A
i:
	hb = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[366])))
	hc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(hc)+72))
	if dI == 0 {
		goto bs
	}
	hd = m.T0[dI].(func(*base.Module, int32, int32) int32)(m, c, dH)
	a = m.M
	f = hd
bt:
	if f != 0 {
		goto bu
	}
	h = c
	i = e
	j = n
	k = 114
	l = d
	goto a
a9:
	dE = m.G5
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < dF {
		n = dE
		goto i
	}
	dG = m.G5
	*(*int32)(unsafe.Add(a, uint32(dG))) = dF + 1
	n = dG
	goto i
ba:
	g4 = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[368])))
	g5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(g5)+72))
	if dz == 0 {
		goto bv
	}
	g6 = m.T0[dz].(func(*base.Module, int32, int32) int32)(m, c, dy)
	a = m.M
	U = g6
bw:
	dA = 110
	if U != 0 {
		goto bx
	}
	aH = c
	aI = T
	aJ = 0
	aK = d
	aL = dA
	goto g
bv:
	g7 = m.Env.PyObject_GetAttr(m, c, dy)
	a = m.M
	U = g7
	goto bw
bx:
	dB = 0
	g8 = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[369])))
	ha = m.Env.PyDict_SetItem(m, T, g9, U)
	a = m.M
	if !(dB <= ha) {
		aF = 0
		u = c
		v = T
		w = dB
		x = aF
		y = d
		z = dA
		A = U
		B = aF
		C = aF
		D = aF
		E = aF
		goto b
	}
	dC = *(*int32)(unsafe.Add(a, uint32(U)))
	if !(dC <= 1073741823) {
		n = T
		goto i
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dD
	if dD != 0 {
		n = T
		goto i
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	n = T
	goto i
bs:
	he = m.Env.PyObject_GetAttr(m, c, dH)
	a = m.M
	f = he
	goto bt
bu:
	dJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dJ {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dJ + 1
by:
	dK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hf = m.G9
	hg = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[347])))
	if dK == hf {
		goto bz
	}
	hh = m.G10
	if dK != hh {
		goto bA
	}
bz:
	hi = Fn7973(m, g, dL)
	a = m.M
	V = hi
bB:
	if V != 0 {
		goto bC
	}
	aY = 0
	dP = aY
	dQ = aY
	dR = aY
	dS = aY
bD:
	u = c
	v = f
	w = n
	x = dP
	y = d
	z = 117
	A = f
	B = 0
	C = dQ
	D = dR
	E = dS
	goto b
bA:
	hj = m.Env.PyObject_GetItem(m, g, dL)
	a = m.M
	V = hj
	goto bB
bE:
	dT = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dT {
		goto af
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dU
	if dU != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
af:
	if dN == 0 {
		goto bF
	}
	dV = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[370])))
	dW = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741824 <= dW {
		r = bC
		goto ag
	}
	dZ = dW
	d0 = dV + 981628
	d1 = bC
bG:
	*(*int32)(unsafe.Add(a, uint32(d1))) = dZ + 1
	hm = *(*int32)(unsafe.Add(a, uint32(d0)))
	r = hm
ag:
	hn = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[371])))
	L = Fn7822(m, ho)
	a = m.M
	if L != 0 {
		goto bH
	}
	ea = 0
bI:
	bI = 0
	u = c
	v = f
	w = n
	x = bI
	y = d
	z = 119
	A = f
	B = r
	C = bI
	D = bI
	E = ea
	goto b
bC:
	dM = 0
	hk = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[348])))
	dN = Fn7967(m, V, hl)
	a = m.M
	if dM <= dN {
		goto bE
	}
	dO = 0
	dP = V
	dQ = dO
	dR = dO
	dS = dM
	goto bD
bF:
	dX = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[372])))
	dY = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < dY {
		r = bD
		goto ag
	}
	dZ = dY
	d0 = dX + 981680
	d1 = bD
	goto bG
bJ:
	hr = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[373])))
	N = Fn7822(m, hs)
	a = m.M
	if N != 0 {
		goto bK
	}
	ed = 0
bL:
	u = c
	v = f
	w = n
	x = H
	y = d
	z = 120
	A = f
	B = r
	C = 0
	D = ed
	E = bH
	goto b
bH:
	hp = *(*int32)(unsafe.Add(a, uint32(L)+4))
	hq = m.G32
	if hp == hq {
		goto bM
	}
	aG = L
	d6 = b + 68
	d7 = -2147483648
	bG = 0
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bG
	H = Fn7829(m, aG, d6, d7)
	a = m.M
	Fn7806(m, bG)
	a = m.M
	d8 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < d8 {
		goto ah
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = d9
	if d9 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ah:
	bH = 0
	if H != 0 {
		goto bJ
	}
	ea = bH
	goto bI
bM:
	bE = *(*int32)(unsafe.Add(a, uint32(L)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(L)+12))
	d2 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < d2 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = d2 + 1
bO:
	d3 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < d3 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = d3 + 1
bP:
	d4 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < d4 {
		goto ai
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = d5
	if d5 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ai:
	aG = bE
	d6 = b + 64
	d7 = 1
	bG = bF
	goto bN
bQ:
	ee = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ee {
		goto aj
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ef
	if ef != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aj:
	eg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hx = m.G9
	hy = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[347])))
	if eg == hx {
		goto bR
	}
	hz = m.G10
	if eg != hz {
		goto bS
	}
bR:
	hA = Fn7973(m, g, eh)
	a = m.M
	W = hA
bT:
	ei = 123
	if W != 0 {
		goto bU
	}
	u = c
	v = f
	w = n
	x = H
	y = d
	z = ei
	A = f
	B = r
	C = I
	D = 0
	E = bH
	goto b
bK:
	ht = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[374])))
	hu = *(*int32)(unsafe.Add(a, uint32(N)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(hu)+72))
	if ec == 0 {
		goto bV
	}
	hv = m.T0[ec].(func(*base.Module, int32, int32) int32)(m, N, eb)
	a = m.M
	I = hv
bW:
	if I != 0 {
		goto bQ
	}
	ed = N
	goto bL
bV:
	hw = m.Env.PyObject_GetAttr(m, N, eb)
	a = m.M
	I = hw
	goto bW
bS:
	hB = m.Env.PyObject_GetItem(m, g, eh)
	a = m.M
	W = hB
	goto bT
bU:
	ej = 0
	hC = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[348])))
	ek = Fn7967(m, W, hD)
	a = m.M
	if !(ej <= ek) {
		u = c
		v = f
		w = n
		x = H
		y = d
		z = ei
		A = f
		B = r
		C = I
		D = ej
		E = W
		goto b
	}
	el = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < el {
		goto ak
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = em
	if em != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ak:
	if ek == 0 {
		goto bX
	}
	en = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[375])))
	eo = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741824 <= eo {
		X = bJ
		goto al
	}
	er = en + 981580
	es = eo
	et = bJ
bY:
	*(*int32)(unsafe.Add(a, uint32(et))) = es + 1
	hE = *(*int32)(unsafe.Add(a, uint32(er)))
	X = hE
al:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	hF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hF
	eu = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hG
	Y = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[376])))
	if Y != 0 {
		goto bZ
	}
	eK = f
	eL = H
	eM = f
	eN = r
	eO = I
	eP = X
b0:
	a0 = c
	a1 = eK
	a2 = n
	a3 = eL
	a4 = d
	a5 = 114
	a6 = eM
	a7 = eN
	a8 = eO
	a9 = eP
	goto A
bX:
	ep = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[377])))
	eq = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < eq {
		X = bK
		goto al
	}
	er = ep + 981584
	es = eq
	et = bK
	goto bY
bZ:
	ev = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ev {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ev + 1
b1:
	hH = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[378])))
	aZ = m.Env.PyObject_VectorcallMethod(m, hI, b+64, int32(-2147483647), Y)
	a = m.M
	ew = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ew {
		goto am
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ex
	if ex != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
am:
	ey = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ey {
		goto an
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ez
	if ez != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
an:
	eA = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eA {
		goto ao
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eB
	if eB != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ao:
	eC = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eC {
		goto ap
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eD
	if eD != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ap:
	eE = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eE {
		goto aq
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eF
	if eF != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aq:
	eG = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eG {
		goto ar
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eH
	if eH != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ar:
	eI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eI {
		goto as
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eJ
	if eJ != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
as:
	if aZ != 0 {
		goto aK
	}
	am = 0
	eK = am
	eL = am
	eM = am
	eN = am
	eO = am
	eP = am
	goto b0
}
func Fn8515(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var pN, b, gu, dl, gv, pO, gw, gx, ce, pP, pQ, gy, gz, gA, gB, gC int32
	var l, gD, pR, gE, pS, gF, pT, pU, a2, d9, pV, gG, gH, gI, pW, dm int32
	var pX, gJ, pY, pZ, at, ea, gK, gL, gM, gN, p0, p1, p2, p3, bQ, gO int32
	var gP, p4, gQ, p5, p6, aB, gR, p7, p8, gS, p9, qa, qb, au, q, gT int32
	var gU, eb, gV, gW, gX, gY, qc, qd, qe, qf, e, gZ, g0, g1, g2, qg int32
	var qh, g3, av, g4, g5, qi, qj, qk, ql, g6, g7, J, g8, g9, ha, ec int32
	var hb, hc, hd, he, qm, hf, hg, qn, hh, g, hi, j, a3, qo, ed, hj int32
	var qp, qq, cf, hk, qr, qs, hl, qt, qu, qv, C, aC, hm, qw, qx, hn int32
	var ho, hp, hq, hr, dn, a4, qy, hs, bR, qz, ee, do, dp, dq, ht, k int32
	var dr, cg, hu, ds, a5, c, a6, f, a7, D, a8, aD, a9, t, ba, r int32
	var bb, i, bc, A, bd, E, be, qA, qB, hv, qC, ef, hw, eg, hx, hy int32
	var eh, ei, hz, hA, qD, qE, qF, hB, hC, hD, hE, hF, qG, ej, qH, ch int32
	var hG, hH, qI, qJ, qK, hI, aE, qL, hJ, qM, hK, qN, qO, aF, hL, hM int32
	var qP, qQ, ci, cj, hN, hO, ek, hP, hQ, aV, bf, dt, du, hR, bg, hS int32
	var hT, hU, hV, qR, hW, qS, hX, qT, qU, hY, hZ, h0, h1, h2, qV, qW int32
	var h3, qX, qY, qZ, aW, q0, h4, q1, h5, q2, q3, h6, h7, h8, h9, ia int32
	var ib, q4, q5, bh, q6, ic, q7, id, q8, q9, ie, ig, ih, ii, ra, ij int32
	var rb, ik, rc, rd, bi, il, re, rf, im, in, io, el, dv, dw, dx, bj int32
	var d, dy, ip, iq, ir, is, it, iu, rg, rh, bS, em, iv, iw, ix, ri int32
	var rj, rk, rl, rm, rn, ro, rp, iy, iz, rq, bT, bk, o, iA, iB, iC int32
	var rr, rs, iD, rt, ru, rv, bU, en, iE, rw, n, iF, iG, iH, iI, iJ int32
	var rx, eo, ry, ck, iK, iL, rz, rA, rB, iM, aG, rC, iN, rD, iO, rE int32
	var rF, aH, iP, iQ, rG, iR, rH, iS, rI, rJ, aI, cl, iT, iU, rK, rL int32
	var rM, iV, iW, u, iX, iY, iZ, i0, i1, rN, rO, i2, rP, rQ, rR, h int32
	var p, bV, i3, i4, rS, cm, rT, rU, ep, rV, rW, rX, rY, i5, aJ, rZ int32
	var r0, r1, r2, r3, eq, i6, i7, i8, i9, r4, cn, r5, r6, er, r7, r8 int32
	var r9, sa, ja, aK, sb, sc, sd, se, sf, es, jb, jc, jd, je, sg, jf int32
	var sh, jg, si, sj, ah, et, jh, sk, sl, ji, sm, sn, so, aL, jj, jk int32
	var jl, jm, sp, sq, sr, ss, F, jn, jo, jp, jq, jr, js, jt, st, eu int32
	var su, co, ju, jv, sv, sw, sx, jw, v, jx, sy, ev, sz, cp, jy, jz int32
	var sA, sB, sC, jA, K, jB, sD, ew, sE, cq, jC, jD, sF, sG, sH, jE int32
	var aM, sI, jF, sJ, jG, sK, sL, G, bl, jH, jI, jJ, jK, sM, sN, w int32
	var jL, jM, sO, sP, sQ, sR, jN, jO, jP, sS, cr, sT, sU, ex, sV, sW int32
	var sX, sY, jQ, aN, sZ, s0, s1, s2, s3, ey, jR, jS, jT, jU, jV, s4 int32
	var s5, s6, s7, jW, s8, ez, s9, cs, jX, jY, ta, tb, tc, jZ, s, j0 int32
	var j1, td, te, j2, tf, tg, th, bW, aX, dz, ti, tj, bm, j3, j4, j5 int32
	var j6, j7, j8, j9, tk, eA, tl, ct, ka, kb, tm, tn, to, kc, aw, kd int32
	var ke, kf, kg, tp, tq, tr, ts, H, kh, ki, L, eB, kj, tt, tu, kk int32
	var tv, tw, tx, bn, kl, km, ty, tz, tA, kn, ko, eC, tB, tC, tD, tE int32
	var tF, tG, kp, kq, tH, kr, tI, ks, tJ, tK, kt, tL, tM, tN, tO, ku int32
	var eD, kv, kw, kx, ky, ax, kz, kA, kB, kC, kD, tP, tQ, tR, tS, bo int32
	var kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN, kO, kP, kQ, bp, kR, kS int32
	var aY, kT, cu, eE, I, tT, tU, dA, cv, kU, kV, kW, kX, tV, kY, eF int32
	var tW, kZ, k0, cw, bq, k1, cx, k2, eG, k3, k4, k5, k6, k7, k8, k9 int32
	var la, ay, eH, lb, lc, ld, le, tX, tY, tZ, t0, br, lf, lg, lh, li int32
	var lj, lk, ll, lm, ln, lo, eI, eJ, lp, lq, lr, ls, lt, cy, cz, cA int32
	var cB, cC, cD, cE, cF, eK, eL, eM, eN, dB, eO, eP, lu, t1, eQ, t2 int32
	var cG, lv, lw, t3, t4, t5, lx, x, ly, t6, eR, t7, cH, lz, lA, t8 int32
	var t9, ua, lB, aO, lC, ub, eS, uc, cI, lD, lE, ud, ue, uf, lF, aP int32
	var ug, lG, uh, lH, ui, uj, ai, cJ, lI, lJ, lK, lL, lM, uk, ul, lN int32
	var um, un, uo, bX, eT, up, uq, cK, lO, lP, lQ, lR, eU, ur, us, eV int32
	var eW, lS, lT, lU, lV, lW, cL, bY, lX, lY, eX, lZ, l2, l3, l4, l5 int32
	var l6, l7, az, l8, l9, ma, mb, ut, uu, uv, uw, bs, mc, md, me, mf int32
	var mg, mh, eY, eZ, z, y, mi, ux, e0, uy, cM, mj, mk, uz, uA, uB int32
	var ml, aQ, uC, mm, uD, mn, uE, uF, B, cN, dC, mo, mp, e1, uG, mq int32
	var uH, uI, uJ, uK, uL, uM, uN, uO, uP, uQ, uR, dD, e2, mr, ms, mt int32
	var mu, mv, mw, mx, my, bt, uS, uT, aR, e3, mz, mA, mB, mC, mD, mE int32
	var mF, mG, uU, e4, uV, cO, mH, mI, uW, uX, uY, mJ, aS, uZ, mK, u0 int32
	var mL, u1, u2, aT, mM, mN, u3, mO, u4, mP, u5, u6, bu, mQ, mR, mS int32
	var u7, u8, e5, e6, mT, mU, mV, mW, bv, mX, bZ, mY, u9, bw, mZ, aU int32
	var m0, m1, m2, m3, m4, m5, m6, m7, m8, m9, dE, na, nb, nc, nd, ne int32
	var nf, ng, nh, ni, nj, nk, dF, nl, va, vb, nm, nn, no, e7, np, nq int32
	var nr, ns, nt, nu, nv, nw, nx, ny, nz, nA, e8, e9, fa, fb, fc, fd int32
	var fe, nB, nC, nD, ff, b0, fg, fh, fi, dG, nE, nF, nG, nH, nI, nJ int32
	var nK, aj, ak, al, am, an, ao, ap, aq, ar, nL, cP, nM, nN, nO, nP int32
	var nQ, nR, nS, b1, nT, nU, nV, nW, nX, nY, nZ, n0, n1, n2, n3, n4 int32
	var n5, n6, n7, n8, n9, oa, ob, oc, od, oe, of, og, oh, oi, oj, ok int32
	var ol, om, on, oo, op, oq, or, fj, fk, aZ, fl, fm, fn, fo, fp, fq int32
	var fr, fs, ft, fu, os, fv, fw, fx, as, dH, dI, dJ, dK, dL, dM, dN int32
	var dO, dP, dQ, dR, dS, dT, dU, ot, ou, ov, ow, ox, oy, oz, oA, oB int32
	var oC, oD, oE, oF, oG, oH, oI, oJ, fy, fz, fA, fB, fC, fD, fE, fF int32
	var fG, fH, fI, fJ, fK, fL, fM, fN, fO, oK, oL, oM, oN, oO, oP, oQ int32
	var oR, oS, oT, oU, oV, oW, oX, oY, oZ, o0, o1, o2, fP, fQ, fR, cQ int32
	var fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7 int32
	var o3, o4, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl int32
	var gm, gn, gp, gq, gr, gs, N, O, P, Q, R, S, T, U, V, W int32
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, o5, o6, bx, cR, by, cS int32
	var bz, cT, cU, cV, bA, bB, bC, bD, cW, cX, cY, cZ, c0, c1, c2, c3 int32
	var c4, o7, o8, o9, pa, pb, pc, pd, pe, pf, pg, ph, pi, pj, pk, dV int32
	var dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, pl, pm, b2 int32
	var b3, b4, c5, b5, b6, b7, b8, b9, ca, cb, cc, cd, pn, gt, c6, c7 int32
	var c8, c9, da, db, dc, dd, de, df, dg, dh, di, po, pp, bE, bF, bG int32
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, pq, pr, ps, pt, pu, pv, pw int32
	var px, py, pz, pA, pB, pC, pD, pE, pF, pG, pH, dj, dk, pI, a0, a1 int32
	var aA, pJ, pK int32
	var vc, vd, pL, pM int64
	var ve float64
	_ = pP
	pN = m.G0
	b = pN - 32
	m.G0 = b
	gu = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[379])))
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[380])))
	if gv < 1 {
		goto ag
	}
	pO = *(*int32)(unsafe.Add(a, uint32(dl)+16))
	if pO != 12 {
		goto ag
	}
	gw = m.G1
	gx = gv + -1
	*(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[380]))) = gx
	ce = *(*int32)(unsafe.Add(a, uint32(gw+984276+gx<<2)+3300))
	*(*int32)(unsafe.Add(a, uint32(ce)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ce))) = 0
	pP = m.Env.PyObject_Init(m, ce, dl)
	a = m.M
	m.Env.PyObject_GC_Track(m, ce)
	a = m.M
	l = ce
cu:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = l1
	gD = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < gD {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = gD + 1
cv:
	pR = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[381])))
	pS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gF = *(*int32)(unsafe.Add(a, uint32(pS)+72))
	if gF == 0 {
		goto cw
	}
	pT = m.T0[gF].(func(*base.Module, int32, int32) int32)(m, l0, gE)
	a = m.M
	a2 = pT
cx:
	if a2 != 0 {
		goto cy
	}
	dj = 537
	dk = l
h:
	pI = m.G1
	Fn8167(m, pI+48974, dj, pI+1010)
	a = m.M
	a0 = 0
	a1 = b
	aA = dk
d:
	pJ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < pJ {
		goto ah
	}
	pK = pJ + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = pK
	if pK != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ah:
	m.G0 = a1 + 32
	return a0
ag:
	pQ = *(*int32)(unsafe.Add(a, uint32(dl)+152))
	gy = m.T0[pQ].(func(*base.Module, int32, int32) int32)(m, dl, 0)
	a = m.M
	if gy != 0 {
		l = gy
		goto cu
	}
	gz = 535
	gA = m.G5
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	if 1073741823 < gB {
		dj = gz
		dk = gA
		goto h
	}
	gC = m.G5
	*(*int32)(unsafe.Add(a, uint32(gC))) = gB + 1
	dj = gz
	dk = gC
	goto h
cw:
	pU = m.Env.PyObject_GetAttr(m, l0, gE)
	a = m.M
	a2 = pU
	goto cx
cy:
	d9 = 0
	pV = *(*int32)(unsafe.Add(a, uint32(l)+8))
	gG = m.Env.PySequence_Contains(m, a2, pV)
	a = m.M
	if d9 <= gG {
		goto cz
	}
	fv = a2
	fw = d9
	fx = 537
ai:
	as = 0
	dH = fv
	dI = fw
	dJ = fx
	dK = as
	dL = as
	dM = as
	dN = as
	dO = as
	dP = as
	dQ = as
	dR = as
	dS = as
	dT = as
	dU = as
p:
	ot = 0
	ou = ot
	ov = dH
	ow = ot
	ox = dI
	oy = dJ
	oz = dK
	oA = dL
	oB = dM
	oC = dN
	oD = dO
	oE = dP
	oF = dQ
	oG = dR
	oH = dS
	oI = dT
	oJ = dU
cA:
	fy = ou
	fz = ov
	fA = ow
	fB = ox
	fC = oy
	fD = oz
	fE = oA
	fF = oB
	fG = oC
	fH = oD
	fI = oE
	fJ = oF
	fK = oG
	fL = oH
	fM = oI
	fN = oJ
	fO = 0
aj:
	oK = fy
	oL = fz
	oM = fA
	oN = fB
	oO = fC
	oP = fD
	oQ = 0
	oR = fE
	oS = fF
	oT = fG
	oU = fH
	oV = fI
	oW = fJ
	oX = fK
	oY = fL
	oZ = fM
	o0 = fN
	o1 = fO
cB:
	o2 = 0
	fP = o2
	fQ = oK
	fR = o2
	cQ = oL
	fS = oM
	fT = oN
	fU = oO
	fV = oP
	fW = oQ
	fX = oR
	fY = oS
	fZ = oT
	f0 = oU
	f1 = oV
	f2 = oW
	f3 = oX
	f4 = oY
	f5 = oZ
	f6 = o0
	f7 = o1
ak:
	o3 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < o3 {
		goto al
	}
	o4 = o3 + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = o4
	if o4 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
al:
	f8 = fQ
	f9 = fR
	ga = fS
	gb = fT
	gc = fU
	gd = fV
	ge = fP
	gf = fW
	gg = f7
	gh = fX
	gi = fY
	gj = f6
	gk = f5
	gl = f4
	gm = fZ
	gn = f0
	gp = f3
	gq = f1
	gr = f2
cC:
	gs = 0
	if gd == gs {
		bx = f8
		cR = b
		by = f9
		cS = gs
		bz = ga
		cT = l
		cU = gb
		cV = gc
		bA = ge
		bB = gf
		bC = gg
		bD = gh
		cW = gi
		cX = gj
		cY = gk
		cZ = gl
		c0 = gm
		c1 = gn
		c2 = gp
		c3 = gq
		c4 = gr
		goto q
	}
	N = f8
	O = f9
	P = gs
	Q = ga
	R = gb
	S = gc
	T = gd
	U = ge
	V = gf
	W = gg
	X = gh
	Y = gi
	Z = gj
	aa = gk
	ab = gl
	ac = gm
	ad = gn
	ae = gp
	af = gq
	ag = gr
c:
	o5 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < o5 {
		bx = N
		cR = b
		by = O
		cS = P
		bz = Q
		cT = l
		cU = R
		cV = S
		bA = U
		bB = V
		bC = W
		bD = X
		cW = Y
		cX = Z
		cY = aa
		cZ = ab
		c0 = ac
		c1 = ad
		c2 = ae
		c3 = af
		c4 = ag
		goto q
	}
	o6 = o5 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = o6
	if o6 != 0 {
		bx = N
		cR = b
		by = O
		cS = P
		bz = Q
		cT = l
		cU = R
		cV = S
		bA = U
		bB = V
		bC = W
		bD = X
		cW = Y
		cX = Z
		cY = aa
		cZ = ab
		c0 = ac
		c1 = ad
		c2 = ae
		c3 = af
		c4 = ag
		goto q
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	bx = N
	cR = b
	by = O
	cS = P
	bz = Q
	cT = l
	cU = R
	cV = S
	bA = U
	bB = V
	bC = W
	bD = X
	cW = Y
	cX = Z
	cY = aa
	cZ = ab
	c0 = ac
	c1 = ad
	c2 = ae
	c3 = af
	c4 = ag
q:
	if bD == 0 {
		goto r
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < o7 {
		goto r
	}
	o8 = o7 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = o8
	if o8 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
r:
	if bx == 0 {
		goto s
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < o9 {
		goto s
	}
	pa = o9 + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = pa
	if pa != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
s:
	if bz == 0 {
		goto t
	}
	pb = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < pb {
		goto t
	}
	pc = pb + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = pc
	if pc != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
t:
	if bC == 0 {
		goto u
	}
	pd = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < pd {
		goto u
	}
	pe = pd + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = pe
	if pe != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
u:
	if bB == 0 {
		goto v
	}
	pf = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < pf {
		goto v
	}
	pg = pf + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = pg
	if pg != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
v:
	if by == 0 {
		goto w
	}
	ph = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ph {
		goto w
	}
	pi = ph + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = pi
	if pi != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
w:
	if bA == 0 {
		goto x
	}
	pj = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < pj {
		goto x
	}
	pk = pj + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = pk
	if pk != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
x:
	if cS == 0 {
		b2 = cR
		b3 = cT
		b4 = cU
		c5 = cV
		b5 = cW
		b6 = cX
		b7 = cY
		b8 = cZ
		b9 = c0
		ca = c1
		cb = c2
		cc = c3
		cd = c4
		goto i
	}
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
	d8 = c4
cD:
	pl = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < pl {
		b2 = dV
		b3 = dX
		b4 = dY
		c5 = dZ
		b5 = d0
		b6 = d1
		b7 = d2
		b8 = d3
		b9 = d4
		ca = d5
		cb = d6
		cc = d7
		cd = d8
		goto i
	}
	pm = pl + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = pm
	if pm != 0 {
		b2 = dV
		b3 = dX
		b4 = dY
		c5 = dZ
		b5 = d0
		b6 = d1
		b7 = d2
		b8 = d3
		b9 = d4
		ca = d5
		cb = d6
		cc = d7
		cd = d8
		goto i
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
	b2 = dV
	b3 = dX
	b4 = dY
	c5 = dZ
	b5 = d0
	b6 = d1
	b7 = d2
	b8 = d3
	b9 = d4
	ca = d5
	cb = d6
	cc = d7
	cd = d8
i:
	pn = m.G1
	Fn8167(m, pn+48974, c5, pn+1010)
	a = m.M
	gt = 0
	if b4 == gt {
		bE = gt
		bF = b2
		bG = b3
		bH = b5
		bI = b6
		bJ = b7
		bK = b8
		bL = b9
		bM = ca
		bN = cb
		bO = cc
		bP = cd
		goto y
	}
	c6 = gt
	c7 = b2
	c8 = b3
	c9 = b4
	da = b5
	db = b6
	dc = b7
	dd = b8
	de = b9
	df = ca
	dg = cb
	dh = cc
	di = cd
am:
	po = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < po {
		bE = c6
		bF = c7
		bG = c8
		bH = da
		bI = db
		bJ = dc
		bK = dd
		bL = de
		bM = df
		bN = dg
		bO = dh
		bP = di
		goto y
	}
	pp = po + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = pp
	if pp != 0 {
		bE = c6
		bF = c7
		bG = c8
		bH = da
		bI = db
		bJ = dc
		bK = dd
		bL = de
		bM = df
		bN = dg
		bO = dh
		bP = di
		goto y
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
	bE = c6
	bF = c7
	bG = c8
	bH = da
	bI = db
	bJ = dc
	bK = dd
	bL = de
	bM = df
	bN = dg
	bO = dh
	bP = di
y:
	if bP == 0 {
		goto z
	}
	pq = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < pq {
		goto z
	}
	pr = pq + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = pr
	if pr != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
z:
	if bO == 0 {
		goto A
	}
	ps = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < ps {
		goto A
	}
	pt = ps + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = pt
	if pt != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
A:
	if bN == 0 {
		goto B
	}
	pu = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < pu {
		goto B
	}
	pv = pu + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = pv
	if pv != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
B:
	if bM == 0 {
		goto C
	}
	pw = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < pw {
		goto C
	}
	px = pw + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = px
	if px != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
C:
	if bL == 0 {
		goto D
	}
	py = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < py {
		goto D
	}
	pz = py + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = pz
	if pz != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
D:
	if bK == 0 {
		goto E
	}
	pA = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < pA {
		goto E
	}
	pB = pA + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = pB
	if pB != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
E:
	if bJ == 0 {
		goto F
	}
	pC = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < pC {
		goto F
	}
	pD = pC + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = pD
	if pD != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
F:
	if bI == 0 {
		goto G
	}
	pE = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < pE {
		goto G
	}
	pF = pE + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = pF
	if pF != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
G:
	if bH == 0 {
		a0 = bE
		a1 = bF
		aA = bG
		goto d
	}
	pG = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < pG {
		a0 = bE
		a1 = bF
		aA = bG
		goto d
	}
	pH = pG + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = pH
	if pH != 0 {
		a0 = bE
		a1 = bF
		aA = bG
		goto d
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
	a0 = bE
	a1 = bF
	aA = bG
	goto d
cz:
	gH = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gH {
		goto an
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = gI
	if gI != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
an:
	pW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(pW)+72))
	if gG != 1 {
		goto cE
	}
	pX = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(pX)+uint32(_consts[381])))
	if dm == 0 {
		goto cF
	}
	pY = m.T0[dm].(func(*base.Module, int32, int32) int32)(m, l0, gJ)
	a = m.M
	at = pY
cG:
	if at != 0 {
		goto cH
	}
	dj = 538
	dk = l
	goto h
cE:
	p4 = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(p4)+uint32(_consts[382])))
	if dm == 0 {
		goto cI
	}
	p5 = m.T0[dm].(func(*base.Module, int32, int32) int32)(m, l0, gQ)
	a = m.M
	aB = p5
cJ:
	if aB != 0 {
		goto cK
	}
	dj = 539
	dk = l
	goto h
cF:
	pZ = m.Env.PyObject_GetAttr(m, l0, gJ)
	a = m.M
	at = pZ
	goto cG
cH:
	ea = *(*int32)(unsafe.Add(a, uint32(l)+8))
	gK = *(*int32)(unsafe.Add(a, uint32(at)+4))
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+52))
	gM = *(*int32)(unsafe.Add(a, uint32(gK)+56))
	if gM == 0 {
		goto ao
	}
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+4))
	if gN == 0 {
		goto ao
	}
	p0 = m.T0[gN].(func(*base.Module, int32, int32) int32)(m, at, ea)
	a = m.M
	bQ = p0
ap:
	if bQ != 0 {
		goto cL
	}
	fv = at
	fw = d9
	fx = 538
	goto ai
ao:
	if gL == 0 {
		goto cM
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(gL)+12))
	if p1 != 0 {
		p2 = Fn8498(m, at, ea)
		a = m.M
		bQ = p2
		goto ap
	}
cM:
	p3 = Fn8499(m, at, ea)
	a = m.M
	bQ = p3
	goto ap
cL:
	gO = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gO {
		a0 = bQ
		a1 = b
		aA = l
		goto d
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gP
	if gP != 0 {
		a0 = bQ
		a1 = b
		aA = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	a0 = bQ
	a1 = b
	aA = l
	goto d
cI:
	p6 = m.Env.PyObject_GetAttr(m, l0, gQ)
	a = m.M
	aB = p6
	goto cJ
cK:
	gR = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	p7 = m.G9
	p8 = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(p8)+uint32(_consts[381])))
	if gR == p7 {
		goto cN
	}
	p9 = m.G10
	if gR != p9 {
		goto cO
	}
cN:
	qa = Fn8438(m, aB, gS)
	a = m.M
	au = qa
cP:
	if au != 0 {
		goto cQ
	}
	q = 0
	N = q
	O = q
	P = q
	Q = q
	R = q
	S = 539
	T = aB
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
	ag = q
	goto c
cO:
	qb = m.Env.PyObject_GetItem(m, aB, gS)
	a = m.M
	au = qb
	goto cP
cQ:
	gT = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gT {
		goto aq
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = gU
	if gU != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aq:
	eb = *(*int32)(unsafe.Add(a, uint32(l)+8))
	gV = *(*int32)(unsafe.Add(a, uint32(au)+4))
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+52))
	gX = *(*int32)(unsafe.Add(a, uint32(gV)+56))
	if gX == 0 {
		goto ar
	}
	gY = *(*int32)(unsafe.Add(a, uint32(gX)+4))
	if gY == 0 {
		goto ar
	}
	qc = m.T0[gY].(func(*base.Module, int32, int32) int32)(m, au, eb)
	a = m.M
	e = qc
as:
	if e != 0 {
		goto cR
	}
	fv = au
	fw = 0
	fx = 539
	goto ai
ar:
	if gW == 0 {
		goto cS
	}
	qd = *(*int32)(unsafe.Add(a, uint32(gW)+12))
	if qd != 0 {
		qe = Fn8498(m, au, eb)
		a = m.M
		e = qe
		goto as
	}
cS:
	qf = Fn8499(m, au, eb)
	a = m.M
	e = qf
	goto as
cR:
	gZ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gZ {
		goto at
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = g0
	if g0 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
at:
	g1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < g1 {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = g1 + 1
cT:
	g2 = m.G1
	qg = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = qg
	qh = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	g3 = 0
	av = m.Env.PyObject_VectorcallMethod(m, qh, b, int32(-2147483646), g3)
	a = m.M
	g4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < g4 {
		goto au
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = g5
	if g5 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
au:
	if av != 0 {
		goto cU
	}
	fk = 541
av:
	aZ = 0
	fl = fk
	fm = g3
	fn = aZ
	fo = aZ
	fp = aZ
	fq = aZ
	fr = aZ
	fs = aZ
	ft = aZ
	fu = aZ
aw:
	os = m.G1
	Fn8167(m, os+48974, fl, os+1010)
	a = m.M
	c6 = 0
	c7 = b
	c8 = l
	c9 = e
	da = fm
	db = fn
	dc = fo
	dd = fp
	de = fq
	df = fr
	dg = fs
	dh = ft
	di = fu
	goto am
cU:
	qi = m.G26
	if av == qi {
		goto ax
	}
	qj = m.G14
	if av == qj {
		goto ax
	}
	qk = m.G5
	if av != qk {
		goto cV
	}
ax:
	ql = m.G26
	g8 = base.B2i32(av == ql)
cW:
	g9 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < g9 {
		goto ay
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ha
	if ha != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ay:
	ec = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[385])))
	hc = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[386])))
	hd = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[387])))
	if g8 == 0 {
		goto cX
	}
	he = m.G1
	qm = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[388])))
	hf = Fn8161(m, he+849568, 8, hd, l, hc, hb, qm)
	a = m.M
	if hf != 0 {
		g = hf
		goto az
	}
	fk = 543
	goto av
aA:
	fj = 0
	f8 = od
	f9 = fj
	ga = oe
	gb = e
	gc = of
	gd = og
	ge = fj
	gf = fj
	gg = oh
	gh = oi
	gi = oj
	gj = ok
	gk = ol
	gl = om
	gm = on
	gn = oo
	gp = op
	gq = oq
	gr = or
	goto cC
cV:
	g6 = 0
	g7 = m.Env.PyObject_IsTrue(m, av)
	a = m.M
	if g6 <= g7 {
		g8 = g7
		goto cW
	}
	J = 0
	od = J
	oe = J
	of = 541
	og = av
	oh = J
	oi = J
	oj = J
	ok = J
	ol = J
	om = J
	on = J
	oo = J
	op = J
	oq = J
	or = g6
	goto aA
az:
	hi = 0
	j = m.Env.PyList_New(m, hi)
	a = m.M
	if j != 0 {
		goto cY
	}
	a3 = 0
	fl = 561
	fm = hi
	fn = a3
	fo = a3
	fp = a3
	fq = a3
	fr = a3
	fs = a3
	ft = a3
	fu = g
	goto aw
cX:
	hg = m.G1
	qn = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[389])))
	hh = Fn8161(m, hg+849584, 8, hd, l, hc, hb, qn)
	a = m.M
	if hh != 0 {
		g = hh
		goto az
	}
	fk = 558
	goto av
cY:
	qo = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(qo)+uint32(_consts[390])))
	hj = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < hj {
		cf = ed
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(ed))) = hj + 1
	qp = m.G1
	qq = *(*int32)(unsafe.Add(a, uint32(qp)+uint32(_consts[390])))
	cf = qq
cZ:
	hk = *(*int32)(unsafe.Add(a, uint32(e)+4))
	qr = m.G9
	qs = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(qs)+uint32(_consts[391])))
	if hk == qr {
		goto c0
	}
	qt = m.G10
	if hk != qt {
		goto c1
	}
c0:
	qu = Fn8438(m, e, hl)
	a = m.M
	C = qu
c2:
	if C != 0 {
		goto c3
	}
	aC = 0
	n2 = aC
	n3 = cf
	n4 = aC
	n5 = aC
	n6 = aC
	n7 = aC
	n8 = aC
	n9 = aC
	oa = aC
	ob = aC
c4:
	oc = 0
	od = n2
	oe = oc
	of = 562
	og = n3
	oh = oc
	oi = n4
	oj = n5
	ok = n6
	ol = n7
	om = n8
	on = n9
	oo = oa
	op = ob
	oq = j
	or = g
	goto aA
c1:
	qv = m.Env.PyObject_GetItem(m, e, hl)
	a = m.M
	C = qv
	goto c2
c3:
	hm = *(*int32)(unsafe.Add(a, uint32(C)+4))
	qw = m.G11
	if hm == qw {
		goto c5
	}
	qx = m.G13
	if hm != qx {
		goto c6
	}
c5:
	hn = *(*int32)(unsafe.Add(a, uint32(C)))
	if hn <= 1073741823 {
		goto c7
	}
	k = C
	dr = 0
	cg = 0
H:
	hu = 4
	ds = b + hu
	a5 = 0
	a6 = cf
	a7 = a5
	a8 = a5
	a9 = dr
	ba = a5
	bb = a5
	bc = a5
	bd = a5
	be = a5
	c = a6
	f = a7
	D = a8
	aD = a9
	t = ba
	r = bb
	i = bc
	A = bd
	E = be
I:
	if cg != 0 {
		goto c8
	}
	qA = *(*int32)(unsafe.Add(a, uint32(k)+4))
	qB = m.G11
	hv = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if qA != qB {
		goto c9
	}
	if hv <= aD {
		goto j
	}
	qC = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ef = *(*int32)(unsafe.Add(a, uint32(qC+aD<<2)))
	hw = *(*int32)(unsafe.Add(a, uint32(ef)))
	if hw < 1073741824 {
		hy = hw
		eh = ef
		goto aB
	}
	ei = ef
aC:
	d = ei
	dy = aD + 1
da:
	if E == 0 {
		goto J
	}
	ip = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ip {
		goto J
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = iq
	if iq != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
J:
	ir = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ir {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ir + 1
db:
	if D == 0 {
		goto K
	}
	is = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < is {
		goto K
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = it
	if it != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
K:
	iu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	rg = m.G27
	rh = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[392])))
	if iu != rg {
		goto dc
	}
	em = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if em&1 == 0 {
		goto dd
	}
	iv = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < iv {
		o = bS
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = iv + 1
	o = bS
aD:
	iA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iA {
		goto aE
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = iB
	if iB != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aE:
	iC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	rr = m.G9
	rs = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(rs)+uint32(_consts[393])))
	if iC == rr {
		goto de
	}
	rt = m.G10
	if iC != rt {
		goto df
	}
de:
	ru = Fn8438(m, d, iD)
	a = m.M
	bU = ru
dg:
	en = 0
	if bU == en {
		goto aF
	}
	iE = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = iE
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bU
	rw = m.G9
	n = Fn8160(m, rw, ds, -2147483647, iE)
	a = m.M
	iF = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < iF {
		goto aG
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = iG
	if iG != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
aG:
	if n == 0 {
		goto aF
	}
	if A == 0 {
		goto L
	}
	iH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < iH {
		goto L
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = iI
	if iI != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
L:
	iJ = m.G1
	rx = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[385])))
	eo = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[394])))
	ry = *(*int32)(unsafe.Add(a, uint32(eo)+12))
	ck = m.Env.X_PyDict_GetItem_KnownHash(m, rx, eo, ry)
	a = m.M
	if ck == 0 {
		goto dh
	}
	iK = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < iK {
		aG = ck
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = iK + 1
	aG = ck
aH:
	rC = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(rC)+uint32(_consts[395])))
	rD = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	iO = *(*int32)(unsafe.Add(a, uint32(rD)+72))
	if iO == 0 {
		goto di
	}
	rE = m.T0[iO].(func(*base.Module, int32, int32) int32)(m, aG, iN)
	a = m.M
	aH = rE
dj:
	if aH == 0 {
		nL = aG
		goto aI
	}
	iP = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < iP {
		goto aJ
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = iQ
	if iQ != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aJ:
	rG = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(rG)+uint32(_consts[396])))
	rH = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	iS = *(*int32)(unsafe.Add(a, uint32(rH)+72))
	if iS == 0 {
		goto dk
	}
	rI = m.T0[iS].(func(*base.Module, int32, int32) int32)(m, aH, iR)
	a = m.M
	aI = rI
dl:
	if aI != 0 {
		goto dm
	}
	cl = 0
	nM = cl
	nN = cl
	nO = aH
	nP = 564
	nQ = cl
	nR = cl
	nS = cl
dn:
	N = 0
	O = nM
	P = nN
	Q = nO
	R = e
	S = nP
	T = o
	U = nQ
	V = nR
	W = nS
	X = k
	Y = f
	Z = i
	aa = r
	ab = t
	ac = n
	ad = d
	ae = c
	af = j
	ag = g
	goto c
aK:
	if 1073741823 < ee {
		k = do
		dr = dp
		cg = dq
		goto H
	}
	ht = ee + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ht
	if ht != 0 {
		k = do
		dr = dp
		cg = dq
		goto H
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	k = do
	dr = dp
	cg = dq
	goto H
c6:
	hq = 562
	hr = 0
	dn = m.Env.PyObject_GetIter(m, C)
	a = m.M
	if dn != 0 {
		goto do
	}
	a4 = 0
	dH = C
	dI = e
	dJ = hq
	dK = cf
	dL = a4
	dM = a4
	dN = a4
	dO = a4
	dP = j
	dQ = g
	dR = hr
	dS = a4
	dT = a4
	dU = a4
	goto p
c7:
	ho = hn + 1
	*(*int32)(unsafe.Add(a, uint32(C))) = ho
	hp = 0
	ee = ho
	do = C
	dp = hp
	dq = hp
	goto aK
do:
	qy = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	hs = *(*int32)(unsafe.Add(a, uint32(qy)+112))
	if hs == 0 {
		bR = 0
		dH = C
		dI = e
		dJ = hq
		dK = cf
		dL = dn
		dM = bR
		dN = bR
		dO = bR
		dP = j
		dQ = g
		dR = hr
		dS = bR
		dT = bR
		dU = bR
		goto p
	}
	qz = *(*int32)(unsafe.Add(a, uint32(C)))
	ee = qz
	do = dn
	dp = -1
	dq = hs
	goto aK
aL:
	N = nT
	O = nU
	P = nV
	Q = nW
	R = e
	S = nX
	T = nY
	U = nZ
	V = n0
	W = n1
	X = k
	Y = f
	Z = i
	aa = r
	ab = t
	ac = A
	ad = d
	ae = c
	af = j
	ag = g
	goto c
aF:
	b1 = 0
	nT = b1
	nU = en
	nV = b1
	nW = b1
	nX = 563
	nY = o
	nZ = b1
	n0 = b1
	n1 = b1
	goto aL
aM:
	cP = 0
	nM = en
	nN = cP
	nO = cP
	nP = 564
	nQ = cP
	nR = cP
	nS = cP
	goto dn
aI:
	dH = nL
	dI = e
	dJ = 564
	dK = o
	dL = k
	dM = f
	dN = n
	dO = d
	dP = j
	dQ = g
	dR = c
	dS = t
	dT = r
	dU = i
	goto p
a:
	N = aj
	O = ak
	P = al
	Q = am
	R = e
	S = an
	T = o
	U = ao
	V = ap
	W = aq
	X = k
	Y = ar
	Z = i
	aa = h
	ab = u
	ac = n
	ad = d
	ae = c
	af = j
	ag = g
	goto c
aN:
	aj = 0
	ak = nE
	al = nF
	am = nG
	an = nH
	ao = nI
	ap = nJ
	aq = nK
	ar = f
	goto a
M:
	dG = 0
	nE = fg
	nF = dG
	nG = dG
	nH = fh
	nI = fi
	nJ = dG
	nK = dG
	goto aN
f:
	fg = 0
	fh = b0
	fi = p
	goto M
aO:
	b0 = 567
	goto f
aP:
	ff = 0
	nE = nB
	nF = ff
	nG = x
	nH = nC
	nI = nD
	nJ = ff
	nK = ff
	goto aN
aQ:
	nB = 0
	nC = 567
	nD = p
	goto aP
aR:
	ou = 0
	ov = aO
	ow = x
	ox = e
	oy = 567
	oz = o
	oA = k
	oB = f
	oC = n
	oD = d
	oE = j
	oF = g
	oG = c
	oH = u
	oI = h
	oJ = i
	goto cA
N:
	N = 0
	O = e8
	P = e9
	Q = fa
	R = e
	S = fb
	T = o
	U = fc
	V = fd
	W = fe
	X = k
	Y = z
	Z = y
	aa = h
	ab = u
	ac = n
	ad = d
	ae = c
	af = j
	ag = g
	goto c
aS:
	e8 = nv
	e9 = nw
	fa = 0
	fb = nx
	fc = ny
	fd = nz
	fe = nA
	goto N
aT:
	nu = 0
	nv = nq
	nw = nr
	nx = ns
	ny = nt
	nz = nu
	nA = nu
	goto aS
aU:
	np = 0
	nq = np
	nr = np
	ns = 576
	nt = p
	goto aT
dp:
	e7 = 0
	e8 = e7
	e9 = e7
	fa = aR
	fb = cN
	fc = p
	fd = e7
	fe = B
	goto N
j:
	hB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hB {
		goto aV
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hC
	if hC != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aV:
	hD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hD {
		goto aW
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hE
	if hE != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aW:
	hF = m.G1
	qG = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[385])))
	ej = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[394])))
	qH = *(*int32)(unsafe.Add(a, uint32(ej)+12))
	ch = m.Env.X_PyDict_GetItem_KnownHash(m, qG, ej, qH)
	a = m.M
	if ch == 0 {
		goto dq
	}
	hG = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < hG {
		aE = ch
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = hG + 1
	aE = ch
aX:
	qL = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(qL)+uint32(_consts[397])))
	qM = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	hK = *(*int32)(unsafe.Add(a, uint32(qM)+72))
	if hK == 0 {
		goto dr
	}
	qN = m.T0[hK].(func(*base.Module, int32, int32) int32)(m, aE, hJ)
	a = m.M
	aF = qN
ds:
	if aF != 0 {
		goto dt
	}
	dV = b
	dW = aE
	dX = l
	dY = e
	dZ = 578
	d0 = f
	d1 = i
	d2 = r
	d3 = t
	d4 = A
	d5 = E
	d6 = D
	d7 = j
	d8 = g
	goto cD
c8:
	hz = m.T0[cg].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if hz != 0 {
		d = hz
		dy = aD
		goto da
	}
	hA = m.Env.PyErr_Occurred(m)
	a = m.M
	if hA == 0 {
		goto j
	}
	qD = m.G15
	qE = *(*int32)(unsafe.Add(a, uint32(qD)))
	qF = Fn8202(m, hA, qE)
	a = m.M
	if qF != 0 {
		goto du
	}
	n2 = 0
	n3 = c
	n4 = k
	n5 = f
	n6 = i
	n7 = r
	n8 = t
	n9 = A
	oa = E
	ob = D
	goto c4
aB:
	*(*int32)(unsafe.Add(a, uint32(eh))) = hy + 1
	ei = eh
	goto aC
c9:
	if hv <= aD {
		goto j
	}
	eg = *(*int32)(unsafe.Add(a, uint32(k+16+aD<<2)))
	hx = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < hx {
		ei = eg
		goto aC
	}
	hy = hx
	eh = eg
	goto aB
du:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
O:
	b2 = b
	b3 = l
	b4 = e
	c5 = 578
	b5 = f
	b6 = i
	b7 = r
	b8 = t
	b9 = A
	ca = E
	cb = D
	cc = j
	cd = g
	goto i
dq:
	hH = m.Env.PyErr_Occurred(m)
	a = m.M
	if hH == 0 {
		goto dv
	}
	qI = m.G20
	qJ = *(*int32)(unsafe.Add(a, uint32(qI)))
	qK = m.Env.PyErr_GivenExceptionMatches(m, hH, qJ)
	a = m.M
	if qK == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dv:
	hI = Fn8170(m, ej)
	a = m.M
	if hI == 0 {
		goto O
	}
	aE = hI
	goto aX
dr:
	qO = m.Env.PyObject_GetAttr(m, aE, hJ)
	a = m.M
	aF = qO
	goto ds
dt:
	hL = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < hL {
		goto aY
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = hM
	if hM != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aY:
	qP = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	qQ = m.G32
	if qP == qQ {
		goto dw
	}
	aV = 0
	bf = aF
	dt = -2147483647
	du = ds
P:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = aV
	hR = 0
	bg = Fn8160(m, bf, du, dt, hR)
	a = m.M
	if aV == hR {
		goto Q
	}
	hS = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < hS {
		goto Q
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = hT
	if hT != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
Q:
	hU = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < hU {
		goto aZ
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = hV
	if hV != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aZ:
	if bg == 0 {
		goto O
	}
	qR = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(qR)+uint32(_consts[398])))
	qS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hX = *(*int32)(unsafe.Add(a, uint32(qS)+76))
	if hX == 0 {
		goto dx
	}
	qT = m.T0[hX].(func(*base.Module, int32, int32, int32) int32)(m, g, hW, bg)
	a = m.M
	hY = qT
dy:
	hZ = 0
	if hZ <= hY {
		goto dz
	}
	dv = hZ
	dw = 578
	dx = bg
R:
	bj = 0
	N = bj
	O = dv
	P = bj
	Q = bj
	R = e
	S = dw
	T = dx
	U = bj
	V = bj
	W = bj
	X = bj
	Y = f
	Z = i
	aa = r
	ab = t
	ac = A
	ad = E
	ae = D
	af = j
	ag = g
	goto c
dw:
	ci = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	hN = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < hN {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = hN + 1
dA:
	hO = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < hO {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = hO + 1
dB:
	ek = 2
	hP = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < hP {
		aV = cj
		bf = ci
		dt = ek
		du = b
		goto P
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = hQ
	if hQ != 0 {
		aV = cj
		bf = ci
		dt = ek
		du = b
		goto P
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	aV = cj
	bf = ci
	dt = ek
	du = b
	goto P
dx:
	qU = m.Env.PyObject_SetAttr(m, g, hW, bg)
	a = m.M
	hY = qU
	goto dy
dz:
	h0 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < h0 {
		goto a0
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = h1
	if h1 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
a0:
	h2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	qV = m.G9
	qW = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(qW)+uint32(_consts[399])))
	if h2 == qV {
		goto dC
	}
	qX = m.G10
	if h2 != qX {
		goto dD
	}
dC:
	qY = Fn8438(m, e, h3)
	a = m.M
	aW = qY
dE:
	if aW != 0 {
		goto dF
	}
	el = 579
a1:
	fl = el
	fm = f
	fn = i
	fo = r
	fp = t
	fq = A
	fr = E
	fs = D
	ft = j
	fu = g
	goto aw
dD:
	qZ = m.Env.PyObject_GetItem(m, e, h3)
	a = m.M
	aW = qZ
	goto dE
dF:
	q0 = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(q0)+uint32(_consts[400])))
	q1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h5 = *(*int32)(unsafe.Add(a, uint32(q1)+76))
	if h5 == 0 {
		goto dG
	}
	q2 = m.T0[h5].(func(*base.Module, int32, int32, int32) int32)(m, g, h4, aW)
	a = m.M
	h6 = q2
dH:
	h7 = 0
	if h7 <= h6 {
		goto dI
	}
	dv = h7
	dw = 579
	dx = aW
	goto R
dG:
	q3 = m.Env.PyObject_SetAttr(m, g, h4, aW)
	a = m.M
	h6 = q3
	goto dH
dI:
	h8 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < h8 {
		goto a2
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = h9
	if h9 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
a2:
	ia = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ia {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ia + 1
dJ:
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	ib = m.G1
	q4 = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[401])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q4
	q5 = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[384])))
	bh = m.Env.PyObject_VectorcallMethod(m, q5, b, int32(-2147483646), int32(0))
	a = m.M
	Fn8127(m, e)
	a = m.M
	if bh == 0 {
		el = 580
		goto a1
	}
	q6 = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[402])))
	q7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	id = *(*int32)(unsafe.Add(a, uint32(q7)+76))
	if id == 0 {
		goto dK
	}
	q8 = m.T0[id].(func(*base.Module, int32, int32, int32) int32)(m, g, ic, bh)
	a = m.M
	ie = q8
dL:
	ig = 0
	if ig <= ie {
		goto dM
	}
	dv = ig
	dw = 580
	dx = bh
	goto R
dK:
	q9 = m.Env.PyObject_SetAttr(m, g, ic, bh)
	a = m.M
	ie = q9
	goto dL
dM:
	ih = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ih {
		goto a3
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = ii
	if ii != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
a3:
	ra = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(ra)+uint32(_consts[381])))
	rb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ik = *(*int32)(unsafe.Add(a, uint32(rb)+72))
	if ik == 0 {
		goto dN
	}
	rc = m.T0[ik].(func(*base.Module, int32, int32) int32)(m, l0, ij)
	a = m.M
	bi = rc
dO:
	if bi != 0 {
		goto dP
	}
	el = 581
	goto a1
dN:
	rd = m.Env.PyObject_GetAttr(m, l0, ij)
	a = m.M
	bi = rd
	goto dO
dP:
	il = 0
	re = *(*int32)(unsafe.Add(a, uint32(l)+8))
	rf = m.Env.PyObject_SetItem(m, bi, re, g)
	a = m.M
	if !(il <= rf) {
		dv = il
		dw = 581
		dx = bi
		goto R
	}
	im = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < im {
		goto a4
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = in
	if in != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
a4:
	io = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < io {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = io + 1
dQ:
	c6 = g
	c7 = b
	c8 = l
	c9 = e
	da = f
	db = i
	dc = r
	dd = t
	de = A
	df = E
	dg = D
	dh = j
	di = g
	goto am
g:
	if bT != 0 {
		o = bT
		goto aD
	}
	bk = 0
	nT = bk
	nU = bk
	nV = bk
	nW = bk
	nX = 562
	nY = c
	nZ = bk
	n0 = bk
	n1 = bk
	goto aL
dR:
	iy = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if iw != 0 {
		goto dS
	}
	iz = iy
dT:
	rq = m.Env.PyLong_FromLong(m, iz+1)
	a = m.M
	bT = rq
	goto g
dc:
	rn = m.G25
	if iu != rn {
		goto dU
	}
	ve = *(*float64)(unsafe.Add(a, uint32(c)+8))
	ro = m.Env.PyFloat_FromDouble(m, base.F64_add(ve, float64(1)))
	a = m.M
	bT = ro
	goto g
dd:
	iw = em & 2
	ix = int32(uint32(em) >> 3)
	if ix == 1 {
		goto dR
	}
	if ix != 2 {
		goto dV
	}
	vc = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	vd = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	pL = vc<<30 | vd
	if iw != 0 {
		goto dW
	}
	pM = pL
dX:
	ri = m.Env.PyLong_FromLongLong(m, pM+1)
	a = m.M
	bT = ri
	goto g
dV:
	rj = m.G27
	rk = *(*int32)(unsafe.Add(a, uint32(rj)+48))
	rl = *(*int32)(unsafe.Add(a, uint32(rk)))
	rm = m.T0[rl].(func(*base.Module, int32, int32) int32)(m, c, bS)
	a = m.M
	bT = rm
	goto g
dW:
	pM = 0 - pL
	goto dX
dU:
	rp = m.Env.PyNumber_Add(m, c, bS)
	a = m.M
	bT = rp
	goto g
dS:
	iz = 0 - iy
	goto dT
df:
	rv = m.Env.PyObject_GetItem(m, d, iD)
	a = m.M
	bU = rv
	goto dg
dh:
	iL = m.Env.PyErr_Occurred(m)
	a = m.M
	if iL == 0 {
		goto dY
	}
	rz = m.G20
	rA = *(*int32)(unsafe.Add(a, uint32(rz)))
	rB = m.Env.PyErr_GivenExceptionMatches(m, iL, rA)
	a = m.M
	if rB == 0 {
		goto aM
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dY:
	iM = Fn8170(m, eo)
	a = m.M
	if iM == 0 {
		goto aM
	}
	aG = iM
	goto aH
di:
	rF = m.Env.PyObject_GetAttr(m, aG, iN)
	a = m.M
	aH = rF
	goto dj
dk:
	rJ = m.Env.PyObject_GetAttr(m, aH, iR)
	a = m.M
	aI = rJ
	goto dl
dm:
	iT = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < iT {
		goto a5
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = iU
	if iU != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
a5:
	rK = m.G1
	rL = *(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[403])))
	rM = m.Env.PyDict_Pop(m, n, rL, b)
	a = m.M
	if rM != 0 {
		goto dZ
	}
	iV = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < iV {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = iV + 1
d0:
	u = aI
d1:
	iX = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < iX {
		goto a6
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = iY
	if iY != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
a6:
	if t == 0 {
		goto S
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < iZ {
		goto S
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = i0
	if i0 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
S:
	i1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	rN = m.G9
	rO = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(rO)+uint32(_consts[404])))
	if i1 == rN {
		goto d2
	}
	rP = m.G10
	if i1 != rP {
		goto d3
	}
d2:
	rQ = Fn8438(m, d, i2)
	a = m.M
	h = rQ
d4:
	p = 0
	if h != 0 {
		goto d5
	}
	bV = 0
	N = bV
	O = bV
	P = bV
	Q = bV
	R = e
	S = 565
	T = o
	U = p
	V = bV
	W = bV
	X = k
	Y = f
	Z = i
	aa = r
	ab = u
	ac = n
	ad = d
	ae = c
	af = j
	ag = g
	goto c
dZ:
	iW = *(*int32)(unsafe.Add(a, uint32(b)))
	if iW == 0 {
		nL = aI
		goto aI
	}
	u = iW
	goto d1
d3:
	rR = m.Env.PyObject_GetItem(m, d, i2)
	a = m.M
	h = rR
	goto d4
d5:
	if r == 0 {
		goto T
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < i3 {
		goto T
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = i4
	if i4 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
T:
	rS = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[405])))
	rT = m.G5
	if cm != rT {
		goto d6
	}
	rU = m.G5
	if h != rU {
		goto k
	}
U:
	lu = m.G1
	t1 = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[385])))
	eQ = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[406])))
	t2 = *(*int32)(unsafe.Add(a, uint32(eQ)+12))
	cG = m.Env.X_PyDict_GetItem_KnownHash(m, t1, eQ, t2)
	a = m.M
	if cG == 0 {
		goto d7
	}
	lv = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < lv {
		x = cG
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = lv + 1
	x = cG
a7:
	ly = m.G1
	t6 = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[385])))
	eR = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[407])))
	t7 = *(*int32)(unsafe.Add(a, uint32(eR)+12))
	cH = m.Env.X_PyDict_GetItem_KnownHash(m, t6, eR, t7)
	a = m.M
	if cH == 0 {
		goto d8
	}
	lz = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < lz {
		aO = cH
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = lz + 1
	aO = cH
a8:
	lC = m.G1
	ub = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[385])))
	eS = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[408])))
	uc = *(*int32)(unsafe.Add(a, uint32(eS)+12))
	cI = m.Env.X_PyDict_GetItem_KnownHash(m, ub, eS, uc)
	a = m.M
	if cI == 0 {
		goto d9
	}
	lD = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < lD {
		aP = cI
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = lD + 1
	aP = cI
a9:
	ug = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(ug)+uint32(_consts[409])))
	uh = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	lH = *(*int32)(unsafe.Add(a, uint32(uh)+72))
	if lH == 0 {
		goto ea
	}
	ui = m.T0[lH].(func(*base.Module, int32, int32) int32)(m, aP, lG)
	a = m.M
	ai = ui
eb:
	cJ = 567
	if ai != 0 {
		goto ec
	}
	lI = 0
	oK = lI
	oL = aO
	oM = x
	oN = e
	oO = cJ
	oP = o
	oQ = aP
	oR = k
	oS = f
	oT = n
	oU = d
	oV = j
	oW = g
	oX = c
	oY = u
	oZ = h
	o0 = i
	o1 = lI
	goto cB
ed:
	mE = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < mE {
		goto ba
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = mF
	if mF != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
ba:
	mG = m.G1
	uU = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[385])))
	e4 = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[394])))
	uV = *(*int32)(unsafe.Add(a, uint32(e4)+12))
	cO = m.Env.X_PyDict_GetItem_KnownHash(m, uU, e4, uV)
	a = m.M
	if cO == 0 {
		goto ee
	}
	mH = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < mH {
		aS = cO
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = mH + 1
	aS = cO
bb:
	uZ = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[395])))
	u0 = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	mL = *(*int32)(unsafe.Add(a, uint32(u0)+72))
	if mL == 0 {
		goto ef
	}
	u1 = m.T0[mL].(func(*base.Module, int32, int32) int32)(m, aS, mK)
	a = m.M
	aT = u1
eg:
	if aT != 0 {
		goto eh
	}
	ne = aS
	nf = 0
	ng = aR
	nh = p
	ni = B
ei:
	nj = 0
	N = ne
	O = nf
	P = nj
	Q = ng
	R = e
	S = cN
	T = o
	U = nh
	V = nj
	W = ni
	X = k
	Y = z
	Z = y
	aa = h
	ab = u
	ac = n
	ad = d
	ae = c
	af = j
	ag = g
	goto c
bc:
	N = mz
	O = mA
	P = mB
	Q = 0
	R = e
	S = cN
	T = o
	U = p
	V = mC
	W = mD
	X = k
	Y = z
	Z = y
	aa = h
	ab = u
	ac = n
	ad = d
	ae = c
	af = j
	ag = g
	goto c
V:
	uS = m.G1
	uT = *(*int32)(unsafe.Add(a, uint32(uS)+uint32(_consts[410])))
	aR = m.Env.PyUnicode_Concat(m, uT, bt)
	a = m.M
	if aR != 0 {
		goto ed
	}
	e3 = 0
	mz = bt
	mA = e3
	mB = e3
	mC = e3
	mD = B
	goto bc
bd:
	fP = 0
	fQ = mr
	fR = ms
	cQ = mt
	fS = mu
	fT = e
	fU = mv
	fV = o
	fW = mw
	fX = k
	fY = mx
	fZ = n
	f0 = d
	f1 = j
	f2 = g
	f3 = c
	f4 = u
	f5 = h
	f6 = i
	f7 = my
	goto ak
b:
	mi = m.G1
	ux = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[385])))
	e0 = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[394])))
	uy = *(*int32)(unsafe.Add(a, uint32(e0)+12))
	cM = m.Env.X_PyDict_GetItem_KnownHash(m, ux, e0, uy)
	a = m.M
	if cM == 0 {
		goto ej
	}
	mj = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < mj {
		aQ = cM
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = mj + 1
	aQ = cM
be:
	uC = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(uC)+uint32(_consts[395])))
	uD = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	mn = *(*int32)(unsafe.Add(a, uint32(uD)+72))
	if mn == 0 {
		goto ek
	}
	uE = m.T0[mn].(func(*base.Module, int32, int32) int32)(m, aQ, mm)
	a = m.M
	B = uE
el:
	cN = 576
	if B != 0 {
		goto em
	}
	dC = 0
	mz = aQ
	mA = dC
	mB = dC
	mC = dC
	mD = dC
	goto bc
W:
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	z = eY
	y = eZ
	goto b
X:
	fg = eO
	fh = eP
	fi = 0
	goto M
bf:
	if i9 != 0 {
		goto U
	}
	r4 = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(r4)+uint32(_consts[411])))
	r5 = m.G5
	if cn != r5 {
		goto en
	}
	r6 = m.G5
	if h != r6 {
		goto l
	}
Y:
	sg = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[412])))
	sh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jg = *(*int32)(unsafe.Add(a, uint32(sh)+72))
	if jg == 0 {
		goto eo
	}
	si = m.T0[jg].(func(*base.Module, int32, int32) int32)(m, l0, jf)
	a = m.M
	ah = si
ep:
	et = 569
	if ah == 0 {
		b0 = et
		goto f
	}
	jh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	sk = m.G9
	sl = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(sl)+uint32(_consts[413])))
	if jh == sk {
		goto eq
	}
	sm = m.G10
	if jh != sm {
		goto er
	}
eq:
	sn = Fn8438(m, d, ji)
	a = m.M
	aL = sn
es:
	if aL == 0 {
		j7 = ah
		j8 = et
		goto bg
	}
	jj = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	jk = *(*int32)(unsafe.Add(a, uint32(jj)+52))
	jl = *(*int32)(unsafe.Add(a, uint32(jj)+56))
	if jl == 0 {
		goto bh
	}
	jm = *(*int32)(unsafe.Add(a, uint32(jl)+4))
	if jm == 0 {
		goto bh
	}
	sp = m.T0[jm].(func(*base.Module, int32, int32) int32)(m, ah, aL)
	a = m.M
	F = sp
bi:
	if F == 0 {
		eK = ah
		eL = aL
		eM = et
		eN = p
		goto Z
	}
	jn = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < jn {
		goto bj
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = jo
	if jo != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bj:
	jp = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < jp {
		goto bk
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = jq
	if jq != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bk:
	if f == 0 {
		goto aa
	}
	jr = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < jr {
		goto aa
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = js
	if js != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aa:
	jt = m.G1
	st = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[385])))
	eu = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[406])))
	su = *(*int32)(unsafe.Add(a, uint32(eu)+12))
	co = m.Env.X_PyDict_GetItem_KnownHash(m, st, eu, su)
	a = m.M
	if co == 0 {
		goto et
	}
	ju = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < ju {
		v = co
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = ju + 1
	v = co
bl:
	jx = m.G1
	sy = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[385])))
	ev = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[407])))
	sz = *(*int32)(unsafe.Add(a, uint32(ev)+12))
	cp = m.Env.X_PyDict_GetItem_KnownHash(m, sy, ev, sz)
	a = m.M
	if cp == 0 {
		goto eu
	}
	jy = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < jy {
		K = cp
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = jy + 1
	K = cp
bm:
	jB = m.G1
	sD = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[385])))
	ew = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[408])))
	sE = *(*int32)(unsafe.Add(a, uint32(ew)+12))
	cq = m.Env.X_PyDict_GetItem_KnownHash(m, sD, ew, sE)
	a = m.M
	if cq == 0 {
		goto ev
	}
	jC = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < jC {
		aM = cq
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = jC + 1
	aM = cq
bn:
	sI = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[414])))
	sJ = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	jG = *(*int32)(unsafe.Add(a, uint32(sJ)+72))
	if jG == 0 {
		goto ew
	}
	sK = m.T0[jG].(func(*base.Module, int32, int32) int32)(m, aM, jF)
	a = m.M
	G = sK
ex:
	bl = 570
	if G != 0 {
		goto ey
	}
	lq = K
	lr = 0
	ls = bl
	lt = aM
ez:
	cz = lq
	cA = lr
	cB = v
	cC = ls
	cD = p
	cE = lt
	cF = 0
m:
	aj = 0
	ak = cz
	al = cA
	am = cB
	an = cC
	ao = cD
	ap = cE
	aq = cF
	ar = F
	goto a
k:
	i5 = 566
	aJ = m.Env.PyObject_RichCompare(m, h, cm, int32(2))
	a = m.M
	if aJ == 0 {
		b0 = i5
		goto f
	}
	rZ = m.G26
	if aJ == rZ {
		goto bo
	}
	r0 = m.G14
	if aJ == r0 {
		goto bo
	}
	r1 = m.G5
	if aJ != r1 {
		goto eA
	}
bo:
	r2 = m.G26
	eq = base.B2i32(aJ == r2)
eB:
	i6 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < i6 {
		goto bp
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = i7
	if i7 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bp:
	i8 = 0
	if eq < i8 {
		eO = i8
		eP = i5
		goto X
	}
	i9 = eq
	goto bf
d6:
	ep = *(*int32)(unsafe.Add(a, uint32(h)+4))
	rV = m.G25
	if ep == rV {
		goto k
	}
	rW = m.G27
	if ep != rW {
		goto eC
	}
	if h == cm {
		goto U
	}
	goto k
eC:
	rX = m.G33
	if ep != rX {
		goto k
	}
	if h == cm {
		goto U
	}
	rY = m.Env.PyUnicode_Equal(m, h, cm)
	a = m.M
	i9 = base.B2i32(rY != 0)
	goto bf
eA:
	r3 = m.Env.PyObject_IsTrue(m, aJ)
	a = m.M
	eq = r3
	goto eB
Z:
	dB = 0
	aj = eK
	ak = eL
	al = dB
	am = dB
	an = eM
	ao = eN
	ap = dB
	aq = dB
	ar = f
	goto a
bq:
	cy = 0
	cz = cy
	cA = cy
	cB = cy
	cC = 570
	cD = p
	cE = cy
	cF = cy
	goto m
ab:
	lp = 0
	lq = eI
	lr = lp
	ls = eJ
	lt = lp
	goto ez
br:
	eI = 0
	eJ = 570
	goto ab
bs:
	eI = K
	eJ = 570
	goto ab
bt:
	lo = 0
	cz = lm
	cA = lo
	cB = v
	cC = bl
	cD = p
	cE = lo
	cF = ln
	goto m
bu:
	bp = *(*int32)(unsafe.Add(a, uint32(w)))
	if kQ != 0 {
		goto eD
	}
	if 1073741823 < bp {
		goto bv
	}
	kR = bp + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = kR
	if kR != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bv:
	kS = 0
	aY = m.Env.PyList_New(m, kS)
	a = m.M
	if aY != 0 {
		goto eE
	}
	kT = 0
	cz = K
	cA = kS
	cB = v
	cC = bl
	cD = kT
	cE = kT
	cF = G
	goto m
bw:
	b0 = 574
	goto f
eF:
	j9 = m.G1
	tk = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[385])))
	eA = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[415])))
	tl = *(*int32)(unsafe.Add(a, uint32(eA)+12))
	ct = m.Env.X_PyDict_GetItem_KnownHash(m, tk, eA, tl)
	a = m.M
	if ct == 0 {
		goto eG
	}
	ka = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < ka {
		aw = ct
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = ka + 1
	aw = ct
bx:
	kd = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	ke = *(*int32)(unsafe.Add(a, uint32(kd)+52))
	kf = *(*int32)(unsafe.Add(a, uint32(kd)+56))
	if kf == 0 {
		goto by
	}
	kg = *(*int32)(unsafe.Add(a, uint32(kf)+4))
	if kg == 0 {
		goto by
	}
	tp = m.T0[kg].(func(*base.Module, int32, int32) int32)(m, aw, h)
	a = m.M
	H = tp
bz:
	if H == 0 {
		kL = aw
		goto bA
	}
	kh = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < kh {
		goto bB
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ki
	if ki != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bB:
	L = m.Env.PyDict_New(m)
	a = m.M
	if L != 0 {
		goto eH
	}
	eB = 0
	aj = s
	ak = eB
	al = eB
	am = H
	an = aX
	ao = p
	ap = eB
	aq = bm
	ar = f
	goto a
bg:
	eK = j7
	eL = 0
	eM = j8
	eN = p
	goto Z
eI:
	sS = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(sS)+uint32(_consts[416])))
	sT = m.G5
	if cr != sT {
		goto eJ
	}
	sU = m.G5
	if h != sU {
		goto n
	}
ac:
	jV = 0
	s4 = m.G1
	s5 = *(*int32)(unsafe.Add(a, uint32(s4)+uint32(_consts[417])))
	s6 = m.G14
	s7 = m.Env.PyDict_SetItem(m, n, s5, s6)
	a = m.M
	if jV <= s7 {
		goto bC
	}
	fg = jV
	fh = 573
	fi = 0
	goto M
bD:
	if je == 0 {
		goto eI
	}
	goto Y
l:
	ja = 568
	aK = m.Env.PyObject_RichCompare(m, h, cn, int32(2))
	a = m.M
	if aK == 0 {
		b0 = ja
		goto f
	}
	sb = m.G26
	if aK == sb {
		goto bE
	}
	sc = m.G14
	if aK == sc {
		goto bE
	}
	sd = m.G5
	if aK != sd {
		goto eK
	}
bE:
	se = m.G26
	es = base.B2i32(aK == se)
eL:
	jb = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < jb {
		goto bF
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = jc
	if jc != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bF:
	jd = 0
	if es < jd {
		eO = jd
		eP = ja
		goto X
	}
	je = es
	goto bD
en:
	er = *(*int32)(unsafe.Add(a, uint32(h)+4))
	r7 = m.G25
	if er == r7 {
		goto l
	}
	r8 = m.G27
	if er != r8 {
		goto eM
	}
	if h == cn {
		goto Y
	}
	goto l
eM:
	r9 = m.G33
	if er != r9 {
		goto l
	}
	if h == cn {
		goto Y
	}
	sa = m.Env.PyUnicode_Equal(m, h, cn)
	a = m.M
	je = base.B2i32(sa != 0)
	goto bD
eK:
	sf = m.Env.PyObject_IsTrue(m, aK)
	a = m.M
	es = sf
	goto eL
eo:
	sj = m.Env.PyObject_GetAttr(m, l0, jf)
	a = m.M
	ah = sj
	goto ep
er:
	so = m.Env.PyObject_GetItem(m, d, ji)
	a = m.M
	aL = so
	goto es
bh:
	if jk == 0 {
		goto eN
	}
	sq = *(*int32)(unsafe.Add(a, uint32(jk)+12))
	if sq != 0 {
		sr = Fn8498(m, ah, aL)
		a = m.M
		F = sr
		goto bi
	}
eN:
	ss = Fn8499(m, ah, aL)
	a = m.M
	F = ss
	goto bi
et:
	jv = m.Env.PyErr_Occurred(m)
	a = m.M
	if jv == 0 {
		goto eO
	}
	sv = m.G20
	sw = *(*int32)(unsafe.Add(a, uint32(sv)))
	sx = m.Env.PyErr_GivenExceptionMatches(m, jv, sw)
	a = m.M
	if sx == 0 {
		goto bq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eO:
	jw = Fn8170(m, eu)
	a = m.M
	if jw == 0 {
		goto bq
	}
	v = jw
	goto bl
eu:
	jz = m.Env.PyErr_Occurred(m)
	a = m.M
	if jz == 0 {
		goto eP
	}
	sA = m.G20
	sB = *(*int32)(unsafe.Add(a, uint32(sA)))
	sC = m.Env.PyErr_GivenExceptionMatches(m, jz, sB)
	a = m.M
	if sC == 0 {
		goto br
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eP:
	jA = Fn8170(m, ev)
	a = m.M
	if jA == 0 {
		goto br
	}
	K = jA
	goto bm
ev:
	jD = m.Env.PyErr_Occurred(m)
	a = m.M
	if jD == 0 {
		goto eQ
	}
	sF = m.G20
	sG = *(*int32)(unsafe.Add(a, uint32(sF)))
	sH = m.Env.PyErr_GivenExceptionMatches(m, jD, sG)
	a = m.M
	if sH == 0 {
		goto bs
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eQ:
	jE = Fn8170(m, ew)
	a = m.M
	if jE == 0 {
		goto bs
	}
	aM = jE
	goto bn
ew:
	sL = m.Env.PyObject_GetAttr(m, aM, jF)
	a = m.M
	G = sL
	goto ex
ey:
	jH = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < jH {
		goto bG
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = jI
	if jI != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bG:
	jJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jJ {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = jJ + 1
eR:
	jK = m.G1
	sM = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = sM
	sN = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	w = m.Env.PyObject_VectorcallMethod(m, sN, b, int32(-2147483646), int32(0))
	a = m.M
	jL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jL {
		goto bH
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = jM
	if jM != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bH:
	if w == 0 {
		lm = K
		ln = G
		goto bt
	}
	sO = m.G26
	if w == sO {
		goto bI
	}
	sP = m.G14
	if w == sP {
		goto bI
	}
	sQ = m.G5
	if w != sQ {
		goto eS
	}
bI:
	sR = m.G26
	kQ = base.B2i32(w == sR)
	goto bu
eS:
	jN = 0
	jO = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if jN <= jO {
		kQ = jO
		goto bu
	}
	jP = 0
	aj = jN
	ak = K
	al = w
	am = v
	an = bl
	ao = jP
	ap = jP
	aq = G
	ar = F
	goto a
bC:
	jW = m.G1
	s8 = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[385])))
	ez = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[406])))
	s9 = *(*int32)(unsafe.Add(a, uint32(ez)+12))
	cs = m.Env.X_PyDict_GetItem_KnownHash(m, s8, ez, s9)
	a = m.M
	if cs == 0 {
		goto eT
	}
	jX = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < jX {
		s = cs
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = jX + 1
	s = cs
bJ:
	j0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < j0 {
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = j0 + 1
eU:
	j1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	td = m.G9
	te = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(te)+uint32(_consts[419])))
	if j1 == td {
		goto eV
	}
	tf = m.G10
	if j1 != tf {
		goto eW
	}
eV:
	tg = Fn8438(m, d, j2)
	a = m.M
	bW = tg
eX:
	aX = 574
	if bW != 0 {
		goto eY
	}
	dz = 0
	aj = s
	ak = dz
	al = dz
	am = l0
	an = aX
	ao = p
	ap = dz
	aq = dz
	ar = f
	goto a
bK:
	if jU == 0 {
		goto bC
	}
	goto ac
n:
	jQ = 572
	aN = m.Env.PyObject_RichCompare(m, h, cr, int32(2))
	a = m.M
	if aN == 0 {
		b0 = jQ
		goto f
	}
	sZ = m.G26
	if aN == sZ {
		goto bL
	}
	s0 = m.G14
	if aN == s0 {
		goto bL
	}
	s1 = m.G5
	if aN != s1 {
		goto eZ
	}
bL:
	s2 = m.G26
	ey = base.B2i32(aN == s2)
e0:
	jR = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < jR {
		goto bM
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = jS
	if jS != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bM:
	jT = 0
	if ey < jT {
		eO = jT
		eP = jQ
		goto X
	}
	jU = ey
	goto bK
eJ:
	ex = *(*int32)(unsafe.Add(a, uint32(h)+4))
	sV = m.G25
	if ex == sV {
		goto n
	}
	sW = m.G27
	if ex != sW {
		goto e1
	}
	if h == cr {
		goto ac
	}
	goto n
e1:
	sX = m.G33
	if ex != sX {
		goto n
	}
	if h == cr {
		goto ac
	}
	sY = m.Env.PyUnicode_Equal(m, h, cr)
	a = m.M
	jU = base.B2i32(sY != 0)
	goto bK
eZ:
	s3 = m.Env.PyObject_IsTrue(m, aN)
	a = m.M
	ey = s3
	goto e0
eT:
	jY = m.Env.PyErr_Occurred(m)
	a = m.M
	if jY == 0 {
		goto e2
	}
	ta = m.G20
	tb = *(*int32)(unsafe.Add(a, uint32(ta)))
	tc = m.Env.PyErr_GivenExceptionMatches(m, jY, tb)
	a = m.M
	if tc == 0 {
		goto bw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
e2:
	jZ = Fn8170(m, ez)
	a = m.M
	if jZ == 0 {
		goto bw
	}
	s = jZ
	goto bJ
eW:
	th = m.Env.PyObject_GetItem(m, d, j2)
	a = m.M
	bW = th
	goto eX
eY:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bW
	ti = m.G1
	tj = *(*int32)(unsafe.Add(a, uint32(ti)+uint32(_consts[419])))
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	bm = m.Env.PyObject_VectorcallMethod(m, tj, b, int32(-2147483646), int32(0))
	a = m.M
	j3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < j3 {
		goto bN
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = j4
	if j4 != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
bN:
	j5 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < j5 {
		goto bO
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = j6
	if j6 != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
bO:
	if bm != 0 {
		goto eF
	}
	j7 = s
	j8 = aX
	goto bg
bP:
	kP = 0
	aj = s
	ak = kM
	al = kN
	am = kP
	an = aX
	ao = kO
	ap = kP
	aq = bm
	ar = f
	goto a
bA:
	kM = kL
	kN = 0
	kO = p
	goto bP
bQ:
	kL = 0
	goto bA
eG:
	kb = m.Env.PyErr_Occurred(m)
	a = m.M
	if kb == 0 {
		goto e3
	}
	tm = m.G20
	tn = *(*int32)(unsafe.Add(a, uint32(tm)))
	to = m.Env.PyErr_GivenExceptionMatches(m, kb, tn)
	a = m.M
	if to == 0 {
		goto bQ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
e3:
	kc = Fn8170(m, eA)
	a = m.M
	if kc == 0 {
		goto bQ
	}
	aw = kc
	goto bx
by:
	if ke == 0 {
		goto e4
	}
	tq = *(*int32)(unsafe.Add(a, uint32(ke)+12))
	if tq != 0 {
		tr = Fn8498(m, aw, h)
		a = m.M
		H = tr
		goto bz
	}
e4:
	ts = Fn8499(m, aw, h)
	a = m.M
	H = ts
	goto bz
eH:
	kj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	tt = m.G9
	tu = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[399])))
	if kj == tt {
		goto e5
	}
	tv = m.G10
	if kj != tv {
		goto e6
	}
e5:
	tw = Fn8438(m, d, kk)
	a = m.M
	bn = tw
e7:
	if bn != 0 {
		goto e8
	}
	kl = 0
	aj = s
	ak = kl
	al = L
	am = H
	an = aX
	ao = p
	ap = kl
	aq = bm
	ar = f
	goto a
e6:
	tx = m.Env.PyObject_GetItem(m, d, kk)
	a = m.M
	bn = tx
	goto e7
e8:
	km = 0
	ty = m.G1
	tz = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[420])))
	tA = m.Env.PyDict_SetItem(m, L, tz, bn)
	a = m.M
	if !(km <= tA) {
		aj = s
		ak = km
		al = L
		am = H
		an = aX
		ao = 0
		ap = bn
		aq = bm
		ar = f
		goto a
	}
	kn = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < kn {
		goto bR
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = ko
	if ko != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bR:
	eC = *(*int32)(unsafe.Add(a, uint32(n)+4))
	tB = *(*int32)(unsafe.Add(a, uint32(eC)+84))
	tC = m.G10
	if eC == tC {
		goto bS
	}
	if tB&536870912 != 0 {
		goto bS
	}
	tD = m.G10
	tE = m.Env.PyType_IsSubtype(m, eC, tD)
	a = m.M
	if tE == 0 {
		goto e9
	}
bS:
	tF = Fn8511(m, L, n)
	a = m.M
	kp = tF
fa:
	kq = 0
	if kp < kq {
		goto o
	}
	tH = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(tH)+uint32(_consts[421])))
	tI = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ks = *(*int32)(unsafe.Add(a, uint32(tI)+64))
	if ks == 0 {
		goto fb
	}
	tJ = m.G1
	tK = m.Env.Py_EnterRecursiveCall(m, tJ+14230)
	a = m.M
	if tK != 0 {
		goto o
	}
	kt = m.T0[ks].(func(*base.Module, int32, int32, int32) int32)(m, H, kr, L)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if kt != 0 {
		eD = kt
		goto bT
	}
	tL = m.Env.PyErr_Occurred(m)
	a = m.M
	if tL != 0 {
		goto o
	}
	tM = m.G1
	tN = m.G24
	tO = *(*int32)(unsafe.Add(a, uint32(tN)))
	m.Env.PyErr_SetString(m, tO, tM+53532)
	a = m.M
o:
	kK = 0
	aj = s
	ak = L
	al = kq
	am = H
	an = aX
	ao = kK
	ap = kK
	aq = bm
	ar = f
	goto a
e9:
	tG = Fn8512(m, L, n)
	a = m.M
	kp = tG
	goto fa
bT:
	kv = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < kv {
		goto bU
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = kw
	if kw != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bU:
	kx = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < kx {
		goto bV
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ky
	if ky != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bV:
	ax = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if ax != 0 {
		goto fc
	}
	kz = 0
	kM = kz
	kN = eD
	kO = kz
	goto bP
fb:
	ku = m.Env.PyObject_Call(m, H, kr, L)
	a = m.M
	if ku == 0 {
		goto o
	}
	eD = ku
	goto bT
fc:
	*(*int32)(unsafe.Add(a, uint32(ax)+20)) = eD
	*(*int32)(unsafe.Add(a, uint32(ax)+16)) = bm
	kA = *(*int32)(unsafe.Add(a, uint32(s)+4))
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+52))
	kC = *(*int32)(unsafe.Add(a, uint32(kA)+56))
	if kC == 0 {
		goto bW
	}
	kD = *(*int32)(unsafe.Add(a, uint32(kC)+4))
	if kD == 0 {
		goto bW
	}
	tP = m.T0[kD].(func(*base.Module, int32, int32) int32)(m, s, ax)
	a = m.M
	bo = tP
bX:
	if bo != 0 {
		goto fd
	}
	eK = s
	eL = ax
	eM = aX
	eN = 0
	goto Z
bW:
	if kB == 0 {
		goto fe
	}
	tQ = *(*int32)(unsafe.Add(a, uint32(kB)+12))
	if tQ != 0 {
		tR = Fn8498(m, s, ax)
		a = m.M
		bo = tR
		goto bX
	}
fe:
	tS = Fn8499(m, s, ax)
	a = m.M
	bo = tS
	goto bX
fd:
	kE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < kE {
		goto bY
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = kF
	if kF != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bY:
	kG = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < kG {
		goto bZ
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = kH
	if kH != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bZ:
	if i == 0 {
		z = f
		y = bo
		goto b
	}
	kI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < kI {
		z = f
		y = bo
		goto b
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = kJ
	if kJ != 0 {
		z = f
		y = bo
		goto b
	}
	eY = f
	eZ = bo
	goto W
e:
	tT = *(*int32)(unsafe.Add(a, uint32(G)+4))
	tU = m.G32
	if tT != tU {
		goto ff
	}
	dA = *(*int32)(unsafe.Add(a, uint32(G)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(G)+12))
	kU = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < kU {
		goto fg
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = kU + 1
fg:
	kV = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < kV {
		goto fh
	}
	*(*int32)(unsafe.Add(a, uint32(dA))) = kV + 1
fh:
	kW = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < kW {
		goto b0
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = kX
	if kX != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(b))) = cv
	tV = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[422])))
	if kY == 0 {
		goto fi
	}
	k0 = b
	cw = cv
	bq = kY
	k1 = 2
	cx = dA
fj:
	k2 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < k2 {
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = k2 + 1
fk:
	eG = m.Env.PyObject_Vectorcall(m, cx, k0, k1, bq)
	a = m.M
	if cw == 0 {
		goto ad
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < k3 {
		goto ad
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = k4
	if k4 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
ad:
	k5 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < k5 {
		goto b1
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = k6
	if k6 != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
b1:
	k7 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < k7 {
		goto b2
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = k8
	if k8 != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
b2:
	k9 = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < k9 {
		goto b3
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = la
	if la != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
b3:
	if eG == 0 {
		eI = K
		eJ = bl
		goto ab
	}
	ay = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if ay != 0 {
		goto fl
	}
	eH = 0
	aj = eG
	ak = K
	al = eH
	am = v
	an = bl
	ao = p
	ap = eH
	aq = eH
	ar = F
	goto a
b4:
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
	I = eE
	goto e
eE:
	cu = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cu {
		I = aY
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cu + 1
	if cu == 1073741823 {
		I = aY
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cu
	if cu != 0 {
		I = aY
		goto e
	}
	eE = aY
	goto b4
eD:
	if 1073741823 < bp {
		I = w
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bp + 1
	if bp == 1073741823 {
		I = w
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bp
	if bp == 0 {
		eE = w
		goto b4
	}
	I = w
	goto e
fm:
	ll = 0
	cz = K
	cA = ll
	cB = v
	cC = bl
	cD = ll
	cE = I
	cF = G
	goto m
fi:
	mr = 0
	ms = K
	mt = cv
	mu = v
	mv = 570
	mw = I
	mx = F
	my = dA
	goto bd
ff:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	eF = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = eF
	tW = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(tW)+uint32(_consts[422])))
	if kZ == eF {
		goto fm
	}
	k0 = ds
	cw = eF
	bq = kZ
	k1 = -2147483647
	cx = G
	goto fj
fl:
	*(*int32)(unsafe.Add(a, uint32(ay)+20)) = eG
	*(*int32)(unsafe.Add(a, uint32(ay)+16)) = K
	lb = *(*int32)(unsafe.Add(a, uint32(v)+4))
	lc = *(*int32)(unsafe.Add(a, uint32(lb)+52))
	ld = *(*int32)(unsafe.Add(a, uint32(lb)+56))
	if ld == 0 {
		goto b5
	}
	le = *(*int32)(unsafe.Add(a, uint32(ld)+4))
	if le == 0 {
		goto b5
	}
	tX = m.T0[le].(func(*base.Module, int32, int32) int32)(m, v, ay)
	a = m.M
	br = tX
b6:
	if br != 0 {
		goto fn
	}
	lm = 0
	ln = ay
	goto bt
b5:
	if lc == 0 {
		goto fo
	}
	tY = *(*int32)(unsafe.Add(a, uint32(lc)+12))
	if tY != 0 {
		tZ = Fn8498(m, v, ay)
		a = m.M
		br = tZ
		goto b6
	}
fo:
	t0 = Fn8499(m, v, ay)
	a = m.M
	br = t0
	goto b6
fn:
	lf = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < lf {
		goto b7
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = lg
	if lg != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
b7:
	lh = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < lh {
		goto b8
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = li
	if li != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
b8:
	if i == 0 {
		z = F
		y = br
		goto b
	}
	lj = *(*int32)(unsafe.Add(a, uint32(i)))
	if !(lj <= 1073741823) {
		z = F
		y = br
		goto b
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = lk
	if lk == 0 {
		eY = F
		eZ = br
		goto W
	}
	z = F
	y = br
	goto b
d7:
	lw = m.Env.PyErr_Occurred(m)
	a = m.M
	if lw == 0 {
		goto fp
	}
	t3 = m.G20
	t4 = *(*int32)(unsafe.Add(a, uint32(t3)))
	t5 = m.Env.PyErr_GivenExceptionMatches(m, lw, t4)
	a = m.M
	if t5 == 0 {
		goto aO
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fp:
	lx = Fn8170(m, eQ)
	a = m.M
	if lx == 0 {
		goto aO
	}
	x = lx
	goto a7
d8:
	lA = m.Env.PyErr_Occurred(m)
	a = m.M
	if lA == 0 {
		goto fq
	}
	t8 = m.G20
	t9 = *(*int32)(unsafe.Add(a, uint32(t8)))
	ua = m.Env.PyErr_GivenExceptionMatches(m, lA, t9)
	a = m.M
	if ua == 0 {
		goto aQ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fq:
	lB = Fn8170(m, eR)
	a = m.M
	if lB == 0 {
		goto aQ
	}
	aO = lB
	goto a8
d9:
	lE = m.Env.PyErr_Occurred(m)
	a = m.M
	if lE == 0 {
		goto fr
	}
	ud = m.G20
	ue = *(*int32)(unsafe.Add(a, uint32(ud)))
	uf = m.Env.PyErr_GivenExceptionMatches(m, lE, ue)
	a = m.M
	if uf == 0 {
		goto aR
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fr:
	lF = Fn8170(m, eS)
	a = m.M
	if lF == 0 {
		goto aR
	}
	aP = lF
	goto a9
ea:
	uj = m.Env.PyObject_GetAttr(m, aP, lG)
	a = m.M
	ai = uj
	goto eb
ec:
	lJ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < lJ {
		goto b9
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = lK
	if lK != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
b9:
	lL = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < lL {
		goto fs
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = lL + 1
fs:
	lM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	uk = m.G9
	ul = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[423])))
	if lM == uk {
		goto ft
	}
	um = m.G10
	if lM != um {
		goto fu
	}
ft:
	un = Fn8438(m, d, lN)
	a = m.M
	bX = un
fv:
	if bX != 0 {
		goto fw
	}
	eT = 0
	fP = l0
	fQ = eT
	fR = ai
	cQ = aO
	fS = x
	fT = e
	fU = cJ
	fV = o
	fW = eT
	fX = k
	fY = f
	fZ = n
	f0 = d
	f1 = j
	f2 = g
	f3 = c
	f4 = u
	f5 = h
	f6 = i
	f7 = eT
	goto ak
fu:
	uo = m.Env.PyObject_GetItem(m, d, lN)
	a = m.M
	bX = uo
	goto fv
fw:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bX
	up = m.G1
	uq = *(*int32)(unsafe.Add(a, uint32(up)+uint32(_consts[424])))
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	cK = m.Env.PyObject_VectorcallMethod(m, uq, b, int32(-2147483646), int32(0))
	a = m.M
	lO = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < lO {
		goto ca
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = lP
	if lP != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
ca:
	lQ = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < lQ {
		goto cb
	}
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = lR
	if lR != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
cb:
	if cK == 0 {
		eU = 0
		mr = eU
		ms = ai
		mt = aO
		mu = x
		mv = cJ
		mw = eU
		mx = f
		my = eU
		goto bd
	}
	ur = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	us = m.G32
	if ur == us {
		goto fx
	}
	lW = -2147483647
	cL = ai
	bY = 0
	lX = ds
fy:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cK
	*(*int32)(unsafe.Add(a, uint32(b))) = bY
	lY = 0
	eX = Fn8160(m, cL, lX, lW, lY)
	a = m.M
	if bY == lY {
		goto ae
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < lZ {
		goto ae
	}
	l2 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = l2
	if l2 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
ae:
	l3 = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < l3 {
		goto cc
	}
	l4 = l3 + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = l4
	if l4 != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
cc:
	l5 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < l5 {
		goto cd
	}
	l6 = l5 + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = l6
	if l6 != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
cd:
	l7 = 0
	if eX != 0 {
		goto fz
	}
	fy = 0
	fz = aO
	fA = x
	fB = e
	fC = cJ
	fD = o
	fE = k
	fF = f
	fG = n
	fH = d
	fI = j
	fJ = g
	fK = c
	fL = u
	fM = h
	fN = i
	fO = l7
	goto aj
fx:
	eV = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	eW = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	lS = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < lS {
		goto fA
	}
	*(*int32)(unsafe.Add(a, uint32(eW))) = lS + 1
fA:
	lT = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < lT {
		goto fB
	}
	*(*int32)(unsafe.Add(a, uint32(eV))) = lT + 1
fB:
	lU = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < lU {
		goto ce
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = lV
	if lV != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ce:
	lW = 2
	cL = eV
	bY = eW
	lX = b
	goto fy
fz:
	az = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if az == 0 {
		fy = eX
		fz = aO
		fA = x
		fB = e
		fC = cJ
		fD = o
		fE = k
		fF = f
		fG = n
		fH = d
		fI = j
		fJ = g
		fK = c
		fL = u
		fM = h
		fN = i
		fO = l7
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(az)+20)) = eX
	*(*int32)(unsafe.Add(a, uint32(az)+16)) = aO
	l8 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)+52))
	ma = *(*int32)(unsafe.Add(a, uint32(l8)+56))
	if ma == 0 {
		goto cf
	}
	mb = *(*int32)(unsafe.Add(a, uint32(ma)+4))
	if mb == 0 {
		goto cf
	}
	ut = m.T0[mb].(func(*base.Module, int32, int32) int32)(m, x, az)
	a = m.M
	bs = ut
cg:
	if bs != 0 {
		goto fC
	}
	nB = az
	nC = 567
	nD = 0
	goto aP
cf:
	if l9 == 0 {
		goto fD
	}
	uu = *(*int32)(unsafe.Add(a, uint32(l9)+12))
	if uu != 0 {
		uv = Fn8498(m, x, az)
		a = m.M
		bs = uv
		goto cg
	}
fD:
	uw = Fn8499(m, x, az)
	a = m.M
	bs = uw
	goto cg
fC:
	mc = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < mc {
		goto ch
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = md
	if md != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ch:
	me = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < me {
		goto ci
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = mf
	if mf != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ci:
	if i == 0 {
		z = f
		y = bs
		goto b
	}
	mg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < mg {
		z = f
		y = bs
		goto b
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = mh
	if mh != 0 {
		z = f
		y = bs
		goto b
	}
	eY = f
	eZ = bs
	goto W
ej:
	mk = m.Env.PyErr_Occurred(m)
	a = m.M
	if mk == 0 {
		goto fE
	}
	uz = m.G20
	uA = *(*int32)(unsafe.Add(a, uint32(uz)))
	uB = m.Env.PyErr_GivenExceptionMatches(m, mk, uA)
	a = m.M
	if uB == 0 {
		goto aU
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fE:
	ml = Fn8170(m, e0)
	a = m.M
	if ml == 0 {
		goto aU
	}
	aQ = ml
	goto be
ek:
	uF = m.Env.PyObject_GetAttr(m, aQ, mm)
	a = m.M
	B = uF
	goto el
em:
	mo = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < mo {
		goto cj
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = mp
	if mp != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
cj:
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	uG = m.G33
	if e1 != uG {
		goto fF
	}
	mq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < mq {
		bt = c
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = mq + 1
	bt = c
	goto V
fF:
	uH = m.G27
	if e1 != uH {
		goto fG
	}
	uI = m.G27
	uJ = *(*int32)(unsafe.Add(a, uint32(uI)+44))
	uK = m.T0[uJ].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	dD = uK
ck:
	if dD != 0 {
		bt = dD
		goto V
	}
	e2 = 0
	nv = e2
	nw = e2
	nx = cN
	ny = p
	nz = e2
	nA = B
	goto aS
fG:
	uL = m.G25
	if e1 == uL {
		uM = m.G25
		uN = *(*int32)(unsafe.Add(a, uint32(uM)+44))
		uO = m.T0[uN].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		dD = uO
		goto ck
	}
	uP = m.G1
	uQ = *(*int32)(unsafe.Add(a, uint32(uP)+uint32(_consts[425])))
	uR = m.Env.PyObject_Format(m, c, uQ)
	a = m.M
	dD = uR
	goto ck
cl:
	goto dp
ee:
	mI = m.Env.PyErr_Occurred(m)
	a = m.M
	if mI == 0 {
		goto fH
	}
	uW = m.G20
	uX = *(*int32)(unsafe.Add(a, uint32(uW)))
	uY = m.Env.PyErr_GivenExceptionMatches(m, mI, uX)
	a = m.M
	if uY == 0 {
		goto cl
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fH:
	mJ = Fn8170(m, e4)
	a = m.M
	if mJ == 0 {
		goto cl
	}
	aS = mJ
	goto bb
ef:
	u2 = m.Env.PyObject_GetAttr(m, aS, mK)
	a = m.M
	aT = u2
	goto eg
fI:
	nk = *(*int32)(unsafe.Add(a, uint32(j)+16))
	dF = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if nk <= dF {
		goto cm
	}
	if dF <= nk>>1 {
		goto cm
	}
	nl = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < nl {
		goto fJ
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = nl + 1
fJ:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = dF + 1
	va = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(va+dF<<2))) = aU
fK:
	nn = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < nn {
		a6 = o
		a7 = z
		a8 = c
		a9 = dy
		ba = u
		bb = h
		bc = y
		bd = n
		be = d
		c = a6
		f = a7
		D = a8
		aD = a9
		t = ba
		r = bb
		i = bc
		A = bd
		E = be
		goto I
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = no
	if no != 0 {
		a6 = o
		a7 = z
		a8 = c
		a9 = dy
		ba = u
		bb = h
		bc = y
		bd = n
		be = d
		c = a6
		f = a7
		D = a8
		aD = a9
		t = ba
		r = bb
		i = bc
		A = bd
		E = be
		goto I
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	a6 = o
	a7 = z
	a8 = c
	a9 = dy
	ba = u
	bb = h
	bc = y
	bd = n
	be = d
	c = a6
	f = a7
	D = a8
	aD = a9
	t = ba
	r = bb
	i = bc
	A = bd
	E = be
	goto I
eh:
	mM = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < mM {
		goto cn
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = mN
	if mN != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
cn:
	u3 = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[426])))
	u4 = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	mP = *(*int32)(unsafe.Add(a, uint32(u4)+72))
	if mP == 0 {
		goto fL
	}
	u5 = m.T0[mP].(func(*base.Module, int32, int32) int32)(m, aT, mO)
	a = m.M
	bu = u5
fM:
	if bu != 0 {
		goto fN
	}
	mQ = 0
	e8 = mQ
	e9 = mQ
	fa = aR
	fb = cN
	fc = p
	fd = aT
	fe = B
	goto N
fL:
	u6 = m.Env.PyObject_GetAttr(m, aT, mO)
	a = m.M
	bu = u6
	goto fM
fN:
	mR = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < mR {
		goto co
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = mS
	if mS != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
co:
	u7 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	u8 = m.G32
	if u7 == u8 {
		goto fO
	}
	bv = 0
	mX = -2147483646
	bZ = B
	mY = b | hu
fP:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(b))) = bv
	u9 = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(u9)+uint32(_consts[427])))
	if bw == 0 {
		na = bu
		nb = bv
		nc = aR
		nd = bZ
		goto fQ
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < mZ {
		goto fR
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = mZ + 1
fR:
	aU = m.Env.PyObject_Vectorcall(m, bZ, mY, mX, bw)
	a = m.M
	if bv == 0 {
		goto af
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < m0 {
		goto af
	}
	m1 = m0 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = m1
	if m1 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
af:
	m2 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < m2 {
		goto cp
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = m3
	if m3 != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
cp:
	m4 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < m4 {
		goto cq
	}
	m5 = m4 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = m5
	if m5 != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
cq:
	m6 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < m6 {
		goto cr
	}
	m7 = m6 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = m7
	if m7 != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
cr:
	m8 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < m8 {
		goto cs
	}
	m9 = m8 + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = m9
	if m9 != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
cs:
	if aU != 0 {
		goto fI
	}
	dE = 0
	na = dE
	nb = dE
	nc = dE
	nd = dE
fQ:
	ne = na
	nf = nb
	ng = nc
	nh = 0
	ni = nd
	goto ei
fO:
	e5 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	e6 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	mT = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < mT {
		goto fS
	}
	*(*int32)(unsafe.Add(a, uint32(e6))) = mT + 1
fS:
	mU = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < mU {
		goto fT
	}
	*(*int32)(unsafe.Add(a, uint32(e5))) = mU + 1
fT:
	mV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < mV {
		goto ct
	}
	mW = mV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = mW
	if mW != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ct:
	bv = e6
	mX = 3
	bZ = e5
	mY = b
	goto fP
cm:
	vb = m.Env.PyList_Append(m, j, aU)
	a = m.M
	if vb != -1 {
		goto fK
	}
	nm = 0
	nq = nm
	nr = aU
	ns = 575
	nt = nm
	goto aT
}
