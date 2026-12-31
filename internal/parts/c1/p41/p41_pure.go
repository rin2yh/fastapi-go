//go:build !arm64 && !amd64

package p41

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p40"
	"unsafe"
)

func Fn1315(m *base.Module, l0 int32) int32 {
	a := m.M
	var kw, c, kx, dz, ky, kz, kA, dA, dB, bZ, cU, dC, dD, dE, dF, dG int32
	var dH, cV, kB, kC, kD, kE, cW, dI, cX, dJ, kF, dK, cY, kG, dL, kH int32
	var dM, dN, dO, dP, dQ, dR, dS, cZ, x, a9, dT, dU, c0, kI, kJ, aM int32
	var b0, aj, kK, kL, dV, dW, kM, dX, dY, c1, ba, kN, kO, c2, b1, c3 int32
	var c4, b2, b3, c5, c6, b4, c7, kP, kQ, dZ, d0, b5, kR, b6, d1, d2 int32
	var kS, d3, d4, c8, b7, d5, d6, d7, c9, da, d8, d9, ea, eb, ec, db int32
	var ed, kT, kU, kV, ee, bb, kW, ef, dc, kX, eg, kY, eh, kZ, k0, ei int32
	var bc, ej, ek, el, em, k1, k2, en, k3, k4, dd, k5, eo, k6, k7, k8 int32
	var de, k9, la, lb, lc, df, ld, le, ep, lf, lg, lh, li, lj, lk, ll int32
	var lm, ln, eq, aN, er, es, lo, lp, lq, et, eu, b8, lr, ls, aO, ev int32
	var lt, lu, lv, ew, ex, ey, lw, ez, lx, ak, eA, ly, eB, aP, eC, lz int32
	var lA, lB, eD, eE, eF, eG, eH, lC, eI, lD, al, eJ, lE, lF, aQ, eK int32
	var eL, lG, lH, lI, eM, eN, eO, eP, eQ, lJ, C, lK, am, eR, lL, eS int32
	var aR, eT, lM, lN, lO, eU, eV, eW, eX, dg, lP, lQ, lR, aS, eY, eZ int32
	var lS, lT, lU, e0, e1, lV, lW, N, lX, e2, lY, e3, lZ, l1, aT, bd int32
	var e4, e5, e6, l2, l3, aU, e7, e8, e9, fa, l4, l5, l6, fb, fc, be int32
	var l7, l8, l9, ma, an, mb, fd, fe, mc, md, me, ff, fg, dh, b9, mf int32
	var fh, mg, mh, g, fi, bf, mi, mj, mk, ml, O, mm, mn, mo, mp, fj int32
	var mq, mr, fk, fl, fm, fn, fo, bg, ms, mt, mu, mv, P, mw, mx, my int32
	var mz, fp, mA, mB, fq, fr, fs, ft, fu, bh, mC, mD, mE, mF, Q, mG int32
	var mH, mI, mJ, fv, mK, mL, fw, fx, fy, fz, fA, bi, mM, mN, mO, mP int32
	var R, mQ, mR, mS, mT, fB, mU, mV, fC, fD, fE, fF, fG, bj, mW, mX int32
	var mY, mZ, S, m0, m1, m2, m3, fH, m4, m5, fI, fJ, fK, fL, fM, m6 int32
	var m7, fN, ca, m8, ao, m9, fO, fP, na, nb, nc, fQ, fR, fS, fT, bk int32
	var nd, ne, nf, ng, ap, nh, fU, fV, ni, nj, nk, fW, fX, bl, nl, nm int32
	var nn, no, aq, np, cb, fY, nq, nr, ns, fZ, f0, nt, nu, aV, f1, v int32
	var f2, f3, f4, t, f5, f6, u, f7, nv, nw, T, nx, f8, ny, f9, nz int32
	var nA, s, ga, gb, gc, di, gd, nB, nC, b, ge, nD, nE, gf, gg, nF int32
	var nG, nH, gh, nI, nJ, nK, nL, gi, gj, gk, nM, nN, gl, gm, gn, nO int32
	var nP, gp, gq, gr, nQ, nR, gs, gt, gu, nS, nT, gv, gw, gx, nU, nV int32
	var gy, gz, gA, nW, nX, gB, gC, gD, nY, nZ, n0, gE, n1, n2, n3, n4 int32
	var gF, gG, gH, n5, n6, n7, gI, n8, n9, oa, ob, gJ, gK, gL, oc, od int32
	var oe, gM, of, og, oh, oi, gN, dj, gO, gP, bm, oj, ok, ol, om, U int32
	var on, oo, op, oq, gQ, or, os, gR, gS, gT, gU, gV, bn, ot, ou, ov int32
	var ow, V, ox, oy, oz, oA, gW, oB, oC, gX, gY, gZ, g0, g1, bo, oD int32
	var oE, oF, oG, W, oH, oI, oJ, oK, g2, oL, oM, g3, g4, g5, g6, bp int32
	var cc, oN, oO, X, oP, g7, oQ, g8, oR, oS, ar, g9, ha, bq, oT, oU int32
	var oV, oW, aW, oX, hb, as, hc, hd, he, hf, oY, oZ, o0, hg, o1, o2 int32
	var hh, hi, hj, hk, br, cd, o3, o4, Y, o5, hl, o6, hm, o7, o8, at int32
	var hn, ho, bs, o9, pa, pb, pc, aX, pd, hp, au, hq, hr, hs, ht, pe int32
	var pf, pg, hu, ph, pi, hv, hw, hx, hy, bt, ce, pj, pk, Z, pl, hz int32
	var pm, hA, pn, po, av, hB, hC, bu, pp, pq, pr, ps, aY, pt, hD, aw int32
	var hE, hF, hG, hH, pu, pv, pw, hI, px, py, hJ, hK, hL, hM, bv, cf int32
	var pz, pA, aa, pB, hN, pC, hO, pD, pE, ax, hP, hQ, bw, pF, pG, pH int32
	var pI, aZ, pJ, hR, ay, hS, hT, hU, hV, pK, pL, pM, hW, pN, pO, hX int32
	var hY, hZ, h0, bx, cg, pP, pQ, ab, pR, h1, pS, h2, pT, pU, az, h3 int32
	var h4, by, pV, pW, pX, pY, a0, pZ, h5, aA, h6, h7, h8, h9, p0, p1 int32
	var p2, ia, p3, p4, ib, ic, id, ie, p5, p6, aB, ig, p7, ih, ii, p8 int32
	var p9, qa, ij, ik, il, im, in, io, ip, iq, ir, is, qb, qc, a1, w int32
	var it, iu, iv, iw, ch, h, ix, iy, iz, i, iA, dk, iB, qd, qe, d int32
	var dl, iC, qf, qg, iD, iE, iF, qh, qi, qj, iG, qk, ql, qm, qn, iH int32
	var dm, bz, qo, qp, qq, qr, ac, qs, qt, qu, qv, iI, qw, qx, iJ, iK int32
	var iL, iM, iN, bA, qy, qz, qA, qB, ad, qC, qD, qE, qF, iO, qG, qH int32
	var iP, iQ, iR, iS, iT, bB, qI, qJ, qK, qL, ae, qM, qN, qO, qP, iU int32
	var qQ, qR, iV, iW, iX, iY, iZ, bC, qS, qT, qU, qV, af, qW, qX, qY int32
	var qZ, i0, q0, q1, i1, i2, i3, i4, i5, bD, q2, q3, q4, q5, ag, q6 int32
	var q7, q8, q9, i6, ra, rb, i7, i8, i9, ja, jb, bE, rc, rd, re, rf int32
	var ah, rg, rh, ri, rj, jc, rk, rl, jd, je, jf, jg, jh, bF, rm, rn int32
	var ro, rp, ai, rq, rr, rs, rt, ji, ru, rv, jj, jk, jl, jm, jn, dn int32
	var rw, rx, I, ry, jo, rz, rA, bG, jp, jq, jr, js, do, dp, a2, jt int32
	var ju, jv, jw, jx, rB, rC, rD, jy, jz, jA, jB, jC, jD, jE, jF, jG int32
	var jH, jI, jJ, rE, rF, bH, a3, jK, jL, jM, jN, rG, rH, rI, jO, jP int32
	var a4, jQ, jR, rJ, rK, rL, jS, jT, jU, jV, jW, jX, dq, dr, ds, jY int32
	var bI, bJ, bK, J, K, L, aC, dt, a5, a6, jZ, j0, j1, ci, cj, ck int32
	var cl, j2, j3, j4, j5, j6, D, E, F, G, H, du, aD, aE, aF, aG int32
	var cm, a7, a8, j7, cn, co, cp, y, z, A, B, cq, j, k, l, n int32
	var o, p, q, r, cr, cs, bL, ct, cu, cv, cw, cx, cy, j8, j9, cz int32
	var cA, cB, cC, cD, cE, cF, cG, ka, kb, bM, bN, bO, bP, bQ, bR, bS int32
	var cH, cI, cJ, cK, cL, cM, cN, kc, kd, bT, bU, bV, bW, aH, bX, ke int32
	var kf, cO, cP, cQ, cR, cS, kg, kh, aI, aJ, aK, aL, ki, kj, kk, kl int32
	var km, kn, bY, ko, rM, rN, rO, dv, dw, kp, kq, e, f, rP, kr, rQ int32
	var rR, dx, ks, cT, rS, kt, ku, rT, rU, rV, rW, rX, rY, kv, dy int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = kF, mb, mm, mw, mG, mQ, m0, m9, nh, np, on, ox, oH, oX, pd, pt
	_, _, _, _, _, _, _, _, _, _, _ = pJ, pZ, p7, qs, qC, qM, qW, q6, rg, rq, ry
	kw = m.G0
	c = kw - 256
	m.G0 = c
	kx = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[0])))
	if dz == 0 {
		goto a3
	}
	if dz != l0 {
		goto a4
	}
	dy = 0
x:
	m.G0 = c + 256
	return dy
a3:
	dA = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < dA {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = dA + 1
a5:
	dB = m.G1
	*(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[0]))) = l0
	bZ = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[1]))) = bZ
	cU = 0
	if bZ != 0 {
		goto a6
	}
	e = cU
	f = 1
a:
	rP = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[0])))
	if kr == 0 {
		goto a7
	}
	rQ = m.G1
	rR = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[1])))
	if e^1|base.B2i32(rR == 0) != 0 {
		cT = kr
		goto a8
	}
	dx = m.G1
	Fn1332(m, dx+66117, f, dx+2799)
	a = m.M
	ks = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[0])))
	if ks == 0 {
		goto g
	}
	cT = ks
a8:
	rS = m.G1
	*(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[0]))) = 0
	kt = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < kt {
		goto g
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = ku
	if ku != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
g:
	rX = m.G1
	rY = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[0])))
	if rY != 0 {
		goto a9
	}
	kv = -1
ba:
	dy = kv
	goto x
a4:
	ky = m.G1
	kz = m.G6
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	m.Env.PyErr_SetString(m, kA, ky+105403)
	a = m.M
	dy = -1
	goto x
a6:
	dC = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < dC {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = dC + 1
bb:
	dD = m.G1
	dE = m.Env.PyImport_AddModuleRef(m, dD+21141)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[2]))) = dE
	if dE == 0 {
		e = cU
		f = 1
		goto a
	}
	dF = m.G1
	dG = m.Env.PyImport_AddModuleRef(m, dF+68976)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[3]))) = dG
	if dG == 0 {
		e = cU
		f = 1
		goto a
	}
	dH = 0
	cV = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[0])))
	kC = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[2])))
	kD = m.Env.PyObject_SetAttrString(m, kB, cV+88690, kC)
	a = m.M
	if !(dH <= kD) {
		e = dH
		f = 1
		goto a
	}
	kE = m.G7
	cW = *(*int32)(unsafe.Add(a, uint32(kE)))
	if cW&-65536 == 51314688 {
		goto bc
	}
	dI = 16
	*(*int32)(unsafe.Add(a, uint32(c+32))) = int32(uint32(cW) >> 24)
	*(*int32)(unsafe.Add(a, uint32(c+36))) = int32(uint32(cW)>>(uint(dI)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 64424509443
	cX = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cX + 66122
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cX + 58180
	dJ = c + 48
	kF = m.Env.PyOS_snprintf(m, dJ, int32(200), cX+79676, c+dI)
	a = m.M
	dK = 1
	cY = 0
	kG = m.Env.PyErr_WarnEx(m, cY, dJ, dK)
	a = m.M
	if kG < cY {
		e = cY
		f = dK
		goto a
	}
bc:
	dL = 0
	kH = m.G1
	dM = m.Env.PyTuple_New(m, dL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[4]))) = dM
	if dM == 0 {
		e = dL
		f = 1
		goto a
	}
	dN = 0
	dO = m.G1
	dP = m.Env.PyBytes_FromStringAndSize(m, dO+107542, dN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[5]))) = dP
	if dP == 0 {
		e = dN
		f = 1
		goto a
	}
	dQ = 0
	dR = m.G1
	dS = m.Env.PyUnicode_FromStringAndSize(m, dR+107542, dQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[6]))) = dS
	if dS == 0 {
		e = dQ
		f = 1
		goto a
	}
	cZ = 0
	x = m.Env.PyBytes_FromStringAndSize(m, cZ, int32(6539))
	a = m.M
	if x == cZ {
		e = cZ
		f = 1
		goto a
	}
	a9 = x + 16
	dT = 0
	dU = dT
	c0 = dT
bd:
	kI = m.G1
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(kI+173968+c0))))
	aM = dU
	b0 = kJ | 65280
	aj = c0 + 1
be:
	if b0&1 == 0 {
		goto bf
	}
	kK = m.G1
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(kK+173968+aj))))
	*(*uint8)(unsafe.Add(a, uint32(a9+aM))) = uint8(kL)
	dV = 1
	b2 = aM + dV
	b3 = aj + dV
bg:
	if 6539 <= uint32(b2) {
		goto bh
	}
	if b0&512 == 0 {
		dU = b2
		c0 = b3
		goto bd
	}
	aM = b2
	b0 = int32(uint32(b0) >> 1)
	aj = b3
	goto be
bh:
	if b3 != 4052 {
		goto bi
	}
	c5 = 0
	c6 = c5
	b4 = c5
	c7 = c5
bj:
	kP = m.G1
	kQ = int32(*(*uint16)(unsafe.Add(a, uint32(kP+173232+b4))))
	dZ = kQ & 4095
	d0 = 0
	b5 = m.Env.PyUnicode_DecodeUTF8(m, a9+c6, dZ, d0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = b5
	if b5 == d0 {
		b6 = b5
		goto y
	}
	if uint32(c7) < 27 {
		b6 = b5
		goto y
	}
	m.Env.PyUnicode_InternInPlace(m, c+48)
	a = m.M
	kR = *(*int32)(unsafe.Add(a, uint32(c)+48))
	b6 = kR
y:
	if b6 != 0 {
		goto bk
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < d1 {
		goto z
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = d2
	if d2 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
z:
	e = 0
	f = 1
	goto a
bf:
	dW = aj + 2
	kM = m.G1
	dX = kM + 173968 + aj
	dY = int32(*(*int8)(unsafe.Add(a, uint32(dX))))
	c1 = dY & 255
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(dX+1))))
	if dY <= -1 {
		goto bl
	}
	c2 = dW
	b1 = ba
	c3 = c1
A:
	c4 = b1 + 3
	if c4 == 0 {
		goto bm
	}
	base.MemoryCopy(m, a9+aM, a9+(aM-(c3+b1))+-3, c4)
bm:
	b2 = c4 + aM
	b3 = c2
	goto bg
bl:
	if !(base.I32_extend8_s(ba) < 0) {
		c2 = dW
		b1 = ba & 31
		c3 = ba<<2&384 + c1
		goto A
	}
	kN = m.G1
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(kN+173968+aj+2))))
	c2 = aj + 3
	b1 = kO
	c3 = ba<<7&16256 + c1
	goto A
bi:
	rM = m.G1
	rN = m.G6
	rO = *(*int32)(unsafe.Add(a, uint32(rN)))
	m.Env.PyErr_SetString(m, rO, rM+78180)
	a = m.M
	dv = 0
	dw = 1
	kp = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < kp {
		e = dv
		f = dw
		goto a
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = kq
	if kq != 0 {
		e = dv
		f = dw
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	e = dv
	f = dw
	goto a
bn:
	c8 = d3
	b7 = -92
bo:
	d5 = m.G1
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(d5+173872+b7+92))))
	d7 = m.Env.PyBytes_FromStringAndSize(m, a9+c8, d6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d5+919716+b7+968))) = d7
	if d7 != 0 {
		goto bp
	}
	c9 = 0
	da = 1
	d8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < d8 {
		e = c9
		f = da
		goto a
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = d9
	if d9 != 0 {
		e = c9
		f = da
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	e = c9
	f = da
	goto a
bk:
	kS = m.G1
	*(*int32)(unsafe.Add(a, uint32(kS+919716+b4+240))) = b6
	d3 = c6 + dZ
	d4 = c7 + 1
	if d4 != 159 {
		c6 = d3
		b4 = b4 + 4
		c7 = d4
		goto bj
	}
	goto bn
bq:
	eb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eb {
		goto B
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ec
	if ec != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
B:
	db = 240
br:
	ed = 1
	kT = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(kT+919716+db)))
	kV = m.Env.PyObject_Hash(m, kU)
	a = m.M
	if kV == -1 {
		goto bs
	}
	ee = db + 4
	if ee != 968 {
		db = ee
		goto br
	}
	bb = 0
	kW = m.G1
	ef = m.Env.PyLong_FromLong(m, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[7]))) = ef
	if ef == bb {
		e = bb
		f = ed
		goto a
	}
	dc = 1
	kX = m.G1
	eg = m.Env.PyLong_FromLong(m, dc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[8]))) = eg
	if eg == 0 {
		e = bb
		f = dc
		goto a
	}
	kY = m.G1
	eh = m.Env.PyLong_FromLong(m, int32(78))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[9]))) = eh
	if eh == 0 {
		e = bb
		f = dc
		goto a
	}
	kZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if kZ != 0 {
		goto d
	}
	k0 = m.G8
	*(*int32)(unsafe.Add(a, uint32(c))) = k0
	ei = 1
	bc = m.Env.PyTuple_Pack(m, ei, c)
	a = m.M
	if bc == 0 {
		goto bt
	}
	ej = m.G1
	ek = Fn1316(m, 0, ej+723440, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[10]))) = ek
	el = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < el {
		en = ek
		goto bu
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = em
	if em != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bv:
	k1 = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[10])))
	en = k2
bu:
	if en != 0 {
		goto bw
	}
bt:
	k3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k3 != 0 {
		bY = ei
		goto l
	}
bw:
	k4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k4 != 0 {
		goto d
	}
	dd = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[10])))
	eo = Fn1316(m, k5, dd+723528, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[11]))) = eo
	if eo != 0 {
		goto bx
	}
	k6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k6 != 0 {
		goto d
	}
bx:
	k7 = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[12])))
	if k8 == 0 {
		goto by
	}
	de = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[0])))
	la = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[13])))
	lb = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[14])))
	lc = m.Env.PyObject_SetAttr(m, k9, la, lb)
	a = m.M
	if lc < 0 {
		goto d
	}
by:
	df = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if df == 0 {
		goto d
	}
	ld = m.G1
	le = m.Env.PyDict_GetItemString(m, df, ld+66122)
	a = m.M
	if le != 0 {
		goto bz
	}
	ep = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[0])))
	lg = m.Env.PyDict_SetItemString(m, df, ep+66122, lf)
	a = m.M
	if lg < 0 {
		goto d
	}
bz:
	lh = Fn1317(m)
	a = m.M
	if lh < 0 {
		goto d
	}
	li = Fn1318(m)
	a = m.M
	if li < 0 {
		goto d
	}
	lj = Fn1319(m)
	a = m.M
	if lj < 0 {
		goto d
	}
	lk = Fn1320(m)
	a = m.M
	if lk < 0 {
		goto d
	}
	ll = Fn1321(m)
	a = m.M
	if ll < 0 {
		goto d
	}
	lm = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[15])))
	eq = 0
	aN = Fn1322(m, ln, eq, eq)
	a = m.M
	if aN != 0 {
		goto bA
	}
	e = 1
	f = 6
	goto a
bp:
	ea = b7 + 4
	if ea != 0 {
		c8 = c8 + d6
		b7 = ea
		goto bo
	}
	goto bq
d:
	ko = 1
	e = ko
	f = ko
	goto a
l:
	e = 1
	f = bY
	goto a
n:
	if aI == 0 {
		goto s
	}
	ki = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ki {
		goto s
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = kj
	if kj != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
s:
	if aL == 0 {
		goto t
	}
	kk = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < kk {
		goto t
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = kl
	if kl != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
t:
	if aK == 0 {
		bY = aJ
		goto l
	}
	km = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < km {
		bY = aJ
		goto l
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = kn
	if kn != 0 {
		bY = aJ
		goto l
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	bY = aJ
	goto l
C:
	kg = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < kg {
		aI = cO
		aJ = cP
		aK = cQ
		aL = cR
		goto n
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = kh
	if kh != 0 {
		aI = cO
		aJ = cP
		aK = cQ
		aL = cR
		goto n
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
	aI = cO
	aJ = cP
	aK = cQ
	aL = cR
	goto n
o:
	if aH == 0 {
		goto u
	}
	ke = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ke {
		goto u
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = kf
	if kf != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
u:
	if bX == 0 {
		aI = bT
		aJ = bU
		aK = bV
		aL = bW
		goto n
	}
	cO = bT
	cP = bU
	cQ = bV
	cR = bW
	cS = bX
	goto C
D:
	kc = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < kc {
		bT = cH
		bU = cI
		bV = cJ
		bW = cK
		aH = cM
		bX = cN
		goto o
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = kd
	if kd != 0 {
		bT = cH
		bU = cI
		bV = cJ
		bW = cK
		aH = cM
		bX = cN
		goto o
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
	bT = cH
	bU = cI
	bV = cJ
	bW = cK
	aH = cM
	bX = cN
	goto o
p:
	if bQ == 0 {
		bT = bM
		bU = bN
		bV = bO
		bW = bP
		aH = bR
		bX = bS
		goto o
	}
	cH = bM
	cI = bN
	cJ = bO
	cK = bP
	cL = bQ
	cM = bR
	cN = bS
	goto D
E:
	ka = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < ka {
		bM = cz
		bN = cA
		bO = cB
		bP = cD
		bQ = cE
		bR = cF
		bS = cG
		goto p
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = kb
	if kb != 0 {
		bM = cz
		bN = cA
		bO = cB
		bP = cD
		bQ = cE
		bR = cF
		bS = cG
		goto p
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
	bM = cz
	bN = cA
	bO = cB
	bP = cD
	bQ = cE
	bR = cF
	bS = cG
	goto p
v:
	j8 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < j8 {
		goto F
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = j9
	if j9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
F:
	if cu == 0 {
		bM = cr
		bN = cs
		bO = ct
		bP = cv
		bQ = cw
		bR = cx
		bS = cy
		goto p
	}
	cz = cr
	cA = cs
	cB = ct
	cC = cu
	cD = cv
	cE = cw
	cF = cx
	cG = cy
	goto E
b:
	cr = j
	cs = k
	bL = l
	ct = 0
	cu = n
	cv = o
	cw = p
	cx = q
	cy = r
	goto v
c:
	cq = 0
	j = cq
	k = y
	l = z
	n = A
	o = cq
	p = B
	q = cq
	r = cq
	goto b
q:
	y = cn
	z = co
	A = cp
	B = 0
	goto c
j:
	j7 = 0
	y = a7
	z = a8
	A = j7
	B = j7
	goto c
h:
	cm = 0
	j = cm
	k = aD
	l = aE
	n = aF
	o = cm
	p = cm
	q = aG
	r = cm
	goto b
e:
	du = 0
	cz = du
	cA = D
	cB = du
	cC = E
	cD = du
	cE = F
	cF = G
	cG = H
	goto E
G:
	D = j3
	E = j4
	F = j5
	G = j6
	H = 0
	goto e
r:
	j2 = 0
	cr = ci
	cs = 121
	bL = u
	ct = j2
	cu = t
	cv = j2
	cw = cj
	cx = ck
	cy = cl
	goto v
H:
	ci = j0
	cj = b
	ck = j1
	cl = s
	goto r
k:
	jZ = 0
	j = jZ
	k = a5
	l = u
	n = t
	o = jZ
	p = b
	q = a6
	r = s
	goto b
i:
	dt = 0
	j = dt
	k = aC
	l = u
	n = t
	o = dt
	p = b
	q = dt
	r = s
	goto b
f:
	j = J
	k = K
	l = u
	n = t
	o = 0
	p = b
	q = L
	r = s
	goto b
m:
	j = 0
	k = bI
	l = u
	n = t
	o = bJ
	p = b
	q = bK
	r = s
	goto b
w:
	jY = 0
	cr = jY
	cs = dq
	bL = u
	ct = dr
	cu = t
	cv = jY
	cw = b
	cx = ds
	cy = s
	goto v
I:
	jX = 0
	cO = jX
	cP = jU
	cQ = jV
	cR = jX
	cS = jW
	goto C
bs:
	e = 0
	f = ed
	goto a
bA:
	er = 0
	es = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[1])))
	lp = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[15])))
	lq = m.Env.PyDict_SetItem(m, lo, lp, aN)
	a = m.M
	if !(er <= lq) {
		y = 6
		z = aN
		A = er
		B = 0
		goto c
	}
	et = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < et {
		goto J
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eu
	if eu != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
J:
	b8 = 0
	lr = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[16])))
	aO = Fn1322(m, ls, b8, b8)
	a = m.M
	if aO == 0 {
		e = 1
		f = 7
		goto a
	}
	ev = m.G1
	lt = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[1])))
	lu = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[16])))
	lv = m.Env.PyDict_SetItem(m, lt, lu, aO)
	a = m.M
	if !(0 <= lv) {
		y = 7
		z = aO
		A = b8
		B = 0
		goto c
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ew {
		goto K
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ex
	if ex != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
K:
	ey = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = lw
	ez = 1
	lx = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[18])))
	ak = Fn1322(m, lx, c+48, ez)
	a = m.M
	if ak == 0 {
		e = ez
		f = 8
		goto a
	}
	eA = 8
	ly = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[17])))
	aP = Fn1323(m, ak, eB)
	a = m.M
	if aP == 0 {
		cn = eA
		co = ak
		cp = b8
		goto q
	}
	eC = 0
	lz = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[1])))
	lB = m.Env.PyDict_SetItem(m, lA, eB, aP)
	a = m.M
	if !(eC <= lB) {
		y = eA
		z = ak
		A = aP
		B = eC
		goto c
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eD {
		goto L
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eE
	if eE != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
L:
	eF = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eF {
		goto M
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eG
	if eG != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
M:
	eH = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = lC
	eI = 1
	lD = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[18])))
	al = Fn1322(m, lD, c+48, eI)
	a = m.M
	if al == 0 {
		e = eI
		f = 9
		goto a
	}
	eJ = 9
	lE = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[19])))
	aQ = Fn1323(m, al, lF)
	a = m.M
	if aQ == 0 {
		a7 = eJ
		a8 = al
		goto j
	}
	eK = 0
	eL = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[1])))
	lH = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[20])))
	lI = m.Env.PyDict_SetItem(m, lG, lH, aQ)
	a = m.M
	if lI < eK {
		y = eJ
		z = al
		A = aQ
		B = eK
		goto c
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eM {
		goto N
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eN
	if eN != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
N:
	eO = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eO {
		goto O
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eP
	if eP != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
O:
	eQ = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = lJ
	C = 1
	lK = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[22])))
	am = Fn1322(m, lK, c+48, C)
	a = m.M
	if am == 0 {
		e = C
		f = 10
		goto a
	}
	eR = 10
	lL = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[21])))
	aR = Fn1323(m, am, eS)
	a = m.M
	if aR == 0 {
		a7 = eR
		a8 = am
		goto j
	}
	eT = 0
	lM = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[1])))
	lO = m.Env.PyDict_SetItem(m, lN, eS, aR)
	a = m.M
	if lO < eT {
		y = eR
		z = am
		A = aR
		B = eT
		goto c
	}
	eU = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eU {
		goto P
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eV
	if eV != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
P:
	eW = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eW {
		goto Q
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eX
	if eX != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
Q:
	dg = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = lP
	lQ = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = lQ
	lR = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = lR
	aS = Fn1324(m, c+48, 3)
	a = m.M
	if aS == 0 {
		e = C
		f = 12
		goto a
	}
	eY = 0
	eZ = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[1])))
	lT = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[26])))
	lU = m.Env.PyDict_SetItem(m, lS, lT, aS)
	a = m.M
	if !(eY <= lU) {
		y = 12
		z = aS
		A = eY
		B = 0
		goto c
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < e0 {
		goto R
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = e1
	if e1 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
R:
	lV = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[16])))
	N = Fn1325(m, lW)
	a = m.M
	if N == 0 {
		e = C
		f = 19
		goto a
	}
	lX = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[27])))
	lY = *(*int32)(unsafe.Add(a, uint32(N)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(lY)+72))
	if e3 == 0 {
		goto bB
	}
	lZ = m.T0[e3].(func(*base.Module, int32, int32) int32)(m, N, e2)
	a = m.M
	aT = lZ
bC:
	if aT != 0 {
		goto bD
	}
	bd = 0
	cH = bd
	cI = 19
	cJ = bd
	cK = bd
	cL = N
	cM = bd
	cN = bd
	goto D
bB:
	l1 = m.Env.PyObject_GetAttr(m, N, e2)
	a = m.M
	aT = l1
	goto bC
bD:
	e4 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < e4 {
		goto S
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = e5
	if e5 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
S:
	e6 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = e6
	l2 = m.G1
	l3 = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l3
	aU = Fn1326(m, aT, c+52, -2147483647, e6)
	a = m.M
	e7 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < e7 {
		goto T
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = e8
	if e8 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
T:
	if aU == 0 {
		e = C
		f = 19
		goto a
	}
	e9 = 0
	fa = m.G1
	l4 = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[1])))
	l5 = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[29])))
	l6 = m.Env.PyDict_SetItem(m, l4, l5, aU)
	a = m.M
	if !(e9 <= l6) {
		y = 19
		z = aU
		A = e9
		B = 0
		goto c
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fb {
		goto U
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fc
	if fc != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
U:
	be = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[30])))
	l8 = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[31])))
	l9 = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[1])))
	ma = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[32])))
	an = Fn1327(m, be+723072, l7, l8, l9, ma)
	a = m.M
	if an == 0 {
		e = C
		f = 21
		goto a
	}
	mb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	fd = 0
	fe = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[1])))
	md = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[30])))
	me = m.Env.PyDict_SetItem(m, mc, md, an)
	a = m.M
	if !(fd <= me) {
		y = 21
		z = an
		A = fd
		B = 0
		goto c
	}
	ff = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ff {
		goto V
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fg
	if fg != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
V:
	dh = 0
	b9 = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[4])))
	fh = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[33])))
	mg = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[31])))
	mh = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[34])))
	g = Fn1328(m, dh, mf, fh, fh, dh, mg, mh)
	a = m.M
	if g == 0 {
		e = C
		f = 27
		goto a
	}
	fi = 50
	bf = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[35])))
	mj = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[31])))
	mk = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[1])))
	ml = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[36])))
	O = Fn1327(m, bf+723088, mi, mj, mk, ml)
	a = m.M
	if O == 0 {
		cn = fi
		co = g
		cp = dh
		goto q
	}
	mm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, O)
	a = m.M
	mn = *(*int32)(unsafe.Add(a, uint32(g)+4))
	mo = m.G9
	mp = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[37])))
	if mn != mo {
		goto bE
	}
	mq = m.Env.PyDict_SetItem(m, g, fj, O)
	a = m.M
	fk = mq
bF:
	fl = 0
	if fk < fl {
		aD = fi
		aE = g
		aF = fl
		aG = O
		goto h
	}
	fm = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fm {
		goto W
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fn
	if fn != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
W:
	fo = 64
	bg = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[38])))
	mt = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[31])))
	mu = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[1])))
	mv = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[39])))
	P = Fn1327(m, bg+723104, ms, mt, mu, mv)
	a = m.M
	if P == 0 {
		a7 = fo
		a8 = g
		goto j
	}
	mw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	mx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	my = m.G9
	mz = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[40])))
	if mx != my {
		goto bG
	}
	mA = m.Env.PyDict_SetItem(m, g, fp, P)
	a = m.M
	fq = mA
bH:
	fr = 0
	if fq < fr {
		aD = fo
		aE = g
		aF = fr
		aG = P
		goto h
	}
	fs = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fs {
		goto X
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ft
	if ft != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
X:
	fu = 69
	bh = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[41])))
	mD = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[31])))
	mE = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[1])))
	mF = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[42])))
	Q = Fn1327(m, bh+723120, mC, mD, mE, mF)
	a = m.M
	if Q == 0 {
		a7 = fu
		a8 = g
		goto j
	}
	mG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Q)
	a = m.M
	mH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	mI = m.G9
	mJ = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[43])))
	if mH != mI {
		goto bI
	}
	mK = m.Env.PyDict_SetItem(m, g, fv, Q)
	a = m.M
	fw = mK
bJ:
	fx = 0
	if fw < fx {
		aD = fu
		aE = g
		aF = fx
		aG = Q
		goto h
	}
	fy = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fy {
		goto Y
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fz
	if fz != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
Y:
	fA = 87
	bi = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[44])))
	mN = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[31])))
	mO = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[1])))
	mP = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[45])))
	R = Fn1327(m, bi+723136, mM, mN, mO, mP)
	a = m.M
	if R == 0 {
		a7 = fA
		a8 = g
		goto j
	}
	mQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	mR = *(*int32)(unsafe.Add(a, uint32(g)+4))
	mS = m.G9
	mT = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[46])))
	if mR != mS {
		goto bK
	}
	mU = m.Env.PyDict_SetItem(m, g, fB, R)
	a = m.M
	fC = mU
bL:
	fD = 0
	if fC < fD {
		aD = fA
		aE = g
		aF = fD
		aG = R
		goto h
	}
	fE = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fE {
		goto Z
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fF
	if fF != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
Z:
	fG = 94
	bj = m.G1
	mW = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[47])))
	mX = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[31])))
	mY = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[1])))
	mZ = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[48])))
	S = Fn1327(m, bj+723152, mW, mX, mY, mZ)
	a = m.M
	if S == 0 {
		a7 = fG
		a8 = g
		goto j
	}
	m0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	m1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m2 = m.G9
	m3 = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[49])))
	if m1 != m2 {
		goto bM
	}
	m4 = m.Env.PyDict_SetItem(m, g, fH, S)
	a = m.M
	fI = m4
bN:
	fJ = 0
	if fI < fJ {
		aD = fG
		aE = g
		aF = fJ
		aG = S
		goto h
	}
	fK = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fK {
		goto aa
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fL
	if fL != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aa:
	fM = m.G1
	m6 = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[4])))
	m7 = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[33])))
	fN = 27
	ca = 0
	m8 = m.G8
	ao = Fn1329(m, m8, m7, m6, g, ca, ca)
	a = m.M
	if ao == ca {
		cn = fN
		co = g
		cp = ca
		goto q
	}
	m9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ao)
	a = m.M
	fO = 0
	fP = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[1])))
	nb = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[33])))
	nc = m.Env.PyDict_SetItem(m, na, nb, ao)
	a = m.M
	if nc < fO {
		aD = fN
		aE = g
		aF = fO
		aG = ao
		goto h
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fQ {
		goto ab
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fR
	if fR != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ab:
	fS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fS {
		goto ac
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fT
	if fT != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ac:
	bk = m.G1
	nd = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[50])))
	ne = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[31])))
	nf = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[1])))
	ng = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[51])))
	ap = Fn1327(m, bk+723168, nd, ne, nf, ng)
	a = m.M
	if ap != 0 {
		goto bO
	}
	e = C
	f = 103
	goto a
bE:
	mr = m.Env.PyObject_SetItem(m, g, fj, O)
	a = m.M
	fk = mr
	goto bF
bG:
	mB = m.Env.PyObject_SetItem(m, g, fp, P)
	a = m.M
	fq = mB
	goto bH
bI:
	mL = m.Env.PyObject_SetItem(m, g, fv, Q)
	a = m.M
	fw = mL
	goto bJ
bK:
	mV = m.Env.PyObject_SetItem(m, g, fB, R)
	a = m.M
	fC = mV
	goto bL
bM:
	m5 = m.Env.PyObject_SetItem(m, g, fH, S)
	a = m.M
	fI = m5
	goto bN
bO:
	nh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	fU = 0
	fV = m.G1
	ni = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[1])))
	nj = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[50])))
	nk = m.Env.PyDict_SetItem(m, ni, nj, ap)
	a = m.M
	if !(fU <= nk) {
		y = 103
		z = ap
		A = fU
		B = 0
		goto c
	}
	fW = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fW {
		goto ad
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fX
	if fX != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ad:
	bl = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[52])))
	nm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[31])))
	nn = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[1])))
	no = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[53])))
	aq = Fn1327(m, bl+723184, nl, nm, nn, no)
	a = m.M
	if aq == 0 {
		e = C
		f = 108
		goto a
	}
	np = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	cb = 0
	fY = m.G1
	nq = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[1])))
	nr = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[52])))
	ns = m.Env.PyDict_SetItem(m, nq, nr, aq)
	a = m.M
	if !(cb <= ns) {
		y = 108
		z = aq
		A = cb
		B = 0
		goto c
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fZ {
		goto ae
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = f0
	if f0 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ae:
	nt = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[33])))
	aV = Fn1325(m, nu)
	a = m.M
	if aV == 0 {
		e = C
		f = 121
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aV
	f1 = 121
	v = m.Env.PyTuple_FromArray(m, c+48, int32(1))
	a = m.M
	if v == 0 {
		cn = f1
		co = aV
		cp = cb
		goto q
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < f2 {
		goto af
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = f3
	if f3 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
af:
	f4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < f4 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = f4 + 1
bP:
	t = Fn1330(m, v)
	a = m.M
	if t == 0 {
		aD = f1
		aE = v
		aF = cb
		aG = v
		goto h
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < f5 {
		goto ag
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = f6
	if f6 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ag:
	u = m.Env.PyDict_New(m)
	a = m.M
	if u == 0 {
		j3 = 121
		j4 = t
		j5 = 0
		j6 = v
		goto G
	}
	f7 = 0
	nv = m.G1
	nw = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[15])))
	T = Fn1325(m, nw)
	a = m.M
	if T != 0 {
		goto bQ
	}
	ga = 0
bR:
	ci = f7
	cj = ga
	ck = v
	cl = 0
	goto r
bS:
	gb = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gb {
		goto ah
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gc
	if gc != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ah:
	di = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[23])))
	nB = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[31])))
	nC = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[54])))
	b = Fn1328(m, s, t, gd, gd, u, nB, nC)
	a = m.M
	if b != 0 {
		goto bT
	}
	ci = f7
	cj = 0
	ck = v
	cl = s
	goto r
bQ:
	nx = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[55])))
	ny = *(*int32)(unsafe.Add(a, uint32(T)+4))
	f9 = *(*int32)(unsafe.Add(a, uint32(ny)+72))
	if f9 == 0 {
		goto bU
	}
	nz = m.T0[f9].(func(*base.Module, int32, int32) int32)(m, T, f8)
	a = m.M
	s = nz
bV:
	if s != 0 {
		goto bS
	}
	ga = T
	goto bR
bU:
	nA = m.Env.PyObject_GetAttr(m, T, f8)
	a = m.M
	s = nA
	goto bV
bT:
	if t == v {
		goto bW
	}
	ge = 0
	nD = m.G1
	nE = m.Env.PyDict_SetItemString(m, b, nD+89022, v)
	a = m.M
	if nE < ge {
		j0 = ge
		j1 = v
		goto H
	}
bW:
	gf = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gf {
		goto ai
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gg
	if gg != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ai:
	nF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nG = m.G9
	nH = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[56])))
	if nF != nG {
		goto bX
	}
	nI = m.G14
	nJ = m.Env.PyDict_SetItem(m, b, gh, nI)
	a = m.M
	gi = nJ
bY:
	gj = 0
	if gj <= gi {
		goto bZ
	}
	gk = 0
	j = gk
	k = 178
	l = u
	n = t
	o = gk
	p = b
	q = gj
	r = s
	goto b
bX:
	nK = m.G14
	nL = m.Env.PyObject_SetItem(m, b, gh, nK)
	a = m.M
	gi = nL
	goto bY
bZ:
	nM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nN = m.G9
	gl = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[57])))
	gn = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[58])))
	if nM != nN {
		goto b0
	}
	nO = m.Env.PyDict_SetItem(m, b, gn, gm)
	a = m.M
	gp = nO
b1:
	gq = 0
	if gq <= gp {
		goto b2
	}
	gr = 0
	j = gr
	k = 179
	l = u
	n = t
	o = gr
	p = b
	q = gq
	r = s
	goto b
b0:
	nP = m.Env.PyObject_SetItem(m, b, gn, gm)
	a = m.M
	gp = nP
	goto b1
b2:
	nQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nR = m.G9
	gs = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[59])))
	gu = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[60])))
	if nQ != nR {
		goto b3
	}
	nS = m.Env.PyDict_SetItem(m, b, gu, gt)
	a = m.M
	gv = nS
b4:
	gw = 0
	if gw <= gv {
		goto b5
	}
	gx = 0
	j = gx
	k = 180
	l = u
	n = t
	o = gx
	p = b
	q = gw
	r = s
	goto b
b3:
	nT = m.Env.PyObject_SetItem(m, b, gu, gt)
	a = m.M
	gv = nT
	goto b4
b5:
	nU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nV = m.G9
	gy = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[9])))
	gA = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[61])))
	if nU != nV {
		goto b6
	}
	nW = m.Env.PyDict_SetItem(m, b, gA, gz)
	a = m.M
	gB = nW
b7:
	gC = 0
	if gC <= gB {
		goto b8
	}
	gD = 0
	j = gD
	k = 181
	l = u
	n = t
	o = gD
	p = b
	q = gC
	r = s
	goto b
b6:
	nX = m.Env.PyObject_SetItem(m, b, gA, gz)
	a = m.M
	gB = nX
	goto b7
b8:
	nY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nZ = m.G9
	n0 = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[62])))
	if nY != nZ {
		goto b9
	}
	n1 = m.G14
	n2 = m.Env.PyDict_SetItem(m, b, gE, n1)
	a = m.M
	gF = n2
ca:
	gG = 0
	if gG <= gF {
		goto cb
	}
	gH = 0
	j = gH
	k = 182
	l = u
	n = t
	o = gH
	p = b
	q = gG
	r = s
	goto b
b9:
	n3 = m.G14
	n4 = m.Env.PyObject_SetItem(m, b, gE, n3)
	a = m.M
	gF = n4
	goto ca
cb:
	n5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n6 = m.G9
	n7 = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[63])))
	if n5 != n6 {
		goto cc
	}
	n8 = m.G5
	n9 = m.Env.PyDict_SetItem(m, b, gI, n8)
	a = m.M
	gJ = n9
cd:
	gK = 0
	if gK <= gJ {
		goto ce
	}
	gL = 0
	j = gL
	k = 183
	l = u
	n = t
	o = gL
	p = b
	q = gK
	r = s
	goto b
cc:
	oa = m.G5
	ob = m.Env.PyObject_SetItem(m, b, gI, oa)
	a = m.M
	gJ = ob
	goto cd
ce:
	oc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	od = m.G9
	oe = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[64])))
	if oc != od {
		goto cf
	}
	of = m.G26
	og = m.Env.PyDict_SetItem(m, b, gM, of)
	a = m.M
	gN = og
cg:
	dj = 0
	if dj <= gN {
		goto ch
	}
	gO = 0
	j = gO
	k = 184
	l = u
	n = t
	o = gO
	p = b
	q = dj
	r = s
	goto b
cf:
	oh = m.G26
	oi = m.Env.PyObject_SetItem(m, b, gM, oh)
	a = m.M
	gN = oi
	goto cg
ch:
	gP = 186
	bm = m.G1
	oj = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[65])))
	ok = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[31])))
	ol = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[1])))
	om = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[66])))
	U = Fn1327(m, bm+723200, oj, ok, ol, om)
	a = m.M
	if U == 0 {
		a5 = gP
		a6 = dj
		goto k
	}
	on = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, U)
	a = m.M
	oo = *(*int32)(unsafe.Add(a, uint32(b)+4))
	op = m.G9
	oq = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[67])))
	if oo != op {
		goto ci
	}
	or = m.Env.PyDict_SetItem(m, b, gQ, U)
	a = m.M
	gR = or
cj:
	gS = 0
	if gS <= gR {
		goto ck
	}
	j = gS
	k = gP
	l = u
	n = t
	o = 0
	p = b
	q = U
	r = s
	goto b
ci:
	os = m.Env.PyObject_SetItem(m, b, gQ, U)
	a = m.M
	gR = os
	goto cj
ck:
	gT = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gT {
		goto aj
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gU
	if gU != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aj:
	gV = 205
	bn = m.G1
	ot = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[68])))
	ou = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[31])))
	ov = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[1])))
	ow = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[69])))
	V = Fn1327(m, bn+723216, ot, ou, ov, ow)
	a = m.M
	if V == 0 {
		aC = gV
		goto i
	}
	ox = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	oy = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oz = m.G9
	oA = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[70])))
	if oy != oz {
		goto cl
	}
	oB = m.Env.PyDict_SetItem(m, b, gW, V)
	a = m.M
	gX = oB
cm:
	gY = 0
	if gX < gY {
		J = gY
		K = gV
		L = V
		goto f
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gZ {
		goto ak
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = g0
	if g0 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ak:
	g1 = 218
	bo = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[71])))
	oE = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[31])))
	oF = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[1])))
	oG = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[72])))
	W = Fn1327(m, bo+723232, oD, oE, oF, oG)
	a = m.M
	if W == 0 {
		aC = g1
		goto i
	}
	oH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	oI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oJ = m.G9
	oK = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[73])))
	if oI != oJ {
		goto cn
	}
	oL = m.Env.PyDict_SetItem(m, b, g2, W)
	a = m.M
	g3 = oL
co:
	g4 = 0
	if g3 < g4 {
		J = g4
		K = g1
		L = W
		goto f
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < g5 {
		goto al
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = g6
	if g6 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
al:
	bp = 237
	cc = 0
	oN = m.G1
	oO = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[15])))
	X = Fn1325(m, oO)
	a = m.M
	if X == cc {
		a5 = bp
		a6 = cc
		goto k
	}
	oP = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[74])))
	oQ = *(*int32)(unsafe.Add(a, uint32(X)+4))
	g8 = *(*int32)(unsafe.Add(a, uint32(oQ)+72))
	if g8 == 0 {
		goto cp
	}
	oR = m.T0[g8].(func(*base.Module, int32, int32) int32)(m, X, g7)
	a = m.M
	ar = oR
cq:
	if ar == 0 {
		bI = bp
		bJ = X
		bK = cc
		goto m
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < g9 {
		goto am
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ha
	if ha != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
am:
	bq = m.G1
	oT = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[75])))
	oU = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[31])))
	oV = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[1])))
	oW = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[76])))
	aW = Fn1327(m, bq+723248, oT, oU, oV, oW)
	a = m.M
	if aW == 0 {
		dq = bp
		dr = ar
		ds = cc
		goto w
	}
	oX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aW
	hb = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = hb
	as = Fn1326(m, ar, c+52, -2147483647, hb)
	a = m.M
	hc = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < hc {
		goto an
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = hd
	if hd != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
an:
	he = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < he {
		goto ao
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hf
	if hf != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ao:
	if as == 0 {
		aC = bp
		goto i
	}
	oY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oZ = m.G9
	o0 = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[77])))
	if oY != oZ {
		goto cr
	}
	o1 = m.Env.PyDict_SetItem(m, b, hg, as)
	a = m.M
	hh = o1
cs:
	hi = 0
	if hh < hi {
		J = hi
		K = bp
		L = as
		goto f
	}
	hj = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hj {
		goto ap
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hk
	if hk != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ap:
	br = 247
	cd = 0
	o3 = m.G1
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[15])))
	Y = Fn1325(m, o4)
	a = m.M
	if Y == cd {
		a5 = br
		a6 = cd
		goto k
	}
	o5 = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[74])))
	o6 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	hm = *(*int32)(unsafe.Add(a, uint32(o6)+72))
	if hm == 0 {
		goto ct
	}
	o7 = m.T0[hm].(func(*base.Module, int32, int32) int32)(m, Y, hl)
	a = m.M
	at = o7
cu:
	if at == 0 {
		bI = br
		bJ = Y
		bK = cd
		goto m
	}
	hn = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hn {
		goto aq
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ho
	if ho != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aq:
	bs = m.G1
	o9 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[78])))
	pa = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[31])))
	pb = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[1])))
	pc = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[79])))
	aX = Fn1327(m, bs+723264, o9, pa, pb, pc)
	a = m.M
	if aX == 0 {
		J = at
		K = br
		L = cd
		goto f
	}
	pd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aX
	hp = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = hp
	au = Fn1326(m, at, c+52, -2147483647, hp)
	a = m.M
	hq = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < hq {
		goto ar
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = hr
	if hr != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
ar:
	hs = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hs {
		goto as
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ht
	if ht != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
as:
	if au == 0 {
		aC = br
		goto i
	}
	pe = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pf = m.G9
	pg = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[80])))
	if pe != pf {
		goto cv
	}
	ph = m.Env.PyDict_SetItem(m, b, hu, au)
	a = m.M
	hv = ph
cw:
	hw = 0
	if hv < hw {
		J = hw
		K = br
		L = au
		goto f
	}
	hx = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hx {
		goto at
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = hy
	if hy != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
at:
	bt = 254
	ce = 0
	pj = m.G1
	pk = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[15])))
	Z = Fn1325(m, pk)
	a = m.M
	if Z == ce {
		a5 = bt
		a6 = ce
		goto k
	}
	pl = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[74])))
	pm = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	hA = *(*int32)(unsafe.Add(a, uint32(pm)+72))
	if hA == 0 {
		goto cx
	}
	pn = m.T0[hA].(func(*base.Module, int32, int32) int32)(m, Z, hz)
	a = m.M
	av = pn
cy:
	if av == 0 {
		bI = bt
		bJ = Z
		bK = ce
		goto m
	}
	hB = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hB {
		goto au
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hC
	if hC != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
au:
	bu = m.G1
	pp = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[81])))
	pq = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[31])))
	pr = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[1])))
	ps = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[82])))
	aY = Fn1327(m, bu+723280, pp, pq, pr, ps)
	a = m.M
	if aY == 0 {
		dq = bt
		dr = av
		ds = ce
		goto w
	}
	pt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aY
	hD = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = hD
	aw = Fn1326(m, av, c+52, -2147483647, hD)
	a = m.M
	hE = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < hE {
		goto av
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = hF
	if hF != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
av:
	hG = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < hG {
		goto aw
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = hH
	if hH != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aw:
	if aw == 0 {
		aC = bt
		goto i
	}
	pu = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pv = m.G9
	pw = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[83])))
	if pu != pv {
		goto cz
	}
	px = m.Env.PyDict_SetItem(m, b, hI, aw)
	a = m.M
	hJ = px
cA:
	hK = 0
	if hJ < hK {
		J = hK
		K = bt
		L = aw
		goto f
	}
	hL = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < hL {
		goto ax
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = hM
	if hM != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ax:
	bv = 265
	cf = 0
	pz = m.G1
	pA = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[15])))
	aa = Fn1325(m, pA)
	a = m.M
	if aa == cf {
		a5 = bv
		a6 = cf
		goto k
	}
	pB = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[74])))
	pC = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	hO = *(*int32)(unsafe.Add(a, uint32(pC)+72))
	if hO == 0 {
		goto cB
	}
	pD = m.T0[hO].(func(*base.Module, int32, int32) int32)(m, aa, hN)
	a = m.M
	ax = pD
cC:
	if ax == 0 {
		bI = bv
		bJ = aa
		bK = cf
		goto m
	}
	hP = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hP {
		goto ay
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hQ
	if hQ != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ay:
	bw = m.G1
	pF = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[84])))
	pG = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[31])))
	pH = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[1])))
	pI = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[85])))
	aZ = Fn1327(m, bw+723296, pF, pG, pH, pI)
	a = m.M
	if aZ == 0 {
		J = ax
		K = bv
		L = cf
		goto f
	}
	pJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aZ
	hR = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = hR
	ay = Fn1326(m, ax, c+52, -2147483647, hR)
	a = m.M
	hS = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < hS {
		goto az
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = hT
	if hT != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
az:
	hU = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hU {
		goto aA
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hV
	if hV != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aA:
	if ay == 0 {
		aC = bv
		goto i
	}
	pK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pL = m.G9
	pM = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[86])))
	if pK != pL {
		goto cD
	}
	pN = m.Env.PyDict_SetItem(m, b, hW, ay)
	a = m.M
	hX = pN
cE:
	hY = 0
	if hX < hY {
		J = hY
		K = bv
		L = ay
		goto f
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < hZ {
		goto aB
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = h0
	if h0 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aB:
	bx = 277
	cg = 0
	pP = m.G1
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)+uint32(_consts[15])))
	ab = Fn1325(m, pQ)
	a = m.M
	if ab == cg {
		a5 = bx
		a6 = cg
		goto k
	}
	pR = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[74])))
	pS = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	h2 = *(*int32)(unsafe.Add(a, uint32(pS)+72))
	if h2 == 0 {
		goto cF
	}
	pT = m.T0[h2].(func(*base.Module, int32, int32) int32)(m, ab, h1)
	a = m.M
	az = pT
cG:
	if az == 0 {
		bI = bx
		bJ = ab
		bK = cg
		goto m
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < h3 {
		goto aC
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = h4
	if h4 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aC:
	by = m.G1
	pV = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[87])))
	pW = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[31])))
	pX = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[1])))
	pY = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[88])))
	a0 = Fn1327(m, by+723312, pV, pW, pX, pY)
	a = m.M
	if a0 == 0 {
		dq = bx
		dr = az
		ds = cg
		goto w
	}
	pZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a0
	h5 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = h5
	aA = Fn1326(m, az, c+52, -2147483647, h5)
	a = m.M
	h6 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < h6 {
		goto aD
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = h7
	if h7 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aD:
	h8 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < h8 {
		goto aE
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = h9
	if h9 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aE:
	if aA == 0 {
		aC = bx
		goto i
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	p1 = m.G9
	p2 = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(p2)+uint32(_consts[89])))
	if p0 != p1 {
		goto cH
	}
	p3 = m.Env.PyDict_SetItem(m, b, ia, aA)
	a = m.M
	ib = p3
cI:
	ic = 0
	if ib < ic {
		J = ic
		K = bx
		L = aA
		goto f
	}
	id = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < id {
		goto aF
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ie
	if ie != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aF:
	p5 = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[23])))
	aB = Fn1329(m, s, p6, t, b, u, 1)
	a = m.M
	if aB != 0 {
		goto cJ
	}
	ig = 0
	ci = ig
	cj = b
	ck = ig
	cl = s
	goto r
cl:
	oC = m.Env.PyObject_SetItem(m, b, gW, V)
	a = m.M
	gX = oC
	goto cm
cn:
	oM = m.Env.PyObject_SetItem(m, b, g2, W)
	a = m.M
	g3 = oM
	goto co
cp:
	oS = m.Env.PyObject_GetAttr(m, X, g7)
	a = m.M
	ar = oS
	goto cq
cr:
	o2 = m.Env.PyObject_SetItem(m, b, hg, as)
	a = m.M
	hh = o2
	goto cs
ct:
	o8 = m.Env.PyObject_GetAttr(m, Y, hl)
	a = m.M
	at = o8
	goto cu
cv:
	pi = m.Env.PyObject_SetItem(m, b, hu, au)
	a = m.M
	hv = pi
	goto cw
cx:
	po = m.Env.PyObject_GetAttr(m, Z, hz)
	a = m.M
	av = po
	goto cy
cz:
	py = m.Env.PyObject_SetItem(m, b, hI, aw)
	a = m.M
	hJ = py
	goto cA
cB:
	pE = m.Env.PyObject_GetAttr(m, aa, hN)
	a = m.M
	ax = pE
	goto cC
cD:
	pO = m.Env.PyObject_SetItem(m, b, hW, ay)
	a = m.M
	hX = pO
	goto cE
cF:
	pU = m.Env.PyObject_GetAttr(m, ab, h1)
	a = m.M
	az = pU
	goto cG
cH:
	p4 = m.Env.PyObject_SetItem(m, b, ia, aA)
	a = m.M
	ib = p4
	goto cI
cJ:
	p7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aB)
	a = m.M
	ih = 0
	ii = m.G1
	p8 = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[1])))
	p9 = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[23])))
	qa = m.Env.PyDict_SetItem(m, p8, p9, aB)
	a = m.M
	if qa < ih {
		j0 = ih
		j1 = aB
		goto H
	}
	ij = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ij {
		goto aG
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ik
	if ik != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aG:
	il = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < il {
		goto aH
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = im
	if im != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
aH:
	in = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < in {
		goto aI
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = io
	if io != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aI:
	ip = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ip {
		goto aJ
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = iq
	if iq != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aJ:
	ir = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ir {
		goto aK
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = is
	if is != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aK:
	qb = m.G1
	qc = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[23])))
	a1 = Fn1325(m, qc)
	a = m.M
	if a1 == 0 {
		e = 1
		f = 289
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a1
	w = m.Env.PyTuple_FromArray(m, c+48, int32(1))
	a = m.M
	if w == 0 {
		it = 0
		j3 = 289
		j4 = a1
		j5 = it
		j6 = it
		goto G
	}
	iu = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < iu {
		goto aL
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = iv
	if iv != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aL:
	iw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < iw {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = iw + 1
cK:
	ch = 289
	h = Fn1330(m, w)
	a = m.M
	if h == 0 {
		y = ch
		z = w
		A = w
		B = 0
		goto c
	}
	ix = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ix {
		goto aM
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = iy
	if iy != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aM:
	iz = 0
	i = Fn1331(m, iz, h)
	a = m.M
	if i != 0 {
		goto cL
	}
	jp = ch
	jq = w
	jr = 0
	js = iz
cM:
	do = 0
	j = do
	k = jp
	l = jq
	n = jr
	o = do
	p = js
	q = do
	r = h
	goto b
cN:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = I
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dp
	a2 = Fn1326(m, bG, c+52, -2147483647, dp)
	a = m.M
	jt = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < jt {
		goto aN
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = ju
	if ju != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
aN:
	if a2 != 0 {
		goto cO
	}
	jv = 0
	j = dp
	k = jo
	l = I
	n = i
	o = jv
	p = d
	q = jv
	r = h
	goto b
cL:
	iA = 0
	dk = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[24])))
	qd = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[31])))
	qe = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[90])))
	d = Fn1328(m, i, h, iB, iB, iA, qd, qe)
	a = m.M
	if d == 0 {
		dl = 0
		j = dl
		k = ch
		l = w
		n = i
		o = dl
		p = dl
		q = iA
		r = h
		goto b
	}
	if h == w {
		goto cP
	}
	iC = 0
	qf = m.G1
	qg = m.Env.PyDict_SetItemString(m, d, qf+89022, w)
	a = m.M
	if !(iC <= qg) {
		iD = 0
		j = iD
		k = ch
		l = w
		n = i
		o = iD
		p = d
		q = iC
		r = h
		goto b
	}
cP:
	iE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < iE {
		goto aO
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = iF
	if iF != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aO:
	qh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	qi = m.G9
	qj = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(qj)+uint32(_consts[62])))
	if qh != qi {
		goto cQ
	}
	qk = m.G26
	ql = m.Env.PyDict_SetItem(m, d, iG, qk)
	a = m.M
	iH = ql
cR:
	dm = 0
	if dm <= iH {
		goto cS
	}
	D = 296
	E = i
	F = d
	G = dm
	H = h
	goto e
cQ:
	qm = m.G26
	qn = m.Env.PyObject_SetItem(m, d, iG, qm)
	a = m.M
	iH = qn
	goto cR
cS:
	bz = m.G1
	qo = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[91])))
	qp = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[31])))
	qq = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[1])))
	qr = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[92])))
	ac = Fn1327(m, bz+723328, qo, qp, qq, qr)
	a = m.M
	if ac == 0 {
		D = 298
		E = i
		F = d
		G = dm
		H = h
		goto e
	}
	qs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	qt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	qu = m.G9
	qv = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[93])))
	if qt != qu {
		goto cT
	}
	qw = m.Env.PyDict_SetItem(m, d, iI, ac)
	a = m.M
	iJ = qw
cU:
	iK = 0
	if iK <= iJ {
		goto cV
	}
	iL = 0
	j = iL
	k = 298
	l = ac
	n = i
	o = iL
	p = d
	q = iK
	r = h
	goto b
cT:
	qx = m.Env.PyObject_SetItem(m, d, iI, ac)
	a = m.M
	iJ = qx
	goto cU
cV:
	iM = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < iM {
		goto aP
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = iN
	if iN != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aP:
	bA = m.G1
	qy = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[94])))
	qz = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[31])))
	qA = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[1])))
	qB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[95])))
	ad = Fn1327(m, bA+723344, qy, qz, qA, qB)
	a = m.M
	if ad == 0 {
		D = 310
		E = i
		F = d
		G = 0
		H = h
		goto e
	}
	qC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	qD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	qE = m.G9
	qF = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(qF)+uint32(_consts[77])))
	if qD != qE {
		goto cW
	}
	qG = m.Env.PyDict_SetItem(m, d, iO, ad)
	a = m.M
	iP = qG
cX:
	iQ = 0
	if iQ <= iP {
		goto cY
	}
	iR = 0
	j = iR
	k = 310
	l = ad
	n = i
	o = iR
	p = d
	q = iQ
	r = h
	goto b
cW:
	qH = m.Env.PyObject_SetItem(m, d, iO, ad)
	a = m.M
	iP = qH
	goto cX
cY:
	iS = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < iS {
		goto aQ
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = iT
	if iT != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aQ:
	bB = m.G1
	qI = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[96])))
	qJ = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[31])))
	qK = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[1])))
	qL = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[97])))
	ae = Fn1327(m, bB+723360, qI, qJ, qK, qL)
	a = m.M
	if ae == 0 {
		D = 322
		E = i
		F = d
		G = 0
		H = h
		goto e
	}
	qM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	qN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	qO = m.G9
	qP = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[80])))
	if qN != qO {
		goto cZ
	}
	qQ = m.Env.PyDict_SetItem(m, d, iU, ae)
	a = m.M
	iV = qQ
c0:
	iW = 0
	if iW <= iV {
		goto c1
	}
	iX = 0
	j = iX
	k = 322
	l = ae
	n = i
	o = iX
	p = d
	q = iW
	r = h
	goto b
cZ:
	qR = m.Env.PyObject_SetItem(m, d, iU, ae)
	a = m.M
	iV = qR
	goto c0
c1:
	iY = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < iY {
		goto aR
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = iZ
	if iZ != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aR:
	bC = m.G1
	qS = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[98])))
	qT = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[31])))
	qU = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[1])))
	qV = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[99])))
	af = Fn1327(m, bC+723376, qS, qT, qU, qV)
	a = m.M
	if af == 0 {
		D = 329
		E = i
		F = d
		G = 0
		H = h
		goto e
	}
	qW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	qX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	qY = m.G9
	qZ = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[83])))
	if qX != qY {
		goto c2
	}
	q0 = m.Env.PyDict_SetItem(m, d, i0, af)
	a = m.M
	i1 = q0
c3:
	i2 = 0
	if i2 <= i1 {
		goto c4
	}
	i3 = 0
	j = i3
	k = 329
	l = af
	n = i
	o = i3
	p = d
	q = i2
	r = h
	goto b
c2:
	q1 = m.Env.PyObject_SetItem(m, d, i0, af)
	a = m.M
	i1 = q1
	goto c3
c4:
	i4 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < i4 {
		goto aS
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = i5
	if i5 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aS:
	bD = m.G1
	q2 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[100])))
	q3 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[31])))
	q4 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[1])))
	q5 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[101])))
	ag = Fn1327(m, bD+723392, q2, q3, q4, q5)
	a = m.M
	if ag == 0 {
		D = 336
		E = i
		F = d
		G = 0
		H = h
		goto e
	}
	q6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	q7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	q8 = m.G9
	q9 = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(q9)+uint32(_consts[86])))
	if q7 != q8 {
		goto c5
	}
	ra = m.Env.PyDict_SetItem(m, d, i6, ag)
	a = m.M
	i7 = ra
c6:
	i8 = 0
	if i8 <= i7 {
		goto c7
	}
	i9 = 0
	j = i9
	k = 336
	l = ag
	n = i
	o = i9
	p = d
	q = i8
	r = h
	goto b
c5:
	rb = m.Env.PyObject_SetItem(m, d, i6, ag)
	a = m.M
	i7 = rb
	goto c6
c7:
	ja = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ja {
		goto aT
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = jb
	if jb != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aT:
	bE = m.G1
	rc = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[102])))
	rd = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[31])))
	re = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[1])))
	rf = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[103])))
	ah = Fn1327(m, bE+723408, rc, rd, re, rf)
	a = m.M
	if ah == 0 {
		D = 346
		E = i
		F = d
		G = 0
		H = h
		goto e
	}
	rg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ah)
	a = m.M
	rh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ri = m.G9
	rj = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(rj)+uint32(_consts[89])))
	if rh != ri {
		goto c8
	}
	rk = m.Env.PyDict_SetItem(m, d, jc, ah)
	a = m.M
	jd = rk
c9:
	je = 0
	if je <= jd {
		goto da
	}
	jf = 0
	j = jf
	k = 346
	l = ah
	n = i
	o = jf
	p = d
	q = je
	r = h
	goto b
c8:
	rl = m.Env.PyObject_SetItem(m, d, jc, ah)
	a = m.M
	jd = rl
	goto c9
da:
	jg = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < jg {
		goto aU
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = jh
	if jh != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aU:
	bF = m.G1
	rm = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[104])))
	rn = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[31])))
	ro = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[1])))
	rp = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[105])))
	ai = Fn1327(m, bF+723424, rm, rn, ro, rp)
	a = m.M
	if ai == 0 {
		D = 358
		E = i
		F = d
		G = 0
		H = h
		goto e
	}
	rq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ai)
	a = m.M
	rr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	rs = m.G9
	rt = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(rt)+uint32(_consts[106])))
	if rr != rs {
		goto db
	}
	ru = m.Env.PyDict_SetItem(m, d, ji, ai)
	a = m.M
	jj = ru
dc:
	jk = 0
	if jk <= jj {
		goto dd
	}
	jl = 0
	j = jl
	k = 358
	l = ai
	n = i
	o = jl
	p = d
	q = jk
	r = h
	goto b
db:
	rv = m.Env.PyObject_SetItem(m, d, ji, ai)
	a = m.M
	jj = rv
	goto dc
dd:
	jm = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < jm {
		goto aV
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = jn
	if jn != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aV:
	dn = 0
	rw = m.G1
	rx = *(*int32)(unsafe.Add(a, uint32(rw)+uint32(_consts[24])))
	I = Fn1329(m, i, rx, h, d, dn, dn)
	a = m.M
	if I == 0 {
		D = 289
		E = i
		F = d
		G = dn
		H = h
		goto e
	}
	ry = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, I)
	a = m.M
	jo = 288
	rz = m.G1
	rA = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[52])))
	bG = Fn1325(m, rA)
	a = m.M
	if bG != 0 {
		goto cN
	}
	jp = jo
	jq = I
	jr = i
	js = d
	goto cM
cO:
	jw = 0
	jx = m.G1
	rB = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[1])))
	rC = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[24])))
	rD = m.Env.PyDict_SetItem(m, rB, rC, a2)
	a = m.M
	if !(jw <= rD) {
		j = jw
		k = 289
		l = I
		n = i
		o = 0
		p = d
		q = a2
		r = h
		goto b
	}
	jy = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < jy {
		goto aW
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = jz
	if jz != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
aW:
	jA = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < jA {
		goto aX
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = jB
	if jB != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aX:
	jC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jC {
		goto aY
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = jD
	if jD != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aY:
	jE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < jE {
		goto aZ
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = jF
	if jF != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aZ:
	jG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < jG {
		goto a0
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = jH
	if jH != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
a0:
	jI = 1
	jJ = 392
	rE = m.G1
	rF = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[24])))
	bH = Fn1325(m, rF)
	a = m.M
	if bH == 0 {
		e = jI
		f = jJ
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 0
	a3 = Fn1326(m, bH, c+52, -2147483648, 0)
	a = m.M
	jK = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < jK {
		goto a1
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = jL
	if jL != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
a1:
	if a3 == 0 {
		e = jI
		f = jJ
		goto a
	}
	jM = 0
	jN = m.G1
	rG = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[1])))
	rH = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[25])))
	rI = m.Env.PyDict_SetItem(m, rG, rH, a3)
	a = m.M
	if !(jM <= rI) {
		jU = 392
		jV = jM
		jW = a3
		goto I
	}
	jO = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < jO {
		goto a2
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = jP
	if jP != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
a2:
	a4 = m.Env.PyDict_New(m)
	a = m.M
	if a4 == 0 {
		goto d
	}
	jQ = 0
	jR = m.G1
	rJ = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[1])))
	rK = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[107])))
	rL = m.Env.PyDict_SetItem(m, rJ, rK, a4)
	a = m.M
	if !(jQ <= rL) {
		jU = 1
		jV = jQ
		jW = a4
		goto I
	}
	jS = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < jS {
		goto g
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = jT
	if jT != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	goto g
a7:
	rT = m.Env.PyErr_Occurred(m)
	a = m.M
	if rT != 0 {
		goto g
	}
	rU = m.G1
	rV = m.G3
	rW = *(*int32)(unsafe.Add(a, uint32(rV)))
	m.Env.PyErr_SetString(m, rW, rU+66117)
	a = m.M
	goto g
a9:
	kv = 0
	goto ba
}
func Fn2639(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn6949(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var en, nz, b, nA, du, nB, nC, fG, eo, nD, nE, R, fH, fI, fJ, aZ int32
	var fK, nF, nG, fL, fM, fN, fO, fP, fQ, dv, aD, nH, fR, fS, a0, nI int32
	var ep, dw, dx, dy, fT, dz, l, b0, fU, aE, fV, f, s, C, k, j int32
	var h, e, i, p, g, d, nJ, nK, fW, nL, eq, fX, er, fY, fZ, es int32
	var et, f0, f1, nM, nN, nO, eu, f2, f3, nP, b1, nQ, nR, nS, nT, f4 int32
	var f5, f6, nU, nV, nW, ak, f7, al, f8, am, f9, ga, gb, gc, gd, ge int32
	var gf, gg, nX, ev, nY, b2, gh, gi, nZ, n0, n1, gj, n2, b3, n3, n4 int32
	var n5, n6, n7, gk, n8, gl, gm, n9, oa, ob, oc, ar, gn, as, gp, at int32
	var gq, od, oe, of, aF, og, gr, oh, gs, oi, oj, dA, ok, ew, gt, gu int32
	var ol, b4, gv, gw, gx, om, on, gy, aG, oo, gz, op, gA, oq, or, b5 int32
	var os, ex, gB, gC, gD, ey, gE, ot, bu, gF, gG, ez, gH, gI, gJ, gK int32
	var ou, dB, gL, eA, gM, dC, gN, gO, eB, gP, gQ, gR, ov, au, ow, gS int32
	var ox, gT, oy, oz, dD, gU, gV, a1, gW, gX, gY, gZ, g0, g1, g2, g3 int32
	var g4, g5, a2, a3, a4, c, av, g6, g7, g8, oA, eC, oB, b6, g9, ha int32
	var oC, oD, oE, hb, a5, hc, hd, he, hf, hg, hh, oF, hi, oG, hj, oH int32
	var oI, n, bv, hk, hl, hm, hn, oJ, eD, oK, b7, ho, hp, oL, oM, oN int32
	var hq, a6, hr, hs, ht, hu, oO, eE, oP, b8, hv, hw, oQ, oR, oS, hx int32
	var aw, oT, oU, eF, eG, hy, hz, hA, hB, b9, hC, bw, hD, hE, A, hF int32
	var hG, hH, hI, dE, hJ, hK, hL, hM, oV, eH, oW, ca, hN, hO, oX, oY int32
	var oZ, hP, a7, hQ, o0, eI, o1, cb, hR, hS, o2, o3, o4, hT, bx, o5 int32
	var o6, ax, hU, hV, hW, hX, hY, hZ, h0, h1, h2, o7, eJ, o8, cc, h3 int32
	var h4, o9, pa, pb, h5, a8, pc, h6, h7, h8, pd, pe, B, h9, ia, ib int32
	var ic, pf, pg, id, ie, dF, ig, ph, ih, eK, ii, ij, cd, pi, pj, pk int32
	var pl, eL, ik, il, pm, pn, po, dG, im, eM, in, eN, io, ip, ce, cf int32
	var iq, ir, S, is, it, pp, eO, aH, cg, iu, pq, pr, iv, iw, ix, iy int32
	var iz, aI, aJ, iA, iB, iC, iD, iE, ps, eP, pt, ch, iF, iG, pu, pv int32
	var pw, iH, ao, iI, px, eQ, py, ci, iJ, iK, pz, pA, pB, iL, by, pC int32
	var pD, eR, eS, iM, iN, iO, iP, iQ, bz, cj, iR, iS, dH, iT, iU, iV int32
	var iW, iX, iY, iZ, i0, i1, i2, i3, i4, pE, pF, x, i5, i6, i7, pG int32
	var pH, i8, i9, dI, ja, pI, jb, eT, jc, jd, ck, pJ, pK, pL, pM, je int32
	var jf, jg, pN, pO, pP, dJ, jh, eU, ji, eV, jj, jk, cl, cm, jl, jm int32
	var T, jn, jo, pQ, eW, aK, cn, pR, pS, jp, jq, jr, js, jt, aL, aM int32
	var ju, jv, jw, jx, pT, jy, pU, jz, pV, pW, y, jA, pX, pY, pZ, p0 int32
	var jB, jC, jD, jE, jF, p1, jG, p2, jH, jI, jJ, p3, p4, z, jK, jL int32
	var p5, jM, p6, p7, jN, jO, dK, jP, p8, jQ, eX, jR, jS, co, p9, qa int32
	var qb, qc, jT, qd, jU, jV, qe, qf, qg, jW, qh, dL, jX, eY, jY, eZ int32
	var jZ, j0, cp, cq, j1, j2, qi, U, j3, j4, qj, e0, aN, cr, qk, ql int32
	var qm, j5, j6, j7, j8, j9, a9, ba, ka, kb, kc, kd, ke, qn, kf, qo int32
	var kg, kh, ki, kj, kk, kl, km, kn, qp, qq, ko, kp, qr, qs, qt, qu int32
	var kq, bb, kr, ks, aO, kt, ku, e1, e2, e3, e4, e5, e6, e7, kv, kw int32
	var kx, e8, ky, qv, kz, kA, qw, qx, qy, cs, ct, u, v, w, t, q int32
	var o, r, kB, qz, e9, qA, cu, kC, kD, qB, qC, qD, kE, ay, qE, kF int32
	var qF, kG, qG, qH, bc, kH, kI, fa, kJ, kK, kL, qI, kM, qJ, dM, kN int32
	var kO, kP, qK, fb, qL, cv, kQ, kR, qM, qN, qO, kS, az, qP, kT, qQ int32
	var kU, qR, qS, bd, kV, kW, kX, kY, kZ, k0, k1, qT, k2, qU, dN, k3 int32
	var k4, k5, bA, qV, qW, ap, k6, k7, k8, k9, la, qX, qY, qZ, q0, lb int32
	var lc, ld, le, lf, be, lg, lh, li, lj, lk, bB, q1, q2, aq, ll, lm int32
	var ln, lo, lp, q3, q4, q5, q6, lq, lr, fc, fd, fe, ls, lt, lu, bf int32
	var lv, lw, lx, ly, lz, lA, lB, lC, bC, dO, dP, dQ, dR, dS, dT, dU int32
	var dV, dW, dX, D, E, F, G, H, I, J, K, L, N, O, P, Q int32
	var ff, lD, lE, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI int32
	var lF, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR int32
	var lG, lH, lI, lJ, lK, lL, lM, lN, q7, lO, lP, q8, q9, ra, fg, fh int32
	var lQ, dY, lR, bS, bT, bU, bV, bW, dZ, lS, lT, lU, lV, lW, lX, lY int32
	var lZ, l2, aA, fi, rb, l3, l4, fj, l5, cJ, l6, fk, l7, fl, aB, aC int32
	var l8, rc, fm, rd, cK, l9, ma, re, rf, rg, mb, an, mc, rh, fn, ri int32
	var cL, md, me, rj, rk, rl, mf, bX, rm, rn, cM, cN, mg, mh, fo, fp int32
	var mi, mj, bg, d0, aP, d1, mk, d2, ml, mm, mn, mo, mp, mq, mr, ms int32
	var mt, d3, mu, mv, mw, mx, my, mz, bY, d4, d5, ro, rp, d6, mA, mB int32
	var mC, mD, mE, mF, d7, fq, fr, mG, d8, mH, mI, mJ, mK, mL, mM, d9 int32
	var mN, mO, mP, ea, mQ, mR, mS, eb, mT, mU, mV, mW, mX, mY, mZ, m0 int32
	var m1, m2, m3, m4, m5, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC int32
	var fD, fE, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai int32
	var aj, m6, m7, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0 int32
	var c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, m8 int32
	var m9, ec, ed, ee, ef, eg, eh, ei, ej, bh, bi, ek, el, em, na, nb int32
	var nc, nd, bj, bk, bl, bm, bn, bZ, bo, bp, bq, br, bs, bt, ne, fF int32
	var dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, nf, ng, aQ, aR int32
	var ds, dt, aS, aT, aU, aV, aW, aX, aY, nh, ni, nj, nk, nl, nm, nn int32
	var no, np, nq, nr, ns, nt, nu, nv, nw, nx, ny int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = nT, nW, n6, ob, pl, po, pM, pP, qc, qg, qt, qy, ra, rp
	en = 0
	nz = m.G0
	b = nz - 240
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = en
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = en
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = en
	nA = m.G5
	du = *(*int32)(unsafe.Add(a, uint32(nA)))
	if 1073741823 < du {
		goto aC
	}
	nB = m.G5
	*(*int32)(unsafe.Add(a, uint32(nB))) = du + 1
	if du == 1073741823 {
		goto aC
	}
	nC = m.G5
	*(*int32)(unsafe.Add(a, uint32(nC))) = du + 2
aC:
	fG = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fG {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fG + 1
ch:
	eo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = eo
	nD = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = l0
	R = m.Env.PyObject_VectorcallMethod(m, nE, b+208, int32(-2147483647), eo)
	a = m.M
	fH = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fH {
		goto aD
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = fI
	if fI != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aD:
	fJ = m.G5
	if R != 0 {
		goto ci
	}
	aZ = 0
	bj = aZ
	bk = aZ
	bl = b
	bm = eo
	bn = fJ
	bZ = 3328
	bo = fJ
	bp = aZ
	bq = aZ
	br = aZ
	bs = aZ
	bt = aZ
g:
	ne = m.G1
	Fn6255(m, ne+143, bZ, ne+2714)
	a = m.M
	fF = 0
	if bn == fF {
		aQ = bj
		aR = bk
		ds = bl
		dt = fF
		aS = bm
		aT = bo
		aU = bp
		aV = bq
		aW = br
		aX = bs
		aY = bt
		goto j
	}
	dg = bj
	dh = bk
	di = bl
	dj = fF
	dk = bm
	dl = bn
	dm = bo
	dn = bp
	do = bq
	dp = br
	dq = bs
	dr = bt
aE:
	nf = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < nf {
		aQ = dg
		aR = dh
		ds = di
		dt = dj
		aS = dk
		aT = dm
		aU = dn
		aV = do
		aW = dp
		aX = dq
		aY = dr
		goto j
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = ng
	if ng != 0 {
		aQ = dg
		aR = dh
		ds = di
		dt = dj
		aS = dk
		aT = dm
		aU = dn
		aV = do
		aW = dp
		aX = dq
		aY = dr
		goto j
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
	aQ = dg
	aR = dh
	ds = di
	dt = dj
	aS = dk
	aT = dm
	aU = dn
	aV = do
	aW = dp
	aX = dq
	aY = dr
j:
	if aT == 0 {
		goto s
	}
	nh = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < nh {
		goto s
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ni
	if ni != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
s:
	if aS == 0 {
		goto t
	}
	nj = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < nj {
		goto t
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = nk
	if nk != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
t:
	if aU == 0 {
		goto u
	}
	nl = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < nl {
		goto u
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = nm
	if nm != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
u:
	if aQ == 0 {
		goto v
	}
	nn = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < nn {
		goto v
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = no
	if no != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
v:
	if aV == 0 {
		goto w
	}
	np = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < np {
		goto w
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = nq
	if nq != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
w:
	if aW == 0 {
		goto x
	}
	nr = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < nr {
		goto x
	}
	ns = nr + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ns
	if ns != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
x:
	if aX == 0 {
		goto y
	}
	nt = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < nt {
		goto y
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = nu
	if nu != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
y:
	if aY == 0 {
		goto z
	}
	nv = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < nv {
		goto z
	}
	nw = nv + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = nw
	if nw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
z:
	if aR == 0 {
		goto A
	}
	nx = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < nx {
		goto A
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ny
	if ny != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
A:
	m.G0 = ds + 240
	return dt
ci:
	fK = *(*int32)(unsafe.Add(a, uint32(R)+4))
	nF = m.G11
	if fK == nF {
		goto cj
	}
	nG = m.G13
	if fK != nG {
		goto ck
	}
cj:
	fL = *(*int32)(unsafe.Add(a, uint32(R)))
	if fL <= 1073741823 {
		goto cl
	}
	dz = 0
	l = R
	b0 = 0
B:
	fU = b + 208 | 4
	aE = 0
	fV = m.G5
	f = fV
	s = aE
	C = dz
	k = aE
	j = aE
	h = aE
	e = aE
	i = aE
	p = aE
	g = aE
	d = fV
c:
	if b0 != 0 {
		goto cm
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	nK = m.G11
	fW = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if nJ != nK {
		goto cn
	}
	if fW <= C {
		goto k
	}
	nL = *(*int32)(unsafe.Add(a, uint32(l)+12))
	eq = *(*int32)(unsafe.Add(a, uint32(nL+C<<2)))
	fX = *(*int32)(unsafe.Add(a, uint32(eq)))
	if fX < 1073741824 {
		fZ = fX
		es = eq
		goto aF
	}
	et = eq
aG:
	c = et
	av = C + 1
co:
	if s == 0 {
		goto C
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < g6 {
		goto C
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = g7
	if g7 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
C:
	g8 = m.G1
	oA = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[109])))
	eC = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[110])))
	oB = *(*int32)(unsafe.Add(a, uint32(eC)+12))
	b6 = m.Env.X_PyDict_GetItem_KnownHash(m, oA, eC, oB)
	a = m.M
	if b6 == 0 {
		goto cp
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < g9 {
		a5 = b6
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = g9 + 1
	a5 = b6
aH:
	hc = m.Env.PyObject_IsInstance(m, c, a5)
	a = m.M
	if hc != -1 {
		goto cq
	}
	D = a5
	E = c
	F = f
	G = 3330
	H = d
	I = k
	J = j
	K = h
	L = e
	N = l
	O = i
	P = p
	Q = g
a:
	ff = 0
	lD = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < lD {
		cw = E
		cx = F
		cy = G
		cz = H
		cA = I
		cB = J
		cC = K
		cD = L
		cE = N
		cF = O
		cG = P
		cH = Q
		cI = ff
		goto l
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = lE
	if lE != 0 {
		cw = E
		cx = F
		cy = G
		cz = H
		cA = I
		cB = J
		cC = K
		cD = L
		cE = N
		cF = O
		cG = P
		cH = Q
		cI = ff
		goto l
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	cw = E
	cx = F
	cy = G
	cz = H
	cA = I
	cB = J
	cC = K
	cD = L
	cE = N
	cF = O
	cG = P
	cH = Q
	cI = ff
l:
	lF = 0
	bD = cw
	bE = cx
	bF = cy
	bG = cz
	bH = cD
	bI = cE
	bJ = cF
	bK = cG
	bL = cH
	bM = lF
	bN = lF
	bO = cI
	bP = cC
	bQ = cB
	bR = cA
m:
	if bI == 0 {
		cO = bD
		cP = bE
		cQ = bF
		cR = bG
		cS = bH
		cT = bJ
		cU = bK
		cV = bL
		cW = bM
		cX = bN
		cY = bO
		cZ = bP
		c0 = bQ
		c1 = bR
		goto D
	}
	V = bD
	W = bE
	X = bF
	Y = bG
	Z = bH
	aa = bI
	ab = bJ
	ac = bK
	ad = bL
	ae = bM
	af = bN
	ag = bO
	ah = bP
	ai = bQ
	aj = bR
b:
	m6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < m6 {
		cO = V
		cP = W
		cQ = X
		cR = Y
		cS = Z
		cT = ab
		cU = ac
		cV = ad
		cW = ae
		cX = af
		cY = ag
		cZ = ah
		c0 = ai
		c1 = aj
		goto D
	}
	m7 = m6 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = m7
	if m7 != 0 {
		cO = V
		cP = W
		cQ = X
		cR = Y
		cS = Z
		cT = ab
		cU = ac
		cV = ad
		cW = ae
		cX = af
		cY = ag
		cZ = ah
		c0 = ai
		c1 = aj
		goto D
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	cO = V
	cP = W
	cQ = X
	cR = Y
	cS = Z
	cT = ab
	cU = ac
	cV = ad
	cW = ae
	cX = af
	cY = ag
	cZ = ah
	c0 = ai
	c1 = aj
D:
	if cY == 0 {
		ec = cO
		ed = cP
		ee = cQ
		ef = cR
		eg = cS
		eh = cT
		ei = cU
		ej = cV
		bh = cW
		bi = cX
		ek = cZ
		el = c0
		em = c1
		goto E
	}
	c2 = cO
	c3 = cP
	c4 = cQ
	c5 = cR
	c6 = cS
	c7 = cT
	c8 = cU
	c9 = cV
	da = cW
	db = cX
	dc = cY
	dd = cZ
	de = c0
	df = c1
aI:
	m8 = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < m8 {
		ec = c2
		ed = c3
		ee = c4
		ef = c5
		eg = c6
		eh = c7
		ei = c8
		ej = c9
		bh = da
		bi = db
		ek = dd
		el = de
		em = df
		goto E
	}
	m9 = m8 + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = m9
	if m9 != 0 {
		ec = c2
		ed = c3
		ee = c4
		ef = c5
		eg = c6
		eh = c7
		ei = c8
		ej = c9
		bh = da
		bi = db
		ek = dd
		el = de
		em = df
		goto E
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
	ec = c2
	ed = c3
	ee = c4
	ef = c5
	eg = c6
	eh = c7
	ei = c8
	ej = c9
	bh = da
	bi = db
	ek = dd
	el = de
	em = df
E:
	if bh == 0 {
		goto F
	}
	na = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < na {
		goto F
	}
	nb = na + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = nb
	if nb != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
F:
	if bi == 0 {
		goto G
	}
	nc = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < nc {
		goto G
	}
	nd = nc + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = nd
	if nd != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
G:
	bj = ei
	bk = ej
	bl = b
	bm = ec
	bn = ed
	bZ = ee
	bo = ef
	bp = eh
	bq = em
	br = el
	bs = ek
	bt = eg
	goto g
aJ:
	fE = 0
	V = c
	W = f
	X = 3330
	Y = d
	Z = e
	aa = l
	ab = i
	ac = p
	ad = g
	ae = fE
	af = fE
	ag = fE
	ah = h
	ai = j
	aj = k
	goto b
H:
	V = c
	W = f
	X = fy
	Y = d
	Z = fz
	aa = l
	ab = i
	ac = c
	ad = fA
	ae = fB
	af = fC
	ag = fD
	ah = h
	ai = j
	aj = n
	goto b
I:
	fy = fv
	fz = e
	fA = g
	fB = fw
	fC = fx
	fD = 0
	goto H
J:
	fv = ft
	fw = 0
	fx = fu
	goto I
aK:
	ft = 3333
	fu = bv
	goto J
K:
	ft = 3334
	fu = fs
	goto J
aL:
	V = c
	W = f
	X = m3
	Y = d
	Z = e
	aa = l
	ab = i
	ac = c
	ad = g
	ae = m4
	af = dE
	ag = m5
	ah = h
	ai = A
	aj = n
	goto b
aM:
	m3 = m1
	m4 = m2
	m5 = 0
	goto aL
aN:
	m1 = 3336
	m2 = A
	goto aM
aO:
	m3 = 3336
	m4 = A
	m5 = a7
	goto aL
aP:
	V = c
	W = f
	X = mY
	Y = d
	Z = e
	aa = l
	ab = i
	ac = c
	ad = g
	ae = mZ
	af = m0
	ag = 0
	ah = ax
	ai = A
	aj = n
	goto b
aQ:
	mY = mW
	mZ = 0
	m0 = mX
	goto aP
aR:
	mW = 3338
	mX = dE
	goto aQ
L:
	bW = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = dZ
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dZ
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = dZ
	if bS == dZ {
		goto M
	}
	lS = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < lS {
		goto M
	}
	lT = lS + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = lT
	if lT != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
M:
	if bT == 0 {
		goto N
	}
	lU = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < lU {
		goto N
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = lV
	if lV != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
N:
	if bV == 0 {
		goto O
	}
	lW = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < lW {
		goto O
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = lX
	if lX != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
O:
	if bU == 0 {
		goto P
	}
	lY = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < lY {
		goto P
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = lZ
	if lZ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
P:
	l2 = *(*int32)(unsafe.Add(a, uint32(bW)+92))
	aA = *(*int32)(unsafe.Add(a, uint32(l2)))
	fi = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = fi
	if aA == fi {
		goto cr
	}
	rb = m.G5
	if aA != rb {
		goto cs
	}
cr:
	if aA == 0 {
		goto Q
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < l3 {
		goto Q
	}
	l4 = l3 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = l4
	if l4 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
Q:
	l7 = 0
	fl = fi
	aB = l7
	aC = l7
ct:
	Fn6697(m, bW, b+236, b+232, b+228)
	a = m.M
	l8 = m.G1
	rc = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[109])))
	fm = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[111])))
	rd = *(*int32)(unsafe.Add(a, uint32(fm)+12))
	cK = m.Env.X_PyDict_GetItem_KnownHash(m, rc, fm, rd)
	a = m.M
	if cK == 0 {
		goto cu
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < l9 {
		an = cK
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = l9 + 1
	an = cK
aS:
	mc = m.G1
	rh = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[109])))
	fn = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[112])))
	ri = *(*int32)(unsafe.Add(a, uint32(fn)+12))
	cL = m.Env.X_PyDict_GetItem_KnownHash(m, rh, fn, ri)
	a = m.M
	if cL == 0 {
		goto cv
	}
	md = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < md {
		bX = cL
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = md + 1
	bX = cL
aT:
	rm = *(*int32)(unsafe.Add(a, uint32(an)+4))
	rn = m.G32
	if rm == rn {
		goto cw
	}
	bg = an
	d0 = -2147483645
	aP = 0
	d1 = fU
R:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aP
	mk = 0
	d2 = Fn6235(m, bg, d1, d0, mk)
	a = m.M
	if aP == mk {
		goto S
	}
	ml = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ml {
		goto S
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = mm
	if mm != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
S:
	mn = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < mn {
		goto aU
	}
	mo = mn + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = mo
	if mo != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
aU:
	mp = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < mp {
		goto aV
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = mq
	if mq != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
aV:
	if d2 == 0 {
		goto T
	}
	mr = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < mr {
		goto aW
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = ms
	if ms != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
aW:
	mt = *(*int32)(unsafe.Add(a, uint32(bW)+92))
	d3 = *(*int32)(unsafe.Add(a, uint32(mt)))
	*(*int32)(unsafe.Add(a, uint32(mt))) = fl
	if d3 == 0 {
		goto U
	}
	mu = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < mu {
		goto U
	}
	mv = mu + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = mv
	if mv != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
U:
	if aC == 0 {
		goto V
	}
	mw = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < mw {
		goto V
	}
	mx = mw + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = mx
	if mx != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
V:
	if aB == 0 {
		goto W
	}
	my = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < my {
		goto W
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = mz
	if mz != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
W:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+228))
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if d5 == 0 {
		goto aX
	}
	ro = *(*int32)(unsafe.Add(a, uint32(d5)+20))
	if ro == bY {
		goto aX
	}
	rp = m.Env.PyException_SetTraceback(m, d5, bY)
	a = m.M
aX:
	d6 = *(*int32)(unsafe.Add(a, uint32(bW)+88))
	*(*int32)(unsafe.Add(a, uint32(bW)+88)) = d5
	if d6 == 0 {
		goto X
	}
	mA = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < mA {
		goto X
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = mB
	if mB != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
X:
	if d4 == 0 {
		goto Y
	}
	mC = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < mC {
		goto Y
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = mD
	if mD != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
Y:
	if bY == 0 {
		goto Z
	}
	mE = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < mE {
		goto Z
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = mF
	if mF != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
Z:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = d7
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = d7
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = d7
	mW = 3340
	mX = d7
	goto aQ
n:
	lR = 0
	bS = B
	bT = lR
	bU = dY
	bV = lR
	goto L
aa:
	lQ = 0
	bS = lQ
	bT = lQ
	bU = fg
	bV = fh
	goto L
aY:
	lL = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < lL {
		goto aZ
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = lM
	if lM != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aZ:
	lN = 0
	q7 = Fn6738(m)
	a = m.M
	if q7 != 0 {
		fg = aH
		fh = lN
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = lK
	lO = m.G1
	if aH != 0 {
		goto cx
	}
	lP = 29282
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = lO + lP
	q8 = m.G34
	q9 = *(*int32)(unsafe.Add(a, uint32(q8)))
	ra = m.Env.PyErr_Format(m, q9, lO+55781, b+128)
	a = m.M
	fg = aH
	fh = lN
	goto aa
a0:
	V = c
	W = f
	X = lH
	Y = d
	Z = aJ
	aa = l
	ab = i
	ac = c
	ad = aI
	ae = lI
	af = lJ
	ag = 0
	ah = ax
	ai = A
	aj = n
	goto b
ab:
	lG = 0
	lH = 3342
	lI = lG
	lJ = lG
	goto a0
a1:
	lH = 3344
	lI = 0
	lJ = ao
	goto a0
a2:
	if 1073741823 < ep {
		dz = dw
		l = dx
		b0 = dy
		goto B
	}
	fT = ep + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fT
	if fT != 0 {
		dz = dw
		l = dx
		b0 = dy
		goto B
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	dz = dw
	l = dx
	b0 = dy
	goto B
ck:
	fO = 3328
	fP = 0
	fQ = m.G5
	dv = m.Env.PyObject_GetIter(m, R)
	a = m.M
	if dv != 0 {
		goto cz
	}
	aD = 0
	D = R
	E = fP
	F = fQ
	G = fO
	H = fQ
	I = aD
	J = aD
	K = aD
	L = aD
	N = aD
	O = aD
	P = aD
	Q = aD
	goto a
cl:
	fM = fL + 1
	*(*int32)(unsafe.Add(a, uint32(R))) = fM
	fN = 0
	ep = fM
	dw = fN
	dx = R
	dy = fN
	goto a2
cz:
	nH = *(*int32)(unsafe.Add(a, uint32(dv)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(nH)+112))
	fS = m.G5
	if fR == 0 {
		a0 = 0
		D = R
		E = fP
		F = fS
		G = fO
		H = fS
		I = a0
		J = a0
		K = a0
		L = a0
		N = dv
		O = a0
		P = a0
		Q = a0
		goto a
	}
	nI = *(*int32)(unsafe.Add(a, uint32(R)))
	ep = nI
	dw = -1
	dx = dv
	dy = fR
	goto a2
o:
	bD = c
	bE = f
	bF = dO
	bG = d
	bH = dS
	bI = l
	bJ = dT
	bK = dU
	bL = dV
	bM = dW
	bN = 0
	bO = dX
	bP = dR
	bQ = dQ
	bR = dP
	goto m
e:
	cw = c
	cx = f
	cy = bC
	cz = d
	cA = u
	cB = v
	cC = w
	cD = t
	cE = l
	cF = r
	cG = q
	cH = o
	cI = 0
	goto l
cA:
	bC = 3355
	goto e
k:
	f2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < f2 {
		goto a3
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = f3
	if f3 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
a3:
	nP = m.G5
	if f == nP {
		goto cB
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if b1 == 3 {
		goto cC
	}
	if b1 < 4 {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 3
	nQ = m.G1
	nR = m.G34
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	nT = m.Env.PyErr_Format(m, nS, nQ+107006, b+176)
	a = m.M
	a2 = f
	a3 = 3366
	a4 = d
f:
	bj = p
	bk = g
	bl = b
	bm = s
	bn = a2
	bZ = a3
	bo = a4
	bp = i
	bq = k
	br = j
	bs = h
	bt = e
	goto g
cm:
	f0 = m.T0[b0].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if f0 != 0 {
		c = f0
		av = C
		goto co
	}
	f1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f1 == 0 {
		goto k
	}
	nM = m.G15
	nN = *(*int32)(unsafe.Add(a, uint32(nM)))
	nO = Fn6292(m, f1, nN)
	a = m.M
	if nO != 0 {
		goto cE
	}
	eu = 0
	V = s
	W = f
	X = 3328
	Y = d
	Z = e
	aa = l
	ab = i
	ac = p
	ad = g
	ae = eu
	af = eu
	ag = eu
	ah = h
	ai = j
	aj = k
	goto b
aF:
	*(*int32)(unsafe.Add(a, uint32(es))) = fZ + 1
	et = es
	goto aG
cn:
	if fW <= C {
		goto k
	}
	er = *(*int32)(unsafe.Add(a, uint32(l+16+C<<2)))
	fY = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < fY {
		et = er
		goto aG
	}
	fZ = fY
	es = er
	goto aF
cE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
cF:
	*(*int32)(unsafe.Add(a, uint32(a1)+16)) = dD
	g3 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < g3 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = g3 + 1
cG:
	*(*int32)(unsafe.Add(a, uint32(a1)+20)) = ak
	g4 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < g4 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = g4 + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(a1)+24)) = al
	g5 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < g5 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = g5 + 1
cI:
	*(*int32)(unsafe.Add(a, uint32(a1)+28)) = am
	if f != 0 {
		dg = am
		dh = ak
		di = b
		dj = a1
		dk = s
		dl = f
		dm = d
		dn = al
		do = k
		dp = j
		dq = h
		dr = e
		goto aE
	}
	aQ = am
	aR = ak
	ds = b
	dt = a1
	aS = s
	aT = d
	aU = al
	aV = k
	aW = j
	aX = h
	aY = e
	goto j
a4:
	g2 = 0
	c2 = s
	c3 = gY
	c4 = gZ
	c5 = d
	c6 = e
	c7 = g0
	c8 = gW
	c9 = gX
	da = g2
	db = g2
	dc = g1
	dd = h
	de = j
	df = k
	goto aI
ac:
	ow = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[113])))
	ox = *(*int32)(unsafe.Add(a, uint32(au)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(ox)+72))
	if gT == 0 {
		goto cJ
	}
	oy = m.T0[gT].(func(*base.Module, int32, int32) int32)(m, au, gS)
	a = m.M
	dD = oy
cK:
	if dD != 0 {
		goto cL
	}
	D = au
	E = s
	F = f
	G = 3367
	H = d
	I = k
	J = j
	K = h
	L = e
	N = 0
	O = al
	P = am
	Q = ak
	goto a
cB:
	n2 = m.G5
	if d == n2 {
		goto cM
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if b3 == 3 {
		goto cN
	}
	if b3 < 4 {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 3
	n3 = m.G1
	n4 = m.G34
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	n6 = m.Env.PyErr_Format(m, n5, n3+107006, b+144)
	a = m.M
	n7 = m.G5
	a2 = n7
	a3 = 3369
	a4 = d
	goto f
cC:
	ak = *(*int32)(unsafe.Add(a, uint32(f)+16))
	f7 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < f7 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = f7 + 1
cP:
	al = *(*int32)(unsafe.Add(a, uint32(f)+20))
	f8 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < f8 {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = f8 + 1
cQ:
	am = *(*int32)(unsafe.Add(a, uint32(f)+24))
	f9 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < f9 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = f9 + 1
cR:
	if g == 0 {
		goto ad
	}
	ga = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ga {
		goto ad
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gb
	if gb != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ad:
	if i == 0 {
		goto ae
	}
	gc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gc {
		goto ae
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gd
	if gd != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ae:
	if p == 0 {
		goto af
	}
	ge = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ge {
		goto af
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gf
	if gf != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
af:
	gg = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[109])))
	ev = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[114])))
	nY = *(*int32)(unsafe.Add(a, uint32(ev)+12))
	b2 = m.Env.X_PyDict_GetItem_KnownHash(m, nX, ev, nY)
	a = m.M
	if b2 == 0 {
		goto cS
	}
	gh = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < gh {
		au = b2
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = gh + 1
	au = b2
	goto ac
cD:
	f4 = 3366
	if b1 < 0 {
		a2 = f
		a3 = f4
		a4 = d
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b1
	f5 = m.G1
	if b1 == 1 {
		goto cT
	}
	f6 = 29282
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = f5 + f6
	nU = m.G34
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	nW = m.Env.PyErr_Format(m, nV, f5+55781, b+192)
	a = m.M
	a2 = f
	a3 = f4
	a4 = d
	goto f
cT:
	f6 = 107542
	goto cU
cS:
	gi = m.Env.PyErr_Occurred(m)
	a = m.M
	if gi == 0 {
		goto a5
	}
	nZ = m.G20
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)))
	n1 = m.Env.PyErr_GivenExceptionMatches(m, gi, n0)
	a = m.M
	if n1 != 0 {
		goto cV
	}
	bj = am
	bk = ak
	bl = b
	bm = s
	bn = f
	bZ = 3367
	bo = d
	bp = al
	bq = k
	br = j
	bs = h
	bt = e
	goto g
a5:
	gj = Fn6258(m, ev)
	a = m.M
	if gj != 0 {
		au = gj
		goto ac
	}
	bj = am
	bk = ak
	bl = b
	bm = s
	bn = f
	bZ = 3367
	bo = d
	bp = al
	bq = k
	br = j
	bs = h
	bt = e
	goto g
cV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a5
a6:
	*(*int32)(unsafe.Add(a, uint32(eB)+28)) = gP
	ov = m.G5
	dg = gN
	dh = gO
	di = b
	dj = eB
	dk = s
	dl = ov
	dm = gQ
	dn = gR
	do = k
	dp = j
	dq = h
	dr = e
	goto aE
cM:
	om = m.G1
	on = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[114])))
	gy = m.G5
	aG = Fn6228(m, on)
	a = m.M
	if aG != 0 {
		goto cW
	}
	a2 = gy
	a3 = 3371
	a4 = gy
	goto f
cN:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+16))
	gn = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gn {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = gn + 1
cX:
	as = *(*int32)(unsafe.Add(a, uint32(d)+20))
	gp = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gp {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = gp + 1
cY:
	at = *(*int32)(unsafe.Add(a, uint32(d)+24))
	gq = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gq {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = gq + 1
cZ:
	Fn6160(m, g)
	a = m.M
	Fn6160(m, i)
	a = m.M
	Fn6160(m, p)
	a = m.M
	od = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[114])))
	of = m.G5
	aF = Fn6228(m, oe)
	a = m.M
	if aF != 0 {
		goto c0
	}
	bj = at
	bk = ar
	bl = b
	bm = s
	bn = of
	bZ = 3370
	bo = d
	bp = as
	bq = k
	br = j
	bs = h
	bt = e
	goto g
cO:
	gk = 3369
	n8 = m.G5
	if b3 < 0 {
		a2 = n8
		a3 = gk
		a4 = d
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b3
	gl = m.G1
	if b3 == 1 {
		goto c1
	}
	gm = 29282
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gl + gm
	n9 = m.G34
	oa = *(*int32)(unsafe.Add(a, uint32(n9)))
	ob = m.Env.PyErr_Format(m, oa, gl+55781, b+160)
	a = m.M
	oc = m.G5
	a2 = oc
	a3 = gk
	a4 = d
	goto f
c1:
	gm = 107542
	goto c2
c0:
	og = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[115])))
	oh = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	gs = *(*int32)(unsafe.Add(a, uint32(oh)+72))
	if gs == 0 {
		goto c3
	}
	oi = m.T0[gs].(func(*base.Module, int32, int32) int32)(m, aF, gr)
	a = m.M
	dA = oi
c4:
	ok = m.G5
	if dA != 0 {
		goto c5
	}
	ew = 0
	V = s
	W = ok
	X = 3370
	Y = d
	Z = e
	aa = aF
	ab = as
	ac = at
	ad = ar
	ae = ew
	af = ew
	ag = ew
	ah = h
	ai = j
	aj = k
	goto b
c3:
	oj = m.Env.PyObject_GetAttr(m, aF, gr)
	a = m.M
	dA = oj
	goto c4
c5:
	gt = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < gt {
		goto a7
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = gu
	if gu != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
a7:
	ol = m.G5
	b4 = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if b4 == 0 {
		gW = at
		gX = ar
		gY = ol
		gZ = 3370
		g0 = as
		g1 = dA
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(b4)+16)) = dA
	gv = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gv {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = gv + 1
c6:
	*(*int32)(unsafe.Add(a, uint32(b4)+20)) = ar
	gw = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gw {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = gw + 1
c7:
	*(*int32)(unsafe.Add(a, uint32(b4)+24)) = as
	gx = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gx {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = gx + 1
c8:
	gN = at
	gO = ar
	eB = b4
	gP = at
	gQ = d
	gR = as
	goto a6
cW:
	oo = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[116])))
	op = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	gA = *(*int32)(unsafe.Add(a, uint32(op)+72))
	if gA == 0 {
		goto c9
	}
	oq = m.T0[gA].(func(*base.Module, int32, int32) int32)(m, aG, gz)
	a = m.M
	b5 = oq
da:
	os = m.G5
	if b5 != 0 {
		goto db
	}
	ex = 0
	gG = 3371
	ez = os
	gH = aG
	gI = ex
	gJ = ex
	gK = ex
dc:
	V = s
	W = ez
	X = gG
	Y = ez
	Z = e
	aa = gH
	ab = i
	ac = p
	ad = g
	ae = gI
	af = gJ
	ag = gK
	ah = h
	ai = j
	aj = k
	goto b
c9:
	or = m.Env.PyObject_GetAttr(m, aG, gz)
	a = m.M
	b5 = or
	goto da
dd:
	*(*int32)(unsafe.Add(a, uint32(bu)+20)) = ey
	*(*int32)(unsafe.Add(a, uint32(bu)+16)) = b5
	ou = m.G5
	dB = *(*int32)(unsafe.Add(a, uint32(ou)))
	if dB < 1073741824 {
		goto de
	}
	gL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bu)+24)) = gL
	dC = gL
a8:
	gN = p
	gO = g
	eB = bu
	gP = dC
	gQ = dC
	gR = i
	goto a6
db:
	gB = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < gB {
		goto a9
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = gC
	if gC != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
a9:
	gD = m.G5
	ey = m.Env.PyDict_New(m)
	a = m.M
	if ey == 0 {
		gE = 0
		c2 = s
		c3 = gD
		c4 = 3371
		c5 = gD
		c6 = e
		c7 = i
		c8 = p
		c9 = g
		da = gE
		db = gE
		dc = b5
		dd = h
		de = j
		df = k
		goto aI
	}
	ot = m.G5
	bu = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if bu != 0 {
		goto dd
	}
	gF = 0
	gG = 3371
	ez = ot
	gH = ey
	gI = gF
	gJ = gF
	gK = b5
	goto dc
de:
	eA = m.G5
	*(*int32)(unsafe.Add(a, uint32(bu)+24)) = eA
	*(*int32)(unsafe.Add(a, uint32(eA))) = dB + 1
	if dB == 1073741823 {
		dC = eA
		goto a8
	}
	gM = m.G5
	*(*int32)(unsafe.Add(a, uint32(gM))) = dB + 2
	dC = gM
	goto a8
cJ:
	oz = m.Env.PyObject_GetAttr(m, au, gS)
	a = m.M
	dD = oz
	goto cK
cL:
	gU = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gU {
		goto ba
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gV
	if gV != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ba:
	a1 = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if a1 != 0 {
		goto cF
	}
	gW = am
	gX = ak
	gY = f
	gZ = 3367
	g0 = al
	g1 = dD
	goto a4
cp:
	ha = m.Env.PyErr_Occurred(m)
	a = m.M
	if ha == 0 {
		goto df
	}
	oC = m.G20
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	oE = m.Env.PyErr_GivenExceptionMatches(m, ha, oD)
	a = m.M
	if oE == 0 {
		goto aJ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
df:
	hb = Fn6258(m, eC)
	a = m.M
	if hb == 0 {
		goto aJ
	}
	a5 = hb
	goto aH
cq:
	hd = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < hd {
		goto bb
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = he
	if he != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bb:
	if hc == 0 {
		goto dg
	}
	hf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hf {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hf + 1
dh:
	if p == 0 {
		goto ag
	}
	hg = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < hg {
		goto ag
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = hh
	if hh != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ag:
	oF = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[117])))
	oG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hj = *(*int32)(unsafe.Add(a, uint32(oG)+72))
	if hj == 0 {
		goto di
	}
	oH = m.T0[hj].(func(*base.Module, int32, int32) int32)(m, c, hi)
	a = m.M
	n = oH
dj:
	bv = 0
	if n != 0 {
		goto dk
	}
	hk = 0
	V = c
	W = f
	X = 3332
	Y = d
	Z = e
	aa = l
	ab = i
	ac = c
	ad = g
	ae = hk
	af = bv
	ag = hk
	ah = h
	ai = j
	aj = k
	goto b
d:
	kB = m.G1
	qz = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[109])))
	e9 = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[114])))
	qA = *(*int32)(unsafe.Add(a, uint32(e9)+12))
	cu = m.Env.X_PyDict_GetItem_KnownHash(m, qz, e9, qA)
	a = m.M
	if cu == 0 {
		goto dl
	}
	kC = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < kC {
		ay = cu
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = kC + 1
	ay = cu
bc:
	qE = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(qE)+uint32(_consts[113])))
	qF = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	kG = *(*int32)(unsafe.Add(a, uint32(qF)+72))
	if kG == 0 {
		goto dm
	}
	qG = m.T0[kG].(func(*base.Module, int32, int32) int32)(m, ay, kF)
	a = m.M
	bc = qG
dn:
	if bc != 0 {
		goto do
	}
	D = ay
	E = c
	F = f
	G = 3355
	H = d
	I = u
	J = v
	K = w
	L = t
	N = l
	O = r
	P = q
	Q = o
	goto a
bd:
	u = n
	v = A
	w = ax
	t = aJ
	q = c
	o = aI
	r = n
	goto d
h:
	D = cs
	E = c
	F = f
	G = ct
	H = d
	I = n
	J = j
	K = h
	L = e
	N = l
	O = i
	P = c
	Q = g
	goto a
be:
	kw = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < kw {
		goto bf
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = kx
	if kx != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bf:
	e8 = 0
	ky = 3349
	qv = Fn6738(m)
	a = m.M
	if qv == e8 {
		goto dp
	}
	fv = ky
	fw = aK
	fx = e8
	goto I
bg:
	u = n
	v = j
	w = h
	t = aM
	q = c
	o = aL
	r = aO
	goto d
ah:
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	u = e1
	v = e2
	w = e3
	t = e4
	q = e5
	o = e6
	r = e7
	goto d
bh:
	bb = *(*int32)(unsafe.Add(a, uint32(y)))
	if kq != 0 {
		goto dq
	}
	if 1073741823 < bb {
		goto bi
	}
	kr = bb + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = kr
	if kr != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bi:
	ks = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ks {
		aO = n
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ks + 1
	aO = n
i:
	if i == 0 {
		goto bg
	}
	kt = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < kt {
		goto bg
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ku
	if ku != 0 {
		u = n
		v = j
		w = h
		t = aM
		q = c
		o = aL
		r = aO
		goto d
	}
	e1 = n
	e2 = j
	e3 = h
	e4 = aM
	e5 = c
	e6 = aL
	e7 = aO
	goto ah
dg:
	p1 = m.G5
	jG = *(*int32)(unsafe.Add(a, uint32(p1)))
	if 1073741823 < jG {
		goto dr
	}
	p2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(p2))) = jG + 1
dr:
	if p == 0 {
		goto ai
	}
	jH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < jH {
		goto ai
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = jI
	if jI != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ai:
	jJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jJ {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = jJ + 1
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = l1
	p3 = m.G1
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = c
	z = m.Env.PyObject_VectorcallMethod(m, p4, b+208, int32(-2147483646), int32(0))
	a = m.M
	jK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jK {
		goto bj
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = jL
	if jL != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bj:
	p5 = m.G5
	if z != 0 {
		goto dt
	}
	cw = c
	cx = f
	cy = 3353
	cz = d
	cA = k
	cB = j
	cC = h
	cD = e
	cE = l
	cF = i
	cG = p5
	cH = g
	cI = 0
	goto l
di:
	oI = m.Env.PyObject_GetAttr(m, c, hi)
	a = m.M
	n = oI
	goto dj
dk:
	if k == 0 {
		goto aj
	}
	hl = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hl {
		goto aj
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hm
	if hm != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aj:
	hn = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[109])))
	eD = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[119])))
	oK = *(*int32)(unsafe.Add(a, uint32(eD)+12))
	b7 = m.Env.X_PyDict_GetItem_KnownHash(m, oJ, eD, oK)
	a = m.M
	if b7 == 0 {
		goto du
	}
	ho = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < ho {
		a6 = b7
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = ho + 1
	a6 = b7
bk:
	hr = m.Env.PyObject_IsInstance(m, n, a6)
	a = m.M
	if hr != -1 {
		goto dv
	}
	cs = a6
	ct = 3333
	goto h
du:
	hp = m.Env.PyErr_Occurred(m)
	a = m.M
	if hp == 0 {
		goto dw
	}
	oL = m.G20
	oM = *(*int32)(unsafe.Add(a, uint32(oL)))
	oN = m.Env.PyErr_GivenExceptionMatches(m, hp, oM)
	a = m.M
	if oN == 0 {
		goto aK
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dw:
	hq = Fn6258(m, eD)
	a = m.M
	if hq == 0 {
		goto aK
	}
	a6 = hq
	goto bk
dv:
	hs = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < hs {
		goto bl
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = ht
	if ht != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bl:
	if hr == 0 {
		goto dx
	}
	hu = m.G1
	oO = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[109])))
	eE = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[120])))
	oP = *(*int32)(unsafe.Add(a, uint32(eE)+12))
	b8 = m.Env.X_PyDict_GetItem_KnownHash(m, oO, eE, oP)
	a = m.M
	if b8 == 0 {
		goto dy
	}
	hv = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < hv {
		aw = b8
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = hv + 1
	aw = b8
bm:
	oT = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	oU = m.G32
	if oT == oU {
		goto dz
	}
	b9 = aw
	hC = b + 212
	bw = 0
	hD = -2147483647
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bw
	hE = 0
	A = Fn6235(m, b9, hC, hD, hE)
	a = m.M
	if bw == hE {
		goto ak
	}
	hF = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < hF {
		goto ak
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = hG
	if hG != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
ak:
	hH = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < hH {
		goto bn
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = hI
	if hI != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
bn:
	dE = 0
	if A == dE {
		fs = dE
		goto K
	}
	if j == 0 {
		goto al
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hJ {
		goto al
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = hK
	if hK != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
al:
	hL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < hL {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = hL + 1
dB:
	hM = m.G1
	oV = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[109])))
	eH = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[112])))
	oW = *(*int32)(unsafe.Add(a, uint32(eH)+12))
	ca = m.Env.X_PyDict_GetItem_KnownHash(m, oV, eH, oW)
	a = m.M
	if ca == 0 {
		goto dC
	}
	hN = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < hN {
		a7 = ca
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = hN + 1
	a7 = ca
bo:
	hQ = m.G1
	o0 = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[109])))
	eI = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[121])))
	o1 = *(*int32)(unsafe.Add(a, uint32(eI)+12))
	cb = m.Env.X_PyDict_GetItem_KnownHash(m, o0, eI, o1)
	a = m.M
	if cb == 0 {
		goto dD
	}
	hR = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < hR {
		bx = cb
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = hR + 1
	bx = cb
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = a7
	o5 = m.G1
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = A
	ax = m.Env.PyObject_VectorcallMethod(m, o6, b+208, int32(-2147483645), int32(0))
	a = m.M
	hU = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < hU {
		goto bq
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = hV
	if hV != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bq:
	hW = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < hW {
		goto br
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = hX
	if hX != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
br:
	hY = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hY {
		goto bs
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = hZ
	if hZ != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
bs:
	if ax != 0 {
		goto dE
	}
	m1 = 3335
	m2 = 0
	goto aM
dx:
	i4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i4 {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i4 + 1
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = l1
	pE = m.G1
	pF = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = c
	x = m.Env.PyObject_VectorcallMethod(m, pF, b+208, int32(-2147483646), int32(0))
	a = m.M
	i5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i5 {
		goto bt
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i6
	if i6 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bt:
	if x != 0 {
		goto dG
	}
	ft = 3349
	fu = bv
	goto J
dy:
	hw = m.Env.PyErr_Occurred(m)
	a = m.M
	if hw == 0 {
		goto dH
	}
	oQ = m.G20
	oR = *(*int32)(unsafe.Add(a, uint32(oQ)))
	oS = m.Env.PyErr_GivenExceptionMatches(m, hw, oR)
	a = m.M
	if oS == 0 {
		fs = bv
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dH:
	hx = Fn6258(m, eE)
	a = m.M
	if hx == 0 {
		fs = bv
		goto K
	}
	aw = hx
	goto bm
dz:
	eF = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	eG = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	hy = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < hy {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(eG))) = hy + 1
dI:
	hz = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < hz {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(eF))) = hz + 1
dJ:
	hA = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < hA {
		goto bu
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = hB
	if hB != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bu:
	b9 = eF
	hC = b + 208
	bw = eG
	hD = 2
	goto dA
dC:
	hO = m.Env.PyErr_Occurred(m)
	a = m.M
	if hO == 0 {
		goto dK
	}
	oX = m.G20
	oY = *(*int32)(unsafe.Add(a, uint32(oX)))
	oZ = m.Env.PyErr_GivenExceptionMatches(m, hO, oY)
	a = m.M
	if oZ == 0 {
		goto aN
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dK:
	hP = Fn6258(m, eH)
	a = m.M
	if hP == 0 {
		goto aN
	}
	a7 = hP
	goto bo
dD:
	hS = m.Env.PyErr_Occurred(m)
	a = m.M
	if hS == 0 {
		goto dL
	}
	o2 = m.G20
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)))
	o4 = m.Env.PyErr_GivenExceptionMatches(m, hS, o3)
	a = m.M
	if o4 == 0 {
		goto aO
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dL:
	hT = Fn6258(m, eI)
	a = m.M
	if hT == 0 {
		goto aO
	}
	bx = hT
	goto bp
dE:
	if h == 0 {
		goto am
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < h0 {
		goto am
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = h1
	if h1 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
am:
	h2 = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[109])))
	eJ = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[112])))
	o8 = *(*int32)(unsafe.Add(a, uint32(eJ)+12))
	cc = m.Env.X_PyDict_GetItem_KnownHash(m, o7, eJ, o8)
	a = m.M
	if cc == 0 {
		goto dM
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < h3 {
		a8 = cc
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = h3 + 1
	a8 = cc
bv:
	pc = m.Env.PyObject_SetItem(m, A, a8, c)
	a = m.M
	if 0 <= pc {
		goto dN
	}
	D = a8
	E = c
	F = f
	G = 3338
	H = d
	I = n
	J = A
	K = ax
	L = e
	N = l
	O = i
	P = c
	Q = g
	goto a
dM:
	h4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h4 == 0 {
		goto dO
	}
	o9 = m.G20
	pa = *(*int32)(unsafe.Add(a, uint32(o9)))
	pb = m.Env.PyErr_GivenExceptionMatches(m, h4, pa)
	a = m.M
	if pb == 0 {
		goto aR
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dO:
	h5 = Fn6258(m, eJ)
	a = m.M
	if h5 == 0 {
		goto aR
	}
	a8 = h5
	goto bv
dN:
	h6 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < h6 {
		goto bw
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = h7
	if h7 != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bw:
	h8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < h8 {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = h8 + 1
dP:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = l1
	pd = m.G1
	pe = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = n
	B = m.Env.PyObject_VectorcallMethod(m, pe, b+208, int32(-2147483646), int32(0))
	a = m.M
	h9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < h9 {
		goto bx
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ia
	if ia != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bx:
	if B == 0 {
		ib = 0
		fg = ib
		fh = ib
		goto aa
	}
	ic = *(*int32)(unsafe.Add(a, uint32(B)+4))
	pf = m.G13
	if ic == pf {
		goto dQ
	}
	pg = m.G11
	if ic != pg {
		goto dR
	}
	id = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if id != 2 {
		cd = id
		goto by
	}
	ie = *(*int32)(unsafe.Add(a, uint32(B)+12))
	dF = *(*int32)(unsafe.Add(a, uint32(ie)))
	ig = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < ig {
		ih = ie
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(dF))) = ig + 1
	ph = *(*int32)(unsafe.Add(a, uint32(B)+12))
	ih = ph
dS:
	eK = *(*int32)(unsafe.Add(a, uint32(ih)+4))
	ii = *(*int32)(unsafe.Add(a, uint32(eK)))
	if ii <= 1073741823 {
		eN = eK
		io = dF
		ip = ii
		goto bz
	}
	ce = eK
	cf = dF
bA:
	iq = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < iq {
		aI = ce
		aJ = cf
		goto p
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ir
	if ir == 0 {
		ix = B
		iy = ce
		iz = cf
		goto bB
	}
	aI = ce
	aJ = cf
p:
	if e == 0 {
		goto an
	}
	iA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < iA {
		goto an
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = iB
	if iB != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
an:
	if g == 0 {
		goto ao
	}
	iC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < iC {
		goto ao
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = iD
	if iD != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ao:
	iE = m.G1
	ps = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[109])))
	eP = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[111])))
	pt = *(*int32)(unsafe.Add(a, uint32(eP)+12))
	ch = m.Env.X_PyDict_GetItem_KnownHash(m, ps, eP, pt)
	a = m.M
	if ch == 0 {
		goto dT
	}
	iF = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < iF {
		ao = ch
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = iF + 1
	ao = ch
bC:
	iI = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[109])))
	eQ = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[112])))
	py = *(*int32)(unsafe.Add(a, uint32(eQ)+12))
	ci = m.Env.X_PyDict_GetItem_KnownHash(m, px, eQ, py)
	a = m.M
	if ci == 0 {
		goto dU
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < iJ {
		by = ci
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = iJ + 1
	by = ci
bD:
	pC = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	pD = m.G32
	if pC == pD {
		goto dV
	}
	iQ = fU
	bz = 0
	cj = ao
	iR = -2147483645
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bz
	iS = 0
	dH = Fn6235(m, cj, iQ, iR, iS)
	a = m.M
	if bz == iS {
		goto ap
	}
	iT = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < iT {
		goto ap
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = iU
	if iU != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
ap:
	iV = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < iV {
		goto bE
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = iW
	if iW != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
bE:
	iX = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < iX {
		goto bF
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = iY
	if iY != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
bF:
	if dH == 0 {
		goto ab
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < iZ {
		goto bG
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = i0
	if i0 != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
bG:
	i1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < i1 {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = i1 + 1
dX:
	if i == 0 {
		goto bd
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < i2 {
		goto bd
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = i3
	if i3 == 0 {
		e1 = n
		e2 = A
		e3 = ax
		e4 = aJ
		e5 = c
		e6 = aI
		e7 = n
		goto ah
	}
	u = n
	v = A
	w = ax
	t = aJ
	q = c
	o = aI
	r = n
	goto d
bB:
	m.Env.X_Py_Dealloc(m, ix)
	a = m.M
	aI = iy
	aJ = iz
	goto p
dR:
	S = m.Env.PyObject_GetIter(m, B)
	a = m.M
	if S != 0 {
		goto dY
	}
	dY = 0
	goto n
bz:
	*(*int32)(unsafe.Add(a, uint32(eN))) = ip + 1
	ce = eN
	cf = io
	goto bA
dZ:
	dG = *(*int32)(unsafe.Add(a, uint32(B)+16))
	im = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < im {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(dG))) = im + 1
d0:
	eM = *(*int32)(unsafe.Add(a, uint32(B)+20))
	in = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741824 <= in {
		ce = eM
		cf = dG
		goto bA
	}
	eN = eM
	io = dG
	ip = in
	goto bz
by:
	if cd < 3 {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	pi = m.G1
	pj = m.G34
	pk = *(*int32)(unsafe.Add(a, uint32(pj)))
	pl = m.Env.PyErr_Format(m, pk, pi+107006, b+96)
	a = m.M
	dY = 0
	goto n
dQ:
	ij = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if ij == 2 {
		goto dZ
	}
	cd = ij
	goto by
d1:
	eL = 0
	if cd < eL {
		dY = eL
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cd
	ik = m.G1
	if cd == 1 {
		goto d2
	}
	il = 29282
d3:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ik + il
	pm = m.G34
	pn = *(*int32)(unsafe.Add(a, uint32(pm)))
	po = m.Env.PyErr_Format(m, pn, ik+55781, b+112)
	a = m.M
	dY = eL
	goto n
d2:
	il = 107542
	goto d3
dY:
	is = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < is {
		goto bH
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = it
	if it != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bH:
	pp = *(*int32)(unsafe.Add(a, uint32(S)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(pp)+112))
	aH = m.T0[eO].(func(*base.Module, int32) int32)(m, S)
	a = m.M
	if aH == 0 {
		lK = 0
		goto aY
	}
	cg = m.T0[eO].(func(*base.Module, int32) int32)(m, S)
	a = m.M
	if cg == 0 {
		lK = 1
		goto aY
	}
	iu = 0
	pq = m.T0[eO].(func(*base.Module, int32) int32)(m, S)
	a = m.M
	pr = Fn6741(m, pq, 2)
	a = m.M
	if pr < iu {
		bS = iu
		bT = cg
		bU = aH
		bV = S
		goto L
	}
	iv = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < iv {
		aI = cg
		aJ = aH
		goto p
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = iw
	if iw != 0 {
		aI = cg
		aJ = aH
		goto p
	}
	ix = S
	iy = cg
	iz = aH
	goto bB
dT:
	iG = m.Env.PyErr_Occurred(m)
	a = m.M
	if iG == 0 {
		goto d4
	}
	pu = m.G20
	pv = *(*int32)(unsafe.Add(a, uint32(pu)))
	pw = m.Env.PyErr_GivenExceptionMatches(m, iG, pv)
	a = m.M
	if pw == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d4:
	iH = Fn6258(m, eP)
	a = m.M
	if iH == 0 {
		goto ab
	}
	ao = iH
	goto bC
dU:
	iK = m.Env.PyErr_Occurred(m)
	a = m.M
	if iK == 0 {
		goto d5
	}
	pz = m.G20
	pA = *(*int32)(unsafe.Add(a, uint32(pz)))
	pB = m.Env.PyErr_GivenExceptionMatches(m, iK, pA)
	a = m.M
	if pB == 0 {
		goto a1
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d5:
	iL = Fn6258(m, eQ)
	a = m.M
	if iL == 0 {
		goto a1
	}
	by = iL
	goto bD
dV:
	eR = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	eS = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	iM = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < iM {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(eS))) = iM + 1
d6:
	iN = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < iN {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(eR))) = iN + 1
d7:
	iO = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < iO {
		goto bI
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = iP
	if iP != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bI:
	iQ = b + 208
	bz = eS
	cj = eR
	iR = 4
	goto dW
dG:
	i7 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	pG = m.G13
	if i7 == pG {
		goto d8
	}
	pH = m.G11
	if i7 != pH {
		goto d9
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if i8 != 2 {
		ck = i8
		goto bJ
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dI = *(*int32)(unsafe.Add(a, uint32(i9)))
	ja = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < ja {
		jb = i9
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(dI))) = ja + 1
	pI = *(*int32)(unsafe.Add(a, uint32(x)+12))
	jb = pI
ea:
	eT = *(*int32)(unsafe.Add(a, uint32(jb)+4))
	jc = *(*int32)(unsafe.Add(a, uint32(eT)))
	if jc <= 1073741823 {
		eV = eT
		jj = dI
		jk = jc
		goto bK
	}
	cl = eT
	cm = dI
bL:
	jl = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jl {
		aL = cl
		aM = cm
		goto q
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = jm
	if jm == 0 {
		jr = x
		js = cl
		jt = cm
		goto bM
	}
	aL = cl
	aM = cm
q:
	if e == 0 {
		goto aq
	}
	ju = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ju {
		goto aq
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = jv
	if jv != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aq:
	if g == 0 {
		goto ar
	}
	jw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < jw {
		goto ar
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = jx
	if jx != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ar:
	pT = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[123])))
	pU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jz = *(*int32)(unsafe.Add(a, uint32(pU)+72))
	if jz == 0 {
		goto eb
	}
	pV = m.T0[jz].(func(*base.Module, int32, int32) int32)(m, c, jy)
	a = m.M
	y = pV
ec:
	if y != 0 {
		goto ed
	}
	jA = 0
	jD = jA
	jE = bv
	jF = jA
ee:
	fy = 3350
	fz = aM
	fA = aL
	fB = jD
	fC = jE
	fD = jF
	goto H
bM:
	m.Env.X_Py_Dealloc(m, jr)
	a = m.M
	aL = js
	aM = jt
	goto q
d9:
	T = m.Env.PyObject_GetIter(m, x)
	a = m.M
	if T != 0 {
		goto ef
	}
	cs = x
	ct = 3349
	goto h
bK:
	*(*int32)(unsafe.Add(a, uint32(eV))) = jk + 1
	cl = eV
	cm = jj
	goto bL
eg:
	dJ = *(*int32)(unsafe.Add(a, uint32(x)+16))
	jh = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < jh {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = jh + 1
eh:
	eU = *(*int32)(unsafe.Add(a, uint32(x)+20))
	ji = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741824 <= ji {
		cl = eU
		cm = dJ
		goto bL
	}
	eV = eU
	jj = dJ
	jk = ji
	goto bK
bJ:
	if ck < 3 {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	pJ = m.G1
	pK = m.G34
	pL = *(*int32)(unsafe.Add(a, uint32(pK)))
	pM = m.Env.PyErr_Format(m, pL, pJ+107006, b+48)
	a = m.M
	cs = x
	ct = 3349
	goto h
d8:
	jd = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if jd == 2 {
		goto eg
	}
	ck = jd
	goto bJ
ei:
	je = 3349
	if ck < 0 {
		cs = x
		ct = je
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ck
	jf = m.G1
	if ck == 1 {
		goto ej
	}
	jg = 29282
ek:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jf + jg
	pN = m.G34
	pO = *(*int32)(unsafe.Add(a, uint32(pN)))
	pP = m.Env.PyErr_Format(m, pO, jf+55781, b+64)
	a = m.M
	cs = x
	ct = je
	goto h
ej:
	jg = 107542
	goto ek
ef:
	jn = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jn {
		goto bN
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = jo
	if jo != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bN:
	pQ = *(*int32)(unsafe.Add(a, uint32(T)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(pQ)+112))
	aK = m.T0[eW].(func(*base.Module, int32) int32)(m, T)
	a = m.M
	if aK == 0 {
		kv = 0
		goto be
	}
	cn = m.T0[eW].(func(*base.Module, int32) int32)(m, T)
	a = m.M
	if cn == 0 {
		kv = 1
		goto be
	}
	pR = m.T0[eW].(func(*base.Module, int32) int32)(m, T)
	a = m.M
	pS = Fn6741(m, pR, 2)
	a = m.M
	if !(0 <= pS) {
		fy = 3349
		fz = e
		fA = g
		fB = aK
		fC = T
		fD = cn
		goto H
	}
	jp = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < jp {
		aL = cn
		aM = aK
		goto q
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = jq
	if jq != 0 {
		aL = cn
		aM = aK
		goto q
	}
	jr = T
	js = cn
	jt = aK
	goto bM
eb:
	pW = m.Env.PyObject_GetAttr(m, c, jy)
	a = m.M
	y = pW
	goto ec
ed:
	pX = m.G26
	if y == pX {
		goto bO
	}
	pY = m.G14
	if y == pY {
		goto bO
	}
	pZ = m.G5
	if y != pZ {
		goto el
	}
bO:
	p0 = m.G26
	kq = base.B2i32(y == p0)
	goto bh
el:
	jB = 0
	jC = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if jB <= jC {
		kq = jC
		goto bh
	}
	jD = 0
	jE = jB
	jF = y
	goto ee
dt:
	jM = *(*int32)(unsafe.Add(a, uint32(z)+4))
	p6 = m.G13
	if jM == p6 {
		goto em
	}
	p7 = m.G11
	if jM != p7 {
		goto en
	}
	jN = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if jN != 2 {
		co = jN
		goto bP
	}
	jO = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dK = *(*int32)(unsafe.Add(a, uint32(jO)))
	jP = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < jP {
		jQ = jO
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = jP + 1
	p8 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	jQ = p8
eo:
	eX = *(*int32)(unsafe.Add(a, uint32(jQ)+4))
	jR = *(*int32)(unsafe.Add(a, uint32(eX)))
	if jR <= 1073741823 {
		eZ = eX
		jZ = dK
		j0 = jR
		goto bQ
	}
	cp = eX
	cq = dK
bR:
	j1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < j1 {
		a9 = cp
		ba = cq
		goto r
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = j2
	if j2 == 0 {
		j7 = z
		j8 = cp
		j9 = cq
		goto bS
	}
	a9 = cp
	ba = cq
r:
	if e == 0 {
		goto as
	}
	ka = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ka {
		goto as
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = kb
	if kb != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
as:
	if g == 0 {
		goto at
	}
	kc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < kc {
		goto at
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = kd
	if kd != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
at:
	ke = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ke {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ke + 1
ep:
	qn = m.G5
	if i == 0 {
		ki = qn
		goto bT
	}
	kf = *(*int32)(unsafe.Add(a, uint32(i)))
	qo = m.G5
	if 1073741823 < kf {
		ki = qo
		goto bT
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = kg
	kh = m.G5
	if kg != 0 {
		u = k
		v = j
		w = h
		t = ba
		q = kh
		o = a9
		r = c
		goto d
	}
	e1 = k
	e2 = j
	e3 = h
	e4 = ba
	e5 = kh
	e6 = a9
	e7 = c
	goto ah
bU:
	kk = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < kk {
		goto bV
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = kl
	if kl != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bV:
	km = 3353
	kn = 0
	qp = m.G5
	qq = Fn6738(m)
	a = m.M
	if qq != 0 {
		dO = km
		dP = k
		dQ = j
		dR = h
		dS = e
		dT = i
		dU = qp
		dV = g
		dW = kn
		dX = aN
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = kj
	ko = m.G1
	if aN != 0 {
		goto eq
	}
	kp = 29282
er:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ko + kp
	qr = m.G34
	qs = *(*int32)(unsafe.Add(a, uint32(qr)))
	qt = m.Env.PyErr_Format(m, qs, ko+55781, b+32)
	a = m.M
	qu = m.G5
	dO = km
	dP = k
	dQ = j
	dR = h
	dS = e
	dT = i
	dU = qu
	dV = g
	dW = kn
	dX = aN
	goto o
bS:
	m.Env.X_Py_Dealloc(m, j7)
	a = m.M
	a9 = j8
	ba = j9
	goto r
en:
	qi = m.G5
	U = m.Env.PyObject_GetIter(m, z)
	a = m.M
	if U != 0 {
		goto es
	}
	D = z
	E = c
	F = f
	G = 3353
	H = d
	I = k
	J = j
	K = h
	L = e
	N = l
	O = i
	P = qi
	Q = g
	goto a
bQ:
	*(*int32)(unsafe.Add(a, uint32(eZ))) = j0 + 1
	cp = eZ
	cq = jZ
	goto bR
et:
	dL = *(*int32)(unsafe.Add(a, uint32(z)+16))
	jX = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < jX {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(dL))) = jX + 1
eu:
	eY = *(*int32)(unsafe.Add(a, uint32(z)+20))
	jY = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741824 <= jY {
		cp = eY
		cq = dL
		goto bR
	}
	eZ = eY
	jZ = dL
	j0 = jY
	goto bQ
bP:
	if co < 3 {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	p9 = m.G1
	qa = m.G34
	qb = *(*int32)(unsafe.Add(a, uint32(qa)))
	qc = m.Env.PyErr_Format(m, qb, p9+107006, b)
	a = m.M
	jW = 3353
ew:
	qh = m.G5
	D = z
	E = c
	F = f
	G = jW
	H = d
	I = k
	J = j
	K = h
	L = e
	N = l
	O = i
	P = qh
	Q = g
	goto a
em:
	jS = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if jS == 2 {
		goto et
	}
	co = jS
	goto bP
ev:
	jT = 3353
	qd = m.G5
	if co < 0 {
		D = z
		E = c
		F = f
		G = jT
		H = d
		I = k
		J = j
		K = h
		L = e
		N = l
		O = i
		P = qd
		Q = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = co
	jU = m.G1
	if co == 1 {
		goto ex
	}
	jV = 29282
ey:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = jU + jV
	qe = m.G34
	qf = *(*int32)(unsafe.Add(a, uint32(qe)))
	qg = m.Env.PyErr_Format(m, qf, jU+55781, b+16)
	a = m.M
	jW = jT
	goto ew
ex:
	jV = 107542
	goto ey
es:
	j3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < j3 {
		goto bW
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = j4
	if j4 != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bW:
	qj = *(*int32)(unsafe.Add(a, uint32(U)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(qj)+112))
	aN = m.T0[e0].(func(*base.Module, int32) int32)(m, U)
	a = m.M
	if aN == 0 {
		kj = 0
		goto bU
	}
	cr = m.T0[e0].(func(*base.Module, int32) int32)(m, U)
	a = m.M
	if cr == 0 {
		kj = 1
		goto bU
	}
	qk = m.T0[e0].(func(*base.Module, int32) int32)(m, U)
	a = m.M
	ql = Fn6741(m, qk, 2)
	a = m.M
	qm = m.G5
	if !(0 <= ql) {
		bD = c
		bE = f
		bF = 3353
		bG = d
		bH = e
		bI = l
		bJ = i
		bK = qm
		bL = g
		bM = cr
		bN = U
		bO = aN
		bP = h
		bQ = j
		bR = k
		goto m
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < j5 {
		a9 = cr
		ba = aN
		goto r
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = j6
	if j6 != 0 {
		a9 = cr
		ba = aN
		goto r
	}
	j7 = U
	j8 = cr
	j9 = aN
	goto bS
bT:
	u = k
	v = j
	w = h
	t = ba
	q = ki
	o = a9
	r = c
	goto d
eq:
	kp = 107542
	goto er
dq:
	if 1073741823 < bb {
		aO = y
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bb + 1
	if bb == 1073741823 {
		aO = y
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bb
	if bb != 0 {
		aO = y
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	aO = y
	goto i
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = kv
	kz = m.G1
	if aK != 0 {
		goto ez
	}
	kA = 29282
eA:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = kz + kA
	qw = m.G34
	qx = *(*int32)(unsafe.Add(a, uint32(qw)))
	qy = m.Env.PyErr_Format(m, qx, kz+55781, b+80)
	a = m.M
	fv = ky
	fw = aK
	fx = e8
	goto I
ez:
	kA = 107542
	goto eA
bX:
	goto cA
dl:
	kD = m.Env.PyErr_Occurred(m)
	a = m.M
	if kD == 0 {
		goto eB
	}
	qB = m.G20
	qC = *(*int32)(unsafe.Add(a, uint32(qB)))
	qD = m.Env.PyErr_GivenExceptionMatches(m, kD, qC)
	a = m.M
	if qD == 0 {
		goto bX
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eB:
	kE = Fn6258(m, e9)
	a = m.M
	if kE == 0 {
		goto bX
	}
	ay = kE
	goto bc
dm:
	qH = m.Env.PyObject_GetAttr(m, ay, kF)
	a = m.M
	bc = qH
	goto dn
do:
	kH = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < kH {
		goto bY
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = kI
	if kI != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bY:
	fa = 0
	kJ = Fn6847(m, t, bc)
	a = m.M
	if !(fa <= kJ) {
		dO = 3355
		dP = u
		dQ = v
		dR = w
		dS = t
		dT = r
		dU = q
		dV = o
		dW = bc
		dX = fa
		goto o
	}
	kK = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < kK {
		goto bZ
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = kL
	if kL != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bZ:
	if kJ == 0 {
		goto eC
	}
	qI = m.G5
	if f == qI {
		goto eD
	}
	kM = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < kM {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = kM + 1
eE:
	qJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if qJ == 0 {
		goto eF
	}
	dM = *(*int32)(unsafe.Add(a, uint32(f)+16))
	kN = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < kN {
		bB = dM
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = kN + 1
	bB = dM
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = o
	q1 = m.G1
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = l0
	aq = m.Env.PyObject_VectorcallMethod(m, q2, b+208, int32(-2147483645), int32(0))
	a = m.M
	ll = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ll {
		goto b1
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = lm
	if lm != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
b1:
	ln = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ln {
		goto b2
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = lo
	if lo != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
b2:
	lp = 3356
	if aq == 0 {
		bC = lp
		goto e
	}
	q3 = m.G26
	if aq == q3 {
		goto b3
	}
	q4 = m.G14
	if aq == q4 {
		goto b3
	}
	q5 = m.G5
	if aq != q5 {
		goto eG
	}
b3:
	q6 = m.G26
	ls = base.B2i32(aq == q6)
eH:
	lt = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < lt {
		goto b4
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = lu
	if lu != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
b4:
	if ls == 0 {
		s = c
		C = av
		k = u
		j = v
		h = w
		e = t
		i = r
		p = q
		g = o
		goto c
	}
eD:
	bf = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if bf != 0 {
		goto eI
	}
	bC = 3359
	goto e
b5:
	m.Env.X_Py_Dealloc(m, lB)
	a = m.M
	f = lA
	s = c
	C = av
	k = u
	j = v
	h = w
	e = t
	i = r
	p = q
	g = o
	d = lC
	goto c
au:
	dO = fc
	dP = u
	dQ = v
	dR = w
	dS = t
	dT = r
	dU = q
	dV = o
	dW = fd
	dX = fe
	goto o
eC:
	kP = m.G1
	qK = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[109])))
	fb = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[114])))
	qL = *(*int32)(unsafe.Add(a, uint32(fb)+12))
	cv = m.Env.X_PyDict_GetItem_KnownHash(m, qK, fb, qL)
	a = m.M
	if cv == 0 {
		goto eJ
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < kQ {
		az = cv
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = kQ + 1
	az = cv
b6:
	qP = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[115])))
	qQ = *(*int32)(unsafe.Add(a, uint32(az)+4))
	kU = *(*int32)(unsafe.Add(a, uint32(qQ)+72))
	if kU == 0 {
		goto eK
	}
	qR = m.T0[kU].(func(*base.Module, int32, int32) int32)(m, az, kT)
	a = m.M
	bd = qR
eL:
	kV = 3360
	if bd == 0 {
		fc = kV
		fd = az
		fe = fa
		goto au
	}
	kW = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < kW {
		goto b7
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = kX
	if kX != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
b7:
	kY = 0
	kZ = Fn6847(m, t, bd)
	a = m.M
	if kY <= kZ {
		goto eM
	}
	bD = c
	bE = f
	bF = kV
	bG = d
	bH = t
	bI = l
	bJ = r
	bK = q
	bL = o
	bM = kY
	bN = 0
	bO = bd
	bP = w
	bQ = v
	bR = u
	goto m
eF:
	kO = Fn6685(m, f, 0)
	a = m.M
	if kO != 0 {
		bB = kO
		goto b0
	}
	D = l0
	E = c
	F = f
	G = 3357
	H = d
	I = u
	J = v
	K = w
	L = t
	N = l
	O = r
	P = q
	Q = o
	goto a
b8:
	bC = 3360
	goto e
eJ:
	kR = m.Env.PyErr_Occurred(m)
	a = m.M
	if kR == 0 {
		goto eN
	}
	qM = m.G20
	qN = *(*int32)(unsafe.Add(a, uint32(qM)))
	qO = m.Env.PyErr_GivenExceptionMatches(m, kR, qN)
	a = m.M
	if qO == 0 {
		goto b8
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eN:
	kS = Fn6258(m, fb)
	a = m.M
	if kS == 0 {
		goto b8
	}
	az = kS
	goto b6
eK:
	qS = m.Env.PyObject_GetAttr(m, az, kT)
	a = m.M
	bd = qS
	goto eL
eM:
	k0 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < k0 {
		goto b9
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = k1
	if k1 != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
b9:
	if kZ == 0 {
		s = c
		C = av
		k = u
		j = v
		h = w
		e = t
		i = r
		p = q
		g = o
		goto c
	}
	qT = m.G5
	if d == qT {
		goto eO
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < k2 {
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = k2 + 1
eP:
	qU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if qU == 0 {
		goto eQ
	}
	dN = *(*int32)(unsafe.Add(a, uint32(d)+16))
	k3 = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < k3 {
		bA = dN
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(dN))) = k3 + 1
	bA = dN
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = o
	qV = m.G1
	qW = *(*int32)(unsafe.Add(a, uint32(qV)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = l0
	ap = m.Env.PyObject_VectorcallMethod(m, qW, b+208, int32(-2147483645), int32(0))
	a = m.M
	k6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < k6 {
		goto cb
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = k7
	if k7 != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
cb:
	k8 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < k8 {
		goto cc
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = k9
	if k9 != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
cc:
	la = 3361
	if ap == 0 {
		bC = la
		goto e
	}
	qX = m.G26
	if ap == qX {
		goto cd
	}
	qY = m.G14
	if ap == qY {
		goto cd
	}
	qZ = m.G5
	if ap != qZ {
		goto eR
	}
cd:
	q0 = m.G26
	ld = base.B2i32(ap == q0)
eS:
	le = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < le {
		goto ce
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = lf
	if lf != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ce:
	if ld == 0 {
		s = c
		C = av
		k = u
		j = v
		h = w
		e = t
		i = r
		p = q
		g = o
		goto c
	}
eO:
	be = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if be != 0 {
		goto eT
	}
	bC = 3364
	goto e
eQ:
	k4 = 0
	k5 = Fn6685(m, d, k4)
	a = m.M
	if k5 != 0 {
		bA = k5
		goto ca
	}
	bD = c
	bE = f
	bF = 3362
	bG = d
	bH = t
	bI = l
	bJ = r
	bK = q
	bL = o
	bM = l0
	bN = 0
	bO = k4
	bP = w
	bQ = v
	bR = u
	goto m
eR:
	lb = 0
	lc = m.Env.PyObject_IsTrue(m, ap)
	a = m.M
	if lc < lb {
		fc = la
		fd = lb
		fe = ap
		goto au
	}
	ld = lc
	goto eS
eT:
	lg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < lg {
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = lg + 1
eU:
	*(*int32)(unsafe.Add(a, uint32(be)+16)) = o
	lh = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < lh {
		goto eV
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = lh + 1
eV:
	*(*int32)(unsafe.Add(a, uint32(be)+20)) = r
	li = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < li {
		goto eW
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = li + 1
eW:
	*(*int32)(unsafe.Add(a, uint32(be)+24)) = q
	lj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < lj {
		s = c
		C = av
		k = u
		j = v
		h = w
		e = t
		i = r
		p = q
		g = o
		d = be
		goto c
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = lk
	if lk != 0 {
		s = c
		C = av
		k = u
		j = v
		h = w
		e = t
		i = r
		p = q
		g = o
		d = be
		goto c
	}
	lA = f
	lB = d
	lC = be
	goto b5
eG:
	lq = 0
	lr = m.Env.PyObject_IsTrue(m, aq)
	a = m.M
	if lq <= lr {
		ls = lr
		goto eH
	}
	fc = lp
	fd = aq
	fe = lq
	goto au
eI:
	lv = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < lv {
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = lv + 1
eX:
	*(*int32)(unsafe.Add(a, uint32(bf)+16)) = o
	lw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < lw {
		goto eY
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = lw + 1
eY:
	*(*int32)(unsafe.Add(a, uint32(bf)+20)) = r
	lx = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < lx {
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = lx + 1
eZ:
	*(*int32)(unsafe.Add(a, uint32(bf)+24)) = q
	ly = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ly {
		f = bf
		s = c
		C = av
		k = u
		j = v
		h = w
		e = t
		i = r
		p = q
		g = o
		goto c
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = lz
	if lz != 0 {
		f = bf
		s = c
		C = av
		k = u
		j = v
		h = w
		e = t
		i = r
		p = q
		g = o
		goto c
	}
	lA = bf
	lB = f
	lC = d
	goto b5
cx:
	lP = 107542
	goto cy
cs:
	fj = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	l5 = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < l5 {
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(fj))) = l5 + 1
e0:
	cJ = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	if cJ != 0 {
		goto e1
	}
	fk = 0
cf:
	fl = aA
	aB = fk
	aC = fj
	goto ct
e1:
	l6 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < l6 {
		fk = cJ
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = l6 + 1
	fk = cJ
	goto cf
av:
	mG = *(*int32)(unsafe.Add(a, uint32(bW)+92))
	d8 = *(*int32)(unsafe.Add(a, uint32(mG)))
	*(*int32)(unsafe.Add(a, uint32(mG))) = fl
	if d8 == 0 {
		goto aw
	}
	mH = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < mH {
		goto aw
	}
	mI = mH + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = mI
	if mI != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
aw:
	if aC == 0 {
		goto ax
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < mJ {
		goto ax
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = mK
	if mK != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ax:
	if aB == 0 {
		goto ay
	}
	mL = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < mL {
		goto ay
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = mM
	if mM != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ay:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if d9 == 0 {
		goto az
	}
	mN = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < mN {
		goto az
	}
	mO = mN + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = mO
	if mO != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
az:
	mP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = mP
	ea = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if ea == mP {
		goto aA
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < mQ {
		goto aA
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = mR
	if mR != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
aA:
	mS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = mS
	eb = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if eb == mS {
		goto aB
	}
	mT = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < mT {
		goto aB
	}
	mU = mT + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = mU
	if mU != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
aB:
	mV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = mV
	mY = fq
	mZ = fr
	m0 = mV
	goto aP
T:
	fq = 3342
	fr = 0
	goto av
cu:
	ma = m.Env.PyErr_Occurred(m)
	a = m.M
	if ma == 0 {
		goto e2
	}
	re = m.G20
	rf = *(*int32)(unsafe.Add(a, uint32(re)))
	rg = m.Env.PyErr_GivenExceptionMatches(m, ma, rf)
	a = m.M
	if rg == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
e2:
	mb = Fn6258(m, fm)
	a = m.M
	if mb == 0 {
		goto T
	}
	an = mb
	goto aS
cv:
	me = m.Env.PyErr_Occurred(m)
	a = m.M
	if me == 0 {
		goto cg
	}
	rj = m.G20
	rk = *(*int32)(unsafe.Add(a, uint32(rj)))
	rl = m.Env.PyErr_GivenExceptionMatches(m, me, rk)
	a = m.M
	if rl != 0 {
		goto e3
	}
	fq = 3344
	fr = an
	goto av
cg:
	mf = Fn6258(m, fn)
	a = m.M
	if mf != 0 {
		bX = mf
		goto aT
	}
	fq = 3344
	fr = an
	goto av
e3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cg
cw:
	cM = *(*int32)(unsafe.Add(a, uint32(an)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(an)+12))
	mg = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < mg {
		goto e4
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = mg + 1
e4:
	mh = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < mh {
		goto e5
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = mh + 1
e5:
	fo = 4
	fp = b + 208
	mi = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < mi {
		bg = cM
		d0 = fo
		aP = cN
		d1 = fp
		goto R
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = mj
	if mj != 0 {
		bg = cM
		d0 = fo
		aP = cN
		d1 = fp
		goto R
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	bg = cM
	d0 = fo
	aP = cN
	d1 = fp
	goto R
}
func Fn9539(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var co, gN, d, gO, bN, bO, cp, bP, gP, gQ, ak, bk, gR, gS, gT, bl int32
	var cq, b, bm, gU, gV, cr, gW, cs, gX, bn, gY, gZ, g0, ct, cu, g1 int32
	var h, aL, bQ, g2, cv, cw, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc int32
	var hd, bo, bR, bS, cx, cy, al, he, hf, a7, bp, cz, bT, hg, hh, a8 int32
	var cA, cB, cC, cD, cE, bU, cF, hi, bV, hj, a9, cG, cH, cI, hk, hl int32
	var hm, bW, hn, bq, bX, c, ho, hp, cJ, aM, cK, cL, ba, hq, C, cM int32
	var aN, hr, bY, am, hs, cN, bZ, cO, b0, cP, ht, an, ao, ap, b1, cQ int32
	var br, hu, bb, hv, hw, b2, hx, hy, hz, hA, cR, cS, cT, Y, cU, cV int32
	var I, hB, hC, hD, hE, hF, b3, cW, cX, aO, cY, hG, hH, bc, hI, hJ int32
	var b4, hK, hL, hM, hN, cZ, J, hO, hP, hQ, hR, hS, b5, c0, c1, aP int32
	var bd, c2, c3, b6, c4, bs, hT, be, hU, hV, b7, hW, hX, hY, hZ, c5 int32
	var K, h0, h1, h2, h3, h4, b8, c6, c7, aQ, c8, h5, c9, h6, h7, da int32
	var db, dc, dd, de, bt, h8, h9, df, dg, ia, ib, dh, di, ic, id, dj int32
	var aR, ie, ig, dk, dl, dm, dn, do, bu, ih, ii, dp, dq, ij, ik, dr int32
	var ds, il, im, dt, aS, in, io, du, dv, dw, dx, dy, dz, ip, iq, dA int32
	var aT, ir, is, dB, dC, dD, dE, dF, bv, it, iu, dG, dH, iv, iw, dI int32
	var dJ, ix, iy, dK, aU, iz, iA, dL, dM, dN, dO, dP, dQ, iB, iC, dR int32
	var aV, iD, iE, dS, dT, dU, dV, dW, bw, iF, iG, f, iH, dX, iI, dY int32
	var iJ, iK, L, b9, dZ, iL, iM, iN, d0, iO, iP, iQ, d1, d2, iR, d3 int32
	var iS, d4, iT, iU, N, ca, d5, iV, iW, iX, d6, iY, iZ, i0, d7, d8 int32
	var O, d9, ea, bx, i1, i2, g, i3, eb, i4, ec, i5, i6, P, cb, ed int32
	var i7, i8, i9, ee, ja, jb, jc, ef, eg, jd, eh, je, ei, jf, jg, Q int32
	var cc, ej, jh, ji, jj, ek, jk, jl, jm, el, em, R, en, eo, by, jn int32
	var jo, i, jp, ep, jq, eq, jr, js, aq, er, es, jt, ju, jv, et, eu int32
	var jw, ev, jx, ew, jy, jz, ar, ex, ey, jA, jB, jC, ez, eA, S, eB int32
	var eC, bz, jD, jE, e, jF, eD, jG, eE, jH, jI, as, eF, eG, jJ, jK int32
	var jL, eH, eI, jM, eJ, jN, eK, jO, jP, at, eL, eM, jQ, jR, jS, eN int32
	var eO, jT, eP, jU, eQ, jV, jW, au, eR, eS, jX, jY, jZ, eT, eU, j0 int32
	var eV, j1, eW, j2, j3, av, eX, eY, j4, j5, j6, eZ, e0, T, e1, e2 int32
	var bA, j7, j8, j, j9, e3, ka, e4, kb, kc, aw, e5, e6, kd, ke, kf int32
	var e7, e8, kg, e9, kh, fa, ki, kj, ax, fb, fc, kk, kl, km, fd, fe int32
	var Z, ff, fg, bB, bC, fh, aW, aX, aY, aZ, fi, fj, fk, fl, cd, fm int32
	var fn, fo, fp, fq, fr, fs, ft, D, E, F, G, fu, bf, fv, bD, kn int32
	var ko, U, kp, fw, kq, fx, kr, ks, aa, fy, ce, fz, kt, ku, kv, fA int32
	var kw, kx, ky, fB, bE, fC, V, fD, fE, cf, q, r, cg, bg, fF, bF int32
	var kz, kA, W, kB, fG, kC, fH, kD, kE, ab, fI, bG, fJ, kF, kG, kH int32
	var fK, kI, kJ, kK, fL, bH, fM, X, s, t, u, ch, ci, cj, ck, fN int32
	var ay, az, aA, aB, aC, aD, k, l, n, o, p, fO, fP, fQ, fR, fS int32
	var fT, a0, a1, a2, a3, a4, a5, fU, cl, A, v, w, x, y, z, B int32
	var kL, kM, kN, bI, fV, fW, fX, aE, aF, aG, aH, aI, fY, kO, kP, a6 int32
	var fZ, f0, kQ, kR, f1, kS, f2, kT, kU, f3, cm, kV, f4, kW, kX, kY int32
	var kZ, k0, k1, k2, k3, k4, k5, k6, bJ, k7, ac, k8, k9, bh, bK, f5 int32
	var la, lb, bi, f6, f7, lc, cn, f8, ld, f9, le, lf, ga, gb, lg, gc int32
	var lh, gd, aJ, aK, ge, gf, gg, gh, gi, gj, gk, gl, gm, li, bL, gn int32
	var gp, gq, gr, gs, gt, ad, ae, af, ag, ah, ai, aj, gu, gv, gw, gx int32
	var gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, H, bM, gK, gL int32
	var gM, bj int32
	var lj int64
	_, _ = gT, g0
	co = 0
	gN = m.G0
	d = gN - 64
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = co
	gO = m.G1
	lj = *(*int64)(unsafe.Add(a, uint32(gO)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = lj
	if l3 == co {
		goto S
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bN < 0 {
		goto i
	}
	if bN == 0 {
		goto S
	}
	switch l2 {
	case 0:
		goto T
	case 1:
		goto aQ
	default:
	}
aR:
	*(*int32)(unsafe.Add(a, uint32(d+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	bn = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = bn + 37541
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bn + 3522
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bn + 107542
	gY = m.G16
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	g0 = m.Env.PyErr_Format(m, gZ, bn+106922, d)
	a = m.M
i:
	gM = m.G1
	Fn9488(m, gM+37533, 82, gM+3069)
	a = m.M
	bj = 0
o:
	m.G0 = d + 64
	return bj
g:
	bM = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if bM == 0 {
		bj = H
		goto o
	}
	gK = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < gK {
		bj = H
		goto o
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = gL
	if gL != 0 {
		bj = H
		goto o
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
	bj = H
	goto o
U:
	m.Env.X_Py_Dealloc(m, gI)
	a = m.M
	H = gJ
	goto g
m:
	gu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gu {
		goto V
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gv
	if gv != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
V:
	if af == 0 {
		goto B
	}
	gw = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gw {
		goto B
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gx
	if gx != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
B:
	if ah == 0 {
		goto C
	}
	gy = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gy {
		goto C
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gz
	if gz != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
C:
	if ai == 0 {
		goto D
	}
	gA = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gA {
		goto D
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gB
	if gB != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
D:
	if ag == 0 {
		goto E
	}
	gC = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gC {
		goto E
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gD
	if gD != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
E:
	if aj == 0 {
		goto F
	}
	gE = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gE {
		goto F
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gF
	if gF != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
F:
	if ad == 0 {
		H = ae
		goto g
	}
	gG = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gG {
		H = ae
		goto g
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gH
	if gH != 0 {
		H = ae
		goto g
	}
	gI = ad
	gJ = ae
	goto U
W:
	*(*int32)(unsafe.Add(a, uint32(bL))) = gt + 1
	ad = gq
	ae = bL
	af = bL
	ag = gn
	ah = gs
	ai = gr
	aj = gp
	goto m
aS:
	Fn9490(m, aN, ao, an, ap)
	a = m.M
	gm = m.G1
	Fn9488(m, gm+37533, B, gm+3069)
	a = m.M
	li = m.G5
	ad = x
	ae = 0
	af = li
	ag = v
	ah = z
	ai = y
	aj = w
	goto m
X:
	gl = m.G1
	Fn9488(m, gl+37533, gf, gl+3069)
	a = m.M
	ad = ge
	ae = 0
	af = gg
	ag = gh
	ah = gi
	ai = gj
	aj = gk
	goto m
n:
	fY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fY {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fY + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = b
	kO = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = c
	a6 = m.Env.PyObject_VectorcallMethod(m, kP, d+56, int32(-2147483646), int32(0))
	a = m.M
	fZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fZ {
		goto Y
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = f0
	if f0 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Y:
	kQ = m.G5
	if a6 != 0 {
		goto aU
	}
	aJ = 124
	aK = kQ
j:
	ge = aG
	gf = aJ
	gg = aK
	gh = aE
	gi = aI
	gj = aH
	gk = aF
	goto X
c:
	Fn9475(m, A)
	a = m.M
	kL = m.G3
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	kN = Fn9487(m, aN, kM)
	a = m.M
	if kN == 0 {
		goto aS
	}
	bI = *(*int32)(unsafe.Add(a, uint32(aN)+88))
	fV = 0
	*(*int32)(unsafe.Add(a, uint32(aN)+88)) = fV
	if bI == fV {
		goto G
	}
	fW = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < fW {
		goto G
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = fX
	if fX != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
G:
	Fn9490(m, aN, ao, an, ap)
	a = m.M
	aE = v
	aF = w
	aG = x
	aH = y
	aI = z
	goto n
Z:
	cl = 0
	A = ab
	v = fU
	w = cl
	x = cl
	y = cl
	z = W
	B = fI
	goto c
k:
	A = a0
	v = a1
	w = a2
	x = a3
	y = a4
	z = 0
	B = a5
	goto c
d:
	if ao == 0 {
		goto H
	}
	fO = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fO {
		goto H
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fP
	if fP != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
H:
	if an == 0 {
		goto I
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fQ {
		goto I
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fR
	if fR != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
I:
	if ap == 0 {
		aE = k
		aF = l
		aG = n
		aH = o
		aI = p
		goto n
	}
	fS = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fS {
		aE = k
		aF = l
		aG = n
		aH = o
		aI = p
		goto n
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fT
	if fT != 0 {
		aE = k
		aF = l
		aG = n
		aH = o
		aI = p
		goto n
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	aE = k
	aF = l
	aG = n
	aH = o
	aI = p
	goto n
h:
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	k = az
	l = aA
	n = aB
	o = aC
	p = aD
	goto d
J:
	fN = 0
	a0 = fN
	a1 = ch
	a2 = ci
	a3 = cj
	a4 = fN
	a5 = ck
	goto k
b:
	ch = s
	ci = t
	cj = 0
	ck = u
	goto J
p:
	bF = 0
	kz = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[127])))
	W = Fn9485(m, kA, bF, bF)
	a = m.M
	if W != 0 {
		goto aV
	}
	s = bF
	t = 0
	u = 94
	goto b
q:
	if 1073741823 < bg {
		goto p
	}
	fF = bg + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = fF
	if fF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto p
a:
	cg = 0
	a0 = b
	a1 = q
	a2 = cg
	a3 = cg
	a4 = cg
	a5 = r
	goto k
K:
	q = 0
	r = cf
	goto a
aa:
	if cY == 0 {
		goto aW
	}
	hG = *(*int32)(unsafe.Add(a, uint32(b)))
	bg = hG
	goto q
r:
	cV = 93
	I = m.Env.PyObject_RichCompare(m, b, bb, int32(2))
	a = m.M
	if I == 0 {
		cf = cV
		goto K
	}
	hB = m.G26
	if I == hB {
		goto ab
	}
	hC = m.G14
	if I == hC {
		goto ab
	}
	hD = m.G5
	if I != hD {
		goto aX
	}
ab:
	hE = m.G26
	b3 = base.B2i32(I == hE)
aY:
	cW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cW {
		goto ac
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cX
	if cX != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ac:
	aO = 0
	if b3 < aO {
		A = b
		v = aO
		w = aO
		x = aO
		y = aO
		z = aO
		B = cV
		goto c
	}
	cY = b3
	goto aa
f:
	cU = m.G1
	Fn9488(m, cU+37533, Y, cU+3069)
	a = m.M
	H = 0
	goto g
ad:
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
	Y = aL
	goto f
aZ:
	if 1073741823 < bp {
		Y = aL
		goto f
	}
	cS = bp + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cS
	if cS != 0 {
		Y = aL
		goto f
	}
	cT = al
	goto ad
a0:
	if 1073741823 < bR {
		Y = aL
		goto f
	}
	cR = bR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cR
	if cR != 0 {
		Y = aL
		goto f
	}
	cT = h
	goto ad
a1:
	cF = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[128])))
	bV = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[129])))
	hj = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	a9 = m.Env.X_PyDict_GetItem_KnownHash(m, hi, bV, hj)
	a = m.M
	if a9 == 0 {
		goto a2
	}
	cG = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cG {
		c = a9
		goto ae
	}
	cH = cG + 1
	*(*int32)(unsafe.Add(a, uint32(a9))) = cH
	bq = a9
	bX = cH
a3:
	if 1073741823 < bX {
		c = bq
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = bX + 1
	c = bq
ae:
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = b
	ho = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = c
	cJ = 0
	aM = m.Env.PyObject_VectorcallMethod(m, hp, d+56, int32(-2147483646), cJ)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cK {
		goto af
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cL
	if cL != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
af:
	if aM != 0 {
		goto a4
	}
	ba = 0
	ge = ba
	gf = 89
	gg = cJ
	gh = ba
	gi = ba
	gj = ba
	gk = ba
	goto X
ag:
	aL = 86
	if h == 0 {
		Y = aL
		goto f
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	g2 = m.G33
	if bQ != g2 {
		goto a5
	}
	cv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cv {
		al = h
		goto a6
	}
	cw = cv + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = cw
	bS = cw
	cx = h
a7:
	if 1073741823 < bS {
		goto ah
	}
	cy = bS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cy
	if cy != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ah:
	al = cx
a6:
	he = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[130])))
	a7 = m.Env.PyUnicode_Concat(m, hf, al)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(al)))
	if a7 == 0 {
		goto aZ
	}
	if 1073741823 < bp {
		goto ai
	}
	cz = bp + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cz
	if cz != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = a7
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = bT
	hg = m.G16
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	a8 = Fn9486(m, hh, d+60, -2147483647)
	a = m.M
	if a8 == bT {
		goto L
	}
	Fn9541(m, a8, 0)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < cA {
		goto L
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = cB
	if cB != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
L:
	cC = m.G1
	Fn9488(m, cC+37533, 87, cC+3069)
	a = m.M
	cD = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < cD {
		H = bT
		goto g
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = cE
	bU = 0
	if cE == bU {
		gI = a7
		gJ = bU
		goto U
	}
	H = bU
	goto g
a8:
	g1 = m.Env.PyObject_GetAttr(m, bm, cr)
	a = m.M
	h = g1
	goto ag
a9:
	if ak == 0 {
		goto i
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ct {
		goto i
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cu
	if cu != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	goto i
M:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+87)))
	if gU&16 != 0 {
		goto a1
	}
	gV = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[131])))
	gW = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(gW)+72))
	if cs == 0 {
		goto a8
	}
	gX = m.T0[cs].(func(*base.Module, int32, int32) int32)(m, bm, cr)
	a = m.M
	h = gX
	goto ag
S:
	if l2 != 1 {
		goto aR
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l1)))
	cq = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cq {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cq + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = bl
	b = bl
	goto M
T:
	bP = 0
	gP = m.G1
	gQ = Fn9540(m, l3, l1+l2<<2, d+56, bP, d+52, l2, bN, gP+37541, bP)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if gQ < bP {
		goto a9
	}
	if l2 != 0 {
		b = ak
		goto M
	}
	if ak != 0 {
		b = ak
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(d+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 1
	bk = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bk + 37541
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = bk + 3522
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = bk + 107542
	gR = m.G16
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	gT = m.Env.PyErr_Format(m, gS, bk+106922, d+32)
	a = m.M
	goto i
aQ:
	bO = *(*int32)(unsafe.Add(a, uint32(l1)))
	cp = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < cp {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = cp + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = bO
	goto T
a5:
	g3 = m.G27
	if bQ != g3 {
		goto bc
	}
	g4 = m.G27
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)+44))
	g6 = m.T0[g5].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	bo = g6
aj:
	bR = *(*int32)(unsafe.Add(a, uint32(h)))
	if bo == 0 {
		goto a0
	}
	bS = bR
	cx = bo
	goto a7
bc:
	g7 = m.G25
	if bQ == g7 {
		g8 = m.G25
		g9 = *(*int32)(unsafe.Add(a, uint32(g8)+44))
		ha = m.T0[g9].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		bo = ha
		goto aj
	}
	hb = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[132])))
	hd = m.Env.PyObject_Format(m, h, hc)
	a = m.M
	bo = hd
	goto aj
a2:
	cI = m.Env.PyErr_Occurred(m)
	a = m.M
	if cI == 0 {
		goto ak
	}
	hk = m.G20
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	hm = m.Env.PyErr_GivenExceptionMatches(m, cI, hl)
	a = m.M
	if hm != 0 {
		goto bd
	}
	Y = 88
	goto f
ak:
	bW = Fn9497(m, bV)
	a = m.M
	if bW != 0 {
		goto be
	}
	Y = 88
	goto f
bd:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ak
be:
	hn = *(*int32)(unsafe.Add(a, uint32(bW)))
	bq = bW
	bX = hn
	goto a3
a4:
	hq = m.G5
	if aM == hq {
		goto bf
	}
	C = 0
	cM = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741824 <= cM {
		ad = C
		ae = aM
		af = aM
		ag = C
		ah = C
		ai = C
		aj = C
		goto m
	}
	bL = aM
	gn = C
	gp = C
	gq = C
	gr = C
	gs = C
	gt = cM
	goto W
bf:
	aN = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hr = *(*int32)(unsafe.Add(a, uint32(aN)+92))
	bY = hr
bg:
	am = *(*int32)(unsafe.Add(a, uint32(bY)))
	if am == 0 {
		goto bh
	}
	hs = m.G5
	if am != hs {
		goto bi
	}
bh:
	cN = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	if cN != 0 {
		bY = cN
		goto bg
	}
	bZ = 0
	an = bZ
	ao = bZ
	ap = bZ
bj:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < b1 {
		br = b1
		goto bk
	}
	cQ = b1 + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = cQ
	br = cQ
bk:
	hu = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[133])))
	hv = m.G5
	if bb != hv {
		goto bl
	}
	hw = m.G5
	if b != hw {
		goto r
	}
	bg = br
	goto q
bi:
	cO = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cO {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = cO + 1
bm:
	b0 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < cP {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = cP + 1
bn:
	ht = m.Env.PyException_GetTraceback(m, am)
	a = m.M
	an = am
	ao = b0
	ap = ht
	goto bj
bl:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hx = m.G25
	if b2 == hx {
		goto r
	}
	hy = m.G27
	if b2 != hy {
		goto bo
	}
	if b == bb {
		bg = br
		goto q
	}
	goto r
bo:
	hz = m.G33
	if b2 != hz {
		goto r
	}
	if b == bb {
		bg = br
		goto q
	}
	hA = m.Env.PyUnicode_Equal(m, b, bb)
	a = m.M
	cY = base.B2i32(hA != 0)
	goto aa
aX:
	hF = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	b3 = hF
	goto aY
aW:
	hH = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[134])))
	hI = m.G5
	if bc != hI {
		goto bp
	}
	hJ = m.G5
	if b != hJ {
		goto s
	}
	bd = 1
t:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c2 {
		goto al
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = c3
	if c3 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
al:
	if bd != 0 {
		goto p
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < b6 {
		bs = b6
		goto bq
	}
	c4 = b6 + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = c4
	bs = c4
bq:
	hT = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[135])))
	hU = m.G5
	if be != hU {
		goto br
	}
	hV = m.G5
	if b != hV {
		goto u
	}
	bf = bs
N:
	if 1073741823 < bf {
		goto O
	}
	fv = bf + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = fv
	if fv != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
O:
	bD = 0
	kn = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[136])))
	U = Fn9485(m, ko, bD, bD)
	a = m.M
	if U != 0 {
		goto bs
	}
	s = bD
	t = 0
	u = 97
	goto b
s:
	cZ = 93
	J = m.Env.PyObject_RichCompare(m, b, bc, int32(2))
	a = m.M
	if J == 0 {
		cf = cZ
		goto K
	}
	hO = m.G26
	if J == hO {
		goto am
	}
	hP = m.G14
	if J == hP {
		goto am
	}
	hQ = m.G5
	if J != hQ {
		goto bt
	}
am:
	hR = m.G26
	b5 = base.B2i32(J == hR)
bu:
	c0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c0 {
		goto an
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = c1
	if c1 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
an:
	aP = 0
	if b5 < aP {
		A = b
		v = aP
		w = aP
		x = aP
		y = aP
		z = aP
		B = cZ
		goto c
	}
	bd = b5
	goto t
bp:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hK = m.G25
	if b4 == hK {
		goto s
	}
	hL = m.G27
	if b4 != hL {
		goto bv
	}
	if b != bc {
		goto s
	}
	bd = 1
	goto t
bv:
	hM = m.G33
	if b4 != hM {
		goto s
	}
	if b == bc {
		bd = 1
		goto t
	}
	hN = m.Env.PyUnicode_Equal(m, b, bc)
	a = m.M
	bd = base.B2i32(hN != 0)
	goto t
bt:
	hS = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	b5 = hS
	goto bu
ao:
	if c8 == 0 {
		goto bw
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(b)))
	bf = h5
	goto N
u:
	c5 = 96
	K = m.Env.PyObject_RichCompare(m, b, be, int32(2))
	a = m.M
	if K == 0 {
		cf = c5
		goto K
	}
	h0 = m.G26
	if K == h0 {
		goto ap
	}
	h1 = m.G14
	if K == h1 {
		goto ap
	}
	h2 = m.G5
	if K != h2 {
		goto bx
	}
ap:
	h3 = m.G26
	b8 = base.B2i32(K == h3)
by:
	c6 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < c6 {
		goto aq
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = c7
	if c7 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aq:
	aQ = 0
	if b8 < aQ {
		A = b
		v = aQ
		w = aQ
		x = aQ
		y = aQ
		z = aQ
		B = c5
		goto c
	}
	c8 = b8
	goto ao
br:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hW = m.G25
	if b7 == hW {
		goto u
	}
	hX = m.G27
	if b7 != hX {
		goto bz
	}
	if b == be {
		bf = bs
		goto N
	}
	goto u
bz:
	hY = m.G33
	if b7 != hY {
		goto u
	}
	if b == be {
		bf = bs
		goto N
	}
	hZ = m.Env.PyUnicode_Equal(m, b, be)
	a = m.M
	c8 = base.B2i32(hZ != 0)
	goto ao
bx:
	h4 = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	b8 = h4
	goto by
bw:
	c9 = 0
	h6 = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[137])))
	da = Fn9542(m, b, h7)
	a = m.M
	if !(c9 <= da) {
		q = c9
		r = 96
		goto a
	}
	db = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < db {
		goto ar
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dc
	if dc != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
ar:
	if da != 0 {
		goto O
	}
	dd = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dd {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = dd + 1
bA:
	de = 0
	bt = 99
	h8 = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[138])))
	df = Fn9542(m, b, h9)
	a = m.M
	if df < de {
		q = de
		r = bt
		goto a
	}
	if df != 0 {
		goto P
	}
	dg = 0
	ia = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[139])))
	dh = Fn9542(m, b, ib)
	a = m.M
	if dh < dg {
		q = dg
		r = bt
		goto a
	}
	if dh != 0 {
		goto P
	}
	di = 0
	ic = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[140])))
	dj = Fn9542(m, b, id)
	a = m.M
	if dj < di {
		q = di
		r = bt
		goto a
	}
	if dj != 0 {
		goto P
	}
	aR = 0
	ie = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[141])))
	dk = Fn9542(m, b, ig)
	a = m.M
	if dk < aR {
		A = b
		v = aR
		w = aR
		x = aR
		y = aR
		z = aR
		B = bt
		goto c
	}
	dl = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dl {
		goto as
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dm
	if dm != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
as:
	if dk != 0 {
		goto v
	}
	dn = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dn {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = dn + 1
bB:
	do = 0
	bu = 103
	ih = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[142])))
	dp = Fn9542(m, b, ii)
	a = m.M
	if dp < do {
		q = do
		r = bu
		goto a
	}
	if dp != 0 {
		goto Q
	}
	dq = 0
	ij = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[143])))
	dr = Fn9542(m, b, ik)
	a = m.M
	if dr < dq {
		q = dq
		r = bu
		goto a
	}
	if dr != 0 {
		goto Q
	}
	ds = 0
	il = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[144])))
	dt = Fn9542(m, b, im)
	a = m.M
	if dt < ds {
		q = ds
		r = bu
		goto a
	}
	if dt != 0 {
		goto Q
	}
	aS = 0
	in = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[145])))
	du = Fn9542(m, b, io)
	a = m.M
	if du < aS {
		A = b
		v = aS
		w = aS
		x = aS
		y = aS
		z = aS
		B = bu
		goto c
	}
	dv = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dv {
		goto at
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dw
	if dw != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
at:
	if du != 0 {
		goto w
	}
	dx = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dx {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = dx + 1
bC:
	dy = 0
	dz = 107
	ip = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[146])))
	dA = Fn9542(m, b, iq)
	a = m.M
	if dA < dy {
		q = dy
		r = dz
		goto a
	}
	if dA != 0 {
		goto bD
	}
	aT = 0
	ir = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[147])))
	dB = Fn9542(m, b, is)
	a = m.M
	if dB < aT {
		A = b
		v = aT
		w = aT
		x = aT
		y = aT
		z = aT
		B = dz
		goto c
	}
	dC = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dC {
		goto au
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dD
	if dD != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
au:
	if dB != 0 {
		goto x
	}
	dE = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dE {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = dE + 1
bE:
	dF = 0
	bv = 111
	it = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[148])))
	dG = Fn9542(m, b, iu)
	a = m.M
	if dG < dF {
		q = dF
		r = bv
		goto a
	}
	if dG != 0 {
		goto R
	}
	dH = 0
	iv = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[149])))
	dI = Fn9542(m, b, iw)
	a = m.M
	if dI < dH {
		q = dH
		r = bv
		goto a
	}
	if dI != 0 {
		goto R
	}
	dJ = 0
	ix = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[150])))
	dK = Fn9542(m, b, iy)
	a = m.M
	if dK < dJ {
		q = dJ
		r = bv
		goto a
	}
	if dK != 0 {
		goto R
	}
	aU = 0
	iz = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[151])))
	dL = Fn9542(m, b, iA)
	a = m.M
	if dL < aU {
		A = b
		v = aU
		w = aU
		x = aU
		y = aU
		z = aU
		B = bv
		goto c
	}
	dM = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dM {
		goto av
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dN
	if dN != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
av:
	if dL != 0 {
		goto y
	}
	dO = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dO {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = dO + 1
bF:
	dP = 0
	dQ = 117
	iB = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[152])))
	dR = Fn9542(m, b, iC)
	a = m.M
	if dR < dP {
		q = dP
		r = dQ
		goto a
	}
	if dR != 0 {
		goto bG
	}
	aV = 0
	iD = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[153])))
	dS = Fn9542(m, b, iE)
	a = m.M
	if dS < aV {
		A = b
		v = aV
		w = aV
		x = aV
		y = aV
		z = aV
		B = dQ
		goto c
	}
	dT = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dT {
		goto aw
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dU
	if dU != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
aw:
	if dS != 0 {
		goto z
	}
	cd = 0
ax:
	fm = cd
	fn = 0
bH:
	fo = fm
	fp = fn
	fq = 0
bI:
	fr = 0
	k = fo
	l = fp
	n = fq
	o = fr
	p = fr
	goto d
e:
	fu = 0
	a0 = D
	a1 = E
	a2 = F
	a3 = fu
	a4 = fu
	a5 = G
	goto k
ay:
	s = fs
	t = 0
	u = ft
	goto b
az:
	ch = fj
	ci = 0
	cj = fk
	ck = fl
	goto J
l:
	fi = 0
	a0 = aW
	a1 = aX
	a2 = fi
	a3 = aY
	a4 = fi
	a5 = aZ
	goto k
A:
	fh = 0
	ch = fh
	ci = fh
	cj = bB
	ck = bC
	goto J
aA:
	fg = 0
	fo = fg
	fp = fg
	fq = ff
	goto bI
z:
	bA = 0
	j7 = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[154])))
	j = Fn9485(m, j8, bA, bA)
	a = m.M
	if j != 0 {
		goto bJ
	}
	s = bA
	t = 0
	u = 118
	goto b
bG:
	e1 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e1 {
		goto z
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e2
	if e2 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto z
y:
	bz = 0
	jD = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[154])))
	e = Fn9485(m, jE, bz, bz)
	a = m.M
	if e != 0 {
		goto bK
	}
	s = bz
	t = 0
	u = 112
	goto b
R:
	eB = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < eB {
		goto y
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = eC
	if eC != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto y
x:
	by = 0
	jn = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[155])))
	i = Fn9485(m, jo, by, by)
	a = m.M
	if i != 0 {
		goto bL
	}
	s = by
	t = 0
	u = 108
	goto b
bD:
	en = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < en {
		goto x
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = eo
	if eo != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto x
w:
	bx = 0
	i1 = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[156])))
	g = Fn9485(m, i2, bx, bx)
	a = m.M
	if g != 0 {
		goto bM
	}
	s = 0
	t = bx
	u = 104
	goto b
Q:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d9 {
		goto w
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ea
	if ea != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto w
v:
	bw = 0
	iF = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[156])))
	f = Fn9485(m, iG, bw, bw)
	a = m.M
	if f != 0 {
		goto bN
	}
	s = 0
	t = bw
	u = 100
	goto b
P:
	dV = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dV {
		goto v
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dW
	if dW != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto v
bN:
	iH = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[141])))
	iI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(iI)+72))
	if dY == 0 {
		goto bO
	}
	iJ = m.T0[dY].(func(*base.Module, int32, int32) int32)(m, f, dX)
	a = m.M
	L = iJ
bP:
	b9 = 101
	if L == 0 {
		s = f
		t = bw
		u = b9
		goto b
	}
	dZ = 0
	iL = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[140])))
	iN = m.Env.PyObject_SetItem(m, c, iM, L)
	a = m.M
	if iN < dZ {
		D = L
		E = f
		F = dZ
		G = b9
		goto e
	}
	d0 = 0
	iO = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[141])))
	iQ = m.Env.PyObject_SetItem(m, c, iP, L)
	a = m.M
	if iQ < d0 {
		D = L
		E = f
		F = d0
		G = b9
		goto e
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < d1 {
		goto aB
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = d2
	if d2 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aB:
	iR = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[139])))
	iS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(iS)+72))
	if d4 == 0 {
		goto bQ
	}
	iT = m.T0[d4].(func(*base.Module, int32, int32) int32)(m, f, d3)
	a = m.M
	N = iT
bR:
	ca = 102
	if N == 0 {
		fs = f
		ft = ca
		goto ay
	}
	d5 = 0
	iV = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[138])))
	iX = m.Env.PyObject_SetItem(m, c, iW, N)
	a = m.M
	if iX < d5 {
		D = N
		E = f
		F = d5
		G = ca
		goto e
	}
	d6 = 0
	iY = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[139])))
	i0 = m.Env.PyObject_SetItem(m, c, iZ, N)
	a = m.M
	if i0 < d6 {
		D = N
		E = f
		F = d6
		G = ca
		goto e
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < d7 {
		cd = f
		goto ax
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = d8
	O = 0
	if d8 == O {
		ay = N
		az = f
		aA = O
		aB = O
		aC = O
		aD = O
		goto h
	}
	k = f
	l = O
	n = O
	o = O
	p = O
	goto d
bO:
	iK = m.Env.PyObject_GetAttr(m, f, dX)
	a = m.M
	L = iK
	goto bP
bQ:
	iU = m.Env.PyObject_GetAttr(m, f, d3)
	a = m.M
	N = iU
	goto bR
bM:
	i3 = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[145])))
	i4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(i4)+72))
	if ec == 0 {
		goto bS
	}
	i5 = m.T0[ec].(func(*base.Module, int32, int32) int32)(m, g, eb)
	a = m.M
	P = i5
bT:
	cb = 105
	if P == 0 {
		s = g
		t = bx
		u = cb
		goto b
	}
	ed = 0
	i7 = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[144])))
	i9 = m.Env.PyObject_SetItem(m, c, i8, P)
	a = m.M
	if i9 < ed {
		D = P
		E = g
		F = ed
		G = cb
		goto e
	}
	ee = 0
	ja = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[145])))
	jc = m.Env.PyObject_SetItem(m, c, jb, P)
	a = m.M
	if jc < ee {
		D = P
		E = g
		F = ee
		G = cb
		goto e
	}
	ef = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ef {
		goto aC
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eg
	if eg != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aC:
	jd = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[143])))
	je = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(je)+72))
	if ei == 0 {
		goto bU
	}
	jf = m.T0[ei].(func(*base.Module, int32, int32) int32)(m, g, eh)
	a = m.M
	Q = jf
bV:
	cc = 106
	if Q == 0 {
		fs = g
		ft = cc
		goto ay
	}
	ej = 0
	jh = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[142])))
	jj = m.Env.PyObject_SetItem(m, c, ji, Q)
	a = m.M
	if jj < ej {
		D = Q
		E = g
		F = ej
		G = cc
		goto e
	}
	ek = 0
	jk = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[143])))
	jm = m.Env.PyObject_SetItem(m, c, jl, Q)
	a = m.M
	if jm < ek {
		D = Q
		E = g
		F = ek
		G = cc
		goto e
	}
	el = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < el {
		cd = g
		goto ax
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = em
	R = 0
	if em == R {
		ay = Q
		az = g
		aA = R
		aB = R
		aC = R
		aD = R
		goto h
	}
	k = g
	l = R
	n = R
	o = R
	p = R
	goto d
bS:
	i6 = m.Env.PyObject_GetAttr(m, g, eb)
	a = m.M
	P = i6
	goto bT
bU:
	jg = m.Env.PyObject_GetAttr(m, g, eh)
	a = m.M
	Q = jg
	goto bV
bL:
	jp = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[146])))
	jq = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(jq)+72))
	if eq == 0 {
		goto bW
	}
	jr = m.T0[eq].(func(*base.Module, int32, int32) int32)(m, i, ep)
	a = m.M
	aq = jr
bX:
	er = 109
	if aq == 0 {
		s = by
		t = i
		u = er
		goto b
	}
	es = 0
	jt = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[146])))
	jv = m.Env.PyObject_SetItem(m, c, ju, aq)
	a = m.M
	if jv < es {
		D = aq
		E = es
		F = i
		G = er
		goto e
	}
	et = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < et {
		goto aD
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eu
	if eu != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aD:
	jw = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[147])))
	jx = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(jx)+72))
	if ew == 0 {
		goto bY
	}
	jy = m.T0[ew].(func(*base.Module, int32, int32) int32)(m, i, ev)
	a = m.M
	ar = jy
bZ:
	ex = 110
	if ar != 0 {
		goto b0
	}
	s = 0
	t = i
	u = ex
	goto b
bW:
	js = m.Env.PyObject_GetAttr(m, i, ep)
	a = m.M
	aq = js
	goto bX
bY:
	jz = m.Env.PyObject_GetAttr(m, i, ev)
	a = m.M
	ar = jz
	goto bZ
b0:
	ey = 0
	jA = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[147])))
	jC = m.Env.PyObject_SetItem(m, c, jB, ar)
	a = m.M
	if jC < ey {
		D = ar
		E = ey
		F = i
		G = ex
		goto e
	}
	ez = *(*int32)(unsafe.Add(a, uint32(ar)))
	if !(ez <= 1073741823) {
		fm = 0
		fn = i
		goto bH
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eA
	S = 0
	if eA == S {
		ay = ar
		az = S
		aA = i
		aB = S
		aC = S
		aD = S
		goto h
	}
	k = S
	l = i
	n = S
	o = S
	p = S
	goto d
bK:
	jF = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[148])))
	jG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(jG)+72))
	if eE == 0 {
		goto b1
	}
	jH = m.T0[eE].(func(*base.Module, int32, int32) int32)(m, e, eD)
	a = m.M
	as = jH
b2:
	eF = 113
	if as == 0 {
		fj = bz
		fk = e
		fl = eF
		goto az
	}
	eG = 0
	jJ = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[148])))
	jL = m.Env.PyObject_SetItem(m, c, jK, as)
	a = m.M
	if jL < eG {
		aW = as
		aX = eG
		aY = e
		aZ = eF
		goto l
	}
	eH = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eH {
		goto aE
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eI
	if eI != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aE:
	jM = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[149])))
	jN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(jN)+72))
	if eK == 0 {
		goto b3
	}
	jO = m.T0[eK].(func(*base.Module, int32, int32) int32)(m, e, eJ)
	a = m.M
	at = jO
b4:
	eL = 114
	if at == 0 {
		bB = e
		bC = eL
		goto A
	}
	eM = 0
	jQ = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[149])))
	jS = m.Env.PyObject_SetItem(m, c, jR, at)
	a = m.M
	if jS < eM {
		aW = at
		aX = eM
		aY = e
		aZ = eL
		goto l
	}
	eN = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eN {
		goto aF
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eO
	if eO != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aF:
	jT = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[150])))
	jU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(jU)+72))
	if eQ == 0 {
		goto b5
	}
	jV = m.T0[eQ].(func(*base.Module, int32, int32) int32)(m, e, eP)
	a = m.M
	au = jV
b6:
	eR = 115
	if au == 0 {
		bB = e
		bC = eR
		goto A
	}
	eS = 0
	jX = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[150])))
	jZ = m.Env.PyObject_SetItem(m, c, jY, au)
	a = m.M
	if jZ < eS {
		aW = au
		aX = eS
		aY = e
		aZ = eR
		goto l
	}
	eT = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eT {
		goto aG
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eU
	if eU != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aG:
	j0 = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[151])))
	j1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(j1)+72))
	if eW == 0 {
		goto b7
	}
	j2 = m.T0[eW].(func(*base.Module, int32, int32) int32)(m, e, eV)
	a = m.M
	av = j2
b8:
	eX = 116
	if av == 0 {
		bB = e
		bC = eX
		goto A
	}
	eY = 0
	j4 = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[151])))
	j6 = m.Env.PyObject_SetItem(m, c, j5, av)
	a = m.M
	if j6 < eY {
		aW = av
		aX = eY
		aY = e
		aZ = eX
		goto l
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eZ {
		ff = e
		goto aA
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = e0
	T = 0
	if e0 == T {
		ay = av
		az = T
		aA = T
		aB = e
		aC = T
		aD = T
		goto h
	}
	k = T
	l = T
	n = e
	o = T
	p = T
	goto d
b1:
	jI = m.Env.PyObject_GetAttr(m, e, eD)
	a = m.M
	as = jI
	goto b2
b3:
	jP = m.Env.PyObject_GetAttr(m, e, eJ)
	a = m.M
	at = jP
	goto b4
b5:
	jW = m.Env.PyObject_GetAttr(m, e, eP)
	a = m.M
	au = jW
	goto b6
b7:
	j3 = m.Env.PyObject_GetAttr(m, e, eV)
	a = m.M
	av = j3
	goto b8
bJ:
	j9 = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[152])))
	ka = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(ka)+72))
	if e4 == 0 {
		goto b9
	}
	kb = m.T0[e4].(func(*base.Module, int32, int32) int32)(m, j, e3)
	a = m.M
	aw = kb
ca:
	e5 = 119
	if aw == 0 {
		fj = bA
		fk = j
		fl = e5
		goto az
	}
	e6 = 0
	kd = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[152])))
	kf = m.Env.PyObject_SetItem(m, c, ke, aw)
	a = m.M
	if kf < e6 {
		aW = aw
		aX = e6
		aY = j
		aZ = e5
		goto l
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < e7 {
		goto aH
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = e8
	if e8 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aH:
	kg = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[153])))
	kh = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fa = *(*int32)(unsafe.Add(a, uint32(kh)+72))
	if fa == 0 {
		goto cb
	}
	ki = m.T0[fa].(func(*base.Module, int32, int32) int32)(m, j, e9)
	a = m.M
	ax = ki
cc:
	fb = 120
	if ax == 0 {
		bB = j
		bC = fb
		goto A
	}
	fc = 0
	kk = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[153])))
	km = m.Env.PyObject_SetItem(m, c, kl, ax)
	a = m.M
	if km < fc {
		aW = ax
		aX = fc
		aY = j
		aZ = fb
		goto l
	}
	fd = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fd {
		ff = j
		goto aA
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fe
	Z = 0
	if fe != 0 {
		k = Z
		l = Z
		n = j
		o = Z
		p = Z
		goto d
	}
	ay = ax
	az = Z
	aA = Z
	aB = j
	aC = Z
	aD = Z
	goto h
b9:
	kc = m.Env.PyObject_GetAttr(m, j, e3)
	a = m.M
	aw = kc
	goto ca
cb:
	kj = m.Env.PyObject_GetAttr(m, j, e9)
	a = m.M
	ax = kj
	goto cc
bs:
	kp = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[137])))
	kq = *(*int32)(unsafe.Add(a, uint32(U)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(kq)+72))
	if fx == 0 {
		goto cd
	}
	kr = m.T0[fx].(func(*base.Module, int32, int32) int32)(m, U, fw)
	a = m.M
	aa = kr
ce:
	fy = 98
	if aa != 0 {
		goto cf
	}
	ce = 0
	a0 = ce
	a1 = bD
	a2 = ce
	a3 = ce
	a4 = U
	a5 = fy
	goto k
cd:
	ks = m.Env.PyObject_GetAttr(m, U, fw)
	a = m.M
	aa = ks
	goto ce
cf:
	fz = 0
	kt = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[135])))
	kv = m.Env.PyObject_SetItem(m, c, ku, aa)
	a = m.M
	if kv < fz {
		fD = fz
		goto aI
	}
	fA = 0
	kw = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[137])))
	ky = m.Env.PyObject_SetItem(m, c, kx, aa)
	a = m.M
	if ky < fA {
		fD = fA
		goto aI
	}
	fB = *(*int32)(unsafe.Add(a, uint32(aa)))
	if fB <= 1073741823 {
		goto cg
	}
	bE = 0
	k = bE
	l = bE
	n = bE
	o = U
	p = bE
	goto d
aI:
	fE = 0
	a0 = aa
	a1 = fD
	a2 = fE
	a3 = fE
	a4 = U
	a5 = fy
	goto k
cg:
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fC
	V = 0
	if fC == V {
		ay = aa
		az = V
		aA = V
		aB = V
		aC = U
		aD = V
		goto h
	}
	k = V
	l = V
	n = V
	o = U
	p = V
	goto d
aV:
	kB = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[134])))
	kC = *(*int32)(unsafe.Add(a, uint32(W)+4))
	fH = *(*int32)(unsafe.Add(a, uint32(kC)+72))
	if fH == 0 {
		goto ch
	}
	kD = m.T0[fH].(func(*base.Module, int32, int32) int32)(m, W, fG)
	a = m.M
	ab = kD
ci:
	fI = 95
	if ab != 0 {
		goto cj
	}
	bG = 0
	A = bG
	v = bF
	w = bG
	x = bG
	y = bG
	z = W
	B = fI
	goto c
ch:
	kE = m.Env.PyObject_GetAttr(m, W, fG)
	a = m.M
	ab = kE
	goto ci
cj:
	fJ = 0
	kF = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[133])))
	kH = m.Env.PyObject_SetItem(m, c, kG, ab)
	a = m.M
	if kH < fJ {
		fU = fJ
		goto Z
	}
	fK = 0
	kI = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[134])))
	kK = m.Env.PyObject_SetItem(m, c, kJ, ab)
	a = m.M
	if kK < fK {
		fU = fK
		goto Z
	}
	fL = *(*int32)(unsafe.Add(a, uint32(ab)))
	if !(fL <= 1073741823) {
		bH = 0
		k = bH
		l = bH
		n = bH
		o = bH
		p = W
		goto d
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fM
	X = 0
	if fM == X {
		ay = ab
		az = X
		aA = X
		aB = X
		aC = X
		aD = W
		goto h
	}
	k = X
	l = X
	n = X
	o = X
	p = W
	goto d
aU:
	kR = m.G5
	f1 = *(*int32)(unsafe.Add(a, uint32(kR)))
	if 1073741823 < f1 {
		goto aJ
	}
	kS = m.G5
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(kS))) = f2
	if f2 != 0 {
		goto aJ
	}
	kT = m.G5
	m.Env.X_Py_Dealloc(m, kT)
	a = m.M
aJ:
	kU = m.G5
	if a6 == kU {
		goto ck
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if f3 < 1073741824 {
		bL = a6
		gn = aE
		gp = aF
		gq = aG
		gr = aH
		gs = aI
		gt = f3
		goto W
	}
	ad = aG
	ae = a6
	af = a6
	ag = aE
	ah = aI
	ai = aH
	aj = aF
	goto m
ck:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kV = m.G33
	if cm != kV {
		goto cl
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f4 {
		ac = b
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f4 + 1
	ac = b
aK:
	k8 = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[157])))
	bh = m.Env.PyUnicode_Concat(m, k9, ac)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(ac)))
	if bh == 0 {
		goto cm
	}
	if 1073741823 < bK {
		goto aL
	}
	f5 = bK + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = f5
	if f5 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = bh
	la = m.G34
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	bi = Fn9486(m, lb, d+60, -2147483647)
	a = m.M
	f6 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < f6 {
		goto aM
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = f7
	if f7 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
aM:
	lc = m.G5
	cn = 129
	if bi == 0 {
		aJ = cn
		aK = lc
		goto j
	}
	Fn9541(m, bi, 0)
	a = m.M
	f8 = *(*int32)(unsafe.Add(a, uint32(bi)))
	ld = m.G5
	if 1073741823 < f8 {
		aJ = cn
		aK = ld
		goto j
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = f9
	le = m.G5
	if f9 == 0 {
		gc = bi
		goto aN
	}
	aJ = cn
	aK = le
	goto j
aO:
	aJ = 129
	aK = gd
	goto j
cl:
	kW = m.G27
	if cm != kW {
		goto cn
	}
	kX = m.G27
	kY = *(*int32)(unsafe.Add(a, uint32(kX)+44))
	kZ = m.T0[kY].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	bJ = kZ
aP:
	k7 = m.G5
	if bJ == 0 {
		gd = k7
		goto aO
	}
	ac = bJ
	goto aK
cn:
	k0 = m.G25
	if cm == k0 {
		k1 = m.G25
		k2 = *(*int32)(unsafe.Add(a, uint32(k1)+44))
		k3 = m.T0[k2].(func(*base.Module, int32) int32)(m, b)
		a = m.M
		bJ = k3
		goto aP
	}
	k4 = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[132])))
	k6 = m.Env.PyObject_Format(m, b, k5)
	a = m.M
	bJ = k6
	goto aP
aN:
	m.Env.X_Py_Dealloc(m, gc)
	a = m.M
	lh = m.G5
	gd = lh
	goto aO
cm:
	lf = m.G5
	ga = 129
	if 1073741823 < bK {
		aJ = ga
		aK = lf
		goto j
	}
	gb = bK + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gb
	lg = m.G5
	if gb != 0 {
		aJ = ga
		aK = lg
		goto j
	}
	gc = ac
	goto aN
}
func Fn10293(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	qk = *(*int64)(unsafe.Add(a, uint32(df)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = qk
	ql = *(*int64)(unsafe.Add(a, uint32(df)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ql
	qm = *(*int64)(unsafe.Add(a, uint32(df)+uint32(_consts[160])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = bm + 8244
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bm + 29282
	lW = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto bw
	}
	fu = bm + 7868
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fu
	if l2 < 3 {
		goto by
	}
	fv = 5
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fv
	lX = m.G16
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	lZ = m.Env.PyErr_Format(m, lY, bm+106922, b)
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
	Fn10062(m, lG+8217, 1198, lG+1036)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c9 + 8244
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c9 + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c9 + 29282
	qh = m.G16
	qi = *(*int32)(unsafe.Add(a, uint32(qh)))
	qj = m.Env.PyErr_Format(m, qi, c9+106922, b+80)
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
	fx = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[161])))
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
	l8 = m.G26
	if D == l8 {
		goto ab
	}
	l9 = m.G14
	if D == l9 {
		goto ab
	}
	ma = m.G5
	if D != ma {
		goto bD
	}
ab:
	mb = m.G26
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
	fF = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[161])))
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
	mh = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[165])))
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
	mi = m.G26
	if R == mi {
		goto ad
	}
	mj = m.G14
	if R == mj {
		goto ad
	}
	mk = m.G5
	if R != mk {
		goto bJ
	}
ad:
	ml = m.G26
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
	fR = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[161])))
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
	Fn10062(m, k5+8217, bV, k5+1036)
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
	lK = Fn10163(m, l3, l1+l2<<2, b+112, dm, b+144, l2, dg, lJ+8244, dm)
	a = m.M
	if lK < dm {
		goto r
	}
	fe = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if fe != 0 {
		bk = fe
		goto bO
	}
	lL = m.G14
	ff = *(*int32)(unsafe.Add(a, uint32(lL)))
	if 1073741823 < ff {
		goto bP
	}
	lM = m.G14
	*(*int32)(unsafe.Add(a, uint32(lM))) = ff + 1
bP:
	fg = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fg
	bk = fg
bO:
	fh = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if fh != 0 {
		bl = fh
		goto bQ
	}
	lN = m.G14
	fi = *(*int32)(unsafe.Add(a, uint32(lN)))
	if 1073741823 < fi {
		goto bR
	}
	lO = m.G14
	*(*int32)(unsafe.Add(a, uint32(lO))) = fi + 1
bR:
	fj = m.G14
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
	lS = m.G14
	fq = *(*int32)(unsafe.Add(a, uint32(lS)))
	if 1073741823 < fq {
		goto b2
	}
	lT = m.G14
	*(*int32)(unsafe.Add(a, uint32(lT))) = fq + 1
b2:
	fr = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fr
	du = fr
b1:
	if dp != 0 {
		P = dp
		Q = du
		goto e
	}
	lU = m.G14
	fs = *(*int32)(unsafe.Add(a, uint32(lU)))
	if 1073741823 < fs {
		goto b3
	}
	lV = m.G14
	*(*int32)(unsafe.Add(a, uint32(lV))) = fs + 1
b3:
	ft = m.G14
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
	fu = bm + 8549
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
	fV = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[162])))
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
	mw = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[163])))
	dy = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[164])))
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
	f2 = Fn10176(m, Y, ay)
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
	my = m.G20
	mz = *(*int32)(unsafe.Add(a, uint32(my)))
	mA = m.Env.PyErr_GivenExceptionMatches(m, fZ, mz)
	a = m.M
	if mA == 0 {
		goto ao
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cb:
	f0 = Fn10065(m, dy)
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
	mB = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[163])))
	dA = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[166])))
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
	gb = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[162])))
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
	gE = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[167])))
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
	mN = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[168])))
	T = Fn10043(m, mN)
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
	mD = m.G20
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	mF = m.Env.PyErr_GivenExceptionMatches(m, f9, mE)
	a = m.M
	if mF == 0 {
		goto au
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cm:
	ga = Fn10065(m, dA)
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
	mL = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[169])))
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
	gl = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[162])))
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
	mT = m.G32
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
	bq = Fn10046(m, bp, gt, gu, 0)
	a = m.M
	Fn10029(m, dD)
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
	Fn10099(m, bq, aR, aR, aR)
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
	mY = m.G26
	if g == mY {
		goto aB
	}
	mZ = m.G14
	if g == mZ {
		goto aB
	}
	m0 = m.G5
	if g != m0 {
		goto cv
	}
aB:
	m1 = m.G26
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
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[170])))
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
	dE = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[171])))
	gN = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < gN {
		gO = dE
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(dE))) = gN + 1
	m3 = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[171])))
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
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[172])))
	na = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	nb = m.G33
	if na == nb {
		o = ce
		goto cD
	}
	gX = Fn10165(m, ce, m9)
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
	nd = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[172])))
	ne = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	nf = m.G33
	if ne == nf {
		F = cf
		goto cE
	}
	gZ = Fn10165(m, cf, nd)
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
	g0 = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[173])))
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
	nl = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[172])))
	nm = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	nn = m.G33
	if nm == nn {
		aa = ch
		goto cH
	}
	g2 = Fn10165(m, ch, nl)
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
	g5 = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[174])))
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
	f = Fn10166(m, b+112, 5, np+nq+nr+ci, g7<<(uint(dI)%32)>>(uint(dJ)%32)+int32(uint32(g7)>>(uint(ci)%32))&dK|(g6<<(uint(dI)%32)>>(uint(dJ)%32)+int32(uint32(g6)>>(uint(ci)%32))&dK)|(g8<<(uint(dI)%32)>>(uint(dJ)%32)+int32(uint32(g8)>>(uint(ci)%32))&dK))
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
	nt = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[175])))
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
	nv = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[176])))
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
	ho = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[177])))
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
	hr = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[178])))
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
	nG = m.G26
	if Q == nG {
		goto aP
	}
	nH = m.G14
	if Q == nH {
		goto aP
	}
	nI = m.G5
	if Q != nI {
		goto cM
	}
aP:
	nJ = m.G26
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
	dM = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[179])))
	hA = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < hA {
		ac = dM
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = hA + 1
	nL = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[179])))
	ac = nM
cP:
	hB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hB {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = hB + 1
cQ:
	hC = m.G1
	nN = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = nN
	nO = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[181])))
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
	nP = m.G26
	if S == nP {
		goto aR
	}
	nQ = m.G14
	if S == nQ {
		goto aR
	}
	nR = m.G5
	if S != nR {
		goto cR
	}
aR:
	nS = m.G26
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
	oj = m.G26
	if e == oj {
		goto aT
	}
	ok = m.G14
	if e == ok {
		goto aT
	}
	ol = m.G5
	if e != ol {
		goto cV
	}
aT:
	om = m.G26
	iz = base.B2i32(e == om)
cW:
	if iz == 0 {
		goto cX
	}
	bx = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn10057(m, bx, b+208, b+204, b+200)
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
	oo = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = oo
	op = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[183])))
	iC = 0
	d6 = m.Env.PyObject_VectorcallMethod(m, op, b+188, int32(-2147483646), iC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d6
	Fn10029(m, d5)
	a = m.M
	if d6 == iC {
		goto cZ
	}
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cs
	oq = *(*int32)(unsafe.Add(a, uint32(b)+208))
	Fn10029(m, oq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cs
	or = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn10029(m, or)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cs
	os = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn10029(m, os)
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
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[184])))
	af = Fn10043(m, oK)
	a = m.M
	if af == 0 {
		ew = ae
		ex = d8
		goto R
	}
	oL = *(*int32)(unsafe.Add(a, uint32(af)+4))
	oM = m.G32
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
	aW = Fn10046(m, by, iR, iS, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = aW
	Fn10029(m, eb)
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
	oN = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = oN
	oO = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[186])))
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
	p2 = m.G26
	if P == p2 {
		goto aX
	}
	p3 = m.G14
	if P == p3 {
		goto aX
	}
	p4 = m.G5
	if P != p4 {
		goto c5
	}
aX:
	p5 = m.G26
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
	ky = *(*int32)(unsafe.Add(a, uint32(p6)+uint32(_consts[186])))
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
	qb = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[187])))
	cC = Fn10100(m, aH, qb, et)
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
	nB = m.G27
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
	nD = m.G25
	if hs == nD {
		qn = *(*float64)(unsafe.Add(a, uint32(p)+8))
		bt = base.F64_eq(qn, float64(11))
		goto p
	}
	ht = 0
	nE = m.Env.PyObject_RichCompare(m, p, hr, int32(2))
	a = m.M
	hu = Fn10182(m, nE)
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
	qc = Fn10066(m)
	a = m.M
	if qc != 0 {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bJ
	qd = m.G1
	qe = m.G34
	qf = *(*int32)(unsafe.Add(a, uint32(qe)))
	qg = m.Env.PyErr_Format(m, qf, qd+55781, b+64)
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
	nU = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[188])))
	ad = Fn10043(m, nU)
	a = m.M
	if ad == 0 {
		an = 0
		ao = aT
		goto d
	}
	nV = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	nW = m.G32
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
	i = Fn10046(m, bu, hR, hS, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = i
	Fn10029(m, dP)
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
	nX = m.G13
	if hV == nX {
		goto dd
	}
	nY = m.G11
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
	bJ = oa + 29282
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
	n4 = m.G34
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	n6 = m.Env.PyErr_Format(m, n5, n3+107006, b+32)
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
	h6 = 29282
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h5 + h6
	n7 = m.G34
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	n9 = m.Env.PyErr_Format(m, n8, h5+55781, b+48)
	a = m.M
	an = dY
	ao = aT
	goto d
du:
	h6 = 107542
	goto dv
dn:
	oc = m.G1
	ij = 0
	aV = m.T0[aU].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if aV == 0 {
		bI = 1
		bJ = oc + 107542
		bK = ij
		bL = 0
		goto i
	}
	od = m.G1
	bw = m.T0[aU].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if bw == 0 {
		bI = 2
		bJ = od + 29282
		bK = ij
		bL = aV
		goto i
	}
	oe = m.G1
	ik = m.T0[aU].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if ik == 0 {
		bI = 3
		bJ = oe + 29282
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
		bJ = of + 29282
		bK = bw
		bL = aV
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = il
	og = m.T0[aU].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	oh = Fn10161(m, og, 5)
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
	i3 = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[189])))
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
	oT = m.G26
	if G == oT {
		goto bd
	}
	oU = m.G14
	if G == oU {
		goto bd
	}
	oV = m.G5
	if G != oV {
		goto dy
	}
bd:
	oW = m.G26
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
	jb = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[189])))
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
	Fn10029(m, ot)
	a = m.M
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = d7
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = d7
	ou = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Fn10029(m, ou)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d7
	ov = m.G51
	ow = *(*int32)(unsafe.Add(a, uint32(ov)))
	ox = Fn10060(m, bx, ow)
	a = m.M
	if ox != 0 {
		goto dE
	}
	iJ = 1273
dF:
	oA = *(*int32)(unsafe.Add(a, uint32(b)+208))
	oB = *(*int32)(unsafe.Add(a, uint32(b)+204))
	oC = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn10061(m, bx, oA, oB, oC)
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
	Fn10029(m, oD)
	a = m.M
	iL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = iL
	oE = *(*int32)(unsafe.Add(a, uint32(b)+212))
	Fn10029(m, oE)
	a = m.M
	oF = *(*int32)(unsafe.Add(a, uint32(b)+216))
	Fn10029(m, oF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = iL
	oG = *(*int32)(unsafe.Add(a, uint32(b)+208))
	oH = *(*int32)(unsafe.Add(a, uint32(b)+204))
	oI = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn10061(m, bx, oG, oH, oI)
	a = m.M
	ae = iG
	goto c0
dE:
	iD = m.G1
	Fn10062(m, iD+8217, 1273, iD+1036)
	a = m.M
	Fn10164(m, bx, b+220, b+212, b+216)
	a = m.M
	iE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < iE {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = iE + 1
dH:
	iF = m.G1
	oy = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = oy
	oz = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[183])))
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
	Fn10057(m, bC, b+200, b+204, b+208)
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
	pd = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = pd
	pe = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[183])))
	jj = 0
	pf = m.Env.PyObject_VectorcallMethod(m, pe, b+188, int32(-2147483646), jj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = pf
	Fn10029(m, ee)
	a = m.M
	jk = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if jk == jj {
		goto dL
	}
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cw
	pg = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn10029(m, pg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cw
	ph = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn10029(m, ph)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cw
	pi = *(*int32)(unsafe.Add(a, uint32(b)+208))
	Fn10029(m, pi)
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
	pz = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[191])))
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
	je = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[192])))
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
	jc = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[193])))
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
	jf = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[194])))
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
	Fn10029(m, pj)
	a = m.M
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ef
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ef
	pk = m.G51
	pl = *(*int32)(unsafe.Add(a, uint32(pk)))
	pm = Fn10060(m, bC, pl)
	a = m.M
	if pm != 0 {
		goto dW
	}
	jr = 1286
dX:
	pp = *(*int32)(unsafe.Add(a, uint32(b)+200))
	pq = *(*int32)(unsafe.Add(a, uint32(b)+204))
	pr = *(*int32)(unsafe.Add(a, uint32(b)+208))
	Fn10061(m, bC, pp, pq, pr)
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
	Fn10029(m, ps)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	pt = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Fn10029(m, pt)
	a = m.M
	pu = *(*int32)(unsafe.Add(a, uint32(b)+212))
	Fn10029(m, pu)
	a = m.M
	pv = *(*int32)(unsafe.Add(a, uint32(b)+200))
	pw = *(*int32)(unsafe.Add(a, uint32(b)+204))
	px = *(*int32)(unsafe.Add(a, uint32(b)+208))
	Fn10061(m, bC, pv, pw, px)
	a = m.M
	aY = jo
	goto dM
dW:
	jl = m.G1
	Fn10062(m, jl+8217, 1286, jl+1036)
	a = m.M
	Fn10164(m, bC, b+216, b+220, b+212)
	a = m.M
	jm = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < jm {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = jm + 1
dZ:
	jn = m.G1
	pn = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = pn
	po = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[183])))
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
	pB = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[195])))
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
	jK = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[196])))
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
	jO = Fn10176(m, k, cz)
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
	pK = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = pK
	pL = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[186])))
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
	pD = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[184])))
	V = Fn10043(m, pD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = V
	if V == eg {
		kI = eg
		goto a0
	}
	pE = *(*int32)(unsafe.Add(a, uint32(V)+4))
	pF = m.G32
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
	bE = Fn10046(m, bD, jD, jE, jF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bE
	Fn10029(m, ei)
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
	pM = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = pM
	pN = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[197])))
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
	pP = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[172])))
	pQ = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	pR = m.G33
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
	pT = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[172])))
	pU = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	pV = m.G33
	if pU == pV {
		ag = cB
		goto ef
	}
	ka = Fn10165(m, cB, pT)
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
	pX = *(*int32)(unsafe.Add(a, uint32(pW)+uint32(_consts[195])))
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
	bG = Fn10166(m, b+188, 3, pY+pZ+1, kc<<(uint(kd)%32)>>(uint(ke)%32)+int32(uint32(kc)>>(uint(kf)%32))&kg|(kb<<(uint(kd)%32)>>(uint(ke)%32)+int32(uint32(kb)>>(uint(kf)%32))&kg))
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
	j8 = Fn10165(m, cA, pP)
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
	p0 = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = p0
	p1 = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bG
	ko = 0
	bH = m.Env.PyObject_VectorcallMethod(m, p1, b+176, int32(-2147483645), ko)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bH
	Fn10029(m, km)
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
func Fn12367(m *base.Module, l0 int32) int32 {
	a := m.M
	var an, iX, b, iY, cP, iZ, i0, i1, cQ, cR, bk, V, cS, cT, cU, cV int32
	var cW, cX, bW, i2, i3, i4, i5, bX, cY, bY, cZ, i6, bZ, i7, c0, b0 int32
	var i8, c1, b1, c2, c3, b2, c4, c5, b3, y, aW, c6, c7, b4, i9, ja int32
	var aA, bl, ao, jb, jc, c8, c9, jd, da, db, b5, aX, je, jf, b6, bm int32
	var b7, b8, bn, bo, b9, bp, ca, cb, jg, jh, dc, dd, bq, ji, br, de int32
	var df, jj, dg, dh, jk, O, di, jl, dj, jm, dk, jn, dl, jo, dm, jp int32
	var dn, jq, do, jr, dp, js, dq, dr, ds, cc, dt, jt, ju, jv, du, cd int32
	var jw, dv, z, jx, dw, jy, dx, jz, dy, jA, dz, jB, dA, jC, dB, jD int32
	var dC, jE, dD, jF, dE, jG, dF, jH, dG, bs, jI, jJ, dH, aY, dI, dJ int32
	var dK, dL, jK, jL, dM, jM, jN, jO, jP, dN, ce, jQ, jR, jS, jT, dO int32
	var cf, jU, jV, dP, dQ, jW, jX, dR, jY, dS, jZ, dT, j0, dU, j1, dV int32
	var j2, dW, dX, j3, cg, j4, j5, W, dY, dZ, j6, j7, j8, d0, d1, d2 int32
	var d3, j9, d4, ka, X, kb, d5, aB, d6, kc, kd, ke, d7, d8, ch, d9 int32
	var ea, aZ, eb, kf, kg, aC, kh, ki, aD, ec, kj, kk, kl, ci, cj, km int32
	var kn, ko, ed, ee, ef, eg, bt, kp, kq, kr, bu, ks, kt, ku, kv, eh int32
	var kw, kx, ky, kz, ei, kA, kB, kC, kD, kE, ej, kF, kG, aE, a0, ek int32
	var a1, el, kH, kI, kJ, em, en, kK, kL, Y, ck, kM, eo, kN, ep, kO int32
	var kP, ap, eq, er, kQ, kR, Z, es, kS, et, kT, eu, kU, kV, aq, ev int32
	var ew, aF, ex, ey, ez, eA, eB, kW, kX, aa, kY, eC, kZ, eD, k0, k1 int32
	var ar, eE, eF, aG, eG, eH, eI, eJ, eK, eL, eM, eN, k2, k3, k4, eO int32
	var eP, eQ, k5, k6, k7, aH, eR, eS, eT, k8, k9, la, eU, eV, eW, lb int32
	var lc, ld, aI, eX, eY, eZ, le, lf, lg, e0, e1, e2, lh, li, lj, aJ int32
	var e3, e4, lk, ll, lm, e5, e6, ln, lo, e7, v, e8, e9, P, bv, bw int32
	var cl, fa, fb, as, cm, fc, lp, lq, n, fd, lr, ls, fe, ff, a2, lt int32
	var lu, lv, lw, ab, lx, ly, lz, lA, fg, lB, lC, fh, fi, fj, fk, a3 int32
	var lD, lE, lF, lG, ac, lH, lI, lJ, lK, fl, lL, lM, fm, fn, fo, fp int32
	var lN, lO, at, lP, fq, fr, fs, lQ, lR, lS, ft, fu, fv, fw, fx, fy int32
	var fz, fA, cn, A, lT, lU, aK, fB, fC, lV, lW, lX, fD, fE, lY, lZ int32
	var aL, fF, l1, l2, l3, fG, fH, l4, l5, aM, fI, bx, l6, l7, l8, fJ int32
	var fK, a4, l9, aN, fL, fM, fN, fO, fP, ma, mb, mc, fQ, fR, fS, md int32
	var me, ad, mf, fT, mg, fU, mh, mi, au, fV, fW, mj, mk, aO, ml, mm int32
	var aP, fX, fY, fZ, f0, f1, f2, f3, mn, mo, mp, f4, f5, co, mq, mr int32
	var ae, ms, f6, mt, f7, mu, mv, av, j, by, f8, f9, ga, mw, mx, aQ int32
	var cp, my, mz, aR, gb, gc, gd, ge, cq, gf, mA, mB, mC, gg, gh, w int32
	var Q, gi, mD, gj, mE, gk, mF, gl, mG, gm, mH, gn, mI, gp, gq, mJ int32
	var mK, mL, gr, gs, mM, mN, mO, gt, gu, mP, mQ, mR, gv, gw, mS, mT int32
	var mU, gx, gy, mV, mW, mX, cr, gz, mY, mZ, m0, gA, gB, a5, m1, m2 int32
	var m3, m4, G, a6, m5, bz, m6, m7, gC, m8, m9, af, na, gD, nb, gE int32
	var nc, nd, bA, gF, gG, ne, nf, bB, gH, ng, nh, ni, gI, gJ, a7, nj int32
	var nk, nl, nm, B, cs, nn, bC, no, np, gK, nq, nr, ct, ns, nt, nu int32
	var ag, nv, gL, nw, gM, nx, ny, cu, gN, gO, nz, nA, cv, gP, nB, nC int32
	var nD, gQ, gR, bD, bE, nE, nF, o, nG, nH, nI, nJ, gS, gT, gU, aw int32
	var gV, nK, nL, H, a8, cw, I, gW, gX, nM, nN, nO, gY, gZ, cx, nP int32
	var nQ, ah, nR, g0, nS, g1, nT, nU, ax, g2, g3, nV, nW, aS, nX, nY int32
	var aT, g4, g5, g6, g7, g8, g9, bF, ha, nZ, n0, n1, hb, hc, bG, cy int32
	var n2, n3, n4, n5, a9, n6, n7, n8, n9, C, hd, oa, he, ob, oc, hf int32
	var od, oe, ai, of, hg, og, hh, oh, oi, bH, aU, hi, hj, hk, oj, hl int32
	var ok, ol, cz, om, on, bI, hm, oo, op, oq, hn, ho, ba, or, os, ot int32
	var ou, D, cA, ov, bJ, ow, ox, hp, oy, oz, aj, hq, oA, hr, oB, hs int32
	var oC, oD, bK, ht, hu, hv, hw, hx, oE, bL, oF, oG, cB, oH, oI, bM int32
	var hy, hz, oJ, oK, oL, hA, hB, oM, oN, R, ay, cC, hC, oO, oP, p int32
	var l, cD, oQ, hD, hE, oR, oS, J, k, hF, oT, oU, oV, oW, hG, oX int32
	var oY, oZ, o0, hH, o1, o2, o3, o4, hI, o5, o6, o7, o8, hJ, o9, pa int32
	var pb, pc, hK, pd, pe, pf, pg, cE, ph, pi, pj, pk, bb, pl, pm, pn int32
	var po, S, pp, bc, pq, pr, ps, hL, pt, pu, hM, hN, hO, hP, bd, be int32
	var pv, pw, px, py, x, pz, bN, pA, pB, hQ, pC, pD, ak, pE, hR, pF int32
	var hS, pG, pH, cF, hT, hU, pI, pJ, pK, pL, pM, hV, pN, pO, hW, hX int32
	var hY, hZ, h0, bf, pP, pQ, pR, pS, T, pT, pU, cG, h1, pV, pW, pX int32
	var h2, pY, pZ, h3, h4, h5, h6, p0, p1, az, p2, h7, h8, p3, p4, p5 int32
	var h9, ia, ib, ic, id, ie, ig, ih, aV, ii, ij, p6, p7, p8, ik, il int32
	var im, in, io, ip, cH, cI, iq, K, L, bg, bh, g, h, i, ir, is int32
	var it, N, cJ, cK, iu, iv, iw, ix, iy, iz, p9, qa, qb, cL, iA, iB int32
	var iC, q, E, F, iD, c, d, e, f, iE, bO, bP, bQ, bR, bS, iF int32
	var iG, r, s, t, u, bT, iH, iI, al, bi, am, bj, bU, iJ, iK, iL int32
	var iM, iN, iO, qc, iP, qd, qe, cM, iQ, bV, qf, iR, iS, qg, qh, qi int32
	var qj, U, qk, ql, iT, cN, cO int32
	var iU, iV, iW float64
	_, _, _, _, _, _, _, _, _, _, _, _ = i6, lx, lH, lP, m5, nn, oa, ov, pp, pz, pT, p2
	an = 0
	iX = m.G0
	b = iX - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = an
	iY = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[198])))
	if cP == an {
		goto aW
	}
	if cP == l0 {
		cN = b
		cO = an
		goto s
	}
	iZ = m.G1
	i0 = m.G6
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	m.Env.PyErr_SetString(m, i1, iZ+103967)
	a = m.M
	cN = b
	cO = -1
s:
	m.G0 = cN + 272
	return cO
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cQ {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cQ + 1
aX:
	cR = m.G1
	*(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[198]))) = l0
	bk = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[199]))) = bk
	V = 1
	if bk == 0 {
		q = V
		goto c
	}
	cS = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < cS {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = cS + 1
aY:
	cT = m.G1
	cU = m.Env.PyImport_AddModuleRef(m, cT+21141)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[200]))) = cU
	if cU == 0 {
		q = V
		goto c
	}
	cV = m.G1
	cW = m.Env.PyImport_AddModuleRef(m, cV+68976)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[201]))) = cW
	if cW == 0 {
		q = V
		goto c
	}
	cX = 0
	bW = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[198])))
	i3 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[200])))
	i4 = m.Env.PyObject_SetAttrString(m, i2, bW+88690, i3)
	a = m.M
	if i4 < cX {
		E = cX
		F = V
		goto d
	}
	i5 = m.G7
	bX = *(*int32)(unsafe.Add(a, uint32(i5)))
	if bX&-65536 == 51314688 {
		goto t
	}
	cY = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(bX) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(bX)>>(uint(cY)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	bY = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bY + 43667
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bY + 58180
	cZ = b + 64
	i6 = m.Env.PyOS_snprintf(m, cZ, int32(200), bY+79676, b+cY)
	a = m.M
	bZ = 0
	i7 = m.Env.PyErr_WarnEx(m, bZ, cZ, int32(1))
	a = m.M
	if bZ <= i7 {
		goto t
	}
	c0 = 0
	c = bZ
	d = 1
	e = c0
	f = c0
a:
	iE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if iE == 0 {
		r = c
		s = d
		t = e
		u = f
		goto e
	}
	bO = c
	bP = d
	bQ = e
	bR = f
	bS = iE
aZ:
	iF = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < iF {
		r = bO
		s = bP
		t = bQ
		u = bR
		goto e
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = iG
	if iG != 0 {
		r = bO
		s = bP
		t = bQ
		u = bR
		goto e
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
	r = bO
	s = bP
	t = bQ
	u = bR
e:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bT == 0 {
		al = r
		bi = s
		am = t
		bj = u
		goto l
	}
	iH = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < iH {
		al = r
		bi = s
		am = t
		bj = u
		goto l
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = iI
	if iI != 0 {
		al = r
		bi = s
		am = t
		bj = u
		goto l
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
	al = r
	bi = s
	am = t
	bj = u
l:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bU == 0 {
		goto m
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < iJ {
		goto m
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = iK
	if iK != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
m:
	if al == 0 {
		goto n
	}
	iL = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < iL {
		goto n
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = iM
	if iM != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
n:
	if am == 0 {
		goto o
	}
	iN = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < iN {
		goto o
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = iO
	if iO != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
o:
	qc = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[198])))
	if iP == 0 {
		goto a0
	}
	qd = m.G1
	qe = *(*int32)(unsafe.Add(a, uint32(qd)+uint32(_consts[199])))
	if bj^1|base.B2i32(qe == 0) != 0 {
		bV = iP
		goto a1
	}
	cM = m.G1
	Fn12379(m, cM+43662, bi, cM+2383)
	a = m.M
	iQ = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[198])))
	if iQ == 0 {
		U = b
		goto i
	}
	bV = iQ
a1:
	qf = m.G1
	*(*int32)(unsafe.Add(a, uint32(qf)+uint32(_consts[198]))) = 0
	iR = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < iR {
		U = b
		goto i
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = iS
	if iS != 0 {
		U = b
		goto i
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	U = b
i:
	qk = m.G1
	ql = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[198])))
	if ql != 0 {
		goto a2
	}
	iT = -1
a3:
	cN = U
	cO = iT
	goto s
d:
	iD = 0
	c = E
	d = F
	e = iD
	f = iD
	goto a
c:
	E = 0
	F = q
	goto d
t:
	b0 = 0
	i8 = m.G1
	c1 = m.Env.PyTuple_New(m, b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[202]))) = c1
	if c1 == b0 {
		E = b0
		F = V
		goto d
	}
	b1 = 0
	c2 = m.G1
	c3 = m.Env.PyBytes_FromStringAndSize(m, c2+107542, b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[203]))) = c3
	if c3 == b1 {
		E = b1
		F = V
		goto d
	}
	b2 = 0
	c4 = m.G1
	c5 = m.Env.PyUnicode_FromStringAndSize(m, c4+107542, b2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[204]))) = c5
	if c5 == b2 {
		E = b2
		F = V
		goto d
	}
	b3 = 0
	y = m.Env.PyBytes_FromStringAndSize(m, b3, int32(4740))
	a = m.M
	if y == b3 {
		E = b3
		F = V
		goto d
	}
	aW = y + 16
	c6 = 0
	c7 = c6
	b4 = c6
a4:
	i9 = m.G1
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(i9+698288+b4))))
	aA = c7
	bl = ja | 65280
	ao = b4 + 1
a5:
	if bl&1 == 0 {
		goto a6
	}
	jb = m.G1
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(jb+698288+ao))))
	*(*uint8)(unsafe.Add(a, uint32(aW+aA))) = uint8(jc)
	c8 = 1
	bn = aA + c8
	bo = ao + c8
a7:
	if 4740 <= uint32(bn) {
		goto a8
	}
	if bl&512 == 0 {
		c7 = bn
		b4 = bo
		goto a4
	}
	aA = bn
	bl = int32(uint32(bl) >> 1)
	ao = bo
	goto a5
a8:
	if bo != 3123 {
		goto a9
	}
	b9 = 0
	bp = b9
	ca = b9
	cb = b9
ba:
	jg = m.G1
	jh = int32(*(*uint16)(unsafe.Add(a, uint32(jg+697600+bp))))
	dc = jh & 2047
	dd = 0
	bq = m.Env.PyUnicode_DecodeUTF8(m, aW+ca, dc, dd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bq
	if bq == dd {
		br = bq
		goto u
	}
	if uint32(cb) < 44 {
		br = bq
		goto u
	}
	m.Env.PyUnicode_InternInPlace(m, b+64)
	a = m.M
	ji = *(*int32)(unsafe.Add(a, uint32(b)+64))
	br = ji
u:
	if br != 0 {
		goto bb
	}
	de = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < de {
		goto v
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = df
	if df != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
v:
	E = 0
	F = 1
	goto d
a6:
	c9 = ao + 2
	jd = m.G1
	da = jd + 698288 + ao
	db = int32(*(*int8)(unsafe.Add(a, uint32(da))))
	b5 = db & 255
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(da+1))))
	if db <= -1 {
		goto bc
	}
	b6 = c9
	bm = aX
	b7 = b5
w:
	b8 = bm + 3
	if b8 == 0 {
		goto bd
	}
	base.MemoryCopy(m, aW+aA, aW+(aA-(b7+bm))+-3, b8)
bd:
	bn = b8 + aA
	bo = b6
	goto a7
bc:
	if !(base.I32_extend8_s(aX) < 0) {
		b6 = c9
		bm = aX & 31
		b7 = aX<<2&384 + b5
		goto w
	}
	je = m.G1
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(je+698288+ao+2))))
	b6 = ao + 3
	bm = jf
	b7 = aX<<7&16256 + b5
	goto w
x:
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	E = 0
	F = iC
	goto d
a9:
	p9 = m.G1
	qa = m.G6
	qb = *(*int32)(unsafe.Add(a, uint32(qa)))
	m.Env.PyErr_SetString(m, qb, p9+78180)
	a = m.M
	cL = 1
	iA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < iA {
		E = 0
		F = cL
		goto d
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = iB
	if iB != 0 {
		E = 0
		F = cL
		goto d
	}
	iC = cL
	goto x
be:
	jk = m.G1
	O = aW + dg
	di = m.Env.PyBytes_FromStringAndSize(m, O, int32(684))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[205]))) = di
	if di == 0 {
		goto h
	}
	jl = m.G1
	dj = m.Env.PyBytes_FromStringAndSize(m, O+684, int32(21))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[206]))) = dj
	if dj == 0 {
		goto h
	}
	jm = m.G1
	dk = m.Env.PyBytes_FromStringAndSize(m, O+705, int32(102))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[207]))) = dk
	if dk == 0 {
		goto h
	}
	jn = m.G1
	dl = m.Env.PyBytes_FromStringAndSize(m, O+807, int32(384))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[208]))) = dl
	if dl == 0 {
		goto h
	}
	jo = m.G1
	dm = m.Env.PyBytes_FromStringAndSize(m, O+1191, int32(70))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[209]))) = dm
	if dm == 0 {
		goto h
	}
	jp = m.G1
	dn = m.Env.PyBytes_FromStringAndSize(m, O+1261, int32(406))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[210]))) = dn
	if dn == 0 {
		goto h
	}
	jq = m.G1
	do = m.Env.PyBytes_FromStringAndSize(m, O+1667, int32(132))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[211]))) = do
	if do == 0 {
		goto h
	}
	jr = m.G1
	dp = m.Env.PyBytes_FromStringAndSize(m, O+1799, int32(82))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[212]))) = dp
	if dp == 0 {
		goto h
	}
	js = m.G1
	dq = m.Env.PyBytes_FromStringAndSize(m, O+1881, int32(58))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[213]))) = dq
	if dq == 0 {
		goto h
	}
	dr = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dr {
		goto y
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ds
	if ds != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
y:
	cc = 152
bf:
	dt = 1
	jt = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(jt+1033444+cc)))
	jv = m.Env.PyObject_Hash(m, ju)
	a = m.M
	if jv == -1 {
		q = dt
		goto c
	}
	du = cc + 4
	if du != 864 {
		cc = du
		goto bf
	}
	cd = 0
	jw = m.G1
	dv = m.Env.PyLong_FromLong(m, cd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[214]))) = dv
	if dv == cd {
		E = cd
		F = dt
		goto d
	}
	z = 1
	jx = m.G1
	dw = m.Env.PyLong_FromLong(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[215]))) = dw
	if dw == 0 {
		q = z
		goto c
	}
	jy = m.G1
	dx = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[216]))) = dx
	if dx == 0 {
		q = z
		goto c
	}
	jz = m.G1
	dy = m.Env.PyLong_FromLong(m, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[217]))) = dy
	if dy == 0 {
		q = z
		goto c
	}
	jA = m.G1
	dz = m.Env.PyLong_FromLong(m, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[218]))) = dz
	if dz == 0 {
		q = z
		goto c
	}
	jB = m.G1
	dA = m.Env.PyLong_FromLong(m, int32(10))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[219]))) = dA
	if dA == 0 {
		q = z
		goto c
	}
	jC = m.G1
	dB = m.Env.PyLong_FromLong(m, int32(16))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[220]))) = dB
	if dB == 0 {
		q = z
		goto c
	}
	jD = m.G1
	dC = m.Env.PyLong_FromLong(m, int32(55296))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[221]))) = dC
	if dC == 0 {
		q = z
		goto c
	}
	jE = m.G1
	dD = m.Env.PyLong_FromLong(m, int32(56319))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[222]))) = dD
	if dD == 0 {
		q = z
		goto c
	}
	jF = m.G1
	dE = m.Env.PyLong_FromLong(m, int32(56320))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[223]))) = dE
	if dE == 0 {
		q = z
		goto c
	}
	jG = m.G1
	dF = m.Env.PyLong_FromLong(m, int32(57343))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[224]))) = dF
	if dF == 0 {
		q = z
		goto c
	}
	jH = m.G1
	dG = m.Env.PyLong_FromLong(m, int32(65536))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[225]))) = dG
	if dG == 0 {
		q = z
		goto c
	}
	bs = 0
	jI = m.Env.PyErr_Occurred(m)
	a = m.M
	if jI != 0 {
		N = bs
		goto f
	}
	jJ = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = jJ
	dH = 1
	aY = m.Env.PyTuple_Pack(m, dH, b)
	a = m.M
	if aY == 0 {
		goto bg
	}
	dI = m.G1
	dJ = Fn12368(m, 0, dI+905824, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[226]))) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < dK {
		dM = dJ
		goto bh
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = dL
	if dL != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bi:
	jK = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[226])))
	dM = jL
bh:
	if dM != 0 {
		goto bj
	}
bg:
	jM = m.Env.PyErr_Occurred(m)
	a = m.M
	if jM != 0 {
		cJ = bs
		cK = dH
		goto p
	}
bj:
	jN = m.Env.PyErr_Occurred(m)
	a = m.M
	if jN != 0 {
		N = bs
		goto f
	}
	jO = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[227])))
	if jP == 0 {
		goto z
	}
	dN = 0
	ce = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[198])))
	jR = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[228])))
	jS = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[229])))
	jT = m.Env.PyObject_SetAttr(m, jQ, jR, jS)
	a = m.M
	if dN <= jT {
		goto z
	}
	dO = 1
	c = 0
	d = dO
	e = dN
	f = dO
	goto a
bb:
	jj = m.G1
	*(*int32)(unsafe.Add(a, uint32(jj+1033444+bp+152))) = br
	dg = ca + dc
	dh = cb + 1
	if dh != 169 {
		bp = bp + 4
		ca = dg
		cb = dh
		goto ba
	}
	goto be
h:
	iu = 1
	iv = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < iv {
		iy = 0
		goto bk
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = iw
	ix = 0
	if iw == ix {
		iC = iu
		goto x
	}
	iy = ix
bk:
	iz = 0
	c = iz
	d = iu
	e = iy
	f = iz
	goto a
p:
	c = cJ
	d = cK
	e = 0
	f = 1
	goto a
f:
	cJ = N
	cK = 1
	goto p
z:
	cf = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if cf == 0 {
		N = bs
		goto f
	}
	jU = m.G1
	jV = m.Env.PyDict_GetItemString(m, cf, jU+43667)
	a = m.M
	if jV != 0 {
		goto bl
	}
	dP = 0
	dQ = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[198])))
	jX = m.Env.PyDict_SetItemString(m, cf, dQ+43667, jW)
	a = m.M
	if jX < dP {
		N = dP
		goto f
	}
bl:
	dR = 0
	jY = Fn12369(m)
	a = m.M
	if jY < dR {
		N = dR
		goto f
	}
	dS = 0
	jZ = Fn12370(m)
	a = m.M
	if jZ < dS {
		N = dS
		goto f
	}
	dT = 0
	j0 = Fn12371(m)
	a = m.M
	if j0 < dT {
		N = dT
		goto f
	}
	dU = 0
	j1 = Fn12372(m)
	a = m.M
	if j1 < dU {
		N = dU
		goto f
	}
	dV = 0
	j2 = Fn12373(m)
	a = m.M
	if j2 < dV {
		N = dV
		goto f
	}
	dW = 0
	dX = 1
	j3 = Fn12374(m)
	a = m.M
	if !(dW <= j3) {
		c = dW
		d = 1
		e = 0
		f = dX
		goto a
	}
	cg = 0
	j4 = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[230])))
	W = Fn12375(m, j5, cg, cg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	if W != 0 {
		goto bm
	}
	g = cg
	h = 3
	i = dX
b:
	c = g
	d = h
	e = 0
	f = i
	goto a
A:
	bO = 0
	bP = ir
	bQ = is
	bR = 1
	bS = it
	goto aZ
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = W
	dY = 0
	dZ = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[199])))
	j7 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[230])))
	j8 = m.Env.PyDict_SetItem(m, j6, j7, W)
	a = m.M
	if !(dY <= j8) {
		ir = 3
		is = dY
		it = W
		goto A
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < d0 {
		goto B
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = d1
	if d1 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
B:
	d2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d2
	d3 = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j9
	d4 = 1
	ka = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[232])))
	X = Fn12375(m, ka, b+64, d4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	if X == 0 {
		g = d2
		h = 5
		i = d4
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	kb = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[231])))
	aB = Fn12376(m, X, d5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aB
	if aB == 0 {
		ir = 5
		is = 0
		it = X
		goto A
	}
	d6 = 0
	kc = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[199])))
	ke = m.Env.PyDict_SetItem(m, kd, d5, aB)
	a = m.M
	if !(d6 <= ke) {
		g = d6
		h = 5
		i = 1
		goto b
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < d7 {
		goto C
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = d8
	if d8 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
C:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ch
	d9 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < d9 {
		goto D
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ea
	if ea != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
D:
	aZ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn12377(m, aZ, b+60, b+48, b+44)
	a = m.M
	eb = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = kf
	kg = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[234])))
	aC = Fn12375(m, kg, b+64, 1)
	a = m.M
	if aC == 0 {
		ci = ch
		goto E
	}
	kh = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[233])))
	aD = Fn12376(m, aC, ki)
	a = m.M
	if aD == 0 {
		ci = ch
		goto E
	}
	ec = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[199])))
	kk = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[235])))
	kl = m.Env.PyDict_SetItem(m, kj, kk, aD)
	a = m.M
	if 0 <= kl {
		goto bn
	}
	ci = aD
E:
	Fn12366(m, aC)
	a = m.M
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cj
	Fn12366(m, ci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cj
	km = m.G3
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	ko = Fn12378(m, aZ, kn)
	a = m.M
	if ko != 0 {
		goto bo
	}
	eh = 7
bp:
	kw = *(*int32)(unsafe.Add(a, uint32(b)+60))
	kx = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ky = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn12381(m, aZ, kw, kx, ky)
	a = m.M
	g = cj
	h = eh
	i = 1
	goto b
F:
	ej = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = kF
	kG = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kG
	aE = Fn12382(m, b+64, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aE
	a0 = 1
	ek = 11
	if aE == 0 {
		bg = ek
		bh = a0
		goto k
	}
	a1 = 0
	el = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[199])))
	kI = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[238])))
	kJ = m.Env.PyDict_SetItem(m, kH, kI, aE)
	a = m.M
	if kJ < a1 {
		g = a1
		h = ek
		i = a0
		goto b
	}
	em = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < em {
		goto G
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = en
	if en != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
G:
	kK = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[230])))
	Y = Fn12383(m, kL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Y
	ck = 13
	if Y == 0 {
		g = a1
		h = ck
		i = a0
		goto b
	}
	kM = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[239])))
	kN = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(kN)+72))
	if ep == 0 {
		goto bq
	}
	kO = m.T0[ep].(func(*base.Module, int32, int32) int32)(m, Y, eo)
	a = m.M
	ap = kO
br:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ap
	if ap == 0 {
		g = a1
		h = ck
		i = a0
		goto b
	}
	eq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eq {
		goto H
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = er
	if er != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
H:
	kQ = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[230])))
	Z = Fn12383(m, kR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Z
	es = 0
	if Z == es {
		c = a1
		d = ck
		e = es
		f = a0
		goto a
	}
	kS = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[240])))
	kT = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(kT)+72))
	if eu == 0 {
		goto bs
	}
	kU = m.T0[eu].(func(*base.Module, int32, int32) int32)(m, Z, et)
	a = m.M
	aq = kU
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aq
	if aq == 0 {
		goto I
	}
	ev = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ev {
		goto J
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ew
	if ew != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
J:
	aF = Fn12384(m, ap, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aF
	if aF == 0 {
		goto K
	}
	ex = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ex {
		goto L
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ey
	if ey != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
L:
	ez = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eA {
		goto M
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eB
	if eB != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
M:
	kW = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[230])))
	aa = Fn12383(m, kX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aa
	if aa == 0 {
		iq = ez
		goto N
	}
	kY = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[241])))
	kZ = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(kZ)+72))
	if eD == 0 {
		goto bu
	}
	k0 = m.T0[eD].(func(*base.Module, int32, int32) int32)(m, aa, eC)
	a = m.M
	ar = k0
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ar
	if ar == 0 {
		goto K
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eE {
		goto O
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eF
	if eF != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
O:
	aG = Fn12384(m, aF, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aG
	if aG == 0 {
		goto I
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eG {
		goto P
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eH
	if eH != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
P:
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eJ {
		goto Q
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eK
	if eK != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
Q:
	eL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eL
	eM = 1
	eN = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[199])))
	k3 = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[242])))
	k4 = m.Env.PyDict_SetItem(m, k2, k3, aG)
	a = m.M
	if eL <= k4 {
		goto bw
	}
	g = eI
	h = 13
	i = eM
	goto b
bx:
	kz = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn12366(m, kz)
	a = m.M
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ei
	kA = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn12366(m, kA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ei
	kB = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn12366(m, kB)
	a = m.M
	kC = *(*int32)(unsafe.Add(a, uint32(b)+60))
	kD = *(*int32)(unsafe.Add(a, uint32(b)+48))
	kE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn12381(m, aZ, kC, kD, kE)
	a = m.M
	goto F
bo:
	bu = m.G1
	Fn12379(m, bu+43667, 7, bu+2383)
	a = m.M
	Fn12380(m, aZ, b+56, b+52, b+40)
	a = m.M
	ks = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[199])))
	kt = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[235])))
	ku = m.G5
	kv = m.Env.PyDict_SetItem(m, ks, kt, ku)
	a = m.M
	if 0 <= kv {
		goto bx
	}
	eh = 9
	goto bp
bn:
	ed = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ed {
		goto R
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ee
	if ee != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	ef = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ef {
		goto S
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eg
	if eg != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
S:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bt
	kp = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn12366(m, kp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bt
	kq = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn12366(m, kq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bt
	kr = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn12366(m, kr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bt
	goto F
k:
	g = 0
	h = bg
	i = bh
	goto b
bq:
	kP = m.Env.PyObject_GetAttr(m, Y, eo)
	a = m.M
	ap = kP
	goto br
bs:
	kV = m.Env.PyObject_GetAttr(m, Z, et)
	a = m.M
	aq = kV
	goto bt
g:
	r = 0
	s = K
	t = L
	u = 1
	goto e
N:
	K = 13
	L = iq
	goto g
I:
	iq = 0
	goto N
K:
	g = 0
	h = 13
	i = 1
	goto b
bu:
	k1 = m.Env.PyObject_GetAttr(m, aa, eC)
	a = m.M
	ar = k1
	goto bv
bw:
	eO = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eO {
		goto T
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eP
	if eP != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
T:
	eQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eQ
	k5 = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[243])))
	iU = Fn12385(m, k6)
	a = m.M
	if base.F64_ne(iU, float64(-1)) != 0 {
		goto by
	}
	k7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k7 != 0 {
		g = 0
		h = 15
		i = eM
		goto b
	}
by:
	aH = m.Env.PyFloat_FromDouble(m, iU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aH
	if aH == 0 {
		K = 15
		L = eQ
		goto g
	}
	eR = 0
	eS = 1
	eT = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[199])))
	k9 = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[244])))
	la = m.Env.PyDict_SetItem(m, k8, k9, aH)
	a = m.M
	if !(eR <= la) {
		g = eR
		h = 15
		i = eS
		goto b
	}
	eU = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eU {
		goto U
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eV
	if eV != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
U:
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eW
	lb = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[245])))
	iV = Fn12385(m, lc)
	a = m.M
	if base.F64_ne(iV, float64(-1)) != 0 {
		goto bz
	}
	ld = m.Env.PyErr_Occurred(m)
	a = m.M
	if ld != 0 {
		g = 0
		h = 16
		i = eS
		goto b
	}
bz:
	aI = m.Env.PyFloat_FromDouble(m, iV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aI
	if aI == 0 {
		K = 16
		L = eW
		goto g
	}
	eX = 0
	eY = 1
	eZ = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[199])))
	lf = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[246])))
	lg = m.Env.PyDict_SetItem(m, le, lf, aI)
	a = m.M
	if !(eX <= lg) {
		g = eX
		h = 16
		i = eY
		goto b
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < e0 {
		goto V
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = e1
	if e1 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
V:
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e2
	lh = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[247])))
	iW = Fn12385(m, li)
	a = m.M
	if base.F64_ne(iW, float64(-1)) != 0 {
		goto bA
	}
	lj = m.Env.PyErr_Occurred(m)
	a = m.M
	if lj != 0 {
		g = 0
		h = 17
		i = eY
		goto b
	}
bA:
	aJ = m.Env.PyFloat_FromDouble(m, iW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aJ
	if aJ == 0 {
		K = 17
		L = e2
		goto g
	}
	e3 = 0
	e4 = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[199])))
	ll = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[248])))
	lm = m.Env.PyDict_SetItem(m, lk, ll, aJ)
	a = m.M
	if !(e3 <= lm) {
		g = e3
		h = 17
		i = 1
		goto b
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < e5 {
		goto W
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = e6
	if e6 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
W:
	ln = m.G34
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = lo
	e7 = 1
	v = m.Env.PyTuple_FromArray(m, b+64, e7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	if v == 0 {
		e8 = 0
		r = e8
		s = 20
		t = e8
		u = e7
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	e9 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < e9 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = e9 + 1
bB:
	P = Fn12386(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = P
	bv = 1
	bw = 20
	cl = 0
	if P == 0 {
		c = 0
		d = bw
		e = cl
		f = bv
		goto a
	}
	fa = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fa {
		goto X
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fb
	if fb != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
X:
	as = Fn12387(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = as
	if as == 0 {
		c = 0
		d = bw
		e = cl
		f = bv
		goto a
	}
	cm = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[237])))
	lp = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[249])))
	lq = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[250])))
	n = Fn12388(m, as, P, fc, fc, lp, lq)
	a = m.M
	if n == 0 {
		c = 0
		d = bw
		e = cl
		f = bv
		goto a
	}
	if P == v {
		goto bC
	}
	fd = 0
	lr = m.G1
	ls = m.Env.PyDict_SetItemString(m, n, lr+89022, v)
	a = m.M
	if ls < fd {
		c = n
		d = bw
		e = fd
		f = bv
		goto a
	}
bC:
	fe = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fe {
		goto Y
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ff
	if ff != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Y:
	a2 = m.G1
	lt = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[251])))
	lu = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[249])))
	lv = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[199])))
	lw = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[252])))
	ab = Fn12389(m, a2+905680, lt, lu, lv, lw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	if ab == 0 {
		r = n
		s = 31
		t = 0
		u = 1
		goto e
	}
	lx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	ly = *(*int32)(unsafe.Add(a, uint32(n)+4))
	lz = m.G9
	lA = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[253])))
	if ly != lz {
		goto bD
	}
	lB = m.Env.PyDict_SetItem(m, n, fg, ab)
	a = m.M
	fh = lB
bE:
	fi = 0
	if fi <= fh {
		goto bF
	}
	c = n
	d = 31
	e = fi
	f = 1
	goto a
bD:
	lC = m.Env.PyObject_SetItem(m, n, fg, ab)
	a = m.M
	fh = lC
	goto bE
bF:
	fj = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fj {
		goto Z
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fk
	if fk != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
Z:
	a3 = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[254])))
	lE = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[249])))
	lF = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[199])))
	lG = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[255])))
	ac = Fn12389(m, a3+905696, lD, lE, lF, lG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ac
	if ac == 0 {
		r = n
		s = 42
		t = 0
		u = 1
		goto e
	}
	lH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	lI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	lJ = m.G9
	lK = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[256])))
	if lI != lJ {
		goto bG
	}
	lL = m.Env.PyDict_SetItem(m, n, fl, ac)
	a = m.M
	fm = lL
bH:
	fn = 0
	if fn <= fm {
		goto bI
	}
	c = n
	d = 42
	e = fn
	f = 1
	goto a
bG:
	lM = m.Env.PyObject_SetItem(m, n, fl, ac)
	a = m.M
	fm = lM
	goto bH
bI:
	fo = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fo {
		goto aa
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fp
	if fp != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aa:
	lN = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[237])))
	at = Fn12390(m, as, lO, P, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = at
	if at == 0 {
		r = n
		s = 20
		t = 0
		u = 1
		goto e
	}
	lP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, at)
	a = m.M
	fq = 0
	fr = 1
	fs = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[199])))
	lR = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[237])))
	lS = m.Env.PyDict_SetItem(m, lQ, lR, at)
	a = m.M
	if !(fq <= lS) {
		c = n
		d = 20
		e = fq
		f = fr
		goto a
	}
	ft = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ft {
		goto ab
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fu
	if fu != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	fv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fv {
		goto ac
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fw
	if fw != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ac:
	fx = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fx {
		goto ad
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fy
	if fy != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ad:
	fz = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fz {
		goto ae
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fA
	if fA != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ae:
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cn
	A = m.Env.PyDict_New(m)
	a = m.M
	if A == 0 {
		g = cn
		h = 47
		i = fr
		goto b
	}
	lT = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[248])))
	aK = Fn12383(m, lU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aK
	if aK != 0 {
		goto bJ
	}
	cH = 47
	cI = 0
af:
	r = A
	s = cH
	t = cI
	u = 1
	goto e
bJ:
	fB = 0
	fC = 47
	lV = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[257])))
	lX = m.Env.PyDict_SetItem(m, A, lW, aK)
	a = m.M
	if lX < fB {
		ip = fB
		goto ag
	}
	fD = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fD {
		goto ah
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fE
	if fE != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
ah:
	lY = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[246])))
	aL = Fn12383(m, lZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aL
	if aL != 0 {
		goto bK
	}
	cH = 48
	cI = 0
	goto af
ag:
	c = A
	d = fC
	e = ip
	f = 1
	goto a
bK:
	fF = 0
	l1 = m.G1
	l2 = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[258])))
	l3 = m.Env.PyDict_SetItem(m, A, l2, aL)
	a = m.M
	if l3 < fF {
		ip = fF
		goto ag
	}
	fG = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fG {
		goto ai
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fH
	if fH != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ai:
	l4 = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[244])))
	aM = Fn12383(m, l5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aM
	if aM == 0 {
		cH = 49
		cI = 0
		goto af
	}
	fI = 0
	bx = 1
	l6 = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[244])))
	l8 = m.Env.PyDict_SetItem(m, A, l7, aM)
	a = m.M
	if !(fI <= l8) {
		c = A
		d = fC
		e = fI
		f = bx
		goto a
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fJ {
		goto aj
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fK
	if fK != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aj:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	l9 = m.G10
	aN = Fn12391(m, l9, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aN
	Fn12366(m, a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a4
	fL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fL {
		goto ak
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fM
	if fM != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ak:
	fN = 46
	if aN == 0 {
		g = a4
		h = fN
		i = bx
		goto b
	}
	fO = 0
	fP = m.G1
	ma = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[199])))
	mb = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[259])))
	mc = m.Env.PyDict_SetItem(m, ma, mb, aN)
	a = m.M
	if !(fO <= mc) {
		c = 0
		d = fN
		e = fO
		f = bx
		goto a
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fQ {
		goto al
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fR
	if fR != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
al:
	fS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fS
	md = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[230])))
	ad = Fn12383(m, me)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad
	if ad == 0 {
		g = fS
		h = 53
		i = bx
		goto b
	}
	mf = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[260])))
	mg = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(mg)+72))
	if fU == 0 {
		goto bL
	}
	mh = m.T0[fU].(func(*base.Module, int32, int32) int32)(m, ad, fT)
	a = m.M
	au = mh
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = au
	if au != 0 {
		goto bN
	}
	K = 53
	L = 0
	goto g
bL:
	mi = m.Env.PyObject_GetAttr(m, ad, fT)
	a = m.M
	au = mi
	goto bM
bN:
	fV = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fV {
		goto am
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fW
	if fW != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
am:
	mj = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[242])))
	aO = Fn12383(m, mk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aO
	if aO == 0 {
		g = 0
		h = 53
		i = 1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ml = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mm
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aO
	aP = Fn12391(m, au, b+68, -2147483646)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aP
	fX = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fX {
		goto an
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fY
	if fY != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	fZ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fZ {
		goto ao
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = f0
	if f0 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ao:
	f1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f1
	if aP == 0 {
		K = 53
		L = f1
		goto g
	}
	f2 = 0
	f3 = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[199])))
	mo = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[262])))
	mp = m.Env.PyDict_SetItem(m, mn, mo, aP)
	a = m.M
	if !(f2 <= mp) {
		g = f2
		h = 53
		i = 1
		goto b
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < f4 {
		goto ap
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = f5
	if f5 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
ap:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = co
	mq = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[230])))
	ae = Fn12383(m, mr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae
	if ae == 0 {
		al = co
		bi = 54
		am = 0
		bj = 1
		goto l
	}
	ms = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[260])))
	mt = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	f7 = *(*int32)(unsafe.Add(a, uint32(mt)+72))
	if f7 == 0 {
		goto bO
	}
	mu = m.T0[f7].(func(*base.Module, int32, int32) int32)(m, ae, f6)
	a = m.M
	av = mu
bP:
	j = 1
	by = 54
	f8 = 0
	if av != 0 {
		goto bQ
	}
	c = 0
	d = by
	e = f8
	f = j
	goto a
bO:
	mv = m.Env.PyObject_GetAttr(m, ae, f6)
	a = m.M
	av = mv
	goto bP
bQ:
	f9 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < f9 {
		goto aq
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ga
	if ga != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aq:
	mw = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[242])))
	aQ = Fn12383(m, mx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aQ
	if aQ == 0 {
		c = av
		d = by
		e = f8
		f = j
		goto a
	}
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cp
	my = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mz
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aQ
	aR = Fn12391(m, av, b+68, -2147483646)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aR
	Fn12366(m, cp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cp
	gb = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gb {
		goto ar
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gc
	if gc != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	gd = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gd {
		goto as
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ge
	if ge != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
as:
	if aR == 0 {
		bg = by
		bh = j
		goto k
	}
	cq = 0
	gf = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[199])))
	mB = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[264])))
	mC = m.Env.PyDict_SetItem(m, mA, mB, aR)
	a = m.M
	if mC < cq {
		g = cq
		h = by
		i = j
		goto b
	}
	gg = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < gg {
		goto at
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = gh
	if gh != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
at:
	w = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w
	Q = 56
	if w == 0 {
		g = cq
		h = Q
		i = j
		goto b
	}
	gi = 0
	mD = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[265])))
	mE = m.Env.PyDict_SetItem(m, w, gj, gj)
	a = m.M
	if mE < gi {
		g = gi
		h = Q
		i = j
		goto b
	}
	gk = 0
	mF = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[266])))
	mG = m.Env.PyDict_SetItem(m, w, gl, gl)
	a = m.M
	if mG < gk {
		g = gk
		h = Q
		i = j
		goto b
	}
	gm = 0
	mH = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[267])))
	mI = m.Env.PyDict_SetItem(m, w, gn, gn)
	a = m.M
	if mI < gm {
		g = gm
		h = Q
		i = j
		goto b
	}
	gp = 0
	gq = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[268])))
	mK = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[269])))
	mL = m.Env.PyDict_SetItem(m, w, mJ, mK)
	a = m.M
	if mL < gp {
		g = gp
		h = Q
		i = j
		goto b
	}
	gr = 0
	gs = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[270])))
	mN = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[271])))
	mO = m.Env.PyDict_SetItem(m, w, mM, mN)
	a = m.M
	if mO < gr {
		g = gr
		h = Q
		i = j
		goto b
	}
	gt = 0
	gu = m.G1
	mP = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[272])))
	mQ = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[273])))
	mR = m.Env.PyDict_SetItem(m, w, mP, mQ)
	a = m.M
	if mR < gt {
		g = gt
		h = Q
		i = j
		goto b
	}
	gv = 0
	gw = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[274])))
	mT = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[275])))
	mU = m.Env.PyDict_SetItem(m, w, mS, mT)
	a = m.M
	if mU < gv {
		g = gv
		h = Q
		i = j
		goto b
	}
	gx = 0
	gy = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[276])))
	mW = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[277])))
	mX = m.Env.PyDict_SetItem(m, w, mV, mW)
	a = m.M
	if !(gx <= mX) {
		c = 0
		d = Q
		e = gx
		f = j
		goto a
	}
	cr = 0
	gz = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[199])))
	mZ = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[278])))
	m0 = m.Env.PyDict_SetItem(m, mY, mZ, w)
	a = m.M
	if !(cr <= m0) {
		g = cr
		h = 55
		i = j
		goto b
	}
	gA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gA {
		goto au
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gB
	if gB != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
au:
	a5 = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[279])))
	m2 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[249])))
	m3 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[199])))
	m4 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[280])))
	G = Fn12389(m, a5+905712, m1, m2, m3, m4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = G
	a6 = 60
	if G == 0 {
		g = cr
		h = a6
		i = j
		goto b
	}
	m5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, G)
	a = m.M
	bz = 0
	m6 = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[281])))
	gC = m.Env.PyObject_CallObject(m, m7, bz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+56)) = gC
	if gC == 0 {
		c = 0
		d = a6
		e = bz
		f = j
		goto a
	}
	m8 = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[262])))
	af = Fn12383(m, m9)
	a = m.M
	if af == 0 {
		c = 0
		d = a6
		e = bz
		f = j
		goto a
	}
	na = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[282])))
	nb = *(*int32)(unsafe.Add(a, uint32(af)+4))
	gE = *(*int32)(unsafe.Add(a, uint32(nb)+72))
	if gE == 0 {
		goto bR
	}
	nc = m.T0[gE].(func(*base.Module, int32, int32) int32)(m, af, gD)
	a = m.M
	bA = nc
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bA
	if bA == 0 {
		c = af
		d = a6
		e = bz
		f = j
		goto a
	}
	gF = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gF {
		goto av
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gG
	if gG != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
av:
	ne = *(*int32)(unsafe.Add(a, uint32(G)+56))
	*(*int32)(unsafe.Add(a, uint32(ne)+8)) = bA
	nf = m.G2
	*(*int32)(unsafe.Add(a, uint32(G)+72)) = nf + 7084
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bB
	gH = m.G1
	ng = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[199])))
	nh = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[279])))
	ni = m.Env.PyDict_SetItem(m, ng, nh, G)
	a = m.M
	if ni < bB {
		g = bB
		h = a6
		i = j
		goto b
	}
	gI = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gI {
		goto aw
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gJ
	if gJ != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aw:
	a7 = m.G1
	nj = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[283])))
	nk = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[249])))
	nl = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[199])))
	nm = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[284])))
	B = Fn12389(m, a7+905728, nj, nk, nl, nm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = B
	cs = 70
	if B == 0 {
		g = bB
		h = cs
		i = j
		goto b
	}
	nn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	bC = 0
	no = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[285])))
	gK = m.Env.PyObject_CallObject(m, np, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+56)) = gK
	if gK == bC {
		g = bC
		h = cs
		i = j
		goto b
	}
	nq = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[278])))
	ct = Fn12383(m, nr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ct
	if ct == 0 {
		goto q
	}
	ns = *(*int32)(unsafe.Add(a, uint32(B)+56))
	*(*int32)(unsafe.Add(a, uint32(ns)+8)) = ct
	nt = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[264])))
	ag = Fn12383(m, nu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ag
	if ag == 0 {
		goto q
	}
	nv = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[282])))
	nw = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	gM = *(*int32)(unsafe.Add(a, uint32(nw)+72))
	if gM == 0 {
		goto bT
	}
	nx = m.T0[gM].(func(*base.Module, int32, int32) int32)(m, ag, gL)
	a = m.M
	cu = nx
bU:
	if cu == 0 {
		goto q
	}
	gN = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gN {
		goto ax
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gO
	if gO != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ax:
	nz = *(*int32)(unsafe.Add(a, uint32(B)+56))
	*(*int32)(unsafe.Add(a, uint32(nz)+12)) = cu
	nA = m.G2
	*(*int32)(unsafe.Add(a, uint32(B)+72)) = nA + 7085
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cv
	gP = m.G1
	nB = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[199])))
	nC = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[283])))
	nD = m.Env.PyDict_SetItem(m, nB, nC, B)
	a = m.M
	if cv <= nD {
		goto bV
	}
	c = 0
	d = cs
	e = cv
	f = j
	goto a
bR:
	nd = m.Env.PyObject_GetAttr(m, af, gD)
	a = m.M
	bA = nd
	goto bS
q:
	c = bC
	d = 71
	e = 0
	f = j
	goto a
bT:
	ny = m.Env.PyObject_GetAttr(m, ag, gL)
	a = m.M
	cu = ny
	goto bU
bV:
	gQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gQ {
		goto ay
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gR
	if gR != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ay:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bD
	bE = 131
	nE = m.G1
	nF = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[235])))
	o = Fn12383(m, nF)
	a = m.M
	if o == bD {
		g = bD
		h = bE
		i = j
		goto b
	}
	nG = m.G26
	if o == nG {
		goto az
	}
	nH = m.G14
	if o == nH {
		goto az
	}
	nI = m.G5
	if o != nI {
		goto bW
	}
az:
	nJ = m.G26
	gU = base.B2i32(o == nJ)
bX:
	aw = *(*int32)(unsafe.Add(a, uint32(o)))
	if gU != 0 {
		goto bY
	}
	if 1073741823 < aw {
		goto aA
	}
	gV = aw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gV
	if gV != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aA:
	nK = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[283])))
	H = Fn12383(m, nL)
	a = m.M
	if H == 0 {
		g = bD
		h = bE
		i = j
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(H)))
	if a8 < 1073741824 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = H
	I = H
j:
	gW = 0
	gX = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[199])))
	nN = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[233])))
	nO = m.Env.PyDict_SetItem(m, nM, nN, I)
	a = m.M
	if gW <= nO {
		goto b0
	}
	c = 0
	d = bE
	e = gW
	f = j
	goto a
bW:
	gS = 0
	gT = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if gS <= gT {
		gU = gT
		goto bX
	}
	c = o
	d = bE
	e = gS
	f = j
	goto a
aB:
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
	I = cw
	goto j
bZ:
	*(*int32)(unsafe.Add(a, uint32(H))) = a8 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = H
	if a8 == 1073741823 {
		I = H
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = a8
	if a8 != 0 {
		I = H
		goto j
	}
	cw = H
	goto aB
bY:
	if !(aw < 1073741824) {
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
		I = o
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aw + 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	if aw == 1073741823 {
		I = o
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aw
	if aw == 0 {
		cw = o
		goto aB
	}
	I = o
	goto j
b0:
	gY = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gY {
		goto aC
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gZ
	if gZ != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aC:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cx
	nP = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[230])))
	ah = Fn12383(m, nQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah
	if ah == cx {
		in = cx
		io = j
		goto aD
	}
	nR = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[260])))
	nS = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	g1 = *(*int32)(unsafe.Add(a, uint32(nS)+72))
	if g1 == 0 {
		goto b1
	}
	nT = m.T0[g1].(func(*base.Module, int32, int32) int32)(m, ah, g0)
	a = m.M
	ax = nT
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ax
	if ax != 0 {
		goto b3
	}
	K = 133
	L = 0
	goto g
aD:
	g = in
	h = 133
	i = io
	goto b
b1:
	nU = m.Env.PyObject_GetAttr(m, ah, g0)
	a = m.M
	ax = nU
	goto b2
b3:
	g2 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < g2 {
		goto aE
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = g3
	if g3 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aE:
	nV = m.G1
	nW = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[242])))
	aS = Fn12383(m, nW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aS
	if aS == 0 {
		g = 0
		h = 133
		i = 1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	nX = m.G1
	nY = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = nY
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	aT = Fn12391(m, ax, b+68, -2147483646)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aT
	g4 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < g4 {
		goto aF
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = g5
	if g5 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	g6 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < g6 {
		goto aG
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = g7
	if g7 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aG:
	g8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g8
	if aT == 0 {
		K = 133
		L = g8
		goto g
	}
	g9 = 0
	bF = 1
	ha = m.G1
	nZ = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[199])))
	n0 = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[287])))
	n1 = m.Env.PyDict_SetItem(m, nZ, n0, aT)
	a = m.M
	if n1 < g9 {
		in = g9
		io = bF
		goto aD
	}
	hb = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < hb {
		goto aH
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = hc
	if hc != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aH:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bG
	cy = m.G1
	n2 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[199])))
	n3 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[288])))
	n4 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[289])))
	n5 = m.Env.PyDict_SetItem(m, n2, n3, n4)
	a = m.M
	if !(bG <= n5) {
		g = bG
		h = 134
		i = bF
		goto b
	}
	a9 = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[290])))
	n7 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[249])))
	n8 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[199])))
	n9 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[291])))
	C = Fn12389(m, a9+905744, n6, n7, n8, n9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = C
	hd = 137
	if C == 0 {
		g = bG
		h = hd
		i = bF
		goto b
	}
	oa = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, C)
	a = m.M
	he = 0
	ob = m.G1
	oc = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[285])))
	hf = m.Env.PyObject_CallObject(m, oc, he)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+56)) = hf
	if hf == 0 {
		c = 0
		d = hd
		e = he
		f = bF
		goto a
	}
	od = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[287])))
	ai = Fn12383(m, oe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ai
	if ai == 0 {
		K = 138
		L = 0
		goto g
	}
	of = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[282])))
	og = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	hh = *(*int32)(unsafe.Add(a, uint32(og)+72))
	if hh == 0 {
		goto b4
	}
	oh = m.T0[hh].(func(*base.Module, int32, int32) int32)(m, ai, hg)
	a = m.M
	bH = oh
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bH
	aU = 1
	hi = 138
	if bH == 0 {
		bg = hi
		bh = aU
		goto k
	}
	hj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hj {
		goto aI
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hk
	if hk != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aI:
	oj = *(*int32)(unsafe.Add(a, uint32(C)+56))
	*(*int32)(unsafe.Add(a, uint32(oj)+8)) = bH
	hl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hl
	ok = m.G1
	ol = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[288])))
	cz = Fn12383(m, ol)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cz
	if cz != 0 {
		goto b6
	}
	c = 0
	d = hi
	e = hl
	f = aU
	goto a
b4:
	oi = m.Env.PyObject_GetAttr(m, ai, hg)
	a = m.M
	bH = oi
	goto b5
b6:
	om = *(*int32)(unsafe.Add(a, uint32(C)+56))
	*(*int32)(unsafe.Add(a, uint32(om)+12)) = cz
	on = m.G2
	*(*int32)(unsafe.Add(a, uint32(C)+72)) = on + 7086
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bI
	hm = m.G1
	oo = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[199])))
	op = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[290])))
	oq = m.Env.PyDict_SetItem(m, oo, op, C)
	a = m.M
	if !(bI <= oq) {
		c = bI
		d = 137
		e = 0
		f = aU
		goto a
	}
	hn = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hn {
		goto aJ
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ho
	if ho != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aJ:
	ba = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[292])))
	os = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[249])))
	ot = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[199])))
	ou = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[293])))
	D = Fn12389(m, ba+905760, or, os, ot, ou)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = D
	cA = 221
	if D == 0 {
		g = bI
		h = cA
		i = aU
		goto b
	}
	ov = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	bJ = 0
	ow = m.G1
	ox = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[285])))
	hp = m.Env.PyObject_CallObject(m, ox, bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+56)) = hp
	if hp == bJ {
		g = bJ
		h = cA
		i = aU
		goto b
	}
	oy = m.G1
	oz = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[287])))
	aj = Fn12383(m, oz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aj
	hq = 0
	if aj == hq {
		c = bJ
		d = cA
		e = hq
		f = aU
		goto a
	}
	oA = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[282])))
	oB = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	hs = *(*int32)(unsafe.Add(a, uint32(oB)+72))
	if hs == 0 {
		goto b7
	}
	oC = m.T0[hs].(func(*base.Module, int32, int32) int32)(m, aj, hr)
	a = m.M
	bK = oC
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bK
	ht = 221
	hu = 1
	if bK != 0 {
		goto b9
	}
	hv = 0
	r = hv
	s = ht
	t = hv
	u = hu
	goto e
b7:
	oD = m.Env.PyObject_GetAttr(m, aj, hr)
	a = m.M
	bK = oD
	goto b8
b9:
	hw = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hw {
		goto aK
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hx
	if hx != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aK:
	oE = *(*int32)(unsafe.Add(a, uint32(D)+56))
	*(*int32)(unsafe.Add(a, uint32(oE)+8)) = bK
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bL
	oF = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[288])))
	cB = Fn12383(m, oG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cB
	if cB == bL {
		r = bL
		s = ht
		t = bL
		u = hu
		goto e
	}
	oH = *(*int32)(unsafe.Add(a, uint32(D)+56))
	*(*int32)(unsafe.Add(a, uint32(oH)+12)) = cB
	oI = m.G2
	*(*int32)(unsafe.Add(a, uint32(D)+72)) = oI + 7087
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bM
	hy = 1
	hz = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[199])))
	oK = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[292])))
	oL = m.Env.PyDict_SetItem(m, oJ, oK, D)
	a = m.M
	if !(bM <= oL) {
		g = bM
		h = 221
		i = hy
		goto b
	}
	hA = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hA {
		goto aL
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hB
	if hB != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aL:
	oM = m.G1
	oN = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[294])))
	R = Fn12386(m, oN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = R
	if R == 0 {
		g = bM
		h = 266
		i = hy
		goto b
	}
	ay = Fn12387(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ay
	if ay == 0 {
		K = 266
		L = 0
		goto g
	}
	cC = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[236])))
	oO = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[249])))
	oP = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[295])))
	p = Fn12388(m, ay, R, hC, hC, oO, oP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	l = 1
	cD = 0
	if p == cD {
		im = cD
		goto aM
	}
	oQ = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[294])))
	if R == hD {
		goto aN
	}
	hE = 0
	oR = m.G1
	oS = m.Env.PyDict_SetItemString(m, p, oR+89022, hD)
	a = m.M
	if hE <= oS {
		goto aN
	}
	c = 0
	d = 266
	e = hE
	f = l
	goto a
aM:
	c = im
	d = 266
	e = 0
	f = l
	goto a
aN:
	J = 296
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		g = cD
		h = J
		i = l
		goto b
	}
	hF = 0
	oT = m.G1
	oU = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[296])))
	oV = m.G5
	oW = m.Env.PyDict_SetItem(m, k, oU, oV)
	a = m.M
	if !(hF <= oW) {
		c = k
		d = J
		e = hF
		f = l
		goto a
	}
	hG = 0
	oX = m.G1
	oY = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[297])))
	oZ = m.G5
	o0 = m.Env.PyDict_SetItem(m, k, oY, oZ)
	a = m.M
	if !(hG <= o0) {
		c = k
		d = J
		e = hG
		f = l
		goto a
	}
	hH = 0
	o1 = m.G1
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[298])))
	o3 = m.G5
	o4 = m.Env.PyDict_SetItem(m, k, o2, o3)
	a = m.M
	if !(hH <= o4) {
		c = k
		d = J
		e = hH
		f = l
		goto a
	}
	hI = 0
	o5 = m.G1
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[299])))
	o7 = m.G5
	o8 = m.Env.PyDict_SetItem(m, k, o6, o7)
	a = m.M
	if !(hI <= o8) {
		c = k
		d = J
		e = hI
		f = l
		goto a
	}
	hJ = 0
	o9 = m.G1
	pa = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[300])))
	pb = m.G26
	pc = m.Env.PyDict_SetItem(m, k, pa, pb)
	a = m.M
	if !(hJ <= pc) {
		c = k
		d = J
		e = hJ
		f = l
		goto a
	}
	hK = 0
	pd = m.G1
	pe = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[301])))
	pf = m.G5
	pg = m.Env.PyDict_SetItem(m, k, pe, pf)
	a = m.M
	if !(hK <= pg) {
		c = k
		d = J
		e = hK
		f = l
		goto a
	}
	cE = 0
	ph = m.G1
	pi = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[302])))
	pj = m.G5
	pk = m.Env.PyDict_SetItem(m, k, pi, pj)
	a = m.M
	if !(cE <= pk) {
		c = k
		d = J
		e = cE
		f = l
		goto a
	}
	bb = m.G1
	pl = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[303])))
	pm = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[249])))
	pn = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[199])))
	po = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[304])))
	S = Fn12389(m, bb+905776, pl, pm, pn, po)
	a = m.M
	if S == 0 {
		c = k
		d = J
		e = cE
		f = l
		goto a
	}
	pp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+68)) = k
	bc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bc {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bc + 1
	if bc == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bc
	if bc != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	pq = *(*int32)(unsafe.Add(a, uint32(p)+4))
	pr = m.G9
	ps = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[253])))
	if pq != pr {
		goto ca
	}
	pt = m.Env.PyDict_SetItem(m, p, hL, S)
	a = m.M
	hM = pt
cb:
	hN = 0
	if hN <= hM {
		goto cc
	}
	c = hN
	d = J
	e = S
	f = l
	goto a
ca:
	pu = m.Env.PyObject_SetItem(m, p, hL, S)
	a = m.M
	hM = pu
	goto cb
cc:
	hO = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hO {
		goto aO
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = hP
	if hP != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aO:
	bd = 353
	be = m.G1
	pv = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[305])))
	pw = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[249])))
	px = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[199])))
	py = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[306])))
	x = Fn12389(m, be+905792, pv, pw, px, py)
	a = m.M
	if x == 0 {
		bg = bd
		bh = l
		goto k
	}
	pz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, x)
	a = m.M
	bN = 0
	pA = m.G1
	pB = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[281])))
	hQ = m.Env.PyObject_CallObject(m, pB, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+56)) = hQ
	if hQ == bN {
		c = bN
		d = bd
		e = x
		f = l
		goto a
	}
	pC = m.G1
	pD = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[287])))
	ak = Fn12383(m, pD)
	a = m.M
	if ak == 0 {
		c = bN
		d = bd
		e = x
		f = l
		goto a
	}
	pE = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[282])))
	pF = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	hS = *(*int32)(unsafe.Add(a, uint32(pF)+72))
	if hS == 0 {
		goto cd
	}
	pG = m.T0[hS].(func(*base.Module, int32, int32) int32)(m, ak, hR)
	a = m.M
	cF = pG
ce:
	if cF != 0 {
		goto cf
	}
	c = ak
	d = bd
	e = x
	f = l
	goto a
cd:
	pH = m.Env.PyObject_GetAttr(m, ak, hR)
	a = m.M
	cF = pH
	goto ce
cf:
	hT = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hT {
		goto aP
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hU
	if hU != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aP:
	pI = *(*int32)(unsafe.Add(a, uint32(x)+56))
	*(*int32)(unsafe.Add(a, uint32(pI)+8)) = cF
	pJ = m.G2
	*(*int32)(unsafe.Add(a, uint32(x)+72)) = pJ + 7088
	pK = *(*int32)(unsafe.Add(a, uint32(p)+4))
	pL = m.G9
	pM = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[307])))
	if pK != pL {
		goto cg
	}
	pN = m.Env.PyDict_SetItem(m, p, hV, x)
	a = m.M
	hW = pN
ch:
	hX = 0
	if hW < hX {
		c = hX
		d = bd
		e = x
		f = l
		goto a
	}
	hY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hY {
		goto aQ
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hZ
	if hZ != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aQ:
	h0 = 364
	bf = m.G1
	pP = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[308])))
	pQ = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[249])))
	pR = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[199])))
	pS = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[309])))
	T = Fn12389(m, bf+905808, pP, pQ, pR, pS)
	a = m.M
	if T == 0 {
		bg = h0
		bh = l
		goto k
	}
	pT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, T)
	a = m.M
	pU = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(pU)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(T)+64)) = cG
	h1 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < h1 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = h1 + 1
ci:
	pV = *(*int32)(unsafe.Add(a, uint32(p)+4))
	pW = m.G9
	pX = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(pX)+uint32(_consts[311])))
	if pV != pW {
		goto cj
	}
	pY = m.Env.PyDict_SetItem(m, p, h2, T)
	a = m.M
	h3 = pY
ck:
	h4 = 0
	if h3 < h4 {
		c = h4
		d = h0
		e = T
		f = l
		goto a
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < h5 {
		goto aR
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = h6
	if h6 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aR:
	p0 = m.G1
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[236])))
	az = Fn12390(m, ay, p1, R, p)
	a = m.M
	if az != 0 {
		goto cl
	}
	im = 0
	goto aM
cg:
	pO = m.Env.PyObject_SetItem(m, p, hV, x)
	a = m.M
	hW = pO
	goto ch
cj:
	pZ = m.Env.PyObject_SetItem(m, p, h2, T)
	a = m.M
	h3 = pZ
	goto ck
cl:
	p2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, az)
	a = m.M
	h7 = 0
	h8 = m.G1
	p3 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[199])))
	p4 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[236])))
	p5 = m.Env.PyDict_SetItem(m, p3, p4, az)
	a = m.M
	if !(h7 <= p5) {
		c = h7
		d = 266
		e = az
		f = l
		goto a
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < h9 {
		goto aS
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ia
	if ia != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aS:
	ib = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ib {
		goto aT
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ic
	if ic != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	id = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < id {
		goto aU
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ie
	if ie != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	ig = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ig {
		goto aV
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ih
	if ih != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aV:
	aV = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aV
	if aV == 0 {
		cJ = 0
		cK = 1
		goto p
	}
	ii = 0
	ij = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[199])))
	p7 = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[312])))
	p8 = m.Env.PyDict_SetItem(m, p6, p7, aV)
	a = m.M
	if p8 < ii {
		N = ii
		goto f
	}
	ik = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ik {
		U = b
		goto i
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = il
	if il != 0 {
		U = b
		goto i
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	U = b
	goto i
a0:
	qg = m.Env.PyErr_Occurred(m)
	a = m.M
	if qg != 0 {
		U = b
		goto i
	}
	qh = m.G1
	qi = m.G3
	qj = *(*int32)(unsafe.Add(a, uint32(qi)))
	m.Env.PyErr_SetString(m, qj, qh+43662)
	a = m.M
	U = b
	goto i
a2:
	iT = 0
	goto a3
}
