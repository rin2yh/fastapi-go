//go:build !arm64 && !amd64

package p27

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p26"
	"unsafe"
)

func Fn2149(m *base.Module, l0 int32) int32 {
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
	gp = m.Env.PyImport_AddModuleRef(m, gn+14628)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[2]))) = gp
	if gp == 0 {
		aw = dV
		goto i
	}
	gq = m.G1
	gr = m.Env.PyImport_AddModuleRef(m, gq+50455)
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
	rD = m.Env.PyObject_SetAttrString(m, rB, eP+79008, rC)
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eR + 20615
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eR + 43003
	gu = b + 48
	rF = m.Env.PyOS_snprintf(m, gu, int32(200), eR+57353, b+gt)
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
	gy = m.Env.PyBytes_FromStringAndSize(m, gx+104795, eU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[5]))) = gy
	if gy == eU {
		aw = eU
		goto i
	}
	eV = 0
	gz = m.G1
	gA = m.Env.PyUnicode_FromStringAndSize(m, gz+104795, eV)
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
	rJ = int32(*(*uint8)(unsafe.Add(a, uint32(rI+214864+eX))))
	bL = gC
	dW = rJ | 65280
	a9 = eX + 1
cn:
	if dW&1 == 0 {
		goto co
	}
	rK = m.G1
	rL = int32(*(*uint8)(unsafe.Add(a, uint32(rK+214864+a9))))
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
	m.Env.PyErr_SetString(m, rA, ry+101582)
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
	Fn2171(m, gh+20610, c, gh+1602)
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
	rQ = int32(*(*uint16)(unsafe.Add(a, uint32(rP+213200+d0))))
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
	gF = rM + 214864 + a9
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
	rO = int32(*(*uint8)(unsafe.Add(a, uint32(rN+214864+a9+2))))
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
	m.Env.PyErr_SetString(m, D1, DZ+56996)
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
	rT = int32(*(*uint16)(unsafe.Add(a, uint32(gN+214784+d3+80))))
	gO = rT & 2047
	gP = m.Env.PyBytes_FromStringAndSize(m, cA+e5, gO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gN+803396+d3+1944))) = gP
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
	*(*int32)(unsafe.Add(a, uint32(rS+803396+d0+292))) = d2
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
	rV = *(*int32)(unsafe.Add(a, uint32(rU+803396+e8)))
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
	g1 = Fn2150(m, 0, g0+669824, cC)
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
	g5 = Fn2150(m, r6, e9+669912, 0)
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
	sf = m.Env.PyDict_GetItemString(m, fb, se+20615)
	a = m.M
	if sf != 0 {
		goto cK
	}
	g6 = m.G1
	sg = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[0])))
	sh = m.Env.PyDict_SetItemString(m, fb, g6+20615, sg)
	a = m.M
	if sh < 0 {
		goto f
	}
cK:
	si = Fn2151(m)
	a = m.M
	if si < 0 {
		goto f
	}
	sj = Fn2152(m)
	a = m.M
	if sj < 0 {
		goto f
	}
	sk = Fn2153(m)
	a = m.M
	if sk < 0 {
		goto f
	}
	sl = Fn2154(m)
	a = m.M
	if sl < 0 {
		goto f
	}
	sm = Fn2155(m)
	a = m.M
	if sm < 0 {
		goto f
	}
	sn = Fn2156(m)
	a = m.M
	if sn < 0 {
		goto f
	}
	so = Fn2157(m)
	a = m.M
	if so < 0 {
		goto f
	}
	sp = Fn2158(m)
	a = m.M
	if sp < 0 {
		goto f
	}
	sq = Fn2159(m)
	a = m.M
	if sq < 0 {
		goto f
	}
	aO = 1
	sr = Fn2160(m)
	a = m.M
	if sr < 0 {
		aw = aO
		goto i
	}
	cD = 0
	ss = m.G1
	st = *(*int32)(unsafe.Add(a, uint32(ss)+uint32(_consts[15])))
	bM = Fn2161(m, st, cD, cD, cD, cD)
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
	bN = Fn2161(m, sy, cE, cE, cE, cE)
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
	ag = Fn2161(m, sE, b+48, 2, fd, fd)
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
	bO = Fn2162(m, ag, hf)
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
	bP = Fn2162(m, ag, he)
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
	ba = Fn2161(m, sM, b+48, 1, fe, fe)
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
	bQ = Fn2162(m, ba, hq)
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
	ah = Fn2161(m, sT, b+48, 2, fg, fg)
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
	bR = Fn2162(m, ah, hy)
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
	bS = Fn2162(m, ah, hx)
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
	bb = Fn2161(m, s1, b+48, 1, fh, fh)
	a = m.M
	if bb == 0 {
		c = 10
		d = 1
		goto a
	}
	hI = 10
	s2 = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(s2)+uint32(_consts[25])))
	bT = Fn2162(m, bb, hJ)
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
	D = Fn2161(m, ta, b+48, 4, fi, fi)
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
	bU = Fn2162(m, D, hS)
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
	bV = Fn2162(m, D, hR)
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
	bW = Fn2162(m, D, hQ)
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
	bX = Fn2162(m, D, hP)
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
	bc = Fn2161(m, to, b+48, 1, fj, fj)
	a = m.M
	if bc == 0 {
		c = 13
		d = 1
		goto a
	}
	h8 = 13
	tp = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(tp)+uint32(_consts[32])))
	bY = Fn2162(m, bc, h9)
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
	E = Fn2161(m, tv, b+48, 4, fk, fk)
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
	bZ = Fn2162(m, E, ij)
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
	b0 = Fn2162(m, E, ii)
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
	b1 = Fn2162(m, E, ih)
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
	b2 = Fn2162(m, E, ig)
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
	bd = Fn2161(m, tJ, b+48, 1, fl, fl)
	a = m.M
	if bd == 0 {
		c = 15
		d = 1
		goto a
	}
	iz = 15
	tK = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(tK)+uint32(_consts[39])))
	b3 = Fn2162(m, bd, iA)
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
	be = Fn2161(m, tP, b+48, 1, fm, fm)
	a = m.M
	if be == 0 {
		c = 16
		d = 1
		goto a
	}
	iH = 16
	tQ = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(tQ)+uint32(_consts[41])))
	b4 = Fn2162(m, be, iI)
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
	bf = Fn2161(m, tV, b+48, 1, fn, fn)
	a = m.M
	if bf == 0 {
		c = 18
		d = 1
		goto a
	}
	iP = 18
	tW = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(tW)+uint32(_consts[43])))
	b5 = Fn2162(m, bf, iQ)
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
	bg = Fn2161(m, t1, b+48, 1, fo, fo)
	a = m.M
	if bg == 0 {
		c = 19
		d = 1
		goto a
	}
	iX = 19
	t2 = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(t2)+uint32(_consts[45])))
	b6 = Fn2162(m, bg, iY)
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
	bh = Fn2161(m, t7, b+48, 1, t8, 2)
	a = m.M
	if bh == 0 {
		c = 21
		d = 1
		goto a
	}
	i4 = 21
	t9 = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(t9)+uint32(_consts[47])))
	b7 = Fn2162(m, bh, i5)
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
	ai = Fn2161(m, uf, b+48, 2, ug, 1)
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
	b8 = Fn2162(m, ai, jd)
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
	b9 = Fn2162(m, ai, jc)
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
	bi = Fn2161(m, uo, b+48, jm, up, jm)
	a = m.M
	if bi == 0 {
		c = 23
		d = 1
		goto a
	}
	jn = 23
	uq = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(uq)+uint32(_consts[54])))
	ca = Fn2162(m, bi, jo)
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
	bj = Fn2161(m, uv, b+48, ju, uw, ju)
	a = m.M
	if bj == 0 {
		c = 24
		d = 1
		goto a
	}
	jv = 24
	ux = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(ux)+uint32(_consts[57])))
	cb = Fn2162(m, bj, jw)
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
	aj = Fn2161(m, uB, b+48, 2, uC, 1)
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
	cc = Fn2162(m, aj, jE)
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
	cd = Fn2162(m, aj, jD)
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
	bk = Fn2161(m, uK, b+48, jN, uL, jN)
	a = m.M
	if bk == 0 {
		c = 26
		d = 1
		goto a
	}
	jO = 26
	uM = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(uM)+uint32(_consts[64])))
	ce = Fn2162(m, bk, jP)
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
	bl = Fn2161(m, uR, b+48, jV, uS, jV)
	a = m.M
	if bl == 0 {
		c = 27
		d = 1
		goto a
	}
	jW = 27
	uT = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(uT)+uint32(_consts[67])))
	cf = Fn2162(m, bl, jX)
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
	Q = Fn2161(m, u0, b+48, 3, u1, 1)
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
	ch = Fn2162(m, Q, j5)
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
	ci = Fn2162(m, Q, j4)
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
	cj = Fn2162(m, Q, j3)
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
	ak = Fn2163(m, vc)
	a = m.M
	if ak == 0 {
		c = 30
		d = 1
		goto a
	}
	vd = m.G12
	if ak == vd {
		goto a5
	}
	ve = m.G11
	if ak == ve {
		goto a5
	}
	vf = m.G5
	if ak != vf {
		goto cS
	}
a5:
	vg = m.G12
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
	bm = Fn2161(m, vi, b+48, 1, fw, fw)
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
	cr = Fn2163(m, vW)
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
	ck = Fn2162(m, bm, ko)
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
	al = Fn2161(m, vp, b+48, ku, vq, ku)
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
	cl = Fn2162(m, al, kx)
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
	cm = Fn2162(m, al, kw)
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
	bn = Fn2161(m, vy, b+48, 1, vz, 2)
	a = m.M
	if bn == 0 {
		c = 34
		d = 1
		goto a
	}
	kG = 34
	vA = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(vA)+uint32(_consts[81])))
	cn = Fn2162(m, bn, kH)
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
	am = Fn2161(m, vG, b+48, 2, vH, 1)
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
	co = Fn2162(m, am, kP)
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
	cp = Fn2162(m, am, kO)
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
	bo = Fn2161(m, vP, b+48, kY, vQ, kY)
	a = m.M
	if bo == 0 {
		c = 36
		d = 1
		goto a
	}
	kZ = 36
	vR = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(vR)+uint32(_consts[88])))
	cq = Fn2162(m, bo, k0)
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
	H = Fn2164(m, z)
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
	aa = Fn2165(m, H)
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
	R = Fn2166(m, aa, H, lc, lc, vX, vY)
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
	v0 = m.Env.PyDict_SetItemString(m, R, vZ+79956, z)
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
	v2 = m.G10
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
	bp = Fn2167(m, aa, v6, H, R)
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
	v = Fn2166(m, fC, wb, lw, lw, wc, fC)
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
	wk = m.G10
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
	Z = Fn2167(m, wq, wp, wo, v)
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
	aR = Fn2163(m, wt)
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
	lL = m.G12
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
	cs = Fn2168(m, cI, b+52, -2147483647)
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
	p = Fn2166(m, l3, wC, l4, l4, wD, wE)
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
	w1 = m.G10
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
	ac = Fn2167(m, w7, w6, w5, p)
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
	aT = Fn2163(m, xa)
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
	mu = m.G12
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
	ct = Fn2168(m, cJ, b+52, -2147483647)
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
	aU = Fn2169(m, cK+669552, xp, xq, xr, xs)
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
	aV = Fn2163(m, xy)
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
	bu = Fn2169(m, cM+669568, xC, xD, xE, xF)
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
	cu = Fn2168(m, aV, b+52, -2147483647)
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
	aW = Fn2169(m, cO+669584, xZ, x0, x1, x2)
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
	az = Fn2169(m, cR+669600, yj, yk, yl, ym)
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
	aX = Fn2169(m, cT+669616, yB, yC, yD, yE)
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
	aY = Fn2169(m, cV+669632, yS, yT, yU, yV)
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
	aZ = Fn2169(m, cY+669648, zc, zd, ze, zf)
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
	bw = Fn2163(m, Ad)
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
	bx = Fn2169(m, c0+669664, Ah, Ai, Aj, Ak)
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
	cw = Fn2168(m, bw, b+52, -2147483647)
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
	aA = Fn2169(m, c2+669680, AP, AQ, AR, AS)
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
	a1 = Fn2169(m, c3+669696, Bc, Bd, Be, Bf)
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
	V = Fn2169(m, c5+669712, BC, BD, BE, BF)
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
	o5 = Fn2163(m, BK)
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
	*(*int32)(unsafe.Add(a, uint32(V)+72)) = BM + 1041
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
	aC = Fn2169(m, c7+669728, Cd, Ce, Cf, Cg)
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
	a2 = Fn2169(m, c8+669744, CA, CB, CC, CD)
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
	a3 = Fn2169(m, da+669760, CO, CP, CQ, CR)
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
	a4 = Fn2169(m, dc+669776, C2, C3, C4, C5)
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
	a5 = Fn2169(m, de+669792, Dg, Dh, Di, Dj)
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
	Du = m.G11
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
	aD = Fn2169(m, dg+669808, DO, DP, DQ, DR)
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
	m.Env.PyErr_SetString(m, D9, D7+20610)
	a = m.M
	goto l
cr:
	rv = 0
	goto cs
}
func Fn2335(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d0, qF, b, gq, gr, gs, qG, d1, qH, bQ, gt, gu, qI, qJ, qK, gv int32
	var d2, cD, qL, qM, bu, d3, gw, gx, d4, d5, d6, gy, gz, cE, aY, cF int32
	var gA, qN, d, gB, gC, d7, d8, gD, gE, d9, aa, g, ac, qO, qP, qQ int32
	var qR, gF, gG, gH, ea, gI, gJ, gK, qS, eb, qT, bR, gL, gM, qU, qV int32
	var qW, gN, aN, qX, qY, cG, ec, gO, gP, gQ, gR, bS, gS, gT, gU, gV int32
	var qZ, cH, gW, gX, gY, gZ, g0, bT, g1, bv, g2, g3, cI, q0, cJ, r int32
	var g4, q1, g5, q2, g6, q3, q4, h, ad, ed, q5, g7, q6, g8, q7, q8 int32
	var bw, g9, ha, q9, ra, rb, ax, cK, hb, hc, ee, hd, he, hf, rc, rd int32
	var hg, hh, cL, re, hi, ae, ef, hj, hk, bU, eg, ay, u, i, j, k int32
	var l, n, o, p, q, rf, rg, hl, cM, rh, eh, hm, ei, hn, ej, ho int32
	var cN, ri, ek, hp, rj, rk, rl, hq, hr, rm, rn, ro, rp, hs, ht, hu int32
	var rq, hv, ag, hw, hx, rr, aZ, hy, hz, hA, rs, hB, rt, ru, hC, hD int32
	var cO, hE, hF, rv, bV, hG, hH, hI, hJ, a0, rw, hK, rx, hL, ry, rz int32
	var ah, hM, rA, rB, rC, rD, hN, hO, hP, hQ, hR, hS, rE, el, rF, cP int32
	var hT, hU, rG, rH, rI, hV, hW, em, rJ, rK, hX, rL, rM, a1, hY, en int32
	var rN, rO, eo, ep, hZ, h0, eq, er, es, h1, h2, cQ, cR, rP, rQ, bc int32
	var h3, rR, cS, cT, h4, h5, h6, h7, h8, h9, et, ia, ib, ic, id, ie int32
	var ig, cU, ab, ih, ii, eu, ij, rS, ev, rT, bW, ik, il, rU, rV, rW int32
	var im, ew, bd, rX, in, rY, io, rZ, r0, ex, ip, iq, ey, r1, r2, ez int32
	var eA, ir, is, eB, eC, eD, it, iu, cV, cW, r3, r4, az, cX, iv, iw int32
	var eE, ix, iy, eF, r5, r6, r7, r8, iz, iA, iB, iC, iD, iE, iF, r9 int32
	var iG, sa, sb, iH, aO, cY, iI, iJ, af, sc, iK, iL, be, sd, iM, iN int32
	var se, sf, iO, A, iP, sg, iQ, iR, bf, iS, iT, iU, cZ, sh, bg, iV int32
	var si, eG, c0, iW, iX, iY, iZ, bX, i0, i1, i2, sj, sk, c1, i3, i4 int32
	var i5, i6, i7, c2, i8, i9, ja, jb, c3, sl, eH, bh, sm, jc, eI, jd int32
	var eJ, je, sn, c4, aA, aB, so, jf, sp, sq, sr, jg, ss, st, jh, su int32
	var ji, jj, jk, bi, jl, jm, sv, sw, eK, eL, jn, jo, sx, c5, c6, bY int32
	var eM, eN, jp, sy, sz, jq, jr, eO, js, jt, c, s, t, Y, Z, ai int32
	var aC, aD, bZ, b0, sA, G, ju, jv, jw, f, jx, jy, eP, jz, sB, eQ int32
	var sC, b1, jA, jB, sD, sE, sF, jC, eR, jD, jE, sG, jF, sH, jG, sI int32
	var sJ, sK, jH, sL, sM, sN, sO, bx, jI, jJ, jK, jL, c7, sP, jM, sQ int32
	var jN, sR, sS, aP, jO, eS, jP, jQ, sT, sU, eT, b2, jR, jS, eU, eV int32
	var jT, jU, bj, c8, c9, sV, sW, da, jV, jW, jX, jY, by, jZ, j0, aQ int32
	var j1, sX, j2, sY, j3, sZ, s0, B, bz, j4, s1, s2, j5, j6, eW, j7 int32
	var s3, j8, eX, j9, ka, b3, s4, s5, s6, s7, eY, kb, kc, s8, s9, ta int32
	var db, kd, eZ, ke, b4, kf, kg, kh, ki, e0, kj, tb, e1, bA, tc, kk int32
	var kl, e2, km, kn, dc, td, te, tf, tg, e3, ko, kp, kq, kr, ks, th int32
	var ti, tj, kt, ku, kv, kw, kx, b5, bk, ky, kz, kA, e4, kB, kC, kD int32
	var kE, tk, e5, tl, b6, kF, kG, tm, tn, to, kH, aR, tp, kI, tq, kJ int32
	var tr, ts, e6, bB, kK, kL, tt, kM, tu, kN, tv, tw, bC, e7, tx, ty int32
	var e8, e9, kO, kP, fa, fb, fc, kQ, kR, dd, de, tz, tA, C, df, kS int32
	var kT, kU, kV, fd, kW, kX, bl, kY, tB, tC, kZ, k0, fe, k1, tD, k2 int32
	var ff, k3, k4, b7, tE, tF, tG, tH, fg, k5, k6, tI, tJ, tK, fh, k7 int32
	var fi, k8, fj, k9, b8, la, lb, lc, ld, fk, le, tL, fl, fm, tM, b9 int32
	var lf, fn, lg, lh, fo, tN, li, lj, tO, tP, tQ, tR, tS, tT, fp, lk int32
	var ll, lm, ln, lo, lp, lq, lr, aj, ca, ls, bm, lt, lu, lv, lw, lx int32
	var ly, tU, fq, tV, cb, lz, lA, tW, tX, tY, fr, fs, dg, tZ, lB, t0 int32
	var lC, t1, t2, ft, fu, fv, lD, lE, lF, fw, t3, t4, fx, cc, lG, lH int32
	var fy, fz, fA, lI, lJ, a2, dh, di, t5, aE, lK, lL, fB, lM, lN, a3 int32
	var t6, t7, t8, t9, lO, lP, lQ, lR, lS, ua, lT, ub, lU, uc, ud, ak int32
	var lV, ue, uf, ug, uh, lW, lX, lY, lZ, l4, ui, l5, uj, l6, uk, ul int32
	var bn, dj, l7, um, fC, un, cd, l8, l9, uo, up, uq, fD, dk, ur, ma int32
	var us, mb, ut, uu, bD, fE, mc, md, me, mf, mg, mh, uv, mi, uw, mj int32
	var ux, uy, a4, fF, mk, uz, fG, uA, ce, ml, mm, uB, uC, uD, mn, fH int32
	var bo, uE, mo, uF, mp, uG, uH, fI, mq, mr, uI, ms, mt, fJ, mu, mv int32
	var uJ, mw, uK, mx, uL, uM, dl, my, mz, fK, mA, mB, mC, uN, mD, uO int32
	var mE, uP, uQ, bE, fL, uR, mF, uS, mG, uT, uU, al, fM, mH, mI, uV int32
	var uW, uX, uY, mJ, mK, mL, mM, uZ, fN, u0, cf, mN, mO, u1, u2, u3 int32
	var mP, aS, u4, mQ, u5, mR, u6, u7, fO, mS, mT, u8, u9, bp, mU, va int32
	var vb, vc, mV, mW, fP, mX, mY, mZ, m0, bF, m1, m2, m3, vd, m4, ve int32
	var m5, vf, vg, m6, m7, m8, m9, na, vh, nb, vi, nc, vj, vk, aT, nd int32
	var vl, ne, vm, nf, vn, vo, dm, ng, nh, vp, cg, ni, nj, vq, vr, vs int32
	var aU, bG, fQ, vt, nk, vu, vv, vw, vx, vy, vz, vA, vB, vC, vD, vE int32
	var ch, nl, vF, nm, vG, nn, vH, vI, fR, dn, no, vJ, fS, vK, ci, np int32
	var nq, vL, vM, vN, nr, aV, vO, ns, vP, nt, vQ, vR, bq, nu, nv, vS int32
	var vT, br, nw, vU, vV, vW, nx, ny, fT, nz, nA, nB, nC, nD, nE, bs int32
	var nF, nG, nH, nI, vX, nJ, vY, nK, vZ, v0, cj, nL, v1, nM, v2, nN int32
	var v3, v4, nO, nP, fU, nQ, nR, e, v5, v6, v7, v8, nS, nT, nU, v9 int32
	var nV, wa, nW, wb, wc, wd, we, nX, nY, wf, nZ, wg, n0, wh, wi, n1 int32
	var n2, fV, wj, n3, wk, fW, wl, ck, n4, n5, wm, wn, wo, n6, fX, do int32
	var wp, wq, fY, cl, n7, n8, fZ, f0, f1, n9, oa, a5, dp, dq, wr, ws int32
	var ob, oc, f2, od, oe, aW, dr, of, og, oh, wt, oi, wu, oj, wv, ww int32
	var f3, ds, ok, wx, f4, wy, cm, ol, om, wz, wA, wB, on, f5, oo, dt int32
	var op, oq, f6, or, os, wC, ot, f7, ou, ov, f8, ow, ox, oy, wD, oz int32
	var wE, oA, wF, wG, du, oB, wH, f9, oC, oD, dv, oE, oF, oG, oH, oI int32
	var wI, oJ, D, E, F, dw, oK, wJ, wK, wL, oL, bH, ga, oM, oN, oO int32
	var wM, wN, bI, cn, oP, oQ, gb, gc, oR, oS, bJ, bt, dx, dy, oT, wO int32
	var co, oU, wP, oV, wQ, oW, oX, gd, oY, oZ, o0, o1, dz, o2, o3, ge int32
	var o4, o5, dA, gf, H, gg, gh, v, w, x, y, cp, a6, a7, a8, a9 int32
	var ba, bb, gi, bK, bL, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL int32
	var bM, aF, aG, aH, aI, aJ, aK, aL, aM, gj, bN, dM, o6, o7, o8, o9 int32
	var pa, dN, pb, pc, pd, pe, pf, dO, pg, ph, pi, dP, pj, pk, pl, pm int32
	var bO, wR, wS, bP, wT, pn, wU, wV, wW, po, wX, wY, wZ, w0, am, pp int32
	var pq, pr, ps, w1, w2, w3, w4, w5, gk, pt, pu, w6, w7, w8, gl, pv int32
	var pw, px, dQ, py, pz, pA, dR, pB, pC, pD, pE, dS, pF, pG, pH, pI int32
	var pJ, pK, pL, pM, pN, pO, pP, pQ, pR, pS, pT, pU, dT, pV, pW, pX int32
	var pY, pZ, p0, an, ao, ap, aq, ar, as, at, au, av, dU, gm, gn, aX int32
	var gp, aw, I, z, J, K, L, N, O, P, Q, R, S, T, U, V int32
	var W, X, dV, p1, p2, dW, p3, p4, dX, p5, p6, p7, p8, dY, p9, qa int32
	var qb, qc, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, dZ int32
	var qd, qe, qf, qg, qh, qi, qj, qk, ql, qm, qn, qo, qp, qq, qr, qs int32
	var qt, qu, qv, qw, qx, qy, qz, qA, qB, qC, qD, qE int32
	_, _, _, _, _, _, _ = sr, s7, ta, tj, tH, tK, tQ
	d0 = 0
	qF = m.G0
	b = qF - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d0
	gq = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < gq {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = gq + 1
cN:
	gr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gr
	gs = m.G1
	qG = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[1])))
	d1 = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[63])))
	qH = *(*int32)(unsafe.Add(a, uint32(d1)+12))
	bQ = m.Env.X_PyDict_GetItem_KnownHash(m, qG, d1, qH)
	a = m.M
	if bQ == gr {
		goto cO
	}
	gt = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < gt {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = gt + 1
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bQ
	cD = bQ
cQ:
	qL = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	qM = m.G22
	if qL == qM {
		goto cR
	}
	cE = b + 116
	aY = 0
	cF = -2147483648
u:
	gA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gA
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aY
	qN = *(*int32)(unsafe.Add(a, uint32(b)+164))
	d = Fn2168(m, qN, cE, cF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d
	if aY == gA {
		goto v
	}
	gB = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < gB {
		goto v
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = gC
	if gC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
v:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	gD = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < gD {
		goto aL
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = gE
	if gE != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	if d != 0 {
		goto cS
	}
	d9 = d7
aM:
	aa = 0
	I = aa
	z = d9
	J = aa
	K = aa
	L = 728
	N = aa
	O = aa
	P = aa
	Q = aa
	R = aa
	S = aa
	T = aa
	U = aa
	V = aa
	W = aa
	X = l2
d:
	dV = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if dV == 0 {
		goto w
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < p1 {
		goto w
	}
	p2 = p1 + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = p2
	if p2 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
w:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if dW == 0 {
		goto x
	}
	p3 = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < p3 {
		goto x
	}
	p4 = p3 + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = p4
	if p4 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
x:
	dX = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if dX == 0 {
		goto y
	}
	p5 = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < p5 {
		goto y
	}
	p6 = p5 + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = p6
	if p6 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
y:
	if z == 0 {
		goto z
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < p7 {
		goto z
	}
	p8 = p7 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = p8
	if p8 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
z:
	dY = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if dY == 0 {
		goto A
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < p9 {
		goto A
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = qa
	if qa != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
A:
	qb = m.G1
	Fn2171(m, qb+19965, L, qb+1602)
	a = m.M
	qc = 0
	cq = I
	cr = J
	cs = K
	ct = N
	cu = O
	cv = P
	cw = Q
	cx = R
	cy = S
	cz = T
	cA = U
	cB = V
	cC = W
	dZ = X
cT:
	if cs == 0 {
		goto B
	}
	qd = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < qd {
		goto B
	}
	qe = qd + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = qe
	if qe != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
B:
	if cC == 0 {
		goto C
	}
	qf = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < qf {
		goto C
	}
	qg = qf + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = qg
	if qg != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
C:
	if cB == 0 {
		goto D
	}
	qh = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < qh {
		goto D
	}
	qi = qh + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = qi
	if qi != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
D:
	if cq == 0 {
		goto E
	}
	qj = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < qj {
		goto E
	}
	qk = qj + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = qk
	if qk != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
E:
	if cA == 0 {
		goto F
	}
	ql = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < ql {
		goto F
	}
	qm = ql + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = qm
	if qm != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
F:
	if cz == 0 {
		goto G
	}
	qn = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < qn {
		goto G
	}
	qo = qn + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = qo
	if qo != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
G:
	if cy == 0 {
		goto H
	}
	qp = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < qp {
		goto H
	}
	qq = qp + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = qq
	if qq != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
H:
	if cx == 0 {
		goto I
	}
	qr = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < qr {
		goto I
	}
	qs = qr + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = qs
	if qs != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
I:
	if cw == 0 {
		goto J
	}
	qt = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < qt {
		goto J
	}
	qu = qt + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = qu
	if qu != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
J:
	if cv == 0 {
		goto K
	}
	qv = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < qv {
		goto K
	}
	qw = qv + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = qw
	if qw != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
K:
	if cu == 0 {
		goto L
	}
	qx = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < qx {
		goto L
	}
	qy = qx + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = qy
	if qy != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
L:
	if ct == 0 {
		goto M
	}
	qz = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < qz {
		goto M
	}
	qA = qz + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = qA
	if qA != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
M:
	if cr == 0 {
		goto N
	}
	qB = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < qB {
		goto N
	}
	qC = qB + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = qC
	if qC != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
N:
	qD = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < qD {
		goto aN
	}
	qE = qD + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = qE
	if qE != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
aN:
	m.G0 = b + 176
	return qc
cS:
	g = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = g
	if g != 0 {
		goto cU
	}
	ac = 0
	I = ac
	z = d7
	J = ac
	K = d
	L = 730
	N = ac
	O = ac
	P = ac
	Q = ac
	R = ac
	S = ac
	T = ac
	U = ac
	V = ac
	W = ac
	X = l2
	goto d
cO:
	gu = m.Env.PyErr_Occurred(m)
	a = m.M
	if gu == 0 {
		goto aO
	}
	qI = m.G17
	qJ = *(*int32)(unsafe.Add(a, uint32(qI)))
	qK = m.Env.PyErr_GivenExceptionMatches(m, gu, qJ)
	a = m.M
	if qK != 0 {
		goto cV
	}
	gv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gv
	d9 = gv
	goto aM
aO:
	d2 = Fn2174(m, d1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d2
	if d2 != 0 {
		cD = d2
		goto cQ
	}
	d9 = 0
	goto aM
cV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aO
cR:
	bu = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bu
	d3 = *(*int32)(unsafe.Add(a, uint32(cD)+8))
	gw = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < gw {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = gw + 1
cW:
	gx = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < gx {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(d3))) = gx + 1
cX:
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d3
	d5 = 1
	d6 = b + 112
	gy = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < gy {
		cE = d6
		aY = bu
		cF = d5
		goto u
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = gz
	if gz != 0 {
		cE = d6
		aY = bu
		cF = d5
		goto u
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
	cE = d6
	aY = bu
	cF = d5
	goto u
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	qO = m.G12
	if l2 == qO {
		goto aP
	}
	qP = m.G11
	if l2 == qP {
		goto aP
	}
	qQ = m.G5
	if l2 != qQ {
		goto cY
	}
aP:
	qR = m.G12
	gH = base.B2i32(l2 == qR)
cZ:
	if gH == 0 {
		goto c0
	}
	ea = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ea <= 1073741823 {
		goto c1
	}
	cJ = ea
	r = l2
aQ:
	if 1073741823 < cJ {
		goto aR
	}
	g4 = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = g4
	if g4 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
aR:
	q1 = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[218])))
	q2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g6 = *(*int32)(unsafe.Add(a, uint32(q2)+72))
	if g6 == 0 {
		goto c2
	}
	q3 = m.T0[g6].(func(*base.Module, int32, int32) int32)(m, l0, g5)
	a = m.M
	h = q3
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = h
	if h != 0 {
		goto c4
	}
	ad = 0
	I = ad
	z = ad
	J = ad
	K = d
	L = 732
	N = ad
	O = ad
	P = ad
	Q = ad
	R = ad
	S = ad
	T = ad
	U = ad
	V = ad
	W = g
	X = r
	goto d
O:
	aw = 0
	I = aw
	z = gp
	J = aw
	K = d
	L = 731
	N = aw
	O = aw
	P = aw
	Q = aw
	R = aw
	S = aw
	T = aw
	U = aw
	V = aw
	W = g
	X = l2
	goto d
cY:
	gF = 0
	gG = m.Env.PyObject_IsTrue(m, l2)
	a = m.M
	if gG < gF {
		gp = gF
		goto O
	}
	gH = gG
	goto cZ
aS:
	gp = 0
	goto O
c0:
	gJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gJ
	gK = m.G1
	qS = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[1])))
	eb = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[64])))
	qT = *(*int32)(unsafe.Add(a, uint32(eb)+12))
	bR = m.Env.X_PyDict_GetItem_KnownHash(m, qS, eb, qT)
	a = m.M
	if bR == gJ {
		goto c5
	}
	gL = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < gL {
		aN = bR
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = gL + 1
	aN = bR
aT:
	qX = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	qY = m.G22
	if qX == qY {
		goto c6
	}
	bS = aN
	gS = 0
	gT = b + 116
	gU = -2147483648
c7:
	gV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gV
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = gS
	qZ = Fn2168(m, bS, gT, gU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = qZ
	cH = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if cH == gV {
		goto P
	}
	gW = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < gW {
		goto P
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = gX
	if gX != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
P:
	gY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gY
	gZ = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < gZ {
		goto aU
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = g0
	if g0 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
aU:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bT == 0 {
		gp = gY
		goto O
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if g1 < 1073741824 {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bT
	cI = bT
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	q0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	cJ = q0
	r = cI
	goto aQ
c1:
	gI = ea + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = gI
	cJ = gI
	r = l2
	goto aQ
c5:
	gM = m.Env.PyErr_Occurred(m)
	a = m.M
	if gM == 0 {
		goto c9
	}
	qU = m.G17
	qV = *(*int32)(unsafe.Add(a, uint32(qU)))
	qW = m.Env.PyErr_GivenExceptionMatches(m, gM, qV)
	a = m.M
	if qW == 0 {
		goto aS
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c9:
	gN = Fn2174(m, eb)
	a = m.M
	if gN == 0 {
		goto aS
	}
	aN = gN
	goto aT
c6:
	cG = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cG
	ec = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	gO = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < gO {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = gO + 1
da:
	gP = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < gP {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(ec))) = gP + 1
db:
	gQ = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gQ {
		goto aV
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gR
	if gR != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aV:
	bS = ec
	gS = cG
	gT = b + 112
	gU = 1
	goto c7
c8:
	*(*int32)(unsafe.Add(a, uint32(bT))) = g1 + 1
	bv = *(*int32)(unsafe.Add(a, uint32(b)+164))
	g2 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < g2 {
		cI = bv
		goto Q
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = g3
	if g3 != 0 {
		cI = bv
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
	cI = bv
	goto Q
c2:
	q4 = m.Env.PyObject_GetAttr(m, l0, g5)
	a = m.M
	h = q4
	goto c3
c4:
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ed
	q5 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[219])))
	q6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g8 = *(*int32)(unsafe.Add(a, uint32(q6)+72))
	if g8 == ed {
		goto dc
	}
	q7 = m.T0[g8].(func(*base.Module, int32, int32) int32)(m, l0, g7)
	a = m.M
	bw = q7
dd:
	g9 = 737
	if bw != 0 {
		goto de
	}
	ha = 0
	gm = ha
	gn = ha
aW:
	aX = 0
	I = aX
	z = gm
	J = gn
	K = d
	L = g9
	N = aX
	O = aX
	P = aX
	Q = aX
	R = aX
	S = aX
	T = aX
	U = aX
	V = h
	W = g
	X = r
	goto d
dc:
	q8 = m.Env.PyObject_GetAttr(m, l0, g7)
	a = m.M
	bw = q8
	goto dd
de:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bw
	q9 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = q9
	ra = m.G1
	rb = *(*int32)(unsafe.Add(a, uint32(ra)+uint32(_consts[220])))
	ax = Fn2168(m, rb, b+116, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ax
	cK = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if cK == 0 {
		goto R
	}
	hb = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < hb {
		goto R
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = hc
	if hc != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
R:
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ee
	hd = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < hd {
		goto aX
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = he
	if he != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
aX:
	if ax == 0 {
		goto aY
	}
	hf = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	rc = m.G37
	if hf == rc {
		goto df
	}
	rd = m.G32
	if hf != rd {
		goto dg
	}
df:
	hg = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hg {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = hg + 1
dh:
	hh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = hh
	ae = ax
	ef = hh
di:
	hj = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hj {
		goto aZ
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hk
	if hk != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aZ:
	bU = b + 116
	eg = b + 112 | 4
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ay
	u = ay
	i = ay
	j = ay
	k = ay
	l = ay
	n = ay
	o = ay
	p = ay
	q = ay
g:
	if ef != 0 {
		goto dj
	}
	rf = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	rg = m.G37
	hl = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if rf != rg {
		goto dk
	}
	if hl <= cM {
		goto j
	}
	rh = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	eh = *(*int32)(unsafe.Add(a, uint32(rh+cM<<2)))
	hm = *(*int32)(unsafe.Add(a, uint32(eh)))
	if hm < 1073741824 {
		ej = eh
		ho = hm
		goto a0
	}
	cN = eh
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cN
	ri = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ri + 1
	ab = cN
dl:
	if u == 0 {
		goto S
	}
	ih = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ih {
		goto S
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ii
	if ii != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
S:
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eu
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eu
	ij = m.G1
	rS = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[1])))
	ev = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[15])))
	rT = *(*int32)(unsafe.Add(a, uint32(ev)+12))
	bW = m.Env.X_PyDict_GetItem_KnownHash(m, rS, ev, rT)
	a = m.M
	if bW == eu {
		goto dm
	}
	ik = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < ik {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = ik + 1
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bW
	bd = bW
do:
	rX = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[221])))
	rY = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	io = *(*int32)(unsafe.Add(a, uint32(rY)+72))
	if io == 0 {
		goto dp
	}
	rZ = m.T0[io].(func(*base.Module, int32, int32) int32)(m, bd, in)
	a = m.M
	ex = rZ
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ex
	if ex == 0 {
		goto a2
	}
	ip = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ip {
		goto a3
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = iq
	if iq != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	ey = *(*int32)(unsafe.Add(a, uint32(b)+156))
	r1 = *(*int32)(unsafe.Add(a, uint32(ey)+4))
	r2 = m.G22
	if r1 != r2 {
		cV = -2147483647
		cW = bU
		goto T
	}
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(ey)+8))
	ir = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < ir {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(ez))) = ir + 1
dr:
	is = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < is {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(eA))) = is + 1
ds:
	eB = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eA
	eC = 2
	eD = b + 112
	it = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < it {
		cV = eC
		cW = eD
		goto T
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = iu
	if iu != 0 {
		cV = eC
		cW = eD
		goto T
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
	cV = eC
	cW = eD
T:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ab
	r3 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = r3
	r4 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	az = Fn2168(m, r4, cW, cV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = az
	cX = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if cX == 0 {
		goto U
	}
	iv = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < iv {
		goto U
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = iw
	if iw != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	eE = *(*int32)(unsafe.Add(a, uint32(b)+156))
	ix = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < ix {
		goto a4
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = iy
	if iy != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
a4:
	eF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eF
	if az == eF {
		dU = eF
		goto k
	}
	r5 = m.G12
	if az == r5 {
		goto a5
	}
	r6 = m.G11
	if az == r6 {
		goto a5
	}
	r7 = m.G5
	if az != r7 {
		goto dt
	}
a5:
	r8 = m.G12
	iB = base.B2i32(az == r8)
du:
	iC = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < iC {
		goto a6
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = iD
	if iD != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
a6:
	iE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = iE
	if iB == iE {
		u = ab
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = r
	iF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < iF {
		iG = r
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = iF + 1
	r9 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	iG = r9
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = iG
	sa = m.G1
	sb = *(*int32)(unsafe.Add(a, uint32(sa)+uint32(_consts[222])))
	iH = 0
	aO = m.Env.PyObject_VectorcallMethod(m, sb, b+112, int32(-2147483646), iH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aO
	cY = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cY == iH {
		goto V
	}
	iI = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < iI {
		goto V
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = iJ
	if iJ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
V:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = af
	if aO == af {
		an = af
		ao = i
		ap = j
		aq = k
		ar = l
		as = n
		at = o
		au = p
		av = q
		goto e
	}
	sc = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	iL = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[223])))
	be = m.Env.X_PyType_Lookup(m, iK, iL)
	a = m.M
	if be == 0 {
		goto dw
	}
	sd = *(*int32)(unsafe.Add(a, uint32(be)+4))
	iM = *(*int32)(unsafe.Add(a, uint32(sd)+136))
	if iM != 0 {
		goto dx
	}
	iN = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < iN {
		A = be
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = iN + 1
	A = be
a7:
	iP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = iP
	sg = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	iR = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[224])))
	bf = m.Env.X_PyType_Lookup(m, iQ, iR)
	a = m.M
	if bf == iP {
		goto dy
	}
	iS = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	iT = *(*int32)(unsafe.Add(a, uint32(iS)+136))
	if iT != 0 {
		goto dz
	}
	iU = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < iU {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = iU + 1
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bf
	bg = bf
	iV = iS
dB:
	si = m.G22
	if iV == si {
		goto dC
	}
	bX = bg
	i0 = -2147483648
	i1 = bU
dD:
	i2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i2
	sj = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = sj
	sk = Fn2168(m, bX, i1, i0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = sk
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if c1 == i2 {
		goto W
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < i3 {
		goto W
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = i4
	if i4 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	i5 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < i5 {
		goto a8
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = i6
	if i6 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
a8:
	i7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = i7
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if c2 == i7 {
		goto X
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < i8 {
		goto a9
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = i9
	if i9 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	ja = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ja {
		goto ba
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = jb
	if jb != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	c3 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	sl = *(*int32)(unsafe.Add(a, uint32(c3)+92))
	eH = sl
dE:
	bh = *(*int32)(unsafe.Add(a, uint32(eH)))
	if bh == 0 {
		goto dF
	}
	sm = m.G5
	if bh != sm {
		goto dG
	}
dF:
	jc = *(*int32)(unsafe.Add(a, uint32(eH)+4))
	if jc != 0 {
		eH = jc
		goto dE
	}
	eI = 0
	c4 = eI
	aA = eI
	aB = eI
dH:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	so = m.G5
	if h != so {
		goto dI
	}
	jf = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = jf + 14935
	sp = m.G4
	sq = *(*int32)(unsafe.Add(a, uint32(sp)))
	sr = m.Env.PyErr_Format(m, sq, jf+104551, b)
	a = m.M
dJ:
	jp = 0
dK:
	bM = 0
	aF = i
	aG = j
	aH = k
	aI = l
	aJ = n
	aK = o
	aL = p
	aM = q
	gj = 742
	bN = jp
bb:
	dM = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if dM == 0 {
		goto Y
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < o6 {
		goto Y
	}
	o7 = o6 + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = o7
	if o7 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
Y:
	o8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = o8
	if bM == o8 {
		goto Z
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < o9 {
		goto Z
	}
	pa = o9 + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = pa
	if pa != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
Z:
	dN = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if dN == 0 {
		goto aa
	}
	pb = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < pb {
		goto aa
	}
	pc = pb + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = pc
	if pc != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
aa:
	pd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = pd
	if bN == pd {
		goto ab
	}
	pe = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < pe {
		goto ab
	}
	pf = pe + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = pf
	if pf != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
ab:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if dO == 0 {
		goto ac
	}
	pg = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < pg {
		goto ac
	}
	ph = pg + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = ph
	if ph != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
ac:
	pi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = pi
	dP = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if dP == pi {
		goto ad
	}
	pj = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < pj {
		goto ad
	}
	pk = pj + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = pk
	if pk != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
ad:
	pl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = pl
	pm = m.G1
	Fn2171(m, pm+19965, gj, pm+1602)
	a = m.M
	Fn2314(m, c3, b+172, b+164, b+156)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bO
	wR = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = wR
	wS = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = wS
	bP = m.Env.PyTuple_FromArray(m, b+112, int32(3))
	a = m.M
	if bP == pl {
		goto ae
	}
	wT = *(*int32)(unsafe.Add(a, uint32(A)+4))
	pn = *(*int32)(unsafe.Add(a, uint32(wT)+64))
	if pn != 0 {
		goto dL
	}
	wU = m.Env.PyObject_Call(m, A, bP, int32(0))
	a = m.M
	am = wU
bc:
	pp = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < pp {
		goto bd
	}
	pq = pp + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = pq
	if pq != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bd:
	pr = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < pr {
		goto be
	}
	ps = pr + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = ps
	if ps != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
be:
	if am == 0 {
		goto ae
	}
	w1 = m.G12
	if am == w1 {
		goto bf
	}
	w2 = m.G11
	if am == w2 {
		goto bf
	}
	w3 = m.G5
	if am != w3 {
		goto dM
	}
bf:
	w4 = m.G12
	gk = base.B2i32(am == w4)
dN:
	pt = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < pt {
		goto bg
	}
	pu = pt + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = pu
	if pu != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bg:
	if gk < 0 {
		goto ae
	}
	if gk != 0 {
		goto dO
	}
	w6 = m.Env.PyThreadState_Get(m)
	a = m.M
	w7 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	w8 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn2194(m, w6, bO, w7, w8)
	a = m.M
	gl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gl
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gl
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gl
ae:
	pU = *(*int32)(unsafe.Add(a, uint32(c3)+92))
	dT = *(*int32)(unsafe.Add(a, uint32(pU)))
	*(*int32)(unsafe.Add(a, uint32(pU))) = c4
	if dT == 0 {
		goto af
	}
	pV = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < pV {
		goto af
	}
	pW = pV + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = pW
	if pW != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
af:
	if aB == 0 {
		goto ag
	}
	pX = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < pX {
		goto ag
	}
	pY = pX + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = pY
	if pY != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ag:
	if aA == 0 {
		an = af
		ao = aF
		ap = aG
		aq = aH
		ar = aI
		as = aJ
		at = aK
		au = aL
		av = aM
		goto e
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < pZ {
		an = af
		ao = aF
		ap = aG
		aq = aH
		ar = aI
		as = aJ
		at = aK
		au = aL
		av = aM
		goto e
	}
	p0 = pZ + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = p0
	if p0 != 0 {
		an = af
		ao = aF
		ap = aG
		aq = aH
		ar = aI
		as = aJ
		at = aK
		au = aL
		av = aM
		goto e
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	an = af
	ao = aF
	ap = aG
	aq = aH
	ar = aI
	as = aJ
	at = aK
	au = aL
	av = aM
e:
	I = ab
	z = ae
	J = an
	K = d
	L = 741
	N = ao
	O = ap
	P = aq
	Q = ar
	R = as
	S = at
	T = au
	U = av
	V = h
	W = g
	X = r
	goto d
aY:
	gm = 0
	gn = ee
	goto aW
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = -1
	cL = m.Env.PyObject_GetIter(m, ax)
	a = m.M
	if cL == 0 {
		goto aY
	}
	re = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	hi = *(*int32)(unsafe.Add(a, uint32(re)+112))
	if hi == 0 {
		gm = cL
		gn = ee
		goto aW
	}
	ae = cL
	ef = hi
	goto di
k:
	I = ab
	z = ae
	J = dU
	K = d
	L = 738
	N = i
	O = j
	P = k
	Q = l
	R = n
	S = o
	T = p
	U = q
	V = h
	W = g
	X = r
	goto d
a2:
	dU = 0
	goto k
j:
	hq = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hq {
		goto bh
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hr
	if hr != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bh:
	rm = m.G12
	if l3 == rm {
		goto bi
	}
	rn = m.G11
	if l3 == rn {
		goto bi
	}
	ro = m.G5
	if l3 != ro {
		goto dP
	}
bi:
	rp = m.G12
	hu = base.B2i32(l3 == rp)
dQ:
	if hu != 0 {
		goto dR
	}
	a0 = 0
ah:
	rw = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(rw)+uint32(_consts[225])))
	rx = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	hL = *(*int32)(unsafe.Add(a, uint32(rx)+72))
	if hL == 0 {
		goto dS
	}
	ry = m.T0[hL].(func(*base.Module, int32, int32) int32)(m, l1, hK)
	a = m.M
	ah = ry
dT:
	hM = 805
	if ah != 0 {
		goto dU
	}
	I = u
	z = 0
	J = a0
	K = d
	L = hM
	N = i
	O = j
	P = k
	Q = l
	R = n
	S = o
	T = p
	U = q
	V = h
	W = g
	X = r
	goto d
dj:
	ek = m.T0[ef].(func(*base.Module, int32) int32)(m, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ek
	if ek != 0 {
		ab = ek
		goto dl
	}
	hp = m.Env.PyErr_Occurred(m)
	a = m.M
	if hp == 0 {
		goto j
	}
	rj = m.G27
	rk = *(*int32)(unsafe.Add(a, uint32(rj)))
	rl = Fn2193(m, hp, rk)
	a = m.M
	if rl != 0 {
		goto dV
	}
	I = u
	z = ae
	J = 0
	K = d
	L = g9
	N = i
	O = j
	P = k
	Q = l
	R = n
	S = o
	T = p
	U = q
	V = h
	W = g
	X = r
	goto d
a0:
	*(*int32)(unsafe.Add(a, uint32(ej))) = ho + 1
	cN = ej
	goto a1
dk:
	if hl <= cM {
		goto j
	}
	ei = *(*int32)(unsafe.Add(a, uint32(ae+16+cM<<2)))
	hn = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < hn {
		cN = ei
		goto a1
	}
	ej = ei
	ho = hn
	goto a0
dV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
dP:
	hs = 0
	ht = m.Env.PyObject_IsTrue(m, l3)
	a = m.M
	if hs <= ht {
		hu = ht
		goto dQ
	}
	I = u
	z = hs
	J = 0
	K = d
	L = 798
	N = i
	O = j
	P = k
	Q = l
	R = n
	S = o
	T = p
	U = q
	V = h
	W = g
	X = r
	goto d
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	rq = m.Env.PyDict_Size(m, g)
	a = m.M
	hv = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hv {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = hv + 1
dW:
	ag = 0
ai:
	hw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hw
	hx = 1
	rr = Fn2290(m, g, rq, b+160, hw, b+156, hx)
	a = m.M
	switch rr + hx {
	case 0:
		I = u
		z = g
		J = ag
		K = d
		L = 799
		N = i
		O = j
		P = k
		Q = l
		R = n
		S = o
		T = p
		U = q
		V = h
		W = g
		X = r
		goto d
	case 1:
		goto dX
	default:
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if ag == 0 {
		goto aj
	}
	hy = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hy {
		goto aj
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = hz
	if hz != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aZ
	hA = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < hA {
		hB = aZ
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = hA + 1
	rs = *(*int32)(unsafe.Add(a, uint32(b)+164))
	hB = rs
dY:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = hB
	rt = m.G1
	ru = *(*int32)(unsafe.Add(a, uint32(rt)+uint32(_consts[226])))
	hC = 0
	hD = m.Env.PyObject_VectorcallMethod(m, ru, b+112, int32(-2147483646), hC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hD
	cO = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if cO == hC {
		bV = hD
		goto dZ
	}
	hE = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < hE {
		goto bj
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = hF
	if hF != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
bj:
	rv = *(*int32)(unsafe.Add(a, uint32(b)+156))
	bV = rv
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	if bV != 0 {
		goto d0
	}
	I = u
	z = g
	J = aZ
	K = d
	L = 803
	N = i
	O = j
	P = k
	Q = l
	R = n
	S = o
	T = p
	U = q
	V = h
	W = g
	X = r
	goto d
dX:
	hI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hI {
		a0 = ag
		goto ah
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = hJ
	if hJ != 0 {
		a0 = ag
		goto ah
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	a0 = ag
	goto ah
d0:
	hG = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < hG {
		ag = aZ
		goto ai
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = hH
	if hH != 0 {
		ag = aZ
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	ag = aZ
	goto ai
dS:
	rz = m.Env.PyObject_GetAttr(m, l1, hK)
	a = m.M
	ah = rz
	goto dT
dU:
	rA = m.G12
	if ah == rA {
		goto bk
	}
	rB = m.G11
	if ah == rB {
		goto bk
	}
	rC = m.G5
	if ah != rC {
		goto d1
	}
bk:
	rD = m.G12
	hO = base.B2i32(ah == rD)
d2:
	hP = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < hP {
		goto bl
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = hQ
	if hQ != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bl:
	if hO == 0 {
		goto l
	}
	hR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hR
	hS = m.G1
	rE = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[1])))
	el = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[136])))
	rF = *(*int32)(unsafe.Add(a, uint32(el)+12))
	cP = m.Env.X_PyDict_GetItem_KnownHash(m, rE, el, rF)
	a = m.M
	if cP == hR {
		goto d3
	}
	hT = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < hT {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = hT + 1
d4:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cP
d5:
	em = 0
	rJ = m.G1
	rK = *(*int32)(unsafe.Add(a, uint32(rJ)+uint32(_consts[227])))
	hX = m.Env.PyObject_HasAttrWithError(m, l0, rK)
	a = m.M
	if hX != -1 {
		goto d6
	}
	I = u
	z = em
	J = a0
	K = d
	L = 811
	N = i
	O = j
	P = k
	Q = l
	R = n
	S = o
	T = p
	U = q
	V = h
	W = g
	X = r
	goto d
d1:
	hN = m.Env.PyObject_IsTrue(m, ah)
	a = m.M
	if hN < 0 {
		I = u
		z = ah
		J = a0
		K = d
		L = hM
		N = i
		O = j
		P = k
		Q = l
		R = n
		S = o
		T = p
		U = q
		V = h
		W = g
		X = r
		goto d
	}
	hO = hN
	goto d2
m:
	I = u
	z = cU
	J = a0
	K = d
	L = 806
	N = i
	O = j
	P = k
	Q = l
	R = n
	S = o
	T = p
	U = q
	V = h
	W = g
	X = r
	goto d
l:
	ig = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ig {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ig + 1
d7:
	qc = g
	cq = u
	cr = a0
	cs = d
	ct = i
	cu = j
	cv = k
	cw = l
	cx = n
	cy = o
	cz = p
	cA = q
	cB = h
	cC = g
	dZ = r
	goto cT
d3:
	hU = m.Env.PyErr_Occurred(m)
	a = m.M
	if hU == 0 {
		goto bm
	}
	rG = m.G17
	rH = *(*int32)(unsafe.Add(a, uint32(rG)))
	rI = m.Env.PyErr_GivenExceptionMatches(m, hU, rH)
	a = m.M
	if rI != 0 {
		goto d8
	}
	hV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hV
	cU = hV
	goto m
bm:
	hW = Fn2174(m, el)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hW
	if hW != 0 {
		goto d5
	}
	cU = 0
	goto m
d8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bm
d6:
	rL = m.G12
	rM = m.G11
	if hX != 0 {
		goto d9
	}
	a1 = rL
ea:
	hY = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < hY {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = hY + 1
eb:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a1
	en = *(*int32)(unsafe.Add(a, uint32(b)+164))
	rN = *(*int32)(unsafe.Add(a, uint32(en)+4))
	rO = m.G22
	if rN != rO {
		cQ = -2147483646
		cR = eg
		goto ak
	}
	eo = *(*int32)(unsafe.Add(a, uint32(en)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(en)+8))
	hZ = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < hZ {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(eo))) = hZ + 1
ec:
	h0 = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < h0 {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(ep))) = h0 + 1
ed:
	eq = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ep
	er = 3
	es = b + 112
	h1 = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < h1 {
		cQ = er
		cR = es
		goto ak
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = h2
	if h2 != 0 {
		cQ = er
		cR = es
		goto ak
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
	cQ = er
	cR = es
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l0
	rP = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = rP
	rQ = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[228])))
	if bc == 0 {
		cU = em
		goto m
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < h3 {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = h3 + 1
ee:
	rR = *(*int32)(unsafe.Add(a, uint32(b)+164))
	cS = m.Env.PyObject_Vectorcall(m, rR, cR, cQ, bc)
	a = m.M
	cT = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cT == 0 {
		goto al
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < h4 {
		goto al
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = h5
	if h5 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	h6 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < h6 {
		goto bn
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = h7
	if h7 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	h8 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < h8 {
		goto bo
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = h9
	if h9 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bo:
	et = *(*int32)(unsafe.Add(a, uint32(b)+164))
	ia = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < ia {
		goto bp
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = ib
	if ib != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
bp:
	ic = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ic
	if cS == ic {
		cU = em
		goto m
	}
	id = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < id {
		goto l
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = ie
	if ie != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
	goto l
d9:
	a1 = rM
	goto ea
dm:
	il = m.Env.PyErr_Occurred(m)
	a = m.M
	if il == 0 {
		goto bq
	}
	rU = m.G17
	rV = *(*int32)(unsafe.Add(a, uint32(rU)))
	rW = m.Env.PyErr_GivenExceptionMatches(m, il, rV)
	a = m.M
	if rW != 0 {
		goto ef
	}
	im = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = im
	dU = im
	goto k
bq:
	ew = Fn2174(m, ev)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ew
	if ew == 0 {
		goto a2
	}
	bd = ew
	goto do
ef:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bq
dp:
	r0 = m.Env.PyObject_GetAttr(m, bd, in)
	a = m.M
	ex = r0
	goto dq
dt:
	iz = 0
	iA = m.Env.PyObject_IsTrue(m, az)
	a = m.M
	if iA < iz {
		dU = iz
		goto k
	}
	iB = iA
	goto du
dx:
	iO = m.T0[iM].(func(*base.Module, int32, int32, int32) int32)(m, be, aO, iK)
	a = m.M
	if iO == 0 {
		an = af
		ao = i
		ap = j
		aq = k
		ar = l
		as = n
		at = o
		au = p
		av = q
		goto e
	}
	A = iO
	goto a7
dw:
	se = m.G4
	sf = *(*int32)(unsafe.Add(a, uint32(se)))
	m.Env.PyErr_SetObject(m, sf, iL)
	a = m.M
	an = af
	ao = i
	ap = j
	aq = k
	ar = l
	as = n
	at = o
	au = p
	av = q
	goto e
br:
	m.Env.X_Py_Dealloc(m, pT)
	a = m.M
	u = ab
	i = pL
	j = pM
	k = pN
	l = pO
	n = pP
	o = pQ
	p = pR
	q = pS
	goto g
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eO
	c = i
	s = j
	t = k
	Y = l
	Z = n
	ai = o
	aC = p
	aD = q
	bZ = eO
eg:
	b0 = 0
	sA = Fn2290(m, bZ, js, b+152, b+156, b+168, jt)
	a = m.M
	switch sA + 1 {
	case 0:
		bM = b0
		aF = c
		aG = s
		aH = t
		aI = Y
		aJ = Z
		aK = ai
		aL = aC
		aM = aD
		gj = 742
		bN = b0
		goto bb
	case 1:
		goto eh
	default:
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aD == 0 {
		goto am
	}
	ju = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ju {
		goto am
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = jv
	if jv != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
am:
	jw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = jw
	f = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aC == jw {
		goto an
	}
	jx = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < jx {
		goto an
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = jy
	if jy != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
an:
	eP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eP
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eP
	jz = m.G1
	sB = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[1])))
	eQ = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[51])))
	sC = *(*int32)(unsafe.Add(a, uint32(eQ)+12))
	b1 = m.Env.X_PyDict_GetItem_KnownHash(m, sB, eQ, sC)
	a = m.M
	if b1 == eP {
		goto ei
	}
	jA = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < jA {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = jA + 1
ej:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b1
	c7 = b1
ek:
	sP = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(sP)+uint32(_consts[229])))
	sQ = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	jN = *(*int32)(unsafe.Add(a, uint32(sQ)+72))
	if jN == 0 {
		goto el
	}
	sR = m.T0[jN].(func(*base.Module, int32, int32) int32)(m, c7, jM)
	a = m.M
	aP = sR
em:
	jO = 743
	if aP == 0 {
		dB = jO
		dC = b0
		goto n
	}
	eS = *(*int32)(unsafe.Add(a, uint32(b)+164))
	jP = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < jP {
		goto bt
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = jQ
	if jQ != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	sT = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	sU = m.G22
	if sT == sU {
		goto en
	}
	bj = aP
	c8 = -2147483647
	c9 = bU
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ab
	sV = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = sV
	sW = Fn2168(m, bj, c9, c8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = sW
	da = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if da == 0 {
		goto ap
	}
	jV = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < jV {
		goto ap
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = jW
	if jW != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	jX = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < jX {
		goto bu
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = jY
	if jY != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bu:
	by = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if by == 0 {
		dB = jO
		dC = b0
		goto n
	}
	if ai == 0 {
		goto aq
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < jZ {
		goto aq
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = j0
	if j0 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aq:
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aQ
	j1 = m.Env.PySequence_Contains(m, by, G)
	a = m.M
	if aQ <= j1 {
		goto eo
	}
	bK = 745
	bL = aQ
h:
	dD = 0
	dE = c
	dF = s
	dG = t
	dH = Y
	dI = Z
	dJ = by
	dK = bK
	dL = bL
ar:
	bM = dD
	aF = dE
	aG = dF
	aH = dG
	aI = dH
	aJ = dI
	aK = dJ
	aL = f
	aM = G
	gj = dK
	bN = dL
	goto bb
bv:
	eO = bi
	js = 0
	jt = 0
	goto bs
X:
	jq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jq {
		an = af
		ao = i
		ap = j
		aq = k
		ar = l
		as = n
		at = o
		au = p
		av = q
		goto e
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = jr
	if jr != 0 {
		an = af
		ao = i
		ap = j
		aq = k
		ar = l
		as = n
		at = o
		au = p
		av = q
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	an = af
	ao = i
	ap = j
	aq = k
	ar = l
	as = n
	at = o
	au = p
	av = q
	goto e
dy:
	sy = m.G4
	sz = *(*int32)(unsafe.Add(a, uint32(sy)))
	m.Env.PyErr_SetObject(m, sz, iR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	goto X
dz:
	cZ = m.T0[iT].(func(*base.Module, int32, int32, int32) int32)(m, bf, aO, iQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cZ
	if cZ == 0 {
		goto X
	}
	sh = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	bg = cZ
	iV = sh
	goto dB
dC:
	eG = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eG
	c0 = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	iW = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < iW {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(eG))) = iW + 1
ep:
	iX = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < iX {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = iX + 1
eq:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c0
	iY = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < iY {
		goto bw
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = iZ
	if iZ != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
bw:
	bX = c0
	i0 = 1
	i1 = b + 112
	goto dD
dG:
	jd = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < jd {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = jd + 1
er:
	eJ = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	je = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < je {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(eJ))) = je + 1
es:
	sn = m.Env.PyException_GetTraceback(m, bh)
	a = m.M
	c4 = bh
	aA = sn
	aB = eJ
	goto dH
dI:
	jg = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ss = m.G10
	st = m.G1
	if jg == ss {
		goto et
	}
	jh = *(*int32)(unsafe.Add(a, uint32(st)+uint32(_consts[230])))
	su = m.G38
	if jg != su {
		goto eu
	}
et:
	ji = m.Env.PyDict_Size(m, h)
	a = m.M
	jj = *(*int32)(unsafe.Add(a, uint32(h)))
	if jj <= 1073741823 {
		goto ev
	}
	bY = h
	eM = ji
	eN = 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bY
	if bY != 0 {
		eO = bY
		js = eM
		jt = eN
		goto bs
	}
	goto dJ
eu:
	if jh == 0 {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = h
	bi = m.Env.PyObject_VectorcallMethod(m, jh, b+112, int32(-2147483647), int32(0))
	a = m.M
	if bi != 0 {
		goto ex
	}
	jl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = jl
	jp = jl
	goto dK
ev:
	jk = 1
	*(*int32)(unsafe.Add(a, uint32(h))) = jj + jk
	bY = h
	eM = ji
	eN = jk
	goto bx
o:
	bY = c5
	eM = c6
	eN = 0
	goto bx
ew:
	sx = m.Env.PyObject_GetIter(m, h)
	a = m.M
	c5 = sx
	c6 = 0
	goto o
ex:
	jm = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	sv = m.G32
	if jm == sv {
		goto bv
	}
	sw = m.G37
	if jm == sw {
		goto bv
	}
	eK = m.Env.PyObject_GetIter(m, bi)
	a = m.M
	eL = 0
	jn = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < jn {
		c5 = eK
		c6 = eL
		goto o
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = jo
	if jo != 0 {
		c5 = eK
		c6 = eL
		goto o
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	c5 = eK
	c6 = eL
	goto o
n:
	dD = 0
	dE = c
	dF = s
	dG = t
	dH = Y
	dI = Z
	dJ = ai
	dK = dB
	dL = dC
	goto ar
as:
	dD = bA
	dE = c
	dF = s
	dG = t
	dH = Y
	dI = Z
	dJ = by
	dK = bz
	dL = gi
	goto ar
f:
	dD = a6
	dE = a7
	dF = a8
	dG = a9
	dH = e4
	dI = bk
	dJ = by
	dK = ba
	dL = bb
	goto ar
by:
	a6 = 0
	a7 = c
	a8 = s
	a9 = t
	ba = 751
	bb = aQ
	goto f
i:
	a6 = 0
	a7 = c
	a8 = s
	a9 = t
	ba = bB
	bb = cp
	goto f
a:
	a6 = v
	a7 = w
	a8 = aj
	a9 = bm
	ba = x
	bb = y
	goto f
at:
	v = 0
	w = c
	x = gg
	y = gh
	goto a
c:
	v = a3
	w = c
	x = H
	y = 0
	goto a
p:
	gf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gf
	v = gf
	w = c
	x = dA
	y = gf
	goto a
bz:
	v = a4
	w = c
	x = fF
	y = 0
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bJ
	oT = m.G1
	wO = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = wO
	co = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = co
	if co == 0 {
		v = bJ
		w = c
		x = bG
		y = bH
		goto a
	}
	oU = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < oU {
		oV = co
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = oU + 1
	wP = *(*int32)(unsafe.Add(a, uint32(b)+164))
	oV = wP
ey:
	wQ = m.Env.PyObject_Vectorcall(m, bt, dy, dx, oV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = wQ
	Fn2148(m, bJ)
	a = m.M
	oW = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < oW {
		goto bA
	}
	oX = oW + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = oX
	if oX != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
bA:
	gd = *(*int32)(unsafe.Add(a, uint32(b)+164))
	oY = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < oY {
		goto bB
	}
	oZ = oY + -1
	*(*int32)(unsafe.Add(a, uint32(gd))) = oZ
	if oZ != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, gd)
	a = m.M
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	o0 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < o0 {
		goto bC
	}
	o1 = o0 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = o1
	if o1 != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
bC:
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dz
	o2 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if o2 == dz {
		v = dz
		w = c
		x = bG
		y = dz
		goto a
	}
	o3 = 0
	Fn2204(m, o2, o3, o3)
	a = m.M
	ge = *(*int32)(unsafe.Add(a, uint32(b)+156))
	o4 = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1073741823 < o4 {
		dA = bG
		goto p
	}
	o5 = o4 + -1
	*(*int32)(unsafe.Add(a, uint32(ge))) = o5
	if o5 != 0 {
		dA = bG
		goto p
	}
	m.Env.X_Py_Dealloc(m, ge)
	a = m.M
	dA = bG
	goto p
ez:
	bI = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	oP = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < oP {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = oP + 1
eA:
	oQ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < oQ {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = oQ + 1
eB:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bI
	gb = 2
	gc = b + 112
	oR = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < oR {
		bJ = cn
		bt = bI
		dx = gb
		dy = gc
		goto q
	}
	oS = oR + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = oS
	if oS != 0 {
		bJ = cn
		bt = bI
		dx = gb
		dy = gc
		goto q
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	bJ = cn
	bt = bI
	dx = gb
	dy = gc
	goto q
bD:
	v = a3
	w = c
	x = 769
	y = 0
	goto a
bE:
	oK = m.G1
	wJ = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = wJ
	wK = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = wK
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dw
	wL = *(*int32)(unsafe.Add(a, uint32(dw)+8))
	oL = *(*int32)(unsafe.Add(a, uint32(dw)+16))
	bH = Fn2286(m, b+140, 3, wL+84, oL<<25>>31+int32(uint32(oL)>>2)&7)
	a = m.M
	if bH == 0 {
		goto bD
	}
	ga = *(*int32)(unsafe.Add(a, uint32(b)+164))
	oM = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < oM {
		goto bF
	}
	oN = oM + -1
	*(*int32)(unsafe.Add(a, uint32(ga))) = oN
	if oN != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, ga)
	a = m.M
bF:
	oO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = oO
	wM = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	wN = m.G22
	if wM == wN {
		goto ez
	}
	bJ = oO
	bt = aU
	dx = -2147483647
	dy = bU
	goto q
b:
	v = 0
	w = D
	x = E
	y = F
	goto a
eC:
	D = e
	E = 790
	F = oJ
	goto b
eh:
	jD = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < jD {
		goto bG
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = jE
	if jE != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	Fn2148(m, aB)
	a = m.M
	Fn2148(m, c4)
	a = m.M
	Fn2148(m, aA)
	a = m.M
	sG = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(sG)+uint32(_consts[235])))
	sH = *(*int32)(unsafe.Add(a, uint32(A)+4))
	jG = *(*int32)(unsafe.Add(a, uint32(sH)+64))
	if jG != 0 {
		goto eD
	}
	sI = m.Env.PyObject_Call(m, A, jF, int32(0))
	a = m.M
	bx = sI
bH:
	jI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jI {
		goto bI
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = jJ
	if jJ != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bI:
	if bx != 0 {
		goto eE
	}
	an = 0
	ao = c
	ap = s
	aq = t
	ar = Y
	as = Z
	at = ai
	au = aC
	av = aD
	goto e
ei:
	jB = m.Env.PyErr_Occurred(m)
	a = m.M
	if jB == 0 {
		goto bJ
	}
	sD = m.G17
	sE = *(*int32)(unsafe.Add(a, uint32(sD)))
	sF = m.Env.PyErr_GivenExceptionMatches(m, jB, sE)
	a = m.M
	if sF != 0 {
		goto eF
	}
	jC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = jC
	dB = 743
	dC = jC
	goto n
bJ:
	eR = Fn2174(m, eQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eR
	if eR != 0 {
		c7 = eR
		goto ek
	}
	dB = 743
	dC = b0
	goto n
eF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bJ
eD:
	sJ = m.G1
	sK = m.Env.Py_EnterRecursiveCall(m, sJ+8445)
	a = m.M
	if sK != 0 {
		goto bK
	}
	jH = m.T0[jG].(func(*base.Module, int32, int32, int32) int32)(m, A, jF, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if jH != 0 {
		bx = jH
		goto bH
	}
	sL = m.Env.PyErr_Occurred(m)
	a = m.M
	if sL != 0 {
		goto bK
	}
	sM = m.G1
	sN = m.G18
	sO = *(*int32)(unsafe.Add(a, uint32(sN)))
	m.Env.PyErr_SetString(m, sO, sM+40250)
	a = m.M
bK:
	bx = 0
	goto bH
eE:
	jK = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < jK {
		u = ab
		i = c
		j = s
		k = t
		l = Y
		n = Z
		o = ai
		p = aC
		q = aD
		goto g
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = jL
	if jL != 0 {
		u = ab
		i = c
		j = s
		k = t
		l = Y
		n = Z
		o = ai
		p = aC
		q = aD
		goto g
	}
	pL = c
	pM = s
	pN = t
	pO = Y
	pP = Z
	pQ = ai
	pR = aC
	pS = aD
	pT = bx
	goto br
el:
	sS = m.Env.PyObject_GetAttr(m, c7, jM)
	a = m.M
	aP = sS
	goto em
en:
	eT = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eT
	b2 = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	jR = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < jR {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(eT))) = jR + 1
eG:
	jS = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < jS {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = jS + 1
eH:
	eU = 2
	eV = b + 112
	jT = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < jT {
		bj = b2
		c8 = eU
		c9 = eV
		goto ao
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = jU
	if jU != 0 {
		bj = b2
		c8 = eU
		c9 = eV
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	bj = b2
	c8 = eU
	c9 = eV
	goto ao
eo:
	if j1 == 0 {
		oE = c
		oF = s
		oG = t
		oH = Y
		oI = Z
		goto bL
	}
	sX = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(sX)+uint32(_consts[236])))
	sY = *(*int32)(unsafe.Add(a, uint32(r)+4))
	j3 = *(*int32)(unsafe.Add(a, uint32(sY)+72))
	if j3 == 0 {
		goto eI
	}
	sZ = m.T0[j3].(func(*base.Module, int32, int32) int32)(m, r, j2)
	a = m.M
	B = sZ
eJ:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = B
	bz = 750
	if B == 0 {
		bK = bz
		bL = aQ
		goto h
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	s1 = m.G32
	if j4 == s1 {
		goto eK
	}
	s2 = m.G37
	if j4 != s2 {
		goto eL
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if j5 != 2 {
		b3 = j5
		goto bM
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	eW = *(*int32)(unsafe.Add(a, uint32(j6)))
	j7 = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < j7 {
		j8 = j6
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(eW))) = j7 + 1
	s3 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	j8 = s3
eM:
	eX = *(*int32)(unsafe.Add(a, uint32(j8)+4))
	j9 = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < j9 {
		goto eN
	}
	*(*int32)(unsafe.Add(a, uint32(eX))) = j9 + 1
eN:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eX
	b4 = eW
bN:
	kf = *(*int32)(unsafe.Add(a, uint32(B)))
	if kf <= 1073741823 {
		goto eO
	}
	b5 = b + 168
	bk = b4
r:
	ky = 0
	*(*int32)(unsafe.Add(a, uint32(b5))) = ky
	if Z == ky {
		goto au
	}
	kz = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < kz {
		goto au
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = kA
	if kA != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
au:
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if Y == 0 {
		goto av
	}
	kB = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < kB {
		goto av
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = kC
	if kC != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
av:
	kD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = kD
	kE = m.G1
	tk = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[1])))
	e5 = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[51])))
	tl = *(*int32)(unsafe.Add(a, uint32(e5)+12))
	b6 = m.Env.X_PyDict_GetItem_KnownHash(m, tk, e5, tl)
	a = m.M
	if b6 == kD {
		goto eP
	}
	kF = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < kF {
		aR = b6
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = kF + 1
	aR = b6
bO:
	tp = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(tp)+uint32(_consts[237])))
	tq = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	kJ = *(*int32)(unsafe.Add(a, uint32(tq)+72))
	if kJ == 0 {
		goto eQ
	}
	tr = m.T0[kJ].(func(*base.Module, int32, int32) int32)(m, aR, kI)
	a = m.M
	e6 = tr
eR:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = e6
	bB = 751
	if e6 == 0 {
		a6 = aR
		a7 = c
		a8 = s
		a9 = t
		ba = bB
		bb = aQ
		goto f
	}
	kK = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < kK {
		goto bP
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = kL
	if kL != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bP:
	tt = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(tt)+uint32(_consts[238])))
	tu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kN = *(*int32)(unsafe.Add(a, uint32(tu)+72))
	if kN == 0 {
		goto eS
	}
	tv = m.T0[kN].(func(*base.Module, int32, int32) int32)(m, f, kM)
	a = m.M
	bC = tv
eT:
	if bC == 0 {
		cp = aQ
		goto i
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	tx = *(*int32)(unsafe.Add(a, uint32(e7)+4))
	ty = m.G22
	if tx != ty {
		dd = -2147483645
		de = eg
		goto aw
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(e7)+8))
	kO = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < kO {
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(e8))) = kO + 1
eU:
	kP = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < kP {
		goto eV
	}
	*(*int32)(unsafe.Add(a, uint32(e9))) = kP + 1
eV:
	fa = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = e9
	fb = 4
	fc = b + 112
	kQ = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < kQ {
		dd = fb
		de = fc
		goto aw
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(fa))) = kR
	if kR != 0 {
		dd = fb
		de = fc
		goto aw
	}
	m.Env.X_Py_Dealloc(m, fa)
	a = m.M
	dd = fb
	de = fc
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e4
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bC
	tz = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = tz
	tA = *(*int32)(unsafe.Add(a, uint32(b)+164))
	C = Fn2168(m, tA, de, dd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = C
	df = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if df == 0 {
		goto ax
	}
	kS = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < kS {
		goto ax
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = kT
	if kT != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	kU = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < kU {
		goto bQ
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = kV
	if kV != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
bQ:
	fd = *(*int32)(unsafe.Add(a, uint32(b)+164))
	kW = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < kW {
		goto bR
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(fd))) = kX
	if kX != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, fd)
	a = m.M
bR:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bl
	if C == bl {
		cp = bl
		goto i
	}
	kY = *(*int32)(unsafe.Add(a, uint32(C)+4))
	tB = m.G32
	if kY == tB {
		goto eW
	}
	tC = m.G37
	if kY != tC {
		goto eX
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if kZ != 2 {
		b7 = kZ
		goto bS
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	fe = *(*int32)(unsafe.Add(a, uint32(k0)))
	k1 = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < k1 {
		k2 = k0
		goto eY
	}
	*(*int32)(unsafe.Add(a, uint32(fe))) = k1 + 1
	tD = *(*int32)(unsafe.Add(a, uint32(C)+12))
	k2 = tD
eY:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(k2)+4))
	k3 = *(*int32)(unsafe.Add(a, uint32(ff)))
	if k3 <= 1073741823 {
		fj = ff
		k9 = k3
		goto bT
	}
	b8 = ff
bU:
	la = *(*int32)(unsafe.Add(a, uint32(C)))
	if la <= 1073741823 {
		goto eZ
	}
	aj = b8
	ca = b + 168
s:
	ls = 0
	*(*int32)(unsafe.Add(a, uint32(ca))) = ls
	bm = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if t == ls {
		goto ay
	}
	lt = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < lt {
		goto ay
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = lu
	if lu != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ay:
	lv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = lv
	if s == lv {
		goto az
	}
	lw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < lw {
		goto az
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = lx
	if lx != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
az:
	ly = m.G1
	tU = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[1])))
	fq = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[51])))
	tV = *(*int32)(unsafe.Add(a, uint32(fq)+12))
	cb = m.Env.X_PyDict_GetItem_KnownHash(m, tU, fq, tV)
	a = m.M
	if cb == 0 {
		goto e0
	}
	lz = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < lz {
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = lz + 1
e1:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cb
	dg = cb
e2:
	tZ = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(tZ)+uint32(_consts[239])))
	t0 = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	lC = *(*int32)(unsafe.Add(a, uint32(t0)+72))
	if lC == 0 {
		goto e3
	}
	t1 = m.T0[lC].(func(*base.Module, int32, int32) int32)(m, dg, lB)
	a = m.M
	ft = t1
e4:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ft
	fu = 753
	if ft == 0 {
		gg = fu
		gh = bl
		goto at
	}
	fv = *(*int32)(unsafe.Add(a, uint32(b)+164))
	lD = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < lD {
		goto bV
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(fv))) = lE
	if lE != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, fv)
	a = m.M
bV:
	lF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = lF
	fw = *(*int32)(unsafe.Add(a, uint32(b)+156))
	t3 = *(*int32)(unsafe.Add(a, uint32(fw)+4))
	t4 = m.G22
	if t3 != t4 {
		a2 = lF
		dh = bU
		di = -2147483647
		goto aA
	}
	fx = *(*int32)(unsafe.Add(a, uint32(fw)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(fw)+12))
	lG = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < lG {
		goto e5
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = lG + 1
e5:
	lH = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < lH {
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(fx))) = lH + 1
e6:
	fy = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fx
	fz = 2
	fA = b + 112
	lI = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < lI {
		a2 = cc
		dh = fA
		di = fz
		goto aA
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(fy))) = lJ
	if lJ != 0 {
		a2 = cc
		dh = fA
		di = fz
		goto aA
	}
	m.Env.X_Py_Dealloc(m, fy)
	a = m.M
	a2 = cc
	dh = fA
	di = fz
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a2
	t5 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	aE = Fn2168(m, t5, dh, di)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aE
	if a2 == 0 {
		goto aB
	}
	lK = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < lK {
		goto aB
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = lL
	if lL != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
aB:
	fB = *(*int32)(unsafe.Add(a, uint32(b)+156))
	lM = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < lM {
		goto bW
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(fB))) = lN
	if lN != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, fB)
	a = m.M
bW:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a3
	if aE == a3 {
		H = fu
		goto c
	}
	t6 = m.G12
	if aE == t6 {
		goto bX
	}
	t7 = m.G11
	if aE == t7 {
		goto bX
	}
	t8 = m.G5
	if aE != t8 {
		goto e7
	}
bX:
	t9 = m.G12
	lQ = base.B2i32(aE == t9)
e8:
	lR = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < lR {
		goto bY
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = lS
	if lS != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	if lQ != 0 {
		dv = c
		goto t
	}
	ua = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(ua)+uint32(_consts[240])))
	ub = *(*int32)(unsafe.Add(a, uint32(f)+4))
	lU = *(*int32)(unsafe.Add(a, uint32(ub)+72))
	if lU == 0 {
		goto e9
	}
	uc = m.T0[lU].(func(*base.Module, int32, int32) int32)(m, f, lT)
	a = m.M
	ak = uc
fa:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ak
	lV = 757
	if ak == 0 {
		H = lV
		goto c
	}
	ue = m.G12
	if ak == ue {
		goto bZ
	}
	uf = m.G11
	if ak == uf {
		goto bZ
	}
	ug = m.G5
	if ak != ug {
		goto fb
	}
bZ:
	uh = m.G12
	lY = base.B2i32(ak == uh)
fc:
	lZ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < lZ {
		goto b0
	}
	l4 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = l4
	if l4 != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	if lY != 0 {
		goto b1
	}
	ui = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(ui)+uint32(_consts[210])))
	uj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	l6 = *(*int32)(unsafe.Add(a, uint32(uj)+72))
	if l6 == 0 {
		goto fd
	}
	uk = m.T0[l6].(func(*base.Module, int32, int32) int32)(m, f, l5)
	a = m.M
	bn = uk
fe:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bn
	dj = 758
	if bn == 0 {
		H = dj
		goto c
	}
	l7 = m.G1
	um = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[1])))
	fC = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[15])))
	un = *(*int32)(unsafe.Add(a, uint32(fC)+12))
	cd = m.Env.X_PyDict_GetItem_KnownHash(m, um, fC, un)
	a = m.M
	if cd == 0 {
		goto ff
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < l8 {
		goto fg
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = l8 + 1
fg:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cd
	dk = cd
fh:
	ur = m.G1
	ma = *(*int32)(unsafe.Add(a, uint32(ur)+uint32(_consts[241])))
	us = *(*int32)(unsafe.Add(a, uint32(dk)+4))
	mb = *(*int32)(unsafe.Add(a, uint32(us)+72))
	if mb == 0 {
		goto fi
	}
	ut = m.T0[mb].(func(*base.Module, int32, int32) int32)(m, dk, ma)
	a = m.M
	bD = ut
fj:
	if bD == 0 {
		H = dj
		goto c
	}
	fE = *(*int32)(unsafe.Add(a, uint32(b)+156))
	mc = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < mc {
		goto b2
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(fE))) = md
	if md != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, fE)
	a = m.M
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	me = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < me {
		goto b3
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = mf
	if mf != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	mg = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < mg {
		goto b4
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = mh
	if mh != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
b4:
	if bn != bD {
		goto b1
	}
	uv = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[203])))
	uw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	mj = *(*int32)(unsafe.Add(a, uint32(uw)+72))
	if mj == 0 {
		goto fk
	}
	ux = m.T0[mj].(func(*base.Module, int32, int32) int32)(m, f, mi)
	a = m.M
	a4 = ux
fl:
	fF = 759
	if a4 == 0 {
		H = fF
		goto c
	}
	mk = m.G1
	uz = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[1])))
	fG = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[15])))
	uA = *(*int32)(unsafe.Add(a, uint32(fG)+12))
	ce = m.Env.X_PyDict_GetItem_KnownHash(m, uz, fG, uA)
	a = m.M
	if ce == 0 {
		goto fm
	}
	ml = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < ml {
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = ml + 1
fn:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ce
	bo = ce
fo:
	uE = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(uE)+uint32(_consts[241])))
	uF = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	mp = *(*int32)(unsafe.Add(a, uint32(uF)+72))
	if mp == 0 {
		goto fp
	}
	uG = m.T0[mp].(func(*base.Module, int32, int32) int32)(m, bo, mo)
	a = m.M
	fI = uG
fq:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fI
	if fI == 0 {
		goto bz
	}
	mq = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < mq {
		goto b5
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = mr
	if mr != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	uI = *(*int32)(unsafe.Add(a, uint32(b)+156))
	ms = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ms {
		goto b6
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = mt
	if mt != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
b6:
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	mu = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if 1073741823 < mu {
		goto b7
	}
	mv = mu + -1
	*(*int32)(unsafe.Add(a, uint32(fJ))) = mv
	if mv != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, fJ)
	a = m.M
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	if a4 == uI {
		dv = c
		goto t
	}
b1:
	uJ = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(uJ)+uint32(_consts[210])))
	uK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	mx = *(*int32)(unsafe.Add(a, uint32(uK)+72))
	if mx == 0 {
		goto fr
	}
	uL = m.T0[mx].(func(*base.Module, int32, int32) int32)(m, f, mw)
	a = m.M
	dl = uL
fs:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dl
	my = 765
	if dl == 0 {
		H = my
		goto c
	}
	mz = m.Env.PyObject_IsInstance(m, dl, d)
	a = m.M
	if mz == -1 {
		H = my
		goto c
	}
	fK = *(*int32)(unsafe.Add(a, uint32(b)+156))
	mA = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < mA {
		goto b8
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(fK))) = mB
	if mB != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, fK)
	a = m.M
b8:
	mC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = mC
	if mz == mC {
		goto ft
	}
	uN = m.G1
	mD = *(*int32)(unsafe.Add(a, uint32(uN)+uint32(_consts[210])))
	uO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	mE = *(*int32)(unsafe.Add(a, uint32(uO)+72))
	if mE == 0 {
		goto fu
	}
	uP = m.T0[mE].(func(*base.Module, int32, int32) int32)(m, f, mD)
	a = m.M
	bE = uP
fv:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bE
	fL = 766
	if bE == 0 {
		H = fL
		goto c
	}
	uR = m.G1
	mF = *(*int32)(unsafe.Add(a, uint32(uR)+uint32(_consts[242])))
	uS = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	mG = *(*int32)(unsafe.Add(a, uint32(uS)+72))
	if mG == 0 {
		goto fw
	}
	uT = m.T0[mG].(func(*base.Module, int32, int32) int32)(m, bE, mF)
	a = m.M
	al = uT
fx:
	if al == 0 {
		H = fL
		goto c
	}
	fM = *(*int32)(unsafe.Add(a, uint32(b)+156))
	mH = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < mH {
		goto b9
	}
	mI = mH + -1
	*(*int32)(unsafe.Add(a, uint32(fM))) = mI
	if mI != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, fM)
	a = m.M
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	uV = m.G12
	if al == uV {
		goto ca
	}
	uW = m.G11
	if al == uW {
		goto ca
	}
	uX = m.G5
	if al != uX {
		goto fy
	}
ca:
	uY = m.G12
	m8 = base.B2i32(al == uY)
fz:
	m9 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < m9 {
		goto cb
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = na
	if na != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
cb:
	if m8 == 0 {
		goto fA
	}
	vh = m.G1
	nb = *(*int32)(unsafe.Add(a, uint32(vh)+uint32(_consts[210])))
	vi = *(*int32)(unsafe.Add(a, uint32(f)+4))
	nc = *(*int32)(unsafe.Add(a, uint32(vi)+72))
	if nc == 0 {
		goto fB
	}
	vj = m.T0[nc].(func(*base.Module, int32, int32) int32)(m, f, nb)
	a = m.M
	aT = vj
fC:
	nd = 767
	if aT == 0 {
		H = nd
		goto c
	}
	vl = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(vl)+uint32(_consts[240])))
	vm = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	nf = *(*int32)(unsafe.Add(a, uint32(vm)+72))
	if nf == 0 {
		goto fD
	}
	vn = m.T0[nf].(func(*base.Module, int32, int32) int32)(m, aT, ne)
	a = m.M
	dm = vn
fE:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dm
	if dm != 0 {
		goto fF
	}
	v = aT
	w = c
	x = nd
	y = 0
	goto a
cc:
	goto eC
bL:
	wI = *(*int32)(unsafe.Add(a, uint32(b)+172))
	c = oE
	s = oF
	t = oG
	Y = oH
	Z = oI
	ai = by
	aC = f
	aD = G
	bZ = wI
	goto eg
eI:
	s0 = m.Env.PyObject_GetAttr(m, r, j2)
	a = m.M
	B = s0
	goto eJ
cd:
	m.Env.X_Py_Dealloc(m, kv)
	a = m.M
	b5 = kw
	bk = kx
	goto r
eO:
	kt = kf + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = kt
	ku = b + 168
	if kt != 0 {
		b5 = ku
		bk = b4
		goto r
	}
	kv = B
	kw = ku
	kx = b4
	goto cd
eL:
	kg = m.Env.PyObject_GetIter(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = kg
	if kg == 0 {
		bK = bz
		bL = aQ
		goto h
	}
	kh = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < kh {
		goto ce
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ki
	if ki != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ce:
	e0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = e0
	kj = *(*int32)(unsafe.Add(a, uint32(b)+164))
	tb = *(*int32)(unsafe.Add(a, uint32(kj)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(tb)+112))
	bA = m.T0[e1].(func(*base.Module, int32) int32)(m, kj)
	a = m.M
	if bA == e0 {
		kl = e0
		goto fG
	}
	tc = *(*int32)(unsafe.Add(a, uint32(b)+164))
	kk = m.T0[e1].(func(*base.Module, int32) int32)(m, tc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = kk
	if kk != 0 {
		goto fH
	}
	kl = 1
fG:
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	km = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < km {
		goto cf
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(e2))) = kn
	if kn != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, e2)
	a = m.M
cf:
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dc
	td = Fn2294(m)
	a = m.M
	if td == dc {
		goto fI
	}
	gi = dc
	goto as
fJ:
	db = *(*int32)(unsafe.Add(a, uint32(B)+16))
	kd = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < kd {
		goto fK
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = kd + 1
fK:
	eZ = *(*int32)(unsafe.Add(a, uint32(B)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eZ
	ke = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < ke {
		b4 = db
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(eZ))) = ke + 1
	b4 = db
	goto bN
bM:
	if b3 < 3 {
		goto fL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	s4 = m.G1
	s5 = m.G26
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)))
	s7 = m.Env.PyErr_Format(m, s6, s4+104471, b+64)
	a = m.M
	bK = bz
	bL = aQ
	goto h
eK:
	ka = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if ka == 2 {
		goto fJ
	}
	b3 = ka
	goto bM
fL:
	eY = 0
	if b3 < eY {
		bK = bz
		bL = eY
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b3
	kb = m.G1
	if b3 == 1 {
		goto fM
	}
	kc = 21106
fN:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = kb + kc
	s8 = m.G26
	s9 = *(*int32)(unsafe.Add(a, uint32(s8)))
	ta = m.Env.PyErr_Format(m, s9, kb+41674, b+80)
	a = m.M
	bK = bz
	bL = eY
	goto h
fM:
	kc = 104795
	goto fN
fI:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = kl
	kr = m.G1
	if bA != 0 {
		goto fO
	}
	ks = 21106
fP:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = kr + ks
	th = m.G26
	ti = *(*int32)(unsafe.Add(a, uint32(th)))
	tj = m.Env.PyErr_Format(m, ti, kr+41674, b+96)
	a = m.M
	gi = dc
	goto as
fH:
	te = *(*int32)(unsafe.Add(a, uint32(b)+164))
	tf = m.T0[e1].(func(*base.Module, int32) int32)(m, te)
	a = m.M
	tg = Fn2298(m, tf, 2)
	a = m.M
	if !(0 <= tg) {
		gi = 0
		goto as
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	ko = *(*int32)(unsafe.Add(a, uint32(e3)))
	if !(ko <= 1073741823) {
		b5 = b + 164
		bk = bA
		goto r
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(e3))) = kp
	kq = b + 164
	if kp == 0 {
		kv = e3
		kw = kq
		kx = bA
		goto cd
	}
	b5 = kq
	bk = bA
	goto r
fO:
	ks = 104795
	goto fP
eP:
	kG = m.Env.PyErr_Occurred(m)
	a = m.M
	if kG == 0 {
		goto fQ
	}
	tm = m.G17
	tn = *(*int32)(unsafe.Add(a, uint32(tm)))
	to = m.Env.PyErr_GivenExceptionMatches(m, kG, tn)
	a = m.M
	if to == 0 {
		goto by
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fQ:
	kH = Fn2174(m, e5)
	a = m.M
	if kH == 0 {
		goto by
	}
	aR = kH
	goto bO
eQ:
	ts = m.Env.PyObject_GetAttr(m, aR, kI)
	a = m.M
	e6 = ts
	goto eR
eS:
	tw = m.Env.PyObject_GetAttr(m, f, kM)
	a = m.M
	bC = tw
	goto eT
cg:
	m.Env.X_Py_Dealloc(m, lp)
	a = m.M
	aj = lq
	ca = lr
	goto s
eZ:
	ln = la + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ln
	lo = b + 168
	if ln != 0 {
		aj = b8
		ca = lo
		goto s
	}
	lp = C
	lq = b8
	lr = lo
	goto cg
eX:
	lb = m.Env.PyObject_GetIter(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = lb
	if lb == 0 {
		cp = bl
		goto i
	}
	lc = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < lc {
		goto ch
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ld
	if ld != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ch:
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fk
	le = *(*int32)(unsafe.Add(a, uint32(b)+156))
	tL = *(*int32)(unsafe.Add(a, uint32(le)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(tL)+112))
	fm = m.T0[fl].(func(*base.Module, int32) int32)(m, le)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fm
	if fm == fk {
		lf = fk
		goto fR
	}
	tM = *(*int32)(unsafe.Add(a, uint32(b)+156))
	b9 = m.T0[fl].(func(*base.Module, int32) int32)(m, tM)
	a = m.M
	if b9 != 0 {
		goto fS
	}
	lf = 1
fR:
	fn = *(*int32)(unsafe.Add(a, uint32(b)+156))
	lg = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < lg {
		goto ci
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(fn))) = lh
	if lh != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, fn)
	a = m.M
ci:
	fo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fo
	tN = Fn2294(m)
	a = m.M
	if tN != 0 {
		cp = fo
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lf
	li = m.G1
	if fm != 0 {
		goto fT
	}
	lj = 21106
fU:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = li + lj
	tO = m.G26
	tP = *(*int32)(unsafe.Add(a, uint32(tO)))
	tQ = m.Env.PyErr_Format(m, tP, li+41674, b+48)
	a = m.M
	a6 = 0
	a7 = c
	a8 = s
	a9 = t
	ba = bB
	bb = fo
	goto f
bT:
	*(*int32)(unsafe.Add(a, uint32(fj))) = k9 + 1
	b8 = fj
	goto bU
fV:
	fh = *(*int32)(unsafe.Add(a, uint32(C)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fh
	k7 = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < k7 {
		goto fW
	}
	*(*int32)(unsafe.Add(a, uint32(fh))) = k7 + 1
fW:
	fi = *(*int32)(unsafe.Add(a, uint32(C)+20))
	k8 = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741824 <= k8 {
		b8 = fi
		goto bU
	}
	fj = fi
	k9 = k8
	goto bT
bS:
	if b7 < 3 {
		goto fX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	tE = m.G1
	tF = m.G26
	tG = *(*int32)(unsafe.Add(a, uint32(tF)))
	tH = m.Env.PyErr_Format(m, tG, tE+104471, b+16)
	a = m.M
	a6 = 0
	a7 = c
	a8 = s
	a9 = t
	ba = bB
	bb = bl
	goto f
eW:
	k4 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if k4 == 2 {
		goto fV
	}
	b7 = k4
	goto bS
fX:
	fg = 0
	if b7 < fg {
		cp = fg
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b7
	k5 = m.G1
	if b7 == 1 {
		goto fY
	}
	k6 = 21106
fZ:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k5 + k6
	tI = m.G26
	tJ = *(*int32)(unsafe.Add(a, uint32(tI)))
	tK = m.Env.PyErr_Format(m, tJ, k5+41674, b+32)
	a = m.M
	a6 = 0
	a7 = c
	a8 = s
	a9 = t
	ba = bB
	bb = fg
	goto f
fY:
	k6 = 104795
	goto fZ
fS:
	tR = *(*int32)(unsafe.Add(a, uint32(b)+156))
	tS = m.T0[fl].(func(*base.Module, int32) int32)(m, tR)
	a = m.M
	tT = Fn2298(m, tS, 2)
	a = m.M
	if 0 <= tT {
		goto f0
	}
	a6 = b9
	a7 = c
	a8 = s
	a9 = t
	ba = bB
	bb = 0
	goto f
fT:
	lj = 104795
	goto fU
f0:
	fp = *(*int32)(unsafe.Add(a, uint32(b)+156))
	lk = *(*int32)(unsafe.Add(a, uint32(fp)))
	if !(lk <= 1073741823) {
		aj = b9
		ca = b + 156
		goto s
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(fp))) = ll
	lm = b + 156
	if ll == 0 {
		lp = fp
		lq = b9
		lr = lm
		goto cg
	}
	aj = b9
	ca = lm
	goto s
e0:
	lA = m.Env.PyErr_Occurred(m)
	a = m.M
	if lA == 0 {
		goto cj
	}
	tW = m.G17
	tX = *(*int32)(unsafe.Add(a, uint32(tW)))
	tY = m.Env.PyErr_GivenExceptionMatches(m, lA, tX)
	a = m.M
	if tY != 0 {
		goto f1
	}
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fr
	v = fr
	w = c
	x = 753
	y = fr
	goto a
cj:
	fs = Fn2174(m, fq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fs
	if fs != 0 {
		dg = fs
		goto e2
	}
	v = 0
	w = c
	x = 753
	y = bl
	goto a
f1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cj
e3:
	t2 = m.Env.PyObject_GetAttr(m, dg, lB)
	a = m.M
	ft = t2
	goto e4
e7:
	lO = 0
	lP = m.Env.PyObject_IsTrue(m, aE)
	a = m.M
	if lP < lO {
		gg = fu
		gh = lO
		goto at
	}
	lQ = lP
	goto e8
t:
	oE = dv
	oF = aj
	oG = bm
	oH = e4
	oI = bk
	goto bL
e9:
	ud = m.Env.PyObject_GetAttr(m, f, lT)
	a = m.M
	ak = ud
	goto fa
fb:
	lW = 0
	lX = m.Env.PyObject_IsTrue(m, ak)
	a = m.M
	if lX < lW {
		gg = lV
		gh = lW
		goto at
	}
	lY = lX
	goto fc
fd:
	ul = m.Env.PyObject_GetAttr(m, f, l5)
	a = m.M
	bn = ul
	goto fe
ff:
	l9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if l9 == 0 {
		goto f2
	}
	uo = m.G17
	up = *(*int32)(unsafe.Add(a, uint32(uo)))
	uq = m.Env.PyErr_GivenExceptionMatches(m, l9, up)
	a = m.M
	if uq == 0 {
		dA = dj
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
f2:
	fD = Fn2174(m, fC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fD
	if fD == 0 {
		H = dj
		goto c
	}
	dk = fD
	goto fh
fi:
	uu = m.Env.PyObject_GetAttr(m, dk, ma)
	a = m.M
	bD = uu
	goto fj
fk:
	uy = m.Env.PyObject_GetAttr(m, f, mi)
	a = m.M
	a4 = uy
	goto fl
fm:
	mm = m.Env.PyErr_Occurred(m)
	a = m.M
	if mm == 0 {
		goto ck
	}
	uB = m.G17
	uC = *(*int32)(unsafe.Add(a, uint32(uB)))
	uD = m.Env.PyErr_GivenExceptionMatches(m, mm, uC)
	a = m.M
	if uD != 0 {
		goto f3
	}
	mn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = mn
	v = a4
	w = c
	x = fF
	y = mn
	goto a
ck:
	fH = Fn2174(m, fG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fH
	if fH == 0 {
		goto bz
	}
	bo = fH
	goto fo
f3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ck
fp:
	uH = m.Env.PyObject_GetAttr(m, bo, mo)
	a = m.M
	fI = uH
	goto fq
fr:
	uM = m.Env.PyObject_GetAttr(m, f, mw)
	a = m.M
	dl = uM
	goto fs
cl:
	v5 = m.G12
	if aj == v5 {
		goto cm
	}
	v6 = m.G11
	if aj == v6 {
		goto cm
	}
	v7 = m.G5
	if aj != v7 {
		goto f4
	}
cm:
	v8 = m.G12
	nU = base.B2i32(aj == v8)
f5:
	if nU != 0 {
		goto cn
	}
	v9 = m.G1
	nV = *(*int32)(unsafe.Add(a, uint32(v9)+uint32(_consts[243])))
	wa = *(*int32)(unsafe.Add(a, uint32(e)+4))
	nW = *(*int32)(unsafe.Add(a, uint32(wa)+76))
	if nW == 0 {
		goto f6
	}
	wb = m.G11
	wc = m.T0[nW].(func(*base.Module, int32, int32, int32) int32)(m, e, nV, wb)
	a = m.M
	nX = wc
f7:
	nY = 0
	if nY <= nX {
		goto f8
	}
	D = e
	E = 786
	F = nY
	goto b
ft:
	mL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < mL {
		goto f9
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = mL + 1
f9:
	mM = m.G1
	uZ = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[1])))
	fN = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[41])))
	u0 = *(*int32)(unsafe.Add(a, uint32(fN)+12))
	cf = m.Env.X_PyDict_GetItem_KnownHash(m, uZ, fN, u0)
	a = m.M
	if cf == 0 {
		goto ga
	}
	mN = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < mN {
		aS = cf
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = mN + 1
	aS = cf
co:
	u4 = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(u4)+uint32(_consts[244])))
	u5 = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	mR = *(*int32)(unsafe.Add(a, uint32(u5)+72))
	if mR == 0 {
		goto gb
	}
	u6 = m.T0[mR].(func(*base.Module, int32, int32) int32)(m, aS, mQ)
	a = m.M
	fO = u6
gc:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fO
	if fO != 0 {
		goto gd
	}
	v = aS
	w = c
	x = 781
	y = d
	goto a
fu:
	uQ = m.Env.PyObject_GetAttr(m, f, mD)
	a = m.M
	bE = uQ
	goto fv
fw:
	uU = m.Env.PyObject_GetAttr(m, bE, mF)
	a = m.M
	al = uU
	goto fx
fy:
	mJ = 0
	mK = m.Env.PyObject_IsTrue(m, al)
	a = m.M
	if mJ <= mK {
		m8 = mK
		goto fz
	}
	v = al
	w = c
	x = fL
	y = mJ
	goto a
cp:
	v = a3
	w = c
	x = 781
	y = d
	goto a
ga:
	mO = m.Env.PyErr_Occurred(m)
	a = m.M
	if mO == 0 {
		goto ge
	}
	u1 = m.G17
	u2 = *(*int32)(unsafe.Add(a, uint32(u1)))
	u3 = m.Env.PyErr_GivenExceptionMatches(m, mO, u2)
	a = m.M
	if u3 == 0 {
		goto cp
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ge:
	mP = Fn2174(m, fN)
	a = m.M
	if mP == 0 {
		goto cp
	}
	aS = mP
	goto co
gb:
	u7 = m.Env.PyObject_GetAttr(m, aS, mQ)
	a = m.M
	fO = u7
	goto gc
gd:
	mS = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < mS {
		goto cq
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = mT
	if mT != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	u8 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = u8
	u9 = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(u9)+uint32(_consts[245])))
	if bp == 0 {
		v = a3
		w = c
		x = 780
		y = d
		goto a
	}
	mU = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < mU {
		goto gf
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = mU + 1
gf:
	va = m.G1
	vb = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[246])))
	vc = m.Env.PyObject_VectorcallMethod(m, vb, b+112, int32(-2147483645), bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = vc
	mV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < mV {
		goto cr
	}
	mW = mV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = mW
	if mW != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
cr:
	fP = *(*int32)(unsafe.Add(a, uint32(b)+164))
	mX = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < mX {
		goto cs
	}
	mY = mX + -1
	*(*int32)(unsafe.Add(a, uint32(fP))) = mY
	if mY != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, fP)
	a = m.M
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	mZ = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < mZ {
		goto ct
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = m0
	if m0 != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
ct:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bF == 0 {
		v = a3
		w = c
		x = 780
		y = 0
		goto a
	}
	if c == 0 {
		goto aC
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < m1 {
		goto aC
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = m2
	if m2 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aC:
	m3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = m3
	vd = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(vd)+uint32(_consts[247])))
	ve = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	m5 = *(*int32)(unsafe.Add(a, uint32(ve)+76))
	if m5 == m3 {
		goto gg
	}
	vf = m.T0[m5].(func(*base.Module, int32, int32, int32) int32)(m, bF, m4, f)
	a = m.M
	m6 = vf
gh:
	m7 = 0
	if m7 <= m6 {
		e = bF
		goto cl
	}
	D = bF
	E = 783
	F = m7
	goto b
gg:
	vg = m.Env.PyObject_SetAttr(m, bF, m4, f)
	a = m.M
	m6 = vg
	goto gh
fA:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d
	nl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < nl {
		goto gi
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = nl + 1
gi:
	vF = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(vF)+uint32(_consts[210])))
	vG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	nn = *(*int32)(unsafe.Add(a, uint32(vG)+72))
	if nn == 0 {
		goto gj
	}
	vH = m.T0[nn].(func(*base.Module, int32, int32) int32)(m, f, nm)
	a = m.M
	fR = vH
gk:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fR
	dn = 776
	if fR == 0 {
		H = dn
		goto c
	}
	no = m.G1
	vJ = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[1])))
	fS = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[41])))
	vK = *(*int32)(unsafe.Add(a, uint32(fS)+12))
	ci = m.Env.X_PyDict_GetItem_KnownHash(m, vJ, fS, vK)
	a = m.M
	if ci == 0 {
		goto gl
	}
	np = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < np {
		aV = ci
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = np + 1
	aV = ci
cu:
	vO = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(vO)+uint32(_consts[244])))
	vP = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	nt = *(*int32)(unsafe.Add(a, uint32(vP)+72))
	if nt == 0 {
		goto gm
	}
	vQ = m.T0[nt].(func(*base.Module, int32, int32) int32)(m, aV, ns)
	a = m.M
	bq = vQ
gn:
	if bq == 0 {
		v = a3
		w = c
		x = dn
		y = aV
		goto a
	}
	nu = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < nu {
		goto cv
	}
	nv = nu + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = nv
	if nv != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bq
	vS = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = vS
	vT = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(vT)+uint32(_consts[245])))
	if br != 0 {
		goto gp
	}
	nF = bq
gq:
	v = nF
	w = c
	x = 775
	y = 0
	goto a
fB:
	vk = m.Env.PyObject_GetAttr(m, f, nb)
	a = m.M
	aT = vk
	goto fC
fD:
	vo = m.Env.PyObject_GetAttr(m, aT, ne)
	a = m.M
	dm = vo
	goto fE
fF:
	ng = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ng {
		cg = dm
		goto gr
	}
	nh = ng + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = nh
	if nh != 0 {
		goto gs
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
gs:
	vp = *(*int32)(unsafe.Add(a, uint32(b)+156))
	cg = vp
gr:
	ni = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < ni {
		goto cw
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = nj
	if nj != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	vq = m.G11
	if cg != vq {
		dv = c
		goto t
	}
	vr = m.G1
	vs = *(*int32)(unsafe.Add(a, uint32(vr)+uint32(_consts[45])))
	aU = Fn2163(m, vs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aU
	bG = 768
	if aU == 0 {
		H = bG
		goto c
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	vt = m.G25
	if fQ != vt {
		goto gt
	}
	nk = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < nk {
		goto gu
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = nk + 1
gu:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = G
	dw = G
	goto bE
gt:
	vu = m.G24
	if fQ != vu {
		goto gv
	}
	vv = m.G24
	vw = *(*int32)(unsafe.Add(a, uint32(vv)+44))
	vx = m.T0[vw].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	ch = vx
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ch
	if ch != 0 {
		dw = ch
		goto bE
	}
	goto bD
gv:
	vy = m.G23
	if fQ == vy {
		vz = m.G23
		vA = *(*int32)(unsafe.Add(a, uint32(vz)+44))
		vB = m.T0[vA].(func(*base.Module, int32) int32)(m, G)
		a = m.M
		ch = vB
		goto cx
	}
	vC = m.G1
	vD = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[6])))
	vE = m.Env.PyObject_Format(m, G, vD)
	a = m.M
	ch = vE
	goto cx
gj:
	vI = m.Env.PyObject_GetAttr(m, f, nm)
	a = m.M
	fR = vI
	goto gk
gl:
	nq = m.Env.PyErr_Occurred(m)
	a = m.M
	if nq == 0 {
		goto gw
	}
	vL = m.G17
	vM = *(*int32)(unsafe.Add(a, uint32(vL)))
	vN = m.Env.PyErr_GivenExceptionMatches(m, nq, vM)
	a = m.M
	if vN == 0 {
		H = dn
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gw:
	nr = Fn2174(m, fS)
	a = m.M
	if nr == 0 {
		H = dn
		goto c
	}
	aV = nr
	goto cu
gm:
	vR = m.Env.PyObject_GetAttr(m, aV, ns)
	a = m.M
	bq = vR
	goto gn
gx:
	if c == 0 {
		goto aD
	}
	nG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < nG {
		goto aD
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = nH
	if nH != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aD:
	nI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = nI
	vX = m.G1
	nJ = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[210])))
	vY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	nK = *(*int32)(unsafe.Add(a, uint32(vY)+72))
	if nK == nI {
		goto gy
	}
	vZ = m.T0[nK].(func(*base.Module, int32, int32) int32)(m, f, nJ)
	a = m.M
	cj = vZ
gz:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cj
	nL = 778
	if cj != 0 {
		goto gA
	}
	D = bs
	E = nL
	F = 0
	goto b
gp:
	nw = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < nw {
		goto gB
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = nw + 1
gB:
	vU = m.G1
	vV = *(*int32)(unsafe.Add(a, uint32(vU)+uint32(_consts[246])))
	vW = m.Env.PyObject_VectorcallMethod(m, vV, b+112, int32(-2147483645), br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = vW
	nx = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < nx {
		goto cy
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ny
	if ny != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	fT = *(*int32)(unsafe.Add(a, uint32(b)+164))
	nz = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < nz {
		goto cz
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(fT))) = nA
	if nA != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, fT)
	a = m.M
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	nB = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < nB {
		goto cA
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = nC
	if nC != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
cA:
	nD = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < nD {
		goto cB
	}
	nE = nD + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = nE
	if nE != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
cB:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bs != 0 {
		goto gx
	}
	nF = 0
	goto gq
gy:
	v0 = m.Env.PyObject_GetAttr(m, f, nJ)
	a = m.M
	cj = v0
	goto gz
gA:
	v1 = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(v1)+uint32(_consts[247])))
	v2 = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	nN = *(*int32)(unsafe.Add(a, uint32(v2)+76))
	if nN == 0 {
		goto gC
	}
	v3 = m.T0[nN].(func(*base.Module, int32, int32, int32) int32)(m, bs, nM, cj)
	a = m.M
	nO = v3
gD:
	nP = 0
	if nO < nP {
		D = bs
		E = nL
		F = nP
		goto b
	}
	fU = *(*int32)(unsafe.Add(a, uint32(b)+156))
	nQ = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < nQ {
		goto cC
	}
	nR = nQ + -1
	*(*int32)(unsafe.Add(a, uint32(fU))) = nR
	if nR != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, fU)
	a = m.M
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	e = bs
	goto cl
gC:
	v4 = m.Env.PyObject_SetAttr(m, bs, nM, cj)
	a = m.M
	nO = v4
	goto gD
f4:
	nS = 0
	nT = m.Env.PyObject_IsTrue(m, aj)
	a = m.M
	if nS <= nT {
		nU = nT
		goto f5
	}
	D = e
	E = 785
	F = nS
	goto b
cn:
	fV = 0
	wj = m.Env.PyDict_SetItem(m, g, G, e)
	a = m.M
	if fV <= wj {
		goto gE
	}
	D = e
	E = 789
	F = fV
	goto b
f6:
	wd = m.G11
	we = m.Env.PyObject_SetAttr(m, e, nV, wd)
	a = m.M
	nX = we
	goto f7
f8:
	wf = m.G1
	nZ = *(*int32)(unsafe.Add(a, uint32(wf)+uint32(_consts[248])))
	wg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	n0 = *(*int32)(unsafe.Add(a, uint32(wg)+76))
	if n0 == 0 {
		goto gF
	}
	wh = m.T0[n0].(func(*base.Module, int32, int32, int32) int32)(m, e, nZ, bm)
	a = m.M
	n1 = wh
gG:
	n2 = 0
	if n2 <= n1 {
		goto cn
	}
	D = e
	E = 787
	F = n2
	goto b
gF:
	wi = m.Env.PyObject_SetAttr(m, e, nZ, bm)
	a = m.M
	n1 = wi
	goto gG
gE:
	n3 = m.G1
	wk = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[1])))
	fW = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[150])))
	wl = *(*int32)(unsafe.Add(a, uint32(fW)+12))
	ck = m.Env.X_PyDict_GetItem_KnownHash(m, wk, fW, wl)
	a = m.M
	if ck == 0 {
		goto gH
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < n4 {
		goto gI
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = n4 + 1
gI:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ck
	do = ck
gJ:
	wp = *(*int32)(unsafe.Add(a, uint32(do)+4))
	wq = m.G22
	if wp == wq {
		goto gK
	}
	a5 = 0
	dp = -2147483645
	dq = eg
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a5
	wr = *(*int32)(unsafe.Add(a, uint32(b)+164))
	ws = Fn2168(m, wr, dq, dp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ws
	if a5 == 0 {
		goto aF
	}
	ob = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ob {
		goto aF
	}
	oc = ob + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = oc
	if oc != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aF:
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	od = *(*int32)(unsafe.Add(a, uint32(f2)))
	if 1073741823 < od {
		goto cD
	}
	oe = od + -1
	*(*int32)(unsafe.Add(a, uint32(f2))) = oe
	if oe != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, f2)
	a = m.M
cD:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aW
	dr = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if dr == aW {
		oJ = aW
		goto cc
	}
	of = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < of {
		goto cE
	}
	og = of + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = og
	if og != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
cE:
	oh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = oh
	wt = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(wt)+uint32(_consts[210])))
	wu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	oj = *(*int32)(unsafe.Add(a, uint32(wu)+72))
	if oj == oh {
		goto gL
	}
	wv = m.T0[oj].(func(*base.Module, int32, int32) int32)(m, e, oi)
	a = m.M
	f3 = wv
gM:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = f3
	ds = 792
	if f3 == 0 {
		D = e
		E = ds
		F = aW
		goto b
	}
	ok = m.G1
	wx = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[1])))
	f4 = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[32])))
	wy = *(*int32)(unsafe.Add(a, uint32(f4)+12))
	cm = m.Env.X_PyDict_GetItem_KnownHash(m, wx, f4, wy)
	a = m.M
	if cm == 0 {
		goto gN
	}
	ol = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < ol {
		goto gO
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = ol + 1
gO:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cm
	oo = cm
gP:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+156))
	op = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < op {
		goto cF
	}
	oq = op + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = oq
	if oq != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	or = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < or {
		goto cG
	}
	os = or + -1
	*(*int32)(unsafe.Add(a, uint32(f6))) = os
	if os != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, f6)
	a = m.M
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	if dt == oo {
		goto cH
	}
	wC = m.Env.PyObject_GetOptionalAttr(m, l0, G, b+112)
	a = m.M
	if wC != 0 {
		goto gQ
	}
	ot = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ot {
		goto gR
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ot + 1
gR:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = e
	ou = e
gS:
	ov = m.Env.PyObject_IsInstance(m, ou, d)
	a = m.M
	if ov == -1 {
		D = e
		E = ds
		F = aW
		goto b
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	ow = *(*int32)(unsafe.Add(a, uint32(f8)))
	if 1073741823 < ow {
		goto cI
	}
	ox = ow + -1
	*(*int32)(unsafe.Add(a, uint32(f8))) = ox
	if ox != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, f8)
	a = m.M
cI:
	oy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = oy
	if ov == oy {
		goto cH
	}
	wD = m.G1
	oz = *(*int32)(unsafe.Add(a, uint32(wD)+uint32(_consts[210])))
	wE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	oA = *(*int32)(unsafe.Add(a, uint32(wE)+72))
	if oA == 0 {
		goto gT
	}
	wF = m.T0[oA].(func(*base.Module, int32, int32) int32)(m, e, oz)
	a = m.M
	du = wF
gU:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = du
	oB = 796
	if du == 0 {
		D = e
		E = oB
		F = aW
		goto b
	}
	wH = m.Env.PyObject_SetAttr(m, l0, G, du)
	a = m.M
	if wH == -1 {
		D = e
		E = oB
		F = aW
		goto b
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	oC = *(*int32)(unsafe.Add(a, uint32(f9)))
	if 1073741823 < oC {
		goto cJ
	}
	oD = oC + -1
	*(*int32)(unsafe.Add(a, uint32(f9))) = oD
	if oD != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, f9)
	a = m.M
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
cH:
	dv = e
	goto t
gH:
	n5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if n5 == 0 {
		goto cK
	}
	wm = m.G17
	wn = *(*int32)(unsafe.Add(a, uint32(wm)))
	wo = m.Env.PyErr_GivenExceptionMatches(m, n5, wn)
	a = m.M
	if wo != 0 {
		goto gV
	}
	n6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = n6
	D = e
	E = 790
	F = n6
	goto b
cK:
	fX = Fn2174(m, fW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fX
	if fX == 0 {
		oJ = fV
		goto cc
	}
	do = fX
	goto gJ
gV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cK
gK:
	fY = *(*int32)(unsafe.Add(a, uint32(do)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(do)+12))
	n7 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < n7 {
		goto gW
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = n7 + 1
gW:
	n8 = *(*int32)(unsafe.Add(a, uint32(fY)))
	if 1073741823 < n8 {
		goto gX
	}
	*(*int32)(unsafe.Add(a, uint32(fY))) = n8 + 1
gX:
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fY
	f0 = 4
	f1 = b + 112
	n9 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < n9 {
		a5 = cl
		dp = f0
		dq = f1
		goto aE
	}
	oa = n9 + -1
	*(*int32)(unsafe.Add(a, uint32(fZ))) = oa
	if oa != 0 {
		a5 = cl
		dp = f0
		dq = f1
		goto aE
	}
	m.Env.X_Py_Dealloc(m, fZ)
	a = m.M
	a5 = cl
	dp = f0
	dq = f1
	goto aE
gL:
	ww = m.Env.PyObject_GetAttr(m, e, oi)
	a = m.M
	f3 = ww
	goto gM
gN:
	om = m.Env.PyErr_Occurred(m)
	a = m.M
	if om == 0 {
		goto cL
	}
	wz = m.G17
	wA = *(*int32)(unsafe.Add(a, uint32(wz)))
	wB = m.Env.PyErr_GivenExceptionMatches(m, om, wA)
	a = m.M
	if wB != 0 {
		goto gY
	}
	on = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = on
	D = e
	E = ds
	F = on
	goto b
cL:
	f5 = Fn2174(m, f4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f5
	if f5 == 0 {
		D = e
		E = ds
		F = aW
		goto b
	}
	oo = f5
	goto gP
gY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cL
gQ:
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f7
	if f7 != 0 {
		ou = f7
		goto gS
	}
	D = e
	E = 793
	F = aW
	goto b
gT:
	wG = m.Env.PyObject_GetAttr(m, e, oz)
	a = m.M
	du = wG
	goto gU
dL:
	wV = m.G1
	wW = m.Env.Py_EnterRecursiveCall(m, wV+8445)
	a = m.M
	if wW != 0 {
		goto cM
	}
	po = m.T0[pn].(func(*base.Module, int32, int32, int32) int32)(m, A, bP, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if po != 0 {
		am = po
		goto bc
	}
	wX = m.Env.PyErr_Occurred(m)
	a = m.M
	if wX != 0 {
		goto cM
	}
	wY = m.G1
	wZ = m.G18
	w0 = *(*int32)(unsafe.Add(a, uint32(wZ)))
	m.Env.PyErr_SetString(m, w0, wY+40250)
	a = m.M
cM:
	am = 0
	goto bc
dM:
	w5 = m.Env.PyObject_IsTrue(m, am)
	a = m.M
	gk = w5
	goto dN
dO:
	if bO == 0 {
		goto aG
	}
	pv = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < pv {
		goto aG
	}
	pw = pv + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = pw
	if pw != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
aG:
	px = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = px
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if dQ == px {
		goto aH
	}
	py = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < py {
		goto aH
	}
	pz = py + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = pz
	if pz != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
aH:
	pA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = pA
	dR = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if dR == pA {
		goto aI
	}
	pB = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < pB {
		goto aI
	}
	pC = pB + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = pC
	if pC != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
aI:
	pD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = pD
	pE = *(*int32)(unsafe.Add(a, uint32(c3)+92))
	dS = *(*int32)(unsafe.Add(a, uint32(pE)))
	*(*int32)(unsafe.Add(a, uint32(pE))) = c4
	if dS == pD {
		goto aJ
	}
	pF = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < pF {
		goto aJ
	}
	pG = pF + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = pG
	if pG != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
aJ:
	if aB == 0 {
		goto aK
	}
	pH = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < pH {
		goto aK
	}
	pI = pH + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = pI
	if pI != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aK:
	if aA == 0 {
		u = ab
		i = aF
		j = aG
		k = aH
		l = aI
		n = aJ
		o = aK
		p = aL
		q = aM
		goto g
	}
	pJ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < pJ {
		u = ab
		i = aF
		j = aG
		k = aH
		l = aI
		n = aJ
		o = aK
		p = aL
		q = aM
		goto g
	}
	pK = pJ + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = pK
	if pK != 0 {
		u = ab
		i = aF
		j = aG
		k = aH
		l = aI
		n = aJ
		o = aK
		p = aL
		q = aM
		goto g
	}
	pL = aF
	pM = aG
	pN = aH
	pO = aI
	pP = aJ
	pQ = aK
	pR = aL
	pS = aM
	pT = aA
	goto br
}
func Fn2980(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, g, h, p, q, c, r, s, b, d, i, j, e, k, l, n int32
	var f int32
	o = m.G0
	g = o - 16
	m.G0 = g
	h = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = p
	q = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[250])))
	c = Fn2936(m, q, g+12)
	a = m.M
	if c == 0 {
		goto a
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[249])))
	b = Fn2937(m, c, s)
	a = m.M
	if b == 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	if d == 1073741823 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if d != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i {
		goto d
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
d:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741824 <= e {
		f = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
	if e == 1073741823 {
		f = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		f = b
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	f = b
b:
	m.G0 = g + 16
	return f
a:
	n = m.G1
	Fn2941(m, n+40704, 11, n+1112)
	a = m.M
	f = 0
	goto b
e:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn9424(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var xz, b, kA, kB, xA, i, xB, dQ, U, xC, xD, g, g8, e8, kC, kD int32
	var d, ab, ax, e, af, xE, kE, xF, kF, xG, xH, c, aj, xI, kG, xJ int32
	var kH, xK, xL, ay, xM, xN, xO, xP, kI, kJ, kK, kL, kM, xQ, kN, xR int32
	var kO, xS, xT, az, e9, xU, xV, xW, xX, kP, kQ, kR, kS, kT, xY, kU int32
	var xZ, kV, x0, x1, be, x2, kW, x3, kX, x4, x5, aA, kY, kZ, x6, x7 int32
	var x8, x9, k0, k1, k2, k3, k4, k5, ya, hU, yb, fa, k6, k7, yc, yd int32
	var ye, k8, bf, yf, yg, hV, hW, k9, la, lb, lc, fb, ld, dR, le, aI int32
	var lf, lg, lh, li, yh, yi, yj, yk, lj, lk, ll, lm, ln, lo, yl, hX int32
	var ym, fc, lp, lq, yn, yo, yp, lr, bg, yq, yr, hY, hZ, ls, lt, lu int32
	var lv, dS, lw, lx, cn, ys, co, ly, lz, lA, lB, lC, lD, lE, lF, lG int32
	var lH, lI, lJ, ak, lK, yt, h0, yu, fd, lL, lM, lN, yv, yw, yx, h1 int32
	var yy, dT, h2, lO, g9, yz, yA, yB, lP, yC, lQ, yD, yE, bV, lR, yF int32
	var h3, yG, fe, lS, lT, yH, yI, yJ, lU, cp, lV, lW, bh, lX, lY, lZ int32
	var l7, l8, yK, yL, bW, yM, yN, h4, h5, l9, ma, mb, mc, ff, h6, md int32
	var me, fg, mf, mg, mh, mi, mj, yO, h7, fh, mk, ml, al, mm, yP, yQ int32
	var bX, mn, yR, yS, h8, h9, mo, mp, mq, mr, fi, ms, mt, ia, aJ, mu int32
	var mv, ha, yT, yU, yV, yW, mw, mx, my, mz, mA, fj, ib, mB, mC, yX int32
	var yY, yZ, fk, mD, mE, am, mF, y0, y1, bY, y2, y3, ic, id, mG, mH int32
	var mI, mJ, fl, mK, mL, ie, aK, mM, mN, cq, y4, y5, y6, y7, mO, mP int32
	var mQ, mR, mS, y8, y9, aB, za, mT, zb, mU, zc, zd, ae, ig, mV, ih int32
	var ze, mW, mX, zf, zg, zh, zi, zj, zk, zl, zm, zn, zo, zp, hb, zq int32
	var ii, hc, mY, aL, mZ, zr, zs, zt, m0, fm, m1, m2, zu, zv, ij, ik int32
	var m3, m4, m5, m6, m7, m8, il, fn, fo, m9, na, nb, nc, hd, fp, nd int32
	var ne, f, zw, nf, zx, ng, zy, zz, dU, nh, ni, nj, zA, zB, nk, zC int32
	var nl, zD, zE, bi, zF, nm, zG, nn, zH, zI, aC, no, np, zJ, zK, zL int32
	var zM, nq, nr, ns, nt, nu, zN, nv, zO, nw, zP, zQ, cr, nx, zR, zS int32
	var zT, ny, nz, nA, zU, zV, bZ, zW, zX, im, in, nB, nC, nD, nE, fq int32
	var nF, nG, io, aM, nH, nI, ip, zY, zZ, z0, z1, nJ, nK, nL, nM, nN int32
	var nO, z2, z3, b0, z4, z5, iq, ir, nP, nQ, nR, nS, fr, nT, nU, is int32
	var dV, nV, nW, aD, nX, nY, z6, z7, nZ, n0, n1, z8, it, he, n2, l int32
	var dW, b1, iu, n3, n4, z9, n5, n6, n7, iv, b2, n8, Aa, n9, Ab, oa int32
	var Ac, Ad, cs, Ae, ob, oc, od, Af, Ag, oe, iw, of, og, oh, oi, Ah int32
	var Ai, bj, Aj, Ak, b3, Al, Am, ix, iy, oj, ok, ol, om, on, iz, fs int32
	var oo, dX, op, oq, An, Ao, iA, iB, or, os, ot, ou, ov, hf, dY, ow int32
	var Ap, ct, ox, oy, oz, oA, oB, oC, oD, oE, iC, oF, oG, oH, b4, aN int32
	var Aq, hg, oI, oJ, oK, oL, oM, bk, Ar, As, bl, At, Au, ft, Av, Aw int32
	var iD, iE, oN, oO, oP, oQ, oR, iF, oS, fu, aO, oT, oU, oV, oW, hh int32
	var Ax, Ay, Az, AA, oX, oY, oZ, o0, o1, V, AB, AC, b5, AD, AE, iG int32
	var iH, o2, o3, o4, o5, fv, o6, iI, o7, P, o8, o9, pa, AF, AG, pb int32
	var pc, hi, pd, AH, pe, iJ, pf, pg, fw, AI, AJ, AK, AL, iK, ph, pi int32
	var pj, AM, AN, AO, hj, pk, iL, pl, pm, pn, iM, fx, fy, po, pp, an int32
	var pq, pr, ps, AP, iN, cu, fz, pt, AQ, AR, b6, pu, pv, pw, px, py int32
	var W, ao, pz, pA, pB, pC, pD, AS, AT, b7, AU, AV, iO, iP, pE, pF int32
	var pG, pH, pI, fA, pJ, iQ, fB, pK, pL, AW, AX, pM, hk, pN, pO, pP int32
	var pQ, AY, AZ, b8, A0, A1, iR, iS, pR, pS, pT, pU, hl, pV, pW, dZ int32
	var A2, cv, pX, d0, pY, pZ, p0, p1, p2, p3, p4, bm, A3, p5, fC, p6 int32
	var aE, p7, A4, A5, b9, A6, A7, iT, iU, p8, p9, qa, qb, fD, qc, iV int32
	var qd, aP, qe, qf, iW, A8, A9, Ba, Bb, qg, qh, qi, qj, qk, Bc, Bd int32
	var bn, Be, ql, Bf, qm, Bg, Bh, cw, Bi, Bj, iX, iY, qn, qo, qp, qq int32
	var hm, qr, qs, d1, Bk, cx, qt, d2, qu, qv, qw, qx, qy, qz, iZ, qA int32
	var qB, qC, bo, aF, qD, qE, Bl, Bm, X, ap, bp, qF, qG, qH, Bn, qI int32
	var qJ, Bo, Bp, Bq, qK, qL, qM, Br, Bs, qN, Bt, Bu, Bv, aG, hn, qO int32
	var i0, Bw, Bx, aq, qP, i1, qQ, qR, qS, i2, qT, qU, qV, qW, i3, By int32
	var Bz, BA, qX, qY, qZ, i4, BB, i5, ho, q0, ac, q1, ag, cy, q2, q3 int32
	var q4, BC, BD, BE, i6, BF, BG, BH, q5, cz, q6, d3, q7, BI, BJ, BK int32
	var q8, q9, ra, d4, rb, BL, BM, BN, rc, rd, BO, BP, re, hp, rf, rg int32
	var fE, rh, ri, cA, Q, BQ, BR, BS, rj, BT, BU, ca, BV, BW, i7, i8 int32
	var rk, rl, rm, rn, fF, ro, i9, rp, hq, rq, rr, ja, rs, rt, BX, BY int32
	var ah, BZ, B0, B1, B2, ru, rv, rw, rx, B3, B4, cb, B5, B6, jb, jc int32
	var ry, rz, rA, rB, fG, rC, jd, rD, hr, rE, rF, rG, rH, aQ, je, jf int32
	var rI, rJ, rK, hs, jg, rL, rM, rN, rO, rP, cB, rQ, rR, d5, cC, rS int32
	var bq, br, rT, rU, rV, B7, rW, rX, B8, B9, Ca, bs, rY, bt, rZ, r0 int32
	var r1, bu, bv, Cb, r2, Cc, r3, Cd, Ce, cc, r4, r5, r6, r7, d6, r8 int32
	var Cf, Cg, Ch, r9, sa, Ci, Cj, cd, Ck, Cl, jh, ji, sb, sc, sd, se int32
	var fH, sf, sg, jj, ht, sh, si, sj, fI, sk, aR, hu, hv, hw, hx, hy int32
	var hz, hA, hB, hC, hD, k, n, o, p, s, q, r, h, t, Cm, Cn int32
	var Co, Cp, sl, sm, sn, so, fJ, jk, sp, sq, sr, fK, Cq, Cr, bw, jl int32
	var Cs, Ct, fL, Cu, Cv, jm, jn, ss, st, su, sv, sw, jo, fM, sx, aS int32
	var sy, sz, sA, sB, fN, sC, Cw, Cx, Cy, Cz, sD, sE, sF, sG, sH, CA int32
	var sI, CB, sJ, CC, CD, jp, sK, sL, sM, j, hE, CE, ad, sN, jq, sO int32
	var CF, CG, ce, CH, CI, jr, js, sP, sQ, sR, sS, sT, sU, hF, d7, CJ int32
	var cD, sV, R, sW, sX, sY, sZ, s0, s1, s2, s3, s4, CK, CL, s5, s6 int32
	var hG, s7, CM, jt, hH, s8, CN, s9, ju, ta, tb, fO, CO, CP, CQ, CR int32
	var jv, tc, td, te, CS, CT, CU, hI, tf, hJ, tg, jw, th, ti, tj, jx int32
	var tk, fP, fQ, fR, tl, tm, ai, tn, to, CV, CW, hK, d8, tp, CX, d9 int32
	var CY, fS, tq, CZ, C0, tr, ts, tt, tu, tv, tw, cf, cg, ch, C1, hL int32
	var tx, ty, tz, tA, C2, C3, hM, tB, tC, C4, tD, fT, fU, fV, tE, C5 int32
	var C6, ci, C7, C8, jy, jz, tF, tG, tH, tI, fW, tJ, jA, tK, ea, tL int32
	var tM, tN, fX, tO, tP, tQ, tR, C9, Da, cj, tS, Db, Dc, jB, jC, tT int32
	var tU, tV, tW, fY, tX, tY, jD, Y, tZ, t0, Dd, De, Df, Dg, t1, t2 int32
	var t3, Dh, Di, cE, Dj, t4, Dk, t5, Dl, Dm, cF, jE, t6, t7, t8, t9 int32
	var ua, ub, fZ, uc, ud, ue, uf, hN, jF, Dn, ug, Do, Dp, Dq, Dr, Ds int32
	var Dt, Du, Dv, Dw, Dx, Dy, hO, cG, Dz, DA, f0, uh, ui, uj, jG, DB int32
	var DC, f1, uk, ul, um, f2, un, uo, jH, jI, jJ, ar, as, at, au, av int32
	var up, uq, jK, jL, jM, ur, us, DD, DE, DF, DG, DH, ut, jN, jO, uu int32
	var uv, uw, ux, uy, uz, uA, uB, bx, uC, uD, ck, uE, uF, uG, uH, eb int32
	var uI, hP, hQ, hR, by, jP, jQ, jR, jS, ec, uJ, uK, uL, uM, uN, uO int32
	var uP, uQ, uR, uS, uT, uU, uV, uW, uX, aH, Z, aa, f3, uY, uZ, u0 int32
	var u1, u2, u3, u4, jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3, u5 int32
	var u6, u7, u8, u9, j4, j5, j6, j7, j8, j9, f4, f5, f6, f7, f8, f9 int32
	var ga, gb, va, vb, vc, vd, ve, vf, vg, vh, vi, vj, vk, vl, vm, vn int32
	var vo, vp, vq, vr, vs, vt, vu, vv, vw, vx, ka, kb, kc, kd, vy, vz int32
	var vA, vB, bz, aw, ke, vC, vD, vE, vF, vG, aT, vH, vI, vJ, vK, vL int32
	var vM, vN, vO, vP, vQ, vR, vS, vT, vU, vV, vW, vX, vY, vZ, v0, v1 int32
	var bA, v2, v3, v4, v5, v6, v7, v8, v9, wa, wb, wc, wd, we, wf, wg int32
	var wh, wi, wj, wk, wl, wm, wn, wo, wp, wq, wr, ws, wt, wu, wv, ww int32
	var wx, wy, wz, S, T, wA, wB, wC, aU, wD, wE, wF, wG, wH, wI, wJ int32
	var wK, wL, bB, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT int32
	var cU, cV, cW, kf, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6 int32
	var a7, a8, a9, ba, bb, bc, bd, wM, wN, ed, ee, ef, eg, eh, ei, ej int32
	var ek, el, em, en, eo, ep, eq, er, es, et, eu, gc, gd, ge, gf, gg int32
	var gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx int32
	var wO, wP, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da int32
	var db, dc, dd, de, df, dg, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE int32
	var eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, wQ, wR, eP, eQ, eR, eS int32
	var eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, kg int32
	var kh, ki, kj, kk, kl, km, kn, ko, kp, kq, kr, ks, kt, ku, kv, kw int32
	var kx, ky, kz, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO int32
	var bP, bQ, bR, bS, bT, cl, bU, wS, wT, wU, wV, gy, gz, gA, gB, gC int32
	var gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, cm, wW, wX, wY int32
	var wZ, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, w0, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY int32
	var gZ, g0, g1, g2, g3, g4, g5, g6, g7, dh, di, dj, dk, dl, dm, dn int32
	var do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, w1, w2, dA, hS int32
	var dB, hT, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP int32
	var w3, w4, w5, w6, w7, w8, w9, xa, xb, xc, xd, xe, xf, xg, xh, xi int32
	var xj, xk, xl, xm, xn, xo, xp, xq, xr, xs, xt, xu, xv, xw, xx, xy int32
	_, _, _, _, _, _, _ = AL, AO, Bq, Ca, CR, CU, DH
	xz = m.G0
	b = xz - 144
	m.G0 = b
	kA = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < kA {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = kA + 1
df:
	kB = m.G1
	xA = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = xA
	i = 0
	xB = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[252])))
	dQ = Fn9220(m, xB, b+112, 1)
	a = m.M
	if dQ != 0 {
		goto dg
	}
	U = 0
	u = l4
	v = b
	w = U
	x = i
	y = 841
	z = U
	A = U
	B = U
	C = U
	D = U
	E = U
	F = U
	G = U
	H = U
	I = U
	J = U
	K = U
	L = U
	N = U
	O = U
a:
	w0 = m.G1
	Fn9234(m, w0+64205, y, w0+2736)
	a = m.M
	gP = u
	gQ = v
	gR = w
	gS = x
	gT = z
	gU = A
	gV = B
	gW = C
	gX = D
	gY = E
	gZ = F
	g0 = G
	g1 = H
	g2 = I
	g3 = J
	g4 = K
	g5 = L
	g6 = N
	g7 = O
u:
	if g7 == 0 {
		dA = gP
		hS = gQ
		dB = gR
		hT = gS
		dC = gT
		dD = gU
		dE = gV
		dF = gW
		dG = gX
		dH = gY
		dI = gZ
		dJ = g0
		dK = g1
		dL = g2
		dM = g3
		dN = g4
		dO = g5
		dP = g6
		goto v
	}
	dh = gP
	di = gQ
	dj = gR
	dk = gS
	dl = gT
	dm = gU
	dn = gV
	do = gW
	dp = gX
	dq = gY
	dr = gZ
	ds = g0
	dt = g1
	du = g2
	dv = g3
	dw = g4
	dx = g5
	dy = g6
	dz = g7
l:
	w1 = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < w1 {
		dA = dh
		hS = di
		dB = dj
		hT = dk
		dC = dl
		dD = dm
		dE = dn
		dF = do
		dG = dp
		dH = dq
		dI = dr
		dJ = ds
		dK = dt
		dL = du
		dM = dv
		dN = dw
		dO = dx
		dP = dy
		goto v
	}
	w2 = w1 + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = w2
	if w2 != 0 {
		dA = dh
		hS = di
		dB = dj
		hT = dk
		dC = dl
		dD = dm
		dE = dn
		dF = do
		dG = dp
		dH = dq
		dI = dr
		dJ = ds
		dK = dt
		dL = du
		dM = dv
		dN = dw
		dO = dx
		dP = dy
		goto v
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
	dA = dh
	hS = di
	dB = dj
	hT = dk
	dC = dl
	dD = dm
	dE = dn
	dF = do
	dG = dp
	dH = dq
	dI = dr
	dJ = ds
	dK = dt
	dL = du
	dM = dv
	dN = dw
	dO = dx
	dP = dy
v:
	if dP == 0 {
		goto w
	}
	w3 = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < w3 {
		goto w
	}
	w4 = w3 + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = w4
	if w4 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
w:
	if dO == 0 {
		goto x
	}
	w5 = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < w5 {
		goto x
	}
	w6 = w5 + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = w6
	if w6 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
x:
	if dN == 0 {
		goto y
	}
	w7 = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < w7 {
		goto y
	}
	w8 = w7 + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = w8
	if w8 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
y:
	if dM == 0 {
		goto z
	}
	w9 = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < w9 {
		goto z
	}
	xa = w9 + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = xa
	if xa != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
z:
	if dL == 0 {
		goto A
	}
	xb = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < xb {
		goto A
	}
	xc = xb + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = xc
	if xc != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
A:
	if dK == 0 {
		goto B
	}
	xd = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < xd {
		goto B
	}
	xe = xd + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = xe
	if xe != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
B:
	if dJ == 0 {
		goto C
	}
	xf = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < xf {
		goto C
	}
	xg = xf + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = xg
	if xg != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
C:
	if dI == 0 {
		goto D
	}
	xh = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < xh {
		goto D
	}
	xi = xh + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = xi
	if xi != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
D:
	if dH == 0 {
		goto E
	}
	xj = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < xj {
		goto E
	}
	xk = xj + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = xk
	if xk != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
E:
	if dG == 0 {
		goto F
	}
	xl = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < xl {
		goto F
	}
	xm = xl + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = xm
	if xm != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
F:
	if dF == 0 {
		goto G
	}
	xn = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < xn {
		goto G
	}
	xo = xn + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = xo
	if xo != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
G:
	if dB == 0 {
		goto H
	}
	xp = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < xp {
		goto H
	}
	xq = xp + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = xq
	if xq != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
H:
	if dE == 0 {
		goto I
	}
	xr = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < xr {
		goto I
	}
	xs = xr + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = xs
	if xs != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
I:
	if dD == 0 {
		goto J
	}
	xt = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < xt {
		goto J
	}
	xu = xt + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = xu
	if xu != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
J:
	if dC == 0 {
		goto K
	}
	xv = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < xv {
		goto K
	}
	xw = xv + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = xw
	if xw != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
K:
	if dA == 0 {
		goto L
	}
	xx = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < xx {
		goto L
	}
	xy = xx + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = xy
	if xy != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
L:
	m.G0 = hS + 144
	return hT
dg:
	xC = m.G1
	xD = *(*int32)(unsafe.Add(a, uint32(xC)+uint32(_consts[251])))
	g = Fn9221(m, dQ, xD)
	a = m.M
	if g != 0 {
		goto dh
	}
	g8 = 0
	vW = dQ
	vX = 841
	vY = g8
	vZ = g8
	v0 = g8
	v1 = g8
di:
	bA = 0
	v2 = l4
	v3 = vW
	v4 = vX
	v5 = bA
	v6 = bA
	v7 = bA
	v8 = bA
	v9 = bA
	wa = bA
	wb = bA
	wc = bA
	wd = bA
	we = vY
	wf = vZ
	wg = v0
	wh = v1
dj:
	wi = v2
	wj = v3
	wk = v4
	wl = v5
	wm = 0
	wn = v6
	wo = v7
	wp = v8
	wq = v9
	wr = wa
	ws = wb
	wt = wc
	wu = wd
	wv = we
	ww = wf
	wx = wg
	wy = wh
dk:
	wz = 0
	aV = wi
	aW = wj
	aX = wk
	aY = wl
	aZ = wm
	a0 = wz
	a1 = wn
	a2 = wo
	a3 = wp
	a4 = wq
	a5 = wr
	a6 = ws
	a7 = wt
	a8 = wu
	a9 = wv
	ba = ww
	bb = wx
	bc = wy
	bd = wz
f:
	wM = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < wM {
		ed = aV
		ee = aX
		ef = aY
		eg = aZ
		eh = a0
		ei = a1
		ej = a2
		ek = a3
		el = a4
		em = a5
		en = a6
		eo = a7
		ep = a8
		eq = a9
		er = ba
		es = bb
		et = bc
		eu = bd
		goto m
	}
	wN = wM + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = wN
	if wN != 0 {
		ed = aV
		ee = aX
		ef = aY
		eg = aZ
		eh = a0
		ei = a1
		ej = a2
		ek = a3
		el = a4
		em = a5
		en = a6
		eo = a7
		ep = a8
		eq = a9
		er = ba
		es = bb
		et = bc
		eu = bd
		goto m
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	ed = aV
	ee = aX
	ef = aY
	eg = aZ
	eh = a0
	ei = a1
	ej = a2
	ek = a3
	el = a4
	em = a5
	en = a6
	eo = a7
	ep = a8
	eq = a9
	er = ba
	es = bb
	et = bc
	eu = bd
m:
	if eg == 0 {
		cX = ed
		cY = b
		cZ = i
		c0 = ee
		c1 = ef
		c2 = eh
		c3 = ei
		c4 = ej
		c5 = ek
		c6 = el
		c7 = em
		c8 = en
		c9 = eo
		da = ep
		db = eq
		dc = er
		dd = es
		de = g
		df = et
		dg = eu
		goto i
	}
	gc = ed
	gd = b
	ge = i
	gf = ee
	gg = ef
	gh = eg
	gi = eh
	gj = ei
	gk = ej
	gl = ek
	gm = el
	gn = em
	gp = en
	gq = eo
	gr = ep
	gs = eq
	gt = er
	gu = es
	gv = g
	gw = et
	gx = eu
aj:
	wO = *(*int32)(unsafe.Add(a, uint32(gh)))
	if 1073741823 < wO {
		cX = gc
		cY = gd
		cZ = ge
		c0 = gf
		c1 = gg
		c2 = gi
		c3 = gj
		c4 = gk
		c5 = gl
		c6 = gm
		c7 = gn
		c8 = gp
		c9 = gq
		da = gr
		db = gs
		dc = gt
		dd = gu
		de = gv
		df = gw
		dg = gx
		goto i
	}
	wP = wO + -1
	*(*int32)(unsafe.Add(a, uint32(gh))) = wP
	if wP != 0 {
		cX = gc
		cY = gd
		cZ = ge
		c0 = gf
		c1 = gg
		c2 = gi
		c3 = gj
		c4 = gk
		c5 = gl
		c6 = gm
		c7 = gn
		c8 = gp
		c9 = gq
		da = gr
		db = gs
		dc = gt
		dd = gu
		de = gv
		df = gw
		dg = gx
		goto i
	}
	m.Env.X_Py_Dealloc(m, gh)
	a = m.M
	cX = gc
	cY = gd
	cZ = ge
	c0 = gf
	c1 = gg
	c2 = gi
	c3 = gj
	c4 = gk
	c5 = gl
	c6 = gm
	c7 = gn
	c8 = gp
	c9 = gq
	da = gr
	db = gs
	dc = gt
	dd = gu
	de = gv
	df = gw
	dg = gx
i:
	if c2 == 0 {
		eP = cX
		eQ = cY
		eR = cZ
		eS = c0
		eT = c1
		eU = c3
		eV = c4
		eW = c5
		eX = c6
		eY = c7
		eZ = c8
		e0 = c9
		e1 = da
		e2 = db
		e3 = dc
		e4 = dd
		e5 = de
		e6 = df
		e7 = dg
		goto n
	}
	ev = cX
	ew = cY
	ex = cZ
	ey = c0
	ez = c1
	eA = c2
	eB = c3
	eC = c4
	eD = c5
	eE = c6
	eF = c7
	eG = c8
	eH = c9
	eI = da
	eJ = db
	eK = dc
	eL = dd
	eM = de
	eN = df
	eO = dg
M:
	wQ = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < wQ {
		eP = ev
		eQ = ew
		eR = ex
		eS = ey
		eT = ez
		eU = eB
		eV = eC
		eW = eD
		eX = eE
		eY = eF
		eZ = eG
		e0 = eH
		e1 = eI
		e2 = eJ
		e3 = eK
		e4 = eL
		e5 = eM
		e6 = eN
		e7 = eO
		goto n
	}
	wR = wQ + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = wR
	if wR != 0 {
		eP = ev
		eQ = ew
		eR = ex
		eS = ey
		eT = ez
		eU = eB
		eV = eC
		eW = eD
		eX = eE
		eY = eF
		eZ = eG
		e0 = eH
		e1 = eI
		e2 = eJ
		e3 = eK
		e4 = eL
		e5 = eM
		e6 = eN
		e7 = eO
		goto n
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
	eP = ev
	eQ = ew
	eR = ex
	eS = ey
	eT = ez
	eU = eB
	eV = eC
	eW = eD
	eX = eE
	eY = eF
	eZ = eG
	e0 = eH
	e1 = eI
	e2 = eJ
	e3 = eK
	e4 = eL
	e5 = eM
	e6 = eN
	e7 = eO
n:
	if e6 != 0 {
		goto dl
	}
	gy = eY
	gz = eP
	gA = eQ
	gB = eR
	gC = eS
	gD = eT
	gE = eU
	gF = eV
	gG = eW
	gH = eX
	gI = eZ
	gJ = e0
	gK = e1
	gL = e2
	gM = e3
	gN = e4
	gO = e5
	cm = e7
o:
	wW = 0
	if cm == wW {
		goto N
	}
	wX = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < wX {
		goto N
	}
	wY = wX + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = wY
	if wY != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
N:
	wZ = 0
	u = gz
	v = gA
	w = wZ
	x = gB
	y = gC
	z = gD
	A = wW
	B = wZ
	C = gE
	D = gF
	E = gG
	F = gH
	G = gy
	H = gI
	I = gJ
	J = gK
	K = gL
	L = gM
	N = gN
	O = gO
	goto a
g:
	wS = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < wS {
		goto ak
	}
	wT = wS + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = wT
	if wT != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
ak:
	if bF == 0 {
		gy = bC
		gz = bD
		gA = bE
		gB = bG
		gC = bH
		gD = bI
		gE = bJ
		gF = bK
		gG = bL
		gH = bM
		gI = bN
		gJ = bO
		gK = bP
		gL = bQ
		gM = bR
		gN = bS
		gO = bT
		cm = bU
		goto o
	}
	wU = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < wU {
		gy = bC
		gz = bD
		gA = bE
		gB = bG
		gC = bH
		gD = bI
		gE = bJ
		gF = bK
		gG = bL
		gH = bM
		gI = bN
		gJ = bO
		gK = bP
		gL = bQ
		gM = bR
		gN = bS
		gO = bT
		cm = bU
		goto o
	}
	wV = wU + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = wV
	if wV != 0 {
		gy = bC
		gz = bD
		gA = bE
		gB = bG
		gC = bH
		gD = bI
		gE = bJ
		gF = bK
		gG = bL
		gH = bM
		gI = bN
		gJ = bO
		gK = bP
		gL = bQ
		gM = bR
		gN = bS
		gO = bT
		cm = bU
		goto o
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
	gy = bC
	gz = bD
	gA = bE
	gB = bG
	gC = bH
	gD = bI
	gE = bJ
	gF = bK
	gG = bL
	gH = bM
	gI = bN
	gJ = bO
	gK = bP
	gL = bQ
	gM = bR
	gN = bS
	gO = bT
	cm = bU
	goto o
O:
	bC = kq
	bD = kg
	bE = kh
	bF = ki
	bG = kj
	bH = kk
	bI = kl
	bJ = km
	bK = kn
	bL = ko
	bM = kp
	bN = kr
	bO = ks
	bP = kt
	bQ = ku
	bR = kv
	bS = kw
	bT = kx
	cl = ky
	bU = kz
	goto g
h:
	kf = 0
	if cI == kf {
		ed = cH
		ee = cJ
		ef = kf
		eg = cK
		eh = cL
		ei = cM
		ej = cN
		ek = cO
		el = cP
		em = cQ
		en = cR
		eo = cS
		ep = cT
		eq = cU
		er = e
		es = d
		et = cV
		eu = cW
		goto m
	}
	aV = cH
	aW = cI
	aX = cJ
	aY = kf
	aZ = cK
	a0 = cL
	a1 = cM
	a2 = cN
	a3 = cO
	a4 = cP
	a5 = cQ
	a6 = cR
	a7 = cS
	a8 = cT
	a9 = cU
	ba = e
	bb = d
	bc = cV
	bd = cW
	goto f
al:
	bB = 0
	cH = l4
	cI = wH
	cJ = wI
	cK = bB
	cL = wJ
	cM = bB
	cN = bB
	cO = bB
	cP = bB
	cQ = bB
	cR = bB
	cS = bB
	cT = bB
	cU = c
	cV = wK
	cW = wL
	goto h
am:
	wG = 0
	wH = wD
	wI = wE
	wJ = wG
	wK = wF
	wL = wG
	goto al
an:
	aU = 0
	u = l4
	v = b
	w = aU
	x = i
	y = wA
	z = wB
	A = wC
	B = aU
	C = aU
	D = aU
	E = aU
	F = aU
	G = aU
	H = aU
	I = aU
	J = aU
	K = c
	L = e
	N = d
	O = g
	goto a
b:
	wA = S
	wB = T
	wC = 0
	goto an
dh:
	e8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < e8 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = e8 + 1
	if e8 == 1073741823 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = e8
	if e8 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
P:
	kC = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < kC {
		goto ao
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = kD
	if kD != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
ao:
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		ab = 0
		u = l4
		v = b
		w = ab
		x = i
		y = 843
		z = ab
		A = ab
		B = ab
		C = ab
		D = ab
		E = ab
		F = ab
		G = ab
		H = ab
		I = ab
		J = ab
		K = ab
		L = ab
		N = ab
		O = g
		goto a
	}
	ax = 0
	e = m.Env.PySet_New(m, ax)
	a = m.M
	if e == 0 {
		af = 0
		u = l4
		v = b
		w = af
		x = i
		y = 844
		z = ax
		A = af
		B = af
		C = af
		D = af
		E = af
		F = af
		G = af
		H = af
		I = af
		J = af
		K = af
		L = af
		N = d
		O = g
		goto a
	}
	xE = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(xE)+uint32(_consts[253])))
	xF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kF = *(*int32)(unsafe.Add(a, uint32(xF)+72))
	if kF == 0 {
		goto dm
	}
	xG = m.T0[kF].(func(*base.Module, int32, int32) int32)(m, l0, kE)
	a = m.M
	c = xG
dn:
	if c != 0 {
		goto do
	}
	aj = 0
	u = l4
	v = b
	w = aj
	x = i
	y = 845
	z = ax
	A = aj
	B = aj
	C = aj
	D = aj
	E = aj
	F = aj
	G = aj
	H = aj
	I = aj
	J = aj
	K = aj
	L = e
	N = d
	O = g
	goto a
dm:
	xH = m.Env.PyObject_GetAttr(m, l0, kE)
	a = m.M
	c = xH
	goto dn
do:
	xI = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(xI)+uint32(_consts[254])))
	xJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kH = *(*int32)(unsafe.Add(a, uint32(xJ)+72))
	if kH == 0 {
		goto dp
	}
	xK = m.T0[kH].(func(*base.Module, int32, int32) int32)(m, l0, kG)
	a = m.M
	ay = xK
dq:
	if ay != 0 {
		goto dr
	}
	S = 849
	T = ax
	goto b
dp:
	xL = m.Env.PyObject_GetAttr(m, l0, kG)
	a = m.M
	ay = xL
	goto dq
dr:
	xM = m.G12
	if ay == xM {
		goto ap
	}
	xN = m.G11
	if ay == xN {
		goto ap
	}
	xO = m.G5
	if ay != xO {
		goto ds
	}
ap:
	xP = m.G12
	kK = base.B2i32(ay == xP)
dt:
	kL = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < kL {
		goto aq
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = kM
	if kM != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aq:
	if kK == 0 {
		goto ar
	}
	xQ = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(xQ)+uint32(_consts[255])))
	xR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kO = *(*int32)(unsafe.Add(a, uint32(xR)+72))
	if kO == 0 {
		goto du
	}
	xS = m.T0[kO].(func(*base.Module, int32, int32) int32)(m, l0, kN)
	a = m.M
	az = xS
dv:
	e9 = 850
	if az == 0 {
		S = e9
		T = ax
		goto b
	}
	xU = m.G12
	if az == xU {
		goto as
	}
	xV = m.G11
	if az == xV {
		goto as
	}
	xW = m.G5
	if az != xW {
		goto dw
	}
as:
	xX = m.G12
	kR = base.B2i32(az == xX)
dx:
	kS = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < kS {
		goto at
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = kT
	if kT != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
at:
	if kR == 0 {
		goto au
	}
	xY = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(xY)+uint32(_consts[255])))
	xZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kV = *(*int32)(unsafe.Add(a, uint32(xZ)+72))
	if kV == 0 {
		goto dy
	}
	x0 = m.T0[kV].(func(*base.Module, int32, int32) int32)(m, l0, kU)
	a = m.M
	be = x0
dz:
	if be == 0 {
		S = e9
		T = ax
		goto b
	}
	x2 = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(x2)+uint32(_consts[256])))
	x3 = *(*int32)(unsafe.Add(a, uint32(be)+4))
	kX = *(*int32)(unsafe.Add(a, uint32(x3)+72))
	if kX == 0 {
		goto dA
	}
	x4 = m.T0[kX].(func(*base.Module, int32, int32) int32)(m, be, kW)
	a = m.M
	aA = x4
dB:
	if aA != 0 {
		goto dC
	}
	vU = be
	vV = 850
dD:
	vW = vU
	vX = vV
	vY = c
	vZ = e
	v0 = d
	v1 = 0
	goto di
ds:
	kI = 0
	kJ = m.Env.PyObject_IsTrue(m, ay)
	a = m.M
	if kI <= kJ {
		kK = kJ
		goto dt
	}
	wD = ay
	wE = 849
	wF = kI
	goto am
av:
	ed = l4
	ee = vH
	ef = vI
	eg = vJ
	eh = vK
	ei = vL
	ej = vM
	ek = vN
	el = vO
	em = vP
	en = vQ
	eo = vR
	ep = vS
	eq = c
	er = e
	es = d
	et = vT
	eu = 0
	goto m
aw:
	aT = 0
	vH = vE
	vI = aT
	vJ = vF
	vK = aT
	vL = aT
	vM = aT
	vN = aT
	vO = aT
	vP = aT
	vQ = aT
	vR = aT
	vS = aT
	vT = vG
	goto av
ax:
	vE = 850
	vF = vC
	vG = vD
	goto aw
Q:
	S = ke
	T = 0
	goto b
ay:
	S = 852
	T = ax
	goto b
ar:
	lK = m.G1
	yt = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[257])))
	h0 = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[258])))
	yu = *(*int32)(unsafe.Add(a, uint32(h0)+12))
	fd = m.Env.X_PyDict_GetItem_KnownHash(m, yt, h0, yu)
	a = m.M
	if fd == 0 {
		goto dE
	}
	lL = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < lL {
		g9 = fd
		goto R
	}
	lM = lL + 1
	*(*int32)(unsafe.Add(a, uint32(fd))) = lM
	dT = fd
	h2 = lM
dF:
	if 1073741823 < h2 {
		g9 = dT
		goto R
	}
	lO = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = lO
	if lO != 0 {
		g9 = dT
		goto R
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
	g9 = dT
R:
	yz = m.G1
	if c == g9 {
		goto p
	}
	yA = *(*int32)(unsafe.Add(a, uint32(yz)+uint32(_consts[259])))
	if c == yA {
		goto p
	}
	yB = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(yB)+uint32(_consts[260])))
	yC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lQ = *(*int32)(unsafe.Add(a, uint32(yC)+72))
	if lQ == 0 {
		goto dG
	}
	yD = m.T0[lQ].(func(*base.Module, int32, int32) int32)(m, c, lP)
	a = m.M
	bV = yD
dH:
	if bV == 0 {
		goto S
	}
	lR = m.G1
	yF = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[257])))
	h3 = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[261])))
	yG = *(*int32)(unsafe.Add(a, uint32(h3)+12))
	fe = m.Env.X_PyDict_GetItem_KnownHash(m, yF, h3, yG)
	a = m.M
	if fe == 0 {
		goto dI
	}
	lS = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < lS {
		cp = fe
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(fe))) = lS + 1
	cp = fe
az:
	lV = 0
	lW = Fn9404(m, bV, cp)
	a = m.M
	if lV <= lW {
		goto dJ
	}
	bh = 0
	wi = l4
	wj = cp
	wk = 861
	wl = bh
	wm = bV
	wn = bh
	wo = bh
	wp = bh
	wq = bh
	wr = bh
	ws = bh
	wt = bh
	wu = bh
	wv = c
	ww = e
	wx = d
	wy = lV
	goto dk
du:
	xT = m.Env.PyObject_GetAttr(m, l0, kN)
	a = m.M
	az = xT
	goto dv
dw:
	kP = 0
	kQ = m.Env.PyObject_IsTrue(m, az)
	a = m.M
	if kP <= kQ {
		kR = kQ
		goto dx
	}
	wD = az
	wE = 850
	wF = kP
	goto am
aA:
	lo = m.G1
	yl = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[257])))
	hX = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[262])))
	ym = *(*int32)(unsafe.Add(a, uint32(hX)+12))
	fc = m.Env.X_PyDict_GetItem_KnownHash(m, yl, hX, ym)
	a = m.M
	if fc == 0 {
		goto dK
	}
	lp = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < lp {
		bg = fc
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(fc))) = lp + 1
	bg = fc
aB:
	yq = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	yr = m.G22
	if yq == yr {
		goto dL
	}
	dS = bg
	lw = -2147483647
	lx = b + 112 | 4
	cn = 0
dM:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cn
	ys = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(ys)+uint32(_consts[263])))
	if co == 0 {
		lH = dS
		lI = cn
		goto dN
	}
	ly = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < ly {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = ly + 1
dO:
	lz = m.Env.PyObject_Vectorcall(m, dS, lx, lw, co)
	a = m.M
	if cn == 0 {
		goto T
	}
	lA = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < lA {
		goto T
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = lB
	if lB != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
T:
	lC = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < lC {
		goto aC
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = lD
	if lD != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
aC:
	lE = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < lE {
		goto aD
	}
	lF = lE + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = lF
	if lF != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
aD:
	if lz != 0 {
		goto dP
	}
	lG = 0
	lH = lG
	lI = lG
dN:
	lJ = 0
	wH = lH
	wI = 852
	wJ = lI
	wK = lJ
	wL = lJ
	goto al
au:
	k5 = m.G1
	ya = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[257])))
	hU = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[264])))
	yb = *(*int32)(unsafe.Add(a, uint32(hU)+12))
	fa = m.Env.X_PyDict_GetItem_KnownHash(m, ya, hU, yb)
	a = m.M
	if fa == 0 {
		goto dQ
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < k6 {
		bf = fa
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(fa))) = k6 + 1
	bf = fa
aE:
	yf = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	yg = m.G22
	if yf == yg {
		goto dR
	}
	fb = bf
	ld = b + 116
	dR = 0
	le = -2147483646
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dR
	aI = Fn9244(m, fb, ld, le)
	a = m.M
	if dR == 0 {
		goto U
	}
	lf = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < lf {
		goto U
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = lg
	if lg != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
U:
	lh = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < lh {
		goto aF
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(fb))) = li
	if li != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, fb)
	a = m.M
aF:
	if aI == 0 {
		ke = e9
		goto Q
	}
	yh = m.G12
	if aI == yh {
		goto aG
	}
	yi = m.G11
	if aI == yi {
		goto aG
	}
	yj = m.G5
	if aI != yj {
		goto dT
	}
aG:
	yk = m.G12
	ll = base.B2i32(aI == yk)
dU:
	lm = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < lm {
		goto aH
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ln
	if ln != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aH:
	if ll != 0 {
		goto ar
	}
	goto aA
dy:
	x1 = m.Env.PyObject_GetAttr(m, l0, kU)
	a = m.M
	be = x1
	goto dz
dA:
	x5 = m.Env.PyObject_GetAttr(m, be, kW)
	a = m.M
	aA = x5
	goto dB
dC:
	kY = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < kY {
		goto aI
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = kZ
	if kZ != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aI:
	x6 = m.G12
	if aA == x6 {
		goto aJ
	}
	x7 = m.G11
	if aA == x7 {
		goto aJ
	}
	x8 = m.G5
	if aA != x8 {
		goto dV
	}
aJ:
	x9 = m.G12
	k2 = base.B2i32(aA == x9)
dW:
	k3 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < k3 {
		goto aK
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = k4
	if k4 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aK:
	if k2 != 0 {
		goto aA
	}
	goto au
dV:
	k0 = 0
	k1 = m.Env.PyObject_IsTrue(m, aA)
	a = m.M
	if k1 < k0 {
		vC = aA
		vD = k0
		goto ax
	}
	k2 = k1
	goto dW
dQ:
	k7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k7 == 0 {
		goto dX
	}
	yc = m.G17
	yd = *(*int32)(unsafe.Add(a, uint32(yc)))
	ye = m.Env.PyErr_GivenExceptionMatches(m, k7, yd)
	a = m.M
	if ye == 0 {
		S = e9
		T = ax
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dX:
	k8 = Fn9237(m, hU)
	a = m.M
	if k8 == 0 {
		S = e9
		T = ax
		goto b
	}
	bf = k8
	goto aE
dR:
	hV = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	hW = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	k9 = *(*int32)(unsafe.Add(a, uint32(hW)))
	if 1073741823 < k9 {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(hW))) = k9 + 1
dY:
	la = *(*int32)(unsafe.Add(a, uint32(hV)))
	if 1073741823 < la {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(hV))) = la + 1
dZ:
	lb = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < lb {
		goto aL
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = lc
	if lc != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aL:
	fb = hV
	ld = b + 112
	dR = hW
	le = 3
	goto dS
dT:
	lj = 0
	lk = m.Env.PyObject_IsTrue(m, aI)
	a = m.M
	if lk < lj {
		vC = aI
		vD = lj
		goto ax
	}
	ll = lk
	goto dU
dK:
	lq = m.Env.PyErr_Occurred(m)
	a = m.M
	if lq == 0 {
		goto d0
	}
	yn = m.G17
	yo = *(*int32)(unsafe.Add(a, uint32(yn)))
	yp = m.Env.PyErr_GivenExceptionMatches(m, lq, yo)
	a = m.M
	if yp == 0 {
		goto ay
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d0:
	lr = Fn9237(m, hX)
	a = m.M
	if lr == 0 {
		goto ay
	}
	bg = lr
	goto aB
dL:
	hY = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	hZ = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	ls = *(*int32)(unsafe.Add(a, uint32(hZ)))
	if 1073741823 < ls {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(hZ))) = ls + 1
d1:
	lt = *(*int32)(unsafe.Add(a, uint32(hY)))
	if 1073741823 < lt {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(hY))) = lt + 1
d2:
	lu = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < lu {
		goto aM
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = lv
	if lv != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
aM:
	dS = hY
	lw = 2
	lx = b + 112
	cn = hZ
	goto dM
dP:
	ak = 0
	dh = l4
	di = b
	dj = ak
	dk = lz
	dl = ak
	dm = ak
	dn = ak
	do = ak
	dp = ak
	dq = ak
	dr = ak
	ds = ak
	dt = ak
	du = ak
	dv = ak
	dw = c
	dx = e
	dy = d
	dz = g
	goto l
S:
	S = 861
	T = ax
	goto b
dE:
	lN = m.Env.PyErr_Occurred(m)
	a = m.M
	if lN == 0 {
		goto d3
	}
	yv = m.G17
	yw = *(*int32)(unsafe.Add(a, uint32(yv)))
	yx = m.Env.PyErr_GivenExceptionMatches(m, lN, yw)
	a = m.M
	if yx == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d3:
	h1 = Fn9237(m, h0)
	a = m.M
	if h1 == 0 {
		goto S
	}
	yy = *(*int32)(unsafe.Add(a, uint32(h1)))
	dT = h1
	h2 = yy
	goto dF
aN:
	aw = 0
	gc = l4
	gd = b
	ge = i
	gf = 861
	gg = aw
	gh = bV
	gi = aw
	gj = aw
	gk = aw
	gl = aw
	gm = aw
	gn = aw
	gp = aw
	gq = aw
	gr = aw
	gs = c
	gt = e
	gu = d
	gv = g
	gw = aw
	gx = aw
	goto aj
d4:
	yR = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	yS = m.G22
	if yR == yS {
		goto d5
	}
	fi = bX
	ms = -2147483647
	mt = b + 116
	ia = 0
d6:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ia
	aJ = Fn9244(m, fi, mt, ms)
	a = m.M
	Fn9202(m, ia)
	a = m.M
	mu = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < mu {
		goto aO
	}
	mv = mu + -1
	*(*int32)(unsafe.Add(a, uint32(fi))) = mv
	if mv != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, fi)
	a = m.M
aO:
	ha = 0
	if aJ == ha {
		S = mm
		T = ha
		goto b
	}
	yT = m.G12
	if aJ == yT {
		goto aP
	}
	yU = m.G11
	if aJ == yU {
		goto aP
	}
	yV = m.G5
	if aJ != yV {
		goto d7
	}
aP:
	yW = m.G12
	my = base.B2i32(aJ == yW)
d8:
	mz = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < mz {
		goto aQ
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = mA
	if mA != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aQ:
	if my == 0 {
		goto d9
	}
	fj = m.Env.PyDict_New(m)
	a = m.M
	if fj != 0 {
		goto ea
	}
	S = 864
	T = ha
	goto b
aR:
	wA = mn
	wB = 0
	wC = mh
	goto an
eb:
	mm = 863
	yP = m.G1
	yQ = *(*int32)(unsafe.Add(a, uint32(yP)+uint32(_consts[265])))
	bX = Fn9222(m, yQ)
	a = m.M
	if bX != 0 {
		goto d4
	}
	mn = mm
	goto aR
p:
	h7 = m.Env.PyDict_New(m)
	a = m.M
	if h7 != 0 {
		goto ec
	}
	S = 862
	T = ax
	goto b
dG:
	yE = m.Env.PyObject_GetAttr(m, c, lP)
	a = m.M
	bV = yE
	goto dH
dI:
	lT = m.Env.PyErr_Occurred(m)
	a = m.M
	if lT == 0 {
		goto ed
	}
	yH = m.G17
	yI = *(*int32)(unsafe.Add(a, uint32(yH)))
	yJ = m.Env.PyErr_GivenExceptionMatches(m, lT, yI)
	a = m.M
	if yJ == 0 {
		goto aN
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ed:
	lU = Fn9237(m, h3)
	a = m.M
	if lU == 0 {
		goto aN
	}
	cp = lU
	goto az
dJ:
	lX = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < lX {
		goto aS
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = lY
	if lY != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
aS:
	lZ = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < lZ {
		goto aT
	}
	l7 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = l7
	if l7 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
aT:
	if lW != 0 {
		goto p
	}
	l8 = 861
	yK = m.G1
	yL = *(*int32)(unsafe.Add(a, uint32(yK)+uint32(_consts[266])))
	bW = Fn9222(m, yL)
	a = m.M
	if bW == 0 {
		ke = l8
		goto Q
	}
	yM = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	yN = m.G22
	if yM == yN {
		goto ee
	}
	ff = bW
	h6 = 0
	md = b + 116
	me = -2147483647
ef:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = h6
	fg = Fn9244(m, ff, md, me)
	a = m.M
	Fn9202(m, h6)
	a = m.M
	mf = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < mf {
		goto aU
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(ff))) = mg
	if mg != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ff)
	a = m.M
aU:
	mh = 0
	if fg == mh {
		mn = l8
		goto aR
	}
	mi = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < mi {
		goto aV
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(fg))) = mj
	if mj != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, fg)
	a = m.M
aV:
	yO = m.G8
	if fg != yO {
		goto eb
	}
	goto p
ee:
	h4 = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	h5 = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	l9 = *(*int32)(unsafe.Add(a, uint32(h5)))
	if 1073741823 < l9 {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(h5))) = l9 + 1
eg:
	ma = *(*int32)(unsafe.Add(a, uint32(h4)))
	if 1073741823 < ma {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(h4))) = ma + 1
eh:
	mb = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < mb {
		goto aW
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = mc
	if mc != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
aW:
	ff = h4
	h6 = h5
	md = b + 112
	me = 2
	goto ef
ec:
	fh = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if fh == 0 {
		vU = h7
		vV = 862
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(fh)+16)) = h7
	mk = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < mk {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = mk + 1
ei:
	*(*int32)(unsafe.Add(a, uint32(fh)+20)) = d
	ml = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ml {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ml + 1
ej:
	*(*int32)(unsafe.Add(a, uint32(fh)+24)) = e
	al = 0
	dh = l4
	di = b
	dj = al
	dk = fh
	dl = al
	dm = al
	dn = al
	do = al
	dp = al
	dq = al
	dr = al
	ds = al
	dt = al
	du = al
	dv = al
	dw = c
	dx = e
	dy = d
	dz = g
	goto l
d5:
	h8 = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	h9 = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	mo = *(*int32)(unsafe.Add(a, uint32(h9)))
	if 1073741823 < mo {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(h9))) = mo + 1
ek:
	mp = *(*int32)(unsafe.Add(a, uint32(h8)))
	if 1073741823 < mp {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(h8))) = mp + 1
el:
	mq = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < mq {
		goto aX
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = mr
	if mr != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
aX:
	fi = h8
	ms = 2
	mt = b + 112
	ia = h9
	goto d6
aY:
	bz = 0
	bC = bz
	bD = l4
	bE = b
	bF = vy
	bG = i
	bH = vz
	bI = bz
	bJ = bz
	bK = bz
	bL = bz
	bM = bz
	bN = bz
	bO = bz
	bP = bz
	bQ = c
	bR = e
	bS = d
	bT = g
	cl = vA
	bU = vB
	goto g
V:
	vy = 0
	vz = kb
	vA = kc
	vB = kd
	goto aY
aZ:
	ka = 0
	ev = vm
	ew = b
	ex = i
	ey = vn
	ez = ka
	eA = vo
	eB = ka
	eC = vp
	eD = vq
	eE = vr
	eF = vs
	eG = vt
	eH = vu
	eI = vv
	eJ = vw
	eK = e
	eL = d
	eM = g
	eN = vx
	eO = ka
	goto M
a0:
	vl = 0
	vm = vb
	vn = vc
	vo = vd
	vp = vl
	vq = vl
	vr = ve
	vs = vf
	vt = vg
	vu = vh
	vv = vi
	vw = vj
	vx = vk
	goto aZ
j:
	va = 0
	vb = f4
	vc = f5
	vd = f6
	ve = va
	vf = va
	vg = f7
	vh = f8
	vi = f9
	vj = ga
	vk = gb
	goto a0
W:
	f4 = l4
	f5 = j4
	f6 = j5
	f7 = 0
	f8 = j6
	f9 = j7
	ga = j8
	gb = j9
	goto j
a1:
	j4 = u6
	j5 = u7
	j6 = 0
	j7 = u8
	j8 = c
	j9 = u9
	goto W
X:
	u5 = 0
	u = l4
	v = b
	w = jU
	x = i
	y = jV
	z = jW
	A = jX
	B = jY
	C = jZ
	D = j0
	E = j1
	F = j2
	G = j3
	H = u5
	I = u5
	J = f
	K = c
	L = e
	N = d
	O = g
	goto a
a2:
	jT = 0
	jU = uY
	jV = uZ
	jW = u0
	jX = u1
	jY = u2
	jZ = u3
	j0 = u4
	j1 = jT
	j2 = jT
	j3 = jT
	goto X
c:
	f3 = 0
	uY = f3
	uZ = Z
	u0 = aa
	u1 = f3
	u2 = f3
	u3 = f3
	u4 = f3
	goto a2
a3:
	aH = 0
	gc = l4
	gd = b
	ge = i
	gf = uW
	gg = aH
	gh = uX
	gi = aH
	gj = aH
	gk = aH
	gl = aH
	gm = aH
	gn = aH
	gp = aH
	gq = aH
	gr = f
	gs = c
	gt = e
	gu = d
	gv = g
	gw = aH
	gx = aH
	goto aj
a4:
	uV = 0
	eP = uJ
	eQ = b
	eR = i
	eS = uK
	eT = uV
	eU = uL
	eV = uM
	eW = uN
	eX = uO
	eY = uP
	eZ = uQ
	e0 = uR
	e1 = uS
	e2 = uT
	e3 = e
	e4 = d
	e5 = g
	e6 = uU
	e7 = uV
	goto n
Y:
	ec = 0
	uJ = l4
	uK = jP
	uL = ec
	uM = ec
	uN = ec
	uO = ec
	uP = ec
	uQ = ec
	uR = jQ
	uS = jR
	uT = c
	uU = jS
	goto a4
d7:
	mw = 0
	mx = m.Env.PyObject_IsTrue(m, aJ)
	a = m.M
	if mw <= mx {
		my = mx
		goto d8
	}
	jP = 863
	jQ = 0
	jR = mw
	jS = aJ
	goto Y
d9:
	mF = 865
	y0 = m.G1
	y1 = *(*int32)(unsafe.Add(a, uint32(y0)+uint32(_consts[267])))
	bY = Fn9222(m, y1)
	a = m.M
	if bY == 0 {
		S = mF
		T = ha
		goto b
	}
	y2 = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	y3 = m.G22
	if y2 == y3 {
		goto em
	}
	fl = bY
	mK = -2147483647
	mL = b + 116
	ie = 0
en:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ie
	aK = Fn9244(m, fl, mL, mK)
	a = m.M
	Fn9202(m, ie)
	a = m.M
	mM = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < mM {
		goto a5
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(fl))) = mN
	if mN != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, fl)
	a = m.M
a5:
	cq = 0
	if aK == cq {
		S = mF
		T = cq
		goto b
	}
	y4 = m.G12
	if aK == y4 {
		goto a6
	}
	y5 = m.G11
	if aK == y5 {
		goto a6
	}
	y6 = m.G5
	if aK != y6 {
		goto eo
	}
a6:
	y7 = m.G12
	mQ = base.B2i32(aK == y7)
ep:
	mR = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < mR {
		goto a7
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = mS
	if mS != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
a7:
	if mQ == 0 {
		goto eq
	}
	y8 = m.G1
	y9 = *(*int32)(unsafe.Add(a, uint32(y8)+uint32(_consts[268])))
	aB = Fn9222(m, y9)
	a = m.M
	if aB != 0 {
		goto er
	}
	S = 866
	T = cq
	goto b
ea:
	ib = 0
	mB = 864
	mC = m.G1
	yX = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[269])))
	yY = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[270])))
	yZ = m.Env.PyDict_SetItem(m, fj, yX, yY)
	a = m.M
	if yZ < ib {
		kb = mB
		kc = fj
		kd = ib
		goto V
	}
	fk = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if fk == 0 {
		kb = mB
		kc = fj
		kd = ib
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(fk)+16)) = fj
	mD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < mD {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = mD + 1
es:
	*(*int32)(unsafe.Add(a, uint32(fk)+20)) = d
	mE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < mE {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = mE + 1
et:
	*(*int32)(unsafe.Add(a, uint32(fk)+24)) = e
	am = 0
	dh = l4
	di = b
	dj = am
	dk = fk
	dl = am
	dm = am
	dn = am
	do = am
	dp = am
	dq = am
	dr = am
	ds = am
	dt = am
	du = am
	dv = am
	dw = c
	dx = e
	dy = d
	dz = g
	goto l
em:
	ic = *(*int32)(unsafe.Add(a, uint32(bY)+8))
	id = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	mG = *(*int32)(unsafe.Add(a, uint32(id)))
	if 1073741823 < mG {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(id))) = mG + 1
eu:
	mH = *(*int32)(unsafe.Add(a, uint32(ic)))
	if 1073741823 < mH {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(ic))) = mH + 1
ev:
	mI = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < mI {
		goto a8
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = mJ
	if mJ != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
a8:
	fl = ic
	mK = 2
	mL = b + 112
	ie = id
	goto en
eo:
	mO = 0
	mP = m.Env.PyObject_IsTrue(m, aK)
	a = m.M
	if mO <= mP {
		mQ = mP
		goto ep
	}
	vE = 865
	vF = aK
	vG = mO
	goto aw
eq:
	f = m.Env.PyDict_New(m)
	a = m.M
	if f != 0 {
		goto ew
	}
	S = 867
	T = cq
	goto b
er:
	za = m.G1
	mT = *(*int32)(unsafe.Add(a, uint32(za)+uint32(_consts[271])))
	zb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mU = *(*int32)(unsafe.Add(a, uint32(zb)+72))
	if mU == 0 {
		goto ex
	}
	zc = m.T0[mU].(func(*base.Module, int32, int32) int32)(m, l0, mT)
	a = m.M
	ae = zc
ey:
	ig = 0
	mV = 866
	if ae == ig {
		kb = mV
		kc = aB
		kd = ig
		goto V
	}
	ih = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	ze = m.G25
	if ih != ze {
		goto ez
	}
	mW = *(*int32)(unsafe.Add(a, uint32(ae)))
	if mW <= 1073741823 {
		goto eA
	}
	aL = ae
Z:
	mZ = m.G1
	zr = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = zr
	zs = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = zs
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aL
	zt = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	m0 = *(*int32)(unsafe.Add(a, uint32(aL)+16))
	fm = Fn9401(m, b+112, 3, zt+76, m0<<25>>31+int32(uint32(m0)>>2)&7)
	a = m.M
	if fm == 0 {
		vy = aL
		vz = mV
		vA = aB
		vB = ig
		goto aY
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < m1 {
		goto a9
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = m2
	if m2 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
a9:
	zu = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	zv = m.G22
	if zu == zv {
		goto eB
	}
	m7 = b + 108
	m8 = -2147483647
	il = 0
	fn = aB
eC:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = il
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fm
	fo = Fn9244(m, fn, m7, m8)
	a = m.M
	Fn9202(m, il)
	a = m.M
	m9 = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < m9 {
		goto ba
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(fm))) = na
	if na != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, fm)
	a = m.M
ba:
	nb = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < nb {
		goto bb
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(fn))) = nc
	if nc != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, fn)
	a = m.M
bb:
	hd = 866
	if fo == 0 {
		ke = hd
		goto Q
	}
	fp = 0
	Fn9271(m, fo, fp, fp)
	a = m.M
	nd = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < nd {
		S = hd
		T = fp
		goto b
	}
	ne = nd + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = ne
	if ne != 0 {
		S = hd
		T = fp
		goto b
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
	S = hd
	T = fp
	goto b
ex:
	zd = m.Env.PyObject_GetAttr(m, l0, mT)
	a = m.M
	ae = zd
	goto ey
bc:
	if 1073741823 < ii {
		aL = hc
		goto Z
	}
	mY = ii + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = mY
	if mY != 0 {
		aL = hc
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	aL = hc
	goto Z
ez:
	zf = m.G24
	if ih != zf {
		goto eD
	}
	zg = m.G24
	zh = *(*int32)(unsafe.Add(a, uint32(zg)+44))
	zi = m.T0[zh].(func(*base.Module, int32) int32)(m, ae)
	a = m.M
	hb = zi
bd:
	if hb != 0 {
		goto eE
	}
	u6 = 866
	u7 = ae
	u8 = 0
	u9 = aB
	goto a1
eA:
	mX = mW + 1
	*(*int32)(unsafe.Add(a, uint32(ae))) = mX
	ii = mX
	hc = ae
	goto bc
eD:
	zj = m.G23
	if ih == zj {
		zk = m.G23
		zl = *(*int32)(unsafe.Add(a, uint32(zk)+44))
		zm = m.T0[zl].(func(*base.Module, int32) int32)(m, ae)
		a = m.M
		hb = zm
		goto bd
	}
	zn = m.G1
	zo = *(*int32)(unsafe.Add(a, uint32(zn)+uint32(_consts[274])))
	zp = m.Env.PyObject_Format(m, ae, zo)
	a = m.M
	hb = zp
	goto bd
eE:
	zq = *(*int32)(unsafe.Add(a, uint32(ae)))
	ii = zq
	hc = hb
	goto bc
eB:
	ij = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	ik = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	m3 = *(*int32)(unsafe.Add(a, uint32(ik)))
	if 1073741823 < m3 {
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(ik))) = m3 + 1
eF:
	m4 = *(*int32)(unsafe.Add(a, uint32(ij)))
	if 1073741823 < m4 {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(ij))) = m4 + 1
eG:
	m5 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < m5 {
		goto be
	}
	m6 = m5 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = m6
	if m6 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
be:
	m7 = b + 104
	m8 = 2
	il = ik
	fn = ij
	goto eC
ew:
	zw = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(zw)+uint32(_consts[255])))
	zx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ng = *(*int32)(unsafe.Add(a, uint32(zx)+72))
	if ng == 0 {
		goto eH
	}
	zy = m.T0[ng].(func(*base.Module, int32, int32) int32)(m, l0, nf)
	a = m.M
	dU = zy
eI:
	nh = 868
	if dU == 0 {
		Z = nh
		aa = cq
		goto c
	}
	ni = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < ni {
		goto bf
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = nj
	if nj != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
bf:
	zA = m.G5
	if dU == zA {
		goto k
	}
	zB = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(zB)+uint32(_consts[255])))
	zC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	nl = *(*int32)(unsafe.Add(a, uint32(zC)+72))
	if nl == 0 {
		goto eJ
	}
	zD = m.T0[nl].(func(*base.Module, int32, int32) int32)(m, l0, nk)
	a = m.M
	bi = zD
eK:
	if bi == 0 {
		Z = nh
		aa = cq
		goto c
	}
	zF = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(zF)+uint32(_consts[256])))
	zG = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	nn = *(*int32)(unsafe.Add(a, uint32(zG)+72))
	if nn == 0 {
		goto eL
	}
	zH = m.T0[nn].(func(*base.Module, int32, int32) int32)(m, bi, nm)
	a = m.M
	aC = zH
eM:
	if aC != 0 {
		goto eN
	}
	uW = 868
	uX = bi
	goto a3
eH:
	zz = m.Env.PyObject_GetAttr(m, l0, nf)
	a = m.M
	dU = zz
	goto eI
q:
	by = 0
	bC = by
	bD = l4
	bE = b
	bF = by
	bG = i
	bH = hP
	bI = by
	bJ = by
	bK = by
	bL = by
	bM = by
	bN = by
	bO = by
	bP = f
	bQ = c
	bR = e
	bS = d
	bT = g
	cl = hQ
	bU = hR
	goto g
k:
	nA = 871
	zU = m.G1
	zV = *(*int32)(unsafe.Add(a, uint32(zU)+uint32(_consts[275])))
	bZ = Fn9222(m, zV)
	a = m.M
	if bZ == 0 {
		Z = nA
		aa = cq
		goto c
	}
	zW = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	zX = m.G22
	if zW == zX {
		goto eO
	}
	fq = bZ
	nF = -2147483647
	nG = b + 116
	io = 0
eP:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = io
	aM = Fn9244(m, fq, nG, nF)
	a = m.M
	Fn9202(m, io)
	a = m.M
	nH = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < nH {
		goto bg
	}
	nI = nH + -1
	*(*int32)(unsafe.Add(a, uint32(fq))) = nI
	if nI != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, fq)
	a = m.M
bg:
	ip = 0
	if aM == ip {
		Z = nA
		aa = ip
		goto c
	}
	zY = m.G12
	if aM == zY {
		goto bh
	}
	zZ = m.G11
	if aM == zZ {
		goto bh
	}
	z0 = m.G5
	if aM != z0 {
		goto eQ
	}
bh:
	z1 = m.G12
	nL = base.B2i32(aM == z1)
eR:
	nM = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < nM {
		goto bi
	}
	nN = nM + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = nN
	if nN != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bi:
	if nL == 0 {
		goto eS
	}
	nO = 872
	z2 = m.G1
	z3 = *(*int32)(unsafe.Add(a, uint32(z2)+uint32(_consts[276])))
	b0 = Fn9222(m, z3)
	a = m.M
	if b0 == 0 {
		Z = nO
		aa = ip
		goto c
	}
	z4 = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	z5 = m.G22
	if z4 == z5 {
		goto eT
	}
	fr = b0
	nT = -2147483647
	nU = b + 116
	is = 0
eU:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = is
	dV = Fn9244(m, fr, nU, nT)
	a = m.M
	Fn9202(m, is)
	a = m.M
	nV = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < nV {
		goto bj
	}
	nW = nV + -1
	*(*int32)(unsafe.Add(a, uint32(fr))) = nW
	if nW != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, fr)
	a = m.M
bj:
	if dV == 0 {
		uI = nO
		goto bk
	}
	aD = Fn9425(m, dV)
	a = m.M
	if aD != 0 {
		goto eV
	}
	hP = 872
	hQ = dV
	hR = 0
	goto q
eJ:
	zE = m.Env.PyObject_GetAttr(m, l0, nk)
	a = m.M
	bi = zE
	goto eK
eL:
	zI = m.Env.PyObject_GetAttr(m, bi, nm)
	a = m.M
	aC = zI
	goto eM
eN:
	no = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < no {
		goto bl
	}
	np = no + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = np
	if np != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
bl:
	zJ = m.G12
	if aC == zJ {
		goto bm
	}
	zK = m.G11
	if aC == zK {
		goto bm
	}
	zL = m.G5
	if aC != zL {
		goto eW
	}
bm:
	zM = m.G12
	ns = base.B2i32(aC == zM)
eX:
	nt = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < nt {
		goto bn
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = nu
	if nu != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bn:
	if ns == 0 {
		goto k
	}
	zN = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(zN)+uint32(_consts[277])))
	zO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	nw = *(*int32)(unsafe.Add(a, uint32(zO)+72))
	if nw == 0 {
		goto eY
	}
	zP = m.T0[nw].(func(*base.Module, int32, int32) int32)(m, l0, nv)
	a = m.M
	cr = zP
eZ:
	if cr != 0 {
		goto e0
	}
	Z = 869
	aa = 0
	goto c
eW:
	nq = 0
	nr = m.Env.PyObject_IsTrue(m, aC)
	a = m.M
	if nq <= nr {
		ns = nr
		goto eX
	}
	jP = 868
	jQ = nq
	jR = f
	jS = aC
	goto Y
eY:
	zQ = m.Env.PyObject_GetAttr(m, l0, nv)
	a = m.M
	cr = zQ
	goto eZ
e0:
	nx = 0
	zR = m.G1
	zS = *(*int32)(unsafe.Add(a, uint32(zR)+uint32(_consts[256])))
	zT = m.Env.PyObject_SetItem(m, f, zS, cr)
	a = m.M
	if !(nx <= zT) {
		hP = 869
		hQ = cr
		hR = nx
		goto q
	}
	ny = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < ny {
		goto k
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = nz
	if nz != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
	goto k
eO:
	im = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	in = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	nB = *(*int32)(unsafe.Add(a, uint32(in)))
	if 1073741823 < nB {
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(in))) = nB + 1
e1:
	nC = *(*int32)(unsafe.Add(a, uint32(im)))
	if 1073741823 < nC {
		goto e2
	}
	*(*int32)(unsafe.Add(a, uint32(im))) = nC + 1
e2:
	nD = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < nD {
		goto bo
	}
	nE = nD + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = nE
	if nE != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
bo:
	fq = im
	nF = 2
	nG = b + 112
	io = in
	goto eP
eQ:
	nJ = 0
	nK = m.Env.PyObject_IsTrue(m, aM)
	a = m.M
	if nJ <= nK {
		nL = nK
		goto eR
	}
	jP = 871
	jQ = nJ
	jR = f
	jS = aM
	goto Y
bk:
	Z = uI
	aa = 0
	goto c
bp:
	Fn9202(m, uF)
	a = m.M
	eb = 0
	vH = 874
	vI = eb
	vJ = uG
	vK = uH
	vL = eb
	vM = eb
	vN = eb
	vO = eb
	vP = eb
	vQ = dW
	vR = l
	vS = f
	vT = b1
	goto av
bq:
	uF = b2
	uG = l
	uH = uE
	goto bp
br:
	ck = 0
	bC = ck
	bD = l4
	bE = b
	bF = ck
	bG = i
	bH = uC
	bI = ck
	bJ = ck
	bK = ck
	bL = ck
	bM = ck
	bN = ck
	bO = l
	bP = f
	bQ = c
	bR = e
	bS = d
	bT = g
	cl = uD
	bU = 0
	goto g
bs:
	j4 = 876
	j5 = bj
	j6 = l
	j7 = f
	j8 = c
	j9 = 0
	goto W
bt:
	bx = 0
	u = l4
	v = b
	w = bx
	x = i
	y = uA
	z = uB
	A = bx
	B = bx
	C = bx
	D = bx
	E = bx
	F = bx
	G = bx
	H = bx
	I = l
	J = f
	K = cc
	L = e
	N = d
	O = g
	goto a
bu:
	uA = 887
	uB = 0
	goto bt
e:
	Cm = m.G12
	if h == Cm {
		goto bv
	}
	Cn = m.G11
	if h == Cn {
		goto bv
	}
	Co = m.G5
	if h != Co {
		goto e3
	}
bv:
	Cp = m.G12
	so = base.B2i32(h == Cp)
e4:
	if so == 0 {
		goto e5
	}
	fJ = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if fJ != 0 {
		goto e6
	}
	jk = 0
	ar = 920
	as = jk
	at = jk
	au = jk
	av = t
d:
	up = 0
	u = k
	v = b
	w = up
	x = i
	y = ar
	z = as
	A = at
	B = au
	C = up
	D = n
	E = o
	F = p
	G = s
	H = q
	I = r
	J = h
	K = av
	L = e
	N = d
	O = g
	goto a
r:
	m.Env.X_Py_Dealloc(m, hv)
	a = m.M
	k = hu
	n = hw
	o = hx
	p = hy
	s = hz
	q = hA
	r = hB
	h = hC
	t = hD
	goto e
aa:
	Cb = m.G1
	r2 = *(*int32)(unsafe.Add(a, uint32(Cb)+uint32(_consts[260])))
	Cc = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	r3 = *(*int32)(unsafe.Add(a, uint32(Cc)+72))
	if r3 == 0 {
		goto e7
	}
	Cd = m.T0[r3].(func(*base.Module, int32, int32) int32)(m, bv, r2)
	a = m.M
	cc = Cd
e8:
	if cc != 0 {
		goto e9
	}
	uC = 885
	uD = bv
	goto br
eS:
	Ar = m.G1
	As = *(*int32)(unsafe.Add(a, uint32(Ar)+uint32(_consts[264])))
	bl = Fn9222(m, As)
	a = m.M
	if bl != 0 {
		goto fa
	}
	Z = 888
	aa = 0
	goto c
eT:
	iq = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	ir = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	nP = *(*int32)(unsafe.Add(a, uint32(ir)))
	if 1073741823 < nP {
		goto fb
	}
	*(*int32)(unsafe.Add(a, uint32(ir))) = nP + 1
fb:
	nQ = *(*int32)(unsafe.Add(a, uint32(iq)))
	if 1073741823 < nQ {
		goto fc
	}
	*(*int32)(unsafe.Add(a, uint32(iq))) = nQ + 1
fc:
	nR = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < nR {
		goto bw
	}
	nS = nR + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = nS
	if nS != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
bw:
	fr = iq
	nT = 2
	nU = b + 112
	is = ir
	goto eU
eV:
	nX = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < nX {
		goto bx
	}
	nY = nX + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = nY
	if nY != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
bx:
	z6 = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	z7 = m.G32
	if z6 != z7 {
		goto fd
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if nZ <= 1073741823 {
		goto fe
	}
	l = aD
ab:
	dW = 0
	b1 = m.Env.PySet_New(m, dW)
	a = m.M
	if b1 == dW {
		uF = dW
		uG = dW
		uH = dW
		goto bp
	}
	iu = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < iu {
		n4 = iu
		goto ff
	}
	n3 = iu + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n3
	n4 = n3
ff:
	z9 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if 1 <= z9 {
		goto fg
	}
	oe = 0
	iw = n4
fh:
	if 1073741823 < iw {
		goto by
	}
	of = iw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = of
	if of != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
by:
	Fn9202(m, oe)
	a = m.M
	og = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	if og != -1 {
		goto fi
	}
	uC = 874
	uD = b1
	goto br
bz:
	if 1073741823 < it {
		l = he
		goto ab
	}
	n2 = it + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = n2
	if n2 != 0 {
		l = he
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	l = he
	goto ab
fd:
	n1 = m.Env.PySequence_Tuple(m, aD)
	a = m.M
	if n1 != 0 {
		goto fj
	}
	uW = 872
	uX = aD
	goto a3
fe:
	n0 = nZ + 1
	*(*int32)(unsafe.Add(a, uint32(aD))) = n0
	it = n0
	he = aD
	goto bz
fj:
	z8 = *(*int32)(unsafe.Add(a, uint32(aD)))
	it = z8
	he = n1
	goto bz
fg:
	n5 = 0
	n6 = n5
	n7 = n5
	iv = l + 16
fk:
	b2 = *(*int32)(unsafe.Add(a, uint32(iv)))
	n8 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < n8 {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = n8 + 1
fl:
	Fn9202(m, n6)
	a = m.M
	Aa = m.G1
	n9 = *(*int32)(unsafe.Add(a, uint32(Aa)+uint32(_consts[260])))
	Ab = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	oa = *(*int32)(unsafe.Add(a, uint32(Ab)+72))
	if oa == 0 {
		goto fm
	}
	Ac = m.T0[oa].(func(*base.Module, int32, int32) int32)(m, b2, n9)
	a = m.M
	cs = Ac
fn:
	if cs != 0 {
		goto fo
	}
	uE = 0
	goto bq
fp:
	Ag = *(*int32)(unsafe.Add(a, uint32(l)))
	oe = b2
	iw = Ag
	goto fh
fm:
	Ad = m.Env.PyObject_GetAttr(m, b2, n9)
	a = m.M
	cs = Ad
	goto fn
fo:
	Ae = m.Env.PySet_Add(m, b1, cs)
	a = m.M
	if Ae != 0 {
		uE = cs
		goto bq
	}
	ob = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < ob {
		goto bA
	}
	oc = ob + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = oc
	if oc != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
bA:
	od = n7 + 1
	Af = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if od < Af {
		n6 = b2
		n7 = od
		iv = iv + 4
		goto fk
	}
	goto fp
fi:
	oh = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < oh {
		goto bB
	}
	oi = oh + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = oi
	if oi != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
bB:
	if og < 2 {
		goto fq
	}
	Ah = m.G1
	Ai = *(*int32)(unsafe.Add(a, uint32(Ah)+uint32(_consts[278])))
	bj = Fn9222(m, Ai)
	a = m.M
	if bj != 0 {
		goto fr
	}
	oL = 875
	oM = 0
fs:
	bk = 0
	u = l4
	v = b
	w = bk
	x = i
	y = oL
	z = oM
	A = bk
	B = bk
	C = bk
	D = bk
	E = bk
	F = bk
	G = bk
	H = bk
	I = l
	J = f
	K = c
	L = e
	N = d
	O = g
	goto a
fq:
	Aq = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if Aq == 0 {
		goto ft
	}
	hg = *(*int32)(unsafe.Add(a, uint32(l)+16))
	oI = *(*int32)(unsafe.Add(a, uint32(hg)))
	if 1073741823 < oI {
		bv = hg
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(hg))) = oI + 1
	bv = hg
	goto aa
fr:
	Aj = m.G1
	Ak = *(*int32)(unsafe.Add(a, uint32(Aj)+uint32(_consts[279])))
	b3 = Fn9222(m, Ak)
	a = m.M
	if b3 == 0 {
		goto bs
	}
	Al = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	Am = m.G22
	if Al == Am {
		goto fu
	}
	on = b + 116
	iz = 0
	fs = b3
	oo = -2147483646
fv:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = iz
	dX = Fn9244(m, fs, on, oo)
	a = m.M
	Fn9202(m, iz)
	a = m.M
	op = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < op {
		goto bC
	}
	oq = op + -1
	*(*int32)(unsafe.Add(a, uint32(fs))) = oq
	if oq != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, fs)
	a = m.M
bC:
	if dX == 0 {
		goto bs
	}
	An = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	Ao = m.G22
	if An == Ao {
		goto fw
	}
	ov = b + 112 | 4
	hf = 0
	dY = bj
	ow = -2147483647
fx:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dX
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = hf
	Ap = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(Ap)+uint32(_consts[280])))
	if ct == 0 {
		oF = dX
		oG = hf
		oH = dY
		goto fy
	}
	ox = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < ox {
		goto fz
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = ox + 1
fz:
	oy = m.Env.PyObject_Vectorcall(m, dY, ov, ow, ct)
	a = m.M
	Fn9202(m, hf)
	a = m.M
	oz = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < oz {
		goto bD
	}
	oA = oz + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = oA
	if oA != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
bD:
	oB = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < oB {
		goto bE
	}
	oC = oB + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = oC
	if oC != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
bE:
	oD = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < oD {
		goto bF
	}
	oE = oD + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = oE
	if oE != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
bF:
	if oy != 0 {
		goto fA
	}
	iC = 0
	oF = iC
	oG = iC
	oH = iC
fy:
	b4 = 0
	cH = l4
	cI = oF
	cJ = 875
	cK = oG
	cL = oH
	cM = b4
	cN = b4
	cO = b4
	cP = b4
	cQ = b4
	cR = b4
	cS = l
	cT = f
	cU = c
	cV = b4
	cW = b4
	goto h
fu:
	ix = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	iy = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	oj = *(*int32)(unsafe.Add(a, uint32(iy)))
	if 1073741823 < oj {
		goto fB
	}
	*(*int32)(unsafe.Add(a, uint32(iy))) = oj + 1
fB:
	ok = *(*int32)(unsafe.Add(a, uint32(ix)))
	if 1073741823 < ok {
		goto fC
	}
	*(*int32)(unsafe.Add(a, uint32(ix))) = ok + 1
fC:
	ol = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < ol {
		goto bG
	}
	om = ol + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = om
	if om != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
bG:
	on = b + 112
	iz = iy
	fs = ix
	oo = 3
	goto fv
fw:
	iA = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	iB = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	or = *(*int32)(unsafe.Add(a, uint32(iB)))
	if 1073741823 < or {
		goto fD
	}
	*(*int32)(unsafe.Add(a, uint32(iB))) = or + 1
fD:
	os = *(*int32)(unsafe.Add(a, uint32(iA)))
	if 1073741823 < os {
		goto fE
	}
	*(*int32)(unsafe.Add(a, uint32(iA))) = os + 1
fE:
	ot = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < ot {
		goto bH
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = ou
	if ou != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bH:
	ov = b + 112
	hf = iB
	dY = iA
	ow = 2
	goto fx
fA:
	aN = 0
	gP = l4
	gQ = b
	gR = aN
	gS = oy
	gT = aN
	gU = aN
	gV = aN
	gW = aN
	gX = aN
	gY = aN
	gZ = aN
	g0 = aN
	g1 = aN
	g2 = l
	g3 = f
	g4 = c
	g5 = e
	g6 = d
	g7 = g
	goto u
ft:
	oJ = 0
	oK = Fn9372(m, l, oJ)
	a = m.M
	if oK != 0 {
		bv = oK
		goto aa
	}
	oL = 885
	oM = oJ
	goto fs
fa:
	At = m.G1
	Au = *(*int32)(unsafe.Add(a, uint32(At)+uint32(_consts[281])))
	ft = Fn9222(m, Au)
	a = m.M
	if ft == 0 {
		hP = 888
		hQ = bl
		hR = 0
		goto q
	}
	Av = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	Aw = m.G22
	if Av == Aw {
		goto fF
	}
	oR = -2147483646
	iF = 0
	oS = b + 116
	fu = bl
fG:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = iF
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ft
	aO = Fn9244(m, fu, oS, oR)
	a = m.M
	Fn9202(m, iF)
	a = m.M
	oT = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < oT {
		goto bI
	}
	oU = oT + -1
	*(*int32)(unsafe.Add(a, uint32(ft))) = oU
	if oU != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, ft)
	a = m.M
bI:
	oV = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < oV {
		goto bJ
	}
	oW = oV + -1
	*(*int32)(unsafe.Add(a, uint32(fu))) = oW
	if oW != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, fu)
	a = m.M
bJ:
	hh = 0
	if aO != 0 {
		goto fH
	}
	Z = 888
	aa = hh
	goto c
fF:
	iD = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	iE = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	oN = *(*int32)(unsafe.Add(a, uint32(iE)))
	if 1073741823 < oN {
		goto fI
	}
	*(*int32)(unsafe.Add(a, uint32(iE))) = oN + 1
fI:
	oO = *(*int32)(unsafe.Add(a, uint32(iD)))
	if 1073741823 < oO {
		goto fJ
	}
	*(*int32)(unsafe.Add(a, uint32(iD))) = oO + 1
fJ:
	oP = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < oP {
		goto bK
	}
	oQ = oP + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = oQ
	if oQ != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bK:
	oR = 3
	iF = iE
	oS = b + 112
	fu = iD
	goto fG
fH:
	Ax = m.G12
	if aO == Ax {
		goto bL
	}
	Ay = m.G11
	if aO == Ay {
		goto bL
	}
	Az = m.G5
	if aO != Az {
		goto fK
	}
bL:
	AA = m.G12
	oZ = base.B2i32(aO == AA)
fL:
	o0 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < o0 {
		goto bM
	}
	o1 = o0 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = o1
	if o1 != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bM:
	if oZ == 0 {
		goto fM
	}
	V = Fn9224(m, l2, c)
	a = m.M
	if V != 0 {
		goto fN
	}
	Z = 889
	aa = hh
	goto c
bN:
	bu = 0
	cX = l4
	cY = b
	cZ = i
	c0 = rZ
	c1 = bu
	c2 = r0
	c3 = bu
	c4 = bu
	c5 = bu
	c6 = bu
	c7 = bu
	c8 = bu
	c9 = bu
	da = f
	db = c
	dc = e
	dd = d
	de = g
	df = r1
	dg = bu
	goto i
fK:
	oX = 0
	oY = m.Env.PyObject_IsTrue(m, aO)
	a = m.M
	if oX <= oY {
		oZ = oY
		goto fL
	}
	rZ = 888
	r0 = aO
	r1 = oX
	goto bN
bO:
	bt = 0
	u = l4
	v = b
	w = bt
	x = i
	y = 890
	z = rY
	A = bt
	B = bt
	C = bt
	D = bt
	E = bt
	F = bt
	G = bt
	H = V
	I = bt
	J = f
	K = c
	L = e
	N = d
	O = g
	goto a
bP:
	rU = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < rU {
		goto bQ
	}
	rV = rU + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = rV
	if rV != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bQ:
	B7 = Fn9383(m)
	a = m.M
	if B7 != 0 {
		goto fO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = rT
	rW = m.G1
	if cu != 0 {
		goto fP
	}
	rX = 21106
fQ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = rW + rX
	B8 = m.G26
	B9 = *(*int32)(unsafe.Add(a, uint32(B8)))
	Ca = m.Env.PyErr_Format(m, B9, rW+41674, b+96)
	a = m.M
fO:
	bs = 0
	cH = l4
	cI = cu
	cJ = 890
	cK = bs
	cL = bs
	cM = bs
	cN = bs
	cO = bs
	cP = bs
	cQ = bs
	cR = V
	cS = bs
	cT = f
	cU = c
	cV = 0
	cW = bs
	goto h
bR:
	br = 0
	bC = br
	bD = ao
	bE = b
	bF = br
	bG = i
	bH = 891
	bI = br
	bJ = br
	bK = br
	bL = br
	bM = br
	bN = V
	bO = br
	bP = W
	bQ = c
	bR = e
	bS = d
	bT = g
	cl = W
	bU = br
	goto g
bS:
	bq = 0
	u = ao
	v = b
	w = bq
	x = i
	y = rS
	z = pM
	A = bq
	B = bq
	C = bq
	D = bq
	E = bq
	F = bq
	G = bq
	H = V
	I = bq
	J = W
	K = c
	L = e
	N = d
	O = g
	goto a
fM:
	p7 = 893
	A4 = m.G1
	A5 = *(*int32)(unsafe.Add(a, uint32(A4)+uint32(_consts[282])))
	b9 = Fn9222(m, A5)
	a = m.M
	if b9 == 0 {
		Z = p7
		aa = hh
		goto c
	}
	A6 = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	A7 = m.G22
	if A6 == A7 {
		goto fR
	}
	fD = b9
	qc = -2147483647
	iV = 0
	qd = b + 116
fS:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = iV
	aP = Fn9244(m, fD, qd, qc)
	a = m.M
	Fn9202(m, iV)
	a = m.M
	qe = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < qe {
		goto bT
	}
	qf = qe + -1
	*(*int32)(unsafe.Add(a, uint32(fD))) = qf
	if qf != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, fD)
	a = m.M
bT:
	iW = 0
	if aP == iW {
		Z = p7
		aa = iW
		goto c
	}
	A8 = m.G12
	if aP == A8 {
		goto bU
	}
	A9 = m.G11
	if aP == A9 {
		goto bU
	}
	Ba = m.G5
	if aP != Ba {
		goto fT
	}
bU:
	Bb = m.G12
	qi = base.B2i32(aP == Bb)
fU:
	qj = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < qj {
		goto bV
	}
	qk = qj + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = qk
	if qk != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bV:
	if qi == 0 {
		goto fV
	}
	Bc = m.G1
	Bd = *(*int32)(unsafe.Add(a, uint32(Bc)+uint32(_consts[283])))
	bn = Fn9222(m, Bd)
	a = m.M
	if bn != 0 {
		goto fW
	}
	Z = 894
	aa = iW
	goto c
fN:
	AB = m.G1
	AC = *(*int32)(unsafe.Add(a, uint32(AB)+uint32(_consts[284])))
	b5 = Fn9222(m, AC)
	a = m.M
	if b5 == 0 {
		rY = hh
		goto bO
	}
	AD = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	AE = m.G22
	if AD == AE {
		goto fX
	}
	fv = b5
	o6 = -2147483646
	iI = 0
	o7 = b + 116
fY:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = iI
	P = Fn9244(m, fv, o7, o6)
	a = m.M
	Fn9202(m, iI)
	a = m.M
	o8 = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < o8 {
		goto bW
	}
	o9 = o8 + -1
	*(*int32)(unsafe.Add(a, uint32(fv))) = o9
	if o9 != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, fv)
	a = m.M
bW:
	if P != 0 {
		goto fZ
	}
	rY = 0
	goto bO
fX:
	iG = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	iH = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	o2 = *(*int32)(unsafe.Add(a, uint32(iH)))
	if 1073741823 < o2 {
		goto f0
	}
	*(*int32)(unsafe.Add(a, uint32(iH))) = o2 + 1
f0:
	o3 = *(*int32)(unsafe.Add(a, uint32(iG)))
	if 1073741823 < o3 {
		goto f1
	}
	*(*int32)(unsafe.Add(a, uint32(iG))) = o3 + 1
f1:
	o4 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < o4 {
		goto bX
	}
	o5 = o4 + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = o5
	if o5 != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
bX:
	fv = iG
	o6 = 3
	iI = iH
	o7 = b + 112
	goto fY
fZ:
	pa = *(*int32)(unsafe.Add(a, uint32(P)+4))
	AF = m.G32
	if pa == AF {
		goto f2
	}
	AG = m.G37
	if pa != AG {
		goto f3
	}
	pb = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if pb != 2 {
		fw = pb
		goto bY
	}
	pc = *(*int32)(unsafe.Add(a, uint32(P)+12))
	hi = *(*int32)(unsafe.Add(a, uint32(pc)))
	pd = *(*int32)(unsafe.Add(a, uint32(hi)))
	if 1073741823 < pd {
		pe = pc
		goto f4
	}
	*(*int32)(unsafe.Add(a, uint32(hi))) = pd + 1
	AH = *(*int32)(unsafe.Add(a, uint32(P)+12))
	pe = AH
f4:
	iJ = *(*int32)(unsafe.Add(a, uint32(pe)+4))
	pf = *(*int32)(unsafe.Add(a, uint32(iJ)))
	if pf <= 1073741823 {
		pm = pf
		pn = hi
		iM = iJ
		goto bZ
	}
	fx = hi
	fy = iJ
b0:
	po = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < po {
		W = fx
		ao = fy
		goto s
	}
	pp = po + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = pp
	if pp == 0 {
		pw = P
		px = fx
		py = fy
		goto b1
	}
	W = fx
	ao = fy
s:
	pz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < pz {
		goto b2
	}
	pA = pz + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = pA
	if pA != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
b2:
	pB = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < pB {
		goto b3
	}
	pC = pB + -1
	*(*int32)(unsafe.Add(a, uint32(l4))) = pC
	if pC != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, l4)
	a = m.M
b3:
	pD = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < pD {
		goto f5
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = pD + 1
f5:
	AS = m.G1
	AT = *(*int32)(unsafe.Add(a, uint32(AS)+uint32(_consts[285])))
	b7 = Fn9222(m, AT)
	a = m.M
	if b7 == 0 {
		goto bR
	}
	AU = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	AV = m.G22
	if AU == AV {
		goto f6
	}
	pI = b + 112 | 4
	fA = b7
	pJ = -2147483644
	iQ = 0
f7:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = iQ
	fB = Fn9244(m, fA, pI, pJ)
	a = m.M
	Fn9202(m, iQ)
	a = m.M
	pK = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < pK {
		goto b4
	}
	pL = pK + -1
	*(*int32)(unsafe.Add(a, uint32(fA))) = pL
	if pL != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, fA)
	a = m.M
b4:
	if fB == 0 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = W
	AW = m.G1
	AX = *(*int32)(unsafe.Add(a, uint32(AW)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fB
	pM = 0
	hk = m.Env.PyObject_VectorcallMethod(m, AX, b+112, int32(-2147483646), pM)
	a = m.M
	Fn9202(m, W)
	a = m.M
	pN = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < pN {
		goto b5
	}
	pO = pN + -1
	*(*int32)(unsafe.Add(a, uint32(fB))) = pO
	if pO != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, fB)
	a = m.M
b5:
	if hk != 0 {
		goto f8
	}
	rS = 891
	goto bS
b1:
	m.Env.X_Py_Dealloc(m, pw)
	a = m.M
	W = px
	ao = py
	goto s
f9:
	pr = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < pr {
		goto b6
	}
	ps = pr + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ps
	if ps != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
b6:
	AP = *(*int32)(unsafe.Add(a, uint32(an)+4))
	iN = *(*int32)(unsafe.Add(a, uint32(AP)+112))
	cu = m.T0[iN].(func(*base.Module, int32) int32)(m, an)
	a = m.M
	if cu != 0 {
		goto ga
	}
	rT = 0
	goto bP
b7:
	pq = 0
	f4 = l4
	f5 = 890
	f6 = P
	f7 = V
	f8 = pq
	f9 = f
	ga = c
	gb = pq
	goto j
f3:
	an = m.Env.PyObject_GetIter(m, P)
	a = m.M
	if an != 0 {
		goto f9
	}
	goto b7
bZ:
	*(*int32)(unsafe.Add(a, uint32(iM))) = pm + 1
	fx = pn
	fy = iM
	goto b0
gb:
	hj = *(*int32)(unsafe.Add(a, uint32(P)+16))
	pk = *(*int32)(unsafe.Add(a, uint32(hj)))
	if 1073741823 < pk {
		goto gc
	}
	*(*int32)(unsafe.Add(a, uint32(hj))) = pk + 1
gc:
	iL = *(*int32)(unsafe.Add(a, uint32(P)+20))
	pl = *(*int32)(unsafe.Add(a, uint32(iL)))
	if 1073741824 <= pl {
		fx = hj
		fy = iL
		goto b0
	}
	pm = pl
	pn = hj
	iM = iL
	goto bZ
bY:
	if fw < 3 {
		goto gd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	AI = m.G1
	AJ = m.G26
	AK = *(*int32)(unsafe.Add(a, uint32(AJ)))
	AL = m.Env.PyErr_Format(m, AK, AI+104471, b+64)
	a = m.M
	goto b7
f2:
	pg = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if pg == 2 {
		goto gb
	}
	fw = pg
	goto bY
gd:
	iK = 0
	ph = 890
	if !(iK <= fw) {
		f4 = l4
		f5 = ph
		f6 = P
		f7 = V
		f8 = 0
		f9 = f
		ga = c
		gb = iK
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fw
	pi = m.G1
	if fw == 1 {
		goto ge
	}
	pj = 21106
gf:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = pi + pj
	AM = m.G26
	AN = *(*int32)(unsafe.Add(a, uint32(AM)))
	AO = m.Env.PyErr_Format(m, AN, pi+41674, b+80)
	a = m.M
	f4 = l4
	f5 = ph
	f6 = P
	f7 = V
	f8 = 0
	f9 = f
	ga = c
	gb = iK
	goto j
ge:
	pj = 104795
	goto gf
ga:
	fz = m.T0[iN].(func(*base.Module, int32) int32)(m, an)
	a = m.M
	if fz == 0 {
		rT = 1
		goto bP
	}
	pt = 0
	AQ = m.T0[iN].(func(*base.Module, int32) int32)(m, an)
	a = m.M
	AR = Fn9381(m, AQ, 2)
	a = m.M
	if !(pt <= AR) {
		b6 = 0
		aV = l4
		aW = cu
		aX = 890
		aY = b6
		aZ = b6
		a0 = b6
		a1 = b6
		a2 = b6
		a3 = b6
		a4 = b6
		a5 = b6
		a6 = V
		a7 = pt
		a8 = f
		a9 = c
		ba = e
		bb = d
		bc = fz
		bd = an
		goto f
	}
	pu = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < pu {
		W = cu
		ao = fz
		goto s
	}
	pv = pu + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = pv
	if pv != 0 {
		W = cu
		ao = fz
		goto s
	}
	pw = an
	px = cu
	py = fz
	goto b1
f6:
	iO = *(*int32)(unsafe.Add(a, uint32(b7)+8))
	iP = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	pE = *(*int32)(unsafe.Add(a, uint32(iP)))
	if 1073741823 < pE {
		goto gg
	}
	*(*int32)(unsafe.Add(a, uint32(iP))) = pE + 1
gg:
	pF = *(*int32)(unsafe.Add(a, uint32(iO)))
	if 1073741823 < pF {
		goto gh
	}
	*(*int32)(unsafe.Add(a, uint32(iO))) = pF + 1
gh:
	pG = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < pG {
		goto b8
	}
	pH = pG + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = pH
	if pH != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
b8:
	pI = b + 112
	fA = iO
	pJ = 5
	iQ = iP
	goto f7
f8:
	pP = *(*int32)(unsafe.Add(a, uint32(hk)))
	if 1073741823 < pP {
		goto b9
	}
	pQ = pP + -1
	*(*int32)(unsafe.Add(a, uint32(hk))) = pQ
	if pQ != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, hk)
	a = m.M
b9:
	AY = m.G1
	AZ = *(*int32)(unsafe.Add(a, uint32(AY)+uint32(_consts[287])))
	b8 = Fn9222(m, AZ)
	a = m.M
	if b8 == 0 {
		rS = 892
		goto bS
	}
	A0 = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	A1 = m.G22
	if A0 == A1 {
		goto gi
	}
	hl = 0
	pV = -2147483647
	pW = b + 116
	dZ = b8
gj:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = hl
	A2 = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(A2)+uint32(_consts[288])))
	if cv == 0 {
		p3 = hl
		p4 = dZ
		goto gk
	}
	pX = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < pX {
		goto gl
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = pX + 1
gl:
	d0 = m.Env.PyObject_Vectorcall(m, dZ, pW, pV, cv)
	a = m.M
	Fn9202(m, hl)
	a = m.M
	pY = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < pY {
		goto ca
	}
	pZ = pY + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = pZ
	if pZ != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
ca:
	p0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < p0 {
		goto cb
	}
	p1 = p0 + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = p1
	if p1 != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
cb:
	p2 = 0
	if d0 != 0 {
		goto gm
	}
	p3 = 0
	p4 = p2
gk:
	bm = 0
	cH = ao
	cI = p3
	cJ = 892
	cK = bm
	cL = bm
	cM = bm
	cN = bm
	cO = bm
	cP = bm
	cQ = bm
	cR = V
	cS = bm
	cT = W
	cU = c
	cV = p4
	cW = bm
	goto h
gi:
	iR = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	iS = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	pR = *(*int32)(unsafe.Add(a, uint32(iS)))
	if 1073741823 < pR {
		goto gn
	}
	*(*int32)(unsafe.Add(a, uint32(iS))) = pR + 1
gn:
	pS = *(*int32)(unsafe.Add(a, uint32(iR)))
	if 1073741823 < pS {
		goto gp
	}
	*(*int32)(unsafe.Add(a, uint32(iR))) = pS + 1
gp:
	pT = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < pT {
		goto cc
	}
	pU = pT + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = pU
	if pU != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
cc:
	hl = iS
	pV = 2
	pW = b + 112
	dZ = iR
	goto gj
gm:
	A3 = m.Env.PyDict_SetItem(m, d, V, d0)
	a = m.M
	if !(0 <= A3) {
		f4 = ao
		f5 = 892
		f6 = d0
		f7 = V
		f8 = 0
		f9 = W
		ga = c
		gb = p2
		goto j
	}
	p5 = *(*int32)(unsafe.Add(a, uint32(d0)))
	if !(p5 <= 1073741823) {
		fC = 0
		k = ao
		n = fC
		o = fC
		p = fC
		s = fC
		q = V
		r = fC
		h = W
		t = c
		goto e
	}
	p6 = p5 + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = p6
	aE = 0
	if p6 == aE {
		hu = ao
		hv = d0
		hw = aE
		hx = aE
		hy = aE
		hz = aE
		hA = V
		hB = aE
		hC = W
		hD = c
		goto r
	}
	k = ao
	n = aE
	o = aE
	p = aE
	s = aE
	q = V
	r = aE
	h = W
	t = c
	goto e
fR:
	iT = *(*int32)(unsafe.Add(a, uint32(b9)+8))
	iU = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	p8 = *(*int32)(unsafe.Add(a, uint32(iU)))
	if 1073741823 < p8 {
		goto gq
	}
	*(*int32)(unsafe.Add(a, uint32(iU))) = p8 + 1
gq:
	p9 = *(*int32)(unsafe.Add(a, uint32(iT)))
	if 1073741823 < p9 {
		goto gr
	}
	*(*int32)(unsafe.Add(a, uint32(iT))) = p9 + 1
gr:
	qa = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < qa {
		goto cd
	}
	qb = qa + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = qb
	if qb != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
cd:
	fD = iT
	qc = 2
	iV = iU
	qd = b + 112
	goto fS
fT:
	qg = 0
	qh = m.Env.PyObject_IsTrue(m, aP)
	a = m.M
	if qg <= qh {
		qi = qh
		goto fU
	}
	rZ = 893
	r0 = aP
	r1 = qg
	goto bN
ce:
	cC = 0
	aV = l4
	aW = ag
	aX = 908
	aY = cC
	aZ = cC
	a0 = f
	a1 = cC
	a2 = cC
	a3 = ac
	a4 = ap
	a5 = X
	a6 = cC
	a7 = cC
	a8 = f
	a9 = c
	ba = e
	bb = d
	bc = i6
	bd = cC
	goto f
cf:
	d5 = 0
	aV = l4
	aW = ag
	aX = q3
	aY = d5
	aZ = d5
	a0 = f
	a1 = d5
	a2 = d5
	a3 = ac
	a4 = ap
	a5 = X
	a6 = d5
	a7 = d5
	a8 = f
	a9 = c
	ba = e
	bb = d
	bc = rQ
	bd = rR
	goto f
cg:
	cB = 0
	aV = l4
	aW = ag
	aX = 909
	aY = cB
	aZ = cB
	a0 = f
	a1 = cB
	a2 = cB
	a3 = ac
	a4 = ap
	a5 = X
	a6 = cB
	a7 = cB
	a8 = f
	a9 = c
	ba = e
	bb = d
	bc = 0
	bd = cB
	goto f
ch:
	rP = 0
	k = l4
	n = rL
	o = rM
	p = rN
	s = rO
	q = rP
	r = rP
	h = f
	t = c
	goto e
fV:
	Q = 0
	BQ = m.G1
	BR = *(*int32)(unsafe.Add(a, uint32(BQ)+uint32(_consts[289])))
	BS = m.Env.PyObject_HasAttrWithError(m, c, BR)
	a = m.M
	switch BS + 1 {
	case 0:
		u = l4
		v = b
		w = Q
		x = i
		y = 912
		z = Q
		A = Q
		B = Q
		C = Q
		D = Q
		E = Q
		F = Q
		G = Q
		H = Q
		I = Q
		J = f
		K = c
		L = e
		N = d
		O = g
		goto a
	case 1:
		goto gs
	default:
		k = l4
		n = Q
		o = Q
		p = Q
		s = Q
		q = Q
		r = Q
		h = f
		t = c
		goto e
	}
fW:
	Be = m.G1
	ql = *(*int32)(unsafe.Add(a, uint32(Be)+uint32(_consts[289])))
	Bf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	qm = *(*int32)(unsafe.Add(a, uint32(Bf)+72))
	if qm == 0 {
		goto gt
	}
	Bg = m.T0[qm].(func(*base.Module, int32, int32) int32)(m, c, ql)
	a = m.M
	cw = Bg
gu:
	if cw != 0 {
		goto gv
	}
	hP = 895
	hQ = bn
	hR = 0
	goto q
gt:
	Bh = m.Env.PyObject_GetAttr(m, c, ql)
	a = m.M
	cw = Bh
	goto gu
gv:
	Bi = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	Bj = m.G22
	if Bi == Bj {
		goto gw
	}
	hm = 0
	qr = b + 112 | 4
	qs = -2147483647
	d1 = bn
gx:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = hm
	Bk = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(Bk)+uint32(_consts[290])))
	if cx == 0 {
		qA = cw
		qB = hm
		qC = d1
		goto gy
	}
	qt = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < qt {
		goto gz
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = qt + 1
gz:
	d2 = m.Env.PyObject_Vectorcall(m, d1, qr, qs, cx)
	a = m.M
	Fn9202(m, hm)
	a = m.M
	qu = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < qu {
		goto ci
	}
	qv = qu + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = qv
	if qv != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
ci:
	qw = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < qw {
		goto cj
	}
	qx = qw + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = qx
	if qx != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
cj:
	qy = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < qy {
		goto ck
	}
	qz = qy + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = qz
	if qz != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
ck:
	if d2 != 0 {
		goto gA
	}
	iZ = 0
	qA = iZ
	qB = iZ
	qC = iZ
gy:
	bo = 0
	cH = l4
	cI = qA
	cJ = 894
	cK = qB
	cL = bo
	cM = bo
	cN = bo
	cO = bo
	cP = bo
	cQ = bo
	cR = bo
	cS = bo
	cT = f
	cU = c
	cV = qC
	cW = bo
	goto h
gw:
	iX = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	iY = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	qn = *(*int32)(unsafe.Add(a, uint32(iY)))
	if 1073741823 < qn {
		goto gB
	}
	*(*int32)(unsafe.Add(a, uint32(iY))) = qn + 1
gB:
	qo = *(*int32)(unsafe.Add(a, uint32(iX)))
	if 1073741823 < qo {
		goto gC
	}
	*(*int32)(unsafe.Add(a, uint32(iX))) = qo + 1
gC:
	qp = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < qp {
		goto cl
	}
	qq = qp + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = qq
	if qq != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
cl:
	hm = iY
	qr = b + 112
	qs = 2
	d1 = iX
	goto gx
gA:
	aF = m.Env.PyObject_GetIter(m, d2)
	a = m.M
	if aF == 0 {
		u6 = 894
		u7 = d2
		u8 = f
		u9 = 0
		goto a1
	}
	qD = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < qD {
		goto cm
	}
	qE = qD + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = qE
	if qE != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
cm:
	Bl = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	Bm = *(*int32)(unsafe.Add(a, uint32(Bl)+112))
	X = m.T0[Bm].(func(*base.Module, int32) int32)(m, aF)
	a = m.M
	if X == 0 {
		goto gD
	}
	ap = m.Env.PySequence_List(m, aF)
	a = m.M
	if ap == 0 {
		bp = 0
		bC = bp
		bD = l4
		bE = b
		bF = bp
		bG = i
		bH = 894
		bI = bp
		bJ = bp
		bK = bp
		bL = bp
		bM = bp
		bN = bp
		bO = bp
		bP = f
		bQ = c
		bR = e
		bS = d
		bT = g
		cl = X
		bU = aF
		goto g
	}
	qK = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < qK {
		goto cn
	}
	qL = qK + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = qL
	if qL != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
cn:
	qM = *(*int32)(unsafe.Add(a, uint32(X)+4))
	Br = m.G10
	Bs = m.G1
	qN = *(*int32)(unsafe.Add(a, uint32(Bs)+uint32(_consts[291])))
	if qM == Br {
		goto gE
	}
	Bt = m.G38
	if qM != Bt {
		goto gF
	}
gE:
	Bu = Fn9223(m, X, qN)
	a = m.M
	aG = Bu
gG:
	if aG != 0 {
		goto gH
	}
	hn = 0
	qT = hn
	qU = hn
	qV = hn
	qW = hn
gI:
	i3 = 0
	jU = qT
	jV = 903
	jW = qU
	jX = qV
	jY = qW
	jZ = i3
	j0 = i3
	j1 = i3
	j2 = ap
	j3 = X
	goto X
gD:
	qF = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < qF {
		goto co
	}
	qG = qF + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = qG
	if qG != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
co:
	qH = 894
	Bn = Fn9383(m)
	a = m.M
	if Bn != 0 {
		uI = qH
		goto bk
	}
	qI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = qI
	qJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = qJ + 21106
	Bo = m.G26
	Bp = *(*int32)(unsafe.Add(a, uint32(Bo)))
	Bq = m.Env.PyErr_Format(m, Bp, qJ+41674, b+48)
	a = m.M
	Z = qH
	aa = qI
	goto c
gF:
	Bv = m.Env.PyObject_GetItem(m, X, qN)
	a = m.M
	aG = Bv
	goto gG
gJ:
	By = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	Bz = m.G37
	if By != Bz {
		goto cp
	}
	BA = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, aq)
	a = m.M
	if BA == 0 {
		goto cp
	}
	qX = *(*int32)(unsafe.Add(a, uint32(aq)))
	if qX <= 1073741823 {
		goto gK
	}
	ac = aq
ac:
	q1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < q1 {
		goto gL
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = q1 + 1
gL:
	ag = m.Env.PyDict_New(m)
	a = m.M
	if ag != 0 {
		goto gM
	}
	cy = 0
	ev = l4
	ew = b
	ex = i
	ey = 906
	ez = cy
	eA = f
	eB = cy
	eC = cy
	eD = ac
	eE = ap
	eF = X
	eG = cy
	eH = cy
	eI = f
	eJ = c
	eK = e
	eL = d
	eM = g
	eN = cy
	eO = cy
	goto M
gH:
	qO = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < qO {
		goto gN
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = qO + 1
gN:
	i0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i0
	Bw = m.G1
	Bx = *(*int32)(unsafe.Add(a, uint32(Bw)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aG
	aq = m.Env.PyObject_VectorcallMethod(m, Bx, b+112, int32(-2147483647), i0)
	a = m.M
	qP = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < qP {
		goto ad
	}
	i1 = qP + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = i1
	if i1 != 0 {
		qR = i1
		goto gO
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	qQ = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < qQ {
		goto ad
	}
	qR = qQ
gO:
	qS = qR + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = qS
	if qS != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ad:
	if aq != 0 {
		goto gJ
	}
	i2 = 0
	qT = i0
	qU = i2
	qV = i2
	qW = i2
	goto gI
cq:
	if 1073741823 < i5 {
		ac = ho
		goto ac
	}
	q0 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = q0
	if q0 != 0 {
		ac = ho
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	ac = ho
	goto ac
cp:
	qZ = m.Env.PySequence_List(m, aq)
	a = m.M
	if qZ != 0 {
		goto gP
	}
	i4 = 0
	vb = l4
	vc = 903
	vd = aq
	ve = ap
	vf = X
	vg = i4
	vh = i4
	vi = f
	vj = c
	vk = i4
	goto a0
gK:
	qY = qX + 1
	*(*int32)(unsafe.Add(a, uint32(aq))) = qY
	i5 = qY
	ho = aq
	goto cq
gP:
	BB = *(*int32)(unsafe.Add(a, uint32(aq)))
	i5 = BB
	ho = qZ
	goto cq
gM:
	q2 = 0
	q3 = 906
	q4 = m.G1
	BC = *(*int32)(unsafe.Add(a, uint32(q4)+uint32(_consts[269])))
	BD = *(*int32)(unsafe.Add(a, uint32(q4)+uint32(_consts[293])))
	BE = m.Env.PyDict_SetItem(m, ag, BC, BD)
	a = m.M
	if BE < q2 {
		q5 = q2
		goto gQ
	}
	i6 = 0
	BF = m.G1
	BG = *(*int32)(unsafe.Add(a, uint32(BF)+uint32(_consts[294])))
	BH = m.Env.PyDict_SetItem(m, ag, BG, ac)
	a = m.M
	if i6 <= BH {
		goto gR
	}
	q5 = i6
gQ:
	cz = 0
	aV = l4
	aW = ag
	aX = q3
	aY = cz
	aZ = cz
	a0 = f
	a1 = cz
	a2 = cz
	a3 = ac
	a4 = ap
	a5 = X
	a6 = cz
	a7 = cz
	a8 = f
	a9 = c
	ba = e
	bb = d
	bc = q5
	bd = cz
	goto f
gR:
	q6 = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if q6 == -1 {
		goto ce
	}
	d3 = m.Env.PyLong_FromSsize_t(m, q6)
	a = m.M
	if d3 == 0 {
		goto ce
	}
	q7 = 0
	BI = m.G1
	BJ = *(*int32)(unsafe.Add(a, uint32(BI)+uint32(_consts[295])))
	BK = m.Env.PyDict_SetItem(m, ag, BJ, d3)
	a = m.M
	if BK < q7 {
		rQ = q7
		rR = d3
		goto cf
	}
	q8 = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < q8 {
		goto cr
	}
	q9 = q8 + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = q9
	if q9 != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
cr:
	ra = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if ra == -1 {
		goto cg
	}
	d4 = m.Env.PyLong_FromSsize_t(m, ra)
	a = m.M
	if d4 == 0 {
		goto cg
	}
	rb = 0
	BL = m.G1
	BM = *(*int32)(unsafe.Add(a, uint32(BL)+uint32(_consts[296])))
	BN = m.Env.PyDict_SetItem(m, ag, BM, d4)
	a = m.M
	if BN < rb {
		rQ = rb
		rR = d4
		goto cf
	}
	rc = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < rc {
		goto cs
	}
	rd = rc + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = rd
	if rd != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	BO = m.G1
	BP = *(*int32)(unsafe.Add(a, uint32(BO)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ag
	re = 0
	hp = m.Env.PyObject_VectorcallMethod(m, BP, b+112, int32(-2147483646), re)
	a = m.M
	Fn9202(m, f)
	a = m.M
	rf = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < rf {
		goto ct
	}
	rg = rf + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = rg
	if rg != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ct:
	if hp == 0 {
		fE = 0
		jU = fE
		jV = 904
		jW = re
		jX = fE
		jY = fE
		jZ = fE
		j0 = fE
		j1 = ac
		j2 = ap
		j3 = X
		goto X
	}
	rh = *(*int32)(unsafe.Add(a, uint32(hp)))
	if !(rh <= 1073741823) {
		rL = 0
		rM = ac
		rN = ap
		rO = X
		goto ch
	}
	ri = rh + -1
	*(*int32)(unsafe.Add(a, uint32(hp))) = ri
	cA = 0
	if ri == cA {
		hu = l4
		hv = hp
		hw = cA
		hx = ac
		hy = ap
		hz = X
		hA = cA
		hB = cA
		hC = f
		hD = c
		goto r
	}
	k = l4
	n = cA
	o = ac
	p = ap
	s = X
	q = cA
	r = cA
	h = f
	t = c
	goto e
gs:
	rj = 913
	BT = m.G1
	BU = *(*int32)(unsafe.Add(a, uint32(BT)+uint32(_consts[297])))
	ca = Fn9222(m, BU)
	a = m.M
	if ca == 0 {
		je = rj
		jf = Q
		goto ae
	}
	BV = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	BW = m.G22
	if BV == BW {
		goto gS
	}
	fF = ca
	ro = -2147483646
	i9 = 0
	rp = b + 116
gT:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = i9
	hq = Fn9244(m, fF, rp, ro)
	a = m.M
	Fn9202(m, i9)
	a = m.M
	rq = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < rq {
		goto cu
	}
	rr = rq + -1
	*(*int32)(unsafe.Add(a, uint32(fF))) = rr
	if rr != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, fF)
	a = m.M
cu:
	ja = 0
	if hq == ja {
		Z = rj
		aa = ja
		goto c
	}
	rs = *(*int32)(unsafe.Add(a, uint32(hq)))
	if 1073741823 < rs {
		goto cv
	}
	rt = rs + -1
	*(*int32)(unsafe.Add(a, uint32(hq))) = rt
	if rt != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, hq)
	a = m.M
cv:
	BX = m.G1
	BY = *(*int32)(unsafe.Add(a, uint32(BX)+uint32(_consts[298])))
	ah = Fn9390(m, c, BY)
	a = m.M
	if ah != 0 {
		goto gU
	}
	Z = 915
	aa = ja
	goto c
cw:
	jg = 0
	rL = ah
	rM = jg
	rN = jg
	rO = jg
	goto ch
cx:
	hs = 0
	uY = hs
	uZ = rI
	u0 = rJ
	u1 = hs
	u2 = hs
	u3 = hs
	u4 = rK
	goto a2
ae:
	rI = je
	rJ = 0
	rK = jf
	goto cx
gS:
	i7 = *(*int32)(unsafe.Add(a, uint32(ca)+8))
	i8 = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	rk = *(*int32)(unsafe.Add(a, uint32(i8)))
	if 1073741823 < rk {
		goto gV
	}
	*(*int32)(unsafe.Add(a, uint32(i8))) = rk + 1
gV:
	rl = *(*int32)(unsafe.Add(a, uint32(i7)))
	if 1073741823 < rl {
		goto gW
	}
	*(*int32)(unsafe.Add(a, uint32(i7))) = rl + 1
gW:
	rm = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < rm {
		goto cy
	}
	rn = rm + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = rn
	if rn != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
cy:
	fF = i7
	ro = 3
	i9 = i8
	rp = b + 112
	goto gT
gU:
	BZ = m.G12
	if ah == BZ {
		goto cz
	}
	B0 = m.G11
	if ah == B0 {
		goto cz
	}
	B1 = m.G5
	if ah != B1 {
		goto gX
	}
cz:
	B2 = m.G12
	rw = base.B2i32(ah == B2)
gY:
	if rw == 0 {
		goto cw
	}
	rx = 917
	B3 = m.G1
	B4 = *(*int32)(unsafe.Add(a, uint32(B3)+uint32(_consts[299])))
	cb = Fn9222(m, B4)
	a = m.M
	if cb == 0 {
		je = rx
		jf = ah
		goto ae
	}
	B5 = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	B6 = m.G22
	if B5 == B6 {
		goto gZ
	}
	fG = cb
	rC = -2147483645
	jd = 0
	rD = b + 112 | 4
g0:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = jd
	hr = Fn9244(m, fG, rD, rC)
	a = m.M
	Fn9202(m, jd)
	a = m.M
	rE = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < rE {
		goto cA
	}
	rF = rE + -1
	*(*int32)(unsafe.Add(a, uint32(fG))) = rF
	if rF != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, fG)
	a = m.M
cA:
	if hr == 0 {
		je = rx
		jf = ah
		goto ae
	}
	rG = *(*int32)(unsafe.Add(a, uint32(hr)))
	if 1073741823 < rG {
		goto cw
	}
	rH = rG + -1
	*(*int32)(unsafe.Add(a, uint32(hr))) = rH
	aQ = 0
	if rH != 0 {
		k = l4
		n = ah
		o = aQ
		p = aQ
		s = aQ
		q = aQ
		r = aQ
		h = f
		t = c
		goto e
	}
	hu = l4
	hv = hr
	hw = ah
	hx = aQ
	hy = aQ
	hz = aQ
	hA = aQ
	hB = aQ
	hC = f
	hD = c
	goto r
gX:
	ru = 0
	rv = m.Env.PyObject_IsTrue(m, ah)
	a = m.M
	if ru <= rv {
		rw = rv
		goto gY
	}
	rI = 916
	rJ = ru
	rK = ah
	goto cx
gZ:
	jb = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	jc = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	ry = *(*int32)(unsafe.Add(a, uint32(jc)))
	if 1073741823 < ry {
		goto g1
	}
	*(*int32)(unsafe.Add(a, uint32(jc))) = ry + 1
g1:
	rz = *(*int32)(unsafe.Add(a, uint32(jb)))
	if 1073741823 < rz {
		goto g2
	}
	*(*int32)(unsafe.Add(a, uint32(jb))) = rz + 1
g2:
	rA = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < rA {
		goto cB
	}
	rB = rA + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = rB
	if rB != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
cB:
	fG = jb
	rC = 4
	jd = jc
	rD = b + 112
	goto g0
fP:
	rX = 104795
	goto fQ
e7:
	Ce = m.Env.PyObject_GetAttr(m, bv, r2)
	a = m.M
	cc = Ce
	goto e8
e9:
	r4 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < r4 {
		goto cC
	}
	r5 = r4 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = r5
	if r5 != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
cC:
	r6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r6 {
		goto cD
	}
	r7 = r6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r7
	if r7 != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
cD:
	d6 = m.Env.PySequence_List(m, l)
	a = m.M
	if d6 == 0 {
		uA = 886
		uB = 0
		goto bt
	}
	r8 = 0
	Cf = m.G1
	Cg = *(*int32)(unsafe.Add(a, uint32(Cf)+uint32(_consts[300])))
	Ch = m.Env.PyObject_SetItem(m, f, Cg, d6)
	a = m.M
	if !(r8 <= Ch) {
		j4 = 886
		j5 = d6
		j6 = l
		j7 = f
		j8 = cc
		j9 = r8
		goto W
	}
	r9 = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < r9 {
		goto cE
	}
	sa = r9 + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = sa
	if sa != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
cE:
	Ci = m.G1
	Cj = *(*int32)(unsafe.Add(a, uint32(Ci)+uint32(_consts[297])))
	cd = Fn9222(m, Cj)
	a = m.M
	if cd == 0 {
		goto bu
	}
	Ck = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	Cl = m.G22
	if Ck == Cl {
		goto g3
	}
	fH = cd
	sf = -2147483646
	sg = b + 116
	jj = 0
g4:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = jj
	ht = Fn9244(m, fH, sg, sf)
	a = m.M
	Fn9202(m, jj)
	a = m.M
	sh = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < sh {
		goto cF
	}
	si = sh + -1
	*(*int32)(unsafe.Add(a, uint32(fH))) = si
	if si != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, fH)
	a = m.M
cF:
	if ht == 0 {
		goto bu
	}
	sj = *(*int32)(unsafe.Add(a, uint32(ht)))
	if sj <= 1073741823 {
		goto g5
	}
	fI = 0
	k = l4
	n = fI
	o = fI
	p = fI
	s = fI
	q = fI
	r = l
	h = f
	t = cc
	goto e
g3:
	jh = *(*int32)(unsafe.Add(a, uint32(cd)+8))
	ji = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	sb = *(*int32)(unsafe.Add(a, uint32(ji)))
	if 1073741823 < sb {
		goto g6
	}
	*(*int32)(unsafe.Add(a, uint32(ji))) = sb + 1
g6:
	sc = *(*int32)(unsafe.Add(a, uint32(jh)))
	if 1073741823 < sc {
		goto g7
	}
	*(*int32)(unsafe.Add(a, uint32(jh))) = sc + 1
g7:
	sd = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < sd {
		goto cG
	}
	se = sd + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = se
	if se != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
cG:
	fH = jh
	sf = 3
	sg = b + 112
	jj = ji
	goto g4
g5:
	sk = sj + -1
	*(*int32)(unsafe.Add(a, uint32(ht))) = sk
	aR = 0
	if sk != 0 {
		k = l4
		n = aR
		o = aR
		p = aR
		s = aR
		q = aR
		r = l
		h = f
		t = cc
		goto e
	}
	hu = l4
	hv = ht
	hw = aR
	hx = aR
	hy = aR
	hz = aR
	hA = aR
	hB = l
	hC = f
	hD = cc
	goto r
cH:
	uz = 0
	u = k
	v = b
	w = uz
	x = i
	y = uw
	z = ux
	A = uy
	B = uz
	C = ad
	D = n
	E = o
	F = p
	G = s
	H = q
	I = r
	J = h
	K = j
	L = e
	N = d
	O = g
	goto a
cI:
	uw = uv
	ux = jq
	uy = 0
	goto cH
af:
	uu = 0
	kg = k
	kh = b
	ki = uu
	kj = i
	kk = jN
	kl = uu
	km = ad
	kn = n
	ko = o
	kp = p
	kq = s
	kr = q
	ks = r
	kt = h
	ku = j
	kv = e
	kw = d
	kx = g
	ky = R
	kz = jO
	goto O
ag:
	ur = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ur {
		goto cJ
	}
	us = ur + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = us
	if us != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
cJ:
	DD = Fn9383(m)
	a = m.M
	if DD != 0 {
		goto g8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jL
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jM
	DE = m.G1
	DF = m.G26
	DG = *(*int32)(unsafe.Add(a, uint32(DF)))
	DH = m.Env.PyErr_Format(m, DG, DE+41674, b+32)
	a = m.M
g8:
	ut = 0
	cH = k
	cI = jK
	cJ = 929
	cK = ut
	cL = ut
	cM = ad
	cN = n
	cO = o
	cP = p
	cQ = s
	cR = q
	cS = r
	cT = h
	cU = j
	cV = 0
	cW = d8
	goto h
cK:
	u = k
	v = b
	w = cf
	x = i
	y = uq
	z = 0
	A = tA
	B = cg
	C = ad
	D = n
	E = o
	F = p
	G = ch
	H = q
	I = r
	J = h
	K = j
	L = e
	N = d
	O = g
	goto a
e3:
	sl = 0
	sm = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if sl <= sm {
		so = sm
		goto e4
	}
	sn = 0
	ar = 919
	as = sl
	at = sn
	au = sn
	av = t
	goto d
e5:
	Cq = m.G1
	Cr = *(*int32)(unsafe.Add(a, uint32(Cq)+uint32(_consts[264])))
	bw = Fn9222(m, Cr)
	a = m.M
	if bw != 0 {
		goto g9
	}
	jl = 0
	ar = 923
	as = jl
	at = jl
	au = jl
	av = t
	goto d
e6:
	sp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < sp {
		goto ha
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = sp + 1
ha:
	*(*int32)(unsafe.Add(a, uint32(fJ)+16)) = h
	sq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < sq {
		goto hb
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = sq + 1
hb:
	*(*int32)(unsafe.Add(a, uint32(fJ)+20)) = d
	sr = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < sr {
		goto hc
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = sr + 1
hc:
	*(*int32)(unsafe.Add(a, uint32(fJ)+24)) = e
	fK = 0
	gP = k
	gQ = b
	gR = fK
	gS = fJ
	gT = fK
	gU = fK
	gV = fK
	gW = fK
	gX = n
	gY = o
	gZ = p
	g0 = s
	g1 = q
	g2 = r
	g3 = h
	g4 = t
	g5 = e
	g6 = d
	g7 = g
	goto u
g9:
	Cs = m.G1
	Ct = *(*int32)(unsafe.Add(a, uint32(Cs)+uint32(_consts[289])))
	fL = Fn9390(m, t, Ct)
	a = m.M
	if fL == 0 {
		vm = k
		vn = 923
		vo = bw
		vp = n
		vq = o
		vr = p
		vs = s
		vt = q
		vu = r
		vv = h
		vw = t
		vx = 0
		goto aZ
	}
	Cu = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	Cv = m.G22
	if Cu == Cv {
		goto hd
	}
	sw = b + 116
	jo = 0
	fM = bw
	sx = -2147483646
he:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = jo
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fL
	aS = Fn9244(m, fM, sw, sx)
	a = m.M
	Fn9202(m, jo)
	a = m.M
	sy = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < sy {
		goto cL
	}
	sz = sy + -1
	*(*int32)(unsafe.Add(a, uint32(fL))) = sz
	if sz != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, fL)
	a = m.M
cL:
	sA = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < sA {
		goto cM
	}
	sB = sA + -1
	*(*int32)(unsafe.Add(a, uint32(fM))) = sB
	if sB != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, fM)
	a = m.M
cM:
	fN = 0
	if aS != 0 {
		goto hf
	}
	sC = 0
	ar = 923
	as = fN
	at = sC
	au = sC
	av = t
	goto d
hd:
	jm = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	jn = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	ss = *(*int32)(unsafe.Add(a, uint32(jn)))
	if 1073741823 < ss {
		goto hg
	}
	*(*int32)(unsafe.Add(a, uint32(jn))) = ss + 1
hg:
	st = *(*int32)(unsafe.Add(a, uint32(jm)))
	if 1073741823 < st {
		goto hh
	}
	*(*int32)(unsafe.Add(a, uint32(jm))) = st + 1
hh:
	su = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < su {
		goto cN
	}
	sv = su + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = sv
	if sv != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
cN:
	sw = b + 112
	jo = jn
	fM = jm
	sx = 3
	goto he
hf:
	Cw = m.G12
	if aS == Cw {
		goto cO
	}
	Cx = m.G11
	if aS == Cx {
		goto cO
	}
	Cy = m.G5
	if aS != Cy {
		goto hi
	}
cO:
	Cz = m.G12
	sF = base.B2i32(aS == Cz)
hj:
	sG = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < sG {
		goto cP
	}
	sH = sG + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = sH
	if sH != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
cP:
	if sF == 0 {
		j = t
		goto cQ
	}
	CA = m.G1
	sI = *(*int32)(unsafe.Add(a, uint32(CA)+uint32(_consts[289])))
	CB = *(*int32)(unsafe.Add(a, uint32(t)+4))
	sJ = *(*int32)(unsafe.Add(a, uint32(CB)+72))
	if sJ == 0 {
		goto hk
	}
	CC = m.T0[sJ].(func(*base.Module, int32, int32) int32)(m, t, sI)
	a = m.M
	jp = CC
hl:
	if jp != 0 {
		goto hm
	}
	sK = 0
	ar = 924
	as = fN
	at = sK
	au = sK
	av = t
	goto d
hi:
	sD = 0
	sE = m.Env.PyObject_IsTrue(m, aS)
	a = m.M
	if sD <= sE {
		sF = sE
		goto hj
	}
	uJ = k
	uK = 923
	uL = sD
	uM = n
	uN = o
	uO = p
	uP = s
	uQ = q
	uR = r
	uS = h
	uT = t
	uU = aS
	goto a4
cQ:
	hE = 0
	CE = m.Env.PyObject_IsSubclass(m, j, g)
	a = m.M
	switch CE + 1 {
	case 0:
		u = k
		v = b
		w = hE
		x = i
		y = 926
		z = fN
		A = hE
		B = hE
		C = hE
		D = n
		E = o
		F = p
		G = s
		H = q
		I = r
		J = h
		K = j
		L = e
		N = d
		O = g
		goto a
	case 1:
		goto hn
	default:
	}
	ad = Fn9224(m, l2, j)
	a = m.M
	if ad != 0 {
		goto ho
	}
	sN = 0
	ar = 927
	as = fN
	at = sN
	au = sN
	av = j
	goto d
hk:
	CD = m.Env.PyObject_GetAttr(m, t, sI)
	a = m.M
	jp = CD
	goto hl
hm:
	sL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < sL {
		goto cR
	}
	sM = sL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = sM
	if sM != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
cR:
	j = jp
	goto cQ
hn:
	tR = 947
	C9 = m.G1
	Da = *(*int32)(unsafe.Add(a, uint32(C9)+uint32(_consts[301])))
	cj = Fn9222(m, Da)
	a = m.M
	if cj != 0 {
		goto hp
	}
	tS = 0
	ar = tR
	as = fN
	at = tS
	au = tS
	av = j
	goto d
ho:
	jq = 0
	sO = m.Env.PySequence_Contains(m, l6, j)
	a = m.M
	if !(jq <= sO) {
		uv = 928
		goto cI
	}
	if sO != 0 {
		goto hq
	}
	CF = m.G1
	CG = *(*int32)(unsafe.Add(a, uint32(CF)+uint32(_consts[283])))
	ce = Fn9222(m, CG)
	a = m.M
	if ce != 0 {
		goto hr
	}
	uv = 929
	goto cI
hs:
	C7 = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	C8 = m.G22
	if C7 == C8 {
		goto ht
	}
	fW = ci
	tJ = -2147483644
	jA = 0
	tK = b + 112 | 4
hu:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = jA
	ea = Fn9244(m, fW, tK, tJ)
	a = m.M
	Fn9202(m, jA)
	a = m.M
	tL = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741823 < tL {
		goto cS
	}
	tM = tL + -1
	*(*int32)(unsafe.Add(a, uint32(fW))) = tM
	if tM != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, fW)
	a = m.M
cS:
	tN = 0
	if ea != 0 {
		goto hv
	}
	u = k
	v = b
	w = fT
	x = i
	y = tE
	z = tN
	A = 0
	B = fU
	C = ad
	D = n
	E = o
	F = p
	G = fV
	H = q
	I = r
	J = h
	K = j
	L = e
	N = d
	O = g
	goto a
hw:
	uw = 942
	ux = 0
	uy = 0
	goto cH
cT:
	tE = 943
	C5 = m.G1
	C6 = *(*int32)(unsafe.Add(a, uint32(C5)+uint32(_consts[285])))
	ci = Fn9222(m, C6)
	a = m.M
	if ci != 0 {
		goto hs
	}
	u = k
	v = b
	w = fT
	x = i
	y = tE
	z = jq
	A = 0
	B = fU
	C = ad
	D = n
	E = o
	F = p
	G = fV
	H = q
	I = r
	J = h
	K = j
	L = e
	N = d
	O = g
	goto a
hq:
	C4 = m.Env.PySet_Add(m, e, ad)
	a = m.M
	if C4 == -1 {
		goto hw
	}
	tD = 0
	fT = tD
	fU = tD
	fV = s
	goto cT
hr:
	CH = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	CI = m.G22
	if CH == CI {
		goto hx
	}
	sT = -2147483647
	sU = b + 112 | 4
	hF = 0
	d7 = ce
hy:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = hF
	CJ = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(CJ)+uint32(_consts[290])))
	if cD == 0 {
		s1 = hF
		s2 = d7
		goto hz
	}
	sV = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < sV {
		goto hA
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = sV + 1
hA:
	R = m.Env.PyObject_Vectorcall(m, d7, sU, sT, cD)
	a = m.M
	Fn9202(m, hF)
	a = m.M
	sW = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < sW {
		goto cU
	}
	sX = sW + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = sX
	if sX != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
cU:
	sY = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < sY {
		goto cV
	}
	sZ = sY + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = sZ
	if sZ != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
cV:
	if R != 0 {
		goto hB
	}
	s0 = 0
	s1 = s0
	s2 = s0
hz:
	s3 = 0
	cX = k
	cY = b
	cZ = i
	c0 = 929
	c1 = s3
	c2 = s1
	c3 = ad
	c4 = n
	c5 = o
	c6 = p
	c7 = s
	c8 = q
	c9 = r
	da = h
	db = j
	dc = e
	dd = d
	de = g
	df = s3
	dg = s2
	goto i
hx:
	jr = *(*int32)(unsafe.Add(a, uint32(ce)+8))
	js = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	sP = *(*int32)(unsafe.Add(a, uint32(js)))
	if 1073741823 < sP {
		goto hC
	}
	*(*int32)(unsafe.Add(a, uint32(js))) = sP + 1
hC:
	sQ = *(*int32)(unsafe.Add(a, uint32(jr)))
	if 1073741823 < sQ {
		goto hD
	}
	*(*int32)(unsafe.Add(a, uint32(jr))) = sQ + 1
hD:
	sR = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < sR {
		goto cW
	}
	sS = sR + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = sS
	if sS != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
cW:
	sT = 2
	sU = b + 112
	hF = js
	d7 = jr
	goto hy
hB:
	s4 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	CK = m.G32
	if s4 == CK {
		goto hE
	}
	CL = m.G37
	if s4 != CL {
		goto hF
	}
	s5 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if s5 != 3 {
		fO = s5
		goto cX
	}
	s6 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	hG = *(*int32)(unsafe.Add(a, uint32(s6)))
	s7 = *(*int32)(unsafe.Add(a, uint32(hG)))
	if 1073741823 < s7 {
		jt = s6
		goto hG
	}
	*(*int32)(unsafe.Add(a, uint32(hG))) = s7 + 1
	CM = *(*int32)(unsafe.Add(a, uint32(R)+12))
	jt = CM
hG:
	hH = *(*int32)(unsafe.Add(a, uint32(jt)+4))
	s8 = *(*int32)(unsafe.Add(a, uint32(hH)))
	if 1073741823 < s8 {
		s9 = jt
		goto hH
	}
	*(*int32)(unsafe.Add(a, uint32(hH))) = s8 + 1
	CN = *(*int32)(unsafe.Add(a, uint32(R)+12))
	s9 = CN
hH:
	ju = *(*int32)(unsafe.Add(a, uint32(s9)+8))
	ta = *(*int32)(unsafe.Add(a, uint32(ju)))
	if ta <= 1073741823 {
		ti = ta
		tj = hH
		jx = ju
		tk = hG
		goto cY
	}
	fP = hH
	fQ = ju
	fR = hG
cZ:
	tl = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < tl {
		cf = fP
		cg = fQ
		ch = fR
		goto t
	}
	tm = tl + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = tm
	if tm == 0 {
		tt = fP
		tu = fQ
		tv = R
		tw = fR
		goto c0
	}
	cf = fP
	cg = fQ
	ch = fR
t:
	Fn9202(m, s)
	a = m.M
	C1 = m.G1
	hL = Fn9382(m, C1+879296, d, cf)
	a = m.M
	if hL != 0 {
		goto hI
	}
	tx = 0
	u = k
	v = b
	w = cf
	x = i
	y = 938
	z = tx
	A = tx
	B = cg
	C = ad
	D = n
	E = o
	F = p
	G = ch
	H = q
	I = r
	J = h
	K = j
	L = e
	N = d
	O = g
	goto a
c0:
	m.Env.X_Py_Dealloc(m, tv)
	a = m.M
	cf = tt
	cg = tu
	ch = tw
	goto t
hJ:
	tn = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < tn {
		goto c1
	}
	to = tn + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = to
	if to != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
c1:
	CV = m.G1
	CW = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	hK = *(*int32)(unsafe.Add(a, uint32(CW)+112))
	d8 = m.T0[hK].(func(*base.Module, int32) int32)(m, ai)
	a = m.M
	if d8 != 0 {
		goto hK
	}
	tp = 0
	jK = tp
	jL = tp
	jM = CV + 21106
	goto ag
c2:
	jN = 929
	jO = 0
	goto af
hF:
	ai = m.Env.PyObject_GetIter(m, R)
	a = m.M
	if ai != 0 {
		goto hJ
	}
	goto c2
cY:
	*(*int32)(unsafe.Add(a, uint32(jx))) = ti + 1
	fP = tj
	fQ = jx
	fR = tk
	goto cZ
hL:
	hI = *(*int32)(unsafe.Add(a, uint32(R)+16))
	tf = *(*int32)(unsafe.Add(a, uint32(hI)))
	if 1073741823 < tf {
		goto hM
	}
	*(*int32)(unsafe.Add(a, uint32(hI))) = tf + 1
hM:
	hJ = *(*int32)(unsafe.Add(a, uint32(R)+20))
	tg = *(*int32)(unsafe.Add(a, uint32(hJ)))
	if 1073741823 < tg {
		goto hN
	}
	*(*int32)(unsafe.Add(a, uint32(hJ))) = tg + 1
hN:
	jw = *(*int32)(unsafe.Add(a, uint32(R)+24))
	th = *(*int32)(unsafe.Add(a, uint32(jw)))
	if 1073741824 <= th {
		fP = hJ
		fQ = jw
		fR = hI
		goto cZ
	}
	ti = th
	tj = hJ
	jx = jw
	tk = hI
	goto cY
cX:
	if fO < 4 {
		goto hO
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	CO = m.G1
	CP = m.G26
	CQ = *(*int32)(unsafe.Add(a, uint32(CP)))
	CR = m.Env.PyErr_Format(m, CQ, CO+104471, b)
	a = m.M
	goto c2
hE:
	tb = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if tb == 3 {
		goto hL
	}
	fO = tb
	goto cX
hO:
	jv = 0
	tc = 929
	if fO < jv {
		jN = tc
		jO = jv
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fO
	td = m.G1
	if fO == 1 {
		goto hP
	}
	te = 21106
hQ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = td + te
	CS = m.G26
	CT = *(*int32)(unsafe.Add(a, uint32(CS)))
	CU = m.Env.PyErr_Format(m, CT, td+41674, b+16)
	a = m.M
	jN = tc
	jO = jv
	goto af
hP:
	te = 104795
	goto hQ
hK:
	CX = m.G1
	d9 = m.T0[hK].(func(*base.Module, int32) int32)(m, ai)
	a = m.M
	if d9 == 0 {
		jK = 0
		jL = 1
		jM = CX + 104795
		goto ag
	}
	CY = m.G1
	fS = m.T0[hK].(func(*base.Module, int32) int32)(m, ai)
	a = m.M
	if fS == 0 {
		jK = d9
		jL = 2
		jM = CY + 21106
		goto ag
	}
	tq = 0
	CZ = m.T0[hK].(func(*base.Module, int32) int32)(m, ai)
	a = m.M
	C0 = Fn9381(m, CZ, 3)
	a = m.M
	if !(tq <= C0) {
		aV = k
		aW = d9
		aX = 929
		aY = 0
		aZ = ai
		a0 = fS
		a1 = ad
		a2 = n
		a3 = o
		a4 = p
		a5 = s
		a6 = q
		a7 = r
		a8 = h
		a9 = j
		ba = e
		bb = d
		bc = tq
		bd = d8
		goto f
	}
	tr = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < tr {
		cf = d9
		cg = fS
		ch = d8
		goto t
	}
	ts = tr + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ts
	if ts != 0 {
		cf = d9
		cg = fS
		ch = d8
		goto t
	}
	tt = d9
	tu = fS
	tv = ai
	tw = d8
	goto c0
hI:
	ty = *(*int32)(unsafe.Add(a, uint32(hL)))
	if 1073741823 < ty {
		goto c3
	}
	tz = ty + -1
	*(*int32)(unsafe.Add(a, uint32(hL))) = tz
	if tz != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, hL)
	a = m.M
c3:
	tA = 0
	C2 = m.Env.PyDict_SetItem(m, d, ad, ch)
	a = m.M
	if !(tA <= C2) {
		uq = 939
		goto cK
	}
	C3 = m.G1
	hM = Fn9382(m, C3+879316, e, cg)
	a = m.M
	if hM == 0 {
		uq = 940
		goto cK
	}
	tB = *(*int32)(unsafe.Add(a, uint32(hM)))
	if 1073741823 < tB {
		goto c4
	}
	tC = tB + -1
	*(*int32)(unsafe.Add(a, uint32(hM))) = tC
	if tC != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, hM)
	a = m.M
c4:
	fT = cf
	fU = cg
	fV = ch
	goto cT
ht:
	jy = *(*int32)(unsafe.Add(a, uint32(ci)+8))
	jz = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	tF = *(*int32)(unsafe.Add(a, uint32(jz)))
	if 1073741823 < tF {
		goto hR
	}
	*(*int32)(unsafe.Add(a, uint32(jz))) = tF + 1
hR:
	tG = *(*int32)(unsafe.Add(a, uint32(jy)))
	if 1073741823 < tG {
		goto hS
	}
	*(*int32)(unsafe.Add(a, uint32(jy))) = tG + 1
hS:
	tH = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < tH {
		goto c5
	}
	tI = tH + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = tI
	if tI != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
c5:
	fW = jy
	tJ = 5
	jA = jz
	tK = b + 112
	goto hu
hv:
	fX = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if fX == 0 {
		u = k
		v = b
		w = fT
		x = i
		y = 944
		z = tN
		A = ea
		B = fU
		C = ad
		D = n
		E = o
		F = p
		G = fV
		H = q
		I = r
		J = h
		K = j
		L = e
		N = d
		O = g
		goto a
	}
	tO = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < tO {
		goto hT
	}
	*(*int32)(unsafe.Add(a, uint32(ea))) = tO + 1
hT:
	*(*int32)(unsafe.Add(a, uint32(fX)+16)) = ea
	tP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < tP {
		goto hU
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = tP + 1
hU:
	*(*int32)(unsafe.Add(a, uint32(fX)+20)) = d
	tQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < tQ {
		goto hV
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = tQ + 1
hV:
	*(*int32)(unsafe.Add(a, uint32(fX)+24)) = e
	gP = k
	gQ = b
	gR = fT
	gS = fX
	gT = 0
	gU = ea
	gV = fU
	gW = ad
	gX = n
	gY = o
	gZ = p
	g0 = fV
	g1 = q
	g2 = r
	g3 = h
	g4 = j
	g5 = e
	g6 = d
	g7 = g
	goto u
hp:
	Db = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	Dc = m.G22
	if Db == Dc {
		goto hW
	}
	fY = cj
	tX = -2147483647
	tY = b + 116
	jD = 0
hX:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = jD
	Y = Fn9244(m, fY, tY, tX)
	a = m.M
	Fn9202(m, jD)
	a = m.M
	tZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	if 1073741823 < tZ {
		goto c6
	}
	t0 = tZ + -1
	*(*int32)(unsafe.Add(a, uint32(fY))) = t0
	if t0 != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, fY)
	a = m.M
c6:
	if Y != 0 {
		goto hY
	}
	jI = tR
	jJ = 0
c7:
	ar = jI
	as = jJ
	at = 0
	au = 0
	av = j
	goto d
hW:
	jB = *(*int32)(unsafe.Add(a, uint32(cj)+8))
	jC = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	tT = *(*int32)(unsafe.Add(a, uint32(jC)))
	if 1073741823 < tT {
		goto hZ
	}
	*(*int32)(unsafe.Add(a, uint32(jC))) = tT + 1
hZ:
	tU = *(*int32)(unsafe.Add(a, uint32(jB)))
	if 1073741823 < tU {
		goto h0
	}
	*(*int32)(unsafe.Add(a, uint32(jB))) = tU + 1
h0:
	tV = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < tV {
		goto c8
	}
	tW = tV + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = tW
	if tW != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
c8:
	fY = jB
	tX = 2
	tY = b + 112
	jD = jC
	goto hX
hY:
	Dd = m.G5
	if Y == Dd {
		goto ah
	}
	De = m.G12
	if Y == De {
		goto h1
	}
	Df = m.G11
	if Y != Df {
		goto h2
	}
h1:
	Dg = m.G12
	t3 = base.B2i32(Y == Dg)
h3:
	if t3 != 0 {
		goto ah
	}
	Dh = m.G1
	Di = *(*int32)(unsafe.Add(a, uint32(Dh)+uint32(_consts[302])))
	cE = Fn9222(m, Di)
	a = m.M
	if cE != 0 {
		goto h4
	}
	jI = 948
	jJ = Y
	goto c7
ah:
	jF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Dn = m.G25
	if jF != Dn {
		goto h5
	}
	ug = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ug {
		cG = l0
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ug + 1
	cG = l0
c9:
	Dz = m.G1
	DA = *(*int32)(unsafe.Add(a, uint32(Dz)+uint32(_consts[303])))
	f0 = m.Env.PyUnicode_Concat(m, DA, cG)
	a = m.M
	if f0 != 0 {
		goto h6
	}
	uh = 0
	v2 = k
	v3 = cG
	v4 = 951
	v5 = Y
	v6 = uh
	v7 = n
	v8 = o
	v9 = p
	wa = s
	wb = q
	wc = r
	wd = h
	we = j
	wf = e
	wg = d
	wh = uh
	goto dj
h2:
	t1 = 0
	t2 = m.Env.PyObject_IsTrue(m, Y)
	a = m.M
	if t1 <= t2 {
		t3 = t2
		goto h3
	}
	ar = 948
	as = Y
	at = t1
	au = 0
	av = j
	goto d
h4:
	Dj = m.G1
	t4 = *(*int32)(unsafe.Add(a, uint32(Dj)+uint32(_consts[304])))
	Dk = *(*int32)(unsafe.Add(a, uint32(j)+4))
	t5 = *(*int32)(unsafe.Add(a, uint32(Dk)+72))
	if t5 == 0 {
		goto h7
	}
	Dl = m.T0[t5].(func(*base.Module, int32, int32) int32)(m, j, t4)
	a = m.M
	cF = Dl
h8:
	if cF != 0 {
		goto h9
	}
	jE = 0
	kg = k
	kh = b
	ki = jE
	kj = i
	kk = 948
	kl = Y
	km = jE
	kn = n
	ko = o
	kp = p
	kq = s
	kr = q
	ks = r
	kt = h
	ku = j
	kv = e
	kw = d
	kx = g
	ky = cE
	kz = jE
	goto O
h7:
	Dm = m.Env.PyObject_GetAttr(m, j, t4)
	a = m.M
	cF = Dm
	goto h8
h9:
	t6 = 0
	t7 = m.Env.PySequence_Contains(m, cF, cE)
	a = m.M
	if !(t6 <= t7) {
		ev = k
		ew = b
		ex = i
		ey = 948
		ez = Y
		eA = cF
		eB = t6
		eC = n
		eD = o
		eE = p
		eF = s
		eG = q
		eH = r
		eI = h
		eJ = j
		eK = e
		eL = d
		eM = g
		eN = cE
		eO = 0
		goto M
	}
	t8 = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < t8 {
		goto da
	}
	t9 = t8 + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = t9
	if t9 != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
da:
	ua = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < ua {
		goto db
	}
	ub = ua + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = ub
	if ub != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
db:
	if t7 != 1 {
		goto ah
	}
	fZ = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if fZ == 0 {
		uc = 0
		ar = 949
		as = Y
		at = uc
		au = uc
		av = j
		goto d
	}
	ud = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ud {
		goto ia
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ud + 1
ia:
	*(*int32)(unsafe.Add(a, uint32(fZ)+16)) = h
	ue = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ue {
		goto ib
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ue + 1
ib:
	*(*int32)(unsafe.Add(a, uint32(fZ)+20)) = d
	uf = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < uf {
		goto ic
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = uf + 1
ic:
	*(*int32)(unsafe.Add(a, uint32(fZ)+24)) = e
	hN = 0
	dh = k
	di = b
	dj = hN
	dk = fZ
	dl = Y
	dm = hN
	dn = hN
	do = hN
	dp = n
	dq = o
	dr = p
	ds = s
	dt = q
	du = r
	dv = h
	dw = j
	dx = e
	dy = d
	dz = g
	goto l
h5:
	Do = m.G24
	if jF != Do {
		goto id
	}
	Dp = m.G24
	Dq = *(*int32)(unsafe.Add(a, uint32(Dp)+44))
	Dr = m.T0[Dq].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	hO = Dr
dc:
	if hO != 0 {
		cG = hO
		goto c9
	}
	jI = 951
	jJ = Y
	goto c7
id:
	Ds = m.G23
	if jF == Ds {
		Dt = m.G23
		Du = *(*int32)(unsafe.Add(a, uint32(Dt)+44))
		Dv = m.T0[Du].(func(*base.Module, int32) int32)(m, l0)
		a = m.M
		hO = Dv
		goto dc
	}
	Dw = m.G1
	Dx = *(*int32)(unsafe.Add(a, uint32(Dw)+uint32(_consts[274])))
	Dy = m.Env.PyObject_Format(m, l0, Dx)
	a = m.M
	hO = Dy
	goto dc
h6:
	ui = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < ui {
		goto dd
	}
	uj = ui + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = uj
	if uj != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
dd:
	jG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = jG
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f0
	DB = m.G26
	DC = *(*int32)(unsafe.Add(a, uint32(DB)))
	f1 = Fn9244(m, DC, b+116, -2147483647)
	a = m.M
	Fn9202(m, jG)
	a = m.M
	uk = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < uk {
		goto de
	}
	ul = uk + -1
	*(*int32)(unsafe.Add(a, uint32(f0))) = ul
	if ul != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, f0)
	a = m.M
de:
	um = 951
	if f1 == 0 {
		jH = jG
		goto ai
	}
	f2 = 0
	Fn9271(m, f1, f2, f2)
	a = m.M
	un = *(*int32)(unsafe.Add(a, uint32(f1)))
	if 1073741823 < un {
		jH = f2
		goto ai
	}
	uo = un + -1
	*(*int32)(unsafe.Add(a, uint32(f1))) = uo
	if uo != 0 {
		jH = f2
		goto ai
	}
	m.Env.X_Py_Dealloc(m, f1)
	a = m.M
	ar = um
	as = Y
	at = f2
	au = 0
	av = j
	goto d
ai:
	ar = um
	as = Y
	at = jH
	au = 0
	av = j
	goto d
dl:
	kg = eP
	kh = eQ
	ki = 0
	kj = eR
	kk = eS
	kl = eT
	km = eU
	kn = eV
	ko = eW
	kp = eX
	kq = eY
	kr = eZ
	ks = e0
	kt = e1
	ku = e2
	kv = e3
	kw = e4
	kx = e5
	ky = e6
	kz = e7
	goto O
}
