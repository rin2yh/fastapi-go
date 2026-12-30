//go:build !arm64 && !amd64

package p20

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p19"
	"unsafe"
)

func Fn515(m *base.Module, l0 int32) int32 {
	Fn509(m, l0)
	return 0
}
func Fn5388(m *base.Module, l0 int32) int32 {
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
	gp = m.Env.PyImport_AddModuleRef(m, gn+19681)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[2]))) = gp
	if gp == 0 {
		aw = dV
		goto i
	}
	gq = m.G1
	gr = m.Env.PyImport_AddModuleRef(m, gq+63466)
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
	rD = m.Env.PyObject_SetAttrString(m, rB, eP+95811, rC)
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eR + 26678
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eR + 54375
	gu = b + 48
	rF = m.Env.PyOS_snprintf(m, gu, int32(200), eR+72655, b+gt)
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
	gy = m.Env.PyBytes_FromStringAndSize(m, gx+125320, eU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[5]))) = gy
	if gy == eU {
		aw = eU
		goto i
	}
	eV = 0
	gz = m.G1
	gA = m.Env.PyUnicode_FromStringAndSize(m, gz+125320, eV)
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
	rJ = int32(*(*uint8)(unsafe.Add(a, uint32(rI+386832+eX))))
	bL = gC
	dW = rJ | 65280
	a9 = eX + 1
cn:
	if dW&1 == 0 {
		goto co
	}
	rK = m.G1
	rL = int32(*(*uint8)(unsafe.Add(a, uint32(rK+386832+a9))))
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
	m.Env.PyErr_SetString(m, rA, ry+121081)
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
	Fn5410(m, gh+26673, c, gh+2478)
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
	rQ = int32(*(*uint16)(unsafe.Add(a, uint32(rP+385168+d0))))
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
	gF = rM + 386832 + a9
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
	rO = int32(*(*uint8)(unsafe.Add(a, uint32(rN+386832+a9+2))))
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
	m.Env.PyErr_SetString(m, D1, DZ+71636)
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
	rT = int32(*(*uint16)(unsafe.Add(a, uint32(gN+386752+d3+80))))
	gO = rT & 2047
	gP = m.Env.PyBytes_FromStringAndSize(m, cA+e5, gO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gN+997524+d3+1944))) = gP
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
	*(*int32)(unsafe.Add(a, uint32(rS+997524+d0+292))) = d2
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
	rV = *(*int32)(unsafe.Add(a, uint32(rU+997524+e8)))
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
	g1 = Fn5389(m, 0, g0+845248, cC)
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
	g5 = Fn5389(m, r6, e9+845336, 0)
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
	sf = m.Env.PyDict_GetItemString(m, fb, se+26678)
	a = m.M
	if sf != 0 {
		goto cK
	}
	g6 = m.G1
	sg = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[0])))
	sh = m.Env.PyDict_SetItemString(m, fb, g6+26678, sg)
	a = m.M
	if sh < 0 {
		goto f
	}
cK:
	si = Fn5390(m)
	a = m.M
	if si < 0 {
		goto f
	}
	sj = Fn5391(m)
	a = m.M
	if sj < 0 {
		goto f
	}
	sk = Fn5392(m)
	a = m.M
	if sk < 0 {
		goto f
	}
	sl = Fn5393(m)
	a = m.M
	if sl < 0 {
		goto f
	}
	sm = Fn5394(m)
	a = m.M
	if sm < 0 {
		goto f
	}
	sn = Fn5395(m)
	a = m.M
	if sn < 0 {
		goto f
	}
	so = Fn5396(m)
	a = m.M
	if so < 0 {
		goto f
	}
	sp = Fn5397(m)
	a = m.M
	if sp < 0 {
		goto f
	}
	sq = Fn5398(m)
	a = m.M
	if sq < 0 {
		goto f
	}
	aO = 1
	sr = Fn5399(m)
	a = m.M
	if sr < 0 {
		aw = aO
		goto i
	}
	cD = 0
	ss = m.G1
	st = *(*int32)(unsafe.Add(a, uint32(ss)+uint32(_consts[15])))
	bM = Fn5400(m, st, cD, cD, cD, cD)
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
	bN = Fn5400(m, sy, cE, cE, cE, cE)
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
	ag = Fn5400(m, sE, b+48, 2, fd, fd)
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
	bO = Fn5401(m, ag, hf)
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
	bP = Fn5401(m, ag, he)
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
	ba = Fn5400(m, sM, b+48, 1, fe, fe)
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
	bQ = Fn5401(m, ba, hq)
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
	ah = Fn5400(m, sT, b+48, 2, fg, fg)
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
	bR = Fn5401(m, ah, hy)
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
	bS = Fn5401(m, ah, hx)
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
	bb = Fn5400(m, s1, b+48, 1, fh, fh)
	a = m.M
	if bb == 0 {
		c = 10
		d = 1
		goto a
	}
	hI = 10
	s2 = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(s2)+uint32(_consts[25])))
	bT = Fn5401(m, bb, hJ)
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
	D = Fn5400(m, ta, b+48, 4, fi, fi)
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
	bU = Fn5401(m, D, hS)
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
	bV = Fn5401(m, D, hR)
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
	bW = Fn5401(m, D, hQ)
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
	bX = Fn5401(m, D, hP)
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
	bc = Fn5400(m, to, b+48, 1, fj, fj)
	a = m.M
	if bc == 0 {
		c = 13
		d = 1
		goto a
	}
	h8 = 13
	tp = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(tp)+uint32(_consts[32])))
	bY = Fn5401(m, bc, h9)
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
	E = Fn5400(m, tv, b+48, 4, fk, fk)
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
	bZ = Fn5401(m, E, ij)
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
	b0 = Fn5401(m, E, ii)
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
	b1 = Fn5401(m, E, ih)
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
	b2 = Fn5401(m, E, ig)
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
	bd = Fn5400(m, tJ, b+48, 1, fl, fl)
	a = m.M
	if bd == 0 {
		c = 15
		d = 1
		goto a
	}
	iz = 15
	tK = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(tK)+uint32(_consts[39])))
	b3 = Fn5401(m, bd, iA)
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
	be = Fn5400(m, tP, b+48, 1, fm, fm)
	a = m.M
	if be == 0 {
		c = 16
		d = 1
		goto a
	}
	iH = 16
	tQ = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(tQ)+uint32(_consts[41])))
	b4 = Fn5401(m, be, iI)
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
	bf = Fn5400(m, tV, b+48, 1, fn, fn)
	a = m.M
	if bf == 0 {
		c = 18
		d = 1
		goto a
	}
	iP = 18
	tW = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(tW)+uint32(_consts[43])))
	b5 = Fn5401(m, bf, iQ)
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
	bg = Fn5400(m, t1, b+48, 1, fo, fo)
	a = m.M
	if bg == 0 {
		c = 19
		d = 1
		goto a
	}
	iX = 19
	t2 = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(t2)+uint32(_consts[45])))
	b6 = Fn5401(m, bg, iY)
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
	bh = Fn5400(m, t7, b+48, 1, t8, 2)
	a = m.M
	if bh == 0 {
		c = 21
		d = 1
		goto a
	}
	i4 = 21
	t9 = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(t9)+uint32(_consts[47])))
	b7 = Fn5401(m, bh, i5)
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
	ai = Fn5400(m, uf, b+48, 2, ug, 1)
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
	b8 = Fn5401(m, ai, jd)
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
	b9 = Fn5401(m, ai, jc)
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
	bi = Fn5400(m, uo, b+48, jm, up, jm)
	a = m.M
	if bi == 0 {
		c = 23
		d = 1
		goto a
	}
	jn = 23
	uq = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(uq)+uint32(_consts[54])))
	ca = Fn5401(m, bi, jo)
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
	bj = Fn5400(m, uv, b+48, ju, uw, ju)
	a = m.M
	if bj == 0 {
		c = 24
		d = 1
		goto a
	}
	jv = 24
	ux = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(ux)+uint32(_consts[57])))
	cb = Fn5401(m, bj, jw)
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
	aj = Fn5400(m, uB, b+48, 2, uC, 1)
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
	cc = Fn5401(m, aj, jE)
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
	cd = Fn5401(m, aj, jD)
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
	bk = Fn5400(m, uK, b+48, jN, uL, jN)
	a = m.M
	if bk == 0 {
		c = 26
		d = 1
		goto a
	}
	jO = 26
	uM = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(uM)+uint32(_consts[64])))
	ce = Fn5401(m, bk, jP)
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
	bl = Fn5400(m, uR, b+48, jV, uS, jV)
	a = m.M
	if bl == 0 {
		c = 27
		d = 1
		goto a
	}
	jW = 27
	uT = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(uT)+uint32(_consts[67])))
	cf = Fn5401(m, bl, jX)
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
	Q = Fn5400(m, u0, b+48, 3, u1, 1)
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
	ch = Fn5401(m, Q, j5)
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
	ci = Fn5401(m, Q, j4)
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
	cj = Fn5401(m, Q, j3)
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
	ak = Fn5402(m, vc)
	a = m.M
	if ak == 0 {
		c = 30
		d = 1
		goto a
	}
	vd = m.G18
	if ak == vd {
		goto a5
	}
	ve = m.G17
	if ak == ve {
		goto a5
	}
	vf = m.G5
	if ak != vf {
		goto cS
	}
a5:
	vg = m.G18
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
	bm = Fn5400(m, vi, b+48, 1, fw, fw)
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
	cr = Fn5402(m, vW)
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
	ck = Fn5401(m, bm, ko)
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
	al = Fn5400(m, vp, b+48, ku, vq, ku)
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
	cl = Fn5401(m, al, kx)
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
	cm = Fn5401(m, al, kw)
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
	bn = Fn5400(m, vy, b+48, 1, vz, 2)
	a = m.M
	if bn == 0 {
		c = 34
		d = 1
		goto a
	}
	kG = 34
	vA = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(vA)+uint32(_consts[81])))
	cn = Fn5401(m, bn, kH)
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
	am = Fn5400(m, vG, b+48, 2, vH, 1)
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
	co = Fn5401(m, am, kP)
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
	cp = Fn5401(m, am, kO)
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
	bo = Fn5400(m, vP, b+48, kY, vQ, kY)
	a = m.M
	if bo == 0 {
		c = 36
		d = 1
		goto a
	}
	kZ = 36
	vR = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(vR)+uint32(_consts[88])))
	cq = Fn5401(m, bo, k0)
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
	H = Fn5403(m, z)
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
	aa = Fn5404(m, H)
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
	R = Fn5405(m, aa, H, lc, lc, vX, vY)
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
	v0 = m.Env.PyDict_SetItemString(m, R, vZ+96764, z)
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
	v2 = m.G16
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
	bp = Fn5406(m, aa, v6, H, R)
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
	v = Fn5405(m, fC, wb, lw, lw, wc, fC)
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
	wk = m.G16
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
	Z = Fn5406(m, wq, wp, wo, v)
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
	aR = Fn5402(m, wt)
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
	lL = m.G18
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
	cs = Fn5407(m, cI, b+52, -2147483647)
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
	p = Fn5405(m, l3, wC, l4, l4, wD, wE)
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
	w1 = m.G16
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
	ac = Fn5406(m, w7, w6, w5, p)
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
	aT = Fn5402(m, xa)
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
	mu = m.G18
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
	ct = Fn5407(m, cJ, b+52, -2147483647)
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
	aU = Fn5408(m, cK+844976, xp, xq, xr, xs)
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
	aV = Fn5402(m, xy)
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
	bu = Fn5408(m, cM+844992, xC, xD, xE, xF)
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
	cu = Fn5407(m, aV, b+52, -2147483647)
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
	aW = Fn5408(m, cO+845008, xZ, x0, x1, x2)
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
	az = Fn5408(m, cR+845024, yj, yk, yl, ym)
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
	aX = Fn5408(m, cT+845040, yB, yC, yD, yE)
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
	aY = Fn5408(m, cV+845056, yS, yT, yU, yV)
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
	aZ = Fn5408(m, cY+845072, zc, zd, ze, zf)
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
	bw = Fn5402(m, Ad)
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
	bx = Fn5408(m, c0+845088, Ah, Ai, Aj, Ak)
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
	cw = Fn5407(m, bw, b+52, -2147483647)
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
	aA = Fn5408(m, c2+845104, AP, AQ, AR, AS)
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
	a1 = Fn5408(m, c3+845120, Bc, Bd, Be, Bf)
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
	V = Fn5408(m, c5+845136, BC, BD, BE, BF)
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
	o5 = Fn5402(m, BK)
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
	*(*int32)(unsafe.Add(a, uint32(V)+72)) = BM + 2844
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
	aC = Fn5408(m, c7+845152, Cd, Ce, Cf, Cg)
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
	a2 = Fn5408(m, c8+845168, CA, CB, CC, CD)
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
	a3 = Fn5408(m, da+845184, CO, CP, CQ, CR)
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
	a4 = Fn5408(m, dc+845200, C2, C3, C4, C5)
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
	a5 = Fn5408(m, de+845216, Dg, Dh, Di, Dj)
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
	Du = m.G17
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
	aD = Fn5408(m, dg+845232, DO, DP, DQ, DR)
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
	m.Env.PyErr_SetString(m, D9, D7+26673)
	a = m.M
	goto l
cr:
	rv = 0
	goto cs
}
func Fn6027(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a3, dB, b, a4, R, a5, as, a6, at, a7, au, a8, dC, dD, av, a9 int32
	var aw, ba, ax, bb, S, dE, dF, dG, dH, dI, bc, bd, ay, az, dJ, aA int32
	var aB, w, x, dK, dL, dM, dN, be, h, aC, aD, aE, dO, bf, j, dP int32
	var aF, u, dQ, bg, aG, bh, aH, bi, dR, T, f, g, bj, dS, aI, dT int32
	var G, bk, bl, dU, dV, dW, bm, k, dX, bn, dY, bo, dZ, d0, i, bp int32
	var bq, d1, br, d2, bs, d3, d4, l, d5, bt, d6, bu, d7, d8, v, bv int32
	var bw, d9, ea, U, aJ, bx, by, bz, bA, y, H, bB, bC, z, bD, bE int32
	var bF, bG, bH, bI, bJ, bK, V, bL, bM, bN, bO, bP, bQ, W, bR, bS int32
	var X, Y, bT, bU, A, Z, bV, bW, aa, bX, bY, r, aK, bZ, B, b0 int32
	var C, b1, n, c, b2, eb, aL, ec, I, b3, b4, ed, ee, ef, b5, o int32
	var eg, b6, eh, b7, ei, ej, d, b8, b9, ek, el, em, en, ca, eo, cb int32
	var aM, cc, aN, aO, cd, ce, aP, cf, ep, J, cg, aQ, aR, ch, eq, ci int32
	var aS, D, er, es, et, ab, aT, cj, aU, ck, eu, cl, aV, cm, ev, cn int32
	var K, aW, ew, ac, co, cp, ex, ey, ad, cq, cr, cs, ct, cu, cv, E int32
	var ae, ez, aX, eA, L, cw, cx, eB, eC, eD, cy, p, eE, cz, eF, cA int32
	var eG, eH, q, cB, cC, cD, eI, eJ, aY, aZ, cE, cF, cG, cH, F, cI int32
	var N, cJ, af, cK, cL, cM, cN, cO, cP, cQ, a0, cR, cS, a1, cT, cU int32
	var a2, cV, cW, cX, ag, cY, cZ, c0, c1, c2, c3, c4, c5, s, t, O int32
	var c6, ah, c7, c8, c9, da, db, dc, ai, dd, de, df, dg, aj, dh, di int32
	var ak, dj, dk, dl, dm, dn, e, al, do, dp, am, dq, dr, an, ds, dt int32
	var P, ao, eK, eL, eM, ap, du, dv, aq, dw, dx, ar, dy, dz, dA, Q int32
	var eN, eO int64
	_, _, _ = dG, ey, eM
	a3 = 0
	dB = m.G0
	b = dB - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	a4 = m.G1
	eN = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eO
	if l3 == a3 {
		goto N
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto f
	}
	if R == 0 {
		goto N
	}
	a5 = l1 + l2<<2
	switch l2 {
	case 0:
		goto ao
	case 1:
		goto O
	case 2:
		goto P
	case 3:
		goto ap
	default:
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = S + 49199
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S + 27635
	dE = m.G15
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.Env.PyErr_Format(m, dF, S+124861, b)
	a = m.M
g:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aq == 0 {
		goto l
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dw {
		goto l
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dx
	if dx != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
l:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ar == 0 {
		goto m
	}
	dy = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dy {
		goto m
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dz
	if dz != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
m:
	dA = m.G1
	Fn5700(m, dA+49148, 801, dA+3818)
	a = m.M
	Q = 0
h:
	m.G0 = b + 112
	return Q
f:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ap == 0 {
		goto g
	}
	du = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < du {
		goto g
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dv
	if dv != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto g
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ao + 49199
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ao + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ao + 27635
	eK = m.G15
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = m.Env.PyErr_Format(m, eL, ao+124861, b+32)
	a = m.M
	goto f
ar:
	P = x + 2
	goto b
as:
	P = x + 3
	goto b
at:
	P = l2 + az
	goto b
i:
	h = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aE
	dO = m.G5
	if aD != dO {
		goto au
	}
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bf {
		e = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bf + 1
	e = h
a:
	al = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if al == 0 {
		goto n
	}
	do = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < do {
		goto n
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dp
	if dp != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
n:
	am = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if am == 0 {
		goto o
	}
	dq = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dq {
		goto o
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dr
	if dr != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
o:
	an = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if an == 0 {
		Q = e
		goto h
	}
	ds = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ds {
		Q = e
		goto h
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dt
	if dt != 0 {
		Q = e
		goto h
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	Q = e
	goto h
Q:
	bc = 3
	bd = l2 & bc
	if bd == bc {
		aB = l2
		goto av
	}
	ay = b + 64 + l2<<2
	az = 0
aw:
	dJ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if dJ == 0 {
		goto at
	}
	aA = az + 1
	if bd^aA != 3 {
		ay = ay + 4
		az = aA
		goto aw
	}
	aB = l2 + aA
av:
	if uint32(l2) < 3 {
		goto i
	}
	w = b + 64 + aB<<2
	x = aB
ax:
	dK = *(*int32)(unsafe.Add(a, uint32(w)))
	if dK == 0 {
		P = x
		goto b
	}
	dL = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if dL != 0 {
		goto ay
	}
	P = x + 1
	goto b
ao:
	dH = m.G1
	dI = Fn5903(m, l3, a5, b+80, b+64, l2, R, dH+49199)
	a = m.M
	if dI < 0 {
		goto f
	}
	goto Q
N:
	if l2 != 3 {
		goto aq
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a9 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a9 + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ba {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = ba + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bb {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bb + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ax
	goto i
O:
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a8 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a8 + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	dC = m.G1
	dD = Fn5903(m, l3, a5, b+80, b+64, l2, R, dC+49199)
	a = m.M
	if dD < 0 {
		goto f
	}
	if 2 < uint32(l2) {
		goto i
	}
	goto Q
P:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a7 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a7 + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = at
	goto O
ap:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < a6 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = a6 + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = as
	goto P
ay:
	dM = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if dM == 0 {
		goto ar
	}
	dN = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if dN == 0 {
		goto as
	}
	be = x + 4
	if be != 3 {
		w = w + 16
		x = be
		goto ax
	}
	goto i
au:
	j = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dP = *(*int32)(unsafe.Add(a, uint32(j)+92))
	aF = dP
aF:
	u = *(*int32)(unsafe.Add(a, uint32(aF)))
	if u == 0 {
		goto aG
	}
	dQ = m.G5
	if u != dQ {
		goto aH
	}
aG:
	bg = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if bg != 0 {
		aF = bg
		goto aF
	}
	aG = 0
	T = aG
	f = aG
	g = aG
aI:
	bj = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[220])))
	aI = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[221])))
	dT = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, dS, aI, dT)
	a = m.M
	if G == 0 {
		goto aJ
	}
	bk = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bk {
		k = G
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bk + 1
	k = G
R:
	dX = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[222])))
	dY = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(dY)+72))
	if bo == 0 {
		goto aK
	}
	dZ = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, k, bn)
	a = m.M
	i = dZ
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = i
	if i != 0 {
		goto aM
	}
	X = k
	Y = 807
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	bT = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bT {
		A = Y
		goto j
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bU
	if bU != 0 {
		A = Y
		goto j
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	A = Y
j:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if Z == 0 {
		goto p
	}
	bV = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bV {
		goto p
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bW
	if bW != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
p:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aa == 0 {
		goto q
	}
	bX = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bX {
		goto q
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bY
	if bY != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
q:
	r = *(*int32)(unsafe.Add(a, uint32(j)+88))
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = r
	if r != 0 {
		goto aO
	}
	bZ = 0
	n = bZ
	c = bZ
r:
	b2 = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[220])))
	aL = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[221])))
	ec = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, eb, aL, ec)
	a = m.M
	if I == 0 {
		goto aP
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b3 {
		o = I
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = b3 + 1
	o = I
S:
	eg = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[223])))
	eh = *(*int32)(unsafe.Add(a, uint32(o)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(eh)+72))
	if b7 == 0 {
		goto aQ
	}
	ei = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, o, b6)
	a = m.M
	d = ei
aR:
	if d != 0 {
		goto aS
	}
	s = o
	t = 0
	O = 812
k:
	c6 = *(*int32)(unsafe.Add(a, uint32(j)+92))
	ah = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = T
	if ah == 0 {
		goto s
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c7 {
		goto s
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = c8
	if c8 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
s:
	if f == 0 {
		goto t
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c9 {
		goto t
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = da
	if da != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	if g == 0 {
		goto u
	}
	db = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < db {
		goto u
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dc
	if dc != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ai == 0 {
		goto v
	}
	dd = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dd {
		goto v
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = de
	if de != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
v:
	if s == 0 {
		goto w
	}
	df = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < df {
		goto w
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dg
	if dg != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aj == 0 {
		goto x
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dh {
		goto x
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = di
	if di != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
x:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ak == 0 {
		goto y
	}
	dj = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dj {
		goto y
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dk
	if dk != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
y:
	if t == 0 {
		goto z
	}
	dl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dl {
		goto z
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dm
	if dm != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
z:
	dn = m.G1
	Fn5700(m, dn+49148, O, dn+3818)
	a = m.M
	e = 0
	goto a
aH:
	bh = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bh {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bh + 1
aT:
	aH = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bi {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bi + 1
aU:
	dR = m.Env.PyException_GetTraceback(m, u)
	a = m.M
	T = u
	f = aH
	g = dR
	goto aI
A:
	A = 807
	goto j
aJ:
	bl = m.Env.PyErr_Occurred(m)
	a = m.M
	if bl == 0 {
		goto aV
	}
	dU = m.G22
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = m.Env.PyErr_GivenExceptionMatches(m, bl, dV)
	a = m.M
	if dW == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aV:
	bm = Fn5703(m, aI)
	a = m.M
	if bm == 0 {
		goto A
	}
	k = bm
	goto R
aK:
	d0 = m.Env.PyObject_GetAttr(m, k, bn)
	a = m.M
	i = d0
	goto aL
aM:
	bp = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bp {
		goto T
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bq
	if bq != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
T:
	d1 = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[224])))
	d2 = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(d2)+72))
	if bs == 0 {
		goto aW
	}
	d3 = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, aC, br)
	a = m.M
	l = d3
aX:
	if l != 0 {
		goto aY
	}
	A = 810
	goto j
aW:
	d4 = m.Env.PyObject_GetAttr(m, aC, br)
	a = m.M
	l = d4
	goto aX
aY:
	d5 = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[225])))
	d6 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(d6)+72))
	if bu == 0 {
		goto aZ
	}
	d7 = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, l, bt)
	a = m.M
	v = d7
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = v
	if v != 0 {
		goto a1
	}
	X = l
	Y = 810
	goto aN
aZ:
	d8 = m.Env.PyObject_GetAttr(m, l, bt)
	a = m.M
	v = d8
	goto a0
a1:
	bv = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bv {
		goto U
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bw
	if bw != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
U:
	d9 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ea = m.G12
	if d9 == ea {
		goto a2
	}
	y = 0
	H = i
	bB = b + 80 | 4
	bC = -2147483645
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	z = Fn5687(m, H, bB, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = z
	if y == 0 {
		goto B
	}
	bD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bD {
		goto B
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bE
	if bE != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
B:
	bF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bF {
		goto V
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bG
	if bG != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	bH = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bH {
		goto W
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bI
	if bI != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
W:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bJ
	if z == bJ {
		goto a4
	}
	bK = *(*int32)(unsafe.Add(a, uint32(j)+92))
	V = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = T
	if V == 0 {
		goto C
	}
	bL = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bL {
		goto C
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bM
	if bM != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
C:
	if f == 0 {
		goto D
	}
	bN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bN {
		goto D
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bO
	if bO != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	if g != 0 {
		goto a5
	}
	e = z
	goto a
a2:
	U = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bx {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bx + 1
a6:
	by = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < by {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = by + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = U
	bz = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bz {
		goto X
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bA
	if bA != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
X:
	y = aJ
	H = U
	bB = b + 80
	bC = 4
	goto a3
a4:
	W = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if W == 0 {
		goto E
	}
	bR = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bR {
		goto E
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bS
	if bS != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	goto A
a5:
	bP = *(*int32)(unsafe.Add(a, uint32(g)))
	if !(bP <= 1073741823) {
		e = z
		goto a
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bQ
	if bQ != 0 {
		e = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	e = z
	goto a
aO:
	B = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	b0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b0 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = b0 + 1
a8:
	C = *(*int32)(unsafe.Add(a, uint32(r)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	if C == 0 {
		n = 0
		c = B
		goto r
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b1 {
		n = C
		c = B
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = b1 + 1
	n = C
	c = B
	goto r
Y:
	s = 0
	t = c4
	O = c5
	goto k
Z:
	c4 = 0
	c5 = 812
	goto Y
aP:
	b4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b4 == 0 {
		goto a9
	}
	ed = m.G22
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = m.Env.PyErr_GivenExceptionMatches(m, b4, ee)
	a = m.M
	if ef == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a9:
	b5 = Fn5703(m, aL)
	a = m.M
	if b5 == 0 {
		goto Z
	}
	o = b5
	goto S
aQ:
	ej = m.Env.PyObject_GetAttr(m, o, b6)
	a = m.M
	d = ej
	goto aR
aS:
	b8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b8 {
		goto aa
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b9
	if b9 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aa:
	if c == d {
		ac = 1
		goto F
	}
	ek = *(*int32)(unsafe.Add(a, uint32(c)+4))
	el = *(*int32)(unsafe.Add(a, uint32(ek)+84))
	if -1 < el {
		goto G
	}
	em = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if em&64 == 0 {
		goto G
	}
	en = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(en)+84))
	if -1 < ca {
		goto ab
	}
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if eo&64 == 0 {
		goto ab
	}
	cb = 1
	if c == d {
		J = cb
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if aM == 0 {
		goto ba
	}
	cc = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	if 1 <= cc {
		goto bb
	}
	cg = 0
bc:
	ac = cg
F:
	co = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < co {
		goto ac
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cp
	if cp != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ac:
	if r == 0 {
		goto ad
	}
	ex = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if ex == n {
		goto ad
	}
	ey = m.Env.PyException_SetTraceback(m, r, n)
	a = m.M
ad:
	ad = *(*int32)(unsafe.Add(a, uint32(j)+88))
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = r
	if ad == 0 {
		goto H
	}
	cq = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cq {
		goto H
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cr
	if cr != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
H:
	if c == 0 {
		goto I
	}
	cs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cs {
		goto I
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ct
	if ct != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	if n == 0 {
		goto J
	}
	cu = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cu {
		goto J
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cv
	if cv != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
J:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = E
	if ac != 0 {
		goto bd
	}
	s = E
	t = 0
	O = A
	goto k
G:
	ew = m.Env.PyErr_GivenExceptionMatches(m, c, d)
	a = m.M
	ac = ew
	goto F
ab:
	if ca&67108864 == 0 {
		goto G
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= aQ {
		goto be
	}
	aW = 0
ae:
	ac = aW
	goto F
c:
	cg = J
	goto bc
ba:
	aP = c
bf:
	if aP == 0 {
		goto bg
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aP)+128))
	if cf != d {
		aP = cf
		goto bf
	}
	J = cb
	goto c
bb:
	aN = aM + 16
	aO = cc + -1
bh:
	cd = *(*int32)(unsafe.Add(a, uint32(aN)))
	ce = base.B2i32(cd == d)
	if cd == d {
		J = ce
		goto c
	}
	if aO != 0 {
		aN = aN + 4
		aO = aO + -1
		goto bh
	}
	J = ce
	goto c
bg:
	ep = m.G24
	J = base.B2i32(d == ep)
	goto c
be:
	aR = d + 16
	ch = aQ
bi:
	eq = *(*int32)(unsafe.Add(a, uint32(aR)))
	if c == eq {
		goto bj
	}
	ci = ch + -1
	if ci != 0 {
		aR = aR + 4
		ch = ci
		goto bi
	}
	aS = 0
bk:
	D = *(*int32)(unsafe.Add(a, uint32(d+16+aS<<2)))
	er = *(*int32)(unsafe.Add(a, uint32(D)+4))
	es = *(*int32)(unsafe.Add(a, uint32(er)+84))
	if -1 < es {
		goto d
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(D)+87)))
	if et&64 == 0 {
		goto d
	}
	ab = 1
	if c == D {
		K = ab
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if aT == 0 {
		goto bl
	}
	cj = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	if cj < 1 {
		goto d
	}
	aU = aT + 16
	ck = cj
bm:
	eu = *(*int32)(unsafe.Add(a, uint32(aU)))
	if eu == D {
		K = ab
		goto e
	}
	cl = ck + -1
	if cl == 0 {
		goto d
	}
	aU = aU + 4
	ck = cl
	goto bm
bj:
	aW = 1
	goto ae
e:
	aW = K
	goto ae
bn:
	K = 0
	goto e
d:
	cn = aS + 1
	if cn != aQ {
		aS = cn
		goto bk
	}
	goto bn
bl:
	aV = c
bo:
	if aV == 0 {
		goto bp
	}
	cm = *(*int32)(unsafe.Add(a, uint32(aV)+128))
	if cm != D {
		aV = cm
		goto bo
	}
	K = ab
	goto e
bp:
	ev = m.G24
	if D == ev {
		K = ab
		goto e
	}
	goto d
bd:
	ae = m.G1
	Fn5700(m, ae+49148, A, ae+3818)
	a = m.M
	Fn6011(m, j, b+100, b+104, b+108)
	a = m.M
	ez = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[220])))
	aX = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[221])))
	eA = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, ez, aX, eA)
	a = m.M
	if L == 0 {
		goto bq
	}
	cw = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cw {
		p = L
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cw + 1
	p = L
af:
	eE = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[226])))
	eF = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(eF)+72))
	if cA == 0 {
		goto br
	}
	eG = m.T0[cA].(func(*base.Module, int32, int32) int32)(m, p, cz)
	a = m.M
	q = eG
bs:
	cB = 814
	if q == 0 {
		s = E
		t = p
		O = cB
		goto k
	}
	cC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cC {
		goto ag
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cD
	if cD != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ag:
	eI = *(*int32)(unsafe.Add(a, uint32(q)+4))
	eJ = m.G12
	if eI == eJ {
		goto bt
	}
	F = 0
	cI = -2147483646
	N = q
	cJ = b + 84
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	af = Fn5687(m, N, cJ, cI)
	a = m.M
	if F == 0 {
		goto K
	}
	cK = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cK {
		goto K
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cL
	if cL != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
K:
	cM = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cM {
		goto ah
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cN
	if cN != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ah:
	if af != 0 {
		goto bv
	}
	c4 = 0
	c5 = cB
	goto Y
ai:
	s = E
	t = 0
	O = 814
	goto k
bq:
	cx = m.Env.PyErr_Occurred(m)
	a = m.M
	if cx == 0 {
		goto bw
	}
	eB = m.G22
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_GivenExceptionMatches(m, cx, eC)
	a = m.M
	if eD == 0 {
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bw:
	cy = Fn5703(m, aX)
	a = m.M
	if cy == 0 {
		goto ai
	}
	p = cy
	goto af
br:
	eH = m.Env.PyObject_GetAttr(m, p, cz)
	a = m.M
	q = eH
	goto bs
bt:
	aY = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cE {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cE + 1
bx:
	cF = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cF {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cF + 1
by:
	cG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cG {
		goto aj
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cH
	if cH != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aj:
	F = aZ
	cI = 3
	N = aY
	cJ = b + 80
	goto bu
bv:
	cO = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cO {
		goto ak
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cP
	if cP != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ak:
	cQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cQ {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cQ + 1
bz:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cR = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < cR {
		goto al
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = cS
	if cS != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
al:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cT = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < cT {
		goto am
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = cU
	if cU != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
am:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cV = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < cV {
		goto an
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = cW
	if cW != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
an:
	cX = *(*int32)(unsafe.Add(a, uint32(j)+92))
	ag = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = T
	if ag == 0 {
		goto L
	}
	cY = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cY {
		goto L
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cZ
	if cZ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
L:
	if f == 0 {
		goto M
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c0 {
		goto M
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c1
	if c1 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
M:
	if g == 0 {
		e = h
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c2 {
		e = h
		goto a
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c3
	if c3 != 0 {
		e = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	e = h
	goto a
}
func Fn6033(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, FB, b, nS, FC, iI, FD, dX, nT, nU, FE, FF, FG, nV, iJ, f6 int32
	var FH, FI, iK, dY, nW, nX, iL, iM, iN, nY, nZ, bx, f7, f8, n0, FJ int32
	var T, n1, n2, iO, n3, n4, n5, iP, E, n6, n7, FK, iQ, FL, dZ, n8 int32
	var n9, FM, FN, FO, oa, at, FP, ob, FQ, oc, FR, FS, iR, f9, od, iS int32
	var FT, FU, iT, iU, oe, of, iV, iW, iX, og, oh, ga, gb, FV, FW, O int32
	var gc, oi, oj, d0, iY, ok, ol, FX, om, FY, on, FZ, F0, bT, by, oo int32
	var F1, op, F2, bU, oq, F3, F4, am, gd, or, os, ot, ou, iZ, ov, ow int32
	var ox, F5, oy, oz, bV, F6, oA, oB, oC, U, F7, oD, oE, bW, oF, oG int32
	var oH, ge, F8, i0, oI, F9, i1, d1, oJ, oK, i2, i3, i4, oL, oM, bz int32
	var gf, gg, oN, Ga, Gb, oO, oP, i5, oQ, oR, oS, oT, oU, oV, af, bA int32
	var d2, Gc, i6, bX, Gd, oW, i7, oX, i8, oY, Ge, d3, bB, bC, bD, oZ int32
	var Gf, o0, Gg, o1, Gh, o2, Gi, Gj, aI, o3, i9, o4, o5, Gk, Gl, Gm int32
	var o6, o7, ja, o8, o9, C, e, d4, Gn, Go, Gp, jb, pa, pb, jc, pc int32
	var pd, pe, Gq, Gr, pf, Gs, Gt, Gu, gh, pg, ph, Gv, Gw, pi, jd, pj int32
	var pk, pl, Gx, pm, Gy, pn, Gz, GA, aJ, po, pp, GB, pq, je, GC, GD int32
	var GE, GF, pr, ps, pt, pu, pv, an, GG, GH, d5, GI, GJ, jf, d6, pw int32
	var px, jg, jh, ji, py, pz, d7, gi, gj, GK, GL, jj, pA, pB, jk, au int32
	var GM, GN, GO, GP, pC, pD, GQ, GR, pE, gk, GS, pF, GT, pG, GU, GV int32
	var bY, jl, GW, GX, jm, d8, pH, pI, jn, jo, jp, pJ, pK, aK, gl, gm int32
	var GY, GZ, d9, pL, G2, pM, G3, G6, pN, pO, jq, pP, pQ, pR, jr, pS int32
	var pT, pU, ah, pV, G7, pW, G8, pX, Ha, Hb, bZ, ea, pY, Hc, pZ, gn int32
	var Hd, He, Hf, Hg, js, p0, p1, p2, p3, Hh, Hi, Y, eb, Hj, Hk, Hl int32
	var bE, Hm, Hn, jt, ju, p4, p5, p6, p7, ec, p8, p9, qa, Ho, Hp, Hq int32
	var qb, qc, gp, qd, qe, jv, qf, qg, qh, ed, Hr, qi, Hs, qj, Ht, Hu int32
	var aL, qk, Hv, ql, jw, Hw, Hx, Hy, Hz, qm, qn, qo, HA, HB, ai, ee int32
	var HC, HD, HE, ef, HF, HG, jx, jy, qp, qq, jz, jA, jB, qr, qs, gq int32
	var gr, qt, HH, HI, gs, HJ, jC, qu, qv, qw, qx, qy, jD, qz, qA, qB int32
	var eg, HK, qC, HL, qD, HM, HN, ao, qE, qF, HO, qG, HP, qH, HQ, HR int32
	var gt, HS, b0, qI, HT, HU, HV, qJ, qK, jE, qL, qM, qN, qO, jF, qP int32
	var qQ, qR, g, jG, qS, qT, V, qU, HW, qV, HX, qW, HY, HZ, aM, qX int32
	var H0, H1, H2, H3, qY, qZ, gu, H4, gv, q0, q1, q2, q3, jH, q4, H5 int32
	var H6, q5, jI, q6, q7, jJ, q8, H7, H8, H9, jK, Z, Ia, q9, Ib, ra int32
	var Ic, Id, gw, rb, rc, Ie, If, rd, eh, jL, re, rf, gx, ei, gy, Ig int32
	var Ih, ap, Ii, rg, Ij, rh, Ik, Il, jM, Im, ri, In, rj, Io, Ip, bF int32
	var Iq, gz, rk, Ir, Is, It, rl, gA, Iu, Iv, rm, b1, Iw, rn, Ix, ro int32
	var Iy, Iz, av, rp, IA, rq, IB, rr, IC, ID, jN, IE, IF, aN, IG, IH int32
	var gB, jO, rs, rt, ru, rv, ej, jP, rw, rx, II, ry, rz, rA, IJ, jQ int32
	var IK, IL, jR, ek, rB, rC, jS, jT, jU, rD, rE, cv, gC, gD, IM, IN int32
	var IO, bG, rF, IP, IQ, rG, rH, jV, rI, rJ, jW, rK, rL, rM, rN, rO int32
	var jX, rP, rQ, jY, aO, rR, IR, IS, rS, rT, jZ, rU, IT, rV, gE, rW int32
	var rX, el, IU, IV, IW, IX, j0, rY, rZ, IY, IZ, I0, j1, r0, em, r1 int32
	var en, j2, r2, r3, r4, j3, r5, r6, j4, r7, I1, j5, j6, I2, eo, r8 int32
	var j7, r9, sa, j8, I3, sb, sc, I4, I5, I6, j9, I7, I8, I9, ka, sd int32
	var se, sf, sg, sh, si, sj, sk, ep, eq, er, Ja, Jb, Jc, Jd, sl, h int32
	var f, sm, Je, sn, Jf, so, Jg, Jh, c, aa, sp, Ji, sq, Jj, sr, Jk int32
	var Jl, i, ad, ss, Jm, st, Jn, su, Jo, Jp, aP, es, Jq, Jr, Js, Jt int32
	var sv, sw, Ju, gF, sx, sy, sz, kb, Jv, sA, Jw, sB, Jx, Jy, aQ, Jz int32
	var JA, JB, JC, sC, sD, JD, gG, sE, sF, sG, sH, JE, sI, JF, sJ, JG int32
	var JH, aR, JI, JJ, JK, JL, sK, sL, JM, gH, sM, sN, sO, JN, JO, sP int32
	var JP, JQ, sQ, sR, JR, sS, JS, sT, JT, JU, aj, sU, gI, JV, JW, cw int32
	var sV, kc, sW, sX, sY, sZ, JX, s0, JY, s1, JZ, J0, aq, s2, gJ, J1 int32
	var J2, cx, s3, kd, s4, s5, s6, J3, s7, J4, s8, J5, J6, ar, s9, ke int32
	var J7, J8, et, ta, kf, tb, tc, td, kg, J9, Ka, kh, eu, te, tf, ki int32
	var kj, kk, tg, th, ev, gK, gL, Kb, Kc, ti, tj, tk, tl, tm, tn, kl int32
	var to, tp, km, Kd, tq, b2, Ke, Kf, b3, cy, Kg, Kh, Ki, Kj, Kk, tr int32
	var ts, tt, tu, cz, Kl, Km, b4, Kn, Ko, Kp, Kq, Kr, tv, Ks, Kt, tw int32
	var tx, kn, Ku, Kv, cA, ko, ty, tz, kp, kq, kr, tA, tB, ew, gM, gN int32
	var Kw, Kx, Ky, Kz, ks, tC, tD, kt, tE, tF, ku, tG, tH, tI, gO, tJ int32
	var tK, tL, KA, tM, KB, tN, KC, KD, b5, tO, tP, KE, tQ, gP, KF, KG int32
	var KH, KI, kv, tR, tS, tT, D, KJ, gQ, KK, KL, tU, KM, tV, tW, KN int32
	var gR, KO, KP, KQ, tX, KR, tY, tZ, KS, KT, t0, KU, t1, kw, t2, t3 int32
	var t4, gS, kx, ky, KV, gT, KW, KX, t5, KY, kz, KZ, t6, K0, t7, K1 int32
	var K2, kA, K3, kB, K4, K5, kC, kD, t8, t9, kE, kF, kG, ua, ub, gU int32
	var gV, K6, K7, K8, K9, La, kH, uc, ud, kI, ue, uf, ug, ex, Lb, ey int32
	var gW, Lc, uh, Ld, Le, ez, Lf, kJ, Lg, Lh, kK, kL, ui, uj, kM, kN int32
	var kO, uk, ul, gX, gY, Li, Lj, Lk, Ll, Lm, Ln, um, kP, un, uo, up int32
	var uq, Lo, gZ, kQ, ur, us, Lp, ut, Lq, uu, Lr, uv, Ls, Lt, g0, Lu int32
	var Lv, Lw, Lx, Ly, eA, uw, Lz, ux, LA, LB, LC, LD, kR, uy, uz, kS int32
	var uA, uB, aS, LE, LF, uC, LG, LH, uD, uE, kT, uF, LI, uG, kU, uH int32
	var uI, eB, LJ, LK, LL, LM, LN, LO, kV, LP, LQ, uJ, uK, uL, LR, LS int32
	var LT, LU, LV, kW, uM, kX, uN, kY, uO, uP, LW, LX, g1, uQ, kZ, uR int32
	var uS, k0, uT, LY, k1, k2, LZ, uU, uV, k3, uW, uX, k4, L0, L7, L9 int32
	var uY, uZ, Ma, Mb, Mc, Md, Me, u0, Mf, Mg, Mh, Mi, Mj, eC, k5, u1 int32
	var u2, u3, u4, u5, u6, u7, eD, g2, aw, Mk, Ml, ax, u8, k6, Mm, Mn int32
	var Mo, Mp, u9, va, Mq, b6, Mr, vb, Ms, vc, Mt, bH, vd, Mu, Mv, eE int32
	var Mw, Mx, g3, My, ve, Mz, vf, MA, MB, k7, MC, MD, k8, vg, vh, k9 int32
	var ME, MF, la, lb, vi, vj, lc, ld, le, vk, vl, g4, g5, MG, MH, MI int32
	var MJ, lf, vm, vn, lg, b7, MK, ML, MM, MN, MO, MP, vo, vp, MQ, MR int32
	var MS, g6, vq, vr, vs, vt, MT, MU, vu, lh, MV, MW, MX, MY, vv, MZ int32
	var M0, b8, M1, vw, M2, vx, M3, M4, P, Q, R, K, L, li, vy, M5 int32
	var M6, vz, lj, vA, vB, g7, vC, M7, vD, vE, M8, M9, vF, Na, Nb, lk int32
	var vG, vH, ll, ab, vI, Nc, vJ, Nd, vK, Ne, Nf, aT, vL, Ng, Nh, Ni int32
	var Nj, vM, vN, Nk, g8, vO, vP, vQ, lm, vR, vS, Nl, Nm, vT, Nn, No int32
	var Np, g9, aU, Nq, vU, Nr, eF, Ns, Nt, Nu, ln, vV, vW, vX, aV, vY int32
	var Nv, Nw, vZ, v0, lo, v1, Nx, v2, lp, v3, v4, eG, Ny, Nz, NA, NB int32
	var lq, v5, v6, NC, ND, NE, lr, v7, ls, v8, lt, v9, wa, lu, wb, wc int32
	var lv, wd, NF, lw, lx, NG, we, wf, ly, wg, wh, lz, NH, wi, wj, NI int32
	var NJ, NK, wk, NL, NM, NN, lA, wl, wm, wn, wo, wp, wq, wr, eH, ha int32
	var cB, aW, NO, ws, NP, wt, NQ, NR, aX, eI, NS, NT, NU, NV, wu, wv int32
	var NW, hb, ww, wx, wy, wz, wA, cC, NX, wB, NY, NZ, lB, N0, N1, wC int32
	var wD, wE, eJ, wF, N2, wG, wH, N3, lC, N4, N5, N6, lD, wI, wJ, wK int32
	var b9, N7, N8, N9, Oa, wL, wM, Ob, hc, wN, wO, wP, cD, wQ, Oc, Od int32
	var wR, wS, wT, Oe, Of, bI, Og, wU, Oh, wV, Oi, Oj, ay, wW, wX, Ok int32
	var wY, Ol, wZ, Om, On, hd, Oo, Op, lE, lF, w0, w1, w2, w3, eK, lG int32
	var w4, w5, Oq, lH, w6, w7, w8, w9, xa, xb, Or, xc, eL, Os, Ot, lI int32
	var xd, xe, lJ, Ou, Ov, lK, lL, xf, xg, lM, lN, lO, xh, xi, he, hf int32
	var Ow, Ox, eM, xj, Oy, xk, Oz, OA, OB, xl, xm, lP, xn, xo, lQ, xp int32
	var xq, hg, xr, xs, xt, OC, OD, eN, xu, hh, OE, OF, lR, lS, xv, xw int32
	var lT, lU, lV, xx, xy, hi, hj, OG, OH, OI, OJ, OK, OL, xz, lW, xA int32
	var xB, xC, hk, xD, xE, hl, OM, ON, eO, lX, OO, xF, OP, xG, OQ, OR int32
	var az, lY, xH, xI, xJ, OS, OT, OU, xK, OV, OW, OX, xL, OY, OZ, lZ int32
	var cE, xM, xN, l2, l3, xO, xP, ca, hm, hn, O0, O1, O2, O3, O4, cb int32
	var xQ, O5, O6, l4, xR, xS, l5, xT, xU, xV, xW, xX, xY, xZ, x0, ho int32
	var x1, x2, O7, O8, bJ, l6, l7, x3, O9, x4, Pa, x5, Pb, Pc, l8, x6 int32
	var x7, hp, ae, l9, Pd, x8, Pe, Pf, Pg, ma, Ph, Pi, x9, Pj, ya, mb int32
	var Pk, hq, yb, hr, Pl, Pm, hs, mc, yc, Pn, Po, md, cF, Pp, Pq, yd int32
	var ye, Pr, me, yf, yg, cc, yh, yi, yj, Ps, yk, Pt, Pu, Pv, yl, Pw int32
	var Px, ym, yn, Py, eP, ht, Pz, hu, yo, PA, PB, eQ, yp, PC, yq, PD int32
	var yr, PE, PF, cG, PG, PH, PI, ys, yt, yu, PJ, PK, yv, yw, PL, yx int32
	var PM, yy, PN, PO, cd, yz, mf, PP, PQ, cH, mg, yA, yB, mh, mi, mj int32
	var yC, yD, hv, eR, hw, PR, PS, eS, yE, PT, yF, PU, PV, yG, yH, mk int32
	var yI, yJ, yK, yL, ml, yM, yN, yO, mm, yP, yQ, cI, yR, eT, PW, PX int32
	var yS, PY, yT, PZ, yU, P0, P1, aY, yV, P2, yW, hx, P3, P4, cJ, P5 int32
	var yX, yY, mn, P6, P7, mo, mp, yZ, y0, mq, mr, ms, y1, y2, hy, hz int32
	var P8, P9, Qa, Qb, y3, y4, mt, y5, y6, mu, cK, hA, Qc, Qd, aZ, Qe int32
	var Qf, mv, cL, y7, y8, mw, mx, y9, za, hB, ce, hC, Qg, Qh, Qi, Qj int32
	var Qk, zb, zc, zd, ze, hD, zf, zg, hE, Ql, Qm, eU, my, Qn, zh, Qo int32
	var zi, Qp, Qq, mz, mA, zj, zk, mB, Qr, Qs, Qt, zl, Qu, Qv, Qw, cM int32
	var mC, Qx, Qy, cN, mD, zm, zn, mE, mF, mG, zo, zp, hF, eV, hG, Qz int32
	var QA, QB, eW, zq, QC, zr, QD, QE, mH, zs, zt, zu, zv, mI, zw, zx int32
	var zy, mJ, zz, zA, zB, hH, hI, zC, bK, a0, bL, bM, zD, QF, zE, QG int32
	var zF, QH, QI, a1, zG, mK, zH, zI, QJ, QK, QL, zJ, zK, mL, zL, zM int32
	var mM, zN, QM, mN, QN, QO, QP, QQ, mO, zO, zP, zQ, cO, zR, zS, hJ int32
	var QR, QS, eX, QT, QU, mP, mQ, zT, zU, mR, mS, mT, zV, zW, hK, hL int32
	var QV, QW, QX, QY, QZ, Q0, zX, mU, zY, zZ, z0, cP, z1, z2, z3, Q1 int32
	var z4, Q2, z5, Q3, Q4, cf, mV, z6, Q5, z7, mW, Q6, Q7, Q8, Q9, mX int32
	var z8, z9, hM, Aa, Ab, Ac, Ad, Ra, Rb, Rc, Rd, Re, eY, Ae, Af, Ag int32
	var Ah, mY, Rf, Rg, Rh, Ri, Rj, eZ, Ai, Aj, Ak, Al, hN, Am, An, Ao int32
	var mZ, Ap, Aq, Ar, As, At, W, Rk, Rl, Au, Av, Rm, Rn, m0, Aw, Ax int32
	var m1, m2, Ay, Az, AA, AB, AC, AD, AE, AF, AG, AH, AI, AJ, hO, hP int32
	var AK, AL, AM, AN, AO, e0, e1, AP, AQ, AR, AS, AT, AU, e2, cg, ch int32
	var AV, AW, AX, AY, AZ, m3, m4, m5, m6, A0, A1, bN, bO, m7, m8, m9 int32
	var a2, a3, a4, a5, A2, A3, A4, A5, A6, na, hQ, e3, e4, e5, e6, e7 int32
	var e8, e9, hR, A7, A8, A9, Ba, Bb, Bc, Bd, Be, Bf, Bg, Bh, nb, Bi int32
	var Bj, Bk, Bl, ci, cj, ck, cl, hS, hT, hU, hV, hW, hX, Bm, Bn, Bo int32
	var Bp, nc, Bq, Br, Bs, Bt, hY, nd, ne, nf, Bu, Bv, Bw, Bx, By, Bz int32
	var ng, BA, BB, BC, nh, BD, BE, BF, BG, fa, BH, BI, BJ, BK, ni, nj int32
	var BL, fb, fc, fd, fe, BM, ff, BN, hZ, h0, BO, fg, fh, fi, BP, BQ int32
	var BR, BS, BT, BU, BV, BW, BX, BY, BZ, a6, nk, aA, aB, as, Ro, cm int32
	var Rp, Rq, Rr, Rs, Rt, Ru, Rv, B0, cn, B1, nl, Rw, Rx, bP, Ry, B2 int32
	var Rz, B3, RA, RB, a7, B4, B5, RC, RD, nm, fj, B6, B7, nn, no, B8 int32
	var B9, co, h1, h2, RE, RF, RG, Ca, Cb, Cc, Cd, np, nq, Ce, Cf, h3 int32
	var h4, fk, RH, RI, Cg, Ch, RJ, RK, RL, RM, RN, RO, cQ, Ci, RP, RQ int32
	var RR, Cj, Ck, nr, Cl, RS, RT, RU, Cm, Cn, cR, ns, Co, Cp, RV, RW int32
	var nt, fl, Cq, Cr, nu, nv, Cs, Ct, bQ, h5, h6, RX, RY, RZ, fm, Cu int32
	var R0, Cv, R1, R2, nw, Cw, Cx, Cy, Cz, nx, CA, CB, CC, CD, CE, CF int32
	var h7, ny, CG, CH, CI, h8, h9, CJ, nz, CK, cp, cq, cr, cs, CL, CM int32
	var CN, CO, CP, CQ, CR, CS, CT, CU, CV, CW, CX, CY, ak, j, k, l int32
	var n, o, p, q, r, s, t, u, v, w, x, y, z, F, G, H int32
	var I, A, R3, bR, R4, R5, R6, R7, R8, CZ, R9, Sa, Sb, nA, aC, C0 int32
	var C1, nB, C2, C3, C4, Sc, Sd, Se, Sf, Sg, nC, C5, C6, C7, Sh, Si int32
	var Sj, Sk, nD, Sl, Sm, Sn, So, cS, Sp, Sq, Sr, Ss, St, Su, Sv, Sw int32
	var Sx, Sy, fn, C8, C9, Da, Db, Dc, Dd, De, Df, ag, ia, ib, ic, id int32
	var ie, ig, ih, ii, ij, ik, il, im, in, io, ip, iq, ir, aD, Sz, SA int32
	var SB, SC, SD, SE, Dg, Dh, SF, SG, SH, nE, a8, Di, Dj, nF, Dk, Dl int32
	var Dm, SI, SJ, SK, SL, SM, nG, Dn, Do, SN, SO, SP, SQ, nH, SR, SS int32
	var ST, Dp, Dq, Dr, Ds, Dt, Du, Dv, Dw, Dx, Dy, Dz, DA, DB, DC, DD int32
	var DE, DF, DG, DH, SU, nI, SV, SW, SX, SY, SZ, fo, fp, fq, fr, fs int32
	var ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, S0, S1, is, DI int32
	var DJ, S2, nJ, DK, DL, it, DM, S3, DN, S4, DO, S5, S6, a9, DP, DQ int32
	var S7, DR, nK, S8, S9, Ta, Tb, DS, DT, DU, DV, DW, DX, DY, ac, DZ int32
	var D0, D1, ct, cu, aE, aF, aG, aH, X, d, cT, cU, cV, fF, cW, cX int32
	var cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd int32
	var fG, bS, iu, D2, D3, D4, D5, D6, iv, D7, D8, D9, iw, Ea, Eb, Ec int32
	var ix, Ed, Ee, Ef, iy, Eg, Eh, Ei, iz, Ej, Ek, El, Em, Tc, Td, Te int32
	var nL, ba, En, Eo, nM, Ep, Eq, Er, Tf, Tg, Th, Ti, Tj, nN, Es, Et int32
	var Tk, Tl, Tm, Tn, nO, To, Tp, nP, Tq, Tr, fH, fI, fJ, fK, fL, fM int32
	var fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2 int32
	var nQ, Eu, nR, S, f3, de, df, dg, dh, di, dj, dk, dl, dm, dn, do int32
	var dp, dq, dr, ds, dt, du, dv, dw, Ev, iA, Ew, Ex, Ey, Ez, EA, EB int32
	var Ts, Tt, iB, EC, ED, EE, EF, dx, N, f4, f5, J, al, dy, dz, dA int32
	var dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ int32
	var dR, dS, dT, dU, iC, EG, EH, iD, EI, EJ, iE, EK, EL, iF, EM, EN int32
	var iG, EO, EP, iH, EQ, ER, ES, dV, dW, bb, bc, bd, be, bf, bg, bh int32
	var bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, ET int32
	var EU, EV, EW, EX, EY, EZ, E0, E1, E2, E3, E4, E5, E6, E7, E8, E9 int32
	var Fa, Fb, Fc, Fd, Fe, Ff, Fg, Fh, Fi, Fj, Fk, Fl, Fm, Fn, Fo, Fp int32
	var Fq, Fr, Fs, Ft, Fu, Fv, Fw, Fx, Fy, Fz, FA int32
	_, _, _, _, _, _, _, _, _, _, _ = IX, I0, I6, LM, LT, Mc, NB, NE, NK, Pg, Pv
	B = 0
	FB = m.G0
	b = FB - 336
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = B
	nS = m.G1
	FC = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[220])))
	iI = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[227])))
	FD = *(*int32)(unsafe.Add(a, uint32(iI)+12))
	dX = m.Env.X_PyDict_GetItem_KnownHash(m, FC, iI, FD)
	a = m.M
	if dX == B {
		goto eU
	}
	nT = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < nT {
		goto eV
	}
	*(*int32)(unsafe.Add(a, uint32(dX))) = nT + 1
eV:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = dX
	f6 = dX
eW:
	FH = *(*int32)(unsafe.Add(a, uint32(f6)+4))
	FI = m.G12
	if FH == FI {
		goto eX
	}
	bx = 0
	f7 = b + 180
	f8 = -2147483648
E:
	n0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = n0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bx
	FJ = *(*int32)(unsafe.Add(a, uint32(b)+332))
	T = Fn5687(m, FJ, f7, f8)
	a = m.M
	if bx == n0 {
		goto F
	}
	n1 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < n1 {
		goto F
	}
	n2 = n1 + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = n2
	if n2 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
F:
	iO = *(*int32)(unsafe.Add(a, uint32(b)+332))
	n3 = *(*int32)(unsafe.Add(a, uint32(iO)))
	if 1073741823 < n3 {
		goto bd
	}
	n4 = n3 + -1
	*(*int32)(unsafe.Add(a, uint32(iO))) = n4
	if n4 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, iO)
	a = m.M
bd:
	n5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = n5
	if T != 0 {
		goto eY
	}
	iP = n5
be:
	E = 0
	al = b
	dy = iP
	dz = E
	dA = E
	dB = E
	dC = 886
	dD = E
	dE = E
	dF = E
	dG = E
	dH = E
	dI = E
	dJ = E
	dK = E
	dL = E
	dM = E
	dN = E
	dO = E
	dP = E
	dQ = E
	dR = E
	dS = E
	dT = E
	dU = E
k:
	iC = *(*int32)(unsafe.Add(a, uint32(al)+332))
	if iC == 0 {
		goto G
	}
	EG = *(*int32)(unsafe.Add(a, uint32(iC)))
	if 1073741823 < EG {
		goto G
	}
	EH = EG + -1
	*(*int32)(unsafe.Add(a, uint32(iC))) = EH
	if EH != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, iC)
	a = m.M
G:
	iD = *(*int32)(unsafe.Add(a, uint32(al)+328))
	if iD == 0 {
		goto H
	}
	EI = *(*int32)(unsafe.Add(a, uint32(iD)))
	if 1073741823 < EI {
		goto H
	}
	EJ = EI + -1
	*(*int32)(unsafe.Add(a, uint32(iD))) = EJ
	if EJ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, iD)
	a = m.M
H:
	iE = *(*int32)(unsafe.Add(a, uint32(al)+324))
	if iE == 0 {
		goto I
	}
	EK = *(*int32)(unsafe.Add(a, uint32(iE)))
	if 1073741823 < EK {
		goto I
	}
	EL = EK + -1
	*(*int32)(unsafe.Add(a, uint32(iE))) = EL
	if EL != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, iE)
	a = m.M
I:
	iF = *(*int32)(unsafe.Add(a, uint32(al)+296))
	if iF == 0 {
		goto J
	}
	EM = *(*int32)(unsafe.Add(a, uint32(iF)))
	if 1073741823 < EM {
		goto J
	}
	EN = EM + -1
	*(*int32)(unsafe.Add(a, uint32(iF))) = EN
	if EN != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, iF)
	a = m.M
J:
	iG = *(*int32)(unsafe.Add(a, uint32(al)+276))
	if iG == 0 {
		goto K
	}
	EO = *(*int32)(unsafe.Add(a, uint32(iG)))
	if 1073741823 < EO {
		goto K
	}
	EP = EO + -1
	*(*int32)(unsafe.Add(a, uint32(iG))) = EP
	if EP != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, iG)
	a = m.M
K:
	iH = *(*int32)(unsafe.Add(a, uint32(al)+244))
	if iH == 0 {
		goto L
	}
	EQ = *(*int32)(unsafe.Add(a, uint32(iH)))
	if 1073741823 < EQ {
		goto L
	}
	ER = EQ + -1
	*(*int32)(unsafe.Add(a, uint32(iH))) = ER
	if ER != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, iH)
	a = m.M
L:
	ES = m.G1
	Fn5700(m, ES+80968, dC, ES+3818)
	a = m.M
	dV = 0
	dW = al
	bb = dy
	bc = dz
	bd = dA
	be = dB
	bf = dD
	bg = dE
	bh = dF
	bi = dG
	bj = dH
	bk = dI
	bl = dJ
	bm = dK
	bn = dL
	bo = dM
	bp = dN
	bq = dO
	br = dP
	bs = dQ
	bt = dR
	bu = dS
	bv = dT
	bw = dU
l:
	if bc == 0 {
		goto M
	}
	ET = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ET {
		goto M
	}
	EU = ET + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = EU
	if EU != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
M:
	if bd == 0 {
		goto N
	}
	EV = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < EV {
		goto N
	}
	EW = EV + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = EW
	if EW != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
N:
	if be == 0 {
		goto O
	}
	EX = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < EX {
		goto O
	}
	EY = EX + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = EY
	if EY != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
O:
	if bw == 0 {
		goto P
	}
	EZ = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < EZ {
		goto P
	}
	E0 = EZ + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = E0
	if E0 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
P:
	if bv == 0 {
		goto Q
	}
	E1 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < E1 {
		goto Q
	}
	E2 = E1 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = E2
	if E2 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
Q:
	if bu == 0 {
		goto R
	}
	E3 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < E3 {
		goto R
	}
	E4 = E3 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = E4
	if E4 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
R:
	if bt == 0 {
		goto S
	}
	E5 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < E5 {
		goto S
	}
	E6 = E5 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = E6
	if E6 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
S:
	if bs == 0 {
		goto T
	}
	E7 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < E7 {
		goto T
	}
	E8 = E7 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = E8
	if E8 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
T:
	if br == 0 {
		goto U
	}
	E9 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < E9 {
		goto U
	}
	Fa = E9 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = Fa
	if Fa != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
U:
	if bq == 0 {
		goto V
	}
	Fb = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < Fb {
		goto V
	}
	Fc = Fb + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = Fc
	if Fc != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
V:
	if bp == 0 {
		goto W
	}
	Fd = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < Fd {
		goto W
	}
	Fe = Fd + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = Fe
	if Fe != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
W:
	if bo == 0 {
		goto X
	}
	Ff = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < Ff {
		goto X
	}
	Fg = Ff + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = Fg
	if Fg != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
X:
	if bn == 0 {
		goto Y
	}
	Fh = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < Fh {
		goto Y
	}
	Fi = Fh + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = Fi
	if Fi != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
Y:
	if bm == 0 {
		goto Z
	}
	Fj = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < Fj {
		goto Z
	}
	Fk = Fj + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = Fk
	if Fk != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
Z:
	if bl == 0 {
		goto aa
	}
	Fl = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < Fl {
		goto aa
	}
	Fm = Fl + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = Fm
	if Fm != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aa:
	if bk == 0 {
		goto ab
	}
	Fn = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < Fn {
		goto ab
	}
	Fo = Fn + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = Fo
	if Fo != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
ab:
	if bj == 0 {
		goto ac
	}
	Fp = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < Fp {
		goto ac
	}
	Fq = Fp + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = Fq
	if Fq != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
ac:
	if bi == 0 {
		goto ad
	}
	Fr = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < Fr {
		goto ad
	}
	Fs = Fr + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = Fs
	if Fs != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
ad:
	if bh == 0 {
		goto ae
	}
	Ft = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < Ft {
		goto ae
	}
	Fu = Ft + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = Fu
	if Fu != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
ae:
	if bg == 0 {
		goto af
	}
	Fv = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < Fv {
		goto af
	}
	Fw = Fv + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = Fw
	if Fw != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
af:
	if bf == 0 {
		goto ag
	}
	Fx = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < Fx {
		goto ag
	}
	Fy = Fx + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = Fy
	if Fy != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
ag:
	if bb == 0 {
		goto ah
	}
	Fz = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < Fz {
		goto ah
	}
	FA = Fz + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = FA
	if FA != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
ah:
	m.G0 = dW + 336
	return dV
eY:
	n6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = n6
	n7 = m.G1
	FK = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[220])))
	iQ = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[228])))
	FL = *(*int32)(unsafe.Add(a, uint32(iQ)+12))
	dZ = m.Env.X_PyDict_GetItem_KnownHash(m, FK, iQ, FL)
	a = m.M
	if dZ == n6 {
		goto eZ
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < n8 {
		at = dZ
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(dZ))) = n8 + 1
	at = dZ
bf:
	FP = m.G1
	ob = *(*int32)(unsafe.Add(a, uint32(FP)+uint32(_consts[229])))
	FQ = *(*int32)(unsafe.Add(a, uint32(at)+4))
	oc = *(*int32)(unsafe.Add(a, uint32(FQ)+72))
	if oc == 0 {
		goto e0
	}
	FR = m.T0[oc].(func(*base.Module, int32, int32) int32)(m, at, ob)
	a = m.M
	iR = FR
e1:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = iR
	f9 = *(*int32)(unsafe.Add(a, uint32(at)))
	if iR == 0 {
		goto e2
	}
	if 1073741823 < f9 {
		goto bg
	}
	od = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = od
	if od != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bg:
	iS = *(*int32)(unsafe.Add(a, uint32(b)+328))
	FT = *(*int32)(unsafe.Add(a, uint32(iS)+4))
	FU = m.G12
	if FT == FU {
		goto e3
	}
	ga = b + 180
	gb = -2147483647
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = l1
	FV = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = FV
	FW = *(*int32)(unsafe.Add(a, uint32(b)+328))
	O = Fn5687(m, FW, ga, gb)
	a = m.M
	gc = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if gc == 0 {
		goto aj
	}
	oi = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < oi {
		goto aj
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(gc))) = oj
	if oj != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, gc)
	a = m.M
aj:
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = d0
	iY = *(*int32)(unsafe.Add(a, uint32(b)+328))
	ok = *(*int32)(unsafe.Add(a, uint32(iY)))
	if 1073741823 < ok {
		goto bh
	}
	ol = ok + -1
	*(*int32)(unsafe.Add(a, uint32(iY))) = ol
	if ol != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, iY)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	if O != 0 {
		goto e4
	}
	f4 = d0
	f5 = 888
u:
	J = 0
	al = b
	dy = f4
	dz = T
	dA = J
	dB = J
	dC = f5
	dD = J
	dE = J
	dF = J
	dG = J
	dH = J
	dI = J
	dJ = J
	dK = J
	dL = J
	dM = J
	dN = J
	dO = J
	dP = J
	dQ = J
	dR = J
	dS = J
	dT = J
	dU = J
	goto k
eU:
	nU = m.Env.PyErr_Occurred(m)
	a = m.M
	if nU == 0 {
		goto bi
	}
	FE = m.G22
	FF = *(*int32)(unsafe.Add(a, uint32(FE)))
	FG = m.Env.PyErr_GivenExceptionMatches(m, nU, FF)
	a = m.M
	if FG != 0 {
		goto e5
	}
	nV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = nV
	iP = nV
	goto be
bi:
	iJ = Fn5703(m, iI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = iJ
	if iJ != 0 {
		f6 = iJ
		goto eW
	}
	iP = 0
	goto be
e5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bi
eX:
	iK = *(*int32)(unsafe.Add(a, uint32(f6)+8))
	dY = *(*int32)(unsafe.Add(a, uint32(f6)+12))
	nW = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < nW {
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(dY))) = nW + 1
e6:
	nX = *(*int32)(unsafe.Add(a, uint32(iK)))
	if 1073741823 < nX {
		goto e7
	}
	*(*int32)(unsafe.Add(a, uint32(iK))) = nX + 1
e7:
	iL = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = iK
	iM = 1
	iN = b + 176
	nY = *(*int32)(unsafe.Add(a, uint32(iL)))
	if 1073741823 < nY {
		bx = dY
		f7 = iN
		f8 = iM
		goto E
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(iL))) = nZ
	if nZ != 0 {
		bx = dY
		f7 = iN
		f8 = iM
		goto E
	}
	m.Env.X_Py_Dealloc(m, iL)
	a = m.M
	bx = dY
	f7 = iN
	f8 = iM
	goto E
bj:
	f4 = 0
	f5 = 888
	goto u
eZ:
	n9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if n9 == 0 {
		goto e8
	}
	FM = m.G22
	FN = *(*int32)(unsafe.Add(a, uint32(FM)))
	FO = m.Env.PyErr_GivenExceptionMatches(m, n9, FN)
	a = m.M
	if FO == 0 {
		goto bj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
e8:
	oa = Fn5703(m, iQ)
	a = m.M
	if oa == 0 {
		goto bj
	}
	at = oa
	goto bf
e0:
	FS = m.Env.PyObject_GetAttr(m, at, ob)
	a = m.M
	iR = FS
	goto e1
j:
	N = 0
	al = b
	dy = dx
	dz = T
	dA = O
	dB = N
	dC = by
	dD = N
	dE = N
	dF = N
	dG = N
	dH = N
	dI = N
	dJ = N
	dK = N
	dL = N
	dM = N
	dN = N
	dO = N
	dP = N
	dQ = N
	dR = N
	dS = N
	dT = N
	dU = N
	goto k
ak:
	Ev = *(*int32)(unsafe.Add(a, uint32(d2)+92))
	iA = *(*int32)(unsafe.Add(a, uint32(Ev)))
	*(*int32)(unsafe.Add(a, uint32(Ev))) = d3
	if iA == 0 {
		goto al
	}
	Ew = *(*int32)(unsafe.Add(a, uint32(iA)))
	if 1073741823 < Ew {
		goto al
	}
	Ex = Ew + -1
	*(*int32)(unsafe.Add(a, uint32(iA))) = Ex
	if Ex != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, iA)
	a = m.M
al:
	if bB == 0 {
		goto am
	}
	Ey = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < Ey {
		goto am
	}
	Ez = Ey + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = Ez
	if Ez != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
am:
	if bC == 0 {
		goto an
	}
	EA = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < EA {
		goto an
	}
	EB = EA + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = EB
	if EB != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
an:
	Ts = m.G1
	Tt = *(*int32)(unsafe.Add(a, uint32(Ts)+uint32(_consts[230])))
	iB = Fn5736(m, U, Tt)
	a = m.M
	EC = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < EC {
		goto bk
	}
	ED = EC + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ED
	if ED != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bk:
	if iB != 0 {
		goto e9
	}
	al = b
	dy = de
	dz = T
	dA = O
	dB = bD
	dC = by
	dD = df
	dE = dg
	dF = dw
	dG = dh
	dH = di
	dI = dj
	dJ = dk
	dK = dl
	dL = dm
	dM = dn
	dN = do
	dO = dp
	dP = dq
	dQ = dr
	dR = ds
	dS = dt
	dT = du
	dU = dv
	goto k
bl:
	S = 0
	f3 = bD
	de = oZ
	df = S
	dg = S
	dh = S
	di = S
	dj = S
	dk = S
	dl = S
	dm = S
	dn = S
	do = S
	dp = S
	dq = S
	dr = S
	ds = S
	dt = S
	du = S
	dv = S
	dw = S
	goto ak
v:
	nQ = m.G5
	Eu = *(*int32)(unsafe.Add(a, uint32(nQ)))
	if Eu <= 1073741823 {
		goto fa
	}
	dV = nQ
	dW = fH
	bb = fI
	bc = fJ
	bd = fK
	be = nQ
	bf = fL
	bg = fM
	bh = fN
	bi = fO
	bj = fP
	bk = fQ
	bl = fR
	bm = fS
	bn = fT
	bo = fU
	bp = fV
	bq = fW
	br = fX
	bs = fY
	bt = fZ
	bu = f0
	bv = f1
	bw = f2
	goto l
m:
	iu = *(*int32)(unsafe.Add(a, uint32(d)+324))
	if iu == 0 {
		goto ao
	}
	D2 = *(*int32)(unsafe.Add(a, uint32(iu)))
	if 1073741823 < D2 {
		goto ao
	}
	D3 = D2 + -1
	*(*int32)(unsafe.Add(a, uint32(iu))) = D3
	if D3 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, iu)
	a = m.M
ao:
	D4 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+324)) = D4
	if bS == D4 {
		goto ap
	}
	D5 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < D5 {
		goto ap
	}
	D6 = D5 + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = D6
	if D6 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
ap:
	iv = *(*int32)(unsafe.Add(a, uint32(d)+296))
	if iv == 0 {
		goto aq
	}
	D7 = *(*int32)(unsafe.Add(a, uint32(iv)))
	if 1073741823 < D7 {
		goto aq
	}
	D8 = D7 + -1
	*(*int32)(unsafe.Add(a, uint32(iv))) = D8
	if D8 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, iv)
	a = m.M
aq:
	D9 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+296)) = D9
	iw = *(*int32)(unsafe.Add(a, uint32(d)+332))
	if iw == D9 {
		goto ar
	}
	Ea = *(*int32)(unsafe.Add(a, uint32(iw)))
	if 1073741823 < Ea {
		goto ar
	}
	Eb = Ea + -1
	*(*int32)(unsafe.Add(a, uint32(iw))) = Eb
	if Eb != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, iw)
	a = m.M
ar:
	Ec = 0
	*(*int32)(unsafe.Add(a, uint32(d)+332)) = Ec
	ix = *(*int32)(unsafe.Add(a, uint32(d)+276))
	if ix == Ec {
		goto as
	}
	Ed = *(*int32)(unsafe.Add(a, uint32(ix)))
	if 1073741823 < Ed {
		goto as
	}
	Ee = Ed + -1
	*(*int32)(unsafe.Add(a, uint32(ix))) = Ee
	if Ee != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ix)
	a = m.M
as:
	Ef = 0
	*(*int32)(unsafe.Add(a, uint32(d)+276)) = Ef
	iy = *(*int32)(unsafe.Add(a, uint32(d)+244))
	if iy == Ef {
		goto at
	}
	Eg = *(*int32)(unsafe.Add(a, uint32(iy)))
	if 1073741823 < Eg {
		goto at
	}
	Eh = Eg + -1
	*(*int32)(unsafe.Add(a, uint32(iy))) = Eh
	if Eh != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, iy)
	a = m.M
at:
	Ei = 0
	*(*int32)(unsafe.Add(a, uint32(d)+244)) = Ei
	iz = *(*int32)(unsafe.Add(a, uint32(d)+328))
	if iz == Ei {
		goto au
	}
	Ej = *(*int32)(unsafe.Add(a, uint32(iz)))
	if 1073741823 < Ej {
		goto au
	}
	Ek = Ej + -1
	*(*int32)(unsafe.Add(a, uint32(iz))) = Ek
	if Ek != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, iz)
	a = m.M
au:
	El = 0
	*(*int32)(unsafe.Add(a, uint32(d)+328)) = El
	Em = m.G1
	Fn5700(m, Em+80968, fG, Em+3818)
	a = m.M
	Fn6011(m, d2, d+296, d+324, d+328)
	a = m.M
	Tc = *(*int32)(unsafe.Add(a, uint32(d)+296))
	*(*int32)(unsafe.Add(a, uint32(d)+228)) = Tc
	Td = *(*int32)(unsafe.Add(a, uint32(d)+324))
	*(*int32)(unsafe.Add(a, uint32(d)+232)) = Td
	Te = *(*int32)(unsafe.Add(a, uint32(d)+328))
	*(*int32)(unsafe.Add(a, uint32(d)+236)) = Te
	nL = m.Env.PyTuple_FromArray(m, d+228, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+332)) = nL
	if nL == El {
		goto av
	}
	ba = Fn5736(m, U, nL)
	a = m.M
	En = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < En {
		goto bm
	}
	Eo = En + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = Eo
	if Eo != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bm:
	nM = *(*int32)(unsafe.Add(a, uint32(d)+332))
	Ep = *(*int32)(unsafe.Add(a, uint32(nM)))
	if 1073741823 < Ep {
		goto bn
	}
	Eq = Ep + -1
	*(*int32)(unsafe.Add(a, uint32(nM))) = Eq
	if Eq != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, nM)
	a = m.M
bn:
	Er = 0
	*(*int32)(unsafe.Add(a, uint32(d)+332)) = Er
	if ba == Er {
		goto av
	}
	Tf = m.G18
	if ba == Tf {
		goto bo
	}
	Tg = m.G17
	if ba == Tg {
		goto bo
	}
	Th = m.G5
	if ba != Th {
		goto fb
	}
bo:
	Ti = m.G18
	nN = base.B2i32(ba == Ti)
fc:
	Es = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < Es {
		goto bp
	}
	Et = Es + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = Et
	if Et != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bp:
	if nN < 0 {
		goto av
	}
	if nN != 0 {
		goto fd
	}
	Tk = m.Env.PyThreadState_Get(m)
	a = m.M
	Tl = *(*int32)(unsafe.Add(a, uint32(d)+296))
	Tm = *(*int32)(unsafe.Add(a, uint32(d)+324))
	Tn = *(*int32)(unsafe.Add(a, uint32(d)+328))
	Fn5725(m, Tk, Tl, Tm, Tn)
	a = m.M
	nO = 0
	*(*int32)(unsafe.Add(a, uint32(d)+324)) = nO
	*(*int32)(unsafe.Add(a, uint32(d)+296)) = nO
	*(*int32)(unsafe.Add(a, uint32(d)+328)) = nO
av:
	Fn6015(m, d2, bB, d3, bC)
	a = m.M
	To = m.G5
	al = d
	dy = cT
	dz = cU
	dA = cV
	dB = To
	dC = fF
	dD = cW
	dE = cX
	dF = cY
	dG = cZ
	dH = c0
	dI = c1
	dJ = c2
	dK = c3
	dL = c4
	dM = c5
	dN = c6
	dO = c7
	dP = c8
	dQ = c9
	dR = da
	dS = db
	dT = dc
	dU = dd
	goto k
b:
	X = 0
	d = b
	cT = X
	cU = T
	cV = O
	fF = by
	cW = X
	cX = X
	cY = X
	cZ = X
	c0 = X
	c1 = X
	c2 = X
	c3 = X
	c4 = X
	c5 = X
	c6 = X
	c7 = X
	c8 = X
	c9 = X
	da = X
	db = aE
	dc = aF
	dd = aG
	fG = aH
	bS = X
	goto m
f:
	aE = 0
	aF = ct
	aG = e
	aH = cu
	goto b
bq:
	D1 = 0
	aE = D1
	aF = D1
	aG = e
	aH = D0
	goto b
br:
	aE = DZ
	aF = 0
	aG = an
	aH = 897
	goto b
bs:
	if DM == 0 {
		goto fe
	}
	S3 = m.G1
	DN = *(*int32)(unsafe.Add(a, uint32(S3)+uint32(_consts[224])))
	S4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	DO = *(*int32)(unsafe.Add(a, uint32(S4)+72))
	if DO == 0 {
		goto ff
	}
	S5 = m.T0[DO].(func(*base.Module, int32, int32) int32)(m, l0, DN)
	a = m.M
	a9 = S5
fg:
	DP = 899
	if a9 != 0 {
		goto fh
	}
	aE = 0
	aF = au
	aG = an
	aH = DP
	goto b
w:
	aE = ah
	aF = it
	aG = e
	aH = ea
	goto b
bt:
	Fn5650(m, bB)
	a = m.M
	Fn5650(m, d3)
	a = m.M
	Fn5650(m, bC)
	a = m.M
	S0 = m.G1
	S1 = *(*int32)(unsafe.Add(a, uint32(S0)+uint32(_consts[230])))
	is = Fn5736(m, U, S1)
	a = m.M
	DI = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < DI {
		goto bu
	}
	DJ = DI + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = DJ
	if DJ != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bu:
	S2 = m.G5
	if is != 0 {
		goto fi
	}
	al = b
	dy = fo
	dz = T
	dA = O
	dB = S2
	dC = by
	dD = fp
	dE = fq
	dF = fr
	dG = fs
	dH = ft
	dI = fu
	dJ = fv
	dK = fw
	dL = fx
	dM = fy
	dN = fz
	dO = fA
	dP = fB
	dQ = fC
	dR = fD
	dS = ah
	dT = 0
	dU = fE
	goto k
fj:
	SU = *(*int32)(unsafe.Add(a, uint32(b)+328))
	Fn5650(m, SU)
	a = m.M
	nI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = nI
	SV = *(*int32)(unsafe.Add(a, uint32(b)+324))
	Fn5650(m, SV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = nI
	SW = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Fn5650(m, SW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = nI
	SX = *(*int32)(unsafe.Add(a, uint32(b)+320))
	SY = *(*int32)(unsafe.Add(a, uint32(b)+316))
	SZ = *(*int32)(unsafe.Add(a, uint32(b)+312))
	Fn6015(m, ed, SX, SY, SZ)
	a = m.M
	fo = ia
	fp = ib
	fq = ic
	fr = id
	fs = ie
	ft = ig
	fu = ih
	fv = ii
	fw = ij
	fx = ik
	fy = il
	fz = im
	fA = in
	fB = io
	fC = ip
	fD = iq
	fE = ir
	goto bt
bv:
	d = b
	cT = Dp
	cU = T
	cV = O
	fF = by
	cW = Dq
	cX = Dr
	cY = Ds
	cZ = Dt
	c0 = Du
	c1 = Dv
	c2 = Dw
	c3 = Dx
	c4 = Dy
	c5 = Dz
	c6 = DA
	c7 = DB
	c8 = DC
	c9 = DD
	da = DE
	db = ah
	dc = DF
	dd = DH
	fG = DG
	bS = 0
	goto m
aw:
	aD = 0
	Fn5650(m, aD)
	a = m.M
	Sz = *(*int32)(unsafe.Add(a, uint32(b)+324))
	Fn5650(m, Sz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = aD
	Fn5650(m, aD)
	a = m.M
	SA = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Fn5650(m, SA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = aD
	SB = *(*int32)(unsafe.Add(a, uint32(b)+332))
	Fn5650(m, SB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = aD
	SC = *(*int32)(unsafe.Add(a, uint32(b)+276))
	Fn5650(m, SC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aD
	SD = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn5650(m, SD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aD
	Fn5650(m, aD)
	a = m.M
	SE = *(*int32)(unsafe.Add(a, uint32(b)+328))
	Fn5650(m, SE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = aD
	Dg = 905
	Dh = m.G1
	Fn5700(m, Dh+80968, Dg, Dh+3818)
	a = m.M
	Fn6011(m, ed, b+328, b+324, b+296)
	a = m.M
	SF = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = SF
	SG = *(*int32)(unsafe.Add(a, uint32(b)+324))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = SG
	SH = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = SH
	nE = m.Env.PyTuple_FromArray(m, b+228, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = nE
	if nE == aD {
		goto ax
	}
	a8 = Fn5736(m, Y, nE)
	a = m.M
	Di = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Di {
		goto bw
	}
	Dj = Di + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = Dj
	if Dj != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bw:
	nF = *(*int32)(unsafe.Add(a, uint32(b)+332))
	Dk = *(*int32)(unsafe.Add(a, uint32(nF)))
	if 1073741823 < Dk {
		goto bx
	}
	Dl = Dk + -1
	*(*int32)(unsafe.Add(a, uint32(nF))) = Dl
	if Dl != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, nF)
	a = m.M
bx:
	Dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = Dm
	if a8 == Dm {
		goto ax
	}
	SI = m.G18
	if a8 == SI {
		goto by
	}
	SJ = m.G17
	if a8 == SJ {
		goto by
	}
	SK = m.G5
	if a8 != SK {
		goto fk
	}
by:
	SL = m.G18
	nG = base.B2i32(a8 == SL)
fl:
	Dn = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < Dn {
		goto bz
	}
	Do = Dn + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = Do
	if Do != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bz:
	if nG < 0 {
		goto ax
	}
	if nG != 0 {
		goto fj
	}
	SN = m.Env.PyThreadState_Get(m)
	a = m.M
	SO = *(*int32)(unsafe.Add(a, uint32(b)+328))
	SP = *(*int32)(unsafe.Add(a, uint32(b)+324))
	SQ = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Fn5725(m, SN, SO, SP, SQ)
	a = m.M
	nH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = nH
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = nH
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = nH
ax:
	SR = *(*int32)(unsafe.Add(a, uint32(b)+320))
	SS = *(*int32)(unsafe.Add(a, uint32(b)+316))
	ST = *(*int32)(unsafe.Add(a, uint32(b)+312))
	Fn6015(m, ed, SR, SS, ST)
	a = m.M
	Dp = ia
	Dq = ib
	Dr = ic
	Ds = id
	Dt = ie
	Du = ig
	Dv = ih
	Dw = ii
	Dx = ij
	Dy = ik
	Dz = il
	DA = im
	DB = in
	DC = io
	DD = ip
	DE = iq
	DF = 0
	DG = Dg
	DH = ir
	goto bv
bA:
	ag = 0
	ia = Dd
	ib = De
	ic = Df
	id = ag
	ie = ag
	ig = ag
	ih = ag
	ii = ag
	ij = ag
	ik = ag
	il = ag
	im = ag
	in = ag
	io = ag
	ip = ag
	iq = ag
	ir = e
	goto aw
bB:
	Dc = 0
	Dd = Dc
	De = Dc
	Df = jw
	goto bA
a:
	Fn5650(m, H)
	a = m.M
	R3 = *(*int32)(unsafe.Add(a, uint32(b)+324))
	Fn5650(m, R3)
	a = m.M
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = bR
	Fn5650(m, F)
	a = m.M
	R4 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Fn5650(m, R4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = bR
	R5 = *(*int32)(unsafe.Add(a, uint32(b)+332))
	Fn5650(m, R5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = bR
	R6 = *(*int32)(unsafe.Add(a, uint32(b)+276))
	Fn5650(m, R6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bR
	R7 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn5650(m, R7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bR
	Fn5650(m, I)
	a = m.M
	Fn5650(m, bR)
	a = m.M
	R8 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	Fn5650(m, R8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = bR
	CZ = m.G1
	Fn5700(m, CZ+80968, G, CZ+3818)
	a = m.M
	Fn6011(m, eg, b+296, b+324, b+328)
	a = m.M
	R9 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = R9
	Sa = *(*int32)(unsafe.Add(a, uint32(b)+324))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = Sa
	Sb = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = Sb
	nA = m.Env.PyTuple_FromArray(m, b+228, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = nA
	if nA == bR {
		goto ay
	}
	aC = Fn5736(m, ai, nA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = aC
	C0 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < C0 {
		goto bC
	}
	C1 = C0 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = C1
	if C1 != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bC:
	nB = *(*int32)(unsafe.Add(a, uint32(b)+332))
	C2 = *(*int32)(unsafe.Add(a, uint32(nB)))
	if 1073741823 < C2 {
		goto bD
	}
	C3 = C2 + -1
	*(*int32)(unsafe.Add(a, uint32(nB))) = C3
	if C3 != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, nB)
	a = m.M
bD:
	C4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = C4
	if aC == C4 {
		goto ay
	}
	Sc = m.G18
	if aC == Sc {
		goto bE
	}
	Sd = m.G17
	if aC == Sd {
		goto bE
	}
	Se = m.G5
	if aC != Se {
		goto fm
	}
bE:
	Sf = m.G18
	nC = base.B2i32(aC == Sf)
fn:
	C5 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < C5 {
		goto bF
	}
	C6 = C5 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = C6
	if C6 != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bF:
	C7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = C7
	if nC < C7 {
		goto ay
	}
	if nC != 0 {
		goto fo
	}
	Sh = m.Env.PyThreadState_Get(m)
	a = m.M
	Si = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Sj = *(*int32)(unsafe.Add(a, uint32(b)+324))
	Sk = *(*int32)(unsafe.Add(a, uint32(b)+328))
	Fn5725(m, Sh, Si, Sj, Sk)
	a = m.M
	nD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = nD
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = nD
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = nD
ay:
	Sl = *(*int32)(unsafe.Add(a, uint32(b)+308))
	Sm = *(*int32)(unsafe.Add(a, uint32(b)+304))
	Sn = *(*int32)(unsafe.Add(a, uint32(b)+300))
	Fn6015(m, eg, Sl, Sm, Sn)
	a = m.M
	ia = j
	ib = k
	ic = l
	id = n
	ie = o
	ig = p
	ih = q
	ii = r
	ij = s
	ik = t
	il = u
	im = v
	in = w
	io = x
	ip = y
	iq = z
	ir = A
	goto aw
bG:
	ak = 0
	j = CS
	k = CT
	l = CU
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
	x = ak
	y = ak
	z = g
	F = CV
	G = CW
	H = CX
	I = CY
	A = e
	goto a
bH:
	CS = CM
	CT = CN
	CU = 0
	CV = CO
	CW = CP
	CX = CQ
	CY = CR
	goto bG
g:
	CL = 0
	CM = CL
	CN = CL
	CO = cp
	CP = cq
	CQ = cr
	CR = cs
	goto bH
az:
	CK = 0
	cp = q3
	cq = nz
	cr = CK
	cs = CK
	goto g
x:
	CJ = 0
	cp = CJ
	cq = h8
	cr = CJ
	cs = h9
	goto g
bI:
	cp = 0
	cq = CI
	cr = ap
	cs = ei
	goto g
bJ:
	CI = 925
	goto bI
bK:
	Cj = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < Cj {
		goto bL
	}
	Ck = Cj + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = Ck
	if Ck != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
bL:
	nr = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = nr
	Cl = m.G1
	RS = *(*int32)(unsafe.Add(a, uint32(Cl)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = RS
	RT = *(*int32)(unsafe.Add(a, uint32(Cl)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = RT
	RU = *(*int32)(unsafe.Add(a, uint32(nr)+8))
	Cm = RU + 21
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = Cm
	Cn = *(*int32)(unsafe.Add(a, uint32(nr)+16))
	cR = Fn5912(m, b+176, 3, Cm, Cn<<25>>31+int32(uint32(Cn)>>2)&7)
	a = m.M
	if cR == 0 {
		goto bJ
	}
	ns = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Co = *(*int32)(unsafe.Add(a, uint32(ns)))
	if 1073741823 < Co {
		goto bM
	}
	Cp = Co + -1
	*(*int32)(unsafe.Add(a, uint32(ns))) = Cp
	if Cp != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, ns)
	a = m.M
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	RV = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	RW = m.G12
	if RV == RW {
		goto fp
	}
	bQ = ap
	h5 = -2147483648
	h6 = b + 232
aA:
	RX = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = RX
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cR
	RY = *(*int32)(unsafe.Add(a, uint32(b)+324))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = RY
	RZ = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(RZ)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = fm
	if fm != 0 {
		goto fq
	}
	cp = cR
	cq = gy
	cr = bQ
	cs = 0
	goto g
c:
	Fn5650(m, aB)
	a = m.M
	Ro = *(*int32)(unsafe.Add(a, uint32(b)+324))
	Fn5650(m, Ro)
	a = m.M
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = cm
	Fn5650(m, aA)
	a = m.M
	Rp = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Fn5650(m, Rp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cm
	Rq = *(*int32)(unsafe.Add(a, uint32(b)+332))
	Fn5650(m, Rq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = cm
	Rr = *(*int32)(unsafe.Add(a, uint32(b)+276))
	Fn5650(m, Rr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cm
	Rs = *(*int32)(unsafe.Add(a, uint32(b)+328))
	Fn5650(m, Rs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = cm
	Rt = m.G11
	Ru = *(*int32)(unsafe.Add(a, uint32(Rt)))
	Rv = Fn6013(m, gA, Ru)
	a = m.M
	if Rv == cm {
		Ci = as
		goto fr
	}
	B0 = m.G1
	Fn5700(m, B0+80968, as, B0+3818)
	a = m.M
	Fn6011(m, gA, b+332, b+276, b+296)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(b)+276))
	B1 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < B1 {
		goto fs
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = B1 + 1
fs:
	nl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = nl
	Rw = m.G1
	Rx = *(*int32)(unsafe.Add(a, uint32(Rw)+uint32(_consts[234])))
	bP = Fn5681(m, Rx)
	a = m.M
	if bP == nl {
		h3 = nl
		goto aB
	}
	Ry = m.G1
	B2 = *(*int32)(unsafe.Add(a, uint32(Ry)+uint32(_consts[235])))
	Rz = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	B3 = *(*int32)(unsafe.Add(a, uint32(Rz)+72))
	if B3 == 0 {
		goto ft
	}
	RA = m.T0[B3].(func(*base.Module, int32, int32) int32)(m, bP, B2)
	a = m.M
	a7 = RA
fu:
	if a7 != 0 {
		goto fv
	}
	h3 = bP
aB:
	h4 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = fk
	Fn5650(m, fk)
	a = m.M
	RH = *(*int32)(unsafe.Add(a, uint32(b)+324))
	Fn5650(m, RH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = fk
	Fn5650(m, h3)
	a = m.M
	RI = *(*int32)(unsafe.Add(a, uint32(b)+328))
	Fn5650(m, RI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = fk
	Fn6014(m, h4, b+256, b+252, b+248)
	a = m.M
	Fn6011(m, h4, b+268, b+264, b+260)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = fk
	Cg = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < Cg {
		goto bN
	}
	Ch = Cg + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = Ch
	if Ch != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
bN:
	RJ = *(*int32)(unsafe.Add(a, uint32(b)+256))
	RK = *(*int32)(unsafe.Add(a, uint32(b)+252))
	RL = *(*int32)(unsafe.Add(a, uint32(b)+248))
	Fn6015(m, h4, RJ, RK, RL)
	a = m.M
	RM = *(*int32)(unsafe.Add(a, uint32(b)+268))
	RN = *(*int32)(unsafe.Add(a, uint32(b)+264))
	RO = *(*int32)(unsafe.Add(a, uint32(b)+260))
	Fn5725(m, h4, RM, RN, RO)
	a = m.M
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cQ
	Ci = 935
fr:
	RP = *(*int32)(unsafe.Add(a, uint32(b)+288))
	RQ = *(*int32)(unsafe.Add(a, uint32(b)+284))
	RR = *(*int32)(unsafe.Add(a, uint32(b)+280))
	Fn6015(m, gA, RP, RQ, RR)
	a = m.M
	h8 = Ci
	h9 = cm
	goto x
aC:
	aA = nk
	aB = 0
	as = b1
	goto c
bO:
	a6 = 0
	j = BU
	k = BV
	l = a6
	n = a6
	o = a6
	p = a6
	q = a6
	r = a6
	s = a6
	t = a6
	u = a6
	v = i
	w = c
	x = h
	y = f
	z = g
	F = BW
	G = BX
	H = BY
	I = BZ
	A = e
	goto a
bP:
	BT = 0
	BU = BT
	BV = BT
	BW = BP
	BX = BQ
	BY = BR
	BZ = BS
	goto bO
n:
	BP = fg
	BQ = fh
	BR = 0
	BS = fi
	goto bP
bQ:
	BO = 0
	fg = BO
	fh = es
	fi = BO
	goto n
y:
	fg = hZ
	fh = h0
	fi = 0
	goto n
o:
	BN = 0
	BP = BN
	BQ = ff
	BR = kb
	BS = BN
	goto bP
p:
	BM = 0
	BU = BM
	BV = fb
	BW = fc
	BX = fd
	BY = BM
	BZ = fe
	goto bO
aD:
	BL = 0
	fb = ni
	fc = BL
	fd = nj
	fe = BL
	goto p
bR:
	fb = BJ
	fc = cw
	fd = BK
	fe = 0
	goto p
bS:
	BJ = BI
	BK = 943
	goto bR
bT:
	BJ = BH
	BK = 944
	goto bR
bU:
	fa = 0
	j = BA
	k = BB
	l = BC
	n = fa
	o = fa
	p = fa
	q = fa
	r = fa
	s = nh
	t = nh
	u = D
	v = i
	w = c
	x = h
	y = f
	z = g
	F = BD
	G = BE
	H = BF
	I = BG
	A = e
	goto a
bV:
	ng = 0
	BA = ng
	BB = ng
	BC = ng
	nh = Bv
	BD = Bw
	BE = Bx
	BF = By
	BG = Bz
	goto bU
aE:
	Bu = 0
	Bv = nd
	Bw = ne
	Bx = nf
	By = Bu
	Bz = Bu
	goto bV
bW:
	hY = 0
	j = Bm
	k = Bn
	l = Bo
	n = hY
	o = hY
	p = hY
	q = hY
	r = Bp
	s = nc
	t = nc
	u = D
	v = i
	w = c
	x = h
	y = f
	z = g
	F = Bq
	G = Br
	H = Bs
	I = Bt
	A = e
	goto a
z:
	hX = 0
	Bm = hX
	Bn = hX
	Bo = hX
	Bp = hS
	nc = hT
	Bq = hU
	Br = hV
	Bs = hX
	Bt = hW
	goto bW
h:
	hS = ci
	hT = cj
	hU = 0
	hV = ck
	hW = cl
	goto z
bX:
	hS = Bi
	hT = Bj
	hU = Bk
	hV = Bl
	hW = 0
	goto z
bY:
	nb = 0
	j = A7
	k = A8
	l = nb
	n = nb
	o = nb
	p = A9
	q = Ba
	r = Bb
	s = Bc
	t = Bd
	u = D
	v = i
	w = c
	x = h
	y = f
	z = g
	F = Be
	G = Bf
	H = Bg
	I = Bh
	A = e
	goto a
q:
	hR = 0
	A7 = hR
	A8 = hR
	A9 = e3
	Ba = e4
	Bb = e5
	Bc = e6
	Bd = e7
	Be = hR
	Bf = e8
	Bg = e9
	Bh = hR
	goto bY
bZ:
	hQ = 0
	A7 = hQ
	A8 = t4
	A9 = P
	Ba = Q
	Bb = R
	Bc = K
	Bd = L
	Be = hQ
	Bf = vy
	Bg = hQ
	Bh = hQ
	goto bY
b0:
	na = 0
	j = A2
	k = na
	l = na
	n = na
	o = ab
	p = P
	q = Q
	r = R
	s = K
	t = L
	u = D
	v = i
	w = c
	x = h
	y = f
	z = g
	F = A3
	G = A4
	H = A5
	I = A6
	A = e
	goto a
d:
	A2 = 0
	A3 = a2
	A4 = a3
	A5 = a4
	A6 = a5
	goto b0
aF:
	a2 = m7
	a3 = m8
	a4 = 0
	a5 = m9
	goto d
e:
	m7 = bN
	m8 = bO
	m9 = 0
	goto aF
b1:
	bN = 0
	bO = A1
	goto e
aG:
	A0 = 0
	j = A0
	k = A0
	l = aW
	n = cB
	o = ab
	p = P
	q = Q
	r = R
	s = K
	t = L
	u = D
	v = i
	w = c
	x = h
	y = f
	z = g
	F = m3
	G = m4
	H = m5
	I = m6
	A = e
	goto a
b2:
	m3 = AX
	m4 = AY
	m5 = 0
	m6 = AZ
	goto aG
b3:
	AW = 0
	AX = AW
	AY = eI
	AZ = AW
	goto b2
i:
	AV = 0
	m3 = AV
	m4 = cg
	m5 = ch
	m6 = AV
	goto aG
r:
	cg = 981
	ch = e2
	goto i
b4:
	AU = 0
	j = AU
	k = AU
	l = aW
	n = hk
	o = ab
	p = P
	q = Q
	r = R
	s = K
	t = L
	u = D
	v = i
	w = c
	x = h
	y = f
	z = g
	F = AQ
	G = AR
	H = AS
	I = AT
	A = e
	goto a
b5:
	AP = 0
	AQ = AP
	AR = lX
	AS = hl
	AT = AP
	goto b4
s:
	Fn5650(m, e1)
	a = m.M
	Fn5650(m, e0)
	a = m.M
	m7 = ae
	m8 = 998
	m9 = hp
	goto aF
b6:
	e0 = mc
	e1 = hs
	goto s
b7:
	Fn5650(m, AM)
	a = m.M
	a2 = ae
	a3 = AN
	a4 = cc
	a5 = AO
	goto d
b8:
	AM = yj
	AN = AL
	AO = 0
	goto b7
A:
	AK = 0
	A2 = cI
	A3 = AK
	A4 = 1007
	A5 = hP
	A6 = AK
	goto b0
b9:
	hO = 0
	j = cI
	k = hO
	l = hO
	n = cK
	o = ab
	p = P
	q = Q
	r = R
	s = K
	t = L
	u = D
	v = i
	w = c
	x = h
	y = f
	z = g
	F = hO
	G = 1008
	H = AJ
	I = hO
	A = e
	goto a
ca:
	AI = 0
	j = cI
	k = AI
	l = AI
	n = hD
	o = ab
	p = P
	q = Q
	r = R
	s = K
	t = L
	u = D
	v = i
	w = c
	x = h
	y = f
	z = g
	F = AE
	G = AF
	H = AG
	I = AH
	A = e
	goto a
cb:
	AD = 0
	AE = AD
	AF = my
	AG = hE
	AH = AD
	goto ca
cc:
	AC = 0
	j = bK
	k = a0
	l = bL
	n = bM
	o = ab
	p = P
	q = Q
	r = R
	s = K
	t = L
	u = D
	v = i
	w = c
	x = h
	y = f
	z = g
	F = AC
	G = zG
	H = AB
	I = AC
	A = e
	goto a
cd:
	AA = 0
	j = bK
	k = a0
	l = bL
	n = bM
	o = ab
	p = P
	q = Q
	r = R
	s = K
	t = L
	u = D
	v = i
	w = c
	x = h
	y = f
	z = g
	F = AA
	G = 1022
	H = Az
	I = AA
	A = cO
	goto a
e2:
	m1 = 0
	m2 = 888
	if 1073741823 < f9 {
		f4 = m1
		f5 = m2
		goto u
	}
	Ay = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = Ay
	if Ay != 0 {
		f4 = m1
		f5 = m2
		goto u
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	f4 = m1
	f5 = m2
	goto u
e3:
	iT = *(*int32)(unsafe.Add(a, uint32(iS)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = iT
	iU = *(*int32)(unsafe.Add(a, uint32(iS)+8))
	oe = *(*int32)(unsafe.Add(a, uint32(iT)))
	if 1073741823 < oe {
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(iT))) = oe + 1
fw:
	of = *(*int32)(unsafe.Add(a, uint32(iU)))
	if 1073741823 < of {
		goto fx
	}
	*(*int32)(unsafe.Add(a, uint32(iU))) = of + 1
fx:
	iV = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = iU
	iW = 2
	iX = b + 176
	og = *(*int32)(unsafe.Add(a, uint32(iV)))
	if 1073741823 < og {
		ga = iX
		gb = iW
		goto ai
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(iV))) = oh
	if oh != 0 {
		ga = iX
		gb = iW
		goto ai
	}
	m.Env.X_Py_Dealloc(m, iV)
	a = m.M
	ga = iX
	gb = iW
	goto ai
e4:
	FX = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(FX)+uint32(_consts[224])))
	FY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	on = *(*int32)(unsafe.Add(a, uint32(FY)+72))
	if on == 0 {
		goto fy
	}
	FZ = m.T0[on].(func(*base.Module, int32, int32) int32)(m, l0, om)
	a = m.M
	bT = FZ
fz:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = bT
	by = 889
	if bT == 0 {
		dx = d0
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = bT
	oo = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < oo {
		op = bT
		goto fA
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = oo + 1
	F1 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	op = F1
fA:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = op
	F2 = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(F2)+uint32(_consts[236])))
	if bU == 0 {
		dx = d0
		goto j
	}
	oq = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < oq {
		goto fB
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = oq + 1
fB:
	F3 = m.G1
	F4 = *(*int32)(unsafe.Add(a, uint32(F3)+uint32(_consts[237])))
	am = m.Env.PyObject_VectorcallMethod(m, F4, b+176, int32(-2147483647), bU)
	a = m.M
	gd = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if gd == 0 {
		goto aH
	}
	or = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < or {
		goto aH
	}
	os = or + -1
	*(*int32)(unsafe.Add(a, uint32(gd))) = os
	if os != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, gd)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	ot = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < ot {
		goto ce
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = ou
	if ou != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
ce:
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+332))
	ov = *(*int32)(unsafe.Add(a, uint32(iZ)))
	if 1073741823 < ov {
		goto cf
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(iZ))) = ow
	if ow != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, iZ)
	a = m.M
cf:
	ox = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = ox
	if am == ox {
		dx = d0
		goto j
	}
	F5 = m.G1
	oy = *(*int32)(unsafe.Add(a, uint32(am)+4))
	oz = *(*int32)(unsafe.Add(a, uint32(F5)+uint32(_consts[238])))
	bV = m.Env.X_PyType_Lookup(m, oy, oz)
	a = m.M
	if bV == 0 {
		goto fC
	}
	F6 = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	oA = *(*int32)(unsafe.Add(a, uint32(F6)+136))
	if oA != 0 {
		goto fD
	}
	oB = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < oB {
		U = bV
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = oB + 1
	U = bV
cg:
	F7 = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(am)+4))
	oE = *(*int32)(unsafe.Add(a, uint32(F7)+uint32(_consts[239])))
	bW = m.Env.X_PyType_Lookup(m, oD, oE)
	a = m.M
	if bW == 0 {
		goto fE
	}
	oF = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	oG = *(*int32)(unsafe.Add(a, uint32(oF)+136))
	if oG != 0 {
		goto fF
	}
	oH = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < oH {
		goto fG
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = oH + 1
fG:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = bW
	i0 = bW
	oI = oF
fH:
	F9 = m.G12
	if oI == F9 {
		goto fI
	}
	bz = 0
	gf = b + 180
	gg = -2147483648
aI:
	oN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = oN
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bz
	Ga = *(*int32)(unsafe.Add(a, uint32(b)+328))
	Gb = Fn5687(m, Ga, gf, gg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = Gb
	if bz == oN {
		goto aJ
	}
	oO = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < oO {
		goto aJ
	}
	oP = oO + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = oP
	if oP != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
aJ:
	i5 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	oQ = *(*int32)(unsafe.Add(a, uint32(i5)))
	if 1073741823 < oQ {
		goto ch
	}
	oR = oQ + -1
	*(*int32)(unsafe.Add(a, uint32(i5))) = oR
	if oR != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, i5)
	a = m.M
ch:
	oS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = oS
	oT = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if oT == oS {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = oT
	oU = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < oU {
		goto ci
	}
	oV = oU + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = oV
	if oV != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ci:
	af = b + 180
	bA = b + 176 | 4
	d2 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Gc = *(*int32)(unsafe.Add(a, uint32(d2)+92))
	i6 = Gc
fJ:
	bX = *(*int32)(unsafe.Add(a, uint32(i6)))
	if bX == 0 {
		goto fK
	}
	Gd = m.G5
	if bX != Gd {
		goto fL
	}
fK:
	oW = *(*int32)(unsafe.Add(a, uint32(i6)+4))
	if oW != 0 {
		i6 = oW
		goto fJ
	}
	i7 = 0
	d3 = i7
	bB = i7
	bC = i7
fM:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+328))
	oZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = oZ
	Gf = m.G5
	if bD == Gf {
		goto fN
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < o0 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = o0 + 1
	goto bl
fy:
	F0 = m.Env.PyObject_GetAttr(m, l0, om)
	a = m.M
	bT = F0
	goto fz
t:
	m0 = 0
	Aw = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < Aw {
		dx = m0
		goto j
	}
	Ax = Aw + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = Ax
	if Ax != 0 {
		dx = m0
		goto j
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	dx = m0
	goto j
fC:
	Rm = m.G4
	Rn = *(*int32)(unsafe.Add(a, uint32(Rm)))
	m.Env.PyErr_SetObject(m, Rn, oz)
	a = m.M
	goto t
fD:
	oC = m.T0[oA].(func(*base.Module, int32, int32, int32) int32)(m, bV, am, oy)
	a = m.M
	if oC == 0 {
		goto t
	}
	U = oC
	goto cg
aK:
	Au = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < Au {
		goto t
	}
	Av = Au + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = Av
	if Av != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto t
fE:
	Rk = m.G4
	Rl = *(*int32)(unsafe.Add(a, uint32(Rk)))
	m.Env.PyErr_SetObject(m, Rl, oE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	goto aK
fF:
	ge = m.T0[oG].(func(*base.Module, int32, int32, int32) int32)(m, bW, am, oD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = ge
	if ge == 0 {
		goto aK
	}
	F8 = *(*int32)(unsafe.Add(a, uint32(ge)+4))
	i0 = ge
	oI = F8
	goto fH
fI:
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)+8))
	d1 = *(*int32)(unsafe.Add(a, uint32(i0)+12))
	oJ = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < oJ {
		goto fO
	}
	*(*int32)(unsafe.Add(a, uint32(d1))) = oJ + 1
fO:
	oK = *(*int32)(unsafe.Add(a, uint32(i1)))
	if 1073741823 < oK {
		goto fP
	}
	*(*int32)(unsafe.Add(a, uint32(i1))) = oK + 1
fP:
	i2 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = i1
	i3 = 1
	i4 = b + 176
	oL = *(*int32)(unsafe.Add(a, uint32(i2)))
	if 1073741823 < oL {
		bz = d1
		gf = i4
		gg = i3
		goto aI
	}
	oM = oL + -1
	*(*int32)(unsafe.Add(a, uint32(i2))) = oM
	if oM != 0 {
		bz = d1
		gf = i4
		gg = i3
		goto aI
	}
	m.Env.X_Py_Dealloc(m, i2)
	a = m.M
	bz = d1
	gf = i4
	gg = i3
	goto aI
fL:
	oX = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < oX {
		goto fQ
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = oX + 1
fQ:
	i8 = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	oY = *(*int32)(unsafe.Add(a, uint32(i8)))
	if 1073741823 < oY {
		goto fR
	}
	*(*int32)(unsafe.Add(a, uint32(i8))) = oY + 1
fR:
	Ge = m.Env.PyException_GetTraceback(m, bX)
	a = m.M
	d3 = bX
	bB = i8
	bC = Ge
	goto fM
fN:
	Gg = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(Gg)+uint32(_consts[240])))
	Gh = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o2 = *(*int32)(unsafe.Add(a, uint32(Gh)+72))
	if o2 == 0 {
		goto fS
	}
	Gi = m.T0[o2].(func(*base.Module, int32, int32) int32)(m, l1, o1)
	a = m.M
	aI = Gi
fT:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = aI
	o3 = 893
	if aI != 0 {
		goto fU
	}
	i9 = 0
	aE = i9
	aF = i9
	aG = i9
	aH = o3
	goto b
fS:
	Gj = m.Env.PyObject_GetAttr(m, l1, o1)
	a = m.M
	aI = Gj
	goto fT
fU:
	o4 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < o4 {
		goto fV
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = o4 + 1
fV:
	o5 = m.G1
	Gk = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = Gk
	Gl = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aI
	Gm = m.Env.PyObject_VectorcallMethod(m, Gl, b+176, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = Gm
	o6 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < o6 {
		goto cj
	}
	o7 = o6 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = o7
	if o7 != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
cj:
	ja = *(*int32)(unsafe.Add(a, uint32(b)+332))
	o8 = *(*int32)(unsafe.Add(a, uint32(ja)))
	if 1073741823 < o8 {
		goto ck
	}
	o9 = o8 + -1
	*(*int32)(unsafe.Add(a, uint32(ja))) = o9
	if o9 != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, ja)
	a = m.M
ck:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = C
	e = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if e == C {
		d = b
		cT = C
		cU = T
		cV = O
		fF = by
		cW = C
		cX = C
		cY = C
		cZ = C
		c0 = C
		c1 = C
		c2 = C
		c3 = C
		c4 = C
		c5 = C
		c6 = C
		c7 = C
		c8 = C
		c9 = C
		da = C
		db = C
		dc = C
		dd = C
		fG = o3
		bS = C
		goto m
	}
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = d4
	Gn = m.G5
	if e == Gn {
		goto cl
	}
	Go = m.G1
	Gp = *(*int32)(unsafe.Add(a, uint32(Go)+uint32(_consts[243])))
	jb = Fn5681(m, Gp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = jb
	pa = 894
	if jb == 0 {
		ct = d4
		cu = pa
		goto f
	}
	pb = m.Env.PyObject_IsInstance(m, e, jb)
	a = m.M
	if pb == -1 {
		ct = d4
		cu = pa
		goto f
	}
	jc = *(*int32)(unsafe.Add(a, uint32(b)+328))
	pc = *(*int32)(unsafe.Add(a, uint32(jc)))
	if 1073741823 < pc {
		goto cm
	}
	pd = pc + -1
	*(*int32)(unsafe.Add(a, uint32(jc))) = pd
	if pd != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, jc)
	a = m.M
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	if pb != 0 {
		goto cl
	}
	pe = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Gq = m.G16
	Gr = m.G1
	pf = *(*int32)(unsafe.Add(a, uint32(Gr)+uint32(_consts[244])))
	if pe == Gq {
		goto fW
	}
	Gs = m.G35
	if pe != Gs {
		goto fX
	}
fW:
	Gt = Fn5686(m, e, pf)
	a = m.M
	gh = Gt
fY:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = gh
	pg = 895
	if gh == 0 {
		D0 = pg
		goto bq
	}
	ph = 0
	Gv = m.G1
	Gw = *(*int32)(unsafe.Add(a, uint32(Gv)+uint32(_consts[245])))
	pi = Fn5915(m, gh, Gw)
	a = m.M
	if pi < ph {
		ct = ph
		cu = pg
		goto f
	}
	jd = *(*int32)(unsafe.Add(a, uint32(b)+328))
	pj = *(*int32)(unsafe.Add(a, uint32(jd)))
	if 1073741823 < pj {
		goto cn
	}
	pk = pj + -1
	*(*int32)(unsafe.Add(a, uint32(jd))) = pk
	if pk != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, jd)
	a = m.M
cn:
	pl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = pl
	if pi != 0 {
		goto fZ
	}
	an = e
f0:
	GG = m.G1
	GH = *(*int32)(unsafe.Add(a, uint32(GG)+uint32(_consts[246])))
	d5 = Fn5681(m, GH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = d5
	if d5 == 0 {
		DZ = pl
		goto br
	}
	GI = *(*int32)(unsafe.Add(a, uint32(d5)+4))
	GJ = m.G12
	if GI == GJ {
		goto f1
	}
	d7 = 0
	gi = -2147483647
	gj = af
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d7
	GK = *(*int32)(unsafe.Add(a, uint32(b)+332))
	GL = Fn5687(m, GK, gj, gi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = GL
	Fn5650(m, d7)
	a = m.M
	jj = *(*int32)(unsafe.Add(a, uint32(b)+332))
	pA = *(*int32)(unsafe.Add(a, uint32(jj)))
	if 1073741823 < pA {
		goto co
	}
	pB = pA + -1
	*(*int32)(unsafe.Add(a, uint32(jj))) = pB
	if pB != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, jj)
	a = m.M
co:
	jk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = jk
	au = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if au == jk {
		DZ = jk
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	GM = m.G18
	if au == GM {
		goto cp
	}
	GN = m.G17
	if au == GN {
		goto cp
	}
	GO = m.G5
	if au != GO {
		goto f2
	}
cp:
	GP = m.G18
	DM = base.B2i32(au == GP)
	goto bs
cl:
	GQ = m.G1
	GR = *(*int32)(unsafe.Add(a, uint32(GQ)+uint32(_consts[247])))
	pE = Fn5681(m, GR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = pE
	gk = 903
	if pE == 0 {
		ct = d4
		cu = gk
		goto f
	}
	GS = m.G1
	pF = *(*int32)(unsafe.Add(a, uint32(GS)+uint32(_consts[248])))
	GT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	pG = *(*int32)(unsafe.Add(a, uint32(GT)+72))
	if pG == 0 {
		goto f3
	}
	GU = m.T0[pG].(func(*base.Module, int32, int32) int32)(m, l1, pF)
	a = m.M
	bY = GU
f4:
	if bY == 0 {
		ct = d4
		cu = gk
		goto f
	}
	jl = *(*int32)(unsafe.Add(a, uint32(b)+332))
	GW = *(*int32)(unsafe.Add(a, uint32(jl)+4))
	GX = m.G12
	if GW == GX {
		goto f5
	}
	aK = 0
	gl = -2147483647
	gm = af
aM:
	GY = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = GY
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aK
	GZ = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(GZ)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = d9
	if d9 == 0 {
		goto f6
	}
	pL = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < pL {
		pM = d9
		goto f7
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = pL + 1
	G2 = *(*int32)(unsafe.Add(a, uint32(b)+324))
	pM = G2
f7:
	G3 = *(*int32)(unsafe.Add(a, uint32(b)+332))
	G6 = m.Env.PyObject_Vectorcall(m, G3, gm, gl, pM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = G6
	Fn5650(m, aK)
	a = m.M
	pN = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < pN {
		goto cq
	}
	pO = pN + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = pO
	if pO != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
cq:
	jq = *(*int32)(unsafe.Add(a, uint32(b)+324))
	pP = *(*int32)(unsafe.Add(a, uint32(jq)))
	if 1073741823 < pP {
		goto cr
	}
	pQ = pP + -1
	*(*int32)(unsafe.Add(a, uint32(jq))) = pQ
	if pQ != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, jq)
	a = m.M
cr:
	pR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = pR
	jr = *(*int32)(unsafe.Add(a, uint32(b)+332))
	pS = *(*int32)(unsafe.Add(a, uint32(jr)))
	if 1073741823 < pS {
		goto cs
	}
	pT = pS + -1
	*(*int32)(unsafe.Add(a, uint32(jr))) = pT
	if pT != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, jr)
	a = m.M
cs:
	pU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = pU
	ah = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if ah == pU {
		ct = pR
		cu = gk
		goto f
	}
	pV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = pV
	G7 = m.G1
	pW = *(*int32)(unsafe.Add(a, uint32(G7)+uint32(_consts[250])))
	G8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	pX = *(*int32)(unsafe.Add(a, uint32(G8)+72))
	if pX == pV {
		goto f8
	}
	Ha = m.T0[pX].(func(*base.Module, int32, int32) int32)(m, l0, pW)
	a = m.M
	bZ = Ha
f9:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = bZ
	ea = 905
	if bZ != 0 {
		goto ga
	}
	aE = ah
	aF = 0
	aG = e
	aH = ea
	goto b
fX:
	Gu = m.Env.PyObject_GetItem(m, e, pf)
	a = m.M
	gh = Gu
	goto fY
fZ:
	Gx = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(Gx)+uint32(_consts[224])))
	Gy = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	pn = *(*int32)(unsafe.Add(a, uint32(Gy)+72))
	if pn == 0 {
		goto gb
	}
	Gz = m.T0[pn].(func(*base.Module, int32, int32) int32)(m, l0, pm)
	a = m.M
	aJ = Gz
gc:
	po = 896
	if aJ == 0 {
		D0 = po
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = aJ
	pp = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < pp {
		pq = aJ
		goto gd
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = pp + 1
	GB = *(*int32)(unsafe.Add(a, uint32(b)+332))
	pq = GB
gd:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = pq
	je = 0
	GC = m.G1
	GD = *(*int32)(unsafe.Add(a, uint32(GC)+uint32(_consts[251])))
	GE = m.Env.PyObject_VectorcallMethod(m, GD, b+176, int32(-2147483646), je)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = GE
	GF = *(*int32)(unsafe.Add(a, uint32(b)+332))
	Fn5650(m, GF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = je
	pr = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < pr {
		goto ct
	}
	ps = pr + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ps
	if ps != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ct:
	pt = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if pt == 0 {
		ct = je
		cu = po
		goto f
	}
	pu = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < pu {
		goto cu
	}
	pv = pu + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = pv
	if pv != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	an = pt
	goto f0
gb:
	GA = m.Env.PyObject_GetAttr(m, l0, pm)
	a = m.M
	aJ = GA
	goto gc
f1:
	jf = *(*int32)(unsafe.Add(a, uint32(d5)+8))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+12))
	pw = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < pw {
		goto ge
	}
	*(*int32)(unsafe.Add(a, uint32(d6))) = pw + 1
ge:
	px = *(*int32)(unsafe.Add(a, uint32(jf)))
	if 1073741823 < px {
		goto gf
	}
	*(*int32)(unsafe.Add(a, uint32(jf))) = px + 1
gf:
	jg = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = jf
	jh = 2
	ji = b + 176
	py = *(*int32)(unsafe.Add(a, uint32(jg)))
	if 1073741823 < py {
		d7 = d6
		gi = jh
		gj = ji
		goto aL
	}
	pz = py + -1
	*(*int32)(unsafe.Add(a, uint32(jg))) = pz
	if pz != 0 {
		d7 = d6
		gi = jh
		gj = ji
		goto aL
	}
	m.Env.X_Py_Dealloc(m, jg)
	a = m.M
	d7 = d6
	gi = jh
	gj = ji
	goto aL
f2:
	pC = 0
	pD = m.Env.PyObject_IsTrue(m, au)
	a = m.M
	if pC <= pD {
		DM = pD
		goto bs
	}
	aE = pC
	aF = au
	aG = an
	aH = 898
	goto b
f3:
	GV = m.Env.PyObject_GetAttr(m, l1, pF)
	a = m.M
	bY = GV
	goto f4
f5:
	jm = *(*int32)(unsafe.Add(a, uint32(jl)+8))
	d8 = *(*int32)(unsafe.Add(a, uint32(jl)+12))
	pH = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < pH {
		goto gg
	}
	*(*int32)(unsafe.Add(a, uint32(d8))) = pH + 1
gg:
	pI = *(*int32)(unsafe.Add(a, uint32(jm)))
	if 1073741823 < pI {
		goto gh
	}
	*(*int32)(unsafe.Add(a, uint32(jm))) = pI + 1
gh:
	jn = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = jm
	jo = 2
	jp = b + 176
	pJ = *(*int32)(unsafe.Add(a, uint32(jn)))
	if 1073741823 < pJ {
		aK = d8
		gl = jo
		gm = jp
		goto aM
	}
	pK = pJ + -1
	*(*int32)(unsafe.Add(a, uint32(jn))) = pK
	if pK != 0 {
		aK = d8
		gl = jo
		gm = jp
		goto aM
	}
	m.Env.X_Py_Dealloc(m, jn)
	a = m.M
	aK = d8
	gl = jo
	gm = jp
	goto aM
f6:
	Ar = 0
	if aK == Ar {
		goto aN
	}
	As = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < As {
		goto aN
	}
	At = As + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = At
	if At != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aN:
	W = 0
	d = b
	cT = W
	cU = T
	cV = O
	fF = by
	cW = W
	cX = W
	cY = W
	cZ = W
	c0 = W
	c1 = W
	c2 = W
	c3 = W
	c4 = W
	c5 = W
	c6 = W
	c7 = W
	c8 = W
	c9 = W
	da = W
	db = W
	dc = Ar
	dd = e
	fG = gk
	bS = bY
	goto m
f8:
	Hb = m.Env.PyObject_GetAttr(m, l0, pW)
	a = m.M
	bZ = Hb
	goto f9
ga:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = bZ
	pY = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < pY {
		pZ = bZ
		goto gi
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = pY + 1
	Hc = *(*int32)(unsafe.Add(a, uint32(b)+332))
	pZ = Hc
gi:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = pZ
	gn = 0
	Hd = m.G1
	He = *(*int32)(unsafe.Add(a, uint32(Hd)+uint32(_consts[252])))
	Hf = m.Env.PyObject_VectorcallMethod(m, He, b+176, int32(-2147483646), gn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = Hf
	Hg = *(*int32)(unsafe.Add(a, uint32(b)+332))
	Fn5650(m, Hg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = gn
	js = *(*int32)(unsafe.Add(a, uint32(b)+324))
	p0 = *(*int32)(unsafe.Add(a, uint32(js)))
	if 1073741823 < p0 {
		goto cv
	}
	p1 = p0 + -1
	*(*int32)(unsafe.Add(a, uint32(js))) = p1
	if p1 != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, js)
	a = m.M
cv:
	p2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = p2
	p3 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if p3 == p2 {
		it = gn
		goto w
	}
	Hh = m.G1
	Hi = *(*int32)(unsafe.Add(a, uint32(Hh)+uint32(_consts[238])))
	Y = Fn6021(m, p3, Hi)
	a = m.M
	if Y == 0 {
		it = gn
		goto w
	}
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = eb
	Hj = m.G1
	Hk = *(*int32)(unsafe.Add(a, uint32(b)+328))
	Hl = *(*int32)(unsafe.Add(a, uint32(Hj)+uint32(_consts[239])))
	bE = Fn6021(m, Hk, Hl)
	a = m.M
	if bE == eb {
		goto cw
	}
	Hm = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	Hn = m.G12
	if Hm == Hn {
		goto gj
	}
	ec = bE
	p8 = -2147483648
	p9 = af
gk:
	qa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = qa
	Ho = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = Ho
	Hp = Fn5687(m, ec, p9, p8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = Hp
	Hq = *(*int32)(unsafe.Add(a, uint32(b)+332))
	Fn5650(m, Hq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = qa
	qb = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < qb {
		goto cx
	}
	qc = qb + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = qc
	if qc != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
cx:
	gp = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if gp == 0 {
		goto cw
	}
	qd = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < qd {
		goto cy
	}
	qe = qd + -1
	*(*int32)(unsafe.Add(a, uint32(gp))) = qe
	if qe != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, gp)
	a = m.M
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 0
	jv = *(*int32)(unsafe.Add(a, uint32(b)+328))
	qf = *(*int32)(unsafe.Add(a, uint32(jv)))
	if 1073741823 < qf {
		goto cz
	}
	qg = qf + -1
	*(*int32)(unsafe.Add(a, uint32(jv))) = qg
	if qg != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, jv)
	a = m.M
cz:
	qh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = qh
	ed = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn6012(m, ed, b+320, b+316, b+312)
	a = m.M
	Hr = m.G1
	qi = *(*int32)(unsafe.Add(a, uint32(Hr)+uint32(_consts[253])))
	Hs = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	qj = *(*int32)(unsafe.Add(a, uint32(Hs)+72))
	if qj == qh {
		goto gl
	}
	Ht = m.T0[qj].(func(*base.Module, int32, int32) int32)(m, l0, qi)
	a = m.M
	aL = Ht
gm:
	if aL != 0 {
		goto gn
	}
	hN = 0
aO:
	Am = 0
	Dd = hN
	De = Am
	Df = Am
	goto bA
cw:
	Ap = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Ap {
		it = eb
		goto w
	}
	Aq = Ap + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = Aq
	if Aq != 0 {
		it = eb
		goto w
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	aE = ah
	aF = eb
	aG = e
	aH = ea
	goto b
gj:
	jt = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = jt
	ju = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	p4 = *(*int32)(unsafe.Add(a, uint32(jt)))
	if 1073741823 < p4 {
		goto gp
	}
	*(*int32)(unsafe.Add(a, uint32(jt))) = p4 + 1
gp:
	p5 = *(*int32)(unsafe.Add(a, uint32(ju)))
	if 1073741823 < p5 {
		goto gq
	}
	*(*int32)(unsafe.Add(a, uint32(ju))) = p5 + 1
gq:
	p6 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < p6 {
		goto cA
	}
	p7 = p6 + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = p7
	if p7 != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
cA:
	ec = ju
	p8 = 1
	p9 = b + 176
	goto gk
gl:
	Hu = m.Env.PyObject_GetAttr(m, l0, qi)
	a = m.M
	aL = Hu
	goto gm
gr:
	An = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < An {
		goto cB
	}
	Ao = An + -1
	*(*int32)(unsafe.Add(a, uint32(eZ))) = Ao
	if Ao != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, eZ)
	a = m.M
cB:
	mZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = mZ
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = mZ
	f3 = hM
	de = bK
	df = a0
	dg = bL
	dh = ab
	di = P
	dj = Q
	dk = R
	dl = K
	dm = L
	dn = D
	do = i
	dp = c
	dq = h
	dr = f
	ds = g
	dt = ah
	du = mZ
	dv = cP
	dw = bM
	goto ak
gn:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = aL
	qk = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < qk {
		ql = aL
		goto gs
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = qk + 1
	Hv = *(*int32)(unsafe.Add(a, uint32(b)+324))
	ql = Hv
gs:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ql
	jw = 0
	Hw = m.G1
	Hx = *(*int32)(unsafe.Add(a, uint32(Hw)+uint32(_consts[252])))
	Hy = m.Env.PyObject_VectorcallMethod(m, Hx, b+176, int32(-2147483646), jw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = Hy
	Hz = *(*int32)(unsafe.Add(a, uint32(b)+324))
	Fn5650(m, Hz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = jw
	qm = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < qm {
		goto cC
	}
	qn = qm + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = qn
	if qn != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
cC:
	qo = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if qo == 0 {
		goto bB
	}
	HA = m.G1
	HB = *(*int32)(unsafe.Add(a, uint32(HA)+uint32(_consts[238])))
	ai = Fn6021(m, qo, HB)
	a = m.M
	if ai == 0 {
		goto bB
	}
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = ee
	HC = m.G1
	HD = *(*int32)(unsafe.Add(a, uint32(b)+328))
	HE = *(*int32)(unsafe.Add(a, uint32(HC)+uint32(_consts[239])))
	ef = Fn6021(m, HD, HE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = ef
	if ef == ee {
		goto cD
	}
	HF = *(*int32)(unsafe.Add(a, uint32(ef)+4))
	HG = m.G12
	if HF == HG {
		goto gt
	}
	gq = -2147483648
	gr = af
aP:
	qt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = qt
	HH = *(*int32)(unsafe.Add(a, uint32(b)+324))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = HH
	HI = *(*int32)(unsafe.Add(a, uint32(b)+332))
	gs = Fn5687(m, HI, gr, gq)
	a = m.M
	HJ = *(*int32)(unsafe.Add(a, uint32(b)+324))
	Fn5650(m, HJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = qt
	jC = *(*int32)(unsafe.Add(a, uint32(b)+332))
	qu = *(*int32)(unsafe.Add(a, uint32(jC)))
	if 1073741823 < qu {
		goto cE
	}
	qv = qu + -1
	*(*int32)(unsafe.Add(a, uint32(jC))) = qv
	if qv != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, jC)
	a = m.M
cE:
	qw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = qw
	if gs == qw {
		goto cD
	}
	qx = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < qx {
		goto cF
	}
	qy = qx + -1
	*(*int32)(unsafe.Add(a, uint32(gs))) = qy
	if qy != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, gs)
	a = m.M
cF:
	jD = *(*int32)(unsafe.Add(a, uint32(b)+328))
	qz = *(*int32)(unsafe.Add(a, uint32(jD)))
	if 1073741823 < qz {
		goto cG
	}
	qA = qz + -1
	*(*int32)(unsafe.Add(a, uint32(jD))) = qA
	if qA != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, jD)
	a = m.M
cG:
	qB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = qB
	eg = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn6012(m, eg, b+308, b+304, b+300)
	a = m.M
	HK = m.G1
	qC = *(*int32)(unsafe.Add(a, uint32(HK)+uint32(_consts[254])))
	HL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	qD = *(*int32)(unsafe.Add(a, uint32(HL)+72))
	if qD == qB {
		goto gu
	}
	HM = m.T0[qD].(func(*base.Module, int32, int32) int32)(m, l0, qC)
	a = m.M
	ao = HM
gv:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = ao
	if ao != 0 {
		goto gw
	}
	qE = 0
	qS = qE
	qT = qE
gx:
	V = 0
	j = V
	k = V
	l = V
	n = V
	o = V
	p = V
	q = V
	r = V
	s = V
	t = V
	u = V
	v = V
	w = V
	x = V
	y = V
	z = V
	F = qS
	G = 906
	H = V
	I = qT
	A = e
	goto a
cD:
	Ak = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < Ak {
		hN = ee
		goto aO
	}
	Al = Ak + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = Al
	if Al != 0 {
		hN = ee
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	hN = ee
	goto aO
gt:
	jx = *(*int32)(unsafe.Add(a, uint32(ef)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = jx
	jy = *(*int32)(unsafe.Add(a, uint32(ef)+8))
	qp = *(*int32)(unsafe.Add(a, uint32(jx)))
	if 1073741823 < qp {
		goto gy
	}
	*(*int32)(unsafe.Add(a, uint32(jx))) = qp + 1
gy:
	qq = *(*int32)(unsafe.Add(a, uint32(jy)))
	if 1073741823 < qq {
		goto gz
	}
	*(*int32)(unsafe.Add(a, uint32(jy))) = qq + 1
gz:
	jz = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = jy
	jA = 1
	jB = b + 176
	qr = *(*int32)(unsafe.Add(a, uint32(jz)))
	if 1073741823 < qr {
		gq = jA
		gr = jB
		goto aP
	}
	qs = qr + -1
	*(*int32)(unsafe.Add(a, uint32(jz))) = qs
	if qs != 0 {
		gq = jA
		gr = jB
		goto aP
	}
	m.Env.X_Py_Dealloc(m, jz)
	a = m.M
	gq = jA
	gr = jB
	goto aP
gu:
	HN = m.Env.PyObject_GetAttr(m, l0, qC)
	a = m.M
	ao = HN
	goto gv
gA:
	qU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = qU
	HW = m.G1
	qV = *(*int32)(unsafe.Add(a, uint32(HW)+uint32(_consts[255])))
	HX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	qW = *(*int32)(unsafe.Add(a, uint32(HX)+72))
	if qW == qU {
		goto gB
	}
	HY = m.T0[qW].(func(*base.Module, int32, int32) int32)(m, l1, qV)
	a = m.M
	aM = HY
gC:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = aM
	qX = 908
	if aM != 0 {
		goto gD
	}
	h8 = qX
	h9 = 0
	goto x
gw:
	qF = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < qF {
		goto gE
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = qF + 1
gE:
	HO = m.G1
	qG = *(*int32)(unsafe.Add(a, uint32(HO)+uint32(_consts[256])))
	HP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	qH = *(*int32)(unsafe.Add(a, uint32(HP)+72))
	if qH == 0 {
		goto gF
	}
	HQ = m.T0[qH].(func(*base.Module, int32, int32) int32)(m, l1, qG)
	a = m.M
	gt = HQ
gG:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = gt
	if gt == 0 {
		jG = ao
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = gt
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ao
	HS = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(HS)+uint32(_consts[257])))
	if b0 == 0 {
		jG = ao
		goto cH
	}
	qI = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < qI {
		goto gH
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = qI + 1
gH:
	HT = m.G1
	HU = *(*int32)(unsafe.Add(a, uint32(HT)+uint32(_consts[258])))
	HV = m.Env.PyObject_VectorcallMethod(m, HU, b+176, int32(-2147483647), b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = HV
	qJ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < qJ {
		goto cI
	}
	qK = qJ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = qK
	if qK != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
cI:
	jE = *(*int32)(unsafe.Add(a, uint32(b)+324))
	qL = *(*int32)(unsafe.Add(a, uint32(jE)))
	if 1073741823 < qL {
		goto cJ
	}
	qM = qL + -1
	*(*int32)(unsafe.Add(a, uint32(jE))) = qM
	if qM != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, jE)
	a = m.M
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 0
	qN = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < qN {
		goto cK
	}
	qO = qN + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = qO
	if qO != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
cK:
	jF = *(*int32)(unsafe.Add(a, uint32(b)+332))
	qP = *(*int32)(unsafe.Add(a, uint32(jF)))
	if 1073741823 < qP {
		goto cL
	}
	qQ = qP + -1
	*(*int32)(unsafe.Add(a, uint32(jF))) = qQ
	if qQ != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, jF)
	a = m.M
cL:
	qR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = qR
	g = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if g != 0 {
		goto gA
	}
	jG = qR
cH:
	qS = jG
	qT = 0
	goto gx
gF:
	HR = m.Env.PyObject_GetAttr(m, l1, qG)
	a = m.M
	gt = HR
	goto gG
gB:
	HZ = m.Env.PyObject_GetAttr(m, l1, qV)
	a = m.M
	aM = HZ
	goto gC
gD:
	H0 = m.G18
	if aM == H0 {
		goto cM
	}
	H1 = m.G17
	if aM == H1 {
		goto cM
	}
	H2 = m.G5
	if aM != H2 {
		goto gI
	}
cM:
	H3 = m.G18
	gv = aM
	q0 = base.B2i32(aM != H3)
gJ:
	q1 = *(*int32)(unsafe.Add(a, uint32(gv)))
	if 1073741823 < q1 {
		goto cN
	}
	q2 = q1 + -1
	*(*int32)(unsafe.Add(a, uint32(gv))) = q2
	if q2 != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, gv)
	a = m.M
cN:
	q3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = q3
	if q0&base.B2i32(l1 != T) != 0 {
		goto gK
	}
	jH = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = jH
	q4 = 909
	if jH == 0 {
		nz = q4
		goto az
	}
	H5 = m.G1
	H6 = *(*int32)(unsafe.Add(a, uint32(H5)+uint32(_consts[259])))
	q5 = Fn5924(m, l1, H6, jH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = q5
	if q5 == 0 {
		nz = q4
		goto az
	}
	jI = *(*int32)(unsafe.Add(a, uint32(b)+328))
	q6 = *(*int32)(unsafe.Add(a, uint32(jI)))
	if 1073741823 < q6 {
		goto cO
	}
	q7 = q6 + -1
	*(*int32)(unsafe.Add(a, uint32(jI))) = q7
	if q7 != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, jI)
	a = m.M
cO:
	jJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = jJ
	q8 = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = jJ
	H7 = m.G1
	H8 = *(*int32)(unsafe.Add(a, uint32(H7)+uint32(_consts[260])))
	H9 = m.G5
	jK = Fn5924(m, l1, H8, H9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = jK
	if jK != 0 {
		sl = b + 332
		h = jK
		f = q8
		goto cP
	}
	Z = 0
	j = Z
	k = Z
	l = Z
	n = Z
	o = Z
	p = Z
	q = Z
	r = Z
	s = Z
	t = Z
	u = Z
	v = Z
	w = Z
	x = Z
	y = q8
	z = g
	F = Z
	G = 910
	H = Z
	I = jJ
	A = e
	goto a
gI:
	qY = 0
	qZ = m.Env.PyObject_IsTrue(m, aM)
	a = m.M
	if !(qY <= qZ) {
		gu = 0
		CM = gu
		CN = qY
		CO = gu
		CP = qX
		CQ = gu
		CR = gu
		goto bH
	}
	H4 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	gv = H4
	q0 = base.B2i32(qZ == 0)
	goto gJ
cP:
	sm = 0
	*(*int32)(unsafe.Add(a, uint32(sl))) = sm
	Je = m.G1
	sn = *(*int32)(unsafe.Add(a, uint32(Je)+uint32(_consts[261])))
	Jf = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	so = *(*int32)(unsafe.Add(a, uint32(Jf)+72))
	if so == sm {
		goto gL
	}
	Jg = m.T0[so].(func(*base.Module, int32, int32) int32)(m, l1, sn)
	a = m.M
	c = Jg
gM:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = c
	if c != 0 {
		goto gN
	}
	aa = 0
	j = aa
	k = aa
	l = aa
	n = aa
	o = aa
	p = aa
	q = aa
	r = aa
	s = aa
	t = aa
	u = aa
	v = aa
	w = aa
	x = h
	y = f
	z = g
	F = aa
	G = 937
	H = aa
	I = aa
	A = e
	goto a
gK:
	Ia = m.G1
	q9 = *(*int32)(unsafe.Add(a, uint32(Ia)+uint32(_consts[240])))
	Ib = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ra = *(*int32)(unsafe.Add(a, uint32(Ib)+72))
	if ra == 0 {
		goto gO
	}
	Ic = m.T0[ra].(func(*base.Module, int32, int32) int32)(m, l1, q9)
	a = m.M
	gw = Ic
gP:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = gw
	rb = 912
	if gw == 0 {
		nz = rb
		goto az
	}
	rc = 0
	Ie = m.G1
	If = *(*int32)(unsafe.Add(a, uint32(Ie)+uint32(_consts[259])))
	rd = m.Env.PySequence_Contains(m, gw, If)
	a = m.M
	if rc <= rd {
		goto gQ
	}
	eh = 0
	CS = eh
	CT = eh
	CU = rc
	CV = eh
	CW = rb
	CX = eh
	CY = eh
	goto bG
gO:
	Id = m.Env.PyObject_GetAttr(m, l1, q9)
	a = m.M
	gw = Id
	goto gP
gQ:
	jL = *(*int32)(unsafe.Add(a, uint32(b)+332))
	re = *(*int32)(unsafe.Add(a, uint32(jL)))
	if 1073741823 < re {
		goto cQ
	}
	rf = re + -1
	*(*int32)(unsafe.Add(a, uint32(jL))) = rf
	if rf != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, jL)
	a = m.M
cQ:
	gx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = gx
	if rd != 0 {
		goto gR
	}
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = ei
	gy = 923
	Ig = m.G1
	Ih = *(*int32)(unsafe.Add(a, uint32(Ig)+uint32(_consts[234])))
	ap = Fn5681(m, Ih)
	a = m.M
	if ap == ei {
		h8 = gy
		h9 = ei
		goto x
	}
	Ii = m.G1
	rg = *(*int32)(unsafe.Add(a, uint32(Ii)+uint32(_consts[256])))
	Ij = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	rh = *(*int32)(unsafe.Add(a, uint32(Ij)+72))
	if rh == 0 {
		goto gS
	}
	Ik = m.T0[rh].(func(*base.Module, int32, int32) int32)(m, l1, rg)
	a = m.M
	jM = Ik
gT:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = jM
	if jM != 0 {
		goto gU
	}
	CI = 924
	goto bI
gR:
	gA = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn6012(m, gA, b+288, b+284, b+280)
	a = m.M
	Iu = m.G1
	Iv = *(*int32)(unsafe.Add(a, uint32(Iu)+uint32(_consts[262])))
	rm = Fn5681(m, Iv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = rm
	b1 = 928
	if rm == 0 {
		rp = b1
		goto gV
	}
	Iw = m.G1
	rn = *(*int32)(unsafe.Add(a, uint32(Iw)+uint32(_consts[254])))
	Ix = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ro = *(*int32)(unsafe.Add(a, uint32(Ix)+72))
	if ro == 0 {
		goto gW
	}
	Iy = m.T0[ro].(func(*base.Module, int32, int32) int32)(m, l0, rn)
	a = m.M
	av = Iy
gX:
	if av != 0 {
		goto gY
	}
	rp = 930
gV:
	aA = 0
	aB = gx
	as = rp
	goto c
gS:
	Il = m.Env.PyObject_GetAttr(m, l1, rg)
	a = m.M
	jM = Il
	goto gT
gU:
	Im = m.G1
	ri = *(*int32)(unsafe.Add(a, uint32(Im)+uint32(_consts[256])))
	In = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	rj = *(*int32)(unsafe.Add(a, uint32(In)+72))
	if rj == 0 {
		goto gZ
	}
	Io = m.T0[rj].(func(*base.Module, int32, int32) int32)(m, l1, ri)
	a = m.M
	bF = Io
g0:
	if bF == 0 {
		goto bJ
	}
	Iq = m.G1
	gz = m.Env.PyObject_Repr(m, bF)
	a = m.M
	if gz != 0 {
		goto g1
	}
	rk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = rk
	cp = bF
	cq = 925
	cr = ap
	cs = rk
	goto g
gZ:
	Ip = m.Env.PyObject_GetAttr(m, l1, ri)
	a = m.M
	bF = Ip
	goto g0
g1:
	Ir = *(*int32)(unsafe.Add(a, uint32(Iq)+uint32(_consts[263])))
	Is = *(*int32)(unsafe.Add(a, uint32(gz)+4))
	It = m.G27
	if Is == It {
		*(*int32)(unsafe.Add(a, uint32(b)+296)) = gz
		goto bK
	}
	rl = Fn6024(m, gz, Ir)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = rl
	if rl != 0 {
		goto bK
	}
	cp = bF
	cq = 925
	cr = ap
	cs = ei
	goto g
gY:
	IA = m.G1
	rq = *(*int32)(unsafe.Add(a, uint32(IA)+uint32(_consts[253])))
	IB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	rr = *(*int32)(unsafe.Add(a, uint32(IB)+72))
	if rr == 0 {
		goto g2
	}
	IC = m.T0[rr].(func(*base.Module, int32, int32) int32)(m, l0, rq)
	a = m.M
	jN = IC
g3:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = jN
	if jN != 0 {
		goto g4
	}
	aA = av
	aB = gx
	as = 931
	goto c
gW:
	Iz = m.Env.PyObject_GetAttr(m, l0, rn)
	a = m.M
	av = Iz
	goto gX
g2:
	ID = m.Env.PyObject_GetAttr(m, l0, rq)
	a = m.M
	jN = ID
	goto g3
g4:
	IE = m.G1
	IF = *(*int32)(unsafe.Add(a, uint32(IE)+uint32(_consts[264])))
	aN = Fn5681(m, IF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aN
	if aN == 0 {
		aA = av
		aB = gx
		as = 932
		goto c
	}
	IG = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	IH = m.G12
	if IG == IH {
		goto g5
	}
	ej = aN
	jP = 0
	rw = -2147483647
	rx = af
g6:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = jP
	II = Fn5687(m, ej, rx, rw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = II
	Fn5650(m, jP)
	a = m.M
	ry = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < ry {
		goto cR
	}
	rz = ry + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = rz
	if rz != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
cR:
	rA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = rA
	IJ = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if IJ != 0 {
		goto g7
	}
	aA = av
	aB = rA
	as = 932
	goto c
g5:
	gB = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	jO = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	rs = *(*int32)(unsafe.Add(a, uint32(jO)))
	if 1073741823 < rs {
		goto g8
	}
	*(*int32)(unsafe.Add(a, uint32(jO))) = rs + 1
g8:
	rt = *(*int32)(unsafe.Add(a, uint32(gB)))
	if 1073741823 < rt {
		goto g9
	}
	*(*int32)(unsafe.Add(a, uint32(gB))) = rt + 1
g9:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = gB
	ru = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ru {
		goto cS
	}
	rv = ru + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = rv
	if rv != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
cS:
	ej = gB
	jP = jO
	rw = 2
	rx = b + 176
	goto g6
g7:
	jQ = *(*int32)(unsafe.Add(a, uint32(b)+296))
	IK = *(*int32)(unsafe.Add(a, uint32(jQ)+4))
	IL = m.G12
	if IK == IL {
		goto ha
	}
	cv = 0
	gC = -2147483647
	gD = bA
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cv
	IM = *(*int32)(unsafe.Add(a, uint32(b)+324))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = IM
	IN = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = IN
	IO = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(IO)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bG
	if bG == 0 {
		aA = av
		aB = cv
		as = b1
		goto c
	}
	rF = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < rF {
		goto hb
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = rF + 1
hb:
	IP = *(*int32)(unsafe.Add(a, uint32(b)+296))
	IQ = m.Env.PyObject_Vectorcall(m, IP, gD, gC, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = IQ
	Fn5650(m, cv)
	a = m.M
	rG = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < rG {
		goto cT
	}
	rH = rG + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = rH
	if rH != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
cT:
	jV = *(*int32)(unsafe.Add(a, uint32(b)+324))
	rI = *(*int32)(unsafe.Add(a, uint32(jV)))
	if 1073741823 < rI {
		goto cU
	}
	rJ = rI + -1
	*(*int32)(unsafe.Add(a, uint32(jV))) = rJ
	if rJ != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, jV)
	a = m.M
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 0
	jW = *(*int32)(unsafe.Add(a, uint32(b)+328))
	rK = *(*int32)(unsafe.Add(a, uint32(jW)))
	if 1073741823 < rK {
		goto cV
	}
	rL = rK + -1
	*(*int32)(unsafe.Add(a, uint32(jW))) = rL
	if rL != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, jW)
	a = m.M
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	rM = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < rM {
		goto cW
	}
	rN = rM + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = rN
	if rN != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
cW:
	rO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = rO
	jX = *(*int32)(unsafe.Add(a, uint32(b)+296))
	rP = *(*int32)(unsafe.Add(a, uint32(jX)))
	if 1073741823 < rP {
		goto cX
	}
	rQ = rP + -1
	*(*int32)(unsafe.Add(a, uint32(jX))) = rQ
	if rQ != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, jX)
	a = m.M
cX:
	jY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = jY
	aO = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if aO == jY {
		aA = rO
		aB = jY
		as = b1
		goto c
	}
	rR = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	IR = m.G13
	if rR == IR {
		goto hc
	}
	IS = m.G14
	if rR != IS {
		goto hd
	}
	rS = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	if rS != 2 {
		el = rS
		goto cY
	}
	rT = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	jZ = *(*int32)(unsafe.Add(a, uint32(rT)))
	rU = *(*int32)(unsafe.Add(a, uint32(jZ)))
	if 1073741823 < rU {
		rV = rT
		goto he
	}
	*(*int32)(unsafe.Add(a, uint32(jZ))) = rU + 1
	IT = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	rV = IT
he:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = jZ
	gE = *(*int32)(unsafe.Add(a, uint32(rV)+4))
	rW = *(*int32)(unsafe.Add(a, uint32(gE)))
	if 1073741823 < rW {
		goto hf
	}
	*(*int32)(unsafe.Add(a, uint32(gE))) = rW + 1
hf:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = gE
	en = gE
cZ:
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+332))
	r2 = *(*int32)(unsafe.Add(a, uint32(j2)))
	if r2 <= 1073741823 {
		goto hg
	}
	ep = b + 332
	eq = en
B:
	er = 0
	*(*int32)(unsafe.Add(a, uint32(ep))) = er
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = er
	Ja = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = er
	Jb = *(*int32)(unsafe.Add(a, uint32(b)+288))
	Fn5650(m, Jb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = er
	Jc = *(*int32)(unsafe.Add(a, uint32(b)+284))
	Fn5650(m, Jc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = er
	Jd = *(*int32)(unsafe.Add(a, uint32(b)+280))
	Fn5650(m, Jd)
	a = m.M
	sl = b + 280
	h = eq
	f = Ja
	goto cP
ha:
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)+8))
	ek = *(*int32)(unsafe.Add(a, uint32(jQ)+12))
	rB = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < rB {
		goto hh
	}
	*(*int32)(unsafe.Add(a, uint32(ek))) = rB + 1
hh:
	rC = *(*int32)(unsafe.Add(a, uint32(jR)))
	if 1073741823 < rC {
		goto hi
	}
	*(*int32)(unsafe.Add(a, uint32(jR))) = rC + 1
hi:
	jS = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = jR
	jT = 2
	jU = b + 176
	rD = *(*int32)(unsafe.Add(a, uint32(jS)))
	if 1073741823 < rD {
		cv = ek
		gC = jT
		gD = jU
		goto aQ
	}
	rE = rD + -1
	*(*int32)(unsafe.Add(a, uint32(jS))) = rE
	if rE != 0 {
		cv = ek
		gC = jT
		gD = jU
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, jS)
	a = m.M
	cv = ek
	gC = jT
	gD = jU
	goto aQ
c0:
	m.Env.X_Py_Dealloc(m, sk)
	a = m.M
	ep = si
	eq = sj
	goto B
hg:
	sg = r2 + -1
	*(*int32)(unsafe.Add(a, uint32(j2))) = sg
	sh = b + 332
	if sg != 0 {
		ep = sh
		eq = en
		goto B
	}
	si = sh
	sj = en
	sk = j2
	goto c0
hj:
	j3 = *(*int32)(unsafe.Add(a, uint32(b)+332))
	r5 = *(*int32)(unsafe.Add(a, uint32(j3)))
	if 1073741823 < r5 {
		goto c1
	}
	r6 = r5 + -1
	*(*int32)(unsafe.Add(a, uint32(j3))) = r6
	if r6 != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, j3)
	a = m.M
c1:
	j4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = j4
	r7 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	I1 = *(*int32)(unsafe.Add(a, uint32(r7)+4))
	j5 = *(*int32)(unsafe.Add(a, uint32(I1)+112))
	j6 = m.T0[j5].(func(*base.Module, int32) int32)(m, r7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = j6
	if j6 == j4 {
		r8 = j4
		goto hk
	}
	I2 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	eo = m.T0[j5].(func(*base.Module, int32) int32)(m, I2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = eo
	if eo != 0 {
		goto hl
	}
	r8 = 1
hk:
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	r9 = *(*int32)(unsafe.Add(a, uint32(j7)))
	if 1073741823 < r9 {
		goto c2
	}
	sa = r9 + -1
	*(*int32)(unsafe.Add(a, uint32(j7))) = sa
	if sa != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, j7)
	a = m.M
c2:
	j8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = j8
	I3 = Fn5919(m)
	a = m.M
	if I3 != 0 {
		nk = j8
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = r8
	sb = m.G1
	if j6 != 0 {
		goto hm
	}
	sc = 27635
hn:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = sb + sc
	I4 = m.G9
	I5 = *(*int32)(unsafe.Add(a, uint32(I4)))
	I6 = m.Env.PyErr_Format(m, I5, sb+53039, b+160)
	a = m.M
	aA = j8
	aB = 0
	as = b1
	goto c
c3:
	r4 = 0
	aA = r4
	aB = r4
	as = b1
	goto c
hd:
	r3 = m.Env.PyObject_GetIter(m, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = r3
	if r3 != 0 {
		goto hj
	}
	goto c3
ho:
	j1 = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = j1
	r0 = *(*int32)(unsafe.Add(a, uint32(j1)))
	if 1073741823 < r0 {
		goto hp
	}
	*(*int32)(unsafe.Add(a, uint32(j1))) = r0 + 1
hp:
	em = *(*int32)(unsafe.Add(a, uint32(aO)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = em
	r1 = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < r1 {
		en = em
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(em))) = r1 + 1
	en = em
	goto cZ
cY:
	if el < 3 {
		goto hq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 2
	IU = m.G1
	IV = m.G9
	IW = *(*int32)(unsafe.Add(a, uint32(IV)))
	IX = m.Env.PyErr_Format(m, IW, IU+124945, b+128)
	a = m.M
	goto c3
hc:
	rX = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	if rX == 2 {
		goto ho
	}
	el = rX
	goto cY
hq:
	j0 = 0
	if el < j0 {
		nk = j0
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = el
	rY = m.G1
	if el == 1 {
		goto hr
	}
	rZ = 27635
hs:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = rY + rZ
	IY = m.G9
	IZ = *(*int32)(unsafe.Add(a, uint32(IY)))
	I0 = m.Env.PyErr_Format(m, IZ, rY+53039, b+144)
	a = m.M
	nk = j0
	goto aC
hr:
	rZ = 125320
	goto hs
hl:
	j9 = 0
	I7 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	I8 = m.T0[j5].(func(*base.Module, int32) int32)(m, I7)
	a = m.M
	I9 = Fn5922(m, I8, 2)
	a = m.M
	if I9 < j9 {
		aA = j9
		aB = j9
		as = b1
		goto c
	}
	ka = *(*int32)(unsafe.Add(a, uint32(b)+328))
	sd = *(*int32)(unsafe.Add(a, uint32(ka)))
	if sd <= 1073741823 {
		goto ht
	}
	ep = b + 328
	eq = eo
	goto B
hm:
	sc = 125320
	goto hn
ht:
	se = sd + -1
	*(*int32)(unsafe.Add(a, uint32(ka))) = se
	sf = b + 328
	if se == 0 {
		si = sf
		sj = eo
		sk = ka
		goto c0
	}
	ep = sf
	eq = eo
	goto B
gL:
	Jh = m.Env.PyObject_GetAttr(m, l1, sn)
	a = m.M
	c = Jh
	goto gM
gN:
	sp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = sp
	Ji = m.G1
	sq = *(*int32)(unsafe.Add(a, uint32(Ji)+uint32(_consts[266])))
	Jj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sr = *(*int32)(unsafe.Add(a, uint32(Jj)+72))
	if sr == sp {
		goto hu
	}
	Jk = m.T0[sr].(func(*base.Module, int32, int32) int32)(m, c, sq)
	a = m.M
	i = Jk
hv:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = i
	if i != 0 {
		goto hw
	}
	ad = 0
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
	w = c
	x = h
	y = f
	z = g
	F = ad
	G = 938
	H = ad
	I = ad
	A = e
	goto a
hu:
	Jl = m.Env.PyObject_GetAttr(m, c, sq)
	a = m.M
	i = Jl
	goto hv
hw:
	ss = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ss
	Jm = m.G1
	st = *(*int32)(unsafe.Add(a, uint32(Jm)+uint32(_consts[267])))
	Jn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	su = *(*int32)(unsafe.Add(a, uint32(Jn)+72))
	if su == ss {
		goto hx
	}
	Jo = m.T0[su].(func(*base.Module, int32, int32) int32)(m, c, st)
	a = m.M
	aP = Jo
hy:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = aP
	es = 939
	if aP == 0 {
		goto bQ
	}
	Jq = m.G18
	if aP == Jq {
		goto c4
	}
	Jr = m.G17
	if aP == Jr {
		goto c4
	}
	Js = m.G5
	if aP != Js {
		goto hz
	}
c4:
	Jt = m.G18
	gF = aP
	sx = base.B2i32(aP != Jt)
hA:
	sy = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741823 < sy {
		goto c5
	}
	sz = sy + -1
	*(*int32)(unsafe.Add(a, uint32(gF))) = sz
	if sz != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, gF)
	a = m.M
c5:
	kb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = kb
	if sx == kb {
		goto c6
	}
	Jv = m.G1
	sA = *(*int32)(unsafe.Add(a, uint32(Jv)+uint32(_consts[268])))
	Jw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sB = *(*int32)(unsafe.Add(a, uint32(Jw)+72))
	if sB == 0 {
		goto hB
	}
	Jx = m.T0[sB].(func(*base.Module, int32, int32) int32)(m, c, sA)
	a = m.M
	aQ = Jx
hC:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = aQ
	if aQ == 0 {
		ff = es
		goto o
	}
	Jz = m.G18
	if aQ == Jz {
		goto c7
	}
	JA = m.G17
	if aQ == JA {
		goto c7
	}
	JB = m.G5
	if aQ != JB {
		goto hD
	}
c7:
	JC = m.G18
	gG = aQ
	sE = base.B2i32(aQ != JC)
hE:
	sF = *(*int32)(unsafe.Add(a, uint32(gG)))
	if 1073741823 < sF {
		goto c8
	}
	sG = sF + -1
	*(*int32)(unsafe.Add(a, uint32(gG))) = sG
	if sG != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, gG)
	a = m.M
c8:
	sH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = sH
	if sE == sH {
		goto c6
	}
	JE = m.G1
	sI = *(*int32)(unsafe.Add(a, uint32(JE)+uint32(_consts[269])))
	JF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sJ = *(*int32)(unsafe.Add(a, uint32(JF)+72))
	if sJ == 0 {
		goto hF
	}
	JG = m.T0[sJ].(func(*base.Module, int32, int32) int32)(m, c, sI)
	a = m.M
	aR = JG
hG:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = aR
	if aR == 0 {
		goto bQ
	}
	JI = m.G18
	if aR == JI {
		goto c9
	}
	JJ = m.G17
	if aR == JJ {
		goto c9
	}
	JK = m.G5
	if aR != JK {
		goto hH
	}
c9:
	JL = m.G18
	gH = aR
	sM = base.B2i32(aR != JL)
hI:
	sN = *(*int32)(unsafe.Add(a, uint32(gH)))
	if 1073741823 < sN {
		goto da
	}
	sO = sN + -1
	*(*int32)(unsafe.Add(a, uint32(gH))) = sO
	if sO != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, gH)
	a = m.M
da:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	if sM != 0 {
		goto db
	}
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 0
	JN = m.G1
	JO = *(*int32)(unsafe.Add(a, uint32(JN)+uint32(_consts[270])))
	sP = Fn5681(m, JO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = sP
	if sP != 0 {
		goto hJ
	}
	ff = 940
	goto o
hx:
	Jp = m.Env.PyObject_GetAttr(m, c, st)
	a = m.M
	aP = Jp
	goto hy
hz:
	sv = 0
	sw = m.Env.PyObject_IsTrue(m, aP)
	a = m.M
	if sw < sv {
		hZ = sv
		h0 = es
		goto y
	}
	Ju = *(*int32)(unsafe.Add(a, uint32(b)+296))
	gF = Ju
	sx = base.B2i32(sw == 0)
	goto hA
db:
	KA = m.G1
	tM = *(*int32)(unsafe.Add(a, uint32(KA)+uint32(_consts[271])))
	KB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	tN = *(*int32)(unsafe.Add(a, uint32(KB)+72))
	if tN == 0 {
		goto hK
	}
	KC = m.T0[tN].(func(*base.Module, int32, int32) int32)(m, c, tM)
	a = m.M
	b5 = KC
hL:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = b5
	tO = 949
	if b5 == 0 {
		ff = tO
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = b5
	tP = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < tP {
		tQ = b5
		goto hM
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = tP + 1
	KE = *(*int32)(unsafe.Add(a, uint32(b)+332))
	tQ = KE
hM:
	gP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = gP
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = tQ
	KF = m.G1
	KG = *(*int32)(unsafe.Add(a, uint32(KF)+uint32(_consts[272])))
	KH = m.Env.PyObject_VectorcallMethod(m, KG, b+176, int32(-2147483647), gP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = KH
	KI = *(*int32)(unsafe.Add(a, uint32(b)+332))
	Fn5650(m, KI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = gP
	kv = *(*int32)(unsafe.Add(a, uint32(b)+324))
	tR = *(*int32)(unsafe.Add(a, uint32(kv)))
	if 1073741823 < tR {
		goto dc
	}
	tS = tR + -1
	*(*int32)(unsafe.Add(a, uint32(kv))) = tS
	if tS != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, kv)
	a = m.M
dc:
	tT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = tT
	D = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if D == tT {
		ni = gP
		nj = tO
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	KJ = m.G5
	gQ = *(*int32)(unsafe.Add(a, uint32(KJ)))
	if 1073741823 < gQ {
		goto dd
	}
	KK = m.G5
	*(*int32)(unsafe.Add(a, uint32(KK))) = gQ + 1
	if gQ == 1073741823 {
		goto dd
	}
	KL = m.G5
	*(*int32)(unsafe.Add(a, uint32(KL))) = gQ + 2
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = g
	tU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < tU {
		tV = g
		goto hN
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = tU + 1
	KM = *(*int32)(unsafe.Add(a, uint32(b)+324))
	tV = KM
hN:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = tV
	tW = m.G1
	KN = *(*int32)(unsafe.Add(a, uint32(tW)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = KN
	gR = 0
	KO = *(*int32)(unsafe.Add(a, uint32(tW)+uint32(_consts[242])))
	KP = m.Env.PyObject_VectorcallMethod(m, KO, b+176, int32(-2147483646), gR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = KP
	KQ = *(*int32)(unsafe.Add(a, uint32(b)+324))
	Fn5650(m, KQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = gR
	tX = *(*int32)(unsafe.Add(a, uint32(b)+296))
	KR = m.G5
	tY = 953
	if tX == gR {
		nd = KR
		ne = gR
		nf = tY
		goto aE
	}
	tZ = 0
	KS = m.G1
	KT = *(*int32)(unsafe.Add(a, uint32(KS)+uint32(_consts[274])))
	t0 = Fn5915(m, tX, KT)
	a = m.M
	KU = m.G5
	if tZ <= t0 {
		goto hO
	}
	t1 = 0
	Bv = KU
	Bw = t1
	Bx = tY
	By = tZ
	Bz = t1
	goto bV
hB:
	Jy = m.Env.PyObject_GetAttr(m, c, sA)
	a = m.M
	aQ = Jy
	goto hC
hD:
	sC = 0
	sD = m.Env.PyObject_IsTrue(m, aQ)
	a = m.M
	if sD < sC {
		hZ = sC
		h0 = es
		goto y
	}
	JD = *(*int32)(unsafe.Add(a, uint32(b)+296))
	gG = JD
	sE = base.B2i32(sD == 0)
	goto hE
hF:
	JH = m.Env.PyObject_GetAttr(m, c, sI)
	a = m.M
	aR = JH
	goto hG
hH:
	sK = 0
	sL = m.Env.PyObject_IsTrue(m, aR)
	a = m.M
	if sL < sK {
		ni = sK
		nj = es
		goto aD
	}
	JM = *(*int32)(unsafe.Add(a, uint32(b)+296))
	gH = JM
	sM = base.B2i32(sL == 0)
	goto hI
hJ:
	JP = m.G1
	JQ = *(*int32)(unsafe.Add(a, uint32(JP)+uint32(_consts[275])))
	sQ = Fn5681(m, JQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = sQ
	sR = 941
	if sQ == 0 {
		ff = sR
		goto o
	}
	JR = m.G1
	sS = *(*int32)(unsafe.Add(a, uint32(JR)+uint32(_consts[267])))
	JS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sT = *(*int32)(unsafe.Add(a, uint32(JS)+72))
	if sT == 0 {
		goto hP
	}
	JT = m.T0[sT].(func(*base.Module, int32, int32) int32)(m, c, sS)
	a = m.M
	aj = JT
hQ:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aj
	if aj != 0 {
		goto hR
	}
	ff = 942
	goto o
hP:
	JU = m.Env.PyObject_GetAttr(m, c, sS)
	a = m.M
	aj = JU
	goto hQ
hR:
	sU = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < sU {
		goto hS
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = sU + 1
hS:
	gI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = gI
	JV = m.G1
	JW = *(*int32)(unsafe.Add(a, uint32(JV)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aj
	cw = m.Env.PyObject_VectorcallMethod(m, JW, b+176, int32(-2147483647), gI)
	a = m.M
	sV = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < sV {
		goto aR
	}
	kc = sV + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = kc
	if kc != 0 {
		sX = kc
		goto hT
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	sW = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < sW {
		goto aR
	}
	sX = sW
hT:
	sY = sX + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = sY
	if sY != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	if cw == 0 {
		sZ = 0
		fb = gI
		fc = sZ
		fd = 942
		fe = sZ
		goto p
	}
	JX = m.G1
	s0 = *(*int32)(unsafe.Add(a, uint32(JX)+uint32(_consts[268])))
	JY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s1 = *(*int32)(unsafe.Add(a, uint32(JY)+72))
	if s1 == 0 {
		goto hU
	}
	JZ = m.T0[s1].(func(*base.Module, int32, int32) int32)(m, c, s0)
	a = m.M
	aq = JZ
hV:
	if aq == 0 {
		BI = gI
		goto bS
	}
	s2 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < s2 {
		goto hW
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = s2 + 1
hW:
	gJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = gJ
	J1 = m.G1
	J2 = *(*int32)(unsafe.Add(a, uint32(J1)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aq
	cx = m.Env.PyObject_VectorcallMethod(m, J2, b+176, int32(-2147483647), gJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cx
	s3 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < s3 {
		goto aS
	}
	kd = s3 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = kd
	if kd != 0 {
		s5 = kd
		goto hX
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	s4 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < s4 {
		goto aS
	}
	s5 = s4
hX:
	s6 = s5 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = s6
	if s6 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aS:
	if cx == 0 {
		BI = gJ
		goto bS
	}
	J3 = m.G1
	s7 = *(*int32)(unsafe.Add(a, uint32(J3)+uint32(_consts[269])))
	J4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s8 = *(*int32)(unsafe.Add(a, uint32(J4)+72))
	if s8 == 0 {
		goto hY
	}
	J5 = m.T0[s8].(func(*base.Module, int32, int32) int32)(m, c, s7)
	a = m.M
	ar = J5
hZ:
	if ar == 0 {
		BH = gJ
		goto bT
	}
	s9 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < s9 {
		goto h0
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = s9 + 1
h0:
	ke = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ke
	J7 = m.G1
	J8 = *(*int32)(unsafe.Add(a, uint32(J7)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ar
	et = m.Env.PyObject_VectorcallMethod(m, J8, b+176, int32(-2147483647), ke)
	a = m.M
	ta = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ta {
		goto aT
	}
	kf = ta + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = kf
	if kf != 0 {
		tc = kf
		goto h1
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	tb = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < tb {
		goto aT
	}
	tc = tb
h1:
	td = tc + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = td
	if td != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aT:
	if et == 0 {
		BH = ke
		goto bT
	}
	kg = *(*int32)(unsafe.Add(a, uint32(b)+324))
	J9 = *(*int32)(unsafe.Add(a, uint32(kg)+4))
	Ka = m.G12
	if J9 == Ka {
		goto h2
	}
	ev = 0
	gK = -2147483645
	gL = bA
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ev
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cw
	Kb = *(*int32)(unsafe.Add(a, uint32(b)+324))
	Kc = Fn5687(m, Kb, gL, gK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = Kc
	Fn5650(m, ev)
	a = m.M
	ti = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < ti {
		goto de
	}
	tj = ti + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = tj
	if tj != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
de:
	tk = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < tk {
		goto df
	}
	tl = tk + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = tl
	if tl != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
df:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	tm = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < tm {
		goto dg
	}
	tn = tm + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = tn
	if tn != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
dg:
	kl = *(*int32)(unsafe.Add(a, uint32(b)+324))
	to = *(*int32)(unsafe.Add(a, uint32(kl)))
	if 1073741823 < to {
		goto dh
	}
	tp = to + -1
	*(*int32)(unsafe.Add(a, uint32(kl))) = tp
	if tp != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, kl)
	a = m.M
dh:
	km = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = km
	Kd = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if Kd == km {
		ni = km
		nj = sR
		goto aD
	}
	tq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < tq {
		goto h3
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = tq + 1
h3:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = f
	Ke = m.G1
	Kf = *(*int32)(unsafe.Add(a, uint32(Ke)+uint32(_consts[276])))
	b3 = m.Env.PyObject_VectorcallMethod(m, Kf, b+176, int32(-2147483647), b2)
	a = m.M
	Fn5650(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = b2
	cy = 946
	if b3 == b2 {
		hZ = b2
		h0 = cy
		goto y
	}
	Kg = m.G5
	if b3 != Kg {
		goto h4
	}
	Kh = m.G1
	Ki = m.G15
	Kj = *(*int32)(unsafe.Add(a, uint32(Ki)))
	m.Env.PyErr_SetString(m, Kj, Kh+62654)
	a = m.M
	Kk = m.G5
	fg = b2
	fh = cy
	fi = Kk
	goto n
hU:
	J0 = m.Env.PyObject_GetAttr(m, c, s0)
	a = m.M
	aq = J0
	goto hV
hY:
	J6 = m.Env.PyObject_GetAttr(m, c, s7)
	a = m.M
	ar = J6
	goto hZ
h2:
	kh = *(*int32)(unsafe.Add(a, uint32(kg)+8))
	eu = *(*int32)(unsafe.Add(a, uint32(kg)+12))
	te = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < te {
		goto h5
	}
	*(*int32)(unsafe.Add(a, uint32(eu))) = te + 1
h5:
	tf = *(*int32)(unsafe.Add(a, uint32(kh)))
	if 1073741823 < tf {
		goto h6
	}
	*(*int32)(unsafe.Add(a, uint32(kh))) = tf + 1
h6:
	ki = *(*int32)(unsafe.Add(a, uint32(b)+324))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = kh
	kj = 4
	kk = b + 176
	tg = *(*int32)(unsafe.Add(a, uint32(ki)))
	if 1073741823 < tg {
		ev = eu
		gK = kj
		gL = kk
		goto aU
	}
	th = tg + -1
	*(*int32)(unsafe.Add(a, uint32(ki))) = th
	if th != 0 {
		ev = eu
		gK = kj
		gL = kk
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ki)
	a = m.M
	ev = eu
	gK = kj
	gL = kk
	goto aU
h4:
	tr = m.Env.PySet_New(m, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = tr
	if tr == 0 {
		fg = b2
		fh = cy
		fi = b3
		goto n
	}
	ts = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < ts {
		goto di
	}
	tt = ts + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = tt
	if tt != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
di:
	tu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < tu {
		goto h7
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = tu + 1
h7:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = i
	Kl = m.G1
	Km = *(*int32)(unsafe.Add(a, uint32(Kl)+uint32(_consts[276])))
	b4 = m.Env.PyObject_VectorcallMethod(m, Km, b+176, int32(-2147483647), cz)
	a = m.M
	Fn5650(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cz
	if b4 == cz {
		hZ = cz
		h0 = cy
		goto y
	}
	Kn = m.G5
	if b4 == Kn {
		Ko = m.G1
		Kp = m.G15
		Kq = *(*int32)(unsafe.Add(a, uint32(Kp)))
		m.Env.PyErr_SetString(m, Kq, Ko+62654)
		a = m.M
		Kr = m.G5
		fg = cz
		fh = cy
		fi = Kr
		goto n
	}
	tv = 0
	Ks = *(*int32)(unsafe.Add(a, uint32(b)+324))
	Kt = Fn6034(m, Ks, b4)
	a = m.M
	if !(tv <= Kt) {
		fb = tv
		fc = 0
		fd = cy
		fe = b4
		goto p
	}
	tw = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < tw {
		goto dj
	}
	tx = tw + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = tx
	if tx != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
dj:
	kn = *(*int32)(unsafe.Add(a, uint32(b)+332))
	Ku = *(*int32)(unsafe.Add(a, uint32(kn)+4))
	Kv = m.G12
	if Ku != Kv {
		ew = 0
		gM = -2147483646
		gN = af
		goto aV
	}
	cA = *(*int32)(unsafe.Add(a, uint32(kn)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cA
	ko = *(*int32)(unsafe.Add(a, uint32(kn)+8))
	ty = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < ty {
		goto h8
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = ty + 1
h8:
	tz = *(*int32)(unsafe.Add(a, uint32(ko)))
	if 1073741823 < tz {
		goto h9
	}
	*(*int32)(unsafe.Add(a, uint32(ko))) = tz + 1
h9:
	kp = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = ko
	kq = 3
	kr = b + 176
	tA = *(*int32)(unsafe.Add(a, uint32(kp)))
	if 1073741823 < tA {
		ew = cA
		gM = kq
		gN = kr
		goto aV
	}
	tB = tA + -1
	*(*int32)(unsafe.Add(a, uint32(kp))) = tB
	if tB != 0 {
		ew = cA
		gM = kq
		gN = kr
		goto aV
	}
	m.Env.X_Py_Dealloc(m, kp)
	a = m.M
	ew = cA
	gM = kq
	gN = kr
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ew
	Kw = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = Kw
	Kx = *(*int32)(unsafe.Add(a, uint32(b)+324))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = Kx
	Ky = *(*int32)(unsafe.Add(a, uint32(b)+332))
	Kz = Fn5687(m, Ky, gN, gM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = Kz
	Fn5650(m, ew)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 0
	ks = *(*int32)(unsafe.Add(a, uint32(b)+328))
	tC = *(*int32)(unsafe.Add(a, uint32(ks)))
	if 1073741823 < tC {
		goto dk
	}
	tD = tC + -1
	*(*int32)(unsafe.Add(a, uint32(ks))) = tD
	if tD != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, ks)
	a = m.M
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	kt = *(*int32)(unsafe.Add(a, uint32(b)+324))
	tE = *(*int32)(unsafe.Add(a, uint32(kt)))
	if 1073741823 < tE {
		goto dl
	}
	tF = tE + -1
	*(*int32)(unsafe.Add(a, uint32(kt))) = tF
	if tF != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, kt)
	a = m.M
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 0
	ku = *(*int32)(unsafe.Add(a, uint32(b)+332))
	tG = *(*int32)(unsafe.Add(a, uint32(ku)))
	if 1073741823 < tG {
		goto dm
	}
	tH = tG + -1
	*(*int32)(unsafe.Add(a, uint32(ku))) = tH
	if tH != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, ku)
	a = m.M
dm:
	tI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = tI
	gO = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if gO == 0 {
		tJ = 0
		fb = tI
		fc = tJ
		fd = 940
		fe = tJ
		goto p
	}
	tK = *(*int32)(unsafe.Add(a, uint32(gO)))
	if 1073741823 < tK {
		goto dn
	}
	tL = tK + -1
	*(*int32)(unsafe.Add(a, uint32(gO))) = tL
	if tL != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, gO)
	a = m.M
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	goto db
hK:
	KD = m.Env.PyObject_GetAttr(m, c, tM)
	a = m.M
	b5 = KD
	goto hL
hO:
	kw = *(*int32)(unsafe.Add(a, uint32(b)+296))
	t2 = *(*int32)(unsafe.Add(a, uint32(kw)))
	if 1073741823 < t2 {
		goto do
	}
	t3 = t2 + -1
	*(*int32)(unsafe.Add(a, uint32(kw))) = t3
	if t3 != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, kw)
	a = m.M
do:
	t4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = t4
	gS = m.G5
	if t0 != 0 {
		goto ia
	}
	kx = 0
	P = kx
	Q = kx
	R = kx
	K = gS
	L = gS
aW:
	li = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = li
	vy = 970
	if li == 0 {
		goto bZ
	}
	M5 = m.G1
	M6 = *(*int32)(unsafe.Add(a, uint32(M5)+uint32(_consts[277])))
	vz = Fn5924(m, l1, M6, li)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = vz
	if vz == 0 {
		goto bZ
	}
	lj = *(*int32)(unsafe.Add(a, uint32(b)+332))
	vA = *(*int32)(unsafe.Add(a, uint32(lj)))
	if 1073741823 < vA {
		goto dp
	}
	vB = vA + -1
	*(*int32)(unsafe.Add(a, uint32(lj))) = vB
	if vB != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, lj)
	a = m.M
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = 0
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+324))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = g7
	vC = *(*int32)(unsafe.Add(a, uint32(g7)))
	if 1073741823 < vC {
		vD = g7
		goto ib
	}
	*(*int32)(unsafe.Add(a, uint32(g7))) = vC + 1
	M7 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	vD = M7
ib:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = vD
	vE = m.G1
	M8 = *(*int32)(unsafe.Add(a, uint32(vE)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = M8
	M9 = *(*int32)(unsafe.Add(a, uint32(vE)+uint32(_consts[242])))
	vF = 0
	Na = m.Env.PyObject_VectorcallMethod(m, M9, b+176, int32(-2147483646), vF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = Na
	Nb = *(*int32)(unsafe.Add(a, uint32(b)+328))
	Fn5650(m, Nb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = vF
	lk = *(*int32)(unsafe.Add(a, uint32(b)+324))
	vG = *(*int32)(unsafe.Add(a, uint32(lk)))
	if 1073741823 < vG {
		goto dq
	}
	vH = vG + -1
	*(*int32)(unsafe.Add(a, uint32(lk))) = vH
	if vH != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, lk)
	a = m.M
dq:
	ll = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = ll
	ab = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if ab == ll {
		e3 = P
		e4 = Q
		e5 = R
		e6 = K
		e7 = L
		e8 = vy
		e9 = ll
		goto q
	}
	vI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = vI
	Nc = m.G1
	vJ = *(*int32)(unsafe.Add(a, uint32(Nc)+uint32(_consts[279])))
	Nd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	vK = *(*int32)(unsafe.Add(a, uint32(Nd)+72))
	if vK == vI {
		goto ic
	}
	Ne = m.T0[vK].(func(*base.Module, int32, int32) int32)(m, l1, vJ)
	a = m.M
	aT = Ne
id:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = aT
	vL = 972
	if aT == 0 {
		A1 = vL
		goto b1
	}
	Ng = m.G18
	if aT == Ng {
		goto dr
	}
	Nh = m.G17
	if aT == Nh {
		goto dr
	}
	Ni = m.G5
	if aT != Ni {
		goto ie
	}
dr:
	Nj = m.G18
	g8 = aT
	vO = base.B2i32(aT != Nj)
ig:
	vP = *(*int32)(unsafe.Add(a, uint32(g8)))
	if 1073741823 < vP {
		goto ds
	}
	vQ = vP + -1
	*(*int32)(unsafe.Add(a, uint32(g8))) = vQ
	if vQ != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, g8)
	a = m.M
ds:
	lm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = lm
	if vO != 0 {
		goto ih
	}
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = l0
	vR = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < vR {
		goto ii
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = vR + 1
ii:
	vS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Nl = m.G16
	Nm = m.G1
	vT = *(*int32)(unsafe.Add(a, uint32(Nm)+uint32(_consts[280])))
	if vS == Nl {
		goto ij
	}
	Nn = m.G35
	if vS != Nn {
		goto ik
	}
ij:
	No = Fn5686(m, f, vT)
	a = m.M
	g9 = No
il:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = g9
	aU = 973
	if g9 == 0 {
		A1 = aU
		goto b1
	}
	Nq = *(*int32)(unsafe.Add(a, uint32(b)+324))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = Nq
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = g9
	vU = m.G1
	Nr = *(*int32)(unsafe.Add(a, uint32(vU)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = Nr
	eF = 0
	Ns = *(*int32)(unsafe.Add(a, uint32(vU)+uint32(_consts[281])))
	Nt = m.Env.PyObject_VectorcallMethod(m, Ns, b+176, int32(-2147483644), eF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = Nt
	Nu = *(*int32)(unsafe.Add(a, uint32(b)+324))
	Fn5650(m, Nu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = eF
	ln = *(*int32)(unsafe.Add(a, uint32(b)+328))
	vV = *(*int32)(unsafe.Add(a, uint32(ln)))
	if 1073741823 < vV {
		goto dt
	}
	vW = vV + -1
	*(*int32)(unsafe.Add(a, uint32(ln))) = vW
	if vW != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, ln)
	a = m.M
dt:
	vX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = vX
	aV = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if aV == vX {
		bN = eF
		bO = aU
		goto e
	}
	vY = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	Nv = m.G13
	if vY == Nv {
		goto im
	}
	Nw = m.G14
	if vY != Nw {
		goto in
	}
	vZ = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	if vZ != 2 {
		eG = vZ
		goto du
	}
	v0 = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	lo = *(*int32)(unsafe.Add(a, uint32(v0)))
	v1 = *(*int32)(unsafe.Add(a, uint32(lo)))
	if 1073741823 < v1 {
		v2 = v0
		goto io
	}
	*(*int32)(unsafe.Add(a, uint32(lo))) = v1 + 1
	Nx = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	v2 = Nx
io:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = lo
	lp = *(*int32)(unsafe.Add(a, uint32(v2)+4))
	v3 = *(*int32)(unsafe.Add(a, uint32(lp)))
	if 1073741823 < v3 {
		goto ip
	}
	*(*int32)(unsafe.Add(a, uint32(lp))) = v3 + 1
ip:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = lp
dv:
	lt = *(*int32)(unsafe.Add(a, uint32(b)+296))
	v9 = *(*int32)(unsafe.Add(a, uint32(lt)))
	if v9 <= 1073741823 {
		goto iq
	}
	eH = b + 296
C:
	ha = 0
	*(*int32)(unsafe.Add(a, uint32(eH))) = ha
	cB = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = ha
	aW = *(*int32)(unsafe.Add(a, uint32(b)+324))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = ha
	NO = m.G1
	ws = *(*int32)(unsafe.Add(a, uint32(NO)+uint32(_consts[282])))
	NP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	wt = *(*int32)(unsafe.Add(a, uint32(NP)+72))
	if wt == ha {
		goto ir
	}
	NQ = m.T0[wt].(func(*base.Module, int32, int32) int32)(m, l1, ws)
	a = m.M
	aX = NQ
is:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = aX
	eI = 974
	if aX == 0 {
		goto b3
	}
	NS = m.G18
	if aX == NS {
		goto dw
	}
	NT = m.G17
	if aX == NT {
		goto dw
	}
	NU = m.G5
	if aX != NU {
		goto it
	}
dw:
	NV = m.G18
	hb = aX
	ww = base.B2i32(aX != NV)
iu:
	wx = *(*int32)(unsafe.Add(a, uint32(hb)))
	if 1073741823 < wx {
		goto dx
	}
	wy = wx + -1
	*(*int32)(unsafe.Add(a, uint32(hb))) = wy
	if wy != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, hb)
	a = m.M
dx:
	wz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = wz
	if ww != 0 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = aW
	wA = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < wA {
		goto iv
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = wA + 1
iv:
	cC = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cC
	if cC == 0 {
		goto b3
	}
	NX = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = NX
	wB = m.G1
	NY = *(*int32)(unsafe.Add(a, uint32(wB)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = NY
	NZ = *(*int32)(unsafe.Add(a, uint32(wB)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cC
	lB = 0
	N0 = m.Env.PyObject_VectorcallMethod(m, NZ, b+176, int32(-2147483645), lB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = N0
	N1 = *(*int32)(unsafe.Add(a, uint32(b)+332))
	Fn5650(m, N1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = lB
	wC = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < wC {
		goto dy
	}
	wD = wC + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = wD
	if wD != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
dy:
	wE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = wE
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if eJ == wE {
		cg = eI
		ch = lB
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = eJ
	wF = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < wF {
		wG = eJ
		goto iw
	}
	*(*int32)(unsafe.Add(a, uint32(eJ))) = wF + 1
	N2 = *(*int32)(unsafe.Add(a, uint32(b)+324))
	wG = N2
iw:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = wG
	wH = m.G1
	N3 = *(*int32)(unsafe.Add(a, uint32(wH)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = N3
	lC = 0
	N4 = *(*int32)(unsafe.Add(a, uint32(wH)+uint32(_consts[242])))
	N5 = m.Env.PyObject_VectorcallMethod(m, N4, b+176, int32(-2147483646), lC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = N5
	N6 = *(*int32)(unsafe.Add(a, uint32(b)+324))
	Fn5650(m, N6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = lC
	lD = *(*int32)(unsafe.Add(a, uint32(b)+328))
	wI = *(*int32)(unsafe.Add(a, uint32(lD)))
	if 1073741823 < wI {
		goto dz
	}
	wJ = wI + -1
	*(*int32)(unsafe.Add(a, uint32(lD))) = wJ
	if wJ != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, lD)
	a = m.M
dz:
	wK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = wK
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if b9 == wK {
		cg = eI
		ch = lC
		goto i
	}
	N7 = m.G18
	if b9 == N7 {
		goto dA
	}
	N8 = m.G17
	if b9 == N8 {
		goto dA
	}
	N9 = m.G5
	if b9 != N9 {
		goto ix
	}
dA:
	Oa = m.G18
	hc = b9
	wN = base.B2i32(b9 != Oa)
iy:
	wO = *(*int32)(unsafe.Add(a, uint32(hc)))
	if 1073741823 < wO {
		goto dB
	}
	wP = wO + -1
	*(*int32)(unsafe.Add(a, uint32(hc))) = wP
	if wP != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, hc)
	a = m.M
dB:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cD
	if wN != 0 {
		goto aX
	}
	wQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = wQ
	Oc = m.G1
	Od = *(*int32)(unsafe.Add(a, uint32(Oc)+uint32(_consts[285])))
	wR = Fn5681(m, Od)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = wR
	wS = 980
	if wR == wQ {
		cg = wS
		ch = cD
		goto i
	}
	wT = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = wT
	if wT == 0 {
		e2 = cD
		goto r
	}
	Oe = m.G1
	Of = *(*int32)(unsafe.Add(a, uint32(Oe)+uint32(_consts[286])))
	bI = Fn5681(m, Of)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bI
	if bI == 0 {
		e2 = cD
		goto r
	}
	Og = m.G1
	wU = *(*int32)(unsafe.Add(a, uint32(Og)+uint32(_consts[287])))
	Oh = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	wV = *(*int32)(unsafe.Add(a, uint32(Oh)+72))
	if wV == 0 {
		goto iz
	}
	Oi = m.T0[wV].(func(*base.Module, int32, int32) int32)(m, bI, wU)
	a = m.M
	ay = Oi
iA:
	if ay == 0 {
		e2 = cD
		goto r
	}
	wW = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < wW {
		goto dC
	}
	wX = wW + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = wX
	if wX != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
dC:
	Ok = m.G1
	wY = *(*int32)(unsafe.Add(a, uint32(Ok)+uint32(_consts[282])))
	Ol = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	wZ = *(*int32)(unsafe.Add(a, uint32(Ol)+72))
	if wZ == 0 {
		goto iB
	}
	Om = m.T0[wZ].(func(*base.Module, int32, int32) int32)(m, l1, wY)
	a = m.M
	hd = Om
iC:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = hd
	if hd != 0 {
		goto iD
	}
	m3 = ay
	m4 = 981
	m5 = cD
	m6 = 0
	goto aG
ia:
	ky = 0
	KV = m.G5
	if h == KV {
		P = ky
		Q = ky
		R = ky
		K = gS
		L = gS
		goto aW
	}
	gT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = gT
	KW = m.G1
	KX = *(*int32)(unsafe.Add(a, uint32(KW)+uint32(_consts[288])))
	t5 = Fn5681(m, KX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = t5
	KY = m.G5
	kz = 954
	if t5 == gT {
		nd = KY
		ne = gT
		nf = kz
		goto aE
	}
	KZ = m.G1
	t6 = *(*int32)(unsafe.Add(a, uint32(KZ)+uint32(_consts[289])))
	K0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	t7 = *(*int32)(unsafe.Add(a, uint32(K0)+72))
	if t7 == 0 {
		goto iE
	}
	K1 = m.T0[t7].(func(*base.Module, int32, int32) int32)(m, h, t6)
	a = m.M
	kA = K1
iF:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = kA
	K3 = m.G5
	if kA == 0 {
		nd = K3
		ne = gT
		nf = kz
		goto aE
	}
	kB = *(*int32)(unsafe.Add(a, uint32(b)+332))
	K4 = *(*int32)(unsafe.Add(a, uint32(kB)+4))
	K5 = m.G12
	if K4 != K5 {
		gU = -2147483647
		gV = af
		goto aY
	}
	kC = *(*int32)(unsafe.Add(a, uint32(kB)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = kC
	kD = *(*int32)(unsafe.Add(a, uint32(kB)+8))
	t8 = *(*int32)(unsafe.Add(a, uint32(kC)))
	if 1073741823 < t8 {
		goto iG
	}
	*(*int32)(unsafe.Add(a, uint32(kC))) = t8 + 1
iG:
	t9 = *(*int32)(unsafe.Add(a, uint32(kD)))
	if 1073741823 < t9 {
		goto iH
	}
	*(*int32)(unsafe.Add(a, uint32(kD))) = t9 + 1
iH:
	kE = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = kD
	kF = 2
	kG = b + 176
	ua = *(*int32)(unsafe.Add(a, uint32(kE)))
	if 1073741823 < ua {
		gU = kF
		gV = kG
		goto aY
	}
	ub = ua + -1
	*(*int32)(unsafe.Add(a, uint32(kE))) = ub
	if ub != 0 {
		gU = kF
		gV = kG
		goto aY
	}
	m.Env.X_Py_Dealloc(m, kE)
	a = m.M
	gU = kF
	gV = kG
aY:
	K6 = *(*int32)(unsafe.Add(a, uint32(b)+324))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = K6
	K7 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = K7
	K8 = *(*int32)(unsafe.Add(a, uint32(b)+332))
	K9 = Fn5687(m, K8, gV, gU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = K9
	La = *(*int32)(unsafe.Add(a, uint32(b)+324))
	Fn5650(m, La)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 0
	kH = *(*int32)(unsafe.Add(a, uint32(b)+328))
	uc = *(*int32)(unsafe.Add(a, uint32(kH)))
	if 1073741823 < uc {
		goto dD
	}
	ud = uc + -1
	*(*int32)(unsafe.Add(a, uint32(kH))) = ud
	if ud != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, kH)
	a = m.M
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	kI = *(*int32)(unsafe.Add(a, uint32(b)+332))
	ue = *(*int32)(unsafe.Add(a, uint32(kI)))
	if 1073741823 < ue {
		goto dE
	}
	uf = ue + -1
	*(*int32)(unsafe.Add(a, uint32(kI))) = uf
	if uf != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, kI)
	a = m.M
dE:
	ug = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = ug
	ex = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Lb = m.G5
	if ex != 0 {
		goto iI
	}
	ey = 0
	BA = ey
	BB = ey
	BC = ug
	nh = Lb
	BD = ey
	BE = kz
	BF = ey
	BG = ey
	goto bU
iE:
	K2 = m.Env.PyObject_GetAttr(m, h, t6)
	a = m.M
	kA = K2
	goto iF
iI:
	gW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = gW
	Lc = m.G16
	if ex == Lc {
		goto iJ
	}
	uh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = uh
	Ld = m.G1
	Le = *(*int32)(unsafe.Add(a, uint32(Ld)+uint32(_consts[290])))
	ez = Fn5681(m, Le)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = ez
	Lf = m.G5
	kJ = 956
	if ez == uh {
		ci = ex
		cj = Lf
		ck = kJ
		cl = gW
		goto h
	}
	Lg = *(*int32)(unsafe.Add(a, uint32(ez)+4))
	Lh = m.G12
	if Lg != Lh {
		gX = -2147483647
		gY = af
		goto aZ
	}
	kK = *(*int32)(unsafe.Add(a, uint32(ez)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = kK
	kL = *(*int32)(unsafe.Add(a, uint32(ez)+8))
	ui = *(*int32)(unsafe.Add(a, uint32(kK)))
	if 1073741823 < ui {
		goto iK
	}
	*(*int32)(unsafe.Add(a, uint32(kK))) = ui + 1
iK:
	uj = *(*int32)(unsafe.Add(a, uint32(kL)))
	if 1073741823 < uj {
		goto iL
	}
	*(*int32)(unsafe.Add(a, uint32(kL))) = uj + 1
iL:
	kM = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = kL
	kN = 2
	kO = b + 176
	uk = *(*int32)(unsafe.Add(a, uint32(kM)))
	if 1073741823 < uk {
		gX = kN
		gY = kO
		goto aZ
	}
	ul = uk + -1
	*(*int32)(unsafe.Add(a, uint32(kM))) = ul
	if ul != 0 {
		gX = kN
		gY = kO
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, kM)
	a = m.M
	gX = kN
	gY = kO
aZ:
	Li = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = Li
	Lj = m.G1
	Lk = *(*int32)(unsafe.Add(a, uint32(Lj)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = Lk
	Ll = *(*int32)(unsafe.Add(a, uint32(b)+328))
	Lm = Fn5687(m, Ll, gY, gX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = Lm
	Ln = *(*int32)(unsafe.Add(a, uint32(b)+332))
	Fn5650(m, Ln)
	a = m.M
	um = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = um
	kP = *(*int32)(unsafe.Add(a, uint32(b)+328))
	un = *(*int32)(unsafe.Add(a, uint32(kP)))
	if 1073741823 < un {
		goto dF
	}
	uo = un + -1
	*(*int32)(unsafe.Add(a, uint32(kP))) = uo
	if uo != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, kP)
	a = m.M
dF:
	up = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = up
	uq = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Lo = m.G5
	if uq == up {
		Bi = ex
		Bj = Lo
		Bk = um
		Bl = kJ
		goto bX
	}
	gZ = 0
	Fn5735(m, uq, gZ, gZ, gZ)
	a = m.M
	kQ = *(*int32)(unsafe.Add(a, uint32(b)+296))
	ur = *(*int32)(unsafe.Add(a, uint32(kQ)))
	if 1073741823 < ur {
		goto dG
	}
	us = ur + -1
	*(*int32)(unsafe.Add(a, uint32(kQ))) = us
	if us != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, kQ)
	a = m.M
dG:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	Lp = m.G5
	ci = ex
	cj = Lp
	ck = kJ
	cl = gZ
	goto h
iJ:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = l0
	ut = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ut {
		goto iM
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ut + 1
iM:
	Lq = m.G1
	uu = *(*int32)(unsafe.Add(a, uint32(Lq)+uint32(_consts[289])))
	Lr = *(*int32)(unsafe.Add(a, uint32(h)+4))
	uv = *(*int32)(unsafe.Add(a, uint32(Lr)+72))
	if uv == 0 {
		goto iN
	}
	Ls = m.T0[uv].(func(*base.Module, int32, int32) int32)(m, h, uu)
	a = m.M
	g0 = Ls
iO:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = g0
	Lu = m.G5
	Lv = m.G16
	if g0 != 0 {
		goto iP
	}
	ci = Lv
	cj = Lu
	ck = 962
	cl = gW
	goto h
iN:
	Lt = m.Env.PyObject_GetAttr(m, h, uu)
	a = m.M
	g0 = Lt
	goto iO
iP:
	Lw = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = Lw
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = g0
	Lx = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = Lx
	Ly = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(Ly)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = eA
	if eA == 0 {
		goto iQ
	}
	uw = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < uw {
		ux = eA
		goto iR
	}
	*(*int32)(unsafe.Add(a, uint32(eA))) = uw + 1
	Lz = *(*int32)(unsafe.Add(a, uint32(b)+324))
	ux = Lz
iR:
	LA = m.G1
	LB = *(*int32)(unsafe.Add(a, uint32(LA)+uint32(_consts[293])))
	LC = m.Env.PyObject_VectorcallMethod(m, LB, b+176, int32(-2147483646), ux)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = LC
	LD = *(*int32)(unsafe.Add(a, uint32(b)+328))
	Fn5650(m, LD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	kR = *(*int32)(unsafe.Add(a, uint32(b)+332))
	uy = *(*int32)(unsafe.Add(a, uint32(kR)))
	if 1073741823 < uy {
		goto dH
	}
	uz = uy + -1
	*(*int32)(unsafe.Add(a, uint32(kR))) = uz
	if uz != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, kR)
	a = m.M
dH:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = 0
	kS = *(*int32)(unsafe.Add(a, uint32(b)+324))
	uA = *(*int32)(unsafe.Add(a, uint32(kS)))
	if 1073741823 < uA {
		goto dI
	}
	uB = uA + -1
	*(*int32)(unsafe.Add(a, uint32(kS))) = uB
	if uB != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, kS)
	a = m.M
dI:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 0
	aS = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if aS != 0 {
		goto iS
	}
iQ:
	LE = m.G5
	LF = m.G16
	ci = LF
	cj = LE
	ck = 961
	cl = gW
	goto h
iS:
	uC = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	LG = m.G13
	if uC == LG {
		goto iT
	}
	LH = m.G14
	if uC != LH {
		goto iU
	}
	uD = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	if uD != 2 {
		eB = uD
		goto dJ
	}
	uE = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	kT = *(*int32)(unsafe.Add(a, uint32(uE)))
	uF = *(*int32)(unsafe.Add(a, uint32(kT)))
	if 1073741823 < uF {
		uG = uE
		goto iV
	}
	*(*int32)(unsafe.Add(a, uint32(kT))) = uF + 1
	LI = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	uG = LI
iV:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = kT
	kU = *(*int32)(unsafe.Add(a, uint32(uG)+4))
	uH = *(*int32)(unsafe.Add(a, uint32(kU)))
	if 1073741823 < uH {
		goto iW
	}
	*(*int32)(unsafe.Add(a, uint32(kU))) = uH + 1
iW:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = kU
dK:
	kY = *(*int32)(unsafe.Add(a, uint32(b)+296))
	uO = *(*int32)(unsafe.Add(a, uint32(kY)))
	if uO <= 1073741823 {
		goto iX
	}
	eD = b + 296
D:
	g2 = 0
	*(*int32)(unsafe.Add(a, uint32(eD))) = g2
	aw = *(*int32)(unsafe.Add(a, uint32(b)+324))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = g2
	Mk = m.G27
	Ml = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if aw == Mk {
		bH = Ml
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = l0
	u8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < u8 {
		goto iY
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = u8 + 1
iY:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = l0
	k6 = 0
	Mm = m.G1
	Mn = *(*int32)(unsafe.Add(a, uint32(Mm)+uint32(_consts[294])))
	Mo = m.Env.PyObject_VectorcallMethod(m, Mn, b+176, int32(-2147483646), k6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = Mo
	Mp = *(*int32)(unsafe.Add(a, uint32(b)+332))
	Fn5650(m, Mp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = k6
	u9 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	va = m.G5
	Mq = m.G16
	if u9 != 0 {
		goto iZ
	}
	b6 = 0
	j = b6
	k = b6
	l = b6
	n = b6
	o = b6
	p = ax
	q = aw
	r = Mq
	s = va
	t = va
	u = D
	v = i
	w = c
	x = h
	y = f
	z = g
	F = k6
	G = 966
	H = b6
	I = b6
	A = e
	goto a
dM:
	m.Env.X_Py_Dealloc(m, u7)
	a = m.M
	eD = u6
	goto D
iX:
	u4 = uO + -1
	*(*int32)(unsafe.Add(a, uint32(kY))) = u4
	u5 = b + 296
	if u4 != 0 {
		eD = u5
		goto D
	}
	u6 = u5
	u7 = kY
	goto dM
iU:
	uP = m.Env.PyObject_GetIter(m, aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = uP
	LW = m.G5
	LX = m.G16
	g1 = 961
	if uP != 0 {
		goto i0
	}
	uQ = 0
	hS = LX
	hT = LW
	hU = uQ
	hV = g1
	hW = uQ
	goto z
i1:
	kW = *(*int32)(unsafe.Add(a, uint32(aS)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = kW
	uM = *(*int32)(unsafe.Add(a, uint32(kW)))
	if 1073741823 < uM {
		goto i2
	}
	*(*int32)(unsafe.Add(a, uint32(kW))) = uM + 1
i2:
	kX = *(*int32)(unsafe.Add(a, uint32(aS)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = kX
	uN = *(*int32)(unsafe.Add(a, uint32(kX)))
	if 1073741823 < uN {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(kX))) = uN + 1
	goto dK
dJ:
	if eB < 3 {
		goto i3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	LJ = m.G1
	LK = m.G9
	LL = *(*int32)(unsafe.Add(a, uint32(LK)))
	LM = m.Env.PyErr_Format(m, LL, LJ+124945, b+80)
	a = m.M
	LN = m.G5
	LO = m.G16
	ci = LO
	cj = LN
	ck = 961
	cl = 0
	goto h
iT:
	uI = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	if uI == 2 {
		goto i1
	}
	eB = uI
	goto dJ
i3:
	kV = 0
	LP = m.G5
	LQ = m.G16
	uJ = 961
	if eB < kV {
		ci = LQ
		cj = LP
		ck = uJ
		cl = kV
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eB
	uK = m.G1
	if eB == 1 {
		goto i4
	}
	uL = 27635
i5:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = uK + uL
	LR = m.G9
	LS = *(*int32)(unsafe.Add(a, uint32(LR)))
	LT = m.Env.PyErr_Format(m, LS, uK+53039, b+96)
	a = m.M
	LU = m.G5
	LV = m.G16
	ci = LV
	cj = LU
	ck = uJ
	cl = kV
	goto h
i4:
	uL = 125320
	goto i5
i0:
	kZ = *(*int32)(unsafe.Add(a, uint32(b)+296))
	uR = *(*int32)(unsafe.Add(a, uint32(kZ)))
	if 1073741823 < uR {
		goto dN
	}
	uS = uR + -1
	*(*int32)(unsafe.Add(a, uint32(kZ))) = uS
	if uS != 0 {
		goto dN
	}
	m.Env.X_Py_Dealloc(m, kZ)
	a = m.M
dN:
	k0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = k0
	uT = *(*int32)(unsafe.Add(a, uint32(b)+328))
	LY = *(*int32)(unsafe.Add(a, uint32(uT)+4))
	k1 = *(*int32)(unsafe.Add(a, uint32(LY)+112))
	k2 = m.T0[k1].(func(*base.Module, int32) int32)(m, uT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = k2
	if k2 == k0 {
		uV = k0
		goto i6
	}
	LZ = *(*int32)(unsafe.Add(a, uint32(b)+328))
	uU = m.T0[k1].(func(*base.Module, int32) int32)(m, LZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = uU
	if uU != 0 {
		goto i7
	}
	uV = 1
i6:
	k3 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	uW = *(*int32)(unsafe.Add(a, uint32(k3)))
	if 1073741823 < uW {
		goto dO
	}
	uX = uW + -1
	*(*int32)(unsafe.Add(a, uint32(k3))) = uX
	if uX != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, k3)
	a = m.M
dO:
	k4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = k4
	L0 = m.G5
	L7 = m.G16
	L9 = Fn5919(m)
	a = m.M
	if L9 != 0 {
		Bi = L7
		Bj = L0
		Bk = k4
		Bl = g1
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = uV
	uY = m.G1
	if k2 != 0 {
		goto i8
	}
	uZ = 27635
i9:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = uY + uZ
	Ma = m.G9
	Mb = *(*int32)(unsafe.Add(a, uint32(Ma)))
	Mc = m.Env.PyErr_Format(m, Mb, uY+53039, b+112)
	a = m.M
	Md = m.G5
	Me = m.G16
	hS = Me
	hT = Md
	hU = k4
	hV = g1
	hW = 0
	goto z
i7:
	u0 = 0
	Mf = *(*int32)(unsafe.Add(a, uint32(b)+328))
	Mg = m.T0[k1].(func(*base.Module, int32) int32)(m, Mf)
	a = m.M
	Mh = Fn5922(m, Mg, 2)
	a = m.M
	Mi = m.G5
	Mj = m.G16
	if u0 <= Mh {
		goto ja
	}
	eC = 0
	Bm = eC
	Bn = eC
	Bo = u0
	Bp = Mj
	nc = Mi
	Bq = eC
	Br = g1
	Bs = eC
	Bt = eC
	goto bW
i8:
	uZ = 125320
	goto i9
ja:
	k5 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	u1 = *(*int32)(unsafe.Add(a, uint32(k5)))
	if !(u1 <= 1073741823) {
		eD = b + 328
		goto D
	}
	u2 = u1 + -1
	*(*int32)(unsafe.Add(a, uint32(k5))) = u2
	u3 = b + 328
	if u2 == 0 {
		u6 = u3
		u7 = k5
		goto dM
	}
	eD = u3
	goto D
dL:
	vd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = vd
	Mu = m.G1
	Mv = *(*int32)(unsafe.Add(a, uint32(Mu)+uint32(_consts[295])))
	eE = Fn5681(m, Mv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = eE
	Mw = m.G5
	Mx = m.G16
	g3 = 967
	if eE == vd {
		e3 = ax
		e4 = aw
		e5 = Mx
		e6 = bH
		e7 = Mw
		e8 = g3
		e9 = g2
		goto q
	}
	My = m.G1
	ve = *(*int32)(unsafe.Add(a, uint32(My)+uint32(_consts[296])))
	Mz = *(*int32)(unsafe.Add(a, uint32(eE)+4))
	vf = *(*int32)(unsafe.Add(a, uint32(Mz)+72))
	if vf == 0 {
		goto jb
	}
	MA = m.T0[vf].(func(*base.Module, int32, int32) int32)(m, eE, ve)
	a = m.M
	k7 = MA
jc:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = k7
	MC = m.G5
	MD = m.G16
	if k7 == 0 {
		e3 = ax
		e4 = aw
		e5 = MD
		e6 = bH
		e7 = MC
		e8 = g3
		e9 = g2
		goto q
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(b)+324))
	vg = *(*int32)(unsafe.Add(a, uint32(k8)))
	if 1073741823 < vg {
		goto dP
	}
	vh = vg + -1
	*(*int32)(unsafe.Add(a, uint32(k8))) = vh
	if vh != 0 {
		goto dP
	}
	m.Env.X_Py_Dealloc(m, k8)
	a = m.M
dP:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 0
	k9 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	ME = *(*int32)(unsafe.Add(a, uint32(k9)+4))
	MF = m.G12
	if ME != MF {
		g4 = -2147483647
		g5 = af
		goto a0
	}
	la = *(*int32)(unsafe.Add(a, uint32(k9)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = la
	lb = *(*int32)(unsafe.Add(a, uint32(k9)+8))
	vi = *(*int32)(unsafe.Add(a, uint32(la)))
	if 1073741823 < vi {
		goto jd
	}
	*(*int32)(unsafe.Add(a, uint32(la))) = vi + 1
jd:
	vj = *(*int32)(unsafe.Add(a, uint32(lb)))
	if 1073741823 < vj {
		goto je
	}
	*(*int32)(unsafe.Add(a, uint32(lb))) = vj + 1
je:
	lc = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = lb
	ld = 2
	le = b + 176
	vk = *(*int32)(unsafe.Add(a, uint32(lc)))
	if 1073741823 < vk {
		g4 = ld
		g5 = le
		goto a0
	}
	vl = vk + -1
	*(*int32)(unsafe.Add(a, uint32(lc))) = vl
	if vl != 0 {
		g4 = ld
		g5 = le
		goto a0
	}
	m.Env.X_Py_Dealloc(m, lc)
	a = m.M
	g4 = ld
	g5 = le
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ax
	MG = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = MG
	MH = *(*int32)(unsafe.Add(a, uint32(b)+328))
	MI = Fn5687(m, MH, g5, g4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = MI
	MJ = *(*int32)(unsafe.Add(a, uint32(b)+332))
	Fn5650(m, MJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = 0
	lf = *(*int32)(unsafe.Add(a, uint32(b)+328))
	vm = *(*int32)(unsafe.Add(a, uint32(lf)))
	if 1073741823 < vm {
		goto dQ
	}
	vn = vm + -1
	*(*int32)(unsafe.Add(a, uint32(lf))) = vn
	if vn != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, lf)
	a = m.M
dQ:
	lg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = lg
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	MK = m.G5
	ML = m.G16
	if b7 == lg {
		e3 = ax
		e4 = aw
		e5 = ML
		e6 = bH
		e7 = MK
		e8 = g3
		e9 = lg
		goto q
	}
	MM = m.G18
	if b7 == MM {
		goto dR
	}
	MN = m.G17
	if b7 == MN {
		goto dR
	}
	MO = m.G5
	if b7 != MO {
		goto jf
	}
dR:
	MP = m.G18
	g6 = b7
	vq = base.B2i32(b7 != MP)
jg:
	vr = *(*int32)(unsafe.Add(a, uint32(g6)))
	if 1073741823 < vr {
		goto dS
	}
	vs = vr + -1
	*(*int32)(unsafe.Add(a, uint32(g6))) = vs
	if vs != 0 {
		goto dS
	}
	m.Env.X_Py_Dealloc(m, g6)
	a = m.M
dS:
	vt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = vt
	MT = m.G5
	MU = m.G16
	if vq == vt {
		P = ax
		Q = aw
		R = MU
		K = bH
		L = MT
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = l0
	vu = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < vu {
		goto jh
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = vu + 1
jh:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = l0
	lh = 0
	MV = m.G1
	MW = *(*int32)(unsafe.Add(a, uint32(MV)+uint32(_consts[294])))
	MX = m.Env.PyObject_VectorcallMethod(m, MW, b+176, int32(-2147483646), lh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = MX
	MY = *(*int32)(unsafe.Add(a, uint32(b)+328))
	Fn5650(m, MY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = lh
	vv = *(*int32)(unsafe.Add(a, uint32(b)+296))
	MZ = m.G5
	M0 = m.G16
	if vv != 0 {
		goto ji
	}
	b8 = 0
	j = b8
	k = b8
	l = b8
	n = b8
	o = b8
	p = ax
	q = aw
	r = M0
	s = bH
	t = MZ
	u = D
	v = i
	w = c
	x = h
	y = f
	z = g
	F = lh
	G = 968
	H = b8
	I = b8
	A = e
	goto a
iZ:
	Mr = m.G5
	vb = *(*int32)(unsafe.Add(a, uint32(Mr)))
	if 1073741823 < vb {
		goto dT
	}
	Ms = m.G5
	vc = vb + -1
	*(*int32)(unsafe.Add(a, uint32(Ms))) = vc
	if vc != 0 {
		goto dT
	}
	Mt = m.G5
	m.Env.X_Py_Dealloc(m, Mt)
	a = m.M
dT:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	bH = u9
	goto dL
jb:
	MB = m.Env.PyObject_GetAttr(m, eE, ve)
	a = m.M
	k7 = MB
	goto jc
jf:
	vo = 0
	vp = m.Env.PyObject_IsTrue(m, b7)
	a = m.M
	MQ = m.G5
	MR = m.G16
	if vp < vo {
		e3 = ax
		e4 = aw
		e5 = MR
		e6 = bH
		e7 = MQ
		e8 = g3
		e9 = vo
		goto q
	}
	MS = *(*int32)(unsafe.Add(a, uint32(b)+296))
	g6 = MS
	vq = base.B2i32(vp == 0)
	goto jg
ji:
	M1 = m.G5
	vw = *(*int32)(unsafe.Add(a, uint32(M1)))
	if 1073741823 < vw {
		goto dU
	}
	M2 = m.G5
	vx = vw + -1
	*(*int32)(unsafe.Add(a, uint32(M2))) = vx
	if vx != 0 {
		goto dU
	}
	M3 = m.G5
	m.Env.X_Py_Dealloc(m, M3)
	a = m.M
dU:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	M4 = m.G16
	P = ax
	Q = aw
	R = M4
	K = bH
	L = vv
	goto aW
ic:
	Nf = m.Env.PyObject_GetAttr(m, l1, vJ)
	a = m.M
	aT = Nf
	goto id
dV:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = l0
	zD = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < zD {
		goto jj
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = zD + 1
jj:
	QF = m.G1
	zE = *(*int32)(unsafe.Add(a, uint32(QF)+uint32(_consts[297])))
	QG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	zF = *(*int32)(unsafe.Add(a, uint32(QG)+72))
	if zF == 0 {
		goto jk
	}
	QH = m.T0[zF].(func(*base.Module, int32, int32) int32)(m, c, zE)
	a = m.M
	a1 = QH
jl:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = a1
	zG = 1021
	if a1 != 0 {
		goto jm
	}
	mK = 0
	j = bK
	k = a0
	l = bL
	n = bM
	o = ab
	p = P
	q = Q
	r = R
	s = K
	t = L
	u = D
	v = i
	w = c
	x = h
	y = f
	z = g
	F = mK
	G = zG
	H = mK
	I = mK
	A = e
	goto a
jn:
	O9 = m.G1
	x4 = *(*int32)(unsafe.Add(a, uint32(O9)+uint32(_consts[298])))
	Pa = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	x5 = *(*int32)(unsafe.Add(a, uint32(Pa)+72))
	if x5 == 0 {
		goto jo
	}
	Pb = m.T0[x5].(func(*base.Module, int32, int32) int32)(m, bJ, x4)
	a = m.M
	l8 = Pb
jp:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = l8
	if l8 != 0 {
		goto jq
	}
	a2 = bJ
	a3 = x2
	a4 = lm
	a5 = 0
	goto d
a1:
	x3 = 0
	a2 = x3
	a3 = l6
	a4 = l7
	a5 = x3
	goto d
ie:
	vM = 0
	vN = m.Env.PyObject_IsTrue(m, aT)
	a = m.M
	if vN < vM {
		l6 = vL
		l7 = vM
		goto a1
	}
	Nk = *(*int32)(unsafe.Add(a, uint32(b)+296))
	g8 = Nk
	vO = base.B2i32(vN == 0)
	goto ig
ih:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 0
	x2 = 997
	O7 = m.G1
	O8 = *(*int32)(unsafe.Add(a, uint32(O7)+uint32(_consts[299])))
	bJ = Fn5681(m, O8)
	a = m.M
	if bJ != 0 {
		goto jn
	}
	l6 = x2
	l7 = lm
	goto a1
ik:
	Np = m.Env.PyObject_GetItem(m, f, vT)
	a = m.M
	g9 = Np
	goto il
dW:
	m.Env.X_Py_Dealloc(m, wr)
	a = m.M
	eH = wq
	goto C
iq:
	wo = v9 + -1
	*(*int32)(unsafe.Add(a, uint32(lt))) = wo
	wp = b + 296
	if wo != 0 {
		eH = wp
		goto C
	}
	wq = wp
	wr = lt
	goto dW
in:
	wa = m.Env.PyObject_GetIter(m, aV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = wa
	if wa == 0 {
		bN = eF
		bO = aU
		goto e
	}
	lu = *(*int32)(unsafe.Add(a, uint32(b)+296))
	wb = *(*int32)(unsafe.Add(a, uint32(lu)))
	if 1073741823 < wb {
		goto dX
	}
	wc = wb + -1
	*(*int32)(unsafe.Add(a, uint32(lu))) = wc
	if wc != 0 {
		goto dX
	}
	m.Env.X_Py_Dealloc(m, lu)
	a = m.M
dX:
	lv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = lv
	wd = *(*int32)(unsafe.Add(a, uint32(b)+332))
	NF = *(*int32)(unsafe.Add(a, uint32(wd)+4))
	lw = *(*int32)(unsafe.Add(a, uint32(NF)+112))
	lx = m.T0[lw].(func(*base.Module, int32) int32)(m, wd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = lx
	if lx == lv {
		wf = lv
		goto jr
	}
	NG = *(*int32)(unsafe.Add(a, uint32(b)+332))
	we = m.T0[lw].(func(*base.Module, int32) int32)(m, NG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = we
	if we != 0 {
		goto js
	}
	wf = 1
jr:
	ly = *(*int32)(unsafe.Add(a, uint32(b)+332))
	wg = *(*int32)(unsafe.Add(a, uint32(ly)))
	if 1073741823 < wg {
		goto dY
	}
	wh = wg + -1
	*(*int32)(unsafe.Add(a, uint32(ly))) = wh
	if wh != 0 {
		goto dY
	}
	m.Env.X_Py_Dealloc(m, ly)
	a = m.M
dY:
	lz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = lz
	NH = Fn5919(m)
	a = m.M
	if NH != 0 {
		bN = lz
		bO = aU
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = wf
	wi = m.G1
	if lx != 0 {
		goto jt
	}
	wj = 27635
ju:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = wi + wj
	NI = m.G9
	NJ = *(*int32)(unsafe.Add(a, uint32(NI)))
	NK = m.Env.PyErr_Format(m, NJ, wi+53039, b+64)
	a = m.M
	bN = lz
	bO = aU
	goto e
jv:
	lr = *(*int32)(unsafe.Add(a, uint32(aV)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = lr
	v7 = *(*int32)(unsafe.Add(a, uint32(lr)))
	if 1073741823 < v7 {
		goto jw
	}
	*(*int32)(unsafe.Add(a, uint32(lr))) = v7 + 1
jw:
	ls = *(*int32)(unsafe.Add(a, uint32(aV)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = ls
	v8 = *(*int32)(unsafe.Add(a, uint32(ls)))
	if 1073741823 < v8 {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(ls))) = v8 + 1
	goto dv
du:
	if eG < 3 {
		goto jx
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	Ny = m.G1
	Nz = m.G9
	NA = *(*int32)(unsafe.Add(a, uint32(Nz)))
	NB = m.Env.PyErr_Format(m, NA, Ny+124945, b+32)
	a = m.M
	bN = eF
	bO = aU
	goto e
im:
	v4 = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	if v4 == 2 {
		goto jv
	}
	eG = v4
	goto du
jx:
	lq = 0
	if eG < lq {
		bN = lq
		bO = aU
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eG
	v5 = m.G1
	if eG == 1 {
		goto jy
	}
	v6 = 27635
jz:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v5 + v6
	NC = m.G9
	ND = *(*int32)(unsafe.Add(a, uint32(NC)))
	NE = m.Env.PyErr_Format(m, ND, v5+53039, b+48)
	a = m.M
	bN = lq
	bO = aU
	goto e
jy:
	v6 = 125320
	goto jz
js:
	wk = 0
	NL = *(*int32)(unsafe.Add(a, uint32(b)+332))
	NM = m.T0[lw].(func(*base.Module, int32) int32)(m, NL)
	a = m.M
	NN = Fn5922(m, NM, 2)
	a = m.M
	if NN < wk {
		l6 = aU
		l7 = wk
		goto a1
	}
	lA = *(*int32)(unsafe.Add(a, uint32(b)+332))
	wl = *(*int32)(unsafe.Add(a, uint32(lA)))
	if wl <= 1073741823 {
		goto jA
	}
	eH = b + 332
	goto C
jt:
	wj = 125320
	goto ju
jA:
	wm = wl + -1
	*(*int32)(unsafe.Add(a, uint32(lA))) = wm
	wn = b + 332
	if wm == 0 {
		wq = wn
		wr = lA
		goto dW
	}
	eH = wn
	goto C
ir:
	NR = m.Env.PyObject_GetAttr(m, l1, ws)
	a = m.M
	aX = NR
	goto is
it:
	wu = 0
	wv = m.Env.PyObject_IsTrue(m, aX)
	a = m.M
	if wv < wu {
		cg = eI
		ch = wu
		goto i
	}
	NW = *(*int32)(unsafe.Add(a, uint32(b)+296))
	hb = NW
	ww = base.B2i32(wv == 0)
	goto iu
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 0
	OC = m.G1
	OD = *(*int32)(unsafe.Add(a, uint32(OC)+uint32(_consts[300])))
	eN = Fn5681(m, OD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = eN
	xu = 984
	if eN != 0 {
		goto jB
	}
	hh = 0
	j = hh
	k = wz
	l = aW
	n = cB
	o = ab
	p = P
	q = Q
	r = R
	s = K
	t = L
	u = D
	v = i
	w = c
	x = h
	y = f
	z = g
	F = hh
	G = xu
	H = hh
	I = hh
	A = e
	goto a
ix:
	wL = 0
	wM = m.Env.PyObject_IsTrue(m, b9)
	a = m.M
	if wM < wL {
		cg = eI
		ch = wL
		goto i
	}
	Ob = *(*int32)(unsafe.Add(a, uint32(b)+296))
	hc = Ob
	wN = base.B2i32(wM == 0)
	goto iy
iz:
	Oj = m.Env.PyObject_GetAttr(m, bI, wU)
	a = m.M
	ay = Oj
	goto iA
iB:
	On = m.Env.PyObject_GetAttr(m, l1, wY)
	a = m.M
	hd = On
	goto iC
iD:
	Oo = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	Op = m.G12
	if Oo == Op {
		goto jC
	}
	eK = ay
	lG = 0
	w4 = af
	w5 = -2147483647
jD:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = hd
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = lG
	Oq = Fn5687(m, eK, w4, w5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = Oq
	Fn5650(m, lG)
	a = m.M
	lH = *(*int32)(unsafe.Add(a, uint32(b)+244))
	w6 = *(*int32)(unsafe.Add(a, uint32(lH)))
	if 1073741823 < w6 {
		goto dZ
	}
	w7 = w6 + -1
	*(*int32)(unsafe.Add(a, uint32(lH))) = w7
	if w7 != 0 {
		goto dZ
	}
	m.Env.X_Py_Dealloc(m, lH)
	a = m.M
dZ:
	w8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = w8
	w9 = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < w9 {
		goto d0
	}
	xa = w9 + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = xa
	if xa != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
d0:
	xb = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if xb == 0 {
		e2 = w8
		goto r
	}
	Or = m.G1
	xc = 0
	eL = *(*int32)(unsafe.Add(a, uint32(b)+276))
	Os = *(*int32)(unsafe.Add(a, uint32(Or)+uint32(_consts[284])))
	Ot = m.Env.PyDict_SetItem(m, eL, Os, xb)
	a = m.M
	if Ot < xc {
		e2 = xc
		goto r
	}
	lI = *(*int32)(unsafe.Add(a, uint32(b)+332))
	xd = *(*int32)(unsafe.Add(a, uint32(lI)))
	if 1073741823 < xd {
		goto d1
	}
	xe = xd + -1
	*(*int32)(unsafe.Add(a, uint32(lI))) = xe
	if xe != 0 {
		goto d1
	}
	m.Env.X_Py_Dealloc(m, lI)
	a = m.M
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = 0
	lJ = *(*int32)(unsafe.Add(a, uint32(b)+324))
	Ou = *(*int32)(unsafe.Add(a, uint32(lJ)+4))
	Ov = m.G12
	if Ou != Ov {
		he = -2147483647
		hf = af
		goto a2
	}
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = lK
	lL = *(*int32)(unsafe.Add(a, uint32(lJ)+8))
	xf = *(*int32)(unsafe.Add(a, uint32(lK)))
	if 1073741823 < xf {
		goto jE
	}
	*(*int32)(unsafe.Add(a, uint32(lK))) = xf + 1
jE:
	xg = *(*int32)(unsafe.Add(a, uint32(lL)))
	if 1073741823 < xg {
		goto jF
	}
	*(*int32)(unsafe.Add(a, uint32(lL))) = xg + 1
jF:
	lM = *(*int32)(unsafe.Add(a, uint32(b)+324))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = lL
	lN = 2
	lO = b + 176
	xh = *(*int32)(unsafe.Add(a, uint32(lM)))
	if 1073741823 < xh {
		he = lN
		hf = lO
		goto a2
	}
	xi = xh + -1
	*(*int32)(unsafe.Add(a, uint32(lM))) = xi
	if xi != 0 {
		he = lN
		hf = lO
		goto a2
	}
	m.Env.X_Py_Dealloc(m, lM)
	a = m.M
	he = lN
	hf = lO
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eL
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aW
	Ow = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = Ow
	Ox = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(Ox)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = eM
	if eM == 0 {
		goto jG
	}
	xj = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < xj {
		xk = eM
		goto jH
	}
	*(*int32)(unsafe.Add(a, uint32(eM))) = xj + 1
	Oy = *(*int32)(unsafe.Add(a, uint32(b)+332))
	xk = Oy
jH:
	Oz = *(*int32)(unsafe.Add(a, uint32(b)+324))
	OA = m.Env.PyObject_Vectorcall(m, Oz, hf, he, xk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = OA
	OB = *(*int32)(unsafe.Add(a, uint32(b)+328))
	Fn5650(m, OB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	xl = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < xl {
		goto d2
	}
	xm = xl + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = xm
	if xm != 0 {
		goto d2
	}
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
d2:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 0
	lP = *(*int32)(unsafe.Add(a, uint32(b)+332))
	xn = *(*int32)(unsafe.Add(a, uint32(lP)))
	if 1073741823 < xn {
		goto d3
	}
	xo = xn + -1
	*(*int32)(unsafe.Add(a, uint32(lP))) = xo
	if xo != 0 {
		goto d3
	}
	m.Env.X_Py_Dealloc(m, lP)
	a = m.M
d3:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = 0
	lQ = *(*int32)(unsafe.Add(a, uint32(b)+324))
	xp = *(*int32)(unsafe.Add(a, uint32(lQ)))
	if 1073741823 < xp {
		goto d4
	}
	xq = xp + -1
	*(*int32)(unsafe.Add(a, uint32(lQ))) = xq
	if xq != 0 {
		goto d4
	}
	m.Env.X_Py_Dealloc(m, lQ)
	a = m.M
d4:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 0
	hg = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if hg != 0 {
		goto jI
	}
jG:
	xr = 0
	AX = xr
	AY = wS
	AZ = xr
	goto b2
jC:
	lE = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	lF = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	w0 = *(*int32)(unsafe.Add(a, uint32(lF)))
	if 1073741823 < w0 {
		goto jJ
	}
	*(*int32)(unsafe.Add(a, uint32(lF))) = w0 + 1
jJ:
	w1 = *(*int32)(unsafe.Add(a, uint32(lE)))
	if 1073741823 < w1 {
		goto jK
	}
	*(*int32)(unsafe.Add(a, uint32(lE))) = w1 + 1
jK:
	w2 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < w2 {
		goto d5
	}
	w3 = w2 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = w3
	if w3 != 0 {
		goto d5
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
d5:
	eK = lE
	lG = lF
	w4 = b + 176
	w5 = 2
	goto jD
jI:
	xs = *(*int32)(unsafe.Add(a, uint32(hg)))
	if 1073741823 < xs {
		goto d6
	}
	xt = xs + -1
	*(*int32)(unsafe.Add(a, uint32(hg))) = xt
	if xt != 0 {
		goto d6
	}
	m.Env.X_Py_Dealloc(m, hg)
	a = m.M
d6:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	goto aX
jB:
	OE = *(*int32)(unsafe.Add(a, uint32(eN)+4))
	OF = m.G12
	if OE != OF {
		hi = -2147483645
		hj = bA
		goto a3
	}
	lR = *(*int32)(unsafe.Add(a, uint32(eN)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = lR
	lS = *(*int32)(unsafe.Add(a, uint32(eN)+8))
	xv = *(*int32)(unsafe.Add(a, uint32(lR)))
	if 1073741823 < xv {
		goto jL
	}
	*(*int32)(unsafe.Add(a, uint32(lR))) = xv + 1
jL:
	xw = *(*int32)(unsafe.Add(a, uint32(lS)))
	if 1073741823 < xw {
		goto jM
	}
	*(*int32)(unsafe.Add(a, uint32(lS))) = xw + 1
jM:
	lT = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = lS
	lU = 4
	lV = b + 176
	xx = *(*int32)(unsafe.Add(a, uint32(lT)))
	if 1073741823 < xx {
		hi = lU
		hj = lV
		goto a3
	}
	xy = xx + -1
	*(*int32)(unsafe.Add(a, uint32(lT))) = xy
	if xy != 0 {
		hi = lU
		hj = lV
		goto a3
	}
	m.Env.X_Py_Dealloc(m, lT)
	a = m.M
	hi = lU
	hj = lV
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cB
	OG = *(*int32)(unsafe.Add(a, uint32(b)+324))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = OG
	OH = m.G1
	OI = *(*int32)(unsafe.Add(a, uint32(OH)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = OI
	OJ = *(*int32)(unsafe.Add(a, uint32(b)+332))
	OK = Fn5687(m, OJ, hj, hi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = OK
	OL = *(*int32)(unsafe.Add(a, uint32(b)+324))
	Fn5650(m, OL)
	a = m.M
	xz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = xz
	lW = *(*int32)(unsafe.Add(a, uint32(b)+332))
	xA = *(*int32)(unsafe.Add(a, uint32(lW)))
	if 1073741823 < xA {
		goto d7
	}
	xB = xA + -1
	*(*int32)(unsafe.Add(a, uint32(lW))) = xB
	if xB != 0 {
		goto d7
	}
	m.Env.X_Py_Dealloc(m, lW)
	a = m.M
d7:
	xC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = xC
	hk = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if hk == xC {
		cg = xu
		ch = xz
		goto i
	}
	xD = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < xD {
		goto d8
	}
	xE = xD + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = xE
	if xE != 0 {
		goto d8
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
d8:
	hl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = hl
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = hl
	OM = m.G1
	ON = *(*int32)(unsafe.Add(a, uint32(OM)+uint32(_consts[299])))
	eO = Fn5681(m, ON)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = eO
	lX = 985
	if eO == hl {
		goto b5
	}
	OO = m.G1
	xF = *(*int32)(unsafe.Add(a, uint32(OO)+uint32(_consts[303])))
	OP = *(*int32)(unsafe.Add(a, uint32(eO)+4))
	xG = *(*int32)(unsafe.Add(a, uint32(OP)+72))
	if xG == 0 {
		goto jN
	}
	OQ = m.T0[xG].(func(*base.Module, int32, int32) int32)(m, eO, xF)
	a = m.M
	az = OQ
jO:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = az
	if az == 0 {
		goto b5
	}
	lY = *(*int32)(unsafe.Add(a, uint32(b)+324))
	xH = *(*int32)(unsafe.Add(a, uint32(lY)))
	if 1073741823 < xH {
		goto d9
	}
	xI = xH + -1
	*(*int32)(unsafe.Add(a, uint32(lY))) = xI
	if xI != 0 {
		goto d9
	}
	m.Env.X_Py_Dealloc(m, lY)
	a = m.M
d9:
	xJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = xJ
	OS = m.G1
	OT = *(*int32)(unsafe.Add(a, uint32(OS)+uint32(_consts[304])))
	OU = m.G5
	xK = Fn5924(m, l1, OT, OU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = xK
	if xK != 0 {
		goto jP
	}
	ho = 989
a4:
	x1 = 0
	AQ = x1
	AR = ho
	AS = x1
	AT = xJ
	goto b4
jN:
	OR = m.Env.PyObject_GetAttr(m, eO, xF)
	a = m.M
	az = OR
	goto jO
jP:
	OV = m.G1
	OW = *(*int32)(unsafe.Add(a, uint32(OV)+uint32(_consts[305])))
	OX = m.G5
	xL = Fn5924(m, l1, OW, OX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = xL
	if xL == 0 {
		ho = 991
		goto a4
	}
	OY = *(*int32)(unsafe.Add(a, uint32(az)+4))
	OZ = m.G12
	if OY == OZ {
		goto jQ
	}
	ca = az
	hm = -2147483646
	hn = bA
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = hk
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = l1
	O0 = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = O0
	O1 = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = O1
	O2 = *(*int32)(unsafe.Add(a, uint32(b)+324))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = O2
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = g
	O3 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = O3
	O4 = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(O4)+uint32(_consts[306])))
	if cb == 0 {
		ho = lX
		goto a4
	}
	xQ = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < xQ {
		goto jR
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = xQ + 1
jR:
	O5 = m.Env.PyObject_Vectorcall(m, ca, hn, hm, cb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = O5
	O6 = *(*int32)(unsafe.Add(a, uint32(b)+332))
	Fn5650(m, O6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = 0
	l4 = *(*int32)(unsafe.Add(a, uint32(b)+324))
	xR = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < xR {
		goto ea
	}
	xS = xR + -1
	*(*int32)(unsafe.Add(a, uint32(l4))) = xS
	if xS != 0 {
		goto ea
	}
	m.Env.X_Py_Dealloc(m, l4)
	a = m.M
ea:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 0
	l5 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	xT = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < xT {
		goto eb
	}
	xU = xT + -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = xU
	if xU != 0 {
		goto eb
	}
	m.Env.X_Py_Dealloc(m, l5)
	a = m.M
eb:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	xV = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < xV {
		goto ec
	}
	xW = xV + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = xW
	if xW != 0 {
		goto ec
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
ec:
	xX = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < xX {
		goto ed
	}
	xY = xX + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = xY
	if xY != 0 {
		goto ed
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
ed:
	xZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = xZ
	x0 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if x0 != 0 {
		bK = xZ
		a0 = x0
		bL = aW
		bM = hk
		goto dV
	}
	ho = lX
	goto a4
jQ:
	lZ = *(*int32)(unsafe.Add(a, uint32(az)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = lZ
	cE = *(*int32)(unsafe.Add(a, uint32(az)+8))
	xM = *(*int32)(unsafe.Add(a, uint32(lZ)))
	if 1073741823 < xM {
		goto jS
	}
	*(*int32)(unsafe.Add(a, uint32(lZ))) = xM + 1
jS:
	xN = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < xN {
		goto jT
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = xN + 1
jT:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cE
	l2 = 3
	l3 = b + 176
	xO = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < xO {
		ca = cE
		hm = l2
		hn = l3
		goto a5
	}
	xP = xO + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = xP
	if xP != 0 {
		ca = cE
		hm = l2
		hn = l3
		goto a5
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	ca = cE
	hm = l2
	hn = l3
	goto a5
jo:
	Pc = m.Env.PyObject_GetAttr(m, bJ, x4)
	a = m.M
	l8 = Pc
	goto jp
jq:
	x6 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < x6 {
		goto ee
	}
	x7 = x6 + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = x7
	if x7 != 0 {
		goto ee
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
ee:
	hp = 0
	ae = m.Env.PyDict_New(m)
	a = m.M
	if ae == hp {
		e0 = hp
		e1 = hp
		goto s
	}
	l9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = l9
	Pd = m.G5
	if f == Pd {
		x8 = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = x8 + 20102
		Pe = m.G4
		Pf = *(*int32)(unsafe.Add(a, uint32(Pe)))
		Pg = m.Env.PyErr_Format(m, Pf, x8+125025, b)
		a = m.M
		e0 = l9
		e1 = 0
		goto s
	}
	ma = 0
	Ph = m.G1
	Pi = *(*int32)(unsafe.Add(a, uint32(Ph)+uint32(_consts[307])))
	x9 = Fn5917(m, f, ma, Pi, b+240, b+272)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = x9
	if x9 == ma {
		e0 = l9
		e1 = ma
		goto s
	}
	Pj = *(*int32)(unsafe.Add(a, uint32(b)+324))
	Fn5650(m, Pj)
	a = m.M
	ya = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = ya
	mb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = mb
	Pk = *(*int32)(unsafe.Add(a, uint32(b)+272))
	hq = mb
	yb = ya
	hr = mb
jU:
	Pl = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Pm = Fn5918(m, yb, Pl, b+292, b+332, b+244, Pk)
	a = m.M
	switch Pm + 1 {
	case 0:
		e0 = hq
		e1 = hr
		goto s
	case 1:
		goto jV
	default:
	}
	hs = *(*int32)(unsafe.Add(a, uint32(b)+332))
	Fn5650(m, hr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = 0
	mc = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn5650(m, hq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = l0
	yc = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < yc {
		goto jW
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = yc + 1
jW:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = mc
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = hs
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = l0
	Pn = m.G1
	Po = *(*int32)(unsafe.Add(a, uint32(Pn)+uint32(_consts[308])))
	md = 0
	cF = m.Env.PyObject_VectorcallMethod(m, Po, b+176, int32(-2147483644), md)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cF
	Pp = *(*int32)(unsafe.Add(a, uint32(b)+332))
	Fn5650(m, Pp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = md
	if cF == md {
		goto b6
	}
	Pq = m.Env.PyDict_SetItem(m, ae, hs, cF)
	a = m.M
	if Pq != 0 {
		goto b6
	}
	yd = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < yd {
		goto ef
	}
	ye = yd + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = ye
	if ye != 0 {
		goto ef
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
ef:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	Pr = *(*int32)(unsafe.Add(a, uint32(b)+324))
	hq = mc
	yb = Pr
	hr = hs
	goto jU
jV:
	me = *(*int32)(unsafe.Add(a, uint32(b)+324))
	yf = *(*int32)(unsafe.Add(a, uint32(me)))
	if 1073741823 < yf {
		goto eg
	}
	yg = yf + -1
	*(*int32)(unsafe.Add(a, uint32(me))) = yg
	if yg != 0 {
		goto eg
	}
	m.Env.X_Py_Dealloc(m, me)
	a = m.M
eg:
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = cc
	Fn5650(m, hr)
	a = m.M
	Fn5650(m, hq)
	a = m.M
	yh = m.Env.PyList_New(m, cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = yh
	if yh == 0 {
		yi = 0
		Fn5650(m, yi)
		a = m.M
		a2 = ae
		a3 = 999
		a4 = cc
		a5 = yi
		goto d
	}
	yj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = yj
	Ps = m.G5
	if i == Ps {
		yk = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = yk + 23007
		Pt = m.G4
		Pu = *(*int32)(unsafe.Add(a, uint32(Pt)))
		Pv = m.Env.PyErr_Format(m, Pu, yk+125025, b+16)
		a = m.M
		AL = 1001
		goto b8
	}
	yl = 0
	Pw = m.G1
	Px = *(*int32)(unsafe.Add(a, uint32(Pw)+uint32(_consts[272])))
	ym = Fn5917(m, i, yl, Px, b+292, b+272)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = ym
	yn = 1001
	if ym == yl {
		AL = yn
		goto b8
	}
	Py = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn5650(m, Py)
	a = m.M
	eP = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = eP
	ht = 0
	Pz = *(*int32)(unsafe.Add(a, uint32(b)+272))
	hu = ht
jX:
	yo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = yo
	PA = *(*int32)(unsafe.Add(a, uint32(b)+292))
	PB = Fn5918(m, eP, PA, b+240, yo, b+332, Pz)
	a = m.M
	switch PB + 1 {
	case 0:
		AM = hu
		AN = yn
		AO = ht
		goto b7
	case 1:
		goto jY
	default:
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+332))
	Fn5650(m, hu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = 0
	yp = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < yp {
		goto jZ
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = yp + 1
jZ:
	PC = m.G1
	yq = *(*int32)(unsafe.Add(a, uint32(PC)+uint32(_consts[268])))
	PD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	yr = *(*int32)(unsafe.Add(a, uint32(PD)+72))
	if yr == 0 {
		goto j0
	}
	PE = m.T0[yr].(func(*base.Module, int32, int32) int32)(m, c, yq)
	a = m.M
	cG = PE
j1:
	if cG != 0 {
		goto j2
	}
	Fn5650(m, eQ)
	a = m.M
	a2 = ae
	a3 = 1000
	a4 = cc
	a5 = l0
	goto d
jY:
	yv = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < yv {
		goto eh
	}
	yw = yv + -1
	*(*int32)(unsafe.Add(a, uint32(eP))) = yw
	if yw != 0 {
		goto eh
	}
	m.Env.X_Py_Dealloc(m, eP)
	a = m.M
eh:
	Fn5650(m, hu)
	a = m.M
	PL = m.G1
	yx = *(*int32)(unsafe.Add(a, uint32(PL)+uint32(_consts[256])))
	PM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	yy = *(*int32)(unsafe.Add(a, uint32(PM)+72))
	if yy == 0 {
		goto j3
	}
	PN = m.T0[yy].(func(*base.Module, int32, int32) int32)(m, l1, yx)
	a = m.M
	cd = PN
j4:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cd
	if cd != 0 {
		goto j5
	}
	yz = 0
	a2 = ae
	a3 = 1005
	a4 = yz
	a5 = yz
	goto d
j6:
	Fn5650(m, eQ)
	a = m.M
	a2 = ae
	a3 = 999
	a4 = cc
	a5 = ht
	goto d
j0:
	PF = m.Env.PyObject_GetAttr(m, c, yq)
	a = m.M
	cG = PF
	goto j1
j2:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eQ
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = l0
	PG = m.G1
	PH = *(*int32)(unsafe.Add(a, uint32(PG)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cG
	PI = m.Env.PyObject_VectorcallMethod(m, PH, b+176, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = PI
	Fn5650(m, l0)
	a = m.M
	ys = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < ys {
		goto ei
	}
	yt = ys + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = yt
	if yt != 0 {
		goto ei
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
ei:
	yu = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if yu == 0 {
		Fn5650(m, eQ)
		a = m.M
		a2 = ae
		a3 = 1000
		a4 = cc
		a5 = ht
		goto d
	}
	PJ = *(*int32)(unsafe.Add(a, uint32(b)+324))
	PK = Fn6035(m, PJ, yu)
	a = m.M
	if PK == 0 {
		hu = eQ
		goto jX
	}
	goto j6
j3:
	PO = m.Env.PyObject_GetAttr(m, l1, yx)
	a = m.M
	cd = PO
	goto j4
j5:
	mf = *(*int32)(unsafe.Add(a, uint32(b)+328))
	PP = *(*int32)(unsafe.Add(a, uint32(mf)+4))
	PQ = m.G12
	if PP == PQ {
		goto j7
	}
	hv = -2147483647
	eR = 0
	hw = bA
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eR
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = L
	PR = *(*int32)(unsafe.Add(a, uint32(b)+324))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = PR
	PS = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(PS)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = eS
	if eS == 0 {
		yR = ae
		goto j8
	}
	yE = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < yE {
		yF = eS
		goto j9
	}
	*(*int32)(unsafe.Add(a, uint32(eS))) = yE + 1
	PT = *(*int32)(unsafe.Add(a, uint32(b)+332))
	yF = PT
j9:
	PU = *(*int32)(unsafe.Add(a, uint32(b)+328))
	PV = m.Env.PyObject_Vectorcall(m, PU, hw, hv, yF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = PV
	Fn5650(m, eR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 0
	yG = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < yG {
		goto ej
	}
	yH = yG + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = yH
	if yH != 0 {
		goto ej
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ej:
	mk = *(*int32)(unsafe.Add(a, uint32(b)+324))
	yI = *(*int32)(unsafe.Add(a, uint32(mk)))
	if 1073741823 < yI {
		goto ek
	}
	yJ = yI + -1
	*(*int32)(unsafe.Add(a, uint32(mk))) = yJ
	if yJ != 0 {
		goto ek
	}
	m.Env.X_Py_Dealloc(m, mk)
	a = m.M
ek:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 0
	yK = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < yK {
		goto el
	}
	yL = yK + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = yL
	if yL != 0 {
		goto el
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
el:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	ml = *(*int32)(unsafe.Add(a, uint32(b)+332))
	yM = *(*int32)(unsafe.Add(a, uint32(ml)))
	if 1073741823 < yM {
		goto em
	}
	yN = yM + -1
	*(*int32)(unsafe.Add(a, uint32(ml))) = yN
	if yN != 0 {
		goto em
	}
	m.Env.X_Py_Dealloc(m, ml)
	a = m.M
em:
	yO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = yO
	mm = *(*int32)(unsafe.Add(a, uint32(b)+328))
	yP = *(*int32)(unsafe.Add(a, uint32(mm)))
	if 1073741823 < yP {
		goto en
	}
	yQ = yP + -1
	*(*int32)(unsafe.Add(a, uint32(mm))) = yQ
	if yQ != 0 {
		goto en
	}
	m.Env.X_Py_Dealloc(m, mm)
	a = m.M
en:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	cI = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if cI != 0 {
		goto ka
	}
	yR = yO
j8:
	m7 = yR
	m8 = 997
	m9 = 0
	goto aF
j7:
	cH = *(*int32)(unsafe.Add(a, uint32(mf)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cH
	mg = *(*int32)(unsafe.Add(a, uint32(mf)+8))
	yA = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < yA {
		goto kb
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = yA + 1
kb:
	yB = *(*int32)(unsafe.Add(a, uint32(mg)))
	if 1073741823 < yB {
		goto kc
	}
	*(*int32)(unsafe.Add(a, uint32(mg))) = yB + 1
kc:
	mh = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = mg
	mi = 2
	mj = b + 176
	yC = *(*int32)(unsafe.Add(a, uint32(mh)))
	if 1073741823 < yC {
		hv = mi
		eR = cH
		hw = mj
		goto a6
	}
	yD = yC + -1
	*(*int32)(unsafe.Add(a, uint32(mh))) = yD
	if yD != 0 {
		hv = mi
		eR = cH
		hw = mj
		goto a6
	}
	m.Env.X_Py_Dealloc(m, mh)
	a = m.M
	hv = mi
	eR = cH
	hw = mj
	goto a6
ka:
	eT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = eT
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = eT
	PW = m.G1
	PX = *(*int32)(unsafe.Add(a, uint32(PW)+uint32(_consts[311])))
	yS = Fn5681(m, PX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = yS
	if yS == eT {
		hP = eT
		goto A
	}
	PY = m.G1
	yT = *(*int32)(unsafe.Add(a, uint32(PY)+uint32(_consts[312])))
	PZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	yU = *(*int32)(unsafe.Add(a, uint32(PZ)+72))
	if yU == 0 {
		goto kd
	}
	P0 = m.T0[yU].(func(*base.Module, int32, int32) int32)(m, c, yT)
	a = m.M
	aY = P0
ke:
	if aY == 0 {
		hP = eT
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = aY
	yV = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < yV {
		yW = aY
		goto kf
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = yV + 1
	P2 = *(*int32)(unsafe.Add(a, uint32(b)+324))
	yW = P2
kf:
	hx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = hx
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = yW
	P3 = m.G1
	P4 = *(*int32)(unsafe.Add(a, uint32(P3)+uint32(_consts[272])))
	cJ = m.Env.PyObject_VectorcallMethod(m, P4, b+176, int32(-2147483647), hx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cJ
	P5 = *(*int32)(unsafe.Add(a, uint32(b)+324))
	Fn5650(m, P5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = hx
	yX = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < yX {
		goto eo
	}
	yY = yX + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = yY
	if yY != 0 {
		goto eo
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
eo:
	if cJ == 0 {
		hP = hx
		goto A
	}
	mn = *(*int32)(unsafe.Add(a, uint32(b)+332))
	P6 = *(*int32)(unsafe.Add(a, uint32(mn)+4))
	P7 = m.G12
	if P6 != P7 {
		hy = -2147483646
		hz = af
		goto a7
	}
	mo = *(*int32)(unsafe.Add(a, uint32(mn)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = mo
	mp = *(*int32)(unsafe.Add(a, uint32(mn)+8))
	yZ = *(*int32)(unsafe.Add(a, uint32(mo)))
	if 1073741823 < yZ {
		goto kg
	}
	*(*int32)(unsafe.Add(a, uint32(mo))) = yZ + 1
kg:
	y0 = *(*int32)(unsafe.Add(a, uint32(mp)))
	if 1073741823 < y0 {
		goto kh
	}
	*(*int32)(unsafe.Add(a, uint32(mp))) = y0 + 1
kh:
	mq = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = mp
	mr = 3
	ms = b + 176
	y1 = *(*int32)(unsafe.Add(a, uint32(mq)))
	if 1073741823 < y1 {
		hy = mr
		hz = ms
		goto a7
	}
	y2 = y1 + -1
	*(*int32)(unsafe.Add(a, uint32(mq))) = y2
	if y2 != 0 {
		hy = mr
		hz = ms
		goto a7
	}
	m.Env.X_Py_Dealloc(m, mq)
	a = m.M
	hy = mr
	hz = ms
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cI
	P8 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = P8
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cJ
	P9 = *(*int32)(unsafe.Add(a, uint32(b)+332))
	Qa = Fn5687(m, P9, hz, hy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = Qa
	Qb = *(*int32)(unsafe.Add(a, uint32(b)+328))
	Fn5650(m, Qb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	y3 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < y3 {
		goto ep
	}
	y4 = y3 + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = y4
	if y4 != 0 {
		goto ep
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
ep:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	mt = *(*int32)(unsafe.Add(a, uint32(b)+332))
	y5 = *(*int32)(unsafe.Add(a, uint32(mt)))
	if 1073741823 < y5 {
		goto eq
	}
	y6 = y5 + -1
	*(*int32)(unsafe.Add(a, uint32(mt))) = y6
	if y6 != 0 {
		goto eq
	}
	m.Env.X_Py_Dealloc(m, mt)
	a = m.M
eq:
	mu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = mu
	cK = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if cK == mu {
		hP = mu
		goto A
	}
	hA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = hA
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = hA
	Qc = m.G1
	Qd = *(*int32)(unsafe.Add(a, uint32(Qc)+uint32(_consts[300])))
	aZ = Fn5681(m, Qd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aZ
	if aZ == hA {
		AJ = hA
		goto b9
	}
	Qe = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	Qf = m.G12
	if Qe == Qf {
		goto ki
	}
	hB = -2147483645
	ce = aZ
	hC = bA
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cK
	Qg = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = Qg
	Qh = m.G1
	Qi = *(*int32)(unsafe.Add(a, uint32(Qh)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = Qi
	Qj = Fn5687(m, ce, hC, hB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = Qj
	Qk = *(*int32)(unsafe.Add(a, uint32(b)+332))
	Fn5650(m, Qk)
	a = m.M
	zb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = zb
	zc = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < zc {
		goto er
	}
	zd = zc + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = zd
	if zd != 0 {
		goto er
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
er:
	ze = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ze
	hD = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if hD == ze {
		AJ = zb
		goto b9
	}
	zf = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < zf {
		goto es
	}
	zg = zf + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = zg
	if zg != 0 {
		goto es
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
es:
	hE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = hE
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = hE
	Ql = m.G1
	Qm = *(*int32)(unsafe.Add(a, uint32(Ql)+uint32(_consts[299])))
	eU = Fn5681(m, Qm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = eU
	my = 1010
	if eU == hE {
		goto cb
	}
	Qn = m.G1
	zh = *(*int32)(unsafe.Add(a, uint32(Qn)+uint32(_consts[303])))
	Qo = *(*int32)(unsafe.Add(a, uint32(eU)+4))
	zi = *(*int32)(unsafe.Add(a, uint32(Qo)+72))
	if zi == 0 {
		goto kj
	}
	Qp = m.T0[zi].(func(*base.Module, int32, int32) int32)(m, eU, zh)
	a = m.M
	mz = Qp
kk:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = mz
	if mz == 0 {
		goto cb
	}
	mA = *(*int32)(unsafe.Add(a, uint32(b)+332))
	zj = *(*int32)(unsafe.Add(a, uint32(mA)))
	if 1073741823 < zj {
		goto et
	}
	zk = zj + -1
	*(*int32)(unsafe.Add(a, uint32(mA))) = zk
	if zk != 0 {
		goto et
	}
	m.Env.X_Py_Dealloc(m, mA)
	a = m.M
et:
	mB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = mB
	Qr = m.G1
	Qs = *(*int32)(unsafe.Add(a, uint32(Qr)+uint32(_consts[304])))
	Qt = m.G5
	zl = Fn5924(m, l1, Qs, Qt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = zl
	if zl != 0 {
		goto kl
	}
	hH = mB
	hI = 1014
a9:
	zC = 0
	AE = hH
	AF = hI
	AG = zC
	AH = zC
	goto ca
kd:
	P1 = m.Env.PyObject_GetAttr(m, c, yT)
	a = m.M
	aY = P1
	goto ke
ki:
	mv = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = mv
	cL = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	y7 = *(*int32)(unsafe.Add(a, uint32(mv)))
	if 1073741823 < y7 {
		goto km
	}
	*(*int32)(unsafe.Add(a, uint32(mv))) = y7 + 1
km:
	y8 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < y8 {
		goto kn
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = y8 + 1
kn:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cL
	mw = 4
	mx = b + 176
	y9 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < y9 {
		hB = mw
		ce = cL
		hC = mx
		goto a8
	}
	za = y9 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = za
	if za != 0 {
		hB = mw
		ce = cL
		hC = mx
		goto a8
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	hB = mw
	ce = cL
	hC = mx
	goto a8
kj:
	Qq = m.Env.PyObject_GetAttr(m, eU, zh)
	a = m.M
	mz = Qq
	goto kk
ko:
	bK = cI
	a0 = zB
	bL = 0
	bM = hD
	goto dV
kl:
	Qu = m.G1
	Qv = *(*int32)(unsafe.Add(a, uint32(Qu)+uint32(_consts[305])))
	Qw = m.G5
	cM = Fn5924(m, l1, Qv, Qw)
	a = m.M
	if cM == 0 {
		hH = mB
		hI = 1016
		goto a9
	}
	mC = *(*int32)(unsafe.Add(a, uint32(b)+328))
	Qx = *(*int32)(unsafe.Add(a, uint32(mC)+4))
	Qy = m.G12
	if Qx == Qy {
		goto kp
	}
	hF = -2147483646
	eV = 0
	hG = bA
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = hD
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eV
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cM
	Qz = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = Qz
	QA = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = QA
	QB = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(QB)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = eW
	if eW != 0 {
		goto kq
	}
	hH = cM
	hI = my
	goto a9
kp:
	cN = *(*int32)(unsafe.Add(a, uint32(mC)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cN
	mD = *(*int32)(unsafe.Add(a, uint32(mC)+8))
	zm = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < zm {
		goto kr
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = zm + 1
kr:
	zn = *(*int32)(unsafe.Add(a, uint32(mD)))
	if 1073741823 < zn {
		goto ks
	}
	*(*int32)(unsafe.Add(a, uint32(mD))) = zn + 1
ks:
	mE = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = mD
	mF = 3
	mG = b + 176
	zo = *(*int32)(unsafe.Add(a, uint32(mE)))
	if 1073741823 < zo {
		hF = mF
		eV = cN
		hG = mG
		goto ba
	}
	zp = zo + -1
	*(*int32)(unsafe.Add(a, uint32(mE))) = zp
	if zp != 0 {
		hF = mF
		eV = cN
		hG = mG
		goto ba
	}
	m.Env.X_Py_Dealloc(m, mE)
	a = m.M
	hF = mF
	eV = cN
	hG = mG
	goto ba
kq:
	zq = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < zq {
		zr = eW
		goto kt
	}
	*(*int32)(unsafe.Add(a, uint32(eW))) = zq + 1
	QC = *(*int32)(unsafe.Add(a, uint32(b)+324))
	zr = QC
kt:
	QD = *(*int32)(unsafe.Add(a, uint32(b)+328))
	QE = m.Env.PyObject_Vectorcall(m, QD, hG, hF, zr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = QE
	Fn5650(m, eV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	mH = *(*int32)(unsafe.Add(a, uint32(b)+332))
	zs = *(*int32)(unsafe.Add(a, uint32(mH)))
	if 1073741823 < zs {
		goto eu
	}
	zt = zs + -1
	*(*int32)(unsafe.Add(a, uint32(mH))) = zt
	if zt != 0 {
		goto eu
	}
	m.Env.X_Py_Dealloc(m, mH)
	a = m.M
eu:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = 0
	zu = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < zu {
		goto ev
	}
	zv = zu + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = zv
	if zv != 0 {
		goto ev
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
ev:
	mI = *(*int32)(unsafe.Add(a, uint32(b)+324))
	zw = *(*int32)(unsafe.Add(a, uint32(mI)))
	if 1073741823 < zw {
		goto ew
	}
	zx = zw + -1
	*(*int32)(unsafe.Add(a, uint32(mI))) = zx
	if zx != 0 {
		goto ew
	}
	m.Env.X_Py_Dealloc(m, mI)
	a = m.M
ew:
	zy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = zy
	mJ = *(*int32)(unsafe.Add(a, uint32(b)+328))
	zz = *(*int32)(unsafe.Add(a, uint32(mJ)))
	if 1073741823 < zz {
		goto ex
	}
	zA = zz + -1
	*(*int32)(unsafe.Add(a, uint32(mJ))) = zA
	if zA != 0 {
		goto ex
	}
	m.Env.X_Py_Dealloc(m, mJ)
	a = m.M
ex:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	zB = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if zB != 0 {
		goto ko
	}
	hH = zy
	hI = my
	goto a9
jk:
	QI = m.Env.PyObject_GetAttr(m, c, zE)
	a = m.M
	a1 = QI
	goto jl
jm:
	zH = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < zH {
		goto ku
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = zH + 1
ku:
	zI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = zI
	QJ = m.G1
	QK = *(*int32)(unsafe.Add(a, uint32(QJ)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a1
	QL = m.Env.PyObject_VectorcallMethod(m, QK, b+176, int32(-2147483647), zI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = QL
	zJ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < zJ {
		goto ey
	}
	zK = zJ + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = zK
	if zK != 0 {
		goto ey
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
ey:
	mL = *(*int32)(unsafe.Add(a, uint32(b)+332))
	zL = *(*int32)(unsafe.Add(a, uint32(mL)))
	if 1073741823 < zL {
		goto ez
	}
	zM = zL + -1
	*(*int32)(unsafe.Add(a, uint32(mL))) = zM
	if zM != 0 {
		goto ez
	}
	m.Env.X_Py_Dealloc(m, mL)
	a = m.M
ez:
	mM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = mM
	zN = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if zN == mM {
		AB = mM
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = zN
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a0
	QM = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = QM
	mN = 0
	QN = m.G1
	QO = *(*int32)(unsafe.Add(a, uint32(QN)+uint32(_consts[314])))
	QP = m.Env.PyObject_VectorcallMethod(m, QO, b+176, int32(-2147483645), mN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = QP
	QQ = *(*int32)(unsafe.Add(a, uint32(b)+328))
	Fn5650(m, QQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = mN
	mO = *(*int32)(unsafe.Add(a, uint32(b)+324))
	zO = *(*int32)(unsafe.Add(a, uint32(mO)))
	if 1073741823 < zO {
		goto eA
	}
	zP = zO + -1
	*(*int32)(unsafe.Add(a, uint32(mO))) = zP
	if zP != 0 {
		goto eA
	}
	m.Env.X_Py_Dealloc(m, mO)
	a = m.M
eA:
	zQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = zQ
	cO = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if cO == zQ {
		AB = mN
		goto cc
	}
	zR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < zR {
		goto eB
	}
	zS = zR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = zS
	if zS != 0 {
		goto eB
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
eB:
	hJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = hJ
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = hJ
	QR = m.G1
	QS = *(*int32)(unsafe.Add(a, uint32(QR)+uint32(_consts[300])))
	eX = Fn5681(m, QS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = eX
	if eX == hJ {
		Az = hJ
		goto cd
	}
	QT = *(*int32)(unsafe.Add(a, uint32(eX)+4))
	QU = m.G12
	if QT != QU {
		hK = -2147483645
		hL = bA
		goto bb
	}
	mP = *(*int32)(unsafe.Add(a, uint32(eX)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = mP
	mQ = *(*int32)(unsafe.Add(a, uint32(eX)+8))
	zT = *(*int32)(unsafe.Add(a, uint32(mP)))
	if 1073741823 < zT {
		goto kv
	}
	*(*int32)(unsafe.Add(a, uint32(mP))) = zT + 1
kv:
	zU = *(*int32)(unsafe.Add(a, uint32(mQ)))
	if 1073741823 < zU {
		goto kw
	}
	*(*int32)(unsafe.Add(a, uint32(mQ))) = zU + 1
kw:
	mR = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = mQ
	mS = 4
	mT = b + 176
	zV = *(*int32)(unsafe.Add(a, uint32(mR)))
	if 1073741823 < zV {
		hK = mS
		hL = mT
		goto bb
	}
	zW = zV + -1
	*(*int32)(unsafe.Add(a, uint32(mR))) = zW
	if zW != 0 {
		hK = mS
		hL = mT
		goto bb
	}
	m.Env.X_Py_Dealloc(m, mR)
	a = m.M
	hK = mS
	hL = mT
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cO
	QV = *(*int32)(unsafe.Add(a, uint32(b)+324))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = QV
	QW = m.G1
	QX = *(*int32)(unsafe.Add(a, uint32(QW)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = QX
	QY = *(*int32)(unsafe.Add(a, uint32(b)+328))
	QZ = Fn5687(m, QY, hL, hK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = QZ
	Q0 = *(*int32)(unsafe.Add(a, uint32(b)+324))
	Fn5650(m, Q0)
	a = m.M
	zX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = zX
	mU = *(*int32)(unsafe.Add(a, uint32(b)+328))
	zY = *(*int32)(unsafe.Add(a, uint32(mU)))
	if 1073741823 < zY {
		goto eC
	}
	zZ = zY + -1
	*(*int32)(unsafe.Add(a, uint32(mU))) = zZ
	if zZ != 0 {
		goto eC
	}
	m.Env.X_Py_Dealloc(m, mU)
	a = m.M
eC:
	z0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = z0
	cP = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if cP == z0 {
		Az = zX
		goto cd
	}
	z1 = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < z1 {
		goto eD
	}
	z2 = z1 + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = z2
	if z2 != 0 {
		goto eD
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
eD:
	z3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = z3
	Q1 = m.G1
	z4 = *(*int32)(unsafe.Add(a, uint32(Q1)+uint32(_consts[224])))
	Q2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z5 = *(*int32)(unsafe.Add(a, uint32(Q2)+72))
	if z5 == z3 {
		goto kx
	}
	Q3 = m.T0[z5].(func(*base.Module, int32, int32) int32)(m, l0, z4)
	a = m.M
	cf = Q3
ky:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = cf
	if cf != 0 {
		goto kz
	}
	mV = 0
	Ab = mV
	Ac = mV
	Ad = mV
kA:
	j = bK
	k = a0
	l = bL
	n = bM
	o = ab
	p = P
	q = Q
	r = R
	s = K
	t = L
	u = D
	v = i
	w = c
	x = h
	y = f
	z = g
	F = Ab
	G = 1023
	H = Ac
	I = Ad
	A = cP
	goto a
kx:
	Q4 = m.Env.PyObject_GetAttr(m, l0, z4)
	a = m.M
	cf = Q4
	goto ky
kB:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	Ra = *(*int32)(unsafe.Add(a, uint32(b)+308))
	Rb = *(*int32)(unsafe.Add(a, uint32(b)+304))
	Rc = *(*int32)(unsafe.Add(a, uint32(b)+300))
	Fn6015(m, eg, Ra, Rb, Rc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = hM
	Rd = m.G1
	Re = *(*int32)(unsafe.Add(a, uint32(Rd)+uint32(_consts[230])))
	eY = Fn5736(m, ai, Re)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = eY
	Ae = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < Ae {
		goto eE
	}
	Af = Ae + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = Af
	if Af != 0 {
		goto eE
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
eE:
	if eY != 0 {
		goto kC
	}
	ia = bK
	ib = a0
	ic = bL
	id = bM
	ie = ab
	ig = P
	ih = Q
	ii = R
	ij = K
	ik = L
	il = D
	im = i
	in = c
	io = h
	ip = f
	iq = g
	ir = cP
	goto aw
kz:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = cf
	z6 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < z6 {
		z7 = cf
		goto kD
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = z6 + 1
	Q5 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	z7 = Q5
kD:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cP
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = z7
	mW = 0
	Q6 = m.G1
	Q7 = *(*int32)(unsafe.Add(a, uint32(Q6)+uint32(_consts[316])))
	Q8 = m.Env.PyObject_VectorcallMethod(m, Q7, b+176, int32(-2147483646), mW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = Q8
	Q9 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	Fn5650(m, Q9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = mW
	mX = *(*int32)(unsafe.Add(a, uint32(b)+324))
	z8 = *(*int32)(unsafe.Add(a, uint32(mX)))
	if 1073741823 < z8 {
		goto eF
	}
	z9 = z8 + -1
	*(*int32)(unsafe.Add(a, uint32(mX))) = z9
	if z9 != 0 {
		goto eF
	}
	m.Env.X_Py_Dealloc(m, mX)
	a = m.M
eF:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 0
	hM = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if hM != 0 {
		goto kB
	}
	Aa = 0
	Ab = Aa
	Ac = mW
	Ad = Aa
	goto kA
kC:
	Ag = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < Ag {
		goto eG
	}
	Ah = Ag + -1
	*(*int32)(unsafe.Add(a, uint32(eY))) = Ah
	if Ah != 0 {
		goto eG
	}
	m.Env.X_Py_Dealloc(m, eY)
	a = m.M
eG:
	mY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = mY
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = mY
	Rf = *(*int32)(unsafe.Add(a, uint32(b)+320))
	Rg = *(*int32)(unsafe.Add(a, uint32(b)+316))
	Rh = *(*int32)(unsafe.Add(a, uint32(b)+312))
	Fn6015(m, ed, Rf, Rg, Rh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = hM
	Ri = m.G1
	Rj = *(*int32)(unsafe.Add(a, uint32(Ri)+uint32(_consts[230])))
	eZ = Fn5736(m, Y, Rj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = eZ
	Ai = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741824 <= Ai {
		goto eH
	}
	Aj = Ai + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = Aj
	if Aj != 0 {
		goto eH
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
eH:
	if eZ != 0 {
		goto gr
	}
	d = b
	cT = bK
	cU = T
	cV = O
	fF = by
	cW = a0
	cX = bL
	cY = bM
	cZ = ab
	c0 = P
	c1 = Q
	c2 = R
	c3 = K
	c4 = L
	c5 = D
	c6 = i
	c7 = c
	c8 = h
	c9 = f
	da = g
	db = ah
	dc = mY
	dd = cP
	fG = ea
	bS = 0
	goto m
ft:
	RB = m.Env.PyObject_GetAttr(m, bP, B2)
	a = m.M
	a7 = RB
	goto fu
fv:
	B4 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < B4 {
		goto eI
	}
	B5 = B4 + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = B5
	if B5 != 0 {
		goto eI
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
eI:
	RC = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	RD = m.G12
	if RC == RD {
		goto kE
	}
	co = a7
	h1 = -2147483647
	h2 = af
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cn
	RE = *(*int32)(unsafe.Add(a, uint32(b)+324))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = RE
	RF = Fn5687(m, co, h2, h1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = RF
	RG = *(*int32)(unsafe.Add(a, uint32(b)+324))
	Fn5650(m, RG)
	a = m.M
	Ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = Ca
	Cb = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < Cb {
		goto eJ
	}
	Cc = Cb + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = Cc
	if Cc != 0 {
		goto eJ
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
eJ:
	Cd = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if Cd == 0 {
		h3 = Ca
		goto aB
	}
	np = 0
	Fn5735(m, Cd, np, np, cn)
	a = m.M
	nq = *(*int32)(unsafe.Add(a, uint32(b)+328))
	Ce = *(*int32)(unsafe.Add(a, uint32(nq)))
	if 1073741823 < Ce {
		goto eK
	}
	Cf = Ce + -1
	*(*int32)(unsafe.Add(a, uint32(nq))) = Cf
	if Cf != 0 {
		goto eK
	}
	m.Env.X_Py_Dealloc(m, nq)
	a = m.M
eK:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	h3 = np
	goto aB
kE:
	nm = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = nm
	fj = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	B6 = *(*int32)(unsafe.Add(a, uint32(nm)))
	if 1073741823 < B6 {
		goto kF
	}
	*(*int32)(unsafe.Add(a, uint32(nm))) = B6 + 1
kF:
	B7 = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < B7 {
		goto kG
	}
	*(*int32)(unsafe.Add(a, uint32(fj))) = B7 + 1
kG:
	nn = 2
	no = b + 176
	B8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < B8 {
		co = fj
		h1 = nn
		h2 = no
		goto bc
	}
	B9 = B8 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = B9
	if B9 != 0 {
		co = fj
		h1 = nn
		h2 = no
		goto bc
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	co = fj
	h1 = nn
	h2 = no
	goto bc
fp:
	nt = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = nt
	fl = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	Cq = *(*int32)(unsafe.Add(a, uint32(nt)))
	if 1073741823 < Cq {
		goto kH
	}
	*(*int32)(unsafe.Add(a, uint32(nt))) = Cq + 1
kH:
	Cr = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < Cr {
		goto kI
	}
	*(*int32)(unsafe.Add(a, uint32(fl))) = Cr + 1
kI:
	nu = 1
	nv = b + 228
	Cs = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < Cs {
		bQ = fl
		h5 = nu
		h6 = nv
		goto aA
	}
	Ct = Cs + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = Ct
	if Ct != 0 {
		bQ = fl
		h5 = nu
		h6 = nv
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	bQ = fl
	h5 = nu
	h6 = nv
	goto aA
fq:
	Cu = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < Cu {
		Cv = fm
		goto kJ
	}
	*(*int32)(unsafe.Add(a, uint32(fm))) = Cu + 1
	R0 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Cv = R0
kJ:
	R1 = m.Env.PyObject_Vectorcall(m, bQ, h6, h5, Cv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = R1
	R2 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	Fn5650(m, R2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	nw = *(*int32)(unsafe.Add(a, uint32(b)+324))
	Cw = *(*int32)(unsafe.Add(a, uint32(nw)))
	if 1073741823 < Cw {
		goto eL
	}
	Cx = Cw + -1
	*(*int32)(unsafe.Add(a, uint32(nw))) = Cx
	if Cx != 0 {
		goto eL
	}
	m.Env.X_Py_Dealloc(m, nw)
	a = m.M
eL:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 0
	Cy = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < Cy {
		goto eM
	}
	Cz = Cy + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = Cz
	if Cz != 0 {
		goto eM
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
eM:
	nx = *(*int32)(unsafe.Add(a, uint32(b)+296))
	CA = *(*int32)(unsafe.Add(a, uint32(nx)))
	if 1073741823 < CA {
		goto eN
	}
	CB = CA + -1
	*(*int32)(unsafe.Add(a, uint32(nx))) = CB
	if CB != 0 {
		goto eN
	}
	m.Env.X_Py_Dealloc(m, nx)
	a = m.M
eN:
	CC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = CC
	CD = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < CD {
		goto eO
	}
	CE = CD + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = CE
	if CE != 0 {
		goto eO
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
eO:
	CF = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if CF == 0 {
		cp = CC
		cq = gy
		cr = 0
		cs = 0
		goto g
	}
	h7 = 0
	Fn5735(m, CF, h7, h7, h7)
	a = m.M
	ny = *(*int32)(unsafe.Add(a, uint32(b)+332))
	CG = *(*int32)(unsafe.Add(a, uint32(ny)))
	if 1073741823 < CG {
		goto eP
	}
	CH = CG + -1
	*(*int32)(unsafe.Add(a, uint32(ny))) = CH
	if CH != 0 {
		goto eP
	}
	m.Env.X_Py_Dealloc(m, ny)
	a = m.M
eP:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = 0
	h8 = gy
	h9 = h7
	goto x
fo:
	So = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Fn5650(m, So)
	a = m.M
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cS
	Sp = *(*int32)(unsafe.Add(a, uint32(b)+324))
	Fn5650(m, Sp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = cS
	Sq = *(*int32)(unsafe.Add(a, uint32(b)+328))
	Fn5650(m, Sq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = cS
	Sr = *(*int32)(unsafe.Add(a, uint32(b)+308))
	Ss = *(*int32)(unsafe.Add(a, uint32(b)+304))
	St = *(*int32)(unsafe.Add(a, uint32(b)+300))
	Fn6015(m, eg, Sr, Ss, St)
	a = m.M
	Su = *(*int32)(unsafe.Add(a, uint32(b)+320))
	Fn5650(m, Su)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = cS
	Sv = *(*int32)(unsafe.Add(a, uint32(b)+316))
	Fn5650(m, Sv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = cS
	Sw = *(*int32)(unsafe.Add(a, uint32(b)+312))
	Fn5650(m, Sw)
	a = m.M
	Sx = m.G1
	Sy = *(*int32)(unsafe.Add(a, uint32(Sx)+uint32(_consts[230])))
	fn = Fn5736(m, Y, Sy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = fn
	C8 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < C8 {
		goto eQ
	}
	C9 = C8 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = C9
	if C9 != 0 {
		goto eQ
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
eQ:
	if fn == 0 {
		Dp = j
		Dq = k
		Dr = l
		Ds = n
		Dt = o
		Du = p
		Dv = q
		Dw = r
		Dx = s
		Dy = t
		Dz = u
		DA = v
		DB = w
		DC = x
		DD = y
		DE = z
		DF = cS
		DG = ea
		DH = A
		goto bv
	}
	Da = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < Da {
		goto eR
	}
	Db = Da + -1
	*(*int32)(unsafe.Add(a, uint32(fn))) = Db
	if Db != 0 {
		goto eR
	}
	m.Env.X_Py_Dealloc(m, fn)
	a = m.M
eR:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = 0
	fo = j
	fp = k
	fq = l
	fr = n
	fs = o
	ft = p
	fu = q
	fv = r
	fw = s
	fx = t
	fy = u
	fz = v
	fA = w
	fB = x
	fC = y
	fD = z
	fE = A
	goto bt
fm:
	Sg = m.Env.PyObject_IsTrue(m, aC)
	a = m.M
	nC = Sg
	goto fn
fk:
	SM = m.Env.PyObject_IsTrue(m, a8)
	a = m.M
	nG = SM
	goto fl
fi:
	nJ = 0
	DK = *(*int32)(unsafe.Add(a, uint32(is)))
	if !(DK <= 1073741823) {
		fH = b
		fI = fo
		fJ = T
		fK = O
		fL = fp
		fM = fq
		fN = fr
		fO = fs
		fP = ft
		fQ = fu
		fR = fv
		fS = fw
		fT = fx
		fU = fy
		fV = fz
		fW = fA
		fX = fB
		fY = fC
		fZ = fD
		f0 = ah
		f1 = nJ
		f2 = fE
		goto v
	}
	DL = DK + -1
	*(*int32)(unsafe.Add(a, uint32(is))) = DL
	if DL != 0 {
		fH = b
		fI = fo
		fJ = T
		fK = O
		fL = fp
		fM = fq
		fN = fr
		fO = fs
		fP = ft
		fQ = fu
		fR = fv
		fS = fw
		fT = fx
		fU = fy
		fV = fz
		fW = fA
		fX = fB
		fY = fC
		fZ = fD
		f0 = ah
		f1 = nJ
		f2 = fE
		goto v
	}
	m.Env.X_Py_Dealloc(m, is)
	a = m.M
	fH = b
	fI = fo
	fJ = T
	fK = O
	fL = fp
	fM = fq
	fN = fr
	fO = fs
	fP = ft
	fQ = fu
	fR = fv
	fS = fw
	fT = fx
	fU = fy
	fV = fz
	fW = fA
	fX = fB
	fY = fC
	fZ = fD
	f0 = ah
	f1 = nJ
	f2 = fE
	goto v
eS:
	ac = 0
	f3 = DX
	de = DY
	df = ac
	dg = ac
	dh = ac
	di = ac
	dj = ac
	dk = ac
	dl = ac
	dm = ac
	dn = ac
	do = ac
	dp = ac
	dq = ac
	dr = ac
	ds = ac
	dt = ac
	du = au
	dv = an
	dw = ac
	goto ak
fe:
	DW = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < DW {
		goto kK
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = DW + 1
kK:
	DX = an
	DY = 0
	goto eS
ff:
	S6 = m.Env.PyObject_GetAttr(m, l0, DN)
	a = m.M
	a9 = S6
	goto fg
fh:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = a9
	DQ = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < DQ {
		DR = a9
		goto kL
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = DQ + 1
	S7 = *(*int32)(unsafe.Add(a, uint32(b)+332))
	DR = S7
kL:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = DR
	nK = 0
	S8 = m.G1
	S9 = *(*int32)(unsafe.Add(a, uint32(S8)+uint32(_consts[316])))
	Ta = m.Env.PyObject_VectorcallMethod(m, S9, b+176, int32(-2147483646), nK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = Ta
	Tb = *(*int32)(unsafe.Add(a, uint32(b)+332))
	Fn5650(m, Tb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = nK
	DS = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < DS {
		goto eT
	}
	DT = DS + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = DT
	if DT != 0 {
		goto eT
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
eT:
	DU = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if DU == 0 {
		aE = nK
		aF = au
		aG = an
		aH = DP
		goto b
	}
	DV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = DV
	DX = DU
	DY = DV
	goto eS
fd:
	Tp = *(*int32)(unsafe.Add(a, uint32(d)+296))
	Fn5650(m, Tp)
	a = m.M
	nP = 0
	*(*int32)(unsafe.Add(a, uint32(d)+296)) = nP
	Tq = *(*int32)(unsafe.Add(a, uint32(d)+324))
	Fn5650(m, Tq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+324)) = nP
	Tr = *(*int32)(unsafe.Add(a, uint32(d)+328))
	Fn5650(m, Tr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+328)) = nP
	Fn6015(m, d2, bB, d3, bC)
	a = m.M
	fH = d
	fI = cT
	fJ = cU
	fK = cV
	fL = cW
	fM = cX
	fN = cY
	fO = cZ
	fP = c0
	fQ = c1
	fR = c2
	fS = c3
	fT = c4
	fU = c5
	fV = c6
	fW = c7
	fX = c8
	fY = c9
	fZ = da
	f0 = db
	f1 = dc
	f2 = dd
	goto v
fb:
	Tj = m.Env.PyObject_IsTrue(m, ba)
	a = m.M
	nN = Tj
	goto fc
fa:
	nR = m.G5
	*(*int32)(unsafe.Add(a, uint32(nR))) = Eu + 1
	dV = nR
	dW = fH
	bb = fI
	bc = fJ
	bd = fK
	be = nR
	bf = fL
	bg = fM
	bh = fN
	bi = fO
	bj = fP
	bk = fQ
	bl = fR
	bm = fS
	bn = fT
	bo = fU
	bp = fV
	bq = fW
	br = fX
	bs = fY
	bt = fZ
	bu = f0
	bv = f1
	bw = f2
	goto l
e9:
	EE = *(*int32)(unsafe.Add(a, uint32(iB)))
	if !(EE <= 1073741823) {
		dV = f3
		dW = b
		bb = de
		bc = T
		bd = O
		be = bD
		bf = df
		bg = dg
		bh = dw
		bi = dh
		bj = di
		bk = dj
		bl = dk
		bm = dl
		bn = dm
		bo = dn
		bp = do
		bq = dp
		br = dq
		bs = dr
		bt = ds
		bu = dt
		bv = du
		bw = dv
		goto l
	}
	EF = EE + -1
	*(*int32)(unsafe.Add(a, uint32(iB))) = EF
	if EF != 0 {
		dV = f3
		dW = b
		bb = de
		bc = T
		bd = O
		be = bD
		bf = df
		bg = dg
		bh = dw
		bi = dh
		bj = di
		bk = dj
		bl = dk
		bm = dl
		bn = dm
		bo = dn
		bp = do
		bq = dp
		br = dq
		bs = dr
		bt = ds
		bu = dt
		bv = du
		bw = dv
		goto l
	}
	m.Env.X_Py_Dealloc(m, iB)
	a = m.M
	dV = f3
	dW = b
	bb = de
	bc = T
	bd = O
	be = bD
	bf = df
	bg = dg
	bh = dw
	bi = dh
	bj = di
	bk = dj
	bl = dk
	bm = dl
	bn = dm
	bo = dn
	bp = do
	bq = dp
	br = dq
	bs = dr
	bt = ds
	bu = dt
	bv = du
	bw = dv
	goto l
}
