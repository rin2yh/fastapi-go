//go:build !arm64 && !amd64

package p23

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p22"
	"unsafe"
)

func Fn4633(m *base.Module, l0 int32) int32 {
	a := m.M
	var rw, b, rx, gj, ry, rz, rA, gk, gl, dU, dV, gm, gn, gp, gq, gr int32
	var gs, eP, rB, rC, rD, rE, eQ, gt, eR, gu, rF, gv, eS, rG, eT, rH int32
	var gw, eU, gx, gy, eV, gz, gA, eW, P, cA, gB, gC, eX, rI, rJ, bL int32
	var dW, a9, rK, rL, gD, gE, rM, gF, gG, eY, cB, rN, rO, eZ, dX, e0 int32
	var e1, dY, dZ, e2, e3, d0, e4, rP, rQ, gH, gI, d1, rR, d2, gJ, gK int32
	var rS, gL, gM, e5, d3, gN, rT, gO, gP, e6, e7, gQ, gR, gS, gT, gU int32
	var e8, d4, rU, rV, rW, gV, d5, rX, gW, rY, gX, rZ, gY, r0, gZ, cC int32
	var g0, g1, g2, g3, r1, r2, g4, r3, r4, r5, e9, r6, g5, r7, r8, r9 int32
	var fa, sa, sb, sc, sd, fb, se, sf, g6, sg, sh, si, sj, sk, sl, sm int32
	var sn, so, sp, sq, aO, sr, cD, ss, st, bM, g7, su, sv, sw, g8, g9 int32
	var cE, sx, sy, bN, ha, sz, sA, sB, hb, hc, fc, sC, sD, fd, sE, ag int32
	var hd, he, d6, hf, bO, hg, sF, sG, sH, hh, hi, bP, hj, sI, sJ, sK int32
	var hk, hl, hm, hn, ho, sL, fe, sM, ba, hp, sN, hq, bQ, hr, sO, sP int32
	var sQ, hs, ht, hu, hv, ff, sR, sS, fg, sT, ah, hw, hx, d7, hy, bR int32
	var hz, sU, sV, sW, hA, hB, bS, hC, sX, sY, sZ, hD, hE, hF, hG, hH int32
	var s0, fh, s1, bb, hI, s2, hJ, bT, hK, s3, s4, s5, hL, hM, hN, hO int32
	var cF, s6, s7, s8, s9, fi, ta, D, d8, hP, hQ, hR, aP, hS, bU, hT int32
	var tb, tc, td, hU, hV, bV, hW, te, tf, tg, hX, hY, bW, hZ, th, ti int32
	var tj, h0, h1, bX, h2, tk, tl, tm, h3, h4, h5, h6, h7, tn, fj, to int32
	var bc, h8, tp, h9, bY, ia, tq, tr, ts, ib, ic, id, ie, d9, tt, tu int32
	var fk, tv, E, ea, ig, ih, ii, aQ, ij, bZ, ik, tw, tx, ty, il, im int32
	var b0, in, tz, tA, tB, io, ip, b1, iq, tC, tD, tE, ir, is, b2, it int32
	var tF, tG, tH, iu, iv, iw, ix, iy, tI, fl, tJ, bd, iz, tK, iA, b3 int32
	var iB, tL, tM, tN, iC, iD, iE, iF, iG, tO, fm, tP, be, iH, tQ, iI int32
	var b4, iJ, tR, tS, tT, iK, iL, iM, iN, iO, tU, fn, tV, bf, iP, tW int32
	var iQ, b5, iR, tX, tY, tZ, iS, iT, iU, iV, iW, t0, fo, t1, bg, iX int32
	var t2, iY, b6, iZ, t3, t4, t5, i0, i1, i2, i3, fp, t6, t7, t8, bh int32
	var i4, t9, i5, b7, i6, ua, ub, uc, i7, i8, i9, ja, eb, ud, ue, uf int32
	var ug, ai, jb, jc, ec, jd, b8, je, uh, ui, uj, jf, jg, b9, jh, uk int32
	var ul, um, ji, jj, jk, jl, fq, un, uo, jm, up, bi, jn, uq, jo, ca int32
	var jp, ur, us, ut, jq, jr, js, jt, fr, uu, uv, ju, uw, bj, jv, ux int32
	var jw, cb, jx, uy, uz, uA, jy, jz, jA, jB, fs, uB, uC, aj, jC, jD int32
	var ed, jE, cc, jF, uD, uE, uF, jG, jH, cd, jI, uG, uH, uI, jJ, jK int32
	var jL, jM, ft, uJ, uK, jN, uL, bk, jO, uM, jP, ce, jQ, uN, uO, uP int32
	var jR, jS, jT, jU, fu, uQ, uR, jV, uS, bl, jW, uT, jX, cf, jY, uU int32
	var uV, uW, jZ, j0, j1, j2, cG, uX, uY, uZ, u0, u1, Q, fv, j3, j4 int32
	var cg, j5, ch, j6, u2, u3, u4, j7, j8, ci, j9, u5, u6, u7, ka, kb int32
	var cj, kc, u8, u9, va, kd, ke, kf, kg, vb, vc, ak, vd, ve, vf, vg int32
	var kh, ki, kj, kk, kl, km, vh, fw, vi, bm, kn, vj, ko, ck, kp, vk int32
	var vl, vm, kq, kr, ks, kt, ee, vn, vo, vp, ku, vq, al, kv, kw, ef int32
	var kx, cl, ky, vr, vs, vt, kz, kA, cm, kB, vu, vv, vw, kC, kD, kE int32
	var kF, fx, vx, vy, vz, bn, kG, vA, kH, cn, kI, vB, vC, vD, kJ, kK int32
	var kL, kM, eg, vE, vF, vG, vH, am, kN, kO, eh, kP, co, kQ, vI, vJ int32
	var vK, kR, kS, cp, kT, vL, vM, vN, kU, kV, kW, kX, fy, vO, vP, kY int32
	var vQ, bo, kZ, vR, k0, cq, k1, vS, vT, vU, k2, k3, k4, k5, vV, vW int32
	var cr, fz, k6, z, k7, k8, k9, H, ei, la, lb, aa, ej, fA, lc, vX int32
	var vY, R, ek, ld, vZ, v0, le, lf, lg, v1, v2, lh, li, lj, v3, v4 int32
	var lk, fB, v5, v6, bp, v7, ll, lm, v8, v9, wa, ln, lo, lp, lq, lr int32
	var ls, lt, lu, lv, fC, fD, wb, lw, wc, v, ab, lx, fE, ly, wd, we int32
	var wf, lz, lA, wg, wh, wi, wj, wk, wl, lB, wm, wn, lC, lD, lE, lF int32
	var lG, wo, wp, wq, Z, wr, fF, cH, ws, wt, aR, wu, lH, wv, lI, ww int32
	var wx, bq, lJ, lK, lL, fG, wy, br, lM, cI, lN, lO, lP, lQ, lR, cs int32
	var lS, lT, lU, lV, wz, wA, wB, lW, lX, lY, lZ, l1, l2, l3, el, wC int32
	var l4, wD, wE, p, q, l5, aS, l6, wF, wG, wH, l7, l8, wI, wJ, wK int32
	var l9, ma, wL, wM, wN, mb, mc, wO, wP, wQ, md, me, wR, wS, wT, mf int32
	var mg, wU, wV, wW, mh, mi, wX, wY, wZ, w0, w1, w2, mj, w3, w4, mk int32
	var ml, mm, mn, mo, w5, w6, w7, ac, w8, mp, em, w9, xa, aT, xb, mq int32
	var xc, mr, xd, xe, bs, ms, mt, mu, fH, xf, bt, mv, cJ, mw, mx, my int32
	var mz, mA, mB, ct, mC, mD, mE, mF, xg, xh, xi, mG, mH, mI, mJ, mK int32
	var mL, ax, mM, mN, xj, xk, xl, fI, mO, xm, xn, xo, cK, xp, xq, xr int32
	var xs, aU, xt, cL, mP, mQ, xu, xv, xw, mR, mS, xx, xy, aV, ay, fJ int32
	var mT, mU, xz, xA, xB, cM, xC, xD, xE, xF, bu, xG, cN, cu, mV, mW int32
	var mX, mY, mZ, m0, xH, xI, xJ, m1, m2, A, m3, cv, m4, xK, xL, xM int32
	var m5, m6, xN, xO, xP, m7, m8, xQ, xR, xS, m9, na, xT, xU, xV, fK int32
	var nb, xW, xX, xY, cO, xZ, x0, x1, x2, aW, x3, cP, nc, nd, x4, x5 int32
	var x6, ne, nf, F, ng, cQ, nh, x7, x8, x9, ni, nj, ya, yb, yc, nk int32
	var nl, yd, ye, yf, fL, nm, yg, yh, yi, cR, yj, yk, yl, ym, az, yn int32
	var yo, fM, nn, cS, no, np, yp, yq, yr, nq, nr, S, ns, en, nt, ys int32
	var yt, yu, nu, nv, yv, yw, yx, fN, nw, yy, yz, yA, cT, yB, yC, yD int32
	var yE, aX, yF, cU, nx, ny, yG, yH, yI, nz, nA, T, nB, eo, nC, yJ int32
	var yK, yL, nD, nE, yM, yN, yO, fO, nF, yP, yQ, yR, cV, yS, yT, yU int32
	var yV, aY, yW, cW, nG, nH, yX, yY, yZ, nI, nJ, G, nK, cX, nL, y0 int32
	var y1, y2, nM, nN, y3, y4, y5, nO, nP, y6, y7, y8, fP, nQ, y9, za int32
	var zb, cY, zc, zd, ze, zf, aZ, zg, cZ, nR, nS, zh, zi, zj, nT, nU int32
	var nV, w, bv, zk, zl, zm, nW, zn, zo, zp, nX, zq, zr, zs, nY, zt int32
	var zu, zv, nZ, zw, zx, zy, n0, zz, zA, zB, n1, n2, zC, zD, zE, n3 int32
	var n4, n5, h, an, zF, zG, zH, n6, zI, zJ, zK, n7, zL, zM, zN, n8 int32
	var zO, zP, zQ, n9, zR, zS, zT, oa, zU, zV, zW, ob, zX, zY, zZ, oc int32
	var z0, z1, z2, od, z3, z4, z5, oe, z6, z7, z8, of, og, z9, Aa, Ab int32
	var oh, oi, Ac, Ad, bw, a0, oj, ok, Ae, Af, Ag, c0, Ah, Ai, Aj, Ak int32
	var bx, Al, c1, cw, ol, om, on, oo, op, oq, Am, An, Ao, or, os, U int32
	var ot, ep, Ap, Aq, Ar, As, fQ, At, Au, Av, Aw, I, ou, Ax, Ay, Az int32
	var ov, AA, AB, AC, ow, AD, AE, AF, ox, AG, AH, AI, oy, AJ, AK, AL int32
	var oz, AM, AN, AO, c2, AP, AQ, AR, AS, aA, AT, oA, oB, oC, oD, oE int32
	var oF, oG, oH, AU, AV, AW, oI, oJ, B, oK, cx, oL, AX, AY, AZ, oM int32
	var oN, A0, A1, A2, oO, oP, A3, A4, A5, oQ, oR, A6, A7, A8, fR, oS int32
	var A9, Ba, Bb, c3, Bc, Bd, Be, Bf, a1, Bg, c4, oT, oU, Bh, Bi, Bj int32
	var oV, oW, r, by, oX, Bk, Bl, Bm, oY, Bn, Bo, Bp, oZ, Bq, Br, Bs int32
	var o0, Bt, Bu, Bv, o1, Bw, Bx, By, o2, Bz, BA, BB, c5, BC, BD, BE int32
	var BF, V, BG, eq, BH, BI, o3, o4, BJ, BK, o5, BL, BM, c6, o6, o7 int32
	var BN, BO, BP, o8, o9, x, pa, aB, BQ, BR, BS, BT, fS, BU, BV, BW int32
	var BX, y, pb, pc, BY, BZ, B0, pd, pe, B1, B2, B3, pf, pg, B4, B5 int32
	var B6, ph, pi, B7, B8, B9, fT, pj, Ca, Cb, Cc, c7, Cd, Ce, Cf, Cg int32
	var aC, Ch, pk, pl, pm, pn, po, pp, pq, pr, Ci, Cj, Ck, ps, pt, C int32
	var pu, cy, pv, Cl, Cm, Cn, pw, px, Co, Cp, Cq, py, pz, Cr, Cs, Ct int32
	var pA, pB, Cu, Cv, Cw, pC, Cx, Cy, Cz, c8, CA, CB, CC, CD, a2, CE int32
	var c9, pD, pE, CF, CG, CH, pF, pG, ad, fU, pH, CI, CJ, CK, pI, CL int32
	var CM, CN, da, CO, CP, CQ, CR, a3, CS, db, pJ, pK, CT, CU, CV, pL int32
	var pM, ae, pN, fV, pO, CW, CX, CY, pP, CZ, C0, C1, dc, C2, C3, C4 int32
	var C5, a4, C6, dd, pQ, pR, C7, C8, C9, pS, pT, af, fW, pU, Da, Db int32
	var Dc, pV, Dd, De, Df, de, Dg, Dh, Di, Dj, a5, Dk, df, pW, pX, Dl int32
	var Dm, Dn, pY, pZ, W, p0, er, Do, Dp, Dq, Dr, fX, Ds, Dt, Du, Dv int32
	var J, p1, Dw, Dx, Dy, p2, Dz, DA, DB, p3, DC, DD, DE, p4, DF, DG int32
	var DH, p5, DI, DJ, DK, p6, DL, DM, DN, dg, DO, DP, DQ, DR, aD, DS int32
	var p7, p8, p9, qa, qb, qc, qd, qe, DT, DU, DV, qf, qg, cz, qh, qi int32
	var DW, DX, DY, qj, qk, ql, qm, qn, qo, es, et, bz, bA, bB, bC, X int32
	var Y, fY, fZ, f0, qp, ao, ap, aq, f1, aE, aF, aG, qq, e, f, g int32
	var f2, bD, bE, bF, bG, f3, f4, f5, f6, f7, f8, f9, qr, ar, as, at int32
	var au, qs, qt, qu, qv, qw, dh, di, dj, dk, qx, eu, ev, ew, ex, ey int32
	var ez, qy, qz, ga, gb, gc, qA, qB, qC, qD, qE, qF, qG, dl, dm, dn int32
	var do, dp, qH, qI, qJ, qK, qL, qM, qN, k, l, n, o, qO, i, j int32
	var K, L, N, O, qP, qQ, qR, qS, qT, qU, qV, qW, s, t, u, a6 int32
	var a7, a8, qX, qY, qZ, q0, q1, q2, q3, q4, q5, gd, aH, av, aI, aJ int32
	var aK, aL, aM, aN, q6, q7, ge, eA, eB, eC, eD, eE, eF, eG, eH, q8 int32
	var q9, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, ra int32
	var rb, dE, dF, dG, dH, dI, dJ, eI, eJ, eK, eL, eM, eN, rc, rd, dK int32
	var dL, dM, dN, dO, dP, dQ, dR, dS, dT, re, rf, bH, bI, bJ, bK, rg int32
	var rh, ri, rj, rk, rl, rm, DZ, D0, D1, gf, gg, rn, ro, rp, rq, aw int32
	var c, d, D2, rr, D3, D4, gh, rs, eO, D5, rt, ru, D6, D7, D8, D9 int32
	var Ea, Eb, rv, gi int32
	var Ec, Ed int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = rF, v7, wr, w8, xt, xG, x3, yn, yF, yW, zg, Al, AT, Bg, BG, Ch
	_, _, _, _, _ = CE, CS, C6, Dk, DS
	rw = m.G0
	b = rw - 256
	m.G0 = b
	rx = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(rx)+uint32(_consts[0])))
	if gj == 0 {
		goto ch
	}
	if gj != l0 {
		goto ci
	}
	gi = 0
U:
	m.G0 = b + 256
	return gi
ch:
	gk = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gk {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = gk + 1
cj:
	gl = m.G1
	*(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[0]))) = l0
	dU = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[1]))) = dU
	dV = 0
	if dU == dV {
		aw = dV
		goto i
	}
	gm = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < gm {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = gm + 1
ck:
	gn = m.G1
	gp = m.Env.PyImport_AddModuleRef(m, gn+19450)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[2]))) = gp
	if gp == 0 {
		aw = dV
		goto i
	}
	gq = m.G1
	gr = m.Env.PyImport_AddModuleRef(m, gq+62459)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[3]))) = gr
	if gr == 0 {
		aw = dV
		goto i
	}
	gs = 0
	eP = m.G1
	rB = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[0])))
	rC = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[2])))
	rD = m.Env.PyObject_SetAttrString(m, rB, eP+93996, rC)
	a = m.M
	if rD < gs {
		aw = gs
		goto i
	}
	rE = m.G7
	eQ = *(*int32)(unsafe.Add(a, uint32(rE)))
	if eQ&-65536 == 51314688 {
		goto cl
	}
	gt = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(eQ) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(eQ)>>(uint(gt)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	eR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eR + 26225
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eR + 53884
	gu = b + 48
	rF = m.Env.PyOS_snprintf(m, gu, int32(200), eR+71310, b+gt)
	a = m.M
	gv = 1
	eS = 0
	rG = m.Env.PyErr_WarnEx(m, eS, gu, gv)
	a = m.M
	if rG < eS {
		c = gv
		d = eS
		goto a
	}
cl:
	eT = 0
	rH = m.G1
	gw = m.Env.PyTuple_New(m, eT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(rH)+uint32(_consts[4]))) = gw
	if gw == eT {
		aw = eT
		goto i
	}
	eU = 0
	gx = m.G1
	gy = m.Env.PyBytes_FromStringAndSize(m, gx+122704, eU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[5]))) = gy
	if gy == eU {
		aw = eU
		goto i
	}
	eV = 0
	gz = m.G1
	gA = m.Env.PyUnicode_FromStringAndSize(m, gz+122704, eV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[6]))) = gA
	if gA == eV {
		aw = eV
		goto i
	}
	eW = 0
	P = m.Env.PyBytes_FromStringAndSize(m, eW, int32(11310))
	a = m.M
	if P == eW {
		c = 1
		d = eW
		goto a
	}
	cA = P + 16
	gB = 0
	gC = gB
	eX = gB
cm:
	rI = m.G1
	rJ = int32(*(*uint8)(unsafe.Add(a, uint32(rI+332976+eX))))
	bL = gC
	dW = rJ | 65280
	a9 = eX + 1
cn:
	if dW&1 == 0 {
		goto co
	}
	rK = m.G1
	rL = int32(*(*uint8)(unsafe.Add(a, uint32(rK+332976+a9))))
	*(*uint8)(unsafe.Add(a, uint32(cA+bL))) = uint8(rL)
	gD = 1
	dY = bL + gD
	dZ = a9 + gD
cp:
	if 11310 <= uint32(dY) {
		goto cq
	}
	if dW&512 == 0 {
		gC = dY
		eX = dZ
		goto cm
	}
	bL = dY
	dW = int32(uint32(dW) >> 1)
	a9 = dZ
	goto cn
ci:
	ry = m.G1
	rz = m.G6
	rA = *(*int32)(unsafe.Add(a, uint32(rz)))
	m.Env.PyErr_SetString(m, rA, ry+118626)
	a = m.M
	gi = -1
	goto U
l:
	Ea = m.G1
	Eb = *(*int32)(unsafe.Add(a, uint32(Ea)+uint32(_consts[0])))
	if Eb != 0 {
		goto cr
	}
	rv = -1
cs:
	gi = rv
	goto U
a:
	D2 = m.G1
	rr = *(*int32)(unsafe.Add(a, uint32(D2)+uint32(_consts[0])))
	if rr == 0 {
		goto ct
	}
	D3 = m.G1
	D4 = *(*int32)(unsafe.Add(a, uint32(D3)+uint32(_consts[1])))
	if d^1|base.B2i32(D4 == 0) != 0 {
		eO = rr
		goto cu
	}
	gh = m.G1
	Fn4655(m, gh+26220, c, gh+2246)
	a = m.M
	rs = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[0])))
	if rs == 0 {
		goto l
	}
	eO = rs
cu:
	D5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(D5)+uint32(_consts[0]))) = 0
	rt = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < rt {
		goto l
	}
	ru = rt + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = ru
	if ru != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
	goto l
i:
	c = 1
	d = aw
	goto a
cq:
	if dZ != 7478 {
		goto cv
	}
	e2 = 0
	e3 = e2
	d0 = e2
	e4 = e2
cw:
	rP = m.G1
	rQ = int32(*(*uint16)(unsafe.Add(a, uint32(rP+331312+d0))))
	gH = rQ & 511
	gI = 0
	d1 = m.Env.PyUnicode_DecodeUTF8(m, cA+e3, gH, gI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d1
	if d1 == gI {
		d2 = d1
		goto V
	}
	if uint32(e4) < 94 {
		d2 = d1
		goto V
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	rR = *(*int32)(unsafe.Add(a, uint32(b)+48))
	d2 = rR
V:
	if d2 != 0 {
		goto cx
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gJ {
		goto W
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gK
	if gK != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
W:
	aw = 0
	goto i
co:
	gE = a9 + 2
	rM = m.G1
	gF = rM + 332976 + a9
	gG = int32(*(*int8)(unsafe.Add(a, uint32(gF))))
	eY = gG & 255
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(gF+1))))
	if gG <= -1 {
		goto cy
	}
	eZ = gE
	dX = cB
	e0 = eY
X:
	e1 = dX + 3
	if e1 == 0 {
		goto cz
	}
	base.MemoryCopy(m, cA+bL, cA+(bL-(e0+dX))+-3, e1)
cz:
	dY = e1 + bL
	dZ = eZ
	goto cp
cy:
	if !(base.I32_extend8_s(cB) < 0) {
		eZ = gE
		dX = cB & 31
		e0 = cB<<2&384 + eY
		goto X
	}
	rN = m.G1
	rO = int32(*(*uint8)(unsafe.Add(a, uint32(rN+332976+a9+2))))
	eZ = a9 + 3
	dX = rO
	e0 = cB<<7&16256 + eY
	goto X
Y:
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	c = rp
	d = rq
	goto a
cv:
	DZ = m.G1
	D0 = m.G6
	D1 = *(*int32)(unsafe.Add(a, uint32(D0)))
	m.Env.PyErr_SetString(m, D1, DZ+70322)
	a = m.M
	gf = 0
	gg = 1
	rn = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < rn {
		c = gg
		d = gf
		goto a
	}
	ro = rn + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ro
	if ro != 0 {
		c = gg
		d = gf
		goto a
	}
	rp = gg
	rq = gf
	goto Y
cA:
	e5 = gL
	d3 = -80
cB:
	gN = m.G1
	rT = int32(*(*uint16)(unsafe.Add(a, uint32(gN+332896+d3+80))))
	gO = rT & 2047
	gP = m.Env.PyBytes_FromStringAndSize(m, cA+e5, gO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gN+937780+d3+1944))) = gP
	if gP != 0 {
		goto cC
	}
	e6 = 0
	e7 = 1
	gQ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gQ {
		c = e7
		d = e6
		goto a
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gR
	if gR == 0 {
		rp = e7
		rq = e6
		goto Y
	}
	c = e7
	d = e6
	goto a
cx:
	rS = m.G1
	*(*int32)(unsafe.Add(a, uint32(rS+937780+d0+292))) = d2
	gL = e3 + gH
	gM = e4 + 1
	if gM != 393 {
		e3 = gL
		d0 = d0 + 4
		e4 = gM
		goto cw
	}
	goto cA
cD:
	gT = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gT {
		goto Z
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gU
	if gU != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
Z:
	e8 = 292
cE:
	d4 = 0
	rU = m.G1
	rV = *(*int32)(unsafe.Add(a, uint32(rU+937780+e8)))
	rW = m.Env.PyObject_Hash(m, rV)
	a = m.M
	if rW == -1 {
		aw = d4
		goto i
	}
	gV = e8 + 4
	if gV != 1944 {
		e8 = gV
		goto cE
	}
	d5 = 1
	rX = m.G1
	gW = m.Env.PyLong_FromLong(m, d5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[7]))) = gW
	if gW == 0 {
		c = d5
		d = d4
		goto a
	}
	rY = m.G1
	gX = m.Env.PyLong_FromLong(m, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(rY)+uint32(_consts[8]))) = gX
	if gX == 0 {
		c = d5
		d = d4
		goto a
	}
	rZ = m.G1
	gY = m.Env.PyLong_FromLong(m, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(rZ)+uint32(_consts[9]))) = gY
	if gY == 0 {
		c = d5
		d = d4
		goto a
	}
	r0 = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = r0
	gZ = 1
	cC = m.Env.PyTuple_Pack(m, gZ, b)
	a = m.M
	if cC == 0 {
		goto cF
	}
	g0 = m.G1
	g1 = Fn4634(m, 0, g0+795808, cC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[10]))) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < g2 {
		g4 = g1
		goto cG
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = g3
	if g3 != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
cH:
	r1 = m.G1
	r2 = *(*int32)(unsafe.Add(a, uint32(r1)+uint32(_consts[10])))
	g4 = r2
cG:
	if g4 != 0 {
		goto aa
	}
cF:
	r3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if r3 == 0 {
		goto aa
	}
	c = gZ
	d = 1
	goto a
cC:
	gS = d3 + 4
	if gS != 0 {
		e5 = e5 + gO
		d3 = gS
		goto cB
	}
	goto cD
aa:
	r4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if r4 != 0 {
		goto f
	}
	r5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if r5 != 0 {
		goto f
	}
	e9 = m.G1
	r6 = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[10])))
	g5 = Fn4634(m, r6, e9+795896, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[11]))) = g5
	if g5 != 0 {
		goto cI
	}
	r7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if r7 != 0 {
		goto f
	}
cI:
	r8 = m.G1
	r9 = *(*int32)(unsafe.Add(a, uint32(r8)+uint32(_consts[12])))
	if r9 == 0 {
		goto cJ
	}
	fa = m.G1
	sa = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[0])))
	sb = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[13])))
	sc = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[14])))
	sd = m.Env.PyObject_SetAttr(m, sa, sb, sc)
	a = m.M
	if sd < 0 {
		goto f
	}
cJ:
	fb = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if fb == 0 {
		goto f
	}
	se = m.G1
	sf = m.Env.PyDict_GetItemString(m, fb, se+26225)
	a = m.M
	if sf != 0 {
		goto cK
	}
	g6 = m.G1
	sg = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[0])))
	sh = m.Env.PyDict_SetItemString(m, fb, g6+26225, sg)
	a = m.M
	if sh < 0 {
		goto f
	}
cK:
	si = Fn4635(m)
	a = m.M
	if si < 0 {
		goto f
	}
	sj = Fn4636(m)
	a = m.M
	if sj < 0 {
		goto f
	}
	sk = Fn4637(m)
	a = m.M
	if sk < 0 {
		goto f
	}
	sl = Fn4638(m)
	a = m.M
	if sl < 0 {
		goto f
	}
	sm = Fn4639(m)
	a = m.M
	if sm < 0 {
		goto f
	}
	sn = Fn4640(m)
	a = m.M
	if sn < 0 {
		goto f
	}
	so = Fn4641(m)
	a = m.M
	if so < 0 {
		goto f
	}
	sp = Fn4642(m)
	a = m.M
	if sp < 0 {
		goto f
	}
	sq = Fn4643(m)
	a = m.M
	if sq < 0 {
		goto f
	}
	aO = 1
	sr = Fn4644(m)
	a = m.M
	if sr < 0 {
		aw = aO
		goto i
	}
	cD = 0
	ss = m.G1
	st = *(*int32)(unsafe.Add(a, uint32(ss)+uint32(_consts[15])))
	bM = Fn4645(m, st, cD, cD, cD, cD)
	a = m.M
	if bM != 0 {
		goto cL
	}
	c = 5
	d = aO
	goto a
f:
	rm = 1
	c = rm
	d = rm
	goto a
cL:
	g7 = m.G1
	su = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[1])))
	sv = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[15])))
	sw = m.Env.PyDict_SetItem(m, su, sv, bM)
	a = m.M
	if 0 <= sw {
		goto cM
	}
	a6 = 5
	a7 = bM
	a8 = cD
n:
	qX = a6
	qY = a7
	qZ = a8
	q0 = 0
cN:
	q1 = qX
	q2 = qY
	q3 = qZ
	q4 = q0
	q5 = 0
cO:
	gd = 0
	aH = q1
	av = q2
	aI = gd
	aJ = gd
	aK = gd
	aL = q3
	aM = q4
	aN = q5
o:
	q6 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < q6 {
		goto ab
	}
	q7 = q6 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = q7
	if q7 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ab:
	ge = 0
	if aJ == ge {
		dq = aH
		dr = aI
		ds = aK
		dt = aL
		du = aM
		dv = aN
		dw = ge
		goto y
	}
	eA = aH
	eB = aI
	eC = aJ
	eD = aK
	eE = aL
	eF = aM
	eG = aN
	eH = ge
cP:
	q8 = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < q8 {
		dq = eA
		dr = eB
		ds = eD
		dt = eE
		du = eF
		dv = eG
		dw = eH
		goto y
	}
	q9 = q8 + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = q9
	if q9 != 0 {
		dq = eA
		dr = eB
		ds = eD
		dt = eE
		du = eF
		dv = eG
		dw = eH
		goto y
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
	dq = eA
	dr = eB
	ds = eD
	dt = eE
	du = eF
	dv = eG
	dw = eH
y:
	if dr == 0 {
		dE = dq
		dF = ds
		dG = dt
		dH = du
		dI = dv
		dJ = dw
		goto z
	}
	dx = dq
	dy = dr
	dz = ds
	dA = dt
	dB = du
	dC = dv
	dD = dw
ac:
	ra = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < ra {
		dE = dx
		dF = dz
		dG = dA
		dH = dB
		dI = dC
		dJ = dD
		goto z
	}
	rb = ra + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = rb
	if rb != 0 {
		dE = dx
		dF = dz
		dG = dA
		dH = dB
		dI = dC
		dJ = dD
		goto z
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
	dE = dx
	dF = dz
	dG = dA
	dH = dB
	dI = dC
	dJ = dD
z:
	if dF == 0 {
		dK = dE
		dL = dG
		dM = dH
		dN = dI
		dO = dJ
		goto A
	}
	eI = dE
	eJ = dF
	eK = dG
	eL = dH
	eM = dI
	eN = dJ
cQ:
	rc = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < rc {
		dK = eI
		dL = eK
		dM = eL
		dN = eM
		dO = eN
		goto A
	}
	rd = rc + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = rd
	if rd != 0 {
		dK = eI
		dL = eK
		dM = eL
		dN = eM
		dO = eN
		goto A
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
	dK = eI
	dL = eK
	dM = eL
	dN = eM
	dO = eN
A:
	if dO == 0 {
		bH = dK
		bI = dL
		bJ = dM
		bK = dN
		goto B
	}
	dP = dK
	dQ = dL
	dR = dM
	dS = dN
	dT = dO
ad:
	re = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < re {
		bH = dP
		bI = dQ
		bJ = dR
		bK = dS
		goto B
	}
	rf = re + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = rf
	if rf != 0 {
		bH = dP
		bI = dQ
		bJ = dR
		bK = dS
		goto B
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
	bH = dP
	bI = dQ
	bJ = dR
	bK = dS
B:
	if bK == 0 {
		goto C
	}
	rg = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < rg {
		goto C
	}
	rh = rg + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = rh
	if rh != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
C:
	if bJ == 0 {
		goto D
	}
	ri = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < ri {
		goto D
	}
	rj = ri + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = rj
	if rj != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
D:
	if bI == 0 {
		c = bH
		d = aO
		goto a
	}
	rk = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < rk {
		c = bH
		d = aO
		goto a
	}
	rl = rk + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = rl
	if rl != 0 {
		c = bH
		d = aO
		goto a
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
	c = bH
	d = aO
	goto a
cM:
	g8 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < g8 {
		goto ae
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = g9
	if g9 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
ae:
	cE = 0
	sx = m.G1
	sy = *(*int32)(unsafe.Add(a, uint32(sx)+uint32(_consts[16])))
	bN = Fn4645(m, sy, cE, cE, cE, cE)
	a = m.M
	if bN == 0 {
		c = 6
		d = aO
		goto a
	}
	ha = m.G1
	sz = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[1])))
	sA = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[16])))
	sB = m.Env.PyDict_SetItem(m, sz, sA, bN)
	a = m.M
	if !(0 <= sB) {
		a6 = 6
		a7 = bN
		a8 = cE
		goto n
	}
	hb = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < hb {
		goto af
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = hc
	if hc != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
af:
	fc = m.G1
	sC = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sC
	sD = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = sD
	fd = 0
	sE = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[19])))
	ag = Fn4645(m, sE, b+48, 2, fd, fd)
	a = m.M
	if ag == 0 {
		c = 7
		d = aO
		goto a
	}
	hd = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[18])))
	d6 = 7
	hf = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[17])))
	bO = Fn4646(m, ag, hf)
	a = m.M
	if bO == 0 {
		s = d6
		t = ag
		u = fd
		goto e
	}
	hg = 0
	sF = m.G1
	sG = *(*int32)(unsafe.Add(a, uint32(sF)+uint32(_consts[1])))
	sH = m.Env.PyDict_SetItem(m, sG, hf, bO)
	a = m.M
	if sH < hg {
		K = d6
		L = ag
		N = bO
		O = hg
		goto g
	}
	hh = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hh {
		goto ag
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = hi
	if hi != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
ag:
	bP = Fn4646(m, ag, he)
	a = m.M
	if bP == 0 {
		i = d6
		j = ag
		goto c
	}
	hj = 0
	sI = m.G1
	sJ = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[1])))
	sK = m.Env.PyDict_SetItem(m, sJ, he, bP)
	a = m.M
	if sK < hj {
		k = d6
		l = ag
		n = bP
		o = hj
		goto d
	}
	hk = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hk {
		goto ah
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = hl
	if hl != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
ah:
	hm = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hm {
		goto ai
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = hn
	if hn != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ai:
	ho = m.G1
	sL = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sL
	fe = 0
	sM = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[21])))
	ba = Fn4645(m, sM, b+48, 1, fe, fe)
	a = m.M
	if ba != 0 {
		goto cR
	}
	c = 8
	d = 1
	goto a
e:
	qX = s
	qY = t
	qZ = 0
	q0 = u
	goto cN
aj:
	qW = 0
	aH = qQ
	av = qR
	aI = qW
	aJ = qS
	aK = qW
	aL = qT
	aM = qU
	aN = qV
	goto o
g:
	qP = 0
	qQ = K
	qR = L
	qS = N
	qT = qP
	qU = O
	qV = qP
	goto aj
c:
	a6 = i
	a7 = j
	a8 = 0
	goto n
d:
	qO = 0
	qQ = k
	qR = l
	qS = n
	qT = qO
	qU = qO
	qV = o
	goto aj
cR:
	hp = 8
	sN = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[20])))
	bQ = Fn4646(m, ba, hq)
	a = m.M
	if bQ == 0 {
		s = hp
		t = ba
		u = fe
		goto e
	}
	hr = 0
	sO = m.G1
	sP = *(*int32)(unsafe.Add(a, uint32(sO)+uint32(_consts[1])))
	sQ = m.Env.PyDict_SetItem(m, sP, hq, bQ)
	a = m.M
	if sQ < hr {
		k = hp
		l = ba
		n = bQ
		o = hr
		goto d
	}
	hs = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < hs {
		goto ak
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ht
	if ht != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
ak:
	hu = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < hu {
		goto al
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = hv
	if hv != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
al:
	ff = m.G1
	sR = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sR
	sS = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = sS
	fg = 0
	sT = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[24])))
	ah = Fn4645(m, sT, b+48, 2, fg, fg)
	a = m.M
	if ah == 0 {
		c = 9
		d = 1
		goto a
	}
	hw = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[23])))
	d7 = 9
	hy = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[22])))
	bR = Fn4646(m, ah, hy)
	a = m.M
	if bR == 0 {
		s = d7
		t = ah
		u = fg
		goto e
	}
	hz = 0
	sU = m.G1
	sV = *(*int32)(unsafe.Add(a, uint32(sU)+uint32(_consts[1])))
	sW = m.Env.PyDict_SetItem(m, sV, hy, bR)
	a = m.M
	if sW < hz {
		K = d7
		L = ah
		N = bR
		O = hz
		goto g
	}
	hA = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < hA {
		goto am
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = hB
	if hB != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
am:
	bS = Fn4646(m, ah, hx)
	a = m.M
	if bS == 0 {
		i = d7
		j = ah
		goto c
	}
	hC = 0
	sX = m.G1
	sY = *(*int32)(unsafe.Add(a, uint32(sX)+uint32(_consts[1])))
	sZ = m.Env.PyDict_SetItem(m, sY, hx, bS)
	a = m.M
	if sZ < hC {
		k = d7
		l = ah
		n = bS
		o = hC
		goto d
	}
	hD = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < hD {
		goto an
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = hE
	if hE != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
an:
	hF = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < hF {
		goto ao
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = hG
	if hG != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ao:
	hH = m.G1
	s0 = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = s0
	fh = 0
	s1 = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[26])))
	bb = Fn4645(m, s1, b+48, 1, fh, fh)
	a = m.M
	if bb == 0 {
		c = 10
		d = 1
		goto a
	}
	hI = 10
	s2 = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(s2)+uint32(_consts[25])))
	bT = Fn4646(m, bb, hJ)
	a = m.M
	if bT == 0 {
		s = hI
		t = bb
		u = fh
		goto e
	}
	hK = 0
	s3 = m.G1
	s4 = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[1])))
	s5 = m.Env.PyDict_SetItem(m, s4, hJ, bT)
	a = m.M
	if s5 < hK {
		k = hI
		l = bb
		n = bT
		o = hK
		goto d
	}
	hL = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < hL {
		goto ap
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = hM
	if hM != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
ap:
	hN = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < hN {
		goto aq
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = hO
	if hO != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aq:
	cF = m.G1
	s6 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = s6
	s7 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s7
	s8 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s8
	s9 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s9
	fi = 0
	ta = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[31])))
	D = Fn4645(m, ta, b+48, 4, fi, fi)
	a = m.M
	if D == 0 {
		c = 11
		d = 1
		goto a
	}
	d8 = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[30])))
	hQ = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[29])))
	hR = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[28])))
	aP = 11
	hS = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[27])))
	bU = Fn4646(m, D, hS)
	a = m.M
	if bU == 0 {
		s = aP
		t = D
		u = fi
		goto e
	}
	hT = 0
	tb = m.G1
	tc = *(*int32)(unsafe.Add(a, uint32(tb)+uint32(_consts[1])))
	td = m.Env.PyDict_SetItem(m, tc, hS, bU)
	a = m.M
	if td < hT {
		K = aP
		L = D
		N = bU
		O = hT
		goto g
	}
	hU = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < hU {
		goto ar
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = hV
	if hV != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
ar:
	bV = Fn4646(m, D, hR)
	a = m.M
	if bV == 0 {
		i = aP
		j = D
		goto c
	}
	hW = 0
	te = m.G1
	tf = *(*int32)(unsafe.Add(a, uint32(te)+uint32(_consts[1])))
	tg = m.Env.PyDict_SetItem(m, tf, hR, bV)
	a = m.M
	if tg < hW {
		K = aP
		L = D
		N = bV
		O = hW
		goto g
	}
	hX = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < hX {
		goto as
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = hY
	if hY != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
as:
	bW = Fn4646(m, D, hQ)
	a = m.M
	if bW == 0 {
		i = aP
		j = D
		goto c
	}
	hZ = 0
	th = m.G1
	ti = *(*int32)(unsafe.Add(a, uint32(th)+uint32(_consts[1])))
	tj = m.Env.PyDict_SetItem(m, ti, hQ, bW)
	a = m.M
	if tj < hZ {
		K = aP
		L = D
		N = bW
		O = hZ
		goto g
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < h0 {
		goto at
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = h1
	if h1 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
at:
	bX = Fn4646(m, D, hP)
	a = m.M
	if bX == 0 {
		i = aP
		j = D
		goto c
	}
	h2 = 0
	tk = m.G1
	tl = *(*int32)(unsafe.Add(a, uint32(tk)+uint32(_consts[1])))
	tm = m.Env.PyDict_SetItem(m, tl, hP, bX)
	a = m.M
	if tm < h2 {
		k = aP
		l = D
		n = bX
		o = h2
		goto d
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < h3 {
		goto au
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = h4
	if h4 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
au:
	h5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < h5 {
		goto av
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = h6
	if h6 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
av:
	h7 = m.G1
	tn = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = tn
	fj = 0
	to = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[33])))
	bc = Fn4645(m, to, b+48, 1, fj, fj)
	a = m.M
	if bc == 0 {
		c = 13
		d = 1
		goto a
	}
	h8 = 13
	tp = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(tp)+uint32(_consts[32])))
	bY = Fn4646(m, bc, h9)
	a = m.M
	if bY == 0 {
		s = h8
		t = bc
		u = fj
		goto e
	}
	ia = 0
	tq = m.G1
	tr = *(*int32)(unsafe.Add(a, uint32(tq)+uint32(_consts[1])))
	ts = m.Env.PyDict_SetItem(m, tr, h9, bY)
	a = m.M
	if ts < ia {
		k = h8
		l = bc
		n = bY
		o = ia
		goto d
	}
	ib = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < ib {
		goto aw
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = ic
	if ic != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
aw:
	id = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < id {
		goto ax
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = ie
	if ie != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
ax:
	d9 = m.G1
	Ec = *(*int64)(unsafe.Add(a, uint32(d9)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Ec
	tt = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = tt
	tu = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = tu
	fk = 0
	tv = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[37])))
	E = Fn4645(m, tv, b+48, 4, fk, fk)
	a = m.M
	if E == 0 {
		c = 14
		d = 1
		goto a
	}
	ea = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[36])))
	ih = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[35])))
	ii = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[38])))
	aQ = 14
	ij = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[34])))
	bZ = Fn4646(m, E, ij)
	a = m.M
	if bZ == 0 {
		s = aQ
		t = E
		u = fk
		goto e
	}
	ik = 0
	tw = m.G1
	tx = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[1])))
	ty = m.Env.PyDict_SetItem(m, tx, ij, bZ)
	a = m.M
	if ty < ik {
		K = aQ
		L = E
		N = bZ
		O = ik
		goto g
	}
	il = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < il {
		goto ay
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = im
	if im != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
ay:
	b0 = Fn4646(m, E, ii)
	a = m.M
	if b0 == 0 {
		i = aQ
		j = E
		goto c
	}
	in = 0
	tz = m.G1
	tA = *(*int32)(unsafe.Add(a, uint32(tz)+uint32(_consts[1])))
	tB = m.Env.PyDict_SetItem(m, tA, ii, b0)
	a = m.M
	if tB < in {
		K = aQ
		L = E
		N = b0
		O = in
		goto g
	}
	io = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < io {
		goto az
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = ip
	if ip != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
az:
	b1 = Fn4646(m, E, ih)
	a = m.M
	if b1 == 0 {
		i = aQ
		j = E
		goto c
	}
	iq = 0
	tC = m.G1
	tD = *(*int32)(unsafe.Add(a, uint32(tC)+uint32(_consts[1])))
	tE = m.Env.PyDict_SetItem(m, tD, ih, b1)
	a = m.M
	if tE < iq {
		K = aQ
		L = E
		N = b1
		O = iq
		goto g
	}
	ir = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < ir {
		goto aA
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = is
	if is != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
aA:
	b2 = Fn4646(m, E, ig)
	a = m.M
	if b2 == 0 {
		i = aQ
		j = E
		goto c
	}
	it = 0
	tF = m.G1
	tG = *(*int32)(unsafe.Add(a, uint32(tF)+uint32(_consts[1])))
	tH = m.Env.PyDict_SetItem(m, tG, ig, b2)
	a = m.M
	if tH < it {
		k = aQ
		l = E
		n = b2
		o = it
		goto d
	}
	iu = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < iu {
		goto aB
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = iv
	if iv != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
aB:
	iw = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < iw {
		goto aC
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ix
	if ix != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aC:
	iy = m.G1
	tI = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = tI
	fl = 0
	tJ = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[40])))
	bd = Fn4645(m, tJ, b+48, 1, fl, fl)
	a = m.M
	if bd == 0 {
		c = 15
		d = 1
		goto a
	}
	iz = 15
	tK = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(tK)+uint32(_consts[39])))
	b3 = Fn4646(m, bd, iA)
	a = m.M
	if b3 == 0 {
		s = iz
		t = bd
		u = fl
		goto e
	}
	iB = 0
	tL = m.G1
	tM = *(*int32)(unsafe.Add(a, uint32(tL)+uint32(_consts[1])))
	tN = m.Env.PyDict_SetItem(m, tM, iA, b3)
	a = m.M
	if tN < iB {
		k = iz
		l = bd
		n = b3
		o = iB
		goto d
	}
	iC = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < iC {
		goto aD
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = iD
	if iD != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
aD:
	iE = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < iE {
		goto aE
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = iF
	if iF != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aE:
	iG = m.G1
	tO = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = tO
	fm = 0
	tP = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[42])))
	be = Fn4645(m, tP, b+48, 1, fm, fm)
	a = m.M
	if be == 0 {
		c = 16
		d = 1
		goto a
	}
	iH = 16
	tQ = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(tQ)+uint32(_consts[41])))
	b4 = Fn4646(m, be, iI)
	a = m.M
	if b4 == 0 {
		s = iH
		t = be
		u = fm
		goto e
	}
	iJ = 0
	tR = m.G1
	tS = *(*int32)(unsafe.Add(a, uint32(tR)+uint32(_consts[1])))
	tT = m.Env.PyDict_SetItem(m, tS, iI, b4)
	a = m.M
	if tT < iJ {
		k = iH
		l = be
		n = b4
		o = iJ
		goto d
	}
	iK = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < iK {
		goto aF
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = iL
	if iL != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
aF:
	iM = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < iM {
		goto aG
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = iN
	if iN != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aG:
	iO = m.G1
	tU = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = tU
	fn = 0
	tV = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[44])))
	bf = Fn4645(m, tV, b+48, 1, fn, fn)
	a = m.M
	if bf == 0 {
		c = 18
		d = 1
		goto a
	}
	iP = 18
	tW = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(tW)+uint32(_consts[43])))
	b5 = Fn4646(m, bf, iQ)
	a = m.M
	if b5 == 0 {
		s = iP
		t = bf
		u = fn
		goto e
	}
	iR = 0
	tX = m.G1
	tY = *(*int32)(unsafe.Add(a, uint32(tX)+uint32(_consts[1])))
	tZ = m.Env.PyDict_SetItem(m, tY, iQ, b5)
	a = m.M
	if tZ < iR {
		k = iP
		l = bf
		n = b5
		o = iR
		goto d
	}
	iS = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < iS {
		goto aH
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = iT
	if iT != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
aH:
	iU = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < iU {
		goto aI
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = iV
	if iV != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aI:
	iW = m.G1
	t0 = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t0
	fo = 0
	t1 = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[46])))
	bg = Fn4645(m, t1, b+48, 1, fo, fo)
	a = m.M
	if bg == 0 {
		c = 19
		d = 1
		goto a
	}
	iX = 19
	t2 = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(t2)+uint32(_consts[45])))
	b6 = Fn4646(m, bg, iY)
	a = m.M
	if b6 == 0 {
		s = iX
		t = bg
		u = fo
		goto e
	}
	iZ = 0
	t3 = m.G1
	t4 = *(*int32)(unsafe.Add(a, uint32(t3)+uint32(_consts[1])))
	t5 = m.Env.PyDict_SetItem(m, t4, iY, b6)
	a = m.M
	if t5 < iZ {
		k = iX
		l = bg
		n = b6
		o = iZ
		goto d
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < i0 {
		goto aJ
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = i1
	if i1 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
aJ:
	i2 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < i2 {
		goto aK
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = i3
	if i3 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
aK:
	fp = m.G1
	t6 = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t6
	t7 = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[48])))
	t8 = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[49])))
	bh = Fn4645(m, t7, b+48, 1, t8, 2)
	a = m.M
	if bh == 0 {
		c = 21
		d = 1
		goto a
	}
	i4 = 21
	t9 = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(t9)+uint32(_consts[47])))
	b7 = Fn4646(m, bh, i5)
	a = m.M
	if b7 == 0 {
		i = i4
		j = bh
		goto c
	}
	i6 = 0
	ua = m.G1
	ub = *(*int32)(unsafe.Add(a, uint32(ua)+uint32(_consts[1])))
	uc = m.Env.PyDict_SetItem(m, ub, i5, b7)
	a = m.M
	if uc < i6 {
		k = i4
		l = bh
		n = b7
		o = i6
		goto d
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < i7 {
		goto aL
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = i8
	if i8 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
aL:
	i9 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < i9 {
		goto aM
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = ja
	if ja != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
aM:
	eb = m.G1
	ud = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ud
	ue = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ue
	uf = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[52])))
	ug = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[53])))
	ai = Fn4645(m, uf, b+48, 2, ug, 1)
	a = m.M
	if ai == 0 {
		c = 22
		d = 1
		goto a
	}
	jb = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[51])))
	ec = 22
	jd = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[50])))
	b8 = Fn4646(m, ai, jd)
	a = m.M
	if b8 == 0 {
		i = ec
		j = ai
		goto c
	}
	je = 0
	uh = m.G1
	ui = *(*int32)(unsafe.Add(a, uint32(uh)+uint32(_consts[1])))
	uj = m.Env.PyDict_SetItem(m, ui, jd, b8)
	a = m.M
	if uj < je {
		K = ec
		L = ai
		N = b8
		O = je
		goto g
	}
	jf = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < jf {
		goto aN
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = jg
	if jg != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
aN:
	b9 = Fn4646(m, ai, jc)
	a = m.M
	if b9 == 0 {
		i = ec
		j = ai
		goto c
	}
	jh = 0
	uk = m.G1
	ul = *(*int32)(unsafe.Add(a, uint32(uk)+uint32(_consts[1])))
	um = m.Env.PyDict_SetItem(m, ul, jc, b9)
	a = m.M
	if um < jh {
		k = ec
		l = ai
		n = b9
		o = jh
		goto d
	}
	ji = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < ji {
		goto aO
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = jj
	if jj != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
aO:
	jk = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < jk {
		goto aP
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = jl
	if jl != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aP:
	fq = m.G1
	un = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = un
	uo = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[55])))
	jm = 1
	up = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[56])))
	bi = Fn4645(m, uo, b+48, jm, up, jm)
	a = m.M
	if bi == 0 {
		c = 23
		d = 1
		goto a
	}
	jn = 23
	uq = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(uq)+uint32(_consts[54])))
	ca = Fn4646(m, bi, jo)
	a = m.M
	if ca == 0 {
		i = jn
		j = bi
		goto c
	}
	jp = 0
	ur = m.G1
	us = *(*int32)(unsafe.Add(a, uint32(ur)+uint32(_consts[1])))
	ut = m.Env.PyDict_SetItem(m, us, jo, ca)
	a = m.M
	if ut < jp {
		k = jn
		l = bi
		n = ca
		o = jp
		goto d
	}
	jq = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < jq {
		goto aQ
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = jr
	if jr != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
aQ:
	js = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < js {
		goto aR
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = jt
	if jt != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
aR:
	fr = m.G1
	uu = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = uu
	uv = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[58])))
	ju = 1
	uw = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[59])))
	bj = Fn4645(m, uv, b+48, ju, uw, ju)
	a = m.M
	if bj == 0 {
		c = 24
		d = 1
		goto a
	}
	jv = 24
	ux = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(ux)+uint32(_consts[57])))
	cb = Fn4646(m, bj, jw)
	a = m.M
	if cb == 0 {
		i = jv
		j = bj
		goto c
	}
	jx = 0
	uy = m.G1
	uz = *(*int32)(unsafe.Add(a, uint32(uy)+uint32(_consts[1])))
	uA = m.Env.PyDict_SetItem(m, uz, jw, cb)
	a = m.M
	if uA < jx {
		k = jv
		l = bj
		n = cb
		o = jx
		goto d
	}
	jy = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < jy {
		goto aS
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = jz
	if jz != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
aS:
	jA = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < jA {
		goto aT
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = jB
	if jB != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aT:
	fs = m.G1
	Ed = *(*int64)(unsafe.Add(a, uint32(fs)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Ed
	uB = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[61])))
	uC = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[62])))
	aj = Fn4645(m, uB, b+48, 2, uC, 1)
	a = m.M
	if aj == 0 {
		c = 25
		d = 1
		goto a
	}
	jC = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[63])))
	ed = 25
	jE = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[60])))
	cc = Fn4646(m, aj, jE)
	a = m.M
	if cc == 0 {
		i = ed
		j = aj
		goto c
	}
	jF = 0
	uD = m.G1
	uE = *(*int32)(unsafe.Add(a, uint32(uD)+uint32(_consts[1])))
	uF = m.Env.PyDict_SetItem(m, uE, jE, cc)
	a = m.M
	if uF < jF {
		K = ed
		L = aj
		N = cc
		O = jF
		goto g
	}
	jG = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < jG {
		goto aU
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = jH
	if jH != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
aU:
	cd = Fn4646(m, aj, jD)
	a = m.M
	if cd == 0 {
		i = ed
		j = aj
		goto c
	}
	jI = 0
	uG = m.G1
	uH = *(*int32)(unsafe.Add(a, uint32(uG)+uint32(_consts[1])))
	uI = m.Env.PyDict_SetItem(m, uH, jD, cd)
	a = m.M
	if uI < jI {
		k = ed
		l = aj
		n = cd
		o = jI
		goto d
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < jJ {
		goto aV
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = jK
	if jK != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
aV:
	jL = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < jL {
		goto aW
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = jM
	if jM != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aW:
	ft = m.G1
	uJ = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = uJ
	uK = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[65])))
	jN = 1
	uL = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[66])))
	bk = Fn4645(m, uK, b+48, jN, uL, jN)
	a = m.M
	if bk == 0 {
		c = 26
		d = 1
		goto a
	}
	jO = 26
	uM = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(uM)+uint32(_consts[64])))
	ce = Fn4646(m, bk, jP)
	a = m.M
	if ce == 0 {
		i = jO
		j = bk
		goto c
	}
	jQ = 0
	uN = m.G1
	uO = *(*int32)(unsafe.Add(a, uint32(uN)+uint32(_consts[1])))
	uP = m.Env.PyDict_SetItem(m, uO, jP, ce)
	a = m.M
	if uP < jQ {
		k = jO
		l = bk
		n = ce
		o = jQ
		goto d
	}
	jR = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < jR {
		goto aX
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = jS
	if jS != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
aX:
	jT = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < jT {
		goto aY
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = jU
	if jU != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
aY:
	fu = m.G1
	uQ = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = uQ
	uR = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[68])))
	jV = 1
	uS = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[69])))
	bl = Fn4645(m, uR, b+48, jV, uS, jV)
	a = m.M
	if bl == 0 {
		c = 27
		d = 1
		goto a
	}
	jW = 27
	uT = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(uT)+uint32(_consts[67])))
	cf = Fn4646(m, bl, jX)
	a = m.M
	if cf == 0 {
		i = jW
		j = bl
		goto c
	}
	jY = 0
	uU = m.G1
	uV = *(*int32)(unsafe.Add(a, uint32(uU)+uint32(_consts[1])))
	uW = m.Env.PyDict_SetItem(m, uV, jX, cf)
	a = m.M
	if uW < jY {
		k = jW
		l = bl
		n = cf
		o = jY
		goto d
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < jZ {
		goto aZ
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = j0
	if j0 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
aZ:
	j1 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < j1 {
		goto a0
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = j2
	if j2 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
a0:
	cG = m.G1
	uX = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = uX
	uY = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = uY
	uZ = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = uZ
	u0 = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[73])))
	u1 = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[74])))
	Q = Fn4645(m, u0, b+48, 3, u1, 1)
	a = m.M
	if Q == 0 {
		c = 28
		d = 1
		goto a
	}
	fv = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[72])))
	j4 = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[71])))
	cg = 28
	j5 = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[70])))
	ch = Fn4646(m, Q, j5)
	a = m.M
	if ch == 0 {
		i = cg
		j = Q
		goto c
	}
	j6 = 0
	u2 = m.G1
	u3 = *(*int32)(unsafe.Add(a, uint32(u2)+uint32(_consts[1])))
	u4 = m.Env.PyDict_SetItem(m, u3, j5, ch)
	a = m.M
	if u4 < j6 {
		K = cg
		L = Q
		N = ch
		O = j6
		goto g
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < j7 {
		goto a1
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = j8
	if j8 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
a1:
	ci = Fn4646(m, Q, j4)
	a = m.M
	if ci == 0 {
		i = cg
		j = Q
		goto c
	}
	j9 = 0
	u5 = m.G1
	u6 = *(*int32)(unsafe.Add(a, uint32(u5)+uint32(_consts[1])))
	u7 = m.Env.PyDict_SetItem(m, u6, j4, ci)
	a = m.M
	if u7 < j9 {
		K = cg
		L = Q
		N = ci
		O = j9
		goto g
	}
	ka = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < ka {
		goto a2
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = kb
	if kb != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
a2:
	cj = Fn4646(m, Q, j3)
	a = m.M
	if cj == 0 {
		i = cg
		j = Q
		goto c
	}
	kc = 0
	u8 = m.G1
	u9 = *(*int32)(unsafe.Add(a, uint32(u8)+uint32(_consts[1])))
	va = m.Env.PyDict_SetItem(m, u9, j3, cj)
	a = m.M
	if va < kc {
		k = cg
		l = Q
		n = cj
		o = kc
		goto d
	}
	kd = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < kd {
		goto a3
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = ke
	if ke != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
a3:
	kf = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < kf {
		goto a4
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = kg
	if kg != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
a4:
	vb = m.G1
	vc = *(*int32)(unsafe.Add(a, uint32(vb)+uint32(_consts[27])))
	ak = Fn4647(m, vc)
	a = m.M
	if ak == 0 {
		c = 30
		d = 1
		goto a
	}
	vd = m.G22
	if ak == vd {
		goto a5
	}
	ve = m.G21
	if ak == ve {
		goto a5
	}
	vf = m.G5
	if ak != vf {
		goto cS
	}
a5:
	vg = m.G22
	kj = base.B2i32(ak == vg)
cT:
	kk = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < kk {
		goto a6
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = kl
	if kl != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
a6:
	if kj == 0 {
		goto v
	}
	km = m.G1
	vh = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vh
	fw = 0
	vi = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[76])))
	bm = Fn4645(m, vi, b+48, 1, fw, fw)
	a = m.M
	if bm != 0 {
		goto cU
	}
	c = 31
	d = 1
	goto a
cS:
	kh = 0
	ki = m.Env.PyObject_IsTrue(m, ak)
	a = m.M
	if kh <= ki {
		kj = ki
		goto cT
	}
	a6 = 30
	a7 = ak
	a8 = kh
	goto n
v:
	vV = m.G1
	vW = *(*int32)(unsafe.Add(a, uint32(vV)+uint32(_consts[67])))
	cr = Fn4647(m, vW)
	a = m.M
	if cr != 0 {
		goto cV
	}
	c = 39
	d = 1
	goto a
cU:
	kn = 31
	vj = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(vj)+uint32(_consts[75])))
	ck = Fn4646(m, bm, ko)
	a = m.M
	if ck == 0 {
		s = kn
		t = bm
		u = fw
		goto e
	}
	kp = 0
	vk = m.G1
	vl = *(*int32)(unsafe.Add(a, uint32(vk)+uint32(_consts[1])))
	vm = m.Env.PyDict_SetItem(m, vl, ko, ck)
	a = m.M
	if vm < kp {
		k = kn
		l = bm
		n = ck
		o = kp
		goto d
	}
	kq = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < kq {
		goto a7
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = kr
	if kr != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
a7:
	ks = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < ks {
		goto a8
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = kt
	if kt != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
a8:
	ee = m.G1
	vn = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vn
	vo = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = vo
	vp = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[79])))
	ku = 2
	vq = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[80])))
	al = Fn4645(m, vp, b+48, ku, vq, ku)
	a = m.M
	if al == 0 {
		c = 33
		d = 1
		goto a
	}
	kv = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[78])))
	ef = 33
	kx = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[77])))
	cl = Fn4646(m, al, kx)
	a = m.M
	if cl == 0 {
		i = ef
		j = al
		goto c
	}
	ky = 0
	vr = m.G1
	vs = *(*int32)(unsafe.Add(a, uint32(vr)+uint32(_consts[1])))
	vt = m.Env.PyDict_SetItem(m, vs, kx, cl)
	a = m.M
	if vt < ky {
		K = ef
		L = al
		N = cl
		O = ky
		goto g
	}
	kz = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < kz {
		goto a9
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = kA
	if kA != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
a9:
	cm = Fn4646(m, al, kw)
	a = m.M
	if cm == 0 {
		i = ef
		j = al
		goto c
	}
	kB = 0
	vu = m.G1
	vv = *(*int32)(unsafe.Add(a, uint32(vu)+uint32(_consts[1])))
	vw = m.Env.PyDict_SetItem(m, vv, kw, cm)
	a = m.M
	if vw < kB {
		k = ef
		l = al
		n = cm
		o = kB
		goto d
	}
	kC = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < kC {
		goto ba
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = kD
	if kD != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
ba:
	kE = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < kE {
		goto bb
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = kF
	if kF != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
bb:
	fx = m.G1
	vx = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vx
	vy = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[82])))
	vz = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[83])))
	bn = Fn4645(m, vy, b+48, 1, vz, 2)
	a = m.M
	if bn == 0 {
		c = 34
		d = 1
		goto a
	}
	kG = 34
	vA = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(vA)+uint32(_consts[81])))
	cn = Fn4646(m, bn, kH)
	a = m.M
	if cn == 0 {
		i = kG
		j = bn
		goto c
	}
	kI = 0
	vB = m.G1
	vC = *(*int32)(unsafe.Add(a, uint32(vB)+uint32(_consts[1])))
	vD = m.Env.PyDict_SetItem(m, vC, kH, cn)
	a = m.M
	if vD < kI {
		k = kG
		l = bn
		n = cn
		o = kI
		goto d
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < kJ {
		goto bc
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = kK
	if kK != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
bc:
	kL = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < kL {
		goto bd
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = kM
	if kM != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bd:
	eg = m.G1
	vE = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vE
	vF = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = vF
	vG = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[86])))
	vH = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[87])))
	am = Fn4645(m, vG, b+48, 2, vH, 1)
	a = m.M
	if am == 0 {
		c = 35
		d = 1
		goto a
	}
	kN = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[85])))
	eh = 35
	kP = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[84])))
	co = Fn4646(m, am, kP)
	a = m.M
	if co == 0 {
		i = eh
		j = am
		goto c
	}
	kQ = 0
	vI = m.G1
	vJ = *(*int32)(unsafe.Add(a, uint32(vI)+uint32(_consts[1])))
	vK = m.Env.PyDict_SetItem(m, vJ, kP, co)
	a = m.M
	if vK < kQ {
		K = eh
		L = am
		N = co
		O = kQ
		goto g
	}
	kR = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < kR {
		goto be
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = kS
	if kS != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
be:
	cp = Fn4646(m, am, kO)
	a = m.M
	if cp == 0 {
		i = eh
		j = am
		goto c
	}
	kT = 0
	vL = m.G1
	vM = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[1])))
	vN = m.Env.PyDict_SetItem(m, vM, kO, cp)
	a = m.M
	if vN < kT {
		k = eh
		l = am
		n = cp
		o = kT
		goto d
	}
	kU = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < kU {
		goto bf
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = kV
	if kV != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
bf:
	kW = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < kW {
		goto bg
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = kX
	if kX != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bg:
	fy = m.G1
	vO = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vO
	vP = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[89])))
	kY = 1
	vQ = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[90])))
	bo = Fn4645(m, vP, b+48, kY, vQ, kY)
	a = m.M
	if bo == 0 {
		c = 36
		d = 1
		goto a
	}
	kZ = 36
	vR = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(vR)+uint32(_consts[88])))
	cq = Fn4646(m, bo, k0)
	a = m.M
	if cq == 0 {
		i = kZ
		j = bo
		goto c
	}
	k1 = 0
	vS = m.G1
	vT = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[1])))
	vU = m.Env.PyDict_SetItem(m, vT, k0, cq)
	a = m.M
	if vU < k1 {
		k = kZ
		l = bo
		n = cq
		o = k1
		goto d
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < k2 {
		goto bh
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = k3
	if k3 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
bh:
	k4 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < k4 {
		goto v
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = k5
	if k5 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	goto v
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cr
	fz = 0
	k6 = 39
	z = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if z == fz {
		s = k6
		t = cr
		u = fz
		goto e
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < k7 {
		goto bi
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = k8
	if k8 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
bi:
	k9 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < k9 {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = k9 + 1
cW:
	H = Fn4648(m, z)
	a = m.M
	if H == 0 {
		ei = 0
		aH = k6
		av = z
		aI = ei
		aJ = z
		aK = ei
		aL = ei
		aM = fz
		aN = ei
		goto o
	}
	la = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < la {
		goto bj
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = lb
	if lb != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bj:
	aa = Fn4649(m, H)
	a = m.M
	if aa != 0 {
		goto cX
	}
	bD = 39
	bE = H
	bF = z
	bG = 0
s:
	f3 = bD
	f4 = bE
	f5 = bF
	f6 = bG
	f7 = 0
bk:
	f8 = 0
	eA = f3
	eB = f4
	eC = f5
	eD = f6
	eE = f8
	eF = f8
	eG = f8
	eH = f7
	goto cP
bl:
	qN = 0
	aH = qH
	av = qI
	aI = qJ
	aJ = qN
	aK = qK
	aL = qL
	aM = qM
	aN = qN
	goto o
t:
	qH = dl
	qI = dm
	qJ = dn
	qK = do
	qL = dp
	qM = 0
	goto bl
bm:
	qG = 0
	dx = qB
	dy = qC
	dz = qG
	dA = qD
	dB = qE
	dC = qF
	dD = qG
	goto ac
E:
	qA = 0
	qB = ga
	qC = gb
	qD = gc
	qE = qA
	qF = qA
	goto bm
bn:
	ga = 46
	gb = v
	gc = qz
	goto E
w:
	qy = 0
	aH = eu
	av = ev
	aI = ew
	aJ = qy
	aK = qy
	aL = ex
	aM = ey
	aN = ez
	goto o
u:
	qx = 0
	eu = dh
	ev = di
	ew = dj
	ex = qx
	ey = qx
	ez = dk
	goto w
bo:
	eu = qs
	ev = qt
	ew = qu
	ex = qv
	ey = qw
	ez = 0
	goto w
j:
	qs = ar
	qt = as
	qu = at
	qv = 0
	qw = au
	goto bo
F:
	qr = 0
	qB = 83
	qC = ax
	qD = qr
	qE = qr
	qF = f9
	goto bm
bp:
	c = 95
	d = 1
	goto a
cX:
	ej = 39
	fA = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[91])))
	vX = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[92])))
	vY = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[93])))
	R = Fn4650(m, aa, H, lc, lc, vX, vY)
	a = m.M
	if R == 0 {
		ek = 0
		aH = ej
		av = aa
		aI = H
		aJ = z
		aK = ek
		aL = ek
		aM = ek
		aN = ek
		goto o
	}
	if H == z {
		goto cY
	}
	ld = 0
	vZ = m.G1
	v0 = m.Env.PyDict_SetItemString(m, R, vZ+95045, z)
	a = m.M
	if !(ld <= v0) {
		le = 0
		aH = ej
		av = aa
		aI = H
		aJ = z
		aK = R
		aL = le
		aM = ld
		aN = le
		goto o
	}
cY:
	lf = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < lf {
		goto bq
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = lg
	if lg != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bq:
	v1 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	v2 = m.G9
	lh = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[4])))
	lj = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[94])))
	if v1 != v2 {
		goto cZ
	}
	v3 = m.Env.PyDict_SetItem(m, R, lj, li)
	a = m.M
	lk = v3
c0:
	fB = 0
	if fB <= lk {
		goto c1
	}
	dl = 42
	dm = aa
	dn = H
	do = R
	dp = fB
	goto t
cZ:
	v4 = m.Env.PyObject_SetItem(m, R, lj, li)
	a = m.M
	lk = v4
	goto c0
c1:
	v5 = m.G1
	v6 = *(*int32)(unsafe.Add(a, uint32(v5)+uint32(_consts[91])))
	bp = Fn4651(m, aa, v6, H, R)
	a = m.M
	if bp == 0 {
		dl = ej
		dm = aa
		dn = H
		do = R
		dp = fB
		goto t
	}
	v7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bp)
	a = m.M
	ll = 0
	lm = m.G1
	v8 = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[1])))
	v9 = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[91])))
	wa = m.Env.PyDict_SetItem(m, v8, v9, bp)
	a = m.M
	if !(ll <= wa) {
		ln = 0
		aH = ej
		av = aa
		aI = H
		aJ = bp
		aK = R
		aL = ln
		aM = ln
		aN = ll
		goto o
	}
	lo = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < lo {
		goto br
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = lp
	if lp != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
br:
	lq = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < lq {
		goto bs
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = lr
	if lr != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bs:
	ls = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ls {
		goto bt
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = lt
	if lt != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bt:
	lu = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < lu {
		goto bu
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = lv
	if lv != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bu:
	fC = 0
	fD = m.G1
	wb = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[4])))
	lw = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[95])))
	wc = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[92])))
	v = Fn4650(m, fC, wb, lw, lw, wc, fC)
	a = m.M
	if v == 0 {
		c = 46
		d = 1
		goto a
	}
	ab = m.Env.PyDict_New(m)
	a = m.M
	if ab == 0 {
		qz = fC
		goto bn
	}
	lx = 0
	fE = 46
	ly = m.G1
	wd = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[96])))
	we = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[97])))
	wf = m.Env.PyDict_SetItem(m, ab, wd, we)
	a = m.M
	if wf < lx {
		ar = fE
		as = ab
		at = v
		au = lx
		goto j
	}
	lz = 0
	lA = m.G1
	wg = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[98])))
	wh = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[99])))
	wi = m.Env.PyDict_SetItem(m, ab, wg, wh)
	a = m.M
	if wi < lz {
		ar = fE
		as = ab
		at = v
		au = lz
		goto j
	}
	wj = *(*int32)(unsafe.Add(a, uint32(v)+4))
	wk = m.G9
	wl = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(wl)+uint32(_consts[100])))
	if wj != wk {
		goto c2
	}
	wm = m.Env.PyDict_SetItem(m, v, lB, ab)
	a = m.M
	lC = wm
c3:
	lD = 0
	if lC < lD {
		dh = fE
		di = ab
		dj = v
		dk = lD
		goto u
	}
	lE = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < lE {
		goto bv
	}
	lF = lE + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = lF
	if lF != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bv:
	lG = m.G1
	wo = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[4])))
	wp = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[95])))
	wq = m.G8
	Z = Fn4651(m, wq, wp, wo, v)
	a = m.M
	if Z != 0 {
		goto c4
	}
	qz = 0
	goto bn
c2:
	wn = m.Env.PyObject_SetItem(m, v, lB, ab)
	a = m.M
	lC = wn
	goto c3
c4:
	wr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Z)
	a = m.M
	fF = 0
	cH = 45
	ws = m.G1
	wt = *(*int32)(unsafe.Add(a, uint32(ws)+uint32(_consts[15])))
	aR = Fn4647(m, wt)
	a = m.M
	if aR == fF {
		dh = cH
		di = Z
		dj = v
		dk = fF
		goto u
	}
	wu = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(wu)+uint32(_consts[101])))
	wv = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	lI = *(*int32)(unsafe.Add(a, uint32(wv)+72))
	if lI == 0 {
		goto c5
	}
	ww = m.T0[lI].(func(*base.Module, int32, int32) int32)(m, aR, lH)
	a = m.M
	bq = ww
c6:
	if bq != 0 {
		goto c7
	}
	eu = cH
	ev = Z
	ew = v
	ex = 0
	ey = aR
	ez = fF
	goto w
c5:
	wx = m.Env.PyObject_GetAttr(m, aR, lH)
	a = m.M
	bq = wx
	goto c6
c7:
	lJ = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < lJ {
		goto bw
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = lK
	if lK != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bw:
	lL = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = lL
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lL
	fG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fG
	wy = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(wy)+uint32(_consts[102])))
	if br == 0 {
		qs = cH
		qt = Z
		qu = v
		qv = bq
		qw = fG
		goto bo
	}
	lM = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < lM {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = lM + 1
c8:
	cI = m.Env.PyObject_Vectorcall(m, bq, b+52, int32(-2147483648), br)
	a = m.M
	lN = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < lN {
		goto bx
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = lO
	if lO != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
bx:
	lP = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < lP {
		goto by
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = lQ
	if lQ != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
by:
	if cI == 0 {
		ar = cH
		as = Z
		at = v
		au = fG
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Z
	lR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lR
	cs = Fn4652(m, cI, b+52, -2147483647)
	a = m.M
	lS = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < lS {
		goto bz
	}
	lT = lS + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = lT
	if lT != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
bz:
	if cs == 0 {
		dh = cH
		di = Z
		dj = v
		dk = lR
		goto u
	}
	lU = 0
	lV = m.G1
	wz = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[1])))
	wA = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[95])))
	wB = m.Env.PyDict_SetItem(m, wz, wA, cs)
	a = m.M
	if !(lU <= wB) {
		dl = 46
		dm = Z
		dn = v
		do = cs
		dp = lU
		goto t
	}
	lW = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < lW {
		goto bA
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = lX
	if lX != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
bA:
	lY = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < lY {
		goto bB
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = lZ
	if lZ != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bB:
	l1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < l1 {
		goto bC
	}
	l2 = l1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = l2
	if l2 != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bC:
	l3 = 0
	el = m.G1
	wC = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[4])))
	l4 = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[103])))
	wD = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[92])))
	wE = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[104])))
	p = Fn4650(m, l3, wC, l4, l4, wD, wE)
	a = m.M
	if p == 0 {
		c = 52
		d = 1
		goto a
	}
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		ga = 52
		gb = p
		gc = l3
		goto E
	}
	l5 = 0
	aS = 52
	l6 = m.G1
	wF = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[105])))
	wG = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[106])))
	wH = m.Env.PyDict_SetItem(m, q, wF, wG)
	a = m.M
	if wH < l5 {
		ar = aS
		as = q
		at = p
		au = l5
		goto j
	}
	l7 = 0
	l8 = m.G1
	wI = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[107])))
	wJ = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[108])))
	wK = m.Env.PyDict_SetItem(m, q, wI, wJ)
	a = m.M
	if wK < l7 {
		ar = aS
		as = q
		at = p
		au = l7
		goto j
	}
	l9 = 0
	ma = m.G1
	wL = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[109])))
	wM = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[110])))
	wN = m.Env.PyDict_SetItem(m, q, wL, wM)
	a = m.M
	if wN < l9 {
		ar = aS
		as = q
		at = p
		au = l9
		goto j
	}
	mb = 0
	mc = m.G1
	wO = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[111])))
	wP = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[112])))
	wQ = m.Env.PyDict_SetItem(m, q, wO, wP)
	a = m.M
	if wQ < mb {
		ar = aS
		as = q
		at = p
		au = mb
		goto j
	}
	md = 0
	me = m.G1
	wR = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[113])))
	wS = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[112])))
	wT = m.Env.PyDict_SetItem(m, q, wR, wS)
	a = m.M
	if wT < md {
		ar = aS
		as = q
		at = p
		au = md
		goto j
	}
	mf = 0
	mg = m.G1
	wU = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[114])))
	wV = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[108])))
	wW = m.Env.PyDict_SetItem(m, q, wU, wV)
	a = m.M
	if wW < mf {
		ar = aS
		as = q
		at = p
		au = mf
		goto j
	}
	mh = 0
	mi = m.G1
	wX = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[115])))
	wY = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[99])))
	wZ = m.Env.PyDict_SetItem(m, q, wX, wY)
	a = m.M
	if wZ < mh {
		ar = aS
		as = q
		at = p
		au = mh
		goto j
	}
	w0 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	w1 = m.G9
	w2 = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(w2)+uint32(_consts[100])))
	if w0 != w1 {
		goto c9
	}
	w3 = m.Env.PyDict_SetItem(m, p, mj, q)
	a = m.M
	mk = w3
da:
	ml = 0
	if mk < ml {
		dh = aS
		di = q
		dj = p
		dk = ml
		goto u
	}
	mm = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < mm {
		goto bD
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = mn
	if mn != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bD:
	mo = m.G1
	w5 = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[4])))
	w6 = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[103])))
	w7 = m.G8
	ac = Fn4651(m, w7, w6, w5, p)
	a = m.M
	if ac != 0 {
		goto db
	}
	ga = 52
	gb = p
	gc = 0
	goto E
c9:
	w4 = m.Env.PyObject_SetItem(m, p, mj, q)
	a = m.M
	mk = w4
	goto da
db:
	w8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	mp = 0
	em = 51
	w9 = m.G1
	xa = *(*int32)(unsafe.Add(a, uint32(w9)+uint32(_consts[15])))
	aT = Fn4647(m, xa)
	a = m.M
	if aT == 0 {
		dl = em
		dm = ac
		dn = p
		do = mp
		dp = 0
		goto t
	}
	xb = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(xb)+uint32(_consts[101])))
	xc = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	mr = *(*int32)(unsafe.Add(a, uint32(xc)+72))
	if mr == 0 {
		goto dc
	}
	xd = m.T0[mr].(func(*base.Module, int32, int32) int32)(m, aT, mq)
	a = m.M
	bs = xd
dd:
	if bs != 0 {
		goto de
	}
	qH = em
	qI = ac
	qJ = p
	qK = mp
	qL = 0
	qM = aT
	goto bl
dc:
	xe = m.Env.PyObject_GetAttr(m, aT, mq)
	a = m.M
	bs = xe
	goto dd
de:
	ms = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ms {
		goto bE
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = mt
	if mt != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bE:
	mu = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mu
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mu
	fH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fH
	xf = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(xf)+uint32(_consts[102])))
	if bt == fH {
		mA = bs
		goto df
	}
	mv = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < mv {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = mv + 1
dg:
	cJ = m.Env.PyObject_Vectorcall(m, bs, b+52, int32(-2147483648), bt)
	a = m.M
	mw = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < mw {
		goto bF
	}
	mx = mw + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = mx
	if mx != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
bF:
	my = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < my {
		goto bG
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = mz
	if mz != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
bG:
	if cJ != 0 {
		goto dh
	}
	mA = 0
df:
	eu = em
	ev = ac
	ew = p
	ex = fH
	ey = 0
	ez = mA
	goto w
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ac
	mB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mB
	ct = Fn4652(m, cJ, b+52, -2147483647)
	a = m.M
	mC = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < mC {
		goto bH
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = mD
	if mD != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
bH:
	if ct == 0 {
		dh = em
		di = ac
		dj = p
		dk = mB
		goto u
	}
	mE = 0
	mF = m.G1
	xg = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[1])))
	xh = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[103])))
	xi = m.Env.PyDict_SetItem(m, xg, xh, ct)
	a = m.M
	if !(mE <= xi) {
		dl = 52
		dm = ac
		dn = p
		do = ct
		dp = mE
		goto t
	}
	mG = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < mG {
		goto bI
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = mH
	if mH != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
bI:
	mI = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < mI {
		goto bJ
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = mJ
	if mJ != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bJ:
	mK = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < mK {
		goto bK
	}
	mL = mK + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = mL
	if mL != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bK:
	ax = m.Env.PyDict_New(m)
	a = m.M
	if ax == 0 {
		c = 83
		d = 1
		goto a
	}
	mM = 0
	mN = m.G1
	xj = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[116])))
	xk = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[28])))
	xl = m.Env.PyDict_SetItem(m, ax, xj, xk)
	a = m.M
	if xl < mM {
		f9 = mM
		goto F
	}
	fI = 0
	mO = m.G1
	xm = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[117])))
	xn = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[75])))
	xo = m.Env.PyDict_SetItem(m, ax, xm, xn)
	a = m.M
	if xo < fI {
		f9 = fI
		goto F
	}
	cK = m.G1
	xp = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[118])))
	xq = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[92])))
	xr = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[1])))
	xs = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[119])))
	aU = Fn4653(m, cK+795536, xp, xq, xr, xs)
	a = m.M
	if aU == 0 {
		f9 = fI
		goto F
	}
	xt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aU)+76)) = ax
	cL = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cL {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = cL + 1
	if cL == 1073741823 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = cL
	if cL != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
G:
	mP = 0
	mQ = m.G1
	xu = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[1])))
	xv = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[118])))
	xw = m.Env.PyDict_SetItem(m, xu, xv, aU)
	a = m.M
	if !(mP <= xw) {
		a6 = 83
		a7 = aU
		a8 = mP
		goto n
	}
	mR = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < mR {
		goto bL
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = mS
	if mS != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bL:
	xx = m.G1
	xy = *(*int32)(unsafe.Add(a, uint32(xx)+uint32(_consts[20])))
	aV = Fn4647(m, xy)
	a = m.M
	if aV == 0 {
		goto bp
	}
	ay = m.Env.PyDict_New(m)
	a = m.M
	if ay != 0 {
		goto di
	}
	e = 95
	f = aV
	g = 0
b:
	f2 = 0
	eI = e
	eJ = f
	eK = f2
	eL = f2
	eM = f2
	eN = g
	goto cQ
di:
	fJ = 0
	mT = 95
	mU = m.G1
	xz = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[117])))
	xA = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[120])))
	xB = m.Env.PyDict_SetItem(m, ay, xz, xA)
	a = m.M
	if xB < fJ {
		bD = mT
		bE = fJ
		bF = ay
		bG = aV
		goto s
	}
	cM = m.G1
	xC = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[121])))
	xD = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[92])))
	xE = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[1])))
	xF = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[122])))
	bu = Fn4653(m, cM+795552, xC, xD, xE, xF)
	a = m.M
	if bu == 0 {
		bD = mT
		bE = fJ
		bF = ay
		bG = aV
		goto s
	}
	xG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bu)+76)) = ay
	cN = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cN {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = cN + 1
	if cN == 1073741823 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = cN
	if cN != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bu
	cu = Fn4652(m, aV, b+52, -2147483647)
	a = m.M
	mV = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < mV {
		goto bM
	}
	mW = mV + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = mW
	if mW != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
bM:
	mX = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < mX {
		goto bN
	}
	mY = mX + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = mY
	if mY != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bN:
	if cu == 0 {
		goto bp
	}
	mZ = 0
	m0 = m.G1
	xH = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[1])))
	xI = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[121])))
	xJ = m.Env.PyDict_SetItem(m, xH, xI, cu)
	a = m.M
	if !(mZ <= xJ) {
		a6 = 95
		a7 = cu
		a8 = mZ
		goto n
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < m1 {
		goto bO
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = m2
	if m2 != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
bO:
	A = m.Env.PyDict_New(m)
	a = m.M
	if A == 0 {
		c = 109
		d = 1
		goto a
	}
	m3 = 0
	cv = 109
	m4 = m.G1
	xK = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[123])))
	xL = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[124])))
	xM = m.Env.PyDict_SetItem(m, A, xK, xL)
	a = m.M
	if xM < m3 {
		s = cv
		t = A
		u = m3
		goto e
	}
	m5 = 0
	m6 = m.G1
	xN = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[125])))
	xO = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[126])))
	xP = m.Env.PyDict_SetItem(m, A, xN, xO)
	a = m.M
	if xP < m5 {
		s = cv
		t = A
		u = m5
		goto e
	}
	m7 = 0
	m8 = m.G1
	xQ = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[127])))
	xR = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[110])))
	xS = m.Env.PyDict_SetItem(m, A, xQ, xR)
	a = m.M
	if xS < m7 {
		s = cv
		t = A
		u = m7
		goto e
	}
	m9 = 0
	na = m.G1
	xT = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[128])))
	xU = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[126])))
	xV = m.Env.PyDict_SetItem(m, A, xT, xU)
	a = m.M
	if xV < m9 {
		s = cv
		t = A
		u = m9
		goto e
	}
	fK = 0
	nb = m.G1
	xW = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[117])))
	xX = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[129])))
	xY = m.Env.PyDict_SetItem(m, A, xW, xX)
	a = m.M
	if xY < fK {
		s = cv
		t = A
		u = fK
		goto e
	}
	cO = m.G1
	xZ = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[130])))
	x0 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[92])))
	x1 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[1])))
	x2 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[131])))
	aW = Fn4653(m, cO+795568, xZ, x0, x1, x2)
	a = m.M
	if aW == 0 {
		s = cv
		t = A
		u = fK
		goto e
	}
	x3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aW)+76)) = A
	cP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cP {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = cP + 1
	if cP == 1073741823 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = cP
	if cP != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
I:
	nc = 0
	nd = m.G1
	x4 = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[1])))
	x5 = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[130])))
	x6 = m.Env.PyDict_SetItem(m, x4, x5, aW)
	a = m.M
	if !(nc <= x6) {
		e = 109
		f = aW
		g = nc
		goto b
	}
	ne = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ne {
		goto bP
	}
	nf = ne + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = nf
	if nf != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bP:
	F = m.Env.PyDict_New(m)
	a = m.M
	if F == 0 {
		c = 152
		d = 1
		goto a
	}
	ng = 0
	cQ = 152
	nh = m.G1
	x7 = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[132])))
	x8 = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[133])))
	x9 = m.Env.PyDict_SetItem(m, F, x7, x8)
	a = m.M
	if x9 < ng {
		e = cQ
		f = F
		g = ng
		goto b
	}
	ni = 0
	nj = m.G1
	ya = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[79])))
	yb = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[134])))
	yc = m.Env.PyDict_SetItem(m, F, ya, yb)
	a = m.M
	if yc < ni {
		e = cQ
		f = F
		g = ni
		goto b
	}
	nk = 0
	nl = m.G1
	yd = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[135])))
	ye = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[99])))
	yf = m.Env.PyDict_SetItem(m, F, yd, ye)
	a = m.M
	if yf < nk {
		e = cQ
		f = F
		g = nk
		goto b
	}
	fL = 0
	nm = m.G1
	yg = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[117])))
	yh = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[129])))
	yi = m.Env.PyDict_SetItem(m, F, yg, yh)
	a = m.M
	if yi < fL {
		e = cQ
		f = F
		g = fL
		goto b
	}
	cR = m.G1
	yj = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[136])))
	yk = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[92])))
	yl = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[1])))
	ym = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[137])))
	az = Fn4653(m, cR+795584, yj, yk, yl, ym)
	a = m.M
	if az == 0 {
		e = cQ
		f = F
		g = fL
		goto b
	}
	yn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, az)
	a = m.M
	yo = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(yo)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(az)+64)) = fM
	nn = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < nn {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(fM))) = nn + 1
dj:
	*(*int32)(unsafe.Add(a, uint32(az)+76)) = F
	cS = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cS {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = cS + 1
	if cS == 1073741823 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = cS
	if cS != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
J:
	no = 0
	np = m.G1
	yp = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[1])))
	yq = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[136])))
	yr = m.Env.PyDict_SetItem(m, yp, yq, az)
	a = m.M
	if !(no <= yr) {
		a6 = 152
		a7 = az
		a8 = no
		goto n
	}
	nq = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < nq {
		goto bQ
	}
	nr = nq + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = nr
	if nr != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bQ:
	S = m.Env.PyDict_New(m)
	a = m.M
	if S == 0 {
		c = 159
		d = 1
		goto a
	}
	ns = 0
	en = 159
	nt = m.G1
	ys = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[139])))
	yt = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[140])))
	yu = m.Env.PyDict_SetItem(m, S, ys, yt)
	a = m.M
	if yu < ns {
		aE = en
		aF = S
		aG = ns
		goto m
	}
	nu = 0
	nv = m.G1
	yv = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[141])))
	yw = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[126])))
	yx = m.Env.PyDict_SetItem(m, S, yv, yw)
	a = m.M
	if yx < nu {
		aE = en
		aF = S
		aG = nu
		goto m
	}
	fN = 0
	nw = m.G1
	yy = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[142])))
	yz = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[77])))
	yA = m.Env.PyDict_SetItem(m, S, yy, yz)
	a = m.M
	if yA < fN {
		aE = en
		aF = S
		aG = fN
		goto m
	}
	cT = m.G1
	yB = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[143])))
	yC = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[92])))
	yD = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[1])))
	yE = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[144])))
	aX = Fn4653(m, cT+795600, yB, yC, yD, yE)
	a = m.M
	if aX == 0 {
		aE = en
		aF = S
		aG = fN
		goto m
	}
	yF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aX)+76)) = S
	cU = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cU {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cU + 1
	if cU == 1073741823 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cU
	if cU != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
K:
	nx = 0
	ny = m.G1
	yG = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[1])))
	yH = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[143])))
	yI = m.Env.PyDict_SetItem(m, yG, yH, aX)
	a = m.M
	if nx <= yI {
		goto dk
	}
	e = 159
	f = aX
	g = nx
	goto b
m:
	qq = 0
	q1 = aE
	q2 = aF
	q3 = qq
	q4 = qq
	q5 = aG
	goto cO
dk:
	nz = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < nz {
		goto bR
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = nA
	if nA != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bR:
	T = m.Env.PyDict_New(m)
	a = m.M
	if T == 0 {
		c = 172
		d = 1
		goto a
	}
	nB = 0
	eo = 172
	nC = m.G1
	yJ = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[145])))
	yK = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[146])))
	yL = m.Env.PyDict_SetItem(m, T, yJ, yK)
	a = m.M
	if yL < nB {
		e = eo
		f = T
		g = nB
		goto b
	}
	nD = 0
	nE = m.G1
	yM = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[141])))
	yN = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[126])))
	yO = m.Env.PyDict_SetItem(m, T, yM, yN)
	a = m.M
	if yO < nD {
		e = eo
		f = T
		g = nD
		goto b
	}
	fO = 0
	nF = m.G1
	yP = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[142])))
	yQ = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[77])))
	yR = m.Env.PyDict_SetItem(m, T, yP, yQ)
	a = m.M
	if yR < fO {
		e = eo
		f = T
		g = fO
		goto b
	}
	cV = m.G1
	yS = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[147])))
	yT = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[92])))
	yU = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[1])))
	yV = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[148])))
	aY = Fn4653(m, cV+795616, yS, yT, yU, yV)
	a = m.M
	if aY == 0 {
		e = eo
		f = T
		g = fO
		goto b
	}
	yW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+76)) = T
	cW = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cW {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = cW + 1
	if cW == 1073741823 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = cW
	if cW != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
L:
	nG = 0
	nH = m.G1
	yX = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[1])))
	yY = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[147])))
	yZ = m.Env.PyDict_SetItem(m, yX, yY, aY)
	a = m.M
	if !(nG <= yZ) {
		a6 = 172
		a7 = aY
		a8 = nG
		goto n
	}
	nI = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < nI {
		goto bS
	}
	nJ = nI + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = nJ
	if nJ != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bS:
	G = m.Env.PyDict_New(m)
	a = m.M
	if G == 0 {
		c = 222
		d = 1
		goto a
	}
	nK = 0
	cX = 222
	nL = m.G1
	y0 = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[149])))
	y1 = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[54])))
	y2 = m.Env.PyDict_SetItem(m, G, y0, y1)
	a = m.M
	if y2 < nK {
		aE = cX
		aF = G
		aG = nK
		goto m
	}
	nM = 0
	nN = m.G1
	y3 = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[141])))
	y4 = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[126])))
	y5 = m.Env.PyDict_SetItem(m, G, y3, y4)
	a = m.M
	if y5 < nM {
		aE = cX
		aF = G
		aG = nM
		goto m
	}
	nO = 0
	nP = m.G1
	y6 = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[142])))
	y7 = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[77])))
	y8 = m.Env.PyDict_SetItem(m, G, y6, y7)
	a = m.M
	if y8 < nO {
		aE = cX
		aF = G
		aG = nO
		goto m
	}
	fP = 0
	nQ = m.G1
	y9 = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[117])))
	za = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[129])))
	zb = m.Env.PyDict_SetItem(m, G, y9, za)
	a = m.M
	if zb < fP {
		aE = cX
		aF = G
		aG = fP
		goto m
	}
	cY = m.G1
	zc = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[150])))
	zd = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[92])))
	ze = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[1])))
	zf = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[151])))
	aZ = Fn4653(m, cY+795632, zc, zd, ze, zf)
	a = m.M
	if aZ == 0 {
		aE = cX
		aF = G
		aG = fP
		goto m
	}
	zg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aZ)+76)) = G
	cZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cZ {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = cZ + 1
	if cZ == 1073741823 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = cZ
	if cZ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
M:
	nR = 0
	nS = m.G1
	zh = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[1])))
	zi = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[150])))
	zj = m.Env.PyDict_SetItem(m, zh, zi, aZ)
	a = m.M
	if !(nR <= zj) {
		e = 222
		f = aZ
		g = nR
		goto b
	}
	nT = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < nT {
		goto bT
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = nU
	if nU != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bT:
	nV = 0
	w = m.Env.PySet_New(m, nV)
	a = m.M
	if w == 0 {
		c = 239
		d = 1
		goto a
	}
	bv = 239
	zk = m.G1
	zl = *(*int32)(unsafe.Add(a, uint32(zk)+uint32(_consts[152])))
	zm = m.Env.PySet_Add(m, w, zl)
	a = m.M
	if zm < 0 {
		e = bv
		f = w
		g = nV
		goto b
	}
	nW = 0
	zn = m.G1
	zo = *(*int32)(unsafe.Add(a, uint32(zn)+uint32(_consts[153])))
	zp = m.Env.PySet_Add(m, w, zo)
	a = m.M
	if zp < nW {
		e = bv
		f = w
		g = nW
		goto b
	}
	nX = 0
	zq = m.G1
	zr = *(*int32)(unsafe.Add(a, uint32(zq)+uint32(_consts[154])))
	zs = m.Env.PySet_Add(m, w, zr)
	a = m.M
	if zs < nX {
		e = bv
		f = w
		g = nX
		goto b
	}
	nY = 0
	zt = m.G1
	zu = *(*int32)(unsafe.Add(a, uint32(zt)+uint32(_consts[155])))
	zv = m.Env.PySet_Add(m, w, zu)
	a = m.M
	if zv < nY {
		e = bv
		f = w
		g = nY
		goto b
	}
	nZ = 0
	zw = m.G1
	zx = *(*int32)(unsafe.Add(a, uint32(zw)+uint32(_consts[156])))
	zy = m.Env.PySet_Add(m, w, zx)
	a = m.M
	if zy < nZ {
		e = bv
		f = w
		g = nZ
		goto b
	}
	n0 = 0
	zz = m.G1
	zA = *(*int32)(unsafe.Add(a, uint32(zz)+uint32(_consts[157])))
	zB = m.Env.PySet_Add(m, w, zA)
	a = m.M
	if zB < n0 {
		e = bv
		f = w
		g = n0
		goto b
	}
	n1 = 0
	n2 = m.G1
	zC = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[1])))
	zD = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[158])))
	zE = m.Env.PyDict_SetItem(m, zC, zD, w)
	a = m.M
	if zE < n1 {
		e = bv
		f = w
		g = n1
		goto b
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < n3 {
		goto bU
	}
	n4 = n3 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = n4
	if n4 != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bU:
	n5 = 0
	h = m.Env.PySet_New(m, n5)
	a = m.M
	if h == 0 {
		c = 242
		d = 1
		goto a
	}
	an = 242
	zF = m.G1
	zG = *(*int32)(unsafe.Add(a, uint32(zF)+uint32(_consts[159])))
	zH = m.Env.PySet_Add(m, h, zG)
	a = m.M
	if zH < 0 {
		e = an
		f = h
		g = n5
		goto b
	}
	n6 = 0
	zI = m.G1
	zJ = *(*int32)(unsafe.Add(a, uint32(zI)+uint32(_consts[160])))
	zK = m.Env.PySet_Add(m, h, zJ)
	a = m.M
	if zK < n6 {
		e = an
		f = h
		g = n6
		goto b
	}
	n7 = 0
	zL = m.G1
	zM = *(*int32)(unsafe.Add(a, uint32(zL)+uint32(_consts[161])))
	zN = m.Env.PySet_Add(m, h, zM)
	a = m.M
	if zN < n7 {
		e = an
		f = h
		g = n7
		goto b
	}
	n8 = 0
	zO = m.G1
	zP = *(*int32)(unsafe.Add(a, uint32(zO)+uint32(_consts[162])))
	zQ = m.Env.PySet_Add(m, h, zP)
	a = m.M
	if zQ < n8 {
		e = an
		f = h
		g = n8
		goto b
	}
	n9 = 0
	zR = m.G1
	zS = *(*int32)(unsafe.Add(a, uint32(zR)+uint32(_consts[163])))
	zT = m.Env.PySet_Add(m, h, zS)
	a = m.M
	if zT < n9 {
		e = an
		f = h
		g = n9
		goto b
	}
	oa = 0
	zU = m.G1
	zV = *(*int32)(unsafe.Add(a, uint32(zU)+uint32(_consts[164])))
	zW = m.Env.PySet_Add(m, h, zV)
	a = m.M
	if zW < oa {
		e = an
		f = h
		g = oa
		goto b
	}
	ob = 0
	zX = m.G1
	zY = *(*int32)(unsafe.Add(a, uint32(zX)+uint32(_consts[165])))
	zZ = m.Env.PySet_Add(m, h, zY)
	a = m.M
	if zZ < ob {
		e = an
		f = h
		g = ob
		goto b
	}
	oc = 0
	z0 = m.G1
	z1 = *(*int32)(unsafe.Add(a, uint32(z0)+uint32(_consts[166])))
	z2 = m.Env.PySet_Add(m, h, z1)
	a = m.M
	if z2 < oc {
		e = an
		f = h
		g = oc
		goto b
	}
	od = 0
	z3 = m.G1
	z4 = *(*int32)(unsafe.Add(a, uint32(z3)+uint32(_consts[167])))
	z5 = m.Env.PySet_Add(m, h, z4)
	a = m.M
	if z5 < od {
		e = an
		f = h
		g = od
		goto b
	}
	oe = 0
	z6 = m.G1
	z7 = *(*int32)(unsafe.Add(a, uint32(z6)+uint32(_consts[168])))
	z8 = m.Env.PySet_Add(m, h, z7)
	a = m.M
	if z8 < oe {
		e = an
		f = h
		g = oe
		goto b
	}
	of = 0
	og = m.G1
	z9 = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[1])))
	Aa = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[169])))
	Ab = m.Env.PyDict_SetItem(m, z9, Aa, h)
	a = m.M
	if !(of <= Ab) {
		e = 241
		f = h
		g = of
		goto b
	}
	oh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < oh {
		goto bV
	}
	oi = oh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = oi
	if oi != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bV:
	Ac = m.G1
	Ad = *(*int32)(unsafe.Add(a, uint32(Ac)+uint32(_consts[20])))
	bw = Fn4647(m, Ad)
	a = m.M
	if bw == 0 {
		goto bW
	}
	a0 = m.Env.PyDict_New(m)
	a = m.M
	if a0 != 0 {
		goto dl
	}
	fY = 255
	fZ = 0
	f0 = bw
bX:
	qp = 0
	dP = fY
	dQ = fZ
	dR = qp
	dS = qp
	dT = f0
	goto ad
bW:
	c = 255
	d = 1
	goto a
bY:
	f1 = 0
	dx = 255
	dy = a0
	dz = oj
	dA = f1
	dB = f1
	dC = f1
	dD = bw
	goto ac
p:
	e = ep
	f = U
	g = I
	goto b
k:
	bD = ao
	bE = ap
	bF = aq
	bG = 0
	goto s
dl:
	oj = 0
	ok = m.G1
	Ae = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[117])))
	Af = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[170])))
	Ag = m.Env.PyDict_SetItem(m, a0, Ae, Af)
	a = m.M
	if Ag < oj {
		goto bY
	}
	c0 = m.G1
	Ah = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[171])))
	Ai = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[92])))
	Aj = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[1])))
	Ak = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[172])))
	bx = Fn4653(m, c0+795648, Ah, Ai, Aj, Ak)
	a = m.M
	if bx == 0 {
		goto bY
	}
	Al = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bx)+76)) = a0
	c1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < c1 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = c1 + 1
	if c1 == 1073741823 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = c1
	if c1 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bx
	cw = Fn4652(m, bw, b+52, -2147483647)
	a = m.M
	ol = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ol {
		goto bZ
	}
	om = ol + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = om
	if om != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
bZ:
	on = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < on {
		goto b0
	}
	oo = on + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = oo
	if oo != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
b0:
	if cw == 0 {
		goto bW
	}
	op = 0
	oq = m.G1
	Am = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[1])))
	An = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[171])))
	Ao = m.Env.PyDict_SetItem(m, Am, An, cw)
	a = m.M
	if !(op <= Ao) {
		e = 255
		f = cw
		g = op
		goto b
	}
	or = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < or {
		goto b1
	}
	os = or + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = os
	if os != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
b1:
	U = m.Env.PyDict_New(m)
	a = m.M
	if U == 0 {
		c = 276
		d = 1
		goto a
	}
	ot = 0
	ep = 276
	Ap = m.G1
	Aq = *(*int32)(unsafe.Add(a, uint32(Ap)+uint32(_consts[173])))
	Ar = m.G5
	As = m.Env.PyDict_SetItem(m, U, Aq, Ar)
	a = m.M
	if As < ot {
		e = ep
		f = U
		g = ot
		goto b
	}
	fQ = 0
	At = m.G1
	Au = *(*int32)(unsafe.Add(a, uint32(At)+uint32(_consts[174])))
	Av = m.G5
	Aw = m.Env.PyDict_SetItem(m, U, Au, Av)
	a = m.M
	if Aw < fQ {
		e = ep
		f = U
		g = fQ
		goto b
	}
	I = m.Env.PyDict_New(m)
	a = m.M
	if I == 0 {
		e = ep
		f = U
		g = fQ
		goto b
	}
	ou = m.G1
	Ax = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[132])))
	Ay = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[175])))
	Az = m.Env.PyDict_SetItem(m, I, Ax, Ay)
	a = m.M
	if Az < 0 {
		goto p
	}
	ov = m.G1
	AA = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[149])))
	AB = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[54])))
	AC = m.Env.PyDict_SetItem(m, I, AA, AB)
	a = m.M
	if AC < 0 {
		goto p
	}
	ow = m.G1
	AD = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[176])))
	AE = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[64])))
	AF = m.Env.PyDict_SetItem(m, I, AD, AE)
	a = m.M
	if AF < 0 {
		goto p
	}
	ox = m.G1
	AG = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[173])))
	AH = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[177])))
	AI = m.Env.PyDict_SetItem(m, I, AG, AH)
	a = m.M
	if AI < 0 {
		goto p
	}
	oy = m.G1
	AJ = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[174])))
	AK = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[178])))
	AL = m.Env.PyDict_SetItem(m, I, AJ, AK)
	a = m.M
	if AL < 0 {
		goto p
	}
	oz = m.G1
	AM = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[117])))
	AN = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[179])))
	AO = m.Env.PyDict_SetItem(m, I, AM, AN)
	a = m.M
	if AO < 0 {
		goto p
	}
	c2 = m.G1
	AP = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[180])))
	AQ = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[92])))
	AR = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[1])))
	AS = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[181])))
	aA = Fn4653(m, c2+795664, AP, AQ, AR, AS)
	a = m.M
	if aA == 0 {
		goto p
	}
	AT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+68)) = U
	oA = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < oA {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = oA + 1
dm:
	*(*int32)(unsafe.Add(a, uint32(aA)+76)) = I
	oB = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < oB {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = oB + 1
dn:
	oC = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < oC {
		goto b2
	}
	oD = oC + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = oD
	if oD != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
b2:
	oE = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < oE {
		goto b3
	}
	oF = oE + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = oF
	if oF != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
b3:
	oG = 0
	oH = m.G1
	AU = *(*int32)(unsafe.Add(a, uint32(oH)+uint32(_consts[1])))
	AV = *(*int32)(unsafe.Add(a, uint32(oH)+uint32(_consts[180])))
	AW = m.Env.PyDict_SetItem(m, AU, AV, aA)
	a = m.M
	if !(oG <= AW) {
		bD = 276
		bE = oG
		bF = aA
		bG = 0
		goto s
	}
	oI = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < oI {
		goto b4
	}
	oJ = oI + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = oJ
	if oJ != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
b4:
	B = m.Env.PyDict_New(m)
	a = m.M
	if B == 0 {
		c = 583
		d = 1
		goto a
	}
	oK = 0
	cx = 583
	oL = m.G1
	AX = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[132])))
	AY = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[175])))
	AZ = m.Env.PyDict_SetItem(m, B, AX, AY)
	a = m.M
	if AZ < oK {
		ao = cx
		ap = oK
		aq = B
		goto k
	}
	oM = 0
	oN = m.G1
	A0 = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[149])))
	A1 = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[54])))
	A2 = m.Env.PyDict_SetItem(m, B, A0, A1)
	a = m.M
	if A2 < oM {
		ao = cx
		ap = oM
		aq = B
		goto k
	}
	oO = 0
	oP = m.G1
	A3 = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[176])))
	A4 = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[64])))
	A5 = m.Env.PyDict_SetItem(m, B, A3, A4)
	a = m.M
	if A5 < oO {
		ao = cx
		ap = oO
		aq = B
		goto k
	}
	oQ = 0
	oR = m.G1
	A6 = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[173])))
	A7 = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[182])))
	A8 = m.Env.PyDict_SetItem(m, B, A6, A7)
	a = m.M
	if A8 < oQ {
		ao = cx
		ap = oQ
		aq = B
		goto k
	}
	fR = 0
	oS = m.G1
	A9 = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[117])))
	Ba = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[183])))
	Bb = m.Env.PyDict_SetItem(m, B, A9, Ba)
	a = m.M
	if Bb < fR {
		ao = cx
		ap = fR
		aq = B
		goto k
	}
	c3 = m.G1
	Bc = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[184])))
	Bd = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[92])))
	Be = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[1])))
	Bf = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[185])))
	a1 = Fn4653(m, c3+795680, Bc, Bd, Be, Bf)
	a = m.M
	if a1 == 0 {
		ao = cx
		ap = fR
		aq = B
		goto k
	}
	Bg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a1)+76)) = B
	c4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < c4 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = c4 + 1
	if c4 == 1073741823 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = c4
	if c4 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
O:
	oT = 0
	oU = m.G1
	Bh = *(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[1])))
	Bi = *(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[184])))
	Bj = m.Env.PyDict_SetItem(m, Bh, Bi, a1)
	a = m.M
	if !(oT <= Bj) {
		fY = 583
		fZ = oT
		f0 = a1
		goto bX
	}
	oV = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < oV {
		goto b5
	}
	oW = oV + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = oW
	if oW != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
b5:
	r = m.Env.PyDict_New(m)
	a = m.M
	if r == 0 {
		c = 661
		d = 1
		goto a
	}
	by = 661
	oX = m.G1
	Bk = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[142])))
	Bl = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[77])))
	Bm = m.Env.PyDict_SetItem(m, r, Bk, Bl)
	a = m.M
	if Bm < 0 {
		X = by
		Y = r
		goto h
	}
	oY = m.G1
	Bn = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[176])))
	Bo = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[64])))
	Bp = m.Env.PyDict_SetItem(m, r, Bn, Bo)
	a = m.M
	if Bp < 0 {
		X = by
		Y = r
		goto h
	}
	oZ = m.G1
	Bq = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[173])))
	Br = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[182])))
	Bs = m.Env.PyDict_SetItem(m, r, Bq, Br)
	a = m.M
	if Bs < 0 {
		X = by
		Y = r
		goto h
	}
	o0 = m.G1
	Bt = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[186])))
	Bu = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[99])))
	Bv = m.Env.PyDict_SetItem(m, r, Bt, Bu)
	a = m.M
	if Bv < 0 {
		X = by
		Y = r
		goto h
	}
	o1 = m.G1
	Bw = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[96])))
	Bx = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[28])))
	By = m.Env.PyDict_SetItem(m, r, Bw, Bx)
	a = m.M
	if By < 0 {
		X = by
		Y = r
		goto h
	}
	o2 = m.G1
	Bz = *(*int32)(unsafe.Add(a, uint32(o2)+uint32(_consts[117])))
	BA = *(*int32)(unsafe.Add(a, uint32(o2)+uint32(_consts[77])))
	BB = m.Env.PyDict_SetItem(m, r, Bz, BA)
	a = m.M
	if BB < 0 {
		X = by
		Y = r
		goto h
	}
	c5 = m.G1
	BC = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[187])))
	BD = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[92])))
	BE = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[1])))
	BF = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[188])))
	V = Fn4653(m, c5+795696, BC, BD, BE, BF)
	a = m.M
	if V == 0 {
		X = by
		Y = r
		goto h
	}
	BG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	eq = 0
	BH = m.G1
	BI = *(*int32)(unsafe.Add(a, uint32(BH)+uint32(_consts[189])))
	o3 = m.Env.PyObject_CallObject(m, BI, eq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+56)) = o3
	o4 = 661
	if o3 == eq {
		bz = o4
		bA = eq
		bB = V
		bC = r
		goto q
	}
	BJ = m.G1
	BK = *(*int32)(unsafe.Add(a, uint32(BJ)+uint32(_consts[32])))
	o5 = Fn4647(m, BK)
	a = m.M
	if o5 != 0 {
		goto do
	}
	f3 = 667
	f4 = eq
	f5 = V
	f6 = 0
	f7 = r
	goto bk
h:
	fY = X
	fZ = 0
	f0 = Y
	goto bX
q:
	f3 = bz
	f4 = bA
	f5 = bB
	f6 = 0
	f7 = bC
	goto bk
do:
	*(*int32)(unsafe.Add(a, uint32(V)+76)) = r
	BL = *(*int32)(unsafe.Add(a, uint32(V)+56))
	*(*int32)(unsafe.Add(a, uint32(BL)+8)) = o5
	BM = m.G2
	*(*int32)(unsafe.Add(a, uint32(V)+72)) = BM + 2435
	c6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c6 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = c6 + 1
	if c6 == 1073741823 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = c6
	if c6 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
P:
	o6 = 0
	o7 = m.G1
	BN = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[1])))
	BO = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[187])))
	BP = m.Env.PyDict_SetItem(m, BN, BO, V)
	a = m.M
	if BP < o6 {
		ao = o4
		ap = o6
		aq = V
		goto k
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < o8 {
		goto b6
	}
	o9 = o8 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = o9
	if o9 != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
b6:
	x = m.Env.PyDict_New(m)
	a = m.M
	if x == 0 {
		c = 709
		d = 1
		goto a
	}
	pa = 0
	aB = 709
	BQ = m.G1
	BR = *(*int32)(unsafe.Add(a, uint32(BQ)+uint32(_consts[176])))
	BS = m.G5
	BT = m.Env.PyDict_SetItem(m, x, BR, BS)
	a = m.M
	if BT < pa {
		ao = aB
		ap = pa
		aq = x
		goto k
	}
	fS = 0
	BU = m.G1
	BV = *(*int32)(unsafe.Add(a, uint32(BU)+uint32(_consts[173])))
	BW = m.G5
	BX = m.Env.PyDict_SetItem(m, x, BV, BW)
	a = m.M
	if BX < fS {
		ao = aB
		ap = fS
		aq = x
		goto k
	}
	y = m.Env.PyDict_New(m)
	a = m.M
	if y == 0 {
		ao = aB
		ap = fS
		aq = x
		goto k
	}
	pb = 0
	pc = m.G1
	BY = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[132])))
	BZ = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[190])))
	B0 = m.Env.PyDict_SetItem(m, y, BY, BZ)
	a = m.M
	if B0 < pb {
		bz = aB
		bA = pb
		bB = x
		bC = y
		goto q
	}
	pd = 0
	pe = m.G1
	B1 = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[149])))
	B2 = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[54])))
	B3 = m.Env.PyDict_SetItem(m, y, B1, B2)
	a = m.M
	if B3 < pd {
		bz = aB
		bA = pd
		bB = x
		bC = y
		goto q
	}
	pf = 0
	pg = m.G1
	B4 = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[176])))
	B5 = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[191])))
	B6 = m.Env.PyDict_SetItem(m, y, B4, B5)
	a = m.M
	if B6 < pf {
		bz = aB
		bA = pf
		bB = x
		bC = y
		goto q
	}
	ph = 0
	pi = m.G1
	B7 = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[173])))
	B8 = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[192])))
	B9 = m.Env.PyDict_SetItem(m, y, B7, B8)
	a = m.M
	if B9 < ph {
		bz = aB
		bA = ph
		bB = x
		bC = y
		goto q
	}
	fT = 0
	pj = m.G1
	Ca = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[117])))
	Cb = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[134])))
	Cc = m.Env.PyDict_SetItem(m, y, Ca, Cb)
	a = m.M
	if Cc < fT {
		bz = aB
		bA = fT
		bB = x
		bC = y
		goto q
	}
	c7 = m.G1
	Cd = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[193])))
	Ce = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[92])))
	Cf = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[1])))
	Cg = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[194])))
	aC = Fn4653(m, c7+795712, Cd, Ce, Cf, Cg)
	a = m.M
	if aC == 0 {
		bz = aB
		bA = fT
		bB = x
		bC = y
		goto q
	}
	Ch = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC)+68)) = x
	pk = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < pk {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = pk + 1
dp:
	*(*int32)(unsafe.Add(a, uint32(aC)+76)) = y
	pl = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < pl {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = pl + 1
dq:
	pm = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < pm {
		goto b7
	}
	pn = pm + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = pn
	if pn != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
b7:
	po = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < po {
		goto b8
	}
	pp = po + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = pp
	if pp != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
b8:
	pq = 0
	pr = m.G1
	Ci = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[1])))
	Cj = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[193])))
	Ck = m.Env.PyDict_SetItem(m, Ci, Cj, aC)
	a = m.M
	if !(pq <= Ck) {
		e = 709
		f = aC
		g = pq
		goto b
	}
	ps = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ps {
		goto b9
	}
	pt = ps + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = pt
	if pt != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
b9:
	C = m.Env.PyDict_New(m)
	a = m.M
	if C == 0 {
		c = 817
		d = 1
		goto a
	}
	pu = 0
	cy = 817
	pv = m.G1
	Cl = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[132])))
	Cm = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[195])))
	Cn = m.Env.PyDict_SetItem(m, C, Cl, Cm)
	a = m.M
	if Cn < pu {
		e = cy
		f = C
		g = pu
		goto b
	}
	pw = 0
	px = m.G1
	Co = *(*int32)(unsafe.Add(a, uint32(px)+uint32(_consts[149])))
	Cp = *(*int32)(unsafe.Add(a, uint32(px)+uint32(_consts[54])))
	Cq = m.Env.PyDict_SetItem(m, C, Co, Cp)
	a = m.M
	if Cq < pw {
		e = cy
		f = C
		g = pw
		goto b
	}
	py = 0
	pz = m.G1
	Cr = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[176])))
	Cs = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[64])))
	Ct = m.Env.PyDict_SetItem(m, C, Cr, Cs)
	a = m.M
	if Ct < py {
		e = cy
		f = C
		g = py
		goto b
	}
	pA = 0
	pB = m.G1
	Cu = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[173])))
	Cv = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[182])))
	Cw = m.Env.PyDict_SetItem(m, C, Cu, Cv)
	a = m.M
	if Cw < pA {
		e = cy
		f = C
		g = pA
		goto b
	}
	pC = m.G1
	Cx = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[117])))
	Cy = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[134])))
	Cz = m.Env.PyDict_SetItem(m, C, Cx, Cy)
	a = m.M
	if Cz < 0 {
		es = cy
		et = C
		goto x
	}
	c8 = m.G1
	CA = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[196])))
	CB = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[92])))
	CC = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[1])))
	CD = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[197])))
	a2 = Fn4653(m, c8+795728, CA, CB, CC, CD)
	a = m.M
	if a2 == 0 {
		es = cy
		et = C
		goto x
	}
	CE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a2)+76)) = C
	c9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c9 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = c9 + 1
	if c9 == 1073741823 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = c9
	if c9 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
Q:
	pD = 0
	pE = m.G1
	CF = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[1])))
	CG = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[196])))
	CH = m.Env.PyDict_SetItem(m, CF, CG, a2)
	a = m.M
	if pD <= CH {
		goto dr
	}
	ql = 817
	qm = pD
	qn = a2
ds:
	qo = 0
	dP = ql
	dQ = qo
	dR = qm
	dS = qo
	dT = qn
	goto ad
x:
	e = es
	f = et
	g = 0
	goto b
dr:
	pF = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < pF {
		goto ca
	}
	pG = pF + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = pG
	if pG != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
ca:
	ad = m.Env.PyDict_New(m)
	a = m.M
	if ad == 0 {
		c = 863
		d = 1
		goto a
	}
	fU = 863
	pH = m.G1
	CI = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[198])))
	CJ = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[126])))
	CK = m.Env.PyDict_SetItem(m, ad, CI, CJ)
	a = m.M
	if CK < 0 {
		X = fU
		Y = ad
		goto h
	}
	pI = m.G1
	CL = *(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[117])))
	CM = *(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[99])))
	CN = m.Env.PyDict_SetItem(m, ad, CL, CM)
	a = m.M
	if CN < 0 {
		X = fU
		Y = ad
		goto h
	}
	da = m.G1
	CO = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[199])))
	CP = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[92])))
	CQ = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[1])))
	CR = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[200])))
	a3 = Fn4653(m, da+795744, CO, CP, CQ, CR)
	a = m.M
	if a3 == 0 {
		X = fU
		Y = ad
		goto h
	}
	CS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a3)+76)) = ad
	db = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < db {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = db + 1
	if db == 1073741823 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = db
	if db != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
R:
	pJ = 0
	pK = m.G1
	CT = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[1])))
	CU = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[199])))
	CV = m.Env.PyDict_SetItem(m, CT, CU, a3)
	a = m.M
	if !(pJ <= CV) {
		e = 863
		f = a3
		g = pJ
		goto b
	}
	pL = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < pL {
		goto cb
	}
	pM = pL + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = pM
	if pM != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
cb:
	ae = m.Env.PyDict_New(m)
	a = m.M
	if ae == 0 {
		c = 867
		d = 1
		goto a
	}
	pN = 0
	fV = 867
	pO = m.G1
	CW = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[198])))
	CX = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[126])))
	CY = m.Env.PyDict_SetItem(m, ae, CW, CX)
	a = m.M
	if CY < pN {
		e = fV
		f = ae
		g = pN
		goto b
	}
	pP = m.G1
	CZ = *(*int32)(unsafe.Add(a, uint32(pP)+uint32(_consts[117])))
	C0 = *(*int32)(unsafe.Add(a, uint32(pP)+uint32(_consts[99])))
	C1 = m.Env.PyDict_SetItem(m, ae, CZ, C0)
	a = m.M
	if C1 < 0 {
		es = fV
		et = ae
		goto x
	}
	dc = m.G1
	C2 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[201])))
	C3 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[92])))
	C4 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[1])))
	C5 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[202])))
	a4 = Fn4653(m, dc+795760, C2, C3, C4, C5)
	a = m.M
	if a4 == 0 {
		es = fV
		et = ae
		goto x
	}
	C6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a4)+76)) = ae
	dd = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dd {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = dd + 1
	if dd == 1073741823 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = dd
	if dd != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
S:
	pQ = 0
	pR = m.G1
	C7 = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[1])))
	C8 = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[201])))
	C9 = m.Env.PyDict_SetItem(m, C7, C8, a4)
	a = m.M
	if !(pQ <= C9) {
		ql = 867
		qm = pQ
		qn = a4
		goto ds
	}
	pS = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < pS {
		goto cc
	}
	pT = pS + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = pT
	if pT != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
cc:
	af = m.Env.PyDict_New(m)
	a = m.M
	if af == 0 {
		c = 871
		d = 1
		goto a
	}
	fW = 871
	pU = m.G1
	Da = *(*int32)(unsafe.Add(a, uint32(pU)+uint32(_consts[203])))
	Db = *(*int32)(unsafe.Add(a, uint32(pU)+uint32(_consts[204])))
	Dc = m.Env.PyDict_SetItem(m, af, Da, Db)
	a = m.M
	if Dc < 0 {
		X = fW
		Y = af
		goto h
	}
	pV = m.G1
	Dd = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[117])))
	De = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[205])))
	Df = m.Env.PyDict_SetItem(m, af, Dd, De)
	a = m.M
	if Df < 0 {
		X = fW
		Y = af
		goto h
	}
	de = m.G1
	Dg = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[206])))
	Dh = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[92])))
	Di = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[1])))
	Dj = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[207])))
	a5 = Fn4653(m, de+795776, Dg, Dh, Di, Dj)
	a = m.M
	if a5 == 0 {
		X = fW
		Y = af
		goto h
	}
	Dk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a5)+76)) = af
	df = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < df {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = df + 1
	if df == 1073741823 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = df
	if df != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
T:
	pW = 0
	pX = m.G1
	Dl = *(*int32)(unsafe.Add(a, uint32(pX)+uint32(_consts[1])))
	Dm = *(*int32)(unsafe.Add(a, uint32(pX)+uint32(_consts[206])))
	Dn = m.Env.PyDict_SetItem(m, Dl, Dm, a5)
	a = m.M
	if !(pW <= Dn) {
		e = 871
		f = a5
		g = pW
		goto b
	}
	pY = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < pY {
		goto cd
	}
	pZ = pY + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = pZ
	if pZ != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
cd:
	W = m.Env.PyDict_New(m)
	a = m.M
	if W == 0 {
		c = 887
		d = 1
		goto a
	}
	p0 = 0
	er = 887
	Do = m.G1
	Dp = *(*int32)(unsafe.Add(a, uint32(Do)+uint32(_consts[208])))
	Dq = m.G5
	Dr = m.Env.PyDict_SetItem(m, W, Dp, Dq)
	a = m.M
	if Dr < p0 {
		e = er
		f = W
		g = p0
		goto b
	}
	fX = 0
	Ds = m.G1
	Dt = *(*int32)(unsafe.Add(a, uint32(Ds)+uint32(_consts[209])))
	Du = m.G21
	Dv = m.Env.PyDict_SetItem(m, W, Dt, Du)
	a = m.M
	if Dv < fX {
		e = er
		f = W
		g = fX
		goto b
	}
	J = m.Env.PyDict_New(m)
	a = m.M
	if J == 0 {
		e = er
		f = W
		g = fX
		goto b
	}
	p1 = m.G1
	Dw = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[210])))
	Dx = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[28])))
	Dy = m.Env.PyDict_SetItem(m, J, Dw, Dx)
	a = m.M
	if Dy < 0 {
		goto r
	}
	p2 = m.G1
	Dz = *(*int32)(unsafe.Add(a, uint32(p2)+uint32(_consts[203])))
	DA = *(*int32)(unsafe.Add(a, uint32(p2)+uint32(_consts[211])))
	DB = m.Env.PyDict_SetItem(m, J, Dz, DA)
	a = m.M
	if DB < 0 {
		goto r
	}
	p3 = m.G1
	DC = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[212])))
	DD = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[213])))
	DE = m.Env.PyDict_SetItem(m, J, DC, DD)
	a = m.M
	if DE < 0 {
		goto r
	}
	p4 = m.G1
	DF = *(*int32)(unsafe.Add(a, uint32(p4)+uint32(_consts[208])))
	DG = *(*int32)(unsafe.Add(a, uint32(p4)+uint32(_consts[214])))
	DH = m.Env.PyDict_SetItem(m, J, DF, DG)
	a = m.M
	if DH < 0 {
		goto r
	}
	p5 = m.G1
	DI = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[209])))
	DJ = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[99])))
	DK = m.Env.PyDict_SetItem(m, J, DI, DJ)
	a = m.M
	if DK < 0 {
		goto r
	}
	p6 = m.G1
	DL = *(*int32)(unsafe.Add(a, uint32(p6)+uint32(_consts[117])))
	DM = *(*int32)(unsafe.Add(a, uint32(p6)+uint32(_consts[28])))
	DN = m.Env.PyDict_SetItem(m, J, DL, DM)
	a = m.M
	if DN < 0 {
		goto r
	}
	dg = m.G1
	DO = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[215])))
	DP = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[92])))
	DQ = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[1])))
	DR = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[216])))
	aD = Fn4653(m, dg+795792, DO, DP, DQ, DR)
	a = m.M
	if aD == 0 {
		goto r
	}
	DS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+68)) = W
	p7 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < p7 {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = p7 + 1
dt:
	*(*int32)(unsafe.Add(a, uint32(aD)+76)) = J
	p8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < p8 {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = p8 + 1
du:
	p9 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < p9 {
		goto ce
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = qa
	if qa != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ce:
	qb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < qb {
		goto cf
	}
	qc = qb + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = qc
	if qc != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
cf:
	qd = 0
	qe = m.G1
	DT = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[1])))
	DU = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[215])))
	DV = m.Env.PyDict_SetItem(m, DT, DU, aD)
	a = m.M
	if qd <= DV {
		goto dv
	}
	bD = 887
	bE = qd
	bF = aD
	bG = 0
	goto s
r:
	e = er
	f = W
	g = J
	goto b
dv:
	qf = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < qf {
		goto cg
	}
	qg = qf + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = qg
	if qg != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
cg:
	cz = m.Env.PyDict_New(m)
	a = m.M
	if cz == 0 {
		goto f
	}
	qh = 0
	qi = m.G1
	DW = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[1])))
	DX = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[217])))
	DY = m.Env.PyDict_SetItem(m, DW, DX, cz)
	a = m.M
	if !(qh <= DY) {
		bD = 1
		bE = qh
		bF = cz
		bG = 0
		goto s
	}
	qj = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < qj {
		goto l
	}
	qk = qj + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = qk
	if qk != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
	goto l
ct:
	D6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if D6 != 0 {
		goto l
	}
	D7 = m.G1
	D8 = m.G3
	D9 = *(*int32)(unsafe.Add(a, uint32(D8)))
	m.Env.PyErr_SetString(m, D9, D7+26220)
	a = m.M
	goto l
cr:
	rv = 0
	goto cs
}
func Fn5312(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var X, He, b, o4, o5, o6, Hf, jw, Hg, e1, o7, o8, Hh, Hi, Hj, o9 int32
	var jx, f2, Hk, Hl, jy, jz, pa, pb, jA, jB, jC, pc, pd, f3, f4, pe int32
	var Hm, Hn, Ho, f5, pf, pg, jD, ph, pi, pj, aq, jE, E, jF, pk, Hp int32
	var jG, Hq, e2, pl, pm, Hr, Hs, Ht, pn, jH, f6, Hu, po, Hv, pp, Hw int32
	var Hx, jI, pq, jJ, pr, ps, jK, Hy, Hz, jL, jM, pt, pu, jN, jO, jP int32
	var pv, pw, f7, f8, HA, HB, HC, f9, px, py, pz, jQ, pA, pB, a3, ga int32
	var gb, H, pC, HD, pD, HE, pE, HF, HG, bB, pF, pG, HH, pH, HI, HJ int32
	var pI, HK, gc, pJ, pK, jR, pL, pM, e3, jS, HL, pN, pO, bC, HM, pP int32
	var pQ, HN, HO, pR, J, pS, HP, pT, pU, pV, bD, pW, pX, pY, gd, HQ int32
	var jT, pZ, HR, jU, jV, p0, p1, jW, jX, jY, p2, p3, ge, gf, p4, HS int32
	var HT, HU, gg, p5, p6, jZ, p7, p8, p9, gh, qa, qb, j0, qc, qd, qe int32
	var a4, bk, qf, e4, HV, j1, bE, HW, qg, j2, qh, j3, qi, HX, e5, aw int32
	var ax, HY, qj, HZ, qk, H0, H1, bF, gi, ql, H2, qm, H3, e6, qn, H4 int32
	var qo, H5, H6, H7, gj, qp, qq, j4, qr, qs, j5, qt, qu, qv, j6, H8 int32
	var qw, qx, bG, H9, qy, qz, Ia, Ib, qA, Ic, Id, j7, qB, qC, ag, qD int32
	var Ie, qE, qF, qG, bH, qH, qI, qJ, gk, If, j8, qK, Ig, j9, ka, qL int32
	var qM, kb, kc, kd, qN, qO, gl, gm, qP, Ih, Ii, Ij, gn, qQ, qR, ke int32
	var qS, qT, qU, qV, kf, qW, qX, e7, Ik, kg, bI, Il, qY, kh, qZ, ki int32
	var q0, Im, bl, e8, bm, bf, q1, In, q2, Io, Ip, e9, gp, Iq, Ir, kj int32
	var kk, q3, q4, kl, km, kn, q5, q6, gq, gr, Is, It, Iu, Iv, q7, ko int32
	var q8, q9, ar, kp, ra, rb, rc, rd, Y, re, Iw, rf, rg, rh, d, Ix int32
	var Iy, bn, kq, Iz, IA, IB, IC, ri, rj, ID, rk, gs, rl, rm, rn, IE int32
	var ro, kr, IF, rp, IG, IH, gt, rq, II, IJ, rr, ks, kt, rs, rt, fa int32
	var ru, IK, IL, fb, gu, IM, IN, ku, kv, rv, rw, kw, kx, ky, rx, ry int32
	var gv, gw, IO, kz, IP, IQ, fc, rz, IR, rA, IS, IT, IU, kA, rB, rC int32
	var kB, rD, rE, rF, rG, kC, kD, rH, rI, rJ, cY, rK, IV, IW, fd, IX int32
	var IY, kE, kF, rL, rM, kG, kH, kI, rN, rO, gx, gy, IZ, I0, I1, I2 int32
	var I3, I4, kJ, rP, rQ, rR, rS, gz, I5, I6, I7, I8, cZ, I9, Ja, Jb int32
	var Jc, Jd, Je, gA, rT, rU, rV, Jf, rW, Jg, Jh, Ji, Jj, Jk, a5, Jl int32
	var rX, Jm, rY, Jn, Jo, bJ, kK, rZ, Jp, r0, kL, Jq, Jr, Js, Jt, kM int32
	var r1, r2, r3, r4, Ju, Jv, fe, r5, Jw, Jx, Jy, ff, Jz, JA, kN, kO int32
	var r6, r7, kP, kQ, kR, r8, r9, gB, gC, sa, JB, JC, JD, JE, kS, sb int32
	var sc, sd, gD, se, sf, kT, sg, sh, si, fg, JF, sj, JG, sk, JH, JI int32
	var c0, sl, JJ, sm, JK, sn, JL, JM, gE, JN, JO, fh, so, JP, sp, JQ int32
	var JR, JS, JT, kU, sq, sr, kV, ss, st, kW, su, sv, F, K, sw, JU int32
	var sx, JV, sy, JW, JX, g, sz, T, G, W, gF, JY, JZ, fi, J0, sA int32
	var J1, sB, J2, J3, kX, kY, sC, sD, kZ, J4, J5, k0, k1, sE, sF, k2 int32
	var k3, k4, sG, sH, gG, gH, J6, J7, J8, fj, sI, J9, sJ, Ka, Kb, Kc int32
	var k5, sK, sL, k6, sM, sN, c, sO, sP, Kd, sQ, Ke, sR, Kf, Kg, gI int32
	var sS, Kh, k7, Ki, Kj, Kk, Kl, k8, sT, sU, sV, gJ, sW, sX, sY, Km int32
	var sZ, Kn, s0, Ko, Kp, c1, s1, s2, Kq, s3, Kr, s4, Ks, Kt, k9, la int32
	var s5, s6, Ku, c2, Kv, Kw, Kx, s7, s8, Ky, s9, gK, ta, tb, gL, tc int32
	var Kz, KA, fk, lb, KB, KC, lc, ld, td, te, le, lf, lg, tf, tg, gM int32
	var gN, KD, KE, KF, fl, th, KG, ti, KH, KI, KJ, lh, tj, tk, li, tl int32
	var tm, tn, gO, gP, to, tp, tq, I, gQ, tr, KK, KL, fm, KM, ts, KN int32
	var tt, KO, KP, lj, lk, tu, tv, tw, KQ, tx, KR, ty, KS, KT, ll, lm int32
	var KU, KV, ln, lo, tz, tA, lp, lq, lr, tB, tC, gR, gS, KW, KX, KY int32
	var fn, tD, KZ, tE, K0, K1, K2, ls, tF, tG, lt, tH, tI, lu, tJ, tK int32
	var U, K3, fo, K4, K5, K6, K7, K8, K9, La, tL, lv, tM, Lb, c3, tN int32
	var Lc, Ld, bo, Le, tO, Lf, tP, Lg, Lh, bg, tQ, tR, Li, Lj, lw, fp int32
	var tS, tT, lx, ly, tU, tV, gT, gU, bK, Lk, Ll, Lm, tW, tX, tY, tZ int32
	var lz, t0, t1, gV, c4, Ln, Lo, Lp, t2, t3, Lq, Lr, Ls, Lt, Lu, Lv int32
	var c5, t4, Lw, Lx, Ly, ab, c6, Lz, LA, LB, L, ak, lA, LC, t5, LD int32
	var LE, LF, LG, LH, LI, t6, t7, t8, t9, al, LJ, ua, bL, Z, ac, ah int32
	var ai, ub, ay, LK, LL, LM, bh, uc, lB, ud, LN, LO, fq, LP, ue, LQ int32
	var uf, LR, LS, bM, lC, ug, uh, LT, LU, fr, ui, LV, uj, LW, LX, LY int32
	var LZ, uk, ul, lD, um, un, uo, h, up, fs, L0, L2, bi, L9, uq, Ma int32
	var ur, Mb, Mc, lE, Md, Me, lF, ft, us, ut, lG, lH, uu, uv, bN, gW int32
	var gX, Mf, Mg, Mh, Mi, lI, uw, ux, uy, uz, lJ, Mj, uA, Mk, uB, Ml int32
	var Mm, uC, uD, uE, lK, uF, uG, fu, uH, Mn, uI, Mo, uJ, Mp, Mq, bO int32
	var uK, Mr, Ms, uL, uM, uN, lL, uO, Mt, uP, Mu, uQ, Mv, Mw, bP, uR int32
	var Mx, My, uS, uT, uU, Mz, MA, gY, uV, uW, lM, c7, uX, MB, uY, MC int32
	var uZ, MD, ME, gZ, lN, c8, MF, MG, u0, lO, u1, u2, MH, MI, MJ, u3 int32
	var MK, u4, ML, MM, bQ, u5, u6, MN, u7, u8, g0, MO, u9, MP, va, MQ int32
	var MR, vb, vc, g1, lP, vd, ve, MS, MT, vf, MU, vg, MV, vh, MW, MX int32
	var lQ, lR, MY, MZ, lS, fv, vi, vj, lT, lU, lV, vk, vl, g2, fw, g3 int32
	var M0, M1, M2, lW, vm, vn, lX, vo, vp, fx, g4, vq, vr, vs, M3, fy int32
	var vt, M4, vu, M5, M6, M7, M8, lY, vv, vw, vx, vy, vz, M9, lZ, vA int32
	var vB, Na, l3, vC, vD, g5, Nb, l4, vE, vF, l5, vG, vH, vI, Nc, Nd int32
	var Ne, vJ, g6, l6, vK, vL, l7, fz, fA, a6, Nf, Ng, fB, vM, g7, Nh int32
	var Ni, fC, Nj, vN, Nk, vO, Nl, Nm, l8, l9, vP, vQ, vR, ma, vS, vT int32
	var mb, vU, vV, vW, vX, Nn, c9, No, Np, Nq, as, vY, Nr, g8, vZ, v0 int32
	var Ns, Nt, Nu, g9, v1, Nv, v2, Nw, v3, Nx, Ny, ha, v4, mc, Nz, fD int32
	var v5, NA, NB, NC, md, bR, me, v6, v7, v8, mf, v9, wa, mg, wb, wc int32
	var wd, we, ND, da, NE, NF, NG, a7, wf, NH, hb, wg, wh, wi, mh, hc int32
	var NI, wj, NJ, NK, NL, NM, NN, NO, wk, wl, hd, he, hf, hg, wm, wn int32
	var wo, wp, wq, wr, ws, mi, wt, wu, wv, ww, wx, wy, mj, NP, NQ, mk int32
	var ml, wz, wA, mm, mn, mo, wB, wC, hh, hi, NR, NS, NT, NU, NV, NW int32
	var NX, mp, wD, wE, mq, wF, wG, wH, hj, wI, wJ, wK, at, au, NY, mr int32
	var wL, NZ, N0, az, N1, wM, N2, wN, N3, N4, fE, N5, N6, N7, ms, mt int32
	var wO, wP, mu, mv, mw, wQ, wR, hk, hl, N8, N9, Oa, Ob, hm, mx, wS int32
	var wT, wU, aA, Oc, wV, Od, Oe, wW, wX, my, wY, Of, mz, mA, wZ, Og int32
	var w0, mB, w1, w2, fF, Oh, Oi, Oj, Ok, mC, Ol, w3, w4, Om, On, Oo int32
	var mD, w5, mE, w6, mF, w7, mG, w8, w9, Op, ao, mH, xa, xb, xc, Oq int32
	var hn, xd, Or, xe, Os, xf, Ot, xg, Ou, Ov, Ow, xh, xi, xj, aj, fG int32
	var ap, am, Ox, Oy, Oz, xk, OA, xl, OB, xm, xn, xo, xp, xq, OC, OD int32
	var xr, xs, xt, OE, OF, OG, xu, OH, mI, xv, OI, OJ, fH, xw, xx, xy int32
	var fI, xz, xA, xB, ho, OK, OL, fJ, OM, xC, ON, xD, OO, xE, OP, OQ int32
	var mJ, OR, mK, xF, xG, mL, OS, OT, mM, mN, xH, xI, mO, mP, mQ, xJ int32
	var xK, hp, hq, OU, OV, OW, OX, mR, xL, xM, mS, bS, OY, OZ, O0, O1 int32
	var O2, xN, xO, O3, hr, O4, xP, hs, xQ, xR, O5, O6, mT, xS, O7, O8 int32
	var fK, xT, xU, xV, mU, O9, Pa, Pb, mV, bp, Pc, Pd, mW, fL, xW, xX int32
	var mX, mY, xY, xZ, bT, ht, hu, Pe, Pf, Pg, x0, x1, x2, x3, Ph, Pi int32
	var mZ, Pj, Pk, Pl, Pm, m0, x4, x5, x6, Pn, hv, Po, x7, Pp, x8, Pq int32
	var f, V, Pr, Ps, Pt, Pu, x9, ya, yb, m1, Pv, Pw, fM, Px, yc, Py int32
	var yd, Pz, PA, aB, m2, ye, yf, yg, PB, yh, PC, yi, PD, PE, hw, m3 int32
	var yj, PF, hx, yk, PG, PH, PI, yl, m4, ym, yn, yo, m5, yp, PJ, PK int32
	var PL, yq, yr, ys, yt, m6, yu, yv, PM, PN, m7, fN, yw, yx, m8, m9 int32
	var yy, yz, hy, bU, hz, PO, PP, PQ, PR, PS, PT, na, yA, yB, yC, yD int32
	var yE, hA, yF, yG, PU, yH, PV, yI, PW, PX, db, nb, PY, yJ, PZ, yK int32
	var P0, P1, e, nc, yL, yM, hB, yN, yO, P2, yP, P3, P4, yQ, hC, yR int32
	var P5, P6, yS, nd, yT, yU, yV, yW, P7, yX, yY, yZ, hD, P8, P9, y0 int32
	var Qa, Qb, fO, hE, Qc, y1, Qd, y2, Qe, y3, Qf, ne, nf, y4, y5, y6 int32
	var Qg, y7, Qh, y8, Qi, Qj, hF, y9, Qk, hG, za, Ql, Qm, Qn, zb, ng int32
	var zc, zd, ze, nh, zf, Qo, Qp, Qq, zg, zh, zi, zj, ni, zk, zl, zm int32
	var Qr, Qs, zn, nj, Qt, Qu, nk, fP, zo, zp, nl, nm, nn, zq, zr, dc int32
	var hH, hI, Qv, Qw, Qx, bq, zs, Qy, Qz, no, zt, zu, np, zv, zw, zx int32
	var zy, zz, nq, zA, zB, zC, hJ, zD, zE, hK, QA, QB, br, fQ, QC, zF int32
	var QD, zG, QE, QF, nr, zH, zI, ns, QG, QH, nt, nu, zJ, zK, nv, nw int32
	var nx, zL, zM, hL, hM, QI, QJ, QK, QL, ny, zN, zO, nz, bV, QM, QN int32
	var QO, QP, zP, zQ, QQ, hN, zR, zS, zT, nA, QR, QS, zU, hO, QT, QU int32
	var fR, hP, QV, zV, QW, zW, QX, QY, a8, nB, zX, zY, zZ, QZ, z0, Q0 int32
	var z1, Q1, Q2, hQ, nC, Q3, hR, z2, Q4, Q5, Q6, z3, nD, z4, z5, z6 int32
	var nE, z7, Q7, Q8, Q9, z8, z9, Aa, Ab, nF, Ac, Ad, hS, Ra, Rb, Ae int32
	var Rc, Rd, nG, dd, Af, Ag, nH, nI, Ah, Ai, bW, hT, hU, Re, Rf, Rg int32
	var Rh, bX, Aj, Ri, Rj, nJ, Ak, Al, nK, Am, An, Ao, Ap, Aq, Ar, As int32
	var hV, At, Au, Av, Aw, Ax, aa, nL, Ay, Rk, Rl, bs, Rm, Az, Rn, AA int32
	var Ro, Rp, nM, AB, AC, fS, aC, AD, Rq, AE, Rr, AF, Rs, Rt, fT, nN int32
	var Ru, AG, Rv, Rw, Rx, nO, Ry, Rz, AH, nP, AI, AJ, AK, RA, RB, RC int32
	var hW, AL, RD, RE, RF, hX, AM, RG, AN, RH, AO, RI, RJ, de, RK, RL int32
	var RM, AP, RN, RO, AQ, AR, AS, RP, nQ, AT, AU, AV, nR, RQ, RR, df int32
	var nS, AW, AX, nT, nU, nV, AY, AZ, fU, hY, hZ, RS, fV, A0, RT, A1 int32
	var RU, RV, A2, A3, nW, A4, A5, A6, nX, A7, A8, bt, A9, Ba, RW, Bb int32
	var RX, Bc, RY, RZ, av, nY, nZ, Bd, n0, R0, R1, Be, Bf, n1, Bg, Bh int32
	var Bi, R2, n2, Bj, R3, n3, R4, R5, R6, R7, n4, Bk, Bl, Bm, dg, n5 int32
	var R8, R9, Bn, Sa, Bo, Sb, Bp, Sc, Sd, bj, Bq, Br, Se, Sf, dh, Bs int32
	var Bt, n6, Bu, Bv, Bw, n7, Sg, Sh, n8, n9, Bx, By, oa, ob, oc, Bz int32
	var BA, h0, h1, Si, Sj, Sk, Sl, Sm, Sn, BB, BC, od, BD, BE, BF, di int32
	var BG, BH, BI, So, BJ, Sp, BK, Sq, Sr, a9, BL, BM, BN, Ss, BO, St int32
	var Su, BP, Sv, Sw, BQ, BR, oe, of, og, BS, BT, Sx, Sy, Sz, fW, SA int32
	var SB, fX, BU, BV, BW, BX, BY, BZ, h2, oh, ba, bb, h3, h4, B0, bY int32
	var bZ, B1, B2, B3, B4, B5, oi, h5, h6, h7, h8, B6, b0, b1, b2, b3 int32
	var b4, b5, oj, ok, ol, om, on, oo, op, oq, or, B7, B8, B9, Ca, bu int32
	var bv, bw, bx, by, bz, Cb, os, ot, Cc, Cd, SC, Ce, SD, SE, SF, SG int32
	var SH, ou, SI, h9, ia, ov, ow, ox, Cf, Cg, Ch, Ci, Cj, Ck, ib, oy int32
	var oz, oA, oB, Cl, Cm, Cn, Co, Cp, Cq, Cr, Cs, Ct, dj, ic, Cu, Cv int32
	var Cw, Cx, Cy, b6, oC, oD, Cz, CA, fY, fZ, CB, CC, CD, CE, CF, CG int32
	var CH, CI, CJ, CK, CL, CM, CN, CO, CP, CQ, b7, oE, oF, oG, oH, CR int32
	var oI, oJ, CS, CT, CU, CV, CW, CX, CY, CZ, C0, C1, C2, C3, b8, C4 int32
	var C5, C6, C7, C8, C9, Da, Db, Dc, Dd, De, Df, Dg, Dh, Di, Dj, bc int32
	var Dk, Dl, Dm, Dn, Do, Dp, Dq, Dr, Ds, Dt, Du, Dv, Dw, Dx, Dy, Dz int32
	var DA, DB, oK, DC, DD, id, DE, DF, DG, DH, DI, DJ, an, DK, DL, ad int32
	var i, j, k, l, n, o, p, q, r, s, t, u, v, w, x, y int32
	var z, A, B, C, D, O, P, Q, SJ, b9, SK, SL, SM, SN, SO, DM int32
	var SP, oL, SQ, oM, ie, bd, DN, DO, oN, DP, DQ, DR, SR, SS, ST, SU int32
	var SV, oO, DS, DT, DU, SW, SX, SY, oP, SZ, S0, S1, S2, oQ, S3, S4 int32
	var S5, S6, S7, S8, ig, DV, DW, S9, DX, DY, DZ, D0, D1, D2, ae, dk int32
	var dl, D3, D4, D5, D6, D7, D8, D9, Ea, Eb, Ec, Ed, Ee, af, dm, dn int32
	var do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD int32
	var dE, dF, dG, dH, dI, dJ, f0, Ta, bA, Tb, Tc, Td, Te, Tf, Ef, Tg int32
	var oR, Th, oS, be, Eg, Eh, oT, Ei, Ej, Ek, Ti, Tj, Tk, Tl, Tm, oU int32
	var El, Em, En, Tn, To, Tp, oV, Tq, Tr, oW, Ts, ca, cb, cc, cd, ce int32
	var cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu int32
	var cv, cw, cx, Tt, Eo, Tu, Ep, Tv, Tw, Tx, Eq, Ty, Tz, TA, TB, dK int32
	var Er, Es, TC, Et, TD, Eu, Ev, R, ih, dL, dM, dN, dO, dP, dQ, dR int32
	var dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7 int32
	var d8, Ew, ii, Ex, Ey, Ez, EA, EB, EC, TE, TF, ij, ED, EE, EF, EG int32
	var TG, EH, TH, EI, TI, TJ, TK, EJ, TL, TM, TN, TO, d9, EK, EL, EM int32
	var EN, f1, oX, oY, S, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN int32
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, ik, EO int32
	var EP, EQ, il, ER, ES, ET, im, EU, EV, EW, in, EX, EY, io, EZ, E0 int32
	var E1, ip, E2, E3, E4, E5, TP, ea, TQ, iq, TR, E6, TS, TT, TU, E7 int32
	var TV, TW, TX, TY, a2, E8, E9, oZ, Fa, Fb, Fc, TZ, T1, T2, T3, T4 int32
	var o0, Fd, Fe, T5, T6, T7, o1, ir, Ff, Fg, Fh, Fi, Fj, Fk, is, Fl int32
	var Fm, Fn, Fo, it, Fp, Fq, Fr, Fs, Ft, Fu, Fv, Fw, Fx, Fy, Fz, FA int32
	var FB, FC, FD, FE, FF, FG, FH, FI, FJ, FK, FL, FM, FN, FO, FP, FQ int32
	var FR, FS, FT, FU, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ int32
	var cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, FV, FW, FX int32
	var iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF, iG, iH, iI, iJ int32
	var iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW, FY, iX, FZ int32
	var F0, F1, F2, F3, F4, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el int32
	var em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, cX, N int32
	var iY, iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja, jb, jc, jd int32
	var je, jf, jg, jh, ji, jj, jk, jl, jm, jn, jo, jp, jq, F5, F6, jr int32
	var F7, F8, js, F9, Ga, jt, Gb, Gc, ju, Gd, Ge, jv, Gf, Gg, Gh, o2 int32
	var eA, eB, o3, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO int32
	var eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, Gi, Gj, Gk, Gl int32
	var Gm, Gn, Go, Gp, Gq, Gr, Gs, Gt, Gu, Gv, Gw, Gx, Gy, Gz, GA, GB int32
	var GC, GD, GE, GF, GG, GH, GI, GJ, GK, GL, GM, GN, GO, GP, GQ, GR int32
	var GS, GT, GU, GV, GW, GX, GY, GZ, G2, G3, G6, G7, G8, G9, Ha, Hb int32
	var Hc, Hd int32
	_, _, _, _, _ = LF, Ok, Oo, Rx, SH
	X = 0
	He = m.G0
	b = He - 256
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = X
	o4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < o4 {
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = o4 + 1
e0:
	o5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = o5
	o6 = m.G1
	Hf = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[218])))
	jw = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[219])))
	Hg = *(*int32)(unsafe.Add(a, uint32(jw)+12))
	e1 = m.Env.X_PyDict_GetItem_KnownHash(m, Hf, jw, Hg)
	a = m.M
	if e1 == o5 {
		goto e1
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < o7 {
		goto e2
	}
	*(*int32)(unsafe.Add(a, uint32(e1))) = o7 + 1
e2:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = e1
	f2 = e1
e3:
	Hk = *(*int32)(unsafe.Add(a, uint32(f2)+4))
	Hl = m.G27
	if Hk == Hl {
		goto e4
	}
	f3 = b + 132
	f4 = -2147483648
y:
	pe = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = pe
	Hm = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Hm
	Hn = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Ho = Fn4931(m, Hn, f3, f4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = Ho
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if f5 == pe {
		goto z
	}
	pf = *(*int32)(unsafe.Add(a, uint32(f5)))
	if 1073741823 < pf {
		goto z
	}
	pg = pf + -1
	*(*int32)(unsafe.Add(a, uint32(f5))) = pg
	if pg != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f5)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	jD = *(*int32)(unsafe.Add(a, uint32(b)+244))
	ph = *(*int32)(unsafe.Add(a, uint32(jD)))
	if 1073741823 < ph {
		goto bp
	}
	pi = ph + -1
	*(*int32)(unsafe.Add(a, uint32(jD))) = pi
	if pi != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, jD)
	a = m.M
bp:
	pj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = pj
	aq = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if aq != 0 {
		goto e5
	}
	jE = pj
bq:
	E = 0
	iY = l1
	iZ = E
	i0 = jE
	i1 = E
	i2 = E
	i3 = 1500
	i4 = E
	i5 = E
	i6 = E
	i7 = E
	i8 = E
	i9 = E
	ja = E
	jb = E
	jc = E
	jd = E
	je = E
	jf = E
	jg = E
	jh = E
	ji = E
	jj = E
	jk = E
	jl = E
	jm = E
	jn = E
	jo = E
	jp = E
A:
	jq = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if jq == 0 {
		goto B
	}
	F5 = *(*int32)(unsafe.Add(a, uint32(jq)))
	if 1073741823 < F5 {
		goto B
	}
	F6 = F5 + -1
	*(*int32)(unsafe.Add(a, uint32(jq))) = F6
	if F6 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, jq)
	a = m.M
B:
	jr = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if jr == 0 {
		goto C
	}
	F7 = *(*int32)(unsafe.Add(a, uint32(jr)))
	if 1073741823 < F7 {
		goto C
	}
	F8 = F7 + -1
	*(*int32)(unsafe.Add(a, uint32(jr))) = F8
	if F8 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, jr)
	a = m.M
C:
	js = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if js == 0 {
		goto D
	}
	F9 = *(*int32)(unsafe.Add(a, uint32(js)))
	if 1073741823 < F9 {
		goto D
	}
	Ga = F9 + -1
	*(*int32)(unsafe.Add(a, uint32(js))) = Ga
	if Ga != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, js)
	a = m.M
D:
	jt = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if jt == 0 {
		goto E
	}
	Gb = *(*int32)(unsafe.Add(a, uint32(jt)))
	if 1073741823 < Gb {
		goto E
	}
	Gc = Gb + -1
	*(*int32)(unsafe.Add(a, uint32(jt))) = Gc
	if Gc != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, jt)
	a = m.M
E:
	ju = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if ju == 0 {
		goto F
	}
	Gd = *(*int32)(unsafe.Add(a, uint32(ju)))
	if 1073741823 < Gd {
		goto F
	}
	Ge = Gd + -1
	*(*int32)(unsafe.Add(a, uint32(ju))) = Ge
	if Ge != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ju)
	a = m.M
F:
	jv = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if jv == 0 {
		goto G
	}
	Gf = *(*int32)(unsafe.Add(a, uint32(jv)))
	if 1073741823 < Gf {
		goto G
	}
	Gg = Gf + -1
	*(*int32)(unsafe.Add(a, uint32(jv))) = Gg
	if Gg != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, jv)
	a = m.M
G:
	Gh = m.G1
	Fn4944(m, Gh+75185, i3, Gh+3579)
	a = m.M
	o2 = 0
	eA = iY
	eB = iZ
	o3 = b
	eC = i0
	eD = i1
	eE = i2
	eF = i4
	eG = i5
	eH = i6
	eI = i7
	eJ = i8
	eK = i9
	eL = ja
	eM = jb
	eN = jc
	eO = jd
	eP = je
	eQ = jf
	eR = jg
	eS = jh
	eT = ji
	eU = jj
	eV = jk
	eW = jl
	eX = jm
	eY = jn
	eZ = jo
	e0 = jp
br:
	if eE == 0 {
		goto H
	}
	Gi = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < Gi {
		goto H
	}
	Gj = Gi + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = Gj
	if Gj != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
H:
	if eD == 0 {
		goto I
	}
	Gk = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < Gk {
		goto I
	}
	Gl = Gk + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = Gl
	if Gl != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
I:
	if e0 == 0 {
		goto J
	}
	Gm = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < Gm {
		goto J
	}
	Gn = Gm + -1
	*(*int32)(unsafe.Add(a, uint32(e0))) = Gn
	if Gn != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e0)
	a = m.M
J:
	if eZ == 0 {
		goto K
	}
	Go = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < Go {
		goto K
	}
	Gp = Go + -1
	*(*int32)(unsafe.Add(a, uint32(eZ))) = Gp
	if Gp != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, eZ)
	a = m.M
K:
	if eB == 0 {
		goto L
	}
	Gq = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < Gq {
		goto L
	}
	Gr = Gq + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = Gr
	if Gr != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
L:
	if eY == 0 {
		goto M
	}
	Gs = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < Gs {
		goto M
	}
	Gt = Gs + -1
	*(*int32)(unsafe.Add(a, uint32(eY))) = Gt
	if Gt != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, eY)
	a = m.M
M:
	if eX == 0 {
		goto N
	}
	Gu = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < Gu {
		goto N
	}
	Gv = Gu + -1
	*(*int32)(unsafe.Add(a, uint32(eX))) = Gv
	if Gv != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
N:
	if eW == 0 {
		goto O
	}
	Gw = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < Gw {
		goto O
	}
	Gx = Gw + -1
	*(*int32)(unsafe.Add(a, uint32(eW))) = Gx
	if Gx != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, eW)
	a = m.M
O:
	if eV == 0 {
		goto P
	}
	Gy = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < Gy {
		goto P
	}
	Gz = Gy + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = Gz
	if Gz != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
P:
	if eU == 0 {
		goto Q
	}
	GA = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < GA {
		goto Q
	}
	GB = GA + -1
	*(*int32)(unsafe.Add(a, uint32(eU))) = GB
	if GB != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, eU)
	a = m.M
Q:
	if eT == 0 {
		goto R
	}
	GC = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < GC {
		goto R
	}
	GD = GC + -1
	*(*int32)(unsafe.Add(a, uint32(eT))) = GD
	if GD != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
R:
	if eS == 0 {
		goto S
	}
	GE = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < GE {
		goto S
	}
	GF = GE + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = GF
	if GF != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
S:
	if eR == 0 {
		goto T
	}
	GG = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < GG {
		goto T
	}
	GH = GG + -1
	*(*int32)(unsafe.Add(a, uint32(eR))) = GH
	if GH != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, eR)
	a = m.M
T:
	if eQ == 0 {
		goto U
	}
	GI = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < GI {
		goto U
	}
	GJ = GI + -1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = GJ
	if GJ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
U:
	if eP == 0 {
		goto V
	}
	GK = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < GK {
		goto V
	}
	GL = GK + -1
	*(*int32)(unsafe.Add(a, uint32(eP))) = GL
	if GL != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, eP)
	a = m.M
V:
	if eO == 0 {
		goto W
	}
	GM = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < GM {
		goto W
	}
	GN = GM + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = GN
	if GN != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
W:
	if eN == 0 {
		goto X
	}
	GO = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < GO {
		goto X
	}
	GP = GO + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = GP
	if GP != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
X:
	if eM == 0 {
		goto Y
	}
	GQ = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < GQ {
		goto Y
	}
	GR = GQ + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = GR
	if GR != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
Y:
	if eL == 0 {
		goto Z
	}
	GS = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < GS {
		goto Z
	}
	GT = GS + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = GT
	if GT != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
Z:
	if eK == 0 {
		goto aa
	}
	GU = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < GU {
		goto aa
	}
	GV = GU + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = GV
	if GV != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
aa:
	if eJ == 0 {
		goto ab
	}
	GW = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < GW {
		goto ab
	}
	GX = GW + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = GX
	if GX != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
ab:
	if eI == 0 {
		goto ac
	}
	GY = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < GY {
		goto ac
	}
	GZ = GY + -1
	*(*int32)(unsafe.Add(a, uint32(eI))) = GZ
	if GZ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
ac:
	if eH == 0 {
		goto ad
	}
	G2 = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < G2 {
		goto ad
	}
	G3 = G2 + -1
	*(*int32)(unsafe.Add(a, uint32(eH))) = G3
	if G3 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
ad:
	if eG == 0 {
		goto ae
	}
	G6 = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < G6 {
		goto ae
	}
	G7 = G6 + -1
	*(*int32)(unsafe.Add(a, uint32(eG))) = G7
	if G7 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, eG)
	a = m.M
ae:
	if eF == 0 {
		goto af
	}
	G8 = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < G8 {
		goto af
	}
	G9 = G8 + -1
	*(*int32)(unsafe.Add(a, uint32(eF))) = G9
	if G9 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
af:
	if eC == 0 {
		goto ag
	}
	Ha = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < Ha {
		goto ag
	}
	Hb = Ha + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = Hb
	if Hb != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
ag:
	if eA == 0 {
		goto ah
	}
	Hc = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < Hc {
		goto ah
	}
	Hd = Hc + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = Hd
	if Hd != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
ah:
	m.G0 = o3 + 256
	return o2
e5:
	jF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = jF
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = jF
	pk = m.G1
	Hp = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[218])))
	jG = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[220])))
	Hq = *(*int32)(unsafe.Add(a, uint32(jG)+12))
	e2 = m.Env.X_PyDict_GetItem_KnownHash(m, Hp, jG, Hq)
	a = m.M
	if e2 == jF {
		goto e6
	}
	pl = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < pl {
		goto e7
	}
	*(*int32)(unsafe.Add(a, uint32(e2))) = pl + 1
e7:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = e2
	f6 = e2
e8:
	Hu = m.G1
	po = *(*int32)(unsafe.Add(a, uint32(Hu)+uint32(_consts[221])))
	Hv = *(*int32)(unsafe.Add(a, uint32(f6)+4))
	pp = *(*int32)(unsafe.Add(a, uint32(Hv)+72))
	if pp == 0 {
		goto e9
	}
	Hw = m.T0[pp].(func(*base.Module, int32, int32) int32)(m, f6, po)
	a = m.M
	jI = Hw
fa:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = jI
	pq = 1502
	if jI != 0 {
		goto fb
	}
	ga = 0
	gb = pq
ai:
	H = 0
	iY = l1
	iZ = H
	i0 = ga
	i1 = H
	i2 = aq
	i3 = gb
	i4 = H
	i5 = H
	i6 = H
	i7 = H
	i8 = H
	i9 = H
	ja = H
	jb = H
	jc = H
	jd = H
	je = H
	jf = H
	jg = H
	jh = H
	ji = H
	jj = H
	jk = H
	jl = H
	jm = H
	jn = H
	jo = H
	jp = H
	goto A
e1:
	o8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if o8 == 0 {
		goto bs
	}
	Hh = m.G13
	Hi = *(*int32)(unsafe.Add(a, uint32(Hh)))
	Hj = m.Env.PyErr_GivenExceptionMatches(m, o8, Hi)
	a = m.M
	if Hj != 0 {
		goto fc
	}
	o9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = o9
	jE = o9
	goto bq
bs:
	jx = Fn4947(m, jw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = jx
	if jx != 0 {
		f2 = jx
		goto e3
	}
	jE = 0
	goto bq
fc:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bs
e4:
	jy = *(*int32)(unsafe.Add(a, uint32(f2)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = jy
	jz = *(*int32)(unsafe.Add(a, uint32(f2)+8))
	pa = *(*int32)(unsafe.Add(a, uint32(jy)))
	if 1073741823 < pa {
		goto fd
	}
	*(*int32)(unsafe.Add(a, uint32(jy))) = pa + 1
fd:
	pb = *(*int32)(unsafe.Add(a, uint32(jz)))
	if 1073741823 < pb {
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(jz))) = pb + 1
fe:
	jA = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = jz
	jB = 1
	jC = b + 128
	pc = *(*int32)(unsafe.Add(a, uint32(jA)))
	if 1073741823 < pc {
		f3 = jC
		f4 = jB
		goto y
	}
	pd = pc + -1
	*(*int32)(unsafe.Add(a, uint32(jA))) = pd
	if pd != 0 {
		f3 = jC
		f4 = jB
		goto y
	}
	m.Env.X_Py_Dealloc(m, jA)
	a = m.M
	f3 = jC
	f4 = jB
	goto y
ff:
	pC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = pC
	HD = m.G1
	pD = *(*int32)(unsafe.Add(a, uint32(HD)+uint32(_consts[222])))
	HE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	pE = *(*int32)(unsafe.Add(a, uint32(HE)+72))
	if pE == pC {
		goto fg
	}
	HF = m.T0[pE].(func(*base.Module, int32, int32) int32)(m, l0, pD)
	a = m.M
	bB = HF
fh:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bB
	pF = 1504
	if bB != 0 {
		goto fi
	}
	cX = 0
e:
	N = 0
	iY = l1
	iZ = N
	i0 = cX
	i1 = a3
	i2 = aq
	i3 = pF
	i4 = N
	i5 = N
	i6 = N
	i7 = N
	i8 = N
	i9 = N
	ja = N
	jb = N
	jc = N
	jd = N
	je = N
	jf = N
	jg = N
	jh = N
	ji = N
	jj = N
	jk = N
	jl = N
	jm = N
	jn = N
	jo = N
	jp = N
	goto A
e6:
	pm = m.Env.PyErr_Occurred(m)
	a = m.M
	if pm == 0 {
		goto bt
	}
	Hr = m.G13
	Hs = *(*int32)(unsafe.Add(a, uint32(Hr)))
	Ht = m.Env.PyErr_GivenExceptionMatches(m, pm, Hs)
	a = m.M
	if Ht != 0 {
		goto fj
	}
	pn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = pn
	ga = pn
	gb = 1502
	goto ai
bt:
	jH = Fn4947(m, jG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = jH
	if jH != 0 {
		f6 = jH
		goto e8
	}
	ga = 0
	gb = 1502
	goto ai
fj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bt
e9:
	Hx = m.Env.PyObject_GetAttr(m, f6, po)
	a = m.M
	jI = Hx
	goto fa
fb:
	jJ = *(*int32)(unsafe.Add(a, uint32(b)+248))
	pr = *(*int32)(unsafe.Add(a, uint32(jJ)))
	if 1073741823 < pr {
		goto bu
	}
	ps = pr + -1
	*(*int32)(unsafe.Add(a, uint32(jJ))) = ps
	if ps != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, jJ)
	a = m.M
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	jK = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Hy = *(*int32)(unsafe.Add(a, uint32(jK)+4))
	Hz = m.G27
	if Hy == Hz {
		goto fk
	}
	f7 = b + 132
	f8 = -2147483646
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l1
	HA = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = HA
	HB = *(*int32)(unsafe.Add(a, uint32(b)+240))
	HC = Fn4931(m, HB, f7, f8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = HC
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if f9 == 0 {
		goto ak
	}
	px = *(*int32)(unsafe.Add(a, uint32(f9)))
	if 1073741823 < px {
		goto ak
	}
	py = px + -1
	*(*int32)(unsafe.Add(a, uint32(f9))) = py
	if py != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, f9)
	a = m.M
ak:
	pz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = pz
	jQ = *(*int32)(unsafe.Add(a, uint32(b)+240))
	pA = *(*int32)(unsafe.Add(a, uint32(jQ)))
	if 1073741823 < pA {
		goto bv
	}
	pB = pA + -1
	*(*int32)(unsafe.Add(a, uint32(jQ))) = pB
	if pB != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, jQ)
	a = m.M
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if a3 != 0 {
		goto ff
	}
	ga = pz
	gb = pq
	goto ai
fk:
	jL = *(*int32)(unsafe.Add(a, uint32(jK)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = jL
	jM = *(*int32)(unsafe.Add(a, uint32(jK)+8))
	pt = *(*int32)(unsafe.Add(a, uint32(jL)))
	if 1073741823 < pt {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(jL))) = pt + 1
fl:
	pu = *(*int32)(unsafe.Add(a, uint32(jM)))
	if 1073741823 < pu {
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(jM))) = pu + 1
fm:
	jN = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = jM
	jO = 3
	jP = b + 128
	pv = *(*int32)(unsafe.Add(a, uint32(jN)))
	if 1073741823 < pv {
		f7 = jP
		f8 = jO
		goto aj
	}
	pw = pv + -1
	*(*int32)(unsafe.Add(a, uint32(jN))) = pw
	if pw != 0 {
		f7 = jP
		f8 = jO
		goto aj
	}
	m.Env.X_Py_Dealloc(m, jN)
	a = m.M
	f7 = jP
	f8 = jO
	goto aj
fg:
	HG = m.Env.PyObject_GetAttr(m, l0, pD)
	a = m.M
	bB = HG
	goto fh
fi:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bB
	pG = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < pG {
		pH = bB
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = pG + 1
	HH = *(*int32)(unsafe.Add(a, uint32(b)+240))
	pH = HH
fn:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = pH
	HI = m.G1
	HJ = *(*int32)(unsafe.Add(a, uint32(HI)+uint32(_consts[223])))
	pI = 0
	HK = m.Env.PyObject_VectorcallMethod(m, HJ, b+128, int32(-2147483646), pI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = HK
	gc = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if gc == pI {
		goto al
	}
	pJ = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < pJ {
		goto al
	}
	pK = pJ + -1
	*(*int32)(unsafe.Add(a, uint32(gc))) = pK
	if pK != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, gc)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	jR = *(*int32)(unsafe.Add(a, uint32(b)+244))
	pL = *(*int32)(unsafe.Add(a, uint32(jR)))
	if 1073741823 < pL {
		goto bw
	}
	pM = pL + -1
	*(*int32)(unsafe.Add(a, uint32(jR))) = pM
	if pM != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, jR)
	a = m.M
bw:
	e3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = e3
	jS = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if jS == e3 {
		cX = e3
		goto e
	}
	HL = m.G1
	pN = *(*int32)(unsafe.Add(a, uint32(jS)+4))
	pO = *(*int32)(unsafe.Add(a, uint32(HL)+uint32(_consts[224])))
	bC = m.Env.X_PyType_Lookup(m, pN, pO)
	a = m.M
	if bC == 0 {
		goto fo
	}
	HM = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	pP = *(*int32)(unsafe.Add(a, uint32(HM)+136))
	if pP != 0 {
		goto fp
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < pQ {
		J = bC
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = pQ + 1
	J = bC
bx:
	pS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = pS
	HP = m.G1
	pT = *(*int32)(unsafe.Add(a, uint32(b)+252))
	pU = *(*int32)(unsafe.Add(a, uint32(pT)+4))
	pV = *(*int32)(unsafe.Add(a, uint32(HP)+uint32(_consts[225])))
	bD = m.Env.X_PyType_Lookup(m, pU, pV)
	a = m.M
	if bD == pS {
		goto fq
	}
	pW = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	pX = *(*int32)(unsafe.Add(a, uint32(pW)+136))
	if pX != 0 {
		goto fr
	}
	pY = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < pY {
		goto fs
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = pY + 1
fs:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bD
	jT = bD
	pZ = pW
ft:
	HR = m.G27
	if pZ == HR {
		goto fu
	}
	ge = b + 132
	gf = -2147483648
am:
	p4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = p4
	HS = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = HS
	HT = *(*int32)(unsafe.Add(a, uint32(b)+248))
	HU = Fn4931(m, HT, ge, gf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = HU
	gg = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if gg == p4 {
		goto an
	}
	p5 = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < p5 {
		goto an
	}
	p6 = p5 + -1
	*(*int32)(unsafe.Add(a, uint32(gg))) = p6
	if p6 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, gg)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	jZ = *(*int32)(unsafe.Add(a, uint32(b)+248))
	p7 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	if 1073741823 < p7 {
		goto by
	}
	p8 = p7 + -1
	*(*int32)(unsafe.Add(a, uint32(jZ))) = p8
	if p8 != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, jZ)
	a = m.M
by:
	p9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = p9
	gh = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if gh == p9 {
		goto ao
	}
	qa = *(*int32)(unsafe.Add(a, uint32(gh)))
	if 1073741823 < qa {
		goto bz
	}
	qb = qa + -1
	*(*int32)(unsafe.Add(a, uint32(gh))) = qb
	if qb != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, gh)
	a = m.M
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	j0 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	qc = *(*int32)(unsafe.Add(a, uint32(j0)))
	if 1073741823 < qc {
		goto bA
	}
	qd = qc + -1
	*(*int32)(unsafe.Add(a, uint32(j0))) = qd
	if qd != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, j0)
	a = m.M
bA:
	qe = 4
	a4 = b + 132
	bk = b + 84
	qf = b + 80 | qe
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	e4 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	HV = *(*int32)(unsafe.Add(a, uint32(e4)+92))
	j1 = HV
fv:
	bE = *(*int32)(unsafe.Add(a, uint32(j1)))
	if bE == 0 {
		goto fw
	}
	HW = m.G5
	if bE != HW {
		goto fx
	}
fw:
	qg = *(*int32)(unsafe.Add(a, uint32(j1)+4))
	if qg != 0 {
		j1 = qg
		goto fv
	}
	j2 = 0
	e5 = j2
	aw = j2
	ax = j2
fy:
	HY = m.G1
	qj = *(*int32)(unsafe.Add(a, uint32(HY)+uint32(_consts[226])))
	HZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	qk = *(*int32)(unsafe.Add(a, uint32(HZ)+72))
	if qk == 0 {
		goto fz
	}
	H0 = m.T0[qk].(func(*base.Module, int32, int32) int32)(m, l0, qj)
	a = m.M
	bF = H0
fA:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bF
	gi = 0
	if bF == gi {
		f1 = gi
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bF
	ql = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < ql {
		qm = bF
		goto fB
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = ql + 1
	H2 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	qm = H2
fB:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = qm
	H3 = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(H3)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = e6
	if e6 == 0 {
		f1 = gi
		goto j
	}
	qn = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < qn {
		qo = e6
		goto fC
	}
	*(*int32)(unsafe.Add(a, uint32(e6))) = qn + 1
	H4 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	qo = H4
fC:
	H5 = m.G1
	H6 = *(*int32)(unsafe.Add(a, uint32(H5)+uint32(_consts[228])))
	H7 = m.Env.PyObject_VectorcallMethod(m, H6, b+128, int32(-2147483647), qo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = H7
	gj = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if gj == 0 {
		goto ap
	}
	qp = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < qp {
		goto ap
	}
	qq = qp + -1
	*(*int32)(unsafe.Add(a, uint32(gj))) = qq
	if qq != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, gj)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	qr = *(*int32)(unsafe.Add(a, uint32(j4)))
	if 1073741823 < qr {
		goto bB
	}
	qs = qr + -1
	*(*int32)(unsafe.Add(a, uint32(j4))) = qs
	if qs != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, j4)
	a = m.M
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	qt = *(*int32)(unsafe.Add(a, uint32(j5)))
	if 1073741823 < qt {
		goto bC
	}
	qu = qt + -1
	*(*int32)(unsafe.Add(a, uint32(j5))) = qu
	if qu != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, j5)
	a = m.M
bC:
	qv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = qv
	j6 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if j6 == qv {
		f1 = gi
		goto j
	}
	H8 = m.G1
	qw = *(*int32)(unsafe.Add(a, uint32(j6)+4))
	qx = *(*int32)(unsafe.Add(a, uint32(H8)+uint32(_consts[224])))
	bG = m.Env.X_PyType_Lookup(m, qw, qx)
	a = m.M
	if bG == 0 {
		goto fD
	}
	H9 = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	qy = *(*int32)(unsafe.Add(a, uint32(H9)+136))
	if qy != 0 {
		goto fE
	}
	qz = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < qz {
		ag = bG
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = qz + 1
	ag = bG
bD:
	qD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = qD
	Ie = m.G1
	qE = *(*int32)(unsafe.Add(a, uint32(b)+252))
	qF = *(*int32)(unsafe.Add(a, uint32(qE)+4))
	qG = *(*int32)(unsafe.Add(a, uint32(Ie)+uint32(_consts[225])))
	bH = m.Env.X_PyType_Lookup(m, qF, qG)
	a = m.M
	if bH == qD {
		goto fF
	}
	qH = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	qI = *(*int32)(unsafe.Add(a, uint32(qH)+136))
	if qI != 0 {
		goto fG
	}
	qJ = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < qJ {
		goto fH
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = qJ + 1
fH:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bH
	j8 = bH
	qK = qH
fI:
	Ig = m.G27
	if qK == Ig {
		goto fJ
	}
	gl = -2147483648
	gm = a4
aq:
	qP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = qP
	Ih = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Ih
	Ii = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Ij = Fn4931(m, Ii, gm, gl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = Ij
	gn = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if gn == qP {
		goto ar
	}
	qQ = *(*int32)(unsafe.Add(a, uint32(gn)))
	if 1073741823 < qQ {
		goto ar
	}
	qR = qQ + -1
	*(*int32)(unsafe.Add(a, uint32(gn))) = qR
	if qR != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, gn)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	ke = *(*int32)(unsafe.Add(a, uint32(b)+244))
	qS = *(*int32)(unsafe.Add(a, uint32(ke)))
	if 1073741823 < qS {
		goto bE
	}
	qT = qS + -1
	*(*int32)(unsafe.Add(a, uint32(ke))) = qT
	if qT != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, ke)
	a = m.M
bE:
	qU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = qU
	qV = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if qV == qU {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = qV
	kf = *(*int32)(unsafe.Add(a, uint32(b)+252))
	qW = *(*int32)(unsafe.Add(a, uint32(kf)))
	if 1073741823 < qW {
		goto bF
	}
	qX = qW + -1
	*(*int32)(unsafe.Add(a, uint32(kf))) = qX
	if qX != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, kf)
	a = m.M
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	e7 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Ik = *(*int32)(unsafe.Add(a, uint32(e7)+92))
	kg = Ik
fK:
	bI = *(*int32)(unsafe.Add(a, uint32(kg)))
	if bI == 0 {
		goto fL
	}
	Il = m.G5
	if bI != Il {
		goto fM
	}
fL:
	qY = *(*int32)(unsafe.Add(a, uint32(kg)+4))
	if qY != 0 {
		kg = qY
		goto fK
	}
	kh = 0
	bl = kh
	e8 = kh
	bm = kh
fN:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+244))
	q1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = q1
	In = m.G5
	if bf == In {
		goto fO
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < q2 {
		goto fP
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = q2 + 1
fP:
	R = 0
	ih = bf
	dL = l1
	dM = R
	dN = R
	dO = R
	dP = R
	dQ = R
	dR = R
	dS = R
	dT = R
	dU = R
	dV = R
	dW = R
	dX = R
	dY = R
	dZ = R
	d0 = R
	d1 = R
	d2 = R
	d3 = R
	d4 = R
	d5 = R
	d6 = R
	d7 = R
	d8 = q1
fQ:
	Ew = *(*int32)(unsafe.Add(a, uint32(e7)+92))
	ii = *(*int32)(unsafe.Add(a, uint32(Ew)))
	*(*int32)(unsafe.Add(a, uint32(Ew))) = e8
	if ii == 0 {
		goto at
	}
	Ex = *(*int32)(unsafe.Add(a, uint32(ii)))
	if 1073741823 < Ex {
		goto at
	}
	Ey = Ex + -1
	*(*int32)(unsafe.Add(a, uint32(ii))) = Ey
	if Ey != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ii)
	a = m.M
at:
	if bl == 0 {
		goto au
	}
	Ez = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < Ez {
		goto au
	}
	EA = Ez + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = EA
	if EA != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
au:
	if bm == 0 {
		goto av
	}
	EB = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < EB {
		goto av
	}
	EC = EB + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = EC
	if EC != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
av:
	TE = m.G1
	TF = *(*int32)(unsafe.Add(a, uint32(TE)+uint32(_consts[229])))
	ij = Fn4980(m, ag, TF)
	a = m.M
	ED = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ED {
		goto bG
	}
	EE = ED + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = EE
	if EE != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bG:
	if ij == 0 {
		aD = dL
		aE = dM
		aF = dN
		aG = dO
		aH = dP
		aI = dQ
		aJ = dR
		aK = dS
		aL = dT
		aM = dU
		aN = dV
		aO = dW
		aP = dX
		aQ = dY
		aR = dZ
		aS = d0
		aT = d1
		aU = d2
		aV = d3
		aW = d4
		aX = d5
		aY = d6
		aZ = d7
		a0 = bf
		a1 = d8
		goto o
	}
	EF = *(*int32)(unsafe.Add(a, uint32(ij)))
	if 1073741823 < EF {
		goto bH
	}
	EG = EF + -1
	*(*int32)(unsafe.Add(a, uint32(ij))) = EG
	if EG != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, ij)
	a = m.M
bH:
	Fn5258(m, e4, ax, e5, aw)
	a = m.M
	TG = m.G1
	EH = *(*int32)(unsafe.Add(a, uint32(TG)+uint32(_consts[229])))
	TH = *(*int32)(unsafe.Add(a, uint32(J)+4))
	EI = *(*int32)(unsafe.Add(a, uint32(TH)+64))
	if EI != 0 {
		goto fR
	}
	TI = m.Env.PyObject_Call(m, J, EH, int32(0))
	a = m.M
	d9 = TI
bI:
	EK = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < EK {
		goto bJ
	}
	EL = EK + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = EL
	if EL != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bJ:
	if d9 == 0 {
		eb = dL
		ec = dM
		ed = dN
		ee = dO
		ef = dP
		eg = dQ
		eh = dR
		ei = dS
		ej = dT
		ek = dU
		el = dV
		em = dW
		en = dX
		eo = dY
		ep = dZ
		eq = d0
		er = d1
		es = d2
		et = d3
		eu = d4
		ev = d5
		ew = d6
		ex = d7
		ey = bf
		ez = d8
		goto f
	}
	EM = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < EM {
		iu = ih
		iv = dL
		iw = dM
		ix = b
		iy = a3
		iz = aq
		iA = dN
		iB = dO
		iC = dP
		iD = dQ
		iE = dR
		iF = dS
		iG = dT
		iH = dU
		iI = dV
		iJ = dW
		iK = dX
		iL = dY
		iM = dZ
		iN = d0
		iO = d1
		iP = d2
		iQ = d3
		iR = d4
		iS = d5
		iT = d6
		iU = d7
		iV = bf
		iW = d8
		goto p
	}
	EN = EM + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = EN
	if EN != 0 {
		iu = ih
		iv = dL
		iw = dM
		ix = b
		iy = a3
		iz = aq
		iA = dN
		iB = dO
		iC = dP
		iD = dQ
		iE = dR
		iF = dS
		iG = dT
		iH = dU
		iI = dV
		iJ = dW
		iK = dX
		iL = dY
		iM = dZ
		iN = d0
		iO = d1
		iP = d2
		iQ = d3
		iR = d4
		iS = d5
		iT = d6
		iU = d7
		iV = bf
		iW = d8
		goto p
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
	o2 = ih
	eA = dL
	eB = dM
	o3 = b
	eC = d8
	eD = a3
	eE = aq
	eF = dN
	eG = dO
	eH = dP
	eI = dQ
	eJ = dR
	eK = dS
	eL = dT
	eM = dU
	eN = dV
	eO = dW
	eP = dX
	eQ = dY
	eR = dZ
	eS = d0
	eT = d1
	eU = d2
	eV = d3
	eW = d4
	eX = d5
	eY = d6
	eZ = d7
	e0 = bf
	goto br
fp:
	pR = m.T0[pP].(func(*base.Module, int32, int32, int32) int32)(m, bC, jS, pN)
	a = m.M
	if pR == 0 {
		cX = e3
		goto e
	}
	J = pR
	goto bx
fo:
	HN = m.G4
	HO = *(*int32)(unsafe.Add(a, uint32(HN)))
	m.Env.PyErr_SetObject(m, HO, pO)
	a = m.M
	cX = e3
	goto e
f:
	iY = eb
	iZ = ec
	i0 = ez
	i1 = a3
	i2 = aq
	i3 = pF
	i4 = ed
	i5 = ee
	i6 = ef
	i7 = eg
	i8 = eh
	i9 = ei
	ja = ej
	jb = ek
	jc = el
	jd = em
	je = en
	jf = eo
	jg = ep
	jh = eq
	ji = er
	jj = es
	jk = et
	jl = eu
	jm = ev
	jn = ew
	jo = ex
	jp = ey
	goto A
q:
	FY = *(*int32)(unsafe.Add(a, uint32(e4)+92))
	iX = *(*int32)(unsafe.Add(a, uint32(FY)))
	*(*int32)(unsafe.Add(a, uint32(FY))) = e5
	if iX == 0 {
		goto aw
	}
	FZ = *(*int32)(unsafe.Add(a, uint32(iX)))
	if 1073741823 < FZ {
		goto aw
	}
	F0 = FZ + -1
	*(*int32)(unsafe.Add(a, uint32(iX))) = F0
	if F0 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, iX)
	a = m.M
aw:
	if ax == 0 {
		goto ax
	}
	F1 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < F1 {
		goto ax
	}
	F2 = F1 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = F2
	if F2 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ax:
	if aw == 0 {
		eb = aD
		ec = aE
		ed = aF
		ee = aG
		ef = aH
		eg = aI
		eh = aJ
		ei = aK
		ej = aL
		ek = aM
		el = aN
		em = aO
		en = aP
		eo = aQ
		ep = aR
		eq = aS
		er = aT
		es = aU
		et = aV
		eu = aW
		ev = aX
		ew = aY
		ex = aZ
		ey = a0
		ez = a1
		goto f
	}
	F3 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < F3 {
		eb = aD
		ec = aE
		ed = aF
		ee = aG
		ef = aH
		eg = aI
		eh = aJ
		ei = aK
		ej = aL
		ek = aM
		el = aN
		em = aO
		en = aP
		eo = aQ
		ep = aR
		eq = aS
		er = aT
		es = aU
		et = aV
		eu = aW
		ev = aX
		ew = aY
		ex = aZ
		ey = a0
		ez = a1
		goto f
	}
	F4 = F3 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = F4
	if F4 != 0 {
		eb = aD
		ec = aE
		ed = aF
		ee = aG
		ef = aH
		eg = aI
		eh = aJ
		ei = aK
		ej = aL
		ek = aM
		el = aN
		em = aO
		en = aP
		eo = aQ
		ep = aR
		eq = aS
		er = aT
		es = aU
		et = aV
		eu = aW
		ev = aX
		ew = aY
		ex = aZ
		ey = a0
		ez = a1
		goto f
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	eb = aD
	ec = aE
	ed = aF
	ee = aG
	ef = aH
	eg = aI
	eh = aJ
	ei = aK
	ej = aL
	ek = aM
	el = aN
	em = aO
	en = aP
	eo = aQ
	ep = aR
	eq = aS
	er = aT
	es = aU
	et = aV
	eu = aW
	ev = aX
	ew = aY
	ex = aZ
	ey = a0
	ez = a1
	goto f
p:
	o2 = iu
	eA = iv
	eB = iw
	o3 = ix
	eC = iW
	eD = iy
	eE = iz
	eF = iA
	eG = iB
	eH = iC
	eI = iD
	eJ = iE
	eK = iF
	eL = iG
	eM = iH
	eN = iI
	eO = iJ
	eP = iK
	eQ = iL
	eR = iM
	eS = iN
	eT = iO
	eU = iP
	eV = iQ
	eW = iR
	eX = iS
	eY = iT
	eZ = iU
	e0 = iV
	goto br
g:
	FV = m.G5
	FW = *(*int32)(unsafe.Add(a, uint32(FV)))
	if 1073741823 < FW {
		iu = FV
		iv = cy
		iw = cz
		ix = b
		iy = a3
		iz = aq
		iA = cA
		iB = cB
		iC = cC
		iD = cD
		iE = cE
		iF = cF
		iG = cG
		iH = cH
		iI = cI
		iJ = cJ
		iK = cK
		iL = cL
		iM = cM
		iN = cN
		iO = cO
		iP = cP
		iQ = cQ
		iR = cR
		iS = cS
		iT = cT
		iU = cU
		iV = cV
		iW = cW
		goto p
	}
	FX = m.G5
	*(*int32)(unsafe.Add(a, uint32(FX))) = FW + 1
	iu = FX
	iv = cy
	iw = cz
	ix = b
	iy = a3
	iz = aq
	iA = cA
	iB = cB
	iC = cC
	iD = cD
	iE = cE
	iF = cF
	iG = cG
	iH = cH
	iI = cI
	iJ = cJ
	iK = cK
	iL = cL
	iM = cM
	iN = cN
	iO = cO
	iP = cP
	iQ = cQ
	iR = cR
	iS = cS
	iT = cT
	iU = cU
	iV = cV
	iW = cW
	goto p
bK:
	m.Env.X_Py_Dealloc(m, FT)
	a = m.M
	cy = Fv
	cz = Fw
	cA = Fx
	cB = Fy
	cC = Fz
	cD = FA
	cE = FB
	cF = FC
	cG = FD
	cH = FE
	cI = FF
	cJ = FG
	cK = FH
	cL = FI
	cM = FJ
	cN = FK
	cO = FL
	cP = FM
	cQ = FN
	cR = FO
	cS = FP
	cT = FQ
	cU = FR
	cV = FS
	cW = FU
	goto g
o:
	ik = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if ik == 0 {
		goto ay
	}
	EO = *(*int32)(unsafe.Add(a, uint32(ik)))
	if 1073741823 < EO {
		goto ay
	}
	EP = EO + -1
	*(*int32)(unsafe.Add(a, uint32(ik))) = EP
	if EP != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ik)
	a = m.M
ay:
	EQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = EQ
	il = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if il == EQ {
		goto az
	}
	ER = *(*int32)(unsafe.Add(a, uint32(il)))
	if 1073741823 < ER {
		goto az
	}
	ES = ER + -1
	*(*int32)(unsafe.Add(a, uint32(il))) = ES
	if ES != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, il)
	a = m.M
az:
	ET = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ET
	im = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if im == ET {
		goto aA
	}
	EU = *(*int32)(unsafe.Add(a, uint32(im)))
	if 1073741823 < EU {
		goto aA
	}
	EV = EU + -1
	*(*int32)(unsafe.Add(a, uint32(im))) = EV
	if EV != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, im)
	a = m.M
aA:
	EW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = EW
	in = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if in == EW {
		goto aB
	}
	EX = *(*int32)(unsafe.Add(a, uint32(in)))
	if 1073741823 < EX {
		goto aB
	}
	EY = EX + -1
	*(*int32)(unsafe.Add(a, uint32(in))) = EY
	if EY != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, in)
	a = m.M
aB:
	io = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if io == 0 {
		goto aC
	}
	EZ = *(*int32)(unsafe.Add(a, uint32(io)))
	if 1073741823 < EZ {
		goto aC
	}
	E0 = EZ + -1
	*(*int32)(unsafe.Add(a, uint32(io))) = E0
	if E0 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, io)
	a = m.M
aC:
	E1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = E1
	ip = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if ip == E1 {
		goto aD
	}
	E2 = *(*int32)(unsafe.Add(a, uint32(ip)))
	if 1073741823 < E2 {
		goto aD
	}
	E3 = E2 + -1
	*(*int32)(unsafe.Add(a, uint32(ip))) = E3
	if E3 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ip)
	a = m.M
aD:
	E4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = E4
	E5 = m.G1
	Fn4944(m, E5+75185, 1505, E5+3579)
	a = m.M
	Fn5254(m, e4, b+252, b+204, b+240)
	a = m.M
	TP = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = TP
	ea = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ea
	TQ = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = TQ
	iq = m.Env.PyTuple_FromArray(m, b+80, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = iq
	if iq == E4 {
		goto q
	}
	TR = *(*int32)(unsafe.Add(a, uint32(J)+4))
	E6 = *(*int32)(unsafe.Add(a, uint32(TR)+64))
	if E6 != 0 {
		goto fS
	}
	TS = m.Env.PyObject_Call(m, J, iq, int32(0))
	a = m.M
	a2 = TS
bL:
	E8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < E8 {
		goto bM
	}
	E9 = E8 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = E9
	if E9 != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bM:
	oZ = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Fa = *(*int32)(unsafe.Add(a, uint32(oZ)))
	if 1073741823 < Fa {
		goto bN
	}
	Fb = Fa + -1
	*(*int32)(unsafe.Add(a, uint32(oZ))) = Fb
	if Fb != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, oZ)
	a = m.M
bN:
	Fc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = Fc
	if a2 == Fc {
		goto q
	}
	TZ = m.G22
	if a2 == TZ {
		goto bO
	}
	T1 = m.G21
	if a2 == T1 {
		goto bO
	}
	T2 = m.G5
	if a2 != T2 {
		goto fT
	}
bO:
	T3 = m.G22
	o0 = base.B2i32(a2 == T3)
fU:
	Fd = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < Fd {
		goto bP
	}
	Fe = Fd + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = Fe
	if Fe != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bP:
	if o0 < 0 {
		goto q
	}
	if o0 != 0 {
		goto fV
	}
	T5 = m.Env.PyThreadState_Get(m)
	a = m.M
	T6 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	T7 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Fn4969(m, T5, T6, ea, T7)
	a = m.M
	o1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = o1
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = o1
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = o1
	goto q
aE:
	S = 0
	aD = l1
	aE = S
	aF = oX
	aG = S
	aH = S
	aI = S
	aJ = S
	aK = S
	aL = S
	aM = S
	aN = S
	aO = S
	aP = S
	aQ = S
	aR = S
	aS = S
	aT = S
	aU = S
	aV = S
	aW = S
	aX = S
	aY = S
	aZ = S
	a0 = S
	a1 = oY
	goto o
j:
	oX = 0
	oY = f1
	goto aE
ao:
	j7 = 0
	qB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < qB {
		cX = j7
		goto e
	}
	qC = qB + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = qC
	if qC != 0 {
		cX = j7
		goto e
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	cX = j7
	goto e
fq:
	Ic = m.G4
	Id = *(*int32)(unsafe.Add(a, uint32(Ic)))
	m.Env.PyErr_SetObject(m, Id, pV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	goto ao
fr:
	gd = m.T0[pX].(func(*base.Module, int32, int32, int32) int32)(m, bD, pT, pU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = gd
	if gd == 0 {
		goto ao
	}
	HQ = *(*int32)(unsafe.Add(a, uint32(gd)+4))
	jT = gd
	pZ = HQ
	goto ft
fu:
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = jU
	jV = *(*int32)(unsafe.Add(a, uint32(jT)+8))
	p0 = *(*int32)(unsafe.Add(a, uint32(jU)))
	if 1073741823 < p0 {
		goto fW
	}
	*(*int32)(unsafe.Add(a, uint32(jU))) = p0 + 1
fW:
	p1 = *(*int32)(unsafe.Add(a, uint32(jV)))
	if 1073741823 < p1 {
		goto fX
	}
	*(*int32)(unsafe.Add(a, uint32(jV))) = p1 + 1
fX:
	jW = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = jV
	jX = 1
	jY = b + 128
	p2 = *(*int32)(unsafe.Add(a, uint32(jW)))
	if 1073741823 < p2 {
		ge = jY
		gf = jX
		goto am
	}
	p3 = p2 + -1
	*(*int32)(unsafe.Add(a, uint32(jW))) = p3
	if p3 != 0 {
		ge = jY
		gf = jX
		goto am
	}
	m.Env.X_Py_Dealloc(m, jW)
	a = m.M
	ge = jY
	gf = jX
	goto am
fx:
	qh = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < qh {
		goto fY
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = qh + 1
fY:
	j3 = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	qi = *(*int32)(unsafe.Add(a, uint32(j3)))
	if 1073741823 < qi {
		goto fZ
	}
	*(*int32)(unsafe.Add(a, uint32(j3))) = qi + 1
fZ:
	HX = m.Env.PyException_GetTraceback(m, bE)
	a = m.M
	e5 = bE
	aw = HX
	ax = j3
	goto fy
fz:
	H1 = m.Env.PyObject_GetAttr(m, l0, qj)
	a = m.M
	bF = H1
	goto fA
fE:
	qA = m.T0[qy].(func(*base.Module, int32, int32, int32) int32)(m, bG, j6, qw)
	a = m.M
	if qA != 0 {
		ag = qA
		goto bD
	}
	f1 = 0
	goto j
fD:
	Ia = m.G4
	Ib = *(*int32)(unsafe.Add(a, uint32(Ia)))
	m.Env.PyErr_SetObject(m, Ib, qx)
	a = m.M
	f1 = 0
	goto j
r:
	Fn4894(m, ax)
	a = m.M
	Fn4894(m, e5)
	a = m.M
	Fn4894(m, aw)
	a = m.M
	Tt = m.G1
	Eo = *(*int32)(unsafe.Add(a, uint32(Tt)+uint32(_consts[229])))
	Tu = *(*int32)(unsafe.Add(a, uint32(J)+4))
	Ep = *(*int32)(unsafe.Add(a, uint32(Tu)+64))
	if Ep != 0 {
		goto f0
	}
	Tv = m.Env.PyObject_Call(m, J, Eo, int32(0))
	a = m.M
	dK = Tv
bQ:
	Er = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Er {
		goto bR
	}
	Es = Er + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = Es
	if Es != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bR:
	TC = m.G5
	if dK == 0 {
		eb = ca
		ec = cb
		ed = cc
		ee = cd
		ef = ce
		eg = cf
		eh = cg
		ei = ch
		ej = ci
		ek = cj
		el = ck
		em = cl
		en = cm
		eo = cn
		ep = co
		eq = cp
		er = cq
		es = cr
		et = cs
		eu = ct
		ev = cu
		ew = cv
		ex = cw
		ey = TC
		ez = cx
		goto f
	}
	Et = *(*int32)(unsafe.Add(a, uint32(dK)))
	TD = m.G5
	if 1073741823 < Et {
		cy = ca
		cz = cb
		cA = cc
		cB = cd
		cC = ce
		cD = cf
		cE = cg
		cF = ch
		cG = ci
		cH = cj
		cI = ck
		cJ = cl
		cK = cm
		cL = cn
		cM = co
		cN = cp
		cO = cq
		cP = cr
		cQ = cs
		cR = ct
		cS = cu
		cT = cv
		cU = cw
		cV = TD
		cW = cx
		goto g
	}
	Eu = Et + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = Eu
	Ev = m.G5
	if Eu != 0 {
		cy = ca
		cz = cb
		cA = cc
		cB = cd
		cC = ce
		cD = cf
		cE = cg
		cF = ch
		cG = ci
		cH = cj
		cI = ck
		cJ = cl
		cK = cm
		cL = cn
		cM = co
		cN = cp
		cO = cq
		cP = cr
		cQ = cs
		cR = ct
		cS = cu
		cT = cv
		cU = cw
		cV = Ev
		cW = cx
		goto g
	}
	Fv = ca
	Fw = cb
	Fx = cc
	Fy = cd
	Fz = ce
	FA = cf
	FB = cg
	FC = ch
	FD = ci
	FE = cj
	FF = ck
	FG = cl
	FH = cm
	FI = cn
	FJ = co
	FK = cp
	FL = cq
	FM = cr
	FN = cs
	FO = ct
	FP = cu
	FQ = cv
	FR = cw
	FS = Ev
	FT = dK
	FU = cx
	goto bK
k:
	Ta = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Fn4894(m, Ta)
	a = m.M
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bA
	Tb = *(*int32)(unsafe.Add(a, uint32(b)+248))
	Fn4894(m, Tb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bA
	Tc = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Fn4894(m, Tc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bA
	Td = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn4894(m, Td)
	a = m.M
	Fn4894(m, bA)
	a = m.M
	Te = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn4894(m, Te)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bA
	Fn4894(m, bA)
	a = m.M
	Tf = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Fn4894(m, Tf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bA
	Ef = m.G1
	Fn4944(m, Ef+75185, f0, Ef+3579)
	a = m.M
	Fn5254(m, e7, b+240, b+204, b+252)
	a = m.M
	Tg = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Tg
	oR = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = oR
	Th = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Th
	oS = m.Env.PyTuple_FromArray(m, b+80, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = oS
	if oS == bA {
		goto aF
	}
	be = Fn4980(m, ag, oS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = be
	Eg = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < Eg {
		goto bS
	}
	Eh = Eg + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = Eh
	if Eh != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bS:
	oT = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Ei = *(*int32)(unsafe.Add(a, uint32(oT)))
	if 1073741823 < Ei {
		goto bT
	}
	Ej = Ei + -1
	*(*int32)(unsafe.Add(a, uint32(oT))) = Ej
	if Ej != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, oT)
	a = m.M
bT:
	Ek = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = Ek
	if be == Ek {
		goto aF
	}
	Ti = m.G22
	if be == Ti {
		goto bU
	}
	Tj = m.G21
	if be == Tj {
		goto bU
	}
	Tk = m.G5
	if be != Tk {
		goto f1
	}
bU:
	Tl = m.G22
	oU = base.B2i32(be == Tl)
f2:
	El = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < El {
		goto bV
	}
	Em = El + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = Em
	if Em != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
bV:
	En = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = En
	if oU < En {
		goto aF
	}
	if oU != 0 {
		goto f3
	}
	Tn = m.Env.PyThreadState_Get(m)
	a = m.M
	To = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Tp = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Fn4969(m, Tn, To, oR, Tp)
	a = m.M
	oV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = oV
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = oV
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = oV
aF:
	Fn5258(m, e7, bl, e8, bm)
	a = m.M
	Tq = m.G5
	aD = dm
	aE = dn
	aF = do
	aG = dp
	aH = dq
	aI = dr
	aJ = ds
	aK = dt
	aL = du
	aM = dv
	aN = dw
	aO = dx
	aP = dy
	aQ = dz
	aR = dA
	aS = dB
	aT = dC
	aU = dD
	aV = dE
	aW = dF
	aX = dG
	aY = dH
	aZ = dI
	a0 = Tq
	a1 = dJ
	goto o
bW:
	af = 0
	dm = d
	dn = af
	do = Ea
	dp = Eb
	dq = Ec
	dr = af
	ds = af
	dt = af
	du = af
	dv = af
	dw = af
	dx = af
	dy = af
	dz = af
	dA = af
	dB = af
	dC = af
	dD = af
	dE = af
	dF = af
	dG = af
	dH = af
	dI = ar
	dJ = Ed
	f0 = Ee
	goto k
bX:
	Ea = D6
	Eb = D7
	Ec = 0
	Ed = D8
	Ee = D9
	goto bW
bY:
	D5 = 0
	D6 = D5
	D7 = D4
	D8 = D5
	D9 = kq
	goto bX
h:
	D3 = 0
	D6 = D3
	D7 = D3
	D8 = dk
	D9 = dl
	goto bX
bZ:
	ae = 0
	dm = d
	dn = a5
	do = D0
	dp = D1
	dq = ae
	dr = ae
	ds = ae
	dt = ae
	du = ae
	dv = ae
	dw = ae
	dx = ae
	dy = ae
	dz = ae
	dA = ae
	dB = ae
	dC = ae
	dD = ae
	dE = ae
	dF = ae
	dG = ae
	dH = ae
	dI = ar
	dJ = D2
	f0 = kK
	goto k
b0:
	DZ = 0
	D0 = DZ
	D1 = kL
	D2 = DZ
	goto bZ
a:
	SJ = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Fn4894(m, SJ)
	a = m.M
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = b9
	SK = *(*int32)(unsafe.Add(a, uint32(b)+248))
	Fn4894(m, SK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b9
	SL = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Fn4894(m, SL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = b9
	SM = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn4894(m, SM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = b9
	Fn4894(m, Q)
	a = m.M
	SN = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn4894(m, SN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = b9
	Fn4894(m, P)
	a = m.M
	SO = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Fn4894(m, SO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = b9
	DM = m.G1
	Fn4944(m, DM+75185, O, DM+3579)
	a = m.M
	Fn5254(m, fg, b+252, b+204, b+240)
	a = m.M
	SP = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = SP
	oL = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = oL
	SQ = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = SQ
	oM = m.Env.PyTuple_FromArray(m, b+80, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = oM
	if oM == b9 {
		goto aG
	}
	ie = *(*int32)(unsafe.Add(a, uint32(b)+228))
	bd = Fn4980(m, ie, oM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bd
	DN = *(*int32)(unsafe.Add(a, uint32(ie)))
	if 1073741823 < DN {
		goto b1
	}
	DO = DN + -1
	*(*int32)(unsafe.Add(a, uint32(ie))) = DO
	if DO != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, ie)
	a = m.M
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = 0
	oN = *(*int32)(unsafe.Add(a, uint32(b)+220))
	DP = *(*int32)(unsafe.Add(a, uint32(oN)))
	if 1073741823 < DP {
		goto b2
	}
	DQ = DP + -1
	*(*int32)(unsafe.Add(a, uint32(oN))) = DQ
	if DQ != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, oN)
	a = m.M
b2:
	DR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = DR
	if bd == DR {
		goto aG
	}
	SR = m.G22
	if bd == SR {
		goto b3
	}
	SS = m.G21
	if bd == SS {
		goto b3
	}
	ST = m.G5
	if bd != ST {
		goto f4
	}
b3:
	SU = m.G22
	oO = base.B2i32(bd == SU)
f5:
	DS = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < DS {
		goto b4
	}
	DT = DS + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = DT
	if DT != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
b4:
	DU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = DU
	if oO < DU {
		goto aG
	}
	if oO != 0 {
		goto f6
	}
	SW = m.Env.PyThreadState_Get(m)
	a = m.M
	SX = *(*int32)(unsafe.Add(a, uint32(b)+252))
	SY = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Fn4969(m, SW, SX, oL, SY)
	a = m.M
	oP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = oP
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = oP
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = oP
aG:
	SZ = *(*int32)(unsafe.Add(a, uint32(b)+232))
	S0 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	S1 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	Fn5258(m, fg, SZ, S0, S1)
	a = m.M
	dm = d
	dn = a5
	do = i
	dp = j
	dq = k
	dr = l
	ds = n
	dt = o
	du = p
	dv = q
	dw = r
	dx = s
	dy = t
	dz = u
	dA = v
	dB = w
	dC = x
	dD = y
	dE = z
	dF = A
	dG = B
	dH = C
	dI = ar
	dJ = D
	f0 = kK
	goto k
b5:
	ad = 0
	i = ad
	j = ad
	k = ad
	l = ad
	n = ad
	o = ad
	p = ad
	q = ad
	r = ad
	s = ad
	t = ad
	u = ad
	v = ad
	w = ad
	x = ad
	y = ad
	z = ad
	A = G
	B = g
	C = F
	D = ad
	O = 1534
	P = DK
	Q = DL
	goto a
b6:
	DK = 0
	DL = gF
	goto b5
b7:
	an = 0
	i = DE
	j = DF
	k = an
	l = an
	n = an
	o = an
	p = an
	q = an
	r = an
	s = an
	t = an
	u = an
	v = an
	w = an
	x = an
	y = an
	z = c
	A = G
	B = g
	C = F
	D = DG
	O = DH
	P = DI
	Q = DJ
	goto a
b8:
	id = 0
	DE = id
	DF = DC
	DG = id
	DH = DD
	DI = id
	DJ = id
	goto b7
b9:
	oK = 0
	DE = oK
	DF = oK
	DG = oK
	DH = Dz
	DI = DA
	DJ = DB
	goto b7
ca:
	Dz = s2
	DA = 0
	DB = s1
	goto b9
cb:
	i = Dk
	j = Dl
	k = Dm
	l = Dn
	n = Do
	o = Dp
	p = Dq
	q = Dr
	r = Ds
	s = Dt
	t = Du
	u = lB
	v = bh
	w = L
	x = U
	y = I
	z = c
	A = G
	B = g
	C = F
	D = Dv
	O = Dw
	P = Dx
	Q = Dy
	goto a
cc:
	bc = 0
	Dk = bc
	Dl = bc
	Dm = bc
	Dn = bc
	Do = bc
	Dp = bc
	Dq = bc
	Dr = bc
	Ds = bc
	Dt = Z
	Du = ac
	Dv = bc
	Dw = Di
	Dx = bL
	Dy = Dj
	goto cb
cd:
	Di = 1550
	Dj = 0
	goto cc
ce:
	Dk = C4
	Dl = C5
	Dm = C6
	Dn = C7
	Do = C8
	Dp = C9
	Dq = Da
	Dr = Db
	Ds = Dc
	Dt = Dd
	Du = h
	Dv = De
	Dw = Df
	Dx = Dg
	Dy = Dh
	goto cb
cf:
	b8 = 0
	C4 = CY
	C5 = CZ
	C6 = b8
	C7 = b8
	C8 = b8
	C9 = b8
	Da = b8
	Db = b8
	Dc = b8
	Dd = Z
	De = C0
	Df = C1
	Dg = C2
	Dh = C3
	goto ce
cg:
	CX = 0
	CY = CT
	CZ = CX
	C0 = CX
	C1 = CU
	C2 = CV
	C3 = CW
	goto cf
aH:
	CS = 0
	CT = oI
	CU = oJ
	CV = CS
	CW = CS
	goto cg
ch:
	oI = fs
	oJ = 1551
	goto aH
ci:
	oI = fu
	oJ = 1554
	goto aH
aI:
	CR = 0
	CY = CR
	CZ = oE
	C0 = CR
	C1 = oF
	C2 = oG
	C3 = oH
	goto cf
cj:
	b7 = 0
	C4 = CL
	C5 = CM
	C6 = b7
	C7 = b7
	C8 = b7
	C9 = b7
	Da = b7
	Db = b7
	Dc = b7
	Dd = c7
	De = CN
	Df = CO
	Dg = CP
	Dh = CQ
	goto ce
ck:
	CL = CG
	CM = 0
	CN = CH
	CO = CI
	CP = CJ
	CQ = CK
	goto cj
cl:
	CG = 0
	CH = CC
	CI = CD
	CJ = CE
	CK = CF
	goto ck
l:
	CB = 0
	CC = CB
	CD = fY
	CE = CB
	CF = fZ
	goto cl
cm:
	CA = 0
	CC = u7
	CD = Cz
	CE = CA
	CF = CA
	goto cl
aJ:
	fY = 1565
	fZ = oD
	goto l
aK:
	fY = 1567
	fZ = oC
	goto l
cn:
	b6 = 0
	i = Cu
	j = Cv
	k = b6
	l = b6
	n = b6
	o = b6
	p = b6
	q = b6
	r = b6
	s = Z
	t = ac
	u = ah
	v = ai
	w = L
	x = U
	y = I
	z = c
	A = G
	B = g
	C = F
	D = Cw
	O = 1572
	P = Cx
	Q = Cy
	goto a
co:
	ic = 0
	Cu = ic
	Cv = ic
	Cw = ic
	Cx = ic
	Cy = vE
	goto cn
cp:
	dj = 0
	i = Cp
	j = dj
	k = dj
	l = dj
	n = dj
	o = dj
	p = dj
	q = fB
	r = fz
	s = Z
	t = ac
	u = ah
	v = ai
	w = L
	x = U
	y = I
	z = c
	A = G
	B = g
	C = F
	D = Cq
	O = Cr
	P = Cs
	Q = Ct
	goto a
cq:
	Co = 0
	Cp = Co
	Cq = Co
	Cr = Cl
	Cs = Cm
	Ct = Cn
	goto cp
cr:
	Cl = 1574
	Cm = 0
	Cn = g7
	goto cq
aL:
	Cp = oy
	Cq = 0
	Cr = oz
	Cs = oA
	Ct = oB
	goto cp
cs:
	oy = v4
	oz = mc
	oA = 0
	oB = as
	goto aL
ct:
	ib = 0
	i = Cg
	j = ib
	k = ib
	l = ib
	n = ib
	o = Ch
	p = az
	q = at
	r = au
	s = Z
	t = ac
	u = ah
	v = ai
	w = L
	x = U
	y = I
	z = c
	A = G
	B = g
	C = F
	D = Ci
	O = 1584
	P = Cj
	Q = Ck
	goto a
aM:
	Cf = 0
	Cg = Cf
	Ch = ov
	Ci = Cf
	Cj = ow
	Ck = ox
	goto ct
s:
	ov = h9
	ow = ia
	ox = 0
	goto aM
aN:
	SI = m.G5
	ov = SI
	ow = ou
	ox = 0
	goto aM
aO:
	Cc = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < Cc {
		goto cu
	}
	Cd = Cc + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = Cd
	if Cd != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
cu:
	SC = m.G5
	Ce = 0
	SD = Fn5162(m)
	a = m.M
	if SD != 0 {
		h9 = SC
		ia = Ce
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ot
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = os
	SE = m.G1
	SF = m.G17
	SG = *(*int32)(unsafe.Add(a, uint32(SF)))
	SH = m.Env.PyErr_Format(m, SG, SE+52540, b+64)
	a = m.M
	ou = Ce
	goto aN
c:
	Cb = 0
	i = Cb
	j = Cb
	k = am
	l = ap
	n = aj
	o = bu
	p = bv
	q = at
	r = au
	s = Z
	t = ac
	u = ah
	v = ai
	w = L
	x = U
	y = I
	z = c
	A = G
	B = g
	C = F
	D = bw
	O = bx
	P = by
	Q = bz
	goto a
cv:
	bu = B7
	bv = az
	bw = 0
	bx = B8
	by = B9
	bz = Ca
	goto c
cw:
	if xu == 0 {
		goto f7
	}
	OH = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(OH)+uint32(_consts[230])))
	xv = *(*int32)(unsafe.Add(a, uint32(mI)))
	if 1073741823 < xv {
		fH = mI
		goto f8
	}
	*(*int32)(unsafe.Add(a, uint32(mI))) = xv + 1
	OI = m.G1
	OJ = *(*int32)(unsafe.Add(a, uint32(OI)+uint32(_consts[230])))
	fH = OJ
f8:
	xw = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < xw {
		goto cx
	}
	xx = xw + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = xx
	if xx != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
cx:
	xy = m.G5
	fI = *(*int32)(unsafe.Add(a, uint32(xy)))
	if 1073741823 < fI {
		f = xy
		V = fH
		goto m
	}
	xz = m.G5
	*(*int32)(unsafe.Add(a, uint32(xz))) = fI + 1
	if fI == 1073741823 {
		f = xz
		V = fH
		goto m
	}
	xA = m.G5
	*(*int32)(unsafe.Add(a, uint32(xA))) = fI
	if fI != 0 {
		f = xA
		V = fH
		goto m
	}
	xB = m.G5
	m.Env.X_Py_Dealloc(m, xB)
	a = m.M
	f = xB
	V = fH
m:
	Pr = m.G22
	if am == Pr {
		goto cy
	}
	Ps = m.G21
	if am == Ps {
		goto cy
	}
	Pt = m.G5
	if am != Pt {
		goto f9
	}
cy:
	Pu = m.G22
	yb = base.B2i32(am == Pu)
ga:
	if yb == 0 {
		goto cz
	}
	m1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = m1
	Pv = m.G1
	Pw = *(*int32)(unsafe.Add(a, uint32(Pv)+uint32(_consts[231])))
	fM = Fn4925(m, Pw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fM
	if fM == m1 {
		goto cA
	}
	Px = m.G1
	yc = *(*int32)(unsafe.Add(a, uint32(Px)+uint32(_consts[232])))
	Py = *(*int32)(unsafe.Add(a, uint32(fM)+4))
	yd = *(*int32)(unsafe.Add(a, uint32(Py)+72))
	if yd == 0 {
		goto gb
	}
	Pz = m.T0[yd].(func(*base.Module, int32, int32) int32)(m, fM, yc)
	a = m.M
	aB = Pz
gc:
	if aB == 0 {
		goto cA
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	ye = *(*int32)(unsafe.Add(a, uint32(m2)))
	if 1073741823 < ye {
		goto cB
	}
	yf = ye + -1
	*(*int32)(unsafe.Add(a, uint32(m2))) = yf
	if yf != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, m2)
	a = m.M
cB:
	yg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = yg
	PB = m.G1
	yh = *(*int32)(unsafe.Add(a, uint32(PB)+uint32(_consts[233])))
	PC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	yi = *(*int32)(unsafe.Add(a, uint32(PC)+72))
	if yi == yg {
		goto gd
	}
	PD = m.T0[yi].(func(*base.Module, int32, int32) int32)(m, d, yh)
	a = m.M
	hw = PD
ge:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = hw
	m3 = 0
	yj = 1594
	if hw == m3 {
		oi = m3
		goto cC
	}
	PF = m.G1
	hx = m.Env.PyObject_Repr(m, hw)
	a = m.M
	if hx != 0 {
		goto gf
	}
	yk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = yk
	oi = yk
cC:
	b0 = f
	b1 = V
	b2 = 0
	b3 = yj
	b4 = aB
	b5 = oi
i:
	oj = 0
	ok = b0
	ol = b1
	om = b2
	on = b3
	oo = b4
	op = b5
cD:
	i = oj
	j = 0
	k = am
	l = ap
	n = aj
	o = ok
	p = ol
	q = at
	r = au
	s = Z
	t = ac
	u = ah
	v = ai
	w = L
	x = U
	y = I
	z = c
	A = G
	B = g
	C = F
	D = om
	O = on
	P = oo
	Q = op
	goto a
cE:
	oX = xr
	oY = 0
	goto aE
gg:
	OE = *(*int32)(unsafe.Add(a, uint32(b)+236))
	OF = *(*int32)(unsafe.Add(a, uint32(b)+232))
	OG = *(*int32)(unsafe.Add(a, uint32(b)+228))
	Fn5258(m, cY, OE, OF, OG)
	a = m.M
	dk = cZ
	dl = 1523
	goto h
as:
	xr = 0
	xs = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < xs {
		goto cE
	}
	xt = xs + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = xt
	if xt != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	oX = xr
	oY = 0
	goto aE
fF:
	OC = m.G4
	OD = *(*int32)(unsafe.Add(a, uint32(OC)))
	m.Env.PyErr_SetObject(m, OD, qG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	goto as
fG:
	gk = m.T0[qI].(func(*base.Module, int32, int32, int32) int32)(m, bH, qE, qF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = gk
	if gk == 0 {
		goto as
	}
	If = *(*int32)(unsafe.Add(a, uint32(gk)+4))
	j8 = gk
	qK = If
	goto fI
fJ:
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = j9
	ka = *(*int32)(unsafe.Add(a, uint32(j8)+8))
	qL = *(*int32)(unsafe.Add(a, uint32(j9)))
	if 1073741823 < qL {
		goto gh
	}
	*(*int32)(unsafe.Add(a, uint32(j9))) = qL + 1
gh:
	qM = *(*int32)(unsafe.Add(a, uint32(ka)))
	if 1073741823 < qM {
		goto gi
	}
	*(*int32)(unsafe.Add(a, uint32(ka))) = qM + 1
gi:
	kb = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ka
	kc = 1
	kd = b + 128
	qN = *(*int32)(unsafe.Add(a, uint32(kb)))
	if 1073741823 < qN {
		gl = kc
		gm = kd
		goto aq
	}
	qO = qN + -1
	*(*int32)(unsafe.Add(a, uint32(kb))) = qO
	if qO != 0 {
		gl = kc
		gm = kd
		goto aq
	}
	m.Env.X_Py_Dealloc(m, kb)
	a = m.M
	gl = kc
	gm = kd
	goto aq
fM:
	qZ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < qZ {
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = qZ + 1
gj:
	ki = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	q0 = *(*int32)(unsafe.Add(a, uint32(ki)))
	if 1073741823 < q0 {
		goto gk
	}
	*(*int32)(unsafe.Add(a, uint32(ki))) = q0 + 1
gk:
	Im = m.Env.PyException_GetTraceback(m, bI)
	a = m.M
	bl = ki
	e8 = bI
	bm = Im
	goto fN
fO:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	Io = m.G1
	Ip = *(*int32)(unsafe.Add(a, uint32(Io)+uint32(_consts[234])))
	e9 = Fn4925(m, Ip)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = e9
	if e9 != 0 {
		goto gl
	}
	gp = 0
	ra = gp
	rb = gp
	rc = gp
	rd = gp
gm:
	Y = 0
	dm = l1
	dn = Y
	do = ra
	dp = rb
	dq = rc
	dr = Y
	ds = Y
	dt = Y
	du = Y
	dv = Y
	dw = Y
	dx = Y
	dy = Y
	dz = Y
	dA = Y
	dB = Y
	dC = Y
	dD = Y
	dE = Y
	dF = Y
	dG = Y
	dH = Y
	dI = Y
	dJ = rd
	f0 = 1510
	goto k
gn:
	re = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = re
	Iw = m.G5
	if l2 == Iw {
		d = l1
		goto gp
	}
	rf = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < rf {
		goto gq
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = rf + 1
gq:
	rg = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < rg {
		goto cF
	}
	rh = rg + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = rh
	if rh != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
cF:
	d = l2
gp:
	Ix = m.G1
	Iy = *(*int32)(unsafe.Add(a, uint32(Ix)+uint32(_consts[235])))
	bn = Fn4925(m, Iy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bn
	kq = 1514
	if bn == 0 {
		D4 = re
		goto bY
	}
	Iz = m.G22
	if bn == Iz {
		goto cG
	}
	IA = m.G21
	if bn == IA {
		goto cG
	}
	IB = m.G5
	if bn != IB {
		goto gr
	}
cG:
	IC = m.G22
	rk = base.B2i32(bn != IC)
	gs = bn
gs:
	rl = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < rl {
		goto cH
	}
	rm = rl + -1
	*(*int32)(unsafe.Add(a, uint32(gs))) = rm
	if rm != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, gs)
	a = m.M
cH:
	rn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = rn
	if rk == rn {
		goto cI
	}
	IE = m.G1
	ro = *(*int32)(unsafe.Add(a, uint32(IE)+uint32(_consts[236])))
	kr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	IF = *(*int32)(unsafe.Add(a, uint32(kr)+4))
	rp = *(*int32)(unsafe.Add(a, uint32(IF)+72))
	if rp == 0 {
		goto gt
	}
	IG = m.T0[rp].(func(*base.Module, int32, int32) int32)(m, kr, ro)
	a = m.M
	gt = IG
gu:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = gt
	if gt != 0 {
		goto gv
	}
	dk = 0
	dl = kq
	goto h
gl:
	Iq = *(*int32)(unsafe.Add(a, uint32(e9)+4))
	Ir = m.G27
	if Iq != Ir {
		gq = -2147483647
		gr = a4
		goto aP
	}
	kj = *(*int32)(unsafe.Add(a, uint32(e9)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = kj
	kk = *(*int32)(unsafe.Add(a, uint32(e9)+8))
	q3 = *(*int32)(unsafe.Add(a, uint32(kj)))
	if 1073741823 < q3 {
		goto gw
	}
	*(*int32)(unsafe.Add(a, uint32(kj))) = q3 + 1
gw:
	q4 = *(*int32)(unsafe.Add(a, uint32(kk)))
	if 1073741823 < q4 {
		goto gx
	}
	*(*int32)(unsafe.Add(a, uint32(kk))) = q4 + 1
gx:
	kl = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = kk
	km = 2
	kn = b + 128
	q5 = *(*int32)(unsafe.Add(a, uint32(kl)))
	if 1073741823 < q5 {
		gq = km
		gr = kn
		goto aP
	}
	q6 = q5 + -1
	*(*int32)(unsafe.Add(a, uint32(kl))) = q6
	if q6 != 0 {
		gq = km
		gr = kn
		goto aP
	}
	m.Env.X_Py_Dealloc(m, kl)
	a = m.M
	gq = km
	gr = kn
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l1
	Is = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Is
	It = *(*int32)(unsafe.Add(a, uint32(b)+248))
	Iu = Fn4931(m, It, gr, gq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = Iu
	Iv = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Fn4894(m, Iv)
	a = m.M
	q7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = q7
	ko = *(*int32)(unsafe.Add(a, uint32(b)+248))
	q8 = *(*int32)(unsafe.Add(a, uint32(ko)))
	if 1073741823 < q8 {
		goto cJ
	}
	q9 = q8 + -1
	*(*int32)(unsafe.Add(a, uint32(ko))) = q9
	if q9 != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, ko)
	a = m.M
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	ar = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if ar != 0 {
		goto gn
	}
	kp = 0
	ra = kp
	rb = kp
	rc = q7
	rd = kp
	goto gm
gr:
	ri = 0
	rj = m.Env.PyObject_IsTrue(m, bn)
	a = m.M
	if rj < ri {
		D4 = ri
		goto bY
	}
	ID = *(*int32)(unsafe.Add(a, uint32(b)+244))
	rk = base.B2i32(rj == 0)
	gs = ID
	goto gs
cI:
	cY = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn5255(m, cY, b+236, b+232, b+228)
	a = m.M
	rK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = rK
	IV = m.G1
	IW = *(*int32)(unsafe.Add(a, uint32(IV)+uint32(_consts[237])))
	fd = Fn4925(m, IW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fd
	if fd == rK {
		goto cK
	}
	IX = *(*int32)(unsafe.Add(a, uint32(fd)+4))
	IY = m.G27
	if IX != IY {
		gx = -2147483646
		gy = a4
		goto aQ
	}
	kE = *(*int32)(unsafe.Add(a, uint32(fd)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = kE
	kF = *(*int32)(unsafe.Add(a, uint32(fd)+8))
	rL = *(*int32)(unsafe.Add(a, uint32(kE)))
	if 1073741823 < rL {
		goto gy
	}
	*(*int32)(unsafe.Add(a, uint32(kE))) = rL + 1
gy:
	rM = *(*int32)(unsafe.Add(a, uint32(kF)))
	if 1073741823 < rM {
		goto gz
	}
	*(*int32)(unsafe.Add(a, uint32(kF))) = rM + 1
gz:
	kG = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = kF
	kH = 3
	kI = b + 128
	rN = *(*int32)(unsafe.Add(a, uint32(kG)))
	if 1073741823 < rN {
		gx = kH
		gy = kI
		goto aQ
	}
	rO = rN + -1
	*(*int32)(unsafe.Add(a, uint32(kG))) = rO
	if rO != 0 {
		gx = kH
		gy = kI
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, kG)
	a = m.M
	gx = kH
	gy = kI
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d
	IZ = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = IZ
	I0 = m.G1
	I1 = *(*int32)(unsafe.Add(a, uint32(I0)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = I1
	I2 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	I3 = Fn4931(m, I2, gy, gx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = I3
	I4 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Fn4894(m, I4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	kJ = *(*int32)(unsafe.Add(a, uint32(b)+240))
	rP = *(*int32)(unsafe.Add(a, uint32(kJ)))
	if 1073741823 < rP {
		goto cL
	}
	rQ = rP + -1
	*(*int32)(unsafe.Add(a, uint32(kJ))) = rQ
	if rQ != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, kJ)
	a = m.M
cL:
	rR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = rR
	rS = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if rS == rR {
		goto cK
	}
	gz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = gz
	I5 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	Fn4894(m, I5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = gz
	I6 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	Fn4894(m, I6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = gz
	I7 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	Fn4894(m, I7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = gz
	a5 = rS
gA:
	Jl = m.G1
	rX = *(*int32)(unsafe.Add(a, uint32(Jl)+uint32(_consts[239])))
	Jm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	rY = *(*int32)(unsafe.Add(a, uint32(Jm)+72))
	if rY == 0 {
		goto gB
	}
	Jn = m.T0[rY].(func(*base.Module, int32, int32) int32)(m, l0, rX)
	a = m.M
	bJ = Jn
gC:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bJ
	kK = 1527
	if bJ != 0 {
		goto gD
	}
	xp = 0
gE:
	xq = 0
	D0 = xq
	D1 = xq
	D2 = xp
	goto bZ
gt:
	IH = m.Env.PyObject_GetAttr(m, kr, ro)
	a = m.M
	gt = IH
	goto gu
gv:
	rq = 0
	II = m.G1
	IJ = *(*int32)(unsafe.Add(a, uint32(II)+uint32(_consts[240])))
	rr = Fn5158(m, gt, IJ)
	a = m.M
	if !(rq <= rr) {
		ks = 0
		Ea = ks
		Eb = ks
		Ec = rq
		Ed = ks
		Ee = kq
		goto bW
	}
	kt = *(*int32)(unsafe.Add(a, uint32(b)+244))
	rs = *(*int32)(unsafe.Add(a, uint32(kt)))
	if 1073741823 < rs {
		goto cM
	}
	rt = rs + -1
	*(*int32)(unsafe.Add(a, uint32(kt))) = rt
	if rt != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, kt)
	a = m.M
cM:
	fa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = fa
	if rr == fa {
		goto cI
	}
	ru = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ru
	IK = m.G1
	IL = *(*int32)(unsafe.Add(a, uint32(IK)+uint32(_consts[241])))
	fb = Fn4925(m, IL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = fb
	gu = 1515
	if fb == ru {
		dk = fa
		dl = gu
		goto h
	}
	IM = *(*int32)(unsafe.Add(a, uint32(fb)+4))
	IN = m.G27
	if IM != IN {
		gv = -2147483647
		gw = a4
		goto aR
	}
	ku = *(*int32)(unsafe.Add(a, uint32(fb)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ku
	kv = *(*int32)(unsafe.Add(a, uint32(fb)+8))
	rv = *(*int32)(unsafe.Add(a, uint32(ku)))
	if 1073741823 < rv {
		goto gF
	}
	*(*int32)(unsafe.Add(a, uint32(ku))) = rv + 1
gF:
	rw = *(*int32)(unsafe.Add(a, uint32(kv)))
	if 1073741823 < rw {
		goto gG
	}
	*(*int32)(unsafe.Add(a, uint32(kv))) = rw + 1
gG:
	kw = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = kv
	kx = 2
	ky = b + 128
	rx = *(*int32)(unsafe.Add(a, uint32(kw)))
	if 1073741823 < rx {
		gv = kx
		gw = ky
		goto aR
	}
	ry = rx + -1
	*(*int32)(unsafe.Add(a, uint32(kw))) = ry
	if ry != 0 {
		gv = kx
		gw = ky
		goto aR
	}
	m.Env.X_Py_Dealloc(m, kw)
	a = m.M
	gv = kx
	gw = ky
aR:
	IO = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = IO
	kz = m.G1
	IP = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = IP
	IQ = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = IQ
	fc = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fc
	if fc == 0 {
		dk = fa
		dl = gu
		goto h
	}
	rz = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < rz {
		rA = fc
		goto gH
	}
	*(*int32)(unsafe.Add(a, uint32(fc))) = rz + 1
	IR = *(*int32)(unsafe.Add(a, uint32(b)+240))
	rA = IR
gH:
	IS = *(*int32)(unsafe.Add(a, uint32(b)+252))
	IT = m.Env.PyObject_Vectorcall(m, IS, gw, gv, rA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = IT
	IU = *(*int32)(unsafe.Add(a, uint32(b)+248))
	Fn4894(m, IU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	kA = *(*int32)(unsafe.Add(a, uint32(b)+240))
	rB = *(*int32)(unsafe.Add(a, uint32(kA)))
	if 1073741823 < rB {
		goto cN
	}
	rC = rB + -1
	*(*int32)(unsafe.Add(a, uint32(kA))) = rC
	if rC != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, kA)
	a = m.M
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	kB = *(*int32)(unsafe.Add(a, uint32(b)+252))
	rD = *(*int32)(unsafe.Add(a, uint32(kB)))
	if 1073741823 < rD {
		goto cO
	}
	rE = rD + -1
	*(*int32)(unsafe.Add(a, uint32(kB))) = rE
	if rE != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, kB)
	a = m.M
cO:
	rF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = rF
	rG = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if rG == rF {
		dk = fa
		dl = gu
		goto h
	}
	kC = 0
	Fn4979(m, rG, kC, kC, kC)
	a = m.M
	kD = *(*int32)(unsafe.Add(a, uint32(b)+244))
	rH = *(*int32)(unsafe.Add(a, uint32(kD)))
	if 1073741823 < rH {
		goto cP
	}
	rI = rH + -1
	*(*int32)(unsafe.Add(a, uint32(kD))) = rI
	if rI != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, kD)
	a = m.M
cP:
	rJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = rJ
	dk = rJ
	dl = gu
	goto h
cK:
	I8 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Fn4894(m, I8)
	a = m.M
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cZ
	I9 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	Fn4894(m, I9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cZ
	Ja = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn4894(m, Ja)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cZ
	Jb = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Fn4894(m, Jb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cZ
	Jc = m.G4
	Jd = *(*int32)(unsafe.Add(a, uint32(Jc)))
	Je = Fn5256(m, cY, Jd)
	a = m.M
	if Je == cZ {
		goto gg
	}
	gA = *(*int32)(unsafe.Add(a, uint32(cY)+88))
	rT = 0
	*(*int32)(unsafe.Add(a, uint32(cY)+88)) = rT
	if gA == rT {
		goto aS
	}
	rU = *(*int32)(unsafe.Add(a, uint32(gA)))
	if 1073741823 < rU {
		goto aS
	}
	rV = rU + -1
	*(*int32)(unsafe.Add(a, uint32(gA))) = rV
	if rV != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, gA)
	a = m.M
aS:
	Jf = m.G5
	rW = *(*int32)(unsafe.Add(a, uint32(Jf)))
	if 1073741823 < rW {
		goto gI
	}
	Jg = m.G5
	*(*int32)(unsafe.Add(a, uint32(Jg))) = rW + 1
gI:
	Jh = *(*int32)(unsafe.Add(a, uint32(b)+236))
	Ji = *(*int32)(unsafe.Add(a, uint32(b)+232))
	Jj = *(*int32)(unsafe.Add(a, uint32(b)+228))
	Fn5258(m, cY, Jh, Ji, Jj)
	a = m.M
	Jk = m.G5
	a5 = Jk
	goto gA
gB:
	Jo = m.Env.PyObject_GetAttr(m, l0, rX)
	a = m.M
	bJ = Jo
	goto gC
gD:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bJ
	rZ = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < rZ {
		r0 = bJ
		goto gJ
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = rZ + 1
	Jp = *(*int32)(unsafe.Add(a, uint32(b)+240))
	r0 = Jp
gJ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = r0
	kL = 0
	Jq = m.G1
	Jr = *(*int32)(unsafe.Add(a, uint32(Jq)+uint32(_consts[223])))
	Js = m.Env.PyObject_VectorcallMethod(m, Jr, b+128, int32(-2147483646), kL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = Js
	Jt = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Fn4894(m, Jt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = kL
	kM = *(*int32)(unsafe.Add(a, uint32(b)+252))
	r1 = *(*int32)(unsafe.Add(a, uint32(kM)))
	if 1073741823 < r1 {
		goto cQ
	}
	r2 = r1 + -1
	*(*int32)(unsafe.Add(a, uint32(kM))) = r2
	if r2 != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, kM)
	a = m.M
cQ:
	r3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = r3
	r4 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if r4 == r3 {
		goto b0
	}
	Ju = m.G1
	Jv = *(*int32)(unsafe.Add(a, uint32(Ju)+uint32(_consts[224])))
	fe = Fn5264(m, r4, Jv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = fe
	if fe == 0 {
		goto b0
	}
	r5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = r5
	Jw = m.G1
	Jx = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Jy = *(*int32)(unsafe.Add(a, uint32(Jw)+uint32(_consts[225])))
	ff = Fn5264(m, Jx, Jy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ff
	if ff == r5 {
		goto cR
	}
	Jz = *(*int32)(unsafe.Add(a, uint32(ff)+4))
	JA = m.G27
	if Jz == JA {
		goto gK
	}
	gB = -2147483648
	gC = a4
aT:
	sa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = sa
	JB = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = JB
	JC = *(*int32)(unsafe.Add(a, uint32(b)+248))
	JD = Fn4931(m, JC, gC, gB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = JD
	JE = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Fn4894(m, JE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = sa
	kS = *(*int32)(unsafe.Add(a, uint32(b)+248))
	sb = *(*int32)(unsafe.Add(a, uint32(kS)))
	if 1073741823 < sb {
		goto cS
	}
	sc = sb + -1
	*(*int32)(unsafe.Add(a, uint32(kS))) = sc
	if sc != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, kS)
	a = m.M
cS:
	sd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = sd
	gD = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if gD == sd {
		goto cR
	}
	se = *(*int32)(unsafe.Add(a, uint32(gD)))
	if 1073741823 < se {
		goto cT
	}
	sf = se + -1
	*(*int32)(unsafe.Add(a, uint32(gD))) = sf
	if sf != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, gD)
	a = m.M
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	kT = *(*int32)(unsafe.Add(a, uint32(b)+244))
	sg = *(*int32)(unsafe.Add(a, uint32(kT)))
	if 1073741823 < sg {
		goto cU
	}
	sh = sg + -1
	*(*int32)(unsafe.Add(a, uint32(kT))) = sh
	if sh != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, kT)
	a = m.M
cU:
	si = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = si
	fg = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn5255(m, fg, b+232, b+236, b+224)
	a = m.M
	JF = m.G1
	sj = *(*int32)(unsafe.Add(a, uint32(JF)+uint32(_consts[245])))
	JG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	sk = *(*int32)(unsafe.Add(a, uint32(JG)+72))
	if sk == si {
		goto gL
	}
	JH = m.T0[sk].(func(*base.Module, int32, int32) int32)(m, l0, sj)
	a = m.M
	c0 = JH
gM:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = c0
	if c0 == 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = c0
	sl = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < sl {
		goto gN
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = sl + 1
gN:
	JJ = m.G1
	sm = *(*int32)(unsafe.Add(a, uint32(JJ)+uint32(_consts[233])))
	JK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	sn = *(*int32)(unsafe.Add(a, uint32(JK)+72))
	if sn == 0 {
		goto gO
	}
	JL = m.T0[sn].(func(*base.Module, int32, int32) int32)(m, d, sm)
	a = m.M
	gE = JL
gP:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = gE
	if gE == 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gE
	JN = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = JN
	JO = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(JO)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = fh
	if fh == 0 {
		goto aU
	}
	so = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < so {
		sp = fh
		goto gQ
	}
	*(*int32)(unsafe.Add(a, uint32(fh))) = so + 1
	JP = *(*int32)(unsafe.Add(a, uint32(b)+220))
	sp = JP
gQ:
	JQ = m.G1
	JR = *(*int32)(unsafe.Add(a, uint32(JQ)+uint32(_consts[247])))
	JS = m.Env.PyObject_VectorcallMethod(m, JR, b+128, int32(-2147483647), sp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = JS
	JT = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Fn4894(m, JT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	kU = *(*int32)(unsafe.Add(a, uint32(b)+240))
	sq = *(*int32)(unsafe.Add(a, uint32(kU)))
	if 1073741823 < sq {
		goto cV
	}
	sr = sq + -1
	*(*int32)(unsafe.Add(a, uint32(kU))) = sr
	if sr != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, kU)
	a = m.M
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	kV = *(*int32)(unsafe.Add(a, uint32(b)+220))
	ss = *(*int32)(unsafe.Add(a, uint32(kV)))
	if 1073741823 < ss {
		goto cW
	}
	st = ss + -1
	*(*int32)(unsafe.Add(a, uint32(kV))) = st
	if st != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, kV)
	a = m.M
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	kW = *(*int32)(unsafe.Add(a, uint32(b)+248))
	su = *(*int32)(unsafe.Add(a, uint32(kW)))
	if 1073741823 < su {
		goto cX
	}
	sv = su + -1
	*(*int32)(unsafe.Add(a, uint32(kW))) = sv
	if sv != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, kW)
	a = m.M
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	F = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if F != 0 {
		goto gR
	}
aU:
	K = 0
	i = K
	j = K
	k = K
	l = K
	n = K
	o = K
	p = K
	q = K
	r = K
	s = K
	t = K
	u = K
	v = K
	w = K
	x = K
	y = K
	z = K
	A = K
	B = K
	C = K
	D = K
	O = 1528
	P = K
	Q = K
	goto a
cR:
	xm = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < xm {
		goto cY
	}
	xn = xm + -1
	*(*int32)(unsafe.Add(a, uint32(fe))) = xn
	if xn != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, fe)
	a = m.M
cY:
	xo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = xo
	xp = xo
	goto gE
gK:
	kN = *(*int32)(unsafe.Add(a, uint32(ff)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = kN
	kO = *(*int32)(unsafe.Add(a, uint32(ff)+8))
	r6 = *(*int32)(unsafe.Add(a, uint32(kN)))
	if 1073741823 < r6 {
		goto gS
	}
	*(*int32)(unsafe.Add(a, uint32(kN))) = r6 + 1
gS:
	r7 = *(*int32)(unsafe.Add(a, uint32(kO)))
	if 1073741823 < r7 {
		goto gT
	}
	*(*int32)(unsafe.Add(a, uint32(kO))) = r7 + 1
gT:
	kP = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = kO
	kQ = 1
	kR = b + 128
	r8 = *(*int32)(unsafe.Add(a, uint32(kP)))
	if 1073741823 < r8 {
		gB = kQ
		gC = kR
		goto aT
	}
	r9 = r8 + -1
	*(*int32)(unsafe.Add(a, uint32(kP))) = r9
	if r9 != 0 {
		gB = kQ
		gC = kR
		goto aT
	}
	m.Env.X_Py_Dealloc(m, kP)
	a = m.M
	gB = kQ
	gC = kR
	goto aT
gL:
	JI = m.Env.PyObject_GetAttr(m, l0, sj)
	a = m.M
	c0 = JI
	goto gM
gR:
	sw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = sw
	JU = m.G1
	sx = *(*int32)(unsafe.Add(a, uint32(JU)+uint32(_consts[248])))
	JV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	sy = *(*int32)(unsafe.Add(a, uint32(JV)+72))
	if sy == sw {
		goto gU
	}
	JW = m.T0[sy].(func(*base.Module, int32, int32) int32)(m, d, sx)
	a = m.M
	g = JW
gV:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = g
	sz = 0
	if g != 0 {
		goto gW
	}
	T = 0
	i = T
	j = T
	k = T
	l = T
	n = T
	o = T
	p = T
	q = T
	r = T
	s = T
	t = T
	u = T
	v = T
	w = T
	x = T
	y = T
	z = T
	A = T
	B = T
	C = F
	D = T
	O = 1530
	P = sz
	Q = T
	goto a
gO:
	JM = m.Env.PyObject_GetAttr(m, d, sm)
	a = m.M
	gE = JM
	goto gP
gU:
	JX = m.Env.PyObject_GetAttr(m, d, sx)
	a = m.M
	g = JX
	goto gV
gW:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	G = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = G
	if G == 0 {
		W = 0
		i = W
		j = W
		k = W
		l = W
		n = W
		o = W
		p = W
		q = W
		r = W
		s = W
		t = W
		u = W
		v = W
		w = W
		x = W
		y = W
		z = W
		A = W
		B = g
		C = F
		D = W
		O = 1532
		P = sz
		Q = W
		goto a
	}
	gF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = gF
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = gF
	JY = m.G1
	JZ = *(*int32)(unsafe.Add(a, uint32(JY)+uint32(_consts[249])))
	fi = Fn4925(m, JZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = fi
	if fi == gF {
		goto b6
	}
	J0 = m.G1
	sA = *(*int32)(unsafe.Add(a, uint32(J0)+uint32(_consts[250])))
	J1 = *(*int32)(unsafe.Add(a, uint32(fi)+4))
	sB = *(*int32)(unsafe.Add(a, uint32(J1)+72))
	if sB == 0 {
		goto gX
	}
	J2 = m.T0[sB].(func(*base.Module, int32, int32) int32)(m, fi, sA)
	a = m.M
	kX = J2
gY:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = kX
	if kX == 0 {
		goto b6
	}
	kY = *(*int32)(unsafe.Add(a, uint32(b)+220))
	sC = *(*int32)(unsafe.Add(a, uint32(kY)))
	if 1073741823 < sC {
		goto cZ
	}
	sD = sC + -1
	*(*int32)(unsafe.Add(a, uint32(kY))) = sD
	if sD != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, kY)
	a = m.M
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	kZ = *(*int32)(unsafe.Add(a, uint32(b)+240))
	J4 = *(*int32)(unsafe.Add(a, uint32(kZ)+4))
	J5 = m.G27
	if J4 != J5 {
		gG = -2147483647
		gH = a4
		goto aV
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = k0
	k1 = *(*int32)(unsafe.Add(a, uint32(kZ)+8))
	sE = *(*int32)(unsafe.Add(a, uint32(k0)))
	if 1073741823 < sE {
		goto gZ
	}
	*(*int32)(unsafe.Add(a, uint32(k0))) = sE + 1
gZ:
	sF = *(*int32)(unsafe.Add(a, uint32(k1)))
	if 1073741823 < sF {
		goto g0
	}
	*(*int32)(unsafe.Add(a, uint32(k1))) = sF + 1
g0:
	k2 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = k1
	k3 = 2
	k4 = b + 128
	sG = *(*int32)(unsafe.Add(a, uint32(k2)))
	if 1073741823 < sG {
		gG = k3
		gH = k4
		goto aV
	}
	sH = sG + -1
	*(*int32)(unsafe.Add(a, uint32(k2))) = sH
	if sH != 0 {
		gG = k3
		gH = k4
		goto aV
	}
	m.Env.X_Py_Dealloc(m, k2)
	a = m.M
	gG = k3
	gH = k4
aV:
	J6 = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = J6
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d
	J7 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = J7
	J8 = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(J8)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = fj
	if fj == 0 {
		goto g1
	}
	sI = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < sI {
		sJ = fj
		goto g2
	}
	*(*int32)(unsafe.Add(a, uint32(fj))) = sI + 1
	J9 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	sJ = J9
g2:
	Ka = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Kb = m.Env.PyObject_Vectorcall(m, Ka, gH, gG, sJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = Kb
	Kc = *(*int32)(unsafe.Add(a, uint32(b)+248))
	Fn4894(m, Kc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	k5 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	sK = *(*int32)(unsafe.Add(a, uint32(k5)))
	if 1073741823 < sK {
		goto c0
	}
	sL = sK + -1
	*(*int32)(unsafe.Add(a, uint32(k5))) = sL
	if sL != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, k5)
	a = m.M
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	k6 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	sM = *(*int32)(unsafe.Add(a, uint32(k6)))
	if 1073741823 < sM {
		goto c1
	}
	sN = sM + -1
	*(*int32)(unsafe.Add(a, uint32(k6))) = sN
	if sN != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, k6)
	a = m.M
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	c = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if c != 0 {
		goto g3
	}
g1:
	sO = 0
	DK = sO
	DL = sO
	goto b5
gX:
	J3 = m.Env.PyObject_GetAttr(m, fi, sA)
	a = m.M
	kX = J3
	goto gY
g3:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = c
	sP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < sP {
		goto g4
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = sP + 1
g4:
	Kd = m.G1
	sQ = *(*int32)(unsafe.Add(a, uint32(Kd)+uint32(_consts[245])))
	Ke = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	sR = *(*int32)(unsafe.Add(a, uint32(Ke)+72))
	if sR == 0 {
		goto g5
	}
	Kf = m.T0[sR].(func(*base.Module, int32, int32) int32)(m, l0, sQ)
	a = m.M
	gI = Kf
g6:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = gI
	sS = 1535
	if gI != 0 {
		goto g7
	}
	gO = sS
	gP = 0
aW:
	Dz = gO
	DA = gP
	DB = 0
	goto b9
g5:
	Kg = m.Env.PyObject_GetAttr(m, l0, sQ)
	a = m.M
	gI = Kg
	goto g6
aX:
	gQ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn5255(m, gQ, b+216, b+212, b+208)
	a = m.M
	tr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = tr
	KK = m.G1
	KL = *(*int32)(unsafe.Add(a, uint32(KK)+uint32(_consts[252])))
	fm = Fn4925(m, KL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = fm
	if fm == tr {
		goto t
	}
	KM = m.G1
	ts = *(*int32)(unsafe.Add(a, uint32(KM)+uint32(_consts[253])))
	KN = *(*int32)(unsafe.Add(a, uint32(fm)+4))
	tt = *(*int32)(unsafe.Add(a, uint32(KN)+72))
	if tt == 0 {
		goto g8
	}
	KO = m.T0[tt].(func(*base.Module, int32, int32) int32)(m, fm, ts)
	a = m.M
	lj = KO
g9:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = lj
	if lj == 0 {
		goto t
	}
	lk = *(*int32)(unsafe.Add(a, uint32(b)+248))
	tu = *(*int32)(unsafe.Add(a, uint32(lk)))
	if 1073741823 < tu {
		goto c2
	}
	tv = tu + -1
	*(*int32)(unsafe.Add(a, uint32(lk))) = tv
	if tv != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, lk)
	a = m.M
c2:
	tw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = tw
	KQ = m.G1
	tx = *(*int32)(unsafe.Add(a, uint32(KQ)+uint32(_consts[254])))
	KR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ty = *(*int32)(unsafe.Add(a, uint32(KR)+72))
	if ty == tw {
		goto ha
	}
	KS = m.T0[ty].(func(*base.Module, int32, int32) int32)(m, l0, tx)
	a = m.M
	ll = KS
hb:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ll
	if ll == 0 {
		goto t
	}
	lm = *(*int32)(unsafe.Add(a, uint32(b)+244))
	KU = *(*int32)(unsafe.Add(a, uint32(lm)+4))
	KV = m.G27
	if KU != KV {
		gR = -2147483647
		gS = a4
		goto aY
	}
	ln = *(*int32)(unsafe.Add(a, uint32(lm)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ln
	lo = *(*int32)(unsafe.Add(a, uint32(lm)+8))
	tz = *(*int32)(unsafe.Add(a, uint32(ln)))
	if 1073741823 < tz {
		goto hc
	}
	*(*int32)(unsafe.Add(a, uint32(ln))) = tz + 1
hc:
	tA = *(*int32)(unsafe.Add(a, uint32(lo)))
	if 1073741823 < tA {
		goto hd
	}
	*(*int32)(unsafe.Add(a, uint32(lo))) = tA + 1
hd:
	lp = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = lo
	lq = 2
	lr = b + 128
	tB = *(*int32)(unsafe.Add(a, uint32(lp)))
	if 1073741823 < tB {
		gR = lq
		gS = lr
		goto aY
	}
	tC = tB + -1
	*(*int32)(unsafe.Add(a, uint32(lp))) = tC
	if tC != 0 {
		gR = lq
		gS = lr
		goto aY
	}
	m.Env.X_Py_Dealloc(m, lp)
	a = m.M
	gR = lq
	gS = lr
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d
	KW = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = KW
	KX = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = KX
	KY = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(KY)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = fn
	if fn == 0 {
		goto t
	}
	tD = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < tD {
		tE = fn
		goto he
	}
	*(*int32)(unsafe.Add(a, uint32(fn))) = tD + 1
	KZ = *(*int32)(unsafe.Add(a, uint32(b)+252))
	tE = KZ
he:
	K0 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	K1 = m.Env.PyObject_Vectorcall(m, K0, gS, gR, tE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = K1
	K2 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Fn4894(m, K2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	ls = *(*int32)(unsafe.Add(a, uint32(b)+248))
	tF = *(*int32)(unsafe.Add(a, uint32(ls)))
	if 1073741823 < tF {
		goto c3
	}
	tG = tF + -1
	*(*int32)(unsafe.Add(a, uint32(ls))) = tG
	if tG != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, ls)
	a = m.M
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	lt = *(*int32)(unsafe.Add(a, uint32(b)+252))
	tH = *(*int32)(unsafe.Add(a, uint32(lt)))
	if 1073741823 < tH {
		goto c4
	}
	tI = tH + -1
	*(*int32)(unsafe.Add(a, uint32(lt))) = tI
	if tI != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, lt)
	a = m.M
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	lu = *(*int32)(unsafe.Add(a, uint32(b)+244))
	tJ = *(*int32)(unsafe.Add(a, uint32(lu)))
	if 1073741823 < tJ {
		goto c5
	}
	tK = tJ + -1
	*(*int32)(unsafe.Add(a, uint32(lu))) = tK
	if tK != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, lu)
	a = m.M
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if U != 0 {
		goto hf
	}
t:
	K3 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Fn4894(m, K3)
	a = m.M
	fo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = fo
	K4 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	Fn4894(m, K4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = fo
	K5 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Fn4894(m, K5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = fo
	K6 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn4894(m, K6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = fo
	K7 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Fn4894(m, K7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fo
	K8 = m.G11
	K9 = *(*int32)(unsafe.Add(a, uint32(K8)))
	La = Fn5256(m, gQ, K9)
	a = m.M
	if La != 0 {
		goto hg
	}
	t4 = 1543
hh:
	Lw = *(*int32)(unsafe.Add(a, uint32(b)+216))
	Lx = *(*int32)(unsafe.Add(a, uint32(b)+212))
	Ly = *(*int32)(unsafe.Add(a, uint32(b)+208))
	Fn5258(m, gQ, Lw, Lx, Ly)
	a = m.M
	ab = 0
	i = ab
	j = ab
	k = ab
	l = ab
	n = ab
	o = ab
	p = ab
	q = ab
	r = ab
	s = ab
	t = ab
	u = ab
	v = ab
	w = ab
	x = ab
	y = I
	z = c
	A = G
	B = g
	C = F
	D = ab
	O = t4
	P = ab
	Q = ab
	goto a
hi:
	to = m.G5
	tp = *(*int32)(unsafe.Add(a, uint32(to)))
	if 1073741823 < tp {
		I = to
		goto aX
	}
	tq = m.G5
	*(*int32)(unsafe.Add(a, uint32(tq))) = tp + 1
	I = tq
	goto aX
hj:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	I = tn
	goto aX
g7:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gI
	Kh = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Kh
	k7 = 0
	Ki = m.G1
	Kj = *(*int32)(unsafe.Add(a, uint32(Ki)+uint32(_consts[256])))
	Kk = m.Env.PyObject_VectorcallMethod(m, Kj, b+128, int32(-2147483646), k7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = Kk
	Kl = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Fn4894(m, Kl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = k7
	k8 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	sT = *(*int32)(unsafe.Add(a, uint32(k8)))
	if 1073741823 < sT {
		goto c6
	}
	sU = sT + -1
	*(*int32)(unsafe.Add(a, uint32(k8))) = sU
	if sU != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, k8)
	a = m.M
c6:
	sV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = sV
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if gJ == sV {
		DC = k7
		DD = sS
		goto b8
	}
	sW = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < sW {
		goto c7
	}
	sX = sW + -1
	*(*int32)(unsafe.Add(a, uint32(gJ))) = sX
	if sX != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, gJ)
	a = m.M
c7:
	sY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = sY
	Km = m.G1
	sZ = *(*int32)(unsafe.Add(a, uint32(Km)+uint32(_consts[245])))
	Kn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s0 = *(*int32)(unsafe.Add(a, uint32(Kn)+72))
	if s0 == sY {
		goto hk
	}
	Ko = m.T0[s0].(func(*base.Module, int32, int32) int32)(m, l0, sZ)
	a = m.M
	c1 = Ko
hl:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = c1
	s1 = 0
	s2 = 1537
	if c1 == s1 {
		goto ca
	}
	Kq = m.G1
	s3 = *(*int32)(unsafe.Add(a, uint32(Kq)+uint32(_consts[257])))
	Kr = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	s4 = *(*int32)(unsafe.Add(a, uint32(Kr)+72))
	if s4 == 0 {
		goto hm
	}
	Ks = m.T0[s4].(func(*base.Module, int32, int32) int32)(m, c1, s3)
	a = m.M
	k9 = Ks
hn:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = k9
	if k9 == 0 {
		goto ca
	}
	la = *(*int32)(unsafe.Add(a, uint32(b)+244))
	s5 = *(*int32)(unsafe.Add(a, uint32(la)))
	if 1073741823 < s5 {
		goto c8
	}
	s6 = s5 + -1
	*(*int32)(unsafe.Add(a, uint32(la))) = s6
	if s6 != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, la)
	a = m.M
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	Ku = m.G22
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if Ku == c2 {
		goto c9
	}
	Kv = m.G21
	if c2 == Kv {
		goto c9
	}
	Kw = m.G5
	if c2 != Kw {
		goto ho
	}
c9:
	Kx = m.G22
	s9 = base.B2i32(c2 != Kx)
	gK = c2
hp:
	ta = *(*int32)(unsafe.Add(a, uint32(gK)))
	if 1073741823 < ta {
		goto da
	}
	tb = ta + -1
	*(*int32)(unsafe.Add(a, uint32(gK))) = tb
	if tb != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, gK)
	a = m.M
da:
	gL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = gL
	if s9 != 0 {
		goto hi
	}
	tc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = tc
	Kz = m.G1
	KA = *(*int32)(unsafe.Add(a, uint32(Kz)+uint32(_consts[258])))
	fk = Fn4925(m, KA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fk
	lb = 1538
	if fk == tc {
		gO = lb
		gP = gL
		goto aW
	}
	KB = *(*int32)(unsafe.Add(a, uint32(fk)+4))
	KC = m.G27
	if KB != KC {
		gM = -2147483647
		gN = a4
		goto aZ
	}
	lc = *(*int32)(unsafe.Add(a, uint32(fk)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = lc
	ld = *(*int32)(unsafe.Add(a, uint32(fk)+8))
	td = *(*int32)(unsafe.Add(a, uint32(lc)))
	if 1073741823 < td {
		goto hq
	}
	*(*int32)(unsafe.Add(a, uint32(lc))) = td + 1
hq:
	te = *(*int32)(unsafe.Add(a, uint32(ld)))
	if 1073741823 < te {
		goto hr
	}
	*(*int32)(unsafe.Add(a, uint32(ld))) = te + 1
hr:
	le = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ld
	lf = 2
	lg = b + 128
	tf = *(*int32)(unsafe.Add(a, uint32(le)))
	if 1073741823 < tf {
		gM = lf
		gN = lg
		goto aZ
	}
	tg = tf + -1
	*(*int32)(unsafe.Add(a, uint32(le))) = tg
	if tg != 0 {
		gM = lf
		gN = lg
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, le)
	a = m.M
	gM = lf
	gN = lg
aZ:
	KD = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = KD
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d
	KE = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = KE
	KF = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(KF)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = fl
	if fl == 0 {
		gO = lb
		gP = gL
		goto aW
	}
	th = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < th {
		ti = fl
		goto hs
	}
	*(*int32)(unsafe.Add(a, uint32(fl))) = th + 1
	KG = *(*int32)(unsafe.Add(a, uint32(b)+248))
	ti = KG
hs:
	KH = *(*int32)(unsafe.Add(a, uint32(b)+240))
	KI = m.Env.PyObject_Vectorcall(m, KH, gN, gM, ti)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = KI
	KJ = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn4894(m, KJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	lh = *(*int32)(unsafe.Add(a, uint32(b)+248))
	tj = *(*int32)(unsafe.Add(a, uint32(lh)))
	if 1073741823 < tj {
		goto db
	}
	tk = tj + -1
	*(*int32)(unsafe.Add(a, uint32(lh))) = tk
	if tk != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, lh)
	a = m.M
db:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	li = *(*int32)(unsafe.Add(a, uint32(b)+240))
	tl = *(*int32)(unsafe.Add(a, uint32(li)))
	if 1073741823 < tl {
		goto dc
	}
	tm = tl + -1
	*(*int32)(unsafe.Add(a, uint32(li))) = tm
	if tm != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, li)
	a = m.M
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	tn = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if tn != 0 {
		goto hj
	}
	gO = lb
	gP = gL
	goto aW
hk:
	Kp = m.Env.PyObject_GetAttr(m, l0, sZ)
	a = m.M
	c1 = Kp
	goto hl
hm:
	Kt = m.Env.PyObject_GetAttr(m, c1, s3)
	a = m.M
	k9 = Kt
	goto hn
ho:
	s7 = 0
	s8 = m.Env.PyObject_IsTrue(m, c2)
	a = m.M
	if s8 < s7 {
		DC = s7
		DD = s2
		goto b8
	}
	Ky = *(*int32)(unsafe.Add(a, uint32(b)+220))
	s9 = base.B2i32(s8 == 0)
	gK = Ky
	goto hp
hf:
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = c6
	Lz = *(*int32)(unsafe.Add(a, uint32(b)+216))
	Fn4894(m, Lz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = c6
	LA = *(*int32)(unsafe.Add(a, uint32(b)+212))
	Fn4894(m, LA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c6
	LB = *(*int32)(unsafe.Add(a, uint32(b)+208))
	Fn4894(m, LB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = c6
	L = m.Env.PyList_New(m, c6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = L
	if L != 0 {
		goto ht
	}
	ak = 0
	i = ak
	j = ak
	k = ak
	l = ak
	n = ak
	o = ak
	p = ak
	q = ak
	r = ak
	s = ak
	t = ak
	u = ak
	v = ak
	w = ak
	x = U
	y = I
	z = c
	A = G
	B = g
	C = F
	D = ak
	O = 1547
	P = c6
	Q = ak
	goto a
g8:
	KP = m.Env.PyObject_GetAttr(m, fm, ts)
	a = m.M
	lj = KP
	goto g9
ha:
	KT = m.Env.PyObject_GetAttr(m, l0, tx)
	a = m.M
	ll = KT
	goto hb
hg:
	tL = m.G1
	Fn4944(m, tL+75185, 1543, tL+3579)
	a = m.M
	Fn5254(m, gQ, b+220, b+244, b+252)
	a = m.M
	lv = *(*int32)(unsafe.Add(a, uint32(b)+244))
	tM = *(*int32)(unsafe.Add(a, uint32(lv)))
	if 1073741823 < tM {
		c3 = lv
		goto hu
	}
	*(*int32)(unsafe.Add(a, uint32(lv))) = tM + 1
	Lb = *(*int32)(unsafe.Add(a, uint32(b)+244))
	c3 = Lb
hu:
	tN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = tN
	Lc = m.G1
	Ld = *(*int32)(unsafe.Add(a, uint32(Lc)+uint32(_consts[260])))
	bo = Fn4925(m, Ld)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bo
	if bo == tN {
		goto a0
	}
	Le = m.G1
	tO = *(*int32)(unsafe.Add(a, uint32(Le)+uint32(_consts[261])))
	Lf = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	tP = *(*int32)(unsafe.Add(a, uint32(Lf)+72))
	if tP == 0 {
		goto hv
	}
	Lg = m.T0[tP].(func(*base.Module, int32, int32) int32)(m, bo, tO)
	a = m.M
	bg = Lg
hw:
	if bg == 0 {
		goto a0
	}
	tQ = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < tQ {
		goto dd
	}
	tR = tQ + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = tR
	if tR != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	Li = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	Lj = m.G27
	if Li == Lj {
		goto hx
	}
	gT = -2147483647
	gU = a4
	bK = bg
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c3
	Lk = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Lk
	Ll = Fn4931(m, bK, gU, gT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = Ll
	Lm = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Fn4894(m, Lm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	tW = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < tW {
		goto de
	}
	tX = tW + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = tX
	if tX != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
de:
	tY = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if tY == 0 {
		goto a0
	}
	tZ = 0
	Fn4979(m, tY, tZ, tZ, c3)
	a = m.M
	lz = *(*int32)(unsafe.Add(a, uint32(b)+248))
	t0 = *(*int32)(unsafe.Add(a, uint32(lz)))
	if 1073741823 < t0 {
		goto df
	}
	t1 = t0 + -1
	*(*int32)(unsafe.Add(a, uint32(lz))) = t1
	if t1 != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, lz)
	a = m.M
df:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
a0:
	gV = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = c4
	Ln = *(*int32)(unsafe.Add(a, uint32(b)+248))
	Fn4894(m, Ln)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = c4
	Lo = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn4894(m, Lo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c4
	Fn4894(m, c4)
	a = m.M
	Lp = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Fn4894(m, Lp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = c4
	Fn5257(m, gV, b+184, b+180, b+176)
	a = m.M
	Fn5254(m, gV, b+196, b+192, b+188)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c4
	t2 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < t2 {
		goto dg
	}
	t3 = t2 + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = t3
	if t3 != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
dg:
	Lq = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Lr = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Ls = *(*int32)(unsafe.Add(a, uint32(b)+176))
	Fn5258(m, gV, Lq, Lr, Ls)
	a = m.M
	Lt = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Lu = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Lv = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Fn4969(m, gV, Lt, Lu, Lv)
	a = m.M
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = c5
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c5
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c5
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = c5
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = c5
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c5
	t4 = 1545
	goto hh
hv:
	Lh = m.Env.PyObject_GetAttr(m, bo, tO)
	a = m.M
	bg = Lh
	goto hw
hx:
	lw = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = lw
	fp = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	tS = *(*int32)(unsafe.Add(a, uint32(lw)))
	if 1073741823 < tS {
		goto hy
	}
	*(*int32)(unsafe.Add(a, uint32(lw))) = tS + 1
hy:
	tT = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < tT {
		goto hz
	}
	*(*int32)(unsafe.Add(a, uint32(fp))) = tT + 1
hz:
	lx = 2
	ly = b + 128
	tU = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < tU {
		gT = lx
		gU = ly
		bK = fp
		goto a1
	}
	tV = tU + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = tV
	if tV != 0 {
		gT = lx
		gU = ly
		bK = fp
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	gT = lx
	gU = ly
	bK = fp
	goto a1
ht:
	lA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = lA
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = lA
	LC = m.G5
	if U != LC {
		goto hA
	}
	t5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t5 + 19817
	LD = m.G4
	LE = *(*int32)(unsafe.Add(a, uint32(LD)))
	LF = m.Env.PyErr_Format(m, LE, t5+122409, b)
	a = m.M
	LG = m.G5
	t8 = LG
	t9 = 1549
hB:
	al = 0
	i = al
	j = al
	k = al
	l = al
	n = al
	o = al
	p = al
	q = al
	r = al
	s = al
	t = al
	u = al
	v = al
	w = L
	x = t8
	y = I
	z = c
	A = G
	B = g
	C = F
	D = al
	O = t9
	P = lA
	Q = al
	goto a
hC:
	LJ = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Fn4894(m, LJ)
	a = m.M
	ua = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ua
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bL
	Z = bL
	ac = bL
	ah = bL
	ai = bL
	ub = ua
hD:
	ay = 0
	LK = *(*int32)(unsafe.Add(a, uint32(b)+168))
	LL = *(*int32)(unsafe.Add(a, uint32(b)+200))
	LM = Fn5161(m, ub, LK, b+172, b+244, b+220, LL)
	a = m.M
	switch LM + 1 {
	case 0:
		i = ay
		j = ay
		k = ay
		l = ay
		n = ay
		o = ay
		p = ay
		q = ay
		r = ay
		s = Z
		t = ac
		u = ah
		v = ai
		w = L
		x = U
		y = I
		z = c
		A = G
		B = g
		C = F
		D = ay
		O = t7
		P = bL
		Q = ay
		goto a
	case 1:
		goto hE
	default:
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn4894(m, ai)
	a = m.M
	uc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = uc
	lB = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Fn4894(m, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = uc
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aq
	ud = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ud {
		goto hF
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = ud + 1
hF:
	LN = m.G1
	LO = *(*int32)(unsafe.Add(a, uint32(LN)+uint32(_consts[262])))
	fq = Fn4925(m, LO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = fq
	if fq == 0 {
		goto cd
	}
	LP = m.G1
	ue = *(*int32)(unsafe.Add(a, uint32(LP)+uint32(_consts[263])))
	LQ = *(*int32)(unsafe.Add(a, uint32(fq)+4))
	uf = *(*int32)(unsafe.Add(a, uint32(LQ)+72))
	if uf == 0 {
		goto hG
	}
	LR = m.T0[uf].(func(*base.Module, int32, int32) int32)(m, fq, ue)
	a = m.M
	bM = LR
hH:
	if bM == 0 {
		goto cd
	}
	lC = *(*int32)(unsafe.Add(a, uint32(b)+248))
	ug = *(*int32)(unsafe.Add(a, uint32(lC)))
	if 1073741823 < ug {
		goto dh
	}
	uh = ug + -1
	*(*int32)(unsafe.Add(a, uint32(lC))) = uh
	if uh != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, lC)
	a = m.M
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = lB
	LT = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = LT
	LU = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(LU)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = fr
	if fr == 0 {
		up = bM
		goto hI
	}
	ui = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < ui {
		uj = fr
		goto hJ
	}
	*(*int32)(unsafe.Add(a, uint32(fr))) = ui + 1
	LV = *(*int32)(unsafe.Add(a, uint32(b)+248))
	uj = LV
hJ:
	LW = m.G1
	LX = *(*int32)(unsafe.Add(a, uint32(LW)+uint32(_consts[265])))
	LY = m.Env.PyObject_VectorcallMethod(m, LX, b+128, int32(-2147483646), uj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = LY
	LZ = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn4894(m, LZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	uk = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < uk {
		goto di
	}
	ul = uk + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = ul
	if ul != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
di:
	lD = *(*int32)(unsafe.Add(a, uint32(b)+248))
	um = *(*int32)(unsafe.Add(a, uint32(lD)))
	if 1073741823 < um {
		goto dj
	}
	un = um + -1
	*(*int32)(unsafe.Add(a, uint32(lD))) = un
	if un != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, lD)
	a = m.M
dj:
	uo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = uo
	h = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if h != 0 {
		goto hK
	}
	up = uo
hI:
	Di = 1550
	Dj = up
	goto cc
hA:
	LH = m.G1
	LI = *(*int32)(unsafe.Add(a, uint32(LH)+uint32(_consts[266])))
	t6 = Fn5160(m, U, 0, LI, b+168, b+200)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = t6
	t7 = 1549
	if t6 != 0 {
		goto hC
	}
	t8 = U
	t9 = t7
	goto hB
hE:
	l3 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	vC = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < vC {
		goto dk
	}
	vD = vC + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = vD
	if vD != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, l3)
	a = m.M
dk:
	g5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = g5
	Nb = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if Nb == g5 {
		at = g5
		au = g5
		goto dl
	}
	l4 = Fn5313(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = l4
	vE = 0
	if l4 == vE {
		goto co
	}
	vF = Fn5309(m, l4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = vF
	if vF == 0 {
		goto co
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	vG = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < vG {
		goto dm
	}
	vH = vG + -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = vH
	if vH != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, l5)
	a = m.M
dm:
	vI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = vI
	Nc = m.G1
	Nd = *(*int32)(unsafe.Add(a, uint32(Nc)+uint32(_consts[267])))
	Ne = *(*int32)(unsafe.Add(a, uint32(b)+220))
	vJ = m.Env.PyUnicode_Join(m, Nd, Ne)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = vJ
	if vJ != 0 {
		goto hL
	}
	g6 = 0
	Cu = g6
	Cv = vI
	Cw = g6
	Cx = g6
	Cy = g6
	goto cn
hG:
	LS = m.Env.PyObject_GetAttr(m, fq, ue)
	a = m.M
	bM = LS
	goto hH
hK:
	Fn4894(m, ac)
	a = m.M
	fs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = fs
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = fs
	L0 = m.G1
	L2 = *(*int32)(unsafe.Add(a, uint32(L0)+uint32(_consts[268])))
	bi = Fn4925(m, L2)
	a = m.M
	if bi == fs {
		goto ch
	}
	L9 = m.G1
	uq = *(*int32)(unsafe.Add(a, uint32(L9)+uint32(_consts[269])))
	Ma = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ur = *(*int32)(unsafe.Add(a, uint32(Ma)+72))
	if ur == 0 {
		goto hM
	}
	Mb = m.T0[ur].(func(*base.Module, int32, int32) int32)(m, h, uq)
	a = m.M
	lE = Mb
hN:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = lE
	if lE != 0 {
		goto hO
	}
	CT = fs
	CU = 1551
	CV = 0
	CW = bi
	goto cg
hM:
	Mc = m.Env.PyObject_GetAttr(m, h, uq)
	a = m.M
	lE = Mc
	goto hN
hO:
	Md = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	Me = m.G27
	if Md == Me {
		goto hP
	}
	bN = bi
	gW = a4
	gX = -2147483646
a2:
	Mf = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Mf
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ar
	Mg = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Mg
	Mh = Fn4931(m, bN, gW, gX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = Mh
	Mi = *(*int32)(unsafe.Add(a, uint32(b)+248))
	Fn4894(m, Mi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	lI = *(*int32)(unsafe.Add(a, uint32(b)+244))
	uw = *(*int32)(unsafe.Add(a, uint32(lI)))
	if 1073741823 < uw {
		goto dn
	}
	ux = uw + -1
	*(*int32)(unsafe.Add(a, uint32(lI))) = ux
	if ux != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, lI)
	a = m.M
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	uy = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < uy {
		goto do
	}
	uz = uy + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = uz
	if uz != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
do:
	lJ = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if lJ == 0 {
		goto ch
	}
	Mj = m.G1
	uA = *(*int32)(unsafe.Add(a, uint32(Mj)+uint32(_consts[269])))
	Mk = *(*int32)(unsafe.Add(a, uint32(h)+4))
	uB = *(*int32)(unsafe.Add(a, uint32(Mk)+76))
	if uB == 0 {
		goto hQ
	}
	Ml = m.T0[uB].(func(*base.Module, int32, int32, int32) int32)(m, h, uA, lJ)
	a = m.M
	uC = Ml
hR:
	uD = 0
	if uD <= uC {
		goto hS
	}
	uE = 0
	oE = uD
	oF = 1551
	oG = uE
	oH = uE
	goto aI
hP:
	lF = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = lF
	ft = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	us = *(*int32)(unsafe.Add(a, uint32(lF)))
	if 1073741823 < us {
		goto hT
	}
	*(*int32)(unsafe.Add(a, uint32(lF))) = us + 1
hT:
	ut = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < ut {
		goto hU
	}
	*(*int32)(unsafe.Add(a, uint32(ft))) = ut + 1
hU:
	lG = 3
	lH = b + 128
	uu = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < uu {
		bN = ft
		gW = lH
		gX = lG
		goto a2
	}
	uv = uu + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = uv
	if uv != 0 {
		bN = ft
		gW = lH
		gX = lG
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	bN = ft
	gW = lH
	gX = lG
	goto a2
hQ:
	Mm = m.Env.PyObject_SetAttr(m, h, uA, lJ)
	a = m.M
	uC = Mm
	goto hR
hS:
	lK = *(*int32)(unsafe.Add(a, uint32(b)+220))
	uF = *(*int32)(unsafe.Add(a, uint32(lK)))
	if 1073741823 < uF {
		goto dp
	}
	uG = uF + -1
	*(*int32)(unsafe.Add(a, uint32(lK))) = uG
	if uG != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, lK)
	a = m.M
dp:
	fu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = fu
	uH = m.Env.PySequence_Contains(m, g, bh)
	a = m.M
	if uH < fu {
		goto ci
	}
	if uH == 1 {
		goto dq
	}
	Mn = m.G1
	uI = *(*int32)(unsafe.Add(a, uint32(Mn)+uint32(_consts[270])))
	Mo = *(*int32)(unsafe.Add(a, uint32(h)+4))
	uJ = *(*int32)(unsafe.Add(a, uint32(Mo)+72))
	if uJ == 0 {
		goto hV
	}
	Mp = m.T0[uJ].(func(*base.Module, int32, int32) int32)(m, h, uI)
	a = m.M
	bO = Mp
hW:
	if bO == 0 {
		goto ci
	}
	uK = 0
	Mr = m.G1
	Ms = *(*int32)(unsafe.Add(a, uint32(Mr)+uint32(_consts[271])))
	uL = m.Env.PySequence_Contains(m, bO, Ms)
	a = m.M
	if uK <= uL {
		goto hX
	}
	oE = uK
	oF = 1554
	oG = 0
	oH = bO
	goto aI
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = c7
	Fn4894(m, Z)
	a = m.M
	uX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = uX
	MB = m.G1
	uY = *(*int32)(unsafe.Add(a, uint32(MB)+uint32(_consts[270])))
	MC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	uZ = *(*int32)(unsafe.Add(a, uint32(MC)+72))
	if uZ == uX {
		goto hY
	}
	MD = m.T0[uZ].(func(*base.Module, int32, int32) int32)(m, h, uY)
	a = m.M
	gZ = MD
hZ:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = gZ
	if gZ != 0 {
		goto h0
	}
	lN = 0
	CG = fu
	CH = lN
	CI = 1556
	CJ = lN
	CK = lN
	goto ck
dr:
	*(*int32)(unsafe.Add(a, uint32(lM))) = uW + 1
	c7 = lM
	goto a3
dq:
	Mt = m.G1
	uP = *(*int32)(unsafe.Add(a, uint32(Mt)+uint32(_consts[270])))
	Mu = *(*int32)(unsafe.Add(a, uint32(h)+4))
	uQ = *(*int32)(unsafe.Add(a, uint32(Mu)+72))
	if uQ == 0 {
		goto h1
	}
	Mv = m.T0[uQ].(func(*base.Module, int32, int32) int32)(m, h, uP)
	a = m.M
	bP = Mv
h2:
	if bP != 0 {
		goto h3
	}
	oI = fu
	oJ = 1555
	goto aH
hV:
	Mq = m.Env.PyObject_GetAttr(m, h, uI)
	a = m.M
	bO = Mq
	goto hW
hX:
	uM = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < uM {
		goto ds
	}
	uN = uM + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = uN
	if uN != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
ds:
	if uL == 1 {
		goto dq
	}
	lL = m.G21
	uO = *(*int32)(unsafe.Add(a, uint32(lL)))
	if uO < 1073741824 {
		uW = uO
		lM = lL
		goto dr
	}
	c7 = lL
	goto a3
h1:
	Mw = m.Env.PyObject_GetAttr(m, h, uP)
	a = m.M
	bP = Mw
	goto h2
h3:
	uR = 0
	Mx = m.G1
	My = *(*int32)(unsafe.Add(a, uint32(Mx)+uint32(_consts[272])))
	uS = m.Env.PySequence_Contains(m, bP, My)
	a = m.M
	if !(uR <= uS) {
		oE = uR
		oF = 1555
		oG = 0
		oH = bP
		goto aI
	}
	uT = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < uT {
		goto dt
	}
	uU = uT + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = uU
	if uU != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
dt:
	Mz = m.G22
	MA = m.G21
	if uS != 0 {
		goto h4
	}
	gY = Mz
h5:
	uV = *(*int32)(unsafe.Add(a, uint32(gY)))
	if 1073741823 < uV {
		c7 = gY
		goto a3
	}
	uW = uV
	lM = gY
	goto dr
h4:
	gY = MA
	goto h5
hY:
	ME = m.Env.PyObject_GetAttr(m, h, uY)
	a = m.M
	gZ = ME
	goto hZ
h0:
	c8 = 0
	MF = m.G1
	MG = *(*int32)(unsafe.Add(a, uint32(MF)+uint32(_consts[273])))
	u0 = m.Env.PySequence_Contains(m, gZ, MG)
	a = m.M
	if !(c8 <= u0) {
		fY = 1556
		fZ = c8
		goto l
	}
	lO = *(*int32)(unsafe.Add(a, uint32(b)+220))
	u1 = *(*int32)(unsafe.Add(a, uint32(lO)))
	if 1073741823 < u1 {
		goto du
	}
	u2 = u1 + -1
	*(*int32)(unsafe.Add(a, uint32(lO))) = u2
	if u2 != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, lO)
	a = m.M
du:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	if u0 != 1 {
		goto h6
	}
	MH = Fn5273(m, L, bh)
	a = m.M
	if MH == -1 {
		fY = 1557
		fZ = c8
		goto l
	}
h6:
	MI = m.G5
	if I == MI {
		goto u
	}
	MJ = m.G1
	u3 = *(*int32)(unsafe.Add(a, uint32(MJ)+uint32(_consts[274])))
	MK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	u4 = *(*int32)(unsafe.Add(a, uint32(MK)+72))
	if u4 == 0 {
		goto h7
	}
	ML = m.T0[u4].(func(*base.Module, int32, int32) int32)(m, h, u3)
	a = m.M
	bQ = ML
h8:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bQ
	if bQ != 0 {
		goto h9
	}
	fY = 1561
	fZ = c8
	goto l
u:
	MS = m.G1
	MT = *(*int32)(unsafe.Add(a, uint32(MS)+uint32(_consts[275])))
	vf = Fn4925(m, MT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = vf
	if vf == 0 {
		oD = c8
		goto aJ
	}
	MU = m.G1
	vg = *(*int32)(unsafe.Add(a, uint32(MU)+uint32(_consts[245])))
	MV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	vh = *(*int32)(unsafe.Add(a, uint32(MV)+72))
	if vh == 0 {
		goto ia
	}
	MW = m.T0[vh].(func(*base.Module, int32, int32) int32)(m, l0, vg)
	a = m.M
	lQ = MW
ib:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = lQ
	if lQ == 0 {
		oD = c8
		goto aJ
	}
	lR = *(*int32)(unsafe.Add(a, uint32(b)+244))
	MY = *(*int32)(unsafe.Add(a, uint32(lR)+4))
	MZ = m.G27
	if MY == MZ {
		goto ic
	}
	g2 = b + 128 | qe
	fw = 0
	g3 = -2147483645
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = fw
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bh
	M0 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = M0
	M1 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	M2 = Fn4931(m, M1, g2, g3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = M2
	Fn4894(m, fw)
	a = m.M
	lW = *(*int32)(unsafe.Add(a, uint32(b)+248))
	vm = *(*int32)(unsafe.Add(a, uint32(lW)))
	if 1073741823 < vm {
		goto dv
	}
	vn = vm + -1
	*(*int32)(unsafe.Add(a, uint32(lW))) = vn
	if vn != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, lW)
	a = m.M
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	lX = *(*int32)(unsafe.Add(a, uint32(b)+244))
	vo = *(*int32)(unsafe.Add(a, uint32(lX)))
	if 1073741823 < vo {
		goto dw
	}
	vp = vo + -1
	*(*int32)(unsafe.Add(a, uint32(lX))) = vp
	if vp != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, lX)
	a = m.M
dw:
	fx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = fx
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if g4 == fx {
		oD = fx
		goto aJ
	}
	vq = *(*int32)(unsafe.Add(a, uint32(g4)))
	if 1073741823 < vq {
		goto dx
	}
	vr = vq + -1
	*(*int32)(unsafe.Add(a, uint32(g4))) = vr
	if vr != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, g4)
	a = m.M
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = l0
	vs = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < vs {
		goto id
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = vs + 1
id:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c7
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l0
	M3 = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(M3)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = fy
	if fy == 0 {
		oC = fx
		goto aK
	}
	vt = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < vt {
		vu = fy
		goto ie
	}
	*(*int32)(unsafe.Add(a, uint32(fy))) = vt + 1
	M4 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	vu = M4
ie:
	M5 = m.G1
	M6 = *(*int32)(unsafe.Add(a, uint32(M5)+uint32(_consts[277])))
	M7 = m.Env.PyObject_VectorcallMethod(m, M6, b+128, int32(-2147483644), vu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = M7
	M8 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn4894(m, M8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	lY = *(*int32)(unsafe.Add(a, uint32(b)+248))
	vv = *(*int32)(unsafe.Add(a, uint32(lY)))
	if 1073741823 < vv {
		goto dy
	}
	vw = vv + -1
	*(*int32)(unsafe.Add(a, uint32(lY))) = vw
	if vw != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, lY)
	a = m.M
dy:
	vx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = vx
	vy = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if vy == vx {
		oC = fx
		goto aK
	}
	vz = 0
	M9 = m.Env.PyDict_SetItem(m, G, bh, vy)
	a = m.M
	if M9 < vz {
		oC = vz
		goto aK
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(b)+220))
	vA = *(*int32)(unsafe.Add(a, uint32(lZ)))
	if 1073741823 < vA {
		goto dz
	}
	vB = vA + -1
	*(*int32)(unsafe.Add(a, uint32(lZ))) = vB
	if vB != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, lZ)
	a = m.M
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	Na = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Z = c7
	ac = h
	ah = lB
	ai = bh
	ub = Na
	goto hD
h7:
	MM = m.Env.PyObject_GetAttr(m, h, u3)
	a = m.M
	bQ = MM
	goto h8
h9:
	u5 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < u5 {
		goto dA
	}
	u6 = u5 + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = u6
	if u6 != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	MN = m.G5
	if bQ != MN {
		goto u
	}
	u7 = 0
	u8 = m.Env.PySequence_Contains(m, I, bh)
	a = m.M
	if !(u7 <= u8) {
		Cz = 1562
		goto cm
	}
	if u8 != 1 {
		goto u
	}
	g0 = Fn4928(m, I, bh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = g0
	if g0 == 0 {
		Cz = 1564
		goto cm
	}
	MO = m.G1
	u9 = *(*int32)(unsafe.Add(a, uint32(MO)+uint32(_consts[274])))
	MP = *(*int32)(unsafe.Add(a, uint32(h)+4))
	va = *(*int32)(unsafe.Add(a, uint32(MP)+76))
	if va == 0 {
		goto ig
	}
	MQ = m.T0[va].(func(*base.Module, int32, int32, int32) int32)(m, h, u9, g0)
	a = m.M
	vb = MQ
ih:
	vc = 0
	if vc <= vb {
		goto ii
	}
	g1 = 0
	CL = g1
	CM = vc
	CN = g1
	CO = 1564
	CP = g1
	CQ = g1
	goto cj
ig:
	MR = m.Env.PyObject_SetAttr(m, h, u9, g0)
	a = m.M
	vb = MR
	goto ih
ii:
	lP = *(*int32)(unsafe.Add(a, uint32(b)+220))
	vd = *(*int32)(unsafe.Add(a, uint32(lP)))
	if 1073741823 < vd {
		goto dB
	}
	ve = vd + -1
	*(*int32)(unsafe.Add(a, uint32(lP))) = ve
	if ve != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, lP)
	a = m.M
dB:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	goto u
ia:
	MX = m.Env.PyObject_GetAttr(m, l0, vg)
	a = m.M
	lQ = MX
	goto ib
ic:
	lS = *(*int32)(unsafe.Add(a, uint32(lR)+8))
	fv = *(*int32)(unsafe.Add(a, uint32(lR)+12))
	vi = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < vi {
		goto ij
	}
	*(*int32)(unsafe.Add(a, uint32(fv))) = vi + 1
ij:
	vj = *(*int32)(unsafe.Add(a, uint32(lS)))
	if 1073741823 < vj {
		goto ik
	}
	*(*int32)(unsafe.Add(a, uint32(lS))) = vj + 1
ik:
	lT = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = lS
	lU = 4
	lV = b + 128
	vk = *(*int32)(unsafe.Add(a, uint32(lT)))
	if 1073741823 < vk {
		g2 = lV
		fw = fv
		g3 = lU
		goto a4
	}
	vl = vk + -1
	*(*int32)(unsafe.Add(a, uint32(lT))) = vl
	if vl != 0 {
		g2 = lV
		fw = fv
		g3 = lU
		goto a4
	}
	m.Env.X_Py_Dealloc(m, lT)
	a = m.M
	g2 = lV
	fw = fv
	g3 = lU
	goto a4
dl:
	NY = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(NY)+uint32(_consts[278])))
	wL = *(*int32)(unsafe.Add(a, uint32(mr)))
	if 1073741823 < wL {
		az = mr
		goto il
	}
	*(*int32)(unsafe.Add(a, uint32(mr))) = wL + 1
	NZ = m.G1
	N0 = *(*int32)(unsafe.Add(a, uint32(NZ)+uint32(_consts[278])))
	az = N0
il:
	N1 = m.G5
	wM = *(*int32)(unsafe.Add(a, uint32(N1)))
	if 1073741823 < wM {
		goto im
	}
	N2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(N2))) = wM + 1
im:
	wN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = wN
	N3 = m.G1
	N4 = *(*int32)(unsafe.Add(a, uint32(N3)+uint32(_consts[279])))
	fE = Fn4925(m, N4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fE
	N5 = m.G5
	if fE != 0 {
		goto in
	}
	ov = N5
	ow = 0
	ox = wN
	goto aM
hL:
	l6 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	vK = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 1073741823 < vK {
		goto dC
	}
	vL = vK + -1
	*(*int32)(unsafe.Add(a, uint32(l6))) = vL
	if vL != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, l6)
	a = m.M
dC:
	l7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = l7
	fz = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = l7
	fA = *(*int32)(unsafe.Add(a, uint32(L)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fA
	if fA == -1 {
		a6 = 0
		i = a6
		j = a6
		k = a6
		l = a6
		n = a6
		o = a6
		p = a6
		q = a6
		r = fz
		s = Z
		t = ac
		u = ah
		v = ai
		w = L
		x = U
		y = I
		z = c
		A = G
		B = g
		C = F
		D = a6
		O = 1573
		P = l7
		Q = a6
		goto a
	}
	Nf = m.G22
	Ng = m.G21
	if fA < 2 {
		goto io
	}
	fB = Nf
ip:
	vM = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < vM {
		goto iq
	}
	*(*int32)(unsafe.Add(a, uint32(fB))) = vM + 1
iq:
	g7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = g7
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = g7
	Nh = m.G1
	Ni = *(*int32)(unsafe.Add(a, uint32(Nh)+uint32(_consts[231])))
	fC = Fn4925(m, Ni)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = fC
	if fC == g7 {
		goto cr
	}
	Nj = m.G1
	vN = *(*int32)(unsafe.Add(a, uint32(Nj)+uint32(_consts[232])))
	Nk = *(*int32)(unsafe.Add(a, uint32(fC)+4))
	vO = *(*int32)(unsafe.Add(a, uint32(Nk)+72))
	if vO == 0 {
		goto ir
	}
	Nl = m.T0[vO].(func(*base.Module, int32, int32) int32)(m, fC, vN)
	a = m.M
	l8 = Nl
is:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = l8
	if l8 == 0 {
		goto cr
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	vP = *(*int32)(unsafe.Add(a, uint32(l9)))
	if 1073741823 < vP {
		goto dD
	}
	vQ = vP + -1
	*(*int32)(unsafe.Add(a, uint32(l9))) = vQ
	if vQ != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, l9)
	a = m.M
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	if fA < 2 {
		goto it
	}
	vR = m.G1
	ma = *(*int32)(unsafe.Add(a, uint32(vR)+uint32(_consts[280])))
	vS = *(*int32)(unsafe.Add(a, uint32(ma)))
	if 1073741824 <= vS {
		c9 = ma
		goto dE
	}
	vV = vS
	vW = ma
	vX = vR + 946192
iu:
	*(*int32)(unsafe.Add(a, uint32(vW))) = vV + 1
	Nn = *(*int32)(unsafe.Add(a, uint32(vX)))
	c9 = Nn
dE:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = c9
	No = m.G5
	if c9 != No {
		as = c9
		goto iv
	}
	Np = m.G1
	Nq = *(*int32)(unsafe.Add(a, uint32(Np)+uint32(_consts[281])))
	as = Nq
iv:
	vY = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < vY {
		g8 = c9
		goto iw
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = vY + 1
	Nr = *(*int32)(unsafe.Add(a, uint32(b)+248))
	g8 = Nr
iw:
	vZ = *(*int32)(unsafe.Add(a, uint32(g8)))
	if 1073741823 < vZ {
		goto dF
	}
	v0 = vZ + -1
	*(*int32)(unsafe.Add(a, uint32(g8))) = v0
	if v0 != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, g8)
	a = m.M
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	Ns = m.G5
	if fz != Ns {
		g9 = fz
		goto ix
	}
	Nt = m.G1
	Nu = *(*int32)(unsafe.Add(a, uint32(Nt)+uint32(_consts[281])))
	g9 = Nu
ix:
	v1 = *(*int32)(unsafe.Add(a, uint32(g9)))
	if 1073741823 < v1 {
		goto iy
	}
	*(*int32)(unsafe.Add(a, uint32(g9))) = v1 + 1
iy:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = g9
	Nv = m.G1
	v2 = *(*int32)(unsafe.Add(a, uint32(Nv)+uint32(_consts[233])))
	Nw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v3 = *(*int32)(unsafe.Add(a, uint32(Nw)+72))
	if v3 == 0 {
		goto iz
	}
	Nx = m.T0[v3].(func(*base.Module, int32, int32) int32)(m, d, v2)
	a = m.M
	ha = Nx
iA:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ha
	v4 = 0
	mc = 1575
	if ha == v4 {
		goto cs
	}
	Nz = m.G1
	fD = m.Env.PyObject_Repr(m, ha)
	a = m.M
	if fD != 0 {
		goto iB
	}
	v5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = v5
	Cl = mc
	Cm = v5
	Cn = as
	goto cq
io:
	fB = Ng
	goto ip
ir:
	Nm = m.Env.PyObject_GetAttr(m, fC, vN)
	a = m.M
	l8 = Nm
	goto is
it:
	vT = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(vT)+uint32(_consts[282])))
	vU = *(*int32)(unsafe.Add(a, uint32(mb)))
	if 1073741823 < vU {
		c9 = mb
		goto dE
	}
	vV = vU
	vW = mb
	vX = vT + 941864
	goto iu
iz:
	Ny = m.Env.PyObject_GetAttr(m, d, v2)
	a = m.M
	ha = Ny
	goto iA
iB:
	NA = *(*int32)(unsafe.Add(a, uint32(Nz)+uint32(_consts[283])))
	NB = *(*int32)(unsafe.Add(a, uint32(fD)+4))
	NC = m.G26
	if NB != NC {
		goto iC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = fD
	bR = fD
iD:
	me = *(*int32)(unsafe.Add(a, uint32(b)+240))
	v6 = *(*int32)(unsafe.Add(a, uint32(me)))
	if 1073741823 < v6 {
		goto dG
	}
	v7 = v6 + -1
	*(*int32)(unsafe.Add(a, uint32(me))) = v7
	if v7 != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, me)
	a = m.M
dG:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	if fA < 2 {
		goto iE
	}
	v8 = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(v8)+uint32(_consts[284])))
	v9 = *(*int32)(unsafe.Add(a, uint32(mf)))
	if 1073741824 <= v9 {
		da = mf
		goto dH
	}
	wc = mf
	wd = v9
	we = v8 + 944444
iF:
	*(*int32)(unsafe.Add(a, uint32(wc))) = wd + 1
	ND = *(*int32)(unsafe.Add(a, uint32(we)))
	da = ND
dH:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = da
	NE = m.G5
	if da != NE {
		a7 = da
		goto iG
	}
	NF = m.G1
	NG = *(*int32)(unsafe.Add(a, uint32(NF)+uint32(_consts[281])))
	a7 = NG
iG:
	wf = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < wf {
		hb = da
		goto iH
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = wf + 1
	NH = *(*int32)(unsafe.Add(a, uint32(b)+240))
	hb = NH
iH:
	wg = *(*int32)(unsafe.Add(a, uint32(hb)))
	if 1073741823 < wg {
		goto dI
	}
	wh = wg + -1
	*(*int32)(unsafe.Add(a, uint32(hb))) = wh
	if wh != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, hb)
	a = m.M
dI:
	wi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = wi
	mh = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = mh
	hc = m.G1
	NI = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = NI
	wj = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = wj
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = wj
	NJ = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = NJ
	NK = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = NK
	NL = *(*int32)(unsafe.Add(a, uint32(mh)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = as
	NM = *(*int32)(unsafe.Add(a, uint32(as)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bR
	NN = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a7
	NO = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	wk = NN + (NM + NL) + NO + 133
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = wk
	wl = *(*int32)(unsafe.Add(a, uint32(a7)+16))
	hd = 25
	he = 31
	hf = 2
	hg = 7
	wm = *(*int32)(unsafe.Add(a, uint32(bR)+16))
	wn = *(*int32)(unsafe.Add(a, uint32(mh)+16))
	wo = *(*int32)(unsafe.Add(a, uint32(as)+16))
	wp = wl<<(uint(hd)%32)>>(uint(he)%32) + int32(uint32(wl)>>(uint(hf)%32))&hg | (wm<<(uint(hd)%32)>>(uint(he)%32) + int32(uint32(wm)>>(uint(hf)%32))&hg | (wn<<(uint(hd)%32)>>(uint(he)%32) + int32(uint32(wn)>>(uint(hf)%32))&hg | (wo<<(uint(hd)%32)>>(uint(he)%32) + int32(uint32(wo)>>(uint(hf)%32))&hg)))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = wp
	wq = Fn5155(m, b+128, 9, wk, wp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = wq
	if wq != 0 {
		goto iI
	}
	oy = wi
	oz = mc
	oA = a7
	oB = as
	goto aL
iC:
	md = Fn5267(m, fD, NA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = md
	if md == 0 {
		goto cs
	}
	bR = md
	goto iD
iE:
	wa = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(wa)+uint32(_consts[289])))
	wb = *(*int32)(unsafe.Add(a, uint32(mg)))
	if 1073741823 < wb {
		da = mg
		goto dH
	}
	wc = mg
	wd = wb
	we = wa + 945448
	goto iF
iI:
	wr = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < wr {
		goto dJ
	}
	ws = wr + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ws
	if ws != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
dJ:
	mi = *(*int32)(unsafe.Add(a, uint32(b)+248))
	wt = *(*int32)(unsafe.Add(a, uint32(mi)))
	if 1073741823 < wt {
		goto dK
	}
	wu = wt + -1
	*(*int32)(unsafe.Add(a, uint32(mi))) = wu
	if wu != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, mi)
	a = m.M
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	wv = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < wv {
		goto dL
	}
	ww = wv + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = ww
	if ww != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	wx = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < wx {
		goto dM
	}
	wy = wx + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = wy
	if wy != 0 {
		goto dM
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
dM:
	mj = *(*int32)(unsafe.Add(a, uint32(b)+244))
	NP = *(*int32)(unsafe.Add(a, uint32(mj)+4))
	NQ = m.G27
	if NP != NQ {
		hh = -2147483646
		hi = bk
		goto a5
	}
	mk = *(*int32)(unsafe.Add(a, uint32(mj)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = mk
	ml = *(*int32)(unsafe.Add(a, uint32(mj)+8))
	wz = *(*int32)(unsafe.Add(a, uint32(mk)))
	if 1073741823 < wz {
		goto iJ
	}
	*(*int32)(unsafe.Add(a, uint32(mk))) = wz + 1
iJ:
	wA = *(*int32)(unsafe.Add(a, uint32(ml)))
	if 1073741823 < wA {
		goto iK
	}
	*(*int32)(unsafe.Add(a, uint32(ml))) = wA + 1
iK:
	mm = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ml
	mn = 3
	mo = b + 80
	wB = *(*int32)(unsafe.Add(a, uint32(mm)))
	if 1073741823 < wB {
		hh = mn
		hi = mo
		goto a5
	}
	wC = wB + -1
	*(*int32)(unsafe.Add(a, uint32(mm))) = wC
	if wC != 0 {
		hh = mn
		hi = mo
		goto a5
	}
	m.Env.X_Py_Dealloc(m, mm)
	a = m.M
	hh = mn
	hi = mo
a5:
	NR = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = NR
	NS = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = NS
	NT = m.G60
	NU = *(*int32)(unsafe.Add(a, uint32(NT)))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = NU
	NV = *(*int32)(unsafe.Add(a, uint32(b)+244))
	NW = Fn4931(m, NV, hi, hh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = NW
	NX = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Fn4894(m, NX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	mp = *(*int32)(unsafe.Add(a, uint32(b)+240))
	wD = *(*int32)(unsafe.Add(a, uint32(mp)))
	if 1073741823 < wD {
		goto dN
	}
	wE = wD + -1
	*(*int32)(unsafe.Add(a, uint32(mp))) = wE
	if wE != 0 {
		goto dN
	}
	m.Env.X_Py_Dealloc(m, mp)
	a = m.M
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	mq = *(*int32)(unsafe.Add(a, uint32(b)+244))
	wF = *(*int32)(unsafe.Add(a, uint32(mq)))
	if 1073741823 < wF {
		goto dO
	}
	wG = wF + -1
	*(*int32)(unsafe.Add(a, uint32(mq))) = wG
	if wG != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, mq)
	a = m.M
dO:
	wH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = wH
	hj = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if hj == 0 {
		wI = 0
		oy = wH
		oz = 1574
		oA = wI
		oB = wI
		goto aL
	}
	wJ = *(*int32)(unsafe.Add(a, uint32(hj)))
	if 1073741823 < wJ {
		goto dP
	}
	wK = wJ + -1
	*(*int32)(unsafe.Add(a, uint32(hj))) = wK
	if wK != 0 {
		goto dP
	}
	m.Env.X_Py_Dealloc(m, hj)
	a = m.M
dP:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	at = fB
	au = fz
	goto dl
in:
	N6 = *(*int32)(unsafe.Add(a, uint32(fE)+4))
	N7 = m.G27
	if N6 != N7 {
		hk = -2147483647
		hl = bk
		goto a6
	}
	ms = *(*int32)(unsafe.Add(a, uint32(fE)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ms
	mt = *(*int32)(unsafe.Add(a, uint32(fE)+8))
	wO = *(*int32)(unsafe.Add(a, uint32(ms)))
	if 1073741823 < wO {
		goto iL
	}
	*(*int32)(unsafe.Add(a, uint32(ms))) = wO + 1
iL:
	wP = *(*int32)(unsafe.Add(a, uint32(mt)))
	if 1073741823 < wP {
		goto iM
	}
	*(*int32)(unsafe.Add(a, uint32(mt))) = wP + 1
iM:
	mu = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = mt
	mv = 2
	mw = b + 80
	wQ = *(*int32)(unsafe.Add(a, uint32(mu)))
	if 1073741823 < wQ {
		hk = mv
		hl = mw
		goto a6
	}
	wR = wQ + -1
	*(*int32)(unsafe.Add(a, uint32(mu))) = wR
	if wR != 0 {
		hk = mv
		hl = mw
		goto a6
	}
	m.Env.X_Py_Dealloc(m, mu)
	a = m.M
	hk = mv
	hl = mw
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	N8 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N8
	N9 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Oa = Fn4931(m, N9, hl, hk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = Oa
	Ob = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn4894(m, Ob)
	a = m.M
	hm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = hm
	mx = *(*int32)(unsafe.Add(a, uint32(b)+240))
	wS = *(*int32)(unsafe.Add(a, uint32(mx)))
	if 1073741823 < wS {
		goto dQ
	}
	wT = wS + -1
	*(*int32)(unsafe.Add(a, uint32(mx))) = wT
	if wT != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, mx)
	a = m.M
dQ:
	wU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = wU
	aA = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Oc = m.G5
	if aA == wU {
		h9 = Oc
		ia = hm
		goto s
	}
	wV = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	Od = m.G29
	if wV == Od {
		goto iN
	}
	Oe = m.G28
	if wV != Oe {
		goto iO
	}
	wW = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	if wW != 3 {
		fF = wW
		goto dR
	}
	wX = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	my = *(*int32)(unsafe.Add(a, uint32(wX)))
	wY = *(*int32)(unsafe.Add(a, uint32(my)))
	if 1073741823 < wY {
		mz = wX
		goto iP
	}
	*(*int32)(unsafe.Add(a, uint32(my))) = wY + 1
	Of = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	mz = Of
iP:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = my
	mA = *(*int32)(unsafe.Add(a, uint32(mz)+4))
	wZ = *(*int32)(unsafe.Add(a, uint32(mA)))
	if 1073741823 < wZ {
		w0 = mz
		goto iQ
	}
	*(*int32)(unsafe.Add(a, uint32(mA))) = wZ + 1
	Og = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	w0 = Og
iQ:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = mA
	mB = *(*int32)(unsafe.Add(a, uint32(w0)+8))
	w1 = *(*int32)(unsafe.Add(a, uint32(mB)))
	if 1073741823 < w1 {
		goto iR
	}
	*(*int32)(unsafe.Add(a, uint32(mB))) = w1 + 1
iR:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = mB
dS:
	mG = *(*int32)(unsafe.Add(a, uint32(b)+252))
	w8 = *(*int32)(unsafe.Add(a, uint32(mG)))
	if 1073741823 < w8 {
		goto dT
	}
	w9 = w8 + -1
	*(*int32)(unsafe.Add(a, uint32(mG))) = w9
	if w9 != 0 {
		goto dT
	}
	m.Env.X_Py_Dealloc(m, mG)
	a = m.M
dT:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
a7:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+240))
	fG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fG
	ap = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = fG
	am = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = fG
	Ox = m.G5
	Oy = m.G21
	Oz = m.G22
	xk = base.B2i32(aj == Oz) | (base.B2i32(aj == Oy) | base.B2i32(aj == Ox))
	if xk != 1 {
		goto iS
	}
	OA = m.G22
	xu = base.B2i32(aj == OA)
	goto cw
iO:
	Op = m.G5
	ao = m.Env.PyObject_GetIter(m, aA)
	a = m.M
	if ao == 0 {
		h9 = Op
		ia = hm
		goto s
	}
	mH = *(*int32)(unsafe.Add(a, uint32(b)+252))
	xa = *(*int32)(unsafe.Add(a, uint32(mH)))
	if 1073741823 < xa {
		goto dU
	}
	xb = xa + -1
	*(*int32)(unsafe.Add(a, uint32(mH))) = xb
	if xb != 0 {
		goto dU
	}
	m.Env.X_Py_Dealloc(m, mH)
	a = m.M
dU:
	xc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = xc
	Oq = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	hn = *(*int32)(unsafe.Add(a, uint32(Oq)+112))
	xd = m.T0[hn].(func(*base.Module, int32) int32)(m, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = xd
	Or = m.G1
	if xd != 0 {
		goto iT
	}
	os = Or + 27185
	ot = xc
	goto aO
iU:
	mD = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = mD
	w5 = *(*int32)(unsafe.Add(a, uint32(mD)))
	if 1073741823 < w5 {
		goto iV
	}
	*(*int32)(unsafe.Add(a, uint32(mD))) = w5 + 1
iV:
	mE = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = mE
	w6 = *(*int32)(unsafe.Add(a, uint32(mE)))
	if 1073741823 < w6 {
		goto iW
	}
	*(*int32)(unsafe.Add(a, uint32(mE))) = w6 + 1
iW:
	mF = *(*int32)(unsafe.Add(a, uint32(aA)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = mF
	w7 = *(*int32)(unsafe.Add(a, uint32(mF)))
	if 1073741823 < w7 {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(mF))) = w7 + 1
	goto dS
dR:
	if fF < 4 {
		goto iX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 3
	Oh = m.G1
	Oi = m.G17
	Oj = *(*int32)(unsafe.Add(a, uint32(Oi)))
	Ok = m.Env.PyErr_Format(m, Oj, Oh+122329, b+32)
	a = m.M
	ou = hm
	goto aN
iN:
	w2 = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	if w2 == 3 {
		goto iU
	}
	fF = w2
	goto dR
iX:
	mC = 0
	Ol = m.G5
	if fF < mC {
		h9 = Ol
		ia = mC
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fF
	w3 = m.G1
	if fF == 1 {
		goto iY
	}
	w4 = 27185
iZ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w3 + w4
	Om = m.G17
	On = *(*int32)(unsafe.Add(a, uint32(Om)))
	Oo = m.Env.PyErr_Format(m, On, w3+52540, b+48)
	a = m.M
	ou = mC
	goto aN
iY:
	w4 = 122704
	goto iZ
iT:
	xe = m.T0[hn].(func(*base.Module, int32) int32)(m, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = xe
	Os = m.G1
	if xe == 0 {
		os = Os + 122704
		ot = 1
		goto aO
	}
	xf = m.T0[hn].(func(*base.Module, int32) int32)(m, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = xf
	Ot = m.G1
	if xf == 0 {
		os = Ot + 27185
		ot = 2
		goto aO
	}
	xg = 0
	Ou = m.T0[hn].(func(*base.Module, int32) int32)(m, ao)
	a = m.M
	Ov = Fn5165(m, Ou, 3)
	a = m.M
	Ow = m.G5
	if !(xg <= Ov) {
		xh = 0
		Cg = xg
		Ch = Ow
		Ci = xh
		Cj = ao
		Ck = xh
		goto ct
	}
	xi = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < xi {
		goto a7
	}
	xj = xi + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = xj
	if xj != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	goto a7
iS:
	xl = m.Env.PyObject_IsTrue(m, aj)
	a = m.M
	OB = m.G5
	if 0 <= xl {
		xu = xl
		goto cw
	}
	B7 = OB
	B8 = 1585
	B9 = fG
	Ca = 0
	goto cv
a8:
	B7 = oq
	B8 = xC
	B9 = 0
	Ca = or
	goto cv
v:
	B6 = 0
	b0 = h5
	b1 = h6
	b2 = B6
	b3 = h7
	b4 = B6
	b5 = h8
	goto i
f7:
	ho = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ho
	OK = m.G1
	OL = *(*int32)(unsafe.Add(a, uint32(OK)+uint32(_consts[290])))
	fJ = Fn4925(m, OL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = fJ
	OM = m.G5
	xC = 1588
	if fJ == ho {
		oq = OM
		or = ho
		goto a8
	}
	ON = m.G1
	xD = *(*int32)(unsafe.Add(a, uint32(ON)+uint32(_consts[291])))
	OO = *(*int32)(unsafe.Add(a, uint32(fJ)+4))
	xE = *(*int32)(unsafe.Add(a, uint32(OO)+72))
	if xE == 0 {
		goto i0
	}
	OP = m.T0[xE].(func(*base.Module, int32, int32) int32)(m, fJ, xD)
	a = m.M
	mJ = OP
i1:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = mJ
	OR = m.G5
	if mJ == 0 {
		oq = OR
		or = ho
		goto a8
	}
	mK = *(*int32)(unsafe.Add(a, uint32(b)+244))
	xF = *(*int32)(unsafe.Add(a, uint32(mK)))
	if 1073741823 < xF {
		goto dV
	}
	xG = xF + -1
	*(*int32)(unsafe.Add(a, uint32(mK))) = xG
	if xG != 0 {
		goto dV
	}
	m.Env.X_Py_Dealloc(m, mK)
	a = m.M
dV:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	mL = *(*int32)(unsafe.Add(a, uint32(b)+240))
	OS = *(*int32)(unsafe.Add(a, uint32(mL)+4))
	OT = m.G27
	if OS != OT {
		hp = -2147483647
		hq = bk
		goto a9
	}
	mM = *(*int32)(unsafe.Add(a, uint32(mL)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = mM
	mN = *(*int32)(unsafe.Add(a, uint32(mL)+8))
	xH = *(*int32)(unsafe.Add(a, uint32(mM)))
	if 1073741823 < xH {
		goto i2
	}
	*(*int32)(unsafe.Add(a, uint32(mM))) = xH + 1
i2:
	xI = *(*int32)(unsafe.Add(a, uint32(mN)))
	if 1073741823 < xI {
		goto i3
	}
	*(*int32)(unsafe.Add(a, uint32(mN))) = xI + 1
i3:
	mO = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = mN
	mP = 2
	mQ = b + 80
	xJ = *(*int32)(unsafe.Add(a, uint32(mO)))
	if 1073741823 < xJ {
		hp = mP
		hq = mQ
		goto a9
	}
	xK = xJ + -1
	*(*int32)(unsafe.Add(a, uint32(mO))) = xK
	if xK != 0 {
		hp = mP
		hq = mQ
		goto a9
	}
	m.Env.X_Py_Dealloc(m, mO)
	a = m.M
	hp = mP
	hq = mQ
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ap
	OU = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = OU
	OV = *(*int32)(unsafe.Add(a, uint32(b)+240))
	OW = Fn4931(m, OV, hq, hp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = OW
	OX = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Fn4894(m, OX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	mR = *(*int32)(unsafe.Add(a, uint32(b)+240))
	xL = *(*int32)(unsafe.Add(a, uint32(mR)))
	if 1073741823 < xL {
		goto dW
	}
	xM = xL + -1
	*(*int32)(unsafe.Add(a, uint32(mR))) = xM
	if xM != 0 {
		goto dW
	}
	m.Env.X_Py_Dealloc(m, mR)
	a = m.M
dW:
	mS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = mS
	bS = *(*int32)(unsafe.Add(a, uint32(b)+252))
	OY = m.G5
	if bS == mS {
		oq = OY
		or = mS
		goto a8
	}
	OZ = m.G22
	if bS == OZ {
		goto dX
	}
	O0 = m.G21
	if bS == O0 {
		goto dX
	}
	O1 = m.G5
	if bS != O1 {
		goto i4
	}
dX:
	O2 = m.G22
	xP = base.B2i32(bS != O2)
	hs = bS
i5:
	xQ = *(*int32)(unsafe.Add(a, uint32(hs)))
	if 1073741823 < xQ {
		goto dY
	}
	xR = xQ + -1
	*(*int32)(unsafe.Add(a, uint32(hs))) = xR
	if xR != 0 {
		goto dY
	}
	m.Env.X_Py_Dealloc(m, hs)
	a = m.M
dY:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	O5 = m.G5
	if xP != 0 {
		goto i6
	}
	f = O5
	V = az
	goto m
i0:
	OQ = m.Env.PyObject_GetAttr(m, fJ, xD)
	a = m.M
	mJ = OQ
	goto i1
i4:
	xN = 0
	xO = m.Env.PyObject_IsTrue(m, bS)
	a = m.M
	O3 = m.G5
	if !(xN <= xO) {
		hr = 0
		i = xN
		j = hr
		k = am
		l = ap
		n = aj
		o = O3
		p = az
		q = at
		r = au
		s = Z
		t = ac
		u = ah
		v = ai
		w = L
		x = U
		y = I
		z = c
		A = G
		B = g
		C = F
		D = hr
		O = xC
		P = hr
		Q = hr
		goto a
	}
	O4 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	xP = base.B2i32(xO == 0)
	hs = O4
	goto i5
i6:
	O6 = m.G1
	mT = *(*int32)(unsafe.Add(a, uint32(O6)+uint32(_consts[292])))
	xS = *(*int32)(unsafe.Add(a, uint32(mT)))
	if 1073741823 < xS {
		fK = mT
		goto i7
	}
	*(*int32)(unsafe.Add(a, uint32(mT))) = xS + 1
	O7 = m.G1
	O8 = *(*int32)(unsafe.Add(a, uint32(O7)+uint32(_consts[292])))
	fK = O8
i7:
	xT = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < xT {
		goto dZ
	}
	xU = xT + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = xU
	if xU != 0 {
		goto dZ
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = l0
	xV = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < xV {
		goto i8
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = xV + 1
i8:
	mU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = mU
	O9 = m.G1
	Pa = *(*int32)(unsafe.Add(a, uint32(O9)+uint32(_consts[268])))
	Pb = m.G5
	mV = 1590
	bp = Fn4925(m, Pa)
	a = m.M
	if bp == mU {
		h5 = Pb
		h6 = fK
		h7 = mV
		h8 = mU
		goto v
	}
	Pc = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	Pd = m.G27
	if Pc == Pd {
		goto i9
	}
	bT = bp
	ht = -2147483646
	hu = bk
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ap
	Pe = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Pe
	Pf = Fn4931(m, bT, hu, ht)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = Pf
	Pg = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn4894(m, Pg)
	a = m.M
	x0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = x0
	x1 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < x1 {
		goto d0
	}
	x2 = x1 + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = x2
	if x2 != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
d0:
	x3 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Ph = m.G5
	if x3 == 0 {
		h5 = Ph
		h6 = fK
		h7 = mV
		h8 = x0
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x3
	Pi = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Pi
	mZ = 0
	Pj = m.G1
	Pk = *(*int32)(unsafe.Add(a, uint32(Pj)+uint32(_consts[293])))
	Pl = m.Env.PyObject_VectorcallMethod(m, Pk, b+80, int32(-2147483646), mZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = Pl
	Pm = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Fn4894(m, Pm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = mZ
	m0 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	x4 = *(*int32)(unsafe.Add(a, uint32(m0)))
	if 1073741823 < x4 {
		goto d1
	}
	x5 = x4 + -1
	*(*int32)(unsafe.Add(a, uint32(m0))) = x5
	if x5 != 0 {
		goto d1
	}
	m.Env.X_Py_Dealloc(m, m0)
	a = m.M
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	x6 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Pn = m.G5
	if x6 != 0 {
		goto ja
	}
	hv = 0
	i = mZ
	j = hv
	k = am
	l = ap
	n = aj
	o = Pn
	p = fK
	q = at
	r = au
	s = Z
	t = ac
	u = ah
	v = ai
	w = L
	x = U
	y = I
	z = c
	A = G
	B = g
	C = F
	D = hv
	O = mV
	P = hv
	Q = hv
	goto a
i9:
	mW = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = mW
	fL = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	xW = *(*int32)(unsafe.Add(a, uint32(mW)))
	if 1073741823 < xW {
		goto jb
	}
	*(*int32)(unsafe.Add(a, uint32(mW))) = xW + 1
jb:
	xX = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < xX {
		goto jc
	}
	*(*int32)(unsafe.Add(a, uint32(fL))) = xX + 1
jc:
	mX = 3
	mY = b + 80
	xY = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < xY {
		bT = fL
		ht = mX
		hu = mY
		goto ba
	}
	xZ = xY + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = xZ
	if xZ != 0 {
		bT = fL
		ht = mX
		hu = mY
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	bT = fL
	ht = mX
	hu = mY
	goto ba
ja:
	Po = m.G5
	x7 = *(*int32)(unsafe.Add(a, uint32(Po)))
	if 1073741823 < x7 {
		goto d2
	}
	Pp = m.G5
	x8 = x7 + -1
	*(*int32)(unsafe.Add(a, uint32(Pp))) = x8
	if x8 != 0 {
		goto d2
	}
	Pq = m.G5
	m.Env.X_Py_Dealloc(m, Pq)
	a = m.M
d2:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	f = x6
	V = fK
	goto m
f9:
	x9 = 0
	ya = m.Env.PyObject_IsTrue(m, am)
	a = m.M
	if x9 <= ya {
		yb = ya
		goto ga
	}
	h5 = f
	h6 = V
	h7 = 1592
	h8 = x9
	goto v
cA:
	h5 = f
	h6 = V
	h7 = 1593
	h8 = m1
	goto v
d3:
	B5 = 0
	oj = B2
	ok = f
	ol = V
	om = B5
	on = B3
	oo = B4
	op = B5
	goto cD
cz:
	PU = m.G1
	yH = *(*int32)(unsafe.Add(a, uint32(PU)+uint32(_consts[245])))
	PV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	yI = *(*int32)(unsafe.Add(a, uint32(PV)+72))
	if yI == 0 {
		goto jd
	}
	PW = m.T0[yI].(func(*base.Module, int32, int32) int32)(m, l0, yH)
	a = m.M
	db = PW
je:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = db
	nb = 1599
	if db == 0 {
		goto d4
	}
	PY = m.G1
	yJ = *(*int32)(unsafe.Add(a, uint32(PY)+uint32(_consts[294])))
	PZ = *(*int32)(unsafe.Add(a, uint32(db)+4))
	yK = *(*int32)(unsafe.Add(a, uint32(PZ)+72))
	if yK == 0 {
		goto jf
	}
	P0 = m.T0[yK].(func(*base.Module, int32, int32) int32)(m, db, yJ)
	a = m.M
	e = P0
jg:
	if e == 0 {
		goto d4
	}
	nc = *(*int32)(unsafe.Add(a, uint32(b)+252))
	yL = *(*int32)(unsafe.Add(a, uint32(nc)))
	if 1073741823 < yL {
		goto d5
	}
	yM = yL + -1
	*(*int32)(unsafe.Add(a, uint32(nc))) = yM
	if yM != 0 {
		goto d5
	}
	m.Env.X_Py_Dealloc(m, nc)
	a = m.M
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	hB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hB {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = hB + 1
	if hB == 1073741823 {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = hB + 2
d6:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = e
	yN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < yN {
		goto d7
	}
	yO = yN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = yO
	if yO != 0 {
		goto d7
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d7:
	P2 = m.G1
	yP = 0
	P3 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	P4 = *(*int32)(unsafe.Add(a, uint32(P2)+uint32(_consts[292])))
	yQ = Fn5158(m, P3, P4)
	a = m.M
	if yQ < yP {
		bY = nb
		bZ = yP
		goto d
	}
	hC = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if yQ != 0 {
		goto jh
	}
	yR = 0
	P5 = m.G1
	P6 = *(*int32)(unsafe.Add(a, uint32(P5)+uint32(_consts[230])))
	yS = Fn5158(m, hC, P6)
	a = m.M
	if yS < yR {
		h3 = yR
		h4 = nb
		goto w
	}
	nd = *(*int32)(unsafe.Add(a, uint32(b)+252))
	yT = *(*int32)(unsafe.Add(a, uint32(nd)))
	if 1073741823 < yT {
		goto d8
	}
	yU = yT + -1
	*(*int32)(unsafe.Add(a, uint32(nd))) = yU
	if yU != 0 {
		goto d8
	}
	m.Env.X_Py_Dealloc(m, nd)
	a = m.M
d8:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	if yS != 0 {
		goto d9
	}
	aa = V
n:
	nL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = nL
	Ay = 1615
	Rk = m.G1
	Rl = *(*int32)(unsafe.Add(a, uint32(Rk)+uint32(_consts[295])))
	bs = Fn4925(m, Rl)
	a = m.M
	if bs != 0 {
		goto ji
	}
	bu = f
	bv = aa
	bw = e
	bx = Ay
	by = 0
	bz = nL
	goto c
gb:
	PA = m.Env.PyObject_GetAttr(m, fM, yc)
	a = m.M
	aB = PA
	goto gc
gd:
	PE = m.Env.PyObject_GetAttr(m, d, yh)
	a = m.M
	hw = PE
	goto ge
gf:
	PG = *(*int32)(unsafe.Add(a, uint32(PF)+uint32(_consts[283])))
	PH = *(*int32)(unsafe.Add(a, uint32(hx)+4))
	PI = m.G26
	if PH != PI {
		goto jj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = hx
jk:
	m4 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	ym = *(*int32)(unsafe.Add(a, uint32(m4)))
	if 1073741823 < ym {
		goto ea
	}
	yn = ym + -1
	*(*int32)(unsafe.Add(a, uint32(m4))) = yn
	if yn != 0 {
		goto ea
	}
	m.Env.X_Py_Dealloc(m, m4)
	a = m.M
ea:
	yo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = yo
	m5 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = m5
	yp = m.G1
	PJ = *(*int32)(unsafe.Add(a, uint32(yp)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = PJ
	PK = *(*int32)(unsafe.Add(a, uint32(yp)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = PK
	PL = *(*int32)(unsafe.Add(a, uint32(m5)+8))
	yq = PL + 142
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = yq
	yr = *(*int32)(unsafe.Add(a, uint32(m5)+16))
	ys = yr<<25>>31 + int32(uint32(yr)>>2)&7
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ys
	yt = Fn5155(m, b+116, 3, yq, ys)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = yt
	if yt != 0 {
		goto jl
	}
	B2 = yo
	B3 = yj
	B4 = aB
	goto d3
jj:
	yl = Fn5267(m, hx, PG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = yl
	if yl == 0 {
		oi = m3
		goto cC
	}
	goto jk
jl:
	m6 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	yu = *(*int32)(unsafe.Add(a, uint32(m6)))
	if 1073741823 < yu {
		goto eb
	}
	yv = yu + -1
	*(*int32)(unsafe.Add(a, uint32(m6))) = yv
	if yv != 0 {
		goto eb
	}
	m.Env.X_Py_Dealloc(m, m6)
	a = m.M
eb:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	PM = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	PN = m.G27
	if PM == PN {
		goto jm
	}
	hy = -2147483646
	bU = aB
	hz = bk
bb:
	PO = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = PO
	PP = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = PP
	PQ = m.G60
	PR = *(*int32)(unsafe.Add(a, uint32(PQ)))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = PR
	PS = Fn4931(m, bU, hz, hy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = PS
	PT = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Fn4894(m, PT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	na = *(*int32)(unsafe.Add(a, uint32(b)+240))
	yA = *(*int32)(unsafe.Add(a, uint32(na)))
	if 1073741823 < yA {
		goto ec
	}
	yB = yA + -1
	*(*int32)(unsafe.Add(a, uint32(na))) = yB
	if yB != 0 {
		goto ec
	}
	m.Env.X_Py_Dealloc(m, na)
	a = m.M
ec:
	yC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = yC
	yD = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < yD {
		goto ed
	}
	yE = yD + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = yE
	if yE != 0 {
		goto ed
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
ed:
	hA = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if hA != 0 {
		goto jn
	}
	B2 = yC
	B3 = 1593
	B4 = 0
	goto d3
jm:
	m7 = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = m7
	fN = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	yw = *(*int32)(unsafe.Add(a, uint32(m7)))
	if 1073741823 < yw {
		goto jo
	}
	*(*int32)(unsafe.Add(a, uint32(m7))) = yw + 1
jo:
	yx = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < yx {
		goto jp
	}
	*(*int32)(unsafe.Add(a, uint32(fN))) = yx + 1
jp:
	m8 = 3
	m9 = b + 80
	yy = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < yy {
		hy = m8
		bU = fN
		hz = m9
		goto bb
	}
	yz = yy + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = yz
	if yz != 0 {
		hy = m8
		bU = fN
		hz = m9
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	hy = m8
	bU = fN
	hz = m9
	goto bb
jn:
	yF = *(*int32)(unsafe.Add(a, uint32(hA)))
	if 1073741823 < yF {
		goto ee
	}
	yG = yF + -1
	*(*int32)(unsafe.Add(a, uint32(hA))) = yG
	if yG != 0 {
		goto ee
	}
	m.Env.X_Py_Dealloc(m, hA)
	a = m.M
ee:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	goto cz
jd:
	PX = m.Env.PyObject_GetAttr(m, l0, yH)
	a = m.M
	db = PX
	goto je
d4:
	B1 = 0
	b0 = f
	b1 = V
	b2 = B1
	b3 = nb
	b4 = fG
	b5 = B1
	goto i
jf:
	P1 = m.Env.PyObject_GetAttr(m, db, yJ)
	a = m.M
	e = P1
	goto jg
d:
	b0 = f
	b1 = V
	b2 = e
	b3 = bY
	b4 = 0
	b5 = bZ
	goto i
w:
	B0 = 0
	oj = h3
	ok = f
	ol = V
	om = e
	on = h4
	oo = B0
	op = B0
	goto cD
ef:
	b0 = f
	b1 = V
	b2 = e
	b3 = 1602
	b4 = 0
	b5 = y9
	goto i
b:
	b0 = f
	b1 = V
	b2 = e
	b3 = ba
	b4 = bb
	b5 = 0
	goto i
bc:
	b0 = f
	b1 = V
	b2 = e
	b3 = 1608
	b4 = 0
	b5 = oh
	goto i
d9:
	if xk == 0 {
		goto jq
	}
	P7 = m.G22
	yZ = base.B2i32(aj == P7)
jr:
	if yZ == 0 {
		goto eg
	}
	hD = 0
	P8 = m.G1
	P9 = *(*int32)(unsafe.Add(a, uint32(P8)+uint32(_consts[292])))
	y0 = Fn5158(m, e, P9)
	a = m.M
	if y0 < hD {
		y3 = hD
		goto eh
	}
	if y0 == 0 {
		goto eg
	}
	Qa = m.G1
	Qb = *(*int32)(unsafe.Add(a, uint32(Qa)+uint32(_consts[231])))
	fO = Fn4925(m, Qb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fO
	hE = 1601
	if fO == 0 {
		ba = hE
		bb = hD
		goto b
	}
	Qc = m.G1
	y1 = *(*int32)(unsafe.Add(a, uint32(Qc)+uint32(_consts[232])))
	Qd = *(*int32)(unsafe.Add(a, uint32(fO)+4))
	y2 = *(*int32)(unsafe.Add(a, uint32(Qd)+72))
	if y2 == 0 {
		goto js
	}
	Qe = m.T0[y2].(func(*base.Module, int32, int32) int32)(m, fO, y1)
	a = m.M
	ne = Qe
jt:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ne
	if ne == 0 {
		ba = hE
		bb = hD
		goto b
	}
	nf = *(*int32)(unsafe.Add(a, uint32(b)+240))
	y4 = *(*int32)(unsafe.Add(a, uint32(nf)))
	if 1073741823 < y4 {
		goto ei
	}
	y5 = y4 + -1
	*(*int32)(unsafe.Add(a, uint32(nf))) = y5
	if y5 != 0 {
		goto ei
	}
	m.Env.X_Py_Dealloc(m, nf)
	a = m.M
ei:
	y6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = y6
	Qg = m.G1
	y7 = *(*int32)(unsafe.Add(a, uint32(Qg)+uint32(_consts[298])))
	Qh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	y8 = *(*int32)(unsafe.Add(a, uint32(Qh)+72))
	if y8 == y6 {
		goto ju
	}
	Qi = m.T0[y8].(func(*base.Module, int32, int32) int32)(m, d, y7)
	a = m.M
	hF = Qi
jv:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = hF
	y9 = 0
	if hF == y9 {
		goto ef
	}
	Qk = m.G1
	hG = m.Env.PyObject_Repr(m, hF)
	a = m.M
	if hG != 0 {
		goto jw
	}
	za = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = za
	ba = 1602
	bb = za
	goto b
jh:
	yV = *(*int32)(unsafe.Add(a, uint32(hC)))
	if 1073741823 < yV {
		goto ej
	}
	yW = yV + -1
	*(*int32)(unsafe.Add(a, uint32(hC))) = yW
	if yW != 0 {
		goto ej
	}
	m.Env.X_Py_Dealloc(m, hC)
	a = m.M
ej:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	goto d9
eg:
	hK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = hK
	QA = m.G1
	QB = *(*int32)(unsafe.Add(a, uint32(QA)+uint32(_consts[290])))
	br = Fn4925(m, QB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = br
	fQ = 1606
	if br == hK {
		bY = fQ
		bZ = hK
		goto d
	}
	QC = m.G1
	zF = *(*int32)(unsafe.Add(a, uint32(QC)+uint32(_consts[291])))
	QD = *(*int32)(unsafe.Add(a, uint32(br)+4))
	zG = *(*int32)(unsafe.Add(a, uint32(QD)+72))
	if zG == 0 {
		goto jx
	}
	QE = m.T0[zG].(func(*base.Module, int32, int32) int32)(m, br, zF)
	a = m.M
	nr = QE
jy:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = nr
	if nr == 0 {
		bY = fQ
		bZ = hK
		goto d
	}
	zH = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < zH {
		goto ek
	}
	zI = zH + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = zI
	if zI != 0 {
		goto ek
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
ek:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	ns = *(*int32)(unsafe.Add(a, uint32(b)+244))
	QG = *(*int32)(unsafe.Add(a, uint32(ns)+4))
	QH = m.G27
	if QG != QH {
		hL = -2147483647
		hM = bk
		goto bd
	}
	nt = *(*int32)(unsafe.Add(a, uint32(ns)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = nt
	nu = *(*int32)(unsafe.Add(a, uint32(ns)+8))
	zJ = *(*int32)(unsafe.Add(a, uint32(nt)))
	if 1073741823 < zJ {
		goto jz
	}
	*(*int32)(unsafe.Add(a, uint32(nt))) = zJ + 1
jz:
	zK = *(*int32)(unsafe.Add(a, uint32(nu)))
	if 1073741823 < zK {
		goto jA
	}
	*(*int32)(unsafe.Add(a, uint32(nu))) = zK + 1
jA:
	nv = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = nu
	nw = 2
	nx = b + 80
	zL = *(*int32)(unsafe.Add(a, uint32(nv)))
	if 1073741823 < zL {
		hL = nw
		hM = nx
		goto bd
	}
	zM = zL + -1
	*(*int32)(unsafe.Add(a, uint32(nv))) = zM
	if zM != 0 {
		hL = nw
		hM = nx
		goto bd
	}
	m.Env.X_Py_Dealloc(m, nv)
	a = m.M
	hL = nw
	hM = nx
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ap
	QI = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = QI
	QJ = *(*int32)(unsafe.Add(a, uint32(b)+244))
	QK = Fn4931(m, QJ, hM, hL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = QK
	QL = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Fn4894(m, QL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	ny = *(*int32)(unsafe.Add(a, uint32(b)+244))
	zN = *(*int32)(unsafe.Add(a, uint32(ny)))
	if 1073741823 < zN {
		goto el
	}
	zO = zN + -1
	*(*int32)(unsafe.Add(a, uint32(ny))) = zO
	if zO != 0 {
		goto el
	}
	m.Env.X_Py_Dealloc(m, ny)
	a = m.M
el:
	nz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = nz
	bV = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if bV == nz {
		bY = fQ
		bZ = nz
		goto d
	}
	QM = m.G22
	if bV == QM {
		goto em
	}
	QN = m.G21
	if bV == QN {
		goto em
	}
	QO = m.G5
	if bV != QO {
		goto jB
	}
em:
	QP = m.G22
	hN = bV
	zR = base.B2i32(bV != QP)
jC:
	zS = *(*int32)(unsafe.Add(a, uint32(hN)))
	if 1073741823 < zS {
		goto en
	}
	zT = zS + -1
	*(*int32)(unsafe.Add(a, uint32(hN))) = zT
	if zT != 0 {
		goto en
	}
	m.Env.X_Py_Dealloc(m, hN)
	a = m.M
en:
	nA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = nA
	if zR == nA {
		goto eo
	}
	QR = m.G1
	QS = *(*int32)(unsafe.Add(a, uint32(QR)+uint32(_consts[230])))
	zU = Fn5158(m, e, QS)
	a = m.M
	if zU < 0 {
		h3 = nA
		h4 = fQ
		goto w
	}
	if zU == 0 {
		goto eo
	}
	hO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = hO
	QT = m.G1
	QU = *(*int32)(unsafe.Add(a, uint32(QT)+uint32(_consts[231])))
	fR = Fn4925(m, QU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = fR
	hP = 1607
	if fR == hO {
		bY = hP
		bZ = hO
		goto d
	}
	QV = m.G1
	zV = *(*int32)(unsafe.Add(a, uint32(QV)+uint32(_consts[232])))
	QW = *(*int32)(unsafe.Add(a, uint32(fR)+4))
	zW = *(*int32)(unsafe.Add(a, uint32(QW)+72))
	if zW == 0 {
		goto jD
	}
	QX = m.T0[zW].(func(*base.Module, int32, int32) int32)(m, fR, zV)
	a = m.M
	a8 = QX
jE:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = a8
	if a8 == 0 {
		bY = hP
		bZ = hO
		goto d
	}
	nB = *(*int32)(unsafe.Add(a, uint32(b)+220))
	zX = *(*int32)(unsafe.Add(a, uint32(nB)))
	if 1073741823 < zX {
		goto ep
	}
	zY = zX + -1
	*(*int32)(unsafe.Add(a, uint32(nB))) = zY
	if zY != 0 {
		goto ep
	}
	m.Env.X_Py_Dealloc(m, nB)
	a = m.M
ep:
	zZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = zZ
	QZ = m.G1
	z0 = *(*int32)(unsafe.Add(a, uint32(QZ)+uint32(_consts[298])))
	Q0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	z1 = *(*int32)(unsafe.Add(a, uint32(Q0)+72))
	if z1 == zZ {
		goto jF
	}
	Q1 = m.T0[z1].(func(*base.Module, int32, int32) int32)(m, d, z0)
	a = m.M
	hQ = Q1
jG:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = hQ
	nC = 0
	if hQ == nC {
		oh = nC
		goto bc
	}
	Q3 = m.G1
	hR = m.Env.PyObject_Repr(m, hQ)
	a = m.M
	if hR != 0 {
		goto jH
	}
	z2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = z2
	oh = z2
	goto bc
js:
	Qf = m.Env.PyObject_GetAttr(m, fO, y1)
	a = m.M
	ne = Qf
	goto jt
eh:
	ba = 1600
	bb = y3
	goto b
jq:
	yX = 0
	yY = m.Env.PyObject_IsTrue(m, aj)
	a = m.M
	if yY < yX {
		y3 = yX
		goto eh
	}
	yZ = yY
	goto jr
ju:
	Qj = m.Env.PyObject_GetAttr(m, d, y7)
	a = m.M
	hF = Qj
	goto jv
jw:
	Ql = *(*int32)(unsafe.Add(a, uint32(Qk)+uint32(_consts[283])))
	Qm = *(*int32)(unsafe.Add(a, uint32(hG)+4))
	Qn = m.G26
	if Qm != Qn {
		goto jI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = hG
jJ:
	ng = *(*int32)(unsafe.Add(a, uint32(b)+240))
	zc = *(*int32)(unsafe.Add(a, uint32(ng)))
	if 1073741823 < zc {
		goto eq
	}
	zd = zc + -1
	*(*int32)(unsafe.Add(a, uint32(ng))) = zd
	if zd != 0 {
		goto eq
	}
	m.Env.X_Py_Dealloc(m, ng)
	a = m.M
eq:
	ze = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ze
	nh = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = nh
	zf = m.G1
	Qo = *(*int32)(unsafe.Add(a, uint32(zf)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Qo
	Qp = *(*int32)(unsafe.Add(a, uint32(zf)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Qp
	Qq = *(*int32)(unsafe.Add(a, uint32(nh)+8))
	zg = Qq + 123
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = zg
	zh = *(*int32)(unsafe.Add(a, uint32(nh)+16))
	zi = zh<<25>>31 + int32(uint32(zh)>>2)&7
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = zi
	zj = Fn5155(m, b+116, 3, zg, zi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = zj
	if zj != 0 {
		goto jK
	}
	h3 = ze
	h4 = 1602
	goto w
jI:
	zb = Fn5267(m, hG, Ql)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = zb
	if zb == 0 {
		goto ef
	}
	goto jJ
jK:
	ni = *(*int32)(unsafe.Add(a, uint32(b)+244))
	zk = *(*int32)(unsafe.Add(a, uint32(ni)))
	if 1073741823 < zk {
		goto er
	}
	zl = zk + -1
	*(*int32)(unsafe.Add(a, uint32(ni))) = zl
	if zl != 0 {
		goto er
	}
	m.Env.X_Py_Dealloc(m, ni)
	a = m.M
er:
	zm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = zm
	Qr = m.G1
	Qs = *(*int32)(unsafe.Add(a, uint32(Qr)+uint32(_consts[301])))
	zn = Fn4925(m, Qs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = zn
	if zn == 0 {
		ba = 1604
		bb = zm
		goto b
	}
	nj = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Qt = *(*int32)(unsafe.Add(a, uint32(nj)+4))
	Qu = m.G27
	if Qt == Qu {
		goto jL
	}
	dc = 0
	hH = -2147483647
	hI = bk
be:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dc
	Qv = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Qv
	Qw = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Qw
	Qx = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(Qx)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bq
	if bq != 0 {
		goto jM
	}
	ba = hE
	bb = dc
	goto b
jL:
	nk = *(*int32)(unsafe.Add(a, uint32(nj)+8))
	fP = *(*int32)(unsafe.Add(a, uint32(nj)+12))
	zo = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < zo {
		goto jN
	}
	*(*int32)(unsafe.Add(a, uint32(fP))) = zo + 1
jN:
	zp = *(*int32)(unsafe.Add(a, uint32(nk)))
	if 1073741823 < zp {
		goto jO
	}
	*(*int32)(unsafe.Add(a, uint32(nk))) = zp + 1
jO:
	nl = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = nk
	nm = 2
	nn = b + 80
	zq = *(*int32)(unsafe.Add(a, uint32(nl)))
	if 1073741823 < zq {
		dc = fP
		hH = nm
		hI = nn
		goto be
	}
	zr = zq + -1
	*(*int32)(unsafe.Add(a, uint32(nl))) = zr
	if zr != 0 {
		dc = fP
		hH = nm
		hI = nn
		goto be
	}
	m.Env.X_Py_Dealloc(m, nl)
	a = m.M
	dc = fP
	hH = nm
	hI = nn
	goto be
jM:
	zs = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < zs {
		goto jP
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = zs + 1
jP:
	Qy = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Qz = m.Env.PyObject_Vectorcall(m, Qy, hI, hH, bq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = Qz
	Fn4894(m, dc)
	a = m.M
	no = *(*int32)(unsafe.Add(a, uint32(b)+240))
	zt = *(*int32)(unsafe.Add(a, uint32(no)))
	if 1073741823 < zt {
		goto es
	}
	zu = zt + -1
	*(*int32)(unsafe.Add(a, uint32(no))) = zu
	if zu != 0 {
		goto es
	}
	m.Env.X_Py_Dealloc(m, no)
	a = m.M
es:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	np = *(*int32)(unsafe.Add(a, uint32(b)+244))
	zv = *(*int32)(unsafe.Add(a, uint32(np)))
	if 1073741823 < zv {
		goto et
	}
	zw = zv + -1
	*(*int32)(unsafe.Add(a, uint32(np))) = zw
	if zw != 0 {
		goto et
	}
	m.Env.X_Py_Dealloc(m, np)
	a = m.M
et:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	zx = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < zx {
		goto eu
	}
	zy = zx + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = zy
	if zy != 0 {
		goto eu
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
eu:
	zz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = zz
	nq = *(*int32)(unsafe.Add(a, uint32(b)+220))
	zA = *(*int32)(unsafe.Add(a, uint32(nq)))
	if 1073741823 < zA {
		goto ev
	}
	zB = zA + -1
	*(*int32)(unsafe.Add(a, uint32(nq))) = zB
	if zB != 0 {
		goto ev
	}
	m.Env.X_Py_Dealloc(m, nq)
	a = m.M
ev:
	zC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = zC
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if hJ == zC {
		ba = hE
		bb = zz
		goto b
	}
	zD = *(*int32)(unsafe.Add(a, uint32(hJ)))
	if 1073741823 < zD {
		goto ew
	}
	zE = zD + -1
	*(*int32)(unsafe.Add(a, uint32(hJ))) = zE
	if zE != 0 {
		goto ew
	}
	m.Env.X_Py_Dealloc(m, hJ)
	a = m.M
ew:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	aa = V
	goto n
jx:
	QF = m.Env.PyObject_GetAttr(m, br, zF)
	a = m.M
	nr = QF
	goto jy
jB:
	zP = 0
	zQ = m.Env.PyObject_IsTrue(m, bV)
	a = m.M
	if zQ < zP {
		bY = fQ
		bZ = zP
		goto d
	}
	QQ = *(*int32)(unsafe.Add(a, uint32(b)+252))
	hN = QQ
	zR = base.B2i32(zQ == 0)
	goto jC
eo:
	Av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Av {
		goto jQ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = Av + 1
jQ:
	Aw = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < Aw {
		aa = e
		goto n
	}
	Ax = Aw + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = Ax
	if Ax != 0 {
		aa = e
		goto n
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	aa = e
	goto n
jD:
	QY = m.Env.PyObject_GetAttr(m, fR, zV)
	a = m.M
	a8 = QY
	goto jE
jF:
	Q2 = m.Env.PyObject_GetAttr(m, d, z0)
	a = m.M
	hQ = Q2
	goto jG
jH:
	Q4 = *(*int32)(unsafe.Add(a, uint32(Q3)+uint32(_consts[283])))
	Q5 = *(*int32)(unsafe.Add(a, uint32(hR)+4))
	Q6 = m.G26
	if Q5 != Q6 {
		goto jR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = hR
jS:
	nD = *(*int32)(unsafe.Add(a, uint32(b)+220))
	z4 = *(*int32)(unsafe.Add(a, uint32(nD)))
	if 1073741823 < z4 {
		goto ex
	}
	z5 = z4 + -1
	*(*int32)(unsafe.Add(a, uint32(nD))) = z5
	if z5 != 0 {
		goto ex
	}
	m.Env.X_Py_Dealloc(m, nD)
	a = m.M
ex:
	z6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = z6
	nE = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = nE
	z7 = m.G1
	Q7 = *(*int32)(unsafe.Add(a, uint32(z7)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Q7
	Q8 = *(*int32)(unsafe.Add(a, uint32(z7)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Q8
	Q9 = *(*int32)(unsafe.Add(a, uint32(nE)+8))
	z8 = Q9 + 133
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = z8
	z9 = *(*int32)(unsafe.Add(a, uint32(nE)+16))
	Aa = z9<<25>>31 + int32(uint32(z9)>>2)&7
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = Aa
	Ab = Fn5155(m, b+116, 3, z8, Aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = Ab
	if Ab != 0 {
		goto jT
	}
	h3 = z6
	h4 = 1608
	goto w
jR:
	z3 = Fn5267(m, hR, Q4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = z3
	if z3 == 0 {
		oh = nC
		goto bc
	}
	goto jS
jT:
	nF = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Ac = *(*int32)(unsafe.Add(a, uint32(nF)))
	if 1073741823 < Ac {
		goto ey
	}
	Ad = Ac + -1
	*(*int32)(unsafe.Add(a, uint32(nF))) = Ad
	if Ad != 0 {
		goto ey
	}
	m.Env.X_Py_Dealloc(m, nF)
	a = m.M
ey:
	hS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = hS
	Ra = m.G1
	Rb = *(*int32)(unsafe.Add(a, uint32(Ra)+uint32(_consts[301])))
	Ae = Fn4925(m, Rb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = Ae
	if Ae == 0 {
		ba = 1610
		bb = hS
		goto b
	}
	Rc = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	Rd = m.G27
	if Rc == Rd {
		goto jU
	}
	bW = a8
	hT = -2147483647
	hU = bk
bf:
	Re = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Re
	Rf = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Rf
	Rg = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Rg
	Rh = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(Rh)+uint32(_consts[302])))
	if bX == 0 {
		ba = hP
		bb = hS
		goto b
	}
	Aj = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < Aj {
		goto jV
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = Aj + 1
jV:
	Ri = m.Env.PyObject_Vectorcall(m, bW, hU, hT, bX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = Ri
	Rj = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn4894(m, Rj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	nJ = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Ak = *(*int32)(unsafe.Add(a, uint32(nJ)))
	if 1073741823 < Ak {
		goto ez
	}
	Al = Ak + -1
	*(*int32)(unsafe.Add(a, uint32(nJ))) = Al
	if Al != 0 {
		goto ez
	}
	m.Env.X_Py_Dealloc(m, nJ)
	a = m.M
ez:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	nK = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Am = *(*int32)(unsafe.Add(a, uint32(nK)))
	if 1073741823 < Am {
		goto eA
	}
	An = Am + -1
	*(*int32)(unsafe.Add(a, uint32(nK))) = An
	if An != 0 {
		goto eA
	}
	m.Env.X_Py_Dealloc(m, nK)
	a = m.M
eA:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	Ao = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < Ao {
		goto eB
	}
	Ap = Ao + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = Ap
	if Ap != 0 {
		goto eB
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
eB:
	Aq = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < Aq {
		goto eC
	}
	Ar = Aq + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = Ar
	if Ar != 0 {
		goto eC
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
eC:
	As = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = As
	hV = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if hV == As {
		ba = hP
		bb = hS
		goto b
	}
	At = *(*int32)(unsafe.Add(a, uint32(hV)))
	if 1073741823 < At {
		goto eD
	}
	Au = At + -1
	*(*int32)(unsafe.Add(a, uint32(hV))) = Au
	if Au != 0 {
		goto eD
	}
	m.Env.X_Py_Dealloc(m, hV)
	a = m.M
eD:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	aa = V
	goto n
jU:
	nG = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = nG
	dd = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	Af = *(*int32)(unsafe.Add(a, uint32(nG)))
	if 1073741823 < Af {
		goto jW
	}
	*(*int32)(unsafe.Add(a, uint32(nG))) = Af + 1
jW:
	Ag = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < Ag {
		goto jX
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = Ag + 1
jX:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dd
	nH = 2
	nI = b + 80
	Ah = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < Ah {
		bW = dd
		hT = nH
		hU = nI
		goto bf
	}
	Ai = Ah + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = Ai
	if Ai != 0 {
		bW = dd
		hT = nH
		hU = nI
		goto bf
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	bW = dd
	hT = nH
	hU = nI
	goto bf
ji:
	Rm = m.G1
	Az = *(*int32)(unsafe.Add(a, uint32(Rm)+uint32(_consts[304])))
	Rn = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	AA = *(*int32)(unsafe.Add(a, uint32(Rn)+72))
	if AA == 0 {
		goto jY
	}
	Ro = m.T0[AA].(func(*base.Module, int32, int32) int32)(m, bs, Az)
	a = m.M
	nM = Ro
jZ:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = nM
	if nM != 0 {
		goto j0
	}
	bu = f
	bv = aa
	bw = e
	bx = Ay
	by = bs
	bz = nL
	goto c
jY:
	Rp = m.Env.PyObject_GetAttr(m, bs, Az)
	a = m.M
	nM = Rp
	goto jZ
j0:
	AB = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < AB {
		goto eE
	}
	AC = AB + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = AC
	if AC != 0 {
		goto eE
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
eE:
	fS = 0
	aC = m.Env.PyList_New(m, fS)
	a = m.M
	if aC == 0 {
		Fn4894(m, 0)
		a = m.M
		bu = f
		bv = aa
		bw = e
		bx = 1618
		by = aC
		bz = fS
		goto c
	}
	AD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = AD
	Rq = m.G1
	AE = *(*int32)(unsafe.Add(a, uint32(Rq)+uint32(_consts[305])))
	Rr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	AF = *(*int32)(unsafe.Add(a, uint32(Rr)+72))
	if AF == AD {
		goto j1
	}
	Rs = m.T0[AF].(func(*base.Module, int32, int32) int32)(m, c, AE)
	a = m.M
	fT = Rs
j2:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = fT
	nN = 0
	if fT == nN {
		h2 = nN
		goto bg
	}
	Ru = m.G5
	if fT != Ru {
		goto j3
	}
	AG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = AG + 22721
	Rv = m.G4
	Rw = *(*int32)(unsafe.Add(a, uint32(Rv)))
	Rx = m.Env.PyErr_Format(m, Rw, AG+122409, b+16)
	a = m.M
	h2 = nN
bg:
	Fn4894(m, h2)
	a = m.M
	bu = f
	bv = aa
	bw = e
	bx = 1620
	by = aC
	bz = fS
	goto c
j1:
	Rt = m.Env.PyObject_GetAttr(m, c, AE)
	a = m.M
	fT = Rt
	goto j2
j3:
	nO = 0
	Ry = m.G1
	Rz = *(*int32)(unsafe.Add(a, uint32(Ry)+uint32(_consts[306])))
	AH = Fn5160(m, fT, nO, Rz, b+172, b+200)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = AH
	if AH == nO {
		h2 = nO
		goto bg
	}
	nP = *(*int32)(unsafe.Add(a, uint32(b)+244))
	AI = *(*int32)(unsafe.Add(a, uint32(nP)))
	if 1073741823 < AI {
		goto eF
	}
	AJ = AI + -1
	*(*int32)(unsafe.Add(a, uint32(nP))) = AJ
	if AJ != 0 {
		goto eF
	}
	m.Env.X_Py_Dealloc(m, nP)
	a = m.M
eF:
	AK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = AK
	RA = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Fn4894(m, RA)
	a = m.M
	RB = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = RB
	RC = *(*int32)(unsafe.Add(a, uint32(b)+200))
	hW = AK
j4:
	AL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = AL
	RD = *(*int32)(unsafe.Add(a, uint32(b)+220))
	RE = *(*int32)(unsafe.Add(a, uint32(b)+172))
	RF = Fn5161(m, RD, RE, b+168, AL, b+248, RC)
	a = m.M
	switch RF + 1 {
	case 0:
		h2 = hW
		goto bg
	case 1:
		goto j5
	default:
	}
	hX = *(*int32)(unsafe.Add(a, uint32(b)+248))
	Fn4894(m, hW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = l0
	AM = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < AM {
		goto j6
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = AM + 1
j6:
	RG = m.G1
	AN = *(*int32)(unsafe.Add(a, uint32(RG)+uint32(_consts[307])))
	RH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	AO = *(*int32)(unsafe.Add(a, uint32(RH)+72))
	if AO == 0 {
		goto j7
	}
	RI = m.T0[AO].(func(*base.Module, int32, int32) int32)(m, c, AN)
	a = m.M
	de = RI
j8:
	if de == 0 {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hX
	RK = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = RK
	RL = m.G1
	RM = *(*int32)(unsafe.Add(a, uint32(RL)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = de
	AP = 0
	RN = m.Env.PyObject_VectorcallMethod(m, RM, b+80, int32(-2147483645), AP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = RN
	RO = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn4894(m, RO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = AP
	AQ = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < AQ {
		goto eH
	}
	AR = AQ + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = AR
	if AR != 0 {
		goto eH
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
eH:
	AS = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if AS == 0 {
		goto eG
	}
	RP = Fn5278(m, aC, AS)
	a = m.M
	if RP == 0 {
		hW = hX
		goto j4
	}
	Fn4894(m, hX)
	a = m.M
	bu = f
	bv = aa
	bw = e
	bx = 1618
	by = aC
	bz = fS
	goto c
eG:
	Fn4894(m, hX)
	a = m.M
	bu = f
	bv = aa
	bw = e
	bx = 1619
	by = aC
	bz = fS
	goto c
j5:
	nQ = *(*int32)(unsafe.Add(a, uint32(b)+220))
	AT = *(*int32)(unsafe.Add(a, uint32(nQ)))
	if 1073741823 < AT {
		goto eI
	}
	AU = AT + -1
	*(*int32)(unsafe.Add(a, uint32(nQ))) = AU
	if AU != 0 {
		goto eI
	}
	m.Env.X_Py_Dealloc(m, nQ)
	a = m.M
eI:
	AV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = AV
	Fn4894(m, hW)
	a = m.M
	nR = *(*int32)(unsafe.Add(a, uint32(b)+240))
	RQ = *(*int32)(unsafe.Add(a, uint32(nR)+4))
	RR = m.G27
	if RQ != RR {
		fU = AV
		hY = -2147483647
		hZ = qf
		goto bh
	}
	df = *(*int32)(unsafe.Add(a, uint32(nR)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = df
	nS = *(*int32)(unsafe.Add(a, uint32(nR)+8))
	AW = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < AW {
		goto j9
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = AW + 1
j9:
	AX = *(*int32)(unsafe.Add(a, uint32(nS)))
	if 1073741823 < AX {
		goto ka
	}
	*(*int32)(unsafe.Add(a, uint32(nS))) = AX + 1
ka:
	nT = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = nS
	nU = 2
	nV = b + 80
	AY = *(*int32)(unsafe.Add(a, uint32(nT)))
	if 1073741823 < AY {
		fU = df
		hY = nU
		hZ = nV
		goto bh
	}
	AZ = AY + -1
	*(*int32)(unsafe.Add(a, uint32(nT))) = AZ
	if AZ != 0 {
		fU = df
		hY = nU
		hZ = nV
		goto bh
	}
	m.Env.X_Py_Dealloc(m, nT)
	a = m.M
	fU = df
	hY = nU
	hZ = nV
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fU
	RS = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(RS)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = fV
	if fV == 0 {
		A9 = aC
		goto kb
	}
	A0 = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < A0 {
		A1 = fV
		goto kc
	}
	*(*int32)(unsafe.Add(a, uint32(fV))) = A0 + 1
	RT = *(*int32)(unsafe.Add(a, uint32(b)+220))
	A1 = RT
kc:
	RU = *(*int32)(unsafe.Add(a, uint32(b)+240))
	RV = m.Env.PyObject_Vectorcall(m, RU, hZ, hY, A1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = RV
	Fn4894(m, fU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	A2 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < A2 {
		goto eJ
	}
	A3 = A2 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = A3
	if A3 != 0 {
		goto eJ
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
eJ:
	nW = *(*int32)(unsafe.Add(a, uint32(b)+220))
	A4 = *(*int32)(unsafe.Add(a, uint32(nW)))
	if 1073741823 < A4 {
		goto eK
	}
	A5 = A4 + -1
	*(*int32)(unsafe.Add(a, uint32(nW))) = A5
	if A5 != 0 {
		goto eK
	}
	m.Env.X_Py_Dealloc(m, nW)
	a = m.M
eK:
	A6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = A6
	nX = *(*int32)(unsafe.Add(a, uint32(b)+240))
	A7 = *(*int32)(unsafe.Add(a, uint32(nX)))
	if 1073741823 < A7 {
		goto eL
	}
	A8 = A7 + -1
	*(*int32)(unsafe.Add(a, uint32(nX))) = A8
	if A8 != 0 {
		goto eL
	}
	m.Env.X_Py_Dealloc(m, nX)
	a = m.M
eL:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	bt = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if bt != 0 {
		goto kd
	}
	A9 = A6
kb:
	bu = f
	bv = aa
	bw = e
	bx = 1615
	by = A9
	bz = 0
	goto c
j7:
	RJ = m.Env.PyObject_GetAttr(m, c, AN)
	a = m.M
	de = RJ
	goto j8
kd:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = l0
	Ba = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Ba {
		goto ke
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Ba + 1
ke:
	RW = m.G1
	Bb = *(*int32)(unsafe.Add(a, uint32(RW)+uint32(_consts[310])))
	RX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Bc = *(*int32)(unsafe.Add(a, uint32(RX)+72))
	if Bc == 0 {
		goto kf
	}
	RY = m.T0[Bc].(func(*base.Module, int32, int32) int32)(m, c, Bb)
	a = m.M
	av = RY
kg:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = av
	nY = 1628
	if av != 0 {
		goto kh
	}
	nZ = 0
	i = nZ
	j = bt
	k = am
	l = ap
	n = aj
	o = f
	p = aa
	q = at
	r = au
	s = Z
	t = ac
	u = ah
	v = ai
	w = L
	x = U
	y = I
	z = c
	A = G
	B = g
	C = F
	D = e
	O = nY
	P = nZ
	Q = nZ
	goto a
kf:
	RZ = m.Env.PyObject_GetAttr(m, c, Bb)
	a = m.M
	av = RZ
	goto kg
kh:
	Bd = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < Bd {
		goto ki
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = Bd + 1
ki:
	n0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n0
	R0 = m.G1
	R1 = *(*int32)(unsafe.Add(a, uint32(R0)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = av
	Be = m.Env.PyObject_VectorcallMethod(m, R1, b+80, int32(-2147483647), n0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = Be
	Bf = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < Bf {
		n2 = Be
		goto kj
	}
	n1 = Bf + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = n1
	if n1 != 0 {
		Bh = n1
		goto kk
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	Bg = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < Bg {
		goto eM
	}
	Bh = Bg
kk:
	Bi = Bh + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = Bi
	if Bi != 0 {
		goto eM
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
eM:
	R2 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	n2 = R2
kj:
	Bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = Bj
	if n2 == Bj {
		of = n0
		og = nY
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n2
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bt
	R3 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = R3
	n3 = 0
	R4 = m.G1
	R5 = *(*int32)(unsafe.Add(a, uint32(R4)+uint32(_consts[311])))
	R6 = m.Env.PyObject_VectorcallMethod(m, R5, b+80, int32(-2147483645), n3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = R6
	R7 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Fn4894(m, R7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = n3
	n4 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Bk = *(*int32)(unsafe.Add(a, uint32(n4)))
	if 1073741823 < Bk {
		goto eN
	}
	Bl = Bk + -1
	*(*int32)(unsafe.Add(a, uint32(n4))) = Bl
	if Bl != 0 {
		goto eN
	}
	m.Env.X_Py_Dealloc(m, n4)
	a = m.M
eN:
	Bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = Bm
	dg = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if dg == Bm {
		of = n3
		og = nY
		goto bi
	}
	n5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = n5
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = n5
	R8 = m.G1
	R9 = *(*int32)(unsafe.Add(a, uint32(R8)+uint32(_consts[312])))
	Bn = Fn4925(m, R9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = Bn
	if Bn == n5 {
		goto x
	}
	Sa = m.G1
	Bo = *(*int32)(unsafe.Add(a, uint32(Sa)+uint32(_consts[313])))
	Sb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Bp = *(*int32)(unsafe.Add(a, uint32(Sb)+72))
	if Bp == 0 {
		goto kl
	}
	Sc = m.T0[Bp].(func(*base.Module, int32, int32) int32)(m, c, Bo)
	a = m.M
	bj = Sc
km:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bj
	if bj == 0 {
		goto x
	}
	Bq = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < Bq {
		goto kn
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = Bq + 1
kn:
	Br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Br
	Se = m.G1
	Sf = *(*int32)(unsafe.Add(a, uint32(Se)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bj
	dh = m.Env.PyObject_VectorcallMethod(m, Sf, b+80, int32(-2147483647), Br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dh
	Bs = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < Bs {
		goto eO
	}
	Bt = Bs + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = Bt
	if Bt != 0 {
		goto eO
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
eO:
	n6 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	Bu = *(*int32)(unsafe.Add(a, uint32(n6)))
	if 1073741823 < Bu {
		goto eP
	}
	Bv = Bu + -1
	*(*int32)(unsafe.Add(a, uint32(n6))) = Bv
	if Bv != 0 {
		goto eP
	}
	m.Env.X_Py_Dealloc(m, n6)
	a = m.M
eP:
	Bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = Bw
	if dh == Bw {
		goto x
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Sg = *(*int32)(unsafe.Add(a, uint32(n7)+4))
	Sh = m.G27
	if Sg != Sh {
		h0 = -2147483645
		h1 = qf
		goto bj
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = n8
	n9 = *(*int32)(unsafe.Add(a, uint32(n7)+8))
	Bx = *(*int32)(unsafe.Add(a, uint32(n8)))
	if 1073741823 < Bx {
		goto ko
	}
	*(*int32)(unsafe.Add(a, uint32(n8))) = Bx + 1
ko:
	By = *(*int32)(unsafe.Add(a, uint32(n9)))
	if 1073741823 < By {
		goto kp
	}
	*(*int32)(unsafe.Add(a, uint32(n9))) = By + 1
kp:
	oa = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = n9
	ob = 4
	oc = b + 80
	Bz = *(*int32)(unsafe.Add(a, uint32(oa)))
	if 1073741823 < Bz {
		h0 = ob
		h1 = oc
		goto bj
	}
	BA = Bz + -1
	*(*int32)(unsafe.Add(a, uint32(oa))) = BA
	if BA != 0 {
		h0 = ob
		h1 = oc
		goto bj
	}
	m.Env.X_Py_Dealloc(m, oa)
	a = m.M
	h0 = ob
	h1 = oc
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dg
	Si = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Si
	Sj = m.G1
	Sk = *(*int32)(unsafe.Add(a, uint32(Sj)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Sk
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dh
	Sl = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Sm = Fn4931(m, Sl, h1, h0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = Sm
	Sn = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Fn4894(m, Sn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	BB = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < BB {
		goto eQ
	}
	BC = BB + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = BC
	if BC != 0 {
		goto eQ
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
eQ:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	od = *(*int32)(unsafe.Add(a, uint32(b)+240))
	BD = *(*int32)(unsafe.Add(a, uint32(od)))
	if 1073741823 < BD {
		goto eR
	}
	BE = BD + -1
	*(*int32)(unsafe.Add(a, uint32(od))) = BE
	if BE != 0 {
		goto eR
	}
	m.Env.X_Py_Dealloc(m, od)
	a = m.M
eR:
	BF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = BF
	di = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if di == BF {
		goto x
	}
	BG = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < BG {
		goto eS
	}
	BH = BG + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = BH
	if BH != 0 {
		goto eS
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
eS:
	BI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = BI
	So = m.G1
	BJ = *(*int32)(unsafe.Add(a, uint32(So)+uint32(_consts[226])))
	Sp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	BK = *(*int32)(unsafe.Add(a, uint32(Sp)+72))
	if BK == BI {
		goto kq
	}
	Sq = m.T0[BK].(func(*base.Module, int32, int32) int32)(m, l0, BJ)
	a = m.M
	a9 = Sq
kr:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = a9
	BL = 1630
	if a9 != 0 {
		goto ks
	}
	BM = 0
	i = di
	j = bt
	k = am
	l = ap
	n = aj
	o = f
	p = aa
	q = at
	r = au
	s = Z
	t = ac
	u = ah
	v = ai
	w = L
	x = U
	y = I
	z = c
	A = G
	B = g
	C = F
	D = e
	O = BL
	P = BM
	Q = BM
	goto a
x:
	BZ = 0
	i = dg
	j = bt
	k = am
	l = ap
	n = aj
	o = f
	p = aa
	q = at
	r = au
	s = Z
	t = ac
	u = ah
	v = ai
	w = L
	x = U
	y = I
	z = c
	A = G
	B = g
	C = F
	D = e
	O = 1629
	P = BZ
	Q = BZ
	goto a
kt:
	BT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = BT
	Sx = *(*int32)(unsafe.Add(a, uint32(b)+232))
	Sy = *(*int32)(unsafe.Add(a, uint32(b)+236))
	Sz = *(*int32)(unsafe.Add(a, uint32(b)+224))
	Fn5258(m, fg, Sx, Sy, Sz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = oe
	fW = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if fW == BT {
		goto ku
	}
	SA = m.G1
	SB = *(*int32)(unsafe.Add(a, uint32(SA)+uint32(_consts[229])))
	fX = Fn4980(m, fW, SB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = fX
	BU = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741823 < BU {
		goto eT
	}
	BV = BU + -1
	*(*int32)(unsafe.Add(a, uint32(fW))) = BV
	if BV != 0 {
		goto eT
	}
	m.Env.X_Py_Dealloc(m, fW)
	a = m.M
eT:
	BW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = BW
	if fX == BW {
		dm = d
		dn = a5
		do = di
		dp = bt
		dq = am
		dr = ap
		ds = aj
		dt = f
		du = aa
		dv = at
		dw = au
		dx = Z
		dy = ac
		dz = ah
		dA = ai
		dB = L
		dC = U
		dD = I
		dE = c
		dF = G
		dG = g
		dH = F
		dI = ar
		dJ = e
		f0 = kK
		goto k
	}
	BX = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < BX {
		goto eU
	}
	BY = BX + -1
	*(*int32)(unsafe.Add(a, uint32(fX))) = BY
	if BY != 0 {
		goto eU
	}
	m.Env.X_Py_Dealloc(m, fX)
	a = m.M
eU:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
ku:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 0
	ih = oe
	dL = d
	dM = a5
	dN = di
	dO = bt
	dP = am
	dQ = ap
	dR = aj
	dS = f
	dT = aa
	dU = at
	dV = au
	dW = Z
	dX = ac
	dY = ah
	dZ = ai
	d0 = L
	d1 = U
	d2 = I
	d3 = c
	d4 = G
	d5 = g
	d6 = F
	d7 = ar
	d8 = e
	goto fQ
bi:
	BS = 0
	i = of
	j = bt
	k = am
	l = ap
	n = aj
	o = f
	p = aa
	q = at
	r = au
	s = Z
	t = ac
	u = ah
	v = ai
	w = L
	x = U
	y = I
	z = c
	A = G
	B = g
	C = F
	D = e
	O = og
	P = BS
	Q = BS
	goto a
kl:
	Sd = m.Env.PyObject_GetAttr(m, c, Bo)
	a = m.M
	bj = Sd
	goto km
kq:
	Sr = m.Env.PyObject_GetAttr(m, l0, BJ)
	a = m.M
	a9 = Sr
	goto kr
ks:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = a9
	BN = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < BN {
		BO = a9
		goto kv
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = BN + 1
	Ss = *(*int32)(unsafe.Add(a, uint32(b)+240))
	BO = Ss
kv:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = di
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = BO
	St = m.G1
	Su = *(*int32)(unsafe.Add(a, uint32(St)+uint32(_consts[315])))
	BP = 0
	Sv = m.Env.PyObject_VectorcallMethod(m, Su, b+80, int32(-2147483646), BP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = Sv
	Sw = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Fn4894(m, Sw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = BP
	BQ = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < BQ {
		goto eV
	}
	BR = BQ + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = BR
	if BR != 0 {
		goto eV
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
eV:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	oe = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if oe != 0 {
		goto kt
	}
	of = di
	og = BL
	goto bi
f6:
	S2 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Fn4894(m, S2)
	a = m.M
	oQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = oQ
	Fn4894(m, oL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = oQ
	S3 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Fn4894(m, S3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = oQ
	S4 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	S5 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	S6 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	Fn5258(m, fg, S4, S5, S6)
	a = m.M
	Fn4894(m, bl)
	a = m.M
	Fn4894(m, e8)
	a = m.M
	Fn4894(m, bm)
	a = m.M
	S7 = m.G1
	S8 = *(*int32)(unsafe.Add(a, uint32(S7)+uint32(_consts[229])))
	ig = Fn4980(m, ag, S8)
	a = m.M
	DV = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < DV {
		goto eW
	}
	DW = DV + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = DW
	if DW != 0 {
		goto eW
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
eW:
	S9 = m.G5
	if ig == 0 {
		aD = d
		aE = a5
		aF = i
		aG = j
		aH = k
		aI = l
		aJ = n
		aK = o
		aL = p
		aM = q
		aN = r
		aO = s
		aP = t
		aQ = u
		aR = v
		aS = w
		aT = x
		aU = y
		aV = z
		aW = A
		aX = B
		aY = C
		aZ = ar
		a0 = S9
		a1 = D
		goto o
	}
	DX = *(*int32)(unsafe.Add(a, uint32(ig)))
	if 1073741823 < DX {
		ca = d
		cb = a5
		cc = i
		cd = j
		ce = k
		cf = l
		cg = n
		ch = o
		ci = p
		cj = q
		ck = r
		cl = s
		cm = t
		cn = u
		co = v
		cp = w
		cq = x
		cr = y
		cs = z
		ct = A
		cu = B
		cv = C
		cw = ar
		cx = D
		goto r
	}
	DY = DX + -1
	*(*int32)(unsafe.Add(a, uint32(ig))) = DY
	if DY != 0 {
		ca = d
		cb = a5
		cc = i
		cd = j
		ce = k
		cf = l
		cg = n
		ch = o
		ci = p
		cj = q
		ck = r
		cl = s
		cm = t
		cn = u
		co = v
		cp = w
		cq = x
		cr = y
		cs = z
		ct = A
		cu = B
		cv = C
		cw = ar
		cx = D
		goto r
	}
	m.Env.X_Py_Dealloc(m, ig)
	a = m.M
	ca = d
	cb = a5
	cc = i
	cd = j
	ce = k
	cf = l
	cg = n
	ch = o
	ci = p
	cj = q
	ck = r
	cl = s
	cm = t
	cn = u
	co = v
	cp = w
	cq = x
	cr = y
	cs = z
	ct = A
	cu = B
	cv = C
	cw = ar
	cx = D
	goto r
f4:
	SV = m.Env.PyObject_IsTrue(m, bd)
	a = m.M
	oO = SV
	goto f5
f3:
	Tr = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Fn4894(m, Tr)
	a = m.M
	oW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = oW
	Fn4894(m, oR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = oW
	Ts = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Fn4894(m, Ts)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = oW
	Fn5258(m, e7, bl, e8, bm)
	a = m.M
	ca = dm
	cb = dn
	cc = do
	cd = dp
	ce = dq
	cf = dr
	cg = ds
	ch = dt
	ci = du
	cj = dv
	ck = dw
	cl = dx
	cm = dy
	cn = dz
	co = dA
	cp = dB
	cq = dC
	cr = dD
	cs = dE
	ct = dF
	cu = dG
	cv = dH
	cw = dI
	cx = dJ
	goto r
f1:
	Tm = m.Env.PyObject_IsTrue(m, be)
	a = m.M
	oU = Tm
	goto f2
f0:
	Tw = m.G1
	Tx = m.Env.Py_EnterRecursiveCall(m, Tw+12537)
	a = m.M
	if Tx != 0 {
		goto eX
	}
	Eq = m.T0[Ep].(func(*base.Module, int32, int32, int32) int32)(m, J, Eo, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if Eq != 0 {
		dK = Eq
		goto bQ
	}
	Ty = m.Env.PyErr_Occurred(m)
	a = m.M
	if Ty != 0 {
		goto eX
	}
	Tz = m.G1
	TA = m.G16
	TB = *(*int32)(unsafe.Add(a, uint32(TA)))
	m.Env.PyErr_SetString(m, TB, Tz+50997)
	a = m.M
eX:
	dK = 0
	goto bQ
fR:
	TJ = m.G1
	TK = m.Env.Py_EnterRecursiveCall(m, TJ+12537)
	a = m.M
	if TK != 0 {
		goto eY
	}
	EJ = m.T0[EI].(func(*base.Module, int32, int32, int32) int32)(m, J, EH, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if EJ != 0 {
		d9 = EJ
		goto bI
	}
	TL = m.Env.PyErr_Occurred(m)
	a = m.M
	if TL != 0 {
		goto eY
	}
	TM = m.G1
	TN = m.G16
	TO = *(*int32)(unsafe.Add(a, uint32(TN)))
	m.Env.PyErr_SetString(m, TO, TM+50997)
	a = m.M
eY:
	d9 = 0
	goto bI
fS:
	TT = m.G1
	TU = m.Env.Py_EnterRecursiveCall(m, TT+12537)
	a = m.M
	if TU != 0 {
		goto eZ
	}
	E7 = m.T0[E6].(func(*base.Module, int32, int32, int32) int32)(m, J, iq, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if E7 != 0 {
		a2 = E7
		goto bL
	}
	TV = m.Env.PyErr_Occurred(m)
	a = m.M
	if TV != 0 {
		goto eZ
	}
	TW = m.G1
	TX = m.G16
	TY = *(*int32)(unsafe.Add(a, uint32(TX)))
	m.Env.PyErr_SetString(m, TY, TW+50997)
	a = m.M
eZ:
	a2 = 0
	goto bL
fT:
	T4 = m.Env.PyObject_IsTrue(m, a2)
	a = m.M
	o0 = T4
	goto fU
fV:
	ir = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if ir == 0 {
		goto bk
	}
	Ff = *(*int32)(unsafe.Add(a, uint32(ir)))
	if 1073741823 < Ff {
		goto bk
	}
	Fg = Ff + -1
	*(*int32)(unsafe.Add(a, uint32(ir))) = Fg
	if Fg != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, ir)
	a = m.M
bk:
	Fh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = Fh
	if ea == Fh {
		goto bl
	}
	Fi = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < Fi {
		goto bl
	}
	Fj = Fi + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = Fj
	if Fj != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
bl:
	Fk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = Fk
	is = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if is == Fk {
		goto bm
	}
	Fl = *(*int32)(unsafe.Add(a, uint32(is)))
	if 1073741823 < Fl {
		goto bm
	}
	Fm = Fl + -1
	*(*int32)(unsafe.Add(a, uint32(is))) = Fm
	if Fm != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, is)
	a = m.M
bm:
	Fn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = Fn
	Fo = *(*int32)(unsafe.Add(a, uint32(e4)+92))
	it = *(*int32)(unsafe.Add(a, uint32(Fo)))
	*(*int32)(unsafe.Add(a, uint32(Fo))) = e5
	if it == Fn {
		goto bn
	}
	Fp = *(*int32)(unsafe.Add(a, uint32(it)))
	if 1073741823 < Fp {
		goto bn
	}
	Fq = Fp + -1
	*(*int32)(unsafe.Add(a, uint32(it))) = Fq
	if Fq != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, it)
	a = m.M
bn:
	if ax == 0 {
		goto bo
	}
	Fr = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < Fr {
		goto bo
	}
	Fs = Fr + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = Fs
	if Fs != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bo:
	if aw == 0 {
		cy = aD
		cz = aE
		cA = aF
		cB = aG
		cC = aH
		cD = aI
		cE = aJ
		cF = aK
		cG = aL
		cH = aM
		cI = aN
		cJ = aO
		cK = aP
		cL = aQ
		cM = aR
		cN = aS
		cO = aT
		cP = aU
		cQ = aV
		cR = aW
		cS = aX
		cT = aY
		cU = aZ
		cV = a0
		cW = a1
		goto g
	}
	Ft = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < Ft {
		cy = aD
		cz = aE
		cA = aF
		cB = aG
		cC = aH
		cD = aI
		cE = aJ
		cF = aK
		cG = aL
		cH = aM
		cI = aN
		cJ = aO
		cK = aP
		cL = aQ
		cM = aR
		cN = aS
		cO = aT
		cP = aU
		cQ = aV
		cR = aW
		cS = aX
		cT = aY
		cU = aZ
		cV = a0
		cW = a1
		goto g
	}
	Fu = Ft + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = Fu
	if Fu != 0 {
		cy = aD
		cz = aE
		cA = aF
		cB = aG
		cC = aH
		cD = aI
		cE = aJ
		cF = aK
		cG = aL
		cH = aM
		cI = aN
		cJ = aO
		cK = aP
		cL = aQ
		cM = aR
		cN = aS
		cO = aT
		cP = aU
		cQ = aV
		cR = aW
		cS = aX
		cT = aY
		cU = aZ
		cV = a0
		cW = a1
		goto g
	}
	Fv = aD
	Fw = aE
	Fx = aF
	Fy = aG
	Fz = aH
	FA = aI
	FB = aJ
	FC = aK
	FD = aL
	FE = aM
	FF = aN
	FG = aO
	FH = aP
	FI = aQ
	FJ = aR
	FK = aS
	FL = aT
	FM = aU
	FN = aV
	FO = aW
	FP = aX
	FQ = aY
	FR = aZ
	FS = a0
	FT = aw
	FU = a1
	goto bK
}
func Fn5960(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bo, eg, b, eh, aW, aX, bp, aY, ei, ej, L, au, ek, el, em, av int32
	var bq, h, aw, en, br, eo, bs, ep, ax, eq, er, es, bt, bu, et, c int32
	var bv, ay, eu, bw, ev, ew, ex, aZ, ey, ez, bx, by, eA, a0, v, bz int32
	var eB, bA, bB, bC, bD, eC, eD, a1, a2, bE, bF, eE, w, N, O, s int32
	var a3, bG, bH, a4, x, l, j, bI, d, g, eF, eG, aa, bJ, bK, bL int32
	var P, bM, bN, eH, bO, eI, bP, eJ, eK, k, bQ, bR, bS, az, bT, bU int32
	var eL, bV, bW, eM, a5, eN, ab, bX, bY, eO, eP, eQ, a6, bZ, b0, b1 int32
	var eR, b2, eS, b3, eT, eU, y, a7, a8, eV, b4, eW, eX, eY, a9, eZ int32
	var e0, n, b5, b6, ba, b7, b8, o, b9, t, u, p, aA, e1, e2, e3 int32
	var z, ca, cb, cc, e, cd, ce, e4, cf, e5, cg, e6, e7, f, ch, ci int32
	var cj, aB, ck, cl, e8, cm, cn, e9, bb, fa, ac, co, cp, fb, fc, fd int32
	var bc, cq, cr, cs, ct, cu, A, fe, cv, ff, cw, fg, fh, Q, bd, fi int32
	var fj, aC, aD, cx, cy, cz, cA, ad, cB, R, cC, cD, S, cE, cF, cG int32
	var cH, cI, cJ, ae, fk, fl, cK, cL, cM, cN, cO, fm, be, fn, af, cP int32
	var cQ, fo, fp, fq, cR, q, fr, cS, fs, cT, ft, fu, aE, cU, fv, fw int32
	var aF, bf, cV, cW, cX, cY, ag, cZ, c0, c1, c2, fx, aG, c3, c4, bg int32
	var c5, c6, c7, c8, bh, r, c9, da, db, fy, fz, ah, dc, dd, de, df int32
	var dg, fA, dh, di, aH, aI, ai, aj, ak, dj, dk, dl, dm, dn, do, dp int32
	var dq, dr, B, fB, fC, aJ, aK, ds, dt, du, dv, dw, al, T, dx, dy int32
	var i, dz, dA, dB, dC, dD, dE, dF, dG, fD, fE, am, dH, dI, dJ, dK int32
	var dL, dM, fF, dN, fG, dO, dP, dQ, dR, bi, bj, bk, bl, bm, C, D int32
	var E, F, G, H, I, J, dS, dT, bn, aL, aM, aN, aO, aP, aQ, aR int32
	var an, ao, ap, aq, ar, as, K, aS, dU, dV, aT, dW, dX, aU, dY, dZ int32
	var d0, d1, d2, U, V, W, X, Y, Z, d3, d4, d5, d6, d7, d8, d9 int32
	var ea, eb, ec, aV, ed, ee, ef, at int32
	var fH int64
	_, _, _, _ = em, es, ex, eY
	bo = 0
	eg = m.G0
	b = eg - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bo
	eh = m.G1
	fH = *(*int64)(unsafe.Add(a, uint32(eh)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fH
	if l3 == bo {
		goto E
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aW < 0 {
		goto a
	}
	if aW == 0 {
		goto E
	}
	switch l2 {
	case 0:
		goto F
	case 1:
		goto ao
	default:
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ax + 16744
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ax + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ax + 122704
	eq = m.G10
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = m.Env.PyErr_Format(m, er, ax+122245, b+32)
	a = m.M
a:
	ef = m.G1
	Fn5788(m, ef+16705, 685, ef+2753)
	a = m.M
	at = 0
d:
	m.G0 = b + 128
	return at
G:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	bv = 687
	ay = 0
	if c == ay {
		bn = ay
		goto H
	}
	eu = m.G5
	if c != eu {
		goto aq
	}
	bw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bw + 19817
	ev = m.G4
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = m.Env.PyErr_Format(m, ew, bw+122409, b)
	a = m.M
	bn = ay
H:
	aL = 0
	aM = bn
	aN = aL
	aO = aL
	aP = bv
	aQ = aL
	aR = aL
h:
	an = aM
	ao = aN
	ap = aO
	aq = aP
	ar = aQ
	as = aR
	K = 0
e:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aS == 0 {
		goto i
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dU {
		goto i
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = dV
	if dV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
i:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aT == 0 {
		goto j
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dW {
		goto j
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = dX
	if dX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
j:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aU == 0 {
		goto k
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dY {
		goto k
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = dZ
	if dZ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
k:
	if K == 0 {
		goto l
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < d0 {
		goto l
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = d1
	if d1 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
l:
	d2 = m.G1
	Fn5788(m, d2+16705, aq, d2+2753)
	a = m.M
	U = an
	V = ao
	W = 0
	X = ap
	Y = ar
	Z = as
I:
	if U == 0 {
		goto m
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < d3 {
		goto m
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = d4
	if d4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
m:
	if Y == 0 {
		goto n
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < d5 {
		goto n
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = d6
	if d6 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
n:
	if Z == 0 {
		goto o
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < d7 {
		goto o
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = d8
	if d8 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
o:
	if V == 0 {
		goto p
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < d9 {
		goto p
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ea
	if ea != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
p:
	if X == 0 {
		goto q
	}
	eb = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eb {
		goto q
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ec
	if ec != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
q:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aV == 0 {
		at = W
		goto d
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ed {
		at = W
		goto d
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = ee
	if ee != 0 {
		at = W
		goto d
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	at = W
	goto d
ar:
	et = m.Env.PyObject_GetAttr(m, h, br)
	a = m.M
	c = et
	goto G
as:
	if L == 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bt {
		goto a
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bu
	if bu != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto a
r:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aw
	en = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[317])))
	eo = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(eo)+72))
	if bs == aw {
		goto ar
	}
	ep = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, h, br)
	a = m.M
	c = ep
	goto G
E:
	if l2 != 1 {
		goto ap
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	bq = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bq {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bq + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = av
	h = av
	goto r
F:
	aY = 0
	ei = m.G1
	ej = Fn5889(m, l3, l1+l2<<2, b+88, aY, b+84, l2, aW, ei+16744, aY)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ej < aY {
		goto as
	}
	if l2 != 0 {
		h = L
		goto r
	}
	if L != 0 {
		h = L
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	au = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au + 16744
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = au + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au + 122704
	ek = m.G10
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_Format(m, el, au+122245, b+64)
	a = m.M
	goto a
ao:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	bp = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bp {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bp + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aX
	goto F
aq:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ey = m.G9
	ez = m.G1
	if aZ == ey {
		goto av
	}
	bx = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[318])))
	by = m.G33
	eA = base.B2i32(aZ == by)
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eA
	if aZ == by {
		goto J
	}
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a0
	if bx == a0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	v = m.Env.PyObject_VectorcallMethod(m, bx, b+88, int32(-2147483647), int32(0))
	a = m.M
	if v != 0 {
		goto ax
	}
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bz
	bn = bz
	goto H
s:
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bG {
		goto K
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bH
	if bH != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	a4 = b + 92
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = x
	l = x
	j = x
	bI = a3
	d = x
	g = x
ay:
	eF = *(*int32)(unsafe.Add(a, uint32(b)+120))
	eG = Fn5906(m, s, eF, b+124, b+108, b+112, bI)
	a = m.M
	switch eG + 1 {
	case 0:
		C = l
		D = 0
		E = j
		F = s
		G = 687
		H = d
		I = g
		J = x
		goto c
	case 1:
		goto az
	default:
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if l == 0 {
		goto t
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bJ {
		goto t
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bK
	if bK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bL
	P = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if d == bL {
		goto u
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bM {
		goto u
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bN
	if bN != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	eH = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[319])))
	eI = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(eI)+72))
	if bP == 0 {
		goto aA
	}
	eJ = m.T0[bP].(func(*base.Module, int32, int32) int32)(m, P, bO)
	a = m.M
	k = eJ
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = k
	if k != 0 {
		goto aC
	}
	dQ = j
	dR = 688
aD:
	bi = 0
	bj = dQ
	bk = dR
	bl = g
	bm = x
L:
	C = aa
	D = bi
	E = bj
	F = s
	G = bk
	H = P
	I = bl
	J = bm
c:
	dS = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dS {
		an = C
		ao = D
		ap = E
		aq = G
		ar = H
		as = I
		K = J
		goto e
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dT
	if dT != 0 {
		an = C
		ao = D
		ap = E
		aq = G
		ar = H
		as = I
		K = J
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	an = C
	ao = D
	ap = E
	aq = G
	ar = H
	as = I
	K = J
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w
	O = 0
	if w == O {
		an = ay
		ao = O
		ap = O
		aq = bv
		ar = O
		as = O
		K = O
		goto e
	}
	s = w
	a3 = N
	goto s
aw:
	eE = m.Env.PyObject_GetIter(m, c)
	a = m.M
	w = eE
	N = a0
	goto b
ax:
	bC = 0
	bD = *(*int32)(unsafe.Add(a, uint32(v)+4))
	eC = m.G29
	if bD != eC {
		goto aE
	}
	s = v
	a3 = bC
	goto s
J:
	eB = m.Env.PyDict_Size(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eB
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bA {
		w = c
		N = 1
		goto b
	}
	bB = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bA + bB
	w = c
	N = bB
	goto b
av:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 1
	goto J
aE:
	eD = m.G28
	if bD == eD {
		s = v
		a3 = bC
		goto s
	}
	a1 = m.Env.PyObject_GetIter(m, v)
	a = m.M
	a2 = 0
	bE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bE {
		w = a1
		N = a2
		goto b
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bF
	if bF != 0 {
		w = a1
		N = a2
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	w = a1
	N = a2
	goto b
M:
	bi = dO
	bj = k
	bk = dP
	bl = i
	bm = 0
	goto L
aF:
	dO = dM
	dP = 691
	goto M
N:
	fG = *(*int32)(unsafe.Add(a, uint32(b)+116))
	l = aa
	j = k
	bI = fG
	d = P
	g = dN
	goto ay
O:
	fB = *(*int32)(unsafe.Add(a, uint32(B)+4))
	fC = m.G27
	if fB == fC {
		goto aG
	}
	dw = -2147483647
	al = B
	T = 0
	dx = a4
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = T
	dy = 0
	i = Fn5779(m, al, dx, dw, dy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = i
	if T == dy {
		goto v
	}
	dz = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dz {
		goto v
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dA
	if dA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	dB = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dB {
		goto P
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dC
	if dC != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
P:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dD
	if i != 0 {
		goto aI
	}
	bi = dD
	bj = k
	bk = 689
	bl = g
	bm = 0
	goto L
Q:
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(dn))) = dr
	C = dj
	D = dk
	E = dl
	F = dm
	G = do
	H = dp
	I = dq
	J = dr
	goto c
az:
	bZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bZ {
		goto R
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b0
	if b0 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
R:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b1
	eR = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[320])))
	eS = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(eS)+72))
	if b3 == b1 {
		goto aJ
	}
	eT = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, h, b2)
	a = m.M
	y = eT
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	a7 = 693
	a8 = 0
	if y == a8 {
		aM = l
		aN = a8
		aO = j
		aP = a7
		aQ = d
		aR = g
		goto h
	}
	eV = m.G5
	if y != eV {
		goto aL
	}
	b4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b4 + 19817
	eW = m.G4
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = m.Env.PyErr_Format(m, eX, b4+122409, b+16)
	a = m.M
	aM = l
	aN = a8
	aO = j
	aP = a7
	aQ = d
	aR = g
	goto h
aA:
	eK = m.Env.PyObject_GetAttr(m, P, bO)
	a = m.M
	k = eK
	goto aB
aC:
	bQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bQ {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bQ + 1
aM:
	if j == 0 {
		goto w
	}
	bR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bR {
		goto w
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bS
	if bS != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	az = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bT = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bT {
		goto S
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = bU
	if bU != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	eL = m.G5
	if az == eL {
		dN = g
		goto N
	}
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bV
	bW = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[321])))
	a5 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[322])))
	eN = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, eM, a5, eN)
	a = m.M
	if ab == bV {
		goto aN
	}
	bX = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bX {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bX + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ab
	B = ab
	goto O
aN:
	bY = m.Env.PyErr_Occurred(m)
	a = m.M
	if bY == 0 {
		goto T
	}
	eO = m.G13
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = m.Env.PyErr_GivenExceptionMatches(m, bY, eP)
	a = m.M
	if eQ != 0 {
		goto aP
	}
	dj = aa
	dk = 0
	dl = k
	dm = s
	dn = b + 104
	do = 689
	dp = P
	dq = g
	goto Q
T:
	a6 = Fn5791(m, a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a6
	if a6 != 0 {
		B = a6
		goto O
	}
	dQ = k
	dR = 689
	goto aD
aP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
aJ:
	eU = m.Env.PyObject_GetAttr(m, h, b2)
	a = m.M
	y = eU
	goto aK
aL:
	a9 = 0
	eZ = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[318])))
	n = Fn5905(m, y, a9, e0, b+124, b+116)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n
	if n == a9 {
		aM = l
		aN = a9
		aO = j
		aP = a7
		aQ = d
		aR = g
		goto h
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b5 {
		goto U
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b6
	if b6 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
U:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ba
	b7 = j
	b8 = ba
	o = g
	b9 = l
aQ:
	t = b9
	u = b8
	p = b7
V:
	aA = 0
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	e3 = Fn5906(m, n, e1, b+120, b+104, b+112, e2)
	a = m.M
	switch e3 + 1 {
	case 0:
		C = t
		D = u
		E = p
		F = n
		G = 693
		H = d
		I = o
		J = aA
		goto c
	case 1:
		goto aR
	default:
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if t == 0 {
		goto x
	}
	ca = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ca {
		goto x
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cb
	if cb != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
x:
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cc
	e = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if u == cc {
		goto y
	}
	cd = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cd {
		goto y
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ce
	if ce != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
y:
	e4 = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[319])))
	e5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(e5)+72))
	if cg == 0 {
		goto aS
	}
	e6 = m.T0[cg].(func(*base.Module, int32, int32) int32)(m, e, cf)
	a = m.M
	f = e6
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	if f != 0 {
		goto aU
	}
	ai = p
	aj = 695
	ak = aA
f:
	C = z
	D = e
	E = ai
	F = n
	G = aj
	H = d
	I = o
	J = ak
	goto c
g:
	ai = f
	aj = aH
	ak = aI
	goto f
W:
	ai = f
	aj = 703
	ak = ae
	goto f
aV:
	C = z
	D = e
	E = f
	F = n
	G = dh
	H = d
	I = r
	J = di
	goto c
aW:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cN
	cO = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[321])))
	be = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[322])))
	fn = *(*int32)(unsafe.Add(a, uint32(be)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, fm, be, fn)
	a = m.M
	if af == cN {
		goto aX
	}
	cP = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cP {
		q = af
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cP + 1
	q = af
X:
	fr = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[323])))
	fs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(fs)+72))
	if cT == 0 {
		goto aY
	}
	ft = m.T0[cT].(func(*base.Module, int32, int32) int32)(m, e, cS)
	a = m.M
	aE = ft
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aE
	cU = 703
	if aE != 0 {
		goto a0
	}
	ai = f
	aj = cU
	ak = q
	goto f
Y:
	fe = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[323])))
	ff = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(ff)+72))
	if cw == 0 {
		goto a1
	}
	fg = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, e, cv)
	a = m.M
	Q = fg
a2:
	bd = 701
	if Q == 0 {
		aH = bd
		aI = aA
		goto g
	}
	fi = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fj = m.G27
	if fi == fj {
		goto a3
	}
	ad = A
	cB = -2147483647
	R = 0
	cC = a4
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = R
	cD = 0
	S = Fn5779(m, ad, cC, cB, cD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = S
	if R == cD {
		goto z
	}
	cE = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cE {
		goto z
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cF
	if cF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	cG = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cG {
		goto Z
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cH
	if cH != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
Z:
	cI = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cI {
		goto aa
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cJ
	if cJ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aa:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ae
	if S == ae {
		aH = bd
		aI = ae
		goto g
	}
	fk = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[324])))
	cK = m.Env.PyObject_HasAttrWithError(m, S, fl)
	a = m.M
	if cK == -1 {
		aH = bd
		aI = ae
		goto g
	}
	cL = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cL {
		goto ab
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cM
	if cM != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	if cK != 0 {
		t = z
		u = e
		p = f
		goto V
	}
	goto aW
aR:
	cq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cq {
		goto ac
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cr
	if cr != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ac:
	cs = m.G5
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < ct {
		U = t
		V = u
		W = cs
		X = p
		Y = d
		Z = o
		goto I
	}
	cu = m.G5
	*(*int32)(unsafe.Add(a, uint32(cu))) = ct + 1
	U = t
	V = u
	W = cu
	X = p
	Y = d
	Z = o
	goto I
aS:
	e7 = m.Env.PyObject_GetAttr(m, e, cf)
	a = m.M
	f = e7
	goto aT
aU:
	ch = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ch {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ch + 1
a5:
	if p == 0 {
		goto A
	}
	ci = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ci {
		goto A
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cj
	if cj != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
A:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ck = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ck {
		goto ad
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = cl
	if cl != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	e8 = m.G5
	if aB == e8 {
		t = z
		u = e
		p = f
		goto V
	}
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cm
	cn = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[321])))
	bb = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[325])))
	fa = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, e9, bb, fa)
	a = m.M
	if ac == cm {
		goto a6
	}
	co = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < co {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = co + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ac
	A = ac
	goto Y
a6:
	cp = m.Env.PyErr_Occurred(m)
	a = m.M
	if cp == 0 {
		goto ae
	}
	fb = m.G13
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = m.Env.PyErr_GivenExceptionMatches(m, cp, fc)
	a = m.M
	if fd != 0 {
		goto a8
	}
	dj = z
	dk = e
	dl = f
	dm = n
	dn = b + 108
	do = 701
	dp = d
	dq = o
	goto Q
ae:
	bc = Fn5791(m, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bc
	if bc != 0 {
		A = bc
		goto Y
	}
	ai = f
	aj = 701
	ak = aA
	goto f
a8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ae
a1:
	fh = m.Env.PyObject_GetAttr(m, e, cv)
	a = m.M
	Q = fh
	goto a2
a3:
	aC = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cx {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = cx + 1
a9:
	cy = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cy {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = cy + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aD
	cz = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cz {
		goto af
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cA
	if cA != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
af:
	ad = aD
	cB = 2
	R = aC
	cC = b + 88
	goto a4
aX:
	cQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cQ == 0 {
		goto bb
	}
	fo = m.G13
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = m.Env.PyErr_GivenExceptionMatches(m, cQ, fp)
	a = m.M
	if fq == 0 {
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bb:
	cR = Fn5791(m, be)
	a = m.M
	if cR == 0 {
		goto W
	}
	q = cR
	goto X
aY:
	fu = m.Env.PyObject_GetAttr(m, e, cS)
	a = m.M
	aE = fu
	goto aZ
a0:
	fv = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fw = m.G27
	if fv == fw {
		goto bc
	}
	ag = q
	cZ = 0
	c0 = -2147483646
	c1 = a4
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cZ
	c2 = 0
	fx = Fn5779(m, ag, c1, c0, c2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fx
	aG = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aG == c2 {
		goto B
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < c3 {
		goto B
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = c4
	if c4 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	bg = *(*int32)(unsafe.Add(a, uint32(b)+104))
	c5 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < c5 {
		goto ag
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = c6
	if c6 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	c7 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c7 {
		goto ah
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = c8
	if c8 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ah:
	bh = 0
	r = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if r == bh {
		aH = cU
		aI = bh
		goto g
	}
	if o == 0 {
		goto C
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c9 {
		goto C
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = da
	if da != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	db = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < db {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = db + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h
	fy = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	ah = m.Env.PyObject_VectorcallMethod(m, fz, b+88, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ah
	dc = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dc {
		goto ai
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dd
	if dd != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ai:
	if ah != 0 {
		goto bf
	}
	dh = 704
	di = bh
bg:
	goto aV
bc:
	aF = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aF
	bf = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cV {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cV + 1
bh:
	cW = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < cW {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = cW + 1
bi:
	cX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cX {
		goto aj
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cY
	if cY != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aj:
	ag = bf
	cZ = aF
	c0 = 3
	c1 = b + 88
	goto bd
bf:
	de = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < de {
		goto ak
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = df
	if df != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ak:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dg
	fA = m.Env.PyObject_SetAttr(m, h, z, r)
	a = m.M
	if fA != -1 {
		b7 = f
		b8 = e
		o = r
		b9 = z
		goto aQ
	}
	dh = 705
	di = dg
	goto bg
aG:
	aJ = *(*int32)(unsafe.Add(a, uint32(B)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(B)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ds {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ds + 1
bj:
	dt = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dt {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = dt + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aK
	du = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < du {
		goto al
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dv
	if dv != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
al:
	dw = 2
	al = aK
	T = aJ
	dx = b + 88
	goto aH
aI:
	if g == 0 {
		goto D
	}
	dE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dE {
		goto D
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dF
	if dF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = i
	dG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dG {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = dG + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h
	fD = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	am = m.Env.PyObject_VectorcallMethod(m, fE, b+88, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = am
	dH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dH {
		goto am
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dI
	if dI != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
am:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dJ
	if am == 0 {
		dO = dJ
		dP = 690
		goto M
	}
	dK = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dK {
		goto an
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dL
	if dL != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
an:
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dM
	fF = m.Env.PyObject_SetAttr(m, h, aa, i)
	a = m.M
	if fF == -1 {
		goto aF
	}
	dN = i
	goto N
}
