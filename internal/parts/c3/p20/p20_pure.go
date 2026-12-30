//go:build !arm64 && !amd64

package p20

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p19"
	"unsafe"
)

func Fn4035(m *base.Module, l0 int32) int32 {
	a := m.M
	var wg, d, wh, hx, wi, wj, wk, hy, hz, eP, fx, hA, hB, hC, hD, hE int32
	var hF, fy, wl, wm, wn, wo, fz, hG, fA, hH, wp, hI, fB, wq, hJ, wr int32
	var hK, hL, hM, hN, hO, hP, hQ, fC, as, dB, hR, hS, fD, ws, wt, cC int32
	var eQ, ca, wu, wv, hT, hU, ww, hV, hW, fE, dC, wx, wy, fF, eR, fG int32
	var fH, eS, eT, fI, fJ, eU, fK, wz, wA, hX, hY, eV, wB, eW, hZ, h0 int32
	var wC, h1, h2, fL, eX, h3, h4, h5, fM, fN, h6, h7, h8, h9, ia, fO int32
	var dD, fP, wD, wE, wF, ib, wG, ic, wH, id, cD, wI, ie, wJ, ig, fQ int32
	var wK, ih, wL, ii, wM, wN, ij, dE, ik, il, im, in, wO, wP, io, wQ int32
	var wR, wS, wT, fR, wU, wV, wW, wX, fS, wY, wZ, ip, w0, w1, w2, w3 int32
	var w4, w5, fT, w6, w7, dF, w8, aH, iq, ir, eY, is, cE, it, w9, xa int32
	var xb, iu, iv, cF, iw, xc, xd, xe, ix, iy, iz, iA, iB, xf, xg, cb int32
	var iC, xh, iD, cG, iE, xi, xj, xk, iF, iG, iH, iI, iJ, xl, xm, cc int32
	var iK, xn, iL, cH, iM, xo, xp, xq, iN, iO, iP, iQ, fU, xr, xs, cI int32
	var iR, xt, xu, xv, iS, iT, fV, xw, xx, cJ, iU, xy, xz, xA, iV, iW int32
	var fW, xB, xC, cK, iX, xD, xE, xF, iY, iZ, fX, xG, xH, xI, xJ, fY int32
	var xK, xL, xM, xN, dG, xO, xP, xQ, xR, cd, xS, i0, i1, xT, xU, xV int32
	var i2, i3, xW, xX, cL, eZ, xY, xZ, x0, x1, dH, i4, x2, x3, cM, i5 int32
	var i6, i7, i8, i9, ja, x4, x5, x6, jb, jc, x7, x8, bn, jd, je, jf int32
	var x9, jg, ya, yb, jh, fZ, ji, jj, yc, yd, bo, ye, jk, yf, jl, yg int32
	var yh, aZ, jm, jn, jo, jp, jq, yi, jr, yj, yk, js, f0, jt, ju, yl int32
	var ym, bp, yn, jv, yo, jw, yp, yq, a0, jx, jy, jz, jA, jB, yr, jC int32
	var ys, yt, jD, f1, jE, jF, yu, yv, bq, yw, jG, yx, jH, yy, yz, a1 int32
	var jI, jJ, jK, jL, jM, yA, jN, yB, yC, jO, f2, jP, jQ, yD, yE, br int32
	var yF, jR, yG, jS, yH, yI, a2, jT, jU, jV, jW, jX, yJ, jY, yK, yL int32
	var jZ, e0, j0, j1, yM, yN, cN, j2, Z, j3, j4, j5, F, j6, j7, j8 int32
	var S, j9, f3, ka, yO, yP, u, f4, kb, yQ, yR, kc, kd, ke, dI, yS int32
	var yT, yU, yV, bs, yW, yX, yY, yZ, kf, y0, y1, kg, kh, ki, kj, kk int32
	var dJ, y2, y3, y4, y5, bt, y6, y7, y8, y9, kl, za, zb, km, kn, ko int32
	var kp, kq, dK, zc, zd, ze, zf, a3, zg, zh, f5, kr, zi, zj, zk, ks int32
	var zl, zm, kt, ku, kv, kw, kx, dL, zn, zo, zp, zq, bu, zr, zs, zt int32
	var zu, ky, zv, zw, kz, kA, kB, kC, kD, dM, zx, zy, zz, zA, bv, zB int32
	var zC, zD, zE, kE, zF, zG, kF, kG, kH, kI, f6, zH, zI, ce, zJ, kJ int32
	var kK, zK, zL, zM, kL, kM, kN, kO, kP, kQ, kR, kS, s, zN, zO, t int32
	var f7, e1, zP, kT, zQ, zR, e, e2, zS, zT, cO, dN, zU, zV, zW, zX int32
	var cf, zY, zZ, f8, kU, kV, cg, kW, kX, kY, kZ, z0, z1, z2, k0, z3 int32
	var z4, k1, k2, k3, k4, f9, e3, z5, z6, cP, dO, z7, z8, z9, Aa, cQ int32
	var Ab, k5, ch, k6, k7, k8, k9, Ac, Ad, Ae, la, Af, Ag, lb, lc, ld int32
	var le, lf, dP, Ah, Ai, Aj, Ak, a4, Al, Am, ga, lg, An, Ao, Ap, lh int32
	var Aq, Ar, li, lj, lk, ll, gb, e4, As, At, cR, dQ, Au, Av, Aw, Ax int32
	var ci, Ay, Az, gc, lm, ln, cj, lo, lp, lq, lr, AA, AB, AC, ls, AD int32
	var AE, lt, lu, lv, lw, lx, dR, AF, AG, AH, AI, bw, AJ, AK, AL, AM int32
	var ly, AN, AO, lz, lA, lB, lC, lD, dS, AP, AQ, AR, AS, bx, AT, AU int32
	var AV, AW, lE, AX, AY, lF, lG, lH, lI, gd, e5, AZ, A0, cS, dT, A1 int32
	var A2, A3, A4, cT, A5, lJ, ck, lK, lL, lM, lN, A6, A7, A8, lO, A9 int32
	var Ba, lP, lQ, lR, lS, lT, dU, Bb, Bc, Bd, Be, by, Bf, Bg, Bh, Bi int32
	var lU, Bj, Bk, lV, lW, lX, lY, lZ, dV, Bl, Bm, Bn, Bo, bz, Bp, Bq int32
	var Br, Bs, l1, Bt, Bu, l2, l3, l4, l5, l6, Bv, Bw, cl, Bx, l7, l8 int32
	var By, Bz, BA, l9, ma, mb, mc, md, me, mf, mg, BB, BC, cU, U, mh int32
	var mi, mj, e6, w, ge, mk, ml, gf, B, gg, gh, mm, BD, BE, f, mn int32
	var BF, BG, mo, mp, dW, BH, BI, BJ, BK, bA, BL, BM, BN, BO, mq, BP int32
	var BQ, mr, ms, mt, mu, dX, BR, BS, BT, BU, bB, BV, BW, BX, BY, mv int32
	var BZ, B0, mw, mx, my, mz, dY, B1, B2, B3, B4, a5, B5, B6, gi, mA int32
	var B7, B8, B9, mB, Ca, Cb, mC, mD, mE, mF, dZ, Cc, Cd, Ce, Cf, bC int32
	var Cg, Ch, Ci, Cj, mG, Ck, Cl, mH, mI, mJ, mK, d0, Cm, Cn, Co, Cp int32
	var a6, Cq, Cr, gj, mL, Cs, Ct, Cu, mM, Cv, Cw, mN, mO, mP, mQ, d1 int32
	var Cx, Cy, Cz, CA, bD, CB, CC, CD, CE, mR, CF, CG, mS, mT, mU, mV int32
	var d2, CH, CI, CJ, CK, bE, CL, CM, CN, CO, mW, CP, CQ, mX, mY, mZ int32
	var m0, gk, CR, CS, cm, CT, m1, m2, CU, CV, CW, m3, m4, m5, m6, m7 int32
	var m8, m9, na, CX, CY, cV, nb, nc, V, nd, ne, nf, ng, x, nh, ni int32
	var nj, C, nk, gl, nl, CZ, C0, q, nm, C1, C2, nn, no, gm, G, np int32
	var d3, C3, C4, C5, C6, a7, C7, C8, C9, Da, Db, nq, Dc, Dd, nr, ns int32
	var nt, nu, nv, d4, De, Df, Dg, Dh, aI, Di, Dj, Dk, gn, nw, Dl, Dm int32
	var Dn, nx, Do, Dp, ny, nz, nA, nB, nC, d5, Dq, Dr, Ds, Dt, a8, Du int32
	var Dv, Dw, Dx, Dy, nD, Dz, DA, nE, nF, nG, nH, nI, gp, DB, DC, bF int32
	var nJ, DD, nK, DE, nL, DF, DG, cn, nM, nN, nO, DH, DI, nP, nQ, nR int32
	var nS, d6, DJ, DK, DL, DM, a9, DN, DO, gq, nT, DP, DQ, DR, nU, DS int32
	var DT, nV, nW, nX, nY, gr, gs, DU, DV, bG, DW, nZ, DX, n0, DY, DZ int32
	var bH, n1, n2, D0, D1, D2, n3, D3, D4, n4, n5, n6, n7, n8, n9, d7 int32
	var D5, D6, D7, D8, ba, D9, Ea, gt, oa, Eb, Ec, Ed, ob, Ee, Ef, oc int32
	var od, oe, of, gu, Eg, Eh, bI, Ei, og, oh, oi, oj, Ej, Ek, El, ok int32
	var ol, om, on, oo, op, oq, or, os, Em, En, cW, W, ot, ou, ov, E int32
	var ow, ox, oy, I, oz, gv, oA, Eo, Ep, g, gw, oB, Eq, Er, oC, oD int32
	var oE, J, Es, Et, Eu, oF, Ev, Ew, Ex, Ey, oG, oH, Ez, EA, EB, oI int32
	var EC, ED, EE, EF, oJ, oK, EG, EH, EI, oL, EJ, EK, EL, EM, oM, gx int32
	var oN, d8, EN, EO, EP, EQ, bb, ER, ES, ET, EU, EV, oO, EW, EX, oP int32
	var oQ, oR, oS, oT, d9, EY, EZ, E0, E1, aJ, E2, E3, E4, gy, oU, E5 int32
	var E6, E7, oV, E8, E9, oW, oX, oY, oZ, o0, ea, Fa, Fb, Fc, Fd, bc int32
	var Fe, Ff, Fg, Fh, Fi, o1, Fj, Fk, o2, o3, o4, o5, o6, eb, Fl, Fm int32
	var Fn, Fo, aK, Fp, Fq, Fr, gz, o7, Fs, Ft, Fu, o8, Fv, Fw, o9, pa int32
	var pb, pc, pd, ec, Fx, Fy, Fz, FA, bd, FB, FC, gA, pe, FD, FE, FF int32
	var pf, FG, FH, pg, ph, pi, pj, e7, FI, FJ, bJ, FK, pk, pl, pm, pn int32
	var FL, FM, FN, po, pp, pq, pr, ps, pt, pu, pv, FO, FP, cX, gB, FQ int32
	var FR, pw, px, py, FS, FT, cY, pz, aa, pA, pB, pC, H, pD, pE, pF int32
	var T, pG, pH, e8, gC, pI, FU, FV, y, pJ, pK, pL, pM, pN, gD, pO int32
	var FW, FX, pP, pQ, pR, FY, FZ, bK, F0, pS, F1, pT, F2, F3, bL, pU int32
	var pV, F4, F5, F6, pW, F7, F8, pX, pY, pZ, p0, p1, F9, Ga, bM, Gb int32
	var p2, Gc, p3, Gd, Ge, bN, p4, p5, Gf, Gg, Gh, p6, Gi, Gj, p7, p8 int32
	var p9, qa, qb, Gk, Gl, bO, Gm, qc, Gn, qd, Go, Gp, bP, qe, qf, Gq int32
	var Gr, Gs, qg, Gt, Gu, qh, qi, qj, qk, e9, Gv, Gw, co, Gx, ql, qm int32
	var Gy, Gz, GA, qn, qo, qp, qq, qr, qs, qt, qu, GB, GC, cZ, GD, GE int32
	var qv, qw, qx, GF, GG, bQ, GH, qy, GI, qz, GJ, GK, cp, qA, qB, c0 int32
	var qC, qD, qE, GL, GM, GN, qF, qG, GO, GP, bR, GQ, qH, GR, qI, GS int32
	var GT, cq, qJ, qK, c1, qL, qM, qN, GU, GV, GW, qO, qP, GX, GY, c2 int32
	var X, qQ, qR, qS, fa, z, qT, qU, qV, qW, D, qX, qY, qZ, q0, q1 int32
	var gE, gF, q2, GZ, G2, r, q3, G4, Ha, q4, q5, q6, K, gG, gH, gI int32
	var gJ, gK, q7, gL, gM, Hb, Hc, bS, Hd, q8, He, q9, Hf, Hg, bT, ra int32
	var rb, Hh, Hi, Hj, rc, Hk, Hl, rd, re, rf, rg, gN, gO, Hm, Hn, bU int32
	var Ho, rh, Hp, ri, Hq, Hr, bV, rj, rk, Hs, Ht, Hu, rl, Hv, Hw, rm int32
	var rn, ro, rp, gP, gQ, Hx, Hy, bW, Hz, rq, HA, rr, HB, HC, bX, rs int32
	var rt, HD, HE, HF, ru, HG, HH, rv, rw, rx, ry, rz, ed, HI, HJ, HK int32
	var HL, bY, HM, HN, HO, HP, rA, HQ, HR, rB, rC, rD, rE, rF, ee, HS int32
	var HT, HU, HV, be, HW, HX, gR, rG, HY, HZ, H0, rH, H1, H2, rI, rJ int32
	var rK, rL, rM, ef, H3, H4, H5, H6, bf, H7, H8, H9, Ia, Ib, rN, Ic int32
	var Id, rO, rP, rQ, rR, gS, Ie, If, bZ, Ig, rS, rT, rU, rV, Ih, Ii int32
	var Ij, rW, rX, rY, rZ, r0, r1, r2, r3, Ik, Il, c3, gT, Im, In, r4 int32
	var r5, r6, Io, Ip, c4, r7, ab, fb, fc, fd, r8, r9, sa, sb, aj, sc int32
	var sd, se, aB, sf, gU, sg, Iq, Ir, A, sh, si, sj, sk, Is, It, sl int32
	var sm, gV, aC, sn, Iu, Iv, b0, Iw, so, Ix, sp, Iy, Iz, b1, sq, sr int32
	var IA, IB, IC, ss, ID, IE, st, su, sv, sw, sx, IF, IG, b2, IH, sy int32
	var II, sz, IJ, IK, b3, sA, sB, IL, IM, IN, sC, IO, IP, sD, sE, sF int32
	var sG, IQ, IR, b4, IS, sH, IT, sI, IU, IV, b5, sJ, sK, IW, IX, IY int32
	var sL, IZ, I0, sM, sN, sO, sP, sQ, eg, I1, I2, I3, I4, b6, I5, I6 int32
	var I7, I8, sR, I9, Ja, sS, sT, sU, sV, eh, Jb, Jc, Jd, Je, bg, Jf int32
	var Jg, Jh, Ji, Jj, sW, Jk, Jl, sX, sY, sZ, fe, Jm, Jn, b7, Jo, s0 int32
	var s1, s2, s3, Jp, Jq, Jr, s4, s5, s6, s7, s8, s9, ta, tb, Js, Jt int32
	var c5, gW, Ju, Jv, tc, td, te, Jw, Jx, c6, tf, Y, tg, th, ti, at int32
	var tj, tk, tl, aL, tm, gX, tn, Jy, Jz, v, to, JA, JB, tp, tq, gY int32
	var au, tr, ei, JC, JD, JE, JF, bh, JG, JH, JI, JJ, JK, ts, JL, JM int32
	var tt, tu, tv, tw, ej, JN, JO, JP, JQ, b8, JR, JS, JT, JU, tx, JV int32
	var JW, ty, tz, tA, tB, ek, JX, JY, JZ, J0, aM, J1, J2, J3, gZ, tC int32
	var J4, J5, J6, tD, J7, J8, tE, tF, tG, tH, el, J9, Ka, Kb, Kc, bi int32
	var Kd, Ke, Kf, Kg, Kh, tI, Ki, Kj, tJ, tK, tL, tM, em, Kk, Kl, Km int32
	var Kn, bj, Ko, Kp, g0, tN, Kq, Kr, Ks, tO, Kt, Ku, tP, tQ, tR, tS int32
	var en, Kv, Kw, Kx, Ky, bk, Kz, KA, KB, KC, KD, tT, KE, KF, tU, tV int32
	var tW, ff, KG, KH, b9, KI, tX, tY, tZ, t0, KJ, KK, KL, t1, t2, t3 int32
	var t4, t5, t6, t7, t8, eo, KM, KN, KO, KP, cr, KQ, t9, KR, KS, KT int32
	var ua, ub, uc, KU, KV, ep, ud, KW, KX, aN, ue, uf, KY, KZ, K0, K1 int32
	var ug, uh, ui, uj, K2, K3, c7, uk, K4, K5, K6, ul, um, un, K7, K8 int32
	var eq, uo, K9, La, aO, up, uq, Lb, Lc, Ld, Le, ur, us, ut, uu, Lf int32
	var Lg, c8, uv, Lh, Li, Lj, uw, ux, uy, Lk, Ll, er, uz, Lm, Ln, aP int32
	var uA, uB, Lo, Lp, Lq, Lr, uC, uD, uE, uF, Ls, Lt, c9, uG, Lu, Lv int32
	var Lw, uH, uI, uJ, Lx, Ly, es, uK, Lz, LA, aQ, uL, uM, LB, LC, LD int32
	var LE, uN, uO, uP, uQ, LF, LG, da, uR, LH, LI, LJ, uS, uT, LK, LL int32
	var db, uU, LM, LN, LO, uV, uW, et, dc, uX, LP, LQ, LR, uY, uZ, eu int32
	var u0, dd, de, fg, fh, fi, u1, u2, u3, u4, g1, g2, g3, g4, df, dg int32
	var g5, g6, u5, u6, u7, g7, u8, u9, va, vb, vc, vd, ve, vf, vg, vh int32
	var ev, ew, ex, ey, ez, eA, vi, fj, dh, di, dj, dk, dl, dm, vj, vk int32
	var vl, vm, fk, aR, aS, aT, aU, aV, aW, vn, aD, aE, aF, aG, g8, g9 int32
	var ha, hb, hc, vo, hd, he, hf, hg, hh, av, aw, ax, ay, az, aA, vp int32
	var vq, vr, hi, ak, al, am, an, vs, vt, vu, vv, vw, fl, fm, fn, fo int32
	var fp, fq, vx, vy, vz, L, N, O, P, Q, R, vA, vB, vC, vD, vE int32
	var vF, vG, vH, hj, fr, vI, vJ, vK, dn, do, dp, hk, hl, hm, hn, ho int32
	var fs, hp, hq, hr, hs, ft, fu, fv, vL, ao, ap, aq, ar, vM, vN, vO int32
	var vP, vQ, cs, ct, cu, cv, cw, cx, vR, i, j, k, h, l, n, o int32
	var p, vS, vT, ac, ad, ae, af, ag, ah, ai, vU, vV, eB, eC, eD, eE int32
	var eF, eG, dq, dr, ds, dt, du, dv, vW, vX, eH, eI, eJ, eK, eL, dw int32
	var dx, dy, dz, dA, vY, vZ, eM, cy, eN, eO, v0, v1, cz, cA, cB, v2 int32
	var v3, bl, bm, aX, aY, v4, v5, v6, LS, LT, LU, ht, hu, v7, v8, v9 int32
	var wa, b, c, LV, wb, LW, LX, hv, wc, fw, LY, wd, we, LZ, L0, L3 int32
	var L5, L7, Ma, wf, hw int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = wp, xS, yW, y6, zg, zr, zB, zJ, zY, Ab, Al, Ay, AJ, AT, A5, Bf
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Bp, Bx, BL, BV, B5, Cg, Cq, CB, CL, CT, C7, C8, Di, Dj, Du, Dv
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = DN, D9, Ei, ER, ES, E2, E3, Fe, Ff, Fp, Fq, FB, FK, Gx, HM, HW
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = H7, H8, Ig, I5, Jf, Jg, Jo, JG, JH, JR, J1, J2, Kd, Ke, Ko, Kz
	_, _, _ = KA, KI, KQ
	wg = m.G0
	d = wg - 256
	m.G0 = d
	wh = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(wh)+uint32(_consts[0])))
	if hx == 0 {
		goto dl
	}
	if hx != l0 {
		goto dm
	}
	hw = 0
X:
	m.G0 = d + 256
	return hw
dl:
	hy = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hy {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = hy + 1
dn:
	hz = m.G1
	*(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[0]))) = l0
	eP = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[1]))) = eP
	fx = 0
	if eP != 0 {
		goto do
	}
	b = fx
	c = 1
a:
	LV = m.G1
	wb = *(*int32)(unsafe.Add(a, uint32(LV)+uint32(_consts[0])))
	if wb == 0 {
		goto dp
	}
	LW = m.G1
	LX = *(*int32)(unsafe.Add(a, uint32(LW)+uint32(_consts[1])))
	if b^1|base.B2i32(LX == 0) != 0 {
		fw = wb
		goto dq
	}
	hv = m.G1
	Fn4053(m, hv+14492, c, hv+1180)
	a = m.M
	wc = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[0])))
	if wc == 0 {
		goto l
	}
	fw = wc
dq:
	LY = m.G1
	*(*int32)(unsafe.Add(a, uint32(LY)+uint32(_consts[0]))) = 0
	wd = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < wd {
		goto l
	}
	we = wd + -1
	*(*int32)(unsafe.Add(a, uint32(fw))) = we
	if we != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, fw)
	a = m.M
l:
	L7 = m.G1
	Ma = *(*int32)(unsafe.Add(a, uint32(L7)+uint32(_consts[0])))
	if Ma != 0 {
		goto dr
	}
	wf = -1
ds:
	hw = wf
	goto X
dm:
	wi = m.G1
	wj = m.G6
	wk = *(*int32)(unsafe.Add(a, uint32(wj)))
	m.Env.PyErr_SetString(m, wk, wi+99765)
	a = m.M
	hw = -1
	goto X
do:
	hA = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < hA {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(eP))) = hA + 1
dt:
	hB = m.G1
	hC = m.Env.PyImport_AddModuleRef(m, hB+15978)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[2]))) = hC
	if hC == 0 {
		b = fx
		c = 1
		goto a
	}
	hD = m.G1
	hE = m.Env.PyImport_AddModuleRef(m, hD+57963)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[3]))) = hE
	if hE == 0 {
		b = fx
		c = 1
		goto a
	}
	hF = 0
	fy = m.G1
	wl = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[0])))
	wm = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[2])))
	wn = m.Env.PyObject_SetAttrString(m, wl, fy+84169, wm)
	a = m.M
	if !(hF <= wn) {
		b = hF
		c = 1
		goto a
	}
	wo = m.G7
	fz = *(*int32)(unsafe.Add(a, uint32(wo)))
	if fz&-65536 == 51314688 {
		goto du
	}
	hG = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(fz) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(fz)>>(uint(hG)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	fA = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = fA + 14497
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = fA + 46433
	hH = d + 48
	wp = m.Env.PyOS_snprintf(m, hH, int32(200), fA+68343, d+hG)
	a = m.M
	hI = 1
	fB = 0
	wq = m.Env.PyErr_WarnEx(m, fB, hH, hI)
	a = m.M
	if wq < fB {
		b = fB
		c = hI
		goto a
	}
du:
	hJ = 0
	wr = m.G1
	hK = m.Env.PyTuple_New(m, hJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(wr)+uint32(_consts[4]))) = hK
	if hK == 0 {
		b = hJ
		c = 1
		goto a
	}
	hL = 0
	hM = m.G1
	hN = m.Env.PyBytes_FromStringAndSize(m, hM+104833, hL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[5]))) = hN
	if hN == 0 {
		b = hL
		c = 1
		goto a
	}
	hO = 0
	hP = m.G1
	hQ = m.Env.PyUnicode_FromStringAndSize(m, hP+104833, hO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[6]))) = hQ
	if hQ == 0 {
		b = hO
		c = 1
		goto a
	}
	fC = 0
	as = m.Env.PyBytes_FromStringAndSize(m, fC, int32(5852))
	a = m.M
	if as == fC {
		b = fC
		c = 1
		goto a
	}
	dB = as + 16
	hR = 0
	hS = hR
	fD = hR
dv:
	ws = m.G1
	wt = int32(*(*uint8)(unsafe.Add(a, uint32(ws+356624+fD))))
	cC = hS
	eQ = wt | 65280
	ca = fD + 1
dw:
	if eQ&1 == 0 {
		goto dx
	}
	wu = m.G1
	wv = int32(*(*uint8)(unsafe.Add(a, uint32(wu+356624+ca))))
	*(*uint8)(unsafe.Add(a, uint32(dB+cC))) = uint8(wv)
	hT = 1
	eS = cC + hT
	eT = ca + hT
dy:
	if 5852 <= uint32(eS) {
		goto dz
	}
	if eQ&512 == 0 {
		hS = eS
		fD = eT
		goto dv
	}
	cC = eS
	eQ = int32(uint32(eQ) >> 1)
	ca = eT
	goto dw
dz:
	if eT != 3628 {
		goto dA
	}
	fI = 0
	fJ = fI
	eU = fI
	fK = fI
dB:
	wz = m.G1
	wA = int32(*(*uint16)(unsafe.Add(a, uint32(wz+355680+eU))))
	hX = wA & 1023
	hY = 0
	eV = m.Env.PyUnicode_DecodeUTF8(m, dB+fJ, hX, hY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = eV
	if eV == hY {
		eW = eV
		goto Y
	}
	if uint32(fK) < 24 {
		eW = eV
		goto Y
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	wB = *(*int32)(unsafe.Add(a, uint32(d)+48))
	eW = wB
Y:
	if eW != 0 {
		goto dC
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hZ {
		goto Z
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = h0
	if h0 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
Z:
	b = 0
	c = 1
	goto a
dx:
	hU = ca + 2
	ww = m.G1
	hV = ww + 356624 + ca
	hW = int32(*(*int8)(unsafe.Add(a, uint32(hV))))
	fE = hW & 255
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(hV+1))))
	if hW <= -1 {
		goto dD
	}
	fF = hU
	eR = dC
	fG = fE
aa:
	fH = eR + 3
	if fH == 0 {
		goto dE
	}
	base.MemoryCopy(m, dB+cC, dB+(cC-(fG+eR))+-3, fH)
dE:
	eS = fH + cC
	eT = fF
	goto dy
dD:
	if !(base.I32_extend8_s(dC) < 0) {
		fF = hU
		eR = dC & 31
		fG = dC<<2&384 + fE
		goto aa
	}
	wx = m.G1
	wy = int32(*(*uint8)(unsafe.Add(a, uint32(wx+356624+ca+2))))
	fF = ca + 3
	eR = wy
	fG = dC<<7&16256 + fE
	goto aa
ab:
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	b = v9
	c = wa
	goto a
dA:
	LS = m.G1
	LT = m.G6
	LU = *(*int32)(unsafe.Add(a, uint32(LT)))
	m.Env.PyErr_SetString(m, LU, LS+67512)
	a = m.M
	ht = 1
	hu = 0
	v7 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < v7 {
		b = hu
		c = ht
		goto a
	}
	v8 = v7 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = v8
	if v8 != 0 {
		b = hu
		c = ht
		goto a
	}
	v9 = hu
	wa = ht
	goto ab
dF:
	fL = h1
	eX = -160
dG:
	h3 = m.G1
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(h3+356464+eX+160))))
	h5 = m.Env.PyBytes_FromStringAndSize(m, dB+fL, h4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h3+910452+eX+1208))) = h5
	if h5 != 0 {
		goto dH
	}
	fM = 1
	fN = 0
	h6 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < h6 {
		b = fN
		c = fM
		goto a
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = h7
	if h7 == 0 {
		v9 = fN
		wa = fM
		goto ab
	}
	b = fN
	c = fM
	goto a
dC:
	wC = m.G1
	*(*int32)(unsafe.Add(a, uint32(wC+910452+eU+272))) = eW
	h1 = fJ + hX
	h2 = fK + 1
	if h2 != 194 {
		fJ = h1
		eU = eU + 4
		fK = h2
		goto dB
	}
	goto dF
dI:
	h9 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < h9 {
		goto ac
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ia
	if ia != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ac:
	fO = 272
dJ:
	dD = 1
	fP = 0
	wD = m.G1
	wE = *(*int32)(unsafe.Add(a, uint32(wD+910452+fO)))
	wF = m.Env.PyObject_Hash(m, wE)
	a = m.M
	if wF == -1 {
		b = fP
		c = dD
		goto a
	}
	ib = fO + 4
	if ib != 1208 {
		fO = ib
		goto dJ
	}
	wG = m.G1
	ic = m.Env.PyFloat_FromDouble(m, float64(1000))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(wG)+uint32(_consts[7]))) = ic
	if ic == 0 {
		b = fP
		c = dD
		goto a
	}
	wH = m.G1
	id = m.Env.PyFloat_FromDouble(m, float64(0.001))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(wH)+uint32(_consts[8]))) = id
	if id == 0 {
		b = fP
		c = dD
		goto a
	}
	cD = 0
	wI = m.G1
	ie = m.Env.PyLong_FromLong(m, cD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(wI)+uint32(_consts[9]))) = ie
	if ie == cD {
		b = cD
		c = dD
		goto a
	}
	wJ = m.G1
	ig = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(wJ)+uint32(_consts[10]))) = ig
	if ig == 0 {
		b = cD
		c = dD
		goto a
	}
	fQ = 1
	wK = m.G1
	ih = m.Env.PyLong_FromLong(m, fQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(wK)+uint32(_consts[11]))) = ih
	if ih == 0 {
		b = cD
		c = fQ
		goto a
	}
	wL = m.G1
	ii = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(wL)+uint32(_consts[12]))) = ii
	if ii == 0 {
		b = cD
		c = fQ
		goto a
	}
	wM = m.Env.PyErr_Occurred(m)
	a = m.M
	if wM != 0 {
		goto j
	}
	wN = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = wN
	ij = 1
	dE = m.Env.PyTuple_Pack(m, ij, d)
	a = m.M
	if dE == 0 {
		goto dK
	}
	ik = m.G1
	il = Fn4036(m, 0, ik+736576, dE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[13]))) = il
	im = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < im {
		io = il
		goto dL
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = in
	if in != 0 {
		goto dM
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
dM:
	wO = m.G1
	wP = *(*int32)(unsafe.Add(a, uint32(wO)+uint32(_consts[13])))
	io = wP
dL:
	if io != 0 {
		goto ad
	}
dK:
	wQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if wQ == 0 {
		goto ad
	}
	b = ij
	c = 1
	goto a
dH:
	h8 = eX + 4
	if h8 != 0 {
		fL = fL + h4
		eX = h8
		goto dG
	}
	goto dI
j:
	v6 = 1
	b = v6
	c = v6
	goto a
ad:
	wR = m.Env.PyErr_Occurred(m)
	a = m.M
	if wR != 0 {
		goto j
	}
	wS = m.G1
	wT = *(*int32)(unsafe.Add(a, uint32(wS)+uint32(_consts[14])))
	if wT == 0 {
		goto dN
	}
	fR = m.G1
	wU = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[0])))
	wV = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[15])))
	wW = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[16])))
	wX = m.Env.PyObject_SetAttr(m, wU, wV, wW)
	a = m.M
	if wX < 0 {
		goto j
	}
dN:
	fS = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if fS == 0 {
		goto j
	}
	wY = m.G1
	wZ = m.Env.PyDict_GetItemString(m, fS, wY+14497)
	a = m.M
	if wZ != 0 {
		goto dO
	}
	ip = m.G1
	w0 = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[0])))
	w1 = m.Env.PyDict_SetItemString(m, fS, ip+14497, w0)
	a = m.M
	if w1 < 0 {
		goto j
	}
dO:
	w2 = Fn4037(m)
	a = m.M
	if w2 < 0 {
		goto j
	}
	w3 = Fn4038(m)
	a = m.M
	if w3 < 0 {
		goto j
	}
	w4 = Fn4039(m)
	a = m.M
	if w4 < 0 {
		goto j
	}
	w5 = Fn4040(m)
	a = m.M
	if w5 < 0 {
		goto j
	}
	fT = m.G1
	w6 = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = w6
	w7 = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = w7
	dF = 1
	w8 = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[19])))
	aH = Fn4041(m, w8, d+48, 2)
	a = m.M
	if aH == 0 {
		b = dF
		c = 8
		goto a
	}
	iq = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[18])))
	eY = 8
	is = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[17])))
	cE = Fn4042(m, aH, is)
	a = m.M
	if cE == 0 {
		fu = eY
		fv = aH
		goto y
	}
	it = 0
	w9 = m.G1
	xa = *(*int32)(unsafe.Add(a, uint32(w9)+uint32(_consts[1])))
	xb = m.Env.PyDict_SetItem(m, xa, is, cE)
	a = m.M
	if xb < it {
		hp = cE
		hq = eY
		hr = aH
		hs = it
		goto L
	}
	iu = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < iu {
		goto ae
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = iv
	if iv != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
ae:
	cF = Fn4042(m, aH, ir)
	a = m.M
	if cF == 0 {
		fu = eY
		fv = aH
		goto y
	}
	iw = 0
	xc = m.G1
	xd = *(*int32)(unsafe.Add(a, uint32(xc)+uint32(_consts[1])))
	xe = m.Env.PyDict_SetItem(m, xd, ir, cF)
	a = m.M
	if xe < iw {
		hl = cF
		hm = eY
		hn = aH
		ho = iw
		goto M
	}
	ix = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < ix {
		goto af
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = iy
	if iy != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
af:
	iz = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < iz {
		goto ag
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = iA
	if iA != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ag:
	iB = m.G1
	xf = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = xf
	xg = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[21])))
	cb = Fn4041(m, xg, d+48, 1)
	a = m.M
	if cb != 0 {
		goto dP
	}
	b = 1
	c = 9
	goto a
m:
	v4 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < v4 {
		b = dF
		c = aX
		goto a
	}
	v5 = v4 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = v5
	if v5 != 0 {
		b = dF
		c = aX
		goto a
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	b = dF
	c = aX
	goto a
n:
	if bm == 0 {
		b = dF
		c = bl
		goto a
	}
	aX = bl
	aY = bm
	goto m
s:
	v2 = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < v2 {
		bl = cz
		bm = cB
		goto n
	}
	v3 = v2 + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = v3
	if v3 != 0 {
		bl = cz
		bm = cB
		goto n
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
	bl = cz
	bm = cB
	goto n
z:
	if cy == 0 {
		goto N
	}
	v0 = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < v0 {
		goto N
	}
	v1 = v0 + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = v1
	if v1 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
N:
	if eN == 0 {
		bl = eM
		bm = eO
		goto n
	}
	cz = eM
	cA = eN
	cB = eO
	goto s
A:
	vY = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < vY {
		eM = dw
		cy = dx
		eN = dz
		eO = dA
		goto z
	}
	vZ = vY + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = vZ
	if vZ != 0 {
		eM = dw
		cy = dx
		eN = dz
		eO = dA
		goto z
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
	eM = dw
	cy = dx
	eN = dz
	eO = dA
	goto z
B:
	if eJ == 0 {
		eM = eH
		cy = eI
		eN = eK
		eO = eL
		goto z
	}
	dw = eH
	dx = eI
	dy = eJ
	dz = eK
	dA = eL
	goto A
C:
	vW = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < vW {
		eH = dq
		eI = dr
		eJ = ds
		eK = dt
		eL = du
		goto B
	}
	vX = vW + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = vX
	if vX != 0 {
		eH = dq
		eI = dr
		eJ = ds
		eK = dt
		eL = du
		goto B
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
	eH = dq
	eI = dr
	eJ = ds
	eK = dt
	eL = du
	goto B
D:
	if eG == 0 {
		eH = eB
		eI = eC
		eJ = eD
		eK = eE
		eL = eF
		goto B
	}
	dq = eB
	dr = eC
	ds = eD
	dt = eE
	du = eF
	dv = eG
	goto C
f:
	vU = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < vU {
		eB = ad
		eC = ae
		eD = af
		eE = ag
		eF = ah
		eG = ai
		goto D
	}
	vV = vU + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = vV
	if vV != 0 {
		eB = ad
		eC = ae
		eD = af
		eE = ag
		eF = ah
		eG = ai
		goto D
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	eB = ad
	eC = ae
	eD = af
	eE = ag
	eF = ah
	eG = ai
	goto D
b:
	vS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < vS {
		goto ah
	}
	vT = vS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = vT
	if vT != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ah:
	if i == 0 {
		eB = j
		eC = k
		eD = l
		eE = n
		eF = o
		eG = p
		goto D
	}
	ac = i
	ad = j
	ae = k
	af = l
	ag = n
	ah = o
	ai = p
	goto f
o:
	vR = 0
	i = vR
	j = cs
	k = ct
	h = cu
	l = cv
	n = cw
	o = cx
	p = vR
	goto b
ai:
	cs = vM
	ct = vN
	cu = vO
	cv = 0
	cw = vP
	cx = vQ
	goto o
d:
	vM = ao
	vN = 0
	vO = ap
	vP = aq
	vQ = ar
	goto ai
y:
	vL = 0
	ao = fu
	ap = fv
	aq = vL
	ar = vL
	goto d
L:
	ft = 0
	i = hp
	j = hq
	k = ft
	h = hr
	l = ft
	n = hs
	o = ft
	p = ft
	goto b
M:
	fs = 0
	i = hl
	j = hm
	k = fs
	h = hn
	l = fs
	n = ho
	o = fs
	p = fs
	goto b
dP:
	iC = 9
	xh = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(xh)+uint32(_consts[20])))
	cG = Fn4042(m, cb, iD)
	a = m.M
	if cG == 0 {
		fu = iC
		fv = cb
		goto y
	}
	iE = 0
	xi = m.G1
	xj = *(*int32)(unsafe.Add(a, uint32(xi)+uint32(_consts[1])))
	xk = m.Env.PyDict_SetItem(m, xj, iD, cG)
	a = m.M
	if xk < iE {
		hl = cG
		hm = iC
		hn = cb
		ho = iE
		goto M
	}
	iF = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < iF {
		goto aj
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = iG
	if iG != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
aj:
	iH = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < iH {
		goto ak
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = iI
	if iI != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
ak:
	iJ = m.G1
	xl = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = xl
	xm = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[23])))
	cc = Fn4041(m, xm, d+48, 1)
	a = m.M
	if cc == 0 {
		b = 1
		c = 10
		goto a
	}
	iK = 10
	xn = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(xn)+uint32(_consts[22])))
	cH = Fn4042(m, cc, iL)
	a = m.M
	if cH == 0 {
		fu = iK
		fv = cc
		goto y
	}
	iM = 0
	xo = m.G1
	xp = *(*int32)(unsafe.Add(a, uint32(xo)+uint32(_consts[1])))
	xq = m.Env.PyDict_SetItem(m, xp, iL, cH)
	a = m.M
	if xq < iM {
		hl = cH
		hm = iK
		hn = cc
		ho = iM
		goto M
	}
	iN = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < iN {
		goto al
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = iO
	if iO != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
al:
	iP = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < iP {
		goto am
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = iQ
	if iQ != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
am:
	fU = 0
	xr = m.G1
	xs = *(*int32)(unsafe.Add(a, uint32(xr)+uint32(_consts[24])))
	cI = Fn4041(m, xs, fU, fU)
	a = m.M
	if cI == 0 {
		b = 1
		c = 11
		goto a
	}
	iR = m.G1
	xt = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[1])))
	xu = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[24])))
	xv = m.Env.PyDict_SetItem(m, xt, xu, cI)
	a = m.M
	if !(0 <= xv) {
		ao = 11
		ap = cI
		aq = 0
		ar = fU
		goto d
	}
	iS = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < iS {
		goto an
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = iT
	if iT != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
an:
	fV = 0
	xw = m.G1
	xx = *(*int32)(unsafe.Add(a, uint32(xw)+uint32(_consts[25])))
	cJ = Fn4041(m, xx, fV, fV)
	a = m.M
	if cJ == 0 {
		b = 1
		c = 12
		goto a
	}
	iU = m.G1
	xy = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[1])))
	xz = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[25])))
	xA = m.Env.PyDict_SetItem(m, xy, xz, cJ)
	a = m.M
	if !(0 <= xA) {
		ao = 12
		ap = cJ
		aq = 0
		ar = fV
		goto d
	}
	iV = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < iV {
		goto ao
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = iW
	if iW != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
ao:
	fW = 0
	xB = m.G1
	xC = *(*int32)(unsafe.Add(a, uint32(xB)+uint32(_consts[26])))
	cK = Fn4041(m, xC, fW, fW)
	a = m.M
	if cK == 0 {
		b = 1
		c = 13
		goto a
	}
	iX = m.G1
	xD = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[1])))
	xE = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[26])))
	xF = m.Env.PyDict_SetItem(m, xD, xE, cK)
	a = m.M
	if !(0 <= xF) {
		ao = 13
		ap = cK
		aq = 0
		ar = fW
		goto d
	}
	iY = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < iY {
		goto ap
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = iZ
	if iZ != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
ap:
	fX = m.G1
	xG = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[1])))
	xH = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[27])))
	xI = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[11])))
	xJ = m.Env.PyDict_SetItem(m, xG, xH, xI)
	a = m.M
	if !(0 <= xJ) {
		b = 1
		c = 17
		goto a
	}
	fY = m.G1
	xK = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[1])))
	xL = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[28])))
	xM = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[12])))
	xN = m.Env.PyDict_SetItem(m, xK, xL, xM)
	a = m.M
	if !(0 <= xN) {
		b = 1
		c = 18
		goto a
	}
	dG = m.G1
	xO = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[29])))
	xP = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[30])))
	xQ = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[1])))
	xR = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[31])))
	cd = Fn4043(m, dG+735872, xO, xP, xQ, xR)
	a = m.M
	if cd == 0 {
		b = 1
		c = 21
		goto a
	}
	xS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cd)
	a = m.M
	i0 = 0
	i1 = m.G1
	xT = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[1])))
	xU = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[29])))
	xV = m.Env.PyDict_SetItem(m, xT, xU, cd)
	a = m.M
	if !(i0 <= xV) {
		ao = 21
		ap = cd
		aq = 0
		ar = i0
		goto d
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < i2 {
		goto aq
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = i3
	if i3 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
aq:
	xW = m.G1
	xX = *(*int32)(unsafe.Add(a, uint32(xW)+uint32(_consts[20])))
	cL = Fn4044(m, xX)
	a = m.M
	if cL == 0 {
		goto ar
	}
	eZ = m.G1
	xY = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = xY
	xZ = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = xZ
	x0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = x0
	x1 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = x1
	dH = Fn4045(m, d+48, 4)
	a = m.M
	if dH != 0 {
		goto dQ
	}
	dn = 46
	do = 0
	dp = cL
t:
	hk = 0
	dq = dn
	dr = hk
	ds = hk
	dt = hk
	du = do
	dv = dp
	goto C
ar:
	b = 1
	c = 46
	goto a
dQ:
	i4 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = i4
	x2 = m.G1
	x3 = *(*int32)(unsafe.Add(a, uint32(x2)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = x3
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = dH
	cM = Fn4046(m, cL, d+52, -2147483646, i4)
	a = m.M
	i5 = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < i5 {
		goto as
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = i6
	if i6 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
as:
	i7 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < i7 {
		goto at
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = i8
	if i8 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
at:
	if cM == 0 {
		goto ar
	}
	i9 = 0
	ja = m.G1
	x4 = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[1])))
	x5 = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[36])))
	x6 = m.Env.PyDict_SetItem(m, x4, x5, cM)
	a = m.M
	if !(i9 <= x6) {
		ao = 46
		ap = cM
		aq = 0
		ar = i9
		goto d
	}
	jb = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < jb {
		goto au
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = jc
	if jc != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
au:
	x7 = m.G1
	x8 = *(*int32)(unsafe.Add(a, uint32(x7)+uint32(_consts[36])))
	bn = Fn4044(m, x8)
	a = m.M
	if bn == 0 {
		b = 1
		c = 48
		goto a
	}
	jd = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[37])))
	jf = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[38])))
	x9 = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	jg = *(*int32)(unsafe.Add(a, uint32(x9)+76))
	if jg == 0 {
		goto dR
	}
	ya = m.T0[jg].(func(*base.Module, int32, int32, int32) int32)(m, bn, jf, je)
	a = m.M
	jh = ya
dS:
	fZ = 0
	if fZ <= jh {
		goto dT
	}
	ao = 48
	ap = bn
	aq = 0
	ar = fZ
	goto d
dR:
	yb = m.Env.PyObject_SetAttr(m, bn, jf, je)
	a = m.M
	jh = yb
	goto dS
dT:
	ji = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ji {
		goto av
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = jj
	if jj != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
av:
	yc = m.G1
	yd = *(*int32)(unsafe.Add(a, uint32(yc)+uint32(_consts[36])))
	bo = Fn4044(m, yd)
	a = m.M
	if bo == 0 {
		b = 1
		c = 53
		goto a
	}
	ye = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(ye)+uint32(_consts[32])))
	yf = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	jl = *(*int32)(unsafe.Add(a, uint32(yf)+72))
	if jl == 0 {
		goto dU
	}
	yg = m.T0[jl].(func(*base.Module, int32, int32) int32)(m, bo, jk)
	a = m.M
	aZ = yg
dV:
	if aZ != 0 {
		goto dW
	}
	ao = 53
	ap = bo
	aq = 0
	ar = fZ
	goto d
dU:
	yh = m.Env.PyObject_GetAttr(m, bo, jk)
	a = m.M
	aZ = yh
	goto dV
dW:
	jm = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < jm {
		goto aw
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = jn
	if jn != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
aw:
	jo = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[39])))
	jq = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[38])))
	yi = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	jr = *(*int32)(unsafe.Add(a, uint32(yi)+76))
	if jr == 0 {
		goto dX
	}
	yj = m.T0[jr].(func(*base.Module, int32, int32, int32) int32)(m, aZ, jq, jp)
	a = m.M
	js = yj
dY:
	f0 = 0
	if f0 <= js {
		goto dZ
	}
	dn = 53
	do = f0
	dp = aZ
	goto t
dX:
	yk = m.Env.PyObject_SetAttr(m, aZ, jq, jp)
	a = m.M
	js = yk
	goto dY
dZ:
	jt = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < jt {
		goto ax
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ju
	if ju != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
ax:
	yl = m.G1
	ym = *(*int32)(unsafe.Add(a, uint32(yl)+uint32(_consts[36])))
	bp = Fn4044(m, ym)
	a = m.M
	if bp == 0 {
		b = 1
		c = 54
		goto a
	}
	yn = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(yn)+uint32(_consts[33])))
	yo = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	jw = *(*int32)(unsafe.Add(a, uint32(yo)+72))
	if jw == 0 {
		goto d0
	}
	yp = m.T0[jw].(func(*base.Module, int32, int32) int32)(m, bp, jv)
	a = m.M
	a0 = yp
d1:
	if a0 != 0 {
		goto d2
	}
	dn = 54
	do = f0
	dp = bp
	goto t
d0:
	yq = m.Env.PyObject_GetAttr(m, bp, jv)
	a = m.M
	a0 = yq
	goto d1
d2:
	jx = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < jx {
		goto ay
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = jy
	if jy != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
ay:
	jz = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[40])))
	jB = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[38])))
	yr = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	jC = *(*int32)(unsafe.Add(a, uint32(yr)+76))
	if jC == 0 {
		goto d3
	}
	ys = m.T0[jC].(func(*base.Module, int32, int32, int32) int32)(m, a0, jB, jA)
	a = m.M
	jD = ys
d4:
	f1 = 0
	if f1 <= jD {
		goto d5
	}
	ao = 54
	ap = a0
	aq = 0
	ar = f1
	goto d
d3:
	yt = m.Env.PyObject_SetAttr(m, a0, jB, jA)
	a = m.M
	jD = yt
	goto d4
d5:
	jE = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < jE {
		goto az
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = jF
	if jF != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
az:
	yu = m.G1
	yv = *(*int32)(unsafe.Add(a, uint32(yu)+uint32(_consts[36])))
	bq = Fn4044(m, yv)
	a = m.M
	if bq == 0 {
		b = 1
		c = 55
		goto a
	}
	yw = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(yw)+uint32(_consts[34])))
	yx = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	jH = *(*int32)(unsafe.Add(a, uint32(yx)+72))
	if jH == 0 {
		goto d6
	}
	yy = m.T0[jH].(func(*base.Module, int32, int32) int32)(m, bq, jG)
	a = m.M
	a1 = yy
d7:
	if a1 != 0 {
		goto d8
	}
	ao = 55
	ap = bq
	aq = 0
	ar = f1
	goto d
d6:
	yz = m.Env.PyObject_GetAttr(m, bq, jG)
	a = m.M
	a1 = yz
	goto d7
d8:
	jI = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < jI {
		goto aA
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = jJ
	if jJ != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
aA:
	jK = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[41])))
	jM = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[38])))
	yA = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	jN = *(*int32)(unsafe.Add(a, uint32(yA)+76))
	if jN == 0 {
		goto d9
	}
	yB = m.T0[jN].(func(*base.Module, int32, int32, int32) int32)(m, a1, jM, jL)
	a = m.M
	jO = yB
ea:
	f2 = 0
	if f2 <= jO {
		goto eb
	}
	dn = 55
	do = f2
	dp = a1
	goto t
d9:
	yC = m.Env.PyObject_SetAttr(m, a1, jM, jL)
	a = m.M
	jO = yC
	goto ea
eb:
	jP = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < jP {
		goto aB
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = jQ
	if jQ != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aB:
	yD = m.G1
	yE = *(*int32)(unsafe.Add(a, uint32(yD)+uint32(_consts[36])))
	br = Fn4044(m, yE)
	a = m.M
	if br == 0 {
		b = 1
		c = 56
		goto a
	}
	yF = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(yF)+uint32(_consts[35])))
	yG = *(*int32)(unsafe.Add(a, uint32(br)+4))
	jS = *(*int32)(unsafe.Add(a, uint32(yG)+72))
	if jS == 0 {
		goto ec
	}
	yH = m.T0[jS].(func(*base.Module, int32, int32) int32)(m, br, jR)
	a = m.M
	a2 = yH
ed:
	if a2 != 0 {
		goto ee
	}
	dn = 56
	do = f2
	dp = br
	goto t
ec:
	yI = m.Env.PyObject_GetAttr(m, br, jR)
	a = m.M
	a2 = yI
	goto ed
ee:
	jT = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < jT {
		goto aC
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = jU
	if jU != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aC:
	jV = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[42])))
	jX = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[38])))
	yJ = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	jY = *(*int32)(unsafe.Add(a, uint32(yJ)+76))
	if jY == 0 {
		goto ef
	}
	yK = m.T0[jY].(func(*base.Module, int32, int32, int32) int32)(m, a2, jX, jW)
	a = m.M
	jZ = yK
eg:
	e0 = 0
	if e0 <= jZ {
		goto eh
	}
	ao = 56
	ap = a2
	aq = 0
	ar = e0
	goto d
ef:
	yL = m.Env.PyObject_SetAttr(m, a2, jX, jW)
	a = m.M
	jZ = yL
	goto eg
eh:
	j0 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < j0 {
		goto aD
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = j1
	if j1 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
aD:
	yM = m.G1
	yN = *(*int32)(unsafe.Add(a, uint32(yM)+uint32(_consts[22])))
	cN = Fn4044(m, yN)
	a = m.M
	if cN == 0 {
		b = 1
		c = 60
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cN
	j2 = 60
	Z = m.Env.PyTuple_FromArray(m, d+48, int32(1))
	a = m.M
	if Z == 0 {
		vI = j2
		vJ = cN
		vK = e0
		goto aE
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < j3 {
		goto aF
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = j4
	if j4 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
aF:
	j5 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < j5 {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = j5 + 1
ei:
	F = Fn4047(m, Z)
	a = m.M
	if F == 0 {
		vG = j2
		vH = e0
		hj = Z
		goto aG
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < j6 {
		goto aH
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = j7
	if j7 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aH:
	j8 = 0
	S = Fn4048(m, j8, F)
	a = m.M
	if S != 0 {
		goto ej
	}
	vB = 60
	vC = F
	vD = j8
	vE = Z
ek:
	vF = 0
	dq = vB
	dr = vF
	ds = vC
	dt = vF
	du = vD
	dv = vE
	goto C
aE:
	ao = vI
	ap = vJ
	aq = 0
	ar = vK
	goto d
aG:
	fr = 0
	i = fr
	j = vG
	k = fr
	h = hj
	l = fr
	n = fr
	o = vH
	p = hj
	goto b
ej:
	j9 = 0
	f3 = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[43])))
	yO = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[30])))
	yP = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[44])))
	u = Fn4049(m, S, F, ka, ka, j9, yO, yP)
	a = m.M
	if u == 0 {
		f4 = 0
		i = f4
		j = 60
		k = f4
		h = S
		l = F
		n = j9
		o = f4
		p = Z
		goto b
	}
	if F == Z {
		goto el
	}
	kb = 0
	yQ = m.G1
	yR = m.Env.PyDict_SetItemString(m, u, yQ+84701, Z)
	a = m.M
	if yR < kb {
		vy = kb
		vz = Z
		goto aI
	}
el:
	kc = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < kc {
		goto aJ
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = kd
	if kd != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aJ:
	ke = 63
	dI = m.G1
	yS = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[45])))
	yT = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[30])))
	yU = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[1])))
	yV = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[46])))
	bs = Fn4043(m, dI+735888, yS, yT, yU, yV)
	a = m.M
	if bs == 0 {
		ak = u
		al = ke
		am = S
		an = F
		goto e
	}
	yW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bs)
	a = m.M
	yX = *(*int32)(unsafe.Add(a, uint32(u)+4))
	yY = m.G11
	yZ = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(yZ)+uint32(_consts[47])))
	if yX != yY {
		goto em
	}
	y0 = m.Env.PyDict_SetItem(m, u, kf, bs)
	a = m.M
	kg = y0
en:
	kh = 0
	if kg < kh {
		L = u
		N = ke
		O = S
		P = F
		Q = kh
		R = bs
		goto c
	}
	ki = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ki {
		goto aK
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = kj
	if kj != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
aK:
	kk = 66
	dJ = m.G1
	y2 = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[48])))
	y3 = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[30])))
	y4 = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[1])))
	y5 = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[49])))
	bt = Fn4043(m, dJ+735904, y2, y3, y4, y5)
	a = m.M
	if bt == 0 {
		ak = u
		al = kk
		am = S
		an = F
		goto e
	}
	y6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bt)
	a = m.M
	y7 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	y8 = m.G11
	y9 = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(y9)+uint32(_consts[50])))
	if y7 != y8 {
		goto eo
	}
	za = m.Env.PyDict_SetItem(m, u, kl, bt)
	a = m.M
	km = za
ep:
	kn = 0
	if km < kn {
		L = u
		N = kk
		O = S
		P = F
		Q = kn
		R = bt
		goto c
	}
	ko = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ko {
		goto aL
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = kp
	if kp != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
aL:
	kq = 69
	dK = m.G1
	zc = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[51])))
	zd = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[30])))
	ze = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[1])))
	zf = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[52])))
	a3 = Fn4043(m, dK+735920, zc, zd, ze, zf)
	a = m.M
	if a3 == 0 {
		ak = u
		al = kq
		am = S
		an = F
		goto e
	}
	zg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a3)
	a = m.M
	zh = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(zh)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(a3)+64)) = f5
	kr = *(*int32)(unsafe.Add(a, uint32(f5)))
	if 1073741823 < kr {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(f5))) = kr + 1
eq:
	zi = *(*int32)(unsafe.Add(a, uint32(u)+4))
	zj = m.G11
	zk = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(zk)+uint32(_consts[54])))
	if zi != zj {
		goto er
	}
	zl = m.Env.PyDict_SetItem(m, u, ks, a3)
	a = m.M
	kt = zl
es:
	ku = 0
	if kt < ku {
		L = u
		N = kq
		O = S
		P = F
		Q = ku
		R = a3
		goto c
	}
	kv = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < kv {
		goto aM
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = kw
	if kw != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aM:
	kx = 73
	dL = m.G1
	zn = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[55])))
	zo = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[30])))
	zp = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[1])))
	zq = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[56])))
	bu = Fn4043(m, dL+735936, zn, zo, zp, zq)
	a = m.M
	if bu == 0 {
		ak = u
		al = kx
		am = S
		an = F
		goto e
	}
	zr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bu)
	a = m.M
	zs = *(*int32)(unsafe.Add(a, uint32(u)+4))
	zt = m.G11
	zu = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(zu)+uint32(_consts[57])))
	if zs != zt {
		goto et
	}
	zv = m.Env.PyDict_SetItem(m, u, ky, bu)
	a = m.M
	kz = zv
eu:
	kA = 0
	if kz < kA {
		L = u
		N = kx
		O = S
		P = F
		Q = kA
		R = bu
		goto c
	}
	kB = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < kB {
		goto aN
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = kC
	if kC != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
aN:
	kD = 80
	dM = m.G1
	zx = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[58])))
	zy = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[30])))
	zz = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[1])))
	zA = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[59])))
	bv = Fn4043(m, dM+735952, zx, zy, zz, zA)
	a = m.M
	if bv == 0 {
		ak = u
		al = kD
		am = S
		an = F
		goto e
	}
	zB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bv)
	a = m.M
	zC = *(*int32)(unsafe.Add(a, uint32(u)+4))
	zD = m.G11
	zE = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(zE)+uint32(_consts[60])))
	if zC != zD {
		goto ev
	}
	zF = m.Env.PyDict_SetItem(m, u, kE, bv)
	a = m.M
	kF = zF
ew:
	kG = 0
	if kF < kG {
		L = u
		N = kD
		O = S
		P = F
		Q = kG
		R = bv
		goto c
	}
	kH = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < kH {
		goto aO
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = kI
	if kI != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
aO:
	f6 = 0
	zH = m.G1
	zI = *(*int32)(unsafe.Add(a, uint32(zH)+uint32(_consts[43])))
	ce = Fn4050(m, S, zI, F, u, f6, f6)
	a = m.M
	if ce != 0 {
		goto ex
	}
	fl = u
	fm = 60
	fn = S
	fo = F
	fp = f6
	fq = 0
O:
	vx = 0
	i = fl
	j = fm
	k = vx
	h = fn
	l = fo
	n = fp
	o = fq
	p = vx
	goto b
c:
	vA = 0
	i = L
	j = N
	k = vA
	h = O
	l = P
	n = Q
	o = vA
	p = R
	goto b
aI:
	L = u
	N = 60
	O = S
	P = F
	Q = vy
	R = vz
	goto c
aP:
	fl = vs
	fm = vt
	fn = vu
	fo = vv
	fp = 0
	fq = vw
	goto O
e:
	vs = ak
	vt = al
	vu = am
	vv = an
	vw = 0
	goto aP
em:
	y1 = m.Env.PyObject_SetItem(m, u, kf, bs)
	a = m.M
	kg = y1
	goto en
eo:
	zb = m.Env.PyObject_SetItem(m, u, kl, bt)
	a = m.M
	km = zb
	goto ep
er:
	zm = m.Env.PyObject_SetItem(m, u, ks, a3)
	a = m.M
	kt = zm
	goto es
et:
	zw = m.Env.PyObject_SetItem(m, u, ky, bu)
	a = m.M
	kz = zw
	goto eu
ev:
	zG = m.Env.PyObject_SetItem(m, u, kE, bv)
	a = m.M
	kF = zG
	goto ew
ex:
	zJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ce)
	a = m.M
	kJ = 0
	kK = m.G1
	zK = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[1])))
	zL = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[43])))
	zM = m.Env.PyDict_SetItem(m, zK, zL, ce)
	a = m.M
	if zM < kJ {
		vy = kJ
		vz = ce
		goto aI
	}
	kL = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < kL {
		goto aQ
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = kM
	if kM != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
aQ:
	kN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < kN {
		goto aR
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = kO
	if kO != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aR:
	kP = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < kP {
		goto aS
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = kQ
	if kQ != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aS:
	kR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < kR {
		goto aT
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = kS
	if kS != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aT:
	s = m.Env.PyDict_New(m)
	a = m.M
	if s == 0 {
		b = 1
		c = 84
		goto a
	}
	zN = m.G1
	zO = *(*int32)(unsafe.Add(a, uint32(zN)+uint32(_consts[17])))
	t = Fn4044(m, zO)
	a = m.M
	if t != 0 {
		goto ey
	}
	fb = 84
	fc = 0
	fd = s
P:
	r8 = 0
	dw = fb
	dx = fc
	dy = fd
	dz = r8
	dA = r8
	goto A
aU:
	hi = 0
	i = e
	j = vq
	k = vr
	h = t
	l = s
	n = hi
	o = hi
	p = hi
	goto b
g:
	vp = 0
	i = av
	j = aw
	k = ax
	h = ay
	l = az
	n = aA
	o = vp
	p = vp
	goto b
Q:
	fl = hd
	fm = he
	fn = hf
	fo = hg
	fp = hh
	fq = 0
	goto O
R:
	vo = 0
	ac = g8
	ad = g9
	ae = ha
	af = hb
	ag = vo
	ah = vo
	ai = hc
	goto f
h:
	g8 = aD
	g9 = aE
	ha = 0
	hb = aF
	hc = aG
	goto R
k:
	vn = 0
	i = aR
	j = aS
	k = vn
	h = aT
	l = aU
	n = vn
	o = aV
	p = aW
	goto b
E:
	aR = C
	aS = fk
	aT = q
	aU = G
	aV = 0
	aW = x
	goto k
aV:
	vm = 0
	i = vk
	j = 330
	k = vl
	h = E
	l = vm
	n = g
	o = vm
	p = I
	goto b
p:
	vj = 0
	i = dh
	j = di
	k = vj
	h = dj
	l = vj
	n = dk
	o = dl
	p = dm
	goto b
F:
	dh = J
	di = fj
	dj = E
	dk = g
	dl = 0
	dm = I
	goto p
u:
	vi = 0
	i = vi
	j = ev
	k = ew
	h = ex
	l = ey
	n = ez
	o = vi
	p = eA
	goto b
aW:
	cs = vd
	ct = ve
	cu = vf
	cv = vg
	cw = vh
	cx = 0
	goto o
aX:
	cz = 423
	cA = vc
	cB = 0
	goto s
aY:
	ao = u9
	ap = va
	aq = vb
	ar = 0
	goto d
aZ:
	cz = 424
	cA = u8
	cB = 0
	goto s
S:
	av = r
	aw = g7
	ax = 0
	ay = K
	az = z
	aA = D
	goto g
a0:
	ac = aj
	ad = 472
	ae = u5
	af = aB
	ag = u6
	ah = A
	ai = u7
	goto f
T:
	u5 = 0
	u6 = g5
	u7 = g6
	goto a0
q:
	ac = aj
	ad = df
	ae = 0
	af = aB
	ag = aC
	ah = A
	ai = dg
	goto f
U:
	i = aj
	j = g2
	k = g3
	h = g4
	l = aB
	n = aC
	o = A
	p = 0
	goto b
V:
	df = g1
	dg = 0
	goto q
G:
	Js = m.G1
	Jt = *(*int32)(unsafe.Add(a, uint32(Js)+uint32(_consts[25])))
	c5 = Fn4044(m, Jt)
	a = m.M
	if c5 != 0 {
		goto ez
	}
	b = 1
	c = 486
	goto a
eA:
	r9 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < r9 {
		goto a1
	}
	sa = r9 + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = sa
	if sa != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
a1:
	sb = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < sb {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = sb + 1
eB:
	aj = Fn4047(m, ab)
	a = m.M
	if aj != 0 {
		goto eC
	}
	dw = r7
	dx = gT
	dy = ab
	dz = ab
	dA = 0
	goto A
ey:
	f7 = 0
	e1 = m.G1
	zP = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[4])))
	kT = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[61])))
	zQ = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[30])))
	zR = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[62])))
	e = Fn4049(m, t, zP, kT, kT, s, zQ, zR)
	a = m.M
	if e != 0 {
		goto eD
	}
	qX = 84
	qY = f7
	qZ = t
	q0 = s
eE:
	q1 = 0
	cs = qX
	ct = qY
	cu = qZ
	cv = q0
	cw = q1
	cx = q1
	goto o
H:
	Ik = m.G1
	Il = *(*int32)(unsafe.Add(a, uint32(Ik)+uint32(_consts[25])))
	c3 = Fn4044(m, Il)
	a = m.M
	if c3 != 0 {
		goto eF
	}
	b = 1
	c = 470
	goto a
eG:
	gL = 0
	gM = 428
	Hb = m.G1
	Hc = *(*int32)(unsafe.Add(a, uint32(Hb)+uint32(_consts[25])))
	bS = Fn4044(m, Hc)
	a = m.M
	if bS == gL {
		av = r
		aw = gM
		ax = gL
		ay = K
		az = z
		aA = D
		goto g
	}
	Hd = m.G1
	q8 = *(*int32)(unsafe.Add(a, uint32(Hd)+uint32(_consts[63])))
	He = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	q9 = *(*int32)(unsafe.Add(a, uint32(He)+72))
	if q9 == 0 {
		goto eH
	}
	Hf = m.T0[q9].(func(*base.Module, int32, int32) int32)(m, bS, q8)
	a = m.M
	bT = Hf
eI:
	if bT != 0 {
		goto eJ
	}
	i = r
	j = gM
	k = gL
	h = K
	l = z
	n = D
	o = 0
	p = bS
	goto b
W:
	q7 = 0
	ac = gG
	ad = gH
	ae = q7
	af = gI
	ag = gJ
	ah = q7
	ai = gK
	goto f
eK:
	gE = 0
	gF = m.G1
	q2 = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[64])))
	GZ = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[30])))
	G2 = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[65])))
	r = Fn4049(m, D, z, q2, q2, gE, GZ, G2)
	a = m.M
	if r == gE {
		vd = fa
		ve = gE
		vf = X
		vg = z
		vh = D
		goto aW
	}
	if z == X {
		goto eL
	}
	q3 = 0
	G4 = m.G1
	Ha = m.Env.PyDict_SetItemString(m, r, G4+84701, X)
	a = m.M
	if Ha < q3 {
		av = r
		aw = fa
		ax = q3
		ay = X
		az = z
		aA = D
		goto g
	}
eL:
	q4 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < q4 {
		goto a2
	}
	q5 = q4 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = q5
	if q5 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
a2:
	q6 = 0
	K = m.Env.PyList_New(m, q6)
	a = m.M
	if K != 0 {
		goto eG
	}
	gG = r
	gH = 426
	gI = z
	gJ = D
	gK = q6
	goto W
eD:
	e2 = 99
	zS = m.G1
	zT = *(*int32)(unsafe.Add(a, uint32(zS)+uint32(_consts[18])))
	cO = Fn4044(m, zT)
	a = m.M
	if cO == 0 {
		vq = e2
		vr = f7
		goto aU
	}
	dN = m.G1
	zU = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[66])))
	zV = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[30])))
	zW = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[1])))
	zX = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[67])))
	cf = Fn4043(m, dN+735968, zU, zV, zW, zX)
	a = m.M
	if cf == 0 {
		av = e
		aw = e2
		ax = f7
		ay = t
		az = s
		aA = cO
		goto g
	}
	zY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cf)
	a = m.M
	zZ = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(zZ)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(cf)+64)) = f8
	kU = *(*int32)(unsafe.Add(a, uint32(f8)))
	if 1073741823 < kU {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(f8))) = kU + 1
eM:
	kV = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = kV
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = cf
	cg = Fn4046(m, cO, d+52, -2147483647, kV)
	a = m.M
	kW = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < kW {
		goto a3
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = kX
	if kX != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
a3:
	kY = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < kY {
		goto a4
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = kZ
	if kZ != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
a4:
	if cg == 0 {
		ak = e
		al = e2
		am = t
		an = s
		goto e
	}
	z0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	z1 = m.G11
	z2 = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(z2)+uint32(_consts[68])))
	if z0 != z1 {
		goto eN
	}
	z3 = m.Env.PyDict_SetItem(m, e, k0, cg)
	a = m.M
	k1 = z3
eO:
	k2 = 0
	if k1 < k2 {
		L = e
		N = e2
		O = t
		P = s
		Q = k2
		R = cg
		goto c
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < k3 {
		goto a5
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = k4
	if k4 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
a5:
	f9 = 0
	e3 = 122
	z5 = m.G1
	z6 = *(*int32)(unsafe.Add(a, uint32(z5)+uint32(_consts[18])))
	cP = Fn4044(m, z6)
	a = m.M
	if cP == f9 {
		hd = e
		he = e3
		hf = t
		hg = s
		hh = f9
		goto Q
	}
	dO = m.G1
	z7 = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[69])))
	z8 = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[30])))
	z9 = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[1])))
	Aa = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[70])))
	cQ = Fn4043(m, dO+735984, z7, z8, z9, Aa)
	a = m.M
	if cQ != 0 {
		goto eP
	}
	fl = e
	fm = e3
	fn = t
	fo = s
	fp = f9
	fq = cP
	goto O
eN:
	z4 = m.Env.PyObject_SetItem(m, e, k0, cg)
	a = m.M
	k1 = z4
	goto eO
eP:
	Ab = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = cQ
	k5 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = k5
	ch = Fn4046(m, cP, d+52, -2147483647, k5)
	a = m.M
	k6 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < k6 {
		goto a6
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = k7
	if k7 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
a6:
	k8 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < k8 {
		goto a7
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = k9
	if k9 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
a7:
	if ch == 0 {
		ak = e
		al = e3
		am = t
		an = s
		goto e
	}
	Ac = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Ad = m.G11
	Ae = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(Ae)+uint32(_consts[71])))
	if Ac != Ad {
		goto eQ
	}
	Af = m.Env.PyDict_SetItem(m, e, la, ch)
	a = m.M
	lb = Af
eR:
	lc = 0
	if lb < lc {
		L = e
		N = e3
		O = t
		P = s
		Q = lc
		R = ch
		goto c
	}
	ld = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < ld {
		goto a8
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = le
	if le != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
a8:
	lf = 141
	dP = m.G1
	Ah = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[72])))
	Ai = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[30])))
	Aj = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[1])))
	Ak = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[73])))
	a4 = Fn4043(m, dP+736000, Ah, Ai, Aj, Ak)
	a = m.M
	if a4 == 0 {
		ak = e
		al = lf
		am = t
		an = s
		goto e
	}
	Al = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a4)
	a = m.M
	Am = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(Am)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(a4)+64)) = ga
	lg = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < lg {
		goto eS
	}
	*(*int32)(unsafe.Add(a, uint32(ga))) = lg + 1
eS:
	An = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Ao = m.G11
	Ap = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(Ap)+uint32(_consts[74])))
	if An != Ao {
		goto eT
	}
	Aq = m.Env.PyDict_SetItem(m, e, lh, a4)
	a = m.M
	li = Aq
eU:
	lj = 0
	if li < lj {
		L = e
		N = lf
		O = t
		P = s
		Q = lj
		R = a4
		goto c
	}
	lk = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < lk {
		goto a9
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = ll
	if ll != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
a9:
	gb = 0
	e4 = 158
	As = m.G1
	At = *(*int32)(unsafe.Add(a, uint32(As)+uint32(_consts[18])))
	cR = Fn4044(m, At)
	a = m.M
	if cR == gb {
		hd = e
		he = e4
		hf = t
		hg = s
		hh = gb
		goto Q
	}
	dQ = m.G1
	Au = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[75])))
	Av = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[30])))
	Aw = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[1])))
	Ax = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[76])))
	ci = Fn4043(m, dQ+736016, Au, Av, Aw, Ax)
	a = m.M
	if ci == 0 {
		av = e
		aw = e4
		ax = cR
		ay = t
		az = s
		aA = gb
		goto g
	}
	Ay = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ci)
	a = m.M
	Az = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(Az)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(ci)+64)) = gc
	lm = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < lm {
		goto eV
	}
	*(*int32)(unsafe.Add(a, uint32(gc))) = lm + 1
eV:
	ln = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ln
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = ci
	cj = Fn4046(m, cR, d+52, -2147483647, ln)
	a = m.M
	lo = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < lo {
		goto ba
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = lp
	if lp != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
ba:
	lq = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < lq {
		goto bb
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = lr
	if lr != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
bb:
	if cj == 0 {
		ak = e
		al = e4
		am = t
		an = s
		goto e
	}
	AA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	AB = m.G11
	AC = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(AC)+uint32(_consts[25])))
	if AA != AB {
		goto eW
	}
	AD = m.Env.PyDict_SetItem(m, e, ls, cj)
	a = m.M
	lt = AD
eX:
	lu = 0
	if lt < lu {
		L = e
		N = e4
		O = t
		P = s
		Q = lu
		R = cj
		goto c
	}
	lv = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < lv {
		goto bc
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = lw
	if lw != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
bc:
	lx = 177
	dR = m.G1
	AF = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[77])))
	AG = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[30])))
	AH = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[1])))
	AI = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[78])))
	bw = Fn4043(m, dR+736032, AF, AG, AH, AI)
	a = m.M
	if bw == 0 {
		ak = e
		al = lx
		am = t
		an = s
		goto e
	}
	AJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bw)
	a = m.M
	AK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	AL = m.G11
	AM = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(AM)+uint32(_consts[79])))
	if AK != AL {
		goto eY
	}
	AN = m.Env.PyDict_SetItem(m, e, ly, bw)
	a = m.M
	lz = AN
eZ:
	lA = 0
	if lz < lA {
		L = e
		N = lx
		O = t
		P = s
		Q = lA
		R = bw
		goto c
	}
	lB = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < lB {
		goto bd
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = lC
	if lC != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
bd:
	lD = 184
	dS = m.G1
	AP = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[80])))
	AQ = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[30])))
	AR = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[1])))
	AS = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[81])))
	bx = Fn4043(m, dS+736048, AP, AQ, AR, AS)
	a = m.M
	if bx == 0 {
		ak = e
		al = lD
		am = t
		an = s
		goto e
	}
	AT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bx)
	a = m.M
	AU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	AV = m.G11
	AW = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(AW)+uint32(_consts[82])))
	if AU != AV {
		goto e0
	}
	AX = m.Env.PyDict_SetItem(m, e, lE, bx)
	a = m.M
	lF = AX
e1:
	lG = 0
	if lF < lG {
		L = e
		N = lD
		O = t
		P = s
		Q = lG
		R = bx
		goto c
	}
	lH = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < lH {
		goto be
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = lI
	if lI != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
be:
	gd = 0
	e5 = 198
	AZ = m.G1
	A0 = *(*int32)(unsafe.Add(a, uint32(AZ)+uint32(_consts[18])))
	cS = Fn4044(m, A0)
	a = m.M
	if cS == gd {
		vq = e5
		vr = gd
		goto aU
	}
	dT = m.G1
	A1 = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[83])))
	A2 = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[30])))
	A3 = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[1])))
	A4 = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[84])))
	cT = Fn4043(m, dT+736064, A1, A2, A3, A4)
	a = m.M
	if cT == 0 {
		av = e
		aw = e5
		ax = gd
		ay = t
		az = s
		aA = cS
		goto g
	}
	A5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = cT
	lJ = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = lJ
	ck = Fn4046(m, cS, d+52, -2147483647, lJ)
	a = m.M
	lK = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < lK {
		goto bf
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = lL
	if lL != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
bf:
	lM = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < lM {
		goto bg
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = lN
	if lN != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
bg:
	if ck == 0 {
		ak = e
		al = e5
		am = t
		an = s
		goto e
	}
	A6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	A7 = m.G11
	A8 = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(A8)+uint32(_consts[85])))
	if A6 != A7 {
		goto e2
	}
	A9 = m.Env.PyDict_SetItem(m, e, lO, ck)
	a = m.M
	lP = A9
e3:
	lQ = 0
	if lP < lQ {
		L = e
		N = e5
		O = t
		P = s
		Q = lQ
		R = ck
		goto c
	}
	lR = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < lR {
		goto bh
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = lS
	if lS != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
bh:
	lT = 203
	dU = m.G1
	Bb = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[86])))
	Bc = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[30])))
	Bd = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[1])))
	Be = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[87])))
	by = Fn4043(m, dU+736080, Bb, Bc, Bd, Be)
	a = m.M
	if by == 0 {
		ak = e
		al = lT
		am = t
		an = s
		goto e
	}
	Bf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, by)
	a = m.M
	Bg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Bh = m.G11
	Bi = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(Bi)+uint32(_consts[88])))
	if Bg != Bh {
		goto e4
	}
	Bj = m.Env.PyDict_SetItem(m, e, lU, by)
	a = m.M
	lV = Bj
e5:
	lW = 0
	if lV < lW {
		L = e
		N = lT
		O = t
		P = s
		Q = lW
		R = by
		goto c
	}
	lX = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < lX {
		goto bi
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = lY
	if lY != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
bi:
	lZ = 206
	dV = m.G1
	Bl = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[89])))
	Bm = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[30])))
	Bn = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[1])))
	Bo = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[90])))
	bz = Fn4043(m, dV+736096, Bl, Bm, Bn, Bo)
	a = m.M
	if bz == 0 {
		ak = e
		al = lZ
		am = t
		an = s
		goto e
	}
	Bp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bz)
	a = m.M
	Bq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Br = m.G11
	Bs = m.G1
	l1 = *(*int32)(unsafe.Add(a, uint32(Bs)+uint32(_consts[91])))
	if Bq != Br {
		goto e6
	}
	Bt = m.Env.PyDict_SetItem(m, e, l1, bz)
	a = m.M
	l2 = Bt
e7:
	l3 = 0
	if l2 < l3 {
		L = e
		N = lZ
		O = t
		P = s
		Q = l3
		R = bz
		goto c
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < l4 {
		goto bj
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = l5
	if l5 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
bj:
	l6 = m.G1
	Bv = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[61])))
	Bw = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[4])))
	cl = Fn4050(m, t, Bv, Bw, e, s, 1)
	a = m.M
	if cl != 0 {
		goto e8
	}
	vs = e
	vt = 84
	vu = t
	vv = s
	vw = 0
	goto aP
eQ:
	Ag = m.Env.PyObject_SetItem(m, e, la, ch)
	a = m.M
	lb = Ag
	goto eR
eT:
	Ar = m.Env.PyObject_SetItem(m, e, lh, a4)
	a = m.M
	li = Ar
	goto eU
eW:
	AE = m.Env.PyObject_SetItem(m, e, ls, cj)
	a = m.M
	lt = AE
	goto eX
eY:
	AO = m.Env.PyObject_SetItem(m, e, ly, bw)
	a = m.M
	lz = AO
	goto eZ
e0:
	AY = m.Env.PyObject_SetItem(m, e, lE, bx)
	a = m.M
	lF = AY
	goto e1
e2:
	Ba = m.Env.PyObject_SetItem(m, e, lO, ck)
	a = m.M
	lP = Ba
	goto e3
e4:
	Bk = m.Env.PyObject_SetItem(m, e, lU, by)
	a = m.M
	lV = Bk
	goto e5
e6:
	Bu = m.Env.PyObject_SetItem(m, e, l1, bz)
	a = m.M
	l2 = Bu
	goto e7
e8:
	Bx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cl)
	a = m.M
	l7 = 0
	l8 = m.G1
	By = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[1])))
	Bz = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[61])))
	BA = m.Env.PyDict_SetItem(m, By, Bz, cl)
	a = m.M
	if !(l7 <= BA) {
		L = e
		N = 84
		O = t
		P = s
		Q = l7
		R = cl
		goto c
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < l9 {
		goto bk
	}
	ma = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = ma
	if ma != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
bk:
	mb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < mb {
		goto bl
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = mc
	if mc != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bl:
	md = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < md {
		goto bm
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = me
	if me != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bm:
	mf = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < mf {
		goto bn
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = mg
	if mg != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bn:
	BB = m.G1
	BC = *(*int32)(unsafe.Add(a, uint32(BB)+uint32(_consts[61])))
	cU = Fn4044(m, BC)
	a = m.M
	if cU == 0 {
		b = 1
		c = 210
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cU
	U = m.Env.PyTuple_FromArray(m, d+48, int32(1))
	a = m.M
	if U == 0 {
		fb = 210
		fc = 0
		fd = cU
		goto P
	}
	mh = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < mh {
		goto bo
	}
	mi = mh + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = mi
	if mi != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
bo:
	mj = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < mj {
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = mj + 1
e9:
	e6 = 210
	w = Fn4047(m, U)
	a = m.M
	if w == 0 {
		ge = 0
		cs = e6
		ct = ge
		cu = U
		cv = U
		cw = ge
		cx = ge
		goto o
	}
	mk = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < mk {
		goto bp
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ml
	if ml != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bp:
	gf = 0
	B = Fn4048(m, gf, w)
	a = m.M
	if B == gf {
		hp = w
		hq = e6
		hr = U
		hs = gf
		goto L
	}
	gg = 0
	gh = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[92])))
	BD = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[30])))
	BE = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[93])))
	f = Fn4049(m, B, w, mm, mm, gg, BD, BE)
	a = m.M
	if f == gg {
		hd = w
		he = e6
		hf = U
		hg = B
		hh = gg
		goto Q
	}
	if w == U {
		goto fa
	}
	mn = 0
	BF = m.G1
	BG = m.Env.PyDict_SetItemString(m, f, BF+84701, U)
	a = m.M
	if BG < mn {
		L = w
		N = e6
		O = U
		P = B
		Q = mn
		R = f
		goto c
	}
fa:
	mo = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < mo {
		goto bq
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = mp
	if mp != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bq:
	dW = m.G1
	BH = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[94])))
	BI = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[30])))
	BJ = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[1])))
	BK = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[95])))
	bA = Fn4043(m, dW+736112, BH, BI, BJ, BK)
	a = m.M
	if bA == 0 {
		aD = w
		aE = 213
		aF = B
		aG = f
		goto h
	}
	BL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bA)
	a = m.M
	BM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	BN = m.G11
	BO = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(BO)+uint32(_consts[47])))
	if BM != BN {
		goto fb
	}
	BP = m.Env.PyDict_SetItem(m, f, mq, bA)
	a = m.M
	mr = BP
fc:
	ms = 0
	if ms <= mr {
		goto fd
	}
	aR = w
	aS = 213
	aT = bA
	aU = B
	aV = ms
	aW = f
	goto k
fb:
	BQ = m.Env.PyObject_SetItem(m, f, mq, bA)
	a = m.M
	mr = BQ
	goto fc
fd:
	mt = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < mt {
		goto br
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = mu
	if mu != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
br:
	dX = m.G1
	BR = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[96])))
	BS = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[30])))
	BT = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[1])))
	BU = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[97])))
	bB = Fn4043(m, dX+736128, BR, BS, BT, BU)
	a = m.M
	if bB == 0 {
		aD = w
		aE = 219
		aF = B
		aG = f
		goto h
	}
	BV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bB)
	a = m.M
	BW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	BX = m.G11
	BY = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(BY)+uint32(_consts[98])))
	if BW != BX {
		goto fe
	}
	BZ = m.Env.PyDict_SetItem(m, f, mv, bB)
	a = m.M
	mw = BZ
ff:
	mx = 0
	if mx <= mw {
		goto fg
	}
	aR = w
	aS = 219
	aT = bB
	aU = B
	aV = mx
	aW = f
	goto k
fe:
	B0 = m.Env.PyObject_SetItem(m, f, mv, bB)
	a = m.M
	mw = B0
	goto ff
fg:
	my = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < my {
		goto bs
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = mz
	if mz != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
bs:
	dY = m.G1
	B1 = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[99])))
	B2 = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[30])))
	B3 = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[1])))
	B4 = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[100])))
	a5 = Fn4043(m, dY+736144, B1, B2, B3, B4)
	a = m.M
	if a5 == 0 {
		aD = w
		aE = 238
		aF = B
		aG = f
		goto h
	}
	B5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a5)
	a = m.M
	B6 = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(B6)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(a5)+64)) = gi
	mA = *(*int32)(unsafe.Add(a, uint32(gi)))
	if 1073741823 < mA {
		goto fh
	}
	*(*int32)(unsafe.Add(a, uint32(gi))) = mA + 1
fh:
	B7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	B8 = m.G11
	B9 = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(B9)+uint32(_consts[68])))
	if B7 != B8 {
		goto fi
	}
	Ca = m.Env.PyDict_SetItem(m, f, mB, a5)
	a = m.M
	mC = Ca
fj:
	mD = 0
	if mD <= mC {
		goto fk
	}
	aR = w
	aS = 238
	aT = a5
	aU = B
	aV = mD
	aW = f
	goto k
fi:
	Cb = m.Env.PyObject_SetItem(m, f, mB, a5)
	a = m.M
	mC = Cb
	goto fj
fk:
	mE = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < mE {
		goto bt
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = mF
	if mF != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bt:
	dZ = m.G1
	Cc = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[101])))
	Cd = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[30])))
	Ce = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[1])))
	Cf = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[102])))
	bC = Fn4043(m, dZ+736160, Cc, Cd, Ce, Cf)
	a = m.M
	if bC == 0 {
		aD = w
		aE = 251
		aF = B
		aG = f
		goto h
	}
	Cg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bC)
	a = m.M
	Ch = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Ci = m.G11
	Cj = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(Cj)+uint32(_consts[71])))
	if Ch != Ci {
		goto fl
	}
	Ck = m.Env.PyDict_SetItem(m, f, mG, bC)
	a = m.M
	mH = Ck
fm:
	mI = 0
	if mI <= mH {
		goto fn
	}
	aR = w
	aS = 251
	aT = bC
	aU = B
	aV = mI
	aW = f
	goto k
fl:
	Cl = m.Env.PyObject_SetItem(m, f, mG, bC)
	a = m.M
	mH = Cl
	goto fm
fn:
	mJ = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < mJ {
		goto bu
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = mK
	if mK != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
bu:
	d0 = m.G1
	Cm = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[103])))
	Cn = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[30])))
	Co = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[1])))
	Cp = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[104])))
	a6 = Fn4043(m, d0+736176, Cm, Cn, Co, Cp)
	a = m.M
	if a6 == 0 {
		aD = w
		aE = 258
		aF = B
		aG = f
		goto h
	}
	Cq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a6)
	a = m.M
	Cr = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(Cr)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(a6)+64)) = gj
	mL = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < mL {
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(gj))) = mL + 1
fo:
	Cs = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Ct = m.G11
	Cu = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(Cu)+uint32(_consts[74])))
	if Cs != Ct {
		goto fp
	}
	Cv = m.Env.PyDict_SetItem(m, f, mM, a6)
	a = m.M
	mN = Cv
fq:
	mO = 0
	if mO <= mN {
		goto fr
	}
	aR = w
	aS = 258
	aT = a6
	aU = B
	aV = mO
	aW = f
	goto k
fp:
	Cw = m.Env.PyObject_SetItem(m, f, mM, a6)
	a = m.M
	mN = Cw
	goto fq
fr:
	mP = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < mP {
		goto bv
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = mQ
	if mQ != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bv:
	d1 = m.G1
	Cx = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[105])))
	Cy = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[30])))
	Cz = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[1])))
	CA = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[106])))
	bD = Fn4043(m, d1+736192, Cx, Cy, Cz, CA)
	a = m.M
	if bD == 0 {
		aD = w
		aE = 272
		aF = B
		aG = f
		goto h
	}
	CB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bD)
	a = m.M
	CC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	CD = m.G11
	CE = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(CE)+uint32(_consts[79])))
	if CC != CD {
		goto fs
	}
	CF = m.Env.PyDict_SetItem(m, f, mR, bD)
	a = m.M
	mS = CF
ft:
	mT = 0
	if mT <= mS {
		goto fu
	}
	aR = w
	aS = 272
	aT = bD
	aU = B
	aV = mT
	aW = f
	goto k
fs:
	CG = m.Env.PyObject_SetItem(m, f, mR, bD)
	a = m.M
	mS = CG
	goto ft
fu:
	mU = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < mU {
		goto bw
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = mV
	if mV != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
bw:
	d2 = m.G1
	CH = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[107])))
	CI = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[30])))
	CJ = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[1])))
	CK = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[108])))
	bE = Fn4043(m, d2+736208, CH, CI, CJ, CK)
	a = m.M
	if bE == 0 {
		aD = w
		aE = 276
		aF = B
		aG = f
		goto h
	}
	CL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bE)
	a = m.M
	CM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	CN = m.G11
	CO = m.G1
	mW = *(*int32)(unsafe.Add(a, uint32(CO)+uint32(_consts[85])))
	if CM != CN {
		goto fv
	}
	CP = m.Env.PyDict_SetItem(m, f, mW, bE)
	a = m.M
	mX = CP
fw:
	mY = 0
	if mY <= mX {
		goto fx
	}
	aR = w
	aS = 276
	aT = bE
	aU = B
	aV = mY
	aW = f
	goto k
fv:
	CQ = m.Env.PyObject_SetItem(m, f, mW, bE)
	a = m.M
	mX = CQ
	goto fw
fx:
	mZ = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < mZ {
		goto bx
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = m0
	if m0 != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
bx:
	gk = 0
	CR = m.G1
	CS = *(*int32)(unsafe.Add(a, uint32(CR)+uint32(_consts[92])))
	cm = Fn4050(m, B, CS, w, f, gk, gk)
	a = m.M
	if cm == 0 {
		g8 = w
		g9 = 210
		ha = gk
		hb = B
		hc = f
		goto R
	}
	CT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cm)
	a = m.M
	m1 = 0
	m2 = m.G1
	CU = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[1])))
	CV = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[92])))
	CW = m.Env.PyDict_SetItem(m, CU, CV, cm)
	a = m.M
	if !(m1 <= CW) {
		aR = w
		aS = 210
		aT = cm
		aU = B
		aV = m1
		aW = f
		goto k
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < m3 {
		goto by
	}
	m4 = m3 + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = m4
	if m4 != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
by:
	m5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < m5 {
		goto bz
	}
	m6 = m5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = m6
	if m6 != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bz:
	m7 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < m7 {
		goto bA
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = m8
	if m8 != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bA:
	m9 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < m9 {
		goto bB
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = na
	if na != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bB:
	CX = m.G1
	CY = *(*int32)(unsafe.Add(a, uint32(CX)+uint32(_consts[92])))
	cV = Fn4044(m, CY)
	a = m.M
	if cV == 0 {
		b = 1
		c = 281
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cV
	nb = 281
	nc = 0
	V = m.Env.PyTuple_FromArray(m, d+48, int32(1))
	a = m.M
	if V == 0 {
		nd = 0
		gG = cV
		gH = nb
		gI = nd
		gJ = nc
		gK = nd
		goto W
	}
	ne = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < ne {
		goto bC
	}
	nf = ne + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = nf
	if nf != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
bC:
	ng = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ng {
		goto fy
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ng + 1
fy:
	x = Fn4047(m, V)
	a = m.M
	if x == 0 {
		gG = V
		gH = nb
		gI = V
		gJ = nc
		gK = 0
		goto W
	}
	nh = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < nh {
		goto bD
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ni
	if ni != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bD:
	nj = 0
	C = Fn4048(m, nj, x)
	a = m.M
	if C == 0 {
		vB = 281
		vC = V
		vD = nj
		vE = x
		goto ek
	}
	nk = 0
	gl = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[109])))
	CZ = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[30])))
	C0 = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[110])))
	q = Fn4049(m, C, x, nl, nl, nk, CZ, C0)
	a = m.M
	if q == 0 {
		g8 = C
		g9 = 281
		ha = nk
		hb = V
		hc = x
		goto R
	}
	if x == V {
		goto fz
	}
	nm = 0
	C1 = m.G1
	C2 = m.Env.PyDict_SetItemString(m, q, C1+84701, V)
	a = m.M
	if !(nm <= C2) {
		aR = C
		aS = 281
		aT = q
		aU = V
		aV = nm
		aW = x
		goto k
	}
fz:
	nn = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < nn {
		goto bE
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = no
	if no != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bE:
	gm = 0
	G = m.Env.PyList_New(m, gm)
	a = m.M
	if G == 0 {
		dh = C
		di = 281
		dj = q
		dk = gm
		dl = 0
		dm = x
		goto p
	}
	np = 284
	d3 = m.G1
	C3 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[111])))
	C4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[30])))
	C5 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[1])))
	C6 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[112])))
	a7 = Fn4043(m, d3+736224, C3, C4, C5, C6)
	a = m.M
	if a7 == 0 {
		L = C
		N = np
		O = q
		P = G
		Q = gm
		R = x
		goto c
	}
	C7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a7)
	a = m.M
	C8 = m.Env.PyList_Append(m, G, a7)
	a = m.M
	C9 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	Da = m.G11
	Db = m.G1
	nq = *(*int32)(unsafe.Add(a, uint32(Db)+uint32(_consts[47])))
	if C9 != Da {
		goto fA
	}
	Dc = m.Env.PyDict_SetItem(m, q, nq, a7)
	a = m.M
	nr = Dc
fB:
	ns = 0
	if ns <= nr {
		goto fC
	}
	i = C
	j = np
	k = ns
	h = q
	l = G
	n = a7
	o = 0
	p = x
	goto b
fA:
	Dd = m.Env.PyObject_SetItem(m, q, nq, a7)
	a = m.M
	nr = Dd
	goto fB
fC:
	nt = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < nt {
		goto bF
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = nu
	if nu != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bF:
	nv = 289
	d4 = m.G1
	De = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[113])))
	Df = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[30])))
	Dg = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[1])))
	Dh = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[114])))
	aI = Fn4043(m, d4+736240, De, Df, Dg, Dh)
	a = m.M
	if aI == 0 {
		fk = nv
		goto E
	}
	Di = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aI)
	a = m.M
	Dj = m.Env.PyList_Append(m, G, aI)
	a = m.M
	Dk = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(Dk)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(aI)+64)) = gn
	nw = *(*int32)(unsafe.Add(a, uint32(gn)))
	if 1073741823 < nw {
		goto fD
	}
	*(*int32)(unsafe.Add(a, uint32(gn))) = nw + 1
fD:
	Dl = *(*int32)(unsafe.Add(a, uint32(q)+4))
	Dm = m.G11
	Dn = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(Dn)+uint32(_consts[68])))
	if Dl != Dm {
		goto fE
	}
	Do = m.Env.PyDict_SetItem(m, q, nx, aI)
	a = m.M
	ny = Do
fF:
	nz = 0
	if nz <= ny {
		goto fG
	}
	i = C
	j = nv
	k = nz
	h = q
	l = G
	n = aI
	o = 0
	p = x
	goto b
fE:
	Dp = m.Env.PyObject_SetItem(m, q, nx, aI)
	a = m.M
	ny = Dp
	goto fF
fG:
	nA = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < nA {
		goto bG
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = nB
	if nB != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bG:
	nC = 297
	d5 = m.G1
	Dq = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[115])))
	Dr = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[30])))
	Ds = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[1])))
	Dt = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[116])))
	a8 = Fn4043(m, d5+736256, Dq, Dr, Ds, Dt)
	a = m.M
	if a8 == 0 {
		fk = nC
		goto E
	}
	Du = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a8)
	a = m.M
	Dv = m.Env.PyList_Append(m, G, a8)
	a = m.M
	Dw = *(*int32)(unsafe.Add(a, uint32(q)+4))
	Dx = m.G11
	Dy = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(Dy)+uint32(_consts[71])))
	if Dw != Dx {
		goto fH
	}
	Dz = m.Env.PyDict_SetItem(m, q, nD, a8)
	a = m.M
	nE = Dz
fI:
	nF = 0
	if nF <= nE {
		goto fJ
	}
	i = C
	j = nC
	k = nF
	h = q
	l = G
	n = a8
	o = 0
	p = x
	goto b
fH:
	DA = m.Env.PyObject_SetItem(m, q, nD, a8)
	a = m.M
	nE = DA
	goto fI
fJ:
	nG = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < nG {
		goto bH
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = nH
	if nH != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bH:
	nI = 0
	gp = 303
	DB = m.G1
	DC = *(*int32)(unsafe.Add(a, uint32(DB)+uint32(_consts[26])))
	bF = Fn4044(m, DC)
	a = m.M
	if bF == 0 {
		nJ = 0
		i = C
		j = gp
		k = nI
		h = q
		l = G
		n = nJ
		o = nJ
		p = x
		goto b
	}
	DD = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(DD)+uint32(_consts[117])))
	DE = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	nL = *(*int32)(unsafe.Add(a, uint32(DE)+72))
	if nL == 0 {
		goto fK
	}
	DF = m.T0[nL].(func(*base.Module, int32, int32) int32)(m, bF, nK)
	a = m.M
	cn = DF
fL:
	if cn != 0 {
		goto fM
	}
	i = C
	j = gp
	k = nI
	h = q
	l = G
	n = bF
	o = 0
	p = x
	goto b
fK:
	DG = m.Env.PyObject_GetAttr(m, bF, nK)
	a = m.M
	cn = DG
	goto fL
fM:
	nM = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < nM {
		goto bI
	}
	nN = nM + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = nN
	if nN != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
bI:
	nO = 0
	DH = m.G1
	DI = *(*int32)(unsafe.Add(a, uint32(DH)+uint32(_consts[118])))
	nP = Fn4051(m, cn, DI)
	a = m.M
	if !(nO <= nP) {
		i = C
		j = gp
		k = 0
		h = q
		l = G
		n = nO
		o = cn
		p = x
		goto b
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < nQ {
		goto bJ
	}
	nR = nQ + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = nR
	if nR != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
bJ:
	if nP == 0 {
		goto fN
	}
	nS = 304
	d6 = m.G1
	DJ = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[119])))
	DK = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[30])))
	DL = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[1])))
	DM = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[120])))
	a9 = Fn4043(m, d6+736272, DJ, DK, DL, DM)
	a = m.M
	if a9 == 0 {
		fk = nS
		goto E
	}
	DN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a9)
	a = m.M
	DO = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(DO)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(a9)+64)) = gq
	nT = *(*int32)(unsafe.Add(a, uint32(gq)))
	if 1073741823 < nT {
		goto fO
	}
	*(*int32)(unsafe.Add(a, uint32(gq))) = nT + 1
fO:
	DP = *(*int32)(unsafe.Add(a, uint32(q)+4))
	DQ = m.G11
	DR = m.G1
	nU = *(*int32)(unsafe.Add(a, uint32(DR)+uint32(_consts[121])))
	if DP != DQ {
		goto fP
	}
	DS = m.Env.PyDict_SetItem(m, q, nU, a9)
	a = m.M
	nV = DS
fQ:
	nW = 0
	if nW <= nV {
		goto fR
	}
	i = C
	j = nS
	k = 0
	h = q
	l = G
	n = nW
	o = a9
	p = x
	goto b
v:
	n9 = 310
	d7 = m.G1
	D5 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[122])))
	D6 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[30])))
	D7 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[1])))
	D8 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[123])))
	ba = Fn4043(m, d7+736288, D5, D6, D7, D8)
	a = m.M
	if ba == 0 {
		fk = n9
		goto E
	}
	D9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ba)
	a = m.M
	Ea = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(Ea)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(ba)+64)) = gt
	oa = *(*int32)(unsafe.Add(a, uint32(gt)))
	if 1073741823 < oa {
		goto fS
	}
	*(*int32)(unsafe.Add(a, uint32(gt))) = oa + 1
fS:
	Eb = *(*int32)(unsafe.Add(a, uint32(q)+4))
	Ec = m.G11
	Ed = m.G1
	ob = *(*int32)(unsafe.Add(a, uint32(Ed)+uint32(_consts[25])))
	if Eb != Ec {
		goto fT
	}
	Ee = m.Env.PyDict_SetItem(m, q, ob, ba)
	a = m.M
	oc = Ee
fU:
	od = 0
	if od <= oc {
		goto fV
	}
	i = C
	j = n9
	k = od
	h = q
	l = G
	n = ba
	o = 0
	p = x
	goto b
bK:
	m.Env.X_Py_Dealloc(m, n8)
	a = m.M
	goto v
fN:
	gr = 0
	gs = 308
	DU = m.G1
	DV = *(*int32)(unsafe.Add(a, uint32(DU)+uint32(_consts[25])))
	bG = Fn4044(m, DV)
	a = m.M
	if bG == gr {
		L = C
		N = gs
		O = q
		P = G
		Q = gr
		R = x
		goto c
	}
	DW = m.G1
	nZ = *(*int32)(unsafe.Add(a, uint32(DW)+uint32(_consts[25])))
	DX = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	n0 = *(*int32)(unsafe.Add(a, uint32(DX)+72))
	if n0 == 0 {
		goto fW
	}
	DY = m.T0[n0].(func(*base.Module, int32, int32) int32)(m, bG, nZ)
	a = m.M
	bH = DY
fX:
	if bH != 0 {
		goto fY
	}
	i = C
	j = gs
	k = 0
	h = q
	l = G
	n = gr
	o = bG
	p = x
	goto b
fP:
	DT = m.Env.PyObject_SetItem(m, q, nU, a9)
	a = m.M
	nV = DT
	goto fQ
fR:
	nX = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < nX {
		goto v
	}
	nY = nX + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = nY
	if nY == 0 {
		n8 = a9
		goto bK
	}
	goto v
fW:
	DZ = m.Env.PyObject_GetAttr(m, bG, nZ)
	a = m.M
	bH = DZ
	goto fX
fY:
	n1 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < n1 {
		goto bL
	}
	n2 = n1 + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = n2
	if n2 != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
bL:
	D0 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	D1 = m.G11
	D2 = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(D2)+uint32(_consts[121])))
	if D0 != D1 {
		goto fZ
	}
	D3 = m.Env.PyDict_SetItem(m, q, n3, bH)
	a = m.M
	n4 = D3
f0:
	n5 = 0
	if n5 <= n4 {
		goto f1
	}
	i = C
	j = gs
	k = n5
	h = q
	l = G
	n = bH
	o = 0
	p = x
	goto b
fZ:
	D4 = m.Env.PyObject_SetItem(m, q, n3, bH)
	a = m.M
	n4 = D4
	goto f0
f1:
	n6 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < n6 {
		goto v
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = n7
	if n7 != 0 {
		goto v
	}
	n8 = bH
	goto bK
fT:
	Ef = m.Env.PyObject_SetItem(m, q, ob, ba)
	a = m.M
	oc = Ef
	goto fU
fV:
	oe = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < oe {
		goto bM
	}
	of = oe + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = of
	if of != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bM:
	gu = 0
	Eg = m.G1
	Eh = *(*int32)(unsafe.Add(a, uint32(Eg)+uint32(_consts[109])))
	bI = Fn4050(m, C, Eh, x, q, gu, gu)
	a = m.M
	if bI == 0 {
		L = C
		N = 281
		O = q
		P = G
		Q = gu
		R = x
		goto c
	}
	Ei = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bI)
	a = m.M
	Fn4052(m, G, bI)
	a = m.M
	og = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < og {
		goto bN
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = oh
	if oh != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bN:
	oi = 0
	oj = m.G1
	Ej = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[1])))
	Ek = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[109])))
	El = m.Env.PyDict_SetItem(m, Ej, Ek, bI)
	a = m.M
	if !(oi <= El) {
		ok = 0
		i = C
		j = 281
		k = oi
		h = q
		l = ok
		n = bI
		o = ok
		p = x
		goto b
	}
	ol = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < ol {
		goto bO
	}
	om = ol + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = om
	if om != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
bO:
	on = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < on {
		goto bP
	}
	oo = on + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = oo
	if oo != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bP:
	op = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < op {
		goto bQ
	}
	oq = op + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = oq
	if oq != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bQ:
	or = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < or {
		goto bR
	}
	os = or + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = os
	if os != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bR:
	Em = m.G1
	En = *(*int32)(unsafe.Add(a, uint32(Em)+uint32(_consts[92])))
	cW = Fn4044(m, En)
	a = m.M
	if cW == 0 {
		b = 1
		c = 330
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cW
	W = m.Env.PyTuple_FromArray(m, d+48, int32(1))
	a = m.M
	if W == 0 {
		dn = 330
		do = 0
		dp = cW
		goto t
	}
	ot = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < ot {
		goto bS
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = ou
	if ou != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
bS:
	ov = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ov {
		goto f2
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ov + 1
f2:
	E = Fn4047(m, W)
	a = m.M
	if E == 0 {
		aD = W
		aE = 330
		aF = 0
		aG = W
		goto h
	}
	ow = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ow {
		goto bT
	}
	ox = ow + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ox
	if ox != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bT:
	oy = 0
	I = Fn4048(m, oy, E)
	a = m.M
	if I == 0 {
		hp = W
		hq = 330
		hr = E
		hs = oy
		goto L
	}
	oz = 0
	gv = m.G1
	oA = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[124])))
	Eo = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[30])))
	Ep = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[125])))
	g = Fn4049(m, I, E, oA, oA, oz, Eo, Ep)
	a = m.M
	if g == 0 {
		gw = 0
		i = W
		j = 330
		k = oz
		h = E
		l = gw
		n = gw
		o = gw
		p = I
		goto b
	}
	if E == W {
		goto f3
	}
	oB = 0
	Eq = m.G1
	Er = m.Env.PyDict_SetItemString(m, g, Eq+84701, W)
	a = m.M
	if Er < oB {
		vk = W
		vl = oB
		goto aV
	}
f3:
	oC = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < oC {
		goto bU
	}
	oD = oC + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = oD
	if oD != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bU:
	oE = 0
	J = m.Env.PyList_New(m, oE)
	a = m.M
	if J != 0 {
		goto f4
	}
	pJ = 330
	pK = oE
	pL = E
	pM = g
	pN = I
f5:
	gD = 0
	i = gD
	j = pJ
	k = pK
	h = pL
	l = gD
	n = pM
	o = gD
	p = pN
	goto b
I:
	GB = m.G1
	GC = *(*int32)(unsafe.Add(a, uint32(GB)+uint32(_consts[25])))
	cZ = Fn4044(m, GC)
	a = m.M
	if cZ != 0 {
		goto f6
	}
	b = 1
	c = 421
	goto a
f7:
	if H == aa {
		goto f8
	}
	pO = 0
	FW = m.G1
	FX = m.Env.PyDict_SetItemString(m, y, FW+84701, aa)
	a = m.M
	if FX < pO {
		ev = e8
		ew = pO
		ex = T
		ey = y
		ez = H
		eA = aa
		goto u
	}
f8:
	pP = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < pP {
		goto bV
	}
	pQ = pP + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = pQ
	if pQ != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bV:
	pR = 0
	FY = m.G1
	FZ = *(*int32)(unsafe.Add(a, uint32(FY)+uint32(_consts[25])))
	bK = Fn4044(m, FZ)
	a = m.M
	if bK != 0 {
		goto f9
	}
	cs = 416
	ct = pR
	cu = T
	cv = y
	cw = H
	cx = 0
	goto o
f4:
	Es = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Et = m.G11
	Eu = m.G1
	oF = *(*int32)(unsafe.Add(a, uint32(Eu)+uint32(_consts[126])))
	if Es != Et {
		goto ga
	}
	Ev = m.G5
	Ew = m.Env.PyDict_SetItem(m, g, oF, Ev)
	a = m.M
	oG = Ew
gb:
	oH = 0
	if oH <= oG {
		goto gc
	}
	dh = J
	di = 332
	dj = E
	dk = g
	dl = oH
	dm = I
	goto p
ga:
	Ex = m.G5
	Ey = m.Env.PyObject_SetItem(m, g, oF, Ex)
	a = m.M
	oG = Ey
	goto gb
gc:
	Ez = *(*int32)(unsafe.Add(a, uint32(g)+4))
	EA = m.G11
	EB = m.G1
	oI = *(*int32)(unsafe.Add(a, uint32(EB)+uint32(_consts[127])))
	if Ez != EA {
		goto gd
	}
	EC = m.G5
	ED = m.Env.PyDict_SetItem(m, g, oI, EC)
	a = m.M
	oJ = ED
ge:
	oK = 0
	if oK <= oJ {
		goto gf
	}
	dh = J
	di = 333
	dj = E
	dk = g
	dl = oK
	dm = I
	goto p
gd:
	EE = m.G5
	EF = m.Env.PyObject_SetItem(m, g, oI, EE)
	a = m.M
	oJ = EF
	goto ge
gf:
	EG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	EH = m.G11
	EI = m.G1
	oL = *(*int32)(unsafe.Add(a, uint32(EI)+uint32(_consts[128])))
	if EG != EH {
		goto gg
	}
	EJ = m.G5
	EK = m.Env.PyDict_SetItem(m, g, oL, EJ)
	a = m.M
	oM = EK
gh:
	gx = 0
	if gx <= oM {
		goto gi
	}
	dh = J
	di = 334
	dj = E
	dk = g
	dl = gx
	dm = I
	goto p
gg:
	EL = m.G5
	EM = m.Env.PyObject_SetItem(m, g, oL, EL)
	a = m.M
	oM = EM
	goto gh
gi:
	oN = 336
	d8 = m.G1
	EN = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[129])))
	EO = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[30])))
	EP = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[1])))
	EQ = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[130])))
	bb = Fn4043(m, d8+736304, EN, EO, EP, EQ)
	a = m.M
	if bb == 0 {
		dh = J
		di = oN
		dj = E
		dk = g
		dl = gx
		dm = I
		goto p
	}
	ER = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bb)
	a = m.M
	ES = m.Env.PyList_Append(m, J, bb)
	a = m.M
	ET = *(*int32)(unsafe.Add(a, uint32(g)+4))
	EU = m.G11
	EV = m.G1
	oO = *(*int32)(unsafe.Add(a, uint32(EV)+uint32(_consts[47])))
	if ET != EU {
		goto gj
	}
	EW = m.Env.PyDict_SetItem(m, g, oO, bb)
	a = m.M
	oP = EW
gk:
	oQ = 0
	if oQ <= oP {
		goto gl
	}
	i = J
	j = oN
	k = oQ
	h = E
	l = bb
	n = g
	o = 0
	p = I
	goto b
gj:
	EX = m.Env.PyObject_SetItem(m, g, oO, bb)
	a = m.M
	oP = EX
	goto gk
gl:
	oR = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < oR {
		goto bW
	}
	oS = oR + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = oS
	if oS != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bW:
	oT = 340
	d9 = m.G1
	EY = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[131])))
	EZ = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[30])))
	E0 = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[1])))
	E1 = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[132])))
	aJ = Fn4043(m, d9+736320, EY, EZ, E0, E1)
	a = m.M
	if aJ == 0 {
		fj = oT
		goto F
	}
	E2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aJ)
	a = m.M
	E3 = m.Env.PyList_Append(m, J, aJ)
	a = m.M
	E4 = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(E4)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(aJ)+64)) = gy
	oU = *(*int32)(unsafe.Add(a, uint32(gy)))
	if 1073741823 < oU {
		goto gm
	}
	*(*int32)(unsafe.Add(a, uint32(gy))) = oU + 1
gm:
	E5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	E6 = m.G11
	E7 = m.G1
	oV = *(*int32)(unsafe.Add(a, uint32(E7)+uint32(_consts[68])))
	if E5 != E6 {
		goto gn
	}
	E8 = m.Env.PyDict_SetItem(m, g, oV, aJ)
	a = m.M
	oW = E8
gp:
	oX = 0
	if oX <= oW {
		goto gq
	}
	i = J
	j = oT
	k = oX
	h = E
	l = aJ
	n = g
	o = 0
	p = I
	goto b
gn:
	E9 = m.Env.PyObject_SetItem(m, g, oV, aJ)
	a = m.M
	oW = E9
	goto gp
gq:
	oY = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < oY {
		goto bX
	}
	oZ = oY + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = oZ
	if oZ != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bX:
	o0 = 351
	ea = m.G1
	Fa = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[133])))
	Fb = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[30])))
	Fc = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[1])))
	Fd = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[134])))
	bc = Fn4043(m, ea+736336, Fa, Fb, Fc, Fd)
	a = m.M
	if bc == 0 {
		fj = o0
		goto F
	}
	Fe = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bc)
	a = m.M
	Ff = m.Env.PyList_Append(m, J, bc)
	a = m.M
	Fg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Fh = m.G11
	Fi = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(Fi)+uint32(_consts[71])))
	if Fg != Fh {
		goto gr
	}
	Fj = m.Env.PyDict_SetItem(m, g, o1, bc)
	a = m.M
	o2 = Fj
gs:
	o3 = 0
	if o3 <= o2 {
		goto gt
	}
	i = J
	j = o0
	k = o3
	h = E
	l = bc
	n = g
	o = 0
	p = I
	goto b
gr:
	Fk = m.Env.PyObject_SetItem(m, g, o1, bc)
	a = m.M
	o2 = Fk
	goto gs
gt:
	o4 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < o4 {
		goto bY
	}
	o5 = o4 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = o5
	if o5 != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bY:
	o6 = 361
	eb = m.G1
	Fl = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[135])))
	Fm = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[30])))
	Fn = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[1])))
	Fo = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[136])))
	aK = Fn4043(m, eb+736352, Fl, Fm, Fn, Fo)
	a = m.M
	if aK == 0 {
		fj = o6
		goto F
	}
	Fp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aK)
	a = m.M
	Fq = m.Env.PyList_Append(m, J, aK)
	a = m.M
	Fr = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(Fr)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(aK)+64)) = gz
	o7 = *(*int32)(unsafe.Add(a, uint32(gz)))
	if 1073741823 < o7 {
		goto gu
	}
	*(*int32)(unsafe.Add(a, uint32(gz))) = o7 + 1
gu:
	Fs = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Ft = m.G11
	Fu = m.G1
	o8 = *(*int32)(unsafe.Add(a, uint32(Fu)+uint32(_consts[74])))
	if Fs != Ft {
		goto gv
	}
	Fv = m.Env.PyDict_SetItem(m, g, o8, aK)
	a = m.M
	o9 = Fv
gw:
	pa = 0
	if pa <= o9 {
		goto gx
	}
	i = J
	j = o6
	k = pa
	h = E
	l = aK
	n = g
	o = 0
	p = I
	goto b
gv:
	Fw = m.Env.PyObject_SetItem(m, g, o8, aK)
	a = m.M
	o9 = Fw
	goto gw
gx:
	pb = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < pb {
		goto bZ
	}
	pc = pb + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = pc
	if pc != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bZ:
	pd = 385
	ec = m.G1
	Fx = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[137])))
	Fy = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[30])))
	Fz = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[1])))
	FA = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[138])))
	bd = Fn4043(m, ec+736368, Fx, Fy, Fz, FA)
	a = m.M
	if bd == 0 {
		fj = pd
		goto F
	}
	FB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bd)
	a = m.M
	FC = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(FC)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(bd)+64)) = gA
	pe = *(*int32)(unsafe.Add(a, uint32(gA)))
	if 1073741823 < pe {
		goto gy
	}
	*(*int32)(unsafe.Add(a, uint32(gA))) = pe + 1
gy:
	FD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	FE = m.G11
	FF = m.G1
	pf = *(*int32)(unsafe.Add(a, uint32(FF)+uint32(_consts[25])))
	if FD != FE {
		goto gz
	}
	FG = m.Env.PyDict_SetItem(m, g, pf, bd)
	a = m.M
	pg = FG
gA:
	ph = 0
	if ph <= pg {
		goto gB
	}
	i = J
	j = pd
	k = ph
	h = E
	l = bd
	n = g
	o = 0
	p = I
	goto b
gz:
	FH = m.Env.PyObject_SetItem(m, g, pf, bd)
	a = m.M
	pg = FH
	goto gA
gB:
	pi = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < pi {
		goto b0
	}
	pj = pi + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = pj
	if pj != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
b0:
	e7 = 0
	FI = m.G1
	FJ = *(*int32)(unsafe.Add(a, uint32(FI)+uint32(_consts[124])))
	bJ = Fn4050(m, I, FJ, E, g, e7, e7)
	a = m.M
	if bJ == e7 {
		vk = J
		vl = e7
		goto aV
	}
	FK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bJ)
	a = m.M
	Fn4052(m, J, bJ)
	a = m.M
	pk = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < pk {
		goto b1
	}
	pl = pk + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = pl
	if pl != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
b1:
	pm = 0
	pn = m.G1
	FL = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[1])))
	FM = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[124])))
	FN = m.Env.PyDict_SetItem(m, FL, FM, bJ)
	a = m.M
	if !(pm <= FN) {
		ev = 330
		ew = pm
		ex = E
		ey = bJ
		ez = g
		eA = I
		goto u
	}
	po = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < po {
		goto b2
	}
	pp = po + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = pp
	if pp != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
b2:
	pq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < pq {
		goto b3
	}
	pr = pq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = pr
	if pr != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
b3:
	ps = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ps {
		goto b4
	}
	pt = ps + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = pt
	if pt != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
b4:
	pu = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < pu {
		goto b5
	}
	pv = pu + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = pv
	if pv != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
b5:
	FO = m.G1
	FP = *(*int32)(unsafe.Add(a, uint32(FO)+uint32(_consts[25])))
	cX = Fn4044(m, FP)
	a = m.M
	if cX == 0 {
		b = 1
		c = 412
		goto a
	}
	gB = 0
	FQ = m.G1
	FR = *(*int32)(unsafe.Add(a, uint32(FQ)+uint32(_consts[139])))
	pw = m.Env.PyObject_HasAttrWithError(m, cX, FR)
	a = m.M
	if pw == -1 {
		ao = 412
		ap = cX
		aq = 0
		ar = gB
		goto d
	}
	px = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < px {
		goto b6
	}
	py = px + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = py
	if py != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
b6:
	if pw == 0 {
		goto I
	}
	FS = m.G1
	FT = *(*int32)(unsafe.Add(a, uint32(FS)+uint32(_consts[124])))
	cY = Fn4044(m, FT)
	a = m.M
	if cY == 0 {
		b = 1
		c = 414
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cY
	pz = 414
	aa = m.Env.PyTuple_FromArray(m, d+48, int32(1))
	a = m.M
	if aa == 0 {
		vI = pz
		vJ = cY
		vK = gB
		goto aE
	}
	pA = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < pA {
		goto b7
	}
	pB = pA + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = pB
	if pB != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
b7:
	pC = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < pC {
		goto gC
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = pC + 1
gC:
	H = Fn4047(m, aa)
	a = m.M
	if H == 0 {
		vG = pz
		vH = gB
		hj = aa
		goto aG
	}
	pD = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < pD {
		goto b8
	}
	pE = pD + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = pE
	if pE != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
b8:
	pF = 0
	T = Fn4048(m, pF, H)
	a = m.M
	if T == 0 {
		pG = 0
		dq = 414
		dr = pF
		ds = pG
		dt = H
		du = pG
		dv = aa
		goto C
	}
	pH = 0
	e8 = 414
	gC = m.G1
	pI = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[140])))
	FU = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[30])))
	FV = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[141])))
	y = Fn4049(m, T, H, pI, pI, pH, FU, FV)
	a = m.M
	if y != 0 {
		goto f7
	}
	pJ = e8
	pK = pH
	pL = T
	pM = H
	pN = aa
	goto f5
f9:
	F0 = m.G1
	pS = *(*int32)(unsafe.Add(a, uint32(F0)+uint32(_consts[139])))
	F1 = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	pT = *(*int32)(unsafe.Add(a, uint32(F1)+72))
	if pT == 0 {
		goto gD
	}
	F2 = m.T0[pT].(func(*base.Module, int32, int32) int32)(m, bK, pS)
	a = m.M
	bL = F2
gE:
	if bL != 0 {
		goto gF
	}
	ev = 416
	ew = pR
	ex = T
	ey = y
	ez = H
	eA = bK
	goto u
gD:
	F3 = m.Env.PyObject_GetAttr(m, bK, pS)
	a = m.M
	bL = F3
	goto gE
gF:
	pU = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < pU {
		goto b9
	}
	pV = pU + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = pV
	if pV != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
b9:
	F4 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	F5 = m.G11
	F6 = m.G1
	pW = *(*int32)(unsafe.Add(a, uint32(F6)+uint32(_consts[126])))
	if F4 != F5 {
		goto gG
	}
	F7 = m.Env.PyDict_SetItem(m, y, pW, bL)
	a = m.M
	pX = F7
gH:
	pY = 0
	if pY <= pX {
		goto gI
	}
	av = bL
	aw = 416
	ax = pY
	ay = T
	az = y
	aA = H
	goto g
gG:
	F8 = m.Env.PyObject_SetItem(m, y, pW, bL)
	a = m.M
	pX = F8
	goto gH
gI:
	pZ = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < pZ {
		goto ca
	}
	p0 = pZ + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = p0
	if p0 != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
ca:
	p1 = 0
	F9 = m.G1
	Ga = *(*int32)(unsafe.Add(a, uint32(F9)+uint32(_consts[25])))
	bM = Fn4044(m, Ga)
	a = m.M
	if bM == 0 {
		cs = 417
		ct = p1
		cu = T
		cv = y
		cw = H
		cx = 0
		goto o
	}
	Gb = m.G1
	p2 = *(*int32)(unsafe.Add(a, uint32(Gb)+uint32(_consts[142])))
	Gc = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	p3 = *(*int32)(unsafe.Add(a, uint32(Gc)+72))
	if p3 == 0 {
		goto gJ
	}
	Gd = m.T0[p3].(func(*base.Module, int32, int32) int32)(m, bM, p2)
	a = m.M
	bN = Gd
gK:
	if bN != 0 {
		goto gL
	}
	av = bM
	aw = 417
	ax = p1
	ay = T
	az = y
	aA = H
	goto g
gJ:
	Ge = m.Env.PyObject_GetAttr(m, bM, p2)
	a = m.M
	bN = Ge
	goto gK
gL:
	p4 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < p4 {
		goto cb
	}
	p5 = p4 + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = p5
	if p5 != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
cb:
	Gf = *(*int32)(unsafe.Add(a, uint32(y)+4))
	Gg = m.G11
	Gh = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(Gh)+uint32(_consts[127])))
	if Gf != Gg {
		goto gM
	}
	Gi = m.Env.PyDict_SetItem(m, y, p6, bN)
	a = m.M
	p7 = Gi
gN:
	p8 = 0
	if p8 <= p7 {
		goto gO
	}
	ev = 417
	ew = p8
	ex = T
	ey = y
	ez = H
	eA = bN
	goto u
gM:
	Gj = m.Env.PyObject_SetItem(m, y, p6, bN)
	a = m.M
	p7 = Gj
	goto gN
gO:
	p9 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < p9 {
		goto cc
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = qa
	if qa != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
cc:
	qb = 0
	Gk = m.G1
	Gl = *(*int32)(unsafe.Add(a, uint32(Gk)+uint32(_consts[25])))
	bO = Fn4044(m, Gl)
	a = m.M
	if bO == 0 {
		cs = 418
		ct = qb
		cu = T
		cv = y
		cw = H
		cx = 0
		goto o
	}
	Gm = m.G1
	qc = *(*int32)(unsafe.Add(a, uint32(Gm)+uint32(_consts[143])))
	Gn = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	qd = *(*int32)(unsafe.Add(a, uint32(Gn)+72))
	if qd == 0 {
		goto gP
	}
	Go = m.T0[qd].(func(*base.Module, int32, int32) int32)(m, bO, qc)
	a = m.M
	bP = Go
gQ:
	if bP != 0 {
		goto gR
	}
	ev = 418
	ew = qb
	ex = T
	ey = y
	ez = H
	eA = bO
	goto u
gP:
	Gp = m.Env.PyObject_GetAttr(m, bO, qc)
	a = m.M
	bP = Gp
	goto gQ
gR:
	qe = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < qe {
		goto cd
	}
	qf = qe + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = qf
	if qf != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
cd:
	Gq = *(*int32)(unsafe.Add(a, uint32(y)+4))
	Gr = m.G11
	Gs = m.G1
	qg = *(*int32)(unsafe.Add(a, uint32(Gs)+uint32(_consts[128])))
	if Gq != Gr {
		goto gS
	}
	Gt = m.Env.PyDict_SetItem(m, y, qg, bP)
	a = m.M
	qh = Gt
gT:
	qi = 0
	if qi <= qh {
		goto gU
	}
	av = bP
	aw = 418
	ax = qi
	ay = T
	az = y
	aA = H
	goto g
gS:
	Gu = m.Env.PyObject_SetItem(m, y, qg, bP)
	a = m.M
	qh = Gu
	goto gT
gU:
	qj = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < qj {
		goto ce
	}
	qk = qj + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = qk
	if qk != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
ce:
	e9 = 0
	Gv = m.G1
	Gw = *(*int32)(unsafe.Add(a, uint32(Gv)+uint32(_consts[140])))
	co = Fn4050(m, T, Gw, H, y, e9, e9)
	a = m.M
	if co == e9 {
		vd = e8
		ve = e9
		vf = T
		vg = y
		vh = H
		goto aW
	}
	Gx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, co)
	a = m.M
	ql = 0
	qm = m.G1
	Gy = *(*int32)(unsafe.Add(a, uint32(qm)+uint32(_consts[1])))
	Gz = *(*int32)(unsafe.Add(a, uint32(qm)+uint32(_consts[140])))
	GA = m.Env.PyDict_SetItem(m, Gy, Gz, co)
	a = m.M
	if GA < ql {
		av = co
		aw = e8
		ax = ql
		ay = T
		az = y
		aA = H
		goto g
	}
	qn = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < qn {
		goto cf
	}
	qo = qn + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = qo
	if qo != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
cf:
	qp = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < qp {
		goto cg
	}
	qq = qp + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = qq
	if qq != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
cg:
	qr = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < qr {
		goto ch
	}
	qs = qr + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = qs
	if qs != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ch:
	qt = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < qt {
		goto I
	}
	qu = qt + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = qu
	if qu != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto I
f6:
	GD = m.G1
	GE = *(*int32)(unsafe.Add(a, uint32(GD)+uint32(_consts[63])))
	qv = m.Env.PyObject_HasAttrWithError(m, cZ, GE)
	a = m.M
	if qv == -1 {
		cz = 421
		cA = cZ
		cB = 0
		goto s
	}
	qw = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < qw {
		goto ci
	}
	qx = qw + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = qx
	if qx != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
ci:
	if qv == 0 {
		goto H
	}
	GF = m.G1
	GG = *(*int32)(unsafe.Add(a, uint32(GF)+uint32(_consts[25])))
	bQ = Fn4044(m, GG)
	a = m.M
	if bQ == 0 {
		b = 1
		c = 423
		goto a
	}
	GH = m.G1
	qy = *(*int32)(unsafe.Add(a, uint32(GH)+uint32(_consts[144])))
	GI = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	qz = *(*int32)(unsafe.Add(a, uint32(GI)+72))
	if qz == 0 {
		goto gV
	}
	GJ = m.T0[qz].(func(*base.Module, int32, int32) int32)(m, bQ, qy)
	a = m.M
	cp = GJ
gW:
	if cp == 0 {
		vc = bQ
		goto aX
	}
	qA = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < qA {
		goto cj
	}
	qB = qA + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = qB
	if qB != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
cj:
	c0 = m.Env.PyNumber_Invert(m, cp)
	a = m.M
	if c0 != 0 {
		goto gX
	}
	u9 = 423
	va = cp
	vb = 0
	goto aY
gV:
	GK = m.Env.PyObject_GetAttr(m, bQ, qy)
	a = m.M
	cp = GK
	goto gW
gX:
	qC = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < qC {
		goto ck
	}
	qD = qC + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = qD
	if qD != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
ck:
	qE = m.G1
	GL = *(*int32)(unsafe.Add(a, uint32(qE)+uint32(_consts[1])))
	GM = *(*int32)(unsafe.Add(a, uint32(qE)+uint32(_consts[145])))
	GN = m.Env.PyDict_SetItem(m, GL, GM, c0)
	a = m.M
	if GN < 0 {
		vc = c0
		goto aX
	}
	qF = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < qF {
		goto cl
	}
	qG = qF + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = qG
	if qG != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
cl:
	GO = m.G1
	GP = *(*int32)(unsafe.Add(a, uint32(GO)+uint32(_consts[25])))
	bR = Fn4044(m, GP)
	a = m.M
	if bR == 0 {
		b = 1
		c = 424
		goto a
	}
	GQ = m.G1
	qH = *(*int32)(unsafe.Add(a, uint32(GQ)+uint32(_consts[146])))
	GR = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	qI = *(*int32)(unsafe.Add(a, uint32(GR)+72))
	if qI == 0 {
		goto gY
	}
	GS = m.T0[qI].(func(*base.Module, int32, int32) int32)(m, bR, qH)
	a = m.M
	cq = GS
gZ:
	if cq == 0 {
		u8 = bR
		goto aZ
	}
	qJ = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < qJ {
		goto cm
	}
	qK = qJ + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = qK
	if qK != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
cm:
	c1 = m.Env.PyNumber_Invert(m, cq)
	a = m.M
	if c1 != 0 {
		goto g0
	}
	u9 = 424
	va = cq
	vb = 0
	goto aY
gY:
	GT = m.Env.PyObject_GetAttr(m, bR, qH)
	a = m.M
	cq = GT
	goto gZ
g0:
	qL = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < qL {
		goto cn
	}
	qM = qL + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = qM
	if qM != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
cn:
	qN = m.G1
	GU = *(*int32)(unsafe.Add(a, uint32(qN)+uint32(_consts[1])))
	GV = *(*int32)(unsafe.Add(a, uint32(qN)+uint32(_consts[147])))
	GW = m.Env.PyDict_SetItem(m, GU, GV, c1)
	a = m.M
	if GW < 0 {
		u8 = c1
		goto aZ
	}
	qO = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < qO {
		goto co
	}
	qP = qO + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = qP
	if qP != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
co:
	GX = m.G1
	GY = *(*int32)(unsafe.Add(a, uint32(GX)+uint32(_consts[124])))
	c2 = Fn4044(m, GY)
	a = m.M
	if c2 == 0 {
		b = 1
		c = 426
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = c2
	X = m.Env.PyTuple_FromArray(m, d+48, int32(1))
	a = m.M
	if X == 0 {
		cz = 426
		cA = c2
		cB = 0
		goto s
	}
	qQ = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < qQ {
		goto cp
	}
	qR = qQ + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = qR
	if qR != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
cp:
	qS = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < qS {
		goto g1
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = qS + 1
g1:
	fa = 426
	z = Fn4047(m, X)
	a = m.M
	if z == 0 {
		qT = 0
		vM = fa
		vN = qT
		vO = X
		vP = X
		vQ = qT
		goto ai
	}
	qU = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < qU {
		goto cq
	}
	qV = qU + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = qV
	if qV != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
cq:
	qW = 0
	D = Fn4048(m, qW, z)
	a = m.M
	if D != 0 {
		goto eK
	}
	qX = fa
	qY = qW
	qZ = X
	q0 = z
	goto eE
eH:
	Hg = m.Env.PyObject_GetAttr(m, bS, q8)
	a = m.M
	bT = Hg
	goto eI
eJ:
	ra = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ra {
		goto cr
	}
	rb = ra + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = rb
	if rb != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
cr:
	Hh = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Hi = m.G11
	Hj = m.G1
	rc = *(*int32)(unsafe.Add(a, uint32(Hj)+uint32(_consts[126])))
	if Hh != Hi {
		goto g2
	}
	Hk = m.Env.PyDict_SetItem(m, r, rc, bT)
	a = m.M
	rd = Hk
g3:
	re = 0
	if re <= rd {
		goto g4
	}
	i = r
	j = gM
	k = re
	h = K
	l = z
	n = D
	o = bT
	p = 0
	goto b
g2:
	Hl = m.Env.PyObject_SetItem(m, r, rc, bT)
	a = m.M
	rd = Hl
	goto g3
g4:
	rf = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < rf {
		goto cs
	}
	rg = rf + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = rg
	if rg != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
cs:
	gN = 0
	gO = 429
	Hm = m.G1
	Hn = *(*int32)(unsafe.Add(a, uint32(Hm)+uint32(_consts[25])))
	bU = Fn4044(m, Hn)
	a = m.M
	if bU == gN {
		av = r
		aw = gO
		ax = gN
		ay = K
		az = z
		aA = D
		goto g
	}
	Ho = m.G1
	rh = *(*int32)(unsafe.Add(a, uint32(Ho)+uint32(_consts[144])))
	Hp = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	ri = *(*int32)(unsafe.Add(a, uint32(Hp)+72))
	if ri == 0 {
		goto g5
	}
	Hq = m.T0[ri].(func(*base.Module, int32, int32) int32)(m, bU, rh)
	a = m.M
	bV = Hq
g6:
	if bV != 0 {
		goto g7
	}
	i = r
	j = gO
	k = gN
	h = K
	l = z
	n = D
	o = bU
	p = 0
	goto b
g5:
	Hr = m.Env.PyObject_GetAttr(m, bU, rh)
	a = m.M
	bV = Hr
	goto g6
g7:
	rj = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < rj {
		goto ct
	}
	rk = rj + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = rk
	if rk != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
ct:
	Hs = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Ht = m.G11
	Hu = m.G1
	rl = *(*int32)(unsafe.Add(a, uint32(Hu)+uint32(_consts[127])))
	if Hs != Ht {
		goto g8
	}
	Hv = m.Env.PyDict_SetItem(m, r, rl, bV)
	a = m.M
	rm = Hv
g9:
	rn = 0
	if rn <= rm {
		goto ha
	}
	i = r
	j = gO
	k = rn
	h = K
	l = z
	n = D
	o = 0
	p = bV
	goto b
g8:
	Hw = m.Env.PyObject_SetItem(m, r, rl, bV)
	a = m.M
	rm = Hw
	goto g9
ha:
	ro = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < ro {
		goto cu
	}
	rp = ro + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = rp
	if rp != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
cu:
	gP = 0
	gQ = 430
	Hx = m.G1
	Hy = *(*int32)(unsafe.Add(a, uint32(Hx)+uint32(_consts[25])))
	bW = Fn4044(m, Hy)
	a = m.M
	if bW == gP {
		av = r
		aw = gQ
		ax = gP
		ay = K
		az = z
		aA = D
		goto g
	}
	Hz = m.G1
	rq = *(*int32)(unsafe.Add(a, uint32(Hz)+uint32(_consts[146])))
	HA = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	rr = *(*int32)(unsafe.Add(a, uint32(HA)+72))
	if rr == 0 {
		goto hb
	}
	HB = m.T0[rr].(func(*base.Module, int32, int32) int32)(m, bW, rq)
	a = m.M
	bX = HB
hc:
	if bX != 0 {
		goto hd
	}
	i = r
	j = gQ
	k = gP
	h = K
	l = z
	n = D
	o = 0
	p = bW
	goto b
hb:
	HC = m.Env.PyObject_GetAttr(m, bW, rq)
	a = m.M
	bX = HC
	goto hc
hd:
	rs = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < rs {
		goto cv
	}
	rt = rs + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = rt
	if rt != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
cv:
	HD = *(*int32)(unsafe.Add(a, uint32(r)+4))
	HE = m.G11
	HF = m.G1
	ru = *(*int32)(unsafe.Add(a, uint32(HF)+uint32(_consts[128])))
	if HD != HE {
		goto he
	}
	HG = m.Env.PyDict_SetItem(m, r, ru, bX)
	a = m.M
	rv = HG
hf:
	rw = 0
	if rw <= rv {
		goto hg
	}
	i = r
	j = gQ
	k = rw
	h = K
	l = z
	n = D
	o = bX
	p = 0
	goto b
he:
	HH = m.Env.PyObject_SetItem(m, r, ru, bX)
	a = m.M
	rv = HH
	goto hf
hg:
	rx = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < rx {
		goto cw
	}
	ry = rx + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = ry
	if ry != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
cw:
	rz = 432
	ed = m.G1
	HI = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[148])))
	HJ = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[30])))
	HK = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[1])))
	HL = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[149])))
	bY = Fn4043(m, ed+736384, HI, HJ, HK, HL)
	a = m.M
	if bY == 0 {
		g7 = rz
		goto S
	}
	HM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bY)
	a = m.M
	HN = *(*int32)(unsafe.Add(a, uint32(r)+4))
	HO = m.G11
	HP = m.G1
	rA = *(*int32)(unsafe.Add(a, uint32(HP)+uint32(_consts[150])))
	if HN != HO {
		goto hh
	}
	HQ = m.Env.PyDict_SetItem(m, r, rA, bY)
	a = m.M
	rB = HQ
hi:
	rC = 0
	if rC <= rB {
		goto hj
	}
	i = r
	j = rz
	k = rC
	h = K
	l = z
	n = D
	o = bY
	p = 0
	goto b
hh:
	HR = m.Env.PyObject_SetItem(m, r, rA, bY)
	a = m.M
	rB = HR
	goto hi
hj:
	rD = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < rD {
		goto cx
	}
	rE = rD + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = rE
	if rE != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
cx:
	rF = 435
	ee = m.G1
	HS = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[151])))
	HT = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[30])))
	HU = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[1])))
	HV = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[152])))
	be = Fn4043(m, ee+736400, HS, HT, HU, HV)
	a = m.M
	if be == 0 {
		g7 = rF
		goto S
	}
	HW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, be)
	a = m.M
	HX = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(HX)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(be)+64)) = gR
	rG = *(*int32)(unsafe.Add(a, uint32(gR)))
	if 1073741823 < rG {
		goto hk
	}
	*(*int32)(unsafe.Add(a, uint32(gR))) = rG + 1
hk:
	HY = *(*int32)(unsafe.Add(a, uint32(r)+4))
	HZ = m.G11
	H0 = m.G1
	rH = *(*int32)(unsafe.Add(a, uint32(H0)+uint32(_consts[25])))
	if HY != HZ {
		goto hl
	}
	H1 = m.Env.PyDict_SetItem(m, r, rH, be)
	a = m.M
	rI = H1
hm:
	rJ = 0
	if rJ <= rI {
		goto hn
	}
	i = r
	j = rF
	k = rJ
	h = K
	l = z
	n = D
	o = be
	p = 0
	goto b
hl:
	H2 = m.Env.PyObject_SetItem(m, r, rH, be)
	a = m.M
	rI = H2
	goto hm
hn:
	rK = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < rK {
		goto cy
	}
	rL = rK + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = rL
	if rL != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
cy:
	rM = 465
	ef = m.G1
	H3 = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[153])))
	H4 = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[30])))
	H5 = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[1])))
	H6 = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[154])))
	bf = Fn4043(m, ef+736416, H3, H4, H5, H6)
	a = m.M
	if bf == 0 {
		g7 = rM
		goto S
	}
	H7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bf)
	a = m.M
	H8 = m.Env.PyList_Append(m, K, bf)
	a = m.M
	H9 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Ia = m.G11
	Ib = m.G1
	rN = *(*int32)(unsafe.Add(a, uint32(Ib)+uint32(_consts[79])))
	if H9 != Ia {
		goto ho
	}
	Ic = m.Env.PyDict_SetItem(m, r, rN, bf)
	a = m.M
	rO = Ic
hp:
	rP = 0
	if rP <= rO {
		goto hq
	}
	i = r
	j = rM
	k = rP
	h = K
	l = z
	n = D
	o = bf
	p = 0
	goto b
ho:
	Id = m.Env.PyObject_SetItem(m, r, rN, bf)
	a = m.M
	rO = Id
	goto hp
hq:
	rQ = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < rQ {
		goto cz
	}
	rR = rQ + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = rR
	if rR != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
cz:
	gS = 0
	Ie = m.G1
	If = *(*int32)(unsafe.Add(a, uint32(Ie)+uint32(_consts[64])))
	bZ = Fn4050(m, D, If, z, r, gS, gS)
	a = m.M
	if bZ == 0 {
		av = r
		aw = 426
		ax = gS
		ay = K
		az = z
		aA = D
		goto g
	}
	Ig = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bZ)
	a = m.M
	Fn4052(m, K, bZ)
	a = m.M
	rS = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < rS {
		goto cA
	}
	rT = rS + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = rT
	if rT != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
cA:
	rU = 0
	rV = m.G1
	Ih = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[1])))
	Ii = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[64])))
	Ij = m.Env.PyDict_SetItem(m, Ih, Ii, bZ)
	a = m.M
	if !(rU <= Ij) {
		ac = r
		ad = 426
		ae = 0
		af = z
		ag = D
		ah = bZ
		ai = rU
		goto f
	}
	rW = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < rW {
		goto cB
	}
	rX = rW + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = rX
	if rX != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
cB:
	rY = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < rY {
		goto cC
	}
	rZ = rY + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = rZ
	if rZ != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
cC:
	r0 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < r0 {
		goto cD
	}
	r1 = r0 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = r1
	if r1 != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
cD:
	r2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < r2 {
		goto H
	}
	r3 = r2 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = r3
	if r3 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto H
eF:
	gT = 0
	Im = m.G1
	In = *(*int32)(unsafe.Add(a, uint32(Im)+uint32(_consts[155])))
	r4 = m.Env.PyObject_HasAttrWithError(m, c3, In)
	a = m.M
	if r4 == -1 {
		fb = 470
		fc = gT
		fd = c3
		goto P
	}
	r5 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < r5 {
		goto cE
	}
	r6 = r5 + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = r6
	if r6 != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
cE:
	if r4 == 0 {
		goto G
	}
	Io = m.G1
	Ip = *(*int32)(unsafe.Add(a, uint32(Io)+uint32(_consts[124])))
	c4 = Fn4044(m, Ip)
	a = m.M
	if c4 == 0 {
		b = 1
		c = 472
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = c4
	r7 = 472
	ab = m.Env.PyTuple_FromArray(m, d+48, int32(1))
	a = m.M
	if ab != 0 {
		goto eA
	}
	fb = r7
	fc = gT
	fd = c4
	goto P
eC:
	sc = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < sc {
		goto cF
	}
	sd = sc + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = sd
	if sd != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
cF:
	se = 0
	aB = Fn4048(m, se, aj)
	a = m.M
	if aB != 0 {
		goto hr
	}
	sh = 0
	si = se
hs:
	sj = 0
	ac = aj
	ad = 472
	ae = sj
	af = sh
	ag = ab
	ah = sj
	ai = si
	goto f
ht:
	if aj == ab {
		goto hu
	}
	sk = 0
	Is = m.G1
	It = m.Env.PyDict_SetItemString(m, A, Is+84701, ab)
	a = m.M
	if It < sk {
		g5 = ab
		g6 = sk
		goto T
	}
hu:
	sl = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < sl {
		goto cG
	}
	sm = sl + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = sm
	if sm != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
cG:
	gV = 0
	aC = m.Env.PyList_New(m, gV)
	a = m.M
	if aC != 0 {
		goto hv
	}
	sn = 0
	u5 = sn
	u6 = sn
	u7 = gV
	goto a0
hr:
	sf = 0
	gU = m.G1
	sg = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[156])))
	Iq = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[30])))
	Ir = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[157])))
	A = Fn4049(m, aB, aj, sg, sg, sf, Iq, Ir)
	a = m.M
	if A != 0 {
		goto ht
	}
	sh = aB
	si = sf
	goto hs
hv:
	Iu = m.G1
	Iv = *(*int32)(unsafe.Add(a, uint32(Iu)+uint32(_consts[25])))
	b0 = Fn4044(m, Iv)
	a = m.M
	if b0 == 0 {
		df = 474
		dg = gV
		goto q
	}
	Iw = m.G1
	so = *(*int32)(unsafe.Add(a, uint32(Iw)+uint32(_consts[155])))
	Ix = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	sp = *(*int32)(unsafe.Add(a, uint32(Ix)+72))
	if sp == 0 {
		goto hw
	}
	Iy = m.T0[sp].(func(*base.Module, int32, int32) int32)(m, b0, so)
	a = m.M
	b1 = Iy
hx:
	if b1 != 0 {
		goto hy
	}
	g2 = 474
	g3 = 0
	g4 = b0
	goto U
hw:
	Iz = m.Env.PyObject_GetAttr(m, b0, so)
	a = m.M
	b1 = Iz
	goto hx
hy:
	sq = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < sq {
		goto cH
	}
	sr = sq + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = sr
	if sr != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
cH:
	IA = *(*int32)(unsafe.Add(a, uint32(A)+4))
	IB = m.G11
	IC = m.G1
	ss = *(*int32)(unsafe.Add(a, uint32(IC)+uint32(_consts[126])))
	if IA != IB {
		goto hz
	}
	ID = m.Env.PyDict_SetItem(m, A, ss, b1)
	a = m.M
	st = ID
hA:
	su = 0
	if su <= st {
		goto hB
	}
	ac = aj
	ad = 474
	ae = su
	af = aB
	ag = aC
	ah = A
	ai = b1
	goto f
hz:
	IE = m.Env.PyObject_SetItem(m, A, ss, b1)
	a = m.M
	st = IE
	goto hA
hB:
	sv = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < sv {
		goto cI
	}
	sw = sv + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = sw
	if sw != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
cI:
	sx = 475
	IF = m.G1
	IG = *(*int32)(unsafe.Add(a, uint32(IF)+uint32(_consts[25])))
	b2 = Fn4044(m, IG)
	a = m.M
	if b2 == 0 {
		g1 = sx
		goto V
	}
	IH = m.G1
	sy = *(*int32)(unsafe.Add(a, uint32(IH)+uint32(_consts[142])))
	II = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	sz = *(*int32)(unsafe.Add(a, uint32(II)+72))
	if sz == 0 {
		goto hC
	}
	IJ = m.T0[sz].(func(*base.Module, int32, int32) int32)(m, b2, sy)
	a = m.M
	b3 = IJ
hD:
	if b3 == 0 {
		df = sx
		dg = b2
		goto q
	}
	sA = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < sA {
		goto cJ
	}
	sB = sA + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = sB
	if sB != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
cJ:
	IL = *(*int32)(unsafe.Add(a, uint32(A)+4))
	IM = m.G11
	IN = m.G1
	sC = *(*int32)(unsafe.Add(a, uint32(IN)+uint32(_consts[127])))
	if IL != IM {
		goto hE
	}
	IO = m.Env.PyDict_SetItem(m, A, sC, b3)
	a = m.M
	sD = IO
hF:
	sE = 0
	if sE <= sD {
		goto hG
	}
	g2 = 475
	g3 = sE
	g4 = b3
	goto U
hC:
	IK = m.Env.PyObject_GetAttr(m, b2, sy)
	a = m.M
	b3 = IK
	goto hD
hE:
	IP = m.Env.PyObject_SetItem(m, A, sC, b3)
	a = m.M
	sD = IP
	goto hF
hG:
	sF = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < sF {
		goto cK
	}
	sG = sF + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = sG
	if sG != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
cK:
	IQ = m.G1
	IR = *(*int32)(unsafe.Add(a, uint32(IQ)+uint32(_consts[25])))
	b4 = Fn4044(m, IR)
	a = m.M
	if b4 == 0 {
		df = 476
		dg = 0
		goto q
	}
	IS = m.G1
	sH = *(*int32)(unsafe.Add(a, uint32(IS)+uint32(_consts[143])))
	IT = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	sI = *(*int32)(unsafe.Add(a, uint32(IT)+72))
	if sI == 0 {
		goto hH
	}
	IU = m.T0[sI].(func(*base.Module, int32, int32) int32)(m, b4, sH)
	a = m.M
	b5 = IU
hI:
	if b5 != 0 {
		goto hJ
	}
	g2 = 476
	g3 = 0
	g4 = b4
	goto U
hH:
	IV = m.Env.PyObject_GetAttr(m, b4, sH)
	a = m.M
	b5 = IV
	goto hI
hJ:
	sJ = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < sJ {
		goto cL
	}
	sK = sJ + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = sK
	if sK != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
cL:
	IW = *(*int32)(unsafe.Add(a, uint32(A)+4))
	IX = m.G11
	IY = m.G1
	sL = *(*int32)(unsafe.Add(a, uint32(IY)+uint32(_consts[128])))
	if IW != IX {
		goto hK
	}
	IZ = m.Env.PyDict_SetItem(m, A, sL, b5)
	a = m.M
	sM = IZ
hL:
	sN = 0
	if sN <= sM {
		goto hM
	}
	ac = aj
	ad = 476
	ae = sN
	af = aB
	ag = aC
	ah = A
	ai = b5
	goto f
hK:
	I0 = m.Env.PyObject_SetItem(m, A, sL, b5)
	a = m.M
	sM = I0
	goto hL
hM:
	sO = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < sO {
		goto cM
	}
	sP = sO + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = sP
	if sP != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
cM:
	sQ = 478
	eg = m.G1
	I1 = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[158])))
	I2 = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[30])))
	I3 = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[1])))
	I4 = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[159])))
	b6 = Fn4043(m, eg+736432, I1, I2, I3, I4)
	a = m.M
	if b6 == 0 {
		g1 = sQ
		goto V
	}
	I5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b6)
	a = m.M
	I6 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	I7 = m.G11
	I8 = m.G1
	sR = *(*int32)(unsafe.Add(a, uint32(I8)+uint32(_consts[150])))
	if I6 != I7 {
		goto hN
	}
	I9 = m.Env.PyDict_SetItem(m, A, sR, b6)
	a = m.M
	sS = I9
hO:
	if sS < 0 {
		df = sQ
		dg = b6
		goto q
	}
	sT = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < sT {
		goto cN
	}
	sU = sT + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = sU
	if sU != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
cN:
	sV = 481
	eh = m.G1
	Jb = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[160])))
	Jc = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[30])))
	Jd = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[1])))
	Je = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[161])))
	bg = Fn4043(m, eh+736448, Jb, Jc, Jd, Je)
	a = m.M
	if bg == 0 {
		g1 = sV
		goto V
	}
	Jf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bg)
	a = m.M
	Jg = m.Env.PyList_Append(m, aC, bg)
	a = m.M
	Jh = *(*int32)(unsafe.Add(a, uint32(A)+4))
	Ji = m.G11
	Jj = m.G1
	sW = *(*int32)(unsafe.Add(a, uint32(Jj)+uint32(_consts[79])))
	if Jh != Ji {
		goto hP
	}
	Jk = m.Env.PyDict_SetItem(m, A, sW, bg)
	a = m.M
	sX = Jk
hQ:
	if sX < 0 {
		df = sV
		dg = bg
		goto q
	}
	sY = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < sY {
		goto cO
	}
	sZ = sY + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = sZ
	if sZ != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
cO:
	fe = 0
	Jm = m.G1
	Jn = *(*int32)(unsafe.Add(a, uint32(Jm)+uint32(_consts[156])))
	b7 = Fn4050(m, aB, Jn, aj, A, fe, fe)
	a = m.M
	if b7 == fe {
		g5 = aC
		g6 = fe
		goto T
	}
	Jo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b7)
	a = m.M
	Fn4052(m, aC, b7)
	a = m.M
	s0 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < s0 {
		goto cP
	}
	s1 = s0 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = s1
	if s1 != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
cP:
	s2 = 0
	s3 = m.G1
	Jp = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[1])))
	Jq = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[156])))
	Jr = m.Env.PyDict_SetItem(m, Jp, Jq, b7)
	a = m.M
	if s2 <= Jr {
		goto hR
	}
	g5 = s2
	g6 = b7
	goto T
hN:
	Ja = m.Env.PyObject_SetItem(m, A, sR, b6)
	a = m.M
	sS = Ja
	goto hO
hP:
	Jl = m.Env.PyObject_SetItem(m, A, sW, bg)
	a = m.M
	sX = Jl
	goto hQ
hR:
	s4 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < s4 {
		goto cQ
	}
	s5 = s4 + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = s5
	if s5 != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
cQ:
	s6 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < s6 {
		goto cR
	}
	s7 = s6 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = s7
	if s7 != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
cR:
	s8 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < s8 {
		goto cS
	}
	s9 = s8 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = s9
	if s9 != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
cS:
	ta = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ta {
		goto G
	}
	tb = ta + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = tb
	if tb != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	goto G
ez:
	gW = 0
	Ju = m.G1
	Jv = *(*int32)(unsafe.Add(a, uint32(Ju)+uint32(_consts[162])))
	tc = m.Env.PyObject_HasAttrWithError(m, c5, Jv)
	a = m.M
	if tc == -1 {
		aD = c5
		aE = 486
		aF = 0
		aG = gW
		goto h
	}
	td = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < td {
		goto cT
	}
	te = td + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = te
	if te != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
cT:
	if tc == 0 {
		goto J
	}
	Jw = m.G1
	Jx = *(*int32)(unsafe.Add(a, uint32(Jw)+uint32(_consts[92])))
	c6 = Fn4044(m, Jx)
	a = m.M
	if c6 != 0 {
		goto hS
	}
	b = 1
	c = 488
	goto a
cU:
	ac = aL
	ad = 488
	ae = u1
	af = u2
	ag = u3
	ah = at
	ai = u4
	goto f
K:
	u1 = 0
	u2 = fg
	u3 = fh
	u4 = fi
	goto cU
r:
	ac = aL
	ad = dd
	ae = 0
	af = au
	ag = de
	ah = at
	ai = v
	goto f
w:
	u0 = 0
	ac = aL
	ad = eu
	ae = u0
	af = au
	ag = u0
	ah = at
	ai = v
	goto f
J:
	eo = m.G1
	KM = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[163])))
	KN = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[30])))
	KO = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[1])))
	KP = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[164])))
	cr = Fn4043(m, eo+736560, KM, KN, KO, KP)
	a = m.M
	if cr != 0 {
		goto hT
	}
	b = 1
	c = 568
	goto a
hS:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = c6
	tf = 488
	Y = m.Env.PyTuple_FromArray(m, d+48, int32(1))
	a = m.M
	if Y == 0 {
		aD = c6
		aE = tf
		aF = 0
		aG = gW
		goto h
	}
	tg = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < tg {
		goto cV
	}
	th = tg + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = th
	if th != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
cV:
	ti = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ti {
		goto hU
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ti + 1
hU:
	at = Fn4047(m, Y)
	a = m.M
	if at == 0 {
		aD = Y
		aE = tf
		aF = Y
		aG = gW
		goto h
	}
	tj = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < tj {
		goto cW
	}
	tk = tj + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = tk
	if tk != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
cW:
	tl = 0
	aL = Fn4048(m, tl, at)
	a = m.M
	if aL == 0 {
		dw = 488
		dx = tl
		dy = Y
		dz = 0
		dA = at
		goto A
	}
	tm = 0
	gX = m.G1
	tn = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[165])))
	Jy = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[30])))
	Jz = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[166])))
	v = Fn4049(m, aL, at, tn, tn, tm, Jy, Jz)
	a = m.M
	if v == 0 {
		fg = Y
		fh = tm
		fi = 0
		goto K
	}
	if at == Y {
		goto hV
	}
	to = 0
	JA = m.G1
	JB = m.Env.PyDict_SetItemString(m, v, JA+84701, Y)
	a = m.M
	if JB < to {
		fg = Y
		fh = to
		fi = v
		goto K
	}
hV:
	tp = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < tp {
		goto cX
	}
	tq = tp + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = tq
	if tq != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
cX:
	gY = 0
	au = m.Env.PyList_New(m, gY)
	a = m.M
	if au == 0 {
		fg = 0
		fh = gY
		fi = v
		goto K
	}
	tr = 491
	ei = m.G1
	JC = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[167])))
	JD = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[30])))
	JE = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[1])))
	JF = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[168])))
	bh = Fn4043(m, ei+736464, JC, JD, JE, JF)
	a = m.M
	if bh == 0 {
		dd = tr
		de = gY
		goto r
	}
	JG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bh)
	a = m.M
	JH = m.Env.PyList_Append(m, au, bh)
	a = m.M
	JI = *(*int32)(unsafe.Add(a, uint32(v)+4))
	JJ = m.G11
	JK = m.G1
	ts = *(*int32)(unsafe.Add(a, uint32(JK)+uint32(_consts[47])))
	if JI != JJ {
		goto hW
	}
	JL = m.Env.PyDict_SetItem(m, v, ts, bh)
	a = m.M
	tt = JL
hX:
	if 0 <= tt {
		goto hY
	}
	ac = aL
	ad = tr
	ae = 0
	af = au
	ag = bh
	ah = at
	ai = v
	goto f
hW:
	JM = m.Env.PyObject_SetItem(m, v, ts, bh)
	a = m.M
	tt = JM
	goto hX
hY:
	tu = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < tu {
		goto cY
	}
	tv = tu + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = tv
	if tv != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
cY:
	tw = 496
	ej = m.G1
	JN = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[169])))
	JO = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[30])))
	JP = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[1])))
	JQ = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[170])))
	b8 = Fn4043(m, ej+736480, JN, JO, JP, JQ)
	a = m.M
	if b8 == 0 {
		eu = tw
		goto w
	}
	JR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b8)
	a = m.M
	JS = *(*int32)(unsafe.Add(a, uint32(v)+4))
	JT = m.G11
	JU = m.G1
	tx = *(*int32)(unsafe.Add(a, uint32(JU)+uint32(_consts[150])))
	if JS != JT {
		goto hZ
	}
	JV = m.Env.PyDict_SetItem(m, v, tx, b8)
	a = m.M
	ty = JV
h0:
	if ty < 0 {
		dd = tw
		de = b8
		goto r
	}
	tz = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < tz {
		goto cZ
	}
	tA = tz + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = tA
	if tA != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
cZ:
	tB = 499
	ek = m.G1
	JX = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[171])))
	JY = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[30])))
	JZ = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[1])))
	J0 = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[172])))
	aM = Fn4043(m, ek+736496, JX, JY, JZ, J0)
	a = m.M
	if aM == 0 {
		eu = tB
		goto w
	}
	J1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aM)
	a = m.M
	J2 = m.Env.PyList_Append(m, au, aM)
	a = m.M
	J3 = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(J3)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(aM)+64)) = gZ
	tC = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if 1073741823 < tC {
		goto h1
	}
	*(*int32)(unsafe.Add(a, uint32(gZ))) = tC + 1
h1:
	J4 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	J5 = m.G11
	J6 = m.G1
	tD = *(*int32)(unsafe.Add(a, uint32(J6)+uint32(_consts[68])))
	if J4 != J5 {
		goto h2
	}
	J7 = m.Env.PyDict_SetItem(m, v, tD, aM)
	a = m.M
	tE = J7
h3:
	if tE < 0 {
		dd = tB
		de = aM
		goto r
	}
	tF = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < tF {
		goto c0
	}
	tG = tF + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = tG
	if tG != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
c0:
	tH = 517
	el = m.G1
	J9 = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[173])))
	Ka = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[30])))
	Kb = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[1])))
	Kc = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[174])))
	bi = Fn4043(m, el+736512, J9, Ka, Kb, Kc)
	a = m.M
	if bi == 0 {
		eu = tH
		goto w
	}
	Kd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bi)
	a = m.M
	Ke = m.Env.PyList_Append(m, au, bi)
	a = m.M
	Kf = *(*int32)(unsafe.Add(a, uint32(v)+4))
	Kg = m.G11
	Kh = m.G1
	tI = *(*int32)(unsafe.Add(a, uint32(Kh)+uint32(_consts[71])))
	if Kf != Kg {
		goto h4
	}
	Ki = m.Env.PyDict_SetItem(m, v, tI, bi)
	a = m.M
	tJ = Ki
h5:
	if tJ < 0 {
		dd = tH
		de = bi
		goto r
	}
	tK = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < tK {
		goto c1
	}
	tL = tK + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = tL
	if tL != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
c1:
	tM = 540
	em = m.G1
	Kk = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[175])))
	Kl = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[30])))
	Km = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[1])))
	Kn = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[176])))
	bj = Fn4043(m, em+736528, Kk, Kl, Km, Kn)
	a = m.M
	if bj == 0 {
		eu = tM
		goto w
	}
	Ko = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bj)
	a = m.M
	Kp = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(Kp)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(bj)+64)) = g0
	tN = *(*int32)(unsafe.Add(a, uint32(g0)))
	if 1073741823 < tN {
		goto h6
	}
	*(*int32)(unsafe.Add(a, uint32(g0))) = tN + 1
h6:
	Kq = *(*int32)(unsafe.Add(a, uint32(v)+4))
	Kr = m.G11
	Ks = m.G1
	tO = *(*int32)(unsafe.Add(a, uint32(Ks)+uint32(_consts[25])))
	if Kq != Kr {
		goto h7
	}
	Kt = m.Env.PyDict_SetItem(m, v, tO, bj)
	a = m.M
	tP = Kt
h8:
	if tP < 0 {
		dd = tM
		de = bj
		goto r
	}
	tQ = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < tQ {
		goto c2
	}
	tR = tQ + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = tR
	if tR != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
c2:
	tS = 563
	en = m.G1
	Kv = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[177])))
	Kw = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[30])))
	Kx = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[1])))
	Ky = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[178])))
	bk = Fn4043(m, en+736544, Kv, Kw, Kx, Ky)
	a = m.M
	if bk == 0 {
		eu = tS
		goto w
	}
	Kz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bk)
	a = m.M
	KA = m.Env.PyList_Append(m, au, bk)
	a = m.M
	KB = *(*int32)(unsafe.Add(a, uint32(v)+4))
	KC = m.G11
	KD = m.G1
	tT = *(*int32)(unsafe.Add(a, uint32(KD)+uint32(_consts[79])))
	if KB != KC {
		goto h9
	}
	KE = m.Env.PyDict_SetItem(m, v, tT, bk)
	a = m.M
	tU = KE
ia:
	if tU < 0 {
		dd = tS
		de = bk
		goto r
	}
	tV = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < tV {
		goto c3
	}
	tW = tV + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = tW
	if tW != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
c3:
	ff = 0
	KG = m.G1
	KH = *(*int32)(unsafe.Add(a, uint32(KG)+uint32(_consts[165])))
	b9 = Fn4050(m, aL, KH, at, v, ff, ff)
	a = m.M
	if b9 == ff {
		fg = au
		fh = ff
		fi = v
		goto K
	}
	KI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b9)
	a = m.M
	Fn4052(m, au, b9)
	a = m.M
	tX = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < tX {
		goto c4
	}
	tY = tX + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = tY
	if tY != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
c4:
	tZ = 0
	t0 = m.G1
	KJ = *(*int32)(unsafe.Add(a, uint32(t0)+uint32(_consts[1])))
	KK = *(*int32)(unsafe.Add(a, uint32(t0)+uint32(_consts[165])))
	KL = m.Env.PyDict_SetItem(m, KJ, KK, b9)
	a = m.M
	if tZ <= KL {
		goto ib
	}
	u1 = 0
	u2 = tZ
	u3 = b9
	u4 = v
	goto cU
hZ:
	JW = m.Env.PyObject_SetItem(m, v, tx, b8)
	a = m.M
	ty = JW
	goto h0
h2:
	J8 = m.Env.PyObject_SetItem(m, v, tD, aM)
	a = m.M
	tE = J8
	goto h3
h4:
	Kj = m.Env.PyObject_SetItem(m, v, tI, bi)
	a = m.M
	tJ = Kj
	goto h5
h7:
	Ku = m.Env.PyObject_SetItem(m, v, tO, bj)
	a = m.M
	tP = Ku
	goto h8
h9:
	KF = m.Env.PyObject_SetItem(m, v, tT, bk)
	a = m.M
	tU = KF
	goto ia
ib:
	t1 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < t1 {
		goto c5
	}
	t2 = t1 + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = t2
	if t2 != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
c5:
	t3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < t3 {
		goto c6
	}
	t4 = t3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = t4
	if t4 != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
c6:
	t5 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < t5 {
		goto c7
	}
	t6 = t5 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = t6
	if t6 != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
c7:
	t7 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < t7 {
		goto J
	}
	t8 = t7 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = t8
	if t8 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	goto J
hT:
	KQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cr)
	a = m.M
	t9 = m.G1
	KR = *(*int32)(unsafe.Add(a, uint32(t9)+uint32(_consts[1])))
	KS = *(*int32)(unsafe.Add(a, uint32(t9)+uint32(_consts[163])))
	KT = m.Env.PyDict_SetItem(m, KR, KS, cr)
	a = m.M
	if !(0 <= KT) {
		aX = 568
		aY = cr
		goto m
	}
	ua = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < ua {
		goto c8
	}
	ub = ua + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = ub
	if ub != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
c8:
	uc = 594
	KU = m.G1
	KV = *(*int32)(unsafe.Add(a, uint32(KU)+uint32(_consts[163])))
	ep = Fn4044(m, KV)
	a = m.M
	if ep == 0 {
		b = 1
		c = uc
		goto a
	}
	ud = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ud
	KW = m.G1
	KX = *(*int32)(unsafe.Add(a, uint32(KW)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = KX
	aN = Fn4046(m, ep, d+52, -2147483647, ud)
	a = m.M
	ue = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < ue {
		goto c9
	}
	uf = ue + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = uf
	if uf != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
c9:
	if aN == 0 {
		b = 1
		c = uc
		goto a
	}
	KY = m.G9
	if aN == KY {
		goto da
	}
	KZ = m.G10
	if aN == KZ {
		goto da
	}
	K0 = m.G5
	if aN != K0 {
		goto ic
	}
da:
	K1 = m.G9
	uh = base.B2i32(aN == K1)
id:
	ui = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ui {
		goto db
	}
	uj = ui + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = uj
	if uj != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
db:
	if uh == 0 {
		goto ie
	}
	K2 = m.G1
	K3 = *(*int32)(unsafe.Add(a, uint32(K2)+uint32(_consts[165])))
	c7 = Fn4044(m, K3)
	a = m.M
	if c7 != 0 {
		goto ig
	}
	b = 1
	c = 595
	goto a
ic:
	ug = m.Env.PyObject_IsTrue(m, aN)
	a = m.M
	if 0 <= ug {
		uh = ug
		goto id
	}
	bl = 594
	bm = aN
	goto n
i:
	dc = m.Env.PyDict_New(m)
	a = m.M
	if dc == 0 {
		goto j
	}
	uX = m.G1
	LP = *(*int32)(unsafe.Add(a, uint32(uX)+uint32(_consts[1])))
	LQ = *(*int32)(unsafe.Add(a, uint32(uX)+uint32(_consts[179])))
	LR = m.Env.PyDict_SetItem(m, LP, LQ, dc)
	a = m.M
	if 0 <= LR {
		goto ih
	}
	aX = 1
	aY = dc
	goto m
x:
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
	goto i
ie:
	un = 596
	K7 = m.G1
	K8 = *(*int32)(unsafe.Add(a, uint32(K7)+uint32(_consts[163])))
	eq = Fn4044(m, K8)
	a = m.M
	if eq != 0 {
		goto ii
	}
	b = 1
	c = un
	goto a
ig:
	uk = m.G1
	K4 = *(*int32)(unsafe.Add(a, uint32(uk)+uint32(_consts[1])))
	K5 = *(*int32)(unsafe.Add(a, uint32(uk)+uint32(_consts[180])))
	K6 = m.Env.PyDict_SetItem(m, K4, K5, c7)
	a = m.M
	if !(0 <= K6) {
		aX = 595
		aY = c7
		goto m
	}
	ul = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < ul {
		goto i
	}
	um = ul + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = um
	if um == 0 {
		et = c7
		goto x
	}
	goto i
ii:
	uo = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = uo
	K9 = m.G1
	La = *(*int32)(unsafe.Add(a, uint32(K9)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = La
	aO = Fn4046(m, eq, d+52, -2147483647, uo)
	a = m.M
	up = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < up {
		goto dc
	}
	uq = up + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = uq
	if uq != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
dc:
	if aO == 0 {
		b = 1
		c = un
		goto a
	}
	Lb = m.G9
	if aO == Lb {
		goto dd
	}
	Lc = m.G10
	if aO == Lc {
		goto dd
	}
	Ld = m.G5
	if aO != Ld {
		goto ij
	}
dd:
	Le = m.G9
	us = base.B2i32(aO == Le)
ik:
	ut = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ut {
		goto de
	}
	uu = ut + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = uu
	if uu != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
de:
	if us == 0 {
		goto il
	}
	Lf = m.G1
	Lg = *(*int32)(unsafe.Add(a, uint32(Lf)+uint32(_consts[64])))
	c8 = Fn4044(m, Lg)
	a = m.M
	if c8 != 0 {
		goto im
	}
	b = 1
	c = 597
	goto a
ij:
	ur = m.Env.PyObject_IsTrue(m, aO)
	a = m.M
	if 0 <= ur {
		us = ur
		goto ik
	}
	bl = 596
	bm = aO
	goto n
il:
	uy = 598
	Lk = m.G1
	Ll = *(*int32)(unsafe.Add(a, uint32(Lk)+uint32(_consts[163])))
	er = Fn4044(m, Ll)
	a = m.M
	if er != 0 {
		goto in
	}
	b = 1
	c = uy
	goto a
im:
	uv = m.G1
	Lh = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[1])))
	Li = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[180])))
	Lj = m.Env.PyDict_SetItem(m, Lh, Li, c8)
	a = m.M
	if !(0 <= Lj) {
		aX = 597
		aY = c8
		goto m
	}
	uw = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < uw {
		goto i
	}
	ux = uw + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = ux
	if ux == 0 {
		et = c8
		goto x
	}
	goto i
in:
	uz = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = uz
	Lm = m.G1
	Ln = *(*int32)(unsafe.Add(a, uint32(Lm)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = Ln
	aP = Fn4046(m, er, d+52, -2147483647, uz)
	a = m.M
	uA = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < uA {
		goto df
	}
	uB = uA + -1
	*(*int32)(unsafe.Add(a, uint32(er))) = uB
	if uB != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
df:
	if aP == 0 {
		b = 1
		c = uy
		goto a
	}
	Lo = m.G9
	if aP == Lo {
		goto dg
	}
	Lp = m.G10
	if aP == Lp {
		goto dg
	}
	Lq = m.G5
	if aP != Lq {
		goto io
	}
dg:
	Lr = m.G9
	uD = base.B2i32(aP == Lr)
ip:
	uE = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < uE {
		goto dh
	}
	uF = uE + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = uF
	if uF != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
dh:
	if uD == 0 {
		goto iq
	}
	Ls = m.G1
	Lt = *(*int32)(unsafe.Add(a, uint32(Ls)+uint32(_consts[156])))
	c9 = Fn4044(m, Lt)
	a = m.M
	if c9 != 0 {
		goto ir
	}
	b = 1
	c = 599
	goto a
io:
	uC = m.Env.PyObject_IsTrue(m, aP)
	a = m.M
	if 0 <= uC {
		uD = uC
		goto ip
	}
	bl = 598
	bm = aP
	goto n
iq:
	uJ = 600
	Lx = m.G1
	Ly = *(*int32)(unsafe.Add(a, uint32(Lx)+uint32(_consts[163])))
	es = Fn4044(m, Ly)
	a = m.M
	if es != 0 {
		goto is
	}
	b = 1
	c = uJ
	goto a
ir:
	uG = m.G1
	Lu = *(*int32)(unsafe.Add(a, uint32(uG)+uint32(_consts[1])))
	Lv = *(*int32)(unsafe.Add(a, uint32(uG)+uint32(_consts[180])))
	Lw = m.Env.PyDict_SetItem(m, Lu, Lv, c9)
	a = m.M
	if !(0 <= Lw) {
		aX = 599
		aY = c9
		goto m
	}
	uH = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < uH {
		goto i
	}
	uI = uH + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = uI
	if uI == 0 {
		et = c9
		goto x
	}
	goto i
is:
	uK = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = uK
	Lz = m.G1
	LA = *(*int32)(unsafe.Add(a, uint32(Lz)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = LA
	aQ = Fn4046(m, es, d+52, -2147483647, uK)
	a = m.M
	uL = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < uL {
		goto di
	}
	uM = uL + -1
	*(*int32)(unsafe.Add(a, uint32(es))) = uM
	if uM != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
di:
	if aQ == 0 {
		b = 1
		c = uJ
		goto a
	}
	LB = m.G9
	if aQ == LB {
		goto dj
	}
	LC = m.G10
	if aQ == LC {
		goto dj
	}
	LD = m.G5
	if aQ != LD {
		goto it
	}
dj:
	LE = m.G9
	uO = base.B2i32(aQ == LE)
iu:
	uP = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < uP {
		goto dk
	}
	uQ = uP + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = uQ
	if uQ != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
dk:
	if uO == 0 {
		goto iv
	}
	LF = m.G1
	LG = *(*int32)(unsafe.Add(a, uint32(LF)+uint32(_consts[140])))
	da = Fn4044(m, LG)
	a = m.M
	if da != 0 {
		goto iw
	}
	b = 1
	c = 601
	goto a
it:
	uN = m.Env.PyObject_IsTrue(m, aQ)
	a = m.M
	if 0 <= uN {
		uO = uN
		goto iu
	}
	bl = 600
	bm = aQ
	goto n
iv:
	LK = m.G1
	LL = *(*int32)(unsafe.Add(a, uint32(LK)+uint32(_consts[109])))
	db = Fn4044(m, LL)
	a = m.M
	if db != 0 {
		goto ix
	}
	b = 1
	c = 603
	goto a
iw:
	uR = m.G1
	LH = *(*int32)(unsafe.Add(a, uint32(uR)+uint32(_consts[1])))
	LI = *(*int32)(unsafe.Add(a, uint32(uR)+uint32(_consts[180])))
	LJ = m.Env.PyDict_SetItem(m, LH, LI, da)
	a = m.M
	if !(0 <= LJ) {
		aX = 601
		aY = da
		goto m
	}
	uS = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < uS {
		goto i
	}
	uT = uS + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = uT
	if uT == 0 {
		et = da
		goto x
	}
	goto i
ix:
	uU = m.G1
	LM = *(*int32)(unsafe.Add(a, uint32(uU)+uint32(_consts[1])))
	LN = *(*int32)(unsafe.Add(a, uint32(uU)+uint32(_consts[180])))
	LO = m.Env.PyDict_SetItem(m, LM, LN, db)
	a = m.M
	if !(0 <= LO) {
		aX = 603
		aY = db
		goto m
	}
	uV = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < uV {
		goto i
	}
	uW = uV + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = uW
	if uW != 0 {
		goto i
	}
	et = db
	goto x
ih:
	uY = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < uY {
		goto l
	}
	uZ = uY + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = uZ
	if uZ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
	goto l
dp:
	LZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if LZ != 0 {
		goto l
	}
	L0 = m.G1
	L3 = m.G3
	L5 = *(*int32)(unsafe.Add(a, uint32(L3)))
	m.Env.PyErr_SetString(m, L5, L0+14492)
	a = m.M
	goto l
dr:
	wf = 0
	goto ds
}
func Fn8383(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var I, Dn, b, c, Do, Dp, nL, Dq, Dr, Ds, h3, nM, Dt, Du, nN, Dv int32
	var Dw, Dx, aS, Dy, dk, Dz, DA, DB, h4, DC, DD, DE, DF, DG, DH, DI int32
	var DJ, nO, dl, h5, h6, nP, h7, h8, h9, ia, nQ, ib, ic, id, ie, ig int32
	var ih, DK, DL, nR, DM, DN, ii, DO, ij, ik, il, im, in, e8, io, nS int32
	var DP, nT, nU, DQ, nV, nW, nX, DR, DS, ip, DT, nY, nZ, n0, n1, n2 int32
	var iq, ir, is, it, iu, e9, n3, n4, n5, n6, n7, n8, iv, n9, oa, ob int32
	var DU, DV, iw, ix, iy, iz, DW, iA, DX, dm, DY, DZ, D0, oc, iB, iC int32
	var iD, iE, D1, D2, od, D3, D4, iF, oe, iG, iH, D5, D6, of, og, oh int32
	var oi, iI, as, D7, D8, D9, Ea, oj, ok, fa, ol, iJ, om, Eb, Ec, on int32
	var Ed, Ee, fb, dn, oo, op, Ef, bT, oq, Eg, or, iK, Eh, Ei, Ej, fc int32
	var os, ot, iL, ou, ov, bU, Ek, do, El, Em, En, iM, Eo, Ep, Eq, Er int32
	var Es, Et, Eu, Ev, ow, fd, ox, iN, oy, oz, fe, iO, oA, dp, oB, oC int32
	var iP, oD, bV, bW, Ew, dq, Ex, cx, Ey, Ez, iQ, EA, EB, EC, ED, EE int32
	var EF, EG, EH, oE, dr, iR, cy, EI, EJ, EK, EL, oF, oG, ds, ff, oH int32
	var iS, oI, iT, iU, EM, oJ, EN, EO, oK, EP, fg, oL, oM, iV, oN, oO int32
	var oP, oQ, EQ, ER, oR, iW, oS, oT, ES, ET, dt, oU, cz, oV, oW, cA int32
	var EU, du, EV, cB, EW, iX, EX, EY, EZ, E0, oX, aT, E1, E2, E3, E4 int32
	var E5, iY, oY, oZ, o0, fh, o1, E6, o2, E7, E8, E9, o3, o4, fi, o5 int32
	var o6, iZ, o7, o8, o9, pa, Fa, i0, Fb, dv, pb, pc, Fc, Fd, Fe, i1 int32
	var fj, Ff, Fg, i2, i3, pd, pe, i4, i5, i6, pf, pg, fk, fl, Fh, Fi int32
	var Fj, dw, ph, Fk, pi, Fl, cC, fm, pj, pk, i7, pl, pm, i8, pn, po int32
	var pp, Fm, pq, pr, Fn, Fo, ps, pt, Fp, fn, pu, Fq, pv, pw, Fr, Fs int32
	var px, py, Ft, Fu, fo, Fv, pz, Fw, Fx, pA, Fy, Fz, dx, pB, FA, FB int32
	var i9, ja, pC, pD, jb, jc, jd, pE, pF, fp, fq, pG, FC, FD, aU, FE int32
	var je, pH, pI, pJ, FF, FG, cD, pK, FH, FI, dy, FJ, FK, jf, jg, pL int32
	var pM, jh, ji, jj, pN, pO, fr, fs, pP, FL, FM, FN, FO, jk, pQ, pR int32
	var pS, pT, pU, jl, pV, pW, FP, jm, dz, aB, pX, pY, FQ, jn, bX, FR int32
	var pZ, jo, p0, jp, p1, FS, aV, aW, aX, FT, dA, FU, FV, FW, FX, p2 int32
	var p3, dB, cE, p4, p5, ft, jq, p6, p7, p8, dC, FY, FZ, F0, F1, p9 int32
	var qa, qb, F2, F3, dD, qc, fu, qd, F4, qe, fv, F5, F6, F7, F8, qf int32
	var F9, Ga, Gb, jr, qg, qh, js, qi, qj, qk, jt, ql, qm, qn, qo, aC int32
	var aa, ab, ac, ad, qp, Gc, Gd, qq, qr, ju, qs, Ge, qt, jv, qu, qv int32
	var dE, Gf, Gg, Gh, Gi, jw, qw, qx, qy, Gj, Gk, Gl, jx, qz, jy, qA int32
	var qB, jz, dF, jA, qC, qD, jB, jC, qE, qF, jD, qG, Gm, jE, jF, Gn int32
	var dG, qH, jG, qI, qJ, jH, Go, qK, qL, Gp, Gq, Gr, Gs, Gt, Gu, jI int32
	var qM, qN, qO, qP, qQ, qR, qS, qT, dH, dI, jJ, Gv, qU, qV, jK, qW int32
	var qX, D, E, F, G, Gw, qY, jL, Gx, qZ, Gy, Gz, bY, q0, q1, GA int32
	var fw, GB, q2, GC, q3, GD, GE, dJ, jM, GF, q4, GG, q5, GH, GI, jN int32
	var jO, q6, q7, bZ, q8, GJ, GK, dK, GL, q9, GM, ra, GN, GO, jP, jQ int32
	var rb, rc, rd, GP, re, jR, GQ, rf, GR, GS, fx, GT, GU, GV, GW, jS int32
	var rg, rh, jT, ri, rj, rk, jU, rl, rm, rn, ro, rp, jV, rq, rr, rs int32
	var GX, GY, GZ, G2, G3, jW, K, cF, L, N, O, rt, ru, rv, rw, fy int32
	var rx, ry, rz, fz, rA, rB, jX, rC, G4, jY, G7, dL, rD, rE, G8, Ha int32
	var Hb, rF, jZ, bn, bo, bp, bq, br, Hc, dM, Hd, He, Hf, Hg, Hh, Hi int32
	var j0, rG, j1, Hj, rH, Hk, Hl, P, dN, j2, Hm, rI, rJ, Hn, Ho, Hp int32
	var Hq, Hr, Hs, Ht, Hu, Hv, Hw, Hx, fA, Hy, j3, fB, rK, aD, rL, Hz int32
	var HA, HB, rM, dO, rN, rO, rP, HC, HD, rQ, rR, rS, HE, j4, j5, j6 int32
	var rT, rU, dP, dQ, rV, rW, rX, HF, HG, HH, HI, rY, j7, HJ, rZ, HK int32
	var HL, fC, fD, fE, fF, fG, fH, j8, j9, r0, r1, fI, HM, r2, HN, r3 int32
	var HO, HP, ka, fJ, kb, r4, r5, r6, HQ, r7, kc, HR, r8, HS, HT, kd int32
	var ke, HU, HV, kf, kg, r9, sa, kh, ki, kj, sb, sc, fK, fL, HW, HX int32
	var HY, HZ, fM, sd, se, kk, sf, sg, kl, sh, si, km, b0, H0, H1, H2 int32
	var H3, sj, sk, H4, sl, fN, sm, sn, so, sp, H5, sq, kn, H6, sr, H7 int32
	var H8, aE, dR, ko, kp, H9, ss, Ia, Ib, Ic, Id, Ie, If, Ig, Ih, Ii int32
	var Ij, Ik, Il, dS, kq, st, su, kr, ks, sv, Im, In, Io, sw, sx, kt int32
	var sy, sz, ku, Ip, Iq, Ir, Is, It, Iu, kv, sA, sB, sC, sD, kw, kx int32
	var sE, sF, dT, dU, dV, dW, fO, sG, Iv, sH, Iw, ky, Ix, Iy, sI, fP int32
	var sJ, sK, Iz, dX, sL, sM, d, e, f, g, sN, IA, sO, kz, IB, sP int32
	var IC, ID, V, sQ, IE, sR, sS, IF, IG, IH, II, sT, IJ, sU, IK, dY int32
	var b1, sV, sW, sX, IL, IM, IN, kA, dZ, IO, IP, sY, kB, sZ, IQ, IR int32
	var s0, IS, IT, IU, b2, s1, IV, s2, fQ, IW, IX, IY, IZ, kC, s3, s4 int32
	var s5, s6, s7, I0, I1, s8, fR, s9, I2, I3, ta, kD, tb, tc, td, te int32
	var tf, tg, I4, fS, th, I5, I6, ti, tj, fT, I7, I8, I9, Ja, tk, b3 int32
	var Jb, Jc, Jd, Je, tl, tm, Jf, tn, fU, to, tp, tq, tr, ts, Jg, kE int32
	var Jh, fV, tt, tu, Ji, Jj, Jk, tv, tw, tx, d0, Jl, kF, bs, Jm, ty int32
	var d1, tz, fW, tA, Jn, b4, bt, b5, kG, tB, Jo, tC, kH, Jp, tD, Jq int32
	var Jr, fX, Js, Jt, Ju, Jv, tE, Jw, fY, tF, tG, kI, tH, tI, tJ, tK int32
	var tL, tM, tN, tO, tP, tQ, tR, tS, tT, cG, Jx, Jy, Jz, b6, JA, JB int32
	var JC, fZ, kJ, tU, f0, tV, JD, JE, kK, JF, JG, kL, tW, tX, d2, JH int32
	var JI, JJ, tY, kM, tZ, JK, t0, t1, JL, JM, aY, t2, JN, t3, kN, JO int32
	var t4, JP, JQ, b7, JR, JS, kO, kP, t5, t6, t7, t8, cH, t9, f1, ua int32
	var ub, JT, b8, uc, bu, ud, ue, uf, ug, uh, ui, JU, JV, kQ, kR, uj int32
	var uk, ul, um, kS, un, d3, uo, JW, JX, JY, JZ, up, uq, ur, us, kT int32
	var ut, uu, uv, J0, J1, J2, kU, kV, kW, kX, kY, uw, ux, uy, uz, uA int32
	var uB, f2, f3, z, cI, f4, f5, f6, f7, f8, f9, kZ, aZ, J3, k0, uC int32
	var uD, J4, ga, k1, k2, k3, k4, k5, k6, k7, k8, uE, uF, k9, uG, uH int32
	var la, uI, uJ, lb, uK, uL, uM, gb, gc, lc, uN, gd, uO, J5, J6, ld int32
	var J7, J8, le, uP, uQ, ge, J9, Ka, Kb, uR, lf, uS, Kc, uT, d4, d5 int32
	var Kd, Ke, W, gf, at, lg, Kf, uU, lh, Kg, uV, Kh, Ki, Q, li, Kj int32
	var uW, uX, Kk, Kl, Km, Kn, Ko, Kp, Kq, Kr, Ks, Kt, Ku, gg, Kv, gh int32
	var lj, uY, bv, Kw, Kx, cJ, uZ, u0, u1, Ky, Kz, KA, u2, u3, KB, KC int32
	var lk, ll, u4, u5, u6, u7, u8, cK, gi, u9, va, KD, b9, vb, KE, vc int32
	var vd, ve, vf, vg, vh, d6, lm, ln, lo, lp, vi, vj, vk, vl, vm, vn int32
	var KF, bw, KG, KH, d7, d8, vo, vp, lq, lr, vq, vr, gj, ca, d9, gk int32
	var KI, KJ, KK, KL, vs, vt, vu, vv, vw, ls, vx, vy, vz, lt, lu, lv int32
	var lw, lx, ly, gl, KM, KN, KO, KP, KQ, KR, gm, KS, KT, vA, ea, KU int32
	var vB, lz, KV, vC, KW, KX, lA, lB, KY, KZ, lC, lD, vD, vE, lE, lF int32
	var lG, vF, vG, gn, gp, K0, K1, K2, K3, K4, K5, K6, K7, lH, vH, vI int32
	var lI, vJ, vK, lJ, K8, K9, cL, La, aF, bx, vL, Lb, Lc, vM, vN, lK int32
	var vO, Ld, vP, lL, vQ, vR, eb, Le, Lf, Lg, Lh, lM, vS, vT, Li, Lj int32
	var Lk, lN, vU, lO, vV, lP, vW, vX, lQ, vY, vZ, lR, v0, Ll, lS, lT int32
	var Lm, v1, v2, lU, v3, v4, lV, Ln, v5, v6, Lo, Lp, Lq, v7, Lr, Ls int32
	var Lt, lW, v8, v9, wa, wb, wc, wd, we, ec, cb, Lu, Lv, Lw, Lx, wf int32
	var cM, Ly, wg, lX, Lz, wh, LA, LB, lY, LC, wi, lZ, LD, wj, LE, LF int32
	var cN, l3, LG, LH, l4, l5, wk, wl, l6, l7, l8, wm, wn, gq, gr, LI int32
	var LJ, LK, LL, LM, LN, LO, LP, LQ, l9, wo, wp, wq, wr, ma, ws, wt int32
	var gs, ed, LR, LS, a0, LT, wu, mb, LU, wv, LV, LW, mc, LX, ww, md int32
	var LY, wx, LZ, L0, me, Ma, Mb, mf, ee, wy, wz, mg, mh, wA, wB, gt int32
	var cc, gu, Mc, Md, Me, Mf, Mg, Mh, Mi, Mj, mi, wC, wD, mj, wE, wF int32
	var gv, wG, wH, Mk, Ml, wI, wJ, wK, gw, wL, wM, wN, wO, wP, mk, wQ int32
	var wR, ml, wS, wT, mm, wU, wV, wW, Mm, Mn, Mo, wX, wY, by, ef, eg int32
	var eh, ei, wZ, gx, w0, w1, w2, w3, w4, w5, w6, gy, w7, w8, w9, xa int32
	var xb, xc, mn, xd, Mp, xe, Mq, xf, Mr, Ms, Mt, xg, Mu, Mv, Mw, Mx int32
	var cd, xh, xi, xj, xk, xl, xm, My, gz, xn, xo, ej, ek, cO, el, xp int32
	var xq, gA, em, gB, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, mo, ce int32
	var Mz, mp, xr, xs, xt, gC, mq, xu, xv, xw, mr, ms, xx, xy, xz, xA int32
	var mt, mu, mv, MA, MB, MC, MD, ME, MF, cZ, gD, en, cf, gE, gF, gG int32
	var gH, gI, gJ, MG, MH, MI, MJ, xB, mw, MK, xC, ML, MM, mx, gK, my int32
	var MN, MO, mz, mA, xD, xE, mB, mC, mD, xF, xG, gL, gM, MP, MQ, MR int32
	var MS, MT, MU, MV, gN, xH, xI, mE, xJ, xK, mF, xL, xM, a1, xN, gO int32
	var gP, xO, xP, cg, xQ, bz, eo, xR, MW, MX, MY, xS, xT, xU, xV, mG int32
	var gQ, MZ, xW, M0, xX, M1, M2, aG, mH, xY, xZ, mI, M3, x0, M4, x1 int32
	var M5, M6, x2, x3, M7, M8, M9, Na, mJ, x4, x5, x6, gR, x7, Nb, x8 int32
	var x9, Nc, Nd, ya, Ne, gS, yb, yc, mK, yd, ye, mL, yf, Nf, mM, Ng int32
	var Nh, yg, mN, yh, yi, Ni, ch, yj, Nj, Nk, yk, yl, mO, ym, yn, Nl int32
	var gT, Nm, yo, Nn, No, yp, Np, Nq, Nr, mP, Ns, Nt, Nu, yq, mQ, yr int32
	var Nv, bA, Nw, Nx, mR, mS, ys, yt, yu, yv, yw, ep, yx, mT, Ny, Nz int32
	var NA, yy, yz, yA, yB, yC, mU, yD, yE, yF, mV, yG, NB, NC, eq, mW int32
	var ND, NE, mX, er, yH, yI, mY, mZ, m0, yJ, yK, es, gU, gV, NF, NG int32
	var m1, yL, yM, gW, yN, NH, NI, ci, NJ, NK, NL, et, NM, NN, m2, eu int32
	var yO, yP, m3, m4, m5, yQ, yR, ev, gX, gY, NO, NP, m6, yS, yT, yU int32
	var yV, yW, m7, yX, yY, NQ, NR, NS, gZ, cj, ew, ck, cl, cm, cn, yZ int32
	var y0, NT, m8, bB, NU, y1, ex, y2, g0, y3, NV, y4, m9, y5, NW, y6 int32
	var na, y7, y8, NX, NY, NZ, ey, N0, N1, N2, N3, nb, nc, y9, nd, za int32
	var zb, zc, g1, zd, N4, N5, ze, zf, N6, N7, zg, zh, g2, zi, zj, N8 int32
	var ez, zk, zl, zm, g3, g4, g5, g6, c0, zn, zo, zp, zq, zr, zs, aH int32
	var zt, aI, aJ, aK, zu, a2, zv, ne, g7, nf, ng, zw, N9, eA, Oa, Ob int32
	var nh, ni, zx, zy, nj, nk, nl, zz, zA, g8, g9, zB, Oc, Od, Oe, ha int32
	var zC, zD, nm, zE, zF, zG, zH, zI, zJ, nn, zK, zL, zM, hb, zN, zO int32
	var zP, Of, Og, zQ, Oh, Oi, Oj, no, np, nq, zR, zS, Ok, eB, Ol, c1 int32
	var Om, nr, On, Oo, Op, a3, Oq, Or, Os, Ot, Ou, Ov, ns, zT, zU, eC int32
	var nt, zV, zW, zX, Ow, zY, nu, Ox, zZ, Oy, Oz, co, z0, z1, OA, z2 int32
	var nv, OB, OC, OD, OE, nw, z3, z4, z5, hc, z6, z7, hd, OF, OG, OH int32
	var ae, af, X, ag, ah, ai, aj, ak, al, am, he, z8, z9, an, au, s int32
	var B, av, cp, aw, ax, ay, ao, Aa, hf, Ab, Ac, Ad, hg, Ae, Af, Ag int32
	var hh, Ah, Ai, Aj, Ak, OI, OJ, OK, c2, OL, Al, OM, ON, OO, Am, OP int32
	var OQ, OR, OS, bC, An, Ao, Ap, Aq, Ar, As, At, OT, Au, OU, Av, OV int32
	var OW, OX, OY, OZ, bD, a4, aL, A, bE, bF, c3, bG, bH, bI, O0, O1 int32
	var O2, O3, O4, nx, Aw, Ax, Ay, O5, O6, O7, O8, ny, a5, aM, ap, a6 int32
	var a7, a8, a9, ba, Az, hi, O9, hj, hk, AA, AB, AC, AD, hl, eD, AE int32
	var AF, hm, AG, AH, AI, hn, AJ, AK, AL, ho, AM, AN, AO, AP, hp, Pa int32
	var hq, hr, AQ, AR, AS, AT, AU, AV, aq, bJ, J, Y, bb, az, bc, bd int32
	var be, Pb, AW, Pc, AX, Pd, Pe, Pf, AY, Pg, Ph, Pi, Pj, bK, AZ, A0 int32
	var nz, A1, A2, A3, A4, A5, Pk, hs, A6, A7, eE, eF, eG, bL, eH, eI int32
	var eJ, eK, eL, A8, A9, Ba, Bb, Bc, Bd, Be, Bf, Bg, Bh, Bi, Bj, Bk int32
	var eM, eN, eO, eP, eQ, eR, eS, eT, eU, c4, c5, c6, c7, c8, c9, da int32
	var db, Bl, Bm, Bn, Bo, Bp, Bq, eV, eW, eX, eY, eZ, Br, h, i, j int32
	var k, l, n, o, p, q, r, Bs, Bt, Bu, Bv, Bw, Bx, By, Bz, BA int32
	var BB, BC, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, bf, bM int32
	var cq, x, ar, bN, cr, bg, bO, bP, hF, cs, ct, hG, BD, BE, BF, hH int32
	var BG, BH, BI, BJ, BK, BL, BM, BN, BO, BP, BQ, hI, BR, BS, BT, hJ int32
	var BU, BV, BW, BX, Pl, Pm, Pn, dc, Po, BY, Pp, Pq, Pr, BZ, Ps, Pt int32
	var Pu, Pv, nA, B0, B1, B2, B3, e0, B4, B5, B6, Pw, B7, Px, B8, Py int32
	var Pz, bQ, bh, aN, C, dd, e1, de, bR, bS, PA, PB, PC, PD, PE, nB int32
	var B9, Ca, Cb, PF, PG, PH, PI, nC, bi, aO, bj, df, bk, bl, Cc, hK int32
	var Cd, Ce, Cf, Cg, hL, Ch, Ci, hM, Cj, Ck, Cl, hN, Cm, Cn, Co, hO int32
	var Cp, Cq, Cr, Cs, hP, Ct, Cu, Cv, Cw, Cx, Cy, Cz, CA, CB, CC, CD int32
	var CE, R, aP, S, bm, Z, PJ, CF, PK, CG, PL, PM, PN, CH, PO, PP int32
	var PQ, PR, cu, CI, CJ, CK, CL, CM, CN, PS, hQ, CO, CP, e2, e3, e4 int32
	var dg, e5, CQ, CR, T, dh, y, e6, PT, CS, nD, PU, CT, PV, PW, cv int32
	var CU, CV, PX, hR, CW, PY, CX, nE, PZ, P0, CY, hS, CZ, C0, P1, nF int32
	var C1, nG, C2, C3, hT, C4, C5, nH, C6, C7, di, cw, C8, C9, P2, u int32
	var v, t, w, hU, Da, Db, aA, aQ, U, aR, hV, Dc, Dd, hW, De, Df int32
	var hX, Dg, Dh, P3, Di, dj, e7, H, P4, Dj, Dk int32
	var Dl, nI, hY, hZ, Dm, nJ, h0, h1, nK, h2 int64
	var P5 float64
	_, _, _, _, _, _ = Gi, Gl, Gr, Lh, Lk, Lq
	I = 0
	Dn = m.G0
	b = Dn - 208
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = I
	Do = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch Do {
	case 0:
		goto eo
	case 1:
		goto ep
	case 2:
		goto eq
	case 3:
		goto er
	case 4:
		goto es
	case 5:
		goto et
	case 6:
		goto eu
	case 7:
		goto ev
	case 8:
		goto ew
	case 9:
		goto ex
	case 10:
		goto ey
	case 11:
		goto ez
	case 12:
		goto eA
	case 13:
		goto eB
	case 14:
		goto eC
	default:
		Dj = b
		Dk = I
	}
eD:
	m.G0 = Dj + 208
	return Dk
c:
	P4 = *(*int32)(unsafe.Add(a, uint32(H)+204))
	Dj = H
	Dk = P4
	goto eD
n:
	*(*int32)(unsafe.Add(a, uint32(dj)+56)) = -1
	Fn8118(m, dj)
	a = m.M
	H = e7
	goto c
d:
	hV = *(*int32)(unsafe.Add(a, uint32(U)+196))
	if hV == 0 {
		goto Q
	}
	Dc = *(*int32)(unsafe.Add(a, uint32(hV)))
	if 1073741823 < Dc {
		goto Q
	}
	Dd = Dc + -1
	*(*int32)(unsafe.Add(a, uint32(hV))) = Dd
	if Dd != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, hV)
	a = m.M
Q:
	hW = *(*int32)(unsafe.Add(a, uint32(U)+192))
	if hW == 0 {
		goto R
	}
	De = *(*int32)(unsafe.Add(a, uint32(hW)))
	if 1073741823 < De {
		goto R
	}
	Df = De + -1
	*(*int32)(unsafe.Add(a, uint32(hW))) = Df
	if Df != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, hW)
	a = m.M
R:
	hX = *(*int32)(unsafe.Add(a, uint32(U)+176))
	if hX == 0 {
		goto S
	}
	Dg = *(*int32)(unsafe.Add(a, uint32(hX)))
	if 1073741823 < Dg {
		goto S
	}
	Dh = Dg + -1
	*(*int32)(unsafe.Add(a, uint32(hX))) = Dh
	if Dh != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, hX)
	a = m.M
S:
	P3 = *(*int32)(unsafe.Add(a, uint32(aQ)+88))
	if P3 == 0 {
		dj = aA
		e7 = U
		goto n
	}
	Fn8346(m, 0)
	a = m.M
	Di = m.G1
	Fn8105(m, Di+93909, aR, Di+1715)
	a = m.M
	dj = aA
	e7 = U
	goto n
b:
	hU = *(*int32)(unsafe.Add(a, uint32(t)+200))
	if hU == 0 {
		aA = u
		aQ = v
		U = t
		aR = w
		goto d
	}
	Da = *(*int32)(unsafe.Add(a, uint32(hU)))
	if 1073741823 < Da {
		aA = u
		aQ = v
		U = t
		aR = w
		goto d
	}
	Db = Da + -1
	*(*int32)(unsafe.Add(a, uint32(hU))) = Db
	if Db != 0 {
		aA = u
		aQ = v
		U = t
		aR = w
		goto d
	}
	m.Env.X_Py_Dealloc(m, hU)
	a = m.M
	aA = u
	aQ = v
	U = t
	aR = w
	goto d
o:
	C8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(cw)+204)) = C8
	C9 = *(*int32)(unsafe.Add(a, uint32(C8)))
	if 1073741823 < C9 {
		dj = di
		e7 = cw
		goto n
	}
	P2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(P2))) = C9 + 1
	dj = di
	e7 = cw
	goto n
u:
	PT = m.G1
	CS = *(*int32)(unsafe.Add(a, uint32(PT)+uint32(_consts[181])))
	nD = *(*int32)(unsafe.Add(a, uint32(e6)+56))
	PU = *(*int32)(unsafe.Add(a, uint32(nD)+4))
	CT = *(*int32)(unsafe.Add(a, uint32(PU)+72))
	if CT == 0 {
		goto eE
	}
	PV = m.T0[CT].(func(*base.Module, int32, int32) int32)(m, nD, CS)
	a = m.M
	cv = PV
eF:
	*(*int32)(unsafe.Add(a, uint32(y)+200)) = cv
	if cv != 0 {
		goto eG
	}
	aA = T
	aQ = dh
	U = y
	aR = 439
	goto d
T:
	*(*int32)(unsafe.Add(a, uint32(dg)+200)) = 0
	CQ = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < CQ {
		T = e2
		dh = e3
		y = dg
		e6 = e5
		goto u
	}
	CR = CQ + -1
	*(*int32)(unsafe.Add(a, uint32(e4))) = CR
	if CR != 0 {
		T = e2
		dh = e3
		y = dg
		e6 = e5
		goto u
	}
	m.Env.X_Py_Dealloc(m, e4)
	a = m.M
	T = e2
	dh = e3
	y = dg
	e6 = e5
	goto u
h:
	if Z == 0 {
		T = R
		dh = aP
		y = S
		e6 = bm
		goto u
	}
	PJ = m.G1
	CF = *(*int32)(unsafe.Add(a, uint32(PJ)+uint32(_consts[182])))
	PK = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	CG = *(*int32)(unsafe.Add(a, uint32(PK)+64))
	if CG != 0 {
		goto eH
	}
	PL = m.Env.PyObject_Call(m, Z, CF, int32(0))
	a = m.M
	cu = PL
bw:
	CI = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < CI {
		goto bx
	}
	CJ = CI + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = CJ
	if CJ != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bx:
	CK = 381
	if cu == 0 {
		u = R
		v = aP
		t = S
		w = CK
		goto b
	}
	CL = Fn8345(m, R, cu, S+204)
	a = m.M
	CM = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < CM {
		goto by
	}
	CN = CM + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = CN
	if CN != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
by:
	if CL == 1 {
		goto eI
	}
	if CL != 0 {
		u = R
		v = aP
		t = S
		w = CK
		goto b
	}
	PS = *(*int32)(unsafe.Add(a, uint32(S)+204))
	*(*int32)(unsafe.Add(a, uint32(S)+204)) = 0
	e2 = R
	e3 = aP
	e4 = PS
	dg = S
	e5 = bm
	goto T
bz:
	m.Env.X_Py_Dealloc(m, CE)
	a = m.M
	R = Cz
	aP = CA
	S = CB
	bm = CC
	Z = CD
	goto h
eJ:
	hM = *(*int32)(unsafe.Add(a, uint32(C)+176))
	if hM == 0 {
		goto U
	}
	Cj = *(*int32)(unsafe.Add(a, uint32(hM)))
	if 1073741823 < Cj {
		goto U
	}
	Ck = Cj + -1
	*(*int32)(unsafe.Add(a, uint32(hM))) = Ck
	if Ck != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, hM)
	a = m.M
U:
	Cl = 0
	*(*int32)(unsafe.Add(a, uint32(C)+176)) = Cl
	hN = *(*int32)(unsafe.Add(a, uint32(C)+192))
	if hN == Cl {
		goto V
	}
	Cm = *(*int32)(unsafe.Add(a, uint32(hN)))
	if 1073741823 < Cm {
		goto V
	}
	Cn = Cm + -1
	*(*int32)(unsafe.Add(a, uint32(hN))) = Cn
	if Cn != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, hN)
	a = m.M
V:
	Co = 0
	*(*int32)(unsafe.Add(a, uint32(C)+192)) = Co
	hO = *(*int32)(unsafe.Add(a, uint32(C)+200))
	if hO == Co {
		goto W
	}
	Cp = *(*int32)(unsafe.Add(a, uint32(hO)))
	if 1073741823 < Cp {
		goto W
	}
	Cq = Cp + -1
	*(*int32)(unsafe.Add(a, uint32(hO))) = Cq
	if Cq != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, hO)
	a = m.M
W:
	Cr = 0
	*(*int32)(unsafe.Add(a, uint32(C)+200)) = Cr
	Cs = *(*int32)(unsafe.Add(a, uint32(bh)+92))
	hP = *(*int32)(unsafe.Add(a, uint32(Cs)))
	*(*int32)(unsafe.Add(a, uint32(Cs))) = e1
	if hP == Cr {
		goto X
	}
	Ct = *(*int32)(unsafe.Add(a, uint32(hP)))
	if 1073741823 < Ct {
		goto X
	}
	Cu = Ct + -1
	*(*int32)(unsafe.Add(a, uint32(hP))) = Cu
	if Cu != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, hP)
	a = m.M
X:
	if bR == 0 {
		goto Y
	}
	Cv = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < Cv {
		goto Y
	}
	Cw = Cv + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = Cw
	if Cw != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
Y:
	if bS == 0 {
		R = bQ
		aP = bh
		S = C
		bm = dd
		Z = de
		goto h
	}
	Cx = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < Cx {
		R = bQ
		aP = bh
		S = C
		bm = dd
		Z = de
		goto h
	}
	Cy = Cx + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = Cy
	if Cy != 0 {
		R = bQ
		aP = bh
		S = C
		bm = dd
		Z = de
		goto h
	}
	Cz = bQ
	CA = bh
	CB = C
	CC = dd
	CD = de
	CE = bS
	goto bz
k:
	Cc = *(*int32)(unsafe.Add(a, uint32(aO)+92))
	hK = *(*int32)(unsafe.Add(a, uint32(Cc)))
	*(*int32)(unsafe.Add(a, uint32(Cc))) = df
	if hK == 0 {
		goto Z
	}
	Cd = *(*int32)(unsafe.Add(a, uint32(hK)))
	if 1073741823 < Cd {
		goto Z
	}
	Ce = Cd + -1
	*(*int32)(unsafe.Add(a, uint32(hK))) = Ce
	if Ce != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, hK)
	a = m.M
Z:
	if bk == 0 {
		goto aa
	}
	Cf = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < Cf {
		goto aa
	}
	Cg = Cf + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = Cg
	if Cg != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
aa:
	hL = 381
	if bl == 0 {
		u = bi
		v = aO
		t = bj
		w = hL
		goto b
	}
	Ch = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < Ch {
		u = bi
		v = aO
		t = bj
		w = hL
		goto b
	}
	Ci = Ch + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = Ci
	if Ci != 0 {
		u = bi
		v = aO
		t = bj
		w = hL
		goto b
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	u = bi
	v = aO
	t = bj
	w = hL
	goto b
ab:
	PA = m.G9
	if aN == PA {
		goto bA
	}
	PB = m.G10
	if aN == PB {
		goto bA
	}
	PC = m.G5
	if aN != PC {
		goto eK
	}
bA:
	PD = m.G9
	nB = base.B2i32(aN == PD)
eL:
	B9 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < B9 {
		goto bB
	}
	Ca = B9 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = Ca
	if Ca != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bB:
	Cb = 0
	*(*int32)(unsafe.Add(a, uint32(C)+188)) = Cb
	if nB < Cb {
		bi = bQ
		aO = bh
		bj = C
		df = e1
		bk = bR
		bl = bS
		goto k
	}
	if nB != 0 {
		goto eJ
	}
	PF = m.Env.PyThreadState_Get(m)
	a = m.M
	PG = *(*int32)(unsafe.Add(a, uint32(C)+176))
	PH = *(*int32)(unsafe.Add(a, uint32(C)+192))
	PI = *(*int32)(unsafe.Add(a, uint32(C)+200))
	Fn8136(m, PF, PG, PH, PI)
	a = m.M
	nC = 0
	*(*int32)(unsafe.Add(a, uint32(C)+192)) = nC
	*(*int32)(unsafe.Add(a, uint32(C)+176)) = nC
	*(*int32)(unsafe.Add(a, uint32(C)+200)) = nC
	bi = bQ
	aO = bh
	bj = C
	df = e1
	bk = bR
	bl = bS
	goto k
v:
	hG = *(*int32)(unsafe.Add(a, uint32(x)+176))
	if hG == 0 {
		goto ac
	}
	BD = *(*int32)(unsafe.Add(a, uint32(hG)))
	if 1073741823 < BD {
		goto ac
	}
	BE = BD + -1
	*(*int32)(unsafe.Add(a, uint32(hG))) = BE
	if BE != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, hG)
	a = m.M
ac:
	BF = 0
	*(*int32)(unsafe.Add(a, uint32(x)+176)) = BF
	hH = *(*int32)(unsafe.Add(a, uint32(x)+200))
	if hH == BF {
		goto ad
	}
	BG = *(*int32)(unsafe.Add(a, uint32(hH)))
	if 1073741823 < BG {
		goto ad
	}
	BH = BG + -1
	*(*int32)(unsafe.Add(a, uint32(hH))) = BH
	if BH != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, hH)
	a = m.M
ad:
	BI = 0
	*(*int32)(unsafe.Add(a, uint32(x)+200)) = BI
	if cq == BI {
		goto ae
	}
	BJ = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < BJ {
		goto ae
	}
	BK = BJ + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = BK
	if BK != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
ae:
	if cs == 0 {
		goto af
	}
	BL = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < BL {
		goto af
	}
	BM = BL + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = BM
	if BM != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
af:
	if cr == 0 {
		goto ag
	}
	BN = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < BN {
		goto ag
	}
	BO = BN + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = BO
	if BO != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
ag:
	if ct == 0 {
		goto ah
	}
	BP = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < BP {
		goto ah
	}
	BQ = BP + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = BQ
	if BQ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
ah:
	hI = *(*int32)(unsafe.Add(a, uint32(x)+196))
	if hI == 0 {
		goto ai
	}
	BR = *(*int32)(unsafe.Add(a, uint32(hI)))
	if 1073741823 < BR {
		goto ai
	}
	BS = BR + -1
	*(*int32)(unsafe.Add(a, uint32(hI))) = BS
	if BS != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, hI)
	a = m.M
ai:
	BT = 0
	*(*int32)(unsafe.Add(a, uint32(x)+196)) = BT
	hJ = *(*int32)(unsafe.Add(a, uint32(x)+192))
	if hJ == BT {
		goto aj
	}
	BU = *(*int32)(unsafe.Add(a, uint32(hJ)))
	if 1073741823 < BU {
		goto aj
	}
	BV = BU + -1
	*(*int32)(unsafe.Add(a, uint32(hJ))) = BV
	if BV != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, hJ)
	a = m.M
aj:
	BW = 0
	*(*int32)(unsafe.Add(a, uint32(x)+192)) = BW
	BX = m.G1
	Fn8105(m, BX+93336, hF, BX+1715)
	a = m.M
	Fn8348(m, bM, x+176, x+192, x+200)
	a = m.M
	Pl = *(*int32)(unsafe.Add(a, uint32(x)+176))
	*(*int32)(unsafe.Add(a, uint32(x)+100)) = Pl
	Pm = *(*int32)(unsafe.Add(a, uint32(x)+192))
	*(*int32)(unsafe.Add(a, uint32(x)+104)) = Pm
	Pn = *(*int32)(unsafe.Add(a, uint32(x)+200))
	*(*int32)(unsafe.Add(a, uint32(x)+108)) = Pn
	dc = m.Env.PyTuple_FromArray(m, x+100, int32(3))
	a = m.M
	if dc == BW {
		bi = bf
		aO = bM
		bj = x
		df = bN
		bk = bO
		bl = bP
		goto k
	}
	Po = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	BY = *(*int32)(unsafe.Add(a, uint32(Po)+64))
	if BY != 0 {
		goto eM
	}
	Pp = m.Env.PyObject_Call(m, bg, dc, int32(0))
	a = m.M
	nA = Pp
bC:
	*(*int32)(unsafe.Add(a, uint32(x)+188)) = nA
	B0 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < B0 {
		goto bD
	}
	B1 = B0 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = B1
	if B1 != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
bD:
	B2 = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < B2 {
		goto bE
	}
	B3 = B2 + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = B3
	if B3 != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
bE:
	e0 = *(*int32)(unsafe.Add(a, uint32(x)+188))
	if e0 == 0 {
		bi = bf
		aO = bM
		bj = x
		df = bN
		bk = bO
		bl = bP
		goto k
	}
	B4 = Fn8345(m, bf, e0, x+204)
	a = m.M
	B5 = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < B5 {
		goto bF
	}
	B6 = B5 + -1
	*(*int32)(unsafe.Add(a, uint32(e0))) = B6
	if B6 != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, e0)
	a = m.M
bF:
	*(*int32)(unsafe.Add(a, uint32(x)+188)) = 0
	if B4 == 1 {
		goto eN
	}
	if B4 != 0 {
		bi = bf
		aO = bM
		bj = x
		df = bN
		bk = bO
		bl = bP
		goto k
	}
	Pw = *(*int32)(unsafe.Add(a, uint32(x)+204))
	B7 = 0
	*(*int32)(unsafe.Add(a, uint32(x)+204)) = B7
	bQ = bf
	bh = bM
	aN = Pw
	C = x
	dd = ar
	e1 = bN
	de = B7
	bR = bO
	bS = bP
	goto ab
w:
	bf = ht
	bM = hu
	cq = hv
	x = hw
	ar = hx
	bN = hy
	cr = hz
	bg = hA
	bO = hB
	bP = hC
	hF = hD
	cs = hE
	ct = 0
	goto v
bG:
	ht = Bs
	hu = Bt
	hv = Bu
	hw = Bv
	hx = Bw
	hy = Bx
	hz = 0
	hA = By
	hB = Bz
	hC = BA
	hD = BB
	hE = BC
	goto w
a:
	Bs = h
	Bt = i
	Bu = j
	Bv = k
	Bw = l
	Bx = n
	By = o
	Bz = p
	BA = q
	BB = r
	BC = 0
	goto bG
bH:
	h = l0
	i = l1
	j = Br
	k = b
	l = c
	n = aV
	o = aB
	p = aW
	q = aX
	r = 382
	goto a
p:
	h = l0
	i = l1
	j = 0
	k = b
	l = c
	n = eV
	o = eW
	p = eX
	q = eY
	r = eZ
	goto a
ak:
	if da == 0 {
		goto al
	}
	Bl = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < Bl {
		goto al
	}
	Bm = Bl + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = Bm
	if Bm != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
al:
	if c8 == 0 {
		goto am
	}
	Bn = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < Bn {
		goto am
	}
	Bo = Bn + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = Bo
	if Bo != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
am:
	if db == 0 {
		R = c4
		aP = c5
		S = c6
		bm = c7
		Z = c9
		goto h
	}
	Bp = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < Bp {
		R = c4
		aP = c5
		S = c6
		bm = c7
		Z = c9
		goto h
	}
	Bq = Bp + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = Bq
	if Bq == 0 {
		Cz = c4
		CA = c5
		CB = c6
		CC = c7
		CD = c9
		CE = db
		goto bz
	}
	R = c4
	aP = c5
	S = c6
	bm = c7
	Z = c9
	goto h
q:
	*(*int32)(unsafe.Add(a, uint32(eR))) = 0
	c4 = eM
	c5 = eN
	c6 = eO
	c7 = eP
	c8 = eQ
	c9 = eS
	da = eT
	db = eU
	goto ak
bI:
	m.Env.X_Py_Dealloc(m, Bd)
	a = m.M
	eM = Bb
	eN = Bc
	eO = Be
	eP = Bf
	eQ = Bg
	eR = Bh
	eS = Bi
	eT = Bj
	eU = Bk
	goto q
an:
	*(*int32)(unsafe.Add(a, uint32(bL)+176)) = 0
	A8 = *(*int32)(unsafe.Add(a, uint32(eG)))
	if A8 <= 1073741823 {
		goto eO
	}
	eM = eE
	eN = eF
	eO = bL
	eP = eH
	eQ = eI
	eR = bL + 172
	eS = eJ
	eT = eK
	eU = eL
	goto q
r:
	if az == 0 {
		c4 = aq
		c5 = bJ
		c6 = J
		c7 = Y
		c8 = bb
		c9 = bc
		da = bd
		db = be
		goto ak
	}
	Pb = m.G1
	AW = *(*int32)(unsafe.Add(a, uint32(Pb)+uint32(_consts[182])))
	Pc = *(*int32)(unsafe.Add(a, uint32(az)+4))
	AX = *(*int32)(unsafe.Add(a, uint32(Pc)+64))
	if AX != 0 {
		goto eP
	}
	Pd = m.Env.PyObject_Call(m, az, AW, int32(0))
	a = m.M
	bK = Pd
bJ:
	*(*int32)(unsafe.Add(a, uint32(J)+172)) = bK
	AZ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < AZ {
		goto bK
	}
	A0 = AZ + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = A0
	if A0 != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bK:
	nz = 0
	*(*int32)(unsafe.Add(a, uint32(J)+188)) = nz
	A1 = 427
	if bK == nz {
		h = aq
		i = bJ
		j = nz
		k = J
		l = Y
		n = bb
		o = bc
		p = bd
		q = be
		r = A1
		goto a
	}
	A2 = Fn8345(m, aq, bK, J+204)
	a = m.M
	A3 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < A3 {
		goto bL
	}
	A4 = A3 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = A4
	if A4 != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
bL:
	A5 = 0
	*(*int32)(unsafe.Add(a, uint32(J)+172)) = A5
	if A2 == 1 {
		goto eQ
	}
	if A2 != 0 {
		h = aq
		i = bJ
		j = A5
		k = J
		l = Y
		n = bb
		o = bc
		p = bd
		q = be
		r = A1
		goto a
	}
	Pk = *(*int32)(unsafe.Add(a, uint32(J)+204))
	*(*int32)(unsafe.Add(a, uint32(J)+204)) = 0
	eE = aq
	eF = bJ
	eG = Pk
	bL = J
	eH = Y
	eI = bb
	eJ = bc
	eK = bd
	eL = be
	goto an
eR:
	hm = *(*int32)(unsafe.Add(a, uint32(A)+200))
	if hm == 0 {
		goto ao
	}
	AG = *(*int32)(unsafe.Add(a, uint32(hm)))
	if 1073741823 < AG {
		goto ao
	}
	AH = AG + -1
	*(*int32)(unsafe.Add(a, uint32(hm))) = AH
	if AH != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, hm)
	a = m.M
ao:
	AI = 0
	*(*int32)(unsafe.Add(a, uint32(A)+200)) = AI
	hn = *(*int32)(unsafe.Add(a, uint32(A)+192))
	if hn == AI {
		goto ap
	}
	AJ = *(*int32)(unsafe.Add(a, uint32(hn)))
	if 1073741823 < AJ {
		goto ap
	}
	AK = AJ + -1
	*(*int32)(unsafe.Add(a, uint32(hn))) = AK
	if AK != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, hn)
	a = m.M
ap:
	AL = 0
	*(*int32)(unsafe.Add(a, uint32(A)+192)) = AL
	ho = *(*int32)(unsafe.Add(a, uint32(A)+176))
	if ho == AL {
		goto aq
	}
	AM = *(*int32)(unsafe.Add(a, uint32(ho)))
	if 1073741823 < AM {
		goto aq
	}
	AN = AM + -1
	*(*int32)(unsafe.Add(a, uint32(ho))) = AN
	if AN != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ho)
	a = m.M
aq:
	AO = 0
	*(*int32)(unsafe.Add(a, uint32(A)+176)) = AO
	AP = *(*int32)(unsafe.Add(a, uint32(a4)+92))
	hp = *(*int32)(unsafe.Add(a, uint32(AP)))
	Pa = *(*int32)(unsafe.Add(a, uint32(A)+180))
	*(*int32)(unsafe.Add(a, uint32(AP))) = Pa
	hq = *(*int32)(unsafe.Add(a, uint32(A)+172))
	hr = *(*int32)(unsafe.Add(a, uint32(A)+184))
	if hp == AO {
		goto ar
	}
	AQ = *(*int32)(unsafe.Add(a, uint32(hp)))
	if 1073741823 < AQ {
		goto ar
	}
	AR = AQ + -1
	*(*int32)(unsafe.Add(a, uint32(hp))) = AR
	if AR != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, hp)
	a = m.M
ar:
	if hr == 0 {
		goto as
	}
	AS = *(*int32)(unsafe.Add(a, uint32(hr)))
	if 1073741823 < AS {
		goto as
	}
	AT = AS + -1
	*(*int32)(unsafe.Add(a, uint32(hr))) = AT
	if AT != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, hr)
	a = m.M
as:
	if hq == 0 {
		aq = bD
		bJ = a4
		J = A
		Y = bE
		bb = bF
		az = c3
		bc = bG
		bd = bH
		be = bI
		goto r
	}
	AU = *(*int32)(unsafe.Add(a, uint32(hq)))
	if 1073741823 < AU {
		aq = bD
		bJ = a4
		J = A
		Y = bE
		bb = bF
		az = c3
		bc = bG
		bd = bH
		be = bI
		goto r
	}
	AV = AU + -1
	*(*int32)(unsafe.Add(a, uint32(hq))) = AV
	if AV != 0 {
		aq = bD
		bJ = a4
		J = A
		Y = bE
		bb = bF
		az = c3
		bc = bG
		bd = bH
		be = bI
		goto r
	}
	m.Env.X_Py_Dealloc(m, hq)
	a = m.M
	aq = bD
	bJ = a4
	J = A
	Y = bE
	bb = bF
	az = c3
	bc = bG
	bd = bH
	be = bI
	goto r
l:
	Az = *(*int32)(unsafe.Add(a, uint32(aM)+92))
	hi = *(*int32)(unsafe.Add(a, uint32(Az)))
	O9 = *(*int32)(unsafe.Add(a, uint32(ap)+180))
	*(*int32)(unsafe.Add(a, uint32(Az))) = O9
	hj = *(*int32)(unsafe.Add(a, uint32(ap)+172))
	hk = *(*int32)(unsafe.Add(a, uint32(ap)+184))
	if hi == 0 {
		goto at
	}
	AA = *(*int32)(unsafe.Add(a, uint32(hi)))
	if 1073741823 < AA {
		goto at
	}
	AB = AA + -1
	*(*int32)(unsafe.Add(a, uint32(hi))) = AB
	if AB != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, hi)
	a = m.M
at:
	if hk == 0 {
		goto au
	}
	AC = *(*int32)(unsafe.Add(a, uint32(hk)))
	if 1073741823 < AC {
		goto au
	}
	AD = AC + -1
	*(*int32)(unsafe.Add(a, uint32(hk))) = AD
	if AD != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, hk)
	a = m.M
au:
	hl = 427
	eD = 0
	if hj == eD {
		h = a5
		i = aM
		j = eD
		k = ap
		l = a6
		n = a7
		o = a8
		p = a9
		q = ba
		r = hl
		goto a
	}
	AE = *(*int32)(unsafe.Add(a, uint32(hj)))
	if 1073741823 < AE {
		h = a5
		i = aM
		j = eD
		k = ap
		l = a6
		n = a7
		o = a8
		p = a9
		q = ba
		r = hl
		goto a
	}
	AF = AE + -1
	*(*int32)(unsafe.Add(a, uint32(hj))) = AF
	if AF != 0 {
		h = a5
		i = aM
		j = eD
		k = ap
		l = a6
		n = a7
		o = a8
		p = a9
		q = ba
		r = hl
		goto a
	}
	m.Env.X_Py_Dealloc(m, hj)
	a = m.M
	h = a5
	i = aM
	j = eD
	k = ap
	l = a6
	n = a7
	o = a8
	p = a9
	q = ba
	r = hl
	goto a
av:
	O0 = m.G9
	if aL == O0 {
		goto bM
	}
	O1 = m.G10
	if aL == O1 {
		goto bM
	}
	O2 = m.G5
	if aL != O2 {
		goto eS
	}
bM:
	O3 = m.G9
	nx = base.B2i32(aL == O3)
eT:
	Aw = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < Aw {
		goto bN
	}
	Ax = Aw + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = Ax
	if Ax != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bN:
	Ay = 0
	*(*int32)(unsafe.Add(a, uint32(A)+168)) = Ay
	if nx < Ay {
		a5 = bD
		aM = a4
		ap = A
		a6 = bE
		a7 = bF
		a8 = bG
		a9 = bH
		ba = bI
		goto l
	}
	if nx != 0 {
		goto eR
	}
	O5 = m.Env.PyThreadState_Get(m)
	a = m.M
	O6 = *(*int32)(unsafe.Add(a, uint32(A)+200))
	O7 = *(*int32)(unsafe.Add(a, uint32(A)+192))
	O8 = *(*int32)(unsafe.Add(a, uint32(A)+176))
	Fn8136(m, O5, O6, O7, O8)
	a = m.M
	ny = 0
	*(*int32)(unsafe.Add(a, uint32(A)+192)) = ny
	*(*int32)(unsafe.Add(a, uint32(A)+200)) = ny
	*(*int32)(unsafe.Add(a, uint32(A)+176)) = ny
	a5 = bD
	aM = a4
	ap = A
	a6 = bE
	a7 = bF
	a8 = bG
	a9 = bH
	ba = bI
	goto l
i:
	Aa = 0
	*(*int32)(unsafe.Add(a, uint32(s)+176)) = Aa
	hf = *(*int32)(unsafe.Add(a, uint32(s)+200))
	if hf == Aa {
		goto aw
	}
	Ab = *(*int32)(unsafe.Add(a, uint32(hf)))
	if 1073741823 < Ab {
		goto aw
	}
	Ac = Ab + -1
	*(*int32)(unsafe.Add(a, uint32(hf))) = Ac
	if Ac != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, hf)
	a = m.M
aw:
	Ad = 0
	*(*int32)(unsafe.Add(a, uint32(s)+200)) = Ad
	hg = *(*int32)(unsafe.Add(a, uint32(s)+196))
	if hg == Ad {
		goto ax
	}
	Ae = *(*int32)(unsafe.Add(a, uint32(hg)))
	if 1073741823 < Ae {
		goto ax
	}
	Af = Ae + -1
	*(*int32)(unsafe.Add(a, uint32(hg))) = Af
	if Af != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, hg)
	a = m.M
ax:
	Ag = 0
	*(*int32)(unsafe.Add(a, uint32(s)+196)) = Ag
	hh = *(*int32)(unsafe.Add(a, uint32(s)+192))
	if hh == Ag {
		goto ay
	}
	Ah = *(*int32)(unsafe.Add(a, uint32(hh)))
	if 1073741823 < Ah {
		goto ay
	}
	Ai = Ah + -1
	*(*int32)(unsafe.Add(a, uint32(hh))) = Ai
	if Ai != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, hh)
	a = m.M
ay:
	Aj = 0
	*(*int32)(unsafe.Add(a, uint32(s)+192)) = Aj
	Ak = m.G1
	Fn8105(m, Ak+93336, cp, Ak+1715)
	a = m.M
	Fn8348(m, au, s+200, s+192, s+176)
	a = m.M
	OI = *(*int32)(unsafe.Add(a, uint32(s)+200))
	*(*int32)(unsafe.Add(a, uint32(s)+112)) = OI
	OJ = *(*int32)(unsafe.Add(a, uint32(s)+192))
	*(*int32)(unsafe.Add(a, uint32(s)+116)) = OJ
	OK = *(*int32)(unsafe.Add(a, uint32(s)+176))
	*(*int32)(unsafe.Add(a, uint32(s)+120)) = OK
	c2 = m.Env.PyTuple_FromArray(m, s+112, int32(3))
	a = m.M
	if c2 == Aj {
		a5 = an
		aM = au
		ap = s
		a6 = B
		a7 = av
		a8 = aw
		a9 = ax
		ba = ay
		goto l
	}
	OL = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	Al = *(*int32)(unsafe.Add(a, uint32(OL)+64))
	if Al != 0 {
		goto eU
	}
	OM = m.Env.PyObject_Call(m, ao, c2, int32(0))
	a = m.M
	bC = OM
bO:
	*(*int32)(unsafe.Add(a, uint32(s)+168)) = bC
	An = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < An {
		goto bP
	}
	Ao = An + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = Ao
	if Ao != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bP:
	*(*int32)(unsafe.Add(a, uint32(s)+188)) = 0
	Ap = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < Ap {
		goto bQ
	}
	Aq = Ap + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = Aq
	if Aq != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
bQ:
	if bC == 0 {
		a5 = an
		aM = au
		ap = s
		a6 = B
		a7 = av
		a8 = aw
		a9 = ax
		ba = ay
		goto l
	}
	Ar = Fn8345(m, an, bC, s+204)
	a = m.M
	As = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < As {
		goto bR
	}
	At = As + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = At
	if At != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
bR:
	*(*int32)(unsafe.Add(a, uint32(s)+168)) = 0
	if Ar == 1 {
		goto eV
	}
	if Ar != 0 {
		a5 = an
		aM = au
		ap = s
		a6 = B
		a7 = av
		a8 = aw
		a9 = ax
		ba = ay
		goto l
	}
	OT = *(*int32)(unsafe.Add(a, uint32(s)+204))
	Au = 0
	*(*int32)(unsafe.Add(a, uint32(s)+204)) = Au
	bD = an
	a4 = au
	aL = OT
	A = s
	bE = B
	bF = av
	c3 = Au
	bG = aw
	bH = ax
	bI = ay
	goto av
e:
	he = *(*int32)(unsafe.Add(a, uint32(X)+176))
	if he == 0 {
		an = ae
		au = af
		s = X
		B = ag
		av = ah
		cp = ai
		aw = aj
		ax = ak
		ay = al
		ao = am
		goto i
	}
	z8 = *(*int32)(unsafe.Add(a, uint32(he)))
	if 1073741823 < z8 {
		an = ae
		au = af
		s = X
		B = ag
		av = ah
		cp = ai
		aw = aj
		ax = ak
		ay = al
		ao = am
		goto i
	}
	z9 = z8 + -1
	*(*int32)(unsafe.Add(a, uint32(he))) = z9
	if z9 != 0 {
		an = ae
		au = af
		s = X
		B = ag
		av = ah
		cp = ai
		aw = aj
		ax = ak
		ay = al
		ao = am
		goto i
	}
	m.Env.X_Py_Dealloc(m, he)
	a = m.M
	an = ae
	au = af
	s = X
	B = ag
	av = ah
	cp = ai
	aw = aj
	ax = ak
	ay = al
	ao = am
	goto i
bS:
	g7 = zs
	nf = zt
bT:
	switch nf {
	case 0:
		goto eW
	default:
	}
	zP = *(*int32)(unsafe.Add(a, uint32(g7)+4))
	Of = m.G11
	Og = m.G1
	zQ = *(*int32)(unsafe.Add(a, uint32(Og)+uint32(_consts[183])))
	if zP == Of {
		goto eX
	}
	Oh = m.G33
	if zP != Oh {
		goto eY
	}
eX:
	Oi = Fn8344(m, g7, zQ)
	a = m.M
	no = Oi
eZ:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = no
	np = 435
	if no == 0 {
		ae = l0
		af = l1
		X = b
		ag = c
		ah = aH
		ai = np
		aj = aI
		ak = aJ
		al = aK
		am = a2
		goto e
	}
	nq = *(*int32)(unsafe.Add(a, uint32(b)+176))
	zR = *(*int32)(unsafe.Add(a, uint32(nq)))
	if 1073741823 < zR {
		goto bU
	}
	zS = zR + -1
	*(*int32)(unsafe.Add(a, uint32(nq))) = zS
	if zS != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, nq)
	a = m.M
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	Ok = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(Ok)+uint32(_consts[184])))
	Ol = m.G5
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if eB != Ol {
		goto e0
	}
	Om = m.G5
	if c1 != Om {
		goto x
	}
	eC = 1
y:
	nt = *(*int32)(unsafe.Add(a, uint32(b)+200))
	zV = *(*int32)(unsafe.Add(a, uint32(nt)))
	if 1073741823 < zV {
		goto bV
	}
	zW = zV + -1
	*(*int32)(unsafe.Add(a, uint32(nt))) = zW
	if zW != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, nt)
	a = m.M
bV:
	zX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = zX
	if eC == zX {
		goto e1
	}
	Ow = m.G1
	zY = *(*int32)(unsafe.Add(a, uint32(Ow)+uint32(_consts[185])))
	nu = *(*int32)(unsafe.Add(a, uint32(c)+96))
	Ox = *(*int32)(unsafe.Add(a, uint32(nu)+4))
	zZ = *(*int32)(unsafe.Add(a, uint32(Ox)+72))
	if zZ == 0 {
		goto e2
	}
	Oy = m.T0[zZ].(func(*base.Module, int32, int32) int32)(m, nu, zY)
	a = m.M
	co = Oy
e3:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = co
	z0 = 436
	if co == 0 {
		ae = l0
		af = l1
		X = b
		ag = c
		ah = aH
		ai = z0
		aj = aI
		ak = aJ
		al = aK
		am = a2
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = co
	z1 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < z1 {
		z2 = co
		goto e4
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = z1 + 1
	OA = *(*int32)(unsafe.Add(a, uint32(b)+176))
	z2 = OA
e4:
	nv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = nv
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = z2
	OB = m.G1
	OC = *(*int32)(unsafe.Add(a, uint32(OB)+uint32(_consts[186])))
	OD = m.Env.PyObject_VectorcallMethod(m, OC, b+112, int32(-2147483647), nv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = OD
	OE = *(*int32)(unsafe.Add(a, uint32(b)+176))
	Fn8067(m, OE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = nv
	nw = *(*int32)(unsafe.Add(a, uint32(b)+192))
	z3 = *(*int32)(unsafe.Add(a, uint32(nw)))
	if 1073741823 < z3 {
		goto bW
	}
	z4 = z3 + -1
	*(*int32)(unsafe.Add(a, uint32(nw))) = z4
	if z4 != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, nw)
	a = m.M
bW:
	z5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = z5
	hc = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if hc == z5 {
		ae = l0
		af = l1
		X = b
		ag = c
		ah = aH
		ai = z0
		aj = aI
		ak = aJ
		al = aK
		am = a2
		goto e
	}
	z6 = *(*int32)(unsafe.Add(a, uint32(hc)))
	if 1073741823 < z6 {
		goto bX
	}
	z7 = z6 + -1
	*(*int32)(unsafe.Add(a, uint32(hc))) = z7
	if z7 != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, hc)
	a = m.M
bX:
	hd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = hd
	Fn8067(m, ne)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = hd
	OF = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Fn8067(m, OF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = hd
	OG = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn8067(m, OG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = hd
	OH = *(*int32)(unsafe.Add(a, uint32(b)+188))
	aq = l0
	bJ = l1
	J = b
	Y = c
	bb = aH
	az = OH
	bc = aI
	bd = aJ
	be = aK
	goto r
e5:
	zq = yG + -1
	*(*int32)(unsafe.Add(a, uint32(mV))) = zq
	zr = b + 204
	if zq != 0 {
		eM = l0
		eN = l1
		eO = b
		eP = c
		eQ = d
		eR = zr
		eS = e
		eT = f
		eU = g
		goto q
	}
	Bb = l0
	Bc = l1
	Bd = mV
	Be = b
	Bf = c
	Bg = d
	Bh = zr
	Bi = e
	Bj = f
	Bk = g
	goto bI
z:
	zn = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < zn {
		goto bY
	}
	zo = zn + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = zo
	if zo != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
bY:
	zp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = zp
	h = l0
	i = l1
	j = zp
	k = b
	l = c
	n = g3
	o = g4
	p = g5
	q = g6
	r = 427
	goto a
az:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = gZ
	yZ = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < yZ {
		goto bZ
	}
	y0 = yZ + -1
	*(*int32)(unsafe.Add(a, uint32(ew))) = y0
	if y0 != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	NT = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	m8 = NT
e6:
	bB = *(*int32)(unsafe.Add(a, uint32(m8)))
	if bB == 0 {
		goto e7
	}
	NU = m.G5
	if bB != NU {
		goto e8
	}
e7:
	y1 = *(*int32)(unsafe.Add(a, uint32(m8)+4))
	if y1 != 0 {
		m8 = y1
		goto e6
	}
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ex
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ex
	y4 = ex
	m9 = ex
	y5 = ex
e9:
	NW = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = NW
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = m9
	y6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = y6
	na = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = na
	y7 = 429
	if na == y6 {
		ae = l0
		af = l1
		X = b
		ag = c
		ah = cj
		ai = y7
		aj = ck
		ak = cl
		al = cm
		am = cn
		goto e
	}
	y8 = m.G1
	NX = *(*int32)(unsafe.Add(a, uint32(y8)+uint32(_consts[187])))
	NY = *(*int32)(unsafe.Add(a, uint32(y8)+uint32(_consts[188])))
	NZ = m.Env.PyDict_SetItem(m, na, NX, NY)
	a = m.M
	if NZ < 0 {
		ae = l0
		af = l1
		X = b
		ag = c
		ah = cj
		ai = y7
		aj = ck
		ak = cl
		al = cm
		am = cn
		goto e
	}
	ey = m.G1
	N0 = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[189])))
	N1 = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[190])))
	N2 = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[191])))
	N3 = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[192])))
	nb = Fn8095(m, ey+806500, 8, N0, c, N1, N2, N3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = nb
	if nb != 0 {
		goto fa
	}
	an = l0
	au = l1
	s = b
	B = c
	av = cj
	cp = 429
	aw = ck
	ax = cl
	ay = cm
	ao = cn
	goto i
A:
	xO = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if xO == 0 {
		h = l0
		i = l1
		j = gO
		k = b
		l = c
		n = d
		o = e
		p = f
		q = g
		r = gP
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = xO
	xP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = xP
	cg = *(*int32)(unsafe.Add(a, uint32(c)+48))
	xQ = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < xQ {
		goto fb
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = xQ + 1
fb:
	bz = 423
	eo = m.Env.PyDict_New(m)
	a = m.M
	if eo == 0 {
		Bs = l0
		Bt = l1
		Bu = cg
		Bv = b
		Bw = c
		Bx = d
		By = e
		Bz = f
		BA = g
		BB = bz
		BC = xP
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eo
	xR = m.G1
	MW = *(*int32)(unsafe.Add(a, uint32(xR)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = MW
	MX = *(*int32)(unsafe.Add(a, uint32(xR)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cg
	MY = m.Env.PyObject_VectorcallMethod(m, MX, b+112, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = MY
	xS = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < xS {
		goto b0
	}
	xT = xS + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = xT
	if xT != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
b0:
	xU = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < xU {
		goto b1
	}
	xV = xU + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = xV
	if xV != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
b1:
	mG = 0
	gQ = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if gQ == mG {
		h = l0
		i = l1
		j = mG
		k = b
		l = c
		n = d
		o = e
		p = f
		q = g
		r = bz
		goto a
	}
	MZ = m.G1
	xW = *(*int32)(unsafe.Add(a, uint32(MZ)+uint32(_consts[194])))
	M0 = *(*int32)(unsafe.Add(a, uint32(gQ)+4))
	xX = *(*int32)(unsafe.Add(a, uint32(M0)+72))
	if xX == 0 {
		goto fc
	}
	M1 = m.T0[xX].(func(*base.Module, int32, int32) int32)(m, gQ, xW)
	a = m.M
	aG = M1
fd:
	if aG == 0 {
		h = l0
		i = l1
		j = mG
		k = b
		l = c
		n = d
		o = e
		p = f
		q = g
		r = bz
		goto a
	}
	mH = *(*int32)(unsafe.Add(a, uint32(b)+192))
	xY = *(*int32)(unsafe.Add(a, uint32(mH)))
	if 1073741823 < xY {
		goto b2
	}
	xZ = xY + -1
	*(*int32)(unsafe.Add(a, uint32(mH))) = xZ
	if xZ != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, mH)
	a = m.M
b2:
	mI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = mI
	M3 = m.G1
	x0 = *(*int32)(unsafe.Add(a, uint32(M3)+uint32(_consts[195])))
	M4 = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	x1 = *(*int32)(unsafe.Add(a, uint32(M4)+64))
	if x1 == mI {
		goto fe
	}
	M5 = m.G1
	M6 = m.Env.Py_EnterRecursiveCall(m, M5+11065)
	a = m.M
	if M6 != 0 {
		goto aA
	}
	x2 = 0
	x3 = m.T0[x1].(func(*base.Module, int32, int32, int32) int32)(m, aG, x0, x2)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if x3 == x2 {
		goto ff
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = x3
fg:
	x5 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < x5 {
		goto b3
	}
	x6 = x5 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = x6
	if x6 != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
b3:
	gR = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = gR
	x7 = *(*int32)(unsafe.Add(a, uint32(gR)))
	if 1073741823 < x7 {
		x8 = gR
		goto fh
	}
	*(*int32)(unsafe.Add(a, uint32(gR))) = x7 + 1
	Nb = *(*int32)(unsafe.Add(a, uint32(b)+196))
	x8 = Nb
fh:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = x8
	x9 = m.G1
	Nc = *(*int32)(unsafe.Add(a, uint32(x9)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Nc
	Nd = *(*int32)(unsafe.Add(a, uint32(x9)+uint32(_consts[197])))
	ya = 0
	Ne = m.Env.PyObject_VectorcallMethod(m, Nd, b+112, int32(-2147483646), ya)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = Ne
	gS = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if gS == ya {
		goto aB
	}
	yb = *(*int32)(unsafe.Add(a, uint32(gS)))
	if 1073741823 < yb {
		goto aB
	}
	yc = yb + -1
	*(*int32)(unsafe.Add(a, uint32(gS))) = yc
	if yc != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, gS)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	mK = *(*int32)(unsafe.Add(a, uint32(b)+192))
	yd = *(*int32)(unsafe.Add(a, uint32(mK)))
	if 1073741823 < yd {
		goto b4
	}
	ye = yd + -1
	*(*int32)(unsafe.Add(a, uint32(mK))) = ye
	if ye != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, mK)
	a = m.M
b4:
	mL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = mL
	yf = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if yf == mL {
		h = l0
		i = l1
		j = mL
		k = b
		l = c
		n = d
		o = e
		p = f
		q = g
		r = bz
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = yf
	Nf = m.G28
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Nf
	mM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = mM
	Ng = m.G1
	Nh = *(*int32)(unsafe.Add(a, uint32(Ng)+uint32(_consts[198])))
	yg = Fn8096(m, Nh, b+116, -2147483646)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = yg
	mN = *(*int32)(unsafe.Add(a, uint32(b)+176))
	yh = *(*int32)(unsafe.Add(a, uint32(mN)))
	if 1073741823 < yh {
		ch = yg
		goto fi
	}
	yi = yh + -1
	*(*int32)(unsafe.Add(a, uint32(mN))) = yi
	if yi != 0 {
		goto fj
	}
	m.Env.X_Py_Dealloc(m, mN)
	a = m.M
fj:
	Ni = *(*int32)(unsafe.Add(a, uint32(b)+200))
	ch = Ni
fi:
	yj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = yj
	if ch == yj {
		h = l0
		i = l1
		j = mM
		k = b
		l = c
		n = d
		o = e
		p = f
		q = g
		r = bz
		goto a
	}
	Nj = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	Nk = m.G31
	if Nj != Nk {
		goto fk
	}
	yk = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < yk {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = yk + 1
fl:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ch
fm:
	mO = *(*int32)(unsafe.Add(a, uint32(b)+200))
	ym = *(*int32)(unsafe.Add(a, uint32(mO)))
	if 1073741823 < ym {
		goto b5
	}
	yn = ym + -1
	*(*int32)(unsafe.Add(a, uint32(mO))) = yn
	if yn != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, mO)
	a = m.M
b5:
	Nl = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = Nl
	gT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = gT
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = gT
	Nm = m.G1
	yo = 424
	Nn = *(*int32)(unsafe.Add(a, uint32(c)+52))
	No = *(*int32)(unsafe.Add(a, uint32(Nm)+uint32(_consts[199])))
	yp = Fn8384(m, Nn, No)
	a = m.M
	if yp < gT {
		h = l0
		i = l1
		j = gT
		k = b
		l = c
		n = d
		o = e
		p = f
		q = g
		r = yo
		goto a
	}
	if yp != 0 {
		goto b6
	}
	Np = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Nq = m.G5
	if Np == Nq {
		goto b6
	}
	Nr = m.G1
	mP = 0
	Ns = *(*int32)(unsafe.Add(a, uint32(c)+76))
	Nt = *(*int32)(unsafe.Add(a, uint32(Nr)+uint32(_consts[200])))
	Nu = m.Env.PyObject_RichCompare(m, Ns, Nt, int32(5))
	a = m.M
	yq = Fn8328(m, Nu)
	a = m.M
	if yq < mP {
		h = l0
		i = l1
		j = mP
		k = b
		l = c
		n = d
		o = e
		p = f
		q = g
		r = yo
		goto a
	}
	if yq == 0 {
		goto fn
	}
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	mQ = *(*int32)(unsafe.Add(a, uint32(c)+64))
	yr = *(*int32)(unsafe.Add(a, uint32(mQ)))
	if 1073741823 < yr {
		bA = mQ
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(mQ))) = yr + 1
	Nv = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bA = Nv
fo:
	Nw = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	Nx = m.G21
	if Nw == Nx {
		goto fp
	}
	yw = -2147483648
	ep = bA
	yx = b + 116
fq:
	mT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = mT
	Ny = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Ny
	Nz = Fn8096(m, ep, yx, yw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = Nz
	NA = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn8067(m, NA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = mT
	yy = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < yy {
		goto b7
	}
	yz = yy + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = yz
	if yz != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
b7:
	yA = 425
	yB = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if yB == 0 {
		h = l0
		i = l1
		j = mT
		k = b
		l = c
		n = d
		o = e
		p = f
		q = g
		r = yA
		goto a
	}
	yC = Fn8345(m, l0, yB, b+204)
	a = m.M
	mU = *(*int32)(unsafe.Add(a, uint32(b)+176))
	yD = *(*int32)(unsafe.Add(a, uint32(mU)))
	if 1073741823 < yD {
		goto b8
	}
	yE = yD + -1
	*(*int32)(unsafe.Add(a, uint32(mU))) = yE
	if yE != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, mU)
	a = m.M
b8:
	yF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = yF
	if yC == 1 {
		goto fr
	}
	if yC != 0 {
		h = l0
		i = l1
		j = yF
		k = b
		l = c
		n = d
		o = e
		p = f
		q = g
		r = yA
		goto a
	}
	mV = *(*int32)(unsafe.Add(a, uint32(b)+204))
	yG = *(*int32)(unsafe.Add(a, uint32(mV)))
	if yG <= 1073741823 {
		goto e5
	}
	eM = l0
	eN = l1
	eO = b
	eP = c
	eQ = d
	eR = b + 204
	eS = e
	eT = f
	eU = g
	goto q
f:
	xN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = xN
	gO = xN
	gP = a1
	goto A
b9:
	MJ = m.G1
	xB = *(*int32)(unsafe.Add(a, uint32(MJ)+uint32(_consts[201])))
	mw = *(*int32)(unsafe.Add(a, uint32(c)+56))
	MK = *(*int32)(unsafe.Add(a, uint32(mw)+4))
	xC = *(*int32)(unsafe.Add(a, uint32(MK)+72))
	if xC == 0 {
		goto fs
	}
	ML = m.T0[xC].(func(*base.Module, int32, int32) int32)(m, mw, xB)
	a = m.M
	mx = ML
ft:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = mx
	gK = 405
	if mx == 0 {
		eV = d
		eW = e
		eX = f
		eY = g
		eZ = gK
		goto p
	}
	my = *(*int32)(unsafe.Add(a, uint32(b)+192))
	MN = *(*int32)(unsafe.Add(a, uint32(my)+4))
	MO = m.G21
	if MN == MO {
		goto fu
	}
	gL = b + 112 | 4
	gM = -2147483644
aC:
	MP = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = MP
	MQ = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = MQ
	MR = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = MR
	MS = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = MS
	MT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = MT
	MU = *(*int32)(unsafe.Add(a, uint32(b)+192))
	MV = Fn8096(m, MU, gL, gM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = MV
	gN = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if gN == 0 {
		goto aD
	}
	xH = *(*int32)(unsafe.Add(a, uint32(gN)))
	if 1073741823 < xH {
		goto aD
	}
	xI = xH + -1
	*(*int32)(unsafe.Add(a, uint32(gN))) = xI
	if xI != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, gN)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	mE = *(*int32)(unsafe.Add(a, uint32(b)+196))
	xJ = *(*int32)(unsafe.Add(a, uint32(mE)))
	if 1073741823 < xJ {
		goto ca
	}
	xK = xJ + -1
	*(*int32)(unsafe.Add(a, uint32(mE))) = xK
	if xK != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, mE)
	a = m.M
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	mF = *(*int32)(unsafe.Add(a, uint32(b)+192))
	xL = *(*int32)(unsafe.Add(a, uint32(mF)))
	if 1073741823 < xL {
		a1 = gK
		goto f
	}
	xM = xL + -1
	*(*int32)(unsafe.Add(a, uint32(mF))) = xM
	if xM != 0 {
		a1 = gK
		goto f
	}
	m.Env.X_Py_Dealloc(m, mF)
	a = m.M
	a1 = gK
	goto f
B:
	MG = *(*int32)(unsafe.Add(a, uint32(cf)+180))
	MH = *(*int32)(unsafe.Add(a, uint32(cf)+184))
	MI = *(*int32)(unsafe.Add(a, uint32(cf)+188))
	Fn8364(m, en, MG, MH, MI)
	a = m.M
	h = gD
	i = en
	j = 0
	k = cf
	l = gE
	n = gF
	o = gG
	p = gH
	q = gI
	r = gJ
	goto a
cb:
	MA = *(*int32)(unsafe.Add(a, uint32(mv)))
	MB = *(*int32)(unsafe.Add(a, uint32(mu)))
	MC = *(*int32)(unsafe.Add(a, uint32(mt)))
	Fn8364(m, gC, MA, MB, MC)
	a = m.M
	MD = *(*int32)(unsafe.Add(a, uint32(mr)))
	ME = *(*int32)(unsafe.Add(a, uint32(ms)))
	MF = *(*int32)(unsafe.Add(a, uint32(mq)))
	Fn8136(m, gC, MD, ME, MF)
	a = m.M
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(ms))) = cZ
	*(*int32)(unsafe.Add(a, uint32(mr))) = cZ
	*(*int32)(unsafe.Add(a, uint32(mq))) = cZ
	*(*int32)(unsafe.Add(a, uint32(mv))) = cZ
	*(*int32)(unsafe.Add(a, uint32(mu))) = cZ
	*(*int32)(unsafe.Add(a, uint32(mt))) = cZ
	gD = xt
	en = gC
	cf = xu
	gE = xv
	gF = xw
	gG = xx
	gH = xy
	gI = xz
	gJ = xA
	goto B
m:
	mo = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ce
	Fn8067(m, cY)
	a = m.M
	Mz = *(*int32)(unsafe.Add(a, uint32(b)+176))
	Fn8067(m, Mz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ce
	Fn8067(m, cX)
	a = m.M
	Fn8067(m, cS)
	a = m.M
	Fn8067(m, cP)
	a = m.M
	Fn8067(m, cR)
	a = m.M
	Fn8385(m, mo, b+164, b+168, b+172)
	a = m.M
	Fn8348(m, mo, b+152, b+156, b+160)
	a = m.M
	mp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	xr = *(*int32)(unsafe.Add(a, uint32(mp)))
	if 1073741823 < xr {
		goto cc
	}
	xs = xr + -1
	*(*int32)(unsafe.Add(a, uint32(mp))) = xs
	if xs != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, mp)
	a = m.M
cc:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	xt = l0
	gC = mo
	mq = b + 160
	xu = b
	xv = c
	xw = cQ
	mr = b + 152
	ms = b + 156
	xx = cT
	xy = cU
	xz = cV
	xA = cW
	mt = b + 172
	mu = b + 168
	mv = b + 164
	goto cb
C:
	*(*int32)(unsafe.Add(a, uint32(em)+204)) = gB
	dj = gA
	e7 = em
	goto n
aE:
	*(*int32)(unsafe.Add(a, uint32(cO)+200)) = 0
	xp = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < xp {
		gA = ej
		em = cO
		gB = el
		goto C
	}
	xq = xp + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = xq
	if xq != 0 {
		gA = ej
		em = cO
		gB = el
		goto C
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
	gA = ej
	em = cO
	gB = el
	goto C
cd:
	wZ = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	gx = *(*int32)(unsafe.Add(a, uint32(wZ)))
	*(*int32)(unsafe.Add(a, uint32(wZ))) = wY
	if gx == 0 {
		goto aF
	}
	w0 = *(*int32)(unsafe.Add(a, uint32(gx)))
	if 1073741823 < w0 {
		goto aF
	}
	w1 = w0 + -1
	*(*int32)(unsafe.Add(a, uint32(gx))) = w1
	if w1 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, gx)
	a = m.M
aF:
	if ei == 0 {
		goto aG
	}
	w2 = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < w2 {
		goto aG
	}
	w3 = w2 + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = w3
	if w3 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
aG:
	if eh == 0 {
		goto aH
	}
	w4 = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < w4 {
		goto aH
	}
	w5 = w4 + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = w5
	if w5 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
aH:
	w6 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	gy = *(*int32)(unsafe.Add(a, uint32(w6)))
	*(*int32)(unsafe.Add(a, uint32(w6))) = wX
	if gy == 0 {
		goto aI
	}
	w7 = *(*int32)(unsafe.Add(a, uint32(gy)))
	if 1073741823 < w7 {
		goto aI
	}
	w8 = w7 + -1
	*(*int32)(unsafe.Add(a, uint32(gy))) = w8
	if w8 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, gy)
	a = m.M
aI:
	if ef == 0 {
		goto aJ
	}
	w9 = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < w9 {
		goto aJ
	}
	xa = w9 + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = xa
	if xa != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
aJ:
	if eg == 0 {
		goto aK
	}
	xb = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < xb {
		goto aK
	}
	xc = xb + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = xc
	if xc != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
aK:
	mn = *(*int32)(unsafe.Add(a, uint32(b)+204))
	xd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = xd
	if by == xd {
		gA = l0
		em = b
		gB = mn
		goto C
	}
	Mp = m.G1
	xe = *(*int32)(unsafe.Add(a, uint32(Mp)+uint32(_consts[182])))
	Mq = *(*int32)(unsafe.Add(a, uint32(by)+4))
	xf = *(*int32)(unsafe.Add(a, uint32(Mq)+64))
	if xf != 0 {
		goto fv
	}
	Mr = m.Env.PyObject_Call(m, by, xe, int32(0))
	a = m.M
	cd = Mr
ce:
	xh = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < xh {
		goto cf
	}
	xi = xh + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = xi
	if xi != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
cf:
	xj = 381
	if cd == 0 {
		u = l0
		v = l1
		t = b
		w = xj
		goto b
	}
	xk = Fn8345(m, l0, cd, b+204)
	a = m.M
	xl = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < xl {
		goto cg
	}
	xm = xl + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = xm
	if xm != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
cg:
	if xk == 1 {
		goto fw
	}
	if xk != 0 {
		u = l0
		v = l1
		t = b
		w = xj
		goto b
	}
	My = *(*int32)(unsafe.Add(a, uint32(b)+204))
	ej = l0
	ek = My
	cO = b
	el = mn
	goto aE
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	wO = *(*int32)(unsafe.Add(a, uint32(gw)))
	if 1073741823 < wO {
		goto ci
	}
	wP = wO + -1
	*(*int32)(unsafe.Add(a, uint32(gw))) = wP
	if wP != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, gw)
	a = m.M
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	mk = *(*int32)(unsafe.Add(a, uint32(b)+196))
	wQ = *(*int32)(unsafe.Add(a, uint32(mk)))
	if 1073741823 < wQ {
		goto cj
	}
	wR = wQ + -1
	*(*int32)(unsafe.Add(a, uint32(mk))) = wR
	if wR != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, mk)
	a = m.M
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	ml = *(*int32)(unsafe.Add(a, uint32(b)+192))
	wS = *(*int32)(unsafe.Add(a, uint32(ml)))
	if 1073741823 < wS {
		goto ck
	}
	wT = wS + -1
	*(*int32)(unsafe.Add(a, uint32(ml))) = wT
	if wT != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, ml)
	a = m.M
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	mm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	wU = *(*int32)(unsafe.Add(a, uint32(mm)))
	if 1073741823 < wU {
		goto cl
	}
	wV = wU + -1
	*(*int32)(unsafe.Add(a, uint32(mm))) = wV
	if wV != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, mm)
	a = m.M
cl:
	wW = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = wW
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = wJ
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = wW
	Mm = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Mn = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Mo = *(*int32)(unsafe.Add(a, uint32(b)+180))
	wX = wK
	wY = Mn
	by = wL
	ef = wM
	eg = wN
	eh = Mm
	ei = Mo
	goto cd
cm:
	wI = 0
	bf = l0
	bM = l1
	cq = gs
	x = b
	ar = c
	bN = d
	cr = wI
	bg = e
	bO = f
	bP = g
	hF = ed
	cs = wI
	ct = a0
	goto v
fx:
	Mk = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Ml = *(*int32)(unsafe.Add(a, uint32(b)+204))
	wJ = Ml
	wK = d
	gw = Mk
	wL = e
	wM = f
	wN = g
	goto ch
fy:
	lJ = 0
	K8 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	K9 = m.Env.PyObject_Size(m, K8)
	a = m.M
	switch K9 + 1 {
	case 0:
		bf = l0
		bM = l1
		cq = cG
		x = b
		ar = c
		bN = d
		cr = lJ
		bg = e
		bO = f
		bP = g
		hF = 417
		cs = lJ
		ct = lJ
		goto v
	default:
	case 2:
		goto fz
	}
	gs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = gs
	ed = 421
	LR = m.G1
	LS = *(*int32)(unsafe.Add(a, uint32(LR)+uint32(_consts[202])))
	a0 = Fn8098(m, LS)
	a = m.M
	if a0 == gs {
		h = l0
		i = l1
		j = gs
		k = b
		l = c
		n = d
		o = e
		p = f
		q = g
		r = ed
		goto a
	}
	LT = m.G1
	wu = *(*int32)(unsafe.Add(a, uint32(LT)+uint32(_consts[203])))
	mb = *(*int32)(unsafe.Add(a, uint32(c)+56))
	LU = *(*int32)(unsafe.Add(a, uint32(mb)+4))
	wv = *(*int32)(unsafe.Add(a, uint32(LU)+72))
	if wv == 0 {
		goto fA
	}
	LV = m.T0[wv].(func(*base.Module, int32, int32) int32)(m, mb, wu)
	a = m.M
	mc = LV
fB:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = mc
	if mc == 0 {
		goto cm
	}
	LX = m.G1
	ww = *(*int32)(unsafe.Add(a, uint32(LX)+uint32(_consts[204])))
	md = *(*int32)(unsafe.Add(a, uint32(c)+88))
	LY = *(*int32)(unsafe.Add(a, uint32(md)+4))
	wx = *(*int32)(unsafe.Add(a, uint32(LY)+72))
	if wx == 0 {
		goto fC
	}
	LZ = m.T0[wx].(func(*base.Module, int32, int32) int32)(m, md, ww)
	a = m.M
	me = LZ
fD:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = me
	if me == 0 {
		goto cm
	}
	Ma = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	Mb = m.G21
	if Ma == Mb {
		goto fE
	}
	gt = -2147483643
	cc = a0
	gu = d0
aL:
	Mc = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Mc
	Md = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Md
	Me = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Me
	Mf = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Mf
	Mg = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Mg
	Mh = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Mh
	Mi = Fn8096(m, cc, gu, gt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = Mi
	Mj = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn8067(m, Mj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	mi = *(*int32)(unsafe.Add(a, uint32(b)+196))
	wC = *(*int32)(unsafe.Add(a, uint32(mi)))
	if 1073741823 < wC {
		goto cn
	}
	wD = wC + -1
	*(*int32)(unsafe.Add(a, uint32(mi))) = wD
	if wD != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, mi)
	a = m.M
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	mj = *(*int32)(unsafe.Add(a, uint32(b)+176))
	wE = *(*int32)(unsafe.Add(a, uint32(mj)))
	if 1073741823 < wE {
		goto co
	}
	wF = wE + -1
	*(*int32)(unsafe.Add(a, uint32(mj))) = wF
	if wF != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, mj)
	a = m.M
co:
	gv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = gv
	wG = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < wG {
		gO = gv
		gP = ed
		goto A
	}
	wH = wG + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = wH
	if wH != 0 {
		gO = gv
		gP = ed
		goto A
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
	gO = gv
	gP = ed
	goto A
fF:
	gm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = gm
	KS = m.G1
	KT = *(*int32)(unsafe.Add(a, uint32(KS)+uint32(_consts[202])))
	vA = Fn8098(m, KT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = vA
	ea = 416
	if vA == gm {
		h = l0
		i = l1
		j = gm
		k = b
		l = c
		n = d
		o = e
		p = f
		q = g
		r = ea
		goto a
	}
	KU = m.G1
	vB = *(*int32)(unsafe.Add(a, uint32(KU)+uint32(_consts[201])))
	lz = *(*int32)(unsafe.Add(a, uint32(c)+56))
	KV = *(*int32)(unsafe.Add(a, uint32(lz)+4))
	vC = *(*int32)(unsafe.Add(a, uint32(KV)+72))
	if vC == 0 {
		goto fG
	}
	KW = m.T0[vC].(func(*base.Module, int32, int32) int32)(m, lz, vB)
	a = m.M
	lA = KW
fH:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = lA
	if lA == 0 {
		h = l0
		i = l1
		j = gm
		k = b
		l = c
		n = d
		o = e
		p = f
		q = g
		r = ea
		goto a
	}
	lB = *(*int32)(unsafe.Add(a, uint32(b)+192))
	KY = *(*int32)(unsafe.Add(a, uint32(lB)+4))
	KZ = m.G21
	if KY != KZ {
		gn = -2147483644
		gp = d0
		goto aM
	}
	lC = *(*int32)(unsafe.Add(a, uint32(lB)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = lC
	lD = *(*int32)(unsafe.Add(a, uint32(lB)+8))
	vD = *(*int32)(unsafe.Add(a, uint32(lC)))
	if 1073741823 < vD {
		goto fI
	}
	*(*int32)(unsafe.Add(a, uint32(lC))) = vD + 1
fI:
	vE = *(*int32)(unsafe.Add(a, uint32(lD)))
	if 1073741823 < vE {
		goto fJ
	}
	*(*int32)(unsafe.Add(a, uint32(lD))) = vE + 1
fJ:
	lE = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = lD
	lF = 5
	lG = b + 112
	vF = *(*int32)(unsafe.Add(a, uint32(lE)))
	if 1073741823 < vF {
		gn = lF
		gp = lG
		goto aM
	}
	vG = vF + -1
	*(*int32)(unsafe.Add(a, uint32(lE))) = vG
	if vG != 0 {
		gn = lF
		gp = lG
		goto aM
	}
	m.Env.X_Py_Dealloc(m, lE)
	a = m.M
	gn = lF
	gp = lG
aM:
	K0 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = K0
	K1 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = K1
	K2 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = K2
	K3 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = K3
	K4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = K4
	K5 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	K6 = Fn8096(m, K5, gp, gn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = K6
	K7 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn8067(m, K7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	lH = *(*int32)(unsafe.Add(a, uint32(b)+176))
	vH = *(*int32)(unsafe.Add(a, uint32(lH)))
	if 1073741823 < vH {
		goto cp
	}
	vI = vH + -1
	*(*int32)(unsafe.Add(a, uint32(lH))) = vI
	if vI != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, lH)
	a = m.M
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	lI = *(*int32)(unsafe.Add(a, uint32(b)+192))
	vJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	if 1073741823 < vJ {
		a1 = ea
		goto f
	}
	vK = vJ + -1
	*(*int32)(unsafe.Add(a, uint32(lI))) = vK
	if vK != 0 {
		a1 = ea
		goto f
	}
	m.Env.X_Py_Dealloc(m, lI)
	a = m.M
	a1 = ea
	goto f
fK:
	KM = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = KM
	KN = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = KN
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = e
	KO = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = KO
	KP = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = KP
	KQ = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = KQ
	KR = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = KR
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	H = b
	goto c
aN:
	gl = 0
	cP = gl
	cQ = lt
	cR = lu
	cS = gl
	cT = lv
	cU = lw
	cV = lx
	cW = ly
	cX = gl
	cY = gl
	goto m
fL:
	gb = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	gc = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = gc
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = gc
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = gc
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = gb
	if gb == gc {
		goto aO
	}
	lc = *(*int32)(unsafe.Add(a, uint32(gb)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = lc
	uN = *(*int32)(unsafe.Add(a, uint32(lc)))
	if 1073741823 < uN {
		goto fM
	}
	*(*int32)(unsafe.Add(a, uint32(lc))) = uN + 1
fM:
	gd = *(*int32)(unsafe.Add(a, uint32(gb)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = gd
	if gd == 0 {
		goto aO
	}
	uO = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < uO {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(gd))) = uO + 1
aO:
	J5 = m.G1
	J6 = *(*int32)(unsafe.Add(a, uint32(J5)+uint32(_consts[205])))
	ld = Fn8098(m, J6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ld
	if ld != 0 {
		goto fN
	}
	gD = l0
	en = l1
	cf = b
	gE = c
	gF = d
	gG = e
	gH = f
	gI = g
	gJ = 411
	goto B
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ga
	k8 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	uE = *(*int32)(unsafe.Add(a, uint32(k8)))
	if 1073741823 < uE {
		goto cq
	}
	uF = uE + -1
	*(*int32)(unsafe.Add(a, uint32(k8))) = uF
	if uF != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, k8)
	a = m.M
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	k9 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	uG = *(*int32)(unsafe.Add(a, uint32(k9)))
	if 1073741823 < uG {
		goto cr
	}
	uH = uG + -1
	*(*int32)(unsafe.Add(a, uint32(k9))) = uH
	if uH != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, k9)
	a = m.M
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	la = *(*int32)(unsafe.Add(a, uint32(b)+192))
	uI = *(*int32)(unsafe.Add(a, uint32(la)))
	if 1073741823 < uI {
		goto cs
	}
	uJ = uI + -1
	*(*int32)(unsafe.Add(a, uint32(la))) = uJ
	if uJ != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, la)
	a = m.M
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	lb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	uK = *(*int32)(unsafe.Add(a, uint32(lb)))
	if 1073741823 < uK {
		goto ct
	}
	uL = uK + -1
	*(*int32)(unsafe.Add(a, uint32(lb))) = uL
	if uL != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, lb)
	a = m.M
ct:
	uM = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = uM
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ga
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = uM
	wX = k1
	wY = k2
	by = k3
	ef = k4
	eg = k5
	eh = k6
	ei = k7
	goto cd
fO:
	J4 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	ga = J4
	k1 = d
	k2 = b4
	k3 = e
	k4 = f
	k5 = g
	k6 = bt
	k7 = b5
	goto aP
D:
	kZ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(z)+168)) = aZ
	*(*int32)(unsafe.Add(a, uint32(z)+172)) = aZ
	*(*int32)(unsafe.Add(a, uint32(z)+164)) = aZ
	*(*int32)(unsafe.Add(a, uint32(z)+160)) = aZ
	*(*int32)(unsafe.Add(a, uint32(z)+156)) = aZ
	*(*int32)(unsafe.Add(a, uint32(z)+152)) = aZ
	Fn8067(m, aZ)
	a = m.M
	J3 = *(*int32)(unsafe.Add(a, uint32(z)+176))
	Fn8067(m, J3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+176)) = aZ
	Fn8067(m, f9)
	a = m.M
	Fn8067(m, f3)
	a = m.M
	Fn8067(m, f5)
	a = m.M
	Fn8067(m, aZ)
	a = m.M
	Fn8385(m, kZ, z+160, z+156, z+152)
	a = m.M
	Fn8348(m, kZ, z+172, z+168, z+164)
	a = m.M
	k0 = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	uC = *(*int32)(unsafe.Add(a, uint32(k0)))
	if 1073741823 < uC {
		goto cu
	}
	uD = uC + -1
	*(*int32)(unsafe.Add(a, uint32(k0))) = uD
	if uD != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, k0)
	a = m.M
cu:
	*(*int32)(unsafe.Add(a, uint32(cI)+12)) = 0
	xt = f2
	gC = kZ
	mq = z + 164
	xu = z
	xv = cI
	xw = f4
	mr = z + 172
	ms = z + 168
	xx = f6
	xy = f7
	xz = f8
	xA = 410
	mt = z + 152
	mu = z + 156
	mv = z + 160
	goto cb
cv:
	f2 = l0
	f3 = uw
	z = b
	cI = c
	f4 = ux
	f5 = uy
	f6 = uz
	f7 = uA
	f8 = uB
	f9 = 0
	goto D
aQ:
	uw = 0
	ux = kU
	uy = kV
	uz = kW
	uA = kX
	uB = kY
	goto cv
E:
	sN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = sN
	IA = m.G1
	sO = *(*int32)(unsafe.Add(a, uint32(IA)+uint32(_consts[206])))
	kz = *(*int32)(unsafe.Add(a, uint32(c)+56))
	IB = *(*int32)(unsafe.Add(a, uint32(kz)+4))
	sP = *(*int32)(unsafe.Add(a, uint32(IB)+72))
	if sP == sN {
		goto fP
	}
	IC = m.T0[sP].(func(*base.Module, int32, int32) int32)(m, kz, sO)
	a = m.M
	V = IC
fQ:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = V
	sQ = 400
	if V == 0 {
		eV = d
		eW = e
		eX = f
		eY = g
		eZ = sQ
		goto p
	}
	IE = m.G1
	sR = *(*int32)(unsafe.Add(a, uint32(IE)+uint32(_consts[207])))
	if V != sR {
		goto fR
	}
	dY = 1
	b1 = V
F:
	sV = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < sV {
		goto cw
	}
	sW = sV + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = sW
	if sW != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
cw:
	sX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = sX
	if dY == sX {
		goto aR
	}
	IL = *(*int32)(unsafe.Add(a, uint32(c)+28))
	IM = m.G5
	if IL == IM {
		goto aR
	}
	IN = m.G1
	kA = 0
	dZ = 402
	IO = *(*int32)(unsafe.Add(a, uint32(c)+52))
	IP = *(*int32)(unsafe.Add(a, uint32(IN)+uint32(_consts[199])))
	sY = Fn8338(m, IO, IP)
	a = m.M
	if sY < kA {
		h = l0
		i = l1
		j = kA
		k = b
		l = c
		n = d
		o = e
		p = f
		q = g
		r = dZ
		goto a
	}
	if sY == 0 {
		goto aS
	}
	kB = *(*int32)(unsafe.Add(a, uint32(c)+48))
	sZ = *(*int32)(unsafe.Add(a, uint32(kB)+4))
	IQ = m.G11
	IR = m.G1
	s0 = *(*int32)(unsafe.Add(a, uint32(IR)+uint32(_consts[208])))
	if sZ == IQ {
		goto fS
	}
	IS = m.G33
	if sZ != IS {
		goto fT
	}
fS:
	IT = Fn8344(m, kB, s0)
	a = m.M
	b2 = IT
fU:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b2
	if b2 == 0 {
		h = l0
		i = l1
		j = kA
		k = b
		l = c
		n = d
		o = e
		p = f
		q = g
		r = dZ
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b2
	s1 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < s1 {
		s2 = b2
		goto fV
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = s1 + 1
	IV = *(*int32)(unsafe.Add(a, uint32(b)+192))
	s2 = IV
fV:
	fQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fQ
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s2
	IW = m.G1
	IX = *(*int32)(unsafe.Add(a, uint32(IW)+uint32(_consts[209])))
	IY = m.Env.PyObject_VectorcallMethod(m, IX, b+112, int32(-2147483647), fQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = IY
	IZ = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn8067(m, IZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fQ
	kC = *(*int32)(unsafe.Add(a, uint32(b)+176))
	s3 = *(*int32)(unsafe.Add(a, uint32(kC)))
	if 1073741823 < s3 {
		goto cx
	}
	s4 = s3 + -1
	*(*int32)(unsafe.Add(a, uint32(kC))) = s4
	if s4 != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, kC)
	a = m.M
cx:
	s5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = s5
	s6 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if s6 == s5 {
		h = l0
		i = l1
		j = fQ
		k = b
		l = c
		n = d
		o = e
		p = f
		q = g
		r = dZ
		goto a
	}
	s7 = 0
	I0 = m.G1
	I1 = *(*int32)(unsafe.Add(a, uint32(I0)+uint32(_consts[210])))
	s8 = Fn8384(m, s6, I1)
	a = m.M
	if s8 < s7 {
		h = l0
		i = l1
		j = s7
		k = b
		l = c
		n = d
		o = e
		p = f
		q = g
		r = dZ
		goto a
	}
	fR = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if s8 == 0 {
		goto fW
	}
	s9 = 0
	I2 = m.G1
	I3 = *(*int32)(unsafe.Add(a, uint32(I2)+uint32(_consts[211])))
	ta = Fn8384(m, fR, I3)
	a = m.M
	if ta < s9 {
		h = l0
		i = l1
		j = s9
		k = b
		l = c
		n = d
		o = e
		p = f
		q = g
		r = dZ
		goto a
	}
	kD = *(*int32)(unsafe.Add(a, uint32(b)+200))
	tb = *(*int32)(unsafe.Add(a, uint32(kD)))
	if 1073741823 < tb {
		goto cy
	}
	tc = tb + -1
	*(*int32)(unsafe.Add(a, uint32(kD))) = tc
	if tc != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, kD)
	a = m.M
cy:
	td = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = td
	if ta == td {
		goto aS
	}
aR:
	tr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = tr
	ts = m.G1
	Jg = *(*int32)(unsafe.Add(a, uint32(ts)+uint32(_consts[191])))
	kE = *(*int32)(unsafe.Add(a, uint32(ts)+uint32(_consts[202])))
	Jh = *(*int32)(unsafe.Add(a, uint32(kE)+12))
	fV = m.Env.X_PyDict_GetItem_KnownHash(m, Jg, kE, Jh)
	a = m.M
	if fV == tr {
		goto fX
	}
	tt = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < tt {
		goto fY
	}
	*(*int32)(unsafe.Add(a, uint32(fV))) = tt + 1
fY:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fV
	goto b9
cz:
	fO = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fO
	sG = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < sG {
		sH = fO
		goto fZ
	}
	*(*int32)(unsafe.Add(a, uint32(fO))) = sG + 1
	Iv = *(*int32)(unsafe.Add(a, uint32(b)+192))
	sH = Iv
fZ:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = sH
	Iw = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Iw
	ky = 0
	Ix = m.G1
	Iy = *(*int32)(unsafe.Add(a, uint32(Ix)+uint32(_consts[212])))
	sI = m.Env.PyObject_VectorcallMethod(m, Iy, b+112, int32(-2147483646), ky)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = sI
	fP = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if fP == ky {
		dX = sI
		goto f0
	}
	sJ = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < sJ {
		goto cA
	}
	sK = sJ + -1
	*(*int32)(unsafe.Add(a, uint32(fP))) = sK
	if sK != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, fP)
	a = m.M
cA:
	Iz = *(*int32)(unsafe.Add(a, uint32(b)+200))
	dX = Iz
f0:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	if dX != 0 {
		goto f1
	}
	h = l0
	i = l1
	j = ky
	k = b
	l = c
	n = dT
	o = dU
	p = dV
	q = dW
	r = 395
	goto a
cB:
	HM = m.G1
	r2 = *(*int32)(unsafe.Add(a, uint32(HM)+uint32(_consts[213])))
	HN = *(*int32)(unsafe.Add(a, uint32(fI)+4))
	r3 = *(*int32)(unsafe.Add(a, uint32(HN)+72))
	if r3 == 0 {
		goto f2
	}
	HO = m.T0[r3].(func(*base.Module, int32, int32) int32)(m, fI, r2)
	a = m.M
	ka = HO
f3:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ka
	fJ = 393
	if ka == 0 {
		eV = K
		eW = L
		eX = N
		eY = O
		eZ = fJ
		goto p
	}
	kb = *(*int32)(unsafe.Add(a, uint32(b)+192))
	r4 = *(*int32)(unsafe.Add(a, uint32(kb)))
	if 1073741823 < r4 {
		goto cC
	}
	r5 = r4 + -1
	*(*int32)(unsafe.Add(a, uint32(kb))) = r5
	if r5 != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, kb)
	a = m.M
cC:
	r6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = r6
	HQ = m.G1
	r7 = *(*int32)(unsafe.Add(a, uint32(HQ)+uint32(_consts[214])))
	kc = *(*int32)(unsafe.Add(a, uint32(c)+88))
	HR = *(*int32)(unsafe.Add(a, uint32(kc)+4))
	r8 = *(*int32)(unsafe.Add(a, uint32(HR)+72))
	if r8 == r6 {
		goto f4
	}
	HS = m.T0[r8].(func(*base.Module, int32, int32) int32)(m, kc, r7)
	a = m.M
	kd = HS
f5:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = kd
	if kd == 0 {
		eV = K
		eW = L
		eX = N
		eY = O
		eZ = fJ
		goto p
	}
	ke = *(*int32)(unsafe.Add(a, uint32(b)+176))
	HU = *(*int32)(unsafe.Add(a, uint32(ke)+4))
	HV = m.G21
	if HU == HV {
		goto f6
	}
	fK = b + 116
	fL = -2147483647
aT:
	HW = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = HW
	HX = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = HX
	HY = *(*int32)(unsafe.Add(a, uint32(b)+176))
	HZ = Fn8096(m, HY, fK, fL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = HZ
	fM = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if fM == 0 {
		goto aU
	}
	sd = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < sd {
		goto aU
	}
	se = sd + -1
	*(*int32)(unsafe.Add(a, uint32(fM))) = se
	if se != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, fM)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	kk = *(*int32)(unsafe.Add(a, uint32(b)+192))
	sf = *(*int32)(unsafe.Add(a, uint32(kk)))
	if 1073741823 < sf {
		goto cD
	}
	sg = sf + -1
	*(*int32)(unsafe.Add(a, uint32(kk))) = sg
	if sg != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, kk)
	a = m.M
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	kl = *(*int32)(unsafe.Add(a, uint32(b)+176))
	sh = *(*int32)(unsafe.Add(a, uint32(kl)))
	if 1073741823 < sh {
		goto cE
	}
	si = sh + -1
	*(*int32)(unsafe.Add(a, uint32(kl))) = si
	if si != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, kl)
	a = m.M
cE:
	km = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = km
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if b0 == km {
		h = l0
		i = l1
		j = km
		k = b
		l = c
		n = K
		o = L
		p = N
		q = O
		r = fJ
		goto a
	}
	H0 = m.G9
	if b0 == H0 {
		goto cF
	}
	H1 = m.G10
	if b0 == H1 {
		goto cF
	}
	H2 = m.G5
	if b0 != H2 {
		goto f7
	}
cF:
	H3 = m.G9
	sl = base.B2i32(b0 != H3)
	fN = b0
f8:
	sm = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < sm {
		goto cG
	}
	sn = sm + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = sn
	if sn != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
cG:
	so = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = so
	if sl == so {
		dT = K
		dU = L
		dV = N
		dW = O
		goto cz
	}
	sp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = sp
	H5 = m.G1
	sq = *(*int32)(unsafe.Add(a, uint32(H5)+uint32(_consts[215])))
	kn = *(*int32)(unsafe.Add(a, uint32(c)+56))
	H6 = *(*int32)(unsafe.Add(a, uint32(kn)+4))
	sr = *(*int32)(unsafe.Add(a, uint32(H6)+72))
	if sr == sp {
		goto f9
	}
	H7 = m.T0[sr].(func(*base.Module, int32, int32) int32)(m, kn, sq)
	a = m.M
	aE = H7
ga:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aE
	dR = 394
	ko = 0
	if aE == ko {
		h = l0
		i = l1
		j = ko
		k = b
		l = c
		n = K
		o = L
		p = N
		q = O
		r = dR
		goto a
	}
	kp = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	H9 = m.G27
	if kp != H9 {
		goto gb
	}
	ss = *(*int32)(unsafe.Add(a, uint32(aE)))
	if ss < 1073741824 {
		goto gc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aE
gd:
	kq = *(*int32)(unsafe.Add(a, uint32(b)+192))
	st = *(*int32)(unsafe.Add(a, uint32(kq)))
	if 1073741823 < st {
		goto cH
	}
	su = st + -1
	*(*int32)(unsafe.Add(a, uint32(kq))) = su
	if su != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, kq)
	a = m.M
cH:
	kr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = kr
	ks = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ks
	sv = m.G1
	Im = *(*int32)(unsafe.Add(a, uint32(sv)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Im
	In = *(*int32)(unsafe.Add(a, uint32(sv)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = In
	Io = *(*int32)(unsafe.Add(a, uint32(ks)+8))
	sw = *(*int32)(unsafe.Add(a, uint32(ks)+16))
	sx = Fn8373(m, b+112, 3, Io+28, sw<<25>>31+int32(uint32(sw)>>2)&7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = sx
	if sx == kr {
		h = l0
		i = l1
		j = kr
		k = b
		l = c
		n = K
		o = L
		p = N
		q = O
		r = dR
		goto a
	}
	kt = *(*int32)(unsafe.Add(a, uint32(b)+196))
	sy = *(*int32)(unsafe.Add(a, uint32(kt)))
	if 1073741823 < sy {
		goto cI
	}
	sz = sy + -1
	*(*int32)(unsafe.Add(a, uint32(kt))) = sz
	if sz != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, kt)
	a = m.M
cI:
	ku = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ku
	Ip = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Ip
	Iq = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Iq
	Ir = m.G6
	Is = *(*int32)(unsafe.Add(a, uint32(Ir)))
	It = Fn8096(m, Is, b+104, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = It
	Iu = *(*int32)(unsafe.Add(a, uint32(b)+176))
	Fn8067(m, Iu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ku
	kv = *(*int32)(unsafe.Add(a, uint32(b)+192))
	sA = *(*int32)(unsafe.Add(a, uint32(kv)))
	if 1073741823 < sA {
		goto cJ
	}
	sB = sA + -1
	*(*int32)(unsafe.Add(a, uint32(kv))) = sB
	if sB != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, kv)
	a = m.M
cJ:
	sC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = sC
	sD = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if sD == sC {
		h = l0
		i = l1
		j = ku
		k = b
		l = c
		n = K
		o = L
		p = N
		q = O
		r = dR
		goto a
	}
	kw = 0
	Fn8141(m, sD, kw, kw)
	a = m.M
	kx = *(*int32)(unsafe.Add(a, uint32(b)+200))
	sE = *(*int32)(unsafe.Add(a, uint32(kx)))
	if 1073741823 < sE {
		goto cK
	}
	sF = sE + -1
	*(*int32)(unsafe.Add(a, uint32(kx))) = sF
	if sF != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, kx)
	a = m.M
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	h = l0
	i = l1
	j = kw
	k = b
	l = c
	n = K
	o = L
	p = N
	q = O
	r = dR
	goto a
cL:
	j8 = 383
	j9 = 0
	r0 = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < r0 {
		h = l0
		i = l1
		j = j9
		k = b
		l = c
		n = fD
		o = fF
		p = fG
		q = fH
		r = j8
		goto a
	}
	r1 = r0 + -1
	*(*int32)(unsafe.Add(a, uint32(fE))) = r1
	if r1 != 0 {
		h = l0
		i = l1
		j = j9
		k = b
		l = c
		n = fD
		o = fF
		p = fG
		q = fH
		r = j8
		goto a
	}
	m.Env.X_Py_Dealloc(m, fE)
	a = m.M
	h = l0
	i = l1
	j = j9
	k = b
	l = c
	n = fD
	o = fF
	p = fG
	q = fH
	r = j8
	goto a
ge:
	HI = m.G1
	rY = *(*int32)(unsafe.Add(a, uint32(HI)+uint32(_consts[218])))
	j7 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	HJ = *(*int32)(unsafe.Add(a, uint32(j7)+4))
	rZ = *(*int32)(unsafe.Add(a, uint32(HJ)+72))
	if rZ == 0 {
		goto gf
	}
	HK = m.T0[rZ].(func(*base.Module, int32, int32) int32)(m, j7, rY)
	a = m.M
	fC = HK
gg:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = fC
	if fC != 0 {
		goto gh
	}
	h = l0
	i = l1
	j = 0
	k = b
	l = c
	n = D
	o = E
	p = F
	q = G
	r = 397
	goto a
g:
	Fn8067(m, br)
	a = m.M
	Hc = *(*int32)(unsafe.Add(a, uint32(b)+176))
	Fn8067(m, Hc)
	a = m.M
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dM
	Hd = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn8067(m, Hd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dM
	He = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn8067(m, He)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dM
	Hf = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn8067(m, Hf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dM
	Hg = m.G63
	Hh = *(*int32)(unsafe.Add(a, uint32(Hg)))
	Hi = Fn8363(m, l1, Hh)
	a = m.M
	if Hi != 0 {
		goto gi
	}
	dP = 390
	dQ = 0
G:
	rV = 0
	rW = dP
	rX = dQ
gj:
	HF = *(*int32)(unsafe.Add(a, uint32(b)+188))
	HG = *(*int32)(unsafe.Add(a, uint32(b)+184))
	HH = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Fn8364(m, l1, HF, HG, HH)
	a = m.M
	ht = l0
	hu = l1
	hv = rV
	hw = b
	hx = c
	hy = bn
	hz = dM
	hA = bo
	hB = bp
	hC = bq
	hD = rW
	hE = rX
	goto w
aV:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = jW
	rt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = rt
	if cF == rt {
		goto aW
	}
	ru = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < ru {
		goto aW
	}
	rv = ru + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = rv
	if rv != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
aW:
	rw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = rw
	fy = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if fy == rw {
		goto aX
	}
	rx = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < rx {
		goto aX
	}
	ry = rx + -1
	*(*int32)(unsafe.Add(a, uint32(fy))) = ry
	if ry != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, fy)
	a = m.M
aX:
	rz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = rz
	fz = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if fz == rz {
		goto aY
	}
	rA = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < rA {
		goto aY
	}
	rB = rA + -1
	*(*int32)(unsafe.Add(a, uint32(fz))) = rB
	if rB != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, fz)
	a = m.M
aY:
	jX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = jX
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = jX
	rC = m.G1
	G4 = *(*int32)(unsafe.Add(a, uint32(rC)+uint32(_consts[191])))
	jY = *(*int32)(unsafe.Add(a, uint32(rC)+uint32(_consts[219])))
	G7 = *(*int32)(unsafe.Add(a, uint32(jY)+12))
	dL = m.Env.X_PyDict_GetItem_KnownHash(m, G4, jY, G7)
	a = m.M
	if dL == jX {
		goto gk
	}
	rD = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < rD {
		goto gl
	}
	*(*int32)(unsafe.Add(a, uint32(dL))) = rD + 1
gl:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dL
	fI = dL
	goto cB
s:
	Gw = m.G1
	qY = *(*int32)(unsafe.Add(a, uint32(Gw)+uint32(_consts[218])))
	jL = *(*int32)(unsafe.Add(a, uint32(c)+56))
	Gx = *(*int32)(unsafe.Add(a, uint32(jL)+4))
	qZ = *(*int32)(unsafe.Add(a, uint32(Gx)+72))
	if qZ == 0 {
		goto gm
	}
	Gy = m.T0[qZ].(func(*base.Module, int32, int32) int32)(m, jL, qY)
	a = m.M
	bY = Gy
gn:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bY
	if bY != 0 {
		goto gp
	}
	h = l0
	i = l1
	j = 0
	k = b
	l = c
	n = D
	o = E
	p = F
	q = G
	r = 385
	goto a
aZ:
	qp = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	Gc = m.G31
	if qp == Gc {
		goto gq
	}
	Gd = m.G32
	if qp != Gd {
		goto gr
	}
	qq = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	if qq != 2 {
		dE = qq
		goto cM
	}
	qr = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	ju = *(*int32)(unsafe.Add(a, uint32(qr)))
	qs = *(*int32)(unsafe.Add(a, uint32(ju)))
	if 1073741823 < qs {
		qt = qr
		goto gs
	}
	*(*int32)(unsafe.Add(a, uint32(ju))) = qs + 1
	Ge = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	qt = Ge
gs:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ju
	jv = *(*int32)(unsafe.Add(a, uint32(qt)+4))
	qu = *(*int32)(unsafe.Add(a, uint32(jv)))
	if qu <= 1073741823 {
		qB = qu
		jz = jv
		goto cN
	}
	dF = jv
cO:
	jA = *(*int32)(unsafe.Add(a, uint32(b)+192))
	qC = *(*int32)(unsafe.Add(a, uint32(jA)))
	if qC <= 1073741823 {
		goto gt
	}
	dH = b + 192
	dI = dF
H:
	*(*int32)(unsafe.Add(a, uint32(dH))) = 0
	jJ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Gv = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Gv
	qU = *(*int32)(unsafe.Add(a, uint32(jJ)))
	if 1073741823 < qU {
		goto cP
	}
	qV = qU + -1
	*(*int32)(unsafe.Add(a, uint32(jJ))) = qV
	if qV != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, jJ)
	a = m.M
cP:
	jK = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = dI
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	qW = *(*int32)(unsafe.Add(a, uint32(jK)))
	if 1073741823 < qW {
		D = aa
		E = ab
		F = ac
		G = ad
		goto s
	}
	qX = qW + -1
	*(*int32)(unsafe.Add(a, uint32(jK))) = qX
	if qX != 0 {
		D = aa
		E = ab
		F = ac
		G = ad
		goto s
	}
	m.Env.X_Py_Dealloc(m, jK)
	a = m.M
	D = aa
	E = ab
	F = ac
	G = ad
	goto s
cQ:
	if p8 != 0 {
		D = aV
		E = aB
		F = aW
		G = aX
		goto s
	}
	dC = *(*int32)(unsafe.Add(a, uint32(c)+72))
	FY = m.G9
	if dC == FY {
		goto cR
	}
	FZ = m.G10
	if dC == FZ {
		goto cR
	}
	F0 = m.G5
	if dC != F0 {
		goto gu
	}
cR:
	F1 = m.G9
	qb = base.B2i32(dC == F1)
gv:
	if qb == 0 {
		goto gw
	}
	F2 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	F3 = m.G5
	if F2 == F3 {
		D = aV
		E = aB
		F = aW
		G = aX
		goto s
	}
gw:
	dD = *(*int32)(unsafe.Add(a, uint32(c)+80))
	qc = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < qc {
		goto gx
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = qc + 1
gx:
	fu = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fu
	qd = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < qd {
		qe = fu
		goto gy
	}
	*(*int32)(unsafe.Add(a, uint32(fu))) = qd + 1
	F4 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	qe = F4
gy:
	fv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fv
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = qe
	F5 = m.G1
	F6 = *(*int32)(unsafe.Add(a, uint32(F5)+uint32(_consts[220])))
	F7 = m.Env.PyObject_VectorcallMethod(m, F6, b+112, int32(-2147483647), fv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = F7
	F8 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn8067(m, F8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fv
	qf = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if qf == fv {
		fD = aV
		fE = dD
		fF = aB
		fG = aW
		fH = aX
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = qf
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dD
	F9 = m.G1
	Ga = *(*int32)(unsafe.Add(a, uint32(F9)+uint32(_consts[221])))
	Gb = m.Env.PyObject_VectorcallMethod(m, Ga, b+112, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = Gb
	Fn8067(m, dD)
	a = m.M
	jr = *(*int32)(unsafe.Add(a, uint32(b)+200))
	qg = *(*int32)(unsafe.Add(a, uint32(jr)))
	if 1073741823 < qg {
		goto cS
	}
	qh = qg + -1
	*(*int32)(unsafe.Add(a, uint32(jr))) = qh
	if qh != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, jr)
	a = m.M
cS:
	js = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = js
	qi = 383
	qj = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if qj == js {
		h = l0
		i = l1
		j = js
		k = b
		l = c
		n = aV
		o = aB
		p = aW
		q = aX
		r = qi
		goto a
	}
	qk = Fn8345(m, l0, qj, b+204)
	a = m.M
	jt = *(*int32)(unsafe.Add(a, uint32(b)+192))
	ql = *(*int32)(unsafe.Add(a, uint32(jt)))
	if 1073741823 < ql {
		goto cT
	}
	qm = ql + -1
	*(*int32)(unsafe.Add(a, uint32(jt))) = qm
	if qm != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, jt)
	a = m.M
cT:
	qn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = qn
	if qk == 1 {
		goto gz
	}
	if qk != 0 {
		h = l0
		i = l1
		j = qn
		k = b
		l = c
		n = aV
		o = aB
		p = aW
		q = aX
		r = qi
		goto a
	}
	qo = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = qo
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	aC = qo
	aa = aV
	ab = aB
	ac = aW
	ad = aX
	goto aZ
cU:
	jq = 381
	p6 = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < p6 {
		u = l0
		v = l1
		t = b
		w = jq
		goto b
	}
	p7 = p6 + -1
	*(*int32)(unsafe.Add(a, uint32(ft))) = p7
	if p7 != 0 {
		u = l0
		v = l1
		t = b
		w = jq
		goto b
	}
	m.Env.X_Py_Dealloc(m, ft)
	a = m.M
	u = l0
	v = l1
	t = b
	w = jq
	goto b
I:
	p4 = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < p4 {
		goto cV
	}
	p5 = p4 + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = p5
	if p5 != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
cV:
	if dB != 0 {
		ft = dB
		goto cU
	}
	u = l0
	v = l1
	t = b
	w = 381
	goto b
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = jm
	pX = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < pX {
		goto cW
	}
	pY = pX + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = pY
	if pY != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
cW:
	FQ = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	jn = FQ
gA:
	bX = *(*int32)(unsafe.Add(a, uint32(jn)))
	if bX == 0 {
		goto gB
	}
	FR = m.G5
	if bX != FR {
		goto gC
	}
gB:
	pZ = *(*int32)(unsafe.Add(a, uint32(jn)+4))
	if pZ != 0 {
		jn = pZ
		goto gA
	}
	jo = 0
	aV = jo
	aW = jo
	aX = jo
gD:
	FT = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = FT
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	dA = *(*int32)(unsafe.Add(a, uint32(c)+68))
	FU = m.G9
	if dA == FU {
		goto cX
	}
	FV = m.G10
	if dA == FV {
		goto cX
	}
	FW = m.G5
	if dA != FW {
		goto gE
	}
cX:
	FX = m.G9
	p8 = base.B2i32(dA == FX)
	goto cQ
cY:
	D7 = m.G9
	if as == D7 {
		goto cZ
	}
	D8 = m.G10
	if as == D8 {
		goto cZ
	}
	D9 = m.G5
	if as != D9 {
		goto gF
	}
cZ:
	Ea = m.G9
	ok = base.B2i32(as == Ea)
gG:
	fa = *(*int32)(unsafe.Add(a, uint32(as)))
	if ok == 0 {
		goto gH
	}
	if 1073741823 < fa {
		goto c0
	}
	ol = fa + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ol
	if ol != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	iJ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	om = *(*int32)(unsafe.Add(a, uint32(iJ)+4))
	Eb = m.G11
	Ec = m.G1
	on = *(*int32)(unsafe.Add(a, uint32(Ec)+uint32(_consts[208])))
	if om == Eb {
		goto gI
	}
	Ed = m.G33
	if om != Ed {
		goto gJ
	}
gI:
	Ee = Fn8344(m, iJ, on)
	a = m.M
	bT = Ee
gK:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bT
	if bT != 0 {
		goto gL
	}
	u = l0
	v = l1
	t = b
	w = 370
	goto b
J:
	iI = m.Env.PyObject_RichCompare(m, aS, dk, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = iI
	if iI != 0 {
		as = iI
		goto cY
	}
	aA = l0
	aQ = l1
	U = b
	aR = 370
	goto d
eC:
	if l2 != 0 {
		di = l0
		cw = b
		goto o
	}
	u = l0
	v = l1
	t = b
	w = 440
	goto b
eB:
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = 0
	oh = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = 0
	if l2 != 0 {
		goto gM
	}
	u = l0
	v = l1
	t = b
	w = 381
	goto b
eA:
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = 0
	if l2 != 0 {
		goto gN
	}
	u = l0
	v = l1
	t = b
	w = 381
	goto b
ez:
	D3 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	D4 = *(*int32)(unsafe.Add(a, uint32(c)+100))
	h2 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = h2
	iF = *(*int32)(unsafe.Add(a, uint32(c)+112))
	oe = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int64)(unsafe.Add(a, uint32(c)+108)) = h2
	iG = *(*int32)(unsafe.Add(a, uint32(c)+120))
	iH = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int64)(unsafe.Add(a, uint32(c)+116)) = h2
	D5 = *(*int32)(unsafe.Add(a, uint32(c)+128))
	D6 = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int64)(unsafe.Add(a, uint32(c)+124)) = h2
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = D4
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = D3
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = D6
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = D5
	if l2 == 0 {
		bi = l0
		aO = l1
		bj = b
		df = iH
		bk = iF
		bl = iG
		goto k
	}
	of = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < of {
		bQ = l0
		bh = l1
		aN = l2
		C = b
		dd = c
		e1 = iH
		de = oe
		bR = iF
		bS = iG
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = of + 1
	bQ = l0
	bh = l1
	aN = l2
	C = b
	dd = c
	e1 = iH
	de = oe
	bR = iF
	bS = iG
	goto ab
ey:
	iB = *(*int32)(unsafe.Add(a, uint32(c)+104))
	iC = *(*int32)(unsafe.Add(a, uint32(c)+100))
	nK = 0
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = nK
	iD = *(*int32)(unsafe.Add(a, uint32(c)+112))
	iE = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int64)(unsafe.Add(a, uint32(c)+108)) = nK
	D1 = *(*int32)(unsafe.Add(a, uint32(c)+120))
	D2 = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int64)(unsafe.Add(a, uint32(c)+116)) = nK
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = D2
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = D1
	if l2 != 0 {
		goto gO
	}
	h = l0
	i = l1
	j = 0
	k = b
	l = c
	n = iE
	o = iC
	p = iB
	q = iD
	r = 427
	goto a
ex:
	DU = *(*int32)(unsafe.Add(a, uint32(c)+104))
	DV = *(*int32)(unsafe.Add(a, uint32(c)+100))
	h1 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = h1
	iw = *(*int32)(unsafe.Add(a, uint32(c)+112))
	ix = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int64)(unsafe.Add(a, uint32(c)+108)) = h1
	iy = *(*int32)(unsafe.Add(a, uint32(c)+120))
	iz = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int64)(unsafe.Add(a, uint32(c)+116)) = h1
	DW = *(*int32)(unsafe.Add(a, uint32(c)+128))
	iA = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int64)(unsafe.Add(a, uint32(c)+124)) = h1
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = DV
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = DU
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = iA
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = DW
	DX = *(*int32)(unsafe.Add(a, uint32(c)+132))
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = dm
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = DX
	DY = *(*int32)(unsafe.Add(a, uint32(c)+136))
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = dm
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = DY
	DZ = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = dm
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = DZ
	D0 = *(*int32)(unsafe.Add(a, uint32(c)+144))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = dm
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = D0
	if l2 == dm {
		a5 = l0
		aM = l1
		ap = b
		a6 = c
		a7 = iz
		a8 = ix
		a9 = iw
		ba = iy
		goto l
	}
	oc = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < oc {
		bD = l0
		a4 = l1
		aL = l2
		A = b
		bE = c
		bF = iz
		c3 = iA
		bG = ix
		bH = iw
		bI = iy
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = oc + 1
	bD = l0
	a4 = l1
	aL = l2
	A = b
	bE = c
	bF = iz
	c3 = iA
	bG = ix
	bH = iw
	bI = iy
	goto av
ew:
	n4 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	n5 = *(*int32)(unsafe.Add(a, uint32(c)+100))
	h0 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = h0
	n6 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	n7 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int64)(unsafe.Add(a, uint32(c)+108)) = h0
	n8 = *(*int32)(unsafe.Add(a, uint32(c)+120))
	iv = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int64)(unsafe.Add(a, uint32(c)+116)) = h0
	n9 = *(*int32)(unsafe.Add(a, uint32(c)+128))
	oa = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int64)(unsafe.Add(a, uint32(c)+124)) = h0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = iv
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = n8
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = oa
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = n9
	if l2 != 0 {
		goto gP
	}
	ae = l0
	af = l1
	X = b
	ag = c
	ah = n7
	ai = 435
	aj = n5
	ak = n4
	al = n6
	am = iv
	goto e
ev:
	iq = *(*int32)(unsafe.Add(a, uint32(c)+104))
	ir = *(*int32)(unsafe.Add(a, uint32(c)+100))
	nJ = 0
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = nJ
	is = *(*int32)(unsafe.Add(a, uint32(c)+112))
	it = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int64)(unsafe.Add(a, uint32(c)+108)) = nJ
	iu = *(*int32)(unsafe.Add(a, uint32(c)+120))
	e9 = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int64)(unsafe.Add(a, uint32(c)+116)) = nJ
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = e9
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = iu
	if l2 == 0 {
		g3 = it
		g4 = ir
		g5 = iq
		g6 = is
		c0 = e9
		goto z
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < n3 {
		gZ = l2
		cj = it
		ew = iu
		ck = ir
		cl = iq
		cm = is
		cn = e9
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = n3 + 1
	gZ = l2
	cj = it
	ew = iu
	ck = ir
	cl = iq
	cm = is
	cn = e9
	goto az
eu:
	nZ = *(*int32)(unsafe.Add(a, uint32(c)+104))
	n0 = *(*int32)(unsafe.Add(a, uint32(c)+100))
	Dm = 0
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = Dm
	n1 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	n2 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int64)(unsafe.Add(a, uint32(c)+108)) = Dm
	if l2 != 0 {
		c4 = l0
		c5 = l1
		c6 = b
		c7 = c
		c8 = n2
		c9 = n0
		da = nZ
		db = n1
		goto ak
	}
	h = l0
	i = l1
	j = 0
	k = b
	l = c
	n = n2
	o = n0
	p = nZ
	q = n1
	r = 425
	goto a
et:
	DP = *(*int32)(unsafe.Add(a, uint32(c)+104))
	nT = *(*int32)(unsafe.Add(a, uint32(c)+100))
	hZ = 0
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = hZ
	nU = *(*int32)(unsafe.Add(a, uint32(c)+112))
	DQ = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int64)(unsafe.Add(a, uint32(c)+108)) = hZ
	nV = *(*int32)(unsafe.Add(a, uint32(c)+120))
	nW = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int64)(unsafe.Add(a, uint32(c)+116)) = hZ
	nX = *(*int32)(unsafe.Add(a, uint32(c)+124))
	DR = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int64)(unsafe.Add(a, uint32(c)+124)) = hZ
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = nT
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = DP
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = DQ
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = DR
	DS = *(*int32)(unsafe.Add(a, uint32(c)+132))
	ip = 0
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = ip
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = DS
	DT = *(*int32)(unsafe.Add(a, uint32(c)+136))
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = ip
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = DT
	if l2 != 0 {
		goto gQ
	}
	lt = nV
	lu = ip
	lv = nU
	lw = nW
	lx = nX
	ly = 413
	goto aN
es:
	DM = *(*int32)(unsafe.Add(a, uint32(c)+104))
	DN = *(*int32)(unsafe.Add(a, uint32(c)+100))
	hY = 0
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = hY
	ii = *(*int32)(unsafe.Add(a, uint32(c)+112))
	DO = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int64)(unsafe.Add(a, uint32(c)+108)) = hY
	ij = *(*int32)(unsafe.Add(a, uint32(c)+120))
	ik = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int64)(unsafe.Add(a, uint32(c)+116)) = hY
	il = *(*int32)(unsafe.Add(a, uint32(c)+124))
	im = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int64)(unsafe.Add(a, uint32(c)+124)) = hY
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = DN
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = DM
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = DO
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = im
	in = *(*int32)(unsafe.Add(a, uint32(c)+132))
	e8 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = e8
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = in
	io = *(*int32)(unsafe.Add(a, uint32(c)+136))
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = e8
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = io
	if l2 == e8 {
		kU = ij
		kV = e8
		kW = ii
		kX = ik
		kY = il
		goto aQ
	}
	nS = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < nS {
		ga = l2
		k1 = ij
		k2 = in
		k3 = ii
		k4 = ik
		k5 = il
		k6 = im
		k7 = io
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = nS + 1
	ga = l2
	k1 = ij
	k2 = in
	k3 = ii
	k4 = ik
	k5 = il
	k6 = im
	k7 = io
	goto aP
er:
	ib = *(*int32)(unsafe.Add(a, uint32(c)+104))
	ic = *(*int32)(unsafe.Add(a, uint32(c)+100))
	nI = 0
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = nI
	id = *(*int32)(unsafe.Add(a, uint32(c)+108))
	ie = 0
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = ie
	ig = *(*int32)(unsafe.Add(a, uint32(c)+112))
	ih = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = nI
	DK = *(*int32)(unsafe.Add(a, uint32(c)+124))
	DL = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = nI
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ih
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = DL
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = DK
	if l2 == ie {
		bn = id
		bo = ic
		bp = ib
		bq = ig
		br = ie
		goto g
	}
	nR = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < nR {
		jW = l2
		K = id
		cF = ih
		L = ic
		N = ib
		O = ig
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = nR + 1
	jW = l2
	K = id
	cF = ih
	L = ic
	N = ib
	O = ig
	goto aV
eq:
	h7 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	h8 = *(*int32)(unsafe.Add(a, uint32(c)+100))
	Dl = 0
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = Dl
	h9 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	ia = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int64)(unsafe.Add(a, uint32(c)+108)) = Dl
	if l2 != 0 {
		goto gR
	}
	h = l0
	i = l1
	j = 0
	k = b
	l = c
	n = ia
	o = h8
	p = h7
	q = h9
	r = 383
	goto a
ep:
	h5 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	h6 = *(*int32)(unsafe.Add(a, uint32(c)+100))
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = 0
	if l2 == 0 {
		dB = h6
		cE = h5
		goto I
	}
	nP = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < nP {
		jm = l2
		dz = h6
		aB = h5
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = nP + 1
	jm = l2
	dz = h6
	aB = h5
	goto a0
eo:
	Dp = m.G5
	if l2 == Dp {
		goto gS
	}
	nL = 368
	if l2 == 0 {
		u = l0
		v = l1
		t = b
		w = nL
		goto b
	}
	Dq = m.G1
	Dr = m.G12
	Ds = *(*int32)(unsafe.Add(a, uint32(Dr)))
	m.Env.PyErr_SetString(m, Ds, Dq+57674)
	a = m.M
	u = l0
	v = l1
	t = b
	w = nL
	goto b
gS:
	h3 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	nM = *(*int32)(unsafe.Add(a, uint32(h3)+4))
	Dt = m.G11
	Du = m.G1
	nN = *(*int32)(unsafe.Add(a, uint32(Du)+uint32(_consts[183])))
	if nM == Dt {
		goto gT
	}
	Dv = m.G33
	if nM != Dv {
		goto gU
	}
gT:
	Dw = Fn8344(m, h3, nN)
	a = m.M
	aS = Dw
gV:
	if aS != 0 {
		goto gW
	}
	u = l0
	v = l1
	t = b
	w = 369
	goto b
gU:
	Dx = m.Env.PyObject_GetItem(m, h3, nN)
	a = m.M
	aS = Dx
	goto gV
gW:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aS
	Dy = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(Dy)+uint32(_consts[199])))
	Dz = m.G5
	if dk != Dz {
		goto gX
	}
	DA = m.G5
	DB = m.G9
	if aS != DA {
		goto J
	}
	dl = DB
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dl
	as = dl
	goto cY
gX:
	h4 = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	DC = m.G29
	if h4 == DC {
		goto J
	}
	DD = m.G28
	if h4 != DD {
		goto gY
	}
	DE = m.G9
	if aS == dk {
		dl = DE
		goto a1
	}
	goto J
gY:
	DF = m.G27
	if h4 != DF {
		goto J
	}
	DG = m.G9
	if aS == dk {
		dl = DG
		goto a1
	}
	DH = m.G10
	DI = m.G9
	DJ = m.Env.PyUnicode_Equal(m, aS, dk)
	a = m.M
	if DJ != 0 {
		goto gZ
	}
	nO = DH
g0:
	dl = nO
	goto a1
gZ:
	nO = DI
	goto g0
gR:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = l2
	nQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < nQ {
		aC = l2
		aa = ia
		ab = h8
		ac = h7
		ad = h9
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = nQ + 1
	aC = l2
	aa = ia
	ab = h8
	ac = h7
	ad = h9
	goto aZ
gQ:
	nY = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < nY {
		goto g1
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = nY + 1
g1:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = l2
	wJ = l2
	wK = nV
	gw = nT
	wL = nU
	wM = nW
	wN = nX
	goto ch
gP:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = l2
	ob = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ob {
		goto g2
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ob + 1
g2:
	zs = l2
	aH = n7
	zt = 1
	aI = n5
	aJ = n4
	aK = n6
	zu = oa
	a2 = iv
	zv = n9
	ne = n8
	goto bS
gO:
	od = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < od {
		eE = l0
		eF = l1
		eG = l2
		bL = b
		eH = c
		eI = iE
		eJ = iC
		eK = iB
		eL = iD
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = od + 1
	eE = l0
	eF = l1
	eG = l2
	bL = b
	eH = c
	eI = iE
	eJ = iC
	eK = iB
	eL = iD
	goto an
gN:
	og = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < og {
		e2 = l0
		e3 = l1
		e4 = l2
		dg = b
		e5 = c
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = og + 1
	e2 = l0
	e3 = l1
	e4 = l2
	dg = b
	e5 = c
	goto T
gM:
	oi = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < oi {
		ej = l0
		ek = l2
		cO = b
		el = oh
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = oi + 1
	ej = l0
	ek = l2
	cO = b
	el = oh
	goto aE
gF:
	oj = m.Env.PyObject_IsTrue(m, as)
	a = m.M
	if 0 <= oj {
		ok = oj
		goto gG
	}
	u = l0
	v = l1
	t = b
	w = 370
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = bV
	*(*int32)(unsafe.Add(a, uint32(bW))) = 0
	Ew = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(Ew)+uint32(_consts[199])))
	Ex = m.G5
	cx = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if dq != Ex {
		goto g3
	}
	Ey = m.G5
	Ez = m.G9
	if cx != Ey {
		goto K
	}
	dr = Ez
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dr
	cy = dr
g4:
	EI = m.G9
	if cy == EI {
		goto c1
	}
	EJ = m.G10
	if cy == EJ {
		goto c1
	}
	EK = m.G5
	if cy != EK {
		goto g5
	}
c1:
	EL = m.G9
	oG = base.B2i32(cy == EL)
g6:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+192))
	ff = *(*int32)(unsafe.Add(a, uint32(ds)))
	if oG == 0 {
		goto g7
	}
	if 1073741823 < ff {
		goto c2
	}
	oH = ff + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = oH
	if oH != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	iS = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = iS
	oI = *(*int32)(unsafe.Add(a, uint32(iS)))
	if 1073741823 < oI {
		goto g8
	}
	*(*int32)(unsafe.Add(a, uint32(iS))) = oI + 1
g8:
	iT = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = iT
	iU = 371
	if iT == 0 {
		u = l0
		v = l1
		t = b
		w = iU
		goto b
	}
	EM = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = EM
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = iT
	oJ = m.G1
	EN = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = EN
	EO = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[194])))
	oK = 0
	EP = m.Env.PyObject_VectorcallMethod(m, EO, b+112, int32(-2147483645), oK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = EP
	fg = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if fg == oK {
		goto a3
	}
	oL = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < oL {
		goto a3
	}
	oM = oL + -1
	*(*int32)(unsafe.Add(a, uint32(fg))) = oM
	if oM != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, fg)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	iV = *(*int32)(unsafe.Add(a, uint32(b)+196))
	oN = *(*int32)(unsafe.Add(a, uint32(iV)))
	if 1073741823 < oN {
		goto c3
	}
	oO = oN + -1
	*(*int32)(unsafe.Add(a, uint32(iV))) = oO
	if oO != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, iV)
	a = m.M
c3:
	oP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = oP
	oQ = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if oQ == oP {
		u = l0
		v = l1
		t = b
		w = iU
		goto b
	}
	EQ = m.G1
	ER = *(*int32)(unsafe.Add(a, uint32(EQ)+uint32(_consts[223])))
	oR = m.Env.PySequence_Contains(m, oQ, ER)
	a = m.M
	if oR < 0 {
		u = l0
		v = l1
		t = b
		w = iU
		goto b
	}
	iW = *(*int32)(unsafe.Add(a, uint32(b)+192))
	oS = *(*int32)(unsafe.Add(a, uint32(iW)))
	if 1073741823 < oS {
		goto c4
	}
	oT = oS + -1
	*(*int32)(unsafe.Add(a, uint32(iW))) = oT
	if oT != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, iW)
	a = m.M
c4:
	ES = m.G10
	ET = m.G9
	if oR == 1 {
		goto g9
	}
	dt = ES
ha:
	oU = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < oU {
		cA = dt
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = oU + 1
	cA = dt
t:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	EU = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(EU)+uint32(_consts[224])))
	EV = m.G5
	cB = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if du != EV {
		goto hb
	}
	EW = m.G5
	if cB != EW {
		goto L
	}
a4:
	fh = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fh
	o1 = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < o1 {
		o2 = fh
		goto hc
	}
	*(*int32)(unsafe.Add(a, uint32(fh))) = o1 + 1
	E6 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	o2 = E6
hc:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = o2
	E7 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = E7
	E8 = m.G1
	E9 = *(*int32)(unsafe.Add(a, uint32(E8)+uint32(_consts[225])))
	o3 = 0
	o4 = m.Env.PyObject_VectorcallMethod(m, E9, b+112, int32(-2147483646), o3)
	a = m.M
	fi = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if fi == o3 {
		goto a5
	}
	o5 = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < o5 {
		goto a5
	}
	o6 = o5 + -1
	*(*int32)(unsafe.Add(a, uint32(fi))) = o6
	if o6 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, fi)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	if o4 != 0 {
		goto hd
	}
	u = l0
	v = l1
	t = b
	w = 373
	goto b
c5:
	m.Env.X_Py_Dealloc(m, iP)
	a = m.M
	bV = iP
	bW = oD
	goto j
gJ:
	Ef = m.Env.PyObject_GetItem(m, iJ, on)
	a = m.M
	bT = Ef
	goto gK
gH:
	fb = b + 200
	if 1073741823 < fa {
		bV = as
		bW = fb
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = fa + 1
	dn = *(*int32)(unsafe.Add(a, uint32(b)+200))
	oo = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < oo {
		bV = dn
		bW = fb
		goto j
	}
	op = oo + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = op
	if op == 0 {
		iP = dn
		oD = fb
		goto c5
	}
	bV = dn
	bW = fb
	goto j
gL:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bT
	oq = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < oq {
		or = bT
		goto he
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = oq + 1
	Eg = *(*int32)(unsafe.Add(a, uint32(b)+196))
	or = Eg
he:
	iK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = iK
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = or
	Eh = m.G1
	Ei = *(*int32)(unsafe.Add(a, uint32(Eh)+uint32(_consts[209])))
	Ej = m.Env.PyObject_VectorcallMethod(m, Ei, b+112, int32(-2147483647), iK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = Ej
	fc = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if fc == iK {
		goto a6
	}
	os = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < os {
		goto a6
	}
	ot = os + -1
	*(*int32)(unsafe.Add(a, uint32(fc))) = ot
	if ot != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, fc)
	a = m.M
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	iL = *(*int32)(unsafe.Add(a, uint32(b)+192))
	ou = *(*int32)(unsafe.Add(a, uint32(iL)))
	if 1073741823 < ou {
		goto c6
	}
	ov = ou + -1
	*(*int32)(unsafe.Add(a, uint32(iL))) = ov
	if ov != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, iL)
	a = m.M
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	bU = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if bU == 0 {
		aA = l0
		aQ = l1
		U = b
		aR = 370
		goto d
	}
	Ek = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(Ek)+uint32(_consts[211])))
	El = m.G5
	if do != El {
		goto hf
	}
	Em = m.G5
	En = m.G9
	if bU != Em {
		goto M
	}
	fd = En
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fd
hg:
	iN = *(*int32)(unsafe.Add(a, uint32(b)+200))
	oy = *(*int32)(unsafe.Add(a, uint32(iN)))
	if 1073741823 < oy {
		goto c7
	}
	oz = oy + -1
	*(*int32)(unsafe.Add(a, uint32(iN))) = oz
	if oz != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, iN)
	a = m.M
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	fe = b + 192
	iO = *(*int32)(unsafe.Add(a, uint32(b)+192))
	oA = *(*int32)(unsafe.Add(a, uint32(iO)))
	if 1073741823 < oA {
		bV = iO
		bW = fe
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(iO))) = oA + 1
	dp = *(*int32)(unsafe.Add(a, uint32(b)+192))
	oB = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < oB {
		bV = dp
		bW = fe
		goto j
	}
	oC = oB + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = oC
	if oC != 0 {
		bV = dp
		bW = fe
		goto j
	}
	iP = dp
	oD = fe
	goto c5
M:
	ox = m.Env.PyObject_RichCompare(m, bU, do, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ox
	if ox != 0 {
		goto hg
	}
	u = l0
	v = l1
	t = b
	w = 370
	goto b
hf:
	iM = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	Eo = m.G29
	if iM == Eo {
		goto M
	}
	Ep = m.G28
	if iM != Ep {
		goto hh
	}
	Eq = m.G9
	if bU == do {
		fd = Eq
		goto a7
	}
	goto M
hh:
	Er = m.G27
	if iM != Er {
		goto M
	}
	Es = m.G9
	if bU == do {
		fd = Es
		goto a7
	}
	Et = m.G10
	Eu = m.G9
	Ev = m.Env.PyUnicode_Equal(m, bU, do)
	a = m.M
	if Ev != 0 {
		goto hi
	}
	ow = Et
hj:
	fd = ow
	goto a7
hi:
	ow = Eu
	goto hj
K:
	iR = m.Env.PyObject_RichCompare(m, cx, dq, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = iR
	if iR != 0 {
		cy = iR
		goto g4
	}
	u = l0
	v = l1
	t = b
	w = 371
	goto b
g3:
	iQ = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	EA = m.G29
	if iQ == EA {
		goto K
	}
	EB = m.G28
	if iQ != EB {
		goto hk
	}
	EC = m.G9
	if cx == dq {
		dr = EC
		goto a2
	}
	goto K
hk:
	ED = m.G27
	if iQ != ED {
		goto K
	}
	EE = m.G9
	if cx == dq {
		dr = EE
		goto a2
	}
	EF = m.G10
	EG = m.G9
	EH = m.Env.PyUnicode_Equal(m, cx, dq)
	a = m.M
	if EH != 0 {
		goto hl
	}
	oE = EF
hm:
	dr = oE
	goto a2
hl:
	oE = EG
	goto hm
g5:
	oF = m.Env.PyObject_IsTrue(m, cy)
	a = m.M
	if 0 <= oF {
		oG = oF
		goto g6
	}
	u = l0
	v = l1
	t = b
	w = 371
	goto b
g7:
	if 1073741823 < ff {
		cA = ds
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = ff + 1
	cz = *(*int32)(unsafe.Add(a, uint32(b)+192))
	oV = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < oV {
		cA = cz
		goto t
	}
	oW = oV + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = oW
	if oW != 0 {
		cA = cz
		goto t
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
	cA = cz
	goto t
g9:
	dt = ET
	goto ha
N:
	o9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = o9
	pa = m.G1
	Fa = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[191])))
	i0 = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[226])))
	Fb = *(*int32)(unsafe.Add(a, uint32(i0)+12))
	dv = m.Env.X_PyDict_GetItem_KnownHash(m, Fa, i0, Fb)
	a = m.M
	if dv == o9 {
		goto hn
	}
	pb = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < pb {
		goto ho
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = pb + 1
ho:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dv
	fj = dv
hp:
	Ff = *(*int32)(unsafe.Add(a, uint32(fj)+4))
	Fg = m.G21
	if Ff == Fg {
		goto hq
	}
	fk = b + 116
	fl = -2147483648
a8:
	Fh = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Fh
	Fi = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Fi
	Fj = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(Fj)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dw
	if dw == 0 {
		goto hr
	}
	ph = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < ph {
		pi = dw
		goto hs
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = ph + 1
	Fk = *(*int32)(unsafe.Add(a, uint32(b)+200))
	pi = Fk
hs:
	Fl = *(*int32)(unsafe.Add(a, uint32(b)+196))
	cC = m.Env.PyObject_Vectorcall(m, Fl, fk, fl, pi)
	a = m.M
	fm = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if fm == 0 {
		goto a9
	}
	pj = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < pj {
		goto a9
	}
	pk = pj + -1
	*(*int32)(unsafe.Add(a, uint32(fm))) = pk
	if pk != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, fm)
	a = m.M
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	i7 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	pl = *(*int32)(unsafe.Add(a, uint32(i7)))
	if 1073741823 < pl {
		goto c8
	}
	pm = pl + -1
	*(*int32)(unsafe.Add(a, uint32(i7))) = pm
	if pm != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, i7)
	a = m.M
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	pn = *(*int32)(unsafe.Add(a, uint32(i8)))
	if 1073741823 < pn {
		goto c9
	}
	po = pn + -1
	*(*int32)(unsafe.Add(a, uint32(i8))) = po
	if po != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, i8)
	a = m.M
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	if cC != 0 {
		goto ht
	}
hr:
	u = l0
	v = l1
	t = b
	w = 375
	goto b
da:
	if o0 == 0 {
		goto N
	}
	goto a4
L:
	oX = 372
	aT = m.Env.PyObject_RichCompare(m, cB, du, int32(2))
	a = m.M
	if aT == 0 {
		u = l0
		v = l1
		t = b
		w = oX
		goto b
	}
	E1 = m.G9
	if aT == E1 {
		goto db
	}
	E2 = m.G10
	if aT == E2 {
		goto db
	}
	E3 = m.G5
	if aT != E3 {
		goto hu
	}
db:
	E4 = m.G9
	iY = base.B2i32(aT == E4)
hv:
	oY = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < oY {
		goto dc
	}
	oZ = oY + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = oZ
	if oZ != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
dc:
	if iY < 0 {
		u = l0
		v = l1
		t = b
		w = oX
		goto b
	}
	o0 = iY
	goto da
hb:
	iX = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	EX = m.G29
	if iX == EX {
		goto L
	}
	EY = m.G28
	if iX != EY {
		goto hw
	}
	if cB == du {
		goto a4
	}
	goto L
hw:
	EZ = m.G27
	if iX != EZ {
		goto L
	}
	if cB == du {
		goto a4
	}
	E0 = m.Env.PyUnicode_Equal(m, cB, du)
	a = m.M
	o0 = base.B2i32(E0 != 0)
	goto da
hu:
	E5 = m.Env.PyObject_IsTrue(m, aT)
	a = m.M
	iY = E5
	goto hv
hd:
	iZ = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = o4
	o7 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	if 1073741823 < o7 {
		goto N
	}
	o8 = o7 + -1
	*(*int32)(unsafe.Add(a, uint32(iZ))) = o8
	if o8 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, iZ)
	a = m.M
	goto N
hn:
	pc = m.Env.PyErr_Occurred(m)
	a = m.M
	if pc == 0 {
		goto dd
	}
	Fc = m.G16
	Fd = *(*int32)(unsafe.Add(a, uint32(Fc)))
	Fe = m.Env.PyErr_GivenExceptionMatches(m, pc, Fd)
	a = m.M
	if Fe != 0 {
		goto hx
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	u = l0
	v = l1
	t = b
	w = 375
	goto b
dd:
	i1 = Fn8112(m, i0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = i1
	if i1 != 0 {
		fj = i1
		goto hp
	}
	u = l0
	v = l1
	t = b
	w = 375
	goto b
hx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto dd
hq:
	i2 = *(*int32)(unsafe.Add(a, uint32(fj)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = i2
	i3 = *(*int32)(unsafe.Add(a, uint32(fj)+8))
	pd = *(*int32)(unsafe.Add(a, uint32(i2)))
	if 1073741823 < pd {
		goto hy
	}
	*(*int32)(unsafe.Add(a, uint32(i2))) = pd + 1
hy:
	pe = *(*int32)(unsafe.Add(a, uint32(i3)))
	if 1073741823 < pe {
		goto hz
	}
	*(*int32)(unsafe.Add(a, uint32(i3))) = pe + 1
hz:
	i4 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = i3
	i5 = 1
	i6 = b + 112
	pf = *(*int32)(unsafe.Add(a, uint32(i4)))
	if 1073741823 < pf {
		fk = i6
		fl = i5
		goto a8
	}
	pg = pf + -1
	*(*int32)(unsafe.Add(a, uint32(i4))) = pg
	if pg != 0 {
		fk = i6
		fl = i5
		goto a8
	}
	m.Env.X_Py_Dealloc(m, i4)
	a = m.M
	fk = i6
	fl = i5
	goto a8
ht:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cC
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cC
	pp = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < pp {
		pq = cC
		goto hA
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = pp + 1
	Fm = *(*int32)(unsafe.Add(a, uint32(b)+196))
	pq = Fm
hA:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = pq
	pr = m.G1
	Fn = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Fn
	Fo = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[194])))
	ps = 0
	pt = m.Env.PyObject_VectorcallMethod(m, Fo, b+112, int32(-2147483646), ps)
	a = m.M
	Fp = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn8067(m, Fp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ps
	if pt == 0 {
		u = l0
		v = l1
		t = b
		w = 376
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = pt
	fn = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fn
	pu = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < pu {
		pv = fn
		goto hB
	}
	*(*int32)(unsafe.Add(a, uint32(fn))) = pu + 1
	Fq = *(*int32)(unsafe.Add(a, uint32(b)+196))
	pv = Fq
hB:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = pv
	pw = m.G1
	Fr = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Fr
	Fs = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[194])))
	px = 0
	py = m.Env.PyObject_VectorcallMethod(m, Fs, b+112, int32(-2147483646), px)
	a = m.M
	Ft = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn8067(m, Ft)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = px
	if py == 0 {
		u = l0
		v = l1
		t = b
		w = 377
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = py
	Fu = m.G5
	fo = *(*int32)(unsafe.Add(a, uint32(Fu)))
	if fo < 1073741824 {
		goto hC
	}
	Fv = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Fv
de:
	Fx = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = Fx
	pA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = pA
	Fy = m.G1
	Fz = *(*int32)(unsafe.Add(a, uint32(Fy)+uint32(_consts[230])))
	dx = Fn8098(m, Fz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dx
	pB = 381
	if dx == pA {
		aA = l0
		aQ = l1
		U = b
		aR = pB
		goto d
	}
	FA = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	FB = m.G21
	if FA == FB {
		goto hD
	}
	fp = b + 116
	fq = -2147483648
ba:
	pG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = pG
	FC = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = FC
	FD = *(*int32)(unsafe.Add(a, uint32(b)+200))
	aU = Fn8096(m, FD, fp, fq)
	a = m.M
	FE = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn8067(m, FE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = pG
	je = *(*int32)(unsafe.Add(a, uint32(b)+200))
	pH = *(*int32)(unsafe.Add(a, uint32(je)))
	if 1073741823 < pH {
		goto df
	}
	pI = pH + -1
	*(*int32)(unsafe.Add(a, uint32(je))) = pI
	if pI != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, je)
	a = m.M
df:
	pJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = pJ
	if aU == pJ {
		aA = l0
		aQ = l1
		U = b
		aR = pB
		goto d
	}
	FF = m.G1
	FG = *(*int32)(unsafe.Add(a, uint32(FF)+uint32(_consts[231])))
	cD = Fn8365(m, aU, FG)
	a = m.M
	if cD == 0 {
		ft = aU
		goto cU
	}
	pK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = pK
	FH = m.G1
	FI = *(*int32)(unsafe.Add(a, uint32(FH)+uint32(_consts[232])))
	dy = Fn8365(m, aU, FI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dy
	if dy == pK {
		dB = aU
		cE = cD
		goto I
	}
	FJ = *(*int32)(unsafe.Add(a, uint32(dy)+4))
	FK = m.G21
	if FJ == FK {
		goto hE
	}
	fr = b + 116
	fs = -2147483648
bb:
	pP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = pP
	FL = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = FL
	FM = *(*int32)(unsafe.Add(a, uint32(b)+192))
	FN = Fn8096(m, FM, fr, fs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = FN
	FO = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn8067(m, FO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = pP
	jk = *(*int32)(unsafe.Add(a, uint32(b)+192))
	pQ = *(*int32)(unsafe.Add(a, uint32(jk)))
	if 1073741823 < pQ {
		goto dg
	}
	pR = pQ + -1
	*(*int32)(unsafe.Add(a, uint32(jk))) = pR
	if pR != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, jk)
	a = m.M
dg:
	pS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = pS
	pT = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if pT == pS {
		dB = aU
		cE = cD
		goto I
	}
	pU = Fn8345(m, l0, pT, b+204)
	a = m.M
	jl = *(*int32)(unsafe.Add(a, uint32(b)+200))
	pV = *(*int32)(unsafe.Add(a, uint32(jl)))
	if 1073741823 < pV {
		goto dh
	}
	pW = pV + -1
	*(*int32)(unsafe.Add(a, uint32(jl))) = pW
	if pW != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, jl)
	a = m.M
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	if pU == 1 {
		goto hF
	}
	if pU != 0 {
		dB = aU
		cE = cD
		goto I
	}
	FP = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	jm = FP
	dz = aU
	aB = cD
	goto a0
hC:
	pz = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = pz
	*(*int32)(unsafe.Add(a, uint32(pz))) = fo + 1
	if fo == 1073741823 {
		goto de
	}
	Fw = m.G5
	*(*int32)(unsafe.Add(a, uint32(Fw))) = fo + 2
	goto de
hD:
	i9 = *(*int32)(unsafe.Add(a, uint32(dx)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = i9
	ja = *(*int32)(unsafe.Add(a, uint32(dx)+8))
	pC = *(*int32)(unsafe.Add(a, uint32(i9)))
	if 1073741823 < pC {
		goto hG
	}
	*(*int32)(unsafe.Add(a, uint32(i9))) = pC + 1
hG:
	pD = *(*int32)(unsafe.Add(a, uint32(ja)))
	if 1073741823 < pD {
		goto hH
	}
	*(*int32)(unsafe.Add(a, uint32(ja))) = pD + 1
hH:
	jb = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ja
	jc = 1
	jd = b + 112
	pE = *(*int32)(unsafe.Add(a, uint32(jb)))
	if 1073741823 < pE {
		fp = jd
		fq = jc
		goto ba
	}
	pF = pE + -1
	*(*int32)(unsafe.Add(a, uint32(jb))) = pF
	if pF != 0 {
		fp = jd
		fq = jc
		goto ba
	}
	m.Env.X_Py_Dealloc(m, jb)
	a = m.M
	fp = jd
	fq = jc
	goto ba
hE:
	jf = *(*int32)(unsafe.Add(a, uint32(dy)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = jf
	jg = *(*int32)(unsafe.Add(a, uint32(dy)+8))
	pL = *(*int32)(unsafe.Add(a, uint32(jf)))
	if 1073741823 < pL {
		goto hI
	}
	*(*int32)(unsafe.Add(a, uint32(jf))) = pL + 1
hI:
	pM = *(*int32)(unsafe.Add(a, uint32(jg)))
	if 1073741823 < pM {
		goto hJ
	}
	*(*int32)(unsafe.Add(a, uint32(jg))) = pM + 1
hJ:
	jh = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = jg
	ji = 1
	jj = b + 112
	pN = *(*int32)(unsafe.Add(a, uint32(jh)))
	if 1073741823 < pN {
		fr = jj
		fs = ji
		goto bb
	}
	pO = pN + -1
	*(*int32)(unsafe.Add(a, uint32(jh))) = pO
	if pO != 0 {
		fr = jj
		fs = ji
		goto bb
	}
	m.Env.X_Py_Dealloc(m, jh)
	a = m.M
	fr = jj
	fs = ji
	goto bb
hF:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = cD
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = aU
	Fn8129(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	H = b
	goto c
gC:
	p0 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < p0 {
		goto hK
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = p0 + 1
hK:
	jp = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	p1 = *(*int32)(unsafe.Add(a, uint32(jp)))
	if 1073741823 < p1 {
		goto hL
	}
	*(*int32)(unsafe.Add(a, uint32(jp))) = p1 + 1
hL:
	FS = m.Env.PyException_GetTraceback(m, bX)
	a = m.M
	aV = bX
	aW = jp
	aX = FS
	goto gD
gE:
	p2 = 0
	p3 = m.Env.PyObject_IsTrue(m, dA)
	a = m.M
	if p2 <= p3 {
		p8 = p3
		goto cQ
	}
	Br = p2
	goto bH
gu:
	p9 = 0
	qa = m.Env.PyObject_IsTrue(m, dC)
	a = m.M
	if qa < p9 {
		Br = p9
		goto bH
	}
	qb = qa
	goto gv
gz:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = aX
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aV
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = aW
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = aB
	Fn8129(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	H = b
	goto c
di:
	m.Env.X_Py_Dealloc(m, qT)
	a = m.M
	dH = qR
	dI = qS
	goto H
gt:
	qP = qC + -1
	*(*int32)(unsafe.Add(a, uint32(jA))) = qP
	qQ = b + 192
	if qP != 0 {
		dH = qQ
		dI = dF
		goto H
	}
	qR = qQ
	qS = dF
	qT = jA
	goto di
gr:
	qD = m.Env.PyObject_GetIter(m, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = qD
	jB = 383
	if qD == 0 {
		eV = aa
		eW = ab
		eX = ac
		eY = ad
		eZ = jB
		goto p
	}
	jC = *(*int32)(unsafe.Add(a, uint32(b)+192))
	qE = *(*int32)(unsafe.Add(a, uint32(jC)))
	if 1073741823 < qE {
		goto dj
	}
	qF = qE + -1
	*(*int32)(unsafe.Add(a, uint32(jC))) = qF
	if qF != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, jC)
	a = m.M
dj:
	jD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = jD
	qG = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Gm = *(*int32)(unsafe.Add(a, uint32(qG)+4))
	jE = *(*int32)(unsafe.Add(a, uint32(Gm)+112))
	jF = m.T0[jE].(func(*base.Module, int32) int32)(m, qG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = jF
	if jF == jD {
		qH = jD
		goto hM
	}
	Gn = *(*int32)(unsafe.Add(a, uint32(b)+196))
	dG = m.T0[jE].(func(*base.Module, int32) int32)(m, Gn)
	a = m.M
	if dG != 0 {
		goto hN
	}
	qH = 1
hM:
	jG = *(*int32)(unsafe.Add(a, uint32(b)+196))
	qI = *(*int32)(unsafe.Add(a, uint32(jG)))
	if 1073741823 < qI {
		goto dk
	}
	qJ = qI + -1
	*(*int32)(unsafe.Add(a, uint32(jG))) = qJ
	if qJ != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, jG)
	a = m.M
dk:
	jH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = jH
	Go = Fn8323(m)
	a = m.M
	if Go != 0 {
		h = l0
		i = l1
		j = jH
		k = b
		l = c
		n = aa
		o = ab
		p = ac
		q = ad
		r = jB
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = qH
	qK = m.G1
	if jF != 0 {
		goto hO
	}
	qL = 21920
hP:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = qK + qL
	Gp = m.G22
	Gq = *(*int32)(unsafe.Add(a, uint32(Gp)))
	Gr = m.Env.PyErr_Format(m, Gq, qK+45284, b+80)
	a = m.M
	h = l0
	i = l1
	j = jH
	k = b
	l = c
	n = aa
	o = ab
	p = ac
	q = ad
	r = jB
	goto a
cN:
	*(*int32)(unsafe.Add(a, uint32(jz))) = qB + 1
	dF = jz
	goto cO
hQ:
	jx = *(*int32)(unsafe.Add(a, uint32(aC)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = jx
	qz = *(*int32)(unsafe.Add(a, uint32(jx)))
	if 1073741823 < qz {
		goto hR
	}
	*(*int32)(unsafe.Add(a, uint32(jx))) = qz + 1
hR:
	jy = *(*int32)(unsafe.Add(a, uint32(aC)+20))
	qA = *(*int32)(unsafe.Add(a, uint32(jy)))
	if 1073741824 <= qA {
		dF = jy
		goto cO
	}
	qB = qA
	jz = jy
	goto cN
cM:
	if dE < 3 {
		goto hS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	Gf = m.G1
	Gg = m.G22
	Gh = *(*int32)(unsafe.Add(a, uint32(Gg)))
	Gi = m.Env.PyErr_Format(m, Gh, Gf+104371, b+48)
	a = m.M
	h = l0
	i = l1
	j = 0
	k = b
	l = c
	n = aa
	o = ab
	p = ac
	q = ad
	r = 383
	goto a
gq:
	qv = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	if qv == 2 {
		goto hQ
	}
	dE = qv
	goto cM
hS:
	jw = 0
	qw = 383
	if dE < jw {
		h = l0
		i = l1
		j = jw
		k = b
		l = c
		n = aa
		o = ab
		p = ac
		q = ad
		r = qw
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dE
	qx = m.G1
	if dE == 1 {
		goto hT
	}
	qy = 21920
hU:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = qx + qy
	Gj = m.G22
	Gk = *(*int32)(unsafe.Add(a, uint32(Gj)))
	Gl = m.Env.PyErr_Format(m, Gk, qx+45284, b+64)
	a = m.M
	h = l0
	i = l1
	j = jw
	k = b
	l = c
	n = aa
	o = ab
	p = ac
	q = ad
	r = qw
	goto a
hT:
	qy = 104833
	goto hU
hN:
	Gs = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Gt = m.T0[jE].(func(*base.Module, int32) int32)(m, Gs)
	a = m.M
	Gu = Fn8334(m, Gt)
	a = m.M
	if Gu < 0 {
		fD = aa
		fE = dG
		fF = ab
		fG = ac
		fH = ad
		goto cL
	}
	jI = *(*int32)(unsafe.Add(a, uint32(b)+196))
	qM = *(*int32)(unsafe.Add(a, uint32(jI)))
	if qM <= 1073741823 {
		goto hV
	}
	dH = b + 196
	dI = dG
	goto H
hO:
	qL = 104833
	goto hP
hV:
	qN = qM + -1
	*(*int32)(unsafe.Add(a, uint32(jI))) = qN
	qO = b + 196
	if qN == 0 {
		qR = qO
		qS = dG
		qT = jI
		goto di
	}
	dH = qO
	dI = dG
	goto H
gm:
	Gz = m.Env.PyObject_GetAttr(m, jL, qY)
	a = m.M
	bY = Gz
	goto gn
gp:
	q0 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < q0 {
		goto dl
	}
	q1 = q0 + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = q1
	if q1 != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	GA = m.G5
	if bY != GA {
		goto ge
	}
	fw = *(*int32)(unsafe.Add(a, uint32(c)+32))
	GB = m.G5
	if fw == GB {
		goto hW
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < q2 {
		q3 = fw
		goto hX
	}
	*(*int32)(unsafe.Add(a, uint32(fw))) = q2 + 1
	GC = *(*int32)(unsafe.Add(a, uint32(c)+32))
	q3 = GC
hX:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = q3
	dT = D
	dU = E
	dV = F
	dW = G
	goto cz
hW:
	Fn8362(m, l1, b+188, b+184, b+180)
	a = m.M
	GD = m.G1
	GE = *(*int32)(unsafe.Add(a, uint32(GD)+uint32(_consts[233])))
	dJ = Fn8098(m, GE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dJ
	jM = 0
	if dJ == jM {
		bn = D
		bo = E
		bp = F
		bq = G
		br = jM
		goto g
	}
	GF = m.G1
	q4 = *(*int32)(unsafe.Add(a, uint32(GF)+uint32(_consts[234])))
	GG = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	q5 = *(*int32)(unsafe.Add(a, uint32(GG)+72))
	if q5 == 0 {
		goto hY
	}
	GH = m.T0[q5].(func(*base.Module, int32, int32) int32)(m, dJ, q4)
	a = m.M
	jN = GH
hZ:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = jN
	if jN == 0 {
		bn = D
		bo = E
		bp = F
		bq = G
		br = jM
		goto g
	}
	jO = *(*int32)(unsafe.Add(a, uint32(b)+200))
	q6 = *(*int32)(unsafe.Add(a, uint32(jO)))
	if 1073741823 < q6 {
		goto dm
	}
	q7 = q6 + -1
	*(*int32)(unsafe.Add(a, uint32(jO))) = q7
	if q7 != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, jO)
	a = m.M
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+196))
	q8 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < q8 {
		goto h0
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = q8 + 1
h0:
	GJ = m.G1
	GK = *(*int32)(unsafe.Add(a, uint32(GJ)+uint32(_consts[235])))
	dK = Fn8098(m, GK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dK
	if dK == 0 {
		bn = D
		bo = E
		bp = F
		bq = G
		br = bZ
		goto g
	}
	GL = m.G1
	q9 = *(*int32)(unsafe.Add(a, uint32(GL)+uint32(_consts[219])))
	GM = *(*int32)(unsafe.Add(a, uint32(dK)+4))
	ra = *(*int32)(unsafe.Add(a, uint32(GM)+72))
	if ra == 0 {
		goto h1
	}
	GN = m.T0[ra].(func(*base.Module, int32, int32) int32)(m, dK, q9)
	a = m.M
	jP = GN
h2:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = jP
	if jP == 0 {
		bn = D
		bo = E
		bp = F
		bq = G
		br = bZ
		goto g
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(b)+200))
	rb = *(*int32)(unsafe.Add(a, uint32(jQ)))
	if 1073741823 < rb {
		goto dn
	}
	rc = rb + -1
	*(*int32)(unsafe.Add(a, uint32(jQ))) = rc
	if rc != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, jQ)
	a = m.M
dn:
	rd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = rd
	GP = m.G1
	re = *(*int32)(unsafe.Add(a, uint32(GP)+uint32(_consts[215])))
	jR = *(*int32)(unsafe.Add(a, uint32(c)+56))
	GQ = *(*int32)(unsafe.Add(a, uint32(jR)+4))
	rf = *(*int32)(unsafe.Add(a, uint32(GQ)+72))
	if rf == rd {
		goto h3
	}
	GR = m.T0[rf].(func(*base.Module, int32, int32) int32)(m, jR, re)
	a = m.M
	fx = GR
h4:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = fx
	if fx == 0 {
		bn = D
		bo = E
		bp = F
		bq = G
		br = bZ
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fx
	GT = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = GT
	GU = m.G1
	GV = *(*int32)(unsafe.Add(a, uint32(GU)+uint32(_consts[236])))
	GW = m.Env.PyObject_VectorcallMethod(m, GV, b+112, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = GW
	Fn8067(m, bZ)
	a = m.M
	jS = *(*int32)(unsafe.Add(a, uint32(b)+176))
	rg = *(*int32)(unsafe.Add(a, uint32(jS)))
	if 1073741823 < rg {
		goto do
	}
	rh = rg + -1
	*(*int32)(unsafe.Add(a, uint32(jS))) = rh
	if rh != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, jS)
	a = m.M
do:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	jT = *(*int32)(unsafe.Add(a, uint32(b)+200))
	ri = *(*int32)(unsafe.Add(a, uint32(jT)))
	if 1073741823 < ri {
		goto dp
	}
	rj = ri + -1
	*(*int32)(unsafe.Add(a, uint32(jT))) = rj
	if rj != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, jT)
	a = m.M
dp:
	rk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = rk
	jU = *(*int32)(unsafe.Add(a, uint32(b)+196))
	rl = *(*int32)(unsafe.Add(a, uint32(jU)))
	if 1073741823 < rl {
		goto dq
	}
	rm = rl + -1
	*(*int32)(unsafe.Add(a, uint32(jU))) = rm
	if rm != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, jU)
	a = m.M
dq:
	rn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = rn
	ro = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if ro == rn {
		bn = D
		bo = E
		bp = F
		bq = G
		br = rk
		goto g
	}
	rp = Fn8345(m, l0, ro, b+204)
	a = m.M
	jV = *(*int32)(unsafe.Add(a, uint32(b)+192))
	rq = *(*int32)(unsafe.Add(a, uint32(jV)))
	if 1073741823 < rq {
		goto dr
	}
	rr = rq + -1
	*(*int32)(unsafe.Add(a, uint32(jV))) = rr
	if rr != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, jV)
	a = m.M
dr:
	rs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = rs
	if rp == 1 {
		goto h5
	}
	if rp != 0 {
		bn = D
		bo = E
		bp = F
		bq = G
		br = rs
		goto g
	}
	GX = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	GY = *(*int32)(unsafe.Add(a, uint32(b)+188))
	jW = GX
	K = D
	cF = GY
	L = E
	N = F
	O = G
	goto aV
hY:
	GI = m.Env.PyObject_GetAttr(m, dJ, q4)
	a = m.M
	jN = GI
	goto hZ
h1:
	GO = m.Env.PyObject_GetAttr(m, dK, q9)
	a = m.M
	jP = GO
	goto h2
h3:
	GS = m.Env.PyObject_GetAttr(m, jR, re)
	a = m.M
	fx = GS
	goto h4
h5:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = E
	GZ = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = GZ
	G2 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = G2
	G3 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = G3
	Fn8129(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	H = b
	goto c
gk:
	rE = m.Env.PyErr_Occurred(m)
	a = m.M
	if rE == 0 {
		goto ds
	}
	G8 = m.G16
	Ha = *(*int32)(unsafe.Add(a, uint32(G8)))
	Hb = m.Env.PyErr_GivenExceptionMatches(m, rE, Ha)
	a = m.M
	if Hb != 0 {
		goto h6
	}
	rF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = rF
	h = l0
	i = l1
	j = rF
	k = b
	l = c
	n = K
	o = L
	p = N
	q = O
	r = 393
	goto a
ds:
	jZ = Fn8112(m, jY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = jZ
	if jZ != 0 {
		fI = jZ
		goto cB
	}
	h = l0
	i = l1
	j = 0
	k = b
	l = c
	n = K
	o = L
	p = N
	q = O
	r = 393
	goto a
h6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ds
gi:
	j0 = m.G1
	Fn8105(m, j0+93336, 390, j0+1715)
	a = m.M
	Fn8348(m, l1, b+192, b+196, b+200)
	a = m.M
	rG = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[215])))
	j1 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	Hj = *(*int32)(unsafe.Add(a, uint32(j1)+4))
	rH = *(*int32)(unsafe.Add(a, uint32(Hj)+72))
	if rH == 0 {
		goto h7
	}
	Hk = m.T0[rH].(func(*base.Module, int32, int32) int32)(m, j1, rG)
	a = m.M
	P = Hk
h8:
	dN = 392
	if P != 0 {
		goto h9
	}
	dP = dN
	dQ = 0
	goto G
h7:
	Hl = m.Env.PyObject_GetAttr(m, j1, rG)
	a = m.M
	P = Hl
	goto h8
h9:
	j2 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	Hm = m.G27
	if j2 != Hm {
		goto ia
	}
	rI = *(*int32)(unsafe.Add(a, uint32(P)))
	if rI <= 1073741823 {
		goto ib
	}
	aD = P
bc:
	rL = m.G1
	Hz = *(*int32)(unsafe.Add(a, uint32(rL)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Hz
	HA = *(*int32)(unsafe.Add(a, uint32(rL)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = HA
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aD
	HB = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	rM = *(*int32)(unsafe.Add(a, uint32(aD)+16))
	dO = Fn8373(m, b+112, 3, HB+29, rM<<25>>31+int32(uint32(rM)>>2)&7)
	a = m.M
	if dO == 0 {
		dP = dN
		dQ = aD
		goto G
	}
	rN = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < rN {
		goto dt
	}
	rO = rN + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = rO
	if rO != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
dt:
	rP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = rP
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dO
	HC = m.G6
	HD = *(*int32)(unsafe.Add(a, uint32(HC)))
	rQ = Fn8096(m, HD, b+104, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = rQ
	rR = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < rR {
		j4 = rQ
		goto ic
	}
	rS = rR + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = rS
	if rS != 0 {
		goto id
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
id:
	HE = *(*int32)(unsafe.Add(a, uint32(b)+176))
	j4 = HE
ic:
	if j4 == 0 {
		dP = dN
		dQ = rP
		goto G
	}
	j5 = 0
	Fn8141(m, j4, j5, j5)
	a = m.M
	j6 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	rT = *(*int32)(unsafe.Add(a, uint32(j6)))
	if 1073741823 < rT {
		goto du
	}
	rU = rT + -1
	*(*int32)(unsafe.Add(a, uint32(j6))) = rU
	if rU != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, j6)
	a = m.M
du:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	dP = dN
	dQ = j5
	goto G
dv:
	if 1073741823 < j3 {
		aD = fB
		goto bc
	}
	rK = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = rK
	if rK != 0 {
		aD = fB
		goto bc
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	aD = fB
	goto bc
ia:
	Hn = m.G28
	if j2 != Hn {
		goto ie
	}
	Ho = m.G28
	Hp = *(*int32)(unsafe.Add(a, uint32(Ho)+44))
	Hq = m.T0[Hp].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	fA = Hq
dw:
	if fA != 0 {
		goto ig
	}
	rV = P
	rW = dN
	rX = 0
	goto gj
ib:
	rJ = rI + 1
	*(*int32)(unsafe.Add(a, uint32(P))) = rJ
	j3 = rJ
	fB = P
	goto dv
ie:
	Hr = m.G29
	if j2 == Hr {
		Hs = m.G29
		Ht = *(*int32)(unsafe.Add(a, uint32(Hs)+44))
		Hu = m.T0[Ht].(func(*base.Module, int32) int32)(m, P)
		a = m.M
		fA = Hu
		goto dw
	}
	Hv = m.G1
	Hw = *(*int32)(unsafe.Add(a, uint32(Hv)+uint32(_consts[238])))
	Hx = m.Env.PyObject_Format(m, P, Hw)
	a = m.M
	fA = Hx
	goto dw
ig:
	Hy = *(*int32)(unsafe.Add(a, uint32(P)))
	j3 = Hy
	fB = fA
	goto dv
gf:
	HL = m.Env.PyObject_GetAttr(m, j7, rY)
	a = m.M
	fC = HL
	goto gg
gh:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = fC
	d = D
	e = E
	f = F
	g = G
	goto E
f2:
	HP = m.Env.PyObject_GetAttr(m, fI, r2)
	a = m.M
	ka = HP
	goto f3
f4:
	HT = m.Env.PyObject_GetAttr(m, kc, r7)
	a = m.M
	kd = HT
	goto f5
f6:
	kf = *(*int32)(unsafe.Add(a, uint32(ke)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = kf
	kg = *(*int32)(unsafe.Add(a, uint32(ke)+8))
	r9 = *(*int32)(unsafe.Add(a, uint32(kf)))
	if 1073741823 < r9 {
		goto ih
	}
	*(*int32)(unsafe.Add(a, uint32(kf))) = r9 + 1
ih:
	sa = *(*int32)(unsafe.Add(a, uint32(kg)))
	if 1073741823 < sa {
		goto ii
	}
	*(*int32)(unsafe.Add(a, uint32(kg))) = sa + 1
ii:
	kh = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = kg
	ki = 2
	kj = b + 112
	sb = *(*int32)(unsafe.Add(a, uint32(kh)))
	if 1073741823 < sb {
		fK = kj
		fL = ki
		goto aT
	}
	sc = sb + -1
	*(*int32)(unsafe.Add(a, uint32(kh))) = sc
	if sc != 0 {
		fK = kj
		fL = ki
		goto aT
	}
	m.Env.X_Py_Dealloc(m, kh)
	a = m.M
	fK = kj
	fL = ki
	goto aT
f7:
	sj = 0
	sk = m.Env.PyObject_IsTrue(m, b0)
	a = m.M
	if sk < sj {
		h = l0
		i = l1
		j = sj
		k = b
		l = c
		n = K
		o = L
		p = N
		q = O
		r = fJ
		goto a
	}
	H4 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	sl = base.B2i32(sk == 0)
	fN = H4
	goto f8
f9:
	H8 = m.Env.PyObject_GetAttr(m, kn, sq)
	a = m.M
	aE = H8
	goto ga
O:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dS
	if dS == 0 {
		h = l0
		i = l1
		j = ko
		k = b
		l = c
		n = K
		o = L
		p = N
		q = O
		r = dR
		goto a
	}
	goto gd
gb:
	Ib = m.G28
	if kp != Ib {
		goto ij
	}
	Ic = m.G28
	Id = *(*int32)(unsafe.Add(a, uint32(Ic)+44))
	Ie = m.T0[Id].(func(*base.Module, int32) int32)(m, aE)
	a = m.M
	dS = Ie
	goto O
gc:
	*(*int32)(unsafe.Add(a, uint32(aE))) = ss + 1
	Ia = *(*int32)(unsafe.Add(a, uint32(b)+192))
	dS = Ia
	goto O
ij:
	If = m.G29
	if kp == If {
		Ig = m.G29
		Ih = *(*int32)(unsafe.Add(a, uint32(Ig)+44))
		Ii = m.T0[Ih].(func(*base.Module, int32) int32)(m, aE)
		a = m.M
		dS = Ii
		goto O
	}
	Ij = m.G1
	Ik = *(*int32)(unsafe.Add(a, uint32(Ij)+uint32(_consts[238])))
	Il = m.Env.PyObject_Format(m, aE, Ik)
	a = m.M
	dS = Il
	goto O
f1:
	sL = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < sL {
		d = dT
		e = dU
		f = dV
		g = dW
		goto E
	}
	sM = sL + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = sM
	if sM != 0 {
		d = dT
		e = dU
		f = dV
		g = dW
		goto E
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
	d = dT
	e = dU
	f = dV
	g = dW
	goto E
fP:
	ID = m.Env.PyObject_GetAttr(m, kz, sO)
	a = m.M
	V = ID
	goto fQ
fR:
	sS = *(*int32)(unsafe.Add(a, uint32(V)+4))
	IF = m.G28
	if sS != IF {
		goto ik
	}
	IG = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if IG&-6 == 8 {
		goto il
	}
	dY = 0
	b1 = V
	goto F
ik:
	II = m.G29
	if sS != II {
		goto im
	}
	P5 = *(*float64)(unsafe.Add(a, uint32(V)+8))
	dY = base.F64_eq(P5, float64(200))
	b1 = V
	goto F
il:
	IH = *(*int32)(unsafe.Add(a, uint32(V)+12))
	dY = base.B2i32(IH == 200)
	b1 = V
	goto F
im:
	sT = 0
	IJ = m.Env.PyObject_RichCompare(m, V, sR, int32(3))
	a = m.M
	sU = Fn8328(m, IJ)
	a = m.M
	if sU < sT {
		h = l0
		i = l1
		j = sT
		k = b
		l = c
		n = d
		o = e
		p = f
		q = g
		r = sQ
		goto a
	}
	IK = *(*int32)(unsafe.Add(a, uint32(b)+200))
	dY = base.B2i32(sU == 0)
	b1 = IK
	goto F
dx:
	tx = b + 116
	d0 = b + 112 | 4
	Jl = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	kF = Jl
in:
	bs = *(*int32)(unsafe.Add(a, uint32(kF)))
	if bs == 0 {
		goto io
	}
	Jm = m.G5
	if bs != Jm {
		goto ip
	}
io:
	ty = *(*int32)(unsafe.Add(a, uint32(kF)+4))
	if ty != 0 {
		kF = ty
		goto in
	}
	d1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = d1
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = d1
	b4 = d1
	bt = d1
	b5 = d1
iq:
	kG = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = kG
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bt
	tB = *(*int32)(unsafe.Add(a, uint32(kG)))
	if 1073741823 < tB {
		goto ir
	}
	*(*int32)(unsafe.Add(a, uint32(kG))) = tB + 1
ir:
	Jo = m.G1
	tC = *(*int32)(unsafe.Add(a, uint32(Jo)+uint32(_consts[204])))
	kH = *(*int32)(unsafe.Add(a, uint32(c)+88))
	Jp = *(*int32)(unsafe.Add(a, uint32(kH)+4))
	tD = *(*int32)(unsafe.Add(a, uint32(Jp)+72))
	if tD == 0 {
		goto is
	}
	Jq = m.T0[tD].(func(*base.Module, int32, int32) int32)(m, kH, tC)
	a = m.M
	fX = Jq
it:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fX
	if fX == 0 {
		goto dy
	}
	Js = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Js
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fX
	Jt = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Jt
	Ju = m.G1
	Jv = *(*int32)(unsafe.Add(a, uint32(Ju)+uint32(_consts[239])))
	tE = 0
	Jw = m.Env.PyObject_VectorcallMethod(m, Jv, b+112, int32(-2147483645), tE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = Jw
	fY = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if fY == tE {
		goto bd
	}
	tF = *(*int32)(unsafe.Add(a, uint32(fY)))
	if 1073741823 < tF {
		goto bd
	}
	tG = tF + -1
	*(*int32)(unsafe.Add(a, uint32(fY))) = tG
	if tG != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, fY)
	a = m.M
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	kI = *(*int32)(unsafe.Add(a, uint32(b)+196))
	tH = *(*int32)(unsafe.Add(a, uint32(kI)))
	if 1073741823 < tH {
		goto dz
	}
	tI = tH + -1
	*(*int32)(unsafe.Add(a, uint32(kI))) = tI
	if tI != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, kI)
	a = m.M
dz:
	tJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = tJ
	tK = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if tK == tJ {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = tK
	tL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = tL
	if b5 == tL {
		goto be
	}
	tM = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < tM {
		goto be
	}
	tN = tM + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = tN
	if tN != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
be:
	tO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = tO
	if b4 == tO {
		goto bf
	}
	tP = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < tP {
		goto bf
	}
	tQ = tP + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = tQ
	if tQ != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
bf:
	tR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = tR
	if bt == tR {
		goto bg
	}
	tS = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < tS {
		goto bg
	}
	tT = tS + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = tT
	if tT != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
bg:
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cG
	Jx = *(*int32)(unsafe.Add(a, uint32(c)+36))
	Jy = m.Env.PyObject_Size(m, Jx)
	a = m.M
	switch Jy + 1 {
	case 0:
		bf = l0
		bM = l1
		cq = cG
		x = b
		ar = c
		bN = d
		cr = cG
		bg = e
		bO = f
		bP = g
		hF = 415
		cs = cG
		ct = cG
		goto v
	case 1:
		goto fF
	default:
		goto fy
	}
aS:
	tg = *(*int32)(unsafe.Add(a, uint32(c)+24))
	I4 = m.G5
	if tg == I4 {
		goto dx
	}
	fS = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fS
	th = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < th {
		ti = fS
		tj = tg
		goto iu
	}
	*(*int32)(unsafe.Add(a, uint32(fS))) = th + 1
	I5 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	I6 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	ti = I6
	tj = I5
iu:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = tj
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ti
	fT = 0
	I7 = m.G1
	I8 = *(*int32)(unsafe.Add(a, uint32(I7)+uint32(_consts[240])))
	I9 = m.Env.PyObject_VectorcallMethod(m, I8, b+112, int32(-2147483646), fT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = I9
	Ja = *(*int32)(unsafe.Add(a, uint32(b)+176))
	Fn8067(m, Ja)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fT
	tk = 403
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if b3 == fT {
		h = l0
		i = l1
		j = fT
		k = b
		l = c
		n = d
		o = e
		p = f
		q = g
		r = tk
		goto a
	}
	Jb = m.G9
	if b3 == Jb {
		goto dA
	}
	Jc = m.G10
	if b3 == Jc {
		goto dA
	}
	Jd = m.G5
	if b3 != Jd {
		goto iv
	}
dA:
	Je = m.G9
	tn = base.B2i32(b3 != Je)
	fU = b3
iw:
	to = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < to {
		goto dB
	}
	tp = to + -1
	*(*int32)(unsafe.Add(a, uint32(fU))) = tp
	if tp != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, fU)
	a = m.M
dB:
	tq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = tq
	if tn == tq {
		goto dx
	}
	goto aR
fT:
	IU = m.Env.PyObject_GetItem(m, kB, s0)
	a = m.M
	b2 = IU
	goto fU
fW:
	te = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < te {
		goto dC
	}
	tf = te + -1
	*(*int32)(unsafe.Add(a, uint32(fR))) = tf
	if tf != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, fR)
	a = m.M
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	goto aS
iv:
	tl = 0
	tm = m.Env.PyObject_IsTrue(m, b3)
	a = m.M
	if tm < tl {
		h = l0
		i = l1
		j = tl
		k = b
		l = c
		n = d
		o = e
		p = f
		q = g
		r = tk
		goto a
	}
	Jf = *(*int32)(unsafe.Add(a, uint32(b)+200))
	tn = base.B2i32(tm == 0)
	fU = Jf
	goto iw
fX:
	tu = m.Env.PyErr_Occurred(m)
	a = m.M
	if tu == 0 {
		goto dD
	}
	Ji = m.G16
	Jj = *(*int32)(unsafe.Add(a, uint32(Ji)))
	Jk = m.Env.PyErr_GivenExceptionMatches(m, tu, Jj)
	a = m.M
	if Jk != 0 {
		goto ix
	}
	tv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = tv
	h = l0
	i = l1
	j = tv
	k = b
	l = c
	n = d
	o = e
	p = f
	q = g
	r = 405
	goto a
dD:
	tw = Fn8112(m, kE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = tw
	if tw != 0 {
		goto b9
	}
	h = l0
	i = l1
	j = 0
	k = b
	l = c
	n = d
	o = e
	p = f
	q = g
	r = 405
	goto a
ix:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto dD
ip:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bs
	tz = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < tz {
		goto iy
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = tz + 1
iy:
	fW = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fW
	tA = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741823 < tA {
		goto iz
	}
	*(*int32)(unsafe.Add(a, uint32(fW))) = tA + 1
iz:
	Jn = m.Env.PyException_GetTraceback(m, bs)
	a = m.M
	b4 = bs
	bt = Jn
	b5 = fW
	goto iq
is:
	Jr = m.Env.PyObject_GetAttr(m, kH, tC)
	a = m.M
	fX = Jr
	goto it
dy:
	Jz = *(*int32)(unsafe.Add(a, uint32(b)+176))
	Fn8067(m, Jz)
	a = m.M
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b6
	JA = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn8067(m, JA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = b6
	JB = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn8067(m, JB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = b6
	JC = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn8067(m, JC)
	a = m.M
	fZ = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fZ
	if fZ == b6 {
		goto bh
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(fZ)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = kJ
	tU = *(*int32)(unsafe.Add(a, uint32(kJ)))
	if 1073741823 < tU {
		goto iA
	}
	*(*int32)(unsafe.Add(a, uint32(kJ))) = tU + 1
iA:
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = f0
	if f0 == 0 {
		goto bh
	}
	tV = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < tV {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(f0))) = tV + 1
bh:
	JD = m.G1
	JE = *(*int32)(unsafe.Add(a, uint32(JD)+uint32(_consts[241])))
	kK = Fn8098(m, JE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = kK
	if kK == 0 {
		gD = l0
		en = l1
		cf = b
		gE = c
		gF = d
		gG = e
		gH = f
		gI = g
		gJ = 409
		goto B
	}
	JF = *(*int32)(unsafe.Add(a, uint32(b)+200))
	JG = Fn8142(m, JF, kK)
	a = m.M
	kL = *(*int32)(unsafe.Add(a, uint32(b)+176))
	tW = *(*int32)(unsafe.Add(a, uint32(kL)))
	if 1073741823 < tW {
		goto dE
	}
	tX = tW + -1
	*(*int32)(unsafe.Add(a, uint32(kL))) = tX
	if tX != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, kL)
	a = m.M
dE:
	d2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d2
	JH = *(*int32)(unsafe.Add(a, uint32(b)+200))
	JI = *(*int32)(unsafe.Add(a, uint32(b)+196))
	JJ = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn8136(m, l1, JH, JI, JJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d2
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = d2
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d2
	if JG == d2 {
		goto fL
	}
	tY = m.G1
	Fn8105(m, tY+93336, 408, tY+1715)
	a = m.M
	Fn8348(m, l1, b+192, b+196, b+200)
	a = m.M
	kM = *(*int32)(unsafe.Add(a, uint32(b)+196))
	tZ = *(*int32)(unsafe.Add(a, uint32(kM)))
	if 1073741823 < tZ {
		t0 = kM
		goto iB
	}
	*(*int32)(unsafe.Add(a, uint32(kM))) = tZ + 1
	JK = *(*int32)(unsafe.Add(a, uint32(b)+196))
	t0 = JK
iB:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t0
	t1 = 0
	JL = m.G1
	JM = *(*int32)(unsafe.Add(a, uint32(JL)+uint32(_consts[242])))
	aY = Fn8098(m, JM)
	a = m.M
	if aY == 0 {
		t2 = 0
		f2 = l0
		f3 = t2
		z = b
		cI = c
		f4 = d
		f5 = t2
		f6 = e
		f7 = f
		f8 = g
		f9 = t1
		goto D
	}
	JN = m.G1
	t3 = *(*int32)(unsafe.Add(a, uint32(JN)+uint32(_consts[243])))
	kN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	JO = *(*int32)(unsafe.Add(a, uint32(kN)+4))
	t4 = *(*int32)(unsafe.Add(a, uint32(JO)+72))
	if t4 == 0 {
		goto iC
	}
	JP = m.T0[t4].(func(*base.Module, int32, int32) int32)(m, kN, t3)
	a = m.M
	b7 = JP
iD:
	if b7 != 0 {
		goto iE
	}
	f2 = l0
	f3 = aY
	z = b
	cI = c
	f4 = d
	f5 = 0
	f6 = e
	f7 = f
	f8 = g
	f9 = t1
	goto D
iC:
	JQ = m.Env.PyObject_GetAttr(m, kN, t3)
	a = m.M
	b7 = JQ
	goto iD
iE:
	JR = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	JS = m.G21
	if JR == JS {
		goto iF
	}
	cH = aY
	t9 = tx
	f1 = 0
	ua = -2147483647
iG:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f1
	ub = m.G1
	JT = *(*int32)(unsafe.Add(a, uint32(ub)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = JT
	b8 = *(*int32)(unsafe.Add(a, uint32(ub)+uint32(_consts[245])))
	if b8 == 0 {
		f2 = l0
		f3 = cH
		z = b
		cI = c
		f4 = d
		f5 = b7
		f6 = e
		f7 = f
		f8 = g
		f9 = f1
		goto D
	}
	uc = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < uc {
		goto iH
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = uc + 1
iH:
	bu = m.Env.PyObject_Vectorcall(m, cH, t9, ua, b8)
	a = m.M
	Fn8067(m, f1)
	a = m.M
	ud = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < ud {
		goto dF
	}
	ue = ud + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = ue
	if ue != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
dF:
	uf = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < uf {
		goto dG
	}
	ug = uf + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = ug
	if ug != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
dG:
	uh = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < uh {
		goto dH
	}
	ui = uh + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = ui
	if ui != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
dH:
	if bu != 0 {
		goto iI
	}
	kU = d
	kV = 0
	kW = e
	kX = f
	kY = g
	goto aQ
iF:
	kO = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	kP = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	t5 = *(*int32)(unsafe.Add(a, uint32(kP)))
	if 1073741823 < t5 {
		goto iJ
	}
	*(*int32)(unsafe.Add(a, uint32(kP))) = t5 + 1
iJ:
	t6 = *(*int32)(unsafe.Add(a, uint32(kO)))
	if 1073741823 < t6 {
		goto iK
	}
	*(*int32)(unsafe.Add(a, uint32(kO))) = t6 + 1
iK:
	t7 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < t7 {
		goto dI
	}
	t8 = t7 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = t8
	if t8 != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
dI:
	cH = kO
	t9 = b + 112
	f1 = kP
	ua = 2
	goto iG
iI:
	JU = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	JV = m.G21
	if JU == JV {
		goto iL
	}
	kS = 0
	un = -2147483645
	d3 = bu
	uo = d0
iM:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = kS
	JW = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = JW
	JX = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = JX
	JY = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = JY
	JZ = Fn8096(m, d3, uo, un)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = JZ
	Fn8067(m, kS)
	a = m.M
	up = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < up {
		goto dJ
	}
	uq = up + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = uq
	if uq != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
dJ:
	ur = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if ur != 0 {
		goto iN
	}
	kU = d
	kV = 0
	kW = e
	kX = f
	kY = g
	goto aQ
iL:
	kQ = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	kR = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	uj = *(*int32)(unsafe.Add(a, uint32(kR)))
	if 1073741823 < uj {
		goto iO
	}
	*(*int32)(unsafe.Add(a, uint32(kR))) = uj + 1
iO:
	uk = *(*int32)(unsafe.Add(a, uint32(kQ)))
	if 1073741823 < uk {
		goto iP
	}
	*(*int32)(unsafe.Add(a, uint32(kQ))) = uk + 1
iP:
	ul = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ul {
		goto dK
	}
	um = ul + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = um
	if um != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
dK:
	kS = kR
	un = 4
	d3 = kQ
	uo = b + 112
	goto iM
iN:
	us = Fn8345(m, l0, ur, b+204)
	a = m.M
	kT = *(*int32)(unsafe.Add(a, uint32(b)+176))
	ut = *(*int32)(unsafe.Add(a, uint32(kT)))
	if 1073741823 < ut {
		goto dL
	}
	uu = ut + -1
	*(*int32)(unsafe.Add(a, uint32(kT))) = uu
	if uu != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, kT)
	a = m.M
dL:
	uv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = uv
	if us == 1 {
		goto iQ
	}
	if us == 0 {
		goto fO
	}
	uw = uv
	ux = d
	uy = 0
	uz = e
	uA = f
	uB = g
	goto cv
iQ:
	J0 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = J0
	J1 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = J1
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = b5
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = b4
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = bt
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = e
	J2 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = J2
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	H = b
	goto c
fN:
	J7 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	J8 = Fn8142(m, J7, ld)
	a = m.M
	le = *(*int32)(unsafe.Add(a, uint32(b)+176))
	uP = *(*int32)(unsafe.Add(a, uint32(le)))
	if 1073741823 < uP {
		goto dM
	}
	uQ = uP + -1
	*(*int32)(unsafe.Add(a, uint32(le))) = uQ
	if uQ != 0 {
		goto dM
	}
	m.Env.X_Py_Dealloc(m, le)
	a = m.M
dM:
	ge = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ge
	J9 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Ka = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Kb = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn8136(m, l1, J9, Ka, Kb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ge
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ge
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ge
	if J8 == 0 {
		gD = l0
		en = l1
		cf = b
		gE = c
		gF = d
		gG = e
		gH = f
		gI = g
		gJ = 408
		goto B
	}
	uR = m.G1
	Fn8105(m, uR+93336, 408, uR+1715)
	a = m.M
	Fn8348(m, l1, b+192, b+196, b+200)
	a = m.M
	lf = *(*int32)(unsafe.Add(a, uint32(b)+196))
	uS = *(*int32)(unsafe.Add(a, uint32(lf)))
	if 1073741823 < uS {
		uT = lf
		goto iR
	}
	*(*int32)(unsafe.Add(a, uint32(lf))) = uS + 1
	Kc = *(*int32)(unsafe.Add(a, uint32(b)+196))
	uT = Kc
iR:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = uT
	d4 = 0
	d5 = 412
	Kd = m.G1
	Ke = *(*int32)(unsafe.Add(a, uint32(Kd)+uint32(_consts[242])))
	W = Fn8098(m, Ke)
	a = m.M
	if W == 0 {
		gf = 0
		cP = gf
		cQ = d
		cR = gf
		cS = gf
		cT = e
		cU = f
		cV = g
		cW = d5
		cX = gf
		cY = d4
		goto m
	}
	at = m.Env.PyDict_New(m)
	a = m.M
	if at == 0 {
		lg = 0
		cP = lg
		cQ = d
		cR = lg
		cS = lg
		cT = e
		cU = f
		cV = g
		cW = d5
		cX = W
		cY = d4
		goto m
	}
	Kf = m.G1
	uU = *(*int32)(unsafe.Add(a, uint32(Kf)+uint32(_consts[246])))
	lh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Kg = *(*int32)(unsafe.Add(a, uint32(lh)+4))
	uV = *(*int32)(unsafe.Add(a, uint32(Kg)+72))
	if uV == 0 {
		goto iS
	}
	Kh = m.T0[uV].(func(*base.Module, int32, int32) int32)(m, lh, uU)
	a = m.M
	Q = Kh
iT:
	if Q == 0 {
		ln = at
		lo = W
		lp = d4
		goto bi
	}
	li = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	Kj = m.G27
	if li != Kj {
		goto iU
	}
	uW = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uW <= 1073741823 {
		goto iV
	}
	bv = Q
bj:
	Kw = m.G1
	Kx = *(*int32)(unsafe.Add(a, uint32(Kw)+uint32(_consts[247])))
	cJ = m.Env.PyUnicode_Concat(m, Kx, bv)
	a = m.M
	if cJ != 0 {
		goto iW
	}
	cP = bv
	cQ = d
	cR = 0
	cS = at
	cT = e
	cU = f
	cV = g
	cW = d5
	cX = W
	cY = d4
	goto m
iS:
	Ki = m.Env.PyObject_GetAttr(m, lh, uU)
	a = m.M
	Q = Ki
	goto iT
iX:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = d6
	vm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = vm
	vn = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < vn {
		bw = d6
		goto iY
	}
	*(*int32)(unsafe.Add(a, uint32(d6))) = vn + 1
	KF = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bw = KF
iY:
	KG = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	KH = m.G21
	if KG == KH {
		goto iZ
	}
	gj = -2147483645
	ca = bw
	d9 = vm
	gk = d0
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d9
	KI = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = KI
	KJ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = KJ
	KK = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = KK
	KL = Fn8096(m, ca, gk, gj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = KL
	Fn8067(m, d9)
	a = m.M
	vs = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < vs {
		goto dN
	}
	vt = vs + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = vt
	if vt != 0 {
		goto dN
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
dN:
	vu = 413
	vv = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if vv != 0 {
		goto i0
	}
	lt = d
	lu = 0
	lv = e
	lw = f
	lx = g
	ly = vu
	goto aN
dO:
	cP = 0
	cQ = d
	cR = vi
	cS = vj
	cT = e
	cU = f
	cV = g
	cW = d5
	cX = vk
	cY = vl
	goto m
bi:
	vi = 0
	vj = ln
	vk = lo
	vl = lp
	goto dO
dP:
	if 1073741823 < lj {
		bv = gh
		goto bj
	}
	uY = lj + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = uY
	if uY != 0 {
		bv = gh
		goto bj
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	bv = gh
	goto bj
iU:
	Kk = m.G28
	if li != Kk {
		goto i1
	}
	Kl = m.G28
	Km = *(*int32)(unsafe.Add(a, uint32(Kl)+44))
	Kn = m.T0[Km].(func(*base.Module, int32) int32)(m, Q)
	a = m.M
	gg = Kn
dQ:
	if gg == 0 {
		vi = Q
		vj = at
		vk = W
		vl = d4
		goto dO
	}
	Kv = *(*int32)(unsafe.Add(a, uint32(Q)))
	gh = gg
	lj = Kv
	goto dP
iV:
	uX = uW + 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = uX
	gh = Q
	lj = uX
	goto dP
i1:
	Ko = m.G29
	if li == Ko {
		Kp = m.G29
		Kq = *(*int32)(unsafe.Add(a, uint32(Kp)+44))
		Kr = m.T0[Kq].(func(*base.Module, int32) int32)(m, Q)
		a = m.M
		gg = Kr
		goto dQ
	}
	Ks = m.G1
	Kt = *(*int32)(unsafe.Add(a, uint32(Ks)+uint32(_consts[238])))
	Ku = m.Env.PyObject_Format(m, Q, Kt)
	a = m.M
	gg = Ku
	goto dQ
iW:
	uZ = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < uZ {
		goto dR
	}
	u0 = uZ + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = u0
	if u0 != 0 {
		goto dR
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
dR:
	u1 = 0
	Ky = m.G1
	Kz = *(*int32)(unsafe.Add(a, uint32(Ky)+uint32(_consts[248])))
	KA = m.Env.PyDict_SetItem(m, at, Kz, cJ)
	a = m.M
	if !(u1 <= KA) {
		cP = u1
		cQ = d
		cR = cJ
		cS = at
		cT = e
		cU = f
		cV = g
		cW = d5
		cX = W
		cY = 0
		goto m
	}
	u2 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < u2 {
		goto dS
	}
	u3 = u2 + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = u3
	if u3 != 0 {
		goto dS
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
dS:
	KB = *(*int32)(unsafe.Add(a, uint32(W)+4))
	KC = m.G21
	if KB == KC {
		goto i2
	}
	u8 = -2147483648
	cK = W
	gi = 0
	u9 = tx
i3:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = gi
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = at
	va = m.G1
	KD = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = KD
	b9 = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[250])))
	if b9 == 0 {
		ln = at
		lo = cK
		lp = gi
		goto bi
	}
	vb = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < vb {
		goto i4
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = vb + 1
i4:
	KE = m.Env.PyObject_Vectorcall(m, cK, u9, u8, b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = KE
	Fn8067(m, gi)
	a = m.M
	vc = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < vc {
		goto dT
	}
	vd = vc + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = vd
	if vd != 0 {
		goto dT
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
dT:
	ve = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < ve {
		goto dU
	}
	vf = ve + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = vf
	if vf != 0 {
		goto dU
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
dU:
	vg = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < vg {
		goto dV
	}
	vh = vg + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = vh
	if vh != 0 {
		goto dV
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
dV:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if d6 != 0 {
		goto iX
	}
	lm = 0
	ln = lm
	lo = lm
	lp = lm
	goto bi
i2:
	lk = *(*int32)(unsafe.Add(a, uint32(W)+8))
	ll = *(*int32)(unsafe.Add(a, uint32(W)+12))
	u4 = *(*int32)(unsafe.Add(a, uint32(ll)))
	if 1073741823 < u4 {
		goto i5
	}
	*(*int32)(unsafe.Add(a, uint32(ll))) = u4 + 1
i5:
	u5 = *(*int32)(unsafe.Add(a, uint32(lk)))
	if 1073741823 < u5 {
		goto i6
	}
	*(*int32)(unsafe.Add(a, uint32(lk))) = u5 + 1
i6:
	u6 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < u6 {
		goto dW
	}
	u7 = u6 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = u7
	if u7 != 0 {
		goto dW
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
dW:
	u8 = 1
	cK = lk
	gi = ll
	u9 = b + 112
	goto i3
iZ:
	d7 = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	d8 = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	vo = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < vo {
		goto i7
	}
	*(*int32)(unsafe.Add(a, uint32(d8))) = vo + 1
i7:
	vp = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < vp {
		goto i8
	}
	*(*int32)(unsafe.Add(a, uint32(d7))) = vp + 1
i8:
	lq = 4
	lr = b + 112
	vq = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < vq {
		gj = lq
		ca = d7
		d9 = d8
		gk = lr
		goto bk
	}
	vr = vq + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = vr
	if vr != 0 {
		gj = lq
		ca = d7
		d9 = d8
		gk = lr
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	gj = lq
	ca = d7
	d9 = d8
	gk = lr
	goto bk
i0:
	vw = Fn8345(m, l0, vv, b+204)
	a = m.M
	ls = *(*int32)(unsafe.Add(a, uint32(b)+176))
	vx = *(*int32)(unsafe.Add(a, uint32(ls)))
	if 1073741823 < vx {
		goto dX
	}
	vy = vx + -1
	*(*int32)(unsafe.Add(a, uint32(ls))) = vy
	if vy != 0 {
		goto dX
	}
	m.Env.X_Py_Dealloc(m, ls)
	a = m.M
dX:
	vz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = vz
	if vw == 1 {
		goto fK
	}
	if vw == 0 {
		goto fx
	}
	lt = d
	lu = vz
	lv = e
	lw = f
	lx = g
	ly = vu
	goto aN
fG:
	KX = m.Env.PyObject_GetAttr(m, lz, vB)
	a = m.M
	lA = KX
	goto fH
fz:
	cL = 0
	La = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aF = Fn8324(m, La, cL, cL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aF
	bx = 418
	if aF == cL {
		h = l0
		i = l1
		j = cL
		k = b
		l = c
		n = d
		o = e
		p = f
		q = g
		r = bx
		goto a
	}
	vL = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	Lb = m.G31
	if vL == Lb {
		goto i9
	}
	Lc = m.G32
	if vL != Lc {
		goto ja
	}
	vM = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	if vM != 2 {
		eb = vM
		goto dY
	}
	vN = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	lK = *(*int32)(unsafe.Add(a, uint32(vN)))
	vO = *(*int32)(unsafe.Add(a, uint32(lK)))
	if 1073741823 < vO {
		vP = vN
		goto jb
	}
	*(*int32)(unsafe.Add(a, uint32(lK))) = vO + 1
	Ld = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	vP = Ld
jb:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = lK
	lL = *(*int32)(unsafe.Add(a, uint32(vP)+4))
	vQ = *(*int32)(unsafe.Add(a, uint32(lL)))
	if 1073741823 < vQ {
		goto jc
	}
	*(*int32)(unsafe.Add(a, uint32(lL))) = vQ + 1
jc:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = lL
dZ:
	lP = *(*int32)(unsafe.Add(a, uint32(b)+200))
	vW = *(*int32)(unsafe.Add(a, uint32(lP)))
	if vW <= 1073741823 {
		goto jd
	}
	ec = b + 200
P:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(ec))) = cb
	Lu = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = Lu
	Lv = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Lv
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cb
	Lw = m.G1
	Lx = *(*int32)(unsafe.Add(a, uint32(Lw)+uint32(_consts[202])))
	wf = Fn8098(m, Lx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = wf
	cM = 419
	if wf == cb {
		h = l0
		i = l1
		j = cb
		k = b
		l = c
		n = d
		o = e
		p = f
		q = g
		r = cM
		goto a
	}
	Ly = m.G1
	wg = *(*int32)(unsafe.Add(a, uint32(Ly)+uint32(_consts[251])))
	lX = *(*int32)(unsafe.Add(a, uint32(c)+56))
	Lz = *(*int32)(unsafe.Add(a, uint32(lX)+4))
	wh = *(*int32)(unsafe.Add(a, uint32(Lz)+72))
	if wh == 0 {
		goto je
	}
	LA = m.T0[wh].(func(*base.Module, int32, int32) int32)(m, lX, wg)
	a = m.M
	lY = LA
jf:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = lY
	if lY == 0 {
		h = l0
		i = l1
		j = cb
		k = b
		l = c
		n = d
		o = e
		p = f
		q = g
		r = cM
		goto a
	}
	LC = m.G1
	wi = *(*int32)(unsafe.Add(a, uint32(LC)+uint32(_consts[204])))
	lZ = *(*int32)(unsafe.Add(a, uint32(c)+88))
	LD = *(*int32)(unsafe.Add(a, uint32(lZ)+4))
	wj = *(*int32)(unsafe.Add(a, uint32(LD)+72))
	if wj == 0 {
		goto jg
	}
	LE = m.T0[wj].(func(*base.Module, int32, int32) int32)(m, lZ, wi)
	a = m.M
	cN = LE
jh:
	if cN == 0 {
		h = l0
		i = l1
		j = cb
		k = b
		l = c
		n = d
		o = e
		p = f
		q = g
		r = cM
		goto a
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	LG = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	LH = m.G21
	if LG != LH {
		gq = -2147483642
		gr = d0
		goto bl
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = l4
	l5 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	wk = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < wk {
		goto ji
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = wk + 1
ji:
	wl = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < wl {
		goto jj
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = wl + 1
jj:
	l6 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = l5
	l7 = 7
	l8 = b + 112
	wm = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 1073741823 < wm {
		gq = l7
		gr = l8
		goto bl
	}
	wn = wm + -1
	*(*int32)(unsafe.Add(a, uint32(l6))) = wn
	if wn != 0 {
		gq = l7
		gr = l8
		goto bl
	}
	m.Env.X_Py_Dealloc(m, l6)
	a = m.M
	gq = l7
	gr = l8
bl:
	LI = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = LI
	LJ = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = LJ
	LK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = LK
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cN
	LL = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = LL
	LM = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = LM
	LN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = LN
	LO = *(*int32)(unsafe.Add(a, uint32(b)+192))
	LP = Fn8096(m, LO, gr, gq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = LP
	LQ = *(*int32)(unsafe.Add(a, uint32(b)+176))
	Fn8067(m, LQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	l9 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	wo = *(*int32)(unsafe.Add(a, uint32(l9)))
	if 1073741823 < wo {
		goto d0
	}
	wp = wo + -1
	*(*int32)(unsafe.Add(a, uint32(l9))) = wp
	if wp != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, l9)
	a = m.M
d0:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	wq = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < wq {
		goto d1
	}
	wr = wq + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = wr
	if wr != 0 {
		goto d1
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
d1:
	ma = *(*int32)(unsafe.Add(a, uint32(b)+192))
	ws = *(*int32)(unsafe.Add(a, uint32(ma)))
	if 1073741823 < ws {
		a1 = cM
		goto f
	}
	wt = ws + -1
	*(*int32)(unsafe.Add(a, uint32(ma))) = wt
	if wt != 0 {
		a1 = cM
		goto f
	}
	m.Env.X_Py_Dealloc(m, ma)
	a = m.M
	a1 = cM
	goto f
d2:
	m.Env.X_Py_Dealloc(m, wd)
	a = m.M
	ec = we
	goto P
jd:
	wb = vW + -1
	*(*int32)(unsafe.Add(a, uint32(lP))) = wb
	wc = b + 200
	if wb != 0 {
		ec = wc
		goto P
	}
	wd = lP
	we = wc
	goto d2
ja:
	vX = m.Env.PyObject_GetIter(m, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = vX
	if vX == 0 {
		h = l0
		i = l1
		j = cL
		k = b
		l = c
		n = d
		o = e
		p = f
		q = g
		r = bx
		goto a
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(b)+200))
	vY = *(*int32)(unsafe.Add(a, uint32(lQ)))
	if 1073741823 < vY {
		goto d3
	}
	vZ = vY + -1
	*(*int32)(unsafe.Add(a, uint32(lQ))) = vZ
	if vZ != 0 {
		goto d3
	}
	m.Env.X_Py_Dealloc(m, lQ)
	a = m.M
d3:
	lR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = lR
	v0 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Ll = *(*int32)(unsafe.Add(a, uint32(v0)+4))
	lS = *(*int32)(unsafe.Add(a, uint32(Ll)+112))
	lT = m.T0[lS].(func(*base.Module, int32) int32)(m, v0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = lT
	if lT == lR {
		v2 = lR
		goto jk
	}
	Lm = *(*int32)(unsafe.Add(a, uint32(b)+196))
	v1 = m.T0[lS].(func(*base.Module, int32) int32)(m, Lm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = v1
	if v1 != 0 {
		goto jl
	}
	v2 = 1
jk:
	lU = *(*int32)(unsafe.Add(a, uint32(b)+196))
	v3 = *(*int32)(unsafe.Add(a, uint32(lU)))
	if 1073741823 < v3 {
		goto d4
	}
	v4 = v3 + -1
	*(*int32)(unsafe.Add(a, uint32(lU))) = v4
	if v4 != 0 {
		goto d4
	}
	m.Env.X_Py_Dealloc(m, lU)
	a = m.M
d4:
	lV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = lV
	Ln = Fn8323(m)
	a = m.M
	if Ln != 0 {
		h = l0
		i = l1
		j = lV
		k = b
		l = c
		n = d
		o = e
		p = f
		q = g
		r = bx
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v2
	v5 = m.G1
	if lT != 0 {
		goto jm
	}
	v6 = 21920
jn:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v5 + v6
	Lo = m.G22
	Lp = *(*int32)(unsafe.Add(a, uint32(Lo)))
	Lq = m.Env.PyErr_Format(m, Lp, v5+45284, b+32)
	a = m.M
	h = l0
	i = l1
	j = lV
	k = b
	l = c
	n = d
	o = e
	p = f
	q = g
	r = bx
	goto a
jo:
	lN = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = lN
	vU = *(*int32)(unsafe.Add(a, uint32(lN)))
	if 1073741823 < vU {
		goto jp
	}
	*(*int32)(unsafe.Add(a, uint32(lN))) = vU + 1
jp:
	lO = *(*int32)(unsafe.Add(a, uint32(aF)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = lO
	vV = *(*int32)(unsafe.Add(a, uint32(lO)))
	if 1073741823 < vV {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(lO))) = vV + 1
	goto dZ
dY:
	if eb < 3 {
		goto jq
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	Le = m.G1
	Lf = m.G22
	Lg = *(*int32)(unsafe.Add(a, uint32(Lf)))
	Lh = m.Env.PyErr_Format(m, Lg, Le+104371, b)
	a = m.M
	h = l0
	i = l1
	j = cL
	k = b
	l = c
	n = d
	o = e
	p = f
	q = g
	r = bx
	goto a
i9:
	vR = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	if vR == 2 {
		goto jo
	}
	eb = vR
	goto dY
jq:
	lM = 0
	if eb < lM {
		h = l0
		i = l1
		j = lM
		k = b
		l = c
		n = d
		o = e
		p = f
		q = g
		r = bx
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eb
	vS = m.G1
	if eb == 1 {
		goto jr
	}
	vT = 21920
js:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = vS + vT
	Li = m.G22
	Lj = *(*int32)(unsafe.Add(a, uint32(Li)))
	Lk = m.Env.PyErr_Format(m, Lj, vS+45284, b+16)
	a = m.M
	h = l0
	i = l1
	j = lM
	k = b
	l = c
	n = d
	o = e
	p = f
	q = g
	r = bx
	goto a
jr:
	vT = 104833
	goto js
jl:
	v7 = 0
	Lr = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Ls = m.T0[lS].(func(*base.Module, int32) int32)(m, Lr)
	a = m.M
	Lt = Fn8334(m, Ls)
	a = m.M
	if Lt < v7 {
		h = l0
		i = l1
		j = v7
		k = b
		l = c
		n = d
		o = e
		p = f
		q = g
		r = bx
		goto a
	}
	lW = *(*int32)(unsafe.Add(a, uint32(b)+196))
	v8 = *(*int32)(unsafe.Add(a, uint32(lW)))
	if v8 <= 1073741823 {
		goto jt
	}
	ec = b + 196
	goto P
jm:
	v6 = 104833
	goto jn
jt:
	v9 = v8 + -1
	*(*int32)(unsafe.Add(a, uint32(lW))) = v9
	wa = b + 196
	if v9 == 0 {
		wd = lW
		we = wa
		goto d2
	}
	ec = wa
	goto P
je:
	LB = m.Env.PyObject_GetAttr(m, lX, wg)
	a = m.M
	lY = LB
	goto jf
jg:
	LF = m.Env.PyObject_GetAttr(m, lZ, wi)
	a = m.M
	cN = LF
	goto jh
fA:
	LW = m.Env.PyObject_GetAttr(m, mb, wu)
	a = m.M
	mc = LW
	goto fB
fC:
	L0 = m.Env.PyObject_GetAttr(m, md, ww)
	a = m.M
	me = L0
	goto fD
fE:
	mf = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = mf
	ee = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	wy = *(*int32)(unsafe.Add(a, uint32(mf)))
	if 1073741823 < wy {
		goto ju
	}
	*(*int32)(unsafe.Add(a, uint32(mf))) = wy + 1
ju:
	wz = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < wz {
		goto jv
	}
	*(*int32)(unsafe.Add(a, uint32(ee))) = wz + 1
jv:
	mg = 6
	mh = b + 112
	wA = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < wA {
		gt = mg
		cc = ee
		gu = mh
		goto aL
	}
	wB = wA + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = wB
	if wB != 0 {
		gt = mg
		cc = ee
		gu = mh
		goto aL
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	gt = mg
	cc = ee
	gu = mh
	goto aL
fv:
	Ms = m.G1
	Mt = m.Env.Py_EnterRecursiveCall(m, Ms+11065)
	a = m.M
	if Mt != 0 {
		goto d5
	}
	xg = m.T0[xf].(func(*base.Module, int32, int32, int32) int32)(m, by, xe, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if xg != 0 {
		cd = xg
		goto ce
	}
	Mu = m.Env.PyErr_Occurred(m)
	a = m.M
	if Mu != 0 {
		goto d5
	}
	Mv = m.G1
	Mw = m.G19
	Mx = *(*int32)(unsafe.Add(a, uint32(Mw)))
	m.Env.PyErr_SetString(m, Mx, Mv+43629)
	a = m.M
d5:
	cd = 0
	goto ce
fw:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = mn
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = 0
	gz = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if gz == 0 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	xn = *(*int32)(unsafe.Add(a, uint32(gz)))
	if 1073741823 < xn {
		goto bm
	}
	xo = xn + -1
	*(*int32)(unsafe.Add(a, uint32(gz))) = xo
	if xo != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, gz)
	a = m.M
bm:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 13
	H = b
	goto c
fs:
	MM = m.Env.PyObject_GetAttr(m, mw, xB)
	a = m.M
	mx = MM
	goto ft
fu:
	mz = *(*int32)(unsafe.Add(a, uint32(my)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = mz
	mA = *(*int32)(unsafe.Add(a, uint32(my)+8))
	xD = *(*int32)(unsafe.Add(a, uint32(mz)))
	if 1073741823 < xD {
		goto jw
	}
	*(*int32)(unsafe.Add(a, uint32(mz))) = xD + 1
jw:
	xE = *(*int32)(unsafe.Add(a, uint32(mA)))
	if 1073741823 < xE {
		goto jx
	}
	*(*int32)(unsafe.Add(a, uint32(mA))) = xE + 1
jx:
	mB = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = mA
	mC = 5
	mD = b + 112
	xF = *(*int32)(unsafe.Add(a, uint32(mB)))
	if 1073741823 < xF {
		gL = mD
		gM = mC
		goto aC
	}
	xG = xF + -1
	*(*int32)(unsafe.Add(a, uint32(mB))) = xG
	if xG != 0 {
		gL = mD
		gM = mC
		goto aC
	}
	m.Env.X_Py_Dealloc(m, mB)
	a = m.M
	gL = mD
	gM = mC
	goto aC
fc:
	M2 = m.Env.PyObject_GetAttr(m, gQ, xW)
	a = m.M
	aG = M2
	goto fd
fe:
	x4 = m.Env.PyObject_Call(m, aG, x0, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = x4
	if x4 != 0 {
		goto fg
	}
	ht = l0
	hu = l1
	hv = mI
	hw = b
	hx = c
	hy = d
	hz = aG
	hA = e
	hB = f
	hC = g
	hD = bz
	hE = 0
	goto w
aA:
	mJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = mJ
	ht = l0
	hu = l1
	hv = mJ
	hw = b
	hx = c
	hy = d
	hz = aG
	hA = e
	hB = f
	hC = g
	hD = bz
	hE = mJ
	goto w
ff:
	M7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if M7 != 0 {
		goto aA
	}
	M8 = m.G1
	M9 = m.G19
	Na = *(*int32)(unsafe.Add(a, uint32(M9)))
	m.Env.PyErr_SetString(m, Na, M8+43629)
	a = m.M
	goto aA
fk:
	yl = m.Env.PySequence_Tuple(m, ch)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = yl
	if yl == 0 {
		h = l0
		i = l1
		j = mM
		k = b
		l = c
		n = d
		o = e
		p = f
		q = g
		r = bz
		goto a
	}
	goto fm
fn:
	NB = m.G1
	NC = *(*int32)(unsafe.Add(a, uint32(NB)+uint32(_consts[252])))
	eq = Fn8098(m, NC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eq
	mW = 427
	if eq == 0 {
		h = l0
		i = l1
		j = mP
		k = b
		l = c
		n = d
		o = e
		p = f
		q = g
		r = mW
		goto a
	}
	ND = *(*int32)(unsafe.Add(a, uint32(eq)+4))
	NE = m.G21
	if ND == NE {
		goto jy
	}
	es = 0
	gU = b + 116
	gV = -2147483648
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = es
	NF = *(*int32)(unsafe.Add(a, uint32(b)+200))
	NG = Fn8096(m, NF, gU, gV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = NG
	Fn8067(m, es)
	a = m.M
	m1 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	yL = *(*int32)(unsafe.Add(a, uint32(m1)))
	if 1073741823 < yL {
		goto d6
	}
	yM = yL + -1
	*(*int32)(unsafe.Add(a, uint32(m1))) = yM
	if yM != 0 {
		goto d6
	}
	m.Env.X_Py_Dealloc(m, m1)
	a = m.M
d6:
	gW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = gW
	yN = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if yN == gW {
		h = l0
		i = l1
		j = gW
		k = b
		l = c
		n = d
		o = e
		p = f
		q = g
		r = mW
		goto a
	}
	NH = m.G1
	NI = *(*int32)(unsafe.Add(a, uint32(NH)+uint32(_consts[231])))
	ci = Fn8365(m, yN, NI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ci
	if ci == 0 {
		h = l0
		i = l1
		j = gW
		k = b
		l = c
		n = d
		o = e
		p = f
		q = g
		r = mW
		goto a
	}
	NJ = m.G1
	NK = *(*int32)(unsafe.Add(a, uint32(b)+176))
	NL = *(*int32)(unsafe.Add(a, uint32(NJ)+uint32(_consts[232])))
	et = Fn8365(m, NK, NL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = et
	if et == 0 {
		g3 = d
		g4 = e
		g5 = f
		g6 = g
		c0 = ci
		goto z
	}
	NM = *(*int32)(unsafe.Add(a, uint32(et)+4))
	NN = m.G21
	if NM == NN {
		goto jz
	}
	ev = 0
	gX = b + 116
	gY = -2147483648
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ev
	NO = *(*int32)(unsafe.Add(a, uint32(b)+192))
	NP = Fn8096(m, NO, gX, gY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = NP
	Fn8067(m, ev)
	a = m.M
	m6 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	yS = *(*int32)(unsafe.Add(a, uint32(m6)))
	if 1073741823 < yS {
		goto d7
	}
	yT = yS + -1
	*(*int32)(unsafe.Add(a, uint32(m6))) = yT
	if yT != 0 {
		goto d7
	}
	m.Env.X_Py_Dealloc(m, m6)
	a = m.M
d7:
	yU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = yU
	yV = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if yV == yU {
		g3 = d
		g4 = e
		g5 = f
		g6 = g
		c0 = ci
		goto z
	}
	yW = Fn8345(m, l0, yV, b+204)
	a = m.M
	m7 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	yX = *(*int32)(unsafe.Add(a, uint32(m7)))
	if 1073741823 < yX {
		goto d8
	}
	yY = yX + -1
	*(*int32)(unsafe.Add(a, uint32(m7))) = yY
	if yY != 0 {
		goto d8
	}
	m.Env.X_Py_Dealloc(m, m7)
	a = m.M
d8:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	if yW == 1 {
		goto jA
	}
	if yW != 0 {
		g3 = d
		g4 = e
		g5 = f
		g6 = g
		c0 = ci
		goto z
	}
	NQ = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	NR = *(*int32)(unsafe.Add(a, uint32(b)+176))
	gZ = NQ
	cj = d
	ew = NR
	ck = e
	cl = f
	cm = g
	cn = ci
	goto az
fp:
	mR = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = mR
	mS = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	ys = *(*int32)(unsafe.Add(a, uint32(mR)))
	if 1073741823 < ys {
		goto jB
	}
	*(*int32)(unsafe.Add(a, uint32(mR))) = ys + 1
jB:
	yt = *(*int32)(unsafe.Add(a, uint32(mS)))
	if 1073741823 < yt {
		goto jC
	}
	*(*int32)(unsafe.Add(a, uint32(mS))) = yt + 1
jC:
	yu = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < yu {
		goto d9
	}
	yv = yu + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = yv
	if yv != 0 {
		goto d9
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
d9:
	yw = 1
	ep = mS
	yx = b + 112
	goto fq
fr:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = e
	Fn8129(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 6
	H = b
	goto c
jy:
	mX = *(*int32)(unsafe.Add(a, uint32(eq)+8))
	er = *(*int32)(unsafe.Add(a, uint32(eq)+12))
	yH = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < yH {
		goto jD
	}
	*(*int32)(unsafe.Add(a, uint32(er))) = yH + 1
jD:
	yI = *(*int32)(unsafe.Add(a, uint32(mX)))
	if 1073741823 < yI {
		goto jE
	}
	*(*int32)(unsafe.Add(a, uint32(mX))) = yI + 1
jE:
	mY = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = mX
	mZ = 1
	m0 = b + 112
	yJ = *(*int32)(unsafe.Add(a, uint32(mY)))
	if 1073741823 < yJ {
		es = er
		gU = m0
		gV = mZ
		goto bn
	}
	yK = yJ + -1
	*(*int32)(unsafe.Add(a, uint32(mY))) = yK
	if yK != 0 {
		es = er
		gU = m0
		gV = mZ
		goto bn
	}
	m.Env.X_Py_Dealloc(m, mY)
	a = m.M
	es = er
	gU = m0
	gV = mZ
	goto bn
jz:
	m2 = *(*int32)(unsafe.Add(a, uint32(et)+8))
	eu = *(*int32)(unsafe.Add(a, uint32(et)+12))
	yO = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < yO {
		goto jF
	}
	*(*int32)(unsafe.Add(a, uint32(eu))) = yO + 1
jF:
	yP = *(*int32)(unsafe.Add(a, uint32(m2)))
	if 1073741823 < yP {
		goto jG
	}
	*(*int32)(unsafe.Add(a, uint32(m2))) = yP + 1
jG:
	m3 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = m2
	m4 = 1
	m5 = b + 112
	yQ = *(*int32)(unsafe.Add(a, uint32(m3)))
	if 1073741823 < yQ {
		ev = eu
		gX = m5
		gY = m4
		goto bo
	}
	yR = yQ + -1
	*(*int32)(unsafe.Add(a, uint32(m3))) = yR
	if yR != 0 {
		ev = eu
		gX = m5
		gY = m4
		goto bo
	}
	m.Env.X_Py_Dealloc(m, m3)
	a = m.M
	ev = eu
	gX = m5
	gY = m4
	goto bo
jA:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = ci
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = e
	NS = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = NS
	Fn8129(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 7
	H = b
	goto c
e8:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bB
	y2 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < y2 {
		goto jH
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = y2 + 1
jH:
	g0 = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = g0
	y3 = *(*int32)(unsafe.Add(a, uint32(g0)))
	if 1073741823 < y3 {
		goto jI
	}
	*(*int32)(unsafe.Add(a, uint32(g0))) = y3 + 1
jI:
	NV = m.Env.PyException_GetTraceback(m, bB)
	a = m.M
	y4 = bB
	m9 = NV
	y5 = g0
	goto e9
fa:
	nc = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(nb)+76)) = nc
	y9 = *(*int32)(unsafe.Add(a, uint32(nc)))
	if 1073741823 < y9 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(nc))) = y9 + 1
	nd = *(*int32)(unsafe.Add(a, uint32(b)+192))
	za = *(*int32)(unsafe.Add(a, uint32(nd)))
	if 1073741823 < za {
		goto bp
	}
	zb = za + -1
	*(*int32)(unsafe.Add(a, uint32(nd))) = zb
	if zb != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, nd)
	a = m.M
bp:
	zc = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = zc
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	g1 = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = g1
	zd = *(*int32)(unsafe.Add(a, uint32(g1)))
	if 1073741823 < zd {
		ze = g1
		zf = zc
		goto jJ
	}
	*(*int32)(unsafe.Add(a, uint32(g1))) = zd + 1
	N4 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	N5 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	ze = N5
	zf = N4
jJ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = zf
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ze
	N6 = m.G1
	N7 = *(*int32)(unsafe.Add(a, uint32(N6)+uint32(_consts[253])))
	zg = 0
	zh = m.Env.PyObject_VectorcallMethod(m, N7, b+112, int32(-2147483646), zg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = zh
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if g2 == zg {
		ez = zh
		goto jK
	}
	zi = *(*int32)(unsafe.Add(a, uint32(g2)))
	if 1073741823 < zi {
		goto ea
	}
	zj = zi + -1
	*(*int32)(unsafe.Add(a, uint32(g2))) = zj
	if zj != 0 {
		goto ea
	}
	m.Env.X_Py_Dealloc(m, g2)
	a = m.M
ea:
	N8 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	ez = N8
jK:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	if ez == 0 {
		ae = l0
		af = l1
		X = b
		ag = c
		ah = cj
		ai = 433
		aj = ck
		ak = cl
		al = cm
		am = cn
		goto e
	}
	zk = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < zk {
		goto eb
	}
	zl = zk + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = zl
	if zl != 0 {
		goto eb
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
eb:
	zm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = zm
	zs = gZ
	aH = cj
	zt = zm
	aI = ck
	aJ = cl
	aK = cm
	zu = y4
	a2 = cn
	zv = m9
	ne = y5
	goto bS
jL:
	g7 = zM
	nf = 1
	goto bT
eW:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	ng = *(*int32)(unsafe.Add(a, uint32(c)+40))
	zw = *(*int32)(unsafe.Add(a, uint32(ng)))
	if 1073741823 < zw {
		eA = ng
		goto jM
	}
	*(*int32)(unsafe.Add(a, uint32(ng))) = zw + 1
	N9 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	eA = N9
jM:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eA
	Oa = *(*int32)(unsafe.Add(a, uint32(eA)+4))
	Ob = m.G21
	if Oa != Ob {
		g8 = -2147483648
		g9 = b + 116
		goto bq
	}
	nh = *(*int32)(unsafe.Add(a, uint32(eA)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = nh
	ni = *(*int32)(unsafe.Add(a, uint32(eA)+8))
	zx = *(*int32)(unsafe.Add(a, uint32(nh)))
	if 1073741823 < zx {
		goto jN
	}
	*(*int32)(unsafe.Add(a, uint32(nh))) = zx + 1
jN:
	zy = *(*int32)(unsafe.Add(a, uint32(ni)))
	if 1073741823 < zy {
		goto jO
	}
	*(*int32)(unsafe.Add(a, uint32(ni))) = zy + 1
jO:
	nj = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ni
	nk = 1
	nl = b + 112
	zz = *(*int32)(unsafe.Add(a, uint32(nj)))
	if 1073741823 < zz {
		g8 = nk
		g9 = nl
		goto bq
	}
	zA = zz + -1
	*(*int32)(unsafe.Add(a, uint32(nj))) = zA
	if zA != 0 {
		g8 = nk
		g9 = nl
		goto bq
	}
	m.Env.X_Py_Dealloc(m, nj)
	a = m.M
	g8 = nk
	g9 = nl
bq:
	zB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = zB
	Oc = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Oc
	Od = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Oe = Fn8096(m, Od, g9, g8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = Oe
	ha = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if ha == zB {
		goto br
	}
	zC = *(*int32)(unsafe.Add(a, uint32(ha)))
	if 1073741823 < zC {
		goto br
	}
	zD = zC + -1
	*(*int32)(unsafe.Add(a, uint32(ha))) = zD
	if zD != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, ha)
	a = m.M
br:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	nm = *(*int32)(unsafe.Add(a, uint32(b)+200))
	zE = *(*int32)(unsafe.Add(a, uint32(nm)))
	if 1073741823 < zE {
		goto ec
	}
	zF = zE + -1
	*(*int32)(unsafe.Add(a, uint32(nm))) = zF
	if zF != 0 {
		goto ec
	}
	m.Env.X_Py_Dealloc(m, nm)
	a = m.M
ec:
	zG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = zG
	zH = 435
	zI = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if zI == zG {
		an = l0
		au = l1
		s = b
		B = c
		av = aH
		cp = zH
		aw = aI
		ax = aJ
		ay = aK
		ao = a2
		goto i
	}
	zJ = Fn8345(m, l0, zI, b+204)
	a = m.M
	nn = *(*int32)(unsafe.Add(a, uint32(b)+176))
	zK = *(*int32)(unsafe.Add(a, uint32(nn)))
	if 1073741823 < zK {
		goto ed
	}
	zL = zK + -1
	*(*int32)(unsafe.Add(a, uint32(nn))) = zL
	if zL != 0 {
		goto ed
	}
	m.Env.X_Py_Dealloc(m, nn)
	a = m.M
ed:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	if zJ == 1 {
		goto jP
	}
	if zJ != 0 {
		an = l0
		au = l1
		s = b
		B = c
		av = aH
		cp = zH
		aw = aI
		ax = aJ
		ay = aK
		ao = a2
		goto i
	}
	zM = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = zM
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	goto jL
jP:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = zv
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = zu
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = ne
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = a2
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = aK
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aH
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = aJ
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = aI
	hb = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if hb == 0 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	zN = *(*int32)(unsafe.Add(a, uint32(hb)))
	if 1073741823 < zN {
		goto bs
	}
	zO = zN + -1
	*(*int32)(unsafe.Add(a, uint32(hb))) = zO
	if zO != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, hb)
	a = m.M
bs:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 8
	H = b
	goto c
eY:
	Oj = m.Env.PyObject_GetItem(m, g7, zQ)
	a = m.M
	no = Oj
	goto eZ
ee:
	zT = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < zT {
		goto ef
	}
	zU = zT + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = zU
	if zU != 0 {
		goto ef
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
ef:
	if ns < 0 {
		ae = l0
		af = l1
		X = b
		ag = c
		ah = aH
		ai = np
		aj = aI
		ak = aJ
		al = aK
		am = a2
		goto e
	}
	eC = ns
	goto y
jQ:
	Ov = m.Env.PyObject_IsTrue(m, a3)
	a = m.M
	ns = Ov
	goto ee
jR:
	if c1 == eB {
		eC = 1
		goto y
	}
	Ou = m.Env.PyUnicode_Equal(m, c1, eB)
	a = m.M
	eC = base.B2i32(Ou != 0)
	goto y
x:
	a3 = m.Env.PyObject_RichCompare(m, c1, eB, int32(2))
	a = m.M
	if a3 == 0 {
		ae = l0
		af = l1
		X = b
		ag = c
		ah = aH
		ai = np
		aj = aI
		ak = aJ
		al = aK
		am = a2
		goto e
	}
	Oq = m.G9
	if a3 == Oq {
		goto eg
	}
	Or = m.G10
	if a3 == Or {
		goto eg
	}
	Os = m.G5
	if a3 != Os {
		goto jQ
	}
eg:
	Ot = m.G9
	ns = base.B2i32(a3 == Ot)
	goto ee
e0:
	nr = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	On = m.G29
	if nr == On {
		goto x
	}
	Oo = m.G28
	if nr != Oo {
		goto jS
	}
	if c1 == eB {
		eC = 1
		goto y
	}
	goto x
jS:
	Op = m.G27
	if nr == Op {
		goto jR
	}
	goto x
e1:
	nf = 0
	goto bT
e2:
	Oz = m.Env.PyObject_GetAttr(m, nu, zY)
	a = m.M
	co = Oz
	goto e3
eU:
	ON = m.G1
	OO = m.Env.Py_EnterRecursiveCall(m, ON+11065)
	a = m.M
	if OO != 0 {
		goto eh
	}
	Am = m.T0[Al].(func(*base.Module, int32, int32, int32) int32)(m, ao, c2, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if Am != 0 {
		bC = Am
		goto bO
	}
	OP = m.Env.PyErr_Occurred(m)
	a = m.M
	if OP != 0 {
		goto eh
	}
	OQ = m.G1
	OR = m.G19
	OS = *(*int32)(unsafe.Add(a, uint32(OR)))
	m.Env.PyErr_SetString(m, OS, OQ+43629)
	a = m.M
eh:
	bC = 0
	goto bO
eV:
	OU = *(*int32)(unsafe.Add(a, uint32(s)+200))
	*(*int32)(unsafe.Add(a, uint32(B)+100)) = OU
	Av = 0
	*(*int32)(unsafe.Add(a, uint32(B)+124)) = Av
	*(*int32)(unsafe.Add(a, uint32(B)+120)) = ay
	*(*int32)(unsafe.Add(a, uint32(B)+116)) = av
	*(*int32)(unsafe.Add(a, uint32(B)+112)) = ax
	*(*int32)(unsafe.Add(a, uint32(B)+108)) = aw
	OV = *(*int32)(unsafe.Add(a, uint32(s)+192))
	*(*int32)(unsafe.Add(a, uint32(B)+104)) = OV
	OW = *(*int32)(unsafe.Add(a, uint32(s)+184))
	*(*int32)(unsafe.Add(a, uint32(B)+128)) = OW
	OX = *(*int32)(unsafe.Add(a, uint32(s)+180))
	*(*int32)(unsafe.Add(a, uint32(B)+132)) = OX
	OY = *(*int32)(unsafe.Add(a, uint32(s)+176))
	*(*int32)(unsafe.Add(a, uint32(B)+136)) = OY
	*(*int32)(unsafe.Add(a, uint32(B)+144)) = Av
	OZ = *(*int32)(unsafe.Add(a, uint32(s)+172))
	*(*int32)(unsafe.Add(a, uint32(B)+140)) = OZ
	*(*int32)(unsafe.Add(a, uint32(an)+56)) = 9
	H = s
	goto c
eS:
	O4 = m.Env.PyObject_IsTrue(m, aL)
	a = m.M
	nx = O4
	goto eT
eP:
	Pe = m.G1
	Pf = m.Env.Py_EnterRecursiveCall(m, Pe+11065)
	a = m.M
	if Pf != 0 {
		goto ei
	}
	AY = m.T0[AX].(func(*base.Module, int32, int32, int32) int32)(m, az, AW, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if AY != 0 {
		bK = AY
		goto bJ
	}
	Pg = m.Env.PyErr_Occurred(m)
	a = m.M
	if Pg != 0 {
		goto ei
	}
	Ph = m.G1
	Pi = m.G19
	Pj = *(*int32)(unsafe.Add(a, uint32(Pi)))
	m.Env.PyErr_SetString(m, Pj, Ph+43629)
	a = m.M
ei:
	bK = 0
	goto bJ
eQ:
	*(*int64)(unsafe.Add(a, uint32(Y)+116)) = 0
	*(*int32)(unsafe.Add(a, uint32(Y)+112)) = be
	*(*int32)(unsafe.Add(a, uint32(Y)+108)) = bb
	*(*int32)(unsafe.Add(a, uint32(Y)+104)) = bd
	*(*int32)(unsafe.Add(a, uint32(Y)+100)) = bc
	hs = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	if hs == 0 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = 0
	A6 = *(*int32)(unsafe.Add(a, uint32(hs)))
	if 1073741823 < A6 {
		goto bt
	}
	A7 = A6 + -1
	*(*int32)(unsafe.Add(a, uint32(hs))) = A7
	if A7 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, hs)
	a = m.M
bt:
	*(*int32)(unsafe.Add(a, uint32(aq)+56)) = 10
	H = J
	goto c
eO:
	A9 = A8 + -1
	*(*int32)(unsafe.Add(a, uint32(eG))) = A9
	Ba = bL + 172
	if A9 != 0 {
		eM = eE
		eN = eF
		eO = bL
		eP = eH
		eQ = eI
		eR = Ba
		eS = eJ
		eT = eK
		eU = eL
		goto q
	}
	Bb = eE
	Bc = eF
	Bd = eG
	Be = bL
	Bf = eH
	Bg = eI
	Bh = Ba
	Bi = eJ
	Bj = eK
	Bk = eL
	goto bI
eM:
	Pq = m.G1
	Pr = m.Env.Py_EnterRecursiveCall(m, Pq+11065)
	a = m.M
	if Pr != 0 {
		goto ej
	}
	BZ = m.T0[BY].(func(*base.Module, int32, int32, int32) int32)(m, bg, dc, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if BZ != 0 {
		nA = BZ
		goto bC
	}
	Ps = m.Env.PyErr_Occurred(m)
	a = m.M
	if Ps != 0 {
		goto ej
	}
	Pt = m.G1
	Pu = m.G19
	Pv = *(*int32)(unsafe.Add(a, uint32(Pu)))
	m.Env.PyErr_SetString(m, Pv, Pt+43629)
	a = m.M
ej:
	nA = 0
	goto bC
eN:
	Px = *(*int32)(unsafe.Add(a, uint32(x)+200))
	*(*int32)(unsafe.Add(a, uint32(ar)+100)) = Px
	B8 = 0
	*(*int32)(unsafe.Add(a, uint32(ar)+124)) = B8
	*(*int32)(unsafe.Add(a, uint32(ar)+120)) = bP
	*(*int32)(unsafe.Add(a, uint32(ar)+116)) = bN
	*(*int32)(unsafe.Add(a, uint32(ar)+112)) = bO
	*(*int32)(unsafe.Add(a, uint32(ar)+108)) = B8
	Py = *(*int32)(unsafe.Add(a, uint32(x)+192))
	*(*int32)(unsafe.Add(a, uint32(ar)+104)) = Py
	Pz = *(*int32)(unsafe.Add(a, uint32(x)+176))
	*(*int32)(unsafe.Add(a, uint32(ar)+128)) = Pz
	*(*int32)(unsafe.Add(a, uint32(bf)+56)) = 11
	H = x
	goto c
eK:
	PE = m.Env.PyObject_IsTrue(m, aN)
	a = m.M
	nB = PE
	goto eL
eH:
	PM = m.G1
	PN = m.Env.Py_EnterRecursiveCall(m, PM+11065)
	a = m.M
	if PN != 0 {
		goto ek
	}
	CH = m.T0[CG].(func(*base.Module, int32, int32, int32) int32)(m, Z, CF, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if CH != 0 {
		cu = CH
		goto bw
	}
	PO = m.Env.PyErr_Occurred(m)
	a = m.M
	if PO != 0 {
		goto ek
	}
	PP = m.G1
	PQ = m.G19
	PR = *(*int32)(unsafe.Add(a, uint32(PQ)))
	m.Env.PyErr_SetString(m, PR, PP+43629)
	a = m.M
ek:
	cu = 0
	goto bw
eI:
	*(*int64)(unsafe.Add(a, uint32(bm)+100)) = 0
	hQ = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if hQ == 0 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = 0
	CO = *(*int32)(unsafe.Add(a, uint32(hQ)))
	if 1073741823 < CO {
		goto bu
	}
	CP = CO + -1
	*(*int32)(unsafe.Add(a, uint32(hQ))) = CP
	if CP != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, hQ)
	a = m.M
bu:
	*(*int32)(unsafe.Add(a, uint32(R)+56)) = 12
	H = S
	goto c
eE:
	PW = m.Env.PyObject_GetAttr(m, nD, CS)
	a = m.M
	cv = PW
	goto eF
eG:
	CU = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < CU {
		goto el
	}
	CV = CU + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = CV
	if CV != 0 {
		goto el
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
el:
	*(*int32)(unsafe.Add(a, uint32(y)+200)) = 0
	PX = m.G5
	if cv == PX {
		di = T
		cw = y
		goto o
	}
	hR = *(*int32)(unsafe.Add(a, uint32(e6)+56))
	*(*int32)(unsafe.Add(a, uint32(y)+192)) = hR
	CW = *(*int32)(unsafe.Add(a, uint32(hR)))
	if 1073741823 < CW {
		CX = hR
		goto jT
	}
	*(*int32)(unsafe.Add(a, uint32(hR))) = CW + 1
	PY = *(*int32)(unsafe.Add(a, uint32(y)+192))
	CX = PY
jT:
	nE = 0
	*(*int32)(unsafe.Add(a, uint32(y)+104)) = nE
	*(*int32)(unsafe.Add(a, uint32(y)+100)) = CX
	PZ = m.G1
	P0 = *(*int32)(unsafe.Add(a, uint32(PZ)+uint32(_consts[181])))
	CY = m.Env.PyObject_VectorcallMethod(m, P0, y+100, int32(-2147483647), nE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+200)) = CY
	hS = *(*int32)(unsafe.Add(a, uint32(y)+192))
	if hS == nE {
		nF = CY
		goto jU
	}
	CZ = *(*int32)(unsafe.Add(a, uint32(hS)))
	if 1073741823 < CZ {
		goto em
	}
	C0 = CZ + -1
	*(*int32)(unsafe.Add(a, uint32(hS))) = C0
	if C0 != 0 {
		goto em
	}
	m.Env.X_Py_Dealloc(m, hS)
	a = m.M
em:
	P1 = *(*int32)(unsafe.Add(a, uint32(y)+200))
	nF = P1
jU:
	*(*int32)(unsafe.Add(a, uint32(y)+192)) = 0
	if nF == 0 {
		u = T
		v = dh
		t = y
		w = 440
		goto b
	}
	C1 = Fn8345(m, T, nF, y+204)
	a = m.M
	nG = *(*int32)(unsafe.Add(a, uint32(y)+200))
	C2 = *(*int32)(unsafe.Add(a, uint32(nG)))
	if 1073741823 < C2 {
		goto en
	}
	C3 = C2 + -1
	*(*int32)(unsafe.Add(a, uint32(nG))) = C3
	if C3 != 0 {
		goto en
	}
	m.Env.X_Py_Dealloc(m, nG)
	a = m.M
en:
	*(*int32)(unsafe.Add(a, uint32(y)+200)) = 0
	if C1 == 1 {
		goto jV
	}
	if C1 != 0 {
		aA = T
		aQ = dh
		U = y
		aR = 440
		goto d
	}
	nH = *(*int32)(unsafe.Add(a, uint32(y)+204))
	C6 = *(*int32)(unsafe.Add(a, uint32(nH)))
	if 1073741823 < C6 {
		di = T
		cw = y
		goto o
	}
	C7 = C6 + -1
	*(*int32)(unsafe.Add(a, uint32(nH))) = C7
	if C7 != 0 {
		di = T
		cw = y
		goto o
	}
	m.Env.X_Py_Dealloc(m, nH)
	a = m.M
	di = T
	cw = y
	goto o
jV:
	hT = *(*int32)(unsafe.Add(a, uint32(T)+16))
	if hT == 0 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = 0
	C4 = *(*int32)(unsafe.Add(a, uint32(hT)))
	if 1073741823 < C4 {
		goto bv
	}
	C5 = C4 + -1
	*(*int32)(unsafe.Add(a, uint32(hT))) = C5
	if C5 != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, hT)
	a = m.M
bv:
	*(*int32)(unsafe.Add(a, uint32(T)+56)) = 14
	H = y
	goto c
}
func Fn10588(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, K, b, r, L, l, n, s, t, N, O, u, P, f, v, c int32
	var d, w, Q, R, S, T, U, o, V, W, X, Y, g, x, y, e int32
	var p, z, A, B, C, D, E, h, Z, aa, ab, i, F, G, j, H int32
	var I, J, k int32
	var ac int64
	_, _, _ = U, Y, ab
	q = 0
	K = m.G0
	b = K - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	r = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	ac = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[255])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ac
	if l3 == q {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto g
	}
	if l2 != 1 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < s {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = s + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	t = 0
	N = m.G1
	O = Fn10551(m, l3, l1+l2<<2, b+64, b+80|4, t, l, N+39529)
	a = m.M
	if O < t {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if u != 0 {
		c = u
		goto k
	}
	P = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[257])))
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < v {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = v + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	c = f
k:
	d = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if d != 0 {
		goto m
	}
	w = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(b)+64))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w + 39529
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	S = m.G12
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = m.Env.PyErr_Format(m, T, w+96090, b+48)
	a = m.M
b:
	g = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if g == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < x {
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	if y != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
a:
	i = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if i == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < F {
		goto c
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = G
	if G != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
c:
	j = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if j == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < H {
		goto d
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = I
	if I != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
d:
	J = m.G1
	Fn10448(m, J+39497, 404, J+1987)
	a = m.M
	k = 0
e:
	m.G0 = b + 96
	return k
h:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h + 39529
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h + 104833
	Z = m.G12
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, h+104287, b+16)
	a = m.M
	goto a
m:
	e = *(*int32)(unsafe.Add(a, uint32(b)+80))
	p = Fn10589(m, e, d, c)
	a = m.M
	if e == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto f
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < B {
		goto i
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		k = p
		goto e
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		k = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = p
	goto e
g:
	if l2 != 1 {
		goto h
	}
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 39529
	V = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	W = m.G12
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = m.Env.PyErr_Format(m, X, o+96090, b)
	a = m.M
	goto b
}
