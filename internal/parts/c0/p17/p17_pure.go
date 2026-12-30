//go:build !arm64 && !amd64

package p17

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p16"
	"unsafe"
)

func Fn223(m *base.Module) {
	var a int32
	a = m.G1
	base.MemoryFill(m, 884160+a, int32(0), int32(109352))
	return
}
func Fn11095(m *base.Module, l0 int32) int32 {
	a := m.M
	var ao, sz, b, sA, gw, sB, sC, sD, gx, gy, cn, I, gz, gA, gB, gC int32
	var gD, gE, c3, sE, sF, sG, sH, c4, gF, c5, gG, sI, c6, sJ, gH, c7 int32
	var sK, gI, c8, gJ, gK, c9, gL, gM, da, r, aW, gN, gO, db, sL, sM int32
	var aH, co, ap, sN, sO, gP, gQ, sP, gR, gS, dc, aX, sQ, sR, dd, cp int32
	var de, df, cq, cr, dg, dh, cs, di, sS, sT, gT, gU, ct, sU, cu, gV int32
	var gW, sV, gX, gY, dj, cv, gZ, sW, g0, g1, g2, g3, g4, g5, g6, g7 int32
	var dk, dl, sX, sY, sZ, g8, s0, g9, dm, s1, ha, aY, s2, hb, s3, hc int32
	var s4, hd, s5, he, aZ, s6, s7, hf, a0, hg, hh, hi, hj, s8, s9, hk int32
	var ta, tb, hl, tc, a1, a2, hm, hn, ho, hp, hq, td, hr, te, tf, tg int32
	var th, hs, dn, ti, tj, tk, tl, ht, do, tm, tn, hu, hv, to, tp, hw int32
	var tq, hx, tr, hy, ts, hz, tt, hA, tu, hB, J, tv, a3, tw, tx, cw int32
	var hC, hD, hE, ty, tz, tA, dp, hF, hG, aI, tB, tC, cx, hH, hI, hJ int32
	var tD, tE, tF, dq, hK, hL, aJ, tG, tH, cy, hM, hN, hO, tI, tJ, tK int32
	var dr, hP, hQ, aK, a4, tL, tM, ds, hR, tN, tO, tP, dt, hS, hT, du int32
	var tQ, tR, tS, tT, tU, tV, tW, cz, tX, tY, tZ, t0, hU, t1, t2, t3 int32
	var t4, dv, t5, t6, t7, t8, t9, dw, ua, a5, ub, uc, aq, dx, hV, ud int32
	var hW, aL, dy, ue, uf, ug, hX, hY, dz, hZ, h0, dA, uh, a6, ui, uj int32
	var ar, dB, uk, h1, aM, dC, ul, um, un, h2, h3, dD, h4, h5, dE, uo int32
	var a7, up, uq, as, dF, ur, h6, aN, dG, us, ut, uu, h7, h8, dH, h9 int32
	var ia, dI, uv, a8, uw, ux, at, dJ, uy, ib, aO, dK, uz, uA, uB, ic int32
	var id, dL, ie, ig, dM, uC, K, uD, uE, au, dN, uF, ih, aP, ii, uG int32
	var uH, uI, ij, ik, cA, il, im, uJ, uK, aQ, in, io, uL, uM, uN, L int32
	var dO, uO, ip, uP, iq, uQ, uR, av, ir, is, uS, uT, N, uU, it, uV int32
	var iu, uW, uX, dP, iv, iw, uY, aR, ix, iy, iz, iA, iB, dQ, iC, iD int32
	var dR, iE, uZ, u0, u1, iF, iG, u2, u3, O, u4, iH, u5, iI, u6, u7 int32
	var dS, iJ, iK, u8, dT, u, iL, iM, dU, iN, iO, iP, u9, iQ, x, iR int32
	var dV, iS, iT, iU, dW, y, cB, iV, iW, va, l, iX, vb, vc, iY, iZ int32
	var vd, ve, vf, cC, vg, vh, i0, i1, vi, vj, vk, cD, vl, vm, i2, i3 int32
	var vn, vo, vp, cE, vq, vr, i4, i5, vs, vt, vu, cF, vv, vw, i6, i7 int32
	var vx, vy, vz, cG, vA, vB, i8, dX, vC, vD, vE, aw, vF, i9, ja, vG int32
	var vH, vI, jb, jc, jd, je, dY, jf, jg, jh, ji, jj, vJ, vK, P, vL int32
	var jk, vM, jl, vN, vO, dZ, jm, jn, vP, d0, v, jo, jp, d1, jq, jr int32
	var js, vQ, jt, ju, o, d2, jv, jw, jx, d3, jy, jz, vR, n, s, cH int32
	var jA, vS, vT, jB, jC, vU, vV, vW, cI, vX, vY, jD, jE, vZ, v0, v1 int32
	var cJ, v2, v3, jF, jG, v4, v5, v6, cK, v7, v8, jH, jI, v9, wa, wb int32
	var cL, wc, wd, jJ, d4, we, wf, wg, ax, wh, jK, jL, wi, wj, wk, jM int32
	var jN, jO, jP, d5, jQ, jR, jS, jT, jU, jV, a9, wl, wm, wn, wo, ay int32
	var wp, jW, jX, wq, wr, ws, jY, jZ, j0, j1, ba, wt, wu, wv, ww, az int32
	var wx, j2, j3, wy, wz, wA, j4, j5, wB, wC, Q, wD, j6, wE, j7, wF int32
	var wG, d6, j8, j9, d7, ka, d8, wH, wI, R, wJ, kb, wK, kc, wL, wM int32
	var aA, kd, ke, wN, p, d9, kf, kg, kh, ki, kj, kk, kl, km, wO, ea int32
	var i, bb, kn, ko, wP, kp, wQ, h, wR, kq, wS, wT, kr, ks, wU, wV int32
	var wW, kt, wX, wY, wZ, w0, ku, cM, w1, w2, S, w3, kv, w4, kw, w5 int32
	var w6, A, kx, ky, w7, kz, w8, kA, w9, xa, T, kB, kC, xb, xc, xd int32
	var kD, xe, xf, kE, kF, kG, kH, kI, bc, xg, xh, xi, xj, U, xk, xl int32
	var xm, xn, kJ, xo, xp, kK, kL, kM, kN, kO, bd, xq, xr, xs, xt, B int32
	var xu, xv, eb, kP, xw, xx, xy, kQ, xz, xA, kR, kS, kT, kU, be, xB int32
	var xC, xD, xE, V, kV, xF, xG, xH, xI, kW, xJ, xK, kX, kY, kZ, k0 int32
	var bf, xL, xM, xN, xO, W, k1, xP, xQ, xR, xS, k2, xT, xU, k3, k4 int32
	var k5, k6, bg, xV, xW, xX, xY, X, k7, xZ, x0, x1, x2, k8, x3, x4 int32
	var k9, la, lb, lc, bh, x5, x6, x7, x8, Y, ld, x9, ya, yb, yc, le int32
	var yd, ye, lf, lg, lh, li, bi, yf, yg, yh, yi, t, lj, yj, ec, yk int32
	var yl, lk, ym, yn, ll, yo, yp, yq, yr, ys, lm, yt, yu, ln, lo, lp int32
	var lq, bj, yv, yw, yx, yy, Z, lr, yz, yA, yB, yC, ls, yD, yE, lt int32
	var lu, lv, lw, bk, yF, yG, yH, yI, aa, lx, yJ, yK, yL, yM, ly, yN int32
	var yO, lz, lA, lB, lC, bl, yP, yQ, yR, yS, ab, lD, yT, yU, yV, yW int32
	var lE, yX, yY, lF, lG, lH, lI, bm, yZ, y0, y1, y2, C, lJ, y3, y4 int32
	var ed, lK, y5, y6, y7, lL, y8, y9, lM, lN, lO, lP, bn, za, zb, zc int32
	var zd, ac, lQ, ze, zf, zg, zh, lR, zi, zj, lS, lT, lU, lV, bo, zk int32
	var zl, zm, zn, ad, lW, zo, zp, zq, zr, lX, zs, zt, lY, lZ, l1, l2 int32
	var bp, zu, zv, zw, zx, D, l3, zy, zz, ee, l4, zA, zB, zC, l5, zD int32
	var zE, l6, l7, l8, l9, bq, zF, zG, zH, zI, ae, ma, zJ, zK, zL, zM int32
	var mb, zN, zO, mc, md, me, mf, br, zP, zQ, zR, zS, af, mg, zT, zU int32
	var zV, zW, mh, zX, zY, mi, mj, mk, ml, mm, bs, zZ, z0, z1, z2, aS int32
	var z3, z4, z5, aB, mn, mo, mp, z6, z7, z8, mq, z9, Aa, mr, ms, mt int32
	var mu, bt, Ab, Ac, Ad, Ae, ag, mv, Af, Ag, Ah, Ai, mw, Aj, Ak, mx int32
	var my, mz, mA, bu, Al, Am, An, Ao, ah, mB, Ap, Aq, Ar, As, mC, At int32
	var Au, mD, mE, mF, mG, bv, Av, Aw, Ax, Ay, ai, mH, Az, AA, AB, AC int32
	var mI, AD, AE, mJ, mK, mL, mM, bw, AF, AG, AH, AI, aj, mN, AJ, q int32
	var AK, AL, AM, mO, AN, AO, mP, mQ, mR, mS, bx, AP, AQ, AR, AS, ak int32
	var mT, AT, AU, AV, AW, mU, AX, AY, mV, mW, mX, mY, by, AZ, A0, A1 int32
	var A2, al, mZ, A3, A4, A5, A6, m0, A7, A8, m1, m2, m3, m4, bz, A9 int32
	var Ba, Bb, Bc, am, m5, Bd, Be, Bf, Bg, m6, Bh, Bi, m7, m8, m9, na int32
	var Bj, cN, Bk, Bl, aC, Bm, nb, nc, Bn, Bo, Bp, nd, ne, nf, ng, nh int32
	var ni, ef, nj, nk, nl, Bq, Br, bA, cO, cP, Bs, nm, Bt, nn, Bu, Bv int32
	var aD, eg, no, np, nq, nr, ns, nt, nu, aE, nv, bB, an, cQ, eh, nw int32
	var nx, ei, ny, nz, Bw, c, ej, nA, Bx, By, Bz, cR, nB, nC, BA, BB int32
	var nD, nE, nF, BC, BD, nG, nH, BE, BF, BG, nI, BH, BI, BJ, BK, nJ int32
	var nK, BL, BM, BN, nL, BO, BP, BQ, BR, nM, nN, BS, BT, BU, nO, BV int32
	var BW, BX, BY, nP, nQ, nR, bC, BZ, B0, B1, B2, ek, B3, B4, B5, el int32
	var nS, B6, B7, B8, nT, nU, B9, Ca, nV, nW, em, nX, nY, en, bD, Cb int32
	var Cc, Cd, Ce, eo, Cf, Cg, Ch, Ci, nZ, n0, Cj, Ck, n1, n2, ep, n3 int32
	var n4, eq, bE, Cl, Cm, Cn, Co, er, Cp, Cq, Cr, es, n5, Cs, Ct, Cu int32
	var n6, n7, Cv, Cw, n8, n9, et, oa, ob, eu, bF, Cx, Cy, Cz, CA, ev int32
	var CB, CC, CD, CE, oc, od, CF, CG, oe, of, ew, og, oh, ex, bG, CH int32
	var CI, CJ, CK, ey, CL, CM, CN, CO, oi, oj, CP, CQ, ok, ol, ez, om int32
	var on, eA, bH, CR, CS, CT, CU, eB, CV, CW, CX, CY, oo, op, CZ, C0 int32
	var oq, or, eC, os, ot, eD, bI, C1, C2, C3, C4, eE, C5, C6, C7, C8 int32
	var ou, ov, C9, Da, ow, ox, eF, oy, oz, eG, bJ, Db, Dc, Dd, De, eH int32
	var Df, Dg, Dh, Di, oA, oB, Dj, Dk, oC, oD, eI, oE, oF, eJ, bK, Dl int32
	var Dm, Dn, Do, eK, Dp, Dq, Dr, Ds, oG, oH, Dt, Du, oI, oJ, eL, oK int32
	var oL, eM, bL, Dv, Dw, Dx, Dy, eN, Dz, DA, DB, DC, oM, oN, DD, DE int32
	var oO, oP, eO, oQ, oR, eP, bM, DF, DG, DH, DI, eQ, DJ, DK, DL, eR int32
	var oS, DM, DN, DO, oT, oU, DP, DQ, oV, oW, eS, oX, oY, eT, bN, DR int32
	var DS, DT, DU, eU, DV, DW, DX, DY, oZ, o0, DZ, D0, o1, o2, eV, o3 int32
	var o4, eW, bO, D1, D2, D3, D4, eX, D5, D6, D7, D8, o5, o6, D9, Ea int32
	var o7, o8, eY, o9, pa, eZ, bP, Eb, Ec, Ed, Ee, e0, Ef, Eg, Eh, Ei int32
	var pb, pc, Ej, Ek, pd, pe, e1, pf, pg, e2, bQ, El, Em, En, Eo, e3 int32
	var Ep, Eq, Er, Es, ph, pi, Et, Eu, pj, pk, e4, pl, pm, e5, bR, Ev int32
	var Ew, Ex, Ey, e6, Ez, EA, EB, EC, pn, po, ED, EE, pp, pq, e7, pr int32
	var ps, e8, bS, EF, EG, EH, EI, e9, EJ, EK, EL, EM, pt, pu, EN, EO int32
	var pv, pw, fa, px, py, fb, bT, EP, EQ, ER, ES, fc, ET, EU, EV, EW int32
	var pz, pA, EX, EY, pB, pC, fd, pD, pE, fe, bU, EZ, E0, E1, E2, ff int32
	var E3, E4, E5, E6, pF, pG, E7, E8, pH, pI, fg, pJ, pK, fh, bV, E9 int32
	var Fa, Fb, Fc, fi, Fd, Fe, Ff, Fg, pL, pM, Fh, Fi, pN, pO, fj, pP int32
	var pQ, fk, bW, Fj, Fk, Fl, Fm, fl, Fn, Fo, Fp, Fq, pR, pS, Fr, Fs int32
	var pT, pU, fm, pV, pW, fn, bX, Ft, Fu, Fv, Fw, fo, Fx, Fy, Fz, FA int32
	var pX, pY, FB, FC, pZ, p0, fp, p1, p2, fq, bY, FD, FE, FF, FG, fr int32
	var FH, FI, FJ, FK, p3, p4, FL, FM, p5, p6, fs, p7, p8, ft, bZ, FN int32
	var FO, FP, FQ, fu, FR, FS, FT, FU, p9, qa, FV, FW, qb, qc, fv, qd int32
	var qe, fw, b0, FX, FY, FZ, F0, fx, F1, F2, F3, F4, qf, qg, F5, F6 int32
	var qh, qi, fy, qj, qk, fz, b1, F7, F8, F9, Ga, fA, Gb, Gc, Gd, Ge int32
	var ql, qm, Gf, Gg, qn, qo, fB, qp, qq, fC, b2, Gh, Gi, Gj, Gk, fD int32
	var Gl, Gm, Gn, Go, qr, qs, Gp, Gq, qt, qu, fE, qv, qw, fF, b3, Gr int32
	var Gs, Gt, Gu, fG, Gv, Gw, Gx, Gy, qx, qy, Gz, GA, qz, qA, fH, qB int32
	var qC, fI, b4, GB, GC, GD, GE, fJ, GF, GG, GH, GI, qD, qE, GJ, GK int32
	var qF, qG, fK, qH, qI, fL, b5, GL, GM, GN, GO, fM, GP, GQ, GR, GS int32
	var qJ, qK, GT, GU, qL, qM, fN, qN, qO, fO, b6, GV, GW, GX, GY, fP int32
	var GZ, G4, Ha, Hb, qP, qQ, Hc, Hd, qR, qS, fQ, qT, qU, fR, b7, He int32
	var Hf, Hg, Hh, fS, Hi, Hj, Hk, fT, qV, Hl, Hm, Hn, qW, qX, Ho, Hp int32
	var qY, qZ, fU, q0, q1, fV, b8, Hq, Hr, Hs, Ht, fW, Hu, Hv, Hw, Hx int32
	var q2, q3, Hy, Hz, q4, q5, fX, q6, q7, fY, b9, HA, HB, HC, HD, fZ int32
	var HE, HF, HG, HH, q8, q9, HI, HJ, ra, rb, f0, rc, rd, f1, ca, HK int32
	var HL, HM, HN, f2, HO, HP, HQ, HR, re, rf, HS, HT, rg, rh, f3, ri int32
	var rj, f4, cb, HU, HV, HW, HX, f5, HY, HZ, H0, f6, rk, H1, H2, H3 int32
	var rl, rm, H4, H5, rn, ro, f7, rp, rq, f8, cc, H6, H7, H8, H9, f9 int32
	var Ia, Ib, Ic, Id, rr, rs, Ie, If, rt, ru, ga, rv, rw, gb, cd, Ig int32
	var Ih, Ii, Ij, gc, Ik, Il, Im, In, rx, ry, Io, Ip, rz, rA, gd, rB int32
	var rC, ge, ce, Iq, Ir, Is, It, gf, Iu, Iv, Iw, Ix, rD, rE, Iy, Iz int32
	var rF, rG, gg, rH, rI, gh, cf, IA, IB, IC, ID, gi, IE, IF, IG, gj int32
	var rJ, IH, II, IJ, rK, rL, IK, IL, rM, rN, gk, rO, rP, rQ, IM, cS int32
	var IN, cg, gl, IO, rR, rS, IP, IQ, IR, IS, gm, rT, rU, rV, rW, rX int32
	var rY, rZ, r0, r1, aT, r2, r3, IT, IU, IV, r4, r5, j, k, r6, r7 int32
	var r8, r9, aU, aV, sa, w, ch, ci, sb, sc, IW, IX, IY, sd, se, sf int32
	var sg, sh, si, E, F, G, sj, d, e, f, g, cT, sk, sl, cj, ck int32
	var cl, cm, IZ, gn, gp, gq, gr, gs, cU, cV, cW, cX, cY, sm, sn, aF int32
	var z, cZ, c0, aG, c1, so, sp, sq, sr, ss, st, I0, su, I1, I2, gt int32
	var sv, c2, I3, sw, sx, I4, I5, I6, I7, H, I8, I9, sy, gu, gv int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = sI, vF, wh, wp, wx, xk, xu, xF, xP, xZ, x9, yj, yz, yJ, yT, y3
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ze, zo, zy, zJ, zT, z3, Af, Ap, Az, AJ, AT, A3, Bd, Bm, B3, Cf
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Cp, CB, CL, CV, C5, Df, Dp, Dz, DJ, DV, D5, Ef, Ep, Ez, EJ, ET
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = E3, Fd, Fn, Fx, FH, FR, F1, Gb, Gl, Gv, GF, GP, GZ, Hi, Hu, HE
	_, _, _, _, _, _, _ = HO, HY, Ia, Ik, Iu, IE, IO
	ao = 0
	sz = m.G0
	b = sz - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ao
	sA = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(sA)+uint32(_consts[0])))
	if gw == ao {
		goto bP
	}
	if gw == l0 {
		gu = b
		gv = ao
		goto r
	}
	sB = m.G1
	sC = m.G6
	sD = *(*int32)(unsafe.Add(a, uint32(sC)))
	m.Env.PyErr_SetString(m, sD, sB+120465)
	a = m.M
	gu = b
	gv = -1
r:
	m.G0 = gu + 272
	return gv
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0
	gx = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gx {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = gx + 1
bQ:
	gy = m.G1
	*(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[0]))) = l0
	cn = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[1]))) = cn
	I = 1
	if cn == 0 {
		E = I
		goto d
	}
	gz = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < gz {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = gz + 1
bR:
	gA = m.G1
	gB = m.Env.PyImport_AddModuleRef(m, gA+24444)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[2]))) = gB
	if gB == 0 {
		E = I
		goto d
	}
	gC = m.G1
	gD = m.Env.PyImport_AddModuleRef(m, gC+78359)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[3]))) = gD
	if gD == 0 {
		E = I
		goto d
	}
	gE = 0
	c3 = m.G1
	sE = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[0])))
	sF = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[2])))
	sG = m.Env.PyObject_SetAttrString(m, sE, c3+104043, sF)
	a = m.M
	if sG < gE {
		F = gE
		G = I
		goto e
	}
	sH = m.G7
	c4 = *(*int32)(unsafe.Add(a, uint32(sH)))
	if c4&-65536 == 51314688 {
		goto s
	}
	gF = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(c4) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(c4)>>(uint(gF)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	c5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c5 + 44977
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c5 + 60639
	gG = b + 64
	sI = m.Env.PyOS_snprintf(m, gG, int32(200), c5+90976, b+gF)
	a = m.M
	c6 = 0
	sJ = m.Env.PyErr_WarnEx(m, c6, gG, int32(1))
	a = m.M
	if c6 <= sJ {
		goto s
	}
	gH = 0
	d = c6
	e = 1
	f = gH
	g = gH
a:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cT == 0 {
		goto m
	}
	sk = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < sk {
		goto m
	}
	sl = sk + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = sl
	if sl != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
m:
	cj = d
	ck = e
	cl = g
	cm = f
i:
	IZ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	gn = cj
	gp = ck
	gq = IZ
	gr = cl
	gs = cm
bS:
	if gq == 0 {
		aF = gn
		z = b
		cZ = gp
		c0 = gr
		aG = gs
		goto n
	}
	cU = gn
	cV = gp
	cW = gq
	cX = gr
	cY = gs
bT:
	sm = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < sm {
		aF = cU
		z = b
		cZ = cV
		c0 = cX
		aG = cY
		goto n
	}
	sn = sm + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = sn
	if sn != 0 {
		aF = cU
		z = b
		cZ = cV
		c0 = cX
		aG = cY
		goto n
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
	aF = cU
	z = b
	cZ = cV
	c0 = cX
	aG = cY
n:
	c1 = *(*int32)(unsafe.Add(a, uint32(z)+40))
	if c1 == 0 {
		goto o
	}
	so = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < so {
		goto o
	}
	sp = so + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = sp
	if sp != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
o:
	if aG == 0 {
		goto p
	}
	sq = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < sq {
		goto p
	}
	sr = sq + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = sr
	if sr != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
p:
	if aF == 0 {
		goto q
	}
	ss = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ss {
		goto q
	}
	st = ss + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = st
	if st != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
q:
	I0 = m.G1
	su = *(*int32)(unsafe.Add(a, uint32(I0)+uint32(_consts[0])))
	if su == 0 {
		goto bU
	}
	I1 = m.G1
	I2 = *(*int32)(unsafe.Add(a, uint32(I1)+uint32(_consts[1])))
	if c0^1|base.B2i32(I2 == 0) != 0 {
		c2 = su
		goto bV
	}
	gt = m.G1
	Fn11106(m, gt+44972, cZ, gt+2201)
	a = m.M
	sv = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[0])))
	if sv == 0 {
		H = z
		goto f
	}
	c2 = sv
bV:
	I3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(I3)+uint32(_consts[0]))) = 0
	sw = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < sw {
		H = z
		goto f
	}
	sx = sw + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = sx
	if sx != 0 {
		H = z
		goto f
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
	H = z
f:
	I8 = m.G1
	I9 = *(*int32)(unsafe.Add(a, uint32(I8)+uint32(_consts[0])))
	if I9 != 0 {
		goto bW
	}
	sy = -1
bX:
	gu = H
	gv = sy
	goto r
e:
	sj = 0
	d = F
	e = G
	f = sj
	g = sj
	goto a
d:
	F = 0
	G = E
	goto e
s:
	c7 = 0
	sK = m.G1
	gI = m.Env.PyTuple_New(m, c7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(sK)+uint32(_consts[4]))) = gI
	if gI == c7 {
		F = c7
		G = I
		goto e
	}
	c8 = 0
	gJ = m.G1
	gK = m.Env.PyBytes_FromStringAndSize(m, gJ+122975, c8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[5]))) = gK
	if gK == c8 {
		F = c8
		G = I
		goto e
	}
	c9 = 0
	gL = m.G1
	gM = m.Env.PyUnicode_FromStringAndSize(m, gL+122975, c9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[6]))) = gM
	if gM == c9 {
		F = c9
		G = I
		goto e
	}
	da = 0
	r = m.Env.PyBytes_FromStringAndSize(m, da, int32(10532))
	a = m.M
	if r == da {
		F = da
		G = I
		goto e
	}
	aW = r + 16
	gN = 0
	gO = gN
	db = gN
bY:
	sL = m.G1
	sM = int32(*(*uint8)(unsafe.Add(a, uint32(sL+518096+db))))
	aH = gO
	co = sM | 65280
	ap = db + 1
bZ:
	if co&1 == 0 {
		goto b0
	}
	sN = m.G1
	sO = int32(*(*uint8)(unsafe.Add(a, uint32(sN+518096+ap))))
	*(*uint8)(unsafe.Add(a, uint32(aW+aH))) = uint8(sO)
	gP = 1
	cq = aH + gP
	cr = ap + gP
b1:
	if 10532 <= uint32(cq) {
		goto b2
	}
	if co&512 == 0 {
		gO = cq
		db = cr
		goto bY
	}
	aH = cq
	co = int32(uint32(co) >> 1)
	ap = cr
	goto bZ
b2:
	if cr != 5800 {
		goto b3
	}
	dg = 0
	dh = dg
	cs = dg
	di = dg
b4:
	sS = m.G1
	sT = int32(*(*uint8)(unsafe.Add(a, uint32(sS+516400+cs))))
	gT = sT & 63
	gU = 0
	ct = m.Env.PyUnicode_DecodeUTF8(m, aW+dh, gT, gU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ct
	if ct == gU {
		cu = ct
		goto t
	}
	if uint32(di) < 36 {
		cu = ct
		goto t
	}
	m.Env.PyUnicode_InternInPlace(m, b+64)
	a = m.M
	sU = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cu = sU
t:
	if cu != 0 {
		goto b5
	}
	gV = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gV {
		goto u
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gW
	if gW != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	F = 0
	G = 1
	goto e
b0:
	gQ = ap + 2
	sP = m.G1
	gR = sP + 518096 + ap
	gS = int32(*(*int8)(unsafe.Add(a, uint32(gR))))
	dc = gS & 255
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(gR+1))))
	if gS <= -1 {
		goto b6
	}
	dd = gQ
	cp = aX
	de = dc
v:
	df = cp + 3
	if df == 0 {
		goto b7
	}
	base.MemoryCopy(m, aW+aH, aW+(aH-(de+cp))+-3, df)
b7:
	cq = df + aH
	cr = dd
	goto b1
b6:
	if !(base.I32_extend8_s(aX) < 0) {
		dd = gQ
		cp = aX & 31
		de = aX<<2&384 + dc
		goto v
	}
	sQ = m.G1
	sR = int32(*(*uint8)(unsafe.Add(a, uint32(sQ+518096+ap+2))))
	dd = ap + 3
	cp = sR
	de = aX<<7&16256 + dc
	goto v
w:
	si = 0
	d = sh
	e = sd
	f = si
	g = si
	goto a
x:
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	F = 0
	G = sg
	goto e
b3:
	IW = m.G1
	IX = m.G6
	IY = *(*int32)(unsafe.Add(a, uint32(IX)))
	m.Env.PyErr_SetString(m, IY, IW+89267)
	a = m.M
	sd = 1
	se = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < se {
		sh = 0
		goto w
	}
	sf = se + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = sf
	if sf != 0 {
		sh = 0
		goto w
	}
	sg = sd
	goto x
b8:
	dj = gX
	cv = -272
b9:
	gZ = m.G1
	sW = int32(*(*uint16)(unsafe.Add(a, uint32(gZ+517824+cv+272))))
	g0 = sW & 511
	g1 = m.Env.PyBytes_FromStringAndSize(m, aW+dj, g0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gZ+969668+cv+2084))) = g1
	if g1 != 0 {
		goto ca
	}
	g2 = 1
	g3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < g3 {
		sb = 0
		goto y
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = g4
	if g4 != 0 {
		sb = 0
		goto y
	}
	sg = g2
	goto x
b5:
	sV = m.G1
	*(*int32)(unsafe.Add(a, uint32(sV+969668+cs+396))) = cu
	gX = dh + gT
	gY = di + 1
	if gY != 354 {
		dh = gX
		cs = cs + 4
		di = gY
		goto b4
	}
	goto b8
y:
	sc = 0
	d = sc
	e = g2
	f = sb
	g = sc
	goto a
cb:
	g6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < g6 {
		goto z
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = g7
	if g7 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
z:
	dk = 396
cc:
	dl = 1
	sX = m.G1
	sY = *(*int32)(unsafe.Add(a, uint32(sX+969668+dk)))
	sZ = m.Env.PyObject_Hash(m, sY)
	a = m.M
	if sZ == -1 {
		E = dl
		goto d
	}
	g8 = dk + 4
	if g8 != 2084 {
		dk = g8
		goto cc
	}
	s0 = m.G1
	g9 = m.Env.PyFloat_FromDouble(m, float64(1000))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[7]))) = g9
	if g9 == 0 {
		E = dl
		goto d
	}
	dm = 0
	s1 = m.G1
	ha = m.Env.PyLong_FromLong(m, dm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s1)+uint32(_consts[8]))) = ha
	if ha == dm {
		F = dm
		G = dl
		goto e
	}
	aY = 1
	s2 = m.G1
	hb = m.Env.PyLong_FromLong(m, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s2)+uint32(_consts[9]))) = hb
	if hb == 0 {
		E = aY
		goto d
	}
	s3 = m.G1
	hc = m.Env.PyLong_FromLong(m, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[10]))) = hc
	if hc == 0 {
		E = aY
		goto d
	}
	s4 = m.G1
	hd = m.Env.PyLong_FromLong(m, int32(1024))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s4)+uint32(_consts[11]))) = hd
	if hd == 0 {
		E = aY
		goto d
	}
	s5 = m.G1
	he = m.Env.PyLong_FromLong(m, int32(262144))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s5)+uint32(_consts[12]))) = he
	if he == 0 {
		E = aY
		goto d
	}
	aZ = 0
	s6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if s6 != 0 {
		w = aZ
		goto c
	}
	s7 = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = s7
	hf = 1
	a0 = m.Env.PyTuple_Pack(m, hf, b)
	a = m.M
	if a0 == 0 {
		goto cd
	}
	hg = m.G1
	hh = Fn11096(m, 0, hg+835872, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[13]))) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < hi {
		hk = hh
		goto ce
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = hj
	if hj != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
cf:
	s8 = m.G1
	s9 = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[13])))
	hk = s9
ce:
	if hk != 0 {
		goto cg
	}
cd:
	ta = m.Env.PyErr_Occurred(m)
	a = m.M
	if ta != 0 {
		ch = aZ
		ci = hf
		goto h
	}
cg:
	tb = m.Env.PyErr_Occurred(m)
	a = m.M
	if tb != 0 {
		w = aZ
		goto c
	}
	hl = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if hl == 0 {
		goto j
	}
	tc = m.G1
	a1 = m.Env.PyUnicode_FromStringAndSize(m, tc+112165, int32(9))
	a = m.M
	if a1 == 0 {
		goto j
	}
	a2 = m.Env.PyObject_GetItem(m, hl, a1)
	a = m.M
	hm = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < hm {
		goto A
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = hn
	if hn != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
A:
	if a2 == 0 {
		goto j
	}
	ho = m.Env.PyObject_IsTrue(m, a2)
	a = m.M
	hp = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < hp {
		goto B
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = hq
	if hq != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
B:
	if ho == -1 {
		goto j
	}
	td = m.G1
	*(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[14]))) = ho
ch:
	tg = m.G1
	th = *(*int32)(unsafe.Add(a, uint32(tg)+uint32(_consts[15])))
	if th == 0 {
		goto C
	}
	hs = 0
	dn = m.G1
	ti = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[0])))
	tj = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[16])))
	tk = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[17])))
	tl = m.Env.PyObject_SetAttr(m, ti, tj, tk)
	a = m.M
	if hs <= tl {
		goto C
	}
	ht = 1
	d = 0
	e = ht
	f = hs
	g = ht
	goto a
ca:
	g5 = cv + 4
	if g5 != 0 {
		dj = dj + g0
		cv = g5
		goto b9
	}
	goto cb
h:
	d = ch
	e = ci
	f = 0
	g = 1
	goto a
c:
	ch = w
	ci = 1
	goto h
j:
	hr = 1
	te = m.G1
	*(*int32)(unsafe.Add(a, uint32(te)+uint32(_consts[14]))) = hr
	tf = m.Env.PyErr_Occurred(m)
	a = m.M
	if tf != 0 {
		ch = aZ
		ci = hr
		goto h
	}
	goto ch
C:
	do = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if do == 0 {
		w = aZ
		goto c
	}
	tm = m.G1
	tn = m.Env.PyDict_GetItemString(m, do, tm+44977)
	a = m.M
	if tn != 0 {
		goto ci
	}
	hu = 0
	hv = m.G1
	to = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[0])))
	tp = m.Env.PyDict_SetItemString(m, do, hv+44977, to)
	a = m.M
	if tp < hu {
		w = hu
		goto c
	}
ci:
	hw = 0
	tq = Fn11097(m)
	a = m.M
	if tq < hw {
		w = hw
		goto c
	}
	hx = 0
	tr = Fn11098(m)
	a = m.M
	if tr < hx {
		w = hx
		goto c
	}
	hy = 0
	ts = Fn11099(m)
	a = m.M
	if ts < hy {
		w = hy
		goto c
	}
	hz = 0
	tt = Fn11100(m)
	a = m.M
	if tt < hz {
		w = hz
		goto c
	}
	hA = 0
	tu = Fn11101(m)
	a = m.M
	if tu < hA {
		w = hA
		goto c
	}
	hB = 0
	J = 1
	tv = Fn11102(m)
	a = m.M
	if !(hB <= tv) {
		d = hB
		e = 1
		f = 0
		g = J
		goto a
	}
	a3 = 0
	tw = m.G1
	tx = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[18])))
	cw = Fn11103(m, tx, a3, a3, a3, a3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cw
	hC = 5
	if cw == 0 {
		d = a3
		e = hC
		f = 0
		g = J
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cw
	hD = 0
	hE = m.G1
	ty = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[1])))
	tz = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[18])))
	tA = m.Env.PyDict_SetItem(m, ty, tz, cw)
	a = m.M
	if !(hD <= tA) {
		d = 0
		e = hC
		f = hD
		g = J
		goto a
	}
	dp = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hF = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < hF {
		goto D
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = hG
	if hG != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
D:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aI
	tB = m.G1
	tC = *(*int32)(unsafe.Add(a, uint32(tB)+uint32(_consts[19])))
	cx = Fn11103(m, tC, aI, aI, aI, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cx
	hH = 6
	if cx == 0 {
		d = aI
		e = hH
		f = 0
		g = J
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cx
	hI = 0
	hJ = m.G1
	tD = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[1])))
	tE = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[19])))
	tF = m.Env.PyDict_SetItem(m, tD, tE, cx)
	a = m.M
	if !(hI <= tF) {
		d = 0
		e = hH
		f = hI
		g = J
		goto a
	}
	dq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hK = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < hK {
		goto E
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = hL
	if hL != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
E:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aJ
	tG = m.G1
	tH = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[20])))
	cy = Fn11103(m, tH, aJ, aJ, aJ, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cy
	hM = 7
	if cy == 0 {
		d = aJ
		e = hM
		f = 0
		g = J
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cy
	hN = 0
	hO = m.G1
	tI = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[1])))
	tJ = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[20])))
	tK = m.Env.PyDict_SetItem(m, tI, tJ, cy)
	a = m.M
	if !(hN <= tK) {
		d = 0
		e = hM
		f = hN
		g = J
		goto a
	}
	dr = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hP = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < hP {
		goto F
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = hQ
	if hQ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
F:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aK
	a4 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn11104(m, a4, b+60, b+52, b+48)
	a = m.M
	tL = m.G1
	tM = *(*int32)(unsafe.Add(a, uint32(tL)+uint32(_consts[21])))
	ds = Fn11103(m, tM, aK, aK, aK, aK)
	a = m.M
	if ds == aK {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ds
	hR = m.G1
	tN = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[1])))
	tO = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[21])))
	tP = m.Env.PyDict_SetItem(m, tN, tO, ds)
	a = m.M
	if tP < 0 {
		goto G
	}
	dt = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hS = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < hS {
		goto H
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = hT
	if hT != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
H:
	du = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = du
	tQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11094(m, tQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = du
	tR = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn11094(m, tR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = du
	tS = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn11094(m, tS)
	a = m.M
cj:
	dw = m.G1
	ua = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ua
	a5 = 1
	ub = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[23])))
	uc = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[24])))
	aq = Fn11103(m, ub, b+64, a5, uc, a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aq
	dx = 13
	hV = 0
	if aq != 0 {
		goto ck
	}
	d = hV
	e = dx
	f = 0
	g = a5
	goto a
g:
	sa = 0
	d = sa
	e = aU
	f = sa
	g = aV
	goto a
G:
	tT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn11094(m, tT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	tU = m.G3
	tV = *(*int32)(unsafe.Add(a, uint32(tU)))
	tW = Fn11105(m, a4, tV)
	a = m.M
	if tW != 0 {
		goto cl
	}
	hU = 9
cm:
	t1 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	t2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	t3 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn11108(m, a4, t1, t2, t3)
	a = m.M
	aU = hU
	aV = J
	goto g
cn:
	t4 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn11094(m, t4)
	a = m.M
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dv
	t5 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn11094(m, t5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dv
	t6 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn11094(m, t6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dv
	t7 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	t8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	t9 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn11108(m, a4, t7, t8, t9)
	a = m.M
	goto cj
cl:
	cz = m.G1
	Fn11106(m, cz+44977, 9, cz+2201)
	a = m.M
	Fn11107(m, a4, b+56, b+44, b+40)
	a = m.M
	tX = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[1])))
	tY = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[21])))
	tZ = m.G5
	t0 = m.Env.PyDict_SetItem(m, tX, tY, tZ)
	a = m.M
	if 0 <= t0 {
		goto cn
	}
	hU = 11
	goto cm
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aq
	ud = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(ud)+uint32(_consts[22])))
	aL = Fn11109(m, aq, hW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aL
	if aL == 0 {
		d = hV
		e = dx
		f = 0
		g = a5
		goto a
	}
	dy = 0
	ue = m.G1
	uf = *(*int32)(unsafe.Add(a, uint32(ue)+uint32(_consts[1])))
	ug = m.Env.PyDict_SetItem(m, uf, hW, aL)
	a = m.M
	if ug < dy {
		d = dy
		e = dx
		f = dy
		g = a5
		goto a
	}
	hX = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < hX {
		goto I
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = hY
	if hY != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
I:
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dz
	hZ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hZ {
		goto J
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = h0
	if h0 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	dA = m.G1
	uh = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = uh
	a6 = 1
	ui = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[23])))
	uj = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[24])))
	ar = Fn11103(m, ui, b+64, a6, uj, a6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ar
	dB = 14
	if ar == 0 {
		d = dz
		e = dB
		f = 0
		g = a6
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ar
	uk = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(uk)+uint32(_consts[25])))
	aM = Fn11109(m, ar, h1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aM
	if aM == 0 {
		d = dz
		e = dB
		f = 0
		g = a6
		goto a
	}
	dC = 0
	ul = m.G1
	um = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[1])))
	un = m.Env.PyDict_SetItem(m, um, h1, aM)
	a = m.M
	if un < dC {
		d = dC
		e = dB
		f = dC
		g = a6
		goto a
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < h2 {
		goto K
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = h3
	if h3 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
K:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dD
	h4 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < h4 {
		goto L
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = h5
	if h5 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	dE = m.G1
	uo = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = uo
	a7 = 1
	up = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[23])))
	uq = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[24])))
	as = Fn11103(m, up, b+64, a7, uq, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = as
	dF = 15
	if as == 0 {
		d = dD
		e = dF
		f = 0
		g = a7
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = as
	ur = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(ur)+uint32(_consts[26])))
	aN = Fn11109(m, as, h6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aN
	if aN == 0 {
		d = dD
		e = dF
		f = 0
		g = a7
		goto a
	}
	dG = 0
	us = m.G1
	ut = *(*int32)(unsafe.Add(a, uint32(us)+uint32(_consts[1])))
	uu = m.Env.PyDict_SetItem(m, ut, h6, aN)
	a = m.M
	if uu < dG {
		d = dG
		e = dF
		f = dG
		g = a7
		goto a
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < h7 {
		goto M
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = h8
	if h8 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
M:
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dH
	h9 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < h9 {
		goto N
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ia
	if ia != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	dI = m.G1
	uv = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = uv
	a8 = 1
	uw = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[23])))
	ux = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[24])))
	at = Fn11103(m, uw, b+64, a8, ux, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = at
	dJ = 16
	if at == 0 {
		d = dH
		e = dJ
		f = 0
		g = a8
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = at
	uy = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(uy)+uint32(_consts[27])))
	aO = Fn11109(m, at, ib)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aO
	if aO == 0 {
		d = dH
		e = dJ
		f = 0
		g = a8
		goto a
	}
	dK = 0
	uz = m.G1
	uA = *(*int32)(unsafe.Add(a, uint32(uz)+uint32(_consts[1])))
	uB = m.Env.PyDict_SetItem(m, uA, ib, aO)
	a = m.M
	if uB < dK {
		d = dK
		e = dJ
		f = dK
		g = a8
		goto a
	}
	ic = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ic {
		goto O
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = id
	if id != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
O:
	dL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dL
	ie = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ie {
		goto P
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ig
	if ig != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	dM = m.G1
	uC = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = uC
	K = 1
	uD = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[29])))
	uE = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[30])))
	au = Fn11103(m, uD, b+64, K, uE, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = au
	dN = 17
	if au == 0 {
		d = dL
		e = dN
		f = 0
		g = K
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = au
	uF = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(uF)+uint32(_consts[28])))
	aP = Fn11109(m, au, ih)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aP
	if aP == 0 {
		d = dL
		e = dN
		f = 0
		g = K
		goto a
	}
	ii = 0
	uG = m.G1
	uH = *(*int32)(unsafe.Add(a, uint32(uG)+uint32(_consts[1])))
	uI = m.Env.PyDict_SetItem(m, uH, ih, aP)
	a = m.M
	if !(ii <= uI) {
		d = 0
		e = dN
		f = ii
		g = K
		goto a
	}
	ij = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ij {
		goto Q
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ik
	if ik != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
Q:
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cA
	il = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < il {
		goto R
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = im
	if im != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
R:
	uJ = m.G1
	uK = *(*int32)(unsafe.Add(a, uint32(uJ)+uint32(_consts[21])))
	aQ = Fn11110(m, uK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aQ
	if aQ == 0 {
		ch = 0
		ci = 19
		goto h
	}
	in = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < in {
		goto S
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = io
	if io != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
S:
	uL = m.G5
	if aQ == uL {
		goto k
	}
	uM = m.G1
	uN = *(*int32)(unsafe.Add(a, uint32(uM)+uint32(_consts[21])))
	L = Fn11110(m, uN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = L
	dO = 20
	if L != 0 {
		goto co
	}
	d = cA
	e = dO
	f = 0
	g = K
	goto a
T:
	cj = r7
	ck = r8
	cl = 1
	cm = r9
	goto i
U:
	r7 = 0
	r8 = 82
	r9 = r6
	goto T
cp:
	Bs = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(Bs)+uint32(_consts[31])))
	Bt = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	nn = *(*int32)(unsafe.Add(a, uint32(Bt)+72))
	if nn == 0 {
		goto cq
	}
	Bu = m.T0[nn].(func(*base.Module, int32, int32) int32)(m, bA, nm)
	a = m.M
	aD = Bu
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aD
	if aD != 0 {
		goto cs
	}
	aU = 263
	aV = 1
	goto g
l:
	cj = 0
	ck = cO
	cl = 1
	cm = cP
	goto i
k:
	u2 = m.G1
	u3 = *(*int32)(unsafe.Add(a, uint32(u2)+uint32(_consts[19])))
	O = Fn11110(m, u3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = O
	if O != 0 {
		goto ct
	}
	ch = 0
	ci = 23
	goto h
co:
	uO = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[32])))
	uP = *(*int32)(unsafe.Add(a, uint32(L)+4))
	iq = *(*int32)(unsafe.Add(a, uint32(uP)+72))
	if iq == 0 {
		goto cu
	}
	uQ = m.T0[iq].(func(*base.Module, int32, int32) int32)(m, L, ip)
	a = m.M
	av = uQ
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = av
	if av != 0 {
		goto cw
	}
	d = cA
	e = dO
	f = 0
	g = K
	goto a
cu:
	uR = m.Env.PyObject_GetAttr(m, L, ip)
	a = m.M
	av = uR
	goto cv
cw:
	ir = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ir {
		goto V
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = is
	if is != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
V:
	uS = m.G1
	uT = *(*int32)(unsafe.Add(a, uint32(uS)+uint32(_consts[21])))
	N = Fn11110(m, uT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = N
	if N == 0 {
		d = cA
		e = dO
		f = 0
		g = K
		goto a
	}
	uU = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(uU)+uint32(_consts[33])))
	uV = *(*int32)(unsafe.Add(a, uint32(N)+4))
	iu = *(*int32)(unsafe.Add(a, uint32(uV)+72))
	if iu == 0 {
		goto cx
	}
	uW = m.T0[iu].(func(*base.Module, int32, int32) int32)(m, N, it)
	a = m.M
	dP = uW
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dP
	if dP != 0 {
		goto cz
	}
	cO = 20
	cP = 0
	goto l
cx:
	uX = m.Env.PyObject_GetAttr(m, N, it)
	a = m.M
	dP = uX
	goto cy
cz:
	iv = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < iv {
		goto W
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = iw
	if iw != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	uY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = uY
	aR = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aR
	ix = 1
	iy = 20
	if aR == 0 {
		aU = iy
		aV = ix
		goto g
	}
	iz = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < iz {
		goto X
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = iA
	if iA != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
X:
	iB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = iB
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	iC = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < iC {
		goto Y
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = iD
	if iD != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
Y:
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dR
	iE = m.G1
	uZ = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[1])))
	u0 = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[34])))
	u1 = m.Env.PyDict_SetItem(m, uZ, u0, aR)
	a = m.M
	if u1 < dR {
		d = iB
		e = iy
		f = dR
		g = ix
		goto a
	}
	iF = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < iF {
		goto k
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = iG
	if iG != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	goto k
ct:
	u4 = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(u4)+uint32(_consts[35])))
	u5 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	iI = *(*int32)(unsafe.Add(a, uint32(u5)+72))
	if iI == 0 {
		goto cA
	}
	u6 = m.T0[iI].(func(*base.Module, int32, int32) int32)(m, O, iH)
	a = m.M
	dS = u6
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dS
	if dS != 0 {
		goto cC
	}
	cO = 23
	cP = 0
	goto l
cA:
	u7 = m.Env.PyObject_GetAttr(m, O, iH)
	a = m.M
	dS = u7
	goto cB
cC:
	iJ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < iJ {
		goto Z
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = iK
	if iK != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
Z:
	u8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u8
	dT = 1
	u = m.Env.PyTuple_FromArray(m, b+64, dT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = u
	iL = 23
	iM = 0
	if u == 0 {
		d = iM
		e = iL
		f = 0
		g = dT
		goto a
	}
	dU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	iN = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < iN {
		goto aa
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = iO
	if iO != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	iP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < iP {
		iQ = u
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = iP + 1
	u9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	iQ = u9
cD:
	x = Fn11111(m, iQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x
	iR = 0
	if x == iR {
		d = iM
		e = iL
		f = iR
		g = dT
		goto a
	}
	dV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	iS = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < iS {
		goto ab
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = iT
	if iT != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
ab:
	iU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iU
	dW = Fn11112(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dW
	if dW == 0 {
		cU = iU
		cV = 23
		cW = x
		cX = 1
		cY = 0
		goto bT
	}
	y = 1
	cB = 23
	iV = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[36])))
	va = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[37])))
	l = Fn11113(m, dW, x, iW, iW, va)
	a = m.M
	if l == 0 {
		aU = cB
		aV = y
		goto g
	}
	if x == u {
		goto cE
	}
	iX = 0
	vb = m.G1
	vc = m.Env.PyDict_SetItemString(m, l, vb+104136, u)
	a = m.M
	if vc < iX {
		d = iX
		e = cB
		f = l
		g = y
		goto a
	}
cE:
	iY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < iY {
		goto ac
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = iZ
	if iZ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	vd = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ve = m.G9
	vf = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(vf)+uint32(_consts[38])))
	if vd != ve {
		goto cF
	}
	vg = m.Env.PyDict_SetItem(m, l, cC, cC)
	a = m.M
	i0 = vg
cG:
	i1 = 0
	if i1 <= i0 {
		goto cH
	}
	d = i1
	e = 24
	f = l
	g = y
	goto a
cF:
	vh = m.Env.PyObject_SetItem(m, l, cC, cC)
	a = m.M
	i0 = vh
	goto cG
cH:
	vi = *(*int32)(unsafe.Add(a, uint32(l)+4))
	vj = m.G9
	vk = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(vk)+uint32(_consts[39])))
	if vi != vj {
		goto cI
	}
	vl = m.Env.PyDict_SetItem(m, l, cD, cD)
	a = m.M
	i2 = vl
cJ:
	i3 = 0
	if i3 <= i2 {
		goto cK
	}
	d = i3
	e = 25
	f = l
	g = y
	goto a
cI:
	vm = m.Env.PyObject_SetItem(m, l, cD, cD)
	a = m.M
	i2 = vm
	goto cJ
cK:
	vn = *(*int32)(unsafe.Add(a, uint32(l)+4))
	vo = m.G9
	vp = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(vp)+uint32(_consts[40])))
	if vn != vo {
		goto cL
	}
	vq = m.Env.PyDict_SetItem(m, l, cE, cE)
	a = m.M
	i4 = vq
cM:
	i5 = 0
	if i5 <= i4 {
		goto cN
	}
	d = i5
	e = 26
	f = l
	g = y
	goto a
cL:
	vr = m.Env.PyObject_SetItem(m, l, cE, cE)
	a = m.M
	i4 = vr
	goto cM
cN:
	vs = *(*int32)(unsafe.Add(a, uint32(l)+4))
	vt = m.G9
	vu = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(vu)+uint32(_consts[41])))
	if vs != vt {
		goto cO
	}
	vv = m.Env.PyDict_SetItem(m, l, cF, cF)
	a = m.M
	i6 = vv
cP:
	i7 = 0
	if i7 <= i6 {
		goto cQ
	}
	d = i7
	e = 27
	f = l
	g = y
	goto a
cO:
	vw = m.Env.PyObject_SetItem(m, l, cF, cF)
	a = m.M
	i6 = vw
	goto cP
cQ:
	vx = *(*int32)(unsafe.Add(a, uint32(l)+4))
	vy = m.G9
	vz = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(vz)+uint32(_consts[42])))
	if vx != vy {
		goto cR
	}
	vA = m.Env.PyDict_SetItem(m, l, cG, cG)
	a = m.M
	i8 = vA
cS:
	dX = 0
	if dX <= i8 {
		goto cT
	}
	d = dX
	e = 28
	f = l
	g = y
	goto a
cR:
	vB = m.Env.PyObject_SetItem(m, l, cG, cG)
	a = m.M
	i8 = vB
	goto cS
cT:
	vC = m.G1
	vD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	vE = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[36])))
	aw = Fn11114(m, vD, vE, x, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aw
	if aw == 0 {
		d = dX
		e = cB
		f = l
		g = y
		goto a
	}
	vF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aw)
	a = m.M
	i9 = 0
	ja = m.G1
	vG = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[1])))
	vH = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[36])))
	vI = m.Env.PyDict_SetItem(m, vG, vH, aw)
	a = m.M
	if vI < i9 {
		d = i9
		e = cB
		f = l
		g = y
		goto a
	}
	jb = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < jb {
		goto ad
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = jc
	if jc != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	jd = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < jd {
		goto ae
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = je
	if je != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ae:
	dY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	jf = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < jf {
		goto af
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = jg
	if jg != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
af:
	jh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jh
	ji = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ji {
		goto ag
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = jj
	if jj != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ag:
	vJ = m.G1
	vK = *(*int32)(unsafe.Add(a, uint32(vJ)+uint32(_consts[19])))
	P = Fn11110(m, vK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P
	if P == 0 {
		d = jh
		e = 31
		f = 0
		g = y
		goto a
	}
	vL = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[35])))
	vM = *(*int32)(unsafe.Add(a, uint32(P)+4))
	jl = *(*int32)(unsafe.Add(a, uint32(vM)+72))
	if jl == 0 {
		goto cU
	}
	vN = m.T0[jl].(func(*base.Module, int32, int32) int32)(m, P, jk)
	a = m.M
	dZ = vN
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dZ
	if dZ != 0 {
		goto cW
	}
	cO = 31
	cP = 0
	goto l
cU:
	vO = m.Env.PyObject_GetAttr(m, P, jk)
	a = m.M
	dZ = vO
	goto cV
cW:
	jm = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < jm {
		goto ah
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = jn
	if jn != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ah:
	vP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = vP
	d0 = 1
	v = m.Env.PyTuple_FromArray(m, b+64, d0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v
	jo = 31
	jp = 0
	if v == 0 {
		d = jp
		e = jo
		f = 0
		g = d0
		goto a
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	jq = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < jq {
		goto ai
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = jr
	if jr != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	js = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < js {
		jt = v
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = js + 1
	vQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	jt = vQ
cX:
	ju = 0
	o = Fn11111(m, jt)
	a = m.M
	if o == ju {
		d = jp
		e = jo
		f = ju
		g = d0
		goto a
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	jv = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < jv {
		goto aj
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = jw
	if jw != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
aj:
	jx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jx
	d3 = Fn11112(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d3
	if d3 == 0 {
		r7 = jx
		r8 = 31
		r9 = o
		goto T
	}
	jy = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[43])))
	vR = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[37])))
	n = Fn11113(m, d3, o, jz, jz, vR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	s = 1
	cH = 31
	if n == 0 {
		d = 0
		e = cH
		f = o
		g = s
		goto a
	}
	if o == v {
		goto cY
	}
	jA = 0
	vS = m.G1
	vT = m.Env.PyDict_SetItemString(m, n, vS+104136, v)
	a = m.M
	if !(jA <= vT) {
		d = jA
		e = cH
		f = o
		g = s
		goto a
	}
cY:
	jB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < jB {
		goto ak
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = jC
	if jC != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	vU = *(*int32)(unsafe.Add(a, uint32(n)+4))
	vV = m.G9
	vW = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(vW)+uint32(_consts[44])))
	if vU != vV {
		goto cZ
	}
	vX = m.Env.PyDict_SetItem(m, n, cI, cI)
	a = m.M
	jD = vX
c0:
	jE = 0
	if jE <= jD {
		goto c1
	}
	d = jE
	e = 41
	f = o
	g = s
	goto a
cZ:
	vY = m.Env.PyObject_SetItem(m, n, cI, cI)
	a = m.M
	jD = vY
	goto c0
c1:
	vZ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	v0 = m.G9
	v1 = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(v1)+uint32(_consts[45])))
	if vZ != v0 {
		goto c2
	}
	v2 = m.Env.PyDict_SetItem(m, n, cJ, cJ)
	a = m.M
	jF = v2
c3:
	jG = 0
	if jG <= jF {
		goto c4
	}
	d = jG
	e = 42
	f = o
	g = s
	goto a
c2:
	v3 = m.Env.PyObject_SetItem(m, n, cJ, cJ)
	a = m.M
	jF = v3
	goto c3
c4:
	v4 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	v5 = m.G9
	v6 = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(v6)+uint32(_consts[46])))
	if v4 != v5 {
		goto c5
	}
	v7 = m.Env.PyDict_SetItem(m, n, cK, cK)
	a = m.M
	jH = v7
c6:
	jI = 0
	if jI <= jH {
		goto c7
	}
	d = jI
	e = 43
	f = o
	g = s
	goto a
c5:
	v8 = m.Env.PyObject_SetItem(m, n, cK, cK)
	a = m.M
	jH = v8
	goto c6
c7:
	v9 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	wa = m.G9
	wb = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(wb)+uint32(_consts[47])))
	if v9 != wa {
		goto c8
	}
	wc = m.Env.PyDict_SetItem(m, n, cL, cL)
	a = m.M
	jJ = wc
c9:
	d4 = 0
	if d4 <= jJ {
		goto da
	}
	d = d4
	e = 44
	f = o
	g = s
	goto a
c8:
	wd = m.Env.PyObject_SetItem(m, n, cL, cL)
	a = m.M
	jJ = wd
	goto c9
da:
	we = m.G1
	wf = *(*int32)(unsafe.Add(a, uint32(b)+56))
	wg = *(*int32)(unsafe.Add(a, uint32(we)+uint32(_consts[43])))
	ax = Fn11114(m, wf, wg, o, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ax
	if ax == 0 {
		d = d4
		e = cH
		f = o
		g = s
		goto a
	}
	wh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ax)
	a = m.M
	jK = 0
	jL = m.G1
	wi = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[1])))
	wj = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[43])))
	wk = m.Env.PyDict_SetItem(m, wi, wj, ax)
	a = m.M
	if !(jK <= wk) {
		d = jK
		e = cH
		f = o
		g = s
		goto a
	}
	jM = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < jM {
		goto al
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = jN
	if jN != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	jO = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < jO {
		goto am
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = jP
	if jP != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	jQ = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < jQ {
		goto an
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = jR
	if jR != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
an:
	jS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jS
	jT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < jT {
		goto ao
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = jU
	if jU != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ao:
	jV = 47
	a9 = m.G1
	wl = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[48])))
	wm = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[37])))
	wn = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[1])))
	wo = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[49])))
	ay = Fn11115(m, a9+834816, wl, 0, wm, wn, wo)
	a = m.M
	if ay == 0 {
		d = jS
		e = jV
		f = 0
		g = s
		goto a
	}
	wp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ay)
	a = m.M
	jW = 0
	jX = m.G1
	wq = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[1])))
	wr = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[48])))
	ws = m.Env.PyDict_SetItem(m, wq, wr, ay)
	a = m.M
	if ws < jW {
		d = jW
		e = jV
		f = ay
		g = s
		goto a
	}
	jY = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < jY {
		goto ap
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = jZ
	if jZ != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ap:
	j0 = 61
	j1 = 0
	ba = m.G1
	wt = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[50])))
	wu = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[37])))
	wv = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[1])))
	ww = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[51])))
	az = Fn11115(m, ba+834832, wt, j1, wu, wv, ww)
	a = m.M
	if az == 0 {
		d = j1
		e = j0
		f = 0
		g = s
		goto a
	}
	wx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, az)
	a = m.M
	j2 = 0
	j3 = m.G1
	wy = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[1])))
	wz = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[50])))
	wA = m.Env.PyDict_SetItem(m, wy, wz, az)
	a = m.M
	if wA < j2 {
		d = j2
		e = j0
		f = az
		g = s
		goto a
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < j4 {
		goto aq
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = j5
	if j5 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aq:
	wB = m.G1
	wC = *(*int32)(unsafe.Add(a, uint32(wB)+uint32(_consts[27])))
	Q = Fn11110(m, wC)
	a = m.M
	if Q == 0 {
		aU = 82
		aV = s
		goto g
	}
	wD = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(wD)+uint32(_consts[52])))
	wE = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	j7 = *(*int32)(unsafe.Add(a, uint32(wE)+72))
	if j7 == 0 {
		goto db
	}
	wF = m.T0[j7].(func(*base.Module, int32, int32) int32)(m, Q, j6)
	a = m.M
	d6 = wF
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d6
	if d6 == 0 {
		r6 = Q
		goto U
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < j8 {
		goto ar
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = j9
	if j9 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ar:
	d7 = 1
	ka = 83
	d8 = 0
	wH = m.G1
	wI = *(*int32)(unsafe.Add(a, uint32(wH)+uint32(_consts[27])))
	R = Fn11110(m, wI)
	a = m.M
	if R != 0 {
		goto dd
	}
	d = d8
	e = ka
	f = 0
	g = d7
	goto a
db:
	wG = m.Env.PyObject_GetAttr(m, Q, j6)
	a = m.M
	d6 = wG
	goto dc
dd:
	wJ = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(wJ)+uint32(_consts[53])))
	wK = *(*int32)(unsafe.Add(a, uint32(R)+4))
	kc = *(*int32)(unsafe.Add(a, uint32(wK)+72))
	if kc == 0 {
		goto de
	}
	wL = m.T0[kc].(func(*base.Module, int32, int32) int32)(m, R, kb)
	a = m.M
	aA = wL
df:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aA
	if aA == 0 {
		d = d8
		e = ka
		f = R
		g = d7
		goto a
	}
	kd = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < kd {
		goto as
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ke
	if ke != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aA
	wN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = wN
	p = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if p != 0 {
		goto dg
	}
	d = d8
	e = 82
	f = 0
	g = d7
	goto a
de:
	wM = m.Env.PyObject_GetAttr(m, R, kb)
	a = m.M
	aA = wM
	goto df
dg:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	kf = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < kf {
		goto at
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = kg
	if kg != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	kh = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < kh {
		goto au
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ki
	if ki != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	kj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < kj {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = kj + 1
dh:
	kk = Fn11111(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kk
	if kk == 0 {
		r6 = p
		goto U
	}
	kl = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < kl {
		goto av
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = km
	if km != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
av:
	wO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ea = Fn11112(m, wO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ea
	i = 1
	bb = 82
	kn = 0
	if ea == 0 {
		d = kn
		e = bb
		f = p
		g = i
		goto a
	}
	ko = m.G1
	wP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	kp = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[54])))
	wQ = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[37])))
	h = Fn11113(m, ea, wP, kp, kp, wQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	if h == 0 {
		d = kn
		e = bb
		f = p
		g = i
		goto a
	}
	wR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if wR == p {
		goto di
	}
	kq = 0
	wS = m.G1
	wT = m.Env.PyDict_SetItemString(m, h, wS+104136, p)
	a = m.M
	if !(kq <= wT) {
		d = kq
		e = bb
		f = p
		g = i
		goto a
	}
di:
	kr = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < kr {
		goto aw
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ks
	if ks != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aw:
	wU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	wV = m.G9
	wW = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(wW)+uint32(_consts[55])))
	if wU != wV {
		goto dj
	}
	wX = m.G31
	wY = m.Env.PyDict_SetItem(m, h, kt, wX)
	a = m.M
	ku = wY
dk:
	cM = 0
	if cM <= ku {
		goto dl
	}
	d = 0
	e = 85
	f = cM
	g = i
	goto a
dj:
	wZ = m.G31
	w0 = m.Env.PyObject_SetItem(m, h, kt, wZ)
	a = m.M
	ku = w0
	goto dk
dl:
	w1 = m.G1
	w2 = *(*int32)(unsafe.Add(a, uint32(w1)+uint32(_consts[22])))
	S = Fn11110(m, w2)
	a = m.M
	if S == 0 {
		d = 0
		e = 86
		f = cM
		g = i
		goto a
	}
	w3 = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(w3)+uint32(_consts[56])))
	w4 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	kw = *(*int32)(unsafe.Add(a, uint32(w4)+72))
	if kw == 0 {
		goto dm
	}
	w5 = m.T0[kw].(func(*base.Module, int32, int32) int32)(m, S, kv)
	a = m.M
	A = w5
dn:
	if A != 0 {
		goto do
	}
	d = 0
	e = 86
	f = S
	g = i
	goto a
dm:
	w6 = m.Env.PyObject_GetAttr(m, S, kv)
	a = m.M
	A = w6
	goto dn
do:
	kx = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < kx {
		goto ax
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ky
	if ky != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ax:
	w7 = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(w7)+uint32(_consts[57])))
	w8 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	kA = *(*int32)(unsafe.Add(a, uint32(w8)+72))
	if kA == 0 {
		goto dp
	}
	w9 = m.T0[kA].(func(*base.Module, int32, int32) int32)(m, A, kz)
	a = m.M
	T = w9
dq:
	if T != 0 {
		goto dr
	}
	d = A
	e = 86
	f = cM
	g = i
	goto a
dp:
	xa = m.Env.PyObject_GetAttr(m, A, kz)
	a = m.M
	T = xa
	goto dq
dr:
	kB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < kB {
		goto ay
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = kC
	if kC != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ay:
	xb = *(*int32)(unsafe.Add(a, uint32(h)+4))
	xc = m.G9
	xd = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(xd)+uint32(_consts[58])))
	if xb != xc {
		goto ds
	}
	xe = m.Env.PyDict_SetItem(m, h, kD, T)
	a = m.M
	kE = xe
dt:
	kF = 0
	if kF <= kE {
		goto du
	}
	d = kF
	e = 86
	f = T
	g = i
	goto a
ds:
	xf = m.Env.PyObject_SetItem(m, h, kD, T)
	a = m.M
	kE = xf
	goto dt
du:
	kG = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < kG {
		goto az
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = kH
	if kH != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
az:
	kI = 0
	bc = m.G1
	xg = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[59])))
	xh = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[37])))
	xi = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[1])))
	xj = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[60])))
	U = Fn11115(m, bc+834848, xg, kI, xh, xi, xj)
	a = m.M
	if U == 0 {
		d = kI
		e = 88
		f = 0
		g = i
		goto a
	}
	xk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, U)
	a = m.M
	xl = *(*int32)(unsafe.Add(a, uint32(h)+4))
	xm = m.G9
	xn = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(xn)+uint32(_consts[61])))
	if xl != xm {
		goto dv
	}
	xo = m.Env.PyDict_SetItem(m, h, kJ, U)
	a = m.M
	kK = xo
dw:
	kL = 0
	if kL <= kK {
		goto dx
	}
	d = kL
	e = 88
	f = U
	g = i
	goto a
dv:
	xp = m.Env.PyObject_SetItem(m, h, kJ, U)
	a = m.M
	kK = xp
	goto dw
dx:
	kM = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < kM {
		goto aA
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = kN
	if kN != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aA:
	kO = 0
	bd = m.G1
	xq = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[62])))
	xr = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[37])))
	xs = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[1])))
	xt = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[63])))
	B = Fn11115(m, bd+834864, xq, kO, xr, xs, xt)
	a = m.M
	if B == 0 {
		d = kO
		e = 93
		f = 0
		g = i
		goto a
	}
	xu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	xv = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(xv)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(B)+64)) = eb
	kP = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < kP {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(eb))) = kP + 1
dy:
	xw = *(*int32)(unsafe.Add(a, uint32(h)+4))
	xx = m.G9
	xy = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(xy)+uint32(_consts[65])))
	if xw != xx {
		goto dz
	}
	xz = m.Env.PyDict_SetItem(m, h, kQ, B)
	a = m.M
	kR = xz
dA:
	kS = 0
	if kS <= kR {
		goto dB
	}
	d = kS
	e = 93
	f = B
	g = i
	goto a
dz:
	xA = m.Env.PyObject_SetItem(m, h, kQ, B)
	a = m.M
	kR = xA
	goto dA
dB:
	kT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < kT {
		goto aB
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = kU
	if kU != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aB:
	be = m.G1
	xB = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[66])))
	xC = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[37])))
	xD = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[1])))
	xE = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[67])))
	V = Fn11115(m, be+834880, xB, 0, xC, xD, xE)
	a = m.M
	if V == 0 {
		kV = 0
		d = kV
		e = 97
		f = kV
		g = i
		goto a
	}
	xF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	xG = *(*int32)(unsafe.Add(a, uint32(h)+4))
	xH = m.G9
	xI = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(xI)+uint32(_consts[68])))
	if xG != xH {
		goto dC
	}
	xJ = m.Env.PyDict_SetItem(m, h, kW, V)
	a = m.M
	kX = xJ
dD:
	kY = 0
	if kY <= kX {
		goto dE
	}
	d = kY
	e = 97
	f = V
	g = i
	goto a
dC:
	xK = m.Env.PyObject_SetItem(m, h, kW, V)
	a = m.M
	kX = xK
	goto dD
dE:
	kZ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < kZ {
		goto aC
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = k0
	if k0 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aC:
	bf = m.G1
	xL = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[69])))
	xM = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[37])))
	xN = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[1])))
	xO = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[70])))
	W = Fn11115(m, bf+834896, xL, 0, xM, xN, xO)
	a = m.M
	if W == 0 {
		k1 = 0
		d = k1
		e = 100
		f = k1
		g = i
		goto a
	}
	xP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	xQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	xR = m.G9
	xS = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(xS)+uint32(_consts[71])))
	if xQ != xR {
		goto dF
	}
	xT = m.Env.PyDict_SetItem(m, h, k2, W)
	a = m.M
	k3 = xT
dG:
	k4 = 0
	if k4 <= k3 {
		goto dH
	}
	d = k4
	e = 100
	f = W
	g = i
	goto a
dF:
	xU = m.Env.PyObject_SetItem(m, h, k2, W)
	a = m.M
	k3 = xU
	goto dG
dH:
	k5 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < k5 {
		goto aD
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = k6
	if k6 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aD:
	bg = m.G1
	xV = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[72])))
	xW = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[37])))
	xX = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[1])))
	xY = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[73])))
	X = Fn11115(m, bg+834912, xV, 0, xW, xX, xY)
	a = m.M
	if X == 0 {
		k7 = 0
		d = k7
		e = 103
		f = k7
		g = i
		goto a
	}
	xZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	x0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	x1 = m.G9
	x2 = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(x2)+uint32(_consts[74])))
	if x0 != x1 {
		goto dI
	}
	x3 = m.Env.PyDict_SetItem(m, h, k8, X)
	a = m.M
	k9 = x3
dJ:
	la = 0
	if la <= k9 {
		goto dK
	}
	d = la
	e = 103
	f = X
	g = i
	goto a
dI:
	x4 = m.Env.PyObject_SetItem(m, h, k8, X)
	a = m.M
	k9 = x4
	goto dJ
dK:
	lb = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < lb {
		goto aE
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = lc
	if lc != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aE:
	bh = m.G1
	x5 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[75])))
	x6 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[37])))
	x7 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[1])))
	x8 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[76])))
	Y = Fn11115(m, bh+834928, x5, 0, x6, x7, x8)
	a = m.M
	if Y == 0 {
		ld = 0
		d = ld
		e = 106
		f = ld
		g = i
		goto a
	}
	x9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Y)
	a = m.M
	ya = *(*int32)(unsafe.Add(a, uint32(h)+4))
	yb = m.G9
	yc = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(yc)+uint32(_consts[77])))
	if ya != yb {
		goto dL
	}
	yd = m.Env.PyDict_SetItem(m, h, le, Y)
	a = m.M
	lf = yd
dM:
	lg = 0
	if lg <= lf {
		goto dN
	}
	d = lg
	e = 106
	f = Y
	g = i
	goto a
dL:
	ye = m.Env.PyObject_SetItem(m, h, le, Y)
	a = m.M
	lf = ye
	goto dM
dN:
	lh = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < lh {
		goto aF
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = li
	if li != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aF:
	bi = m.G1
	yf = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[78])))
	yg = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[37])))
	yh = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[1])))
	yi = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[79])))
	t = Fn11115(m, bi+834944, yf, 0, yg, yh, yi)
	a = m.M
	if t == 0 {
		lj = 0
		d = lj
		e = 120
		f = lj
		g = i
		goto a
	}
	yj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, t)
	a = m.M
	ec = 0
	yk = m.G1
	yl = *(*int32)(unsafe.Add(a, uint32(yk)+uint32(_consts[80])))
	lk = m.Env.PyObject_CallObject(m, yl, ec)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+56)) = lk
	if lk == 0 {
		d = ec
		e = 120
		f = t
		g = i
		goto a
	}
	ym = m.G1
	yn = *(*int32)(unsafe.Add(a, uint32(ym)+uint32(_consts[20])))
	ll = Fn11110(m, yn)
	a = m.M
	if ll == 0 {
		d = ec
		e = 120
		f = t
		g = i
		goto a
	}
	yo = *(*int32)(unsafe.Add(a, uint32(t)+56))
	*(*int32)(unsafe.Add(a, uint32(yo)+8)) = ll
	yp = m.G2
	*(*int32)(unsafe.Add(a, uint32(t)+72)) = yp + 6880
	yq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	yr = m.G9
	ys = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(ys)+uint32(_consts[81])))
	if yq != yr {
		goto dO
	}
	yt = m.Env.PyDict_SetItem(m, h, lm, t)
	a = m.M
	ln = yt
dP:
	lo = 0
	if lo <= ln {
		goto dQ
	}
	d = lo
	e = 120
	f = t
	g = i
	goto a
dO:
	yu = m.Env.PyObject_SetItem(m, h, lm, t)
	a = m.M
	ln = yu
	goto dP
dQ:
	lp = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < lp {
		goto aG
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = lq
	if lq != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aG:
	bj = m.G1
	yv = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[82])))
	yw = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[37])))
	yx = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[1])))
	yy = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[83])))
	Z = Fn11115(m, bj+834960, yv, 0, yw, yx, yy)
	a = m.M
	if Z == 0 {
		lr = 0
		d = lr
		e = 127
		f = lr
		g = i
		goto a
	}
	yz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Z)
	a = m.M
	yA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	yB = m.G9
	yC = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(yC)+uint32(_consts[84])))
	if yA != yB {
		goto dR
	}
	yD = m.Env.PyDict_SetItem(m, h, ls, Z)
	a = m.M
	lt = yD
dS:
	lu = 0
	if lu <= lt {
		goto dT
	}
	d = lu
	e = 127
	f = Z
	g = i
	goto a
dR:
	yE = m.Env.PyObject_SetItem(m, h, ls, Z)
	a = m.M
	lt = yE
	goto dS
dT:
	lv = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < lv {
		goto aH
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = lw
	if lw != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aH:
	bk = m.G1
	yF = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[85])))
	yG = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[37])))
	yH = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[1])))
	yI = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[86])))
	aa = Fn11115(m, bk+834976, yF, 0, yG, yH, yI)
	a = m.M
	if aa == 0 {
		lx = 0
		d = lx
		e = 130
		f = lx
		g = i
		goto a
	}
	yJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aa)
	a = m.M
	yK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	yL = m.G9
	yM = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(yM)+uint32(_consts[87])))
	if yK != yL {
		goto dU
	}
	yN = m.Env.PyDict_SetItem(m, h, ly, aa)
	a = m.M
	lz = yN
dV:
	lA = 0
	if lA <= lz {
		goto dW
	}
	d = lA
	e = 130
	f = aa
	g = i
	goto a
dU:
	yO = m.Env.PyObject_SetItem(m, h, ly, aa)
	a = m.M
	lz = yO
	goto dV
dW:
	lB = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < lB {
		goto aI
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = lC
	if lC != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aI:
	bl = m.G1
	yP = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[88])))
	yQ = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[37])))
	yR = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[1])))
	yS = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[89])))
	ab = Fn11115(m, bl+834992, yP, 0, yQ, yR, yS)
	a = m.M
	if ab == 0 {
		lD = 0
		d = lD
		e = 138
		f = lD
		g = i
		goto a
	}
	yT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	yU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	yV = m.G9
	yW = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(yW)+uint32(_consts[90])))
	if yU != yV {
		goto dX
	}
	yX = m.Env.PyDict_SetItem(m, h, lE, ab)
	a = m.M
	lF = yX
dY:
	lG = 0
	if lG <= lF {
		goto dZ
	}
	d = lG
	e = 138
	f = ab
	g = i
	goto a
dX:
	yY = m.Env.PyObject_SetItem(m, h, lE, ab)
	a = m.M
	lF = yY
	goto dY
dZ:
	lH = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < lH {
		goto aJ
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = lI
	if lI != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aJ:
	bm = m.G1
	yZ = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[91])))
	y0 = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[37])))
	y1 = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[1])))
	y2 = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[92])))
	C = Fn11115(m, bm+835008, yZ, 0, y0, y1, y2)
	a = m.M
	if C == 0 {
		lJ = 0
		d = lJ
		e = 146
		f = lJ
		g = i
		goto a
	}
	y3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, C)
	a = m.M
	y4 = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(y4)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(C)+64)) = ed
	lK = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < lK {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(ed))) = lK + 1
d0:
	y5 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	y6 = m.G9
	y7 = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(y7)+uint32(_consts[94])))
	if y5 != y6 {
		goto d1
	}
	y8 = m.Env.PyDict_SetItem(m, h, lL, C)
	a = m.M
	lM = y8
d2:
	lN = 0
	if lN <= lM {
		goto d3
	}
	d = lN
	e = 146
	f = C
	g = i
	goto a
d1:
	y9 = m.Env.PyObject_SetItem(m, h, lL, C)
	a = m.M
	lM = y9
	goto d2
d3:
	lO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < lO {
		goto aK
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = lP
	if lP != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aK:
	bn = m.G1
	za = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[95])))
	zb = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[37])))
	zc = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[1])))
	zd = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[96])))
	ac = Fn11115(m, bn+835024, za, 0, zb, zc, zd)
	a = m.M
	if ac == 0 {
		lQ = 0
		d = lQ
		e = 168
		f = lQ
		g = i
		goto a
	}
	ze = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	zf = *(*int32)(unsafe.Add(a, uint32(h)+4))
	zg = m.G9
	zh = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(zh)+uint32(_consts[97])))
	if zf != zg {
		goto d4
	}
	zi = m.Env.PyDict_SetItem(m, h, lR, ac)
	a = m.M
	lS = zi
d5:
	lT = 0
	if lT <= lS {
		goto d6
	}
	d = lT
	e = 168
	f = ac
	g = i
	goto a
d4:
	zj = m.Env.PyObject_SetItem(m, h, lR, ac)
	a = m.M
	lS = zj
	goto d5
d6:
	lU = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < lU {
		goto aL
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = lV
	if lV != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aL:
	bo = m.G1
	zk = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[98])))
	zl = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[37])))
	zm = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[1])))
	zn = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[99])))
	ad = Fn11115(m, bo+835040, zk, 0, zl, zm, zn)
	a = m.M
	if ad == 0 {
		lW = 0
		d = lW
		e = 172
		f = lW
		g = i
		goto a
	}
	zo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	zp = *(*int32)(unsafe.Add(a, uint32(h)+4))
	zq = m.G9
	zr = m.G1
	lX = *(*int32)(unsafe.Add(a, uint32(zr)+uint32(_consts[100])))
	if zp != zq {
		goto d7
	}
	zs = m.Env.PyDict_SetItem(m, h, lX, ad)
	a = m.M
	lY = zs
d8:
	lZ = 0
	if lZ <= lY {
		goto d9
	}
	d = lZ
	e = 172
	f = ad
	g = i
	goto a
d7:
	zt = m.Env.PyObject_SetItem(m, h, lX, ad)
	a = m.M
	lY = zt
	goto d8
d9:
	l1 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < l1 {
		goto aM
	}
	l2 = l1 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = l2
	if l2 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aM:
	bp = m.G1
	zu = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[101])))
	zv = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[37])))
	zw = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[1])))
	zx = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[102])))
	D = Fn11115(m, bp+835056, zu, 0, zv, zw, zx)
	a = m.M
	if D == 0 {
		l3 = 0
		d = l3
		e = 176
		f = l3
		g = i
		goto a
	}
	zy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	zz = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(zz)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(D)+64)) = ee
	l4 = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < l4 {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(ee))) = l4 + 1
ea:
	zA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	zB = m.G9
	zC = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(zC)+uint32(_consts[103])))
	if zA != zB {
		goto eb
	}
	zD = m.Env.PyDict_SetItem(m, h, l5, D)
	a = m.M
	l6 = zD
ec:
	l7 = 0
	if l7 <= l6 {
		goto ed
	}
	d = l7
	e = 176
	f = D
	g = i
	goto a
eb:
	zE = m.Env.PyObject_SetItem(m, h, l5, D)
	a = m.M
	l6 = zE
	goto ec
ed:
	l8 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < l8 {
		goto aN
	}
	l9 = l8 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = l9
	if l9 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aN:
	bq = m.G1
	zF = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[104])))
	zG = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[37])))
	zH = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[1])))
	zI = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[105])))
	ae = Fn11115(m, bq+835072, zF, 0, zG, zH, zI)
	a = m.M
	if ae == 0 {
		ma = 0
		d = ma
		e = 198
		f = ma
		g = i
		goto a
	}
	zJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	zK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	zL = m.G9
	zM = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(zM)+uint32(_consts[106])))
	if zK != zL {
		goto ee
	}
	zN = m.Env.PyDict_SetItem(m, h, mb, ae)
	a = m.M
	mc = zN
ef:
	md = 0
	if md <= mc {
		goto eg
	}
	d = md
	e = 198
	f = ae
	g = i
	goto a
ee:
	zO = m.Env.PyObject_SetItem(m, h, mb, ae)
	a = m.M
	mc = zO
	goto ef
eg:
	me = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < me {
		goto aO
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = mf
	if mf != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aO:
	br = m.G1
	zP = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[107])))
	zQ = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[37])))
	zR = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[1])))
	zS = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[108])))
	af = Fn11115(m, br+835088, zP, 0, zQ, zR, zS)
	a = m.M
	if af == 0 {
		mg = 0
		d = mg
		e = 202
		f = mg
		g = i
		goto a
	}
	zT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	zU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	zV = m.G9
	zW = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(zW)+uint32(_consts[109])))
	if zU != zV {
		goto eh
	}
	zX = m.Env.PyDict_SetItem(m, h, mh, af)
	a = m.M
	mi = zX
ei:
	mj = 0
	if mj <= mi {
		goto ej
	}
	d = mj
	e = 202
	f = af
	g = i
	goto a
eh:
	zY = m.Env.PyObject_SetItem(m, h, mh, af)
	a = m.M
	mi = zY
	goto ei
ej:
	mk = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < mk {
		goto aP
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ml
	if ml != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aP:
	mm = 0
	bs = m.G1
	zZ = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[110])))
	z0 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[37])))
	z1 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[1])))
	z2 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[111])))
	aS = Fn11115(m, bs+835104, zZ, mm, z0, z1, z2)
	a = m.M
	if aS == 0 {
		d = 0
		e = 206
		f = mm
		g = i
		goto a
	}
	z3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	z4 = m.G1
	z5 = *(*int32)(unsafe.Add(a, uint32(z4)+uint32(_consts[112])))
	aB = Fn11117(m, z5, b+68, -2147483647)
	a = m.M
	mn = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < mn {
		goto aQ
	}
	mo = mn + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = mo
	if mo != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aQ:
	if aB == 0 {
		mp = 0
		d = mp
		e = 206
		f = mp
		g = i
		goto a
	}
	z6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	z7 = m.G9
	z8 = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(z8)+uint32(_consts[113])))
	if z6 != z7 {
		goto ek
	}
	z9 = m.Env.PyDict_SetItem(m, h, mq, aB)
	a = m.M
	mr = z9
el:
	ms = 0
	if ms <= mr {
		goto em
	}
	d = ms
	e = 206
	f = aB
	g = i
	goto a
ek:
	Aa = m.Env.PyObject_SetItem(m, h, mq, aB)
	a = m.M
	mr = Aa
	goto el
em:
	mt = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < mt {
		goto aR
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = mu
	if mu != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aR:
	bt = m.G1
	Ab = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[114])))
	Ac = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[37])))
	Ad = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[1])))
	Ae = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[115])))
	ag = Fn11115(m, bt+835120, Ab, 0, Ac, Ad, Ae)
	a = m.M
	if ag == 0 {
		mv = 0
		d = mv
		e = 211
		f = mv
		g = i
		goto a
	}
	Af = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	Ag = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Ah = m.G9
	Ai = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(Ai)+uint32(_consts[116])))
	if Ag != Ah {
		goto en
	}
	Aj = m.Env.PyDict_SetItem(m, h, mw, ag)
	a = m.M
	mx = Aj
eo:
	my = 0
	if my <= mx {
		goto ep
	}
	d = my
	e = 211
	f = ag
	g = i
	goto a
en:
	Ak = m.Env.PyObject_SetItem(m, h, mw, ag)
	a = m.M
	mx = Ak
	goto eo
ep:
	mz = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < mz {
		goto aS
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = mA
	if mA != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aS:
	bu = m.G1
	Al = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[117])))
	Am = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[37])))
	An = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[1])))
	Ao = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[118])))
	ah = Fn11115(m, bu+835136, Al, 0, Am, An, Ao)
	a = m.M
	if ah == 0 {
		mB = 0
		d = mB
		e = 224
		f = mB
		g = i
		goto a
	}
	Ap = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ah)
	a = m.M
	Aq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Ar = m.G9
	As = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(As)+uint32(_consts[119])))
	if Aq != Ar {
		goto eq
	}
	At = m.Env.PyDict_SetItem(m, h, mC, ah)
	a = m.M
	mD = At
er:
	mE = 0
	if mE <= mD {
		goto es
	}
	d = mE
	e = 224
	f = ah
	g = i
	goto a
eq:
	Au = m.Env.PyObject_SetItem(m, h, mC, ah)
	a = m.M
	mD = Au
	goto er
es:
	mF = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < mF {
		goto aT
	}
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = mG
	if mG != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aT:
	bv = m.G1
	Av = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[120])))
	Aw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[37])))
	Ax = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[1])))
	Ay = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[121])))
	ai = Fn11115(m, bv+835152, Av, 0, Aw, Ax, Ay)
	a = m.M
	if ai == 0 {
		mH = 0
		d = mH
		e = 232
		f = mH
		g = i
		goto a
	}
	Az = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ai)
	a = m.M
	AA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	AB = m.G9
	AC = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(AC)+uint32(_consts[122])))
	if AA != AB {
		goto et
	}
	AD = m.Env.PyDict_SetItem(m, h, mI, ai)
	a = m.M
	mJ = AD
eu:
	mK = 0
	if mK <= mJ {
		goto ev
	}
	d = mK
	e = 232
	f = ai
	g = i
	goto a
et:
	AE = m.Env.PyObject_SetItem(m, h, mI, ai)
	a = m.M
	mJ = AE
	goto eu
ev:
	mL = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < mL {
		goto aU
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = mM
	if mM != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aU:
	bw = m.G1
	AF = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[123])))
	AG = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[37])))
	AH = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[1])))
	AI = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[124])))
	aj = Fn11115(m, bw+835168, AF, 0, AG, AH, AI)
	a = m.M
	if aj == 0 {
		mN = 0
		d = mN
		e = 239
		f = mN
		g = i
		goto a
	}
	AJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aj)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+44))
	AK = *(*int32)(unsafe.Add(a, uint32(q)+4))
	AL = m.G9
	AM = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(AM)+uint32(_consts[125])))
	if AK != AL {
		goto ew
	}
	AN = m.Env.PyDict_SetItem(m, q, mO, aj)
	a = m.M
	mP = AN
ex:
	mQ = 0
	if mQ <= mP {
		goto ey
	}
	d = mQ
	e = 239
	f = aj
	g = i
	goto a
ew:
	AO = m.Env.PyObject_SetItem(m, q, mO, aj)
	a = m.M
	mP = AO
	goto ex
ey:
	mR = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < mR {
		goto aV
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = mS
	if mS != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aV:
	bx = m.G1
	AP = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[126])))
	AQ = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[37])))
	AR = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[1])))
	AS = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[127])))
	ak = Fn11115(m, bx+835184, AP, 0, AQ, AR, AS)
	a = m.M
	if ak == 0 {
		mT = 0
		d = mT
		e = 243
		f = mT
		g = i
		goto a
	}
	AT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ak)
	a = m.M
	AU = *(*int32)(unsafe.Add(a, uint32(q)+4))
	AV = m.G9
	AW = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(AW)+uint32(_consts[128])))
	if AU != AV {
		goto ez
	}
	AX = m.Env.PyDict_SetItem(m, q, mU, ak)
	a = m.M
	mV = AX
eA:
	mW = 0
	if mW <= mV {
		goto eB
	}
	d = mW
	e = 243
	f = ak
	g = i
	goto a
ez:
	AY = m.Env.PyObject_SetItem(m, q, mU, ak)
	a = m.M
	mV = AY
	goto eA
eB:
	mX = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < mX {
		goto aW
	}
	mY = mX + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = mY
	if mY != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aW:
	by = m.G1
	AZ = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[129])))
	A0 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[37])))
	A1 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[1])))
	A2 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[130])))
	al = Fn11115(m, by+835200, AZ, 0, A0, A1, A2)
	a = m.M
	if al == 0 {
		mZ = 0
		d = mZ
		e = 252
		f = mZ
		g = i
		goto a
	}
	A3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, al)
	a = m.M
	A4 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	A5 = m.G9
	A6 = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(A6)+uint32(_consts[131])))
	if A4 != A5 {
		goto eC
	}
	A7 = m.Env.PyDict_SetItem(m, q, m0, al)
	a = m.M
	m1 = A7
eD:
	m2 = 0
	if m2 <= m1 {
		goto eE
	}
	d = m2
	e = 252
	f = al
	g = i
	goto a
eC:
	A8 = m.Env.PyObject_SetItem(m, q, m0, al)
	a = m.M
	m1 = A8
	goto eD
eE:
	m3 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < m3 {
		goto aX
	}
	m4 = m3 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = m4
	if m4 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aX:
	bz = m.G1
	A9 = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[132])))
	Ba = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[37])))
	Bb = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[1])))
	Bc = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[133])))
	am = Fn11115(m, bz+835216, A9, 0, Ba, Bb, Bc)
	a = m.M
	if am == 0 {
		m5 = 0
		d = m5
		e = 257
		f = m5
		g = i
		goto a
	}
	Bd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	Be = *(*int32)(unsafe.Add(a, uint32(q)+4))
	Bf = m.G9
	Bg = m.G1
	m6 = *(*int32)(unsafe.Add(a, uint32(Bg)+uint32(_consts[134])))
	if Be != Bf {
		goto eF
	}
	Bh = m.Env.PyDict_SetItem(m, q, m6, am)
	a = m.M
	m7 = Bh
eG:
	m8 = 0
	if m8 <= m7 {
		goto eH
	}
	d = m8
	e = 257
	f = am
	g = i
	goto a
eF:
	Bi = m.Env.PyObject_SetItem(m, q, m6, am)
	a = m.M
	m7 = Bi
	goto eG
eH:
	m9 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < m9 {
		goto aY
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = na
	if na != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aY:
	Bj = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Bk = *(*int32)(unsafe.Add(a, uint32(Bj)+uint32(_consts[54])))
	Bl = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aC = Fn11114(m, cN, Bk, Bl, q)
	a = m.M
	if aC == 0 {
		aU = bb
		aV = i
		goto g
	}
	Bm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aC)
	a = m.M
	nb = 0
	nc = m.G1
	Bn = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[1])))
	Bo = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[54])))
	Bp = m.Env.PyDict_SetItem(m, Bn, Bo, aC)
	a = m.M
	if Bp < nb {
		d = nb
		e = bb
		f = aC
		g = i
		goto a
	}
	nd = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < nd {
		goto aZ
	}
	ne = nd + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ne
	if ne != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aZ:
	nf = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < nf {
		goto a0
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ng
	if ng != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	nh = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < nh {
		goto a1
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = ni
	if ni != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	ef = *(*int32)(unsafe.Add(a, uint32(b)+56))
	nj = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < nj {
		goto a2
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = nk
	if nk != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
a2:
	nl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nl
	Bq = m.G1
	Br = *(*int32)(unsafe.Add(a, uint32(Bq)+uint32(_consts[26])))
	bA = Fn11110(m, Br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bA
	if bA != 0 {
		goto cp
	}
	cO = 263
	cP = nl
	goto l
cq:
	Bv = m.Env.PyObject_GetAttr(m, bA, nm)
	a = m.M
	aD = Bv
	goto cr
cs:
	eg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	no = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < no {
		goto a3
	}
	np = no + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = np
	if np != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
a3:
	nq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nq
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aD
	nr = 1
	ns = m.Env.PyTuple_FromArray(m, b+64, nr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ns
	if ns == 0 {
		cj = 0
		ck = 263
		cl = nr
		cm = nq
		goto i
	}
	nt = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < nt {
		goto a4
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = nu
	if nu != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
a4:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aE
	nv = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < nv {
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = nv + 1
eI:
	bB = Fn11111(m, aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bB
	an = 1
	cQ = 263
	eh = 0
	if bB == 0 {
		d = eh
		e = cQ
		f = 0
		g = an
		goto a
	}
	nw = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < nw {
		goto a5
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = nx
	if nx != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
a5:
	ei = Fn11112(m, bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ei
	if ei == 0 {
		d = eh
		e = cQ
		f = 0
		g = an
		goto a
	}
	ny = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[135])))
	Bw = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[37])))
	c = Fn11113(m, ei, bB, nz, nz, Bw)
	a = m.M
	if c == 0 {
		d = eh
		e = cQ
		f = 0
		g = an
		goto a
	}
	ej = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bB == ej {
		cR = ej
		goto eJ
	}
	nA = 0
	Bx = m.G1
	By = m.Env.PyDict_SetItemString(m, c, Bx+104136, ej)
	a = m.M
	if By < nA {
		d = nA
		e = cQ
		f = c
		g = an
		goto a
	}
	Bz = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cR = Bz
eJ:
	nB = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < nB {
		goto a6
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = nC
	if nC != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	BA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	BB = m.G9
	nD = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[12])))
	nF = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[136])))
	if BA != BB {
		goto eK
	}
	BC = m.Env.PyDict_SetItem(m, c, nF, nE)
	a = m.M
	nG = BC
eL:
	nH = 0
	if nH <= nG {
		goto eM
	}
	d = nH
	e = 264
	f = c
	g = an
	goto a
eK:
	BD = m.Env.PyObject_SetItem(m, c, nF, nE)
	a = m.M
	nG = BD
	goto eL
eM:
	BE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	BF = m.G9
	BG = m.G1
	nI = *(*int32)(unsafe.Add(a, uint32(BG)+uint32(_consts[137])))
	if BE != BF {
		goto eN
	}
	BH = m.G5
	BI = m.Env.PyDict_SetItem(m, c, nI, BH)
	a = m.M
	nJ = BI
eO:
	nK = 0
	if nK <= nJ {
		goto eP
	}
	d = nK
	e = 266
	f = c
	g = an
	goto a
eN:
	BJ = m.G5
	BK = m.Env.PyObject_SetItem(m, c, nI, BJ)
	a = m.M
	nJ = BK
	goto eO
eP:
	BL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	BM = m.G9
	BN = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(BN)+uint32(_consts[138])))
	if BL != BM {
		goto eQ
	}
	BO = m.G5
	BP = m.Env.PyDict_SetItem(m, c, nL, BO)
	a = m.M
	nM = BP
eR:
	nN = 0
	if nN <= nM {
		goto eS
	}
	d = nN
	e = 267
	f = c
	g = an
	goto a
eQ:
	BQ = m.G5
	BR = m.Env.PyObject_SetItem(m, c, nL, BQ)
	a = m.M
	nM = BR
	goto eR
eS:
	BS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	BT = m.G9
	BU = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(BU)+uint32(_consts[139])))
	if BS != BT {
		goto eT
	}
	BV = m.G5
	BW = m.Env.PyDict_SetItem(m, c, nO, BV)
	a = m.M
	nP = BW
eU:
	nQ = 0
	if nQ <= nP {
		goto eV
	}
	d = nQ
	e = 268
	f = c
	g = an
	goto a
eT:
	BX = m.G5
	BY = m.Env.PyObject_SetItem(m, c, nO, BX)
	a = m.M
	nP = BY
	goto eU
eV:
	nR = 0
	bC = m.G1
	BZ = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[140])))
	B0 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[37])))
	B1 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[1])))
	B2 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[141])))
	ek = Fn11115(m, bC+835232, BZ, nR, B0, B1, B2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ek
	if ek != 0 {
		goto eW
	}
	j = nR
	k = 270
b:
	cj = j
	ck = k
	cl = 1
	cm = c
	goto i
eW:
	B3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ek)
	a = m.M
	B4 = m.G1
	B5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	el = *(*int32)(unsafe.Add(a, uint32(B4)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(B5)+64)) = el
	nS = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < nS {
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(el))) = nS + 1
eX:
	B6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B7 = m.G9
	B8 = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(B8)+uint32(_consts[61])))
	nU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if B6 != B7 {
		goto eY
	}
	B9 = m.Env.PyDict_SetItem(m, c, nT, nU)
	a = m.M
	nV = B9
eZ:
	nW = 0
	if nW <= nV {
		goto e0
	}
	d = nW
	e = 270
	f = c
	g = 1
	goto a
eY:
	Ca = m.Env.PyObject_SetItem(m, c, nT, nU)
	a = m.M
	nV = Ca
	goto eZ
e0:
	em = *(*int32)(unsafe.Add(a, uint32(b)+56))
	nX = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < nX {
		goto a7
	}
	nY = nX + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = nY
	if nY != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
a7:
	en = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = en
	bD = m.G1
	Cb = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[143])))
	Cc = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[37])))
	Cd = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[1])))
	Ce = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[144])))
	eo = Fn11115(m, bD+835248, Cb, en, Cc, Cd, Ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eo
	if eo == 0 {
		j = en
		k = 353
		goto b
	}
	Cf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eo)
	a = m.M
	Cg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Ch = m.G9
	Ci = m.G1
	nZ = *(*int32)(unsafe.Add(a, uint32(Ci)+uint32(_consts[145])))
	n0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Cg != Ch {
		goto e1
	}
	Cj = m.Env.PyDict_SetItem(m, c, nZ, n0)
	a = m.M
	n1 = Cj
e2:
	n2 = 0
	if n2 <= n1 {
		goto e3
	}
	d = n2
	e = 353
	f = c
	g = 1
	goto a
e1:
	Ck = m.Env.PyObject_SetItem(m, c, nZ, n0)
	a = m.M
	n1 = Ck
	goto e2
e3:
	ep = *(*int32)(unsafe.Add(a, uint32(b)+56))
	n3 = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < n3 {
		goto a8
	}
	n4 = n3 + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = n4
	if n4 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
a8:
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eq
	bE = m.G1
	Cl = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[146])))
	Cm = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[37])))
	Cn = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[1])))
	Co = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[147])))
	er = Fn11115(m, bE+835264, Cl, eq, Cm, Cn, Co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = er
	if er == 0 {
		j = eq
		k = 364
		goto b
	}
	Cp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, er)
	a = m.M
	Cq = m.G1
	Cr = *(*int32)(unsafe.Add(a, uint32(b)+56))
	es = *(*int32)(unsafe.Add(a, uint32(Cq)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(Cr)+64)) = es
	n5 = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < n5 {
		goto e4
	}
	*(*int32)(unsafe.Add(a, uint32(es))) = n5 + 1
e4:
	Cs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Ct = m.G9
	Cu = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(Cu)+uint32(_consts[148])))
	n7 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Cs != Ct {
		goto e5
	}
	Cv = m.Env.PyDict_SetItem(m, c, n6, n7)
	a = m.M
	n8 = Cv
e6:
	n9 = 0
	if n9 <= n8 {
		goto e7
	}
	d = n9
	e = 364
	f = c
	g = 1
	goto a
e5:
	Cw = m.Env.PyObject_SetItem(m, c, n6, n7)
	a = m.M
	n8 = Cw
	goto e6
e7:
	et = *(*int32)(unsafe.Add(a, uint32(b)+56))
	oa = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < oa {
		goto a9
	}
	ob = oa + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = ob
	if ob != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
a9:
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eu
	bF = m.G1
	Cx = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[149])))
	Cy = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[37])))
	Cz = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[1])))
	CA = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[150])))
	ev = Fn11115(m, bF+835280, Cx, eu, Cy, Cz, CA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ev
	if ev == 0 {
		j = eu
		k = 374
		goto b
	}
	CB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ev)
	a = m.M
	CC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	CD = m.G9
	CE = m.G1
	oc = *(*int32)(unsafe.Add(a, uint32(CE)+uint32(_consts[151])))
	od = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if CC != CD {
		goto e8
	}
	CF = m.Env.PyDict_SetItem(m, c, oc, od)
	a = m.M
	oe = CF
e9:
	of = 0
	if of <= oe {
		goto fa
	}
	d = of
	e = 374
	f = c
	g = 1
	goto a
e8:
	CG = m.Env.PyObject_SetItem(m, c, oc, od)
	a = m.M
	oe = CG
	goto e9
fa:
	ew = *(*int32)(unsafe.Add(a, uint32(b)+56))
	og = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < og {
		goto ba
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(ew))) = oh
	if oh != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
ba:
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ex
	bG = m.G1
	CH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[152])))
	CI = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[37])))
	CJ = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[1])))
	CK = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[153])))
	ey = Fn11115(m, bG+835296, CH, ex, CI, CJ, CK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ey
	if ey == 0 {
		j = ex
		k = 382
		goto b
	}
	CL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ey)
	a = m.M
	CM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	CN = m.G9
	CO = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(CO)+uint32(_consts[154])))
	oj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if CM != CN {
		goto fb
	}
	CP = m.Env.PyDict_SetItem(m, c, oi, oj)
	a = m.M
	ok = CP
fc:
	ol = 0
	if ol <= ok {
		goto fd
	}
	d = ol
	e = 382
	f = c
	g = 1
	goto a
fb:
	CQ = m.Env.PyObject_SetItem(m, c, oi, oj)
	a = m.M
	ok = CQ
	goto fc
fd:
	ez = *(*int32)(unsafe.Add(a, uint32(b)+56))
	om = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < om {
		goto bb
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = on
	if on != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
bb:
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eA
	bH = m.G1
	CR = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[155])))
	CS = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[37])))
	CT = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[1])))
	CU = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[156])))
	eB = Fn11115(m, bH+835312, CR, eA, CS, CT, CU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eB
	if eB == 0 {
		j = eA
		k = 385
		goto b
	}
	CV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eB)
	a = m.M
	CW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	CX = m.G9
	CY = m.G1
	oo = *(*int32)(unsafe.Add(a, uint32(CY)+uint32(_consts[157])))
	op = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if CW != CX {
		goto fe
	}
	CZ = m.Env.PyDict_SetItem(m, c, oo, op)
	a = m.M
	oq = CZ
ff:
	or = 0
	if or <= oq {
		goto fg
	}
	d = or
	e = 385
	f = c
	g = 1
	goto a
fe:
	C0 = m.Env.PyObject_SetItem(m, c, oo, op)
	a = m.M
	oq = C0
	goto ff
fg:
	eC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	os = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < os {
		goto bc
	}
	ot = os + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = ot
	if ot != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
bc:
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eD
	bI = m.G1
	C1 = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[158])))
	C2 = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[37])))
	C3 = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[1])))
	C4 = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[159])))
	eE = Fn11115(m, bI+835328, C1, eD, C2, C3, C4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eE
	if eE == 0 {
		j = eD
		k = 393
		goto b
	}
	C5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eE)
	a = m.M
	C6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C7 = m.G9
	C8 = m.G1
	ou = *(*int32)(unsafe.Add(a, uint32(C8)+uint32(_consts[160])))
	ov = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if C6 != C7 {
		goto fh
	}
	C9 = m.Env.PyDict_SetItem(m, c, ou, ov)
	a = m.M
	ow = C9
fi:
	ox = 0
	if ox <= ow {
		goto fj
	}
	d = ox
	e = 393
	f = c
	g = 1
	goto a
fh:
	Da = m.Env.PyObject_SetItem(m, c, ou, ov)
	a = m.M
	ow = Da
	goto fi
fj:
	eF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	oy = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < oy {
		goto bd
	}
	oz = oy + -1
	*(*int32)(unsafe.Add(a, uint32(eF))) = oz
	if oz != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
bd:
	eG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eG
	bJ = m.G1
	Db = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[161])))
	Dc = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[37])))
	Dd = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[1])))
	De = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[162])))
	eH = Fn11115(m, bJ+835344, Db, eG, Dc, Dd, De)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eH
	if eH == 0 {
		j = eG
		k = 429
		goto b
	}
	Df = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eH)
	a = m.M
	Dg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Dh = m.G9
	Di = m.G1
	oA = *(*int32)(unsafe.Add(a, uint32(Di)+uint32(_consts[163])))
	oB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Dg != Dh {
		goto fk
	}
	Dj = m.Env.PyDict_SetItem(m, c, oA, oB)
	a = m.M
	oC = Dj
fl:
	oD = 0
	if oD <= oC {
		goto fm
	}
	d = oD
	e = 429
	f = c
	g = 1
	goto a
fk:
	Dk = m.Env.PyObject_SetItem(m, c, oA, oB)
	a = m.M
	oC = Dk
	goto fl
fm:
	eI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	oE = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < oE {
		goto be
	}
	oF = oE + -1
	*(*int32)(unsafe.Add(a, uint32(eI))) = oF
	if oF != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
be:
	eJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eJ
	bK = m.G1
	Dl = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[164])))
	Dm = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[37])))
	Dn = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[1])))
	Do = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[165])))
	eK = Fn11115(m, bK+835360, Dl, eJ, Dm, Dn, Do)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eK
	if eK == 0 {
		j = eJ
		k = 438
		goto b
	}
	Dp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eK)
	a = m.M
	Dq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Dr = m.G9
	Ds = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(Ds)+uint32(_consts[166])))
	oH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Dq != Dr {
		goto fn
	}
	Dt = m.Env.PyDict_SetItem(m, c, oG, oH)
	a = m.M
	oI = Dt
fo:
	oJ = 0
	if oJ <= oI {
		goto fp
	}
	d = oJ
	e = 438
	f = c
	g = 1
	goto a
fn:
	Du = m.Env.PyObject_SetItem(m, c, oG, oH)
	a = m.M
	oI = Du
	goto fo
fp:
	eL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	oK = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < oK {
		goto bf
	}
	oL = oK + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = oL
	if oL != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
bf:
	eM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eM
	bL = m.G1
	Dv = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[167])))
	Dw = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[37])))
	Dx = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[1])))
	Dy = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[168])))
	eN = Fn11115(m, bL+835376, Dv, eM, Dw, Dx, Dy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eN
	if eN == 0 {
		j = eM
		k = 453
		goto b
	}
	Dz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eN)
	a = m.M
	DA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	DB = m.G9
	DC = m.G1
	oM = *(*int32)(unsafe.Add(a, uint32(DC)+uint32(_consts[169])))
	oN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if DA != DB {
		goto fq
	}
	DD = m.Env.PyDict_SetItem(m, c, oM, oN)
	a = m.M
	oO = DD
fr:
	oP = 0
	if oP <= oO {
		goto fs
	}
	d = oP
	e = 453
	f = c
	g = 1
	goto a
fq:
	DE = m.Env.PyObject_SetItem(m, c, oM, oN)
	a = m.M
	oO = DE
	goto fr
fs:
	eO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	oQ = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < oQ {
		goto bg
	}
	oR = oQ + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = oR
	if oR != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
bg:
	eP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eP
	bM = m.G1
	DF = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[170])))
	DG = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[37])))
	DH = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[1])))
	DI = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[171])))
	eQ = Fn11115(m, bM+835392, DF, eP, DG, DH, DI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eQ
	if eQ == 0 {
		j = eP
		k = 488
		goto b
	}
	DJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eQ)
	a = m.M
	DK = m.G1
	DL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	eR = *(*int32)(unsafe.Add(a, uint32(DK)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(DL)+64)) = eR
	oS = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < oS {
		goto ft
	}
	*(*int32)(unsafe.Add(a, uint32(eR))) = oS + 1
ft:
	DM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	DN = m.G9
	DO = m.G1
	oT = *(*int32)(unsafe.Add(a, uint32(DO)+uint32(_consts[172])))
	oU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if DM != DN {
		goto fu
	}
	DP = m.Env.PyDict_SetItem(m, c, oT, oU)
	a = m.M
	oV = DP
fv:
	oW = 0
	if oW <= oV {
		goto fw
	}
	d = oW
	e = 488
	f = c
	g = 1
	goto a
fu:
	DQ = m.Env.PyObject_SetItem(m, c, oT, oU)
	a = m.M
	oV = DQ
	goto fv
fw:
	eS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	oX = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < oX {
		goto bh
	}
	oY = oX + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = oY
	if oY != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
bh:
	eT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eT
	bN = m.G1
	DR = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[173])))
	DS = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[37])))
	DT = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[1])))
	DU = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[174])))
	eU = Fn11115(m, bN+835408, DR, eT, DS, DT, DU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eU
	if eU == 0 {
		j = eT
		k = 496
		goto b
	}
	DV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eU)
	a = m.M
	DW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	DX = m.G9
	DY = m.G1
	oZ = *(*int32)(unsafe.Add(a, uint32(DY)+uint32(_consts[175])))
	o0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if DW != DX {
		goto fx
	}
	DZ = m.Env.PyDict_SetItem(m, c, oZ, o0)
	a = m.M
	o1 = DZ
fy:
	o2 = 0
	if o2 <= o1 {
		goto fz
	}
	d = o2
	e = 496
	f = c
	g = 1
	goto a
fx:
	D0 = m.Env.PyObject_SetItem(m, c, oZ, o0)
	a = m.M
	o1 = D0
	goto fy
fz:
	eV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	o3 = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < o3 {
		goto bi
	}
	o4 = o3 + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = o4
	if o4 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
bi:
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eW
	bO = m.G1
	D1 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[176])))
	D2 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[37])))
	D3 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[1])))
	D4 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[177])))
	eX = Fn11115(m, bO+835424, D1, eW, D2, D3, D4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eX
	if eX == 0 {
		j = eW
		k = 536
		goto b
	}
	D5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eX)
	a = m.M
	D6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D7 = m.G9
	D8 = m.G1
	o5 = *(*int32)(unsafe.Add(a, uint32(D8)+uint32(_consts[178])))
	o6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if D6 != D7 {
		goto fA
	}
	D9 = m.Env.PyDict_SetItem(m, c, o5, o6)
	a = m.M
	o7 = D9
fB:
	o8 = 0
	if o8 <= o7 {
		goto fC
	}
	d = o8
	e = 536
	f = c
	g = 1
	goto a
fA:
	Ea = m.Env.PyObject_SetItem(m, c, o5, o6)
	a = m.M
	o7 = Ea
	goto fB
fC:
	eY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	o9 = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < o9 {
		goto bj
	}
	pa = o9 + -1
	*(*int32)(unsafe.Add(a, uint32(eY))) = pa
	if pa != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, eY)
	a = m.M
bj:
	eZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eZ
	bP = m.G1
	Eb = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[179])))
	Ec = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[37])))
	Ed = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[1])))
	Ee = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[180])))
	e0 = Fn11115(m, bP+835440, Eb, eZ, Ec, Ed, Ee)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e0
	if e0 == 0 {
		j = eZ
		k = 552
		goto b
	}
	Ef = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e0)
	a = m.M
	Eg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Eh = m.G9
	Ei = m.G1
	pb = *(*int32)(unsafe.Add(a, uint32(Ei)+uint32(_consts[181])))
	pc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Eg != Eh {
		goto fD
	}
	Ej = m.Env.PyDict_SetItem(m, c, pb, pc)
	a = m.M
	pd = Ej
fE:
	pe = 0
	if pe <= pd {
		goto fF
	}
	d = pe
	e = 552
	f = c
	g = 1
	goto a
fD:
	Ek = m.Env.PyObject_SetItem(m, c, pb, pc)
	a = m.M
	pd = Ek
	goto fE
fF:
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	pf = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < pf {
		goto bk
	}
	pg = pf + -1
	*(*int32)(unsafe.Add(a, uint32(e1))) = pg
	if pg != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, e1)
	a = m.M
bk:
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e2
	bQ = m.G1
	El = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[182])))
	Em = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[37])))
	En = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[1])))
	Eo = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[183])))
	e3 = Fn11115(m, bQ+835456, El, e2, Em, En, Eo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e3
	if e3 == 0 {
		j = e2
		k = 561
		goto b
	}
	Ep = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e3)
	a = m.M
	Eq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Er = m.G9
	Es = m.G1
	ph = *(*int32)(unsafe.Add(a, uint32(Es)+uint32(_consts[184])))
	pi = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Eq != Er {
		goto fG
	}
	Et = m.Env.PyDict_SetItem(m, c, ph, pi)
	a = m.M
	pj = Et
fH:
	pk = 0
	if pk <= pj {
		goto fI
	}
	d = pk
	e = 561
	f = c
	g = 1
	goto a
fG:
	Eu = m.Env.PyObject_SetItem(m, c, ph, pi)
	a = m.M
	pj = Eu
	goto fH
fI:
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	pl = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < pl {
		goto bl
	}
	pm = pl + -1
	*(*int32)(unsafe.Add(a, uint32(e4))) = pm
	if pm != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, e4)
	a = m.M
bl:
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e5
	bR = m.G1
	Ev = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[185])))
	Ew = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[37])))
	Ex = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[1])))
	Ey = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[186])))
	e6 = Fn11115(m, bR+835472, Ev, e5, Ew, Ex, Ey)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e6
	if e6 == 0 {
		j = e5
		k = 571
		goto b
	}
	Ez = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e6)
	a = m.M
	EA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	EB = m.G9
	EC = m.G1
	pn = *(*int32)(unsafe.Add(a, uint32(EC)+uint32(_consts[187])))
	po = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if EA != EB {
		goto fJ
	}
	ED = m.Env.PyDict_SetItem(m, c, pn, po)
	a = m.M
	pp = ED
fK:
	pq = 0
	if pq <= pp {
		goto fL
	}
	d = pq
	e = 571
	f = c
	g = 1
	goto a
fJ:
	EE = m.Env.PyObject_SetItem(m, c, pn, po)
	a = m.M
	pp = EE
	goto fK
fL:
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	pr = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < pr {
		goto bm
	}
	ps = pr + -1
	*(*int32)(unsafe.Add(a, uint32(e7))) = ps
	if ps != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, e7)
	a = m.M
bm:
	e8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e8
	bS = m.G1
	EF = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[188])))
	EG = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[37])))
	EH = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[1])))
	EI = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[189])))
	e9 = Fn11115(m, bS+835488, EF, e8, EG, EH, EI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e9
	if e9 == 0 {
		j = e8
		k = 612
		goto b
	}
	EJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e9)
	a = m.M
	EK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	EL = m.G9
	EM = m.G1
	pt = *(*int32)(unsafe.Add(a, uint32(EM)+uint32(_consts[190])))
	pu = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if EK != EL {
		goto fM
	}
	EN = m.Env.PyDict_SetItem(m, c, pt, pu)
	a = m.M
	pv = EN
fN:
	pw = 0
	if pw <= pv {
		goto fO
	}
	d = pw
	e = 612
	f = c
	g = 1
	goto a
fM:
	EO = m.Env.PyObject_SetItem(m, c, pt, pu)
	a = m.M
	pv = EO
	goto fN
fO:
	fa = *(*int32)(unsafe.Add(a, uint32(b)+56))
	px = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < px {
		goto bn
	}
	py = px + -1
	*(*int32)(unsafe.Add(a, uint32(fa))) = py
	if py != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, fa)
	a = m.M
bn:
	fb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fb
	bT = m.G1
	EP = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[191])))
	EQ = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[37])))
	ER = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[1])))
	ES = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[192])))
	fc = Fn11115(m, bT+835504, EP, fb, EQ, ER, ES)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fc
	if fc == 0 {
		j = fb
		k = 633
		goto b
	}
	ET = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fc)
	a = m.M
	EU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	EV = m.G9
	EW = m.G1
	pz = *(*int32)(unsafe.Add(a, uint32(EW)+uint32(_consts[193])))
	pA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if EU != EV {
		goto fP
	}
	EX = m.Env.PyDict_SetItem(m, c, pz, pA)
	a = m.M
	pB = EX
fQ:
	pC = 0
	if pC <= pB {
		goto fR
	}
	d = pC
	e = 633
	f = c
	g = 1
	goto a
fP:
	EY = m.Env.PyObject_SetItem(m, c, pz, pA)
	a = m.M
	pB = EY
	goto fQ
fR:
	fd = *(*int32)(unsafe.Add(a, uint32(b)+56))
	pD = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < pD {
		goto bo
	}
	pE = pD + -1
	*(*int32)(unsafe.Add(a, uint32(fd))) = pE
	if pE != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, fd)
	a = m.M
bo:
	fe = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fe
	bU = m.G1
	EZ = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[194])))
	E0 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[37])))
	E1 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[1])))
	E2 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[195])))
	ff = Fn11115(m, bU+835520, EZ, fe, E0, E1, E2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ff
	if ff == 0 {
		j = fe
		k = 643
		goto b
	}
	E3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ff)
	a = m.M
	E4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E5 = m.G9
	E6 = m.G1
	pF = *(*int32)(unsafe.Add(a, uint32(E6)+uint32(_consts[196])))
	pG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if E4 != E5 {
		goto fS
	}
	E7 = m.Env.PyDict_SetItem(m, c, pF, pG)
	a = m.M
	pH = E7
fT:
	pI = 0
	if pI <= pH {
		goto fU
	}
	d = pI
	e = 643
	f = c
	g = 1
	goto a
fS:
	E8 = m.Env.PyObject_SetItem(m, c, pF, pG)
	a = m.M
	pH = E8
	goto fT
fU:
	fg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	pJ = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < pJ {
		goto bp
	}
	pK = pJ + -1
	*(*int32)(unsafe.Add(a, uint32(fg))) = pK
	if pK != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, fg)
	a = m.M
bp:
	fh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fh
	bV = m.G1
	E9 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[197])))
	Fa = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[37])))
	Fb = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[1])))
	Fc = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[198])))
	fi = Fn11115(m, bV+835536, E9, fh, Fa, Fb, Fc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fi
	if fi == 0 {
		j = fh
		k = 648
		goto b
	}
	Fd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fi)
	a = m.M
	Fe = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Ff = m.G9
	Fg = m.G1
	pL = *(*int32)(unsafe.Add(a, uint32(Fg)+uint32(_consts[199])))
	pM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Fe != Ff {
		goto fV
	}
	Fh = m.Env.PyDict_SetItem(m, c, pL, pM)
	a = m.M
	pN = Fh
fW:
	pO = 0
	if pO <= pN {
		goto fX
	}
	d = pO
	e = 648
	f = c
	g = 1
	goto a
fV:
	Fi = m.Env.PyObject_SetItem(m, c, pL, pM)
	a = m.M
	pN = Fi
	goto fW
fX:
	fj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	pP = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < pP {
		goto bq
	}
	pQ = pP + -1
	*(*int32)(unsafe.Add(a, uint32(fj))) = pQ
	if pQ != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, fj)
	a = m.M
bq:
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fk
	bW = m.G1
	Fj = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[200])))
	Fk = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[37])))
	Fl = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[1])))
	Fm = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[201])))
	fl = Fn11115(m, bW+835552, Fj, fk, Fk, Fl, Fm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fl
	if fl == 0 {
		j = fk
		k = 661
		goto b
	}
	Fn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fl)
	a = m.M
	Fo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fp = m.G9
	Fq = m.G1
	pR = *(*int32)(unsafe.Add(a, uint32(Fq)+uint32(_consts[202])))
	pS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Fo != Fp {
		goto fY
	}
	Fr = m.Env.PyDict_SetItem(m, c, pR, pS)
	a = m.M
	pT = Fr
fZ:
	pU = 0
	if pU <= pT {
		goto f0
	}
	d = pU
	e = 661
	f = c
	g = 1
	goto a
fY:
	Fs = m.Env.PyObject_SetItem(m, c, pR, pS)
	a = m.M
	pT = Fs
	goto fZ
f0:
	fm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	pV = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < pV {
		goto br
	}
	pW = pV + -1
	*(*int32)(unsafe.Add(a, uint32(fm))) = pW
	if pW != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, fm)
	a = m.M
br:
	fn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fn
	bX = m.G1
	Ft = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[203])))
	Fu = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[37])))
	Fv = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[1])))
	Fw = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[204])))
	fo = Fn11115(m, bX+835568, Ft, fn, Fu, Fv, Fw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fo
	if fo == 0 {
		j = fn
		k = 679
		goto b
	}
	Fx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fo)
	a = m.M
	Fy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fz = m.G9
	FA = m.G1
	pX = *(*int32)(unsafe.Add(a, uint32(FA)+uint32(_consts[205])))
	pY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Fy != Fz {
		goto f1
	}
	FB = m.Env.PyDict_SetItem(m, c, pX, pY)
	a = m.M
	pZ = FB
f2:
	p0 = 0
	if p0 <= pZ {
		goto f3
	}
	d = p0
	e = 679
	f = c
	g = 1
	goto a
f1:
	FC = m.Env.PyObject_SetItem(m, c, pX, pY)
	a = m.M
	pZ = FC
	goto f2
f3:
	fp = *(*int32)(unsafe.Add(a, uint32(b)+56))
	p1 = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < p1 {
		goto bs
	}
	p2 = p1 + -1
	*(*int32)(unsafe.Add(a, uint32(fp))) = p2
	if p2 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, fp)
	a = m.M
bs:
	fq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fq
	bY = m.G1
	FD = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[206])))
	FE = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[37])))
	FF = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[1])))
	FG = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[207])))
	fr = Fn11115(m, bY+835584, FD, fq, FE, FF, FG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fr
	if fr == 0 {
		j = fq
		k = 686
		goto b
	}
	FH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fr)
	a = m.M
	FI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	FJ = m.G9
	FK = m.G1
	p3 = *(*int32)(unsafe.Add(a, uint32(FK)+uint32(_consts[208])))
	p4 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if FI != FJ {
		goto f4
	}
	FL = m.Env.PyDict_SetItem(m, c, p3, p4)
	a = m.M
	p5 = FL
f5:
	p6 = 0
	if p6 <= p5 {
		goto f6
	}
	d = p6
	e = 686
	f = c
	g = 1
	goto a
f4:
	FM = m.Env.PyObject_SetItem(m, c, p3, p4)
	a = m.M
	p5 = FM
	goto f5
f6:
	fs = *(*int32)(unsafe.Add(a, uint32(b)+56))
	p7 = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < p7 {
		goto bt
	}
	p8 = p7 + -1
	*(*int32)(unsafe.Add(a, uint32(fs))) = p8
	if p8 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, fs)
	a = m.M
bt:
	ft = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ft
	bZ = m.G1
	FN = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[209])))
	FO = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[37])))
	FP = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[1])))
	FQ = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[210])))
	fu = Fn11115(m, bZ+835600, FN, ft, FO, FP, FQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fu
	if fu == 0 {
		j = ft
		k = 710
		goto b
	}
	FR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fu)
	a = m.M
	FS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	FT = m.G9
	FU = m.G1
	p9 = *(*int32)(unsafe.Add(a, uint32(FU)+uint32(_consts[211])))
	qa = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if FS != FT {
		goto f7
	}
	FV = m.Env.PyDict_SetItem(m, c, p9, qa)
	a = m.M
	qb = FV
f8:
	qc = 0
	if qc <= qb {
		goto f9
	}
	d = qc
	e = 710
	f = c
	g = 1
	goto a
f7:
	FW = m.Env.PyObject_SetItem(m, c, p9, qa)
	a = m.M
	qb = FW
	goto f8
f9:
	fv = *(*int32)(unsafe.Add(a, uint32(b)+56))
	qd = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < qd {
		goto bu
	}
	qe = qd + -1
	*(*int32)(unsafe.Add(a, uint32(fv))) = qe
	if qe != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, fv)
	a = m.M
bu:
	fw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fw
	b0 = m.G1
	FX = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[212])))
	FY = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[37])))
	FZ = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[1])))
	F0 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[213])))
	fx = Fn11115(m, b0+835616, FX, fw, FY, FZ, F0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fx
	if fx == 0 {
		j = fw
		k = 726
		goto b
	}
	F1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fx)
	a = m.M
	F2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F3 = m.G9
	F4 = m.G1
	qf = *(*int32)(unsafe.Add(a, uint32(F4)+uint32(_consts[214])))
	qg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if F2 != F3 {
		goto ga
	}
	F5 = m.Env.PyDict_SetItem(m, c, qf, qg)
	a = m.M
	qh = F5
gb:
	qi = 0
	if qi <= qh {
		goto gc
	}
	d = qi
	e = 726
	f = c
	g = 1
	goto a
ga:
	F6 = m.Env.PyObject_SetItem(m, c, qf, qg)
	a = m.M
	qh = F6
	goto gb
gc:
	fy = *(*int32)(unsafe.Add(a, uint32(b)+56))
	qj = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < qj {
		goto bv
	}
	qk = qj + -1
	*(*int32)(unsafe.Add(a, uint32(fy))) = qk
	if qk != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, fy)
	a = m.M
bv:
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fz
	b1 = m.G1
	F7 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[215])))
	F8 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[37])))
	F9 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[1])))
	Ga = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[216])))
	fA = Fn11115(m, b1+835632, F7, fz, F8, F9, Ga)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fA
	if fA == 0 {
		j = fz
		k = 735
		goto b
	}
	Gb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fA)
	a = m.M
	Gc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Gd = m.G9
	Ge = m.G1
	ql = *(*int32)(unsafe.Add(a, uint32(Ge)+uint32(_consts[217])))
	qm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Gc != Gd {
		goto gd
	}
	Gf = m.Env.PyDict_SetItem(m, c, ql, qm)
	a = m.M
	qn = Gf
ge:
	qo = 0
	if qo <= qn {
		goto gf
	}
	d = qo
	e = 735
	f = c
	g = 1
	goto a
gd:
	Gg = m.Env.PyObject_SetItem(m, c, ql, qm)
	a = m.M
	qn = Gg
	goto ge
gf:
	fB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	qp = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < qp {
		goto bw
	}
	qq = qp + -1
	*(*int32)(unsafe.Add(a, uint32(fB))) = qq
	if qq != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, fB)
	a = m.M
bw:
	fC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fC
	b2 = m.G1
	Gh = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[218])))
	Gi = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[37])))
	Gj = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[1])))
	Gk = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[219])))
	fD = Fn11115(m, b2+835648, Gh, fC, Gi, Gj, Gk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fD
	if fD == 0 {
		j = fC
		k = 757
		goto b
	}
	Gl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fD)
	a = m.M
	Gm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Gn = m.G9
	Go = m.G1
	qr = *(*int32)(unsafe.Add(a, uint32(Go)+uint32(_consts[220])))
	qs = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Gm != Gn {
		goto gg
	}
	Gp = m.Env.PyDict_SetItem(m, c, qr, qs)
	a = m.M
	qt = Gp
gh:
	qu = 0
	if qu <= qt {
		goto gi
	}
	d = qu
	e = 757
	f = c
	g = 1
	goto a
gg:
	Gq = m.Env.PyObject_SetItem(m, c, qr, qs)
	a = m.M
	qt = Gq
	goto gh
gi:
	fE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	qv = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < qv {
		goto bx
	}
	qw = qv + -1
	*(*int32)(unsafe.Add(a, uint32(fE))) = qw
	if qw != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, fE)
	a = m.M
bx:
	fF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fF
	b3 = m.G1
	Gr = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[221])))
	Gs = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[37])))
	Gt = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[1])))
	Gu = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[222])))
	fG = Fn11115(m, b3+835664, Gr, fF, Gs, Gt, Gu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fG
	if fG == 0 {
		j = fF
		k = 786
		goto b
	}
	Gv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fG)
	a = m.M
	Gw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Gx = m.G9
	Gy = m.G1
	qx = *(*int32)(unsafe.Add(a, uint32(Gy)+uint32(_consts[223])))
	qy = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Gw != Gx {
		goto gj
	}
	Gz = m.Env.PyDict_SetItem(m, c, qx, qy)
	a = m.M
	qz = Gz
gk:
	qA = 0
	if qA <= qz {
		goto gl
	}
	d = qA
	e = 786
	f = c
	g = 1
	goto a
gj:
	GA = m.Env.PyObject_SetItem(m, c, qx, qy)
	a = m.M
	qz = GA
	goto gk
gl:
	fH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	qB = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < qB {
		goto by
	}
	qC = qB + -1
	*(*int32)(unsafe.Add(a, uint32(fH))) = qC
	if qC != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, fH)
	a = m.M
by:
	fI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fI
	b4 = m.G1
	GB = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[224])))
	GC = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[37])))
	GD = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[1])))
	GE = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[225])))
	fJ = Fn11115(m, b4+835680, GB, fI, GC, GD, GE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fJ
	if fJ == 0 {
		j = fI
		k = 816
		goto b
	}
	GF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fJ)
	a = m.M
	GG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	GH = m.G9
	GI = m.G1
	qD = *(*int32)(unsafe.Add(a, uint32(GI)+uint32(_consts[226])))
	qE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if GG != GH {
		goto gm
	}
	GJ = m.Env.PyDict_SetItem(m, c, qD, qE)
	a = m.M
	qF = GJ
gn:
	qG = 0
	if qG <= qF {
		goto gp
	}
	d = qG
	e = 816
	f = c
	g = 1
	goto a
gm:
	GK = m.Env.PyObject_SetItem(m, c, qD, qE)
	a = m.M
	qF = GK
	goto gn
gp:
	fK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	qH = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < qH {
		goto bz
	}
	qI = qH + -1
	*(*int32)(unsafe.Add(a, uint32(fK))) = qI
	if qI != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, fK)
	a = m.M
bz:
	fL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fL
	b5 = m.G1
	GL = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[227])))
	GM = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[37])))
	GN = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[1])))
	GO = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[228])))
	fM = Fn11115(m, b5+835696, GL, fL, GM, GN, GO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fM
	if fM == 0 {
		j = fL
		k = 831
		goto b
	}
	GP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fM)
	a = m.M
	GQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	GR = m.G9
	GS = m.G1
	qJ = *(*int32)(unsafe.Add(a, uint32(GS)+uint32(_consts[229])))
	qK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if GQ != GR {
		goto gq
	}
	GT = m.Env.PyDict_SetItem(m, c, qJ, qK)
	a = m.M
	qL = GT
gr:
	qM = 0
	if qM <= qL {
		goto gs
	}
	d = qM
	e = 831
	f = c
	g = 1
	goto a
gq:
	GU = m.Env.PyObject_SetItem(m, c, qJ, qK)
	a = m.M
	qL = GU
	goto gr
gs:
	fN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	qN = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < qN {
		goto bA
	}
	qO = qN + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = qO
	if qO != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
bA:
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fO
	b6 = m.G1
	GV = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[230])))
	GW = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[37])))
	GX = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[1])))
	GY = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[231])))
	fP = Fn11115(m, b6+835712, GV, fO, GW, GX, GY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fP
	if fP == 0 {
		j = fO
		k = 860
		goto b
	}
	GZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fP)
	a = m.M
	G4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Ha = m.G9
	Hb = m.G1
	qP = *(*int32)(unsafe.Add(a, uint32(Hb)+uint32(_consts[232])))
	qQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if G4 != Ha {
		goto gt
	}
	Hc = m.Env.PyDict_SetItem(m, c, qP, qQ)
	a = m.M
	qR = Hc
gu:
	qS = 0
	if qS <= qR {
		goto gv
	}
	d = qS
	e = 860
	f = c
	g = 1
	goto a
gt:
	Hd = m.Env.PyObject_SetItem(m, c, qP, qQ)
	a = m.M
	qR = Hd
	goto gu
gv:
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	qT = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < qT {
		goto bB
	}
	qU = qT + -1
	*(*int32)(unsafe.Add(a, uint32(fQ))) = qU
	if qU != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, fQ)
	a = m.M
bB:
	fR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fR
	b7 = m.G1
	He = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[233])))
	Hf = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[37])))
	Hg = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[1])))
	Hh = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[234])))
	fS = Fn11115(m, b7+835728, He, fR, Hf, Hg, Hh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fS
	if fS == 0 {
		j = fR
		k = 863
		goto b
	}
	Hi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fS)
	a = m.M
	Hj = m.G1
	Hk = *(*int32)(unsafe.Add(a, uint32(b)+56))
	fT = *(*int32)(unsafe.Add(a, uint32(Hj)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(Hk)+64)) = fT
	qV = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < qV {
		goto gw
	}
	*(*int32)(unsafe.Add(a, uint32(fT))) = qV + 1
gw:
	Hl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Hm = m.G9
	Hn = m.G1
	qW = *(*int32)(unsafe.Add(a, uint32(Hn)+uint32(_consts[235])))
	qX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Hl != Hm {
		goto gx
	}
	Ho = m.Env.PyDict_SetItem(m, c, qW, qX)
	a = m.M
	qY = Ho
gy:
	qZ = 0
	if qZ <= qY {
		goto gz
	}
	d = qZ
	e = 863
	f = c
	g = 1
	goto a
gx:
	Hp = m.Env.PyObject_SetItem(m, c, qW, qX)
	a = m.M
	qY = Hp
	goto gy
gz:
	fU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	q0 = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < q0 {
		goto bC
	}
	q1 = q0 + -1
	*(*int32)(unsafe.Add(a, uint32(fU))) = q1
	if q1 != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, fU)
	a = m.M
bC:
	fV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fV
	b8 = m.G1
	Hq = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[236])))
	Hr = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[37])))
	Hs = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[1])))
	Ht = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[237])))
	fW = Fn11115(m, b8+835744, Hq, fV, Hr, Hs, Ht)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fW
	if fW == 0 {
		j = fV
		k = 871
		goto b
	}
	Hu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fW)
	a = m.M
	Hv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Hw = m.G9
	Hx = m.G1
	q2 = *(*int32)(unsafe.Add(a, uint32(Hx)+uint32(_consts[238])))
	q3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Hv != Hw {
		goto gA
	}
	Hy = m.Env.PyDict_SetItem(m, c, q2, q3)
	a = m.M
	q4 = Hy
gB:
	q5 = 0
	if q5 <= q4 {
		goto gC
	}
	d = q5
	e = 871
	f = c
	g = 1
	goto a
gA:
	Hz = m.Env.PyObject_SetItem(m, c, q2, q3)
	a = m.M
	q4 = Hz
	goto gB
gC:
	fX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	q6 = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < q6 {
		goto bD
	}
	q7 = q6 + -1
	*(*int32)(unsafe.Add(a, uint32(fX))) = q7
	if q7 != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, fX)
	a = m.M
bD:
	fY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fY
	b9 = m.G1
	HA = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[239])))
	HB = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[37])))
	HC = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[1])))
	HD = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[240])))
	fZ = Fn11115(m, b9+835760, HA, fY, HB, HC, HD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fZ
	if fZ == 0 {
		j = fY
		k = 874
		goto b
	}
	HE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fZ)
	a = m.M
	HF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	HG = m.G9
	HH = m.G1
	q8 = *(*int32)(unsafe.Add(a, uint32(HH)+uint32(_consts[241])))
	q9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if HF != HG {
		goto gD
	}
	HI = m.Env.PyDict_SetItem(m, c, q8, q9)
	a = m.M
	ra = HI
gE:
	rb = 0
	if rb <= ra {
		goto gF
	}
	d = rb
	e = 874
	f = c
	g = 1
	goto a
gD:
	HJ = m.Env.PyObject_SetItem(m, c, q8, q9)
	a = m.M
	ra = HJ
	goto gE
gF:
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rc = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < rc {
		goto bE
	}
	rd = rc + -1
	*(*int32)(unsafe.Add(a, uint32(f0))) = rd
	if rd != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, f0)
	a = m.M
bE:
	f1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f1
	ca = m.G1
	HK = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[242])))
	HL = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[37])))
	HM = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[1])))
	HN = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[243])))
	f2 = Fn11115(m, ca+835776, HK, f1, HL, HM, HN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f2
	if f2 == 0 {
		j = f1
		k = 889
		goto b
	}
	HO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, f2)
	a = m.M
	HP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	HQ = m.G9
	HR = m.G1
	re = *(*int32)(unsafe.Add(a, uint32(HR)+uint32(_consts[244])))
	rf = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if HP != HQ {
		goto gG
	}
	HS = m.Env.PyDict_SetItem(m, c, re, rf)
	a = m.M
	rg = HS
gH:
	rh = 0
	if rh <= rg {
		goto gI
	}
	d = rh
	e = 889
	f = c
	g = 1
	goto a
gG:
	HT = m.Env.PyObject_SetItem(m, c, re, rf)
	a = m.M
	rg = HT
	goto gH
gI:
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ri = *(*int32)(unsafe.Add(a, uint32(f3)))
	if 1073741823 < ri {
		goto bF
	}
	rj = ri + -1
	*(*int32)(unsafe.Add(a, uint32(f3))) = rj
	if rj != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, f3)
	a = m.M
bF:
	f4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f4
	cb = m.G1
	HU = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[245])))
	HV = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[37])))
	HW = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[1])))
	HX = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[246])))
	f5 = Fn11115(m, cb+835792, HU, f4, HV, HW, HX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f5
	if f5 == 0 {
		j = f4
		k = 898
		goto b
	}
	HY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, f5)
	a = m.M
	HZ = m.G1
	H0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	f6 = *(*int32)(unsafe.Add(a, uint32(HZ)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(H0)+64)) = f6
	rk = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < rk {
		goto gJ
	}
	*(*int32)(unsafe.Add(a, uint32(f6))) = rk + 1
gJ:
	H1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H2 = m.G9
	H3 = m.G1
	rl = *(*int32)(unsafe.Add(a, uint32(H3)+uint32(_consts[247])))
	rm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if H1 != H2 {
		goto gK
	}
	H4 = m.Env.PyDict_SetItem(m, c, rl, rm)
	a = m.M
	rn = H4
gL:
	ro = 0
	if ro <= rn {
		goto gM
	}
	d = ro
	e = 898
	f = c
	g = 1
	goto a
gK:
	H5 = m.Env.PyObject_SetItem(m, c, rl, rm)
	a = m.M
	rn = H5
	goto gL
gM:
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rp = *(*int32)(unsafe.Add(a, uint32(f7)))
	if 1073741823 < rp {
		goto bG
	}
	rq = rp + -1
	*(*int32)(unsafe.Add(a, uint32(f7))) = rq
	if rq != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, f7)
	a = m.M
bG:
	f8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f8
	cc = m.G1
	H6 = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[248])))
	H7 = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[37])))
	H8 = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[1])))
	H9 = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[249])))
	f9 = Fn11115(m, cc+835808, H6, f8, H7, H8, H9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f9
	if f9 == 0 {
		j = f8
		k = 904
		goto b
	}
	Ia = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, f9)
	a = m.M
	Ib = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Ic = m.G9
	Id = m.G1
	rr = *(*int32)(unsafe.Add(a, uint32(Id)+uint32(_consts[250])))
	rs = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Ib != Ic {
		goto gN
	}
	Ie = m.Env.PyDict_SetItem(m, c, rr, rs)
	a = m.M
	rt = Ie
gO:
	ru = 0
	if ru <= rt {
		goto gP
	}
	d = ru
	e = 904
	f = c
	g = 1
	goto a
gN:
	If = m.Env.PyObject_SetItem(m, c, rr, rs)
	a = m.M
	rt = If
	goto gO
gP:
	ga = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rv = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < rv {
		goto bH
	}
	rw = rv + -1
	*(*int32)(unsafe.Add(a, uint32(ga))) = rw
	if rw != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, ga)
	a = m.M
bH:
	gb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gb
	cd = m.G1
	Ig = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[251])))
	Ih = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[37])))
	Ii = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[1])))
	Ij = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[252])))
	gc = Fn11115(m, cd+835824, Ig, gb, Ih, Ii, Ij)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gc
	if gc == 0 {
		j = gb
		k = 909
		goto b
	}
	Ik = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gc)
	a = m.M
	Il = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Im = m.G9
	In = m.G1
	rx = *(*int32)(unsafe.Add(a, uint32(In)+uint32(_consts[253])))
	ry = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Il != Im {
		goto gQ
	}
	Io = m.Env.PyDict_SetItem(m, c, rx, ry)
	a = m.M
	rz = Io
gR:
	rA = 0
	if rA <= rz {
		goto gS
	}
	d = rA
	e = 909
	f = c
	g = 1
	goto a
gQ:
	Ip = m.Env.PyObject_SetItem(m, c, rx, ry)
	a = m.M
	rz = Ip
	goto gR
gS:
	gd = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rB = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < rB {
		goto bI
	}
	rC = rB + -1
	*(*int32)(unsafe.Add(a, uint32(gd))) = rC
	if rC != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, gd)
	a = m.M
bI:
	ge = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ge
	ce = m.G1
	Iq = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[254])))
	Ir = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[37])))
	Is = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[1])))
	It = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[255])))
	gf = Fn11115(m, ce+835840, Iq, ge, Ir, Is, It)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gf
	if gf == 0 {
		j = ge
		k = 916
		goto b
	}
	Iu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gf)
	a = m.M
	Iv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Iw = m.G9
	Ix = m.G1
	rD = *(*int32)(unsafe.Add(a, uint32(Ix)+uint32(_consts[256])))
	rE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Iv != Iw {
		goto gT
	}
	Iy = m.Env.PyDict_SetItem(m, c, rD, rE)
	a = m.M
	rF = Iy
gU:
	rG = 0
	if rG <= rF {
		goto gV
	}
	d = rG
	e = 916
	f = c
	g = 1
	goto a
gT:
	Iz = m.Env.PyObject_SetItem(m, c, rD, rE)
	a = m.M
	rF = Iz
	goto gU
gV:
	gg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rH = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < rH {
		goto bJ
	}
	rI = rH + -1
	*(*int32)(unsafe.Add(a, uint32(gg))) = rI
	if rI != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, gg)
	a = m.M
bJ:
	gh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gh
	cf = m.G1
	IA = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[257])))
	IB = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[37])))
	IC = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[1])))
	ID = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[258])))
	gi = Fn11115(m, cf+835856, IA, gh, IB, IC, ID)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gi
	if gi == 0 {
		j = gh
		k = 924
		goto b
	}
	IE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gi)
	a = m.M
	IF = m.G1
	IG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	gj = *(*int32)(unsafe.Add(a, uint32(IF)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(IG)+64)) = gj
	rJ = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < rJ {
		goto gW
	}
	*(*int32)(unsafe.Add(a, uint32(gj))) = rJ + 1
gW:
	IH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	II = m.G9
	IJ = m.G1
	rK = *(*int32)(unsafe.Add(a, uint32(IJ)+uint32(_consts[260])))
	rL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if IH != II {
		goto gX
	}
	IK = m.Env.PyDict_SetItem(m, c, rK, rL)
	a = m.M
	rM = IK
gY:
	rN = 0
	if rN <= rM {
		goto gZ
	}
	d = rN
	e = 924
	f = c
	g = 1
	goto a
gX:
	IL = m.Env.PyObject_SetItem(m, c, rK, rL)
	a = m.M
	rM = IL
	goto gY
gZ:
	gk = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rO = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < rO {
		goto bK
	}
	rP = rO + -1
	*(*int32)(unsafe.Add(a, uint32(gk))) = rP
	if rP != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, gk)
	a = m.M
bK:
	rQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = rQ
	IM = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(b)+40))
	IN = *(*int32)(unsafe.Add(a, uint32(IM)+uint32(_consts[135])))
	cg = *(*int32)(unsafe.Add(a, uint32(b)+44))
	gl = Fn11114(m, cS, IN, cg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gl
	if gl == 0 {
		gn = rQ
		gp = 263
		gq = cg
		gr = 1
		gs = c
		goto bS
	}
	IO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gl)
	a = m.M
	rR = 0
	rS = m.G1
	IP = *(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[1])))
	IQ = *(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[135])))
	IR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	IS = m.Env.PyDict_SetItem(m, IP, IQ, IR)
	a = m.M
	if !(rR <= IS) {
		d = rR
		e = 263
		f = c
		g = 1
		goto a
	}
	gm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rT = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < rT {
		goto bL
	}
	rU = rT + -1
	*(*int32)(unsafe.Add(a, uint32(gm))) = rU
	if rU != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, gm)
	a = m.M
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	rV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < rV {
		goto bM
	}
	rW = rV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = rW
	if rW != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bM:
	rX = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < rX {
		goto bN
	}
	rY = rX + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = rY
	if rY != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
bN:
	rZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = rZ
	r0 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < r0 {
		goto bO
	}
	r1 = r0 + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = r1
	if r1 != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
bO:
	aT = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aT
	if aT == 0 {
		w = rZ
		goto c
	}
	r2 = 0
	r3 = m.G1
	IT = *(*int32)(unsafe.Add(a, uint32(r3)+uint32(_consts[1])))
	IU = *(*int32)(unsafe.Add(a, uint32(r3)+uint32(_consts[261])))
	IV = m.Env.PyDict_SetItem(m, IT, IU, aT)
	a = m.M
	if IV < r2 {
		w = r2
		goto c
	}
	r4 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < r4 {
		H = b
		goto f
	}
	r5 = r4 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = r5
	if r5 != 0 {
		H = b
		goto f
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	H = b
	goto f
bU:
	I4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if I4 != 0 {
		H = z
		goto f
	}
	I5 = m.G1
	I6 = m.G3
	I7 = *(*int32)(unsafe.Add(a, uint32(I6)))
	m.Env.PyErr_SetString(m, I7, I5+44972)
	a = m.M
	H = z
	goto f
bW:
	sy = 0
	goto bX
}
func Fn11662(m *base.Module, l0 int32) int32 {
	a := m.M
	var er, sr, b, ss, gF, st, su, sv, gG, gH, es, e0, gI, gJ, gK, gL int32
	var gM, gN, e1, sw, sx, sy, sz, e2, gO, e3, gP, sA, gQ, e4, sB, gR int32
	var sC, gS, gT, gU, gV, gW, gX, gY, e5, F, cW, gZ, g0, e6, sD, sE int32
	var bW, et, bj, sF, sG, g1, g2, sH, g3, g4, e7, cX, sI, sJ, e8, eu int32
	var e9, fa, ev, ew, fb, fc, ex, fd, sK, sL, g5, g6, ey, sM, ez, g7 int32
	var g8, sN, g9, ha, fe, eA, hb, sO, hc, hd, ff, fg, he, hf, hg, hh int32
	var hi, fh, hj, sP, sQ, sR, hk, eB, sS, hl, hm, sT, hn, ho, sU, cY int32
	var cZ, hp, hq, hr, hs, ht, sV, hu, sW, sX, sY, hv, c0, hw, hx, hy int32
	var hz, sZ, s0, fi, s1, s2, s3, hA, hB, hC, hD, hE, hF, hG, s4, s5 int32
	var s6, s7, fj, s8, hH, s9, ta, tb, fk, tc, td, te, tf, fl, tg, th int32
	var hI, ti, tj, tk, tl, tm, tn, to, tp, tq, tr, ts, tt, tu, tv, tw int32
	var tx, ty, tz, tA, tB, z, tC, fm, tD, tE, tF, tG, c1, tH, tI, bk int32
	var hJ, tJ, tK, tL, hK, hL, c2, tM, tN, bl, hM, tO, tP, tQ, hN, hO int32
	var c3, tR, tS, bm, hP, tT, tU, tV, hQ, hR, c4, tW, tX, bn, hS, tY int32
	var tZ, t0, hT, hU, c5, t1, t2, bo, hV, t3, t4, t5, hW, hX, c6, t6 int32
	var t7, bp, hY, t8, t9, ua, hZ, h0, c7, ub, uc, bq, h1, ud, ue, uf int32
	var h2, h3, c8, ug, uh, br, h4, ui, uj, uk, h5, h6, h7, ul, fn, um int32
	var aq, h8, un, h9, bX, ia, uo, up, uq, ib, ic, id, ie, fo, ur, us int32
	var ig, ut, ar, ih, uu, ii, bY, ij, uv, uw, ux, ik, il, im, in, fp int32
	var uy, uz, io, uA, as, ip, uB, iq, bZ, ir, uC, uD, uE, is, it, iu int32
	var iv, fq, uF, uG, iw, uH, at, ix, uI, iy, b0, iz, uJ, uK, uL, iA int32
	var iB, iC, iD, fr, uM, uN, iE, uO, au, iF, uP, iG, b1, iH, uQ, uR int32
	var uS, iI, iJ, iK, iL, fs, uT, uU, iM, uV, av, iN, uW, iO, b2, iP int32
	var uX, uY, uZ, iQ, iR, iS, iT, ft, u0, u1, iU, u2, aw, iV, u3, iW int32
	var b3, iX, u4, u5, u6, iY, iZ, i0, i1, fu, u7, u8, i2, u9, ax, i3 int32
	var va, i4, b4, i5, vb, vc, vd, i6, i7, i8, i9, ve, vf, ay, vg, ja int32
	var vh, jb, vi, vj, b5, jc, jd, je, vk, vl, az, jf, jg, vm, jh, vn int32
	var ji, vo, vp, bs, jj, jk, jl, jm, vq, vr, vs, jn, jo, c9, jp, vt int32
	var vu, vv, vw, aA, vx, vy, fv, jq, jr, js, vz, vA, vB, jt, ju, da int32
	var jv, vC, vD, vE, vF, aB, vG, vH, fw, jw, fx, jx, vI, vJ, vK, jy int32
	var jz, vL, vM, aC, vN, jA, vO, jB, vP, vQ, bt, jC, jD, jE, fy, C int32
	var jF, jG, jH, g, jI, jJ, p, db, fz, jK, vR, vS, c, jL, jM, jN int32
	var jO, jP, jQ, vT, vU, jR, jS, jT, q, jU, vV, vW, vX, jV, vY, vZ int32
	var v0, v1, jW, fA, D, jX, v2, v3, v4, v5, jY, v6, v7, v8, v9, jZ int32
	var wa, wb, wc, wd, j0, we, wf, wg, wh, fB, dc, wi, wj, wk, wl, T int32
	var wm, wn, dd, wo, wp, wq, j1, wr, ws, j2, j3, j4, j5, fC, de, wt int32
	var wu, wv, ww, X, wx, wy, wz, wA, wB, j6, wC, wD, j7, j8, j9, ka int32
	var kb, wE, wF, b6, bu, kc, kd, wG, wH, wI, ke, wJ, wK, kf, kg, kh int32
	var ki, fD, df, wL, wM, wN, wO, aD, wP, wQ, wR, wS, kj, wT, wU, kk int32
	var kl, km, kn, fE, dg, wV, wW, wX, wY, aE, wZ, w0, w1, w2, ko, w3 int32
	var w4, kp, kq, kr, ks, fF, dh, w5, w6, w7, w8, aF, w9, xa, xb, xc int32
	var kt, xd, xe, ku, kv, kw, kx, fG, di, xf, xg, xh, xi, aG, xj, xk int32
	var xl, xm, ky, xn, xo, kz, kA, kB, kC, fH, dj, xp, xq, xr, xs, aH int32
	var xt, xu, xv, xw, kD, xx, xy, kE, kF, kG, kH, fI, dk, xz, xA, xB int32
	var xC, aI, xD, xE, xF, xG, kI, xH, xI, kJ, kK, kL, kM, fJ, dl, xJ int32
	var xK, xL, xM, aJ, xN, xO, xP, xQ, kN, xR, xS, kO, kP, kQ, kR, Y int32
	var kS, kT, xT, xU, xV, xW, fK, dm, xX, xY, xZ, x0, Z, x1, dn, x2 int32
	var x3, x4, kU, x5, x6, kV, kW, kX, kY, I, kZ, k0, x7, x8, x9, ya int32
	var k1, yb, yc, yd, ye, fL, do, yf, yg, yh, yi, aa, yj, dp, yk, yl int32
	var ym, k2, yn, yo, k3, k4, k5, k6, fM, dq, yp, yq, yr, ys, ab, yt int32
	var yu, fN, k7, yv, yw, yx, k8, yy, yz, k9, la, lb, lc, fO, dr, yA int32
	var yB, yC, yD, aK, yE, yF, yG, yH, ld, yI, yJ, le, lf, lg, lh, fP int32
	var ds, yK, yL, yM, yN, aL, yO, yP, yQ, yR, li, yS, yT, lj, lk, ll int32
	var lm, fQ, dt, yU, yV, yW, yX, aM, yY, yZ, y0, y1, ln, y2, y3, lo int32
	var lp, lq, lr, fR, du, y4, y5, y6, y7, ac, y8, y9, fS, ls, za, zb int32
	var zc, lt, zd, ze, lu, lv, lw, lx, fT, dv, zf, zg, zh, zi, ad, zj int32
	var zk, zl, zm, zn, ly, zo, zp, lz, lA, lB, lC, fU, dw, zq, zr, zs int32
	var zt, aN, zu, zv, zw, zx, lD, zy, zz, lE, lF, lG, lH, zA, zB, aO int32
	var lI, zC, lJ, lK, lL, lM, zD, zE, zF, lN, lO, lP, lQ, lR, lS, lT int32
	var lU, zG, zH, b7, lV, lW, zI, zJ, zK, lX, lY, b8, b9, zL, zM, ca int32
	var lZ, zN, zO, zP, l1, l2, l3, eC, zQ, zR, aP, zS, l4, zT, l5, zU int32
	var zV, ae, l6, l7, l8, l9, zW, zX, zY, ma, mb, zZ, z0, z1, mc, md int32
	var z2, fV, z3, z4, z5, z6, z7, cb, cc, cd, z8, z9, Aa, af, eD, me int32
	var mf, mg, Ab, Ac, Ad, eE, dx, Ae, Af, Ag, Ah, bv, Ai, mh, Aj, Ak int32
	var Al, mi, mj, Am, An, aQ, Ao, mk, Ap, ml, Aq, Ar, ag, mm, mn, As int32
	var mo, At, mp, Au, Av, bw, eF, mq, mr, fW, ms, Aw, Ax, Ay, mt, mu int32
	var Az, AA, aR, AB, mv, AC, mw, AD, AE, ah, mx, my, AF, mz, AG, mA int32
	var AH, AI, bx, eG, mB, mC, fX, mD, AJ, AK, AL, mE, mF, AM, AN, aS int32
	var AO, mG, AP, mH, AQ, AR, ai, mI, mJ, AS, mK, AT, mL, AU, AV, by int32
	var eH, mM, mN, mO, mP, AW, AX, AY, mQ, mR, fY, dy, AZ, A0, A1, A2 int32
	var G, A3, A4, A5, mS, mT, fZ, A6, A7, mU, A8, A9, mV, mW, Ba, Bb int32
	var Bc, mX, mY, f0, dz, Bd, Be, Bf, Bg, bz, Bh, mZ, Bi, Bj, Bk, m0 int32
	var m1, m2, dA, Bl, Bm, Bn, Bo, bA, Bp, m3, Bq, Br, Bs, m4, m5, m6 int32
	var dB, Bt, Bu, Bv, Bw, bB, Bx, m7, By, Bz, BA, m8, m9, na, dC, BB int32
	var BC, BD, BE, bC, BF, nb, BG, BH, BI, nc, nd, ne, eI, BJ, nf, BK int32
	var BL, r, ng, dD, f1, BM, BN, BO, BP, aT, BQ, BR, BS, BT, nh, BU int32
	var BV, ni, nj, nk, nl, nm, eJ, dE, BW, BX, BY, BZ, aU, B0, B1, B2 int32
	var B3, nn, B4, B5, no, np, nq, nr, ns, eK, dF, B6, B7, B8, B9, aV int32
	var Ca, Cb, Cc, Cd, nt, Ce, Cf, nu, nv, nw, nx, ny, f2, dG, Cg, Ch int32
	var Ci, Cj, aW, Ck, Cl, Cm, Cn, nz, Co, Cp, nA, nB, nC, nD, nE, eL int32
	var dH, Cq, Cr, Cs, Ct, aX, Cu, Cv, Cw, Cx, nF, Cy, Cz, nG, nH, nI int32
	var nJ, nK, eM, dI, CA, CB, CC, CD, aY, CE, CF, CG, CH, nL, CI, CJ int32
	var nM, nN, nO, nP, nQ, eN, dJ, CK, CL, CM, CN, aZ, CO, CP, CQ, CR int32
	var nR, CS, CT, nS, nT, nU, nV, nW, f3, dK, CU, CV, CW, CX, aj, CY int32
	var CZ, f4, nX, C0, C1, C2, nY, C3, C4, nZ, n0, n1, n2, n3, C5, C6 int32
	var n4, C7, bD, C8, n5, n6, C9, Da, Db, n7, n8, n9, oa, ak, ob, oc int32
	var Dc, Dd, De, Df, eO, dL, Dg, Dh, Di, Dj, a0, Dk, dM, od, oe, Dl int32
	var Dm, Dn, of, og, Do, Dp, a1, Dq, oh, Dr, oi, Ds, Dt, bE, oj, ok int32
	var f5, dN, Du, Dv, Dw, Dx, ce, Dy, ol, cf, om, on, oo, op, oq, or int32
	var Dz, DA, DB, os, ot, dO, DC, DD, DE, DF, a2, DG, DH, f6, ou, ov int32
	var ow, DI, DJ, DK, ox, oy, a3, oz, DL, DM, DN, DO, eP, dP, DP, DQ int32
	var DR, DS, a4, DT, dQ, f7, oA, DU, DV, DW, oB, oC, DX, DY, a5, DZ int32
	var oD, D0, oE, D1, D2, bF, oF, oG, oH, oI, A, f8, oJ, oK, oL, E int32
	var oM, oN, oO, H, oP, f9, oQ, D3, D4, B, oR, oS, D5, D6, oT, oU int32
	var oV, ga, J, oW, gb, dR, D7, D8, D9, Ea, al, Eb, Ec, Ed, Ee, Ef int32
	var oX, Eg, Eh, oY, oZ, o0, gc, dS, Ei, Ej, Ek, El, am, Em, En, gd int32
	var o1, Eo, Ep, Eq, o2, Er, Es, o3, o4, o5, Et, Eu, a6, o6, o7, o8 int32
	var Ev, o9, pa, pb, pc, Ew, Ex, Ey, ge, gf, gg, pd, pe, pf, pg, ph int32
	var pi, pj, pk, gh, dT, Ez, EA, EB, EC, bG, ED, pl, EE, EF, EG, gi int32
	var gj, gk, pm, pn, po, a7, pp, EH, EI, EJ, EK, eQ, dU, EL, EM, EN int32
	var EO, a8, EP, dV, pq, pr, EQ, ER, ES, ps, pt, gl, dW, ET, EU, EV int32
	var EW, bH, EX, pu, EY, EZ, E0, pv, pw, gm, dX, E1, E2, E3, E4, bI int32
	var E5, px, E6, E7, E8, py, pz, gn, dY, E9, Fa, Fb, Fc, bJ, Fd, pA int32
	var Fe, Ff, Fg, pB, pC, Fh, Fi, cg, Fj, Fk, dZ, pD, ch, pE, pF, pG int32
	var pH, pI, pJ, Fl, Fm, Fn, pK, pL, Fo, Fp, a9, Fq, pM, Fr, pN, Fs int32
	var Ft, ci, pO, pP, pQ, cj, pR, pS, pT, pU, Fu, Fv, Fw, pV, pW, pX int32
	var ck, pY, Fx, Fy, Fz, pZ, p0, cl, p1, p2, FA, FB, FC, p3, p4, gp int32
	var d0, FD, FE, FF, FG, bK, FH, p5, FI, FJ, FK, p6, p7, gq, d1, FL int32
	var FM, FN, FO, bL, FP, p8, FQ, FR, FS, p9, qa, gr, d2, FT, FU, FV int32
	var FW, bM, FX, qb, FY, FZ, F0, qc, qd, gs, d3, F1, F2, F3, F4, bN int32
	var F5, qe, F6, F7, F8, qf, qg, gt, d4, F9, Ga, Gb, Gc, bO, Gd, qh int32
	var Ge, Gf, Gg, qi, qj, gu, d5, Gh, Gi, Gj, Gk, bP, Gl, qk, Gm, Gn int32
	var Go, ql, qm, gv, d6, Gp, Gq, Gr, Gs, bQ, Gt, qn, Gu, Gv, Gw, qo int32
	var qp, Gx, Gy, cm, qq, qr, Gz, GA, GB, qs, qt, GC, GD, cn, qu, qv int32
	var GE, GF, GG, qw, qx, GH, GI, co, qy, qz, GJ, GK, GL, qA, qB, GM int32
	var GN, cp, qC, qD, GO, GP, GQ, qE, qF, GR, GS, cq, qG, qH, GT, GU int32
	var GV, qI, qJ, GW, GX, cr, qK, qL, GY, GZ, G4, qM, qN, Ha, Hb, cs int32
	var qO, qP, Hc, Hd, He, qQ, qR, Hf, Hg, ct, qS, qT, Hh, Hi, Hj, qU int32
	var qV, Hk, Hl, cu, qW, qX, Hm, Hn, Ho, qY, qZ, cv, U, Hp, Hq, Hr int32
	var Hs, Ht, Hu, Hv, Hw, Hx, d7, Hy, cw, an, Hz, HA, HB, HC, HD, HE int32
	var HF, HG, HH, gw, q0, bR, HI, HJ, HK, q1, q2, q3, q4, q5, q6, HL int32
	var HM, cx, q7, HN, HO, HP, q8, q9, ra, HQ, HR, cy, rb, HS, HT, HU int32
	var rc, rd, re, HV, HW, cz, rf, HX, HY, HZ, rg, rh, ri, H0, H1, cA int32
	var rj, H2, H3, H4, rk, rl, rm, H5, H6, cB, rn, H7, H8, H9, ro, rp int32
	var rq, Ia, Ib, cC, rr, Ic, Id, Ie, rs, rt, ru, If, Ig, cD, rv, Ih int32
	var Ii, Ij, rw, rx, ry, Ik, Il, cE, rz, Im, In, Io, rA, rB, rC, Ip int32
	var Iq, cF, rD, Ir, Is, It, rE, rF, Iu, gx, Iv, Iw, gy, Ix, Iy, Iz int32
	var eR, rG, rH, rI, IA, IB, IC, cG, rJ, rK, ID, IE, IF, rL, rM, ao int32
	var K, L, IG, IH, II, eS, rN, rO, rP, gz, d8, d9, ea, rQ, rR, rS int32
	var rT, rU, rV, rW, w, x, y, rX, rY, rZ, r0, r1, r2, r3, r4, V int32
	var W, r5, ba, bb, bc, s, t, u, v, cH, cI, cJ, cK, cL, r6, i int32
	var h, j, k, l, n, o, r7, r8, eT, eU, eV, eW, eX, eY, N, O int32
	var P, Q, R, S, r9, sa, eb, ec, ed, ee, ef, cM, cN, cO, cP, cQ int32
	var sb, sc, eg, eh, ei, ej, ek, el, bd, be, bf, bg, bh, bi, sd, se int32
	var em, en, eo, ep, eq, cR, cS, cT, cU, cV, sf, sg, bS, bT, bU, bV int32
	var sh, si, sj, IJ, IK, IL, gA, gB, sk, sl, e, d, f, IM, sm, IN int32
	var IO, gC, sn, eZ, IP, so, sp, IQ, IR, IS, IT, ap, IU, IV, sq, gD int32
	var gE int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = sA, vx, vG, wm, wn, wx, wy, wP, wZ, w9, xj, xt, xD, xN, x1, yj
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = yt, yE, yO, yY, y8, zj, zk, zu, zC, Ai, A3, Bh, Bp, Bx, BF, BQ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = B0, Ca, Ck, Cu, CE, CO, CY, C8, Dk, Dy, DG, DT, Eb, Ec, Em, Ev
	_, _, _, _, _, _, _, _, _, _, _, _ = ED, EP, EX, E5, Fd, FH, FP, FX, F5, Gd, Gl, Gt
	er = 0
	sr = m.G0
	b = sr - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = er
	ss = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(ss)+uint32(_consts[262])))
	if gF == er {
		goto cC
	}
	if gF == l0 {
		gD = b
		gE = er
		goto G
	}
	st = m.G1
	su = m.G6
	sv = *(*int32)(unsafe.Add(a, uint32(su)))
	m.Env.PyErr_SetString(m, sv, st+119147)
	a = m.M
	gD = b
	gE = -1
G:
	m.G0 = gD + 272
	return gE
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0
	gG = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gG {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = gG + 1
cD:
	gH = m.G1
	*(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[262]))) = l0
	es = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[263]))) = es
	e0 = 0
	if es != 0 {
		goto cE
	}
	e = e0
	d = b
	f = 1
a:
	IM = m.G1
	sm = *(*int32)(unsafe.Add(a, uint32(IM)+uint32(_consts[262])))
	if sm == 0 {
		goto cF
	}
	IN = m.G1
	IO = *(*int32)(unsafe.Add(a, uint32(IN)+uint32(_consts[263])))
	if e^1|base.B2i32(IO == 0) != 0 {
		eZ = sm
		goto cG
	}
	gC = m.G1
	Fn11698(m, gC+25947, f, gC+1643)
	a = m.M
	sn = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[262])))
	if sn == 0 {
		ap = d
		goto i
	}
	eZ = sn
cG:
	IP = m.G1
	*(*int32)(unsafe.Add(a, uint32(IP)+uint32(_consts[262]))) = 0
	so = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < so {
		ap = d
		goto i
	}
	sp = so + -1
	*(*int32)(unsafe.Add(a, uint32(eZ))) = sp
	if sp != 0 {
		ap = d
		goto i
	}
	m.Env.X_Py_Dealloc(m, eZ)
	a = m.M
	ap = d
i:
	IU = m.G1
	IV = *(*int32)(unsafe.Add(a, uint32(IU)+uint32(_consts[262])))
	if IV != 0 {
		goto cH
	}
	sq = -1
cI:
	gD = ap
	gE = sq
	goto G
cE:
	gI = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < gI {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(es))) = gI + 1
cJ:
	gJ = m.G1
	gK = m.Env.PyImport_AddModuleRef(m, gJ+24444)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[264]))) = gK
	if gK == 0 {
		e = e0
		d = b
		f = 1
		goto a
	}
	gL = m.G1
	gM = m.Env.PyImport_AddModuleRef(m, gL+78359)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[265]))) = gM
	if gM == 0 {
		e = e0
		d = b
		f = 1
		goto a
	}
	gN = 0
	e1 = m.G1
	sw = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[262])))
	sx = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[264])))
	sy = m.Env.PyObject_SetAttrString(m, sw, e1+104043, sx)
	a = m.M
	if !(gN <= sy) {
		e = gN
		d = b
		f = 1
		goto a
	}
	sz = m.G7
	e2 = *(*int32)(unsafe.Add(a, uint32(sz)))
	if e2&-65536 == 51314688 {
		goto cK
	}
	gO = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(e2) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(e2)>>(uint(gO)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	e3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e3 + 25952
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e3 + 60639
	gP = b + 64
	sA = m.Env.PyOS_snprintf(m, gP, int32(200), e3+90976, b+gO)
	a = m.M
	gQ = 1
	e4 = 0
	sB = m.Env.PyErr_WarnEx(m, e4, gP, gQ)
	a = m.M
	if sB < e4 {
		e = e4
		d = b
		f = gQ
		goto a
	}
cK:
	gR = 0
	sC = m.G1
	gS = m.Env.PyTuple_New(m, gR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(sC)+uint32(_consts[266]))) = gS
	if gS == 0 {
		e = gR
		d = b
		f = 1
		goto a
	}
	gT = 0
	gU = m.G1
	gV = m.Env.PyBytes_FromStringAndSize(m, gU+122975, gT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[267]))) = gV
	if gV == 0 {
		e = gT
		d = b
		f = 1
		goto a
	}
	gW = 0
	gX = m.G1
	gY = m.Env.PyUnicode_FromStringAndSize(m, gX+122975, gW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[268]))) = gY
	if gY == 0 {
		e = gW
		d = b
		f = 1
		goto a
	}
	e5 = 0
	F = m.Env.PyBytes_FromStringAndSize(m, e5, int32(8976))
	a = m.M
	if F == e5 {
		e = e5
		d = b
		f = 1
		goto a
	}
	cW = F + 16
	gZ = 0
	g0 = gZ
	e6 = gZ
cL:
	sD = m.G1
	sE = int32(*(*uint8)(unsafe.Add(a, uint32(sD+536208+e6))))
	bW = g0
	et = sE | 65280
	bj = e6 + 1
cM:
	if et&1 == 0 {
		goto cN
	}
	sF = m.G1
	sG = int32(*(*uint8)(unsafe.Add(a, uint32(sF+536208+bj))))
	*(*uint8)(unsafe.Add(a, uint32(cW+bW))) = uint8(sG)
	g1 = 1
	ev = bW + g1
	ew = bj + g1
cO:
	if 8976 <= uint32(ev) {
		goto cP
	}
	if et&512 == 0 {
		g0 = ev
		e6 = ew
		goto cL
	}
	bW = ev
	et = int32(uint32(et) >> 1)
	bj = ew
	goto cM
cP:
	if ew != 5865 {
		goto cQ
	}
	fb = 0
	fc = fb
	ex = fb
	fd = fb
cR:
	sK = m.G1
	sL = int32(*(*uint16)(unsafe.Add(a, uint32(sK+534576+ex))))
	g5 = sL & 511
	g6 = 0
	ey = m.Env.PyUnicode_DecodeUTF8(m, cW+fc, g5, g6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ey
	if ey == g6 {
		ez = ey
		goto H
	}
	if uint32(fd) < 43 {
		ez = ey
		goto H
	}
	m.Env.PyUnicode_InternInPlace(m, b+64)
	a = m.M
	sM = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ez = sM
H:
	if ez != 0 {
		goto cS
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < g7 {
		goto I
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = g8
	if g8 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
I:
	e = 0
	d = b
	f = 1
	goto a
cN:
	g2 = bj + 2
	sH = m.G1
	g3 = sH + 536208 + bj
	g4 = int32(*(*int8)(unsafe.Add(a, uint32(g3))))
	e7 = g4 & 255
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(g3+1))))
	if g4 <= -1 {
		goto cT
	}
	e8 = g2
	eu = cX
	e9 = e7
J:
	fa = eu + 3
	if fa == 0 {
		goto cU
	}
	base.MemoryCopy(m, cW+bW, cW+(bW-(e9+eu))+-3, fa)
cU:
	ev = fa + bW
	ew = e8
	goto cO
cT:
	if !(base.I32_extend8_s(cX) < 0) {
		e8 = g2
		eu = cX & 31
		e9 = cX<<2&384 + e7
		goto J
	}
	sI = m.G1
	sJ = int32(*(*uint8)(unsafe.Add(a, uint32(sI+536208+bj+2))))
	e8 = bj + 3
	eu = sJ
	e9 = cX<<7&16256 + e7
	goto J
cQ:
	IJ = m.G1
	IK = m.G6
	IL = *(*int32)(unsafe.Add(a, uint32(IK)))
	m.Env.PyErr_SetString(m, IL, IJ+89267)
	a = m.M
	gA = 0
	gB = 1
	sk = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < sk {
		e = gA
		d = b
		f = gB
		goto a
	}
	sl = sk + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = sl
	if sl != 0 {
		e = gA
		d = b
		f = gB
		goto a
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	e = gA
	d = b
	f = gB
	goto a
cV:
	fe = g9
	eA = -220
cW:
	hb = m.G1
	sO = int32(*(*uint16)(unsafe.Add(a, uint32(hb+535984+eA+220))))
	hc = sO & 1023
	hd = m.Env.PyBytes_FromStringAndSize(m, cW+fe, hc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hb+974084+eA+2108))) = hd
	if hd != 0 {
		goto cX
	}
	ff = 0
	fg = 1
	he = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < he {
		e = ff
		d = b
		f = fg
		goto a
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hf
	if hf != 0 {
		e = ff
		d = b
		f = fg
		goto a
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	e = ff
	d = b
	f = fg
	goto a
cS:
	sN = m.G1
	*(*int32)(unsafe.Add(a, uint32(sN+974084+ex+480))) = ez
	g9 = fc + g5
	ha = fd + 1
	if ha != 352 {
		fc = g9
		ex = ex + 4
		fd = ha
		goto cR
	}
	goto cV
cY:
	hh = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hh {
		goto K
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hi
	if hi != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
K:
	fh = 480
cZ:
	hj = 1
	sP = m.G1
	sQ = *(*int32)(unsafe.Add(a, uint32(sP+974084+fh)))
	sR = m.Env.PyObject_Hash(m, sQ)
	a = m.M
	if sR == -1 {
		goto c0
	}
	hk = fh + 4
	if hk != 2108 {
		fh = hk
		goto cZ
	}
	eB = 0
	sS = m.G1
	hl = m.Env.PyLong_FromLong(m, eB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(sS)+uint32(_consts[269]))) = hl
	if hl == eB {
		e = eB
		d = b
		f = hj
		goto a
	}
	hm = 1
	sT = m.G1
	hn = m.Env.PyLong_FromLong(m, hm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(sT)+uint32(_consts[270]))) = hn
	if hn == 0 {
		e = eB
		d = b
		f = hm
		goto a
	}
	ho = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if ho == 0 {
		goto o
	}
	sU = m.G1
	cY = m.Env.PyUnicode_FromStringAndSize(m, sU+112165, int32(9))
	a = m.M
	if cY == 0 {
		goto o
	}
	cZ = m.Env.PyObject_GetItem(m, ho, cY)
	a = m.M
	hp = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < hp {
		goto L
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = hq
	if hq != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
L:
	if cZ == 0 {
		goto o
	}
	hr = m.Env.PyObject_IsTrue(m, cZ)
	a = m.M
	hs = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < hs {
		goto M
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = ht
	if ht != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
M:
	if hr == -1 {
		goto o
	}
	sV = m.G1
	*(*int32)(unsafe.Add(a, uint32(sV)+uint32(_consts[271]))) = hr
c1:
	sY = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = sY
	hv = 1
	c0 = m.Env.PyTuple_Pack(m, hv, b)
	a = m.M
	if c0 == 0 {
		goto c2
	}
	hw = m.G1
	hx = Fn11663(m, 0, hw+844208, c0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[272]))) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < hy {
		fi = hx
		goto c3
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = hz
	if hz != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
c4:
	sZ = m.G1
	s0 = *(*int32)(unsafe.Add(a, uint32(sZ)+uint32(_consts[272])))
	fi = s0
c3:
	if fi != 0 {
		hA = fi
		goto N
	}
c2:
	s1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if s1 == 0 {
		goto c5
	}
	e = 1
	d = b
	f = hv
	goto a
cX:
	hg = eA + 4
	if hg != 0 {
		fe = fe + hc
		eA = hg
		goto cW
	}
	goto cY
c0:
	e = 0
	d = b
	f = hj
	goto a
o:
	hu = 1
	sW = m.G1
	*(*int32)(unsafe.Add(a, uint32(sW)+uint32(_consts[271]))) = hu
	sX = m.Env.PyErr_Occurred(m)
	a = m.M
	if sX == 0 {
		goto c1
	}
	e = 1
	d = b
	f = hu
	goto a
N:
	hB = m.G1
	hC = 0
	hD = Fn11663(m, hA, hB+844296, hC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[273]))) = hD
	if hD == hC {
		goto c6
	}
	hE = m.G1
	hF = 0
	hG = Fn11663(m, hF, hE+844316, hF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[274]))) = hG
	if hG != 0 {
		goto c7
	}
c6:
	s4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if s4 != 0 {
		goto e
	}
c7:
	s5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if s5 != 0 {
		goto e
	}
	s6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if s6 != 0 {
		goto e
	}
	s7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if s7 != 0 {
		goto e
	}
	fj = m.G1
	s8 = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[272])))
	hH = Fn11663(m, s8, fj+844880, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[275]))) = hH
	if hH != 0 {
		goto c8
	}
	s9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if s9 != 0 {
		goto e
	}
c8:
	ta = m.G1
	tb = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[276])))
	if tb == 0 {
		goto c9
	}
	fk = m.G1
	tc = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[262])))
	td = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[277])))
	te = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[278])))
	tf = m.Env.PyObject_SetAttr(m, tc, td, te)
	a = m.M
	if tf < 0 {
		goto e
	}
c9:
	fl = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if fl == 0 {
		goto e
	}
	tg = m.G1
	th = m.Env.PyDict_GetItemString(m, fl, tg+25952)
	a = m.M
	if th != 0 {
		goto da
	}
	hI = m.G1
	ti = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[262])))
	tj = m.Env.PyDict_SetItemString(m, fl, hI+25952, ti)
	a = m.M
	if tj < 0 {
		goto e
	}
da:
	tk = Fn11664(m)
	a = m.M
	if tk < 0 {
		goto e
	}
	tl = Fn11665(m)
	a = m.M
	if tl < 0 {
		goto e
	}
	tm = Fn11666(m)
	a = m.M
	if tm < 0 {
		goto e
	}
	tn = Fn11667(m)
	a = m.M
	if tn < 0 {
		goto e
	}
	to = Fn11668(m)
	a = m.M
	if to < 0 {
		goto e
	}
	tp = Fn11669(m)
	a = m.M
	if tp < 0 {
		goto e
	}
	tq = Fn11670(m)
	a = m.M
	if tq < 0 {
		goto e
	}
	tr = Fn11671(m)
	a = m.M
	if tr < 0 {
		goto e
	}
	ts = Fn11672(m)
	a = m.M
	if ts < 0 {
		goto e
	}
	tt = Fn11673(m)
	a = m.M
	if tt < 0 {
		goto e
	}
	tu = Fn11674(m)
	a = m.M
	if tu < 0 {
		goto e
	}
	tv = Fn11675(m)
	a = m.M
	if tv < 0 {
		goto e
	}
	tw = Fn11676(m)
	a = m.M
	if tw < 0 {
		goto e
	}
	tx = Fn11677(m)
	a = m.M
	if tx < 0 {
		goto e
	}
	ty = Fn11678(m)
	a = m.M
	if ty < 0 {
		goto e
	}
	tz = Fn11679(m)
	a = m.M
	if tz < 0 {
		goto e
	}
	tA = Fn11680(m)
	a = m.M
	if tA < 0 {
		goto e
	}
	tB = Fn11681(m)
	a = m.M
	if tB < 0 {
		goto e
	}
	z = 1
	tC = Fn11682(m)
	a = m.M
	if 0 <= tC {
		goto db
	}
	e = z
	d = b
	f = 1
	goto a
c5:
	s2 = m.G1
	s3 = *(*int32)(unsafe.Add(a, uint32(s2)+uint32(_consts[272])))
	hA = s3
	goto N
e:
	sj = 1
	e = sj
	d = b
	f = sj
	goto a
db:
	fm = m.G1
	tD = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[263])))
	tE = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[279])))
	tF = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[280])))
	tG = m.Env.PyDict_SetItem(m, tD, tE, tF)
	a = m.M
	if !(0 <= tG) {
		e = z
		d = b
		f = 3
		goto a
	}
	c1 = 0
	tH = m.G1
	tI = *(*int32)(unsafe.Add(a, uint32(tH)+uint32(_consts[281])))
	bk = Fn11683(m, tI, c1, c1, c1, c1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bk
	if bk == 0 {
		e = z
		d = b
		f = 13
		goto a
	}
	hJ = m.G1
	tJ = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[263])))
	tK = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[282])))
	tL = m.Env.PyDict_SetItem(m, tJ, tK, bk)
	a = m.M
	if 0 <= tL {
		goto dc
	}
	s = 13
	t = bk
	u = c1
	v = 0
c:
	cH = s
	cI = t
	cJ = u
	cK = v
	cL = 0
l:
	r6 = 0
	i = cH
	h = cI
	j = r6
	k = cJ
	l = cK
	n = cL
	o = r6
b:
	r7 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r7 {
		goto O
	}
	r8 = r7 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = r8
	if r8 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
O:
	eT = i
	eU = k
	eV = n
	eW = l
	eX = o
	eY = j
P:
	if eU == 0 {
		eb = eT
		ec = eV
		ed = eW
		ee = eX
		ef = eY
		goto q
	}
	N = eT
	O = eU
	P = eV
	Q = eW
	R = eX
	S = eY
j:
	r9 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < r9 {
		eb = N
		ec = P
		ed = Q
		ee = R
		ef = S
		goto q
	}
	sa = r9 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = sa
	if sa != 0 {
		eb = N
		ec = P
		ed = Q
		ee = R
		ef = S
		goto q
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	eb = N
	ec = P
	ed = Q
	ee = R
	ef = S
q:
	if ef == 0 {
		eg = z
		eh = b
		ei = eb
		ej = ec
		ek = ed
		el = ee
		goto r
	}
	cM = eb
	cN = ec
	cO = ed
	cP = ee
	cQ = ef
s:
	sb = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < sb {
		eg = z
		eh = b
		ei = cM
		ej = cN
		ek = cO
		el = cP
		goto r
	}
	sc = sb + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = sc
	if sc != 0 {
		eg = z
		eh = b
		ei = cM
		ej = cN
		ek = cO
		el = cP
		goto r
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
	eg = z
	eh = b
	ei = cM
	ej = cN
	ek = cO
	el = cP
r:
	if el == 0 {
		em = eg
		en = eh
		eo = ei
		ep = ej
		eq = ek
		goto t
	}
	bd = eg
	be = eh
	bf = ei
	bg = ej
	bh = ek
	bi = el
m:
	sd = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < sd {
		em = bd
		en = be
		eo = bf
		ep = bg
		eq = bh
		goto t
	}
	se = sd + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = se
	if se != 0 {
		em = bd
		en = be
		eo = bf
		ep = bg
		eq = bh
		goto t
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	em = bd
	en = be
	eo = bf
	ep = bg
	eq = bh
t:
	if ep == 0 {
		bS = em
		bT = en
		bU = eo
		bV = eq
		goto u
	}
	cR = em
	cS = en
	cT = eo
	cU = ep
	cV = eq
v:
	sf = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < sf {
		bS = cR
		bT = cS
		bU = cT
		bV = cV
		goto u
	}
	sg = sf + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = sg
	if sg != 0 {
		bS = cR
		bT = cS
		bU = cT
		bV = cV
		goto u
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
	bS = cR
	bT = cS
	bU = cT
	bV = cV
u:
	if bV == 0 {
		e = bS
		d = bT
		f = bU
		goto a
	}
	sh = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < sh {
		e = bS
		d = bT
		f = bU
		goto a
	}
	si = sh + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = si
	if si != 0 {
		e = bS
		d = bT
		f = bU
		goto a
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	e = bS
	d = bT
	f = bU
	goto a
dc:
	hK = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < hK {
		goto Q
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = hL
	if hL != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
Q:
	c2 = 0
	tM = m.G1
	tN = *(*int32)(unsafe.Add(a, uint32(tM)+uint32(_consts[283])))
	bl = Fn11683(m, tN, c2, c2, c2, c2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bl
	if bl == 0 {
		e = z
		d = b
		f = 14
		goto a
	}
	hM = m.G1
	tO = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[263])))
	tP = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[283])))
	tQ = m.Env.PyDict_SetItem(m, tO, tP, bl)
	a = m.M
	if !(0 <= tQ) {
		s = 14
		t = bl
		u = c2
		v = 0
		goto c
	}
	hN = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < hN {
		goto R
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = hO
	if hO != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
R:
	c3 = 0
	tR = m.G1
	tS = *(*int32)(unsafe.Add(a, uint32(tR)+uint32(_consts[284])))
	bm = Fn11683(m, tS, c3, c3, c3, c3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bm
	if bm == 0 {
		e = z
		d = b
		f = 15
		goto a
	}
	hP = m.G1
	tT = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[263])))
	tU = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[284])))
	tV = m.Env.PyDict_SetItem(m, tT, tU, bm)
	a = m.M
	if !(0 <= tV) {
		s = 15
		t = bm
		u = c3
		v = 0
		goto c
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < hQ {
		goto S
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = hR
	if hR != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
S:
	c4 = 0
	tW = m.G1
	tX = *(*int32)(unsafe.Add(a, uint32(tW)+uint32(_consts[285])))
	bn = Fn11683(m, tX, c4, c4, c4, c4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bn
	if bn == 0 {
		e = z
		d = b
		f = 16
		goto a
	}
	hS = m.G1
	tY = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[263])))
	tZ = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[285])))
	t0 = m.Env.PyDict_SetItem(m, tY, tZ, bn)
	a = m.M
	if !(0 <= t0) {
		s = 16
		t = bn
		u = c4
		v = 0
		goto c
	}
	hT = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < hT {
		goto T
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = hU
	if hU != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
T:
	c5 = 0
	t1 = m.G1
	t2 = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[286])))
	bo = Fn11683(m, t2, c5, c5, c5, c5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bo
	if bo == 0 {
		e = z
		d = b
		f = 17
		goto a
	}
	hV = m.G1
	t3 = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[263])))
	t4 = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[286])))
	t5 = m.Env.PyDict_SetItem(m, t3, t4, bo)
	a = m.M
	if !(0 <= t5) {
		s = 17
		t = bo
		u = c5
		v = 0
		goto c
	}
	hW = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < hW {
		goto U
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = hX
	if hX != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
U:
	c6 = 0
	t6 = m.G1
	t7 = *(*int32)(unsafe.Add(a, uint32(t6)+uint32(_consts[287])))
	bp = Fn11683(m, t7, c6, c6, c6, c6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bp
	if bp == 0 {
		e = z
		d = b
		f = 18
		goto a
	}
	hY = m.G1
	t8 = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[263])))
	t9 = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[287])))
	ua = m.Env.PyDict_SetItem(m, t8, t9, bp)
	a = m.M
	if !(0 <= ua) {
		s = 18
		t = bp
		u = c6
		v = 0
		goto c
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < hZ {
		goto V
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = h0
	if h0 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
V:
	c7 = 0
	ub = m.G1
	uc = *(*int32)(unsafe.Add(a, uint32(ub)+uint32(_consts[288])))
	bq = Fn11683(m, uc, c7, c7, c7, c7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bq
	if bq == 0 {
		e = z
		d = b
		f = 19
		goto a
	}
	h1 = m.G1
	ud = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[263])))
	ue = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[288])))
	uf = m.Env.PyDict_SetItem(m, ud, ue, bq)
	a = m.M
	if !(0 <= uf) {
		s = 19
		t = bq
		u = c7
		v = 0
		goto c
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < h2 {
		goto W
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = h3
	if h3 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
W:
	c8 = 0
	ug = m.G1
	uh = *(*int32)(unsafe.Add(a, uint32(ug)+uint32(_consts[289])))
	br = Fn11683(m, uh, c8, c8, c8, c8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = br
	if br == 0 {
		e = z
		d = b
		f = 20
		goto a
	}
	h4 = m.G1
	ui = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[263])))
	uj = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[289])))
	uk = m.Env.PyDict_SetItem(m, ui, uj, br)
	a = m.M
	if !(0 <= uk) {
		s = 20
		t = br
		u = c8
		v = 0
		goto c
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < h5 {
		goto X
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = h6
	if h6 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
X:
	h7 = m.G1
	ul = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ul
	fn = 0
	um = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[288])))
	aq = Fn11683(m, um, b+64, 1, fn, fn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aq
	if aq == 0 {
		e = 1
		d = b
		f = 21
		goto a
	}
	h8 = 21
	un = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[290])))
	bX = Fn11684(m, aq, h9)
	a = m.M
	if bX == 0 {
		ba = h8
		bb = aq
		bc = fn
		goto k
	}
	ia = 0
	uo = m.G1
	up = *(*int32)(unsafe.Add(a, uint32(uo)+uint32(_consts[263])))
	uq = m.Env.PyDict_SetItem(m, up, h9, bX)
	a = m.M
	if ia <= uq {
		goto dd
	}
	s = h8
	t = aq
	u = bX
	v = ia
	goto c
k:
	s = ba
	t = bb
	u = bc
	v = 0
	goto c
dd:
	ib = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ib {
		goto Y
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = ic
	if ic != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
Y:
	id = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < id {
		goto Z
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ie
	if ie != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
Z:
	fo = m.G1
	ur = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ur
	us = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[292])))
	ig = 1
	ut = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[293])))
	ar = Fn11683(m, us, b+64, ig, ut, ig)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ar
	if ar == 0 {
		e = 1
		d = b
		f = 23
		goto a
	}
	ih = 23
	uu = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(uu)+uint32(_consts[291])))
	bY = Fn11684(m, ar, ii)
	a = m.M
	if bY == 0 {
		V = ih
		W = ar
		goto g
	}
	ij = 0
	uv = m.G1
	uw = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[263])))
	ux = m.Env.PyDict_SetItem(m, uw, ii, bY)
	a = m.M
	if ux < ij {
		s = ih
		t = ar
		u = bY
		v = ij
		goto c
	}
	ik = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < ik {
		goto aa
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = il
	if il != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
aa:
	im = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < im {
		goto ab
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = in
	if in != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ab:
	fp = m.G1
	uy = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = uy
	uz = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[292])))
	io = 1
	uA = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[293])))
	as = Fn11683(m, uz, b+64, io, uA, io)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = as
	if as != 0 {
		goto de
	}
	e = 1
	d = b
	f = 24
	goto a
g:
	r5 = 0
	s = V
	t = W
	u = r5
	v = r5
	goto c
de:
	ip = 24
	uB = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(uB)+uint32(_consts[294])))
	bZ = Fn11684(m, as, iq)
	a = m.M
	if bZ == 0 {
		V = ip
		W = as
		goto g
	}
	ir = 0
	uC = m.G1
	uD = *(*int32)(unsafe.Add(a, uint32(uC)+uint32(_consts[263])))
	uE = m.Env.PyDict_SetItem(m, uD, iq, bZ)
	a = m.M
	if uE < ir {
		s = ip
		t = as
		u = bZ
		v = ir
		goto c
	}
	is = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < is {
		goto ac
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = it
	if it != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
ac:
	iu = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < iu {
		goto ad
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = iv
	if iv != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ad:
	fq = m.G1
	uF = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = uF
	uG = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[292])))
	iw = 1
	uH = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[293])))
	at = Fn11683(m, uG, b+64, iw, uH, iw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at
	if at == 0 {
		e = 1
		d = b
		f = 25
		goto a
	}
	ix = 25
	uI = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(uI)+uint32(_consts[295])))
	b0 = Fn11684(m, at, iy)
	a = m.M
	if b0 == 0 {
		V = ix
		W = at
		goto g
	}
	iz = 0
	uJ = m.G1
	uK = *(*int32)(unsafe.Add(a, uint32(uJ)+uint32(_consts[263])))
	uL = m.Env.PyDict_SetItem(m, uK, iy, b0)
	a = m.M
	if uL < iz {
		s = ix
		t = at
		u = b0
		v = iz
		goto c
	}
	iA = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < iA {
		goto ae
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = iB
	if iB != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
ae:
	iC = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < iC {
		goto af
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = iD
	if iD != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
af:
	fr = m.G1
	uM = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = uM
	uN = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[292])))
	iE = 1
	uO = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[293])))
	au = Fn11683(m, uN, b+64, iE, uO, iE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = au
	if au == 0 {
		e = 1
		d = b
		f = 26
		goto a
	}
	iF = 26
	uP = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(uP)+uint32(_consts[296])))
	b1 = Fn11684(m, au, iG)
	a = m.M
	if b1 == 0 {
		V = iF
		W = au
		goto g
	}
	iH = 0
	uQ = m.G1
	uR = *(*int32)(unsafe.Add(a, uint32(uQ)+uint32(_consts[263])))
	uS = m.Env.PyDict_SetItem(m, uR, iG, b1)
	a = m.M
	if uS < iH {
		s = iF
		t = au
		u = b1
		v = iH
		goto c
	}
	iI = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < iI {
		goto ag
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = iJ
	if iJ != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
ag:
	iK = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < iK {
		goto ah
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = iL
	if iL != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ah:
	fs = m.G1
	uT = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = uT
	uU = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[292])))
	iM = 1
	uV = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[293])))
	av = Fn11683(m, uU, b+64, iM, uV, iM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = av
	if av == 0 {
		e = 1
		d = b
		f = 27
		goto a
	}
	iN = 27
	uW = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(uW)+uint32(_consts[297])))
	b2 = Fn11684(m, av, iO)
	a = m.M
	if b2 == 0 {
		V = iN
		W = av
		goto g
	}
	iP = 0
	uX = m.G1
	uY = *(*int32)(unsafe.Add(a, uint32(uX)+uint32(_consts[263])))
	uZ = m.Env.PyDict_SetItem(m, uY, iO, b2)
	a = m.M
	if uZ < iP {
		s = iN
		t = av
		u = b2
		v = iP
		goto c
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < iQ {
		goto ai
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = iR
	if iR != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
ai:
	iS = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < iS {
		goto aj
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = iT
	if iT != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aj:
	ft = m.G1
	u0 = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u0
	u1 = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[292])))
	iU = 1
	u2 = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[293])))
	aw = Fn11683(m, u1, b+64, iU, u2, iU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aw
	if aw == 0 {
		e = 1
		d = b
		f = 28
		goto a
	}
	iV = 28
	u3 = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[298])))
	b3 = Fn11684(m, aw, iW)
	a = m.M
	if b3 == 0 {
		V = iV
		W = aw
		goto g
	}
	iX = 0
	u4 = m.G1
	u5 = *(*int32)(unsafe.Add(a, uint32(u4)+uint32(_consts[263])))
	u6 = m.Env.PyDict_SetItem(m, u5, iW, b3)
	a = m.M
	if u6 < iX {
		s = iV
		t = aw
		u = b3
		v = iX
		goto c
	}
	iY = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < iY {
		goto ak
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = iZ
	if iZ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
ak:
	i0 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < i0 {
		goto al
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = i1
	if i1 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
al:
	fu = m.G1
	u7 = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u7
	u8 = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[292])))
	i2 = 1
	u9 = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[293])))
	ax = Fn11683(m, u8, b+64, i2, u9, i2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ax
	if ax == 0 {
		e = 1
		d = b
		f = 29
		goto a
	}
	i3 = 29
	va = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[299])))
	b4 = Fn11684(m, ax, i4)
	a = m.M
	if b4 == 0 {
		V = i3
		W = ax
		goto g
	}
	i5 = 0
	vb = m.G1
	vc = *(*int32)(unsafe.Add(a, uint32(vb)+uint32(_consts[263])))
	vd = m.Env.PyDict_SetItem(m, vc, i4, b4)
	a = m.M
	if vd < i5 {
		s = i3
		t = ax
		u = b4
		v = i5
		goto c
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < i6 {
		goto am
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = i7
	if i7 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
am:
	i8 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < i8 {
		goto an
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = i9
	if i9 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
an:
	ve = m.G1
	vf = *(*int32)(unsafe.Add(a, uint32(ve)+uint32(_consts[286])))
	ay = Fn11685(m, vf)
	a = m.M
	if ay == 0 {
		goto ao
	}
	vg = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(vg)+uint32(_consts[300])))
	vh = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	jb = *(*int32)(unsafe.Add(a, uint32(vh)+72))
	if jb == 0 {
		goto df
	}
	vi = m.T0[jb].(func(*base.Module, int32, int32) int32)(m, ay, ja)
	a = m.M
	b5 = vi
dg:
	if b5 != 0 {
		goto dh
	}
	gi = 34
	gj = 0
	gk = ay
ap:
	pm = 0
	cM = gi
	cN = pm
	cO = gj
	cP = pm
	cQ = gk
	goto s
ao:
	e = 1
	d = b
	f = 34
	goto a
df:
	vj = m.Env.PyObject_GetAttr(m, ay, ja)
	a = m.M
	b5 = vj
	goto dg
aq:
	s = r2
	t = r3
	u = 0
	v = r4
	goto c
ar:
	r1 = 0
	N = rX
	O = rY
	P = r1
	Q = r1
	R = rZ
	S = r0
	goto j
d:
	rX = w
	rY = x
	rZ = 0
	r0 = y
	goto ar
as:
	s = 409
	t = rV
	u = rW
	v = 0
	goto c
at:
	s = 410
	t = rT
	u = rU
	v = 0
	goto c
au:
	s = 411
	t = rR
	u = rS
	v = 0
	goto c
n:
	rQ = 0
	cH = d8
	cI = d9
	cJ = rQ
	cK = rQ
	cL = ea
	goto l
av:
	e = 1
	d = b
	f = 698
	goto a
aw:
	gz = 0
	N = 730
	O = a3
	P = gz
	Q = gz
	R = gz
	S = rP
	goto j
di:
	pn = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < pn {
		goto ax
	}
	po = pn + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = po
	if po != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
ax:
	a7 = m.Env.PyDict_New(m)
	a = m.M
	if a7 != 0 {
		goto dj
	}
	e = 1
	d = b
	f = 796
	goto a
dh:
	jc = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < jc {
		goto ay
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = jd
	if jd != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ay:
	je = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = je
	vk = m.G1
	vl = *(*int32)(unsafe.Add(a, uint32(vk)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = vl
	az = Fn11686(m, b5, b+68, -2147483647, je)
	a = m.M
	jf = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < jf {
		goto az
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = jg
	if jg != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
az:
	if az == 0 {
		goto ao
	}
	vm = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(vm)+uint32(_consts[301])))
	vn = *(*int32)(unsafe.Add(a, uint32(az)+4))
	ji = *(*int32)(unsafe.Add(a, uint32(vn)+72))
	if ji == 0 {
		goto dk
	}
	vo = m.T0[ji].(func(*base.Module, int32, int32) int32)(m, az, jh)
	a = m.M
	bs = vo
dl:
	if bs != 0 {
		goto dm
	}
	V = 34
	W = az
	goto g
dk:
	vp = m.Env.PyObject_GetAttr(m, az, jh)
	a = m.M
	bs = vp
	goto dl
dm:
	jj = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < jj {
		goto aA
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = jk
	if jk != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aA:
	jl = 0
	jm = m.G1
	vq = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[263])))
	vr = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[302])))
	vs = m.Env.PyDict_SetItem(m, vq, vr, bs)
	a = m.M
	if !(jl <= vs) {
		bd = z
		be = b
		bf = 34
		bg = jl
		bh = 0
		bi = bs
		goto m
	}
	jn = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < jn {
		goto aB
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = jo
	if jo != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
aB:
	c9 = m.G1
	jp = 0
	vt = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[303])))
	vu = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[304])))
	vv = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[263])))
	vw = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[305])))
	aA = Fn11687(m, c9+843376, jp, vt, jp, vu, vv, vw)
	a = m.M
	if aA == 0 {
		e = 1
		d = b
		f = 37
		goto a
	}
	vx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aA)
	a = m.M
	vy = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(vy)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(aA)+64)) = fv
	jq = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < jq {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(fv))) = jq + 1
dn:
	jr = 0
	js = m.G1
	vz = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[263])))
	vA = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[303])))
	vB = m.Env.PyDict_SetItem(m, vz, vA, aA)
	a = m.M
	if !(jr <= vB) {
		bd = z
		be = b
		bf = 37
		bg = jr
		bh = 0
		bi = aA
		goto m
	}
	jt = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < jt {
		goto aC
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ju
	if ju != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aC:
	da = m.G1
	jv = 0
	vC = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[307])))
	vD = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[304])))
	vE = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[263])))
	vF = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[308])))
	aB = Fn11687(m, da+843392, jv, vC, jv, vD, vE, vF)
	a = m.M
	if aB == 0 {
		e = 1
		d = b
		f = 44
		goto a
	}
	vG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aB)
	a = m.M
	vH = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(vH)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(aB)+64)) = fw
	jw = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < jw {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(fw))) = jw + 1
do:
	fx = 0
	jx = m.G1
	vI = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[263])))
	vJ = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[307])))
	vK = m.Env.PyDict_SetItem(m, vI, vJ, aB)
	a = m.M
	if !(fx <= vK) {
		bd = z
		be = b
		bf = 44
		bg = fx
		bh = 0
		bi = aB
		goto m
	}
	jy = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < jy {
		goto aD
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = jz
	if jz != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aD:
	vL = m.G1
	vM = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[297])))
	aC = Fn11685(m, vM)
	a = m.M
	if aC == 0 {
		e = 1
		d = b
		f = 56
		goto a
	}
	vN = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[309])))
	vO = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	jB = *(*int32)(unsafe.Add(a, uint32(vO)+72))
	if jB == 0 {
		goto dp
	}
	vP = m.T0[jB].(func(*base.Module, int32, int32) int32)(m, aC, jA)
	a = m.M
	bt = vP
dq:
	if bt != 0 {
		goto dr
	}
	bd = z
	be = b
	bf = 56
	bg = fx
	bh = 0
	bi = aC
	goto m
dp:
	vQ = m.Env.PyObject_GetAttr(m, aC, jA)
	a = m.M
	bt = vQ
	goto dq
dr:
	jC = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < jC {
		goto aE
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = jD
	if jD != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bt
	jE = 56
	fy = 0
	C = m.Env.PyTuple_FromArray(m, b+64, int32(1))
	a = m.M
	if C == fy {
		r2 = jE
		r3 = bt
		r4 = fy
		goto aq
	}
	jF = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < jF {
		goto aF
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = jG
	if jG != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
aF:
	jH = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < jH {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = jH + 1
ds:
	g = Fn11688(m, C)
	a = m.M
	if g != 0 {
		goto dt
	}
	jL = jE
	jM = C
	jN = 0
	jO = fy
du:
	jP = 0
	i = jL
	h = jM
	j = jP
	k = jN
	l = jO
	n = jP
	o = C
	goto b
dv:
	if g == C {
		goto aG
	}
	jQ = 0
	vT = m.G1
	vU = m.Env.PyDict_SetItemString(m, c, vT+104136, C)
	a = m.M
	if jQ <= vU {
		goto aG
	}
	i = db
	h = p
	j = c
	k = g
	l = jQ
	n = 0
	o = C
	goto b
dt:
	jI = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < jI {
		goto aH
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = jJ
	if jJ != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aH:
	p = Fn11689(m, g)
	a = m.M
	if p == 0 {
		rX = 56
		rY = g
		rZ = C
		r0 = 0
		goto ar
	}
	db = 56
	fz = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[310])))
	vR = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[304])))
	vS = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[311])))
	c = Fn11690(m, p, g, jK, jK, vR, vS)
	a = m.M
	if c != 0 {
		goto dv
	}
	jL = db
	jM = p
	jN = g
	jO = 0
	goto du
aG:
	jR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < jR {
		goto aI
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = jS
	if jS != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aI:
	jT = 0
	q = m.Env.PyList_New(m, jT)
	a = m.M
	if q == 0 {
		jU = 0
		i = db
		h = p
		j = c
		k = g
		l = jT
		n = jU
		o = jU
		goto b
	}
	vV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	vW = m.G9
	vX = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[312])))
	if vV != vW {
		goto dw
	}
	vY = m.G31
	vZ = m.Env.PyDict_SetItem(m, c, jV, vY)
	a = m.M
	jW = vZ
dx:
	fA = 0
	if fA <= jW {
		goto dy
	}
	i = 82
	h = p
	j = c
	k = g
	l = fA
	n = 0
	o = q
	goto b
dw:
	v0 = m.G31
	v1 = m.Env.PyObject_SetItem(m, c, jV, v0)
	a = m.M
	jW = v1
	goto dx
dy:
	D = m.Env.PyDict_New(m)
	a = m.M
	if D == 0 {
		i = 84
		h = p
		j = c
		k = g
		l = fA
		n = 0
		o = q
		goto b
	}
	jX = 0
	v2 = m.G1
	v3 = *(*int32)(unsafe.Add(a, uint32(v2)+uint32(_consts[313])))
	v4 = m.G5
	v5 = m.Env.PyDict_SetItem(m, D, v3, v4)
	a = m.M
	if !(jX <= v5) {
		i = 84
		h = p
		j = c
		k = g
		l = jX
		n = D
		o = q
		goto b
	}
	jY = 0
	v6 = m.G1
	v7 = *(*int32)(unsafe.Add(a, uint32(v6)+uint32(_consts[314])))
	v8 = m.G5
	v9 = m.Env.PyDict_SetItem(m, D, v7, v8)
	a = m.M
	if !(jY <= v9) {
		i = 84
		h = p
		j = c
		k = g
		l = jY
		n = D
		o = q
		goto b
	}
	jZ = 0
	wa = m.G1
	wb = *(*int32)(unsafe.Add(a, uint32(wa)+uint32(_consts[315])))
	wc = m.G5
	wd = m.Env.PyDict_SetItem(m, D, wb, wc)
	a = m.M
	if !(jZ <= wd) {
		i = 84
		h = p
		j = c
		k = g
		l = jZ
		n = D
		o = q
		goto b
	}
	j0 = 0
	we = m.G1
	wf = *(*int32)(unsafe.Add(a, uint32(we)+uint32(_consts[316])))
	wg = m.G30
	wh = m.Env.PyDict_SetItem(m, D, wf, wg)
	a = m.M
	if !(j0 <= wh) {
		i = 84
		h = p
		j = c
		k = g
		l = j0
		n = D
		o = q
		goto b
	}
	fB = 0
	dc = m.G1
	wi = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[317])))
	wj = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[304])))
	wk = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[263])))
	wl = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[318])))
	T = Fn11687(m, dc+843408, fB, wi, fB, wj, wk, wl)
	a = m.M
	if T == 0 {
		i = 84
		h = p
		j = c
		k = g
		l = fB
		n = D
		o = q
		goto b
	}
	wm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, T)
	a = m.M
	wn = m.Env.PyList_Append(m, q, T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+68)) = D
	dd = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dd {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = dd + 1
	if dd == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = dd
	if dd != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
w:
	wo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	wp = m.G9
	wq = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(wq)+uint32(_consts[319])))
	if wo != wp {
		goto dz
	}
	wr = m.Env.PyDict_SetItem(m, c, j1, T)
	a = m.M
	j2 = wr
dA:
	j3 = 0
	if j3 <= j2 {
		goto dB
	}
	i = 84
	h = p
	j = c
	k = g
	l = T
	n = j3
	o = q
	goto b
dz:
	ws = m.Env.PyObject_SetItem(m, c, j1, T)
	a = m.M
	j2 = ws
	goto dA
dB:
	j4 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < j4 {
		goto aJ
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = j5
	if j5 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aJ:
	fC = 0
	de = m.G1
	wt = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[320])))
	wu = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[304])))
	wv = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[263])))
	ww = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[321])))
	X = Fn11687(m, de+843424, fC, wt, fC, wu, wv, ww)
	a = m.M
	if X == 0 {
		i = 124
		h = p
		j = c
		k = g
		l = fC
		n = 0
		o = q
		goto b
	}
	wx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	wy = m.Env.PyList_Append(m, q, X)
	a = m.M
	wz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	wA = m.G9
	wB = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(wB)+uint32(_consts[322])))
	if wz != wA {
		goto dC
	}
	wC = m.Env.PyDict_SetItem(m, c, j6, X)
	a = m.M
	j7 = wC
dD:
	j8 = 0
	if j8 <= j7 {
		goto dE
	}
	i = 124
	h = p
	j = c
	k = g
	l = X
	n = j8
	o = q
	goto b
dC:
	wD = m.Env.PyObject_SetItem(m, c, j6, X)
	a = m.M
	j7 = wD
	goto dD
dE:
	j9 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < j9 {
		goto aK
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ka
	if ka != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aK:
	kb = 0
	wE = m.G1
	wF = *(*int32)(unsafe.Add(a, uint32(wE)+uint32(_consts[290])))
	b6 = Fn11685(m, wF)
	a = m.M
	if b6 == 0 {
		i = 135
		h = p
		j = c
		k = g
		l = 0
		n = kb
		o = q
		goto b
	}
	bu = Fn11691(m, b6)
	a = m.M
	if bu == 0 {
		i = 135
		h = p
		j = c
		k = g
		l = b6
		n = kb
		o = q
		goto b
	}
	kc = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < kc {
		goto aL
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = kd
	if kd != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
aL:
	wG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	wH = m.G9
	wI = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(wI)+uint32(_consts[323])))
	if wG != wH {
		goto dF
	}
	wJ = m.Env.PyDict_SetItem(m, c, ke, bu)
	a = m.M
	kf = wJ
dG:
	kg = 0
	if kg <= kf {
		goto dH
	}
	i = 135
	h = p
	j = c
	k = g
	l = kg
	n = bu
	o = q
	goto b
dF:
	wK = m.Env.PyObject_SetItem(m, c, ke, bu)
	a = m.M
	kf = wK
	goto dG
dH:
	kh = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < kh {
		goto aM
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = ki
	if ki != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
aM:
	fD = 0
	df = m.G1
	wL = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[324])))
	wM = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[304])))
	wN = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[263])))
	wO = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[325])))
	aD = Fn11687(m, df+843440, fD, wL, fD, wM, wN, wO)
	a = m.M
	if aD == 0 {
		i = 137
		h = p
		j = c
		k = g
		l = fD
		n = 0
		o = q
		goto b
	}
	wP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aD)
	a = m.M
	wQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	wR = m.G9
	wS = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(wS)+uint32(_consts[326])))
	if wQ != wR {
		goto dI
	}
	wT = m.Env.PyDict_SetItem(m, c, kj, aD)
	a = m.M
	kk = wT
dJ:
	kl = 0
	if kl <= kk {
		goto dK
	}
	i = 137
	h = p
	j = c
	k = g
	l = kl
	n = aD
	o = q
	goto b
dI:
	wU = m.Env.PyObject_SetItem(m, c, kj, aD)
	a = m.M
	kk = wU
	goto dJ
dK:
	km = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < km {
		goto aN
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = kn
	if kn != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aN:
	fE = 0
	dg = m.G1
	wV = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[327])))
	wW = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[304])))
	wX = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[263])))
	wY = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[328])))
	aE = Fn11687(m, dg+843456, fE, wV, fE, wW, wX, wY)
	a = m.M
	if aE == 0 {
		i = 140
		h = p
		j = c
		k = g
		l = fE
		n = 0
		o = q
		goto b
	}
	wZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aE)
	a = m.M
	w0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w1 = m.G9
	w2 = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(w2)+uint32(_consts[329])))
	if w0 != w1 {
		goto dL
	}
	w3 = m.Env.PyDict_SetItem(m, c, ko, aE)
	a = m.M
	kp = w3
dM:
	kq = 0
	if kq <= kp {
		goto dN
	}
	i = 140
	h = p
	j = c
	k = g
	l = kq
	n = aE
	o = q
	goto b
dL:
	w4 = m.Env.PyObject_SetItem(m, c, ko, aE)
	a = m.M
	kp = w4
	goto dM
dN:
	kr = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < kr {
		goto aO
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ks
	if ks != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aO:
	fF = 0
	dh = m.G1
	w5 = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[330])))
	w6 = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[304])))
	w7 = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[263])))
	w8 = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[331])))
	aF = Fn11687(m, dh+843472, fF, w5, fF, w6, w7, w8)
	a = m.M
	if aF == 0 {
		i = 143
		h = p
		j = c
		k = g
		l = fF
		n = 0
		o = q
		goto b
	}
	w9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aF)
	a = m.M
	xa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	xb = m.G9
	xc = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(xc)+uint32(_consts[332])))
	if xa != xb {
		goto dO
	}
	xd = m.Env.PyDict_SetItem(m, c, kt, aF)
	a = m.M
	ku = xd
dP:
	kv = 0
	if kv <= ku {
		goto dQ
	}
	i = 143
	h = p
	j = c
	k = g
	l = kv
	n = aF
	o = q
	goto b
dO:
	xe = m.Env.PyObject_SetItem(m, c, kt, aF)
	a = m.M
	ku = xe
	goto dP
dQ:
	kw = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < kw {
		goto aP
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = kx
	if kx != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aP:
	fG = 0
	di = m.G1
	xf = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[333])))
	xg = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[304])))
	xh = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[263])))
	xi = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[334])))
	aG = Fn11687(m, di+843488, fG, xf, fG, xg, xh, xi)
	a = m.M
	if aG == 0 {
		i = 146
		h = p
		j = c
		k = g
		l = fG
		n = 0
		o = q
		goto b
	}
	xj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aG)
	a = m.M
	xk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	xl = m.G9
	xm = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(xm)+uint32(_consts[335])))
	if xk != xl {
		goto dR
	}
	xn = m.Env.PyDict_SetItem(m, c, ky, aG)
	a = m.M
	kz = xn
dS:
	kA = 0
	if kA <= kz {
		goto dT
	}
	i = 146
	h = p
	j = c
	k = g
	l = kA
	n = aG
	o = q
	goto b
dR:
	xo = m.Env.PyObject_SetItem(m, c, ky, aG)
	a = m.M
	kz = xo
	goto dS
dT:
	kB = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < kB {
		goto aQ
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = kC
	if kC != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aQ:
	fH = 0
	dj = m.G1
	xp = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[336])))
	xq = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[304])))
	xr = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[263])))
	xs = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[337])))
	aH = Fn11687(m, dj+843504, fH, xp, fH, xq, xr, xs)
	a = m.M
	if aH == 0 {
		i = 149
		h = p
		j = c
		k = g
		l = fH
		n = 0
		o = q
		goto b
	}
	xt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aH)
	a = m.M
	xu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	xv = m.G9
	xw = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(xw)+uint32(_consts[338])))
	if xu != xv {
		goto dU
	}
	xx = m.Env.PyDict_SetItem(m, c, kD, aH)
	a = m.M
	kE = xx
dV:
	kF = 0
	if kF <= kE {
		goto dW
	}
	i = 149
	h = p
	j = c
	k = g
	l = kF
	n = aH
	o = q
	goto b
dU:
	xy = m.Env.PyObject_SetItem(m, c, kD, aH)
	a = m.M
	kE = xy
	goto dV
dW:
	kG = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < kG {
		goto aR
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = kH
	if kH != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aR:
	fI = 0
	dk = m.G1
	xz = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[339])))
	xA = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[304])))
	xB = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[263])))
	xC = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[340])))
	aI = Fn11687(m, dk+843520, fI, xz, fI, xA, xB, xC)
	a = m.M
	if aI == 0 {
		i = 152
		h = p
		j = c
		k = g
		l = fI
		n = 0
		o = q
		goto b
	}
	xD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aI)
	a = m.M
	xE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	xF = m.G9
	xG = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(xG)+uint32(_consts[341])))
	if xE != xF {
		goto dX
	}
	xH = m.Env.PyDict_SetItem(m, c, kI, aI)
	a = m.M
	kJ = xH
dY:
	kK = 0
	if kK <= kJ {
		goto dZ
	}
	i = 152
	h = p
	j = c
	k = g
	l = kK
	n = aI
	o = q
	goto b
dX:
	xI = m.Env.PyObject_SetItem(m, c, kI, aI)
	a = m.M
	kJ = xI
	goto dY
dZ:
	kL = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < kL {
		goto aS
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = kM
	if kM != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aS:
	fJ = 0
	dl = m.G1
	xJ = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[342])))
	xK = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[304])))
	xL = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[263])))
	xM = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[343])))
	aJ = Fn11687(m, dl+843536, fJ, xJ, fJ, xK, xL, xM)
	a = m.M
	if aJ == 0 {
		i = 155
		h = p
		j = c
		k = g
		l = fJ
		n = 0
		o = q
		goto b
	}
	xN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aJ)
	a = m.M
	xO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	xP = m.G9
	xQ = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(xQ)+uint32(_consts[344])))
	if xO != xP {
		goto d0
	}
	xR = m.Env.PyDict_SetItem(m, c, kN, aJ)
	a = m.M
	kO = xR
d1:
	kP = 0
	if kP <= kO {
		goto d2
	}
	i = 155
	h = p
	j = c
	k = g
	l = kP
	n = aJ
	o = q
	goto b
d0:
	xS = m.Env.PyObject_SetItem(m, c, kN, aJ)
	a = m.M
	kO = xS
	goto d1
d2:
	kQ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < kQ {
		goto aT
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = kR
	if kR != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aT:
	Y = m.Env.PyDict_New(m)
	a = m.M
	if Y == 0 {
		kS = 0
		i = 158
		h = p
		j = c
		k = g
		l = kS
		n = kS
		o = q
		goto b
	}
	kT = 0
	xT = m.G1
	xU = *(*int32)(unsafe.Add(a, uint32(xT)+uint32(_consts[345])))
	xV = m.G5
	xW = m.Env.PyDict_SetItem(m, Y, xU, xV)
	a = m.M
	if !(kT <= xW) {
		i = 158
		h = p
		j = c
		k = g
		l = kT
		n = Y
		o = q
		goto b
	}
	fK = 0
	dm = m.G1
	xX = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[346])))
	xY = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[304])))
	xZ = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[263])))
	x0 = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[347])))
	Z = Fn11687(m, dm+843552, fK, xX, fK, xY, xZ, x0)
	a = m.M
	if Z == 0 {
		i = 158
		h = p
		j = c
		k = g
		l = fK
		n = Y
		o = q
		goto b
	}
	x1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+68)) = Y
	dn = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dn {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = dn + 1
	if dn == 1073741823 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = dn
	if dn != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
x:
	x2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x3 = m.G9
	x4 = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(x4)+uint32(_consts[348])))
	if x2 != x3 {
		goto d3
	}
	x5 = m.Env.PyDict_SetItem(m, c, kU, Z)
	a = m.M
	kV = x5
d4:
	kW = 0
	if kW <= kV {
		goto d5
	}
	i = 158
	h = p
	j = c
	k = g
	l = Z
	n = kW
	o = q
	goto b
d3:
	x6 = m.Env.PyObject_SetItem(m, c, kU, Z)
	a = m.M
	kV = x6
	goto d4
d5:
	kX = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < kX {
		goto aU
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = kY
	if kY != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aU:
	I = m.Env.PyDict_New(m)
	a = m.M
	if I == 0 {
		kZ = 0
		i = 181
		h = p
		j = c
		k = g
		l = kZ
		n = kZ
		o = q
		goto b
	}
	k0 = 0
	x7 = m.G1
	x8 = *(*int32)(unsafe.Add(a, uint32(x7)+uint32(_consts[345])))
	x9 = m.G5
	ya = m.Env.PyDict_SetItem(m, I, x8, x9)
	a = m.M
	if !(k0 <= ya) {
		i = 181
		h = p
		j = c
		k = g
		l = I
		n = k0
		o = q
		goto b
	}
	k1 = 0
	yb = m.G1
	yc = *(*int32)(unsafe.Add(a, uint32(yb)+uint32(_consts[349])))
	yd = m.G5
	ye = m.Env.PyDict_SetItem(m, I, yc, yd)
	a = m.M
	if !(k1 <= ye) {
		i = 181
		h = p
		j = c
		k = g
		l = I
		n = k1
		o = q
		goto b
	}
	fL = 0
	do = m.G1
	yf = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[350])))
	yg = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[304])))
	yh = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[263])))
	yi = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[351])))
	aa = Fn11687(m, do+843568, fL, yf, fL, yg, yh, yi)
	a = m.M
	if aa == 0 {
		i = 181
		h = p
		j = c
		k = g
		l = I
		n = fL
		o = q
		goto b
	}
	yj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+68)) = I
	dp = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dp {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = dp + 1
	if dp == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = dp
	if dp != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
y:
	yk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	yl = m.G9
	ym = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(ym)+uint32(_consts[352])))
	if yk != yl {
		goto d6
	}
	yn = m.Env.PyDict_SetItem(m, c, k2, aa)
	a = m.M
	k3 = yn
d7:
	k4 = 0
	if k4 <= k3 {
		goto d8
	}
	i = 181
	h = p
	j = c
	k = g
	l = k4
	n = aa
	o = q
	goto b
d6:
	yo = m.Env.PyObject_SetItem(m, c, k2, aa)
	a = m.M
	k3 = yo
	goto d7
d8:
	k5 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < k5 {
		goto aV
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = k6
	if k6 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aV:
	fM = 0
	dq = m.G1
	yp = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[353])))
	yq = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[304])))
	yr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[263])))
	ys = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[354])))
	ab = Fn11687(m, dq+843584, fM, yp, fM, yq, yr, ys)
	a = m.M
	if ab == 0 {
		i = 192
		h = p
		j = c
		k = g
		l = fM
		n = 0
		o = q
		goto b
	}
	yt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	yu = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(yu)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(ab)+64)) = fN
	k7 = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < k7 {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(fN))) = k7 + 1
d9:
	yv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	yw = m.G9
	yx = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(yx)+uint32(_consts[355])))
	if yv != yw {
		goto ea
	}
	yy = m.Env.PyDict_SetItem(m, c, k8, ab)
	a = m.M
	k9 = yy
eb:
	la = 0
	if la <= k9 {
		goto ec
	}
	i = 192
	h = p
	j = c
	k = g
	l = la
	n = ab
	o = q
	goto b
ea:
	yz = m.Env.PyObject_SetItem(m, c, k8, ab)
	a = m.M
	k9 = yz
	goto eb
ec:
	lb = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < lb {
		goto aW
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = lc
	if lc != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aW:
	fO = 0
	dr = m.G1
	yA = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[356])))
	yB = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[304])))
	yC = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[263])))
	yD = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[357])))
	aK = Fn11687(m, dr+843600, fO, yA, fO, yB, yC, yD)
	a = m.M
	if aK == 0 {
		i = 234
		h = p
		j = c
		k = g
		l = fO
		n = 0
		o = q
		goto b
	}
	yE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aK)
	a = m.M
	yF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	yG = m.G9
	yH = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(yH)+uint32(_consts[358])))
	if yF != yG {
		goto ed
	}
	yI = m.Env.PyDict_SetItem(m, c, ld, aK)
	a = m.M
	le = yI
ee:
	lf = 0
	if lf <= le {
		goto ef
	}
	i = 234
	h = p
	j = c
	k = g
	l = lf
	n = aK
	o = q
	goto b
ed:
	yJ = m.Env.PyObject_SetItem(m, c, ld, aK)
	a = m.M
	le = yJ
	goto ee
ef:
	lg = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < lg {
		goto aX
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = lh
	if lh != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aX:
	fP = 0
	ds = m.G1
	yK = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[359])))
	yL = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[304])))
	yM = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[263])))
	yN = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[360])))
	aL = Fn11687(m, ds+843616, fP, yK, fP, yL, yM, yN)
	a = m.M
	if aL == 0 {
		i = 242
		h = p
		j = c
		k = g
		l = fP
		n = 0
		o = q
		goto b
	}
	yO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aL)
	a = m.M
	yP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	yQ = m.G9
	yR = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(yR)+uint32(_consts[361])))
	if yP != yQ {
		goto eg
	}
	yS = m.Env.PyDict_SetItem(m, c, li, aL)
	a = m.M
	lj = yS
eh:
	lk = 0
	if lk <= lj {
		goto ei
	}
	i = 242
	h = p
	j = c
	k = g
	l = lk
	n = aL
	o = q
	goto b
eg:
	yT = m.Env.PyObject_SetItem(m, c, li, aL)
	a = m.M
	lj = yT
	goto eh
ei:
	ll = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ll {
		goto aY
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = lm
	if lm != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aY:
	fQ = 0
	dt = m.G1
	yU = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[362])))
	yV = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[304])))
	yW = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[263])))
	yX = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[363])))
	aM = Fn11687(m, dt+843632, fQ, yU, fQ, yV, yW, yX)
	a = m.M
	if aM == 0 {
		i = 256
		h = p
		j = c
		k = g
		l = fQ
		n = 0
		o = q
		goto b
	}
	yY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aM)
	a = m.M
	yZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y0 = m.G9
	y1 = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(y1)+uint32(_consts[364])))
	if yZ != y0 {
		goto ej
	}
	y2 = m.Env.PyDict_SetItem(m, c, ln, aM)
	a = m.M
	lo = y2
ek:
	lp = 0
	if lp <= lo {
		goto el
	}
	i = 256
	h = p
	j = c
	k = g
	l = lp
	n = aM
	o = q
	goto b
ej:
	y3 = m.Env.PyObject_SetItem(m, c, ln, aM)
	a = m.M
	lo = y3
	goto ek
el:
	lq = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < lq {
		goto aZ
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = lr
	if lr != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aZ:
	fR = 0
	du = m.G1
	y4 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[365])))
	y5 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[304])))
	y6 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[263])))
	y7 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[366])))
	ac = Fn11687(m, du+843648, fR, y4, fR, y5, y6, y7)
	a = m.M
	if ac == 0 {
		i = 275
		h = p
		j = c
		k = g
		l = fR
		n = 0
		o = q
		goto b
	}
	y8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	y9 = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(y9)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(ac)+64)) = fS
	ls = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < ls {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(fS))) = ls + 1
em:
	za = *(*int32)(unsafe.Add(a, uint32(c)+4))
	zb = m.G9
	zc = m.G1
	lt = *(*int32)(unsafe.Add(a, uint32(zc)+uint32(_consts[367])))
	if za != zb {
		goto en
	}
	zd = m.Env.PyDict_SetItem(m, c, lt, ac)
	a = m.M
	lu = zd
eo:
	lv = 0
	if lv <= lu {
		goto ep
	}
	i = 275
	h = p
	j = c
	k = g
	l = lv
	n = ac
	o = q
	goto b
en:
	ze = m.Env.PyObject_SetItem(m, c, lt, ac)
	a = m.M
	lu = ze
	goto eo
ep:
	lw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < lw {
		goto a0
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = lx
	if lx != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
a0:
	fT = 0
	dv = m.G1
	zf = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[368])))
	zg = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[304])))
	zh = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[263])))
	zi = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[369])))
	ad = Fn11687(m, dv+843664, fT, zf, fT, zg, zh, zi)
	a = m.M
	if ad == 0 {
		i = 292
		h = p
		j = c
		k = g
		l = fT
		n = 0
		o = q
		goto b
	}
	zj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	zk = m.Env.PyList_Append(m, q, ad)
	a = m.M
	zl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	zm = m.G9
	zn = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(zn)+uint32(_consts[370])))
	if zl != zm {
		goto eq
	}
	zo = m.Env.PyDict_SetItem(m, c, ly, ad)
	a = m.M
	lz = zo
er:
	lA = 0
	if lA <= lz {
		goto es
	}
	i = 292
	h = p
	j = c
	k = g
	l = lA
	n = ad
	o = q
	goto b
eq:
	zp = m.Env.PyObject_SetItem(m, c, ly, ad)
	a = m.M
	lz = zp
	goto er
es:
	lB = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < lB {
		goto a1
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = lC
	if lC != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
a1:
	fU = 0
	dw = m.G1
	zq = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[371])))
	zr = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[304])))
	zs = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[263])))
	zt = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[372])))
	aN = Fn11687(m, dw+843680, fU, zq, fU, zr, zs, zt)
	a = m.M
	if aN == 0 {
		i = 368
		h = p
		j = c
		k = g
		l = fU
		n = 0
		o = q
		goto b
	}
	zu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aN)
	a = m.M
	zv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	zw = m.G9
	zx = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(zx)+uint32(_consts[373])))
	if zv != zw {
		goto et
	}
	zy = m.Env.PyDict_SetItem(m, c, lD, aN)
	a = m.M
	lE = zy
eu:
	lF = 0
	if lF <= lE {
		goto ev
	}
	i = 368
	h = p
	j = c
	k = g
	l = lF
	n = aN
	o = q
	goto b
et:
	zz = m.Env.PyObject_SetItem(m, c, lD, aN)
	a = m.M
	lE = zz
	goto eu
ev:
	lG = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < lG {
		goto a2
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = lH
	if lH != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
a2:
	zA = m.G1
	zB = *(*int32)(unsafe.Add(a, uint32(zA)+uint32(_consts[310])))
	aO = Fn11692(m, p, zB, g, c)
	a = m.M
	if aO == 0 {
		lI = 0
		i = db
		h = p
		j = c
		k = g
		l = lI
		n = lI
		o = q
		goto b
	}
	zC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aO)
	a = m.M
	Fn11693(m, q, aO)
	a = m.M
	lJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < lJ {
		goto a3
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = lK
	if lK != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
a3:
	lL = 0
	lM = m.G1
	zD = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[263])))
	zE = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[310])))
	zF = m.Env.PyDict_SetItem(m, zD, zE, aO)
	a = m.M
	if !(lL <= zF) {
		i = db
		h = p
		j = c
		k = g
		l = lL
		n = aO
		o = 0
		goto b
	}
	lN = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < lN {
		goto a4
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = lO
	if lO != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
a4:
	lP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < lP {
		goto a5
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = lQ
	if lQ != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a5:
	lR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < lR {
		goto a6
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = lS
	if lS != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
a6:
	lT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < lT {
		goto a7
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = lU
	if lU != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
a7:
	zG = m.G1
	zH = *(*int32)(unsafe.Add(a, uint32(zG)+uint32(_consts[310])))
	b7 = Fn11685(m, zH)
	a = m.M
	if b7 == 0 {
		e = 1
		d = b
		f = 386
		goto a
	}
	lV = 0
	lW = m.G1
	zI = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[263])))
	zJ = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[374])))
	zK = m.Env.PyDict_SetItem(m, zI, zJ, b7)
	a = m.M
	if !(lV <= zK) {
		w = 386
		x = b7
		y = lV
		goto d
	}
	lX = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < lX {
		goto a8
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = lY
	if lY != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
a8:
	b8 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn11694(m, b8, b+60, b+56, b+52)
	a = m.M
	b9 = 0
	zL = m.G1
	zM = *(*int32)(unsafe.Add(a, uint32(zL)+uint32(_consts[375])))
	ca = Fn11683(m, zM, b9, b9, b9, b9)
	a = m.M
	if ca == b9 {
		goto a9
	}
	lZ = m.G1
	zN = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[263])))
	zO = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[375])))
	zP = m.Env.PyDict_SetItem(m, zN, zO, ca)
	a = m.M
	if zP < 0 {
		goto a9
	}
	l1 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < l1 {
		goto ba
	}
	l2 = l1 + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = l2
	if l2 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
ba:
	l3 = 0
	eC = 395
	zQ = m.G1
	zR = *(*int32)(unsafe.Add(a, uint32(zQ)+uint32(_consts[375])))
	aP = Fn11685(m, zR)
	a = m.M
	if aP != 0 {
		goto ew
	}
	cb = eC
	cc = l3
	cd = 0
p:
	z8 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	z9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Aa = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn11696(m, b8, z8, z9, Aa)
	a = m.M
	af = 0
	if cc == af {
		eT = cb
		eU = cd
		eV = af
		eW = af
		eX = af
		eY = af
		goto P
	}
	i = cb
	h = cc
	j = af
	k = cd
	l = af
	n = af
	o = af
	goto b
bb:
	eE = 0
	dx = m.G1
	Ae = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[376])))
	Af = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[304])))
	Ag = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[263])))
	Ah = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[377])))
	bv = Fn11687(m, dx+843696, eE, Ae, eE, Af, Ag, Ah)
	a = m.M
	if bv != 0 {
		goto ex
	}
	e = 1
	d = b
	f = 398
	goto a
ey:
	eD = *(*int32)(unsafe.Add(a, uint32(b8)+88))
	me = 0
	*(*int32)(unsafe.Add(a, uint32(b8)+88)) = me
	if eD == me {
		goto z
	}
	mf = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < mf {
		goto z
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = mg
	if mg != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
z:
	Ab = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Ac = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Ad = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn11696(m, b8, Ab, Ac, Ad)
	a = m.M
	goto bb
a9:
	Fn11661(m, ca)
	a = m.M
	z5 = m.G3
	z6 = *(*int32)(unsafe.Add(a, uint32(z5)))
	z7 = Fn11695(m, b8, z6)
	a = m.M
	if z7 != 0 {
		goto ey
	}
	cb = 390
	cc = 0
	cd = b9
	goto p
ew:
	zS = m.G1
	l4 = *(*int32)(unsafe.Add(a, uint32(zS)+uint32(_consts[310])))
	zT = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	l5 = *(*int32)(unsafe.Add(a, uint32(zT)+72))
	if l5 == 0 {
		goto ez
	}
	zU = m.T0[l5].(func(*base.Module, int32, int32) int32)(m, aP, l4)
	a = m.M
	ae = zU
eA:
	if ae == 0 {
		cb = eC
		cc = l3
		cd = aP
		goto p
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < l6 {
		goto bc
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = l7
	if l7 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bc:
	l8 = 0
	l9 = m.G1
	zW = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[263])))
	zX = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[310])))
	zY = m.Env.PyDict_SetItem(m, zW, zX, ae)
	a = m.M
	if l8 <= zY {
		goto eB
	}
	cb = eC
	cc = ae
	cd = l8
	goto p
ez:
	zV = m.Env.PyObject_GetAttr(m, aP, l4)
	a = m.M
	ae = zV
	goto eA
eB:
	ma = 0
	mb = m.G1
	zZ = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[263])))
	z0 = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[378])))
	z1 = m.Env.PyDict_SetItem(m, zZ, z0, ae)
	a = m.M
	if !(ma <= z1) {
		cb = eC
		cc = ae
		cd = ma
		goto p
	}
	mc = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < mc {
		goto bd
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = md
	if md != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bd:
	z2 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11661(m, z2)
	a = m.M
	fV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fV
	z3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn11661(m, z3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fV
	z4 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn11661(m, z4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fV
	goto bb
ex:
	Ai = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bv)
	a = m.M
	mh = m.G1
	Aj = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[263])))
	Ak = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[376])))
	Al = m.Env.PyDict_SetItem(m, Aj, Ak, bv)
	a = m.M
	if !(0 <= Al) {
		s = 398
		t = bv
		u = eE
		v = 0
		goto c
	}
	mi = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < mi {
		goto be
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = mj
	if mj != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
be:
	Am = m.G1
	An = *(*int32)(unsafe.Add(a, uint32(Am)+uint32(_consts[282])))
	aQ = Fn11685(m, An)
	a = m.M
	if aQ == 0 {
		e = 1
		d = b
		f = 409
		goto a
	}
	Ao = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(Ao)+uint32(_consts[297])))
	Ap = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	ml = *(*int32)(unsafe.Add(a, uint32(Ap)+72))
	if ml == 0 {
		goto eC
	}
	Aq = m.T0[ml].(func(*base.Module, int32, int32) int32)(m, aQ, mk)
	a = m.M
	ag = Aq
eD:
	if ag == 0 {
		rV = aQ
		rW = eE
		goto as
	}
	mm = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < mm {
		goto bf
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = mn
	if mn != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bf:
	As = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(As)+uint32(_consts[379])))
	At = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	mp = *(*int32)(unsafe.Add(a, uint32(At)+72))
	if mp == 0 {
		goto eE
	}
	Au = m.T0[mp].(func(*base.Module, int32, int32) int32)(m, ag, mo)
	a = m.M
	bw = Au
eF:
	if bw != 0 {
		goto eG
	}
	eF = 0
	N = 409
	O = ag
	P = eF
	Q = eF
	R = eF
	S = eF
	goto j
eC:
	Ar = m.Env.PyObject_GetAttr(m, aQ, mk)
	a = m.M
	ag = Ar
	goto eD
eE:
	Av = m.Env.PyObject_GetAttr(m, ag, mo)
	a = m.M
	bw = Av
	goto eF
eG:
	mq = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < mq {
		goto bg
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = mr
	if mr != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bg:
	fW = 0
	ms = m.G1
	Aw = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[263])))
	Ax = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[379])))
	Ay = m.Env.PyDict_SetItem(m, Aw, Ax, bw)
	a = m.M
	if Ay < fW {
		rV = bw
		rW = fW
		goto as
	}
	mt = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < mt {
		goto bh
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = mu
	if mu != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
bh:
	Az = m.G1
	AA = *(*int32)(unsafe.Add(a, uint32(Az)+uint32(_consts[282])))
	aR = Fn11685(m, AA)
	a = m.M
	if aR == 0 {
		e = 1
		d = b
		f = 410
		goto a
	}
	AB = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(AB)+uint32(_consts[297])))
	AC = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	mw = *(*int32)(unsafe.Add(a, uint32(AC)+72))
	if mw == 0 {
		goto eH
	}
	AD = m.T0[mw].(func(*base.Module, int32, int32) int32)(m, aR, mv)
	a = m.M
	ah = AD
eI:
	if ah == 0 {
		rT = aR
		rU = fW
		goto at
	}
	mx = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < mx {
		goto bi
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = my
	if my != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bi:
	AF = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(AF)+uint32(_consts[380])))
	AG = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	mA = *(*int32)(unsafe.Add(a, uint32(AG)+72))
	if mA == 0 {
		goto eJ
	}
	AH = m.T0[mA].(func(*base.Module, int32, int32) int32)(m, ah, mz)
	a = m.M
	bx = AH
eK:
	if bx != 0 {
		goto eL
	}
	eG = 0
	N = 410
	O = ah
	P = eG
	Q = eG
	R = eG
	S = eG
	goto j
eH:
	AE = m.Env.PyObject_GetAttr(m, aR, mv)
	a = m.M
	ah = AE
	goto eI
eJ:
	AI = m.Env.PyObject_GetAttr(m, ah, mz)
	a = m.M
	bx = AI
	goto eK
eL:
	mB = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < mB {
		goto bj
	}
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = mC
	if mC != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bj:
	fX = 0
	mD = m.G1
	AJ = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[263])))
	AK = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[380])))
	AL = m.Env.PyDict_SetItem(m, AJ, AK, bx)
	a = m.M
	if AL < fX {
		rT = bx
		rU = fX
		goto at
	}
	mE = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < mE {
		goto bk
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = mF
	if mF != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
bk:
	AM = m.G1
	AN = *(*int32)(unsafe.Add(a, uint32(AM)+uint32(_consts[282])))
	aS = Fn11685(m, AN)
	a = m.M
	if aS == 0 {
		e = 1
		d = b
		f = 411
		goto a
	}
	AO = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(AO)+uint32(_consts[297])))
	AP = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	mH = *(*int32)(unsafe.Add(a, uint32(AP)+72))
	if mH == 0 {
		goto eM
	}
	AQ = m.T0[mH].(func(*base.Module, int32, int32) int32)(m, aS, mG)
	a = m.M
	ai = AQ
eN:
	if ai == 0 {
		rR = aS
		rS = fX
		goto au
	}
	mI = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < mI {
		goto bl
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = mJ
	if mJ != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bl:
	AS = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(AS)+uint32(_consts[381])))
	AT = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	mL = *(*int32)(unsafe.Add(a, uint32(AT)+72))
	if mL == 0 {
		goto eO
	}
	AU = m.T0[mL].(func(*base.Module, int32, int32) int32)(m, ai, mK)
	a = m.M
	by = AU
eP:
	if by != 0 {
		goto eQ
	}
	eH = 0
	N = 411
	O = ai
	P = eH
	Q = eH
	R = eH
	S = eH
	goto j
eM:
	AR = m.Env.PyObject_GetAttr(m, aS, mG)
	a = m.M
	ai = AR
	goto eN
eO:
	AV = m.Env.PyObject_GetAttr(m, ai, mK)
	a = m.M
	by = AV
	goto eP
eQ:
	mM = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < mM {
		goto bm
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = mN
	if mN != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bm:
	mO = 0
	mP = m.G1
	AW = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[263])))
	AX = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[381])))
	AY = m.Env.PyDict_SetItem(m, AW, AX, by)
	a = m.M
	if AY < mO {
		rR = by
		rS = mO
		goto au
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < mQ {
		goto bn
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = mR
	if mR != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
bn:
	fY = 0
	dy = m.G1
	AZ = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[382])))
	A0 = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[304])))
	A1 = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[263])))
	A2 = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[383])))
	G = Fn11687(m, dy+843712, 8, AZ, fY, A0, A1, A2)
	a = m.M
	if G == 0 {
		e = 1
		d = b
		f = 414
		goto a
	}
	A3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, G)
	a = m.M
	A4 = m.G1
	A5 = *(*int32)(unsafe.Add(a, uint32(A4)+uint32(_consts[384])))
	mS = 0
	mT = m.Env.PyObject_CallObject(m, A5, mS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+56)) = mT
	fZ = 414
	if mT == mS {
		ba = fZ
		bb = G
		bc = fY
		goto k
	}
	A6 = m.G1
	A7 = *(*int32)(unsafe.Add(a, uint32(A6)+uint32(_consts[381])))
	mU = Fn11685(m, A7)
	a = m.M
	if mU == 0 {
		ba = fZ
		bb = G
		bc = fY
		goto k
	}
	A8 = *(*int32)(unsafe.Add(a, uint32(G)+56))
	*(*int32)(unsafe.Add(a, uint32(A8)+8)) = mU
	A9 = m.G2
	*(*int32)(unsafe.Add(a, uint32(G)+72)) = A9 + 7207
	mV = 0
	mW = m.G1
	Ba = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[263])))
	Bb = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[382])))
	Bc = m.Env.PyDict_SetItem(m, Ba, Bb, G)
	a = m.M
	if Bc < mV {
		ba = fZ
		bb = G
		bc = mV
		goto k
	}
	mX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < mX {
		goto bo
	}
	mY = mX + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = mY
	if mY != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bo:
	f0 = 0
	dz = m.G1
	Bd = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[385])))
	Be = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[304])))
	Bf = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[263])))
	Bg = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[386])))
	bz = Fn11687(m, dz+843728, f0, Bd, f0, Be, Bf, Bg)
	a = m.M
	if bz == 0 {
		e = 1
		d = b
		f = 444
		goto a
	}
	Bh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bz)
	a = m.M
	mZ = m.G1
	Bi = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[263])))
	Bj = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[385])))
	Bk = m.Env.PyDict_SetItem(m, Bi, Bj, bz)
	a = m.M
	if !(0 <= Bk) {
		s = 444
		t = bz
		u = f0
		v = 0
		goto c
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < m0 {
		goto bp
	}
	m1 = m0 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = m1
	if m1 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
bp:
	m2 = 0
	dA = m.G1
	Bl = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[387])))
	Bm = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[304])))
	Bn = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[263])))
	Bo = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[388])))
	bA = Fn11687(m, dA+843744, 8, Bl, m2, Bm, Bn, Bo)
	a = m.M
	if bA == 0 {
		e = 1
		d = b
		f = 449
		goto a
	}
	Bp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bA)
	a = m.M
	m3 = m.G1
	Bq = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[263])))
	Br = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[387])))
	Bs = m.Env.PyDict_SetItem(m, Bq, Br, bA)
	a = m.M
	if !(0 <= Bs) {
		s = 449
		t = bA
		u = m2
		v = 0
		goto c
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < m4 {
		goto bq
	}
	m5 = m4 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = m5
	if m5 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
bq:
	m6 = 0
	dB = m.G1
	Bt = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[389])))
	Bu = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[304])))
	Bv = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[263])))
	Bw = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[390])))
	bB = Fn11687(m, dB+843760, 8, Bt, m6, Bu, Bv, Bw)
	a = m.M
	if bB == 0 {
		e = 1
		d = b
		f = 497
		goto a
	}
	Bx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bB)
	a = m.M
	m7 = m.G1
	By = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[263])))
	Bz = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[389])))
	BA = m.Env.PyDict_SetItem(m, By, Bz, bB)
	a = m.M
	if !(0 <= BA) {
		s = 497
		t = bB
		u = m6
		v = 0
		goto c
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < m8 {
		goto br
	}
	m9 = m8 + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = m9
	if m9 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
br:
	na = 0
	dC = m.G1
	BB = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[391])))
	BC = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[304])))
	BD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[263])))
	BE = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[392])))
	bC = Fn11687(m, dC+843776, 8, BB, na, BC, BD, BE)
	a = m.M
	if bC == 0 {
		e = 1
		d = b
		f = 545
		goto a
	}
	BF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bC)
	a = m.M
	nb = m.G1
	BG = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[263])))
	BH = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[391])))
	BI = m.Env.PyDict_SetItem(m, BG, BH, bC)
	a = m.M
	if !(0 <= BI) {
		s = 545
		t = bC
		u = na
		v = 0
		goto c
	}
	nc = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < nc {
		goto bs
	}
	nd = nc + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = nd
	if nd != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
bs:
	ne = 0
	eI = m.G1
	BJ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[266])))
	nf = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[393])))
	BK = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[304])))
	BL = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[394])))
	r = Fn11690(m, ne, BJ, nf, nf, BK, BL)
	a = m.M
	if r == 0 {
		e = 1
		d = b
		f = 567
		goto a
	}
	ng = 574
	dD = m.G1
	f1 = 0
	BM = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[395])))
	BN = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[304])))
	BO = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[263])))
	BP = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[396])))
	aT = Fn11687(m, dD+843792, f1, BM, f1, BN, BO, BP)
	a = m.M
	if aT == f1 {
		ba = ng
		bb = r
		bc = ne
		goto k
	}
	BQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aT)
	a = m.M
	BR = *(*int32)(unsafe.Add(a, uint32(r)+4))
	BS = m.G9
	BT = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(BT)+uint32(_consts[319])))
	if BR != BS {
		goto eR
	}
	BU = m.Env.PyDict_SetItem(m, r, nh, aT)
	a = m.M
	ni = BU
eS:
	nj = 0
	if nj <= ni {
		goto eT
	}
	s = ng
	t = r
	u = aT
	v = nj
	goto c
eR:
	BV = m.Env.PyObject_SetItem(m, r, nh, aT)
	a = m.M
	ni = BV
	goto eS
eT:
	nk = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < nk {
		goto bt
	}
	nl = nk + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = nl
	if nl != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bt:
	nm = 591
	eJ = 0
	dE = m.G1
	BW = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[397])))
	BX = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[304])))
	BY = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[263])))
	BZ = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[398])))
	aU = Fn11687(m, dE+843808, eJ, BW, eJ, BX, BY, BZ)
	a = m.M
	if aU == eJ {
		ba = nm
		bb = r
		bc = eJ
		goto k
	}
	B0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aU)
	a = m.M
	B1 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	B2 = m.G9
	B3 = m.G1
	nn = *(*int32)(unsafe.Add(a, uint32(B3)+uint32(_consts[399])))
	if B1 != B2 {
		goto eU
	}
	B4 = m.Env.PyDict_SetItem(m, r, nn, aU)
	a = m.M
	no = B4
eV:
	np = 0
	if np <= no {
		goto eW
	}
	s = nm
	t = r
	u = aU
	v = np
	goto c
eU:
	B5 = m.Env.PyObject_SetItem(m, r, nn, aU)
	a = m.M
	no = B5
	goto eV
eW:
	nq = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < nq {
		goto bu
	}
	nr = nq + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = nr
	if nr != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bu:
	ns = 594
	eK = 0
	dF = m.G1
	B6 = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[400])))
	B7 = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[304])))
	B8 = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[263])))
	B9 = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[401])))
	aV = Fn11687(m, dF+843824, eK, B6, eK, B7, B8, B9)
	a = m.M
	if aV == eK {
		ba = ns
		bb = r
		bc = eK
		goto k
	}
	Ca = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aV)
	a = m.M
	Cb = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Cc = m.G9
	Cd = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(Cd)+uint32(_consts[402])))
	if Cb != Cc {
		goto eX
	}
	Ce = m.Env.PyDict_SetItem(m, r, nt, aV)
	a = m.M
	nu = Ce
eY:
	nv = 0
	if nv <= nu {
		goto eZ
	}
	s = ns
	t = r
	u = aV
	v = nv
	goto c
eX:
	Cf = m.Env.PyObject_SetItem(m, r, nt, aV)
	a = m.M
	nu = Cf
	goto eY
eZ:
	nw = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < nw {
		goto bv
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = nx
	if nx != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bv:
	ny = 597
	f2 = 0
	dG = m.G1
	Cg = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[403])))
	Ch = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[304])))
	Ci = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[263])))
	Cj = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[404])))
	aW = Fn11687(m, dG+843840, 8, Cg, f2, Ch, Ci, Cj)
	a = m.M
	if aW == f2 {
		ba = ny
		bb = r
		bc = f2
		goto k
	}
	Ck = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aW)
	a = m.M
	Cl = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Cm = m.G9
	Cn = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(Cn)+uint32(_consts[405])))
	if Cl != Cm {
		goto e0
	}
	Co = m.Env.PyDict_SetItem(m, r, nz, aW)
	a = m.M
	nA = Co
e1:
	nB = 0
	if nB <= nA {
		goto e2
	}
	s = ny
	t = r
	u = aW
	v = nB
	goto c
e0:
	Cp = m.Env.PyObject_SetItem(m, r, nz, aW)
	a = m.M
	nA = Cp
	goto e1
e2:
	nC = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < nC {
		goto bw
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = nD
	if nD != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bw:
	nE = 604
	eL = 0
	dH = m.G1
	Cq = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[406])))
	Cr = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[304])))
	Cs = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[263])))
	Ct = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[407])))
	aX = Fn11687(m, dH+843856, eL, Cq, eL, Cr, Cs, Ct)
	a = m.M
	if aX == eL {
		r2 = nE
		r3 = r
		r4 = eL
		goto aq
	}
	Cu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aX)
	a = m.M
	Cv = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Cw = m.G9
	Cx = m.G1
	nF = *(*int32)(unsafe.Add(a, uint32(Cx)+uint32(_consts[301])))
	if Cv != Cw {
		goto e3
	}
	Cy = m.Env.PyDict_SetItem(m, r, nF, aX)
	a = m.M
	nG = Cy
e4:
	nH = 0
	if nH <= nG {
		goto e5
	}
	s = nE
	t = r
	u = aX
	v = nH
	goto c
e3:
	Cz = m.Env.PyObject_SetItem(m, r, nF, aX)
	a = m.M
	nG = Cz
	goto e4
e5:
	nI = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < nI {
		goto bx
	}
	nJ = nI + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = nJ
	if nJ != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bx:
	nK = 611
	eM = 0
	dI = m.G1
	CA = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[408])))
	CB = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[304])))
	CC = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[263])))
	CD = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[409])))
	aY = Fn11687(m, dI+843872, eM, CA, eM, CB, CC, CD)
	a = m.M
	if aY == eM {
		d8 = nK
		d9 = r
		ea = eM
		goto n
	}
	CE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aY)
	a = m.M
	CF = *(*int32)(unsafe.Add(a, uint32(r)+4))
	CG = m.G9
	CH = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(CH)+uint32(_consts[410])))
	if CF != CG {
		goto e6
	}
	CI = m.Env.PyDict_SetItem(m, r, nL, aY)
	a = m.M
	nM = CI
e7:
	nN = 0
	if nN <= nM {
		goto e8
	}
	cH = nK
	cI = r
	cJ = aY
	cK = 0
	cL = nN
	goto l
e6:
	CJ = m.Env.PyObject_SetItem(m, r, nL, aY)
	a = m.M
	nM = CJ
	goto e7
e8:
	nO = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < nO {
		goto by
	}
	nP = nO + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = nP
	if nP != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
by:
	nQ = 618
	eN = 0
	dJ = m.G1
	CK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[411])))
	CL = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[304])))
	CM = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[263])))
	CN = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[412])))
	aZ = Fn11687(m, dJ+843888, eN, CK, eN, CL, CM, CN)
	a = m.M
	if aZ == eN {
		d8 = nQ
		d9 = r
		ea = eN
		goto n
	}
	CO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aZ)
	a = m.M
	CP = *(*int32)(unsafe.Add(a, uint32(r)+4))
	CQ = m.G9
	CR = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(CR)+uint32(_consts[413])))
	if CP != CQ {
		goto e9
	}
	CS = m.Env.PyDict_SetItem(m, r, nR, aZ)
	a = m.M
	nS = CS
fa:
	nT = 0
	if nT <= nS {
		goto fb
	}
	cH = nQ
	cI = r
	cJ = aZ
	cK = 0
	cL = nT
	goto l
e9:
	CT = m.Env.PyObject_SetItem(m, r, nR, aZ)
	a = m.M
	nS = CT
	goto fa
fb:
	nU = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < nU {
		goto bz
	}
	nV = nU + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = nV
	if nV != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bz:
	nW = 627
	f3 = 0
	dK = m.G1
	CU = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[414])))
	CV = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[304])))
	CW = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[263])))
	CX = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[415])))
	aj = Fn11687(m, dK+843904, 8, CU, f3, CV, CW, CX)
	a = m.M
	if aj == f3 {
		d8 = nW
		d9 = r
		ea = f3
		goto n
	}
	CY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aj)
	a = m.M
	CZ = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(CZ)+uint32(_consts[416])))
	*(*int32)(unsafe.Add(a, uint32(aj)+64)) = f4
	nX = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < nX {
		goto fc
	}
	*(*int32)(unsafe.Add(a, uint32(f4))) = nX + 1
fc:
	C0 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	C1 = m.G9
	C2 = m.G1
	nY = *(*int32)(unsafe.Add(a, uint32(C2)+uint32(_consts[417])))
	if C0 != C1 {
		goto fd
	}
	C3 = m.Env.PyDict_SetItem(m, r, nY, aj)
	a = m.M
	nZ = C3
fe:
	n0 = 0
	if n0 <= nZ {
		goto ff
	}
	cH = nW
	cI = r
	cJ = aj
	cK = 0
	cL = n0
	goto l
fd:
	C4 = m.Env.PyObject_SetItem(m, r, nY, aj)
	a = m.M
	nZ = C4
	goto fe
ff:
	n1 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < n1 {
		goto bA
	}
	n2 = n1 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = n2
	if n2 != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bA:
	n3 = m.G1
	C5 = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[266])))
	C6 = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[393])))
	n4 = 567
	C7 = m.G8
	bD = Fn11692(m, C7, C6, C5, r)
	a = m.M
	if bD == 0 {
		V = n4
		W = r
		goto g
	}
	C8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bD)
	a = m.M
	n5 = 0
	n6 = m.G1
	C9 = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[263])))
	Da = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[393])))
	Db = m.Env.PyDict_SetItem(m, C9, Da, bD)
	a = m.M
	if !(n5 <= Db) {
		cH = n4
		cI = r
		cJ = bD
		cK = 0
		cL = n5
		goto l
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < n7 {
		goto bB
	}
	n8 = n7 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = n8
	if n8 != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
bB:
	n9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < n9 {
		goto bC
	}
	oa = n9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = oa
	if oa != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bC:
	ak = m.Env.PyDict_New(m)
	a = m.M
	if ak == 0 {
		e = 1
		d = b
		f = 642
		goto a
	}
	ob = 0
	oc = 642
	Dc = m.G1
	Dd = *(*int32)(unsafe.Add(a, uint32(Dc)+uint32(_consts[418])))
	De = m.G5
	Df = m.Env.PyDict_SetItem(m, ak, Dd, De)
	a = m.M
	if Df < ob {
		d8 = oc
		d9 = ak
		ea = ob
		goto n
	}
	eO = 0
	dL = m.G1
	Dg = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[419])))
	Dh = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[304])))
	Di = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[263])))
	Dj = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[420])))
	a0 = Fn11687(m, dL+843920, eO, Dg, eO, Dh, Di, Dj)
	a = m.M
	if a0 == eO {
		d8 = oc
		d9 = ak
		ea = eO
		goto n
	}
	Dk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a0)+68)) = ak
	dM = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dM {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = dM + 1
	if dM == 1073741823 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = dM
	if dM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
A:
	od = 0
	oe = m.G1
	Dl = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[263])))
	Dm = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[419])))
	Dn = m.Env.PyDict_SetItem(m, Dl, Dm, a0)
	a = m.M
	if !(od <= Dn) {
		w = 642
		x = a0
		y = od
		goto d
	}
	of = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < of {
		goto bD
	}
	og = of + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = og
	if og != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bD:
	Do = m.G1
	Dp = *(*int32)(unsafe.Add(a, uint32(Do)+uint32(_consts[288])))
	a1 = Fn11685(m, Dp)
	a = m.M
	if a1 == 0 {
		goto av
	}
	Dq = m.G1
	oh = *(*int32)(unsafe.Add(a, uint32(Dq)+uint32(_consts[421])))
	Dr = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	oi = *(*int32)(unsafe.Add(a, uint32(Dr)+72))
	if oi == 0 {
		goto fg
	}
	Ds = m.T0[oi].(func(*base.Module, int32, int32) int32)(m, a1, oh)
	a = m.M
	bE = Ds
fh:
	if bE != 0 {
		goto fi
	}
	gi = 698
	gj = 0
	gk = a1
	goto ap
fg:
	Dt = m.Env.PyObject_GetAttr(m, a1, oh)
	a = m.M
	bE = Dt
	goto fh
fi:
	oj = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < oj {
		goto bE
	}
	ok = oj + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = ok
	if ok != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
bE:
	f5 = 0
	dN = m.G1
	Du = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[422])))
	Dv = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[304])))
	Dw = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[263])))
	Dx = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[423])))
	ce = Fn11687(m, dN+843936, f5, Du, f5, Dv, Dw, Dx)
	a = m.M
	if ce == 0 {
		cR = z
		cS = b
		cT = 698
		cU = bE
		cV = f5
		goto v
	}
	Dy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ce
	ol = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ol
	cf = Fn11686(m, bE, b+68, -2147483647, ol)
	a = m.M
	om = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < om {
		goto bF
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = on
	if on != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
bF:
	oo = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < oo {
		goto bG
	}
	op = oo + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = op
	if op != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
bG:
	if cf == 0 {
		goto av
	}
	oq = 0
	or = m.G1
	Dz = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[263])))
	DA = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[422])))
	DB = m.Env.PyDict_SetItem(m, Dz, DA, cf)
	a = m.M
	if !(oq <= DB) {
		w = 698
		x = cf
		y = oq
		goto d
	}
	os = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < os {
		goto bH
	}
	ot = os + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = ot
	if ot != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
bH:
	dO = m.G1
	DC = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[424])))
	DD = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[304])))
	DE = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[263])))
	DF = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[425])))
	a2 = Fn11687(m, dO+843952, 8, DC, 0, DD, DE, DF)
	a = m.M
	if a2 == 0 {
		e = 1
		d = b
		f = 710
		goto a
	}
	DG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a2)
	a = m.M
	DH = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(DH)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(a2)+64)) = f6
	ou = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < ou {
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(f6))) = ou + 1
fj:
	ov = 0
	ow = m.G1
	DI = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[263])))
	DJ = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[424])))
	DK = m.Env.PyDict_SetItem(m, DI, DJ, a2)
	a = m.M
	if !(ov <= DK) {
		w = 710
		x = a2
		y = ov
		goto d
	}
	ox = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ox {
		goto bI
	}
	oy = ox + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = oy
	if oy != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bI:
	a3 = m.Env.PyDict_New(m)
	a = m.M
	if a3 == 0 {
		e = 1
		d = b
		f = 730
		goto a
	}
	oz = 0
	DL = m.G1
	DM = *(*int32)(unsafe.Add(a, uint32(DL)+uint32(_consts[313])))
	DN = m.G5
	DO = m.Env.PyDict_SetItem(m, a3, DM, DN)
	a = m.M
	if DO < oz {
		rP = oz
		goto aw
	}
	eP = 0
	dP = m.G1
	DP = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[426])))
	DQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[304])))
	DR = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[263])))
	DS = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[427])))
	a4 = Fn11687(m, dP+843968, eP, DP, eP, DQ, DR, DS)
	a = m.M
	if a4 == eP {
		rP = eP
		goto aw
	}
	DT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a4)+68)) = a3
	dQ = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < dQ {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = dQ + 1
	if dQ == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = dQ
	if dQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
B:
	f7 = 0
	oA = m.G1
	DU = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[263])))
	DV = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[426])))
	DW = m.Env.PyDict_SetItem(m, DU, DV, a4)
	a = m.M
	if !(f7 <= DW) {
		cR = z
		cS = b
		cT = 730
		cU = a4
		cV = f7
		goto v
	}
	oB = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < oB {
		goto bJ
	}
	oC = oB + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = oC
	if oC != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
bJ:
	DX = m.G1
	DY = *(*int32)(unsafe.Add(a, uint32(DX)+uint32(_consts[297])))
	a5 = Fn11685(m, DY)
	a = m.M
	if a5 == 0 {
		e = 1
		d = b
		f = 762
		goto a
	}
	DZ = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(DZ)+uint32(_consts[428])))
	D0 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	oE = *(*int32)(unsafe.Add(a, uint32(D0)+72))
	if oE == 0 {
		goto fk
	}
	D1 = m.T0[oE].(func(*base.Module, int32, int32) int32)(m, a5, oD)
	a = m.M
	bF = D1
fl:
	if bF != 0 {
		goto fm
	}
	cR = z
	cS = b
	cT = 762
	cU = a5
	cV = f7
	goto v
fk:
	D2 = m.Env.PyObject_GetAttr(m, a5, oD)
	a = m.M
	bF = D2
	goto fl
fm:
	oF = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < oF {
		goto bK
	}
	oG = oF + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = oG
	if oG != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bF
	oH = 762
	oI = 0
	A = m.Env.PyTuple_FromArray(m, b+64, int32(1))
	a = m.M
	if A == 0 {
		f8 = 0
		N = oH
		O = bF
		P = f8
		Q = f8
		R = oI
		S = f8
		goto j
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < oJ {
		goto bL
	}
	oK = oJ + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = oK
	if oK != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
bL:
	oL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < oL {
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = oL + 1
fn:
	E = Fn11688(m, A)
	a = m.M
	if E == 0 {
		oM = 0
		N = oH
		O = A
		P = A
		Q = oM
		R = oI
		S = oM
		goto j
	}
	oN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < oN {
		goto bM
	}
	oO = oN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = oO
	if oO != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bM:
	H = Fn11689(m, E)
	a = m.M
	if H == 0 {
		oP = 0
		cM = 762
		cN = A
		cO = oP
		cP = oP
		cQ = E
		goto s
	}
	f9 = m.G1
	oQ = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[429])))
	D3 = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[304])))
	D4 = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[430])))
	B = Fn11690(m, H, E, oQ, oQ, D3, D4)
	a = m.M
	if B == 0 {
		oR = 0
		N = 762
		O = H
		P = A
		Q = oR
		R = oR
		S = E
		goto j
	}
	if E == A {
		goto bN
	}
	oS = 0
	D5 = m.G1
	D6 = m.Env.PyDict_SetItemString(m, B, D5+104136, A)
	a = m.M
	if oS <= D6 {
		goto bN
	}
	o6 = 762
	o7 = oS
	o8 = A
fo:
	i = o6
	h = B
	j = E
	k = H
	l = o7
	n = o8
	o = 0
	goto b
fp:
	pd = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < pd {
		goto bO
	}
	pe = pd + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = pe
	if pe != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bO:
	pf = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < pf {
		goto bP
	}
	pg = pf + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = pg
	if pg != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bP:
	ph = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ph {
		goto bQ
	}
	pi = ph + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = pi
	if pi != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bQ:
	pj = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < pj {
		goto bR
	}
	pk = pj + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = pk
	if pk != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bR:
	gh = 0
	dT = m.G1
	Ez = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[431])))
	EA = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[304])))
	EB = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[263])))
	EC = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[432])))
	bG = Fn11687(m, dT+844016, gh, Ez, gh, EA, EB, EC)
	a = m.M
	if bG != 0 {
		goto fq
	}
	e = 1
	d = b
	f = 791
	goto a
C:
	i = ge
	h = B
	j = E
	k = H
	l = 0
	n = gf
	o = gg
	goto b
fr:
	Ev = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a6)
	a = m.M
	Fn11693(m, J, a6)
	a = m.M
	o9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < o9 {
		goto bS
	}
	pa = o9 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = pa
	if pa != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bS:
	pb = 0
	pc = m.G1
	Ew = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[263])))
	Ex = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[429])))
	Ey = m.Env.PyDict_SetItem(m, Ew, Ex, a6)
	a = m.M
	if pb <= Ey {
		goto fp
	}
	ge = ga
	gf = pb
	gg = a6
	goto C
bN:
	oT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < oT {
		goto bT
	}
	oU = oT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = oU
	if oU != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bT:
	oV = 0
	ga = 762
	J = m.Env.PyList_New(m, oV)
	a = m.M
	if J == 0 {
		oW = 0
		i = ga
		h = B
		j = E
		k = H
		l = oW
		n = oW
		o = oV
		goto b
	}
	gb = 0
	dR = m.G1
	D7 = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[433])))
	D8 = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[304])))
	D9 = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[263])))
	Ea = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[434])))
	al = Fn11687(m, dR+843984, gb, D7, gb, D8, D9, Ea)
	a = m.M
	if al == 0 {
		ge = 770
		gf = J
		gg = gb
		goto C
	}
	Eb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, al)
	a = m.M
	Ec = m.Env.PyList_Append(m, J, al)
	a = m.M
	Ed = *(*int32)(unsafe.Add(a, uint32(B)+4))
	Ee = m.G9
	Ef = m.G1
	oX = *(*int32)(unsafe.Add(a, uint32(Ef)+uint32(_consts[319])))
	if Ed != Ee {
		goto fs
	}
	Eg = m.Env.PyDict_SetItem(m, B, oX, al)
	a = m.M
	oY = Eg
ft:
	if 0 <= oY {
		goto fu
	}
	i = 770
	h = B
	j = E
	k = H
	l = 0
	n = J
	o = al
	goto b
fs:
	Eh = m.Env.PyObject_SetItem(m, B, oX, al)
	a = m.M
	oY = Eh
	goto ft
fu:
	oZ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < oZ {
		goto bU
	}
	o0 = oZ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = o0
	if o0 != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
bU:
	gc = 0
	dS = m.G1
	Ei = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[435])))
	Ej = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[304])))
	Ek = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[263])))
	El = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[436])))
	am = Fn11687(m, dS+844000, gc, Ei, gc, Ej, Ek, El)
	a = m.M
	if am == 0 {
		ge = 776
		gf = J
		gg = gc
		goto C
	}
	Em = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	En = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(En)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(am)+64)) = gd
	o1 = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < o1 {
		goto fv
	}
	*(*int32)(unsafe.Add(a, uint32(gd))) = o1 + 1
fv:
	Eo = *(*int32)(unsafe.Add(a, uint32(B)+4))
	Ep = m.G9
	Eq = m.G1
	o2 = *(*int32)(unsafe.Add(a, uint32(Eq)+uint32(_consts[355])))
	if Eo != Ep {
		goto fw
	}
	Er = m.Env.PyDict_SetItem(m, B, o2, am)
	a = m.M
	o3 = Er
fx:
	if 0 <= o3 {
		goto fy
	}
	i = 776
	h = B
	j = E
	k = H
	l = 0
	n = J
	o = am
	goto b
fw:
	Es = m.Env.PyObject_SetItem(m, B, o2, am)
	a = m.M
	o3 = Es
	goto fx
fy:
	o4 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < o4 {
		goto bV
	}
	o5 = o4 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = o5
	if o5 != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bV:
	Et = m.G1
	Eu = *(*int32)(unsafe.Add(a, uint32(Et)+uint32(_consts[429])))
	a6 = Fn11692(m, H, Eu, E, B)
	a = m.M
	if a6 != 0 {
		goto fr
	}
	o6 = ga
	o7 = 0
	o8 = J
	goto fo
fq:
	ED = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bG)
	a = m.M
	pl = m.G1
	EE = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[263])))
	EF = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[431])))
	EG = m.Env.PyDict_SetItem(m, EE, EF, bG)
	a = m.M
	if 0 <= EG {
		goto di
	}
	gi = 791
	gj = gh
	gk = bG
	goto ap
dj:
	pp = 0
	EH = m.G1
	EI = *(*int32)(unsafe.Add(a, uint32(EH)+uint32(_consts[437])))
	EJ = m.G30
	EK = m.Env.PyDict_SetItem(m, a7, EI, EJ)
	a = m.M
	if EK < pp {
		rN = pp
		goto bW
	}
	eQ = 0
	dU = m.G1
	EL = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[438])))
	EM = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[304])))
	EN = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[263])))
	EO = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[439])))
	a8 = Fn11687(m, dU+844032, eQ, EL, eQ, EM, EN, EO)
	a = m.M
	if a8 == eQ {
		rN = eQ
		goto bW
	}
	EP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a8)+68)) = a7
	dV = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < dV {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = dV + 1
	if dV == 1073741823 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = dV
	if dV != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
D:
	pq = 0
	pr = m.G1
	EQ = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[263])))
	ER = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[438])))
	ES = m.Env.PyDict_SetItem(m, EQ, ER, a8)
	a = m.M
	if pq <= ES {
		goto fz
	}
	w = 796
	x = a8
	y = pq
	goto d
bW:
	rO = 0
	cM = 796
	cN = rN
	cO = rO
	cP = rO
	cQ = a7
	goto s
fz:
	ps = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ps {
		goto bX
	}
	pt = ps + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = pt
	if pt != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bX:
	gl = 0
	dW = m.G1
	ET = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[440])))
	EU = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[304])))
	EV = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[263])))
	EW = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[441])))
	bH = Fn11687(m, dW+844048, gl, ET, gl, EU, EV, EW)
	a = m.M
	if bH == 0 {
		e = 1
		d = b
		f = 942
		goto a
	}
	EX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bH)
	a = m.M
	pu = m.G1
	EY = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[263])))
	EZ = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[440])))
	E0 = m.Env.PyDict_SetItem(m, EY, EZ, bH)
	a = m.M
	if !(0 <= E0) {
		w = 942
		x = bH
		y = gl
		goto d
	}
	pv = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < pv {
		goto bY
	}
	pw = pv + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = pw
	if pw != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
bY:
	gm = 0
	dX = m.G1
	E1 = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[442])))
	E2 = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[304])))
	E3 = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[263])))
	E4 = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[443])))
	bI = Fn11687(m, dX+844064, gm, E1, gm, E2, E3, E4)
	a = m.M
	if bI == 0 {
		e = 1
		d = b
		f = 1019
		goto a
	}
	E5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bI)
	a = m.M
	px = m.G1
	E6 = *(*int32)(unsafe.Add(a, uint32(px)+uint32(_consts[263])))
	E7 = *(*int32)(unsafe.Add(a, uint32(px)+uint32(_consts[442])))
	E8 = m.Env.PyDict_SetItem(m, E6, E7, bI)
	a = m.M
	if !(0 <= E8) {
		w = 1019
		x = bI
		y = gm
		goto d
	}
	py = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < py {
		goto bZ
	}
	pz = py + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = pz
	if pz != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
bZ:
	gn = 0
	dY = m.G1
	E9 = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[444])))
	Fa = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[304])))
	Fb = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[263])))
	Fc = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[445])))
	bJ = Fn11687(m, dY+844080, gn, E9, gn, Fa, Fb, Fc)
	a = m.M
	if bJ == 0 {
		e = 1
		d = b
		f = 1042
		goto a
	}
	Fd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bJ)
	a = m.M
	pA = m.G1
	Fe = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[263])))
	Ff = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[444])))
	Fg = m.Env.PyDict_SetItem(m, Fe, Ff, bJ)
	a = m.M
	if !(0 <= Fg) {
		w = 1042
		x = bJ
		y = gn
		goto d
	}
	pB = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < pB {
		goto b0
	}
	pC = pB + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = pC
	if pC != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
b0:
	Fh = m.G1
	Fi = *(*int32)(unsafe.Add(a, uint32(Fh)+uint32(_consts[444])))
	cg = Fn11685(m, Fi)
	a = m.M
	if cg == 0 {
		goto b1
	}
	Fj = m.G1
	Fk = *(*int32)(unsafe.Add(a, uint32(Fj)+uint32(_consts[310])))
	dZ = Fn11685(m, Fk)
	a = m.M
	if dZ != 0 {
		goto fA
	}
	V = 1069
	W = cg
	goto g
b1:
	e = 1
	d = b
	f = 1069
	goto a
fA:
	pD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pD
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dZ
	ch = Fn11686(m, cg, b+68, -2147483647, pD)
	a = m.M
	pE = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < pE {
		goto b2
	}
	pF = pE + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = pF
	if pF != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
b2:
	pG = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < pG {
		goto b3
	}
	pH = pG + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = pH
	if pH != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
b3:
	if ch == 0 {
		goto b1
	}
	pI = 0
	pJ = m.G1
	Fl = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[263])))
	Fm = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[446])))
	Fn = m.Env.PyDict_SetItem(m, Fl, Fm, ch)
	a = m.M
	if !(pI <= Fn) {
		w = 1069
		x = ch
		y = pI
		goto d
	}
	pK = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < pK {
		goto b4
	}
	pL = pK + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = pL
	if pL != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
b4:
	Fo = m.G1
	Fp = *(*int32)(unsafe.Add(a, uint32(Fo)+uint32(_consts[289])))
	a9 = Fn11685(m, Fp)
	a = m.M
	if a9 == 0 {
		goto b5
	}
	Fq = m.G1
	pM = *(*int32)(unsafe.Add(a, uint32(Fq)+uint32(_consts[447])))
	Fr = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	pN = *(*int32)(unsafe.Add(a, uint32(Fr)+72))
	if pN == 0 {
		goto fB
	}
	Fs = m.T0[pN].(func(*base.Module, int32, int32) int32)(m, a9, pM)
	a = m.M
	ci = Fs
fC:
	if ci != 0 {
		goto fD
	}
	pO = 0
	bd = z
	be = b
	bf = 1075
	bg = pO
	bh = pO
	bi = a9
	goto m
b5:
	e = 1
	d = b
	f = 1075
	goto a
fB:
	Ft = m.Env.PyObject_GetAttr(m, a9, pM)
	a = m.M
	ci = Ft
	goto fC
fD:
	pP = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < pP {
		goto b6
	}
	pQ = pP + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = pQ
	if pQ != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
b6:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	cj = Fn11686(m, ci, b+68, -2147483648, 0)
	a = m.M
	pR = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < pR {
		goto b7
	}
	pS = pR + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = pS
	if pS != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
b7:
	if cj == 0 {
		goto b5
	}
	pT = 0
	pU = m.G1
	Fu = *(*int32)(unsafe.Add(a, uint32(pU)+uint32(_consts[263])))
	Fv = *(*int32)(unsafe.Add(a, uint32(pU)+uint32(_consts[448])))
	Fw = m.Env.PyDict_SetItem(m, Fu, Fv, cj)
	a = m.M
	if !(pT <= Fw) {
		w = 1075
		x = cj
		y = pT
		goto d
	}
	pV = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < pV {
		goto b8
	}
	pW = pV + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = pW
	if pW != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
b8:
	pX = 0
	ck = m.Env.PySet_New(m, pX)
	a = m.M
	if ck == 0 {
		e = 1
		d = b
		f = 1076
		goto a
	}
	pY = m.G1
	Fx = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[263])))
	Fy = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[449])))
	Fz = m.Env.PyDict_SetItem(m, Fx, Fy, ck)
	a = m.M
	if !(0 <= Fz) {
		w = 1076
		x = ck
		y = pX
		goto d
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < pZ {
		goto b9
	}
	p0 = pZ + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = p0
	if p0 != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
b9:
	cl = m.Env.PyDict_New(m)
	a = m.M
	if cl == 0 {
		e = 1
		d = b
		f = 1080
		goto a
	}
	p1 = 0
	p2 = m.G1
	FA = *(*int32)(unsafe.Add(a, uint32(p2)+uint32(_consts[263])))
	FB = *(*int32)(unsafe.Add(a, uint32(p2)+uint32(_consts[450])))
	FC = m.Env.PyDict_SetItem(m, FA, FB, cl)
	a = m.M
	if !(p1 <= FC) {
		w = 1080
		x = cl
		y = p1
		goto d
	}
	p3 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < p3 {
		goto ca
	}
	p4 = p3 + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = p4
	if p4 != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
ca:
	gp = 0
	d0 = m.G1
	FD = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[451])))
	FE = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[304])))
	FF = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[263])))
	FG = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[452])))
	bK = Fn11687(m, d0+844096, gp, FD, gp, FE, FF, FG)
	a = m.M
	if bK == 0 {
		e = 1
		d = b
		f = 1083
		goto a
	}
	FH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bK)
	a = m.M
	p5 = m.G1
	FI = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[263])))
	FJ = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[451])))
	FK = m.Env.PyDict_SetItem(m, FI, FJ, bK)
	a = m.M
	if !(0 <= FK) {
		w = 1083
		x = bK
		y = gp
		goto d
	}
	p6 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < p6 {
		goto cb
	}
	p7 = p6 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = p7
	if p7 != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
cb:
	gq = 0
	d1 = m.G1
	FL = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[453])))
	FM = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[304])))
	FN = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[263])))
	FO = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[454])))
	bL = Fn11687(m, d1+844112, gq, FL, gq, FM, FN, FO)
	a = m.M
	if bL == 0 {
		e = 1
		d = b
		f = 1088
		goto a
	}
	FP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bL)
	a = m.M
	p8 = m.G1
	FQ = *(*int32)(unsafe.Add(a, uint32(p8)+uint32(_consts[263])))
	FR = *(*int32)(unsafe.Add(a, uint32(p8)+uint32(_consts[453])))
	FS = m.Env.PyDict_SetItem(m, FQ, FR, bL)
	a = m.M
	if !(0 <= FS) {
		w = 1088
		x = bL
		y = gq
		goto d
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < p9 {
		goto cc
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = qa
	if qa != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
cc:
	gr = 0
	d2 = m.G1
	FT = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[455])))
	FU = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[304])))
	FV = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[263])))
	FW = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[456])))
	bM = Fn11687(m, d2+844128, gr, FT, gr, FU, FV, FW)
	a = m.M
	if bM == 0 {
		e = 1
		d = b
		f = 1093
		goto a
	}
	FX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bM)
	a = m.M
	qb = m.G1
	FY = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[263])))
	FZ = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[455])))
	F0 = m.Env.PyDict_SetItem(m, FY, FZ, bM)
	a = m.M
	if !(0 <= F0) {
		w = 1093
		x = bM
		y = gr
		goto d
	}
	qc = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < qc {
		goto cd
	}
	qd = qc + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = qd
	if qd != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
cd:
	gs = 0
	d3 = m.G1
	F1 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[457])))
	F2 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[304])))
	F3 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[263])))
	F4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[458])))
	bN = Fn11687(m, d3+844144, gs, F1, gs, F2, F3, F4)
	a = m.M
	if bN == 0 {
		e = 1
		d = b
		f = 1101
		goto a
	}
	F5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bN)
	a = m.M
	qe = m.G1
	F6 = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[263])))
	F7 = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[457])))
	F8 = m.Env.PyDict_SetItem(m, F6, F7, bN)
	a = m.M
	if !(0 <= F8) {
		w = 1101
		x = bN
		y = gs
		goto d
	}
	qf = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < qf {
		goto ce
	}
	qg = qf + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = qg
	if qg != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
ce:
	gt = 0
	d4 = m.G1
	F9 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[459])))
	Ga = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[304])))
	Gb = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[263])))
	Gc = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[460])))
	bO = Fn11687(m, d4+844160, gt, F9, gt, Ga, Gb, Gc)
	a = m.M
	if bO == 0 {
		e = 1
		d = b
		f = 1109
		goto a
	}
	Gd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bO)
	a = m.M
	qh = m.G1
	Ge = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[263])))
	Gf = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[459])))
	Gg = m.Env.PyDict_SetItem(m, Ge, Gf, bO)
	a = m.M
	if !(0 <= Gg) {
		w = 1109
		x = bO
		y = gt
		goto d
	}
	qi = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < qi {
		goto cf
	}
	qj = qi + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = qj
	if qj != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
cf:
	gu = 0
	d5 = m.G1
	Gh = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[461])))
	Gi = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[304])))
	Gj = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[263])))
	Gk = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[462])))
	bP = Fn11687(m, d5+844176, gu, Gh, gu, Gi, Gj, Gk)
	a = m.M
	if bP == 0 {
		e = 1
		d = b
		f = 1118
		goto a
	}
	Gl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bP)
	a = m.M
	qk = m.G1
	Gm = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[263])))
	Gn = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[461])))
	Go = m.Env.PyDict_SetItem(m, Gm, Gn, bP)
	a = m.M
	if !(0 <= Go) {
		w = 1118
		x = bP
		y = gu
		goto d
	}
	ql = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < ql {
		goto cg
	}
	qm = ql + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = qm
	if qm != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
cg:
	gv = 0
	d6 = m.G1
	Gp = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[463])))
	Gq = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[304])))
	Gr = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[263])))
	Gs = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[464])))
	bQ = Fn11687(m, d6+844192, gv, Gp, gv, Gq, Gr, Gs)
	a = m.M
	if bQ == 0 {
		e = 1
		d = b
		f = 1123
		goto a
	}
	Gt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bQ)
	a = m.M
	qn = m.G1
	Gu = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[263])))
	Gv = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[463])))
	Gw = m.Env.PyDict_SetItem(m, Gu, Gv, bQ)
	a = m.M
	if !(0 <= Gw) {
		w = 1123
		x = bQ
		y = gv
		goto d
	}
	qo = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < qo {
		goto ch
	}
	qp = qo + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = qp
	if qp != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
ch:
	Gx = m.G1
	Gy = *(*int32)(unsafe.Add(a, uint32(Gx)+uint32(_consts[303])))
	cm = Fn11685(m, Gy)
	a = m.M
	if cm == 0 {
		e = 1
		d = b
		f = 1128
		goto a
	}
	qq = 0
	qr = m.G1
	Gz = *(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[263])))
	GA = *(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[465])))
	GB = m.Env.PyDict_SetItem(m, Gz, GA, cm)
	a = m.M
	if !(qq <= GB) {
		w = 1128
		x = cm
		y = qq
		goto d
	}
	qs = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < qs {
		goto ci
	}
	qt = qs + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = qt
	if qt != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
ci:
	GC = m.G1
	GD = *(*int32)(unsafe.Add(a, uint32(GC)+uint32(_consts[451])))
	cn = Fn11685(m, GD)
	a = m.M
	if cn == 0 {
		e = 1
		d = b
		f = 1129
		goto a
	}
	qu = 0
	qv = m.G1
	GE = *(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[263])))
	GF = *(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[466])))
	GG = m.Env.PyDict_SetItem(m, GE, GF, cn)
	a = m.M
	if !(qu <= GG) {
		w = 1129
		x = cn
		y = qu
		goto d
	}
	qw = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < qw {
		goto cj
	}
	qx = qw + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = qx
	if qx != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
cj:
	GH = m.G1
	GI = *(*int32)(unsafe.Add(a, uint32(GH)+uint32(_consts[453])))
	co = Fn11685(m, GI)
	a = m.M
	if co == 0 {
		e = 1
		d = b
		f = 1130
		goto a
	}
	qy = 0
	qz = m.G1
	GJ = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[263])))
	GK = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[467])))
	GL = m.Env.PyDict_SetItem(m, GJ, GK, co)
	a = m.M
	if !(qy <= GL) {
		w = 1130
		x = co
		y = qy
		goto d
	}
	qA = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < qA {
		goto ck
	}
	qB = qA + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = qB
	if qB != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
ck:
	GM = m.G1
	GN = *(*int32)(unsafe.Add(a, uint32(GM)+uint32(_consts[461])))
	cp = Fn11685(m, GN)
	a = m.M
	if cp == 0 {
		e = 1
		d = b
		f = 1131
		goto a
	}
	qC = 0
	qD = m.G1
	GO = *(*int32)(unsafe.Add(a, uint32(qD)+uint32(_consts[263])))
	GP = *(*int32)(unsafe.Add(a, uint32(qD)+uint32(_consts[468])))
	GQ = m.Env.PyDict_SetItem(m, GO, GP, cp)
	a = m.M
	if !(qC <= GQ) {
		w = 1131
		x = cp
		y = qC
		goto d
	}
	qE = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < qE {
		goto cl
	}
	qF = qE + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = qF
	if qF != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
cl:
	GR = m.G1
	GS = *(*int32)(unsafe.Add(a, uint32(GR)+uint32(_consts[463])))
	cq = Fn11685(m, GS)
	a = m.M
	if cq == 0 {
		e = 1
		d = b
		f = 1132
		goto a
	}
	qG = 0
	qH = m.G1
	GT = *(*int32)(unsafe.Add(a, uint32(qH)+uint32(_consts[263])))
	GU = *(*int32)(unsafe.Add(a, uint32(qH)+uint32(_consts[469])))
	GV = m.Env.PyDict_SetItem(m, GT, GU, cq)
	a = m.M
	if !(qG <= GV) {
		w = 1132
		x = cq
		y = qG
		goto d
	}
	qI = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < qI {
		goto cm
	}
	qJ = qI + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = qJ
	if qJ != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
cm:
	GW = m.G1
	GX = *(*int32)(unsafe.Add(a, uint32(GW)+uint32(_consts[455])))
	cr = Fn11685(m, GX)
	a = m.M
	if cr == 0 {
		e = 1
		d = b
		f = 1133
		goto a
	}
	qK = 0
	qL = m.G1
	GY = *(*int32)(unsafe.Add(a, uint32(qL)+uint32(_consts[263])))
	GZ = *(*int32)(unsafe.Add(a, uint32(qL)+uint32(_consts[470])))
	G4 = m.Env.PyDict_SetItem(m, GY, GZ, cr)
	a = m.M
	if !(qK <= G4) {
		w = 1133
		x = cr
		y = qK
		goto d
	}
	qM = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < qM {
		goto cn
	}
	qN = qM + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = qN
	if qN != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
cn:
	Ha = m.G1
	Hb = *(*int32)(unsafe.Add(a, uint32(Ha)+uint32(_consts[457])))
	cs = Fn11685(m, Hb)
	a = m.M
	if cs == 0 {
		e = 1
		d = b
		f = 1134
		goto a
	}
	qO = 0
	qP = m.G1
	Hc = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[263])))
	Hd = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[471])))
	He = m.Env.PyDict_SetItem(m, Hc, Hd, cs)
	a = m.M
	if !(qO <= He) {
		w = 1134
		x = cs
		y = qO
		goto d
	}
	qQ = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < qQ {
		goto co
	}
	qR = qQ + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = qR
	if qR != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
co:
	Hf = m.G1
	Hg = *(*int32)(unsafe.Add(a, uint32(Hf)+uint32(_consts[459])))
	ct = Fn11685(m, Hg)
	a = m.M
	if ct == 0 {
		e = 1
		d = b
		f = 1135
		goto a
	}
	qS = 0
	qT = m.G1
	Hh = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[263])))
	Hi = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[472])))
	Hj = m.Env.PyDict_SetItem(m, Hh, Hi, ct)
	a = m.M
	if !(qS <= Hj) {
		w = 1135
		x = ct
		y = qS
		goto d
	}
	qU = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < qU {
		goto cp
	}
	qV = qU + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = qV
	if qV != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
cp:
	Hk = m.G1
	Hl = *(*int32)(unsafe.Add(a, uint32(Hk)+uint32(_consts[307])))
	cu = Fn11685(m, Hl)
	a = m.M
	if cu == 0 {
		e = 1
		d = b
		f = 1136
		goto a
	}
	qW = 0
	qX = m.G1
	Hm = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[263])))
	Hn = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[473])))
	Ho = m.Env.PyDict_SetItem(m, Hm, Hn, cu)
	a = m.M
	if !(qW <= Ho) {
		w = 1136
		x = cu
		y = qW
		goto d
	}
	qY = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < qY {
		goto cq
	}
	qZ = qY + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = qZ
	if qZ != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
cq:
	cv = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn11694(m, cv, b+52, b+56, b+60)
	a = m.M
	U = m.G1
	Hp = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[451])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Hp
	Hq = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[453])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Hq
	Hr = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[461])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Hr
	Hs = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[463])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Hs
	Ht = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[455])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Ht
	Hu = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[457])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Hu
	Hv = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[459])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Hv
	Hw = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Hw
	Hx = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Hx
	d7 = 0
	Hy = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[375])))
	cw = Fn11683(m, Hy, b+64, 9, d7, d7)
	a = m.M
	if cw == d7 {
		gy = d7
		goto E
	}
	an = m.G1
	Hz = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[451])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Hz
	HA = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[453])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = HA
	HB = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[461])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = HB
	HC = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[463])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = HC
	HD = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[455])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = HD
	HE = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[457])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = HE
	HF = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[459])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = HF
	HG = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = HG
	HH = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = HH
	gw = 0
fE:
	q0 = *(*int32)(unsafe.Add(a, uint32(b+64+gw)))
	bR = Fn11684(m, cw, q0)
	a = m.M
	if bR == 0 {
		gy = bR
		goto E
	}
	HI = m.G1
	HJ = *(*int32)(unsafe.Add(a, uint32(HI)+uint32(_consts[263])))
	HK = m.Env.PyDict_SetItem(m, HJ, q0, bR)
	a = m.M
	if HK < 0 {
		gy = bR
		goto E
	}
	q1 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < q1 {
		goto cr
	}
	q2 = q1 + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = q2
	if q2 != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
cr:
	q3 = gw + 4
	if q3 != 36 {
		gw = q3
		goto fE
	}
	q4 = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < q4 {
		goto cs
	}
	q5 = q4 + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = q5
	if q5 != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
cs:
	q6 = 1146
	HL = m.G1
	HM = *(*int32)(unsafe.Add(a, uint32(HL)+uint32(_consts[303])))
	cx = Fn11685(m, HM)
	a = m.M
	if cx == 0 {
		ao = q6
		goto h
	}
	q7 = m.G1
	HN = *(*int32)(unsafe.Add(a, uint32(q7)+uint32(_consts[263])))
	HO = *(*int32)(unsafe.Add(a, uint32(q7)+uint32(_consts[474])))
	HP = m.Env.PyDict_SetItem(m, HN, HO, cx)
	a = m.M
	if HP < 0 {
		K = q6
		L = cx
		goto f
	}
	q8 = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < q8 {
		goto ct
	}
	q9 = q8 + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = q9
	if q9 != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
ct:
	ra = 1147
	HQ = m.G1
	HR = *(*int32)(unsafe.Add(a, uint32(HQ)+uint32(_consts[451])))
	cy = Fn11685(m, HR)
	a = m.M
	if cy == 0 {
		ao = ra
		goto h
	}
	rb = m.G1
	HS = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[263])))
	HT = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[475])))
	HU = m.Env.PyDict_SetItem(m, HS, HT, cy)
	a = m.M
	if HU < 0 {
		K = ra
		L = cy
		goto f
	}
	rc = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < rc {
		goto cu
	}
	rd = rc + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = rd
	if rd != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
cu:
	re = 1148
	HV = m.G1
	HW = *(*int32)(unsafe.Add(a, uint32(HV)+uint32(_consts[453])))
	cz = Fn11685(m, HW)
	a = m.M
	if cz == 0 {
		ao = re
		goto h
	}
	rf = m.G1
	HX = *(*int32)(unsafe.Add(a, uint32(rf)+uint32(_consts[263])))
	HY = *(*int32)(unsafe.Add(a, uint32(rf)+uint32(_consts[476])))
	HZ = m.Env.PyDict_SetItem(m, HX, HY, cz)
	a = m.M
	if HZ < 0 {
		K = re
		L = cz
		goto f
	}
	rg = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < rg {
		goto cv
	}
	rh = rg + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = rh
	if rh != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
cv:
	ri = 1149
	H0 = m.G1
	H1 = *(*int32)(unsafe.Add(a, uint32(H0)+uint32(_consts[461])))
	cA = Fn11685(m, H1)
	a = m.M
	if cA == 0 {
		ao = ri
		goto h
	}
	rj = m.G1
	H2 = *(*int32)(unsafe.Add(a, uint32(rj)+uint32(_consts[263])))
	H3 = *(*int32)(unsafe.Add(a, uint32(rj)+uint32(_consts[477])))
	H4 = m.Env.PyDict_SetItem(m, H2, H3, cA)
	a = m.M
	if H4 < 0 {
		K = ri
		L = cA
		goto f
	}
	rk = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < rk {
		goto cw
	}
	rl = rk + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = rl
	if rl != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
cw:
	rm = 1150
	H5 = m.G1
	H6 = *(*int32)(unsafe.Add(a, uint32(H5)+uint32(_consts[463])))
	cB = Fn11685(m, H6)
	a = m.M
	if cB == 0 {
		ao = rm
		goto h
	}
	rn = m.G1
	H7 = *(*int32)(unsafe.Add(a, uint32(rn)+uint32(_consts[263])))
	H8 = *(*int32)(unsafe.Add(a, uint32(rn)+uint32(_consts[478])))
	H9 = m.Env.PyDict_SetItem(m, H7, H8, cB)
	a = m.M
	if H9 < 0 {
		K = rm
		L = cB
		goto f
	}
	ro = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < ro {
		goto cx
	}
	rp = ro + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = rp
	if rp != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
cx:
	rq = 1151
	Ia = m.G1
	Ib = *(*int32)(unsafe.Add(a, uint32(Ia)+uint32(_consts[455])))
	cC = Fn11685(m, Ib)
	a = m.M
	if cC == 0 {
		ao = rq
		goto h
	}
	rr = m.G1
	Ic = *(*int32)(unsafe.Add(a, uint32(rr)+uint32(_consts[263])))
	Id = *(*int32)(unsafe.Add(a, uint32(rr)+uint32(_consts[479])))
	Ie = m.Env.PyDict_SetItem(m, Ic, Id, cC)
	a = m.M
	if Ie < 0 {
		K = rq
		L = cC
		goto f
	}
	rs = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < rs {
		goto cy
	}
	rt = rs + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = rt
	if rt != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
cy:
	ru = 1152
	If = m.G1
	Ig = *(*int32)(unsafe.Add(a, uint32(If)+uint32(_consts[457])))
	cD = Fn11685(m, Ig)
	a = m.M
	if cD == 0 {
		ao = ru
		goto h
	}
	rv = m.G1
	Ih = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[263])))
	Ii = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[480])))
	Ij = m.Env.PyDict_SetItem(m, Ih, Ii, cD)
	a = m.M
	if Ij < 0 {
		K = ru
		L = cD
		goto f
	}
	rw = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < rw {
		goto cz
	}
	rx = rw + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = rx
	if rx != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
cz:
	ry = 1153
	Ik = m.G1
	Il = *(*int32)(unsafe.Add(a, uint32(Ik)+uint32(_consts[459])))
	cE = Fn11685(m, Il)
	a = m.M
	if cE == 0 {
		ao = ry
		goto h
	}
	rz = m.G1
	Im = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[263])))
	In = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[481])))
	Io = m.Env.PyDict_SetItem(m, Im, In, cE)
	a = m.M
	if Io < 0 {
		K = ry
		L = cE
		goto f
	}
	rA = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < rA {
		goto cA
	}
	rB = rA + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = rB
	if rB != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
cA:
	rC = 1154
	Ip = m.G1
	Iq = *(*int32)(unsafe.Add(a, uint32(Ip)+uint32(_consts[307])))
	cF = Fn11685(m, Iq)
	a = m.M
	if cF == 0 {
		ao = rC
		goto h
	}
	rD = m.G1
	Ir = *(*int32)(unsafe.Add(a, uint32(rD)+uint32(_consts[263])))
	Is = *(*int32)(unsafe.Add(a, uint32(rD)+uint32(_consts[482])))
	It = m.Env.PyDict_SetItem(m, Ir, Is, cF)
	a = m.M
	if It < 0 {
		K = rC
		L = cF
		goto f
	}
	rE = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < rE {
		goto cB
	}
	rF = rE + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = rF
	if rF != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
cB:
	Iu = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn11661(m, Iu)
	a = m.M
	gx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gx
	Iv = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn11661(m, Iv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gx
	Iw = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11661(m, Iw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gx
fF:
	cG = m.Env.PyDict_New(m)
	a = m.M
	if cG == 0 {
		goto e
	}
	rJ = 0
	rK = m.G1
	ID = *(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[263])))
	IE = *(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[483])))
	IF = m.Env.PyDict_SetItem(m, ID, IE, cG)
	a = m.M
	if rJ <= IF {
		goto fG
	}
	w = 1
	x = cG
	y = rJ
	goto d
f:
	IG = *(*int32)(unsafe.Add(a, uint32(b)+52))
	IH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	II = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11696(m, cv, IG, IH, II)
	a = m.M
	eS = 0
	eT = K
	eU = L
	eV = eS
	eW = eS
	eX = eS
	eY = eS
	goto P
h:
	K = ao
	L = 0
	goto f
E:
	Fn11661(m, cw)
	a = m.M
	Fn11661(m, gy)
	a = m.M
	Ix = m.G3
	Iy = *(*int32)(unsafe.Add(a, uint32(Ix)))
	Iz = Fn11695(m, cv, Iy)
	a = m.M
	if Iz == 0 {
		K = 1139
		L = d7
		goto f
	}
	eR = *(*int32)(unsafe.Add(a, uint32(cv)+88))
	rG = 0
	*(*int32)(unsafe.Add(a, uint32(cv)+88)) = rG
	if eR == rG {
		goto F
	}
	rH = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < rH {
		goto F
	}
	rI = rH + -1
	*(*int32)(unsafe.Add(a, uint32(eR))) = rI
	if rI != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, eR)
	a = m.M
F:
	IA = *(*int32)(unsafe.Add(a, uint32(b)+52))
	IB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	IC = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11696(m, cv, IA, IB, IC)
	a = m.M
	goto fF
fG:
	rL = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < rL {
		ap = b
		goto i
	}
	rM = rL + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = rM
	if rM != 0 {
		ap = b
		goto i
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
	ap = b
	goto i
cF:
	IQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if IQ != 0 {
		ap = d
		goto i
	}
	IR = m.G1
	IS = m.G3
	IT = *(*int32)(unsafe.Add(a, uint32(IS)))
	m.Env.PyErr_SetString(m, IT, IR+25947)
	a = m.M
	ap = d
	goto i
cH:
	sq = 0
	goto cI
}
func Fn11922(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, g8, b, c, g9, ha, bo, cq, hb, hc, hd, cr, he, cs, hf, hg int32
	var ct, cu, cv, hh, bp, hi, an, cw, cx, hj, hk, hl, cy, bq, cz, cA int32
	var hm, br, hn, ao, cB, cC, ho, hp, hq, cD, bs, bt, hr, cE, cF, bu int32
	var bv, bw, bx, cG, hs, ht, by, bz, cH, hu, bA, cI, cJ, cK, cL, cM int32
	var cN, cO, E, hv, cP, hw, cQ, hx, hy, i, aE, cR, cS, hz, hA, aF int32
	var aG, cT, cU, cV, cW, T, ap, cX, cY, hB, cZ, F, c0, c1, aH, c2 int32
	var c3, c4, hC, c5, c6, G, hD, c7, c8, c9, y, da, hE, db, dc, H int32
	var dd, de, df, aI, hF, I, dg, hG, aJ, aK, dh, di, dj, dk, aq, U int32
	var dl, dm, bB, V, dn, do, dp, dq, dr, ds, dt, du, dv, hH, aL, dw int32
	var dx, bC, bD, aM, dy, W, bE, dz, dA, hI, bF, J, hJ, dB, bG, dC int32
	var bH, dD, hK, aN, aO, aP, hL, dE, hM, dF, X, Y, ar, Z, aQ, dG int32
	var hN, hO, hP, bI, as, dH, dI, bJ, dJ, dK, dL, dM, dN, dO, hQ, dP int32
	var aR, dQ, dR, hR, bK, bL, aa, n, ab, dS, aS, dT, dU, dV, dW, dX int32
	var dY, dZ, bM, d0, hS, d1, hT, d2, hU, hV, d3, hW, hX, j, at, z int32
	var o, A, hY, hZ, h0, h1, h2, bN, d4, d5, h3, h4, h5, h6, bO, ac int32
	var p, q, d6, aT, d7, d8, d9, ea, au, aU, eb, ec, aV, ed, ee, ef int32
	var aW, eg, eh, ei, aX, ej, ek, el, aY, em, en, eo, ep, eq, er, es int32
	var h7, et, h8, eu, h9, ia, ib, ev, ic, id, ie, ig, K, ew, ex, bP int32
	var ey, ez, eA, eB, eC, ih, aZ, eD, eE, bQ, bR, eF, eG, eH, ii, ij int32
	var ik, eI, il, im, in, io, L, eJ, eK, bS, eL, eM, eN, eO, eP, ip int32
	var a0, eQ, eR, bT, bU, a1, eS, av, iq, ir, N, bV, bW, eT, eU, is int32
	var it, B, iu, iv, a2, a3, eV, eW, eX, eY, aw, ad, eZ, e0, iw, e1 int32
	var bX, e2, e3, e4, e5, e6, bY, e7, e8, O, e9, bZ, ix, iy, k, fa int32
	var fb, fc, fd, iz, iA, iB, iC, fe, ff, fg, fh, fi, b0, a4, fj, a5 int32
	var iD, iE, b1, iF, fk, iG, iH, r, fl, iI, iJ, a6, b2, fm, fn, fo int32
	var fp, ax, fq, b3, fr, iK, fs, ae, ft, fu, b4, fv, fw, fx, fy, b5 int32
	var fz, fA, iL, b6, P, iM, fB, b7, fC, b8, fD, iN, b9, s, t, Q int32
	var fE, fF, iO, iP, fG, fH, fI, fJ, a7, fK, fL, fM, fN, fO, fP, C int32
	var ca, fQ, af, fR, ag, fS, u, g, fT, iQ, cb, iR, ay, fU, fV, iS int32
	var iT, iU, fW, v, iV, fX, iW, fY, iX, iY, h, fZ, f0, iZ, i0, i1 int32
	var i2, f1, i3, f2, cc, f3, cd, ce, f4, f5, cf, f6, i4, az, f7, cg int32
	var ch, f8, i5, f9, ci, ah, i6, i7, i8, a8, cj, ga, ck, gb, i9, gc int32
	var cl, gd, ja, ge, aA, cm, jb, a9, gf, gg, gh, jc, jd, ba, gi, gj int32
	var gk, gl, gm, gn, bb, gp, bc, gq, ai, je, jf, aj, gr, w, jg, gs int32
	var gt, cn, gu, aB, gv, co, gw, aC, aD, gx, cp, gy, gz, gA, gB, bd int32
	var gC, gD, gE, gF, gG, gH, ak, be, bf, jh, ji, bg, gI, gJ, gK, gL int32
	var gM, gN, bh, D, R, S, gO, bi, gP, gQ, gR, gS, gT, gU, d, e int32
	var f, bj, gV, gW, al, x, am, bk, gX, gY, bl, gZ, g0, g1, g2, bm int32
	var g3, g4, jj, g5, jk, g6 int32
	var g7, bn int64
	_, _ = jd, ji
	l = 0
	g8 = m.G0
	b = g8 - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	g9 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch g9 {
	case 0:
		goto a3
	case 1:
		goto a4
	case 2:
		goto a5
	case 3:
		goto a6
	case 4:
		goto a7
	case 5:
		goto a8
	case 6:
		goto a9
	default:
		g6 = l
	}
ba:
	m.G0 = b + 48
	return g6
c:
	jk = *(*int32)(unsafe.Add(a, uint32(b)+44))
	g6 = jk
	goto ba
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn11712(m, l0)
	a = m.M
	goto c
d:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bk == 0 {
		goto m
	}
	gX = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gX {
		goto m
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gY
	if gY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
m:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bl == 0 {
		goto n
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gZ {
		goto n
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = g0
	if g0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
n:
	if x == 0 {
		goto o
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < g1 {
		goto o
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = g2
	if g2 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
o:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bm == 0 {
		goto p
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < g3 {
		goto p
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = g4
	if g4 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
p:
	jj = *(*int32)(unsafe.Add(a, uint32(al)+88))
	if jj == 0 {
		goto b
	}
	g5 = m.G1
	Fn11914(m)
	a = m.M
	Fn11698(m, g5+34951, am, g5+1643)
	a = m.M
	goto b
a:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bj == 0 {
		al = d
		x = e
		am = f
		goto d
	}
	gV = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gV {
		al = d
		x = e
		am = f
		goto d
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gW
	if gW != 0 {
		al = d
		x = e
		am = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	al = d
	x = e
	am = f
	goto d
ad:
	iL = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	b6 = iL
bb:
	P = *(*int32)(unsafe.Add(a, uint32(b6)))
	if P == 0 {
		goto bc
	}
	iM = m.G5
	if P != iM {
		goto bd
	}
bc:
	fB = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	if fB != 0 {
		b6 = fB
		goto bb
	}
	b7 = 0
	b9 = b7
	s = b7
	t = b7
be:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q
	fE = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fE {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = fE + 1
bf:
	fF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fF
	iO = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[484])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q
	fG = m.Env.PyObject_VectorcallMethod(m, iP, b+4, int32(-2147483647), fF)
	a = m.M
	fH = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fH {
		goto ae
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fI
	if fI != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ae:
	if fG == 0 {
		goto bg
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	a7 = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fG
	if a7 == 0 {
		goto q
	}
	fK = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fK {
		goto q
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fL
	if fL != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
q:
	if s == 0 {
		goto r
	}
	fM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fM {
		goto r
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fN
	if fN != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	if t == 0 {
		goto b
	}
	fO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fO {
		goto b
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fP
	if fP != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto b
af:
	iu = *(*int32)(unsafe.Add(a, uint32(B)+4))
	iv = m.G43
	if iu == iv {
		goto bh
	}
	aw = B
	ad = 0
	eZ = b + 8
	e0 = -2147483647
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad
	iw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iw
	e1 = 0
	bX = Fn11686(m, aw, eZ, e0, e1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bX
	if ad == e1 {
		goto s
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < e2 {
		goto s
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = e3
	if e3 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
s:
	e4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < e5 {
		goto ag
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = e6
	if e6 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	if bX != 0 {
		goto bj
	}
	d = l1
	e = e4
	f = 483
	goto a
bk:
	is = m.G4
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	m.Env.PyErr_SetObject(m, it, c6)
	a = m.M
	d = l1
	e = aH
	f = aE
	goto a
f:
	bV = 0
	bW = 494
	eT = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eT {
		d = l1
		e = bV
		f = bW
		goto a
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eU
	if eU != 0 {
		d = l1
		e = bV
		f = bW
		goto a
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	d = l1
	e = bV
	f = bW
	goto a
bl:
	iq = m.G4
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	m.Env.PyErr_SetObject(m, ir, dc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	N = y
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = av
	goto b
ah:
	if 1073741823 < bU {
		av = a1
		goto g
	}
	eS = bU + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = eS
	if eS != 0 {
		av = a1
		goto g
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
	av = a1
	goto g
t:
	eJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eJ {
		goto ai
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eK
	if eK != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ai:
	bS = 0
	eL = 494
	if L == bS {
		d = l1
		e = bS
		f = eL
		goto a
	}
	eM = Fn11913(m, l0, L, b+44)
	a = m.M
	eN = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eN {
		goto aj
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eO
	if eO != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aj:
	if eM == 1 {
		goto bm
	}
	if eM != 0 {
		d = l1
		e = bS
		f = eL
		goto a
	}
	eP = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	ip = *(*int32)(unsafe.Add(a, uint32(eP)))
	bT = eP
	bU = ip
	a1 = bM
	goto ah
bn:
	ij = m.G1
	ik = m.Env.Py_EnterRecursiveCall(m, ij+19140)
	a = m.M
	if ik != 0 {
		goto ak
	}
	eI = m.T0[d2].(func(*base.Module, int32, int32, int32) int32)(m, n, d1, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eI != 0 {
		L = eI
		goto t
	}
	il = m.Env.PyErr_Occurred(m)
	a = m.M
	if il != 0 {
		goto ak
	}
	im = m.G1
	in = m.G12
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	m.Env.PyErr_SetString(m, io, im+55227)
	a = m.M
ak:
	L = 0
	goto t
h:
	eG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < eH {
		goto b
	}
	ii = m.G5
	*(*int32)(unsafe.Add(a, uint32(ii))) = eH + 1
	goto b
al:
	if 1073741823 < bR {
		goto h
	}
	eF = bR + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = eF
	if eF != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
	goto h
bo:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aV == 0 {
		goto u
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ed {
		goto u
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = ee
	if ee != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
u:
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ef
	aW = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aW == ef {
		goto v
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eg {
		goto v
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eh
	if eh != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
v:
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ei
	aX = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aX == ei {
		goto w
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ej {
		goto w
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = ek
	if ek != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
w:
	el = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aY = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(el))) = at
	em = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = em
	if aY == em {
		goto x
	}
	en = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < en {
		goto x
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = eo
	if eo != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
x:
	if z == 0 {
		goto y
	}
	ep = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ep {
		goto y
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eq
	if eq != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
y:
	if A == 0 {
		goto z
	}
	er = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < er {
		goto z
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = es
	if es != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
z:
	if o == 0 {
		goto h
	}
	h7 = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[485])))
	h8 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(h8)+64))
	if eu != 0 {
		goto bp
	}
	h9 = m.Env.PyObject_Call(m, o, et, int32(0))
	a = m.M
	K = h9
am:
	ew = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ew {
		goto an
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ex
	if ex != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
an:
	bP = 0
	ey = 494
	if K == bP {
		d = l1
		e = bP
		f = ey
		goto a
	}
	ez = Fn11913(m, l0, K, b+44)
	a = m.M
	eA = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eA {
		goto ao
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eB
	if eB != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ao:
	if ez == 1 {
		goto bq
	}
	if ez != 0 {
		d = l1
		e = bP
		f = ey
		goto a
	}
	eC = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	ih = *(*int32)(unsafe.Add(a, uint32(eC)))
	bQ = eC
	bR = ih
	goto al
e:
	d6 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aT = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = ac
	if aT == 0 {
		goto A
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < d7 {
		goto A
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = d8
	if d8 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
A:
	if p == 0 {
		goto B
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d9 {
		goto B
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ea
	if ea != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
B:
	au = 0
	aU = 494
	if q == au {
		d = l1
		e = au
		f = aU
		goto a
	}
	eb = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eb {
		d = l1
		e = au
		f = aU
		goto a
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ec
	if ec != 0 {
		d = l1
		e = au
		f = aU
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	d = l1
	e = au
	f = aU
	goto a
C:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	hY = m.G31
	if j == hY {
		goto ap
	}
	hZ = m.G30
	if j == hZ {
		goto ap
	}
	h0 = m.G5
	if j != h0 {
		goto br
	}
ap:
	h1 = m.G31
	bN = base.B2i32(j == h1)
bs:
	d4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < d4 {
		goto aq
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = d5
	if d5 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aq:
	if bN < 0 {
		ac = at
		p = z
		q = A
		goto e
	}
	if bN != 0 {
		goto bo
	}
	h3 = m.Env.PyThreadState_Get(m)
	a = m.M
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	h6 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn11708(m, h3, h4, h5, h6)
	a = m.M
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bO
	ac = at
	p = z
	q = A
	goto e
bt:
	hV = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = hV
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = d3
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = X
	hW = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = hW
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = d3
	hX = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = hX
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	goto c
D:
	dS = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aS = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = bL
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dT
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bK
	if aS == dT {
		goto E
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dU {
		goto E
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = dV
	if dV != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
E:
	if aa == 0 {
		goto F
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dW {
		goto F
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dX
	if dX != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
F:
	if ab == 0 {
		goto G
	}
	dY = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dY {
		goto G
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dZ
	if dZ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
G:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+44))
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d0
	if n == d0 {
		av = bM
		goto g
	}
	hS = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[485])))
	hT = *(*int32)(unsafe.Add(a, uint32(n)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(hT)+64))
	if d2 != 0 {
		goto bn
	}
	hU = m.Env.PyObject_Call(m, n, d1, int32(0))
	a = m.M
	L = hU
	goto t
bu:
	hR = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bK = hR
	bL = aN
	aa = aO
	n = W
	ab = aP
	goto D
bv:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aP
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = W
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aO
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aN
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aR == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dQ = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dQ {
		goto H
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = dR
	if dR != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	goto c
ar:
	aQ = 0
	Fn11661(m, aQ)
	a = m.M
	Fn11661(m, aQ)
	a = m.M
	Fn11661(m, dF)
	a = m.M
	Fn11661(m, aQ)
	a = m.M
	dG = m.G1
	Fn11698(m, dG+34856, 495, dG+1643)
	a = m.M
	Fn11877(m, l1, b+40, b+28, b+32)
	a = m.M
	hN = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hN
	hO = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = hP
	bI = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bI
	if bI == aQ {
		ac = X
		p = Y
		q = Z
		goto e
	}
	as = Fn11734(m, ar, bI, 0)
	a = m.M
	dH = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dH {
		goto as
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dI
	if dI != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
as:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	dJ = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < dJ {
		goto at
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = dK
	if dK != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
at:
	dL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dL
	if as == dL {
		ac = X
		p = Y
		q = Z
		goto e
	}
	dM = Fn11913(m, l0, as, b+44)
	a = m.M
	dN = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dN {
		goto au
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dO
	if dO != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
au:
	if dM == 1 {
		goto bt
	}
	if dM != 0 {
		ac = X
		p = Y
		q = Z
		goto e
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dP
	j = hQ
	at = X
	z = Y
	o = dP
	A = Z
	goto C
l:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	bE = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dz = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dz {
		goto av
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = dA
	if dA != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	hI = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bF = hI
bw:
	J = *(*int32)(unsafe.Add(a, uint32(bF)))
	if J == 0 {
		goto bx
	}
	hJ = m.G5
	if J != hJ {
		goto by
	}
bx:
	dB = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	if dB != 0 {
		bF = dB
		goto bw
	}
	bG = 0
	aN = bG
	aO = bG
	aP = bG
bz:
	hL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dE = Fn11913(m, l0, hL, b+44)
	a = m.M
	if dE == 1 {
		goto bv
	}
	if dE == 0 {
		goto bu
	}
	hM = *(*int32)(unsafe.Add(a, uint32(b)+36))
	dF = hM
	X = aN
	Y = aO
	ar = W
	Z = aP
	goto ar
aw:
	if 1073741823 < bD {
		W = aM
		goto l
	}
	dy = bD + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = dy
	if dy != 0 {
		W = aM
		goto l
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
	W = aM
	goto l
ax:
	hv = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[418])))
	hw = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(hw)+72))
	if cQ == 0 {
		goto bA
	}
	hx = m.T0[cQ].(func(*base.Module, int32, int32) int32)(m, E, cP)
	a = m.M
	i = hx
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	aE = 494
	if i != 0 {
		goto bC
	}
	d = l1
	e = 0
	f = aE
	goto a
ay:
	d = l1
	e = 0
	f = 494
	goto a
a9:
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	cL = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cM
	if l2 != 0 {
		goto bD
	}
	d = l1
	e = cM
	f = 494
	goto a
a8:
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	if l2 == 0 {
		goto ay
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < cJ {
		goto h
	}
	cK = cJ + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = cK
	bQ = l2
	bR = cK
	goto al
a7:
	hs = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ht = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bn = 0
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = bn
	by = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = bn
	cH = *(*int32)(unsafe.Add(a, uint32(c)+36))
	hu = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = bn
	bA = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ht
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hs
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = hu
	if l2 == 0 {
		ac = bz
		p = by
		q = bA
		goto e
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < cI {
		j = l2
		at = bz
		z = by
		o = cH
		A = bA
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = cI + 1
	j = l2
	at = bz
	z = by
	o = cH
	A = bA
	goto C
a6:
	bu = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+20))
	g7 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = g7
	bw = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = g7
	if l2 != 0 {
		goto bE
	}
	dF = 0
	X = bv
	Y = bu
	ar = bx
	Z = bw
	goto ar
a5:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+24))
	hr = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hr
	if l2 == 0 {
		N = bt
		goto f
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < cE {
		W = bt
		goto l
	}
	cF = cE + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = cF
	bC = l2
	bD = cF
	aM = bt
	goto aw
az:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cz
	cA = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[263])))
	br = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[299])))
	hn = *(*int32)(unsafe.Add(a, uint32(br)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, hm, br, hn)
	a = m.M
	if ao == cz {
		goto bF
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cB {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = cB + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ao
	E = ao
	goto ax
a4:
	if l2 != 0 {
		goto ad
	}
	d = l1
	e = 0
	f = 488
	goto a
a3:
	ha = m.G5
	if l2 == ha {
		goto bH
	}
	bo = 0
	cq = 449
	if l2 == bo {
		d = l1
		e = bo
		f = cq
		goto a
	}
	hb = m.G1
	hc = m.G10
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	m.Env.PyErr_SetString(m, hd, hb+77816)
	a = m.M
	d = l1
	e = bo
	f = cq
	goto a
bH:
	cr = *(*int32)(unsafe.Add(a, uint32(c)+16))
	he = m.G5
	if cr == he {
		goto az
	}
	cs = 0
	hf = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[269])))
	ct = Fn11923(m, cr, hg)
	a = m.M
	if !(cs <= ct) {
		d = l1
		e = cs
		f = 482
		goto a
	}
	if ct == 0 {
		goto az
	}
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cu
	cv = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[263])))
	bp = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[426])))
	hi = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, hh, bp, hi)
	a = m.M
	if an == cu {
		goto bI
	}
	cw = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cw {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = cw + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an
	B = an
	goto af
bI:
	cx = m.Env.PyErr_Occurred(m)
	a = m.M
	if cx == 0 {
		goto aA
	}
	hj = m.G11
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	hl = m.Env.PyErr_GivenExceptionMatches(m, cx, hk)
	a = m.M
	if hl != 0 {
		goto bK
	}
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cy
	d = l1
	e = cy
	f = 483
	goto a
aA:
	bq = Fn11701(m, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bq
	if bq != 0 {
		B = bq
		goto af
	}
	d = l1
	e = 0
	f = 483
	goto a
bK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aA
bF:
	cC = m.Env.PyErr_Occurred(m)
	a = m.M
	if cC == 0 {
		goto aB
	}
	ho = m.G11
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = m.Env.PyErr_GivenExceptionMatches(m, cC, hp)
	a = m.M
	if hq != 0 {
		goto bL
	}
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cD
	d = l1
	e = cD
	f = 494
	goto a
aB:
	bs = Fn11701(m, br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bs
	if bs != 0 {
		E = bs
		goto ax
	}
	goto ay
bL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aB
bE:
	cG = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < cG {
		bK = l2
		bL = bv
		aa = bu
		n = bx
		ab = bw
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = cG + 1
	bK = l2
	bL = bv
	aa = bu
	n = bx
	ab = bw
	goto D
bD:
	cN = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < cN {
		av = cL
		goto g
	}
	cO = cN + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = cO
	bT = l2
	bU = cO
	a1 = cL
	goto ah
bA:
	hy = m.Env.PyObject_GetAttr(m, E, cP)
	a = m.M
	i = hy
	goto bB
bC:
	cR = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cR {
		goto aC
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cS
	if cS != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	hz = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hA = m.G43
	if hz == hA {
		goto bM
	}
	T = 0
	ap = i
	cX = b + 8
	cY = -2147483647
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	hB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hB
	cZ = 0
	F = Fn11686(m, ap, cX, cY, cZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = F
	if T == cZ {
		goto I
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c0 {
		goto I
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = c1
	if c1 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
I:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aH
	c2 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c2 {
		goto aD
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c3
	if c3 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aD:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c4
	if F == c4 {
		d = l1
		e = aH
		f = aE
		goto a
	}
	hC = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[486])))
	G = m.Env.X_PyType_Lookup(m, c5, c6)
	a = m.M
	if G == 0 {
		goto bk
	}
	hD = *(*int32)(unsafe.Add(a, uint32(G)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(hD)+136))
	if c7 != 0 {
		goto bO
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < c8 {
		y = G
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = c8 + 1
	y = G
aE:
	da = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = da
	hE = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(F)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[487])))
	H = m.Env.X_PyType_Lookup(m, db, dc)
	a = m.M
	if H == da {
		goto bl
	}
	dd = *(*int32)(unsafe.Add(a, uint32(H)+4))
	de = *(*int32)(unsafe.Add(a, uint32(dd)+136))
	if de != 0 {
		goto bP
	}
	df = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < df {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = df + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H
	I = H
	dg = dd
bR:
	hG = m.G43
	if dg == hG {
		goto bS
	}
	aq = I
	U = 0
	dl = b + 8
	dm = -2147483648
bT:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U
	V = Fn11686(m, aq, dl, dm, bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = V
	if U == bB {
		goto J
	}
	dn = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dn {
		goto J
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = do
	if do != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	dp = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dp {
		goto aF
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dq
	if dq != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aF:
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dr
	if V == dr {
		N = y
		goto f
	}
	ds = Fn11913(m, l0, V, b+44)
	a = m.M
	dt = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dt {
		goto aG
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = du
	if du != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	if ds == 1 {
		goto bU
	}
	if ds != 0 {
		N = y
		goto f
	}
	dv = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	hH = *(*int32)(unsafe.Add(a, uint32(dv)))
	bC = dv
	bD = hH
	aM = y
	goto aw
bM:
	aF = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cT {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cT + 1
bV:
	cU = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cU {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = cU + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aG
	cV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cV {
		goto aH
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cW
	if cW != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aH:
	T = aF
	ap = aG
	cX = b + 4
	cY = 2
	goto bN
bO:
	c9 = m.T0[c7].(func(*base.Module, int32, int32, int32) int32)(m, G, F, c5)
	a = m.M
	if c9 == 0 {
		d = l1
		e = aH
		f = aE
		goto a
	}
	y = c9
	goto aE
bP:
	aI = m.T0[de].(func(*base.Module, int32, int32, int32) int32)(m, H, F, db)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aI
	if aI == 0 {
		N = y
		goto f
	}
	hF = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	I = aI
	dg = hF
	goto bR
bS:
	aJ = *(*int32)(unsafe.Add(a, uint32(I)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(I)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dh {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dh + 1
bX:
	di = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < di {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = di + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aK
	dj = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dj {
		goto aI
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dk
	if dk != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aI:
	aq = aK
	U = aJ
	dl = b + 4
	dm = 1
	goto bT
bU:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = F
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aL == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dw = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dw {
		goto K
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dx
	if dx != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto c
by:
	dC = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dC {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = dC + 1
bZ:
	bH = *(*int32)(unsafe.Add(a, uint32(J)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < dD {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = dD + 1
b0:
	hK = m.Env.PyException_GetTraceback(m, J)
	a = m.M
	aN = J
	aO = bH
	aP = hK
	goto bz
br:
	h2 = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	bN = h2
	goto bs
bp:
	ia = m.G1
	ib = m.Env.Py_EnterRecursiveCall(m, ia+19140)
	a = m.M
	if ib != 0 {
		goto aJ
	}
	ev = m.T0[eu].(func(*base.Module, int32, int32, int32) int32)(m, o, et, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ev != 0 {
		K = ev
		goto am
	}
	ic = m.Env.PyErr_Occurred(m)
	a = m.M
	if ic != 0 {
		goto aJ
	}
	id = m.G1
	ie = m.G12
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	m.Env.PyErr_SetString(m, ig, id+55227)
	a = m.M
aJ:
	K = 0
	goto am
bq:
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aZ == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	eD = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eD {
		goto L
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eE
	if eE != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	goto c
bm:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bM
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if a0 == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	eQ = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eQ {
		goto M
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = eR
	if eR != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 6
	goto c
bh:
	a2 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	eV = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < eV {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = eV + 1
b1:
	eW = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < eW {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = eW + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a3
	eX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eX {
		goto aK
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eY
	if eY != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aK:
	aw = a3
	ad = a2
	eZ = b + 4
	e0 = 2
	goto bi
bj:
	bY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bX
	e7 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < e7 {
		goto aL
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = e8
	if e8 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
aL:
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O
	e9 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < e9 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = e9 + 1
b3:
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bZ
	ix = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[488])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	k = m.Env.PyObject_VectorcallMethod(m, iy, b+4, int32(-2147483647), bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	fa = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fa {
		goto aM
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fb
	if fb != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aM:
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fc
	fd = 485
	if k == fc {
		d = l1
		e = bZ
		f = fd
		goto a
	}
	iz = m.G31
	if k == iz {
		goto aN
	}
	iA = m.G30
	if k == iA {
		goto aN
	}
	iB = m.G5
	if k != iB {
		goto b4
	}
aN:
	iC = m.G31
	fg = base.B2i32(k == iC)
b5:
	fh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fh {
		goto aO
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fi
	if fi != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aO:
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b0
	if fg == b0 {
		goto b6
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fj = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fj {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = fj + 1
b7:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a4
	iD = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[484])))
	b1 = m.Env.PyObject_VectorcallMethod(m, iE, b+4, int32(-2147483647), a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b1
	Fn11661(m, a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a5
	if b1 != 0 {
		goto b8
	}
	al = l1
	x = a5
	am = 486
	goto d
b4:
	fe = 0
	ff = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if ff < fe {
		d = l1
		e = fe
		f = fd
		goto a
	}
	fg = ff
	goto b5
b6:
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fk
	iG = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[391])))
	r = Fn11685(m, iH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	fl = 488
	if r == fk {
		d = l1
		e = b0
		f = fl
		goto a
	}
	iI = *(*int32)(unsafe.Add(a, uint32(r)+4))
	iJ = m.G43
	if iI == iJ {
		goto b9
	}
	ax = r
	fq = b + 8
	b3 = 0
	fr = -2147483647
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b3
	iK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iK
	fs = 0
	ae = Fn11686(m, ax, fq, fr, fs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ae
	Fn11661(m, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ft {
		goto aP
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fu
	if fu != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aP:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b4
	if ae == b4 {
		d = l1
		e = b4
		f = fl
		goto a
	}
	fv = Fn11913(m, l0, ae, b+44)
	a = m.M
	fw = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fw {
		goto aQ
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fx
	if fx != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aQ:
	fy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fy
	if fv == 1 {
		goto cb
	}
	if fv == 0 {
		goto cc
	}
	al = l1
	x = fy
	am = 488
	goto d
b8:
	iF = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b1
	Fn11661(m, iF)
	a = m.M
	goto b
b9:
	a6 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	fm = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < fm {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = fm + 1
cd:
	fn = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fn {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = fn + 1
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a6
	fo = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fo {
		goto aR
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fp
	if fp != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aR:
	ax = a6
	fq = b + 4
	b3 = b2
	fr = 2
	goto ca
cc:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	fz = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < fz {
		goto aS
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = fA
	if fA != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	goto ad
cb:
	Fn11722(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto c
bd:
	fC = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fC {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = fC + 1
cf:
	b8 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	fD = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < fD {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = fD + 1
cg:
	iN = m.Env.PyException_GetTraceback(m, P)
	a = m.M
	b9 = P
	s = b8
	t = iN
	goto be
bg:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C
	if C != 0 {
		goto ch
	}
	fQ = 0
	u = fQ
	g = fQ
N:
	fT = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[263])))
	cb = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[296])))
	iR = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, iQ, cb, iR)
	a = m.M
	if ay == 0 {
		goto ci
	}
	fU = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fU {
		v = ay
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = fU + 1
	v = ay
aT:
	iV = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[489])))
	iW = *(*int32)(unsafe.Add(a, uint32(v)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(iW)+72))
	if fY == 0 {
		goto cj
	}
	iX = m.T0[fY].(func(*base.Module, int32, int32) int32)(m, v, fX)
	a = m.M
	h = iX
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h != 0 {
		goto cl
	}
	D = l1
	R = v
	S = 491
O:
	gO = *(*int32)(unsafe.Add(a, uint32(D)+92))
	bi = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = b9
	if bi == 0 {
		goto P
	}
	gP = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < gP {
		goto P
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = gQ
	if gQ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
P:
	if s == 0 {
		goto Q
	}
	gR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gR {
		goto Q
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gS
	if gS != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Q:
	if t == 0 {
		d = D
		e = R
		f = S
		goto a
	}
	gT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gT {
		d = D
		e = R
		f = S
		goto a
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gU
	if gU != 0 {
		d = D
		e = R
		f = S
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	d = D
	e = R
	f = S
	goto a
ch:
	af = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = af
	fR = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fR {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = fR + 1
cm:
	ag = *(*int32)(unsafe.Add(a, uint32(C)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ag
	if ag == 0 {
		u = 0
		g = af
		goto N
	}
	fS = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fS {
		u = ag
		g = af
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = fS + 1
	u = ag
	g = af
	goto N
aU:
	D = l1
	R = 0
	S = 491
	goto O
ci:
	fV = m.Env.PyErr_Occurred(m)
	a = m.M
	if fV == 0 {
		goto cn
	}
	iS = m.G11
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	iU = m.Env.PyErr_GivenExceptionMatches(m, fV, iT)
	a = m.M
	if iU == 0 {
		goto aU
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cn:
	fW = Fn11701(m, cb)
	a = m.M
	if fW == 0 {
		goto aU
	}
	v = fW
	goto aT
cj:
	iY = m.Env.PyObject_GetAttr(m, v, fX)
	a = m.M
	h = iY
	goto ck
cl:
	fZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fZ {
		goto aV
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = f0
	if f0 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aV:
	if g == h {
		a9 = 1
		goto R
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)+84))
	if -1 < i0 {
		goto S
	}
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if i1&64 == 0 {
		goto S
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	f1 = *(*int32)(unsafe.Add(a, uint32(i2)+84))
	if -1 < f1 {
		goto aW
	}
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if i3&64 == 0 {
		goto aW
	}
	f2 = 1
	if g == h {
		az = f2
		goto i
	}
	cc = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if cc == 0 {
		goto co
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(cc)+8))
	if 1 <= f3 {
		goto cp
	}
	f7 = 0
cq:
	a9 = f7
R:
	gf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gf {
		goto aX
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gg
	if gg != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aX:
	gh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = gh
	if C == gh {
		goto aY
	}
	jc = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if jc == u {
		goto aY
	}
	jd = m.Env.PyException_SetTraceback(m, C, u)
	a = m.M
aY:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = C
	if ba == 0 {
		goto T
	}
	gi = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gi {
		goto T
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = gj
	if gj != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
T:
	if g == 0 {
		goto U
	}
	gk = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gk {
		goto U
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gl
	if gl != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
U:
	if u == 0 {
		goto V
	}
	gm = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gm {
		goto V
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gn
	if gn != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
V:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bb
	if a9 != 0 {
		goto cr
	}
	D = l1
	R = bb
	S = 490
	goto O
S:
	jb = m.Env.PyErr_GivenExceptionMatches(m, g, h)
	a = m.M
	a9 = jb
	goto R
aW:
	if f1&67108864 == 0 {
		goto S
	}
	cg = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 1 <= cg {
		goto cs
	}
	cm = 0
aZ:
	a9 = cm
	goto R
i:
	f7 = az
	goto cq
co:
	cf = g
ct:
	if cf == 0 {
		goto cu
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(cf)+128))
	if f6 != h {
		cf = f6
		goto ct
	}
	az = f2
	goto i
cp:
	cd = cc + 16
	ce = f3 + -1
cv:
	f4 = *(*int32)(unsafe.Add(a, uint32(cd)))
	f5 = base.B2i32(f4 == h)
	if f4 == h {
		az = f5
		goto i
	}
	if ce != 0 {
		cd = cd + 4
		ce = ce + -1
		goto cv
	}
	az = f5
	goto i
cu:
	i4 = m.G14
	az = base.B2i32(h == i4)
	goto i
cs:
	ch = h + 16
	f8 = cg
cw:
	i5 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if g == i5 {
		goto cx
	}
	f9 = f8 + -1
	if f9 != 0 {
		ch = ch + 4
		f8 = f9
		goto cw
	}
	ci = 0
cy:
	ah = *(*int32)(unsafe.Add(a, uint32(h+16+ci<<2)))
	i6 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+84))
	if -1 < i7 {
		goto j
	}
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+87)))
	if i8&64 == 0 {
		goto j
	}
	a8 = 1
	if g == ah {
		aA = a8
		goto k
	}
	cj = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if cj == 0 {
		goto cz
	}
	ga = *(*int32)(unsafe.Add(a, uint32(cj)+8))
	if ga < 1 {
		goto j
	}
	ck = cj + 16
	gb = ga
cA:
	i9 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if i9 == ah {
		aA = a8
		goto k
	}
	gc = gb + -1
	if gc == 0 {
		goto j
	}
	ck = ck + 4
	gb = gc
	goto cA
cx:
	cm = 1
	goto aZ
k:
	cm = aA
	goto aZ
cB:
	aA = 0
	goto k
j:
	ge = ci + 1
	if ge != cg {
		ci = ge
		goto cy
	}
	goto cB
cz:
	cl = g
cC:
	if cl == 0 {
		goto cD
	}
	gd = *(*int32)(unsafe.Add(a, uint32(cl)+128))
	if gd != ah {
		cl = gd
		goto cC
	}
	aA = a8
	goto k
cD:
	ja = m.G14
	if ah == ja {
		aA = a8
		goto k
	}
	goto j
cr:
	gp = m.G1
	Fn11698(m, gp+34856, 490, gp+1643)
	a = m.M
	Fn11877(m, l1, b+32, b+36, b+40)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(b)+36))
	gq = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gq {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = gq + 1
cE:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bc
	ai = 0
	je = m.G77
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	Fn11732(m, jf, ai, ai, bc)
	a = m.M
	aj = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gr = *(*int32)(unsafe.Add(a, uint32(aj)+92))
	w = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ai
	if w == ai {
		goto cF
	}
	jg = m.G5
	if w != jg {
		goto cG
	}
cF:
	if w == 0 {
		goto W
	}
	gs = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gs {
		goto W
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gt
	if gt != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
W:
	gw = 0
	aC = gw
	aD = gw
	gx = ai
cH:
	Fn11877(m, aj, b+24, b+20, b+16)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gy = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < gy {
		goto a0
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = gz
	if gz != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
a0:
	gA = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(aj)+92))
	bd = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gx
	if bd == gA {
		goto X
	}
	gC = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gC {
		goto X
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = gD
	if gD != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
X:
	if aD == 0 {
		goto Y
	}
	gE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gE {
		goto Y
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = gF
	if gF != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
Y:
	if aC == 0 {
		goto Z
	}
	gG = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gG {
		goto Z
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = gH
	if gH != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
Z:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+16))
	be = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bf == 0 {
		goto a1
	}
	jh = *(*int32)(unsafe.Add(a, uint32(bf)+20))
	if jh == ak {
		goto a1
	}
	ji = m.Env.PyException_SetTraceback(m, bf, ak)
	a = m.M
a1:
	bg = *(*int32)(unsafe.Add(a, uint32(aj)+88))
	*(*int32)(unsafe.Add(a, uint32(aj)+88)) = bf
	if bg == 0 {
		goto aa
	}
	gI = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gI {
		goto aa
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = gJ
	if gJ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
aa:
	if be == 0 {
		goto ab
	}
	gK = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gK {
		goto ab
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gL
	if gL != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
ab:
	if ak == 0 {
		goto ac
	}
	gM = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gM {
		goto ac
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gN
	if gN != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ac:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bh
	D = aj
	R = bh
	S = 492
	goto O
cG:
	cn = *(*int32)(unsafe.Add(a, uint32(w)+4))
	gu = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < gu {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = gu + 1
cI:
	aB = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if aB != 0 {
		goto cJ
	}
	co = 0
a2:
	aC = co
	aD = cn
	gx = w
	goto cH
cJ:
	gv = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gv {
		co = aB
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = gv + 1
	co = aB
	goto a2
}
