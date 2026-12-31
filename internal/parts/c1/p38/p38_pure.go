//go:build !arm64 && !amd64

package p38

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p37"
	"unsafe"
)

func Fn1527(m *base.Module, l0 int32) int32 {
	a := m.M
	var j2, c, j3, co, j4, j5, j6, cp, cq, bm, bn, cr, cs, ct, cu, cv int32
	var cw, bC, j7, j8, j9, ka, bD, cx, bE, cy, kb, cz, bF, kc, bG, kd int32
	var cA, bH, cB, cC, bI, cD, cE, bJ, t, a1, cF, cG, bK, ke, kf, ai int32
	var bo, J, kg, kh, cH, cI, ki, cJ, cK, bL, a2, kj, kk, bM, bp, bN int32
	var bO, bq, br, bP, bQ, bs, bR, kl, km, cL, cM, bt, kn, bu, cN, cO int32
	var ko, cP, cQ, bS, bv, cR, kp, cS, cT, bT, bU, cU, cV, cW, cX, cY int32
	var bV, a3, kq, kr, ks, cZ, a4, kt, c0, ku, c1, kv, c2, kw, c3, kx int32
	var c4, ky, a5, a6, c5, c6, c7, c8, c9, kz, da, kA, kB, kC, db, a7 int32
	var dc, dd, de, df, kD, kE, dg, kF, kG, kH, kI, bW, kJ, kK, kL, kM int32
	var bX, kN, kO, dh, kP, kQ, v, kR, bY, di, kS, kT, kU, K, kV, bZ int32
	var kW, kX, aj, dj, dk, kY, kZ, k0, dl, dm, bw, k1, k2, ak, dn, k3 int32
	var k4, k5, do, dp, dq, k6, k7, L, dr, k8, ds, al, dt, k9, la, lb int32
	var du, dv, dw, dx, b0, lc, ld, am, dy, le, lf, lg, dz, dA, bx, lh int32
	var li, an, dB, lj, lk, ll, dC, dD, dE, lm, ln, N, dF, lo, dG, ao int32
	var dH, lp, lq, lr, dI, dJ, dK, dL, dM, ls, lt, O, dN, lu, dO, ap int32
	var dP, lv, lw, lx, dQ, dR, dS, dT, b1, ly, lz, lA, lB, b2, lC, lD int32
	var lE, lF, b3, lG, lH, lI, lJ, b4, lK, lL, lM, lN, b5, lO, lP, lQ int32
	var lR, b6, lS, lT, lU, lV, b7, lW, lX, lY, lZ, d, r, by, l1, l2 int32
	var P, l3, l4, aq, l5, ar, dU, dV, dW, dX, dY, l6, l7, l8, dZ, d0 int32
	var b8, l9, ma, Q, d1, mb, mc, as, md, at, d2, d3, d4, d5, d6, me int32
	var mf, mg, d7, d8, d9, mh, mi, R, mj, mk, au, ea, ml, av, eb, ec int32
	var ed, ee, ef, mm, mn, mo, eg, eh, b9, mp, mq, S, ei, mr, ms, aw int32
	var mt, ax, ej, ek, el, em, en, mu, mv, mw, eo, ep, eq, mx, my, T int32
	var mz, mA, ay, er, mB, az, es, et, eu, ev, ew, mC, mD, mE, ex, ey int32
	var ca, mF, mG, U, ez, mH, mI, aA, mJ, aB, eA, eB, eC, eD, eE, mK int32
	var mL, mM, eF, eG, eH, mN, mO, V, mP, mQ, aC, eI, mR, aD, eJ, eK int32
	var eL, eM, eN, mS, mT, mU, eO, eP, cb, mV, mW, W, eQ, mX, mY, aE int32
	var mZ, aF, eR, eS, eT, eU, eV, m0, m1, m2, eW, eX, eY, m3, m4, X int32
	var m5, m6, aG, eZ, m7, aH, e0, e1, e2, e3, e4, m8, m9, na, e5, e6 int32
	var cc, nb, nc, Y, e7, nd, ne, aI, nf, aJ, e8, e9, fa, fb, fc, ng int32
	var nh, ni, fd, fe, ff, nj, nk, Z, nl, nm, aK, fg, nn, aL, fh, fi int32
	var fj, fk, fl, no, np, nq, fm, fn, cd, nr, ns, aa, fo, nt, nu, aM int32
	var nv, aN, fp, fq, fr, fs, ft, nw, nx, ny, fu, fv, bz, fw, nz, nA int32
	var nB, nC, nD, ab, nE, nF, aO, fx, nG, aP, fy, fz, fA, fB, fC, nH int32
	var nI, nJ, fD, fE, ce, nK, nL, ac, fF, nM, nN, aQ, nO, aR, fG, fH int32
	var fI, fJ, fK, nP, nQ, nR, fL, fM, nS, nT, aS, nU, nV, nW, aT, fN int32
	var fO, fP, fQ, nX, nY, nZ, fR, fS, n0, n1, aU, n2, n3, n4, aV, fT int32
	var fU, fV, fW, n5, n6, n7, fX, fY, n8, n9, aW, fZ, aX, f0, f1, f2 int32
	var f3, oa, ob, oc, f4, f5, cf, od, oe, ad, f6, of, og, aY, oh, aZ int32
	var f7, f8, f9, ga, gb, oi, oj, ok, gc, gd, ge, gf, ol, om, on, gg int32
	var gh, b, gi, q, gj, oo, op, oq, gk, gl, or, os, ot, gm, gn, ou int32
	var ov, ow, gp, gq, ox, oy, oz, gr, gs, oA, oB, oC, gt, gu, oD, oE int32
	var oF, gv, gw, oG, oH, oI, gx, gy, oJ, oK, oL, gz, gA, oM, oN, oO int32
	var gB, gC, oP, oQ, oR, gD, gE, oS, oT, oU, gF, gG, oV, oW, oX, gH int32
	var gI, oY, oZ, o0, gJ, gK, o1, o2, o3, gL, gM, o4, o5, o6, gN, gO int32
	var o7, o8, o9, gP, gQ, pa, pb, pc, gR, gS, pd, pe, pf, gT, gU, pg int32
	var ph, pi, gV, gW, pj, pk, pl, gX, gY, pm, pn, po, gZ, g0, pp, pq int32
	var pr, g1, g2, ps, pt, pu, g3, g4, pv, pw, px, g5, g6, py, pz, pA int32
	var g7, g8, pB, pC, pD, g9, ha, pE, pF, pG, hb, hc, pH, pI, pJ, hd int32
	var he, pK, pL, pM, hf, hg, pN, pO, pP, hh, hi, pQ, pR, pS, hj, hk int32
	var pT, pU, pV, hl, hm, pW, pX, pY, hn, ho, pZ, p0, p1, hp, hq, p2 int32
	var p3, p4, hr, hs, p5, p6, p7, ht, hu, p8, p9, qa, hv, hw, qb, qc int32
	var qd, hx, hy, qe, qf, qg, hz, hA, qh, qi, qj, hB, hC, qk, ql, qm int32
	var hD, hE, qn, qo, qp, hF, hG, qq, qr, qs, hH, hI, qt, qu, qv, hJ int32
	var hK, qw, qx, qy, hL, hM, qz, qA, qB, hN, hO, qC, qD, qE, hP, hQ int32
	var qF, qG, qH, hR, hS, qI, qJ, qK, hT, hU, qL, qM, qN, hV, hW, qO int32
	var qP, qQ, hX, hY, qR, qS, qT, hZ, h0, qU, qV, qW, h1, h2, qX, qY int32
	var qZ, h3, h4, q0, q1, q2, h5, h6, q3, q4, q5, h7, h8, q6, q7, q8 int32
	var h9, ia, q9, ra, rb, ib, ic, z, id, rc, rd, re, rf, ie, ig, rg int32
	var rh, ri, ih, ii, a8, rj, rk, rl, rm, A, rn, ro, cg, ij, ik, il int32
	var rp, rq, rr, im, in, a9, rs, rt, ru, rv, ae, rw, io, ip, rx, ry int32
	var rz, iq, ir, ba, rA, rB, rC, rD, af, rE, is, it, rF, rG, rH, iu int32
	var iv, bb, rI, rJ, rK, rL, ag, rM, ch, iw, rN, rO, rP, ix, iy, ci int32
	var rQ, rR, rS, j, bA, bc, rT, rU, rV, rW, u, iz, rX, cj, rY, rZ int32
	var iA, r0, r1, iB, r2, r3, r4, r5, r6, iC, r7, r8, iD, iE, iF, iG int32
	var iH, bd, r9, sa, sb, sc, B, sd, se, sf, sg, iI, sh, si, iJ, iK int32
	var iL, iM, iN, be, sj, sk, sl, sm, C, sn, so, sp, sq, iO, sr, ss int32
	var iP, iQ, iR, iS, iT, bf, st, su, sv, sw, D, sx, sy, sz, sA, iU int32
	var sB, sC, iV, iW, iX, iY, iZ, bg, sD, sE, sF, sG, E, sH, sI, sJ int32
	var sK, i0, sL, sM, i1, i2, i3, i4, i5, bh, sN, sO, sP, sQ, F, sR int32
	var sS, sT, sU, i6, sV, sW, i7, i8, i9, ja, jb, bi, sX, sY, sZ, s0 int32
	var G, s1, s2, s3, s4, jc, s5, s6, jd, je, jf, jg, jh, bj, s7, s8 int32
	var s9, ta, H, tb, tc, td, te, ji, tf, tg, jj, jk, jl, jm, jn, bk int32
	var th, ti, tj, tk, I, tl, tm, tn, to, jo, tp, tq, jp, jq, jr, js int32
	var jt, ju, tr, ts, ah, tt, jv, jw, tu, tv, tw, jx, jy, jz, jA, a0 int32
	var jB, jC, tx, ty, tz, jD, jE, bl, jF, s, jG, jH, jI, w, x, k int32
	var l, n, jJ, e, i, f, g, h, jK, jL, jM, jN, jO, jP, jQ, jR int32
	var jS, tA, tB, tC, ck, cl, jT, jU, jV, jW, y, o, p, tD, jX, tE int32
	var tF, cm, jY, bB, tG, jZ, j0, tH, tI, tJ, tK, tL, tM, j1, cn int32
	var tN int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = kb, rn, rw, rE, rM, rX, sd, sn, sx, sH, sR, s1, tb, tl, tt
	j2 = m.G0
	c = j2 - 256
	m.G0 = c
	j3 = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[0])))
	if co == 0 {
		goto aY
	}
	if co != l0 {
		goto aZ
	}
	cn = 0
m:
	m.G0 = c + 256
	return cn
aY:
	cp = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cp {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cp + 1
a0:
	cq = m.G1
	*(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[0]))) = l0
	bm = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[1]))) = bm
	bn = 0
	if bm == bn {
		y = bn
		goto e
	}
	cr = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cr {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = cr + 1
a1:
	cs = m.G1
	ct = m.Env.PyImport_AddModuleRef(m, cs+20925)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[2]))) = ct
	if ct == 0 {
		y = bn
		goto e
	}
	cu = m.G1
	cv = m.Env.PyImport_AddModuleRef(m, cu+68456)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[3]))) = cv
	if cv == 0 {
		y = bn
		goto e
	}
	cw = 0
	bC = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[0])))
	j8 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[2])))
	j9 = m.Env.PyObject_SetAttrString(m, j7, bC+88099, j8)
	a = m.M
	if j9 < cw {
		y = cw
		goto e
	}
	ka = m.G7
	bD = *(*int32)(unsafe.Add(a, uint32(ka)))
	if bD&-65536 == 51314688 {
		goto a2
	}
	cx = 16
	*(*int32)(unsafe.Add(a, uint32(c+32))) = int32(uint32(bD) >> 24)
	*(*int32)(unsafe.Add(a, uint32(c+36))) = int32(uint32(bD)>>(uint(cx)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 64424509443
	bE = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bE + 12613
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bE + 57703
	cy = c + 48
	kb = m.Env.PyOS_snprintf(m, cy, int32(200), bE+79118, c+cx)
	a = m.M
	cz = 1
	bF = 0
	kc = m.Env.PyErr_WarnEx(m, bF, cy, cz)
	a = m.M
	if kc < bF {
		o = cz
		p = bF
		goto c
	}
a2:
	bG = 0
	kd = m.G1
	cA = m.Env.PyTuple_New(m, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[4]))) = cA
	if cA == bG {
		y = bG
		goto e
	}
	bH = 0
	cB = m.G1
	cC = m.Env.PyBytes_FromStringAndSize(m, cB+106951, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[5]))) = cC
	if cC == bH {
		y = bH
		goto e
	}
	bI = 0
	cD = m.G1
	cE = m.Env.PyUnicode_FromStringAndSize(m, cD+106951, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[6]))) = cE
	if cE == bI {
		y = bI
		goto e
	}
	bJ = 0
	t = m.Env.PyBytes_FromStringAndSize(m, bJ, int32(5601))
	a = m.M
	if t == bJ {
		o = 1
		p = bJ
		goto c
	}
	a1 = t + 16
	cF = 0
	cG = cF
	bK = cF
a3:
	ke = m.G1
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(ke+186784+bK))))
	ai = cG
	bo = kf | 65280
	J = bK + 1
a4:
	if bo&1 == 0 {
		goto a5
	}
	kg = m.G1
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(kg+186784+J))))
	*(*uint8)(unsafe.Add(a, uint32(a1+ai))) = uint8(kh)
	cH = 1
	bq = ai + cH
	br = J + cH
a6:
	if 5601 <= uint32(bq) {
		goto a7
	}
	if bo&512 == 0 {
		cG = bq
		bK = br
		goto a3
	}
	ai = bq
	bo = int32(uint32(bo) >> 1)
	J = br
	goto a4
aZ:
	j4 = m.G1
	j5 = m.G6
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	m.Env.PyErr_SetString(m, j6, j4+100169)
	a = m.M
	cn = -1
	goto m
g:
	tL = m.G1
	tM = *(*int32)(unsafe.Add(a, uint32(tL)+uint32(_consts[0])))
	if tM != 0 {
		goto a8
	}
	j1 = -1
a9:
	cn = j1
	goto m
c:
	tD = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(tD)+uint32(_consts[0])))
	if jX == 0 {
		goto ba
	}
	tE = m.G1
	tF = *(*int32)(unsafe.Add(a, uint32(tE)+uint32(_consts[1])))
	if p^1|base.B2i32(tF == 0) != 0 {
		bB = jX
		goto bb
	}
	cm = m.G1
	Fn1541(m, cm+12608, o, cm+1088)
	a = m.M
	jY = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[0])))
	if jY == 0 {
		goto g
	}
	bB = jY
bb:
	tG = m.G1
	*(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[0]))) = 0
	jZ = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < jZ {
		goto g
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = j0
	if j0 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
	goto g
e:
	o = 1
	p = y
	goto c
a7:
	if br != 3381 {
		goto bc
	}
	bP = 0
	bQ = bP
	bs = bP
	bR = bP
bd:
	kl = m.G1
	km = int32(*(*uint16)(unsafe.Add(a, uint32(kl+185744+bs))))
	cL = km & 4095
	cM = 0
	bt = m.Env.PyUnicode_DecodeUTF8(m, a1+bQ, cL, cM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bt
	if bt == cM {
		bu = bt
		goto n
	}
	if uint32(bR) < 64 {
		bu = bt
		goto n
	}
	m.Env.PyUnicode_InternInPlace(m, c+48)
	a = m.M
	kn = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bu = kn
n:
	if bu != 0 {
		goto be
	}
	cN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cN {
		goto o
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cO
	if cO != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	y = 0
	goto e
a5:
	cI = J + 2
	ki = m.G1
	cJ = ki + 186784 + J
	cK = int32(*(*int8)(unsafe.Add(a, uint32(cJ))))
	bL = cK & 255
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(cJ+1))))
	if cK <= -1 {
		goto bf
	}
	bM = cI
	bp = a2
	bN = bL
p:
	bO = bp + 3
	if bO == 0 {
		goto bg
	}
	base.MemoryCopy(m, a1+ai, a1+(ai-(bN+bp))+-3, bO)
bg:
	bq = bO + ai
	br = bM
	goto a6
bf:
	if !(base.I32_extend8_s(a2) < 0) {
		bM = cI
		bp = a2 & 31
		bN = a2<<2&384 + bL
		goto p
	}
	kj = m.G1
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(kj+186784+J+2))))
	bM = J + 3
	bp = kk
	bN = a2<<7&16256 + bL
	goto p
q:
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	o = jV
	p = jW
	goto c
bc:
	tA = m.G1
	tB = m.G6
	tC = *(*int32)(unsafe.Add(a, uint32(tB)))
	m.Env.PyErr_SetString(m, tC, tA+77622)
	a = m.M
	ck = 0
	cl = 1
	jT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < jT {
		o = cl
		p = ck
		goto c
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = jU
	if jU != 0 {
		o = cl
		p = ck
		goto c
	}
	jV = cl
	jW = ck
	goto q
bh:
	bS = cP
	bv = -52
bi:
	cR = m.G1
	kp = int32(*(*uint16)(unsafe.Add(a, uint32(cR+186720+bv+52))))
	cS = kp & 511
	cT = m.Env.PyBytes_FromStringAndSize(m, a1+bS, cS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cR+917972+bv+1196))) = cT
	if cT != 0 {
		goto bj
	}
	bT = 0
	bU = 1
	cU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cU {
		o = bU
		p = bT
		goto c
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cV
	if cV == 0 {
		jV = bU
		jW = bT
		goto q
	}
	o = bU
	p = bT
	goto c
be:
	ko = m.G1
	*(*int32)(unsafe.Add(a, uint32(ko+917972+bs+176))) = bu
	cP = bQ + cL
	cQ = bR + 1
	if cQ != 242 {
		bQ = cP
		bs = bs + 4
		bR = cQ
		goto bd
	}
	goto bh
bk:
	cX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cX {
		goto r
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cY
	if cY != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
r:
	bV = 176
bl:
	a3 = 0
	kq = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(kq+917972+bV)))
	ks = m.Env.PyObject_Hash(m, kr)
	a = m.M
	if ks == -1 {
		y = a3
		goto e
	}
	cZ = bV + 4
	if cZ != 1196 {
		bV = cZ
		goto bl
	}
	a4 = 1
	kt = m.G1
	c0 = m.Env.PyLong_FromLong(m, a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[7]))) = c0
	if c0 == 0 {
		o = a4
		p = a3
		goto c
	}
	ku = m.G1
	c1 = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[8]))) = c1
	if c1 == 0 {
		o = a4
		p = a3
		goto c
	}
	kv = m.G1
	c2 = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[9]))) = c2
	if c2 == 0 {
		o = a4
		p = a3
		goto c
	}
	kw = m.G1
	c3 = m.Env.PyLong_FromLong(m, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[10]))) = c3
	if c3 == 0 {
		o = a4
		p = a3
		goto c
	}
	kx = m.Env.PyErr_Occurred(m)
	a = m.M
	if kx != 0 {
		goto h
	}
	c4 = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if c4 == 0 {
		goto j
	}
	ky = m.G1
	a5 = m.Env.PyUnicode_FromStringAndSize(m, ky+94900, int32(9))
	a = m.M
	if a5 == 0 {
		goto j
	}
	a6 = m.Env.PyObject_GetItem(m, c4, a5)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < c5 {
		goto s
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = c6
	if c6 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
s:
	if a6 == 0 {
		goto j
	}
	c7 = m.Env.PyObject_IsTrue(m, a6)
	a = m.M
	c8 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < c8 {
		goto t
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = c9
	if c9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
t:
	if c7 == -1 {
		goto j
	}
	kz = m.G1
	*(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[11]))) = c7
bm:
	kC = m.G8
	*(*int32)(unsafe.Add(a, uint32(c))) = kC
	db = 1
	a7 = m.Env.PyTuple_Pack(m, db, c)
	a = m.M
	if a7 == 0 {
		goto bn
	}
	dc = m.G1
	dd = Fn1528(m, 0, dc+724384, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[12]))) = dd
	de = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < de {
		dg = dd
		goto bo
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = df
	if df != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bp:
	kD = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[12])))
	dg = kE
bo:
	if dg != 0 {
		goto u
	}
bn:
	kF = m.Env.PyErr_Occurred(m)
	a = m.M
	if kF == 0 {
		goto u
	}
	o = db
	p = 1
	goto c
bj:
	cW = bv + 4
	if cW != 0 {
		bS = bS + cS
		bv = cW
		goto bi
	}
	goto bk
h:
	jS = 1
	o = jS
	p = jS
	goto c
j:
	da = 1
	kA = m.G1
	*(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[11]))) = da
	kB = m.Env.PyErr_Occurred(m)
	a = m.M
	if kB == 0 {
		goto bm
	}
	o = da
	p = 1
	goto c
u:
	kG = m.Env.PyErr_Occurred(m)
	a = m.M
	if kG != 0 {
		goto h
	}
	kH = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[13])))
	if kI == 0 {
		goto bq
	}
	bW = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[0])))
	kK = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[14])))
	kL = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[15])))
	kM = m.Env.PyObject_SetAttr(m, kJ, kK, kL)
	a = m.M
	if kM < 0 {
		goto h
	}
bq:
	bX = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bX == 0 {
		goto h
	}
	kN = m.G1
	kO = m.Env.PyDict_GetItemString(m, bX, kN+12613)
	a = m.M
	if kO != 0 {
		goto br
	}
	dh = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[0])))
	kQ = m.Env.PyDict_SetItemString(m, bX, dh+12613, kP)
	a = m.M
	if kQ < 0 {
		goto h
	}
br:
	v = m.G1
	kR = m.G11
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[16]))) = kR
	bY = m.G9
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[17]))) = bY
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[18]))) = bY
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[19]))) = bY
	di = v + 919076
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[20]))) = di
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[21]))) = v + 919108
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[22]))) = di
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[23]))) = v + 918996
	kS = Fn1529(m)
	a = m.M
	if kS < 0 {
		goto h
	}
	kT = Fn1530(m)
	a = m.M
	if kT < 0 {
		goto h
	}
	kU = Fn1531(m)
	a = m.M
	if kU < 0 {
		goto h
	}
	K = 1
	kV = Fn1532(m)
	a = m.M
	if kV < 0 {
		y = K
		goto e
	}
	bZ = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = kW
	kX = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = kX
	tN = *(*int64)(unsafe.Add(a, uint32(bZ)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = tN
	aj = Fn1533(m, c+48, 4)
	a = m.M
	if aj == 0 {
		o = 5
		p = K
		goto c
	}
	dj = 0
	dk = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[1])))
	kZ = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[27])))
	k0 = m.Env.PyDict_SetItem(m, kY, kZ, aj)
	a = m.M
	if dj <= k0 {
		goto bs
	}
	k = 5
	l = aj
	n = dj
b:
	jJ = 0
	e = k
	i = l
	f = n
	g = jJ
	h = jJ
a:
	jK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < jK {
		goto v
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = jL
	if jL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	if f == 0 {
		goto k
	}
	jM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < jM {
		goto k
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = jN
	if jN != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	if g == 0 {
		goto l
	}
	jO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < jO {
		goto l
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = jP
	if jP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	if h == 0 {
		o = e
		p = K
		goto c
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < jQ {
		o = e
		p = K
		goto c
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = jR
	if jR != 0 {
		o = e
		p = K
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	o = e
	p = K
	goto c
bs:
	dl = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dl {
		goto w
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dm
	if dm != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
w:
	bw = 0
	k1 = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[28])))
	ak = Fn1534(m, k2, bw, bw)
	a = m.M
	if ak == 0 {
		o = 12
		p = K
		goto c
	}
	dn = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[1])))
	k4 = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[28])))
	k5 = m.Env.PyDict_SetItem(m, k3, k4, ak)
	a = m.M
	if !(0 <= k5) {
		k = 12
		l = ak
		n = bw
		goto b
	}
	do = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < do {
		goto x
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dp
	if dp != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
x:
	dq = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = k6
	k7 = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[30])))
	L = Fn1534(m, k7, c+48, 1)
	a = m.M
	if L == 0 {
		o = 13
		p = 1
		goto c
	}
	dr = 13
	k8 = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[29])))
	al = Fn1535(m, L, ds)
	a = m.M
	if al == 0 {
		k = dr
		l = L
		n = bw
		goto b
	}
	dt = 0
	k9 = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[1])))
	lb = m.Env.PyDict_SetItem(m, la, ds, al)
	a = m.M
	if !(dt <= lb) {
		e = dr
		i = L
		f = al
		g = dt
		h = 0
		goto a
	}
	du = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < du {
		goto y
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dv
	if dv != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
y:
	dw = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dw {
		goto z
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dx
	if dx != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
z:
	b0 = 0
	lc = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[31])))
	am = Fn1534(m, ld, b0, b0)
	a = m.M
	if am == 0 {
		o = 15
		p = 1
		goto c
	}
	dy = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[1])))
	lf = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[32])))
	lg = m.Env.PyDict_SetItem(m, le, lf, am)
	a = m.M
	if !(0 <= lg) {
		k = 15
		l = am
		n = b0
		goto b
	}
	dz = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dz {
		goto A
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dA
	if dA != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
A:
	bx = 0
	lh = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[33])))
	an = Fn1534(m, li, bx, bx)
	a = m.M
	if an == 0 {
		o = 16
		p = 1
		goto c
	}
	dB = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[1])))
	lk = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[32])))
	ll = m.Env.PyDict_SetItem(m, lj, lk, an)
	a = m.M
	if !(0 <= ll) {
		k = 16
		l = an
		n = bx
		goto b
	}
	dC = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dC {
		goto B
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dD
	if dD != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
B:
	dE = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = lm
	ln = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[32])))
	N = Fn1534(m, ln, c+48, 1)
	a = m.M
	if N == 0 {
		o = 18
		p = 1
		goto c
	}
	dF = 18
	lo = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[34])))
	ao = Fn1535(m, N, dG)
	a = m.M
	if ao == 0 {
		k = dF
		l = N
		n = bx
		goto b
	}
	dH = 0
	lp = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[1])))
	lr = m.Env.PyDict_SetItem(m, lq, dG, ao)
	a = m.M
	if !(dH <= lr) {
		e = dF
		i = N
		f = ao
		g = dH
		h = 0
		goto a
	}
	dI = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dI {
		goto C
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dJ
	if dJ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
C:
	dK = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dK {
		goto D
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dL
	if dL != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
D:
	dM = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ls
	lt = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[36])))
	O = Fn1534(m, lt, c+48, 1)
	a = m.M
	if O == 0 {
		o = 19
		p = 1
		goto c
	}
	dN = 19
	lu = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[35])))
	ap = Fn1535(m, O, dO)
	a = m.M
	if ap == 0 {
		w = dN
		x = O
		goto f
	}
	dP = 0
	lv = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[1])))
	lx = m.Env.PyDict_SetItem(m, lw, dO, ap)
	a = m.M
	if dP <= lx {
		goto bt
	}
	e = dN
	i = O
	f = ap
	g = dP
	h = 0
	goto a
f:
	k = w
	l = x
	n = 0
	goto b
bt:
	dQ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dQ {
		goto E
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dR
	if dR != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
E:
	dS = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dS {
		goto F
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dT
	if dT != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
F:
	b1 = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[1])))
	lz = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[37])))
	lA = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[7])))
	lB = m.Env.PyDict_SetItem(m, ly, lz, lA)
	a = m.M
	if !(0 <= lB) {
		o = 23
		p = 1
		goto c
	}
	b2 = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[1])))
	lD = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[38])))
	lE = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[8])))
	lF = m.Env.PyDict_SetItem(m, lC, lD, lE)
	a = m.M
	if !(0 <= lF) {
		o = 24
		p = 1
		goto c
	}
	b3 = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[1])))
	lH = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[39])))
	lI = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[9])))
	lJ = m.Env.PyDict_SetItem(m, lG, lH, lI)
	a = m.M
	if !(0 <= lJ) {
		o = 25
		p = 1
		goto c
	}
	b4 = m.G1
	lK = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[1])))
	lL = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[40])))
	lM = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[10])))
	lN = m.Env.PyDict_SetItem(m, lK, lL, lM)
	a = m.M
	if !(0 <= lN) {
		o = 28
		p = 1
		goto c
	}
	b5 = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[1])))
	lP = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[41])))
	lQ = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[42])))
	lR = m.Env.PyDict_SetItem(m, lO, lP, lQ)
	a = m.M
	if !(0 <= lR) {
		o = 30
		p = 1
		goto c
	}
	b6 = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[1])))
	lT = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[43])))
	lU = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[44])))
	lV = m.Env.PyDict_SetItem(m, lS, lT, lU)
	a = m.M
	if !(0 <= lV) {
		o = 31
		p = 1
		goto c
	}
	b7 = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[1])))
	lX = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[45])))
	lY = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[46])))
	lZ = m.Env.PyDict_SetItem(m, lW, lX, lY)
	a = m.M
	if !(0 <= lZ) {
		o = 32
		p = 1
		goto c
	}
	d = m.Env.X_PyDict_NewPresized(m, int32(19))
	a = m.M
	if d == 0 {
		o = 38
		p = 1
		goto c
	}
	r = 38
	by = 0
	l1 = m.G1
	l2 = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[37])))
	P = Fn1536(m, l2)
	a = m.M
	if P == by {
		jH = by
		goto G
	}
	l3 = m.G1
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[37])))
	aq = Fn1536(m, l4)
	a = m.M
	if aq != 0 {
		goto bu
	}
	e = r
	i = d
	f = P
	g = 0
	h = by
	goto a
G:
	jI = 0
	e = r
	i = d
	f = jI
	g = jI
	h = jH
	goto a
bu:
	l5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = l5
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aq
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = P
	ar = m.Env.PyTuple_FromArray(m, c+48, int32(3))
	a = m.M
	if ar == 0 {
		e = r
		i = d
		f = P
		g = aq
		h = by
		goto a
	}
	dU = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dU {
		goto H
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dV
	if dV != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
H:
	dW = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dW {
		goto I
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dX
	if dX != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
I:
	dY = 0
	l6 = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[47])))
	l8 = m.Env.PyDict_SetItem(m, d, l7, ar)
	a = m.M
	if !(dY <= l8) {
		e = r
		i = d
		f = dY
		g = 0
		h = ar
		goto a
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dZ {
		goto J
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = d0
	if d0 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
J:
	b8 = 0
	l9 = m.G1
	ma = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[37])))
	Q = Fn1536(m, ma)
	a = m.M
	if Q == 0 {
		d1 = 0
		e = 39
		i = d
		f = b8
		g = d1
		h = d1
		goto a
	}
	mb = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[37])))
	as = Fn1536(m, mc)
	a = m.M
	if as == 0 {
		e = 39
		i = d
		f = b8
		g = 0
		h = Q
		goto a
	}
	md = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = md
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = as
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = Q
	at = m.Env.PyTuple_FromArray(m, c+48, int32(3))
	a = m.M
	if at == 0 {
		e = 39
		i = d
		f = b8
		g = as
		h = Q
		goto a
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < d2 {
		goto K
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = d3
	if d3 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
K:
	d4 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < d4 {
		goto L
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = d5
	if d5 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
L:
	d6 = 0
	me = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[48])))
	mg = m.Env.PyDict_SetItem(m, d, mf, at)
	a = m.M
	if !(d6 <= mg) {
		e = r
		i = d
		f = at
		g = d6
		h = 0
		goto a
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < d7 {
		goto M
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = d8
	if d8 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
M:
	d9 = 0
	mh = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[37])))
	R = Fn1536(m, mi)
	a = m.M
	if R != 0 {
		goto bv
	}
	ea = 0
bw:
	e = 40
	i = d
	f = ea
	g = 0
	h = d9
	goto a
bx:
	ml = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ml
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = au
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = R
	av = m.Env.PyTuple_FromArray(m, c+48, int32(3))
	a = m.M
	if av != 0 {
		goto by
	}
	e = 40
	i = d
	f = R
	g = au
	h = d9
	goto a
bv:
	mj = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[37])))
	au = Fn1536(m, mk)
	a = m.M
	if au != 0 {
		goto bx
	}
	ea = R
	goto bw
by:
	eb = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eb {
		goto N
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ec
	if ec != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
N:
	ed = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ed {
		goto O
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ee
	if ee != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
O:
	ef = 0
	mm = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[49])))
	mo = m.Env.PyDict_SetItem(m, d, mn, av)
	a = m.M
	if !(ef <= mo) {
		e = r
		i = d
		f = ef
		g = 0
		h = av
		goto a
	}
	eg = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eg {
		goto P
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = eh
	if eh != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
P:
	b9 = 0
	mp = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[37])))
	S = Fn1536(m, mq)
	a = m.M
	if S == 0 {
		ei = 0
		e = 41
		i = d
		f = b9
		g = ei
		h = ei
		goto a
	}
	mr = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[37])))
	aw = Fn1536(m, ms)
	a = m.M
	if aw == 0 {
		e = 41
		i = d
		f = b9
		g = 0
		h = S
		goto a
	}
	mt = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = mt
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aw
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = S
	ax = m.Env.PyTuple_FromArray(m, c+48, int32(3))
	a = m.M
	if ax == 0 {
		e = 41
		i = d
		f = b9
		g = aw
		h = S
		goto a
	}
	ej = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ej {
		goto Q
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ek
	if ek != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
Q:
	el = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < el {
		goto R
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = em
	if em != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
R:
	en = 0
	mu = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[50])))
	mw = m.Env.PyDict_SetItem(m, d, mv, ax)
	a = m.M
	if !(en <= mw) {
		e = r
		i = d
		f = ax
		g = en
		h = 0
		goto a
	}
	eo = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eo {
		goto S
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ep
	if ep != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
S:
	eq = 0
	mx = m.G1
	my = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[37])))
	T = Fn1536(m, my)
	a = m.M
	if T != 0 {
		goto bz
	}
	er = 0
bA:
	e = 46
	i = d
	f = er
	g = 0
	h = eq
	goto a
bB:
	mB = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = mB
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ay
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = T
	az = m.Env.PyTuple_FromArray(m, c+48, int32(3))
	a = m.M
	if az != 0 {
		goto bC
	}
	e = 46
	i = d
	f = T
	g = ay
	h = eq
	goto a
bz:
	mz = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[37])))
	ay = Fn1536(m, mA)
	a = m.M
	if ay != 0 {
		goto bB
	}
	er = T
	goto bA
bC:
	es = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < es {
		goto T
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = et
	if et != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
T:
	eu = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eu {
		goto U
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ev
	if ev != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
U:
	ew = 0
	mC = m.G1
	mD = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[51])))
	mE = m.Env.PyDict_SetItem(m, d, mD, az)
	a = m.M
	if !(ew <= mE) {
		e = r
		i = d
		f = ew
		g = 0
		h = az
		goto a
	}
	ex = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ex {
		goto V
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ey
	if ey != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
V:
	ca = 0
	mF = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[37])))
	U = Fn1536(m, mG)
	a = m.M
	if U == 0 {
		ez = 0
		e = 47
		i = d
		f = ca
		g = ez
		h = ez
		goto a
	}
	mH = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[37])))
	aA = Fn1536(m, mI)
	a = m.M
	if aA == 0 {
		e = 47
		i = d
		f = ca
		g = 0
		h = U
		goto a
	}
	mJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = mJ
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aA
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = U
	aB = m.Env.PyTuple_FromArray(m, c+48, int32(3))
	a = m.M
	if aB == 0 {
		e = 47
		i = d
		f = ca
		g = aA
		h = U
		goto a
	}
	eA = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eA {
		goto W
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eB
	if eB != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
W:
	eC = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eC {
		goto X
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eD
	if eD != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
X:
	eE = 0
	mK = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[52])))
	mM = m.Env.PyDict_SetItem(m, d, mL, aB)
	a = m.M
	if !(eE <= mM) {
		e = r
		i = d
		f = aB
		g = eE
		h = 0
		goto a
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < eF {
		goto Y
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eG
	if eG != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
Y:
	eH = 0
	mN = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[37])))
	V = Fn1536(m, mO)
	a = m.M
	if V != 0 {
		goto bD
	}
	eI = 0
bE:
	e = 49
	i = d
	f = eI
	g = 0
	h = eH
	goto a
bF:
	mR = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = mR
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aC
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = V
	aD = m.Env.PyTuple_FromArray(m, c+48, int32(3))
	a = m.M
	if aD != 0 {
		goto bG
	}
	e = 49
	i = d
	f = V
	g = aC
	h = eH
	goto a
bD:
	mP = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[37])))
	aC = Fn1536(m, mQ)
	a = m.M
	if aC != 0 {
		goto bF
	}
	eI = V
	goto bE
bG:
	eJ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eJ {
		goto Z
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eK
	if eK != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
Z:
	eL = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eL {
		goto aa
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eM
	if eM != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aa:
	eN = 0
	mS = m.G1
	mT = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[53])))
	mU = m.Env.PyDict_SetItem(m, d, mT, aD)
	a = m.M
	if !(eN <= mU) {
		e = r
		i = d
		f = eN
		g = 0
		h = aD
		goto a
	}
	eO = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eO {
		goto ab
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eP
	if eP != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ab:
	cb = 0
	mV = m.G1
	mW = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[37])))
	W = Fn1536(m, mW)
	a = m.M
	if W == 0 {
		eQ = 0
		e = 50
		i = d
		f = cb
		g = eQ
		h = eQ
		goto a
	}
	mX = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[37])))
	aE = Fn1536(m, mY)
	a = m.M
	if aE == 0 {
		e = 50
		i = d
		f = cb
		g = 0
		h = W
		goto a
	}
	mZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = mZ
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aE
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = W
	aF = m.Env.PyTuple_FromArray(m, c+48, int32(3))
	a = m.M
	if aF == 0 {
		e = 50
		i = d
		f = cb
		g = aE
		h = W
		goto a
	}
	eR = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eR {
		goto ac
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eS
	if eS != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ac:
	eT = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eT {
		goto ad
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = eU
	if eU != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
ad:
	eV = 0
	m0 = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[54])))
	m2 = m.Env.PyDict_SetItem(m, d, m1, aF)
	a = m.M
	if !(eV <= m2) {
		e = r
		i = d
		f = aF
		g = eV
		h = 0
		goto a
	}
	eW = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eW {
		goto ae
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eX
	if eX != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
ae:
	eY = 0
	m3 = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[37])))
	X = Fn1536(m, m4)
	a = m.M
	if X != 0 {
		goto bH
	}
	eZ = 0
bI:
	e = 51
	i = d
	f = eZ
	g = 0
	h = eY
	goto a
bJ:
	m7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = m7
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aG
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = X
	aH = m.Env.PyTuple_FromArray(m, c+48, int32(3))
	a = m.M
	if aH != 0 {
		goto bK
	}
	e = 51
	i = d
	f = X
	g = aG
	h = eY
	goto a
bH:
	m5 = m.G1
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[37])))
	aG = Fn1536(m, m6)
	a = m.M
	if aG != 0 {
		goto bJ
	}
	eZ = X
	goto bI
bK:
	e0 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < e0 {
		goto af
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = e1
	if e1 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
af:
	e2 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < e2 {
		goto ag
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = e3
	if e3 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ag:
	e4 = 0
	m8 = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[55])))
	na = m.Env.PyDict_SetItem(m, d, m9, aH)
	a = m.M
	if !(e4 <= na) {
		e = r
		i = d
		f = e4
		g = 0
		h = aH
		goto a
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < e5 {
		goto ah
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = e6
	if e6 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ah:
	cc = 0
	nb = m.G1
	nc = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[37])))
	Y = Fn1536(m, nc)
	a = m.M
	if Y == 0 {
		e7 = 0
		e = 52
		i = d
		f = cc
		g = e7
		h = e7
		goto a
	}
	nd = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[37])))
	aI = Fn1536(m, ne)
	a = m.M
	if aI == 0 {
		e = 52
		i = d
		f = cc
		g = 0
		h = Y
		goto a
	}
	nf = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = nf
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aI
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = Y
	aJ = m.Env.PyTuple_FromArray(m, c+48, int32(3))
	a = m.M
	if aJ == 0 {
		e = 52
		i = d
		f = cc
		g = aI
		h = Y
		goto a
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < e8 {
		goto ai
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = e9
	if e9 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ai:
	fa = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fa {
		goto aj
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fb
	if fb != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aj:
	fc = 0
	ng = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[56])))
	ni = m.Env.PyDict_SetItem(m, d, nh, aJ)
	a = m.M
	if !(fc <= ni) {
		e = r
		i = d
		f = aJ
		g = fc
		h = 0
		goto a
	}
	fd = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fd {
		goto ak
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fe
	if fe != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ak:
	ff = 0
	nj = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[37])))
	Z = Fn1536(m, nk)
	a = m.M
	if Z != 0 {
		goto bL
	}
	fg = 0
bM:
	e = 53
	i = d
	f = fg
	g = 0
	h = ff
	goto a
bN:
	nn = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = nn
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aK
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = Z
	aL = m.Env.PyTuple_FromArray(m, c+48, int32(3))
	a = m.M
	if aL != 0 {
		goto bO
	}
	e = 53
	i = d
	f = Z
	g = aK
	h = ff
	goto a
bL:
	nl = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[37])))
	aK = Fn1536(m, nm)
	a = m.M
	if aK != 0 {
		goto bN
	}
	fg = Z
	goto bM
bO:
	fh = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fh {
		goto al
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fi
	if fi != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
al:
	fj = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fj {
		goto am
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fk
	if fk != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
am:
	fl = 0
	no = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[57])))
	nq = m.Env.PyDict_SetItem(m, d, np, aL)
	a = m.M
	if !(fl <= nq) {
		e = r
		i = d
		f = fl
		g = 0
		h = aL
		goto a
	}
	fm = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fm {
		goto an
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fn
	if fn != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
an:
	cd = 0
	nr = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[37])))
	aa = Fn1536(m, ns)
	a = m.M
	if aa == 0 {
		fo = 0
		e = 54
		i = d
		f = cd
		g = fo
		h = fo
		goto a
	}
	nt = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[37])))
	aM = Fn1536(m, nu)
	a = m.M
	if aM == 0 {
		e = 54
		i = d
		f = cd
		g = 0
		h = aa
		goto a
	}
	nv = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = nv
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aM
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aa
	aN = m.Env.PyTuple_FromArray(m, c+48, int32(3))
	a = m.M
	if aN == 0 {
		e = 54
		i = d
		f = cd
		g = aM
		h = aa
		goto a
	}
	fp = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fp {
		goto ao
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fq
	if fq != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ao:
	fr = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fr {
		goto ap
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fs
	if fs != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ap:
	ft = 0
	nw = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[58])))
	ny = m.Env.PyDict_SetItem(m, d, nx, aN)
	a = m.M
	if !(ft <= ny) {
		e = r
		i = d
		f = aN
		g = ft
		h = 0
		goto a
	}
	fu = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fu {
		goto aq
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fv
	if fv != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aq:
	bz = 0
	fw = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[42])))
	nA = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[59])))
	nB = m.Env.PyDict_SetItem(m, d, nz, nA)
	a = m.M
	if nB < bz {
		jH = bz
		goto G
	}
	nC = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[38])))
	ab = Fn1536(m, nD)
	a = m.M
	if ab != 0 {
		goto bP
	}
	fx = 0
bQ:
	e = 56
	i = d
	f = fx
	g = 0
	h = bz
	goto a
bR:
	nG = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = nG
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aO
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ab
	aP = m.Env.PyTuple_FromArray(m, c+48, int32(3))
	a = m.M
	if aP != 0 {
		goto bS
	}
	e = 56
	i = d
	f = ab
	g = aO
	h = bz
	goto a
bP:
	nE = m.G1
	nF = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[38])))
	aO = Fn1536(m, nF)
	a = m.M
	if aO != 0 {
		goto bR
	}
	fx = ab
	goto bQ
bS:
	fy = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fy {
		goto ar
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fz
	if fz != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ar:
	fA = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fA {
		goto as
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fB
	if fB != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
as:
	fC = 0
	nH = m.G1
	nI = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[60])))
	nJ = m.Env.PyDict_SetItem(m, d, nI, aP)
	a = m.M
	if !(fC <= nJ) {
		e = r
		i = d
		f = fC
		g = 0
		h = aP
		goto a
	}
	fD = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fD {
		goto at
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fE
	if fE != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
at:
	ce = 0
	nK = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[38])))
	ac = Fn1536(m, nL)
	a = m.M
	if ac == 0 {
		fF = 0
		e = 57
		i = d
		f = ce
		g = fF
		h = fF
		goto a
	}
	nM = m.G1
	nN = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[38])))
	aQ = Fn1536(m, nN)
	a = m.M
	if aQ == 0 {
		e = 57
		i = d
		f = ce
		g = 0
		h = ac
		goto a
	}
	nO = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = nO
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aQ
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ac
	aR = m.Env.PyTuple_FromArray(m, c+48, int32(3))
	a = m.M
	if aR == 0 {
		e = 57
		i = d
		f = ce
		g = aQ
		h = ac
		goto a
	}
	fG = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fG {
		goto au
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fH
	if fH != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
au:
	fI = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fI {
		goto av
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fJ
	if fJ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
av:
	fK = 0
	nP = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[61])))
	nR = m.Env.PyDict_SetItem(m, d, nQ, aR)
	a = m.M
	if !(fK <= nR) {
		e = r
		i = d
		f = aR
		g = fK
		h = 0
		goto a
	}
	fL = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fL {
		goto aw
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fM
	if fM != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aw:
	nS = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[38])))
	aS = Fn1536(m, nT)
	a = m.M
	if aS != 0 {
		goto bT
	}
	fN = 0
bU:
	e = 58
	i = d
	f = fN
	g = 0
	h = 0
	goto a
bV:
	fO = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fO {
		goto ax
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fP
	if fP != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ax:
	fQ = 0
	nX = m.G1
	nY = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[62])))
	nZ = m.Env.PyDict_SetItem(m, d, nY, aT)
	a = m.M
	if fQ <= nZ {
		goto bW
	}
	e = r
	i = d
	f = fQ
	g = aT
	h = 0
	goto a
bT:
	nU = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = nU
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aS
	nV = m.G1
	nW = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = nW
	aT = m.Env.PyTuple_FromArray(m, c+48, int32(3))
	a = m.M
	if aT != 0 {
		goto bV
	}
	fN = aS
	goto bU
bW:
	fR = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fR {
		goto ay
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fS
	if fS != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
ay:
	n0 = m.G1
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[38])))
	aU = Fn1536(m, n1)
	a = m.M
	if aU != 0 {
		goto bX
	}
	fT = 0
bY:
	e = 59
	i = d
	f = 0
	g = fT
	h = 0
	goto a
bZ:
	fU = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fU {
		goto az
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fV
	if fV != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
az:
	fW = 0
	n5 = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[64])))
	n7 = m.Env.PyDict_SetItem(m, d, n6, aV)
	a = m.M
	if fW <= n7 {
		goto b0
	}
	e = r
	i = d
	f = aV
	g = fW
	h = 0
	goto a
bX:
	n2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = n2
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aU
	n3 = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = n4
	aV = m.Env.PyTuple_FromArray(m, c+48, int32(3))
	a = m.M
	if aV != 0 {
		goto bZ
	}
	fT = aU
	goto bY
b0:
	fX = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fX {
		goto aA
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fY
	if fY != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aA:
	n8 = m.G1
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[38])))
	aW = Fn1536(m, n9)
	a = m.M
	if aW != 0 {
		goto b1
	}
	f0 = 0
b2:
	e = 60
	i = d
	f = f0
	g = 0
	h = 0
	goto a
b3:
	f1 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < f1 {
		goto aB
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = f2
	if f2 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aB:
	f3 = 0
	oa = m.G1
	ob = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[63])))
	oc = m.Env.PyDict_SetItem(m, d, ob, aX)
	a = m.M
	if f3 <= oc {
		goto b4
	}
	e = r
	i = d
	f = f3
	g = aX
	h = 0
	goto a
b1:
	fZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = fZ
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = fZ
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aW
	aX = m.Env.PyTuple_FromArray(m, c+48, int32(3))
	a = m.M
	if aX != 0 {
		goto b3
	}
	f0 = aW
	goto b2
b4:
	f4 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < f4 {
		goto aC
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = f5
	if f5 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aC:
	cf = 0
	od = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[38])))
	ad = Fn1536(m, oe)
	a = m.M
	if ad == 0 {
		f6 = 0
		e = 61
		i = d
		f = f6
		g = f6
		h = cf
		goto a
	}
	of = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[38])))
	aY = Fn1536(m, og)
	a = m.M
	if aY == 0 {
		e = 61
		i = d
		f = 0
		g = ad
		h = cf
		goto a
	}
	oh = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = oh
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aY
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ad
	aZ = m.Env.PyTuple_FromArray(m, c+48, int32(3))
	a = m.M
	if aZ == 0 {
		e = 61
		i = d
		f = aY
		g = ad
		h = cf
		goto a
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < f7 {
		goto aD
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = f8
	if f8 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aD:
	f9 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < f9 {
		goto aE
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = ga
	if ga != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aE:
	gb = 0
	oi = m.G1
	oj = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[65])))
	ok = m.Env.PyDict_SetItem(m, d, oj, aZ)
	a = m.M
	if !(gb <= ok) {
		e = r
		i = d
		f = gb
		g = 0
		h = aZ
		goto a
	}
	gc = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < gc {
		goto aF
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gd
	if gd != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aF:
	ge = 0
	gf = m.G1
	ol = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[1])))
	om = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[66])))
	on = m.Env.PyDict_SetItem(m, ol, om, d)
	a = m.M
	if !(ge <= on) {
		k = 36
		l = d
		n = ge
		goto b
	}
	gg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gg {
		goto aG
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gh
	if gh != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aG:
	b = m.Env.X_PyDict_NewPresized(m, int32(57))
	a = m.M
	if b == 0 {
		o = 66
		p = 1
		goto c
	}
	gi = 0
	q = 66
	gj = m.G1
	oo = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[67])))
	op = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[42])))
	oq = m.Env.PyDict_SetItem(m, b, oo, op)
	a = m.M
	if oq < gi {
		k = q
		l = b
		n = gi
		goto b
	}
	gk = 0
	gl = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[68])))
	os = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[69])))
	ot = m.Env.PyDict_SetItem(m, b, or, os)
	a = m.M
	if ot < gk {
		k = q
		l = b
		n = gk
		goto b
	}
	gm = 0
	gn = m.G1
	ou = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[70])))
	ov = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[71])))
	ow = m.Env.PyDict_SetItem(m, b, ou, ov)
	a = m.M
	if ow < gm {
		k = q
		l = b
		n = gm
		goto b
	}
	gp = 0
	gq = m.G1
	ox = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[72])))
	oy = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[73])))
	oz = m.Env.PyDict_SetItem(m, b, ox, oy)
	a = m.M
	if oz < gp {
		k = q
		l = b
		n = gp
		goto b
	}
	gr = 0
	gs = m.G1
	oA = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[74])))
	oB = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[75])))
	oC = m.Env.PyDict_SetItem(m, b, oA, oB)
	a = m.M
	if oC < gr {
		k = q
		l = b
		n = gr
		goto b
	}
	gt = 0
	gu = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[76])))
	oE = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[77])))
	oF = m.Env.PyDict_SetItem(m, b, oD, oE)
	a = m.M
	if oF < gt {
		k = q
		l = b
		n = gt
		goto b
	}
	gv = 0
	gw = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[78])))
	oH = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[79])))
	oI = m.Env.PyDict_SetItem(m, b, oG, oH)
	a = m.M
	if oI < gv {
		k = q
		l = b
		n = gv
		goto b
	}
	gx = 0
	gy = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[80])))
	oK = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[57])))
	oL = m.Env.PyDict_SetItem(m, b, oJ, oK)
	a = m.M
	if oL < gx {
		k = q
		l = b
		n = gx
		goto b
	}
	gz = 0
	gA = m.G1
	oM = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[81])))
	oN = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[82])))
	oO = m.Env.PyDict_SetItem(m, b, oM, oN)
	a = m.M
	if oO < gz {
		k = q
		l = b
		n = gz
		goto b
	}
	gB = 0
	gC = m.G1
	oP = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[83])))
	oQ = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[84])))
	oR = m.Env.PyDict_SetItem(m, b, oP, oQ)
	a = m.M
	if oR < gB {
		k = q
		l = b
		n = gB
		goto b
	}
	gD = 0
	gE = m.G1
	oS = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[85])))
	oT = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[86])))
	oU = m.Env.PyDict_SetItem(m, b, oS, oT)
	a = m.M
	if oU < gD {
		k = q
		l = b
		n = gD
		goto b
	}
	gF = 0
	gG = m.G1
	oV = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[87])))
	oW = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[88])))
	oX = m.Env.PyDict_SetItem(m, b, oV, oW)
	a = m.M
	if oX < gF {
		k = q
		l = b
		n = gF
		goto b
	}
	gH = 0
	gI = m.G1
	oY = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[89])))
	oZ = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[90])))
	o0 = m.Env.PyDict_SetItem(m, b, oY, oZ)
	a = m.M
	if o0 < gH {
		k = q
		l = b
		n = gH
		goto b
	}
	gJ = 0
	gK = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[91])))
	o2 = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[92])))
	o3 = m.Env.PyDict_SetItem(m, b, o1, o2)
	a = m.M
	if o3 < gJ {
		k = q
		l = b
		n = gJ
		goto b
	}
	gL = 0
	gM = m.G1
	o4 = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[93])))
	o5 = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[94])))
	o6 = m.Env.PyDict_SetItem(m, b, o4, o5)
	a = m.M
	if o6 < gL {
		k = q
		l = b
		n = gL
		goto b
	}
	gN = 0
	gO = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[95])))
	o8 = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[96])))
	o9 = m.Env.PyDict_SetItem(m, b, o7, o8)
	a = m.M
	if o9 < gN {
		k = q
		l = b
		n = gN
		goto b
	}
	gP = 0
	gQ = m.G1
	pa = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[97])))
	pb = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[98])))
	pc = m.Env.PyDict_SetItem(m, b, pa, pb)
	a = m.M
	if pc < gP {
		k = q
		l = b
		n = gP
		goto b
	}
	gR = 0
	gS = m.G1
	pd = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[99])))
	pe = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[100])))
	pf = m.Env.PyDict_SetItem(m, b, pd, pe)
	a = m.M
	if pf < gR {
		k = q
		l = b
		n = gR
		goto b
	}
	gT = 0
	gU = m.G1
	pg = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[101])))
	ph = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[102])))
	pi = m.Env.PyDict_SetItem(m, b, pg, ph)
	a = m.M
	if pi < gT {
		k = q
		l = b
		n = gT
		goto b
	}
	gV = 0
	gW = m.G1
	pj = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[103])))
	pk = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[104])))
	pl = m.Env.PyDict_SetItem(m, b, pj, pk)
	a = m.M
	if pl < gV {
		k = q
		l = b
		n = gV
		goto b
	}
	gX = 0
	gY = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[105])))
	pn = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[106])))
	po = m.Env.PyDict_SetItem(m, b, pm, pn)
	a = m.M
	if po < gX {
		k = q
		l = b
		n = gX
		goto b
	}
	gZ = 0
	g0 = m.G1
	pp = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[107])))
	pq = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[108])))
	pr = m.Env.PyDict_SetItem(m, b, pp, pq)
	a = m.M
	if pr < gZ {
		k = q
		l = b
		n = gZ
		goto b
	}
	g1 = 0
	g2 = m.G1
	ps = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[109])))
	pt = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[110])))
	pu = m.Env.PyDict_SetItem(m, b, ps, pt)
	a = m.M
	if pu < g1 {
		k = q
		l = b
		n = g1
		goto b
	}
	g3 = 0
	g4 = m.G1
	pv = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[111])))
	pw = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[112])))
	px = m.Env.PyDict_SetItem(m, b, pv, pw)
	a = m.M
	if px < g3 {
		k = q
		l = b
		n = g3
		goto b
	}
	g5 = 0
	g6 = m.G1
	py = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[113])))
	pz = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[114])))
	pA = m.Env.PyDict_SetItem(m, b, py, pz)
	a = m.M
	if pA < g5 {
		k = q
		l = b
		n = g5
		goto b
	}
	g7 = 0
	g8 = m.G1
	pB = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[115])))
	pC = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[116])))
	pD = m.Env.PyDict_SetItem(m, b, pB, pC)
	a = m.M
	if pD < g7 {
		k = q
		l = b
		n = g7
		goto b
	}
	g9 = 0
	ha = m.G1
	pE = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[117])))
	pF = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[118])))
	pG = m.Env.PyDict_SetItem(m, b, pE, pF)
	a = m.M
	if pG < g9 {
		k = q
		l = b
		n = g9
		goto b
	}
	hb = 0
	hc = m.G1
	pH = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[119])))
	pI = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[120])))
	pJ = m.Env.PyDict_SetItem(m, b, pH, pI)
	a = m.M
	if pJ < hb {
		k = q
		l = b
		n = hb
		goto b
	}
	hd = 0
	he = m.G1
	pK = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[121])))
	pL = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[122])))
	pM = m.Env.PyDict_SetItem(m, b, pK, pL)
	a = m.M
	if pM < hd {
		k = q
		l = b
		n = hd
		goto b
	}
	hf = 0
	hg = m.G1
	pN = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[123])))
	pO = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[124])))
	pP = m.Env.PyDict_SetItem(m, b, pN, pO)
	a = m.M
	if pP < hf {
		k = q
		l = b
		n = hf
		goto b
	}
	hh = 0
	hi = m.G1
	pQ = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[125])))
	pR = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[126])))
	pS = m.Env.PyDict_SetItem(m, b, pQ, pR)
	a = m.M
	if pS < hh {
		k = q
		l = b
		n = hh
		goto b
	}
	hj = 0
	hk = m.G1
	pT = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[127])))
	pU = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[128])))
	pV = m.Env.PyDict_SetItem(m, b, pT, pU)
	a = m.M
	if pV < hj {
		k = q
		l = b
		n = hj
		goto b
	}
	hl = 0
	hm = m.G1
	pW = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[129])))
	pX = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[130])))
	pY = m.Env.PyDict_SetItem(m, b, pW, pX)
	a = m.M
	if pY < hl {
		k = q
		l = b
		n = hl
		goto b
	}
	hn = 0
	ho = m.G1
	pZ = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[131])))
	p0 = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[62])))
	p1 = m.Env.PyDict_SetItem(m, b, pZ, p0)
	a = m.M
	if p1 < hn {
		s = hn
		goto d
	}
	hp = 0
	hq = m.G1
	p2 = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[132])))
	p3 = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[133])))
	p4 = m.Env.PyDict_SetItem(m, b, p2, p3)
	a = m.M
	if p4 < hp {
		s = hp
		goto d
	}
	hr = 0
	hs = m.G1
	p5 = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[134])))
	p6 = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[135])))
	p7 = m.Env.PyDict_SetItem(m, b, p5, p6)
	a = m.M
	if p7 < hr {
		s = hr
		goto d
	}
	ht = 0
	hu = m.G1
	p8 = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[136])))
	p9 = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[63])))
	qa = m.Env.PyDict_SetItem(m, b, p8, p9)
	a = m.M
	if qa < ht {
		s = ht
		goto d
	}
	hv = 0
	hw = m.G1
	qb = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[137])))
	qc = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[138])))
	qd = m.Env.PyDict_SetItem(m, b, qb, qc)
	a = m.M
	if qd < hv {
		s = hv
		goto d
	}
	hx = 0
	hy = m.G1
	qe = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[139])))
	qf = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[140])))
	qg = m.Env.PyDict_SetItem(m, b, qe, qf)
	a = m.M
	if qg < hx {
		s = hx
		goto d
	}
	hz = 0
	hA = m.G1
	qh = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[141])))
	qi = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[47])))
	qj = m.Env.PyDict_SetItem(m, b, qh, qi)
	a = m.M
	if qj < hz {
		s = hz
		goto d
	}
	hB = 0
	hC = m.G1
	qk = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[142])))
	ql = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[52])))
	qm = m.Env.PyDict_SetItem(m, b, qk, ql)
	a = m.M
	if qm < hB {
		s = hB
		goto d
	}
	hD = 0
	hE = m.G1
	qn = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[143])))
	qo = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[144])))
	qp = m.Env.PyDict_SetItem(m, b, qn, qo)
	a = m.M
	if qp < hD {
		s = hD
		goto d
	}
	hF = 0
	hG = m.G1
	qq = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[145])))
	qr = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[53])))
	qs = m.Env.PyDict_SetItem(m, b, qq, qr)
	a = m.M
	if qs < hF {
		s = hF
		goto d
	}
	hH = 0
	hI = m.G1
	qt = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[146])))
	qu = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[54])))
	qv = m.Env.PyDict_SetItem(m, b, qt, qu)
	a = m.M
	if qv < hH {
		s = hH
		goto d
	}
	hJ = 0
	hK = m.G1
	qw = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[147])))
	qx = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[55])))
	qy = m.Env.PyDict_SetItem(m, b, qw, qx)
	a = m.M
	if qy < hJ {
		s = hJ
		goto d
	}
	hL = 0
	hM = m.G1
	qz = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[148])))
	qA = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[56])))
	qB = m.Env.PyDict_SetItem(m, b, qz, qA)
	a = m.M
	if qB < hL {
		s = hL
		goto d
	}
	hN = 0
	hO = m.G1
	qC = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[149])))
	qD = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[48])))
	qE = m.Env.PyDict_SetItem(m, b, qC, qD)
	a = m.M
	if qE < hN {
		s = hN
		goto d
	}
	hP = 0
	hQ = m.G1
	qF = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[150])))
	qG = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[49])))
	qH = m.Env.PyDict_SetItem(m, b, qF, qG)
	a = m.M
	if qH < hP {
		s = hP
		goto d
	}
	hR = 0
	hS = m.G1
	qI = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[151])))
	qJ = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[50])))
	qK = m.Env.PyDict_SetItem(m, b, qI, qJ)
	a = m.M
	if qK < hR {
		s = hR
		goto d
	}
	hT = 0
	hU = m.G1
	qL = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[152])))
	qM = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[153])))
	qN = m.Env.PyDict_SetItem(m, b, qL, qM)
	a = m.M
	if qN < hT {
		s = hT
		goto d
	}
	hV = 0
	hW = m.G1
	qO = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[154])))
	qP = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[155])))
	qQ = m.Env.PyDict_SetItem(m, b, qO, qP)
	a = m.M
	if qQ < hV {
		s = hV
		goto d
	}
	hX = 0
	hY = m.G1
	qR = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[156])))
	qS = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[157])))
	qT = m.Env.PyDict_SetItem(m, b, qR, qS)
	a = m.M
	if qT < hX {
		s = hX
		goto d
	}
	hZ = 0
	h0 = m.G1
	qU = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[158])))
	qV = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[159])))
	qW = m.Env.PyDict_SetItem(m, b, qU, qV)
	a = m.M
	if qW < hZ {
		bl = hZ
		goto i
	}
	h1 = 0
	h2 = m.G1
	qX = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[160])))
	qY = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[51])))
	qZ = m.Env.PyDict_SetItem(m, b, qX, qY)
	a = m.M
	if qZ < h1 {
		bl = h1
		goto i
	}
	h3 = 0
	h4 = m.G1
	q0 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[161])))
	q1 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[162])))
	q2 = m.Env.PyDict_SetItem(m, b, q0, q1)
	a = m.M
	if q2 < h3 {
		bl = h3
		goto i
	}
	h5 = 0
	h6 = m.G1
	q3 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[163])))
	q4 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[164])))
	q5 = m.Env.PyDict_SetItem(m, b, q3, q4)
	a = m.M
	if q5 < h5 {
		bl = h5
		goto i
	}
	h7 = 0
	h8 = m.G1
	q6 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[165])))
	q7 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[166])))
	q8 = m.Env.PyDict_SetItem(m, b, q6, q7)
	a = m.M
	if q8 < h7 {
		bl = h7
		goto i
	}
	h9 = 0
	ia = m.G1
	q9 = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[1])))
	ra = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[167])))
	rb = m.Env.PyDict_SetItem(m, q9, ra, b)
	a = m.M
	if h9 <= rb {
		goto b5
	}
	k = 65
	l = b
	n = h9
	goto b
d:
	jG = 0
	e = q
	i = b
	f = jG
	g = s
	h = jG
	goto a
i:
	jF = 0
	e = q
	i = b
	f = jF
	g = bl
	h = jF
	goto a
b5:
	ib = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ib {
		goto aH
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ic
	if ic != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
aH:
	z = m.Env.PyDict_New(m)
	a = m.M
	if z == 0 {
		o = 134
		p = 1
		goto c
	}
	id = 0
	rc = m.G1
	rd = *(*int32)(unsafe.Add(a, uint32(rc)+uint32(_consts[42])))
	re = m.G5
	rf = m.Env.PyDict_SetItem(m, z, rd, re)
	a = m.M
	if !(id <= rf) {
		k = 134
		l = z
		n = id
		goto b
	}
	ie = 0
	ig = m.G1
	rg = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[1])))
	rh = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[168])))
	ri = m.Env.PyDict_SetItem(m, rg, rh, z)
	a = m.M
	if !(ie <= ri) {
		k = 130
		l = z
		n = ie
		goto b
	}
	ih = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ih {
		goto aI
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ii
	if ii != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aI:
	a8 = m.G1
	rj = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[26])))
	rk = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[169])))
	rl = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[1])))
	rm = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[170])))
	A = Fn1537(m, a8+724176, rj, rk, rl, rm)
	a = m.M
	if A == 0 {
		o = 139
		p = 1
		goto c
	}
	rn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, A)
	a = m.M
	ro = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(A)+64)) = cg
	ij = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < ij {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = ij + 1
b6:
	ik = 0
	il = m.G1
	rp = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[1])))
	rq = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[26])))
	rr = m.Env.PyDict_SetItem(m, rp, rq, A)
	a = m.M
	if !(ik <= rr) {
		k = 139
		l = A
		n = ik
		goto b
	}
	im = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < im {
		goto aJ
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = in
	if in != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aJ:
	a9 = m.G1
	rs = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[25])))
	rt = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[169])))
	ru = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[1])))
	rv = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[171])))
	ae = Fn1537(m, a9+724192, rs, rt, ru, rv)
	a = m.M
	if ae == 0 {
		o = 167
		p = 1
		goto c
	}
	rw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	io = 0
	ip = m.G1
	rx = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[1])))
	ry = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[25])))
	rz = m.Env.PyDict_SetItem(m, rx, ry, ae)
	a = m.M
	if !(io <= rz) {
		k = 167
		l = ae
		n = io
		goto b
	}
	iq = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < iq {
		goto aK
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ir
	if ir != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aK:
	ba = m.G1
	rA = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[172])))
	rB = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[169])))
	rC = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[1])))
	rD = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[173])))
	af = Fn1537(m, ba+724208, rA, rB, rC, rD)
	a = m.M
	if af == 0 {
		o = 176
		p = 1
		goto c
	}
	rE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	is = 0
	it = m.G1
	rF = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[1])))
	rG = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[172])))
	rH = m.Env.PyDict_SetItem(m, rF, rG, af)
	a = m.M
	if !(is <= rH) {
		k = 176
		l = af
		n = is
		goto b
	}
	iu = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < iu {
		goto aL
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = iv
	if iv != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aL:
	bb = m.G1
	rI = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[174])))
	rJ = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[169])))
	rK = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[1])))
	rL = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[175])))
	ag = Fn1537(m, bb+724224, rI, rJ, rK, rL)
	a = m.M
	if ag == 0 {
		o = 188
		p = 1
		goto c
	}
	rM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	ch = 0
	iw = m.G1
	rN = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[1])))
	rO = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[174])))
	rP = m.Env.PyDict_SetItem(m, rN, rO, ag)
	a = m.M
	if !(ch <= rP) {
		k = 188
		l = ag
		n = ch
		goto b
	}
	ix = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ix {
		goto aM
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = iy
	if iy != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aM:
	ci = m.G1
	rQ = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[24])))
	rR = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[169])))
	rS = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[176])))
	j = Fn1538(m, rQ, rR, rS)
	a = m.M
	if j == 0 {
		o = 195
		p = 1
		goto c
	}
	bA = 239
	bc = m.G1
	rT = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[177])))
	rU = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[169])))
	rV = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[1])))
	rW = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[178])))
	u = Fn1537(m, bc+724240, rT, rU, rV, rW)
	a = m.M
	if u == 0 {
		iz = 0
		e = bA
		i = j
		f = ch
		g = iz
		h = iz
		goto a
	}
	rX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, u)
	a = m.M
	cj = 0
	rY = m.G1
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)+uint32(_consts[179])))
	iA = m.Env.PyObject_CallObject(m, rZ, cj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+56)) = iA
	if iA == 0 {
		e = bA
		i = j
		f = 0
		g = cj
		h = u
		goto a
	}
	r0 = m.G1
	r1 = *(*int32)(unsafe.Add(a, uint32(r0)+uint32(_consts[41])))
	iB = Fn1536(m, r1)
	a = m.M
	if iB == 0 {
		e = bA
		i = j
		f = 0
		g = cj
		h = u
		goto a
	}
	r2 = *(*int32)(unsafe.Add(a, uint32(u)+56))
	*(*int32)(unsafe.Add(a, uint32(r2)+8)) = iB
	r3 = m.G2
	*(*int32)(unsafe.Add(a, uint32(u)+72)) = r3 + 739
	r4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	r5 = m.G9
	r6 = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(r6)+uint32(_consts[180])))
	if r4 != r5 {
		goto b7
	}
	r7 = m.Env.PyDict_SetItem(m, j, iC, u)
	a = m.M
	iD = r7
b8:
	iE = 0
	if iE <= iD {
		goto b9
	}
	e = bA
	i = j
	f = 0
	g = iE
	h = u
	goto a
b7:
	r8 = m.Env.PyObject_SetItem(m, j, iC, u)
	a = m.M
	iD = r8
	goto b8
b9:
	iF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < iF {
		goto aN
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = iG
	if iG != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aN:
	iH = 283
	bd = m.G1
	r9 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[181])))
	sa = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[169])))
	sb = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[1])))
	sc = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[182])))
	B = Fn1537(m, bd+724256, r9, sa, sb, sc)
	a = m.M
	if B == 0 {
		w = iH
		x = j
		goto f
	}
	sd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	se = *(*int32)(unsafe.Add(a, uint32(j)+4))
	sf = m.G9
	sg = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[183])))
	if se != sf {
		goto ca
	}
	sh = m.Env.PyDict_SetItem(m, j, iI, B)
	a = m.M
	iJ = sh
cb:
	iK = 0
	if iK <= iJ {
		goto cc
	}
	e = iH
	i = j
	f = 0
	g = iK
	h = B
	goto a
ca:
	si = m.Env.PyObject_SetItem(m, j, iI, B)
	a = m.M
	iJ = si
	goto cb
cc:
	iL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < iL {
		goto aO
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = iM
	if iM != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aO:
	iN = 286
	be = m.G1
	sj = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[184])))
	sk = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[169])))
	sl = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[1])))
	sm = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[185])))
	C = Fn1537(m, be+724272, sj, sk, sl, sm)
	a = m.M
	if C == 0 {
		w = iN
		x = j
		goto f
	}
	sn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, C)
	a = m.M
	so = *(*int32)(unsafe.Add(a, uint32(j)+4))
	sp = m.G9
	sq = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(sq)+uint32(_consts[186])))
	if so != sp {
		goto cd
	}
	sr = m.Env.PyDict_SetItem(m, j, iO, C)
	a = m.M
	iP = sr
ce:
	iQ = 0
	if iQ <= iP {
		goto cf
	}
	e = iN
	i = j
	f = 0
	g = iQ
	h = C
	goto a
cd:
	ss = m.Env.PyObject_SetItem(m, j, iO, C)
	a = m.M
	iP = ss
	goto ce
cf:
	iR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < iR {
		goto aP
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = iS
	if iS != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aP:
	iT = 289
	bf = m.G1
	st = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[187])))
	su = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[169])))
	sv = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[1])))
	sw = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[188])))
	D = Fn1537(m, bf+724288, st, su, sv, sw)
	a = m.M
	if D == 0 {
		w = iT
		x = j
		goto f
	}
	sx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	sy = *(*int32)(unsafe.Add(a, uint32(j)+4))
	sz = m.G9
	sA = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(sA)+uint32(_consts[189])))
	if sy != sz {
		goto cg
	}
	sB = m.Env.PyDict_SetItem(m, j, iU, D)
	a = m.M
	iV = sB
ch:
	iW = 0
	if iW <= iV {
		goto ci
	}
	e = iT
	i = j
	f = 0
	g = iW
	h = D
	goto a
cg:
	sC = m.Env.PyObject_SetItem(m, j, iU, D)
	a = m.M
	iV = sC
	goto ch
ci:
	iX = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < iX {
		goto aQ
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = iY
	if iY != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aQ:
	iZ = 310
	bg = m.G1
	sD = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[190])))
	sE = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[169])))
	sF = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[1])))
	sG = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[191])))
	E = Fn1537(m, bg+724304, sD, sE, sF, sG)
	a = m.M
	if E == 0 {
		w = iZ
		x = j
		goto f
	}
	sH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, E)
	a = m.M
	sI = *(*int32)(unsafe.Add(a, uint32(j)+4))
	sJ = m.G9
	sK = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(sK)+uint32(_consts[192])))
	if sI != sJ {
		goto cj
	}
	sL = m.Env.PyDict_SetItem(m, j, i0, E)
	a = m.M
	i1 = sL
ck:
	i2 = 0
	if i2 <= i1 {
		goto cl
	}
	e = iZ
	i = j
	f = 0
	g = i2
	h = E
	goto a
cj:
	sM = m.Env.PyObject_SetItem(m, j, i0, E)
	a = m.M
	i1 = sM
	goto ck
cl:
	i3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < i3 {
		goto aR
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = i4
	if i4 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aR:
	i5 = 318
	bh = m.G1
	sN = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[193])))
	sO = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[169])))
	sP = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[1])))
	sQ = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[194])))
	F = Fn1537(m, bh+724320, sN, sO, sP, sQ)
	a = m.M
	if F == 0 {
		w = i5
		x = j
		goto f
	}
	sR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, F)
	a = m.M
	sS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	sT = m.G9
	sU = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(sU)+uint32(_consts[195])))
	if sS != sT {
		goto cm
	}
	sV = m.Env.PyDict_SetItem(m, j, i6, F)
	a = m.M
	i7 = sV
cn:
	i8 = 0
	if i8 <= i7 {
		goto co
	}
	e = i5
	i = j
	f = 0
	g = i8
	h = F
	goto a
cm:
	sW = m.Env.PyObject_SetItem(m, j, i6, F)
	a = m.M
	i7 = sW
	goto cn
co:
	i9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < i9 {
		goto aS
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ja
	if ja != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aS:
	jb = 337
	bi = m.G1
	sX = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[196])))
	sY = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[169])))
	sZ = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[1])))
	s0 = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[197])))
	G = Fn1537(m, bi+724336, sX, sY, sZ, s0)
	a = m.M
	if G == 0 {
		w = jb
		x = j
		goto f
	}
	s1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, G)
	a = m.M
	s2 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	s3 = m.G9
	s4 = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(s4)+uint32(_consts[198])))
	if s2 != s3 {
		goto cp
	}
	s5 = m.Env.PyDict_SetItem(m, j, jc, G)
	a = m.M
	jd = s5
cq:
	je = 0
	if je <= jd {
		goto cr
	}
	e = jb
	i = j
	f = 0
	g = je
	h = G
	goto a
cp:
	s6 = m.Env.PyObject_SetItem(m, j, jc, G)
	a = m.M
	jd = s6
	goto cq
cr:
	jf = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < jf {
		goto aT
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = jg
	if jg != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aT:
	jh = 398
	bj = m.G1
	s7 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[199])))
	s8 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[169])))
	s9 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[1])))
	ta = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[200])))
	H = Fn1537(m, bj+724352, s7, s8, s9, ta)
	a = m.M
	if H == 0 {
		w = jh
		x = j
		goto f
	}
	tb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, H)
	a = m.M
	tc = *(*int32)(unsafe.Add(a, uint32(j)+4))
	td = m.G9
	te = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(te)+uint32(_consts[201])))
	if tc != td {
		goto cs
	}
	tf = m.Env.PyDict_SetItem(m, j, ji, H)
	a = m.M
	jj = tf
ct:
	jk = 0
	if jk <= jj {
		goto cu
	}
	e = jh
	i = j
	f = 0
	g = jk
	h = H
	goto a
cs:
	tg = m.Env.PyObject_SetItem(m, j, ji, H)
	a = m.M
	jj = tg
	goto ct
cu:
	jl = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < jl {
		goto aU
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = jm
	if jm != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aU:
	jn = 413
	bk = m.G1
	th = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[202])))
	ti = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[169])))
	tj = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[1])))
	tk = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[203])))
	I = Fn1537(m, bk+724368, th, ti, tj, tk)
	a = m.M
	if I == 0 {
		w = jn
		x = j
		goto f
	}
	tl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, I)
	a = m.M
	tm = *(*int32)(unsafe.Add(a, uint32(j)+4))
	tn = m.G9
	to = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[204])))
	if tm != tn {
		goto cv
	}
	tp = m.Env.PyDict_SetItem(m, j, jo, I)
	a = m.M
	jp = tp
cw:
	jq = 0
	if jq <= jp {
		goto cx
	}
	e = jn
	i = j
	f = 0
	g = jq
	h = I
	goto a
cv:
	tq = m.Env.PyObject_SetItem(m, j, jo, I)
	a = m.M
	jp = tq
	goto cw
cx:
	jr = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < jr {
		goto aV
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = js
	if js != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aV:
	jt = 195
	ju = m.G1
	tr = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[24])))
	ts = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[4])))
	ah = Fn1540(m, tr, ts, j)
	a = m.M
	if ah == 0 {
		w = jt
		x = j
		goto f
	}
	tt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ah)
	a = m.M
	jv = 0
	jw = m.G1
	tu = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[1])))
	tv = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[24])))
	tw = m.Env.PyDict_SetItem(m, tu, tv, ah)
	a = m.M
	if !(jv <= tw) {
		e = jt
		i = j
		f = 0
		g = jv
		h = ah
		goto a
	}
	jx = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < jx {
		goto aW
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = jy
	if jy != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aW:
	jz = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < jz {
		goto aX
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = jA
	if jA != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aX:
	a0 = m.Env.PyDict_New(m)
	a = m.M
	if a0 == 0 {
		goto h
	}
	jB = 0
	jC = m.G1
	tx = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[1])))
	ty = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[205])))
	tz = m.Env.PyDict_SetItem(m, tx, ty, a0)
	a = m.M
	if !(jB <= tz) {
		k = 1
		l = a0
		n = jB
		goto b
	}
	jD = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < jD {
		goto g
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = jE
	if jE != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	goto g
ba:
	tH = m.Env.PyErr_Occurred(m)
	a = m.M
	if tH != 0 {
		goto g
	}
	tI = m.G1
	tJ = m.G3
	tK = *(*int32)(unsafe.Add(a, uint32(tJ)))
	m.Env.PyErr_SetString(m, tK, tI+12608)
	a = m.M
	goto g
a8:
	j1 = 0
	goto a9
}
func Fn6785(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, j8, b, d, j9, ka, c5, kb, kc, kd, c6, c7, ke, bJ, kf, at int32
	var c8, c9, kg, kh, ki, bK, bL, kj, kk, kl, da, db, km, dc, kn, I int32
	var ko, kp, aP, aQ, dd, de, df, dg, af, au, dh, di, bM, ag, dj, dk int32
	var dl, dm, kq, kr, dn, do, ks, dp, kt, ku, dq, kv, aR, dr, kw, kx int32
	var ky, kz, ds, kA, dt, kB, kC, p, du, kD, kE, kF, kG, dv, dw, dx int32
	var dy, dz, dA, dB, kH, bN, kI, av, dC, dD, kJ, kK, kL, bO, dE, dF int32
	var kM, bP, kN, aw, dG, dH, kO, kP, kQ, bQ, aS, kR, kS, ah, bR, dI int32
	var dJ, bS, bT, bU, dK, dL, J, aT, aU, bV, kT, bW, dM, dN, bX, dO int32
	var dP, K, kU, aV, dQ, kV, kW, kX, kY, dR, kZ, dS, k0, k1, bY, dT int32
	var k2, k3, aW, aX, dU, dV, dW, dX, ai, ax, dY, dZ, k4, d0, d1, d2 int32
	var d3, bZ, d4, d5, d6, d7, d8, k5, d9, k6, aY, ea, k7, k8, k9, la int32
	var eb, lb, ec, lc, ld, i, le, lf, lg, lh, ed, ee, ef, eg, eh, li int32
	var ei, b0, lj, ej, lk, ll, aj, ay, lm, ek, ln, el, lo, lp, y, b1 int32
	var em, en, lq, eo, lr, ep, ls, lt, eq, er, lu, lv, lw, lx, es, et int32
	var eu, ev, V, ew, ex, ly, lz, z, ey, ez, b2, eA, eB, eC, b3, lA int32
	var eD, lB, lC, lD, lE, lF, lG, lH, lI, lJ, lK, lL, lM, az, q, lN int32
	var aZ, eE, lO, lP, lQ, lR, eF, lS, eG, lT, lU, r, b4, b5, lV, eH int32
	var lW, lX, lY, lZ, l3, l4, l5, l6, l7, l8, l9, ma, ak, W, b6, eI int32
	var eJ, mb, mc, eK, eL, md, me, eM, eN, eO, eP, eQ, eR, eS, eT, eU int32
	var eV, mf, mg, eW, mh, mi, mj, b7, eX, eY, mk, eZ, b8, ml, e0, mm int32
	var mn, s, e1, e2, e3, mo, mp, e4, e5, b9, e6, e7, e8, mq, ca, e9 int32
	var mr, ms, mt, mu, cb, cc, mv, fa, cd, fb, fc, mw, mx, my, mz, fd int32
	var fe, mA, ce, mB, aA, ff, fg, mC, mD, mE, cf, L, mF, a0, fh, mG int32
	var mH, mI, mJ, fi, mK, fj, mL, mM, X, aB, mN, mO, a1, cg, fk, fl int32
	var fm, fn, aC, Y, fo, fp, fq, mP, N, fr, mQ, fs, ft, fu, fv, fw int32
	var fx, fy, fz, fA, fB, ch, fC, mR, mS, t, ci, mT, mU, mV, A, mW int32
	var mX, a2, cj, fD, fE, fF, fG, aD, ck, fH, fI, cl, aE, fJ, fK, fL int32
	var fM, fN, cm, fO, fP, fQ, mY, mZ, j, cn, m0, fR, m1, m2, m3, m4 int32
	var fS, m5, m6, m7, m8, fT, m9, na, nb, nc, nd, a3, a4, fU, fV, fW int32
	var fX, al, co, fY, fZ, cp, ne, nf, ng, nh, ni, O, nj, f0, nk, f1 int32
	var f2, f3, f4, cq, f5, f6, cr, f7, f8, f9, nl, nm, nn, no, am, h int32
	var np, nq, nr, ga, ns, gb, nt, nu, P, gc, nv, gd, cs, nw, ge, nx int32
	var ny, gf, ct, gg, gh, nz, gi, cu, nA, gj, nB, nC, Q, gk, nD, gl int32
	var cv, nE, gm, nF, nG, gn, gp, gq, gr, a5, gs, gt, gu, a6, gv, gw int32
	var gx, a7, gy, gz, gA, nH, gB, nI, gC, nJ, nK, nL, gD, nM, nN, nO int32
	var nP, an, gE, gF, gG, gH, gI, gJ, cw, k, l, n, gK, a8, gL, gM int32
	var gN, gO, gP, w, aF, a9, gQ, gR, gS, nQ, nR, nS, ba, nT, gT, nU int32
	var nV, nW, gU, nX, nY, nZ, n0, u, gV, gW, cx, gX, gY, gZ, n1, n2 int32
	var n3, n4, n5, cy, g0, g1, n6, n7, n8, n9, cz, bb, g2, g3, g4, bc int32
	var g5, g6, g7, bd, g8, g9, ha, be, oa, hb, bf, bg, hc, hd, he, hf int32
	var hg, hh, bh, hi, ob, oc, od, oe, hj, of, hk, og, oh, v, oi, oj int32
	var ok, ol, hl, hm, hn, ho, hp, hq, om, on, hr, cA, bi, hs, oo, op int32
	var oq, or, ht, os, hu, ot, ou, Z, ao, ov, ow, ap, cB, hv, hw, cC int32
	var cD, hx, hy, aG, bj, bk, ox, oy, aa, hz, oz, cE, hA, hB, hC, hD int32
	var cF, hE, hF, hG, oA, oB, R, oC, oD, cG, cH, hH, hI, hJ, hK, hL int32
	var aH, hM, hN, oE, hO, aI, hP, hQ, hR, hS, oF, cI, oG, oH, oI, bl int32
	var hT, oJ, oK, oL, oM, hU, oN, hV, oO, oP, aq, hW, hX, hY, oQ, oR int32
	var oS, oT, oU, hZ, h0, oV, cJ, oW, bm, h1, h2, oX, oY, oZ, h3, o0 int32
	var bn, h4, o1, o2, o3, o4, h5, o5, h6, o6, o7, ab, ar, cK, o8, o9 int32
	var cL, aJ, h7, h8, cM, cN, cO, h9, ia, B, bo, bp, ib, pa, S, ic int32
	var pb, C, id, ie, ig, ih, ii, ij, cP, ik, il, im, cQ, in, pc, io int32
	var ip, ac, pd, iq, ir, pe, pf, is, e, it, pg, iu, iv, ad, iw, ix int32
	var iy, bq, ph, ae, iz, pi, br, bs, iA, iB, iC, iD, aK, as, iE, iF int32
	var cR, pj, iG, iH, iI, iJ, iK, bt, iL, iM, iN, iO, pk, cS, T, pl int32
	var iP, aL, iQ, bu, iR, pm, iS, cT, cU, pn, bv, iT, po, pp, pq, pr int32
	var iU, ps, iV, pt, pu, f, bw, iW, pv, pw, px, py, iX, pz, iY, pA int32
	var pB, g, pC, pD, pE, pF, pG, pH, pI, iZ, i0, i1, cV, pJ, i2, i3 int32
	var i4, pK, i5, i6, pL, i7, pM, pN, cW, pO, pP, pQ, pR, cX, aM, i8 int32
	var i9, cY, ja, jb, jc, jd, je, jf, cZ, jg, jh, aN, U, ji, jj, jk int32
	var bx, jl, jm, jn, by, jo, jp, jq, pS, jr, pT, js, pU, bz, jt, ju int32
	var c0, D, o, jv, pV, pW, pX, jw, pY, pZ, p0, c1, E, jx, jy, c2 int32
	var jz, jA, jB, p1, p2, p3, p4, p5, c3, jC, jD, p6, p7, p8, p9, c4 int32
	var qa, qb, qc, qd, qe, jE, qf, qg, qh, qi, bA, jF, jG, qj, aO, jH int32
	var jI, qk, ql, jJ, jK, qm, qn, qo, qp, qq, qr, jL, jM, qs, jN, bB int32
	var qt, bC, bD, jO, jP, jQ, jR, bE, jS, jT, F, G, jU, jV, c, bF int32
	var jW, jX, H, bG, jY, jZ, bH, j0, j1, bI, j2, j3, qu, j4, qv, j5 int32
	var j6, j7 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = ky, kX, k9, lQ, mI, m3, m7, nb, od, oq, oL, o3, pq, px
	x = 0
	j8 = m.G0
	b = j8 - 304
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = x
	j9 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch j9 {
	case 0:
		goto bv
	case 1:
		goto bw
	case 2:
		goto bx
	default:
		j5 = x
	}
by:
	m.G0 = b + 304
	return j5
m:
	qv = *(*int32)(unsafe.Add(a, uint32(b)+300))
	j5 = qv
	goto by
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6268(m, l0)
	a = m.M
	goto m
b:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if bG == 0 {
		goto n
	}
	jY = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < jY {
		goto n
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = jZ
	if jZ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
n:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if bH == 0 {
		goto o
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < j0 {
		goto o
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = j1
	if j1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
o:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if bI == 0 {
		goto p
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < j2 {
		goto p
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = j3
	if j3 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
p:
	qu = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if qu == 0 {
		goto j
	}
	Fn6696(m, 0)
	a = m.M
	j4 = m.G1
	Fn6255(m, j4+45924, H, j4+2714)
	a = m.M
	goto j
a:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if bF == 0 {
		H = c
		goto b
	}
	jW = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < jW {
		H = c
		goto b
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = jX
	if jX != 0 {
		H = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
	H = c
	goto b
e:
	jU = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < jU {
		c = G
		goto a
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = jV
	if jV != 0 {
		c = G
		goto a
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	c = G
	goto a
k:
	jN = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bB = *(*int32)(unsafe.Add(a, uint32(jN)))
	qt = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(jN))) = qt
	bC = *(*int32)(unsafe.Add(a, uint32(b)+260))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if bB == 0 {
		goto q
	}
	jO = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < jO {
		goto q
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = jP
	if jP != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
q:
	if bD == 0 {
		goto r
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < jQ {
		goto r
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = jR
	if jR != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
r:
	bE = 875
	if bC == 0 {
		c = bE
		goto a
	}
	jS = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < jS {
		c = bE
		goto a
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = jT
	if jT != 0 {
		c = bE
		goto a
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
	c = bE
	goto a
g:
	jL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = jL
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	if 1073741823 < jM {
		goto j
	}
	qs = m.G5
	*(*int32)(unsafe.Add(a, uint32(qs))) = jM + 1
	goto j
bz:
	qm = *(*int32)(unsafe.Add(a, uint32(b)+292))
	Fn6160(m, qm)
	a = m.M
	qn = *(*int32)(unsafe.Add(a, uint32(b)+284))
	Fn6160(m, qn)
	a = m.M
	qo = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Fn6160(m, qo)
	a = m.M
	qp = *(*int32)(unsafe.Add(a, uint32(b)+260))
	qq = *(*int32)(unsafe.Add(a, uint32(b)+264))
	qr = *(*int32)(unsafe.Add(a, uint32(b)+268))
	Fn6707(m, l1, qp, qq, qr)
	a = m.M
	goto g
s:
	jJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < jJ {
		c = ar
		goto a
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = jK
	if jK != 0 {
		c = ar
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = ar
	goto a
bA:
	qk = m.G4
	ql = *(*int32)(unsafe.Add(a, uint32(qk)))
	m.Env.PyErr_SetObject(m, ql, iv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bA
	jF = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < jF {
		aO = bA
		goto bB
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = jG
	if jG != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bC:
	qj = *(*int32)(unsafe.Add(a, uint32(b)+268))
	aO = qj
bB:
	if aO != 0 {
		goto bD
	}
	c = 894
	goto a
bE:
	qd = m.G1
	qe = m.Env.Py_EnterRecursiveCall(m, qd+14034)
	a = m.M
	if qe != 0 {
		goto Y
	}
	jE = m.T0[js].(func(*base.Module, int32, int32, int32) int32)(m, U, jr, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if jE != 0 {
		bA = jE
		goto t
	}
	qf = m.Env.PyErr_Occurred(m)
	a = m.M
	if qf != 0 {
		goto Y
	}
	qg = m.G1
	qh = m.G24
	qi = *(*int32)(unsafe.Add(a, uint32(qh)))
	m.Env.PyErr_SetString(m, qi, qg+53150)
	a = m.M
Y:
	bA = 0
	goto t
c:
	jv = 0
	Fn6160(m, jv)
	a = m.M
	Fn6160(m, D)
	a = m.M
	pV = *(*int32)(unsafe.Add(a, uint32(b)+292))
	Fn6160(m, pV)
	a = m.M
	pW = *(*int32)(unsafe.Add(a, uint32(b)+288))
	Fn6160(m, pW)
	a = m.M
	pX = *(*int32)(unsafe.Add(a, uint32(b)+284))
	Fn6160(m, pX)
	a = m.M
	jw = m.G1
	Fn6255(m, jw+45732, 895, jw+2714)
	a = m.M
	Fn6697(m, l1, b+292, b+284, b+296)
	a = m.M
	pY = *(*int32)(unsafe.Add(a, uint32(b)+292))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = pY
	pZ = *(*int32)(unsafe.Add(a, uint32(b)+284))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = pZ
	p0 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = p0
	c1 = m.Env.PyTuple_FromArray(m, b+224, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = c1
	if c1 == jv {
		goto u
	}
	E = Fn6295(m, o, c1, 0)
	a = m.M
	jx = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < jx {
		goto Z
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = jy
	if jy != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Z:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	jz = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < jz {
		goto aa
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = jA
	if jA != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
aa:
	jB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = jB
	if E == jB {
		goto u
	}
	p1 = m.G26
	if E == p1 {
		goto ab
	}
	p2 = m.G14
	if E == p2 {
		goto ab
	}
	p3 = m.G5
	if E != p3 {
		goto bF
	}
ab:
	p4 = m.G26
	c3 = base.B2i32(E == p4)
bG:
	jC = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < jC {
		goto ac
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = jD
	if jD != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ac:
	if c3 < 0 {
		goto u
	}
	if c3 != 0 {
		goto bz
	}
	p6 = m.Env.PyThreadState_Get(m)
	a = m.M
	p7 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	p8 = *(*int32)(unsafe.Add(a, uint32(b)+284))
	p9 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Fn6286(m, p6, p7, p8, p9)
	a = m.M
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = c4
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = c4
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = c4
u:
	qa = *(*int32)(unsafe.Add(a, uint32(b)+260))
	qb = *(*int32)(unsafe.Add(a, uint32(b)+264))
	qc = *(*int32)(unsafe.Add(a, uint32(b)+268))
	Fn6707(m, l1, qa, qb, qc)
	a = m.M
	c = 894
	goto a
v:
	D = 0
	o = c0
	goto c
bH:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = cT
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = iS
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = cU
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = e
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bz == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	jt = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < jt {
		goto w
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = ju
	if ju != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto m
ad:
	if aN == 0 {
		goto x
	}
	ji = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ji {
		goto x
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = jj
	if jj != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
x:
	jk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = jk
	bx = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if bx == jk {
		goto y
	}
	jl = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < jl {
		goto y
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = jm
	if jm != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
y:
	jn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = jn
	by = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if by == jn {
		goto z
	}
	jo = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < jo {
		goto z
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = jp
	if jp != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
z:
	jq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = jq
	if U == jq {
		goto g
	}
	pS = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[206])))
	pT = *(*int32)(unsafe.Add(a, uint32(U)+4))
	js = *(*int32)(unsafe.Add(a, uint32(pT)+64))
	if js != 0 {
		goto bE
	}
	pU = m.Env.PyObject_Call(m, U, jr, int32(0))
	a = m.M
	bA = pU
	goto t
f:
	bh = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if bh != 0 {
		goto bI
	}
	hi = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hi + 10986
	ob = m.G43
	oc = *(*int32)(unsafe.Add(a, uint32(ob)))
	od = m.Env.PyErr_Format(m, oc, hi+10539, b+48)
	a = m.M
	c = 886
	goto a
h:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if a9 == 0 {
		goto A
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gQ {
		goto A
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = gR
	if gR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
A:
	gS = m.G1
	Fn6255(m, gS+45732, aF, gS+2714)
	a = m.M
	Fn6697(m, l1, b+284, b+288, b+296)
	a = m.M
	nQ = *(*int32)(unsafe.Add(a, uint32(b)+284))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = nQ
	nR = *(*int32)(unsafe.Add(a, uint32(b)+288))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = nR
	nS = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = nS
	ba = m.Env.PyTuple_FromArray(m, b+224, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ba
	if ba == 0 {
		goto k
	}
	nT = *(*int32)(unsafe.Add(a, uint32(w)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(nT)+64))
	if gT != 0 {
		goto bJ
	}
	nU = m.Env.PyObject_Call(m, w, ba, int32(0))
	a = m.M
	u = nU
ae:
	gV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gV {
		goto af
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gW
	if gW != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
af:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+292))
	gX = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < gX {
		goto ag
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = gY
	if gY != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
ag:
	gZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = gZ
	if u == gZ {
		goto k
	}
	n1 = m.G26
	if u == n1 {
		goto ah
	}
	n2 = m.G14
	if u == n2 {
		goto ah
	}
	n3 = m.G5
	if u != n3 {
		goto bK
	}
ah:
	n4 = m.G26
	cy = base.B2i32(u == n4)
bL:
	g0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < g0 {
		goto ai
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = g1
	if g1 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ai:
	if cy < 0 {
		goto k
	}
	if cy != 0 {
		goto bM
	}
	n6 = m.Env.PyThreadState_Get(m)
	a = m.M
	n7 = *(*int32)(unsafe.Add(a, uint32(b)+284))
	n8 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	n9 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Fn6286(m, n6, n7, n8, n9)
	a = m.M
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cz
	goto k
d:
	gK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = gK
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if a8 == gK {
		goto B
	}
	gL = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gL {
		goto B
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = gM
	if gM != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
B:
	gN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = gN
	if l == gN {
		w = k
		aF = n
		goto h
	}
	gO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gO {
		w = k
		aF = n
		goto h
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gP
	if gP != 0 {
		w = k
		aF = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	w = k
	aF = n
	goto h
C:
	k = t
	l = cw
	n = 876
	goto d
aj:
	gI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gI {
		c = aB
		goto a
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gJ
	if gJ != 0 {
		c = aB
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	c = aB
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	np = *(*int32)(unsafe.Add(a, uint32(d)+28))
	nq = m.G5
	if np == nq {
		goto ak
	}
	nr = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[207])))
	ns = *(*int32)(unsafe.Add(a, uint32(am)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(ns)+72))
	if gb == 0 {
		goto bN
	}
	nt = m.T0[gb].(func(*base.Module, int32, int32) int32)(m, am, ga)
	a = m.M
	P = nt
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = P
	gc = 884
	if P != 0 {
		goto bP
	}
	k = h
	l = 0
	n = gc
	goto d
al:
	ko = *(*int32)(unsafe.Add(a, uint32(I)+4))
	kp = m.G32
	if ko == kp {
		goto bQ
	}
	af = 0
	au = I
	dh = b + 228
	di = -2147483648
bR:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = af
	ag = Fn6235(m, au, dh, di, bM)
	a = m.M
	if af == bM {
		goto E
	}
	dj = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dj {
		goto E
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dk
	if dk != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	dl = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dl {
		goto am
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dm
	if dm != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	if ag != 0 {
		goto bS
	}
	c = 859
	goto a
bx:
	db = *(*int32)(unsafe.Add(a, uint32(d)+40))
	km = *(*int32)(unsafe.Add(a, uint32(d)+44))
	j7 = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = j7
	dc = *(*int32)(unsafe.Add(a, uint32(d)+52))
	kn = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = j7
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = km
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = kn
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dc
	if l2 != 0 {
		aN = dc
		U = db
		goto ad
	}
	c0 = db
	goto v
bw:
	bL = *(*int32)(unsafe.Add(a, uint32(d)+40))
	kj = *(*int32)(unsafe.Add(a, uint32(d)+44))
	j6 = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = j6
	kk = *(*int32)(unsafe.Add(a, uint32(d)+52))
	kl = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = j6
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = kj
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = kl
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = kk
	if l2 != 0 {
		goto bT
	}
	k = bL
	l = 0
	n = 876
	goto d
bv:
	ka = m.G5
	if l2 == ka {
		goto bU
	}
	c5 = 858
	if l2 == 0 {
		c = c5
		goto a
	}
	kb = m.G1
	kc = m.G16
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	m.Env.PyErr_SetString(m, kd, kb+67988)
	a = m.M
	c = c5
	goto a
bU:
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = c6
	c7 = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[208])))
	bJ = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[209])))
	kf = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, ke, bJ, kf)
	a = m.M
	if at == c6 {
		goto bV
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c8 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = c8 + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = at
	I = at
	goto al
bV:
	c9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c9 == 0 {
		goto an
	}
	kg = m.G20
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	ki = m.Env.PyErr_GivenExceptionMatches(m, c9, kh)
	a = m.M
	if ki != 0 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	c = 859
	goto a
an:
	bK = Fn6258(m, bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = bK
	if bK != 0 {
		I = bK
		goto al
	}
	c = 859
	goto a
bX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto an
bT:
	da = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < da {
		am = l2
		h = bL
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = da + 1
	am = l2
	h = bL
	goto D
bQ:
	aP = *(*int32)(unsafe.Add(a, uint32(I)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(I)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dd {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = dd + 1
bY:
	de = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < de {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = de + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = aQ
	df = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < df {
		goto ao
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dg
	if dg != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ao:
	af = aP
	au = aQ
	dh = b + 224
	di = 1
	goto bR
bS:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ag
	kq = m.G5
	if ag == kq {
		goto b0
	}
	kr = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[210])))
	do = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ks = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(ks)+76))
	if dp == 0 {
		goto b1
	}
	kt = m.T0[dp].(func(*base.Module, int32, int32, int32) int32)(m, ag, dn, do)
	a = m.M
	dq = kt
b2:
	if !(0 <= dq) {
		c = 861
		goto a
	}
b0:
	kv = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(kv)+8))
	if aR != 0 {
		goto b3
	}
	dr = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = dr + 10976
	kw = m.G17
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	ky = m.Env.PyErr_Format(m, kx, dr+67398, b)
	a = m.M
	c = 864
	goto a
b1:
	ku = m.Env.PyObject_SetAttr(m, ag, dn, do)
	a = m.M
	dq = ku
	goto b2
b3:
	kz = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[211])))
	kA = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(kA)+72))
	if dt == 0 {
		goto b4
	}
	kB = m.T0[dt].(func(*base.Module, int32, int32) int32)(m, aR, ds)
	a = m.M
	p = kB
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = p
	du = 864
	if p == 0 {
		c = du
		goto a
	}
	kD = m.G26
	if p == kD {
		goto ap
	}
	kE = m.G14
	if p == kE {
		goto ap
	}
	kF = m.G5
	if p != kF {
		goto b6
	}
ap:
	kG = m.G26
	dw = base.B2i32(p == kG)
b7:
	dx = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dx {
		goto aq
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dy
	if dy != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aq:
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = dz
	if dw == dz {
		goto b8
	}
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = dA
	dB = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[208])))
	bN = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[212])))
	kI = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, kH, bN, kI)
	a = m.M
	if av == dA {
		goto b9
	}
	dC = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dC {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = dC + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = av
	K = av
cb:
	kU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(kU)+8))
	if aV != 0 {
		goto cc
	}
	dQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dQ + 10976
	kV = m.G17
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	kX = m.Env.PyErr_Format(m, kW, dQ+67398, b+208)
	a = m.M
	c = 863
	goto a
b4:
	kC = m.Env.PyObject_GetAttr(m, aR, ds)
	a = m.M
	p = kC
	goto b5
b6:
	dv = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if dv < 0 {
		c = du
		goto a
	}
	dw = dv
	goto b7
ar:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = d9
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	k6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(k6)+8))
	if aY != 0 {
		goto cd
	}
	ea = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ea + 10976
	k7 = m.G17
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	k9 = m.Env.PyErr_Format(m, k8, ea+67398, b+16)
	a = m.M
	c = 867
	goto a
b8:
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dE
	dF = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[208])))
	bP = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[213])))
	kN = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, kM, bP, kN)
	a = m.M
	if aw == dE {
		goto ce
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dG {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = dG + 1
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = aw
	aS = aw
cg:
	kR = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	kS = m.G32
	if kR == kS {
		goto ch
	}
	J = 0
	aT = b + 228
	aU = -2147483648
F:
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = J
	kT = *(*int32)(unsafe.Add(a, uint32(b)+284))
	bW = Fn6235(m, kT, aT, aU, bV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = bW
	if J == bV {
		goto G
	}
	dM = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dM {
		goto G
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dN
	if dN != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = 0
	bX = *(*int32)(unsafe.Add(a, uint32(b)+284))
	dO = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < dO {
		goto as
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = dP
	if dP != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	if bW != 0 {
		d9 = bW
		goto ar
	}
	c = 865
	goto a
b9:
	dD = m.Env.PyErr_Occurred(m)
	a = m.M
	if dD == 0 {
		goto at
	}
	kJ = m.G20
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	kL = m.Env.PyErr_GivenExceptionMatches(m, dD, kK)
	a = m.M
	if kL != 0 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = 0
	c = 863
	goto a
at:
	bO = Fn6258(m, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = bO
	if bO != 0 {
		K = bO
		goto cb
	}
	c = 863
	goto a
ci:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto at
ce:
	dH = m.Env.PyErr_Occurred(m)
	a = m.M
	if dH == 0 {
		goto au
	}
	kO = m.G20
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	kQ = m.Env.PyErr_GivenExceptionMatches(m, dH, kP)
	a = m.M
	if kQ != 0 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	c = 865
	goto a
au:
	bQ = Fn6258(m, bP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = bQ
	if bQ != 0 {
		aS = bQ
		goto cg
	}
	c = 865
	goto a
cj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto au
ch:
	ah = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ah
	bR = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dI {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = dI + 1
ck:
	dJ = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < dJ {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = dJ + 1
cl:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+284))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = bR
	bT = 1
	bU = b + 224
	dK = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < dK {
		J = ah
		aT = bU
		aU = bT
		goto F
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = dL
	if dL != 0 {
		J = ah
		aT = bU
		aU = bT
		goto F
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
	J = ah
	aT = bU
	aU = bT
	goto F
cc:
	kY = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[211])))
	kZ = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(kZ)+72))
	if dS == 0 {
		goto cm
	}
	k0 = m.T0[dS].(func(*base.Module, int32, int32) int32)(m, aV, dR)
	a = m.M
	bY = k0
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = bY
	dT = 863
	if bY == 0 {
		c = dT
		goto a
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	k3 = m.G32
	if k2 == k3 {
		goto co
	}
	ai = 0
	ax = K
	dY = b + 228
	dZ = -2147483647
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ai
	k4 = *(*int32)(unsafe.Add(a, uint32(b)+284))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = k4
	d0 = 0
	d1 = Fn6235(m, ax, dY, dZ, d0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = d1
	if ai == d0 {
		goto H
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < d2 {
		goto H
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = d3
	if d3 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+284))
	d4 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < d4 {
		goto av
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = d5
	if d5 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	d6 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < d6 {
		goto aw
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = d7
	if d7 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aw:
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = d8
	if d1 == d8 {
		c = dT
		goto a
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	d9 = k5
	goto ar
cm:
	k1 = m.Env.PyObject_GetAttr(m, aV, dR)
	a = m.M
	bY = k1
	goto cn
co:
	aW = *(*int32)(unsafe.Add(a, uint32(K)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(K)+8))
	dU = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dU {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = dU + 1
cq:
	dV = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < dV {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = dV + 1
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = aX
	dW = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dW {
		goto ax
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dX
	if dX != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ax:
	ai = aW
	ax = aX
	dY = b + 224
	dZ = 2
	goto cp
cd:
	la = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[214])))
	lb = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(lb)+72))
	if ec == 0 {
		goto cs
	}
	lc = m.T0[ec].(func(*base.Module, int32, int32) int32)(m, aY, eb)
	a = m.M
	i = lc
ct:
	if i != 0 {
		goto cu
	}
	c = 867
	goto a
cs:
	ld = m.Env.PyObject_GetAttr(m, aY, eb)
	a = m.M
	i = ld
	goto ct
cu:
	le = m.G26
	if i == le {
		goto ay
	}
	lf = m.G14
	if i == lf {
		goto ay
	}
	lg = m.G5
	if i != lg {
		goto cv
	}
ay:
	lh = m.G26
	ef = base.B2i32(i == lh)
cw:
	eg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eg {
		goto az
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eh
	if eh != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
az:
	if ef == 0 {
		goto aA
	}
	li = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[215])))
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	lj = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(lj)+72))
	if ej == 0 {
		goto cx
	}
	lk = m.T0[ej].(func(*base.Module, int32, int32) int32)(m, b0, ei)
	a = m.M
	aj = lk
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = aj
	ay = 869
	if aj == 0 {
		c = ay
		goto a
	}
	lm = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[216])))
	ln = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	el = *(*int32)(unsafe.Add(a, uint32(ln)+72))
	if el == 0 {
		goto cz
	}
	lo = m.T0[el].(func(*base.Module, int32, int32) int32)(m, aj, ek)
	a = m.M
	y = lo
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = y
	if y == 0 {
		c = ay
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+284))
	em = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < em {
		goto aB
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = en
	if en != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
aB:
	lq = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[217])))
	lr = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(lr)+64))
	if ep == 0 {
		goto cB
	}
	ls = m.G1
	lt = m.Env.Py_EnterRecursiveCall(m, ls+14034)
	a = m.M
	if lt != 0 {
		goto I
	}
	eq = 0
	er = m.T0[ep].(func(*base.Module, int32, int32, int32) int32)(m, y, eo, eq)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if er == eq {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = er
cD:
	eu = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eu {
		goto aC
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ev
	if ev != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = 0
	V = *(*int32)(unsafe.Add(a, uint32(b)+284))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = V
	ew = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ew {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ew + 1
cE:
	ex = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ly
	lz = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = V
	z = m.Env.PyObject_VectorcallMethod(m, lz, b+224, int32(-2147483646), int32(0))
	a = m.M
	ey = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ey {
		goto aD
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ez
	if ez != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+284))
	eA = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < eA {
		goto aE
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = eB
	if eB != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
aE:
	eC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = eC
	if z == eC {
		c = ay
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = z
	b3 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	lA = m.G33
	if b3 != lA {
		goto cF
	}
	eD = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eD {
		q = z
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = eD + 1
	lB = *(*int32)(unsafe.Add(a, uint32(d)+20))
	az = lB
J:
	if az != 0 {
		q = az
		goto aF
	}
	c = 870
	goto a
cv:
	ed = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= ed {
		ef = ed
		goto cw
	}
	ee = 867
	if i == 0 {
		c = ee
		goto a
	}
	F = i
	G = ee
	goto e
aA:
	mk = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[215])))
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ml = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(ml)+72))
	if e0 == 0 {
		goto cG
	}
	mm = m.T0[e0].(func(*base.Module, int32, int32) int32)(m, b8, eZ)
	a = m.M
	s = mm
cH:
	e1 = 871
	if s == 0 {
		c = e1
		goto a
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < e2 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = e2 + 1
cI:
	e3 = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = mo
	mp = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = s
	e4 = m.Env.PyObject_VectorcallMethod(m, mp, b+224, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(s)))
	if e5 < 1073741824 {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	ca = e4
cK:
	if ca == 0 {
		c = e1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ca
	e9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = e9
	mr = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[221])))
	if ms == e9 {
		goto aG
	}
	mt = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[222])))
	cb = Fn6228(m, mu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = cb
	cc = 872
	if cb == 0 {
		c = cc
		goto a
	}
	mv = *(*int32)(unsafe.Add(a, uint32(d)+12))
	fa = m.Env.PyObject_IsInstance(m, mv, cb)
	a = m.M
	if fa == -1 {
		c = cc
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(b)+284))
	fb = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < fb {
		goto aH
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = fc
	if fc != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	if fa != 0 {
		goto aG
	}
	mw = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[223])))
	my = m.G12
	mz = *(*int32)(unsafe.Add(a, uint32(my)))
	fd = 0
	Fn6291(m, mz, mx, fd, fd)
	a = m.M
	c = cc
	goto a
cx:
	ll = m.Env.PyObject_GetAttr(m, b0, ei)
	a = m.M
	aj = ll
	goto cy
cz:
	lp = m.Env.PyObject_GetAttr(m, aj, ek)
	a = m.M
	y = lp
	goto cA
cB:
	es = 0
	et = m.Env.PyObject_Call(m, y, eo, es)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = et
	if et == es {
		c = ay
		goto a
	}
	goto cD
I:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	c = ay
	goto a
cC:
	lu = m.Env.PyErr_Occurred(m)
	a = m.M
	if lu != 0 {
		goto I
	}
	lv = m.G1
	lw = m.G24
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	m.Env.PyErr_SetString(m, lx, lv+53150)
	a = m.M
	goto I
aF:
	lN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(lN)+8))
	if aZ != 0 {
		goto cL
	}
	eE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eE + 10976
	lO = m.G17
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	lQ = m.Env.PyErr_Format(m, lP, eE+67398, b+192)
	a = m.M
	F = q
	G = 870
	goto e
cF:
	lC = m.G27
	if b3 == lC {
		lD = m.G27
		lE = *(*int32)(unsafe.Add(a, uint32(lD)+44))
		lF = m.T0[lE].(func(*base.Module, int32) int32)(m, z)
		a = m.M
		az = lF
		goto J
	}
	lG = m.G25
	if b3 == lG {
		lH = m.G25
		lI = *(*int32)(unsafe.Add(a, uint32(lH)+44))
		lJ = m.T0[lI].(func(*base.Module, int32) int32)(m, z)
		a = m.M
		az = lJ
		goto J
	}
	lK = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[224])))
	lM = m.Env.PyObject_Format(m, z, lL)
	a = m.M
	az = lM
	goto J
cL:
	lR = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[214])))
	lS = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(lS)+72))
	if eG == 0 {
		goto cM
	}
	lT = m.T0[eG].(func(*base.Module, int32, int32) int32)(m, aZ, eF)
	a = m.M
	r = lT
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = r
	b4 = 870
	if r == 0 {
		F = q
		G = b4
		goto e
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	lV = m.G33
	if b5 != lV {
		goto cO
	}
	eH = *(*int32)(unsafe.Add(a, uint32(r)))
	if eH < 1073741824 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = r
	W = r
cQ:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+284))
	eI = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < eI {
		goto aI
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = eJ
	if eJ != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
aI:
	mb = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = mc
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = q
	eK = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = W
	eL = 3
	md = *(*int32)(unsafe.Add(a, uint32(q)+8))
	me = *(*int32)(unsafe.Add(a, uint32(W)+8))
	eM = *(*int32)(unsafe.Add(a, uint32(W)+16))
	eN = 25
	eO = 31
	eP = 2
	eQ = 7
	eR = Fn6750(m, b+272, eL, md+me+eL, eM<<(uint(eN)%32)>>(uint(eO)%32)+int32(uint32(eM)>>(uint(eP)%32))&eQ|(eK<<(uint(eN)%32)>>(uint(eO)%32)+int32(uint32(eK)>>(uint(eP)%32))&eQ))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = eR
	if eR == 0 {
		F = q
		G = b4
		goto e
	}
	eS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eS {
		goto aJ
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eT
	if eT != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aJ:
	eU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eU {
		goto aK
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eV
	if eV != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aK:
	mf = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[214])))
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = eW
	mh = *(*int32)(unsafe.Add(a, uint32(d)+16))
	mi = *(*int32)(unsafe.Add(a, uint32(b)+284))
	mj = m.Env.PyObject_SetItem(m, mh, mg, mi)
	a = m.M
	if eW <= mj {
		goto cR
	}
	c = 870
	goto a
cM:
	lU = m.Env.PyObject_GetAttr(m, aZ, eF)
	a = m.M
	r = lU
	goto cN
l:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ak
	if ak == 0 {
		F = q
		G = b4
		goto e
	}
	W = ak
	goto cQ
cO:
	lX = m.G27
	if b5 != lX {
		goto cS
	}
	lY = m.G27
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)+44))
	l3 = m.T0[lZ].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	ak = l3
	goto l
cP:
	*(*int32)(unsafe.Add(a, uint32(r))) = eH + 1
	lW = *(*int32)(unsafe.Add(a, uint32(b)+284))
	ak = lW
	goto l
cS:
	l4 = m.G25
	if b5 == l4 {
		l5 = m.G25
		l6 = *(*int32)(unsafe.Add(a, uint32(l5)+44))
		l7 = m.T0[l6].(func(*base.Module, int32) int32)(m, r)
		a = m.M
		ak = l7
		goto l
	}
	l8 = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[224])))
	ma = m.Env.PyObject_Format(m, r, l9)
	a = m.M
	ak = ma
	goto l
cR:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+284))
	eX = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < eX {
		goto aL
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = eY
	if eY != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	goto aA
cG:
	mn = m.Env.PyObject_GetAttr(m, b8, eZ)
	a = m.M
	s = mn
	goto cH
cJ:
	b9 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b9
	if b9 == 0 {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	e7 = b9
cU:
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = e8
	if e8 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aM:
	mq = *(*int32)(unsafe.Add(a, uint32(b)+284))
	ca = mq
	goto cK
cT:
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	e6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < e6 {
		goto aM
	}
	e7 = e6
	goto cU
aG:
	fe = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[208])))
	ce = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[226])))
	mB = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, mA, ce, mB)
	a = m.M
	if aA == 0 {
		goto cV
	}
	ff = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ff {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = ff + 1
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = aA
	L = aA
cX:
	mF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(mF)+8))
	if a0 != 0 {
		goto cY
	}
	fh = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fh + 10976
	mG = m.G17
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	mI = m.Env.PyErr_Format(m, mH, fh+67398, b+32)
	a = m.M
	c = 875
	goto a
cV:
	fg = m.Env.PyErr_Occurred(m)
	a = m.M
	if fg == 0 {
		goto aN
	}
	mC = m.G20
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	mE = m.Env.PyErr_GivenExceptionMatches(m, fg, mD)
	a = m.M
	if mE != 0 {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	c = 875
	goto a
aN:
	cf = Fn6258(m, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cf
	if cf != 0 {
		L = cf
		goto cX
	}
	c = 875
	goto a
cZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aN
cY:
	mJ = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[211])))
	mK = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(mK)+72))
	if fj == 0 {
		goto c0
	}
	mL = m.T0[fj].(func(*base.Module, int32, int32) int32)(m, a0, fi)
	a = m.M
	X = mL
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = X
	aB = 875
	if X == 0 {
		c = aB
		goto a
	}
	mN = *(*int32)(unsafe.Add(a, uint32(L)+4))
	mO = m.G32
	if mN == mO {
		goto c2
	}
	aC = L
	Y = 0
	fo = b + 228
	fp = -2147483648
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = X
	fq = m.G1
	mP = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = mP
	N = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = N
	if N == 0 {
		ch = Y
		goto c4
	}
	fr = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fr {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = fr + 1
c5:
	mQ = m.Env.PyObject_Vectorcall(m, aC, fo, fp, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = mQ
	if Y == 0 {
		goto K
	}
	fs = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fs {
		goto K
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ft
	if ft != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
K:
	fu = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fu {
		goto aO
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fv
	if fv != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = 0
	fw = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fw {
		goto aP
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fx
	if fx != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	fy = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fy {
		goto aQ
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fz
	if fz != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aQ:
	fA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if fB != 0 {
		goto c6
	}
	ch = fA
c4:
	fC = 875
	if ch == 0 {
		c = fC
		goto a
	}
	F = ch
	G = fC
	goto e
c0:
	mM = m.Env.PyObject_GetAttr(m, a0, fi)
	a = m.M
	X = mM
	goto c1
c2:
	a1 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(L)+12))
	fk = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < fk {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = fk + 1
c7:
	fl = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fl {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = fl + 1
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = a1
	fm = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fm {
		goto aR
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fn
	if fn != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aR:
	aC = a1
	Y = cg
	fo = b + 224
	fp = 1
	goto c3
c6:
	mR = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[229])))
	t = Fn6705(m, fB, mS)
	a = m.M
	if t == 0 {
		c = aB
		goto a
	}
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ci
	mT = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(b)+284))
	mV = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[230])))
	A = Fn6705(m, mU, mV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = A
	if A == ci {
		goto aj
	}
	mW = *(*int32)(unsafe.Add(a, uint32(A)+4))
	mX = m.G32
	if mW == mX {
		goto c9
	}
	aD = A
	ck = ci
	fH = b + 228
	fI = -2147483648
da:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ck
	aE = Fn6235(m, aD, fH, fI, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = aE
	Fn6160(m, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cl
	fJ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fJ {
		goto aS
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = fK
	if fK != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aS:
	fL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fL
	if aE == fL {
		goto aj
	}
	fM = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fM {
		goto aT
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fN
	if fN != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aT:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+284))
	fO = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < fO {
		goto aU
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = fP
	if fP != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
aU:
	fQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = fQ
	Fn6706(m, l1, b+268, b+264, b+260)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fQ
	mY = m.G1
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[231])))
	j = Fn6228(m, mZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = j
	if j != 0 {
		goto db
	}
	w = t
	aF = 876
	goto h
c9:
	a2 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(A)+12))
	fD = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < fD {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = fD + 1
dc:
	fE = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fE {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = fE + 1
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = a2
	fF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fF {
		goto aV
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fG
	if fG != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aV:
	aD = a2
	ck = cj
	fH = b + 224
	fI = 1
	goto da
db:
	cn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m0 = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	if m0 == 0 {
		fR = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+144)) = fR + 10976
		m1 = m.G17
		m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
		m3 = m.Env.PyErr_Format(m, m2, fR+67398, b+144)
		a = m.M
		k = t
		l = j
		n = 878
		goto d
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	if m4 == 0 {
		fS = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+160)) = fS + 43685
		m5 = m.G17
		m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
		m7 = m.Env.PyErr_Format(m, m6, fS+67398, b+160)
		a = m.M
		k = t
		l = j
		n = 879
		goto d
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(cn)+16))
	if m8 == 0 {
		fT = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+176)) = fT + 27805
		m9 = m.G17
		na = *(*int32)(unsafe.Add(a, uint32(m9)))
		nb = m.Env.PyErr_Format(m, na, fT+67398, b+176)
		a = m.M
		k = t
		l = j
		n = 881
		goto d
	}
	nc = *(*int32)(unsafe.Add(a, uint32(j)+4))
	nd = m.G32
	if nc == nd {
		goto de
	}
	al = j
	co = 0
	fY = b + 224 | 4
	fZ = -2147483648
df:
	cp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ne = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	nf = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = nf
	ng = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ng
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = co
	nh = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = nh
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ne
	ni = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = O
	nj = *(*int32)(unsafe.Add(a, uint32(cp)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = nj
	if O == 0 {
		cw = al
		goto C
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < f0 {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = f0 + 1
dg:
	nk = m.Env.PyObject_Vectorcall(m, al, fY, fZ, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = nk
	Fn6160(m, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	f1 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < f1 {
		goto aW
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = f2
	if f2 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	f3 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < f3 {
		goto aX
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = f4
	if f4 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aX:
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cq
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if f5 == cq {
		cw = cq
		goto C
	}
	f6 = Fn6701(m, l0, f5, b+300)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(b)+284))
	f7 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < f7 {
		goto aY
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = f8
	if f8 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
aY:
	f9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = f9
	if f6 == 1 {
		goto dh
	}
	if f6 != 0 {
		cw = f9
		goto C
	}
	nl = *(*int32)(unsafe.Add(a, uint32(b)+300))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	am = nl
	h = t
	goto D
de:
	a3 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	fU = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fU {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = fU + 1
di:
	fV = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fV {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = fV + 1
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = a4
	fW = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fW {
		goto aZ
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fX
	if fX != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aZ:
	al = a4
	co = a3
	fY = b + 224
	fZ = 1
	goto df
dh:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = t
	nm = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = nm
	nn = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = nn
	no = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = no
	Fn6279(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto m
ak:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if a5 == 0 {
		goto L
	}
	gs = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gs {
		goto L
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = gt
	if gt != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
L:
	gu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = gu
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if a6 == gu {
		goto M
	}
	gv = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gv {
		goto M
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gw
	if gw != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
M:
	gx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = gx
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if a7 == gx {
		goto N
	}
	gy = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gy {
		goto N
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = gz
	if gz != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
N:
	gA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gA
	if h == gA {
		goto f
	}
	nH = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[206])))
	nI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gC = *(*int32)(unsafe.Add(a, uint32(nI)+64))
	if gC != 0 {
		goto dk
	}
	nJ = m.Env.PyObject_Call(m, h, gB, int32(0))
	a = m.M
	an = nJ
a0:
	gE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gE {
		goto a1
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gF
	if gF != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
a1:
	if an != 0 {
		goto dl
	}
	c = 875
	goto a
bN:
	nu = m.Env.PyObject_GetAttr(m, am, ga)
	a = m.M
	P = nu
	goto bO
bP:
	nv = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[207])))
	cs = *(*int32)(unsafe.Add(a, uint32(d)+28))
	nw = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	ge = *(*int32)(unsafe.Add(a, uint32(nw)+76))
	if ge == 0 {
		goto dm
	}
	nx = m.T0[ge].(func(*base.Module, int32, int32, int32) int32)(m, cs, gd, P)
	a = m.M
	gf = nx
dn:
	ct = 0
	if gf < ct {
		k = h
		l = ct
		n = gc
		goto d
	}
	gg = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gg {
		goto a2
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gh
	if gh != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
a2:
	nz = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[233])))
	cu = *(*int32)(unsafe.Add(a, uint32(d)+24))
	nA = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	gj = *(*int32)(unsafe.Add(a, uint32(nA)+72))
	if gj == 0 {
		goto do
	}
	nB = m.T0[gj].(func(*base.Module, int32, int32) int32)(m, cu, gi)
	a = m.M
	Q = nB
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = Q
	gk = 885
	if Q == 0 {
		k = h
		l = ct
		n = gk
		goto d
	}
	nD = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[233])))
	cv = *(*int32)(unsafe.Add(a, uint32(d)+28))
	nE = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	gm = *(*int32)(unsafe.Add(a, uint32(nE)+76))
	if gm == 0 {
		goto dq
	}
	nF = m.T0[gm].(func(*base.Module, int32, int32, int32) int32)(m, cv, gl, Q)
	a = m.M
	gn = nF
dr:
	gp = 0
	if gn < gp {
		k = h
		l = gp
		n = gk
		goto d
	}
	gq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gq {
		goto a3
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gr
	if gr != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	goto ak
dm:
	ny = m.Env.PyObject_SetAttr(m, cs, gd, P)
	a = m.M
	gf = ny
	goto dn
do:
	nC = m.Env.PyObject_GetAttr(m, cu, gi)
	a = m.M
	Q = nC
	goto dp
dq:
	nG = m.Env.PyObject_SetAttr(m, cv, gl, Q)
	a = m.M
	gn = nG
	goto dr
dk:
	nK = m.G1
	nL = m.Env.Py_EnterRecursiveCall(m, nK+14034)
	a = m.M
	if nL != 0 {
		goto a4
	}
	gD = m.T0[gC].(func(*base.Module, int32, int32, int32) int32)(m, h, gB, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if gD != 0 {
		an = gD
		goto a0
	}
	nM = m.Env.PyErr_Occurred(m)
	a = m.M
	if nM != 0 {
		goto a4
	}
	nN = m.G1
	nO = m.G24
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	m.Env.PyErr_SetString(m, nP, nN+53150)
	a = m.M
a4:
	an = 0
	goto a0
dl:
	gG = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gG {
		goto a5
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gH
	if gH != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 0
	goto f
bJ:
	nV = m.G1
	nW = m.Env.Py_EnterRecursiveCall(m, nV+14034)
	a = m.M
	if nW != 0 {
		goto a6
	}
	gU = m.T0[gT].(func(*base.Module, int32, int32, int32) int32)(m, w, ba, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if gU != 0 {
		u = gU
		goto ae
	}
	nX = m.Env.PyErr_Occurred(m)
	a = m.M
	if nX != 0 {
		goto a6
	}
	nY = m.G1
	nZ = m.G24
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)))
	m.Env.PyErr_SetString(m, n0, nY+53150)
	a = m.M
a6:
	u = 0
	goto ae
bK:
	n5 = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	cy = n5
	goto bL
bM:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if bb == 0 {
		goto O
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < g2 {
		goto O
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = g3
	if g3 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
O:
	g4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = g4
	bc = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if bc == g4 {
		goto P
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < g5 {
		goto P
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = g6
	if g6 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
P:
	g7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = g7
	bd = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if bd == g7 {
		goto Q
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < g8 {
		goto Q
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = g9
	if g9 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
Q:
	ha = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	be = *(*int32)(unsafe.Add(a, uint32(ha)))
	oa = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(ha))) = oa
	hb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = hb
	bf = *(*int32)(unsafe.Add(a, uint32(b)+260))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if be == hb {
		goto R
	}
	hc = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < hc {
		goto R
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = hd
	if hd != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
R:
	if bg == 0 {
		goto S
	}
	he = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < he {
		goto S
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = hf
	if hf != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
S:
	if bf == 0 {
		goto f
	}
	hg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < hg {
		goto f
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = hh
	if hh != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	goto f
bI:
	oe = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[233])))
	of = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	hk = *(*int32)(unsafe.Add(a, uint32(of)+72))
	if hk == 0 {
		goto ds
	}
	og = m.T0[hk].(func(*base.Module, int32, int32) int32)(m, bh, hj)
	a = m.M
	v = og
dt:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = v
	if v != 0 {
		goto du
	}
	H = 886
	goto b
ds:
	oh = m.Env.PyObject_GetAttr(m, bh, hj)
	a = m.M
	v = oh
	goto dt
du:
	oi = m.G26
	if v == oi {
		goto a7
	}
	oj = m.G14
	if v == oj {
		goto a7
	}
	ok = m.G5
	if v != ok {
		goto dv
	}
a7:
	ol = m.G26
	hm = base.B2i32(v == ol)
dw:
	hn = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hn {
		goto a8
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ho
	if ho != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
a8:
	hp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = hp
	if hm == hp {
		goto dx
	}
	hq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hq
	om = m.G1
	on = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[234])))
	hr = Fn6228(m, on)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = hr
	cA = 887
	if hr == hq {
		c = cA
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if bi != 0 {
		goto dy
	}
	hs = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = hs + 10986
	oo = m.G43
	op = *(*int32)(unsafe.Add(a, uint32(oo)))
	oq = m.Env.PyErr_Format(m, op, hs+10539, b+128)
	a = m.M
	c = 888
	goto a
dv:
	hl = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if 0 <= hl {
		hm = hl
		goto dw
	}
	c = 886
	goto a
dx:
	oG = m.G1
	oH = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[221])))
	if oH == 0 {
		goto a9
	}
	oI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(oI)+8))
	if bl != 0 {
		goto dz
	}
	hT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = hT + 10976
	oJ = m.G17
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	oL = m.Env.PyErr_Format(m, oK, hT+67398, b+112)
	a = m.M
	c = 893
	goto a
dy:
	or = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[233])))
	os = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	hu = *(*int32)(unsafe.Add(a, uint32(os)+72))
	if hu == 0 {
		goto dA
	}
	ot = m.T0[hu].(func(*base.Module, int32, int32) int32)(m, bi, ht)
	a = m.M
	Z = ot
dB:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = Z
	if Z != 0 {
		goto dC
	}
	c = 888
	goto a
dA:
	ou = m.Env.PyObject_GetAttr(m, bi, ht)
	a = m.M
	Z = ou
	goto dB
dC:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+284))
	ov = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	ow = m.G32
	if ov == ow {
		goto dD
	}
	aG = 0
	bj = b + 228
	bk = -2147483647
T:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aG
	ox = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ox
	oy = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[235])))
	if aa == 0 {
		c = cA
		goto a
	}
	hz = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hz {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = hz + 1
dE:
	oz = *(*int32)(unsafe.Add(a, uint32(b)+284))
	cE = m.Env.PyObject_Vectorcall(m, oz, bj, bk, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cE
	Fn6160(m, aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = 0
	hA = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hA {
		goto ba
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hB
	if hB != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	hC = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hC {
		goto bb
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hD
	if hD != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bb:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+284))
	hE = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < hE {
		goto bc
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = hF
	if hF != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
bc:
	hG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = hG
	if cE == hG {
		c = cA
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	oA = m.G1
	oB = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[236])))
	R = Fn6228(m, oB)
	a = m.M
	if R != 0 {
		goto dF
	}
	H = 891
	goto b
dD:
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ap
	cB = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	hv = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hv {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = hv + 1
dG:
	hw = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < hw {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = hw + 1
dH:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = cB
	cC = 2
	cD = b + 224
	hx = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < hx {
		aG = ap
		bj = cD
		bk = cC
		goto T
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = hy
	if hy != 0 {
		aG = ap
		bj = cD
		bk = cC
		goto T
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	aG = ap
	bj = cD
	bk = cC
	goto T
dF:
	oC = *(*int32)(unsafe.Add(a, uint32(R)+4))
	oD = m.G32
	if oC == oD {
		goto dI
	}
	hL = b + 228
	aH = R
	hM = -2147483647
dJ:
	hN = *(*int32)(unsafe.Add(a, uint32(b)+284))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = hN
	oE = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = oE
	hO = 0
	aI = Fn6235(m, aH, hL, hM, hO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = aI
	Fn6160(m, hN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < hP {
		goto bd
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = hQ
	if hQ != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bd:
	if aI != 0 {
		goto dK
	}
	c = 891
	goto a
dI:
	cG = *(*int32)(unsafe.Add(a, uint32(R)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(R)+8))
	hH = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < hH {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = hH + 1
dL:
	hI = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < hI {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = hI + 1
dM:
	hJ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hJ {
		goto be
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hK
	if hK != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
be:
	hL = b + 224
	aH = cH
	hM = 2
	goto dJ
dK:
	hR = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < hR {
		goto bf
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = hS
	if hS != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bf:
	oF = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cI = 0
	Fn6291(m, oF, cI, cI, cI)
	a = m.M
	H = 892
	goto b
a9:
	h0 = m.G1
	oV = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[208])))
	cJ = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[226])))
	oW = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
	bm = m.Env.X_PyDict_GetItem_KnownHash(m, oV, cJ, oW)
	a = m.M
	if bm == 0 {
		goto dN
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < h1 {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = h1 + 1
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = bm
dP:
	o0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(o0)+8))
	if bn != 0 {
		goto dQ
	}
	h4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h4 + 10976
	o1 = m.G17
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)))
	o3 = m.Env.PyErr_Format(m, o2, h4+67398, b+64)
	a = m.M
	c = 894
	goto a
dz:
	oM = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[211])))
	oN = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	hV = *(*int32)(unsafe.Add(a, uint32(oN)+72))
	if hV == 0 {
		goto dR
	}
	oO = m.T0[hV].(func(*base.Module, int32, int32) int32)(m, bl, hU)
	a = m.M
	aq = oO
dS:
	hW = 893
	if aq == 0 {
		H = hW
		goto b
	}
	hX = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hX {
		goto bg
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hY
	if hY != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	oQ = m.G5
	if aq != oQ {
		goto a9
	}
	oR = m.G1
	oS = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[237])))
	oT = m.G12
	oU = *(*int32)(unsafe.Add(a, uint32(oT)))
	hZ = 0
	Fn6291(m, oU, oS, hZ, hZ)
	a = m.M
	H = hW
	goto b
dR:
	oP = m.Env.PyObject_GetAttr(m, bl, hU)
	a = m.M
	aq = oP
	goto dS
dN:
	h2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h2 == 0 {
		goto bh
	}
	oX = m.G20
	oY = *(*int32)(unsafe.Add(a, uint32(oX)))
	oZ = m.Env.PyErr_GivenExceptionMatches(m, h2, oY)
	a = m.M
	if oZ != 0 {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	c = 894
	goto a
bh:
	h3 = Fn6258(m, cJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = h3
	if h3 != 0 {
		goto dP
	}
	c = 894
	goto a
dT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bh
dQ:
	o4 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[211])))
	o5 = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	h6 = *(*int32)(unsafe.Add(a, uint32(o5)+72))
	if h6 == 0 {
		goto dU
	}
	o6 = m.T0[h6].(func(*base.Module, int32, int32) int32)(m, bn, h5)
	a = m.M
	ab = o6
dV:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ab
	ar = 894
	if ab == 0 {
		c = ar
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(b)+284))
	o8 = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	o9 = m.G32
	if o8 == o9 {
		goto dW
	}
	B = 0
	bo = b + 228
	bp = -2147483648
U:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ab
	ib = m.G1
	pa = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = pa
	S = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = S
	if S == 0 {
		cQ = B
		goto dX
	}
	ic = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ic {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ic + 1
dY:
	pb = *(*int32)(unsafe.Add(a, uint32(b)+284))
	C = m.Env.PyObject_Vectorcall(m, pb, bo, bp, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = C
	if B == 0 {
		goto V
	}
	id = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < id {
		goto V
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ie
	if ie != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
V:
	ig = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ig {
		goto bi
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ih
	if ih != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	ii = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ii {
		goto bj
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ij
	if ij != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = 0
	cP = *(*int32)(unsafe.Add(a, uint32(b)+284))
	ik = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < ik {
		goto bk
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = il
	if il != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
bk:
	im = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = im
	if C != 0 {
		goto dZ
	}
	cQ = im
dX:
	in = 894
	if cQ == 0 {
		c = in
		goto a
	}
	F = cQ
	G = in
	goto e
dU:
	o7 = m.Env.PyObject_GetAttr(m, bn, h5)
	a = m.M
	ab = o7
	goto dV
dW:
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	h7 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < h7 {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = h7 + 1
d0:
	h8 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < h8 {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = h8 + 1
d1:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+284))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = cL
	cN = 1
	cO = b + 224
	h9 = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < h9 {
		B = aJ
		bo = cO
		bp = cN
		goto U
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = ia
	if ia != 0 {
		B = aJ
		bo = cO
		bp = cN
		goto U
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
	B = aJ
	bo = cO
	bp = cN
	goto U
dZ:
	pc = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ip = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[229])))
	ac = m.Env.X_PyType_Lookup(m, io, ip)
	a = m.M
	if ac == 0 {
		goto d2
	}
	pd = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	iq = *(*int32)(unsafe.Add(a, uint32(pd)+136))
	if iq != 0 {
		goto d3
	}
	ir = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ir {
		e = ac
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = ir + 1
	e = ac
bl:
	it = 0
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = it
	pg = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(C)+4))
	iv = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[230])))
	ad = m.Env.X_PyType_Lookup(m, iu, iv)
	a = m.M
	if ad == it {
		goto bA
	}
	iw = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	ix = *(*int32)(unsafe.Add(a, uint32(iw)+136))
	if ix != 0 {
		goto d4
	}
	iy = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < iy {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = iy + 1
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ad
	ae = ad
	iz = iw
d6:
	pi = m.G32
	if iz == pi {
		goto d7
	}
	aK = ae
	as = 0
	iE = b + 228
	iF = -2147483648
d8:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cR
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = as
	pj = Fn6235(m, aK, iE, iF, cR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = pj
	if as == cR {
		goto W
	}
	iG = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < iG {
		goto W
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = iH
	if iH != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = 0
	iI = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < iI {
		goto bm
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = iJ
	if iJ != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bm:
	iK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = iK
	bt = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if bt == iK {
		goto s
	}
	iL = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < iL {
		goto bn
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = iM
	if iM != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	iN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < iN {
		goto bo
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = iO
	if iO != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	pk = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	cS = pk
d9:
	T = *(*int32)(unsafe.Add(a, uint32(cS)))
	if T == 0 {
		goto ea
	}
	pl = m.G5
	if T != pl {
		goto eb
	}
ea:
	iP = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	if iP != 0 {
		cS = iP
		goto d9
	}
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = aL
	iS = aL
	cT = aL
	cU = aL
ec:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = cU
	pn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(pn)+8))
	if bv != 0 {
		goto ed
	}
	iT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = iT + 10976
	po = m.G17
	pp = *(*int32)(unsafe.Add(a, uint32(po)))
	pq = m.Env.PyErr_Format(m, pp, iT+67398, b+80)
	a = m.M
	c0 = e
	goto v
d3:
	is = m.T0[iq].(func(*base.Module, int32, int32, int32) int32)(m, ac, C, io)
	a = m.M
	if is == 0 {
		c = ar
		goto a
	}
	e = is
	goto bl
d2:
	pe = m.G4
	pf = *(*int32)(unsafe.Add(a, uint32(pe)))
	m.Env.PyErr_SetObject(m, pf, ip)
	a = m.M
	c = ar
	goto a
d4:
	bq = m.T0[ix].(func(*base.Module, int32, int32, int32) int32)(m, ad, C, iu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = bq
	if bq == 0 {
		goto s
	}
	ph = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	ae = bq
	iz = ph
	goto d6
d7:
	br = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	iA = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < iA {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = iA + 1
ee:
	iB = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < iB {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = iB + 1
ef:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = bs
	iC = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < iC {
		goto bp
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = iD
	if iD != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bp:
	aK = bs
	as = br
	iE = b + 224
	iF = 1
	goto d8
eb:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = T
	iQ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < iQ {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = iQ + 1
eg:
	bu = *(*int32)(unsafe.Add(a, uint32(T)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bu
	iR = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < iR {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = iR + 1
eh:
	pm = m.Env.PyException_GetTraceback(m, T)
	a = m.M
	iS = T
	cT = bu
	cU = pm
	goto ec
ed:
	pr = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[211])))
	ps = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	iV = *(*int32)(unsafe.Add(a, uint32(ps)+72))
	if iV == 0 {
		goto ei
	}
	pt = m.T0[iV].(func(*base.Module, int32, int32) int32)(m, bv, iU)
	a = m.M
	f = pt
ej:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = f
	if f == 0 {
		c0 = e
		goto v
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if bw != 0 {
		goto ek
	}
	iW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = iW + 10986
	pv = m.G43
	pw = *(*int32)(unsafe.Add(a, uint32(pv)))
	px = m.Env.PyErr_Format(m, pw, iW+10539, b+96)
	a = m.M
	D = f
	o = e
	goto c
ei:
	pu = m.Env.PyObject_GetAttr(m, bv, iU)
	a = m.M
	f = pu
	goto ej
ek:
	py = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[207])))
	pz = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	iY = *(*int32)(unsafe.Add(a, uint32(pz)+72))
	if iY == 0 {
		goto el
	}
	pA = m.T0[iY].(func(*base.Module, int32, int32) int32)(m, bw, iX)
	a = m.M
	g = pA
em:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = g
	if g == 0 {
		D = f
		o = e
		goto c
	}
	pC = m.G5
	if g != pC {
		goto en
	}
	pD = m.G1
	pE = m.G16
	pF = *(*int32)(unsafe.Add(a, uint32(pE)))
	m.Env.PyErr_SetString(m, pF, pD+67114)
	a = m.M
	D = f
	o = e
	goto c
el:
	pB = m.Env.PyObject_GetAttr(m, bw, iX)
	a = m.M
	g = pB
	goto em
en:
	pG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	pH = m.G9
	if pG != pH {
		goto eo
	}
	pI = *(*int32)(unsafe.Add(a, uint32(g)))
	if pI != 1 {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = g
i:
	pK = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[239])))
	i6 = *(*int32)(unsafe.Add(a, uint32(b)+284))
	pL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	i7 = *(*int32)(unsafe.Add(a, uint32(pL)+64))
	if i7 == 0 {
		goto eq
	}
	pM = m.G1
	pN = m.Env.Py_EnterRecursiveCall(m, pM+14034)
	a = m.M
	if pN != 0 {
		goto X
	}
	cW = m.T0[i7].(func(*base.Module, int32, int32, int32) int32)(m, f, i5, i6)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cW == 0 {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cW
	aM = cW
es:
	i8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < i8 {
		goto bq
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = i9
	if i9 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	cY = *(*int32)(unsafe.Add(a, uint32(b)+284))
	ja = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < ja {
		goto br
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = jb
	if jb != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
br:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	jc = Fn6701(m, l0, aM, b+300)
	a = m.M
	jd = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < jd {
		goto bs
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = je
	if je != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bs:
	jf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = jf
	if jc == 1 {
		goto bH
	}
	if jc != 0 {
		D = jf
		o = e
		goto c
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+300))
	jg = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < jg {
		goto bt
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = jh
	if jh != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	aN = cT
	U = e
	goto ad
bu:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto i
eo:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = g
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cV
	pJ = m.G9
	i2 = Fn6235(m, pJ, b+228, -2147483647, cV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = i2
	if i2 == cV {
		D = f
		o = e
		goto c
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < i3 {
		goto i
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = i4
	if i4 != 0 {
		goto i
	}
	goto bu
ep:
	iZ = m.Env.PyDict_Copy(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = iZ
	if iZ == 0 {
		D = f
		o = e
		goto c
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < i0 {
		goto i
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = i1
	if i1 == 0 {
		goto bu
	}
	goto i
eq:
	cX = m.Env.PyObject_Call(m, f, i5, i6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cX
	if cX == 0 {
		D = f
		o = e
		goto c
	}
	aM = cX
	goto es
X:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	D = f
	o = e
	goto c
er:
	pO = m.Env.PyErr_Occurred(m)
	a = m.M
	if pO != 0 {
		goto X
	}
	pP = m.G1
	pQ = m.G24
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)))
	m.Env.PyErr_SetString(m, pR, pP+53150)
	a = m.M
	goto X
bF:
	p5 = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	c3 = p5
	goto bG
bD:
	jH = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < jH {
		goto g
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = jI
	if jI != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	goto g
}
func Fn7138(m *base.Module, l0 int32) int32 {
	a := m.M
	var lK, b, lL, dE, lM, lN, lO, dF, dG, cd, cM, dH, dI, dJ, dK, dL int32
	var dM, cN, lP, lQ, lR, lS, cO, dN, cP, dO, lT, dP, cQ, lU, dQ, lV int32
	var dR, dS, dT, dU, dV, dW, dX, cR, aa, bx, dY, dZ, cS, lW, lX, bd int32
	var ce, aQ, lY, lZ, d0, d1, l1, d2, d3, cT, by, l2, l3, cU, cf, cV int32
	var cW, cg, ch, cX, ci, cY, cZ, l4, l5, d4, d5, cj, l6, ck, d6, d7 int32
	var l7, d8, d9, l8, aN, ea, l9, eb, ma, ec, mb, ed, mc, ee, md, ef int32
	var me, eg, mf, eh, ei, ej, c0, mg, mh, mi, ek, mj, el, bz, em, en int32
	var eo, ep, mk, ml, eq, mm, mn, c1, mo, er, es, et, eu, ev, mp, mq int32
	var mr, c2, ms, mt, mu, mv, c3, mw, mx, ew, my, mz, aB, c4, mA, mB int32
	var mC, mD, mE, mF, mG, mH, mI, c5, be, c6, ex, mJ, mK, mL, ey, ez int32
	var eA, mM, eB, mN, aR, eC, mO, eD, bf, eE, mP, mQ, mR, eF, eG, eH int32
	var eI, eJ, mS, eK, mT, aS, eL, mU, eM, bg, eN, mV, mW, mX, eO, eP int32
	var eQ, eR, eS, mY, eT, mZ, aT, eU, m0, eV, bh, eW, m1, m2, m3, eX int32
	var eY, eZ, e0, e1, m4, e2, m5, aU, e3, m6, e4, bi, e5, m7, m8, m9 int32
	var e6, e7, e8, e9, fa, na, fb, nb, aV, fc, nc, nd, bj, fd, fe, ne int32
	var nf, ng, ff, fg, fh, fi, fj, nh, fk, ni, aW, fl, nj, nk, bk, fm int32
	var fn, nl, nm, nn, fo, fp, fq, fr, fs, no, ft, np, aX, fu, nq, fv int32
	var bl, fw, nr, ns, nt, fx, fy, fz, fA, fB, nu, fC, nv, aY, fD, nw int32
	var fE, bm, fF, nx, ny, nz, fG, fH, fI, fJ, fK, nA, fL, nB, aZ, fM int32
	var nC, fN, bn, fO, nD, nE, nF, fP, fQ, fR, fS, fT, nG, fU, nH, a0 int32
	var fV, nI, fW, bo, fX, nJ, nK, nL, fY, fZ, f0, f1, f2, nM, c7, nN int32
	var a1, f3, nO, f4, bp, f5, nP, nQ, nR, f6, f7, f8, f9, nS, nT, bq int32
	var ga, gb, L, gc, gd, ge, S, gf, gg, ab, a2, c8, gh, nU, nV, W int32
	var gi, nW, nX, gj, gk, af, gl, gm, nY, nZ, n0, gn, gp, n1, n2, n3 int32
	var n4, n5, n6, gq, n7, n8, gr, gs, gt, gu, n9, oa, a3, ob, gv, gw int32
	var oc, od, oe, gx, gy, gz, gA, gB, gC, gD, gE, of, og, br, N, gF int32
	var gG, gH, cl, T, gI, gJ, gK, ac, gL, c9, gM, oh, oi, X, gN, oj int32
	var ok, gO, gP, ag, gQ, da, gR, ol, om, on, gS, gT, oo, op, oq, or int32
	var os, ot, gU, ou, ov, gV, gW, gX, gY, ow, ox, a4, oy, gZ, g0, oz int32
	var oA, oB, g1, g2, g3, g4, g5, g6, g7, g8, oC, oD, bs, O, g9, ha int32
	var hb, hc, y, hd, he, hf, hg, B, hh, hi, hj, oE, n, hk, oF, oG int32
	var hl, hm, bA, aC, hn, ho, oH, oI, oJ, oK, oL, oM, hp, oN, oO, hq int32
	var hr, hs, ht, Y, hu, hv, oP, oQ, oR, oS, hw, oT, oU, oV, oW, db int32
	var oX, oY, oZ, o0, ad, hx, hy, o1, o2, o3, hz, hA, o4, o5, o6, hB int32
	var hC, o7, o8, o9, hD, hE, pa, pb, pc, dc, bB, pd, pe, pf, pg, ak int32
	var ph, hF, hG, hH, hI, hJ, hK, pi, pj, pk, hL, pl, pm, hM, hN, hO int32
	var hP, aO, hQ, hR, hS, pn, po, pp, dd, bC, pq, pr, ps, pt, aD, pu int32
	var bD, pv, pw, px, hT, py, pz, hU, hV, hW, hX, hY, hZ, aE, h0, h1 int32
	var h2, pA, pB, pC, de, bE, pD, pE, pF, pG, aF, pH, bF, pI, pJ, pK int32
	var h3, pL, pM, h4, h5, h6, h7, aG, h8, h9, ia, pN, pO, pP, df, ib int32
	var pQ, pR, pS, bG, pT, pU, pV, pW, aH, pX, bH, pY, pZ, p0, ic, p1 int32
	var p2, id, ie, ig, ih, ii, ij, p3, p4, a5, p5, ik, il, p6, p7, p8 int32
	var im, in, io, ip, iq, ir, is, it, p9, qa, bt, iu, dg, P, iv, iw int32
	var ix, v, iy, iz, iA, u, iB, dh, iC, qb, qc, d, iD, qd, qe, iE int32
	var iF, ae, C, iG, qf, qg, qh, qi, iH, qj, qk, ql, qm, iI, qn, qo int32
	var qp, qq, di, qr, qs, qt, qu, U, iJ, iK, qv, qw, qx, iL, iM, qy int32
	var qz, qA, iN, iO, qB, qC, qD, iP, iQ, qE, qF, qG, dj, bI, qH, qI int32
	var qJ, qK, al, qL, iR, iS, iT, iU, iV, iW, qM, qN, qO, iX, qP, qQ int32
	var iY, iZ, i0, i1, cm, aI, i2, i3, qR, qS, qT, dk, bJ, qU, qV, qW int32
	var qX, aJ, qY, bK, qZ, q0, q1, i4, q2, q3, i5, i6, i7, i8, bL, ah int32
	var i9, ja, q4, q5, q6, dl, jb, q7, q8, q9, bM, ra, rb, rc, rd, aK int32
	var re, bN, rf, rg, rh, jc, ri, rj, jd, je, jf, jg, rk, rl, a6, jh int32
	var rm, ji, jj, rn, ro, rp, jk, jl, jm, jn, jo, jp, jq, jr, rq, rr int32
	var bu, js, jt, Q, ju, jv, jw, D, jx, jy, J, dm, cn, dn, jz, rs int32
	var rt, A, jA, ru, rv, jB, jC, E, jD, jE, rw, rx, ry, rz, jF, rA int32
	var rB, rC, rD, jG, rE, rF, rG, rH, do, rI, rJ, rK, rL, V, jH, jI int32
	var rM, rN, rO, jJ, jK, rP, rQ, rR, jL, jM, rS, rT, rU, jN, jO, rV int32
	var rW, rX, jP, bO, rY, rZ, r0, r1, am, r2, jQ, jR, jS, jT, jU, jV int32
	var r3, r4, r5, jW, r6, r7, jX, jY, jZ, j0, ai, j1, j2, j3, r8, r9 int32
	var sa, dp, j4, sb, sc, sd, bP, se, sf, sg, sh, aL, si, bQ, sj, sk int32
	var sl, j5, sm, sn, j6, j7, j8, j9, so, sp, a7, ka, sq, kb, kc, sr int32
	var ss, st, kd, ke, kf, kg, kh, ki, kj, kk, su, sv, bv, R, kl, km int32
	var kn, co, x, dq, ko, kp, dr, z, ds, kq, sw, sx, w, kr, sy, sz int32
	var ks, kt, K, ku, aP, sA, sB, sC, sD, kv, sE, sF, sG, sH, dt, sI int32
	var sJ, sK, sL, Z, kw, kx, sM, sN, sO, ky, kz, sP, sQ, sR, kA, kB int32
	var sS, sT, sU, bR, sV, sW, sX, sY, an, sZ, kC, kD, kE, kF, kG, kH int32
	var s0, s1, s2, kI, s3, s4, kJ, kK, kL, kM, aj, kN, du, kO, s5, s6 int32
	var s7, kP, s8, s9, ta, bS, tb, tc, td, te, aM, tf, bT, tg, th, ti int32
	var kQ, tj, tk, kR, kS, kT, kU, tl, tm, a8, tn, kV, to, tp, tq, kW int32
	var kX, kY, kZ, k0, k1, k2, k3, bw, k4, k5, tr, ts, tt, k6, k7, k8 int32
	var k9, la, lb, cp, cq, a9, ba, cr, cs, ct, cu, lc, bU, bV, bW, bX int32
	var dv, dw, dx, ld, bY, bZ, b0, cv, cw, cx, cy, le, lf, lg, lh, cz int32
	var cA, cB, cC, li, lj, ao, ap, lk, F, G, H, I, ll, o, p, q int32
	var r, s, t, e, f, c, g, h, i, j, lm, ln, aq, ar, as, at int32
	var au, av, lo, lp, b1, b2, b3, b4, b5, aw, ax, ay, az, aA, lq, lr int32
	var b6, b7, b8, b9, cD, cE, cF, cG, ls, lt, ca, cb, cc, cH, cI, cJ int32
	var lu, lv, bb, bc, cK, lw, lx, ly, dy, dz, lz, lA, tu, tv, tw, dA int32
	var dB, lB, lC, lD, lE, k, l, tx, lF, ty, tz, dC, lG, cL, tA, lH int32
	var lI, tB, tC, tD, tE, tF, tG, lJ, dD int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = lT, ob, oy, ph, pu, pH, pX, p5, qL, qY, re, rm, r2, si, sq, sZ
	_, _ = tf, tn
	lK = m.G0
	b = lK - 256
	m.G0 = b
	lL = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[240])))
	if dE == 0 {
		goto bq
	}
	if dE != l0 {
		goto br
	}
	dD = 0
G:
	m.G0 = b + 256
	return dD
bq:
	dF = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < dF {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = dF + 1
bs:
	dG = m.G1
	*(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[240]))) = l0
	cd = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[241]))) = cd
	cM = 0
	if cd != 0 {
		goto bt
	}
	k = cM
	l = 1
a:
	tx = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(tx)+uint32(_consts[240])))
	if lF == 0 {
		goto bu
	}
	ty = m.G1
	tz = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[241])))
	if k^1|base.B2i32(tz == 0) != 0 {
		cL = lF
		goto bv
	}
	dC = m.G1
	Fn7155(m, dC+45245, l, dC+2472)
	a = m.M
	lG = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[240])))
	if lG == 0 {
		goto g
	}
	cL = lG
bv:
	tA = m.G1
	*(*int32)(unsafe.Add(a, uint32(tA)+uint32(_consts[240]))) = 0
	lH = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < lH {
		goto g
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = lI
	if lI != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
g:
	tF = m.G1
	tG = *(*int32)(unsafe.Add(a, uint32(tF)+uint32(_consts[240])))
	if tG != 0 {
		goto bw
	}
	lJ = -1
bx:
	dD = lJ
	goto G
br:
	lM = m.G1
	lN = m.G6
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	m.Env.PyErr_SetString(m, lO, lM+103696)
	a = m.M
	dD = -1
	goto G
bt:
	dH = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < dH {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = dH + 1
by:
	dI = m.G1
	dJ = m.Env.PyImport_AddModuleRef(m, dI+20925)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[242]))) = dJ
	if dJ == 0 {
		k = cM
		l = 1
		goto a
	}
	dK = m.G1
	dL = m.Env.PyImport_AddModuleRef(m, dK+68456)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[243]))) = dL
	if dL == 0 {
		k = cM
		l = 1
		goto a
	}
	dM = 0
	cN = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[240])))
	lQ = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[242])))
	lR = m.Env.PyObject_SetAttrString(m, lP, cN+88099, lQ)
	a = m.M
	if !(dM <= lR) {
		k = dM
		l = 1
		goto a
	}
	lS = m.G7
	cO = *(*int32)(unsafe.Add(a, uint32(lS)))
	if cO&-65536 == 51314688 {
		goto bz
	}
	dN = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(cO) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(cO)>>(uint(dN)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	cP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cP + 45250
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cP + 57703
	dO = b + 48
	lT = m.Env.PyOS_snprintf(m, dO, int32(200), cP+79118, b+dN)
	a = m.M
	dP = 1
	cQ = 0
	lU = m.Env.PyErr_WarnEx(m, cQ, dO, dP)
	a = m.M
	if lU < cQ {
		k = cQ
		l = dP
		goto a
	}
bz:
	dQ = 0
	lV = m.G1
	dR = m.Env.PyTuple_New(m, dQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[244]))) = dR
	if dR == 0 {
		k = dQ
		l = 1
		goto a
	}
	dS = 0
	dT = m.G1
	dU = m.Env.PyBytes_FromStringAndSize(m, dT+106951, dS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[245]))) = dU
	if dU == 0 {
		k = dS
		l = 1
		goto a
	}
	dV = 0
	dW = m.G1
	dX = m.Env.PyUnicode_FromStringAndSize(m, dW+106951, dV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[246]))) = dX
	if dX == 0 {
		k = dV
		l = 1
		goto a
	}
	cR = 0
	aa = m.Env.PyBytes_FromStringAndSize(m, cR, int32(8194))
	a = m.M
	if aa == cR {
		k = cR
		l = 1
		goto a
	}
	bx = aa + 16
	dY = 0
	dZ = dY
	cS = dY
bA:
	lW = m.G1
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(lW+421840+cS))))
	bd = dZ
	ce = lX | 65280
	aQ = cS + 1
bB:
	if ce&1 == 0 {
		goto bC
	}
	lY = m.G1
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(lY+421840+aQ))))
	*(*uint8)(unsafe.Add(a, uint32(bx+bd))) = uint8(lZ)
	d0 = 1
	cg = bd + d0
	ch = aQ + d0
bD:
	if 8194 <= uint32(cg) {
		goto bE
	}
	if ce&512 == 0 {
		dZ = cg
		cS = ch
		goto bA
	}
	bd = cg
	ce = int32(uint32(ce) >> 1)
	aQ = ch
	goto bB
bE:
	if ch != 2911 {
		goto bF
	}
	cX = 0
	ci = cX
	cY = cX
	cZ = cX
bG:
	l4 = m.G1
	l5 = int32(*(*uint16)(unsafe.Add(a, uint32(l4+421280+ci))))
	d4 = l5 & 1023
	d5 = 0
	cj = m.Env.PyUnicode_DecodeUTF8(m, bx+cY, d4, d5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cj
	if cj == d5 {
		ck = cj
		goto H
	}
	if uint32(cZ) < 32 {
		ck = cj
		goto H
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	l6 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ck = l6
H:
	if ck != 0 {
		goto bH
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < d6 {
		goto r
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = d7
	if d7 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
r:
	k = 0
	l = 1
	goto a
bC:
	d1 = aQ + 2
	l1 = m.G1
	d2 = l1 + 421840 + aQ
	d3 = int32(*(*int8)(unsafe.Add(a, uint32(d2))))
	cT = d3 & 255
	by = int32(*(*uint8)(unsafe.Add(a, uint32(d2+1))))
	if d3 <= -1 {
		goto bI
	}
	cU = d1
	cf = by
	cV = cT
I:
	cW = cf + 3
	if cW == 0 {
		goto bJ
	}
	base.MemoryCopy(m, bx+bd, bx+(bd-(cV+cf))+-3, cW)
bJ:
	cg = cW + bd
	ch = cU
	goto bD
bI:
	if !(base.I32_extend8_s(by) < 0) {
		cU = d1
		cf = by & 31
		cV = by<<2&384 + cT
		goto I
	}
	l2 = m.G1
	l3 = int32(*(*uint8)(unsafe.Add(a, uint32(l2+421840+aQ+2))))
	cU = aQ + 3
	cf = l3
	cV = by<<7&16256 + cT
	goto I
J:
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	k = lD
	l = lE
	goto a
bF:
	tu = m.G1
	tv = m.G6
	tw = *(*int32)(unsafe.Add(a, uint32(tv)))
	m.Env.PyErr_SetString(m, tw, tu+77622)
	a = m.M
	dA = 0
	dB = 1
	lB = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < lB {
		k = dA
		l = dB
		goto a
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = lC
	if lC != 0 {
		k = dA
		l = dB
		goto a
	}
	lD = dA
	lE = dB
	goto J
bK:
	l8 = m.G1
	aN = bx + d8
	ea = m.Env.PyBytes_FromStringAndSize(m, aN, int32(78))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[247]))) = ea
	if ea == 0 {
		goto h
	}
	l9 = m.G1
	eb = m.Env.PyBytes_FromStringAndSize(m, aN+78, int32(64))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[248]))) = eb
	if eb == 0 {
		goto h
	}
	ma = m.G1
	ec = m.Env.PyBytes_FromStringAndSize(m, aN+142, int32(69))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[249]))) = ec
	if ec == 0 {
		goto h
	}
	mb = m.G1
	ed = m.Env.PyBytes_FromStringAndSize(m, aN+211, int32(61))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[250]))) = ed
	if ed == 0 {
		goto h
	}
	mc = m.G1
	ee = m.Env.PyBytes_FromStringAndSize(m, aN+272, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[251]))) = ee
	if ee == 0 {
		goto h
	}
	md = m.G1
	ef = m.Env.PyBytes_FromStringAndSize(m, aN+280, int32(34))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[252]))) = ef
	if ef == 0 {
		goto h
	}
	me = m.G1
	eg = m.Env.PyBytes_FromStringAndSize(m, aN+314, int32(23))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[253]))) = eg
	if eg == 0 {
		goto h
	}
	mf = m.G1
	eh = m.Env.PyBytes_FromStringAndSize(m, aN+337, int32(32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[254]))) = eh
	if eh == 0 {
		goto h
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ei {
		goto K
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ej
	if ej != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
K:
	c0 = 180
bL:
	mg = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(mg+969380+c0)))
	mi = m.Env.PyObject_Hash(m, mh)
	a = m.M
	if mi == -1 {
		goto r
	}
	ek = c0 + 4
	if ek != 760 {
		c0 = ek
		goto bL
	}
	mj = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = mj
	el = 1
	bz = m.Env.PyTuple_Pack(m, el, b)
	a = m.M
	if bz == 0 {
		goto bM
	}
	em = m.G1
	en = Fn7139(m, 0, em+821328, bz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[255]))) = en
	eo = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < eo {
		eq = en
		goto bN
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = ep
	if ep != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
bO:
	mk = m.G1
	ml = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[255])))
	eq = ml
bN:
	if eq != 0 {
		goto L
	}
bM:
	mm = m.Env.PyErr_Occurred(m)
	a = m.M
	if mm == 0 {
		goto L
	}
	k = 1
	l = el
	goto a
bH:
	l7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(l7+969380+ci+180))) = ck
	d8 = cY + d4
	d9 = cZ + 1
	if d9 != 137 {
		ci = ci + 4
		cY = d8
		cZ = d9
		goto bG
	}
	goto bK
h:
	dy = 0
	dz = 1
	lz = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < lz {
		k = dy
		l = dz
		goto a
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = lA
	if lA == 0 {
		lD = dy
		lE = dz
		goto J
	}
	k = dy
	l = dz
	goto a
L:
	mn = m.Env.PyErr_Occurred(m)
	a = m.M
	if mn != 0 {
		goto e
	}
	c1 = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[255])))
	er = 0
	es = Fn7139(m, mo, c1+821416, er)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[256]))) = es
	if es == er {
		goto bP
	}
	et = m.G1
	eu = 0
	ev = Fn7139(m, eu, et+821436, eu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[257]))) = ev
	if ev != 0 {
		goto bQ
	}
bP:
	mp = m.Env.PyErr_Occurred(m)
	a = m.M
	if mp != 0 {
		goto e
	}
bQ:
	mq = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[258])))
	if mr == 0 {
		goto bR
	}
	c2 = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[240])))
	mt = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[259])))
	mu = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[260])))
	mv = m.Env.PyObject_SetAttr(m, ms, mt, mu)
	a = m.M
	if mv < 0 {
		goto e
	}
bR:
	c3 = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if c3 == 0 {
		goto e
	}
	mw = m.G1
	mx = m.Env.PyDict_GetItemString(m, c3, mw+45250)
	a = m.M
	if mx != 0 {
		goto bS
	}
	ew = m.G1
	my = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[240])))
	mz = m.Env.PyDict_SetItemString(m, c3, ew+45250, my)
	a = m.M
	if mz < 0 {
		goto e
	}
bS:
	aB = m.G1
	c4 = m.G9
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[261]))) = c4
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[262]))) = c4
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[263]))) = c4
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[264]))) = aB + 970104
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[265]))) = aB + 970024
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[266]))) = aB + 969988
	mA = Fn7140(m)
	a = m.M
	if mA < 0 {
		goto e
	}
	mB = Fn7141(m)
	a = m.M
	if mB < 0 {
		goto e
	}
	mC = Fn7142(m)
	a = m.M
	if mC < 0 {
		goto e
	}
	mD = Fn7143(m)
	a = m.M
	if mD < 0 {
		goto e
	}
	mE = Fn7144(m)
	a = m.M
	if mE < 0 {
		goto e
	}
	mF = Fn7145(m)
	a = m.M
	if mF < 0 {
		goto e
	}
	mG = Fn7146(m)
	a = m.M
	if mG < 0 {
		goto e
	}
	mH = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[267])))
	c5 = 0
	be = Fn7147(m, mI, c5, c5)
	a = m.M
	if be == c5 {
		goto e
	}
	c6 = 0
	ex = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[241])))
	mK = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[267])))
	mL = m.Env.PyDict_SetItem(m, mJ, mK, be)
	a = m.M
	if c6 <= mL {
		goto bT
	}
	F = 1
	G = be
	H = 0
	I = c6
d:
	ll = 0
	o = ll
	p = F
	q = G
	r = H
	s = I
	t = ll
c:
	e = o
	f = p
	c = q
	g = r
	h = s
	i = t
	j = 0
b:
	lm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < lm {
		goto M
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ln
	if ln != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	if h == 0 {
		b1 = e
		b2 = f
		b3 = g
		b4 = i
		b5 = j
		goto s
	}
	aq = e
	ar = f
	as = g
	at = h
	au = i
	av = j
i:
	lo = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < lo {
		b1 = aq
		b2 = ar
		b3 = as
		b4 = au
		b5 = av
		goto s
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = lp
	if lp != 0 {
		b1 = aq
		b2 = ar
		b3 = as
		b4 = au
		b5 = av
		goto s
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	b1 = aq
	b2 = ar
	b3 = as
	b4 = au
	b5 = av
s:
	if b3 == 0 {
		b6 = b1
		b7 = b2
		b8 = b4
		b9 = b5
		goto t
	}
	aw = b1
	ax = b2
	ay = b3
	az = b4
	aA = b5
j:
	lq = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < lq {
		b6 = aw
		b7 = ax
		b8 = az
		b9 = aA
		goto t
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = lr
	if lr != 0 {
		b6 = aw
		b7 = ax
		b8 = az
		b9 = aA
		goto t
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	b6 = aw
	b7 = ax
	b8 = az
	b9 = aA
t:
	if b6 == 0 {
		ca = b7
		cb = b8
		cc = b9
		goto u
	}
	cD = b6
	cE = b7
	cF = b8
	cG = b9
bU:
	ls = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < ls {
		ca = cE
		cb = cF
		cc = cG
		goto u
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = lt
	if lt != 0 {
		ca = cE
		cb = cF
		cc = cG
		goto u
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
	ca = cE
	cb = cF
	cc = cG
u:
	if cb == 0 {
		bb = ca
		bc = cc
		goto v
	}
	cH = ca
	cI = cb
	cJ = cc
bV:
	lu = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < lu {
		bb = cH
		bc = cJ
		goto v
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = lv
	if lv != 0 {
		bb = cH
		bc = cJ
		goto v
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
	bb = cH
	bc = cJ
v:
	cK = 1
	if bc == 0 {
		k = cK
		l = bb
		goto a
	}
	lw = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < lw {
		k = cK
		l = bb
		goto a
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = lx
	if lx != 0 {
		k = cK
		l = bb
		goto a
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	k = cK
	l = bb
	goto a
e:
	ly = 1
	k = ly
	l = ly
	goto a
bT:
	ey = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ey {
		goto N
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = ez
	if ez != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
N:
	eA = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mM
	eB = 1
	mN = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[269])))
	aR = Fn7147(m, mN, b+48, eB)
	a = m.M
	if aR == 0 {
		k = eB
		l = 2
		goto a
	}
	eC = 2
	mO = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[268])))
	bf = Fn7148(m, aR, eD)
	a = m.M
	if bf == 0 {
		F = eC
		G = aR
		H = 0
		I = c6
		goto d
	}
	eE = 0
	mP = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[241])))
	mR = m.Env.PyDict_SetItem(m, mQ, eD, bf)
	a = m.M
	if !(eE <= mR) {
		F = eC
		G = aR
		H = eE
		I = bf
		goto d
	}
	eF = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < eF {
		goto O
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = eG
	if eG != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
O:
	eH = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eH {
		goto P
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eI
	if eI != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
P:
	eJ = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mS
	eK = 1
	mT = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[271])))
	aS = Fn7147(m, mT, b+48, eK)
	a = m.M
	if aS == 0 {
		k = eK
		l = 3
		goto a
	}
	eL = 3
	mU = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[270])))
	bg = Fn7148(m, aS, eM)
	a = m.M
	if bg == 0 {
		ao = eL
		ap = aS
		goto f
	}
	eN = 0
	mV = m.G1
	mW = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[241])))
	mX = m.Env.PyDict_SetItem(m, mW, eM, bg)
	a = m.M
	if mX < eN {
		F = eL
		G = aS
		H = eN
		I = bg
		goto d
	}
	eO = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < eO {
		goto Q
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = eP
	if eP != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
Q:
	eQ = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eQ {
		goto R
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eR
	if eR != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
R:
	eS = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mY
	eT = 1
	mZ = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[273])))
	aT = Fn7147(m, mZ, b+48, eT)
	a = m.M
	if aT != 0 {
		goto bW
	}
	k = eT
	l = 5
	goto a
f:
	lk = 0
	F = ao
	G = ap
	H = lk
	I = lk
	goto d
bW:
	eU = 5
	m0 = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[272])))
	bh = Fn7148(m, aT, eV)
	a = m.M
	if bh == 0 {
		ao = eU
		ap = aT
		goto f
	}
	eW = 0
	m1 = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[241])))
	m3 = m.Env.PyDict_SetItem(m, m2, eV, bh)
	a = m.M
	if m3 < eW {
		F = eU
		G = aT
		H = eW
		I = bh
		goto d
	}
	eX = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < eX {
		goto S
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = eY
	if eY != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
S:
	eZ = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eZ {
		goto T
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = e0
	if e0 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
T:
	e1 = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = m4
	e2 = 1
	m5 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[275])))
	aU = Fn7147(m, m5, b+48, e2)
	a = m.M
	if aU == 0 {
		k = e2
		l = 6
		goto a
	}
	e3 = 6
	m6 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[274])))
	bi = Fn7148(m, aU, e4)
	a = m.M
	if bi == 0 {
		ao = e3
		ap = aU
		goto f
	}
	e5 = 0
	m7 = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[241])))
	m9 = m.Env.PyDict_SetItem(m, m8, e4, bi)
	a = m.M
	if m9 < e5 {
		F = e3
		G = aU
		H = e5
		I = bi
		goto d
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < e6 {
		goto U
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = e7
	if e7 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
U:
	e8 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < e8 {
		goto V
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = e9
	if e9 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
V:
	fa = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = na
	fb = 1
	nb = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[277])))
	aV = Fn7147(m, nb, b+48, fb)
	a = m.M
	if aV == 0 {
		k = fb
		l = 7
		goto a
	}
	fc = 7
	nc = m.G1
	nd = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[276])))
	bj = Fn7148(m, aV, nd)
	a = m.M
	if bj == 0 {
		ao = fc
		ap = aV
		goto f
	}
	fd = 0
	fe = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[241])))
	nf = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[278])))
	ng = m.Env.PyDict_SetItem(m, ne, nf, bj)
	a = m.M
	if ng < fd {
		F = fc
		G = aV
		H = fd
		I = bj
		goto d
	}
	ff = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < ff {
		goto W
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fg
	if fg != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
W:
	fh = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fh {
		goto X
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fi
	if fi != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
X:
	fj = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nh
	fk = 1
	ni = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[277])))
	aW = Fn7147(m, ni, b+48, fk)
	a = m.M
	if aW == 0 {
		k = fk
		l = 8
		goto a
	}
	fl = 8
	nj = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[279])))
	bk = Fn7148(m, aW, nk)
	a = m.M
	if bk == 0 {
		ao = fl
		ap = aW
		goto f
	}
	fm = 0
	fn = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[241])))
	nm = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[280])))
	nn = m.Env.PyDict_SetItem(m, nl, nm, bk)
	a = m.M
	if nn < fm {
		F = fl
		G = aW
		H = fm
		I = bk
		goto d
	}
	fo = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fo {
		goto Y
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fp
	if fp != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
Y:
	fq = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fq {
		goto Z
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fr
	if fr != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
Z:
	fs = m.G1
	no = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = no
	ft = 1
	np = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[282])))
	aX = Fn7147(m, np, b+48, ft)
	a = m.M
	if aX == 0 {
		k = ft
		l = 9
		goto a
	}
	fu = 9
	nq = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[281])))
	bl = Fn7148(m, aX, fv)
	a = m.M
	if bl == 0 {
		ao = fu
		ap = aX
		goto f
	}
	fw = 0
	nr = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[241])))
	nt = m.Env.PyDict_SetItem(m, ns, fv, bl)
	a = m.M
	if nt < fw {
		F = fu
		G = aX
		H = fw
		I = bl
		goto d
	}
	fx = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fx {
		goto aa
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = fy
	if fy != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aa:
	fz = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fz {
		goto ab
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fA
	if fA != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
ab:
	fB = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nu
	fC = 1
	nv = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[284])))
	aY = Fn7147(m, nv, b+48, fC)
	a = m.M
	if aY == 0 {
		k = fC
		l = 10
		goto a
	}
	fD = 10
	nw = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[283])))
	bm = Fn7148(m, aY, fE)
	a = m.M
	if bm == 0 {
		ao = fD
		ap = aY
		goto f
	}
	fF = 0
	nx = m.G1
	ny = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[241])))
	nz = m.Env.PyDict_SetItem(m, ny, fE, bm)
	a = m.M
	if nz < fF {
		F = fD
		G = aY
		H = fF
		I = bm
		goto d
	}
	fG = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fG {
		goto ac
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = fH
	if fH != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
ac:
	fI = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fI {
		goto ad
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fJ
	if fJ != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
ad:
	fK = m.G1
	nA = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nA
	fL = 1
	nB = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[286])))
	aZ = Fn7147(m, nB, b+48, fL)
	a = m.M
	if aZ == 0 {
		k = fL
		l = 11
		goto a
	}
	fM = 11
	nC = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[285])))
	bn = Fn7148(m, aZ, fN)
	a = m.M
	if bn == 0 {
		ao = fM
		ap = aZ
		goto f
	}
	fO = 0
	nD = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[241])))
	nF = m.Env.PyDict_SetItem(m, nE, fN, bn)
	a = m.M
	if nF < fO {
		F = fM
		G = aZ
		H = fO
		I = bn
		goto d
	}
	fP = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fP {
		goto ae
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = fQ
	if fQ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
ae:
	fR = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fR {
		goto af
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fS
	if fS != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
af:
	fT = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nG
	fU = 1
	nH = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[288])))
	a0 = Fn7147(m, nH, b+48, fU)
	a = m.M
	if a0 == 0 {
		k = fU
		l = 12
		goto a
	}
	fV = 12
	nI = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[287])))
	bo = Fn7148(m, a0, fW)
	a = m.M
	if bo == 0 {
		ao = fV
		ap = a0
		goto f
	}
	fX = 0
	nJ = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[241])))
	nL = m.Env.PyDict_SetItem(m, nK, fW, bo)
	a = m.M
	if nL < fX {
		F = fV
		G = a0
		H = fX
		I = bo
		goto d
	}
	fY = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fY {
		goto ag
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = fZ
	if fZ != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
ag:
	f0 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < f0 {
		goto ah
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = f1
	if f1 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
ah:
	f2 = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nM
	c7 = 1
	nN = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[290])))
	a1 = Fn7147(m, nN, b+48, c7)
	a = m.M
	if a1 == 0 {
		k = c7
		l = 13
		goto a
	}
	f3 = 13
	nO = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[289])))
	bp = Fn7148(m, a1, f4)
	a = m.M
	if bp == 0 {
		ao = f3
		ap = a1
		goto f
	}
	f5 = 0
	nP = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[241])))
	nR = m.Env.PyDict_SetItem(m, nQ, f4, bp)
	a = m.M
	if nR < f5 {
		F = f3
		G = a1
		H = f5
		I = bp
		goto d
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < f6 {
		goto ai
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = f7
	if f7 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
ai:
	f8 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < f8 {
		goto aj
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = f9
	if f9 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aj:
	nS = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[285])))
	bq = Fn7149(m, nT)
	a = m.M
	if bq == 0 {
		k = c7
		l = 16
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bq
	ga = 16
	gb = 0
	L = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if L != 0 {
		goto bX
	}
	cv = gb
	cw = ga
	cx = bq
	cy = 0
w:
	le = 0
	o = cv
	p = cw
	q = cx
	r = le
	s = cy
	t = le
	goto c
ak:
	lj = 0
	o = W
	p = a2
	q = ab
	r = S
	s = lj
	t = lj
	goto c
o:
	li = 0
	aq = cz
	ar = cA
	as = cB
	at = cC
	au = li
	av = li
	goto i
al:
	cz = T
	cA = 29
	cB = ac
	cC = X
	goto o
am:
	cz = 0
	cA = lf
	cB = lg
	cC = lh
	goto o
bX:
	gc = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gc {
		goto an
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gd
	if gd != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
an:
	ge = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ge {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ge + 1
bY:
	S = Fn7150(m, L)
	a = m.M
	if S == 0 {
		cv = gb
		cw = ga
		cx = L
		cy = L
		goto w
	}
	gf = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gf {
		goto ao
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gg
	if gg != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ao:
	ab = Fn7151(m, S)
	a = m.M
	if ab == 0 {
		cz = 0
		cA = 16
		cB = S
		cC = L
		goto o
	}
	a2 = 16
	c8 = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[291])))
	nU = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[292])))
	nV = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[293])))
	W = Fn7152(m, ab, S, gh, gh, nU, nV)
	a = m.M
	if W == 0 {
		F = a2
		G = ab
		H = S
		I = L
		goto d
	}
	if S == L {
		goto bZ
	}
	gi = 0
	nW = m.G1
	nX = m.Env.PyDict_SetItemString(m, W, nW+88431, L)
	a = m.M
	if nX < gi {
		o = W
		p = a2
		q = ab
		r = S
		s = L
		t = gi
		goto c
	}
bZ:
	gj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gj {
		goto ap
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gk
	if gk != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ap:
	af = m.Env.PyDict_New(m)
	a = m.M
	if af == 0 {
		goto ak
	}
	gl = 0
	gm = m.G1
	nY = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[294])))
	nZ = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[295])))
	n0 = m.Env.PyDict_SetItem(m, af, nY, nZ)
	a = m.M
	if n0 < gl {
		o = W
		p = a2
		q = ab
		r = S
		s = af
		t = gl
		goto c
	}
	gn = 0
	gp = m.G1
	n1 = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[296])))
	n2 = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[297])))
	n3 = m.Env.PyDict_SetItem(m, af, n1, n2)
	a = m.M
	if n3 < gn {
		o = W
		p = a2
		q = ab
		r = S
		s = af
		t = gn
		goto c
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	n5 = m.G9
	n6 = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[298])))
	if n4 != n5 {
		goto b0
	}
	n7 = m.Env.PyDict_SetItem(m, W, gq, af)
	a = m.M
	gr = n7
b1:
	gs = 0
	if gr < gs {
		o = W
		p = a2
		q = ab
		r = S
		s = af
		t = gs
		goto c
	}
	gt = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gt {
		goto aq
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gu
	if gu != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aq:
	n9 = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[291])))
	a3 = Fn7153(m, ab, oa, S, W)
	a = m.M
	if a3 == 0 {
		goto ak
	}
	ob = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a3)
	a = m.M
	gv = 0
	gw = m.G1
	oc = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[241])))
	od = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[291])))
	oe = m.Env.PyDict_SetItem(m, oc, od, a3)
	a = m.M
	if oe < gv {
		o = W
		p = a2
		q = ab
		r = S
		s = a3
		t = gv
		goto c
	}
	gx = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gx {
		goto ar
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gy
	if gy != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
ar:
	gz = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gz {
		goto as
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gA
	if gA != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
as:
	gB = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gB {
		goto at
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gC
	if gC != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
at:
	gD = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gD {
		goto au
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gE
	if gE != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
au:
	of = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[285])))
	br = Fn7149(m, og)
	a = m.M
	if br != 0 {
		goto b2
	}
	k = 1
	l = 29
	goto a
b0:
	n8 = m.Env.PyObject_SetItem(m, W, gq, af)
	a = m.M
	gr = n8
	goto b1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = br
	N = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if N != 0 {
		goto b3
	}
	k6 = 29
	k7 = br
	k8 = 0
b4:
	k9 = 0
	aw = k9
	ax = k6
	ay = k7
	az = k9
	aA = k8
	goto j
l:
	e = B
	f = 72
	c = n
	g = bZ
	h = y
	i = b0
	j = 0
	goto b
m:
	e = B
	f = 72
	c = n
	g = Y
	h = y
	i = ad
	j = bY
	goto b
av:
	e = B
	f = 84
	c = n
	g = ld
	h = y
	i = 0
	j = aO
	goto b
x:
	e = B
	f = 87
	c = n
	g = dw
	h = y
	i = dx
	j = 0
	goto b
y:
	e = B
	f = 94
	c = n
	g = dv
	h = y
	i = 0
	j = aG
	goto b
n:
	e = bU
	f = 107
	c = v
	g = bV
	h = bW
	i = bX
	j = 0
	goto b
p:
	lc = 0
	o = lc
	p = cr
	q = cs
	r = lc
	s = ct
	t = cu
	goto c
k:
	e = a9
	f = 256
	c = J
	g = A
	h = ba
	i = D
	j = 0
	goto b
q:
	e = cp
	f = 305
	c = J
	g = A
	h = cq
	i = D
	j = 0
	goto b
b5:
	la = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < la {
		goto g
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = lb
	if lb != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	goto g
b3:
	gF = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < gF {
		goto aw
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = gG
	if gG != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aw:
	gH = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gH {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = gH + 1
b6:
	cl = 29
	T = Fn7150(m, N)
	a = m.M
	if T == 0 {
		F = cl
		G = N
		H = N
		I = 0
		goto d
	}
	gI = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gI {
		goto ax
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gJ
	if gJ != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ax:
	gK = 0
	ac = Fn7151(m, T)
	a = m.M
	if ac == 0 {
		gL = 0
		o = T
		p = cl
		q = N
		r = gL
		s = gL
		t = gK
		goto c
	}
	c9 = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[299])))
	oh = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[292])))
	oi = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[300])))
	X = Fn7152(m, ac, T, gM, gM, oh, oi)
	a = m.M
	if X == 0 {
		o = T
		p = cl
		q = N
		r = ac
		s = 0
		t = gK
		goto c
	}
	if T == N {
		goto b7
	}
	gN = 0
	oj = m.G1
	ok = m.Env.PyDict_SetItemString(m, X, oj+88431, N)
	a = m.M
	if ok < gN {
		o = T
		p = cl
		q = N
		r = ac
		s = X
		t = gN
		goto c
	}
b7:
	gO = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gO {
		goto ay
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gP
	if gP != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ay:
	ag = m.Env.PyDict_New(m)
	a = m.M
	if ag == 0 {
		goto al
	}
	gQ = 0
	da = 29
	gR = m.G1
	ol = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[301])))
	om = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[302])))
	on = m.Env.PyDict_SetItem(m, ag, ol, om)
	a = m.M
	if on < gQ {
		o = T
		p = da
		q = ag
		r = ac
		s = X
		t = gQ
		goto c
	}
	gS = 0
	gT = m.G1
	oo = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[303])))
	op = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[304])))
	oq = m.Env.PyDict_SetItem(m, ag, oo, op)
	a = m.M
	if oq < gS {
		o = T
		p = da
		q = ag
		r = ac
		s = X
		t = gS
		goto c
	}
	or = *(*int32)(unsafe.Add(a, uint32(X)+4))
	os = m.G9
	ot = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(ot)+uint32(_consts[298])))
	if or != os {
		goto b8
	}
	ou = m.Env.PyDict_SetItem(m, X, gU, ag)
	a = m.M
	gV = ou
b9:
	gW = 0
	if gV < gW {
		o = T
		p = da
		q = ag
		r = ac
		s = X
		t = gW
		goto c
	}
	gX = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gX {
		goto az
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gY
	if gY != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
az:
	ow = m.G1
	ox = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[299])))
	a4 = Fn7153(m, ac, ox, T, X)
	a = m.M
	if a4 == 0 {
		goto al
	}
	oy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a4)
	a = m.M
	gZ = 0
	g0 = m.G1
	oz = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[241])))
	oA = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[299])))
	oB = m.Env.PyDict_SetItem(m, oz, oA, a4)
	a = m.M
	if gZ <= oB {
		goto ca
	}
	o = T
	p = 29
	q = a4
	r = ac
	s = X
	t = gZ
	goto c
b8:
	ov = m.Env.PyObject_SetItem(m, X, gU, ag)
	a = m.M
	gV = ov
	goto b9
ca:
	g1 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < g1 {
		goto aA
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = g2
	if g2 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aA:
	g3 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < g3 {
		goto aB
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = g4
	if g4 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aB:
	g5 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < g5 {
		goto aC
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = g6
	if g6 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aC:
	g7 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < g7 {
		goto aD
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = g8
	if g8 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aD:
	oC = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[281])))
	bs = Fn7149(m, oD)
	a = m.M
	if bs == 0 {
		k = 1
		l = 69
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bs
	O = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if O == 0 {
		g9 = 0
		cD = bs
		cE = 69
		cF = g9
		cG = g9
		goto bU
	}
	ha = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ha {
		goto aE
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = hb
	if hb != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
aE:
	hc = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < hc {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = hc + 1
cb:
	y = Fn7150(m, O)
	a = m.M
	if y == 0 {
		hd = 0
		aw = O
		ax = 69
		ay = O
		az = hd
		aA = hd
		goto j
	}
	he = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < he {
		goto aF
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = hf
	if hf != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aF:
	hg = 69
	B = Fn7151(m, y)
	a = m.M
	if B == 0 {
		lf = hg
		lg = O
		lh = y
		goto am
	}
	hh = 0
	hi = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[276])))
	oE = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[292])))
	n = Fn7152(m, B, y, hj, hj, oE, hh)
	a = m.M
	if n == 0 {
		aq = B
		ar = hg
		as = O
		at = y
		au = hh
		av = 0
		goto i
	}
	if y == O {
		goto cc
	}
	hk = 0
	oF = m.G1
	oG = m.Env.PyDict_SetItemString(m, n, oF+88431, O)
	a = m.M
	if !(hk <= oG) {
		o = B
		p = 69
		q = n
		r = O
		s = y
		t = hk
		goto c
	}
cc:
	hl = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < hl {
		goto aG
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = hm
	if hm != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aG:
	bA = 69
	aC = m.Env.PyDict_New(m)
	a = m.M
	if aC == 0 {
		cv = B
		cw = bA
		cx = n
		cy = y
		goto w
	}
	hn = 0
	ho = m.G1
	oH = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[305])))
	oI = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[278])))
	oJ = m.Env.PyDict_SetItem(m, aC, oH, oI)
	a = m.M
	if oJ < hn {
		o = B
		p = bA
		q = n
		r = aC
		s = y
		t = hn
		goto c
	}
	oK = *(*int32)(unsafe.Add(a, uint32(n)+4))
	oL = m.G9
	oM = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[298])))
	if oK != oL {
		goto cd
	}
	oN = m.Env.PyDict_SetItem(m, n, hp, aC)
	a = m.M
	hq = oN
ce:
	hr = 0
	if hq < hr {
		o = B
		p = bA
		q = n
		r = aC
		s = y
		t = hr
		goto c
	}
	hs = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < hs {
		goto aH
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ht
	if ht != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aH:
	Y = m.Env.PyDict_New(m)
	a = m.M
	if Y != 0 {
		goto cf
	}
	hu = 0
	bZ = hu
	b0 = hu
	goto l
cd:
	oO = m.Env.PyObject_SetItem(m, n, hp, aC)
	a = m.M
	hq = oO
	goto ce
cf:
	hv = 0
	oP = m.G1
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[306])))
	oR = m.G5
	oS = m.Env.PyDict_SetItem(m, Y, oQ, oR)
	a = m.M
	if oS < hv {
		bZ = Y
		b0 = hv
		goto l
	}
	hw = 0
	oT = m.G1
	oU = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[307])))
	oV = m.G5
	oW = m.Env.PyDict_SetItem(m, Y, oU, oV)
	a = m.M
	if oW < hw {
		bZ = Y
		b0 = hw
		goto l
	}
	db = 0
	oX = m.G1
	oY = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[308])))
	oZ = m.G26
	o0 = m.Env.PyDict_SetItem(m, Y, oY, oZ)
	a = m.M
	if o0 < db {
		bZ = Y
		b0 = db
		goto l
	}
	ad = m.Env.PyDict_New(m)
	a = m.M
	if ad == 0 {
		bZ = Y
		b0 = db
		goto l
	}
	hx = 0
	hy = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[301])))
	o2 = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[309])))
	o3 = m.Env.PyDict_SetItem(m, ad, o1, o2)
	a = m.M
	if o3 < hx {
		bY = hx
		goto m
	}
	hz = 0
	hA = m.G1
	o4 = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[306])))
	o5 = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[310])))
	o6 = m.Env.PyDict_SetItem(m, ad, o4, o5)
	a = m.M
	if o6 < hz {
		bY = hz
		goto m
	}
	hB = 0
	hC = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[307])))
	o8 = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[310])))
	o9 = m.Env.PyDict_SetItem(m, ad, o7, o8)
	a = m.M
	if o9 < hB {
		bY = hB
		goto m
	}
	hD = 0
	hE = m.G1
	pa = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[308])))
	pb = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[311])))
	pc = m.Env.PyDict_SetItem(m, ad, pa, pb)
	a = m.M
	if pc < hD {
		bY = hD
		goto m
	}
	dc = 0
	bB = m.G1
	pd = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[312])))
	pe = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[292])))
	pf = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[241])))
	pg = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[313])))
	ak = Fn7154(m, bB+821152, dc, pd, pe, pf, pg)
	a = m.M
	if ak == dc {
		bY = dc
		goto m
	}
	ph = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+68)) = Y
	hF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hF {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = hF + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(ak)+76)) = ad
	hG = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hG {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = hG + 1
ch:
	hH = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hH {
		goto aI
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hI
	if hI != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aI:
	hJ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hJ {
		goto aJ
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = hK
	if hK != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aJ:
	pi = *(*int32)(unsafe.Add(a, uint32(n)+4))
	pj = m.G9
	pk = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[314])))
	if pi != pj {
		goto ci
	}
	pl = m.Env.PyDict_SetItem(m, n, hL, ak)
	a = m.M
	hM = pl
cj:
	hN = 0
	if hN <= hM {
		goto ck
	}
	e = B
	f = 72
	c = n
	g = hN
	h = y
	i = 0
	j = ak
	goto b
ci:
	pm = m.Env.PyObject_SetItem(m, n, hL, ak)
	a = m.M
	hM = pm
	goto cj
ck:
	hO = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hO {
		goto aK
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hP
	if hP != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aK:
	aO = m.Env.PyDict_New(m)
	a = m.M
	if aO != 0 {
		goto cl
	}
	hQ = 0
	hW = hQ
	hX = hQ
cm:
	e = B
	f = 84
	c = n
	g = hW
	h = y
	i = hX
	j = 0
	goto b
cn:
	hY = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < hY {
		goto aL
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = hZ
	if hZ != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aL:
	aE = m.Env.PyDict_New(m)
	a = m.M
	if aE != 0 {
		goto co
	}
	h0 = 0
	dw = h0
	dx = h0
	goto x
cl:
	hR = 0
	hS = m.G1
	pn = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[315])))
	po = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[316])))
	pp = m.Env.PyDict_SetItem(m, aO, pn, po)
	a = m.M
	if pp < hR {
		ld = hR
		goto av
	}
	dd = 0
	bC = m.G1
	pq = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[317])))
	pr = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[292])))
	ps = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[241])))
	pt = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[318])))
	aD = Fn7154(m, bC+821168, dd, pq, pr, ps, pt)
	a = m.M
	if aD == dd {
		ld = dd
		goto av
	}
	pu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+76)) = aO
	bD = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bD {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bD + 1
	if bD == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bD
	if bD != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
z:
	pv = *(*int32)(unsafe.Add(a, uint32(n)+4))
	pw = m.G9
	px = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(px)+uint32(_consts[319])))
	if pv != pw {
		goto cp
	}
	py = m.Env.PyDict_SetItem(m, n, hT, aD)
	a = m.M
	hU = py
cq:
	hV = 0
	if hV <= hU {
		goto cn
	}
	hW = hV
	hX = aD
	goto cm
cp:
	pz = m.Env.PyObject_SetItem(m, n, hT, aD)
	a = m.M
	hU = pz
	goto cq
co:
	h1 = 0
	h2 = m.G1
	pA = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[315])))
	pB = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[274])))
	pC = m.Env.PyDict_SetItem(m, aE, pA, pB)
	a = m.M
	if pC < h1 {
		dw = h1
		dx = aE
		goto x
	}
	de = 0
	bE = m.G1
	pD = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[320])))
	pE = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[292])))
	pF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[241])))
	pG = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[321])))
	aF = Fn7154(m, bE+821184, de, pD, pE, pF, pG)
	a = m.M
	if aF == de {
		dw = de
		dx = aE
		goto x
	}
	pH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+76)) = aE
	bF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bF {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bF + 1
	if bF == 1073741823 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bF
	if bF != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
A:
	pI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	pJ = m.G9
	pK = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[322])))
	if pI != pJ {
		goto cr
	}
	pL = m.Env.PyDict_SetItem(m, n, h3, aF)
	a = m.M
	h4 = pL
cs:
	h5 = 0
	if h5 <= h4 {
		goto ct
	}
	e = B
	f = 87
	c = n
	g = h5
	h = y
	i = 0
	j = aF
	goto b
cr:
	pM = m.Env.PyObject_SetItem(m, n, h3, aF)
	a = m.M
	h4 = pM
	goto cs
ct:
	h6 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < h6 {
		goto aM
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = h7
	if h7 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aM:
	aG = m.Env.PyDict_New(m)
	a = m.M
	if aG != 0 {
		goto cu
	}
	h8 = 0
	ig = h8
	ih = h8
cv:
	e = B
	f = 94
	c = n
	g = ig
	h = y
	i = ih
	j = 0
	goto b
cw:
	ii = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ii {
		goto aN
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ij
	if ij != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aN:
	p3 = m.G1
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[276])))
	a5 = Fn7153(m, B, p4, y, n)
	a = m.M
	if a5 == 0 {
		cv = B
		cw = bA
		cx = n
		cy = y
		goto w
	}
	p5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a5)
	a = m.M
	ik = 0
	il = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[241])))
	p7 = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[276])))
	p8 = m.Env.PyDict_SetItem(m, p6, p7, a5)
	a = m.M
	if p8 < ik {
		o = B
		p = bA
		q = n
		r = ik
		s = y
		t = a5
		goto c
	}
	im = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < im {
		goto aO
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = in
	if in != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aO:
	io = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < io {
		goto aP
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ip
	if ip != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aP:
	iq = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < iq {
		goto aQ
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ir
	if ir != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aQ:
	is = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < is {
		goto aR
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = it
	if it != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aR:
	p9 = m.G1
	qa = *(*int32)(unsafe.Add(a, uint32(p9)+uint32(_consts[276])))
	bt = Fn7149(m, qa)
	a = m.M
	if bt != 0 {
		goto cx
	}
	k = 1
	l = 107
	goto a
cu:
	h9 = 0
	ia = m.G1
	pN = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[323])))
	pO = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[287])))
	pP = m.Env.PyDict_SetItem(m, aG, pN, pO)
	a = m.M
	if pP < h9 {
		dv = h9
		goto y
	}
	df = 0
	ib = m.G1
	pQ = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[315])))
	pR = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[324])))
	pS = m.Env.PyDict_SetItem(m, aG, pQ, pR)
	a = m.M
	if pS < df {
		dv = df
		goto y
	}
	bG = m.G1
	pT = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[325])))
	pU = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[292])))
	pV = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[241])))
	pW = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[326])))
	aH = Fn7154(m, bG+821200, 8, pT, pU, pV, pW)
	a = m.M
	if aH == 0 {
		dv = df
		goto y
	}
	pX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+76)) = aG
	bH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bH {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bH + 1
	if bH == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bH
	if bH != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
B:
	pY = *(*int32)(unsafe.Add(a, uint32(n)+4))
	pZ = m.G9
	p0 = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[327])))
	if pY != pZ {
		goto cy
	}
	p1 = m.Env.PyDict_SetItem(m, n, ic, aH)
	a = m.M
	id = p1
cz:
	ie = 0
	if ie <= id {
		goto cw
	}
	ig = ie
	ih = aH
	goto cv
cy:
	p2 = m.Env.PyObject_SetItem(m, n, ic, aH)
	a = m.M
	id = p2
	goto cz
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bt
	iu = 107
	dg = 0
	P = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if P == dg {
		lf = iu
		lg = dg
		lh = bt
		goto am
	}
	iv = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < iv {
		goto aS
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = iw
	if iw != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
aS:
	ix = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ix {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ix + 1
cA:
	v = Fn7150(m, P)
	a = m.M
	if v == 0 {
		cz = P
		cA = iu
		cB = dg
		cC = P
		goto o
	}
	iy = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < iy {
		goto aT
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = iz
	if iz != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aT:
	iA = 0
	u = Fn7151(m, v)
	a = m.M
	if u == 0 {
		iB = 0
		bU = P
		bV = iA
		bW = iB
		bX = iB
		goto n
	}
	dh = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[328])))
	qb = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[292])))
	qc = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[329])))
	d = Fn7152(m, u, v, iC, iC, qb, qc)
	a = m.M
	if d == 0 {
		bU = P
		bV = iA
		bW = u
		bX = 0
		goto n
	}
	if v == P {
		goto cB
	}
	iD = 0
	qd = m.G1
	qe = m.Env.PyDict_SetItemString(m, d, qd+88431, P)
	a = m.M
	if qe < iD {
		bU = P
		bV = iD
		bW = u
		bX = d
		goto n
	}
cB:
	iE = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < iE {
		goto aU
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = iF
	if iF != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aU:
	ae = 142
	C = m.Env.PyDict_New(m)
	a = m.M
	if C == 0 {
		cr = ae
		cs = v
		ct = u
		cu = d
		goto p
	}
	iG = 0
	qf = m.G1
	qg = *(*int32)(unsafe.Add(a, uint32(qf)+uint32(_consts[306])))
	qh = m.G5
	qi = m.Env.PyDict_SetItem(m, C, qg, qh)
	a = m.M
	if qi < iG {
		o = C
		p = ae
		q = v
		r = iG
		s = u
		t = d
		goto c
	}
	iH = 0
	qj = m.G1
	qk = *(*int32)(unsafe.Add(a, uint32(qj)+uint32(_consts[330])))
	ql = m.G5
	qm = m.Env.PyDict_SetItem(m, C, qk, ql)
	a = m.M
	if qm < iH {
		o = C
		p = ae
		q = v
		r = iH
		s = u
		t = d
		goto c
	}
	iI = 0
	qn = m.G1
	qo = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[307])))
	qp = m.G5
	qq = m.Env.PyDict_SetItem(m, C, qo, qp)
	a = m.M
	if qq < iI {
		o = C
		p = ae
		q = v
		r = iI
		s = u
		t = d
		goto c
	}
	di = 0
	qr = m.G1
	qs = *(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[308])))
	qt = m.G26
	qu = m.Env.PyDict_SetItem(m, C, qs, qt)
	a = m.M
	if qu < di {
		o = C
		p = ae
		q = v
		r = di
		s = u
		t = d
		goto c
	}
	U = m.Env.PyDict_New(m)
	a = m.M
	if U == 0 {
		o = C
		p = ae
		q = v
		r = di
		s = u
		t = d
		goto c
	}
	iJ = 0
	iK = m.G1
	qv = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[306])))
	qw = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[331])))
	qx = m.Env.PyDict_SetItem(m, U, qv, qw)
	a = m.M
	if qx < iJ {
		e = C
		f = ae
		c = v
		g = iJ
		h = u
		i = d
		j = U
		goto b
	}
	iL = 0
	iM = m.G1
	qy = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[330])))
	qz = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[332])))
	qA = m.Env.PyDict_SetItem(m, U, qy, qz)
	a = m.M
	if qA < iL {
		e = C
		f = ae
		c = v
		g = iL
		h = u
		i = d
		j = U
		goto b
	}
	iN = 0
	iO = m.G1
	qB = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[307])))
	qC = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[333])))
	qD = m.Env.PyDict_SetItem(m, U, qB, qC)
	a = m.M
	if qD < iN {
		e = C
		f = ae
		c = v
		g = iN
		h = u
		i = d
		j = U
		goto b
	}
	iP = 0
	iQ = m.G1
	qE = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[308])))
	qF = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[334])))
	qG = m.Env.PyDict_SetItem(m, U, qE, qF)
	a = m.M
	if qG < iP {
		e = C
		f = ae
		c = v
		g = iP
		h = u
		i = d
		j = U
		goto b
	}
	dj = 0
	bI = m.G1
	qH = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[335])))
	qI = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[292])))
	qJ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[241])))
	qK = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[336])))
	al = Fn7154(m, bI+821216, dj, qH, qI, qJ, qK)
	a = m.M
	if al == dj {
		e = C
		f = ae
		c = v
		g = dj
		h = u
		i = d
		j = U
		goto b
	}
	qL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+68)) = C
	iR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < iR {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = iR + 1
cC:
	*(*int32)(unsafe.Add(a, uint32(al)+76)) = U
	iS = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < iS {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = iS + 1
cD:
	iT = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < iT {
		goto aV
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = iU
	if iU != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aV:
	iV = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < iV {
		goto aW
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = iW
	if iW != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aW:
	qM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	qN = m.G9
	qO = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(qO)+uint32(_consts[314])))
	if qM != qN {
		goto cE
	}
	qP = m.Env.PyDict_SetItem(m, d, iX, al)
	a = m.M
	iY = qP
cF:
	iZ = 0
	if iZ <= iY {
		goto cG
	}
	o = iZ
	p = ae
	q = v
	r = al
	s = u
	t = d
	goto c
cE:
	qQ = m.Env.PyObject_SetItem(m, d, iX, al)
	a = m.M
	iY = qQ
	goto cF
cG:
	i0 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < i0 {
		goto aX
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = i1
	if i1 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aX:
	cm = 199
	aI = m.Env.PyDict_New(m)
	a = m.M
	if aI == 0 {
		cr = cm
		cs = v
		ct = u
		cu = d
		goto p
	}
	i2 = 0
	i3 = m.G1
	qR = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[315])))
	qS = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[316])))
	qT = m.Env.PyDict_SetItem(m, aI, qR, qS)
	a = m.M
	if qT < i2 {
		o = i2
		p = cm
		q = v
		r = aI
		s = u
		t = d
		goto c
	}
	dk = 0
	bJ = m.G1
	qU = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[337])))
	qV = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[292])))
	qW = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[241])))
	qX = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[338])))
	aJ = Fn7154(m, bJ+821232, dk, qU, qV, qW, qX)
	a = m.M
	if aJ == dk {
		o = dk
		p = cm
		q = v
		r = aI
		s = u
		t = d
		goto c
	}
	qY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+76)) = aI
	bK = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bK {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bK + 1
	if bK == 1073741823 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bK
	if bK != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
C:
	qZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	q0 = m.G9
	q1 = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[319])))
	if qZ != q0 {
		goto cH
	}
	q2 = m.Env.PyDict_SetItem(m, d, i4, aJ)
	a = m.M
	i5 = q2
cI:
	i6 = 0
	if i6 <= i5 {
		goto cJ
	}
	e = 0
	f = cm
	c = v
	g = i6
	h = u
	i = d
	j = aJ
	goto b
cH:
	q3 = m.Env.PyObject_SetItem(m, d, i4, aJ)
	a = m.M
	i5 = q3
	goto cI
cJ:
	i7 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < i7 {
		goto aY
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = i8
	if i8 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aY:
	bL = 204
	ah = m.Env.PyDict_New(m)
	a = m.M
	if ah == 0 {
		cr = bL
		cs = v
		ct = u
		cu = d
		goto p
	}
	i9 = 0
	ja = m.G1
	q4 = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[323])))
	q5 = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[287])))
	q6 = m.Env.PyDict_SetItem(m, ah, q4, q5)
	a = m.M
	if !(i9 <= q6) {
		e = 0
		f = bL
		c = v
		g = i9
		h = u
		i = d
		j = ah
		goto b
	}
	dl = 0
	jb = m.G1
	q7 = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[315])))
	q8 = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[339])))
	q9 = m.Env.PyDict_SetItem(m, ah, q7, q8)
	a = m.M
	if !(dl <= q9) {
		e = 0
		f = bL
		c = v
		g = dl
		h = u
		i = d
		j = ah
		goto b
	}
	bM = m.G1
	ra = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[340])))
	rb = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[292])))
	rc = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[241])))
	rd = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[341])))
	aK = Fn7154(m, bM+821248, 8, ra, rb, rc, rd)
	a = m.M
	if aK == 0 {
		e = 0
		f = bL
		c = v
		g = dl
		h = u
		i = d
		j = ah
		goto b
	}
	re = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+76)) = ah
	bN = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bN {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bN + 1
	if bN == 1073741823 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bN
	if bN != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
D:
	rf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	rg = m.G9
	rh = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[327])))
	if rf != rg {
		goto cK
	}
	ri = m.Env.PyDict_SetItem(m, d, jc, aK)
	a = m.M
	jd = ri
cL:
	je = 0
	if je <= jd {
		goto cM
	}
	o = je
	p = bL
	q = v
	r = aK
	s = u
	t = d
	goto c
cK:
	rj = m.Env.PyObject_SetItem(m, d, jc, aK)
	a = m.M
	jd = rj
	goto cL
cM:
	jf = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < jf {
		goto aZ
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = jg
	if jg != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aZ:
	rk = m.G1
	rl = *(*int32)(unsafe.Add(a, uint32(rk)+uint32(_consts[328])))
	a6 = Fn7153(m, u, rl, v, d)
	a = m.M
	if a6 == 0 {
		jh = 0
		bU = jh
		bV = jh
		bW = u
		bX = d
		goto n
	}
	rm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a6)
	a = m.M
	ji = 0
	jj = m.G1
	rn = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[241])))
	ro = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[328])))
	rp = m.Env.PyDict_SetItem(m, rn, ro, a6)
	a = m.M
	if rp < ji {
		bU = ji
		bV = a6
		bW = u
		bX = d
		goto n
	}
	jk = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < jk {
		goto a0
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = jl
	if jl != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
a0:
	jm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jm {
		goto a1
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = jn
	if jn != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a1:
	jo = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < jo {
		goto a2
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = jp
	if jp != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
a2:
	jq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < jq {
		goto a3
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = jr
	if jr != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
a3:
	rq = m.G1
	rr = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[276])))
	bu = Fn7149(m, rr)
	a = m.M
	if bu == 0 {
		k = 1
		l = 224
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bu
	js = 224
	jt = 0
	Q = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if Q == 0 {
		F = js
		G = bu
		H = jt
		I = 0
		goto d
	}
	ju = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ju {
		goto a4
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = jv
	if jv != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
a4:
	jw = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < jw {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = jw + 1
cN:
	D = Fn7150(m, Q)
	a = m.M
	if D == 0 {
		F = js
		G = Q
		H = jt
		I = Q
		goto d
	}
	jx = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < jx {
		goto a5
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = jy
	if jy != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
a5:
	J = Fn7151(m, D)
	a = m.M
	if J == 0 {
		dm = 0
		aq = dm
		ar = 224
		as = dm
		at = Q
		au = D
		av = dm
		goto i
	}
	cn = 224
	dn = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[279])))
	rs = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[292])))
	rt = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[342])))
	A = Fn7152(m, J, D, jz, jz, rs, rt)
	a = m.M
	if A == 0 {
		cr = cn
		cs = J
		ct = Q
		cu = D
		goto p
	}
	if D == Q {
		goto cO
	}
	jA = 0
	ru = m.G1
	rv = m.Env.PyDict_SetItemString(m, A, ru+88431, Q)
	a = m.M
	if rv < jA {
		o = jA
		p = cn
		q = J
		r = A
		s = Q
		t = D
		goto c
	}
cO:
	jB = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < jB {
		goto a6
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = jC
	if jC != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
a6:
	E = m.Env.PyDict_New(m)
	a = m.M
	if E == 0 {
		jD = 0
		a9 = jD
		ba = jD
		goto k
	}
	jE = 0
	rw = m.G1
	rx = *(*int32)(unsafe.Add(a, uint32(rw)+uint32(_consts[343])))
	ry = m.G5
	rz = m.Env.PyDict_SetItem(m, E, rx, ry)
	a = m.M
	if rz < jE {
		a9 = jE
		ba = E
		goto k
	}
	jF = 0
	rA = m.G1
	rB = *(*int32)(unsafe.Add(a, uint32(rA)+uint32(_consts[306])))
	rC = m.G5
	rD = m.Env.PyDict_SetItem(m, E, rB, rC)
	a = m.M
	if rD < jF {
		a9 = jF
		ba = E
		goto k
	}
	jG = 0
	rE = m.G1
	rF = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[307])))
	rG = m.G5
	rH = m.Env.PyDict_SetItem(m, E, rF, rG)
	a = m.M
	if rH < jG {
		a9 = jG
		ba = E
		goto k
	}
	do = 0
	rI = m.G1
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[308])))
	rK = m.G26
	rL = m.Env.PyDict_SetItem(m, E, rJ, rK)
	a = m.M
	if rL < do {
		a9 = do
		ba = E
		goto k
	}
	V = m.Env.PyDict_New(m)
	a = m.M
	if V == 0 {
		a9 = do
		ba = E
		goto k
	}
	jH = 0
	jI = m.G1
	rM = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[343])))
	rN = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[344])))
	rO = m.Env.PyDict_SetItem(m, V, rM, rN)
	a = m.M
	if !(jH <= rO) {
		e = jH
		f = 256
		c = J
		g = A
		h = E
		i = D
		j = V
		goto b
	}
	jJ = 0
	jK = m.G1
	rP = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[306])))
	rQ = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[331])))
	rR = m.Env.PyDict_SetItem(m, V, rP, rQ)
	a = m.M
	if !(jJ <= rR) {
		e = jJ
		f = 256
		c = J
		g = A
		h = E
		i = D
		j = V
		goto b
	}
	jL = 0
	jM = m.G1
	rS = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[307])))
	rT = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[333])))
	rU = m.Env.PyDict_SetItem(m, V, rS, rT)
	a = m.M
	if !(jL <= rU) {
		e = jL
		f = 256
		c = J
		g = A
		h = E
		i = D
		j = V
		goto b
	}
	jN = 0
	jO = m.G1
	rV = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[308])))
	rW = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[345])))
	rX = m.Env.PyDict_SetItem(m, V, rV, rW)
	a = m.M
	if !(jN <= rX) {
		e = jN
		f = 256
		c = J
		g = A
		h = E
		i = D
		j = V
		goto b
	}
	jP = 0
	bO = m.G1
	rY = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[346])))
	rZ = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[292])))
	r0 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[241])))
	r1 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[347])))
	am = Fn7154(m, bO+821264, jP, rY, rZ, r0, r1)
	a = m.M
	if am == 0 {
		e = jP
		f = 256
		c = J
		g = A
		h = E
		i = D
		j = V
		goto b
	}
	r2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+68)) = E
	jQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < jQ {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = jQ + 1
cP:
	*(*int32)(unsafe.Add(a, uint32(am)+76)) = V
	jR = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < jR {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = jR + 1
cQ:
	jS = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < jS {
		goto a7
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = jT
	if jT != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
a7:
	jU = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < jU {
		goto a8
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = jV
	if jV != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
a8:
	r3 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	r4 = m.G9
	r5 = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[314])))
	if r3 != r4 {
		goto cR
	}
	r6 = m.Env.PyDict_SetItem(m, A, jW, am)
	a = m.M
	jX = r6
cS:
	jY = 0
	if jY <= jX {
		goto cT
	}
	a9 = am
	ba = jY
	goto k
cR:
	r7 = m.Env.PyObject_SetItem(m, A, jW, am)
	a = m.M
	jX = r7
	goto cS
cT:
	jZ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < jZ {
		goto a9
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = j0
	if j0 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
a9:
	ai = m.Env.PyDict_New(m)
	a = m.M
	if ai == 0 {
		j1 = 0
		cp = j1
		cq = j1
		goto q
	}
	j2 = 0
	j3 = m.G1
	r8 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[323])))
	r9 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[287])))
	sa = m.Env.PyDict_SetItem(m, ai, r8, r9)
	a = m.M
	if sa < j2 {
		cp = ai
		cq = j2
		goto q
	}
	dp = 0
	j4 = m.G1
	sb = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[315])))
	sc = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[324])))
	sd = m.Env.PyDict_SetItem(m, ai, sb, sc)
	a = m.M
	if sd < dp {
		cp = ai
		cq = dp
		goto q
	}
	bP = m.G1
	se = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[348])))
	sf = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[292])))
	sg = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[241])))
	sh = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[349])))
	aL = Fn7154(m, bP+821280, 8, se, sf, sg, sh)
	a = m.M
	if aL == 0 {
		cp = ai
		cq = dp
		goto q
	}
	si = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+76)) = ai
	bQ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bQ {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bQ + 1
	if bQ == 1073741823 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bQ
	if bQ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
E:
	sj = *(*int32)(unsafe.Add(a, uint32(A)+4))
	sk = m.G9
	sl = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(sl)+uint32(_consts[327])))
	if sj != sk {
		goto cU
	}
	sm = m.Env.PyDict_SetItem(m, A, j5, aL)
	a = m.M
	j6 = sm
cV:
	j7 = 0
	if j7 <= j6 {
		goto cW
	}
	e = 0
	f = 305
	c = J
	g = A
	h = j7
	i = D
	j = aL
	goto b
cU:
	sn = m.Env.PyObject_SetItem(m, A, j5, aL)
	a = m.M
	j6 = sn
	goto cV
cW:
	j8 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < j8 {
		goto ba
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = j9
	if j9 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ba:
	so = m.G1
	sp = *(*int32)(unsafe.Add(a, uint32(so)+uint32(_consts[279])))
	a7 = Fn7153(m, J, sp, D, A)
	a = m.M
	if a7 == 0 {
		ka = 0
		o = ka
		p = cn
		q = J
		r = A
		s = ka
		t = D
		goto c
	}
	sq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a7)
	a = m.M
	kb = 0
	kc = m.G1
	sr = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[241])))
	ss = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[279])))
	st = m.Env.PyDict_SetItem(m, sr, ss, a7)
	a = m.M
	if !(kb <= st) {
		e = 0
		f = cn
		c = J
		g = A
		h = kb
		i = D
		j = a7
		goto b
	}
	kd = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < kd {
		goto bb
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = ke
	if ke != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bb:
	kf = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < kf {
		goto bc
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = kg
	if kg != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bc:
	kh = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < kh {
		goto bd
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ki
	if ki != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bd:
	kj = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < kj {
		goto be
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = kk
	if kk != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
be:
	su = m.G1
	sv = *(*int32)(unsafe.Add(a, uint32(su)+uint32(_consts[276])))
	bv = Fn7149(m, sv)
	a = m.M
	if bv == 0 {
		k = 1
		l = 323
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bv
	R = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if R == 0 {
		cH = 323
		cI = bv
		cJ = 0
		goto bV
	}
	kl = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < kl {
		goto bf
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = km
	if km != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
bf:
	kn = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < kn {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = kn + 1
cX:
	co = 323
	x = Fn7150(m, R)
	a = m.M
	if x == 0 {
		dq = 0
		o = dq
		p = co
		q = R
		r = dq
		s = dq
		t = R
		goto c
	}
	ko = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ko {
		goto bg
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = kp
	if kp != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bg:
	dr = 0
	z = Fn7151(m, x)
	a = m.M
	if z == dr {
		F = co
		G = R
		H = x
		I = dr
		goto d
	}
	ds = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[350])))
	sw = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[292])))
	sx = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[351])))
	w = Fn7152(m, z, x, kq, kq, sw, sx)
	a = m.M
	if w == 0 {
		o = 0
		p = co
		q = R
		r = x
		s = dr
		t = z
		goto c
	}
	if x == R {
		goto cY
	}
	kr = 0
	sy = m.G1
	sz = m.Env.PyDict_SetItemString(m, w, sy+88431, R)
	a = m.M
	if !(kr <= sz) {
		e = 0
		f = co
		c = R
		g = x
		h = kr
		i = z
		j = w
		goto b
	}
cY:
	ks = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ks {
		goto bh
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = kt
	if kt != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bh:
	K = m.Env.PyDict_New(m)
	a = m.M
	if K == 0 {
		aw = 0
		ax = 361
		ay = x
		az = z
		aA = w
		goto j
	}
	ku = 0
	aP = 361
	sA = m.G1
	sB = *(*int32)(unsafe.Add(a, uint32(sA)+uint32(_consts[306])))
	sC = m.G5
	sD = m.Env.PyDict_SetItem(m, K, sB, sC)
	a = m.M
	if !(ku <= sD) {
		e = 0
		f = aP
		c = K
		g = x
		h = ku
		i = z
		j = w
		goto b
	}
	kv = 0
	sE = m.G1
	sF = *(*int32)(unsafe.Add(a, uint32(sE)+uint32(_consts[307])))
	sG = m.G5
	sH = m.Env.PyDict_SetItem(m, K, sF, sG)
	a = m.M
	if !(kv <= sH) {
		e = 0
		f = aP
		c = K
		g = x
		h = kv
		i = z
		j = w
		goto b
	}
	dt = 0
	sI = m.G1
	sJ = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[308])))
	sK = m.G26
	sL = m.Env.PyDict_SetItem(m, K, sJ, sK)
	a = m.M
	if !(dt <= sL) {
		e = 0
		f = aP
		c = K
		g = x
		h = dt
		i = z
		j = w
		goto b
	}
	Z = m.Env.PyDict_New(m)
	a = m.M
	if Z == 0 {
		e = 0
		f = aP
		c = K
		g = x
		h = dt
		i = z
		j = w
		goto b
	}
	kw = 0
	kx = m.G1
	sM = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[306])))
	sN = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[331])))
	sO = m.Env.PyDict_SetItem(m, Z, sM, sN)
	a = m.M
	if sO < kw {
		e = Z
		f = aP
		c = K
		g = x
		h = kw
		i = z
		j = w
		goto b
	}
	ky = 0
	kz = m.G1
	sP = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[307])))
	sQ = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[333])))
	sR = m.Env.PyDict_SetItem(m, Z, sP, sQ)
	a = m.M
	if sR < ky {
		e = Z
		f = aP
		c = K
		g = x
		h = ky
		i = z
		j = w
		goto b
	}
	kA = 0
	kB = m.G1
	sS = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[308])))
	sT = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[352])))
	sU = m.Env.PyDict_SetItem(m, Z, sS, sT)
	a = m.M
	if sU < kA {
		e = Z
		f = aP
		c = K
		g = x
		h = kA
		i = z
		j = w
		goto b
	}
	bR = m.G1
	sV = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[353])))
	sW = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[292])))
	sX = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[241])))
	sY = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[354])))
	an = Fn7154(m, bR+821296, 0, sV, sW, sX, sY)
	a = m.M
	if an == 0 {
		e = Z
		f = aP
		c = K
		g = x
		h = 0
		i = z
		j = w
		goto b
	}
	sZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+68)) = K
	kC = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < kC {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = kC + 1
cZ:
	*(*int32)(unsafe.Add(a, uint32(an)+76)) = Z
	kD = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < kD {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = kD + 1
c0:
	kE = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < kE {
		goto bi
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = kF
	if kF != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bi:
	kG = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < kG {
		goto bj
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = kH
	if kH != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bj:
	s0 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	s1 = m.G9
	s2 = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(s2)+uint32(_consts[314])))
	if s0 != s1 {
		goto c1
	}
	s3 = m.Env.PyDict_SetItem(m, w, kI, an)
	a = m.M
	kJ = s3
c2:
	kK = 0
	if kK <= kJ {
		goto c3
	}
	aq = kK
	ar = 361
	as = x
	at = an
	au = z
	av = w
	goto i
c1:
	s4 = m.Env.PyObject_SetItem(m, w, kI, an)
	a = m.M
	kJ = s4
	goto c2
c3:
	kL = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < kL {
		goto bk
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = kM
	if kM != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bk:
	aj = m.Env.PyDict_New(m)
	a = m.M
	if aj == 0 {
		aw = 0
		ax = 408
		ay = x
		az = z
		aA = w
		goto j
	}
	kN = 0
	du = 408
	kO = m.G1
	s5 = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[323])))
	s6 = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[287])))
	s7 = m.Env.PyDict_SetItem(m, aj, s5, s6)
	a = m.M
	if s7 < kN {
		aq = kN
		ar = du
		as = x
		at = aj
		au = z
		av = w
		goto i
	}
	kP = m.G1
	s8 = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[315])))
	s9 = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[324])))
	ta = m.Env.PyDict_SetItem(m, aj, s8, s9)
	a = m.M
	if !(0 <= ta) {
		aq = 0
		ar = du
		as = x
		at = aj
		au = z
		av = w
		goto i
	}
	bS = m.G1
	tb = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[355])))
	tc = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[292])))
	td = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[241])))
	te = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[356])))
	aM = Fn7154(m, bS+821312, 8, tb, tc, td, te)
	a = m.M
	if aM == 0 {
		aq = 0
		ar = du
		as = x
		at = aj
		au = z
		av = w
		goto i
	}
	tf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM)+76)) = aj
	bT = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bT {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bT + 1
	if bT == 1073741823 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bT
	if bT != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
F:
	tg = *(*int32)(unsafe.Add(a, uint32(w)+4))
	th = m.G9
	ti = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(ti)+uint32(_consts[327])))
	if tg != th {
		goto c4
	}
	tj = m.Env.PyDict_SetItem(m, w, kQ, aM)
	a = m.M
	kR = tj
c5:
	if 0 <= kR {
		goto c6
	}
	aw = aM
	ax = 408
	ay = x
	az = z
	aA = w
	goto j
c4:
	tk = m.Env.PyObject_SetItem(m, w, kQ, aM)
	a = m.M
	kR = tk
	goto c5
c6:
	kS = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < kS {
		goto bl
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = kT
	if kT != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bl:
	kU = 323
	tl = m.G1
	tm = *(*int32)(unsafe.Add(a, uint32(tl)+uint32(_consts[350])))
	a8 = Fn7153(m, z, tm, x, w)
	a = m.M
	if a8 == 0 {
		aw = 0
		ax = kU
		ay = x
		az = z
		aA = w
		goto j
	}
	tn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a8)
	a = m.M
	kV = m.G1
	to = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[241])))
	tp = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[350])))
	tq = m.Env.PyDict_SetItem(m, to, tp, a8)
	a = m.M
	if tq < 0 {
		aw = a8
		ax = kU
		ay = x
		az = z
		aA = w
		goto j
	}
	kW = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < kW {
		goto bm
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = kX
	if kX != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bm:
	kY = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < kY {
		goto bn
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = kZ
	if kZ != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bn:
	k0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < k0 {
		goto bo
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = k1
	if k1 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bo:
	k2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < k2 {
		goto bp
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = k3
	if k3 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bp:
	bw = m.Env.PyDict_New(m)
	a = m.M
	if bw == 0 {
		goto e
	}
	k4 = 0
	k5 = m.G1
	tr = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[241])))
	ts = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[357])))
	tt = m.Env.PyDict_SetItem(m, tr, ts, bw)
	a = m.M
	if k4 <= tt {
		goto b5
	}
	k6 = 1
	k7 = bw
	k8 = k4
	goto b4
bu:
	tB = m.Env.PyErr_Occurred(m)
	a = m.M
	if tB != 0 {
		goto g
	}
	tC = m.G1
	tD = m.G3
	tE = *(*int32)(unsafe.Add(a, uint32(tD)))
	m.Env.PyErr_SetString(m, tE, tC+45245)
	a = m.M
	goto g
bw:
	lJ = 0
	goto bx
}
func Fn9664(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var rg, b, rh, il, im, ri, rj, rk, rl, in, rm, io, fg, ip, aD, iq int32
	var rn, ro, aE, fh, rp, aF, ir, rq, rr, Y, is, it, fi, iu, fj, iv int32
	var rs, bI, aG, rt, fk, aH, ru, iw, fl, ix, fm, iy, rv, Z, o, p int32
	var iz, fn, iA, rw, iB, rx, ry, rz, rA, rB, iC, bJ, iD, iE, iF, fo int32
	var rC, aI, iG, rD, rE, cC, iH, iI, do, dp, iJ, dq, iK, iL, iM, iN int32
	var iO, dr, iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ, i0, ds, i1 int32
	var i2, i3, i4, i5, rF, e, i6, c, fp, fq, rG, fr, cD, i7, dt, fs int32
	var rH, rI, rJ, i8, i9, rK, rL, u, ja, jb, du, jc, rM, rN, jd, je int32
	var jf, dv, cE, rO, jg, bK, rP, dw, ft, dx, dy, jh, v, cF, dz, ji int32
	var aa, ab, aJ, rQ, rR, jj, rS, fu, jk, fv, jl, fw, jm, fx, jn, jo int32
	var rT, rU, rV, fy, jp, jq, rW, rX, rY, rZ, jr, js, jt, ju, aK, r0 int32
	var r1, ac, r2, r3, fz, fA, jv, jw, jx, jy, cG, jz, fB, jA, dA, jB int32
	var jC, jD, jE, r4, r5, dB, jF, jG, jH, aL, fC, cH, fD, jI, jJ, jK int32
	var jL, r6, r7, i, jM, r8, r9, jN, jO, jP, dC, sa, jQ, aM, w, fE int32
	var dD, g, dE, q, dF, aN, U, sb, sc, jR, sd, fF, jS, fG, jT, fH int32
	var jU, fI, jV, jW, se, sf, sg, bL, jX, jY, jZ, fJ, sh, si, dG, j0 int32
	var j1, K, dH, j2, sj, sk, j3, j4, j5, ad, dI, aO, sl, j6, fK, dJ int32
	var r, j7, bM, aP, bN, sm, sn, j8, so, fL, j9, fM, ka, kb, fN, fO int32
	var kc, kd, sp, sq, sr, fP, ke, kf, fQ, kg, l, kh, ss, st, ki, kj int32
	var dK, kk, su, kl, fR, km, kn, cI, sv, sw, sx, sy, fS, ko, kp, sz int32
	var sA, sB, dL, kq, fT, kr, ks, kt, fU, cJ, cK, ku, kv, A, kw, kx int32
	var sC, fV, aQ, cL, ky, sD, sE, kz, kA, kB, kC, kD, aR, bO, sF, dM int32
	var kE, kF, kG, sG, kH, kI, sH, sI, sJ, dN, kJ, kK, kL, kM, aS, aT int32
	var aU, aV, aW, aX, aY, H, cM, kN, kO, fW, kP, kQ, kR, aZ, kS, kT int32
	var kU, sK, sL, cN, cO, kV, kW, fX, fY, kX, kY, a0, ae, dO, dP, dQ int32
	var kZ, k0, k1, k2, k3, k4, k5, k6, sM, sN, dR, k7, k8, k9, a1, fZ int32
	var cP, la, lb, lc, ld, le, sO, sP, bP, f0, lf, lg, lh, sQ, sR, sS int32
	var sT, sU, sV, sW, sX, li, lj, sY, bQ, cQ, lk, ll, f1, f2, lm, ln int32
	var lo, f3, lp, lq, lr, ls, lt, lu, lv, n, lw, lx, sZ, s0, ly, lz int32
	var dS, lA, s1, lB, f4, lC, lD, cR, s2, s3, s4, s5, f5, lE, lF, s6 int32
	var s7, s8, dT, lG, f6, lH, lI, lJ, f7, cS, cT, lK, lL, B, lM, lN int32
	var s9, f8, a2, cU, lO, ta, tb, lP, lQ, lR, lS, lT, L, N, lU, lV int32
	var lW, lX, lY, V, f9, lZ, l3, tc, ga, td, gb, l4, l5, dU, gc, l6 int32
	var d, gd, te, ge, cV, l7, dV, gf, tf, tg, th, l8, l9, ti, tj, x int32
	var ma, mb, dW, mc, tk, tl, md, me, mf, dX, tm, mg, tn, dY, gg, dZ int32
	var d0, mh, C, cW, d1, mi, af, ag, a3, to, tp, mj, tq, gh, mk, gi int32
	var ml, mm, gj, gk, mn, mo, tr, ts, tt, mp, mq, mr, tu, tv, tw, tx int32
	var ms, mt, mu, mv, a4, ty, tz, ah, tA, tB, gl, gm, mw, mx, my, mz int32
	var cX, mA, gn, mB, d2, mC, mD, mE, mF, tC, tD, d3, mG, mH, mI, a5 int32
	var gp, cY, W, mJ, mK, mL, mM, tE, tF, h, mN, tG, tH, mO, mP, mQ int32
	var d4, tI, mR, gq, s, d5, mS, f, d6, y, d7, d8, a6, X, O, tJ int32
	var tK, mT, tL, gr, mU, gs, mV, mW, gt, gu, mX, mY, tM, tN, tO, mZ int32
	var m0, m1, gv, tP, tQ, d9, m2, m3, ea, eb, m4, tR, tS, m5, m6, m7 int32
	var ec, ai, tT, m8, t, gw, ed, gx, bR, bS, bT, a7, tU, tV, m9, tW int32
	var gy, na, gz, nb, gA, nc, gB, nd, ne, tX, tY, tZ, ee, nf, ng, nh int32
	var k, ni, nj, t0, t1, nk, nl, ef, nm, t2, gC, eg, nn, t3, no, gD int32
	var np, nq, cZ, t4, t5, t6, t7, gE, nr, ns, t8, t9, ua, eh, nt, ei int32
	var nu, gF, nv, nw, gG, nx, ny, c0, c1, c2, nz, nA, z, nB, nC, ub int32
	var uc, ej, bU, nD, ud, bV, ue, c3, nE, uf, ug, nF, nG, nH, nI, nJ int32
	var nK, bW, a8, bX, uh, c4, gH, gI, gJ, nL, nM, ui, uj, uk, ul, um int32
	var ek, gK, nN, nO, nP, nQ, aj, bY, bZ, b0, b1, b2, b3, b4, b5, b6 int32
	var c5, D, nR, nS, nT, un, uo, c6, c7, nU, nV, gL, gM, nW, nX, el int32
	var a9, ak, em, I, nY, nZ, n0, n1, b7, n2, n3, gN, n4, n5, n6, al int32
	var n7, n8, n9, oa, up, uq, c8, c9, ob, oc, gO, gP, od, oe, ba, am int32
	var en, eo, ep, of, og, oh, oi, oj, ok, ol, om, ur, us, eq, on, oo int32
	var op, bb, gQ, da, er, oq, or, os, ot, ou, ut, uu, b8, gR, ov, ow int32
	var ox, uv, uw, ux, uy, uz, uA, uB, uC, oy, oz, uD, b9, ca, db, oA int32
	var oB, gS, gT, gU, oC, oD, oE, oF, oG, oH, oI, oJ, oK, oL, oM, oN int32
	var oO, j, oP, oQ, uE, uF, oR, oS, es, oT, uG, oU, gV, oV, oW, dc int32
	var uH, uI, uJ, uK, gW, oX, oY, uL, uM, uN, et, oZ, gX, o0, gY, o1 int32
	var o2, dd, de, o3, o4, E, o5, o6, uO, gZ, cb, df, o7, uP, uQ, o8 int32
	var o9, pa, pb, pc, F, J, pd, pe, pf, pg, ph, uR, uS, dg, dh, pi int32
	var pj, g0, g1, pk, pl, eu, an, ev, bc, g2, pm, pn, po, pp, g3, g4 int32
	var P, pq, pr, ps, uT, g5, uU, g6, pt, pu, ew, g7, pv, pw, px, py int32
	var pz, pA, pB, pC, pD, pE, uV, pF, pG, uW, uX, uY, pH, pI, pJ, pK int32
	var di, dj, pL, g8, g9, ha, hb, cc, ex, ey, ez, eA, eB, pM, pN, pO int32
	var pP, dk, pQ, pR, pS, pT, pU, pV, pW, pX, pY, pZ, p0, p1, p2, p3 int32
	var bd, p4, p5, p6, p7, p8, p9, qa, qb, uZ, qc, qd, u0, u1, u2, eC int32
	var qe, qf, qg, qh, eD, eE, eF, eG, hc, hd, he, dl, hf, hg, qi, qj int32
	var hh, hi, dm, hj, hk, hl, qk, ql, qm, hm, hn, ho, hp, hq, hr, hs int32
	var ht, cd, qn, dn, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF int32
	var hG, hH, hI, hJ, hK, qo, qp, qq, qr, qs, qt, qu, qv, qw, qx, qy int32
	var qz, hL, G, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA int32
	var aB, aC, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU int32
	var eV, qA, qB, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq int32
	var cr, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, qC int32
	var qD, bs, eW, bt, eX, eY, eZ, e0, bu, e1, e2, e3, e4, bv, bw, qE int32
	var qF, qG, qH, qI, qJ, qK, qL, qM, qN, qO, qP, qQ, e5, hM, hN, hO int32
	var hP, hQ, Q, R, S, T, hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0 int32
	var h1, qR, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, id, ie, ig int32
	var ih, ii, ij, ik, qS, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, e6 int32
	var e7, e8, e9, fa, fb, fc, fd, fe, ff, qT, qU, bx, by, bz, bA, bB int32
	var bC, bD, bE, bF, qV, qW, qX, qY, qZ, q0, q1, q2, q3, q4, q5, q6 int32
	var q7, q8, q9, ra, rb, bG, bH int32
	var u3, u4, u5 float64
	var u6, u7, rc, rd, u8, u9, re, rf int64
	_, _, _, _, _, _, _, _, _, _, _, _ = sy, sB, sJ, s5, s8, t7, ua, um, uK, uN, uY, u2
	rg = m.G0
	b = rg - 208
	m.G0 = b
	rh = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[358])))
	if l0 == il {
		goto cv
	}
	im = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ri = m.G27
	if im != ri {
		goto cw
	}
	rj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if rj&-6 != 8 {
		goto aC
	}
	rk = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	fg = base.B2i32(rk == 1)
aD:
	if fg == 0 {
		goto aC
	}
cv:
	ip = 0
	aD = m.Env.PyObject_GetIter(m, l1)
	a = m.M
	if aD != 0 {
		goto cx
	}
	iq = 0
	Q = iq
	R = iq
	S = 485
	T = ip
a:
	hR = Q
	hS = R
	hT = S
	hU = T
	hV = 0
aE:
	hW = hR
	hX = hS
	hY = hT
	hZ = hU
	h0 = hV
	h1 = 0
aF:
	qR = 0
	h2 = hW
	h3 = hX
	h4 = hY
	h5 = hZ
	h6 = h0
	h7 = qR
	h8 = h1
	h9 = qR
aG:
	ia = b
	ib = h2
	ic = h3
	id = h4
	ie = h5
	ig = h6
	ih = h7
	ii = h8
	ij = h9
	ik = 0
aH:
	qS = m.G1
	Fn9529(m, qS+8277, id, qS+2456)
	a = m.M
	cs = ia
	ct = 0
	cu = ib
	cv = ic
	cw = ie
	cx = ig
	cy = ih
	cz = ii
	cA = ij
	cB = ik
j:
	if cv == 0 {
		bx = cs
		by = ct
		bz = cu
		bA = cw
		bB = cx
		bC = cy
		bD = cz
		bE = cA
		bF = cB
		goto A
	}
	e6 = cs
	e7 = ct
	e8 = cu
	e9 = cv
	fa = cw
	fb = cx
	fc = cy
	fd = cz
	fe = cA
	ff = cB
cy:
	qT = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < qT {
		bx = e6
		by = e7
		bz = e8
		bA = fa
		bB = fb
		bC = fc
		bD = fd
		bE = fe
		bF = ff
		goto A
	}
	qU = qT + -1
	*(*int32)(unsafe.Add(a, uint32(e9))) = qU
	if qU != 0 {
		bx = e6
		by = e7
		bz = e8
		bA = fa
		bB = fb
		bC = fc
		bD = fd
		bE = fe
		bF = ff
		goto A
	}
	m.Env.X_Py_Dealloc(m, e9)
	a = m.M
	bx = e6
	by = e7
	bz = e8
	bA = fa
	bB = fb
	bC = fc
	bD = fd
	bE = fe
	bF = ff
A:
	if bz == 0 {
		goto B
	}
	qV = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < qV {
		goto B
	}
	qW = qV + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = qW
	if qW != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
B:
	if bA == 0 {
		goto C
	}
	qX = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < qX {
		goto C
	}
	qY = qX + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = qY
	if qY != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
C:
	if bB == 0 {
		goto D
	}
	qZ = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < qZ {
		goto D
	}
	q0 = qZ + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = q0
	if q0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
D:
	if bD == 0 {
		goto E
	}
	q1 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < q1 {
		goto E
	}
	q2 = q1 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = q2
	if q2 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
E:
	if bC == 0 {
		goto F
	}
	q3 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < q3 {
		goto F
	}
	q4 = q3 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = q4
	if q4 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
F:
	if bE == 0 {
		goto G
	}
	q5 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < q5 {
		goto G
	}
	q6 = q5 + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = q6
	if q6 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
G:
	if bF == 0 {
		bG = bx
		bH = by
		goto b
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < q7 {
		bG = bx
		bH = by
		goto b
	}
	q8 = q7 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = q8
	if q8 != 0 {
		bG = bx
		bH = by
		goto b
	}
	q9 = bx
	ra = by
	rb = bF
cz:
	m.Env.X_Py_Dealloc(m, rb)
	a = m.M
	bG = q9
	bH = ra
b:
	m.G0 = bG + 208
	return bH
H:
	Q = hO
	R = hP
	S = hQ
	T = 0
	goto a
I:
	hO = 0
	hP = hM
	hQ = hN
	goto H
aI:
	e5 = 0
	e6 = b
	e7 = qP
	e8 = aE
	e9 = aD
	fa = Y
	fb = qQ
	fc = e5
	fd = e5
	fe = e5
	ff = e5
	goto cy
aC:
	bI = b + 196
	aG = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	rt = *(*int32)(unsafe.Add(a, uint32(aG)+92))
	fk = rt
cA:
	aH = *(*int32)(unsafe.Add(a, uint32(fk)))
	if aH == 0 {
		goto cB
	}
	ru = m.G5
	if aH != ru {
		goto cC
	}
cB:
	iw = *(*int32)(unsafe.Add(a, uint32(fk)+4))
	if iw != 0 {
		fk = iw
		goto cA
	}
	fl = 0
	Z = fl
	o = fl
	p = fl
cD:
	iz = m.Env.PyObject_Size(m, l1)
	a = m.M
	if iz != -1 {
		goto cE
	}
	fn = 0
	iA = *(*int32)(unsafe.Add(a, uint32(aG)+88))
	if iA == fn {
		iB = fn
		goto cF
	}
	rw = *(*int32)(unsafe.Add(a, uint32(iA)+4))
	iB = rw
cF:
	rx = m.G4
	ry = *(*int32)(unsafe.Add(a, uint32(rx)))
	rz = m.G16
	rA = *(*int32)(unsafe.Add(a, uint32(rz)))
	rB = Fn9564(m, iB, rA, ry)
	a = m.M
	if rB != 0 {
		goto cG
	}
	do = 492
	dp = fn
J:
	iJ = *(*int32)(unsafe.Add(a, uint32(aG)+92))
	dq = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = Z
	if dq == 0 {
		goto K
	}
	iK = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < iK {
		goto K
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = iL
	if iL != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
K:
	if o == 0 {
		goto L
	}
	iM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < iM {
		goto L
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = iN
	if iN != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
L:
	if p != 0 {
		goto cH
	}
M:
	G = 0
	ao = G
	ap = G
	aq = G
	ar = G
	as = do
	at = dp
	au = G
	av = G
	aw = 0
	ax = G
	ay = G
	az = G
	aA = G
	aB = G
	aC = G
c:
	if at == 0 {
		ce = ao
		cf = ap
		cg = aq
		ch = ar
		ci = as
		cj = au
		ck = av
		cl = aw
		cm = ax
		cn = ay
		co = az
		cp = aA
		cq = aB
		cr = aC
		goto k
	}
	eH = ao
	eI = ap
	eJ = aq
	eK = ar
	eL = as
	eM = at
	eN = au
	eO = av
	eP = aw
	eQ = ax
	eR = ay
	eS = az
	eT = aA
	eU = aB
	eV = aC
cI:
	qA = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < qA {
		ce = eH
		cf = eI
		cg = eJ
		ch = eK
		ci = eL
		cj = eN
		ck = eO
		cl = eP
		cm = eQ
		cn = eR
		co = eS
		cp = eT
		cq = eU
		cr = eV
		goto k
	}
	qB = qA + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = qB
	if qB != 0 {
		ce = eH
		cf = eI
		cg = eJ
		ch = eK
		ci = eL
		cj = eN
		ck = eO
		cl = eP
		cm = eQ
		cn = eR
		co = eS
		cp = eT
		cq = eU
		cr = eV
		goto k
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
	ce = eH
	cf = eI
	cg = eJ
	ch = eK
	ci = eL
	cj = eN
	ck = eO
	cl = eP
	cm = eQ
	cn = eR
	co = eS
	cp = eT
	cq = eU
	cr = eV
k:
	if cf == 0 {
		bs = ce
		eW = b
		bt = cg
		eX = ch
		eY = ci
		eZ = cj
		e0 = ck
		bu = cl
		e1 = cm
		e2 = cn
		e3 = co
		e4 = cp
		bv = cq
		bw = cr
		goto N
	}
	be = ce
	bf = cf
	bg = cg
	bh = ch
	bi = ci
	bj = cj
	bk = ck
	bl = cl
	bm = cm
	bn = cn
	bo = co
	bp = cp
	bq = cq
	br = cr
l:
	qC = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < qC {
		bs = be
		eW = b
		bt = bg
		eX = bh
		eY = bi
		eZ = bj
		e0 = bk
		bu = bl
		e1 = bm
		e2 = bn
		e3 = bo
		e4 = bp
		bv = bq
		bw = br
		goto N
	}
	qD = qC + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = qD
	if qD != 0 {
		bs = be
		eW = b
		bt = bg
		eX = bh
		eY = bi
		eZ = bj
		e0 = bk
		bu = bl
		e1 = bm
		e2 = bn
		e3 = bo
		e4 = bp
		bv = bq
		bw = br
		goto N
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	bs = be
	eW = b
	bt = bg
	eX = bh
	eY = bi
	eZ = bj
	e0 = bk
	bu = bl
	e1 = bm
	e2 = bn
	e3 = bo
	e4 = bp
	bv = bq
	bw = br
N:
	if bv == 0 {
		goto O
	}
	qE = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < qE {
		goto O
	}
	qF = qE + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = qF
	if qF != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
O:
	if bs == 0 {
		goto P
	}
	qG = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < qG {
		goto P
	}
	qH = qG + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = qH
	if qH != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
P:
	if bt == 0 {
		goto Q
	}
	qI = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < qI {
		goto Q
	}
	qJ = qI + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = qJ
	if qJ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
Q:
	if bw == 0 {
		goto R
	}
	qK = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < qK {
		goto R
	}
	qL = qK + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = qL
	if qL != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
R:
	qM = 0
	if bu == qM {
		goto S
	}
	qN = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < qN {
		goto S
	}
	qO = qN + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = qO
	if qO != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
S:
	ia = eW
	ib = qM
	ic = eX
	id = eY
	ie = e4
	ig = eZ
	ih = e0
	ii = e1
	ij = e2
	ik = e3
	goto aH
cw:
	rl = m.G25
	if im == rl {
		u3 = *(*float64)(unsafe.Add(a, uint32(l0)+8))
		fg = base.F64_eq(u3, float64(1))
		goto aD
	}
	in = 0
	rm = m.Env.PyObject_RichCompare(m, l0, il, int32(2))
	a = m.M
	io = Fn9633(m, rm)
	a = m.M
	if in <= io {
		fg = io
		goto aD
	}
	hM = in
	hN = 484
	goto I
cx:
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 0
	rn = m.G1
	ro = *(*int32)(unsafe.Add(a, uint32(rn)+uint32(_consts[359])))
	aE = Fn9528(m, ro, b+196, -2147483648)
	a = m.M
	if aE == 0 {
		Q = 0
		R = aD
		S = 486
		T = ip
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aD
	fh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fh
	rp = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(rp)+uint32(_consts[360])))
	if aF == fh {
		goto cJ
	}
	ir = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ir {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = ir + 1
cK:
	rq = m.G1
	rr = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[361])))
	Y = m.Env.PyObject_Vectorcall(m, rr, b+192|4, int32(-2147483647), aF)
	a = m.M
	is = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < is {
		goto aJ
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = it
	if it != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aJ:
	if Y != 0 {
		goto cL
	}
cJ:
	Q = aE
	R = aD
	S = 487
	T = fh
	goto a
cL:
	if Y != aE {
		goto cM
	}
	fi = 0
	iu = m.Env.PyList_New(m, fi)
	a = m.M
	if iu != 0 {
		qP = iu
		qQ = fi
		goto aI
	}
	hR = aE
	hS = aD
	hT = 488
	hU = Y
	hV = fi
	goto aE
cM:
	fj = m.Env.PyList_New(m, int32(1))
	a = m.M
	if fj == 0 {
		hR = aE
		hS = aD
		hT = 488
		hU = Y
		hV = 0
		goto aE
	}
	iv = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < iv {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = iv + 1
cN:
	rs = *(*int32)(unsafe.Add(a, uint32(fj)+12))
	*(*int32)(unsafe.Add(a, uint32(rs))) = Y
	qP = fj
	qQ = 0
	goto aI
cC:
	ix = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ix {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = ix + 1
cO:
	fm = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	iy = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < iy {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(fm))) = iy + 1
cP:
	rv = m.Env.PyException_GetTraceback(m, aH)
	a = m.M
	Z = aH
	o = fm
	p = rv
	goto cD
e:
	rF = m.G5
	e = m.Env.PyObject_GetIter(m, l1)
	a = m.M
	if l2 != rF {
		goto cQ
	}
	if e != 0 {
		goto cR
	}
	hM = 0
	hN = 501
	goto I
cH:
	i4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < i4 {
		goto M
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = i5
	if i5 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto M
cG:
	ds = *(*int32)(unsafe.Add(a, uint32(aG)+88))
	i1 = 0
	*(*int32)(unsafe.Add(a, uint32(aG)+88)) = i1
	if ds == i1 {
		goto T
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < i2 {
		goto T
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = i3
	if i3 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
T:
	Fn9525(m, aG, o, Z, p)
	a = m.M
	goto e
cS:
	if o == 0 {
		goto U
	}
	iV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < iV {
		goto U
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = iW
	if iW != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
U:
	if Z == 0 {
		goto V
	}
	iX = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < iX {
		goto V
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = iY
	if iY != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
V:
	if p == 0 {
		goto e
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < iZ {
		goto e
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = i0
	if i0 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto e
cT:
	iO = *(*int32)(unsafe.Add(a, uint32(aG)+92))
	dr = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = Z
	if dr == 0 {
		goto W
	}
	iP = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < iP {
		goto W
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = iQ
	if iQ != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
W:
	if o == 0 {
		goto X
	}
	iR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < iR {
		goto X
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = iS
	if iS != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
X:
	if p == 0 {
		bG = b
		bH = cC
		goto b
	}
	iT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < iT {
		bG = b
		bH = cC
		goto b
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = iU
	if iU == 0 {
		q9 = b
		ra = cC
		rb = p
		goto cz
	}
	bG = b
	bH = cC
	goto b
cE:
	iC = 496
	bJ = m.Env.PyLong_FromSsize_t(m, iz)
	a = m.M
	if bJ == 0 {
		do = iC
		dp = 0
		goto J
	}
	iD = Fn9665(m, l0, bJ)
	a = m.M
	if iD < 0 {
		do = iC
		dp = bJ
		goto J
	}
	iE = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < iE {
		goto aK
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = iF
	if iF != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
aK:
	if iD == 0 {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = l1
	fo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fo
	rC = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(rC)+uint32(_consts[362])))
	if aI == fo {
		goto cU
	}
	iG = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < iG {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = iG + 1
cV:
	rD = m.G1
	rE = *(*int32)(unsafe.Add(a, uint32(rD)+uint32(_consts[363])))
	cC = m.Env.PyObject_Vectorcall(m, rE, b+196, int32(-2147483647), aI)
	a = m.M
	iH = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < iH {
		goto aL
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = iI
	if iI != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aL:
	if cC != 0 {
		goto cT
	}
cU:
	do = 497
	dp = fo
	goto J
aM:
	hL = 0
	eH = qp
	eI = qq
	eJ = hL
	eK = e
	eL = qr
	eM = qs
	eN = qt
	eO = qu
	eP = hL
	eQ = qv
	eR = qw
	eS = qx
	eT = qy
	eU = qz
	eV = hL
	goto cI
Y:
	qo = 0
	qp = qo
	qq = hC
	qr = hD
	qs = hE
	qt = hF
	qu = hG
	qv = hH
	qw = hI
	qx = hJ
	qy = hK
	qz = qo
	goto aM
Z:
	hC = 0
	hD = hu
	hE = hv
	hF = hw
	hG = hx
	hH = hy
	hI = hz
	hJ = hA
	hK = hB
	goto Y
aN:
	dn = 0
	hu = fq
	hv = c
	hw = dn
	hx = dn
	hy = dn
	hz = dn
	hA = dn
	hB = qn
	goto Z
aa:
	cd = 0
	ao = hm
	ap = hn
	aq = ho
	ar = e
	as = hp
	at = hq
	au = cd
	av = cd
	aw = hr
	ax = cd
	ay = cd
	az = cd
	aA = cd
	aB = hs
	aC = ht
	goto c
aO:
	hl = 0
	qk = 504
	if dm == hl {
		goto ab
	}
	ql = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < ql {
		goto ab
	}
	qm = ql + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = qm
	if qm != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
	hm = v
	hn = hh
	ho = hi
	hp = qk
	hq = c
	hr = hl
	hs = hj
	ht = hk
	goto aa
ac:
	qi = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < qi {
		goto aP
	}
	qj = qi + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = qj
	if qj != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
aP:
	hh = hd
	hi = he
	dm = hc
	hj = hf
	hk = hg
	goto aO
ad:
	if ab == 0 {
		hh = eD
		hi = eE
		dm = aa
		hj = eF
		hk = eG
		goto aO
	}
	hc = aa
	hd = eD
	he = eE
	dl = ab
	hf = eF
	hg = eG
	goto ac
aQ:
	eD = 0
	eE = qf
	eF = qg
	eG = qh
	goto ad
m:
	qe = 0
	eD = n
	eE = qe
	eF = qe
	eG = eC
	goto ad
aR:
	qa = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < qa {
		goto aS
	}
	qb = qa + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = qb
	if qb != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aS:
	uZ = Fn9659(m)
	a = m.M
	if uZ != 0 {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p9
	qc = m.G1
	if a2 != 0 {
		goto cX
	}
	qd = 29040
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = qc + qd
	u0 = m.G34
	u1 = *(*int32)(unsafe.Add(a, uint32(u0)))
	u2 = m.Env.PyErr_Format(m, u1, qc+55460, b+32)
	a = m.M
cW:
	qf = 0
	qg = a2
	qh = 0
	goto aQ
aT:
	h2 = p4
	h3 = e
	h4 = p5
	h5 = p6
	h6 = p7
	h7 = p8
	h8 = l0
	h9 = 0
	goto aG
aU:
	bd = 0
	be = p0
	bf = d
	bg = p1
	bh = e
	bi = 521
	bj = bd
	bk = bd
	bl = p2
	bm = bd
	bn = bd
	bo = bd
	bp = bd
	bq = bd
	br = p3
	goto l
aV:
	p0 = 0
	p1 = pX
	p2 = pY
	p3 = pZ
	goto aU
aW:
	pW = 0
	pX = pW
	pY = pV
	pZ = pW
	goto aV
aX:
	pS = 0
	if dk == pS {
		goto ae
	}
	pT = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < pT {
		goto ae
	}
	pU = pT + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = pU
	if pU != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
ae:
	hm = C
	hn = d
	ho = pO
	hp = 521
	hq = pP
	hr = pS
	hs = pQ
	ht = pR
	goto aa
n:
	pM = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < pM {
		goto aY
	}
	pN = pM + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = pN
	if pN != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
aY:
	pO = ex
	pP = ez
	dk = ey
	pQ = eA
	pR = eB
	goto aX
aZ:
	if af == 0 {
		pO = g8
		pP = g9
		dk = ag
		pQ = ha
		pR = hb
		goto aX
	}
	cc = af
	ex = g8
	ey = ag
	ez = g9
	eA = ha
	eB = hb
	goto n
f:
	pL = 0
	g8 = di
	g9 = pL
	ha = pL
	hb = dj
	goto aZ
a0:
	g8 = pI
	g9 = cb
	ha = pJ
	hb = pK
	goto aZ
a1:
	pD = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < pD {
		goto a2
	}
	pE = pD + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = pE
	if pE != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
a2:
	uV = Fn9659(m)
	a = m.M
	if uV != 0 {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = pC
	pF = m.G1
	if cb != 0 {
		goto c0
	}
	pG = 29040
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = pF + pG
	uW = m.G34
	uX = *(*int32)(unsafe.Add(a, uint32(uW)))
	uY = m.Env.PyErr_Format(m, uX, pF+55460, b+128)
	a = m.M
cZ:
	pH = 0
	pI = pH
	pJ = pH
	pK = 0
	goto a0
a3:
	hu = pv
	hv = pw
	hw = px
	hx = py
	hy = pz
	hz = pA
	hA = 0
	hB = pB
	goto Z
cQ:
	if e != 0 {
		goto c2
	}
	hM = 0
	hN = 520
	goto I
cR:
	i6 = 0
	c = m.Env.PyList_New(m, i6)
	a = m.M
	if c == 0 {
		hO = i6
		hP = e
		hQ = 504
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = l0
	fp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fp
	fq = 504
	rG = m.G41
	fr = b + 196
	cD = Fn9528(m, rG, fr, -2147483647)
	a = m.M
	if cD == fp {
		qn = fp
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	i7 = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[364])))
	fs = *(*int32)(unsafe.Add(a, uint32(dt)+4))
	rH = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[365])))
	if fs != rH {
		goto c3
	}
	i8 = 24
c4:
	i9 = *(*int32)(unsafe.Add(a, uint32(dt+i8)))
	if i9 == 0 {
		goto a4
	}
	rK = m.T0[i9].(func(*base.Module, int32, int32, int32, int32) int32)(m, dt, fr, -2147483646, 0)
	a = m.M
	u = rK
c5:
	ja = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < ja {
		goto a5
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = jb
	if jb != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
a5:
	du = 0
	if u == du {
		qn = du
		goto aN
	}
	jc = *(*int32)(unsafe.Add(a, uint32(u)+4))
	rM = m.G11
	if jc == rM {
		goto c6
	}
	rN = m.G13
	if jc != rN {
		goto c7
	}
c6:
	jd = *(*int32)(unsafe.Add(a, uint32(u)))
	if jd <= 1073741823 {
		goto c8
	}
	v = u
	cF = 0
	dz = 0
af:
	ji = 0
	aa = ji
	ab = ji
	aJ = dz
c9:
	if cF != 0 {
		goto da
	}
	rQ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	rR = m.G11
	jj = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if rQ != rR {
		goto db
	}
	if jj <= aJ {
		goto o
	}
	rS = *(*int32)(unsafe.Add(a, uint32(v)+12))
	fu = *(*int32)(unsafe.Add(a, uint32(rS+aJ<<2)))
	jk = *(*int32)(unsafe.Add(a, uint32(fu)))
	if jk < 1073741824 {
		fw = fu
		jm = jk
		goto a6
	}
	fx = fu
a7:
	n = fx
	lw = aJ + 1
dc:
	lx = *(*int32)(unsafe.Add(a, uint32(n)+4))
	sZ = m.G13
	if lx == sZ {
		goto dd
	}
	s0 = m.G11
	if lx != s0 {
		goto de
	}
	ly = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if ly != 2 {
		cR = ly
		goto a8
	}
	lz = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dS = *(*int32)(unsafe.Add(a, uint32(lz)))
	lA = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < lA {
		lB = lz
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(dS))) = lA + 1
	s1 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	lB = s1
df:
	f4 = *(*int32)(unsafe.Add(a, uint32(lB)+4))
	lC = *(*int32)(unsafe.Add(a, uint32(f4)))
	if lC <= 1073741823 {
		lI = dS
		lJ = lC
		f7 = f4
		goto a9
	}
	cS = dS
	cT = f4
ba:
	lK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < lK {
		L = cS
		N = cT
		goto p
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = lL
	if lL == 0 {
		lR = cS
		lS = n
		lT = cT
		goto bb
	}
	L = cS
	N = cT
p:
	if aa == 0 {
		goto ag
	}
	lU = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < lU {
		goto ag
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = lV
	if lV != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ag:
	if ab == 0 {
		goto ah
	}
	lW = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < lW {
		goto ah
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = lX
	if lX != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ah:
	lY = 0
	V = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if V != 0 {
		goto dg
	}
	f9 = 0
	hc = L
	hd = f9
	he = f9
	dl = N
	hf = lY
	hg = f9
	goto ac
a4:
	rL = m.Env.PyObject_VectorcallDict(m, dt, fr, int32(-2147483646), int32(0))
	a = m.M
	u = rL
	goto c5
c3:
	rI = int32(*(*uint8)(unsafe.Add(a, uint32(fs)+85)))
	if rI&8 == 0 {
		goto a4
	}
	rJ = *(*int32)(unsafe.Add(a, uint32(fs)+28))
	i8 = rJ
	goto c4
bc:
	if 1073741823 < ft {
		v = dw
		cF = dx
		dz = dy
		goto af
	}
	jh = ft + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = jh
	if jh != 0 {
		v = dw
		cF = dx
		dz = dy
		goto af
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	v = dw
	cF = dx
	dz = dy
	goto af
c7:
	dv = m.Env.PyObject_GetIter(m, u)
	a = m.M
	if dv != 0 {
		goto dh
	}
	cE = 0
	hC = u
	hD = fq
	hE = c
	hF = cE
	hG = cE
	hH = cE
	hI = cE
	hJ = cE
	hK = du
	goto Y
c8:
	je = jd + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = je
	jf = 0
	dw = u
	ft = je
	dx = jf
	dy = jf
	goto bc
dh:
	rO = *(*int32)(unsafe.Add(a, uint32(dv)+4))
	jg = *(*int32)(unsafe.Add(a, uint32(rO)+112))
	if jg == 0 {
		bK = 0
		qp = dv
		qq = u
		qr = fq
		qs = c
		qt = bK
		qu = bK
		qv = bK
		qw = bK
		qx = bK
		qy = du
		qz = bK
		goto aM
	}
	rP = *(*int32)(unsafe.Add(a, uint32(u)))
	dw = dv
	ft = rP
	dx = jg
	dy = -1
	goto bc
o:
	jp = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < jp {
		goto bd
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = jq
	if jq != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bd:
	Fn9511(m, ab)
	a = m.M
	Fn9511(m, aa)
	a = m.M
	rW = m.G26
	if c == rW {
		goto be
	}
	rX = m.G14
	if c == rX {
		goto be
	}
	rY = m.G5
	if c != rY {
		goto di
	}
be:
	rZ = m.G26
	jt = base.B2i32(c == rZ)
dj:
	if jt != 0 {
		goto dk
	}
	ju = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ju {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ju + 1
dl:
	aK = 0
	Fn9511(m, aK)
	a = m.M
	cs = b
	ct = c
	cu = aK
	cv = e
	cw = c
	cx = aK
	cy = aK
	cz = aK
	cA = aK
	cB = aK
	goto j
da:
	jn = m.T0[cF].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if jn != 0 {
		n = jn
		lw = aJ
		goto dc
	}
	jo = m.Env.PyErr_Occurred(m)
	a = m.M
	if jo == 0 {
		goto o
	}
	rT = m.G15
	rU = *(*int32)(unsafe.Add(a, uint32(rT)))
	rV = Fn9555(m, jo, rU)
	a = m.M
	if rV != 0 {
		goto dm
	}
	fy = 0
	qf = fy
	qg = fy
	qh = fy
	goto aQ
a6:
	*(*int32)(unsafe.Add(a, uint32(fw))) = jm + 1
	fx = fw
	goto a7
db:
	if jj <= aJ {
		goto o
	}
	fv = *(*int32)(unsafe.Add(a, uint32(v+16+aJ<<2)))
	jl = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < jl {
		fx = fv
		goto a7
	}
	fw = fv
	jm = jl
	goto a6
dm:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
di:
	jr = 0
	js = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if jr <= js {
		jt = js
		goto dj
	}
	Q = jr
	R = e
	S = 505
	T = c
	goto a
dk:
	r0 = m.G1
	r1 = *(*int32)(unsafe.Add(a, uint32(r0)+uint32(_consts[366])))
	ac = Fn9526(m, r1)
	a = m.M
	if ac == 0 {
		goto bf
	}
	r2 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	r3 = m.G32
	if r2 == r3 {
		goto dn
	}
	cG = ac
	jz = -2147483647
	fB = 0
	jA = bI
do:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fB
	dA = Fn9528(m, cG, jA, jz)
	a = m.M
	Fn9511(m, fB)
	a = m.M
	jB = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < jB {
		goto bg
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = jC
	if jC != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
bg:
	if dA == 0 {
		goto bf
	}
	jD = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < jD {
		goto bh
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = jE
	if jE != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
bh:
	r4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if r4 == 0 {
		goto dp
	}
	r5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dB = *(*int32)(unsafe.Add(a, uint32(r5)))
	jF = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < jF {
		aL = dB
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = jF + 1
	aL = dB
bi:
	fC = 0
	cH = Fn9616(m, aL, fC, fC)
	a = m.M
	if cH != 0 {
		goto dq
	}
	fD = 0
	pv = 508
	pw = aL
	px = fD
	py = fD
	pz = fC
	pA = fD
	pB = c
	goto a3
bf:
	Q = 0
	R = e
	S = 507
	T = c
	goto a
dn:
	fz = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	fA = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	jv = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < jv {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(fA))) = jv + 1
dr:
	jw = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < jw {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(fz))) = jw + 1
ds:
	jx = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < jx {
		goto bj
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = jy
	if jy != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bj:
	cG = fz
	jz = 2
	fB = fA
	jA = b + 192
	goto do
dp:
	jG = 0
	jH = Fn9620(m, c, jG)
	a = m.M
	if jH != 0 {
		aL = jH
		goto bi
	}
	Q = jG
	R = e
	S = 508
	T = c
	goto a
dq:
	jI = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < jI {
		goto bk
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = jJ
	if jJ != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bk:
	jK = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < jK {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = jK + 1
dt:
	jL = 0
	r6 = m.G1
	r7 = *(*int32)(unsafe.Add(a, uint32(r6)+uint32(_consts[367])))
	i = Fn9526(m, r7)
	a = m.M
	if i == 0 {
		hW = jL
		hX = e
		hY = 510
		hZ = c
		h0 = cH
		h1 = l0
		goto aF
	}
	jM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	r8 = m.G11
	if jM == r8 {
		goto du
	}
	r9 = m.G13
	if jM != r9 {
		goto dv
	}
du:
	jN = 0
	jO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < jO {
		w = e
		fE = jN
		dD = jN
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = jO + 1
	jP = 0
	w = e
	fE = jP
	dD = jP
bl:
	g = l0
	dE = fE
	q = cH
	dF = 0
ai:
	aN = dE
	U = dF
dw:
	if dD != 0 {
		goto dx
	}
	sb = *(*int32)(unsafe.Add(a, uint32(w)+4))
	sc = m.G11
	jR = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if sb != sc {
		goto dy
	}
	if jR <= aN {
		goto q
	}
	sd = *(*int32)(unsafe.Add(a, uint32(w)+12))
	fF = *(*int32)(unsafe.Add(a, uint32(sd+aN<<2)))
	jS = *(*int32)(unsafe.Add(a, uint32(fF)))
	if jS < 1073741824 {
		fH = fF
		jU = jS
		goto bm
	}
	fI = fF
bn:
	H = fI
	cM = aN + 1
dz:
	if U == 0 {
		goto aj
	}
	kN = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < kN {
		goto aj
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = kO
	if kO != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aj:
	fW = 0
	kP = Fn9627(m, H, q)
	a = m.M
	if fW <= kP {
		goto dA
	}
	f1 = 512
	f2 = fW
bo:
	lm = f1
	ln = q
	lo = f2
dB:
	f3 = 0
	lp = f3
	lq = f3
	lr = lm
	ls = ln
	lt = lo
	lu = f3
dC:
	lv = 0
	ce = lp
	cf = w
	cg = lq
	ch = e
	ci = lr
	cj = ls
	ck = i
	cl = lv
	cm = g
	cn = H
	co = lt
	cp = c
	cq = lu
	cr = lv
	goto k
dv:
	dC = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if dC == 0 {
		p4 = jL
		p5 = 511
		p6 = c
		p7 = cH
		p8 = i
		goto aT
	}
	sa = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	jQ = *(*int32)(unsafe.Add(a, uint32(sa)+112))
	if jQ != 0 {
		w = dC
		fE = -1
		dD = jQ
		goto bl
	}
	aM = 0
	be = aM
	bf = dC
	bg = aM
	bh = e
	bi = 511
	bj = cH
	bk = i
	bl = aM
	bm = l0
	bn = aM
	bo = aM
	bp = c
	bq = aM
	br = aM
	goto l
dD:
	kQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < kQ {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = kQ + 1
dE:
	kR = 513
	aZ = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aZ != 0 {
		goto dF
	}
	kS = 0
	lp = kS
	lq = i
	lr = kR
	ls = q
	lt = fW
	lu = kS
	goto dC
q:
	jX = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < jX {
		goto bp
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = jY
	if jY != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bp:
	jZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jZ {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = jZ + 1
dG:
	fJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fJ
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = c
	sh = m.G1
	si = *(*int32)(unsafe.Add(a, uint32(sh)+uint32(_consts[368])))
	dG = m.Env.PyObject_VectorcallMethod(m, si, b+192, int32(-2147483647), fJ)
	a = m.M
	Fn9511(m, c)
	a = m.M
	if dG != 0 {
		goto dH
	}
	h2 = fJ
	h3 = e
	h4 = 516
	h5 = c
	h6 = q
	h7 = i
	h8 = g
	h9 = U
	goto aG
dx:
	jV = m.T0[dD].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if jV != 0 {
		H = jV
		cM = aN
		goto dz
	}
	jW = m.Env.PyErr_Occurred(m)
	a = m.M
	if jW == 0 {
		goto q
	}
	se = m.G15
	sf = *(*int32)(unsafe.Add(a, uint32(se)))
	sg = Fn9555(m, jW, sf)
	a = m.M
	if sg != 0 {
		goto dI
	}
	bL = 0
	be = bL
	bf = w
	bg = bL
	bh = e
	bi = 511
	bj = q
	bk = i
	bl = bL
	bm = g
	bn = U
	bo = bL
	bp = c
	bq = bL
	br = bL
	goto l
bm:
	*(*int32)(unsafe.Add(a, uint32(fH))) = jU + 1
	fI = fH
	goto bn
dy:
	if jR <= aN {
		goto q
	}
	fG = *(*int32)(unsafe.Add(a, uint32(w+16+aN<<2)))
	jT = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < jT {
		fI = fG
		goto bn
	}
	fH = fG
	jU = jT
	goto bm
dI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
dH:
	j0 = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < j0 {
		goto bq
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = j1
	if j1 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
bq:
	K = 0
	dH = m.Env.PyList_New(m, K)
	a = m.M
	if dH == K {
		aS = K
		aT = K
		aU = K
		aV = K
		aW = K
		aX = K
		aY = K
		goto d
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sj = m.G11
	if j2 == sj {
		goto dJ
	}
	sk = m.G13
	if j2 != sk {
		goto dK
	}
dJ:
	j3 = 0
	j4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j4 {
		fK = j3
		dJ = j3
		r = c
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j4 + 1
	j5 = 0
	fK = j5
	dJ = j5
	r = c
br:
	j7 = 0
	bM = j7
	aP = fK
	bN = j7
dL:
	if dJ != 0 {
		goto dM
	}
	sm = *(*int32)(unsafe.Add(a, uint32(r)+4))
	sn = m.G11
	j8 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if sm != sn {
		goto dN
	}
	if j8 <= aP {
		goto r
	}
	so = *(*int32)(unsafe.Add(a, uint32(r)+12))
	fL = *(*int32)(unsafe.Add(a, uint32(so+aP<<2)))
	j9 = *(*int32)(unsafe.Add(a, uint32(fL)))
	if j9 < 1073741824 {
		kb = j9
		fN = fL
		goto bs
	}
	fO = fL
bt:
	kg = aP + 1
	l = fO
dO:
	kh = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ss = m.G13
	if kh == ss {
		goto dP
	}
	st = m.G11
	if kh != st {
		goto dQ
	}
	ki = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if ki != 2 {
		cI = ki
		goto bu
	}
	kj = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dK = *(*int32)(unsafe.Add(a, uint32(kj)))
	kk = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < kk {
		kl = kj
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = kk + 1
	su = *(*int32)(unsafe.Add(a, uint32(l)+12))
	kl = su
dR:
	fR = *(*int32)(unsafe.Add(a, uint32(kl)+4))
	km = *(*int32)(unsafe.Add(a, uint32(fR)))
	if km <= 1073741823 {
		ks = dK
		kt = km
		fU = fR
		goto bv
	}
	cJ = dK
	cK = fR
bw:
	ku = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ku {
		aR = cJ
		bO = cK
		goto s
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = kv
	if kv == 0 {
		kB = cJ
		kC = l
		kD = cK
		goto bx
	}
	aR = cJ
	bO = cK
s:
	Fn9511(m, bM)
	a = m.M
	Fn9511(m, bN)
	a = m.M
	sF = Fn9666(m, dH, aR)
	a = m.M
	if sF == 0 {
		bM = aR
		aP = kg
		bN = bO
		goto dL
	}
	dM = 0
	aS = dM
	aT = r
	aU = bO
	aV = dM
	aW = aR
	aX = dM
	aY = dM
d:
	Fn9511(m, aW)
	a = m.M
	Fn9511(m, aU)
	a = m.M
	ao = aS
	ap = dH
	aq = aT
	ar = e
	as = 517
	at = aV
	au = q
	av = i
	aw = K
	ax = g
	ay = U
	az = 0
	aA = c
	aB = aX
	aC = aY
	goto c
dK:
	ad = 0
	dI = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if dI == ad {
		aS = ad
		aT = ad
		aU = ad
		aV = ad
		aW = ad
		aX = ad
		aY = ad
		goto d
	}
	aO = 0
	sl = *(*int32)(unsafe.Add(a, uint32(dI)+4))
	j6 = *(*int32)(unsafe.Add(a, uint32(sl)+112))
	if j6 == aO {
		aS = aO
		aT = dI
		aU = aO
		aV = aO
		aW = aO
		aX = aO
		aY = aO
		goto d
	}
	fK = -1
	dJ = j6
	r = dI
	goto br
by:
	aS = kK
	aT = r
	aU = bN
	aV = 0
	aW = bM
	aX = kL
	aY = kM
	goto d
t:
	kJ = 0
	aS = kJ
	aT = r
	aU = bN
	aV = l
	aW = bM
	aX = kJ
	aY = dN
	goto d
bz:
	kF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < kF {
		goto bA
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = kG
	if kG != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bA:
	sG = Fn9659(m)
	a = m.M
	if sG != 0 {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = kE
	kH = m.G1
	if aQ != 0 {
		goto dT
	}
	kI = 29040
dU:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = kH + kI
	sH = m.G34
	sI = *(*int32)(unsafe.Add(a, uint32(sH)))
	sJ = m.Env.PyErr_Format(m, sI, kH+55460, b+80)
	a = m.M
dS:
	kK = 0
	kL = aQ
	kM = 0
	goto by
r:
	ke = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ke {
		goto bB
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = kf
	if kf != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bB:
	Fn9511(m, bM)
	a = m.M
	Fn9511(m, bN)
	a = m.M
	fQ = 0
	Fn9511(m, fQ)
	a = m.M
	cs = b
	ct = dH
	cu = fQ
	cv = e
	cw = c
	cx = q
	cy = i
	cz = g
	cA = U
	cB = fQ
	goto j
dM:
	kc = m.T0[dJ].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if kc != 0 {
		kg = aP
		l = kc
		goto dO
	}
	kd = m.Env.PyErr_Occurred(m)
	a = m.M
	if kd == 0 {
		goto r
	}
	sp = m.G15
	sq = *(*int32)(unsafe.Add(a, uint32(sp)))
	sr = Fn9555(m, kd, sq)
	a = m.M
	if sr != 0 {
		goto dV
	}
	fP = 0
	kK = fP
	kL = fP
	kM = fP
	goto by
bs:
	*(*int32)(unsafe.Add(a, uint32(fN))) = kb + 1
	fO = fN
	goto bt
dN:
	if j8 <= aP {
		goto r
	}
	fM = *(*int32)(unsafe.Add(a, uint32(r+16+aP<<2)))
	ka = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < ka {
		fO = fM
		goto bt
	}
	kb = ka
	fN = fM
	goto bs
dV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
bx:
	m.Env.X_Py_Dealloc(m, kC)
	a = m.M
	aR = kB
	bO = kD
	goto s
dQ:
	A = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if A != 0 {
		goto dW
	}
	dN = 0
	goto t
bv:
	*(*int32)(unsafe.Add(a, uint32(fU))) = kt + 1
	cJ = ks
	cK = fU
	goto bw
dX:
	dL = *(*int32)(unsafe.Add(a, uint32(l)+16))
	kq = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < kq {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(dL))) = kq + 1
dY:
	fT = *(*int32)(unsafe.Add(a, uint32(l)+20))
	kr = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741824 <= kr {
		cJ = dL
		cK = fT
		goto bw
	}
	ks = dL
	kt = kr
	fU = fT
	goto bv
bu:
	if cI < 3 {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	sv = m.G1
	sw = m.G34
	sx = *(*int32)(unsafe.Add(a, uint32(sw)))
	sy = m.Env.PyErr_Format(m, sx, sv+106415, b+48)
	a = m.M
	dN = 0
	goto t
dP:
	kn = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if kn == 2 {
		goto dX
	}
	cI = kn
	goto bu
dZ:
	fS = 0
	if cI < fS {
		dN = fS
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cI
	ko = m.G1
	if cI == 1 {
		goto d0
	}
	kp = 29040
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ko + kp
	sz = m.G34
	sA = *(*int32)(unsafe.Add(a, uint32(sz)))
	sB = m.Env.PyErr_Format(m, sA, ko+55460, b+64)
	a = m.M
	dN = fS
	goto t
d0:
	kp = 106951
	goto d1
dW:
	kw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < kw {
		goto bC
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = kx
	if kx != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bC:
	sC = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(sC)+112))
	aQ = m.T0[fV].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if aQ == 0 {
		kE = 0
		goto bz
	}
	cL = m.T0[fV].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if cL == 0 {
		kE = 1
		goto bz
	}
	ky = 0
	sD = m.T0[fV].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	sE = Fn9658(m, sD, 2)
	a = m.M
	if !(ky <= sE) {
		aS = cL
		aT = r
		aU = bN
		aV = ky
		aW = bM
		aX = aQ
		aY = A
		goto d
	}
	kz = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < kz {
		aR = aQ
		bO = cL
		goto s
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = kA
	if kA != 0 {
		aR = aQ
		bO = cL
		goto s
	}
	kB = aQ
	kC = A
	kD = cL
	goto bx
dT:
	kI = 106951
	goto dU
dA:
	if kP == 0 {
		aN = cM
		U = H
		goto dw
	}
	goto dD
dF:
	kT = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < kT {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = kT + 1
d2:
	*(*int32)(unsafe.Add(a, uint32(aZ)+16)) = H
	kU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < kU {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = kU + 1
d3:
	*(*int32)(unsafe.Add(a, uint32(aZ)+20)) = g
	sK = *(*int32)(unsafe.Add(a, uint32(i)+4))
	sL = m.G32
	if sK == sL {
		goto d4
	}
	a0 = i
	ae = 0
	dO = bI
	dP = -2147483646
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ae
	dQ = Fn9528(m, a0, dO, dP)
	a = m.M
	if ae == 0 {
		goto al
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < kZ {
		goto al
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = k0
	if k0 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
al:
	k1 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < k1 {
		goto bD
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = k2
	if k2 != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bD:
	k3 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < k3 {
		goto bE
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = k4
	if k4 != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bE:
	if dQ != 0 {
		goto d5
	}
	f1 = kR
	f2 = 0
	goto bo
d4:
	cN = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(i)+12))
	kV = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < kV {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = kV + 1
d6:
	kW = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < kW {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = kW + 1
d7:
	fX = 3
	fY = b + 192
	kX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < kX {
		a0 = cN
		ae = cO
		dO = fY
		dP = fX
		goto ak
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = kY
	if kY != 0 {
		a0 = cN
		ae = cO
		dO = fY
		dP = fX
		goto ak
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	a0 = cN
	ae = cO
	dO = fY
	dP = fX
	goto ak
d5:
	k5 = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < k5 {
		goto bF
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = k6
	if k6 != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
bF:
	sM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if sM == 0 {
		goto d8
	}
	sN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dR = *(*int32)(unsafe.Add(a, uint32(sN)))
	k7 = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < k7 {
		a1 = dR
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(dR))) = k7 + 1
	a1 = dR
bG:
	fZ = 0
	cP = Fn9616(m, a1, fZ, fZ)
	a = m.M
	if cP != 0 {
		goto d9
	}
	hC = w
	hD = 514
	hE = a1
	hF = q
	hG = i
	hH = g
	hI = H
	hJ = fZ
	hK = c
	goto Y
d8:
	k8 = 0
	k9 = Fn9620(m, c, k8)
	a = m.M
	if k9 != 0 {
		a1 = k9
		goto bG
	}
	f1 = 514
	f2 = k8
	goto bo
d9:
	la = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < la {
		goto bH
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = lb
	if lb != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
bH:
	lc = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < lc {
		goto bI
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ld
	if ld != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bI:
	le = *(*int32)(unsafe.Add(a, uint32(g)+4))
	sO = m.G27
	sP = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(sP)+uint32(_consts[358])))
	if le != sO {
		goto ea
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if f0&1 == 0 {
		goto eb
	}
	lf = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < lf {
		cQ = bP
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = lf + 1
	cQ = bP
bJ:
	lk = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < lk {
		g = cQ
		dE = cM
		q = cP
		dF = H
		goto ai
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ll
	if ll != 0 {
		g = cQ
		dE = cM
		q = cP
		dF = H
		goto ai
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	g = cQ
	dE = cM
	q = cP
	dF = H
	goto ai
g:
	if bQ != 0 {
		cQ = bQ
		goto bJ
	}
	lm = 515
	ln = cP
	lo = 0
	goto dB
ec:
	li = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if lg != 0 {
		goto ed
	}
	lj = li
ee:
	sY = m.Env.PyLong_FromLong(m, lj+1)
	a = m.M
	bQ = sY
	goto g
ea:
	sV = m.G25
	if le != sV {
		goto ef
	}
	u4 = *(*float64)(unsafe.Add(a, uint32(g)+8))
	sW = m.Env.PyFloat_FromDouble(m, base.F64_add(u4, float64(1)))
	a = m.M
	bQ = sW
	goto g
eb:
	lg = f0 & 2
	lh = int32(uint32(f0) >> 3)
	if lh == 1 {
		goto ec
	}
	if lh != 2 {
		goto eg
	}
	u6 = int64(*(*uint32)(unsafe.Add(a, uint32(g)+16)))
	u7 = int64(*(*uint32)(unsafe.Add(a, uint32(g)+12)))
	rc = u6<<30 | u7
	if lg != 0 {
		goto eh
	}
	rd = rc
ei:
	sQ = m.Env.PyLong_FromLongLong(m, rd+1)
	a = m.M
	bQ = sQ
	goto g
eg:
	sR = m.G27
	sS = *(*int32)(unsafe.Add(a, uint32(sR)+48))
	sT = *(*int32)(unsafe.Add(a, uint32(sS)))
	sU = m.T0[sT].(func(*base.Module, int32, int32) int32)(m, g, bP)
	a = m.M
	bQ = sU
	goto g
eh:
	rd = 0 - rc
	goto ei
ef:
	sX = m.Env.PyNumber_InPlaceAdd(m, g, bP)
	a = m.M
	bQ = sX
	goto g
ed:
	lj = 0 - li
	goto ee
bb:
	m.Env.X_Py_Dealloc(m, lS)
	a = m.M
	L = lR
	N = lT
	goto p
de:
	B = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if B != 0 {
		goto ej
	}
	eC = 0
	goto m
a9:
	*(*int32)(unsafe.Add(a, uint32(f7))) = lJ + 1
	cS = lI
	cT = f7
	goto ba
ek:
	dT = *(*int32)(unsafe.Add(a, uint32(n)+16))
	lG = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < lG {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(dT))) = lG + 1
el:
	f6 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	lH = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741824 <= lH {
		cS = dT
		cT = f6
		goto ba
	}
	lI = dT
	lJ = lH
	f7 = f6
	goto a9
a8:
	if cR < 3 {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	s2 = m.G1
	s3 = m.G34
	s4 = *(*int32)(unsafe.Add(a, uint32(s3)))
	s5 = m.Env.PyErr_Format(m, s4, s2+106415, b)
	a = m.M
	eC = 0
	goto m
dd:
	lD = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if lD == 2 {
		goto ek
	}
	cR = lD
	goto a8
em:
	f5 = 0
	if cR < f5 {
		eC = f5
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cR
	lE = m.G1
	if cR == 1 {
		goto en
	}
	lF = 29040
eo:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = lE + lF
	s6 = m.G34
	s7 = *(*int32)(unsafe.Add(a, uint32(s6)))
	s8 = m.Env.PyErr_Format(m, s7, lE+55460, b+16)
	a = m.M
	eC = f5
	goto m
en:
	lF = 106951
	goto eo
ej:
	lM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < lM {
		goto bK
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = lN
	if lN != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bK:
	s9 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	f8 = *(*int32)(unsafe.Add(a, uint32(s9)+112))
	a2 = m.T0[f8].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	if a2 == 0 {
		p9 = 0
		goto aR
	}
	cU = m.T0[f8].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	if cU == 0 {
		p9 = 1
		goto aR
	}
	lO = 0
	ta = m.T0[f8].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	tb = Fn9658(m, ta, 2)
	a = m.M
	if !(lO <= tb) {
		eD = lO
		eE = cU
		eF = a2
		eG = B
		goto ad
	}
	lP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < lP {
		L = a2
		N = cU
		goto p
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = lQ
	if lQ != 0 {
		L = a2
		N = cU
		goto p
	}
	lR = a2
	lS = B
	lT = cU
	goto bb
dg:
	lZ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < lZ {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = lZ + 1
ep:
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = N
	l3 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < l3 {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = l3 + 1
eq:
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = L
	tc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ga = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if tc <= ga {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ga + 1
	td = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(td+ga<<2))) = V
	dU = 0
am:
	gc = 0
	if dU == gc {
		aa = L
		ab = N
		aJ = lw
		goto c9
	}
	hc = L
	hd = V
	he = gc
	dl = N
	hf = lY
	hg = gc
	goto ac
er:
	gb = m.Env.PyList_Append(m, c, V)
	a = m.M
	l4 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < l4 {
		dU = gb
		goto am
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = l5
	if l5 != 0 {
		dU = gb
		goto am
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	dU = gb
	goto am
c2:
	l6 = 0
	d = m.Env.PyList_New(m, l6)
	a = m.M
	if d == 0 {
		hO = l6
		hP = e
		hQ = 521
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = l0
	gd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = gd
	te = m.G41
	ge = b + 196
	cV = Fn9528(m, te, ge, -2147483647)
	a = m.M
	if cV == gd {
		pV = gd
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	l7 = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[364])))
	gf = *(*int32)(unsafe.Add(a, uint32(dV)+4))
	tf = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[365])))
	if gf != tf {
		goto es
	}
	l8 = 24
et:
	l9 = *(*int32)(unsafe.Add(a, uint32(dV+l8)))
	if l9 == 0 {
		goto bL
	}
	ti = m.T0[l9].(func(*base.Module, int32, int32, int32, int32) int32)(m, dV, ge, -2147483646, 0)
	a = m.M
	x = ti
eu:
	ma = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < ma {
		goto bM
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = mb
	if mb != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
bM:
	dW = 0
	if x == dW {
		pV = dW
		goto aW
	}
	mc = *(*int32)(unsafe.Add(a, uint32(x)+4))
	tk = m.G11
	if mc == tk {
		goto ev
	}
	tl = m.G13
	if mc != tl {
		goto ew
	}
ev:
	md = *(*int32)(unsafe.Add(a, uint32(x)))
	if md <= 1073741823 {
		goto ex
	}
	C = x
	cW = 0
	d1 = 0
an:
	mi = 0
	af = mi
	ag = mi
	a3 = d1
ey:
	if cW != 0 {
		goto ez
	}
	to = *(*int32)(unsafe.Add(a, uint32(C)+4))
	tp = m.G11
	mj = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if to != tp {
		goto eA
	}
	if mj <= a3 {
		goto u
	}
	tq = *(*int32)(unsafe.Add(a, uint32(C)+12))
	gh = *(*int32)(unsafe.Add(a, uint32(tq+a3<<2)))
	mk = *(*int32)(unsafe.Add(a, uint32(gh)))
	if mk < 1073741824 {
		mm = mk
		gj = gh
		goto bN
	}
	gk = gh
bO:
	j = gk
	oP = a3 + 1
eB:
	oQ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	uE = m.G13
	if oQ == uE {
		goto eC
	}
	uF = m.G11
	if oQ != uF {
		goto eD
	}
	oR = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if oR != 2 {
		dc = oR
		goto bP
	}
	oS = *(*int32)(unsafe.Add(a, uint32(j)+12))
	es = *(*int32)(unsafe.Add(a, uint32(oS)))
	oT = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < oT {
		oU = oS
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(es))) = oT + 1
	uG = *(*int32)(unsafe.Add(a, uint32(j)+12))
	oU = uG
eE:
	gV = *(*int32)(unsafe.Add(a, uint32(oU)+4))
	oV = *(*int32)(unsafe.Add(a, uint32(gV)))
	if oV <= 1073741823 {
		gY = gV
		o1 = es
		o2 = oV
		goto bQ
	}
	dd = gV
	de = es
bR:
	o3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < o3 {
		F = dd
		J = de
		goto v
	}
	o4 = o3 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = o4
	if o4 == 0 {
		pa = dd
		pb = j
		pc = de
		goto bS
	}
	F = dd
	J = de
v:
	if ag == 0 {
		goto ao
	}
	pd = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < pd {
		goto ao
	}
	pe = pd + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = pe
	if pe != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ao:
	if af == 0 {
		goto ap
	}
	pf = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < pf {
		goto ap
	}
	pg = pf + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = pg
	if pg != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ap:
	ph = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ph {
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ph + 1
eF:
	uR = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	uS = m.G32
	if uR == uS {
		goto eG
	}
	eu = -2147483647
	an = 0
	ev = bI
	bc = l2
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = an
	g2 = Fn9528(m, bc, ev, eu)
	a = m.M
	if an == 0 {
		goto ar
	}
	pm = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < pm {
		goto ar
	}
	pn = pm + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = pn
	if pn != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ar:
	po = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < po {
		goto bT
	}
	pp = po + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = pp
	if pp != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bT:
	g3 = 0
	if g2 != 0 {
		goto eH
	}
	g4 = 0
	cc = F
	ex = g4
	ey = J
	ez = g4
	eA = g3
	eB = g4
	goto n
bL:
	tj = m.Env.PyObject_VectorcallDict(m, dV, ge, int32(-2147483646), int32(0))
	a = m.M
	x = tj
	goto eu
es:
	tg = int32(*(*uint8)(unsafe.Add(a, uint32(gf)+85)))
	if tg&8 == 0 {
		goto bL
	}
	th = *(*int32)(unsafe.Add(a, uint32(gf)+28))
	l8 = th
	goto et
bU:
	if 1073741823 < gg {
		C = dY
		cW = dZ
		d1 = d0
		goto an
	}
	mh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = mh
	if mh != 0 {
		C = dY
		cW = dZ
		d1 = d0
		goto an
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	C = dY
	cW = dZ
	d1 = d0
	goto an
ew:
	dX = m.Env.PyObject_GetIter(m, x)
	a = m.M
	if dX != 0 {
		goto eI
	}
	pX = x
	pY = dW
	pZ = 0
	goto aV
ex:
	me = md + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = me
	mf = 0
	dY = x
	gg = me
	dZ = mf
	d0 = mf
	goto bU
eI:
	tm = *(*int32)(unsafe.Add(a, uint32(dX)+4))
	mg = *(*int32)(unsafe.Add(a, uint32(tm)+112))
	if mg == 0 {
		p0 = dX
		p1 = x
		p2 = dW
		p3 = 0
		goto aU
	}
	tn = *(*int32)(unsafe.Add(a, uint32(x)))
	dY = dX
	gg = tn
	dZ = mg
	d0 = -1
	goto bU
u:
	mq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < mq {
		goto bV
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = mr
	if mr != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bV:
	Fn9511(m, af)
	a = m.M
	Fn9511(m, ag)
	a = m.M
	tu = m.G26
	if d == tu {
		goto bW
	}
	tv = m.G14
	if d == tv {
		goto bW
	}
	tw = m.G5
	if d != tw {
		goto eJ
	}
bW:
	tx = m.G26
	mu = base.B2i32(d == tx)
eK:
	if mu != 0 {
		goto eL
	}
	mv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < mv {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = mv + 1
eM:
	a4 = 0
	Fn9511(m, a4)
	a = m.M
	cs = b
	ct = d
	cu = a4
	cv = e
	cw = d
	cx = a4
	cy = a4
	cz = a4
	cA = a4
	cB = a4
	goto j
ez:
	mn = m.T0[cW].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	if mn != 0 {
		j = mn
		oP = a3
		goto eB
	}
	mo = m.Env.PyErr_Occurred(m)
	a = m.M
	if mo == 0 {
		goto u
	}
	tr = m.G15
	ts = *(*int32)(unsafe.Add(a, uint32(tr)))
	tt = Fn9555(m, mo, ts)
	a = m.M
	if tt != 0 {
		goto eN
	}
	mp = 0
	di = mp
	dj = mp
	goto f
bN:
	*(*int32)(unsafe.Add(a, uint32(gj))) = mm + 1
	gk = gj
	goto bO
eA:
	if mj <= a3 {
		goto u
	}
	gi = *(*int32)(unsafe.Add(a, uint32(C+16+a3<<2)))
	ml = *(*int32)(unsafe.Add(a, uint32(gi)))
	if 1073741823 < ml {
		gk = gi
		goto bO
	}
	mm = ml
	gj = gi
	goto bN
eN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
eJ:
	ms = 0
	mt = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if ms <= mt {
		mu = mt
		goto eK
	}
	Q = ms
	R = e
	S = 522
	T = d
	goto a
eL:
	ty = m.G1
	tz = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[366])))
	ah = Fn9526(m, tz)
	a = m.M
	if ah == 0 {
		goto bX
	}
	tA = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	tB = m.G32
	if tA == tB {
		goto eO
	}
	cX = ah
	mA = -2147483647
	gn = 0
	mB = bI
eP:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = gn
	d2 = Fn9528(m, cX, mB, mA)
	a = m.M
	Fn9511(m, gn)
	a = m.M
	mC = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < mC {
		goto bY
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = mD
	if mD != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
bY:
	if d2 == 0 {
		goto bX
	}
	mE = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < mE {
		goto bZ
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = mF
	if mF != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
bZ:
	tC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if tC == 0 {
		goto eQ
	}
	tD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	d3 = *(*int32)(unsafe.Add(a, uint32(tD)))
	mG = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < mG {
		a5 = d3
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(d3))) = mG + 1
	a5 = d3
b0:
	gp = 0
	cY = Fn9616(m, a5, gp, gp)
	a = m.M
	if cY != 0 {
		goto eR
	}
	W = 0
	be = W
	bf = a5
	bg = W
	bh = e
	bi = 525
	bj = W
	bk = W
	bl = gp
	bm = W
	bn = W
	bo = W
	bp = d
	bq = W
	br = W
	goto l
bX:
	Q = 0
	R = e
	S = 524
	T = d
	goto a
eO:
	gl = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	gm = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	mw = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < mw {
		goto eS
	}
	*(*int32)(unsafe.Add(a, uint32(gm))) = mw + 1
eS:
	mx = *(*int32)(unsafe.Add(a, uint32(gl)))
	if 1073741823 < mx {
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(gl))) = mx + 1
eT:
	my = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < my {
		goto b1
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = mz
	if mz != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
b1:
	cX = gl
	mA = 2
	gn = gm
	mB = b + 192
	goto eP
eQ:
	mH = 0
	mI = Fn9620(m, d, mH)
	a = m.M
	if mI != 0 {
		a5 = mI
		goto b0
	}
	Q = mH
	R = e
	S = 525
	T = d
	goto a
eR:
	mJ = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < mJ {
		goto b2
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = mK
	if mK != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
b2:
	mL = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < mL {
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = mL + 1
eU:
	mM = 0
	tE = m.G1
	tF = *(*int32)(unsafe.Add(a, uint32(tE)+uint32(_consts[367])))
	h = Fn9526(m, tF)
	a = m.M
	if h == 0 {
		hW = mM
		hX = e
		hY = 527
		hZ = d
		h0 = cY
		h1 = l0
		goto aF
	}
	mN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	tG = m.G11
	if mN == tG {
		goto eV
	}
	tH = m.G13
	if mN != tH {
		goto eW
	}
eV:
	mO = 0
	mP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < mP {
		gq = mO
		s = e
		d5 = mO
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = mP + 1
	mQ = 0
	gq = mQ
	s = e
	d5 = mQ
b3:
	mS = 0
	f = l0
	d6 = gq
	y = cY
	d7 = mS
	d8 = mS
as:
	a6 = d6
	X = d7
	O = d8
eX:
	if d5 != 0 {
		goto eY
	}
	tJ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	tK = m.G11
	mT = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if tJ != tK {
		goto eZ
	}
	if mT <= a6 {
		goto w
	}
	tL = *(*int32)(unsafe.Add(a, uint32(s)+12))
	gr = *(*int32)(unsafe.Add(a, uint32(tL+a6<<2)))
	mU = *(*int32)(unsafe.Add(a, uint32(gr)))
	if mU < 1073741824 {
		mW = mU
		gt = gr
		goto b4
	}
	gu = gr
b5:
	c5 = a6 + 1
	D = gu
e0:
	if X == 0 {
		goto at
	}
	nR = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < nR {
		goto at
	}
	nS = nR + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = nS
	if nS != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
at:
	nT = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < nT {
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = nT + 1
e1:
	un = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	uo = m.G32
	if un == uo {
		goto e2
	}
	el = bI
	a9 = l2
	ak = 0
	em = -2147483647
au:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ak
	I = Fn9528(m, a9, el, em)
	a = m.M
	if ak == 0 {
		goto av
	}
	nY = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < nY {
		goto av
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = nZ
	if nZ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
av:
	n0 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < n0 {
		goto b6
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = n1
	if n1 != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
b6:
	if I != 0 {
		goto e3
	}
	b7 = 0
	ao = b7
	ap = b7
	aq = b7
	ar = e
	as = 529
	at = s
	au = y
	av = h
	aw = b7
	ax = f
	ay = D
	az = O
	aA = d
	aB = b7
	aC = b7
	goto c
eW:
	d4 = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if d4 == 0 {
		p4 = mM
		p5 = 528
		p6 = d
		p7 = cY
		p8 = h
		goto aT
	}
	tI = *(*int32)(unsafe.Add(a, uint32(d4)+4))
	mR = *(*int32)(unsafe.Add(a, uint32(tI)+112))
	if mR != 0 {
		gq = -1
		s = d4
		d5 = mR
		goto b3
	}
	pv = 528
	pw = d4
	px = cY
	py = h
	pz = l0
	pA = 0
	pB = d
	goto a3
b7:
	ao = oI
	ap = oJ
	aq = oK
	ar = e
	as = oL
	at = s
	au = y
	av = h
	aw = oM
	ax = f
	ay = D
	az = I
	aA = d
	aB = oN
	aC = oO
	goto c
b8:
	oH = 0
	oI = oC
	oJ = oH
	oK = oD
	oL = oE
	oM = oF
	oN = oH
	oO = oG
	goto b7
e4:
	gU = 0
	oC = gU
	oD = gU
	oE = gS
	oF = gT
	oG = gU
	goto b8
aw:
	goto e4
e5:
	n5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < n5 {
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = n5 + 1
e6:
	n6 = 531
	al = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if al != 0 {
		goto e7
	}
	n7 = 0
	oC = h
	oD = n7
	oE = n6
	oF = gN
	oG = n7
	goto b8
w:
	mZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < mZ {
		goto b9
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = m0
	if m0 != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
b9:
	m1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < m1 {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = m1 + 1
e8:
	gv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = gv
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d
	tP = m.G1
	tQ = *(*int32)(unsafe.Add(a, uint32(tP)+uint32(_consts[368])))
	d9 = m.Env.PyObject_VectorcallMethod(m, tQ, b+192, int32(-2147483647), gv)
	a = m.M
	Fn9511(m, d)
	a = m.M
	if d9 != 0 {
		goto e9
	}
	ia = b
	ib = gv
	ic = e
	id = 534
	ie = d
	ig = y
	ih = h
	ii = f
	ij = X
	ik = O
	goto aH
eY:
	mX = m.T0[d5].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if mX != 0 {
		c5 = a6
		D = mX
		goto e0
	}
	mY = m.Env.PyErr_Occurred(m)
	a = m.M
	if mY == 0 {
		goto w
	}
	tM = m.G15
	tN = *(*int32)(unsafe.Add(a, uint32(tM)))
	tO = Fn9555(m, mY, tN)
	a = m.M
	if tO != 0 {
		goto fa
	}
	hu = 528
	hv = s
	hw = y
	hx = h
	hy = f
	hz = X
	hA = O
	hB = d
	goto Z
b4:
	*(*int32)(unsafe.Add(a, uint32(gt))) = mW + 1
	gu = gt
	goto b5
eZ:
	if mT <= a6 {
		goto w
	}
	gs = *(*int32)(unsafe.Add(a, uint32(s+16+a6<<2)))
	mV = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < mV {
		gu = gs
		goto b5
	}
	mW = mV
	gt = gs
	goto b4
fa:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
e9:
	m2 = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < m2 {
		goto ca
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = m3
	if m3 != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
ca:
	ea = 0
	eb = m.Env.PyList_New(m, ea)
	a = m.M
	if eb == ea {
		goto cb
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	tR = m.G11
	if m4 == tR {
		goto fb
	}
	tS = m.G13
	if m4 != tS {
		goto fc
	}
fb:
	m5 = 0
	m6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < m6 {
		t = d
		gw = m5
		ed = m5
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = m6 + 1
	m7 = 0
	t = d
	gw = m7
	ed = m7
cc:
	gx = 0
	bR = gx
	bS = gx
	bT = gx
	a7 = gw
fd:
	if ed != 0 {
		goto fe
	}
	tU = *(*int32)(unsafe.Add(a, uint32(t)+4))
	tV = m.G11
	m9 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if tU != tV {
		goto ff
	}
	if m9 <= a7 {
		goto x
	}
	tW = *(*int32)(unsafe.Add(a, uint32(t)+12))
	gy = *(*int32)(unsafe.Add(a, uint32(tW+a7<<2)))
	na = *(*int32)(unsafe.Add(a, uint32(gy)))
	if na < 1073741824 {
		gA = gy
		nc = na
		goto cd
	}
	gB = gy
ce:
	k = gB
	ni = a7 + 1
fg:
	nj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	t0 = m.G13
	if nj == t0 {
		goto fh
	}
	t1 = m.G11
	if nj != t1 {
		goto fi
	}
	nk = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if nk != 3 {
		cZ = nk
		goto cf
	}
	nl = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ef = *(*int32)(unsafe.Add(a, uint32(nl)))
	nm = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < nm {
		gC = nl
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(ef))) = nm + 1
	t2 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	gC = t2
fj:
	eg = *(*int32)(unsafe.Add(a, uint32(gC)+4))
	nn = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < nn {
		no = gC
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(eg))) = nn + 1
	t3 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	no = t3
fk:
	gD = *(*int32)(unsafe.Add(a, uint32(no)+8))
	np = *(*int32)(unsafe.Add(a, uint32(gD)))
	if np <= 1073741823 {
		nw = eg
		gG = gD
		nx = np
		ny = ef
		goto cg
	}
	c0 = eg
	c1 = gD
	c2 = ef
ch:
	nz = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < nz {
		bW = c0
		a8 = c1
		bX = c2
		goto y
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = nA
	if nA == 0 {
		nH = c0
		nI = c1
		nJ = k
		nK = c2
		goto ci
	}
	bW = c0
	a8 = c1
	bX = c2
y:
	Fn9511(m, bT)
	a = m.M
	Fn9511(m, bR)
	a = m.M
	Fn9511(m, bS)
	a = m.M
	uh = Fn9666(m, eb, a8)
	a = m.M
	if uh == 0 {
		bR = bW
		bS = a8
		bT = bX
		a7 = ni
		goto fd
	}
	c4 = 0
	bY = t
	bZ = c4
	b0 = c4
	b1 = c4
	b2 = bW
	b3 = a8
	b4 = bX
	b5 = c4
	b6 = c4
h:
	Fn9511(m, b3)
	a = m.M
	Fn9511(m, b4)
	a = m.M
	Fn9511(m, b2)
	a = m.M
	ao = bY
	ap = bZ
	aq = b0
	ar = e
	as = 535
	at = eb
	au = y
	av = h
	aw = b1
	ax = f
	ay = X
	az = O
	aA = d
	aB = b5
	aC = b6
	goto c
cb:
	aj = 0
	bY = aj
	bZ = aj
	b0 = aj
	b1 = ea
	b2 = aj
	b3 = aj
	b4 = aj
	b5 = aj
	b6 = aj
	goto h
fc:
	ec = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if ec == 0 {
		goto cb
	}
	ai = 0
	tT = *(*int32)(unsafe.Add(a, uint32(ec)+4))
	m8 = *(*int32)(unsafe.Add(a, uint32(tT)+112))
	if m8 == ai {
		bY = ec
		bZ = ai
		b0 = ai
		b1 = ea
		b2 = ai
		b3 = ai
		b4 = ai
		b5 = ai
		b6 = ai
		goto h
	}
	t = ec
	gw = -1
	ed = m8
	goto cc
cj:
	bY = t
	bZ = 0
	b0 = nN
	b1 = nO
	b2 = bR
	b3 = bS
	b4 = bT
	b5 = nP
	b6 = nQ
	goto h
z:
	gK = 0
	bY = t
	bZ = k
	b0 = gK
	b1 = ek
	b2 = bR
	b3 = bS
	b4 = bT
	b5 = gK
	b6 = gK
	goto h
ax:
	nL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < nL {
		goto ck
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = nM
	if nM != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ck:
	ui = Fn9659(m)
	a = m.M
	if ui != 0 {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = gJ
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = gI
	uj = m.G1
	uk = m.G34
	ul = *(*int32)(unsafe.Add(a, uint32(uk)))
	um = m.Env.PyErr_Format(m, ul, uj+55460, b+176)
	a = m.M
fl:
	nN = gH
	nO = 0
	nP = bU
	nQ = 0
	goto cj
x:
	nf = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < nf {
		goto cl
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ng
	if ng != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
cl:
	Fn9511(m, bS)
	a = m.M
	Fn9511(m, bT)
	a = m.M
	Fn9511(m, bR)
	a = m.M
	nh = 0
	Fn9511(m, nh)
	a = m.M
	cs = b
	ct = eb
	cu = nh
	cv = e
	cw = d
	cx = y
	cy = h
	cz = f
	cA = X
	cB = O
	goto j
fe:
	nd = m.T0[ed].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if nd != 0 {
		k = nd
		ni = a7
		goto fg
	}
	ne = m.Env.PyErr_Occurred(m)
	a = m.M
	if ne == 0 {
		goto x
	}
	tX = m.G15
	tY = *(*int32)(unsafe.Add(a, uint32(tX)))
	tZ = Fn9555(m, ne, tY)
	a = m.M
	if tZ != 0 {
		goto fm
	}
	ee = 0
	nN = ee
	nO = ee
	nP = ee
	nQ = ee
	goto cj
cd:
	*(*int32)(unsafe.Add(a, uint32(gA))) = nc + 1
	gB = gA
	goto ce
ff:
	if m9 <= a7 {
		goto x
	}
	gz = *(*int32)(unsafe.Add(a, uint32(t+16+a7<<2)))
	nb = *(*int32)(unsafe.Add(a, uint32(gz)))
	if 1073741823 < nb {
		gB = gz
		goto ce
	}
	gA = gz
	nc = nb
	goto cd
fm:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
ci:
	m.Env.X_Py_Dealloc(m, nJ)
	a = m.M
	bW = nH
	a8 = nI
	bX = nK
	goto y
fi:
	z = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if z != 0 {
		goto fn
	}
	ek = 0
	goto z
cg:
	*(*int32)(unsafe.Add(a, uint32(gG))) = nx + 1
	c0 = nw
	c1 = gG
	c2 = ny
	goto ch
fo:
	eh = *(*int32)(unsafe.Add(a, uint32(k)+16))
	nt = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < nt {
		goto fp
	}
	*(*int32)(unsafe.Add(a, uint32(eh))) = nt + 1
fp:
	ei = *(*int32)(unsafe.Add(a, uint32(k)+20))
	nu = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < nu {
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(ei))) = nu + 1
fq:
	gF = *(*int32)(unsafe.Add(a, uint32(k)+24))
	nv = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741824 <= nv {
		c0 = ei
		c1 = gF
		c2 = eh
		goto ch
	}
	nw = ei
	gG = gF
	nx = nv
	ny = eh
	goto cg
cf:
	if cZ < 4 {
		goto fr
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 3
	t4 = m.G1
	t5 = m.G34
	t6 = *(*int32)(unsafe.Add(a, uint32(t5)))
	t7 = m.Env.PyErr_Format(m, t6, t4+106415, b+144)
	a = m.M
	ek = 0
	goto z
fh:
	nq = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if nq == 3 {
		goto fo
	}
	cZ = nq
	goto cf
fr:
	gE = 0
	if cZ < gE {
		ek = gE
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cZ
	nr = m.G1
	if cZ == 1 {
		goto fs
	}
	ns = 29040
ft:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = nr + ns
	t8 = m.G34
	t9 = *(*int32)(unsafe.Add(a, uint32(t8)))
	ua = m.Env.PyErr_Format(m, t9, nr+55460, b+160)
	a = m.M
	ek = gE
	goto z
fs:
	ns = 106951
	goto ft
fn:
	nB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < nB {
		goto cm
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = nC
	if nC != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
cm:
	ub = m.G1
	uc = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(uc)+112))
	bU = m.T0[ej].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	if bU == 0 {
		nD = 0
		gH = nD
		gI = ub + 29040
		gJ = nD
		goto ax
	}
	ud = m.G1
	bV = m.T0[ej].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	if bV == 0 {
		gH = 0
		gI = ud + 106951
		gJ = 1
		goto ax
	}
	ue = m.G1
	c3 = m.T0[ej].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	if c3 == 0 {
		gH = bV
		gI = ue + 29040
		gJ = 2
		goto ax
	}
	nE = 0
	uf = m.T0[ej].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	ug = Fn9658(m, uf, 3)
	a = m.M
	if !(nE <= ug) {
		bY = t
		bZ = nE
		b0 = bV
		b1 = z
		b2 = bR
		b3 = bS
		b4 = bT
		b5 = bU
		b6 = c3
		goto h
	}
	nF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < nF {
		bW = bV
		a8 = c3
		bX = bU
		goto y
	}
	nG = nF + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = nG
	if nG != 0 {
		bW = bV
		a8 = c3
		bX = bU
		goto y
	}
	nH = bV
	nI = c3
	nJ = z
	nK = bU
	goto ci
e2:
	c6 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	nU = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < nU {
		goto fu
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = nU + 1
fu:
	nV = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < nV {
		goto fv
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = nV + 1
fv:
	gL = 2
	gM = b + 192
	nW = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < nW {
		el = gM
		a9 = c6
		ak = c7
		em = gL
		goto au
	}
	nX = nW + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = nX
	if nX != 0 {
		el = gM
		a9 = c6
		ak = c7
		em = gL
		goto au
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
	el = gM
	a9 = c6
	ak = c7
	em = gL
	goto au
e3:
	if O == 0 {
		goto ay
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < n2 {
		goto ay
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = n3
	if n3 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ay:
	gN = 0
	n4 = Fn9627(m, I, y)
	a = m.M
	if !(gN <= n4) {
		gS = 530
		gT = gN
		goto aw
	}
	if n4 == 0 {
		a6 = c5
		X = D
		O = I
		goto eX
	}
	goto e5
e7:
	n8 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < n8 {
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = n8 + 1
fw:
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = I
	n9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < n9 {
		goto fx
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = n9 + 1
fx:
	*(*int32)(unsafe.Add(a, uint32(al)+20)) = f
	oa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < oa {
		goto fy
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = oa + 1
fy:
	*(*int32)(unsafe.Add(a, uint32(al)+24)) = D
	up = *(*int32)(unsafe.Add(a, uint32(h)+4))
	uq = m.G32
	if up == uq {
		goto fz
	}
	ba = h
	am = 0
	en = bI
	eo = -2147483646
az:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = am
	ep = Fn9528(m, ba, en, eo)
	a = m.M
	if am == 0 {
		goto aA
	}
	of = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < of {
		goto aA
	}
	og = of + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = og
	if og != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aA:
	oh = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < oh {
		goto cn
	}
	oi = oh + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = oi
	if oi != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
cn:
	oj = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < oj {
		goto co
	}
	ok = oj + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = ok
	if ok != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
co:
	if ep != 0 {
		goto fA
	}
	gS = n6
	gT = 0
	goto aw
fz:
	c8 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ob = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < ob {
		goto fB
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = ob + 1
fB:
	oc = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < oc {
		goto fC
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = oc + 1
fC:
	gO = 3
	gP = b + 192
	od = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < od {
		ba = c8
		am = c9
		en = gP
		eo = gO
		goto az
	}
	oe = od + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = oe
	if oe != 0 {
		ba = c8
		am = c9
		en = gP
		eo = gO
		goto az
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	ba = c8
	am = c9
	en = gP
	eo = gO
	goto az
fA:
	ol = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < ol {
		goto cp
	}
	om = ol + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = om
	if om != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
cp:
	ur = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ur == 0 {
		goto fD
	}
	us = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eq = *(*int32)(unsafe.Add(a, uint32(us)))
	on = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < on {
		bb = eq
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(eq))) = on + 1
	bb = eq
cq:
	gQ = 0
	da = Fn9616(m, bb, gQ, gQ)
	a = m.M
	if da != 0 {
		goto fE
	}
	er = 0
	oI = er
	oJ = bb
	oK = er
	oL = 532
	oM = gQ
	oN = er
	oO = er
	goto b7
fD:
	oo = 0
	op = Fn9620(m, d, oo)
	a = m.M
	if op != 0 {
		bb = op
		goto cq
	}
	gS = 532
	gT = oo
	goto aw
fE:
	oq = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < oq {
		goto cr
	}
	or = oq + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = or
	if or != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
cr:
	os = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < os {
		goto cs
	}
	ot = os + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ot
	if ot != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
cs:
	ou = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ut = m.G27
	uu = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(uu)+uint32(_consts[358])))
	if ou != ut {
		goto fF
	}
	gR = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if gR&1 == 0 {
		goto fG
	}
	ov = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < ov {
		db = b8
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = ov + 1
	db = b8
ct:
	oA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < oA {
		f = db
		d6 = c5
		y = da
		d7 = D
		d8 = I
		goto as
	}
	oB = oA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = oB
	if oB != 0 {
		f = db
		d6 = c5
		y = da
		d7 = D
		d8 = I
		goto as
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	f = db
	d6 = c5
	y = da
	d7 = D
	d8 = I
	goto as
i:
	if b9 != 0 {
		db = b9
		goto ct
	}
	ca = 0
	ao = ca
	ap = ca
	aq = ca
	ar = e
	as = 533
	at = s
	au = da
	av = h
	aw = ca
	ax = f
	ay = D
	az = I
	aA = d
	aB = ca
	aC = ca
	goto c
fH:
	oy = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if ow != 0 {
		goto fI
	}
	oz = oy
fJ:
	uD = m.Env.PyLong_FromLong(m, oz+1)
	a = m.M
	b9 = uD
	goto i
fF:
	uA = m.G25
	if ou != uA {
		goto fK
	}
	u5 = *(*float64)(unsafe.Add(a, uint32(f)+8))
	uB = m.Env.PyFloat_FromDouble(m, base.F64_add(u5, float64(1)))
	a = m.M
	b9 = uB
	goto i
fG:
	ow = gR & 2
	ox = int32(uint32(gR) >> 3)
	if ox == 1 {
		goto fH
	}
	if ox != 2 {
		goto fL
	}
	u8 = int64(*(*uint32)(unsafe.Add(a, uint32(f)+16)))
	u9 = int64(*(*uint32)(unsafe.Add(a, uint32(f)+12)))
	re = u8<<30 | u9
	if ow != 0 {
		goto fM
	}
	rf = re
fN:
	uv = m.Env.PyLong_FromLongLong(m, rf+1)
	a = m.M
	b9 = uv
	goto i
fL:
	uw = m.G27
	ux = *(*int32)(unsafe.Add(a, uint32(uw)+48))
	uy = *(*int32)(unsafe.Add(a, uint32(ux)))
	uz = m.T0[uy].(func(*base.Module, int32, int32) int32)(m, f, b8)
	a = m.M
	b9 = uz
	goto i
fM:
	rf = 0 - re
	goto fN
fK:
	uC = m.Env.PyNumber_InPlaceAdd(m, f, b8)
	a = m.M
	b9 = uC
	goto i
fI:
	oz = 0 - oy
	goto fJ
bS:
	m.Env.X_Py_Dealloc(m, pb)
	a = m.M
	F = pa
	J = pc
	goto v
eD:
	E = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if E != 0 {
		goto fO
	}
	di = j
	dj = 0
	goto f
bQ:
	*(*int32)(unsafe.Add(a, uint32(gY))) = o2 + 1
	dd = gY
	de = o1
	goto bR
fP:
	et = *(*int32)(unsafe.Add(a, uint32(j)+16))
	oZ = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < oZ {
		goto fQ
	}
	*(*int32)(unsafe.Add(a, uint32(et))) = oZ + 1
fQ:
	gX = *(*int32)(unsafe.Add(a, uint32(j)+20))
	o0 = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741824 <= o0 {
		dd = gX
		de = et
		goto bR
	}
	gY = gX
	o1 = et
	o2 = o0
	goto bQ
bP:
	if dc < 3 {
		goto fR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	uH = m.G1
	uI = m.G34
	uJ = *(*int32)(unsafe.Add(a, uint32(uI)))
	uK = m.Env.PyErr_Format(m, uJ, uH+106415, b+96)
	a = m.M
	di = j
	dj = 0
	goto f
eC:
	oW = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if oW == 2 {
		goto fP
	}
	dc = oW
	goto bP
fR:
	gW = 0
	if dc < gW {
		di = j
		dj = gW
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dc
	oX = m.G1
	if dc == 1 {
		goto fS
	}
	oY = 29040
fT:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = oX + oY
	uL = m.G34
	uM = *(*int32)(unsafe.Add(a, uint32(uL)))
	uN = m.Env.PyErr_Format(m, uM, oX+55460, b+112)
	a = m.M
	di = j
	dj = gW
	goto f
fS:
	oY = 106951
	goto fT
fO:
	o5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < o5 {
		goto cu
	}
	o6 = o5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = o6
	if o6 != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
cu:
	uO = *(*int32)(unsafe.Add(a, uint32(E)+4))
	gZ = *(*int32)(unsafe.Add(a, uint32(uO)+112))
	cb = m.T0[gZ].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	if cb == 0 {
		pC = 0
		goto a1
	}
	df = m.T0[gZ].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	if df == 0 {
		pC = 1
		goto a1
	}
	o7 = 0
	uP = m.T0[gZ].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	uQ = Fn9658(m, uP, 2)
	a = m.M
	if !(o7 <= uQ) {
		pI = o7
		pJ = df
		pK = E
		goto a0
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < o8 {
		F = df
		J = cb
		goto v
	}
	o9 = o8 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = o9
	if o9 != 0 {
		F = df
		J = cb
		goto v
	}
	pa = df
	pb = E
	pc = cb
	goto bS
eG:
	dg = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	pi = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < pi {
		goto fU
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = pi + 1
fU:
	pj = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < pj {
		goto fV
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = pj + 1
fV:
	g0 = 2
	g1 = b + 192
	pk = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < pk {
		eu = g0
		an = dh
		ev = g1
		bc = dg
		goto aq
	}
	pl = pk + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = pl
	if pl != 0 {
		eu = g0
		an = dh
		ev = g1
		bc = dg
		goto aq
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
	eu = g0
	an = dh
	ev = g1
	bc = dg
	goto aq
eH:
	P = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if P == 0 {
		pq = 0
		cc = F
		ex = g2
		ey = J
		ez = pq
		eA = g3
		eB = pq
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = g2
	pr = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < pr {
		goto fW
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = pr + 1
fW:
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = J
	ps = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ps {
		goto fX
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ps + 1
fX:
	*(*int32)(unsafe.Add(a, uint32(P)+24)) = F
	uT = *(*int32)(unsafe.Add(a, uint32(d)+16))
	g5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uT <= g5 {
		goto fY
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g5 + 1
	uU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(uU+g5<<2))) = P
	ew = 0
aB:
	g7 = 0
	if ew == g7 {
		af = F
		ag = J
		a3 = oP
		goto ey
	}
	cc = F
	ex = g7
	ey = J
	ez = P
	eA = g3
	eB = g7
	goto n
fY:
	g6 = m.Env.PyList_Append(m, d, P)
	a = m.M
	pt = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < pt {
		ew = g6
		goto aB
	}
	pu = pt + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = pu
	if pu != 0 {
		ew = g6
		goto aB
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	ew = g6
	goto aB
c0:
	pG = 106951
	goto c1
cX:
	qd = 106951
	goto cY
ab:
	hm = v
	hn = hh
	ho = hi
	hp = qk
	hq = c
	hr = hl
	hs = hj
	ht = hk
	goto aa
}
func Fn10924(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bA, d, c, bB, bC, at, bD, bE, bF, s, au, bG, bH, bI, av, bJ int32
	var bK, aw, ax, F, bL, ay, G, az, aa, bM, bN, ab, b, w, j, bO int32
	var bP, aA, bQ, ac, aB, ad, aC, aD, ae, af, aE, aF, bR, bS, bT, aG int32
	var aH, aI, aJ, aK, ag, aL, H, aM, aN, bU, aO, ah, bV, aP, bW, bX int32
	var t, I, aQ, aR, bY, e, aS, aT, bZ, ai, b0, x, aU, aV, b1, b2 int32
	var b3, aW, g, b4, aX, b5, aY, b6, b7, f, y, aZ, a0, b8, a1, aj int32
	var b9, a2, ca, cb, u, cc, cd, z, A, a3, a4, ak, al, a5, a6, J int32
	var K, h, k, a7, v, a8, a9, ba, bb, bc, bd, am, ce, l, be, cf int32
	var cg, bf, bg, bh, bi, bj, bk, bl, bm, L, bn, bo, B, C, D, E int32
	var an, ao, ap, aq, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var bp, bq, n, o, p, q, r, br, bs, bt, bu, bv, bw, bx, by, i int32
	var ar, ch, bz, Z, as int32
	_ = bI
	bA = m.G0
	d = bA - 16
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bB {
	case 0:
		goto D
	case 1:
		goto E
	default:
		as = 0
	}
p:
	m.G0 = d + 16
	return as
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn10736(m, l0)
	a = m.M
	as = Z
	goto p
a:
	ar = 0
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ch == ar {
		Z = ar
		goto c
	}
	bz = m.G1
	Fn10926(m)
	a = m.M
	Fn10725(m, bz+37055, i, bz+3421)
	a = m.M
	Z = ar
	goto c
d:
	if p == 0 {
		goto f
	}
	br = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < br {
		goto f
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bs
	if bs != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	if r == 0 {
		goto g
	}
	bt = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bt {
		goto g
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bu
	if bu != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	if q == 0 {
		goto h
	}
	bv = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bv {
		goto h
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bw
	if bw != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	if n == 0 {
		i = o
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bx {
		i = o
		goto a
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = by
	if by != 0 {
		i = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	i = o
	goto a
q:
	bp = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bp {
		n = T
		o = U
		p = W
		q = X
		r = Y
		goto d
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bq
	if bq != 0 {
		n = T
		o = U
		p = W
		q = X
		r = Y
		goto d
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	n = T
	o = U
	p = W
	q = X
	r = Y
	goto d
i:
	if P == 0 {
		n = N
		o = O
		p = Q
		q = R
		r = S
		goto d
	}
	T = N
	U = O
	V = P
	W = Q
	X = R
	Y = S
	goto q
j:
	aq = 0
	N = aq
	O = an
	P = ao
	Q = aq
	R = aq
	S = ap
	goto i
k:
	j = ab
F:
	if w != 0 {
		goto G
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bP = m.G11
	aA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bO != bP {
		goto H
	}
	if aA <= j {
		goto e
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(bQ+j<<2)))
	aB = *(*int32)(unsafe.Add(a, uint32(ac)))
	if aB < 1073741824 {
		aD = aB
		ae = ac
		goto r
	}
	af = ac
s:
	ag = j + 1
	aL = af
I:
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aL
	if H == 0 {
		goto l
	}
	aM = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aM {
		goto l
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aN
	if aN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
l:
	bU = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[369])))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(bV)+72))
	if aP == 0 {
		goto J
	}
	bW = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, ah, aO)
	a = m.M
	t = bW
K:
	I = 0
	if t != 0 {
		goto L
	}
	an = 121
	ao = b
	ap = I
	goto j
E:
	az = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aa
	if l2 == aa {
		goto M
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ab = bN
	b = az
	w = bM
	goto k
D:
	bC = m.G5
	if l2 == bC {
		goto N
	}
	at = 119
	if l2 == 0 {
		i = at
		goto a
	}
	bD = m.G1
	bE = m.G16
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	m.Env.PyErr_SetString(m, bF, bD+38697)
	a = m.M
	i = at
	goto a
N:
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s == 0 {
		au = m.G1
		*(*int32)(unsafe.Add(a, uint32(d))) = au + 98141
		bG = m.G43
		bH = *(*int32)(unsafe.Add(a, uint32(bG)))
		bI = m.Env.PyErr_Format(m, bH, au+10539, d)
		a = m.M
		i = 120
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bJ = m.G11
	if av == bJ {
		goto O
	}
	bK = m.G13
	if av != bK {
		goto P
	}
O:
	aw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aw {
		ax = 0
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aw + 1
	ax = 0
Q:
	ab = 0
	b = s
	w = ax
	goto k
P:
	F = m.Env.PyObject_GetIter(m, s)
	a = m.M
	if F == 0 {
		i = 120
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bL)+112))
	if ay != 0 {
		ab = -1
		b = F
		w = ay
		goto k
	}
	G = 0
	T = G
	U = 120
	V = F
	W = G
	X = G
	Y = G
	goto q
M:
	an = 119
	ao = az
	ap = aa
	goto j
R:
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aS {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aS + 1
S:
	aT = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[370])))
	ai = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[371])))
	b0 = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, bZ, ai, b0)
	a = m.M
	if x == 0 {
		goto T
	}
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aU {
		g = x
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aU + 1
	g = x
t:
	b4 = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[372])))
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(b5)+72))
	if aY == 0 {
		goto U
	}
	b6 = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, g, aX)
	a = m.M
	f = b6
V:
	y = 119
	if f == 0 {
		B = y
		C = e
		D = g
		E = I
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aZ {
		goto u
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a0
	if a0 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	b8 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[373])))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(b9)+72))
	if a2 == 0 {
		goto W
	}
	ca = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, aj, a1)
	a = m.M
	u = ca
X:
	if u != 0 {
		goto Y
	}
	N = f
	O = y
	P = b
	Q = e
	R = 0
	S = I
	goto i
e:
	aG = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aG {
		goto v
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aH
	if aH != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
v:
	aI = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < aJ {
		Z = aI
		goto c
	}
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(aK))) = aJ + 1
	Z = aK
	goto c
G:
	aE = m.T0[w].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if aE != 0 {
		ag = j
		aL = aE
		goto I
	}
	aF = m.Env.PyErr_Occurred(m)
	a = m.M
	if aF == 0 {
		goto e
	}
	bR = m.G15
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = Fn10748(m, aF, bS)
	a = m.M
	if bT != 0 {
		goto Z
	}
	an = 120
	ao = b
	ap = 0
	goto j
r:
	*(*int32)(unsafe.Add(a, uint32(ae))) = aD + 1
	af = ae
	goto s
H:
	if aA <= j {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b+16+j<<2)))
	aC = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aC {
		af = ad
		goto s
	}
	aD = aC
	ae = ad
	goto r
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
J:
	bX = m.Env.PyObject_GetAttr(m, ah, aO)
	a = m.M
	t = bX
	goto K
L:
	aQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aQ {
		goto w
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aR
	if aR != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
w:
	bY = m.G5
	if t == bY {
		j = ag
		goto F
	}
	goto R
b:
	N = 0
	O = B
	P = b
	Q = C
	R = D
	S = E
	goto i
x:
	B = 119
	C = e
	D = 0
	E = I
	goto b
T:
	aV = m.Env.PyErr_Occurred(m)
	a = m.M
	if aV == 0 {
		goto aa
	}
	b1 = m.G20
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_GivenExceptionMatches(m, aV, b2)
	a = m.M
	if b3 == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aa:
	aW = Fn10732(m, ai)
	a = m.M
	if aW == 0 {
		goto x
	}
	g = aW
	goto t
U:
	b7 = m.Env.PyObject_GetAttr(m, g, aX)
	a = m.M
	f = b7
	goto V
W:
	cb = m.Env.PyObject_GetAttr(m, aj, a1)
	a = m.M
	u = cb
	goto X
Y:
	cc = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cd = m.G32
	if cc == cd {
		goto ab
	}
	J = -2147483647
	K = d + 12
	h = 0
	k = f
m:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	a7 = 0
	v = Fn10717(m, k, K, J, a7)
	a = m.M
	if h == a7 {
		goto n
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a8 {
		goto n
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a9
	if a9 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	ba = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ba {
		goto y
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bb
	if bb != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
y:
	bc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bc {
		goto z
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bd
	if bd != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	am = 0
	if v != 0 {
		goto ac
	}
	B = y
	C = e
	D = am
	E = 0
	goto b
ab:
	z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	A = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a3 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = a3 + 1
ad:
	a4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a4 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = a4 + 1
ae:
	ak = 2
	al = d + 8
	a5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a5 {
		J = ak
		K = al
		h = A
		k = z
		goto m
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a6
	if a6 != 0 {
		J = ak
		K = al
		h = A
		k = z
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	J = ak
	K = al
	h = A
	k = z
	goto m
ac:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	ce = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[374])))
	if l == 0 {
		B = y
		C = e
		D = am
		E = v
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < be {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = be + 1
af:
	cf = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[375])))
	bf = m.Env.PyObject_VectorcallMethod(m, cg, d+8, int32(-2147483647), l)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bg {
		goto A
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bh
	if bh != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	bi = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bi {
		goto B
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bj
	if bj != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
B:
	bk = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bk {
		goto C
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bl
	if bl != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	if bf == 0 {
		bm = 0
		B = y
		C = bm
		D = am
		E = bm
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ag
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if L == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bn = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bn {
		goto o
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bo
	if bo != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	as = bf
	goto p
}
