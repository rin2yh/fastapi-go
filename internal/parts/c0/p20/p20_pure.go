//go:build !arm64 && !amd64

package p20

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p19"
	"unsafe"
)

func Fn613(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, c, i, d, j, k, e, l, n, o, p, f, q, r, s, g int32
	var t, b int32
	var u float64
	h = m.G31
	if l0 == l1 {
		b = h
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = m.G36
	if c != i {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l2 != 0 {
		goto c
	}
	j = m.G30
	k = m.G31
	if d&1 != 0 {
		goto d
	}
	e = j
e:
	return e
a:
	return b
b:
	q = m.G35
	if c != q {
		goto f
	}
	u = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	r = m.G30
	s = m.G31
	if base.F64_eq(u, base.F64_convert_i32_u(l2)) != 0 {
		goto g
	}
	g = r
h:
	return g
c:
	l = m.G30
	if d&-6 != 8 {
		b = l
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = m.G30
	p = m.G31
	if n == 1 {
		goto i
	}
	f = o
j:
	return f
d:
	e = k
	goto e
i:
	f = p
	goto j
f:
	t = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	b = t
	goto a
g:
	g = s
	goto h
}
func Fn6795(m *base.Module, l0 int32) int32 {
	a := m.M
	var qK, b, qL, fK, qM, qN, qO, fL, fM, dZ, eA, fN, fO, fP, fQ, fR int32
	var fS, eB, qP, qQ, qR, qS, eC, fT, eD, fU, qT, fV, eE, qU, fW, qV int32
	var fX, fY, fZ, f0, f1, f2, f3, eF, ad, cD, f4, f5, eG, qW, qX, b0 int32
	var d0, bx, qY, qZ, f6, f7, q0, f8, f9, eH, cE, q1, q2, eI, d1, eJ int32
	var eK, d2, d3, eL, eM, d4, eN, q3, q4, ga, gb, d5, q5, d6, gc, gd int32
	var q6, ge, gf, eO, d7, gg, q7, gh, gi, eP, eQ, gj, gk, gl, gm, gn int32
	var eR, gp, q8, q9, ra, gq, cF, rb, gr, eS, rc, gs, rd, gt, re, gu int32
	var cG, gv, gw, gx, gy, rf, rg, eT, rh, ri, rj, gz, gA, gB, gC, gD int32
	var gE, gF, rk, rl, rm, rn, eU, ro, gG, rp, rq, rr, eV, rs, rt, ru int32
	var rv, eW, rw, rx, gH, ry, rz, rA, rB, rC, rD, rE, rF, rG, rH, rI int32
	var rJ, rK, n, rL, eX, rM, rN, rO, rP, rQ, rR, d8, b1, gI, gJ, rS int32
	var rT, rU, gK, gL, gM, rV, eY, rW, by, gN, rX, gO, b2, gP, rY, rZ int32
	var r0, gQ, gR, gS, gT, cH, r1, r2, r3, gU, b3, d9, r4, r5, eZ, gV int32
	var b4, r6, r7, r8, gW, gX, gY, gZ, g0, g1, r9, e0, sa, bz, g2, sb int32
	var g3, b5, g4, sc, sd, se, g5, g6, g7, g8, g9, sf, e1, sg, bA, ha int32
	var sh, hb, b6, hc, si, sj, sk, hd, he, hf, hg, aK, sl, sm, sn, so int32
	var sp, sq, sr, ss, st, su, hh, b7, aS, sv, sw, sx, sy, sz, sA, sB int32
	var sC, sD, e2, hi, b8, sE, sF, sG, hj, hk, hl, hm, hn, ho, sH, e3 int32
	var sI, bB, hp, sJ, hq, b9, hr, sK, sL, sM, hs, ht, hu, hv, e4, sN int32
	var sO, hw, sP, bC, hx, sQ, hy, ca, hz, sR, sS, sT, hA, hB, hC, hD int32
	var e5, sU, sV, hE, sW, bD, hF, sX, hG, cb, hH, sY, sZ, s0, hI, hJ int32
	var hK, hL, ea, s1, s2, s3, s4, aL, hM, hN, eb, hO, cc, hP, s5, s6 int32
	var s7, hQ, hR, cd, hS, s8, s9, ta, hT, hU, hV, hW, hX, tb, tc, cI int32
	var td, te, ce, hY, hZ, h0, h1, tf, tg, th, h2, h3, h4, ti, tj, cJ int32
	var tk, tl, cf, h5, h6, h7, h8, tm, tn, to, h9, ia, ib, tp, tq, cK int32
	var tr, ts, cg, ic, id, ie, ig, tt, tu, tv, ih, ii, ij, tw, tx, cL int32
	var ty, tz, ch, ik, il, im, in, tA, tB, tC, io, ip, iq, e6, tD, ir int32
	var tE, bE, is, tF, tG, it, tH, bF, tI, iu, iv, tJ, tK, tL, iw, ix int32
	var iy, iz, iA, tM, tN, cM, ci, iB, iC, ec, iD, tO, tP, tQ, iE, iF int32
	var tR, tS, cj, iG, Q, iH, iI, iJ, I, e7, iK, iL, Y, aM, iM, iN int32
	var tT, J, e8, iO, tU, tV, iP, iQ, R, iR, iS, tW, tX, tY, iT, iU int32
	var tZ, t0, t1, iV, iW, t2, t3, t4, iX, iY, t5, t6, t7, iZ, i0, t8 int32
	var t9, ua, ub, uc, ud, i1, ue, uf, i2, i3, i4, i5, ug, uh, bG, ui int32
	var i6, i7, uj, uk, ul, i8, i9, ja, jb, jc, jd, je, jf, um, un, ck int32
	var S, jg, jh, ji, jj, ed, K, ee, jk, jl, jm, Z, jn, jo, uo, T int32
	var jp, up, uq, jq, jr, aa, js, cN, jt, ur, us, ut, ju, jv, uu, uv int32
	var uw, jw, jx, ux, uy, uz, jy, jz, uA, uB, uC, uD, uE, uF, jA, uG int32
	var uH, jB, jC, jD, jE, uI, uJ, bH, uK, jF, jG, uL, uM, uN, jH, jI int32
	var jJ, jK, jL, jM, jN, jO, uO, uP, bI, uQ, uR, cl, cm, jP, jQ, jR int32
	var jS, U, jT, jU, jV, e9, s, jW, jX, jY, u, jZ, j0, j1, uS, q int32
	var j2, uT, uU, j3, j4, cO, ax, j5, j6, uV, uW, uX, j7, j8, uY, uZ int32
	var u0, j9, cP, u1, u2, u3, u4, aT, u5, cQ, u6, u7, u8, ka, u9, va int32
	var kb, kc, kd, ke, ef, aU, kf, kg, vb, vc, vd, kh, cR, ve, vf, vg int32
	var vh, aV, vi, cS, vj, vk, vl, ki, vm, vn, kj, kk, kl, km, eg, aW int32
	var kn, ko, vo, vp, vq, kp, cT, vr, vs, vt, vu, aX, vv, cU, vw, vx int32
	var vy, kq, vz, vA, kr, ks, kt, ku, eh, aY, kv, kw, vB, vC, vD, kx int32
	var cV, vE, vF, vG, vH, aZ, vI, cW, vJ, vK, vL, ky, vM, vN, kz, kA int32
	var kB, kC, cn, ai, kD, kE, vO, vP, vQ, kF, kG, vR, vS, vT, fa, kH int32
	var vU, vV, vW, cX, vX, vY, vZ, v0, a0, v1, cY, v2, v3, v4, kI, v5 int32
	var v6, kJ, kK, kL, kM, kN, v7, v8, bJ, v9, kO, kP, wa, wb, wc, kQ int32
	var kR, kS, kT, kU, kV, kW, kX, wd, we, a1, wf, wg, bK, wh, wi, co int32
	var kY, cp, kZ, k0, k1, k2, cq, k3, k4, k5, k6, k7, k8, V, ei, k9 int32
	var la, lb, r, fb, lc, ld, t, ej, le, lf, wj, o, lg, wk, wl, lh int32
	var li, ao, lj, lk, wm, wn, wo, ll, lm, wp, wq, wr, ln, lo, ws, wt int32
	var wu, lp, lq, wv, ww, wx, lr, ls, wy, wz, wA, fc, cZ, wB, wC, wD int32
	var wE, a2, wF, c0, wG, wH, wI, lt, wJ, wK, lu, lv, lw, lx, bg, ly int32
	var lz, wL, wM, wN, fd, c1, wO, wP, wQ, wR, a3, wS, c2, wT, wU, wV int32
	var lA, wW, wX, lB, lC, lD, lE, bh, lF, lG, wY, wZ, w0, fe, c3, w1 int32
	var w2, w3, w4, a4, w5, c4, w6, w7, w8, lH, w9, xa, lI, lJ, lK, lL int32
	var bi, lM, lN, xb, xc, xd, ff, c5, xe, xf, xg, xh, a5, xi, c6, xj int32
	var xk, xl, lO, xm, xn, lP, lQ, lR, lS, aN, lT, lU, xo, xp, xq, lV int32
	var lW, xr, xs, xt, fg, lX, xu, xv, xw, c7, xx, xy, xz, xA, a6, xB int32
	var c8, xC, xD, xE, lY, xF, xG, lZ, l1, l2, l3, aO, l4, l5, xH, xI int32
	var xJ, l6, l7, xK, xL, xM, l8, l9, xN, xO, xP, fh, c9, xQ, xR, xS int32
	var xT, aP, xU, xV, fi, ma, da, xW, xX, xY, mb, xZ, x0, mc, md, me int32
	var mf, mg, x1, x2, bj, mh, x3, x4, x5, db, mi, cr, mj, mk, ml, x6 int32
	var x7, x8, mm, mn, mo, mp, mq, mr, ms, mt, mu, mv, mw, fj, x9, mx int32
	var ya, p, ab, my, dc, mz, yb, yc, yd, mA, mB, ye, yf, yg, mC, mD int32
	var yh, yi, yj, mE, mF, yk, yl, ym, fk, dd, yn, yo, yp, yq, a7, yr int32
	var de, ys, yt, yu, mG, yv, yw, mH, mI, mJ, mK, mL, yx, yy, a8, ay int32
	var mM, fl, mN, yz, yA, yB, mO, mP, yC, yD, yE, mQ, df, yF, yG, yH int32
	var yI, bL, yJ, dg, bM, mR, mS, mT, mU, yK, yL, yM, mV, yN, yO, mW int32
	var mX, mY, mZ, m0, m1, yP, yQ, bN, a9, m2, m3, yR, yS, yT, m4, m5 int32
	var yU, yV, yW, fm, dh, yX, yY, yZ, y0, bO, y1, di, bP, m6, m7, m8 int32
	var m9, y2, y3, y4, na, y5, y6, nb, nc, nd, ne, az, nf, fn, ng, y7 int32
	var y8, y9, nh, ni, za, zb, zc, nj, dj, zd, ze, zf, zg, ba, zh, dk int32
	var zi, zj, zk, nk, zl, zm, nl, nm, nn, no, np, zn, zo, nq, zp, bQ int32
	var zq, nr, ns, zr, zs, zt, nt, nu, nv, nw, zu, zv, bb, aA, nx, fo int32
	var ny, zw, zx, zy, nz, nA, zz, zA, zB, fp, dl, zC, zD, zE, zF, bR int32
	var zG, dm, cs, nB, nC, nD, nE, nF, nG, zH, zI, zJ, nH, nI, zK, zL int32
	var bc, ek, aB, nJ, zM, zN, zO, nK, zP, zQ, zR, dn, zS, zT, zU, zV int32
	var bS, zW, do, ct, nL, nM, nN, nO, nP, nQ, zX, zY, zZ, nR, nS, aC int32
	var nT, fq, nU, z0, z1, z2, nV, nW, z3, z4, z5, dp, nX, z6, z7, z8 int32
	var z9, bk, Aa, dq, nY, nZ, Ab, Ac, Ad, n0, n1, Ae, Af, ap, bT, W int32
	var n2, Ag, Ah, Ai, Aj, n3, Ak, Al, Am, An, n4, Ao, Ap, Aq, Ar, fr int32
	var As, At, Au, Av, aj, n5, n6, Aw, Ax, Ay, n7, n8, Az, AA, AB, n9 int32
	var oa, AC, AD, AE, ob, oc, AF, AG, AH, od, oe, AI, AJ, AK, fs, dr int32
	var AL, AM, AN, AO, bl, AP, of, og, oh, oi, oj, ok, cu, ol, om, on int32
	var oo, op, oq, AQ, AR, AS, or, os, AT, AU, bd, el, aD, ot, ou, AV int32
	var AW, AX, ov, ow, AY, AZ, A0, ft, ds, A1, A2, A3, A4, bU, A5, dt int32
	var cv, ox, oy, oz, oA, oB, oC, A6, A7, A8, oD, oE, A9, Ba, bV, be int32
	var oF, oG, Bb, Bc, Bd, oH, oI, Be, Bf, Bg, fu, du, Bh, Bi, Bj, Bk int32
	var bW, Bl, dv, cw, oJ, oK, oL, oM, oN, oO, Bm, Bn, Bo, oP, oQ, A int32
	var aq, oR, Bp, Bq, Br, Bs, Bt, Bu, Bv, Bw, Bx, By, Bz, BA, BB, BC int32
	var BD, H, oS, BE, BF, BG, oT, BH, BI, BJ, oU, BK, BL, BM, oV, BN int32
	var BO, BP, oW, BQ, BR, BS, oX, BT, BU, BV, dw, BW, BX, BY, BZ, aQ int32
	var B0, B1, fv, oY, oZ, o0, o1, o2, o3, o4, o5, o6, B2, B3, B4, o7 int32
	var o8, B5, B6, aE, ac, o9, dx, pa, B7, B8, B9, pb, pc, Ca, Cb, Cc int32
	var pd, pe, Cd, Ce, Cf, fw, pf, Cg, Ch, Ci, dy, Cj, Ck, Cl, Cm, bX int32
	var Cn, dz, cx, pg, ph, pi, pj, pk, pl, Co, Cp, Cq, pm, pn, Cr, Cs int32
	var bY, po, aR, pp, pq, Ct, Cu, Cv, pr, ps, Cw, Cx, Cy, fx, pt, Cz int32
	var CA, CB, dA, CC, CD, CE, CF, bZ, CG, dB, cy, pu, pv, pw, px, py int32
	var pz, CH, CI, CJ, pA, pB, X, pC, dC, pD, CK, CL, CM, pE, pF, CN int32
	var CO, CP, pG, pH, CQ, CR, CS, fy, pI, CT, CU, CV, dD, CW, CX, CY int32
	var CZ, ak, C0, em, C1, C2, pJ, pK, C3, C4, pL, C5, C6, dE, pM, pN int32
	var C7, C8, C9, pO, pP, cz, pQ, pR, Da, Db, Dc, pS, pT, en, pU, fz int32
	var pV, cA, pW, pX, pY, bm, bn, pZ, fA, p0, eo, ep, p1, p2, p3, cB int32
	var ae, af, ag, ah, p4, p5, cC, bo, bp, bq, br, bs, p6, p7, p8, p9 int32
	var qa, L, N, O, P, qb, qc, qd, qe, qf, qg, qh, fB, fC, fD, fE int32
	var dF, dG, bt, bu, bv, bw, qi, qj, qk, ql, qm, qn, al, am, an, qo int32
	var eq, er, es, et, eu, qp, g, h, f, i, j, k, l, qq, qr, ar int32
	var as, at, au, av, aw, qs, qt, dH, dI, dJ, dK, dL, aF, aG, aH, aI int32
	var aJ, qu, qv, dM, dN, dO, dP, B, C, D, E, F, G, qw, qx, dQ int32
	var dR, dS, dT, dU, v, w, x, y, z, qy, qz, dV, dW, dX, dY, ev int32
	var ew, ex, ey, qA, qB, qC, Dd, De, Df, fF, fG, qD, qE, d, c, e int32
	var Dg, qF, Dh, Di, fH, qG, ez, Dj, qH, qI, Dk, Dl, Dm, Dn, bf, Do int32
	var Dp, qJ, fI, fJ int32
	var Dq, Dr, Ds, Dt int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = qT, tI, ui, uK, u5, vi, vv, vI, v1, v9, wF, wS, w5, xi, xB, xU
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = x3, yr, yJ, y1, zh, zq, zG, zW, Aa, AP, A5, Bl, B0, Cn, CG, C0
	qK = m.G0
	b = qK - 256
	m.G0 = b
	qL = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(qL)+uint32(_consts[0])))
	if fK == 0 {
		goto cw
	}
	if fK != l0 {
		goto cx
	}
	fI = 0
	fJ = b
aa:
	m.G0 = fJ + 256
	return fI
cw:
	fL = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fL {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fL + 1
cy:
	fM = m.G1
	*(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[0]))) = l0
	dZ = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[1]))) = dZ
	eA = 0
	if dZ != 0 {
		goto cz
	}
	d = eA
	c = b
	e = 1
a:
	Dg = m.G1
	qF = *(*int32)(unsafe.Add(a, uint32(Dg)+uint32(_consts[0])))
	if qF == 0 {
		goto cA
	}
	Dh = m.G1
	Di = *(*int32)(unsafe.Add(a, uint32(Dh)+uint32(_consts[1])))
	if d^1|base.B2i32(Di == 0) != 0 {
		ez = qF
		goto cB
	}
	fH = m.G1
	Fn6820(m, fH+25954, e, fH+1532)
	a = m.M
	qG = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[0])))
	if qG == 0 {
		bf = c
		goto j
	}
	ez = qG
cB:
	Dj = m.G1
	*(*int32)(unsafe.Add(a, uint32(Dj)+uint32(_consts[0]))) = 0
	qH = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < qH {
		bf = c
		goto j
	}
	qI = qH + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = qI
	if qI != 0 {
		bf = c
		goto j
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
	bf = c
j:
	Do = m.G1
	Dp = *(*int32)(unsafe.Add(a, uint32(Do)+uint32(_consts[0])))
	if Dp != 0 {
		goto cC
	}
	qJ = -1
cD:
	fI = qJ
	fJ = bf
	goto aa
cx:
	qM = m.G1
	qN = m.G6
	qO = *(*int32)(unsafe.Add(a, uint32(qN)))
	m.Env.PyErr_SetString(m, qO, qM+120914)
	a = m.M
	fI = -1
	fJ = b
	goto aa
cz:
	fN = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < fN {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(dZ))) = fN + 1
cE:
	fO = m.G1
	fP = m.Env.PyImport_AddModuleRef(m, fO+25047)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[2]))) = fP
	if fP == 0 {
		d = eA
		c = b
		e = 1
		goto a
	}
	fQ = m.G1
	fR = m.Env.PyImport_AddModuleRef(m, fQ+79762)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[3]))) = fR
	if fR == 0 {
		d = eA
		c = b
		e = 1
		goto a
	}
	fS = 0
	eB = m.G1
	qP = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[0])))
	qQ = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[2])))
	qR = m.Env.PyObject_SetAttrString(m, qP, eB+106005, qQ)
	a = m.M
	if !(fS <= qR) {
		d = fS
		c = b
		e = 1
		goto a
	}
	qS = m.G7
	eC = *(*int32)(unsafe.Add(a, uint32(qS)))
	if eC&-65536 == 51314688 {
		goto cF
	}
	fT = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(eC) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(eC)>>(uint(fT)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	eD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eD + 25959
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eD + 61814
	fU = b + 48
	qT = m.Env.PyOS_snprintf(m, fU, int32(200), eD+92658, b+fT)
	a = m.M
	fV = 1
	eE = 0
	qU = m.Env.PyErr_WarnEx(m, eE, fU, fV)
	a = m.M
	if qU < eE {
		d = eE
		c = b
		e = fV
		goto a
	}
cF:
	fW = 0
	qV = m.G1
	fX = m.Env.PyTuple_New(m, fW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qV)+uint32(_consts[4]))) = fX
	if fX == 0 {
		d = fW
		c = b
		e = 1
		goto a
	}
	fY = 0
	fZ = m.G1
	f0 = m.Env.PyBytes_FromStringAndSize(m, fZ+125401, fY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[5]))) = f0
	if f0 == 0 {
		d = fY
		c = b
		e = 1
		goto a
	}
	f1 = 0
	f2 = m.G1
	f3 = m.Env.PyUnicode_FromStringAndSize(m, f2+125401, f1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[6]))) = f3
	if f3 == 0 {
		d = f1
		c = b
		e = 1
		goto a
	}
	eF = 0
	ad = m.Env.PyBytes_FromStringAndSize(m, eF, int32(3320))
	a = m.M
	if ad == eF {
		d = eF
		c = b
		e = 1
		goto a
	}
	cD = ad + 16
	f4 = 0
	f5 = f4
	eG = f4
cG:
	qW = m.G1
	qX = int32(*(*uint8)(unsafe.Add(a, uint32(qW+401824+eG))))
	b0 = f5
	d0 = qX | 65280
	bx = eG + 1
cH:
	if d0&1 == 0 {
		goto cI
	}
	qY = m.G1
	qZ = int32(*(*uint8)(unsafe.Add(a, uint32(qY+401824+bx))))
	*(*uint8)(unsafe.Add(a, uint32(cD+b0))) = uint8(qZ)
	f6 = 1
	d2 = b0 + f6
	d3 = bx + f6
cJ:
	if 3320 <= uint32(d2) {
		goto cK
	}
	if d0&512 == 0 {
		f5 = d2
		eG = d3
		goto cG
	}
	b0 = d2
	d0 = int32(uint32(d0) >> 1)
	bx = d3
	goto cH
cK:
	if d3 != 1972 {
		goto cL
	}
	eL = 0
	eM = eL
	d4 = eL
	eN = eL
cM:
	q3 = m.G1
	q4 = int32(*(*uint8)(unsafe.Add(a, uint32(q3+400960+d4))))
	ga = q4 & 127
	gb = 0
	d5 = m.Env.PyUnicode_DecodeUTF8(m, cD+eM, ga, gb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d5
	if d5 == gb {
		d6 = d5
		goto ab
	}
	if uint32(eN) < 35 {
		d6 = d5
		goto ab
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	q5 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	d6 = q5
ab:
	if d6 != 0 {
		goto cN
	}
	gc = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gc {
		goto ac
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gd
	if gd != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ac:
	d = 0
	c = b
	e = 1
	goto a
cI:
	f7 = bx + 2
	q0 = m.G1
	f8 = q0 + 401824 + bx
	f9 = int32(*(*int8)(unsafe.Add(a, uint32(f8))))
	eH = f9 & 255
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(f8+1))))
	if f9 <= -1 {
		goto cO
	}
	eI = f7
	d1 = cE
	eJ = eH
ad:
	eK = d1 + 3
	if eK == 0 {
		goto cP
	}
	base.MemoryCopy(m, cD+b0, cD+(b0-(eJ+d1))+-3, eK)
cP:
	d2 = eK + b0
	d3 = eI
	goto cJ
cO:
	if !(base.I32_extend8_s(cE) < 0) {
		eI = f7
		d1 = cE & 31
		eJ = cE<<2&384 + eH
		goto ad
	}
	q1 = m.G1
	q2 = int32(*(*uint8)(unsafe.Add(a, uint32(q1+401824+bx+2))))
	eI = bx + 3
	d1 = q2
	eJ = cE<<7&16256 + eH
	goto ad
cL:
	Dd = m.G1
	De = m.G6
	Df = *(*int32)(unsafe.Add(a, uint32(De)))
	m.Env.PyErr_SetString(m, Df, Dd+90949)
	a = m.M
	fF = 0
	fG = 1
	qD = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < qD {
		d = fF
		c = b
		e = fG
		goto a
	}
	qE = qD + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = qE
	if qE != 0 {
		d = fF
		c = b
		e = fG
		goto a
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	d = fF
	c = b
	e = fG
	goto a
cQ:
	eO = ge
	d7 = -100
cR:
	gg = m.G1
	q7 = int32(*(*uint8)(unsafe.Add(a, uint32(gg+401712+d7+100))))
	gh = q7 & 127
	gi = m.Env.PyBytes_FromStringAndSize(m, cD+eO, gh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gg+965044+d7+1128))) = gi
	if gi != 0 {
		goto cS
	}
	eP = 0
	eQ = 1
	gj = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gj {
		d = eP
		c = b
		e = eQ
		goto a
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gk
	if gk != 0 {
		d = eP
		c = b
		e = eQ
		goto a
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	d = eP
	c = b
	e = eQ
	goto a
cN:
	q6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(q6+965044+d4+284))) = d6
	ge = eM + ga
	gf = eN + 1
	if gf != 186 {
		eM = ge
		d4 = d4 + 4
		eN = gf
		goto cM
	}
	goto cQ
cT:
	gm = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gm {
		goto ae
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gn
	if gn != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ae:
	eR = 284
cU:
	gp = 1
	q8 = m.G1
	q9 = *(*int32)(unsafe.Add(a, uint32(q8+965044+eR)))
	ra = m.Env.PyObject_Hash(m, q9)
	a = m.M
	if ra == -1 {
		goto cV
	}
	gq = eR + 4
	if gq == 1128 {
		goto cW
	}
	eR = gq
	goto cU
cS:
	gl = d7 + 4
	if gl != 0 {
		eO = eO + gh
		d7 = gl
		goto cR
	}
	goto cT
cW:
	cF = 0
	rb = m.G1
	gr = m.Env.PyLong_FromLong(m, cF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[7]))) = gr
	if gr == cF {
		d = cF
		c = b
		e = gp
		goto a
	}
	eS = 1
	rc = m.G1
	gs = m.Env.PyLong_FromLong(m, eS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(rc)+uint32(_consts[8]))) = gs
	if gs == 0 {
		d = cF
		c = b
		e = eS
		goto a
	}
	rd = m.G1
	gt = m.Env.PyLong_FromLong(m, int32(128))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(rd)+uint32(_consts[9]))) = gt
	if gt == 0 {
		d = cF
		c = b
		e = eS
		goto a
	}
	re = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = re
	gu = 1
	cG = m.Env.PyTuple_Pack(m, gu, b)
	a = m.M
	if cG == 0 {
		goto cX
	}
	gv = m.G1
	gw = Fn6796(m, 0, gv+780224, cG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[10]))) = gw
	gx = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < gx {
		eT = gw
		goto cY
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = gy
	if gy != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
cZ:
	rf = m.G1
	rg = *(*int32)(unsafe.Add(a, uint32(rf)+uint32(_consts[10])))
	eT = rg
cY:
	if eT != 0 {
		gz = eT
		goto af
	}
cX:
	rh = m.Env.PyErr_Occurred(m)
	a = m.M
	if rh == 0 {
		goto c0
	}
	d = 1
	c = b
	e = gu
	goto a
cV:
	d = 0
	c = b
	e = gp
	goto a
af:
	gA = m.G1
	gB = 0
	gC = Fn6796(m, gz, gA+780312, gB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[11]))) = gC
	if gC == gB {
		goto c1
	}
	gD = m.G1
	gE = 0
	gF = Fn6796(m, gE, gD+780332, gE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[12]))) = gF
	if gF != 0 {
		goto c2
	}
c1:
	rk = m.Env.PyErr_Occurred(m)
	a = m.M
	if rk != 0 {
		goto d
	}
c2:
	rl = m.Env.PyErr_Occurred(m)
	a = m.M
	if rl != 0 {
		goto d
	}
	rm = m.Env.PyErr_Occurred(m)
	a = m.M
	if rm != 0 {
		goto d
	}
	rn = m.Env.PyErr_Occurred(m)
	a = m.M
	if rn != 0 {
		goto d
	}
	eU = m.G1
	ro = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[10])))
	gG = Fn6796(m, ro, eU+780912, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[13]))) = gG
	if gG != 0 {
		goto c3
	}
	rp = m.Env.PyErr_Occurred(m)
	a = m.M
	if rp != 0 {
		goto d
	}
c3:
	rq = m.G1
	rr = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[14])))
	if rr == 0 {
		goto c4
	}
	eV = m.G1
	rs = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[0])))
	rt = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[15])))
	ru = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[16])))
	rv = m.Env.PyObject_SetAttr(m, rs, rt, ru)
	a = m.M
	if rv < 0 {
		goto d
	}
c4:
	eW = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if eW == 0 {
		goto d
	}
	rw = m.G1
	rx = m.Env.PyDict_GetItemString(m, eW, rw+25959)
	a = m.M
	if rx != 0 {
		goto c5
	}
	gH = m.G1
	ry = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[0])))
	rz = m.Env.PyDict_SetItemString(m, eW, gH+25959, ry)
	a = m.M
	if rz < 0 {
		goto d
	}
c5:
	rA = Fn6797(m)
	a = m.M
	if rA < 0 {
		goto d
	}
	rB = Fn6798(m)
	a = m.M
	if rB < 0 {
		goto d
	}
	rC = Fn6799(m)
	a = m.M
	if rC < 0 {
		goto d
	}
	rD = Fn6800(m)
	a = m.M
	if rD < 0 {
		goto d
	}
	rE = Fn6801(m)
	a = m.M
	if rE < 0 {
		goto d
	}
	rF = Fn6802(m)
	a = m.M
	if rF < 0 {
		goto d
	}
	rG = Fn6803(m)
	a = m.M
	if rG < 0 {
		goto d
	}
	rH = Fn6804(m)
	a = m.M
	if rH < 0 {
		goto d
	}
	rI = Fn6805(m)
	a = m.M
	if rI < 0 {
		goto d
	}
	rJ = Fn6806(m)
	a = m.M
	if rJ < 0 {
		goto d
	}
	rK = Fn6807(m)
	a = m.M
	if rK < 0 {
		goto d
	}
	n = 1
	rL = Fn6808(m)
	a = m.M
	if 0 <= rL {
		goto c6
	}
	d = n
	c = b
	e = 1
	goto a
c0:
	ri = m.G1
	rj = *(*int32)(unsafe.Add(a, uint32(ri)+uint32(_consts[10])))
	gz = rj
	goto af
d:
	qC = 1
	d = qC
	c = b
	e = qC
	goto a
c6:
	eX = m.G1
	rM = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[1])))
	rN = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[17])))
	rO = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[18])))
	rP = m.Env.PyDict_SetItem(m, rM, rN, rO)
	a = m.M
	if !(0 <= rP) {
		d = n
		c = b
		e = 3
		goto a
	}
	rQ = m.G1
	rR = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[19])))
	d8 = 0
	b1 = Fn6809(m, rR, d8, d8, d8, d8)
	a = m.M
	if b1 == 0 {
		d = n
		c = b
		e = 12
		goto a
	}
	gI = 0
	gJ = m.G1
	rS = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[1])))
	rT = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[19])))
	rU = m.Env.PyDict_SetItem(m, rS, rT, b1)
	a = m.M
	if gI <= rU {
		goto c7
	}
	al = 12
	am = b1
	an = gI
h:
	qo = 0
	eq = al
	er = am
	es = qo
	et = an
	eu = qo
v:
	qp = 0
	g = eq
	h = qp
	f = er
	i = es
	j = et
	k = eu
	l = qp
b:
	qq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < qq {
		goto ag
	}
	qr = qq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = qr
	if qr != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ag:
	if h == 0 {
		dH = g
		dI = i
		dJ = j
		dK = k
		dL = l
		goto w
	}
	ar = g
	as = h
	at = i
	au = j
	av = k
	aw = l
i:
	qs = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < qs {
		dH = ar
		dI = at
		dJ = au
		dK = av
		dL = aw
		goto w
	}
	qt = qs + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = qt
	if qt != 0 {
		dH = ar
		dI = at
		dJ = au
		dK = av
		dL = aw
		goto w
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	dH = ar
	dI = at
	dJ = au
	dK = av
	dL = aw
w:
	if dL == 0 {
		dM = dH
		dN = dI
		dO = dJ
		dP = dK
		goto x
	}
	aF = dH
	aG = dI
	aH = dJ
	aI = dK
	aJ = dL
k:
	qu = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < qu {
		dM = aF
		dN = aG
		dO = aH
		dP = aI
		goto x
	}
	qv = qu + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = qv
	if qv != 0 {
		dM = aF
		dN = aG
		dO = aH
		dP = aI
		goto x
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	dM = aF
	dN = aG
	dO = aH
	dP = aI
x:
	if dN == 0 {
		dQ = n
		dR = b
		dS = dM
		dT = dO
		dU = dP
		goto y
	}
	B = n
	C = b
	D = dM
	E = dN
	F = dO
	G = dP
e:
	qw = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < qw {
		dQ = B
		dR = C
		dS = D
		dT = F
		dU = G
		goto y
	}
	qx = qw + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = qx
	if qx != 0 {
		dQ = B
		dR = C
		dS = D
		dT = F
		dU = G
		goto y
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	dQ = B
	dR = C
	dS = D
	dT = F
	dU = G
y:
	if dU == 0 {
		dV = dQ
		dW = dR
		dX = dS
		dY = dT
		goto z
	}
	v = dQ
	w = dR
	x = dS
	y = dT
	z = dU
c:
	qy = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < qy {
		dV = v
		dW = w
		dX = x
		dY = y
		goto z
	}
	qz = qy + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = qz
	if qz != 0 {
		dV = v
		dW = w
		dX = x
		dY = y
		goto z
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	dV = v
	dW = w
	dX = x
	dY = y
z:
	if dY == 0 {
		d = dV
		c = dW
		e = dX
		goto a
	}
	ev = dV
	ew = dW
	ex = dX
	ey = dY
c8:
	qA = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < qA {
		d = ev
		c = ew
		e = ex
		goto a
	}
	qB = qA + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = qB
	if qB != 0 {
		d = ev
		c = ew
		e = ex
		goto a
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
	d = ev
	c = ew
	e = ex
	goto a
c7:
	gK = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < gK {
		goto ah
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = gL
	if gL != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
ah:
	gM = m.G1
	rV = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rV
	eY = 0
	rW = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[21])))
	by = Fn6809(m, rW, b+48, 1, eY, eY)
	a = m.M
	if by == 0 {
		d = 1
		c = b
		e = 13
		goto a
	}
	gN = 13
	rX = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[20])))
	b2 = Fn6810(m, by, gO)
	a = m.M
	if b2 == 0 {
		al = gN
		am = by
		an = eY
		goto h
	}
	gP = 0
	rY = m.G1
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)+uint32(_consts[1])))
	r0 = m.Env.PyDict_SetItem(m, rZ, gO, b2)
	a = m.M
	if r0 < gP {
		bt = gN
		bu = b2
		bv = by
		bw = gP
		goto l
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < gQ {
		goto ai
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = gR
	if gR != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
ai:
	gS = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < gS {
		goto aj
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = gT
	if gT != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
aj:
	cH = m.G1
	r1 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r1
	r2 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r2
	Dq = *(*int64)(unsafe.Add(a, uint32(cH)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Dq
	Dr = *(*int64)(unsafe.Add(a, uint32(cH)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Dr
	r3 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[26])))
	gU = 0
	b3 = Fn6809(m, r3, b+48, 6, gU, gU)
	a = m.M
	if b3 != 0 {
		goto c9
	}
	d = 1
	c = b
	e = 14
	goto a
ak:
	qn = 0
	g = qi
	h = qj
	f = qk
	i = qn
	j = ql
	k = qm
	l = qn
	goto b
l:
	qi = bt
	qj = bu
	qk = bv
	ql = 0
	qm = bw
	goto ak
c9:
	d9 = m.G1
	r4 = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r4
	r5 = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r5
	Ds = *(*int64)(unsafe.Add(a, uint32(d9)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Ds
	Dt = *(*int64)(unsafe.Add(a, uint32(d9)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Dt
	eZ = 0
da:
	gV = *(*int32)(unsafe.Add(a, uint32(b+48+eZ)))
	b4 = Fn6810(m, b3, gV)
	a = m.M
	if b4 == 0 {
		goto al
	}
	r6 = m.G1
	r7 = *(*int32)(unsafe.Add(a, uint32(r6)+uint32(_consts[1])))
	r8 = m.Env.PyDict_SetItem(m, r7, gV, b4)
	a = m.M
	if r8 < 0 {
		goto al
	}
	gW = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < gW {
		goto am
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = gX
	if gX != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
am:
	gY = eZ + 4
	if gY != 24 {
		eZ = gY
		goto da
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < gZ {
		goto an
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = g0
	if g0 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
an:
	g1 = m.G1
	r9 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r9
	e0 = 0
	sa = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[19])))
	bz = Fn6809(m, sa, b+48, 1, e0, e0)
	a = m.M
	if bz != 0 {
		goto db
	}
	d = 1
	c = b
	e = 22
	goto a
r:
	al = dF
	am = dG
	an = 0
	goto h
A:
	qi = fB
	qj = fC
	qk = fD
	ql = fE
	qm = 0
	goto ak
ao:
	qh = 0
	g = qc
	h = qd
	f = qe
	i = qf
	j = qg
	k = qh
	l = qh
	goto b
ap:
	qc = aM
	qd = I
	qe = Y
	qf = J
	qg = 0
	goto ao
f:
	qb = 0
	ar = L
	as = N
	at = O
	au = qb
	av = qb
	aw = P
	goto i
aq:
	L = 71
	N = Z
	O = K
	P = T
	goto f
ar:
	qa = 0
	aF = p7
	aG = qa
	aH = p8
	aI = qa
	aJ = p9
	goto k
m:
	p6 = 0
	g = bo
	h = p6
	f = bp
	i = bq
	j = br
	k = p6
	l = bs
	goto b
o:
	bo = cC
	bp = q
	bq = s
	br = 0
	bs = u
	goto m
as:
	B = n
	C = b
	D = 100
	E = p4
	F = 0
	G = p5
	goto e
g:
	eq = ae
	er = af
	es = ag
	et = 0
	eu = ah
	goto v
p:
	g = 101
	h = cB
	f = t
	i = r
	j = 0
	k = ao
	l = o
	goto b
at:
	g = 119
	h = bg
	f = t
	i = r
	j = 0
	k = p3
	l = o
	goto b
au:
	g = 124
	h = p2
	f = t
	i = r
	j = 0
	k = bh
	l = o
	goto b
av:
	g = 132
	h = bi
	f = t
	i = r
	j = 0
	k = p1
	l = o
	goto b
s:
	g = 137
	h = ep
	f = t
	i = r
	j = 0
	k = aN
	l = o
	goto b
t:
	g = 218
	h = aO
	f = t
	i = r
	j = 0
	k = eo
	l = o
	goto b
aw:
	g = 99
	h = p0
	f = t
	i = r
	j = 0
	k = bj
	l = o
	goto b
B:
	eq = 240
	er = a9
	es = p
	et = bN
	eu = fA
	goto v
n:
	pZ = 0
	B = n
	C = b
	D = bm
	E = bn
	F = pZ
	G = pZ
	goto e
ax:
	d = 1
	c = b
	e = 256
	goto a
ay:
	d = 1
	c = b
	e = 262
	goto a
az:
	d = 1
	c = b
	e = 276
	goto a
aA:
	pY = 0
	L = pW
	N = pX
	O = pY
	P = pY
	goto f
q:
	ar = bT
	as = ap
	at = cA
	au = aj
	av = 0
	aw = W
	goto i
aB:
	d = 1
	c = b
	e = 286
	goto a
aC:
	d = 1
	c = b
	e = 292
	goto a
C:
	pV = 0
	ar = 292
	as = be
	at = pV
	au = bV
	av = pV
	aw = fz
	goto i
aD:
	d = 1
	c = b
	e = 327
	goto a
aE:
	d = 1
	c = b
	e = 336
	goto a
u:
	pU = 0
	ar = po
	as = bY
	at = pU
	au = aR
	av = pU
	aw = en
	goto i
aF:
	fB = 24
	fC = b8
	fD = b7
	fE = 0
	goto A
al:
	fB = 14
	fC = b4
	fD = b3
	fE = 0
	goto A
db:
	g2 = 22
	sb = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(sb)+uint32(_consts[27])))
	b5 = Fn6810(m, bz, g3)
	a = m.M
	if b5 == 0 {
		al = g2
		am = bz
		an = e0
		goto h
	}
	g4 = 0
	sc = m.G1
	sd = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[1])))
	se = m.Env.PyDict_SetItem(m, sd, g3, b5)
	a = m.M
	if se < g4 {
		bt = g2
		bu = b5
		bv = bz
		bw = g4
		goto l
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < g5 {
		goto aG
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = g6
	if g6 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
aG:
	g7 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < g7 {
		goto aH
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = g8
	if g8 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
aH:
	g9 = m.G1
	sf = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sf
	e1 = 0
	sg = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[29])))
	bA = Fn6809(m, sg, b+48, 1, e1, e1)
	a = m.M
	if bA == 0 {
		d = 1
		c = b
		e = 23
		goto a
	}
	ha = 23
	sh = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(sh)+uint32(_consts[28])))
	b6 = Fn6810(m, bA, hb)
	a = m.M
	if b6 == 0 {
		al = ha
		am = bA
		an = e1
		goto h
	}
	hc = 0
	si = m.G1
	sj = *(*int32)(unsafe.Add(a, uint32(si)+uint32(_consts[1])))
	sk = m.Env.PyDict_SetItem(m, sj, hb, b6)
	a = m.M
	if sk < hc {
		bt = ha
		bu = b6
		bv = bA
		bw = hc
		goto l
	}
	hd = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < hd {
		goto aI
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = he
	if he != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
aI:
	hf = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hf {
		goto aJ
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = hg
	if hg != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
aJ:
	aK = m.G1
	sl = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sl
	sm = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = sm
	sn = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = sn
	so = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = so
	sp = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = sp
	sq = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = sq
	sr = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = sr
	ss = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ss
	st = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = st
	su = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[39])))
	hh = 0
	b7 = Fn6809(m, su, b+48, 9, hh, hh)
	a = m.M
	if b7 == 0 {
		d = 1
		c = b
		e = 24
		goto a
	}
	aS = m.G1
	sv = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sv
	sw = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = sw
	sx = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = sx
	sy = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = sy
	sz = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = sz
	sA = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = sA
	sB = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = sB
	sC = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = sC
	sD = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = sD
	e2 = 0
dc:
	hi = *(*int32)(unsafe.Add(a, uint32(b+48+e2)))
	b8 = Fn6810(m, b7, hi)
	a = m.M
	if b8 == 0 {
		goto aF
	}
	sE = m.G1
	sF = *(*int32)(unsafe.Add(a, uint32(sE)+uint32(_consts[1])))
	sG = m.Env.PyDict_SetItem(m, sF, hi, b8)
	a = m.M
	if sG < 0 {
		goto aF
	}
	hj = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < hj {
		goto aK
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = hk
	if hk != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
aK:
	hl = e2 + 4
	if hl != 36 {
		e2 = hl
		goto dc
	}
	hm = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < hm {
		goto aL
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = hn
	if hn != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
aL:
	ho = m.G1
	sH = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sH
	e3 = 0
	sI = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[41])))
	bB = Fn6809(m, sI, b+48, 1, e3, e3)
	a = m.M
	if bB == 0 {
		d = 1
		c = b
		e = 35
		goto a
	}
	hp = 35
	sJ = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[40])))
	b9 = Fn6810(m, bB, hq)
	a = m.M
	if b9 == 0 {
		al = hp
		am = bB
		an = e3
		goto h
	}
	hr = 0
	sK = m.G1
	sL = *(*int32)(unsafe.Add(a, uint32(sK)+uint32(_consts[1])))
	sM = m.Env.PyDict_SetItem(m, sL, hq, b9)
	a = m.M
	if sM < hr {
		bt = hp
		bu = b9
		bv = bB
		bw = hr
		goto l
	}
	hs = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < hs {
		goto aM
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = ht
	if ht != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
aM:
	hu = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < hu {
		goto aN
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = hv
	if hv != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
aN:
	e4 = m.G1
	sN = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sN
	sO = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[43])))
	hw = 1
	sP = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[44])))
	bC = Fn6809(m, sO, b+48, hw, sP, hw)
	a = m.M
	if bC == 0 {
		d = 1
		c = b
		e = 37
		goto a
	}
	hx = 37
	sQ = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[42])))
	ca = Fn6810(m, bC, hy)
	a = m.M
	if ca == 0 {
		dF = hx
		dG = bC
		goto r
	}
	hz = 0
	sR = m.G1
	sS = *(*int32)(unsafe.Add(a, uint32(sR)+uint32(_consts[1])))
	sT = m.Env.PyDict_SetItem(m, sS, hy, ca)
	a = m.M
	if sT < hz {
		bt = hx
		bu = ca
		bv = bC
		bw = hz
		goto l
	}
	hA = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < hA {
		goto aO
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = hB
	if hB != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
aO:
	hC = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < hC {
		goto aP
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = hD
	if hD != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
aP:
	e5 = m.G1
	sU = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sU
	sV = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[46])))
	hE = 1
	sW = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[47])))
	bD = Fn6809(m, sV, b+48, hE, sW, hE)
	a = m.M
	if bD == 0 {
		d = 1
		c = b
		e = 38
		goto a
	}
	hF = 38
	sX = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(sX)+uint32(_consts[45])))
	cb = Fn6810(m, bD, hG)
	a = m.M
	if cb == 0 {
		dF = hF
		dG = bD
		goto r
	}
	hH = 0
	sY = m.G1
	sZ = *(*int32)(unsafe.Add(a, uint32(sY)+uint32(_consts[1])))
	s0 = m.Env.PyDict_SetItem(m, sZ, hG, cb)
	a = m.M
	if s0 < hH {
		bt = hF
		bu = cb
		bv = bD
		bw = hH
		goto l
	}
	hI = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < hI {
		goto aQ
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = hJ
	if hJ != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
aQ:
	hK = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < hK {
		goto aR
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = hL
	if hL != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
aR:
	ea = m.G1
	s1 = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = s1
	s2 = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s2
	s3 = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[50])))
	s4 = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[51])))
	aL = Fn6809(m, s3, b+48, 2, s4, 1)
	a = m.M
	if aL == 0 {
		d = 1
		c = b
		e = 39
		goto a
	}
	hM = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[49])))
	eb = 39
	hO = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[48])))
	cc = Fn6810(m, aL, hO)
	a = m.M
	if cc == 0 {
		dF = eb
		dG = aL
		goto r
	}
	hP = 0
	s5 = m.G1
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)+uint32(_consts[1])))
	s7 = m.Env.PyDict_SetItem(m, s6, hO, cc)
	a = m.M
	if s7 < hP {
		fB = eb
		fC = cc
		fD = aL
		fE = hP
		goto A
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < hQ {
		goto aS
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = hR
	if hR != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
aS:
	cd = Fn6810(m, aL, hN)
	a = m.M
	if cd == 0 {
		dF = eb
		dG = aL
		goto r
	}
	hS = 0
	s8 = m.G1
	s9 = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[1])))
	ta = m.Env.PyDict_SetItem(m, s9, hN, cd)
	a = m.M
	if ta < hS {
		bt = eb
		bu = cd
		bv = aL
		bw = hS
		goto l
	}
	hT = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < hT {
		goto aT
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = hU
	if hU != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
aT:
	hV = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < hV {
		goto aU
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = hW
	if hW != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aU:
	hX = 41
	tb = m.G1
	tc = *(*int32)(unsafe.Add(a, uint32(tb)+uint32(_consts[35])))
	cI = Fn6811(m, tc)
	a = m.M
	if cI == 0 {
		d = 1
		c = b
		e = hX
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	td = m.G1
	te = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = te
	ce = Fn6812(m, cI, b+52, -2147483647)
	a = m.M
	hY = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < hY {
		goto aV
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = hZ
	if hZ != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
aV:
	if ce == 0 {
		d = 1
		c = b
		e = hX
		goto a
	}
	h0 = 0
	h1 = m.G1
	tf = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[1])))
	tg = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[52])))
	th = m.Env.PyDict_SetItem(m, tf, tg, ce)
	a = m.M
	if !(h0 <= th) {
		al = 41
		am = ce
		an = h0
		goto h
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < h2 {
		goto aW
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = h3
	if h3 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
aW:
	h4 = 42
	ti = m.G1
	tj = *(*int32)(unsafe.Add(a, uint32(ti)+uint32(_consts[35])))
	cJ = Fn6811(m, tj)
	a = m.M
	if cJ == 0 {
		d = 1
		c = b
		e = h4
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	tk = m.G1
	tl = *(*int32)(unsafe.Add(a, uint32(tk)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = tl
	cf = Fn6812(m, cJ, b+52, -2147483647)
	a = m.M
	h5 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < h5 {
		goto aX
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = h6
	if h6 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
aX:
	if cf == 0 {
		d = 1
		c = b
		e = h4
		goto a
	}
	h7 = 0
	h8 = m.G1
	tm = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[1])))
	tn = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[53])))
	to = m.Env.PyDict_SetItem(m, tm, tn, cf)
	a = m.M
	if !(h7 <= to) {
		al = 42
		am = cf
		an = h7
		goto h
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < h9 {
		goto aY
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = ia
	if ia != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
aY:
	ib = 43
	tp = m.G1
	tq = *(*int32)(unsafe.Add(a, uint32(tp)+uint32(_consts[33])))
	cK = Fn6811(m, tq)
	a = m.M
	if cK == 0 {
		d = 1
		c = b
		e = ib
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	tr = m.G1
	ts = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ts
	cg = Fn6812(m, cK, b+52, -2147483647)
	a = m.M
	ic = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < ic {
		goto aZ
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = id
	if id != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
aZ:
	if cg == 0 {
		d = 1
		c = b
		e = ib
		goto a
	}
	ie = 0
	ig = m.G1
	tt = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[1])))
	tu = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[54])))
	tv = m.Env.PyDict_SetItem(m, tt, tu, cg)
	a = m.M
	if !(ie <= tv) {
		al = 43
		am = cg
		an = ie
		goto h
	}
	ih = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < ih {
		goto a0
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = ii
	if ii != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
a0:
	ij = 53
	tw = m.G1
	tx = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[48])))
	cL = Fn6811(m, tx)
	a = m.M
	if cL == 0 {
		d = 1
		c = b
		e = ij
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	ty = m.G1
	tz = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = tz
	ch = Fn6812(m, cL, b+52, -2147483647)
	a = m.M
	ik = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < ik {
		goto a1
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = il
	if il != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
a1:
	if ch == 0 {
		d = 1
		c = b
		e = ij
		goto a
	}
	im = 0
	in = m.G1
	tA = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[1])))
	tB = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[55])))
	tC = m.Env.PyDict_SetItem(m, tA, tB, ch)
	a = m.M
	if !(im <= tC) {
		al = 44
		am = ch
		an = im
		goto h
	}
	io = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < io {
		goto a2
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = ip
	if ip != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
a2:
	iq = 0
	e6 = m.G1
	tD = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[4])))
	ir = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[56])))
	tE = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[57])))
	bE = Fn6813(m, iq, tD, ir, ir, tE)
	a = m.M
	if bE == 0 {
		d = 1
		c = b
		e = 56
		goto a
	}
	is = m.G1
	tF = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[4])))
	tG = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[56])))
	it = 56
	tH = m.G8
	bF = Fn6814(m, tH, tG, tF, bE)
	a = m.M
	if bF == 0 {
		al = it
		am = bE
		an = iq
		goto h
	}
	tI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bF)
	a = m.M
	iu = 0
	iv = m.G1
	tJ = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[1])))
	tK = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[56])))
	tL = m.Env.PyDict_SetItem(m, tJ, tK, bF)
	a = m.M
	if tL < iu {
		bt = it
		bu = bF
		bv = bE
		bw = iu
		goto l
	}
	iw = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < iw {
		goto a3
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = ix
	if ix != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
a3:
	iy = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < iy {
		goto a4
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = iz
	if iz != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
a4:
	iA = 60
	tM = m.G1
	tN = *(*int32)(unsafe.Add(a, uint32(tM)+uint32(_consts[56])))
	cM = Fn6811(m, tN)
	a = m.M
	if cM == 0 {
		d = 1
		c = b
		e = iA
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	ci = Fn6812(m, cM, b+52, -2147483648)
	a = m.M
	iB = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < iB {
		goto a5
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = iC
	if iC != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
a5:
	if ci == 0 {
		d = 1
		c = b
		e = iA
		goto a
	}
	ec = 0
	iD = m.G1
	tO = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[1])))
	tP = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[58])))
	tQ = m.Env.PyDict_SetItem(m, tO, tP, ci)
	a = m.M
	if !(ec <= tQ) {
		al = 60
		am = ci
		an = ec
		goto h
	}
	iE = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < iE {
		goto a6
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = iF
	if iF != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
a6:
	tR = m.G1
	tS = *(*int32)(unsafe.Add(a, uint32(tR)+uint32(_consts[32])))
	cj = Fn6811(m, tS)
	a = m.M
	if cj == 0 {
		d = 1
		c = b
		e = 63
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cj
	iG = 63
	Q = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if Q == 0 {
		al = iG
		am = cj
		an = ec
		goto h
	}
	iH = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < iH {
		goto a7
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = iI
	if iI != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
a7:
	iJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < iJ {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = iJ + 1
dd:
	I = Fn6815(m, Q)
	a = m.M
	if I == 0 {
		e7 = 0
		g = iG
		h = e7
		f = Q
		i = e7
		j = ec
		k = e7
		l = Q
		goto b
	}
	iK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < iK {
		goto a8
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = iL
	if iL != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
a8:
	Y = Fn6816(m, I)
	a = m.M
	if Y == 0 {
		L = 63
		N = I
		O = 0
		P = Q
		goto f
	}
	aM = 63
	iM = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[59])))
	tT = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[57])))
	J = Fn6813(m, Y, I, iN, iN, tT)
	a = m.M
	if J == 0 {
		e8 = 0
		g = aM
		h = I
		f = Y
		i = e8
		j = e8
		k = e8
		l = Q
		goto b
	}
	if I == Q {
		goto de
	}
	iO = 0
	tU = m.G1
	tV = m.Env.PyDict_SetItemString(m, J, tU+106098, Q)
	a = m.M
	if !(iO <= tV) {
		g = aM
		h = I
		f = Y
		i = J
		j = iO
		k = 0
		l = Q
		goto b
	}
de:
	iP = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < iP {
		goto a9
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = iQ
	if iQ != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
a9:
	R = m.Env.PyDict_New(m)
	a = m.M
	if R == 0 {
		goto ap
	}
	iR = 0
	iS = m.G1
	tW = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[60])))
	tX = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[61])))
	tY = m.Env.PyDict_SetItem(m, R, tW, tX)
	a = m.M
	if !(iR <= tY) {
		g = aM
		h = I
		f = Y
		i = J
		j = iR
		k = 0
		l = R
		goto b
	}
	iT = 0
	iU = m.G1
	tZ = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[62])))
	t0 = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[61])))
	t1 = m.Env.PyDict_SetItem(m, R, tZ, t0)
	a = m.M
	if !(iT <= t1) {
		g = aM
		h = I
		f = Y
		i = J
		j = iT
		k = 0
		l = R
		goto b
	}
	iV = 0
	iW = m.G1
	t2 = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[63])))
	t3 = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[64])))
	t4 = m.Env.PyDict_SetItem(m, R, t2, t3)
	a = m.M
	if !(iV <= t4) {
		g = aM
		h = I
		f = Y
		i = J
		j = iV
		k = 0
		l = R
		goto b
	}
	iX = 0
	iY = m.G1
	t5 = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[65])))
	t6 = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[61])))
	t7 = m.Env.PyDict_SetItem(m, R, t5, t6)
	a = m.M
	if !(iX <= t7) {
		g = aM
		h = I
		f = Y
		i = J
		j = iX
		k = 0
		l = R
		goto b
	}
	iZ = 0
	i0 = m.G1
	t8 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[66])))
	t9 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[64])))
	ua = m.Env.PyDict_SetItem(m, R, t8, t9)
	a = m.M
	if !(iZ <= ua) {
		g = aM
		h = I
		f = Y
		i = J
		j = iZ
		k = 0
		l = R
		goto b
	}
	ub = *(*int32)(unsafe.Add(a, uint32(J)+4))
	uc = m.G9
	ud = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(ud)+uint32(_consts[67])))
	if ub != uc {
		goto df
	}
	ue = m.Env.PyDict_SetItem(m, J, i1, R)
	a = m.M
	i2 = ue
dg:
	i3 = 0
	if i3 <= i2 {
		goto dh
	}
	g = aM
	h = I
	f = Y
	i = J
	j = i3
	k = 0
	l = R
	goto b
df:
	uf = m.Env.PyObject_SetItem(m, J, i1, R)
	a = m.M
	i2 = uf
	goto dg
dh:
	i4 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < i4 {
		goto ba
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = i5
	if i5 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ba:
	ug = m.G1
	uh = *(*int32)(unsafe.Add(a, uint32(ug)+uint32(_consts[59])))
	bG = Fn6814(m, Y, uh, I, J)
	a = m.M
	if bG == 0 {
		goto ap
	}
	ui = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bG)
	a = m.M
	i6 = 0
	i7 = m.G1
	uj = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[1])))
	uk = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[59])))
	ul = m.Env.PyDict_SetItem(m, uj, uk, bG)
	a = m.M
	if !(i6 <= ul) {
		g = aM
		h = I
		f = Y
		i = J
		j = 0
		k = i6
		l = bG
		goto b
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < i8 {
		goto bb
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = i9
	if i9 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
bb:
	ja = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ja {
		goto bc
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = jb
	if jb != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bc:
	jc = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < jc {
		goto bd
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = jd
	if jd != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bd:
	je = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < je {
		goto be
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = jf
	if jf != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
be:
	um = m.G1
	un = *(*int32)(unsafe.Add(a, uint32(um)+uint32(_consts[34])))
	ck = Fn6811(m, un)
	a = m.M
	if ck == 0 {
		d = 1
		c = b
		e = 71
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ck
	S = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if S == 0 {
		jg = 0
		L = 71
		N = ck
		O = jg
		P = jg
		goto f
	}
	jh = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < jh {
		goto bf
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = ji
	if ji != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
bf:
	jj = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < jj {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = jj + 1
di:
	ed = 71
	K = Fn6815(m, S)
	a = m.M
	if K == 0 {
		ee = 0
		g = ed
		h = S
		f = S
		i = ee
		j = ee
		k = ee
		l = ee
		goto b
	}
	jk = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < jk {
		goto bg
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = jl
	if jl != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bg:
	jm = 0
	Z = Fn6816(m, K)
	a = m.M
	if Z == 0 {
		eq = ed
		er = S
		es = K
		et = jm
		eu = 0
		goto v
	}
	jn = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[68])))
	uo = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[57])))
	T = Fn6813(m, Z, K, jo, jo, uo)
	a = m.M
	if T == 0 {
		qc = ed
		qd = Z
		qe = S
		qf = K
		qg = jm
		goto ao
	}
	if K == S {
		goto dj
	}
	jp = 0
	up = m.G1
	uq = m.Env.PyDict_SetItemString(m, T, up+106098, S)
	a = m.M
	if !(jp <= uq) {
		g = ed
		h = Z
		f = S
		i = K
		j = 0
		k = jp
		l = T
		goto b
	}
dj:
	jq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < jq {
		goto bh
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = jr
	if jr != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bh:
	aa = m.Env.PyDict_New(m)
	a = m.M
	if aa == 0 {
		goto aq
	}
	js = 0
	cN = 71
	jt = m.G1
	ur = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[63])))
	us = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[64])))
	ut = m.Env.PyDict_SetItem(m, aa, ur, us)
	a = m.M
	if !(js <= ut) {
		g = cN
		h = Z
		f = aa
		i = K
		j = js
		k = 0
		l = T
		goto b
	}
	ju = 0
	jv = m.G1
	uu = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[69])))
	uv = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[70])))
	uw = m.Env.PyDict_SetItem(m, aa, uu, uv)
	a = m.M
	if !(ju <= uw) {
		g = cN
		h = Z
		f = aa
		i = K
		j = ju
		k = 0
		l = T
		goto b
	}
	jw = 0
	jx = m.G1
	ux = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[71])))
	uy = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[70])))
	uz = m.Env.PyDict_SetItem(m, aa, ux, uy)
	a = m.M
	if !(jw <= uz) {
		g = cN
		h = Z
		f = aa
		i = K
		j = jw
		k = 0
		l = T
		goto b
	}
	jy = 0
	jz = m.G1
	uA = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[66])))
	uB = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[64])))
	uC = m.Env.PyDict_SetItem(m, aa, uA, uB)
	a = m.M
	if !(jy <= uC) {
		g = cN
		h = Z
		f = aa
		i = K
		j = jy
		k = 0
		l = T
		goto b
	}
	uD = *(*int32)(unsafe.Add(a, uint32(T)+4))
	uE = m.G9
	uF = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(uF)+uint32(_consts[67])))
	if uD != uE {
		goto dk
	}
	uG = m.Env.PyDict_SetItem(m, T, jA, aa)
	a = m.M
	jB = uG
dl:
	jC = 0
	if jC <= jB {
		goto dm
	}
	g = cN
	h = Z
	f = aa
	i = K
	j = 0
	k = jC
	l = T
	goto b
dk:
	uH = m.Env.PyObject_SetItem(m, T, jA, aa)
	a = m.M
	jB = uH
	goto dl
dm:
	jD = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < jD {
		goto bi
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = jE
	if jE != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bi:
	uI = m.G1
	uJ = *(*int32)(unsafe.Add(a, uint32(uI)+uint32(_consts[68])))
	bH = Fn6814(m, Z, uJ, K, T)
	a = m.M
	if bH == 0 {
		goto aq
	}
	uK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bH)
	a = m.M
	jF = 0
	jG = m.G1
	uL = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[1])))
	uM = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[68])))
	uN = m.Env.PyDict_SetItem(m, uL, uM, bH)
	a = m.M
	if !(jF <= uN) {
		g = 71
		h = Z
		f = bH
		i = K
		j = jF
		k = 0
		l = T
		goto b
	}
	jH = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < jH {
		goto bj
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = jI
	if jI != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
bj:
	jJ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < jJ {
		goto bk
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = jK
	if jK != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bk:
	jL = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < jL {
		goto bl
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = jM
	if jM != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bl:
	jN = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < jN {
		goto bm
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = jO
	if jO != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bm:
	uO = m.G1
	uP = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[31])))
	bI = Fn6811(m, uP)
	a = m.M
	if bI == 0 {
		d = 1
		c = b
		e = 78
		goto a
	}
	uQ = m.G1
	uR = *(*int32)(unsafe.Add(a, uint32(uQ)+uint32(_consts[52])))
	cl = Fn6811(m, uR)
	a = m.M
	if cl == 0 {
		bm = 78
		bn = bI
		goto n
	}
	cm = Fn6817(m, bI, cl)
	a = m.M
	if cm == 0 {
		L = 78
		N = cl
		O = bI
		P = 0
		goto f
	}
	jP = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < jP {
		goto bn
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = jQ
	if jQ != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
bn:
	jR = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < jR {
		goto bo
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = jS
	if jS != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cm
	U = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if U == 0 {
		p7 = 78
		p8 = 0
		p9 = cm
		goto ar
	}
	jT = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < jT {
		goto bp
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = jU
	if jU != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
bp:
	jV = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < jV {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = jV + 1
dn:
	e9 = 78
	s = Fn6815(m, U)
	a = m.M
	if s == 0 {
		L = e9
		N = U
		O = 0
		P = U
		goto f
	}
	jW = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < jW {
		goto bq
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = jX
	if jX != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bq:
	jY = 0
	u = Fn6816(m, s)
	a = m.M
	if u == 0 {
		jZ = 0
		ar = e9
		as = U
		at = s
		au = jZ
		av = jY
		aw = jZ
		goto i
	}
	j0 = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[72])))
	uS = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[57])))
	q = Fn6813(m, u, s, j1, j1, uS)
	a = m.M
	if q == 0 {
		ar = e9
		as = U
		at = s
		au = 0
		av = jY
		aw = u
		goto i
	}
	if s == U {
		goto do
	}
	j2 = 0
	uT = m.G1
	uU = m.Env.PyDict_SetItemString(m, q, uT+106098, U)
	a = m.M
	if !(j2 <= uU) {
		g = 78
		h = U
		f = q
		i = s
		j = j2
		k = 0
		l = u
		goto b
	}
do:
	j3 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < j3 {
		goto br
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = j4
	if j4 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
br:
	cO = 79
	ax = m.Env.PyDict_New(m)
	a = m.M
	if ax == 0 {
		cC = cO
		goto o
	}
	j5 = 0
	j6 = m.G1
	uV = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[73])))
	uW = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[74])))
	uX = m.Env.PyDict_SetItem(m, ax, uV, uW)
	a = m.M
	if !(j5 <= uX) {
		g = cO
		h = ax
		f = q
		i = s
		j = j5
		k = 0
		l = u
		goto b
	}
	j7 = 0
	j8 = m.G1
	uY = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[75])))
	uZ = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[76])))
	u0 = m.Env.PyDict_SetItem(m, ax, uY, uZ)
	a = m.M
	if !(j7 <= u0) {
		g = cO
		h = ax
		f = q
		i = s
		j = j7
		k = 0
		l = u
		goto b
	}
	j9 = 0
	cP = m.G1
	u1 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[77])))
	u2 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[57])))
	u3 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[1])))
	u4 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[78])))
	aT = Fn6818(m, cP+779824, j9, u1, u2, u3, u4)
	a = m.M
	if aT == 0 {
		g = cO
		h = ax
		f = q
		i = s
		j = j9
		k = 0
		l = u
		goto b
	}
	u5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+76)) = ax
	cQ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cQ {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = cQ + 1
	if cQ == 1073741823 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = cQ
	if cQ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
D:
	u6 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	u7 = m.G9
	u8 = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(u8)+uint32(_consts[79])))
	if u6 != u7 {
		goto dp
	}
	u9 = m.Env.PyDict_SetItem(m, q, ka, aT)
	a = m.M
	kb = u9
dq:
	kc = 0
	if kc <= kb {
		goto dr
	}
	g = cO
	h = kc
	f = q
	i = s
	j = 0
	k = aT
	l = u
	goto b
dp:
	va = m.Env.PyObject_SetItem(m, q, ka, aT)
	a = m.M
	kb = va
	goto dq
dr:
	kd = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < kd {
		goto bs
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ke
	if ke != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bs:
	ef = 83
	aU = m.Env.PyDict_New(m)
	a = m.M
	if aU == 0 {
		cC = ef
		goto o
	}
	kf = 0
	kg = m.G1
	vb = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[80])))
	vc = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[59])))
	vd = m.Env.PyDict_SetItem(m, aU, vb, vc)
	a = m.M
	if !(kf <= vd) {
		g = ef
		h = 0
		f = q
		i = s
		j = kf
		k = aU
		l = u
		goto b
	}
	kh = 0
	cR = m.G1
	ve = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[81])))
	vf = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[57])))
	vg = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[1])))
	vh = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[82])))
	aV = Fn6818(m, cR+779840, kh, ve, vf, vg, vh)
	a = m.M
	if aV == 0 {
		g = ef
		h = 0
		f = q
		i = s
		j = kh
		k = aU
		l = u
		goto b
	}
	vi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV)+76)) = aU
	cS = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cS {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = cS + 1
	if cS == 1073741823 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = cS
	if cS != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
E:
	vj = *(*int32)(unsafe.Add(a, uint32(q)+4))
	vk = m.G9
	vl = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(vl)+uint32(_consts[83])))
	if vj != vk {
		goto ds
	}
	vm = m.Env.PyDict_SetItem(m, q, ki, aV)
	a = m.M
	kj = vm
dt:
	kk = 0
	if kk <= kj {
		goto du
	}
	g = ef
	h = aV
	f = q
	i = s
	j = 0
	k = kk
	l = u
	goto b
ds:
	vn = m.Env.PyObject_SetItem(m, q, ki, aV)
	a = m.M
	kj = vn
	goto dt
du:
	kl = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < kl {
		goto bt
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = km
	if km != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bt:
	eg = 86
	aW = m.Env.PyDict_New(m)
	a = m.M
	if aW == 0 {
		cC = eg
		goto o
	}
	kn = 0
	ko = m.G1
	vo = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[80])))
	vp = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[68])))
	vq = m.Env.PyDict_SetItem(m, aW, vo, vp)
	a = m.M
	if !(kn <= vq) {
		g = eg
		h = aW
		f = q
		i = s
		j = kn
		k = 0
		l = u
		goto b
	}
	kp = 0
	cT = m.G1
	vr = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[84])))
	vs = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[57])))
	vt = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[1])))
	vu = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[85])))
	aX = Fn6818(m, cT+779856, kp, vr, vs, vt, vu)
	a = m.M
	if aX == 0 {
		g = eg
		h = aW
		f = q
		i = s
		j = kp
		k = 0
		l = u
		goto b
	}
	vv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aX)+76)) = aW
	cU = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cU {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cU + 1
	if cU == 1073741823 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cU
	if cU != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
F:
	vw = *(*int32)(unsafe.Add(a, uint32(q)+4))
	vx = m.G9
	vy = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(vy)+uint32(_consts[86])))
	if vw != vx {
		goto dv
	}
	vz = m.Env.PyDict_SetItem(m, q, kq, aX)
	a = m.M
	kr = vz
dw:
	ks = 0
	if ks <= kr {
		goto dx
	}
	g = eg
	h = ks
	f = q
	i = s
	j = 0
	k = aX
	l = u
	goto b
dv:
	vA = m.Env.PyObject_SetItem(m, q, kq, aX)
	a = m.M
	kr = vA
	goto dw
dx:
	kt = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < kt {
		goto bu
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = ku
	if ku != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bu:
	eh = 89
	aY = m.Env.PyDict_New(m)
	a = m.M
	if aY == 0 {
		cC = eh
		goto o
	}
	kv = 0
	kw = m.G1
	vB = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[80])))
	vC = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[87])))
	vD = m.Env.PyDict_SetItem(m, aY, vB, vC)
	a = m.M
	if !(kv <= vD) {
		g = eh
		h = 0
		f = q
		i = s
		j = kv
		k = aY
		l = u
		goto b
	}
	kx = 0
	cV = m.G1
	vE = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[88])))
	vF = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[57])))
	vG = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[1])))
	vH = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[89])))
	aZ = Fn6818(m, cV+779872, kx, vE, vF, vG, vH)
	a = m.M
	if aZ == 0 {
		g = eh
		h = 0
		f = q
		i = s
		j = kx
		k = aY
		l = u
		goto b
	}
	vI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aZ)+76)) = aY
	cW = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cW {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cW + 1
	if cW == 1073741823 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cW
	if cW != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
G:
	vJ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	vK = m.G9
	vL = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[90])))
	if vJ != vK {
		goto dy
	}
	vM = m.Env.PyDict_SetItem(m, q, ky, aZ)
	a = m.M
	kz = vM
dz:
	kA = 0
	if kA <= kz {
		goto dA
	}
	g = eh
	h = aZ
	f = q
	i = s
	j = 0
	k = kA
	l = u
	goto b
dy:
	vN = m.Env.PyObject_SetItem(m, q, ky, aZ)
	a = m.M
	kz = vN
	goto dz
dA:
	kB = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < kB {
		goto bv
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = kC
	if kC != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bv:
	cn = 92
	ai = m.Env.PyDict_New(m)
	a = m.M
	if ai == 0 {
		cC = cn
		goto o
	}
	kD = 0
	kE = m.G1
	vO = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[91])))
	vP = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[30])))
	vQ = m.Env.PyDict_SetItem(m, ai, vO, vP)
	a = m.M
	if !(kD <= vQ) {
		g = cn
		h = ai
		f = q
		i = s
		j = kD
		k = 0
		l = u
		goto b
	}
	kF = 0
	kG = m.G1
	vR = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[92])))
	vS = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[30])))
	vT = m.Env.PyDict_SetItem(m, ai, vR, vS)
	a = m.M
	if !(kF <= vT) {
		g = cn
		h = ai
		f = q
		i = s
		j = kF
		k = 0
		l = u
		goto b
	}
	fa = 0
	kH = m.G1
	vU = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[80])))
	vV = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[52])))
	vW = m.Env.PyDict_SetItem(m, ai, vU, vV)
	a = m.M
	if !(fa <= vW) {
		g = cn
		h = ai
		f = q
		i = s
		j = fa
		k = 0
		l = u
		goto b
	}
	cX = m.G1
	vX = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[93])))
	vY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[57])))
	vZ = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[1])))
	v0 = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[94])))
	a0 = Fn6818(m, cX+779888, 8, vX, vY, vZ, v0)
	a = m.M
	if a0 == 0 {
		g = cn
		h = ai
		f = q
		i = s
		j = fa
		k = 0
		l = u
		goto b
	}
	v1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a0)+76)) = ai
	cY = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cY {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = cY + 1
	if cY == 1073741823 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = cY
	if cY != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
H:
	v2 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	v3 = m.G9
	v4 = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(v4)+uint32(_consts[95])))
	if v2 != v3 {
		goto dB
	}
	v5 = m.Env.PyDict_SetItem(m, q, kI, a0)
	a = m.M
	kJ = v5
dC:
	kK = 0
	if kK <= kJ {
		goto dD
	}
	g = cn
	h = kK
	f = q
	i = s
	j = 0
	k = a0
	l = u
	goto b
dB:
	v6 = m.Env.PyObject_SetItem(m, q, kI, a0)
	a = m.M
	kJ = v6
	goto dC
dD:
	kL = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < kL {
		goto bw
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = kM
	if kM != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bw:
	kN = 78
	v7 = m.G1
	v8 = *(*int32)(unsafe.Add(a, uint32(v7)+uint32(_consts[72])))
	bJ = Fn6814(m, u, v8, s, q)
	a = m.M
	if bJ == 0 {
		cC = kN
		goto o
	}
	v9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bJ)
	a = m.M
	kO = 0
	kP = m.G1
	wa = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[1])))
	wb = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[72])))
	wc = m.Env.PyDict_SetItem(m, wa, wb, bJ)
	a = m.M
	if !(kO <= wc) {
		g = kN
		h = kO
		f = q
		i = s
		j = 0
		k = bJ
		l = u
		goto b
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < kQ {
		goto bx
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = kR
	if kR != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
bx:
	kS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < kS {
		goto by
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = kT
	if kT != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
by:
	kU = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < kU {
		goto bz
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = kV
	if kV != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bz:
	kW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < kW {
		goto bA
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = kX
	if kX != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bA:
	wd = m.G1
	we = *(*int32)(unsafe.Add(a, uint32(wd)+uint32(_consts[31])))
	a1 = Fn6811(m, we)
	a = m.M
	if a1 == 0 {
		d = 1
		c = b
		e = 100
		goto a
	}
	wf = m.G1
	wg = *(*int32)(unsafe.Add(a, uint32(wf)+uint32(_consts[54])))
	bK = Fn6811(m, wg)
	a = m.M
	if bK == 0 {
		bm = 100
		bn = a1
		goto n
	}
	wh = m.G1
	wi = *(*int32)(unsafe.Add(a, uint32(wh)+uint32(_consts[52])))
	co = Fn6811(m, wi)
	a = m.M
	if co == 0 {
		kY = 0
		aF = 100
		aG = a1
		aH = kY
		aI = kY
		aJ = bK
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bK
	cp = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if cp == 0 {
		bo = 100
		bp = co
		bq = a1
		br = 0
		bs = bK
		goto m
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < kZ {
		goto bB
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = k0
	if k0 != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
bB:
	k1 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < k1 {
		goto bC
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = k2
	if k2 != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
bC:
	cq = Fn6817(m, a1, cp)
	a = m.M
	if cq == 0 {
		p4 = a1
		p5 = cp
		goto as
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < k3 {
		goto bD
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = k4
	if k4 != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
bD:
	k5 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < k5 {
		goto bE
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = k6
	if k6 != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cq
	k7 = 0
	k8 = 100
	V = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if V == 0 {
		ei = 0
		g = k8
		h = ei
		f = cq
		i = ei
		j = ei
		k = ei
		l = k7
		goto b
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < k9 {
		goto bF
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = la
	if la != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
bF:
	lb = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < lb {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = lb + 1
dE:
	r = Fn6815(m, V)
	a = m.M
	if r == 0 {
		fb = 0
		g = k8
		h = fb
		f = V
		i = fb
		j = fb
		k = V
		l = k7
		goto b
	}
	lc = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < lc {
		goto bG
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ld
	if ld != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bG:
	t = Fn6816(m, r)
	a = m.M
	if t == 0 {
		p4 = r
		p5 = V
		goto as
	}
	ej = 100
	le = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[96])))
	wj = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[57])))
	o = Fn6813(m, t, r, lf, lf, wj)
	a = m.M
	if o == 0 {
		ae = ej
		af = t
		ag = r
		ah = V
		goto g
	}
	if r == V {
		goto dF
	}
	lg = 0
	wk = m.G1
	wl = m.Env.PyDict_SetItemString(m, o, wk+106098, V)
	a = m.M
	if !(lg <= wl) {
		g = ej
		h = lg
		f = t
		i = r
		j = 0
		k = V
		l = o
		goto b
	}
dF:
	lh = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < lh {
		goto bH
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = li
	if li != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bH:
	ao = m.Env.PyDict_New(m)
	a = m.M
	if ao == 0 {
		bo = 101
		bp = t
		bq = r
		br = 0
		bs = o
		goto m
	}
	lj = 0
	lk = m.G1
	wm = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[97])))
	wn = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[98])))
	wo = m.Env.PyDict_SetItem(m, ao, wm, wn)
	a = m.M
	if wo < lj {
		cB = lj
		goto p
	}
	ll = 0
	lm = m.G1
	wp = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[63])))
	wq = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[64])))
	wr = m.Env.PyDict_SetItem(m, ao, wp, wq)
	a = m.M
	if wr < ll {
		cB = ll
		goto p
	}
	ln = 0
	lo = m.G1
	ws = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[69])))
	wt = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[70])))
	wu = m.Env.PyDict_SetItem(m, ao, ws, wt)
	a = m.M
	if wu < ln {
		cB = ln
		goto p
	}
	lp = 0
	lq = m.G1
	wv = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[71])))
	ww = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[70])))
	wx = m.Env.PyDict_SetItem(m, ao, wv, ww)
	a = m.M
	if wx < lp {
		cB = lp
		goto p
	}
	lr = 0
	ls = m.G1
	wy = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[66])))
	wz = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[64])))
	wA = m.Env.PyDict_SetItem(m, ao, wy, wz)
	a = m.M
	if wA < lr {
		cB = lr
		goto p
	}
	fc = 0
	cZ = m.G1
	wB = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[99])))
	wC = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[57])))
	wD = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[1])))
	wE = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[100])))
	a2 = Fn6818(m, cZ+779904, fc, wB, wC, wD, wE)
	a = m.M
	if a2 == fc {
		cB = fc
		goto p
	}
	wF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a2)+76)) = ao
	c0 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = c0 + 1
	if c0 == 1073741823 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = c0
	if c0 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
I:
	wG = *(*int32)(unsafe.Add(a, uint32(o)+4))
	wH = m.G9
	wI = m.G1
	lt = *(*int32)(unsafe.Add(a, uint32(wI)+uint32(_consts[79])))
	if wG != wH {
		goto dG
	}
	wJ = m.Env.PyDict_SetItem(m, o, lt, a2)
	a = m.M
	lu = wJ
dH:
	lv = 0
	if lv <= lu {
		goto dI
	}
	g = 101
	h = a2
	f = t
	i = r
	j = 0
	k = lv
	l = o
	goto b
dG:
	wK = m.Env.PyObject_SetItem(m, o, lt, a2)
	a = m.M
	lu = wK
	goto dH
dI:
	lw = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < lw {
		goto bI
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = lx
	if lx != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bI:
	bg = m.Env.PyDict_New(m)
	a = m.M
	if bg == 0 {
		bo = 119
		bp = t
		bq = r
		br = 0
		bs = o
		goto m
	}
	ly = 0
	lz = m.G1
	wL = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[80])))
	wM = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[59])))
	wN = m.Env.PyDict_SetItem(m, bg, wL, wM)
	a = m.M
	if wN < ly {
		p3 = ly
		goto at
	}
	fd = 0
	c1 = m.G1
	wO = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[101])))
	wP = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[57])))
	wQ = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[1])))
	wR = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[102])))
	a3 = Fn6818(m, c1+779920, fd, wO, wP, wQ, wR)
	a = m.M
	if a3 == fd {
		p3 = fd
		goto at
	}
	wS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a3)+76)) = bg
	c2 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < c2 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = c2 + 1
	if c2 == 1073741823 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = c2
	if c2 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
J:
	wT = *(*int32)(unsafe.Add(a, uint32(o)+4))
	wU = m.G9
	wV = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(wV)+uint32(_consts[83])))
	if wT != wU {
		goto dJ
	}
	wW = m.Env.PyDict_SetItem(m, o, lA, a3)
	a = m.M
	lB = wW
dK:
	lC = 0
	if lC <= lB {
		goto dL
	}
	g = 119
	h = lC
	f = t
	i = r
	j = 0
	k = a3
	l = o
	goto b
dJ:
	wX = m.Env.PyObject_SetItem(m, o, lA, a3)
	a = m.M
	lB = wX
	goto dK
dL:
	lD = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < lD {
		goto bJ
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = lE
	if lE != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
bJ:
	bh = m.Env.PyDict_New(m)
	a = m.M
	if bh == 0 {
		bo = 124
		bp = t
		bq = r
		br = 0
		bs = o
		goto m
	}
	lF = 0
	lG = m.G1
	wY = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[80])))
	wZ = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[68])))
	w0 = m.Env.PyDict_SetItem(m, bh, wY, wZ)
	a = m.M
	if w0 < lF {
		p2 = lF
		goto au
	}
	fe = 0
	c3 = m.G1
	w1 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[103])))
	w2 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[57])))
	w3 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[1])))
	w4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[104])))
	a4 = Fn6818(m, c3+779936, fe, w1, w2, w3, w4)
	a = m.M
	if a4 == fe {
		p2 = fe
		goto au
	}
	w5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a4)+76)) = bh
	c4 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < c4 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = c4 + 1
	if c4 == 1073741823 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = c4
	if c4 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
K:
	w6 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	w7 = m.G9
	w8 = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(w8)+uint32(_consts[86])))
	if w6 != w7 {
		goto dM
	}
	w9 = m.Env.PyDict_SetItem(m, o, lH, a4)
	a = m.M
	lI = w9
dN:
	lJ = 0
	if lJ <= lI {
		goto dO
	}
	g = 124
	h = a4
	f = t
	i = r
	j = 0
	k = lJ
	l = o
	goto b
dM:
	xa = m.Env.PyObject_SetItem(m, o, lH, a4)
	a = m.M
	lI = xa
	goto dN
dO:
	lK = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < lK {
		goto bK
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = lL
	if lL != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
bK:
	bi = m.Env.PyDict_New(m)
	a = m.M
	if bi == 0 {
		bo = 132
		bp = t
		bq = r
		br = 0
		bs = o
		goto m
	}
	lM = 0
	lN = m.G1
	xb = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[80])))
	xc = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[87])))
	xd = m.Env.PyDict_SetItem(m, bi, xb, xc)
	a = m.M
	if xd < lM {
		p1 = lM
		goto av
	}
	ff = 0
	c5 = m.G1
	xe = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[105])))
	xf = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[57])))
	xg = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[1])))
	xh = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[106])))
	a5 = Fn6818(m, c5+779952, ff, xe, xf, xg, xh)
	a = m.M
	if a5 == ff {
		p1 = ff
		goto av
	}
	xi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a5)+76)) = bi
	c6 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < c6 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = c6 + 1
	if c6 == 1073741823 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = c6
	if c6 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
L:
	xj = *(*int32)(unsafe.Add(a, uint32(o)+4))
	xk = m.G9
	xl = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(xl)+uint32(_consts[90])))
	if xj != xk {
		goto dP
	}
	xm = m.Env.PyDict_SetItem(m, o, lO, a5)
	a = m.M
	lP = xm
dQ:
	lQ = 0
	if lQ <= lP {
		goto dR
	}
	g = 132
	h = lQ
	f = t
	i = r
	j = 0
	k = a5
	l = o
	goto b
dP:
	xn = m.Env.PyObject_SetItem(m, o, lO, a5)
	a = m.M
	lP = xn
	goto dQ
dR:
	lR = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < lR {
		goto bL
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = lS
	if lS != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bL:
	aN = m.Env.PyDict_New(m)
	a = m.M
	if aN == 0 {
		bo = 137
		bp = t
		bq = r
		br = 0
		bs = o
		goto m
	}
	lT = 0
	lU = m.G1
	xo = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[91])))
	xp = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[107])))
	xq = m.Env.PyDict_SetItem(m, aN, xo, xp)
	a = m.M
	if xq < lT {
		ep = lT
		goto s
	}
	lV = 0
	lW = m.G1
	xr = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[92])))
	xs = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[108])))
	xt = m.Env.PyDict_SetItem(m, aN, xr, xs)
	a = m.M
	if xt < lV {
		ep = lV
		goto s
	}
	fg = 0
	lX = m.G1
	xu = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[80])))
	xv = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[52])))
	xw = m.Env.PyDict_SetItem(m, aN, xu, xv)
	a = m.M
	if xw < fg {
		ep = fg
		goto s
	}
	c7 = m.G1
	xx = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[109])))
	xy = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[57])))
	xz = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[1])))
	xA = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[110])))
	a6 = Fn6818(m, c7+779968, 8, xx, xy, xz, xA)
	a = m.M
	if a6 == 0 {
		ep = fg
		goto s
	}
	xB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a6)+76)) = aN
	c8 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < c8 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = c8 + 1
	if c8 == 1073741823 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = c8
	if c8 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
M:
	xC = *(*int32)(unsafe.Add(a, uint32(o)+4))
	xD = m.G9
	xE = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(xE)+uint32(_consts[95])))
	if xC != xD {
		goto dS
	}
	xF = m.Env.PyDict_SetItem(m, o, lY, a6)
	a = m.M
	lZ = xF
dT:
	l1 = 0
	if l1 <= lZ {
		goto dU
	}
	g = 137
	h = a6
	f = t
	i = r
	j = 0
	k = l1
	l = o
	goto b
dS:
	xG = m.Env.PyObject_SetItem(m, o, lY, a6)
	a = m.M
	lZ = xG
	goto dT
dU:
	l2 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < l2 {
		goto bM
	}
	l3 = l2 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = l3
	if l3 != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bM:
	aO = m.Env.PyDict_New(m)
	a = m.M
	if aO == 0 {
		bo = 218
		bp = t
		bq = r
		br = 0
		bs = o
		goto m
	}
	l4 = 0
	l5 = m.G1
	xH = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[75])))
	xI = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[76])))
	xJ = m.Env.PyDict_SetItem(m, aO, xH, xI)
	a = m.M
	if xJ < l4 {
		eo = l4
		goto t
	}
	l6 = 0
	l7 = m.G1
	xK = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[111])))
	xL = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[112])))
	xM = m.Env.PyDict_SetItem(m, aO, xK, xL)
	a = m.M
	if xM < l6 {
		eo = l6
		goto t
	}
	l8 = 0
	l9 = m.G1
	xN = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[80])))
	xO = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[113])))
	xP = m.Env.PyDict_SetItem(m, aO, xN, xO)
	a = m.M
	if xP < l8 {
		eo = l8
		goto t
	}
	fh = 0
	c9 = m.G1
	xQ = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[114])))
	xR = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[57])))
	xS = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[1])))
	xT = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[115])))
	aP = Fn6818(m, c9+779984, fh, xQ, xR, xS, xT)
	a = m.M
	if aP == fh {
		eo = fh
		goto t
	}
	xU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aP)
	a = m.M
	xV = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(xV)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(aP)+64)) = fi
	ma = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < ma {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(fi))) = ma + 1
dV:
	*(*int32)(unsafe.Add(a, uint32(aP)+76)) = aO
	da = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < da {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = da + 1
	if da == 1073741823 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = da
	if da != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
N:
	xW = *(*int32)(unsafe.Add(a, uint32(o)+4))
	xX = m.G9
	xY = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(xY)+uint32(_consts[117])))
	if xW != xX {
		goto dW
	}
	xZ = m.Env.PyDict_SetItem(m, o, mb, aP)
	a = m.M
	mc = xZ
dX:
	md = 0
	if md <= mc {
		goto dY
	}
	g = 218
	h = md
	f = t
	i = r
	j = 0
	k = aP
	l = o
	goto b
dW:
	x0 = m.Env.PyObject_SetItem(m, o, mb, aP)
	a = m.M
	mc = x0
	goto dX
dY:
	me = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < me {
		goto bN
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = mf
	if mf != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bN:
	mg = 0
	x1 = m.G1
	x2 = *(*int32)(unsafe.Add(a, uint32(x1)+uint32(_consts[96])))
	bj = Fn6814(m, t, x2, r, o)
	a = m.M
	if bj == 0 {
		mh = 0
		g = ej
		h = mg
		f = t
		i = r
		j = mh
		k = mh
		l = o
		goto b
	}
	x3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bj)
	a = m.M
	x4 = m.G1
	x5 = *(*int32)(unsafe.Add(a, uint32(x4)+uint32(_consts[37])))
	db = Fn6811(m, x5)
	a = m.M
	if db == 0 {
		p0 = mg
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bj
	mi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mi
	cr = Fn6812(m, db, b+52, -2147483647)
	a = m.M
	mj = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < mj {
		goto bO
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = mk
	if mk != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
bO:
	if cr == 0 {
		p0 = mi
		goto aw
	}
	ml = m.G1
	x6 = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[1])))
	x7 = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[96])))
	x8 = m.Env.PyDict_SetItem(m, x6, x7, cr)
	a = m.M
	if !(0 <= x8) {
		g = ej
		h = cr
		f = t
		i = r
		j = 0
		k = bj
		l = o
		goto b
	}
	mm = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < mm {
		goto bP
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = mn
	if mn != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
bP:
	mo = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < mo {
		goto bQ
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = mp
	if mp != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bQ:
	mq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < mq {
		goto bR
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = mr
	if mr != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bR:
	ms = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ms {
		goto bS
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = mt
	if mt != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bS:
	mu = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < mu {
		goto bT
	}
	mv = mu + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = mv
	if mv != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bT:
	mw = 0
	fj = m.G1
	x9 = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[4])))
	mx = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[118])))
	ya = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[57])))
	p = Fn6813(m, mw, x9, mx, mx, ya)
	a = m.M
	if p == 0 {
		d = 1
		c = b
		e = 226
		goto a
	}
	ab = m.Env.PyDict_New(m)
	a = m.M
	if ab == 0 {
		B = n
		C = b
		D = 227
		E = p
		F = 0
		G = mw
		goto e
	}
	my = 0
	dc = 227
	mz = m.G1
	yb = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[63])))
	yc = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[64])))
	yd = m.Env.PyDict_SetItem(m, ab, yb, yc)
	a = m.M
	if yd < my {
		ae = dc
		af = ab
		ag = p
		ah = my
		goto g
	}
	mA = 0
	mB = m.G1
	ye = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[69])))
	yf = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[70])))
	yg = m.Env.PyDict_SetItem(m, ab, ye, yf)
	a = m.M
	if yg < mA {
		ae = dc
		af = ab
		ag = p
		ah = mA
		goto g
	}
	mC = 0
	mD = m.G1
	yh = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[71])))
	yi = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[70])))
	yj = m.Env.PyDict_SetItem(m, ab, yh, yi)
	a = m.M
	if yj < mC {
		ae = dc
		af = ab
		ag = p
		ah = mC
		goto g
	}
	mE = 0
	mF = m.G1
	yk = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[66])))
	yl = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[64])))
	ym = m.Env.PyDict_SetItem(m, ab, yk, yl)
	a = m.M
	if ym < mE {
		ae = dc
		af = ab
		ag = p
		ah = mE
		goto g
	}
	fk = 0
	dd = m.G1
	yn = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[119])))
	yo = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[57])))
	yp = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[1])))
	yq = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[120])))
	a7 = Fn6818(m, dd+780000, fk, yn, yo, yp, yq)
	a = m.M
	if a7 == fk {
		ae = dc
		af = ab
		ag = p
		ah = fk
		goto g
	}
	yr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a7)+76)) = ab
	de = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < de {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = de + 1
	if de == 1073741823 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = de
	if de != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
O:
	ys = *(*int32)(unsafe.Add(a, uint32(p)+4))
	yt = m.G9
	yu = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(yu)+uint32(_consts[79])))
	if ys != yt {
		goto dZ
	}
	yv = m.Env.PyDict_SetItem(m, p, mG, a7)
	a = m.M
	mH = yv
d0:
	mI = 0
	if mI <= mH {
		goto d1
	}
	aF = 227
	aG = p
	aH = mI
	aI = 0
	aJ = a7
	goto k
dZ:
	yw = m.Env.PyObject_SetItem(m, p, mG, a7)
	a = m.M
	mH = yw
	goto d0
d1:
	mJ = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < mJ {
		goto bU
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = mK
	if mK != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bU:
	mL = 235
	yx = m.G1
	yy = *(*int32)(unsafe.Add(a, uint32(yx)+uint32(_consts[38])))
	a8 = Fn6811(m, yy)
	a = m.M
	if a8 == 0 {
		bm = mL
		bn = p
		goto n
	}
	ay = m.Env.PyDict_New(m)
	a = m.M
	if ay == 0 {
		B = n
		C = b
		D = mL
		E = p
		F = 0
		G = a8
		goto e
	}
	mM = 0
	fl = 235
	mN = m.G1
	yz = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[97])))
	yA = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[121])))
	yB = m.Env.PyDict_SetItem(m, ay, yz, yA)
	a = m.M
	if !(mM <= yB) {
		ar = fl
		as = ay
		at = p
		au = 0
		av = a8
		aw = mM
		goto i
	}
	mO = 0
	mP = m.G1
	yC = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[80])))
	yD = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[122])))
	yE = m.Env.PyDict_SetItem(m, ay, yC, yD)
	a = m.M
	if !(mO <= yE) {
		ar = fl
		as = ay
		at = p
		au = 0
		av = a8
		aw = mO
		goto i
	}
	mQ = 0
	df = m.G1
	yF = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[123])))
	yG = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[57])))
	yH = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[1])))
	yI = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[124])))
	bL = Fn6818(m, df+780016, mQ, yF, yG, yH, yI)
	a = m.M
	if bL == 0 {
		ar = fl
		as = ay
		at = p
		au = 0
		av = a8
		aw = mQ
		goto i
	}
	yJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bL)+76)) = ay
	dg = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dg {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = dg + 1
	if dg == 1073741823 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = dg
	if dg != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bL
	bM = Fn6812(m, a8, b+52, -2147483647)
	a = m.M
	mR = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < mR {
		goto bV
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = mS
	if mS != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
bV:
	mT = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < mT {
		goto bW
	}
	mU = mT + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = mU
	if mU != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bW:
	if bM == 0 {
		bm = 235
		bn = p
		goto n
	}
	yK = *(*int32)(unsafe.Add(a, uint32(p)+4))
	yL = m.G9
	yM = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(yM)+uint32(_consts[95])))
	if yK != yL {
		goto d2
	}
	yN = m.Env.PyDict_SetItem(m, p, mV, bM)
	a = m.M
	mW = yN
d3:
	mX = 0
	if mX <= mW {
		goto d4
	}
	aF = 235
	aG = p
	aH = mX
	aI = 0
	aJ = bM
	goto k
d2:
	yO = m.Env.PyObject_SetItem(m, p, mV, bM)
	a = m.M
	mW = yO
	goto d3
d4:
	mY = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < mY {
		goto bX
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = mZ
	if mZ != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
bX:
	m0 = 240
	m1 = 0
	yP = m.G1
	yQ = *(*int32)(unsafe.Add(a, uint32(yP)+uint32(_consts[38])))
	bN = Fn6811(m, yQ)
	a = m.M
	if bN == 0 {
		B = n
		C = b
		D = m0
		E = p
		F = 0
		G = m1
		goto e
	}
	a9 = m.Env.PyDict_New(m)
	a = m.M
	if a9 == 0 {
		B = n
		C = b
		D = m0
		E = p
		F = bN
		G = m1
		goto e
	}
	m2 = 0
	m3 = m.G1
	yR = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[97])))
	yS = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[125])))
	yT = m.Env.PyDict_SetItem(m, a9, yR, yS)
	a = m.M
	if yT < m2 {
		fA = m2
		goto B
	}
	m4 = 0
	m5 = m.G1
	yU = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[80])))
	yV = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[126])))
	yW = m.Env.PyDict_SetItem(m, a9, yU, yV)
	a = m.M
	if yW < m4 {
		fA = m4
		goto B
	}
	fm = 0
	dh = m.G1
	yX = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[123])))
	yY = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[57])))
	yZ = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[1])))
	y0 = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[127])))
	bO = Fn6818(m, dh+780032, fm, yX, yY, yZ, y0)
	a = m.M
	if bO == fm {
		fA = fm
		goto B
	}
	y1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bO)+76)) = a9
	di = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < di {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = di + 1
	if di == 1073741823 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = di
	if di != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bO
	bP = Fn6812(m, bN, b+52, -2147483647)
	a = m.M
	m6 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < m6 {
		goto bY
	}
	m7 = m6 + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = m7
	if m7 != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
bY:
	m8 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < m8 {
		goto bZ
	}
	m9 = m8 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = m9
	if m9 != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
bZ:
	if bP == 0 {
		bm = 240
		bn = p
		goto n
	}
	y2 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	y3 = m.G9
	y4 = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(y4)+uint32(_consts[95])))
	if y2 != y3 {
		goto d5
	}
	y5 = m.Env.PyDict_SetItem(m, p, na, bP)
	a = m.M
	nb = y5
d6:
	nc = 0
	if nc <= nb {
		goto d7
	}
	aF = 240
	aG = p
	aH = nc
	aI = 0
	aJ = bP
	goto k
d5:
	y6 = m.Env.PyObject_SetItem(m, p, na, bP)
	a = m.M
	nb = y6
	goto d6
d7:
	nd = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < nd {
		goto b0
	}
	ne = nd + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = ne
	if ne != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
b0:
	az = m.Env.PyDict_New(m)
	a = m.M
	if az == 0 {
		bm = 245
		bn = p
		goto n
	}
	nf = 0
	fn = 245
	ng = m.G1
	y7 = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[128])))
	y8 = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[129])))
	y9 = m.Env.PyDict_SetItem(m, az, y7, y8)
	a = m.M
	if !(nf <= y9) {
		aF = fn
		aG = p
		aH = 0
		aI = nf
		aJ = az
		goto k
	}
	nh = 0
	ni = m.G1
	za = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[80])))
	zb = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[130])))
	zc = m.Env.PyDict_SetItem(m, az, za, zb)
	a = m.M
	if !(nh <= zc) {
		aF = fn
		aG = p
		aH = 0
		aI = nh
		aJ = az
		goto k
	}
	nj = 0
	dj = m.G1
	zd = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[123])))
	ze = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[57])))
	zf = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[1])))
	zg = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[131])))
	ba = Fn6818(m, dj+780048, nj, zd, ze, zf, zg)
	a = m.M
	if ba == 0 {
		aF = fn
		aG = p
		aH = 0
		aI = nj
		aJ = az
		goto k
	}
	zh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ba)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ba)+76)) = az
	dk = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dk {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = dk + 1
	if dk == 1073741823 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = dk
	if dk != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
R:
	zi = *(*int32)(unsafe.Add(a, uint32(p)+4))
	zj = m.G9
	zk = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(zk)+uint32(_consts[95])))
	if zi != zj {
		goto d8
	}
	zl = m.Env.PyDict_SetItem(m, p, nk, ba)
	a = m.M
	nl = zl
d9:
	nm = 0
	if nm <= nl {
		goto ea
	}
	B = n
	C = b
	D = 245
	E = p
	F = ba
	G = nm
	goto e
d8:
	zm = m.Env.PyObject_SetItem(m, p, nk, ba)
	a = m.M
	nl = zm
	goto d9
ea:
	nn = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < nn {
		goto b1
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = no
	if no != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
b1:
	np = m.G1
	zn = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[4])))
	zo = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[118])))
	nq = 226
	zp = m.G8
	bQ = Fn6814(m, zp, zo, zn, p)
	a = m.M
	if bQ == 0 {
		bm = nq
		bn = p
		goto n
	}
	zq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bQ)
	a = m.M
	nr = 0
	ns = m.G1
	zr = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[1])))
	zs = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[118])))
	zt = m.Env.PyDict_SetItem(m, zr, zs, bQ)
	a = m.M
	if !(nr <= zt) {
		B = n
		C = b
		D = nq
		E = p
		F = bQ
		G = nr
		goto e
	}
	nt = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < nt {
		goto b2
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = nu
	if nu != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
b2:
	nv = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < nv {
		goto b3
	}
	nw = nv + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = nw
	if nw != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
b3:
	zu = m.G1
	zv = *(*int32)(unsafe.Add(a, uint32(zu)+uint32(_consts[38])))
	bb = Fn6811(m, zv)
	a = m.M
	if bb == 0 {
		goto ax
	}
	aA = m.Env.PyDict_New(m)
	a = m.M
	if aA == 0 {
		p7 = 256
		p8 = 0
		p9 = bb
		goto ar
	}
	nx = 0
	fo = 256
	ny = m.G1
	zw = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[97])))
	zx = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[121])))
	zy = m.Env.PyDict_SetItem(m, aA, zw, zx)
	a = m.M
	if zy < nx {
		L = fo
		N = aA
		O = nx
		P = bb
		goto f
	}
	nz = 0
	nA = m.G1
	zz = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[80])))
	zA = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[122])))
	zB = m.Env.PyDict_SetItem(m, aA, zz, zA)
	a = m.M
	if zB < nz {
		L = fo
		N = aA
		O = nz
		P = bb
		goto f
	}
	fp = 0
	dl = m.G1
	zC = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[132])))
	zD = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[57])))
	zE = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[1])))
	zF = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[133])))
	bR = Fn6818(m, dl+780064, fp, zC, zD, zE, zF)
	a = m.M
	if bR == fp {
		L = fo
		N = aA
		O = fp
		P = bb
		goto f
	}
	zG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bR)+76)) = aA
	dm = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dm {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = dm + 1
	if dm == 1073741823 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = dm
	if dm != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bR
	cs = Fn6812(m, bb, b+52, -2147483647)
	a = m.M
	nB = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < nB {
		goto b4
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = nC
	if nC != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
b4:
	nD = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < nD {
		goto b5
	}
	nE = nD + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = nE
	if nE != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
b5:
	if cs == 0 {
		goto ax
	}
	nF = 0
	nG = m.G1
	zH = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[1])))
	zI = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[132])))
	zJ = m.Env.PyDict_SetItem(m, zH, zI, cs)
	a = m.M
	if !(nF <= zJ) {
		B = n
		C = b
		D = 256
		E = cs
		F = 0
		G = nF
		goto e
	}
	nH = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < nH {
		goto b6
	}
	nI = nH + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = nI
	if nI != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
b6:
	zK = m.G1
	zL = *(*int32)(unsafe.Add(a, uint32(zK)+uint32(_consts[38])))
	bc = Fn6811(m, zL)
	a = m.M
	if bc == 0 {
		goto ay
	}
	ek = 262
	aB = m.Env.PyDict_New(m)
	a = m.M
	if aB == 0 {
		v = n
		w = b
		x = ek
		y = 0
		z = bc
		goto c
	}
	nJ = m.G1
	zM = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[97])))
	zN = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[125])))
	zO = m.Env.PyDict_SetItem(m, aB, zM, zN)
	a = m.M
	if !(0 <= zO) {
		v = n
		w = b
		x = ek
		y = aB
		z = bc
		goto c
	}
	nK = m.G1
	zP = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[80])))
	zQ = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[126])))
	zR = m.Env.PyDict_SetItem(m, aB, zP, zQ)
	a = m.M
	if !(0 <= zR) {
		v = n
		w = b
		x = ek
		y = aB
		z = bc
		goto c
	}
	dn = m.G1
	zS = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[132])))
	zT = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[57])))
	zU = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[1])))
	zV = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[134])))
	bS = Fn6818(m, dn+780080, 0, zS, zT, zU, zV)
	a = m.M
	if bS == 0 {
		v = n
		w = b
		x = ek
		y = aB
		z = bc
		goto c
	}
	zW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bS)+76)) = aB
	do = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < do {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = do + 1
	if do == 1073741823 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = do
	if do != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bS
	ct = Fn6812(m, bc, b+52, -2147483647)
	a = m.M
	nL = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < nL {
		goto b7
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = nM
	if nM != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
b7:
	nN = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < nN {
		goto b8
	}
	nO = nN + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = nO
	if nO != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
b8:
	if ct == 0 {
		goto ay
	}
	nP = 0
	nQ = m.G1
	zX = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[1])))
	zY = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[132])))
	zZ = m.Env.PyDict_SetItem(m, zX, zY, ct)
	a = m.M
	if !(nP <= zZ) {
		B = n
		C = b
		D = 262
		E = ct
		F = 0
		G = nP
		goto e
	}
	nR = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < nR {
		goto b9
	}
	nS = nR + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = nS
	if nS != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
b9:
	aC = m.Env.PyDict_New(m)
	a = m.M
	if aC == 0 {
		d = 1
		c = b
		e = 266
		goto a
	}
	nT = 0
	fq = 266
	nU = m.G1
	z0 = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[97])))
	z1 = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[135])))
	z2 = m.Env.PyDict_SetItem(m, aC, z0, z1)
	a = m.M
	if !(nT <= z2) {
		B = n
		C = b
		D = fq
		E = aC
		F = 0
		G = nT
		goto e
	}
	nV = 0
	nW = m.G1
	z3 = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[80])))
	z4 = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[30])))
	z5 = m.Env.PyDict_SetItem(m, aC, z3, z4)
	a = m.M
	if !(nV <= z5) {
		B = n
		C = b
		D = fq
		E = aC
		F = 0
		G = nV
		goto e
	}
	dp = m.G1
	nX = 0
	z6 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[132])))
	z7 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[57])))
	z8 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[1])))
	z9 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[136])))
	bk = Fn6818(m, dp+780096, nX, z6, z7, z8, z9)
	a = m.M
	if bk == nX {
		bm = fq
		bn = aC
		goto n
	}
	Aa = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bk)+76)) = aC
	dq = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dq {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = dq + 1
	if dq == 1073741823 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = dq
	if dq != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
U:
	nY = 0
	nZ = m.G1
	Ab = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[1])))
	Ac = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[132])))
	Ad = m.Env.PyDict_SetItem(m, Ab, Ac, bk)
	a = m.M
	if !(nY <= Ad) {
		v = n
		w = b
		x = 266
		y = nY
		z = bk
		goto c
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < n0 {
		goto ca
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = n1
	if n1 != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
ca:
	Ae = m.G1
	Af = *(*int32)(unsafe.Add(a, uint32(Ae)+uint32(_consts[38])))
	ap = Fn6811(m, Af)
	a = m.M
	if ap == 0 {
		goto az
	}
	bT = 276
	W = m.Env.PyDict_New(m)
	a = m.M
	if W == 0 {
		pW = bT
		pX = ap
		goto aA
	}
	n2 = 0
	Ag = m.G1
	Ah = *(*int32)(unsafe.Add(a, uint32(Ag)+uint32(_consts[63])))
	Ai = m.G61
	Aj = m.Env.PyDict_SetItem(m, W, Ah, Ai)
	a = m.M
	if Aj < n2 {
		L = bT
		N = ap
		O = n2
		P = W
		goto f
	}
	n3 = 0
	Ak = m.G1
	Al = *(*int32)(unsafe.Add(a, uint32(Ak)+uint32(_consts[69])))
	Am = m.G61
	An = m.Env.PyDict_SetItem(m, W, Al, Am)
	a = m.M
	if An < n3 {
		L = bT
		N = ap
		O = n3
		P = W
		goto f
	}
	n4 = 0
	Ao = m.G1
	Ap = *(*int32)(unsafe.Add(a, uint32(Ao)+uint32(_consts[71])))
	Aq = m.G61
	Ar = m.Env.PyDict_SetItem(m, W, Ap, Aq)
	a = m.M
	if Ar < n4 {
		L = bT
		N = ap
		O = n4
		P = W
		goto f
	}
	fr = 0
	As = m.G1
	At = *(*int32)(unsafe.Add(a, uint32(As)+uint32(_consts[66])))
	Au = m.G61
	Av = m.Env.PyDict_SetItem(m, W, At, Au)
	a = m.M
	if Av < fr {
		L = bT
		N = ap
		O = fr
		P = W
		goto f
	}
	aj = m.Env.PyDict_New(m)
	a = m.M
	if aj == 0 {
		L = bT
		N = ap
		O = fr
		P = W
		goto f
	}
	n5 = 0
	n6 = m.G1
	Aw = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[63])))
	Ax = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[64])))
	Ay = m.Env.PyDict_SetItem(m, aj, Aw, Ax)
	a = m.M
	if Ay < n5 {
		cA = n5
		goto q
	}
	n7 = 0
	n8 = m.G1
	Az = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[69])))
	AA = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[70])))
	AB = m.Env.PyDict_SetItem(m, aj, Az, AA)
	a = m.M
	if AB < n7 {
		cA = n7
		goto q
	}
	n9 = 0
	oa = m.G1
	AC = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[71])))
	AD = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[70])))
	AE = m.Env.PyDict_SetItem(m, aj, AC, AD)
	a = m.M
	if AE < n9 {
		cA = n9
		goto q
	}
	ob = 0
	oc = m.G1
	AF = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[66])))
	AG = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[64])))
	AH = m.Env.PyDict_SetItem(m, aj, AF, AG)
	a = m.M
	if AH < ob {
		cA = ob
		goto q
	}
	od = 0
	oe = m.G1
	AI = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[80])))
	AJ = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[118])))
	AK = m.Env.PyDict_SetItem(m, aj, AI, AJ)
	a = m.M
	if AK < od {
		cA = od
		goto q
	}
	fs = 0
	dr = m.G1
	AL = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[137])))
	AM = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[57])))
	AN = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[1])))
	AO = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[138])))
	bl = Fn6818(m, dr+780112, fs, AL, AM, AN, AO)
	a = m.M
	if bl == fs {
		cA = fs
		goto q
	}
	AP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bl)+68)) = W
	of = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < of {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = of + 1
eb:
	*(*int32)(unsafe.Add(a, uint32(bl)+76)) = aj
	og = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < og {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = og + 1
ec:
	oh = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < oh {
		goto cb
	}
	oi = oh + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = oi
	if oi != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
cb:
	oj = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < oj {
		goto cc
	}
	ok = oj + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ok
	if ok != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bl
	cu = Fn6812(m, ap, b+52, -2147483647)
	a = m.M
	ol = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ol {
		goto cd
	}
	om = ol + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = om
	if om != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
cd:
	on = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < on {
		goto ce
	}
	oo = on + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = oo
	if oo != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ce:
	if cu == 0 {
		goto az
	}
	op = 0
	oq = m.G1
	AQ = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[1])))
	AR = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[137])))
	AS = m.Env.PyDict_SetItem(m, AQ, AR, cu)
	a = m.M
	if !(op <= AS) {
		v = n
		w = b
		x = 276
		y = op
		z = cu
		goto c
	}
	or = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < or {
		goto cf
	}
	os = or + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = os
	if os != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
cf:
	AT = m.G1
	AU = *(*int32)(unsafe.Add(a, uint32(AT)+uint32(_consts[38])))
	bd = Fn6811(m, AU)
	a = m.M
	if bd == 0 {
		goto aB
	}
	el = 286
	aD = m.Env.PyDict_New(m)
	a = m.M
	if aD == 0 {
		dF = el
		dG = bd
		goto r
	}
	ot = 0
	ou = m.G1
	AV = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[97])))
	AW = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[121])))
	AX = m.Env.PyDict_SetItem(m, aD, AV, AW)
	a = m.M
	if AX < ot {
		ae = el
		af = bd
		ag = aD
		ah = ot
		goto g
	}
	ov = 0
	ow = m.G1
	AY = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[80])))
	AZ = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[122])))
	A0 = m.Env.PyDict_SetItem(m, aD, AY, AZ)
	a = m.M
	if A0 < ov {
		ae = el
		af = bd
		ag = aD
		ah = ov
		goto g
	}
	ft = 0
	ds = m.G1
	A1 = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[137])))
	A2 = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[57])))
	A3 = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[1])))
	A4 = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[139])))
	bU = Fn6818(m, ds+780128, ft, A1, A2, A3, A4)
	a = m.M
	if bU == ft {
		ae = el
		af = bd
		ag = aD
		ah = ft
		goto g
	}
	A5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bU)+76)) = aD
	dt = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dt {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = dt + 1
	if dt == 1073741823 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = dt
	if dt != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bU
	cv = Fn6812(m, bd, b+52, -2147483647)
	a = m.M
	ox = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < ox {
		goto cg
	}
	oy = ox + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = oy
	if oy != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
cg:
	oz = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < oz {
		goto ch
	}
	oA = oz + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = oA
	if oA != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
ch:
	if cv == 0 {
		goto aB
	}
	oB = 0
	oC = m.G1
	A6 = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[1])))
	A7 = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[137])))
	A8 = m.Env.PyDict_SetItem(m, A6, A7, cv)
	a = m.M
	if !(oB <= A8) {
		v = n
		w = b
		x = 286
		y = oB
		z = cv
		goto c
	}
	oD = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < oD {
		goto ci
	}
	oE = oD + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = oE
	if oE != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
ci:
	A9 = m.G1
	Ba = *(*int32)(unsafe.Add(a, uint32(A9)+uint32(_consts[38])))
	bV = Fn6811(m, Ba)
	a = m.M
	if bV == 0 {
		goto aC
	}
	be = m.Env.PyDict_New(m)
	a = m.M
	if be == 0 {
		ev = n
		ew = b
		ex = 292
		ey = bV
		goto c8
	}
	oF = 0
	oG = m.G1
	Bb = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[97])))
	Bc = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[125])))
	Bd = m.Env.PyDict_SetItem(m, be, Bb, Bc)
	a = m.M
	if Bd < oF {
		fz = oF
		goto C
	}
	oH = 0
	oI = m.G1
	Be = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[80])))
	Bf = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[126])))
	Bg = m.Env.PyDict_SetItem(m, be, Be, Bf)
	a = m.M
	if Bg < oH {
		fz = oH
		goto C
	}
	fu = 0
	du = m.G1
	Bh = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[137])))
	Bi = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[57])))
	Bj = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[1])))
	Bk = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[140])))
	bW = Fn6818(m, du+780144, fu, Bh, Bi, Bj, Bk)
	a = m.M
	if bW == fu {
		fz = fu
		goto C
	}
	Bl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bW)+76)) = be
	dv = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < dv {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = dv + 1
	if dv == 1073741823 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = dv
	if dv != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bW
	cw = Fn6812(m, bV, b+52, -2147483647)
	a = m.M
	oJ = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < oJ {
		goto cj
	}
	oK = oJ + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = oK
	if oK != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
cj:
	oL = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < oL {
		goto ck
	}
	oM = oL + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = oM
	if oM != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
ck:
	if cw == 0 {
		goto aC
	}
	oN = 0
	oO = m.G1
	Bm = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[1])))
	Bn = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[137])))
	Bo = m.Env.PyDict_SetItem(m, Bm, Bn, cw)
	a = m.M
	if !(oN <= Bo) {
		v = n
		w = b
		x = 292
		y = oN
		z = cw
		goto c
	}
	oP = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < oP {
		goto cl
	}
	oQ = oP + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = oQ
	if oQ != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
cl:
	A = m.Env.PyDict_New(m)
	a = m.M
	if A == 0 {
		d = 1
		c = b
		e = 296
		goto a
	}
	aq = 296
	oR = m.G1
	Bp = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[63])))
	Bq = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[9])))
	Br = m.Env.PyDict_SetItem(m, A, Bp, Bq)
	a = m.M
	if !(0 <= Br) {
		v = n
		w = b
		x = aq
		y = 0
		z = A
		goto c
	}
	Bs = m.G1
	Bt = *(*int32)(unsafe.Add(a, uint32(Bs)+uint32(_consts[69])))
	Bu = m.G30
	Bv = m.Env.PyDict_SetItem(m, A, Bt, Bu)
	a = m.M
	if !(0 <= Bv) {
		v = n
		w = b
		x = aq
		y = 0
		z = A
		goto c
	}
	Bw = m.G1
	Bx = *(*int32)(unsafe.Add(a, uint32(Bw)+uint32(_consts[71])))
	By = m.G30
	Bz = m.Env.PyDict_SetItem(m, A, Bx, By)
	a = m.M
	if !(0 <= Bz) {
		v = n
		w = b
		x = aq
		y = 0
		z = A
		goto c
	}
	BA = m.G1
	BB = *(*int32)(unsafe.Add(a, uint32(BA)+uint32(_consts[66])))
	BC = m.G5
	BD = m.Env.PyDict_SetItem(m, A, BB, BC)
	a = m.M
	if !(0 <= BD) {
		v = n
		w = b
		x = aq
		y = 0
		z = A
		goto c
	}
	H = m.Env.PyDict_New(m)
	a = m.M
	if H == 0 {
		v = n
		w = b
		x = aq
		y = 0
		z = A
		goto c
	}
	oS = m.G1
	BE = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[97])))
	BF = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[141])))
	BG = m.Env.PyDict_SetItem(m, H, BE, BF)
	a = m.M
	if !(0 <= BG) {
		v = n
		w = b
		x = aq
		y = H
		z = A
		goto c
	}
	oT = m.G1
	BH = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[63])))
	BI = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[64])))
	BJ = m.Env.PyDict_SetItem(m, H, BH, BI)
	a = m.M
	if !(0 <= BJ) {
		v = n
		w = b
		x = aq
		y = H
		z = A
		goto c
	}
	oU = m.G1
	BK = *(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[69])))
	BL = *(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[70])))
	BM = m.Env.PyDict_SetItem(m, H, BK, BL)
	a = m.M
	if !(0 <= BM) {
		v = n
		w = b
		x = aq
		y = H
		z = A
		goto c
	}
	oV = m.G1
	BN = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[71])))
	BO = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[70])))
	BP = m.Env.PyDict_SetItem(m, H, BN, BO)
	a = m.M
	if !(0 <= BP) {
		v = n
		w = b
		x = aq
		y = H
		z = A
		goto c
	}
	oW = m.G1
	BQ = *(*int32)(unsafe.Add(a, uint32(oW)+uint32(_consts[66])))
	BR = *(*int32)(unsafe.Add(a, uint32(oW)+uint32(_consts[64])))
	BS = m.Env.PyDict_SetItem(m, H, BQ, BR)
	a = m.M
	if !(0 <= BS) {
		v = n
		w = b
		x = aq
		y = H
		z = A
		goto c
	}
	oX = m.G1
	BT = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[80])))
	BU = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[30])))
	BV = m.Env.PyDict_SetItem(m, H, BT, BU)
	a = m.M
	if !(0 <= BV) {
		v = n
		w = b
		x = aq
		y = H
		z = A
		goto c
	}
	dw = m.G1
	BW = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[137])))
	BX = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[57])))
	BY = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[1])))
	BZ = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[142])))
	aQ = Fn6818(m, dw+780160, 0, BW, BX, BY, BZ)
	a = m.M
	if aQ == 0 {
		v = n
		w = b
		x = aq
		y = H
		z = A
		goto c
	}
	B0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aQ)
	a = m.M
	B1 = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(B1)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(aQ)+64)) = fv
	oY = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < oY {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(fv))) = oY + 1
ed:
	*(*int32)(unsafe.Add(a, uint32(aQ)+68)) = A
	oZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < oZ {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = oZ + 1
ee:
	*(*int32)(unsafe.Add(a, uint32(aQ)+76)) = H
	o0 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < o0 {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = o0 + 1
ef:
	o1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < o1 {
		goto cm
	}
	o2 = o1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = o2
	if o2 != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
cm:
	o3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < o3 {
		goto cn
	}
	o4 = o3 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = o4
	if o4 != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
cn:
	o5 = 0
	o6 = m.G1
	B2 = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[1])))
	B3 = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[137])))
	B4 = m.Env.PyDict_SetItem(m, B2, B3, aQ)
	a = m.M
	if !(o5 <= B4) {
		B = n
		C = b
		D = 296
		E = aQ
		F = 0
		G = o5
		goto e
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < o7 {
		goto co
	}
	o8 = o7 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = o8
	if o8 != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
co:
	B5 = m.G1
	B6 = *(*int32)(unsafe.Add(a, uint32(B5)+uint32(_consts[38])))
	aE = Fn6811(m, B6)
	a = m.M
	if aE == 0 {
		goto aD
	}
	ac = m.Env.PyDict_New(m)
	a = m.M
	if ac == 0 {
		v = n
		w = b
		x = 327
		y = 0
		z = aE
		goto c
	}
	o9 = 0
	dx = 327
	pa = m.G1
	B7 = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[143])))
	B8 = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[144])))
	B9 = m.Env.PyDict_SetItem(m, ac, B7, B8)
	a = m.M
	if B9 < o9 {
		ae = dx
		af = ac
		ag = o9
		ah = aE
		goto g
	}
	pb = 0
	pc = m.G1
	Ca = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[145])))
	Cb = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[146])))
	Cc = m.Env.PyDict_SetItem(m, ac, Ca, Cb)
	a = m.M
	if Cc < pb {
		ae = dx
		af = ac
		ag = pb
		ah = aE
		goto g
	}
	pd = 0
	pe = m.G1
	Cd = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[147])))
	Ce = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[52])))
	Cf = m.Env.PyDict_SetItem(m, ac, Cd, Ce)
	a = m.M
	if Cf < pd {
		ae = dx
		af = ac
		ag = pd
		ah = aE
		goto g
	}
	fw = 0
	pf = m.G1
	Cg = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[80])))
	Ch = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[52])))
	Ci = m.Env.PyDict_SetItem(m, ac, Cg, Ch)
	a = m.M
	if Ci < fw {
		ae = dx
		af = ac
		ag = fw
		ah = aE
		goto g
	}
	dy = m.G1
	Cj = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[148])))
	Ck = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[57])))
	Cl = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[1])))
	Cm = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[149])))
	bX = Fn6818(m, dy+780176, 8, Cj, Ck, Cl, Cm)
	a = m.M
	if bX == 0 {
		ae = dx
		af = ac
		ag = fw
		ah = aE
		goto g
	}
	Cn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bX)+76)) = ac
	dz = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dz {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = dz + 1
	if dz == 1073741823 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = dz
	if dz != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bX
	cx = Fn6812(m, aE, b+52, -2147483647)
	a = m.M
	pg = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < pg {
		goto cp
	}
	ph = pg + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = ph
	if ph != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
cp:
	pi = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < pi {
		goto cq
	}
	pj = pi + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = pj
	if pj != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
cq:
	if cx == 0 {
		goto aD
	}
	pk = 0
	pl = m.G1
	Co = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[1])))
	Cp = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[148])))
	Cq = m.Env.PyDict_SetItem(m, Co, Cp, cx)
	a = m.M
	if !(pk <= Cq) {
		B = n
		C = b
		D = 327
		E = cx
		F = 0
		G = pk
		goto e
	}
	pm = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < pm {
		goto cr
	}
	pn = pm + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = pn
	if pn != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
cr:
	Cr = m.G1
	Cs = *(*int32)(unsafe.Add(a, uint32(Cr)+uint32(_consts[38])))
	bY = Fn6811(m, Cs)
	a = m.M
	if bY == 0 {
		goto aE
	}
	po = 336
	aR = m.Env.PyDict_New(m)
	a = m.M
	if aR == 0 {
		pW = po
		pX = bY
		goto aA
	}
	pp = 0
	pq = m.G1
	Ct = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[143])))
	Cu = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[150])))
	Cv = m.Env.PyDict_SetItem(m, aR, Ct, Cu)
	a = m.M
	if Cv < pp {
		en = pp
		goto u
	}
	pr = 0
	ps = m.G1
	Cw = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[145])))
	Cx = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[151])))
	Cy = m.Env.PyDict_SetItem(m, aR, Cw, Cx)
	a = m.M
	if Cy < pr {
		en = pr
		goto u
	}
	fx = 0
	pt = m.G1
	Cz = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[80])))
	CA = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[52])))
	CB = m.Env.PyDict_SetItem(m, aR, Cz, CA)
	a = m.M
	if CB < fx {
		en = fx
		goto u
	}
	dA = m.G1
	CC = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[148])))
	CD = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[57])))
	CE = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[1])))
	CF = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[152])))
	bZ = Fn6818(m, dA+780192, 8, CC, CD, CE, CF)
	a = m.M
	if bZ == 0 {
		en = fx
		goto u
	}
	CG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bZ)+76)) = aR
	dB = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dB {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = dB + 1
	if dB == 1073741823 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = dB
	if dB != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bZ
	cy = Fn6812(m, bY, b+52, -2147483647)
	a = m.M
	pu = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < pu {
		goto cs
	}
	pv = pu + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = pv
	if pv != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
cs:
	pw = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < pw {
		goto ct
	}
	px = pw + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = px
	if px != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
ct:
	if cy == 0 {
		goto aE
	}
	py = 0
	pz = m.G1
	CH = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[1])))
	CI = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[148])))
	CJ = m.Env.PyDict_SetItem(m, CH, CI, cy)
	a = m.M
	if !(py <= CJ) {
		B = n
		C = b
		D = 336
		E = cy
		F = 0
		G = py
		goto e
	}
	pA = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < pA {
		goto cu
	}
	pB = pA + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = pB
	if pB != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
cu:
	X = m.Env.PyDict_New(m)
	a = m.M
	if X == 0 {
		d = 1
		c = b
		e = 344
		goto a
	}
	pC = 0
	dC = 344
	pD = m.G1
	CK = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[143])))
	CL = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[153])))
	CM = m.Env.PyDict_SetItem(m, X, CK, CL)
	a = m.M
	if !(pC <= CM) {
		B = n
		C = b
		D = dC
		E = X
		F = 0
		G = pC
		goto e
	}
	pE = 0
	pF = m.G1
	CN = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[145])))
	CO = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[154])))
	CP = m.Env.PyDict_SetItem(m, X, CN, CO)
	a = m.M
	if !(pE <= CP) {
		B = n
		C = b
		D = dC
		E = X
		F = 0
		G = pE
		goto e
	}
	pG = 0
	pH = m.G1
	CQ = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[147])))
	CR = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[155])))
	CS = m.Env.PyDict_SetItem(m, X, CQ, CR)
	a = m.M
	if !(pG <= CS) {
		B = n
		C = b
		D = dC
		E = X
		F = 0
		G = pG
		goto e
	}
	fy = 0
	pI = m.G1
	CT = *(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[80])))
	CU = *(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[52])))
	CV = m.Env.PyDict_SetItem(m, X, CT, CU)
	a = m.M
	if !(fy <= CV) {
		B = n
		C = b
		D = dC
		E = X
		F = 0
		G = fy
		goto e
	}
	dD = m.G1
	CW = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[148])))
	CX = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[57])))
	CY = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[1])))
	CZ = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[156])))
	ak = Fn6818(m, dD+780208, 8, CW, CX, CY, CZ)
	a = m.M
	if ak == 0 {
		B = n
		C = b
		D = dC
		E = X
		F = 0
		G = fy
		goto e
	}
	C0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ak)
	a = m.M
	em = 0
	C1 = m.G1
	C2 = *(*int32)(unsafe.Add(a, uint32(C1)+uint32(_consts[157])))
	pJ = m.Env.PyObject_CallObject(m, C2, em)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+56)) = pJ
	pK = 344
	if pJ == em {
		L = pK
		N = ak
		O = X
		P = em
		goto f
	}
	C3 = m.G1
	C4 = *(*int32)(unsafe.Add(a, uint32(C3)+uint32(_consts[58])))
	pL = Fn6811(m, C4)
	a = m.M
	if pL == 0 {
		L = 348
		N = ak
		O = X
		P = em
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(ak)+76)) = X
	C5 = *(*int32)(unsafe.Add(a, uint32(ak)+56))
	*(*int32)(unsafe.Add(a, uint32(C5)+8)) = pL
	C6 = m.G2
	*(*int32)(unsafe.Add(a, uint32(ak)+72)) = C6 + 4282
	dE = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dE {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = dE + 1
	if dE == 1073741823 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = dE
	if dE != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
Z:
	pM = 0
	pN = m.G1
	C7 = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[1])))
	C8 = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[148])))
	C9 = m.Env.PyDict_SetItem(m, C7, C8, ak)
	a = m.M
	if !(pM <= C9) {
		L = pK
		N = ak
		O = 0
		P = pM
		goto f
	}
	pO = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < pO {
		goto cv
	}
	pP = pO + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = pP
	if pP != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
cv:
	cz = m.Env.PyDict_New(m)
	a = m.M
	if cz == 0 {
		goto d
	}
	pQ = 0
	pR = m.G1
	Da = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[1])))
	Db = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[158])))
	Dc = m.Env.PyDict_SetItem(m, Da, Db, cz)
	a = m.M
	if !(pQ <= Dc) {
		L = 1
		N = cz
		O = 0
		P = pQ
		goto f
	}
	pS = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < pS {
		bf = b
		goto j
	}
	pT = pS + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = pT
	if pT != 0 {
		bf = b
		goto j
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
	bf = b
	goto j
cA:
	Dk = m.Env.PyErr_Occurred(m)
	a = m.M
	if Dk != 0 {
		bf = c
		goto j
	}
	Dl = m.G1
	Dm = m.G3
	Dn = *(*int32)(unsafe.Add(a, uint32(Dm)))
	m.Env.PyErr_SetString(m, Dn, Dl+25954)
	a = m.M
	bf = c
	goto j
cC:
	qJ = 0
	goto cD
}
func Fn6980(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aA, ur, b, c, us, ut, d7, ik, uu, uv, uw, ux, il, d8, uy, im int32
	var uz, uA, S, uB, in, io, uC, uD, uE, ip, uF, iq, ir, d9, is, it int32
	var iu, ea, eb, ec, ed, iv, uG, uH, ee, ef, iw, uI, eg, ix, iy, ci int32
	var iz, iA, iB, uJ, iC, eh, uK, iD, uL, uM, ac, uN, cj, ei, ck, iE int32
	var uO, iF, uP, uQ, iG, uR, uS, uT, uU, iH, iI, iJ, iK, ej, iL, iM int32
	var cl, iN, iO, iP, iQ, iR, uV, cm, iS, iT, ek, uW, iU, el, uX, iV int32
	var uY, uZ, F, em, en, iW, u0, u1, br, eo, iX, iY, iZ, u2, u3, u4 int32
	var u5, u6, u7, u8, u9, i0, i1, va, a4, i2, i3, i4, vb, i5, bs, ep int32
	var vc, i6, vd, ve, i7, cn, i8, i9, eq, ja, vf, jb, er, jc, vg, jd int32
	var vh, vi, je, vj, es, vk, bt, jf, jg, vl, vm, vn, jh, et, ji, eu int32
	var bu, ev, vo, a5, a6, vp, ew, vq, jj, vr, ex, vs, vt, vu, vv, vw int32
	var vx, vy, vz, bv, vA, jk, jl, vB, vC, vD, jm, vE, jn, T, ey, vF int32
	var jo, co, ez, vG, vH, vI, jp, jq, vJ, vK, jr, cp, js, jt, eA, ju int32
	var jv, jw, jx, vL, a7, eB, jy, jz, jA, eC, jB, jC, cq, vM, jD, jE int32
	var jF, eD, vN, jG, jH, vO, jI, eE, vP, jJ, vQ, vR, ad, jK, vS, vT int32
	var vU, vV, cr, jL, vW, jM, cs, jN, jO, jP, ct, eF, jQ, vX, jR, jS int32
	var a8, vY, vZ, jT, jU, jV, jW, aB, jX, v0, bw, v1, v2, v3, v4, v5 int32
	var am, jY, jZ, v6, v7, j0, bx, j1, j2, j3, j4, j5, eG, by, eH, j6 int32
	var j7, eI, v8, j8, j9, ka, eJ, v9, kb, kc, kd, wa, wb, wc, wd, ke int32
	var eK, a9, aC, we, cu, wf, aD, wg, wh, kf, kg, kh, eL, ki, kj, eM int32
	var wi, kk, kl, km, kn, eN, ko, kp, cv, wj, wk, kq, eO, kr, ks, eP int32
	var wl, kt, ku, ae, wm, eQ, aE, wn, kv, eR, kw, eS, kx, wo, aF, aG int32
	var aH, ky, kz, wp, eT, wq, bz, kA, kB, wr, ws, wt, kC, eU, kD, an int32
	var wu, kE, wv, kF, ww, wx, eV, kG, kH, eW, wy, wz, eX, eY, kI, kJ int32
	var eZ, e0, e1, kK, kL, cw, cx, kM, wA, wB, wC, cy, kN, kO, kP, e2 int32
	var kQ, kR, kS, kT, kU, kV, kW, kX, kY, kZ, k0, cz, wD, bA, wE, wF int32
	var wG, wH, wI, e3, k1, k2, wJ, ao, wK, wL, e4, bB, k3, k4, e5, e6 int32
	var k5, k6, aI, cA, cB, k7, wM, e7, wN, k8, k9, wO, la, wP, wQ, bC int32
	var e8, wR, lb, wS, lc, wT, wU, af, e9, ld, le, lf, wV, wW, bD, bE int32
	var lg, lh, fa, fb, li, lj, aJ, bF, cC, cD, wX, lk, ll, lm, wY, bG int32
	var ln, lo, cE, wZ, w0, w1, w2, fc, aK, w3, lp, fd, lq, fe, lr, w4 int32
	var aL, aM, aN, ff, cF, ls, lt, lu, lv, w5, w6, w7, w8, bH, w9, aO int32
	var xa, xb, xc, xd, xe, xf, lw, lx, ly, lz, lA, lB, lC, fg, fh, xg int32
	var ap, xh, xi, bI, bJ, lD, lE, fi, fj, lF, lG, aP, bK, cG, cH, ag int32
	var lH, lI, lJ, xj, xk, xl, xm, lK, lL, cI, xn, xo, xp, xq, fk, aQ int32
	var xr, lM, fl, lN, fm, lO, xs, cJ, cK, cL, fn, cM, lP, lQ, lR, lS int32
	var xt, xu, xv, xw, G, aR, lT, xx, xy, lU, lV, fo, lW, xz, fp, fq int32
	var lX, xA, lY, cN, lZ, l3, bL, xB, xC, xD, xE, l4, fr, l5, l6, xF int32
	var xG, xH, fs, l7, ft, l8, bM, l9, fu, fv, ma, mb, fw, O, fx, mc int32
	var md, me, xI, cO, mf, xJ, mg, xK, xL, bN, xM, xN, mh, mi, cP, xO int32
	var xP, fy, fz, fA, mj, mk, ml, xQ, xR, xS, xT, xU, fB, ba, bb, xV int32
	var bO, xW, xX, xY, xZ, x0, x1, fC, x2, mm, x3, x4, mn, bP, x5, mo int32
	var fD, x6, mp, x7, x8, U, x9, ya, yb, yc, mq, mr, ms, mt, mu, yd int32
	var ye, aq, mv, fE, yf, yg, fF, bQ, mw, mx, fG, fH, fI, my, mz, bc int32
	var cQ, cR, yh, aS, mA, yi, mB, mC, mD, mE, mF, fJ, mG, mH, cS, mI int32
	var mJ, yj, yk, yl, ym, cT, yn, yo, fK, mK, fL, mL, yp, yq, fM, mM int32
	var fN, mN, yr, ys, fO, mO, fP, mP, yt, yu, fQ, mQ, fR, yv, yw, yx int32
	var fS, mR, mS, cU, yy, yz, yA, mT, yB, yC, yD, fT, yE, yF, bR, fU int32
	var yG, yH, fV, bS, mU, mV, fW, fX, fY, mW, mX, bT, cV, cW, mY, cX int32
	var yI, mZ, m0, fZ, m1, cY, yJ, m2, f0, m3, m4, m5, yK, m6, f1, yL int32
	var m7, yM, yN, cZ, f2, f3, yO, yP, m8, f4, m9, na, nb, yQ, nc, nd int32
	var f5, yR, ne, yS, yT, nf, c0, f6, ng, nh, ni, yU, yV, nj, c1, yW int32
	var yX, nk, f7, yY, nl, f8, yZ, nm, y0, y1, V, y2, y3, y4, y5, nn int32
	var no, y6, np, f9, y7, nq, y8, y9, c2, ga, gb, za, zb, nr, gc, ns int32
	var nt, nu, zc, nv, nw, gd, zd, nx, ze, zf, ny, c3, ge, nz, nA, nB int32
	var c4, nC, zg, nD, zh, zi, zj, nE, zk, zl, c5, nF, nG, nH, zm, nI int32
	var gf, zn, nJ, zo, zp, ah, nK, zq, zr, zs, zt, c6, nL, zu, nM, c7 int32
	var nN, nO, nP, nQ, zv, zw, bU, gg, zx, zy, gh, gi, nR, nS, gj, gk int32
	var gl, nT, nU, c8, c9, gm, zz, da, zA, zB, nV, nW, nX, nY, nZ, gn int32
	var n0, n1, n2, n3, gp, n4, n5, n6, n7, zC, gq, zD, db, n8, n9, zE int32
	var zF, zG, oa, ob, oc, zH, gr, zI, dc, od, oe, zJ, zK, zL, of, og int32
	var gs, zM, zN, gt, gu, oh, oi, gv, gw, gx, oj, ok, dd, de, zO, zP int32
	var zQ, zR, zS, df, ol, om, gy, on, oo, gz, op, oq, or, os, dg, ot int32
	var ou, ov, ow, ox, zT, zU, ar, oy, gA, zV, zW, bd, gB, oz, oA, gC int32
	var gD, gE, oB, oC, bV, dh, di, zX, bW, oD, zY, oE, zZ, z0, oF, oG int32
	var gF, oH, oI, oJ, gG, oK, oL, z1, oM, oN, oO, oP, oQ, z2, gH, z3 int32
	var oR, oS, gI, z4, oT, oU, gJ, z5, oV, oW, gK, gL, oX, gM, oY, z6 int32
	var z7, oZ, gN, gO, o0, z8, z9, o1, gP, gQ, o2, Aa, Ab, o3, gR, dj int32
	var Ac, Ad, Ae, gS, o4, o5, Af, o6, Ag, Ah, be, o7, Ai, Aj, Ak, bX int32
	var Al, Am, gT, gU, o8, o9, gV, gW, gX, pa, pb, dk, dl, pc, An, Ao int32
	var Ap, Aq, gY, pd, pe, pf, pg, ph, gZ, pi, pj, g0, Ar, g1, g2, dm int32
	var pk, i, As, g3, aT, At, pl, g4, pm, g5, pn, Au, j, k, l, g6 int32
	var dn, po, pp, pq, pr, Av, Aw, Ax, Ay, bY, ps, pt, g7, pu, pv, g8 int32
	var pw, Az, px, g9, py, pz, pA, AA, ha, AB, bZ, pB, pC, AC, AD, AE int32
	var hb, bf, hc, hd, pD, pE, pF, do, pG, pH, he, pI, pJ, b0, AF, dp int32
	var AG, pK, AH, AI, W, pL, pM, AJ, AK, b1, hf, pN, pO, pP, AL, AM int32
	var AN, AO, AP, AQ, AR, AS, pQ, pR, AT, bg, AU, pS, AV, AW, X, pT int32
	var AX, AY, b2, hg, pU, pV, pW, AZ, A0, A1, A2, A3, A4, A5, A6, pX int32
	var pY, A7, bh, hh, pZ, p0, p1, A8, p2, p3, hi, A9, p4, Ba, Bb, p5 int32
	var hj, p6, p7, dq, p8, Bc, p9, Bd, Be, Bf, qa, qb, dr, qc, qd, Bg int32
	var b3, qe, qf, hk, qg, Bh, hl, Bi, ds, qh, qi, Bj, Bk, Bl, qj, qk int32
	var Bm, hm, Bn, dt, ql, qm, Bo, Bp, Bq, qn, hn, Br, Bs, ho, hp, qo int32
	var qp, hq, hr, hs, qq, qr, du, dv, Bt, Bu, Bv, Bw, Bx, dw, qs, qt int32
	var ht, qu, qv, hu, qw, qx, qy, hv, qz, qA, qB, By, qC, qD, hw, Bz int32
	var qE, BA, BB, qF, hx, qG, qH, qI, BC, qJ, hy, BD, qK, BE, BF, aU int32
	var qL, qM, qN, BG, BH, qO, hz, BI, qP, BJ, BK, hA, BL, qQ, hB, BM int32
	var qR, BN, BO, dx, qS, BP, qT, hC, qU, qV, hD, qW, qX, qY, dy, qZ int32
	var BQ, q0, BR, BS, b4, q1, BT, q2, BU, BV, BW, BX, hE, q3, q4, dz int32
	var q5, q6, q7, BY, q8, hF, BZ, q9, B0, B1, dA, hG, B2, B3, ra, hH int32
	var rb, rc, rd, B4, re, rf, hI, B5, rg, B6, B7, rh, hJ, ri, rj, rk int32
	var rl, rm, b5, rn, B8, ro, hK, B9, rp, Ca, Cb, hL, rq, Cc, hM, Cd int32
	var Ce, rr, rs, hN, rt, ru, hO, rv, rw, Cf, rx, hP, ry, rz, Cg, hQ int32
	var H, I, J, K, rA, Ch, rB, hR, Ci, rC, Cj, Ck, aV, aW, rD, rE int32
	var Cl, rF, rG, Cm, hS, Cn, b6, rH, rI, Co, Cp, Cq, hT, aX, Cr, Cs int32
	var hU, hV, rJ, rK, hW, hX, rL, rM, dB, dC, rN, Ct, Cu, Cv, dD, rO int32
	var rP, hY, rQ, rR, rS, Cw, Cx, rT, hZ, Cy, rU, Cz, CA, s, t, rV int32
	var CB, dE, CC, CD, CE, rW, CF, rX, rY, CG, CH, CI, CJ, rZ, r0, CK int32
	var r1, r2, CL, r3, CM, r4, CN, r5, CO, CP, CQ, CR, CS, CT, CU, CV int32
	var CW, CX, h0, CY, r6, CZ, r7, r8, r9, C0, sa, sb, C1, sc, C2, sd int32
	var se, C3, C4, sf, C5, sg, sh, b7, bi, C6, C7, si, sj, C8, sk, C9 int32
	var sl, Da, sm, Db, Dc, Dd, De, Df, Dg, Dh, Di, Dj, Dk, Dl, Y, Dm int32
	var sn, Dn, Do, b8, h1, so, sp, h2, sq, sr, ss, Dp, h3, h4, st, su int32
	var h5, h6, sv, Dq, Dr, dF, sw, Ds, sx, Dt, Du, h7, sy, Dv, Dw, h8 int32
	var sz, Dx, Dy, Dz, h9, ia, sA, sB, dG, aY, aZ, a0, a1, sC, sD, sE int32
	var sF, sG, sH, sI, n, o, p, q, r, dH, sJ, sK, C, D, v, E int32
	var P, sL, dI, sM, sN, sO, dJ, sP, sQ, sR, dK, sS, sT, sU, dL, sV int32
	var sW, sX, sY, DA, DB, DC, dM, DD, sZ, DE, DF, DG, s0, DH, DI, DJ int32
	var DK, a2, s1, s2, ib, s3, s4, s5, s6, s7, s8, DL, s9, DM, ta, DN int32
	var DO, Z, b9, as, bj, at, DP, DQ, DR, DS, DT, ic, tb, tc, DU, DV int32
	var DW, DX, id, bk, ai, aj, td, dN, te, tf, tg, th, ca, dO, ti, tj int32
	var dP, tk, tl, tm, dQ, tn, to, tp, dR, tq, tr, ts, tt, dS, tu, tv int32
	var tw, tx, ty, tz, tA, tB, L, aa, N, ak, Q, DY, tC, DZ, tD, D0 int32
	var D1, D2, tE, D3, D4, D5, D6, a3, tF, tG, ie, tH, tI, tJ, tK, tL int32
	var D7, dT, tM, tN, cb, cc, cd, bl, ce, tO, tP, au, dU, R, cf, dV int32
	var tQ, D8, D9, Ea, dW, tR, Eb, tS, tT, tU, dX, dY, bm, bn, bo, dZ int32
	var bp, d0, ig, tV, tW, tX, d, e, f, g, h, tY, w, x, y, u int32
	var z, A, B, d1, tZ, t0, bq, cg, av, ab, aw, ch, ax, d2, t1, t2 int32
	var d3, t3, t4, d4, t5, t6, d5, t7, t8, t9, ua, ub, uc, ud, ue, Ec int32
	var uf, al, ay, az, Ed, ug, uh int32
	var Ee, Ef, Eg, Eh, Ei, Ej, ui, ih, Ek, uj, ii, El float64
	var uk, d6, Em, En, ul, um, ij, Eo, Ep, un, uo, Eq, Er, up, uq int64
	_, _, _, _, _, _, _ = vY, xE, xH, xU, CW, Dj, Ea
	aA = 0
	ur = m.G0
	b = ur - 128
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aA
	us = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch us {
	case 0:
		goto c1
	case 1:
		goto c2
	case 2:
		goto c3
	case 3:
		goto c4
	case 4:
		goto c5
	case 5:
		goto c6
	case 6:
		goto c7
	default:
		ug = b
		uh = aA
	}
c8:
	m.G0 = ug + 128
	return uh
g:
	Ed = *(*int32)(unsafe.Add(a, uint32(az)+124))
	ug = az
	uh = Ed
	goto c8
e:
	*(*int32)(unsafe.Add(a, uint32(al)+56)) = -1
	Fn6833(m, al)
	a = m.M
	az = ay
	goto g
m:
	d2 = *(*int32)(unsafe.Add(a, uint32(ab)+116))
	if d2 == 0 {
		goto H
	}
	t1 = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < t1 {
		goto H
	}
	t2 = t1 + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = t2
	if t2 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
H:
	d3 = *(*int32)(unsafe.Add(a, uint32(ab)+112))
	if d3 == 0 {
		goto I
	}
	t3 = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < t3 {
		goto I
	}
	t4 = t3 + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = t4
	if t4 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
I:
	d4 = *(*int32)(unsafe.Add(a, uint32(ab)+108))
	if d4 == 0 {
		goto J
	}
	t5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < t5 {
		goto J
	}
	t6 = t5 + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = t6
	if t6 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
J:
	d5 = *(*int32)(unsafe.Add(a, uint32(ab)+104))
	if d5 == 0 {
		goto K
	}
	t7 = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < t7 {
		goto K
	}
	t8 = t7 + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = t8
	if t8 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
K:
	if av == 0 {
		goto L
	}
	t9 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < t9 {
		goto L
	}
	ua = t9 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ua
	if ua != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
L:
	if ax == 0 {
		goto M
	}
	ub = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ub {
		goto M
	}
	uc = ub + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = uc
	if uc != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
M:
	if aw == 0 {
		goto N
	}
	ud = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ud {
		goto N
	}
	ue = ud + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ue
	if ue != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
N:
	Ec = *(*int32)(unsafe.Add(a, uint32(cg)+88))
	if Ec == 0 {
		al = bq
		ay = ab
		goto e
	}
	uf = m.G1
	Fn6970(m)
	a = m.M
	Fn6820(m, uf+113061, ch, uf+1532)
	a = m.M
	al = bq
	ay = ab
	goto e
c:
	d1 = *(*int32)(unsafe.Add(a, uint32(u)+120))
	if d1 == 0 {
		bq = w
		cg = x
		av = y
		ab = u
		aw = z
		ch = A
		ax = B
		goto m
	}
	tZ = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < tZ {
		bq = w
		cg = x
		av = y
		ab = u
		aw = z
		ch = A
		ax = B
		goto m
	}
	t0 = tZ + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = t0
	if t0 != 0 {
		bq = w
		cg = x
		av = y
		ab = u
		aw = z
		ch = A
		ax = B
		goto m
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
	bq = w
	cg = x
	av = y
	ab = u
	aw = z
	ch = A
	ax = B
	goto m
a:
	tY = 0
	w = d
	x = e
	y = tY
	u = f
	z = g
	A = h
	B = tY
	goto c
aQ:
	tX = 0
	bq = l0
	cg = l1
	av = tV
	ab = b
	aw = tX
	ch = tW
	ax = tX
	goto m
O:
	tV = 0
	tW = ig
	goto aQ
w:
	d = l0
	e = l1
	f = b
	g = 0
	h = d0
	goto a
i:
	Fn6985(m, l1, aG, aF, aH)
	a = m.M
	d = l0
	e = l1
	f = b
	g = bA
	h = bp
	goto a
x:
	Fn6985(m, l1, aM, aL, aN)
	a = m.M
	d = l0
	e = l1
	f = b
	g = aO
	h = dZ
	goto a
j:
	Fn6985(m, l1, cK, cJ, cL)
	a = m.M
	w = l0
	x = l1
	y = 0
	u = b
	z = bm
	A = bn
	B = bo
	goto c
y:
	bm = dX
	bn = dY
	bo = 0
	goto j
z:
	dV = *(*int32)(unsafe.Add(a, uint32(cf)+48))
	if dV != 0 {
		goto c9
	}
	tQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(R))) = tQ + 70625
	D8 = m.G27
	D9 = *(*int32)(unsafe.Add(a, uint32(D8)))
	Ea = m.Env.PyErr_Format(m, D9, tQ+11197, R)
	a = m.M
	d = au
	e = dU
	f = R
	g = 0
	h = 216
	goto a
P:
	*(*int32)(unsafe.Add(a, uint32(bl)+116)) = 0
	tO = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < tO {
		au = cb
		dU = cc
		R = bl
		cf = ce
		goto z
	}
	tP = tO + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = tP
	if tP != 0 {
		au = cb
		dU = cc
		R = bl
		cf = ce
		goto z
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
	au = cb
	dU = cc
	R = bl
	cf = ce
	goto z
h:
	if Q == 0 {
		au = L
		dU = aa
		R = N
		cf = ak
		goto z
	}
	DY = m.G1
	tC = *(*int32)(unsafe.Add(a, uint32(DY)+uint32(_consts[159])))
	DZ = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	tD = *(*int32)(unsafe.Add(a, uint32(DZ)+64))
	if tD != 0 {
		goto da
	}
	D0 = m.Env.PyObject_Call(m, Q, tC, int32(0))
	a = m.M
	a3 = D0
aR:
	tF = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < tF {
		goto aS
	}
	tG = tF + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = tG
	if tG != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aS:
	ie = 0
	tH = 196
	if a3 == ie {
		d = L
		e = aa
		f = N
		g = ie
		h = tH
		goto a
	}
	tI = Fn6969(m, L, a3, N+124)
	a = m.M
	tJ = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < tJ {
		goto aT
	}
	tK = tJ + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = tK
	if tK != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aT:
	if tI == 1 {
		goto db
	}
	tL = 0
	if tI != 0 {
		w = L
		x = aa
		y = tL
		u = N
		z = ie
		A = tH
		B = tL
		goto c
	}
	D7 = *(*int32)(unsafe.Add(a, uint32(N)+124))
	*(*int32)(unsafe.Add(a, uint32(N)+124)) = 0
	cb = L
	cc = aa
	cd = D7
	bl = N
	ce = ak
	goto P
aU:
	m.Env.X_Py_Dealloc(m, tB)
	a = m.M
	L = l0
	aa = l1
	N = b
	ak = c
	Q = tA
	goto h
dc:
	dP = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if dP == 0 {
		goto Q
	}
	tk = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < tk {
		goto Q
	}
	tl = tk + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = tl
	if tl != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
Q:
	tm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = tm
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dQ == tm {
		goto R
	}
	tn = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < tn {
		goto R
	}
	to = tn + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = to
	if to != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
R:
	tp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = tp
	dR = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if dR == tp {
		goto S
	}
	tq = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < tq {
		goto S
	}
	tr = tq + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = tr
	if tr != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
S:
	ts = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ts
	tt = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	dS = *(*int32)(unsafe.Add(a, uint32(tt)))
	*(*int32)(unsafe.Add(a, uint32(tt))) = b9
	if dS == ts {
		goto T
	}
	tu = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < tu {
		goto T
	}
	tv = tu + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = tv
	if tv != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
T:
	if as == 0 {
		goto U
	}
	tw = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < tw {
		goto U
	}
	tx = tw + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = tx
	if tx != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
U:
	if at == 0 {
		L = l0
		aa = l1
		N = b
		ak = c
		Q = bj
		goto h
	}
	ty = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ty {
		L = l0
		aa = l1
		N = b
		ak = c
		Q = bj
		goto h
	}
	tz = ty + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = tz
	if tz != 0 {
		L = l0
		aa = l1
		N = b
		ak = c
		Q = bj
		goto h
	}
	tA = bj
	tB = at
	goto aU
k:
	td = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	dN = *(*int32)(unsafe.Add(a, uint32(td)))
	*(*int32)(unsafe.Add(a, uint32(td))) = bk
	if dN == 0 {
		goto V
	}
	te = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < te {
		goto V
	}
	tf = te + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = tf
	if tf != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
V:
	if ai == 0 {
		goto W
	}
	tg = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < tg {
		goto W
	}
	th = tg + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = th
	if th != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
W:
	ca = 0
	dO = 196
	if aj == ca {
		d = l0
		e = l1
		f = b
		g = ca
		h = dO
		goto a
	}
	ti = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ti {
		d = l0
		e = l1
		f = b
		g = ca
		h = dO
		goto a
	}
	tj = ti + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = tj
	if tj != 0 {
		d = l0
		e = l1
		f = b
		g = ca
		h = dO
		goto a
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	d = l0
	e = l1
	f = b
	g = ca
	h = dO
	goto a
X:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	DP = m.G31
	if Z == DP {
		goto aV
	}
	DQ = m.G30
	if Z == DQ {
		goto aV
	}
	DR = m.G5
	if Z != DR {
		goto dd
	}
aV:
	DS = m.G31
	ic = base.B2i32(Z == DS)
de:
	tb = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < tb {
		goto aW
	}
	tc = tb + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = tc
	if tc != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aW:
	if ic < 0 {
		bk = b9
		ai = as
		aj = at
		goto k
	}
	if ic != 0 {
		goto dc
	}
	DU = m.Env.PyThreadState_Get(m)
	a = m.M
	DV = *(*int32)(unsafe.Add(a, uint32(b)+104))
	DW = *(*int32)(unsafe.Add(a, uint32(b)+112))
	DX = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn6850(m, DU, DV, DW, DX)
	a = m.M
	id = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = id
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = id
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = id
	bk = b9
	ai = as
	aj = at
	goto k
d:
	sL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = sL
	dI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if dI == sL {
		goto Y
	}
	sM = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < sM {
		goto Y
	}
	sN = sM + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = sN
	if sN != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
Y:
	sO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = sO
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if dJ == sO {
		goto Z
	}
	sP = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < sP {
		goto Z
	}
	sQ = sP + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = sQ
	if sQ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
Z:
	sR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = sR
	dK = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dK == sR {
		goto aa
	}
	sS = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < sS {
		goto aa
	}
	sT = sS + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = sT
	if sT != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
aa:
	sU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = sU
	dL = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if dL == sU {
		goto ab
	}
	sV = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < sV {
		goto ab
	}
	sW = sV + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = sW
	if sW != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
ab:
	sX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = sX
	sY = m.G1
	Fn6820(m, sY+112816, P, sY+1532)
	a = m.M
	Fn6972(m, l1, b+104, b+112, b+116)
	a = m.M
	DA = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = DA
	DB = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = DB
	DC = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = DC
	dM = m.Env.PyTuple_FromArray(m, b+92, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dM
	if dM == sX {
		bk = C
		ai = D
		aj = E
		goto k
	}
	DD = *(*int32)(unsafe.Add(a, uint32(v)+4))
	sZ = *(*int32)(unsafe.Add(a, uint32(DD)+64))
	if sZ != 0 {
		goto df
	}
	DE = m.Env.PyObject_Call(m, v, dM, int32(0))
	a = m.M
	a2 = DE
aX:
	s1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < s1 {
		goto aY
	}
	s2 = s1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = s2
	if s2 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aY:
	ib = *(*int32)(unsafe.Add(a, uint32(b)+120))
	s3 = *(*int32)(unsafe.Add(a, uint32(ib)))
	if 1073741823 < s3 {
		goto aZ
	}
	s4 = s3 + -1
	*(*int32)(unsafe.Add(a, uint32(ib))) = s4
	if s4 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, ib)
	a = m.M
aZ:
	s5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = s5
	if a2 == s5 {
		bk = C
		ai = D
		aj = E
		goto k
	}
	s6 = Fn6969(m, l0, a2, b+124)
	a = m.M
	s7 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < s7 {
		goto a0
	}
	s8 = s7 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = s8
	if s8 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
a0:
	if s6 == 1 {
		goto dg
	}
	if s6 != 0 {
		bk = C
		ai = D
		aj = E
		goto k
	}
	DL = *(*int32)(unsafe.Add(a, uint32(b)+124))
	s9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = s9
	Z = DL
	b9 = C
	as = D
	bj = s9
	at = E
	goto X
b:
	dH = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if dH == 0 {
		C = n
		D = o
		v = p
		E = q
		P = r
		goto d
	}
	sJ = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < sJ {
		C = n
		D = o
		v = p
		E = q
		P = r
		goto d
	}
	sK = sJ + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = sK
	if sK != 0 {
		C = n
		D = o
		v = p
		E = q
		P = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
	C = n
	D = o
	v = p
	E = q
	P = r
	goto d
A:
	sC = 0
	*(*int32)(unsafe.Add(a, uint32(dG))) = sC
	if aZ == sC {
		goto ac
	}
	sD = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < sD {
		goto ac
	}
	sE = sD + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = sE
	if sE != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
ac:
	if aY == 0 {
		goto ad
	}
	sF = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < sF {
		goto ad
	}
	sG = sF + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = sG
	if sG != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
ad:
	if a1 == 0 {
		L = l0
		aa = l1
		N = b
		ak = c
		Q = a0
		goto h
	}
	sH = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < sH {
		L = l0
		aa = l1
		N = b
		ak = c
		Q = a0
		goto h
	}
	sI = sH + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = sI
	if sI == 0 {
		tA = a0
		tB = a1
		goto aU
	}
	L = l0
	aa = l1
	N = b
	ak = c
	Q = a0
	goto h
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = hQ
	rA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = rA
	Ch = m.G1
	rB = *(*int32)(unsafe.Add(a, uint32(Ch)+uint32(_consts[160])))
	hR = *(*int32)(unsafe.Add(a, uint32(c)+44))
	Ci = *(*int32)(unsafe.Add(a, uint32(hR)+4))
	rC = *(*int32)(unsafe.Add(a, uint32(Ci)+72))
	if rC == rA {
		goto dh
	}
	Cj = m.T0[rC].(func(*base.Module, int32, int32) int32)(m, hR, rB)
	a = m.M
	aV = Cj
di:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aV
	aW = 207
	if aV == 0 {
		n = H
		o = I
		p = J
		q = K
		r = aW
		goto b
	}
	rD = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < rD {
		goto a1
	}
	rE = rD + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = rE
	if rE != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	Cl = m.G5
	if aV == Cl {
		goto dj
	}
	rF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = rF
	rG = m.G1
	Cm = *(*int32)(unsafe.Add(a, uint32(rG)+uint32(_consts[1])))
	hS = *(*int32)(unsafe.Add(a, uint32(rG)+uint32(_consts[42])))
	Cn = *(*int32)(unsafe.Add(a, uint32(hS)+12))
	b6 = m.Env.X_PyDict_GetItem_KnownHash(m, Cm, hS, Cn)
	a = m.M
	if b6 == rF {
		goto dk
	}
	rH = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < rH {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = rH + 1
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b6
	aX = b6
dm:
	Cr = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	Cs = m.G43
	if Cr == Cs {
		goto dn
	}
	dB = b + 96
	dC = -2147483648
af:
	rN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = rN
	Ct = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Ct
	Cu = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Cv = Fn6812(m, Cu, dB, dC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Cv
	dD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if dD == rN {
		goto ag
	}
	rO = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < rO {
		goto ag
	}
	rP = rO + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = rP
	if rP != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	hY = *(*int32)(unsafe.Add(a, uint32(b)+112))
	rQ = *(*int32)(unsafe.Add(a, uint32(hY)))
	if 1073741823 < rQ {
		goto a2
	}
	rR = rQ + -1
	*(*int32)(unsafe.Add(a, uint32(hY))) = rR
	if rR != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, hY)
	a = m.M
a2:
	rS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = rS
	Cw = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if Cw == rS {
		n = H
		o = I
		p = J
		q = K
		r = aW
		goto b
	}
	Cx = m.G1
	rT = *(*int32)(unsafe.Add(a, uint32(Cx)+uint32(_consts[160])))
	hZ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	Cy = *(*int32)(unsafe.Add(a, uint32(hZ)+4))
	rU = *(*int32)(unsafe.Add(a, uint32(Cy)+72))
	if rU == 0 {
		goto do
	}
	Cz = m.T0[rU].(func(*base.Module, int32, int32) int32)(m, hZ, rT)
	a = m.M
	s = Cz
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	if s == 0 {
		n = H
		o = I
		p = J
		q = K
		r = aW
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+116))
	rV = *(*int32)(unsafe.Add(a, uint32(t)+4))
	CB = m.G35
	if rV != CB {
		goto dq
	}
	dE = *(*int32)(unsafe.Add(a, uint32(s)+4))
	CC = m.G35
	if dE != CC {
		goto dr
	}
	Ei = *(*float64)(unsafe.Add(a, uint32(s)+8))
	Ej = *(*float64)(unsafe.Add(a, uint32(t)+8))
	CD = m.Env.PyFloat_FromDouble(m, base.F64_add(Ei, Ej))
	a = m.M
	Y = CD
f:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Y
	if Y == 0 {
		n = H
		o = I
		p = J
		q = K
		r = aW
		goto b
	}
a3:
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	so = *(*int32)(unsafe.Add(a, uint32(h1)))
	if 1073741823 < so {
		goto a4
	}
	sp = so + -1
	*(*int32)(unsafe.Add(a, uint32(h1))) = sp
	if sp != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, h1)
	a = m.M
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	h2 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	sq = *(*int32)(unsafe.Add(a, uint32(h2)))
	if 1073741823 < sq {
		goto a5
	}
	sr = sq + -1
	*(*int32)(unsafe.Add(a, uint32(h2))) = sr
	if sr != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, h2)
	a = m.M
a5:
	ss = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ss
	Dp = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ss
	h3 = Dp
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h3
	h4 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h3
	st = *(*int32)(unsafe.Add(a, uint32(h4)))
	if 1073741823 < st {
		goto a6
	}
	su = st + -1
	*(*int32)(unsafe.Add(a, uint32(h4))) = su
	if su != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, h4)
	a = m.M
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	h5 = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h5
	if h5 != 0 {
		goto dt
	}
	C = H
	D = I
	v = J
	E = K
	P = 209
	goto d
a7:
	do = *(*int32)(unsafe.Add(a, uint32(b)+120))
	pG = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < pG {
		goto a8
	}
	pH = pG + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = pH
	if pH != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	he = *(*int32)(unsafe.Add(a, uint32(b)+116))
	pI = *(*int32)(unsafe.Add(a, uint32(he)))
	if 1073741823 < pI {
		goto a9
	}
	pJ = pI + -1
	*(*int32)(unsafe.Add(a, uint32(he))) = pJ
	if pJ != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, he)
	a = m.M
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	AF = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(AF)+72))
	if do != pF {
		goto du
	}
	AG = m.G1
	pK = *(*int32)(unsafe.Add(a, uint32(AG)+uint32(_consts[161])))
	if dp == 0 {
		goto dv
	}
	AH = m.T0[dp].(func(*base.Module, int32, int32) int32)(m, b0, pK)
	a = m.M
	W = AH
dw:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = W
	pL = 199
	if W == 0 {
		n = j
		o = k
		p = i
		q = l
		r = pL
		goto b
	}
	pM = *(*int32)(unsafe.Add(a, uint32(W)+4))
	AJ = m.G36
	AK = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(AK)+uint32(_consts[8])))
	if pM != AJ {
		goto dx
	}
	hf = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if hf&1 == 0 {
		goto dy
	}
	pN = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < pN {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = pN + 1
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b1
dA:
	hv = *(*int32)(unsafe.Add(a, uint32(b)+116))
	qz = *(*int32)(unsafe.Add(a, uint32(hv)))
	if 1073741823 < qz {
		goto ba
	}
	qA = qz + -1
	*(*int32)(unsafe.Add(a, uint32(hv))) = qA
	if qA != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, hv)
	a = m.M
ba:
	qB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = qB
	By = m.G1
	qC = *(*int32)(unsafe.Add(a, uint32(By)+uint32(_consts[161])))
	qD = *(*int32)(unsafe.Add(a, uint32(b)+120))
	hw = *(*int32)(unsafe.Add(a, uint32(c)+44))
	Bz = *(*int32)(unsafe.Add(a, uint32(hw)+4))
	qE = *(*int32)(unsafe.Add(a, uint32(Bz)+76))
	if qE == qB {
		goto dB
	}
	BA = m.T0[qE].(func(*base.Module, int32, int32, int32) int32)(m, hw, qC, qD)
	a = m.M
	qF = BA
dC:
	if qF < 0 {
		n = j
		o = k
		p = i
		q = l
		r = pL
		goto b
	}
	hx = *(*int32)(unsafe.Add(a, uint32(b)+120))
	qG = *(*int32)(unsafe.Add(a, uint32(hx)))
	if 1073741823 < qG {
		goto bb
	}
	qH = qG + -1
	*(*int32)(unsafe.Add(a, uint32(hx))) = qH
	if qH != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, hx)
	a = m.M
bb:
	qI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = qI
	BC = m.G1
	qJ = *(*int32)(unsafe.Add(a, uint32(BC)+uint32(_consts[162])))
	hy = *(*int32)(unsafe.Add(a, uint32(c)+44))
	BD = *(*int32)(unsafe.Add(a, uint32(hy)+4))
	qK = *(*int32)(unsafe.Add(a, uint32(BD)+72))
	if qK == qI {
		goto dD
	}
	BE = m.T0[qK].(func(*base.Module, int32, int32) int32)(m, hy, qJ)
	a = m.M
	aU = BE
dE:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aU
	qL = 200
	if aU == 0 {
		C = j
		D = k
		v = i
		E = l
		P = qL
		goto d
	}
	qM = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < qM {
		goto bc
	}
	qN = qM + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = qN
	if qN != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	BG = m.G5
	if aU == BG {
		goto bd
	}
	BH = m.G1
	qO = *(*int32)(unsafe.Add(a, uint32(BH)+uint32(_consts[163])))
	hz = *(*int32)(unsafe.Add(a, uint32(c)+44))
	BI = *(*int32)(unsafe.Add(a, uint32(hz)+4))
	qP = *(*int32)(unsafe.Add(a, uint32(BI)+72))
	if qP == 0 {
		goto dF
	}
	BJ = m.T0[qP].(func(*base.Module, int32, int32) int32)(m, hz, qO)
	a = m.M
	hA = BJ
dG:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = hA
	if hA == 0 {
		C = j
		D = k
		v = i
		E = l
		P = qL
		goto d
	}
	BL = m.G1
	qQ = *(*int32)(unsafe.Add(a, uint32(BL)+uint32(_consts[162])))
	hB = *(*int32)(unsafe.Add(a, uint32(c)+44))
	BM = *(*int32)(unsafe.Add(a, uint32(hB)+4))
	qR = *(*int32)(unsafe.Add(a, uint32(BM)+72))
	if qR == 0 {
		goto dH
	}
	BN = m.T0[qR].(func(*base.Module, int32, int32) int32)(m, hB, qQ)
	a = m.M
	dx = BN
dI:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dx
	qS = 200
	if dx == 0 {
		n = j
		o = k
		p = i
		q = l
		r = qS
		goto b
	}
	BP = *(*int32)(unsafe.Add(a, uint32(b)+120))
	qT = Fn6988(m, BP, dx)
	a = m.M
	if qT < 0 {
		n = j
		o = k
		p = i
		q = l
		r = qS
		goto b
	}
	hC = *(*int32)(unsafe.Add(a, uint32(b)+120))
	qU = *(*int32)(unsafe.Add(a, uint32(hC)))
	if 1073741823 < qU {
		goto be
	}
	qV = qU + -1
	*(*int32)(unsafe.Add(a, uint32(hC))) = qV
	if qV != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, hC)
	a = m.M
be:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	hD = *(*int32)(unsafe.Add(a, uint32(b)+116))
	qW = *(*int32)(unsafe.Add(a, uint32(hD)))
	if 1073741823 < qW {
		goto bf
	}
	qX = qW + -1
	*(*int32)(unsafe.Add(a, uint32(hD))) = qX
	if qX != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, hD)
	a = m.M
bf:
	qY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = qY
	if qT == qY {
		goto bd
	}
	dy = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dy
	qZ = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < qZ {
		q0 = dy
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = qZ + 1
	BQ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	q0 = BQ
dJ:
	BR = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = BR
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = q0
	BS = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(BS)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b4
	if b4 == 0 {
		goto dK
	}
	q1 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < q1 {
		q2 = b4
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = q1 + 1
	BT = *(*int32)(unsafe.Add(a, uint32(b)+104))
	q2 = BT
dL:
	BU = m.G1
	BV = *(*int32)(unsafe.Add(a, uint32(BU)+uint32(_consts[165])))
	BW = m.Env.PyObject_VectorcallMethod(m, BV, b+92, int32(-2147483647), q2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = BW
	BX = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn6794(m, BX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	hE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	q3 = *(*int32)(unsafe.Add(a, uint32(hE)))
	if 1073741823 < q3 {
		goto bg
	}
	q4 = q3 + -1
	*(*int32)(unsafe.Add(a, uint32(hE))) = q4
	if q4 != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, hE)
	a = m.M
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	dz = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if dz != 0 {
		goto dM
	}
dK:
	n = j
	o = k
	p = i
	q = l
	r = 201
	goto b
ah:
	n = j
	o = k
	p = i
	q = l
	r = 198
	goto b
B:
	hc = 0
	hd = 196
	pD = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < pD {
		d = l0
		e = l1
		f = b
		g = hc
		h = hd
		goto a
	}
	pE = pD + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = pE
	if pE != 0 {
		d = l0
		e = l1
		f = b
		g = hc
		h = hd
		goto a
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	d = l0
	e = l1
	f = b
	g = hc
	h = hd
	goto a
C:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	As = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	g3 = As
dN:
	aT = *(*int32)(unsafe.Add(a, uint32(g3)))
	if aT == 0 {
		goto dO
	}
	At = m.G5
	if aT != At {
		goto dP
	}
dO:
	pl = *(*int32)(unsafe.Add(a, uint32(g3)+4))
	if pl != 0 {
		g3 = pl
		goto dN
	}
	g4 = 0
	j = g4
	k = g4
	l = g4
dQ:
	g6 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dn = *(*int32)(unsafe.Add(a, uint32(c)+16))
	po = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	pp = *(*int32)(unsafe.Add(a, uint32(po)+52))
	pq = *(*int32)(unsafe.Add(a, uint32(po)+56))
	if pq == 0 {
		goto bh
	}
	pr = *(*int32)(unsafe.Add(a, uint32(pq)+4))
	if pr == 0 {
		goto bh
	}
	Av = m.T0[pr].(func(*base.Module, int32, int32) int32)(m, dn, g6)
	a = m.M
	bY = Av
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bY
	if bY == 0 {
		goto ah
	}
	ps = 0
	pt = Fn6952(m, bY, ps, ps)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = pt
	if pt != 0 {
		goto dR
	}
	C = j
	D = k
	v = i
	E = l
	P = 198
	goto d
bj:
	if 1073741823 < g2 {
		i = dm
		goto C
	}
	pk = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(g1))) = pk
	if pk != 0 {
		i = dm
		goto C
	}
	m.Env.X_Py_Dealloc(m, g1)
	a = m.M
	i = dm
	goto C
dS:
	o7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = o7
	Ai = m.G1
	Aj = *(*int32)(unsafe.Add(a, uint32(c)+40))
	Ak = *(*int32)(unsafe.Add(a, uint32(Ai)+uint32(_consts[166])))
	bX = Fn6991(m, Aj, Ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bX
	if bX == o7 {
		bf = be
		goto B
	}
	Al = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	Am = m.G43
	if Al == Am {
		goto dT
	}
	dk = -2147483648
	dl = ae
ai:
	pc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = pc
	An = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = An
	Ao = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Ap = Fn6812(m, Ao, dl, dk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Ap
	Aq = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn6794(m, Aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = pc
	gY = *(*int32)(unsafe.Add(a, uint32(b)+120))
	pd = *(*int32)(unsafe.Add(a, uint32(gY)))
	if 1073741823 < pd {
		goto bk
	}
	pe = pd + -1
	*(*int32)(unsafe.Add(a, uint32(gY))) = pe
	if pe != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, gY)
	a = m.M
bk:
	pf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = pf
	pg = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if pg == pf {
		bf = be
		goto B
	}
	ph = Fn6969(m, l0, pg, b+124)
	a = m.M
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	pi = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if 1073741823 < pi {
		goto bl
	}
	pj = pi + -1
	*(*int32)(unsafe.Add(a, uint32(gZ))) = pj
	if pj != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, gZ)
	a = m.M
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if ph == 1 {
		goto dU
	}
	if ph != 0 {
		bf = be
		goto B
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	Ar = *(*int32)(unsafe.Add(a, uint32(g0)))
	g1 = g0
	g2 = Ar
	dm = be
	goto bj
bm:
	d = l0
	e = l1
	f = b
	g = 0
	h = 196
	goto a
bn:
	Ag = m.G1
	Ah = *(*int32)(unsafe.Add(a, uint32(Ag)+uint32(_consts[167])))
	be = Fn6991(m, o6, Ah)
	a = m.M
	if be != 0 {
		goto dS
	}
	goto bm
dV:
	oP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = oP
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)))
	if 1073741823 < oQ {
		goto dW
	}
	z2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(z2))) = oQ + 1
dW:
	gH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	z3 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = z3
	oR = *(*int32)(unsafe.Add(a, uint32(gH)))
	if 1073741823 < oR {
		goto bo
	}
	oS = oR + -1
	*(*int32)(unsafe.Add(a, uint32(gH))) = oS
	if oS != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, gH)
	a = m.M
bo:
	gI = *(*int32)(unsafe.Add(a, uint32(c)+40))
	z4 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = z4
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	oT = *(*int32)(unsafe.Add(a, uint32(gI)))
	if 1073741823 < oT {
		goto bp
	}
	oU = oT + -1
	*(*int32)(unsafe.Add(a, uint32(gI))) = oU
	if oU != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, gI)
	a = m.M
bp:
	gJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	z5 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = z5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	oV = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < oV {
		goto bq
	}
	oW = oV + -1
	*(*int32)(unsafe.Add(a, uint32(gJ))) = oW
	if oW != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, gJ)
	a = m.M
bq:
	gK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gK
	gL = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gL
	oX = 186
	if gL == gK {
		d = l0
		e = l1
		f = b
		g = gK
		h = oX
		goto a
	}
	gM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	oY = *(*int32)(unsafe.Add(a, uint32(gM)))
	if 1073741823 < oY {
		oZ = gM
		gN = gL
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(gM))) = oY + 1
	z6 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	z7 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	oZ = z6
	gN = z7
dX:
	*(*int32)(unsafe.Add(a, uint32(gN)+16)) = oZ
	gO = *(*int32)(unsafe.Add(a, uint32(c)+40))
	o0 = *(*int32)(unsafe.Add(a, uint32(gO)))
	if 1073741823 < o0 {
		o1 = gO
		gP = gN
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(gO))) = o0 + 1
	z8 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	z9 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	o1 = z8
	gP = z9
dY:
	*(*int32)(unsafe.Add(a, uint32(gP)+20)) = o1
	gQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	o2 = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if 1073741823 < o2 {
		o3 = gQ
		gR = gP
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(gQ))) = o2 + 1
	Aa = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Ab = *(*int32)(unsafe.Add(a, uint32(b)+104))
	o3 = Aa
	gR = Ab
dZ:
	*(*int32)(unsafe.Add(a, uint32(gR)+24)) = o3
	dj = 0
	Ac = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Ad = *(*int32)(unsafe.Add(a, uint32(c)+32))
	Ae = m.Env.PyObject_SetItem(m, Ac, Ad, gR)
	a = m.M
	if Ae < dj {
		w = l0
		x = l1
		y = dj
		u = b
		z = dj
		A = oX
		B = dj
		goto c
	}
	gS = *(*int32)(unsafe.Add(a, uint32(b)+104))
	o4 = *(*int32)(unsafe.Add(a, uint32(gS)))
	if 1073741823 < o4 {
		goto br
	}
	o5 = o4 + -1
	*(*int32)(unsafe.Add(a, uint32(gS))) = o5
	if o5 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, gS)
	a = m.M
br:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	Af = *(*int32)(unsafe.Add(a, uint32(c)+40))
	o6 = Af
	goto bn
bs:
	w = l0
	x = l1
	y = oN
	u = b
	z = oO
	A = f7
	B = 0
	goto c
bt:
	ow = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ow {
		goto bu
	}
	ox = ow + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ox
	if ox != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bu:
	zT = m.G31
	zU = m.G30
	if ov != 0 {
		goto d0
	}
	ar = zT
d1:
	oy = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < oy {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = oy + 1
d2:
	gA = *(*int32)(unsafe.Add(a, uint32(b)+104))
	zV = *(*int32)(unsafe.Add(a, uint32(gA)+4))
	zW = m.G43
	if zV == zW {
		goto d3
	}
	bV = 0
	dh = -2147483648
	di = ae
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bV
	zX = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(zX)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bW
	if bW == 0 {
		oM = ar
		goto d4
	}
	oD = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < oD {
		oE = bW
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = oD + 1
	zY = *(*int32)(unsafe.Add(a, uint32(b)+120))
	oE = zY
d5:
	zZ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	z0 = m.Env.PyObject_Vectorcall(m, zZ, di, dh, oE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = z0
	Fn6794(m, bV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	oF = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < oF {
		goto bv
	}
	oG = oF + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = oG
	if oG != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bv:
	gF = *(*int32)(unsafe.Add(a, uint32(b)+120))
	oH = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741823 < oH {
		goto bw
	}
	oI = oH + -1
	*(*int32)(unsafe.Add(a, uint32(gF))) = oI
	if oI != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, gF)
	a = m.M
bw:
	oJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = oJ
	gG = *(*int32)(unsafe.Add(a, uint32(b)+104))
	oK = *(*int32)(unsafe.Add(a, uint32(gG)))
	if 1073741823 < oK {
		goto bx
	}
	oL = oK + -1
	*(*int32)(unsafe.Add(a, uint32(gG))) = oL
	if oL != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, gG)
	a = m.M
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	z1 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if z1 != 0 {
		goto dV
	}
	oM = oJ
d4:
	oN = oM
	oO = 0
	goto bs
by:
	oc = m.G1
	zH = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[1])))
	gr = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[52])))
	zI = *(*int32)(unsafe.Add(a, uint32(gr)+12))
	dc = m.Env.X_PyDict_GetItem_KnownHash(m, zH, gr, zI)
	a = m.M
	if dc == 0 {
		goto d6
	}
	od = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < od {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = od + 1
d7:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dc
d8:
	gs = *(*int32)(unsafe.Add(a, uint32(b)+104))
	zM = *(*int32)(unsafe.Add(a, uint32(gs)+4))
	zN = m.G43
	if zM == zN {
		goto d9
	}
	dd = b + 96
	de = -2147483646
ak:
	zO = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = zO
	zP = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = zP
	zQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = zQ
	zR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	zS = Fn6812(m, zR, dd, de)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = zS
	df = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if df == 0 {
		goto al
	}
	ol = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < ol {
		goto al
	}
	om = ol + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = om
	if om != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	gy = *(*int32)(unsafe.Add(a, uint32(b)+120))
	on = *(*int32)(unsafe.Add(a, uint32(gy)))
	if 1073741823 < on {
		goto bz
	}
	oo = on + -1
	*(*int32)(unsafe.Add(a, uint32(gy))) = oo
	if oo != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, gy)
	a = m.M
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	gz = *(*int32)(unsafe.Add(a, uint32(b)+104))
	op = *(*int32)(unsafe.Add(a, uint32(gz)))
	if 1073741823 < op {
		goto bA
	}
	oq = op + -1
	*(*int32)(unsafe.Add(a, uint32(gz))) = oq
	if oq != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, gz)
	a = m.M
bA:
	or = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = or
	os = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if os != 0 {
		goto ea
	}
	d = l0
	e = l1
	f = b
	g = or
	h = 194
	goto a
eb:
	n9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if n9 == 0 {
		goto bB
	}
	zE = m.G11
	zF = *(*int32)(unsafe.Add(a, uint32(zE)))
	zG = m.Env.PyErr_GivenExceptionMatches(m, n9, zF)
	a = m.M
	if zG != 0 {
		goto ec
	}
	oa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = oa
	d = l0
	e = l1
	f = b
	g = oa
	h = 194
	goto a
ed:
	Fn6843(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	az = b
	goto g
am:
	n6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = n6
	n7 = m.G1
	zC = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[1])))
	gq = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[36])))
	zD = *(*int32)(unsafe.Add(a, uint32(gq)+12))
	db = m.Env.X_PyDict_GetItem_KnownHash(m, zC, gq, zD)
	a = m.M
	if db == n6 {
		goto eb
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < n8 {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = n8 + 1
ee:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = db
	goto by
ef:
	er = *(*int32)(unsafe.Add(a, uint32(c)+8))
	jc = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < jc {
		jd = er
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(er))) = jc + 1
	vg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	jd = vg
eg:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = jd
	vh = *(*int32)(unsafe.Add(a, uint32(c)+36))
	vi = *(*int32)(unsafe.Add(a, uint32(vh)+8))
	if vi == 0 {
		goto eh
	}
	je = m.G1
	vj = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[1])))
	es = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[58])))
	vk = *(*int32)(unsafe.Add(a, uint32(es)+12))
	bt = m.Env.X_PyDict_GetItem_KnownHash(m, vj, es, vk)
	a = m.M
	if bt == 0 {
		goto ei
	}
	jf = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < jf {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = jf + 1
ej:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bt
	ji = bt
ek:
	eu = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eu
	bu = 148
	if eu == 0 {
		d0 = bu
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(eu)+16)) = ji
	ev = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ev
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ev
	vo = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	a6 = *(*int32)(unsafe.Add(a, uint32(vo)+uint32(_consts[169])))
	if a6 == ev {
		goto bC
	}
	vp = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(vp)+uint32(_consts[170])))
	if ew == 4 {
		goto el
	}
	switch ew + -128 {
	case 0:
		goto em
	case 1:
		goto bC
	case 2:
		goto en
	default:
	}
	switch ew + -1 {
	case 0:
		goto eo
	default:
	case 2:
		goto ep
	}
bC:
	vz = m.G0
	bv = vz - 16
	m.G0 = bv
	vA = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(vA)+uint32(_consts[171])))
	if jk != 0 {
		jm = jk
		goto eq
	}
	jl = 0
	vB = Fn6998(m)
	a = m.M
	if vB < jl {
		jn = jl
		goto er
	}
	vC = m.G1
	vD = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[171])))
	jm = vD
eq:
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = a5
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = 0
	vE = Fn6812(m, jm, bv+12, -2147483647)
	a = m.M
	jn = vE
er:
	m.G0 = bv + 16
	T = jn
n:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = T
	if T == 0 {
		d0 = bu
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	ey = m.G1
	vF = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = vF
	jo = b + 96
	co = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[172])))
	ez = *(*int32)(unsafe.Add(a, uint32(co)+4))
	vG = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[173])))
	if ez != vG {
		goto es
	}
	jp = 24
et:
	jq = *(*int32)(unsafe.Add(a, uint32(co+jp)))
	if jq == 0 {
		goto bD
	}
	vJ = m.T0[jq].(func(*base.Module, int32, int32, int32, int32) int32)(m, co, jo, -2147483646, 0)
	a = m.M
	jr = vJ
eu:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = jr
	cp = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if cp == 0 {
		goto an
	}
	js = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < js {
		goto an
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = jt
	if jt != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
an:
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eA
	ju = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ju {
		goto bE
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = jv
	if jv != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bE:
	jw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = jw
	jx = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if jx == jw {
		d = l0
		e = l1
		f = b
		g = eA
		h = bu
		goto a
	}
	vL = *(*int32)(unsafe.Add(a, uint32(b)+112))
	a7 = m.Env.PyNumber_Add(m, vL, jx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a7
	if a7 == 0 {
		d = l0
		e = l1
		f = b
		g = eA
		h = bu
		goto a
	}
	eB = *(*int32)(unsafe.Add(a, uint32(b)+112))
	jy = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < jy {
		goto bF
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = jz
	if jz != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
bF:
	jA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = jA
	eC = *(*int32)(unsafe.Add(a, uint32(b)+116))
	jB = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < jB {
		goto bG
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = jC
	if jC != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
bG:
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cq
	vM = *(*int32)(unsafe.Add(a, uint32(c)+32))
	jD = m.Env.PyNumber_InPlaceAdd(m, vM, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = jD
	if jD == cq {
		w = l0
		x = l1
		y = cq
		u = b
		z = jA
		A = bu
		B = cq
		goto c
	}
	jE = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < jE {
		goto bH
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = jF
	if jF != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bH:
	eD = *(*int32)(unsafe.Add(a, uint32(c)+32))
	vN = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = vN
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	jG = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < jG {
		goto bI
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = jH
	if jH != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
eh:
	vO = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(vO)+uint32(_consts[174])))
	eE = *(*int32)(unsafe.Add(a, uint32(c)+44))
	vP = *(*int32)(unsafe.Add(a, uint32(eE)+4))
	jJ = *(*int32)(unsafe.Add(a, uint32(vP)+72))
	if jJ == 0 {
		goto ev
	}
	vQ = m.T0[jJ].(func(*base.Module, int32, int32) int32)(m, eE, jI)
	a = m.M
	ad = vQ
ew:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ad
	jK = 150
	if ad == 0 {
		d0 = jK
		goto w
	}
	vS = m.G31
	if ad == vS {
		goto bJ
	}
	vT = m.G30
	if ad == vT {
		goto bJ
	}
	vU = m.G5
	if ad != vU {
		goto ex
	}
bJ:
	vV = m.G31
	jM = base.B2i32(ad != vV)
	cs = ad
ey:
	jN = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < jN {
		goto bK
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = jO
	if jO != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if jM != 0 {
		goto bL
	}
	jP = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[175])))
	eF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[176])))
	if jQ < 1 {
		goto bM
	}
	vX = *(*int32)(unsafe.Add(a, uint32(ct)+16))
	if vX != 24 {
		goto bM
	}
	jR = m.G1
	jS = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[176]))) = jS
	a8 = *(*int32)(unsafe.Add(a, uint32(jR+965044+jS<<2)+1224))
	ij = 0
	*(*int64)(unsafe.Add(a, uint32(a8)+16)) = ij
	*(*int64)(unsafe.Add(a, uint32(a8)+8)) = ij
	*(*int64)(unsafe.Add(a, uint32(a8))) = ij
	vY = m.Env.PyObject_Init(m, a8, ct)
	a = m.M
	m.Env.PyObject_GC_Track(m, a8)
	a = m.M
	aB = a8
ez:
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = eF
	jX = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < jX {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(eF))) = jX + 1
eA:
	v0 = m.G2
	bw = m.G1
	v1 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[13])))
	v2 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[177])))
	v3 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[178])))
	v4 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[179])))
	v5 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[57])))
	am = Fn6968(m, v1, v0+4306, v2, aB, v3, v4, v5)
	a = m.M
	if am == 0 {
		bx = aB
		goto ao
	}
	jY = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < jY {
		goto bN
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = jZ
	if jZ != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = am
	v6 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	v7 = m.G21
	if v6 != v7 {
		goto eB
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < j0 {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = j0 + 1
eC:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = am
	by = am
eD:
	eH = *(*int32)(unsafe.Add(a, uint32(b)+116))
	j6 = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < j6 {
		goto bO
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(eH))) = j7
	if j7 != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
bO:
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eI
	v8 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	j8 = m.Env.PyNumber_InPlaceAdd(m, v8, by)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = j8
	if j8 == eI {
		kg = eI
		goto bP
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < j9 {
		goto bQ
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = ka
	if ka != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
bQ:
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	v9 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = v9
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	kb = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < kb {
		goto bR
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = kc
	if kc != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
bR:
	kd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = kd
	wa = *(*int32)(unsafe.Add(a, uint32(c)+36))
	wb = *(*int32)(unsafe.Add(a, uint32(wa)+8))
	if wb == kd {
		goto bL
	}
	wc = m.G1
	wd = *(*int32)(unsafe.Add(a, uint32(wc)+uint32(_consts[58])))
	ke = Fn6811(m, wd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ke
	eK = 0
	a9 = 153
	if ke == eK {
		d = l0
		e = l1
		f = b
		g = eK
		h = a9
		goto a
	}
	aC = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aC
	if aC == 0 {
		d = l0
		e = l1
		f = b
		g = eK
		h = a9
		goto a
	}
	we = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(aC)+16)) = we
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cu
	wf = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aD = Fn6983(m, wf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aD
	if aD == cu {
		d = l0
		e = l1
		f = b
		g = cu
		h = a9
		goto a
	}
	wg = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	wh = m.G21
	if wg != wh {
		goto eE
	}
	kf = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < kf {
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = kf + 1
eF:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aD
eG:
	eL = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ki = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < ki {
		goto bS
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = kj
	if kj != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
bS:
	eM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eM
	wi = *(*int32)(unsafe.Add(a, uint32(b)+112))
	kk = m.Env.PyNumber_Add(m, aC, wi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = kk
	if kk == eM {
		d = l0
		e = l1
		f = b
		g = eM
		h = a9
		goto a
	}
	kl = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < kl {
		goto bT
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = km
	if km != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bT:
	kn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = kn
	eN = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ko = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < ko {
		goto bU
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = kp
	if kp != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
bU:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cv
	wj = *(*int32)(unsafe.Add(a, uint32(c)+32))
	wk = *(*int32)(unsafe.Add(a, uint32(b)+116))
	kq = m.Env.PyNumber_InPlaceAdd(m, wj, wk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = kq
	if kq == cv {
		w = l0
		x = l1
		y = cv
		u = b
		z = kn
		A = a9
		B = cv
		goto c
	}
	eO = *(*int32)(unsafe.Add(a, uint32(b)+116))
	kr = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < kr {
		goto bV
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = ks
	if ks != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
bV:
	eP = *(*int32)(unsafe.Add(a, uint32(c)+32))
	wl = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = wl
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	kt = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < kt {
		goto bW
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(eP))) = ku
	if ku != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, eP)
	a = m.M
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
bL:
	ae = b + 96
	wm = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	eQ = wm
eH:
	aE = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if aE == 0 {
		goto eI
	}
	wn = m.G5
	if aE != wn {
		goto eJ
	}
eI:
	kv = *(*int32)(unsafe.Add(a, uint32(eQ)+4))
	if kv != 0 {
		eQ = kv
		goto eH
	}
	eR = 0
	aF = eR
	aG = eR
	aH = eR
eK:
	ky = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ky
	kz = m.G1
	wp = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[1])))
	eT = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[55])))
	wq = *(*int32)(unsafe.Add(a, uint32(eT)+12))
	bz = m.Env.X_PyDict_GetItem_KnownHash(m, wp, eT, wq)
	a = m.M
	if bz == ky {
		goto eL
	}
	kA = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < kA {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = kA + 1
eM:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bz
	an = bz
eN:
	wu = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(wu)+uint32(_consts[180])))
	wv = *(*int32)(unsafe.Add(a, uint32(an)+4))
	kF = *(*int32)(unsafe.Add(a, uint32(wv)+72))
	if kF == 0 {
		goto eO
	}
	ww = m.T0[kF].(func(*base.Module, int32, int32) int32)(m, an, kE)
	a = m.M
	eV = ww
eP:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eV
	if eV != 0 {
		goto eQ
	}
	cz = an
ap:
	wD = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn6794(m, wD)
	a = m.M
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bA
	wE = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn6794(m, wE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bA
	wF = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn6794(m, wF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bA
	Fn6794(m, cz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bA
	wG = m.G48
	wH = *(*int32)(unsafe.Add(a, uint32(wG)))
	wI = Fn6984(m, l1, wH)
	a = m.M
	if wI != 0 {
		goto eR
	}
	bp = 156
	goto i
aq:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ek
	uW = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(uW)+uint32(_consts[161])))
	el = *(*int32)(unsafe.Add(a, uint32(c)+44))
	uX = *(*int32)(unsafe.Add(a, uint32(el)+4))
	iV = *(*int32)(unsafe.Add(a, uint32(uX)+72))
	if iV == 0 {
		goto eS
	}
	uY = m.T0[iV].(func(*base.Module, int32, int32) int32)(m, el, iU)
	a = m.M
	F = uY
eT:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = F
	em = 0
	en = 141
	if F == em {
		d = l0
		e = l1
		f = b
		g = em
		h = en
		goto a
	}
	iW = *(*int32)(unsafe.Add(a, uint32(F)+4))
	u0 = m.G36
	u1 = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(u1)+uint32(_consts[8])))
	if iW != u0 {
		goto eU
	}
	eo = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if eo&1 == 0 {
		goto eV
	}
	iX = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < iX {
		goto eW
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = iX + 1
eW:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = br
eX:
	i2 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < i2 {
		goto bX
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = i3
	if i3 != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bX:
	i4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = i4
	vb = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(vb)+uint32(_consts[161])))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ep = *(*int32)(unsafe.Add(a, uint32(c)+44))
	vc = *(*int32)(unsafe.Add(a, uint32(ep)+4))
	i6 = *(*int32)(unsafe.Add(a, uint32(vc)+76))
	if i6 == i4 {
		goto eY
	}
	vd = m.T0[i6].(func(*base.Module, int32, int32, int32) int32)(m, ep, i5, bs)
	a = m.M
	i7 = vd
eZ:
	cn = 0
	if i7 < cn {
		w = l0
		x = l1
		y = cn
		u = b
		z = cn
		A = en
		B = cn
		goto c
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < i8 {
		goto bY
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = i9
	if i9 != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	eq = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ja = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < ja {
		jb = eq
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(eq))) = ja + 1
	vf = *(*int32)(unsafe.Add(a, uint32(c)+48))
	jb = vf
e0:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = jb
	al = l0
	ay = b
	goto e
D:
	iz = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < iz {
		goto bZ
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = iA
	if iA != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bZ:
	iB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = iB
	if ci == iB {
		goto ef
	}
	uJ = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(uJ)+uint32(_consts[181])))
	eh = *(*int32)(unsafe.Add(a, uint32(c)+44))
	uK = *(*int32)(unsafe.Add(a, uint32(eh)+4))
	iD = *(*int32)(unsafe.Add(a, uint32(uK)+72))
	if iD == 0 {
		goto e1
	}
	uL = m.T0[iD].(func(*base.Module, int32, int32) int32)(m, eh, iC)
	a = m.M
	ac = uL
e2:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ac
	if ac != 0 {
		goto e3
	}
	ig = 140
	goto O
c7:
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = 0
	if l2 == 0 {
		goto bm
	}
	iy = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < iy {
		cb = l0
		cc = l1
		cd = l2
		bl = b
		ce = c
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = iy + 1
	cb = l0
	cc = l1
	cd = l2
	bl = b
	ce = c
	goto P
c6:
	uG = *(*int32)(unsafe.Add(a, uint32(c)+56))
	uH = *(*int32)(unsafe.Add(a, uint32(c)+52))
	d6 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = d6
	ee = *(*int32)(unsafe.Add(a, uint32(c)+64))
	ef = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = d6
	iw = *(*int32)(unsafe.Add(a, uint32(c)+68))
	uI = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = d6
	eg = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = d6
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = uH
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = uG
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = uI
	if l2 == 0 {
		bk = ef
		ai = ee
		aj = eg
		goto k
	}
	ix = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ix {
		Z = l2
		b9 = ef
		as = ee
		bj = iw
		at = eg
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ix + 1
	Z = l2
	b9 = ef
	as = ee
	bj = iw
	at = eg
	goto X
c5:
	ea = *(*int32)(unsafe.Add(a, uint32(c)+56))
	eb = *(*int32)(unsafe.Add(a, uint32(c)+52))
	uk = 0
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = uk
	ec = *(*int32)(unsafe.Add(a, uint32(c)+64))
	ed = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = uk
	if l2 != 0 {
		goto e4
	}
	n = eb
	o = ea
	p = ed
	q = ec
	r = 205
	goto b
c4:
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	is = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = is
	if l2 == is {
		bf = d9
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l2
	it = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < it {
		i = d9
		goto C
	}
	iu = it + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = iu
	g1 = l2
	g2 = iu
	dm = d9
	goto bj
c3:
	if l2 != 0 {
		goto am
	}
	d = l0
	e = l1
	f = b
	g = 0
	h = 192
	goto a
c2:
	if l2 != 0 {
		goto e5
	}
	d = l0
	e = l1
	f = b
	g = 0
	h = 140
	goto a
c1:
	ut = m.G5
	if l2 == ut {
		goto e6
	}
	d7 = 0
	ik = 137
	if l2 == d7 {
		d = l0
		e = l1
		f = b
		g = d7
		h = ik
		goto a
	}
	uu = m.G1
	uv = m.G10
	uw = *(*int32)(unsafe.Add(a, uint32(uv)))
	m.Env.PyErr_SetString(m, uw, uu+79133)
	a = m.M
	d = l0
	e = l1
	f = b
	g = d7
	h = ik
	goto a
e6:
	ux = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(ux)+uint32(_consts[162])))
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	uy = *(*int32)(unsafe.Add(a, uint32(d8)+4))
	im = *(*int32)(unsafe.Add(a, uint32(uy)+72))
	if im == 0 {
		goto e7
	}
	uz = m.T0[im].(func(*base.Module, int32, int32) int32)(m, d8, il)
	a = m.M
	S = uz
e8:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = S
	if S != 0 {
		goto e9
	}
	ig = 139
	goto O
e7:
	uA = m.Env.PyObject_GetAttr(m, d8, il)
	a = m.M
	S = uA
	goto e8
e9:
	uB = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(uB)+uint32(_consts[7])))
	if S == in {
		ci = 1
		goto D
	}
	io = *(*int32)(unsafe.Add(a, uint32(S)+4))
	uC = m.G36
	if io == uC {
		uD = *(*int32)(unsafe.Add(a, uint32(S)+8))
		ci = uD & 1
		goto D
	}
	uE = m.G35
	if io == uE {
		Ee = *(*float64)(unsafe.Add(a, uint32(S)+8))
		ci = base.F64_eq(Ee, float64(0))
		goto D
	}
	ip = 0
	uF = m.Env.PyObject_RichCompare(m, S, in, int32(2))
	a = m.M
	iq = Fn6975(m, uF)
	a = m.M
	if ip <= iq {
		ci = iq
		goto D
	}
	d = l0
	e = l1
	f = b
	g = ip
	h = 139
	goto a
e5:
	ir = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ir {
		ek = l2
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ir + 1
	ek = l2
	goto aq
e4:
	iv = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < iv {
		hQ = l2
		H = eb
		I = ea
		J = ed
		K = ec
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = iv + 1
	hQ = l2
	H = eb
	I = ea
	J = ed
	K = ec
	goto ae
e1:
	uM = m.Env.PyObject_GetAttr(m, eh, iC)
	a = m.M
	ac = uM
	goto e2
e3:
	uN = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cj = m.Env.PyDict_Copy(m, uN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cj
	ei = 0
	ck = 140
	if cj == ei {
		d = l0
		e = l1
		f = b
		g = ei
		h = ck
		goto a
	}
	iE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	uO = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	iF = *(*int32)(unsafe.Add(a, uint32(uO)+64))
	if iF == 0 {
		goto fa
	}
	uP = m.G1
	uQ = m.Env.Py_EnterRecursiveCall(m, uP+19531)
	a = m.M
	if uQ != 0 {
		goto ar
	}
	iG = m.T0[iF].(func(*base.Module, int32, int32, int32) int32)(m, ac, iE, cj)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if iG == 0 {
		goto fb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = iG
fc:
	iJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < iJ {
		goto b0
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = iK
	if iK != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	ej = *(*int32)(unsafe.Add(a, uint32(b)+116))
	iL = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < iL {
		goto b1
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = iM
	if iM != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	cl = *(*int32)(unsafe.Add(a, uint32(b)+112))
	iN = Fn6969(m, l0, cl, b+124)
	a = m.M
	iO = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < iO {
		goto b2
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = iP
	if iP != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
b2:
	iQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = iQ
	if iN == 1 {
		goto fd
	}
	iR = 0
	if iN != 0 {
		w = l0
		x = l1
		y = iR
		u = b
		z = iQ
		A = ck
		B = iR
		goto c
	}
	uV = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	ek = uV
	goto aq
fa:
	iI = m.Env.PyObject_Call(m, ac, iE, cj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = iI
	if iI == 0 {
		d = l0
		e = l1
		f = b
		g = ei
		h = ck
		goto a
	}
	goto fc
ar:
	iH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = iH
	d = l0
	e = l1
	f = b
	g = iH
	h = ck
	goto a
fb:
	uR = m.Env.PyErr_Occurred(m)
	a = m.M
	if uR != 0 {
		goto ar
	}
	uS = m.G1
	uT = m.G12
	uU = *(*int32)(unsafe.Add(a, uint32(uT)))
	m.Env.PyErr_SetString(m, uU, uS+56327)
	a = m.M
	goto ar
fd:
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cm == 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	iS = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < iS {
		goto as
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = iT
	if iT != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	az = b
	goto g
eS:
	uZ = m.Env.PyObject_GetAttr(m, el, iU)
	a = m.M
	F = uZ
	goto eT
o:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a4
	if a4 == 0 {
		d = l0
		e = l1
		f = b
		g = em
		h = en
		goto a
	}
	goto eX
fe:
	i0 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if iY != 0 {
		goto ff
	}
	i1 = i0
fg:
	va = m.Env.PyLong_FromLong(m, i1+1)
	a = m.M
	a4 = va
	goto o
eU:
	u7 = m.G35
	if iW != u7 {
		goto fh
	}
	Ef = *(*float64)(unsafe.Add(a, uint32(F)+8))
	u8 = m.Env.PyFloat_FromDouble(m, base.F64_add(Ef, float64(1)))
	a = m.M
	a4 = u8
	goto o
eV:
	iY = eo & 2
	iZ = int32(uint32(eo) >> 3)
	if iZ == 1 {
		goto fe
	}
	if iZ != 2 {
		goto fi
	}
	Em = int64(*(*uint32)(unsafe.Add(a, uint32(F)+16)))
	En = int64(*(*uint32)(unsafe.Add(a, uint32(F)+12)))
	ul = Em<<30 | En
	if iY != 0 {
		goto fj
	}
	um = ul
fk:
	u2 = m.Env.PyLong_FromLongLong(m, um+1)
	a = m.M
	a4 = u2
	goto o
fi:
	u3 = m.G36
	u4 = *(*int32)(unsafe.Add(a, uint32(u3)+48))
	u5 = *(*int32)(unsafe.Add(a, uint32(u4)))
	u6 = m.T0[u5].(func(*base.Module, int32, int32) int32)(m, F, br)
	a = m.M
	a4 = u6
	goto o
fj:
	um = 0 - ul
	goto fk
fh:
	u9 = m.Env.PyNumber_InPlaceAdd(m, F, br)
	a = m.M
	a4 = u9
	goto o
ff:
	i1 = 0 - i0
	goto fg
eY:
	ve = m.Env.PyObject_SetAttr(m, ep, i5, bs)
	a = m.M
	i7 = ve
	goto eZ
ei:
	jg = m.Env.PyErr_Occurred(m)
	a = m.M
	if jg == 0 {
		goto b3
	}
	vl = m.G11
	vm = *(*int32)(unsafe.Add(a, uint32(vl)))
	vn = m.Env.PyErr_GivenExceptionMatches(m, jg, vm)
	a = m.M
	if vn != 0 {
		goto fl
	}
	jh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = jh
	d = l0
	e = l1
	f = b
	g = jh
	h = 148
	goto a
b3:
	et = Fn6823(m, es)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = et
	if et != 0 {
		ji = et
		goto ek
	}
	d = l0
	e = l1
	f = b
	g = 0
	h = 148
	goto a
fl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b3
eo:
	vw = m.G1
	vx = *(*int32)(unsafe.Add(a, uint32(vw)+uint32(_consts[4])))
	vy = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, a5, vx)
	a = m.M
	T = vy
	goto n
ep:
	vt = m.G1
	vu = *(*int32)(unsafe.Add(a, uint32(vt)+uint32(_consts[4])))
	vv = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, a5, vu, 0)
	a = m.M
	T = vv
	goto n
en:
	ex = 0
	vs = m.T0[a6].(func(*base.Module, int32, int32, int32, int32) int32)(m, a5, ex, ex, ex)
	a = m.M
	T = vs
	goto n
em:
	jj = 0
	vr = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, a5, jj, jj)
	a = m.M
	T = vr
	goto n
el:
	vq = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, a5, 0)
	a = m.M
	T = vq
	goto n
bD:
	vK = m.Env.PyObject_VectorcallDict(m, co, jo, int32(-2147483646), int32(0))
	a = m.M
	jr = vK
	goto eu
es:
	vH = int32(*(*uint8)(unsafe.Add(a, uint32(ez)+85)))
	if vH&8 == 0 {
		goto bD
	}
	vI = *(*int32)(unsafe.Add(a, uint32(ez)+28))
	jp = vI
	goto et
ev:
	vR = m.Env.PyObject_GetAttr(m, eE, jI)
	a = m.M
	ad = vR
	goto ew
ex:
	cr = 0
	jL = m.Env.PyObject_IsTrue(m, ad)
	a = m.M
	if jL < cr {
		w = l0
		x = l1
		y = cr
		u = b
		z = cr
		A = jK
		B = cr
		goto c
	}
	vW = *(*int32)(unsafe.Add(a, uint32(b)+116))
	jM = base.B2i32(jL == 0)
	cs = vW
	goto ey
eE:
	kh = m.Env.PySequence_Tuple(m, aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = kh
	if kh == 0 {
		d = l0
		e = l1
		f = b
		g = cu
		h = a9
		goto a
	}
	goto eG
bP:
	d = l0
	e = l1
	f = b
	g = kg
	h = 151
	goto a
eB:
	eG = m.Env.PySequence_Tuple(m, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eG
	if eG != 0 {
		by = eG
		goto eD
	}
	kg = 0
	goto bP
ao:
	j1 = 151
	j2 = m.G1
	Fn6820(m, j2+33762, j1, j2+1532)
	a = m.M
	j3 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < j3 {
		goto b4
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = j4
	if j4 != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
b4:
	j5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = j5
	d = l0
	e = l1
	f = b
	g = j5
	h = j1
	goto a
bM:
	vZ = *(*int32)(unsafe.Add(a, uint32(ct)+152))
	jT = m.T0[vZ].(func(*base.Module, int32, int32) int32)(m, ct, 0)
	a = m.M
	if jT != 0 {
		aB = jT
		goto ez
	}
	jU = m.G5
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	if 1073741823 < jV {
		bx = jU
		goto ao
	}
	jW = m.G5
	*(*int32)(unsafe.Add(a, uint32(jW))) = jV + 1
	bx = jW
	goto ao
eJ:
	kw = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < kw {
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = kw + 1
fm:
	eS = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	kx = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < kx {
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(eS))) = kx + 1
fn:
	wo = m.Env.PyException_GetTraceback(m, aE)
	a = m.M
	aF = aE
	aG = eS
	aH = wo
	goto eK
p:
	w2 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	fc = w2
fo:
	aK = *(*int32)(unsafe.Add(a, uint32(fc)))
	if aK == 0 {
		goto fp
	}
	w3 = m.G5
	if aK != w3 {
		goto fq
	}
fp:
	lp = *(*int32)(unsafe.Add(a, uint32(fc)+4))
	if lp != 0 {
		fc = lp
		goto fo
	}
	fd = 0
	aL = fd
	aM = fd
	aN = fd
fr:
	ff = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ls = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	lt = *(*int32)(unsafe.Add(a, uint32(ls)+52))
	lu = *(*int32)(unsafe.Add(a, uint32(ls)+56))
	if lu == 0 {
		goto b5
	}
	lv = *(*int32)(unsafe.Add(a, uint32(lu)+4))
	if lv == 0 {
		goto b5
	}
	w5 = m.T0[lv].(func(*base.Module, int32, int32) int32)(m, cF, ff)
	a = m.M
	bH = w5
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bH
	if bH != 0 {
		goto fs
	}
	w9 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn6794(m, w9)
	a = m.M
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aO
	xa = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn6794(m, xa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aO
	xb = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn6794(m, xb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aO
	xc = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn6794(m, xc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aO
	Fn6794(m, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aO
	xd = m.G54
	xe = *(*int32)(unsafe.Add(a, uint32(xd)))
	xf = Fn6984(m, l1, xe)
	a = m.M
	if xf != 0 {
		goto ft
	}
	dZ = 162
	goto x
eL:
	kB = m.Env.PyErr_Occurred(m)
	a = m.M
	if kB == 0 {
		goto b7
	}
	wr = m.G11
	ws = *(*int32)(unsafe.Add(a, uint32(wr)))
	wt = m.Env.PyErr_GivenExceptionMatches(m, kB, ws)
	a = m.M
	if wt != 0 {
		goto fu
	}
	kC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = kC
	cz = kC
	goto ap
b7:
	eU = Fn6823(m, eT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eU
	kD = 0
	if eU == kD {
		cz = kD
		goto ap
	}
	an = eU
	goto eN
fu:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b7
eO:
	wx = m.Env.PyObject_GetAttr(m, an, kE)
	a = m.M
	eV = wx
	goto eP
eQ:
	kG = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < kG {
		goto b8
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = kH
	if kH != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	eW = *(*int32)(unsafe.Add(a, uint32(b)+120))
	wy = *(*int32)(unsafe.Add(a, uint32(eW)+4))
	wz = m.G43
	if wy != wz {
		cw = -2147483648
		cx = ae
		goto at
	}
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(eW)+8))
	kI = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < kI {
		goto fv
	}
	*(*int32)(unsafe.Add(a, uint32(eX))) = kI + 1
fv:
	kJ = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < kJ {
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(eY))) = kJ + 1
fw:
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eY
	e0 = 1
	e1 = b + 92
	kK = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < kK {
		cw = e0
		cx = e1
		goto at
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(eZ))) = kL
	if kL != 0 {
		cw = e0
		cx = e1
		goto at
	}
	m.Env.X_Py_Dealloc(m, eZ)
	a = m.M
	cw = e0
	cx = e1
at:
	kM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = kM
	wA = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = wA
	wB = *(*int32)(unsafe.Add(a, uint32(b)+120))
	wC = Fn6812(m, wB, cx, cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = wC
	cy = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cy == kM {
		goto au
	}
	kN = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < kN {
		goto au
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = kO
	if kO != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
au:
	kP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = kP
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	kQ = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < kQ {
		goto b9
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(e2))) = kR
	if kR != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, e2)
	a = m.M
b9:
	kS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = kS
	kT = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if kT == kS {
		cz = kP
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = kT
	kU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = kU
	if aG == kU {
		goto av
	}
	kV = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < kV {
		goto av
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = kW
	if kW != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
av:
	if aF == 0 {
		goto aw
	}
	kX = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < kX {
		goto aw
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = kY
	if kY != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aw:
	if aH == 0 {
		goto p
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < kZ {
		goto p
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = k0
	if k0 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	goto p
eR:
	e3 = m.G1
	Fn6820(m, e3+112816, 156, e3+1532)
	a = m.M
	Fn6972(m, l1, b+112, b+120, b+116)
	a = m.M
	k1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = k1
	k2 = 158
	wJ = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[40])))
	ao = Fn6811(m, wJ)
	a = m.M
	if ao == k1 {
		bp = k2
		goto i
	}
	wK = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	wL = m.G43
	if wK == wL {
		goto fx
	}
	aI = ao
	cA = ae
	cB = -2147483648
ax:
	k7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = k7
	wM = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = wM
	e7 = Fn6812(m, aI, cA, cB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e7
	wN = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn6794(m, wN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = k7
	k8 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < k8 {
		goto ca
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = k9
	if k9 != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
ca:
	if e7 == 0 {
		bp = k2
		goto i
	}
	wO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e7
	Fn6794(m, wO)
	a = m.M
	la = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = la
	wP = m.G1
	wQ = *(*int32)(unsafe.Add(a, uint32(wP)+uint32(_consts[55])))
	bC = Fn6811(m, wQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bC
	e8 = 159
	if bC == la {
		bp = e8
		goto i
	}
	wR = m.G1
	lb = *(*int32)(unsafe.Add(a, uint32(wR)+uint32(_consts[182])))
	wS = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	lc = *(*int32)(unsafe.Add(a, uint32(wS)+72))
	if lc == 0 {
		goto fy
	}
	wT = m.T0[lc].(func(*base.Module, int32, int32) int32)(m, bC, lb)
	a = m.M
	af = wT
fz:
	if af == 0 {
		bp = e8
		goto i
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ld = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < ld {
		goto cb
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(e9))) = le
	if le != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, e9)
	a = m.M
cb:
	lf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = lf
	wV = *(*int32)(unsafe.Add(a, uint32(af)+4))
	wW = m.G43
	if wV == wW {
		goto fA
	}
	aJ = af
	bF = lf
	cC = ae
	cD = -2147483647
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bF
	wX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = wX
	lk = Fn6812(m, aJ, cC, cD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = lk
	Fn6794(m, bF)
	a = m.M
	ll = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ll {
		bG = lk
		goto fB
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = lm
	if lm != 0 {
		goto fC
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
fC:
	wY = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bG = wY
fB:
	if bG == 0 {
		bp = e8
		goto i
	}
	ln = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < ln {
		goto cc
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = lo
	if lo != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
cc:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cE
	wZ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn6794(m, wZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cE
	w0 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn6794(m, w0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cE
	w1 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn6794(m, w1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cE
	Fn6985(m, l1, aG, aF, aH)
	a = m.M
	goto p
fx:
	e4 = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e4
	bB = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	k3 = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < k3 {
		goto fD
	}
	*(*int32)(unsafe.Add(a, uint32(e4))) = k3 + 1
fD:
	k4 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < k4 {
		goto fE
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = k4 + 1
fE:
	e5 = 1
	e6 = b + 92
	k5 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < k5 {
		aI = bB
		cA = e6
		cB = e5
		goto ax
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = k6
	if k6 != 0 {
		aI = bB
		cA = e6
		cB = e5
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	aI = bB
	cA = e6
	cB = e5
	goto ax
fy:
	wU = m.Env.PyObject_GetAttr(m, bC, lb)
	a = m.M
	af = wU
	goto fz
fA:
	bD = *(*int32)(unsafe.Add(a, uint32(af)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(af)+12))
	lg = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < lg {
		goto fF
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = lg + 1
fF:
	lh = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < lh {
		goto fG
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = lh + 1
fG:
	fa = 2
	fb = b + 92
	li = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < li {
		aJ = bD
		bF = bE
		cC = fb
		cD = fa
		goto ay
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = lj
	if lj != 0 {
		aJ = bD
		bF = bE
		cC = fb
		cD = fa
		goto ay
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	aJ = bD
	bF = bE
	cC = fb
	cD = fa
	goto ay
fq:
	lq = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < lq {
		goto fH
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = lq + 1
fH:
	fe = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	lr = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < lr {
		goto fI
	}
	*(*int32)(unsafe.Add(a, uint32(fe))) = lr + 1
fI:
	w4 = m.Env.PyException_GetTraceback(m, aK)
	a = m.M
	aL = aK
	aM = fe
	aN = w4
	goto fr
b5:
	if lt == 0 {
		goto fJ
	}
	w6 = *(*int32)(unsafe.Add(a, uint32(lt)+12))
	if w6 != 0 {
		w7 = Fn6824(m, cF, ff)
		a = m.M
		bH = w7
		goto b6
	}
fJ:
	w8 = Fn6825(m, cF, ff)
	a = m.M
	bH = w8
	goto b6
q:
	xq = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	fk = xq
fK:
	aQ = *(*int32)(unsafe.Add(a, uint32(fk)))
	if aQ == 0 {
		goto fL
	}
	xr = m.G5
	if aQ != xr {
		goto fM
	}
fL:
	lM = *(*int32)(unsafe.Add(a, uint32(fk)+4))
	if lM != 0 {
		fk = lM
		goto fK
	}
	fl = 0
	cJ = fl
	cK = fl
	cL = fl
fN:
	fn = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	lP = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)+52))
	lR = *(*int32)(unsafe.Add(a, uint32(lP)+56))
	if lR == 0 {
		goto cd
	}
	lS = *(*int32)(unsafe.Add(a, uint32(lR)+4))
	if lS == 0 {
		goto cd
	}
	xt = m.T0[lS].(func(*base.Module, int32, int32) int32)(m, cM, fn)
	a = m.M
	G = xt
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = G
	aR = 0
	if G == aR {
		ba = aR
		bb = aR
		goto l
	}
	lT = *(*int32)(unsafe.Add(a, uint32(G)+4))
	xx = m.G21
	if lT == xx {
		goto fO
	}
	xy = m.G20
	if lT != xy {
		goto fP
	}
	lU = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if lU != 3 {
		bL = lU
		goto cf
	}
	lV = *(*int32)(unsafe.Add(a, uint32(G)+12))
	fo = *(*int32)(unsafe.Add(a, uint32(lV)))
	lW = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < lW {
		fp = lV
		goto fQ
	}
	*(*int32)(unsafe.Add(a, uint32(fo))) = lW + 1
	xz = *(*int32)(unsafe.Add(a, uint32(G)+12))
	fp = xz
fQ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fo
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+4))
	lX = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < lX {
		lY = fp
		goto fR
	}
	*(*int32)(unsafe.Add(a, uint32(fq))) = lX + 1
	xA = *(*int32)(unsafe.Add(a, uint32(G)+12))
	lY = xA
fR:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fq
	cN = *(*int32)(unsafe.Add(a, uint32(lY)+8))
	lZ = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < lZ {
		goto fS
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = lZ + 1
fS:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cN
	fu = cN
cg:
	fv = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ma = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < ma {
		goto ch
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(fv))) = mb
	if mb != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, fv)
	a = m.M
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	cP = fu
az:
	xO = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = xO
	xP = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = xP
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cP
	fy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fy
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fy
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fy
	Fn6794(m, cK)
	a = m.M
	Fn6794(m, cJ)
	a = m.M
	Fn6794(m, cL)
	a = m.M
fT:
	mT = *(*int32)(unsafe.Add(a, uint32(c)+40))
	yB = m.G5
	if mT != yB {
		o6 = mT
		goto bn
	}
	yC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	yD = m.G5
	if yC == yD {
		goto ci
	}
	fT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fT
	yE = m.G1
	yF = *(*int32)(unsafe.Add(a, uint32(yE)+uint32(_consts[42])))
	bR = Fn6811(m, yF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bR
	fU = 179
	if bR == fT {
		d = l0
		e = l1
		f = b
		g = fT
		h = fU
		goto a
	}
	yG = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	yH = m.G43
	if yG != yH {
		bT = 0
		cV = -2147483648
		cW = ae
		goto aA
	}
	fV = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	mU = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < mU {
		goto fU
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = mU + 1
fU:
	mV = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < mV {
		goto fV
	}
	*(*int32)(unsafe.Add(a, uint32(fV))) = mV + 1
fV:
	fW = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fV
	fX = 1
	fY = b + 92
	mW = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741823 < mW {
		bT = bS
		cV = fX
		cW = fY
		goto aA
	}
	mX = mW + -1
	*(*int32)(unsafe.Add(a, uint32(fW))) = mX
	if mX != 0 {
		bT = bS
		cV = fX
		cW = fY
		goto aA
	}
	m.Env.X_Py_Dealloc(m, fW)
	a = m.M
	bT = bS
	cV = fX
	cW = fY
aA:
	mY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = mY
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bT
	cX = *(*int32)(unsafe.Add(a, uint32(b)+112))
	yI = Fn6812(m, cX, cW, cV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = yI
	Fn6794(m, bT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = mY
	mZ = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < mZ {
		goto cj
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = m0
	if m0 != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
cj:
	fZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fZ
	m1 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if m1 == fZ {
		d = l0
		e = l1
		f = b
		g = fZ
		h = fU
		goto a
	}
	cY = 0
	yJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m2 = Fn6988(m, m1, yJ)
	a = m.M
	if m2 < cY {
		w = l0
		x = l1
		y = cY
		u = b
		z = cY
		A = fU
		B = cY
		goto c
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	m3 = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < m3 {
		goto ck
	}
	m4 = m3 + -1
	*(*int32)(unsafe.Add(a, uint32(f0))) = m4
	if m4 != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, f0)
	a = m.M
ck:
	m5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = m5
	if m2 == m5 {
		goto ci
	}
	yK = m.G1
	m6 = *(*int32)(unsafe.Add(a, uint32(yK)+uint32(_consts[163])))
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	yL = *(*int32)(unsafe.Add(a, uint32(f1)+4))
	m7 = *(*int32)(unsafe.Add(a, uint32(yL)+72))
	if m7 == 0 {
		goto fW
	}
	yM = m.T0[m7].(func(*base.Module, int32, int32) int32)(m, f1, m6)
	a = m.M
	cZ = yM
fX:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cZ
	f2 = 0
	f3 = 180
	if cZ == f2 {
		d = l0
		e = l1
		f = b
		g = f2
		h = f3
		goto a
	}
	yO = m.G1
	yP = *(*int32)(unsafe.Add(a, uint32(yO)+uint32(_consts[8])))
	m8 = Fn6989(m, cZ, yP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = m8
	if m8 == 0 {
		d = l0
		e = l1
		f = b
		g = f2
		h = f3
		goto a
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	m9 = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < m9 {
		goto cl
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(f4))) = na
	if na != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, f4)
	a = m.M
cl:
	nb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = nb
	yQ = m.G1
	nc = *(*int32)(unsafe.Add(a, uint32(yQ)+uint32(_consts[163])))
	nd = *(*int32)(unsafe.Add(a, uint32(b)+112))
	f5 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	yR = *(*int32)(unsafe.Add(a, uint32(f5)+4))
	ne = *(*int32)(unsafe.Add(a, uint32(yR)+76))
	if ne == nb {
		goto fY
	}
	yS = m.T0[ne].(func(*base.Module, int32, int32, int32) int32)(m, f5, nc, nd)
	a = m.M
	nf = yS
fZ:
	c0 = 0
	if nf < c0 {
		w = l0
		x = l1
		y = c0
		u = b
		z = c0
		A = f3
		B = c0
		goto c
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ng = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < ng {
		goto cm
	}
	nh = ng + -1
	*(*int32)(unsafe.Add(a, uint32(f6))) = nh
	if nh != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, f6)
	a = m.M
cm:
	ni = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ni
	yU = m.G1
	yV = *(*int32)(unsafe.Add(a, uint32(yU)+uint32(_consts[58])))
	nj = Fn6811(m, yV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = nj
	if nj != 0 {
		goto f0
	}
	d = l0
	e = l1
	f = b
	g = ni
	h = 182
	goto a
ft:
	fg = m.G1
	Fn6820(m, fg+112816, 162, fg+1532)
	a = m.M
	Fn6972(m, l1, b+116, b+120, b+112)
	a = m.M
	fh = 164
	xg = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[20])))
	ap = Fn6811(m, xg)
	a = m.M
	if ap == 0 {
		dZ = fh
		goto x
	}
	xh = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	xi = m.G43
	if xh == xi {
		goto f1
	}
	aP = ap
	bK = 0
	cG = -2147483648
	cH = ae
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bK
	ag = Fn6812(m, aP, cH, cG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ag
	Fn6794(m, bK)
	a = m.M
	lH = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < lH {
		goto cn
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = lI
	if lI != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
cn:
	if ag == 0 {
		dZ = fh
		goto x
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < lJ {
		goto f2
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = lJ + 1
f2:
	xj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ag
	Fn6794(m, xj)
	a = m.M
	xk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	xl = *(*int32)(unsafe.Add(a, uint32(c)+44))
	xm = m.Env.PyObject_SetItem(m, xk, xl, ag)
	a = m.M
	if xm < 0 {
		dZ = fh
		goto x
	}
	lK = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < lK {
		goto co
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = lL
	if lL != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
co:
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cI
	xn = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn6794(m, xn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cI
	xo = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn6794(m, xo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cI
	xp = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn6794(m, xp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cI
	Fn6985(m, l1, aM, aL, aN)
	a = m.M
	goto q
fs:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bH
	lw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = lw
	if aM == lw {
		goto aC
	}
	lx = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < lx {
		goto aC
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ly
	if ly != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aC:
	if aL == 0 {
		goto aD
	}
	lz = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < lz {
		goto aD
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = lA
	if lA != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aD:
	if aN == 0 {
		goto q
	}
	lB = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < lB {
		goto q
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = lC
	if lC != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	goto q
f1:
	bI = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	lD = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < lD {
		goto f3
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = lD + 1
f3:
	lE = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < lE {
		goto f4
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = lE + 1
f4:
	fi = 1
	fj = b + 92
	lF = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < lF {
		aP = bI
		bK = bJ
		cG = fi
		cH = fj
		goto aB
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = lG
	if lG != 0 {
		aP = bI
		bK = bJ
		cG = fi
		cH = fj
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	aP = bI
	bK = bJ
	cG = fi
	cH = fj
	goto aB
fM:
	lN = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < lN {
		goto f5
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = lN + 1
f5:
	fm = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	lO = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < lO {
		goto f6
	}
	*(*int32)(unsafe.Add(a, uint32(fm))) = lO + 1
f6:
	xs = m.Env.PyException_GetTraceback(m, aQ)
	a = m.M
	cJ = aQ
	cK = fm
	cL = xs
	goto fN
cd:
	if lQ == 0 {
		goto f7
	}
	xu = *(*int32)(unsafe.Add(a, uint32(lQ)+12))
	if xu != 0 {
		xv = Fn6824(m, cM, fn)
		a = m.M
		G = xv
		goto ce
	}
f7:
	xw = Fn6825(m, cM, fn)
	a = m.M
	G = xw
	goto ce
l:
	xV = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn6794(m, xV)
	a = m.M
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bO
	xW = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn6794(m, xW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bO
	Fn6794(m, ba)
	a = m.M
	xX = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn6794(m, xX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bO
	xY = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn6794(m, xY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bO
	Fn6794(m, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bO
	xZ = m.G54
	x0 = *(*int32)(unsafe.Add(a, uint32(xZ)))
	x1 = Fn6984(m, l1, x0)
	a = m.M
	if x1 != 0 {
		goto f8
	}
	dX = aR
	dY = 168
	goto y
aE:
	ba = 0
	bb = fB
	goto l
aF:
	mj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < mj {
		goto cp
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = mk
	if mk != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
cp:
	ml = 0
	xQ = Fn6987(m)
	a = m.M
	if xQ != 0 {
		fB = ml
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fA
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fz
	xR = m.G1
	xS = m.G25
	xT = *(*int32)(unsafe.Add(a, uint32(xS)))
	xU = m.Env.PyErr_Format(m, xT, xR+60307, b+80)
	a = m.M
	ba = 0
	bb = ml
	goto l
fP:
	fw = 0
	O = m.Env.PyObject_GetIter(m, G)
	a = m.M
	if O == fw {
		ba = fw
		bb = fw
		goto l
	}
	fx = *(*int32)(unsafe.Add(a, uint32(b)+112))
	mc = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < mc {
		goto cq
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(fx))) = md
	if md != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, fx)
	a = m.M
cq:
	me = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = me
	xI = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(xI)+112))
	mf = m.T0[cO].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = mf
	xJ = m.G1
	if mf != 0 {
		goto f9
	}
	fz = xJ + 30796
	fA = me
	goto aF
ga:
	fs = *(*int32)(unsafe.Add(a, uint32(G)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fs
	l7 = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < l7 {
		goto gb
	}
	*(*int32)(unsafe.Add(a, uint32(fs))) = l7 + 1
gb:
	ft = *(*int32)(unsafe.Add(a, uint32(G)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ft
	l8 = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < l8 {
		goto gc
	}
	*(*int32)(unsafe.Add(a, uint32(ft))) = l8 + 1
gc:
	bM = *(*int32)(unsafe.Add(a, uint32(G)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bM
	l9 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < l9 {
		fu = bM
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = l9 + 1
	fu = bM
	goto cg
cf:
	if bL < 4 {
		goto gd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 3
	xB = m.G1
	xC = m.G25
	xD = *(*int32)(unsafe.Add(a, uint32(xC)))
	xE = m.Env.PyErr_Format(m, xD, xB+124907, b+48)
	a = m.M
	l4 = 0
	ba = l4
	bb = l4
	goto l
fO:
	l3 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if l3 == 3 {
		goto ga
	}
	bL = l3
	goto cf
gd:
	fr = 0
	if bL < fr {
		fB = fr
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bL
	l5 = m.G1
	if bL == 1 {
		goto ge
	}
	l6 = 30796
gf:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l5 + l6
	xF = m.G25
	xG = *(*int32)(unsafe.Add(a, uint32(xF)))
	xH = m.Env.PyErr_Format(m, xG, l5+60307, b+64)
	a = m.M
	fB = fr
	goto aE
ge:
	l6 = 125401
	goto gf
f9:
	mg = m.T0[cO].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = mg
	xK = m.G1
	if mg == 0 {
		fz = xK + 125401
		fA = 1
		goto aF
	}
	xL = m.G1
	bN = m.T0[cO].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	if bN == 0 {
		fz = xL + 30796
		fA = 2
		goto aF
	}
	xM = m.T0[cO].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	xN = Fn6986(m, xM)
	a = m.M
	if !(0 <= xN) {
		ba = O
		bb = bN
		goto l
	}
	mh = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < mh {
		cP = bN
		goto az
	}
	mi = mh + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = mi
	if mi != 0 {
		cP = bN
		goto az
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	cP = bN
	goto az
f8:
	fC = m.G1
	Fn6820(m, fC+112816, 168, fC+1532)
	a = m.M
	Fn6972(m, l1, b+112, b+108, b+116)
	a = m.M
	x2 = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[58])))
	mm = Fn6811(m, x2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = mm
	if mm == 0 {
		bm = aR
		bn = 172
		bo = 0
		goto j
	}
	x3 = m.G1
	x4 = *(*int32)(unsafe.Add(a, uint32(x3)+uint32(_consts[45])))
	mn = Fn6811(m, x4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = mn
	bP = 173
	if mn == 0 {
		dX = aR
		dY = bP
		goto y
	}
	x5 = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(x5)+uint32(_consts[183])))
	fD = *(*int32)(unsafe.Add(a, uint32(c)+44))
	x6 = *(*int32)(unsafe.Add(a, uint32(fD)+4))
	mp = *(*int32)(unsafe.Add(a, uint32(x6)+72))
	if mp == 0 {
		goto gg
	}
	x7 = m.T0[mp].(func(*base.Module, int32, int32) int32)(m, fD, mo)
	a = m.M
	U = x7
gh:
	if U == 0 {
		dX = aR
		dY = bP
		goto y
	}
	x9 = m.G31
	if U == x9 {
		goto cr
	}
	ya = m.G30
	if U == ya {
		goto cr
	}
	yb = m.G5
	if U != yb {
		goto gi
	}
cr:
	yc = m.G31
	ms = base.B2i32(U == yc)
gj:
	mt = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < mt {
		goto cs
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = mu
	if mu != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
cs:
	yd = m.G31
	ye = m.G30
	if ms != 0 {
		goto gk
	}
	aq = yd
gl:
	mv = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < mv {
		goto gm
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = mv + 1
gm:
	fE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	yf = *(*int32)(unsafe.Add(a, uint32(fE)+4))
	yg = m.G43
	if yf == yg {
		goto gn
	}
	bc = 0
	cQ = -2147483648
	cR = ae
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bc
	yh = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(yh)+uint32(_consts[168])))
	if aS == 0 {
		bm = aq
		bn = bP
		bo = bc
		goto j
	}
	mA = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < mA {
		goto gp
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = mA + 1
gp:
	yi = *(*int32)(unsafe.Add(a, uint32(b)+104))
	mB = m.Env.PyObject_Vectorcall(m, yi, cR, cQ, aS)
	a = m.M
	Fn6794(m, bc)
	a = m.M
	mC = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < mC {
		goto ct
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = mD
	if mD != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ct:
	mE = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < mE {
		goto cu
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = mF
	if mF != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
cu:
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	mG = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if 1073741823 < mG {
		goto cv
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(fJ))) = mH
	if mH != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, fJ)
	a = m.M
cv:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cS
	if mB == cS {
		bm = cS
		bn = bP
		bo = cS
		goto j
	}
	mI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = mI
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	if 1073741823 < mJ {
		goto gq
	}
	yj = m.G5
	*(*int32)(unsafe.Add(a, uint32(yj))) = mJ + 1
gq:
	yk = *(*int32)(unsafe.Add(a, uint32(c)+20))
	yl = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = yl
	Fn6794(m, yk)
	a = m.M
	ym = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = mB
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cT
	Fn6794(m, ym)
	a = m.M
	yn = *(*int32)(unsafe.Add(a, uint32(c)+24))
	yo = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = yo
	Fn6794(m, yn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cT
	fK = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fK
	mK = 176
	if fK == cT {
		dX = cT
		dY = mK
		goto y
	}
	fL = *(*int32)(unsafe.Add(a, uint32(c)+20))
	mL = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < mL {
		fM = fK
		mM = fL
		goto gr
	}
	*(*int32)(unsafe.Add(a, uint32(fL))) = mL + 1
	yp = *(*int32)(unsafe.Add(a, uint32(c)+20))
	yq = *(*int32)(unsafe.Add(a, uint32(b)+104))
	fM = yq
	mM = yp
gr:
	*(*int32)(unsafe.Add(a, uint32(fM)+16)) = mM
	fN = *(*int32)(unsafe.Add(a, uint32(c)+40))
	mN = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < mN {
		fO = fM
		mO = fN
		goto gs
	}
	*(*int32)(unsafe.Add(a, uint32(fN))) = mN + 1
	yr = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ys = *(*int32)(unsafe.Add(a, uint32(b)+104))
	fO = ys
	mO = yr
gs:
	*(*int32)(unsafe.Add(a, uint32(fO)+20)) = mO
	fP = *(*int32)(unsafe.Add(a, uint32(c)+24))
	mP = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < mP {
		fQ = fO
		mQ = fP
		goto gt
	}
	*(*int32)(unsafe.Add(a, uint32(fP))) = mP + 1
	yt = *(*int32)(unsafe.Add(a, uint32(c)+24))
	yu = *(*int32)(unsafe.Add(a, uint32(b)+104))
	fQ = yu
	mQ = yt
gt:
	*(*int32)(unsafe.Add(a, uint32(fQ)+24)) = mQ
	fR = 0
	yv = *(*int32)(unsafe.Add(a, uint32(c)+16))
	yw = *(*int32)(unsafe.Add(a, uint32(c)+32))
	yx = m.Env.PyObject_SetItem(m, yv, yw, fQ)
	a = m.M
	if yx < fR {
		bm = fR
		bn = mK
		bo = fR
		goto j
	}
	fS = *(*int32)(unsafe.Add(a, uint32(b)+104))
	mR = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < mR {
		goto cw
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(fS))) = mS
	if mS != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, fS)
	a = m.M
cw:
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cU
	yy = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn6794(m, yy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cU
	yz = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn6794(m, yz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cU
	yA = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn6794(m, yA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cU
	Fn6985(m, l1, cK, cJ, cL)
	a = m.M
	goto fT
gg:
	x8 = m.Env.PyObject_GetAttr(m, fD, mo)
	a = m.M
	U = x8
	goto gh
gi:
	mq = 0
	mr = m.Env.PyObject_IsTrue(m, U)
	a = m.M
	if mq <= mr {
		ms = mr
		goto gj
	}
	bm = U
	bn = bP
	bo = mq
	goto j
gk:
	aq = ye
	goto gl
gn:
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(fE)+12))
	mw = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < mw {
		goto gu
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = mw + 1
gu:
	mx = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < mx {
		goto gv
	}
	*(*int32)(unsafe.Add(a, uint32(fF))) = mx + 1
gv:
	fG = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fF
	fH = 1
	fI = b + 92
	my = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < my {
		bc = bQ
		cQ = fH
		cR = fI
		goto aG
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(fG))) = mz
	if mz != 0 {
		bc = bQ
		cQ = fH
		cR = fI
		goto aG
	}
	m.Env.X_Py_Dealloc(m, fG)
	a = m.M
	bc = bQ
	cQ = fH
	cR = fI
	goto aG
ci:
	y6 = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(y6)+uint32(_consts[184])))
	f9 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	y7 = *(*int32)(unsafe.Add(a, uint32(f9)+4))
	nq = *(*int32)(unsafe.Add(a, uint32(y7)+72))
	if nq == 0 {
		goto gw
	}
	y8 = m.T0[nq].(func(*base.Module, int32, int32) int32)(m, f9, np)
	a = m.M
	c2 = y8
gx:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c2
	ga = 0
	gb = 189
	if c2 == ga {
		d = l0
		e = l1
		f = b
		g = ga
		h = gb
		goto a
	}
	za = m.G1
	zb = *(*int32)(unsafe.Add(a, uint32(za)+uint32(_consts[8])))
	nr = Fn6990(m, c2, zb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = nr
	if nr == 0 {
		d = l0
		e = l1
		f = b
		g = ga
		h = gb
		goto a
	}
	gc = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ns = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < ns {
		goto cx
	}
	nt = ns + -1
	*(*int32)(unsafe.Add(a, uint32(gc))) = nt
	if nt != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, gc)
	a = m.M
cx:
	nu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = nu
	zc = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(zc)+uint32(_consts[184])))
	nw = *(*int32)(unsafe.Add(a, uint32(b)+116))
	gd = *(*int32)(unsafe.Add(a, uint32(c)+44))
	zd = *(*int32)(unsafe.Add(a, uint32(gd)+4))
	nx = *(*int32)(unsafe.Add(a, uint32(zd)+76))
	if nx == nu {
		goto gy
	}
	ze = m.T0[nx].(func(*base.Module, int32, int32, int32) int32)(m, gd, nv, nw)
	a = m.M
	ny = ze
gz:
	c3 = 0
	if ny < c3 {
		w = l0
		x = l1
		y = c3
		u = b
		z = c3
		A = gb
		B = c3
		goto c
	}
	ge = *(*int32)(unsafe.Add(a, uint32(b)+116))
	nz = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1073741823 < nz {
		goto cy
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(ge))) = nA
	if nA != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, ge)
	a = m.M
cy:
	nB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = nB
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c4
	nC = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < nC {
		nD = c4
		goto gA
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = nC + 1
	zg = *(*int32)(unsafe.Add(a, uint32(b)+104))
	nD = zg
gA:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = nD
	zh = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = zh
	zi = m.G1
	zj = *(*int32)(unsafe.Add(a, uint32(zi)+uint32(_consts[185])))
	nE = 0
	zk = m.Env.PyObject_VectorcallMethod(m, zj, b+92, int32(-2147483646), nE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = zk
	zl = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn6794(m, zl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = nE
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if c5 != 0 {
		goto gB
	}
	d = l0
	e = l1
	f = b
	g = nB
	h = 190
	goto a
fW:
	yN = m.Env.PyObject_GetAttr(m, f1, m6)
	a = m.M
	cZ = yN
	goto fX
fY:
	yT = m.Env.PyObject_SetAttr(m, f5, nc, nd)
	a = m.M
	nf = yT
	goto fZ
f0:
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c1
	yW = m.G1
	yX = *(*int32)(unsafe.Add(a, uint32(yW)+uint32(_consts[45])))
	nk = Fn6811(m, yX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = nk
	f7 = 183
	if nk == c1 {
		d = l0
		e = l1
		f = b
		g = c1
		h = f7
		goto a
	}
	yY = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(yY)+uint32(_consts[183])))
	f8 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	yZ = *(*int32)(unsafe.Add(a, uint32(f8)+4))
	nm = *(*int32)(unsafe.Add(a, uint32(yZ)+72))
	if nm == 0 {
		goto gC
	}
	y0 = m.T0[nm].(func(*base.Module, int32, int32) int32)(m, f8, nl)
	a = m.M
	V = y0
gD:
	if V == 0 {
		d = l0
		e = l1
		f = b
		g = c1
		h = f7
		goto a
	}
	y2 = m.G31
	if V == y2 {
		goto cz
	}
	y3 = m.G30
	if V == y3 {
		goto cz
	}
	y4 = m.G5
	if V != y4 {
		goto gE
	}
cz:
	y5 = m.G31
	ov = base.B2i32(V == y5)
	goto bt
gC:
	y1 = m.Env.PyObject_GetAttr(m, f8, nl)
	a = m.M
	V = y1
	goto gD
gE:
	nn = 0
	no = m.Env.PyObject_IsTrue(m, V)
	a = m.M
	if nn <= no {
		ov = no
		goto bt
	}
	oN = V
	oO = nn
	goto bs
gw:
	y9 = m.Env.PyObject_GetAttr(m, f9, np)
	a = m.M
	c2 = y9
	goto gx
gy:
	zf = m.Env.PyObject_SetAttr(m, gd, nv, nw)
	a = m.M
	ny = zf
	goto gz
gB:
	nF = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < nF {
		goto cA
	}
	nG = nF + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = nG
	if nG != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
cA:
	nH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = nH
	zm = m.G1
	nI = *(*int32)(unsafe.Add(a, uint32(zm)+uint32(_consts[183])))
	gf = *(*int32)(unsafe.Add(a, uint32(c)+44))
	zn = *(*int32)(unsafe.Add(a, uint32(gf)+4))
	nJ = *(*int32)(unsafe.Add(a, uint32(zn)+72))
	if nJ == nH {
		goto gF
	}
	zo = m.T0[nJ].(func(*base.Module, int32, int32) int32)(m, gf, nI)
	a = m.M
	ah = zo
gG:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ah
	nK = 191
	if ah == 0 {
		d0 = nK
		goto w
	}
	zq = m.G31
	if ah == zq {
		goto cB
	}
	zr = m.G30
	if ah == zr {
		goto cB
	}
	zs = m.G5
	if ah != zs {
		goto gH
	}
cB:
	zt = m.G31
	nM = base.B2i32(ah != zt)
	c7 = ah
gI:
	nN = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < nN {
		goto cC
	}
	nO = nN + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = nO
	if nO != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
cC:
	nP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = nP
	if nM != 0 {
		goto am
	}
	nQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = nQ
	zv = m.G1
	zw = *(*int32)(unsafe.Add(a, uint32(zv)+uint32(_consts[49])))
	bU = Fn6811(m, zw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bU
	gg = 192
	if bU == nQ {
		d = l0
		e = l1
		f = b
		g = nP
		h = gg
		goto a
	}
	zx = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	zy = m.G43
	if zx != zy {
		c8 = -2147483648
		c9 = ae
		goto aH
	}
	gh = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gh
	gi = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	nR = *(*int32)(unsafe.Add(a, uint32(gh)))
	if 1073741823 < nR {
		goto gJ
	}
	*(*int32)(unsafe.Add(a, uint32(gh))) = nR + 1
gJ:
	nS = *(*int32)(unsafe.Add(a, uint32(gi)))
	if 1073741823 < nS {
		goto gK
	}
	*(*int32)(unsafe.Add(a, uint32(gi))) = nS + 1
gK:
	gj = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = gi
	gk = 1
	gl = b + 92
	nT = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < nT {
		c8 = gk
		c9 = gl
		goto aH
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(gj))) = nU
	if nU != 0 {
		c8 = gk
		c9 = gl
		goto aH
	}
	m.Env.X_Py_Dealloc(m, gj)
	a = m.M
	c8 = gk
	c9 = gl
aH:
	gm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gm
	zz = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = zz
	da = *(*int32)(unsafe.Add(a, uint32(b)+112))
	zA = Fn6812(m, da, c9, c8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = zA
	zB = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn6794(m, zB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gm
	nV = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < nV {
		goto cD
	}
	nW = nV + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = nW
	if nW != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
cD:
	nX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = nX
	nY = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if nY == nX {
		d = l0
		e = l1
		f = b
		g = gm
		h = gg
		goto a
	}
	nZ = Fn6969(m, l0, nY, b+124)
	a = m.M
	gn = *(*int32)(unsafe.Add(a, uint32(b)+116))
	n0 = *(*int32)(unsafe.Add(a, uint32(gn)))
	if 1073741823 < n0 {
		goto cE
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(gn))) = n1
	if n1 != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, gn)
	a = m.M
cE:
	n2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = n2
	if nZ == 1 {
		goto ed
	}
	n3 = 0
	if nZ != 0 {
		w = l0
		x = l1
		y = n3
		u = b
		z = n2
		A = gg
		B = n3
		goto c
	}
	gp = *(*int32)(unsafe.Add(a, uint32(b)+124))
	n4 = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < n4 {
		goto cF
	}
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(gp))) = n5
	if n5 != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, gp)
	a = m.M
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	goto am
gF:
	zp = m.Env.PyObject_GetAttr(m, gf, nI)
	a = m.M
	ah = zp
	goto gG
gH:
	c6 = 0
	nL = m.Env.PyObject_IsTrue(m, ah)
	a = m.M
	if nL < c6 {
		w = l0
		x = l1
		y = c6
		u = b
		z = c6
		A = nK
		B = c6
		goto c
	}
	zu = *(*int32)(unsafe.Add(a, uint32(b)+116))
	nM = base.B2i32(nL == 0)
	c7 = zu
	goto gI
bB:
	ob = Fn6823(m, gq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ob
	if ob != 0 {
		goto by
	}
	d = l0
	e = l1
	f = b
	g = 0
	h = 194
	goto a
ec:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bB
d6:
	oe = m.Env.PyErr_Occurred(m)
	a = m.M
	if oe == 0 {
		goto cG
	}
	zJ = m.G11
	zK = *(*int32)(unsafe.Add(a, uint32(zJ)))
	zL = m.Env.PyErr_GivenExceptionMatches(m, oe, zK)
	a = m.M
	if zL != 0 {
		goto gL
	}
	of = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = of
	tV = of
	tW = 194
	goto aQ
cG:
	og = Fn6823(m, gr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = og
	if og != 0 {
		goto d8
	}
	ig = 194
	goto O
gL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cG
d9:
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(gs)+8))
	oh = *(*int32)(unsafe.Add(a, uint32(gt)))
	if 1073741823 < oh {
		goto gM
	}
	*(*int32)(unsafe.Add(a, uint32(gt))) = oh + 1
gM:
	oi = *(*int32)(unsafe.Add(a, uint32(gu)))
	if 1073741823 < oi {
		goto gN
	}
	*(*int32)(unsafe.Add(a, uint32(gu))) = oi + 1
gN:
	gv = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gu
	gw = 3
	gx = b + 92
	oj = *(*int32)(unsafe.Add(a, uint32(gv)))
	if 1073741823 < oj {
		dd = gx
		de = gw
		goto ak
	}
	ok = oj + -1
	*(*int32)(unsafe.Add(a, uint32(gv))) = ok
	if ok != 0 {
		dd = gx
		de = gw
		goto ak
	}
	m.Env.X_Py_Dealloc(m, gv)
	a = m.M
	dd = gx
	de = gw
	goto ak
ea:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = os
	if dg == 0 {
		goto aI
	}
	ot = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < ot {
		goto aI
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = ou
	if ou != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	al = l0
	ay = b
	goto e
d0:
	ar = zU
	goto d1
d3:
	bd = *(*int32)(unsafe.Add(a, uint32(gA)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bd
	gB = *(*int32)(unsafe.Add(a, uint32(gA)+8))
	oz = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < oz {
		goto gO
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = oz + 1
gO:
	oA = *(*int32)(unsafe.Add(a, uint32(gB)))
	if 1073741823 < oA {
		goto gP
	}
	*(*int32)(unsafe.Add(a, uint32(gB))) = oA + 1
gP:
	gC = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gB
	gD = 1
	gE = b + 92
	oB = *(*int32)(unsafe.Add(a, uint32(gC)))
	if 1073741823 < oB {
		bV = bd
		dh = gD
		di = gE
		goto aj
	}
	oC = oB + -1
	*(*int32)(unsafe.Add(a, uint32(gC))) = oC
	if oC != 0 {
		bV = bd
		dh = gD
		di = gE
		goto aj
	}
	m.Env.X_Py_Dealloc(m, gC)
	a = m.M
	bV = bd
	dh = gD
	di = gE
	goto aj
dT:
	gT = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	o8 = *(*int32)(unsafe.Add(a, uint32(gT)))
	if 1073741823 < o8 {
		goto gQ
	}
	*(*int32)(unsafe.Add(a, uint32(gT))) = o8 + 1
gQ:
	o9 = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < o9 {
		goto gR
	}
	*(*int32)(unsafe.Add(a, uint32(gU))) = o9 + 1
gR:
	gV = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gU
	gW = 1
	gX = b + 92
	pa = *(*int32)(unsafe.Add(a, uint32(gV)))
	if 1073741823 < pa {
		dk = gW
		dl = gX
		goto ai
	}
	pb = pa + -1
	*(*int32)(unsafe.Add(a, uint32(gV))) = pb
	if pb != 0 {
		dk = gW
		dl = gX
		goto ai
	}
	m.Env.X_Py_Dealloc(m, gV)
	a = m.M
	dk = gW
	dl = gX
	goto ai
dU:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = be
	Fn6843(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	az = b
	goto g
dP:
	pm = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < pm {
		goto gS
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = pm + 1
gS:
	g5 = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	pn = *(*int32)(unsafe.Add(a, uint32(g5)))
	if 1073741823 < pn {
		goto gT
	}
	*(*int32)(unsafe.Add(a, uint32(g5))) = pn + 1
gT:
	Au = m.Env.PyException_GetTraceback(m, aT)
	a = m.M
	j = aT
	k = g5
	l = Au
	goto dQ
bh:
	if pp == 0 {
		goto gU
	}
	Aw = *(*int32)(unsafe.Add(a, uint32(pp)+12))
	if Aw != 0 {
		Ax = Fn6824(m, dn, g6)
		a = m.M
		bY = Ax
		goto bi
	}
gU:
	Ay = Fn6825(m, dn, g6)
	a = m.M
	bY = Ay
	goto bi
dR:
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	pu = *(*int32)(unsafe.Add(a, uint32(g7)))
	if 1073741823 < pu {
		goto cH
	}
	pv = pu + -1
	*(*int32)(unsafe.Add(a, uint32(g7))) = pv
	if pv != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, g7)
	a = m.M
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	pw = *(*int32)(unsafe.Add(a, uint32(g8)))
	if 1073741823 < pw {
		px = g8
		goto gV
	}
	*(*int32)(unsafe.Add(a, uint32(g8))) = pw + 1
	Az = *(*int32)(unsafe.Add(a, uint32(b)+120))
	px = Az
gV:
	g9 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = px
	py = *(*int32)(unsafe.Add(a, uint32(g9)))
	if 1073741823 < py {
		goto cI
	}
	pz = py + -1
	*(*int32)(unsafe.Add(a, uint32(g9))) = pz
	if pz != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, g9)
	a = m.M
cI:
	pA = m.G1
	AA = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[1])))
	ha = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[58])))
	AB = *(*int32)(unsafe.Add(a, uint32(ha)+12))
	bZ = m.Env.X_PyDict_GetItem_KnownHash(m, AA, ha, AB)
	a = m.M
	if bZ == 0 {
		goto gW
	}
	pB = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < pB {
		goto gX
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = pB + 1
gX:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bZ
	pF = bZ
	goto a7
gW:
	pC = m.Env.PyErr_Occurred(m)
	a = m.M
	if pC == 0 {
		goto cJ
	}
	AC = m.G11
	AD = *(*int32)(unsafe.Add(a, uint32(AC)))
	AE = m.Env.PyErr_GivenExceptionMatches(m, pC, AD)
	a = m.M
	if AE != 0 {
		goto gY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	goto ah
cJ:
	hb = Fn6823(m, ha)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hb
	if hb != 0 {
		pF = hb
		goto a7
	}
	goto ah
gY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cJ
du:
	AU = m.G1
	pS = *(*int32)(unsafe.Add(a, uint32(AU)+uint32(_consts[184])))
	if dp == 0 {
		goto gZ
	}
	AV = m.T0[dp].(func(*base.Module, int32, int32) int32)(m, b0, pS)
	a = m.M
	X = AV
g0:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = X
	if X != 0 {
		goto g1
	}
	C = j
	D = k
	v = i
	E = l
	P = 212
	goto d
dv:
	AI = m.Env.PyObject_GetAttr(m, b0, pK)
	a = m.M
	W = AI
	goto dw
r:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bg
	if bg != 0 {
		goto dA
	}
	C = j
	D = k
	v = i
	E = l
	P = 199
	goto d
g2:
	pQ = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if pO != 0 {
		goto g3
	}
	pR = pQ
g4:
	AT = m.Env.PyLong_FromLong(m, pR+1)
	a = m.M
	bg = AT
	goto r
dx:
	AQ = m.G35
	if pM != AQ {
		goto g5
	}
	Eg = *(*float64)(unsafe.Add(a, uint32(W)+8))
	AR = m.Env.PyFloat_FromDouble(m, base.F64_add(Eg, float64(1)))
	a = m.M
	bg = AR
	goto r
dy:
	pO = hf & 2
	pP = int32(uint32(hf) >> 3)
	if pP == 1 {
		goto g2
	}
	if pP != 2 {
		goto g6
	}
	Eo = int64(*(*uint32)(unsafe.Add(a, uint32(W)+16)))
	Ep = int64(*(*uint32)(unsafe.Add(a, uint32(W)+12)))
	un = Eo<<30 | Ep
	if pO != 0 {
		goto g7
	}
	uo = un
g8:
	AL = m.Env.PyLong_FromLongLong(m, uo+1)
	a = m.M
	bg = AL
	goto r
g6:
	AM = m.G36
	AN = *(*int32)(unsafe.Add(a, uint32(AM)+48))
	AO = *(*int32)(unsafe.Add(a, uint32(AN)))
	AP = m.T0[AO].(func(*base.Module, int32, int32) int32)(m, W, b1)
	a = m.M
	bg = AP
	goto r
g7:
	uo = 0 - un
	goto g8
g5:
	AS = m.Env.PyNumber_InPlaceAdd(m, W, b1)
	a = m.M
	bg = AS
	goto r
g3:
	pR = 0 - pQ
	goto g4
gZ:
	AW = m.Env.PyObject_GetAttr(m, b0, pS)
	a = m.M
	X = AW
	goto g0
g1:
	pT = *(*int32)(unsafe.Add(a, uint32(X)+4))
	AX = m.G36
	AY = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(AY)+uint32(_consts[8])))
	if pT != AX {
		goto g9
	}
	hg = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if hg&1 == 0 {
		goto ha
	}
	pU = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < pU {
		goto hb
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = pU + 1
hb:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b2
hc:
	hh = *(*int32)(unsafe.Add(a, uint32(b)+120))
	pZ = *(*int32)(unsafe.Add(a, uint32(hh)))
	if 1073741823 < pZ {
		goto cK
	}
	p0 = pZ + -1
	*(*int32)(unsafe.Add(a, uint32(hh))) = p0
	if p0 != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, hh)
	a = m.M
cK:
	p1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = p1
	A8 = m.G1
	p2 = *(*int32)(unsafe.Add(a, uint32(A8)+uint32(_consts[184])))
	p3 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	hi = *(*int32)(unsafe.Add(a, uint32(c)+44))
	A9 = *(*int32)(unsafe.Add(a, uint32(hi)+4))
	p4 = *(*int32)(unsafe.Add(a, uint32(A9)+76))
	if p4 == p1 {
		goto hd
	}
	Ba = m.T0[p4].(func(*base.Module, int32, int32, int32) int32)(m, hi, p2, p3)
	a = m.M
	p5 = Ba
he:
	if 0 <= p5 {
		goto hf
	}
	n = j
	o = k
	p = i
	q = l
	r = 212
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bh
	if bh != 0 {
		goto hc
	}
	n = j
	o = k
	p = i
	q = l
	r = 212
	goto b
hg:
	pX = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if pV != 0 {
		goto hh
	}
	pY = pX
hi:
	A7 = m.Env.PyLong_FromLong(m, pY+1)
	a = m.M
	bh = A7
	goto s
g9:
	A4 = m.G35
	if pT != A4 {
		goto hj
	}
	Eh = *(*float64)(unsafe.Add(a, uint32(X)+8))
	A5 = m.Env.PyFloat_FromDouble(m, base.F64_add(Eh, float64(1)))
	a = m.M
	bh = A5
	goto s
ha:
	pV = hg & 2
	pW = int32(uint32(hg) >> 3)
	if pW == 1 {
		goto hg
	}
	if pW != 2 {
		goto hk
	}
	Eq = int64(*(*uint32)(unsafe.Add(a, uint32(X)+16)))
	Er = int64(*(*uint32)(unsafe.Add(a, uint32(X)+12)))
	up = Eq<<30 | Er
	if pV != 0 {
		goto hl
	}
	uq = up
hm:
	AZ = m.Env.PyLong_FromLongLong(m, uq+1)
	a = m.M
	bh = AZ
	goto s
hk:
	A0 = m.G36
	A1 = *(*int32)(unsafe.Add(a, uint32(A0)+48))
	A2 = *(*int32)(unsafe.Add(a, uint32(A1)))
	A3 = m.T0[A2].(func(*base.Module, int32, int32) int32)(m, X, b2)
	a = m.M
	bh = A3
	goto s
hl:
	uq = 0 - up
	goto hm
hj:
	A6 = m.Env.PyNumber_InPlaceAdd(m, X, b2)
	a = m.M
	bh = A6
	goto s
hh:
	pY = 0 - pX
	goto hi
hd:
	Bb = m.Env.PyObject_SetAttr(m, hi, p2, p3)
	a = m.M
	p5 = Bb
	goto he
hf:
	hj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	p6 = *(*int32)(unsafe.Add(a, uint32(hj)))
	if 1073741823 < p6 {
		goto cL
	}
	p7 = p6 + -1
	*(*int32)(unsafe.Add(a, uint32(hj))) = p7
	if p7 != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, hj)
	a = m.M
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	dq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dq
	p8 = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < p8 {
		p9 = dq
		goto hn
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = p8 + 1
	Bc = *(*int32)(unsafe.Add(a, uint32(b)+120))
	p9 = Bc
hn:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p9
	Bd = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Bd
	Be = m.G1
	Bf = *(*int32)(unsafe.Add(a, uint32(Be)+uint32(_consts[185])))
	qa = 0
	qb = m.Env.PyObject_VectorcallMethod(m, Bf, b+92, int32(-2147483646), qa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = qb
	dr = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if dr == qa {
		b3 = qb
		goto ho
	}
	qc = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < qc {
		goto cM
	}
	qd = qc + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = qd
	if qd != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
cM:
	Bg = *(*int32)(unsafe.Add(a, uint32(b)+104))
	b3 = Bg
ho:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if b3 == 0 {
		C = j
		D = k
		v = i
		E = l
		P = 213
		goto d
	}
	qe = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < qe {
		goto cN
	}
	qf = qe + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = qf
	if qf != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
cN:
	hk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = hk
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hk
	qg = m.G1
	Bh = *(*int32)(unsafe.Add(a, uint32(qg)+uint32(_consts[1])))
	hl = *(*int32)(unsafe.Add(a, uint32(qg)+uint32(_consts[36])))
	Bi = *(*int32)(unsafe.Add(a, uint32(hl)+12))
	ds = m.Env.X_PyDict_GetItem_KnownHash(m, Bh, hl, Bi)
	a = m.M
	if ds == hk {
		goto hp
	}
	qh = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < qh {
		goto hq
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = qh + 1
hq:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ds
hr:
	qk = m.G1
	Bm = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[1])))
	hm = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[52])))
	Bn = *(*int32)(unsafe.Add(a, uint32(hm)+12))
	dt = m.Env.X_PyDict_GetItem_KnownHash(m, Bm, hm, Bn)
	a = m.M
	if dt == 0 {
		goto hs
	}
	ql = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < ql {
		goto ht
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = ql + 1
ht:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dt
hu:
	hn = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Br = *(*int32)(unsafe.Add(a, uint32(hn)+4))
	Bs = m.G43
	if Br != Bs {
		du = -2147483646
		dv = b + 96
		goto aJ
	}
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ho
	hp = *(*int32)(unsafe.Add(a, uint32(hn)+8))
	qo = *(*int32)(unsafe.Add(a, uint32(ho)))
	if 1073741823 < qo {
		goto hv
	}
	*(*int32)(unsafe.Add(a, uint32(ho))) = qo + 1
hv:
	qp = *(*int32)(unsafe.Add(a, uint32(hp)))
	if 1073741823 < qp {
		goto hw
	}
	*(*int32)(unsafe.Add(a, uint32(hp))) = qp + 1
hw:
	hq = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = hp
	hr = 3
	hs = b + 92
	qq = *(*int32)(unsafe.Add(a, uint32(hq)))
	if 1073741823 < qq {
		du = hr
		dv = hs
		goto aJ
	}
	qr = qq + -1
	*(*int32)(unsafe.Add(a, uint32(hq))) = qr
	if qr != 0 {
		du = hr
		dv = hs
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, hq)
	a = m.M
	du = hr
	dv = hs
aJ:
	Bt = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Bt
	Bu = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Bu
	Bv = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Bv
	Bw = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Bx = Fn6812(m, Bw, dv, du)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Bx
	dw = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if dw == 0 {
		goto aK
	}
	qs = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < qs {
		goto aK
	}
	qt = qs + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = qt
	if qt != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	ht = *(*int32)(unsafe.Add(a, uint32(b)+116))
	qu = *(*int32)(unsafe.Add(a, uint32(ht)))
	if 1073741823 < qu {
		goto cO
	}
	qv = qu + -1
	*(*int32)(unsafe.Add(a, uint32(ht))) = qv
	if qv != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, ht)
	a = m.M
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	hu = *(*int32)(unsafe.Add(a, uint32(b)+112))
	qw = *(*int32)(unsafe.Add(a, uint32(hu)))
	if 1073741823 < qw {
		goto cP
	}
	qx = qw + -1
	*(*int32)(unsafe.Add(a, uint32(hu))) = qx
	if qx != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, hu)
	a = m.M
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	qy = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if qy != 0 {
		goto hx
	}
	n = j
	o = k
	p = i
	q = l
	r = 214
	goto b
hp:
	qi = m.Env.PyErr_Occurred(m)
	a = m.M
	if qi == 0 {
		goto cQ
	}
	Bj = m.G11
	Bk = *(*int32)(unsafe.Add(a, uint32(Bj)))
	Bl = m.Env.PyErr_GivenExceptionMatches(m, qi, Bk)
	a = m.M
	if Bl != 0 {
		goto hy
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	n = j
	o = k
	p = i
	q = l
	r = 214
	goto b
cQ:
	qj = Fn6823(m, hl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = qj
	if qj != 0 {
		goto hr
	}
	n = j
	o = k
	p = i
	q = l
	r = 214
	goto b
hy:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cQ
hs:
	qm = m.Env.PyErr_Occurred(m)
	a = m.M
	if qm == 0 {
		goto cR
	}
	Bo = m.G11
	Bp = *(*int32)(unsafe.Add(a, uint32(Bo)))
	Bq = m.Env.PyErr_GivenExceptionMatches(m, qm, Bp)
	a = m.M
	if Bq != 0 {
		goto hz
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	n = j
	o = k
	p = i
	q = l
	r = 214
	goto b
cR:
	qn = Fn6823(m, hm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = qn
	if qn != 0 {
		goto hu
	}
	n = j
	o = k
	p = i
	q = l
	r = 214
	goto b
hz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cR
hx:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = qy
	dG = b + 104
	aY = j
	aZ = k
	a0 = i
	a1 = l
	goto A
dB:
	BB = m.Env.PyObject_SetAttr(m, hw, qC, qD)
	a = m.M
	qF = BB
	goto dC
dD:
	BF = m.Env.PyObject_GetAttr(m, hy, qJ)
	a = m.M
	aU = BF
	goto dE
t:
	rn = 0
	*(*int32)(unsafe.Add(a, uint32(b5))) = rn
	B8 = m.G1
	ro = *(*int32)(unsafe.Add(a, uint32(B8)+uint32(_consts[181])))
	hK = *(*int32)(unsafe.Add(a, uint32(c)+44))
	B9 = *(*int32)(unsafe.Add(a, uint32(hK)+4))
	rp = *(*int32)(unsafe.Add(a, uint32(B9)+72))
	if rp == rn {
		goto hA
	}
	Ca = m.T0[rp].(func(*base.Module, int32, int32) int32)(m, hK, ro)
	a = m.M
	hL = Ca
hB:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hL
	rq = 205
	if hL == 0 {
		n = j
		o = k
		p = i
		q = l
		r = rq
		goto b
	}
	Cc = *(*int32)(unsafe.Add(a, uint32(c)+36))
	hM = m.Env.PyDict_Copy(m, Cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hM
	if hM == 0 {
		n = j
		o = k
		p = i
		q = l
		r = rq
		goto b
	}
	Cd = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Ce = *(*int32)(unsafe.Add(a, uint32(c)+8))
	rr = Fn6857(m, Cd, Ce, hM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = rr
	rs = 205
	if rr == 0 {
		C = j
		D = k
		v = i
		E = l
		P = rs
		goto d
	}
	hN = *(*int32)(unsafe.Add(a, uint32(b)+104))
	rt = *(*int32)(unsafe.Add(a, uint32(hN)))
	if 1073741823 < rt {
		goto cS
	}
	ru = rt + -1
	*(*int32)(unsafe.Add(a, uint32(hN))) = ru
	if ru != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, hN)
	a = m.M
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	hO = *(*int32)(unsafe.Add(a, uint32(b)+116))
	rv = *(*int32)(unsafe.Add(a, uint32(hO)))
	if 1073741823 < rv {
		goto cT
	}
	rw = rv + -1
	*(*int32)(unsafe.Add(a, uint32(hO))) = rw
	if rw != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, hO)
	a = m.M
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	Cf = *(*int32)(unsafe.Add(a, uint32(b)+120))
	rx = Fn6969(m, l0, Cf, b+124)
	a = m.M
	hP = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ry = *(*int32)(unsafe.Add(a, uint32(hP)))
	if 1073741823 < ry {
		goto cU
	}
	rz = ry + -1
	*(*int32)(unsafe.Add(a, uint32(hP))) = rz
	if rz != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, hP)
	a = m.M
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if rx == 1 {
		goto hC
	}
	if rx != 0 {
		C = j
		D = k
		v = i
		E = l
		P = rs
		goto d
	}
	Cg = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	hQ = Cg
	H = j
	I = k
	J = i
	K = l
	goto ae
cV:
	m.Env.X_Py_Dealloc(m, rl)
	a = m.M
	b5 = rm
	goto t
bd:
	BY = m.G1
	q8 = *(*int32)(unsafe.Add(a, uint32(BY)+uint32(_consts[163])))
	hF = *(*int32)(unsafe.Add(a, uint32(c)+44))
	BZ = *(*int32)(unsafe.Add(a, uint32(hF)+4))
	q9 = *(*int32)(unsafe.Add(a, uint32(BZ)+72))
	if q9 == 0 {
		goto hD
	}
	B0 = m.T0[q9].(func(*base.Module, int32, int32) int32)(m, hF, q8)
	a = m.M
	dA = B0
hE:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dA
	hG = 203
	if dA == 0 {
		n = j
		o = k
		p = i
		q = l
		r = hG
		goto b
	}
	B2 = m.G1
	B3 = *(*int32)(unsafe.Add(a, uint32(B2)+uint32(_consts[8])))
	ra = Fn6990(m, dA, B3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ra
	if ra == 0 {
		n = j
		o = k
		p = i
		q = l
		r = hG
		goto b
	}
	hH = *(*int32)(unsafe.Add(a, uint32(b)+116))
	rb = *(*int32)(unsafe.Add(a, uint32(hH)))
	if 1073741823 < rb {
		goto cW
	}
	rc = rb + -1
	*(*int32)(unsafe.Add(a, uint32(hH))) = rc
	if rc != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, hH)
	a = m.M
cW:
	rd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = rd
	B4 = m.G1
	re = *(*int32)(unsafe.Add(a, uint32(B4)+uint32(_consts[163])))
	rf = *(*int32)(unsafe.Add(a, uint32(b)+104))
	hI = *(*int32)(unsafe.Add(a, uint32(c)+44))
	B5 = *(*int32)(unsafe.Add(a, uint32(hI)+4))
	rg = *(*int32)(unsafe.Add(a, uint32(B5)+76))
	if rg == rd {
		goto hF
	}
	B6 = m.T0[rg].(func(*base.Module, int32, int32, int32) int32)(m, hI, re, rf)
	a = m.M
	rh = B6
hG:
	if rh < 0 {
		n = j
		o = k
		p = i
		q = l
		r = hG
		goto b
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ri = *(*int32)(unsafe.Add(a, uint32(hJ)))
	if ri <= 1073741823 {
		goto hH
	}
	b5 = b + 104
	goto t
dF:
	BK = m.Env.PyObject_GetAttr(m, hz, qO)
	a = m.M
	hA = BK
	goto dG
dH:
	BO = m.Env.PyObject_GetAttr(m, hB, qQ)
	a = m.M
	dx = BO
	goto dI
dM:
	q5 = *(*int32)(unsafe.Add(a, uint32(dz)))
	if !(q5 <= 1073741823) {
		b5 = b + 116
		goto t
	}
	q6 = q5 + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = q6
	q7 = b + 116
	if q6 == 0 {
		rl = dz
		rm = q7
		goto cV
	}
	b5 = q7
	goto t
hD:
	B1 = m.Env.PyObject_GetAttr(m, hF, q8)
	a = m.M
	dA = B1
	goto hE
hF:
	B7 = m.Env.PyObject_SetAttr(m, hI, re, rf)
	a = m.M
	rh = B7
	goto hG
hH:
	rj = ri + -1
	*(*int32)(unsafe.Add(a, uint32(hJ))) = rj
	rk = b + 104
	if rj != 0 {
		b5 = rk
		goto t
	}
	rl = hJ
	rm = rk
	goto cV
hA:
	Cb = m.Env.PyObject_GetAttr(m, hK, ro)
	a = m.M
	hL = Cb
	goto hB
hC:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = j
	Fn6843(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	az = b
	goto g
dh:
	Ck = m.Env.PyObject_GetAttr(m, hR, rB)
	a = m.M
	aV = Ck
	goto di
u:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b8
	goto a3
dj:
	Dm = m.G5
	sn = *(*int32)(unsafe.Add(a, uint32(Dm)))
	if 1073741823 < sn {
		goto hI
	}
	Dn = m.G5
	*(*int32)(unsafe.Add(a, uint32(Dn))) = sn + 1
hI:
	Do = m.G5
	h3 = Do
	goto ds
dk:
	rI = m.Env.PyErr_Occurred(m)
	a = m.M
	if rI == 0 {
		goto cX
	}
	Co = m.G11
	Cp = *(*int32)(unsafe.Add(a, uint32(Co)))
	Cq = m.Env.PyErr_GivenExceptionMatches(m, rI, Cp)
	a = m.M
	if Cq != 0 {
		goto hJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	n = H
	o = I
	p = J
	q = K
	r = aW
	goto b
cX:
	hT = Fn6823(m, hS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = hT
	if hT == 0 {
		n = H
		o = I
		p = J
		q = K
		r = aW
		goto b
	}
	aX = hT
	goto dm
hJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cX
dn:
	hU = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hU
	hV = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	rJ = *(*int32)(unsafe.Add(a, uint32(hU)))
	if 1073741823 < rJ {
		goto hK
	}
	*(*int32)(unsafe.Add(a, uint32(hU))) = rJ + 1
hK:
	rK = *(*int32)(unsafe.Add(a, uint32(hV)))
	if 1073741823 < rK {
		goto hL
	}
	*(*int32)(unsafe.Add(a, uint32(hV))) = rK + 1
hL:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = hV
	hW = 1
	hX = b + 92
	rL = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < rL {
		dB = hX
		dC = hW
		goto af
	}
	rM = rL + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = rM
	if rM != 0 {
		dB = hX
		dC = hW
		goto af
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	dB = hX
	dC = hW
	goto af
do:
	CA = m.Env.PyObject_GetAttr(m, hZ, rT)
	a = m.M
	s = CA
	goto dp
hM:
	Dl = m.Env.PyLong_FromSsize_t(m, sa+r7)
	a = m.M
	Y = Dl
	goto f
hN:
	Dk = m.Env.PyNumber_Add(m, t, s)
	a = m.M
	Y = Dk
	goto f
E:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	n = H
	o = I
	p = J
	q = K
	r = aW
	goto b
aL:
	si = *(*int32)(unsafe.Add(a, uint32(h0)+48))
	if si == 0 {
		goto F
	}
	sj = *(*int32)(unsafe.Add(a, uint32(si)))
	if sj == 0 {
		goto F
	}
	C8 = m.G41
	sk = m.T0[sj].(func(*base.Module, int32, int32) int32)(m, t, s)
	a = m.M
	if C8 != sk {
		Y = sk
		goto f
	}
	C9 = m.G41
	sl = *(*int32)(unsafe.Add(a, uint32(C9)))
	if 1073741823 < sl {
		goto F
	}
	Da = m.G41
	sm = sl + -1
	*(*int32)(unsafe.Add(a, uint32(Da))) = sm
	if sm != 0 {
		goto F
	}
	Db = m.G41
	m.Env.X_Py_Dealloc(m, Db)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 43
	Dc = *(*int32)(unsafe.Add(a, uint32(s)+4))
	Dd = *(*int32)(unsafe.Add(a, uint32(Dc)+12))
	De = *(*int32)(unsafe.Add(a, uint32(t)+4))
	Df = *(*int32)(unsafe.Add(a, uint32(De)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Df
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Dd
	Dg = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 92
	Dh = m.G10
	Di = *(*int32)(unsafe.Add(a, uint32(Dh)))
	Dj = m.Env.PyErr_Format(m, Di, Dg+125184, b+32)
	a = m.M
	goto E
aM:
	El = *(*float64)(unsafe.Add(a, uint32(s)+8))
	C7 = m.Env.PyFloat_FromDouble(m, base.F64_add(ii, El))
	a = m.M
	Y = C7
	goto f
hO:
	uj = m.Env.PyLong_AsDouble(m, t)
	a = m.M
	if base.F64_ne(uj, float64(-1)) != 0 {
		ii = uj
		goto aM
	}
	C6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if C6 != 0 {
		goto E
	}
	ii = float64(-1)
	goto aM
hP:
	ii = base.F64_convert_i32_s(sg)
	goto aM
v:
	*(*int32)(unsafe.Add(a, uint32(bi))) = b7 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bi
	goto a3
dq:
	CX = m.G36
	if rV != CX {
		goto hN
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	CY = m.G36
	if h0 != CY {
		goto hQ
	}
	r6 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if 15 < uint32(r6) {
		goto hR
	}
	CZ = *(*int32)(unsafe.Add(a, uint32(t)+12))
	r7 = CZ * (1 - r6&3)
	if r7 != 0 {
		goto hS
	}
	r8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741824 <= r8 {
		b8 = s
		goto u
	}
	b7 = r8
	bi = s
	goto v
dr:
	CE = m.G36
	if dE != CE {
		goto hT
	}
	rW = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if 15 < uint32(rW) {
		goto hU
	}
	CF = *(*int32)(unsafe.Add(a, uint32(s)+12))
	rX = CF * (1 - rW&3)
	if rX != 0 {
		goto hV
	}
	rY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741824 <= rY {
		b8 = t
		goto u
	}
	b7 = rY
	bi = t
	goto v
hT:
	CI = int32(*(*uint8)(unsafe.Add(a, uint32(dE)+87)))
	if CI&1 == 0 {
		goto aN
	}
	CJ = m.G35
	rZ = *(*int32)(unsafe.Add(a, uint32(CJ)+48))
	if rZ == 0 {
		goto aN
	}
	r0 = *(*int32)(unsafe.Add(a, uint32(rZ)))
	if r0 == 0 {
		goto aN
	}
	CK = m.T0[r0].(func(*base.Module, int32, int32) int32)(m, t, s)
	a = m.M
	Y = CK
	goto f
aO:
	Ek = *(*float64)(unsafe.Add(a, uint32(t)+8))
	CH = m.Env.PyFloat_FromDouble(m, base.F64_add(ih, Ek))
	a = m.M
	Y = CH
	goto f
hU:
	ui = m.Env.PyLong_AsDouble(m, s)
	a = m.M
	if base.F64_ne(ui, float64(-1)) != 0 {
		ih = ui
		goto aO
	}
	CG = m.Env.PyErr_Occurred(m)
	a = m.M
	if CG != 0 {
		goto E
	}
	ih = float64(-1)
	goto aO
hV:
	ih = base.F64_convert_i32_s(rX)
	goto aO
aN:
	r1 = *(*int32)(unsafe.Add(a, uint32(dE)+48))
	if r1 == 0 {
		goto G
	}
	r2 = *(*int32)(unsafe.Add(a, uint32(r1)))
	if r2 == 0 {
		goto G
	}
	CL = m.G41
	r3 = m.T0[r2].(func(*base.Module, int32, int32) int32)(m, t, s)
	a = m.M
	if CL != r3 {
		Y = r3
		goto f
	}
	CM = m.G41
	r4 = *(*int32)(unsafe.Add(a, uint32(CM)))
	if 1073741823 < r4 {
		goto G
	}
	CN = m.G41
	r5 = r4 + -1
	*(*int32)(unsafe.Add(a, uint32(CN))) = r5
	if r5 != 0 {
		goto G
	}
	CO = m.G41
	m.Env.X_Py_Dealloc(m, CO)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 43
	CP = *(*int32)(unsafe.Add(a, uint32(s)+4))
	CQ = *(*int32)(unsafe.Add(a, uint32(CP)+12))
	CR = *(*int32)(unsafe.Add(a, uint32(t)+4))
	CS = *(*int32)(unsafe.Add(a, uint32(CR)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = CS
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = CQ
	CT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 92
	CU = m.G10
	CV = *(*int32)(unsafe.Add(a, uint32(CU)))
	CW = m.Env.PyErr_Format(m, CV, CT+125184, b+16)
	a = m.M
	goto E
hQ:
	C4 = m.G35
	if h0 != C4 {
		goto aL
	}
	sf = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if 15 < uint32(sf) {
		goto hO
	}
	C5 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	sg = C5 * (1 - sf&3)
	if sg != 0 {
		goto hP
	}
	sh = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741824 <= sh {
		b8 = s
		goto u
	}
	b7 = sh
	bi = s
	goto v
cY:
	C2 = m.G36
	sd = *(*int32)(unsafe.Add(a, uint32(C2)+48))
	if sd == 0 {
		goto aL
	}
	se = *(*int32)(unsafe.Add(a, uint32(sd)))
	if se == 0 {
		goto aL
	}
	C3 = m.T0[se].(func(*base.Module, int32, int32) int32)(m, t, s)
	a = m.M
	Y = C3
	goto f
hR:
	C1 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if C1&1 == 0 {
		goto cY
	}
	sc = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741824 <= sc {
		b8 = t
		goto u
	}
	b7 = sc
	bi = t
	goto v
hS:
	r9 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if 15 < uint32(r9) {
		goto cY
	}
	C0 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	sa = C0 * (1 - r9&3)
	if sa != 0 {
		goto hM
	}
	sb = *(*int32)(unsafe.Add(a, uint32(t)))
	if sb < 1073741824 {
		b7 = sb
		bi = t
		goto v
	}
	b8 = t
	goto u
dt:
	h6 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	sv = *(*int32)(unsafe.Add(a, uint32(h6)))
	if 1073741823 < sv {
		dF = h5
		sw = h6
		goto hW
	}
	*(*int32)(unsafe.Add(a, uint32(h6))) = sv + 1
	Dq = *(*int32)(unsafe.Add(a, uint32(c)+48))
	Dr = *(*int32)(unsafe.Add(a, uint32(b)+120))
	dF = Dr
	sw = Dq
hW:
	*(*int32)(unsafe.Add(a, uint32(dF)+16)) = sw
	Ds = m.G5
	sx = *(*int32)(unsafe.Add(a, uint32(Ds)))
	if 1073741823 < sx {
		goto hX
	}
	Dt = m.G5
	*(*int32)(unsafe.Add(a, uint32(Dt))) = sx + 1
hX:
	Du = m.G5
	*(*int32)(unsafe.Add(a, uint32(dF)+20)) = Du
	h7 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	sy = *(*int32)(unsafe.Add(a, uint32(h7)))
	if 1073741823 < sy {
		h8 = dF
		sz = h7
		goto hY
	}
	*(*int32)(unsafe.Add(a, uint32(h7))) = sy + 1
	Dv = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Dw = *(*int32)(unsafe.Add(a, uint32(b)+120))
	h8 = Dw
	sz = Dv
hY:
	*(*int32)(unsafe.Add(a, uint32(h8)+24)) = sz
	Dx = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Dy = *(*int32)(unsafe.Add(a, uint32(c)+32))
	Dz = m.Env.PyObject_SetItem(m, Dx, Dy, h8)
	a = m.M
	if !(0 <= Dz) {
		n = H
		o = I
		p = J
		q = K
		r = 209
		goto b
	}
	h9 = b + 120
	ia = *(*int32)(unsafe.Add(a, uint32(b)+120))
	sA = *(*int32)(unsafe.Add(a, uint32(ia)))
	if 1073741823 < sA {
		dG = h9
		aY = H
		aZ = I
		a0 = J
		a1 = K
		goto A
	}
	sB = sA + -1
	*(*int32)(unsafe.Add(a, uint32(ia))) = sB
	if sB != 0 {
		dG = h9
		aY = H
		aZ = I
		a0 = J
		a1 = K
		goto A
	}
	m.Env.X_Py_Dealloc(m, ia)
	a = m.M
	dG = h9
	aY = H
	aZ = I
	a0 = J
	a1 = K
	goto A
df:
	DF = m.G1
	DG = m.Env.Py_EnterRecursiveCall(m, DF+19531)
	a = m.M
	if DG != 0 {
		goto cZ
	}
	s0 = m.T0[sZ].(func(*base.Module, int32, int32, int32) int32)(m, v, dM, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if s0 != 0 {
		a2 = s0
		goto aX
	}
	DH = m.Env.PyErr_Occurred(m)
	a = m.M
	if DH != 0 {
		goto cZ
	}
	DI = m.G1
	DJ = m.G12
	DK = *(*int32)(unsafe.Add(a, uint32(DJ)))
	m.Env.PyErr_SetString(m, DK, DI+56327)
	a = m.M
cZ:
	a2 = 0
	goto aX
dg:
	DM = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = DM
	ta = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ta
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = C
	DN = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = DN
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = ta
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = E
	DO = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = DO
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	az = b
	goto g
dd:
	DT = m.Env.PyObject_IsTrue(m, Z)
	a = m.M
	ic = DT
	goto de
da:
	D1 = m.G1
	D2 = m.Env.Py_EnterRecursiveCall(m, D1+19531)
	a = m.M
	if D2 != 0 {
		goto c0
	}
	tE = m.T0[tD].(func(*base.Module, int32, int32, int32) int32)(m, Q, tC, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if tE != 0 {
		a3 = tE
		goto aR
	}
	D3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if D3 != 0 {
		goto c0
	}
	D4 = m.G1
	D5 = m.G12
	D6 = *(*int32)(unsafe.Add(a, uint32(D5)))
	m.Env.PyErr_SetString(m, D6, D4+56327)
	a = m.M
c0:
	a3 = 0
	goto aR
db:
	*(*int64)(unsafe.Add(a, uint32(ak)+52)) = 0
	dT = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if dT == 0 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = 0
	tM = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < tM {
		goto aP
	}
	tN = tM + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = tN
	if tN != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(L)+56)) = 6
	az = N
	goto g
c9:
	dW = *(*int32)(unsafe.Add(a, uint32(R)+124))
	tR = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < tR {
		tS = dV
		goto hZ
	}
	*(*int32)(unsafe.Add(a, uint32(dV))) = tR + 1
	Eb = *(*int32)(unsafe.Add(a, uint32(cf)+48))
	tS = Eb
hZ:
	*(*int32)(unsafe.Add(a, uint32(R)+124)) = tS
	if dW == 0 {
		al = au
		ay = R
		goto e
	}
	tT = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < tT {
		al = au
		ay = R
		goto e
	}
	tU = tT + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = tU
	if tU != 0 {
		al = au
		ay = R
		goto e
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
	al = au
	ay = R
	goto e
}
func Fn12874(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, lE, b, c, lF, lG, cN, ed, lH, lI, lJ, az, lK, lL, bL, lM int32
	var lN, lO, lP, aA, ee, bM, ef, eg, lQ, lR, lS, lT, lU, lV, eh, ei int32
	var ej, ek, bN, lW, lX, lY, lZ, aB, el, bO, em, en, l3, l4, aX, l5 int32
	var l6, l7, l8, eo, ep, eq, bP, l9, ma, mb, mc, aC, er, bQ, es, et int32
	var md, me, aY, mf, bR, mg, mh, mi, mj, aD, eu, bS, ev, ew, ex, mk int32
	var cO, ml, aZ, ey, ez, mm, mn, mo, eA, cP, mp, aE, mq, mr, ms, mt int32
	var aF, eB, bT, eC, eD, mu, eE, mv, eF, mw, mx, ac, cQ, cR, eG, my int32
	var cS, mz, a0, eH, eI, mA, mB, mC, eJ, cT, ad, mD, eK, mE, eL, mF int32
	var mG, ae, eM, eN, cU, eO, eP, eQ, eR, eS, mH, eT, cV, mI, eU, mJ int32
	var mK, af, eV, mL, cW, mM, a1, eW, eX, mN, mO, mP, eY, cX, ag, mQ int32
	var eZ, mR, e0, mS, mT, ah, e1, e2, e3, cY, e4, e5, e6, e7, e8, e9 int32
	var fa, mU, mV, a2, mW, mX, mY, cZ, a3, mZ, m0, a4, fb, fc, a5, m1 int32
	var m2, aG, fd, fe, ff, bU, fg, fh, ai, m3, fi, m4, fj, m5, m6, z int32
	var fk, fl, m7, m8, c0, c1, fm, fn, fo, fp, fq, aH, a6, fr, m9, fs int32
	var na, ft, fu, fv, fw, fx, c2, fy, fz, fA, fB, nb, c3, nc, a7, fC int32
	var fD, nd, ne, nf, fE, A, ng, fF, nh, fG, ni, nj, r, bV, L, fH int32
	var fI, fJ, nk, c4, nl, a8, fK, fL, nm, nn, no, fM, B, np, fN, nq int32
	var fO, nr, ns, aj, fP, fQ, fR, nt, c5, nu, a9, fS, fT, nv, nw, nx int32
	var fU, C, ny, fV, nz, fW, nA, nB, aI, fX, fY, nC, nD, bW, c6, fZ int32
	var f0, f1, f2, ba, aJ, f3, f4, f5, c7, f6, f7, f8, f9, ga, gb, gc int32
	var gd, c8, c9, ge, gf, da, nE, g, nF, gg, gh, nG, nH, nI, gi, nJ int32
	var gj, db, nK, gk, nL, nM, nN, dc, nO, bb, dd, gl, gm, nP, gn, nQ int32
	var nR, nS, nT, nU, gp, nV, gq, nW, bc, de, gr, nX, gs, bX, gt, gu int32
	var gv, gw, df, nY, dg, ak, nZ, gx, dh, gy, di, gz, n0, gA, gB, gC int32
	var n1, dj, n2, bd, gD, gE, n3, n4, n5, gF, D, n6, gG, n7, gH, n8 int32
	var n9, dk, gI, gJ, gK, oa, dl, ob, be, gL, gM, oc, od, oe, gN, E int32
	var of, gO, og, gP, oh, oi, F, bY, gQ, gR, oj, ok, bf, bg, gS, gT int32
	var dm, gU, gV, al, N, bZ, b0, ol, gW, O, gX, gY, gZ, g0, om, g1 int32
	var on, g2, oo, op, aK, g3, g4, am, oq, or, os, b1, b2, g5, g6, g7 int32
	var g8, bh, g9, dn, ha, hb, s, hc, hd, he, hf, do, ot, ou, ov, ow int32
	var hg, hh, hi, hj, hk, bi, hl, dp, ox, oy, G, oz, hm, oA, hn, oB int32
	var oC, t, b3, ho, oD, oE, aL, aM, hp, hq, dq, hr, hs, an, bj, b4 int32
	var b5, oF, ht, bk, hu, hv, dr, hw, hx, oG, oH, oI, b6, hy, hz, hA int32
	var hB, hC, hD, hE, hF, hG, hH, hI, n, o, b7, hJ, hK, hL, hM, hN int32
	var b8, hO, hP, hQ, b9, hR, hS, hT, ds, oJ, P, u, oK, hU, oL, oM int32
	var oN, oO, oP, hV, dt, hW, du, dv, hX, hY, dw, hZ, oQ, bl, h0, oR int32
	var dx, h1, h2, ca, h3, h4, oS, oT, oU, h5, dy, h6, h7, oV, oW, Q int32
	var oX, h8, oY, h9, oZ, o0, H, ia, ib, o1, o2, bm, bn, ic, id, dz int32
	var ie, ig, bo, ao, cb, cc, o3, o4, o5, o6, cd, ih, ii, dA, bp, dB int32
	var dC, ij, ik, ap, o7, o8, o9, pa, pb, pc, dD, il, pd, pe, pf, im int32
	var in, dE, io, ip, ce, pg, ph, pi, pj, pk, pl, pm, dF, R, pn, iq int32
	var bq, ir, cf, is, po, S, aq, ar, as, it, pp, pq, pr, cg, iu, iv int32
	var iw, ix, iy, iz, iA, iB, iC, iD, iE, iF, iG, iH, br, ps, pt, pu int32
	var pv, ch, iI, iJ, ci, iK, pw, T, v, px, iL, py, pz, pA, pB, pC int32
	var iM, dG, iN, dH, dI, iO, iP, dJ, iQ, pD, bs, iR, pE, dK, iS, cj int32
	var iT, ck, iU, iV, pF, pG, cl, iW, iX, pH, iY, dL, pI, iZ, pJ, pK int32
	var I, cm, pL, pM, U, pN, i0, pO, i1, pP, pQ, at, i2, i3, i4, i5 int32
	var i6, i7, i8, i9, pR, aN, dM, pS, cn, pT, pU, pV, ja, V, jb, pW int32
	var pX, pY, jc, jd, je, jf, aO, pZ, p0, W, p1, jg, p2, jh, p3, p4 int32
	var aP, ji, jj, dN, p5, p6, p7, bt, jk, jl, bu, p8, jm, jn, p9, qa int32
	var qb, co, p, q, jo, jp, jq, cp, cq, cr, cs, bv, au, dO, jr, js int32
	var av, qc, qd, qe, qf, qg, qh, qi, qj, qk, jt, ct, ju, jv, ql, qm int32
	var cu, jw, jx, qn, qo, qp, qq, dP, aw, aQ, dQ, aR, aS, jy, cv, jz int32
	var jA, jB, jC, bw, jD, jE, jF, jG, jH, aT, jI, dR, qr, qs, dS, jJ int32
	var jK, dT, jL, jM, cw, qt, h, dU, qu, jN, jO, qv, qw, qx, jP, qy int32
	var jQ, dV, qz, jR, qA, qB, qC, dW, qD, bx, dX, jS, jT, qE, jU, qF int32
	var qG, qH, qI, qJ, jV, qK, jW, qL, by, dY, jX, qM, jY, jZ, j0, cx int32
	var j1, j2, cy, qN, qO, X, qP, j3, qQ, j4, qR, qS, w, j5, j6, qT int32
	var qU, cz, dZ, j7, j8, j9, ka, d0, bz, kb, kc, qV, kd, ke, kf, qW int32
	var J, cA, qX, kg, qY, kh, qZ, q0, ax, ki, kj, q1, kk, d1, q2, kl int32
	var q3, q4, Y, q5, q6, km, kn, ko, kp, cB, q7, q8, q9, aU, ra, bA int32
	var rb, rc, rd, re, cC, kq, kr, ks, rf, rg, rh, ri, rj, rk, ay, kt int32
	var rl, rm, rn, ku, bB, kv, kw, kx, ky, d2, kz, ro, d3, rp, bC, kA int32
	var kB, rq, rr, rs, kC, K, rt, kD, ru, kE, rv, rw, x, kF, kG, aV int32
	var d4, kH, rx, kI, ry, rz, rA, cD, cE, kJ, kK, kL, kM, kN, bD, kO int32
	var kP, rB, rC, rD, rE, kQ, d5, cF, kR, kS, kT, kU, kV, kW, kX, bE int32
	var rF, rG, rH, rI, kY, kZ, k0, rJ, cG, k1, cH, rK, rL, bF, k2, k3 int32
	var d6, rM, rN, Z, rO, k4, rP, k5, rQ, rR, y, d7, k6, k7, rS, rT int32
	var cI, cJ, k8, k9, la, lb, lc, bG, d8, ld, rU, rV, le, aW, lf, lg int32
	var d9, lh, li, lj, lk, ea, eb, ll, lm, aa, ec, ln, rW, lo, lp, lq int32
	var lr, bH, d, e, f, bI, ab, bJ, bK, cK, ls, lt, lu, lv, j, i int32
	var k, cL, lw, lx, cM, ly, lz, lA, lB, rX, lC, rY, lD int32
	var rZ, r0 float64
	var r1 int64
	l = 0
	lE = m.G0
	b = lE - 96
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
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
	lF = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch lF {
	case 0:
		goto bV
	case 1:
		goto bW
	default:
		lD = l
	}
bX:
	m.G0 = b + 96
	return lD
U:
	rY = *(*int32)(unsafe.Add(a, uint32(b)+92))
	lD = rY
	goto bX
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn12713(m, l0)
	a = m.M
	goto U
b:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cL == 0 {
		goto s
	}
	lw = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < lw {
		goto s
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = lx
	if lx != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
s:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cM == 0 {
		goto t
	}
	ly = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < ly {
		goto t
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = lz
	if lz != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
t:
	if i == 0 {
		goto u
	}
	lA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < lA {
		goto u
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = lB
	if lB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	rX = *(*int32)(unsafe.Add(a, uint32(j)+88))
	if rX == 0 {
		goto f
	}
	lC = m.G1
	Fn12859(m)
	a = m.M
	Fn12702(m, lC+36321, k, lC+903)
	a = m.M
	goto f
g:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cK == 0 {
		goto v
	}
	ls = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < ls {
		goto v
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = lt
	if lt != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
v:
	if ab == 0 {
		goto w
	}
	lu = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < lu {
		goto w
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = lv
	if lv != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
w:
	j = bI
	i = bJ
	k = bK
	goto b
a:
	bI = d
	ab = 0
	bJ = e
	bK = f
	goto g
V:
	d = l1
	e = 0
	f = 295
	goto a
W:
	d = l1
	e = 0
	f = 296
	goto a
h:
	d = l1
	e = 0
	f = bH
	goto a
X:
	d = l1
	e = lr
	f = 299
	goto a
x:
	d = l1
	e = 0
	f = 344
	goto a
bY:
	Fn12723(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto U
i:
	ec = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ln = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < ln {
		lo = ec
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(ec))) = ln + 1
	rW = *(*int32)(unsafe.Add(a, uint32(c)+40))
	lo = rW
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = lo
	if aa == 0 {
		goto f
	}
	lp = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < lp {
		goto f
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = lq
	if lq != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto f
Y:
	l3 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	l4 = m.G5
	if l3 == l4 {
		goto Z
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+48))
	l5 = m.G31
	if aX == l5 {
		goto aa
	}
	l6 = m.G30
	if aX == l6 {
		goto aa
	}
	l7 = m.G5
	if aX != l7 {
		goto b0
	}
aa:
	l8 = m.G31
	eq = base.B2i32(aX == l8)
b1:
	if eq != 0 {
		goto Z
	}
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = bP
	l9 = m.G1
	ma = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ma
	mb = m.G25
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	aC = Fn12691(m, mc, b+4, -2147483647, bP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aC
	er = 287
	if aC == bP {
		j = l1
		i = bP
		k = er
		goto b
	}
	bQ = 0
	Fn12692(m, aC, bQ, bQ, bQ)
	a = m.M
	es = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < es {
		goto ab
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = et
	if et != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	j = l1
	i = bQ
	k = er
	goto b
ac:
	if ek != 0 {
		goto Y
	}
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = bN
	lW = m.G1
	lX = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = lX
	lY = m.G25
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	aB = Fn12691(m, lZ, b+4, -2147483647, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aB
	el = 283
	if aB == bN {
		j = l1
		i = bN
		k = el
		goto b
	}
	bO = 0
	Fn12692(m, aB, bO, bO, bO)
	a = m.M
	em = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < em {
		goto ad
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = en
	if en != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	j = l1
	i = bO
	k = el
	goto b
bW:
	ej = 0
	if l2 != 0 {
		aa = ej
		goto i
	}
	d = l1
	e = ej
	f = 351
	goto a
bV:
	lG = m.G5
	if l2 == lG {
		goto b2
	}
	cN = 0
	ed = 273
	if l2 == cN {
		d = l1
		e = cN
		f = ed
		goto a
	}
	lH = m.G1
	lI = m.G10
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	m.Env.PyErr_SetString(m, lJ, lH+79133)
	a = m.M
	d = l1
	e = cN
	f = ed
	goto a
b2:
	az = *(*int32)(unsafe.Add(a, uint32(c)+48))
	lK = *(*int32)(unsafe.Add(a, uint32(az)+4))
	lL = m.G59
	if lK != lL {
		goto b3
	}
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = bL
	lM = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = lN
	lO = m.G10
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	aA = Fn12691(m, lP, b+4, -2147483647, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aA
	ee = 280
	if aA == bL {
		j = l1
		i = bL
		k = ee
		goto b
	}
	bM = 0
	Fn12692(m, aA, bM, bM, bM)
	a = m.M
	ef = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ef {
		goto ae
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eg
	if eg != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	j = l1
	i = bM
	k = ee
	goto b
b3:
	lQ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	lR = m.G5
	if lQ == lR {
		goto Y
	}
	lS = m.G31
	if az == lS {
		goto af
	}
	lT = m.G30
	if az == lT {
		goto af
	}
	lU = m.G5
	if az != lU {
		goto b4
	}
af:
	lV = m.G31
	ek = base.B2i32(az == lV)
	goto ac
b4:
	eh = 0
	ei = m.Env.PyObject_IsTrue(m, az)
	a = m.M
	if eh <= ei {
		ek = ei
		goto ac
	}
	d = l1
	e = eh
	f = 282
	goto a
Z:
	md = *(*int32)(unsafe.Add(a, uint32(c)+28))
	me = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if md == me {
		goto b5
	}
	mf = m.G5
	if aY == mf {
		goto b6
	}
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = bR
	mg = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = mh
	mi = m.G25
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	aD = Fn12691(m, mj, b+4, -2147483647, bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aD
	eu = 292
	if aD == bR {
		j = l1
		i = bR
		k = eu
		goto b
	}
	bS = 0
	Fn12692(m, aD, bS, bS, bS)
	a = m.M
	ev = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ev {
		goto ag
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ew
	if ew != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	j = l1
	i = bS
	k = eu
	goto b
b0:
	eo = 0
	ep = m.Env.PyObject_IsTrue(m, aX)
	a = m.M
	if eo <= ep {
		eq = ep
		goto b1
	}
	d = l1
	e = eo
	f = 286
	goto a
ah:
	if jH == 0 {
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+44))
	jI = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < jI {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = jI + 1
b7:
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dR
	qr = m.G1
	qs = *(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aT
	dS = m.Env.PyObject_VectorcallMethod(m, qs, b, int32(-2147483647), dR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dS
	jJ = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < jJ {
		goto ai
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = jK
	if jK != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
ai:
	if dS != 0 {
		goto b8
	}
	d = l1
	e = dR
	f = 335
	goto a
b9:
	jF = 0
	jG = m.Env.PyObject_IsTrue(m, br)
	a = m.M
	if jF <= jG {
		jH = jG
		goto ah
	}
	d = l1
	e = jF
	f = 334
	goto a
ca:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ch == 0 {
		goto y
	}
	iI = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < iI {
		goto y
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = iJ
	if iJ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
y:
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ci
	iK = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	pw = m.G67
	if iK == ci {
		goto aj
	}
	T = *(*int32)(unsafe.Add(a, uint32(iK)+4))
	v = *(*int32)(unsafe.Add(a, uint32(pw)))
	if T == v {
		goto cb
	}
	px = *(*int32)(unsafe.Add(a, uint32(v)+4))
	iL = *(*int32)(unsafe.Add(a, uint32(px)+84))
	if iL&67108864 == 0 {
		goto cc
	}
	py = Fn12829(m, T, v)
	a = m.M
	dK = py
ak:
	if dK == 0 {
		goto aj
	}
cb:
	iS = m.G1
	Fn12702(m, iS+36278, 311, iS+903)
	a = m.M
	Fn12840(m, l1, b+80, b+84, b+88)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(b)+84))
	iT = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < iT {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = iT + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(c)+44))
	iU = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < iU {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = iU + 1
ce:
	iV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iV
	*(*int32)(unsafe.Add(a, uint32(b))) = ck
	pF = m.G1
	pG = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[191])))
	cl = m.Env.PyObject_VectorcallMethod(m, pG, b, int32(-2147483647), iV)
	a = m.M
	Fn12674(m, ck)
	a = m.M
	if cl != 0 {
		goto cf
	}
	p = 0
	q = 313
d:
	jo = p
	jp = 0
	jq = q
cg:
	cp = jo
	cq = 0
	cr = jp
	cs = jq
z:
	bv = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	Fn12674(m, cr)
	a = m.M
	Fn12674(m, cp)
	a = m.M
	Fn12674(m, cq)
	a = m.M
	Fn12674(m, au)
	a = m.M
	Fn12841(m, bv, b+56, b+60, b+64)
	a = m.M
	Fn12840(m, bv, b+44, b+48, b+52)
	a = m.M
	dO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	jr = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < jr {
		goto al
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = js
	if js != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
al:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = av
	qc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	qd = *(*int32)(unsafe.Add(a, uint32(b)+60))
	qe = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn12832(m, bv, qc, qd, qe)
	a = m.M
	qf = *(*int32)(unsafe.Add(a, uint32(b)+44))
	qg = *(*int32)(unsafe.Add(a, uint32(b)+48))
	qh = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn12730(m, bv, qf, qg, qh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	qi = *(*int32)(unsafe.Add(a, uint32(b)+76))
	qj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	qk = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aw = bv
	aQ = qi
	dQ = qj
	aR = cs
	aS = qk
am:
	jy = *(*int32)(unsafe.Add(a, uint32(aw)+92))
	cv = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = dQ
	if cv == 0 {
		goto A
	}
	jz = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < jz {
		goto A
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = jA
	if jA != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
A:
	if aS == 0 {
		goto B
	}
	jB = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < jB {
		goto B
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = jC
	if jC != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
B:
	bw = 0
	if aQ == bw {
		d = aw
		e = bw
		f = aR
		goto a
	}
	jD = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < jD {
		d = aw
		e = bw
		f = aR
		goto a
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = jE
	if jE != 0 {
		d = aw
		e = bw
		f = aR
		goto a
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	d = aw
	e = bw
	f = aR
	goto a
an:
	br = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ps = m.G31
	if br == ps {
		goto ao
	}
	pt = m.G30
	if br == pt {
		goto ao
	}
	pu = m.G5
	if br != pu {
		goto b9
	}
ao:
	pv = m.G31
	jH = base.B2i32(br == pv)
	goto ah
ap:
	m3 = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[192])))
	m4 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(m4)+72))
	if fj == 0 {
		goto ch
	}
	m5 = m.T0[fj].(func(*base.Module, int32, int32) int32)(m, ai, fi)
	a = m.M
	z = m5
ci:
	if z == 0 {
		goto V
	}
	fk = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fk {
		goto aq
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fl
	if fl != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	m7 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	m8 = m.G43
	if m7 == m8 {
		goto cj
	}
	fq = b + 4
	aH = 0
	a6 = z
	fr = -2147483647
ck:
	*(*int32)(unsafe.Add(a, uint32(b))) = aH
	m9 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = m9
	fs = 0
	na = Fn12691(m, a6, fq, fr, fs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = na
	if aH == fs {
		goto C
	}
	ft = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ft {
		goto C
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fu
	if fu != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
C:
	fv = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fv {
		goto ar
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fw
	if fw != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
ar:
	fx = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if fx != 0 {
		goto cl
	}
	j = l1
	i = 0
	k = 295
	goto b
b5:
	mp = m.G5
	if aY != mp {
		goto cm
	}
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = aE
	mq = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = mr
	ms = m.G25
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	aF = Fn12691(m, mt, b+4, -2147483647, aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aF
	Fn12674(m, aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aE
	eB = 326
	if aF == aE {
		d = l1
		e = aE
		f = eB
		goto a
	}
	bT = 0
	Fn12692(m, aF, bT, bT, bT)
	a = m.M
	eC = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eC {
		goto as
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eD
	if eD != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	d = l1
	e = bT
	f = eB
	goto a
b6:
	ex = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[194])))
	cO = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[195])))
	ml = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	aZ = m.Env.X_PyDict_GetItem_KnownHash(m, mk, cO, ml)
	a = m.M
	if aZ == 0 {
		goto cn
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ey {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ey + 1
co:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aZ
	ai = aZ
	goto ap
cn:
	ez = m.Env.PyErr_Occurred(m)
	a = m.M
	if ez == 0 {
		goto at
	}
	mm = m.G11
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	mo = m.Env.PyErr_GivenExceptionMatches(m, ez, mn)
	a = m.M
	if mo != 0 {
		goto cp
	}
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eA
	d = l1
	e = eA
	f = 295
	goto a
at:
	cP = Fn12705(m, cO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cP
	if cP != 0 {
		ai = cP
		goto ap
	}
	goto V
cp:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto at
cm:
	mu = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[196])))
	mv = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(mv)+72))
	if eF == 0 {
		goto cq
	}
	mw = m.T0[eF].(func(*base.Module, int32, int32) int32)(m, aY, eE)
	a = m.M
	ac = mw
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ac
	cQ = 0
	cR = 329
	if ac == cQ {
		d = l1
		e = cQ
		f = cR
		goto a
	}
	eG = m.G1
	my = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[194])))
	cS = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[197])))
	mz = *(*int32)(unsafe.Add(a, uint32(cS)+12))
	a0 = m.Env.X_PyDict_GetItem_KnownHash(m, my, cS, mz)
	a = m.M
	if a0 == 0 {
		goto cs
	}
	eH = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eH {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = eH + 1
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a0
	ad = a0
cu:
	mD = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[198])))
	mE = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(mE)+72))
	if eL == 0 {
		goto cv
	}
	mF = m.T0[eL].(func(*base.Module, int32, int32) int32)(m, ad, eK)
	a = m.M
	ae = mF
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ae
	if ae != 0 {
		goto cx
	}
	j = l1
	i = 0
	k = 329
	goto b
cq:
	mx = m.Env.PyObject_GetAttr(m, aY, eE)
	a = m.M
	ac = mx
	goto cr
cs:
	eI = m.Env.PyErr_Occurred(m)
	a = m.M
	if eI == 0 {
		goto au
	}
	mA = m.G11
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	mC = m.Env.PyErr_GivenExceptionMatches(m, eI, mB)
	a = m.M
	if mC != 0 {
		goto cy
	}
	eJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eJ
	d = l1
	e = eJ
	f = cR
	goto a
au:
	cT = Fn12705(m, cS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cT
	if cT == 0 {
		d = l1
		e = cQ
		f = cR
		goto a
	}
	ad = cT
	goto cu
cy:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto au
cv:
	mG = m.Env.PyObject_GetAttr(m, ad, eK)
	a = m.M
	ae = mG
	goto cw
cx:
	eM = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eM {
		goto av
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eN
	if eN != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
av:
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cU
	eO = Fn12868(m, ac, ae)
	a = m.M
	if !(cU <= eO) {
		d = l1
		e = cU
		f = 329
		goto a
	}
	eP = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eP {
		goto aw
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eQ
	if eQ != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	eR = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eR {
		goto ax
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = eS
	if eS != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ax:
	if eO != 0 {
		goto ay
	}
	mH = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[199])))
	cV = *(*int32)(unsafe.Add(a, uint32(c)+44))
	mI = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(mI)+72))
	if eU == 0 {
		goto cz
	}
	mJ = m.T0[eU].(func(*base.Module, int32, int32) int32)(m, cV, eT)
	a = m.M
	af = mJ
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = af
	if af != 0 {
		goto cB
	}
	j = l1
	i = 0
	k = 330
	goto b
ay:
	fa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fa
	mU = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(c)+44))
	a2 = m.Env.PyObject_Repr(m, mV)
	a = m.M
	if a2 != 0 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	d = l1
	e = fa
	f = 332
	goto a
cz:
	mK = m.Env.PyObject_GetAttr(m, cV, eT)
	a = m.M
	af = mK
	goto cA
cB:
	eV = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[194])))
	cW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[197])))
	mM = *(*int32)(unsafe.Add(a, uint32(cW)+12))
	a1 = m.Env.X_PyDict_GetItem_KnownHash(m, mL, cW, mM)
	a = m.M
	if a1 == 0 {
		goto cD
	}
	eW = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < eW {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = eW + 1
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a1
	ag = a1
cF:
	mQ = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[200])))
	mR = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(mR)+72))
	if e0 == 0 {
		goto cG
	}
	mS = m.T0[e0].(func(*base.Module, int32, int32) int32)(m, ag, eZ)
	a = m.M
	ah = mS
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ah
	e1 = 330
	if ah == 0 {
		bH = e1
		goto h
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < e2 {
		goto az
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = e3
	if e3 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
az:
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cY
	e4 = Fn12868(m, af, ah)
	a = m.M
	if e4 < cY {
		d = l1
		e = cY
		f = e1
		goto a
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < e5 {
		goto aA
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = e6
	if e6 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	e7 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < e7 {
		goto aB
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = e8
	if e8 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aB:
	e9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e9
	if e4 == e9 {
		goto an
	}
	goto ay
cD:
	eX = m.Env.PyErr_Occurred(m)
	a = m.M
	if eX == 0 {
		goto aC
	}
	mN = m.G11
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	mP = m.Env.PyErr_GivenExceptionMatches(m, eX, mO)
	a = m.M
	if mP != 0 {
		goto cI
	}
	eY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eY
	d = l1
	e = eY
	f = 330
	goto a
aC:
	cX = Fn12705(m, cW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cX
	if cX != 0 {
		ag = cX
		goto cF
	}
	d = l1
	e = 0
	f = 330
	goto a
cI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aC
cG:
	mT = m.Env.PyObject_GetAttr(m, ag, eZ)
	a = m.M
	ah = mT
	goto cH
cC:
	mW = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[201])))
	mX = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	mY = m.G17
	if mX != mY {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a2
	a3 = a2
cK:
	mZ = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[202])))
	a4 = m.Env.PyUnicode_Concat(m, m0, a3)
	a = m.M
	if a4 == 0 {
		goto aD
	}
	fb = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fb {
		goto aE
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fc
	if fc != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aE:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a5
	*(*int32)(unsafe.Add(a, uint32(b))) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a4
	m1 = m.G25
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	aG = Fn12691(m, m2, b+4, -2147483647, a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aG
	fd = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fd {
		goto aF
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fe
	if fe != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aF:
	ff = 331
	if aG == 0 {
		d = l1
		e = a5
		f = ff
		goto a
	}
	bU = 0
	Fn12692(m, aG, bU, bU, bU)
	a = m.M
	fg = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fg {
		goto aG
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fh
	if fh != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	d = l1
	e = bU
	f = ff
	goto a
aD:
	d = l1
	e = 0
	f = 332
	goto a
cJ:
	cZ = Fn12835(m, a2, mW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cZ
	if cZ == 0 {
		goto aD
	}
	a3 = cZ
	goto cK
ch:
	m6 = m.Env.PyObject_GetAttr(m, ai, fi)
	a = m.M
	z = m6
	goto ci
cj:
	c0 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	fm = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < fm {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = fm + 1
cL:
	fn = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < fn {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = fn + 1
cM:
	fo = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fo {
		goto aH
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fp
	if fp != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aH:
	fq = b
	aH = c1
	a6 = c0
	fr = 2
	goto ck
cl:
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < fy {
		goto aI
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = fz
	if fz != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
aI:
	fA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fA
	fB = m.G1
	nb = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[194])))
	c3 = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[197])))
	nc = *(*int32)(unsafe.Add(a, uint32(c3)+12))
	a7 = m.Env.X_PyDict_GetItem_KnownHash(m, nb, c3, nc)
	a = m.M
	if a7 == fA {
		goto cN
	}
	fC = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fC {
		A = a7
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = fC + 1
	A = a7
aJ:
	ng = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[197])))
	nh = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(nh)+72))
	if fG == 0 {
		goto cO
	}
	ni = m.T0[fG].(func(*base.Module, int32, int32) int32)(m, A, fF)
	a = m.M
	r = ni
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	bV = 0
	L = 296
	if r == bV {
		bI = l1
		ab = A
		bJ = bV
		bK = L
		goto g
	}
	fH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fH {
		goto aK
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fI
	if fI != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aK:
	fJ = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[194])))
	c4 = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[197])))
	nl = *(*int32)(unsafe.Add(a, uint32(c4)+12))
	a8 = m.Env.X_PyDict_GetItem_KnownHash(m, nk, c4, nl)
	a = m.M
	if a8 == 0 {
		goto cQ
	}
	fK = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fK {
		B = a8
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = fK + 1
	B = a8
aL:
	np = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[198])))
	nq = *(*int32)(unsafe.Add(a, uint32(B)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(nq)+72))
	if fO == 0 {
		goto cR
	}
	nr = m.T0[fO].(func(*base.Module, int32, int32) int32)(m, B, fN)
	a = m.M
	aj = nr
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aj
	if aj == 0 {
		bI = l1
		ab = B
		bJ = bV
		bK = L
		goto g
	}
	fP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fP {
		goto aM
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fQ
	if fQ != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aM:
	fR = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[194])))
	c5 = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[197])))
	nu = *(*int32)(unsafe.Add(a, uint32(c5)+12))
	a9 = m.Env.X_PyDict_GetItem_KnownHash(m, nt, c5, nu)
	a = m.M
	if a9 == 0 {
		goto cT
	}
	fS = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fS {
		C = a9
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = fS + 1
	C = a9
aN:
	ny = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[200])))
	nz = *(*int32)(unsafe.Add(a, uint32(C)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(nz)+72))
	if fW == 0 {
		goto cU
	}
	nA = m.T0[fW].(func(*base.Module, int32, int32) int32)(m, C, fV)
	a = m.M
	aI = nA
cV:
	if aI == 0 {
		bI = l1
		ab = C
		bJ = bV
		bK = L
		goto g
	}
	fX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fX {
		goto aO
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fY
	if fY != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aO:
	nC = *(*int32)(unsafe.Add(a, uint32(r)+4))
	nD = m.G43
	if nC == nD {
		goto cW
	}
	ba = r
	aJ = 0
	f3 = b + 4
	f4 = -2147483646
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ
	f5 = 0
	c7 = Fn12691(m, ba, f3, f4, f5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c7
	if aJ == f5 {
		goto D
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < f6 {
		goto D
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = f7
	if f7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
D:
	f8 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < f8 {
		goto aP
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = f9
	if f9 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	ga = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ga {
		goto aQ
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = gb
	if gb != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aQ:
	gc = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gc {
		goto aR
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = gd
	if gd != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aR:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c8
	if c7 == c8 {
		d = l1
		e = c8
		f = L
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = c7
	ge = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < ge {
		goto aS
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = gf
	if gf != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
aS:
	da = 0
	nE = *(*int32)(unsafe.Add(a, uint32(c)+28))
	g = Fn12875(m, nE, da, da)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	if g != 0 {
		goto cY
	}
	j = l1
	i = da
	k = 299
	goto b
cN:
	fD = m.Env.PyErr_Occurred(m)
	a = m.M
	if fD == 0 {
		goto cZ
	}
	nd = m.G11
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	nf = m.Env.PyErr_GivenExceptionMatches(m, fD, ne)
	a = m.M
	if nf == 0 {
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cZ:
	fE = Fn12705(m, c3)
	a = m.M
	if fE == 0 {
		goto W
	}
	A = fE
	goto aJ
cO:
	nj = m.Env.PyObject_GetAttr(m, A, fF)
	a = m.M
	r = nj
	goto cP
cQ:
	fL = m.Env.PyErr_Occurred(m)
	a = m.M
	if fL == 0 {
		goto c0
	}
	nm = m.G11
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	no = m.Env.PyErr_GivenExceptionMatches(m, fL, nn)
	a = m.M
	if no == 0 {
		bH = L
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c0:
	fM = Fn12705(m, c4)
	a = m.M
	if fM == 0 {
		bH = L
		goto h
	}
	B = fM
	goto aL
cR:
	ns = m.Env.PyObject_GetAttr(m, B, fN)
	a = m.M
	aj = ns
	goto cS
cT:
	fT = m.Env.PyErr_Occurred(m)
	a = m.M
	if fT == 0 {
		goto c1
	}
	nv = m.G11
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	nx = m.Env.PyErr_GivenExceptionMatches(m, fT, nw)
	a = m.M
	if nx == 0 {
		bH = L
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c1:
	fU = Fn12705(m, c5)
	a = m.M
	if fU == 0 {
		bH = L
		goto h
	}
	C = fU
	goto aN
cU:
	nB = m.Env.PyObject_GetAttr(m, C, fV)
	a = m.M
	aI = nB
	goto cV
cW:
	bW = *(*int32)(unsafe.Add(a, uint32(r)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	fZ = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < fZ {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = fZ + 1
c2:
	f0 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < f0 {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = f0 + 1
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bW
	f1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < f1 {
		goto aT
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = f2
	if f2 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aT:
	ba = bW
	aJ = c6
	f3 = b
	f4 = 3
	goto cX
cY:
	nF = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[203])))
	if g == gg {
		goto aU
	}
	gh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	nG = m.G36
	if gh != nG {
		goto c4
	}
	nH = *(*int32)(unsafe.Add(a, uint32(g)+8))
	db = (nH ^ -1) & 1
aV:
	if db == 0 {
		goto aU
	}
	nK = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[204])))
	if g != gk {
		goto c5
	}
	bX = 0
E:
	gt = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gt {
		goto aW
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gu
	if gu != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aW:
	gv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gv
	if bX == gv {
		goto F
	}
	gw = 4
	df = b + gw
	nY = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	dg = nY
c6:
	ak = *(*int32)(unsafe.Add(a, uint32(dg)))
	if ak == 0 {
		goto c7
	}
	nZ = m.G5
	if ak != nZ {
		goto c8
	}
c7:
	gx = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	if gx != 0 {
		dg = gx
		goto c6
	}
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dh
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dh
	gA = dh
c9:
	gB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gB
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gA
	gC = m.G1
	n1 = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[194])))
	dj = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[205])))
	n2 = *(*int32)(unsafe.Add(a, uint32(dj)+12))
	bd = m.Env.X_PyDict_GetItem_KnownHash(m, n1, dj, n2)
	a = m.M
	if bd == gB {
		goto da
	}
	gD = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gD {
		D = bd
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = gD + 1
	D = bd
aX:
	n6 = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[206])))
	n7 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	gH = *(*int32)(unsafe.Add(a, uint32(n7)+72))
	if gH == 0 {
		goto db
	}
	n8 = m.T0[gH].(func(*base.Module, int32, int32) int32)(m, D, gG)
	a = m.M
	dk = n8
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dk
	if dk == 0 {
		b6 = D
		goto aY
	}
	gI = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gI {
		goto aZ
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gJ
	if gJ != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aZ:
	gK = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[194])))
	dl = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[195])))
	ob = *(*int32)(unsafe.Add(a, uint32(dl)+12))
	be = m.Env.X_PyDict_GetItem_KnownHash(m, oa, dl, ob)
	a = m.M
	if be == 0 {
		goto dd
	}
	gL = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gL {
		E = be
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = gL + 1
	E = be
a0:
	of = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[205])))
	og = *(*int32)(unsafe.Add(a, uint32(E)+4))
	gP = *(*int32)(unsafe.Add(a, uint32(og)+72))
	if gP == 0 {
		goto de
	}
	oh = m.T0[gP].(func(*base.Module, int32, int32) int32)(m, E, gO)
	a = m.M
	F = oh
df:
	bY = 301
	if F == 0 {
		n = E
		o = bY
		goto c
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gQ {
		goto a1
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gR
	if gR != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
a1:
	oj = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ok = m.G43
	if oj == ok {
		goto dg
	}
	al = F
	N = 0
	bZ = df
	b0 = -2147483647
G:
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	ol = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ol
	gW = 0
	O = Fn12691(m, al, bZ, b0, gW)
	a = m.M
	if N == gW {
		goto H
	}
	gX = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gX {
		goto H
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gY
	if gY != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
H:
	gZ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gZ {
		goto a2
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = g0
	if g0 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
a2:
	if O == 0 {
		hG = bY
		goto a3
	}
	om = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[207])))
	on = *(*int32)(unsafe.Add(a, uint32(O)+4))
	g2 = *(*int32)(unsafe.Add(a, uint32(on)+72))
	if g2 == 0 {
		goto dh
	}
	oo = m.T0[g2].(func(*base.Module, int32, int32) int32)(m, O, g1)
	a = m.M
	aK = oo
di:
	if aK == 0 {
		b6 = O
		goto aY
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < g3 {
		goto a4
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = g4
	if g4 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
a4:
	am = *(*int32)(unsafe.Add(a, uint32(b)+80))
	oq = *(*int32)(unsafe.Add(a, uint32(am)+4))
	or = m.G43
	if oq == or {
		goto dj
	}
	os = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bh = am
	g9 = -2147483647
	dn = os
	ha = df
dk:
	*(*int32)(unsafe.Add(a, uint32(b))) = dn
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aK
	hb = 0
	s = Fn12691(m, bh, ha, g9, hb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	Fn12674(m, dn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hb
	hc = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < hc {
		goto a5
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = hd
	if hd != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
a5:
	he = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < he {
		goto a6
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = hf
	if hf != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
a6:
	do = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = do
	if s == do {
		n = do
		o = bY
		goto c
	}
	ot = m.G31
	if s == ot {
		goto a7
	}
	ou = m.G30
	if s == ou {
		goto a7
	}
	ov = m.G5
	if s != ov {
		goto dl
	}
a7:
	ow = m.G31
	hi = base.B2i32(s == ow)
dm:
	hj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hj {
		goto a8
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hk
	if hk != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
a8:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bi
	if hi == bi {
		goto dn
	}
	hl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hl
	dp = 302
	ox = m.G1
	oy = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[195])))
	G = Fn12689(m, oy)
	a = m.M
	if G == hl {
		n = bi
		o = dp
		goto c
	}
	oz = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[208])))
	oA = *(*int32)(unsafe.Add(a, uint32(G)+4))
	hn = *(*int32)(unsafe.Add(a, uint32(oA)+72))
	if hn == 0 {
		goto do
	}
	oB = m.T0[hn].(func(*base.Module, int32, int32) int32)(m, G, hm)
	a = m.M
	t = oB
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	b3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if t == 0 {
		goto dq
	}
	if 1073741823 < b3 {
		goto a9
	}
	ho = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ho
	if ho != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
a9:
	oD = *(*int32)(unsafe.Add(a, uint32(t)+4))
	oE = m.G43
	if oD == oE {
		goto dr
	}
	an = t
	bj = 0
	b4 = -2147483647
	b5 = df
I:
	*(*int32)(unsafe.Add(a, uint32(b))) = bj
	oF = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = oF
	ht = 0
	bk = Fn12691(m, an, b5, b4, ht)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bk
	Fn12674(m, bj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ht
	hu = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hu {
		goto ba
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = hv
	if hv != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ba:
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dr
	if bk == dr {
		n = dr
		o = dp
		goto c
	}
	hw = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < hw {
		goto bb
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = hx
	if hx != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
dn:
	oG = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn12674(m, oG)
	a = m.M
	oH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn12674(m, oH)
	a = m.M
	oI = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn12674(m, oI)
	a = m.M
F:
	pm = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	dF = pm
ds:
	R = *(*int32)(unsafe.Add(a, uint32(dF)))
	if R == 0 {
		goto dt
	}
	pn = m.G5
	if R != pn {
		goto du
	}
dt:
	iq = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	if iq != 0 {
		dF = iq
		goto ds
	}
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bq
	S = bq
	aq = bq
	ar = bq
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S
	as = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = as
	it = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < it {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = it + 1
dw:
	pp = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = pp
	pq = m.G1
	pr = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b))) = as
	cg = m.Env.PyObject_VectorcallMethod(m, pr, b, int32(-2147483646), int32(0))
	a = m.M
	iu = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < iu {
		goto bc
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = iv
	if iv != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bc:
	iw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iw
	if cg == iw {
		goto ca
	}
	ix = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < ix {
		goto bd
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = iy
	if iy != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
bd:
	iz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = iz
	if ar == iz {
		goto J
	}
	iA = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < iA {
		goto J
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = iB
	if iB != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
J:
	iC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iC
	if aq == iC {
		goto K
	}
	iD = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < iD {
		goto K
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = iE
	if iE != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
K:
	iF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = iF
	if S == iF {
		goto L
	}
	iG = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < iG {
		goto L
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = iH
	if iH != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	goto an
c:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if b7 == 0 {
		goto M
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < hJ {
		goto M
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = hK
	if hK != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
M:
	hL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hL
	if n == hL {
		goto N
	}
	hM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hM {
		goto N
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = hN
	if hN != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
N:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if b8 == 0 {
		goto O
	}
	hO = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < hO {
		goto O
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = hP
	if hP != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
O:
	hQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hQ
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if b9 == hQ {
		goto P
	}
	hR = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < hR {
		goto P
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = hS
	if hS != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
P:
	hT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hT
	ds = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	oJ = m.G68
	if ds == hT {
		goto be
	}
	P = *(*int32)(unsafe.Add(a, uint32(ds)+4))
	u = *(*int32)(unsafe.Add(a, uint32(oJ)))
	if P != u {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = 0
	ca = ds
dy:
	h3 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < h3 {
		goto m
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = h4
	if h4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
m:
	pj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	pk = *(*int32)(unsafe.Add(a, uint32(b)+72))
	pl = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn12832(m, l1, pj, pk, pl)
	a = m.M
	goto F
n:
	n = 0
	o = 301
	goto c
aU:
	hH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hH {
		goto bf
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = hI
	if hI != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	goto F
c4:
	nI = m.G35
	if gh == nI {
		rZ = *(*float64)(unsafe.Add(a, uint32(g)+8))
		db = base.F64_ne(rZ, float64(0))
		goto aV
	}
	gi = 0
	nJ = m.Env.PyObject_RichCompare(m, g, gg, int32(3))
	a = m.M
	gj = Fn12820(m, nJ)
	a = m.M
	if gj < gi {
		lr = gi
		goto X
	}
	db = gj
	goto aV
c5:
	nL = m.G5
	if g == nL {
		bX = 1
		goto E
	}
	nM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	nN = m.G17
	if nM != nN {
		goto dz
	}
	dc = 1
	nO = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if nO != dc {
		de = dc
		goto bg
	}
	bb = *(*int32)(unsafe.Add(a, uint32(g)+16))
	dd = bb & 32
	gl = int32(uint32(bb)>>2) & 7
	if gl == 1 {
		goto dA
	}
	if gl != 2 {
		goto dB
	}
	if dd == 0 {
		goto dC
	}
	if bb&64 != 0 {
		goto dD
	}
	gm = 28
dE:
	nP = int32(*(*uint16)(unsafe.Add(a, uint32(g+gm))))
	bc = nP
o:
	if bc != 0 {
		de = dc
		goto bg
	}
	de = 0
bg:
	bX = de
	goto E
dz:
	gr = 0
	nX = m.Env.PyObject_RichCompare(m, g, gk, int32(3))
	a = m.M
	gs = Fn12820(m, nX)
	a = m.M
	if gs < gr {
		lr = gr
		goto X
	}
	bX = gs
	goto E
dB:
	if dd == 0 {
		goto dF
	}
	if bb&64 != 0 {
		goto dG
	}
	gp = 28
dH:
	gq = g + gp
dI:
	nW = *(*int32)(unsafe.Add(a, uint32(gq)))
	bc = nW
	goto o
dC:
	nT = *(*int32)(unsafe.Add(a, uint32(g)+28))
	nU = int32(*(*uint16)(unsafe.Add(a, uint32(nT))))
	bc = nU
	goto o
dA:
	if dd == 0 {
		goto dJ
	}
	if bb&64 != 0 {
		goto dK
	}
	gn = 28
dL:
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(g+gn))))
	bc = nQ
	goto o
dD:
	gm = 20
	goto dE
dJ:
	nR = *(*int32)(unsafe.Add(a, uint32(g)+28))
	nS = int32(*(*uint8)(unsafe.Add(a, uint32(nR))))
	bc = nS
	goto o
dK:
	gn = 20
	goto dL
dF:
	nV = *(*int32)(unsafe.Add(a, uint32(g)+28))
	gq = nV
	goto dI
dG:
	gp = 20
	goto dH
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	gy = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gy {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = gy + 1
dM:
	di = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = di
	gz = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < gz {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(di))) = gz + 1
dN:
	n0 = m.Env.PyException_GetTraceback(m, ak)
	a = m.M
	gA = n0
	goto c9
da:
	gE = m.Env.PyErr_Occurred(m)
	a = m.M
	if gE == 0 {
		goto dO
	}
	n3 = m.G11
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	n5 = m.Env.PyErr_GivenExceptionMatches(m, gE, n4)
	a = m.M
	if n5 == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dO:
	gF = Fn12705(m, dj)
	a = m.M
	if gF == 0 {
		goto n
	}
	D = gF
	goto aX
db:
	n9 = m.Env.PyObject_GetAttr(m, D, gG)
	a = m.M
	dk = n9
	goto dc
a3:
	n = 0
	o = hG
	goto c
bh:
	m.Env.X_Py_Dealloc(m, hE)
	a = m.M
	hG = hF
	goto a3
dq:
	if 1073741823 < b3 {
		n = bi
		o = dp
		goto c
	}
	hC = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = hC
	hD = 302
	if hC != 0 {
		n = bi
		o = hD
		goto c
	}
	hE = G
	hF = hD
	goto bh
aY:
	hy = 0
	hz = *(*int32)(unsafe.Add(a, uint32(b6)))
	if hz <= 1073741823 {
		goto dP
	}
	n = hy
	o = 301
	goto c
dd:
	gM = m.Env.PyErr_Occurred(m)
	a = m.M
	if gM == 0 {
		goto dQ
	}
	oc = m.G11
	od = *(*int32)(unsafe.Add(a, uint32(oc)))
	oe = m.Env.PyErr_GivenExceptionMatches(m, gM, od)
	a = m.M
	if oe == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dQ:
	gN = Fn12705(m, dl)
	a = m.M
	if gN == 0 {
		goto n
	}
	E = gN
	goto a0
de:
	oi = m.Env.PyObject_GetAttr(m, E, gO)
	a = m.M
	F = oi
	goto df
dg:
	bf = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(F)+12))
	gS = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gS {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = gS + 1
dR:
	gT = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < gT {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = gT + 1
dS:
	dm = 2
	gU = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gU {
		al = bf
		N = bg
		bZ = b
		b0 = dm
		goto G
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gV
	if gV != 0 {
		al = bf
		N = bg
		bZ = b
		b0 = dm
		goto G
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	al = bf
	N = bg
	bZ = b
	b0 = dm
	goto G
dh:
	op = m.Env.PyObject_GetAttr(m, O, g1)
	a = m.M
	aK = op
	goto di
dj:
	b1 = *(*int32)(unsafe.Add(a, uint32(am)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(am)+8))
	g5 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < g5 {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = g5 + 1
dT:
	g6 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < g6 {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = g6 + 1
dU:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b2
	g7 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < g7 {
		goto bi
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = g8
	if g8 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bi:
	bh = b2
	g9 = 2
	dn = b1
	ha = b
	goto dk
dl:
	hg = 0
	hh = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if hh < hg {
		n = hg
		o = bY
		goto c
	}
	hi = hh
	goto dm
do:
	oC = m.Env.PyObject_GetAttr(m, G, hm)
	a = m.M
	t = oC
	goto dp
dr:
	aL = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(t)+8))
	hp = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < hp {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = hp + 1
dV:
	hq = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < hq {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = hq + 1
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aM
	dq = 2
	hr = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hr {
		an = aM
		bj = aL
		b4 = dq
		b5 = b
		goto I
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hs
	if hs != 0 {
		an = aM
		bj = aL
		b4 = dq
		b5 = b
		goto I
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	an = aM
	bj = aL
	b4 = dq
	b5 = b
	goto I
dP:
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = hA
	hB = 301
	if hA == 0 {
		hE = b6
		hF = hB
		goto bh
	}
	n = hy
	o = hB
	goto c
be:
	oS = m.G67
	oT = *(*int32)(unsafe.Add(a, uint32(oS)))
	oU = Fn12831(m, l1, oT)
	a = m.M
	if oU == 0 {
		dD = l1
		il = o
		goto dX
	}
	h5 = m.G1
	Fn12702(m, h5+36278, o, h5+903)
	a = m.M
	Fn12840(m, l1, b+88, b+84, b+80)
	a = m.M
	dy = *(*int32)(unsafe.Add(a, uint32(b)+84))
	h6 = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < h6 {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = h6 + 1
dY:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dy
	h7 = 0
	oV = m.G1
	oW = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[210])))
	Q = Fn12689(m, oW)
	a = m.M
	if Q == h7 {
		dA = h7
		goto bj
	}
	oX = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[211])))
	oY = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	h9 = *(*int32)(unsafe.Add(a, uint32(oY)+72))
	if h9 == 0 {
		goto dZ
	}
	oZ = m.T0[h9].(func(*base.Module, int32, int32) int32)(m, Q, h8)
	a = m.M
	H = oZ
d0:
	if H != 0 {
		goto d1
	}
	dA = Q
bj:
	bp = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dB
	Fn12674(m, dB)
	a = m.M
	Fn12674(m, dB)
	a = m.M
	Fn12674(m, dA)
	a = m.M
	Fn12841(m, bp, b+52, b+48, b+44)
	a = m.M
	Fn12840(m, bp, b+64, b+60, b+56)
	a = m.M
	dC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ij = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < ij {
		goto bk
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = ik
	if ik != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
bk:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ap
	o7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	o8 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	o9 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn12832(m, bp, o7, o8, o9)
	a = m.M
	pa = *(*int32)(unsafe.Add(a, uint32(b)+64))
	pb = *(*int32)(unsafe.Add(a, uint32(b)+60))
	pc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn12730(m, bp, pa, pb, pc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ap
	dD = bp
	il = 307
dX:
	pd = *(*int32)(unsafe.Add(a, uint32(b)+76))
	pe = *(*int32)(unsafe.Add(a, uint32(b)+72))
	pf = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn12832(m, dD, pd, pe, pf)
	a = m.M
	d = dD
	e = 0
	f = il
	goto a
dx:
	oK = *(*int32)(unsafe.Add(a, uint32(u)+4))
	hU = *(*int32)(unsafe.Add(a, uint32(oK)+84))
	if hU&67108864 == 0 {
		goto d2
	}
	oL = Fn12829(m, P, u)
	a = m.M
	dx = oL
bl:
	if dx == 0 {
		goto be
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	h2 = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = h2
	if h1 == h2 {
		goto m
	}
	ca = h1
	goto dy
d2:
	oM = *(*int32)(unsafe.Add(a, uint32(P)+4))
	oN = *(*int32)(unsafe.Add(a, uint32(oM)+84))
	if -1 < oN {
		goto p
	}
	if -1 < hU {
		goto p
	}
	oO = *(*int32)(unsafe.Add(a, uint32(P)+84))
	if oO&1073741824 == 0 {
		goto p
	}
	oP = int32(*(*uint8)(unsafe.Add(a, uint32(u)+87)))
	if oP&64 == 0 {
		goto p
	}
	hV = 1
	if P == u {
		bl = hV
		goto j
	}
	dt = *(*int32)(unsafe.Add(a, uint32(P)+172))
	if dt == 0 {
		goto d3
	}
	hW = *(*int32)(unsafe.Add(a, uint32(dt)+8))
	if 1 <= hW {
		goto d4
	}
	h0 = 0
d5:
	dx = h0
	goto bl
p:
	oR = m.Env.PyErr_GivenExceptionMatches(m, P, u)
	a = m.M
	dx = oR
	goto bl
j:
	h0 = bl
	goto d5
d3:
	dw = P
d6:
	if dw == 0 {
		goto d7
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(dw)+128))
	if hZ != u {
		dw = hZ
		goto d6
	}
	bl = hV
	goto j
d4:
	du = dt + 16
	dv = hW + -1
d8:
	hX = *(*int32)(unsafe.Add(a, uint32(du)))
	hY = base.B2i32(hX == u)
	if hX == u {
		bl = hY
		goto j
	}
	if dv != 0 {
		du = du + 4
		dv = dv + -1
		goto d8
	}
	bl = hY
	goto j
d7:
	oQ = m.G14
	bl = base.B2i32(u == oQ)
	goto j
d9:
	im = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < im {
		goto bm
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = in
	if in != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
bm:
	dE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	io = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < io {
		goto bn
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = ip
	if ip != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
bn:
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ce
	pg = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn12674(m, pg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ce
	ph = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn12674(m, ph)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ce
	pi = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn12674(m, pi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ce
	goto m
dZ:
	o0 = m.Env.PyObject_GetAttr(m, Q, h8)
	a = m.M
	H = o0
	goto d0
d1:
	ia = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ia {
		goto bo
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ib
	if ib != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bo:
	o1 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	o2 = m.G43
	if o1 == o2 {
		goto ea
	}
	bo = 0
	ao = H
	cb = -2147483645
	cc = b | gw
Q:
	*(*int32)(unsafe.Add(a, uint32(b))) = bo
	o3 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o3
	o4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o4
	o5 = m.G1
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o6
	cd = Fn12691(m, ao, cc, cb, 0)
	a = m.M
	Fn12674(m, bo)
	a = m.M
	ih = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ih {
		goto bp
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ii
	if ii != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bp:
	if cd != 0 {
		goto d9
	}
	dA = 0
	goto bj
ea:
	bm = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(H)+12))
	ic = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ic {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = ic + 1
eb:
	id = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < id {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = id + 1
ec:
	dz = 4
	ie = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ie {
		bo = bn
		ao = bm
		cb = dz
		cc = b
		goto Q
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ig
	if ig != 0 {
		bo = bn
		ao = bm
		cb = dz
		cc = b
		goto Q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	bo = bn
	ao = bm
	cb = dz
	cc = b
	goto Q
du:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	ir = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ir {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ir + 1
ed:
	cf = *(*int32)(unsafe.Add(a, uint32(R)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cf
	is = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < is {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = is + 1
ee:
	po = m.Env.PyException_GetTraceback(m, R)
	a = m.M
	S = po
	aq = R
	ar = cf
	goto dv
aj:
	jt = m.G1
	Fn12702(m, jt+36278, 311, jt+903)
	a = m.M
	Fn12840(m, l1, b+88, b+84, b+80)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ju = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < ju {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = ju + 1
ef:
	jv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jv
	*(*int32)(unsafe.Add(a, uint32(b))) = ct
	ql = m.G1
	qm = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[191])))
	cu = m.Env.PyObject_VectorcallMethod(m, qm, b, int32(-2147483647), jv)
	a = m.M
	Fn12674(m, ct)
	a = m.M
	if cu != 0 {
		goto eg
	}
	aw = l1
	aQ = S
	dQ = aq
	aR = 322
	aS = ar
	goto am
cc:
	pz = *(*int32)(unsafe.Add(a, uint32(T)+4))
	pA = *(*int32)(unsafe.Add(a, uint32(pz)+84))
	if -1 < pA {
		goto q
	}
	if -1 < iL {
		goto q
	}
	pB = *(*int32)(unsafe.Add(a, uint32(T)+84))
	if pB&1073741824 == 0 {
		goto q
	}
	pC = int32(*(*uint8)(unsafe.Add(a, uint32(v)+87)))
	if pC&64 == 0 {
		goto q
	}
	iM = 1
	if T == v {
		bs = iM
		goto k
	}
	dG = *(*int32)(unsafe.Add(a, uint32(T)+172))
	if dG == 0 {
		goto eh
	}
	iN = *(*int32)(unsafe.Add(a, uint32(dG)+8))
	if 1 <= iN {
		goto ei
	}
	iR = 0
ej:
	dK = iR
	goto ak
q:
	pE = m.Env.PyErr_GivenExceptionMatches(m, T, v)
	a = m.M
	dK = pE
	goto ak
k:
	iR = bs
	goto ej
eh:
	dJ = T
ek:
	if dJ == 0 {
		goto el
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(dJ)+128))
	if iQ != v {
		dJ = iQ
		goto ek
	}
	bs = iM
	goto k
ei:
	dH = dG + 16
	dI = iN + -1
em:
	iO = *(*int32)(unsafe.Add(a, uint32(dH)))
	iP = base.B2i32(iO == v)
	if iO == v {
		bs = iP
		goto k
	}
	if dI != 0 {
		dH = dH + 4
		dI = dI + -1
		goto em
	}
	bs = iP
	goto k
el:
	pD = m.G14
	bs = base.B2i32(v == pD)
	goto k
cf:
	iW = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < iW {
		goto bq
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = iX
	if iX != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
bq:
	pH = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[213])))
	dL = *(*int32)(unsafe.Add(a, uint32(c)+20))
	pI = *(*int32)(unsafe.Add(a, uint32(dL)+4))
	iZ = *(*int32)(unsafe.Add(a, uint32(pI)+72))
	if iZ == 0 {
		goto en
	}
	pJ = m.T0[iZ].(func(*base.Module, int32, int32) int32)(m, dL, iY)
	a = m.M
	I = pJ
eo:
	cm = 314
	if I != 0 {
		goto ep
	}
	p = 0
	q = cm
	goto d
en:
	pK = m.Env.PyObject_GetAttr(m, dL, iY)
	a = m.M
	I = pK
	goto eo
ep:
	pL = m.G1
	pM = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[213])))
	U = Fn12689(m, pM)
	a = m.M
	if U == 0 {
		p = I
		q = cm
		goto d
	}
	pN = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[214])))
	pO = *(*int32)(unsafe.Add(a, uint32(U)+4))
	i1 = *(*int32)(unsafe.Add(a, uint32(pO)+72))
	if i1 == 0 {
		goto eq
	}
	pP = m.T0[i1].(func(*base.Module, int32, int32) int32)(m, U, i0)
	a = m.M
	at = pP
er:
	if at != 0 {
		goto es
	}
	cp = I
	cq = U
	cr = 0
	cs = cm
	goto z
eq:
	pQ = m.Env.PyObject_GetAttr(m, U, i0)
	a = m.M
	at = pQ
	goto er
es:
	i2 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < i2 {
		goto br
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = i3
	if i3 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
br:
	i4 = 0
	i5 = Fn12842(m, I, at)
	a = m.M
	if i5 < i4 {
		cp = I
		cq = i4
		cr = at
		cs = cm
		goto z
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < i6 {
		goto bs
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = i7
	if i7 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bs:
	i8 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < i8 {
		goto bt
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = i9
	if i9 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bt:
	if i5 == 0 {
		goto et
	}
	pR = m.G1
	aN = 0
	dM = 317
	pS = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cn = m.Env.PyObject_Repr(m, pS)
	a = m.M
	if cn == aN {
		p = aN
		q = dM
		goto d
	}
	pT = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[201])))
	pU = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	pV = m.G17
	if pU == pV {
		V = cn
		goto eu
	}
	ja = Fn12835(m, cn, pT)
	a = m.M
	if ja == 0 {
		p = aN
		q = dM
		goto d
	}
	V = ja
eu:
	jb = m.G1
	pW = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b))) = pW
	pX = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = pX
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	pY = *(*int32)(unsafe.Add(a, uint32(V)+8))
	jc = *(*int32)(unsafe.Add(a, uint32(V)+16))
	jd = Fn12836(m, b, pY+26, jc<<25>>31+int32(uint32(jc)>>2)&7)
	a = m.M
	if jd == 0 {
		jo = aN
		jp = V
		jq = dM
		goto cg
	}
	je = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < je {
		goto bu
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = jf
	if jf != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bu:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = jd
	aO = 318
	pZ = m.G1
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[213])))
	W = Fn12689(m, p0)
	a = m.M
	if W == 0 {
		p = aN
		q = aO
		goto d
	}
	p1 = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[214])))
	p2 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	jh = *(*int32)(unsafe.Add(a, uint32(p2)+72))
	if jh == 0 {
		goto ev
	}
	p3 = m.T0[jh].(func(*base.Module, int32, int32) int32)(m, W, jg)
	a = m.M
	aP = p3
ew:
	if aP != 0 {
		goto ex
	}
	cp = aN
	cq = W
	cr = 0
	cs = aO
	goto z
et:
	p9 = m.Env.PyThreadState_Get(m)
	a = m.M
	qa = *(*int32)(unsafe.Add(a, uint32(b)+80))
	qb = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn12730(m, p9, qa, cj, qb)
	a = m.M
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = co
	p = co
	q = 320
	goto d
ev:
	p4 = m.Env.PyObject_GetAttr(m, W, jg)
	a = m.M
	aP = p4
	goto ew
ex:
	ji = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ji {
		goto bv
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = jj
	if jj != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bv:
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dN
	p5 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aP
	p6 = m.G67
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)))
	bt = Fn12691(m, p7, b+36, -2147483646, dN)
	a = m.M
	jk = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < jk {
		goto bw
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = jl
	if jl != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bw:
	if bt == 0 {
		p = dN
		q = aO
		goto d
	}
	bu = 0
	p8 = m.G5
	Fn12692(m, bt, bu, bu, p8)
	a = m.M
	jm = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < jm {
		p = bu
		q = aO
		goto d
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = jn
	if jn != 0 {
		p = bu
		q = aO
		goto d
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	p = bu
	q = aO
	goto d
eg:
	jw = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < jw {
		goto bx
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = jx
	if jx != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
bx:
	qn = m.Env.PyThreadState_Get(m)
	a = m.M
	qo = *(*int32)(unsafe.Add(a, uint32(b)+88))
	qp = *(*int32)(unsafe.Add(a, uint32(b)+84))
	qq = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn12730(m, qn, qo, qp, qq)
	a = m.M
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dP
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dP
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dP
	aw = l1
	aQ = S
	dQ = aq
	aR = 323
	aS = ar
	goto am
e:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ay
	kt = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < kt {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = kt + 1
ey:
	rl = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = rl
	rm = m.G1
	rn = *(*int32)(unsafe.Add(a, uint32(rm)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ay
	ku = 0
	bB = m.Env.PyObject_VectorcallMethod(m, rn, b, int32(-2147483646), ku)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bB
	kv = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < kv {
		goto by
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = kw
	if kw != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
by:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	if bB != 0 {
		goto ez
	}
	d = l1
	e = ku
	f = 343
	goto a
b8:
	dT = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = dS
	jL = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < jL {
		goto bz
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = jM
	if jM != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
bz:
	cw = 0
	qt = *(*int32)(unsafe.Add(a, uint32(c)+28))
	h = Fn12875(m, qt, cw, cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	dU = 337
	if h == cw {
		d = l1
		e = cw
		f = dU
		goto a
	}
	qu = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[203])))
	if h == jN {
		goto bA
	}
	jO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	qv = m.G36
	if jO != qv {
		goto eA
	}
	qw = *(*int32)(unsafe.Add(a, uint32(h)+8))
	dV = (qw ^ -1) & 1
bB:
	if dV == 0 {
		goto bA
	}
	qz = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[204])))
	if h != jR {
		goto eB
	}
	cx = 0
R:
	j1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < j1 {
		goto bC
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = j2
	if j2 != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bC:
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cy
	if cx == cy {
		goto e
	}
	Fn12830(m, l1, b+76, b+72, b+68)
	a = m.M
	qN = m.G1
	qO = *(*int32)(unsafe.Add(a, uint32(qN)+uint32(_consts[195])))
	X = Fn12689(m, qO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	if X == 0 {
		aU = cy
		goto l
	}
	qP = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[205])))
	qQ = *(*int32)(unsafe.Add(a, uint32(X)+4))
	j4 = *(*int32)(unsafe.Add(a, uint32(qQ)+72))
	if j4 == 0 {
		goto eC
	}
	qR = m.T0[j4].(func(*base.Module, int32, int32) int32)(m, X, j3)
	a = m.M
	w = qR
eD:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	if w == 0 {
		aU = cy
		goto l
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < j5 {
		goto bD
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = j6
	if j6 != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	qT = *(*int32)(unsafe.Add(a, uint32(w)+4))
	qU = m.G43
	if qT == qU {
		goto eE
	}
	d0 = 0
	bz = w
	kb = b + 4
	kc = -2147483647
eF:
	*(*int32)(unsafe.Add(a, uint32(b))) = d0
	qV = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = qV
	kd = Fn12691(m, bz, kb, kc, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = kd
	Fn12674(m, d0)
	a = m.M
	ke = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < ke {
		J = kd
		goto eG
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = kf
	if kf != 0 {
		goto eH
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
eH:
	qW = *(*int32)(unsafe.Add(a, uint32(b)+84))
	J = qW
eG:
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cA
	if J == cA {
		aU = cA
		goto l
	}
	qX = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[218])))
	qY = *(*int32)(unsafe.Add(a, uint32(J)+4))
	kh = *(*int32)(unsafe.Add(a, uint32(qY)+72))
	if kh == 0 {
		goto eI
	}
	qZ = m.T0[kh].(func(*base.Module, int32, int32) int32)(m, J, kg)
	a = m.M
	ax = qZ
eJ:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ax
	if ax != 0 {
		goto eK
	}
	aU = J
l:
	ra = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn12674(m, ra)
	a = m.M
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bA
	Fn12674(m, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bA
	rb = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn12674(m, rb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bA
	rc = m.G68
	rd = *(*int32)(unsafe.Add(a, uint32(rc)))
	re = Fn12831(m, l1, rd)
	a = m.M
	if re == bA {
		goto eL
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	kq = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = kq
	if cC == kq {
		goto S
	}
	kr = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < kr {
		goto S
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = ks
	if ks != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
S:
	rf = *(*int32)(unsafe.Add(a, uint32(b)+76))
	rg = *(*int32)(unsafe.Add(a, uint32(b)+72))
	rh = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn12832(m, l1, rf, rg, rh)
	a = m.M
	goto e
bA:
	jZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < jZ {
		goto e
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = j0
	if j0 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto e
eA:
	qx = m.G35
	if jO == qx {
		r0 = *(*float64)(unsafe.Add(a, uint32(h)+8))
		dV = base.F64_ne(r0, float64(0))
		goto bB
	}
	jP = 0
	qy = m.Env.PyObject_RichCompare(m, h, jN, int32(3))
	a = m.M
	jQ = Fn12820(m, qy)
	a = m.M
	if jQ < jP {
		d = l1
		e = jP
		f = dU
		goto a
	}
	dV = jQ
	goto bB
eB:
	qA = m.G5
	if h == qA {
		cx = 1
		goto R
	}
	qB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	qC = m.G17
	if qB != qC {
		goto eM
	}
	dW = 1
	qD = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if qD != dW {
		dY = dW
		goto bE
	}
	bx = *(*int32)(unsafe.Add(a, uint32(h)+16))
	dX = bx & 32
	jS = int32(uint32(bx)>>2) & 7
	if jS == 1 {
		goto eN
	}
	if jS != 2 {
		goto eO
	}
	if dX == 0 {
		goto eP
	}
	if bx&64 != 0 {
		goto eQ
	}
	jT = 28
eR:
	qE = int32(*(*uint16)(unsafe.Add(a, uint32(h+jT))))
	by = qE
r:
	if by != 0 {
		dY = dW
		goto bE
	}
	dY = 0
bE:
	cx = dY
	goto R
eM:
	jX = 0
	qM = m.Env.PyObject_RichCompare(m, h, jR, int32(3))
	a = m.M
	jY = Fn12820(m, qM)
	a = m.M
	if jX <= jY {
		cx = jY
		goto R
	}
	d = l1
	e = jX
	f = dU
	goto a
eO:
	if dX == 0 {
		goto eS
	}
	if bx&64 != 0 {
		goto eT
	}
	jV = 28
eU:
	jW = h + jV
eV:
	qL = *(*int32)(unsafe.Add(a, uint32(jW)))
	by = qL
	goto r
eP:
	qI = *(*int32)(unsafe.Add(a, uint32(h)+28))
	qJ = int32(*(*uint16)(unsafe.Add(a, uint32(qI))))
	by = qJ
	goto r
eN:
	if dX == 0 {
		goto eW
	}
	if bx&64 != 0 {
		goto eX
	}
	jU = 28
eY:
	qF = int32(*(*uint8)(unsafe.Add(a, uint32(h+jU))))
	by = qF
	goto r
eQ:
	jT = 20
	goto eR
eW:
	qG = *(*int32)(unsafe.Add(a, uint32(h)+28))
	qH = int32(*(*uint8)(unsafe.Add(a, uint32(qG))))
	by = qH
	goto r
eX:
	jU = 20
	goto eY
eS:
	qK = *(*int32)(unsafe.Add(a, uint32(h)+28))
	jW = qK
	goto eV
eT:
	jV = 20
	goto eU
eC:
	qS = m.Env.PyObject_GetAttr(m, X, j3)
	a = m.M
	w = qS
	goto eD
eE:
	cz = *(*int32)(unsafe.Add(a, uint32(w)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(w)+12))
	j7 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < j7 {
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(dZ))) = j7 + 1
eZ:
	j8 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < j8 {
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = j8 + 1
e0:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cz
	j9 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < j9 {
		goto bF
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ka
	if ka != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bF:
	d0 = dZ
	bz = cz
	kb = b
	kc = 2
	goto eF
eI:
	q0 = m.Env.PyObject_GetAttr(m, J, kg)
	a = m.M
	ax = q0
	goto eJ
eK:
	ki = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ki {
		goto bG
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = kj
	if kj != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bG:
	q1 = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[219])))
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	q2 = *(*int32)(unsafe.Add(a, uint32(d1)+4))
	kl = *(*int32)(unsafe.Add(a, uint32(q2)+72))
	if kl == 0 {
		goto e1
	}
	q3 = m.T0[kl].(func(*base.Module, int32, int32) int32)(m, d1, kk)
	a = m.M
	Y = q3
e2:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Y
	if Y == 0 {
		aU = cA
		goto l
	}
	q5 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	q6 = m.Env.PyObject_SetItem(m, Y, q5, ax)
	a = m.M
	if 0 <= q6 {
		goto e3
	}
	aU = Y
	goto l
e1:
	q4 = m.Env.PyObject_GetAttr(m, d1, kk)
	a = m.M
	Y = q4
	goto e2
e3:
	km = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < km {
		goto bH
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = kn
	if kn != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	ko = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ko {
		goto bI
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = kp
	if kp != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bI:
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cB
	q7 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn12674(m, q7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cB
	q8 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn12674(m, q8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cB
	q9 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn12674(m, q9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cB
	goto e
eL:
	ri = *(*int32)(unsafe.Add(a, uint32(b)+76))
	rj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	rk = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn12832(m, l1, ri, rj, rk)
	a = m.M
	d = l1
	e = bA
	f = 339
	goto a
ez:
	kx = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < kx {
		goto bJ
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = ky
	if ky != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
bJ:
	d2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d2
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d2
	kz = m.G1
	ro = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[194])))
	d3 = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[220])))
	rp = *(*int32)(unsafe.Add(a, uint32(d3)+12))
	bC = m.Env.X_PyDict_GetItem_KnownHash(m, ro, d3, rp)
	a = m.M
	if bC == d2 {
		goto e4
	}
	kA = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < kA {
		K = bC
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = kA + 1
	K = bC
bK:
	rt = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(rt)+uint32(_consts[221])))
	ru = *(*int32)(unsafe.Add(a, uint32(K)+4))
	kE = *(*int32)(unsafe.Add(a, uint32(ru)+72))
	if kE == 0 {
		goto e5
	}
	rv = m.T0[kE].(func(*base.Module, int32, int32) int32)(m, K, kD)
	a = m.M
	x = rv
e6:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	if x != 0 {
		goto e7
	}
	j = l1
	i = K
	k = 344
	goto b
e4:
	kB = m.Env.PyErr_Occurred(m)
	a = m.M
	if kB == 0 {
		goto e8
	}
	rq = m.G11
	rr = *(*int32)(unsafe.Add(a, uint32(rq)))
	rs = m.Env.PyErr_GivenExceptionMatches(m, kB, rr)
	a = m.M
	if rs == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
e8:
	kC = Fn12705(m, d3)
	a = m.M
	if kC == 0 {
		goto x
	}
	K = kC
	goto bK
e5:
	rw = m.Env.PyObject_GetAttr(m, K, kD)
	a = m.M
	x = rw
	goto e6
e7:
	kF = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < kF {
		goto bL
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = kG
	if kG != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bL:
	aV = m.Env.PyList_New(m, int32(1))
	a = m.M
	if aV == 0 {
		goto x
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	kH = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < kH {
		kI = d4
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(d4))) = kH + 1
	rx = *(*int32)(unsafe.Add(a, uint32(c)+44))
	kI = rx
e9:
	ry = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	*(*int32)(unsafe.Add(a, uint32(ry))) = kI
	rz = *(*int32)(unsafe.Add(a, uint32(x)+4))
	rA = m.G43
	if rz == rA {
		goto fa
	}
	kN = 0
	bD = x
	kO = b | 4
	kP = -2147483641
fb:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aV
	rB = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = rB
	rC = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = rC
	*(*int32)(unsafe.Add(a, uint32(b))) = kN
	rD = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = rD
	rE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = rE
	r1 = *(*int64)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r1
	kQ = 0
	d5 = Fn12691(m, bD, kO, kP, kQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d5
	cF = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cF == kQ {
		goto T
	}
	kR = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < kR {
		goto T
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = kS
	if kS != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	kT = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < kT {
		goto bM
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = kU
	if kU != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bM:
	kV = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < kV {
		goto bN
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = kW
	if kW != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
bN:
	kX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = kX
	if d5 != 0 {
		goto fc
	}
	j = l1
	i = kX
	k = 344
	goto b
fa:
	cD = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(x)+8))
	kJ = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < kJ {
		goto fd
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = kJ + 1
fd:
	kK = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < kK {
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = kK + 1
fe:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cE
	kL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < kL {
		goto bO
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = kM
	if kM != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bO:
	kN = cD
	bD = cE
	kO = b
	kP = 8
	goto fb
fc:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = d5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	bE = *(*int32)(unsafe.Add(a, uint32(c)+60))
	rF = m.G31
	if bE == rF {
		goto bP
	}
	rG = m.G30
	if bE == rG {
		goto bP
	}
	rH = m.G5
	if bE != rH {
		goto ff
	}
bP:
	rI = m.G31
	k0 = base.B2i32(bE == rI)
fg:
	if k0 != 0 {
		goto fh
	}
	rJ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aa = rJ
	goto i
ff:
	kY = 0
	kZ = m.Env.PyObject_IsTrue(m, bE)
	a = m.M
	if kY <= kZ {
		k0 = kZ
		goto fg
	}
	d = l1
	e = kY
	f = 347
	goto a
fh:
	cG = *(*int32)(unsafe.Add(a, uint32(c)+40))
	k1 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < k1 {
		goto fi
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = k1 + 1
fi:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cH
	*(*int32)(unsafe.Add(a, uint32(b))) = cG
	rK = m.G1
	rL = *(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[222])))
	bF = m.Env.PyObject_VectorcallMethod(m, rL, b, int32(-2147483647), cH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bF
	Fn12674(m, cG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cH
	if bF == 0 {
		j = l1
		i = cH
		k = 348
		goto b
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < k2 {
		goto bQ
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = k3
	if k3 != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
bQ:
	d6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d6
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d6
	rM = m.G1
	rN = *(*int32)(unsafe.Add(a, uint32(rM)+uint32(_consts[223])))
	Z = Fn12689(m, rN)
	a = m.M
	if Z == 0 {
		j = l1
		i = d6
		k = 351
		goto b
	}
	rO = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(rO)+uint32(_consts[224])))
	rP = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	k5 = *(*int32)(unsafe.Add(a, uint32(rP)+72))
	if k5 == 0 {
		goto fj
	}
	rQ = m.T0[k5].(func(*base.Module, int32, int32) int32)(m, Z, k4)
	a = m.M
	y = rQ
fk:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	d7 = 351
	if y == 0 {
		d = l1
		e = Z
		f = d7
		goto a
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < k6 {
		goto bR
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = k7
	if k7 != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bR:
	rS = *(*int32)(unsafe.Add(a, uint32(y)+4))
	rT = m.G43
	if rS == rT {
		goto fl
	}
	lc = b + 4
	bG = y
	d8 = 0
	ld = -2147483647
fm:
	*(*int32)(unsafe.Add(a, uint32(b))) = d8
	rU = m.G1
	rV = *(*int32)(unsafe.Add(a, uint32(rU)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = rV
	le = 0
	aW = Fn12691(m, bG, lc, ld, le)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aW
	Fn12674(m, d8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = le
	lf = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < lf {
		goto bS
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = lg
	if lg != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
bS:
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d9
	if aW == d9 {
		d = l1
		e = d9
		f = d7
		goto a
	}
	lh = Fn12858(m, l0, aW, b+92)
	a = m.M
	li = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < li {
		goto bT
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = lj
	if lj != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bT:
	lk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = lk
	if lh == 1 {
		goto bY
	}
	if lh != 0 {
		bI = l1
		ab = 0
		bJ = lk
		bK = d7
		goto g
	}
	ea = 0
	eb = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ll = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < ll {
		aa = ea
		goto i
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = lm
	if lm != 0 {
		aa = ea
		goto i
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
	aa = ea
	goto i
fj:
	rR = m.Env.PyObject_GetAttr(m, Z, k4)
	a = m.M
	y = rR
	goto fk
fl:
	cI = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(y)+8))
	k8 = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < k8 {
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = k8 + 1
fn:
	k9 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < k9 {
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = k9 + 1
fo:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cJ
	la = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < la {
		goto bU
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = lb
	if lb != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bU:
	lc = b
	bG = cJ
	d8 = cI
	ld = 2
	goto fm
}
